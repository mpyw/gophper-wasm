//go:build !arm64 && !amd64

package p205
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p204"
"math"
"unsafe"
)
func Fn186(m*base.Module,l0 int32,l1 int32){a:=m.M
var R,c,t,u,v,S,e,w,x,T,U,y,z,f,V,W int32
var d,X,Y,A,Z,b,aa,ab,ac,ad,ae,af,ag,ah,B,g int32
var ai,aj,ak,al,C,h,am,D,i,an,ao,E,ap,aq,ar,as int32
var at,au int32
var F,G,H,av,aw,I,ax,ay,az,aA,aB,j,aC,aD,k,l int64
var aE,n,J,K,L,aF,aG,o,aH,aI,aJ,aK,aL,p,aM,aN int64
var q,r,aO,s,N,O,P,Q,aP int64
_=X
R=m.G0
c=R-16
m.G0=c
t= *_i32(a,uint32(l0)+28)
if 2<=uint32(t){goto i
}
if t==0{goto b
}
e=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto j
}
x=1
if w==x{goto b
}
T=Fn11526(m,e,c,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto c
}
y=9
z=e
f=x
k:Fn11503(m,y,f,0,f,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d:m.G0=c+16
return
c:A=Fn166(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if A==0{goto d
}
b=Fn368(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+216)=3
*_i32(a,uint32(b)+64)=A
ax= *_i64(a,uint32(c))
Fn391(m,b,ax)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn13257(m,11)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ac
ay= *_i64(a,uint32(b)+40)
Fn11550(m,l1,8599886,7,ay)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
az= *_i64(a,uint32(b)+32)
Fn11550(m,l1,8584003,7,az)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
aA= *_i64(a,uint32(b)+24)
Fn11550(m,l1,8549584,5,aA)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
aB= *_i64(a,uint32(b)+16)
Fn11550(m,l1,8424460,4,aB)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j= *_i64(a,uint32(b))
aC= *_i64(a,uint32(b)+8)
aD= *_i64(a,uint32(b)+16)
k=base.I64_rem_s(j,int64(100))
l=base.I64_rem_s(j,int64(400))
if j&3==0{goto l
}
m:g=9854432
e:aE=int64(*_i32(a,uint32(g+base.I32_wrap_i64(aC)<<2)))
n=63
J=k>>(uint(n)%64)&100+k
ai=base.I32_div_u_s(base.I32_wrap_i64(l>>(uint(n)%64)&400+l)&65535,int32(100))
K=7
L=base.I64_rem_s(aE+(aD+J+int64(uint64(J)>>2)-base.I64_extend_i32_u(ai<<1))+6,K)
Fn11550(m,l1,8424342,4,L>>(uint(n)%64)&K+L)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
aF= *_i64(a,uint32(b)+8)
Fn11550(m,l1,8711994,3,aF)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
aG= *_i64(a,uint32(b))
Fn11550(m,l1,8683995,4,aG)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o= *_i64(a,uint32(b))
aH= *_i64(a,uint32(b)+8)
aI= *_i64(a,uint32(b)+16)
if o&3==0{goto n
}
o:h=9854176
f:aL=int64(*_i32(a,uint32(h+base.I32_wrap_i64(aH)<<2)))
Fn11550(m,l1,8424334,4,aI+aL-1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
p= *_i64(a,uint32(b))
aM= *_i64(a,uint32(b)+8)
aN= *_i64(a,uint32(b)+16)
q=base.I64_rem_s(p,int64(100))
r=base.I64_rem_s(p,int64(400))
if p&3==0{goto p
}
q:i=9854432
g:aO=int64(*_i32(a,uint32(i+base.I32_wrap_i64(aM)<<2)))
s=63
N=q>>(uint(s)%64)&100+q
an=base.I32_div_u_s(base.I32_wrap_i64(r>>(uint(s)%64)&400+r)&65535,int32(100))
O=7
P=base.I64_rem_s(aO+(aN+N+int64(uint64(N)>>2)-base.I64_extend_i32_u(an<<1))+6,O)
Q=P>>(uint(s)%64)&O+P
if Q<0{goto r
}
ao= *_i32(a,uint32(base.I32_wrap_i64(Q)<<2)+uint32(_consts[0]))
E=ao
s:Fn11555(m,l1,8424465,7,E)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+8)
ar= *_i32(a,uint32(aq<<2)+uint32(_consts[1]))
Fn11555(m,l1,8823017,5,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
aP= *_i64(a,uint32(c))
Fn11558(m,l1,0,aP)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn369(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto d
h: *_i64(a,uint32(c))=I
goto c
j:aw= *_i64(a,uint32(e))
I=aw
goto h
b:W=m.G0
d=W-16
m.G0=d
if c!=0{goto t
}
u:m.G0=d+16
av= *_i64(a,uint32(c))
I=av
goto h
i:u=1
v=0
Fn11502(m,v,u)
a=m.M
S=m.ExcPending
if S==0{y=u
z=v
f=0
goto k
}
a:return
t: *_i64(a,uint32(d)+8)=0
X=Fn37745(m,0,1000,d+8)
a=m.M
F= *_i64(a,uint32(d)+8)
G=1000000000
H=base.I64_div_u_s(F,G)
*_i64(a,uint32(c))=H
Y=base.I32_div_u_s(base.I32_wrap_i64(F-H*G),int32(1000))
*_i64(a,uint32(c)+8)=base.I64_extend_i32_u(Y)
goto u
l:B=9854368
if k!=0{g=B
goto e
}
if l==0{g=B
goto e
}
goto m
n:C=9854112
aJ=base.I64_rem_s(o,int64(100))
if aJ!=0{h=C
goto f
}
aK=base.I64_rem_s(o,int64(400))
if aK==0{h=C
goto f
}
goto o
p:D=9854368
if q!=0{i=D
goto g
}
if r==0{i=D
goto g
}
goto q
r:E=8707961
goto s
}
func Fn263(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,k,l,c,n,o,d,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,e,P,Q,R,f,g,S,T int32
var U,V,W,X,Y,Z,aa,ab,h int64
_,_,_,_,_,_,_,_,_,_,_=k,q,t,w,z,C,F,I,L,P,S
i=m.G0
b=i-16
m.G0=b
j=int32(*_u8(a,uint32(l0)+9))
if j==1{goto b
}
p= *_i32(a,uint32(l0))
U= *_i64(a,uint32(p))
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=U
q=Fn13293(m,l1,8424937,1,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0))
V= *_i64(a,uint32(s)+8)
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=V
t=Fn13293(m,l1,8784280,1,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+8)=4
v= *_i32(a,uint32(l0))
W= *_i64(a,uint32(v)+16)
*_i64(a,uint32(b))=W
w=Fn13293(m,l1,9106488,1,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+8)=4
y= *_i32(a,uint32(l0))
X= *_i64(a,uint32(y)+24)
*_i64(a,uint32(b))=X
z=Fn13293(m,l1,8835491,1,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+8)=4
B= *_i32(a,uint32(l0))
Y= *_i64(a,uint32(B)+32)
*_i64(a,uint32(b))=Y
C=Fn13293(m,l1,8821675,1,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+8)=4
E= *_i32(a,uint32(l0))
Z= *_i64(a,uint32(E)+40)
*_i64(a,uint32(b))=Z
F=Fn13293(m,l1,8635180,1,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+8)=5
H= *_i32(a,uint32(l0))
aa= *_i64(a,uint32(H)+48)
*_f64(a,uint32(b))=base.F64_div(base.F64_convert_i64_s(aa),float64(1e+06))
I=Fn13293(m,l1,8869253,1,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+8)=4
K= *_i32(a,uint32(l0))
ab=int64(*_i32(a,uint32(K)+68))
*_i64(a,uint32(b))=ab
L=Fn13293(m,l1,8469882,6,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0))
h= *_i64(a,uint32(O)+72)
if h!= -9999999{goto c
}
e=2
d: *_i32(a,uint32(b)+8)=e
P=Fn13293(m,l1,8529101,4,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u8(a,uint32(l0)+9))
if R!=0{goto e
}
f=2
f: *_i32(a,uint32(b)+8)=f
g=8847161
g:S=Fn13293(m,l1,g,11,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
m.G0=b+16
return
b: *_i32(a,uint32(b)+8)=3
k=Fn13293(m,l1,8847161,11,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
c= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=c
n=int32(*_u8(a,uint32(c)+4))
if n&64!=0{goto h
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
d=262
i: *_i32(a,uint32(b)+8)=d
g=8847249
goto g
a:return
h:d=6
goto i
c: *_i64(a,uint32(b))=h
e=4
goto d
e:f=3
goto f
}
func Fn1055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var t,T,U,e,u,v,w,c,f,g,h,i,V,j,k,x int32
var y,z,l,W,A,B,n,C,o,D,b,d,E,X,Y,Z int32
var F,G,aa,ab,ac,H,p,I,J,K,ad,ae,af,L,N,ag int32
var q,r,O,P,Q,s,ah,R,S int32
t=0
if l1!=1{goto a
}
if l3!=1{goto a
}
T= *_i32(a,uint32(l2))
U= *_i32(a,uint32(l0))
e=T*U
*_i32(a,uint32(l4))=e
if l5==2{u=10000
v=base.I32_div_u_s(e,u)
*_i32(a,uint32(l4)+4)=v
*_i32(a,uint32(l4))=e-v*u
return
}
b:return
a:if l5==0{goto c
}
w=l5<<2
if w==0{goto c
}
base.MemoryFill(m,l4,int32(0),w)
c:c=l5-1
if l1!=0{goto f
}
g:if c==0{goto b
}
ag= *_i32(a,uint32(l4))
q=l4
r=ag
O=c
h:P=10000
Q=base.I32_div_u_s(r,P)
*_i32(a,uint32(q))=r-Q*P
s=q+4
ah= *_i32(a,uint32(s))
R=ah+Q
*_i32(a,uint32(s))=R
S=O-1
if S!=0{q=s
r=R
O=S
goto h
}
goto b
f:f=t
g=t
h=l4
i:if uint32(f)<42{n=f
goto d
}
i=0
if c==i{n=i
goto d
}
V= *_i32(a,uint32(l4))
j=l4
k=V
x=c
j:y=10000
z=base.I32_div_u_s(k,y)
*_i32(a,uint32(j))=k-z*y
l=j+4
W= *_i32(a,uint32(l))
A=W+z
*_i32(a,uint32(l))=A
B=x-1
if B!=0{j=l
k=A
x=B
goto j
}
n=i
d:if l3==0{goto e
}
C=g<<2
o=l0+C
D=0
if l3!=1{goto k
}
I=D
l:J=I<<2
K=J+(l4+C)
ad= *_i32(a,uint32(K))
ae= *_i32(a,uint32(l2+J))
af= *_i32(a,uint32(o))
*_i32(a,uint32(K))=ad+ae*af
e:L=1
N=g+L
if N!=l1{f=n+L
g=N
h=h+4
goto i
}
goto g
k:b=h
d=l2
E=D
m:X= *_i32(a,uint32(b))
Y= *_i32(a,uint32(d))
Z= *_i32(a,uint32(o))
*_i32(a,uint32(b))=X+Y*Z
F=4
G=b+F
aa= *_i32(a,uint32(G))
ab= *_i32(a,uint32(d+F))
ac= *_i32(a,uint32(o))
*_i32(a,uint32(G))=aa+ab*ac
H=8
p=E+2
if l3&-2!=p{b=b+H
d=d+H
E=p
goto m
}
if l3&1==0{goto e
}
I=p
goto l
}
func Fn1198(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,c,t,F,f,G,g,b,H,I,h,J,u,K,l,n int32
var v,w,x,i,y,j,z,L,o,N,O,P,p,Q,R,S int32
var T,A,q,U,d,V,W,X,Y,B,r,k,Z,aa,ab,C int32
var D int32
var ac,s,e float64
var ad int64
E=m.G0
c=E-16
m.G0=c
*_i32(a,uint32(c)+12)=0
t= *_i32(a,uint32(l0)+28)
if uint32(t-3)<=4294967293{goto h
}
g=l0+48
b= *(*int32)(unsafe.Add(a,_consts[2]))
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto i
}
o=b
j:if o==0{goto k
}
O= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,O+20,0,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:m.G0=c+16
return
h:Fn11502(m,1,2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
d:if t==1{goto l
}
p=l0- -64
Q=int32(*_u8(a,uint32(l0)+72))
if Q==5{goto m
}
s=Fn11529(m,p,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if base.F64_eq(s,s)!=0{e=s
goto e
}
Fn11503(m,9,2,0,20,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
i:if b==0{goto d
}
I= *_i32(a,uint32(g))
h= *_i32(a,uint32(I)+16)
if h==b{goto d
}
J=int32(*_u8(a,uint32(b)+16))
if J&1!=0{goto n
}
x=h
o:i= *_i32(a,uint32(x)+8)
y=base.B2i32(i==b)
if i==b{j=y
goto f
}
if i!=0{x=i
goto o
}
j=y
f:z=j
p:if z!=0{goto d
}
L= *(*int32)(unsafe.Add(a,_consts[2]))
o=L
goto j
n:u= *_i32(a,uint32(h)+312)
if u==0{goto q
}
K= *_i32(a,uint32(h)+328)
l=K
n=u-1
r:v= *_i32(a,uint32(l))
w=base.B2i32(v==b)
if v==b{j=w
goto f
}
if n!=0{l=l+4
n=n-1
goto r
}
j=w
goto f
q:z=0
goto p
k:Fn11503(m,9,1,0,18,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
e:if base.F64_le(e,float64(2.147483647e+06))&base.F64_ge(e,float64(0))==0{goto s
}
A= *_i32(a,uint32(g))
q= *_i32(a,uint32(A-56))
U=m.G0
d=U-16
m.G0=d
V=Fn24345(m,d+8,q,17,d+4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if q==0{goto g
}
if V==0{goto g
}
X=Fn24756(m,q,base.I32_trunc_sat_f64_s(base.F64_mul(e,float64(1000))),c+12,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(d)+4)=X
g:B=d+8
r=int32(*_u16(a,uint32(B)+4))
if r==0{goto c
}
k= *_i32(a,uint32(B))
if k==0{goto c
}
Z= *_i32(a,uint32(k))
if Z!=764702{goto c
}
aa=int32(*_u16(a,uint32(k)+84))
if uint32(aa)<uint32(r){goto c
}
ab=r-1
*_u16(a,uint32(k)+84)=uint16(ab)
c:C= *_i32(a,uint32(d)+4)
m.G0=d+16
if C!=0{goto t
}
*_i32(a,uint32(l1)+8)=4
ad=int64(*_i32(a,uint32(c)+12))
*_i64(a,uint32(l1))=ad
goto b
l:e=float64(1)
goto e
m:ac= *_f64(a,uint32(p))
e=ac
goto e
s: *_i64(a,uint32(c))=4701866097363707232
Fn11511(m,2,8869230,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
t:D=4
*_i32(a,uint32(A-D))=C
*_i32(a,uint32(l1)+8)=D
*_i64(a,uint32(l1))= -1
goto b
}
func Fn1315(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,V,W,b,X,Y,Z,c,v,aa,ab,ac,ad,w,e,x int32
var y,d,f,z,A,l,ae,B,C,af,D,ag,g,r,E,F int32
var G,h,n,H,I,J,ah,ai,o,aj,p,ak,i,K,L,al int32
var am,s,N,O,P,an,ao,Q,R,S,q,ap,j,k,aq,T int32
var ar,as,at,au int32
var t,u int64
U=m.G0
V=m.G4
if U-V<65536{goto h
}
W=m.G0
b=W-48
m.G0=b
X= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+32
*_i32(a,uint32(b)+16)=b+40
Y=Fn11538(m,X,8796888,b+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{goto b
}
c= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(c-16))
if v==0{goto i
}
ad= *_i32(a,uint32(v))
w= *_i32(a,uint32(ad)+40)
if w!=0{goto j
}
e=9844351
k:x=0
if e==x{goto l
}
y=int32(*_u8(a,uint32(e)))
if y==0{goto m
}
d=e
f=y
z=x
n:A=d+1
if 0<=base.I32_extend8_s(f){g=A
goto d
}
l= -1
ae=int32(*_i8(a,uint32(A)))
if-65<ae{h=l
goto c
}
B=d+2
C=224
if f&C!=C{g=B
goto d
}
af=int32(*_i8(a,uint32(B)))
if-65<af{h=l
goto c
}
D=240
if f&D==D{goto o
}
g=d+3
d:r=z+1
E=int32(*_u8(a,uint32(g)))
if E!=0{d=g
f=E
z=r
goto n
}
F=0
if F<r{goto p
}
G=F
q:h=G
c:n=h
f:t= *_i64(a,uint32(b)+40)
if t<=2147483647{goto r
}
s:H= *_i32(a,uint32(c-12))
if H!=0{goto t
}
u:J=10401464
v:ah=int32(*_u8(a,uint32(J)+9))
Fn1428(m,1,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:aa= *_i32(a,uint32(c)+16)
ab= *_i32(a,uint32(aa)+4)
*_i32(a,uint32(b))=ab
Fn13876(m,0,9202913,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
j:e=w
goto k
l:n= -1
goto f
m:n=0
goto f
o:if f&248!=240{h=l
goto c
}
ag=int32(*_i8(a,uint32(d)+3))
if-65<ag{h=l
goto c
}
g=d+4
goto d
p:G=r
goto q
w:if t<0{goto x
}
y:if 0<=u{goto g
}
p= *_i32(a,uint32(c-12))
if p==0{i=p
goto e
}
ak=int32(*_u8(a,uint32(p)+24))
if ak==2{goto g
}
i=p
e:if i!=0{goto z
}
A:L=10401464
B:al=int32(*_u8(a,uint32(L)+9))
Fn1428(m,1,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
r:u= *_i64(a,uint32(b)+32)
if u<2147483648{goto w
}
goto s
t:I= *_i32(a,uint32(H)+4)
if I!=0{J=I
goto v
}
goto u
g:s=base.I32_wrap_i64(t)
if uint32(n)<uint32(s){goto C
}
Q=n-s
R=base.I32_wrap_i64(u)
if uint32(Q)<uint32(R){goto D
}
S=R
E:q=Fn15601(m,e,s,S)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if q!=0{goto F
}
*_i32(a,uint32(l1)+8)=6
au= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l1))=au
goto b
x:o= *_i32(a,uint32(c-12))
if o==0{i=o
goto e
}
aj=int32(*_u8(a,uint32(o)+24))
if aj!=2{i=o
goto e
}
goto y
z:K= *_i32(a,uint32(i)+4)
if K!=0{L=K
goto B
}
goto A
C:N= *_i32(a,uint32(c-12))
if N!=0{goto G
}
H:P=10401464
I:an=int32(*_u8(a,uint32(P)+9))
Fn1428(m,1,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
G:O= *_i32(a,uint32(N)+4)
if O!=0{P=O
goto I
}
goto H
D:S=Q
goto E
F:j=Fn37997(m,q)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
T=k+20
if j!=0{goto J
}
K: *_i32(a,uint32(l1))=k
ar=0
*_u8(a,uint32(j+T))=uint8(ar)
*_i32(a,uint32(l1)+8)=262
as= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[as].(func(*base.Module,int32))(m,q)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
J:base.MemoryCopy(m,T,q,j)
goto K
}
func Fn1450(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,l,I,Y,n,Z,aa,ab,ac,o,ad,p,f,ae,af,ag int32
var q,ah,r,J,g,s,c,t,h,ai,aj,ak,al,am,an,u int32
var v,w,x,K,i,j,ao,ap,aq,ar,as,at,y,z,L,au int32
var N,O,P,b,k,d,e,av,Q,aw,ax,R,A,S,B,C int32
var D,T,U,E,F,V,ay,az,G,aA,W,H int32
X= *_i32(a,uint32(l1)+4)
switch X-3{case 0,1,2,3,4,5,6,7,8,9,10,11,12,14:goto f
case 13:H=0
goto c
case 15:goto g
default:}
l=0
if l1==l{n=l
goto d
}
I= *_i32(a,uint32(l1))
if I==0{n=l
goto d
}
Y= *_i32(a,uint32(I)+8)
n=Y
d:if n!=0{goto h
}
Z= *_i32(a,uint32(l1)+12)
Fn1767(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn15401(m,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn15363(m,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:if l2==0{goto i
}
G=1
aA= *_i32(a,uint32(l2)+8)
W=aA+G
if W==0{H=G
goto c
}
*_i32(a,uint32(l2)+8)=W
H=G
c:return H
f:base.Wasm_trap_unreachable()
for{}
h:Fn15401(m,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
g:o= *_i32(a,uint32(l0)+48)
if l1==o{goto j
}
if o==0{goto b
}
p=o
k:f= *_i32(a,uint32(p))
if f==0{goto e
}
if l1!=f{p=f
goto k
}
ae= *_i32(a,uint32(f))
*_i32(a,uint32(p))=ae
e: *_i32(a,uint32(l1))=0
af= *_i32(a,uint32(l0)+32)
Fn414(m,af,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
q=Fn11452(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+4)=0
*_i32(a,uint32(q))=l0
r=128
J=1
g=q
l:s=J-1
c=g+s<<3
t= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
ai= *_i32(a,uint32(h)+36)
if l1==ai{goto m
}
w=t
x=h
n:K= *_i32(a,uint32(x)+44)
if K!=0{goto o
}
N=w
O=x
p:P= *_i32(a,uint32(O)+12)
if P!=0{goto q
}
U=r
E=s
F=g
r:if E!=0{r=U
J=E
g=F
goto l
}
V=F
s:Fn11415(m,V)
a=m.M
ay=m.ExcPending
if ay==0{goto b
}
a:return 0
j:ad= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+48)=ad
goto e
m:if t==0{goto t
}
u=t
v=h
u: *_i32(a,uint32(v)+36)=u
w=u
x=v
goto n
t:aj= *_i32(a,uint32(l1)+8)
ak= *_i32(a,uint32(l1)+12)
al=Fn15353(m,h,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(c))
u=al
v=an
goto u
o:i=K
j=w
v:ao= *_i32(a,uint32(i)+36)
if l1==ao{goto w
}
z=j
x:L= *_i32(a,uint32(i)+24)
if L!=0{i=L
j=z
goto v
}
au= *_i32(a,uint32(c))
N=z
O=au
goto p
w:if j==0{goto y
}
y=j
z: *_i32(a,uint32(i)+36)=y
z=y
goto x
y:ap= *_i32(a,uint32(c))
aq= *_i32(a,uint32(l1)+8)
ar= *_i32(a,uint32(l1)+12)
as=Fn15353(m,ap,aq,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
y=as
goto z
q:b=r
k=P
d=s
e=g
A:av= *_i32(a,uint32(k)+4)
if av==1{goto B
}
B=b
C=d
D=e
C:T= *_i32(a,uint32(k)+24)
if T!=0{b=B
k=T
d=C
e=D
goto A
}
U=B
E=C
F=D
goto r
B:if b==d{goto D
}
R=b
A=e
E:S=A+d<<3
*_i32(a,uint32(S)+4)=N
*_i32(a,uint32(S))=k
B=R
C=d+1
D=A
goto C
D:if 357913940<uint32(b){V=e
goto s
}
Q=int32(uint32(b)>>1)+b
aw=Fn11463(m,e,Q<<3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
R=Q
A=aw
goto E
i:return 1
}
func Fn1552(m*base.Module,l0 int32)int32{a:=m.M
var h,j,d,k,H,al,am,I,an,e,J,b,f,i,K,ao int32
var ap,aq,ar,L,as,at,au,av,N,O,aw,ax,ay,az,l,aA int32
var aB,aC,g,aD,P,aE,aF,aG,Q,n,o,p,R,S,T,q int32
var U,r,V,s,t,u,W,X,Y,v,Z,w,aa,x,y,z int32
var ab,ac,ad,A,ae,B,af,aH,aI,ag,C,D,E,ah,ai,aj int32
var F,ak,G,c int32
var aJ,aK,aL int64
h=0
j= *(*int32)(unsafe.Add(a,_consts[5]))
d= *_i32(a,uint32(l0)+36)
if d==h{e=h
goto c
}
k= *_i32(a,uint32(d)+16)
if j==k{goto i
}
if k&1!=0{goto j
}
H=k
k:if H!=0{e=h
goto c
}
al= *_i32(a,uint32(d)+8)
am=Fn15581(m,al,j)
a=m.M
if am==0{e=h
goto c
}
I=1
an= *_i32(a,uint32(d)+16)
if an!=0{e=I
goto c
}
*_i32(a,uint32(d)+16)=j
e=I
c:J=e
l:if J==0{goto b
}
b= *_i32(a,uint32(l0)+8)
f=Fn37997(m,b)
a=m.M
switch f-2{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
default:}
b:return 0
i:J=1
goto l
j:H=0
goto k
a:return c
d:c=1
goto a
r:aL= *_i64(a,uint32(b))
if aL!=28268948331128674{goto b
}
goto d
s:aJ=int64(*_u8(a,uint32(b+8)))
aK= *_i64(a,uint32(b))
if aJ|(aK^8389765641417220450)!=0{goto b
}
goto d
q:af=1
aH= *_i32(a,uint32(b))
aI= *_i32(a,uint32(b+3))
if aH^1920298867|(aI^6644594)==0{c=af
goto a
}
ag=f+1
C=0
if ag==C{G=C
goto e
}
D=b
E=8764904
ah=ag
t:ai=int32(*_u8(a,uint32(D)))
aj=int32(*_u8(a,uint32(E)))
if ai==aj{goto u
}
G=ai-aj
e:if G==0{c=af
goto a
}
goto b
p:g=1
aD= *_i32(a,uint32(b))
P=b+4
aE=int32(*_u16(a,uint32(P)))
if aD^1700949349|(aE^100)==0{c=g
goto a
}
aF= *_i32(a,uint32(b))
aG=int32(*_u16(a,uint32(P)))
if aF^1970302569|(aG^116)==0{c=g
goto a
}
Q=f+1
n=0
if Q==n{r=n
goto f
}
o=b
p=8811066
R=Q
v:S=int32(*_u8(a,uint32(o)))
T=int32(*_u8(a,uint32(p)))
if S==T{goto w
}
r=S-T
f:if r==0{c=g
goto a
}
V=f+1
s=0
if V==s{w=s
goto g
}
t=b
u=8933358
W=V
x:X=int32(*_u8(a,uint32(t)))
Y=int32(*_u8(a,uint32(u)))
if X==Y{goto y
}
w=X-Y
g:if w==0{c=g
goto a
}
aa=f+1
x=0
if aa==x{B=x
goto h
}
y=b
z=8781093
ab=aa
z:ac=int32(*_u8(a,uint32(y)))
ad=int32(*_u8(a,uint32(z)))
if ac==ad{goto A
}
B=ac-ad
h:if B!=0{goto b
}
c=g
goto a
n:l=1
aA= *_i32(a,uint32(b))
if aA==7106403{c=l
goto a
}
aB= *_i32(a,uint32(b))
if aB==6778217{c=l
goto a
}
aC= *_i32(a,uint32(b))
if aC!=7496311{goto b
}
c=l
goto a
m:N=1
O=b+2
aw=int32(*_u8(a,uint32(O)))
ax=int32(*_u16(a,uint32(b)))
if aw|(ax^29282)==0{c=N
goto a
}
ay=int32(*_u8(a,uint32(O)))
az=int32(*_u16(a,uint32(b)))
if ay|(az^29288)!=0{goto b
}
c=N
goto a
o:i=1
K=b+4
ao=int32(*_u8(a,uint32(K)))
ap= *_i32(a,uint32(b))
if ao|(ap^1634038369)==0{c=i
goto a
}
aq=int32(*_u8(a,uint32(K)))
ar= *_i32(a,uint32(b))
if aq|(ar^1702060386)==0{c=i
goto a
}
L=b+4
as=int32(*_u8(a,uint32(L)))
at= *_i32(a,uint32(b))
if as|(at^1802398060)==0{c=i
goto a
}
au=int32(*_u8(a,uint32(L)))
av= *_i32(a,uint32(b))
if au|(av^1635018093)!=0{goto b
}
c=i
goto a
w:q=1
U=R-q
if U!=0{o=o+q
p=p+q
R=U
goto v
}
r=n
goto f
y:v=1
Z=W-v
if Z!=0{t=t+v
u=u+v
W=Z
goto x
}
w=s
goto g
A:A=1
ae=ab-A
if ae!=0{y=y+A
z=z+A
ab=ae
goto z
}
B=x
goto h
u:F=1
ak=ah-F
if ak!=0{D=D+F
E=E+F
ah=ak
goto t
}
G=C
goto e
}
func Fn1645(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,ah,o,z,ai,A,aj,r,B,C,D,ak,E,F,G,H int32
var al,am,c,s,I,an,ao,ap,h,J,aq,ar,K,b,p,g int32
var as,L,N,at,au,O,P,av,Q,R,i,S,aw,ax,ay,az int32
var T,d,U,aA,aB,aC,V,aD,aE,aF,aG,aH,W,X,aI,Y int32
var t,u,aJ,v,aK,Z,e,f,j,k,aL,aa,aM,aN,ab,q int32
var aO,ac,w,ad,ae,af,aP,x,l,n,aQ,ag,aR int32
y=0
ah=m.G0
o=ah-16
m.G0=o
z=1
ai= *_i32(a,uint32(l0)+28)
if ai!=z{goto l
}
r=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==6{goto m
}
C=1
if B==C{c=0
goto f
}
D=Fn11520(m,r,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if D!=0{c=D
goto f
}
E=9
F=r
G=C
H=5
n:Fn11503(m,E,G,0,H,F)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
a:m.G0=o+16
return
f:s= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(s-16))
if I==0{goto o
}
h= *_i32(a,uint32(I))
J= *_i32(a,uint32(s-12))
if J==0{goto g
}
aq=int32(*_u8(a,uint32(J)+24))
if aq!=2{goto g
}
if c!=0{goto p
}
b=0
q:p=0
g=h
h:as= *_i32(a,uint32(g)+4)
switch as-1{case 0:goto r
default:case 8,12:goto s
case 10,13:e=p
goto c
}
v= *_i32(a,uint32(g)+20)
if v==0{e=p
goto c
}
aK= *_i32(a,uint32(v)+4)
if aK==1{g=v
goto h
}
e=p
c:f=e
e:if f==0{goto a
}
j=Fn37997(m,f)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
aa=k+20
if j!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
aM=0
*_u8(a,uint32(j+aa))=uint8(aM)
goto a
m:am= *_i32(a,uint32(r))
c=am
goto f
l:A=1
Fn11502(m,A,A)
a=m.M
aj=m.ExcPending
if aj==0{E=z
F=y
G=y
H=0
goto n
}
b:return
o:an= *_i32(a,uint32(s)+16)
ao= *_i32(a,uint32(an)+4)
*_i32(a,uint32(o))=ao
Fn13876(m,0,9202913,o)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
goto a
g:aN= *_i32(a,uint32(h)+4)
switch aN-9{case 0,4:goto v
default:ad=h
}
w:if c!=0{goto x
}
ae=0
y:af=Fn15433(m,ad,ae)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if af==0{goto a
}
x= *_i32(a,uint32(af)+8)
if x==0{goto a
}
l=Fn37997(m,x)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
ag=n+20
if l!=0{goto z
}
A: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=n
aR=0
*_u8(a,uint32(l+ag))=uint8(aR)
goto a
p:ar= *_i32(a,uint32(c)+16)
if ar!=0{goto B
}
K=0
C:b=K
goto q
B:K=c
goto C
s:Z=Fn15418(m,g)
a=m.M
if Z!=0{g=Z
goto h
}
e=p
goto c
r:if b==0{goto i
}
L= *_i32(a,uint32(b)+16)
if L==3{goto D
}
O=L
E:if O!=5{goto i
}
P=5
av=Fn13678(m,b+20,P,8565601,P)
a=m.M
if av==0{f=9437078
goto e
}
i:Q=b+20
if b!=0{goto F
}
R=0
G:i=g
H:S= *_i32(a,uint32(i)+36)
if S==0{goto j
}
aw= *_i32(a,uint32(S)+12)
ax=Fn15581(m,aw,R)
a=m.M
if ax==0{goto j
}
ay= *_i32(a,uint32(i)+36)
az= *_i32(a,uint32(ay)+8)
f=az
goto e
D:N=3
at=Fn13678(m,b+20,N,8792038,N)
a=m.M
if at!=0{au= *_i32(a,uint32(b)+16)
O=au
goto E
}
f=8994066
goto e
F:R=Q
goto G
I:e=t
goto c
j:T= *_i32(a,uint32(i)+44)
if T!=0{goto J
}
K:t=0
u= *_i32(a,uint32(i)+20)
if u==t{e=t
goto c
}
aJ= *_i32(a,uint32(u)+4)
if aJ==1{i=u
goto H
}
goto I
J:d=T
L:U= *_i32(a,uint32(d)+36)
if U==0{goto d
}
aA= *(*int32)(unsafe.Add(a,_consts[6]))
aB=Fn1579(m,U,aA)
a=m.M
if aB==0{goto d
}
aC= *_i32(a,uint32(d)+36)
V= *_i32(a,uint32(aC)+12)
if b!=0{goto M
}
if V!=0{goto d
}
aG= *_i32(a,uint32(d)+8)
aH=Fn15581(m,aG,8565601)
a=m.M
if aH==0{goto d
}
N:W= *_i32(a,uint32(d)+12)
if W!=0{goto O
}
P:f=0
goto e
d:Y= *_i32(a,uint32(d)+24)
if Y!=0{d=Y
goto L
}
goto K
M:aD=Fn15581(m,V,8565601)
a=m.M
if aD==0{goto d
}
aE= *_i32(a,uint32(d)+8)
aF=Fn15581(m,aE,Q)
a=m.M
if aF!=0{goto N
}
goto d
O:X= *_i32(a,uint32(W)+40)
aI=int32(*_u8(a,uint32(X)))
if aI!=0{e=X
goto c
}
goto P
t:base.MemoryCopy(m,aa,f,j)
goto u
v:if h==0{goto k
}
ab= *_i32(a,uint32(h)+12)
if ab==0{goto k
}
q=ab
Q:aO= *_i32(a,uint32(q)+4)
if aO==1{goto R
}
ac= *_i32(a,uint32(q)+24)
if ac!=0{q=ac
goto Q
}
k:w=0
S:if w==0{goto a
}
ad=w
goto w
R:w=q
goto S
x:ae=c+20
goto y
z:base.MemoryCopy(m,ag,x,l)
goto A
}
func Fn1718(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,b,d,p,j,g,q,k,r,e,l,s,t,u,h,v int32
var w,x,y,z,c,A,B,n,i,C,f,D,E,F int32
o= *_i32(a,uint32(l1)+4)
if o==11{goto h
}
if l1==l3{goto i
}
c=l3
j:Fn15401(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto k
}
*_i32(a,uint32(l1)+24)=c
i= *_i32(a,uint32(c)+28)
if i!=0{goto l
}
m: *_i32(a,uint32(c)+28)=l1
C= *_i32(a,uint32(l2)+12)
if C!=c{goto b
}
*_i32(a,uint32(l2)+12)=l1
b: *_i32(a,uint32(l1)+20)=l2
f= *_i32(a,uint32(l2)+32)
if f==0{goto e
}
D= *_i32(a,uint32(l1)+4)
if D!=14{goto e
}
*_i32(a,uint32(l1)+20)=f
*_i32(a,uint32(f)+44)=l1
return
h:b= *_i32(a,uint32(l1)+12)
if b==0{goto c
}
d= *_i32(a,uint32(l1)+16)
if l3==0{goto n
}
*_i32(a,uint32(d)+24)=l3
g= *_i32(a,uint32(l3)+28)
if g!=0{goto o
}
p: *_i32(a,uint32(l3)+28)=d
q= *_i32(a,uint32(l2)+12)
if q!=l3{goto d
}
*_i32(a,uint32(l2)+12)=b
d:k= *_i32(a,uint32(l1)+12)
if k==0{goto f
}
r= *_i32(a,uint32(l1)+16)
e=k
q: *_i32(a,uint32(e)+20)=l2
if e==r{goto f
}
l= *_i32(a,uint32(e)+24)
if l!=0{e=l
goto q
}
f:if l0!=0{goto r
}
s:t= *_i32(a,uint32(l2)+32)
Fn1776(m,t,b,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
t:h= *_i32(a,uint32(l2)+32)
if h==0{goto c
}
v= *_i32(a,uint32(b)+4)
if v!=14{goto c
}
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(h)+44)=b
c:w= *_i32(a,uint32(l1))
if w==0{goto u
}
*_i64(a,uint32(l1)+12)=0
return
n:p= *_i32(a,uint32(l2)+12)
if p==0{*_i32(a,uint32(l2)+12)=b
*_i32(a,uint32(l2)+16)=d
goto d
}
j= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+28)=j
*_i32(a,uint32(j)+24)=b
*_i32(a,uint32(l2)+16)=d
goto d
o: *_i32(a,uint32(b)+28)=g
*_i32(a,uint32(g)+24)=b
goto p
r:s=int32(*_u8(a,uint32(l0)+24))
if s==2{goto t
}
goto s
a:return
u:x= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[x].(func(*base.Module,int32))(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
i:z= *_i32(a,uint32(l1)+24)
c=z
goto j
k:B= *_i32(a,uint32(l2)+12)
if B==0{*_i32(a,uint32(l2)+12)=l1
*_i32(a,uint32(l2)+16)=l1
goto b
}
n= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(l1)+28)=n
*_i32(a,uint32(n)+24)=l1
*_i32(a,uint32(l2)+16)=l1
goto b
l: *_i32(a,uint32(l1)+28)=i
*_i32(a,uint32(i)+24)=l1
goto m
e:if l0!=0{goto v
}
g:Fn1775(m,f,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
w:return
v:E=int32(*_u8(a,uint32(l0)+24))
if E==2{goto w
}
goto g
goto g
}
func Fn1786(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,h,l,i,t,c,d,u,o,v,w,x,n,e,f,y int32
var p,z,j,A,b,g,B,q,C,D,E,F,k,G,r,H int32
var I,J,K int32
s=m.G0
h=s-16
m.G0=h
l= *_i32(a,uint32(l0)+4)
if uint32(l)<=8{goto e
}
f:i=Fn15408(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if i==0{goto c
}
c=Fn37997(m,i)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
o=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1))=d
v=0
*_u8(a,uint32(o+c))=uint8(v)
*_i32(a,uint32(l1)+8)=262
w= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[w].(func(*base.Module,int32))(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
b:m.G0=h+16
return
c:if l2!=0{goto i
}
*_i32(a,uint32(l1)+8)=6
K= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(l1))=K
goto b
j:j=Fn449(m,l0,h+15)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=Fn37997(m,j)
a=m.M
if 2<=uint32(b){goto k
}
if b==0{goto l
}
E=int32(*_u8(a,uint32(j)))
F= *_i32(a,uint32(E<<2)+uint32(_consts[7]))
k=F
d: *_i32(a,uint32(l1))=k
G= *_i32(a,uint32(k)+4)
if G&64!=0{goto m
}
r=262
n: *_i32(a,uint32(l1)+8)=r
H=int32(*_u8(a,uint32(h)+15))
if H!=1{goto b
}
I= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[I].(func(*base.Module,int32))(m,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
o:n= *_i32(a,uint32(l0)+40)
if n==0{goto c
}
e=Fn37997(m,n)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
p=f+20
if e!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
z=0
*_u8(a,uint32(p+e))=uint8(z)
goto b
e:if int32(1)<<(uint(l)%32)&408!=0{goto o
}
if l==2{goto j
}
goto f
a:return
g:base.MemoryCopy(m,o,i,c)
goto h
p:base.MemoryCopy(m,p,n,e)
goto q
k:g=Fn11465(m,b,1,24)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(g)+16)=b
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
q=g+20
if b!=0{goto r
}
s:C=0
*_u8(a,uint32(b+q))=uint8(C)
k=g
goto d
r:base.MemoryCopy(m,q,j,b)
goto s
l:D= *(*int32)(unsafe.Add(a,_consts[3]))
k=D
goto d
m:r=6
goto n
i: *_i32(a,uint32(l1)+8)=1
goto b
}
func Fn1966(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,C,b,D,E,F,G,i,j,H,e,I,J,K,L,k int32
var f,l,n,N,g,s,O,P,o,t,p,Q,q,R,S,u int32
var T,v,w,x,U,y,z,V,h,W,X,A,r,Y,Z,aa int32
var c,ab,B int32
_=R
d= *_i32(a,uint32(l0))
C=m.G0
b=C-16
m.G0=b
*_i64(a,uint32(b)+8)=0
D= *_i32(a,uint32(d)+12)
switch D{case 0:goto e
case 1:goto f
default:}
k= *_i32(a,uint32(d)+8)
f= *_i32(a,uint32(d))
if l1==0{goto c
}
if l2==0{goto c
}
l=k<<5
g:n=l-32
N=int32(*_u8(a,uint32(l+f-24)))
if N==0{l=n
goto g
}
g=f
s=n
h:O=int32(*_u8(a,uint32(g+8)))
if O!=0{goto i
}
j:y=32
z=s-y
if z!=0{g=g+y
s=z
goto h
}
Fn1917(m,b+8,f+n)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d:r= *_i32(a,uint32(b)+8)
if r==0{goto k
}
Y= *_i32(a,uint32(r)+16)
Z=0
*_u8(a,uint32(r+Y)+20)=uint8(Z)
aa= *_i32(a,uint32(b)+8)
c=aa
b:m.G0=b+16
*_i32(a,uint32(l3))=c
ab= *_i32(a,uint32(c)+4)
if ab&64!=0{goto l
}
B=262
m: *_i32(a,uint32(l3)+8)=B
return
f:F= *_i32(a,uint32(d))
G= *_i32(a,uint32(d)+8)
i=F+G<<5
n:j=i-32
H=int32(*_u8(a,uint32(i-24)))
switch H{case 0:i=j
goto n
default:case 6:goto o
}
K=Fn13655(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=K
goto b
e:E= *(*int32)(unsafe.Add(a,_consts[3]))
c=E
goto b
o:e= *_i32(a,uint32(j))
I=int32(*_u8(a,uint32(e)+4))
if I&64!=0{c=e
goto b
}
J= *_i32(a,uint32(e))
*_i32(a,uint32(e))=J+1
c=e
goto b
a:return
c:if k==0{goto d
}
h=f
p:W=int32(*_u8(a,uint32(h+8)))
if W!=0{goto q
}
r:A=h+32
if uint32(A)<uint32(f+k<<5){h=A
goto p
}
goto d
i:Fn1917(m,b+8,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o= *_i32(a,uint32(b)+8)
if o!=0{goto s
}
q=l2
t:R=Fn13743(m,b+8,q,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u= *_i32(a,uint32(b)+8)
T= *_i32(a,uint32(u)+16)
v=q
w=u
x=T
u:if l2!=0{goto v
}
w:U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(U)+16)=v
goto j
s:t= *_i32(a,uint32(o)+16)
p=t+l2
Q= *_i32(a,uint32(b)+12)
if uint32(p)<uint32(Q){v=p
w=o
x=t
goto u
}
q=p
goto t
v:base.MemoryCopy(m,w+x+20,l1,l2)
goto w
q:Fn1917(m,b+8,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto r
k:c=0
goto b
l:B=6
goto m
}
func Fn2396(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,u,v,w,c,x,y,z,A,B,j,k int32
var f,C,l,D,E,F,G,H,I,J,K,L,N,O,P,Q int32
var h,d,n,i,o,g,p,R,e int64
_,_,_=y,G,N
q=m.G0
b=q-96
m.G0=b
*_i64(a,uint32(b)+64)=2
*_i64(a,uint32(b)+56)=0
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+44))=b+56
*_i32(a,uint32(b+40))=b- -64
*_i32(a,uint32(b+36))=b+76
*_i32(a,uint32(b+32))=b+84
s= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+20)=s
*_i32(a,uint32(b)+28)=b+80
*_i32(a,uint32(b)+24)=b+88
*_i32(a,uint32(b)+16)=b+92
t=Fn11538(m,r,8792692,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+92)
w= *_i32(a,uint32(v))
c= *_i32(a,uint32(w-8))
if c==0{goto f
}
h= *_i64(a,uint32(b)+64)
if uint64(h-3)<=18446744073709551613{goto g
}
B= *_i32(a,uint32(b)+84)
if h==1{goto h
}
j=9137603
i:k=0
f=Fn11241(m,B,j,8,k,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if f==0{goto j
}
d= *_i64(a,uint32(b)+56)
l= *_i32(a,uint32(c)+uint32(_consts[10]))
if l!=0{goto d
}
if d!= -1{goto d
}
n=0
*_i64(a,uint32(b)+56)=n
e=n
c:I= *_i32(a,uint32(b)+88)
J= *_i32(a,uint32(b)+80)
K=Fn2424(m,c,I,J,f,base.I32_wrap_i64(h),e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn11207(m,f,3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if K==0{goto k
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b+96
return
a:return
f:x= *(*int32)(unsafe.Add(a,_consts[9]))
y=Fn11970(m,x,9048492,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
g:Fn11511(m,4,9168283,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:j=8472522
goto i
j: *_i32(a,uint32(l1)+8)=2
goto b
d:if l==0{e=d
goto c
}
if d==0{e=d
goto c
}
if d== -1{goto l
}
p=d
m:G=Fn11225(m,f,p,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
R= *_i64(a,uint32(b)+56)
e=R
goto c
l:D= *_i32(a,uint32(b)+88)
E= *_i32(a,uint32(b)+80)
i=Fn2426(m,c,D,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o=0
if o<i{goto n
}
g=o
o: *_i64(a,uint32(b)+56)=g
if i<=0{e=g
goto c
}
p=g
goto m
n:g=i
goto o
k:P=int32(*_u8(a,uint32(c)+148))
if P!=0{goto p
}
e: *_i32(a,uint32(l1)+8)=2
goto b
p: *_i32(a,uint32(b))=c+148
Fn10898(m,0,2,8635152,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn3300(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,v,b,w,i,j,x,e,y,z,k,l,A,n,o,p int32
var q,B,f,C,D,r,E,F,G,H,I,J,K,L,N,O int32
var s,g,P,h,Q,t,R,S,T,U,V,d,W,X,Y,Z int32
var u,aa,ab,ac,ad int32
_,_,_=J,aa,ac
c=0
v=m.G0
b=v-144
m.G0=b
Fn3096(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i= *_i32(a,uint32(l0)+28)
if uint32(i-3)<=4294967293{goto e
}
e=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y==6{goto f
}
k=1
l=Fn11520(m,e,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l!=0{f=l
goto c
}
n=9
o=4
p=e
q=k
g:Fn11503(m,n,q,0,o,p)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h:m.G0=b+144
return
a:return
c:C= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+140)=0
D=2
*_u16(a,uint32(b)+80)=uint16(D)
r=26254004
*_i32(a,uint32(b)+76)=r
E=Fn3115(m,b+76,f+20,C,b+140)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto i
}
I=2
*_u16(a,uint32(b)+16)=uint16(I)
*_i32(a,uint32(b)+12)=r
J=Fn33589(m,b+76,b+12,b+11,b+140)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+140)
*(*int32)(unsafe.Add(a,_consts[11]))=L
N= *_i32(a,uint32(b)+140)
if 0<N{goto j
}
s=int32(*_u16(a,uint32(b)+16))
g=base.I32_extend16_s(s)
if s&17!=0{h=0
goto d
}
if g&2!=0{h=b+18
goto d
}
P= *_i32(a,uint32(b)+28)
h=P
d:Q= *_i32(a,uint32(b)+20)
if g<0{goto k
}
t=g>>5
l:R=Fn3090(m,h,t,b+140)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(b)+140)
*(*int32)(unsafe.Add(a,_consts[11]))=T
U= *_i32(a,uint32(b)+140)
if 0<U{goto m
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=R
if i==1{goto b
}
d= *_i32(a,uint32(l0)+64)
W= *_i32(a,uint32(d)+24)
if W!=0{goto n
}
Fn13804(m,d+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(b)+11))
if Z!=0{goto o
}
u=2
p: *_i32(a,uint32(d)+16)=u
b:aa=Fn35521(m,b+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q:ac=Fn35521(m,b+76)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto h
e:j=1
Fn11502(m,j,2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
n=j
o=c
p=c
q=c
goto g
f:z= *_i32(a,uint32(e))
f=z
goto c
i:G= *_i32(a,uint32(b)+140)
Fn3101(m,G,9383050)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto q
j:Fn3097(m,0,9314161)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:t=Q
goto l
m:Fn3097(m,0,9383050)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:Fn11615(m,d,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
o:u=3
goto p
}
func Fn3940(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,g,T,U,V,v,h,W,w,X,x,y,Y,z,i int32
var Z,A,aa,B,C,ab,l,D,d,E,j,ac,c,ad,e,ae int32
var af,ag,ah,F,ai,aj,G,H,n,I,J,ak,al,K,L,q int32
var am,an,o,ao,p,r,N,O,f,P,k,ap,Q,aq,R,S int32
var ar,s,t int32
var as int64
u=0
as= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l0)+40)=as
b= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(l1)+16)
if g==T{goto h
}
if l2!=0{goto i
}
if uint32(b)<198{l=b
goto a
}
if b!=198{goto j
}
z=0
k:if 197<uint32(b){goto l
}
i=b*40+21704512
m:if i==0{goto n
}
Z= *_i32(a,uint32(g)+92)
A= *_i32(a,uint32(i)+20)
if 17<=uint32(A){goto o
}
B=i
p:C=Fn4332(m,Z,0,B,A)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if C!=0{l=C
goto a
}
return 2
c: *_i32(a,uint32(l0)+8)=t
return 0
h: *_i32(a,uint32(l0)+4)=b
U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=U
V= *_i32(a,uint32(l1)+8)
t=V
goto c
a: *_i32(a,uint32(l0)+4)=l
D=8
d= *_i32(a,uint32(l1)+12)
if uint32(d)<uint32(D){N=d
goto f
}
if d!=8{goto q
}
E=0
r:if 7<uint32(d){goto s
}
j=d*40+21699664
t:if j==0{s=D
goto d
}
ac= *_i32(a,uint32(g)+104)
c= *_i32(a,uint32(j)+20)
if 17<=uint32(c){goto u
}
e=j
v:if e==0{p=u
goto e
}
if c==0{p=u
goto e
}
ae=21698832
af=int32(*_u8(a,uint32(e+c-1)))
ag=int32(*_u8(a,uint32(af)+uint32(_consts[12])))
ah=int32(*_u8(a,uint32(e)))
F=int32(*_u8(a,uint32(ah)+uint32(_consts[12])))
ai= *(*int32)(unsafe.Add(a,_consts[13]))
aj=base.I32_rem_u_s(ag*(F*F)+c,ai)
G=aj<<4
H= *_i32(a,uint32(G)+uint32(_consts[14]))
if H==0{goto g
}
n=G+21698848
I=H
w:J= *_i32(a,uint32(n)+8)
if c==J{goto x
}
if uint32(c)<uint32(J){goto g
}
y:al= *_i32(a,uint32(n)+12)
K=al<<4
L= *_i32(a,uint32(K)+uint32(_consts[15]))
if L!=0{n=ae+K
I=L
goto w
}
g:q=0
z:if q!=0{goto A
}
an= *(*int32)(unsafe.Add(a,_consts[16]))
o=Fn3771(m,ac,an,e,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if uint32(o)<9{p=0
goto e
}
*_i32(a,uint32(o)+28)=o
p=o
e:r=p
B:if r!=0{N=r
goto f
}
return 2
i:if uint32(b)<37{l=b
goto a
}
if b!=37{goto C
}
v=0
D:if 36<uint32(b){goto E
}
h=b*40+21376448
F:if h==0{goto G
}
W= *_i32(a,uint32(g)+96)
w= *_i32(a,uint32(h)+20)
if 17<=uint32(w){goto H
}
x=h
I:y=Fn3921(m,W,x,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if y!=0{l=y
goto a
}
return 2
C:v=b
goto D
E:h=v
goto F
G:return 8
H:X= *_i32(a,uint32(h))
x=X
goto I
b:return 0
j:z=b
goto k
l:i=z
goto m
n:return 8
o:aa= *_i32(a,uint32(i))
B=aa
goto p
d:return s
f: *_i32(a,uint32(l0)+12)=N
O=8
f= *_i32(a,uint32(l1)+8)
if uint32(f)<uint32(O){t=f
goto c
}
if f!=8{goto J
}
P=0
K:if 7<uint32(f){goto L
}
k=f*40+21699984
M:if k==0{s=O
goto d
}
ap= *_i32(a,uint32(g)+100)
Q= *_i32(a,uint32(k)+20)
if 17<=uint32(Q){goto N
}
R=k
O:S=Fn4326(m,ap,R,Q)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if S!=0{t=S
goto c
}
s=1
goto d
q:E=d
goto r
s:j=E
goto t
u:ad= *_i32(a,uint32(j))
e=ad
goto v
x:ak=Fn3799(m,I,e,c)
a=m.M
if ak==0{goto y
}
q=n
goto z
A:am= *_i32(a,uint32(q)+4)
r=am
goto B
J:P=f
goto K
L:k=P
goto M
N:aq= *_i32(a,uint32(k))
R=aq
goto O
}
func Fn4516(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,u,b,v,w,x,i,y,z,j,A,B,C,D,k,E int32
var F,g,G,H,I,J,l,K,n,f,L,N,O,h,d,P int32
var Q,o,R,S,T,U,V,W,X,p,q,Y,Z,aa,c,ab int32
var r,s,t,ac int32
_,_=B,Y
e=0
u=m.G0
b=u-48
m.G0=b
*_i32(a,uint32(b)+40)=e
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(b)+28)=e
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+28
*_i32(a,uint32(b)+12)=b+36
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+44
w=Fn11538(m,v,9600333,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
i= *_i32(a,uint32(b)+40)
if i==0{goto c
}
y= *_i32(a,uint32(b)+32)
if y!=0{goto c
}
Fn11516(m,2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+48
return
a:return
c:j= *_i32(a,uint32(b)+36)
if j!=0{goto e
}
k= *(*int32)(unsafe.Add(a,_consts[17]))
E= *_i32(a,uint32(k)+104)
*_i32(a,uint32(b)+20)=E
F= *_i32(a,uint32(k)+108)
*_i32(a,uint32(b)+24)=F
g=i
f:if g==0{goto g
}
H= *_i32(a,uint32(b)+32)
I= *_i32(a,uint32(b)+20)
J= *_i32(a,uint32(b)+24)
l=Fn4502(m,g,H,I,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(n)+96)=l
if l!=0{f=n
goto d
}
*_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(b)+20)=0
A= *_i32(a,uint32(b)+28)
B=Fn4511(m,j,A,b+20,b+24)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+40)
g=D
goto f
d:L=int32(*_u8(a,uint32(f)+80))
if L!=1{goto h
}
h=f
i:d= *_i32(a,uint32(b)+44)
*_i32(a,uint32(h)+72)=d
P=int32(*_u8(a,uint32(d)+4))
if P&64!=0{goto j
}
Q= *_i32(a,uint32(d))
*_i32(a,uint32(d))=Q+1
o=262
k: *_i32(a,uint32(h)+80)=o
R= *_i32(a,uint32(d)+16)
S= *(*int32)(unsafe.Add(a,_consts[17]))
T= *_i32(a,uint32(S)+8)
U=Fn4448(m,d+20,R,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto l
}
W= *_i32(a,uint32(b)+44)
X= *_i32(a,uint32(W)+16)
p=X
q=2
m:Y=27983556
Z= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(Z)+92)=p
*_i32(a,uint32(l1)+8)=q
aa= *(*int32)(unsafe.Add(a,_consts[17]))
c= *_i32(a,uint32(aa)+100)
if c==0{goto b
}
if c==0{goto n
}
ab= *_i32(a,uint32(c))
if 0<ab{goto o
}
p:t= *_i32(a,uint32(c)+16)
if t!=0{goto q
}
r:Fn38023(m,c)
a=m.M
n:ac= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(ac)+100)=0
goto b
g:G= *(*int32)(unsafe.Add(a,_consts[17]))
f=G
goto d
h:Fn13803(m,f+72)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[17]))
h=O
goto i
j:o=6
goto k
l:p=0
q=3
goto m
o:r= *_i32(a,uint32(c)+8)
if r!=0{goto s
}
t:s= *_i32(a,uint32(c)+12)
if s!=0{goto u
}
v: *_i32(a,uint32(c))=0
goto p
s:Fn38023(m,r)
a=m.M
goto t
u:Fn38023(m,s)
a=m.M
goto v
q:Fn36221(m,t)
a=m.M
*_i32(a,uint32(c)+16)=0
goto r
}
func Fn4749(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,j,h,f,g,k,d,r,e,s,t,u,v,w,x,y int32
var z,A,B,C,D,l,E,n,i,b,c,F,o,p,G,H int32
var I,J,K,L int32
q= *_i32(a,uint32(l1))
switch q-2{case 0,3:f=23254500
g=l1
goto g
default:}
j= *_i32(a,uint32(l0))
if 5<uint32(j){h=l1
goto c
}
if int32(1)<<(uint(j)%32)&44==0{h=l1
goto c
}
h=23254500
c:f=l0
g=h
g:if f==g{goto h
}
i:d= *_i32(a,uint32(g))
if d==1{goto j
}
e= *_i32(a,uint32(f))
if e!=1{goto k
}
u= *_i32(a,uint32(g)+28)
b=u
a:if b==0{goto l
}
c=Fn11441(m)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
*_i32(a,uint32(c)+40)=l1
*_i32(a,uint32(c)+36)=l0
o=0
*_i32(a,uint32(c)+52)=o
*_i64(a,uint32(c)+44)=270582939649
*_i32(a,uint32(c)+24)=l3
*_i32(a,uint32(c)+20)=o
if l2!=0{goto m
}
p=3544
n: *_i32(a,uint32(c)+16)=p
G= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=G
H= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+8)=H
I= *_i32(a,uint32(b)+20)
*_i32(a,uint32(c)+12)=I
J= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+4)=J
K= *_i32(a,uint32(b)+8)
m.T0[K].(func(*base.Module,int32))(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto d
}
return c
b:b=i
goto a
h:k=23254596
if f==23254624{i=k
goto b
}
if f==23254500{i=k
goto b
}
goto i
j:r= *_i32(a,uint32(f)+24)
b=r
goto a
e:v= *(*int32)(unsafe.Add(a,_consts[18]))
if v!=e{goto f
}
w= *(*int32)(unsafe.Add(a,_consts[19]))
if w!=d{goto f
}
b=22573004
goto a
k:s= *(*int32)(unsafe.Add(a,_consts[20]))
if s!=e{goto e
}
t= *(*int32)(unsafe.Add(a,_consts[21]))
if t!=d{goto e
}
b=22572976
goto a
f:x= *(*int32)(unsafe.Add(a,_consts[22]))
if x!=e{goto o
}
y= *(*int32)(unsafe.Add(a,_consts[23]))
if y==d{b=23254416
goto a
}
o:z= *(*int32)(unsafe.Add(a,_consts[24]))
if z!=e{goto p
}
A= *(*int32)(unsafe.Add(a,_consts[25]))
if A==d{b=23240576
goto a
}
p:B= *(*int32)(unsafe.Add(a,_consts[26]))
if B!=e{goto q
}
C= *(*int32)(unsafe.Add(a,_consts[27]))
if C==d{b=23240604
goto a
}
q:D= *(*int32)(unsafe.Add(a,_consts[28]))
if D==d{goto r
}
l=0
s:E= *(*int32)(unsafe.Add(a,_consts[29]))
if E==e{goto t
}
n=0
u:i=n
goto b
r:l=23254596
goto s
t:n=l
goto u
l:return 0
d:return 0
m:p=l2
goto n
}
func Fn4941(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,b,f,s,t,u,g,v,w,x,d,e,y,z int32
var A,B,C,D,E,c,h,F,G,H,i,I,J,K,L,N int32
var O,P,Q,R,S,j,T,U,V,W,X,k,Y,Z,aa,ab int32
var ac,l,ad,ae,af,ag,ah,n,ai,aj,ak,al,am,o int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-112
m.G0=b
f=0
*_i32(a,uint32(b)+108)=f
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+52)=u
*_i32(a,uint32(b- -64))=b+100
*_i32(a,uint32(b+68))=b+88
*_i32(a,uint32(b+72))=b+96
*_i32(a,uint32(b+76))=b+84
*_i32(a,uint32(b)+48)=b+108
*_i32(a,uint32(b)+56)=b+104
*_i32(a,uint32(b)+60)=b+92
if t==8{goto e
}
g=f
f:v=Fn11539(m,s,g,9600038,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+108)
d= *_i32(a,uint32(x))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
B= *_i32(a,uint32(e)+8)
if uint32(B)<=1{goto h
}
c= *_i32(a,uint32(e))
h= *_i32(a,uint32(c))
if h==0{goto i
}
i= *_i32(a,uint32(h))
I= *_i32(a,uint32(b)+104)
J= *_i32(a,uint32(b)+100)
K= *_i32(a,uint32(b)+96)
L= *_i32(a,uint32(b)+88)
N= *_i32(a,uint32(i)+864)
O= *_i32(a,uint32(N)+64)
P=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,i,I,J,K,0,L)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if R&1==0{goto c
}
S= *_i32(a,uint32(c))
j= *_i32(a,uint32(S))
T= *_i32(a,uint32(j)+864)
U= *_i32(a,uint32(T)+68)
V=m.T0[U].(func(*base.Module,int32)int32)(m,j)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto c
}
X= *_i32(a,uint32(c))
k= *_i32(a,uint32(X))
Y= *_i32(a,uint32(k)+864)
Z= *_i32(a,uint32(Y)+76)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c))
l= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(l)+864)
ae= *_i32(a,uint32(ad)+68)
af=m.T0[ae].(func(*base.Module,int32)int32)(m,l)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(c))
n= *_i32(a,uint32(ah))
ai= *_i32(a,uint32(n)+864)
aj= *_i32(a,uint32(ai)+72)
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,n)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn5089(m,aa,af,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c:if P!=0{goto j
}
o=3
k: *_i32(a,uint32(l1)+8)=o
b:m.G0=b+112
return
d:base.Wasm_trap_unreachable()
for{}
e:g=l0+16
goto f
a:return
g:y= *_i32(a,uint32(d)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b))=z
Fn13876(m,0,9048228,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:C= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+16)=D
Fn13876(m,0,9022407,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:F= *_i32(a,uint32(d)+16)
G= *_i32(a,uint32(F)+4)
*_i32(a,uint32(b)+32)=G
Fn13876(m,0,9022407,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:o=2
goto k
}
func Fn5017(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,d,b,v,w,x,h,y,z,A,e,f,B,C,D int32
var E,F,G,H,c,i,I,J,K,j,L,N,k,O,P,l int32
var Q,R,S,T,U,n,V,W,X,Y,Z,o,aa,ab,ac,ad int32
var ae,p,af,ag,ah,ai,aj,ak,q,al,am,an,ao,ap,g,aq int32
var ar,r,as int32
var s int64
t=m.G0
u=m.G4
if t-u<65536{goto e
}
d=m.G0
b=d+ -64
m.G0=b
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+52)=x
*_i32(a,uint32(b)+48)=d+ -4
if w==8{goto f
}
h=0
g:y=Fn11539(m,v,h,9242667,d+-16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(A))
f= *_i32(a,uint32(e-8))
if f==0{goto h
}
E= *_i32(a,uint32(f)+8)
if uint32(E)<=1{goto i
}
c= *_i32(a,uint32(f))
i= *_i32(a,uint32(c))
if i==0{goto j
}
j= *_i32(a,uint32(i))
L= *_i32(a,uint32(j)+864)
N= *_i32(a,uint32(L)+24)
k=m.T0[N].(func(*base.Module,int32)int32)(m,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s= *(*int64)(unsafe.Add(a,_consts[31]))
if k==0{goto k
}
if s&4!=0{goto l
}
c:g=Fn11470(m,1,12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(g)+8)=2
*_i32(a,uint32(g))=k
ar= *(*int32)(unsafe.Add(a,_consts[32]))
r=Fn5112(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=r
*_i32(a,uint32(r-8))=g
b:m.G0=b- -64
return
e:base.Wasm_trap_unreachable()
for{}
f:h=l0+16
goto g
a:return
h:B= *_i32(a,uint32(e)+16)
C= *_i32(a,uint32(B)+4)
*_i32(a,uint32(b))=C
Fn13876(m,0,9048228,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:F= *_i32(a,uint32(e)+16)
G= *_i32(a,uint32(F)+4)
*_i32(a,uint32(b)+16)=G
Fn13876(m,0,9022407,d+-48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:I= *_i32(a,uint32(e)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(b)+32)=J
Fn13876(m,0,9022407,d+-32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
k:if s&1==0{goto d
}
P= *_i32(a,uint32(c))
l= *_i32(a,uint32(P))
Q= *_i32(a,uint32(l)+864)
R= *_i32(a,uint32(Q)+68)
S=m.T0[R].(func(*base.Module,int32)int32)(m,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto d
}
U= *_i32(a,uint32(c))
n= *_i32(a,uint32(U))
V= *_i32(a,uint32(n)+864)
W= *_i32(a,uint32(V)+76)
X=m.T0[W].(func(*base.Module,int32)int32)(m,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(c))
o= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(o)+864)
ab= *_i32(a,uint32(aa)+68)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,o)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(c))
p= *_i32(a,uint32(ae))
af= *_i32(a,uint32(p)+864)
ag= *_i32(a,uint32(af)+72)
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,p)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn5089(m,X,ac,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
goto b
l:ak= *_i32(a,uint32(c))
q= *_i32(a,uint32(ak))
al= *_i32(a,uint32(q)+864)
am= *_i32(a,uint32(al)+136)
an=m.T0[am].(func(*base.Module,int32)int32)(m,q)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn5090(m,8404477,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
goto c
}
func Fn5034(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,D,b,E,F,G,l,H,I,J,g,h,K,L,N int32
var O,P,Q,R,S,n,T,i,U,V,W,X,o,Y,Z,aa int32
var ab,p,ac,q,ad,ae,c,r,af,ag,s,ah,t,ai,u,v int32
var e,aj,w,j,d,k,ak,x,al,am,y,an,z,ao,ap int32
var A,f,aq,ar int64
B=m.G0
C=m.G4
if B-C<65536{goto g
}
D=m.G0
b=D-80
m.G0=b
*_i64(a,uint32(b)+48)=0
E= *_i32(a,uint32(l0)+28)
F=int32(*_u8(a,uint32(l0)+24))
G= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+36)=G
*_i32(a,uint32(b)+32)=b+76
*_i32(a,uint32(b)+40)=b+48
if F==8{goto h
}
l=0
i:H=Fn11539(m,E,l,8784391,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto b
}
J= *_i32(a,uint32(b)+76)
g= *_i32(a,uint32(J))
h= *_i32(a,uint32(g-8))
if h==0{goto j
}
O= *_i32(a,uint32(h)+8)
if uint32(O)<=1{goto k
}
A= *_i64(a,uint32(b)+48)
if A<0{goto l
}
i= *_i32(a,uint32(h))
U= *_i32(a,uint32(i)+60)
V=m.T0[U].(func(*base.Module,int32)int32)(m,i)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if uint64(base.I64_extend_i32_u(V))<=uint64(A){goto m
}
Fn5127(m,b+56,i,2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*_u8(a,uint32(b)+64))
if aa!=7{goto n
}
c= *_i32(a,uint32(b)+56)
f= *_i64(a,uint32(b)+48)
r=0
af=int32(*_u8(a,uint32(c)+8))
if af&4!=0{goto o
}
t= *_i32(a,uint32(c)+16)
ai= *_i32(a,uint32(c)+12)
u= *_i32(a,uint32(t+(ai|base.I32_wrap_i64(f))<<2))
if u== -1{j=r
goto c
}
v=u
p:e=v+t
ar= *_i64(a,uint32(e)+16)
if ar!=f{goto d
}
aj= *_i32(a,uint32(e)+24)
if aj!=0{goto d
}
d=e
e:k= *_i32(a,uint32(d))
ak= *_i32(a,uint32(d)+4)
x= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=k
if x&65280!=0{goto q
}
r:am=int32(*_u8(a,uint32(b)+65))
if am==0{goto b
}
y= *_i32(a,uint32(b)+56)
an= *_i32(a,uint32(y))
z=an-1
*_i32(a,uint32(y))=z
if z!=0{goto b
}
ao= *_i32(a,uint32(b)+56)
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:m.G0=b+80
return
g:base.Wasm_trap_unreachable()
for{}
h:l=l0+16
goto i
a:return
j:K= *_i32(a,uint32(g)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(b))=L
Fn13876(m,0,9048228,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
k:P= *_i32(a,uint32(g)+16)
Q= *_i32(a,uint32(P)+4)
*_i32(a,uint32(b)+16)=Q
Fn13876(m,0,9022407,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
l:S=int32(*_u8(a,uint32(l0)+24))
if S==8{goto s
}
n=2
t:Fn11511(m,n,9434711,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
s:n=1
goto t
m:X=int32(*_u8(a,uint32(l0)+24))
if X==8{goto u
}
o=2
v:Fn11511(m,o,8508940,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
u:o=1
goto v
n:ab=int32(*_u8(a,uint32(b)+65))
if ab==0{goto f
}
p= *_i32(a,uint32(b)+56)
ac= *_i32(a,uint32(p))
q=ac-1
*_i32(a,uint32(p))=q
if q!=0{goto f
}
ad= *_i32(a,uint32(b)+56)
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
c:d=j
goto e
o:aq=int64(*_u32(a,uint32(c)+20))
if uint64(f)<uint64(aq){goto w
}
x:d=0
goto e
w:ag= *_i32(a,uint32(c)+16)
s=ag+base.I32_wrap_i64(f)<<4
ah=int32(*_u8(a,uint32(s)+8))
if ah!=0{j=s
goto c
}
goto x
y:j=r
goto c
d:w= *_i32(a,uint32(e)+12)
if w!= -1{v=w
goto p
}
goto y
q:al= *_i32(a,uint32(k))
*_i32(a,uint32(k))=al+1
goto r
}
func Fn5258(m*base.Module,l0 int32)int32{a:=m.M
var L,N,O,P,Q,k,p,R,q,S,T,U,b,V,W,r int32
var X,s,d,l,t,Y,Z,aa,ab,u,i,n,ac,v,ad,w int32
var f,ae,af,ag,ah,ai,j,aj,c,ak,al,x,am,y,e,o int32
var z,an,ao,ap,aq,A,g,B,ar,as,at,au,av,C,aw,D int32
var ax,ay,az,E,h,aA int32
var F,aB,G,aC,H,aD,aE,aF,I,aG,J,aH,K,aI,aJ,aK int64
L=m.G0
N=m.G4
if L-N<65536{goto k
}
O=m.G0
m.G0=O-32
P=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if P!=0{goto b
}
Q=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if Q&1==0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[35]))
if k==0{goto h
}
p= *_i32(a,uint32(k)+12)
if p==0{goto b
}
R=int32(*_u8(a,uint32(p)))
if R==1{goto b
}
q= *_i32(a,uint32(k))
S=int32(*_u8(a,uint32(q)+24))
if S!=73{goto b
}
T= *_i32(a,uint32(q)+16)
switch T-4{case 0,12:goto h
default:}
b: *(*int64)(unsafe.Add(a,_consts[36]))=0
ax= *(*int32)(unsafe.Add(a,_consts[37]))
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
E=ay
l:h=E
c:aA=m.G0
m.G0=aA+32
return h
k:base.Wasm_trap_unreachable()
for{}
h:U=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if U!=0{j=0
goto d
}
b=Fn5238(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if b!=0{goto m
}
*(*int64)(unsafe.Add(a,_consts[36]))=0
ag= *(*int32)(unsafe.Add(a,_consts[37]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
h=ah
goto c
d:aj= *(*int32)(unsafe.Add(a,_consts[37]))
c=m.T0[aj].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if c==0{goto e
}
al= *(*int32)(unsafe.Add(a,_consts[39]))
x=al+48
I= *_i64(a,uint32(c)+8)
if I==0{goto n
}
J=I
o:am= *_i32(a,uint32(x))
aH= *(*int64)(unsafe.Add(a,_consts[40]))
K=aH^J
aI=int64(*_u32(a,uint32(x)+12))
aJ=base.I64_rem_u_s(K,aI)
y= *_i32(a,uint32(am+base.I32_wrap_i64(aJ)<<2))
if y!=0{goto p
}
q:g=0
i:if g==0{goto e
}
B= *_i32(a,uint32(g)+16)
ar=int32(*_u8(a,uint32(B)+296))
if ar!=0{goto e
}
if j!=0{goto r
}
av= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(av)+16)=0
s:C= *(*int32)(unsafe.Add(a,_consts[35]))
if C!=0{goto t
}
D=0
u: *(*int32)(unsafe.Add(a,_consts[42]))=B
*(*int32)(unsafe.Add(a,_consts[36]))=D
h=c
goto c
a:return 0
m:W= *(*int32)(unsafe.Add(a,_consts[39]))
r=W+48
F= *_i64(a,uint32(b)+8)
if F==0{goto v
}
G=F
w:X= *_i32(a,uint32(r))
aC= *(*int64)(unsafe.Add(a,_consts[40]))
H=aC^G
aD=int64(*_u32(a,uint32(r)+12))
aE=base.I64_rem_u_s(H,aD)
s= *_i32(a,uint32(X+base.I32_wrap_i64(aE)<<2))
if s!=0{goto x
}
y:i=0
j:if i==0{j=b
goto d
}
n= *_i32(a,uint32(i)+16)
ac=int32(*_u8(a,uint32(n)+296))
if ac!=0{j=b
goto d
}
v= *(*int32)(unsafe.Add(a,_consts[35]))
if v!=0{goto z
}
w=0
A: *(*int32)(unsafe.Add(a,_consts[42]))=n
*(*int32)(unsafe.Add(a,_consts[36]))=w
f= *_i32(a,uint32(n))
ae=int32(*_u8(a,uint32(f)+4))
if ae&64!=0{E=f
goto l
}
af= *_i32(a,uint32(f))
*_i32(a,uint32(f))=af+1
h=f
goto c
v:aB=Fn13772(m,b)
a=m.M
G=aB
goto w
x:d=s
B:aF= *_i64(a,uint32(d))
if aF!=H{goto f
}
l= *_i32(a,uint32(d)+8)
if b!=l{goto C
}
D:aa=int32(*_u8(a,uint32(d)+20))
if aa!=1{goto E
}
ab= *_i32(a,uint32(d)+16)
i=ab
goto j
f:u= *_i32(a,uint32(d)+12)
if u!=0{d=u
goto B
}
goto y
C:t= *_i32(a,uint32(l)+16)
Y= *_i32(a,uint32(b)+16)
if t!=Y{goto f
}
Z=Fn37983(m,l+20,b+20,t)
a=m.M
if Z!=0{goto f
}
goto D
E:i=d
goto j
z:ad= *_i32(a,uint32(v))
w=ad
goto A
e: *(*int64)(unsafe.Add(a,_consts[36]))=0
h=c
goto c
n:aG=Fn13772(m,c)
a=m.M
J=aG
goto o
p:e=y
F:aK= *_i64(a,uint32(e))
if aK!=K{goto g
}
o= *_i32(a,uint32(e)+8)
if c!=o{goto G
}
H:ap=int32(*_u8(a,uint32(e)+20))
if ap!=1{goto I
}
aq= *_i32(a,uint32(e)+16)
g=aq
goto i
g:A= *_i32(a,uint32(e)+12)
if A!=0{e=A
goto F
}
goto q
G:z= *_i32(a,uint32(o)+16)
an= *_i32(a,uint32(c)+16)
if z!=an{goto g
}
ao=Fn37983(m,o+20,c+20,z)
a=m.M
if ao!=0{goto g
}
goto H
I:g=e
goto i
r:Fn5224(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn5243(m,j,g)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn5223(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto s
t:aw= *_i32(a,uint32(C))
D=aw
goto u
}
func Fn5399(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,w,b,k,x,l,y,f,z,n,A,B,o,p,q,r int32
var C,c,g,s,D,E,F,G,d,t,H,I,h,J,K,L int32
var N,O,P,Q,R,u,S,T,U,i,e,V,W,X,Y,Z int32
var aa,ab,ac,v,ad,ae,af int64
j=0
w=m.G0
b=w-16
m.G0=b
k=1
x= *_i32(a,uint32(l0)+28)
if x!=k{goto d
}
f=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==4{goto e
}
n=1
A=Fn11526(m,f,b+8,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
o=f
p=9
q=n
f:r=0
Fn11503(m,p,q,r,r,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+16
return
c:c= *_i32(a,uint32(l0)+16)
g=c-32
s= *_i32(a,uint32(g))
if s==0{goto g
}
ab= *_i64(a,uint32(b)+8)
if ab<0{goto h
}
d=c-96
t= *_i32(a,uint32(d))
H= *_i32(a,uint32(t)+32)
if H==0{goto i
}
h=c-88
J=int32(*(*uint16)(unsafe.Add(a,_consts[43])))
*_u16(a,uint32(h)+4)=uint16(J)
K= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(h))=K
ac= *_i64(a,uint32(b)+8)
L= *_i32(a,uint32(t)+32)
N=m.T0[L].(func(*base.Module,int32,int64,int32)int32)(m,d,ac,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto j
}
u= *_i32(a,uint32(c-68))
if u!=0{goto k
}
l:Fn13803(m,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
T= *_i32(a,uint32(g))
Fn5342(m,T,d,9364712,8428675)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
d:l=1
Fn11502(m,l,l)
a=m.M
y=m.ExcPending
if y==0{o=j
p=k
q=j
goto f
}
a:return
e:aa= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=aa
goto c
g:D= *_i32(a,uint32(c)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b))=E+20
Fn13876(m,0,9022203,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
h:Fn11511(m,1,9434711,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:Fn5342(m,s,d,9424061,9147486)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:P=Fn37990(m,h,9432357)
a=m.M
if P!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=2
goto b
m:Q= *_i32(a,uint32(g))
Fn5343(m,Q,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto n
o:i=u+base.I32_wrap_i64(v)*24
e= *_i32(a,uint32(i))
V=int32(*_u8(a,uint32(e)+4))
if V&64==0{goto p
}
q:Fn11554(m,l1,8939413,4,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
ae= *_i64(a,uint32(i)+8)
Fn11550(m,l1,8763467,3,ae)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
af= *_i64(a,uint32(i)+16)
Fn11550(m,l1,8745384,9,af)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
k:v= *_i64(a,uint32(b)+8)
ad=int64(*_i32(a,uint32(c+-64)))
if v<ad{goto o
}
goto l
p:W= *_i32(a,uint32(e))
*_i32(a,uint32(e))=W+1
goto q
}
func Fn6009(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,b,r,H,f,I,l,g,s,n,c,h,J,t,K,o int32
var p,u,v,w,i,x,j,y,L,d,z,N,O,P,A,B int32
var Q,R,S,T,U,V,W,X,Y,e,Z,C,aa,ab,ac,ad int32
var D,k,ae,af,q,ag,ah,E,ai,F,aj int32
var ak int64
_=U
G=m.G0
b=G-16
m.G0=b
r= *_i32(a,uint32(l0)+28)
if 2<=uint32(r){goto h
}
l= *_i32(a,uint32(l0)+16)
if r==0{goto e
}
g=l0+48
s=int32(*_u8(a,uint32(l0)+56))
if s==8{goto i
}
A=s
j:if A&255==1{goto e
}
B= *(*int32)(unsafe.Add(a,_consts[45]))
if B==0{goto k
}
R= *_i32(a,uint32(B)+4)
Fn11503(m,4,1,R+20,0,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+16
return
h:Fn11502(m,0,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
I=m.ExcPending
if I==0{goto b
}
a:return
c:W= *(*int32)(unsafe.Add(a,_consts[46]))
X= *_i32(a,uint32(l0)+16)
Fn11631(m,W,X,8928659,6,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e= *_i32(a,uint32(b))
Z= *_i32(a,uint32(e))
C=Z-1
*_i32(a,uint32(e))=C
if C==0{goto l
}
ab= *_i32(a,uint32(e)+4)
if ab&-1008!=0{goto f
}
Fn13207(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:ad= *(*int32)(unsafe.Add(a,_consts[47]))
if ad!=0{goto b
}
D=l-16
k= *_i32(a,uint32(b))
ae= *_i32(a,uint32(k)+16)
af=int32(*_u8(a,uint32(ae)))
if af==1{goto m
}
q=Fn5983(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l-12))=q
*_i32(a,uint32(D))=23313180
*_i32(a,uint32(q))=k
ah= *_i32(a,uint32(k)+16)
E=Fn13251(m,ah+48,8892939,8)
a=m.M
if E!=0{goto n
}
F=0
o: *_i32(a,uint32(q)+4)=F
aj=1
*_u8(a,uint32(l-8))=uint8(aj)
goto b
e:T= *(*int32)(unsafe.Add(a,_consts[48]))
U=Fn11547(m,b,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
i:n= *_i32(a,uint32(g))
c= *(*int32)(unsafe.Add(a,_consts[45]))
if c==0{d=n
goto g
}
h= *_i32(a,uint32(n)+16)
if h==c{d=n
goto g
}
J=int32(*_u8(a,uint32(c)+16))
if J&1!=0{goto p
}
w=h
q:i= *_i32(a,uint32(w)+8)
x=base.B2i32(i==c)
if i==c{j=x
goto d
}
if i!=0{w=i
goto q
}
j=x
d:y=j
r:if y==0{goto s
}
L= *_i32(a,uint32(g))
d=L
g: *_i32(a,uint32(b))=d
z= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+8)=z
N= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+4)=N
if z&65280==0{goto c
}
O= *_i32(a,uint32(d))
*_i32(a,uint32(d))=O+1
goto c
s:P=int32(*_u8(a,uint32(l0)+56))
A=P
goto j
p:t= *_i32(a,uint32(h)+312)
if t==0{goto t
}
K= *_i32(a,uint32(h)+328)
o=K
p=t-1
u:u= *_i32(a,uint32(o))
v=base.B2i32(u==c)
if u==c{j=v
goto d
}
if p!=0{o=o+4
p=p-1
goto u
}
j=v
goto d
t:y=0
goto r
k:Fn11503(m,9,1,0,19,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l:Fn13596(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto f
m:ak= *_i64(a,uint32(k-8))
*_i64(a,uint32(D))=ak
goto b
n:ai= *_i32(a,uint32(E))
F=ai
goto o
}
func Fn7080(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c,v,w,j,b,o,x,y,p,z,A,B,q,C,D int32
var E,f,g,F,k,G,h,H,I,l,J,K,L,N,O,d int32
var e,P,Q,n,R,r,i,S,T,s,U,V,W,t int32
_,_=N,V
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l0)+28)
if v!=0{goto c
}
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto d
}
A= *_i32(a,uint32(b)+20)
B= *_i32(a,uint32(b)+4)
q=A+int32(uint32(B)>>14)&1
if q==0{goto e
}
C= *_i32(a,uint32(b)+28)
D=Fn13254(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=D
f=C
g=0
f:F=int32(*_u8(a,uint32(b)+6))
if F&4!=0{goto g
}
l=b
h:J=int32(*_u8(a,uint32(j-24)))
K= *_i32(a,uint32(b)+24)
L= *(*int32)(unsafe.Add(a,_consts[49]))
N=Fn11547(m,c,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d= *_i32(a,uint32(c))
e=Fn11435(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e)+12)=l
*_u8(a,uint32(e)+4)=uint8(base.B2i32(uint32(g)<uint32(K)))
*_i32(a,uint32(e))=g
*_i32(a,uint32(e)+8)=f
*_i32(a,uint32(d-8))=4
*_i32(a,uint32(d-16))=e
Q= *_i32(a,uint32(l)+12)
*_i32(a,uint32(d-12))=Q
if J!=0{goto i
}
j:r= *_i32(a,uint32(c))
i= *_i32(a,uint32(f))
*_i32(a,uint32(r)+32)=i
S=int32(*_u8(a,uint32(i)+4))
if S&64!=0{goto k
}
T= *_i32(a,uint32(i))
*_i32(a,uint32(i))=T+1
s=262
l: *_i32(a,uint32(r)+40)=s
U= *_i32(a,uint32(l1))
V=Fn13302(m,U,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
t=g+1
if q!=t{f=f+20
g=t
goto f
}
b:m.G0=c+16
return
c:Fn11501(m)
a=m.M
w=m.ExcPending
if w==0{goto b
}
a:return
d:o= *(*int32)(unsafe.Add(a,_consts[47]))
if o!=0{goto m
}
n:p=0
Fn13876(m,p,8521472,p)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
m:x= *_i32(a,uint32(o)+16)
y= *(*int32)(unsafe.Add(a,_consts[50]))
if x==y{goto b
}
goto n
e: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
g:k=Fn11446(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.MemoryCopy(m,k,b,int32(156))
h= *_i32(a,uint32(b)+8)
H=int32(*_u8(a,uint32(h)+4))
if H&64==0{goto o
}
p: *_i32(a,uint32(k)+8)=h
l=k
goto h
o:I= *_i32(a,uint32(h))
*_i32(a,uint32(h))=I+1
goto p
i:n= *_i32(a,uint32(j-32))
R= *_i32(a,uint32(n))
*_i32(a,uint32(n))=R+1
*_i32(a,uint32(d-24))=776
*_i32(a,uint32(d-32))=n
goto j
k:s=6
goto l
}
func Fn7753(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,c,Z,aa,ab,f,ac,p,x,ad,ae,g,y,af,ag,h int32
var d,ah,z,ai,q,r,A,B,C,i,D,j,E,F,G,aj int32
var ak,al,s,t,am,u,H,an,ao,k,e,ap,I,aq,v,w int32
var J,K,L,l,N,n,O,ar,o,P,Q,as,R,S,at,au int32
var av,T,b,aw,ax,ay,U,az,V,W,aA,aB,aC,aD,aE,X int32
_=aB
Y=m.G0
c=Y-32
m.G0=c
*_i32(a,uint32(c)+28)=0
Z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+16)=c+28
aa=Fn11538(m,Z,8391137,c+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa== -1{goto g
}
f= *_i32(a,uint32(c)+28)
if f==0{goto h
}
ac=int32(*_u8(a,uint32(f)+8))
switch ac-1{case 0:goto h
default:o=f
case 6:goto k
case 7:goto l
}
m:P=int32(*_u8(a,uint32(o)+8))
if P==10{goto n
}
R=o
S=P
o:switch S&255-2{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
case 6:goto v
case 7:goto w
case 8,9,13,15:goto x
case 10:goto y
case 11:goto z
case 12:goto A
case 14:goto B
case 16:goto C
case 17:goto D
default:T=8793884
}
E:b=T
a: *_i32(a,uint32(c))=b
Fn11510(m,1,8755797,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
g:m.G0=c+32
return
b:return
c: *_i32(a,uint32(l1)+8)=3
goto g
i:U=Fn13254(m)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
V= *_i32(a,uint32(c)+28)
W= *_i32(a,uint32(V))
aA= *_i32(a,uint32(W))
*_i32(a,uint32(W))=aA+1
aB=Fn13301(m,U,V)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
aD= *_i32(a,uint32(l0)+16)
Fn13803(m,aD+496)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
X= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(X)+504)=775
*_i32(a,uint32(X)+496)=U
goto c
h:ax= *_i32(a,uint32(l0)+16)
Fn13643(m,ax+496)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
goto c
l:ao= *_i32(a,uint32(f))
k= *_i32(a,uint32(ao)+16)
e= *(*int32)(unsafe.Add(a,_consts[51]))
if k==e{goto i
}
ap=int32(*_u8(a,uint32(e)+16))
if ap&1!=0{goto F
}
L=k
G:l= *_i32(a,uint32(L)+8)
N=base.B2i32(l==e)
if l==e{n=N
goto d
}
if l!=0{L=l
goto G
}
n=N
d:O=n
H:if O!=0{goto i
}
ar= *_i32(a,uint32(c)+28)
o=ar
goto m
k:p= *_i32(a,uint32(f))
x= *_i32(a,uint32(p)+20)
if x==0{goto j
}
ad= *_i32(a,uint32(p)+8)
ae= *_i32(a,uint32(p)+16)
g=ae
y=x
I:af=int32(*_u8(a,uint32(g+8)))
switch af{case 0:goto e
default:case 8:goto J
}
K:G=0
Fn10898(m,G,1,8678637,G)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
j:ak= *_i32(a,uint32(l0)+16)
Fn13803(m,ak+496)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
s= *_i32(a,uint32(c)+28)
t= *_i32(a,uint32(s))
am= *_i32(a,uint32(s)+4)
u= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(s)+8)
*_i32(a,uint32(u)+504)=H
*_i32(a,uint32(u)+500)=am
*_i32(a,uint32(u)+496)=t
if H&65280==0{goto c
}
an= *_i32(a,uint32(t))
*_i32(a,uint32(t))=an+1
goto c
e:F=y-1
if F!=0{g=g+(32-ad<<2&16)
y=F
goto I
}
goto j
J:ag= *_i32(a,uint32(g))
h= *_i32(a,uint32(ag)+16)
d= *(*int32)(unsafe.Add(a,_consts[51]))
if h==d{goto e
}
ah=int32(*_u8(a,uint32(d)+16))
if ah&1!=0{goto L
}
C=h
M:i= *_i32(a,uint32(C)+8)
D=base.B2i32(i==d)
if i==d{j=D
goto f
}
if i!=0{C=i
goto M
}
j=D
f:E=j
N:if E==0{goto K
}
goto e
L:z= *_i32(a,uint32(h)+312)
if z==0{goto O
}
ai= *_i32(a,uint32(h)+328)
q=ai
r=z-1
P:A= *_i32(a,uint32(q))
B=base.B2i32(A==d)
if A==d{j=B
goto f
}
if r!=0{q=q+4
r=r-1
goto P
}
j=B
goto f
O:E=0
goto N
F:I= *_i32(a,uint32(k)+312)
if I==0{goto Q
}
aq= *_i32(a,uint32(k)+328)
v=aq
w=I-1
R:J= *_i32(a,uint32(v))
K=base.B2i32(J==e)
if J==e{n=K
goto d
}
if w!=0{v=v+4
w=w-1
goto R
}
n=K
goto d
Q:O=0
goto H
C:T=8787396
goto E
q:b=8879606
goto a
p:b=8905609
goto a
x:base.Wasm_trap_unreachable()
for{}
D:b=8524527
goto a
B:b=9023364
goto a
A:b=9017202
goto a
u:b=8423666
goto a
z:b=8952703
goto a
y:b=8952984
goto a
w:b=8987399
goto a
t:b=8850815
goto a
s:b=8524692
goto a
r:b=8482294
goto a
v:at= *_i32(a,uint32(R))
au= *_i32(a,uint32(at)+16)
av= *_i32(a,uint32(au)+4)
b=av+20
goto a
n:Q= *_i32(a,uint32(o))
as=int32(*_u8(a,uint32(Q)+16))
R=Q+8
S=as
goto o
}
func Fn7819(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var O,b,P,s,t,g,h,Q,R,u,v,d,i,w,j,S int32
var k,T,U,x,V,e,y,z,A,l,W,X,Y,B,Z,C int32
var D,E,aa,F,n,G,o,H,p,f,q,I,J,ab,ac,ad int32
var r,ae,K,L,af,ag,ah,ai,aj,c,ak,al,N,am int32
_,_,_=T,X,ag
O=m.G0
b=O-32
m.G0=b
*_i64(a,uint32(b)+24)=0
P= *_i32(a,uint32(l0))
if P!=0{goto b
}
s=b+16
if s!=0{goto d
}
t=l1+24
e:g= *_i32(a,uint32(l1))
*_i32(a,uint32(t))=g
if g!=0{goto f
}
h=0
g:if h==0{goto c
}
Q=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
R=int32(*(*uint16)(unsafe.Add(a,_consts[53])))
u=h
h:v= *_i32(a,uint32(u))
d=Fn37997(m,v)
a=m.M
i= *_i32(a,uint32(b)+24)
if i!=0{goto i
}
k=d
j:T=Fn13743(m,b+24,k,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
x= *_i32(a,uint32(b)+24)
V= *_i32(a,uint32(x)+16)
e=k
y=x
z=V
k:if d!=0{goto l
}
m:A= *_i32(a,uint32(b)+24)
*_i32(a,uint32(A)+16)=e
l=e+3
W= *_i32(a,uint32(b)+28)
if uint32(W)<=uint32(l){goto n
}
C=A
D=e
o:E=D+C
*_u8(a,uint32(E)+22)=uint8(Q)
*_u16(a,uint32(E)+20)=uint16(R)
aa= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aa)+16)=l
F=b+16
if F!=0{goto p
}
n=l1+24
q:G= *_i32(a,uint32(n))
if G==0{goto r
}
o= *_i32(a,uint32(G))
*_i32(a,uint32(n))=o
if o!=0{goto s
}
H=0
t:p=H
u:if p!=0{u=p
goto h
}
f= *_i32(a,uint32(b)+24)
if f==0{goto c
}
q= *_i32(a,uint32(f)+16)
if 4<=uint32(q){goto v
}
J=q
w:ab=0
*_u8(a,uint32(f+J)+20)=uint8(ab)
c:ac=Fn13849(m,b+20,l3,l4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
*_i32(a,uint32(l0))=1
r= *_i32(a,uint32(b)+24)
if r!=0{goto x
}
L=8953219
y: *_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=L
*_i32(a,uint32(b)+8)=ac
af= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+12)=af
ag=Fn13850(m,l0+4,0,8605176,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+12)=1
ai= *_i32(a,uint32(b)+20)
Fn11415(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c= *_i32(a,uint32(b)+24)
if c==0{goto b
}
ak=int32(*_u8(a,uint32(c)+4))
if ak&64!=0{goto b
}
al= *_i32(a,uint32(c))
N=al-1
*_i32(a,uint32(c))=N
if N!=0{goto b
}
Fn11415(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:m.G0=b+32
return
d:t=s
goto e
f:h=g+8
goto g
i:w= *_i32(a,uint32(i)+16)
j=w+d
S= *_i32(a,uint32(b)+28)
if uint32(j)<uint32(S){e=j
y=i
z=w
goto k
}
k=j
goto j
a:return
l:base.MemoryCopy(m,y+z+20,v,d)
goto m
n:X=Fn13743(m,b+24,l,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
B= *_i32(a,uint32(b)+24)
Z= *_i32(a,uint32(B)+16)
C=B
D=Z
goto o
p:n=F
goto q
r:p=0
goto u
s:H=o+8
goto t
v:I=q-3
*_i32(a,uint32(f)+16)=I
J=I
goto w
x:ae=int32(*_u8(a,uint32(r)+20))
if ae!=0{goto z
}
K=8953219
A:L=K
goto y
z:K=r+20
goto A
}
func Fn8074(m*base.Module,l0 int32,l1 int32){a:=m.M
var am,b,f,an,ao,ap,g,E,aq,ar,F,as,G,at,H,I int32
var o,au,J,y,h,i,K,av,aw,L,ax,N,ay,O,P,p int32
var az,Q,z,j,k,R,aA,aB,S,aC,T,aD,U,V,q,aE int32
var W,A,l,n,X,aF,aG,Y,aH,Z,aI,aa,ab,r,aJ,ac int32
var B,c,aK,aL,aM,aN,aO,aP,ad,ae,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,d,a2,a3,a4,a5,a6,e,a7,af,a8 int32
var C,D,ag,ah,ai,s,aj,t,ak,a9,ba,bb,bc int32
var u,bd,be,v,bf,bg,w,bh,bi,x,bj,bk,al int64
_,_,_,_=aO,aU,a5,bb
am=m.G0
b=am-48
m.G0=b
f= *_i32(a,uint32(l0)+16)
an= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
ao=Fn11538(m,an,8835491,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao== -1{goto b
}
g= *_i32(a,uint32(b)+44)
u=0
E=0
aq=int32(*_u8(a,uint32(g)+8))
if aq&4!=0{goto s
}
G= *_i32(a,uint32(g)+16)
at= *_i32(a,uint32(g)+12)
H= *_i32(a,uint32(G+(at|base.I32_wrap_i64(u))<<2))
if H== -1{y=E
goto d
}
I=H
t:o=I+G
be= *_i64(a,uint32(o)+16)
if be!=u{goto i
}
au= *_i32(a,uint32(o)+24)
if au!=0{goto i
}
h=o
j:i= *_i32(a,uint32(b)+44)
v=1
K=0
av=int32(*_u8(a,uint32(i)+8))
if av&4!=0{goto u
}
N= *_i32(a,uint32(i)+16)
ay= *_i32(a,uint32(i)+12)
O= *_i32(a,uint32(N+(ay|base.I32_wrap_i64(v))<<2))
if O== -1{z=K
goto e
}
P=O
v:p=P+N
bg= *_i64(a,uint32(p)+16)
if bg!=v{goto k
}
az= *_i32(a,uint32(p)+24)
if az!=0{goto k
}
j=p
l:k= *_i32(a,uint32(b)+44)
w=2
R=0
aA=int32(*_u8(a,uint32(k)+8))
if aA&4!=0{goto w
}
T= *_i32(a,uint32(k)+16)
aD= *_i32(a,uint32(k)+12)
U= *_i32(a,uint32(T+(aD|base.I32_wrap_i64(w))<<2))
if U== -1{A=R
goto f
}
V=U
x:q=V+T
bi= *_i64(a,uint32(q)+16)
if bi!=w{goto m
}
aE= *_i32(a,uint32(q)+24)
if aE!=0{goto m
}
l=q
n:n= *_i32(a,uint32(b)+44)
x=3
X=0
aF=int32(*_u8(a,uint32(n)+8))
if aF&4!=0{goto y
}
Z= *_i32(a,uint32(n)+16)
aI= *_i32(a,uint32(n)+12)
aa= *_i32(a,uint32(Z+(aI|base.I32_wrap_i64(x))<<2))
if aa== -1{B=X
goto g
}
ab=aa
z:r=ab+Z
bk= *_i64(a,uint32(r)+16)
if bk!=x{goto o
}
aJ= *_i32(a,uint32(r)+24)
if aJ!=0{goto o
}
c=r
p:if h==0{goto c
}
if j==0{goto c
}
if l==0{goto c
}
aK=int32(*_u8(a,uint32(h)+8))
if aK!=4{goto c
}
aL=int32(*_u8(a,uint32(l)+8))
if aL!=7{goto c
}
if c==0{goto q
}
aM=int32(*_u8(a,uint32(c)+8))
switch aM-1{case 0,5:goto q
default:}
c:aN= *(*int32)(unsafe.Add(a,_consts[54]))
aO=Fn11970(m,aN,9145576,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b:m.G0=b+48
return
a:return
d:h=y
goto j
s:bd=int64(*_u32(a,uint32(g)+20))
if uint64(u)<uint64(bd){goto A
}
B:h=0
goto j
A:ar= *_i32(a,uint32(g)+16)
F=ar+base.I32_wrap_i64(u)<<4
as=int32(*_u8(a,uint32(F)+8))
if as!=0{y=F
goto d
}
goto B
C:y=E
goto d
i:J= *_i32(a,uint32(o)+12)
if J!= -1{I=J
goto t
}
goto C
e:j=z
goto l
u:bf=int64(*_u32(a,uint32(i)+20))
if uint64(v)<uint64(bf){goto D
}
E:j=0
goto l
D:aw= *_i32(a,uint32(i)+16)
L=aw+base.I32_wrap_i64(v)<<4
ax=int32(*_u8(a,uint32(L)+8))
if ax!=0{z=L
goto e
}
goto E
F:z=K
goto e
k:Q= *_i32(a,uint32(p)+12)
if Q!= -1{P=Q
goto v
}
goto F
f:l=A
goto n
w:bh=int64(*_u32(a,uint32(k)+20))
if uint64(w)<uint64(bh){goto G
}
H:l=0
goto n
G:aB= *_i32(a,uint32(k)+16)
S=aB+base.I32_wrap_i64(w)<<4
aC=int32(*_u8(a,uint32(S)+8))
if aC!=0{A=S
goto f
}
goto H
I:A=R
goto f
m:W= *_i32(a,uint32(q)+12)
if W!= -1{V=W
goto x
}
goto I
g:c=B
goto p
y:bj=int64(*_u32(a,uint32(n)+20))
if uint64(x)<uint64(bj){goto J
}
K:c=0
goto p
J:aG= *_i32(a,uint32(n)+16)
Y=aG+base.I32_wrap_i64(x)<<4
aH=int32(*_u8(a,uint32(Y)+8))
if aH!=0{B=Y
goto g
}
goto K
L:B=X
goto g
o:ac= *_i32(a,uint32(r)+12)
if ac!= -1{ab=ac
goto z
}
goto L
q:ad=f-56
ae=f-32
al= *_i64(a,uint32(h))
aQ= *_i32(a,uint32(ae))
*_i32(a,uint32(ae))=base.I32_wrap_i64(al)&16842751|aQ&-16842752
if al&16777216!=0{goto M
}
aS=int32(*_u8(a,uint32(j)+8))
if 2<=uint32((aS-7)&255){goto N
}
Fn8054(m,l0+16,ad,j,0,1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
O:aX= *_i32(a,uint32(l))
Fn11546(m,f,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if c==0{goto b
}
aZ= *(*int32)(unsafe.Add(a,_consts[47]))
if aZ!=0{goto b
}
a0=int32(*_u8(a,uint32(c)+8))
if a0!=6{goto b
}
a1= *_i32(a,uint32(c))
d=Fn12028(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if d==0{goto P
}
e= *(*int32)(unsafe.Add(a,_consts[55]))
if d==e{goto r
}
a7=int32(*_u8(a,uint32(e)+16))
if a7&1!=0{goto Q
}
ai=d
R:s= *_i32(a,uint32(ai)+8)
aj=base.B2i32(s==e)
if s==e{t=aj
goto h
}
if s!=0{ai=s
goto R
}
t=aj
h:ak=t
S:if ak!=0{goto r
}
a9= *_i32(a,uint32(c))
*_i32(a,uint32(b)+16)=a9
ba= *(*int32)(unsafe.Add(a,_consts[54]))
bb=Fn11991(m,ba,0,8640967,b+16)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
M:Fn13803(m,ad)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(f-48))=0
goto O
N:aT= *(*int32)(unsafe.Add(a,_consts[56]))
aU=Fn11970(m,aT,8520566,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
P:a3= *_i32(a,uint32(c))
*_i32(a,uint32(b))=a3
a4= *(*int32)(unsafe.Add(a,_consts[54]))
a5=Fn11991(m,a4,0,8533148,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
r: *_i32(a,uint32(f-4))=d
goto b
Q:af= *_i32(a,uint32(d)+312)
if af==0{goto T
}
a8= *_i32(a,uint32(d)+328)
C=a8
D=af-1
U:ag= *_i32(a,uint32(C))
ah=base.B2i32(ag==e)
if ag==e{t=ah
goto h
}
if D!=0{C=C+4
D=D-1
goto U
}
t=ah
goto h
T:ak=0
goto S
}
func Fn8325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,c,e,i,A,j,B,k,o,C,D,d,p,q,f,r int32
var E,g,F,h,l,G,s,H,n,I,t,J,K,L,N,O int32
var u,P,Q,R,S,v,b int32
var w,x,y int64
z=m.G0
c=z-32
m.G0=c
e= -1
i=Fn13251(m,l0,8577833,5)
a=m.M
if i==0{b=e
goto a
}
A=int32(*_u8(a,uint32(i)+8))
if A!=4{b=e
goto a
}
w= *_i64(a,uint32(i))
if l3!=0{goto d
}
if w!=0{b=e
goto a
}
y=0
e: *_u32(a,uint32(l1)+4)=uint32(y)
j=Fn13251(m,l0,8537979,13)
a=m.M
if j==0{b=e
goto a
}
B=int32(*_u8(a,uint32(j)+8))
if B!=7{b=e
goto a
}
k= *_i32(a,uint32(j))
o= *_i32(a,uint32(k)+20)
if o!=0{goto f
}
g:b=0
a:m.G0=c+32
return b
d:x=w&3
if x!=0{y=x
goto e
}
b=e
goto a
f:C= *_i32(a,uint32(k)+8)
D= *_i32(a,uint32(k)+16)
d=D
p=o
h:q=int32(*_u8(a,uint32(d+8)))
if q==0{goto b
}
if l3!=0{goto i
}
O=int32(*_u8(a,uint32(d+9)))
if O!=0{goto j
}
k:Q= *_i32(a,uint32(l1))
Fn8295(m,Q,d,l2)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[47]))
if S!=0{b= -1
goto a
}
b:v=p-1
if v!=0{d=d+(32-C<<2&16)
p=v
goto h
}
goto g
i:f= -1
if q!=7{b=f
goto a
}
r= *_i32(a,uint32(d))
E= *_i32(a,uint32(r)+24)
if E!=2{b=f
goto a
}
g=Fn13251(m,r,9147760,4)
a=m.M
F= *_i32(a,uint32(d))
h=Fn13251(m,F,8396805,8)
a=m.M
if g==0{b=f
goto a
}
if h==0{b=f
goto a
}
l= *_i32(a,uint32(g))
G= *_i32(a,uint32(g)+4)
s= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=s
*_i32(a,uint32(c)+4)=G
*_i32(a,uint32(c))=l
if s&65280!=0{goto l
}
m:n= *_i32(a,uint32(h))
I= *_i32(a,uint32(h)+4)
t= *_i32(a,uint32(h)+8)
*_i32(a,uint32(c)+24)=t
*_i32(a,uint32(c)+20)=I
*_i32(a,uint32(c)+16)=n
if t&65280!=0{goto n
}
o:K= *_i32(a,uint32(l1))
Fn8295(m,K,c,l2)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
N= *(*int32)(unsafe.Add(a,_consts[47]))
if N!=0{b=f
goto a
}
goto b
l:H= *_i32(a,uint32(l))
*_i32(a,uint32(l))=H+1
goto m
n:J= *_i32(a,uint32(n))
*_i32(a,uint32(n))=J+1
goto o
c:return 0
j:u= *_i32(a,uint32(d))
P= *_i32(a,uint32(u))
*_i32(a,uint32(u))=P+1
goto k
}
func Fn8370(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,b,x,y,g,i,j,k,z,A,l,B,n,C int32
var D,E,F,f,G,H,I,J,d,e,K,c,L,N,h,O int32
var P,Q,R,S,o,T,p,U,q,V,r,W,s,X,t,Y int32
var Z int32
var aa int64
u=m.G0
v=m.G4
if u-v<65536{goto g
}
w=m.G0
b=w-16
m.G0=b
x= *_i32(a,uint32(l0)+28)
if x!=0{goto h
}
g= *_i32(a,uint32(l0)+16)
i=g-88
j= *_i32(a,uint32(i))
if j==0{goto i
}
A= *_i32(a,uint32(g-84))
l= *_i32(a,uint32(j+A*40))
B= *_i32(a,uint32(l)+64)
n= *_i32(a,uint32(B)+12)
if n!=0{goto j
}
*_i32(a,uint32(b)+8)=1
k:D=int32(*_u8(a,uint32(g-76)))
if D&8!=0{goto l
}
F=int32(*_u8(a,uint32(b)+8))
if F==6{goto m
}
I=Fn13655(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=I
f:e=Fn8365(m,i)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c= *_i32(a,uint32(g-8))
L=int32(*_u8(a,uint32(c)+4))
if L&64==0{goto n
}
o:h=20
O= *_i32(a,uint32(e)+16)
P= *_i32(a,uint32(d)+16)
Q= *_i32(a,uint32(c)+16)
R=Fn13786(m,e+h,O,d+h,P,c+h,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o= *_i32(a,uint32(d)+4)
if o&64!=0{goto b
}
T= *_i32(a,uint32(d))
p=T-1
*_i32(a,uint32(d))=p
if p!=0{goto b
}
if o&128!=0{goto p
}
Fn11415(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:q= *_i32(a,uint32(e)+4)
if q&64!=0{goto c
}
V= *_i32(a,uint32(e))
r=V-1
*_i32(a,uint32(e))=r
if r!=0{goto c
}
if q&128!=0{goto q
}
Fn11415(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:s= *_i32(a,uint32(c)+4)
if s&64!=0{goto d
}
X= *_i32(a,uint32(c))
t=X-1
*_i32(a,uint32(c))=t
if t!=0{goto d
}
if s&128!=0{goto r
}
Fn11415(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:Fn13803(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=R
e:m.G0=b+16
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn11501(m)
a=m.M
y=m.ExcPending
if y==0{goto e
}
a:return
i:k=0
Fn13876(m,k,9057933,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
j:m.T0[n].(func(*base.Module,int32,int32))(m,l,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto k
l:E= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=E
aa= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=aa
goto e
m:f= *_i32(a,uint32(b))
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{d=f
goto f
}
H= *_i32(a,uint32(f))
*_i32(a,uint32(f))=H+1
d=f
goto f
n:N= *_i32(a,uint32(c))
*_i32(a,uint32(c))=N+1
goto o
p:Fn38023(m,d)
a=m.M
goto b
q:Fn38023(m,e)
a=m.M
goto c
r:Fn38023(m,c)
a=m.M
goto d
}
func Fn8592(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,U,g,V,v,W,X,Y,Z,aa,ab,h,n,w,ac,ad int32
var e,x,y,z,ae,i,A,af,ag,ah,ai,B,aj,b,c,C int32
var o,j,ak,p,q,f,D,r,E,F,G,s,al,H,I,J int32
var am,d,an,ao,ap,aq,ar,as,K,at,L,au,N,av,aw,ax int32
var O,P,Q,R,ay int32
var az,S,t,T,u,k,aA int64
_,_,_=ag,an,ap
l=0
U=m.G0
g=U-16
m.G0=g
V= *_i32(a,uint32(l0)+28)
if V!=2{goto g
}
X=int32(*_u8(a,uint32(l0)+56))
if X!=7{goto h
}
Y= *_i32(a,uint32(l0)+48)
Z= *_i32(a,uint32(Y)+24)
aa=Fn13257(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aa
h=l0- -64
n= *_i32(a,uint32(l0)+48)
w= *_i32(a,uint32(n)+20)
if w!=0{goto i
}
j:au=int32(*_u8(a,uint32(l0)+73))
if au==0{goto e
}
N= *_i32(a,uint32(h))
av= *_i32(a,uint32(N))
aw= *_i32(a,uint32(l1))
ax= *_i32(a,uint32(aw)+24)
*_i32(a,uint32(N))=av+ax
e:m.G0=g+16
return
f:Fn11503(m,P,Q,0,R,O)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto e
g:v=2
Fn11502(m,v,v)
a=m.M
W=m.ExcPending
if W==0{O=l
P=1
Q=l
R=l
goto f
}
a:return
h:O=l0+48
P=9
Q=1
R=6
goto f
i:ac= *_i32(a,uint32(n)+8)
ad= *_i32(a,uint32(n)+16)
e=ad
x=w
k:y=int32(*_u8(a,uint32(e+8)))
switch y{case 0:goto b
default:i=e
A=y
case 10:goto l
}
m:switch A&255-4{case 0:goto n
default:case 2:goto o
}
B=Fn13655(m,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b=B
c=B
p:C= *_i32(a,uint32(l1))
o=int32(*_i8(a,uint32(c)+20))
if 57<o{goto d
}
j= *_i32(a,uint32(c)+16)
if o<=47{goto q
}
r:p=c+20
q=g+8
f=0
D=int32(*_u8(a,uint32(p)))
r=base.B2i32(D==45)
E=p+r
S=int64(*_i8(a,uint32(E)))
if base.B2i32(1<uint32(j))&base.B2i32(S==48)!=0{d=f
goto c
}
if 19<j-r{d=f
goto c
}
t=S-48
*_i64(a,uint32(q))=t
if D==45{goto s
}
F=1
t:if j!=F{goto u
}
k=t
v:am=int32(*_u8(a,uint32(p)))
if am==45{goto w
}
if k<0{d=f
goto c
}
x:d=1
c:if d==0{goto d
}
aA= *_i64(a,uint32(g)+8)
an=Fn13297(m,C,aA,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
y:if b==0{goto b
}
ar=int32(*_u8(a,uint32(b)+4))
if ar&64!=0{goto b
}
as= *_i32(a,uint32(b))
K=as-1
*_i32(a,uint32(b))=K
if K!=0{goto b
}
Fn11415(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:L=x-1
if L!=0{e=e+(32-ac<<2&16)
x=L
goto k
}
goto j
l:z= *_i32(a,uint32(e))
ae=int32(*_u8(a,uint32(z)+16))
i=z+8
A=ae
goto m
o:ai= *_i32(a,uint32(i))
b=0
c=ai
goto p
n:af= *_i32(a,uint32(l1))
az= *_i64(a,uint32(i))
ag=Fn13297(m,af,az,h)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
d:ap=Fn13284(m,C,c,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto y
q:if o!=45{goto d
}
ak=int32(*_u8(a,uint32(c)+21))
if uint32((ak-58)&255)<246{goto d
}
goto r
s:F=2
goto t
u:G=r^ -1+j
T=t
s=E+1
z:al=int32(*_u8(a,uint32(s)))
H=al-48
if 9<uint32(H&255){d=f
goto c
}
u=T*10+base.I64_extend_i32_u(H)&255
*_i64(a,uint32(q))=u
I=1
J=G-I
if J!=0{G=J
T=u
s=s+I
goto z
}
k=u
goto v
w:if k-1<0{d=f
goto c
}
*_i64(a,uint32(q))=0-k
goto x
}
func Fn9134(m*base.Module,l0 int32,l1 int32){a:=m.M
var bl,bR,b,bm,bn,bS,a9,bT,bU,bo,bp,bV,ba,bq,br,bs int32
var bt,bu,bW,bb,bc,bd,be,bX,bf,i,bv,d,bY,bZ,b0,b1 int32
var e,bw,g,j,P,bg,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,aR,k,l,aS,n,aT int32
var o,p,q,r,s,t,u,v,w,x,ak,y,z,aU,A,aV int32
var B,aW,C,D,E,F,G,H,I,J,K,L,N,al,aX,bx int32
var am,an,aY,ao,ap,aZ,aq,ar,as,at,au,av,aw,ax,ay,az int32
var aA,aB,aC,f,a0,aD,a1,aE,a2,aF,a3,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,a4,bh,by,bz,bA,bB,bC,bD,bE,bi,bF int32
var c,aQ,bG,bH,bj,b2,bI,a5,bJ,b3,b4,bK,bL,bM,bN,bO int32
var b5,b6,b7,b8,a6,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj int32
var ck,cl,cm,cn,co,cp,cq,h,cr,cs,O,ct,a7,a8,bP,cu int32
var cv,bk,cw,cx,bQ,cy int32
var cz,cA int64
_,_=b3,b6
bl=0
bR=m.G0
b=bR-176
m.G0=b
bm= *_i32(a,uint32(l0)+28)
if uint32(bm-3)<=4294967293{goto g
}
a9=l0+48
bT=int32(*_u8(a,uint32(l0)+56))
if bT==6{goto h
}
bo=1
bp=Fn11520(m,a9,bo)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bp!=0{ba=bp
goto c
}
bb=9
bc=a9
bd=bo
be=4
d:Fn11503(m,bb,bd,0,be,bc)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
e:m.G0=b+176
return
b: *_i64(a,uint32(b)+40)=1167088121787636990
*_i64(a,uint32(b)+32)= -1167088121787636991
i= *_i32(a,uint32(ba)+16)
*_i32(a,uint32(b)+28)=int32(uint32(i)>>29)
*_i32(a,uint32(b)+24)=i&536870911
bv=ba+20
if uint32(i)<64{goto i
}
d=b+24
bY= *_i32(a,uint32(d)+20)
bZ= *_i32(a,uint32(d)+16)
b0= *_i32(a,uint32(d)+12)
b1= *_i32(a,uint32(d)+8)
e=bv
bw=i& -64
g=b0
j=bZ
P=bY
bg=b1
j:Q= *_i32(a,uint32(e))
*_i32(a,uint32(d)+88)=Q
R=4
S= *_i32(a,uint32(e+R))
*_i32(a,uint32(d)+92)=S
T= *_i32(a,uint32(e+8))
*_i32(a,uint32(d)+96)=T
U=12
V= *_i32(a,uint32(e+U))
*_i32(a,uint32(d)+100)=V
W=16
X= *_i32(a,uint32(e+W))
*_i32(a,uint32(d)+104)=X
Y=20
Z= *_i32(a,uint32(e+Y))
*_i32(a,uint32(d)+108)=Z
aa= *_i32(a,uint32(e+24))
*_i32(a,uint32(d)+112)=aa
ab= *_i32(a,uint32(e+28))
*_i32(a,uint32(d)+116)=ab
ac= *_i32(a,uint32(e+32))
*_i32(a,uint32(d)+120)=ac
ad= *_i32(a,uint32(e+36))
*_i32(a,uint32(d)+124)=ad
ae= *_i32(a,uint32(e+40))
*_i32(a,uint32(d)+128)=ae
af= *_i32(a,uint32(e+44))
*_i32(a,uint32(d)+132)=af
ag= *_i32(a,uint32(e+48))
*_i32(a,uint32(d)+136)=ag
ah= *_i32(a,uint32(e+52))
*_i32(a,uint32(d)+140)=ah
ai= *_i32(a,uint32(e+56))
*_i32(a,uint32(d)+144)=ai
aj= *_i32(a,uint32(e+60))
*_i32(a,uint32(d)+148)=aj
aR=7
k=base.I32_rotl(Q+(bg+(g&(j^P)^P))-680876936,aR)+g
l=base.I32_rotl(P+S+(k&(g^j)^j)-389564586,U)+k
aS=17
n=base.I32_rotl(j+T+(l&(k^g)^g)+606105819,aS)+l
aT=22
o=base.I32_rotl(g+V+(n&(k^l)^k)-1044525330,aT)+n
p=base.I32_rotl(k+X+(o&(l^n)^l)-176418897,aR)+o
q=base.I32_rotl(l+Z+(p&(o^n)^n)+1200080426,U)+p
r=base.I32_rotl(aa+n+(q&(o^p)^o)-1473231341,aS)+q
s=base.I32_rotl(o+ab+(r&(p^q)^p)-45705983,aT)+r
t=base.I32_rotl(p+ac+(s&(q^r)^q)+1770035416,aR)+s
u=base.I32_rotl(q+ad+(t&(s^r)^r)-1958414417,U)+t
v=base.I32_rotl(ae+r+(u&(s^t)^s)-42063,aS)+u
w=base.I32_rotl(s+af+(v&(t^u)^t)-1990404162,aT)+v
x=base.I32_rotl(t+ag+(w&(u^v)^u)+1804603682,aR)+w
ak=base.I32_rotl(u+ah+(x&(w^v)^v)-40341101,U)+x
y=base.I32_rotl(ai+v+(ak&(w^x)^w)-1502002290,aS)+ak
z=base.I32_rotl(w+aj+(y&(x^ak)^x)+1236535329,aT)+y
aU=5
A=base.I32_rotl(x+S+((z^y)&ak^y)-165796510,aU)+z
aV=9
B=base.I32_rotl(ak+aa+((A^z)&y^z)-1069501632,aV)+A
aW=14
C=base.I32_rotl(af+y+((B^A)&z^A)+643717713,aW)+B
D=base.I32_rotl(z+Q+((B^C)&A^B)-373897302,Y)+C
E=base.I32_rotl(A+Z+((D^C)&B^C)-701558691,aU)+D
F=base.I32_rotl(B+ae+((E^D)&C^D)+38016083,aV)+E
G=base.I32_rotl(aj+C+((F^E)&D^E)-660478335,aW)+F
H=base.I32_rotl(D+X+((F^G)&E^F)-405537848,Y)+G
I=base.I32_rotl(E+ad+((H^G)&F^G)+568446438,aU)+H
J=base.I32_rotl(F+ai+((I^H)&G^H)-1019803690,aV)+I
K=base.I32_rotl(V+G+((J^I)&H^I)-187363961,aW)+J
L=base.I32_rotl(H+ac+((J^K)&I^J)+1163531501,Y)+K
N=base.I32_rotl(I+ah+((L^K)&J^K)-1444681467,aU)+L
al=base.I32_rotl(J+T+((N^L)&K^L)-51403784,aV)+N
aX=base.I32_rotl(ab+K+((al^N)&L^N)+1735328473,aW)+al
bx=al^aX
am=base.I32_rotl(L+ag+(N&bx^al)-1926607734,Y)+aX
an=base.I32_rotl(N+Z+(bx^am)-378558,R)+am
aY=11
ao=base.I32_rotl(al+ac+(am^aX^an)-2022574463,aY)+an
ap=base.I32_rotl(af+aX+(an^am^ao)+1839030562,W)+ao
aZ=23
aq=base.I32_rotl(am+ai+(an^ao^ap)-35309556,aZ)+ap
ar=base.I32_rotl(an+S+(aq^(ao^ap))-1530992060,R)+aq
as=base.I32_rotl(ao+X+(aq^ap^ar)+1272893353,aY)+ar
at=base.I32_rotl(ab+ap+(ar^aq^as)-155497632,W)+as
au=base.I32_rotl(aq+ae+(ar^as^at)-1094730640,aZ)+at
av=base.I32_rotl(ar+ah+(au^(as^at))+681279174,R)+au
aw=base.I32_rotl(as+Q+(au^at^av)-358537222,aY)+av
ax=base.I32_rotl(V+at+(av^au^aw)-722521979,W)+aw
ay=base.I32_rotl(au+aa+(av^aw^ax)+76029189,aZ)+ax
az=base.I32_rotl(av+ad+(ay^(aw^ax))-640364487,R)+ay
aA=base.I32_rotl(aw+ag+(ay^ax^az)-421815835,aY)+az
aB=base.I32_rotl(aj+ax+(az^ay^aA)+530742520,W)+aA
aC=base.I32_rotl(ay+T+(az^aA^aB)-995338651,aZ)+aB
f= -1
a0=6
aD=base.I32_rotl(az+Q+(aC|(aA^f)^aB)-198630844,a0)+aC
a1=10
aE=base.I32_rotl(aA+ab+(aD|(aB^f)^aC)+1126891415,a1)+aD
a2=15
aF=base.I32_rotl(ai+aB+(aE|(aC^f)^aD)-1416354905,a2)+aE
a3=21
aG=base.I32_rotl(aC+Z+(aF|(aD^f)^aE)-57434055,a3)+aF
aH=base.I32_rotl(aD+ag+(aG|(aE^f)^aF)+1700485571,a0)+aG
aI=base.I32_rotl(aE+V+(aH|(aF^f)^aG)-1894986606,a1)+aH
aJ=base.I32_rotl(ae+aF+(aI|(aG^f)^aH)-1051523,a2)+aI
aK=base.I32_rotl(aG+S+(aJ|(aH^f)^aI)-2054922799,a3)+aJ
aL=base.I32_rotl(aH+ac+(aK|(aI^f)^aJ)+1873313359,a0)+aK
aM=base.I32_rotl(aI+aj+(aL|(aJ^f)^aK)-30611744,a1)+aL
aN=base.I32_rotl(aa+aJ+(aM|(aK^f)^aL)-1560198380,a2)+aM
aO=base.I32_rotl(aK+ah+(aN|(aL^f)^aM)+1309151649,a3)+aN
aP=base.I32_rotl(aL+X+(aO|(aM^f)^aN)-145523070,a0)+aO
a4=base.I32_rotl(aM+af+(aP|(aN^f)^aO)-1120210379,a1)+aP
bh=base.I32_rotl(T+aN+(a4|(aO^f)^aP)+718787259,a2)+a4
by=g+bh+base.I32_rotl(aO+ad+(bh|(aP^f)^a4)-343485551,a3)
bz=bh+j
bA=a4+P
bB=aP+bg
bC= -64
bD=e-bC
bE=bw+bC
if bE!=0{e=bD
bw=bE
g=by
j=bz
P=bA
bg=bB
goto j
}
*_i32(a,uint32(d)+20)=bA
*_i32(a,uint32(d)+16)=bz
*_i32(a,uint32(d)+12)=by
*_i32(a,uint32(d)+8)=bB
bi=i&63
bF=bD
k:if bi!=0{goto l
}
m:c=b+24
aQ=b+48
bG= *_i32(a,uint32(c))
bH=63
bj=bG&bH
b2=128
*_u8(a,uint32(aQ+bj))=uint8(b2)
bI=bj+1
a5=bj^bH
if 7<uint32(a5){goto n
}
if a5!=0{goto o
}
p:bJ=64
b3=Fn9135(m,c,aQ,bJ)
a=m.M
b4= *_i32(a,uint32(c))
bK=bJ
bL=b4
bM=0
q:bN=bK-8
if bN!=0{goto r
}
s:bO=bL<<3
*_i32(a,uint32(c)+80)=bO
*_i32(a,uint32(c))=bO
b5= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+84)=b5
b6=Fn9135(m,c,aQ,64)
a=m.M
b7= *_i32(a,uint32(c)+8)
*_u8(a,uint32(b))=uint8(b7)
b8= *_i32(a,uint32(c)+8)
a6=8
b9=int32(uint32(b8)>>(uint(a6)%32))
*_u8(a,uint32(b)+1)=uint8(b9)
ca=int32(*_u16(a,uint32(c)+10))
*_u8(a,uint32(b)+2)=uint8(ca)
cb=int32(*_u8(a,uint32(c)+11))
*_u8(a,uint32(b)+3)=uint8(cb)
cc= *_i32(a,uint32(c)+12)
*_u8(a,uint32(b)+4)=uint8(cc)
cd= *_i32(a,uint32(c)+12)
ce=int32(uint32(cd)>>(uint(a6)%32))
*_u8(a,uint32(b)+5)=uint8(ce)
cf=int32(*_u16(a,uint32(c)+14))
*_u8(a,uint32(b)+6)=uint8(cf)
cg=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(b)+7)=uint8(cg)
ch= *_i32(a,uint32(c)+16)
*_u8(a,uint32(b)+8)=uint8(ch)
ci= *_i32(a,uint32(c)+16)
cj=int32(uint32(ci)>>(uint(a6)%32))
*_u8(a,uint32(b)+9)=uint8(cj)
ck=int32(*_u16(a,uint32(c)+18))
*_u8(a,uint32(b)+10)=uint8(ck)
cl=int32(*_u8(a,uint32(c)+19))
*_u8(a,uint32(b)+11)=uint8(cl)
cm= *_i32(a,uint32(c)+20)
*_u8(a,uint32(b)+12)=uint8(cm)
cn= *_i32(a,uint32(c)+20)
co=int32(uint32(cn)>>(uint(a6)%32))
*_u8(a,uint32(b)+13)=uint8(co)
cp=int32(*_u16(a,uint32(c)+22))
*_u8(a,uint32(b)+14)=uint8(cp)
cq=int32(*_u8(a,uint32(c)+23))
*_u8(a,uint32(b)+15)=uint8(cq)
Fn30705(m,c,152)
a=m.M
if bf!=0{goto t
}
O=Fn11440(m)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(O)+16)=32
*_i64(a,uint32(O)+8)=0
*_i64(a,uint32(O))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=O
a7=O+20
a8=b
bP=16
u:cu=int32(*_u8(a,uint32(a8)))
cv=int32(*_u8(a,uint32(int32(uint32(cu)>>4))+uint32(_consts[57])))
*_u8(a,uint32(a7))=uint8(cv)
bk=1
cw=int32(*_u8(a,uint32(a8)))
cx=int32(*_u8(a,uint32(cw&15)+uint32(_consts[57])))
*_u8(a,uint32(a7+bk))=uint8(cx)
bQ=bP-bk
if bQ!=0{a7=a7+2
a8=a8+bk
bP=bQ
goto u
}
cy=0
*_u8(a,uint32(O)+52)=uint8(cy)
goto e
v:bf=base.B2i32(bu!=0)
goto b
f:bf=0
goto b
g:bn=1
Fn11502(m,bn,2)
a=m.M
bS=m.ExcPending
if bS==0{bb=bn
bc=bl
bd=bl
be=0
goto d
}
a:return
c:bq=1
if bm==bq{goto f
}
br=int32(*_u8(a,uint32(l0)+72))
if br==3{bf=bq
goto b
}
bs=2
if br==bs{goto f
}
bt=l0- -64
bu=Fn11523(m,bt,2)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bu!=2{goto v
}
bb=9
bc=bt
bd=2
be=bs
goto d
h:bU= *_i32(a,uint32(a9))
ba=bU
goto c
i:bi=i
bF=bv
goto k
l:base.MemoryCopy(m,b+48,bF,bi)
goto m
n:bK=a5
bL=bG
bM=bI
goto q
o:base.MemoryFill(m,aQ+bI,int32(0),a5)
goto p
r:base.MemoryFill(m,aQ+bM,int32(0),bN)
goto s
t:h=Fn11438(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(h)+16)=16
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
cs=0
*_u8(a,uint32(h)+36)=uint8(cs)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=h
cz= *_i64(a,uint32(b))
*_i64(a,uint32(h)+20)=cz
cA= *_i64(a,uint32(b)+8)
*_i64(a,uint32(h)+28)=cA
goto e
}
func Fn9386(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,h,J,i,K,L,u,v,N,w,e,x,y,z int32
var A,O,j,k,l,n,P,o,f,p,q,Q,d,R,S,B int32
var C,T,U,V,W,D,E,X,Y,Z,aa,r,ab,F int32
var G,H,I,s,t,ac,ad,ae,af int64
_=R
g=0
c=m.G0
b=c+ -64
m.G0=b
h= *_i32(a,uint32(l0)+28)
if 3<=uint32(h){goto f
}
if h==0{goto g
}
i=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto h
}
u=1
v=Fn11520(m,i,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if v!=0{w=v
goto d
}
j=i
k=u
l=4
n=9
e:Fn11503(m,n,k,0,l,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i:m.G0=b- -64
return
b:q=c+ -16
Q=m.G0
d=Q-16
m.G0=d
if q!=0{goto j
}
k:m.G0=d+16
s= *_i64(a,uint32(b)+56)
t= *_i64(a,uint32(b)+48)
ac= *(*int64)(unsafe.Add(a,_consts[58]))
if t!=ac{goto l
}
ad= *(*int64)(unsafe.Add(a,_consts[59]))
if s==ad{goto b
}
l: *(*int64)(unsafe.Add(a,_consts[59]))=s
*(*int64)(unsafe.Add(a,_consts[58]))=t
ae=base.I64_rem_s(s,int64(1048576))
B=base.I32_wrap_i64(ae)
C=base.I32_wrap_i64(t)
if p!=0{goto m
}
*_i32(a,uint32(b)+40)=B
*_i32(a,uint32(b)+36)=C
*_i32(a,uint32(b)+32)=f
Z=Fn13852(m,0,8432116,c+-32)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
r=Z
n: *_i32(a,uint32(l1))=r
ab= *_i32(a,uint32(r)+4)
if ab&64!=0{goto o
}
F=262
p: *_i32(a,uint32(l1)+8)=F
goto i
c:f=o
p=0
goto b
q:f=e
p=base.B2i32(A!=0)
goto b
f:Fn11502(m,0,2)
a=m.M
J=m.ExcPending
if J==0{j=g
k=g
l=g
n=1
goto e
}
a:return
g:o=9844351
goto c
d:e=w+20
if h!=2{o=e
goto c
}
x=int32(*_u8(a,uint32(l0)+72))
if x==3{f=e
p=1
goto b
}
y=2
if x==y{o=e
goto c
}
z=l0- -64
A=Fn11523(m,z,2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if A!=2{goto q
}
j=z
k=2
l=y
n=9
goto e
h:L= *_i32(a,uint32(i))
w=L
goto d
j: *_i64(a,uint32(d)+8)=0
R=Fn37745(m,0,1000,d+8)
a=m.M
G= *_i64(a,uint32(d)+8)
H=1000000000
I=base.I64_div_u_s(G,H)
*_i64(a,uint32(q))=I
S=base.I32_div_u_s(base.I32_wrap_i64(G-I*H),int32(1000))
*_i64(a,uint32(q)+8)=base.I64_extend_i32_u(S)
goto k
m:T=Fn5951(m,c+-20,4,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!= -1{goto r
}
af=Fn5991(m,27992962)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
D=base.I32_wrap_i64(af)
*_i32(a,uint32(b)+44)=D
E=D
s: *_f64(a,uint32(c+-48))=base.F64_mul(base.F64_div(base.F64_convert_i32_u(E),float64(4.294967295e+09)),float64(10))
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=C
*_i32(a,uint32(b))=f
X=Fn13852(m,0,9286812,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r=X
goto n
r:V= *_i32(a,uint32(b)+44)
E=V
goto s
o:F=6
goto p
}
func Fn9716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var B,b,C,l,D,E,c,F,G,n,H,o,i,I,p,q int32
var r,s,t,J,j,d,u,f,g,K,L,v,N,O,P,Q int32
var R,w,h,S,k,T,e,x,y,z,U,A,V,W,X,Y int32
var Z,aa,ab,ac int32
var ad int64
B=m.G0
b=B-48
m.G0=b
Fn4352(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=0
D=Fn4355(m,28081424,l,l2,l0,l1,l,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[60]))
if D==0{i=c
goto d
}
if c!=0{goto e
}
o=0
f:i=o
d:I= *(*int32)(unsafe.Add(a,_consts[61]))
if I==0{goto g
}
h:Fn11491(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+48
return i
a:return 0
e:Fn4356(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(c)+84)
n=Fn3782(m,G,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[60]))=n
o=n
goto f
g:p=l4|base.B2i32(i!=0)
if p!=0{goto i
}
q=1
j:if q==0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[62]))
if r!=0{goto k
}
l: *_i32(a,uint32(b)+32)=7
*_i32(a,uint32(b)+24)=23707240
e=0
m:if p==0{goto n
}
o:if l3!=0{goto p
}
Fn13803(m,b+24)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
i:q=l3
goto j
q:Fn13803(m,b+24)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto h
r:t=Fn13257(m,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=t
j=0
d= *(*int32)(unsafe.Add(a,_consts[62]))
u= *_i32(a,uint32(d)+8)
if u==j{k=j
goto c
}
f=0
g=j
s:K= *_i32(a,uint32(d))
L= *_i32(a,uint32(d)+12)
v=K+L*f
N= *_i32(a,uint32(v)+8)
O= *_i32(a,uint32(v))
P=Fn9701(m,t,N,O,b+44)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+44)
if g!=0{goto t
}
w=R
u:if P!=0{goto v
}
h=g
w:S= *(*int32)(unsafe.Add(a,_consts[61]))
if S!=0{k=h
goto c
}
if f!=u-1{f=f+1
g=h
goto s
}
k=h
c:if d!=0{goto x
}
y:T= *(*int32)(unsafe.Add(a,_consts[61]))
if T!=0{goto q
}
e=k
goto m
k:s= *_i32(a,uint32(r)+8)
if s!=0{goto r
}
goto l
t:w=g
goto u
v:h=w
goto w
x: *_i32(a,uint32(d)+8)=0
goto y
n:if e!=0{goto z
}
x=9844351
A: *_i32(a,uint32(b))=x
if e!=0{goto B
}
y=9844351
C: *_i32(a,uint32(b)+4)=y
if e!=0{goto D
}
z=9844351
E: *_i32(a,uint32(b)+8)=z
U= *(*int32)(unsafe.Add(a,_consts[63]))
A=Fn11991(m,U,0,8605854,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(A)+16)
Fn11631(m,W,A,8551057,6,b+24)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto o
z:x=9560758
goto A
B:y=e
goto C
D:z=9560404
goto E
p:Fn13803(m,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l3)+8)=Z
ad= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l3))=ad
goto b
}
func Fn10198(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,ag,b,ah,ai,c,aj,j,f,q,B,r,ak,C,D,E int32
var al,am,an,ao,ap,aq,s,k,F,ar,G,t,g,H,as,at int32
var au,I,av,aw,ax,J,ay,K,L,u,az,aA,N,O,P,aB int32
var l,aC,aD,aE,aF,aG,aH,d,aI,aJ,aK,aL,aM,aN,Q,R int32
var v,S,T,aO,aP,U,e,aQ,n,h,w,V,x,aR,W,X int32
var Y,aS,aT,aU,aV,aW,aX,y,o,Z,aY,aa,z,i,ab,aZ int32
var a0,a1,ac,a2,a3,a4,ad,a5,ae,af,A,a6,a7,a8,a9,ba int32
var bb,bc,bd,be int64
p=0
ag=m.G0
b=ag-96
m.G0=b
ah= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(b)+88)=ah
bb= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(b)+80)=bb
bc= *(*int64)(unsafe.Add(a,_consts[66]))
*_i64(a,uint32(b)+72)=bc
ai= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+92)=p
c=Fn38022(m,20)
a=m.M
*_u8(a,uint32(c)+16)=uint8(p)
*_i64(a,uint32(c)+8)=4294967296
*_i64(a,uint32(c))=0
*_i32(a,uint32(b)+64)=ai
Fn9948(m,c,9106399,b- -64)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(c)+8)
q= *_i32(a,uint32(c))
if f!=0{goto h
}
ao= *_i32(a,uint32(j))
ap= *_i32(a,uint32(j)+12)
aq=base.I32_rem_u_s(int32(-1237862857),ap)
s=0
k=0
F=ao+aq<<2
i:ar= *_i32(a,uint32(F))
G= *_i32(a,uint32(ar))
if G==0{goto e
}
t=G
j:g= *_i32(a,uint32(t))
H= *_i32(a,uint32(g)+12)
if f==0{goto k
}
if H==1{goto b
}
at= *_i32(a,uint32(g)+8)
if s!=at{goto b
}
au=int32(*_u8(a,uint32(k)))
I= *_i32(a,uint32(g)+4)
av=int32(*_u8(a,uint32(I)))
if au!=av{goto b
}
aw=Fn37983(m,k,I,s)
a=m.M
if aw!=0{goto b
}
l:ax= *_i32(a,uint32(g))
*_i32(a,uint32(b+92))=ax
e:ay= *_i32(a,uint32(c)+12)
K=ay-1
*_i32(a,uint32(c)+12)=K
if K==0{goto m
}
n:u= *_i32(a,uint32(b)+92)
if u!=0{goto o
}
p:m.G0=b+96
return
a:return
h:if q==0{goto q
}
B=5381
r=f
r:ak=int32(*_i8(a,uint32(r)))
C=ak^B*33
D=r+1
if uint32(D)<uint32(f+q){B=C
r=D
goto r
}
E=C
s:al= *_i32(a,uint32(j))
am= *_i32(a,uint32(j)+12)
an=base.I32_rem_u_s(E,am)
s=q
k=f
F=al+an<<2
goto i
q:E=5381
goto s
b:J= *_i32(a,uint32(t)+8)
if J!=0{t=J
goto j
}
goto e
k:if H==0{goto b
}
as= *_i32(a,uint32(g)+4)
if as==k{goto l
}
goto b
m:L= *_i32(a,uint32(c)+8)
if L!=0{goto t
}
u:Fn38023(m,c)
a=m.M
goto n
t:Fn38023(m,L)
a=m.M
goto u
o:az= *_i32(a,uint32(l0)+4)
switch az-16{case 0:goto v
default:l=p
case 16:goto w
}
f:aC= *_i32(a,uint32(u))
aD= *_i32(a,uint32(aC)+8)
aE= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b)+52)=l-aE
*_i32(a,uint32(b)+48)=aD
Fn9948(m,b+72,9770816,b+48)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l1)+24)
aH=0
d=Fn38022(m,20)
a=m.M
*_u8(a,uint32(d)+16)=uint8(aH)
*_i64(a,uint32(d)+8)=4294967296
*_i64(a,uint32(d))=0
*_i32(a,uint32(b)+32)=aG
Fn9948(m,d,9106399,b+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(d)+8)
aL= *_i32(a,uint32(d))
Fn9888(m,aJ,aK,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(d)+12)
Q=aN-1
*_i32(a,uint32(d)+12)=Q
if Q==0{goto x
}
y:v= *(*int32)(unsafe.Add(a,_consts[67]))
S= *_i32(a,uint32(v)+4)
if uint32(S)<2{goto d
}
T= *_i32(a,uint32(v)+12)
if T==0{goto d
}
aO= *_i32(a,uint32(v)+8)
aP= *_i32(a,uint32(T+aO*(S-2))+24)
U=0
*_i32(a,uint32(b)+92)=U
e=Fn38022(m,20)
a=m.M
*_u8(a,uint32(e)+16)=uint8(U)
*_i64(a,uint32(e)+8)=4294967296
*_i64(a,uint32(e))=0
*_i32(a,uint32(b)+16)=aP
Fn9948(m,e,9106399,b+16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
n= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(e)+8)
w= *_i32(a,uint32(e))
if h!=0{goto z
}
aV= *_i32(a,uint32(n))
aW= *_i32(a,uint32(n)+12)
aX=base.I32_rem_u_s(int32(-1237862857),aW)
y=0
o=0
Z=aV+aX<<2
A:aY= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(aY))
if aa==0{goto g
}
z=aa
B:i= *_i32(a,uint32(z))
ab= *_i32(a,uint32(i)+12)
if h==0{goto C
}
if ab==1{goto c
}
a0= *_i32(a,uint32(i)+8)
if y!=a0{goto c
}
a1=int32(*_u8(a,uint32(o)))
ac= *_i32(a,uint32(i)+4)
a2=int32(*_u8(a,uint32(ac)))
if a1!=a2{goto c
}
a3=Fn37983(m,o,ac,y)
a=m.M
if a3!=0{goto c
}
D:a4= *_i32(a,uint32(i))
*_i32(a,uint32(b+92))=a4
g:a5= *_i32(a,uint32(e)+12)
ae=a5-1
*_i32(a,uint32(e)+12)=ae
if ae==0{goto E
}
F:A= *_i32(a,uint32(b)+92)
if A==0{goto d
}
a6= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=a6+l
d:a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b))=a8
Fn9881(m,a7,8635152,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+80)
Fn38023(m,ba)
a=m.M
goto p
v:bd=Fn9959(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
be= *_i64(a,uint32(l1)+88)
l=base.I32_wrap_i64(bd-be)
goto f
w:aA= *(*int32)(unsafe.Add(a,_consts[68]))
N= *_i32(a,uint32(aA+8))
O= *_i32(a,uint32(l1)+76)
if O<=N{goto G
}
P=0
H:l=P
goto f
G:P=N-O
goto H
x:R= *_i32(a,uint32(d)+8)
if R!=0{goto I
}
J:Fn38023(m,d)
a=m.M
goto y
I:Fn38023(m,R)
a=m.M
goto J
z:if w==0{goto K
}
V=5381
x=h
L:aR=int32(*_i8(a,uint32(x)))
W=aR^V*33
X=x+1
if uint32(X)<uint32(h+w){V=W
x=X
goto L
}
Y=W
M:aS= *_i32(a,uint32(n))
aT= *_i32(a,uint32(n)+12)
aU=base.I32_rem_u_s(Y,aT)
y=w
o=h
Z=aS+aU<<2
goto A
K:Y=5381
goto M
c:ad= *_i32(a,uint32(z)+8)
if ad!=0{z=ad
goto B
}
goto g
C:if ab==0{goto c
}
aZ= *_i32(a,uint32(i)+4)
if aZ==o{goto D
}
goto c
E:af= *_i32(a,uint32(e)+8)
if af!=0{goto N
}
O:Fn38023(m,e)
a=m.M
goto F
N:Fn38023(m,af)
a=m.M
goto O
}
func Fn10659(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,p,q,g,r,d,s,t,h,u,v,w,x,y,z int32
var b,i,A,e,B,C,D,E,F,G,H,j,I,J,K,L int32
var N,O,P,k,Q,R,S,T,U,l,V,W,X,Y,Z,aa int32
var ab,n,ac,ad,ae,af,ag,ah,ai,f,aj int32
var ak,al,am int64
_=K
c=l1
o=m.G0
p=m.G4
if o-p<65536{goto e
}
q=m.G0
m.G0=q-32
g= *(*int32)(unsafe.Add(a,_consts[69]))
r= *(*int32)(unsafe.Add(a,_consts[70]))
d=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,1,g<<2+12,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if d!=0{goto f
}
c:f=0
d:aj=m.G0
m.G0=aj+32
return f
e:base.Wasm_trap_unreachable()
for{}
a:return 0
f:t= *(*int32)(unsafe.Add(a,_consts[70]))
h=m.T0[t].(func(*base.Module,int32,int32,int32)int32)(m,1,g<<2+872,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(d))=h
if h==0{goto g
}
*_u8(a,uint32(d)+4)=uint8(c)
x= *(*int32)(unsafe.Add(a,_consts[71]))
y=m.T0[x].(func(*base.Module)int32)(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(d)+8)=y
b= *_i32(a,uint32(d))
i=b+140
Fn10579(m,i,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+724)=b+728
*_i32(a,uint32(b)+136)=i
e=b+96
Fn10576(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+88)=e
C= *_i32(a,uint32(b)+120)
D= *_i32(a,uint32(C)+4)
m.T0[D].(func(*base.Module,int32))(m,e)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_u8(a,uint32(b)+868)=uint8(c)
F= *(*int32)(unsafe.Add(a,_consts[72]))
G=m.T0[F].(func(*base.Module)int32)(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+864)=G
ak= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+836)=ak
al= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+844)=al
am= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+852)=am
j=b+700
*_i32(a,uint32(j))=0
*_i32(a,uint32(j)+4)=27829252
I= *_i32(a,uint32(b)+864)
J= *_i32(a,uint32(I)+164)
K=m.T0[J].(func(*base.Module,int32)int32)(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn10802(m,b+788,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+788)
P= *_i32(a,uint32(b)+136)
if l0!=0{goto h
}
k=27829656
i:Q= *_i32(a,uint32(k)+12)
R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,c,O,P)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b))=R
T= *_i32(a,uint32(b)+788)
U= *_i32(a,uint32(b)+136)
if l0!=0{goto j
}
l=27829656
k:V= *_i32(a,uint32(l)+16)
W=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,c,T,U)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(b)+4)=W
Y= *(*int32)(unsafe.Add(a,_consts[73]))
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,b,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+8)=Z
ab= *(*int32)(unsafe.Add(a,_consts[74]))
n=m.T0[ab].(func(*base.Module)int32)(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+860)=n
ad= *_i32(a,uint32(b))
if ad==0{goto b
}
ae= *_i32(a,uint32(b)+4)
if ae==0{goto b
}
af= *_i32(a,uint32(b)+8)
if af==0{goto b
}
if n==0{goto b
}
f=d
goto d
g:v= *(*int32)(unsafe.Add(a,_consts[75]))
m.T0[v].(func(*base.Module,int32,int32))(m,d,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f=0
goto d
h:k=l0
goto i
j:l=l0
goto k
b:ag= *_i32(a,uint32(d)+8)
ah= *_i32(a,uint32(ag)+8)
m.T0[ah].(func(*base.Module,int32))(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
goto c
}
func Fn10732(m*base.Module,l0 int32)int32{a:=m.M
var F,G,H,i,b,p,q,I,J,K,r,L,N,O,d,j int32
var e,s,c,t,u,v,w,k,x,y,z,P,Q,R,S,T int32
var U,V,W,A,X,Y,B,Z,l,C,n,D,aa,ab,ac,ad int32
var o,f,g,h,E,ae int32
var af,ag,ah,ai,aj,ak int64
_=R
F=m.G0
G=m.G4
if F-G<65536{goto f
}
H=m.G0
m.G0=H-32
i=1
if l0==0{h=i
goto c
}
b= *_i32(a,uint32(l0))
if b==0{h=i
goto c
}
p= *_i32(a,uint32(b))
if p==0{h=i
goto c
}
q= *_i32(a,uint32(b)+88)
I= *_i32(a,uint32(q)+556)
J= *_i32(a,uint32(I))
m.T0[J].(func(*base.Module,int32))(m,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
r= *_i32(a,uint32(p)+136)
L= *_i32(a,uint32(r)+556)
N= *_i32(a,uint32(L))
m.T0[N].(func(*base.Module,int32))(m,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
af= *_i64(a,uint32(b)+8)
if af==0{goto g
}
d= *_i32(a,uint32(b))
j= *_i32(a,uint32(b)+44)
if j==0{goto b
}
e= *_i32(a,uint32(b)+36)
if e==0{goto b
}
s=0
if e!=1{goto h
}
x=s
i:y=j+x*24
z= *_i32(a,uint32(y)+20)
if z&1==0{goto b
}
*_i32(a,uint32(y)+20)=z& -2
b:P= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(P)+160)
R=m.T0[Q].(func(*base.Module,int32)int32)(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(d)+704)
U= *_i32(a,uint32(T))
V=m.T0[U].(func(*base.Module,int32)int32)(m,d+700)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=1{o=0
goto d
}
A= *_i32(a,uint32(b))
ag=int64(*_u32(a,uint32(b)+8))
X= *_i32(a,uint32(A)+860)
Y= *_i32(a,uint32(X)+56)
B=m.T0[Y].(func(*base.Module,int32,int64)int32)(m,A,ag)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if B!=1{o=B
goto d
}
l= *_i32(a,uint32(b)+88)
C= *_i32(a,uint32(l)+556)
n= *_i32(a,uint32(d)+136)
D= *_i32(a,uint32(n)+520)
if D!=0{goto j
}
ac= *_i32(a,uint32(C))
m.T0[ac].(func(*base.Module,int32))(m,l)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:o=1
d:f= *_i32(a,uint32(b)+52)
g= *_i32(a,uint32(d)+88)
ah= *_i64(a,uint32(g)+24)
*_i64(a,uint32(f)+24)=ah
ai= *_i64(a,uint32(g)+16)
*_i64(a,uint32(f)+16)=ai
aj= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=aj
ak= *_i64(a,uint32(g))
*_i64(a,uint32(f))=ak
h=o
c:E=h
k:ae=m.G0
m.G0=ae+32
return E
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:E=0
goto k
h:c=j+44
t=s
l:u=c-24
v= *_i32(a,uint32(u))
if v&1!=0{goto m
}
n:w= *_i32(a,uint32(c))
if w&1!=0{goto o
}
p:k=t+2
if e&-2!=k{c=c+48
t=k
goto l
}
if e&1==0{goto b
}
x=k
goto i
m: *_i32(a,uint32(u))=v& -2
goto n
o: *_i32(a,uint32(c))=w& -2
goto p
j:aa= *_i32(a,uint32(C)+4)
m.T0[aa].(func(*base.Module,int32,int32,int32,int32))(m,l,D,n+513,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
goto e
}
func Fn10769(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,U,V,b,W,X,Y,Z,aa,ab,d,v,w,x,ac,ad int32
var ae,af,ag,y,z,A,ah,ai,aj,ak,B,C,D,E,al,am int32
var an,F,ao,f,j,g,ap,aq,k,l,e,G,n,H,I,J int32
var o,ar,K,L,N,as,c,p,O,q,P,at,r,au,Q,av int32
var s,aw,h int32
var R,t,S,u,i,ax int64
T=m.G0
U=m.G4
if T-U<65536{goto i
}
V=m.G0
b=V-608
m.G0=b
W= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(W)+40)
m.T0[X].(func(*base.Module,int32))(m,b+24)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(b)+36)=Z
aa= *_i32(a,uint32(l0)+12)
if aa!=0{goto j
}
k:r=0
au= *_i32(a,uint32(b)+32)
Q= *_i32(a,uint32(au)+8)
if Q==r{h=r
goto c
}
m.T0[Q].(func(*base.Module,int32))(m,b+24)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h=r
c:m.G0=b+608
return h
i:base.Wasm_trap_unreachable()
for{}
a:return 0
d:m.T0[s].(func(*base.Module,int32))(m,b+24)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
h=1
goto c
j:ab= *_i32(a,uint32(l0))
d=0
v=ab
w=0
l:x=d+v
*_i32(a,uint32(b)+40)=x
*_i32(a,uint32(x+100))=0
ac= *_i32(a,uint32(b)+32)
ad= *_i32(a,uint32(ac))
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,l1,b+24)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==1{goto m
}
z= *_i32(a,uint32(b)+568)
if z!=0{goto n
}
C= *_i32(a,uint32(l0))
D=C+d
E= *_i32(a,uint32(D+96))
al= *_i32(a,uint32(E*12)+uint32(_consts[76]))
if al!=0{goto o
}
*_i32(a,uint32(b))=E
Fn10898(m,0,2,8554538,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+32)
F= *_i32(a,uint32(an)+8)
if F!=0{s=F
goto d
}
e:h=1
goto c
o:ao= *_i32(a,uint32(b)+40)
f= *_i32(a,uint32(ao))
j=int32(*_i8(a,uint32(f)+20))
if 57<j{goto f
}
g= *_i32(a,uint32(f)+16)
if 47<j{goto g
}
if j!=45{goto f
}
ap=int32(*_u8(a,uint32(f)+21))
if 245<uint32((ap-58)&255){goto g
}
f:aq=0
*_u8(a,uint32(D+4))=uint8(aq)
q=C
h:P=w+1
at= *_i32(a,uint32(l0)+12)
if uint32(P)<uint32(at){d=d+112
v=q
w=P
goto l
}
goto k
m:ag= *_i32(a,uint32(b)+32)
y= *_i32(a,uint32(ag)+8)
if y!=0{s=y
goto d
}
goto e
n:A= *_i32(a,uint32(l1)+136)
ah= *_i32(a,uint32(A)+556)
ai= *_i32(a,uint32(ah)+4)
m.T0[ai].(func(*base.Module,int32,int32,int32,int32))(m,A,z,b+561,b+48)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+32)
B= *_i32(a,uint32(ak)+8)
if B==0{goto e
}
s=B
goto d
g:k=f+20
l=b+16
e=0
G=int32(*_u8(a,uint32(k)))
n=base.B2i32(G==45)
H=k+n
R=int64(*_i8(a,uint32(H)))
if base.B2i32(1<uint32(g))&base.B2i32(R==48)!=0{c=e
goto b
}
if 19<g-n{c=e
goto b
}
t=R-48
*_i64(a,uint32(l))=t
if G==45{goto p
}
I=1
q:if g!=I{goto r
}
i=t
s:as=int32(*_u8(a,uint32(k)))
if as==45{goto t
}
if i<0{c=e
goto b
}
u:c=1
b:p= *_i32(a,uint32(l0))
O=p+d
*_u8(a,uint32(O+4))=uint8(c)
if c==0{q=p
goto h
}
ax= *_i64(a,uint32(b)+16)
*_i64(a,uint32(O+8))=ax
q=p
goto h
p:I=2
goto q
r:J=n^ -1+g
S=t
o=H+1
v:ar=int32(*_u8(a,uint32(o)))
K=ar-48
if 9<uint32(K&255){c=e
goto b
}
u=S*10+base.I64_extend_i32_u(K)&255
*_i64(a,uint32(l))=u
L=1
N=J-L
if N!=0{J=N
S=u
o=o+L
goto v
}
i=u
goto s
t:if i-1<0{c=e
goto b
}
*_i64(a,uint32(l))=0-i
goto u
}
func Fn10822(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,e,k,c,b,i,v,w,x,l,f,y,z,A int32
var j,B,C,D,E,F,n,G,H,I,J,K,d,L,o,N int32
var O,P,p,Q,R,q,g,S,T,U,V,h,W,X,Y,r int32
var Z,aa,ab,ac int64
s=m.G0
t=m.G4
if s-t<65536{goto g
}
u=m.G0
e=u-16
m.G0=e
k= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l0)+788)
i= *_i32(a,uint32(l0)+136)
v= *_i32(a,uint32(c)+8)
w= *_i32(a,uint32(v)+36)
m.T0[w].(func(*base.Module,int32,int32,int32))(m,c,b,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
l=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if l!=1{goto b
}
f= *(*int32)(unsafe.Add(a,_consts[78]))
if f==0{goto b
}
y= *_i32(a,uint32(f))
if y==13{goto b
}
Z= *_i64(a,uint32(f)+112)
*_i64(a,uint32(f)+112)=Z+1
b:if b==0{goto c
}
if l==0{goto c
}
z= *_i32(a,uint32(b))
if z==13{goto c
}
aa= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+112)=aa+1
c:A= *_i32(a,uint32(l1)+16)
if A!=0{goto h
}
i:B= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(e)+15)=uint8(B)
C= *_i32(a,uint32(c)+8)
D= *_i32(a,uint32(C)+52)
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,c,k,e+11,1,b,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h=E
f:if h!=0{r=h
goto j
}
k:W= *_i32(a,uint32(l0)+704)
X= *_i32(a,uint32(W)+4)
m.T0[X].(func(*base.Module,int32,int32))(m,l0+700,6)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r=0
j:m.G0=e+16
return r
g:base.Wasm_trap_unreachable()
for{}
a:return 0
l:n=j+5
G= *_i32(a,uint32(c)+4)
if uint32(G)<uint32(n){goto m
}
K= *_i32(a,uint32(c))
d=K
n:if d==0{goto k
}
L= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(d)+4)=uint8(L)
o= *_i32(a,uint32(l1)+20)
if o!=0{goto o
}
p:O= *_i32(a,uint32(c)+8)
P= *_i32(a,uint32(O)+52)
p=m.T0[P].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,c,k,d,j+1,b,i)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c))
if d==R{h=p
goto f
}
q=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if q!=1{goto d
}
g= *(*int32)(unsafe.Add(a,_consts[78]))
if g==0{goto d
}
S= *_i32(a,uint32(g))
if S==49{goto d
}
ab= *_i64(a,uint32(g)+400)
*_i64(a,uint32(g)+400)=ab+1
d:if b==0{goto e
}
if q==0{goto e
}
T= *_i32(a,uint32(b))
if T==49{goto e
}
ac= *_i64(a,uint32(b)+400)
*_i64(a,uint32(b)+400)=ac+1
e:U= *(*int32)(unsafe.Add(a,_consts[80]))
m.T0[U].(func(*base.Module,int32))(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
h=p
goto f
h:j= *_i32(a,uint32(l1)+20)
if j!=0{goto l
}
goto i
m:H= *(*int32)(unsafe.Add(a,_consts[79]))
I=m.T0[H].(func(*base.Module,int32)int32)(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=I
goto n
o:N= *_i32(a,uint32(l1)+16)
base.MemoryCopy(m,d+5,N,o)
goto p
}
func Fn10977(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,y,b,l,z,A,B,n,o,p,q,C,D,E,F int32
var r,c,G,H,I,s,h,d,J,K,L,i,N,O,P,t int32
var Q,u,j,R,k,S,T,U,V,W,X,f,g,Y,Z,v int32
var aa,e int32
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-16
m.G0=b
l=0
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=l
z=int32(*_u8(a,uint32(l0)+8))
switch z-1{case 0:goto e
default:case 5:goto f
}
c:r=0
c=Fn11470(m,1,20)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11607(m,l0,r,r,b+12,c,b+8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto g
}
Fn11415(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=U
Fn10898(m,8786758,2,8635152,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+8)
Fn11415(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=0
h:g= *_i32(a,uint32(b)+12)
if g==0{e=f
goto b
}
Y=int32(*_u8(a,uint32(g)+4))
if Y&64!=0{e=f
goto b
}
Z= *_i32(a,uint32(g))
v=Z-1
*_i32(a,uint32(g))=v
if v!=0{e=f
goto b
}
Fn11415(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e=f
b:m.G0=b+16
return e
d:base.Wasm_trap_unreachable()
for{}
f:n= *_i32(a,uint32(l0))
o= *_i32(a,uint32(n)+16)
if o==0{goto c
}
p=Fn13251(m,28086656,n+20,o)
a=m.M
if p==0{goto c
}
q= *_i32(a,uint32(l0))
C= *_i32(a,uint32(q)+16)
D= *_i32(a,uint32(p))
E=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,q+20,C,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=E
goto b
e:A=Fn10974(m,23672256,22,8496,l1,l2)
a=m.M
B=m.ExcPending
if B==0{e=A
goto b
}
a:return 0
g:s=1
h= *_i32(a,uint32(b)+12)
d=Fn11470(m,s,44)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(h)+4))
if K&64==0{goto i
}
j: *_i32(a,uint32(d)+12)=l1
*_i32(a,uint32(d))=h
*_i32(a,uint32(d)+4)=l2&-61456|s
if l1!=0{goto k
}
i=16384
l: *_i32(a,uint32(d)+20)=i
N=Fn11462(m,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(d)+16)=N
P= *_i32(a,uint32(c))
if P==28090144{goto m
}
n:j= *_i32(a,uint32(c)+12)
if j!=0{goto o
}
p:k= *_i32(a,uint32(c)+16)
if k!=0{goto q
}
r: *_i32(a,uint32(d)+40)=c
f=d
goto h
i:L= *_i32(a,uint32(h))
*_i32(a,uint32(h))=L+1
goto j
k:i=(l1+4095)& -4096
goto l
m:t=Fn11446(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
u= *_i32(a,uint32(c))
base.MemoryCopy(m,t,u,int32(156))
*_i32(a,uint32(u)+8)=0
*_i32(a,uint32(c))=t
goto n
o:R= *_i32(a,uint32(j))
*_i32(a,uint32(j))=R+1
goto p
q:S= *_i32(a,uint32(k))
*_i32(a,uint32(k))=S+1
goto r
}
func Fn11032(m*base.Module,l0 int32){a:=m.M
var R,S,T,c,n,x,o,b,y,z,A,U,d,p,B,C int32
var q,e,g,V,D,W,X,Y,Z,k,h,aa,E,r,ab,s int32
var i,F,t,G,H,I,u,ac,J,K,L,ad,f,ae,af,ag int32
var j,ah,ai,aj,ak,al,N,am,O int32
var P,v,Q,w,l,an int64
_,_=ae,ai
R=m.G0
S=m.G4
if R-S<65536{goto g
}
T=m.G0
c=T-32
m.G0=c
n= *(*int32)(unsafe.Add(a,_consts[81]))
if n==0{goto e
}
x= *_i32(a,uint32(n))
if x==0{goto e
}
o=n
b=x
h:y= *_i32(a,uint32(l0))
z=61
A=Fn37989(m,b,z)
a=m.M
U=int32(*_u8(a,uint32(A)))
if U==z{goto i
}
d=0
j:if d==0{goto a
}
if b==d{goto a
}
if uint32(b)<uint32(d){goto k
}
l:q=d+1
e=Fn37997(m,q)
a=m.M
if 2<=uint32(e){goto m
}
if e==0{goto n
}
Y=int32(*_u8(a,uint32(q)))
Z= *_i32(a,uint32(Y<<2)+uint32(_consts[7]))
k=Z
f:h=d-b
*_i32(a,uint32(c)+16)=k
aa= *_i32(a,uint32(k)+4)
if aa&64!=0{goto o
}
E=262
p: *_i32(a,uint32(c)+24)=E
r=int32(*_i8(a,uint32(b)))
if 57<r{goto d
}
if r<=47{goto q
}
r:s=c+8
i=0
F=int32(*_u8(a,uint32(b)))
t=base.B2i32(F==45)
G=b+t
P=int64(*_i8(a,uint32(G)))
if base.B2i32(1<uint32(h))&base.B2i32(P==48)!=0{f=i
goto b
}
if 19<h-t{f=i
goto b
}
v=P-48
*_i64(a,uint32(s))=v
if F==45{goto s
}
H=1
t:if h!=H{goto u
}
l=v
v:ad=int32(*_u8(a,uint32(b)))
if ad==45{goto w
}
if l<0{f=i
goto b
}
x:f=1
b:if f==0{goto d
}
an= *_i64(a,uint32(c)+8)
ae=Fn13303(m,y,an,c+16)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
a:O= *_i32(a,uint32(o)+4)
if O!=0{o=o+4
b=O
goto h
}
e:m.G0=c+32
return
g:base.Wasm_trap_unreachable()
for{}
i:d=A
goto j
k:p=b
y:B=int32(*_u8(a,uint32(p)))
switch B-32{case 0,14:goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto z
default:}
if B==91{goto a
}
z:C=p+1
if C!=d{p=C
goto y
}
goto l
m:g=Fn11465(m,e,1,24)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
*_i32(a,uint32(g)+16)=e
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
D=g+20
if e!=0{goto A
}
B:W=0
*_u8(a,uint32(e+D))=uint8(W)
k=g
goto f
c:return
A:base.MemoryCopy(m,D,q,e)
goto B
n:X= *(*int32)(unsafe.Add(a,_consts[3]))
k=X
goto f
o:E=6
goto p
d:ag= *(*int32)(unsafe.Add(a,_consts[82]))
j=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,b,h,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
ai=Fn13287(m,y,j,c+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
ak=int32(*_u8(a,uint32(j)+4))
if ak&64!=0{goto a
}
al= *_i32(a,uint32(j))
N=al-1
*_i32(a,uint32(j))=N
if N!=0{goto a
}
Fn11415(m,j)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
goto a
q:if r!=45{goto d
}
ab=int32(*_u8(a,uint32(b)+1))
if uint32((ab-58)&255)<246{goto d
}
goto r
s:H=2
goto t
u:I=t^ -1+h
Q=v
u=G+1
C:ac=int32(*_u8(a,uint32(u)))
J=ac-48
if 9<uint32(J&255){f=i
goto b
}
w=Q*10+base.I64_extend_i32_u(J)&255
*_i64(a,uint32(s))=w
K=1
L=I-K
if L!=0{I=L
Q=w
u=u+K
goto C
}
l=w
goto v
w:if l-1<0{f=i
goto b
}
*_i64(a,uint32(s))=0-l
goto x
}
func Fn11340(m*base.Module,l0 int32){a:=m.M
var p,b,g,q,r,s,t,u,v,w,x,y,z,A,B,C int32
var D,E,h,F,G,e,H,I,d,J,K,i,L,f,j,k int32
var N,O,P,Q,l,n,R,S,T,U,V,W,X,Y,Z,c int32
var aa,ab,o,ac int32
var ad int64
var ae float64
_,_,_,_,_,_,_,_,_,_,_=r,u,x,A,D,J,N,P,T,W,Y
p=m.G0
b=p-48
m.G0=b
g=int32(*_u8(a,uint32(l0)+8))
switch g-1{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
case 5:goto j
case 6:goto k
default:}
*_i32(a,uint32(b))=g
V= *(*int32)(unsafe.Add(a,_consts[83]))
W=Fn37939(m,V,9534122,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b+48
return
c:Y=Fn37951(m,9560163,2,1,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c= *_i32(a,uint32(b)+40)
if c==0{goto b
}
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{goto b
}
ab= *_i32(a,uint32(c))
o=ab-1
*_i32(a,uint32(c))=o
if o!=0{goto b
}
Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
k:S= *(*int32)(unsafe.Add(a,_consts[83]))
T=Fn37951(m,9546366,11,1,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
j: *_i64(a,uint32(b)+40)=0
h= *_i32(a,uint32(l0))
F= *_i32(a,uint32(h)+16)
Fn13745(m,b+40,h+20,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e= *_i32(a,uint32(b)+40)
if e!=0{goto l
}
m:d= *(*int32)(unsafe.Add(a,_consts[83]))
J=Fn37951(m,9597481,9,1,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i= *_i32(a,uint32(b)+40)
L= *_i32(a,uint32(i)+16)
if L==0{goto c
}
f=0
j=i
n:k=int32(*_i8(a,uint32(f+j+20)))
if k==34{goto o
}
P=Fn37942(m,k,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:l=f+1
n= *_i32(a,uint32(b)+40)
R= *_i32(a,uint32(n)+16)
if uint32(l)<uint32(R){f=l
j=n
goto n
}
goto c
i:ae= *_f64(a,uint32(l0))
*_f64(a,uint32(b)+32)=ae
C= *(*int32)(unsafe.Add(a,_consts[83]))
D=Fn37939(m,C,9527709,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:ad= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+16)=ad
z= *(*int32)(unsafe.Add(a,_consts[83]))
A=Fn37939(m,z,9531670,b+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
g:w= *(*int32)(unsafe.Add(a,_consts[83]))
x=Fn37951(m,9528257,11,1,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:t= *(*int32)(unsafe.Add(a,_consts[83]))
u=Fn37951(m,9528785,12,1,t)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e:q= *(*int32)(unsafe.Add(a,_consts[83]))
r=Fn37951(m,8793883,5,1,q)
a=m.M
s=m.ExcPending
if s==0{goto b
}
a:return
l:H= *_i32(a,uint32(e)+16)
I=0
*_u8(a,uint32(e+H)+20)=uint8(I)
goto m
o:N=Fn37951(m,9595556,2,1,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
goto d
}
func Fn11354(m*base.Module,l0 int32)int32{a:=m.M
var ad,b,c,ae,af,h,q,i,r,s,t,u,j,v,w,x int32
var y,z,A,B,C,D,k,d,E,F,G,H,I,J,K,L int32
var N,O,P,Q,g,R,S,T,U,ag,V,W,l,X,e,n int32
var Y,ah,Z,o,aa,ai,ab,p,ac,f int32
ad=int32(*_u8(a,uint32(l0)+9))
if ad!=0{b= -1073741696
}else{b= -2147483520
}
c= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(c)+24)
if ae==0{return b|536870912
}
af=int32(*_u8(a,uint32(c)+8))
if af&4!=0{h=b|2097152
q= *_i32(a,uint32(c)+20)
if q==0{f=h
}else{i= *_i32(a,uint32(c)+16)
r=4
s=q<<(uint(r)%32)
t=s-16
u=(int32(uint32(t)>>(uint(r)%32))+1)&3
if u==0{D=i
k=h
}else{j=i
v=u<<4
w=h
for{x=int32(*_u8(a,uint32(j+8)))
if x!=0{y=int32(1024)<<(uint(x)%32)
}else{y=0
}
z=y|w
A=16
B=j+A
C=v-A
if C!=0{j=B
v=C
w=z
continue
}
break
break
}
D=B
k=z
}
if uint32(t)<48{f=k
}else{d=D
E=k
for{F=int32(*_u8(a,uint32(d+56)))
if F!=0{G=int32(1024)<<(uint(F)%32)
}else{G=0
}
H=int32(*_u8(a,uint32(d+40)))
if H!=0{I=int32(1024)<<(uint(H)%32)
}else{I=0
}
J=int32(*_u8(a,uint32(d+24)))
if J!=0{K=int32(1024)<<(uint(J)%32)
}else{K=0
}
L=int32(*_u8(a,uint32(d+8)))
if L!=0{N=int32(1024)<<(uint(L)%32)
}else{N=0
}
O=G|(I|(K|(N|E)))
P=d- -64
if P!=i+s{d=P
E=O
continue
}
break
break
}
f=O
}
}
}else{Q= *_i32(a,uint32(c)+20)
if Q==0{f=b
}else{g= *_i32(a,uint32(c)+16)
R=Q<<5
S=32
T=R-S
if T&S!=0{l=b
X=g
}else{U=int32(*_u8(a,uint32(g)+8))
if U!=0{ag= *_i32(a,uint32(g)+24)
if ag!=0{V=8388608
}else{V=4194304
}
W=int32(int64(int32(1024)<<(uint(U)%32))|int64(V))|b
}else{W=b
}
l=W
X=g+32
}
if T==0{f=l
}else{e=X
n=l
for{Y=int32(*_u8(a,uint32(e+8)))
if Y!=0{ah= *_i32(a,uint32(e+24))
if ah!=0{Z=8388608
}else{Z=4194304
}
o=int32(int64(int32(1024)<<(uint(Y)%32))|int64(Z))|n
}else{o=n
}
aa=int32(*_u8(a,uint32(e+40)))
if aa!=0{ai= *_i32(a,uint32(e+56))
if ai!=0{ab=8388608
}else{ab=4194304
}
p=int32(int64(int32(1024)<<(uint(aa)%32))|int64(ab))|o
}else{p=o
}
ac=e- -64
if ac!=g+R{e=ac
n=p
continue
}
break
break
}
f=p
}
}
}
return f
}
func Fn11499(m*base.Module,l0 int32)int32{a:=m.M
var b,c,g,d,e,h,i,j,f int32
b=int32(*_u8(a,uint32(l0)+8))
if b==10{goto a
}
d=l0
e=b
b:switch e&255-2{case 0,1,16:goto c
case 2:goto d
case 3:goto e
case 4:goto f
case 5:goto g
case 6:goto h
case 7:goto i
case 8,9,13,15:goto j
case 10:goto k
case 11:goto l
case 12:goto m
case 14:goto n
case 17:goto o
default:f=8793884
}
p:return f
c:f=8787396
goto p
j:base.Wasm_trap_unreachable()
for{}
o:return 8524527
n:return 9023364
m:return 9017202
g:return 8423666
l:return 8952703
k:return 8952984
i:return 8987399
f:return 8850815
e:return 8524692
d:return 8482294
h:h= *_i32(a,uint32(d))
i= *_i32(a,uint32(h)+16)
j= *_i32(a,uint32(i)+4)
return j+20
a:c= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(c)+16))
d=c+8
e=g
goto b
}
func Fn11573(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,i,f,J,g,n,j,K,o,p,h,w,q,x,y,z int32
var r,L,A,B,C,N,e,O,P,Q,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,c,s,ar,D,as,d int32
var E,t,F,u,k,at,au,av,l int64
var b,G,v,H float64
I=m.G0
i=I-16
m.G0=i
f= -1
J=int32(*_u8(a,uint32(l1)+8))
switch J-1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
default:case 8:goto n
}
am= *(*int32)(unsafe.Add(a,_consts[84]))
an= *_i32(a,uint32(am)+184)
Fn13877(m,an,l1,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=f
c:m.G0=i+16
return d
b:if c==0{d=f
goto c
}
s=0
ar=int32(*_u8(a,uint32(c)+9))
if ar==s{d=s
goto c
}
D= *_i32(a,uint32(c))
as= *_i32(a,uint32(D))
*_i32(a,uint32(D))=as+1
d=s
goto c
e:ap=Fn13286(m,l0,g,l2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=ap
goto b
h:Fn13870(m,8192,9081252,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[47]))
if ai!=0{d=f
goto c
}
aj= *(*int32)(unsafe.Add(a,_consts[3]))
ak=Fn13286(m,l0,aj,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=ak
goto b
l:b= *_f64(a,uint32(l1))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto o
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto p
}
l=base.I64_trunc_sat_f64_s(b)
g:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto f
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto f
}
if base.F64_eq(b,base.F64_convert_i64_s(l))!=0{goto f
}
Fn13652(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f:ae= *(*int32)(unsafe.Add(a,_consts[47]))
if ae!=0{d=f
goto c
}
af=Fn13303(m,l0,l,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=af
goto b
k:av= *_i64(a,uint32(l1))
Z=Fn13303(m,l0,av,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
goto b
j:X=Fn13303(m,l0,1,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=X
goto b
i:V=Fn13303(m,l0,0,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c=V
goto b
n:Fn12080(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[47]))
if R!=0{d=f
goto c
}
S= *_i32(a,uint32(l1))
au= *_i64(a,uint32(S)+8)
T=Fn13303(m,l0,au,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=T
goto b
m:g= *_i32(a,uint32(l1))
n=int32(*_i8(a,uint32(g)+20))
if 57<n{goto e
}
j= *_i32(a,uint32(g)+16)
if n<=47{goto q
}
r:o=g+20
p=i+8
h=0
w=int32(*_u8(a,uint32(o)))
q=base.B2i32(w==45)
x=o+q
E=int64(*_i8(a,uint32(x)))
if base.B2i32(1<uint32(j))&base.B2i32(E==48)!=0{e=h
goto d
}
if 19<j-q{e=h
goto d
}
t=E-48
*_i64(a,uint32(p))=t
if w==45{goto s
}
y=1
t:if j!=y{goto u
}
k=t
v:N=int32(*_u8(a,uint32(o)))
if N==45{goto w
}
if k<0{e=h
goto d
}
x:e=1
d:if e==0{goto e
}
at= *_i64(a,uint32(i)+8)
O=Fn13303(m,l0,at,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=O
goto b
q:if n!=45{goto e
}
K=int32(*_u8(a,uint32(g)+21))
if uint32((K-58)&255)<246{goto e
}
goto r
s:y=2
goto t
u:z=q^ -1+j
F=t
r=x+1
y:L=int32(*_u8(a,uint32(r)))
A=L-48
if 9<uint32(A&255){e=h
goto d
}
u=F*10+base.I64_extend_i32_u(A)&255
*_i64(a,uint32(p))=u
B=1
C=z-B
if C!=0{z=C
F=u
r=r+B
goto y
}
k=u
goto v
w:if k-1<0{e=h
goto d
}
*_i64(a,uint32(p))=0-k
goto x
a:return 0
o:Fn13653(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
l=0
goto g
p:Fn13653(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
G=float64(1.8446744073709552e+19)
v=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),G)),b)
if base.F64_lt(v,float64(0))!=0{goto z
}
H=v
A:l=base.I64_trunc_sat_f64_u(H)
goto g
z:H=base.F64_add(v,G)
goto A
}
func Fn12434(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,c,g,r,s,t,h,i,u,v,w,x,y,b,j,z int32
var k,l,A,B,C,D,E,F,G,H,I,J,K,L,N,d int32
var O,P,Q,R,n,S,o,T,U,e int32
var f,V,p float64
var W,X int64
_,_=s,Q
q= *_i32(a,uint32(l1)+4)
c=l0+q
g= *_i32(a,uint32(c)+8)
if g==3{goto g
}
if uint32(g)<=3{goto h
}
*_i32(a,uint32(l0))=l1
b=c
i:j=int32(*_u8(a,uint32(b)+8))
if j!=10{goto j
}
H= *_i32(a,uint32(b))
b=H+8
goto i
c:return e
e:T=Fn12112(m,l0,o)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
e=T
goto c
g:r= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+r)+8)=3
s=27830836
t= *(*int32)(unsafe.Add(a,_consts[85]))
h=t-1
*(*int32)(unsafe.Add(a,_consts[85]))=h
i= *_i32(a,uint32(l1)+8)
if h==0{goto k
}
l:u=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if u==1{o=i
goto e
}
e=i
goto c
k: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
h:v= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+v)+8)=2
w= *_i32(a,uint32(c)+8)
if w!=0{return l1+28
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
x=m.ExcPending
if x==0{y= *_i32(a,uint32(l0))
return y+28
}
d:return 0
f:O= *(*int32)(unsafe.Add(a,_consts[47]))
if O!=0{goto m
}
Q=27830836
R= *(*int32)(unsafe.Add(a,_consts[85]))
n=R-1
*(*int32)(unsafe.Add(a,_consts[85]))=n
if n==0{goto n
}
o:S=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if S!=1{e=d
goto c
}
o=d
goto e
a:L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+L)+8)=3
N= *_i32(a,uint32(l1)+8)
d=N
goto f
b:K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=2
d=l1+28
goto f
p:X= *_i64(a,uint32(b))
if X!=0{goto a
}
goto b
q:I= *_i32(a,uint32(b))
J= *_i32(a,uint32(I)+24)
if J==0{goto b
}
goto a
j:switch j-3{case 0:goto a
case 1:goto p
case 2:goto r
case 3:goto s
case 4:case 5:goto t
case 6:goto u
default:goto b
}
goto q
u:G= *_i32(a,uint32(b))
W= *_i64(a,uint32(G)+8)
if W!=0{goto a
}
goto b
t:B= *_i32(a,uint32(b))
C= *_i32(a,uint32(B)+20)
D= *_i32(a,uint32(C)+72)
if D==3658{goto a
}
E=Fn13669(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if E!=0{goto a
}
goto b
s:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+16)
if 1<uint32(l){goto a
}
if l==0{goto b
}
A=int32(*_u8(a,uint32(k)+20))
if A!=48{goto a
}
goto b
r:f= *_f64(a,uint32(b))
if base.F64_ne(f,f)!=0{goto v
}
p=f
w:if base.F64_ne(p,float64(0))!=0{goto a
}
goto b
v:Fn13644(m,18)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
V= *_f64(a,uint32(b))
p=V
goto w
m:P= *_i32(a,uint32(l0))
return P
n: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto o
}
func Fn12503(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,g,c,v,i,w,e,j,x,y,z,k,A,l,B,C int32
var D,E,F,G,H,I,J,K,L,n,N,o,O,P,p,Q int32
var R,S,T,U,V,W,X,Y,Z,q int32
var aa,f,r,ab,d int64
var b,s,h,t float64
_,_=T,X
u=m.G0
g=u-16
m.G0=g
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
v=int32(*_u8(a,uint32(c)+9))
if v!=0{goto g
}
h:e= *_i32(a,uint32(l1)+8)
j=int32(*_u8(a,uint32(e)+8))
if j==6{p=e
goto d
}
switch j-1{case 0:goto i
case 1:d=0
goto b
case 2:goto j
case 3:goto k
case 4:goto l
default:case 8:goto m
}
Fn12533(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(c)+9))
if L==0{goto c
}
n= *_i32(a,uint32(c))
N= *_i32(a,uint32(n))
o=N-1
*_i32(a,uint32(n))=o
if o!=0{goto c
}
O= *_i32(a,uint32(c))
Fn13802(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:Z= *_i32(a,uint32(l0))
q=Z+28
n:m.G0=g+16
return q
g:i= *_i32(a,uint32(c))
w= *_i32(a,uint32(i))
*_i32(a,uint32(i))=w+1
goto h
b:V= *_i32(a,uint32(l1)+12)
W= *_i32(a,uint32(l0+V))
X=Fn13303(m,W,d,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
d:Q= *_i32(a,uint32(l1)+12)
R= *_i32(a,uint32(l0+Q))
S= *_i32(a,uint32(p))
T=Fn13286(m,R,S,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
m:H= *_i32(a,uint32(e))
r= *_i64(a,uint32(H)+8)
*_i64(a,uint32(g)+8)=r
*_i64(a,uint32(g))=r
Fn13870(m,2,9531794,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(e))
ab= *_i64(a,uint32(J)+8)
d=ab
goto b
l:b= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto o
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto p
}
f=base.I64_trunc_sat_f64_s(b)
e:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{d=f
goto b
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{d=f
goto b
}
if base.F64_eq(b,base.F64_convert_i64_s(f))!=0{d=f
goto b
}
Fn13652(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=f
goto b
i:Fn13870(m,8192,9081252,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(a,_consts[47]))
if y==0{p=28094516
goto d
}
z=int32(*_u8(a,uint32(c)+9))
if z==0{goto f
}
k= *_i32(a,uint32(c))
A= *_i32(a,uint32(k))
l=A-1
*_i32(a,uint32(k))=l
if l!=0{goto f
}
B= *_i32(a,uint32(c))
Fn13802(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f:D= *_i32(a,uint32(l0))
q=D
goto n
j:d=1
goto b
k:aa= *_i64(a,uint32(e))
d=aa
goto b
a:return 0
o:Fn13653(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f=0
goto e
p:Fn13653(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
s=float64(1.8446744073709552e+19)
h=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),s)),b)
if base.F64_lt(h,float64(0))!=0{goto q
}
t=h
r:f=base.I64_trunc_sat_f64_u(t)
goto e
q:t=base.F64_add(h,s)
goto r
}
func Fn12589(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,l,C,f,D,E,g,F,G,c,n,o,H,I int32
var J,b,K,L,N,p,O,P,q,r,s,Q,h,t,R,e int32
var S,u,T,U,d,v,V,W,i,j,X,w,Y,Z,k,aa int32
var x,ab,y,ac,ad,ae,af int32
var ag,ah int64
z=m.G0
A=m.G4
if z-A<65536{goto g
}
B=m.G0
m.G0=B-32
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(l1)+8)
f=l0+C
D=int32(*_u8(a,uint32(f)+8))
if D==6{goto h
}
g=Fn13649(m,f)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if g!=0{c=g
n=g
goto d
}
G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=0
a:Z= *_i32(a,uint32(l1)+8)
k=l0+Z
aa=int32(*_u8(a,uint32(k)+9))
if aa==0{goto e
}
x= *_i32(a,uint32(k))
ab= *_i32(a,uint32(x))
y=ab-1
*_i32(a,uint32(x))=y
if y!=0{goto e
}
ac= *_i32(a,uint32(k))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
e:ae= *_i32(a,uint32(l0))
af=m.G0
m.G0=af+32
return ae+28
g:base.Wasm_trap_unreachable()
for{}
d:o=0
H= *_i32(a,uint32(l1)+12)
I= *_i32(a,uint32(l)+20)
J= *_i32(a,uint32(I)+20)
b=m.T0[J].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,n,o,o,l0+H)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if c==0{goto c
}
L=int32(*_u8(a,uint32(c)+4))
if L&64!=0{goto c
}
N= *_i32(a,uint32(c))
p=N-1
*_i32(a,uint32(c))=p
if p!=0{goto c
}
Fn11415(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
c:P= *_i32(a,uint32(l1)+12)
if l0+P!=b{goto i
}
U=int32(*_u8(a,uint32(b)+8))
if U!=10{goto a
}
d= *_i32(a,uint32(b))
v= *_i32(a,uint32(d))
if v==1{goto j
}
*_i32(a,uint32(d))=v-1
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+8)
X= *_i32(a,uint32(i)+12)
w= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=w
*_i32(a,uint32(b)+4)=X
*_i32(a,uint32(b))=j
if w&65280==0{goto a
}
Y= *_i32(a,uint32(j))
*_i32(a,uint32(j))=Y+1
goto a
h:E= *_i32(a,uint32(f))
c=0
n=E
goto d
b:return 0
i:q= *_i32(a,uint32(b)+8)
if q&65280==0{e=b
goto f
}
if q&255==10{goto k
}
h=b
l:t= *_i32(a,uint32(h))
R= *_i32(a,uint32(t))
*_i32(a,uint32(t))=R+1
e=h
f:ag= *_i64(a,uint32(e))
S= *_i32(a,uint32(l1)+12)
u=l0+S
T= *_i32(a,uint32(e)+8)
*_i32(a,uint32(u)+8)=T
*_i64(a,uint32(u))=ag
goto a
k:r= *_i32(a,uint32(b))
s=r+8
Q=int32(*_u8(a,uint32(r)+17))
if Q==0{e=s
goto f
}
h=s
goto l
j:ah= *_i64(a,uint32(d)+8)
V= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=V
*_i64(a,uint32(b))=ah
Fn11458(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
goto a
}
func Fn12614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,c,z,g,o,p,A,B,f,C,D,b,q,r int32
var E,s,h,F,G,t,H,d,j,I,J,k,K,L,N,e int32
var O,P,i,Q,R,S,T,U,l,u,n,V,W,X,Y,v int32
var Z,aa,ab int32
var ac int64
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
c=y-16
m.G0=c
*_i32(a,uint32(l0))=l1
z= *_i32(a,uint32(l1)+4)
g=l0+z
o= *_i32(a,uint32(l1)+8)
p=l0+o
A=int32(*_u8(a,uint32(p)+8))
if A==0{goto g
}
f=p
h:C= *_i32(a,uint32(l1)+16)
D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+D
q=int32(*_u8(a,uint32(g)+8))
if q!=8{goto i
}
s=g
j:h= *_i32(a,uint32(s))
F=int32(*_u8(a,uint32(f)+8))
if F==6{goto k
}
t=Fn13655(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
d=t
j=t
l:I= *_i32(a,uint32(h)+20)
J= *_i32(a,uint32(I)+36)
k=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,j,1,c)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if k==0{goto m
}
U=int32(*_u8(a,uint32(k)+8))
if U!=15{l=k
goto d
}
*_i32(a,uint32(b)+8)=15
a:if d==0{goto c
}
X=int32(*_u8(a,uint32(d)+4))
if X&64!=0{goto c
}
Y= *_i32(a,uint32(d))
v=Y-1
*_i32(a,uint32(d))=v
if v!=0{goto c
}
Fn11415(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
c:ab= *_i32(a,uint32(l0))
m.G0=c+16
return ab+28
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,o,l0)
a=m.M
B=m.ExcPending
if B==0{f=28089048
goto h
}
b:return 0
e:Fn12307(m,g,f,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
*_i32(a,uint32(b)+8)=15
goto c
d: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=l
u=C&3
if u==0{goto a
}
n= *_i32(a,uint32(c)+8)
if n==0{goto a
}
V= *_i32(a,uint32(n)+28)
if V&33554431==0{goto a
}
Fn12089(m,b,l,n,u)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
i:if q!=10{goto e
}
r= *_i32(a,uint32(g))
E=int32(*_u8(a,uint32(r)+16))
if E!=8{goto e
}
s=r+8
goto j
k:G= *_i32(a,uint32(f))
d=0
j=G
goto l
m:L= *_i32(a,uint32(h)+20)
N= *_i32(a,uint32(L)+20)
e=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,h,j,1,c,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if b==e{goto n
}
T= *(*int32)(unsafe.Add(a,_consts[47]))
if T==0{l=e
goto d
}
*_i32(a,uint32(b)+8)=15
goto a
n:P=int32(*_u8(a,uint32(e)+8))
if P!=10{goto a
}
i= *_i32(a,uint32(e))
Q= *_i32(a,uint32(i))
if Q!=1{goto a
}
ac= *_i64(a,uint32(i)+8)
R= *_i32(a,uint32(i)+16)
*_i32(a,uint32(e)+8)=R
*_i64(a,uint32(e))=ac
Fn11458(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
goto a
}
func Fn12634(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,c,y,z,A,b,f,g,n,o,B,p,h,C int32
var D,E,F,q,G,d,j,H,I,k,J,K,L,e,N,O int32
var i,P,Q,R,S,T,r,U,V,s,W,X,l,Y,t,Z int32
var u,aa,ab,ac int32
var ad int64
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
c=x-16
m.G0=c
*_i32(a,uint32(l0))=l1
y= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+A
f=l0+z
g=l0+y
n=int32(*_u8(a,uint32(g)+8))
if n!=8{goto h
}
p=g
i:h= *_i32(a,uint32(p))
C=int32(*_u8(a,uint32(f)+8))
if C!=6{goto j
}
D= *_i32(a,uint32(f))
d=0
j=D
k:H= *_i32(a,uint32(h)+20)
I= *_i32(a,uint32(H)+36)
k=m.T0[I].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,j,2,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if k==0{goto l
}
T=int32(*_u8(a,uint32(k)+8))
if T!=15{r=k
goto e
}
*_i32(a,uint32(b)+8)=15
b:if d==0{goto c
}
U=int32(*_u8(a,uint32(d)+4))
if U&64!=0{goto c
}
V= *_i32(a,uint32(d))
s=V-1
*_i32(a,uint32(d))=s
if s!=0{goto c
}
Fn11415(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
c:X= *_i32(a,uint32(l1)+8)
l=l0+X
Y=int32(*_u8(a,uint32(l)+9))
if Y==0{goto f
}
t= *_i32(a,uint32(l))
Z= *_i32(a,uint32(t))
u=Z-1
*_i32(a,uint32(t))=u
if u!=0{goto f
}
aa= *_i32(a,uint32(l))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:ac= *_i32(a,uint32(l0))
m.G0=c+16
return ac+28
g:base.Wasm_trap_unreachable()
for{}
j:q=Fn13655(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d=q
j=q
goto k
d:Fn12307(m,g,f,l1,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+8)=15
goto c
m:Fn12084(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
h:switch n{case 0:goto m
default:goto d
case 10:}
o= *_i32(a,uint32(g))
B=int32(*_u8(a,uint32(o)+16))
if B!=8{goto d
}
p=o+8
goto i
a:return 0
e: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=r
goto b
l:K= *_i32(a,uint32(h)+20)
L= *_i32(a,uint32(K)+20)
e=m.T0[L].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,h,j,2,c,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if b==e{goto n
}
S= *(*int32)(unsafe.Add(a,_consts[47]))
if S==0{r=e
goto e
}
*_i32(a,uint32(b)+8)=15
goto b
n:O=int32(*_u8(a,uint32(e)+8))
if O!=10{goto b
}
i= *_i32(a,uint32(e))
P= *_i32(a,uint32(i))
if P!=1{goto b
}
ad= *_i64(a,uint32(i)+8)
Q= *_i32(a,uint32(i)+16)
*_i32(a,uint32(e)+8)=Q
*_i64(a,uint32(e))=ad
Fn11458(m,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
goto b
}
func Fn12656(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,l,B,f,C,D,g,E,F,c,n,G,H,I int32
var b,J,K,L,o,N,O,p,q,r,P,h,s,Q,e,R int32
var t,S,T,d,u,U,V,i,j,W,v,X,Y,k,Z,w int32
var aa,x,ab,ac,ad,ae int32
var af,ag int64
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
m.G0=A-32
*_i32(a,uint32(l0))=l1
l= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l1)+8)
f=l0+B
C=int32(*_u8(a,uint32(f)+8))
if C==6{goto h
}
g=Fn13649(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if g!=0{c=g
n=g
goto d
}
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+F)+8)=0
a:Y= *_i32(a,uint32(l1)+8)
k=l0+Y
Z=int32(*_u8(a,uint32(k)+9))
if Z==0{goto e
}
w= *_i32(a,uint32(k))
aa= *_i32(a,uint32(w))
x=aa-1
*_i32(a,uint32(w))=x
if x!=0{goto e
}
ab= *_i32(a,uint32(k))
Fn13802(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
e:ad= *_i32(a,uint32(l0))
ae=m.G0
m.G0=ae+32
return ad+28
g:base.Wasm_trap_unreachable()
for{}
d:G= *_i32(a,uint32(l1)+12)
H= *_i32(a,uint32(l)+20)
I= *_i32(a,uint32(H)+20)
b=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l,n,3,0,l0+G)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if c==0{goto c
}
K=int32(*_u8(a,uint32(c)+4))
if K&64!=0{goto c
}
L= *_i32(a,uint32(c))
o=L-1
*_i32(a,uint32(c))=o
if o!=0{goto c
}
Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
c:O= *_i32(a,uint32(l1)+12)
if l0+O!=b{goto i
}
T=int32(*_u8(a,uint32(b)+8))
if T!=10{goto a
}
d= *_i32(a,uint32(b))
u= *_i32(a,uint32(d))
if u==1{goto j
}
*_i32(a,uint32(d))=u-1
i= *_i32(a,uint32(b))
j= *_i32(a,uint32(i)+8)
W= *_i32(a,uint32(i)+12)
v= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+4)=W
*_i32(a,uint32(b))=j
if v&65280==0{goto a
}
X= *_i32(a,uint32(j))
*_i32(a,uint32(j))=X+1
goto a
h:D= *_i32(a,uint32(f))
c=0
n=D
goto d
b:return 0
i:p= *_i32(a,uint32(b)+8)
if p&65280==0{e=b
goto f
}
if p&255==10{goto k
}
h=b
l:s= *_i32(a,uint32(h))
Q= *_i32(a,uint32(s))
*_i32(a,uint32(s))=Q+1
e=h
f:af= *_i64(a,uint32(e))
R= *_i32(a,uint32(l1)+12)
t=l0+R
S= *_i32(a,uint32(e)+8)
*_i32(a,uint32(t)+8)=S
*_i64(a,uint32(t))=af
goto a
k:q= *_i32(a,uint32(b))
r=q+8
P=int32(*_u8(a,uint32(q)+17))
if P==0{e=r
goto f
}
h=r
goto l
j:ag= *_i64(a,uint32(d)+8)
U= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=U
*_i64(a,uint32(b))=ag
Fn11458(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto a
goto a
}
func Fn12856(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,b,D,d,E,g,o,p,F,e,q,r,s,G int32
var t,h,H,I,i,J,K,L,c,j,N,O,f,P,Q,R int32
var k,S,T,u,U,V,W,X,v,Y,Z,l,aa,w,ab,x int32
var ac,ad,ae,n,af,y,ag,z,ah,ai,aj int32
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
b=C-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
D= *_i32(a,uint32(l1)+8)
d=l0+D
E= *_i32(a,uint32(l1)+4)
g=l0+E
o=int32(*_u8(a,uint32(g)+8))
if o==12{goto i
}
e=g
q=o
j:r=q&255
if r!=8{goto k
}
t=e
l:h= *_i32(a,uint32(t))
H=int32(*_u8(a,uint32(d)+8))
if H==6{goto m
}
i=Fn13649(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if i!=0{c=i
j=i
goto d
}
K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=0
b:Z= *_i32(a,uint32(l1)+8)
l=l0+Z
aa=int32(*_u8(a,uint32(l)+9))
if aa==0{goto e
}
w= *_i32(a,uint32(l))
ab= *_i32(a,uint32(w))
x=ab-1
*_i32(a,uint32(w))=x
if x!=0{goto e
}
ac= *_i32(a,uint32(l))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:ae= *_i32(a,uint32(l1)+4)
n=l0+ae
af=int32(*_u8(a,uint32(n)+9))
if af==0{goto f
}
y= *_i32(a,uint32(n))
ag= *_i32(a,uint32(y))
z=ag-1
*_i32(a,uint32(y))=z
if z!=0{goto f
}
ah= *_i32(a,uint32(n))
Fn13802(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f:aj= *_i32(a,uint32(l0))
m.G0=b+16
return aj+28
h:base.Wasm_trap_unreachable()
for{}
d:N= *_i32(a,uint32(h)+20)
O= *_i32(a,uint32(N)+36)
f=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,j,2,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if f!=0{goto n
}
Fn12855(m,h,j,b,l1,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:if c==0{goto b
}
W=int32(*_u8(a,uint32(c)+4))
if W&64!=0{goto b
}
X= *_i32(a,uint32(c))
v=X-1
*_i32(a,uint32(c))=v
if v!=0{goto b
}
Fn11415(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
g:Fn12307(m,e,d,l1,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
i:p= *_i32(a,uint32(g))
F=int32(*_u8(a,uint32(p)+8))
e=p
q=F
goto j
k:if r!=10{goto g
}
s= *_i32(a,uint32(e))
G=int32(*_u8(a,uint32(s)+16))
if G!=8{goto g
}
t=s+8
goto l
m:I= *_i32(a,uint32(d))
c=0
j=I
goto d
a:return 0
n:Q=int32(*_u8(a,uint32(f)+8))
if Q==15{goto o
}
k= *_i32(a,uint32(b)+8)
if k==0{goto p
}
T= *_i32(a,uint32(k)+28)
if T&33554431!=0{goto q
}
u=0
r:Fn12421(m,f,u,l1,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
o:R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R)+8)=1
goto c
p:Fn12421(m,f,0,l1,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto c
q:u=k
goto r
}
func Fn12902(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,w,x,n,e,y,d,b,o,z,p,q,f,A int32
var B,C,D,E,F,G,H,I,J,c,K,L,N,g,O,P int32
var h,r,Q,R,S,s,t,T,U,V,u int32
var i,W,v float64
var X,Y int64
_=R
*_i32(a,uint32(l0))=l1
j= *_i32(a,uint32(l1)+4)
k=l0+j
l=int32(*_u8(a,uint32(k)+8))
if l==0{goto d
}
n=l
e=k
e:if n&255==10{goto f
}
d=e
g:b=d
h:o=int32(*_u8(a,uint32(b)+8))
if o!=10{goto i
}
J= *_i32(a,uint32(b))
b=J+8
goto h
d:Fn12090(m,j,l0)
a=m.M
w=m.ExcPending
if w==0{x=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
n=x
e=28089048
goto e
}
c:return 0
f:y= *_i32(a,uint32(e))
d=y+8
goto g
a:K= *(*int32)(unsafe.Add(a,_consts[47]))
if K!=0{goto j
}
if c!=0{goto k
}
u=l1+28
l:return u
m:Y= *_i64(a,uint32(b))
c=base.B2i32(Y!=0)
goto a
i:switch o-3{case 0:goto b
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
default:}
s:c=0
goto a
r:I= *_i32(a,uint32(b))
X= *_i64(a,uint32(I)+8)
c=base.B2i32(X!=0)
goto a
q:D= *_i32(a,uint32(b))
E= *_i32(a,uint32(D)+20)
F= *_i32(a,uint32(E)+72)
if F==3658{goto t
}
G=Fn13669(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
c=G
goto a
p:B= *_i32(a,uint32(b))
C= *_i32(a,uint32(B)+24)
c=base.B2i32(C!=0)
goto a
b:c=1
goto a
o:p= *_i32(a,uint32(b))
q= *_i32(a,uint32(p)+16)
if 1<uint32(q){goto b
}
f=0
if q==f{c=f
goto a
}
A=int32(*_u8(a,uint32(p)+20))
if A==48{c=f
goto a
}
goto b
n:i= *_f64(a,uint32(b))
if base.F64_ne(i,i)!=0{goto u
}
v=i
v:if base.F64_ne(v,float64(0))!=0{goto b
}
goto s
u:Fn13644(m,18)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
W= *_f64(a,uint32(b))
v=W
goto v
t:c=1
goto a
j:L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+L)+8)=0
N= *_i32(a,uint32(l0))
return N
k:g= *_i32(a,uint32(d))
O= *_i32(a,uint32(d)+4)
P= *_i32(a,uint32(l1)+12)
h=l0+P
r= *_i32(a,uint32(d)+8)
*_i32(a,uint32(h)+8)=r
*_i32(a,uint32(h)+4)=O
*_i32(a,uint32(h))=g
if r&65280!=0{goto w
}
x:R=27830836
S= *(*int32)(unsafe.Add(a,_consts[85]))
s=S-1
*(*int32)(unsafe.Add(a,_consts[85]))=s
t= *_i32(a,uint32(l1)+8)
if s==0{goto y
}
z:T=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if T!=1{u=t
goto l
}
U=Fn12112(m,l0,t)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
return U
w:Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
goto x
y: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto z
}
func Fn13393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ae,f,af,ag,k,l,g,r,x,y,z,ah,A,B,C,D int32
var E,s,F,G,H,I,ai,J,t,n,K,aj,b,h,ak,al int32
var o,p,i,u,L,N,O,am,P,Q,R,S,T,v,U,V int32
var W,X,an,Y,w,q,Z,ao,d,c,ap,j,aq,aa,ar,as int32
var at,au,av,ab,e,ac,aw,ad int32
var ax,ay float64
ae=m.G0
f=ae-48
m.G0=f
af=int32(*_u8(a,uint32(l2)+8))
switch af-5{case 0:goto i
case 1:goto j
default:}
ag= *_i32(a,uint32(l2))
b=ag
d:h=0
if l3==h{d=h
goto b
}
ak=int32(*_u8(a,uint32(l3)+8))
switch ak-5{case 0:goto k
case 1:goto l
default:}
al= *_i32(a,uint32(l3))
d=al
b:switch l0-33{case 0:goto m
case 1,2,3,4:c=h
goto a
case 5:goto n
default:}
switch l0-124{case 0:goto o
case 1:c=h
goto a
case 2:goto p
default:}
if l0!=94{c=h
goto a
}
c=d^b
a:ap= *(*int32)(unsafe.Add(a,_consts[88]))
if ap!=2{goto q
}
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c)
ad=4
r: *_i32(a,uint32(l1)+8)=ad
m.G0=f+48
return
j:k= *_i32(a,uint32(l2))
l=k+20
e:g=l+1
r=int32(*_i8(a,uint32(l)))
x=r&255
if x==32{l=g
goto e
}
if 4294967290<uint32(r-14){l=g
goto e
}
y=1
switch x-43{case 0:z=y
goto f
default:case 2:goto s
}
A=g-1
B=r
C=y
t:D=0
E=B-48
if uint32(E)<=9{goto u
}
t=D
v:if C!=0{goto w
}
n=t
x:K= *_i32(a,uint32(k)+4)
if K&64!=0{b=n
goto d
}
if K&128!=0{goto y
}
Fn11415(m,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto c
}
b=n
goto d
i:ax= *_f64(a,uint32(l2))
b=base.I32_trunc_sat_f64_s(ax)
goto d
f:ah=int32(*_i8(a,uint32(g)))
A=g
B=ah
C=z
goto t
s:z=0
goto f
u:s=A+1
F=E
G=D
z:H=10
I=G*H-F
ai=int32(*_i8(a,uint32(s)))
J=ai-48
if uint32(J)<uint32(H){s=s+1
F=J
G=I
goto z
}
t=I
goto v
w:n=0-t
goto x
y:Fn38023(m,k)
a=m.M
b=n
goto d
c:return
l:o= *_i32(a,uint32(l3))
p=o+20
g:i=p+1
u=int32(*_i8(a,uint32(p)))
L=u&255
if L==32{p=i
goto g
}
if 4294967290<uint32(u-14){p=i
goto g
}
N=1
switch L-43{case 0:O=N
goto h
default:case 2:goto A
}
P=i-1
Q=u
R=N
B:S=0
T=Q-48
if uint32(T)<=9{goto C
}
w=S
D:if R!=0{goto E
}
q=w
F:Z= *_i32(a,uint32(o)+4)
if Z&64!=0{d=q
goto b
}
if Z&128!=0{goto G
}
Fn11415(m,o)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
d=q
goto b
k:ay= *_f64(a,uint32(l3))
d=base.I32_trunc_sat_f64_s(ay)
goto b
h:am=int32(*_i8(a,uint32(i)))
P=i
Q=am
R=O
goto B
A:O=0
goto h
C:v=P+1
U=T
V=S
H:W=10
X=V*W-U
an=int32(*_i8(a,uint32(v)))
Y=an-48
if uint32(Y)<uint32(W){v=v+1
U=Y
V=X
goto H
}
w=X
goto D
E:q=0-w
goto F
G:Fn38023(m,o)
a=m.M
d=q
goto b
m:c=base.B2i32(b==0)
goto a
p:c=b^ -1
goto a
n:c=d&b
goto a
o:c=d|b
goto a
q: *_i32(a,uint32(f))=c
j=Fn37959(m,f+16,9106399,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
aa=(j+28)& -8
ar=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if ar==1{goto I
}
au=Fn11462(m,aa)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
ab=22
e=au
J: *_i32(a,uint32(e)+16)=j
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=ab
*_i32(a,uint32(e))=1
ac=e+20
if j!=0{goto K
}
L: *_i32(a,uint32(l1))=e
aw=0
*_u8(a,uint32(ac+j))=uint8(aw)
ad=262
goto r
I:as=Fn11413(m,aa)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
ab=150
e=as
goto J
K:base.MemoryCopy(m,ac,f+16,j)
goto L
}
func Fn13607(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,X,Y,Z,b,j,s,t,k,aa,ab,u,ac,v,ad,d int32
var e,c,w,l,f,x,g,ae,af,y,z,A,B,n,o,C int32
var D,E,F,h,i,ag,ah,G,H,I,J,K,L,N,ai,p int32
var aj,O,ak,P,al,am,an,Q,R,ao,S,q,T,U,ap,V int32
var W int32
_=am
r=0
X=m.G0
Y=m.G4
if X-Y<65536{goto c
}
Z=m.G0
b=Z-16
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[90]))
s= *_i32(a,uint32(l1))
if s==0{goto d
}
K=s
e:L=2
N=j<<(uint(L)%32)
ai= *_i32(a,uint32(l1+N))
if ai!=L{goto f
}
R=K
g:m.T0[R].(func(*base.Module,int32))(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if j==1{goto a
}
S=4
q=l1+S
T=N-S
h:U= *_i32(a,uint32(q))
if U==0{goto a
}
m.T0[U].(func(*base.Module,int32))(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
V=4
W=T-V
if W!=0{q=q+V
T=W
goto h
}
a:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:t= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(t)+36)
if k&1!=0{goto i
}
u=k
j:ac=int32(*_u8(a,uint32(t)))
if ac==1{goto k
}
v=28094504
l:ad= *_i32(a,uint32(v))
d=2
e=u+ad<<(uint(d)%32)
*_i32(a,uint32(e))=d
c=e+j<<(uint(d)%32)
*_i32(a,uint32(c))=d
w= *(*int32)(unsafe.Add(a,_consts[91]))
if w!=0{goto m
}
D=c
E=r
n:F=D-4
if uint32(c)<uint32(F){goto o
}
p:if E==0{goto q
}
r:J= *_i32(a,uint32(l1))
if J==3{goto a
}
K=J
goto e
i:aa= *(*int32)(unsafe.Add(a,_consts[92]))
ab= *_i32(a,uint32(aa+k))
u=ab
goto j
k:v=28094508
goto l
m:l=w
f=c
x=r
g=e
s:ae= *_i32(a,uint32(l)+8)
m.T0[ae].(func(*base.Module,int32,int32))(m,b+8,l0)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
y= *_i32(a,uint32(b)+8)
if y!=0{goto t
}
z=x
A=g
u:B= *_i32(a,uint32(b)+12)
if B!=0{goto v
}
n=f
o=z
w:C= *_i32(a,uint32(l))
if C!=0{l=C
f=n
x=o
g=A
goto s
}
D=n
E=o
goto n
b:return
t: *_i32(a,uint32(g))=y
z=1
A=g+4
goto u
v: *_i32(a,uint32(f))=B
n=f+4
o=1
goto w
o:h=c
i=F
x:ag= *_i32(a,uint32(i))
ah= *_i32(a,uint32(h))
*_i32(a,uint32(i))=ah
*_i32(a,uint32(h))=ag
G=4
H=h+G
I=i-G
if uint32(H)<uint32(I){h=H
i=I
goto x
}
goto p
q: *_i32(a,uint32(e))=3
goto r
f:p= *_i32(a,uint32(l0)+12)
aj=int32(*_u8(a,uint32(p)))
if aj==1{goto y
}
O=p+60
z:ak= *_i32(a,uint32(O))
P=4
al= *_i32(a,uint32(p)+44)
am=28089404
an= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(l0+ak<<(uint(P)%32)+al<<(uint(P)%32)+32))=an
*(*int32)(unsafe.Add(a,_consts[93]))=l0
Q= *_i32(a,uint32(l1))
if Q==2{goto a
}
R=Q
goto g
y:O=l0+28
goto z
}
func Fn13788(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,c,k,r,s,b,t,u,v,w,x,y,z,g,A int32
var B,T,C,h,D,l,U,i,d,V,E,F,G,H,W,e int32
var X int32
var f,I,J,Y,K,Z,j,L,aa,N,ab,O,n,P,Q,ac int64
var R,S,o int64
p=l0+20
q=1
c= *_i32(a,uint32(l0)+16)
if c<=q{goto c
}
k=c
d:r=k&3
f=base.I64_extend_i32_s(l1)
I=base.I64_extend_i32_s(l2)
if 4<=c{goto e
}
z=p
P=I
f:g=z
Q=P
A=r
g:ac=int64(*_u32(a,uint32(g)))
R=ac*f+Q
*_u32(a,uint32(g))=uint32(R)
S=int64(uint64(R)>>32)
B=A-1
if B!=0{g=g+4
Q=S
A=B
goto g
}
o=S
h:if o==0{goto i
}
T= *_i32(a,uint32(l0)+8)
if c<T{goto j
}
C= *_i32(a,uint32(l0)+4)
h=C+1
if 6<C{goto a
}
D=h<<2
l= *_i32(a,uint32(D)+uint32(_consts[94]))
if l==0{goto a
}
U= *_i32(a,uint32(l))
*_i32(a,uint32(D)+uint32(_consts[94]))=U
d=l
k: *_i64(a,uint32(d)+12)=0
V= *_i32(a,uint32(l0)+16)
E=V<<2+8
if E!=0{goto l
}
m:G= *_i32(a,uint32(l0)+4)
if 8<=G{goto n
}
H=G<<2
W= *_i32(a,uint32(H)+uint32(_consts[94]))
*_i32(a,uint32(l0))=W
*_i32(a,uint32(H)+uint32(_consts[94]))=l0
e=d
b: *_u32(a,uint32(e+c<<2+20))=uint32(o)
*_i32(a,uint32(e)+16)=c+1
return e
c:k=q
goto d
e:s=k&2147483644
b=p
J=I
o:Y=int64(*_u32(a,uint32(b)))
K=Y*f+J
*_u32(a,uint32(b))=uint32(K)
t=4
u=b+t
Z=int64(*_u32(a,uint32(u)))
j=32
L=Z*f+int64(uint64(K)>>(uint(j)%64))
*_u32(a,uint32(u))=uint32(L)
v=b+8
aa=int64(*_u32(a,uint32(v)))
N=aa*f+int64(uint64(L)>>(uint(j)%64))
*_u32(a,uint32(v))=uint32(N)
w=b+12
ab=int64(*_u32(a,uint32(w)))
O=ab*f+int64(uint64(N)>>(uint(j)%64))
*_u32(a,uint32(w))=uint32(O)
n=int64(uint64(O)>>(uint(j)%64))
x=b+16
y=s-t
if y!=0{s=y
b=x
J=n
goto o
}
if r==0{o=n
goto h
}
z=x
P=n
goto f
i:return l0
p:Fn13872(m,1,8402509,0)
a=m.M
X=m.ExcPending
if X!=0{goto q
}
base.Wasm_trap_unreachable()
for{}
j:e=l0
goto b
a:i=Fn38022(m,int32(int64(int32(4)<<(uint(h)%32))+int64(int32(20))))
a=m.M
if i==0{goto p
}
*_i32(a,uint32(i)+4)=h
*_i32(a,uint32(i)+8)=int32(1)<<(uint(h)%32)
d=i
goto k
l:F=12
base.MemoryCopy(m,d+F,l0+F,E)
goto m
n:Fn38023(m,l0)
a=m.M
e=d
goto b
q:return 0
}
func Fn14113(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,n,y,z,d,f,g,A,j,B,ad,C,D,ae,af,h int32
var o,E,i,k,F,p,q,r,G,ag,s,H,I,J,t,u int32
var K,b,c,L,ah,N,ai,O,aj,P,ak,Q,al,R,am,S int32
var an,T,ao,v,U,V,W,w,x,X,Y,Z,aa,e,ab,ac int32
l= -1
if l1==l2{e=l
goto a
}
if l4<=0{e=l
goto a
}
n=l1-l0
if n<=0{e=l
goto a
}
y=254
if y<=l4{goto c
}
z=l4
d:d=l2
f=l3
g= -1
A=0
e:j=int32(*_u8(a,uint32(d)))
if 64<=uint32(j){goto f
}
if j==0{goto g
}
if f!=l3{goto h
}
h=l3
o=j
i:E= -1
i=o&255
k=d+1
if l1-k<=i{e=E
goto a
}
if l3+z-h<=i{e=E
goto a
}
F=o&255
if F==0{w=k
x=h
goto b
}
p=i&7
if p!=0{goto j
}
t=k
u=h
K=i
k:if uint32(F)<8{w=t
x=u
goto b
}
b=t
c=u
L=K
l:ah=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c))=uint8(ah)
N=1
ai=int32(*_u8(a,uint32(b+N)))
*_u8(a,uint32(c+N))=uint8(ai)
O=2
aj=int32(*_u8(a,uint32(b+O)))
*_u8(a,uint32(c+O))=uint8(aj)
P=3
ak=int32(*_u8(a,uint32(b+P)))
*_u8(a,uint32(c+P))=uint8(ak)
Q=4
al=int32(*_u8(a,uint32(b+Q)))
*_u8(a,uint32(c+Q))=uint8(al)
R=5
am=int32(*_u8(a,uint32(b+R)))
*_u8(a,uint32(c+R))=uint8(am)
S=6
an=int32(*_u8(a,uint32(b+S)))
*_u8(a,uint32(c+S))=uint8(an)
T=7
ao=int32(*_u8(a,uint32(b+T)))
*_u8(a,uint32(c+T))=uint8(ao)
v=8
U=c+v
V=b+v
W=L-v
if W!=0{b=V
c=U
L=W
goto l
}
w=V
x=U
b:X=w
Y=x
Z=g
m:aa=A+2
if aa<n{d=X
f=Y
g=Z
A=aa
goto e
}
e= -1
a:return e
g:ab=0
*_u8(a,uint32(f))=uint8(ab)
if g<ab{goto n
}
ac=g
o:return ac
c:z=y
goto d
f:B= -1
if d+1==l1{e=B
goto a
}
ad=int32(*_u8(a,uint32(d)+1))
C=ad|j&63<<8
if n<=C{e=B
goto a
}
if g<0{goto p
}
D=g
q:X=l0+C
Y=f
Z=D
goto m
p:D=d-l2+2
goto q
h:ae=46
*_u8(a,uint32(f))=uint8(ae)
af=int32(*_u8(a,uint32(d)))
h=f+1
o=af
goto i
j:q=k
r=h
G=p
r:ag=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(r))=uint8(ag)
s=1
H=r+s
I=q+s
J=G-s
if J!=0{q=I
r=H
G=J
goto r
}
t=I
u=H
K=i-p
goto k
n:ac=d-l2+1
goto o
}
func Fn14196(m*base.Module,l0 int32)int32{var H,d,b,k,l,I,n,o,J,i,p,K,q,r,L,j int32
var M,s,N,t,u,O,c int32
var e,a,v,P,w,S,f,x,y,z,Q,A,T,g,B,C int64
var D,R,E,U,h,F,G int64
if uint32(l0)<2{goto b
}
H=1
if base.B2i32(l0&H==0)&base.B2i32(l0!=2)!=0{goto b
}
if l0==2{c=H
goto a
}
d=l0-1
e=base.I64_extend_i32_u(d)
a=base.I64_extend_i32_u(l0)
b=base.I32_ctz(d)
k=int32(uint32(d)>>(uint(b)%32))
v=1
l=k
P=2
e:w=base.I64_rem_u_s(P,a)
if l&1!=0{goto f
}
f=v
g:I=int32(uint32(l)>>1)
if I!=0{v=f
l=I
P=w*w
goto e
}
n=base.B2i32(d==base.I32_wrap_i64(f))|base.B2i32(f==1)
if uint32(b)<2{i=n
goto c
}
if n!=0{i=n
goto c
}
x=f
o=2
h:y=base.I64_rem_u_s(x*x,a)
J=base.B2i32(y==e)
if uint32(b)<=uint32(o){i=J
goto c
}
if y!=e{x=y
o=o+1
goto h
}
i=J
c:if i==0{goto b
}
if l0==7{goto i
}
z=1
p=k
Q=7
j:A=base.I64_rem_u_s(Q,a)
if p&1!=0{goto k
}
g=z
l:K=int32(uint32(p)>>1)
if K!=0{z=g
p=K
Q=A*A
goto j
}
q=base.B2i32(d==base.I32_wrap_i64(g))|base.B2i32(g==1)
if uint32(b)<2{j=q
goto d
}
if q!=0{j=q
goto d
}
B=g
r=2
m:C=base.I64_rem_u_s(B*B,a)
L=base.B2i32(C==e)
if uint32(b)<=uint32(r){j=L
goto d
}
if C!=e{B=C
r=r+1
goto m
}
j=L
d:M=0
if j==M{c=M
goto a
}
if l0==61{goto n
}
D=1
R=61
s=k
o:E=base.I64_rem_u_s(R,a)
if s&1!=0{goto p
}
h=D
q:N=int32(uint32(s)>>1)
if N!=0{D=h
R=E*E
s=N
goto o
}
t=base.B2i32(d==base.I32_wrap_i64(h))|base.B2i32(h==1)
if uint32(b)<2{c=t
goto a
}
if t!=0{c=t
goto a
}
u=2
F=h
r:G=base.I64_rem_u_s(F*F,a)
O=base.B2i32(G==e)
if uint32(b)<=uint32(u){c=O
goto a
}
if G!=e{u=u+1
F=G
goto r
}
c=O
a:return c
b:c=0
goto a
f:S=base.I64_rem_u_s(v*w,a)
f=S
goto g
i:return 1
k:T=base.I64_rem_u_s(z*A,a)
g=T
goto l
n:return 1
p:U=base.I64_rem_u_s(D*E,a)
h=U
goto q
}
func Fn14482(m*base.Module,l0 int32){a:=m.M
var k,z,A,e,l,B,C,b,n,D,f,o,g,E,h,F int32
var d,p,G,q,H,I,r,J,s,i,t,K,L,N,O,u int32
var v,w,x,P,Q,R,S,j,c,y,T int32
var U int64
k=0
z= *_i32(a,uint32(l0)+444)
A= *_i32(a,uint32(l0)+uint32(_consts[95]))
e= *_i32(a,uint32(l0)+uint32(_consts[96]))
if k<e{goto g
}
l=k
h:if uint32(z)<=uint32(A+l){goto i
}
b=e
j:if b<=0{goto a
}
n= *_i32(a,uint32(l0)+uint32(_consts[97]))
D= *_i32(a,uint32(l0)+212)
f= *_i32(a,uint32(l0)+uint32(_consts[98]))
if f!=0{goto k
}
o=0
l:if o!=0{goto e
}
if D==0{goto a
}
e:g= *_i32(a,uint32(l0)+uint32(_consts[99]))
if g==0{goto a
}
if base.B2i32(g<n)&base.B2i32(0<g)!=0{goto a
}
E=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if E==0{d=b
goto b
}
h= *_i32(a,uint32(l0)+404)
if h==0{d=b
goto b
}
if uint32(b)<uint32(h){d=1
goto b
}
F=base.I32_div_u_s(b,h)
d=F
b:p=d
m:G=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if G!=0{goto n
}
q=32
o:H= *_i32(a,uint32(l0)+uint32(_consts[101]))
Fn14471(m,q,H)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
r=p-1
if r!=0{p=r
goto m
}
a:J= *_i32(a,uint32(l0)+uint32(_consts[95]))
if J!=0{goto p
}
w=0
q:x= *_i32(a,uint32(l0)+uint32(_consts[99]))
if x<0{goto f
}
if w<=x{goto f
}
P= *_i32(a,uint32(l0)+uint32(_consts[101]))
Fn14471(m,92,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
f:R= *_i32(a,uint32(l0)+uint32(_consts[102]))
if R!=0{goto r
}
s:j= *_i32(a,uint32(l0)+uint32(_consts[99]))
c= *_i32(a,uint32(l0)+uint32(_consts[97]))
if c!=0{goto t
}
if 0<j{goto u
}
v:T= *_i32(a,uint32(l0)+uint32(_consts[98]))
if T<=0{goto d
}
*_i32(a,uint32(l0)+uint32(_consts[98]))=0
d: *_i32(a,uint32(l0)+uint32(_consts[102]))=0
*_i64(a,uint32(l0)+uint32(_consts[95]))=0
return
g:l=e
goto h
i:Fn14483(m,l0)
a=m.M
B=m.ExcPending
if B==0{C= *_i32(a,uint32(l0)+uint32(_consts[96]))
b=C
goto j
}
c:return
k:if f<=0{goto e
}
o=base.B2i32(n<=f)
goto l
n:q=9
goto o
p:s=0
i=s
t=s
w:K= *_i32(a,uint32(l0)+uint32(_consts[103]))
L= *_i32(a,uint32(K+i))
N= *_i32(a,uint32(l0)+uint32(_consts[101]))
Fn14471(m,L,N)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
u=t+1
v= *_i32(a,uint32(l0)+uint32(_consts[95]))
if uint32(u)<uint32(v){i=i+4
t=u
goto w
}
w=v
goto q
r:S= *_i32(a,uint32(l0)+uint32(_consts[104]))
*_i32(a,uint32(l0)+uint32(_consts[99]))=S
U= *_i64(a,uint32(l0)+uint32(_consts[105]))
*_i64(a,uint32(l0)+uint32(_consts[96]))=U
*_i32(a,uint32(l0)+uint32(_consts[104]))= -1
*_i64(a,uint32(l0)+uint32(_consts[105]))= -1
goto s
t:if c<j{goto x
}
y:y= *_i32(a,uint32(l0)+uint32(_consts[98]))
if y<=c{goto d
}
*_i32(a,uint32(l0)+uint32(_consts[98]))=y-c
goto d
x: *_i32(a,uint32(l0)+uint32(_consts[99]))=j-c
goto y
u: *_i32(a,uint32(l0)+uint32(_consts[99]))=0
goto v
}
func Fn14544(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,d,f,y,z,p,A,c,b,B,q,C,r,D,E,j int32
var F,h,G,H,e,I,g,J,K,L,N,s,k,t,l,u int32
var n,v,o,i,w,O,P,Q int32
_=D
x=m.G0
d=x-32
m.G0=d
f= *_i32(a,uint32(l0)+68)
*_i64(a,uint32(f)+96)=0
y= *_i32(a,uint32(f)+116)
z= *_i32(a,uint32(f)+112)
*_i32(a,uint32(f)+116)=z
p=Fn14735(m,l0,4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if p!=0{goto e
}
f:P= *_i32(a,uint32(l1))
Fn14607(m,l0,P,l1,602,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g:m.G0=d+32
return
a:return
e:c=l1
b=p
h:B= *_i32(a,uint32(b)+44)
switch B-5{case 0:goto i
case 1:goto j
default:}
u= *_i32(a,uint32(b)+20)
if u!=0{goto k
}
l: *_i32(a,uint32(b))=c
o= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=o
if o!=0{goto m
}
*_i32(a,uint32(c)+12)=b
n: *_i32(a,uint32(c)+16)=b
i=c
b:w=Fn14735(m,l0,4)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if w!=0{c=i
b=w
goto h
}
goto f
d: *_i32(a,uint32(c)+16)=b
i=b
goto b
i:s= *_i32(a,uint32(b)+20)
if s!=0{goto o
}
p: *_i32(a,uint32(b))=c
l= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=l
if l!=0{goto q
}
*_i32(a,uint32(c)+12)=b
goto d
j: *_i64(a,uint32(d)+8)=0
q= *_i32(a,uint32(b)+28)
if q!=0{goto r
}
r=0
s: *_i32(a,uint32(d)+24)=l1
*_i32(a,uint32(d)+20)=b
*_i32(a,uint32(d)+16)=r
D=Fn14586(m,0,c,10137,d+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j= *_i32(a,uint32(d)+8)
if j!=0{goto t
}
Fn14607(m,l0,c,b,565,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn14716(m,l0,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=c
goto b
r:C= *_i32(a,uint32(q))
r=C
goto s
t: *_i32(a,uint32(c)+56)=1
if c==j{g=c
goto c
}
F= *_i32(a,uint32(l1))
if c==F{g=c
goto c
}
h=c
u:G= *_i32(a,uint32(h))
Fn14607(m,l0,G,h,601,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e= *_i32(a,uint32(h))
*_i32(a,uint32(e)+56)=1
if e==j{g=e
goto c
}
I= *_i32(a,uint32(l1))
if e!=I{h=e
goto u
}
g=e
c:Fn14716(m,l0,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if l1==g{*_i32(a,uint32(f)+116)=y
goto g
}
K= *_i32(a,uint32(g))
i=K
goto b
o:k=s
v: *_i32(a,uint32(k)+4)=0
t= *_i32(a,uint32(k))
if t!=0{k=t
goto v
}
goto p
q: *_i32(a,uint32(l)+8)=b
goto d
k:n=u
w: *_i32(a,uint32(n)+4)=0
v= *_i32(a,uint32(n))
if v!=0{n=v
goto w
}
goto l
m: *_i32(a,uint32(o)+8)=b
goto n
}
func Fn14845(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,k,r,s,t,u,c,v,w,x,y,z,i,d,Q,R int32
var A,n,e,S,T,B,b,l,C,D,E,F,G,f,H,I int32
var J,K,L,j,g,U,V,N,o,h,W,X,O,p,P int32
q=l0+(l3-l1)
if uint32(q)<uint32(l2){goto f
}
k=l2
g:r=k-3
if uint32(l0)<uint32(r){goto h
}
i=l1
d=l0
i:if uint32(k-1)<=uint32(d){n=i
e=d
goto b
}
Q=int32(*_u16(a,uint32(i)))
R=int32(*_u16(a,uint32(d)))
if Q!=R{n=i
e=d
goto b
}
A=2
n=i+A
e=d+A
b:if uint32(e)<uint32(k){goto j
}
B=e
k:b=B-l0
c:if l3==b+l1{goto l
}
P=b
m:return P
n:b=int32(uint32(base.I32_ctz(s^t))>>3)
goto c
f:k=q
goto g
h:s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(l0))
if s!=t{goto n
}
u=4
c=0
o:v=c+(l0+u)
if uint32(r)<=uint32(v){goto p
}
w=c+4
x= *_i32(a,uint32(c+(l1+u)))
y= *_i32(a,uint32(v))
if x==y{c=w
goto o
}
b=int32(uint32(base.I32_ctz(y^x))>>3)+w
goto c
p:z=4
i=l1+c+z
d=l0+c+z
goto i
j:S=int32(*_u8(a,uint32(n)))
T=int32(*_u8(a,uint32(e)))
B=e+base.B2i32(S==T)
goto k
l:l=l0+b
C=l2-3
if uint32(C)<=uint32(l){goto q
}
D= *_i32(a,uint32(l4))
E= *_i32(a,uint32(l))
if D!=E{goto r
}
F=4
G=l0+b
f=0
s:H=G+F+f
if uint32(C)<=uint32(H){goto t
}
I=f+4
J= *_i32(a,uint32(f+(l4+F)))
K= *_i32(a,uint32(H))
if J==K{f=I
goto s
}
p=int32(uint32(base.I32_ctz(J^K))>>3)+I
d:P=p+b
goto m
r:p=int32(uint32(base.I32_ctz(D^E))>>3)
goto d
a:if uint32(h)<uint32(l2){goto u
}
O=h
v:p=O-l
goto d
e:if uint32(l2-1)<=uint32(g){o=j
h=g
goto a
}
U=int32(*_u16(a,uint32(j)))
V=int32(*_u16(a,uint32(g)))
if U!=V{o=j
h=g
goto a
}
N=2
o=j+N
h=g+N
goto a
q:j=l4
g=l
goto e
t:L=4
j=l4+f+L
g=G+f+L
goto e
u:W=int32(*_u8(a,uint32(o)))
X=int32(*_u8(a,uint32(h)))
O=h+base.B2i32(W==X)
goto v
}
func Fn15032(m*base.Module,l0 int32)int32{a:=m.M
var U,V,r,e,g,h,s,i,j,t,W,k,u,v,w,x int32
var y,z,b,c,A,X,B,Y,C,Z,D,aa,E,ab,F,ac int32
var G,ad,H,ae,l,I,af,f,J,ag,K,ah,d,ai,L,N int32
var O,n,aj,o,p,P,Q,R,S,ak,al,am,an,q,ao,ap int32
var T int32
U= *_i32(a,uint32(l0)+104)
switch U+5{case 0,5:goto d
default:T= -1
}
e:return T
d:V= *_i32(a,uint32(l0)+72)
if V==0{goto f
}
g:T=0
goto e
f:r=0
e= *_i32(a,uint32(l0)+116)
if e==r{f=r
goto a
}
g= *_i32(a,uint32(l0)+112)
h= *_i32(a,uint32(l0)+36)
if g==h{f=e
goto a
}
s=e&7
if s==0{goto h
}
i=g
j=h
t=s
i:W=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(j))=uint8(W)
k=1
u=j+k
v=i+k
w=t-k
if w!=0{i=v
j=u
t=w
goto i
}
x=v
y=u
z=e& -8
j:if 8<=uint32(e){goto k
}
l:af= *_i32(a,uint32(l0)+116)
f=af
a:J=0
*_i32(a,uint32(l0)+56)=J
*(*int32)(unsafe.Add(a,_consts[106]))=J
ag= *_i32(a,uint32(l0)+28)
K=ag-f
ah= *_i32(a,uint32(l0)+36)
d=0
m:ai= *_i32(a,uint32(l0)+20)
L=1073741824
N=K-d
if uint32(L)<=uint32(N){goto n
}
O=N
o:n=Fn14034(m,ai,d+(ah+f),O)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if 0<n{goto p
}
if n<0{goto q
}
*_i32(a,uint32(l0)+72)=1
q=d
c:ao= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+112)=ao
ap= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=ap+q
goto g
h:x=g
y=h
z=e
goto j
k:b=x
c=y
A=z
r:X=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(c))=uint8(X)
B=1
Y=int32(*_u8(a,uint32(b+B)))
*_u8(a,uint32(c+B))=uint8(Y)
C=2
Z=int32(*_u8(a,uint32(b+C)))
*_u8(a,uint32(c+C))=uint8(Z)
D=3
aa=int32(*_u8(a,uint32(b+D)))
*_u8(a,uint32(c+D))=uint8(aa)
E=4
ab=int32(*_u8(a,uint32(b+E)))
*_u8(a,uint32(c+E))=uint8(ab)
F=5
ac=int32(*_u8(a,uint32(b+F)))
*_u8(a,uint32(c+F))=uint8(ac)
G=6
ad=int32(*_u8(a,uint32(b+G)))
*_u8(a,uint32(c+G))=uint8(ad)
H=7
ae=int32(*_u8(a,uint32(b+H)))
*_u8(a,uint32(c+H))=uint8(ae)
l=8
I=A-l
if I!=0{b=b+l
c=c+l
A=I
goto r
}
goto l
n:O=L
goto o
b:return 0
p:o=n+d
if uint32(o)<uint32(K){d=o
goto m
}
q=o
goto c
q:p= *(*int32)(unsafe.Add(a,_consts[106]))
if p==6{goto s
}
t:P= *(*int32)(unsafe.Add(a,_consts[107]))
if P==0{goto u
}
R=P
v:if uint32(p)<=76{goto w
}
S=0
x:ak=int32(*_u16(a,uint32(S<<1)+uint32(_consts[108])))
al= *_i32(a,uint32(R)+20)
am=Fn37851(m,ak+26781896,al)
a=m.M
Fn15027(m,l0,-1,am)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
return-1
s: *_i32(a,uint32(l0)+56)=1
if d!=0{q=d
goto c
}
goto t
u:Q=28255024
*(*int32)(unsafe.Add(a,_consts[107]))=Q
R=Q
goto v
w:S=p
goto x
}
func Fn15046(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var B,C,D,E,F,G,j,H,I,J,K,L,k,i,l,c int32
var n,o,N,p,O,P,Q,R,d,e,q,r,s,S,T,U int32
var b,f,t,u,V,v,W,X,Y,Z,w,g,h,x,y,z int32
var aa,ab,ac,ad,A,ae int32
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
m.G0=D-32
E= *_i32(a,uint32(l0)+4)
F= *_i32(a,uint32(l1)+8)
G= *_i32(a,uint32(F)+4)
if E==G{goto g
}
i=l0+16
l= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l0)+20)
n=1
o=c&n
N=int32(*_u8(a,uint32(l1)+55))
if N==n{goto h
}
if o==0{goto i
}
Q= *_i32(a,uint32(i))
R= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(l1)+56)=R
d=0
e=0
b:q= *_i32(a,uint32(i))
r=2
if c&r!=0{goto j
}
s=r
k:S= *_i32(a,uint32(q))
T= *_i32(a,uint32(S)+28)
m.T0[T].(func(*base.Module,int32,int32,int32,int32))(m,q,l1,d+e,s)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
if uint32(l)<2{goto a
}
b=l0+24
l:f= *_i32(a,uint32(b+4))
t=1
u=f&t
V=int32(*_u8(a,uint32(l1)+55))
if V==t{goto m
}
if u==0{goto n
}
Y= *_i32(a,uint32(b))
Z= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(l1)+56)=Z
w=0
g=w
h=w
c:x= *_i32(a,uint32(b))
y=2
if f&y!=0{goto o
}
z=y
p:aa= *_i32(a,uint32(x))
ab= *_i32(a,uint32(aa)+28)
m.T0[ab].(func(*base.Module,int32,int32,int32,int32))(m,x,l1,g+h,z)
a=m.M
ac=m.ExcPending
if ac!=0{goto d
}
ad=int32(*_u8(a,uint32(l1)+54))
if ad!=0{goto a
}
A=b+8
if uint32(A)<uint32(i+l<<3){b=A
goto l
}
a:ae=m.G0
m.G0=ae+32
return
f:base.Wasm_trap_unreachable()
for{}
g:j= *_i32(a,uint32(l1)+36)
if j==0{goto q
}
I= *_i32(a,uint32(l1)+20)
J= *_i32(a,uint32(l1)+56)
if I!=J{goto e
}
K= *_i32(a,uint32(l1)+16)
if K!=l2{goto e
}
L= *_i32(a,uint32(l1)+24)
if L!=2{goto a
}
*_i32(a,uint32(l1)+24)=l3
goto a
q: *_i32(a,uint32(l1)+24)=l3
*_i32(a,uint32(l1)+16)=l2
*_i32(a,uint32(l1)+36)=1
H= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l1)+20)=H
goto a
e:k=1
*_u8(a,uint32(l1)+54)=uint8(k)
*_i32(a,uint32(l1)+24)=2
*_i32(a,uint32(l1)+36)=j+k
goto a
h:p=c>>8
if o==0{d=p
e=l2
goto b
}
O= *_i32(a,uint32(l2))
P= *_i32(a,uint32(O+p))
d=P
e=l2
goto b
i:d=c>>8
e=l2
goto b
j:s=l3
goto k
d:return
m:v=f>>8
if u==0{g=v
h=l2
goto c
}
W= *_i32(a,uint32(l2))
X= *_i32(a,uint32(W+v))
g=X
h=l2
goto c
n:g=f>>8
h=l2
goto c
o:z=l3
goto p
}
func Fn15216(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,x,y,b,z,p,g,A,B,C,i,q,D,h,E,c int32
var j,k,r,l,F,G,H,I,n,J,e,K,L,N,O,P int32
var Q,R,S,s,T,t,o,u,v,d,U,V,W,f,X,Y int32
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
b=y-32
m.G0=b
z= *_i32(a,uint32(l0)+360)
if z&524288!=0{goto g
}
p=20
h:if p<=l2{goto i
}
B=int32(*_u8(a,uint32(l1)+72))
if B&8!=0{goto j
}
i= *_i32(a,uint32(l1)+44)
q= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+28)=q
D= *_i32(a,uint32(l0)+216)
if D!=0{goto k
}
h=6
l:if q==0{f=i
goto b
}
E= *_i32(a,uint32(l0)+212)
if 1<E{f=i
goto b
}
c=i
m:j= *_i32(a,uint32(b)+28)
k=int32(*_u8(a,uint32(j)))
if k!=38{goto n
}
G=int32(*_u8(a,uint32(j)+1))
if G==35{goto o
}
n=Fn15212(m,l0,b+28)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if n==0{goto d
}
e=Fn15213(m,l0,n,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[L].(func(*base.Module,int32))(m,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if e==0{d=c
goto c
}
O= *_i32(a,uint32(e)+48)
if O==6{d=c
goto c
}
P= *_i32(a,uint32(e)+72)
if h!=P&h{goto p
}
q:s= -1
T= *_i32(a,uint32(e)+76)
t=c+T
if uint32(t)<uint32(c){goto r
}
o=t
s:u=o+20
if uint32(u)<uint32(o){goto t
}
v=u
u:d=v
c:U= *_i32(a,uint32(l0)+212)
if U<2{c=d
goto m
}
f=d
b:X= *_i32(a,uint32(l0)+216)
if X==0{goto v
}
w:Y= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l1)+72)=Y|h
e:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
g:p=40
goto h
i: *_i32(a,uint32(b)+16)=9075175
g=0
Fn15275(m,l0,1,114,3,g,g,g,g,8635152,b+16)
a=m.M
A=m.ExcPending
if A==0{goto e
}
a:return
j:Fn15278(m,l0,89,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto e
k:h=4
goto l
x:V= *_i32(a,uint32(l1)+40)
W=0
*_u8(a,uint32(V))=uint8(W)
f=c
goto b
d:goto x
n:if k!=60{goto y
}
r= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b))=r
l=0
Fn15275(m,l0,1,38,3,r,l,l,l,9731365,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
z: *_i32(a,uint32(b)+28)=j+1
d=c
goto c
y:if k!=0{goto z
}
f=c
goto b
o:H=Fn15211(m,l0,b+28)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{d=c
goto c
}
goto d
p:Q= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l1)+72)=Q|8
Fn15216(m,l0,e,l2+1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l1)+72)=S& -9
goto q
r:o=s
goto s
t:v=s
goto u
v: *_i32(a,uint32(l1)+76)=f
goto w
}
func Fn15361(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,u,v,j,e,w,k,l,n,x,b,y,o,z,p,A int32
var q,B,f,C,d,D,r,s,i,E,g,F,G,H,I,h int32
var J int32
var c int64
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
if l0!=0{goto g
}
h:n=0
x= *(*int32)(unsafe.Add(a,_consts[109]))
b=m.T0[x].(func(*base.Module,int32)int32)(m,64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{g=n
goto b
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
if l1!=0{goto i
}
j:if l2!=0{goto k
}
l:if l3!=0{goto m
}
n:if l0==0{goto c
}
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(l0)+44)=b
f= *_i32(a,uint32(l0)+12)
if f==0{goto o
}
C= *_i32(a,uint32(l0)+4)
if C==13{goto p
}
d=f
q:D= *_i32(a,uint32(d)+4)
if D==1{goto r
}
r= *_i32(a,uint32(d)+24)
if r!=0{d=r
goto q
}
*_i32(a,uint32(b)+24)=0
s= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+28)=s
*_i32(a,uint32(s)+24)=b
*_i32(a,uint32(l0)+16)=b
c:F= *(*int32)(unsafe.Add(a,_consts[110]))
if F==0{goto s
}
G= *(*int32)(unsafe.Add(a,_consts[111]))
if G==0{goto t
}
H= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
h=b
d:J=m.G0
m.G0=J+32
return h
f:base.Wasm_trap_unreachable()
for{}
p: *_i32(a,uint32(b)+24)=f
*_i32(a,uint32(f)+28)=b
*_i32(a,uint32(l0)+12)=b
goto c
b:h=g
goto d
g:j= *_i32(a,uint32(l0)+12)
if j!=0{goto u
}
v:l= *_i32(a,uint32(l0)+44)
if l!=0{g=l
goto b
}
goto h
u:e=j
w:w= *_i32(a,uint32(e)+4)
if w==14{g=e
goto b
}
k= *_i32(a,uint32(e)+24)
if k!=0{e=k
goto w
}
goto v
a:return 0
e:Fn15358(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=n
goto b
i:o=Fn15578(m,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+8)=o
if o==0{goto e
}
goto j
k:p=Fn15578(m,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+52)=p
if p==0{goto e
}
goto l
m:q=Fn15578(m,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+56)=q
if q==0{goto e
}
goto n
o: *_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+12)=b
goto c
r: *_i32(a,uint32(b)+24)=d
i= *_i32(a,uint32(d)+28)
*_i32(a,uint32(b)+28)=i
if i==0{goto x
}
*_i32(a,uint32(i)+24)=b
y: *_i32(a,uint32(d)+28)=b
goto c
x: *_i32(a,uint32(l0)+12)=b
goto y
s:h=b
goto d
t:h=b
goto d
}
func Fn16089(m*base.Module,l0 int32)int32{a:=m.M
var e,l,G,H,f,I,J,K,g,L,N,c,O,n,P,Q int32
var h,R,i,S,o,T,p,U,V,W,q,r,X,Y,Z,s int32
var aa,ab,ac,t,u,v,w,x,y,j,z,A,ad,ae,af,ag int32
var B,d,ah,C,ai,aj,ak,D,al,am,E,an,k,ao,ap,aq int32
var ar,F,as,at,b int32
e=0
if l0==e{b= -1
goto b
}
l= *_i32(a,uint32(l0)+4)
if l==0{goto h
}
G= *_i32(a,uint32(l))
H= *_i32(a,uint32(G))
f=H
i:if f==0{goto j
}
if f==0{goto k
}
K= *_i32(a,uint32(f)+8)
g=K
l:if g==0{goto m
}
c= -1
O= *_i32(a,uint32(g)+4)
switch O-1{case 0:q=e
goto e
case 1:goto n
case 2:goto o
default:b=c
}
b:return b
h:f=0
goto i
j:I= *_i32(a,uint32(l0)+8)
Fn15476(m,I)
a=m.M
J=m.ExcPending
if J==0{*_i32(a,uint32(l0)+8)=0
return-1
}
a:return 0
k:g=0
goto l
m:L= *_i32(a,uint32(l0)+8)
Fn15476(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
return-1
f:ao= *_i32(a,uint32(l0)+16)
if ao!=0{goto p
}
F=k
q:as= *_i32(a,uint32(l0)+4)
Fn15479(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b=F
goto b
o:ab= *_i32(a,uint32(l0)+16)
if ab==0{goto g
}
ac= *_i32(a,uint32(l0)+20)
if ac==0{goto g
}
t= *_i32(a,uint32(l0)+4)
if t==0{goto r
}
u= *_i32(a,uint32(t))
v=u
w= -1
s:x=w+1
y= *_i32(a,uint32(v))
if y!=u{v=y
w=x
goto s
}
j=x
t:if j<=0{goto u
}
if j==1{goto v
}
z=j-1
A=z
w:ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+24)
af=Fn15573(m,ad,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af== -1{goto x
}
B=A-1
if B!=0{A=B
goto w
}
*_i32(a,uint32(l0)+20)=1
d=z
c:ah= *_i32(a,uint32(l0))
C=Fn15573(m,ah,9437774)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if C<0{b=c
goto b
}
aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(g))
D=Fn15573(m,aj,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if D<0{b=c
goto b
}
am= *_i32(a,uint32(l0))
E=Fn15573(m,am,9358281)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if E<0{b=c
goto b
}
k=C+d+D+E
goto f
e:r=Fn16093(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if r<0{b=c
goto b
}
Y= *_i32(a,uint32(l0)+16)
if Y!=0{goto y
}
z:Z= *_i32(a,uint32(l0))
s=Fn15573(m,Z,9357919)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if s<0{b=c
goto b
}
k=r+q+s
goto f
n:n= *_i32(a,uint32(l0)+4)
if n==0{goto A
}
P= *_i32(a,uint32(n))
Q= *_i32(a,uint32(P))
h=Q
B:if h==0{goto d
}
if h==0{goto C
}
R= *_i32(a,uint32(h)+8)
i=R
D:if i==0{goto d
}
S= *_i32(a,uint32(i)+4)
if S!=2{goto d
}
o=1
*_i32(a,uint32(i)+4)=o
T= *_i32(a,uint32(l0))
p=Fn15539(m,T,o,l0+28)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=p{q=p
goto e
}
d:V= *_i32(a,uint32(l0)+8)
Fn15476(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
return-1
A:h=0
goto B
C:i=0
goto D
y: *_i32(a,uint32(l0)+20)=1
goto z
g: *_i32(a,uint32(l0)+20)=1
d=e
goto c
r:j= -1
goto t
u: *_i32(a,uint32(l0)+20)=1
d= -1
goto c
v: *_i32(a,uint32(l0)+20)=1
d=e
goto c
x: *_i32(a,uint32(l0)+20)=1
d= -1
goto c
p:ap= *_i32(a,uint32(l0))
aq=Fn15573(m,ap,9843598)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
F=aq+k
goto q
}
func Fn16160(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,e,f,D,g,n,E,o,c,p,q,r,s,h int32
var F,G,t,H,I,i,J,K,b,L,u,v,N,O,P,w int32
var x,Q,R,S,T,U,V,j,y,W,z,X,d,k,Y int32
var l int64
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
m.G0=C-32
e= -1
if l0==0{d=e
goto b
}
if l1==0{d=e
goto b
}
f= *_i32(a,uint32(l0))
if 0<f{goto i
}
j:c= *_i32(a,uint32(l0)+4)
if c<=f{goto k
}
l:I= *_i32(a,uint32(l1)+4)
if I==18{goto m
}
z= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=z+1
X= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(X+z<<2))=l1
d:d=0
b:k=d
e:Y=m.G0
m.G0=Y+32
return k
h:base.Wasm_trap_unreachable()
for{}
i:D= *_i32(a,uint32(l0)+8)
g=D
n=f
n:E= *_i32(a,uint32(g))
if E==l1{goto d
}
o=n-1
if o!=0{g=g+4
n=o
goto n
}
goto j
k:if c<=0{goto o
}
if 9999999<uint32(c){d=e
goto b
}
p=10000000
q=1
r=int32(uint32(c+q)>>(uint(q)%32))
if uint32(p-r)<uint32(c){goto p
}
s=r+c
q:h=s
r:F= *_i32(a,uint32(l0)+8)
G= *(*int32)(unsafe.Add(a,_consts[112]))
t=m.T0[G].(func(*base.Module,int32,int32)int32)(m,F,h<<2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if t==0{d=e
goto b
}
*_i32(a,uint32(l0)+8)=t
*_i32(a,uint32(l0)+4)=h
goto l
o:h=10
goto r
p:s=p
goto q
a:return 0
m:i= *_i32(a,uint32(l1))
if i==0{goto s
}
J= *_i32(a,uint32(i)+4)
if J==18{goto t
}
K= *(*int32)(unsafe.Add(a,_consts[109]))
b=m.T0[K].(func(*base.Module,int32)int32)(m,24)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b==0{d=e
goto b
}
l=0
*_i64(a,uint32(b))=l
*_i64(a,uint32(b)+16)=l
*_i64(a,uint32(b)+8)=l
*_i32(a,uint32(b)+4)=18
u= *_i32(a,uint32(l1)+8)
if u==0{goto f
}
v=Fn15578(m,u)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+8)=v
if v!=0{goto f
}
O= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[O].(func(*base.Module,int32))(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
k= -1
goto e
c:y= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=y+1
W= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(W+y<<2))=j
goto d
s:j=l1
goto c
t:j=l1
goto c
f:w= *_i32(a,uint32(l1)+12)
if w==0{goto g
}
x=Fn15578(m,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+12)=x
if x!=0{goto g
}
R= *_i32(a,uint32(b)+8)
S= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[S].(func(*base.Module,int32))(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[U].(func(*base.Module,int32))(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
k= -1
goto e
g: *_i32(a,uint32(b))=i
j=b
goto c
}
func Fn16252(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,w,b,x,y,z,A,B,C,c,D,j,E,F,k,l int32
var n,G,o,p,e,f,H,I,J,K,L,d,N,q,g,O int32
var P,Q,R,r,s,S,T,U,t,u,V,W,X,Y,v,Z int32
var aa,h,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
i=0
w=m.G0
b=w-48
m.G0=b
if l1==i{goto f
}
if l0==0{goto b
}
if l1==1{goto d
}
*_i32(a,uint32(b)+32)=8536904
Fn16140(m,l0,12,9742251,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:m.G0=b+48
return
d:c= *_i32(a,uint32(l0)+20)
if c<=0{goto g
}
j= *_i32(a,uint32(l0)+16)
if j==0{goto h
}
E= *_i32(a,uint32(j))
switch E-1{case 0,8:goto i
default:}
h: *_i32(a,uint32(b)+16)=8922361
Fn16140(m,l0,11,9742251,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
f:x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(x)+4)
z=Fn16207(m,l0,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn16145(m,l0,z)
a=m.M
B=m.ExcPending
if B==0{goto d
}
a:return
g: *_i32(a,uint32(b))=8648501
Fn16140(m,l0,23,9742251,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i:k=1
l=c-k
*_i32(a,uint32(l0)+20)=l
n= *_i32(a,uint32(l0)+28)
if c!=k{goto j
}
o=i
k: *_i32(a,uint32(l0)+16)=o
p=n+l<<2
e= *_i32(a,uint32(p))
*_i32(a,uint32(p))=0
f= *_i32(a,uint32(e)+4)
if f!=0{goto l
}
m:I=Fn16187(m,l0,9844351)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn16145(m,l0,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c:aj= *_i32(a,uint32(l0)+12)
Fn16146(m,aj,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
j:G= *_i32(a,uint32(n+c<<2-8))
o=G
goto k
n:L= *_i32(a,uint32(f)+8)
d= *_i32(a,uint32(L))
N= *_i32(a,uint32(d)+4)
q=1
if uint32(N-q)<=uint32(q){goto o
}
af=Fn16207(m,l0,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn16145(m,l0,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn16213(m,l0,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
l:H= *_i32(a,uint32(f))
if H!=0{goto n
}
goto m
o:g= *_i32(a,uint32(d)+8)
O=int32(*_u8(a,uint32(g)))
if O==32{goto p
}
r= *_i32(a,uint32(d)+36)
if r!=0{goto q
}
r:S=Fn16187(m,l0,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn16145(m,l0,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
p:P=Fn16187(m,l0,9844351)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn16145(m,l0,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
s:t=0
u=Fn15346(m,g,s,t,t)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(e)+4)
X= *_i32(a,uint32(W)+8)
Y= *_i32(a,uint32(X))
v= *_i32(a,uint32(Y)+8)
if u==v{goto t
}
h=u
u:if h==0{goto v
}
e:ac=Fn16216(m,l0,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn16145(m,l0,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
q:s= *_i32(a,uint32(r)+12)
if s!=0{goto s
}
goto r
t:Z=Fn15578(m,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
h=Z
goto u
v:Fn16138(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
goto e
}
func Fn16377(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,P,b,c,Q,R,S,s,T,U,n,h,j,V,W,X int32
var k,Y,Z,t,d,u,v,aa,w,o,x,ab,ac,y,z,A int32
var ad,B,ae,af,f,p,ag,ah,ai,aj,C,ak,al,am,an,ao int32
var ap,aq,ar,e,D,E,as,F,q,G,at,au,H,I,J,av int32
var K,aw,ax,g,L,ay,az,aA,aB,aC,aD,aE,N,aF,i,aG int32
var r,O,aH,aI,aJ,aK int32
_,_,_,_,_=Y,ab,ae,at,aw
l=0
P=m.G0
b=P-1216
m.G0=b
*_i32(a,uint32(b)+1212)=l
c=Fn18710(m,10574,10575)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if c!=0{goto k
}
l:if c==0{goto m
}
if l0==0{goto n
}
U= *_i32(a,uint32(l0))
n=U
o:if 0<n{goto p
}
q:d=b+1212
if l1!=0{goto r
}
u=0
s:if u==0{goto t
}
*(*int32)(unsafe.Add(a,_consts[106]))=0
v= *_i32(a,uint32(d))
if v!=0{goto u
}
w=Fn38024(m,1,4104)
a=m.M
*_i32(a,uint32(d))=w
if w==0{goto v
}
o=Fn37776(m,l1)
a=m.M
x= *_i32(a,uint32(d))
*_i32(a,uint32(x))=o
if o!=0{z=o
goto g
}
ab=28254668
ac= *(*int32)(unsafe.Add(a,_consts[106]))
Fn38023(m,x)
a=m.M
*(*int32)(unsafe.Add(a,_consts[106]))=ac
y=0
*_i32(a,uint32(d))=y
f=y
b:if f!=0{goto w
}
x:L=0
ay= *(*int32)(unsafe.Add(a,_consts[106]))
if ay==L{goto y
}
Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9121103,1006,8810743)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b))=l1
aB= *(*int32)(unsafe.Add(a,_consts[106]))
Fn17930(m,2,aB,9519813,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9121103,1008,8810743)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
N=0
Fn17930(m,20,524290,N,N)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i=L
c:aG= *_i32(a,uint32(b)+1212)
if aG!=0{goto z
}
A:Fn18712(m,c)
a=m.M
aK=m.ExcPending
if aK==0{m.G0=b+1216
return i
}
a:return 0
k: *_i32(a,uint32(c)+24)=10579
*_i32(a,uint32(c)+20)=10578
*_i32(a,uint32(c)+12)=10576
*_i32(a,uint32(c)+16)=10577
goto l
m:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9121103,958,8810743)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
s=0
Fn17930(m,20,524303,s,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=l
goto c
n:n= -1
goto o
p:h=l
B:j=0
if l0==j{k=j
goto e
}
if h<0{k=j
goto e
}
V= *_i32(a,uint32(l0))
if V<=h{k=j
goto e
}
W= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(W+h<<2))
k=X
e:Y=Fn18714(m,c,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
t=h+1
if n!=t{h=t
goto B
}
goto q
r:u=d
goto s
t: *(*int32)(unsafe.Add(a,_consts[106]))=28
f=0
goto b
g:A=Fn37726(m,z)
a=m.M
if A==0{goto C
}
ad= *_i32(a,uint32(d))
B=4
ae=Fn18844(m,ad+B,A+9,4097)
a=m.M
af= *_i32(a,uint32(d))
f=af+B
goto b
u:aa= *_i32(a,uint32(v))
z=aa
goto g
v: *(*int32)(unsafe.Add(a,_consts[106]))=48
f=0
goto b
C:f=0
goto b
w:p=f
D:ag=Fn37997(m,l1)
a=m.M
ah=Fn37997(m,p)
a=m.M
if uint32(ag+ah-1023)<=4294966270{goto E
}
*_i32(a,uint32(b)+20)=p
*_i32(a,uint32(b)+16)=l1
al=Fn17239(m,b+176,1024,8609615,b+16)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn14104(m,b+176,b+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto F
}
G:if 4294966273<=uint32(al-1024){goto H
}
I:i=0
goto c
E:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9121103,986,8810743)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
C=0
Fn17930(m,20,270,C,C)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
i=0
goto c
h:e=b+1212
if l1!=0{goto J
}
D=0
K:if D==0{goto L
}
*(*int32)(unsafe.Add(a,_consts[106]))=0
E= *_i32(a,uint32(e))
if E!=0{goto M
}
F=Fn38024(m,1,4104)
a=m.M
*_i32(a,uint32(e))=F
if F==0{goto N
}
q=Fn37776(m,l1)
a=m.M
G= *_i32(a,uint32(e))
*_i32(a,uint32(G))=q
if q!=0{I=q
goto i
}
at=28254668
au= *(*int32)(unsafe.Add(a,_consts[106]))
Fn38023(m,G)
a=m.M
*(*int32)(unsafe.Add(a,_consts[106]))=au
H=0
*_i32(a,uint32(e))=H
g=H
d:if g!=0{p=g
goto D
}
goto x
F:ap= *_i32(a,uint32(b)+56)
if ap&61440==16384{goto h
}
goto G
H:aq=Fn16376(m,l0,b+176,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto h
}
goto I
J:D=e
goto K
L: *(*int32)(unsafe.Add(a,_consts[106]))=28
g=0
goto d
i:J=Fn37726(m,I)
a=m.M
if J==0{goto O
}
av= *_i32(a,uint32(e))
K=4
aw=Fn18844(m,av+K,J+9,4097)
a=m.M
ax= *_i32(a,uint32(e))
g=ax+K
goto d
M:as= *_i32(a,uint32(E))
I=as
goto i
N: *(*int32)(unsafe.Add(a,_consts[106]))=48
g=0
goto d
O:g=0
goto d
y:i=1
goto c
z:r=b+1212
if r==0{goto j
}
O= *_i32(a,uint32(r))
if O==0{goto j
}
aH= *_i32(a,uint32(O))
aI=Fn37725(m,aH)
a=m.M
aJ= *_i32(a,uint32(r))
Fn38023(m,aJ)
a=m.M
switch aI+1{case 0:goto f
case 1:goto f
default:}
j: *(*int32)(unsafe.Add(a,_consts[106]))=28
f:goto A
goto f
}
func Fn16425(m*base.Module,l0 int32)int32{a:=m.M
var g,n,o,p,q,r,s,t,u,v,w,x,y,b,z,A int32
var B,h,C,D,E,i,F,G,c,H,I,J,K,L,N,O int32
var P,e,Q,R,S,j,T,U,V,W,X,Y,f,Z,aa,ab int32
var ac,d,k,ad int32
var l int64
g=0
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
if l0==0{d=g
goto b
}
q= *_i32(a,uint32(l0))
if q!=0{d=g
goto b
}
r=Fn16567(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto d
}
e:v= *_i32(a,uint32(l0)+1900)
Fn16556(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+1900)=0
x= *_i32(a,uint32(l0)+1904)
Fn18829(m,x,9133944,583)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b=0
*_i32(a,uint32(l0)+uint32(_consts[113]))=b
*_i32(a,uint32(l0)+1856)=b
*_i64(a,uint32(l0)+1904)=0
*_i32(a,uint32(l0)+1964)=b
*_i32(a,uint32(l0)+952)=b
*_i32(a,uint32(l0)+72)=b
z= *_i32(a,uint32(l0)+2608)
if z!=0{goto f
}
Fn16895(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+52)=1
E= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(E))
*_i32(a,uint32(l0)+2036)=i
*_i32(a,uint32(l0)+36)=i
F= *_i32(a,uint32(l0)+172)
Fn17401(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+2612)= -1
c=0
*_i32(a,uint32(l0)+2032)=c
*_i32(a,uint32(l0)+172)=c
l=0
*_i64(a,uint32(l0)+2260)=l
*_i64(a,uint32(l0)+2268)=l
*_i32(a,uint32(l0)+2276)=c
H= *_i32(a,uint32(l0)+2636)
Fn17985(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i64(a,uint32(l0)+984)= -1
*_i32(a,uint32(l0)+2636)=0
J= *_i32(a,uint32(l0)+976)
Fn20024(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i64(a,uint32(l0)+972)=0
L= *_i32(a,uint32(l0)+956)
Fn19943(m,L,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+uint32(_consts[114]))
Fn18829(m,O,9133944,627)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(l0)+uint32(_consts[114]))=0
e= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(l0)+8)
if e!=Q{goto g
}
W= *_i32(a,uint32(e)+32)
X=m.T0[W].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{d=c
goto b
}
h:f= *_i32(a,uint32(l0)+220)
if f!=0{goto i
}
j:ab=Fn16667(m,l0+2708)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=base.B2i32(ab!=0)
b:k=d
k:ad=m.G0
m.G0=ad+32
return k
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:t= *_i32(a,uint32(l0)+1896)
Fn16556(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+1896)=0
goto e
f:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133944,594,8507584)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=0
Fn17930(m,20,786691,h,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=0
goto k
g:R= *_i32(a,uint32(e)+36)
m.T0[R].(func(*base.Module,int32))(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+12)=j
T= *_i32(a,uint32(j)+28)
U=m.T0[T].(func(*base.Module,int32)int32)(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto h
}
d=c
goto b
i:Z=int32(*_u8(a,uint32(f)+92))
aa=Z&247
*_u8(a,uint32(f)+92)=uint8(aa)
goto j
}
func Fn17274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,b,k,l,g,n,o,h,p,e,q,r,i,s,t,j int32
var u,f,c int32
var v,w,x,y,z,A int64
_=n
d=0
b= *_i32(a,uint32(l0)+40)
switch l1-91{case 0,1:goto d
case 2,3,4,5,6,7,8,10,11,12,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68:goto c
case 9:goto e
case 13:goto f
case 14:goto g
case 32:goto h
case 69:goto i
default:}
switch l1-2{case 0:goto j
default:case 6:goto k
case 7:goto l
case 9,10:c=1
goto a
}
c:c=0
a:return c
i: *_i32(a,uint32(b)+116)=l2
return 1
e:if l2!=2{c=d
goto a
}
if l3==0{c=d
goto a
}
j=0
base.MemoryFill(m,b,j,int32(112))
u=int32(*_u16(a,uint32(l3)))
switch u-1{case 0:goto m
case 1:goto n
case 2:goto o
default:f=j
}
p:if f==0{c=d
goto a
}
*_i32(a,uint32(b)+112)=1
return f
h:if l2!=2{c=d
goto a
}
if l3==0{c=d
goto a
}
*_i32(a,uint32(l3))=b
return 1
j:t= *_i32(a,uint32(l0)+28)
return int32(uint32(t)>>11)&1
d:r= *_i32(a,uint32(l0)+20)
if r==0{goto c
}
i=1
*_i32(a,uint32(l3))=i
s= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l3)+4)=s
return i
l: *_i32(a,uint32(l0)+24)=l2
return 1
k:q= *_i32(a,uint32(l0)+24)
return q
g:p= *_i32(a,uint32(l0)+20)
if p==0{goto q
}
e= *_i32(a,uint32(l0)+36)
if l3==0{c=e
goto a
}
*_i32(a,uint32(l3))=e
return e
f:k= *_i32(a,uint32(l0)+24)
if k!=0{goto r
}
s:o= *_i32(a,uint32(l3))
*_i32(a,uint32(l0)+24)=l2
*_i32(a,uint32(l0)+36)=o
h=1
*_i32(a,uint32(l0)+20)=h
base.MemoryFill(m,b,int32(0),int32(116))
return h
r:l= *_i32(a,uint32(l0)+20)
if l!=0{goto t
}
u: *_i32(a,uint32(l0)+28)=0
goto s
t:g= *_i32(a,uint32(l0)+36)
if 0<=g{goto v
}
w:goto u
v:n=Fn14042(m,g)
a=m.M
goto w
q:return-1
b:f=1
goto p
o:base.MemoryCopy(m,b,l3,int32(112))
goto b
n:x= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(b)+24)=x
y= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(b)+16)=y
z= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+8)=z
A= *_i64(a,uint32(l3))
*_i64(a,uint32(b))=A
goto b
m:v= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+8)=v
w= *_i64(a,uint32(l3))
*_i64(a,uint32(b))=w
goto b
}
func Fn17643(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,aD,q,aE,aF,aG,U,aH,aI,r,s,t,aJ,V,aK,u int32
var l,W,X,Y,v,Z,aa,w,x,ab,ac,y,z,ad,A,B int32
var ae,C,D,af,ag,ah,ai,aj,ak,al,am,aL,E,an,ao,F int32
var ap,G,H,aq,I,J,ar,K,L,as,at,i,au,b,aM,N int32
var n,o,av,aN,aO,c,f,aw,O,g,ax,P,j,p,k,ay int32
var az,Q,R,aA,aP,aQ,aR,S,aB,d,e,aS,aT,aC,aU,T int32
var aV int32
h=0
aD= *_i32(a,uint32(l0)+4)
if aD==h{goto g
}
if uint32(l1-8)<4294967289{goto h
}
aG= *_i32(a,uint32(l0)+12)
U=54
aH= *_i32(a,uint32(l0))
if aH==0{goto i
}
aI= *_i32(a,uint32(l0)+4)
if aI==0{d=h
e=U
goto a
}
r=0
s= *_i32(a,uint32(l0)+4)
t=s-1
aJ=int32(*_u8(a,uint32(l0)+16))
if aJ&4!=0{goto j
}
if s==0{goto k
}
aL= *_i32(a,uint32(l0))
E= *_i32(a,uint32(aL+t<<2))
an=0
ao=16
F=int32(uint32(E)>>(uint(ao)%32))
if F!=0{goto l
}
ap=an
m:if F!=0{goto n
}
G=E
o:H=int32(uint32(G)>>8)
if H!=0{goto p
}
aq=0
q:if H!=0{goto r
}
I=G
s:J=int32(uint32(I)>>4)
if J!=0{goto t
}
ar=0
u:if J!=0{goto v
}
K=I
w:L=int32(uint32(K)>>2)
if L!=0{goto x
}
as=0
y:if L!=0{goto z
}
at=K
A:i=t<<5|base.B2i32(E!=an)|ap|aq|ar|as+base.B2i32(1<uint32(at))
d:au=i+1
b=Fn18826(m,au,9125394,59)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
if b==0{goto B
}
N=1
n=N<<(uint(l1)%32)
o=int32(2)<<(uint(l1)%32)
av=o-N
aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(aN))
c=aO&av
f=h
C:if c==0{goto D
}
if c&1!=0{goto E
}
aw=c
F:p=aw
k=0
c:if aG!=0{goto G
}
ay=k
H: *_u8(a,uint32(b+f))=uint8(ay)
az=f+1
Q=az+l1
R=0
if Q<R{S=R
goto e
}
aA=int32(uint32(Q)>>5)
aP= *_i32(a,uint32(l0)+4)
if aP<=aA{S=R
goto e
}
aQ= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(aQ+aA<<2))
S=int32(uint32(aR)>>(uint(Q)%32))&1
e:aB=int32(int64(S<<(uint(l1)%32))+int64(p>>1))
if aB<=o{c=aB
f=az
goto C
}
d=b
e=121
a:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
Fn17929(m,9125394,e,9286724)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
aC=0
Fn17930(m,3,786691,aC,aC)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
T=d
f:Fn18829(m,T,9125394,134)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
return 0
g:q=Fn18826(m,1,9125394,32)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if q==0{goto I
}
*_i32(a,uint32(l2))=1
aF=0
*_u8(a,uint32(q))=uint8(aF)
return q
b:return 0
I:T=h
goto f
h:d=h
e=42
goto a
i:d=h
e=U
goto a
j:V= *_i32(a,uint32(l0)+8)
if 0<V{goto J
}
al=r
K:if s!=0{goto L
}
am=0
M:i=am
goto d
J:aK= *_i32(a,uint32(l0))
u=aK
l=t
W=r
X=V
Y=r
N:if l!=0{goto O
}
v= -1
P:Z=0
aa=16
w= *_i32(a,uint32(u))
x=int32(uint32(w)>>(uint(aa)%32))
if x!=0{goto Q
}
ab=Z
R:ac=0
if x!=0{goto S
}
y=w
T:z=int32(uint32(y)>>8)
if z!=0{goto U
}
ad=ac
V:if z!=0{goto W
}
A=y
X:B=int32(uint32(A)>>4)
if B!=0{goto Y
}
ae=0
Z:if B!=0{goto aa
}
C=A
ab:D=int32(uint32(C)>>2)
if D!=0{goto ac
}
af=0
ad:if D!=0{goto ae
}
ag=C
af:if l!=0{goto ag
}
ah=ab|base.B2i32(w!=ac)|ad|ae|af+base.B2i32(1<uint32(ag))
ah:ai=(v^-1)&32+W+ah
aj=1
ak=X-aj
if ak!=0{u=u+4
l=l-aj
W=ai
X=ak
Y=v
goto N
}
al=ai
goto K
O:v=Y
goto P
Q:ab=aa
goto R
S:y=x
goto T
U:ad=8
goto V
W:A=z
goto X
Y:ae=4
goto Z
aa:C=B
goto ab
ac:af=2
goto ad
ae:ag=D
goto af
ag:ah=Z
goto ah
L:am=al
goto M
k:i=0
goto d
l:ap=ao
goto m
n:G=F
goto o
p:aq=8
goto q
r:I=H
goto s
t:ar=4
goto u
v:K=J
goto w
x:as=2
goto y
z:at=L
goto A
B:T=0
goto f
ai:if uint32(au)<uint32(f){goto aj
}
*_i32(a,uint32(l2))=f
return b
E:if c&n==0{goto ak
}
if uint32(l1+f+1)<uint32(i){goto al
}
O=c&int32(uint32(av)>>(uint(N)%32))
am:g=O
ax=base.B2i32(O&1==0)
an:P=98
if g<=0-n{d=b
e=P
goto a
}
if n<=g{d=b
e=P
goto a
}
if ax!=0{d=b
e=P
goto a
}
j=c-g
if j==0{goto ao
}
if j==o{p=j
k=g
goto c
}
if j==n{p=j
k=g
goto c
}
d=b
e=110
goto a
D:if uint32(i)<=uint32(l1+f+1){goto ai
}
aw=0
goto F
ak:g=c
ax=0
goto an
al:O=c-o
goto am
ao:p=0
k=g
goto c
aj:d=b
e=127
goto a
G:ay=0-k
goto H
}
func Fn17655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,T,g,U,V,W,X,i,Y,Z,k,l,D,e,b,f int32
var d,h,r,n,c,E,F,G,aa,H,j,ab,o,s,ac,I int32
var t,J,ad,ae,u,K,af,L,v,ag,p,N,q,w,x,O int32
var P,ah,ai,y,z,A,Q,aj,ak,B,al,am,R,S int32
C=0
Fn17286(m,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g=Fn17288(m,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if g==0{u=C
goto b
}
V= *_i32(a,uint32(l1)+4)
W=Fn17313(m,g,V<<1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{u=C
goto b
}
i= *_i32(a,uint32(l1)+4)
if 0<i{goto f
}
H=i
g:j=H<<1
*_i32(a,uint32(g)+4)=j
if 0<j{goto h
}
J=j
i:if J==0{goto j
}
k:ad=Fn17653(m,l0,g,l2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
u=ad
b:if l3!=0{goto l
}
c:return u
a:return 0
f:Y= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(g))
k=Y+i<<2-4
l=Z+i<<3-8
D=i+1
m:e=4
b= *_i32(a,uint32(k))
f=16
d=1
h=64
r=24
n=8
*_i32(a,uint32(l+e))=int32(uint32(b)>>14)&f|int32(uint32(b)>>(uint(f)%32))&d|int32(uint32(b)>>13)&h|int32(uint32(b)>>15)&e|(int32(uint32(b)>>23)&e|(int32(uint32(b)>>21)&h|(int32(uint32(b)>>22)&f|int32(uint32(b)>>(uint(r)%32))&d)))<<(uint(f)%32)|(int32(uint32(b)>>27)&e|(int32(uint32(b)>>25)&h|(int32(uint32(b)>>26)&f|int32(uint32(b)>>28)&d)))<<(uint(r)%32)|(int32(uint32(b)>>19)&e|(int32(uint32(b)>>17)&h|(int32(uint32(b)>>18)&f|int32(uint32(b)>>20)&d)))<<(uint(n)%32)
c= *_i32(a,uint32(k))
E=2
F=3
*_i32(a,uint32(l))=c<<(uint(E)%32)&f|c&d|c<<(uint(F)%32)&h|c<<(uint(d)%32)&e|(int32(uint32(c)>>7)&e|(int32(uint32(c)>>5)&h|(int32(uint32(c)>>6)&f|int32(uint32(c)>>(uint(n)%32))&d)))<<(uint(f)%32)|(int32(uint32(c)>>11)&e|(int32(uint32(c)>>9)&h|(int32(uint32(c)>>10)&f|int32(uint32(c)>>12)&d)))<<(uint(r)%32)|(int32(uint32(c)>>(uint(F)%32))&e|(int32(uint32(c)>>(uint(d)%32))&h|(int32(uint32(c)>>(uint(E)%32))&f|int32(uint32(c)>>(uint(e)%32))&d)))<<(uint(n)%32)
G=D-d
if uint32(d)<uint32(G){k=k-e
l=l-n
D=G
goto m
}
aa= *_i32(a,uint32(l1)+4)
H=aa
goto g
h:ab= *_i32(a,uint32(g))
o=j
s=ab+j<<2-4
n:ac= *_i32(a,uint32(s))
if ac!=0{t=o
goto o
}
I=1
if I<o{o=o-I
s=s-4
goto n
}
t=0
o: *_i32(a,uint32(g)+4)=t
J=t
goto i
j: *_i32(a,uint32(g)+12)=0
goto k
l:K= *_i32(a,uint32(l3)+36)
if K!=0{goto p
}
af= *_i32(a,uint32(l3)+24)
L=af-1
*_i32(a,uint32(l3)+24)=L
v= *_i32(a,uint32(l3)+32)
ag= *_i32(a,uint32(l3)+20)
p= *_i32(a,uint32(ag+L<<2))
if uint32(v)<=uint32(p){goto d
}
N= *_i32(a,uint32(l3)+12)
q=v-p
*_i32(a,uint32(l3)+12)=N-q
w=1
x=(N-w)&15
if q&w==0{y=q
z=x
goto e
}
O=1
P=q-O
if x!=0{y=P
z=x-O
goto e
}
ah= *_i32(a,uint32(l3)+4)
ai= *_i32(a,uint32(ah)+320)
*_i32(a,uint32(l3)+4)=ai
y=P
z=15
e:if v==p+w{goto d
}
A=z
Q=y
q:if A==0{goto r
}
B=A-1
s:if B!=0{goto t
}
al= *_i32(a,uint32(l3)+4)
am= *_i32(a,uint32(al)+320)
*_i32(a,uint32(l3)+4)=am
R=15
u:S=Q-2
if S!=0{A=R
Q=S
goto q
}
d: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=p
goto c
p: *_i32(a,uint32(l3)+36)=K-1
goto c
r:aj= *_i32(a,uint32(l3)+4)
ak= *_i32(a,uint32(aj)+320)
*_i32(a,uint32(l3)+4)=ak
B=15
goto s
t:R=B-1
goto u
}
func Fn17720(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,al,b,D,l,E,am,F,G,n,an,ao,ap,H,g,I int32
var aq,ar,as,at,o,au,av,aw,ax,J,p,K,ay,L,N,q int32
var az,aA,aB,aC,O,P,r,Q,aD,R,S,s,aE,aF,T,U int32
var V,t,W,aG,X,Y,f,e,aH,u,aI,aJ,aK,aL,v,aM int32
var Z,h,i,w,aN,x,aO,aa,ab,aP,ac,j,y,aQ,z,aR int32
var ad,ae,aS,af,k,A,aT,B,aU,ag,ah,aV,ai,C,aj,ak int32
var aW,aX,aY,aZ,c int32
d=0
al=m.G0
b=al-16
m.G0=b
if l0==d{c=d
goto a
}
if l1==0{goto d
}
D= *_i32(a,uint32(l1))
if D==0{goto d
}
l=l1
E=D
l:am=Fn37990(m,8862317,E)
a=m.M
if am==0{goto m
}
F=l+20
G= *_i32(a,uint32(F))
if G!=0{l=F
E=G
goto l
}
d:n=0
n:if n==0{goto c
}
an=Fn18895(m,n,b+12)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an==0{c=d
goto a
}
ap= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(b)+12)
if 1<uint32(H){c=d
goto a
}
g= *_i32(a,uint32(ap)+12)
if g==0{c=d
goto a
}
I=0
aq= *_i32(a,uint32(g)+4)
if aq!=1{o=I
goto e
}
ar= *_i32(a,uint32(g))
as= *_i32(a,uint32(ar))
if as!=1{o=I
goto e
}
at= *_i32(a,uint32(g)+12)
o=base.B2i32(at==0)
e:if o!=0{goto c
}
if H==1{goto o
}
aw= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=aw& -4097
ax= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=ax+1
c:if l1==0{goto f
}
J= *_i32(a,uint32(l1))
if J==0{goto f
}
p=l1
K=J
p:ay=Fn37990(m,9114262,K)
a=m.M
if ay==0{goto q
}
L=p+20
N= *_i32(a,uint32(L))
if N!=0{p=L
K=N
goto p
}
f:q=0
r:if q!=0{goto s
}
t: *_i32(a,uint32(b)+12)= -1
if l1==0{goto g
}
P= *_i32(a,uint32(l1))
if P==0{goto g
}
r=l1
Q=P
u:aD=Fn37990(m,8525067,Q)
a=m.M
if aD==0{goto v
}
R=r+20
S= *_i32(a,uint32(R))
if S!=0{r=R
Q=S
goto u
}
g:s=0
w:if s!=0{goto x
}
y:if l1==0{goto h
}
V= *_i32(a,uint32(l1))
if V==0{goto h
}
t=l1
W=V
z:aG=Fn37990(m,8810535,W)
a=m.M
if aG==0{goto A
}
X=t+20
Y= *_i32(a,uint32(X))
if Y!=0{t=X
W=Y
goto z
}
h:f=0
B:if f==0{c=1
goto a
}
e=0
*_i32(a,uint32(b)+12)=e
aH= *_i32(a,uint32(f)+4)
switch aH-4{case 0:goto C
default:c=e
case 2:goto D
}
a:m.G0=b+16
return c
m:n=l
goto n
b:return 0
o:au= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=au|4096
av= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=av+1
goto c
q:q=p
goto r
s: *_i32(a,uint32(b)+12)=1
az=Fn18895(m,q,b+12)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if az==0{c=d
goto a
}
aB= *_i32(a,uint32(l0)+20)
aC= *_i32(a,uint32(b)+12)
if aC!=0{goto E
}
O=2
F: *_i32(a,uint32(l0)+20)=aB&-3|O
goto t
E:O=0
goto F
i:aW= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=aW& -24577
aX= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=aX+1
aY= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=aY|ak
aZ= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l0)+52)=aZ+1
c=1
goto a
j:i=h
w=8497425
G:aN=int32(*_i8(a,uint32(i)))
x=Fn18778(m,aN)
a=m.M
aO=int32(*_i8(a,uint32(w)))
aa=Fn18778(m,aO)
a=m.M
if x!=aa{ac=aa
goto H
}
ab=1
aP=int32(*_u8(a,uint32(i)))
if aP!=0{i=i+ab
w=w+ab
goto G
}
ac=x
H:if x-ac==0{C=24168112
goto k
}
j=h
y=9057743
I:aQ=int32(*_i8(a,uint32(j)))
z=Fn18778(m,aQ)
a=m.M
aR=int32(*_i8(a,uint32(y)))
ad=Fn18778(m,aR)
a=m.M
if z!=ad{af=ad
goto J
}
ae=1
aS=int32(*_u8(a,uint32(j)))
if aS!=0{j=j+ae
y=y+ae
goto I
}
af=z
J:if z-af==0{C=24168120
goto k
}
k=h
A=8457891
K:aT=int32(*_i8(a,uint32(k)))
B=Fn18778(m,aT)
a=m.M
aU=int32(*_i8(a,uint32(A)))
ag=Fn18778(m,aU)
a=m.M
if B!=ag{ai=ag
goto L
}
ah=1
aV=int32(*_u8(a,uint32(k)))
if aV!=0{k=k+ah
A=A+ah
goto K
}
ai=B
L:if B-ai!=0{c=e
goto a
}
C=24168128
k:aj= *_i32(a,uint32(C))
if aj== -1{c=e
goto a
}
ak=aj
goto i
M:Z= *_i32(a,uint32(b)+12)
if Z!=0{h=Z
goto j
}
ak=0
goto i
N:Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
Fn17929(m,9132419,534,9141805)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
v=0
Fn17930(m,16,104,v,v)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
c=v
goto a
v:s=r
goto w
x:aE=Fn17721(m,s,b+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE==0{goto N
}
T= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=T
U= *_i32(a,uint32(l0)+8)
if U!=0{goto O
}
P:goto y
O: *_i32(a,uint32(U)+28)=T
goto P
A:f=t
goto B
D:aI=Fn18920(m,f,b+12)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if aI!=0{goto M
}
c=e
goto a
C:u= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+12)=u
if u==0{c=e
goto a
}
h=u
goto j
}
func Fn17869(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,c,r,s,f,t,b,u,i,v,w,d,g,x,y,z int32
var A,B,C,D,j,E,k,F,G,H,I,J,l,K,L,N int32
var n,O,o,P,Q,R,S,h,T,U,V,p,W,X,e int32
q=m.G0
c=q-32
m.G0=c
if l0==0{goto e
}
b=Fn18827(m,32,9133673,271)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{goto f
}
i=Fn17883(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i==0{goto g
}
w= *_i32(a,uint32(i)+40)
d=w
h:g=Fn17884(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g==0{goto i
}
C=Fn19249(m,g,d,8452663)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=Fn19250(m,d,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=0
*_i32(a,uint32(b)+16)=k
*_i32(a,uint32(b)+8)=j
if j==k{goto j
}
o=Fn19249(m,g,d,8908895)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if o!=0{goto k
}
l:S= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=S+1
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
e=b
b:m.G0=c+32
return e
e:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9133673,267,8436379)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=0
Fn17930(m,60,786690,f,f)
a=m.M
t=m.ExcPending
if t==0{e=f
goto b
}
a:return 0
f:e=0
goto b
g:d=0
goto h
c:h= *_i32(a,uint32(b))
if h!=0{goto m
}
d:p=0
*_i32(a,uint32(b)+4)=p
Fn17881(m,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b))=0
Fn18829(m,b,9133673,324)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=p
goto b
i:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9133673,278,8436379)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(c))=A
Fn17930(m,60,524558,8613854,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
j:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9133673,289,8436379)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+8)
if l0==0{goto n
}
L= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(L)+4)
n=N
o: *_i32(a,uint32(c)+20)=n
*_i32(a,uint32(c)+16)=H
Fn17930(m,60,524558,9522818,c+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
n:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9128999,473,8593769)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
l=0
Fn17930(m,60,786690,l,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
n=0
goto o
k:Q=Fn19250(m,d,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+12)=Q
goto l
m:T= *_i32(a,uint32(b)+4)
U= *_i32(a,uint32(h)+28)
m.T0[U].(func(*base.Module,int32))(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
goto d
}
func Fn18355(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,b,d,o,p,h,q,r,s,t,g,u,v,w,x,y int32
var i,z,j,e,A,B,C,D,E,F,G,H,k,I,l,f int32
var J,K,c int32
n=m.G0
b=n-96
m.G0=b
d= *_i32(a,uint32(l1)+12)
o= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(o))
h=Fn19058(m,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l3!=0{goto f
}
if d==0{goto g
}
*_i32(a,uint32(b)+40)=h
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l2
E=Fn17237(m,l0,9791331,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if 0<E{goto e
}
c=0
b:m.G0=b+96
return c
a:return 0
e: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l2
G=Fn17237(m,l0,9792793,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto h
}
k=32
I= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(I))
switch l-1034{case 0:f=k
goto c
case 1:goto i
default:}
if l==1087{f=k
goto c
}
f=57
c:J=Fn18162(m,l0,d+9,f,l2+4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=base.B2i32(J!=0)
goto b
f:if d!=0{goto j
}
k: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l2
s=Fn17237(m,l0,9790011,b+48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=base.B2i32(0<s)
goto b
l: *_i32(a,uint32(b)+88)=h
*_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=l2
g=0
u=Fn17237(m,l0,9791311,b+80)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<=0{c=g
goto b
}
*_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l2
w=Fn17237(m,l0,9791391,b- -64)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w<=0{c=g
goto b
}
y= *_i32(a,uint32(d)+68)
i=32
z= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(z))
switch j-1034{case 0:e=i
goto d
case 1:goto m
default:}
if j==1087{e=i
goto d
}
e=57
d:A=Fn18162(m,l0,y,e,l2+4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{c=g
goto b
}
goto e
j:r= *_i32(a,uint32(d)+68)
if r!=0{goto l
}
goto k
m:e=56
goto d
g: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l2
C=Fn17237(m,l0,9790037,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=base.B2i32(0<C)
goto b
h:c=0
goto b
i:f=56
goto c
}
func Fn18971(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,K,L,N,f,O,b,P,Q,R,v,S,T,U,V,W int32
var g,X,n,o,Y,Z,aa,p,ab,ac,w,ad,t,h,x,u int32
var q,ae,af,ag,i,ah,ai,aj,ak,y,z,c,A,j,al,k int32
var r,s,am,B,C,D,an,E,F,ao,ap,d,aq,G,H,ar int32
var as,at,au,av,aw,I,ax,J,ay,az,aA,aB,aC,aD,aE,e int32
_=aA
l=0
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
f=N-128
m.G0=f
base.MemoryFill(m,f+12,int32(0),int32(116))
if l1!=0{goto k
}
l:O= *_i32(a,uint32(l0)+40)
b=Fn18739(m,O,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if b==0{goto m
}
T= *_i32(a,uint32(b)+16)
U= *_i32(a,uint32(T))
if base.B2i32(U==1)==0{e=l
goto b
}
V= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(f)+32)=V
W= *_i32(a,uint32(b)+4)
g=Fn19446(m,W,f+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
n= *_i32(a,uint32(b)+4)
if g!= -1{goto n
}
ab=Fn19448(m,n,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto o
}
p:e=l
b:m.G0=f+128
return e
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l1))=0
goto l
a:return 0
m:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v=0
Fn17930(m,15,786691,v,v)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=l
goto b
f:if l1!=0{goto q
}
r:if 0<=g{goto s
}
aD= *_i32(a,uint32(l0)+40)
Fn17902(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
e=1
goto b
n:o=0
if n==o{p=o
goto c
}
if g<0{p=o
goto c
}
Y= *_i32(a,uint32(n))
if Y<=g{p=o
goto c
}
Z= *_i32(a,uint32(n)+4)
aa= *_i32(a,uint32(Z+g<<2))
p=aa
c:d=p
goto f
g:ao=int32(*_u8(a,uint32(b)+36))
ap=ao&254
*_u8(a,uint32(b)+36)=uint8(ap)
d=l0
goto f
o: *_i32(a,uint32(l0)+44)=b
w= *_i32(a,uint32(b)+8)
if w==0{goto t
}
ad= *_i32(a,uint32(w))
t=ad
u:if t<=0{goto g
}
h=0
x=1
v:u= *_i32(a,uint32(b)+8)
q=0
if u==q{i=q
goto d
}
if h<0{i=q
goto d
}
ae= *_i32(a,uint32(u))
if ae<=h{i=q
goto d
}
af= *_i32(a,uint32(u)+4)
ag= *_i32(a,uint32(af+h<<2))
i=ag
d:ah= *_i32(a,uint32(i)+16)
ai= *_i32(a,uint32(i)+4)
aj=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,l0,ah)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
y=aj&x
z=h+1
if t!=z{h=z
x=y
goto v
}
if y!=0{goto g
}
c= *_i32(a,uint32(b)+4)
A=0
if c==A{goto e
}
j= *_i32(a,uint32(c))
if j<=0{goto e
}
al= *_i32(a,uint32(c)+4)
k=al
r=j<<2-4
s=A
w:am= *_i32(a,uint32(k))
if l0==am{goto x
}
E=4
F=s+1
if j!=F{k=k+E
r=r-E
s=F
goto w
}
e:goto p
t:t= -1
goto u
x:if s!=j-1{goto y
}
C=j
D=s
z: *_i32(a,uint32(c))=D
an= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=base.B2i32(an!=0)|base.B2i32(C<3)
goto e
y:if r!=0{goto A
}
B:B= *_i32(a,uint32(c))
C=B
D=B-1
goto z
A:base.MemoryCopy(m,k,k+4,r)
goto B
q:aq= *_i32(a,uint32(d)+8)
G=1
H=aq+G
*_i32(a,uint32(d)+8)=H
ar=int32(*_u8(a,uint32(d)+104))
if ar&G==0{goto h
}
as=Fn18952(m,d,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto h
}
Fn18963(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
C:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9131519,700,8912448)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
I=0
Fn17930(m,15,524303,I,I)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=l
goto b
D: *_i32(a,uint32(l1))=d
goto r
h:if H!=0{goto D
}
goto C
s:J=1
ay=Fn18961(m,l0,J,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto E
}
i:Fn18963(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e=J
goto b
E:aA=Fn18962(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto i
goto i
}
func Fn19686(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,ac,f,c,ad,ae,E,af,ag,F,ah,g,o,ai,aj,ak int32
var h,b,G,H,t,d,u,i,I,v,J,K,p,q,L,N int32
var al,am,O,P,w,e,x,j,Q,y,R,S,r,s,T,U int32
var an,ao,V,z,ap,k,aq,ar,as,A,at,au,av,aw,ax,ay int32
var W,az,X,l,aA,Y,aB,aC,Z,aD,aa,aE,aF,ab,aG,aH int32
var aI,B,aJ,n,aK,aL,C int32
D=0
ac=m.G0
f=ac-16
m.G0=f
c=Fn17099(m,24356620)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if c!=0{goto j
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9123103,159,9206563)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
F=0
Fn17930(m,34,524301,F,F)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
n=D
b:Fn17094(m,c,24356620)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17094(m,n,24356524)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
C=0
f:m.G0=f+16
return C
k:g=D
l:o=0
if l2==o{h=o
goto c
}
if g<0{h=o
goto c
}
ai= *_i32(a,uint32(l2))
if ai<=g{h=o
goto c
}
aj= *_i32(a,uint32(l2)+4)
ak= *_i32(a,uint32(aj+g<<2))
h=ak
c:b= *_i32(a,uint32(h)+4)
G=9027610
H=int32(*_u8(a,uint32(b)))
if H==0{goto m
}
t=b+1
d=G
u=8
i=H
n:I=int32(*_u8(a,uint32(d)))
if i!=I{p=d
q=i
goto d
}
if I==0{p=d
q=i
goto d
}
if u==0{p=d
q=i
goto d
}
v=1
J=d+v
K=int32(*_u8(a,uint32(t)))
if K!=0{t=t+v
d=J
u=u-v
i=K
goto n
}
p=J
q=0
d:L=p
N=q
o:al=int32(*_u8(a,uint32(L)))
if N-al!=0{goto g
}
am=int32(*_u8(a,uint32(b)+9))
if am==0{goto g
}
V=10
z=c
p: *_i32(a,uint32(f)+8)=b+V
ap= *_i32(a,uint32(h)+8)
*_i32(a,uint32(f)+12)=ap
k=Fn17099(m,24356524)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if k==0{goto q
}
au= *_i32(a,uint32(k))
av=Fn19743(m,au,l1,f+4,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto r
}
X= *_i32(a,uint32(z))
if X==0{goto s
}
Y=X
t:aB=Fn19448(m,Y,k)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto h
}
Z=g+1
if l2==0{goto u
}
aD= *_i32(a,uint32(l2))
aa=aD
v:if aa<=Z{C=c
goto f
}
g=Z
goto l
a:return 0
j:if l2==0{goto w
}
ae= *_i32(a,uint32(l2))
E=ae
x:if E<=0{C=c
goto f
}
goto k
w:E= -1
goto x
i:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9123103,171,9206563)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
B=0
Fn17930(m,34,143,B,B)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
n=B
goto b
y:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9123103,187,9206563)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
ab=0
Fn17930(m,34,524303,ab,ab)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
n=k
goto b
g:O=9072681
P=int32(*_u8(a,uint32(b)))
if P==0{goto z
}
w=b+1
e=O
x=7
j=P
A:Q=int32(*_u8(a,uint32(e)))
if j!=Q{r=e
s=j
goto e
}
if Q==0{r=e
s=j
goto e
}
if x==0{r=e
s=j
goto e
}
y=1
R=e+y
S=int32(*_u8(a,uint32(w)))
if S!=0{w=w+y
e=R
x=x-y
j=S
goto A
}
r=R
s=0
e:T=r
U=s
B:an=int32(*_u8(a,uint32(T)))
if U-an!=0{goto i
}
ao=int32(*_u8(a,uint32(b)+8))
if ao==0{goto i
}
V=9
z=c+4
goto p
m:L=G
N=0
goto o
z:T=O
U=0
goto B
q:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9123103,177,9206563)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
A=0
Fn17930(m,34,524301,A,A)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
n=A
goto b
r:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9123103,181,9206563)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
W=0
Fn17930(m,34,524322,W,W)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
n=k
goto b
h:goto y
s:l=Fn19435(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if l!=0{goto C
}
D: *_i32(a,uint32(z))=l
if l==0{goto h
}
Y=l
goto t
C: *_i32(a,uint32(l)+24)=12125
goto D
u:aa= -1
goto v
}
func Fn21071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var w,x,y,b,z,c,A,o,B,C,D,E,F,G,p,H int32
var q,g,I,r,J,K,L,N,O,P,s,Q,R,S,f,h int32
var d,T,i,U,t,V,e,W,j,X,Y,Z,k,l,aa,ab int32
var ac,ad,ae,af,u int32
var n,ag,ah,ai,aj,v,ak,al int64
_,_,_,_=K,N,R,aa
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
b=y-128
m.G0=b
z= *_i32(a,uint32(l0))
c=Fn20062(m,z,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+124)=0
if c!=0{goto g
}
u=0
h:m.G0=b+128
return u
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g: *_i32(a,uint32(l0)+264)=l2
if l2&1!=0{goto i
}
o=l2
j:if o!=0{goto b
}
B= *_i32(a,uint32(l0)+260)
C= *_i32(a,uint32(B)+12)
if C==0{goto b
}
n=0
*_i64(a,uint32(b)+48)=n
*_i64(a,uint32(b)+40)=n
*_i64(a,uint32(b)+32)=n
D=Fn18940(m,b+32,l5,l6)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto k
}
l:k=c
l=0
c:aa=Fn17198(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+124)
ad= *_i32(a,uint32(l0)+260)
ae= *_i32(a,uint32(ad)+20)
m.T0[ae].(func(*base.Module,int32))(m,ac)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
u=l
goto h
m:P= *_i32(a,uint32(l0)+260)
s= *_i32(a,uint32(P)+16)
if s!=0{goto n
}
d:R=Fn17198(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+28)=2
f=b+32
*_i64(a,uint32(f)+12)= -4294967292
*_i32(a,uint32(f)+8)=b+28
*_i32(a,uint32(f)+4)=1
*_i32(a,uint32(f))=8922776
h=0
d=b+8
T= *_i32(a,uint32(l0)+260)
i= *_i32(a,uint32(T)+4)
if i==h{t=h
goto o
}
U=Fn37997(m,i)
a=m.M
t=U
o: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=t
*_i32(a,uint32(d)+8)=i
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8916780
V= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=V
ag= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=ag
ah= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=ah
e=b+8
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=4
*_i32(a,uint32(e)+8)=b+124
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8990795
W= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+88)=W
ai= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+80)=ai
aj= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=aj
j=b+8
*_i32(a,uint32(j)+16)=0
v=0
*_i64(a,uint32(j)+8)=v
*_i64(a,uint32(j))=v
X= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+108)=X
ak= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+100)=ak
al= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+92)=al
Y=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,b+32,l4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
k=h
l=Y
goto c
b:N=Fn17198(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=0
l=1
goto c
i:o=0
goto j
e:if g!=0{goto m
}
goto b
k:F= *_i32(a,uint32(l0)+260)
G= *_i32(a,uint32(F)+12)
p= *_i32(a,uint32(l0))
if p==0{goto p
}
H= *_i32(a,uint32(p)+4)
q=H
q:g=m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,13327,b+32,q,l0+4)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+124)=g
r=Fn17921(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if r&-8388608!=75497472{goto e
}
switch r&8388607-101{case 0,3:goto r
default:goto e
}
p:q=0
goto q
r:K=Fn17935(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto l
n:m.T0[s].(func(*base.Module,int32,int32))(m,g,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
goto d
}
func Fn21407(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,as,c,O,at,au,i,av,P,aw,ax,j,ay,g,k,Q int32
var az,aA,l,aB,n,R,aC,aD,o,aE,p,d,aF,aG,q,aH int32
var r,s,t,aI,S,aJ,u,h,T,U,V,v,W,X,w,x int32
var Y,Z,y,z,aa,A,B,ab,C,D,ac,ad,ae,af,ag,ah int32
var ai,aj,aK,E,ak,al,F,am,G,H,an,I,J,ao,K,L int32
var ap,aq,N,f,aL,aM,aN,aO,aP,aQ,aR,aS,ar,aT,aU,b int32
e=0
as=m.G0
c=as-32
m.G0=c
if l1!=0{goto h
}
O=e
i:if O==0{goto j
}
if l2&1==0{goto k
}
P= *_i32(a,uint32(l1)+72)
if P!=0{g=P
k=8419122
goto c
}
Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9120825,67,8450537)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
j=0
Fn17930(m,57,221,j,j)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=j
b:m.G0=c+32
return b
h:O=l0
goto i
j:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9120825,53,8450537)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
i=0
Fn17930(m,57,786690,i,i)
a=m.M
av=m.ExcPending
if av==0{b=i
goto b
}
a:return 0
c:if l2&3==0{n=e
goto d
}
Q= *_i32(a,uint32(l1)+68)
if Q!=0{n=Q
goto d
}
Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9120825,74,8450537)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
l=0
Fn17930(m,57,220,l,l)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=l
goto b
l:g=e
k=l2<<29>>31&8553228
goto c
k:if l2&2==0{goto l
}
g=e
k=8419137
goto c
d:if l2&4==0{p=e
goto e
}
R=l1+8
if R!=0{p=R
goto e
}
Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9120825,81,8450537)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
o=0
Fn17930(m,57,226,o,o)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b=o
goto b
e:d= *_i32(a,uint32(l1)+8)
if d==0{goto m
}
r=0
s= *_i32(a,uint32(d)+4)
t=s-1
aI=int32(*_u8(a,uint32(d)+16))
if aI&4!=0{goto n
}
if s==0{goto o
}
aK= *_i32(a,uint32(d))
E= *_i32(a,uint32(aK+t<<2))
ak=0
al=16
F=int32(uint32(E)>>(uint(al)%32))
if F!=0{goto p
}
am=ak
q:if F!=0{goto r
}
G=E
s:H=int32(uint32(G)>>8)
if H!=0{goto t
}
an=0
u:if H!=0{goto v
}
I=G
w:J=int32(uint32(I)>>4)
if J!=0{goto x
}
ao=0
y:if J!=0{goto z
}
K=I
A:L=int32(uint32(K)>>2)
if L!=0{goto B
}
ap=0
C:if L!=0{goto D
}
aq=K
E:N=t<<5|base.B2i32(E!=ak)|am|an|ao|ap+base.B2i32(1<uint32(aq))
f: *_i32(a,uint32(c)+20)=N
*_i32(a,uint32(c)+16)=k
f=0
aL=Fn17237(m,l0,9823661,c+16)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<=0{b=f
goto b
}
if g!=0{goto F
}
G:if n!=0{goto H
}
I:if p!=0{goto J
}
K:ar= *_i32(a,uint32(l1)+64)
if 0<ar{goto L
}
g:b=1
goto b
m:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9120825,88,8450537)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
q=0
Fn17930(m,57,158,q,q)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b=q
goto b
n:S= *_i32(a,uint32(d)+8)
if 0<S{goto M
}
ai=r
N:if s!=0{goto O
}
aj=0
P:N=aj
goto f
M:aJ= *_i32(a,uint32(d))
u=aJ
h=t
T=r
U=S
V=r
Q:if h!=0{goto R
}
v= -1
S:W=0
X=16
w= *_i32(a,uint32(u))
x=int32(uint32(w)>>(uint(X)%32))
if x!=0{goto T
}
Y=W
U:Z=0
if x!=0{goto V
}
y=w
W:z=int32(uint32(y)>>8)
if z!=0{goto X
}
aa=Z
Y:if z!=0{goto Z
}
A=y
aa:B=int32(uint32(A)>>4)
if B!=0{goto ab
}
ab=0
ac:if B!=0{goto ad
}
C=A
ae:D=int32(uint32(C)>>2)
if D!=0{goto af
}
ac=0
ag:if D!=0{goto ah
}
ad=C
ai:if h!=0{goto aj
}
ae=Y|base.B2i32(w!=Z)|aa|ab|ac+base.B2i32(1<uint32(ad))
ak:af=(v^-1)&32+T+ae
ag=1
ah=U-ag
if ah!=0{u=u+4
h=h-ag
T=af
U=ah
V=v
goto Q
}
ai=af
goto N
R:v=V
goto S
T:Y=X
goto U
V:y=x
goto W
X:aa=8
goto Y
Z:A=z
goto aa
ab:ab=4
goto ac
ad:C=B
goto ae
af:ac=2
goto ag
ah:ad=D
goto ai
aj:ae=W
goto ak
O:aj=ai
goto P
o:N=0
goto f
p:am=al
goto q
r:G=F
goto s
t:an=8
goto u
v:I=H
goto w
x:ao=4
goto y
z:K=J
goto A
B:ap=2
goto C
D:aq=L
goto E
F:aN=Fn18103(m,l0,9360537,g)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{b=f
goto b
}
goto G
H:aP=Fn18103(m,l0,9360550,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{b=f
goto b
}
goto I
J:aR=Fn18105(m,l0,p)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{b=f
goto b
}
goto K
L: *_i32(a,uint32(c))=ar
aT=Fn17237(m,l0,9729787,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT<=0{b=f
goto b
}
goto g
goto g
}
func Fn21946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,z,b,r,s,e,h,i,j,k,l,A,B,C,t,D int32
var E,F,n,o,f,g,u,v,G,H,p,I,J,K,L,N int32
var w,O,P,Q,x,R,S,T,U,V,W,q,X,Y,y,Z int32
var aa,c int32
d=0
z=m.G0
b=z-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
if l0==d{c=d
goto b
}
r=1
if l1==0{c=r
goto b
}
s= *_i32(a,uint32(l1))
if s==0{c=r
goto b
}
e=l1
h=0
i=s
j=d
k=d
l=d
f:A=int32(*_u8(a,uint32(i)))
switch A-101{case 0:goto g
default:n=h
o=j
f=k
g=l
case 11:goto h
}
c:u=e+20
v= *_i32(a,uint32(u))
if v!=0{e=u
h=n
i=v
j=o
k=f
l=g
goto f
}
if g!=0{goto i
}
j:if f==0{goto k
}
K= *_i32(a,uint32(l0)+24)
if K!=0{goto l
}
P=Fn18931(m,f,b+12,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto m
}
x= *_i32(a,uint32(b)+8)
R= *_i32(a,uint32(l0)+12)
S= *_i32(a,uint32(R)+8)
T= *_i32(a,uint32(l0)+8)
U= *_i32(a,uint32(T)+12)
if x!=S+U{goto n
}
Y= *_i32(a,uint32(b)+12)
y=0
Z=Fn21947(m,l0,Y,x,y,y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c=Z
b:m.G0=b+16
return c
d:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9109683,t,8675667)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b))=i
Fn17930(m,57,252,9040380,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=0
goto b
o:if j==0{n=h
o=e
f=k
g=e
goto c
}
t=267
goto d
e:n=h
o=j
f=k
g=l
goto c
h:C=Fn37990(m,8594314,i+1)
a=m.M
if C==0{goto o
}
goto e
g:B=Fn37990(m,8414208,i+1)
a=m.M
if B!=0{goto e
}
if h==0{n=e
o=j
f=e
g=l
goto c
}
t=256
goto d
a:return 0
i:G= *_i32(a,uint32(l0)+4)
Fn18829(m,G,9121716,601)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p=0
*_i32(a,uint32(l0)+4)=p
I=Fn18912(m,g,l0+4,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{c=p
goto b
}
goto j
k:c=1
goto b
l:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9121716,612,8569329)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w=0
Fn17930(m,57,178,9039469,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=w
goto b
m:c=0
goto b
n:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9121716,622,8569329)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
q=0
Fn17930(m,57,158,q,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=q
goto b
}
func Fn21960(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,x,y,z,b,p,A,B,i,C,q,D,r,E,F,G int32
var j,k,l,s,H,I,t,u,J,f,c,K,L,N,v,O int32
var P,Q,w,R,S,T,n,U,V,W,X,d,e,Y,Z,aa int32
var ab,ac,g int32
var h int64
o=0
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
b=z-48
m.G0=b
if l1&3==0{g=o
goto c
}
if l0==0{g=o
goto c
}
p= *_i32(a,uint32(l0)+24)
if p==0{goto h
}
q= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(q)+4)
h=0
*_i64(a,uint32(b)+8)=h
r= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(r)+8)
F= *_i32(a,uint32(q)+12)
G= *_i32(a,uint32(r)+12)
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+32)=h
j=0
*_i32(a,uint32(b)+40)=j
k=G+D
l=E+F
if l1&2!=0{goto i
}
t=p
j:if l1&1==0{goto d
}
if uint32(t)<2{goto d
}
u=Fn18827(m,k,9121716,292)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+16)=u
if u!=0{goto d
}
d=0
e=j
b:Fn18878(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+16)
Fn18836(m,Z,k,9121716,324)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+12)
Fn18831(m,ab,l,9121716,325)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=d
c:m.G0=b+48
return g
g:base.Wasm_trap_unreachable()
for{}
h:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9121716,272,8465976)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=0
Fn17930(m,57,128,i,i)
a=m.M
C=m.ExcPending
if C==0{g=i
goto c
}
a:return 0
i:s=Fn18826(m,l,9121716,280)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+12)=s
if s!=0{I= *_i32(a,uint32(l0)+24)
t=I
goto j
}
d=0
e=j
goto b
d:f=0
c=Fn18877(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c==0{goto k
}
L=Fn21944(m,b+8,l1,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{d=f
e=c
goto b
}
v= *_i32(a,uint32(b)+12)
if v==0{goto e
}
O= *_i32(a,uint32(b)+20)
if O!=2{goto e
}
P=Fn18890(m,c,0,9137268,v,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto e
}
d=f
e=c
goto b
k:d=f
e=0
goto b
e:w= *_i32(a,uint32(b)+16)
if w==0{goto f
}
R= *_i32(a,uint32(b)+24)
if R!=2{goto f
}
S=Fn18890(m,c,0,8438167,w,k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{d=f
e=c
goto b
}
f:n=Fn18887(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if n==0{d=f
e=c
goto b
}
V=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,n,l3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn18936(m,n)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d=V
e=c
goto b
}
func Fn22957(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,e,l,I,n,o,J,K,p,L,q,h,N,O,r,s int32
var P,Q,R,S,t,u,b,v,c,T,U,w,x,V,W,i int32
var y,z,f,j,A,X,Y,B,k,Z,aa,C,ab,ac,ad,D int32
var ae,af,d,E,g int32
var ag,F,ah,G,ai,aj int64
_=Q
H=m.G0
e=H-16
m.G0=e
l= *_i32(a,uint32(l0)+64)
I= *_i32(a,uint32(l))
if I==0{goto e
}
f:q= *_i32(a,uint32(l0)+40)
h= *_i32(a,uint32(l0)+28)
if uint32(h)<=uint32(q){goto d
}
N= *_i32(a,uint32(l1)+16)
if N==0{goto g
}
h:ag= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(e)+8)=ag*base.I64_extend_i32_u(h)
r= *_i32(a,uint32(l0)+64)
s= *_i32(a,uint32(r))
if s!=0{goto i
}
t=h
j: *_i32(a,uint32(l0)+40)=t
d:if l1==0{goto k
}
u=l0+112
b=l1
l:v=0
c= *_i32(a,uint32(b)+24)
T= *_i32(a,uint32(l0)+28)
if uint32(T)<uint32(c){d=v
goto b
}
U=int32(*_u8(a,uint32(b)+28))
if U&16!=0{d=v
goto b
}
F= *_i64(a,uint32(l0)+168)
w=1
x=base.B2i32(c!=w)
if x==0{goto m
}
G=F
n:B= *_i32(a,uint32(l0)+64)
k= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(B))
aa= *_i32(a,uint32(Z)+12)
C=m.T0[aa].(func(*base.Module,int32,int32,int32,int64)int32)(m,B,k,base.I32_wrap_i64(G),F*base.I64_extend_i32_u(c-w))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if x==0{goto o
}
p:ac= *_i32(a,uint32(l0)+36)
if uint32(ac)<uint32(c){goto q
}
r:ad= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(l0)+208)=ad+1
D= *_i32(a,uint32(l0)+96)
if D==0{d=C
goto b
}
ae= *_i32(a,uint32(b)+4)
Fn23181(m,D,c,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=C
b:if d!=0{g=d
goto c
}
E= *_i32(a,uint32(b)+16)
if E!=0{b=E
goto l
}
g=d
c:m.G0=e+16
return g
e:n= *_i32(a,uint32(l0))
o=0
J= *_i32(a,uint32(l0)+152)
K= *_i32(a,uint32(n)+24)
p=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,n,o,l,J&17334113|30,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if p!=0{g=p
goto c
}
goto f
a:return 0
g:O= *_i32(a,uint32(l1)+24)
if uint32(O)<=uint32(q){goto d
}
goto h
i:P= *_i32(a,uint32(s)+40)
Q=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,r,5,e+8)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+28)
t=S
goto j
k:g=0
goto c
m:V= *_i32(a,uint32(b)+4)
W= *_i32(a,uint32(b)+20)
i= *_i32(a,uint32(W)+112)
y=16
z= -16711936
f=8
j=int32(uint32((i^base.I32_rotr(i,y))&z)>>(uint(f)%32))^base.I32_rotr(i,f)+1
A=int32(uint32((j^base.I32_rotr(j,y))&z)>>(uint(f)%32))^base.I32_rotr(j,f)
*_i32(a,uint32(V)+24)=A
X= *_i32(a,uint32(b)+4)
*_i32(a,uint32(X)+92)=A
Y= *_i32(a,uint32(b)+4)
*_i32(a,uint32(Y)+96)= -862638592
ah= *_i64(a,uint32(l0)+168)
G=ah
goto n
o:ai= *_i64(a,uint32(k)+32)
*_i64(a,uint32(u)+8)=ai
aj= *_i64(a,uint32(k)+24)
*_i64(a,uint32(u))=aj
goto p
q: *_i32(a,uint32(l0)+36)=c
goto r
}
func Fn23145(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,b,d,v,g,e,h,w,x,y,z,A,B,c int32
var C,D,E,F,G,H,I,J,K,i,j,L,f,k,l,n int32
var o,N,O,P,Q,p,q,R,S,T,U,r int32
_,_=F,T
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
b=u-640
m.G0=b
*_i32(a,uint32(b)+96)=l0
d=Fn22878(m,512,b+112,8635152,b+96)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
g=Fn37997(m,d)
a=m.M
if g<=0{goto c
}
e=g
e:h=b+112+e
w=int32(*_u8(a,uint32(h)))
if w!=47{goto f
}
x=0
*_u8(a,uint32(h))=uint8(x)
b:B= *(*int32)(unsafe.Add(a,_consts[115]))
c=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,d,67108864,420)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c<0{goto g
}
if 2<uint32(c){goto h
}
E= *(*int32)(unsafe.Add(a,_consts[116]))
F=m.T0[E].(func(*base.Module,int32)int32)(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+80)=d
Fn22847(m,28,9097449,b+80)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[115]))
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,8793292,67108864,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if 0<=J{goto b
}
i= -1
i: *_i32(a,uint32(l1))=i
*_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=44090
*_i32(a,uint32(b)+32)=8945188
j=14
Fn22847(m,j,9158234,b+32)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[106]))
k= *(*int32)(unsafe.Add(a,_consts[107]))
if k==0{goto j
}
n=k
k:if uint32(f)<=76{goto l
}
o=0
m:N=int32(*_u16(a,uint32(o<<1)+uint32(_consts[108])))
O= *_i32(a,uint32(n)+20)
P=Fn37851(m,N+26781896,O)
a=m.M
*_i32(a,uint32(b+16))=P
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=8401626
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=44090
Fn22847(m,14,8633691,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r=j
n:m.G0=b+640
return r
d:base.Wasm_trap_unreachable()
for{}
c:y=int32(*_u8(a,uint32(d)))
if y!=47{goto o
}
p:A=0
*_u8(a,uint32(d)+1)=uint8(A)
goto b
a:return 0
f:if base.B2i32(e<2)==0{e=e-1
goto e
}
goto c
o:z=46
*_u8(a,uint32(d))=uint8(z)
goto p
h:p=0
*_i32(a,uint32(b)+64)=p
q= *(*int32)(unsafe.Add(a,_consts[117]))
R=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,c,1,b- -64)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+48)=R|1
T=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,c,2,b+48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l1))=c
r=p
goto n
g:D= *(*int32)(unsafe.Add(a,_consts[106]))
if D==27{goto b
}
i=c
goto i
j:l=28255024
*(*int32)(unsafe.Add(a,_consts[107]))=l
n=l
goto k
l:o=f
goto m
}
func Fn23169(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,g,h,i,j,k,l,n,o,p,q,r,s,t,u,v int32
var w,F,c,a,G,H,I,J,K,L,N,O,x,d,y,z int32
var A,B,e,P,Q,R,C,D,E int32
f=int32(*(*int8)(unsafe.Add(b,uint32(l1))))
g=f&255
if 0<=f{c=g
a=l1
}else{h=int32(*(*int8)(unsafe.Add(b,uint32(l1)+1)))
i=g<<7&16256|h&127
if 0<=h{c=i
a=l1+1
}else{j=int32(*(*int8)(unsafe.Add(b,uint32(l1)+2)))
k=j&127|i<<7
if 0<=j{c=k
a=l1+2
}else{l=int32(*(*int8)(unsafe.Add(b,uint32(l1)+3)))
n=l&127|k<<7
if 0<=l{c=n
a=l1+3
}else{o=int32(*(*int8)(unsafe.Add(b,uint32(l1)+4)))
p=o&127|n<<7
if 0<=o{c=p
a=l1+4
}else{q=int32(*(*int8)(unsafe.Add(b,uint32(l1)+5)))
r=q&127|p<<7
if 0<=q{c=r
a=l1+5
}else{s=int32(*(*int8)(unsafe.Add(b,uint32(l1)+6)))
t=s&127|r<<7
if 0<=s{c=t
a=l1+6
}else{u=int32(*(*int8)(unsafe.Add(b,uint32(l1)+7)))
v=7
w=u&127|t<<(uint(v)%32)
if 0<=u{c=w
a=l1+v
}else{F=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+8)))
c=F&127|w<<7
a=l1+8
}
}
}
}
}
}
}
}
G=int32(*(*int8)(unsafe.Add(b,uint32(a)+1)))
if 0<=G{d=a+2
}else{H=int32(*(*int8)(unsafe.Add(b,uint32(a)+2)))
if 0<=H{d=a+3
}else{I=int32(*(*int8)(unsafe.Add(b,uint32(a)+3)))
if 0<=I{d=a+4
}else{J=int32(*(*int8)(unsafe.Add(b,uint32(a)+4)))
if 0<=J{d=a+5
}else{K=int32(*(*int8)(unsafe.Add(b,uint32(a)+5)))
if 0<=K{d=a+6
}else{L=int32(*(*int8)(unsafe.Add(b,uint32(a)+6)))
if 0<=L{d=a+7
}else{N=int32(*(*int8)(unsafe.Add(b,uint32(a)+7)))
if 0<=N{d=a+8
}else{O=int32(*(*int8)(unsafe.Add(b,uint32(a)+8)))
if O<0{x=10
}else{x=9
}
d=a+x
}
}
}
}
}
}
}
y=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+14)))
if uint32(c)<=uint32(y){z=4
A=c-l1+d
if uint32(A)<=uint32(z){B=z
}else{B=A
}
E=B
}else{e=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+16)))
P= *(*int32)(unsafe.Add(b,uint32(l0)+52))
Q= *(*int32)(unsafe.Add(b,uint32(P)+40))
R=base.I32_rem_u_s(c-e,Q-4)
C=e+R
if uint32(y)<uint32(C){D=e
}else{D=C
}
E=d-l1+D+4
}
return E&65535
}
func Fn23216(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,b,G,q,d,h,k,r,H,I,J,s,K,L,t,u int32
var N,O,l,P,n,Q,R,S,v,w,x,y,T,z,U,o int32
var c,V,W,A,B,C,p,D,f,e,i,g,X,j,Y,Z int32
var aa,E int32
F=m.G0
b=F-16
m.G0=b
G=int32(*_u8(a,uint32(l0)+17))
if G==0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[118]))
d=l1
e:h=d+1
if 2<=uint32(h){goto h
}
u=0
i:if h==u{d=h
goto e
}
N= *_i32(a,uint32(l0)+36)
O=base.I32_div_u_s(q,N)
if d==O{d=h
goto e
}
l=d+1
P= *_i32(a,uint32(l0)+48)
if uint32(P)<uint32(l){goto a
}
n=Fn23210(m,l0,l,b+7,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if n!=0{goto f
}
R=int32(*_u8(a,uint32(b)+7))
if R!=4{goto f
}
S= *_i32(a,uint32(b)+8)
if S!=l1{goto a
}
f=101
e=0
i=l
c: *_i32(a,uint32(l3))=i
if l2!=0{goto j
}
if e==0{goto d
}
g= *_i32(a,uint32(e)+72)
X=int32(*_u8(a,uint32(g)+28))
if X&32!=0{goto k
}
Fn22906(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
d:m.G0=b+16
if f!=101{goto l
}
E=0
m:return E
a:w=0
x= *_i32(a,uint32(l0))
if l2!=0{goto n
}
y=2
o:T= *_i32(a,uint32(x)+220)
z=m.T0[T].(func(*base.Module,int32,int32,int32,int32)int32)(m,x,l1,b+12,y)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if z==0{goto p
}
f=z
e=0
i=w
goto c
h:k=1
r=d-k
H= *_i32(a,uint32(l0)+40)
I=base.I32_div_u_s(H,int32(5))
J=base.I32_rem_u_s(r,I+k)
s=r-J
K= *_i32(a,uint32(l0)+36)
L=base.I32_div_u_s(q,K)
if s+k==L{goto q
}
t=2
r:u=t+s
goto i
q:t=3
goto r
f:v=0
if n!=0{f=n
e=v
i=v
goto c
}
goto a
b:return 0
g:p= *_i32(a,uint32(C))
D=8
f=0
e=c
i=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(p,D)
goto c
s: *_i32(a,uint32(c)+72)=o
*_i32(a,uint32(c)+52)=l0
*_i32(a,uint32(c)+4)=l1
A= *_i32(a,uint32(o)+4)
*_i32(a,uint32(c)+56)=A
if l1==1{goto t
}
B=0
u: *_u8(a,uint32(c)+9)=uint8(B)
C=A
goto g
n:y=w
goto o
p:o= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(o)+8)
V= *_i32(a,uint32(c)+4)
if l1!=V{goto s
}
W= *_i32(a,uint32(c)+56)
C=W
goto g
t:B=100
goto u
j: *_i32(a,uint32(l2))=e
goto d
k:j= *_i32(a,uint32(g)+20)
Y= *_i32(a,uint32(j)+144)
*_i32(a,uint32(j)+144)=g
*_i32(a,uint32(g)+16)=Y
Z= *_i32(a,uint32(j)+128)
*_i32(a,uint32(j)+128)=Z-1
goto d
l:E=f
goto m
}
func Fn23633(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var E,c,n,f,F,o,p,g,q,r,G,s,t,u,H,I int32
var b,J,v,w,h,x,y,K,i,L,e,z,A,j,N,O int32
var P,Q,k,B,R,S,T,U,V,W,l,X,C,D,Y,d int32
var Z int32
E=m.G0
c=E-16
m.G0=c
n=l1+52
f= *_i32(a,uint32(l0))
F=int32(*_u8(a,uint32(l1)+23))
if F&1!=0{goto d
}
t=n
e:u=0
H= *_i32(a,uint32(l1)+8)
I= *_i32(a,uint32(t))
b=Fn23040(m,l0,u,H,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b==0{d=u
goto b
}
v= *_i32(a,uint32(f)+16)
w= *_i32(a,uint32(b)+60)
if w==0{goto f
}
h=v+12
x= -1
g:y=x+1
K= *_i32(a,uint32(h))
if w!=K{h=h+16
x=y
goto g
}
i=y
h: *_i32(a,uint32(l2))=i
L= *_i32(a,uint32(v+i<<4))
*_i32(a,uint32(l3))=L
e=0
z=int32(*_u8(a,uint32(b)+43))
if z==2{goto i
}
A=e
j:if z==1{goto k
}
j=A
l:if j!=0{goto m
}
P=Fn23629(m,l0,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{d=e
goto b
}
if l4==0{goto c
}
k= *_i32(a,uint32(l0))
B= *_i32(a,uint32(k)+364)
if B==0{goto c
}
R=int32(*_u8(a,uint32(k)+181))
if R!=0{goto c
}
S=int32(*_u8(a,uint32(l0)+220))
if S!=0{goto c
}
T= *_i32(a,uint32(k)+368)
U= *_i32(a,uint32(l3))
V= *_i32(a,uint32(b))
W= *_i32(a,uint32(l0)+260)
l=m.T0[B].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,T,26,U,V,0,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if l==1{goto n
}
if l&-3==0{goto o
}
C=1
D=8720278
p:Fn22913(m,l0,D,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+12)=C
d=e
b:Fn23321(m,f,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
m.G0=c+16
return d
d:o= *_i32(a,uint32(f)+16)
p= *_i32(a,uint32(n))
if p==0{goto q
}
g=o+12
q= -1
r:r=q+1
G= *_i32(a,uint32(g))
if p!=G{g=g+16
q=r
goto r
}
s=r
s:t=o+s<<4
goto e
q:s= -32768
goto s
a:return 0
f:i= -32768
goto h
i:A=8436786
goto j
k:j=8951709
goto l
m:N= *_i32(a,uint32(b))
*_i32(a,uint32(c)+8)=N
*_i32(a,uint32(c)+4)=j
*_i32(a,uint32(c))=8864906
Fn22913(m,l0,9585816,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=e
goto b
c:d=b
goto b
o:if l!=0{d=e
goto b
}
goto c
n:C=23
D=9021922
goto p
}
func Fn23655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,B,C,e,D,E,c,o,p,F,G,H,I,J,K,L int32
var q,N,O,P,d,Q,r,R,s,t,S,T,j,U,V,W int32
var X,f,Y,g,u,v,h,w,Z,aa,x,k,y,l,ab,ac int32
var n,ad,ae,af,ag,i,z,ah,ai,b int32
A=m.G0
B=m.G4
if A-B<65536{goto g
}
C=m.G0
e=C-16
m.G0=e
D=Fn23652(m,l0,l1,l2,l3)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{goto d
}
c=l1
h:o=int32(*_u8(a,uint32(l2)))
if o==43{goto i
}
q=o
j:if q&255==52{goto k
}
l:d=0
Q=int32(*_u8(a,uint32(c)))
switch Q-158{case 0:goto m
default:b=d
case 14:goto n
}
a:m.G0=e+16
return b
g:base.Wasm_trap_unreachable()
for{}
d:b=1
goto a
b:return 0
i:p=1
F= *_i32(a,uint32(l2)+12)
G=Fn23655(m,l0,c,F,l3)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=0{b=p
goto a
}
I= *_i32(a,uint32(l2)+16)
J=Fn23655(m,l0,c,I,l3)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=0{b=p
goto a
}
L=int32(*_u8(a,uint32(l2)))
q=L
goto j
k:N= *_i32(a,uint32(l2)+12)
O=Fn23665(m,l0,c,N,l3,0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O!=0{goto d
}
goto l
e:f= *_i32(a,uint32(c)+20)
Y= *_i32(a,uint32(f))
switch Y-2{case 0:i=f
goto c
case 1:goto o
default:b=d
goto a
}
m:X= *_i32(a,uint32(c)+12)
if X==0{goto e
}
b=d
goto a
n:r= *_i32(a,uint32(c)+8)
R=int32(*_u8(a,uint32(r)))
if R|32!=105{goto p
}
s= *_i32(a,uint32(c)+20)
if s==0{goto q
}
t= *_i32(a,uint32(l0))
S= *_i32(a,uint32(s))
T=int32(*_u8(a,uint32(t)+84))
j=Fn23093(m,t,r,S,T,0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if j==0{b=d
goto a
}
V=int32(*_u8(a,uint32(j)+6))
if V&64==0{b=d
goto a
}
W= *_i32(a,uint32(j)+8)
if W!=5{b=d
goto a
}
goto e
p:b=d
goto a
q:b=d
goto a
c:z= *_i32(a,uint32(i)+8)
ah=Fn23652(m,l0,z,l2,l3)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=0{c=z
goto h
}
goto d
o:g= *_i32(a,uint32(f)+40)
u=int32(*_u8(a,uint32(g)))
if u==122{i=f
goto c
}
if u==171{goto r
}
s: *_i32(a,uint32(e)+12)=1
n=0
ad=Fn23570(m,g,e+12,n)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{b=n
goto a
}
af= *_i32(a,uint32(e)+12)
if af!=0{b=n
goto a
}
ag= *_i32(a,uint32(c)+20)
i=ag
goto c
r:v= *_i32(a,uint32(g)+4)
if v&532480==0{l=g
goto f
}
h=g
w=v
t:if w&524288!=0{goto u
}
aa=int32(*_u8(a,uint32(h)))
if aa!=114{l=h
goto f
}
x=h+12
v:k= *_i32(a,uint32(x))
y= *_i32(a,uint32(k)+4)
if y&532480!=0{h=k
w=y
goto t
}
l=k
f:ab= *_i32(a,uint32(l)+8)
ac=int32(*_u8(a,uint32(ab)+4))
if ac!=0{i=f
goto c
}
goto s
u:Z= *_i32(a,uint32(h)+20)
x=Z+8
goto v
}
func Fn23789(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,G,H,c,s,I,J,h,K,L,N,O,l,t,P,u int64
var Q,b,R,d,n,S,T,v,g,U,V,W,X,i,f,w int32
var o,j,x,y,p,e,z,A,B,C,D,E,F,Y,Z,k int32
var aa,ab,ac int32
var q float64
_=X
r=0
Q= *_i32(a,uint32(l2))
b=Fn22979(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
d= *_i32(a,uint32(l2)+4)
n=int32(*_u16(a,uint32(d)+16))
if n&36!=0{goto e
}
if n&8!=0{goto f
}
if n&18==0{c=r
goto a
}
S= *_i32(a,uint32(d)+8)
if S==0{c=r
goto a
}
T=m.G0
v=16
g=T-v
m.G0=g
*_i64(a,uint32(g)+8)=0
U= *_i32(a,uint32(d)+8)
V= *_i32(a,uint32(d)+12)
W=int32(*_u8(a,uint32(d)+18))
X=Fn23037(m,U,g+8,V,W)
a=m.M
H= *_i64(a,uint32(g)+8)
m.G0=g+v
c=H
a:s= *_i64(a,uint32(b)+16)
if s==0{goto g
}
i= *_i32(a,uint32(b)+28)
f=base.I32_wrap_i64(c)
if i<=f{l=s
goto c
}
w= *_i32(a,uint32(b)+40)
o=(i-f)&3
if o!=0{goto h
}
p=f
i:if uint32(f-i)<=4294967292{goto j
}
k:O= *_i64(a,uint32(b)+16)
l=O
c:t=l+1
*_i64(a,uint32(b)+16)=t
E= *_i32(a,uint32(b)+24)
if E==0{goto d
}
F=int32(*_u8(a,uint32(b)+36))
if uint64(t)<=uint64(base.I64_extend_i32_s(E)*(base.I64_extend_i32_u(F)&255+1)){goto d
}
Y=F+1
*_u8(a,uint32(b)+36)=uint8(Y)
Z= *_i32(a,uint32(b)+40)
P= *_i64(a,uint32(Z))
u=base.I64_extend_i32_u(base.B2i32(P!=0))
k= *_i32(a,uint32(l0))
aa=int32(*_u8(a,uint32(k)+17))
if aa&144!=0{goto l
}
ac=4
*_u16(a,uint32(k)+16)=uint16(ac)
*_i64(a,uint32(k))=u
d:return
b:return
e:G= *_i64(a,uint32(d))
c=G
goto a
f:q= *_f64(a,uint32(d))
if base.F64_lt(q,float64(-9.223372036854775e+18))!=0{goto m
}
if base.F64_gt(q,float64(9.223372036854775e+18))!=0{goto n
}
c=base.I64_trunc_sat_f64_s(q)
goto a
m:c=int64(-9223372036854775807-1)
goto a
n:c=9223372036854775807
goto a
g:l=0
goto c
h:j=w+f<<3
x=o
o:I= *_i64(a,uint32(j))
*_i64(a,uint32(j))=I+1
y=x-1
if y!=0{j=j+8
x=y
goto o
}
p=f+o
goto i
j:e=w+p<<3
z=i-p
p:J= *_i64(a,uint32(e))
h=1
*_i64(a,uint32(e))=J+h
A=e+8
K= *_i64(a,uint32(A))
*_i64(a,uint32(A))=K+h
B=e+16
L= *_i64(a,uint32(B))
*_i64(a,uint32(B))=L+h
C=e+24
N= *_i64(a,uint32(C))
*_i64(a,uint32(C))=N+h
D=z-4
if D!=0{e=e+32
z=D
goto p
}
goto k
l:Fn22916(m,k,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
return
}
func Fn23858(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,G,H,r,b,I,J,K,s,L,N,i,t,d,j,u int32
var O,P,c,k,v,e,l,w,Q,R,n,x,f,o,y,S int32
var T,z,U,V,A,W,X,g,B,h,C,D,Y,Z,aa,ab int32
var ac,ad,p,E,F int32
_,_,_,_,_,_=G,J,L,U,W,ab
q= *_i32(a,uint32(l1)+12)
if q!=0{goto g
}
h:r= *_i32(a,uint32(l1)+28)
if r!=0{goto i
}
j:return
g:G=Fn23462(m,l0,q)
a=m.M
H=m.ExcPending
if H==0{goto h
}
a:return
i:b=r
k:I= *_i32(a,uint32(b)+8)
J=Fn23505(m,l0,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
s= *_i32(a,uint32(b)+16)
if s!=0{goto l
}
m:i= *_i32(a,uint32(b)+20)
if i==0{goto b
}
t= *_i32(a,uint32(i))
if t<=0{goto b
}
d=t
j=i+8
n:u= *_i32(a,uint32(j))
if u!=0{goto o
}
if d<2{goto b
}
p:d=d-1
j=j+16
goto n
l:L=Fn23462(m,l0,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto m
b:c= *_i32(a,uint32(b)+28)
if c==0{goto e
}
k= *_i32(a,uint32(c))
if k==0{goto c
}
v= *_i32(a,uint32(k))
if v<=0{goto c
}
e=v
l=k+8
q:w= *_i32(a,uint32(l))
if w!=0{goto r
}
if e<2{goto c
}
s:e=e-1
l=l+16
goto q
o:O=Fn23462(m,l0,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto b
}
if 1<d{goto p
}
goto b
e:g= *_i32(a,uint32(b)+12)
if g==0{goto f
}
B= *_i32(a,uint32(g))
if B<=0{goto f
}
h=g+52
C=0
D=B
t:Y=int32(*_u8(a,uint32(h-31)))
if Y&4!=0{goto u
}
p=D
v:E=C+1
if E<p{h=h+48
C=E
D=p
goto t
}
f:F= *_i32(a,uint32(b)+36)
if F!=0{b=F
goto k
}
goto j
c:n= *_i32(a,uint32(c)+8)
if n==0{goto d
}
x= *_i32(a,uint32(n))
if x<=0{goto d
}
f=x
o=n+8
w:y= *_i32(a,uint32(o))
if y!=0{goto x
}
if f<2{goto d
}
y:f=f-1
o=o+16
goto w
r:Q=Fn23462(m,l0,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto c
}
if 1<e{goto s
}
goto c
d:z= *_i32(a,uint32(c)+12)
if z!=0{goto z
}
A:A= *_i32(a,uint32(c)+4)
if A==0{goto e
}
W=Fn23462(m,l0,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto e
x:S=Fn23462(m,l0,y)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto d
}
if 1<f{goto y
}
goto d
z:U=Fn23462(m,l0,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto A
u:Z= *_i32(a,uint32(h))
aa= *_i32(a,uint32(Z))
ab=Fn23505(m,l0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(g))
p=ad
goto v
}
func Fn23968(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,u,v,b,n,o,w,x,y,z,A,B,p,C,D,E int32
var c,h,i,F,G,q,e,H,I,J,K,r,f,L,N,O int32
var P,Q,R,S,g,T,U,V,s,j,W,d,X,Y,Z,aa int32
var ab,ac,k int64
var l float64
_,_,_=x,D,K
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
b=v-16
m.G0=b
n=0
*_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b)+8)=n
if l3!=1{goto h
}
z= *_i32(a,uint32(l4))
A=Fn23035(m,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=1{goto i
}
c= *_i32(a,uint32(l4))
h=int32(*_u16(a,uint32(c)+16))
if h&36!=0{goto j
}
if h&8!=0{goto k
}
i=0
if h&18==i{f=i
goto d
}
F= *_i32(a,uint32(c)+8)
if F==0{f=i
goto d
}
G=m.G0
q=16
e=G-q
m.G0=e
*_i64(a,uint32(e)+8)=0
H= *_i32(a,uint32(c)+8)
I= *_i32(a,uint32(c)+12)
J=int32(*_u8(a,uint32(c)+18))
K=Fn23037(m,H,e+8,I,J)
a=m.M
ac= *_i64(a,uint32(e)+8)
m.G0=e+q
k=ac
e:r=base.I32_wrap_i64(k)
if r<0{goto f
}
f=r
d:L= *_i32(a,uint32(l0)+8)
N=m.T0[L].(func(*base.Module,int32)int32)(m,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if f<N{goto l
}
f: *_i32(a,uint32(l2)+20)=25
P= *_i32(a,uint32(l2))
Q=int32(*_u8(a,uint32(P)+16))
if Q&1==0{goto b
}
Fn22991(m,l2,8960921,-1,1,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+16
return
g:base.Wasm_trap_unreachable()
for{}
h:o=1
*_i32(a,uint32(l2)+20)=o
w= *_i32(a,uint32(l2))
x=Fn22917(m,w,9556435,-1,o,-1)
a=m.M
y=m.ExcPending
if y==0{goto b
}
a:return
i:p=1
*_i32(a,uint32(l2)+20)=p
C= *_i32(a,uint32(l2))
D=Fn22917(m,C,9556491,-1,p,-1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l:S= *_i32(a,uint32(l0)+88)
g=m.T0[S].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,f,b+12,b+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if g!=0{goto m
}
Y= *_i32(a,uint32(b)+12)
Z= *_i32(a,uint32(b)+8)
Fn22991(m,l2,Y,Z,1,-1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
j:ab= *_i64(a,uint32(c))
k=ab
goto e
k:l= *_f64(a,uint32(c))
if base.F64_lt(l,float64(-9.223372036854775e+18))!=0{f=0
goto d
}
if base.F64_gt(l,float64(9.223372036854775e+18))!=0{goto f
}
k=base.I64_trunc_sat_f64_s(l)
goto e
m: *_i32(a,uint32(l2)+20)=g
U= *_i32(a,uint32(l2))
V=int32(*_u8(a,uint32(U)+16))
if V&1==0{goto b
}
switch g-100{case 0:goto n
case 1:goto o
default:}
if g==516{d=9269090
goto c
}
s=8646069
j=g&255
if 28<uint32(j){d=s
goto c
}
if int32(1)<<(uint(j)%32)&21037060!=0{d=s
goto c
}
W= *_i32(a,uint32(j<<2)+uint32(_consts[119]))
d=W
c:Fn22991(m,l2,d,-1,1,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
o:d=8953956
goto c
n:d=8953370
goto c
}
func Fn24222(m*base.Module,l0 int32){a:=m.M
var k,l,n,o,f,g,p,q,r,s,c,h,i,b,d,t int32
var u,v,w,x,y,z,A,B,C,j,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,e,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=q,x,z,E,H,K,O,R,U,X,aa,ad,aj,al,at,av
k=m.G0
l=m.G4
if k-l<65536{goto b
}
n=m.G0
m.G0=n-32
o= *_i32(a,uint32(l0)+44)
f=o-1
*_i32(a,uint32(l0)+44)=f
if f==0{goto c
}
d:az=m.G0
m.G0=az+32
return
b:base.Wasm_trap_unreachable()
for{}
c:g=0
*_u8(a,uint32(l0)+24)=uint8(g)
p= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=g
q=Fn23062(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+60)
if s!=0{goto e
}
f:D= *_i32(a,uint32(l0)+76)
E=Fn22907(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+80)
H=Fn22907(m,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+84)
K=Fn22907(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+88)
O=Fn22907(m,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+92)
R=Fn22907(m,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+96)
U=Fn22907(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+100)
X=Fn22907(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+104)
aa=Fn22907(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+108)
ad=Fn22907(m,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e= *_i32(a,uint32(l0)+64)
if e!=0{goto g
}
h:ap= *(*int32)(unsafe.Add(a,_consts[120]))
if ap!=0{goto i
}
j:ax= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[ax].(func(*base.Module,int32))(m,l0)
a=m.M
ay=m.ExcPending
if ay==0{goto d
}
a:return
e:c=0
k:h=l0+112+c<<2
i= *_i32(a,uint32(h))
if i!=0{goto l
}
m:j=c+1
if j!=97{c=j
goto k
}
goto f
l:b=i
n:d= *_i32(a,uint32(b)+28)
t= *(*int32)(unsafe.Add(a,_consts[120]))
if t!=0{goto o
}
p:B= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(h))=d
if d!=0{b=d
goto n
}
goto m
o:u= *(*int32)(unsafe.Add(a,_consts[122]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=A-1
goto p
g:af= *(*int32)(unsafe.Add(a,_consts[120]))
if af!=0{goto q
}
r:an= *(*int32)(unsafe.Add(a,_consts[121]))
m.T0[an].(func(*base.Module,int32))(m,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto h
q:ag= *(*int32)(unsafe.Add(a,_consts[122]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=28166848
ak= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=ak-ah
al=28166884
am= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=am-1
goto r
i:aq= *(*int32)(unsafe.Add(a,_consts[122]))
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=28166848
au= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=au-ar
av=28166884
aw= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[124]))=aw-1
goto j
}
func Fn24260(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var y,z,A,b,f,i,B,l,n,C,D,E,F,o,G,H int32
var p,I,g,J,K,L,N,q,O,P,Q,h,R,S,T,U int32
var V,j,W,X,Y,k,Z,aa,r,ab,c,s,d,e,t int32
var u,v,w,x int64
_,_=G,X
y=m.G0
z=m.G4
if y-z<65536{goto f
}
A=m.G0
b=A-16
m.G0=b
f=0
if l2<4{o=0
goto d
}
i= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(b)+8)=i
if i!=0{goto g
}
l=0
h: *_i32(a,uint32(b)+12)=l
n=Fn23481(m,l0,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if 0<=n{o=n
goto d
}
D= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(b))=D
E=Fn22877(m,8626825,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l5))=E
t=1
i:m.G0=b+16
return t
f:base.Wasm_trap_unreachable()
for{}
d:G=Fn23079(m,l0,3,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p=Fn23075(m,l0,24594080)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if p!=0{d=f
e=p
goto b
}
g=7
J=Fn22857(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{d=f
e=g
goto b
}
L= *(*int32)(unsafe.Add(a,_consts[120]))
if L!=0{goto j
}
aa= *(*int32)(unsafe.Add(a,_consts[125]))
r=m.T0[aa].(func(*base.Module,int32)int32)(m,20)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if r==0{d=f
e=g
goto b
}
c=r
e:s=0
*_i32(a,uint32(c)+8)=s
*_i64(a,uint32(c))=0
*_i32(a,uint32(c)+16)=o
*_i32(a,uint32(c)+12)=l0
d=c
e=s
b: *_i32(a,uint32(l4))=d
t=e
goto i
g:B=Fn37997(m,i)
a=m.M
l=B&1073741823
goto h
a:return 0
j:N= *(*int32)(unsafe.Add(a,_consts[126]))
q=m.T0[N].(func(*base.Module,int32)int32)(m,20)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[127]))
if uint32(P)<=19{goto k
}
l:u= *(*int64)(unsafe.Add(a,_consts[128]))
if u<=0{goto c
}
v=base.I64_extend_i32_s(q)
w=int64(*(*uint32)(unsafe.Add(a,_consts[123])))
if u-v<=w{goto m
}
*(*int32)(unsafe.Add(a,_consts[129]))=0
c:Q= *(*int32)(unsafe.Add(a,_consts[125]))
h=m.T0[Q].(func(*base.Module,int32)int32)(m,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if h==0{d=f
e=g
goto b
}
S= *(*int32)(unsafe.Add(a,_consts[122]))
T=m.T0[S].(func(*base.Module,int32)int32)(m,h)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[123]))
j=T+V
*(*int32)(unsafe.Add(a,_consts[123]))=j
W= *(*int32)(unsafe.Add(a,_consts[130]))
if uint32(W)<uint32(j){goto n
}
o:X=28166884
Y= *(*int32)(unsafe.Add(a,_consts[124]))
k=Y+1
*(*int32)(unsafe.Add(a,_consts[124]))=k
Z= *(*int32)(unsafe.Add(a,_consts[131]))
if uint32(k)<=uint32(Z){c=h
goto e
}
*(*int32)(unsafe.Add(a,_consts[131]))=k
c=h
goto e
k: *(*int32)(unsafe.Add(a,_consts[127]))=20
goto l
m: *(*int32)(unsafe.Add(a,_consts[129]))=1
x= *(*int64)(unsafe.Add(a,_consts[132]))
if x==0{goto c
}
if w<x-v{goto c
}
d=f
e=g
goto b
n: *(*int32)(unsafe.Add(a,_consts[130]))=j
goto o
}
func Fn24410(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,t,u,b,v,e,h,w,i,x,y,z,A,B,C,j int32
var k,D,E,F,g,G,H,l,I,J,K,L,n,N,O,P int32
var f,o,p,q,Q,R,S,T,d,U,r,V,W,X,Y,Z int32
var c,aa,ab int32
var ac int64
_,_=D,Q
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
b=u-32
m.G0=b
Fn24753(m,l0,l1,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
e= *_i32(a,uint32(l1)+440)
if e&2097152==0{goto g
}
h:if l2!=0{goto i
}
j:if l0==0{goto b
}
H=int32(*_u8(a,uint32(l0)+1075))
if H&64==0{goto b
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto k
}
K= *(*int32)(unsafe.Add(a,_consts[133]))
if K<=0{goto b
}
l:L= *_i32(a,uint32(l1)+440)
ac= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+8)=ac
if L&4194304!=0{goto m
}
n=9606814
n: *_i32(a,uint32(b))=n
Fn24494(m,l0,9011000,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:Fn24300(m,l0,l1,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn24300(m,l0,l1,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f= *_i32(a,uint32(l0)+16)
if f==0{goto d
}
o= *_i32(a,uint32(f)+444)
if o==0{goto d
}
p=o-1
*_i32(a,uint32(f)+444)=p
if p!=0{goto d
}
*_i32(a,uint32(f)+8)=0
d: *_i32(a,uint32(l0)+16)=0
q= *_i32(a,uint32(l0)+20)
if q!=0{goto o
}
p:Fn25183(m,l0,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d= *_i32(a,uint32(l0)+20)
if d!=0{goto q
}
r:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:h= *_i32(a,uint32(l1)+36)
if h==0{g=e
goto e
}
w= *_i32(a,uint32(h)+4)
i= *_i32(a,uint32(w)+44)
if i==0{g=e
goto e
}
x=int32(*_u8(a,uint32(l0)+2166))
if x&2!=0{goto s
}
j=i
k=e
t:D=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,int32(uint32(k&524288)>>19))
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l1)+440)
g=F
e: *_i32(a,uint32(l1)+440)=g|2097152
goto h
s: *_i64(a,uint32(l0)+952)=2000
Fn24812(m,l0,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l1)+36)
A= *_i32(a,uint32(z)+4)
B= *_i32(a,uint32(A)+44)
C= *_i32(a,uint32(l1)+440)
j=B
k=C
goto t
i:Fn24409(m,l0,l1,b+31)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto j
k:I= *_i32(a,uint32(l)+4)
if I<=0{goto b
}
J= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<J{goto l
}
goto b
m:n=9844351
goto n
o:Q=Fn24775(m,q,l0,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn25191(m,l1,8559845)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto p
q:U=int32(*_u8(a,uint32(l0)+1075))
if U&64==0{c=d
goto c
}
r= *_i32(a,uint32(l0)+2064)
if r!=0{goto u
}
X= *(*int32)(unsafe.Add(a,_consts[133]))
if X<=0{c=d
goto c
}
v:Fn24494(m,l0,9071652,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+20)
c=Z
c:aa=int32(*_u16(a,uint32(c)+488))
ab=aa|4
*_u16(a,uint32(c)+488)=uint16(ab)
goto r
u:V= *_i32(a,uint32(r)+4)
if V<=0{c=d
goto c
}
W= *(*int32)(unsafe.Add(a,_consts[133]))
if 0<W{goto v
}
c=d
goto c
}
func Fn25206(m*base.Module)int32{a:=m.M
var k,s,t,u,b,v,w,x,y,z,d,A,B,l,n,C int32
var D,E,F,c,e,o,g,p,G,H,I,f,h,J,q,K int32
var L,N,i,j,r int32
var O int64
_,_,_,_=x,A,C,E
k=0
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
b=u-32
m.G0=b
v= *(*int32)(unsafe.Add(a,_consts[134]))
w= *_i32(a,uint32(v)+24)
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,28167472,80)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[135]))=28167472
*(*int32)(unsafe.Add(a,_consts[136]))=9412154
z=m.G0
d=z-16
m.G0=d
*_i32(a,uint32(d))=9425306
A=Fn24725(m,28167392,80,8609665,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=16
m.G0=d+l
*(*int32)(unsafe.Add(a,_consts[137]))=28167392
*(*int32)(unsafe.Add(a,_consts[138]))=16785409
n=1
*_i32(a,uint32(b)+24)=n
*_i32(a,uint32(b)+16)=n
*_i32(a,uint32(b)+20)=2
C=Fn24725(m,28167552,80,8444728,b+l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[139]))=28167552
*(*int32)(unsafe.Add(a,_consts[140]))=10600
*_i32(a,uint32(b))=1
*_i32(a,uint32(b)+4)=6
*_i32(a,uint32(b)+8)=0
E=Fn24725(m,28167632,80,8444744,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[141]))=28167632
O= *(*int64)(unsafe.Add(a,_consts[142]))
*(*int64)(unsafe.Add(a,_consts[143]))=O
c=24607192
e=k
o=9106544
g=k
d:p= *_i32(a,uint32(c-20))
if p!=0{goto e
}
f: *_i32(a,uint32(e<<2)+uint32(_consts[144]))=o
I= *_i32(a,uint32(c-16))
f=e+1
h=I|g
g:J= *_i32(a,uint32(c-12))
q= *_i32(a,uint32(c-8))
if q!=0{goto h
}
b: *_i32(a,uint32(f<<2)+uint32(_consts[144]))=J
N= *_i32(a,uint32(c-4))
i=f+1
j=N|h
i:r= *_i32(a,uint32(c))
if r!=0{c=c+24
e=i
o=r
g=j
goto d
}
*(*int32)(unsafe.Add(a,_consts[145]))=j
*_i32(a,uint32(i<<2)+uint32(_consts[144]))=0
m.G0=b+32
return 27921516
c:base.Wasm_trap_unreachable()
for{}
a:return 0
e:G=m.T0[p].(func(*base.Module,int32)int32)(m,27921516)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{f=e
h=g
goto g
}
goto f
h:K=m.T0[q].(func(*base.Module,int32)int32)(m,27921516)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{i=f
j=h
goto i
}
goto b
goto b
}
func Fn25796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,t,aE,c,e,Y,H,I,Z,u,aa,v,aF,d,ab,ac int32
var ad,J,K,ae,w,af,k,aG,f,ag,ah,L,N,ai,x,aj int32
var o,aH,b,ak,O,p,al,y,am,z,A,an,h,aI,aJ,ao int32
var B,P,C,Q,ap,aq,D,aK,q,l,ar,as,at,R,S,au int32
var E,av,n,aL,g,aw,ax,T,U,ay,F,az,r,aM,V,i int32
var aA,aB,W,X,aC,G,aD,s,aN,aO int32
j=l2
t=0
aE=m.G0
c=aE-240
m.G0=c
e=c+32
if e==t{d=t
goto r
}
Y=int32(*(*uint8)(unsafe.Add(a,_consts[146])))
if Y==0{v=t
goto k
}
H=9581512
I=t
Z=Y
s: *_u8(a,uint32(e+I))=uint8(Z)
u=I+1
aa=int32(*_u8(a,uint32(H)))
if aa==0{v=u
goto k
}
if uint32(u)<195{H=H+1
I=u
Z=aa
goto s
}
v=u
k:aF=0
*_u8(a,uint32(e+v))=uint8(aF)
d=v
r:ab=d+79
if e==0{f=d
goto l
}
if uint32(ab)<=uint32(d){f=d
goto l
}
if l1==0{k=d
goto a
}
ac=int32(*_u8(a,uint32(l1)))
if ac==0{k=d
goto a
}
ad=ab-1
if uint32(ad)<=uint32(d){k=d
goto a
}
J=l1+1
K=d
ae=ac
t: *_u8(a,uint32(e+K))=uint8(ae)
w=K+1
af=int32(*_u8(a,uint32(J)))
if af==0{k=w
goto a
}
if uint32(w)<uint32(ad){J=J+1
K=w
ae=af
goto t
}
k=w
a:aG=0
*_u8(a,uint32(e+k))=uint8(aG)
f=k
l:if e==0{b=f
goto m
}
if 196<=uint32(f){b=f
goto m
}
ag=int32(*(*uint8)(unsafe.Add(a,_consts[147])))
if ag==0{o=f
goto e
}
ah=195
if uint32(ah)<=uint32(f){o=f
goto e
}
L=9614762
N=f
ai=ag
u: *_u8(a,uint32(e+N))=uint8(ai)
x=N+1
aj=int32(*_u8(a,uint32(L)))
if aj==0{o=x
goto e
}
if uint32(x)<uint32(ah){L=L+1
N=x
ai=aj
goto u
}
o=x
e:aH=0
*_u8(a,uint32(e+o))=uint8(aH)
b=o
m:ak=32
O=c+ak
p=int32(uint32(j)>>24)
if p==ak{goto f
}
if 4294967285<uint32(p-58){goto f
}
if 4294967269<uint32(p-91){goto f
}
if uint32(p-123)<4294967270{goto b
}
f:al=int32(uint32(j)>>16)
y=al&255
if y==32{goto g
}
if 4294967285<uint32(y-58){goto g
}
if 4294967269<uint32(y-91){goto g
}
if uint32(y-123)<4294967270{goto b
}
g:am=int32(uint32(j)>>8)
z=am&255
if z==32{goto h
}
if 4294967285<uint32(z-58){goto h
}
if 4294967269<uint32(z-91){goto h
}
if uint32(z-123)<4294967270{goto b
}
h:A=j&255
if A==32{goto i
}
if 4294967285<uint32(A-58){goto i
}
if 4294967269<uint32(A-91){goto i
}
if uint32(A-123)<4294967270{goto b
}
i:an=32
h=c+an+b
aI=14887
*_u16(a,uint32(h)+5)=uint16(aI)
*_u8(a,uint32(h)+4)=uint8(j)
*_u8(a,uint32(h)+3)=uint8(am)
*_u8(a,uint32(h)+2)=uint8(al)
*_u8(a,uint32(h)+1)=uint8(p)
aJ=39
*_u8(a,uint32(h))=uint8(aJ)
*_u8(a,uint32(h+7))=uint8(an)
i=b+8
v:if O==0{goto n
}
if 196<=uint32(i){goto n
}
if l3==0{s=i
goto c
}
aA=int32(*_u8(a,uint32(l3)))
if aA==0{s=i
goto c
}
aB=195
if uint32(aB)<=uint32(i){s=i
goto c
}
W=l3+1
X=i
aC=aA
w: *_u8(a,uint32(O+X))=uint8(aC)
G=X+1
aD=int32(*_u8(a,uint32(W)))
if aD==0{s=G
goto c
}
if uint32(G)<uint32(aB){W=W+1
X=G
aC=aD
goto w
}
s=G
c:aN=0
*_u8(a,uint32(O+s))=uint8(aN)
n:Fn25816(m,l0,c+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto x
}
m.G0=c+240
return
b:ao=0
B=c+23
*_u8(a,uint32(B))=uint8(ao)
if uint32(B)<=uint32(c){q=B
goto o
}
P=B
C=j
Q=ao
y:ap=0
if base.B2i32(C==ap)&base.B2i32(ap<Q)!=0{q=P
goto o
}
aq=1
D=P-aq
aK=int32(*_u8(a,uint32(C&15)+uint32(_consts[148])))
*_u8(a,uint32(D))=uint8(aK)
if uint32(c)<uint32(D){P=D
C=int32(uint32(C)>>4)
Q=Q+aq
goto y
}
q=D
o:l=c+32
ar=196
if l==0{g=b
goto p
}
if uint32(ar)<=uint32(b){g=b
goto p
}
if q==0{n=b
goto d
}
as=int32(*_u8(a,uint32(q)))
if as==0{n=b
goto d
}
at=195
if uint32(at)<=uint32(b){n=b
goto d
}
R=q+1
S=b
au=as
z: *_u8(a,uint32(l+S))=uint8(au)
E=S+1
av=int32(*_u8(a,uint32(R)))
if av==0{n=E
goto d
}
if uint32(E)<uint32(at){R=R+1
S=E
au=av
goto z
}
n=E
d:aL=0
*_u8(a,uint32(l+n))=uint8(aL)
g=n
p:if l==0{V=g
goto q
}
if uint32(ar)<=uint32(g){V=g
goto q
}
aw=int32(*(*uint8)(unsafe.Add(a,_consts[149])))
if aw==0{r=g
goto j
}
ax=195
if uint32(ax)<=uint32(g){r=g
goto j
}
T=9613649
U=g
ay=aw
A: *_u8(a,uint32(l+U))=uint8(ay)
F=U+1
az=int32(*_u8(a,uint32(T)))
if az==0{r=F
goto j
}
if uint32(F)<uint32(ax){T=T+1
U=F
ay=az
goto A
}
r=F
j:aM=0
*_u8(a,uint32(l+r))=uint8(aM)
V=r
q:i=V
goto v
x:return
}
func Fn25831(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,i,g,T,j,k,u,v,U,l,n,w,o,x,y,V int32
var p,W,X,Y,z,Z,A,d,c,B,aa,ab,ac,C,D,E int32
var F,G,H,e,ad,ae,af,q,ag,ah,ai,aj,I,ak,J,r int32
var h,al,am,an,K,s,ao,L,N,O,P,Q,R,f,ap,aq int32
var ar,t,as,at,S,au,av int32
_,_=ag,as
if l0==0{goto c
}
if l1==0{goto c
}
b=int32(*_u8(a,uint32(l0)+445))
if 7<uint32(b){goto d
}
*_i32(a,uint32(l0)+832)=17
i=l1+32
g=8-b
Fn25836(m,l0,i+b,g)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
j=8
*_u8(a,uint32(l0)+445)=uint8(j)
if uint32(j)<uint32(g){k=j
goto e
}
if g!=0{k=g
goto e
}
l= -1
f:if l!=0{goto k
}
if 2<uint32(b){goto d
}
X= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=X|4096
d:z=Fn25844(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
A= *_i32(a,uint32(l0)+388)
if A!=1229209940{goto l
}
r=z
m:h= *_i32(a,uint32(l0)+216)
if h&1==0{goto n
}
if h&2==0{goto o
}
p:if h&8!=0{goto q
}
K=h
r: *_i32(a,uint32(l0)+216)=K|4
s=1229209940
ao=m.G0
L=16
N=ao-L
O=8
*_i32(a,uint32(N)+11)=int32(uint32((s^base.I32_rotr(s,L))&-16711936)>>(uint(O)%32))^base.I32_rotr(s,O)
if l0==0{goto g
}
P= *_i32(a,uint32(l0)+724)
if P==0{goto g
}
Q= *_i32(a,uint32(l0)+728)
R=5
f=Q+P*R-R
s:ap= *_i32(a,uint32(N)+11)
aq= *_i32(a,uint32(f))
if ap==aq{goto t
}
if uint32(Q)<uint32(f){f=f-5
goto s
}
g:t=0
u:if t!=0{goto v
}
S=r
w: *_i32(a,uint32(l0)+412)=S
c:return
x:Fn25812(m,l0,9198035)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:Fn25812(m,l0,9198010)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
y:Fn25806(m,l0,8947260)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:if 7<uint32(b){goto z
}
u=8
if uint32(u)<uint32(b+k){goto A
}
v=k
B:U=Fn37983(m,i+b,b+24778200,v)
a=m.M
l=U
goto f
z:l= -1
goto f
A:v=u-b
goto B
k:if uint32(b)<=3{goto C
}
D:Fn25806(m,l0,8740223)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:n=4-b
w=8
if uint32(w)<uint32(n){o=w
goto h
}
if n!=0{o=n
goto h
}
p= -1
i:if p!=0{goto y
}
goto D
h:if 7<uint32(b){goto E
}
x=8
if uint32(x)<uint32(b+o){goto F
}
y=o
G:V=Fn37983(m,i+b,b+24778200,y)
a=m.M
p=V
goto i
E:p= -1
goto i
F:y=x-b
goto G
l:d=z
c=A
H:B= *_i32(a,uint32(l0)+216)
if B&4!=0{goto I
}
J:if c!=1229278788{goto K
}
Fn25849(m,l0,l1,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:I=Fn25844(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
J= *_i32(a,uint32(l0)+388)
if J!=1229209940{d=I
c=J
goto H
}
r=I
goto m
I: *_i32(a,uint32(l0)+216)=B|8200
goto J
L:ac=m.G0
C=16
D=ac-C
E=8
*_i32(a,uint32(D)+11)=int32(uint32((c^base.I32_rotr(c,C))&-16711936)>>(uint(E)%32))^base.I32_rotr(c,E)
if l0==0{goto j
}
F= *_i32(a,uint32(l0)+724)
if F==0{goto j
}
G= *_i32(a,uint32(l0)+728)
H=5
e=G+F*H-H
M:ad= *_i32(a,uint32(D)+11)
ae= *_i32(a,uint32(e))
if ad==ae{goto N
}
if uint32(G)<uint32(e){e=e-5
goto M
}
j:q=0
O:if q!=0{goto P
}
Fn25849(m,l0,l1,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
K:if c!=1229472850{goto L
}
Fn25849(m,l0,l1,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
N:af=int32(*_u8(a,uint32(e+4)))
q=af
goto O
P:ag=Fn25847(m,l0,l1,d,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if c!=1347179589{goto b
}
ai= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=ai|2
goto b
o:al=int32(*_u8(a,uint32(l0)+439))
if al==3{goto x
}
goto p
q:Fn25816(m,l0,9003337)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+216)
K=an
goto r
t:ar=int32(*_u8(a,uint32(f+4)))
t=ar
goto u
v:as=Fn25847(m,l0,l1,r,t)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
S=0
goto w
}
func Fn26048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var da,c,db,aK,aL,aM,dc,aN,aO,B,aP,dd,aQ,ad,aR,de int32
var df,dg,dh,di,h,dj,aS,aT,C,aU,dk,aV,ae,aW,dl,dm int32
var dn,do,dp,i,dq,aX,aY,D,aZ,dr,a0,af,a1,ds,dt,du int32
var dv,dw,j,dx,a2,a3,E,a4,dy,a5,ag,a6,dz,dA,dB,dC int32
var dD,k,dE,a7,a8,F,a9,dF,ba,ah,bb,dG,dH,dI,dJ,dK int32
var l,dL,bc,bd,G,be,dM,bf,ai,bg,dN,dO,dP,dQ,dR,n int32
var dS,bh,bi,H,bj,dT,bk,aj,bl,dU,dV,dW,dX,dY,o,dZ int32
var bm,bn,I,bo,d0,bp,ak,bq,d1,d2,d3,d4,d5,p,br,d6 int32
var bs,d7,d8,d9,J,K,bt,ea,q,bu,eb,ec,ed,ee,ef,eg int32
var bv,bw,r,bx,by,eh,ei,bz,ej,bA,al,bB,s,L,ek,bC int32
var bD,bE,el,N,am,d,bF,an,em,bG,bH,ao,bI,en,eo,bJ int32
var bK,ep,eq,er,bL,es,ap,bM,bN,O,bO,et,eu,bP,ev,bQ int32
var aq,bR,ew,bS,bT,bU,t,ex,bV,bW,ey,P,ar,e,bX,as int32
var ez,bY,bZ,at,b0,eA,eB,b1,b2,eC,eD,eE,b3,eF,au,b4 int32
var b5,Q,b6,eG,eH,b7,eI,b8,av,b9,eJ,ca,cb,cc,R,aw int32
var cd,eK,ce,eL,eM,eN,S,T,cf,eO,u,cg,eP,eQ,eR,eS int32
var eT,eU,ch,ci,v,cj,ck,eV,eW,cl,eX,cm,ax,cn,w,U int32
var eY,co,cp,cq,eZ,V,ay,f,cr,az,e0,cs,ct,aA,cu,e1 int32
var e2,cv,cw,e3,e4,e5,cx,e6,aB,cy,cz,W,cA,e7,e8,cB int32
var e9,cC,aC,cD,fa,cE,cF,cG,x,fb,cH,cI,fc,X,aD,g int32
var cJ,aE,fd,cK,cL,aF,cM,fe,ff,cN,cO,fg,fh,fi,cP,fj int32
var aG,cQ,cR,Y,cS,fk,fl,cT,fm,cU,aH,cV,fn,cW,cX,cY int32
var Z,aI,cZ,fo,c0,fp,fq,fr,aa,ab,c1,fs,y,c2,ft,fu int32
var fv,fw,fx,fy,c3,c4,z,c5,c6,fz,fA,c7,fB,c8,aJ,c9 int32
var A,ac,b int32
da=m.G0
c=da-16
m.G0=c
db=int32(*_u8(a,uint32(l2)+88))
if db&2!=0{goto w
}
x:ek=int32(*_u8(a,uint32(l2)+88))
if ek&4!=0{goto y
}
z:eY=int32(*_u8(a,uint32(l2)+88))
if eY&8!=0{goto A
}
B:b=0
a:m.G0=c+16
return b
w:if l4!=0{goto C
}
D:aL=0
aM=Fn26018(m,l0,8695533,aL,-1,aL,c+12)
a=m.M
if aM!=0{b=aM
goto a
}
dc= *_i32(a,uint32(l2)+100)
aN=26
aO= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(aO){h=aN
goto e
}
B=aO+4
aP= *_i32(a,uint32(l0))
dd= *_i32(a,uint32(aP)+4)
if uint32(dd)<uint32(B){goto E
}
F:de=Fn2322(m,dc)
a=m.M
df= *_i32(a,uint32(l0))
dg= *_i32(a,uint32(df))
dh= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dg+dh))=de
di= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=di+4
h=0
e:if h!=0{b=h
goto a
}
dj= *_i32(a,uint32(l2)+104)
aS=26
aT= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(aT){i=aS
goto f
}
C=aT+4
aU= *_i32(a,uint32(l0))
dk= *_i32(a,uint32(aU)+4)
if uint32(dk)<uint32(C){goto G
}
H:dl=Fn2322(m,dj)
a=m.M
dm= *_i32(a,uint32(l0))
dn= *_i32(a,uint32(dm))
do= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dn+do))=dl
dp= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dp+4
i=0
f:if i!=0{b=i
goto a
}
dq= *_i32(a,uint32(l2)+108)
aX=26
aY= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(aY){j=aX
goto g
}
D=aY+4
aZ= *_i32(a,uint32(l0))
dr= *_i32(a,uint32(aZ)+4)
if uint32(dr)<uint32(D){goto I
}
J:ds=Fn2322(m,dq)
a=m.M
dt= *_i32(a,uint32(l0))
du= *_i32(a,uint32(dt))
dv= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(du+dv))=ds
dw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dw+4
j=0
g:if j!=0{b=j
goto a
}
dx= *_i32(a,uint32(l2)+112)
a2=26
a3= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(a3){k=a2
goto h
}
E=a3+4
a4= *_i32(a,uint32(l0))
dy= *_i32(a,uint32(a4)+4)
if uint32(dy)<uint32(E){goto K
}
L:dz=Fn2322(m,dx)
a=m.M
dA= *_i32(a,uint32(l0))
dB= *_i32(a,uint32(dA))
dC= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dB+dC))=dz
dD= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dD+4
k=0
h:if k!=0{b=k
goto a
}
dE= *_i32(a,uint32(l2)+116)
a7=26
a8= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(a8){l=a7
goto i
}
F=a8+4
a9= *_i32(a,uint32(l0))
dF= *_i32(a,uint32(a9)+4)
if uint32(dF)<uint32(F){goto M
}
N:dG=Fn2322(m,dE)
a=m.M
dH= *_i32(a,uint32(l0))
dI= *_i32(a,uint32(dH))
dJ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dI+dJ))=dG
dK= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dK+4
l=0
i:if l!=0{b=l
goto a
}
dL= *_i32(a,uint32(l2)+120)
bc=26
bd= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(bd){n=bc
goto j
}
G=bd+4
be= *_i32(a,uint32(l0))
dM= *_i32(a,uint32(be)+4)
if uint32(dM)<uint32(G){goto O
}
P:dN=Fn2322(m,dL)
a=m.M
dO= *_i32(a,uint32(l0))
dP= *_i32(a,uint32(dO))
dQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dP+dQ))=dN
dR= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dR+4
n=0
j:if n!=0{b=n
goto a
}
dS= *_i32(a,uint32(l2)+124)
bh=26
bi= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(bi){o=bh
goto k
}
H=bi+4
bj= *_i32(a,uint32(l0))
dT= *_i32(a,uint32(bj)+4)
if uint32(dT)<uint32(H){goto Q
}
R:dU=Fn2322(m,dS)
a=m.M
dV= *_i32(a,uint32(l0))
dW= *_i32(a,uint32(dV))
dX= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dW+dX))=dU
dY= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=dY+4
o=0
k:if o!=0{b=o
goto a
}
dZ= *_i32(a,uint32(l2)+128)
bm=26
bn= *_i32(a,uint32(l0)+4)
if 4294967291<uint32(bn){p=bm
goto l
}
I=bn+4
bo= *_i32(a,uint32(l0))
d0= *_i32(a,uint32(bo)+4)
if uint32(d0)<uint32(I){goto S
}
T:d1=Fn2322(m,dZ)
a=m.M
d2= *_i32(a,uint32(l0))
d3= *_i32(a,uint32(d2))
d4= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d3+d4))=d1
d5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d5+4
p=0
l:if p!=0{b=p
goto a
}
br= *_i32(a,uint32(c)+12)
d6= *_i32(a,uint32(l0)+4)
bs=d6-br
if 8<=uint32(bs){goto U
}
J=29
V:if l4==0{L=J
goto q
}
if J!=0{L=J
goto q
}
K= *_i32(a,uint32(l4+16)+4)
bt= *_i32(a,uint32(l4)+8)
if bt!=0{goto W
}
X:r=Fn26029(m,l4)
a=m.M
if r==0{goto Y
}
bx=int32(*_u8(a,uint32(l4)+36))
if 126<uint32(bx){goto Z
}
*_i32(a,uint32(r)+8)=K
by=bx+1
*_u8(a,uint32(r))=uint8(by)
*_u8(a,uint32(l4)+36)=uint8(by)
eh= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(r)+4)=eh
ei= *_i32(a,uint32(l4)+28)
bz=Fn26017(m,l1,ei,K)
a=m.M
if bz!=0{bB=bz
goto aa
}
ej=int32(*_u8(a,uint32(r)))
bA=ej
ab:al=Fn26029(m,l3)
a=m.M
if al==0{goto ac
}
*_i32(a,uint32(al)+4)=1
*_u8(a,uint32(al))=uint8(bA)
bB=0
aa:s=bB
b:L=s
q:if L!=0{b=L
goto a
}
goto x
C:aK=l4+16
*_i64(a,uint32(aK)+4)=0
*_i32(a,uint32(aK))=l4+28
goto D
E:aQ=B&1048575
if aQ!=0{goto ad
}
ad=0
ae:if uint32(ad^-1)<uint32(B){h=aN
goto e
}
aR=Fn25954(m,aP,B+ad)
a=m.M
if aR!=0{h=aR
goto e
}
goto F
ad:ad=1048576-aQ
goto ae
G:aV=C&1048575
if aV!=0{goto af
}
ae=0
ag:if uint32(ae^-1)<uint32(C){i=aS
goto f
}
aW=Fn25954(m,aU,C+ae)
a=m.M
if aW!=0{i=aW
goto f
}
goto H
af:ae=1048576-aV
goto ag
I:a0=D&1048575
if a0!=0{goto ah
}
af=0
ai:if uint32(af^-1)<uint32(D){j=aX
goto g
}
a1=Fn25954(m,aZ,D+af)
a=m.M
if a1!=0{j=a1
goto g
}
goto J
ah:af=1048576-a0
goto ai
K:a5=E&1048575
if a5!=0{goto aj
}
ag=0
ak:if uint32(ag^-1)<uint32(E){k=a2
goto h
}
a6=Fn25954(m,a4,E+ag)
a=m.M
if a6!=0{k=a6
goto h
}
goto L
aj:ag=1048576-a5
goto ak
M:ba=F&1048575
if ba!=0{goto al
}
ah=0
am:if uint32(ah^-1)<uint32(F){l=a7
goto i
}
bb=Fn25954(m,a9,F+ah)
a=m.M
if bb!=0{l=bb
goto i
}
goto N
al:ah=1048576-ba
goto am
O:bf=G&1048575
if bf!=0{goto an
}
ai=0
ao:if uint32(ai^-1)<uint32(G){n=bc
goto j
}
bg=Fn25954(m,be,G+ai)
a=m.M
if bg!=0{n=bg
goto j
}
goto P
an:ai=1048576-bf
goto ao
Q:bk=H&1048575
if bk!=0{goto ap
}
aj=0
aq:if uint32(aj^-1)<uint32(H){o=bh
goto k
}
bl=Fn25954(m,bj,H+aj)
a=m.M
if bl!=0{o=bl
goto k
}
goto R
ap:aj=1048576-bk
goto aq
S:bp=I&1048575
if bp!=0{goto ar
}
ak=0
as:if uint32(ak^-1)<uint32(I){p=bm
goto l
}
bq=Fn25954(m,bo,I+ak)
a=m.M
if bq!=0{p=bq
goto l
}
goto T
ar:ak=1048576-bp
goto as
U:d7=Fn2322(m,bs)
a=m.M
d8= *_i32(a,uint32(l0))
d9= *_i32(a,uint32(d8))
*_i32(a,uint32(d9+br))=d7
J=0
goto V
W:ea= *_i32(a,uint32(l4))
q=ea
bu=bt
at:eb= *_i32(a,uint32(q+8))
if eb!=K{goto r
}
ec= *_i32(a,uint32(l1))
ed= *_i32(a,uint32(ec))
ee= *_i32(a,uint32(q+4))
ef= *_i32(a,uint32(l4)+28)
eg=Fn37983(m,ed+ee,ef,K)
a=m.M
if eg!=0{goto r
}
bv=int32(*_u8(a,uint32(q)))
if bv!=0{bA=bv
goto ab
}
s=29
goto b
r:bw=bu-1
if bw!=0{q=q+12
bu=bw
goto at
}
goto X
Y:s=26
goto b
Z:s=24
goto b
ac:s=26
goto b
y:if l4!=0{goto au
}
av:bD=0
bE=Fn26018(m,l0,8475656,bD,-1,bD,c+8)
a=m.M
if bE!=0{b=bE
goto a
}
el= *_i32(a,uint32(l0)+8)
N=6
am=el
aw:d= *_i32(a,uint32(l0)+4)
if am==0{goto ax
}
ap=am
bM=d
ay:bN=8-ap
if uint32(N)<uint32(bN){goto az
}
O=bN
aA:bO=O+ap
*_i32(a,uint32(l0)+8)=bO
et= *_i32(a,uint32(l0))
eu= *_i32(a,uint32(et))
bP=eu+bM-1
ev=int32(*_u8(a,uint32(bP)))
bQ= -1
aq=N-O
bR=8
ew=int32(int64(ev)|int64(int32(int64(bQ<<(uint(O)%32))^int64(bQ))&int32(base.Ui32(int32(0))>>(uint(aq)%32))<<(uint(bR-bO)%32)))
*_u8(a,uint32(bP))=uint8(ew)
bS= *_i32(a,uint32(l0)+8)
if bS==bR{goto aB
}
bU=bS
aC:if aq!=0{N=aq
am=bU
goto aw
}
t=0
m:if t!=0{b=t
goto a
}
ex=int32(*_u8(a,uint32(l2)+132))
bV=ex&3
bW=2
if int32(uint32(bV)>>(uint(bW)%32))==0{goto aD
}
aw=24
aE:if aw!=0{b=aw
goto a
}
cd= *_i32(a,uint32(c)+8)
eK= *_i32(a,uint32(l0)+4)
ce=eK-cd
if 8<=uint32(ce){goto aF
}
S=29
aG:if l4==0{U=S
goto s
}
if S!=0{U=S
goto s
}
T= *_i32(a,uint32(l4+16)+4)
cf= *_i32(a,uint32(l4)+8)
if cf!=0{goto aH
}
aI:v=Fn26029(m,l4)
a=m.M
if v==0{goto aJ
}
cj=int32(*_u8(a,uint32(l4)+36))
if 126<uint32(cj){goto aK
}
*_i32(a,uint32(v)+8)=T
ck=cj+1
*_u8(a,uint32(v))=uint8(ck)
*_u8(a,uint32(l4)+36)=uint8(ck)
eV= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(v)+4)=eV
eW= *_i32(a,uint32(l4)+28)
cl=Fn26017(m,l1,eW,T)
a=m.M
if cl!=0{cn=cl
goto aL
}
eX=int32(*_u8(a,uint32(v)))
cm=eX
aM:ax=Fn26029(m,l3)
a=m.M
if ax==0{goto aN
}
*_i32(a,uint32(ax)+4)=1
*_u8(a,uint32(ax))=uint8(cm)
cn=0
aL:w=cn
c:U=w
s:if U!=0{b=U
goto a
}
goto z
au:bC=l4+16
*_i64(a,uint32(bC)+4)=0
*_i32(a,uint32(bC))=l4+28
goto av
ax:bF=26
if d== -1{t=bF
goto m
}
an= *_i32(a,uint32(l0))
em= *_i32(a,uint32(an)+4)
if uint32(em)<=uint32(d){goto aO
}
bJ=an
bK=d
aP:ep= *_i32(a,uint32(bJ))
eq=0
*_u8(a,uint32(ep+bK))=uint8(eq)
er= *_i32(a,uint32(l0)+4)
bL=er+1
*_i32(a,uint32(l0)+4)=bL
es= *_i32(a,uint32(l0)+8)
ap=es
bM=bL
goto ay
aO:bG=d+1
bH=bG&1048575
if bH!=0{goto aQ
}
ao=0
aR:if uint32(ao^-1)<=uint32(d){t=bF
goto m
}
bI=Fn25954(m,an,ao+bG)
a=m.M
if bI!=0{t=bI
goto m
}
en= *_i32(a,uint32(l0)+4)
eo= *_i32(a,uint32(l0))
bJ=eo
bK=en
goto aP
aQ:ao=1048576-bH
goto aR
az:O=N
goto aA
aB:bT=0
*_i32(a,uint32(l0)+8)=bT
bU=bT
goto aC
aD:ey= *_i32(a,uint32(l0)+8)
P=bW
ar=ey
aS:e= *_i32(a,uint32(l0)+4)
if ar==0{goto aT
}
au=ar
b4=e
aU:b5=8-au
if uint32(P)<uint32(b5){goto aV
}
Q=b5
aW:b6=Q+au
*_i32(a,uint32(l0)+8)=b6
eG= *_i32(a,uint32(l0))
eH= *_i32(a,uint32(eG))
b7=eH+b4-1
eI=int32(*_u8(a,uint32(b7)))
b8= -1
av=P-Q
b9=8
eJ=int32(int64(eI)|int64(int32(int64(b8<<(uint(Q)%32))^int64(b8))&int32(uint32(bV)>>(uint(av)%32))<<(uint(b9-b6)%32)))
*_u8(a,uint32(b7))=uint8(eJ)
ca= *_i32(a,uint32(l0)+8)
if ca==b9{goto aX
}
cc=ca
aY:if av!=0{P=av
ar=cc
goto aS
}
R=0
n:aw=R
goto aE
aT:bX=26
if e== -1{R=bX
goto n
}
as= *_i32(a,uint32(l0))
ez= *_i32(a,uint32(as)+4)
if uint32(ez)<=uint32(e){goto aZ
}
b1=as
b2=e
a0:eC= *_i32(a,uint32(b1))
eD=0
*_u8(a,uint32(eC+b2))=uint8(eD)
eE= *_i32(a,uint32(l0)+4)
b3=eE+1
*_i32(a,uint32(l0)+4)=b3
eF= *_i32(a,uint32(l0)+8)
au=eF
b4=b3
goto aU
aZ:bY=e+1
bZ=bY&1048575
if bZ!=0{goto a1
}
at=0
a2:if uint32(at^-1)<=uint32(e){R=bX
goto n
}
b0=Fn25954(m,as,at+bY)
a=m.M
if b0!=0{R=b0
goto n
}
eA= *_i32(a,uint32(l0)+4)
eB= *_i32(a,uint32(l0))
b1=eB
b2=eA
goto a0
a1:at=1048576-bZ
goto a2
aV:Q=P
goto aW
aX:cb=0
*_i32(a,uint32(l0)+8)=cb
cc=cb
goto aY
aF:eL=Fn2322(m,ce)
a=m.M
eM= *_i32(a,uint32(l0))
eN= *_i32(a,uint32(eM))
*_i32(a,uint32(eN+cd))=eL
S=0
goto aG
aH:eO= *_i32(a,uint32(l4))
u=eO
cg=cf
a3:eP= *_i32(a,uint32(u+8))
if eP!=T{goto t
}
eQ= *_i32(a,uint32(l1))
eR= *_i32(a,uint32(eQ))
eS= *_i32(a,uint32(u+4))
eT= *_i32(a,uint32(l4)+28)
eU=Fn37983(m,eR+eS,eT,T)
a=m.M
if eU!=0{goto t
}
ch=int32(*_u8(a,uint32(u)))
if ch!=0{cm=ch
goto aM
}
w=29
goto c
t:ci=cg-1
if ci!=0{u=u+12
cg=ci
goto a3
}
goto aI
aJ:w=26
goto c
aK:w=24
goto c
aN:w=26
goto c
A:if l4!=0{goto a4
}
a5:cp=0
cq=Fn26018(m,l0,8651475,cp,-1,cp,c+4)
a=m.M
if cq!=0{b=cq
goto a
}
eZ= *_i32(a,uint32(l0)+8)
V=7
ay=eZ
a6:f= *_i32(a,uint32(l0)+4)
if ay==0{goto a7
}
aB=ay
cy=f
a8:cz=8-aB
if uint32(V)<uint32(cz){goto a9
}
W=cz
ba:cA=W+aB
*_i32(a,uint32(l0)+8)=cA
e7= *_i32(a,uint32(l0))
e8= *_i32(a,uint32(e7))
cB=e8+cy-1
e9=int32(*_u8(a,uint32(cB)))
cC= -1
aC=V-W
cD=8
fa=int32(int64(e9)|int64(int32(int64(cC<<(uint(W)%32))^int64(cC))&int32(base.Ui32(int32(0))>>(uint(aC)%32))<<(uint(cD-cA)%32)))
*_u8(a,uint32(cB))=uint8(fa)
cE= *_i32(a,uint32(l0)+8)
if cE==cD{goto bb
}
cG=cE
bc:if aC!=0{V=aC
ay=cG
goto a6
}
x=0
o:if x!=0{b=x
goto a
}
fb=int32(*_u8(a,uint32(l2)+133))
cH=base.B2i32(fb!=0)
cI=1
if int32(uint32(cH)>>(uint(cI)%32))==0{goto bd
}
aI=24
be:if aI!=0{b=aI
goto a
}
cZ= *_i32(a,uint32(c)+4)
fo= *_i32(a,uint32(l0)+4)
c0=fo-cZ
if 8<=uint32(c0){goto bf
}
aa=29
bg:if l4==0{ac=aa
goto u
}
if aa!=0{ac=aa
goto u
}
ab= *_i32(a,uint32(l4+16)+4)
c1= *_i32(a,uint32(l4)+8)
if c1!=0{goto bh
}
bi:z=Fn26029(m,l4)
a=m.M
if z==0{goto bj
}
c5=int32(*_u8(a,uint32(l4)+36))
if 126<uint32(c5){goto bk
}
*_i32(a,uint32(z)+8)=ab
c6=c5+1
*_u8(a,uint32(z))=uint8(c6)
*_u8(a,uint32(l4)+36)=uint8(c6)
fz= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(z)+4)=fz
fA= *_i32(a,uint32(l4)+28)
c7=Fn26017(m,l1,fA,ab)
a=m.M
if c7!=0{c9=c7
goto bl
}
fB=int32(*_u8(a,uint32(z)))
c8=fB
bm:aJ=Fn26029(m,l3)
a=m.M
if aJ==0{goto bn
}
*_i32(a,uint32(aJ)+4)=1
*_u8(a,uint32(aJ))=uint8(c8)
c9=0
bl:A=c9
d:ac=A
u:if ac!=0{b=ac
goto a
}
goto B
a4:co=l4+16
*_i64(a,uint32(co)+4)=0
*_i32(a,uint32(co))=l4+28
goto a5
a7:cr=26
if f== -1{x=cr
goto o
}
az= *_i32(a,uint32(l0))
e0= *_i32(a,uint32(az)+4)
if uint32(e0)<=uint32(f){goto bo
}
cv=az
cw=f
bp:e3= *_i32(a,uint32(cv))
e4=0
*_u8(a,uint32(e3+cw))=uint8(e4)
e5= *_i32(a,uint32(l0)+4)
cx=e5+1
*_i32(a,uint32(l0)+4)=cx
e6= *_i32(a,uint32(l0)+8)
aB=e6
cy=cx
goto a8
bo:cs=f+1
ct=cs&1048575
if ct!=0{goto bq
}
aA=0
br:if uint32(aA^-1)<=uint32(f){x=cr
goto o
}
cu=Fn25954(m,az,aA+cs)
a=m.M
if cu!=0{x=cu
goto o
}
e1= *_i32(a,uint32(l0)+4)
e2= *_i32(a,uint32(l0))
cv=e2
cw=e1
goto bp
bq:aA=1048576-ct
goto br
a9:W=V
goto ba
bb:cF=0
*_i32(a,uint32(l0)+8)=cF
cG=cF
goto bc
bd:fc= *_i32(a,uint32(l0)+8)
X=cI
aD=fc
bs:g= *_i32(a,uint32(l0)+4)
if aD==0{goto bt
}
aG=aD
cQ=g
bu:cR=8-aG
if uint32(X)<uint32(cR){goto bv
}
Y=cR
bw:cS=Y+aG
*_i32(a,uint32(l0)+8)=cS
fk= *_i32(a,uint32(l0))
fl= *_i32(a,uint32(fk))
cT=fl+cQ-1
fm=int32(*_u8(a,uint32(cT)))
cU= -1
aH=X-Y
cV=8
fn=int32(int64(fm)|int64(int32(int64(cU<<(uint(Y)%32))^int64(cU))&int32(uint32(cH)>>(uint(aH)%32))<<(uint(cV-cS)%32)))
*_u8(a,uint32(cT))=uint8(fn)
cW= *_i32(a,uint32(l0)+8)
if cW==cV{goto bx
}
cY=cW
by:if aH!=0{X=aH
aD=cY
goto bs
}
Z=0
p:aI=Z
goto be
bt:cJ=26
if g== -1{Z=cJ
goto p
}
aE= *_i32(a,uint32(l0))
fd= *_i32(a,uint32(aE)+4)
if uint32(fd)<=uint32(g){goto bz
}
cN=aE
cO=g
bA:fg= *_i32(a,uint32(cN))
fh=0
*_u8(a,uint32(fg+cO))=uint8(fh)
fi= *_i32(a,uint32(l0)+4)
cP=fi+1
*_i32(a,uint32(l0)+4)=cP
fj= *_i32(a,uint32(l0)+8)
aG=fj
cQ=cP
goto bu
bz:cK=g+1
cL=cK&1048575
if cL!=0{goto bB
}
aF=0
bC:if uint32(aF^-1)<=uint32(g){Z=cJ
goto p
}
cM=Fn25954(m,aE,aF+cK)
a=m.M
if cM!=0{Z=cM
goto p
}
fe= *_i32(a,uint32(l0)+4)
ff= *_i32(a,uint32(l0))
cN=ff
cO=fe
goto bA
bB:aF=1048576-cL
goto bC
bv:Y=X
goto bw
bx:cX=0
*_i32(a,uint32(l0)+8)=cX
cY=cX
goto by
bf:fp=Fn2322(m,c0)
a=m.M
fq= *_i32(a,uint32(l0))
fr= *_i32(a,uint32(fq))
*_i32(a,uint32(fr+cZ))=fp
aa=0
goto bg
bh:fs= *_i32(a,uint32(l4))
y=fs
c2=c1
bD:ft= *_i32(a,uint32(y+8))
if ft!=ab{goto v
}
fu= *_i32(a,uint32(l1))
fv= *_i32(a,uint32(fu))
fw= *_i32(a,uint32(y+4))
fx= *_i32(a,uint32(l4)+28)
fy=Fn37983(m,fv+fw,fx,ab)
a=m.M
if fy!=0{goto v
}
c3=int32(*_u8(a,uint32(y)))
if c3!=0{c8=c3
goto bm
}
A=29
goto d
v:c4=c2-1
if c4!=0{y=y+12
c2=c4
goto bD
}
goto bi
bj:A=26
goto d
bk:A=24
goto d
bn:A=26
goto d
}
func Fn27254(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,z,A,B,R,b,S,T,U,f,V,c,C,D,E int32
var g,h,i,l,n,F,o,G,H,p,q,j,r,s,I,J int32
var t,K,L,N,O,u,v,w,x,y,P,W,k,Q int32
d=0
e= *_i32(a,uint32(l1))
if e==d{return 8
}
z= *_i32(a,uint32(e))
A= *_i32(a,uint32(e)+8)
B= -1
R= *_i32(a,uint32(l0)+2824)
b= *_i32(a,uint32(R)+228)
S= *_i32(a,uint32(b)+uint32(_consts[150]))
T= *_i32(a,uint32(e)+4)
if S!=T{k=B
}else{U= *_i32(a,uint32(b)+uint32(_consts[151]))
if A!=U{k=B
}else{f=0
*_i32(a,uint32(b)+uint32(_consts[152]))=f
*_i32(a,uint32(b)+uint32(_consts[153]))=f
if z==f{k=f
}else{V= *_i32(a,uint32(b)+uint32(_consts[154]))
c= *_i32(a,uint32(b)+uint32(_consts[155]))
C=0
if C<c{D=c
}else{D=C
}
E= *_i32(a,uint32(b)+uint32(_consts[156]))
g=d
h=d
i=E
l=d
n=V
for{if h<E{F=0
if F<i{o=i
}else{o=F
}
if 4<=o{G=4
}else{G=o
}
H=g+int32(uint32(D+3)>>2)
p=n
q=g
j=c
r=l
s=0
for{if q==H{break
}
J=0
if J<j{t=j
}else{t=J
}
if 4<=t{K=4
}else{K=t
}
L=0
N=int32(*_u8(a,uint32(z+int32(uint32(h)>>2)*A+int32(uint32(s)>>2))))
if N!=0{O=L
}else{O=7
}
u=p
v=L
for{if v==G{break
}
x=K
y=u
for{if x!=0{*_u8(a,uint32(y))=uint8(O)
P=1
x=x-P
y=y+P
continue
}
break
break
}
u=u+c
v=v+1
continue
break
}
w=4
p=p+w
q=q+1
j=j-w
r=r+base.B2i32(N==0)
s=s+w
continue
break
}
I=4
g=H
h=h+I
i=i-I
l=r
n=n+c<<2
continue
}
break
break
}
*_i64(a,uint32(b)+uint32(_consts[157]))=4294967297
W=base.I32_div_s(l*100,g)
*_i32(a,uint32(b)+uint32(_consts[153]))=W
k=0
}
}
}
if k!=0{Q=8
}else{Q=0
}
return Q
}
func Fn27402(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,P,Q,c,R,S,b,T,s,e,f,U,t,V,W,X int32
var Y,i,Z,u,n,aa,v,w,x,y,ab,ac,z,h,A,ad int32
var ae,B,af,j,C,D,E,g,ag,k,p,ah,ai,d,l,F int32
var aj,q,G,H,ak,I,al,am,an,ao,J,K,L,o,N int32
var ap,r,aq,ar,as,at int64
O=m.G0
P=m.G4
if O-P<65536{goto i
}
Q=m.G0
c=Q-208
m.G0=c
R= *_i32(a,uint32(l1))
base.MemoryCopy(m,c+164,R,int32(44))
S= *_i32(a,uint32(l0)+2824)
b= *_i32(a,uint32(S)+228)
T= *_i32(a,uint32(b)+uint32(_consts[158]))
if T==2{goto j
}
k:N=0
l:m.G0=c+208
return N
i:base.Wasm_trap_unreachable()
for{}
j:s=b+590924
*_i32(a,uint32(c)+136)=0
e= *_i32(a,uint32(b)+uint32(_consts[159]))
*_i32(a,uint32(c)+104)=e
f= *_i32(a,uint32(b)+uint32(_consts[160]))
*_i32(a,uint32(c)+108)=f
U= *_i32(a,uint32(b)+uint32(_consts[161]))
*_i32(a,uint32(c)+148)=U
t= *_i32(a,uint32(b))
V= *_i32(a,uint32(t)+uint32(_consts[162]))
*_i32(a,uint32(c)+112)=V
ap= *_i64(a,uint32(l0)+1140)
r=32
*_i64(a,uint32(c)+116)=base.I64_rotl(ap,r)
aq= *_i64(a,uint32(b)+uint32(_consts[163]))
ar=base.I64_div_s(aq,int64(1000))
*_u32(a,uint32(c)+124)=uint32(ar)
as= *_i64(a,uint32(l0)+232)
*_i64(a,uint32(c)+128)=base.I64_rotl(as,r)
at= *_i64(a,uint32(b)+uint32(_consts[164]))
*_i64(a,uint32(c)+140)=base.I64_rotl(at,r)
W= *_i32(a,uint32(b)+uint32(_consts[165]))
*_i32(a,uint32(c)+152)=W
X= *_i32(a,uint32(l0)+1180)
*_i32(a,uint32(c)+156)=X
Y= *_i32(a,uint32(t)+uint32(_consts[166]))
i=12
Z= *_i32(a,uint32(b)+uint32(_consts[167]))
switch Z{case 0:d=i
goto a
case 1:goto m
default:}
u=int32(*_u8(a,uint32(b)+uint32(_consts[168])))
n=int32(*_u8(a,uint32(b)+uint32(_consts[169])))
if n==2{goto n
}
o:if 1<Y{d=i
goto a
}
if u&255==6{d=i
goto a
}
aa=int32(*_u8(a,uint32(b)+uint32(_consts[170])))
if aa!=0{goto p
}
if n==1{goto q
}
g=15
ag= *_i32(a,uint32(b)+uint32(_consts[171]))
if ag!=0{d=g
goto a
}
if e<f{goto r
}
k=f
s:p= *_i32(a,uint32(b)+uint32(_consts[172]))
if base.B2i32(k<=480)&base.B2i32(0<p)!=0{goto d
}
if base.B2i32(k<481)==base.B2i32(k<1081){goto f
}
if n!=0{goto f
}
ah=int32(*_u8(a,uint32(b)+uint32(_consts[173])))
if ah!=1{d=g
goto a
}
if p<5{d=g
goto a
}
ai= *_i32(a,uint32(b)+uint32(_consts[174]))
if 1<ai{goto d
}
d=g
a:l=d
b:if l==15{goto t
}
F=64
u: *_i32(a,uint32(c)+160)=F
aj= *_i32(a,uint32(l0)+288)
switch aj{case 0:q=1
goto e
default:case 2:goto v
case 3:goto w
}
x:G=60
H=c+G
base.MemoryCopy(m,H,c+164,int32(44))
base.MemoryCopy(m,c,c+104,G)
if s==0{o=8
goto g
}
Fn27446(m,s)
a=m.M
ak=m.ExcPending
if ak!=0{goto h
}
base.MemoryCopy(m,b+590940,H,int32(44))
I=b+590984
base.MemoryCopy(m,I,c,int32(60))
al= *_i32(a,uint32(b)+uint32(_consts[175]))
am= *_i32(a,uint32(b)+uint32(_consts[176]))
an=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,al,I,b+590936)
a=m.M
ao=m.ExcPending
if ao!=0{goto h
}
if an!=1{goto y
}
L=1
z:o=L
g:if o!=0{N=o
goto l
}
goto k
m:l=15
goto b
n:if uint32((u-3)&255)<2{d=i
goto a
}
goto o
p:v= *_i32(a,uint32(b)+uint32(_consts[177]))
w= *_i32(a,uint32(b)+uint32(_consts[178]))
if v<w{goto A
}
x=w
B:if 720<x{goto C
}
y=12
D:l=y
goto b
A:x=v
goto B
C:y=15
goto D
q:ab= *_i32(a,uint32(b)+uint32(_consts[179]))
if ab==1{goto E
}
if e<f{goto F
}
D=f
G:if 720<D{goto H
}
E=12
I:l=E
goto b
E:ac=int32(*_u8(a,uint32(b)+uint32(_consts[173])))
if ac==0{goto J
}
if e<f{goto K
}
h=f
L:if h<720{j=h
goto c
}
A= *_i32(a,uint32(b)+uint32(_consts[174]))
if A<4{j=h
goto c
}
ad= *_i32(a,uint32(b)+uint32(_consts[180]))
ae= *_i32(a,uint32(b)+uint32(_consts[181]))
B=int32(1)<<(uint(ad)%32)<<(uint(ae)%32)
if A<B{j=h
goto c
}
af=base.I32_div_s(e*f,B<<14)
if af<40{d=i
goto a
}
j=h
c:if 719<j{goto M
}
C=12
N:l=C
goto b
J:if e<f{goto O
}
z=f
P:j=z
goto c
O:z=e
goto P
K:h=e
goto L
M:C=15
goto N
F:D=e
goto G
H:E=15
goto I
d:d=12
goto a
r:k=e
goto s
f:if n!=2{d=g
goto a
}
if 2159<k{d=g
goto a
}
if p<9{d=g
goto a
}
goto d
t:F=128
goto u
e: *_i32(a,uint32(c)+136)=q
goto x
v:q=2
goto e
w:q=0
goto e
h:return 0
y:J= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+uint32(_consts[182]))=J
K=Fn26111(m,8,J*232)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[183]))=K
if K==0{o=2
goto g
}
*_i32(a,uint32(b)+uint32(_consts[184]))=1
L=0
goto z
}
func Fn28595(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aU,b,aV,ad,aW,ae,aX,af,aY,ag,z,c,t,u,A,B int32
var v,n,C,o,p,q,ah,D,ai,E,F,w,aj,ak,G,al int32
var am,an,ao,H,I,J,r,K,L,ap,N,O,aq,ar,P,Q int32
var as int32
var s,aZ,R,a0,at,f,S,a1,d,au,av,T,e,aw,ax,U int64
var ay,g,az,aA,h,V,W,aB,aC,aD,X,Y,i,aE,aF,x float64
var aG,aH,aI,aJ,j,aK,aL,k,Z,aa,aM,aN,aO,ab,ac,l float64
var aP,aQ,y,aR,aS,aT float64
aU=m.G0
b=aU-48
m.G0=b
aV= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+36)=aV
ad= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+44)=ad
*_i32(a,uint32(b)+40)=ad
aW= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+24)=aW
ae= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=ae
*_i32(a,uint32(b)+28)=ae
aX= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+12)=aX
af= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+20)=af
*_i32(a,uint32(b)+16)=af
aY= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b))=aY
ag= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+8)=ag
*_i32(a,uint32(b)+4)=ag
z=40
c= -12
t=l2+z
s=0
u=0
g:if c!=0{goto h
}
*_i32(a,uint32(l2)+64)=u
*_i64(a,uint32(l2)+32)=s
if s==0{goto i
}
aJ=float64(255)
j=base.F64_div(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(u),aJ),aJ),base.F64_convert_i64_u(s))
e=base.I64_reinterpret_f64(j)
if e<=4503599627370495{goto j
}
if 9218868437227405311<uint64(e){aQ=j
goto e
}
ar= -1023
aw=int64(uint64(e)>>32)
if aw!=1072693248{goto k
}
if base.I32_wrap_i64(e)!=0{U=e
P=ar
Q=1072693248
goto a
}
y=float64(0)
b:aR=base.F64_mul(y,float64(10))
if base.F64_gt(aR,float64(100))!=0{goto l
}
aS=aR
m:aT=aS
n: *_f64(a,uint32(l2))=aT
m.G0=b+48
return
h:A=12
B= *_i32(a,uint32(c+(l0+z)+A))
v=c+b
n= *_i32(a,uint32(v+24))
C= *_i32(a,uint32(c+(l1+z)+A))
o= *_i32(a,uint32(v+A))
p= *_i32(a,uint32(v+48))
q= *_i32(a,uint32(v+36))
ah=16
D=base.I32_div_s(q,ah)
ai=4
E=q-D<<(uint(ai)%32)
F=base.I32_div_s(p,ah)
w=p-F<<(uint(ai)%32)
if w<=0{goto o
}
aj=p-w
aZ=Fn28574(m,B+aj,n,C+aj,o,w,q)
a=m.M
R=aZ
p:if 0<E{goto q
}
at=R
r:G=0
if G<D{goto s
}
al=G
t:am=4
an=0
if an<F{goto u
}
ao=an
v:H=B
I=C
J=G
f=at
w:if J!=al{goto x
}
L=p*q
*_i32(a,uint32(c+l2+80))=L
*_i64(a,uint32(t))=f
if f==0{goto y
}
ay=float64(255)
g=base.F64_div(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(L),ay),ay),base.F64_convert_i64_u(f))
d=base.I64_reinterpret_f64(g)
if d<=4503599627370495{goto z
}
if 9218868437227405311<uint64(d){aF=g
goto f
}
ap= -1023
au=int64(uint64(d)>>32)
if au!=1072693248{goto A
}
if base.I32_wrap_i64(d)!=0{T=d
N=ap
O=1072693248
goto c
}
x=float64(0)
d:aG=base.F64_mul(x,float64(10))
if base.F64_gt(aG,float64(100))!=0{goto B
}
aH=aG
C:aI=aH
D: *_f64(a,uint32(t-32))=aI
c=c+4
t=t+8
s=s+f
u=L+u
goto g
o:R=0
goto p
q:ak=q-E
a0=Fn28574(m,B+ak*n,n,C+o*ak,o,p-w,E)
a=m.M
at=a0+R
goto r
s:al=D
goto t
u:ao=F
goto v
x:r=0
S=f
E:if ao<<4==r{H=H+n<<(uint(am)%32)
I=I+o<<(uint(am)%32)
J=J+1
f=S
goto w
}
K=16
a1=Fn28574(m,H+r,n,I+r,o,K,K)
a=m.M
r=r+K
S=a1+S
goto E
y:aI=float64(100)
goto D
f:x=aF
goto d
c:aq=O+614242
az=base.F64_convert_i32_s(int32(uint32(aq)>>20)+N)
aA=base.F64_mul(az,float64(0.30102999566361177))
h=base.F64_add(base.F64_reinterpret_i64(T&4294967295|base.I64_extend_i32_u(aq&1048575+1072079006)<<32),float64(-1))
V=base.F64_mul(h,base.F64_mul(h,float64(0.5)))
W=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(h,V))& -4294967296)
aB=float64(0.4342944818781689)
aC=base.F64_mul(W,aB)
aD=base.F64_add(aA,aC)
X=base.F64_div(h,base.F64_add(h,float64(2)))
Y=base.F64_mul(X,X)
i=base.F64_mul(Y,Y)
aE=base.F64_add(base.F64_mul(X,base.F64_add(V,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(Y,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,base.F64_add(base.F64_mul(i,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(h,W),V))
aF=base.F64_add(aD,base.F64_add(base.F64_add(aC,base.F64_sub(aA,aD)),base.F64_add(base.F64_mul(aE,aB),base.F64_add(base.F64_mul(az,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(aE,W),float64(2.5082946711645275e-11))))))
goto f
F:av=base.I64_reinterpret_f64(base.F64_mul(g,float64(1.8014398509481984e+16)))
T=av
N= -1077
O=base.I32_wrap_i64(int64(uint64(av)>>32))
goto c
z:if base.F64_eq(g,float64(0))!=0{goto G
}
if 0<=d{goto F
}
x=base.F64_div(base.F64_sub(g,g),float64(0))
goto d
G:x=math.Float64frombits(uint64(0xfff0000000000000))
goto d
A:T=d
N=ap
O=base.I32_wrap_i64(au)
goto c
B:aH=float64(100)
goto C
i:aT=float64(100)
goto n
e:y=aQ
goto b
a:as=Q+614242
aK=base.F64_convert_i32_s(int32(uint32(as)>>20)+P)
aL=base.F64_mul(aK,float64(0.30102999566361177))
k=base.F64_add(base.F64_reinterpret_i64(U&4294967295|base.I64_extend_i32_u(as&1048575+1072079006)<<32),float64(-1))
Z=base.F64_mul(k,base.F64_mul(k,float64(0.5)))
aa=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(k,Z))& -4294967296)
aM=float64(0.4342944818781689)
aN=base.F64_mul(aa,aM)
aO=base.F64_add(aL,aN)
ab=base.F64_div(k,base.F64_add(k,float64(2)))
ac=base.F64_mul(ab,ab)
l=base.F64_mul(ac,ac)
aP=base.F64_add(base.F64_mul(ab,base.F64_add(Z,base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(ac,base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,base.F64_add(base.F64_mul(l,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(k,aa),Z))
aQ=base.F64_add(aO,base.F64_add(base.F64_add(aN,base.F64_sub(aL,aO)),base.F64_add(base.F64_mul(aP,aM),base.F64_add(base.F64_mul(aK,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(aP,aa),float64(2.5082946711645275e-11))))))
goto e
H:ax=base.I64_reinterpret_f64(base.F64_mul(j,float64(1.8014398509481984e+16)))
U=ax
P= -1077
Q=base.I32_wrap_i64(int64(uint64(ax)>>32))
goto a
j:if base.F64_eq(j,float64(0))!=0{goto I
}
if 0<=e{goto H
}
y=base.F64_div(base.F64_sub(j,j),float64(0))
goto b
I:y=math.Float64frombits(uint64(0xfff0000000000000))
goto b
k:U=e
P=ar
Q=base.I32_wrap_i64(aw)
goto a
l:aS=float64(100)
goto m
}
func Fn29266(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,C,b,D,k,c,f,l,g,d,r,s,t,u,e,h int32
var n,i,o,p,v,w,q,x int32
var y,z,A,B float64
j=0
C=m.G0
b=C+ -64
*_i32(a,uint32(l0)+3172)=l1
D=base.B2i32(j<l2)
if j<l2{k=16
}else{k=15
}
c=1
f=j
l=l0
for{if f!=k{*_u16(a,uint32(b)+46)=uint16(c)
*_u16(a,uint32(b)+40)=uint16(c)
*_u16(a,uint32(b)+30)=uint16(c)
*_u16(a,uint32(b)+24)=uint16(c)
*_u16(a,uint32(b)+18)=uint16(c)
g=0
*_u16(a,uint32(b)+16)=uint16(g)
*_i32(a,uint32(b)+10)=g
*_u16(a,uint32(b)+8)=uint16(c)
*_u16(a,uint32(b)+6)=uint16(g)
*_i32(a,uint32(b))=g
d=g-c
*_u16(a,uint32(b)+50)=uint16(d)
*_u16(a,uint32(b)+36)=uint16(d)
*_u16(a,uint32(b)+34)=uint16(d)
*_u16(a,uint32(b)+20)=uint16(d)
*_u16(a,uint32(b)+14)=uint16(d)
*_u16(a,uint32(b)+4)=uint16(d)
r=1
y=base.F64_convert_i32_s(c)
s=base.I32_trunc_sat_f64_s(base.F64_mul(y,float64(0.41)))
if s<=r{t=r
}else{t=s
}
u=D|base.B2i32(c<6)
if u!=0{e=c
}else{e=t
}
*_u16(a,uint32(b)+44)=uint16(e)
*_u16(a,uint32(b)+38)=uint16(e)
*_u16(a,uint32(b)+32)=uint16(e)
*_u16(a,uint32(b)+26)=uint16(e)
h=0-e
*_u16(a,uint32(b)+48)=uint16(h)
*_u16(a,uint32(b)+42)=uint16(h)
*_u16(a,uint32(b)+28)=uint16(h)
*_u16(a,uint32(b)+22)=uint16(h)
if u!=0{n=8
}else{n=12
}
i=l
o= -1
p=b
for{if o==n{break
}
q= *_i32(a,uint32(p))
*_i32(a,uint32(i))=q
x=4
*_i32(a,uint32(i+x))=l1*base.I32_extend16_s(q)+q>>16
i=i+8
o=o+1
p=p+x
continue
break
}
v=f<<2
*_i32(a,uint32(l0+3084+v))=c
*_i32(a,uint32(v+(l0+2996)))=n
if uint32(f)<12{z=base.F64_add(base.F64_mul(y,float64(1.5)),float64(0.5))
A=base.F64_convert_i32_s(c+1)
if base.F64_gt(z,A)!=0{B=z
}else{B=A
}
w=base.I32_trunc_sat_f64_s(B)
}else{w=c
}
c=w
f=f+1
l=l+136
continue
}
break
break
}
*_i32(a,uint32(l0)+2992)=k
return
}
func Fn29690(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32,l19 int32,l20 int32){a:=m.M
var S,T,b,i,c,e,j,k,l,n,o,p,U,q,r,s int32
var t,u,v,d,f,w,x,y,z,A,B,V,C,D,E,F int32
var G,H,I,J,K,W,X,Y,L,Z,N,aa,ab,ac,O,P int32
var ad,ae,af,g,h,ag,ah,ai,aj,ak,al,am,Q,an,ao,R int32
var ap,aq int32
_=ae
S=l15
T=m.G0
b=T-48
m.G0=b
i= *_i32(a,uint32(l2)+32)
c=2
e=l4<<4+int32(uint32(l8)>>(uint(c)%32))
j=int32(*_u8(a,uint32(l6)+uint32(_consts[185])))
k=int32(uint32(j)>>(uint(c)%32))
l= *_i32(a,uint32(l0)+uint32(_consts[186]))
n=8-(e<<(uint(c)%32)+l)
o= -8-(e+k)<<(uint(c)%32)
if o<n{goto b
}
p=o
c: *_i32(a,uint32(l1)+uint32(_consts[187]))=p
U= *_i32(a,uint32(l0)+uint32(_consts[156]))
q=U-e
r=2
s=8
t=l+(q-k)<<(uint(r)%32)-s
u=q<<(uint(r)%32)+s
if t<u{goto d
}
v=u
e: *_i32(a,uint32(l1)+uint32(_consts[188]))=v
d=2
f=l5<<4+int32(uint32(l9)>>(uint(d)%32))
w=int32(*_u8(a,uint32(l6)+uint32(_consts[189])))
x=int32(uint32(w)>>(uint(d)%32))
y= *_i32(a,uint32(l0)+uint32(_consts[186]))
z=8-(f<<(uint(d)%32)+y)
A= -8-(f+x)<<(uint(d)%32)
if A<z{goto f
}
B=A
g: *_i32(a,uint32(l1)+uint32(_consts[190]))=B
V= *_i32(a,uint32(l0)+uint32(_consts[155]))
C=V-f
D=2
E=8
F=y+(C-x)<<(uint(D)%32)-E
G=C<<(uint(D)%32)+E
if F<G{goto h
}
H=G
i: *_i32(a,uint32(l1)+uint32(_consts[191]))=H
I=l8*i+l9
J=6
K=l4*i<<(uint(J)%32)+l5<<(uint(J)%32)
W= *_i32(a,uint32(l2)+40)
*_i32(a,uint32(l1)+24)=I+(K+W)
X= *_i32(a,uint32(l3)+40)
*_i32(a,uint32(l1)+272)=X+K+I
Y= *_i32(a,uint32(l13))
*_i32(a,uint32(b)+8)=Y
L=0
Fn29256(m,l10,l0,l1,l6,l12,b+8,l14,1,L)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_u8(a,uint32(l10)+108)=uint8(S)
N=1
*_i32(a,uint32(l10)+64)=N
aa= *_i32(a,uint32(l0)+uint32(_consts[192]))
if aa==N{goto j
}
k:ab=int32(*_u8(a,uint32(l0)+uint32(_consts[193])))
if ab!=0{goto l
}
P=L
m:ad= *_i32(a,uint32(l13))
*_i32(a,uint32(b)+4)=ad
ae=Fn29272(m,b+4,l10,l16,P,b+44,l19,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn29261(m,l11,l0,l1,l6,l12,b+16)
a=m.M
g=3
*_u8(a,uint32(l11)+68)=uint8(g)
h=0
*_u8(a,uint32(l11)+8)=uint8(h)
ag=4
*_u8(a,uint32(l11)+40)=uint8(ag)
*_i32(a,uint32(l19))=h
ah=int32(*_u16(a,uint32(b)+44))
ai=ah<<(uint(g)%32)
*_u16(a,uint32(b)+12)=uint16(ai)
aj=int32(*_u16(a,uint32(b)+46))
ak=aj<<(uint(g)%32)
*_u16(a,uint32(b)+14)=uint16(ak)
al= *_i32(a,uint32(l0)+uint32(_consts[195]))
am= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=am
Q=l7<<2
an=m.T0[al].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1+224,l0+243744,l11,b,l19,b+44,b+36,b+40,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
R=w*j
ap=base.I32_div_u_s(an+int32(uint32(R)>>1),R)
*_i32(a,uint32(l18+Q))=ap
aq= *_i32(a,uint32(b)+44)
*_i32(a,uint32(Q+l17))=aq
m.G0=b+48
return
b:p=n
goto c
d:v=t
goto e
f:B=z
goto g
h:H=F
goto i
a:return
j: *_i32(a,uint32(l10)+72)=2
*_i32(a,uint32(l10)+68)=base.B2i32(20<l20)
goto k
l:ac= *_i32(a,uint32(l0)+uint32(_consts[194]))
if ac!=0{goto n
}
O=0
o:P=O
goto m
n:O=b+16
goto o
}
func Fn29832(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,c,n,g,o,p,q,r,s,L,N,t,h,i,u int32
var O,P,Q,j,v,R,S,T,U,V,b,w,x,k,y,z int32
var d,A,B,C,D,E,F,G,H,I,l,J,K int32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e)+28)
c= *_i32(a,uint32(e)+44)
n= *_i32(a,uint32(l1)+16)
g=c*n
o=f+g
p= *_i32(a,uint32(l0)+104)
if p!=0{goto c
}
if f==0{goto a
}
if l2<=0{goto a
}
b= *_i32(a,uint32(l0)+96)
w=l2&7
if 8<=uint32(l2){goto d
}
I=o
e:l=I
J=w
f:if b!=0{goto g
}
h:K=J-1
if K!=0{l=c+l
J=K
goto f
}
a:return 0
c:q= *_i32(a,uint32(l0)+16)
if q<=0{goto a
}
r= *_i32(a,uint32(l1)+36)
s= *_i32(a,uint32(l0))
L= *_i32(a,uint32(e)+32)
N= *_i32(a,uint32(e)+16)
t=0
h=q
i=p
i:u=Fn30187(m,r,h,i,s)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
P=Fn30188(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
j=P+t
v=h-u
if 0<v{t=j
h=v
i=i+u*s
goto i
}
if j<=0{goto a
}
R= *_i32(a,uint32(e)+32)
S= *_i32(a,uint32(e)+44)
T= *_i32(a,uint32(l1)+36)
U= *_i32(a,uint32(T)+52)
Fn29859(m,N+L*n,R,o,S,U,j,1)
a=m.M
V=m.ExcPending
if V==0{return 0
}
b:return 0
d:x=l2&2147483640
k=f
j:y=k+g
z=0
d=base.B2i32(b==z)
if d==z{goto k
}
l:A=y+c
if d==0{goto m
}
n:B=A+c
if d==0{goto o
}
p:C=B+c
if d==0{goto q
}
r:D=C+c
if d==0{goto s
}
t:E=D+c
if d==0{goto u
}
v:F=E+c
if d==0{goto w
}
x:if d==0{goto y
}
z:G=c<<3+k
H=x-8
if H!=0{x=H
k=G
goto j
}
if w==0{goto a
}
I=G+g
goto e
k:base.MemoryFill(m,y,int32(255),b)
goto l
m:base.MemoryFill(m,A,int32(255),b)
goto n
o:base.MemoryFill(m,B,int32(255),b)
goto p
q:base.MemoryFill(m,C,int32(255),b)
goto r
s:base.MemoryFill(m,D,int32(255),b)
goto t
u:base.MemoryFill(m,E,int32(255),b)
goto v
w:base.MemoryFill(m,F,int32(255),b)
goto x
y:base.MemoryFill(m,F+c,int32(255),b)
goto z
g:base.MemoryFill(m,l,int32(255),b)
goto h
}
func Fn29855(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,O,b,f,g,w,x,h,n,o,y,P,i,z,j,p int32
var d,q,e,A,t,Q,R,B,C,r,u,k,s,D,v,S int32
var T,U,E,F,G,H,V,W,X,Y,Z,I,J,K,c int32
var L,aa,N,ab int64
_=P
l=0
O=m.G0
b=O-16
m.G0=b
f= *_i32(a,uint32(l1)+4)
g= *_i32(a,uint32(l1))
if l0!=0{goto g
}
*_i32(a,uint32(l1)+72)=0
p=l
d=f
q=l
e=g
c: *_i32(a,uint32(l1)+84)=p
*_i32(a,uint32(l1)+76)=q
*_i32(a,uint32(l1)+16)=d
*_i32(a,uint32(l1)+12)=e
*_i32(a,uint32(l1)+88)=p+d
*_i32(a,uint32(l1)+80)=q+e
if l0==0{goto h
}
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+92)=base.B2i32(A!=0)
t=1
if A!=0{goto i
}
E=t
j:F= *_i32(a,uint32(l0))
G=0
H=base.B2i32(F!=G)
*_i32(a,uint32(l1)+68)=H
V= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+56)=base.B2i32(V==G)
if E!=0{c=t
goto a
}
W= *_i32(a,uint32(l1)+96)
X=base.I32_div_s(g*3,int32(4))
if W<X{goto k
}
I=H
l: *_i32(a,uint32(l1)+56)=0
*_i32(a,uint32(l1)+68)=I
c=t
a:m.G0=b+16
return c
h:J=0
*_i32(a,uint32(l1)+68)=J
*_i32(a,uint32(l1)+92)=J
K=1
*_i32(a,uint32(l1)+56)=K
c=K
goto a
b:c=0
goto a
g:w= *_i32(a,uint32(l0)+8)
x=0
*_i32(a,uint32(l1)+72)=base.B2i32(w!=x)
if w==x{p=l
d=f
q=l
e=g
goto c
}
h=0
n= *_i32(a,uint32(l0)+24)
if n<=h{c=h
goto a
}
o= *_i32(a,uint32(l0)+20)
if o<=0{c=h
goto a
}
y= *_i32(a,uint32(l0)+16)
P=base.B2i32(10<uint32(l2))
if 10<uint32(l2){goto m
}
i=y
n:z= *_i32(a,uint32(l0)+12)
if 10<uint32(l2){goto o
}
j=z
p:if i|j<0{c=h
goto a
}
if f<n{goto b
}
if f<=i{goto b
}
if g<o{goto b
}
if g<=j{goto b
}
if g-j<o{goto b
}
if n<=f-i{p=i
d=n
q=j
e=o
goto c
}
c=h
goto a
m:i=y& -2
goto n
o:j=z& -2
goto p
i:Q= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+12)=Q
R= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+8)=R
B=b+12
C=b+8
r= *_i32(a,uint32(C))
u= *_i32(a,uint32(B))
if d<=0{k=u
goto d
}
if u!=0{k=u
goto d
}
L=base.I64_extend_i32_u(d)
aa=base.I64_div_u_s(L+base.I64_extend_i32_s(r)*base.I64_extend_i32_s(e)-1,L)
k=base.I32_wrap_i64(aa)
d:if e<=0{s=r
goto e
}
if r!=0{s=r
goto e
}
N=base.I64_extend_i32_u(e)
ab=base.I64_div_u_s(N+base.I64_extend_i32_s(k)*base.I64_extend_i32_s(d)-1,N)
s=base.I32_wrap_i64(ab)
e:D=0
if uint32(k-1073741824)<3221225473{v=D
goto f
}
if uint32(s-1073741824)<3221225473{v=D
goto f
}
*_i32(a,uint32(B))=k
*_i32(a,uint32(C))=s
v=1
f:if v==0{goto b
}
S= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+96)=S
T= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+100)=T
U= *_i32(a,uint32(l1)+92)
E=base.B2i32(U==0)
goto j
k:Y= *_i32(a,uint32(l1)+100)
Z=base.I32_div_s(f*3,int32(4))
I=base.B2i32(F!=0)|base.B2i32(Y<Z)
goto l
}
func Fn29901(m*base.Module,l0 int32){a:=m.M
var g,h,d,b,e,i,c,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,f int32
g= *(*int32)(unsafe.Add(a,_consts[196]))
h=int32(*_u8(a,uint32(l0-33)))
d=0
for{b=l0+d
e=1
i=int32(*_u8(a,uint32(b-e)))
c=g-h+i
j=int32(*_u8(a,uint32(l0-32)))
k=int32(*_u8(a,uint32(c+j)))
*_u8(a,uint32(b))=uint8(k)
l=int32(*_u8(a,uint32(l0-31)))
n=int32(*_u8(a,uint32(c+l)))
*_u8(a,uint32(b+e))=uint8(n)
o=int32(*_u8(a,uint32(l0-30)))
p=int32(*_u8(a,uint32(c+o)))
*_u8(a,uint32(b+2))=uint8(p)
q=int32(*_u8(a,uint32(l0-29)))
r=int32(*_u8(a,uint32(c+q)))
*_u8(a,uint32(b+3))=uint8(r)
s=int32(*_u8(a,uint32(l0-28)))
t=int32(*_u8(a,uint32(c+s)))
*_u8(a,uint32(b+4))=uint8(t)
u=int32(*_u8(a,uint32(l0-27)))
v=int32(*_u8(a,uint32(c+u)))
*_u8(a,uint32(b+5))=uint8(v)
w=int32(*_u8(a,uint32(l0-26)))
x=int32(*_u8(a,uint32(c+w)))
*_u8(a,uint32(b+6))=uint8(x)
y=int32(*_u8(a,uint32(l0-25)))
z=int32(*_u8(a,uint32(c+y)))
*_u8(a,uint32(b+7))=uint8(z)
A=int32(*_u8(a,uint32(l0-24)))
B=int32(*_u8(a,uint32(c+A)))
*_u8(a,uint32(b+8))=uint8(B)
C=int32(*_u8(a,uint32(l0-23)))
D=int32(*_u8(a,uint32(c+C)))
*_u8(a,uint32(b+9))=uint8(D)
E=int32(*_u8(a,uint32(l0-22)))
F=int32(*_u8(a,uint32(c+E)))
*_u8(a,uint32(b+10))=uint8(F)
G=int32(*_u8(a,uint32(l0-21)))
H=int32(*_u8(a,uint32(c+G)))
*_u8(a,uint32(b+11))=uint8(H)
I=int32(*_u8(a,uint32(l0-20)))
J=int32(*_u8(a,uint32(c+I)))
*_u8(a,uint32(b+12))=uint8(J)
K=int32(*_u8(a,uint32(l0-19)))
L=int32(*_u8(a,uint32(c+K)))
*_u8(a,uint32(b+13))=uint8(L)
N=int32(*_u8(a,uint32(l0-18)))
O=int32(*_u8(a,uint32(c+N)))
*_u8(a,uint32(b+14))=uint8(O)
P=int32(*_u8(a,uint32(l0-17)))
Q=int32(*_u8(a,uint32(c+P)))
*_u8(a,uint32(b+15))=uint8(Q)
f=d+32
if f!=512{d=f
continue
}
break
break
}
return
}
func Fn30282(m*base.Module,l0 int32){a:=m.M
var N,O,P,b,c,A,j,f,p,B,q,g,r,Q,C,D int32
var s,t,e,k,R,u,E,F,l,G,H,h,i,v,w,d int32
var I,x,S,T,U,V,W,y,z,J,K,X,Y,n,o,L int32
var Z,aa,ab,ac int64
N=m.G0
O=m.G4
if N-O<65536{goto c
}
P=m.G0
b=P-528
m.G0=b
c= *_i32(a,uint32(l0)+364)
Z= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b))=Z
aa= *_i64(a,uint32(c)+36)
*_i64(a,uint32(b)+8)=aa
A= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(A))
f= *_i32(a,uint32(A)+4)
if 511<uint32(f){goto d
}
p=b+16
e:B= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(c)+24)
if 24<q{goto f
}
g=p
r=40-q
g:Q=0
*_u8(a,uint32(g)+1)=uint8(Q)
C=int32(uint32(B)>>(uint(r-16)%32))
*_u8(a,uint32(g))=uint8(C)
D=255
if C&D==D{goto h
}
s=g+1
i:t=r-8
if 15<t{g=s
r=t
goto g
}
e=s
k=t-8
j:if k!=0{goto k
}
l=e
l:G=c+28
if uint32(f)<=511{goto m
}
n=f+j-l
o=l
a:L= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(L)+4)=n
*_i32(a,uint32(L))=o
*_i32(a,uint32(c)+24)=32
*_i32(a,uint32(c)+20)=0
ab= *_i64(a,uint32(b))
*_i64(a,uint32(G))=ab
ac= *_i64(a,uint32(b)+8)
*_i64(a,uint32(G)+8)=ac
m.G0=b+528
return
c:base.Wasm_trap_unreachable()
for{}
d:p=j
goto e
f:e=p
k=32-q
goto j
h:s=g+2
goto i
k:R=0
*_u8(a,uint32(e)+1)=uint8(R)
u=255
E=int32(int64(B<<(uint(8-k)%32))|int64(int32(uint32(u)>>(uint(k)%32))))
*_u8(a,uint32(e))=uint8(E)
if E&u==u{goto n
}
F=e+1
o:l=F
goto l
n:F=e+2
goto o
p:K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+20)=24
X= *_i32(a,uint32(K))
m.T0[X].(func(*base.Module,int32))(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
n=0
o=I
goto a
m:H=l-(b+16)
if H==0{n=f
o=j
goto a
}
h=H
i=f
v=j
w=b+16
q:if uint32(h)<uint32(i){goto r
}
d=i
s:if d!=0{goto t
}
u:I=d+v
if uint32(h)<uint32(i){goto v
}
x= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(x)+12)
T=m.T0[S].(func(*base.Module,int32)int32)(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T==0{goto p
}
V= *_i32(a,uint32(x))
W= *_i32(a,uint32(x)+4)
y=V
z=W
w:J=h-d
if J!=0{h=J
i=z
v=y
w=d+w
goto q
}
n=z
o=y
goto a
r:d=h
goto s
t:base.MemoryCopy(m,v,w,d)
goto u
v:y=I
z=i-d
goto w
b:return
}
func Fn30577(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,c,L,b,q,N,O,h,P,Q,R,S,T,U int32
var i,r,s,V,j,W,d,k,t,u,v,w,X,l,e,x int32
var n,y,Y,Z,aa,ab,z,f,A,o,ac,ad,B,ae,af,ag int32
var ah,ai,C,p,D,E,F,G,H,aj,g int32
I=m.G0
J=m.G4
if I-J<65536{goto d
}
K=m.G0
c=K-32
m.G0=c
L= *_i32(a,uint32(l0)+412)
b= *_i32(a,uint32(l0)+444)
q= *_i32(a,uint32(l0)+276)
if q==0{goto e
}
N= *_i32(a,uint32(b)+48)
if N!=0{d=q
goto a
}
O= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=0
h= *_i32(a,uint32(l0)+440)
P= *_i32(a,uint32(h)+24)
Q=base.I32_div_s(O,int32(8))
*_i32(a,uint32(h)+24)=P+Q
R= *_i32(a,uint32(h)+8)
S=m.T0[R].(func(*base.Module,int32)int32)(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
if S==0{g=0
goto b
}
U= *_i32(a,uint32(l0)+328)
if 0<U{goto f
}
g: *_i32(a,uint32(b)+28)=0
j= *_i32(a,uint32(l0)+276)
*_i32(a,uint32(b)+48)=j
W= *_i32(a,uint32(l0)+416)
if W!=0{d=j
goto a
}
*_i32(a,uint32(b)+16)=0
d=j
a: *_i32(a,uint32(c)+28)=l0
k= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(k))
*_i32(a,uint32(c)+12)=t
u= *_i32(a,uint32(k)+4)
*_i32(a,uint32(c)+16)=u
v= *_i32(a,uint32(b)+24)
w= *_i32(a,uint32(b)+20)
X= *_i32(a,uint32(l0)+356)
if 0<X{goto h
}
C=v
p=k
D=d
E=t
F=w
G=u
i: *_i32(a,uint32(p)+4)=G
*_i32(a,uint32(p))=E
*_i32(a,uint32(b)+24)=C
*_i32(a,uint32(b)+20)=F
H=1
if D==0{g=H
goto b
}
aj= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=aj-1
g=H
b:m.G0=c+32
return g
d:base.Wasm_trap_unreachable()
for{}
e:d=0
goto a
c:return 0
f:i=b+32
r=0
j: *_i32(a,uint32(i))=0
s=r+1
V= *_i32(a,uint32(l0)+328)
if s<V{i=i+4
r=s
goto j
}
goto g
h:l=l1
e=v
x=0
n=w
k:y= *_i32(a,uint32(l))
if e<=0{goto l
}
z=e
f=n
m:A=1
o=z-A
if int32(uint32(f)>>(uint(o)%32))&A!=0{goto n
}
o:B=x+1
ae= *_i32(a,uint32(l0)+356)
if B<ae{l=l+4
e=o
x=B
n=f
goto k
}
af= *_i32(a,uint32(l0)+276)
ag= *_i32(a,uint32(c)+16)
ah= *_i32(a,uint32(c)+12)
ai= *_i32(a,uint32(l0)+24)
C=o
p=ai
D=af
E=ah
F=f
G=ag
goto i
l:Y=Fn30498(m,c+12,n,e,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
if Y!=0{aa= *_i32(a,uint32(c)+20)
ab= *_i32(a,uint32(c)+24)
z=ab
f=aa
goto m
}
g=0
goto b
n:ac=int32(*_u16(a,uint32(y)))
ad=int32(int64(ac)|int64(int32(1)<<(uint(L)%32)))
*_u16(a,uint32(y))=uint16(ad)
goto o
}
func Fn30660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,x,y,z,g,A,b,B,C,D,h,E,F,i,G,H int32
var j,I,J,K,L,N,O,k,l,n,o,P,d,p,Q,R int32
var S,T,q,U,V,r,W,c,e,X,s,t,f,u,Y,Z int32
var v,aa,ab,ac int32
w=m.G0
x=m.G4
if w-x<65536{goto h
}
y=m.G0
m.G0=y-32
z= *_i32(a,uint32(l0)+16)
if z!=0{goto i
}
g=56
j:A= *_i32(a,uint32(l0+g))
b=l2+l3
B= *_i32(a,uint32(l1)+4)
if uint32(B)<uint32(b){goto d
}
C= *_i32(a,uint32(l1)+12)
if uint32(C)<uint32(l3){goto d
}
D= *_i32(a,uint32(l1))
if D!=0{goto k
}
d:h= *_i32(a,uint32(l0))
*_i32(a,uint32(h)+20)=22
E= *_i32(a,uint32(h))
m.T0[E].(func(*base.Module,int32))(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k:i= *_i32(a,uint32(l1)+24)
if uint32(i)<=uint32(l2){goto l
}
m:H= *_i32(a,uint32(l1)+40)
if H==0{goto n
}
o:K= *_i32(a,uint32(l1)+36)
if K!=0{goto p
}
q:N= *_i32(a,uint32(l1)+24)
if uint32(l2)<=uint32(N){goto r
}
o=l2
s: *_i32(a,uint32(l1)+24)=o
Fn30668(m,l0,l1,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t:d= *_i32(a,uint32(l1)+28)
if uint32(b)<=uint32(d){goto b
}
if uint32(d)<uint32(l2){goto u
}
if l4!=0{r=d
goto e
}
S= *_i32(a,uint32(l1)+32)
if S!=0{c=d
goto c
}
v:q= *_i32(a,uint32(l0))
*_i32(a,uint32(q)+20)=22
U= *_i32(a,uint32(q))
m.T0[U].(func(*base.Module,int32))(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f:aa= *_i32(a,uint32(l1))
ab= *_i32(a,uint32(l1)+24)
ac=m.G0
m.G0=ac+32
return aa+(l2-ab)<<2
h:base.Wasm_trap_unreachable()
for{}
i:g=212
goto j
a:return 0
l:G= *_i32(a,uint32(l1)+16)
if uint32(b)<=uint32(G+i){goto t
}
goto m
n:j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+20)=69
I= *_i32(a,uint32(j))
m.T0[I].(func(*base.Module,int32))(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto o
p:Fn30668(m,l0,l1,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+36)=0
goto q
r:O= *_i32(a,uint32(l1)+16)
k=b-O
l=0
if l<k{goto w
}
n=l
x:o=n
goto s
w:n=k
goto x
g: *_i32(a,uint32(l1)+36)=1
goto f
b:if l4==0{goto f
}
goto g
c:e= *_i32(a,uint32(l1)+24)
if uint32(b-e)<=uint32(c-e){goto b
}
X= *_i32(a,uint32(l1)+8)
s=X<<(uint(base.B2i32(8<A))%32)
t=2
f=c<<(uint(t)%32)-e<<(uint(t)%32)
u=b-c
y:Y= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(Y+f))
if s!=0{goto z
}
A:v=u-1
if v!=0{f=f+4
u=v
goto y
}
goto b
e: *_i32(a,uint32(l1)+28)=b
W= *_i32(a,uint32(l1)+32)
if W==0{goto g
}
c=r
goto c
B:T= *_i32(a,uint32(l1)+32)
if T!=0{c=l2
goto c
}
goto v
u:if l4==0{goto B
}
p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+20)=22
Q= *_i32(a,uint32(p))
m.T0[Q].(func(*base.Module,int32))(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
r=l2
goto e
z:base.MemoryFill(m,Z,int32(0),s)
goto A
}
func Fn30714(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,d,z,e,j,k,A,B,l,C,D,E,n,F int32
var G,f,o,p,H,I,q,J,K,L,r,N,O,P,h,g int32
var s,t,Q,R,S,T,b,i,U,V,W,X,u,v,Y,Z int32
var c int64
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
m.G0=y-32
d= *_i32(a,uint32(l0)+364)
Fn30707(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e= *_i32(a,uint32(l0)+24)
j= *_i32(a,uint32(e))
k=1
*_i32(a,uint32(e))=j+k
A=255
*_u8(a,uint32(j))=uint8(A)
B= *_i32(a,uint32(e)+4)
l=B-k
*_i32(a,uint32(e)+4)=l
if l!=0{goto b
}
C= *_i32(a,uint32(e)+12)
D=m.T0[C].(func(*base.Module,int32)int32)(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto b
}
n= *_i32(a,uint32(l0))
*_i32(a,uint32(n)+20)=24
F= *_i32(a,uint32(n))
m.T0[F].(func(*base.Module,int32))(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:f= *_i32(a,uint32(l0)+24)
o= *_i32(a,uint32(f))
p=1
*_i32(a,uint32(f))=o+p
H=l1-48
*_u8(a,uint32(o))=uint8(H)
I= *_i32(a,uint32(f)+4)
q=I-p
*_i32(a,uint32(f)+4)=q
if q!=0{goto c
}
J= *_i32(a,uint32(f)+12)
K=m.T0[J].(func(*base.Module,int32)int32)(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto c
}
r= *_i32(a,uint32(l0))
*_i32(a,uint32(r)+20)=24
N= *_i32(a,uint32(r))
m.T0[N].(func(*base.Module,int32))(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:P= *_i32(a,uint32(l0)+244)
if 0<P{goto g
}
h: *_i64(a,uint32(d)+36)= -4294967285
*_i64(a,uint32(d)+28)=0
*_i64(a,uint32(d)+20)=281474976710656
Z=m.G0
m.G0=Z+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:h=l0+248
g=d+44
s=0
i:t= *_i32(a,uint32(h))
Q= *_i32(a,uint32(l0)+228)
if Q!=0{goto j
}
d:T= *_i32(a,uint32(t)+20)
b= *_i32(a,uint32(d+84+T<<2))
c=0
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
i=0
*_i32(a,uint32(g+16))=i
*_i32(a,uint32(g))=i
U= *_i32(a,uint32(l0)+228)
if U==i{goto k
}
e:V= *_i32(a,uint32(l0)+320)
if V==0{goto l
}
k:W= *_i32(a,uint32(t)+24)
X= *_i32(a,uint32(d+148+W<<2))
base.MemoryFill(m,X,int32(0),int32(256))
l:u=4
v=s+1
Y= *_i32(a,uint32(l0)+244)
if v<Y{h=h+u
g=g+u
s=v
goto i
}
goto h
j:R= *_i32(a,uint32(l0)+316)
if R!=0{goto e
}
S= *_i32(a,uint32(l0)+324)
if S!=0{goto e
}
goto d
goto d
}
func Fn30963(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,b,d,w,l,x,y,z,n,A,B,C,D,E,e int32
var c,o,F,f,p,G,q,H,r,I,s,g,J,t,K,L int32
var N,u,O,P,Q,v,R,S,T,h,i int32
var U,V,W,X,Y,Z,aa,ab int64
j=l1
k= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0)+140)
d= *_i32(a,uint32(b)+352)
if d<=0{goto a
}
w=int32(*_u16(a,uint32(l0)+112))
l=w<<3
if l==0{goto a
}
x= *_i32(a,uint32(l0)+116)
y= *_i32(a,uint32(l0)+120)
base.MemoryCopy(m,x,y,l)
a:if j!=0{goto e
}
C= *_i32(a,uint32(k)+44)
U= *_i64(a,uint32(C)+4)
*_i64(a,uint32(b)+188)=U
b:D= *_i32(a,uint32(l0)+120)
E=int32(*_u16(a,uint32(l0)+112))
e=D+E<<3
c=32
o=e-c
F= *_i32(a,uint32(o))
f= -64
*_i32(a,uint32(o))=(F+c)&f
p=e-24
G= *_i32(a,uint32(p))
*_i32(a,uint32(p))=(G+c)&f
q=e-12
H= *_i32(a,uint32(q))
*_i32(a,uint32(q))=(H+c)&f
r=e-4
I= *_i32(a,uint32(r))
*_i32(a,uint32(r))=(I+c)&f
if 0<d{goto f
}
g:v=0
R= *_i32(a,uint32(b)+516)
if R!=0{i=v
goto c
}
S= *_i32(a,uint32(l0)+120)
T=int32(*_u16(a,uint32(l0)+112))
h=S+T<<3
Y= *_i64(a,uint32(h-32))
*_i64(a,uint32(l0)+68)=Y
Z= *_i64(a,uint32(h-24))
*_i64(a,uint32(l0)+76)=Z
aa= *_i64(a,uint32(h-16))
*_i64(a,uint32(l0)+160)=aa
ab= *_i64(a,uint32(h-8))
*_i64(a,uint32(l0)+168)=ab
i=v
c:return i
e: *_i64(a,uint32(b)+188)=281474976776192
z=int32(*_u16(a,uint32(l0)+112))
n=z<<3
if n==0{goto b
}
A= *_i32(a,uint32(l0)+124)
B= *_i32(a,uint32(l0)+120)
base.MemoryCopy(m,A,B,n)
goto b
f: *_i32(a,uint32(b)+324)=d
*_i32(a,uint32(b)+320)=0
*_u8(a,uint32(b)+461)=uint8(j)
*_i64(a,uint32(b)+308)=12884901891
*_i32(a,uint32(b+428))=d
s= *_i32(a,uint32(b)+356)
*_i32(a,uint32(b+424))=s
*_i32(a,uint32(b)+316)=s
g=l0+112
V= *_i64(a,uint32(g))
*_i64(a,uint32(b)+124)=V
W= *_i64(a,uint32(g)+8)
*_i64(a,uint32(b)+132)=W
X= *_i64(a,uint32(g)+16)
*_i64(a,uint32(b)+140)=X
J= *_i32(a,uint32(g)+24)
*_i32(a,uint32(b)+148)=J
t=Fn30890(m,b,k)
a=m.M
K=m.ExcPending
if K!=0{goto h
}
if t!=0{goto i
}
d:N= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(N)+64)
O=int32(*_u8(a,uint32(u)))
P=int32(*_u8(a,uint32(b)+304))
Q=O|P<<5|4
*_u8(a,uint32(u))=uint8(Q)
goto g
h:return 0
i:L=int32(*_u8(a,uint32(b)+462))
if L!=0{i=t
goto c
}
goto d
goto d
}
func Fn31184(m*base.Module,l0 int32){a:=m.M
var b,y,z,h,A,B,C,D,E,i,e,j,k,F,l,G int32
var H,I,J,K,g,n,L,N,O,P,c,o,Q,R,p,S int32
var T,q,U,V,W,d,r,X,Y,s,Z,aa,t,ab,ac,ad int32
var ae,af,ag,u,ah,f,v,ai,aj,w,ak,al,x,am int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+96)
y= *_i32(a,uint32(l0))
Fn30730(m,b,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0))=0
h= *_i32(a,uint32(l0)+88)
if h!=0{goto d
}
e:D= *_i32(a,uint32(l0)+80)
Fn30730(m,b,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+80)=0
i= *_i32(a,uint32(l0)+68)
if i!=0{goto f
}
g:L= *_i32(a,uint32(l0)+76)
Fn30730(m,b,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+76)=0
O= *_i32(a,uint32(l0)+48)
if O!=0{goto h
}
i:V= *_i32(a,uint32(l0)+60)
if V!=0{goto j
}
k:ac= *_i32(a,uint32(l0)+52)
Fn30730(m,b,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+52)=0
ae= *_i32(a,uint32(l0)+64)
Fn30730(m,b,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l0)+64)=0
Fn30742(m,l0+108,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
u= *_i32(a,uint32(l0)+100)
ah= *_i32(a,uint32(l0)+104)
if ah!=0{goto l
}
x=u
m:Fn30730(m,b,x)
a=m.M
am=m.ExcPending
if am==0{*_i32(a,uint32(l0)+100)=0
goto c
}
a:return
d:Fn30742(m,h,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+88)
Fn30730(m,b,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+88)=0
goto e
f:e=12
j=0
k=i
n:F= *_i32(a,uint32(l0)+76)
l=F+e
G= *_i32(a,uint32(l-8))
if G==1{goto o
}
g=k
p:n=j+1
if uint32(n)<uint32(g){e=e+16
j=n
k=g
goto n
}
goto g
o:H= *_i32(a,uint32(l))
Fn30730(m,b,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(J+e))=0
K= *_i32(a,uint32(l0)+68)
g=K
goto p
h:P= *_i32(a,uint32(l0)+52)
c=P
o=0
q:Q= *_i32(a,uint32(c))
Fn30730(m,b,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(c))=0
p=c+24
S= *_i32(a,uint32(p))
Fn30730(m,b,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(p))=0
q=o+1
U= *_i32(a,uint32(l0)+48)
if uint32(q)<uint32(U){c=c+36
o=q
goto q
}
goto i
j:W= *_i32(a,uint32(l0)+64)
d=W
r=0
r:X= *_i32(a,uint32(d))
Fn30730(m,b,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(d))=0
s=d+24
Z= *_i32(a,uint32(s))
Fn30730(m,b,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(s))=0
t=r+1
ab= *_i32(a,uint32(l0)+60)
if uint32(t)<uint32(ab){d=d+36
r=t
goto r
}
goto k
l:f=u
v=0
s:ai= *_i32(a,uint32(f))
Fn30730(m,b,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(f))=0
w=v+1
ak= *_i32(a,uint32(l0)+104)
if uint32(w)<uint32(ak){f=f+16
v=w
goto s
}
al= *_i32(a,uint32(l0)+100)
x=al
goto m
}
func Fn31243(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,q,I,e,r,J,f,s,K,t,g,L,h,i,N int32
var O,j,k,u,v,d,l,w,P,Q,R,x,S,b,y,z int32
var c,n,o,A,B,C,p,D,T,U,V,W,E,X,F int32
G= *_i32(a,uint32(l1)+168)
if uint32(G)<uint32(l0+16){goto g
}
h:q=int32(*_u8(a,uint32(l0)+15))
I=int32(*_u8(a,uint32(l0)+14))
e=8
r=I<<(uint(e)%32)
J=int32(*_u8(a,uint32(l0)+13))
f=16
s=J<<(uint(f)%32)
K=int32(*_u8(a,uint32(l0)+12))
t=K<<24
g=q|(r|(s|t))
L= *_i32(a,uint32(l1)+168)
h= *_i32(a,uint32(l0)+4)
i=int32(uint32((base.I32_rotr(h,f)^h)&-16711936)>>(uint(e)%32))^base.I32_rotr(h,e)
if uint32(i)<uint32(f){goto b
}
if uint32(L-l0)<uint32(i){goto b
}
N=base.I32_div_u_s(i-16,int32(12))
if uint32(g)<=uint32(N){goto i
}
b:Fn30746(m,l1,8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i:if g==0{goto c
}
j= *_i32(a,uint32(l0)+24)
k= *_i32(a,uint32(l0)+16)
u=16
v= -16711936
d=8
l= *_i32(a,uint32(l0)+20)
w=int32(uint32((l^base.I32_rotr(l,u))&v)>>(uint(d)%32))^base.I32_rotr(l,d)
if uint32(w)<uint32(int32(uint32((k^base.I32_rotr(k,u))&v)>>(uint(d)%32))^base.I32_rotr(k,d)){goto j
}
k:Q= *_i32(a,uint32(l1)+172)
if Q==0{goto d
}
R= *_i32(a,uint32(l1)+180)
x=8
if uint32(int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(j,x))<uint32(R){goto d
}
Fn30746(m,l1,16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d:if g==1{goto c
}
b=l0+28
y=w
z=s+t+r+q-1
l:c=8
n= *_i32(a,uint32(b+c))
o= *_i32(a,uint32(b))
A=16
B= -16711936
C=int32(uint32((o^base.I32_rotr(o,A))&B)>>(uint(c)%32))^base.I32_rotr(o,c)
p= *_i32(a,uint32(b+4))
D=int32(uint32((p^base.I32_rotr(p,A))&B)>>(uint(c)%32))^base.I32_rotr(p,c)
if uint32(D)<uint32(C){goto m
}
n:if uint32(C)<=uint32(y){goto o
}
e:V= *_i32(a,uint32(l1)+172)
if V==0{goto f
}
W= *_i32(a,uint32(l1)+180)
E=8
if uint32(int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(n,E))<uint32(W){goto f
}
Fn30746(m,l1,16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f:F=z-1
if F!=0{b=b+12
y=D
z=F
goto l
}
c:return 0
g:Fn30746(m,l1,8)
a=m.M
H=m.ExcPending
if H==0{goto h
}
a:return 0
j:Fn30746(m,l1,8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto k
m:Fn30746(m,l1,8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto n
o:Fn30746(m,l1,8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
goto e
}
func Fn31776(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,G,d,H,e,I,s,J,K,t,L,N,k,O,u,P int32
var Q,R,v,l,n,S,b,T,U,V,W,X,Y,w,Z,h int32
var aa,x,ab,f,ac,ad,ae,af,ag,ah,ai,o,aj,ak,y,al int32
var z,am,A,c int32
var p,B,C,D,an,E int64
var q,F,i,r,g float64
j=0
G=m.G0
d=G-80
m.G0=d
H= *_i32(a,uint32(l2))
if j<H{c=j
goto a
}
e= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l0)+4)
s=Fn31756(m,I,l1,l2)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
K= *_i32(a,uint32(l2))
if 0<K{c=j
goto a
}
if s!=0{c=s
goto a
}
p=base.I64_extend_i32_s(l1)-1
B=p*365
if 0<l1{goto e
}
k=0-l1
O=base.I32_div_u_s(k,int32(400))
u= -1
P=base.I32_div_u_s(k,int32(100))
C=base.I64_extend_i32_s(1721422-int32(uint32(k)>>2))+base.I64_extend_i32_s(O^u)+B
D=base.I64_extend_i32_s(P^u)
f:if l1&3!=0{l=0
goto d
}
Q=base.I32_rem_s(l1,int32(100))
if Q!=0{l=12
goto d
}
R=base.I32_rem_s(l1,int32(400))
if R!=0{goto g
}
v=12
h:l=v
d:an=int64(*_i16(a,uint32(l<<1)+uint32(_consts[197])))
n=0
S= *_i32(a,uint32(l2))
if n<S{c=n
goto a
}
q=base.F64_mul(base.F64_convert_i64_s(an+(base.I64_extend_i32_s(int32(1))+C-D)-2440586),float64(8.64e+07))
b=d+8
if e!=0{goto i
}
F=base.F64_add(q,float64(-2.88e+07))
j:E=0
*_i64(a,uint32(b)+40)=E
*_f64(a,uint32(b))=F
*_i64(a,uint32(b)+48)=E
w=0
*_u8(a,uint32(b)+56)=uint8(w)
*_u8(a,uint32(b)+56)=uint8(w)
i=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(b)+32)=i
*_f64(a,uint32(b)+24)=i
*_f64(a,uint32(b)+16)=i
*_f64(a,uint32(b)+8)=i
Z=m.G0
h=Z-16
m.G0=h
*_i32(a,uint32(h)+12)=25833600
r=Fn31753(m,b,h+12,float64(4.71238898038469),float64(365.242191),1)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
x=16
m.G0=h+x
ab=m.G0
f=ab-x
m.G0=f
ac= *_i32(a,uint32(l2))
if 0<ac{g=float64(0)
goto c
}
if e!=0{goto k
}
g=base.F64_floor(base.F64_div(base.F64_add(r,float64(2.88e+07)),float64(8.64e+07)))
c:m.G0=f+16
o=0
aj= *_i32(a,uint32(l2))
if o<aj{c=o
goto a
}
if base.F64_lt(g,float64(-2.147483648e+09))|base.F64_gt(g,float64(2.147483647e+09))!=0{goto l
}
ak= *_i32(a,uint32(l0)+4)
y=base.I32_trunc_sat_f64_s(g)
Fn31757(m,ak,l1,y,l2)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
z=0
am= *_i32(a,uint32(l2))
if am<=z{goto m
}
A=z
n:c=A
a:m.G0=d+80
return c
b:return 0
e:t=base.I32_wrap_i64(p)
L=base.I32_div_u_s(t,int32(400))
N=base.I32_div_u_s(t,int32(100))
C=base.I64_extend_i32_u(L)+(B+int64(uint64(p)>>2)&1073741823)+1721423
D=base.I64_extend_i32_u(N)
goto f
g:v=0
goto h
i:T= *_i32(a,uint32(e))
U= *_i32(a,uint32(T)+24)
m.T0[U].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,e,q,0,d+8,d+76,l2)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
W= *_i32(a,uint32(l2))
if 0<W{c=n
goto a
}
X= *_i32(a,uint32(d)+76)
Y= *_i32(a,uint32(d)+8)
F=base.F64_sub(q,base.F64_convert_i32_s(X+Y))
goto j
k:ad= *_i32(a,uint32(e))
ae= *_i32(a,uint32(ad)+24)
m.T0[ae].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,e,r,0,f+12,f+8,l2)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag= *_i32(a,uint32(l2))
if 0<ag{g=float64(0)
goto c
}
ah= *_i32(a,uint32(f)+8)
ai= *_i32(a,uint32(f)+12)
g=base.F64_floor(base.F64_div(base.F64_add(r,base.F64_convert_i32_s(ah+ai)),float64(8.64e+07)))
goto c
l: *_i32(a,uint32(l2))=1
c=o
goto a
m:A=y
goto n
}
func Fn32481(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var H,b,I,j,c,J,K,L,N,d,k,O,P,Q,R,l int32
var S,T,n,o,p,e,q,U,V,W,X,r,Y,Z,s,t int32
var f,u,v,aa,w,ab,ac,g,x,ad,ae,af,ag,ah,y,z int32
var h,A,B,ai,C,aj,ak,i,D,al,am,an int32
var E,F,G int64
_=Q
H=m.G0
b=H-128
m.G0=b
Fn32474(m,b- -64,l1,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
E=0
*_i64(a,uint32(b)+56)=E
j=0
*_i32(a,uint32(b)+52)=j
*_u8(a,uint32(b)+16)=uint8(j)
*_i32(a,uint32(b)+12)=8
*_i32(a,uint32(b)+8)=b+20
*_i64(a,uint32(b))=E
c=Fn32464(m,l2,b,l3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+64)
if K==2{goto b
}
L= *_i32(a,uint32(c))
if L==2{goto b
}
N= *_i32(a,uint32(c)+4)
if 0<N{goto f
}
g:F= *_i64(a,uint32(c)+56)
G= *_i64(a,uint32(b)+120)
if G==0{goto c
}
if F==0{goto c
}
*_i32(a,uint32(l3))=1
T=17
*_u8(a,uint32(l0)+10)=uint8(T)
n=0
*_u16(a,uint32(l0)+8)=uint16(n)
*_i32(a,uint32(l0)+4)=n
*_i32(a,uint32(l0))=25849780
d:Y= *_i32(a,uint32(b)+52)
Fn33742(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s= *_i32(a,uint32(b)+4)
if 0<s{goto h
}
i:ad=int32(*_u8(a,uint32(b)+16))
if ad!=0{goto j
}
k:ag= *_i32(a,uint32(b)+116)
Fn33742(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
y= *_i32(a,uint32(b)+68)
if 0<y{goto l
}
m:al=int32(*_u8(a,uint32(b)+80))
if al!=0{goto n
}
e:m.G0=b+128
return
a:return
b: *_i32(a,uint32(l3))=1
X=17
*_u8(a,uint32(l0)+10)=uint8(X)
r=0
*_u16(a,uint32(l0)+8)=uint16(r)
*_i32(a,uint32(l0)+4)=r
*_i32(a,uint32(l0))=25849780
goto d
f:d=0
k=0
o:O= *_i32(a,uint32(c)+8)
P= *_i32(a,uint32(O+d))
Q=Fn32463(m,b- -64,P,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
l=k+1
S= *_i32(a,uint32(c)+4)
if l<S{d=d+4
k=l
goto o
}
goto g
c:o=base.I32_wrap_i64(G)
p=base.I32_wrap_i64(F)
if p<o{goto p
}
e=p
q: *_i64(a,uint32(b)+120)=base.I64_extend_i32_s(e)
q=0
U= *_i32(a,uint32(b)+68)
if base.B2i32(e==q)&base.B2i32(U<=1)==q{goto r
}
s:Fn32458(m,b- -64,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn32294(m,l0,b- -64)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto d
p:e=o
goto q
r: *_i32(a,uint32(b)+64)=1
goto s
h:t=0
f=t
u=t
v=s
t:aa= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(aa+f))
if w!=0{goto u
}
g=v
v:x=u+1
if x<g{f=f+4
u=x
v=g
goto t
}
goto i
u:Fn33742(m,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+4)
g=ac
goto v
j:ae= *_i32(a,uint32(b)+8)
Fn34280(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto k
l:z=0
h=z
A=z
B=y
w:ai= *_i32(a,uint32(b)+72)
C= *_i32(a,uint32(ai+h))
if C!=0{goto x
}
i=B
y:D=A+1
if D<i{h=h+4
A=D
B=i
goto w
}
goto m
x:Fn33742(m,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+68)
i=ak
goto y
n:am= *_i32(a,uint32(b)+72)
Fn34280(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto e
goto e
}
func Fn33049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,k,y,z,A,B,l,g,e,n,o,p,b,i,c,C int32
var D,E,F,q,G,H,I,r,J,K,f,h,s,L,N,O int32
var P,t,d,u,v,Q,R,S,T,w,U,x int32
_=R
if l3!=192{goto g
}
x=1
h:return x
g:j=192
if l3&j==j{goto i
}
e=l3
j:n=e&15
if l1<l2{goto k
}
o=l1
l:p=192
b=l1
m:i= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(i))
C= *_i32(a,uint32(c)+8)
if uint32(b)<=55295{goto n
}
if uint32(b)<=65535{goto o
}
if 1114111<uint32(b){f=128
goto a
}
H= *_i32(a,uint32(c)+32)
if H<=b{goto p
}
r= *_i32(a,uint32(c))
J=int32(*_u16(a,uint32(r+int32(uint32(b)>>10)&4194302)+uint32(_consts[198])))
K=int32(*_u16(a,uint32(r+int32(uint32(b)>>4)&126+J<<1)))
f=b&31+K<<2
a:h= *_i32(a,uint32(C+f<<2))
s=192
if h&s!=s{goto q
}
switch h&15-10{case 0:goto r
case 1:goto s
default:case 3:t= -1
goto t
}
q:t=h
t:d=t
c:if base.B2i32(e&p!=p)==0{goto u
}
v:u=192
if d&u==u{goto w
}
x:if d==e{goto d
}
Q= *_i32(a,uint32(l0)+8)
R=Fn35407(m,Q,b)
a=m.M
S=m.ExcPending
if S!=0{goto e
}
d:w=b+1
if o+1!=w{b=w
goto m
}
y:U= *_i32(a,uint32(l0)+80)
x=base.B2i32(U<=0)
goto h
i:k= *_i32(a,uint32(l0))
switch l3&15-10{case 0:goto z
case 1:goto A
default:case 3:l= -1
goto B
}
l=l3
B:g=l
f:if g==192{goto y
}
e=g
goto j
A:A= *_i32(a,uint32(k)+4)
B= *_i32(a,uint32(A))
g=B
goto f
z:y= *_i32(a,uint32(k)+4)
z= *_i32(a,uint32(y+int32(uint32(l3)>>11)&2097148))
g=z
goto f
k:o=l2
goto l
n:D= *_i32(a,uint32(c))
E=int32(*_u16(a,uint32(D+int32(uint32(b)>>4)&268435454)))
f=b&31+E<<2
goto a
o:F= *_i32(a,uint32(c))
if uint32(b)<56320{goto C
}
q=0
D:G=int32(*_u16(a,uint32(F+q+int32(uint32(b)>>4)&268435454)))
f=b&31+G<<2
goto a
C:q=640
goto D
p:I= *_i32(a,uint32(c)+36)
f=I
goto a
s:O= *_i32(a,uint32(i)+4)
P= *_i32(a,uint32(O))
d=P
goto c
r:L= *_i32(a,uint32(i)+4)
N= *_i32(a,uint32(L+int32(uint32(h)>>11)&2097148))
d=N
goto c
b:Fn33050(m,l0,b,e,d)
a=m.M
T=m.ExcPending
if T!=0{goto e
}
goto d
u:if 4<uint32(n){goto b
}
if int32(1)<<(uint(n)%32)&22==0{goto b
}
goto v
w:v=d&15
if 4<uint32(v){goto b
}
if int32(1)<<(uint(v)%32)&22==0{goto b
}
goto x
e:return 0
}
func Fn33264(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ac,e,ad,b,ae,af,F,ag,r,G,ah,ai,aj,H,ak,al int32
var I,am,an,ao,J,n,ap,K,aq,L,s,ar,as,at,au,t int32
var u,av,aw,ax,ay,v,N,O,c,d,az,i,aA,P,aB,aC int32
var aD,aE,aF,aG,j,aH,Q,aI,aJ,aK,R,aL,aM,aN,S,aO int32
var aP,k,aQ,aR,g,aS,aT,aU,aV,aW,aX,T,w,aY,aZ,f int32
var x,h,a0,a1,a2,a3,U,a4,a5,a6,V,a7,a8,l,o,W int32
var a9,ba,bb,bc,X,p,bd,be,bf,bg,y,z,bh,bi,bj,A int32
var bk,bl,bm,bn,q,bo,Y,bp,Z,B,bq,br,bs,bt,C,D int32
var bu,bv,bw,bx,E,aa,by,bz,bA,bB int32
var ab int64
_=bz
ac= *_i32(a,uint32(l3))
if 0<ac{goto g
}
e= *_i32(a,uint32(l0)+36)
ad=m.G0
b=ad-48
m.G0=b
ae= *_i32(a,uint32(l3))
if 0<ae{goto h
}
af= *_i32(a,uint32(l1)+16)
if af!=1{r=0
goto i
}
F= *_i32(a,uint32(l1)+44)
if F==0{r=1
goto i
}
ag= *_i32(a,uint32(F)+4)
r=base.B2i32(ag==0)
i:if r!=0{goto h
}
G=0
*_i32(a,uint32(b)+44)=G
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b))=26273368
if l1==G{goto p
}
ah=Fn35421(m,l1)
a=m.M
*_i32(a,uint32(b)+20)=ah-1
ai= *_i32(a,uint32(b)+16)
aj=Fn35401(m,ai)
a=m.M
*_i32(a,uint32(b)+40)=aj
H=0
*_i32(a,uint32(b)+32)=H
*_i64(a,uint32(b)+24)= -4294967296
ak= *_i32(a,uint32(b)+20)
if ak<H{goto j
}
al= *_i32(a,uint32(b)+16)
I=0
am=Fn35423(m,al,I)
a=m.M
*_i32(a,uint32(b)+32)=am
an= *_i32(a,uint32(b)+16)
ao=Fn35422(m,an,I)
a=m.M
*_i32(a,uint32(b)+28)=ao
j:J=0
*_i32(a,uint32(b)+12)=J
*_i32(a,uint32(b)+36)=J
n= *_i32(a,uint32(b)+32)
ap= *_i32(a,uint32(b)+28)
if n<=ap{goto q
}
K= *_i32(a,uint32(b)+24)
aq= *_i32(a,uint32(b)+20)
if K<aq{goto r
}
u= *_i32(a,uint32(b)+36)
av= *_i32(a,uint32(b)+40)
if av<=u{N=0
goto s
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=u+1
aw= *_i32(a,uint32(b)+16)
ax= *_i32(a,uint32(aw)+44)
ay=Fn35883(m,ax,u)
a=m.M
v=ay
k: *_i32(a,uint32(b)+12)=v
N=1
s:if N==0{goto l
}
O=e+60
t:c= *_i32(a,uint32(b)+4)
if c<0{goto l
}
d= *_i32(a,uint32(e)+16)
az= *_i32(a,uint32(d)+4)
if az!=0{goto u
}
Q= *_i32(a,uint32(d)+8)
if Q!=0{goto v
}
if 1114112<=uint32(c){goto w
}
g= *_i32(a,uint32(d)+52)
aS= *_i32(a,uint32(g)+uint32(_consts[199]))
if aS<=c{goto x
}
aW= *_i32(a,uint32(g)+uint32(_consts[200]))
if c&2096128==55296{goto y
}
aX= *_i32(a,uint32(g+int32(uint32(c)>>9)&8388604))
T=aX+int32(uint32(c)>>5)&63
z:w=2
aY= *_i32(a,uint32(g+T<<(uint(w)%32)+2176))
aZ= *_i32(a,uint32(aW+aY<<(uint(w)%32)+c&31<<(uint(w)%32)))
f=aZ
b:if f==192{goto A
}
if f&207!=199{goto f
}
y=int32(uint32(f)>>13)
z=0
if y<z{A=z
goto m
}
bh= *_i32(a,uint32(O)+4)
if bh<=y{A=z
goto m
}
bi= *_i32(a,uint32(O)+12)
bj= *_i32(a,uint32(bi+y<<2))
A=bj
m:bk= *_i32(a,uint32(e)+16)
bl= *_i32(a,uint32(A)+68)
Fn35851(m,bk,c,bl,l3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn35447(m,e+84,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
f:q= *_i32(a,uint32(b)+32)
bo= *_i32(a,uint32(b)+28)
if q<=bo{goto B
}
Y= *_i32(a,uint32(b)+24)
bp= *_i32(a,uint32(b)+20)
if Y<bp{goto C
}
D= *_i32(a,uint32(b)+36)
bu= *_i32(a,uint32(b)+40)
if bu<=D{aa=0
goto D
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=D+1
bv= *_i32(a,uint32(b)+16)
bw= *_i32(a,uint32(bv)+44)
bx=Fn35883(m,bw,D)
a=m.M
E=bx
n: *_i32(a,uint32(b)+12)=E
aa=1
D:if aa!=0{goto t
}
l:by=1
*_u8(a,uint32(e)+608)=uint8(by)
bz=Fn35724(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
h:m.G0=b+48
bB= *_i32(a,uint32(l3))
if bB<=0{goto g
}
*_i32(a,uint32(l2))=9063286
g:return
p: *_i32(a,uint32(b)+40)=0
ab=4294967295
*_i64(a,uint32(b)+20)=ab
*_i64(a,uint32(b)+28)=ab
goto j
q: *_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b)+32)=n+1
v=0
goto k
r:L=1
s=K+L
*_i32(a,uint32(b)+24)=s
ar= *_i32(a,uint32(b)+16)
as=Fn35423(m,ar,s)
a=m.M
*_i32(a,uint32(b)+32)=as
at= *_i32(a,uint32(b)+16)
au=Fn35422(m,at,s)
a=m.M
*_i32(a,uint32(b)+28)=au
t= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=t
*_i32(a,uint32(b)+32)=t+L
v=0
goto k
u:i= *_i32(a,uint32(d))
if uint32(c)<=55295{goto E
}
if uint32(c)<=65535{goto F
}
if 1114112<=uint32(c){goto G
}
aD= *_i32(a,uint32(d)+32)
if aD<=c{goto H
}
aF=int32(*_u16(a,uint32(i+int32(uint32(c)>>10)&4194302)+uint32(_consts[198])))
aG=int32(*_u16(a,uint32(i+int32(uint32(c)>>4)&126+aF<<1)))
j=c&31+aG<<2
c:aH=int32(*_u16(a,uint32(i+j<<1)))
f=aH
goto b
E:aA=int32(*_u16(a,uint32(i+int32(uint32(c)>>4)&268435454)))
j=c&31+aA<<2
goto c
F:if uint32(c)<56320{goto I
}
P=0
J:aB=int32(*_u16(a,uint32(i+P+int32(uint32(c)>>4)&268435454)))
j=c&31+aB<<2
goto c
I:P=640
goto J
G:aC= *_i32(a,uint32(d)+12)
j=aC+128
goto c
H:aE= *_i32(a,uint32(d)+36)
j=aE
goto c
v:if uint32(c)<=55295{goto K
}
if uint32(c)<=65535{goto L
}
if 1114111<uint32(c){k=128
goto d
}
aM= *_i32(a,uint32(d)+32)
if aM<=c{goto M
}
S= *_i32(a,uint32(d))
aO=int32(*_u16(a,uint32(S+int32(uint32(c)>>10)&4194302)+uint32(_consts[198])))
aP=int32(*_u16(a,uint32(S+int32(uint32(c)>>4)&126+aO<<1)))
k=c&31+aP<<2
d:aQ= *_i32(a,uint32(Q+k<<2))
f=aQ
goto b
K:aI= *_i32(a,uint32(d))
aJ=int32(*_u16(a,uint32(aI+int32(uint32(c)>>4)&268435454)))
k=c&31+aJ<<2
goto d
L:aK= *_i32(a,uint32(d))
if uint32(c)<56320{goto N
}
R=0
O:aL=int32(*_u16(a,uint32(aK+R+int32(uint32(c)>>4)&268435454)))
k=c&31+aL<<2
goto d
N:R=640
goto O
M:aN= *_i32(a,uint32(d)+36)
k=aN
goto d
w:aR= *_i32(a,uint32(d)+28)
f=aR
goto b
x:aT= *_i32(a,uint32(g)+uint32(_consts[200]))
aU= *_i32(a,uint32(g)+uint32(_consts[201]))
aV= *_i32(a,uint32(aT+aU<<2-16))
f=aV
goto b
y:T=int32(uint32(c)>>5)+320
goto z
A:x= *_i32(a,uint32(e)+8)
h= *_i32(a,uint32(x))
a0= *_i32(a,uint32(h)+8)
if uint32(c)<=55295{goto P
}
if uint32(c)<=65535{goto Q
}
if 1114111<uint32(c){l=128
goto e
}
a5= *_i32(a,uint32(h)+32)
if a5<=c{goto R
}
V= *_i32(a,uint32(h))
a7=int32(*_u16(a,uint32(V+int32(uint32(c)>>10)&4194302)+uint32(_consts[198])))
a8=int32(*_u16(a,uint32(V+int32(uint32(c)>>4)&126+a7<<1)))
l=c&31+a8<<2
e:o= *_i32(a,uint32(a0+l<<2))
W=192
if o&W!=W{goto S
}
switch o&15-10{case 0:goto T
case 1:goto U
default:case 3:X= -1
goto V
}
S:X=o
V:p=X
o:if p&206!=200{goto f
}
bd=Fn33232(m,e,c,p,0,l3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(e)+16)
Fn35851(m,bf,c,bd,l3)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto f
P:a1= *_i32(a,uint32(h))
a2=int32(*_u16(a,uint32(a1+int32(uint32(c)>>4)&268435454)))
l=c&31+a2<<2
goto e
Q:a3= *_i32(a,uint32(h))
if uint32(c)<56320{goto W
}
U=0
X:a4=int32(*_u16(a,uint32(a3+U+int32(uint32(c)>>4)&268435454)))
l=c&31+a4<<2
goto e
W:U=640
goto X
R:a6= *_i32(a,uint32(h)+36)
l=a6
goto e
U:bb= *_i32(a,uint32(x)+4)
bc= *_i32(a,uint32(bb))
p=bc
goto o
T:a9= *_i32(a,uint32(x)+4)
ba= *_i32(a,uint32(a9+int32(uint32(o)>>11)&2097148))
p=ba
goto o
a:return
B: *_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b)+32)=q+1
E=0
goto n
C:Z=1
B=Y+Z
*_i32(a,uint32(b)+24)=B
bq= *_i32(a,uint32(b)+16)
br=Fn35423(m,bq,B)
a=m.M
*_i32(a,uint32(b)+32)=br
bs= *_i32(a,uint32(b)+16)
bt=Fn35422(m,bs,B)
a=m.M
*_i32(a,uint32(b)+28)=bt
C= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=C
*_i32(a,uint32(b)+4)=C
*_i32(a,uint32(b)+32)=C+Z
E=0
goto n
}
func Fn33763(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,ap,aq,c,h,ar,as,at,B,au,av,i,aw,C,ax,ay int32
var az,D,j,k,aA,E,F,G,aB,aC,l,aD,H,aE,aF,aG int32
var I,n,aH,aI,J,aJ,aK,K,o,aL,L,aM,aN,p,aO,N int32
var aP,aQ,aR,O,q,P,aS,d,aT,aU,Q,b,R,aV,aW,r int32
var aX,S,aY,aZ,a0,T,s,e,a1,a2,t,U,a3,a4,V,W int32
var X,u,Y,v,Z,aa,a5,a6,a7,a8,ab,a9,ba,f int32
var w,ac,ad,ae,bb,x,af,ag,ah,bc,y,ai,aj,ak,bd,z int64
var al,am,an,be int64
var g,ao,bf,bg float64
A=0
ap= *_i32(a,uint32(l0)+80)
if l1<ap{f=A
goto b
}
aq= *_i32(a,uint32(l0)+84)
if aq<l1{f=A
goto b
}
c= *_i32(a,uint32(l0)+76)
h= *_i32(a,uint32(c)+24)
switch h{case 0:goto i
case 1:goto j
default:}
P= *_i32(a,uint32(c)+4)
aS= *_i32(a,uint32(l0)+76)
d= *_i32(a,uint32(aS)+8)
if h!=3{b=d
goto a
}
if P!=1{b=d
goto a
}
if d!=29{b=d
goto a
}
if l1&3!=0{goto k
}
aT=base.I32_rem_s(l1,int32(100))
if aT!=0{goto l
}
aU=base.I32_rem_s(l1,int32(400))
if aU!=0{goto m
}
Q=29
n:b=Q
a:z=base.I64_extend_i32_s(l1)-1
al=z*365
if 0<l1{goto o
}
r=0-l1
aX=base.I32_div_u_s(r,int32(400))
S= -1
aY=base.I32_div_u_s(r,int32(100))
am=base.I64_extend_i32_s(1721422-int32(uint32(r)>>2))+base.I64_extend_i32_s(aX^S)+al
an=base.I64_extend_i32_s(aY^S)
p:if l1&3!=0{s=0
goto c
}
aZ=base.I32_rem_s(l1,int32(100))
if aZ!=0{s=12
goto c
}
a0=base.I32_rem_s(l1,int32(400))
if a0!=0{goto q
}
T=12
r:s=T
c:be=int64(*_i16(a,uint32(P<<1+s<<1)+uint32(_consts[202])))
e=base.B2i32(h==3)
g=base.F64_convert_i64_s(be+(base.I64_extend_i32_s(b)+am-an)-2440586)
d:a1= *_i32(a,uint32(l0)+76)
a2= *_i32(a,uint32(a1)+12)
t=base.I32_trunc_sat_f64_s(g)
U=t+5
if-5<=t{goto s
}
a4=base.I32_div_u_s(-6-t,int32(7))
V=a4^ -1
t:W=U+V*-7
if W!=0{goto u
}
X=7
v:u=a2-X
if e!=0{goto w
}
Y=7
x:v=0
if e!=0{goto y
}
Z=base.B2i32(u<v)
z:if Z!=0{goto A
}
aa=v
B:ao=base.F64_add(g,base.F64_convert_i32_s(u+aa))
C:a5= *_i32(a,uint32(l0)+76)
a6= *_i32(a,uint32(a5)+20)
*_f64(a,uint32(l4))=base.F64_add(base.F64_mul(ao,float64(8.64e+07)),base.F64_convert_i32_s(a6))
a7= *_i32(a,uint32(l0)+76)
a8= *_i32(a,uint32(a7)+28)
if a8!=2{goto D
}
E:ab=1
a9= *_i32(a,uint32(l0)+76)
ba= *_i32(a,uint32(a9)+28)
if ba!=0{f=ab
goto b
}
bg= *_f64(a,uint32(l4))
*_f64(a,uint32(l4))=base.F64_sub(bg,base.F64_convert_i32_s(l3))
f=ab
b:return f
j:k= *_i32(a,uint32(c)+16)
aA= *_i32(a,uint32(l0)+76)
E= *_i32(a,uint32(aA)+4)
if 0<k{goto F
}
aH= *_i32(a,uint32(l0)+76)
aI= *_i32(a,uint32(aH)+4)
J=7
if l1&3!=0{o=0
goto e
}
aJ=base.I32_rem_s(l1,int32(100))
if aJ!=0{o=12
goto e
}
aK=base.I32_rem_s(l1,int32(400))
if aK!=0{goto G
}
K=12
H:o=K
e:aL=int32(*_i8(a,uint32(o+(aI+25843488))))
y=base.I64_extend_i32_s(l1)-1
ai=y*365
if 0<l1{goto I
}
p=0-l1
aO=base.I32_div_u_s(p,int32(400))
N= -1
aP=base.I32_div_u_s(p,int32(100))
aj=base.I64_extend_i32_s(1721422-int32(uint32(p)>>2))+base.I64_extend_i32_s(aO^N)+ai
ak=base.I64_extend_i32_s(aP^N)
J:if l1&3!=0{q=0
goto f
}
aQ=base.I32_rem_s(l1,int32(100))
if aQ!=0{q=12
goto f
}
aR=base.I32_rem_s(l1,int32(400))
if aR!=0{goto K
}
O=12
L:q=O
f:bd=int64(*_i16(a,uint32(E<<1+q<<1)+uint32(_consts[202])))
e=1
g=base.F64_add(base.F64_convert_i32_s(k*J+J),base.F64_convert_i64_s(bd+(base.I64_extend_i32_s(aL)+aj-ak)-2440586))
goto d
i:ar= *_i32(a,uint32(c)+4)
as= *_i32(a,uint32(l0)+76)
at= *_i32(a,uint32(as)+8)
w=base.I64_extend_i32_s(l1)-1
ac=w*365
if 0<l1{goto M
}
i=0-l1
aw=base.I32_div_u_s(i,int32(400))
C= -1
ax=base.I32_div_u_s(i,int32(100))
ad=base.I64_extend_i32_s(1721422-int32(uint32(i)>>2))+base.I64_extend_i32_s(aw^C)+ac
ae=base.I64_extend_i32_s(ax^C)
N:if l1&3!=0{j=0
goto g
}
ay=base.I32_rem_s(l1,int32(100))
if ay!=0{j=12
goto g
}
az=base.I32_rem_s(l1,int32(400))
if az!=0{goto O
}
D=12
P:j=D
g:bb=int64(*_i16(a,uint32(ar<<1+j<<1)+uint32(_consts[202])))
ao=base.F64_convert_i64_s(bb+(base.I64_extend_i32_s(at)+ad-ae)-2440586)
goto C
M:B=base.I32_wrap_i64(w)
au=base.I32_div_u_s(B,int32(400))
av=base.I32_div_u_s(B,int32(100))
ad=base.I64_extend_i32_u(au)+(ac+int64(uint64(w)>>2)&1073741823)+1721423
ae=base.I64_extend_i32_u(av)
goto N
O:D=0
goto P
F:F=7
x=base.I64_extend_i32_s(l1)-1
af=x*365
if 0<l1{goto Q
}
l=0-l1
aD=base.I32_div_u_s(l,int32(400))
H= -1
aE=base.I32_div_u_s(l,int32(100))
ag=base.I64_extend_i32_s(1721422-int32(uint32(l)>>2))+base.I64_extend_i32_s(aD^H)+af
ah=base.I64_extend_i32_s(aE^H)
R:if l1&3!=0{n=0
goto h
}
aF=base.I32_rem_s(l1,int32(100))
if aF!=0{n=12
goto h
}
aG=base.I32_rem_s(l1,int32(400))
if aG!=0{goto S
}
I=12
T:n=I
h:bc=int64(*_i16(a,uint32(E<<1+n<<1)+uint32(_consts[202])))
e=0
g=base.F64_add(base.F64_convert_i32_u(k*F-F),base.F64_convert_i64_s(bc+(base.I64_extend_i32_s(int32(1))+ag-ah)-2440586))
goto d
Q:G=base.I32_wrap_i64(x)
aB=base.I32_div_u_s(G,int32(400))
aC=base.I32_div_u_s(G,int32(100))
ag=base.I64_extend_i32_u(aB)+(af+int64(uint64(x)>>2)&1073741823)+1721423
ah=base.I64_extend_i32_u(aC)
goto R
S:I=0
goto T
G:K=0
goto H
I:L=base.I32_wrap_i64(y)
aM=base.I32_div_u_s(L,int32(400))
aN=base.I32_div_u_s(L,int32(100))
aj=base.I64_extend_i32_u(aM)+(ai+int64(uint64(y)>>2)&1073741823)+1721423
ak=base.I64_extend_i32_u(aN)
goto J
K:O=0
goto L
k:b=28
goto a
l:b=29
goto a
m:Q=28
goto n
o:R=base.I32_wrap_i64(z)
aV=base.I32_div_u_s(R,int32(400))
aW=base.I32_div_u_s(R,int32(100))
am=base.I64_extend_i32_u(aV)+(al+int64(uint64(z)>>2)&1073741823)+1721423
an=base.I64_extend_i32_u(aW)
goto p
q:T=0
goto r
s:a3=base.I32_div_u_s(U,int32(7))
V=a3
goto t
u:X=W
goto v
w:Y= -7
goto x
y:Z=base.B2i32(v<u)
goto z
A:aa=Y
goto B
D:bf= *_f64(a,uint32(l4))
*_f64(a,uint32(l4))=base.F64_sub(bf,base.F64_convert_i32_s(l2))
goto E
}
func Fn35153(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var N,d,i,j,e,b,O,t,y,P,z,u,c,k,f,A int32
var Q,B,v,l,n,C,D,p,E,F,o,G,H,I,g,q int32
var R,S,h,w,J,x,K,L,r,s int32
N= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l0)+16)
i=N-d
j= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+8)
b= *_i32(a,uint32(l1)+4)
O=int32(*_i8(a,uint32(b)+36))
if O<=0{c=e
k=i
f=d
goto a
}
t= *_i32(a,uint32(b)+44)
if t==0{c=e
k=i
f=d
goto a
}
if uint32(j)<=uint32(e){c=e
k=i
f=d
goto a
}
if i==0{goto g
}
if t&-2!=194{goto c
}
y=int32(*_i8(a,uint32(e)))
if-65<y{goto c
}
P=y|t<<6
*_u8(a,uint32(d))=uint8(P)
z=0
*_u8(a,uint32(b)+36)=uint8(z)
*_i32(a,uint32(b)+44)=z
u=1
c=e+u
k=i-u
f=d+u
a:if uint32(c)<uint32(j){goto h
}
v=j
i:if uint32(c)<uint32(v){goto j
}
g=c
q=f
k:R= *_i32(a,uint32(l2))
if 0<R{r=g
s=q
goto b
}
S= *_i32(a,uint32(l1)+12)
if uint32(S)<=uint32(g){r=g
s=q
goto b
}
h=int32(*_i8(a,uint32(g)))
*_u8(a,uint32(b)+37)=uint8(h)
w=1
*_u8(a,uint32(b)+36)=uint8(w)
*_i32(a,uint32(b)+44)=h&255
if 0<=h{x=w
goto d
}
if 50<uint32((h+62)&255){x=0
goto d
}
if 4294967279<uint32(h){goto l
}
J=2
m:x=base.B2i32(4294967263<uint32(h))+J
d: *_i32(a,uint32(b)+48)=x
r=g+w
s=q
b: *_i32(a,uint32(l0)+16)=s
*_i32(a,uint32(l1)+8)=r
return
c: *_i32(a,uint32(l2))= -127
return
g: *_i32(a,uint32(l2))=15
return
h:A=j-1
Q=int32(*_u8(a,uint32(A)))
if uint32((Q+62)&255)<51{goto n
}
B=j
o:v=B
goto i
n:B=A
goto o
e: *_i32(a,uint32(l2))=15
r=K
s=L
goto b
f: *_i32(a,uint32(l0)+16)=n
*_i32(a,uint32(l1)+8)=l
*_i32(a,uint32(l2))= -127
return
j:if k<=0{K=c
L=f
goto e
}
l=c
n=f
C=k+1
p:D=l+1
p=int32(*_i8(a,uint32(l)))
if 0<=p{goto q
}
if p&-2!= -62{goto f
}
E=int32(*_i8(a,uint32(D)))
if-65<E{goto f
}
F=E|p<<6
o=l+2
r: *_u8(a,uint32(n))=uint8(F)
if uint32(o)<uint32(v){goto s
}
g=o
q=n+1
goto k
q:F=p
o=D
goto r
s:G=1
H=n+G
I=C-G
if I<2{K=o
L=H
goto e
}
l=o
n=H
C=I
goto p
l:J=3
goto m
}
func Fn35167(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aV,aW,aX,b,aY,f,j,D,k,ak,aZ,a0,a1,a2,c,a3 int32
var g,l,E,al,am,a4,a5,a6,a7,n,an,ao,F,o,G,ap int32
var aq,a8,a9,H,I,ba,ar,p,bb,as,J,K,at,L,bc,bd int32
var be,bf,bg,au,bh,bi,bj,bk,q,av,aw,N,r,O,s,ax int32
var bl,bm,bn,bo,d,bp,h,t,P,ay,az,bq,br,bs,bt,u int32
var aA,aB,Q,v,R,aC,aD,bu,bv,S,T,bw,aE,w,bx,aF int32
var U,V,aG,W,by,bz,bA,bB,bC,aH,bD,bE,X,Y,bF,aI int32
var x,bG,aJ,Z,aa,y,ab,bH,bI,bJ,bK,e,bL,i,z,ac int32
var aK,aL,bM,bN,bO,bP,A,aM,aN,ad,B,ae,aO,aP,bQ,bR int32
var af,ag,bS,aQ,C,bT,aR,ah,ai,aS,aj,bU,bV,bW,bX,bY int32
var aT,bZ,b0,b1,b2,b3,aU,b4 int32
aV=m.G0
aW=m.G4
if aV-aW<65536{goto q
}
aX=m.G0
m.G0=aX-32
b=l1+l2
aY=0
*_u8(a,uint32(b))=uint8(aY)
f= -1
j=l0+l2<<10
r:D= *_i32(a,uint32(j))
k=int32(uint32(D)>>24)&127
ak=l1+k
aZ=int32(*_u8(a,uint32(ak)))
if aZ==255{goto s
}
t:if 0<=D{goto u
}
if uint32(D&14680064)<6291456{goto a
}
v:if f==254{goto w
}
f=f+1
j=j+4
goto r
q:base.Wasm_trap_unreachable()
for{}
b:b4=m.G0
m.G0=b4+32
return
x:bk=int32(*_u8(a,uint32(b)))
q=f+1
av=bk|int32(uint32(q)>>2)&1073741816
*_u8(a,uint32(b))=uint8(av)
aw=255
if uint32(q)<=254{goto y
}
aI=av
x=aw
z:bG=aI|int32(uint32(x)>>5)
*_u8(a,uint32(b))=uint8(bG)
if q<=x{goto A
}
B:goto b
s:a0=m.G0
a1=m.G4
if a0-a1<65536{goto C
}
a2=m.G0
m.G0=a2-32
c=l1+k
a3=0
*_u8(a,uint32(c))=uint8(a3)
g= -1
l=l0+k<<10
D:E= *_i32(a,uint32(l))
al=int32(uint32(E)>>24)&127
am=l1+al
a4=int32(*_u8(a,uint32(am)))
if a4==255{goto E
}
F:if 0<=E{goto G
}
if uint32(E&14680064)<6291456{goto c
}
H:if g==254{goto I
}
g=g+1
l=l+4
goto D
C:base.Wasm_trap_unreachable()
for{}
d:bh=m.G0
m.G0=bh+32
goto t
J:a7=int32(*_u8(a,uint32(c)))
n=g+1
an=a7|int32(uint32(n)>>2)&1073741816
*_u8(a,uint32(c))=uint8(an)
ao=255
if uint32(n)<=254{goto K
}
ar=an
p=ao
L:bb=ar|int32(uint32(p)>>5)
*_u8(a,uint32(c))=uint8(bb)
if n<=p{goto M
}
N:goto d
E:Fn35167(m,l0,l1,al)
a=m.M
goto F
c:goto J
G:a5=int32(*_i8(a,uint32(am)))
if a5<0{goto H
}
goto c
I:a6=192
*_u8(a,uint32(c))=uint8(a6)
goto d
K:F=k<<10+l0+1020
o=ao
O:G= *_i32(a,uint32(F))
ap=int32(uint32(G)>>24)&127
aq=l1+ap
a8=int32(*_u8(a,uint32(aq)))
if a8==255{goto P
}
Q:if 0<=G{goto R
}
if uint32(G&14680064)<6291456{I=o
goto e
}
S:H=o-1
if uint32(n)<uint32(H){F=F-4
o=H
goto O
}
I=H
e:ba=int32(*_u8(a,uint32(c)))
ar=ba
p=I
goto L
P:Fn35167(m,l0,l1,ap)
a=m.M
goto Q
R:a9=int32(*_i8(a,uint32(aq)))
if a9<0{goto S
}
I=o
goto e
M:as=p-g
J=l
T:K= *_i32(a,uint32(J))
at=int32(uint32(K)>>24)&127
L=l1+at
bc=int32(*_u8(a,uint32(L)))
if bc==255{goto U
}
V:if 0<=K{goto f
}
bd=int32(*_u8(a,uint32(L)))
be=bd|64
*_u8(a,uint32(L))=uint8(be)
if K&12582912!=0{goto f
}
bf=int32(*_u8(a,uint32(c)))
bg=bf|64
*_u8(a,uint32(c))=uint8(bg)
f:au=as-1
if au!=0{as=au
J=J+4
goto T
}
goto N
U:Fn35167(m,l0,l1,at)
a=m.M
goto V
a:goto x
u:bi=int32(*_i8(a,uint32(ak)))
if bi<0{goto v
}
goto a
w:bj=192
*_u8(a,uint32(b))=uint8(bj)
goto b
y:N=l2<<10+l0+1020
r=aw
W:O= *_i32(a,uint32(N))
s=int32(uint32(O)>>24)&127
ax=l1+s
bl=int32(*_u8(a,uint32(ax)))
if bl==255{goto X
}
Y:if 0<=O{goto Z
}
if uint32(O&14680064)<6291456{Y=r
goto g
}
aa:X=r-1
if uint32(q)<uint32(X){N=N-4
r=X
goto W
}
Y=X
g:bF=int32(*_u8(a,uint32(b)))
aI=bF
x=Y
goto z
X:bm=m.G0
bn=m.G4
if bm-bn<65536{goto ab
}
bo=m.G0
m.G0=bo-32
d=l1+s
bp=0
*_u8(a,uint32(d))=uint8(bp)
h= -1
t=l0+s<<10
ac:P= *_i32(a,uint32(t))
ay=int32(uint32(P)>>24)&127
az=l1+ay
bq=int32(*_u8(a,uint32(az)))
if bq==255{goto ad
}
ae:if 0<=P{goto af
}
if uint32(P&14680064)<6291456{goto h
}
ag:if h==254{goto ah
}
h=h+1
t=t+4
goto ac
ab:base.Wasm_trap_unreachable()
for{}
i:bD=m.G0
m.G0=bD+32
goto Y
ai:bt=int32(*_u8(a,uint32(d)))
u=h+1
aA=bt|int32(uint32(u)>>2)&1073741816
*_u8(a,uint32(d))=uint8(aA)
aB=255
if uint32(u)<=254{goto aj
}
aE=aA
w=aB
ak:bx=aE|int32(uint32(w)>>5)
*_u8(a,uint32(d))=uint8(bx)
if u<=w{goto al
}
am:goto i
ad:Fn35167(m,l0,l1,ay)
a=m.M
goto ae
h:goto ai
af:br=int32(*_i8(a,uint32(az)))
if br<0{goto ag
}
goto h
ah:bs=192
*_u8(a,uint32(d))=uint8(bs)
goto i
aj:Q=s<<10+l0+1020
v=aB
an:R= *_i32(a,uint32(Q))
aC=int32(uint32(R)>>24)&127
aD=l1+aC
bu=int32(*_u8(a,uint32(aD)))
if bu==255{goto ao
}
ap:if 0<=R{goto aq
}
if uint32(R&14680064)<6291456{T=v
goto j
}
ar:S=v-1
if uint32(u)<uint32(S){Q=Q-4
v=S
goto an
}
T=S
j:bw=int32(*_u8(a,uint32(d)))
aE=bw
w=T
goto ak
ao:Fn35167(m,l0,l1,aC)
a=m.M
goto ap
aq:bv=int32(*_i8(a,uint32(aD)))
if bv<0{goto ar
}
T=v
goto j
al:aF=w-h
U=t
as:V= *_i32(a,uint32(U))
aG=int32(uint32(V)>>24)&127
W=l1+aG
by=int32(*_u8(a,uint32(W)))
if by==255{goto at
}
au:if 0<=V{goto k
}
bz=int32(*_u8(a,uint32(W)))
bA=bz|64
*_u8(a,uint32(W))=uint8(bA)
if V&12582912!=0{goto k
}
bB=int32(*_u8(a,uint32(d)))
bC=bB|64
*_u8(a,uint32(d))=uint8(bC)
k:aH=aF-1
if aH!=0{aF=aH
U=U+4
goto as
}
goto am
at:Fn35167(m,l0,l1,aG)
a=m.M
goto au
Z:bE=int32(*_i8(a,uint32(ax)))
if bE<0{goto aa
}
Y=r
goto g
A:aJ=x-f
Z=j
av:aa= *_i32(a,uint32(Z))
y=int32(uint32(aa)>>24)&127
ab=l1+y
bH=int32(*_u8(a,uint32(ab)))
if bH==255{goto aw
}
ax:if 0<=aa{goto l
}
b0=int32(*_u8(a,uint32(ab)))
b1=b0|64
*_u8(a,uint32(ab))=uint8(b1)
if aa&12582912!=0{goto l
}
b2=int32(*_u8(a,uint32(b)))
b3=b2|64
*_u8(a,uint32(b))=uint8(b3)
l:aU=aJ-1
if aU!=0{aJ=aU
Z=Z+4
goto av
}
goto B
aw:bI=m.G0
bJ=m.G4
if bI-bJ<65536{goto ay
}
bK=m.G0
m.G0=bK-32
e=l1+y
bL=0
*_u8(a,uint32(e))=uint8(bL)
i= -1
z=l0+y<<10
az:ac= *_i32(a,uint32(z))
aK=int32(uint32(ac)>>24)&127
aL=l1+aK
bM=int32(*_u8(a,uint32(aL)))
if bM==255{goto aA
}
aB:if 0<=ac{goto aC
}
if uint32(ac&14680064)<6291456{goto m
}
aD:if i==254{goto aE
}
i=i+1
z=z+4
goto az
ay:base.Wasm_trap_unreachable()
for{}
n:bZ=m.G0
m.G0=bZ+32
goto ax
aF:bP=int32(*_u8(a,uint32(e)))
A=i+1
aM=bP|int32(uint32(A)>>2)&1073741816
*_u8(a,uint32(e))=uint8(aM)
aN=255
if uint32(A)<=254{goto aG
}
aQ=aM
C=aN
aH:bT=aQ|int32(uint32(C)>>5)
*_u8(a,uint32(e))=uint8(bT)
if A<=C{goto aI
}
aJ:goto n
aA:Fn35167(m,l0,l1,aK)
a=m.M
goto aB
m:goto aF
aC:bN=int32(*_i8(a,uint32(aL)))
if bN<0{goto aD
}
goto m
aE:bO=192
*_u8(a,uint32(e))=uint8(bO)
goto n
aG:ad=y<<10+l0+1020
B=aN
aK:ae= *_i32(a,uint32(ad))
aO=int32(uint32(ae)>>24)&127
aP=l1+aO
bQ=int32(*_u8(a,uint32(aP)))
if bQ==255{goto aL
}
aM:if 0<=ae{goto aN
}
if uint32(ae&14680064)<6291456{ag=B
goto o
}
aO:af=B-1
if uint32(A)<uint32(af){ad=ad-4
B=af
goto aK
}
ag=af
o:bS=int32(*_u8(a,uint32(e)))
aQ=bS
C=ag
goto aH
aL:Fn35167(m,l0,l1,aO)
a=m.M
goto aM
aN:bR=int32(*_i8(a,uint32(aP)))
if bR<0{goto aO
}
ag=B
goto o
aI:aR=C-i
ah=z
aP:ai= *_i32(a,uint32(ah))
aS=int32(uint32(ai)>>24)&127
aj=l1+aS
bU=int32(*_u8(a,uint32(aj)))
if bU==255{goto aQ
}
aR:if 0<=ai{goto p
}
bV=int32(*_u8(a,uint32(aj)))
bW=bV|64
*_u8(a,uint32(aj))=uint8(bW)
if ai&12582912!=0{goto p
}
bX=int32(*_u8(a,uint32(e)))
bY=bX|64
*_u8(a,uint32(e))=uint8(bY)
p:aT=aR-1
if aT!=0{aR=aT
ah=ah+4
goto aP
}
goto aJ
aQ:Fn35167(m,l0,l1,aS)
a=m.M
goto aR
}
func Fn35390(m*base.Module,l0 int32)int32{a:=m.M
var q,r,s,t,u,v,w,b,x,e,f,y,d,z,g,A int32
var h,B,C,i,D,E,F,G,j,k,H,l,I,n,J,o int32
var c,p int64
q= *_i32(a,uint32(l0))
if 0<q{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[204]))
if r==2{goto c
}
s=Fn35370(m,28251704)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto c
}
Fn34999(m,26,22871)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=0
*(*int64)(unsafe.Add(a,_consts[206]))=c
*(*int64)(unsafe.Add(a,_consts[207]))=c
v=28251712
*(*int64)(unsafe.Add(a,_consts[208]))=c
*(*int32)(unsafe.Add(a,_consts[209]))=v
w=28251736
*(*int64)(unsafe.Add(a,_consts[210]))=c
*(*int64)(unsafe.Add(a,_consts[211]))=c
*(*int64)(unsafe.Add(a,_consts[212]))=c
*(*int64)(unsafe.Add(a,_consts[213]))=c
*(*int64)(unsafe.Add(a,_consts[214]))=c
*(*int64)(unsafe.Add(a,_consts[215]))=c
*(*int32)(unsafe.Add(a,_consts[216]))=w
b=Fn34278(m,48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{goto e
}
f=0
*_i32(a,uint32(b)+40)=f
p=0
*_i64(a,uint32(b)+32)=p
*_i64(a,uint32(b)+20)=429496730600
*_i64(a,uint32(b)+12)=p
*_i64(a,uint32(b)+4)= -4294967296
*_i32(a,uint32(b))=26253436
y= *_i32(a,uint32(l0))
if f<y{goto d
}
d=Fn34278(m,16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if d==0{goto f
}
*_i64(a,uint32(d)+4)=1
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(d)+8)=1
g=0
*_i32(a,uint32(d)+12)=g
*_i32(a,uint32(d))=25988592
A= *_i32(a,uint32(b)+40)
*_i32(a,uint32(A)+12)=b
h=Fn35240(m,22872,22873,g,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+4)=h
C= *_i32(a,uint32(l0))
if!(0<C){*_i32(a,uint32(h)+16)=22874
}
d: *(*int32)(unsafe.Add(a,_consts[203]))=b
i= *_i32(a,uint32(l0))
if i<=0{k=i
goto g
}
D= *_i32(a,uint32(b))
E= *_i32(a,uint32(D)+4)
m.T0[E].(func(*base.Module,int32))(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0))
j=G
h: *(*int32)(unsafe.Add(a,_consts[203]))=0
k=j
g: *(*int32)(unsafe.Add(a,_consts[205]))=k
Fn35371(m,28251704)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b:I= *(*int32)(unsafe.Add(a,_consts[203]))
n=0
J= *_i32(a,uint32(l0))
if J<=n{goto i
}
o=n
j:return o
c:l= *(*int32)(unsafe.Add(a,_consts[205]))
if l<=0{goto b
}
*_i32(a,uint32(l0))=l
goto b
a:return 0
e:e=7
*_i32(a,uint32(l0))=e
j=e
goto h
f: *_i32(a,uint32(l0))=7
*_i32(a,uint32(b)+40)=0
goto d
i:o=I
goto j
}
func Fn35465(m*base.Module,l0 int32)int32{a:=m.M
var z,A,B,C,o,b,D,e,E,F,f,g,G,c,h,H int32
var I,J,K,p,i,q,j,r,k,s,l,t,n,u,L,v int32
var N,O,P,Q,R,S,T,U,w,V,x,W,y int32
var d int64
z= *_i32(a,uint32(l0))
if z<=0{goto g
}
y=0
h:return y
g:A= *(*int32)(unsafe.Add(a,_consts[217]))
if A==2{goto c
}
B=Fn35370(m,28251792)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto c
}
o= *_i32(a,uint32(l0))
if o<=0{goto i
}
w=o
j: *(*int32)(unsafe.Add(a,_consts[218]))=w
Fn35371(m,28251792)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d:W= *(*int32)(unsafe.Add(a,_consts[219]))
y=W
goto h
c:x= *(*int32)(unsafe.Add(a,_consts[218]))
if x<=0{goto d
}
*_i32(a,uint32(l0))=x
goto d
a:return 0
i:b=Fn34278(m,32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto k
}
d=0
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
e=Fn35224(m,0,8442964,8817398,22901,b,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b))=e
F= *_i32(a,uint32(l0))
if 0<F{goto b
}
f=0
if e==f{c=f
goto e
}
g= *_i32(a,uint32(e)+4)
if g==0{c=f
goto e
}
G=Fn35210(m,g)
a=m.M
c=G+g
e:h= *_i32(a,uint32(c))
if h<=39{goto l
}
H= *_i32(a,uint32(c)+4)
I=Fn35189(m,0,2,c+h,H-h,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+4)=I
K= *_i32(a,uint32(l0))
if 0<K{goto b
}
p= *_i32(a,uint32(c)+16)
i= *_i32(a,uint32(c)+20)
if p<i{goto m
}
q=0
n: *_i32(a,uint32(b)+8)=q
j= *_i32(a,uint32(c)+24)
if i<j{goto o
}
r=0
p: *_i32(a,uint32(b)+12)=r
k= *_i32(a,uint32(c)+28)
if j<k{goto q
}
s=0
r: *_i32(a,uint32(b)+16)=s
l= *_i32(a,uint32(c)+32)
if k<l{goto s
}
t=0
t: *_i32(a,uint32(b)+20)=t
n= *_i32(a,uint32(c)+36)
if l<n{goto u
}
u=0
v: *_i32(a,uint32(b)+24)=u
L= *_i32(a,uint32(c)+40)
if n<L{goto w
}
v=0
x: *_i32(a,uint32(b)+28)=v
b: *(*int32)(unsafe.Add(a,_consts[219]))=b
N= *_i32(a,uint32(l0))
if N<=0{goto f
}
O= *_i32(a,uint32(b))
Fn35230(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+4)
Fn34280(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn33742(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[219]))=0
f:Fn34999(m,20,22900)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0))
w=U
goto j
k: *_i32(a,uint32(l0))=7
*(*int32)(unsafe.Add(a,_consts[219]))=0
goto f
l: *_i32(a,uint32(l0))=3
goto b
m:q=c+p
goto n
o:r=c+i
goto p
q:s=c+j
goto r
s:t=c+k
goto t
u:u=c+l
goto v
w:v=c+n
goto x
}
func Fn35824(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,aE,J,n,U,aF,aG,K,w,o,L,x,aH,V,aI,aJ int32
var aK,W,y,X,aL,aM,Y,aN,aO,N,Z,h,i,aa,p,aP int32
var q,z,O,aQ,A,aR,ab,ac,c,d,P,ad,aS,ae,af,ag int32
var e,j,r,ah,aT,aU,Q,B,s,R,C,aV,ai,aW,aX,aY int32
var aj,D,ak,aZ,a0,al,a1,a2,S,am,an,ao,ap,aq int32
var ar,as,at,k,E,t,F,au,f,a3,av,aw,ax,ay,T,az int64
var G,b,a4,aA,aB,aC,l,H,u,I,aD,g,a5 int64
_=aP
v=0
aE= *_i32(a,uint32(l5))
if aE<=v{goto l
}
aq=v
m:return aq
l:if l4<0{goto g
}
if l2<l1{goto g
}
J=0
if base.B2i32(l3==J)&base.B2i32(l4!=J)==J{goto n
}
g: *_i32(a,uint32(l5))=1
return 0
n:ar=0
if l1<ar{f=ar
goto a
}
n= *_i32(a,uint32(l0)+60)
as= *_i64(a,uint32(l0)+16)
if l1<as{goto o
}
at= *_i64(a,uint32(l0)+80)
if 0<=at{f=at
goto a
}
K=base.I32_wrap_i64(l1)
if 2147483615<uint64(l1){goto p
}
w=K+32
q:o=base.I32_wrap_i64(as)
if o<w{goto r
}
y=o
s:if l1==0{t=l1
goto h
}
X=n+K<<1
aL=int32(*_u16(a,uint32(X)))
if aL&-1024!=56320{t=l1
goto h
}
aM=int32(*_u16(a,uint32(X-2)))
t=l1-base.I64_extend_i32_u(base.B2i32(aM&64512==55296))
h:if y==2147483647{goto t
}
aO=int32(*_u16(a,uint32(n+y<<1-2)))
N=y-base.B2i32(aO&64512==55296)
*_i32(a,uint32(l0)+44)=N
*_i32(a,uint32(l0)+28)=N
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(N)
f=t
a: *_u32(a,uint32(l0)+40)=uint32(f)
a3= *_i64(a,uint32(l0)+16)
if!(f<a3){}
Z= *_i32(a,uint32(l0)+48)
h= *_i32(a,uint32(l0)+40)
av= *_i64(a,uint32(l0)+80)
i=base.I32_wrap_i64(av)
if 0<=i{goto u
}
ay=0
if ay<l2{goto v
}
T=ay
w:if 2147483647<=T{goto x
}
az=T
y:p=base.I32_wrap_i64(az)
z:if p<=h{goto A
}
aP=base.B2i32(0<=i)
G=base.I64_extend_i32_s(h)
q=v
z=Z+h<<1
O=l3
B:if 0<=i{goto i
}
aQ=int32(*_u16(a,uint32(z)))
if aQ!=0{goto i
}
*_i64(a,uint32(l0)+16)=G
*_i64(a,uint32(l0)+80)=G
A=q+h
*_i32(a,uint32(l0)+44)=A
*_i32(a,uint32(l0)+28)=A
c=q
d=A
P=A
j:if d<=0{e=c
j=d
goto c
}
if uint32(P)<=uint32(d){e=c
j=d
goto c
}
ad=Z+d<<1
aS=int32(*_u16(a,uint32(ad-2)))
if aS&-1024!=55296{e=c
j=d
goto c
}
ae=int32(*_u16(a,uint32(ad)))
if ae&64512!=56320{e=c
j=d
goto c
}
if c<l4{goto C
}
ag=c
D:e=ag
j=d+1
c:b=base.I64_extend_i32_s(j)
a4= *_i64(a,uint32(l0)+16)
if b<=a4{goto E
}
aA=0
if b<aA{g=aA
goto b
}
r= *_i32(a,uint32(l0)+60)
aB= *_i64(a,uint32(l0)+16)
if b<aB{goto F
}
aC= *_i64(a,uint32(l0)+80)
if 0<=aC{g=aC
goto b
}
Q=base.I32_wrap_i64(b)
if 2147483615<uint64(b){goto G
}
B=Q+32
H:s=base.I32_wrap_i64(aB)
if s<B{goto I
}
D=s
J:if b==0{u=b
goto k
}
ak=r+Q<<1
aZ=int32(*_u16(a,uint32(ak)))
if aZ&-1024!=56320{u=b
goto k
}
a0=int32(*_u16(a,uint32(ak-2)))
u=b-base.I64_extend_i32_u(base.B2i32(a0&64512==55296))
k:if D==2147483647{goto K
}
a2=int32(*_u16(a,uint32(r+D<<1-2)))
S=D-base.B2i32(a2&64512==55296)
*_i32(a,uint32(l0)+44)=S
*_i32(a,uint32(l0)+28)=S
*_i64(a,uint32(l0)+16)=base.I64_extend_i32_s(S)
g=u
b: *_u32(a,uint32(l0)+40)=uint32(g)
a5= *_i64(a,uint32(l0)+16)
if!(g<a5){}
L:if l5==0{goto d
}
if e<0{goto d
}
am= *_i32(a,uint32(l5))
if 0<am{goto d
}
if e<l4{goto M
}
if l4==e{goto N
}
ao=15
O:ap=ao
P: *_i32(a,uint32(l5))=ap
d:aq=e
goto m
o:if l1==0{goto Q
}
U=n+base.I32_wrap_i64(l1)<<1
aF=int32(*_u16(a,uint32(U)))
if aF&-1024!=56320{goto R
}
aG=int32(*_u16(a,uint32(U-2)))
f=l1-base.I64_extend_i32_u(base.B2i32(aG&64512==55296))
goto a
Q:f=l1
goto a
R:f=l1
goto a
p:w=2147483647
goto q
r:L=n+o<<1
x=o
k=base.I64_extend_i32_s(o)
S:aH=int32(*_u16(a,uint32(L)))
if aH==0{goto T
}
W=x+1
if w!=W{L=L+2
x=W
k=k+1
goto S
}
y=w
goto s
T: *_i32(a,uint32(l0)+44)=x
*_i64(a,uint32(l0)+80)=k
*_i32(a,uint32(l0)+28)=x
if k<=l1{E=k
goto e
}
if l1==0{E=l1
goto e
}
V=n+K<<1
aI=int32(*_u16(a,uint32(V)))
if aI&-1024!=56320{E=l1
goto e
}
aJ=int32(*_u16(a,uint32(V-2)))
E=l1-base.I64_extend_i32_u(base.B2i32(aJ&64512==55296))
e: *_i64(a,uint32(l0)+16)=k
aK= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aK& -3
f=E
goto a
t:Y=2147483647
*_i32(a,uint32(l0)+44)=Y
F=2147483647
*_i64(a,uint32(l0)+80)=F
*_i32(a,uint32(l0)+28)=Y
*_i64(a,uint32(l0)+16)=F
aN= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aN& -3
if F<=t{goto U
}
au=t
V:f=au
goto a
U:au=F
goto V
u:aw=av&2147483647
if uint64(l2)<uint64(aw){goto W
}
ax=aw
X:if 0<=l2{goto Y
}
aa=0
Z:p=aa
goto z
W:ax=l2
goto X
Y:aa=base.I32_wrap_i64(ax)
goto Z
v:T=l2
goto w
x:az=2147483647
goto y
A:c=v
d=h
P=i
goto j
aa:c=p-h
d=p
P=i
goto j
i:if q<l4{goto ab
}
if 0<=i{goto ac
}
ad:ab=2
ac=q+1
if h-p+ac!=0{G=G+1
q=ac
z=z+ab
O=O+ab
goto B
}
ac:goto aa
ab:aR=int32(*_u16(a,uint32(z)))
*_u16(a,uint32(O))=uint16(aR)
goto ad
C:af=1
*_u16(a,uint32(l3+c<<(uint(af)%32)))=uint16(ae)
ag=c+af
goto D
E: *_i32(a,uint32(l0)+40)=j
goto L
F:if b==0{goto ae
}
ah=r+base.I32_wrap_i64(b)<<1
aT=int32(*_u16(a,uint32(ah)))
if aT&-1024!=56320{goto af
}
aU=int32(*_u16(a,uint32(ah-2)))
g=b-base.I64_extend_i32_u(base.B2i32(aU&64512==55296))
goto b
ae:g=b
goto b
af:g=b
goto b
G:B=2147483647
goto H
I:R=r+s<<1
C=s
l=base.I64_extend_i32_s(s)
ag:aV=int32(*_u16(a,uint32(R)))
if aV==0{goto ah
}
aj=C+1
if B!=aj{R=R+2
C=aj
l=l+1
goto ag
}
D=B
goto J
ah: *_i32(a,uint32(l0)+44)=C
*_i64(a,uint32(l0)+80)=l
*_i32(a,uint32(l0)+28)=C
if l<=b{H=l
goto f
}
if b==0{H=b
goto f
}
ai=r+Q<<1
aW=int32(*_u16(a,uint32(ai)))
if aW&-1024!=56320{H=b
goto f
}
aX=int32(*_u16(a,uint32(ai-2)))
H=b-base.I64_extend_i32_u(base.B2i32(aX&64512==55296))
f: *_i64(a,uint32(l0)+16)=l
aY= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aY& -3
g=H
goto b
K:al=2147483647
*_i32(a,uint32(l0)+44)=al
I=2147483647
*_i64(a,uint32(l0)+80)=I
*_i32(a,uint32(l0)+28)=al
*_i64(a,uint32(l0)+16)=I
a1= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=a1& -3
if I<=u{goto ai
}
aD=u
aj:g=aD
goto b
ai:aD=I
goto aj
M:an=0
*_u16(a,uint32(l3+e<<1))=uint16(an)
if am== -124{ap=an
goto P
}
goto d
N:ao= -124
goto O
}
func Fn35979(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,b,u,v,d,e,w,f,x,y,z,A,h,B,C,D int32
var E,F,G,H,I,i,j,g,k,J,l,n,o,K,L,N int32
var p,O,P,q,Q,R,c int32
var S,r,T,s,U,V int64
_=G
t=m.G0
b=t-352
m.G0=b
u=int32(*(*uint8)(unsafe.Add(a,_consts[220])))
if u&1!=0{goto g
}
h: *_i32(a,uint32(b)+72)=l1
if l3!=0{goto i
}
d=12801
j: *_u16(a,uint32(b)+76)=uint16(d)
if l2!=0{goto k
}
e= -1
d:w=0
*_u16(a,uint32(b)+78)=uint16(w)
f=Fn14047(m,b+72,1,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if f!= -1{goto e
}
y= *(*int32)(unsafe.Add(a,_consts[106]))
if y!=27{goto e
}
z= *_i32(a,uint32(l0))
A=int32(*_u8(a,uint32(z)+176))
if A&2!=0{goto d
}
b:c= -1
c:m.G0=b+352
return c
g:if l2!=0{goto l
}
r= -1
m: *_i64(a,uint32(b)+56)=r
*_i32(a,uint32(b)+48)=l1
Fn36001(m,1,9763846,b+48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto h
l:S= *_i64(a,uint32(l2))
r=S
goto m
a:return 0
i:d=12290
goto j
k:T= *_i64(a,uint32(l2))
s=1000
U= *_i64(a,uint32(l2)+8)
V=base.I64_div_s(U,s)
e=base.I32_wrap_i64(T*s+V)
goto d
n:h= -1
if f==h{c=h
goto c
}
if f|e==0{c= -2
goto c
}
B=int32(*_u16(a,uint32(b)+78))
if B&d!=0{goto o
}
Q=int32(*(*uint8)(unsafe.Add(a,_consts[220])))
if Q&1!=0{goto p
}
f: *(*int32)(unsafe.Add(a,_consts[106]))=73
goto b
e:goto n
o:C=int32(*(*uint8)(unsafe.Add(a,_consts[220])))
if C&1!=0{goto q
}
r: *_i32(a,uint32(b)+216)=128
E=Fn14028(m,l1,b+224,b+216)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto s
}
L=int32(*(*uint8)(unsafe.Add(a,_consts[220])))
if L&1!=0{goto t
}
u:p=0
O=Fn36102(m,l1,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O== -1{goto v
}
q=p
w:c=q
goto c
q: *_i32(a,uint32(b)+32)=l1
Fn36001(m,1,9773053,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto r
s:G=Fn14034(m,l1,b+223,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*(*uint8)(unsafe.Add(a,_consts[220])))
if I&1==0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[106]))
j=b+80
g=Fn37789(m,i)
a=m.M
k=Fn37997(m,g)
a=m.M
if 128<=uint32(k){goto x
}
l=k+1
if l!=0{goto y
}
z:n=0
A: *_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=l1
if n!=0{goto B
}
o=b+80
C: *_i32(a,uint32(b)+8)=o
Fn36001(m,1,9824020,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
x:base.MemoryCopy(m,j,g,int32(127))
J=0
*_u8(a,uint32(b+207))=uint8(J)
n=68
goto A
y:base.MemoryCopy(m,j,g,l)
goto z
B:o=8646096
goto C
t: *_i32(a,uint32(b)+16)=l1
Fn36001(m,1,9773315,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto u
v:q= -1
goto w
p:Fn36001(m,1,9725034,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto f
goto f
}
func Fn36274(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var X,Y,Z,g,aa,t,ab,ac,e,ad,ae,u,v,af,f,i int32
var ag,j,h,ah,ai,aj,ak,al,w,am,k,an,ao,d,ap,aq int32
var x,ar,as,at,y,au,z,A,B,l,n,av,aw,C,ax,D int32
var E,ay,F,G,b,c,az,H,aA,I,aB,J,aC,K,aD,L int32
var aE,N,aF,O,aG,o,P,Q,R,S,T,U,p,q,aH,r int32
var V,s,W,aI int32
X=m.G0
Y=m.G4
if X-Y<65536{goto g
}
Z=m.G0
m.G0=Z-32
g= *_i32(a,uint32(l2))
aa= *_i32(a,uint32(l0)+20)
t=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,g,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0))
e=m.T0[ac].(func(*base.Module,int32)int32)(m,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=e+ae
u=l1&1
if u&base.B2i32(127<uint32(t))!=0{goto b
}
v=0
af=m.G0
f=af-16
m.G0=f
*_i32(a,uint32(f)+12)=t
i=f+12
ag=Fn36264(m,i,2)
a=m.M
j=255
h=1
ah=int32(*_u16(a,uint32(ag&j<<(uint(h)%32))+uint32(_consts[221])))
ai=Fn36264(m,i,h)
a=m.M
aj=int32(*_u16(a,uint32(ai&j<<(uint(h)%32))+uint32(_consts[222])))
ak=Fn36264(m,i,v)
a=m.M
al=int32(*_u16(a,uint32(ak&j<<(uint(h)%32))+uint32(_consts[223])))
w=ah+aj+al
if 2248<uint32(w){d=v
goto c
}
am= *_i32(a,uint32(f)+12)
k=w<<3
an= *_i32(a,uint32(k)+uint32(_consts[224]))
if am==an{goto h
}
i:d=0
c:m.G0=f+16
if d==0{goto b
}
ap=int32(*_u16(a,uint32(d)+6))
switch ap-1{case 0:goto j
case 1:y=27951312
goto d
case 2:goto k
default:s= -400
}
e:W=s
l:aI=m.G0
m.G0=aI+32
return W
g:base.Wasm_trap_unreachable()
for{}
a:return 0
b:if e<=0{goto f
}
F=e&7
if 8<=uint32(e){goto m
}
S=l4
T=g
n:U=F
p=S
q=T
o:aH=int32(*_u8(a,uint32(q)))
*_u8(a,uint32(p))=uint8(aH)
r=1
V=U-r
if V!=0{U=V
p=p+r
q=q+r
goto o
}
f:s=e
goto e
h:ao=int32(*_i16(a,uint32(k)+uint32(_consts[225])))
if 0<=ao{d=k+26554112
goto c
}
goto i
d:au=int32(*_i16(a,uint32(d)+4))
z=0
A=z
B=z
l=l4
n=y+au<<2
p:av= *_i32(a,uint32(n))
aw= *_i32(a,uint32(l0)+28)
C=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,av,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
D=C+A
E=B+1
ay=int32(*_i16(a,uint32(d)+6))
if E<ay{A=D
B=E
l=l+C
n=n+4
goto p
}
s=D
goto e
k:y=27952384
goto d
j:aq=int32(*_i16(a,uint32(d)+4))
x= *_i32(a,uint32(aq<<2)+uint32(_consts[226]))
if base.B2i32(127<uint32(x))&u!=0{goto b
}
ar= *_i32(a,uint32(l0)+28)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,x,l4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
W=as
goto l
m:G=e&2147483640
b=l4
c=g
q:az=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(az)
H=1
aA=int32(*_u8(a,uint32(c+H)))
*_u8(a,uint32(b+H))=uint8(aA)
I=2
aB=int32(*_u8(a,uint32(c+I)))
*_u8(a,uint32(b+I))=uint8(aB)
J=3
aC=int32(*_u8(a,uint32(c+J)))
*_u8(a,uint32(b+J))=uint8(aC)
K=4
aD=int32(*_u8(a,uint32(c+K)))
*_u8(a,uint32(b+K))=uint8(aD)
L=5
aE=int32(*_u8(a,uint32(c+L)))
*_u8(a,uint32(b+L))=uint8(aE)
N=6
aF=int32(*_u8(a,uint32(c+N)))
*_u8(a,uint32(b+N))=uint8(aF)
O=7
aG=int32(*_u8(a,uint32(c+O)))
*_u8(a,uint32(b+O))=uint8(aG)
o=8
P=c+o
Q=b+o
R=G-o
if R!=0{G=R
b=Q
c=P
goto q
}
if F==0{goto f
}
S=Q
T=P
goto n
}
func Fn36911(m*base.Module,l0 int32,l1 int32){a:=m.M
var eo,b,bD,ep,bE,cP,cQ,F,bF,cR,a1,a2,a3,a4,a5,a6 int32
var a7,e,c,cS,cT,cU,cV,cW,cX,cY,cZ,c0,cv,cw,cx,cy int32
var cz,cA,cB,c1,c2,c3,c4,c5,c6,c7,c8,G,bG,c9,a8,a9 int32
var ba,bb,bc,bd,be,f,d,da,db,dc,dd,de,df,dg,dh,di int32
var cC,cD,cE,cF,cG,cH,cI,dj,dk,dl,dm,dn,do,dp,bH,dq int32
var eq,bf,aX,er,bI,es,et,eu,dr,ev,bg,aY,ew,bJ,ex,ey int32
var ez,ds int32
var aI,dt,du,dv,dw,dx,dy,dz,eA,eB,eC,eD,eE,eF,eG,eH int64
var eI,eJ,eK,aJ,g,h,i,bK,cJ,dA,eL,ag,ah,j,k,l int64
var cK,bh,H,eM,eN,dB,ai,I,eO,eP,dC,aj,J,eQ,eR,dD int64
var ak,K,eS,eT,dE,L,al,eU,eV,dF,N,am,eW,eX,dG,O int64
var an,eY,eZ,dH,P,ao,e0,e1,dI,Q,ap,e2,e3,dJ,R,aq int64
var e4,e5,dK,S,ar,e6,e7,dL,T,as,e8,e9,dM,at,aK,fa int64
var fb,dN,aT,aZ,fc,fd,dO,bi,bj,fe,ff,dP,dQ,fg,dR,bL int64
var n,o,p,bM,q,r,s,aL,bN,aU,bO,bk,bP,bQ,bl,bR int64
var bS,bm,bT,bU,bn,bV,bW,bo,bX,bY,bp,bq,bZ,cL,br,fh int64
var b0,fi,b1,fj,b2,fk,b3,fl,fm,fn,fo,fp,fq,fr,fs,ft int64
var fu,fv,fw,fx,fy,fz,fA,aM,b4,b5,b6,b7,b8,b9,ca,aN int64
var aO,dS,dT,dU,dV,dW,dX,dY,fB,fC,fD,fE,fF,fG,fH,fI int64
var fJ,fK,fL,aP,t,u,v,cb,cM,dZ,fM,au,av,w,x,y int64
var cN,bs,U,fN,fO,d0,aw,V,fP,fQ,d1,ax,W,fR,fS,d2 int64
var ay,X,fT,fU,d3,Y,az,fV,fW,d4,Z,aA,fX,fY,d5,aa int64
var aB,fZ,f0,d6,ab,aC,f1,f2,d7,ac,aD,f3,f4,d8,ad,aE int64
var f5,f6,d9,ae,aF,f7,f8,ea,af,aG,f9,ga,eb,aH,aQ,gb int64
var gc,ec,aV,a0,gd,ge,ed,bt,bu,gf,gg,ee,ef,gh,eg,cc int64
var z,A,B,cd,C,D,E,aR,ce,aW,cf,bv,cg,ch,bw,ci int64
var cj,bx,ck,cl,by,cm,cn,bz,co,cp,bA,bB,cq,cO,bC,gi int64
var cr,gj,cs,gk,ct,gl,cu,gm,gn,gp,gq,gr,gs,gt,gu,gv int64
var gw,gx,gy,gz,gA,gB,gC,aS,eh,ei,ej,ek,el,em,en int64
eo=m.G0
b=eo-704
m.G0=b
bD=l0+80
ep= *_i32(a,uint32(l0+72))
bE=int32(uint32(ep)>>3)&127
cP=bD+bE
if 112<=uint32(bE){cQ=128-bE
if cQ!=0{base.MemoryCopy(m,cP,int32(26718608),cQ)
}else{}
F=b+640
bF=0
for{aI= *_i64(a,uint32(bD+bF))
dt=56
du=65280
dv=40
dw=16711680
dx=24
dy=4278190080
dz=8
*_i64(a,uint32(b+bF))=aI<<(uint(dt)%64)|aI&du<<(uint(dv)%64)|(aI&dw<<(uint(dx)%64)|aI&dy<<(uint(dz)%64))|(int64(uint64(aI)>>(uint(dz)%64))&dy|int64(uint64(aI)>>(uint(dx)%64))&dw|(int64(uint64(aI)>>(uint(dv)%64))&du|int64(uint64(aI)>>(uint(dt)%64))))
cR=bF+8
if cR!=128{bF=cR
continue
}
break
break
}
eA= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(F)+56)=eA
eB= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(F)+48)=eB
eC= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(F)+40)=eC
eD= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(F)+32)=eD
eE= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(F)+24)=eE
eF= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(F)+16)=eF
eG= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(F)+8)=eG
eH= *_i64(a,uint32(l0))
*_i64(a,uint32(F))=eH
a1=b+680
a2=b+688
a3=b+672
a4=b+696
a5=b+664
a6=b+648
a7=b+656
e= -512
for{eI= *_i64(a,uint32(a4))
eJ= *_i64(a,uint32(e)+uint32(_consts[227]))
c=b+e
cS=c+512
eK= *_i64(a,uint32(cS))
aJ= *_i64(a,uint32(a3))
g=50
h=46
i=23
bK= *_i64(a,uint32(a1))
cJ= *_i64(a,uint32(a2))
dA=eI+(eJ+(eK+(base.I64_rotl(aJ,g)^base.I64_rotl(aJ,h)^base.I64_rotl(aJ,i)))+(aJ&(bK^cJ)^cJ))
eL= *_i64(a,uint32(a5))
ag=dA+eL
*_i64(a,uint32(a5))=ag
ah= *_i64(a,uint32(F))
j=36
k=30
l=25
cK= *_i64(a,uint32(a7))
bh= *_i64(a,uint32(a6))
H=base.I64_rotl(ah,j)^base.I64_rotl(ah,k)^base.I64_rotl(ah,l)+dA+((cK|bh)&ah|cK&bh)
*_i64(a,uint32(a4))=H
eM= *_i64(a,uint32(e)+uint32(_consts[228]))
cT=c+520
eN= *_i64(a,uint32(cT))
dB=eM+(eN+(cJ+(bK^ag&(bK^aJ))+(base.I64_rotl(ag,g)^base.I64_rotl(ag,h)^base.I64_rotl(ag,i))))
ai=cK+dB
*_i64(a,uint32(a7))=ai
I=H&(ah|bh)|ah&bh+dB+(base.I64_rotl(H,j)^base.I64_rotl(H,k)^base.I64_rotl(H,l))
*_i64(a,uint32(a2))=I
eO= *_i64(a,uint32(e)+uint32(_consts[229]))
cU=c+528
eP= *_i64(a,uint32(cU))
dC=eO+(bK+eP)+(aJ^ai&(ag^aJ))+(base.I64_rotl(ai,g)^base.I64_rotl(ai,h)^base.I64_rotl(ai,i))
aj=bh+dC
*_i64(a,uint32(a6))=aj
J=I&(ah|H)|ah&H+(base.I64_rotl(I,j)^base.I64_rotl(I,k)^base.I64_rotl(I,l))+dC
*_i64(a,uint32(a1))=J
eQ= *_i64(a,uint32(e)+uint32(_consts[230]))
cV=c+536
eR= *_i64(a,uint32(cV))
dD=eQ+(aJ+eR)+(aj&(ag^ai)^ag)+(base.I64_rotl(aj,g)^base.I64_rotl(aj,h)^base.I64_rotl(aj,i))
ak=ah+dD
*_i64(a,uint32(F))=ak
K=J&(H|I)|H&I+(base.I64_rotl(J,j)^base.I64_rotl(J,k)^base.I64_rotl(J,l))+dD
*_i64(a,uint32(a3))=K
eS= *_i64(a,uint32(e)+uint32(_consts[231]))
cW=c+544
eT= *_i64(a,uint32(cW))
dE=eS+(eT+ag)+(ak&(ai^aj)^ai)+(base.I64_rotl(ak,g)^base.I64_rotl(ak,h)^base.I64_rotl(ak,i))
L=dE+(K&(J|I)|J&I+(base.I64_rotl(K,j)^base.I64_rotl(K,k)^base.I64_rotl(K,l)))
*_i64(a,uint32(a5))=L
al=H+dE
*_i64(a,uint32(a4))=al
eU= *_i64(a,uint32(e)+uint32(_consts[232]))
cX=c+552
eV= *_i64(a,uint32(cX))
dF=eU+(eV+ai)+(al&(aj^ak)^aj)+(base.I64_rotl(al,g)^base.I64_rotl(al,h)^base.I64_rotl(al,i))
N=dF+(L&(K|J)|K&J+(base.I64_rotl(L,j)^base.I64_rotl(L,k)^base.I64_rotl(L,l)))
*_i64(a,uint32(a7))=N
am=dF+I
*_i64(a,uint32(a2))=am
eW= *_i64(a,uint32(e)+uint32(_consts[233]))
cY=c+560
eX= *_i64(a,uint32(cY))
dG=eW+(eX+aj)+(am&(ak^al)^ak)+(base.I64_rotl(am,g)^base.I64_rotl(am,h)^base.I64_rotl(am,i))
O=dG+(N&(K|L)|K&L+(base.I64_rotl(N,j)^base.I64_rotl(N,k)^base.I64_rotl(N,l)))
*_i64(a,uint32(a6))=O
an=J+dG
*_i64(a,uint32(a1))=an
eY= *_i64(a,uint32(e)+uint32(_consts[234]))
cZ=c+568
eZ= *_i64(a,uint32(cZ))
dH=eY+(eZ+ak)+(an&(am^al)^al)+(base.I64_rotl(an,g)^base.I64_rotl(an,h)^base.I64_rotl(an,i))
P=dH+(O&(N|L)|N&L+(base.I64_rotl(O,j)^base.I64_rotl(O,k)^base.I64_rotl(O,l)))
*_i64(a,uint32(F))=P
ao=K+dH
*_i64(a,uint32(a3))=ao
e0= *_i64(a,uint32(e)+uint32(_consts[235]))
c0=c+576
e1= *_i64(a,uint32(c0))
dI=e0+(e1+al)+(ao&(am^an)^am)+(base.I64_rotl(ao,g)^base.I64_rotl(ao,h)^base.I64_rotl(ao,i))
Q=dI+(P&(N|O)|N&O+(base.I64_rotl(P,j)^base.I64_rotl(P,k)^base.I64_rotl(P,l)))
*_i64(a,uint32(a4))=Q
ap=L+dI
*_i64(a,uint32(a5))=ap
e2= *_i64(a,uint32(e)+uint32(_consts[236]))
cv=c+584
e3= *_i64(a,uint32(cv))
dJ=e2+(e3+am)+(ap&(an^ao)^an)+(base.I64_rotl(ap,g)^base.I64_rotl(ap,h)^base.I64_rotl(ap,i))
R=dJ+(Q&(P|O)|P&O+(base.I64_rotl(Q,j)^base.I64_rotl(Q,k)^base.I64_rotl(Q,l)))
*_i64(a,uint32(a2))=R
aq=N+dJ
*_i64(a,uint32(a7))=aq
e4= *_i64(a,uint32(e)+uint32(_consts[237]))
cw=c+592
e5= *_i64(a,uint32(cw))
dK=e4+(an+e5)+(aq&(ao^ap)^ao)+(base.I64_rotl(aq,g)^base.I64_rotl(aq,h)^base.I64_rotl(aq,i))
S=dK+(R&(Q|P)|Q&P+(base.I64_rotl(R,j)^base.I64_rotl(R,k)^base.I64_rotl(R,l)))
*_i64(a,uint32(a1))=S
ar=dK+O
*_i64(a,uint32(a6))=ar
e6= *_i64(a,uint32(e)+uint32(_consts[238]))
cx=c+600
e7= *_i64(a,uint32(cx))
dL=e6+e7+ao+(ar&(aq^ap)^ap)+(base.I64_rotl(ar,g)^base.I64_rotl(ar,h)^base.I64_rotl(ar,i))
T=dL+(S&(Q|R)|Q&R+(base.I64_rotl(S,j)^base.I64_rotl(S,k)^base.I64_rotl(S,l)))
*_i64(a,uint32(a3))=T
as=P+dL
*_i64(a,uint32(F))=as
e8= *_i64(a,uint32(e)+uint32(_consts[239]))
cy=c+608
e9= *_i64(a,uint32(cy))
dM=e8+e9+ap+(as&(aq^ar)^aq)+(base.I64_rotl(as,g)^base.I64_rotl(as,h)^base.I64_rotl(as,i))
at=dM+(T&(S|R)|S&R+(base.I64_rotl(T,j)^base.I64_rotl(T,k)^base.I64_rotl(T,l)))
*_i64(a,uint32(a5))=at
aK=Q+dM
*_i64(a,uint32(a4))=aK
fa= *_i64(a,uint32(e)+uint32(_consts[240]))
cz=c+616
fb= *_i64(a,uint32(cz))
dN=fa+fb+aq+(aK&(as^ar)^ar)+(base.I64_rotl(aK,g)^base.I64_rotl(aK,h)^base.I64_rotl(aK,i))
aT=dN+(at&(S|T)|S&T+(base.I64_rotl(at,j)^base.I64_rotl(at,k)^base.I64_rotl(at,l)))
*_i64(a,uint32(a7))=aT
aZ=R+dN
*_i64(a,uint32(a2))=aZ
fc= *_i64(a,uint32(e)+uint32(_consts[241]))
cA=c+624
fd= *_i64(a,uint32(cA))
dO=fc+fd+ar+(aZ&(aK^as)^as)+(base.I64_rotl(aZ,g)^base.I64_rotl(aZ,h)^base.I64_rotl(aZ,i))
bi=dO+(aT&(T|at)|T&at+(base.I64_rotl(aT,j)^base.I64_rotl(aT,k)^base.I64_rotl(aT,l)))
*_i64(a,uint32(a6))=bi
bj=S+dO
*_i64(a,uint32(a1))=bj
fe= *_i64(a,uint32(e)+uint32(_consts[242]))
cB=c+632
ff= *_i64(a,uint32(cB))
dP=fe+ff+as+(bj&(aK^aZ)^aK)+(base.I64_rotl(bj,g)^base.I64_rotl(bj,h)^base.I64_rotl(bj,i))
dQ=dP+(bi&(aT|at)|aT&at+(base.I64_rotl(bi,j)^base.I64_rotl(bi,k)^base.I64_rotl(bi,l)))
*_i64(a,uint32(F))=dQ
*_i64(a,uint32(a3))=dP+T
if e!=0{fg= *_i64(a,uint32(cS))
dR= *_i64(a,uint32(cv))
bL= *_i64(a,uint32(cA))
n=45
o=3
p=6
bM= *_i64(a,uint32(cT))
q=63
r=56
s=7
aL=fg+(dR+(base.I64_rotl(bL,n)^base.I64_rotl(bL,o)^int64(uint64(bL)>>(uint(p)%64))))+(base.I64_rotl(bM,q)^base.I64_rotl(bM,r)^int64(uint64(bM)>>(uint(s)%64)))
*_i64(a,uint32(c+640))=aL
bN= *_i64(a,uint32(cw))
aU= *_i64(a,uint32(cB))
bO= *_i64(a,uint32(cU))
bk=bM+bN+(base.I64_rotl(aU,n)^base.I64_rotl(aU,o)^int64(uint64(aU)>>(uint(p)%64)))+(base.I64_rotl(bO,q)^base.I64_rotl(bO,r)^int64(uint64(bO)>>(uint(s)%64)))
*_i64(a,uint32(c+648))=bk
bP= *_i64(a,uint32(cx))
bQ= *_i64(a,uint32(cV))
bl=bO+(bP+(base.I64_rotl(aL,n)^base.I64_rotl(aL,o)^int64(uint64(aL)>>(uint(p)%64))))+(base.I64_rotl(bQ,q)^base.I64_rotl(bQ,r)^int64(uint64(bQ)>>(uint(s)%64)))
*_i64(a,uint32(c+656))=bl
bR= *_i64(a,uint32(cy))
bS= *_i64(a,uint32(cW))
bm=bQ+(bR+(base.I64_rotl(bk,n)^base.I64_rotl(bk,o)^int64(uint64(bk)>>(uint(p)%64))))+(base.I64_rotl(bS,q)^base.I64_rotl(bS,r)^int64(uint64(bS)>>(uint(s)%64)))
*_i64(a,uint32(c+664))=bm
bT= *_i64(a,uint32(cz))
bU= *_i64(a,uint32(cX))
bn=bS+(bT+(base.I64_rotl(bl,n)^base.I64_rotl(bl,o)^int64(uint64(bl)>>(uint(p)%64))))+(base.I64_rotl(bU,q)^base.I64_rotl(bU,r)^int64(uint64(bU)>>(uint(s)%64)))
*_i64(a,uint32(c+672))=bn
bV= *_i64(a,uint32(cA))
bW= *_i64(a,uint32(cY))
bo=bU+(bV+(base.I64_rotl(bm,n)^base.I64_rotl(bm,o)^int64(uint64(bm)>>(uint(p)%64))))+(base.I64_rotl(bW,q)^base.I64_rotl(bW,r)^int64(uint64(bW)>>(uint(s)%64)))
*_i64(a,uint32(c+680))=bo
bX= *_i64(a,uint32(cZ))
bY= *_i64(a,uint32(c0))
bp=bX+aL+(base.I64_rotl(bo,n)^base.I64_rotl(bo,o)^int64(uint64(bo)>>(uint(p)%64)))+(base.I64_rotl(bY,q)^base.I64_rotl(bY,r)^int64(uint64(bY)>>(uint(s)%64)))
*_i64(a,uint32(c+696))=bp
bq=bW+(aU+(base.I64_rotl(bn,n)^base.I64_rotl(bn,o)^int64(uint64(bn)>>(uint(p)%64))))+(base.I64_rotl(bX,q)^base.I64_rotl(bX,r)^int64(uint64(bX)>>(uint(s)%64)))
*_i64(a,uint32(c+688))=bq
bZ=dR+(base.I64_rotl(bN,q)^base.I64_rotl(bN,r)^int64(uint64(bN)>>(uint(s)%64)))+bl+(base.I64_rotl(bp,n)^base.I64_rotl(bp,o)^int64(uint64(bp)>>(uint(p)%64)))
*_i64(a,uint32(c+712))=bZ
cL= *_i64(a,uint32(cv))
br=bk+bY+(base.I64_rotl(bq,n)^base.I64_rotl(bq,o)^int64(uint64(bq)>>(uint(p)%64)))+(base.I64_rotl(cL,q)^base.I64_rotl(cL,r)^int64(uint64(cL)>>(uint(s)%64)))
*_i64(a,uint32(c+704))=br
fh= *_i64(a,uint32(cx))
b0=fh+(bn+(base.I64_rotl(bR,q)^base.I64_rotl(bR,r)^int64(uint64(bR)>>(uint(s)%64))))+(base.I64_rotl(bZ,n)^base.I64_rotl(bZ,o)^int64(uint64(bZ)>>(uint(p)%64)))
*_i64(a,uint32(c+728))=b0
fi= *_i64(a,uint32(cw))
b1=fi+(bm+(base.I64_rotl(bP,q)^base.I64_rotl(bP,r)^int64(uint64(bP)>>(uint(s)%64))))+(base.I64_rotl(br,n)^base.I64_rotl(br,o)^int64(uint64(br)>>(uint(p)%64)))
*_i64(a,uint32(c+720))=b1
fj= *_i64(a,uint32(cy))
b2=fj+(bo+(base.I64_rotl(bT,q)^base.I64_rotl(bT,r)^int64(uint64(bT)>>(uint(s)%64))))+(base.I64_rotl(b1,n)^base.I64_rotl(b1,o)^int64(uint64(b1)>>(uint(p)%64)))
*_i64(a,uint32(c+736))=b2
fk= *_i64(a,uint32(cz))
b3=fk+(bq+(base.I64_rotl(bV,q)^base.I64_rotl(bV,r)^int64(uint64(bV)>>(uint(s)%64))))+(base.I64_rotl(b0,n)^base.I64_rotl(b0,o)^int64(uint64(b0)>>(uint(p)%64)))
*_i64(a,uint32(c+744))=b3
*_i64(a,uint32(c+752))=bL+(base.I64_rotl(aU,q)^base.I64_rotl(aU,r)^int64(uint64(aU)>>(uint(s)%64)))+bp+(base.I64_rotl(b2,n)^base.I64_rotl(b2,o)^int64(uint64(b2)>>(uint(p)%64)))
fl= *_i64(a,uint32(cB))
*_i64(a,uint32(c+760))=fl+(br+(base.I64_rotl(aL,q)^base.I64_rotl(aL,r)^int64(uint64(aL)>>(uint(s)%64))))+(base.I64_rotl(b3,n)^base.I64_rotl(b3,o)^int64(uint64(b3)>>(uint(p)%64)))
e=e+128
continue
}
break
break
}
fm= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=fm+dQ
c1=l0+8
fn= *_i64(a,uint32(c1))
fo= *_i64(a,uint32(b+648))
*_i64(a,uint32(c1))=fn+fo
c2=l0+16
fp= *_i64(a,uint32(c2))
fq= *_i64(a,uint32(b+656))
*_i64(a,uint32(c2))=fp+fq
c3=l0+24
fr= *_i64(a,uint32(c3))
fs= *_i64(a,uint32(b+664))
*_i64(a,uint32(c3))=fr+fs
c4=l0+32
ft= *_i64(a,uint32(c4))
fu= *_i64(a,uint32(b+672))
*_i64(a,uint32(c4))=ft+fu
c5=l0+40
fv= *_i64(a,uint32(c5))
fw= *_i64(a,uint32(b+680))
*_i64(a,uint32(c5))=fv+fw
c6=l0+48
fx= *_i64(a,uint32(c6))
fy= *_i64(a,uint32(b+688))
*_i64(a,uint32(c6))=fx+fy
c7=l0+56
fz= *_i64(a,uint32(c7))
fA= *_i64(a,uint32(b+696))
*_i64(a,uint32(c7))=fz+fA
base.MemoryFill(m,bD,int32(0),int32(112))
}else{c8=112-bE
if c8==0{}else{base.MemoryCopy(m,cP,int32(26718608),c8)
}
}
aM= *_i64(a,uint32(l0- -64))
b4=56
b5=65280
b6=40
b7=16711680
b8=24
b9=4278190080
ca=8
*_i64(a,uint32(l0+192))=aM<<(uint(b4)%64)|aM&b5<<(uint(b6)%64)|(aM&b7<<(uint(b8)%64)|aM&b9<<(uint(ca)%64))|(int64(uint64(aM)>>(uint(ca)%64))&b9|int64(uint64(aM)>>(uint(b8)%64))&b7|(int64(uint64(aM)>>(uint(b6)%64))&b5|int64(uint64(aM)>>(uint(b4)%64))))
aN= *_i64(a,uint32(l0+72))
*_i64(a,uint32(l0+200))=aN<<(uint(b4)%64)|aN&b5<<(uint(b6)%64)|(aN&b7<<(uint(b8)%64)|aN&b9<<(uint(ca)%64))|(int64(uint64(aN)>>(uint(ca)%64))&b9|int64(uint64(aN)>>(uint(b8)%64))&b7|(int64(uint64(aN)>>(uint(b6)%64))&b5|int64(uint64(aN)>>(uint(b4)%64))))
G=b+640
bG=0
for{aO= *_i64(a,uint32(bD+bG))
dS=56
dT=65280
dU=40
dV=16711680
dW=24
dX=4278190080
dY=8
*_i64(a,uint32(b+bG))=aO<<(uint(dS)%64)|aO&dT<<(uint(dU)%64)|(aO&dV<<(uint(dW)%64)|aO&dX<<(uint(dY)%64))|(int64(uint64(aO)>>(uint(dY)%64))&dX|int64(uint64(aO)>>(uint(dW)%64))&dV|(int64(uint64(aO)>>(uint(dU)%64))&dT|int64(uint64(aO)>>(uint(dS)%64))))
c9=bG+8
if c9!=128{bG=c9
continue
}
break
break
}
fB= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(G)+56)=fB
fC= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(G)+48)=fC
fD= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(G)+40)=fD
fE= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(G)+32)=fE
fF= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(G)+24)=fF
fG= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(G)+16)=fG
fH= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(G)+8)=fH
fI= *_i64(a,uint32(l0))
*_i64(a,uint32(G))=fI
a8=b+680
a9=b+688
ba=b+672
bb=b+696
bc=b+664
bd=b+648
be=b+656
f= -512
for{fJ= *_i64(a,uint32(bb))
fK= *_i64(a,uint32(f)+uint32(_consts[227]))
d=b+f
da=d+512
fL= *_i64(a,uint32(da))
aP= *_i64(a,uint32(ba))
t=50
u=46
v=23
cb= *_i64(a,uint32(a8))
cM= *_i64(a,uint32(a9))
dZ=fJ+(fK+(fL+(base.I64_rotl(aP,t)^base.I64_rotl(aP,u)^base.I64_rotl(aP,v)))+(aP&(cb^cM)^cM))
fM= *_i64(a,uint32(bc))
au=dZ+fM
*_i64(a,uint32(bc))=au
av= *_i64(a,uint32(G))
w=36
x=30
y=25
cN= *_i64(a,uint32(be))
bs= *_i64(a,uint32(bd))
U=base.I64_rotl(av,w)^base.I64_rotl(av,x)^base.I64_rotl(av,y)+dZ+((cN|bs)&av|cN&bs)
*_i64(a,uint32(bb))=U
fN= *_i64(a,uint32(f)+uint32(_consts[228]))
db=d+520
fO= *_i64(a,uint32(db))
d0=fN+(fO+(cM+(cb^au&(cb^aP))+(base.I64_rotl(au,t)^base.I64_rotl(au,u)^base.I64_rotl(au,v))))
aw=cN+d0
*_i64(a,uint32(be))=aw
V=U&(av|bs)|av&bs+d0+(base.I64_rotl(U,w)^base.I64_rotl(U,x)^base.I64_rotl(U,y))
*_i64(a,uint32(a9))=V
fP= *_i64(a,uint32(f)+uint32(_consts[229]))
dc=d+528
fQ= *_i64(a,uint32(dc))
d1=fP+(cb+fQ)+(aP^aw&(au^aP))+(base.I64_rotl(aw,t)^base.I64_rotl(aw,u)^base.I64_rotl(aw,v))
ax=bs+d1
*_i64(a,uint32(bd))=ax
W=V&(av|U)|av&U+(base.I64_rotl(V,w)^base.I64_rotl(V,x)^base.I64_rotl(V,y))+d1
*_i64(a,uint32(a8))=W
fR= *_i64(a,uint32(f)+uint32(_consts[230]))
dd=d+536
fS= *_i64(a,uint32(dd))
d2=fR+(aP+fS)+(ax&(au^aw)^au)+(base.I64_rotl(ax,t)^base.I64_rotl(ax,u)^base.I64_rotl(ax,v))
ay=av+d2
*_i64(a,uint32(G))=ay
X=W&(U|V)|U&V+(base.I64_rotl(W,w)^base.I64_rotl(W,x)^base.I64_rotl(W,y))+d2
*_i64(a,uint32(ba))=X
fT= *_i64(a,uint32(f)+uint32(_consts[231]))
de=d+544
fU= *_i64(a,uint32(de))
d3=fT+(fU+au)+(ay&(aw^ax)^aw)+(base.I64_rotl(ay,t)^base.I64_rotl(ay,u)^base.I64_rotl(ay,v))
Y=d3+(X&(W|V)|W&V+(base.I64_rotl(X,w)^base.I64_rotl(X,x)^base.I64_rotl(X,y)))
*_i64(a,uint32(bc))=Y
az=U+d3
*_i64(a,uint32(bb))=az
fV= *_i64(a,uint32(f)+uint32(_consts[232]))
df=d+552
fW= *_i64(a,uint32(df))
d4=fV+(fW+aw)+(az&(ax^ay)^ax)+(base.I64_rotl(az,t)^base.I64_rotl(az,u)^base.I64_rotl(az,v))
Z=d4+(Y&(X|W)|X&W+(base.I64_rotl(Y,w)^base.I64_rotl(Y,x)^base.I64_rotl(Y,y)))
*_i64(a,uint32(be))=Z
aA=d4+V
*_i64(a,uint32(a9))=aA
fX= *_i64(a,uint32(f)+uint32(_consts[233]))
dg=d+560
fY= *_i64(a,uint32(dg))
d5=fX+(fY+ax)+(aA&(ay^az)^ay)+(base.I64_rotl(aA,t)^base.I64_rotl(aA,u)^base.I64_rotl(aA,v))
aa=d5+(Z&(X|Y)|X&Y+(base.I64_rotl(Z,w)^base.I64_rotl(Z,x)^base.I64_rotl(Z,y)))
*_i64(a,uint32(bd))=aa
aB=W+d5
*_i64(a,uint32(a8))=aB
fZ= *_i64(a,uint32(f)+uint32(_consts[234]))
dh=d+568
f0= *_i64(a,uint32(dh))
d6=fZ+(f0+ay)+(aB&(aA^az)^az)+(base.I64_rotl(aB,t)^base.I64_rotl(aB,u)^base.I64_rotl(aB,v))
ab=d6+(aa&(Z|Y)|Z&Y+(base.I64_rotl(aa,w)^base.I64_rotl(aa,x)^base.I64_rotl(aa,y)))
*_i64(a,uint32(G))=ab
aC=X+d6
*_i64(a,uint32(ba))=aC
f1= *_i64(a,uint32(f)+uint32(_consts[235]))
di=d+576
f2= *_i64(a,uint32(di))
d7=f1+(f2+az)+(aC&(aA^aB)^aA)+(base.I64_rotl(aC,t)^base.I64_rotl(aC,u)^base.I64_rotl(aC,v))
ac=d7+(ab&(Z|aa)|Z&aa+(base.I64_rotl(ab,w)^base.I64_rotl(ab,x)^base.I64_rotl(ab,y)))
*_i64(a,uint32(bb))=ac
aD=Y+d7
*_i64(a,uint32(bc))=aD
f3= *_i64(a,uint32(f)+uint32(_consts[236]))
cC=d+584
f4= *_i64(a,uint32(cC))
d8=f3+(f4+aA)+(aD&(aB^aC)^aB)+(base.I64_rotl(aD,t)^base.I64_rotl(aD,u)^base.I64_rotl(aD,v))
ad=d8+(ac&(ab|aa)|ab&aa+(base.I64_rotl(ac,w)^base.I64_rotl(ac,x)^base.I64_rotl(ac,y)))
*_i64(a,uint32(a9))=ad
aE=Z+d8
*_i64(a,uint32(be))=aE
f5= *_i64(a,uint32(f)+uint32(_consts[237]))
cD=d+592
f6= *_i64(a,uint32(cD))
d9=f5+(aB+f6)+(aE&(aC^aD)^aC)+(base.I64_rotl(aE,t)^base.I64_rotl(aE,u)^base.I64_rotl(aE,v))
ae=d9+(ad&(ac|ab)|ac&ab+(base.I64_rotl(ad,w)^base.I64_rotl(ad,x)^base.I64_rotl(ad,y)))
*_i64(a,uint32(a8))=ae
aF=d9+aa
*_i64(a,uint32(bd))=aF
f7= *_i64(a,uint32(f)+uint32(_consts[238]))
cE=d+600
f8= *_i64(a,uint32(cE))
ea=f7+f8+aC+(aF&(aE^aD)^aD)+(base.I64_rotl(aF,t)^base.I64_rotl(aF,u)^base.I64_rotl(aF,v))
af=ea+(ae&(ac|ad)|ac&ad+(base.I64_rotl(ae,w)^base.I64_rotl(ae,x)^base.I64_rotl(ae,y)))
*_i64(a,uint32(ba))=af
aG=ab+ea
*_i64(a,uint32(G))=aG
f9= *_i64(a,uint32(f)+uint32(_consts[239]))
cF=d+608
ga= *_i64(a,uint32(cF))
eb=f9+ga+aD+(aG&(aE^aF)^aE)+(base.I64_rotl(aG,t)^base.I64_rotl(aG,u)^base.I64_rotl(aG,v))
aH=eb+(af&(ae|ad)|ae&ad+(base.I64_rotl(af,w)^base.I64_rotl(af,x)^base.I64_rotl(af,y)))
*_i64(a,uint32(bc))=aH
aQ=ac+eb
*_i64(a,uint32(bb))=aQ
gb= *_i64(a,uint32(f)+uint32(_consts[240]))
cG=d+616
gc= *_i64(a,uint32(cG))
ec=gb+gc+aE+(aQ&(aG^aF)^aF)+(base.I64_rotl(aQ,t)^base.I64_rotl(aQ,u)^base.I64_rotl(aQ,v))
aV=ec+(aH&(ae|af)|ae&af+(base.I64_rotl(aH,w)^base.I64_rotl(aH,x)^base.I64_rotl(aH,y)))
*_i64(a,uint32(be))=aV
a0=ad+ec
*_i64(a,uint32(a9))=a0
gd= *_i64(a,uint32(f)+uint32(_consts[241]))
cH=d+624
ge= *_i64(a,uint32(cH))
ed=gd+ge+aF+(a0&(aQ^aG)^aG)+(base.I64_rotl(a0,t)^base.I64_rotl(a0,u)^base.I64_rotl(a0,v))
bt=ed+(aV&(af|aH)|af&aH+(base.I64_rotl(aV,w)^base.I64_rotl(aV,x)^base.I64_rotl(aV,y)))
*_i64(a,uint32(bd))=bt
bu=ae+ed
*_i64(a,uint32(a8))=bu
gf= *_i64(a,uint32(f)+uint32(_consts[242]))
cI=d+632
gg= *_i64(a,uint32(cI))
ee=gf+gg+aG+(bu&(aQ^a0)^aQ)+(base.I64_rotl(bu,t)^base.I64_rotl(bu,u)^base.I64_rotl(bu,v))
ef=ee+(bt&(aV|aH)|aV&aH+(base.I64_rotl(bt,w)^base.I64_rotl(bt,x)^base.I64_rotl(bt,y)))
*_i64(a,uint32(G))=ef
*_i64(a,uint32(ba))=ee+af
if f!=0{gh= *_i64(a,uint32(da))
eg= *_i64(a,uint32(cC))
cc= *_i64(a,uint32(cH))
z=45
A=3
B=6
cd= *_i64(a,uint32(db))
C=63
D=56
E=7
aR=gh+(eg+(base.I64_rotl(cc,z)^base.I64_rotl(cc,A)^int64(uint64(cc)>>(uint(B)%64))))+(base.I64_rotl(cd,C)^base.I64_rotl(cd,D)^int64(uint64(cd)>>(uint(E)%64)))
*_i64(a,uint32(d+640))=aR
ce= *_i64(a,uint32(cD))
aW= *_i64(a,uint32(cI))
cf= *_i64(a,uint32(dc))
bv=cd+ce+(base.I64_rotl(aW,z)^base.I64_rotl(aW,A)^int64(uint64(aW)>>(uint(B)%64)))+(base.I64_rotl(cf,C)^base.I64_rotl(cf,D)^int64(uint64(cf)>>(uint(E)%64)))
*_i64(a,uint32(d+648))=bv
cg= *_i64(a,uint32(cE))
ch= *_i64(a,uint32(dd))
bw=cf+(cg+(base.I64_rotl(aR,z)^base.I64_rotl(aR,A)^int64(uint64(aR)>>(uint(B)%64))))+(base.I64_rotl(ch,C)^base.I64_rotl(ch,D)^int64(uint64(ch)>>(uint(E)%64)))
*_i64(a,uint32(d+656))=bw
ci= *_i64(a,uint32(cF))
cj= *_i64(a,uint32(de))
bx=ch+(ci+(base.I64_rotl(bv,z)^base.I64_rotl(bv,A)^int64(uint64(bv)>>(uint(B)%64))))+(base.I64_rotl(cj,C)^base.I64_rotl(cj,D)^int64(uint64(cj)>>(uint(E)%64)))
*_i64(a,uint32(d+664))=bx
ck= *_i64(a,uint32(cG))
cl= *_i64(a,uint32(df))
by=cj+(ck+(base.I64_rotl(bw,z)^base.I64_rotl(bw,A)^int64(uint64(bw)>>(uint(B)%64))))+(base.I64_rotl(cl,C)^base.I64_rotl(cl,D)^int64(uint64(cl)>>(uint(E)%64)))
*_i64(a,uint32(d+672))=by
cm= *_i64(a,uint32(cH))
cn= *_i64(a,uint32(dg))
bz=cl+(cm+(base.I64_rotl(bx,z)^base.I64_rotl(bx,A)^int64(uint64(bx)>>(uint(B)%64))))+(base.I64_rotl(cn,C)^base.I64_rotl(cn,D)^int64(uint64(cn)>>(uint(E)%64)))
*_i64(a,uint32(d+680))=bz
co= *_i64(a,uint32(dh))
cp= *_i64(a,uint32(di))
bA=co+aR+(base.I64_rotl(bz,z)^base.I64_rotl(bz,A)^int64(uint64(bz)>>(uint(B)%64)))+(base.I64_rotl(cp,C)^base.I64_rotl(cp,D)^int64(uint64(cp)>>(uint(E)%64)))
*_i64(a,uint32(d+696))=bA
bB=cn+(aW+(base.I64_rotl(by,z)^base.I64_rotl(by,A)^int64(uint64(by)>>(uint(B)%64))))+(base.I64_rotl(co,C)^base.I64_rotl(co,D)^int64(uint64(co)>>(uint(E)%64)))
*_i64(a,uint32(d+688))=bB
cq=eg+(base.I64_rotl(ce,C)^base.I64_rotl(ce,D)^int64(uint64(ce)>>(uint(E)%64)))+bw+(base.I64_rotl(bA,z)^base.I64_rotl(bA,A)^int64(uint64(bA)>>(uint(B)%64)))
*_i64(a,uint32(d+712))=cq
cO= *_i64(a,uint32(cC))
bC=bv+cp+(base.I64_rotl(bB,z)^base.I64_rotl(bB,A)^int64(uint64(bB)>>(uint(B)%64)))+(base.I64_rotl(cO,C)^base.I64_rotl(cO,D)^int64(uint64(cO)>>(uint(E)%64)))
*_i64(a,uint32(d+704))=bC
gi= *_i64(a,uint32(cE))
cr=gi+(by+(base.I64_rotl(ci,C)^base.I64_rotl(ci,D)^int64(uint64(ci)>>(uint(E)%64))))+(base.I64_rotl(cq,z)^base.I64_rotl(cq,A)^int64(uint64(cq)>>(uint(B)%64)))
*_i64(a,uint32(d+728))=cr
gj= *_i64(a,uint32(cD))
cs=gj+(bx+(base.I64_rotl(cg,C)^base.I64_rotl(cg,D)^int64(uint64(cg)>>(uint(E)%64))))+(base.I64_rotl(bC,z)^base.I64_rotl(bC,A)^int64(uint64(bC)>>(uint(B)%64)))
*_i64(a,uint32(d+720))=cs
gk= *_i64(a,uint32(cF))
ct=gk+(bz+(base.I64_rotl(ck,C)^base.I64_rotl(ck,D)^int64(uint64(ck)>>(uint(E)%64))))+(base.I64_rotl(cs,z)^base.I64_rotl(cs,A)^int64(uint64(cs)>>(uint(B)%64)))
*_i64(a,uint32(d+736))=ct
gl= *_i64(a,uint32(cG))
cu=gl+(bB+(base.I64_rotl(cm,C)^base.I64_rotl(cm,D)^int64(uint64(cm)>>(uint(E)%64))))+(base.I64_rotl(cr,z)^base.I64_rotl(cr,A)^int64(uint64(cr)>>(uint(B)%64)))
*_i64(a,uint32(d+744))=cu
*_i64(a,uint32(d+752))=cc+(base.I64_rotl(aW,C)^base.I64_rotl(aW,D)^int64(uint64(aW)>>(uint(E)%64)))+bA+(base.I64_rotl(ct,z)^base.I64_rotl(ct,A)^int64(uint64(ct)>>(uint(B)%64)))
gm= *_i64(a,uint32(cI))
*_i64(a,uint32(d+760))=gm+(bC+(base.I64_rotl(aR,C)^base.I64_rotl(aR,D)^int64(uint64(aR)>>(uint(E)%64))))+(base.I64_rotl(cu,z)^base.I64_rotl(cu,A)^int64(uint64(cu)>>(uint(B)%64)))
f=f+128
continue
}
break
break
}
gn= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=gn+ef
dj=l0+8
gp= *_i64(a,uint32(dj))
gq= *_i64(a,uint32(b+648))
*_i64(a,uint32(dj))=gp+gq
dk=l0+16
gr= *_i64(a,uint32(dk))
gs= *_i64(a,uint32(b+656))
*_i64(a,uint32(dk))=gr+gs
dl=l0+24
gt= *_i64(a,uint32(dl))
gu= *_i64(a,uint32(b+664))
*_i64(a,uint32(dl))=gt+gu
dm=l0+32
gv= *_i64(a,uint32(dm))
gw= *_i64(a,uint32(b+672))
*_i64(a,uint32(dm))=gv+gw
dn=l0+40
gx= *_i64(a,uint32(dn))
gy= *_i64(a,uint32(b+680))
*_i64(a,uint32(dn))=gx+gy
do=l0+48
gz= *_i64(a,uint32(do))
gA= *_i64(a,uint32(b+688))
*_i64(a,uint32(do))=gz+gA
dp=l0+56
gB= *_i64(a,uint32(dp))
gC= *_i64(a,uint32(b+696))
*_i64(a,uint32(dp))=gB+gC
bH=0
for{aS= *_i64(a,uint32(l0+bH))
eh=56
ei=65280
ej=40
ek=16711680
el=24
em=4278190080
en=8
*_i64(a,uint32(l1+bH))=aS<<(uint(eh)%64)|aS&ei<<(uint(ej)%64)|(aS&ek<<(uint(el)%64)|aS&em<<(uint(en)%64))|(int64(uint64(aS)>>(uint(en)%64))&em|int64(uint64(aS)>>(uint(el)%64))&ek|(int64(uint64(aS)>>(uint(ej)%64))&ei|int64(uint64(aS)>>(uint(eh)%64))))
dq=bH+8
if dq!=64{bH=dq
continue
}
break
break
}
eq=m.G0
bf=eq-16
*_i32(a,uint32(bf)+12)=b
aX=0
for{er= *_i32(a,uint32(bf)+12)
bI=0
*_u8(a,uint32(er+aX))=uint8(bI)
es= *_i32(a,uint32(bf)+12)
*_u8(a,uint32(es+aX+1))=uint8(bI)
et= *_i32(a,uint32(bf)+12)
*_u8(a,uint32(et+aX+2))=uint8(bI)
eu= *_i32(a,uint32(bf)+12)
*_u8(a,uint32(eu+aX+3))=uint8(bI)
dr=aX+4
if 704!=dr{aX=dr
continue
}
break
break
}
ev=m.G0
bg=ev-16
*_i32(a,uint32(bg)+12)=l0
aY=0
for{ew= *_i32(a,uint32(bg)+12)
bJ=0
*_u8(a,uint32(ew+aY))=uint8(bJ)
ex= *_i32(a,uint32(bg)+12)
*_u8(a,uint32(ex+aY+1))=uint8(bJ)
ey= *_i32(a,uint32(bg)+12)
*_u8(a,uint32(ey+aY+2))=uint8(bJ)
ez= *_i32(a,uint32(bg)+12)
*_u8(a,uint32(ez+aY+3))=uint8(bJ)
ds=aY+4
if 208!=ds{aY=ds
continue
}
break
break
}
m.G0=b+704
return
}
func Fn37075(m*base.Module,l0 int32,l1 int32,l2 int32)int32{l:=m.M
var p,e,f,q,g,a,n,h,c,i,w,x,y,z,r,s int32
var A,b,o,j,d,k,B,C,D,E,t,F,G,H,u,I int32
var v,J,L,K,N int32
p=0
e=l2
f=p
q=p
g=p
d:a=int32(*(*int8)(unsafe.Add(l,uint32(e))))
n=1
h= -1
c=8
i=255
w=a-65
x=int32(uint32(a^16336+n^h)>>(uint(c)%32))&63|int32(uint32(a^16340+n^h)>>(uint(c)%32))&62|(a+185)&int32(uint32((a-123)&(a+65439^h))>>(uint(c)%32))&i|(a+4)&int32(uint32((a-58)&(a+65488^h))>>(uint(c)%32))&i|int32(uint32((a-91)&(w^h))>>(uint(c)%32))&w&i
y=int32(uint32((x-n)&(a^65470+n))>>(uint(c)%32))&i|x
if y!=i{goto e
}
E=e
t=f
F=q
f:G=0
if 4<uint32(t){u=G
goto a
}
H= -1
if F&int32(int64(H<<(uint(t)%32))^int64(H))!=0{u=G
goto a
}
*(*int32)(unsafe.Add(l,uint32(l1)))=g
u=E
a:return u
b:return 0
c:L= *(*int32)(unsafe.Add(l,uint32(l1)))
if uint32(L)<=uint32(g){goto b
}
K=I-2
N=int32(uint32(v)>>(uint(K)%32))
*(*uint8)(unsafe.Add(l,uint32(l0+g)))=uint8(N)
e=J
f=K
q=v
g=g+1
goto d
g:I=A
v=D+s<<6
J=e+2
goto c
e:z=1
r=e+z
s=y+q<<6
if uint32(z)<uint32(f){I=f
v=s
J=r
goto c
}
A=f+6
b=int32(*(*int8)(unsafe.Add(l,uint32(r))))
o=1
j= -1
d=8
k=255
B=b-65
C=int32(uint32(b^16336+o^j)>>(uint(d)%32))&63|int32(uint32(b^16340+o^j)>>(uint(d)%32))&62|(b+185)&int32(uint32((b-123)&(b+65439^j))>>(uint(d)%32))&k|(b+4)&int32(uint32((b-58)&(b+65488^j))>>(uint(d)%32))&k|int32(uint32((b-91)&(B^j))>>(uint(d)%32))&B&k
D=int32(uint32((C-o)&(b^65470+o))>>(uint(d)%32))&k|C
if D!=k{goto g
}
E=r
t=A
F=s
goto f
goto b
}
func Fn37135(m*base.Module,l0 int32)int32{a:=m.M
var D,f,E,k,F,o,l,b,g,u,p,G,v,H,w,I int32
var J,s,K,L,N,O,x,P,Q,R,S,d,T,n,c,h int32
var y,q,U,z,V,A,W,X,t,Y,Z,aa,ab,B,ac,ad int32
var ae,af,e,ag,i,j,ah,ai,aj,r,C int32
D=m.G0
f=D-16
m.G0=f
E= *_i32(a,uint32(l0)+8)
k=E
p:F=int32(*_u8(a,uint32(k)))
o=F-9
if 30<uint32(o){goto i
}
if int32(1)<<(uint(o)%32)&8388627!=0{goto q
}
if o==25{goto r
}
if o!=30{goto i
}
l=k+1
*_i32(a,uint32(l0)+8)=l
b=l
s:g=f+12
if b==0{goto j
}
if g==0{goto j
}
u=int32(*_i8(a,uint32(b)))
p=u&255
if u<0{goto t
}
*_i32(a,uint32(g))=1
d=p
f:if d<=255{goto u
}
if uint32(d)<55296{goto b
}
if 4294959105<uint32(d-65534){goto b
}
if 4293918720<=uint32(d-1114112){goto b
}
if uint32(d-57344)<8190{i=b
j=l
goto a
}
if uint32(d-65536)<1048576{i=b
j=l
goto a
}
k: *_i32(a,uint32(l0)+24)=1
r=0
h:m.G0=f+16
return r
q:C=k+1
*_i32(a,uint32(l0)+8)=C
k=C
goto p
a:ah=Fn15577(m,j,i-j)
a=m.M
ai=m.ExcPending
if ai!=0{goto v
}
aj= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0)+8)=i+aj
r=ah
goto h
r:n=k+1
*_i32(a,uint32(l0)+8)=n
c=n
w:h=f+12
if c==0{goto l
}
if h==0{goto l
}
y=int32(*_i8(a,uint32(c)))
q=y&255
if y<0{goto x
}
*_i32(a,uint32(h))=1
e=q
g:if e<=255{goto y
}
if uint32(e)<55296{goto c
}
if 4294959105<uint32(e-65534){goto c
}
if 4293918720<=uint32(e-1114112){goto c
}
if uint32(e-57344)<8190{i=c
j=n
goto a
}
if uint32(e-65536)<1048576{i=c
j=n
goto a
}
m: *_i32(a,uint32(l0)+24)=1
r=0
goto h
i: *_i32(a,uint32(l0)+24)=1
r=0
goto h
b:T= *_i32(a,uint32(f)+12)
b=b+T
goto s
z:if d==39{i=b
j=l
goto a
}
goto b
n:d= -1
goto f
d: *_i32(a,uint32(g))=0
goto n
j:if g==0{goto n
}
goto d
t:G=int32(*_i8(a,uint32(b)+1))
if-65<G{goto d
}
v=224
if p&v!=v{*_i32(a,uint32(g))=2
R=int32(*_u8(a,uint32(b)+1))
S=int32(*_u8(a,uint32(b)))
d=R&63|S&31<<6
goto f
}
H=int32(*_i8(a,uint32(b)+2))
if-65<H{goto d
}
w=240
if p&w!=w{*_i32(a,uint32(g))=3
O=int32(*_u8(a,uint32(b)+2))
x=63
P=int32(*_u8(a,uint32(b)+1))
Q=int32(*_u8(a,uint32(b)))
d=O&x|(P&x<<6|Q&15<<12)
goto f
}
if p&248!=240{goto d
}
I=int32(*_i8(a,uint32(b)+3))
if-65<I{goto d
}
*_i32(a,uint32(g))=4
J=int32(*_u8(a,uint32(b)+3))
s=63
K=int32(*_u8(a,uint32(b)+1))
L=int32(*_u8(a,uint32(b)))
N=int32(*_u8(a,uint32(b)+2))
d=J&s|(K&s<<12|L&7<<18|N&s<<6)
goto f
u:if 31<d{goto z
}
if 13<uint32(d){goto k
}
if int32(1)<<(uint(d)%32)&9728==0{goto k
}
goto b
c:ag= *_i32(a,uint32(f)+12)
c=c+ag
goto w
A:if e==34{i=c
j=n
goto a
}
goto c
o:e= -1
goto g
e: *_i32(a,uint32(h))=0
goto o
l:if h==0{goto o
}
goto e
x:U=int32(*_i8(a,uint32(c)+1))
if-65<U{goto e
}
z=224
if q&z!=z{*_i32(a,uint32(h))=2
ae=int32(*_u8(a,uint32(c)+1))
af=int32(*_u8(a,uint32(c)))
e=ae&63|af&31<<6
goto g
}
V=int32(*_i8(a,uint32(c)+2))
if-65<V{goto e
}
A=240
if q&A!=A{*_i32(a,uint32(h))=3
ab=int32(*_u8(a,uint32(c)+2))
B=63
ac=int32(*_u8(a,uint32(c)+1))
ad=int32(*_u8(a,uint32(c)))
e=ab&B|(ac&B<<6|ad&15<<12)
goto g
}
if q&248!=240{goto e
}
W=int32(*_i8(a,uint32(c)+3))
if-65<W{goto e
}
*_i32(a,uint32(h))=4
X=int32(*_u8(a,uint32(c)+3))
t=63
Y=int32(*_u8(a,uint32(c)+1))
Z=int32(*_u8(a,uint32(c)))
aa=int32(*_u8(a,uint32(c)+2))
e=X&t|(Y&t<<12|Z&7<<18|aa&t<<6)
goto g
y:if 31<e{goto A
}
if 13<uint32(e){goto m
}
if int32(1)<<(uint(e)%32)&9728==0{goto m
}
goto c
v:return 0
}
func Fn37207(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var cR,b,c,bf,ag,bg,ah,t,u,ai,aj,v,cS,bh,bi,k int32
var bj,bk,bl,bm,bn,w,ak,al,am,cT,bo,bp,an,bq,ao,x int32
var d,br,ap,y,z,aq,ar,A,cU,bs,bt,l,bu,bv,bw,bx int32
var by,B,bz,cV,as,at,au,cW,bA,bB,av,bC,aw,bD,C,e int32
var bE,ax,D,E,ay,az,F,cX,bF,bG,n,bH,bI,bJ,bK,bL int32
var G,aA,aB,aC,cY,bM,bN,aD,bO,aE,bP,bQ,H,f,bR,aF int32
var I,J,aG,aH,K,cZ,bS,bT,o,bU,bV,bW,bX,bY,L,aI int32
var aJ,aK,c0,bZ,b0,aL,b1,aM,b2,b3,N,g,b4,aN,O,P int32
var aO,aP,Q,c1,b5,b6,p,b7,b8,b9,ca,cb,R,aQ,aR,aS int32
var c2,cc,cd,aT,ce,aU,cf,cg,S,h,ch,aV,T,U,aW,aX int32
var V,c3,ci,cj,q,ck,cl,cm,cn,co,W,aY,aZ,a0,c4,cp int32
var cq,a1,cr,a2,cs,ct,c5,X,i,cu,a3,Y,Z,a4,a5,aa int32
var c6,cv,cw,r,cx,cy,cz,cA,cB,ab,a6,a7,a8,c7,cC,cD int32
var a9,cE,ba,cF,cG,c8,cH,c9,bb,cI,bc,ac,ad,bd,be,ae int32
var da,cJ,cK,s,cL,cM,cN,cO,cP,af,db,cQ,j int32
cR= *_i32(a,uint32(l1))
b=cR
c=0
C:bf=int32(*_u8(a,uint32(b)))
if bf!=39{goto D
}
*_i32(a,uint32(l1))=b+1
cV=int32(*_u8(a,uint32(b)+1))
if cV!=0{goto b
}
c:j= -1
a:return j
b:bb= *_i32(a,uint32(l1))
cI=0
if bb==cI{af=cI
goto E
}
bc=1
ac=bb
F:ad=int32(*_u8(a,uint32(ac)))
if ad==0{cM=ac
goto G
}
bd=ac+1
if 0<=base.I32_extend8_s(ad){s=bd
goto d
}
if ad&64==0{s=bd
goto d
}
be=ad
ae=bd
H:da=int32(*_u8(a,uint32(ae)))
if da==0{s=ae
goto d
}
cJ=1
cK=ae+cJ
if be&32!=0{be=be<<(uint(cJ)%32)
ae=cK
goto H
}
s=cK
d:cL=1
if cL<bc{bc=bc-cL
ac=s
goto F
}
cM=s
G:cN=cM-bb
cO=0
if cO<cN{goto I
}
cP=cO
J:af=cP
E:if af<=0{goto c
}
db= *_i32(a,uint32(l1))
cQ=db+af
*_i32(a,uint32(l1))=cQ
b=cQ
c=af+c
goto C
s:C= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l1))
bE=0
if e==bE{G=bE
goto K
}
ax=1
D=e
L:E=int32(*_u8(a,uint32(D)))
if E==0{bI=D
goto M
}
ay=D+1
if 0<=base.I32_extend8_s(E){n=ay
goto e
}
if E&64==0{n=ay
goto e
}
az=E
F=ay
N:cX=int32(*_u8(a,uint32(F)))
if cX==0{n=F
goto e
}
bF=1
bG=F+bF
if az&32!=0{az=az<<(uint(bF)%32)
F=bG
goto N
}
n=bG
e:bH=1
if bH<ax{ax=ax-bH
D=n
goto L
}
bI=n
M:bJ=bI-e
bK=0
if bK<bJ{goto O
}
bL=bK
P:G=bL
K:if 0<G{goto Q
}
R:H= *_i32(a,uint32(l0)+32)
f= *_i32(a,uint32(l1))
bR=0
if f==bR{L=bR
goto S
}
aF=1
I=f
T:J=int32(*_u8(a,uint32(I)))
if J==0{bV=I
goto U
}
aG=I+1
if 0<=base.I32_extend8_s(J){o=aG
goto f
}
if J&64==0{o=aG
goto f
}
aH=J
K=aG
V:cZ=int32(*_u8(a,uint32(K)))
if cZ==0{o=K
goto f
}
bS=1
bT=K+bS
if aH&32!=0{aH=aH<<(uint(bS)%32)
K=bT
goto V
}
o=bT
f:bU=1
if bU<aF{aF=aF-bU
I=o
goto T
}
bV=o
U:bW=bV-f
bX=0
if bX<bW{goto W
}
bY=bX
X:L=bY
S:if 0<L{goto Y
}
Z:N= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(l1))
b4=0
if g==b4{R=b4
goto aa
}
aN=1
O=g
ab:P=int32(*_u8(a,uint32(O)))
if P==0{b8=O
goto ac
}
aO=O+1
if 0<=base.I32_extend8_s(P){p=aO
goto g
}
if P&64==0{p=aO
goto g
}
aP=P
Q=aO
ad:c1=int32(*_u8(a,uint32(Q)))
if c1==0{p=Q
goto g
}
b5=1
b6=Q+b5
if aP&32!=0{aP=aP<<(uint(b5)%32)
Q=b6
goto ad
}
p=b6
g:b7=1
if b7<aN{aN=aN-b7
O=p
goto ab
}
b8=p
ac:b9=b8-g
ca=0
if ca<b9{goto ae
}
cb=ca
af:R=cb
aa:if 0<R{goto ag
}
ah:S= *_i32(a,uint32(l0)+36)
h= *_i32(a,uint32(l1))
ch=0
if h==ch{W=ch
goto ai
}
aV=1
T=h
aj:U=int32(*_u8(a,uint32(T)))
if U==0{cl=T
goto ak
}
aW=T+1
if 0<=base.I32_extend8_s(U){q=aW
goto h
}
if U&64==0{q=aW
goto h
}
aX=U
V=aW
al:c3=int32(*_u8(a,uint32(V)))
if c3==0{q=V
goto h
}
ci=1
cj=V+ci
if aX&32!=0{aX=aX<<(uint(ci)%32)
V=cj
goto al
}
q=cj
h:ck=1
if ck<aV{aV=aV-ck
T=q
goto aj
}
cl=q
ak:cm=cl-h
cn=0
if cn<cm{goto am
}
co=cn
an:W=co
ai:if W<=0{goto t
}
if h!=0{goto ao
}
if S!=0{goto ap
}
cs=0
aq:ct=cs
ar:if ct!=0{goto t
}
c5=int32(*_u8(a,uint32(l2)+25))
if c5!=0{goto c
}
cH=100
as:c9=1
*_u8(a,uint32(l2)+25)=uint8(c9)
*_i32(a,uint32(l2)+20)=cH
goto b
u:if bD==0{j=c
goto a
}
goto s
at:if d==x{goto i
}
if B<=0{goto i
}
if d==0{goto au
}
if x==0{goto av
}
as=d
at=x
au=B-1
aw:cW=int32(*_u8(a,uint32(as)))
bA=int32(*_u8(a,uint32(at)))
bB=cW-bA
if bB!=0{bC=bB
goto ax
}
if au==0{goto i
}
av=1
if bA!=0{as=as+av
at=at+av
au=au-av
goto aw
}
i:bC=0
ax:aw=bC
v:bD=aw
goto u
D:if bf==0{j=c
goto a
}
ag= *_i32(a,uint32(l0)+44)
bg=0
if b==bg{w=bg
goto ay
}
ah=1
t=b
az:u=int32(*_u8(a,uint32(t)))
if u==0{bk=t
goto aA
}
ai=t+1
if 0<=base.I32_extend8_s(u){k=ai
goto j
}
if u&64==0{k=ai
goto j
}
aj=u
v=ai
aB:cS=int32(*_u8(a,uint32(v)))
if cS==0{k=v
goto j
}
bh=1
bi=v+bh
if aj&32!=0{aj=aj<<(uint(bh)%32)
v=bi
goto aB
}
k=bi
j:bj=1
if bj<ah{ah=ah-bj
t=k
goto az
}
bk=k
aA:bl=bk-b
bm=0
if bm<bl{goto aC
}
bn=bm
aD:w=bn
ay:if 0<w{goto aE
}
aF:x= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l1))
br=0
if d==br{B=br
goto aG
}
ap=1
y=d
aH:z=int32(*_u8(a,uint32(y)))
if z==0{bv=y
goto aI
}
aq=y+1
if 0<=base.I32_extend8_s(z){l=aq
goto k
}
if z&64==0{l=aq
goto k
}
ar=z
A=aq
aJ:cU=int32(*_u8(a,uint32(A)))
if cU==0{l=A
goto k
}
bs=1
bt=A+bs
if ar&32!=0{ar=ar<<(uint(bs)%32)
A=bt
goto aJ
}
l=bt
k:bu=1
if bu<ap{ap=ap-bu
y=l
goto aH
}
bv=l
aI:bw=bv-d
bx=0
if bx<bw{goto aK
}
by=bx
aL:B=by
aG:if B<=0{goto s
}
if d!=0{goto at
}
if x!=0{goto aM
}
bz=0
aN:bD=bz
goto u
aC:bn=bl
goto aD
aE:if b==ag{goto l
}
if w<=0{goto l
}
if b==0{goto aO
}
if ag==0{goto aP
}
ak=b
al=ag
am=w-1
aQ:cT=int32(*_u8(a,uint32(ak)))
bo=int32(*_u8(a,uint32(al)))
bp=cT-bo
if bp!=0{bq=bp
goto aR
}
if am==0{goto l
}
an=1
if bo!=0{ak=ak+an
al=al+an
am=am-an
goto aQ
}
l:bq=0
aR:ao=bq
w:if ao==0{j=c
goto a
}
goto aF
aO:ao= -1
goto w
aP:ao=1
goto w
aK:by=bw
goto aL
aM:bz= -1
goto aN
au:aw= -1
goto v
av:aw=1
goto v
O:bL=bJ
goto P
Q:if e!=0{goto aS
}
if C!=0{goto aT
}
bP=0
aU:bQ=bP
aV:if bQ==0{j=c
goto a
}
goto R
aS:if e==C{goto m
}
if G<=0{goto m
}
if e==0{goto aW
}
if C==0{goto aX
}
aA=e
aB=C
aC=G-1
aY:cY=int32(*_u8(a,uint32(aA)))
bM=int32(*_u8(a,uint32(aB)))
bN=cY-bM
if bN!=0{bO=bN
goto aZ
}
if aC==0{goto m
}
aD=1
if bM!=0{aA=aA+aD
aB=aB+aD
aC=aC-aD
goto aY
}
m:bO=0
aZ:aE=bO
x:bQ=aE
goto aV
aW:aE= -1
goto x
aX:aE=1
goto x
aT:bP= -1
goto aU
W:bY=bW
goto X
Y:if f!=0{goto a0
}
if H!=0{goto a1
}
b2=0
a2:b3=b2
a3:if b3==0{j=c
goto a
}
goto Z
a0:if f==H{goto n
}
if L<=0{goto n
}
if f==0{goto a4
}
if H==0{goto a5
}
aI=f
aJ=H
aK=L-1
a6:c0=int32(*_u8(a,uint32(aI)))
bZ=int32(*_u8(a,uint32(aJ)))
b0=c0-bZ
if b0!=0{b1=b0
goto a7
}
if aK==0{goto n
}
aL=1
if bZ!=0{aI=aI+aL
aJ=aJ+aL
aK=aK-aL
goto a6
}
n:b1=0
a7:aM=b1
y:b3=aM
goto a3
a4:aM= -1
goto y
a5:aM=1
goto y
a1:b2= -1
goto a2
ae:cb=b9
goto af
ag:if g!=0{goto a8
}
if N!=0{goto a9
}
cf=0
ba:cg=cf
bb:if cg==0{j=c
goto a
}
goto ah
a8:if g==N{goto o
}
if R<=0{goto o
}
if g==0{goto bc
}
if N==0{goto bd
}
aQ=g
aR=N
aS=R-1
be:c2=int32(*_u8(a,uint32(aQ)))
cc=int32(*_u8(a,uint32(aR)))
cd=c2-cc
if cd!=0{ce=cd
goto bf
}
if aS==0{goto o
}
aT=1
if cc!=0{aQ=aQ+aT
aR=aR+aT
aS=aS-aT
goto be
}
o:ce=0
bf:aU=ce
z:cg=aU
goto bb
bc:aU= -1
goto z
bd:aU=1
goto z
a9:cf= -1
goto ba
t:X= *_i32(a,uint32(l0)+40)
i= *_i32(a,uint32(l1))
cu=0
if i==cu{ab=cu
goto bg
}
a3=1
Y=i
bh:Z=int32(*_u8(a,uint32(Y)))
if Z==0{cy=Y
goto bi
}
a4=Y+1
if 0<=base.I32_extend8_s(Z){r=a4
goto p
}
if Z&64==0{r=a4
goto p
}
a5=Z
aa=a4
bj:c6=int32(*_u8(a,uint32(aa)))
if c6==0{r=aa
goto p
}
cv=1
cw=aa+cv
if a5&32!=0{a5=a5<<(uint(cv)%32)
aa=cw
goto bj
}
r=cw
p:cx=1
if cx<a3{a3=a3-cx
Y=r
goto bh
}
cy=r
bi:cz=cy-i
cA=0
if cA<cz{goto bk
}
cB=cA
bl:ab=cB
bg:if ab<=0{goto b
}
if i!=0{goto bm
}
if X!=0{goto bn
}
cF=0
bo:cG=cF
bp:if cG!=0{goto b
}
c8=int32(*_u8(a,uint32(l2)+25))
if c8!=0{goto c
}
cH=1000
goto as
am:co=cm
goto an
ao:if h==S{goto q
}
if W<=0{goto q
}
if h==0{goto bq
}
if S==0{goto br
}
aY=h
aZ=S
a0=W-1
bs:c4=int32(*_u8(a,uint32(aY)))
cp=int32(*_u8(a,uint32(aZ)))
cq=c4-cp
if cq!=0{cr=cq
goto bt
}
if a0==0{goto q
}
a1=1
if cp!=0{aY=aY+a1
aZ=aZ+a1
a0=a0-a1
goto bs
}
q:cr=0
bt:a2=cr
A:ct=a2
goto ar
bq:a2= -1
goto A
br:a2=1
goto A
ap:cs= -1
goto aq
bk:cB=cz
goto bl
bm:if i==X{goto r
}
if ab<=0{goto r
}
if i==0{goto bu
}
if X==0{goto bv
}
a6=i
a7=X
a8=ab-1
bw:c7=int32(*_u8(a,uint32(a6)))
cC=int32(*_u8(a,uint32(a7)))
cD=c7-cC
if cD!=0{cE=cD
goto bx
}
if a8==0{goto r
}
a9=1
if cC!=0{a6=a6+a9
a7=a7+a9
a8=a8-a9
goto bw
}
r:cE=0
bx:ba=cE
B:cG=ba
goto bp
bu:ba= -1
goto B
bv:ba=1
goto B
bn:cF= -1
goto bo
I:cP=cN
goto J
}
func Fn37289(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,p,c,q,r,s,t,u,v,w,x,y,i,j,z int32
var A,B,d,C,D,f,E,k,F,G,H,I,b,J,l,e int32
var K,L,g,N,O,P,Q,h,R,S,T,U,V,W,X,Y int32
var Z,aa int32
var ab,ac int64
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
c=Fn37166(m,l0,8562254)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto f
}
u= *_i32(a,uint32(c)+4)
if u!=0{goto g
}
y= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+240)=y
i= *_i32(a,uint32(l2)+12)
j= *_i32(a,uint32(l3)+20)
if j!=0{goto h
}
if i!=0{goto i
}
Y=Fn16175(m,9844351)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+4)=Y
b:aa=m.G0
m.G0=aa+32
return
e:base.Wasm_trap_unreachable()
for{}
a:return
f:r= *(*int32)(unsafe.Add(a,_consts[243]))
s= *(*int32)(unsafe.Add(a,_consts[244]))
m.T0[s].(func(*base.Module,int32,int32,int32))(m,r,9776157,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:v= *(*int32)(unsafe.Add(a,_consts[243]))
w= *(*int32)(unsafe.Add(a,_consts[244]))
m.T0[w].(func(*base.Module,int32,int32,int32))(m,v,9765922,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(c)+12)=1
goto b
h:if i!=0{goto j
}
d= *_i32(a,uint32(l0)+88)
ab= *_i64(a,uint32(d)+56)
ac= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(d)+56)=ac
C= *_i32(a,uint32(d)+4)
D= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(d)+4)=D
f=Fn16244(m,j,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(k)+4)=C
*_i64(a,uint32(k)+56)=ab
if f==0{goto k
}
Fn37142(m,l0,f,2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(c)+4)=f
goto b
j:z= *(*int32)(unsafe.Add(a,_consts[243]))
A= *(*int32)(unsafe.Add(a,_consts[244]))
m.T0[A].(func(*base.Module,int32,int32,int32))(m,z,9758604,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+12)=1
goto b
k:F= *(*int32)(unsafe.Add(a,_consts[243]))
G= *(*int32)(unsafe.Add(a,_consts[244]))
m.T0[G].(func(*base.Module,int32,int32,int32))(m,F,9775983,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
i:b=Fn37140(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b!=0{goto l
}
V= *(*int32)(unsafe.Add(a,_consts[243]))
W= *(*int32)(unsafe.Add(a,_consts[244]))
m.T0[W].(func(*base.Module,int32,int32,int32))(m,V,9722499,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c)+12)=1
goto b
l:if l0==0{goto c
}
if b==0{goto c
}
*_i32(a,uint32(b)+36)=1
l=0
*_i32(a,uint32(b)+28)=l
e= *_i32(a,uint32(l0)+240)
if e==l{goto d
}
K=int32(*_u8(a,uint32(e)+44))
if K&2==0{goto d
}
L= *_i32(a,uint32(e)+32)
*_i32(a,uint32(b)+24)=L
*_i32(a,uint32(e)+32)=b
c: *_i32(a,uint32(b)+36)=2
N= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=b
O= *_i32(a,uint32(l0)+72)
P= *_i32(a,uint32(l2)+12)
Fn37244(m,l0,O,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+84)=N
h=Fn16164(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if h==0{goto m
}
*_i32(a,uint32(h)+8)=0
*_i32(a,uint32(c)+4)=h
goto b
d:g= *_i32(a,uint32(l0)+244)
*_i32(a,uint32(b)+24)=g
if g!=0{goto n
}
o: *_i32(a,uint32(l0)+244)=b
goto c
n: *_i32(a,uint32(g)+28)=b
goto o
m:S= *(*int32)(unsafe.Add(a,_consts[243]))
T= *(*int32)(unsafe.Add(a,_consts[244]))
m.T0[T].(func(*base.Module,int32,int32,int32))(m,S,9775983,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(c)+12)=1
*_i32(a,uint32(c)+4)=0
goto b
}
func Fn37332(m*base.Module,l0 int32)int32{a:=m.M
var f,X,b,E,F,G,Y,c,d,Z,H,p,aa,ab,ac,g int32
var ad,ae,af,h,ag,ah,i,ai,I,aj,ak,al,j,am,an,ao int32
var q,ap,x,y,r,aq,ar,as,s,at,au,z,av,J,A,t int32
var K,B,aw,ax,L,N,u,C,ay,O,P,D,v,Q,R,k int32
var az,aA,S,l,T,aB,aC,aD,n,aE,aF,o,aG,aH,aI,w int32
var aJ,aK,aL,aM,aN,aO,e int32
var U,V,W float64
f=0
X=m.G0
b=X-128
m.G0=b
E= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+12)=b+16
F=12288
if E&F==F{e=f
goto a
}
G=983040
if E&G==G{e=f
goto a
}
U= *_f64(a,uint32(l0)+16)
if base.F64_ge(U,float64(0))==0{e=f
goto a
}
if base.F64_lt(U,float64(60))==0{e=f
goto a
}
Y=int32(*_u16(a,uint32(l0)+24))
if 2878<uint32(base.I32_extend16_s(Y<<3)>>4+1439){e=f
goto a
}
c=b+12
d=b+115
Z= *_i32(a,uint32(l0)+8)
H=int32(uint32(Z)>>9)&31
p= *_i32(a,uint32(c))
if uint32(p)<uint32(d){goto d
}
g=p
e:if uint32(g)<uint32(d){goto f
}
h=g
g:if uint32(h)<uint32(d){goto h
}
i=h
i:ai= *_i32(a,uint32(l0)+8)
I=int32(uint32(ai)>>14)&63
if uint32(i)<uint32(d){goto j
}
j=i
k:if uint32(j)<uint32(d){goto l
}
q=j
m:if uint32(q)<uint32(d){goto n
}
o:V= *_f64(a,uint32(l0)+16)
W=base.F64_floor(V)
x=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_mul(base.F64_sub(V,W),float64(1e+09)),float64(0.5))))
y=base.I32_trunc_sat_f64_s(W)
if 99<uint32(y){goto c
}
r= *_i32(a,uint32(c))
if uint32(r)<uint32(d){goto p
}
s=r
q:if uint32(d)<=uint32(s){goto c
}
*_i32(a,uint32(c))=s+1
at=base.I32_rem_u_s(y&255,int32(10))
au=at|48
*_u8(a,uint32(s))=uint8(au)
c:if 0<x{goto r
}
s:N=int32(*_u16(a,uint32(l0)+24))
if N&8191==0{goto b
}
u=base.I32_extend16_s(N<<3)>>4
if u==0{goto t
}
O=base.I32_extend16_s(u)>>15
P=u^O-O
D=base.I32_div_u_s(P&65535,int32(60))
v= *_i32(a,uint32(b)+12)
if uint32(v)<uint32(d){goto u
}
k=v
v:if uint32(k)<uint32(d){goto w
}
l=k
x:T=P-D*60
if uint32(l)<uint32(d){goto y
}
n=l
z:if uint32(n)<uint32(d){goto A
}
o=n
B:if uint32(o)<uint32(d){goto C
}
w=o
D:if uint32(d)<=uint32(w){goto b
}
*_i32(a,uint32(b)+12)=w+1
aJ=base.I32_rem_u_s(T&255,int32(10))
aK=aJ|48
*_u8(a,uint32(w))=uint8(aK)
b:aL= *_i32(a,uint32(b)+12)
aM=0
*_u8(a,uint32(aL))=uint8(aM)
aN=Fn15578(m,b+16)
a=m.M
aO=m.ExcPending
if aO!=0{goto E
}
e=aN
a:m.G0=b+128
return e
d: *_i32(a,uint32(c))=p+1
aa=base.I32_div_u_s(H,int32(10))
ab=aa|48
*_u8(a,uint32(p))=uint8(ab)
ac= *_i32(a,uint32(c))
g=ac
goto e
f: *_i32(a,uint32(c))=g+1
ad=base.I32_rem_u_s(H,int32(10))
ae=ad|48
*_u8(a,uint32(g))=uint8(ae)
af= *_i32(a,uint32(c))
h=af
goto g
h: *_i32(a,uint32(c))=h+1
ag=58
*_u8(a,uint32(h))=uint8(ag)
ah= *_i32(a,uint32(c))
i=ah
goto i
j: *_i32(a,uint32(c))=i+1
aj=base.I32_div_u_s(I,int32(10))
ak=aj|48
*_u8(a,uint32(i))=uint8(ak)
al= *_i32(a,uint32(c))
j=al
goto k
l: *_i32(a,uint32(c))=j+1
am=base.I32_rem_u_s(I,int32(10))
an=am|48
*_u8(a,uint32(j))=uint8(an)
ao= *_i32(a,uint32(c))
q=ao
goto m
n: *_i32(a,uint32(c))=q+1
ap=58
*_u8(a,uint32(q))=uint8(ap)
goto o
p: *_i32(a,uint32(c))=r+1
aq=base.I32_div_u_s(y&255,int32(10))
ar=aq|48
*_u8(a,uint32(r))=uint8(ar)
as= *_i32(a,uint32(c))
s=as
goto q
r:z= *_i32(a,uint32(c))
if uint32(z)<uint32(d){goto F
}
G:if x<999999999{goto H
}
J=999999999
I:A=J
t=100000000
J:K=base.I32_div_s(A,t)
B= *_i32(a,uint32(c))
if uint32(B)<uint32(d){goto K
}
L:ax=base.I32_div_s(t,int32(10))
L=A-t*K
if 0<L{A=L
t=ax
goto J
}
goto s
F: *_i32(a,uint32(c))=z+1
av=46
*_u8(a,uint32(z))=uint8(av)
goto G
H:J=x
goto I
K: *_i32(a,uint32(c))=B+1
aw=K+48
*_u8(a,uint32(B))=uint8(aw)
goto L
t:C= *_i32(a,uint32(b)+12)
if uint32(d)<=uint32(C){goto b
}
ay=90
*_u8(a,uint32(C))=uint8(ay)
*_i32(a,uint32(b)+12)=C+1
goto b
u:if u<0{goto M
}
Q=43
N: *_u8(a,uint32(v))=uint8(Q)
R=v+1
*_i32(a,uint32(b)+12)=R
k=R
goto v
M:Q=45
goto N
w:az=base.I32_div_u_s(D&255,int32(10))
aA=az|48
*_u8(a,uint32(k))=uint8(aA)
S=k+1
*_i32(a,uint32(b)+12)=S
l=S
goto x
y: *_i32(a,uint32(b)+12)=l+1
aB=base.I32_rem_u_s(D&255,int32(10))
aC=aB|48
*_u8(a,uint32(l))=uint8(aC)
aD= *_i32(a,uint32(b)+12)
n=aD
goto z
A: *_i32(a,uint32(b)+12)=n+1
aE=58
*_u8(a,uint32(n))=uint8(aE)
aF= *_i32(a,uint32(b)+12)
o=aF
goto B
C: *_i32(a,uint32(b)+12)=o+1
aG=base.I32_div_u_s(T&255,int32(10))
aH=aG|48
*_u8(a,uint32(o))=uint8(aH)
aI= *_i32(a,uint32(b)+12)
w=aI
goto D
E:return 0
}
func Fn37341(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,i,j,k,E,l,F,n,o,p,q,G,r,s,H int32
var t,u,v,w,x,e,y,z,A,I,c int32
var f,B,C,D,g,h float64
d=1
b= *_i32(a,uint32(l1))
i=int32(*_u8(a,uint32(b)))
if uint32((i-58)&255)<246{c=d
goto a
}
j=int32(*_u8(a,uint32(b)+1))
if uint32((j-58)&255)<246{c=d
goto a
}
k=i*10+j
if 551<uint32(k){goto b
}
E=int32(*_u8(a,uint32(b)+2))
if E!=58{c=d
goto a
}
l=k<<9-270336
F= *_i32(a,uint32(l0)+8)
n=l|F&-15873
*_i32(a,uint32(l0)+8)=n
o=int32(*_u8(a,uint32(b)+3))
if uint32((o-58)&255)<246{c=d
goto a
}
p=int32(*_u8(a,uint32(b)+4))
if uint32((p-58)&255)<246{c=d
goto a
}
q=o*10+p
if 587<uint32(q){goto c
}
*_i32(a,uint32(l0)+8)=q<<14-8650752|n&-1032193
G=int32(*_u8(a,uint32(b)+5))
if G!=58{c=d
goto a
}
r=int32(*_u8(a,uint32(b)+6))
if uint32((r-58)&255)<246{c=d
goto a
}
s=int32(*_u8(a,uint32(b)+7))
if uint32((s-58)&255)<246{c=d
goto a
}
f=base.F64_convert_i32_u(r*10+s-528)
*_f64(a,uint32(l0)+16)=f
H=int32(*_u8(a,uint32(b)+8))
if H!=46{goto d
}
t=int32(*_u8(a,uint32(b)+9))
if 9<uint32((t-48)&255){c=d
goto a
}
u=b+9
v=t
B=f
C=float64(1)
e:w=255
x=48
D=base.F64_div(C,float64(10))
g=base.F64_add(base.F64_mul(base.F64_convert_i32_u(v&w-x),D),B)
*_f64(a,uint32(l0)+16)=g
e=u+1
y=int32(*_u8(a,uint32(e)))
if uint32((y-x)&w)<10{u=e
v=y
B=g
C=D
goto e
}
z=e
h=g
f:A=12288
if l&A==A{goto g
}
if base.F64_ge(h,float64(0))==0{goto h
}
if base.F64_lt(h,float64(60))==0{goto i
}
I=int32(*_u16(a,uint32(l0)+24))
if 2878<uint32(base.I32_extend16_s(I<<3)>>4+1439){c=2
goto a
}
*_i32(a,uint32(l1))=z
c=0
a:return c
b:return 2
c:return 2
d:z=b+8
h=f
goto f
g:return 2
h:return 2
i:return 2
}
func Fn37485(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,b,f,A,g,B,C,D,h,E,F,G,H,I int32
var i,j,k,l,J,n,o,K,L,N,O,P,d,p,q,Q int32
var R,r,c int32
var S,e,s,t,u,v,w int64
x=m.G0
y=m.G4
if x-y<65536{goto h
}
z=m.G0
b=z-32
m.G0=b
f= -1
A=int32(*_u8(a,uint32(l0)+40))
if A!=0{c=f
goto a
}
if l1==0{goto i
}
*_i64(a,uint32(l1))=0
B=1
*_u8(a,uint32(l1)+8)=uint8(B)
C=int32(*_u8(a,uint32(l0)+26))
if C&8!=0{goto j
}
k:h= *_i32(a,uint32(l0))
if h==0{goto l
}
E=1
*_u8(a,uint32(b)+16)=uint8(E)
*_i64(a,uint32(b)+8)=0
F=Fn37485(m,h,b+8)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if 0<=F{goto m
}
d=l0+12
p= *_i32(a,uint32(l0))
if p==0{goto n
}
q=Fn37471(m,p)
a=m.M
if d==0{goto c
}
Q= *_i32(a,uint32(q))
*_i32(a,uint32(d))=Q
R= *_i32(a,uint32(q)+4)
r=R
o: *_i32(a,uint32(d)+4)=r
c:c=f
a:m.G0=b+32
return c
h:base.Wasm_trap_unreachable()
for{}
i:g=l0+12
if g!=0{goto p
}
q:c=f
goto a
p: *_i32(a,uint32(g)+4)=0
*_i32(a,uint32(g))=18
goto q
j:S=Fn37455(m,l0,l1,24,19)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if S<0{c=f
goto a
}
goto k
b:return 0
l:c=0
goto a
m:e= *_i64(a,uint32(b)+8)
if e&1==0{goto d
}
s= *_i64(a,uint32(l1))
if base.I32_wrap_i64(s)&1!=0{goto d
}
H=int32(*_u8(a,uint32(b)+17))
*_u8(a,uint32(l1)+9)=uint8(H)
*_i64(a,uint32(l1))=s|1
d:if e&2==0{goto e
}
t= *_i64(a,uint32(l1))
if t&2!=0{goto e
}
I=int32(*_u8(a,uint32(b)+18))
*_u8(a,uint32(l1)+10)=uint8(I)
*_i64(a,uint32(l1))=t|2
e:if e&4==0{goto f
}
i=int32(*_u8(a,uint32(b)+19))
u= *_i64(a,uint32(l1))
if u&4!=0{goto r
}
*_u8(a,uint32(l1)+11)=uint8(i)
*_i64(a,uint32(l1))=u|4
f:if e&8==0{goto g
}
v= *_i64(a,uint32(l1))
if v&8!=0{goto g
}
J= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+12)=J
*_i64(a,uint32(l1))=v|8
g:if e&16!=0{goto s
}
t:c=0
goto a
r:j=i&255
k=int32(*_u8(a,uint32(l1)+11))
if uint32(k)<uint32(j){goto u
}
l=k
v: *_u8(a,uint32(l1)+11)=uint8(l)
goto f
u:l=j
goto v
s:w= *_i64(a,uint32(l1))
if w&16==0{P= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+16)=P
*_i64(a,uint32(l1))=w|16
goto t
}
n=int32(*_u16(a,uint32(b)+26))
o=int32(*_u16(a,uint32(l1)+18))
K=n|o
*_u16(a,uint32(l1)+18)=uint16(K)
L=int32(*_u16(a,uint32(l1)+16))
N=int32(*_u16(a,uint32(b)+24))
O=L|n&(N&(o^-1))
*_u16(a,uint32(l1)+16)=uint16(O)
c=0
goto a
n:if d==0{goto c
}
*_i32(a,uint32(d))=18
r=0
goto o
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
