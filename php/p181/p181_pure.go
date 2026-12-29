//go:build !arm64 && !amd64

package p181
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p180"
"unsafe"
)
func Fn391(m*base.Module,l0 int32,l1 int64){a:=m.M
var ac,ad,l,n,o,ae,af,ag,p,d,ah,ai,q,r,s,aj int32
var ak,al,am,an,ao,e int32
var ap,t,f,u,v,w,x,y,g,z,A,B,b,aq,C,ar int64
var as,h,at,au,D,E,F,G,H,I,J,av,K,i,L,N int64
var O,P,Q,j,R,S,T,c,aw,U,ax,ay,k,az,aA,V int64
var W,X,Y,Z,aa,ab,aB int64
ac= *_i32(a,uint32(l0)+216)
switch ac-1{case 0,1:goto c
case 2:goto d
default:e=0
}
e: *_i32(a,uint32(l0)+192)=e
*_i32(a,uint32(l0)+212)=e
return
b:e=1
goto e
d:p= *_i32(a,uint32(l0)+64)
d=Fn359(m,l1,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+212)=0
*_i64(a,uint32(l0)+204)=4294967297
*_i64(a,uint32(l0)+176)=l1
*_i32(a,uint32(l0)+64)=p
ai= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+68)=ai
q= *_i32(a,uint32(d))
*_i32(a,uint32(l0)+56)=q
K=l1+base.I64_extend_i32_s(q)
i=86400
L=base.I64_div_s(K,i)
N=K-L*i
O=N>>63
P=O&i+N
r=base.I32_wrap_i64(P)
s=60
aj=base.I32_rem_u_s(r,s)
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(aj)
ak=base.I32_div_u_s(r,int32(3600))
Q=base.I64_extend_i32_u(ak)
*_i64(a,uint32(l0)+24)=Q
al=base.I32_div_s(base.I32_wrap_i64(Q*4294963696+P),s)
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(al)
j=L+O
R=j+719468
if j< -719468{goto f
}
S=R
g:T=base.I64_div_s(S,int64(146097))
c=T*-146097+R
aw=base.I64_div_u_s(c,int64(36524))
U=1460
ax=base.I64_div_u_s(c,U)
ay=base.I64_div_u_s(c,int64(146096))
k=c+aw-(ax+ay)
az=base.I64_div_u_s(k,U)
aA=base.I64_div_u_s(k,int64(36500))
V=base.I64_div_u_s(k,int64(365))
W=c-az+aA+V*-365
X=W*5+2
if uint64(X)<1530{goto h
}
Y= -9
i:Z=153
aa=base.I64_div_u_s(X,Z)
ab=Y+aa
*_i64(a,uint32(l0)+8)=ab
aB=base.I64_div_u_s(aa*Z+2,int64(5))
*_i64(a,uint32(l0)+16)=W-aB+1
*_i64(a,uint32(l0))=base.I64_extend_i32_u(base.B2i32(ab<3))+(V+T*400)
am= *_i32(a,uint32(d)+12)
Fn375(m,l0,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn377(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
c: *_i64(a,uint32(l0)+204)=4294967297
*_i64(a,uint32(l0)+176)=l1
ad= *_i32(a,uint32(l0)+68)
l=3600
ap=int64(*_i32(a,uint32(l0)+56))
t=base.I64_extend_i32_s(ad*l)+(l1+ap)
f=86400
u=base.I64_div_s(t,f)
v=t-u*f
w=v>>63
x=w&f+v
n=base.I32_wrap_i64(x)
o=60
ae=base.I32_rem_u_s(n,o)
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(ae)
af=base.I32_div_u_s(n,l)
y=base.I64_extend_i32_u(af)
*_i64(a,uint32(l0)+24)=y
ag=base.I32_div_s(base.I32_wrap_i64(y*4294963696+x),o)
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(ag)
g=u+w
z=g+719468
if g< -719468{goto j
}
A=z
k:B=base.I64_div_s(A,int64(146097))
b=B*-146097+z
aq=base.I64_div_u_s(b,int64(36524))
C=1460
ar=base.I64_div_u_s(b,C)
as=base.I64_div_u_s(b,int64(146096))
h=b+aq-(ar+as)
at=base.I64_div_u_s(h,C)
au=base.I64_div_u_s(h,int64(36500))
D=base.I64_div_u_s(h,int64(365))
E=b-at+au+D*-365
F=E*5+2
if uint64(F)<1530{goto l
}
G= -9
m:H=153
I=base.I64_div_u_s(F,H)
J=G+I
*_i64(a,uint32(l0)+8)=J
av=base.I64_div_u_s(I*H+2,int64(5))
*_i64(a,uint32(l0)+16)=E-av+1
*_i64(a,uint32(l0))=base.I64_extend_i32_u(base.B2i32(J<3))+(D+B*400)
goto b
j:A=g+573372
goto k
l:G=3
goto m
a:return
f:S=j+573372
goto g
h:Y=3
goto i
}
func Fn499(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,W,b,X,Y,Z,aa,l,ab,y,ac,h,n,o,z,A int32
var B,ad,C,ae,u,af,D,ag,E,F,ah,c,G,ai,p,aj int32
var ak,H,al,I,am,an,ao,i,ap,J,aq,K,L,ar,d,N int32
var as,q,at,au,O,av,v,aw,e,ax,ay,az,aA,aB,P,aC int32
var j,k,aD,Q,aE,R,aF,S,T,aG,f,U,aH,r,aI,aJ int32
var V,aK,s,t,aL,w,x,aM,aN,aO int32
g=0
W=m.G0
b=W-32
m.G0=b
X= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+24
Y=Fn11538(m,X,8635180,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y== -1{goto b
}
*_i32(a,uint32(l1)+8)=2
aa= *_i32(a,uint32(b)+28)
l=Fn11462(m,aa+1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
y= *_i32(a,uint32(b)+28)
ac= *_i32(a,uint32(b)+24)
h=ac
n=l
o=0
f:z=int32(*_u8(a,uint32(h)))
switch z{case 0:goto g
default:case 10,13:goto h
}
*_u8(a,uint32(n))=uint8(z)
A=1
h=h+A
n=n+A
goto f
b:m.G0=b+32
return
a:return
c:Fn17223(m,x)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn18570(m,w)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l==0{goto b
}
Fn11415(m,l)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
i:if y==o{goto j
}
u=Fn19952(m,l,y-o)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if u==0{goto k
}
an= *_i32(a,uint32(u))
ao= *_i32(a,uint32(an))
i=Fn20002(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if i==0{goto l
}
e=Fn17197(m,24127388)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if e==0{goto d
}
ay=Fn19111(m,e,i)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto d
}
aA=Fn17205(m,e,115,0,b+20)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA<=0{goto d
}
P= *_i32(a,uint32(b)+20)
aC= *_i32(a,uint32(P)+4)
j= *_i32(a,uint32(P))
k=Fn11462(m,(j+28)&-8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
Q=k+20
if j!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
aE=0
*_u8(a,uint32(j+Q))=uint8(aE)
s=i
t=e
e:Fn17173(m,u)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
w=s
x=t
goto c
g:ad=0
*_u8(a,uint32(n))=uint8(ad)
goto i
h:B=1
h=h+B
o=o+B
goto f
j:C=0
Fn10898(m,C,2,9324286,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
w=g
x=g
goto c
k:D=Fn17917(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if D!=0{goto o
}
p:I=0
Fn10898(m,I,2,9324300,I)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
w=g
x=g
goto c
o:E= *(*int32)(unsafe.Add(a,_consts[0]))
if E==0{goto q
}
c=E
r:G=D
s:ai= *_i32(a,uint32(c)+64)
p=base.I32_rem_s(ai+1,int32(16))
*_i32(a,uint32(c)+64)=p
aj= *_i32(a,uint32(c)+68)
if aj==p{goto t
}
u: *_i32(a,uint32(c+p<<2))=G
H=Fn17917(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if H!=0{G=H
goto s
}
goto p
q:F=Fn11492(m,1,72)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=F
c=F
goto r
t:ak=base.I32_rem_s(base.I32_extend8_s(p+1),int32(16))
*_i32(a,uint32(c)+68)=ak
goto u
l:J=Fn17917(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if J!=0{goto v
}
w:v=0
Fn10898(m,v,2,8417057,v)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
s=v
t=g
goto e
v:K= *(*int32)(unsafe.Add(a,_consts[0]))
if K==0{goto x
}
d=K
y:N=J
z:as= *_i32(a,uint32(d)+64)
q=base.I32_rem_s(as+1,int32(16))
*_i32(a,uint32(d)+64)=q
at= *_i32(a,uint32(d)+68)
if at==q{goto A
}
B: *_i32(a,uint32(d+q<<2))=N
O=Fn17917(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if O!=0{N=O
goto z
}
goto w
x:L=Fn11492(m,1,72)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=L
d=L
goto y
A:au=base.I32_rem_s(base.I32_extend8_s(q+1),int32(16))
*_i32(a,uint32(d)+68)=au
goto B
d:R=Fn17917(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if R==0{s=i
t=e
goto e
}
S= *(*int32)(unsafe.Add(a,_consts[0]))
if S==0{goto C
}
f=S
D:U=R
E:aH= *_i32(a,uint32(f)+64)
r=base.I32_rem_s(aH+1,int32(16))
*_i32(a,uint32(f)+64)=r
aI= *_i32(a,uint32(f)+68)
if aI==r{goto F
}
G: *_i32(a,uint32(f+r<<2))=U
V=Fn17917(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if V!=0{U=V
goto E
}
s=i
t=e
goto e
m:base.MemoryCopy(m,Q,aC,j)
goto n
C:T=Fn11492(m,1,72)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=T
f=T
goto D
F:aJ=base.I32_rem_s(base.I32_extend8_s(r+1),int32(16))
*_i32(a,uint32(f)+68)=aJ
goto G
}
func Fn506(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,ae,f,q,af,c,z,r,b,j,ag,A,ah,s,t,B int32
var C,D,k,E,l,F,ai,aj,G,ak,H,al,I,am,an,ao int32
var J,n,g,u,ap,K,aq,ar,L,N,O,P,as,Q,h,at int32
var au,v,R,S,av,aw,T,o,w,ax,U,V,ay,p,W,X int32
var x,az,y,aA,Y,d,aB,aC,Z,aD,aE,aF,aG,aH,aa,aI int32
var aJ,aK,aL,ab,aM,aN,aO,i,ac,ad,aP,aQ,aR int32
var aS int64
e=0
ae=m.G0
f=ae-16
m.G0=f
q= *_i32(a,uint32(l0)+28)
if uint32(q-5)<=4294967292{goto m
}
c=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==8{goto n
}
G=z
o:if G&255==6{goto p
}
H=Fn11520(m,c,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if H!=0{J=H
goto f
}
I= *(*int32)(unsafe.Add(a,_consts[1]))
if I==0{goto q
}
an= *_i32(a,uint32(I)+4)
Fn11503(m,5,1,an+20,0,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:m.G0=f+16
return
g:Q=0
if q==2{o=Q
goto d
}
h=l0+80
at=int32(*_u8(a,uint32(l0)+88))
if at!=7{goto r
}
if q!=4{o=h
goto d
}
v=l0+96
R=int32(*_u8(a,uint32(l0)+104))
if R!=6{goto s
}
T= *_i32(a,uint32(v))
if T!=0{w=T
goto h
}
o=h
d: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))= -1
p=Q
W=o
X=l1+8
t:x=Fn572(m,W,3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if x!=0{goto u
}
v:if p==0{goto b
}
Fn19451(m,p,219)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
i:P=0
Fn11503(m,O,N,P,P,L)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
m:Fn11502(m,2,4)
a=m.M
af=m.ExcPending
if af==0{L=e
N=e
O=1
goto i
}
a:return
c:u=l0- -64
ap=int32(*_u8(a,uint32(l0)+72))
if ap==4{goto w
}
K=2
aq=Fn11526(m,u,f+8,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto g
}
L=u
N=K
O=9
goto i
f:n=0
g=J
goto c
n:r= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[1]))
if b==0{n=r
g=e
goto c
}
j= *_i32(a,uint32(r)+16)
if j==b{n=r
g=e
goto c
}
ag=int32(*_u8(a,uint32(b)+16))
if ag&1!=0{goto x
}
D=j
y:k= *_i32(a,uint32(D)+8)
E=base.B2i32(k==b)
if k==b{l=E
goto e
}
if k!=0{D=k
goto y
}
l=E
e:F=l
z:if F!=0{goto A
}
aj=int32(*_u8(a,uint32(l0)+56))
G=aj
goto o
x:A= *_i32(a,uint32(j)+312)
if A==0{goto B
}
ah= *_i32(a,uint32(j)+328)
s=ah
t=A-1
C:B= *_i32(a,uint32(s))
C=base.B2i32(B==b)
if B==b{l=C
goto e
}
if t!=0{s=s+4
t=t-1
goto C
}
l=C
goto e
B:F=0
goto z
A:ai= *_i32(a,uint32(c))
n=ai
g=e
goto c
p:ak= *_i32(a,uint32(c))
J=ak
goto f
q:Fn11503(m,9,1,0,34,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
w:aS= *_i64(a,uint32(u))
*_i64(a,uint32(f)+8)=aS
goto g
h:ax= *_i32(a,uint32(w)+16)
U=4
*_i32(a,uint32(l1)+8)=U
*_i64(a,uint32(l1))= -1
V=Fn570(m,w+20,ax,U)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if V==0{goto b
}
p=V
W=h
X=l1+8
goto t
r:Fn11503(m,9,3,0,6,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
s:if R==1{o=h
goto d
}
S=Fn11520(m,v,4)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if S!=0{w=S
goto h
}
Fn11503(m,9,4,0,5,v)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
u:y=Fn567(m,n,g,1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if y==0{goto j
}
Y= *_i32(a,uint32(f)+8)
d=Fn19919(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if d==0{goto D
}
aE=Fn19921(m,d,x,y,p)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto E
}
if Y<0{goto k
}
aJ=Fn19916(m,d,Y)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto k
}
Fn492(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
k:ab=Fn19905(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if ab<0{goto F
}
G:Fn19920(m,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
i=ab
l:if 2<=uint32(i){goto H
}
if i!=0{goto I
}
ac=2
J:ad=ac
K: *_i32(a,uint32(X))=ad
if g==0{goto j
}
Fn20024(m,y)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
j:Fn19852(m,x)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto v
D:Fn492(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Z=0
Fn10898(m,Z,2,8911156,Z)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
i=0
goto l
E:Fn19920(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn492(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aa=0
Fn10898(m,aa,2,9060442,aa)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
i=0
goto l
F:Fn492(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto G
H: *_i64(a,uint32(l1))=base.I64_extend_i32_s(i)
ad=4
goto K
I:ac=3
goto J
}
func Fn539(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,H,I,J,l,k,K,L,n,N,d,O,P,Q int32
var R,S,T,U,V,W,X,o,Y,p,q,Z,e,r,aa,i int32
var ab,ac,s,t,ad,u,c,ae,v,w,af,ag,ah,ai,x,aj int32
var y,ak,z,al,A,B,am,f,C,an,j,ao,ap,D,E,aq int32
var ar,as,at,g,au,av,aw,h,ax,ay int32
F=m.G0
b=F-48
m.G0=b
*_i64(a,uint32(b)+24)=1
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+24
*_i32(a,uint32(b))=b+36
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+44
H=Fn11538(m,G,8784282,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto e
}
J= *_i32(a,uint32(b)+44)
l=0
k=Fn577(m,J,l,9844351,l,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if k==0{goto g
}
*_i32(a,uint32(b)+20)=0
d=Fn18625(m,k)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if d==0{goto c
}
P=Fn18648(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<=0{goto c
}
R= *_i32(a,uint32(b)+24)
S=Fn19386(m,d,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<=0{goto c
}
U= *_i32(a,uint32(b)+36)
V= *_i32(a,uint32(b)+32)
W=Fn18650(m,d,0,b+20,U,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<W{goto h
}
c:o=Fn17917(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if o==0{goto i
}
p= *(*int32)(unsafe.Add(a,_consts[0]))
if p==0{goto j
}
e=p
k:r=o
l:aa= *_i32(a,uint32(e)+64)
i=base.I32_rem_s(aa+1,int32(16))
*_i32(a,uint32(e)+64)=i
ab= *_i32(a,uint32(e)+68)
if ab==i{goto m
}
n:s=2
*_i32(a,uint32(e+i<<(uint(s)%32)))=r
t=Fn17917(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if t!=0{r=t
goto l
}
h=s
b: *_i32(a,uint32(l1)+8)=h
Fn18622(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn18570(m,k)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e:m.G0=b+48
return
a:return
g:L= *(*int32)(unsafe.Add(a,_consts[2]))
if L==0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto e
o:n=0
Fn10898(m,n,2,8415603,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto p
h:u= *_i32(a,uint32(b)+20)
c=Fn11462(m,(u+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(c)+16)=u
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
v=20
w=c+v
af= *_i32(a,uint32(b)+36)
ag= *_i32(a,uint32(b)+32)
ah=Fn18650(m,d,w,b+v,af,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<=0{goto q
}
ar= *_i32(a,uint32(b)+20)
as=0
*_u8(a,uint32(w+ar))=uint8(as)
at= *_i32(a,uint32(b)+40)
g= *_i32(a,uint32(at))
au= *_i32(a,uint32(g)+24)
if au!=0{goto r
}
Fn13804(m,g+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(g)+16)=262
*_i32(a,uint32(g)+8)=c
f:h=3
goto b
i:h=2
goto b
j:q=Fn11492(m,1,72)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=q
e=q
goto k
m:ac=base.I32_rem_s(base.I32_extend8_s(i+1),int32(16))
*_i32(a,uint32(e)+68)=ac
goto n
q:x= *_i32(a,uint32(c)+4)
if x&64!=0{goto d
}
aj= *_i32(a,uint32(c))
y=aj-1
*_i32(a,uint32(c))=y
if y!=0{goto d
}
if x&128!=0{goto s
}
Fn11415(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d:z=Fn17917(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if z==0{goto t
}
A= *(*int32)(unsafe.Add(a,_consts[0]))
if A==0{goto u
}
f=A
v:C=z
w:an= *_i32(a,uint32(f)+64)
j=base.I32_rem_s(an+1,int32(16))
*_i32(a,uint32(f)+64)=j
ao= *_i32(a,uint32(f)+68)
if ao==j{goto x
}
y:D=2
*_i32(a,uint32(f+j<<(uint(D)%32)))=C
E=Fn17917(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if E!=0{C=E
goto w
}
h=D
goto b
s:Fn38023(m,c)
a=m.M
goto d
t:h=2
goto b
u:B=Fn11492(m,1,72)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=B
f=B
goto v
x:ap=base.I32_rem_s(base.I32_extend8_s(j+1),int32(16))
*_i32(a,uint32(f)+68)=ap
goto y
r:Fn11619(m,g,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto f
goto f
}
func Fn830(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,O,P,b,j,Q,R,S,k,q,r,T,U,s,V,l int32
var t,W,u,X,Y,Z,aa,g,v,h,w,x,ab,f,y,ac int32
var ad,z,A,ae,B,C,af,ag,ah,D,c,ai,aj,ak,al,am int32
var an,ao,d,e,ap,E,F,G,aq,ar,as,H,at,au,av,aw int32
var ax,ay,az,I,aA,aB,aC,aD int32
var n,o,J,K,i,L,p int64
_=an
N=m.G0
O=m.G4
if N-O<65536{goto h
}
P=m.G0
b=P-80
m.G0=b
j=0
*_i32(a,uint32(b)+60)=j
*_i32(a,uint32(b)+56)=j
*_i32(a,uint32(b)+52)=j
Q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b- -64
*_i32(a,uint32(b)+36)=b+52
R=Fn11538(m,Q,9327180,b+32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto c
}
k= *_i32(a,uint32(b)+52)
if k==0{g=23707240
goto d
}
q=int32(*_u8(a,uint32(k)+8))
if q==8{goto i
}
l=k
t=q
j:if t&255==7{goto k
}
u= *_i32(a,uint32(l))
X= *_i32(a,uint32(u)+20)
Y= *_i32(a,uint32(X)+56)
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=Z
d:v=0
*_u8(a,uint32(b)+79)=uint8(v)
h=Fn13251(m,g,8435963,6)
a=m.M
if h==v{goto e
}
w=int32(*_u8(a,uint32(h)+8))
if w==12{goto l
}
f=h
y=w
m:if y&255==0{goto e
}
n=Fn13638(m,f,b+79)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=int32(*_u8(a,uint32(b)+79))
if ad==1{goto n
}
if 18446744073709551607<uint64(n-16){o=n
goto f
}
*_i64(a,uint32(b)+16)=n
Fn13880(m,9387819,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c:m.G0=b+80
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:r=0
Fn10898(m,r,8192,9078871,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[2]))
if U!=0{goto c
}
s= *_i32(a,uint32(b)+52)
V=int32(*_u8(a,uint32(s)+8))
l=s
t=V
goto j
k:W= *_i32(a,uint32(l))
g=W
goto d
f:J= *_i64(a,uint32(b)+64)
K=J-15
if 16<uint64(K){goto o
}
switch base.I32_wrap_i64(K)-1{case 0,1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto g
default:}
p:ak=Fn831(m,g,b+60,b+56)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto c
}
am= *(*int32)(unsafe.Add(a,_consts[3]))
an=Fn11547(m,l1,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d= *_i32(a,uint32(l1))
*_i32(a,uint32(d-52))=435
*_i32(a,uint32(d-56))=436
e=d-32
ap= *_i32(a,uint32(b)+60)
*_i32(a,uint32(e))=ap
E=d-24
F= *_i32(a,uint32(b)+56)
*_i32(a,uint32(E))=F
*_i32(a,uint32(d-28))=0
i= *_i64(a,uint32(b)+64)
L=15
if i<0{goto q
}
p=o+i-L
r: *_i64(a,uint32(b)+64)=p
G=d-88
aq=Fn15006(m,G,base.I32_wrap_i64(p))
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto s
}
if i!= -15{goto c
}
if F==0{goto c
}
au= *_i32(a,uint32(e))
av= *_i32(a,uint32(E))
aw=Fn15011(m,G,au,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto t
}
I=0
Fn10898(m,I,2,9527152,I)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(e))
Fn11415(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(e))=0
goto c
e:o=15
goto f
l:x= *_i32(a,uint32(h))
ab=int32(*_u8(a,uint32(x)+8))
f=x
y=ab
goto m
n:z=int32(*_u8(a,uint32(f)+8))
if z==10{goto u
}
B=f
C=z
v:switch C&255-2{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
case 7:goto D
case 8,9,13,15:goto E
case 10:goto F
case 11:goto G
case 12:goto H
case 14:goto I
case 16:goto J
case 17:goto K
default:D=8793884
}
L:c=D
b: *_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+4)=8435963
*_i32(a,uint32(b))=6
Fn11510(m,2,8753294,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
J:D=8787396
goto L
x:c=8879606
goto b
w:c=8905609
goto b
E:base.Wasm_trap_unreachable()
for{}
K:c=8524527
goto b
I:c=9023364
goto b
H:c=9017202
goto b
B:c=8423666
goto b
G:c=8952703
goto b
F:c=8952984
goto b
D:c=8987399
goto b
A:c=8850815
goto b
z:c=8524692
goto b
y:c=8482294
goto b
C:af= *_i32(a,uint32(B))
ag= *_i32(a,uint32(af)+16)
ah= *_i32(a,uint32(ag)+4)
c=ah+20
goto b
u:A= *_i32(a,uint32(f))
ae=int32(*_u8(a,uint32(A)+16))
B=A+8
C=ae
goto v
g:Fn11511(m,1,9292424,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto c
o:if J== -15{goto p
}
goto g
q:p=i-o+L
goto r
s:Fn13803(m,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
H=0
Fn10898(m,H,2,8449768,H)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
t:ay= *_i32(a,uint32(e))
Fn11415(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(e))=0
goto c
}
func Fn1372(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,X,Y,Z,b,v,aa,ab,ac,f,l,w,ad,ae,af,i int32
var x,j,ag,y,g,z,ah,ai,aj,A,ak,B,C,al,c,am int32
var an,n,ao,D,ap,aq,ar,o,E,F,G,H,as,at,au,h int32
var av,p,aw,ax,ay,q,I,r,s,J,az,K,k,L,aA,aB int32
var N,aC,aD,aE,aF,O,P,Q,R,aG,aH,aI,t,S,aJ,aK int32
var T,d,e,aL,aM,aN,aO,aP,aQ,aR,U,V,W,aS,aT,aU int32
u=0
X=m.G0
Y=m.G4
if X-Y<65536{goto j
}
Z=m.G0
b=Z-48
m.G0=b
v=0
*_i32(a,uint32(b)+36)=v
*_i32(a,uint32(b)+32)=v
aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+40
*_i32(a,uint32(b)+20)=b+44
ab=Fn11538(m,aa,9223061,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab== -1{goto c
}
f= *_i32(a,uint32(l0)+16)
l=f-16
w= *_i32(a,uint32(l))
if w==0{goto k
}
i= *_i32(a,uint32(w))
if i==0{goto e
}
x= *_i32(a,uint32(i)+12)
if x==0{goto e
}
j=x
l:ag= *_i32(a,uint32(j)+4)
if ag==1{goto m
}
y= *_i32(a,uint32(j)+24)
if y!=0{j=y
goto l
}
e:g=0
n:if g==0{goto o
}
p:ai= *_i32(a,uint32(b)+40)
aj= *_i32(a,uint32(b)+44)
A=Fn1778(m,ai,aj,b+36,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if A!=0{goto q
}
C=0
al= *_i32(a,uint32(b)+36)
c=Fn15375(m,i,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if c==0{goto r
}
n= *_i32(a,uint32(b)+40)
if n==0{d=C
e=c
goto b
}
ao= *_i32(a,uint32(n)+16)
if ao==0{d=C
e=c
goto b
}
D= *_i32(a,uint32(f-12))
if D==0{goto f
}
ap=int32(*_u8(a,uint32(D)+24))
if ap!=2{goto f
}
aq= *_i32(a,uint32(l)+4)
ar= *_i32(a,uint32(aq)+12)
o= *_i32(a,uint32(b)+32)
if o==0{goto s
}
E=Fn37997(m,o)
a=m.M
F=0
if F<E{goto t
}
G=F
u:H=G
v:as= *_i32(a,uint32(b)+40)
at=Fn1573(m,ar+8,o,H,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(c)+36)=at
d=0
e=c
b:aL= *_i32(a,uint32(b)+36)
aM= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aM].(func(*base.Module,int32))(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+32)
aP= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aP].(func(*base.Module,int32))(m,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if d!=0{goto w
}
Fn1735(m,e,l1,l)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c:m.G0=b+48
return
j:base.Wasm_trap_unreachable()
for{}
a:return
k:ad= *_i32(a,uint32(f)+16)
ae= *_i32(a,uint32(ad)+4)
*_i32(a,uint32(b))=ae
Fn13876(m,0,9202913,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
x:aK=int32(*_u8(a,uint32(B)+24))
if aK&65535!=2{goto y
}
T=A
z:d=T
e=u
goto b
g:S=0
Fn10898(m,S,2,8492986,S)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
m:g=j
goto n
o:z= *_i32(a,uint32(f-12))
if z==0{goto g
}
ah=int32(*_u8(a,uint32(z)+24))
if ah!=2{goto g
}
goto p
q:B= *_i32(a,uint32(f-12))
if B!=0{goto x
}
d=14
e=u
goto b
r:Fn1428(m,11,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
f:h=Fn15434(m,g,n+20)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
p= *_i32(a,uint32(b)+44)
aw= *_i32(a,uint32(p)+16)
if aw==5{goto A
}
B:q= *_i32(a,uint32(b)+32)
I=8792038
if q==I{goto C
}
if q==0{goto D
}
r=q
s=I
E:J=int32(*_u8(a,uint32(r)))
az=int32(*_u8(a,uint32(s)))
if J!=az{goto F
}
K=1
if J!=0{r=r+K
s=s+K
goto E
}
k=1
d:if k==0{goto G
}
H:if h!=0{goto I
}
L=0
aA= *_i32(a,uint32(b)+40)
aB= *_i32(a,uint32(b)+32)
N=Fn15353(m,L,aA+20,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn414(m,i,N)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+36)=N
d=L
e=c
goto b
s:H=0
goto v
t:G=E
goto u
G:if h==0{goto h
}
aE= *_i32(a,uint32(h)+12)
if aE==0{goto h
}
*_i32(a,uint32(c)+36)=h
d=0
e=c
goto b
A:ax= *_i32(a,uint32(p)+20)
ay=int32(*_u8(a,uint32(p+24)))
if ax^1852599672|(ay^115)==0{goto H
}
goto B
C:k=1
goto d
D:k=0
goto d
F:k=0
goto d
I: *_i32(a,uint32(c)+36)=h
d=0
e=c
goto b
h:aF= *_i32(a,uint32(b)+40)
O=aF+20
P= *_i32(a,uint32(b)+32)
if P!=0{goto J
}
Q=8497425
K:R=Fn15353(m,g,O,Q)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if R==0{goto L
}
t=R
M:if t!=0{goto N
}
*_i32(a,uint32(c)+36)=0
d=14
e=c
goto b
J:Q=P
goto K
L:aH=Fn1780(m,g,O)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
t=aH
goto M
N: *_i32(a,uint32(c)+36)=t
d=0
e=c
goto b
y:T=14
goto z
w:Fn15363(m,e)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
U= *_i32(a,uint32(f-12))
if U!=0{goto O
}
i:W=10401464
P:aS=int32(*_u8(a,uint32(W)+9))
Fn1428(m,d,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
O:V= *_i32(a,uint32(U)+4)
if V!=0{W=V
goto P
}
goto i
goto i
}
func Fn2155(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,g,h,v,w,x,y,z,A,i,B,C,D,E,F,G int64
var j,H,I,J,K,L,N,k int64
var O,b,P,Q,R,l,S,T,U,V,W,X,Y,Z,aa,n int32
var o,p,q,ab,r,ac,ad,s,ae,d,af,ag,ah,t,ai,e int32
var aj,ak,u,al,am,f int32
_,_,_,_,_,_,_=Q,R,S,T,U,W,X
c=0
O=m.G0
b=O+ -64
m.G0=b
P=27975224
g= *(*int64)(unsafe.Add(a,_consts[5]))
*(*int64)(unsafe.Add(a,_consts[5]))=c
Q=27975232
h= *(*int64)(unsafe.Add(a,_consts[6]))
*(*int64)(unsafe.Add(a,_consts[6]))=c
R=27975240
l= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=0
S=27975200
v= *(*int64)(unsafe.Add(a,_consts[8]))
*(*int64)(unsafe.Add(a,_consts[8]))=c
T=27975208
w= *(*int64)(unsafe.Add(a,_consts[9]))
*(*int64)(unsafe.Add(a,_consts[9]))=c
U=27975216
x= *(*int64)(unsafe.Add(a,_consts[10]))
*(*int64)(unsafe.Add(a,_consts[10]))=c
V=27975176
y= *(*int64)(unsafe.Add(a,_consts[11]))
*(*int64)(unsafe.Add(a,_consts[11]))=c
W=27975184
z= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=c
X=27975192
A= *(*int64)(unsafe.Add(a,_consts[13]))
*(*int64)(unsafe.Add(a,_consts[13]))=c
*_i64(a,uint32(b)+56)=x
*_i64(a,uint32(b)+48)=w
*_i64(a,uint32(b)+40)=v
*_i64(a,uint32(b)+32)=A
*_i64(a,uint32(b)+24)=z
*_i64(a,uint32(b)+16)=y
Y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=V
*_i32(a,uint32(b)+4)=P
Z=Fn11538(m,Y,9600970,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!= -1{goto d
}
e:m.G0=b- -64
return
a:return
d:i=32
n=base.I32_wrap_i64(int64(uint64(h)>>(uint(i)%64)))
o=base.I32_wrap_i64(int64(uint64(g)>>(uint(i)%64)))
p=base.I32_wrap_i64(h)
q=base.I32_wrap_i64(g)
ab= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(ab-8))
ac= *(*int32)(unsafe.Add(a,_consts[11]))
if ac!=0{goto f
}
ah= *_i32(a,uint32(r))
t=Fn1939(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e=Fn11470(m,1,4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(e))=t
Fn1948(m,t)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
H= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[10]))=H
I= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[9]))=I
J= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[8]))=J
K= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[13]))=K
L= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[12]))=L
N= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[11]))=N
*(*int32)(unsafe.Add(a,_consts[7]))=l
k=32
*(*int64)(unsafe.Add(a,_consts[5]))=base.I64_extend_i32_u(q)|base.I64_extend_i32_u(o)<<(uint(k)%64)
*(*int64)(unsafe.Add(a,_consts[6]))=base.I64_extend_i32_u(p)|base.I64_extend_i32_u(n)<<(uint(k)%64)
if e!=0{u=e
goto b
}
f=1
c: *_i32(a,uint32(l1)+8)=f
goto e
b:al=Fn1997(m,u)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1))=al
f=776
goto c
f:ad= *_i32(a,uint32(r))
s=Fn1939(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=Fn11470(m,1,4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(d))=s
Fn1952(m,s)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
B= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[10]))=B
C= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[9]))=C
D= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[8]))=D
E= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[13]))=E
F= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[12]))=F
G= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[11]))=G
*(*int32)(unsafe.Add(a,_consts[7]))=l
j=32
*(*int64)(unsafe.Add(a,_consts[5]))=base.I64_extend_i32_u(q)|base.I64_extend_i32_u(o)<<(uint(j)%64)
*(*int64)(unsafe.Add(a,_consts[6]))=base.I64_extend_i32_u(p)|base.I64_extend_i32_u(n)<<(uint(j)%64)
if d!=0{u=d
goto b
}
f=1
goto c
}
func Fn2514(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,P,w,Q,e,R,f,d,S,T,g,U,x,V,j int32
var k,y,z,A,h,B,i,C,W,l,X,n,Y,Z,aa,D int32
var ab,ac,ad,o,ae,af,ag,E,ah,p,ai,aj,ak,F,al,q int32
var am,an,ao,G,ap,r,aq,ar,as,H,at,s,au,av,aw,I int32
var ax,t,ay,az,aA,J,aB,aC,aD,aE,aF,aG,aH,u,aI,K int32
var v,aJ,L,aK int32
var aL,aM,aN,aO,aP,aQ,N,aR,O int64
c=m.G0
b=c+ -64
m.G0=b
P= *_i32(a,uint32(l0)+28)
if P!=8{goto k
}
f=l0+48
d= *(*int32)(unsafe.Add(a,_consts[14]))
S=int32(*_u8(a,uint32(l0)+56))
if S==8{goto l
}
l=d
m:if l!=0{goto n
}
Fn11503(m,9,1,0,18,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b- -64
return
k:w=8
Fn11502(m,w,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
R=m.ExcPending
if R==0{goto b
}
a:return
e:o=l0+80
ae=int32(*_u8(a,uint32(l0)+88))
if ae==4{goto o
}
af=Fn11526(m,o,c+-16,3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto f
}
E=0
Fn11503(m,9,3,E,E,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
n:ac= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,ac+20,0,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
c:n=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y==4{goto p
}
Z=Fn11526(m,n,c+-8,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto e
}
D=0
Fn11503(m,9,2,D,D,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
l:if d==0{goto c
}
T= *_i32(a,uint32(f))
g= *_i32(a,uint32(T)+16)
if g==d{goto c
}
U=int32(*_u8(a,uint32(d)+16))
if U&1!=0{goto q
}
A=g
r:h= *_i32(a,uint32(A)+8)
B=base.B2i32(h==d)
if h==d{i=B
goto d
}
if h!=0{A=h
goto r
}
i=B
d:C=i
s:if C!=0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[14]))
l=W
goto m
q:x= *_i32(a,uint32(g)+312)
if x==0{goto t
}
V= *_i32(a,uint32(g)+328)
j=V
k=x-1
u:y= *_i32(a,uint32(j))
z=base.B2i32(y==d)
if y==d{i=z
goto d
}
if k!=0{j=j+4
k=k-1
goto u
}
i=z
goto d
t:C=0
goto s
p:aL= *_i64(a,uint32(n))
*_i64(a,uint32(b)+56)=aL
goto e
f:p=l0+96
ai=int32(*_u8(a,uint32(l0)+104))
if ai==4{goto v
}
aj=Fn11526(m,p,c+-24,4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto g
}
F=0
Fn11503(m,9,4,F,F,p)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
o:aM= *_i64(a,uint32(o))
*_i64(a,uint32(b)+48)=aM
goto f
g:q=l0+112
am=int32(*_u8(a,uint32(l0)+120))
if am==4{goto w
}
an=Fn11526(m,q,c+-32,5)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto h
}
G=0
Fn11503(m,9,5,G,G,q)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
v:aN= *_i64(a,uint32(p))
*_i64(a,uint32(b)+40)=aN
goto g
h:r=l0+128
aq=int32(*_u8(a,uint32(l0)+136))
if aq==4{goto x
}
ar=Fn11526(m,r,c+-40,6)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto i
}
H=0
Fn11503(m,9,6,H,H,r)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
w:aO= *_i64(a,uint32(q))
*_i64(a,uint32(b)+32)=aO
goto h
i:s=l0+144
au=int32(*_u8(a,uint32(l0)+152))
if au==4{goto y
}
av=Fn11526(m,s,c+-48,7)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto j
}
I=0
Fn11503(m,9,7,I,I,s)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
x:aP= *_i64(a,uint32(r))
*_i64(a,uint32(b)+24)=aP
goto i
j:t=l0+160
ay=int32(*_u8(a,uint32(l0)+168))
if ay==4{goto z
}
az=Fn11526(m,t,c+-56,8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto A
}
aR= *_i64(a,uint32(b)+8)
O=aR
B:aC= *_i32(a,uint32(f))
aD= *_i32(a,uint32(aC-8))
aE= *_i32(a,uint32(b)+56)
aF= *_i32(a,uint32(b)+48)
aG= *_i32(a,uint32(b)+40)
aH= *_i32(a,uint32(b)+32)
u= *_i32(a,uint32(b)+24)
aI=base.I32_rem_s(u,int32(360))
if u<0{goto C
}
K=u
D:v= *_i32(a,uint32(b)+16)
aJ=base.I32_rem_s(v,int32(360))
if v<0{goto E
}
L=v
F:Fn2733(m,aD,aE,aF,aG,aH,K,L,base.I32_wrap_i64(O),2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
y:aQ= *_i64(a,uint32(s))
*_i64(a,uint32(b)+16)=aQ
goto j
z:N= *_i64(a,uint32(t))
*_i64(a,uint32(b)+8)=N
O=N
goto B
A:J=0
Fn11503(m,9,8,J,J,t)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
C:K=aI
goto D
E:L=aJ
goto F
}
func Fn2720(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,f,am,an,u,v,ao,k,w,l,n,ap,x,aq,y,ar int32
var c,z,A,B,C,D,E,as,F,G,H,b,o,p,g,q int32
var at,au,I,av,J,aw,K,ax,L,N,O,P,Q,r,R,S int32
var T,h,U,V,W,ay,X,s,Y,Z,aa,i,ab,d,ac,j int32
var az,ad,aA,ae,aB,aC,af,ag,e,aD,ah,t,ai,aj,aE,aF int32
var ak int32
al=m.G0
f=al-1024
m.G0=f
am= *_i32(a,uint32(l0)+uint32(_consts[15]))
if am!=0{}else{an= *_i32(a,uint32(l1)+uint32(_consts[15]))
if an!=0{}else{base.MemoryFill(m,f,int32(255),int32(1024))
u= *_i32(a,uint32(l0)+8)
if 0<u{v=6200
ao= *_i32(a,uint32(l0)+4)
k=ao
w=u
l=0
for{if 0<k{n=0
for{ap= *_i32(a,uint32(l0))
x=2
aq= *_i32(a,uint32(ap+l<<(uint(x)%32)))
y=aq+n
ar=int32(*_u8(a,uint32(y)))
c=ar<<(uint(x)%32)
z=f+c
A= *_i32(a,uint32(z))
if A== -1{B= *_i32(a,uint32(c+(l0+v)))
C= *_i32(a,uint32(c+(l0+2064)))
D= *_i32(a,uint32(c+(l0+1040)))
E= *_i32(a,uint32(c+(l0+16)))
as= *_i32(a,uint32(l1)+uint32(_consts[15]))
if as==0{F= -1
G= *_i32(a,uint32(l1)+12)
if G<=0{h=F
}else{H=0
b=l1+v
o=H
p=F
g=H
q=1
for{at= *_i32(a,uint32(b-3112))
if at==0{au= *_i32(a,uint32(b-5160))
I=au-D
av= *_i32(a,uint32(b-6184))
J=av-E
aw= *_i32(a,uint32(b-4136))
K=aw-C
ax= *_i32(a,uint32(b))
L=ax-B
N=I*I+J*J+K*K+L*L
O=q|base.B2i32(N<g)
if O!=0{P=N
}else{P=g
}
if O!=0{Q=o
}else{Q=p
}
r=Q
R=P
S=0
}else{r=p
R=g
S=q
}
T=o+1
if G!=T{b=b+4
o=T
p=r
g=R
q=S
continue
}
break
break
}
h=r
}
}else{h=D<<8+E<<16+C+B<<24
}
*_i32(a,uint32(z))=h
U=h
}else{U=A
}
*_u8(a,uint32(y))=uint8(U)
V=n+1
W= *_i32(a,uint32(l0)+4)
if V<W{n=V
continue
}
break
break
}
ay= *_i32(a,uint32(l0)+8)
X=W
s=ay
}else{X=k
s=w
}
Y=l+1
if Y<s{k=X
w=s
l=Y
continue
}
break
break
}
}else{}
Z= *_i32(a,uint32(l1)+12)
if 0<Z{aa=0
i=aa
ab=aa
for{d=l0+i
ac=16
j=l1+i
az= *_i32(a,uint32(j+ac))
*_i32(a,uint32(d+ac))=az
ad=2064
aA= *_i32(a,uint32(j+ad))
*_i32(a,uint32(d+ad))=aA
ae=1040
aB= *_i32(a,uint32(j+ae))
*_i32(a,uint32(d+ae))=aB
aC= *_i32(a,uint32(j)+uint32(_consts[16]))
*_i32(a,uint32(d+3088))=0
*_i32(a,uint32(d)+uint32(_consts[16]))=aC
af=ab+1
ag= *_i32(a,uint32(l1)+12)
if af<ag{i=i+4
ab=af
continue
}
break
break
}
e=ag
}else{e=Z
}
aD= *_i32(a,uint32(l0)+12)
if e<aD{ah=e
t=e<<2+l0+3088
for{ai=1
*_i32(a,uint32(t))=ai
aj=ah+ai
aE= *_i32(a,uint32(l0)+12)
if aj<aE{ah=aj
t=t+4
continue
}
break
break
}
aF= *_i32(a,uint32(l1)+12)
ak=aF
}else{ak=e
}
*_i32(a,uint32(l0)+12)=ak
}
}
m.G0=f+1024
return
}
func Fn2946(m*base.Module,l0 int32,l1 int32){a:=m.M
var R,e,A,f,B,g,h,C,j,D,E,w,F,k,G,l int32
var x,H,y,I,n,d,J,o,K,L,i,N,O int32
var b,P,Q,p,q,r,s,t,u,v,c,z,S,T,U,V int64
var W,X,Y,Z,aa,ab,ac,ad,ae int64
R=m.G0
e=R-16
m.G0=e
A=112
b= *_i64(a,uint32(l1)+64)
f=int32(uint32(base.I32_wrap_i64(b))>>3)&127
if uint32(f)<uint32(A){B=A
}else{B=240
}
g=B-f
P=base.I64_extend_i32_u(g)<<3
Q=P+b
*_i64(a,uint32(l1)+64)=Q
p=56
q=65280
r=40
s=16711680
t=24
u=4278190080
v=8
*_i64(a,uint32(e)+8)=b<<(uint(p)%64)|b&q<<(uint(r)%64)|(b&s<<(uint(t)%64)|b&u<<(uint(v)%64))|(int64(uint64(b)>>(uint(v)%64))&u|int64(uint64(b)>>(uint(t)%64))&s|(int64(uint64(b)>>(uint(r)%64))&q|int64(uint64(b)>>(uint(p)%64))))
c= *_i64(a,uint32(l1)+72)
*_i64(a,uint32(e))=c<<(uint(p)%64)|c&q<<(uint(r)%64)|(c&s<<(uint(t)%64)|c&u<<(uint(v)%64))|(int64(uint64(c)>>(uint(v)%64))&u|int64(uint64(c)>>(uint(t)%64))&s|(int64(uint64(c)>>(uint(r)%64))&q|int64(uint64(c)>>(uint(p)%64))))
if uint64(Q)<uint64(P){*_i64(a,uint32(l1)+72)=c+1
}else{}
h=128-f
if uint32(h)<=uint32(g){C=l1+80
if h!=0{base.MemoryCopy(m,C+f,int32(21277552),h)
}else{}
Fn2945(m,l1,C)
a=m.M
if uint32(f^255)<uint32(g){j=h
for{Fn2945(m,l1,j+21277552)
a=m.M
D=j+128
if uint32(j+255)<uint32(g){j=D
continue
}
break
break
}
E=D
}else{E=h
}
w=E
F=0
}else{w=0
F=f
}
k=l1+80
G=g-w
if G!=0{base.MemoryCopy(m,F+k,w+21277552,G)
}else{}
z= *_i64(a,uint32(l1)+64)
*_i64(a,uint32(l1)+64)=z+128
l=int32(uint32(base.I32_wrap_i64(z))>>3)&127
if 18446744073709551488<=uint64(z){S= *_i64(a,uint32(l1)+72)
*_i64(a,uint32(l1)+72)=S+1
}else{}
if 112<=uint32(l){x=128-l
if x!=0{base.MemoryCopy(m,l+k,e,x)
}else{}
Fn2945(m,l1,k)
a=m.M
H=0
y=x
}else{H=l
y=0
}
I=16-y
if I!=0{base.MemoryCopy(m,H+k,y+e,I)
}else{}
n= -48
for{d=l0+n
J=48
o=l1+n
K=55
T=int64(*_u8(a,uint32(o+K)))
*_u8(a,uint32(d+J))=uint8(T)
L=54
U=int64(*_u16(a,uint32(o+L)))
*_u8(a,uint32(d+49))=uint8(U)
i=o+J
V= *_i64(a,uint32(i))
W=int64(uint64(V)>>40)
*_u8(a,uint32(d+50))=uint8(W)
N=52
X=int64(*_u32(a,uint32(o+N)))
*_u8(a,uint32(d+51))=uint8(X)
Y= *_i64(a,uint32(i))
Z=int64(uint64(Y)>>24)
*_u8(a,uint32(d+N))=uint8(Z)
aa= *_i64(a,uint32(i))
ab=int64(uint64(aa)>>16)
*_u8(a,uint32(d+53))=uint8(ab)
ac= *_i64(a,uint32(i))
ad=int64(uint64(ac)>>8)
*_u8(a,uint32(d+L))=uint8(ad)
ae= *_i64(a,uint32(i))
*_u8(a,uint32(d+K))=uint8(ae)
O=n+8
if O!=0{n=O
continue
}
break
break
}
base.MemoryFill(m,l1,int32(0),int32(208))
m.G0=e+16
return
}
func Fn3010(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,K,L,b,r,N,O,P,Q,c,R,S,T,U,V,s int32
var W,X,Y,Z,aa,i,t,j,u,ab,v,w,x,ac,ad,d int32
var ae,af,ag,y,ah,e,ai,g,o,k,aj,ak,al,am,an,ao int32
var ap,aq,f,z,A,p,h,ar,l,as,B,at,au,C,av,aw int32
var D,ax,ay,q,E,F,n,az,aA,G,H,aB,aC int32
var I int64
_=Z
J=m.G0
K=m.G4
if J-K<65536{goto f
}
L=m.G0
b=L-48
m.G0=b
r=0
*_i32(a,uint32(b)+40)=r
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+28)=r
N= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+12)=b+28
O=Fn11538(m,N,8835349,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O== -1{goto b
}
Q= *_i32(a,uint32(b)+44)
c=Fn13252(m,27981064,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c==0{goto g
}
T=int32(*_u8(a,uint32(b)+32))
if T&1==0{goto c
}
U=int32(*_u8(a,uint32(c)+44))
if U&1==0{goto h
}
s= *_i32(a,uint32(b)+40)
if s!=0{goto i
}
j:Fn11511(m,3,9027873,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b+48
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:Fn11511(m,1,8776583,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
c:Y= *(*int32)(unsafe.Add(a,_consts[17]))
Z=Fn11547(m,l1,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i= *_i32(a,uint32(l1))
t= *_i32(a,uint32(c)+40)
j= *_i32(a,uint32(c)+48)
if j!=0{goto k
}
ac=Fn11470(m,1,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=ac
l:ae= *_i32(a,uint32(b)+28)
af= *_i32(a,uint32(c)+4)
m.T0[af].(func(*base.Module,int32,int32))(m,d,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(i-20))=d
*_i32(a,uint32(i-24))=c
y=i-8
*_i32(a,uint32(y))=0
I= *_i64(a,uint32(b)+32)
*_i64(a,uint32(i-16))=I
if I&1==0{goto b
}
ah= *_i32(a,uint32(c)+36)
e=Fn11462(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g= *_i32(a,uint32(c)+36)
if g!=0{goto m
}
n:o= *_i32(a,uint32(b)+40)
k= *_i32(a,uint32(o)+16)
if uint32(g)<uint32(k){goto o
}
if k==0{f=g
goto d
}
base.MemoryCopy(m,e,o+20,k)
f=g
d:if f==0{goto e
}
z=f&3
A=0
if 4<=uint32(f){goto p
}
E=A
q:F=z
n=E+e
r:az=int32(*_u8(a,uint32(n)))
aA=az^54
*_u8(a,uint32(n))=uint8(aA)
G=1
H=F-G
if H!=0{F=H
n=n+G
goto r
}
e:aB= *_i32(a,uint32(c)+8)
m.T0[aB].(func(*base.Module,int32,int32,int32))(m,d,e,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(y))=e
goto b
h:Fn11511(m,1,9027914,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
i:W= *_i32(a,uint32(s)+16)
if W!=0{goto c
}
goto j
k:u=Fn11470(m,1,j+t)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
v=1
w=j-u&(j-v)
x=u+w
*_u8(a,uint32(x-v))=uint8(w)
d=x
goto l
m:base.MemoryFill(m,e,int32(0),g)
goto n
o:aj= *_i32(a,uint32(c)+8)
m.T0[aj].(func(*base.Module,int32,int32,int32))(m,d,o+20,k)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(c)+12)
m.T0[al].(func(*base.Module,int32,int32))(m,e,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+28)
ao= *_i32(a,uint32(c)+4)
m.T0[ao].(func(*base.Module,int32,int32))(m,d,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c)+36)
f=aq
goto d
p:p=A
s:h=p+e
ar=int32(*_u8(a,uint32(h)))
l=54
as=ar^l
*_u8(a,uint32(h))=uint8(as)
B=h+1
at=int32(*_u8(a,uint32(B)))
au=at^l
*_u8(a,uint32(B))=uint8(au)
C=h+2
av=int32(*_u8(a,uint32(C)))
aw=av^l
*_u8(a,uint32(C))=uint8(aw)
D=h+3
ax=int32(*_u8(a,uint32(D)))
ay=ax^l
*_u8(a,uint32(D))=uint8(ay)
q=p+4
if f&-4!=q{p=q
goto s
}
if z==0{goto e
}
E=q
goto q
}
func Fn3284(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var Z,aa,ab,c,ac,ad,A,i,j,ae,B,af,C,o,g,ag int32
var D,ah,u,v,E,F,G,p,H,q,I,w,J,ai,aj,ak int32
var K,al,L,am,r,h,an,N,ao,x,y,O,P,Q,s,R int32
var t,S,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,T,b int32
var k,aB,l,U,aC,aD,aE,aF,aG,aH,V,e,aI,n,aJ,aK int32
var aL,W,aM,aN,aO,aP,aQ,aR,aS,aT,aU,X,aV,aW,aX,aY int32
var aZ,a0,a1,a2,Y,z,a3,d,a4,a5,f int32
_,_=aW,a4
Z=m.G0
aa=m.G4
if Z-aa<65536{goto k
}
ab=m.G0
c=ab-80
m.G0=c
if l0|l1==0{goto l
}
C=0
if l0==C{b=l1
k=C
goto h
}
o= *_i32(a,uint32(l0)+16)
g= *(*int32)(unsafe.Add(a,_consts[18]))
if o!=g{goto m
}
n:w= *_i32(a,uint32(l0-8))
if w==0{goto o
}
aj= *_i32(a,uint32(w))
ak= *_i32(a,uint32(aj)+48)
K=m.T0[ak].(func(*base.Module,int32)int32)(m,w)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if K!=0{f=K
goto c
}
L=0
Fn3285(m,8927279,L)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f=L
c:m.G0=c+80
return f
k:base.Wasm_trap_unreachable()
for{}
b:a4=Fn35521(m,c+16)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f=d
goto c
d:Fn11415(m,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
d=z
goto b
p:if k==0{d=e
goto b
}
a1=int32(*_u8(a,uint32(b)+4))
if a1&64!=0{d=e
goto b
}
a2= *_i32(a,uint32(b))
Y=a2-1
*_i32(a,uint32(b))=Y
if Y!=0{d=e
goto b
}
z=e
goto d
i:f=0
goto c
h:aB=2
*_u16(a,uint32(c)+20)=uint16(aB)
*_i32(a,uint32(c)+16)=26254004
l=0
*_i32(a,uint32(c)+12)=l
U=b+20
aC= *_i32(a,uint32(b)+16)
aD=Fn3115(m,c+16,U,aC,c+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto q
}
e=Fn33567(m,c+16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if e==0{goto r
}
aM=Fn33561(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(e))
aP= *_i32(a,uint32(aO)+12)
aQ=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,e,aM)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto p
}
Fn3285(m,9613941,U)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if k==0{goto e
}
aT=int32(*_u8(a,uint32(b)+4))
if aT&64!=0{goto e
}
aU= *_i32(a,uint32(b))
X=aU-1
*_i32(a,uint32(b))=X
if X!=0{goto e
}
Fn11415(m,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e:aW=Fn35521(m,c+16)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(e))
aZ= *_i32(a,uint32(aY)+4)
m.T0[aZ].(func(*base.Module,int32))(m,e)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto i
j:b=T
k=1
goto h
l:ac=Fn166(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
A= *_i32(a,uint32(ac))
i=Fn37997(m,A)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
B=j+20
if i!=0{goto s
}
t:af=0
*_u8(a,uint32(i+B))=uint8(af)
T=j
goto j
a:return 0
s:base.MemoryCopy(m,B,A,i)
goto t
u:r= *_i32(a,uint32(l0)+16)
h= *(*int32)(unsafe.Add(a,_consts[19]))
if r!=h{goto v
}
w:ap= *_i32(a,uint32(l0-20))
aq=Fn3164(m,ap,l0-24,0,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f=aq
goto c
m:ag=int32(*_u8(a,uint32(g)+16))
if ag&1!=0{goto x
}
G=o
y:p= *_i32(a,uint32(G)+8)
H=base.B2i32(p==g)
if p==g{q=H
goto f
}
if p!=0{G=p
goto y
}
q=H
f:I=q
z:if I==0{goto u
}
goto n
x:D= *_i32(a,uint32(o)+312)
if D==0{goto A
}
ah= *_i32(a,uint32(o)+328)
u=ah
v=D-1
B:E= *_i32(a,uint32(u))
F=base.B2i32(E==g)
if E==g{q=F
goto f
}
if v!=0{u=u+4
v=v-1
goto B
}
q=F
goto f
A:I=0
goto z
o:J=0
Fn3285(m,9036671,J)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=J
goto c
C:as= *_i32(a,uint32(l0)+20)
at= *_i32(a,uint32(as)+72)
au=m.T0[at].(func(*base.Module,int32,int32,int32)int32)(m,l0,c+16,6)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto D
}
aA= *_i32(a,uint32(c)+16)
T=aA
goto j
v:an=int32(*_u8(a,uint32(h)+16))
if an&1!=0{goto E
}
Q=r
F:s= *_i32(a,uint32(Q)+8)
R=base.B2i32(s==h)
if s==h{t=R
goto g
}
if s!=0{Q=s
goto F
}
t=R
g:S=t
G:if S==0{goto C
}
goto w
E:N= *_i32(a,uint32(r)+312)
if N==0{goto H
}
ao= *_i32(a,uint32(r)+328)
x=ao
y=N-1
I:O= *_i32(a,uint32(x))
P=base.B2i32(O==h)
if O==h{t=P
goto g
}
if y!=0{x=x+4
y=y-1
goto I
}
t=P
goto g
H:S=0
goto G
D:aw= *(*int32)(unsafe.Add(a,_consts[2]))
if aw!=0{goto i
}
ax= *_i32(a,uint32(l0)+16)
ay= *_i32(a,uint32(ax)+4)
*_i32(a,uint32(c))=ay+20
Fn11510(m,l3,8848343,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f=0
goto c
q:Fn3285(m,8850569,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if k==0{d=l
goto b
}
aG=int32(*_u8(a,uint32(b)+4))
if aG&64!=0{d=l
goto b
}
aH= *_i32(a,uint32(b))
V=aH-1
*_i32(a,uint32(b))=V
if V==0{z=l
goto d
}
d=l
goto b
r:n=0
Fn3285(m,8926377,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if k==0{d=n
goto b
}
aK=int32(*_u8(a,uint32(b)+4))
if aK&64!=0{d=n
goto b
}
aL= *_i32(a,uint32(b))
W=aL-1
*_i32(a,uint32(b))=W
if W==0{z=n
goto d
}
d=n
goto b
}
func Fn4509(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,c,T,U,V,W,X,Y,Z,aa,ab,ac,ad,p,ae,af int32
var q,ag,ah,ai,h,b,f,e,r,i,d,s,aj,ak,al,am int32
var an,t,ao,ap,aq,ar,as,u,j,at,v,au,w,k,av,l int32
var aw,ax,ay,x,n,y,az,z,A,B,aA,aB,C,D,E,aC int32
var F,G,H,I,aD,aE,aF,aG,o,aH,J,K,L,g,aI,aJ int32
var N,aK,aL int32
var O,P,aM,Q,R,aN,aO int64
S=m.G0
c=S-176
m.G0=c
*_i64(a,uint32(c)+152)= -1
T= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c+32))=c+152
*_i32(a,uint32(c)+16)=c+172
*_i32(a,uint32(c)+20)=c+168
*_i32(a,uint32(c)+24)=c+164
*_i32(a,uint32(c)+28)=c+160
U=Fn11538(m,T,8784300,c+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U== -1{goto b
}
O= *_i64(a,uint32(c)+152)
if O!=0{goto h
}
i:W= *_i32(a,uint32(c)+164)
X= *_i32(a,uint32(c)+160)
Y= *(*int32)(unsafe.Add(a,_consts[20]))
Z= *_i32(a,uint32(Y)+8)
aa=Fn4448(m,W,X,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto j
}
ac= *_i32(a,uint32(c)+172)
ad= *_i32(a,uint32(c)+168)
p= *(*int32)(unsafe.Add(a,_consts[20]))
ae= *_i32(a,uint32(p)+104)
af= *_i32(a,uint32(p)+108)
q=Fn4502(m,ac,ad,ae,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if q==0{goto k
}
ah=Fn13254(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ah
h= *_i32(a,uint32(c)+164)
b=Fn38022(m,20)
a=m.M
if b!=0{goto l
}
m:aM= *_i64(a,uint32(c)+152)
if aM==0{goto n
}
f=h
e=h
o:r= *_i32(a,uint32(c)+160)
i= *_i32(a,uint32(c)+164)
if uint32(r)<=uint32(f-i){o=e
goto c
}
d=Fn38022(m,36)
a=m.M
if d!=0{goto p
}
q:t=0
*_i32(a,uint32(d)+12)=t
*_i32(a,uint32(d)+32)=t
*_i64(a,uint32(d)+24)=0
ao= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(d))=ao
ap= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(d)+4)=ap
aq= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(d)+8)=aq
ar= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(d)+16)=ar
as= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(d)+20)=as
Q= *(*int64)(unsafe.Add(a,_consts[26]))
if uint64(Q)<=4294967295{goto r
}
s:u=i+r
R= *(*int64)(unsafe.Add(a,_consts[27]))
if uint64(R)<=4294967295{goto t
}
u:j=Fn36232(m,q,i,u,f,u,b,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if d!=0{goto v
}
w:if j<0{goto x
}
au= *_i32(a,uint32(b)+12)
w= *_i32(a,uint32(au))
k= *_i32(a,uint32(c)+164)
if uint32(f-k)<uint32(w){goto y
}
n=e
y=f+1
z:if b==0{goto e
}
az= *_i32(a,uint32(b))
if 0<az{goto A
}
B:B= *_i32(a,uint32(b)+16)
if B!=0{goto C
}
e:aA= *(*int32)(unsafe.Add(a,_consts[28]))
if aA!=0{goto d
}
aO= *_i64(a,uint32(c)+152)
if aO==0{o=n
goto c
}
f=y
e=n
goto o
b:m.G0=c+176
return
a:return
h: *_i64(a,uint32(c)+152)=O-1
goto i
j: *_i32(a,uint32(l1)+8)=2
goto b
k: *_i32(a,uint32(l1)+8)=2
goto b
l: *_i32(a,uint32(b)+16)=0
P=0
*_i64(a,uint32(b)+8)=P
*_i64(a,uint32(b))=P
goto m
f:aI= *_i32(a,uint32(c)+164)
aJ= *_i32(a,uint32(c)+160)
N=aI+aJ
if uint32(g)<uint32(N){goto D
}
Fn11572(m,l1,9844351,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
c:if b==0{goto E
}
aH= *_i32(a,uint32(b))
if 0<aH{goto F
}
G:L= *_i32(a,uint32(b)+16)
if L!=0{goto H
}
I:Fn38023(m,b)
a=m.M
E:g=o
goto f
n:o=h
goto c
g:Fn36266(m,c+48,I,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c))=c+48
Fn10898(m,0,2,8632446,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l1))
Fn13315(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
x:if b==0{goto J
}
aC= *_i32(a,uint32(b))
if 0<aC{goto K
}
L:H= *_i32(a,uint32(b)+16)
if H!=0{goto M
}
N:Fn38023(m,b)
a=m.M
J:if j== -1{g=e
goto f
}
I=j
goto g
O:if b==0{goto P
}
aB= *_i32(a,uint32(b))
if 0<aB{goto Q
}
R:E= *_i32(a,uint32(b)+16)
if E!=0{goto S
}
T:Fn38023(m,b)
a=m.M
P:I= -2
goto g
p:s=0
*_i32(a,uint32(d)+12)=s
*_i32(a,uint32(d)+32)=s
*_i64(a,uint32(d)+24)=0
aj= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(d))=aj
ak= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(d)+4)=ak
al= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(d)+8)=al
am= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(d)+16)=am
an= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(d)+20)=an
goto q
r: *_u32(a,uint32(d))=uint32(Q)
goto s
t: *_u32(a,uint32(d)+4)=uint32(R)
goto u
v:v= *_i32(a,uint32(d)+28)
if v!=0{goto U
}
V:Fn38023(m,d)
a=m.M
goto w
U:Fn38023(m,v)
a=m.M
goto V
d:goto O
y:av= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(av))
aw= *_i32(a,uint32(c)+160)
if uint32(aw)<=uint32(l){goto d
}
if uint32(l)<uint32(e-k){goto d
}
Fn11572(m,l1,e,k+l-e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
aN= *_i64(a,uint32(c)+152)
*_i64(a,uint32(c)+152)=aN-1
ay= *_i32(a,uint32(c)+164)
x=ay+w
n=x
y=x
goto z
A:z= *_i32(a,uint32(b)+8)
if z!=0{goto W
}
X:A= *_i32(a,uint32(b)+12)
if A!=0{goto Y
}
Z: *_i32(a,uint32(b))=0
goto B
W:Fn38023(m,z)
a=m.M
goto X
Y:Fn38023(m,A)
a=m.M
goto Z
C:Fn36221(m,B)
a=m.M
*_i32(a,uint32(b)+16)=0
goto e
Q:C= *_i32(a,uint32(b)+8)
if C!=0{goto aa
}
ab:D= *_i32(a,uint32(b)+12)
if D!=0{goto ac
}
ad: *_i32(a,uint32(b))=0
goto R
aa:Fn38023(m,C)
a=m.M
goto ab
ac:Fn38023(m,D)
a=m.M
goto ad
S:Fn36221(m,E)
a=m.M
*_i32(a,uint32(b)+16)=0
goto T
K:F= *_i32(a,uint32(b)+8)
if F!=0{goto ae
}
af:G= *_i32(a,uint32(b)+12)
if G!=0{goto ag
}
ah: *_i32(a,uint32(b))=0
goto L
ae:Fn38023(m,F)
a=m.M
goto af
ag:Fn38023(m,G)
a=m.M
goto ah
M:Fn36221(m,H)
a=m.M
*_i32(a,uint32(b)+16)=0
goto N
F:J= *_i32(a,uint32(b)+8)
if J!=0{goto ai
}
aj:K= *_i32(a,uint32(b)+12)
if K!=0{goto ak
}
al: *_i32(a,uint32(b))=0
goto G
ai:Fn38023(m,J)
a=m.M
goto aj
ak:Fn38023(m,K)
a=m.M
goto al
H:Fn36221(m,L)
a=m.M
*_i32(a,uint32(b)+16)=0
goto I
D:Fn11572(m,l1,g,N-g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
goto b
}
func Fn4603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,i,q,e,d,j,r,f,s,t,u,v,w,x int32
var y,z,A,B,C,D,E,F,G,H,c,I,g,J,K,L int32
var N,O,P,Q,R,S,T,U,V,k,W,X,Y,Z,aa,ab int32
var ac,ad,ae,h,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,b,l,av int32
n=m.G0
o=m.G4
if n-o<65536{goto j
}
p=m.G0
m.G0=p-32
if uint32(l0)<=1119{e=l0<<1+22603168
goto e
}
if uint32(l0+-8192)<=4351{e=l0<<1+22589024
goto e
}
if uint32(l0-19968)<=20991{e=l0<<1+22574176
goto e
}
i= *(*int32)(unsafe.Add(a,_consts[29]))
if l0<i{goto f
}
q= *(*int32)(unsafe.Add(a,_consts[30]))
if q<=l0{goto f
}
e=(l0-i)<<1+22656096
e:d=int32(*_u16(a,uint32(e)))
if d!=0{goto k
}
f:if l0<=65292{goto l
}
switch l0-65504{case 0:goto m
case 1:goto n
case 2:goto o
default:}
if l0==65293{goto p
}
if l0==65340{c=8512
goto c
}
d:l=0
q:av=m.G0
m.G0=av+32
return l
j:base.Wasm_trap_unreachable()
for{}
b:l=b
goto q
g:b= -1
goto b
r:ae=int32(*_u8(a,uint32(l1)+29))
if ae<<8!=1024{goto s
}
h: *_i32(a,uint32(l1)+28)=1024
ar= *_i32(a,uint32(l1)+24)
as= *_i32(a,uint32(l1)+16)
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,92,ar)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if 0<=at{goto d
}
goto g
c:I=int32(*_u8(a,uint32(l1)+29))
if I<<8!=512{goto t
}
u: *_i32(a,uint32(l1)+28)=512
k= -1
W= *_i32(a,uint32(l1)+24)
X= *_i32(a,uint32(l1)+16)
Y=m.T0[X].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>8)&127,W)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{b=k
goto b
}
aa= *_i32(a,uint32(l1)+24)
ab= *_i32(a,uint32(l1)+16)
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,c&127,aa)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if 0<=ac{goto d
}
b=k
goto b
p:c=8541
goto c
i:r=int32(*_u8(a,uint32(l1)+29))
if r!=0{goto v
}
w: *_i32(a,uint32(l1)+28)=0
E= *_i32(a,uint32(l1)+24)
F= *_i32(a,uint32(l1)+16)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,j,E)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if 0<=G{goto d
}
goto g
k:if 32896<uint32(d){goto d
}
if uint32((d-128)&65535)<8353{goto d
}
if 127<uint32(d){c=d
goto c
}
j=d
goto i
l:if l0==0{goto x
}
if l0==165{goto r
}
if l0!=8741{goto d
}
c=8514
goto c
x:j=l0
goto i
o:c=8780
goto c
n:c=8562
goto c
m:c=8561
goto c
v:f= -1
s= *_i32(a,uint32(l1)+24)
t= *_i32(a,uint32(l1)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,27,s)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u<0{b=f
goto b
}
w= *_i32(a,uint32(l1)+24)
x= *_i32(a,uint32(l1)+16)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,40,w)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y<0{b=f
goto b
}
A= *_i32(a,uint32(l1)+24)
B= *_i32(a,uint32(l1)+16)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,66,A)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C<0{b=f
goto b
}
goto w
a:return 0
t:g= -1
J= *_i32(a,uint32(l1)+24)
K= *_i32(a,uint32(l1)+16)
L=m.T0[K].(func(*base.Module,int32,int32)int32)(m,27,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<0{b=g
goto b
}
O= *_i32(a,uint32(l1)+24)
P= *_i32(a,uint32(l1)+16)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,36,O)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q<0{b=g
goto b
}
S= *_i32(a,uint32(l1)+24)
T= *_i32(a,uint32(l1)+16)
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,66,S)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<0{b=g
goto b
}
goto u
s:h= -1
af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,27,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<0{b=h
goto b
}
aj= *_i32(a,uint32(l1)+24)
ak= *_i32(a,uint32(l1)+16)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,40,aj)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<0{b=h
goto b
}
an= *_i32(a,uint32(l1)+24)
ao= *_i32(a,uint32(l1)+16)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,74,an)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap<0{b=h
goto b
}
goto h
goto h
}
func Fn5443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,N,k,O,P,Q,R,l int64
var S,T,U,e,i,p,c,V,W,X,t,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,q,ah,u,ai,aj,n,ak,f,al,g,v,am int32
var w,an,ao,ap,aq,ar,as,b,x,at,y,au,av,z,aw,ax int32
var ay,az,A,aA,aB,aC,aD,aE,aF,B,aG,C,aH,D,aI,E int32
var aJ,aK,F,aL,aM,aN,j,G,aO,aP,H,aQ,I,aR,J,K int32
var o,aS,L,r,h,aT,aU,aV,aW,d int32
_,_=af,aC
s=0
S=m.G0
T=m.G4
if S-T<65536{goto j
}
U=m.G0
e=U-16
m.G0=e
i= *_i32(a,uint32(l0)+4)
p=1
c=Fn11470(m,p,48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c))=i
*_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=23284540
*_i32(a,uint32(e)+12)=0
W=int32(*_u8(a,uint32(i)+4))
if W&8!=0{goto g
}
X= *_i32(a,uint32(i))
t= *_i32(a,uint32(X))
Y= *_i32(a,uint32(t)+864)
Z= *_i32(a,uint32(Y)+88)
N=m.T0[Z].(func(*base.Module,int32)int64)(m,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if base.I32_wrap_i64(N)<40100{goto g
}
ab=int32(*_u16(a,uint32(l2)+14))
ac=ab&65523|8
*_u16(a,uint32(l2)+14)=uint16(ac)
ad=Fn5430(m,l2,l1,e+12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
switch ad+1{case 0:goto k
default:q=l1
case 2:goto l
}
m:ah= *_i32(a,uint32(i))
u= *_i32(a,uint32(ah))
ai= *_i32(a,uint32(u)+864)
aj= *_i32(a,uint32(ai)+40)
n=m.T0[aj].(func(*base.Module,int32)int32)(m,u)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(c)+28)=n
if n==0{goto n
}
ao= *_i32(a,uint32(q)+16)
ap= *_i32(a,uint32(n)+4)
aq= *_i32(a,uint32(ap))
ar=m.T0[aq].(func(*base.Module,int32,int32,int32)int32)(m,n,q+20,ao)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b= *_i32(a,uint32(e)+12)
if ar==0{goto o
}
if b==0{goto c
}
x= *_i32(a,uint32(b)+4)
if x&64!=0{goto c
}
at= *_i32(a,uint32(b))
y=at-1
*_i32(a,uint32(b))=y
if y!=0{goto c
}
if x&128!=0{goto p
}
Fn11415(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c:av= *_i32(a,uint32(i))
z= *_i32(a,uint32(av))
aw= *_i32(a,uint32(z)+864)
ax= *_i32(a,uint32(aw)+68)
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,z)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=1295{goto q
}
A= *_i32(a,uint32(c)+28)
aA= *_i32(a,uint32(A)+4)
aB= *_i32(a,uint32(aA)+48)
aC=m.T0[aB].(func(*base.Module,int32,int32)int32)(m,A,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+28)=0
g:aE=int32(*_u16(a,uint32(l2)+14))
aF=aE&65523
*_u16(a,uint32(l2)+14)=uint16(aF)
d=p
b:m.G0=e+16
return d
j:base.Wasm_trap_unreachable()
for{}
a:return 0
o:if b==0{goto d
}
C= *_i32(a,uint32(b)+4)
if C&64!=0{goto d
}
aH= *_i32(a,uint32(b))
D=aH-1
*_i32(a,uint32(b))=D
if D!=0{goto d
}
if C&128!=0{goto r
}
Fn11415(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d:E= *_i32(a,uint32(c)+28)
aJ= *_i32(a,uint32(E)+4)
aK= *_i32(a,uint32(aJ)+96)
F=m.T0[aK].(func(*base.Module,int32)int32)(m,E)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(c)+32)=F
if F!=0{goto s
}
t:aM=int32(*_u8(a,uint32(l0)+16))
aN=aM|8
*_u8(a,uint32(l0)+16)=uint8(aN)
if l3==0{l=s
goto e
}
j= *_i32(a,uint32(l3))
k=18
G=0
aO=int32(*_u8(a,uint32(j)+8))
if aO&4!=0{goto u
}
I= *_i32(a,uint32(j)+16)
aR= *_i32(a,uint32(j)+12)
J= *_i32(a,uint32(I+(aR|base.I32_wrap_i64(k))<<2))
if J== -1{r=G
goto f
}
K=J
v:o=K+I
P= *_i64(a,uint32(o)+16)
if P!=k{goto h
}
aS= *_i32(a,uint32(o)+24)
if aS!=0{goto h
}
h=o
i:if h==0{l=s
goto e
}
aT=int32(*_u8(a,uint32(h)+8))
if aT==4{goto w
}
R=Fn13641(m,h,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
l=R
e:aV=int32(*_u8(a,uint32(c)+44))
aW=aV&254|base.I32_wrap_i64(l)&1
*_u8(a,uint32(c)+44)=uint8(aW)
d=p
goto b
q:B=0
Fn5440(m,l0,B,9124145,223)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d=B
goto b
l:ag= *_i32(a,uint32(e)+12)
q=ag
goto m
k:af=Fn37985(m,l0+32,l2+8)
a=m.M
d=0
goto b
n:f=0
Fn5440(m,l0,f,9124145,205)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g= *_i32(a,uint32(e)+12)
if g==0{d=f
goto b
}
v= *_i32(a,uint32(g)+4)
if v&64!=0{d=f
goto b
}
am= *_i32(a,uint32(g))
w=am-1
*_i32(a,uint32(g))=w
if w!=0{d=f
goto b
}
if v&128!=0{goto x
}
Fn11415(m,g)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=f
goto b
x:Fn38023(m,g)
a=m.M
d=f
goto b
p:Fn38023(m,b)
a=m.M
goto c
r:Fn38023(m,b)
a=m.M
goto d
s: *_i32(a,uint32(c)+36)=0
goto t
f:h=r
goto i
u:O=int64(*_u32(a,uint32(j)+20))
if uint64(k)<uint64(O){goto y
}
z:h=0
goto i
y:aP= *_i32(a,uint32(j)+16)
H=aP+base.I32_wrap_i64(k)<<4
aQ=int32(*_u8(a,uint32(H)+8))
if aQ!=0{r=H
goto f
}
goto z
A:r=G
goto f
h:L= *_i32(a,uint32(o)+12)
if L!= -1{K=L
goto v
}
goto A
w:Q= *_i64(a,uint32(h))
l=Q
goto e
}
func Fn5656(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,h,v,o,W,X,w,Y,Z,x,aa,i,ab,j,c,ac int32
var ad,k,ae,y,af,p,q,z,A,B,l,C,n,D,ag,r int32
var ah,ai,aj,s,ak,al,E,am,an,F,ao,G,ap,H,aq,I int32
var J,K,ar,L,d,t,N,b,as,at,O,au,P,av,aw,ax int32
var ay,az,Q,R,aA,aB,aC,S,aD,e,aE,aF,g,aG,aH,f int32
var aI,T,U,aJ,aK,u int32
V=m.G0
h=V-16
m.G0=h
v= *_i32(a,uint32(l0)+28)
switch v{case 0:goto j
case 1:goto k
default:}
if uint32(v)<3{goto l
}
j:x=2
Fn11502(m,x,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=h+16
return
e:N= *_i32(a,uint32(d)+16)
b=Fn11465(m,N,2,24)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+16)=N<<1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
if t!=0{goto m
}
Q=0
R=20
aA= *_i32(a,uint32(d)+16)
aB= *(*int32)(unsafe.Add(a,_consts[31]))
aC=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
S=Fn36680(m,Q,b+R,d+R,aA,Q,aB,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+16)=S
e=S
n:aE=int32(*_u8(a,uint32(b)+4))
if aE&64!=0{goto f
}
aF= *_i32(a,uint32(b))
if aF!=1{goto f
}
g=Fn11467(m,b,1,e,24)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=e
aH= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=aH& -513
u=g
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
goto b
h:J= *(*int32)(unsafe.Add(a,_consts[33]))
K=0
Fn10898(m,K,8192,9042920,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if J!=0{goto o
}
L=0
p:d=I
t=L
goto e
l:j=l0+48
c= *(*int32)(unsafe.Add(a,_consts[34]))
ac=int32(*_u8(a,uint32(l0)+56))
if ac==8{goto q
}
r=c
r:if r==0{goto s
}
ai= *_i32(a,uint32(r)+4)
Fn11503(m,3,1,ai+20,0,j)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
k:o=l0+48
W=int32(*_u8(a,uint32(l0)+56))
if W==6{goto t
}
w=Fn11520(m,o,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if w!=0{I=w
goto h
}
Fn11503(m,9,1,0,4,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
t:X= *_i32(a,uint32(o))
I=X
goto h
a:return
c:s=l0- -64
ak=int32(*_u8(a,uint32(l0)+72))
if ak==6{goto u
}
E=Fn11520(m,s,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if E!=0{F=E
goto i
}
Fn11503(m,9,2,0,4,s)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
q:if c==0{goto c
}
ad= *_i32(a,uint32(j))
k= *_i32(a,uint32(ad)+16)
if k==c{goto c
}
ae=int32(*_u8(a,uint32(c)+16))
if ae&1!=0{goto v
}
B=k
w:l= *_i32(a,uint32(B)+8)
C=base.B2i32(l==c)
if l==c{n=C
goto d
}
if l!=0{B=l
goto w
}
n=C
d:D=n
x:if D!=0{goto c
}
ag= *(*int32)(unsafe.Add(a,_consts[34]))
r=ag
goto r
v:y= *_i32(a,uint32(k)+312)
if y==0{goto y
}
af= *_i32(a,uint32(k)+328)
p=af
q=y-1
z:z= *_i32(a,uint32(p))
A=base.B2i32(z==c)
if z==c{n=A
goto d
}
if q!=0{p=p+4
q=q-1
goto z
}
n=A
goto d
y:D=0
goto x
s:Fn11503(m,9,1,0,18,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
i:ao= *_i32(a,uint32(j))
G=ao-16
ap= *_i32(a,uint32(G))
if ap!=0{d=F
t=G
goto e
}
H=0
Fn13876(m,H,9048978,H)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
u:al= *_i32(a,uint32(s))
F=al
goto i
o:L=J-16
goto p
m:at= *_i32(a,uint32(t))
O=20
au= *_i32(a,uint32(d)+16)
P=Fn36679(m,at,b+O,d+O,au,h+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+16)=P
aw= *_i32(a,uint32(h)+12)
if aw==0{e=P
goto n
}
ax= *_i32(a,uint32(l0)+28)
Fn11511(m,ax,9062201,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn11415(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
f:f=Fn11462(m,(e+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
T=e+1
if T!=0{goto A
}
B:aJ=int32(*_u8(a,uint32(b)+4))
if aJ&64!=0{u=f
goto g
}
aK= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aK-1
u=f
goto g
A:U=20
base.MemoryCopy(m,f+U,b+U,T)
goto B
}
func Fn6018(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,Z,aa,ab,b,ac,x,ad,y,z,A,h,ae,af,B,C int32
var ag,e,i,ah,D,ai,aj,E,F,G,H,I,J,K,ak,L int32
var al,am,d,c,an,j,k,ao,ap,aq,ar,as,N,O,P,l int32
var n,at,au,av,aw,Q,R,o,f,ax,ay,az,aA,S,p,q int32
var r,T,s,g,aB int32
var aC,t,U,V,aD,u,W,X,aE,v,Y int64
w=0
Z=m.G0
aa=m.G4
if Z-aa<65536{goto g
}
ab=m.G0
b=ab-32
m.G0=b
ac= *_i32(a,uint32(l0)+28)
if ac!=2{goto h
}
y= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(y-12))
A= *_i32(a,uint32(y-16))
h=l0+48
ae=int32(*_u8(a,uint32(l0)+56))
if ae==6{goto i
}
B=1
C=Fn11520(m,h,B)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if C!=0{e=C
goto c
}
H=9
I=h
J=B
K=4
j:Fn11503(m,H,J,0,K,I)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:m.G0=b+32
return
g:base.Wasm_trap_unreachable()
for{}
d:L= *_i32(a,uint32(e)+16)
if L==0{goto k
}
t= *_i64(a,uint32(b)+24)
if t<=0{goto l
}
U=4026531840
if uint64(U)<=uint64(t){goto m
}
V=t
n:d=base.I32_wrap_i64(V)
c=Fn11462(m,(d+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
j=L-1
if 256<=uint32(j){goto o
}
u=base.I64_extend_i32_u(j)
W=int64(uint64(u)>>1)|u
X=int64(uint64(W)>>2)|W
O=20
P=0
l=P
n=P
p:at= *_i32(a,uint32(A)+4)
m.T0[at].(func(*base.Module,int32,int32))(m,b+8,z)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *(*int32)(unsafe.Add(a,_consts[2]))
if av!=0{goto q
}
Q= *_i32(a,uint32(b)+16)
if Q==0{s=l
g=n
goto e
}
aE= *_i64(a,uint32(b)+8)
R=Q
o=l
v=aE&((int64(uint64(X)>>4)|X)*72340172838076673)
f=n
r:Y=v&255
if uint64(u)<uint64(Y){goto s
}
aA=int32(*_u8(a,uint32(e+O+base.I32_wrap_i64(Y))))
*_u8(a,uint32(f+(c+O)))=uint8(aA)
S=0
p=f+1
if uint32(d)<=uint32(p){s=S
g=p
goto e
}
q=S
r=p
t:T=R-1
if T!=0{R=T
o=q
v=int64(uint64(v)>>8)
f=r
goto r
}
s=q
g=r
e:if uint32(g)<uint32(d){l=s
n=g
goto p
}
u: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
aB=0
*_u8(a,uint32(d+c)+20)=uint8(aB)
goto b
f:H=G
I=E
J=F
K=0
goto j
h:x=2
Fn11502(m,x,x)
a=m.M
ad=m.ExcPending
if ad==0{E=w
F=w
G=1
goto f
}
a:return
c:i=l0- -64
ah=int32(*_u8(a,uint32(l0)+72))
if ah==4{goto v
}
D=2
ai=Fn11526(m,i,b+24,D)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto d
}
E=i
F=D
G=9
goto f
i:af= *_i32(a,uint32(h))
e=af
goto c
v:aC= *_i64(a,uint32(i))
*_i64(a,uint32(b)+24)=aC
goto d
k:Fn11516(m,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
l:Fn11511(m,2,9435437,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
m:V=U
goto n
o:k=0
w:ao= *_i32(a,uint32(A)+8)
aD=m.T0[ao].(func(*base.Module,int32,int64,int64)int64)(m,z,0,base.I64_extend_i32_u(j))
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[2]))
if aq!=0{goto x
}
as=int32(*_u8(a,uint32(e+20+base.I32_wrap_i64(aD))))
*_u8(a,uint32(k+c+20))=uint8(as)
N=k+1
if d!=N{k=N
goto w
}
goto u
x:Fn11415(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
q:Fn11415(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
s:if o<50{goto y
}
Fn11415(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b))=50
ay= *(*int32)(unsafe.Add(a,_consts[35]))
Fn13876(m,ay,8534374,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
y:q=o+1
r=f
goto t
}
func Fn6170(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,c,O,P,b,Q,R,S,T,U,V,W,d,i,X,o int32
var Y,Z,p,w,aa,x,ab,ac,y,e,j,ad,z,ae,A,af int32
var ag,ah,q,B,ai,aj,ak,al,C,am,an,ao,k,ap,D,E int32
var r,f,s,h,F,t,G,H,l,n,I,J,aq,ar,as,u int32
var at,au,g,av,aw,K,ax,v,ay,L,az int32
_,_=R,an
N=m.G0
c=N-16
m.G0=c
*_i32(a,uint32(c)+8)=0
O=int32(*_u8(a,uint32(l0)+24))
if O==8{goto f
}
g:Q= *(*int32)(unsafe.Add(a,_consts[36]))
R=Fn11970(m,Q,8421528,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:W=m.G0
d=W-16
m.G0=d
*_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
i= *_i32(a,uint32(l0)+28)
X=int32(*_u8(a,uint32(l0)+27))
if X&8!=0{goto j
}
Fn6483(m,d,i,9242267,4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if i!=0{goto k
}
l:ab= *_i32(a,uint32(d))
*_i32(a,uint32(c))=ab
ac= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c+4))=ac
y=0
m:m.G0=d+16
if y== -1{goto n
}
e= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(c))
ad=int32(*_u8(a,uint32(b)+148))
if ad&2!=0{goto o
}
ai=Fn6489(m,b,j,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if 0<=ai{goto d
}
Fn11415(m,j)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p:T=Fn6590(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=T{goto i
}
Fn6055(m,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto h
f:P= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(P-8))
if b!=0{goto p
}
goto g
a:return
j:o=0
Fn11503(m,10,i,o,o,o)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
y= -1
goto m
k:p=l0+48
w=i
q:Fn6523(m,d,p,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
x=w-1
if x!=0{p=p+16
w=x
goto q
}
goto l
n: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,j)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
C=int32(*_u16(a,uint32(b)+148))
if C==0{goto r
}
if C&2!=0{goto e
}
k=Fn6501(m,b,c+12)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if k!=0{goto s
}
t: *_i32(a,uint32(l1)+8)=2
goto b
o:z= *_i32(a,uint32(b)+164)
if z!=0{goto u
}
v:Fn13748(m,b+164,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+164)
ah= *_i32(a,uint32(b)+168)
q=ah
B=ag
w:if e!=0{goto x
}
y: *_i32(a,uint32(b)+168)=e+q
goto d
u:ae= *_i32(a,uint32(b)+172)
A= *_i32(a,uint32(b)+168)
if uint32(e)<uint32(ae-A){q=A
B=z
goto w
}
goto v
x:base.MemoryCopy(m,q+B,j,e)
goto y
r:am= *_i32(a,uint32(c)+8)
an=Fn6536(m,l0,l1,b,0,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
e:as= *_i32(a,uint32(c)+8)
u=Fn6595(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(u)+8)=as
*_i32(a,uint32(u))=4598
au=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(u)+4)=uint8(au)
g= *_i32(a,uint32(l0)+16)
av=int32(*_u8(a,uint32(l0)+24))
if av!=10{goto z
}
v= *_i32(a,uint32(g)+8)
ay= *_i32(a,uint32(g)+12)
L= *_i32(a,uint32(g)+16)
*_i32(a,uint32(l1)+8)=L
*_i32(a,uint32(l1)+4)=ay
*_i32(a,uint32(l1))=v
if L&65280==0{goto b
}
az= *_i32(a,uint32(v))
*_i32(a,uint32(v))=az+1
goto b
s:D=9314852
E=int32(*_u8(a,uint32(k)))
if E==0{goto A
}
r=k+1
f=D
s=6
h=E
B:F=int32(*_u8(a,uint32(f)))
if h!=F{l=f
n=h
goto c
}
if F==0{l=f
n=h
goto c
}
if s==0{l=f
n=h
goto c
}
t=1
G=f+t
H=int32(*_u8(a,uint32(r)))
if H!=0{r=r+t
f=G
s=s-t
h=H
goto B
}
l=G
n=0
c:I=l
J=n
C:aq=int32(*_u8(a,uint32(I)))
Fn11415(m,k)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if J-aq==0{goto e
}
goto t
A:I=D
J=0
goto C
z:aw= *_i32(a,uint32(l0)+20)
K= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=K
*_i32(a,uint32(l1)+4)=aw
*_i32(a,uint32(l1))=g
if K&65280==0{goto b
}
ax= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ax+1
goto b
}
func Fn6899(m*base.Module,l0 int32,l1 int32){a:=m.M
var az,aA,aB,b,p,y,aC,aD,aE,d,aF,z,aG,A,e,U int32
var V,B,f,C,g,D,aH,aI,E,W,X,Y,q,r,aJ,aK int32
var aL,Z,aa,F,h,G,i,H,aM,aN,I,ab,ac,ad,s,t int32
var aO,aP,aQ,j,ae,af,J,k,K,l,L,aR,aS,N,ag,ah int32
var ai,u,v,aT,aU,aV,aj,ak,O,n,P,o,Q,aW,aX,R int32
var al,am,an,w,x,aY,aZ,a0,ao,ap,a1,a2,aq,ar,a3,as int32
var S,T,at,a4,au,a5,a6,a7,a8,a9,av,ba,bb,aw,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,c,bn,bo,bp,ax,bq,ay int32
var br,bs,bt int32
_=bg
az=m.G0
aA=m.G4
if az-aA<65536{goto m
}
aB=m.G0
b=aB-80
m.G0=b
p= *_i32(a,uint32(l0)+16)
y=0
*_i32(a,uint32(b)+72)=y
*_i32(a,uint32(b)+68)=y
*_i32(a,uint32(b)+60)=y
aC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+48))=b+60
*_i32(a,uint32(b)+44)=b+68
*_i32(a,uint32(b)+40)=b- -64
*_i32(a,uint32(b)+36)=b+72
*_i32(a,uint32(b)+32)=b+56
aD=Fn11538(m,aC,8527508,b+32)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto n
}
d=p-83320
aF= *_i32(a,uint32(b)+56)
z=Fn6884(m,d,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if z<0{goto o
}
A= *_i32(a,uint32(b)+64)
switch A-4{case 0:goto p
default:case 3:goto q
}
g:ar=0
Fn10898(m,ar,2,9019547,ar)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+80
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n: *_i32(a,uint32(l1)+8)=2
goto b
o: *_i32(a,uint32(l1)+8)=2
goto b
h:a4= *_i32(a,uint32(l0)+28)
switch a4-2{case 0:goto r
case 1:goto s
default:}
Fn11495(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:S=as
T=4985
at=43
goto h
j:a1= *_i32(a,uint32(d))
a2=int32(*_u16(a,uint32(a1)+148))
if a2==1{goto t
}
aq=36
u:S=ao
T=ap
at=aq
goto h
q:j= *_i32(a,uint32(b)+72)
ae=8933743
af=int32(*_u8(a,uint32(j)))
if af!=0{goto v
}
ai=ae
w:u=ai
v=0
c:aT=Fn37838(m,v)
a=m.M
aU=int32(*_u8(a,uint32(u)))
aV=Fn37838(m,aU)
a=m.M
if aT-aV==0{as=j
goto i
}
aj=8933751
ak=int32(*_u8(a,uint32(j)))
if ak!=0{goto x
}
an=aj
y:w=an
x=0
d:aY=Fn37838(m,x)
a=m.M
aZ=int32(*_u8(a,uint32(w)))
a0=Fn37838(m,aZ)
a=m.M
if aY-a0!=0{goto g
}
ao=j
ap=4977
goto j
p:e= *_i32(a,uint32(b)+72)
U=8460850
V=int32(*_u8(a,uint32(e)))
if V!=0{goto z
}
Y=U
A:q=Y
r=0
e:aJ=Fn37838(m,r)
a=m.M
aK=int32(*_u8(a,uint32(q)))
aL=Fn37838(m,aK)
a=m.M
if aJ-aL==0{ao=e
ap=5012
goto j
}
Z=8794616
aa=int32(*_u8(a,uint32(e)))
if aa!=0{goto B
}
ad=Z
C:s=ad
t=0
f:aO=Fn37838(m,t)
a=m.M
aP=int32(*_u8(a,uint32(s)))
aQ=Fn37838(m,aP)
a=m.M
if aO-aQ!=0{goto g
}
as=e
goto i
z:B=e+1
f=U
C=3
g=V
D:D=int32(*_u8(a,uint32(f)))
if D==0{q=f
r=g
goto e
}
if C==0{q=f
r=g
goto e
}
if g!=D{goto E
}
F:E=1
W=f+E
X=int32(*_u8(a,uint32(B)))
if X!=0{B=B+E
f=W
C=C-E
g=X
goto D
}
Y=W
goto A
E:aH=Fn37838(m,g)
a=m.M
aI=Fn37838(m,D)
a=m.M
if aH!=aI{q=f
r=g
goto e
}
goto F
B:F=e+1
h=Z
G=3
i=aa
G:H=int32(*_u8(a,uint32(h)))
if H==0{s=h
t=i
goto f
}
if G==0{s=h
t=i
goto f
}
if i!=H{goto H
}
I:I=1
ab=h+I
ac=int32(*_u8(a,uint32(F)))
if ac!=0{F=F+I
h=ab
G=G-I
i=ac
goto G
}
ad=ab
goto C
H:aM=Fn37838(m,i)
a=m.M
aN=Fn37838(m,H)
a=m.M
if aM!=aN{s=h
t=i
goto f
}
goto I
v:J=j+1
k=ae
K=6
l=af
J:L=int32(*_u8(a,uint32(k)))
if L==0{u=k
v=l
goto c
}
if K==0{u=k
v=l
goto c
}
if l!=L{goto K
}
L:N=1
ag=k+N
ah=int32(*_u8(a,uint32(J)))
if ah!=0{J=J+N
k=ag
K=K-N
l=ah
goto J
}
ai=ag
goto w
K:aR=Fn37838(m,l)
a=m.M
aS=Fn37838(m,L)
a=m.M
if aR!=aS{u=k
v=l
goto c
}
goto L
x:O=j+1
n=aj
P=6
o=ak
M:Q=int32(*_u8(a,uint32(n)))
if Q==0{w=n
x=o
goto d
}
if P==0{w=n
x=o
goto d
}
if o!=Q{goto N
}
O:R=1
al=n+R
am=int32(*_u8(a,uint32(O)))
if am!=0{O=O+R
n=al
P=P-R
o=am
goto M
}
an=al
goto y
N:aW=Fn37838(m,o)
a=m.M
aX=Fn37838(m,Q)
a=m.M
if aW!=aX{w=n
x=o
goto d
}
goto O
t:aq=43
goto u
k:bc= *_i32(a,uint32(b)+76)
bd=Fn6956(m,d,z,bc,aw,at)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd<0{goto P
}
bk= *_i32(a,uint32(d))
bl=int32(*_u16(a,uint32(bk)+148))
if bl!=1{goto Q
}
c=Fn11436(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i64(a,uint32(c)+8)=0
*_u16(a,uint32(c)+4)=uint16(z)
*_i32(a,uint32(c))=T
bo= *_i32(a,uint32(d))
bp=int32(*_u8(a,uint32(bo)+200))
*_u8(a,uint32(c)+16)=uint8(bp)
ax=p-17756
bq= *_i32(a,uint32(ax))
if bq==0{goto R
}
ay=p-17752
br= *_i32(a,uint32(ay))
*_i32(a,uint32(br)+12)=c
*_i32(a,uint32(ay))=c
l:bs= *_i32(a,uint32(b)+76)
Fn11415(m,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
s: *_i32(a,uint32(b))=S
*_i32(a,uint32(b)+4)=A
a8= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+8)=a8
a9= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+12)=a9
av=0
ba=Fn6514(m,av,av,b+76,9190067,8549570,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
aw=ba
goto k
r: *_i32(a,uint32(b)+20)=A
*_i32(a,uint32(b)+16)=S
au=0
a5=Fn6514(m,au,au,b+76,9190067,8635180,b+16)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
aw=a5
goto k
P:bf= *(*int32)(unsafe.Add(a,_consts[37]))
bg=Fn11970(m,bf,8968659,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+76)
Fn11415(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
Q:m.T0[T].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,d,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto l
R: *_i32(a,uint32(ax))=c
*_i32(a,uint32(p-17752))=c
goto l
}
func Fn7453(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,b,J,K,L,N,O,P,Q,R,S,c,i,g,T,U int32
var d,V,W,j,k,l,X,e,n,Y,o,h,p,q,r,s int32
var t,Z,aa,ab,ac,ad,u,v,w,x,y,ae,af,ag,ah,ai int32
var aj,ak,z,A,B,C,D,E,al,am,an,ao,ap,f,aq,F int32
var ar,as,at int32
var G,au,av,H,aw,ax int64
_=R
I=m.G0
b=I-176
m.G0=b
J= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b- -64))=b+152
*_i32(a,uint32(b)+60)=b+160
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+52)=b+76
*_i32(a,uint32(b)+48)=b+168
K=Fn11538(m,J,8794246,b+48)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{goto c
}
G= *_i64(a,uint32(b)+168)
if 4294967296<=uint64(G+2147483648){goto g
}
O= *_i32(a,uint32(b)+72)
if O!=1{goto h
}
Q= *(*int32)(unsafe.Add(a,_consts[38]))
R=Fn11547(m,l1,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c= *_i32(a,uint32(l1))
i=base.I32_wrap_i64(G)
*_i32(a,uint32(c-28))=i
g=c-24
T= *_i32(a,uint32(g))
U= *_i32(a,uint32(b)+160)
d=T|U
*_i32(a,uint32(g))=d
V= *_i32(a,uint32(b)+76)
W=int32(*_u8(a,uint32(V)))
switch W-97{case 0:goto i
default:case 2:goto j
case 13:goto k
case 22:e=d
goto d
}
Fn11511(m,2,8970646,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:f= *_i32(a,uint32(l1))
aq= *_i32(a,uint32(f))
F=aq-1
*_i32(a,uint32(f))=F
if F==0{goto l
}
as= *_i32(a,uint32(f)+4)
if as&-1008!=0{goto e
}
Fn13207(m,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
c:m.G0=b+176
return
a:return
g:Fn11511(m,1,8961243,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
h:Fn11511(m,2,8970646,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
d:n=c-8
H= *_i64(a,uint32(n))
if e&512==0{goto f
}
if 0<H{goto f
}
Fn11511(m,4,8597203,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
i:l=c-20
X= *_i32(a,uint32(l))
*_i32(a,uint32(l))=X|4096
e=d
goto d
k:k=d|1536
*_i32(a,uint32(g))=k
av= *_i64(a,uint32(b)+152)
*_i64(a,uint32(c-8))=av
e=k
goto d
j:j=d|512
*_i32(a,uint32(g))=j
au= *_i64(a,uint32(b)+152)
*_i64(a,uint32(c-8))=au
e=j
goto d
f:o=c-32
h=Fn14134(m,i,H,e)
a=m.M
*_i32(a,uint32(o))=h
if h== -1{goto m
}
ad=Fn14137(m,h,2,b+80)
a=m.M
if ad!=0{goto n
}
aw= *_i64(a,uint32(b)+104)
if aw<0{goto o
}
aj= *_i32(a,uint32(o))
ak= *_i32(a,uint32(c-20))
z=Fn14135(m,aj,ak|1073741824)
a=m.M
*_i32(a,uint32(c-16))=z
if z== -1{goto p
}
ax= *_i64(a,uint32(b)+104)
*_i64(a,uint32(n))=ax
goto c
m:p= *(*int32)(unsafe.Add(a,_consts[39]))
q= *(*int32)(unsafe.Add(a,_consts[40]))
if q==0{goto q
}
s=q
r:if uint32(p)<=76{goto s
}
t=0
t:Z=int32(*_u16(a,uint32(t<<1)+uint32(_consts[41])))
aa= *_i32(a,uint32(s)+20)
ab=Fn37851(m,Z+26781896,aa)
a=m.M
*_i32(a,uint32(b))=ab
Fn10898(m,0,2,9585324,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
q:r=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=r
s=r
goto r
s:t=p
goto t
n:u= *(*int32)(unsafe.Add(a,_consts[39]))
v= *(*int32)(unsafe.Add(a,_consts[40]))
if v==0{goto u
}
x=v
v:if uint32(u)<=76{goto w
}
y=0
x:ae=int32(*_u16(a,uint32(y<<1)+uint32(_consts[41])))
af= *_i32(a,uint32(x)+20)
ag=Fn37851(m,ae+26781896,af)
a=m.M
*_i32(a,uint32(b)+32)=ag
Fn10898(m,0,2,9590289,b+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
u:w=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=w
x=w
goto v
w:y=u
goto x
o:Fn11511(m,4,8959646,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
p:A= *(*int32)(unsafe.Add(a,_consts[39]))
B= *(*int32)(unsafe.Add(a,_consts[40]))
if B==0{goto y
}
D=B
z:if uint32(A)<=76{goto A
}
E=0
B:al=int32(*_u16(a,uint32(E<<1)+uint32(_consts[41])))
am= *_i32(a,uint32(D)+20)
an=Fn37851(m,al+26781896,am)
a=m.M
*_i32(a,uint32(b)+16)=an
Fn10898(m,0,2,9585277,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
y:C=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=C
D=C
goto z
A:E=A
goto B
l:Fn13596(m,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto e
goto e
}
func Fn7787(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,b,T,v,U,h,V,i,c,W,X,j,Y,w,Z,o int32
var p,x,y,z,k,A,l,B,aa,q,ab,ac,r,ad,ae,af int32
var C,ag,s,D,ah,ai,aj,E,F,G,H,ak,I,J,al,K int32
var am,L,d,an,ao,N,ap,aq,f,ar,as,n,at,au,O,g int32
var av,aw,ax,e,ay,az,t,P,aA,aB int32
var aC,aD,u,Q,R int64
S=m.G0
b=S-32
m.G0=b
T= *_i32(a,uint32(l0)+28)
if T!=4{goto j
}
i=l0+48
c= *(*int32)(unsafe.Add(a,_consts[42]))
W=int32(*_u8(a,uint32(l0)+56))
if W==8{goto k
}
q=c
l:if q==0{goto m
}
ac= *_i32(a,uint32(q)+4)
E=3
F=i
G=1
H=ac+20
n:Fn11503(m,E,G,H,0,F)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:m.G0=b+32
return
j:v=4
Fn11502(m,v,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return
e:I= *_i32(a,uint32(i))
J=I-32
al= *_i32(a,uint32(J))
if al<0{goto o
}
u= *_i64(a,uint32(b)+24)
if uint64(u-9223372036854775807)<=9223372036854775809{goto p
}
Q=4026531840
if uint64(Q)<=uint64(u){goto q
}
R=u
r:L=base.I32_wrap_i64(R)
d=Fn11462(m,(L+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(d)+16)=L
*_i64(a,uint32(d)+8)=0
ao= *_i32(a,uint32(J))
N=d+20
ap= *_i32(a,uint32(b)+24)
aq= *_i32(a,uint32(b)+16)
f=Fn14031(m,ao,N,ap,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if f<=0{goto s
}
*_i32(a,uint32(d)+16)=f
O=0
*_u8(a,uint32(f+N))=uint8(O)
g= *_i32(a,uint32(l0)+64)
av= *_i32(a,uint32(g)+24)
if av==O{goto t
}
Fn11619(m,g,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(f)
goto b
c:r=l0+80
ad=int32(*_u8(a,uint32(l0)+88))
if ad==4{goto u
}
ae=Fn11526(m,r,b+24,3)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto g
}
C=0
Fn11503(m,9,3,C,C,r)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
k:if c==0{goto c
}
X= *_i32(a,uint32(i))
j= *_i32(a,uint32(X)+16)
if j==c{goto c
}
Y=int32(*_u8(a,uint32(c)+16))
if Y&1!=0{goto v
}
z=j
w:k= *_i32(a,uint32(z)+8)
A=base.B2i32(k==c)
if k==c{l=A
goto d
}
if k!=0{z=k
goto w
}
l=A
d:B=l
x:if B!=0{goto c
}
aa= *(*int32)(unsafe.Add(a,_consts[42]))
q=aa
goto l
v:w= *_i32(a,uint32(j)+312)
if w==0{goto y
}
Z= *_i32(a,uint32(j)+328)
o=Z
p=w-1
z:x= *_i32(a,uint32(o))
y=base.B2i32(x==c)
if x==c{l=y
goto d
}
if p!=0{o=o+4
p=p-1
goto z
}
l=y
goto d
y:B=0
goto x
m:Fn11503(m,9,1,0,18,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
g:s=l0+96
D=4
ah=int32(*_u8(a,uint32(l0)+104))
if ah==D{goto A
}
ai=Fn11526(m,s,b+16,4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto e
}
E=9
F=s
G=D
H=0
goto n
u:aC= *_i64(a,uint32(r))
*_i64(a,uint32(b)+24)=aC
goto g
A:aD= *_i64(a,uint32(s))
*_i64(a,uint32(b)+16)=aD
goto e
o:K=0
Fn11514(m,K,1,9049039,K)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
p: *_i32(a,uint32(l1)+8)=2
goto b
q:R=Q
goto r
t:Fn13804(m,g+8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(g)+16)=262
*_i32(a,uint32(g)+8)=d
goto f
h:if f!= -1{goto f
}
e= *(*int32)(unsafe.Add(a,_consts[39]))
*(*int32)(unsafe.Add(a,_consts[43]))=e
*_i32(a,uint32(I-24))=e
if e==6{goto i
}
if e==26{goto i
}
if e<= -10001{goto B
}
az=Fn37789(m,e)
a=m.M
t=az
C:if t!=0{goto D
}
P=9844351
E: *_i32(a,uint32(b)+8)=P
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=8511975
Fn10898(m,0,2,8631619,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
goto b
F:Fn13804(m,n+8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(n)+16)=1
goto h
s:Fn11415(m,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
n= *_i32(a,uint32(l0)+64)
at= *_i32(a,uint32(n)+24)
if at==0{goto F
}
Fn11614(m,n)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto h
B:ay=Fn14059(m,-10000-e)
a=m.M
t=ay
goto C
D:P=t
goto E
}
func Fn8743(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,c,h,v,i,w,f,x,j,y,z,k,l,n,o,A int32
var p,b,B,C,D,E,g,q,d,e,F,r,G int32
var s,H,t int64
u=m.G0
c=u-16
m.G0=c
h=1
v= *_i32(a,uint32(l0)+28)
if v!=h{goto e
}
f=l0+48
x=int32(*_u8(a,uint32(l0)+56))
if x==4{goto f
}
j=1
y=Fn11526(m,f,c+8,j)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y!=0{goto g
}
k=j
l=f
n=9
h:o=0
Fn11503(m,n,k,o,o,l)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
c:m.G0=c+16
return
d:p=base.I32_wrap_i64(t)
switch p{case 0:b=23788720
goto a
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
default:g=0
case 6:goto m
case 8:goto n
case 17:goto o
case 41:goto p
case 43:goto q
case 44:goto r
case 47:goto s
case 50:goto t
case 51:goto u
case 58:goto v
case 59:goto w
case 60:goto x
case 89:goto y
case 103:goto z
case 132:goto A
case 136:goto B
}
C:if g==0{goto D
}
q= *_i32(a,uint32(g))
d=Fn37997(m,q)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
r=e+20
if d!=0{goto E
}
F: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
G=0
*_u8(a,uint32(d+r))=uint8(G)
goto c
g:H= *_i64(a,uint32(c)+8)
t=H
goto d
e:i=1
Fn11502(m,i,i)
a=m.M
w=m.ExcPending
if w==0{k=0
l=0
n=h
goto h
}
b:return
f:s= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=s
t=s
goto d
a: *(*int32)(unsafe.Add(a,_consts[44]))=p
B=28119968
*(*int32)(unsafe.Add(a,_consts[45]))=B
C=28119956
D= *_i32(a,uint32(b))
*(*int32)(unsafe.Add(a,_consts[46]))=D
E= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[47]))=E
g=C
goto C
B:b=23788972
goto a
A:b=23788960
goto a
z:b=23788948
goto a
y:b=23788936
goto a
x:b=23788924
goto a
w:b=23788912
goto a
v:b=23788888
goto a
u:b=23788876
goto a
t:b=23788864
goto a
s:b=23788852
goto a
r:b=23788840
goto a
q:b=23788828
goto a
p:b=23788816
goto a
o:b=23788804
goto a
n:b=23788792
goto a
m:b=23788780
goto a
l:b=23788768
goto a
k:b=23788756
goto a
j:b=23788744
goto a
i:b=23788732
goto a
D: *_i32(a,uint32(l1)+8)=2
goto c
E:base.MemoryCopy(m,r,q,d)
goto F
}
func Fn8789(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,n,d,t,N,u,O,p,P,v,w,Q,x,R,o,y int32
var S,z,A,b,c,T,e,U,B,V,C,W,f,g,X,D int32
var Y,Z,E,h,i,aa,F,ab,ac,q,ad,j,k,ae,G,af int32
var ag,l,ah,H,ai,r,I,J,K,L,aj int32
s=0
n=m.G0
d=n+ -64
m.G0=d
t=1
N= *_i32(a,uint32(l0)+28)
if N!=t{goto g
}
p=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P!=6{goto h
}
x= *_i32(a,uint32(p))
if x!=0{o=x
goto d
}
R= *_i32(a,16)
A=0
b=R
i:c=A+20
if 256<=uint32(b){goto j
}
C=Fn14058(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if C==0{goto k
}
Z= *_i32(a,uint32(C)+16)
E= *_i32(a,uint32(Z))
if E==0{goto l
}
ac= *_i32(a,uint32(E))
*_i32(a,uint32(d)+60)=ac
q=Fn14060(m,1,n+-4,n+-32,16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if q!=0{goto m
}
*_i32(a,uint32(d)+16)=c
Fn10898(m,0,2,8619183,n+-48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
l=Fn11462(m,(b+28)&504)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l)+16)=b
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
H=l+20
if b!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
ai=0
*_u8(a,uint32(b+H))=uint8(ai)
b:m.G0=d- -64
return
e:Fn11503(m,J,L,0,I,K)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
g:u=1
Fn11502(m,u,u)
a=m.M
O=m.ExcPending
if O==0{I=0
J=t
K=s
L=s
goto e
}
a:return
f:I=16
J=9
K=p
L=z
goto e
d:y= *_i32(a,uint32(o)+16)
S=Fn37997(m,o+20)
a=m.M
if y==S{A=o
b=y
goto i
}
z=1
goto f
h:v=1
w=Fn11520(m,p,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if w==0{z=v
goto f
}
o=w
goto d
j: *_i32(a,uint32(d))=255
Fn10898(m,0,2,8553896,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=Fn11462(m,(b+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e)+16)=b
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
B=e+20
if b!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
V=0
*_u8(a,uint32(b+B))=uint8(V)
goto b
p:base.MemoryCopy(m,B,c,b)
goto q
c: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=r
goto b
k:f=Fn37997(m,c)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
D=g+20
if f!=0{goto r
}
s:Y=0
*_u8(a,uint32(f+D))=uint8(Y)
r=g
goto c
r:base.MemoryCopy(m,D,c,f)
goto s
l:h=Fn37997(m,c)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
F=i+20
if h!=0{goto t
}
u:ab=0
*_u8(a,uint32(h+F))=uint8(ab)
r=i
goto c
t:base.MemoryCopy(m,F,c,h)
goto u
m:j=Fn37997(m,q)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
G=k+20
if j!=0{goto v
}
w:af=0
*_u8(a,uint32(G+j))=uint8(af)
r=k
goto c
v:base.MemoryCopy(m,G,q,j)
goto w
n:base.MemoryCopy(m,H,c,b)
goto o
}
func Fn8843(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,Y,z,Z,aa,n,ab,ac,ad,ae,A,B,C,D,E int32
var j,af,F,o,ag,ah,G,H,ai,l,I,p,aj,ak,J,K int32
var al,am,L,q,an,r,ao,ap,N,O,aq,k,s,P,Q,R int32
var ar,b,c,d,e,as,at,f,g,au,av,t,u,S,aw,ax int32
var T,U,V,W,ay,az,v,w,x,y,aA,X,aB,aC int32
h=0
i= *_i32(a,uint32(l0)+28)
if uint32(i-7)<=4294967290{goto l
}
z=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==9{goto m
}
n:A=1
B= *(*int32)(unsafe.Add(a,_consts[2]))
if B!=0{goto o
}
C=9
p:if B!=0{goto q
}
D=14
r:b=z
c=A
d=C
e=D
b:Fn11503(m,d,c,0,e,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
return
e:return
d:Fn11185(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
X=Fn8844(m,F,E,base.I32_extend8_s(v),base.I32_extend8_s(w),y,x)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn11188(m,F)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if X<0{goto s
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(X)
goto e
f:W=0
Fn10898(m,W,8192,8962842,W)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[2]))
if az!=0{goto e
}
v=T
w=U
x=V
y=92
goto d
t:if an!=1{goto u
}
t=int32(*_u8(a,uint32(l)+20))
u=int32(*_u8(a,uint32(q)+20))
if f==0{T=t
U=u
V=g
goto f
}
S= *_i32(a,uint32(f)+16)
if 2<=uint32(S){goto v
}
if S==0{v=t
w=u
x=g
y= -1
goto d
}
ax=int32(*_u8(a,uint32(f)+20))
v=t
w=u
x=g
y=ax
goto d
g:Fn11511(m,3,8660953,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return
c:if I==1{goto t
}
goto g
w:at= *_i32(a,uint32(s))
f=k
g=at
goto c
l:Fn11502(m,2,6)
a=m.M
Y=m.ExcPending
if Y==0{b=h
c=h
d=1
e=0
goto b
}
a:return
h:E=l0- -64
j=9
af=int32(*_u8(a,uint32(l0)+72))
if af!=7{goto x
}
F= *_i32(a,uint32(n)+20)
if i==2{goto y
}
o=l0+80
ag=int32(*_u8(a,uint32(l0)+88))
if ag==6{goto z
}
G=3
H=Fn11520(m,o,G)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if H!=0{l=H
goto i
}
b=o
c=G
d=j
e=4
goto b
m:aa= *(*int32)(unsafe.Add(a,_consts[48]))
n= *_i32(a,uint32(z))
ab= *_i32(a,uint32(n)+16)
if aa==ab{goto h
}
ac= *(*int32)(unsafe.Add(a,_consts[49]))
ad= *_i32(a,uint32(n)+16)
if ac==ad{goto h
}
Fn11510(m,1,8987137,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto n
o:C=A
goto p
q:D=0
goto r
x:b=E
c=2
d=j
e=6
goto b
j:an= *_i32(a,uint32(q)+16)
if i==4{goto A
}
r=l0+112
ao=int32(*_u8(a,uint32(l0)+120))
if ao==6{goto B
}
N=5
O=Fn11520(m,r,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if O!=0{k=O
goto k
}
b=r
c=N
d=j
e=4
goto b
y:L=44
C:T=L
U=34
V=h
goto f
i:I= *_i32(a,uint32(l)+16)
if 4<=uint32(i){goto D
}
if I!=1{goto g
}
am=int32(*_u8(a,uint32(l)+20))
L=am
goto C
z:ah= *_i32(a,uint32(o))
l=ah
goto i
D:p=l0+96
aj=int32(*_u8(a,uint32(l0)+104))
if aj==6{goto E
}
J=4
K=Fn11520(m,p,J)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if K!=0{q=K
goto j
}
b=p
c=J
d=j
e=4
goto b
E:ak= *_i32(a,uint32(p))
q=ak
goto j
A:f=0
g=h
goto c
k:if i!=6{f=k
g=h
goto c
}
s=l0+128
P=int32(*_u8(a,uint32(l0)+136))
if P==6{goto w
}
if P==1{f=k
g=h
goto c
}
Q=6
R=Fn11520(m,s,Q)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if R!=0{f=k
g=R
goto c
}
b=s
c=Q
d=j
e=5
goto b
B:ap= *_i32(a,uint32(r))
k=ap
goto k
u:Fn11511(m,4,8660953,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
return
v:Fn11511(m,5,8660899,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
return
s: *_i32(a,uint32(l1)+8)=2
return
}
func Fn9227(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,ah,c,r,ai,D,aj,ak,s,al,am,an,ao,E,F,G int32
var H,t,g,ap,aq,I,J,ar,K,u,as,L,at,au,i,j int32
var k,l,av,v,w,h,N,O,aw,P,Q,R,ax,S,T,U int32
var ay,V,W,X,az,Y,Z,aa,aA,ab,n,ac,aB,d,aC,e int32
var aD,aE,aF,x,aG,aH,aI,b,aJ,f,aK,aL,aM,y,o,aN int32
var p,aO,aP int32
var ad,ae,aQ,q,z,af,A,ag,B,aR,aS int64
C=0
ad=0
ah=m.G0
c=ah-16
m.G0=c
*_i64(a,uint32(c)+8)=ad
r= *_i32(a,uint32(l1)+28)
if uint32(r-5)<=4294967292{goto k
}
D=l1+48
aj=int32(*_u8(a,uint32(l1)+56))
if aj==9{goto l
}
m:E=1
F= *(*int32)(unsafe.Add(a,_consts[2]))
if F!=0{goto n
}
G=9
o:if F!=0{goto p
}
H=14
q:i=G
j=D
k=E
l=H
c:Fn11503(m,i,k,0,l,j)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b:m.G0=c+16
return
d:ac=K+20
if base.I32_wrap_i64(B&1)!=0{goto r
}
aH=int32(*_u8(a,uint32(c)+8))
if aH&2==0{goto s
}
t:aI=int32(*_u16(a,uint32(g)+80))
b=Fn11126(m,ac,n,aI&1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if b==0{goto u
}
f=g+32
if l0!=0{goto v
}
*_i32(a,uint32(b)+28)=0
y= *_i32(a,uint32(f))
*_i32(a,uint32(b)+24)=y
if y!=0{goto w
}
*_i32(a,uint32(f)+4)=b
x: *_i32(a,uint32(f))=b
*_i32(a,uint32(b)+44)=f
aS= *_i64(a,uint32(f)+8)
*_i64(a,uint32(f)+8)=aS+1
o=b
e:aN= *(*int32)(unsafe.Add(a,_consts[50]))
p=Fn13502(m,o,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(o)+56)=p
aP= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aP+1
*_i32(a,uint32(l2)+8)=265
*_i32(a,uint32(l2))=p
goto b
f:h=g+82
N=114
O=Fn37989(m,h,N)
a=m.M
aw=int32(*_u8(a,uint32(O)))
if aw==N{goto y
}
P=0
z:if P==0{goto A
}
B:af=z|1
*_i64(a,uint32(c)+8)=af
A=af
C:T=119
U=Fn37989(m,h,T)
a=m.M
ay=int32(*_u8(a,uint32(U)))
if ay==T{goto D
}
V=0
E:if V!=0{goto g
}
W=43
X=Fn37989(m,h,W)
a=m.M
az=int32(*_u8(a,uint32(X)))
if az==W{goto F
}
Y=0
G:if Y!=0{goto g
}
Z=97
aa=Fn37989(m,h,Z)
a=m.M
aA=int32(*_u8(a,uint32(aa)))
if aA==Z{goto H
}
ab=0
I:if ab==0{n=w
B=A
goto d
}
g:ag=A|2
*_i64(a,uint32(c)+8)=ag
n=w
B=ag
goto d
h:if r==4{goto J
}
v=0
K:if q&3!=0{n=v
B=q
goto d
}
w=v
z=q
goto f
L:aQ= *_i64(a,uint32(c)+8)
q=aQ
goto h
k:Fn11502(m,2,4)
a=m.M
ai=m.ExcPending
if ai==0{i=1
j=C
k=C
l=0
goto c
}
a:return
i:t=l1- -64
g= *_i32(a,uint32(s)+20)
ap=int32(*_u8(a,uint32(l1)+72))
if ap==6{goto M
}
I=2
J=Fn11520(m,t,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if J!=0{K=J
goto j
}
i=9
j=t
k=I
l=4
goto c
l:ak= *(*int32)(unsafe.Add(a,_consts[48]))
s= *_i32(a,uint32(D))
al= *_i32(a,uint32(s)+16)
if ak==al{goto i
}
am= *(*int32)(unsafe.Add(a,_consts[49]))
an= *_i32(a,uint32(s)+16)
if am==an{goto i
}
Fn11510(m,1,8987137,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto m
n:G=E
goto o
p:H=0
goto q
j:if r==2{goto N
}
u=l1+80
as=int32(*_u8(a,uint32(l1)+88))
if as==4{goto O
}
L=3
at=Fn11526(m,u,c+8,L)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto L
}
i=9
j=u
k=L
l=0
goto c
M:aq= *_i32(a,uint32(t))
K=aq
goto j
N:w=0
z=ad
goto f
O:ae= *_i64(a,uint32(u))
*_i64(a,uint32(c)+8)=ae
q=ae
goto h
J:v=l1+96
goto K
y:P=O
goto z
A:Q=43
R=Fn37989(m,h,Q)
a=m.M
ax=int32(*_u8(a,uint32(R)))
if ax==Q{goto P
}
S=0
Q:if S==0{A=z
goto C
}
goto B
P:S=R
goto Q
D:V=U
goto E
F:Y=X
goto G
H:ab=aa
goto I
s: *_i32(a,uint32(l2)+8)=2
goto b
r:aB=int32(*_u16(a,uint32(g)+80))
d=Fn11126(m,ac,n,aB&1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if d==0{goto R
}
e=g+8
if l0!=0{goto S
}
*_i32(a,uint32(d)+28)=0
x= *_i32(a,uint32(e))
*_i32(a,uint32(d)+24)=x
if x!=0{goto T
}
*_i32(a,uint32(e)+4)=d
U: *_i32(a,uint32(e))=d
*_i32(a,uint32(d)+44)=e
aR= *_i64(a,uint32(e)+8)
*_i64(a,uint32(e)+8)=aR+1
V:aG=int32(*_u8(a,uint32(c)+8))
if aG&2!=0{goto t
}
o=d
goto e
R: *_i32(a,uint32(l2)+8)=2
goto b
S:aD=Fn11131(m,e,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto V
}
Fn11134(m,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
T: *_i32(a,uint32(x)+28)=d
goto U
u: *_i32(a,uint32(l2)+8)=2
goto b
v:aK=Fn11131(m,f,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{o=b
goto e
}
Fn11134(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
goto b
w: *_i32(a,uint32(y)+28)=b
goto x
}
func Fn9257(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,b,h,K,p,L,N,O,w,P,x,y,Q,R,i,c int32
var j,S,q,T,U,V,z,W,A,X,Y,r,k,B,d,C int32
var Z,l,aa,D,ab,n,ac,ad,s,t,ae,E,f,o,af,ag int32
var e,ah,F,ai,aj,g,ak,G,u,H,I,al,v,am int32
J=m.G0
b=J-288
m.G0=b
h= *_i32(a,uint32(l1))
K=int32(*_u8(a,uint32(l1)+8))
if K==6{i=l1
c=h
goto b
}
*_i32(a,uint32(b)+16)=h
p= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=p
L= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=L
if p&65280!=0{goto i
}
w=p
j:if w&255==6{goto k
}
x=b+16
y=Fn11532(m,x,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if y!=0{i=x
c=y
goto b
}
Fn11508(m,1,4,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
H=b+16
I=l2
l:Fn13803(m,H)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
v=I
m:if v==b{goto n
}
e:m.G0=b+288
return
b:j= *_i32(a,uint32(l2))
S=int32(*_u8(a,uint32(l2)+8))
if S==6{r=l2
k=j
goto c
}
*_i32(a,uint32(b))=j
q= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=q
T= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=T
if q&65280!=0{goto o
}
z=q
p:if z&255==6{goto q
}
A=Fn11532(m,b,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if A!=0{r=b
k=A
goto c
}
Fn11508(m,2,4,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
u=b
r:if i!=b+16{v=u
goto m
}
H=i
I=u
goto l
i:N= *_i32(a,uint32(h))
*_i32(a,uint32(h))=N+1
O=int32(*_u8(a,uint32(b)+24))
w=O
goto j
k:P= *_i32(a,uint32(b)+16)
i=b+16
c=P
goto b
a:return
c:B=k+20
d= *_i32(a,uint32(c)+16)
C= *_i32(a,uint32(k)+16)
if C==1{goto s
}
Fn9251(m,B,C,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if d==0{t=d+20
goto f
}
n=d
t:ac=int32(*_u8(a,uint32(n+(c+19))))
ad=int32(*_u8(a,uint32(ac+(b+32))))
if ad!=0{goto u
}
t=n+20
f:ae= *_i32(a,uint32(c)+16)
E=ae
f=t
v:o=f-20
if E==o{goto g
}
if f!=20{goto w
}
x:aj= *(*int32)(unsafe.Add(a,_consts[51]))
g=aj
d: *_i32(a,uint32(l0))=g
ak= *_i32(a,uint32(g)+4)
if ak&64!=0{goto y
}
G=262
z: *_i32(a,uint32(l0)+8)=G
u=r
goto r
o:U= *_i32(a,uint32(j))
*_i32(a,uint32(j))=U+1
V=int32(*_u8(a,uint32(b)+8))
z=V
goto p
q:W= *_i32(a,uint32(b))
r=b
k=W
goto c
w:e=Fn11462(m,f&-8+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(e)+16)=o
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
if o!=0{goto A
}
B:ai=0
*_u8(a,uint32(e+f))=uint8(ai)
g=e
goto d
g:af=int32(*_u8(a,uint32(c)+4))
if af&64!=0{goto C
}
ag= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ag+1
g=c
goto d
h:if d!=0{goto x
}
goto g
s:if d==0{goto h
}
Z=int32(*_u8(a,uint32(B)))
l=d
D:aa=int32(*_u8(a,uint32(l+(c+19))))
if Z!=aa{E=d
f=l+20
goto v
}
D=l-1
if D!=0{l=D
goto D
}
goto h
E:t=s+20
goto f
u:s=n-1
if s!=0{n=s
goto t
}
goto E
C:g=c
goto d
A:F=20
base.MemoryCopy(m,e+F,c+F,o)
goto B
y:G=6
goto z
n:Fn13803(m,v)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto e
goto e
}
func Fn9356(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,aF,c,r,aG,s,aH,aI,L,N,aJ,t,u,aK,aL,O int32
var P,aM,g,v,aN,Q,aO,aP,w,R,S,T,aQ,aR,x,U int32
var V,W,X,Y,aS,Z,aa,ab,h,aT,ac,ad,aU,ae,i,af int32
var d,j,e,b,y,ag,ah,z,ai,aj,ak,al,am,A,B,C int32
var D,an,aV,ao,aW,ap,E,aq,F,ar,as,at,G,au,av,k int32
var l,n,o,aX int32
var aw,aY,aZ,H,p,I,J,ax,ay,K,q,az,aA,aB,aC,aD int64
var aE int64
f=0
aw=0
aF=m.G0
c=aF-16
m.G0=c
*_i64(a,uint32(c))=aw
r= *_i32(a,uint32(l0)+28)
if uint32(r-6)<=4294967292{goto k
}
s=l0+48
aH=int32(*_u8(a,uint32(l0)+56))
if aH==6{goto l
}
L=1
N=Fn11520(m,s,L)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if N==0{au=s
av=L
goto e
}
t=N
m:u=l0- -64
aK=int32(*_u8(a,uint32(l0)+72))
if aK==6{goto n
}
O=2
P=Fn11520(m,u,O)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if P==0{au=u
av=O
goto e
}
g=P
o:v=l0+80
aN=int32(*_u8(a,uint32(l0)+88))
if aN==4{goto p
}
Q=3
aO=Fn11526(m,v,c+8,Q)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto f
}
k=v
l=Q
n=f
o=9
d:Fn11503(m,o,l,0,n,k)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
b:m.G0=c+16
return
k:Fn11502(m,3,5)
a=m.M
aG=m.ExcPending
if aG==0{k=f
l=f
n=f
o=1
goto d
}
a:return
e:k=au
l=av
n=4
o=9
goto d
l:aI= *_i32(a,uint32(s))
t=aI
goto m
n:aL= *_i32(a,uint32(u))
g=aL
goto o
f:if r==3{goto q
}
w=l0+96
R=int32(*_u8(a,uint32(l0)+104))
if R!=4{goto r
}
aZ= *_i64(a,uint32(w))
*_i64(a,uint32(c))=aZ
x=0
g:if r!=5{h=0
goto c
}
U=int32(*_u8(a,uint32(l0)+120))
if U==3{h=1
goto c
}
V=2
if U==V{goto s
}
W=5
X=l0+112
Y=Fn11523(m,X,W)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if Y!=2{goto t
}
Z=X
aa=W
ab=V
u:k=Z
l=aa
n=ab
o=9
goto d
p:aY= *_i64(a,uint32(v))
*_i64(a,uint32(c)+8)=aY
goto f
h:ad= *_i32(a,uint32(t)+16)
I=base.I64_extend_i32_u(ad)
J= *_i64(a,uint32(c)+8)
if J<0{goto v
}
q=J
w:if uint64(I)<uint64(q){goto x
}
if p!=0{goto y
}
aB=I-q
aC=int64(*_u32(a,uint32(g)+16))
if aC<aB{goto z
}
aD=aC
A:aE=aD
B:ae=20
i=g+ae
af=base.I32_wrap_i64(q)
d=ad-af
j=af+t+ae
e= *_i32(a,uint32(g)+16)
b=base.I32_wrap_i64(aE)
if ac==0{goto C
}
if j==i{goto D
}
if uint32(d)<uint32(e){goto E
}
A=e
F:if uint32(b)<uint32(A){goto G
}
B=A
H:if B==0{goto i
}
C=j
D=i
an=B
I:aV=int32(*_u8(a,uint32(C)))
ao=int32(*_u8(a,uint32(aV)+uint32(_consts[52])))
aW=int32(*_u8(a,uint32(D)))
ap=int32(*_u8(a,uint32(aW)+uint32(_consts[52])))
if ao==ap{goto J
}
G=ao-ap
j: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(G)
goto b
q:ac=0
p=aw
goto h
c:H= *_i64(a,uint32(c))
if x|base.B2i32(0<H)!=0{ac=h
p=H
goto h
}
if H==0{goto K
}
Fn11511(m,4,9434711,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
t:h=base.B2i32(Y!=0)
goto c
s:h=0
goto c
L:T=4
aQ=Fn11526(m,w,c,T)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{Z=w
aa=T
ab=S
goto u
}
x=0
goto g
r:S=1
if R!=S{goto L
}
*_i64(a,uint32(c))=0
x=1
goto g
K: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
v:ax=J+I
ay=0
if ay<ax{goto M
}
K=ay
N: *_i64(a,uint32(c)+8)=K
q=K
goto w
M:K=ax
goto N
x:Fn11511(m,3,9526658,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
y:az=4026531840
if az<=p{goto O
}
aA=p
P:aE=aA
goto B
O:aA=az
goto P
z:aD=aB
goto A
C:if j==i{goto Q
}
if uint32(d)<uint32(e){goto R
}
y=e
S:if uint32(b)<uint32(y){goto T
}
ag=y
U:ah=Fn37983(m,j,i,ag)
a=m.M
if ah!=0{goto V
}
if uint32(b)<uint32(e){goto W
}
z=e
X:if uint32(d)<uint32(z){goto Y
}
ai=1
Z:if uint32(b)<uint32(d){goto aa
}
aj=d
ab:if aj!=z{goto ac
}
ak=0
ad:al=ak
ae:am=al
af: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(am)
goto b
Q:am=0
goto af
R:y=d
goto S
T:ag=b
goto U
V:al=ah
goto ae
W:z=b
goto X
Y:ai= -1
goto Z
aa:aj=b
goto ab
ac:ak=ai
goto ad
D:G=0
goto j
i:if uint32(b)<uint32(e){goto ag
}
F=e
ah:if uint32(d)<uint32(F){goto ai
}
ar=1
aj:if uint32(b)<uint32(d){goto ak
}
as=d
al:if as!=F{goto am
}
at=0
an:G=at
goto j
E:A=d
goto F
G:B=b
goto H
J:E=1
aq=an-E
if aq!=0{C=C+E
D=D+E
an=aq
goto I
}
goto i
ag:F=b
goto ah
ai:ar= -1
goto aj
ak:as=b
goto al
am:at=ar
goto an
}
func Fn9472(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,q,r,s,t,j,u,v,w,x,k,ad,ae,b int32
var c,y,af,z,ag,A,ah,B,ai,C,aj,D,ak,E,al,F int32
var am,G,an,ao,ap,aq,ar,as,at,au,H,e,f,I,l,J int32
var av,g,K,h,L,d,N,aw,O,P,ax,Q,R,ay,S,T int32
var U,az,i,V,aA,W,aB,X,aC,Y,aD,Z,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aa,ab,ac int32
n=int32(*_u8(a,uint32(l0)+7))
o=int32(*_u8(a,uint32(l0)+6))
p=8
q=int32(*_u8(a,uint32(l0)+5))
r=16
s=int32(*_u8(a,uint32(l0)+4))
t=24
j=n|(o<<(uint(p)%32)|q<<(uint(r)%32)|s<<(uint(t)%32))
u=int32(*_u8(a,uint32(l0)+3))
v=int32(*_u8(a,uint32(l0)+2))
w=int32(*_u8(a,uint32(l0)+1))
x=int32(*_u8(a,uint32(l0)))
k=u|(v<<(uint(p)%32)|w<<(uint(r)%32)|x<<(uint(t)%32))
if j|k==0{goto a
}
ad= *_i32(a,uint32(l1)+268)
if k!=ad{goto a
}
ae= *_i32(a,uint32(l1)+272)
if j==ae{goto b
}
a: *_i32(a,uint32(l1)+272)=j
*_i32(a,uint32(l1)+268)=k
b=1
c=508
y=n<<(uint(b)%32)&c
af= *_i32(a,uint32(y)+uint32(_consts[53]))
z=o<<(uint(b)%32)&c
ag= *_i32(a,uint32(z)+uint32(_consts[54]))
A=q<<(uint(b)%32)&c
ah= *_i32(a,uint32(A)+uint32(_consts[55]))
B=v<<(uint(b)%32)&c
ai= *_i32(a,uint32(B)+uint32(_consts[56]))
C=w<<(uint(b)%32)&c
aj= *_i32(a,uint32(C)+uint32(_consts[57]))
D=x<<(uint(b)%32)&c
ak= *_i32(a,uint32(D)+uint32(_consts[58]))
E=u<<(uint(b)%32)&c
al= *_i32(a,uint32(E)+uint32(_consts[59]))
F=s<<(uint(b)%32)&c
am= *_i32(a,uint32(F)+uint32(_consts[60]))
G=af|(ag|(ah|(ai|(aj|ak)|al|am)))
an= *_i32(a,uint32(y)+uint32(_consts[61]))
ao= *_i32(a,uint32(z)+uint32(_consts[62]))
ap= *_i32(a,uint32(A)+uint32(_consts[63]))
aq= *_i32(a,uint32(F)+uint32(_consts[64]))
ar= *_i32(a,uint32(E)+uint32(_consts[65]))
as= *_i32(a,uint32(B)+uint32(_consts[66]))
at= *_i32(a,uint32(C)+uint32(_consts[67]))
au= *_i32(a,uint32(D)+uint32(_consts[68]))
H=an|(ao|(ap|(aq|(ar|(as|(at|au))))))
e=l1+264
f=l1+76
I=0
l= -16
c:J= -64
av=int32(*_u8(a,uint32(l)+uint32(_consts[69])))
g=I+av
K=28-g
h=int32(int64(int32(uint32(H)>>(uint(K)%32)))|int64(H<<(uint(g)%32)))
L=12
d=508
N=int32(uint32(h)>>(uint(L)%32))&d
aw= *_i32(a,uint32(N)+uint32(_consts[70]))
O=19
P=int32(uint32(h)>>(uint(O)%32))&d
ax= *_i32(a,uint32(P)+uint32(_consts[71]))
Q=5
R=int32(uint32(h)>>(uint(Q)%32))&d
ay= *_i32(a,uint32(R)+uint32(_consts[72]))
S=127
T=2
U=h&S<<(uint(T)%32)
az= *_i32(a,uint32(U)+uint32(_consts[73]))
i=int32(int64(G<<(uint(g)%32))|int64(int32(uint32(G)>>(uint(K)%32))))
V=int32(uint32(i)>>(uint(O)%32))&d
aA= *_i32(a,uint32(V)+uint32(_consts[74]))
W=int32(uint32(i)>>(uint(L)%32))&d
aB= *_i32(a,uint32(W)+uint32(_consts[75]))
X=int32(uint32(i)>>(uint(Q)%32))&d
aC= *_i32(a,uint32(X)+uint32(_consts[76]))
Y=i&S<<(uint(T)%32)
aD= *_i32(a,uint32(Y)+uint32(_consts[77]))
Z=aw|ax|ay|az|aA|aB|aC|aD
*_i32(a,uint32(f+J))=Z
*_i32(a,uint32(e+J))=Z
aE= *_i32(a,uint32(Y)+uint32(_consts[78]))
aF= *_i32(a,uint32(X)+uint32(_consts[79]))
aG= *_i32(a,uint32(W)+uint32(_consts[80]))
aH= *_i32(a,uint32(V)+uint32(_consts[81]))
aI= *_i32(a,uint32(U)+uint32(_consts[82]))
aJ= *_i32(a,uint32(R)+uint32(_consts[83]))
aK= *_i32(a,uint32(N)+uint32(_consts[84]))
aL= *_i32(a,uint32(P)+uint32(_consts[85]))
aa=aE|(aF|(aG|(aH|(aI|(aJ|(aK|aL))))))
*_i32(a,uint32(f))=aa
*_i32(a,uint32(e))=aa
ab=4
ac=l+1
if ac!=0{e=e-ab
f=f+ab
I=g
l=ac
goto c
}
b:return
}
func Fn10049(m*base.Module){a:=m.M
var Z,b,aa,ab,ac,ad,ae,B,af,ag,C,ah,D,ai,E,aj int32
var F,ak,c,al,am,an,ao,ap,G,H,aq,n,o,I,ar,as int32
var h,i,J,p,at,q,K,r,s,au,L,av,N,d,e,aw int32
var O,ax,t,f,ay,az,aA,j,k,P,u,aB,v,Q,w,x int32
var aC,R,aD,S,g,T,U,aE,l,aF,aG,aH,aI,V,aJ,W int32
var aK,aL,aM,y,X,aN,z,A,aO,aP,aQ,Y,aR,aS,aT,aU int32
var aV,aW,aX int32
Z=m.G0
b=Z-32
m.G0=b
*_i32(a,uint32(b)+28)=0
aa=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if aa!=0{goto b
}
ab=int32(*(*uint8)(unsafe.Add(a,_consts[87])))
if ab&1!=0{goto b
}
ac=Fn10046(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto b
}
ae= *(*int32)(unsafe.Add(a,_consts[88]))
if ae==2{B=1
goto o
}
B=0
o:if B!=0{goto f
}
af= *(*int32)(unsafe.Add(a,_consts[88]))
if af==3{goto c
}
ag= *(*int32)(unsafe.Add(a,_consts[89]))
C=Fn13251(m,ag,9185946,20)
a=m.M
if C!=0{F=C
goto h
}
ah= *(*int32)(unsafe.Add(a,_consts[90]))
D=Fn13251(m,ah,9185946,20)
a=m.M
if D!=0{F=D
goto h
}
ai= *(*int32)(unsafe.Add(a,_consts[91]))
E=Fn13251(m,ai,9185946,20)
a=m.M
if E==0{goto i
}
aj=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if aj&1==0{c=E
goto j
}
i:h=9185946
i=0
Fn37763(m)
a=m.M
J=Fn37989(m,h,61)
a=m.M
if h==J{goto p
}
p=J-h
at=int32(*_u8(a,uint32(p)+uint32(_consts[93])))
if at!=0{d=i
goto d
}
q= *(*int32)(unsafe.Add(a,_consts[94]))
if q==0{d=i
goto d
}
K= *_i32(a,uint32(q))
if K==0{d=i
goto d
}
r=K
s=q+4
q:au=Fn38000(m,h,r,p)
a=m.M
if au==0{goto r
}
s:N= *_i32(a,uint32(s))
if N!=0{r=N
s=s+4
goto q
}
d=i
d:e=d
t:if e!=0{goto u
}
j=9283098
k=0
Fn37763(m)
a=m.M
P=Fn37989(m,j,61)
a=m.M
if j==P{goto v
}
u=P-j
aB=int32(*_u8(a,uint32(u)+uint32(_consts[95])))
if aB!=0{g=k
goto e
}
v= *(*int32)(unsafe.Add(a,_consts[94]))
if v==0{g=k
goto e
}
Q= *_i32(a,uint32(v))
if Q==0{g=k
goto e
}
w=Q
x=v+4
w:aC=Fn38000(m,j,w,u)
a=m.M
if aC==0{goto x
}
y:S= *_i32(a,uint32(x))
if S!=0{w=S
x=x+4
goto w
}
g=k
e:T=g
z:if T==0{goto c
}
U=0
Fn9927(m,2,10,U,8955388,U)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l= *(*int32)(unsafe.Add(a,_consts[96]))
if l==0{goto c
}
aF=int32(*_u8(a,uint32(l)))
if aF==0{goto c
}
aG=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if aG&1!=0{goto c
}
aH=Fn37997(m,l)
a=m.M
Fn9873(m,l,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g:V= *(*int32)(unsafe.Add(a,_consts[97]))
if V!=0{goto A
}
B:W=0
C:if W==0{goto f
}
Fn9927(m,2,7,9172766,8509445,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c:aL=Fn9906(m,4,b+28)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto D
}
y= *_i32(a,uint32(b)+28)
if y==0{goto f
}
X= *(*int32)(unsafe.Add(a,_consts[96]))
if X!=0{goto E
}
F:aN=Fn37997(m,y)
a=m.M
z=aN+1
A=Fn38022(m,z)
a=m.M
if A==0{goto k
}
if z==0{goto k
}
base.MemoryCopy(m,A,y,z)
k: *(*int32)(unsafe.Add(a,_consts[96]))=A
f:Fn10045(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
l:Y= *_i32(a,uint32(b)+28)
if Y!=0{goto G
}
H:aR= *(*int32)(unsafe.Add(a,_consts[90]))
aS=Fn13251(m,aR,9237856,19)
a=m.M
if aS==0{goto I
}
aW=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if aW!=0{goto b
}
J:Fn9873(m,9844351,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
b:m.G0=b+32
return
a:return
D:aP=int32(*(*uint8)(unsafe.Add(a,_consts[98])))
if aP&2!=0{goto l
}
aQ=0
*(*uint8)(unsafe.Add(a,_consts[99]))=uint8(aQ)
goto l
j:al= *_i32(a,uint32(c))
*_i32(a,uint32(b)+16)=al+20
Fn9927(m,2,10,0,9567895,b+16)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=int32(*_u8(a,uint32(c)+8))
if an!=6{goto K
}
L:ap= *_i32(a,uint32(c))
G=ap+20
H= *(*int32)(unsafe.Add(a,_consts[96]))
if H!=0{goto M
}
N:aq=Fn37997(m,G)
a=m.M
n=aq+1
o=Fn38022(m,n)
a=m.M
if o==0{goto m
}
if n==0{goto m
}
base.MemoryCopy(m,o,G,n)
m: *(*int32)(unsafe.Add(a,_consts[96]))=o
I= *_i32(a,uint32(c))
ar= *_i32(a,uint32(I)+16)
Fn9873(m,I+20,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto g
h:ak=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if ak!=0{goto i
}
c=F
goto j
K:Fn13646(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto L
M:Fn38023(m,H)
a=m.M
goto N
p:e=0
goto t
O:d=L+1
goto d
r:L=r+p
av=int32(*_u8(a,uint32(L)))
if av==61{goto O
}
goto s
u: *_i32(a,uint32(b))=e
Fn9927(m,2,10,0,9567836,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[96]))
if O!=0{goto P
}
Q:ax=Fn37997(m,e)
a=m.M
t=ax+1
f=Fn38022(m,t)
a=m.M
if f==0{goto n
}
if t==0{goto n
}
base.MemoryCopy(m,f,e,t)
n: *(*int32)(unsafe.Add(a,_consts[96]))=f
ay=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if ay!=0{goto g
}
az=Fn37997(m,f)
a=m.M
Fn9873(m,f,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto g
P:Fn38023(m,O)
a=m.M
goto Q
v:T=0
goto z
R:g=R+1
goto e
x:R=w+u
aD=int32(*_u8(a,uint32(R)))
if aD==61{goto R
}
goto y
A:aJ=int32(*_u8(a,uint32(V)))
if aJ!=0{W=1
goto C
}
goto B
E:Fn38023(m,X)
a=m.M
goto F
G:Fn38023(m,Y)
a=m.M
goto H
I:aT= *(*int32)(unsafe.Add(a,_consts[91]))
aU=Fn13251(m,aT,9237856,19)
a=m.M
if aU==0{goto b
}
aV=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if aV&1==0{goto J
}
goto b
goto b
}
func Fn10516(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,A,B,C,n,o,p,q,r,e,s,g,h,f,D,E int64
var F,b,t,G,H,I,u,i,J,v,K,L,N,O,P,Q int32
var R,S,w,j,T,U,V,W,k,X,Y,Z,aa,ab,ac,ad int32
var d,x,c,ae,y,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,z,as int32
_,_,_=ah,al,ao
l=0
F=m.G0
b=F-144
m.G0=b
*_i64(a,uint32(b)+72)= -1
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+56)=l
t= *_i32(a,uint32(l0)+28)
if l2!=0{goto e
}
*_i32(a,uint32(b)+24)=b- -64
*_i32(a,uint32(b)+20)=b+56
*_i32(a,uint32(b)+16)=b+72
Q=Fn11538(m,t,8792706,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
S= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(S-32))
if w!=0{goto f
}
g:Fn13880(m,8521288,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+144
return
c:B= *_i64(a,uint32(b)+56)
if B<=0{goto h
}
i:n= *_i64(a,uint32(b)+72)
if 0<=n{goto j
}
aa= *_i32(a,uint32(b)+52)
ab= *_i32(a,uint32(b)+64)
ac=Fn37422(m,k,aa+20,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=ac
k:if d==0{goto l
}
o=4026531840
p= *_i64(a,uint32(b)+56)
if o<=p{goto m
}
q=p
n:x=base.I32_wrap_i64(q)
c=Fn11465(m,1,x,24)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(c)+16)=x
r=0
*_i64(a,uint32(c)+8)=r
*_i64(a,uint32(c))=94489280513
y=c+20
e=r
o:s=int64(*_u32(a,uint32(c)+16))
if uint64(e)<uint64(s){goto p
}
f=e
q:if 0<=f{goto r
}
s:ah=Fn10514(m,d,b+48)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b))=aj
Fn10898(m,0,2,8620730,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn37412(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn11415(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
e: *_i32(a,uint32(b)+40)=b- -64
*_i32(a,uint32(b)+36)=b+56
*_i32(a,uint32(b)+32)=b+52
G=Fn11538(m,t,8792721,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto b
}
I= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(I-32))
if u!=0{goto t
}
u:Fn13880(m,8521288,0)
a=m.M
J=m.ExcPending
if J==0{goto b
}
a:return
v:v= *_i32(a,uint32(b)+52)
K= *_i32(a,uint32(v)+16)
if K==0{goto w
}
N= *_i32(a,uint32(b)+64)
O=Fn37509(m,i,v+20,N,b+80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{k=i
goto c
}
*_i32(a,uint32(l1)+8)=2
goto b
t:i= *_i32(a,uint32(u))
if i!=0{goto v
}
goto u
w:Fn11516(m,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
x:A= *_i64(a,uint32(b)+72)
U= *_i32(a,uint32(b)+64)
V=Fn37510(m,j,A,U,b+80)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{k=j
goto c
}
*_i32(a,uint32(l1)+8)=2
goto b
f:j= *_i32(a,uint32(w))
if j!=0{goto x
}
goto g
h:C= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+56)=C
goto i
j:X= *_i32(a,uint32(b)+64)
Y=Fn37423(m,k,n,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=Y
goto k
l: *_i32(a,uint32(l1)+8)=2
goto b
m:q=o
goto n
p:g=Fn37425(m,d,y+base.I32_wrap_i64(e),s-e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if g<0{goto y
}
h=g+e
z:if 0<g{e=h
goto o
}
f=h
goto q
y:h= -1
goto z
d:ao=Fn37412(m,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if f==0{goto A
}
z=base.I32_wrap_i64(f)
as=0
*_u8(a,uint32(y+z))=uint8(as)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
*_i32(a,uint32(c)+16)=z
goto b
r:D= *_i64(a,uint32(b)+104)
if f!=D{goto d
}
E=Fn37425(m,d,b+48,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if 0<=E{goto d
}
goto s
A:Fn11415(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
ar= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(l1))=ar
goto b
}
func Fn11426(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,c,g,b,P,Q,u,v,R,S,h,w,T,i int32
var U,V,W,x,j,k,l,y,z,A,B,X,Y,Z,aa,ab int32
var ac,ad,C,ae,af,ag,D,ah,f,ai,aj,ak,n,E,F,e int32
var o,al,am,p,G,an,ao,d,q,ap,r,aq,s,H,I,J int32
var K,t,ar,as,at int32
_,_=R,ab
L=m.G0
N=m.G4
if L-N<65536{goto f
}
O=m.G0
c=O-48
m.G0=c
g= *(*int32)(unsafe.Add(a,_consts[100]))
b=(l1+g-1)&(0-g)
if uint32(b)<uint32(l1){goto g
}
u= *_i32(a,uint32(l0)+148)
v= *_i32(a,uint32(l0)+140)
if base.B2i32(uint32(v)<=uint32(u))&base.B2i32(uint32(b)<=uint32(u-v))!=0{goto b
}
R=Fn11416(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h= *_i32(a,uint32(l0)+148)
w=int32(*_u8(a,uint32(l0)+172))
T= *_i32(a,uint32(l0)+152)
i= *_i32(a,uint32(l0)+140)
if base.B2i32(w&1==0)&base.B2i32(uint32(T-i)<uint32(b))!=0{goto h
}
if base.B2i32(uint32(b)<=uint32(h-i))&base.B2i32(uint32(i)<=uint32(h))!=0{goto b
}
U= *(*int32)(unsafe.Add(a,_consts[28]))
if U==0{goto i
}
x=w
j:if x&255!=0{t=0
goto c
}
b:j= *_i32(a,uint32(l0)+4)
if j==0{goto k
}
ad= *_i32(a,uint32(j))
C=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,j,b,2097152)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if C!=0{f=C
goto d
}
l:af=Fn11416(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto e
}
D=Fn11456(m,l0,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if D==0{goto e
}
f=D
d:ai=int32(*_u8(a,uint32(l0)+172))
aj=0
*_u8(a,uint32(l0)+172)=uint8(aj)
ak= *_i32(a,uint32(l0)+8)
n=ak+16
*_i32(a,uint32(l0)+8)=n
E= *_i32(a,uint32(l0)+12)
if uint32(n)<uint32(E){goto m
}
F=n
n: *_i32(a,uint32(l0)+12)=F
e= *_i32(a,uint32(l0)+24)
if e!=0{goto o
}
an=Fn11424(m,l0,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=an
p: *_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=f
*_i32(a,uint32(d)+12)=0
q= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(d)+8)=q
if q!=0{goto q
}
r: *_u8(a,uint32(l0)+172)=uint8(ai)
*_i32(a,uint32(l0)+176)=d
ap= *_i32(a,uint32(l0)+140)
r=ap+b
*_i32(a,uint32(l0)+140)=r
aq= *_i32(a,uint32(l0)+8)
s=aq+b
*_i32(a,uint32(l0)+8)=s
H= *_i32(a,uint32(l0)+144)
if uint32(r)<uint32(H){goto s
}
I=r
t: *_i32(a,uint32(l0)+144)=I
J= *_i32(a,uint32(l0)+12)
if uint32(s)<uint32(J){goto u
}
K=s
v: *_i32(a,uint32(l0)+12)=K
t=f
c:m.G0=c+48
return t
f:base.Wasm_trap_unreachable()
for{}
w:Fn11412(m,9034478)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:Fn11422(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn11421(m,l0,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:P=int32(*_u8(a,uint32(l0)+172))
*_i32(a,uint32(c)+4)=g
*_i32(a,uint32(c))=l1
Fn11410(m,P,9513886,c)
a=m.M
Q=m.ExcPending
if Q==0{t=0
goto c
}
a:return 0
i: *_i32(a,uint32(c)+36)=b
*_i32(a,uint32(c)+32)=h
Fn11419(m,c+32)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*_u8(a,uint32(l0)+172))
x=W
goto j
k:k=Fn38027(m,2097152,b)
a=m.M
if k==0{goto x
}
if b!=0{goto y
}
z:f=k
goto d
x:l= *(*int32)(unsafe.Add(a,_consts[39]))
y= *(*int32)(unsafe.Add(a,_consts[40]))
if y==0{goto A
}
A=y
B:if uint32(l)<=76{goto C
}
B=0
D:X=int32(*_u16(a,uint32(B<<1)+uint32(_consts[41])))
Y= *_i32(a,uint32(A)+20)
Z=Fn37851(m,X+26781896,Y)
a=m.M
*_i32(a,uint32(c)+20)=Z
*_i32(a,uint32(c)+16)=l
aa= *(*int32)(unsafe.Add(a,_consts[101]))
ab=Fn37939(m,aa,9739317,c+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto l
A:z=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=z
A=z
goto B
C:B=l
goto D
y:base.MemoryFill(m,k,int32(0),b)
goto z
m:F=E
goto n
o:o= *_i32(a,uint32(e))
if o!=0{goto E
}
F: *_i32(a,uint32(l0)+24)=o
d=e
goto p
E:al= *_i32(a,uint32(l0)+16)
am= *_i32(a,uint32(e)+12)
p=al^(am^(e+12))
G=8
if o!=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(p,G){goto w
}
goto F
q: *_i32(a,uint32(q)+12)=d
goto r
s:I=H
goto t
u:K=J
goto v
}
func Fn11656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,e,h,f,i,j,g,d,l,c,n,o,p,q,b,r int32
k=l0
e= *(*int32)(unsafe.Add(a,_consts[102]))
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
*(*int32)(unsafe.Add(a,_consts[102]))=d
*_i32(a,uint32(d)+4)=d+g
*_i32(a,uint32(d))=d+40
c=d+16
f: *_i32(a,uint32(c)+16)=l3
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+8)=l1
n=0
*_u16(a,uint32(c)+2)=uint16(n)
*_u16(a,uint32(c))=uint16(k)
if l1!=0{goto g
}
if l2!=0{goto h
}
if l3==0{b=28088592
goto a
}
q=int32(*_u16(a,uint32(l3)))
switch q+ -64{case 0:goto i
case 1:goto j
default:}
b=l3+4
a:r= *_i32(a,uint32(b))
*_i32(a,uint32(c)+4)=r
return c
b: *_i32(a,uint32(e))=f+24
c=f
goto f
c:g=i
goto d
e:return 0
g:o=int32(*_u16(a,uint32(l1)))
switch o+ -64{case 0:goto k
case 1:goto l
default:}
b=l1+4
goto a
l:b=l1+20
goto a
k:b=l1+20
goto a
h:p=int32(*_u16(a,uint32(l2)))
switch p+ -64{case 0:goto m
case 1:goto n
default:}
b=l2+4
goto a
n:b=l2+20
goto a
m:b=l2+20
goto a
j:b=l3+20
goto a
i:b=l3+20
goto a
}
func Fn12548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,f,d,K,h,j,p,q,r,g,e,L,s,N int32
var O,P,Q,b,t,R,S,T,U,V,W,X,Y,Z,u,aa int32
var ab,v,ac,ad,ae,af,ag,ah,ai,aj,ak,w,k,al,am,x int32
var l,y,z,an,A,B,ao,ap,C,aq,D,ar,as,at,au,av int32
var aw int32
var ax,i,E,ay,n int64
var c,F,o,G float64
_,_,_,_=R,ad,ai,au
H=m.G0
I=m.G4
if H-I<65536{goto i
}
J=m.G0
f=J-16
m.G0=f
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+8)
K= *_i32(a,uint32(l1)+4)
h=l0+K
j=int32(*_u8(a,uint32(h)+8))
if j!=7{goto j
}
g=h
k:e= *_i32(a,uint32(g))
L= *_i32(a,uint32(e))
if uint32(L)<2{goto l
}
s=Fn13279(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(g))=s
O=int32(*_u8(a,uint32(e)+4))
if O&64!=0{b=s
goto e
}
P= *_i32(a,uint32(e))
*_i32(a,uint32(e))=P-1
Q= *_i32(a,uint32(g))
b=Q
e:t=int32(*_u8(a,uint32(d)+8))
if t!=6{goto m
}
v=d
n:ac= *_i32(a,uint32(v))
ad=Fn13309(m,b,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:aw= *_i32(a,uint32(l0))
m.G0=f+16
return aw+28
i:base.Wasm_trap_unreachable()
for{}
c:au=Fn13312(m,b,n)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
f:if k==0{goto o
}
x=w
l=k
p:y=l&255
if y!=8{goto q
}
C= *_i32(a,uint32(x))
aq= *_i32(a,uint32(d)+12)
if aq==1{goto r
}
D=0
s:ar= *_i32(a,uint32(C)+20)
as= *_i32(a,uint32(ar)+52)
m.T0[as].(func(*base.Module,int32,int32))(m,C,d+D)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
j:if j!=10{w=h
k=j
goto f
}
p= *_i32(a,uint32(h))
q=p+8
r=int32(*_u8(a,uint32(p)+16))
if r!=7{w=q
k=r
goto f
}
g=q
goto k
l:b=e
goto e
a:return 0
t:Fn12545(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
u:af= *_i32(a,uint32(d))
E= *_i64(a,uint32(af)+8)
*_i64(a,uint32(f)+8)=E
*_i64(a,uint32(f))=E
Fn13870(m,2,9531794,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(d))
ay= *_i64(a,uint32(ah)+8)
ai=Fn13312(m,b,ay)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
m:switch t-1{case 0:case 1:n=0
goto c
case 2:goto v
case 3:goto w
case 4:goto x
default:goto t
case 8:goto u
}
v=28094516
goto n
x:T=int32(*_u8(a,uint32(b)+4))
if T&64==0{goto y
}
z:c= *_f64(a,uint32(d))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto A
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto B
}
i=base.I64_trunc_sat_f64_s(c)
g:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{goto d
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto d
}
if base.F64_eq(c,base.F64_convert_i64_s(i))!=0{goto d
}
Fn13652(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:Y=int32(*_u8(a,uint32(b)+4))
if Y&64!=0{goto h
}
Z= *_i32(a,uint32(b))
u=Z-1
*_i32(a,uint32(b))=u
if u!=0{goto h
}
Fn13315(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
v:n=1
goto c
w:ax= *_i64(a,uint32(d))
R=Fn13312(m,b,ax)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
y:U= *_i32(a,uint32(b))
*_i32(a,uint32(b))=U+1
goto z
A:Fn13653(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=0
goto g
B:Fn13653(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
F=float64(1.8446744073709552e+19)
o=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),F)),c)
if base.F64_lt(o,float64(0))!=0{goto C
}
G=o
D:i=base.I64_trunc_sat_f64_u(G)
goto g
C:G=base.F64_add(o,F)
goto D
h:ab= *(*int32)(unsafe.Add(a,_consts[2]))
if ab==0{n=i
goto c
}
goto b
o:Fn12084(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*(*uint8)(unsafe.Add(a,_consts[103])))
x=28089048
l=am
goto p
q:if y==6{goto E
}
A=l&255
if 3<=uint32(A){goto F
}
if A!=2{goto b
}
Fn13870(m,8192,9041323,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
E:z=0
Fn13876(m,z,8541829,z)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
F:B=0
Fn13876(m,B,8955043,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
r:D=16
goto s
}
func Fn12655(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,aj,ak,d,al,am,an,f,ao,g,ap,aq,j,ar,c,G int32
var as,at,k,l,r,au,H,s,t,u,I,J,K,v,L,w int32
var av,x,y,aw,N,z,O,n,o,P,ax,ay,Q,A,R,B int32
var h,az,aA,S,T,aB,e,U,V,W,aC,C,X,aD,p,aE int32
var Y,aF,aG,aH,aI,aJ,aK,b,aL,aM,Z,aa,ab,aN,D,ac int32
var aO,q,aP,ad,aQ,aR,i,ae,aS,aT,E,F,aU,af,aV,aW int32
var ag,aX int32
var aY,aZ,ah,a0,a1,a2,a3 int64
ai=m.G0
aj=m.G4
if ai-aj<65536{goto m
}
ak=m.G0
m.G0=ak-32
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l0)+16)
al= *_i32(a,uint32(d)+16)
am= *_i32(a,uint32(l0)+40)
an= *_i32(a,uint32(l1)+16)
f=am+an
ao= *_i32(a,uint32(f))
if al!=ao{goto a
}
g= *_i32(a,uint32(f)+4)
if 16<=g{S=g
goto f
}
if 0<g{goto n
}
j= *_i32(a,uint32(d)+24)
if j==0{goto a
}
ar= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(ar))
if g!= -1{goto o
}
x=j
p:y= *_i32(a,uint32(x)+16)
aw= *_i32(a,uint32(x)+12)
ah= *_i64(a,uint32(c)+8)
N= *_i32(a,uint32(y+(aw|base.I32_wrap_i64(ah))<<2))
if N== -1{goto q
}
z=N+y
O= *_i32(a,uint32(z)+24)
if O==c{B=z
goto g
}
n=z
o=O
r:a0= *_i64(a,uint32(n)+16)
if a0!=ah{goto d
}
if o==0{goto d
}
P= *_i32(a,uint32(o)+16)
ax= *_i32(a,uint32(c)+16)
if P!=ax{goto d
}
ay=Fn37983(m,o+20,c+20,P)
a=m.M
if ay==0{B=n
goto g
}
d:Q= *_i32(a,uint32(n)+12)
if Q== -1{goto s
}
A=Q+y
R= *_i32(a,uint32(A)+24)
if R!=c{n=A
o=R
goto r
}
B=A
g:h=B
h:if h==0{goto a
}
az= *_i32(a,uint32(d)+24)
aA= *_i32(a,uint32(az)+16)
*_i32(a,uint32(f)+4)=aA-h-2
e=h
e:U= *_i32(a,uint32(e)+8)
if U&65280==0{p=e
goto i
}
if U&255==10{goto t
}
C=e
u:X= *_i32(a,uint32(C))
aD= *_i32(a,uint32(X))
*_i32(a,uint32(X))=aD+1
p=C
i:a1= *_i64(a,uint32(p))
aE= *_i32(a,uint32(l1)+12)
Y=l0+aE
aF= *_i32(a,uint32(p)+8)
*_i32(a,uint32(Y)+8)=aF
*_i64(a,uint32(Y))=a1
ag=l1
v:aX=m.G0
m.G0=aX+32
return ag+28
m:base.Wasm_trap_unreachable()
for{}
a:aG= *_i32(a,uint32(l1)+8)
aH= *_i32(a,uint32(aG))
aI= *_i32(a,uint32(l1)+12)
aJ= *_i32(a,uint32(d)+20)
aK= *_i32(a,uint32(aJ)+20)
b=m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,aH,3,f,l0+aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto j
}
aM= *_i32(a,uint32(l1)+12)
if b!=l0+aM{goto w
}
aR=int32(*_u8(a,uint32(b)+8))
if aR!=10{goto b
}
i= *_i32(a,uint32(b))
ae= *_i32(a,uint32(i))
if ae==1{goto x
}
*_i32(a,uint32(i))=ae-1
E= *_i32(a,uint32(b))
F= *_i32(a,uint32(E)+8)
aU= *_i32(a,uint32(E)+12)
af= *_i32(a,uint32(E)+16)
*_i32(a,uint32(b)+8)=af
*_i32(a,uint32(b)+4)=aU
*_i32(a,uint32(b))=F
if af&65280==0{goto b
}
aV= *_i32(a,uint32(F))
*_i32(a,uint32(F))=aV+1
b:aW= *_i32(a,uint32(l0))
ag=aW
goto v
f:T=S+d
aB=int32(*_u8(a,uint32(T)+8))
if aB==0{goto a
}
e=T
goto e
n:if g&2==0{goto a
}
ap= *_i32(a,uint32(f)+8)
aq= *_i32(a,uint32(ap))
S=aq
goto f
o:G= -2-g
as= *_i32(a,uint32(j)+20)
if uint32(as<<5)<=uint32(G){goto c
}
at= *_i32(a,uint32(j)+16)
k=at+G
l= *_i32(a,uint32(k)+24)
if l==c{e=k
goto e
}
if l==0{goto c
}
aY= *_i64(a,uint32(k)+16)
aZ= *_i64(a,uint32(c)+8)
if aY!=aZ{goto c
}
r= *_i32(a,uint32(l)+16)
au= *_i32(a,uint32(c)+16)
if r!=au{goto c
}
H=20
s=0
if r==s{w=s
goto k
}
t=l+H
u=c+H
I=r
y:J=int32(*_u8(a,uint32(t)))
K=int32(*_u8(a,uint32(u)))
if J==K{goto z
}
w=J-K
k:if w==0{e=k
goto e
}
c: *_i32(a,uint32(f)+4)= -1
av= *_i32(a,uint32(d)+24)
x=av
goto p
z:v=1
L=I-v
if L!=0{t=t+v
u=u+v
I=L
goto y
}
w=s
goto k
q:h=0
goto h
s:h=0
goto h
t:V= *_i32(a,uint32(e))
W=V+8
aC=int32(*_u8(a,uint32(V)+17))
if aC==0{p=W
goto i
}
C=W
goto u
j:return 0
w:Z= *_i32(a,uint32(b)+8)
if Z&65280==0{q=b
goto l
}
if Z&255==10{goto A
}
D=b
B:ac= *_i32(a,uint32(D))
aO= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=aO+1
q=D
l:a2= *_i64(a,uint32(q))
aP= *_i32(a,uint32(l1)+12)
ad=l0+aP
aQ= *_i32(a,uint32(q)+8)
*_i32(a,uint32(ad)+8)=aQ
*_i64(a,uint32(ad))=a2
goto b
A:aa= *_i32(a,uint32(b))
ab=aa+8
aN=int32(*_u8(a,uint32(aa)+17))
if aN==0{q=ab
goto l
}
D=ab
goto B
x:a3= *_i64(a,uint32(i)+8)
aS= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+8)=aS
*_i64(a,uint32(b))=a3
Fn11458(m,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto j
}
goto b
goto b
}
func Fn12712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,S,T,U,V,W,b,z,X,o,A,B,Y,C,c,Z int32
var e,aa,p,f,ab,d,D,E,ac,q,ad,ae,af,ag,ah,r int32
var ai,s,aj,F,ak,al,am,an,ao,g,G,ap,H,aq,t,i int32
var u,ar,I,v,J,j,k,K,as,at,L,w,N,x,l,O int32
var au,av,y,aw,ax,ay,h,az,aA,n,aB,aC,aD,aE,aF,P int32
var aG,aH int32
var Q,aI,aJ int64
R=m.G0
S=m.G4
if R-S<65536{goto i
}
T=m.G0
m.G0=T-32
*_i32(a,uint32(l0))=l1
U= *_i32(a,uint32(l1)+16)
V= *_i32(a,uint32(l0)+40)
W= *_i32(a,uint32(l1)+12)
b=l0+W
z= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(l1)+4)
o=l0+X
A=int32(*_u8(a,uint32(o)+8))
if A!=8{goto j
}
C=o
k:c= *_i32(a,uint32(C))
Z= *_i32(a,uint32(c)+16)
e=U+V
aa= *_i32(a,uint32(e))
if Z!=aa{goto l
}
p= *_i32(a,uint32(e)+4)
if p<16{goto m
}
f=p+c
ab=int32(*_u8(a,uint32(f)+8))
if ab==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
d= *_i32(a,uint32(e)+8)
if d==0{goto a
}
D= *_i32(a,uint32(d)+4)
if D&7296==0{goto a
}
if D&128==0{goto n
}
o:ai=int32(*_u8(a,uint32(f)+8))
if ai!=8{goto p
}
s= *_i32(a,uint32(f))
aj= *_i32(a,uint32(f)+4)
F= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+4)=aj
*_i32(a,uint32(b))=s
if F&65280==0{goto a
}
ak= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ak+1
a:aG= *_i32(a,uint32(l0))
aH=m.G0
m.G0=aH+32
return aG+28
i:base.Wasm_trap_unreachable()
for{}
c:O= *_i32(a,uint32(z))
au= *_i32(a,uint32(c)+20)
av= *_i32(a,uint32(au)+36)
y=m.T0[av].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,O,5,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if y==0{goto q
}
aF=int32(*_u8(a,uint32(y)+8))
switch aF{case 0:goto r
default:P=y
case 15:goto s
}
t: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=P
goto a
l: *_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
goto c
m:if 0<p{goto c
}
g= *_i32(a,uint32(c)+24)
if g==0{goto c
}
G= *_i32(a,uint32(g))
if 2<=uint32(G){goto u
}
t=g
v:i= *_i32(a,uint32(z))
u= *_i32(a,uint32(t)+16)
ar= *_i32(a,uint32(t)+12)
Q= *_i64(a,uint32(i)+8)
I= *_i32(a,uint32(u+(ar|base.I32_wrap_i64(Q))<<2))
if I== -1{goto w
}
v=I+u
J= *_i32(a,uint32(v)+24)
if J==i{x=v
goto f
}
j=v
k=J
x:aI= *_i64(a,uint32(j)+16)
if aI!=Q{goto d
}
if k==0{goto d
}
K= *_i32(a,uint32(k)+16)
as= *_i32(a,uint32(i)+16)
if K!=as{goto d
}
at=Fn37983(m,k+20,i+20,K)
a=m.M
if at==0{x=j
goto f
}
d:L= *_i32(a,uint32(j)+12)
if L== -1{goto y
}
w=L+u
N= *_i32(a,uint32(w)+24)
if N!=i{j=w
k=N
goto x
}
x=w
f:l=x
g:if l==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=l
goto a
p:am=int32(*_u8(a,uint32(d)+4))
if am&128!=0{goto z
}
Fn12056(m,d,8411317)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
A: *_i32(a,uint32(b)+8)=15
goto a
e: *_i32(a,uint32(b)+8)=1
goto a
B:Fn12084(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
goto e
j:switch A{case 0:goto B
default:goto e
case 10:}
B= *_i32(a,uint32(o))
Y=int32(*_u8(a,uint32(B)+16))
if Y!=8{goto e
}
C=B+8
goto k
n:E= *(*int32)(unsafe.Add(a,_consts[104]))
if E==0{goto C
}
q=E
D:ad= *_i32(a,uint32(d)+20)
if q==ad{goto E
}
ae=int32(*_u8(a,uint32(d)+5))
if ae&8==0{goto F
}
af= *_i32(a,uint32(d)+32)
ag= *_i32(a,uint32(af)+20)
ah=Fn13547(m,ag,q)
a=m.M
r=ah
h:if r!=0{goto a
}
goto o
C:ac=Fn12017(m)
a=m.M
q=ac
goto D
E:r=1
goto h
F:r=0
goto h
b:return 0
z:Fn12054(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto A
u:ap=int32(*_u8(a,uint32(g)+4))
if ap&64==0{goto G
}
H:H=Fn13279(m,g)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
*_i32(a,uint32(c)+24)=H
t=H
goto v
G: *_i32(a,uint32(g))=G-1
goto H
w:l=0
goto g
y:l=0
goto g
q:ax= *_i32(a,uint32(c)+20)
ay= *_i32(a,uint32(ax)+20)
h=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,O,5,e,b)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if b==h{goto I
}
aE= *(*int32)(unsafe.Add(a,_consts[2]))
if aE==0{P=h
goto t
}
*_i32(a,uint32(b)+8)=15
goto a
I:aA=int32(*_u8(a,uint32(h)+8))
if aA!=10{goto a
}
n= *_i32(a,uint32(h))
aB= *_i32(a,uint32(n))
if aB!=1{goto a
}
aJ= *_i64(a,uint32(n)+8)
aC= *_i32(a,uint32(n)+16)
*_i32(a,uint32(h)+8)=aC
*_i64(a,uint32(h))=aJ
Fn11458(m,n)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
goto a
r: *_i32(a,uint32(b)+8)=1
goto a
s: *_i32(a,uint32(b)+8)=15
goto a
}
func Fn12757(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,K,L,e,N,l,O,b,h,P,Q,u,R,S,T,U int32
var V,n,W,v,X,w,Y,Z,aa,o,ab,ac,ad,c,ae,af int32
var ag,ah,ai,aj,x,ak,al,p,am,an,ao,y,ap,g,aq,z int32
var ar,A,as,at,q,au,av,B,aw,d,i,ax,ay,C,az,aA int32
var aB,D,r,j,aC,E,aD,aE,F,G,H,s,aF,t,aG,aH int32
var f,I,aI,k int32
J=m.G0
K=m.G4
if J-K<65536{goto i
}
L=m.G0
e=L-16
m.G0=e
*_i32(a,uint32(l0))=l1
N= *_i32(a,uint32(l1)+4)
l=l0+N
O=int32(*_u8(a,uint32(l)+8))
if O==8{goto j
}
T= *_i32(a,uint32(l1)+8)
Fn12754(m,l,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1)+4)
n=l0+V
W=int32(*_u8(a,uint32(n)+9))
if W==0{goto d
}
v= *_i32(a,uint32(n))
X= *_i32(a,uint32(v))
w=X-1
*_i32(a,uint32(v))=w
if w!=0{goto d
}
Y= *_i32(a,uint32(n))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:aa= *_i32(a,uint32(l0))
k=aa
c:m.G0=e+16
return k
i:base.Wasm_trap_unreachable()
for{}
b:i= *_i32(a,uint32(e)+12)
ax=int32(*_u8(a,uint32(d)+4))
if ax&16==0{goto k
}
ay= *_i32(a,uint32(i))
C=ay-1
*_i32(a,uint32(i))=C
if C!=0{goto e
}
Fn13596(m,i)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[2]))
if aA==0{goto e
}
aB= *_i32(a,uint32(l0))
k=aB
goto c
l:o= *_i32(a,uint32(l1)+8)
ab= *_i32(a,uint32(o))
ac= *_i32(a,uint32(b)+20)
ad= *_i32(a,uint32(ac)+60)
c=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,e+12,ab,o+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if c==0{goto m
}
p= *_i32(a,uint32(e)+12)
am=int32(*_u8(a,uint32(c)+6))
if am&12!=0{g=p
goto f
}
if b!=p{g=p
goto f
}
an= *_i32(a,uint32(l0)+40)
ao= *_i32(a,uint32(l1)+12)
y=an+ao
*_i32(a,uint32(y)+4)=c
*_i32(a,uint32(y))=h
ap= *_i32(a,uint32(e)+12)
g=ap
f:if b==g{goto g
}
aq= *_i32(a,uint32(g))
z=1
*_i32(a,uint32(g))=aq+z
ar= *_i32(a,uint32(b))
A=ar-z
*_i32(a,uint32(b))=A
if A!=0{goto g
}
Fn13596(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g:at=int32(*_u8(a,uint32(c)))
if at!=2{d=c
goto b
}
q= *_i32(a,uint32(c)+36)
if q&1!=0{goto n
}
B=q
o:if B!=0{d=c
goto b
}
Fn12102(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=c
goto b
j:b= *_i32(a,uint32(l))
*_i32(a,uint32(e)+12)=b
h= *_i32(a,uint32(b)+16)
P= *_i32(a,uint32(l0)+40)
Q= *_i32(a,uint32(l1)+12)
u=P+Q
R= *_i32(a,uint32(u))
if h!=R{goto l
}
S= *_i32(a,uint32(u+4))
d=S
goto b
a:return 0
m:af= *(*int32)(unsafe.Add(a,_consts[2]))
if af==0{goto p
}
q:aj= *_i32(a,uint32(b))
x=aj-1
*_i32(a,uint32(b))=x
if x==0{goto r
}
s:al= *_i32(a,uint32(l0))
k=al
goto c
p:ag= *_i32(a,uint32(b)+16)
ah= *_i32(a,uint32(o))
Fn12076(m,ag,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto q
r:Fn13596(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto s
n:au= *(*int32)(unsafe.Add(a,_consts[105]))
av= *_i32(a,uint32(au+q))
B=av
goto o
h:j= *_i32(a,uint32(l1)+16)
aC= *_i32(a,uint32(d)+44)
E=j+aC+3
aD=int32(*_u8(a,uint32(d)))
if aD!=1{goto t
}
H=E
u:s=H<<4
aF= *(*int32)(unsafe.Add(a,_consts[106]))
t= *(*int32)(unsafe.Add(a,_consts[107]))
if uint32(aF-t)<uint32(s){goto v
}
*(*int32)(unsafe.Add(a,_consts[107]))=t+s
f=t
I=r
w: *_i32(a,uint32(f)+28)=j
*_i32(a,uint32(f)+24)=I
*_i32(a,uint32(f)+16)=D
*_i32(a,uint32(f)+12)=d
aI= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=f
*_i32(a,uint32(f)+32)=aI
k=l1+28
goto c
k:D=i
r=2097928
goto h
e: *_i32(a,uint32(e)+12)=h
D=h
r=0
goto h
t:aE= *_i32(a,uint32(d)+60)
F= *_i32(a,uint32(d)+20)
if uint32(F)<uint32(j){goto x
}
G=j
y:H=aE+E-G
goto u
x:G=F
goto y
v:aG=Fn12045(m,s)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f=aG
I=r|262144
goto w
}
func Fn13302(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,l,e,F,n,o int64
var p,g,G,H,I,J,K,L,c,N,O,P,Q,R,S,T int32
var i,U,V,q,W,X,Y,d,Z,aa,ab,ac,r,s,t,j int32
var u,ad,ae,af,ag,v,w,x,f,ah,y,ai,aj,ak,al,am int32
var an,z,A,B,ao,ap,aq,ar,C,as,h,D,E int32
_,_,_=H,K,af
k= *_i64(a,uint32(l0)+40)
if k!=int64(-9223372036854775807-1){goto f
}
b=0
g:p= *_i32(a,uint32(l0)+8)
if p&4!=0{goto h
}
if p&8!=0{goto i
}
ad= *_i32(a,uint32(l0)+20)
ae= *_i32(a,uint32(l0)+28)
if uint32(ad)<uint32(ae){goto b
}
af=Fn13288(m,l0,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:v= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=v+1
w= *_i32(a,uint32(l0)+16)
x=v<<5
f=w+x
ah= *_i32(a,uint32(l0)+12)
y=(ah|base.I32_wrap_i64(b))<<2
ai= *_i32(a,uint32(w+y))
*_i32(a,uint32(f)+12)=ai
aj= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aj+y))=x
F= *_i64(a,uint32(l0)+40)
if F<=b{goto j
}
k: *_i32(a,uint32(f)+24)=0
*_i64(a,uint32(f)+16)=b
ak= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=ak+1
al= *_i32(a,uint32(l1)+4)
am= *_i32(a,uint32(l1)+8)
an= *_i32(a,uint32(l1))
*_i32(a,uint32(f))=an
h=f
D=am
E=al
l: *_i32(a,uint32(h)+8)=D
*_i32(a,uint32(h)+4)=E
return h
f:b=k
goto g
c:z=base.I32_wrap_i64(b)
A=1
B=z+A
*_i32(a,uint32(l0)+20)=B
ao= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=ao+A
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(B)
ap= *_i32(a,uint32(l1)+8)
aq= *_i32(a,uint32(l1)+4)
ar= *_i32(a,uint32(l0)+16)
C=ar+z<<4
as= *_i32(a,uint32(l1))
*_i32(a,uint32(C))=as
h=C
D=ap
E=aq
goto l
h:g= *_i32(a,uint32(l0)+28)
l=base.I64_extend_i32_u(g)
if uint64(b)<uint64(l){goto c
}
if uint64(l)<=uint64(int64(uint64(b)>>1)){goto d
}
G= *_i32(a,uint32(l0)+24)
if uint32(G)<=uint32(int32(uint32(g)>>1)){goto d
}
H=Fn13260(m,l0,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto c
d:J= *_i32(a,uint32(l0)+20)
if uint32(g)<=uint32(J){goto m
}
n:K=Fn13267(m,l0,0)
a=m.M
L=m.ExcPending
if L==0{goto b
}
a:return 0
m: *_i32(a,uint32(l0)+28)=g<<1
goto n
i:c= *_i32(a,uint32(l0)+28)
if uint64(b)<uint64(base.I64_extend_i32_u(c)){goto o
}
W=int32(*_u8(a,uint32(l0)+4))
if W&128!=0{goto p
}
if c==8{goto q
}
ab=Fn11462(m,c*40)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
r=ab
r:s=0
t=s-c<<1
*_i32(a,uint32(l0)+12)=t
*_i32(a,uint32(l0)+8)=16
j=c<<3
u=r+j
*_i32(a,uint32(l0)+16)=u
if j==s{goto b
}
base.MemoryFill(m,u+t<<2,int32(255),j)
goto b
o:N=int32(*_u8(a,uint32(l0)+4))
if N&128!=0{goto s
}
if c==8{goto t
}
S=Fn11462(m,c<<4|8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=S
e:U=20
*_u8(a,uint32(l0)+8)=uint8(U)
V= *_i32(a,uint32(l0)+12)
q=i-V<<2
*_i32(a,uint32(l0)+16)=q
*_i64(a,uint32(q-8))= -1
goto c
s:O=Fn11413(m,c<<4|8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i=O
goto e
t:Q=Fn11446(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=Q
goto e
p:X=Fn11413(m,c*40)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r=X
goto r
q:d=Fn11450(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+12)= -16
aa=16
*_u8(a,uint32(l0)+8)=uint8(aa)
e= -1
*_i64(a,uint32(d))=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+32)=e
*_i64(a,uint32(d)+40)=e
*_i64(a,uint32(d)+48)=e
*_i64(a,uint32(d)+56)=e
*_i32(a,uint32(l0)+16)=d- -64
goto b
j:n=b+1
if n<b{goto u
}
o=n
v: *_i64(a,uint32(l0)+40)=o
goto k
u:o=9223372036854775807
goto v
}
func Fn13563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var D,b,d,g,j,k,l,E,h,n,F,e,G,H,I,o int32
var J,K,p,L,q,N,r,O,P,Q,R,s,c,t,u,S int32
var T,v,w,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,x,af int32
var y,ag,ah,z,ai,aj,ak,al,am,A,an,ao,ap,aq,ar,B int32
var as,at,au,av,aw,f int32
var i,ax,C float64
var ay,az int64
D=m.G0
b=D-32
m.G0=b
d= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(d)+288)
if g!=0{goto i
}
Fn13565(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
j:f=0
d:m.G0=b+32
return f
c:ar= *_i32(a,uint32(l0))
B=ar-1
*_i32(a,uint32(l0))=B
if B==0{goto k
}
at= *_i32(a,uint32(l0)+4)
if at&-1008!=0{goto e
}
Fn13207(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e:Fn13803(m,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn13803(m,l3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f=28089048
goto d
i:if l1!=0{goto l
}
o=1
m:J= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=J+1
*_i32(a,uint32(b)+24)=o
if l2==3{goto n
}
x=d
o:af= *_i32(a,uint32(g))
y=0
Fn12023(m,af,l0,x,l3,1,b+16,y,y)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0))
z=ah-1
*_i32(a,uint32(l0))=z
if z==0{goto p
}
aj= *_i32(a,uint32(l0)+4)
if aj&-1008!=0{goto f
}
Fn13207(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f:Fn13803(m,b+16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*_u8(a,uint32(l3)+8))
if am!=0{f=l3
goto d
}
A=0
an= *(*int32)(unsafe.Add(a,_consts[2]))
if an!=0{f=A
goto d
}
ao= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b))=ao
Fn13876(m,0,8422414,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f=A
goto d
l:j= *_i32(a,uint32(l1)+8)
if j&65280==0{e=l1
goto g
}
if j&255==10{goto q
}
h=l1
r:n= *_i32(a,uint32(h))
F= *_i32(a,uint32(n))
*_i32(a,uint32(n))=F+1
e=h
g:G= *_i32(a,uint32(e))
H= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+20)=H
*_i32(a,uint32(b)+16)=G
I= *_i32(a,uint32(e)+8)
o=I
goto m
q:k= *_i32(a,uint32(l1))
l=k+8
E=int32(*_u8(a,uint32(k)+17))
if E==0{e=l
goto g
}
h=l
goto r
n:K= *_i32(a,uint32(g)+4)
p=0
Fn12023(m,K,l0,d,l3,1,b+16,p,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
q=int32(*_u8(a,uint32(l3)+8))
if q!=0{goto s
}
N= *_i32(a,uint32(l0))
r=N-1
*_i32(a,uint32(l0))=r
if r==0{goto t
}
P= *_i32(a,uint32(l0)+4)
if P&-1008!=0{goto h
}
Fn13207(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
h:Fn13803(m,b+16)
a=m.M
R=m.ExcPending
if R==0{goto j
}
a:return 0
u:s=q
c=l3
v:t=s&255
if base.B2i32(t!=10)==0{goto w
}
switch t-3{case 0:goto b
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
default:goto c
}
s:goto u
t:Fn13596(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
w:u= *_i32(a,uint32(c))
S=int32(*_u8(a,uint32(u)+16))
s=S
c=u+8
goto v
b:Fn13803(m,l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+16)
x=ae
goto o
x:az= *_i64(a,uint32(c))
if az==0{goto c
}
goto b
A:ab= *_i32(a,uint32(c))
ac= *_i32(a,uint32(ab)+24)
if ac!=0{goto b
}
goto c
C:aa= *_i32(a,uint32(c))
ay= *_i64(a,uint32(aa)+8)
if ay==0{goto c
}
goto b
B:V= *_i32(a,uint32(c))
W= *_i32(a,uint32(V)+20)
X= *_i32(a,uint32(W)+72)
if X==3658{goto b
}
Y=Fn13669(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto c
}
goto b
z:v= *_i32(a,uint32(c))
w= *_i32(a,uint32(v)+16)
if 1<uint32(w){goto b
}
if w==0{goto c
}
U=int32(*_u8(a,uint32(v)+20))
if U==48{goto c
}
goto b
y:i= *_f64(a,uint32(c))
if base.F64_ne(i,i)!=0{goto D
}
C=i
E:if base.F64_eq(C,float64(0))!=0{goto c
}
goto b
D:Fn13644(m,18)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
ax= *_f64(a,uint32(c))
C=ax
goto E
p:Fn13596(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto f
k:Fn13596(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto e
goto e
}
func Fn14051(m*base.Module,l0 int32)int32{a:=m.M
var as,b,h,e,f,q,at,au,i,A,B,C,av,D,E,F int32
var j,d,aw,G,ax,ay,H,I,k,r,J,s,az,aA,K,aB int32
var L,N,O,P,Q,R,aC,S,T,U,l,c,aD,V,aE,W int32
var X,Y,t,g,Z,aa,aF,ab,ac,ad,n,o,u,ae,v,aG int32
var aH,aI,af,ag,p,w,ah,x,aJ,aK,ai,aL,aj,ak,al,am int32
var y,an,ao,aM,aN,aO,ap,z int32
var aq,ar int64
_,_,_=ax,aE,aF
as=m.G0
b=as-176
m.G0=b
h=4096
k:e=Fn38022(m,h+1)
a=m.M
if e==0{goto l
}
f=m.Gophper.Net_interfaces(m,e,h)
a=m.M
if uint32(f)<=uint32(h){goto m
}
Fn38023(m,e)
a=m.M
if 0<=f{h=f
goto k
}
*(*int32)(unsafe.Add(a,_consts[39]))=0-f
l:z= -1
c:m.G0=b+176
return z
m:q=0
*_u8(a,uint32(f+e))=uint8(q)
*_i32(a,uint32(b)+172)=e
*_i32(a,uint32(b)+168)=q
at=Fn14045(m,b+172,b+148)
a=m.M
au=m.ExcPending
if au!=0{goto d
}
if at!=0{goto n
}
ap=q
o:Fn38023(m,e)
a=m.M
*_i32(a,uint32(l0))=ap
z=0
goto c
d:return 0
n:i=b+164
A=b+168
p:B=1
C= *_i32(a,uint32(b)+160)
av=Fn37997(m,C)
a=m.M
D=av+417
aq=base.I64_extend_i32_u(B)*base.I64_extend_i32_u(D)
E=base.I32_wrap_i64(aq)
if uint32(B|D)<65536{j=E
goto q
}
if base.I32_wrap_i64(int64(uint64(aq)>>32))!=0{goto r
}
F=E
s:j=F
q:d=Fn38022(m,j)
a=m.M
if d==0{goto a
}
aw=int32(*_u8(a,uint32(d-4)))
if aw&3==0{goto a
}
if j==0{goto a
}
base.MemoryFill(m,d,int32(0),j)
a:if d==0{goto e
}
G=d+416
ax=Fn37985(m,G,C)
a=m.M
*_i32(a,uint32(d)+4)=G
*_i32(a,uint32(A))=d
ay= *_i32(a,uint32(b)+152)
*_i32(a,uint32(d)+8)=ay
H=b+16
I=Fn38004(m,i,9718121)
a=m.M
if I!=0{goto t
}
u:O=0
v:if O==0{goto w
}
P=d
x:Q=1
R= *_i32(a,uint32(b)+160)
aC=Fn37997(m,R)
a=m.M
S=aC+417
ar=base.I64_extend_i32_u(Q)*base.I64_extend_i32_u(S)
T=base.I32_wrap_i64(ar)
if uint32(Q|S)<65536{l=T
goto y
}
if base.I32_wrap_i64(int64(uint64(ar)>>32))!=0{goto z
}
U=T
A:l=U
y:c=Fn38022(m,l)
a=m.M
if c==0{goto b
}
aD=int32(*_u8(a,uint32(c-4)))
if aD&3==0{goto b
}
if l==0{goto b
}
base.MemoryFill(m,c,int32(0),l)
b:if c==0{goto e
}
V=c+416
aE=Fn37985(m,V,R)
a=m.M
*_i32(a,uint32(c)+4)=V
*_i32(a,uint32(P))=c
W= *_i32(a,uint32(b)+152)
*_i32(a,uint32(c)+8)=W
X=c+32
Y=128
base.MemoryCopy(m,X,b+16,Y)
*_i32(a,uint32(c)+12)=X
t= *_i32(a,uint32(b)+12)
g=int32(*_u16(a,uint32(b)+16))
Z=c+160
aa=0
base.MemoryFill(m,Z,aa,Y)
*_u16(a,uint32(c)+160)=uint16(g)
if t<=aa{goto f
}
aF=base.B2i32(g==2)
if g==2{goto B
}
ab=4
C:ac=8
if g==2{goto D
}
ad=4
E:n=t
o=160
u=ac-t
F:if 7<uint32(n){goto G
}
ae=int32(255)<<(uint(u)%32)
H: *_u8(a,uint32(o+(c+ad)))=uint8(ae)
if uint32(ab)<=uint32(o-159){goto f
}
v=8
if uint32(v)<uint32(n){n=n-v
o=o+1
u=u+v
goto F
}
f: *_i32(a,uint32(c)+16)=Z
if g!=1{goto g
}
if W&2==0{goto g
}
aG=1
*_u16(a,uint32(c)+288)=uint16(aG)
*_i32(a,uint32(c)+20)=c+288
aH= *_i32(a,uint32(b)+20)
aI= *_i32(a,uint32(c)+164)
*_i32(a,uint32(c)+292)=aH|(aI^ -1)
g:af=b+16
ag=Fn38004(m,i,9718121)
a=m.M
if ag!=0{goto I
}
J:al=0
K:if al!=0{P=c
goto x
}
ao=c
L:aM=Fn14045(m,b+172,b+148)
a=m.M
aN=m.ExcPending
if aN!=0{goto d
}
if aM!=0{A=ao
goto p
}
aO= *_i32(a,uint32(b)+168)
ap=aO
goto o
e:Fn38023(m,e)
a=m.M
am= *_i32(a,uint32(b)+168)
if am!=0{goto M
}
h: *(*int32)(unsafe.Add(a,_consts[39]))=48
z= -1
goto c
r:F= -1
goto s
i: *_u16(a,uint32(H))=uint16(N)
O=1
goto v
t:k=I
N:r=Fn37988(m,k,47)
a=m.M
if r!=0{goto O
}
P:L=Fn38004(m,i,9718121)
a=m.M
if L!=0{k=L
goto N
}
goto u
O:J=0
*_u8(a,uint32(r))=uint8(J)
s=1
az=Fn37968(m,r+s)
a=m.M
*_i32(a,uint32(b+12))=az
base.MemoryFill(m,H,J,int32(128))
aA=Fn37796(m,s,k,b+20)
a=m.M
if aA==s{goto Q
}
K=2
aB=Fn37796(m,K,k,b+24)
a=m.M
if aB==1{N=K
goto i
}
goto P
Q:N=1
goto i
w:ao=d
goto L
z:U= -1
goto A
B:ab=16
goto C
D:ad=ac
goto E
G:ae= -1
goto H
j: *_u16(a,uint32(af))=uint16(ak)
al=1
goto K
I:p=ag
R:w=Fn37988(m,p,47)
a=m.M
if w!=0{goto S
}
T:aj=Fn38004(m,i,9718121)
a=m.M
if aj!=0{p=aj
goto R
}
goto J
S:ah=0
*_u8(a,uint32(w))=uint8(ah)
x=1
aJ=Fn37968(m,w+x)
a=m.M
*_i32(a,uint32(b+12))=aJ
base.MemoryFill(m,af,ah,int32(128))
aK=Fn37796(m,x,p,b+20)
a=m.M
if aK==x{goto U
}
ai=2
aL=Fn37796(m,ai,p,b+24)
a=m.M
if aL==1{ak=ai
goto j
}
goto T
U:ak=1
goto j
M:y=am
V:an= *_i32(a,uint32(y))
Fn38023(m,y)
a=m.M
if an!=0{y=an
goto V
}
goto h
goto h
}
func Fn14309(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,av,aw,ax,G,ay,az,u,H,I,aA,J,v,K,L int32
var N,aB,aC,w,O,aD,aE,x,P,Q,aF,R,y,S,T,z int32
var aG,aH,aI,i,d,aJ,U,aK,e,aL,V,aM,W,aN,aO,aP int32
var g,aQ,X,aR,A,B,Y,Z,aa,l,ab,n,ac,aS,aT,aU int32
var aV,aW,aX,aY,o,h,aZ,ad,a0,C,D,ae,af,ag,p,ah int32
var q,ai,a1,a2,aj,a3,j,k,a4,ak,a5,al,r,f,a6,am int32
var a7,E,F,an,ao,ap,s,aq,t,ar,as,a8,a9,at,au,ba int32
var bb,bc,bd,be,bf,bg,bh,bi int32
_=aV
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
if l0==88{goto l
}
*_i32(a,uint32(b)+28)=0
if l0==120{goto m
}
aB=Fn14322(m,l1,c+-16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto b
}
w=9844351
n:O=c+ -40
aD=int32(*_u8(a,uint32(l1)+8))
if aD!=0{goto g
}
aE= *_i32(a,uint32(l1)+4)
x= *_i32(a,uint32(l1))
if uint32(aE-x)<4{goto g
}
P= *_i32(a,uint32(x))
Q=x+4
*_i32(a,uint32(l1))=Q
aF= *_i32(a,uint32(l1)+4)
if uint32(P)<uint32(aF-Q){y=P
S=0
goto o
}
g:R=1
*_u8(a,uint32(l1)+8)=uint8(R)
y=0
S=R
o:if O!=0{goto p
}
q:if S==0{goto r
}
z=9844351
s:aG=Fn14322(m,l1,c+-32)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{goto t
}
if l0==120{goto u
}
v:aX=int32(*_u8(a,uint32(b)+56))
if aX==8{goto w
}
x:Fn13803(m,c+-16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn13803(m,c+-32)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
aj=0
Fn13876(m,aj,8721055,aj)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
b:m.G0=b- -64
return
l:av=Fn14322(m,l1,c+-16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto b
}
Fn11994(m,c+-16)
a=m.M
ax=m.ExcPending
if ax==0{goto b
}
a:return
m:G=c+ -36
ay=int32(*_u8(a,uint32(l1)+8))
if ay!=0{goto h
}
az= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(l1))
if uint32(az-u)<4{goto h
}
H= *_i32(a,uint32(u))
I=u+4
*_i32(a,uint32(l1))=I
aA= *_i32(a,uint32(l1)+4)
if uint32(H)<uint32(aA-I){v=H
K=0
goto y
}
h:J=1
*_u8(a,uint32(l1)+8)=uint8(J)
v=0
K=J
y:if G!=0{goto z
}
A:if K==0{goto B
}
N=9844351
C:w=N
goto n
z: *_i32(a,uint32(G))=v
goto A
B:L= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=L+v+1
N=L
goto C
p: *_i32(a,uint32(O))=y
goto q
r:T= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=T+y+1
z=T
goto s
t:Fn13803(m,c+-16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
u:i= *_i32(a,uint32(b)+28)
d=Fn11462(m,(i+28)&-8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(d)+16)=i
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
U=d+20
if i!=0{goto D
}
E:aK=0
*_u8(a,uint32(i+U))=uint8(aK)
e=Fn12028(m,d)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
V= *_i32(a,uint32(d)+4)
if V&64!=0{goto c
}
aM= *_i32(a,uint32(d))
W=aM-1
*_i32(a,uint32(d))=W
if W!=0{goto c
}
if V&128!=0{goto F
}
Fn11415(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c:aO= *(*int32)(unsafe.Add(a,_consts[2]))
if aO!=0{goto G
}
if e==0{goto i
}
g= *(*int32)(unsafe.Add(a,_consts[108]))
if g!=e{goto H
}
I:aS= *_i32(a,uint32(e)+16)
if aS&268435539==0{goto J
}
i: *_i32(a,uint32(b)+4)=z
*_i32(a,uint32(b))=w
Fn13876(m,0,8622480,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn13803(m,c+-32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
D:base.MemoryCopy(m,U,w,i)
goto E
F:Fn38023(m,d)
a=m.M
goto c
G:Fn13803(m,c+-32)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
J:aV=Fn11547(m,c+-16,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto v
H:aQ=int32(*_u8(a,uint32(g)+16))
if aQ&1!=0{goto K
}
aa=e
L:l= *_i32(a,uint32(aa)+8)
ab=base.B2i32(l==g)
if l==g{n=ab
goto d
}
if l!=0{aa=l
goto L
}
n=ab
d:ac=n
M:if ac==0{goto i
}
goto I
K:X= *_i32(a,uint32(e)+312)
if X==0{goto N
}
aR= *_i32(a,uint32(e)+328)
A=aR
B=X-1
O:Y= *_i32(a,uint32(A))
Z=base.B2i32(Y==g)
if Y==g{n=Z
goto d
}
if B!=0{A=A+4
B=B-1
goto O
}
n=Z
goto d
N:ac=0
goto M
j:j= *_i32(a,uint32(b)+24)
k=Fn11462(m,(j+28)&-8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ak=k+20
if j!=0{goto P
}
Q:a5=0
*_u8(a,uint32(j+ak))=uint8(a5)
*_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=k
al= *_i32(a,uint32(b)+48)
r= *_i32(a,uint32(al)+16)
f= *(*int32)(unsafe.Add(a,_consts[109]))
if r!=f{goto R
}
at=al
au=f
S:ba= *(*int32)(unsafe.Add(a,_consts[110]))
bb= *_i32(a,uint32(ba)+112)
Fn11630(m,au,at,bb,c+-56)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn13803(m,c+-56)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u8(a,uint32(b)+40))
if be==8{goto T
}
k:Fn11994(m,c+-16)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
w:aY= *_i32(a,uint32(b)+48)
o= *_i32(a,uint32(aY)+16)
h= *(*int32)(unsafe.Add(a,_consts[108]))
if o==h{goto j
}
aZ=int32(*_u8(a,uint32(h)+16))
if aZ&1!=0{goto U
}
ag=o
V:p= *_i32(a,uint32(ag)+8)
ah=base.B2i32(p==h)
if p==h{q=ah
goto e
}
if p!=0{ag=p
goto V
}
q=ah
e:ai=q
W:if ai!=0{goto j
}
goto x
U:ad= *_i32(a,uint32(o)+312)
if ad==0{goto X
}
a0= *_i32(a,uint32(o)+328)
C=a0
D=ad-1
Y:ae= *_i32(a,uint32(C))
af=base.B2i32(ae==h)
if ae==h{q=af
goto e
}
if D!=0{C=C+4
D=D-1
goto Y
}
q=af
goto e
X:ai=0
goto W
P:base.MemoryCopy(m,ak,z,j)
goto Q
R:a6=int32(*_u8(a,uint32(f)+16))
if a6&1!=0{goto Z
}
ap=r
aa:s= *_i32(a,uint32(ap)+8)
aq=base.B2i32(s==f)
if s==f{t=aq
goto f
}
if s!=0{ap=s
goto aa
}
t=aq
f:ar=t
ab:if ar&1!=0{goto ac
}
as=28091152
ad:a8= *_i32(a,uint32(as))
a9= *_i32(a,uint32(b)+48)
at=a9
au=a8
goto S
Z:am= *_i32(a,uint32(r)+312)
if am==0{goto ae
}
a7= *_i32(a,uint32(r)+328)
E=a7
F=am-1
af:an= *_i32(a,uint32(E))
ao=base.B2i32(an==f)
if an==f{t=ao
goto f
}
if F!=0{E=E+4
F=F-1
goto af
}
t=ao
goto f
ae:ar=0
goto ab
ac:as=28091028
goto ad
T:bf= *_i32(a,uint32(b)+48)
bg= *_i32(a,uint32(b)+32)
Fn11962(m,bf,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto k
goto k
}
func Fn15119(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ak,al,am,an,B,q,C,ao,l,r,s,t,ap,aq,D,ar int32
var E,F,G,u,as,at,H,au,av,v,aw,g,ax,I,ay,w int32
var J,h,K,L,az,i,aA,N,aB,O,P,Q,x,j,R,aC int32
var b,aD,aE,S,aF,aG,aH,c,T,U,V,aI,W,aJ,aK,aL int32
var X,d,Y,Z,aa,aM,ab,aN,aO,aP,n,k,o,e,ac,ad int32
var ae,aQ,af,aR,aS,aT,p,y,f,ag,ah,ai,aU,aj,aV,aW int32
var aX,z int32
var A int64
if l3!=0{goto j
}
am= *(*int32)(unsafe.Add(a,_consts[111]))
if am==0{goto d
}
an= *(*int32)(unsafe.Add(a,_consts[112]))
if an<=0{goto d
}
B=0
q=B
C=B
k:ao= *(*int32)(unsafe.Add(a,_consts[111]))
l= *_i32(a,uint32(ao+q))
r= *_i32(a,uint32(l))
if l1!=r{goto l
}
m:G=0
n:u=G
e:if u!=0{goto f
}
if l2&1!=0{goto o
}
p:if l2&2==0{goto g
}
at= *_i32(a,uint32(l)+8)
if at!=0{goto g
}
f:H=C+1
au= *(*int32)(unsafe.Add(a,_consts[112]))
if H<au{q=q+4
C=H
goto k
}
d:av=Fn38006(m,l1,9440391)
a=m.M
if av!=0{goto q
}
v=0
if l2&1!=0{goto r
}
h=v
K=v
s:L=2
if l2&L!=0{goto t
}
j=0
R=v
u:aC= *(*int32)(unsafe.Add(a,_consts[113]))
b=m.T0[aC].(func(*base.Module,int32)int32)(m,28)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if b==0{goto h
}
*_i32(a,uint32(b)+24)=0
A=0
*_i64(a,uint32(b)+16)=A
*_i64(a,uint32(b)+8)=A
*_i64(a,uint32(b))=A
aE= *(*int32)(unsafe.Add(a,_consts[114]))
S=m.T0[aE].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b))=S
if S==0{goto h
}
*_i32(a,uint32(b)+8)=R
*_i32(a,uint32(b)+4)=K
*_i32(a,uint32(b)+20)=10300
*_i32(a,uint32(b)+16)=j
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(l5))=b
return 0
j:ak=m.T0[l3].(func(*base.Module,int32,int32,int32,int32)int32)(m,l4,l0,l2,l5)
a=m.M
al=m.ExcPending
if al==0{return ak
}
a:return 0
c:return z
i:if p==0{z=y
goto c
}
f= *_i32(a,uint32(p))
if f!= -1{goto v
}
w:aW= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aW].(func(*base.Module,int32))(m,p)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
return y
b:e= *_i32(a,uint32(k))
if e!= -1{goto x
}
y:aS= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aS].(func(*base.Module,int32))(m,k)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
p=n
y=o
goto i
g: *_i32(a,uint32(l5))=l
return 0
l:if l1==0{goto z
}
if r==0{goto A
}
s=l1
t=r
B:ap=int32(*_u8(a,uint32(s)))
aq=int32(*_u8(a,uint32(ap)+uint32(_consts[115])))
D=int32(*_u8(a,uint32(t)))
ar=int32(*_u8(a,uint32(D)+uint32(_consts[115])))
E=aq-ar
if E!=0{G=E
goto n
}
F=1
if D!=0{s=s+F
t=t+F
goto B
}
goto m
z:u= -1
goto e
A:u=1
goto e
o:as= *_i32(a,uint32(l)+4)
if as==0{goto f
}
goto p
q:return 32
r:aw= *(*int32)(unsafe.Add(a,_consts[113]))
g=m.T0[aw].(func(*base.Module,int32)int32)(m,4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if g==0{goto C
}
*_i32(a,uint32(g))= -1
I=Fn14354(m,9370927,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if I== -1{goto D
}
*_i32(a,uint32(g))=I
h=g
K=10299
goto s
C:return 2
D:w=0
J= *(*int32)(unsafe.Add(a,_consts[39]))
if J==28{goto E
}
if J==48{goto F
}
n=w
k=g
o=116
goto b
E:n=w
k=g
o=32
goto b
F:n=w
k=g
o=2
goto b
t:az= *(*int32)(unsafe.Add(a,_consts[113]))
i=m.T0[az].(func(*base.Module,int32)int32)(m,4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if i!=0{goto G
}
x=L
H:if h!=0{n=i
k=h
o=x
goto b
}
p=i
y=x
goto i
I: *_i32(a,uint32(i))=N
j=i
R=10299
goto u
G: *_i32(a,uint32(i))= -1
N=Fn14354(m,l1,9370927)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if N!= -1{goto I
}
O= *(*int32)(unsafe.Add(a,_consts[39]))
if O==48{goto J
}
P=116
K:if O==28{goto L
}
Q=P
M:x=Q
goto H
J:P=2
goto K
L:Q=32
goto M
h:aG= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aG].(func(*base.Module,int32))(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if h!=0{goto N
}
O:X=2
if j==0{z=X
goto c
}
d= *_i32(a,uint32(j))
if d!= -1{goto P
}
Q:aO= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aO].(func(*base.Module,int32))(m,j)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
z=X
goto c
N:c= *_i32(a,uint32(h))
if c!= -1{goto R
}
S:aK= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aK].(func(*base.Module,int32))(m,h)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto O
R:T= *_i32(a,uint32(c))
if T!= -1{goto T
}
U:U= *_i32(a,uint32(c)+4)
if U!= -1{goto V
}
W:V= *_i32(a,uint32(c)+8)
if V!= -1{goto X
}
Y:aI= *_i32(a,uint32(c)+20)
Fn38023(m,aI)
a=m.M
W= *_i32(a,uint32(c)+24)
aJ= *_i32(a,uint32(c)+20)
if W!=aJ{goto Z
}
aa:Fn38023(m,c)
a=m.M
goto S
T:Fn37849(m,T)
a=m.M
goto U
V:Fn37849(m,U)
a=m.M
goto W
X:Fn37849(m,V)
a=m.M
goto Y
Z:Fn38023(m,W)
a=m.M
goto aa
P:Y= *_i32(a,uint32(d))
if Y!= -1{goto ab
}
ac:Z= *_i32(a,uint32(d)+4)
if Z!= -1{goto ad
}
ae:aa= *_i32(a,uint32(d)+8)
if aa!= -1{goto af
}
ag:aM= *_i32(a,uint32(d)+20)
Fn38023(m,aM)
a=m.M
ab= *_i32(a,uint32(d)+24)
aN= *_i32(a,uint32(d)+20)
if ab!=aN{goto ah
}
ai:Fn38023(m,d)
a=m.M
goto Q
ab:Fn37849(m,Y)
a=m.M
goto ac
ad:Fn37849(m,Z)
a=m.M
goto ae
af:Fn37849(m,aa)
a=m.M
goto ag
ah:Fn38023(m,ab)
a=m.M
goto ai
x:ac= *_i32(a,uint32(e))
if ac!= -1{goto aj
}
ak:ad= *_i32(a,uint32(e)+4)
if ad!= -1{goto al
}
am:ae= *_i32(a,uint32(e)+8)
if ae!= -1{goto an
}
ao:aQ= *_i32(a,uint32(e)+20)
Fn38023(m,aQ)
a=m.M
af= *_i32(a,uint32(e)+24)
aR= *_i32(a,uint32(e)+20)
if af!=aR{goto ap
}
aq:Fn38023(m,e)
a=m.M
goto y
aj:Fn37849(m,ac)
a=m.M
goto ak
al:Fn37849(m,ad)
a=m.M
goto am
an:Fn37849(m,ae)
a=m.M
goto ao
ap:Fn38023(m,af)
a=m.M
goto aq
v:ag= *_i32(a,uint32(f))
if ag!= -1{goto ar
}
as:ah= *_i32(a,uint32(f)+4)
if ah!= -1{goto at
}
au:ai= *_i32(a,uint32(f)+8)
if ai!= -1{goto av
}
aw:aU= *_i32(a,uint32(f)+20)
Fn38023(m,aU)
a=m.M
aj= *_i32(a,uint32(f)+24)
aV= *_i32(a,uint32(f)+20)
if aj!=aV{goto ax
}
ay:Fn38023(m,f)
a=m.M
goto w
ar:Fn37849(m,ag)
a=m.M
goto as
at:Fn37849(m,ah)
a=m.M
goto au
av:Fn37849(m,ai)
a=m.M
goto aw
ax:Fn38023(m,aj)
a=m.M
goto ay
}
func Fn15271(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,e,u,p,q,l,f,v,h,r,i,w,x,G,H,I int32
var y,J,s,K,L,N,b,O,z,d,n,o,P,c,A,j int32
var k,Q,t,B,g,C,R,D,S,T,U,V,W,X,Y,Z int32
var aa,ab int32
var E int64
F=m.G0
e=F-16
m.G0=e
u= *_i32(a,uint32(l1)+360)
if u&524288!=0{goto h
}
p=50000
i:q= *_i32(a,uint32(l1)+36)
l= *_i32(a,uint32(q)+20)
f= *_i32(a,uint32(q)+16)
v=int32(*_u8(a,uint32(f)))
if 26<=uint32((v&223-65)&255){goto j
}
if uint32(l)<=uint32(f){goto d
}
k:h=1
l:r=f+h
i=int32(*_u8(a,uint32(r)))
if uint32((i-48)&255)<10{goto g
}
if uint32((i&223-65)&255)<26{goto g
}
if uint32(i-45)<2{goto g
}
if i!=95{goto m
}
g:w=1
x=h+w
if uint32(f+x-w)<uint32(l){h=x
goto l
}
m:if uint32(l)<=uint32(r){goto d
}
if base.I32_extend8_s(i)<=0{goto d
}
if uint32(p)<uint32(h){goto n
}
H= *_i32(a,uint32(l1)+296)
Fn15104(m,e,H,f,h)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
y= *_i32(a,uint32(e)+4)
J= *_i32(a,uint32(e))
s= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(s)+16)=r
K= *_i32(a,uint32(s)+32)
*_i32(a,uint32(s)+32)=K+h
if y==0{goto o
}
p: *_i32(a,uint32(l0)+4)=y
*_i32(a,uint32(l0))=J
b:m.G0=e+16
return
h:p=10000000
goto i
d: *_i64(a,uint32(l0))=0
N= *_i32(a,uint32(q)+12)
b=Fn15284(m,l1,e+12)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
switch b-47{case 0,15:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto q
default:}
if b==32{goto b
}
q:z=int32(uint32(u)>>17)&1
if z==0{goto r
}
switch b-47{case 0,15:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto s
default:}
if b==32{goto e
}
s:if b<=255{goto t
}
o=1
P=Fn15188(m,b,24055140)
a=m.M
if P!=0{c=o
goto a
}
if b==12295{c=o
goto a
}
if uint32(b-19968)<20902{c=o
goto a
}
if uint32(b-12321)<9{c=o
goto a
}
e:c=0
a:A=c
u:if b==58{goto b
}
if A==0{goto b
}
j=b
k=0
v:switch j-47{case 0,15:goto f
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto w
default:}
if j==32{goto f
}
w:Q=Fn15205(m,j,z)
a=m.M
if j==58{goto f
}
if Q==0{goto f
}
t= *_i32(a,uint32(e)+12)
if k<=t^2147483647{goto x
}
B=0
y:g= *_i32(a,uint32(l1)+36)
C= *_i32(a,uint32(g)+16)
R=int32(*_u8(a,uint32(C)))
if R==10{goto z
}
T= *_i32(a,uint32(g)+32)
*_i32(a,uint32(g)+32)=T+1
A: *_i32(a,uint32(g)+16)=t+C
U=Fn15284(m,l1,e+12)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
j=U
k=k+B
goto v
j:if v!=95{goto d
}
if uint32(f)<uint32(l){goto k
}
goto d
n:Fn15278(m,l1,110,8940823)
a=m.M
G=m.ExcPending
if G==0{*_i32(a,uint32(l0)+4)=0
goto b
}
c:return
o:Fn15273(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
goto p
r:switch b-47{case 0,15:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto B
default:}
if b==32{goto e
}
B:d=1
if uint32(b&-33-65)<26{c=d
goto a
}
if b==58{c=d
goto a
}
if b==95{c=d
goto a
}
if uint32(b-65536)<917504{c=d
goto a
}
if uint32(b-65008)<526{c=d
goto a
}
if uint32(b-63744)<1232{c=d
goto a
}
if uint32(b-12289)<43007{c=d
goto a
}
if uint32(b-11264)<1008{c=d
goto a
}
if uint32(b-8304)<288{c=d
goto a
}
if b&-2==8204{c=d
goto a
}
if uint32(b-895)<7297{c=d
goto a
}
if uint32(b-880)<14{c=d
goto a
}
if uint32(b-248)<520{c=d
goto a
}
if uint32(b-192)<23{c=d
goto a
}
if 31<=uint32(b-216){goto e
}
c=d
goto a
t:n=1
if uint32(b-192)<23{c=n
goto a
}
if uint32(b&-33-65)<26{c=n
goto a
}
if 247<b{c=n
goto a
}
if uint32(b-216)<31{c=n
goto a
}
A=base.B2i32(b==95)|base.B2i32(b==58)
goto u
C:if p<k{goto D
}
X= *_i32(a,uint32(l1)+296)
Y= *_i32(a,uint32(l1)+36)
Z= *_i32(a,uint32(Y)+12)
Fn15104(m,e,X,Z+(f-N),k)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
E= *_i64(a,uint32(e))
*_i64(a,uint32(l0))=E
if 4294967295<uint64(E){goto b
}
Fn15273(m,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
goto b
f:goto C
x:B=t
goto y
z:D=1
*_i32(a,uint32(g)+32)=D
S= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+28)=S+D
goto A
D:Fn15278(m,l1,110,8940823)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
goto b
goto b
}
func Fn16033(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,aL,g,e,b,aM,aN,aO,d,aP,h,i,j,k,aQ,l int32
var aR,K,L,N,O,r,P,Q,R,s,S,T,U,V,n,t int32
var W,u,X,Y,Z,v,aa,ab,w,x,y,ac,ad,z,A,B int32
var ae,aS,aT,aU,c,af,ag,f,aV,C,ah,o,aW,aX,ai,aY int32
var aZ,a0,a1,a2,a3,aj,a4,ak,al,D,am,a5,a6,E,a7,a8 int32
var a9,ba,an,ao,bb,p,ap,bc,bd,be,bf,bg,bh,aq,bi,ar int32
var as,F,at,bj,bk,G,bl,bm,bn,bo,bp,bq,br,au,av,bs int32
var aw,bt,ax,ay,az,aA,bu,bv,q,bw,aB,bx,by,bz,bA,bB int32
var bC,aC,bD,H,aD,aE,aF,bE,I,bF,bG,bH,bI,bJ,bK,aG int32
var aH,bL,bM,bN,bO,bP,bQ,bR,aI,bS,bT,bU,bV,aJ,aK int32
_,_,_,_,_,_,_,_,_=a2,a9,bg,bq,bB,bJ,bN,bQ,bU
J=0
aL=m.G0
g=aL-16
m.G0=g
e= *_i32(a,uint32(l0)+76)
b= *_i32(a,uint32(l1)+12)
if l3==J{goto g
}
d=l3
h:aP= *_i32(a,uint32(l0)+28)
h= *_i32(a,uint32(aP)+24)
if h!=0{goto i
}
j:af=0
ag= *_i32(a,uint32(l1))
switch ag-2{case 0,19,20,21,22:goto k
case 1,7,8,9,10,11,16,17,18:C=af
goto e
case 2,3,12:f=36
goto b
case 4,5,6:goto l
case 13:goto m
case 14:goto n
case 15,23:goto o
case 24:goto p
default:}
if ag!=2000{C=af
goto e
}
p:f=20
b:aV= *_i32(a,uint32(l1+f))
C=aV
e:ah= *_i32(a,uint32(b)+8)
o=0
*_i32(a,uint32(g)+4)=o
*_i32(a,uint32(g))=ah
Fn15910(m,l0,C,3069,2,ah,o,o,9812225,g)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aK=o
q:m.G0=g+16
return aK
g:aM= *_i32(a,uint32(l0)+64)
aN=Fn15774(m,aM)
a=m.M
aO=m.ExcPending
if aO==0{d=aN
goto h
}
a:return 0
r:if 0<=l2{goto s
}
p= *_i32(a,uint32(l1)+20)
if p!=1073741824{goto t
}
aw=p
u:bt= *_i32(a,uint32(l0)+64)
ax=1
ay= *_i32(a,uint32(l1)+16)
if ay<=ax{goto v
}
az=ay
w:aA=Fn15776(m,bt,az-1,aw)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(l0)+64)
q=Fn15774(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
aB= *_i32(a,uint32(l0)+64)
bx= *_i32(a,uint32(b)+8)
by= *_i32(a,uint32(b)+52)
bz=Fn15772(m,aB,e,0,bx,by,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn15775(m,aB,bz,q)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
aC= *_i32(a,uint32(c)+4)
bD= *_i32(a,uint32(aC)+4)
if 0<bD{goto x
}
y:bM= *_i32(a,uint32(l0)+64)
bN=Fn15777(m,bM,q,e,aA)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(l0)+64)
bQ=Fn15778(m,bP,q,d,aA)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c:aI=0
bS= *_i32(a,uint32(l1)+16)
if bS==aI{goto z
}
aJ=aI
A: *_i32(a,uint32(l0)+76)=d
aK=aJ
goto q
i:i= *_i32(a,uint32(b)+8)
j= *_i32(a,uint32(b)+52)
k=0
aQ=m.G0
l=aQ-16
m.G0=l
if h==k{c=k
goto d
}
if i==0{c=k
goto d
}
aR= *_i32(a,uint32(h)+4)
if aR==0{c=k
goto d
}
K= *_i32(a,uint32(h)+16)
L=base.I32_rotl(K,int32(15))
N=K^15104
O=int32(*_u8(a,uint32(i)))
if O!=0{goto B
}
U=L
V=N
C:n=V*9
t=base.I32_rotl(U+n,int32(7))*5
if j==0{w=t
x=n
goto f
}
W=int32(*_u8(a,uint32(j)))
if W==0{w=t
x=n
goto f
}
u=j+1
X=W
Y=t
Z=n
D:v=(Z+X&255)*9
aa=base.I32_rotl(v+Y,int32(7))*5
ab=int32(*_u8(a,uint32(u)))
if ab!=0{u=u+1
X=ab
Y=aa
Z=v
goto D
}
w=aa
x=v
f:y=0
ac=x*9
ad=5
z=base.I32_rotl(w+ac,int32(7))*ad
A=z^ac+base.I32_rotl(z,int32(14))
B=A^z+base.I32_rotl(A,int32(26))
ae=B^A+base.I32_rotl(B,ad)
aS=Fn15170(m,h,i,j,y,ae^B+base.I32_rotl(ae,int32(24)),l+12)
a=m.M
aT= *_i32(a,uint32(l)+12)
if aT==y{c=y
goto d
}
aU= *_i32(a,uint32(aS)+16)
c=aU
d:m.G0=l+16
if c!=0{goto r
}
goto j
B:r=i+1
P=O
Q=L
R=N
E:s=(R+P&255)*9
S=base.I32_rotl(s+Q,int32(7))*5
T=int32(*_u8(a,uint32(r)))
if T!=0{r=r+1
P=T
Q=S
R=s
goto E
}
U=S
V=s
goto C
n:f=32
goto b
l:f=16
goto b
o:f=24
goto b
k:f=12
goto b
m:f=52
goto b
s:aX= *_i32(a,uint32(l0)+64)
ai=Fn15777(m,aX,e,0,l2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l0)+64)
a0= *_i32(a,uint32(b)+8)
a1= *_i32(a,uint32(b)+52)
a2=Fn15772(m,aZ,ai,d,a0,a1,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
aj= *_i32(a,uint32(c)+4)
a4= *_i32(a,uint32(aj)+4)
if a4<=0{goto c
}
ak=0
al=aj
D=ak
am=ak
F:a5= *_i32(a,uint32(l0)+64)
a6= *_i32(a,uint32(al))
E= *_i32(a,uint32(a6+D))
a7= *_i32(a,uint32(E)+8)
a8= *_i32(a,uint32(E)+52)
a9=Fn15772(m,a5,ai,d,a7,a8,E)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
an=am+1
ao= *_i32(a,uint32(c)+4)
bb= *_i32(a,uint32(ao)+4)
if an<bb{al=ao
D=D+4
am=an
goto F
}
goto c
t:if p!=1{aw=p-1
goto u
}
ap= *_i32(a,uint32(l0)+64)
bc= *_i32(a,uint32(b)+8)
bd= *_i32(a,uint32(b)+52)
be=Fn15772(m,ap,e,0,bc,bd,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=Fn15775(m,ap,be,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
aq= *_i32(a,uint32(c)+4)
bi= *_i32(a,uint32(aq)+4)
if bi<=0{goto c
}
ar=0
as=aq
F=ar
at=ar
G:bj= *_i32(a,uint32(l0)+64)
bk= *_i32(a,uint32(as))
G= *_i32(a,uint32(bk+F))
bl= *_i32(a,uint32(G)+8)
bm= *_i32(a,uint32(G)+52)
bn=Fn15772(m,bj,e,0,bl,bm,G)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(l0)+64)
bq=Fn15775(m,bp,bn,d)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
au=at+1
av= *_i32(a,uint32(c)+4)
bs= *_i32(a,uint32(av)+4)
if au<bs{as=av
F=F+4
at=au
goto G
}
goto c
v:az=ax
goto w
x:H=0
aD=aC
aE=J
H:aF= *_i32(a,uint32(l0)+64)
bE= *_i32(a,uint32(aD))
I= *_i32(a,uint32(bE+H))
bF= *_i32(a,uint32(I)+8)
bG= *_i32(a,uint32(I)+52)
bH=Fn15772(m,aF,e,0,bF,bG,I)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn15775(m,aF,bH,q)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aG=aE+1
aH= *_i32(a,uint32(c)+4)
bL= *_i32(a,uint32(aH)+4)
if aG<bL{H=H+4
aD=aH
aE=aG
goto H
}
goto y
z:bT= *_i32(a,uint32(l0)+64)
bU=Fn15775(m,bT,e,d)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aJ=1
goto A
}
func Fn16408(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,W,d,X,Y,Z,aa,z,ab,ac,ad,f,ae,af,ag,ah int32
var A,ai,aj,ak,B,al,am,an,C,p,D,g,q,r,s,h int32
var ao,ap,aq,e,ar,as,at,au,av,aw,ax,ay,az,E,i,F int32
var j,k,aA,aB,aC,G,H,I,J,K,L,l,aD,aE,aF,N int32
var O,P,Q,R,S,t,aG,n,o,aH,T,u,v,aI,aJ,U int32
var aK,aL,aM,aN,aO,aP,aQ,w,aR,V,aS,aT,aU,aV,aW,aX int32
var aY,x,aZ,a0,a1,y,a2,b int32
c=0
W=m.G0
d=W-16
m.G0=d
X= *_i32(a,uint32(l0)+2608)
if X!=0{f=c
goto c
}
Y= *_i32(a,uint32(l0)+12)
Z= *_i32(a,uint32(Y)+116)
aa=int32(*_u8(a,uint32(Z)+40))
if aa&8!=0{f=c
goto c
}
z=0
ab=Fn16383(m,l0,9,z,769,z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{f=c
goto c
}
ad= *_i32(a,uint32(l0)+2020)
f=base.B2i32(ad<770)
c:ae=Fn16615(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto h
}
if l1==0{goto i
}
am= *_i32(a,uint32(l0)+2016)
if l1==0{goto j
}
an= *_i32(a,uint32(l1))
C=an
k:if C<=0{goto l
}
if f!=0{goto m
}
p=65534
n:if am&128!=0{goto o
}
D=p
p:g=1
q=c
r=c
q:s=g-1
h=0
if l1==h{e=h
goto d
}
if s<0{e=h
goto d
}
ao= *_i32(a,uint32(l1))
if ao<=s{e=h
goto d
}
ap= *_i32(a,uint32(l1)+4)
aq= *_i32(a,uint32(ap+s<<2))
e=aq
d:ar=Fn16617(m,l0,e,65537,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto r
}
at= *_i32(a,uint32(l0)+12)
au= *_i32(a,uint32(at)+96)
av=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,e,l2,d+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto s
}
if q!=0{t=1
goto e
}
ax= *_i32(a,uint32(l0)+12)
ay= *_i32(a,uint32(ax)+116)
az= *_i32(a,uint32(ay)+40)
E=e+az&8
i= *_i32(a,uint32(E)+32)
F=0
j= *_i32(a,uint32(E)+36)
k= *_i32(a,uint32(l0)+760)
if j!=k{goto t
}
K=F
u:L=K
v:if L<0{t=F
goto e
}
l= *_i32(a,uint32(l0)+760)
if i!=l{goto w
}
R=0
x:S=R
y:t=base.B2i32(S<=0)
e:aG= *_i32(a,uint32(d)+12)
n=t
o=aG+r
z:if l1==0{goto A
}
aH= *_i32(a,uint32(l1))
T=aH
B:if g<T{goto C
}
D:if n!=0{goto E
}
u=8742308
F:if o==0{v=u
goto f
}
if n!=0{goto G
}
v=u
f:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9129340,2299,8580963)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
U=0
Fn16899(m,l0,80,181,v,U)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b=U
b:m.G0=d+16
return b
a:return 0
h:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9129340,2238,8580963)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
A=0
Fn16899(m,l0,80,191,A,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=c
goto b
i:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9129340,2243,8580963)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
B=0
Fn16899(m,l0,80,786691,B,B)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b=c
goto b
s:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9129340,2277,8580963)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
b=y
goto b
G:if f==0{goto g
}
aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(aL)+96)
aN=m.T0[aM].(func(*base.Module,int32,int32,int32)int32)(m,24111180,l2,d+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto g
}
Fn17928(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn17929(m,9129340,2310,8580963)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
w=0
Fn16899(m,l0,80,786691,w,w)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b=w
goto b
j:C= -1
goto k
l:v=8742308
goto f
m:p=65532
goto n
o:D=p-2
goto p
r:n=q
o=r
goto z
t:aA= *_i32(a,uint32(l0)+12)
aB= *_i32(a,uint32(aA)+116)
aC=int32(*_u8(a,uint32(aB)+40))
if aC&8==0{goto H
}
if j==256{goto I
}
H=j
J:if k==256{goto K
}
I=k
L:if I<H{goto M
}
J=1
N:K=J
goto u
H:if j<k{goto O
}
G=1
P:L=G
goto v
O:G= -1
goto P
I:H=65280
goto J
K:I=65280
goto L
M:J= -1
goto N
w:aD= *_i32(a,uint32(l0)+12)
aE= *_i32(a,uint32(aD)+116)
aF=int32(*_u8(a,uint32(aE)+40))
if aF&8==0{goto Q
}
if i==256{goto R
}
O=i
S:if l==256{goto T
}
P=l
U:if P<O{goto V
}
Q=1
W:R=Q
goto x
Q:if i<l{goto X
}
N=1
Y:S=N
goto y
X:N= -1
goto Y
R:O=65280
goto S
T:P=65280
goto U
V:Q= -1
goto W
A:T= -1
goto B
C:if uint32(o)<uint32(D){g=g+1
q=n
r=o
goto q
}
goto D
E:u=0
goto F
g:V=1
aS=int32(*_u8(a,uint32(l0)+2016))
if aS&128==0{b=V
goto b
}
aT= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(aT)+96)
aV=m.T0[aU].(func(*base.Module,int32,int32,int32)int32)(m,24111244,l2,d+12)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{b=V
goto b
}
Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9129340,2319,8580963)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
x=0
Fn16899(m,l0,80,786691,x,x)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
b=x
goto b
}
func Fn17377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var D,b,c,d,ai,E,aj,ak,al,am,k,an,F,ao,G,ap int32
var H,aq,I,ar,J,as,K,L,at,au,av,l,n,o,p,g int32
var q,aw,ax,ay,N,az,aA,aB,O,aC,r,s,t,P,aD,aE int32
var aF,aG,Q,aH,aI,aJ,aK,aL,R,aM,S,e,T,U,aN,aO int32
var aP,V,W,h,X,u,aQ,v,aR,Y,aS,aT,Z,aU,aV,aa int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,w,x,i,ab,y,a5,z int32
var a6,ac,a7,a8,j,a9,ad,ba,bb,bc,bd,be,bf,bg,bh,bi int32
var ae,af,ag,bm,A,f,B,bj,C,bn,bk,bo,bl,bp,ah,bq int32
D=0
if l3<=D{goto c
}
if 4<=uint32(l3){goto d
}
n=l0
o=l1
p=l2
g=l3
q=D
e:if g&1!=0{goto f
}
az=n
aA=o
aB=p
O=q
aC=g
g:if g==1{S=O
goto b
}
r=az
s=aA
t=aB
P=O
aD=aC
h:aE= *_i32(a,uint32(s))
aF=aE-P
aG= *_i32(a,uint32(t))
*_i32(a,uint32(r))=aF-aG
Q=4
aH= *_i32(a,uint32(s+Q))
aI=base.B2i32(uint32(aF)<uint32(aG))+base.B2i32(uint32(aE)<uint32(P))
aJ=aH-aI
aK= *_i32(a,uint32(t+Q))
*_i32(a,uint32(r+Q))=aJ-aK
aL=base.B2i32(uint32(aJ)<uint32(aK))+base.B2i32(uint32(aH)<uint32(aI))
R=8
aM=aD-2
if aM!=0{r=r+R
s=s+R
t=t+R
P=aL
aD=aM
goto h
}
S=aL
b:e=S
i:if l4==0{goto a
}
T=l3<<2
U=l0+T
if l4<0{goto j
}
a1=l1+T
if e!=0{goto k
}
ae=l4
af=a1
ag=U
l:bm= *_i32(a,uint32(af))
*_i32(a,uint32(ag))=bm
if ae==1{goto a
}
A=0
f=ae
m:B=A+ag
bj=4
C=A+af
bn= *_i32(a,uint32(C+bj))
*_i32(a,uint32(B+bj))=bn
if f==2{goto a
}
bk=8
bo= *_i32(a,uint32(C+bk))
*_i32(a,uint32(B+bk))=bo
if uint32(f)<4{goto a
}
bl=12
bp= *_i32(a,uint32(C+bl))
*_i32(a,uint32(B+bl))=bp
if f==4{goto a
}
ah=16
bq= *_i32(a,uint32(C+ah))
*_i32(a,uint32(B+ah))=bq
if 5<uint32(f){A=A+ah
f=f-4
goto m
}
a:return
c:e=0
goto i
d:b=l0
c=l1
d=l2
ai=l3
E=D
n:aj= *_i32(a,uint32(c))
ak=aj-E
al= *_i32(a,uint32(d))
*_i32(a,uint32(b))=ak-al
if uint32(aj)<uint32(E){goto o
}
am=0
p:k=4
an= *_i32(a,uint32(c+k))
F=am-base.B2i32(uint32(ak)<uint32(al))+an
ao= *_i32(a,uint32(d+k))
*_i32(a,uint32(b+4))=F-ao
G=8
ap= *_i32(a,uint32(c+G))
H=ap-base.B2i32(uint32(F)<uint32(ao))-base.B2i32(uint32(an)<uint32(F))
aq= *_i32(a,uint32(d+G))
*_i32(a,uint32(b+G))=H-aq
I=12
ar= *_i32(a,uint32(c+I))
J=ar-base.B2i32(uint32(H)<uint32(aq))-base.B2i32(uint32(ap)<uint32(H))
as= *_i32(a,uint32(d+I))
*_i32(a,uint32(b+I))=J-as
K=base.B2i32(uint32(J)<uint32(as))+base.B2i32(uint32(ar)<uint32(J))
L=16
at=b+L
au=d+L
av=c+L
l=ai-k
if uint32(k)<=uint32(l){b=at
c=av
d=au
ai=l
E=K
goto n
}
if l==0{S=K
goto b
}
n=at
o=av
p=au
g=l
q=K
goto e
o:am= -1
goto p
f:aw= *_i32(a,uint32(o))
ax=aw-q
ay= *_i32(a,uint32(p))
*_i32(a,uint32(n))=ax-ay
N=4
az=n+N
aA=o+N
aB=p+N
O=base.B2i32(uint32(ax)<uint32(ay))+base.B2i32(uint32(aw)<uint32(q))
aC=g-1
goto g
j:aN= *_i32(a,uint32(l2+T))
*_i32(a,uint32(U))=0-(e+aN)
if aN!=0{goto q
}
aO=e
r:if l4== -1{goto a
}
aP=l3<<2
V=l0
W=l2
h=l4
X=aO
s:u=V+aP
aQ=4
v=W+aP
aR= *_i32(a,uint32(v+aQ))
*_i32(a,uint32(u+aQ))=0-(X+aR)
if aR!=0{goto t
}
Y=X
u:if h== -2{goto a
}
aS=8
aT= *_i32(a,uint32(v+aS))
*_i32(a,uint32(u+aS))=0-(Y+aT)
if aT!=0{goto v
}
Z=Y
w:if 4294967292<uint32(h){goto a
}
aU=12
aV= *_i32(a,uint32(v+aU))
*_i32(a,uint32(u+aU))=0-(Z+aV)
if aV!=0{goto x
}
aa=Z
y:if h== -4{goto a
}
aW=16
aX= *_i32(a,uint32(v+aW))
*_i32(a,uint32(u+aW))=0-(aa+aX)
if aX!=0{goto z
}
aY=aa
A:aZ=16
a0=h+4
if a0!= -1{V=V+aZ
W=W+aZ
h=a0
X=aY
goto s
}
goto a
q:aO=1
goto r
t:Y=1
goto u
v:Z=1
goto w
x:aa=1
goto y
z:aY=1
goto A
k:a2= *_i32(a,uint32(a1))
*_i32(a,uint32(U))=a2-e
if a2!=0{goto B
}
a3=e
C:if l4<2{goto a
}
a4=l3<<2
w=l0
x=l1
i=l4+4
ab=a3
D:y=w+a4
a5=4
z=x+a4
a6= *_i32(a,uint32(z+a5))
*_i32(a,uint32(y+a5))=a6-ab
if a6!=0{goto E
}
ac=ab
F:if i==6{goto a
}
a7=8
a8= *_i32(a,uint32(z+a7))
*_i32(a,uint32(y+a7))=a8-ac
if a8!=0{goto G
}
j=ac
H:a9=4
ad=i-a9
if uint32(ad)<uint32(a9){goto a
}
ba=12
bb= *_i32(a,uint32(z+ba))
*_i32(a,uint32(y+ba))=bb-j
if bb!=0{goto I
}
bc=j
J:if i==8{goto K
}
if bc!=0{goto L
}
bh=l3<<2
bi=16
ae=i-8
af=x+bh+bi
ag=w+bh+bi
goto l
B:a3=0
goto C
E:ac=0
goto F
G:j=0
goto H
I:bc=0
goto J
K:return
L:bd=16
be= *_i32(a,uint32(z+bd))
*_i32(a,uint32(y+bd))=be-j
if be!=0{goto M
}
bf=j
N:bg=16
if ad<6{goto a
}
w=w+bg
x=x+bg
i=ad
ab=bf
goto D
M:bf=0
goto N
}
func Fn17393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a5,d,a6,a7,a8,s,a9,f,g,ba,F,bb,bc,bd,be,bf int32
var G,an,ao,ap,H,bg,aq,ar,bh,I,bi,J,K,as,bj,bk int32
var bl,bm,t,bn,L,at,h,bo,e,i,bp,N,bq,br,bs,bt int32
var bu,bv,bw,bx,O,u,P,v,by,bz,bA,bB,w,Q,bC,bD int32
var bE,bF,bG,bH,bI,bJ,j,k,l,bK,x,au,av,aw,bL,bM int32
var bN,R,ax,ay,az,aA,y,bO,S,aB,bP,bQ,z,T,U,V int32
var W,aC,aD,bR,bS,X,bT,aE,aF,bU,b,c,aG,bV,bW,bX int32
var bY,bZ,b0,aH,aI,b1,b2,A,aJ,aK,b3,b4,aL,aM,b5,b6 int32
var b7,b8,b9,ca,n,o,cb,cc,cd,ce,cf,cg,p,q,r,ch int32
var B,aN,aO,aP,ci,cj,ck,Y,aQ,aR,aS,aT,C,cl,Z,aU int32
var cm,cn,D,aa,ab,ac,ad,aV,aW,co int32
var cp,ae,cq,dD,cr,dE,af,cs,dF,ct,dG,cu,aX,cv,E,cw int64
var dH,cx,aY,cy,dI,cz,dJ,ag,cA,dK,cB,dL,cC,cD,aZ,cE int64
var ah,cF,dM,dN,cG,dO,dP,ai,cH,dQ,dR,cI,dS,dT,cJ,a0 int64
var a1,a2,dU,dV,cK,a3,cL,dW,dX,cM,dY,cN,dZ,cO,cP,a4 int64
var cQ,cR,d0,d1,cS,d2,d3,aj,cT,d4,d5,cU,d6,d7,cV,cW int64
var cX,cY,d8,d9,cZ,c0,c1,ea,eb,c2,ec,ed,ak,c3,ee,ef int64
var c4,eg,eh,c5,c6,c7,c8,c9,da,db,dc,dd,de,df,dg,dh int64
var di,dj,dk,dl,dm,dn,do,ei,ej,dp,ek,el,al,dq,em,en int64
var dr,eo,ep,ds,dt,du,dv,eq,er,dw,dx,dy,es,et,dz,eu int64
var ev,am,dA,ew,ex,dB,ey,ez,dC int64
a5=0
*_i32(a,uint32(l0))=a5
*_i32(a,uint32(l0+l2<<3-4))=a5
d=l2<<1
if l2<2{goto d
}
a6=4
a7=l0+a6
a8=l1+a6
s=l2-1
a9= *_i32(a,uint32(l1))
cp=0
if s<=0{goto g
}
if 4<=uint32(s){goto h
}
an=a7
ao=a8
ap=s
cv=cp
i:E=base.I64_extend_i32_u(a9)
H=0
cw=cv
bg=ap
j:dH=int64(*_u32(a,uint32(ao+H)))
cx=dH*E+cw
*_u32(a,uint32(an+H))=uint32(cx)
aq=H+4
aY=int64(uint64(cx)>>32)
ar=bg-1
if ar!=0{H=aq
cw=aY
bg=ar
goto j
}
if uint32(ap)<4{aZ=aY
goto e
}
bh=0
I=bh
bi=bh
cy=aY
k:J=I+(an+aq)
K=I+(ao+aq)
dI=int64(*_u32(a,uint32(K)))
cz=dI*E+cy
*_u32(a,uint32(J))=uint32(cz)
as=4
dJ=int64(*_u32(a,uint32(K+as)))
ag=32
cA=dJ*E+int64(uint64(cz)>>(uint(ag)%64))
*_u32(a,uint32(J+as))=uint32(cA)
bj=8
dK=int64(*_u32(a,uint32(K+bj)))
cB=dK*E+int64(uint64(cA)>>(uint(ag)%64))
*_u32(a,uint32(J+bj))=uint32(cB)
bk=12
dL=int64(*_u32(a,uint32(K+bk)))
cC=dL*E+int64(uint64(cB)>>(uint(ag)%64))
*_u32(a,uint32(J+bk))=uint32(cC)
cD=int64(uint64(cC)>>(uint(ag)%64))
bl=bi+as
if ar!=bl{I=I+16
bi=bl
cy=cD
goto k
}
aZ=cD
e:bm=base.I32_wrap_i64(aZ)
l: *_i32(a,uint32(l0+l2<<2))=bm
if l2==2{goto d
}
t=l1+8
bn=s
L=l0+12
at=l2<<2+l0+4
m:h=bn-1
bo= *_i32(a,uint32(t-4))
cE=0
if h<=0{goto n
}
if 4<=uint32(h){goto o
}
u=L
P=t
v=h
a1=cE
p:a2=base.I64_extend_i32_u(bo)
if v&1!=0{goto q
}
bz=u
bA=P
a3=a1
bB=v
r:if v==1{a4=a3
goto f
}
w=bz
Q=bA
cL=a3
bC=bB
s:dW=int64(*_u32(a,uint32(w)))
dX=int64(*_u32(a,uint32(Q)))
cM=cL+dW+dX*a2
*_u32(a,uint32(w))=uint32(cM)
bD=4
bE=w+bD
dY=int64(*_u32(a,uint32(bE)))
cN=32
dZ=int64(*_u32(a,uint32(Q+bD)))
cO=dY+int64(uint64(cM)>>(uint(cN)%64))+dZ*a2
*_u32(a,uint32(bE))=uint32(cO)
cP=int64(uint64(cO)>>(uint(cN)%64))
bF=8
bG=bC-2
if bG!=0{w=w+bF
Q=Q+bF
cL=cP
bC=bG
goto s
}
a4=cP
f:bH=base.I32_wrap_i64(a4)
t: *_i32(a,uint32(at))=bH
bI=4
if 1<uint32(h){t=t+bI
bn=h
L=L+8
at=at+bI
goto m
}
d:cQ=0
bJ=0
if d<=bJ{goto a
}
if 4<=uint32(d){goto u
}
ax=l0
ay=l0
az=l0
aA=d
cX=cQ
v:cY=cX
y=bJ
bO=aA
w:d8=int64(*_u32(a,uint32(az+y)))
d9=int64(*_u32(a,uint32(ay+y)))
cZ=d8+(cY+d9)
*_u32(a,uint32(ax+y))=uint32(cZ)
c0=int64(uint64(cZ)>>32)
S=y+4
aB=bO-1
if aB!=0{cY=c0
y=S
bO=aB
goto w
}
if uint32(aA)<4{goto a
}
bP=0
bQ=bP
c1=c0
z=bP
x:T=z+(ax+S)
U=z+(az+S)
ea=int64(*_u32(a,uint32(U)))
V=z+(ay+S)
eb=int64(*_u32(a,uint32(V)))
c2=ea+(c1+eb)
*_u32(a,uint32(T))=uint32(c2)
W=4
ec=int64(*_u32(a,uint32(U+W)))
ed=int64(*_u32(a,uint32(V+W)))
ak=32
c3=ec+(ed+int64(uint64(c2)>>(uint(ak)%64)))
*_u32(a,uint32(T+W))=uint32(c3)
aC=8
ee=int64(*_u32(a,uint32(U+aC)))
ef=int64(*_u32(a,uint32(V+aC)))
c4=ee+(ef+int64(uint64(c3)>>(uint(ak)%64)))
*_u32(a,uint32(T+aC))=uint32(c4)
aD=12
eg=int64(*_u32(a,uint32(U+aD)))
eh=int64(*_u32(a,uint32(V+aD)))
c5=eg+(eh+int64(uint64(c4)>>(uint(ak)%64)))
*_u32(a,uint32(T+aD))=uint32(c5)
bR=bQ+W
if aB!=bR{bQ=bR
c1=int64(uint64(c5)>>(uint(ak)%64))
z=z+16
goto x
}
a:if l2<=0{goto b
}
if 4<=uint32(l2){goto y
}
A=l2
aJ=l3
aK=l1
z:b3=A&3
if b3==0{goto A
}
b4=b3
aL=aJ
aM=aK
B:di=int64(*_u32(a,uint32(aM)))
*_i64(a,uint32(aL))=di*di
b5=aL+8
b6=aM+4
b7=b4-1
if b7!=0{b4=b7
aL=b5
aM=b6
goto B
}
b8=b5
b9=b6
ca=A& -4
C:if uint32(A)<4{goto b
}
n=b8
o=b9
cb=ca
D:dj=int64(*_u32(a,uint32(o)))
*_i64(a,uint32(n))=dj*dj
cc=8
cd=4
dk=int64(*_u32(a,uint32(o+cd)))
*_i64(a,uint32(n+cc))=dk*dk
ce=16
dl=int64(*_u32(a,uint32(o+cc)))
*_i64(a,uint32(n+ce))=dl*dl
dm=int64(*_u32(a,uint32(o+12)))
*_i64(a,uint32(n+24))=dm*dm
cf=cb-cd
if cf!=0{n=n+32
o=o+ce
cb=cf
goto D
}
b:dn=0
cg=0
if d<=cg{goto c
}
if 4<=uint32(d){goto E
}
aQ=l0
aR=l0
aS=l3
aT=d
du=dn
F:dv=du
C=cg
cl=aT
G:eq=int64(*_u32(a,uint32(aS+C)))
er=int64(*_u32(a,uint32(aR+C)))
dw=eq+(dv+er)
*_u32(a,uint32(aQ+C))=uint32(dw)
dx=int64(uint64(dw)>>32)
Z=C+4
aU=cl-1
if aU!=0{dv=dx
C=Z
cl=aU
goto G
}
if uint32(aT)<4{goto c
}
cm=0
cn=cm
dy=dx
D=cm
H:aa=D+(aQ+Z)
ab=D+(aS+Z)
es=int64(*_u32(a,uint32(ab)))
ac=D+(aR+Z)
et=int64(*_u32(a,uint32(ac)))
dz=es+(dy+et)
*_u32(a,uint32(aa))=uint32(dz)
ad=4
eu=int64(*_u32(a,uint32(ab+ad)))
ev=int64(*_u32(a,uint32(ac+ad)))
am=32
dA=eu+(ev+int64(uint64(dz)>>(uint(am)%64)))
*_u32(a,uint32(aa+ad))=uint32(dA)
aV=8
ew=int64(*_u32(a,uint32(ab+aV)))
ex=int64(*_u32(a,uint32(ac+aV)))
dB=ew+(ex+int64(uint64(dA)>>(uint(am)%64)))
*_u32(a,uint32(aa+aV))=uint32(dB)
aW=12
ey=int64(*_u32(a,uint32(ab+aW)))
ez=int64(*_u32(a,uint32(ac+aW)))
dC=ey+(ez+int64(uint64(dB)>>(uint(am)%64)))
*_u32(a,uint32(aa+aW))=uint32(dC)
co=cn+ad
if aU!=co{cn=co
dy=int64(uint64(dC)>>(uint(am)%64))
D=D+16
goto H
}
c:return
g:bm=0
goto l
h:ae=base.I64_extend_i32_u(a9)
f=a7
g=a8
ba=s
cq=cp
I:dD=int64(*_u32(a,uint32(g)))
cr=dD*ae+cq
*_u32(a,uint32(f))=uint32(cr)
F=4
dE=int64(*_u32(a,uint32(g+F)))
af=32
cs=dE*ae+int64(uint64(cr)>>(uint(af)%64))
*_u32(a,uint32(f+F))=uint32(cs)
bb=8
dF=int64(*_u32(a,uint32(g+bb)))
ct=dF*ae+int64(uint64(cs)>>(uint(af)%64))
*_u32(a,uint32(f+bb))=uint32(ct)
bc=12
dG=int64(*_u32(a,uint32(g+bc)))
cu=dG*ae+int64(uint64(ct)>>(uint(af)%64))
*_u32(a,uint32(f+bc))=uint32(cu)
aX=int64(uint64(cu)>>(uint(af)%64))
bd=16
be=f+bd
bf=g+bd
G=ba-F
if uint32(F)<=uint32(G){f=be
g=bf
ba=G
cq=aX
goto I
}
if G==0{aZ=aX
goto e
}
an=be
ao=bf
ap=G
cv=aX
goto i
n:bH=0
goto t
o:ah=base.I64_extend_i32_u(bo)
e=L
i=t
bp=h
cF=cE
J:dM=int64(*_u32(a,uint32(e)))
dN=int64(*_u32(a,uint32(i)))
cG=cF+dM+dN*ah
*_u32(a,uint32(e))=uint32(cG)
N=4
bq=e+N
dO=int64(*_u32(a,uint32(bq)))
dP=int64(*_u32(a,uint32(i+N)))
ai=32
cH=dO+dP*ah+int64(uint64(cG)>>(uint(ai)%64))
*_u32(a,uint32(bq))=uint32(cH)
br=8
bs=e+br
dQ=int64(*_u32(a,uint32(bs)))
dR=int64(*_u32(a,uint32(i+br)))
cI=dQ+dR*ah+int64(uint64(cH)>>(uint(ai)%64))
*_u32(a,uint32(bs))=uint32(cI)
bt=12
bu=e+bt
dS=int64(*_u32(a,uint32(bu)))
dT=int64(*_u32(a,uint32(i+bt)))
cJ=dS+dT*ah+int64(uint64(cI)>>(uint(ai)%64))
*_u32(a,uint32(bu))=uint32(cJ)
a0=int64(uint64(cJ)>>(uint(ai)%64))
bv=16
bw=e+bv
bx=i+bv
O=bp-N
if uint32(N)<=uint32(O){e=bw
i=bx
bp=O
cF=a0
goto J
}
if O==0{a4=a0
goto f
}
u=bw
P=bx
v=O
a1=a0
goto p
q:dU=int64(*_u32(a,uint32(u)))
dV=int64(*_u32(a,uint32(P)))
cK=a1+dU+dV*a2
*_u32(a,uint32(u))=uint32(cK)
by=4
bz=u+by
bA=P+by
a3=int64(uint64(cK)>>32)
bB=v-1
goto r
u:j=l0
k=l0
l=l0
bK=d
cR=cQ
K:d0=int64(*_u32(a,uint32(l)))
d1=int64(*_u32(a,uint32(k)))
cS=d0+(cR+d1)
*_u32(a,uint32(j))=uint32(cS)
x=4
d2=int64(*_u32(a,uint32(l+x)))
d3=int64(*_u32(a,uint32(k+x)))
aj=32
cT=d2+d3+int64(uint64(cS)>>(uint(aj)%64))
*_u32(a,uint32(j+x))=uint32(cT)
au=8
d4=int64(*_u32(a,uint32(l+au)))
d5=int64(*_u32(a,uint32(k+au)))
cU=d4+d5+int64(uint64(cT)>>(uint(aj)%64))
*_u32(a,uint32(j+au))=uint32(cU)
av=12
d6=int64(*_u32(a,uint32(l+av)))
d7=int64(*_u32(a,uint32(k+av)))
cV=d6+d7+int64(uint64(cU)>>(uint(aj)%64))
*_u32(a,uint32(j+av))=uint32(cV)
cW=int64(uint64(cV)>>(uint(aj)%64))
aw=16
bL=j+aw
bM=l+aw
bN=k+aw
R=bK-x
if uint32(x)<=uint32(R){j=bL
k=bN
l=bM
bK=R
cR=cW
goto K
}
if R==0{goto a
}
ax=bL
ay=bN
az=bM
aA=R
cX=cW
goto v
y:bS=4
X=l2-bS
if X&bS==0{goto L
}
bT=l2
aE=l3
aF=l1
M:if 4<=uint32(X){goto N
}
aI=X
b1=aE
b2=aF
O:if aI==0{goto b
}
A=aI
aJ=b1
aK=b2
goto z
L:c6=int64(*_u32(a,uint32(l1)))
*_i64(a,uint32(l3))=c6*c6
c7=int64(*_u32(a,uint32(l1)+4))
*_i64(a,uint32(l3)+8)=c7*c7
c8=int64(*_u32(a,uint32(l1)+8))
*_i64(a,uint32(l3)+16)=c8*c8
c9=int64(*_u32(a,uint32(l1)+12))
*_i64(a,uint32(l3)+24)=c9*c9
bT=X
aE=l3+32
aF=l1+16
goto M
N:bU=bT
b=aE
c=aF
P:da=int64(*_u32(a,uint32(c)))
*_i64(a,uint32(b))=da*da
aG=8
bV=4
db=int64(*_u32(a,uint32(c+bV)))
*_i64(a,uint32(b+aG))=db*db
bW=16
dc=int64(*_u32(a,uint32(c+aG)))
*_i64(a,uint32(b+bW))=dc*dc
bX=24
dd=int64(*_u32(a,uint32(c+12)))
*_i64(a,uint32(b+bX))=dd*dd
bY=32
de=int64(*_u32(a,uint32(c+bW)))
*_i64(a,uint32(b+bY))=de*de
df=int64(*_u32(a,uint32(c+20)))
*_i64(a,uint32(b+40))=df*df
dg=int64(*_u32(a,uint32(c+bX)))
*_i64(a,uint32(b+48))=dg*dg
dh=int64(*_u32(a,uint32(c+28)))
*_i64(a,uint32(b+56))=dh*dh
bZ=b- -64
b0=c+bY
aH=bU-aG
if uint32(bV)<=uint32(aH){bU=aH
b=bZ
c=b0
goto P
}
aI=aH
b1=bZ
b2=b0
goto O
A:b8=aJ
b9=aK
ca=A
goto C
E:p=l0
q=l0
r=l3
ch=d
do=dn
Q:ei=int64(*_u32(a,uint32(r)))
ej=int64(*_u32(a,uint32(q)))
dp=ei+(do+ej)
*_u32(a,uint32(p))=uint32(dp)
B=4
ek=int64(*_u32(a,uint32(r+B)))
el=int64(*_u32(a,uint32(q+B)))
al=32
dq=ek+el+int64(uint64(dp)>>(uint(al)%64))
*_u32(a,uint32(p+B))=uint32(dq)
aN=8
em=int64(*_u32(a,uint32(r+aN)))
en=int64(*_u32(a,uint32(q+aN)))
dr=em+en+int64(uint64(dq)>>(uint(al)%64))
*_u32(a,uint32(p+aN))=uint32(dr)
aO=12
eo=int64(*_u32(a,uint32(r+aO)))
ep=int64(*_u32(a,uint32(q+aO)))
ds=eo+ep+int64(uint64(dr)>>(uint(al)%64))
*_u32(a,uint32(p+aO))=uint32(ds)
dt=int64(uint64(ds)>>(uint(al)%64))
aP=16
ci=p+aP
cj=r+aP
ck=q+aP
Y=ch-B
if uint32(B)<=uint32(Y){p=ci
q=ck
r=cj
ch=Y
do=dt
goto Q
}
if Y==0{goto c
}
aQ=ci
aR=ck
aS=cj
aT=Y
du=dt
goto F
}
func Fn18397(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,b,q,r,s,t,u,v,j,w,k,x,y,i,g,f int32
var h,c,d,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,e,X,Y,l,Z,n int32
var o,aa,ab,ac,ad,ae int32
p= *_i32(a,uint32(l1)+8)
b=Fn18827(m,64,9132003,34)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=0{goto g
}
h:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9132003,59,8775587)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn17930(m,6,524294,j,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
i: *_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+12)=l2
k=Fn18744(m,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+4)=k
if k!=0{goto j
}
k:n= *_i32(a,uint32(b)+16)
o=1
*_i32(a,uint32(b)+16)=n-o
if n<=o{goto l
}
e:return 0
a:return 0
g: *_i32(a,uint32(b)+16)=1
r=Fn18966(m,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto i
}
Fn18829(m,b,9132003,42)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
j:y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=y
i=0
g=i
f=i
h=i
c=p
d=0
c:z= *_i32(a,uint32(c))
switch z{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8:goto u
case 9:goto v
case 10:goto w
case 11:goto x
default:e=d
}
b:c=c+8
d=e
goto c
m:if f+d!=4{goto d
}
if h&-3!=0{goto d
}
if g&-3!=0{goto d
}
return b
f:e=1
goto b
x:V= *_i32(a,uint32(b)+60)
if V!=0{e=d
goto b
}
W= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+60)=W
goto f
u:T= *_i32(a,uint32(b)+48)
if T!=0{e=d
goto b
}
U= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+48)=U
g=g+1
c=c+8
goto c
t:R= *_i32(a,uint32(b)+44)
if R!=0{e=d
goto b
}
S= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=S
g=g+1
c=c+8
goto c
w:P= *_i32(a,uint32(b)+56)
if P!=0{e=d
goto b
}
Q= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+56)=Q
h=h+1
c=c+8
goto c
v:N= *_i32(a,uint32(b)+52)
if N!=0{e=d
goto b
}
O= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+52)=O
h=h+1
c=c+8
goto c
s:K= *_i32(a,uint32(b)+40)
if K!=0{e=d
goto b
}
L= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+40)=L
c=c+8
goto c
r:I= *_i32(a,uint32(b)+36)
if I!=0{e=d
goto b
}
J= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+36)=J
f=f+1
c=c+8
goto c
p:G= *_i32(a,uint32(b)+32)
if G!=0{e=d
goto b
}
H= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+32)=H
goto f
q:E= *_i32(a,uint32(b)+28)
if E!=0{e=d
goto b
}
F= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+28)=F
c=c+8
goto c
o:C= *_i32(a,uint32(b)+24)
if C!=0{e=d
goto b
}
D= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+24)=D
f=f+1
c=c+8
goto c
n:A= *_i32(a,uint32(b)+20)
if A!=0{e=d
goto b
}
B= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+20)=B
f=f+1
c=c+8
goto c
d:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9132003,150,8775587)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=0
Fn17930(m,6,193,l,l)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto k
l:aa= *_i32(a,uint32(b)+4)
Fn18829(m,aa,9132003,170)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+12)
Fn18963(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn18829(m,b,9132003,173)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto e
goto e
}
func Fn18772(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,J,b,K,L,A,N,f,O,P,Q,R,S,c,i,d int32
var B,C,T,o,U,D,V,j,r,s,t,u,v,E,F,W int32
var w,G,X,H,Y,Z,k,aa,ab,ac,ad,ae,x,af,l,ag int32
var h,p,ah,y,ai,aj,ak,al,z,I,n,am,q int32
var e int64
g=0
J=m.G0
b=J-112
m.G0=b
if l0==g{goto g
}
f=Fn18840(m,l1,9125129,325)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if f==0{q=g
goto c
}
P= *_i32(a,uint32(l0)+8)
Q= *_i32(a,uint32(P))
if Q==1{goto h
}
Fn18829(m,f,9125129,329)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q=g
c:m.G0=b+112
return q
g:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9125129,321,8590843)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
A=0
Fn17930(m,15,786690,A,A)
a=m.M
N=m.ExcPending
if N==0{q=g
goto c
}
a:return 0
b:Fn18829(m,f,9125129,388)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
q=n
goto c
i:c=b+48
i=g
d=f
j:B=58
C=Fn37989(m,d,B)
a=m.M
T=int32(*_u8(a,uint32(C)))
if T==B{goto k
}
o=0
l:if o==0{goto m
}
D=0
*_u8(a,uint32(o))=uint8(D)
V=int32(*_u8(a,uint32(d)))
if V==D{goto n
}
j=o+1
o:e=0
*_i64(a,uint32(c)+56)=e
*_i64(a,uint32(c)+48)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
*_i32(a,uint32(b)+44)=c
r=64
*_i32(a,uint32(b)+40)=r
s=Fn37997(m,d)
a=m.M
if uint32(r)<=uint32(s){goto p
}
t=s
q:if s==0{goto e
}
u=d
v=c
E=t
r:F=int32(*_u8(a,uint32(u)))
if F==0{goto e
}
W=F&223
*_u8(a,uint32(v))=uint8(W)
w=1
G=E-w
if G!=0{u=u+w
v=v+w
E=G
goto r
}
e: *_i32(a,uint32(b)+36)=t
X= *_i32(a,uint32(l0)+4)
H=Fn18760(m,X,b+36)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if H!=0{goto s
}
k=0
t:if i==0{goto u
}
if k==0{l=i
goto d
}
if k==i{l=i
goto d
}
Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9125129,359,8590843)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+20)=k
*_i32(a,uint32(b)+16)=d
Fn17930(m,15,118,9559324,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
v:n=0
goto b
h:R=int32(*_u8(a,uint32(f)))
if R!=0{goto i
}
n=g
goto b
w:if uint32(j)<=uint32(f){goto x
}
h=l
p=f
y:ah=Fn37997(m,p)
a=m.M
y=Fn18767(m,l0,h,p)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if h==0{goto z
}
if h==y{z=h
goto f
}
Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9125129,378,8590843)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+4)=h
*_i32(a,uint32(b))=y
Fn17930(m,15,786691,9100050,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto v
d:ag=int32(*_u8(a,uint32(j)))
if ag!=0{i=l
d=j
goto j
}
goto w
n:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9125129,349,8590843)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
x=0
Fn17930(m,15,117,x,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
n=x
goto b
k:o=C
goto l
m:U=Fn37997(m,d)
a=m.M
j=U+d
goto o
p:t=r
goto q
s:Z= *_i32(a,uint32(H))
k=Z
goto t
u:l=k
goto d
x:n=l
goto b
A:n=z
goto b
f:I=p+ah+1
if uint32(I)<uint32(j){h=z
p=I
goto y
}
goto A
z:z=y
goto f
}
func Fn18780(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var k,cU,b,am,an,ao,cV,a8,cW,ap,E,a9,ba,bb,aq,bc int32
var bd,ar,as,be,bf,at,au,bg,av,aw,bh,ax,ay,bi,bj,bk int32
var bl,bm,bn,bo,bp,cX,az,bq,br,aA,bs,aB,aC,bt,aD,aE int32
var bu,aF,aG,bv,bw,n,e,bx,q,cY,aH,aI,by,cZ,bz,d int32
var c0,c1,c2,bA,c3,c4,bB,bC,aJ,F,c5,r,bD,bE,bF,c6 int32
var c7,aK,aL,bG,bH,bI,bJ,bK,G,H,c8,c9,da,db,bL,dc int32
var bM,dd,g,de,df,s,bN,dg,bO,I,t,bP,dh,bQ,di,h int32
var u,dj,v,dk,aM,dl,dm,dn,do,J,dp,dq,bR,K,bS,dr int32
var ds,dt,L,du,bT,dv,bU,dw,bV,dx,dy,aN,dz,i,dA,N int32
var aO,dB,O,bW,aP,bX,bY,P,aQ,bZ,dC,Q,b0,dD,R,aR int32
var b1,b2,b3,dE,S,w,b4,dF,j,dG,T,aS,dH,U,b5,aT int32
var b6,b7,V,aU,b8,dI,W,b9,dJ,X,aV,ca,cb,cc,dK,Y int32
var x,aW,dL,c,cd,ce,Z,aa,dM,dN,o,p,f,aX,cf,aY int32
var cg,y,z,ch,ci,aZ,cj,ck,a0,cl,cm,cn,co,cp,ab,dO int32
var cq,a1,cr,a2,cs,a3,ct,cu,cv,cw,cx,ac,cy,dP,ad,cz int32
var cA,a4,a5,ae,cB,cC,dQ,af,cD,cE,dR,ag,cF,cG,cH,cI int32
var A,cJ,dS,ah,cK,a6,a7,ai,cL,cM,dT,aj,cN,cO,dU,ak int32
var cP,cQ,cR,l,cS,dV,dW,B,C,D,dX,dY,al int32
var dZ,d0,d1,d2,d3,d4,cT,d5,d6 int64
k=0
cU=m.G0
b=cU-144
m.G0=b
if l0==k{al=k
goto h
}
am=0
an= *_i32(a,uint32(l1)+4)
ao=an-1
cV=int32(*_u8(a,uint32(l1)+16))
if cV&4!=0{goto q
}
if an==0{goto r
}
cX= *_i32(a,uint32(l1))
az= *_i32(a,uint32(cX+ao<<2))
bq=0
br=16
aA=int32(uint32(az)>>(uint(br)%32))
if aA!=0{goto s
}
bs=bq
t:if aA!=0{goto u
}
aB=az
v:aC=int32(uint32(aB)>>8)
if aC!=0{goto w
}
bt=0
x:if aC!=0{goto y
}
aD=aB
z:aE=int32(uint32(aD)>>4)
if aE!=0{goto A
}
bu=0
B:if aE!=0{goto C
}
aF=aD
D:aG=int32(uint32(aF)>>2)
if aG!=0{goto E
}
bv=0
F:if aG!=0{goto G
}
bw=aF
H:n=ao<<5|base.B2i32(az!=bq)|bs|bt|bu|bv+base.B2i32(1<uint32(bw))
m:if n==0{al=k
goto h
}
e=base.I32_div_s(n+7,int32(8))
bx=e*3+4
q=Fn18827(m,bx,9132125,206)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if q==0{al=k
goto h
}
*_i32(a,uint32(q))= -1
aH=q+4
aI=aH+e
by=aI+e
if e<0{goto I
}
cZ=Fn17320(m,l2,by,e,0,1)
a=m.M
bz=cZ
J:if bz<0{B=k
goto c
}
d=Fn17308(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if d==0{goto i
}
c1=Fn17317(m,l3,l4,d)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
if c1==0{goto i
}
bA=l4<<3-n
if 0<bA{goto K
}
L:if l1!=0{goto M
}
bB=0
N:if bB==0{goto O
}
aJ= *_i32(a,uint32(d)+12)
if aJ!=0{goto P
}
F=1
Q:c5= *_i32(a,uint32(l1)+12)
if aJ!=c5{G=F
goto d
}
r= *_i32(a,uint32(d)+4)
bD= *_i32(a,uint32(l1)+4)
if bD<r{G=F
goto d
}
if aJ!=0{goto R
}
bE= -1
S:if r<bD{goto n
}
if r<=0{goto T
}
bF=r<<2-4
c6= *_i32(a,uint32(d))
c7= *_i32(a,uint32(l1))
aK=bF+c6
aL=c7+bF
bG=r+1
U:bH= *_i32(a,uint32(aK))
bI= *_i32(a,uint32(aL))
if uint32(bI)<uint32(bH){G=F
goto d
}
if uint32(bH)<uint32(bI){goto n
}
bJ=4
bK=bG-1
if 2<=bK{aK=aK-bJ
aL=aL-bJ
bG=bK
goto U
}
H=0
j:if H<0{goto o
}
c8=Fn17349(m,d,d,l1)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
if c8!=0{goto o
}
i:Fn17307(m,d)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
B=k
c:C=0
D=B
e:Fn18402(m,D)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn18831(m,q,bx,9132125,238)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
al=C
h:m.G0=b+144
return al
q:a8= *_i32(a,uint32(l1)+8)
if 0<a8{goto V
}
bo=am
W:if an!=0{goto X
}
bp=0
Y:n=bp
goto m
V:cW= *_i32(a,uint32(l1))
ap=cW
E=ao
a9=am
ba=a8
bb=am
Z:if E!=0{goto aa
}
aq= -1
ab:bc=0
bd=16
ar= *_i32(a,uint32(ap))
as=int32(uint32(ar)>>(uint(bd)%32))
if as!=0{goto ac
}
be=bc
ad:bf=0
if as!=0{goto ae
}
at=ar
af:au=int32(uint32(at)>>8)
if au!=0{goto ag
}
bg=bf
ah:if au!=0{goto ai
}
av=at
aj:aw=int32(uint32(av)>>4)
if aw!=0{goto ak
}
bh=0
al:if aw!=0{goto am
}
ax=av
an:ay=int32(uint32(ax)>>2)
if ay!=0{goto ao
}
bi=0
ap:if ay!=0{goto aq
}
bj=ax
ar:if E!=0{goto as
}
bk=be|base.B2i32(ar!=bf)|bg|bh|bi+base.B2i32(1<uint32(bj))
at:bl=(aq^-1)&32+a9+bk
bm=1
bn=ba-bm
if bn!=0{ap=ap+4
E=E-bm
a9=bl
ba=bn
bb=aq
goto Z
}
bo=bl
goto W
aa:aq=bb
goto ab
ac:be=bd
goto ad
ae:at=as
goto af
ag:bg=8
goto ah
ai:av=au
goto aj
ak:bh=4
goto al
am:ax=aw
goto an
ao:bi=2
goto ap
aq:bj=ay
goto ar
as:bk=bc
goto at
X:bp=bo
goto Y
r:n=0
goto m
s:bs=br
goto t
u:aB=aA
goto v
w:bt=8
goto x
y:aD=aC
goto z
A:bu=4
goto B
C:aF=aE
goto D
E:bv=2
goto F
G:bw=aG
goto H
a:return 0
I:bz= -1
goto J
o:if e<0{goto au
}
db=Fn17320(m,d,aI,e,0,1)
a=m.M
bL=db
av:Fn17307(m,d)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if bL<0{B=k
goto c
}
bM=Fn18405(m,l6,9286627,l7)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
g=Fn18401(m,bM)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
Fn18407(m,bM)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
if g!=0{goto aw
}
ax:Fn18402(m,g)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
B=0
goto c
K:c3=Fn17389(m,d,d,bA)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if c3==0{goto i
}
goto L
M:bB=d
goto N
O:if d!=0{goto ay
}
bC=base.B2i32(l1!=0)
az:H=bC
goto j
ay:bC= -1
goto az
P:F= -1
goto Q
d:H=G
goto j
R:bE=1
goto S
n:G=bE
goto d
T:H=0
goto j
au:bL= -1
goto av
aA:J=0
dp=Fn18403(m,g,aH,e,J)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if dp==0{C=J
D=g
goto e
}
bR=e+4
K=bR<<3-32
bS=K-n
aB:dr=Fn17317(m,q,bR,l0)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if dr==0{C=J
D=g
goto e
}
dt= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=dt|4
if K<0{goto k
}
L=int32(uint32(K)>>5)
du= *_i32(a,uint32(l0)+4)
if du<=L{goto k
}
bT=K&31
if bT==0{goto aC
}
*_i32(a,uint32(l0)+4)=L+1
dv= *_i32(a,uint32(l0))
bU=dv+L<<2
dw= *_i32(a,uint32(bU))
bV= -1
*_i32(a,uint32(bU))=dw&int32(int64(bV<<(uint(bT)%32))^int64(bV))
k:if base.B2i32(bS<=0)==0{goto aD
}
aE:aN=0
dz=m.G0
i=dz-16
dA= *_i32(a,uint32(l0)+12)
if dA!=0{w=aN
goto f
}
N= *_i32(a,uint32(l0)+4)
if N==0{w=aN
goto f
}
aO= *_i32(a,uint32(l0))
dB= *_i32(a,uint32(aO))
if dB==aN{goto aF
}
O=0
aG: *_i32(a,uint32(i)+12)=O
*_i32(a,uint32(i)+12)=O^ -1
bW=1
aP=O&bW
if N<2{w=aP
goto f
}
if N!=2{goto aH
}
b2=aP
b3=bW
aI:dE= *_i32(a,uint32(aO+b3<<2))
if dE!=0{goto aJ
}
S= -1
aK: *_i32(a,uint32(i)+12)=S
*_i32(a,uint32(i)+12)=S^ -1
w=S&b2
f:if w!=0{goto l
}
b4=0
dF=m.G0
j=dF-16
dG= *_i32(a,uint32(l0)+12)
if dG!=0{x=b4
goto g
}
T= *_i32(a,uint32(l0)+4)
if T==0{x=b4
goto g
}
aS= *_i32(a,uint32(l0))
dH= *_i32(a,uint32(aS))
if dH==1{goto aL
}
U=0
aM: *_i32(a,uint32(j)+12)=U
*_i32(a,uint32(j)+12)=U^ -1
b5=1
aT=U&b5
if T<2{x=aT
goto g
}
if T!=2{goto aN
}
cb=aT
cc=b5
aO:dK= *_i32(a,uint32(aS+cc<<2))
if dK!=0{goto aP
}
Y= -1
aQ: *_i32(a,uint32(j)+12)=Y
*_i32(a,uint32(j)+12)=Y^ -1
x=Y&cb
g:if x!=0{goto l
}
aW=0
dL=m.G0
c=dL-16
if l1!=0{goto aR
}
cd=aW
aS:if cd==0{goto aT
}
Z= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(l0))
dM=int32(*_u8(a,uint32(l0)+16))
if dM&4==0{goto aU
}
aV:o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l1)+4)
if o<p{goto aW
}
f=p
aX:if f<=0{ac=aW
goto aY
}
aX=aa
cf=aW
aY=Z
cg=f
aZ:y= *_i32(a,uint32(aX))
z= *_i32(a,uint32(aY))
ch=y^z
ci=31
aZ=(y-z^z|ch^y)>>(uint(ci)%32)
*_i32(a,uint32(c)+12)=aZ
cj= -1
ck=aZ^cj
*_i32(a,uint32(c)+12)=ck
a0=(z^(y^(z-y)|ch))>>(uint(ci)%32)
*_i32(a,uint32(c)+12)=a0
cl=a0^cj
*_i32(a,uint32(c)+12)=cl
cm=1
cn=cl&(aZ|cf&ck)|a0&cm
co=4
cp=cg-cm
if cp!=0{aX=aX+co
cf=cn
aY=aY+co
cg=cp
goto aZ
}
ac=cn
aY:if o<=p{A=ac
goto p
}
cy=o-f
if cy&1!=0{goto a0
}
a4=ac
a5=f
a1:if cy==1{A=a4
goto p
}
ae=aa+a5<<2
cB=o-a5
cC=a4
a2:dQ= *_i32(a,uint32(ae))
if dQ!=0{goto a3
}
af= -1
a4: *_i32(a,uint32(c)+12)=af
cD= -1
cE=af^cD
*_i32(a,uint32(c)+12)=cE
dR= *_i32(a,uint32(ae+4))
if dR!=0{goto a5
}
ag=cD
a6: *_i32(a,uint32(c)+12)=ag
cF=ag^ -1
*_i32(a,uint32(c)+12)=cF
cG=1
cH=cF&cG|ag&(cE&cG|cC&af)
cI=cB-2
if cI!=0{ae=ae+8
cB=cI
cC=cH
goto a2
}
A=cH
p:if p<=o{l=A
goto b
}
cJ=p-f
if cJ&1!=0{goto a7
}
a6=A
a7=f
a8:if cJ==1{l=a6
goto b
}
ai=Z+a7<<2
cL=p-a7
cM=a6
a9:dT= *_i32(a,uint32(ai))
if dT!=0{goto ba
}
aj= -1
bb: *_i32(a,uint32(c)+12)=aj
cN= -1
cO=aj^cN
*_i32(a,uint32(c)+12)=cO
dU= *_i32(a,uint32(ai+4))
if dU!=0{goto bc
}
ak=cN
bd: *_i32(a,uint32(c)+12)=ak
cP=ak^ -1
*_i32(a,uint32(c)+12)=cP
cQ=cP|ak&(cO|cM&aj)
cR=cL-2
if cR!=0{ai=ai+8
cL=cR
cM=cQ
goto a9
}
l=cQ
b:cS=l
be:if 0<=cS{goto l
}
C=1
D=g
goto e
aw:s=b+32
bN=0
if l5==bN{bO=bN
goto bf
}
dg=Fn37997(m,l5)
a=m.M
bO=dg
bf: *_i32(a,uint32(s)+16)= -1
*_i32(a,uint32(s)+12)=bO
*_i32(a,uint32(s)+8)=l5
*_i32(a,uint32(s)+4)=4
*_i32(a,uint32(s))=8464842
I=b+52
if l7!=0{goto bg
}
h=I
bh:u=b+12
*_i32(a,uint32(u)+16)= -1
*_i32(a,uint32(u)+12)=e
*_i32(a,uint32(u)+8)=by
*_i32(a,uint32(u)+4)=5
*_i32(a,uint32(u))=8405911
dj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(h)+16)=dj
d1= *_i64(a,uint32(b)+20)
*_i64(a,uint32(h)+8)=d1
d2= *_i64(a,uint32(b)+12)
*_i64(a,uint32(h))=d2
v=b+12
*_i32(a,uint32(v)+16)= -1
*_i32(a,uint32(v)+12)=e
*_i32(a,uint32(v)+8)=aI
*_i32(a,uint32(v)+4)=5
*_i32(a,uint32(v))=8988014
dk= *_i32(a,uint32(b)+28)
*_i32(a,uint32(h)+36)=dk
d3= *_i64(a,uint32(b)+20)
*_i64(a,uint32(h)+28)=d3
d4= *_i64(a,uint32(b)+12)
*_i64(a,uint32(h)+20)=d4
aM=b+12
*_i32(a,uint32(aM)+16)=0
cT=0
*_i64(a,uint32(aM)+8)=cT
*_i64(a,uint32(aM))=cT
dl= *_i32(a,uint32(b)+28)
*_i32(a,uint32(h)+56)=dl
d5= *_i64(a,uint32(b)+20)
*_i64(a,uint32(h)+48)=d5
d6= *_i64(a,uint32(b)+12)
*_i64(a,uint32(h)+40)=d6
dm=Fn18404(m,g,b+32)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
if 0<dm{goto aA
}
goto ax
bg:t=b+12
bP=0
if l7==bP{bQ=bP
goto bi
}
dh=Fn37997(m,l7)
a=m.M
bQ=dh
bi: *_i32(a,uint32(t)+16)= -1
*_i32(a,uint32(t)+12)=bQ
*_i32(a,uint32(t)+8)=l7
*_i32(a,uint32(t)+4)=4
*_i32(a,uint32(t))=8594220
di= *_i32(a,uint32(b)+28)
*_i32(a,uint32(I)+16)=di
dZ= *_i64(a,uint32(b)+20)
*_i64(a,uint32(I)+8)=dZ
d0= *_i64(a,uint32(b)+12)
*_i64(a,uint32(I))=d0
h=b+72
goto bh
bj:B=g
goto c
aC: *_i32(a,uint32(l0)+4)=L
goto k
aD:dx=Fn17390(m,l0,l0,bS)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
if dx==0{C=J
D=g
goto e
}
goto aE
l:dV=Fn18403(m,g,aH,e,0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV!=0{goto aB
}
goto bj
aF:O= -1
goto aG
aH:bX=1
bY=N-bX
P=aO+8
aQ=0
bZ=aP
bk:dC= *_i32(a,uint32(P-4))
if dC!=0{goto bl
}
Q= -1
bm: *_i32(a,uint32(i)+12)=Q
b0= -1
*_i32(a,uint32(i)+12)=Q^b0
dD= *_i32(a,uint32(P))
if dD!=0{goto bn
}
R=b0
bo: *_i32(a,uint32(i)+12)=R
*_i32(a,uint32(i)+12)=R^ -1
aR=R&(bZ&Q)
b1=aQ+2
if bY&-2!=b1{P=P+8
aQ=b1
bZ=aR
goto bk
}
if bY&bX==0{w=aR
goto f
}
b2=aR
b3=aQ+3
goto aI
bl:Q=0
goto bm
bn:R=0
goto bo
aJ:S=0
goto aK
aL:U= -1
goto aM
aN:b6=1
b7=T-b6
V=aS+8
aU=0
b8=aT
bp:dI= *_i32(a,uint32(V-4))
if dI!=0{goto bq
}
W= -1
br: *_i32(a,uint32(j)+12)=W
b9= -1
*_i32(a,uint32(j)+12)=W^b9
dJ= *_i32(a,uint32(V))
if dJ!=0{goto bs
}
X=b9
bt: *_i32(a,uint32(j)+12)=X
*_i32(a,uint32(j)+12)=X^ -1
aV=X&(b8&W)
ca=aU+2
if b7&-2!=ca{V=V+8
aU=ca
b8=aV
goto bp
}
if b7&b6==0{x=aV
goto g
}
cb=aV
cc=aU+3
goto aO
bq:W=0
goto br
bs:X=0
goto bt
aP:Y=0
goto aQ
aR:cd=l0
goto aS
aT:ce=0
cS=base.B2i32(l1==ce)-base.B2i32(l0==ce)
goto be
bu:ab= *_i32(a,uint32(l0)+4)
dO= *_i32(a,uint32(l1)+4)
cq=ab-dO
if cq!=0{l=cq
goto b
}
a1=0
if ab<=a1{l=a1
goto b
}
cr=ab<<2-4
a2=cr+Z
cs=ab+1
a3=aa+cr
bv:ct= *_i32(a,uint32(a3))
cu= *_i32(a,uint32(a2))
if ct==cu{goto bw
}
if uint32(cu)<uint32(ct){goto bx
}
cx= -1
by:l=cx
goto b
aU:dN=int32(*_u8(a,uint32(l1)+16))
if dN&4==0{goto bu
}
goto aV
aW:f=o
goto aX
bw:cv=4
cw=cs-1
if 2<=cw{a2=a2-cv
cs=cw
a3=a3-cv
goto bv
}
l=a1
goto b
bx:cx=1
goto by
a0:dP= *_i32(a,uint32(aa+f<<2))
if dP!=0{goto bz
}
ad= -1
bA: *_i32(a,uint32(c)+12)=ad
cz=ad^ -1
*_i32(a,uint32(c)+12)=cz
cA=1
a4=cz&cA|ad&ac
a5=f+cA
goto a1
bz:ad=0
goto bA
a3:af=0
goto a4
a5:ag=0
goto a6
a7:dS= *_i32(a,uint32(Z+f<<2))
if dS!=0{goto bB
}
ah= -1
bC: *_i32(a,uint32(c)+12)=ah
cK=ah^ -1
*_i32(a,uint32(c)+12)=cK
a6=cK|ah&A
a7=f+1
goto a8
bB:ah=0
goto bC
ba:aj=0
goto bb
bc:ak=0
goto bd
}
func Fn19157(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var f,F,c,b,G,r,H,I,s,J,K,L,N,O,j,t int32
var P,g,Q,R,u,S,k,T,l,U,v,V,W,X,Y,w int32
var Z,h,aa,ab,ac,x,ad,y,ae,af,ag,ah,z,ai,n,o int32
var e,aj,ak,al,am,an,ao,A,ap,B,aq,ar,as,at,au,C int32
var av,aw,i,ax,p,ay,D,az,aA,aB,aC,aD,aE,aF,E,aG int32
var aH,q,d,aI int32
f=0
F=m.G0
c=F-16
m.G0=c
b=Fn18029(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
r=0
*_i32(a,uint32(c)+8)=r
if b==r{goto f
}
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(l0)+4)
N=Fn18093(m,K,l1,l2,L,b,l7,l8,l9)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{d=f
goto b
}
j=0
if b==j{g=j
goto d
}
t= *_i32(a,uint32(b))
if t==0{g=j
goto d
}
P= *_i32(a,uint32(t)+4)
g=P
d:if g==0{goto g
}
k=g+l4
if b==0{goto h
}
T= *_i32(a,uint32(b))
l=T
i:if l==0{goto j
}
U= *_i32(a,uint32(l)+16)
v=U
k:if v&33554432==0{n=k
o=l4
goto c
}
V=Fn18045(m,b,22,0,c+8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<=0{goto l
}
h= *_i32(a,uint32(c)+8)
aa= *_i32(a,uint32(b)+4)
if aa!=0{goto m
}
if l4<h{goto n
}
y=l4-h
ae=Fn18045(m,b,17,h,l3+y)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if 0<ae{n=k
o=y
goto c
}
Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9124475,77,8429498)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
z=0
Fn17930(m,35,786691,z,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=f
b:Fn18030(m,b)
a=m.M
aI=m.ExcPending
if aI==0{m.G0=c+16
return d
}
a:return 0
f:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9124475,34,8429498)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
s=0
Fn17930(m,35,524294,s,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=f
goto b
g:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9124475,52,8429498)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u=0
Fn17930(m,35,786690,u,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=f
goto b
c:e=Fn18827(m,n,9124475,83)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if e==0{d=f
goto b
}
ak=Fn18035(m,b,e,c+12,l3,o)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto o
}
B= *_i32(a,uint32(c)+12)
aq=Fn18038(m,b,e+B,c+12)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto p
}
aw= *_i32(a,uint32(c)+12)
i=aw+B
if b==0{goto q
}
ax= *_i32(a,uint32(b))
p=ax
r:if p==0{goto s
}
ay= *_i32(a,uint32(p)+16)
D=ay
t:if D&33554432==0{q=i
goto e
}
az= *_i32(a,uint32(b)+4)
if az==0{q=i
goto e
}
aA= *_i32(a,uint32(c)+8)
aB=Fn18045(m,b,16,aA,e+i)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB<=0{goto u
}
aH= *_i32(a,uint32(c)+8)
q=aH+i
e:if l6!=0{goto v
}
w:if l5!=0{goto x
}
y:d=e
goto b
h:l=0
goto i
j:v=0
goto k
l:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9124475,62,8429498)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
w=0
Fn17930(m,35,786691,w,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=f
goto b
m:n=k+h
o=l4
goto c
n:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9124475,70,8429498)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
x=0
Fn17930(m,35,119,x,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=f
goto b
o:Fn18829(m,e,9124475,87)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9124475,89,8429498)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
A=0
Fn17930(m,35,524294,A,A)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=f
goto b
p:Fn18829(m,e,9124475,95)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9124475,97,8429498)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if l2!=0{goto z
}
C=8998563
A:Fn17930(m,35,116,C,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=0
goto b
z:C=8998696
goto A
q:p=0
goto r
s:D=0
goto t
u:Fn18829(m,e,9124475,110)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9124475,112,8429498)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
E=0
Fn17930(m,35,786691,E,E)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d=0
goto b
v: *_i32(a,uint32(l6))=q
goto w
x: *_i32(a,uint32(l5))=e
goto y
}
func Fn19537(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,K,b,L,u,h,e,N,O,i,P,Q,R,d,S,T int32
var U,v,V,W,X,Y,Z,aa,n,c,w,ab,ac,ad,ae,x int32
var af,y,z,A,ag,ah,B,ai,C,o,j,aj,ak,al,k,p int32
var am,an,ao,ap,aq,ar,D,as,E,f,q,l,at,au,av,g int32
var aw,ax,ay,az,r,aA,aB,aC,aD,F,G,aE,H,aF,aG,aH int32
var s,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,I,aR,J int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=N,X,Z,ad,ag,an,aq,aw,ay,aB,aG,aK,aM,aP
t=0
K=m.G0
b=K-96
m.G0=b
if l1==t{goto h
}
L= *_i32(a,uint32(l1))
u=L
i:if 0<u{goto j
}
k:m.G0=b+96
return
h:u= -1
goto i
j:h=l2+2
e=t
l:if e!=0{goto m
}
n:i=0
if l1==i{d=i
goto c
}
if e<0{d=i
goto c
}
P= *_i32(a,uint32(l1))
if P<=e{d=i
goto c
}
Q= *_i32(a,uint32(l1)+4)
R= *_i32(a,uint32(Q+e<<2))
d=R
c:S= *_i32(a,uint32(d))
T=Fn19065(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
switch T-164{case 0:goto o
case 1:goto p
default:}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=h
aM=Fn17237(m,l0,9612957,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(d))
aP=Fn17011(m,l0,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b:I=e+1
if l1==0{goto q
}
aR= *_i32(a,uint32(l1))
J=aR
r:if I<J{e=I
goto l
}
goto k
m:N=Fn17213(m,l0,9843598)
a=m.M
O=m.ExcPending
if O==0{goto n
}
a:return
p: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=l2
Z=Fn17237(m,l0,9792585,b+80)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
n= *_i32(a,uint32(d)+4)
c= *_i32(a,uint32(n))
if c==0{goto e
}
w= *_i32(a,uint32(c))
ab= *_i32(a,uint32(w))
ac= *_i32(a,uint32(w)+8)
*_i32(a,uint32(b)+76)=ac
*_i32(a,uint32(b)+72)=ab
*_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=h
ad=Fn17237(m,l0,9732402,b- -64)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
x= *_i32(a,uint32(c)+4)
if x==0{goto s
}
af= *_i32(a,uint32(x))
y=af
t:z=9844351
*_i32(a,uint32(b)+52)=z
*_i32(a,uint32(b)+48)=h
if 1<y{goto u
}
A=z
v: *_i32(a,uint32(b)+56)=A
ag=Fn17237(m,l0,9612740,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
B= *_i32(a,uint32(c)+4)
if B==0{goto w
}
ai= *_i32(a,uint32(B))
C=ai
x:if C<=0{goto f
}
o= *_i32(a,uint32(c)+4)
j=0
if o==j{k=j
goto g
}
aj= *_i32(a,uint32(o))
if aj<=j{k=j
goto g
}
ak= *_i32(a,uint32(o)+4)
al= *_i32(a,uint32(ak+0))
k=al
g:if k!=0{goto y
}
aq=Fn17213(m,l0,9526282)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
z:D= *_i32(a,uint32(c)+4)
if D==0{goto A
}
as= *_i32(a,uint32(D))
E=as
B:if E<2{goto f
}
f=1
C:q= *_i32(a,uint32(c)+4)
l=0
if q==l{g=l
goto d
}
if f<0{g=l
goto d
}
at= *_i32(a,uint32(q))
if at<=f{g=l
goto d
}
au= *_i32(a,uint32(q)+4)
av= *_i32(a,uint32(au+f<<2))
g=av
d:aw=Fn17213(m,l0,9716809)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if g==0{goto D
}
r=Fn19785(m,0,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if r==0{goto b
}
aB=Fn17213(m,l0,r)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn18829(m,r,9123329,490)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
E:F=f+1
G= *_i32(a,uint32(c)+4)
if G==0{goto F
}
aE= *_i32(a,uint32(G))
H=aE
G:if F<H{f=F
goto C
}
f:aF= *_i32(a,uint32(n)+4)
if aF==0{goto e
}
aG=Fn17213(m,l0,9843598)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e:s= *_i32(a,uint32(n)+4)
if s==0{goto b
}
aI= *_i32(a,uint32(s))
aJ= *_i32(a,uint32(s)+8)
*_i32(a,uint32(b)+44)=aJ
*_i32(a,uint32(b)+40)=aI
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=h
aK=Fn17237(m,l0,8604913,b+32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
o:v= *_i32(a,uint32(d)+4)
V= *_i32(a,uint32(v))
W= *_i32(a,uint32(v)+8)
*_i32(a,uint32(b)+28)=W
*_i32(a,uint32(b)+24)=V
*_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l2
X=Fn17237(m,l0,8605163,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
s:y= -1
goto t
u:A=8635180
goto v
w:C= -1
goto x
y:p=Fn19785(m,0,k)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if p==0{goto b
}
an=Fn17213(m,l0,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn18829(m,p,9123329,490)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto z
A:E= -1
goto B
D:ay=Fn17213(m,l0,9526282)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto E
F:H= -1
goto G
q:J= -1
goto r
}
func Fn19855(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,S,b,e,T,U,w,x,V,W,X,Y,Z,y,z,aa int32
var A,ab,ac,i,k,ad,l,ae,af,ag,n,o,p,ah,q,ai int32
var aj,ak,r,c,B,C,al,D,j,t,s,am,an,ao,f,ap int32
var u,v,aq,ar,E,as,at,au,av,F,G,H,aw,I,g,J int32
var K,L,N,O,P,Q,ax,R,ay,h int32
d=0
S=m.G0
b=S-384
m.G0=b
e= *_i32(a,uint32(l0))
if e==d{h=d
goto b
}
*_i64(a,uint32(b))=0
T= *_i32(a,uint32(e)+80)
U= *_i32(a,uint32(T))
if base.B2i32(U==1)==0{h=d
goto b
}
w= *_i32(a,uint32(e)+4)
if w!=0{goto l
}
o= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+376)=l1
switch l1-1{case 0:goto m
case 1:goto n
default:c=d
}
a:if c!=0{goto o
}
B=0
p:if B!=0{g=c
goto g
}
C= *_i32(a,uint32(e)+12)
if C==0{goto q
}
al= *_i32(a,uint32(C))
D=al
r:if 0<D{goto s
}
t:if c==0{h=d
goto b
}
g=c
g:J=1
if l3==0{h=J
goto b
}
K= *_i32(a,uint32(g))
switch K-1{case 0:goto u
case 1:goto v
default:R=K
}
w: *_i32(a,uint32(l3))=R
ay= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l3)+4)=ay
h=J
b:m.G0=b+384
return h
l:x= *_i32(a,uint32(l2)+12)
if x!=0{goto x
}
y:W=Fn19981(m,l2,0)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
if W<0{c=d
goto a
}
Y= *_i32(a,uint32(e)+4)
Z= *_i32(a,uint32(l2)+12)
y=Y
z=Z
z: *_i32(a,uint32(b)+164)=z
*_i64(a,uint32(b)+152)=34359738376
*_i32(a,uint32(b)+160)=b+164
aa= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+168)=aa
A=Fn18760(m,y,b+152)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
*_i32(a,uint32(b)+8)=A
if A==0{goto A
}
ac= *_i32(a,uint32(b+8))
i= *_i32(a,uint32(ac))
if i==0{c=d
goto a
}
*_i32(a,uint32(b)+376)=l1
switch l1-1{case 0:goto B
case 1:goto C
default:c=d
goto a
}
x:V= *_i32(a,uint32(l2)+4)
if V==0{y=w
z=x
goto z
}
goto y
c:return 0
A:c=d
goto a
h:k=Fn19447(m,i,b+376,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
if k== -1{c=d
goto a
}
l=0
if i==l{n=l
goto d
}
if k<0{n=l
goto d
}
ae= *_i32(a,uint32(i))
if ae<=k{n=l
goto d
}
af= *_i32(a,uint32(i)+4)
ag= *_i32(a,uint32(af+k<<2))
n=ag
d:c=n
goto a
C: *_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+380)=b+8
goto h
B: *_i32(a,uint32(b)+192)=l2
*_i32(a,uint32(b)+380)=b+152
goto h
i:p=Fn19447(m,o,b+376,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if p== -1{c=d
goto a
}
q=0
if o==q{r=q
goto e
}
if p<0{r=q
goto e
}
ai= *_i32(a,uint32(o))
if ai<=p{r=q
goto e
}
aj= *_i32(a,uint32(o)+4)
ak= *_i32(a,uint32(aj+p<<2))
r=ak
e:c=r
goto a
n: *_i32(a,uint32(b)+20)=l2
*_i32(a,uint32(b)+380)=b+8
goto i
m: *_i32(a,uint32(b)+192)=l2
*_i32(a,uint32(b)+380)=b+152
goto i
o:B=base.B2i32(l1!=2)
goto p
q:D= -1
goto r
s:j=0
D:t= *_i32(a,uint32(e)+12)
s=0
if t==s{f=s
goto f
}
if j<0{f=s
goto f
}
am= *_i32(a,uint32(t))
if am<=j{f=s
goto f
}
an= *_i32(a,uint32(t)+4)
ao= *_i32(a,uint32(an+j<<2))
f=ao
f:ap= *_i32(a,uint32(f)+4)
if ap!=0{goto j
}
u= *_i32(a,uint32(f)+8)
if u==0{goto E
}
v= *_i32(a,uint32(u)+40)
aq= *_i32(a,uint32(l0)+152)
ar= *_i32(a,uint32(l0)+148)
E= *_i32(a,uint32(u)+24)
if E==0{goto F
}
if v==0{goto G
}
H:as=m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,f,l1,l2,b,ar,aq)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
F=as
I:if F!=0{g=b
goto g
}
j:G=j+1
H= *_i32(a,uint32(e)+12)
if H==0{goto J
}
aw= *_i32(a,uint32(H))
I=aw
K:if G<I{j=G
goto D
}
goto t
E:h= -1
goto b
G:au=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l1,l2,b)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
F=au
goto I
F:if v!=0{goto H
}
goto j
J:I= -1
goto K
k:if Q==0{goto L
}
ax= *_i32(a,uint32(g))
R=ax
goto w
v:O= *_i32(a,uint32(g)+4)
P= *_i32(a,uint32(O)+68)
*_i32(a,uint32(O)+68)=P+1
Q=base.B2i32(0<P)
goto k
u:L= *_i32(a,uint32(g)+4)
N= *_i32(a,uint32(L)+112)
*_i32(a,uint32(L)+112)=N+1
Q=base.B2i32(0<N)
goto k
L:h= -1
goto b
}
func Fn19900(m*base.Module,l0 int32)int32{a:=m.M
var ah,ai,aj,b,ak,s,F,G,H,al,am,an,e,t,ao,ap int32
var aq,u,ar,as,at,I,J,au,K,v,av,aw,ax,f,w,L int32
var ay,x,j,az,N,O,g,k,h,y,l,aA,aB,aC,c,aD int32
var aE,n,P,aF,aG,Q,R,aH,aI,i,o,z,aJ,aK,A,B int32
var C,S,T,U,D,V,E,W,p,q,X,Y,Z,aL,aa,ab int32
var ac,aM,ad,ae,aN,aO,aP,aQ,aR,aS,aT,af,aU,aV,aW,aX int32
var aY,aZ,d,a0,ag,r int32
ah=m.G0
ai=m.G4
if ah-ai<65536{goto k
}
aj=m.G0
b=aj-96
m.G0=b
ak= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(ak)+36)
if s<=0{goto f
}
F= *_i32(a,uint32(l0)+144)
if F!=0{goto l
}
m:e=0
*_i32(a,uint32(l0)+96)=e
t= *_i32(a,uint32(l0)+84)
if t==e{u=e
goto g
}
ao= *_i32(a,uint32(t))
if ao<=e{u=e
goto g
}
ap= *_i32(a,uint32(t)+4)
aq= *_i32(a,uint32(ap+0))
u=aq
g: *_i32(a,uint32(l0)+100)=66
*_i32(a,uint32(l0)+104)=u
ar= *_i32(a,uint32(l0)+32)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{r=e
goto d
}
f: *_i32(a,uint32(l0)+100)=95
I= *_i32(a,uint32(l0)+136)
if I==0{goto h
}
J= *_i32(a,uint32(I)+4)
if J==0{goto n
}
au= *_i32(a,uint32(J))
K=au
o:if K<=0{goto h
}
v= *_i32(a,uint32(l0)+136)
av= *_i32(a,uint32(v)+16)
Fn20024(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i64(a,uint32(v)+24)= -1
*_i64(a,uint32(v)+12)=0
ax= *_i32(a,uint32(l0)+144)
f= *_i32(a,uint32(l0)+136)
w=0
*_i32(a,uint32(b)+92)=w
L= *_i32(a,uint32(f)+4)
if L==w{goto p
}
ay= *_i32(a,uint32(L))
x=ay
q:j=Fn20005(m,ax,b+92)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if 0<j{goto r
}
s: *_i32(a,uint32(l0)+96)=0
ag= -1
t: *_i32(a,uint32(l0)+100)=1
r=ag
d:m.G0=b+96
return r
k:base.Wasm_trap_unreachable()
for{}
l:G=5
if uint32(G)<=uint32(s){goto u
}
H=s
v:al= *_i32(a,uint32(H<<2)+uint32(_consts[116]))
am=Fn18558(m,F)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if al<=am{goto f
}
goto m
u:H=G
goto v
a:return 0
b:if 0<d{r=d
goto d
}
a0= *_i32(a,uint32(l0)+100)
if a0!=0{r=d
goto d
}
ag=d
goto t
h:af= *_i32(a,uint32(l0)+28)
if af!=0{goto w
}
aW= *_i32(a,uint32(l0)+100)
aX= *_i32(a,uint32(l0)+32)
aY=m.T0[aX].(func(*base.Module,int32,int32)int32)(m,base.B2i32(aW==0),l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
d=base.B2i32(aY!=0)
goto b
n:K= -1
goto o
p:x= -1
goto q
x:aR= *_i32(a,uint32(l0)+32)
aS=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,aa,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d=base.B2i32(aS!=0)
goto b
r: *_i32(a,uint32(b)+12)=j
N=65
O= *_i32(a,uint32(b)+92)
if 0<x{goto y
}
aa=w
ab=N
ac=O
z:Fn18829(m,ac,9118514,3596)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l0)+100)=ab
ad=0
*_i32(a,uint32(l0)+96)=ad
ae= *_i32(a,uint32(l0)+28)
if ae==ad{goto x
}
aN=m.T0[ae].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=aN
goto b
A:aP= *_i32(a,uint32(b)+92)
Fn18829(m,aP,9118514,3596)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto s
y:g=0
k=O
h=0
B:y= *_i32(a,uint32(f)+4)
l=0
if y==l{c=l
goto e
}
if g<0{c=l
goto e
}
aA= *_i32(a,uint32(y))
if aA<=g{c=l
goto e
}
aB= *_i32(a,uint32(y)+4)
aC= *_i32(a,uint32(aB+g<<2))
c=aC
e:aD=int32(*_u8(a,uint32(c)))
if aD!=3{p=k
q=h
goto c
}
aE=int32(*_u8(a,uint32(c)+1))
if aE!=1{p=k
q=h
goto c
}
n=int32(*_u8(a,uint32(c)+2))
if h==n{i=k
o=h
goto i
}
*_i32(a,uint32(b)+12)=j
P= *_i32(a,uint32(b)+92)
aF= *_i32(a,uint32(f))
aG= *_i32(a,uint32(aF))
Q= *_i32(a,uint32(aG+n<<2))
if Q==0{goto C
}
R=b+16
aH=Fn18001(m,P,j,R,b+12,Q)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto A
}
i=R
o=n
i:z= *_i32(a,uint32(b)+12)
aJ= *_i32(a,uint32(c)+8)
if z!=aJ{p=i
q=o
goto c
}
aK= *_i32(a,uint32(c)+4)
A=0
if z==A{E=A
goto j
}
B=i
C=aK
S=z
D:T=int32(*_u8(a,uint32(B)))
U=int32(*_u8(a,uint32(C)))
if T==U{goto E
}
E=T-U
j:if E!=0{p=i
q=o
goto c
}
*_i32(a,uint32(f)+12)=c
W=0
*_i32(a,uint32(f)+24)=W
Y=W
Z=1
F:aL= *_i32(a,uint32(b)+92)
aa=Z
ab=Y
ac=aL
goto z
G:Y=N
Z=0
goto F
c:X=g+1
if x!=X{g=X
k=p
h=q
goto B
}
goto G
C:i=P
o=n
goto i
E:D=1
V=S-D
if V!=0{B=B+D
C=C+D
S=V
goto D
}
E=A
goto j
w:aU=m.T0[af].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
d=aU
goto b
}
func Fn21038(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var E,F,G,b,r,H,I,c,J,K,L,N,O,P,Q,k int32
var R,S,s,t,T,U,V,W,u,X,Y,l,Z,aa,v,ab int32
var w,ac,ad,ae,h,i,n,af,ag,o,ah,ai,aj,x,ak,al int32
var am,an,ao,d,p,y,ap,z,e,A,aq,ar,f,B,as,at int32
var g,au,j,av,q,aw,ax,ay,C,az,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,D,aK,aL int64
_,_,_,_,_,_=H,K,ad,af,ai,an
E=m.G0
F=m.G4
if E-F<65536{goto c
}
G=m.G0
b=G-1136
m.G0=b
*_i32(a,uint32(b)+1132)=l0
r=0
*_i32(a,uint32(b)+1128)=r
*_i32(a,uint32(b)+1124)=r
H=Fn17932(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=Fn19129(m,b+1132,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if c!=0{goto d
}
ad=Fn17933(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h=l0
i=l1
n=1
b:af=Fn17932(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+1132)=h
o=Fn17069(m,b+1132,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn17933(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if o==0{C=n
goto e
}
x=b+1124
if x!=0{goto f
}
g: *_i32(a,uint32(b)+92)=2
al= *_i32(a,uint32(b)+1124)
am= *_i32(a,uint32(al))
an=Fn19064(m,b+32,50,am,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=b+96
p=b+32
y=0
if p==y{z=y
goto h
}
ap=Fn37997(m,p)
a=m.M
z=ap
h: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=z
*_i32(a,uint32(d)+8)=p
*_i32(a,uint32(d)+4)=4
*_i32(a,uint32(d))=8916780
e=b+12
A=9234060
aq=Fn37997(m,A)
a=m.M
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=aq
*_i32(a,uint32(e)+8)=A
*_i32(a,uint32(e)+4)=4
*_i32(a,uint32(e))=8916609
ar= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+132)=ar
aC= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+124)=aC
aD= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+116)=aD
f=b+12
B=8704223
as=Fn37997(m,B)
a=m.M
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=as
*_i32(a,uint32(f)+8)=B
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8908572
at= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+152)=at
aE= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+144)=aE
aF= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+136)=aF
g=b+12
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=i
*_i32(a,uint32(g)+8)=h
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=9147760
au= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+172)=au
aG= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+164)=aG
aH= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+156)=aH
j=b+12
*_i64(a,uint32(j)+12)= -4294967292
*_i32(a,uint32(j)+8)=b+92
*_i32(a,uint32(j)+4)=1
*_i32(a,uint32(j))=8922776
av= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+192)=av
aI= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+184)=aI
aJ= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+176)=aJ
q=b+12
*_i32(a,uint32(q)+16)=0
D=0
*_i64(a,uint32(q)+8)=D
*_i64(a,uint32(q))=D
aw= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+212)=aw
aK= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+204)=aK
aL= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+196)=aL
ax=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,b+96,l3)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
C=ax
e:Fn17071(m,o)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+1128)
Fn18829(m,aA,9128616,193)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
m.G0=b+1136
return C
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d: *_i32(a,uint32(b)+32)=0
K=Fn17935(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+96,1024,b+32,0,l5)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto i
}
*_i32(a,uint32(b)+92)=0
s=b+1124
t=b+12
if s!=0{goto j
}
k:if t!=0{goto l
}
m:V= *_i32(a,uint32(b)+1124)
W= *_i32(a,uint32(b)+32)
u= *_i32(a,uint32(b)+12)
X= *_i32(a,uint32(u)+8)
Y= *_i32(a,uint32(u))
l=Fn19157(m,V,b+96,W,X,Y,b+1128,b+92,0,l6,l7)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+1124)=0
aa= *_i32(a,uint32(b)+1128)
if l!=0{goto n
}
v=l0
o:ab= *_i32(a,uint32(b)+92)
if l!=0{goto p
}
w=l1
q:Fn19131(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=v
i=w
n=base.B2i32(l!=0)
goto b
i:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9128616,140,8983362)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
k=0
Fn17930(m,57,159,k,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn19131(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
h=l0
i=l1
n=k
goto b
j:T= *_i32(a,uint32(c))
*_i32(a,uint32(s))=T
goto k
l:U= *_i32(a,uint32(c)+4)
*_i32(a,uint32(t))=U
goto m
n:v=aa
goto o
p:w=ab
goto q
f:ak= *_i32(a,uint32(o)+4)
*_i32(a,uint32(x))=ak
goto g
}
func Fn21474(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var G,e,H,I,J,K,v,L,N,n,O,w,P,Q,R,o int32
var S,x,T,U,j,k,V,W,X,Y,Z,aa,p,y,ab,ac int32
var ad,ae,b,q,af,r,ag,s,ah,f,z,ai,A,g,aj,l int32
var h,ak,c,i,B,al,C,am,t,an,ao,ap,D,aq,ar,E int32
var as,u,at,au,d int32
var av,aw,ax,ay,az,aA,F,aB,aC int64
G=m.G0
e=G-16
m.G0=e
H= *_i32(a,uint32(l0)+16)
switch H{case 0:goto d
case 1:goto e
default:d=0
}
b:m.G0=e+16
return d
e:v= *_i32(a,uint32(l0)+32)
if l1==0{goto f
}
if uint32(l3)<uint32(v){goto g
}
w= *_i32(a,uint32(l0)+4)
if w!=0{goto h
}
i:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9129468,197,8877485)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
o=0
Fn17930(m,57,128,o,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=o
goto b
d:I=int32(*_u8(a,uint32(l0)+12))
J=Fn21475(m,l0,l1,l2,l3,I&1)
a=m.M
K=m.ExcPending
if K==0{d=J
goto b
}
a:return 0
f: *_i32(a,uint32(l2))=v
d=1
goto b
g:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9129468,237,8877667)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n=0
Fn17930(m,57,106,n,n)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=n
goto b
j:x= *_i32(a,uint32(w)+8)
if x==0{goto k
}
T=Fn17304(m,x)
a=m.M
U=base.I32_div_s(T+7,int32(8))
j=U
l: *_i32(a,uint32(e)+12)=j
k=Fn18826(m,j,9129468,242)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if k==0{goto m
}
W=Fn21475(m,l0,k,e+12,j,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto n
}
Y= *_i32(a,uint32(l0)+16)
if Y==1{goto o
}
p:as= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l2))=as
u=1
c:at= *_i32(a,uint32(e)+12)
Fn18836(m,k,at,9129468,261)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d=u
goto b
h:P= *_i32(a,uint32(l0)+8)
if P!=0{goto j
}
goto i
k:j= -1
goto l
m:d=0
goto b
n:u=0
goto c
o:Z= *_i32(a,uint32(l0)+32)
aa= *_i32(a,uint32(e)+12)
p= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(l0)+24)
ab= *_i32(a,uint32(l0)+28)
ac= *_i32(a,uint32(l0)+20)
ad= *_i32(a,uint32(l0))
ae=m.G0
b=ae-144
m.G0=b
q=Fn18080(m,ac)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
r=Fn18405(m,ad,9419611,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if r==0{goto q
}
s=Fn18401(m,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if s!=0{goto r
}
D=0
s:Fn18402(m,s)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn18407(m,r)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
E=D
t:m.G0=b+144
if E==0{u=0
goto c
}
goto p
q:E=0
goto t
r:f=b+32
z=0
if q==z{A=z
goto u
}
ai=Fn37997(m,q)
a=m.M
A=ai
u: *_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=A
*_i32(a,uint32(f)+8)=q
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8464842
g=b+12
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=aa
*_i32(a,uint32(g)+8)=k
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=8418371
aj= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=aj
av= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=av
aw= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=aw
l=b+72
if y!=0{goto v
}
c=l
w:i=b+12
B=0
if p==B{C=B
goto x
}
al=Fn37997(m,p)
a=m.M
C=al
x: *_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=C
*_i32(a,uint32(i)+8)=p
*_i32(a,uint32(i)+4)=4
*_i32(a,uint32(i))=8859824
am= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+16)=am
az= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+8)=az
aA= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c))=aA
t=b+12
*_i32(a,uint32(t)+16)=0
F=0
*_i64(a,uint32(t)+8)=F
*_i64(a,uint32(t))=F
an= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+36)=an
aB= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+28)=aB
aC= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c)+20)=aC
ao=Fn18403(m,s,l1,Z,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
D=base.B2i32(0<ao)
goto s
v:h=b+12
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=ab
*_i32(a,uint32(h)+8)=y
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=8775016
ak= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l)+16)=ak
ax= *_i64(a,uint32(b)+20)
*_i64(a,uint32(l)+8)=ax
ay= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l))=ay
c=b+92
goto w
}
func Fn21480(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,P,B,D,d,b,j,k,l,n,o,q,r,s,t,u int32
var Q,R,S,T,U,V,W,X,Y,E,F,Z,C,A,aa,ab int32
var ac,v,w,x,y,z,e,f,g,h,i,G,H,I,ad,J int32
var ae,af,K,ag,ah,L,ai,aj,ak,al,am,an,ao,ap,aq,N int32
var O,ar,as,p int32
c=0
P=m.G0
B=P-16
m.G0=B
if l0==c{p=c
goto b
}
if l1==0{goto f
}
D= *_i32(a,uint32(l1))
if D==0{goto f
}
d=l1
b=D
j=c
k=c
l=c
n=c
o=c
q=c
r=c
s=c
t=c
u=c
j:Q=int32(*_u8(a,uint32(b)))
switch Q-99{case 0:goto k
default:v=j
w=k
x=l
y=n
z=o
e=q
f=r
g=s
h=t
i=u
case 8:goto l
}
d:G=d+20
H= *_i32(a,uint32(G))
if H!=0{d=G
b=H
j=v
k=w
l=x
n=y
o=z
q=e
r=f
s=g
t=h
u=i
goto j
}
if h!=0{goto m
}
n:if f==0{goto g
}
K= *_i32(a,uint32(l0)+20)
if K!=0{goto o
}
L=9844351
p:ai=Fn18915(m,f,L)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto g
}
p=0
b:m.G0=B+16
return p
f:p=1
goto b
c:v=j
w=k
x=l
y=n
z=o
e=q
f=r
g=s
h=t
i=u
goto d
e:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9111228,A,8674710)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(B))=b
Fn17930(m,57,252,9040380,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
p=0
goto b
l:S=int32(*_u8(a,uint32(b)+1))
if S!=100{goto c
}
T=int32(*_u8(a,uint32(b)+2))
if T!=102{goto c
}
U=int32(*_u8(a,uint32(b)+3))
if U!=45{goto c
}
V=int32(*_u8(a,uint32(b)+4))
switch V-100{case 0:goto q
default:v=j
w=k
x=l
y=n
z=o
e=q
f=r
g=s
h=t
i=u
goto d
case 11:goto r
case 16:goto s
case 17:goto t
}
k:R=Fn37990(m,8859825,b+1)
a=m.M
if R!=0{goto c
}
if j==0{v=d
w=k
x=l
y=n
z=o
e=d
f=r
g=s
h=t
i=u
goto d
}
A=262
goto e
t:E=int32(*_u8(a,uint32(b)+5))
if E!=107{goto u
}
F=int32(*_u8(a,uint32(b)+6))
if F!=109{goto v
}
Z=int32(*_u8(a,uint32(b)+7))
C=Z
h:if C!=0{goto c
}
if o==0{v=j
w=k
x=l
y=n
z=d
e=q
f=r
g=s
h=t
i=d
goto d
}
A=335
goto e
s:Y=Fn37990(m,8924492,b+5)
a=m.M
if Y!=0{goto c
}
if k==0{v=j
w=d
x=l
y=n
z=o
e=q
f=r
g=s
h=d
i=u
goto d
}
A=324
goto e
r:X=Fn37990(m,8762439,b+5)
a=m.M
if X!=0{goto c
}
if l==0{v=j
w=k
x=d
y=n
z=o
e=q
f=r
g=d
h=t
i=u
goto d
}
A=313
goto e
q:W=Fn37990(m,8464904,b+5)
a=m.M
if W!=0{goto c
}
if n==0{v=j
w=k
x=l
y=d
z=o
e=q
f=d
g=s
h=t
i=u
goto d
}
A=302
goto e
u:C=107-E
goto h
v:C=109-F
goto h
a:return 0
m:I=0
ad= *_i32(a,uint32(l0)+16)
switch ad{case 0:J=9844351
case 1:goto w
default:p=I
goto b
}
x:ae=Fn18915(m,h,J)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{p=I
goto b
}
goto n
w:J=9419611
goto x
g:if g==0{goto i
}
ak= *_i32(a,uint32(l0)+32)
al=Fn18902(m,g,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto i
}
p=0
goto b
o:ag=Fn18080(m,K)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
L=ag
goto p
i:if i==0{goto y
}
an= *_i32(a,uint32(l0)+24)
ao= *_i32(a,uint32(l0)+28)
ap=Fn18924(m,i,an,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{p=0
goto b
}
y:if e==0{goto f
}
N= *_i32(a,uint32(l0)+36)
if N!=0{goto z
}
O=9844351
A:ar=Fn18915(m,e,O)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto f
}
p=0
goto b
z:O=N
goto A
}
func Fn22214(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,I,b,C,e,d,k,l,n,o,p,q,r,s,t,u int32
var J,K,L,N,O,P,Q,R,S,T,U,B,V,W,X,v int32
var w,x,y,z,f,g,h,i,j,D,E,Y,Z,F,aa,ab int32
var ac,ad,G,ae,af,H,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var A int32
c=0
I=m.G0
b=I-16
m.G0=b
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(b)+8)=c
if l0==c{A=c
goto c
}
if l1==0{goto f
}
C= *_i32(a,uint32(l1))
if C==0{goto f
}
e=l1
d=C
k=c
l=c
n=c
o=c
p=c
q=c
r=c
s=c
t=c
u=c
i:J=int32(*_u8(a,uint32(d)))
switch J-103{case 0:goto j
default:v=k
w=l
x=n
y=o
z=p
f=q
g=r
h=s
i=t
j=u
case 6:goto k
case 12:goto l
case 13:goto m
}
d:D=e+20
E= *_i32(a,uint32(D))
if E!=0{e=D
d=E
k=v
l=w
n=x
o=y
p=z
q=f
r=g
s=h
t=i
u=j
goto i
}
if h==0{goto g
}
Y=Fn18900(m,h,l0+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto g
}
A=0
c:m.G0=b+16
return A
f:A=1
goto c
b:v=k
w=l
x=n
y=o
z=p
f=q
g=r
h=s
i=t
j=u
goto d
e:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9111275,B,8673204)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b))=d
Fn17930(m,57,252,9040380,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
A=0
goto c
m:O=int32(*_u8(a,uint32(d)+1))
if O!=101{goto b
}
P=int32(*_u8(a,uint32(d)+2))
if P!=115{goto b
}
Q=int32(*_u8(a,uint32(d)+3))
if Q!=116{goto b
}
R=int32(*_u8(a,uint32(d)+4))
if R!=95{goto b
}
S=int32(*_u8(a,uint32(d)+5))
switch S-101{case 0:goto n
default:v=k
w=l
x=n
y=o
z=p
f=q
g=r
h=s
i=t
j=u
goto d
case 9:goto o
}
l:N=Fn37990(m,8823536,d+1)
a=m.M
if N!=0{goto b
}
if n==0{v=k
w=l
x=e
y=o
z=p
f=q
g=r
h=e
i=t
j=u
goto d
}
B=182
goto e
k:L=Fn37990(m,8461462,d+1)
a=m.M
if L!=0{goto b
}
if o==0{v=k
w=l
x=n
y=e
z=p
f=q
g=e
h=s
i=t
j=u
goto d
}
B=171
goto e
j:K=Fn37990(m,8892940,d+1)
a=m.M
if K!=0{goto b
}
if p==0{v=k
w=l
x=n
y=o
z=e
f=e
g=r
h=s
i=t
j=u
goto d
}
B=160
goto e
o:U=Fn37990(m,8988424,d+6)
a=m.M
if U!=0{goto b
}
if k==0{v=e
w=l
x=n
y=o
z=p
f=q
g=r
h=s
i=t
j=e
goto d
}
B=224
goto e
n:T=Fn37990(m,8405912,d+6)
a=m.M
if T!=0{goto b
}
if l==0{v=k
w=e
x=n
y=o
z=p
f=q
g=r
h=s
i=e
j=u
goto d
}
B=213
goto e
a:return 0
g:if i!=0{goto p
}
q:if j!=0{goto r
}
s:if g==0{goto h
}
am=Fn18900(m,g,l0+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto h
}
A=0
goto c
p:F=0
aa=Fn18914(m,i,b+12,F,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{A=F
goto c
}
ac= *_i32(a,uint32(l0)+20)
Fn18829(m,ac,9129765,236)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
G=0
*_i32(a,uint32(l0)+32)=G
ae= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+20)=ae
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+28)=af
*_i32(a,uint32(b)+12)=G
goto q
r:H=0
ag=Fn18914(m,j,b+12,H,b+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{A=H
goto c
}
ai= *_i32(a,uint32(l0)+24)
Fn18829(m,ai,9129765,246)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=ak
al= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+36)=al
goto s
h:if f==0{goto f
}
ao=Fn18900(m,f,l0+4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto f
}
A=0
goto c
}
func Fn22703(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,R,e,S,T,w,k,x,U,y,z,l,V,W,X,Y int32
var Z,n,aa,o,A,p,B,ab,C,D,c,E,q,F,ac,G int32
var H,d,ad,r,ae,h,af,ag,ah,ai,I,aj,f,ak,al,am int32
var J,an,s,ao,ap,t,aq,i,ar,as,K,b,L,at,au,av int32
var aw,ax,N,ay,O,u,az,aA,P,aB,aC,j,aD,aE,aF,aG int32
var Q,aH,g int32
v=0
R=m.G0
e=R-16
m.G0=e
S=Fn20545(m,l0,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto b
}
if l1==0{goto e
}
w= *_i32(a,uint32(l1))
if w==0{goto e
}
k=l1
x=w
l:U=Fn37990(m,8541222,x)
a=m.M
if U==0{goto m
}
y=k+20
z= *_i32(a,uint32(y))
if z!=0{k=y
x=z
goto l
}
e:l=0
n:if l==0{goto f
}
V= *_i32(a,uint32(l0)+384)
W=Fn18902(m,l,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto f
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9135405,115,8569048)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
n=0
Fn17930(m,57,104,n,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=n
c:m.G0=e+16
return g
b:g=0
goto c
a:return 0
f:o=1
if l1==0{goto g
}
A= *_i32(a,uint32(l1))
if A==0{goto g
}
p=l1
B=A
o:ab=Fn37990(m,8569919,B)
a=m.M
if ab==0{goto p
}
C=p+20
D= *_i32(a,uint32(C))
if D!=0{p=C
B=D
goto o
}
g:c=0
q:if l1==0{goto h
}
E= *_i32(a,uint32(l1))
if E==0{goto h
}
q=l1
F=E
r:ac=Fn37990(m,8780980,F)
a=m.M
if ac==0{goto s
}
G=q+20
H= *_i32(a,uint32(G))
if H!=0{q=G
F=H
goto r
}
h:d=0
t:if c|d==0{g=o
goto c
}
if c!=0{goto u
}
r=v
v: *_i32(a,uint32(e)+12)=r
if d!=0{goto w
}
h=v
x: *_i32(a,uint32(e)+8)=h
if c!=0{goto y
}
z:if d==0{goto i
}
ag= *_i32(a,uint32(d)+4)
if ag==5{goto i
}
A:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9135405,131,8569048)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
I=0
Fn17930(m,57,104,I,I)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
m:l=k
goto n
p:c=p
goto q
s:d=q
goto t
u:ad= *_i32(a,uint32(c)+8)
r=ad
goto v
w:ae= *_i32(a,uint32(d)+8)
h=ae
goto x
i:f=Fn17099(m,24126376)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if f==0{goto B
}
s= *_i32(a,uint32(l0)+384)
if s!=40{goto C
}
i=160
d:ar= *_i32(a,uint32(l0)+64)
as=m.G0
K=32
b=as-K
m.G0=b
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+20)=i
*_i32(a,uint32(b)+12)=l0+K
L=4
*_i32(a,uint32(b)+8)=L
*_i32(a,uint32(b)+4)=ar
*_i32(a,uint32(b)+24)=b+L
*_i32(a,uint32(b)+16)=0
at=Fn17039(m,24173660,b+20,b+28)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
m.G0=b+32
if at==0{goto D
}
if r!=0{goto E
}
O=0
F:u=Fn17123(m,f,O)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if c==0{goto j
}
if u<0{goto j
}
*_i32(a,uint32(c)+16)=u
j:aA= *_i32(a,uint32(e)+12)
if h!=aA{goto G
}
j=u
H:if d==0{goto k
}
if j<0{goto k
}
*_i32(a,uint32(d)+16)=j
Fn17124(m,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g=o
goto c
y:af= *_i32(a,uint32(c)+4)
if af!=5{goto A
}
goto z
B:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9135405,135,8569048)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
J=0
Fn17930(m,57,524301,J,J)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
I:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9135405,70,9114510)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
t=0
Fn17930(m,57,153,t,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
i=t
goto d
C:if s==128{goto J
}
if s!=64{goto I
}
i=120
goto d
J:i=58
goto d
D:Fn17124(m,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9135405,144,8569048)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
N=0
Fn17930(m,57,524301,N,N)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
E:O=e+12
goto F
G:if h!=0{goto K
}
P=0
L:aB=Fn17123(m,f,P)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
j=aB
goto H
K:P=e+8
goto L
k:Fn17124(m,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if 0<=j{g=o
goto c
}
Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9135405,167,8569048)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Q=0
Fn17930(m,57,104,Q,Q)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
goto b
}
func Fn23074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var l,A,j,c,B,g,C,D,E,F,n,G,o,H,p,q int32
var h,I,r,k,s,d,t,b,J,K,L,N,O,u,P,v int32
var Q,w,x,i,R,y,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,f,aj,ak,al,z,am,an,e int32
_,_=ad,af
l=0
if l2==l{goto f
}
if l1!=0{goto g
}
j=0
h:c=Fn22859(m,base.I64_extend_i32_u(j+25))
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{goto i
}
k=c+24
s=j+1
if s!=0{goto j
}
k: *_i32(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=l4
*_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c))=l2
*_i32(a,uint32(c)+4)=k
*_i32(a,uint32(c)+8)=1
d=c
t=k
l:b=Fn23095(m,l0+388,t,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b==0{e=d
goto b
}
if b==d{goto m
}
f= *_i32(a,uint32(b)+20)
if f!=0{goto n
}
o:Fn22975(m,l0,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=d
b:return e
f:d=l
t=l1
goto l
g:A=Fn37997(m,l1)
a=m.M
j=A&1073741823
goto h
a:return 0
i:g=0
C=int32(*_u8(a,uint32(l0)+87))
if C!=0{e=g
goto b
}
D=int32(*_u8(a,uint32(l0)+88))
if D!=0{e=g
goto b
}
E=1
*_u8(a,uint32(l0)+87)=uint8(E)
F= *_i32(a,uint32(l0)+200)
if 0<F{goto p
}
q:n=0
*_u16(a,uint32(l0)+308)=uint16(n)
G= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=G+1
o= *_i32(a,uint32(l0)+268)
if o==n{e=g
goto b
}
Fn22913(m,o,8402340,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(p)+12)=7
q= *_i32(a,uint32(p)+168)
if q==0{e=g
goto b
}
h=q
r: *_i32(a,uint32(h)+12)=7
I= *_i32(a,uint32(h)+40)
*_i32(a,uint32(h)+40)=I+1
r= *_i32(a,uint32(h)+168)
if r!=0{h=r
goto r
}
e=g
goto b
p: *_i32(a,uint32(l0)+296)=1
goto q
j:base.MemoryCopy(m,k,l1,s)
goto k
m:K=int32(*_u8(a,uint32(l0)+87))
if K!=0{goto c
}
L=int32(*_u8(a,uint32(l0)+88))
if L!=0{goto c
}
N=1
*_u8(a,uint32(l0)+87)=uint8(N)
O= *_i32(a,uint32(l0)+200)
if 0<O{goto s
}
t:u=0
*_u16(a,uint32(l0)+308)=uint16(u)
P= *_i32(a,uint32(l0)+304)
*_i32(a,uint32(l0)+304)=P+1
v= *_i32(a,uint32(l0)+268)
if v==u{goto c
}
Fn22913(m,v,8402340,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
w= *_i32(a,uint32(l0)+268)
*_i32(a,uint32(w)+12)=7
x= *_i32(a,uint32(w)+168)
if x==0{goto c
}
i=x
u: *_i32(a,uint32(i)+12)=7
R= *_i32(a,uint32(i)+40)
*_i32(a,uint32(i)+40)=R+1
y= *_i32(a,uint32(i)+168)
if y!=0{i=y
goto u
}
c:S= *_i32(a,uint32(l0)+356)
if uint32(S)<=uint32(d){goto d
}
T= *_i32(a,uint32(l0)+348)
if uint32(T)<=uint32(d){goto v
}
V= *_i32(a,uint32(l0)+352)
if uint32(d)<uint32(V){goto d
}
W= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=W
*_i32(a,uint32(l0)+336)=b
return 0
s: *_i32(a,uint32(l0)+296)=1
goto t
d:X= *_i32(a,uint32(l0)+528)
if X!=0{goto w
}
Z= *(*int32)(unsafe.Add(a,_consts[117]))
if Z!=0{goto x
}
y:ah= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[ah].(func(*base.Module,int32))(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return 0
v:U= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=U
*_i32(a,uint32(l0)+344)=b
return 0
w:Fn22852(m,l0,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return 0
x:aa= *(*int32)(unsafe.Add(a,_consts[119]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28166848
ae= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=ae-ab
af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[121]))=ag-1
goto y
n:aj= *_i32(a,uint32(f)+28)
*_i32(a,uint32(f)+28)=aj|16384
ak= *_i32(a,uint32(l0)+528)
if ak==0{goto z
}
e:Fn22849(m,l0,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
A: *_i32(a,uint32(b)+20)=0
goto o
z:al= *_i32(a,uint32(f)+24)
z=al-1
*_i32(a,uint32(f)+24)=z
if z!=0{goto A
}
goto e
goto e
}
func Fn23678(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a7,g,H,a8,a9,h,ag,ba,ah,bb,bc,bd,d,I,be,bf int32
var v,w,b,bg,x,bh,ai,J,aj,K,bi,bj,bk,bl,bm,bn int32
var bo,bp,bq,br,bs,bt,bu,bv,bw,bx,ak,by,L,bz,bA,n int32
var al,y,am,bB,bC,an,ao,bD,bE,bF,k,e,o,bG,ap,aq int32
var ar,z,as,N,at,au,bH,bI,av,aw,ax,O,P,ay,az,aA int32
var aB,p,q,i,bJ,Q,bK,bL,c,bM,A,bN,aC,R,aD,S int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3 int32
var aE,b4,T,b5,b6,r,aF,U,V,W,X,aG,Y,b7,aH,aI int32
var b8,b9,ca,l,f,s,cb,aJ,aK,aL,B,aM,Z,aN,aO,cc int32
var cd,aP,aQ,aR,aa,ab,aS,aT,aU,aV,t,u,j,ce,aW,aX int32
var cf,ac,C,aY,cg,aZ,ch,D,ad,ae,ci,cj,ck,E,a0,F int32
var a1,a2,a3,af,cl,cm,cn,a4,co,cp,a5,cq,cr,cs,a6,ct int32
var cu int32
var G int64
a7=m.G0
g=a7-48
m.G0=g
H= *_i32(a,uint32(l0))
a8=int32(*_u8(a,uint32(H)+87))
if a8!=0{goto o
}
a9=int32(*_u8(a,uint32(l0)+220))
if 1<uint32(a9){goto o
}
h=l2
A:ag= *_i32(a,uint32(h)+44)
if ag!=0{h=ag
goto A
}
ba= *_i32(a,uint32(h)+20)
ah=0
*_i32(a,uint32(g)+40)=ah
G=0
*_i64(a,uint32(g)+32)=G
*_i64(a,uint32(g)+8)=G
*_i64(a,uint32(g)+16)=G
*_i64(a,uint32(g)+24)=G
bb= *_i32(a,uint32(h)+24)
*_i32(a,uint32(g)+12)=bb
bc=int32(*_i16(a,uint32(l1)+34))
if ah<bc{goto B
}
C:cu=1
*_u16(a,uint32(l1)+40)=uint16(cu)
o:m.G0=g+48
return
B:bd= *_i32(a,uint32(l1)+4)
d=bd
I=0
D:be= *_i32(a,uint32(l1)+28)
bf=int32(*_u16(a,uint32(d)+10))
*_i32(a,uint32(l1)+28)=be|bf&98
v=I<<4
w= *_i32(a,uint32(ba+8+v))
b=w
c:bg=int32(*_u8(a,uint32(b)))
x=bg
E:switch x-139{case 0:goto F
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto i
case 29:goto G
case 31:goto H
case 33:goto I
case 38:goto p
case 39:goto J
default:}
if x==36{goto K
}
i:bw=int32(*_u16(a,uint32(b)+5))
if bw&1056!=0{goto L
}
if x==176{goto M
}
N:by=int32(*_u8(a,uint32(b)+1))
L=by
q:n=base.I32_extend8_s(L)
r: *_u8(a,uint32(d)+5)=uint8(n)
al=0
if n<=64{goto O
}
U=h
V=al
W=n
P:if W==65{goto d
}
X= *_i32(a,uint32(U)+48)
if base.B2i32(X==0)&base.B2i32(U==h)!=0{goto d
}
if X!=0{goto Q
}
ac=V
C=W
R:aY=65
if ac&1&base.B2i32(C&255==66)!=0{D=aY
goto j
}
cg=base.B2i32(base.I32_extend8_s(C)<67)
if ac&2!=0{goto S
}
aZ=1
T:if aZ==0{D=aY
goto j
}
if base.I32_extend8_s(C)<67{goto d
}
ch=int32(*_u8(a,uint32(w)))
if ch!=36{goto d
}
D=70
j: *_u8(a,uint32(d)+5)=uint8(D)
d:ad=0
ae=Fn23698(m,g+8,w,ad,ad,ad)
a=m.M
if ae!=0{goto U
}
V:ck=int32(*_u8(a,uint32(d)+5))
switch ck-65{case 0:E=1
goto e
case 1:goto W
case 2,5:F=9252987
goto k
case 3:goto X
case 4:goto Y
default:}
l:a5=Fn23081(m,l0,w)
a=m.M
cq=m.ExcPending
if cq!=0{goto m
}
if a5!=0{goto Z
}
s:a6=I+1
ct=int32(*_i16(a,uint32(l1)+34))
if a6<ct{d=d+12
I=a6
goto D
}
goto C
K:bz= *_i32(a,uint32(b)+8)
bA=Fn23415(m,bz,0)
a=m.M
n=base.I32_extend8_s(bA)
goto r
p:bu= *_i32(a,uint32(b)+20)
bv= *_i32(a,uint32(bu+8))
b=bv
goto c
I:bt=int32(*_u8(a,uint32(b)+1))
if bt!=88{goto i
}
goto p
J:bo= *_i32(a,uint32(b)+12)
bp= *_i32(a,uint32(bo)+20)
bq= *_i32(a,uint32(bp)+20)
br=int32(*_i16(a,uint32(b)+32))
bs= *_i32(a,uint32(bq+br<<4+8))
b=bs
goto c
F:bl= *_i32(a,uint32(b)+20)
bm= *_i32(a,uint32(bl)+20)
bn= *_i32(a,uint32(bm+8))
b=bn
goto c
t:aj=68
K=int32(*_i16(a,uint32(b)+32))
if K<0{L=aj
goto q
}
bi=int32(*_i16(a,uint32(J)+34))
if bi<=K{L=aj
goto q
}
bj= *_i32(a,uint32(J)+4)
bk=int32(*_u8(a,uint32(bj+K*12)+5))
n=base.I32_extend8_s(bk)
goto r
H:ai= *_i32(a,uint32(b)+44)
if ai==0{goto i
}
J=ai
goto t
G:bh= *_i32(a,uint32(b)+44)
J=bh
goto t
L:bx= *_i32(a,uint32(b+12))
b=bx
goto c
M:ak=int32(*_u8(a,uint32(b)+2))
if ak!=176{x=ak
goto E
}
goto N
O:y=h
am=al
aa:bB= *_i32(a,uint32(y)+48)
if bB==0{goto ab
}
bC= *_i32(a,uint32(y)+20)
an= *_i32(a,uint32(bC+v)+8)
ao=0
bD=m.G0
bE=m.G4
if bD-bE<65536{goto ac
}
bF=m.G0
m.G0=bF-32
if an==0{goto ad
}
k=an
e=ao
o=ao
u:bG=int32(*_u8(a,uint32(k)))
switch bG-36{case 0,103,132,134,141,142:goto ae
default:case 76:goto af
case 78,137,143:goto ag
case 82:goto ah
case 86:p=e
q=o
goto f
case 119:goto ai
case 121,133,136:goto aj
case 122:goto ak
}
p=e
q=1
f:i=p|q
a:bJ=m.G0
m.G0=bJ+32
Q= *_i32(a,uint32(y)+48)
bK= *_i32(a,uint32(Q)+20)
bL= *_i32(a,uint32(bK+v)+8)
c=bL
g:bM=int32(*_u8(a,uint32(c)))
A=bM
al:switch A-139{case 0:goto am
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto n
case 29:goto an
case 31:goto ao
case 33:goto ap
case 38:goto v
case 39:goto aq
default:}
if A==36{goto ar
}
n:b2=int32(*_u16(a,uint32(c)+5))
if b2&1056!=0{goto as
}
if A==176{goto at
}
au:b4=int32(*_u8(a,uint32(c)+1))
T=b4
w:r=base.I32_extend8_s(T)
x: *_u8(a,uint32(d)+5)=uint8(r)
aF=am|i
if r<65{y=Q
am=aF
goto aa
}
U=Q
V=aF
W=r
goto P
ab:D=l3
goto j
ac:base.Wasm_trap_unreachable()
for{}
ad:i=0
goto a
aj:i=e|7
goto a
af:i=e|6
goto a
ai:i=e|4
goto a
ah:i=e|2
goto a
ag:aB= *_i32(a,uint32(k)+12)
if aB!=0{k=aB
goto u
}
p=e
q=o
goto f
ak:z= *_i32(a,uint32(k)+20)
as= *_i32(a,uint32(z))
if 2<=as{goto av
}
O=o
P=as
aw:if P&1==0{p=e
q=O
goto f
}
ay=e|O
az=0
aA= *_i32(a,uint32(z+P<<4-8))
if aA!=0{k=aA
e=ay
o=az
goto u
}
p=ay
q=az
goto f
ae:ap=Fn23572(m,k)
a=m.M
if ap==66{goto ax
}
aq=7
ay:if 66<ap{goto az
}
ar=aq
aA:i=ar|e
goto a
ax:aq=6
goto ay
az:ar=5
goto aA
av:N=z+24
at=o
au=1
aB:bH= *_i32(a,uint32(N))
bI=Fn23697(m,bH)
a=m.M
av=bI|at
aw=au+2
ax= *_i32(a,uint32(z))
if aw<ax{N=N+32
at=av
au=aw
goto aB
}
O=av
P=ax
goto aw
ar:b5= *_i32(a,uint32(c)+8)
b6=Fn23415(m,b5,0)
a=m.M
r=base.I32_extend8_s(b6)
goto x
v:b0= *_i32(a,uint32(c)+20)
b1= *_i32(a,uint32(b0+8))
c=b1
goto g
ap:bZ=int32(*_u8(a,uint32(c)+1))
if bZ!=88{goto n
}
goto v
aq:bU= *_i32(a,uint32(c)+12)
bV= *_i32(a,uint32(bU)+20)
bW= *_i32(a,uint32(bV)+20)
bX=int32(*_i16(a,uint32(c)+32))
bY= *_i32(a,uint32(bW+bX<<4+8))
c=bY
goto g
am:bR= *_i32(a,uint32(c)+20)
bS= *_i32(a,uint32(bR)+20)
bT= *_i32(a,uint32(bS+8))
c=bT
goto g
y:aD=68
S=int32(*_i16(a,uint32(c)+32))
if S<0{T=aD
goto w
}
bO=int32(*_i16(a,uint32(R)+34))
if bO<=S{T=aD
goto w
}
bP= *_i32(a,uint32(R)+4)
bQ=int32(*_u8(a,uint32(bP+S*12)+5))
r=base.I32_extend8_s(bQ)
goto x
ao:aC= *_i32(a,uint32(c)+44)
if aC==0{goto n
}
R=aC
goto y
an:bN= *_i32(a,uint32(c)+44)
R=bN
goto y
as:b3= *_i32(a,uint32(c+12))
c=b3
goto g
at:aE=int32(*_u8(a,uint32(c)+2))
if aE!=176{A=aE
goto al
}
goto au
Q:aG=V
Y=X
aC:b7= *_i32(a,uint32(Y)+20)
aH= *_i32(a,uint32(b7+v)+8)
aI=0
b8=m.G0
b9=m.G4
if b8-b9<65536{goto aD
}
ca=m.G0
m.G0=ca-32
if aH==0{goto aE
}
l=aH
f=aI
s=aI
z:cb=int32(*_u8(a,uint32(l)))
switch cb-36{case 0,103,132,134,141,142:goto aF
default:case 76:goto aG
case 78,137,143:goto aH
case 82:goto aI
case 86:t=f
u=s
goto h
case 119:goto aJ
case 121,133,136:goto aK
case 122:goto aL
}
t=f
u=1
h:j=t|u
b:ce=m.G0
m.G0=ce+32
aW=j|aG
aX= *_i32(a,uint32(Y)+48)
if aX!=0{aG=aW
Y=aX
goto aC
}
cf=int32(*_u8(a,uint32(d)+5))
ac=aW
C=cf
goto R
aD:base.Wasm_trap_unreachable()
for{}
aE:j=0
goto b
aK:j=f|7
goto b
aG:j=f|6
goto b
aJ:j=f|4
goto b
aI:j=f|2
goto b
aH:aV= *_i32(a,uint32(l)+12)
if aV!=0{l=aV
goto z
}
t=f
u=s
goto h
aL:B= *_i32(a,uint32(l)+20)
aM= *_i32(a,uint32(B))
if 2<=aM{goto aM
}
aa=s
ab=aM
aN:if ab&1==0{t=f
u=aa
goto h
}
aS=f|aa
aT=0
aU= *_i32(a,uint32(B+ab<<4-8))
if aU!=0{l=aU
f=aS
s=aT
goto z
}
t=aS
u=aT
goto h
aF:aJ=Fn23572(m,l)
a=m.M
if aJ==66{goto aO
}
aK=7
aP:if 66<aJ{goto aQ
}
aL=aK
aR:j=aL|f
goto b
aO:aK=6
goto aP
aQ:aL=5
goto aR
aM:Z=B+24
aN=s
aO=1
aS:cc= *_i32(a,uint32(Z))
cd=Fn23697(m,cc)
a=m.M
aP=cd|aN
aQ=aO+2
aR= *_i32(a,uint32(B))
if aQ<aR{Z=Z+32
aN=aP
aO=aQ
goto aS
}
aa=aP
ab=aR
goto aN
S:aZ=cg
goto T
k:a1= *_i32(a,uint32(d))
a2=Fn37997(m,F)
a=m.M
a3=Fn37997(m,a1)
a=m.M
af=Fn23239(m,H,a1,base.I64_extend_i32_u(a2)+base.I64_extend_i32_u(a3)+2)
a=m.M
cl=m.ExcPending
if cl!=0{goto m
}
*_i32(a,uint32(d))=af
cm=int32(*_u16(a,uint32(d)+10))
cn=cm&65019
*_u16(a,uint32(d)+10)=uint16(cn)
if af==0{goto l
}
a4=a2+1
if a4!=0{goto aT
}
aU:co=int32(*_u16(a,uint32(d)+10))
cp=co|4
*_u16(a,uint32(d)+10)=uint16(cp)
goto l
U:ci=int32(*_u8(a,uint32(d)+5))
cj=Fn23415(m,ae,0)
a=m.M
if ci==cj{F=ae
goto k
}
goto V
e:a0= *_i32(a,uint32(E<<2)+uint32(_consts[122]))
if a0==0{goto l
}
F=a0
goto k
W:E=5
goto e
Y:E=4
goto e
X:E=2
goto e
m:return
aT:base.MemoryCopy(m,af+a3+1,F,a4)
goto aU
Z:cr= *_i32(a,uint32(a5))
Fn23510(m,H,d,cr)
a=m.M
cs=m.ExcPending
if cs!=0{goto m
}
goto s
goto s
}
func Fn23684(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,j,k,l,n,o,p,q,d,e,B,b,c,C,D,r int32
var E,F,f,s,x,G,H,g,t,y,I,J,h,u,z,K int32
var L,i,v,A,N,O int32
w=0
j=int32(*_u8(a,uint32(l0)))
if j==w{goto e
}
if j&223!=83{goto f
}
k=int32(*_u8(a,uint32(l0)+1))
if k==0{goto g
}
if k&223!=81{goto h
}
l=int32(*_u8(a,uint32(l0)+2))
if l==0{goto i
}
if l&223!=76{goto j
}
n=int32(*_u8(a,uint32(l0)+3))
if n==0{goto k
}
if n&223!=73{goto l
}
o=int32(*_u8(a,uint32(l0)+4))
if o==0{goto m
}
if o&223!=84{goto n
}
p=int32(*_u8(a,uint32(l0)+5))
if p==0{goto o
}
if p&223!=69{goto p
}
q=int32(*_u8(a,uint32(l0)+6))
if q==0{goto q
}
if q==95{goto r
}
d=9155380
e=q+24560192
b:B=int32(*_u8(a,uint32(e)))
b=d
c=B
a:C=int32(*_u8(a,uint32(b)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[123])))
if c!=D{goto c
}
r:r=7
E= *_i32(a,uint32(l1))
F=Fn37990(m,E+r,8656921)
a=m.M
if F==0{goto s
}
i=r
t:v=int32(*_u8(a,uint32(l0+i)))
A=int32(*_u8(a,uint32(i)+uint32(_consts[124])))
if v==A{goto u
}
N=int32(*_u8(a,uint32(v)+uint32(_consts[123])))
O=int32(*_u8(a,uint32(A)+uint32(_consts[123])))
if N!=O{goto c
}
v:i=i+1
goto t
c:return w
e:b=9155374
c=0
goto a
f:d=9155374
e=j+24560192
goto b
g:b=9155375
c=0
goto a
h:d=9155375
e=k+24560192
goto b
i:b=9155376
c=0
goto a
j:d=9155376
e=l+24560192
goto b
k:b=9155377
c=0
goto a
l:d=9155377
e=n+24560192
goto b
m:b=9155378
c=0
goto a
n:d=9155378
e=o+24560192
goto b
o:b=9155379
c=0
goto a
p:d=9155379
e=p+24560192
goto b
q:b=9155380
c=0
goto a
s:f=r
w:s=int32(*_u8(a,uint32(l0+f)))
x=int32(*_u8(a,uint32(f)+uint32(_consts[125])))
if s==x{goto x
}
G=int32(*_u8(a,uint32(s)+uint32(_consts[123])))
H=int32(*_u8(a,uint32(x)+uint32(_consts[123])))
if G!=H{goto y
}
z:f=f+1
goto w
y:if l2==0{goto c
}
g=7
A:t=int32(*_u8(a,uint32(l0+g)))
y=int32(*_u8(a,uint32(g)+uint32(_consts[126])))
if t==y{goto B
}
I=int32(*_u8(a,uint32(t)+uint32(_consts[123])))
J=int32(*_u8(a,uint32(y)+uint32(_consts[123])))
if I==J{goto d
}
h=7
C:u=int32(*_u8(a,uint32(l0+h)))
z=int32(*_u8(a,uint32(h)+uint32(_consts[124])))
if u==z{goto D
}
K=int32(*_u8(a,uint32(u)+uint32(_consts[123])))
L=int32(*_u8(a,uint32(z)+uint32(_consts[123])))
if K!=L{goto c
}
E:h=h+1
goto C
x:if s!=0{goto z
}
return 1
d:g=g+1
goto A
B:if t!=0{goto d
}
return 1
D:if u!=0{goto E
}
return 1
u:if v!=0{goto v
}
return 1
}
func Fn23779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,z,b,P,p,Q,R,S,q,i,T,U,d,A,B,V int32
var j,k,l,W,X,Y,r,s,C,D,t,E,F,Z,G,H int32
var I,n,u,aa,v,o,ab,w,J,K,L,ac,N,ad,O,x int32
var ae,h,af,c,ag,ah,ai,y,aj,ak int32
var e,f int64
g=0
z= *_i32(a,uint32(l0))
b=Fn22872(m,z,53)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if b==0{goto f
}
e=0
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+24)=e
p=0
*_i32(a,uint32(b)+48)=p
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+16)=e
*_u8(a,uint32(b)+52)=uint8(p)
Q=65535
*_u16(a,uint32(b)+34)=uint16(Q)
R=176
*_u8(a,uint32(b))=uint8(R)
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+24)=1
if l3<p{goto c
}
S=int32(*_u16(a,uint32(l1)+32))
if S==l3&65535{goto c
}
q= *_i32(a,uint32(l1)+4)
i=q+l3*12
T=int32(*_u8(a,uint32(l1)+28))
if T&32==0{goto g
}
if l3==0{goto h
}
if 4<=uint32(l3){goto i
}
C=g
D=g
j:t=D*12+q+10
E=C
F=l3&3
k:Z=int32(*_u16(a,uint32(t)))
G=1
H=int32(uint32(Z^-1)>>5)&G+E
I=F-G
if I!=0{t=t+12
E=H
F=I
goto k
}
n=H
d:u=int32(*_u16(a,uint32(i)+10))
if u&32==0{goto l
}
aa=int32(*_u16(a,uint32(l1)+36))
v=aa+(l3-n)
o=u
e:ab=int32(*_u8(a,uint32(i)+5))
*_u8(a,uint32(b)+1)=uint8(ab)
*_i32(a,uint32(b)+28)=l2+base.I32_extend16_s(v)+1
if o&512!=0{goto m
}
ad= *_i32(a,uint32(z)+8)
O= *_i32(a,uint32(ad))
if O==0{goto a
}
x=O
n:ae=Fn37997(m,x)
a=m.M
h=ae&1073741823
if h==0{goto a
}
af= *_i32(a,uint32(l0))
c=Fn22872(m,af,base.I64_extend_i32_u(h+53))
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if c==0{goto a
}
f=0
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c))=f
*_i64(a,uint32(c)+8)=f
*_i32(a,uint32(c)+48)=0
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
ah=65535
*_u16(a,uint32(c)+34)=uint16(ah)
ai=114
*_u8(a,uint32(c))=uint8(ai)
y=c+52
*_i32(a,uint32(c)+8)=y
if h!=0{goto o
}
p: *_i32(a,uint32(c)+24)=1
aj=0
*_u8(a,uint32(y+h))=uint8(aj)
*_i32(a,uint32(c)+12)=b
*_i32(a,uint32(c)+4)=8704
return c
b:return 0
f:return 0
a:return b
c:ak=68
*_u8(a,uint32(b)+1)=uint8(ak)
*_i32(a,uint32(b)+28)=l2
goto a
g:U=int32(*_u16(a,uint32(i)+10))
v=l3
o=U
goto e
h:n=g
goto d
i:d=q+46
A=g
B=g
q:V=int32(*_u16(a,uint32(d-36)))
j= -1
k=5
l=1
W=int32(*_u16(a,uint32(d-24)))
X=int32(*_u16(a,uint32(d-12)))
Y=int32(*_u16(a,uint32(d)))
r=int32(uint32(V^j)>>(uint(k)%32))&l+A+int32(uint32(W^j)>>(uint(k)%32))&l+int32(uint32(X^j)>>(uint(k)%32))&l+int32(uint32(Y^j)>>(uint(k)%32))&l
s=B+4
if l3&32764!=s{d=d+48
A=r
B=s
goto q
}
if l3&3==0{n=r
goto d
}
C=r
D=s
goto j
l:v=n
o=u
goto e
m:w= *_i32(a,uint32(i))
J=Fn37997(m,w)
a=m.M
K=J+w
if o&4!=0{goto r
}
N=K
s:x=N+1
goto n
r:L=1
ac=Fn37997(m,K+L)
a=m.M
N=ac+w+J+L
goto s
o:base.MemoryCopy(m,y,x,h)
goto p
}
func Fn23787(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,K,L,c,N,O,d,A,P,B,Q,e,R,C,S,f int64
var T,q,g,r,U,V,D,k,W,X,Y,Z,E,h,s,aa int32
var ab,F,l,ac,ad,ae,af,t,ag,ah,ai,aj,b,ak,i,u int32
var al,am,G,n,an,ao,ap,aq,j,v,ar,as,H,o,at,au int32
var av,aw,I,J,ax int32
var w,x,y,z float64
_,_,_,_=Z,af,aq,aw
p=0
T= *_i32(a,uint32(l0))
q= *_i32(a,uint32(T)+20)
g= *_i32(a,uint32(l2))
r=int32(*_u16(a,uint32(g)+16))
if r&36!=0{goto f
}
if r&8!=0{goto g
}
if r&18==0{c=p
goto a
}
U= *_i32(a,uint32(g)+8)
if U==0{c=p
goto a
}
V=m.G0
D=16
k=V-D
m.G0=k
*_i64(a,uint32(k)+8)=0
W= *_i32(a,uint32(g)+8)
X= *_i32(a,uint32(g)+12)
Y=int32(*_u8(a,uint32(g)+18))
Z=Fn23037(m,W,k+8,X,Y)
a=m.M
L= *_i64(a,uint32(k)+8)
m.G0=k+D
c=L
a:E=base.I32_wrap_i64(c)
h= *_i32(a,uint32(l2)+4)
s=int32(*_u16(a,uint32(h)+16))
if s&36!=0{goto h
}
if s&8!=0{goto i
}
if s&18==0{d=p
goto b
}
aa= *_i32(a,uint32(h)+8)
if aa==0{d=p
goto b
}
ab=m.G0
F=16
l=ab-F
m.G0=l
*_i64(a,uint32(l)+8)=0
ac= *_i32(a,uint32(h)+8)
ad= *_i32(a,uint32(h)+12)
ae=int32(*_u8(a,uint32(h)+18))
af=Fn23037(m,ac,l+8,ad,ae)
a=m.M
O= *_i64(a,uint32(l)+8)
m.G0=l+F
d=O
b:t=E<<3+48
A=base.I64_extend_i32_u(t)
if q!=0{goto j
}
ai=Fn22859(m,A)
a=m.M
aj=m.ExcPending
if aj!=0{goto e
}
b=ai
k:if b==0{goto l
}
if t!=0{goto m
}
n: *_i32(a,uint32(b))=q
i= *_i32(a,uint32(l2)+8)
u=int32(*_u16(a,uint32(i)+16))
if u&36!=0{goto o
}
if u&8!=0{goto p
}
B=0
if u&18==0{e=B
goto c
}
al= *_i32(a,uint32(i)+8)
if al==0{e=B
goto c
}
am=m.G0
G=16
n=am-G
m.G0=n
*_i64(a,uint32(n)+8)=0
an= *_i32(a,uint32(i)+8)
ao= *_i32(a,uint32(i)+12)
ap=int32(*_u8(a,uint32(i)+18))
aq=Fn23037(m,an,n+8,ao,ap)
a=m.M
Q= *_i64(a,uint32(n)+8)
m.G0=n+G
e=Q
c: *_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)=e
j= *_i32(a,uint32(l2)+12)
v=int32(*_u16(a,uint32(j)+16))
if v&36!=0{goto q
}
if v&8!=0{goto r
}
C=0
if v&18==0{f=C
goto d
}
ar= *_i32(a,uint32(j)+8)
if ar==0{f=C
goto d
}
as=m.G0
H=16
o=as-H
m.G0=o
*_i64(a,uint32(o)+8)=0
at= *_i32(a,uint32(j)+8)
au= *_i32(a,uint32(j)+12)
av=int32(*_u8(a,uint32(j)+18))
aw=Fn23037(m,at,o+8,au,av)
a=m.M
S= *_i64(a,uint32(o)+8)
m.G0=o+H
f=S
d:I=0
*_u8(a,uint32(b)+36)=uint8(I)
*_i32(a,uint32(b)+32)=base.I32_wrap_i64(d)
*_i32(a,uint32(b)+28)=E
*_u32(a,uint32(b)+24)=uint32(f)
J=48
*_i32(a,uint32(b)+40)=b+J
Fn22991(m,l0,b,J,I,15680)
a=m.M
ax=m.ExcPending
if ax!=0{goto e
}
return
f:K= *_i64(a,uint32(g))
c=K
goto a
g:w= *_f64(a,uint32(g))
if base.F64_lt(w,float64(-9.223372036854775e+18))!=0{goto s
}
if base.F64_gt(w,float64(9.223372036854775e+18))!=0{goto t
}
c=base.I64_trunc_sat_f64_s(w)
goto a
s:c=int64(-9223372036854775807-1)
goto a
t:c=9223372036854775807
goto a
h:N= *_i64(a,uint32(h))
d=N
goto b
i:x= *_f64(a,uint32(h))
if base.F64_lt(x,float64(-9.223372036854775e+18))!=0{goto u
}
if base.F64_gt(x,float64(9.223372036854775e+18))!=0{goto v
}
d=base.I64_trunc_sat_f64_s(x)
goto b
u:d=int64(-9223372036854775807-1)
goto b
v:d=9223372036854775807
goto b
j:ag=Fn22872(m,q,A)
a=m.M
ah=m.ExcPending
if ah==0{b=ag
goto k
}
e:return
l:Fn22993(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto e
}
return
m:base.MemoryFill(m,b,int32(0),t)
goto n
o:P= *_i64(a,uint32(i))
e=P
goto c
p:y= *_f64(a,uint32(i))
if base.F64_lt(y,float64(-9.223372036854775e+18))!=0{goto w
}
if base.F64_gt(y,float64(9.223372036854775e+18))!=0{goto x
}
e=base.I64_trunc_sat_f64_s(y)
goto c
w:e=int64(-9223372036854775807-1)
goto c
x:e=9223372036854775807
goto c
q:R= *_i64(a,uint32(j))
f=R
goto d
r:z= *_f64(a,uint32(j))
if base.F64_lt(z,float64(-9.223372036854775e+18))!=0{goto y
}
if base.F64_gt(z,float64(9.223372036854775e+18))!=0{goto z
}
f=base.I64_trunc_sat_f64_s(z)
goto d
y:f=int64(-9223372036854775807-1)
goto d
z:f=9223372036854775807
goto d
}
func Fn24128(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var aF,k,aG,d,L,q,aH,e,N,aI,O,aJ,aK,aL,aM,aN int32
var aO,P,r,aP,aQ,aR,s,aS,aT,Q,R,S,aU,b,aV,aW int32
var c,f,A,T,U,V,B,W,l,X,t,Y,C,Z,aa,D int32
var u,ab,ac,ad,ae,af,ag,aX,ah,g,h,i,E,ai,aj,ak int32
var F,al,n,am,v,an,G,ao,ap,H,w,aq,ar,as,at,au int32
var aY,av,aZ,x,I,a0,aw,a1,a2,a3,J,a4,a5,ax,ay,a6 int32
var a7,a8,a9,ba,j,K,bb,y,az,aA,aB,bc,bd,z,aC,be int32
var bf int32
var o,bg,bh,aD,p,bi,bj,bk,aE int64
aF=m.G0
k=aF-16
m.G0=k
aG= *_i32(a,uint32(l0)+44)
if aG==0{goto h
}
i:m.G0=k+16
return
h:d=l0+44
o=0
j:L=base.I32_wrap_i64(o)
q=L<<5
aH= *_i32(a,uint32(l1)+72)
e=q+aH
N= *_i32(a,uint32(e)+20)
aI= *_i32(a,uint32(l0))
O= *_i32(a,uint32(aI)+120)
if O<=N{goto k
}
a8= *_i32(a,uint32(e)+4)
if a8!=0{goto l
}
y=e
az=1
m:if o==0{goto n
}
aA=y-32
o:bk=int64(*_i32(a,uint32(aA)))
aB=y+16
Fn24057(m,d,aB,base.I64_extend_i32_u(base.B2i32(O<=N)))
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn24057(m,d,aB,bk)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
z=y
aC=az
aE=l2
p:Fn24057(m,d,z+16,aE)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i64(a,uint32(z)+8)=l2
*_i32(a,uint32(z)+4)=1
bf= *_i32(a,uint32(d))
if bf|aC==0{o=o+1
goto j
}
goto i
d:K=0
*_i32(a,uint32(j)+4)=K
*_i32(a,uint32(j)+20)=K
bb= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bb+1
y=j
az=K
goto m
e:bj=int64(*_i32(a,uint32(b)))
Fn24057(m,d,x,bj)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn24057(m,d,x,aD)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i64(a,uint32(b)+40)=aD
*_i32(a,uint32(b)+36)=1
j=b
goto d
l:bi= *_i64(a,uint32(e)+8)
z=e
aC=1
aE=l2-bi
goto p
f: *_i32(a,uint32(d))=7
goto e
k:aJ= *_i32(a,uint32(e)+16)
aK=1
*_u8(a,uint32(aJ))=uint8(aK)
bg=int64(*_i32(a,uint32(e)))
bh=int64(*_u32(a,uint32(l1)))
aL= *_i32(a,uint32(e)+16)
aM= *_i32(a,uint32(e)+20)
Fn24056(m,l0,bg+(o<<31+bh<<37)+68719476736,aL,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+44)
if aO==0{goto q
}
r:aT= *_i32(a,uint32(l1)+72)
j=aT+q
goto d
a:return
g:aV= *_i32(a,uint32(b)+52)
if aV!=0{j=b
goto d
}
aW= *_i32(a,uint32(b)+16)
c=aW+1
f=k+8
A=int32(*_i8(a,uint32(c)))
if 0<=A{goto s
}
T=255
U=A&T
V=int32(*_i8(a,uint32(c)+1))
B=V&T
if 0<=V{goto t
}
W=int32(*_i8(a,uint32(c)+2))
l=(W&127|U<<14)&2080895
if 0<=W{goto u
}
X=int32(*_i8(a,uint32(c)+3))
t=(B<<14|X&127)&2080895
if 0<=X{goto v
}
Y=int32(*_u8(a,uint32(c)+4))
C=Y|l<<14
Z=base.I32_extend8_s(Y)
if 0<=Z{goto w
}
aa=int32(*_i8(a,uint32(c)+5))
D=aa&255|t<<14
u=t|l<<7
if 0<=aa{goto x
}
ab=int32(*_i8(a,uint32(c)+6))
ac=ab&255|C<<14
if 0<=ab{goto y
}
ae=int32(*_i8(a,uint32(c)+7))
af=ae&255|D<<14
ag=ac&2080895
if 0<=ae{goto z
}
aX=int32(*_u8(a,uint32(c)+8))
ah=15
*_i64(a,uint32(f))=base.I64_extend_i32_u(af<<8&532709120|(aX|ag<<(uint(ah)%32)))|base.I64_extend_i32_u(int32(uint32(Z)>>3)&ah|u<<4)<<32
g=9
b:h=g+c
i=k+8
E=int32(*_i8(a,uint32(h)))
if 0<=E{goto A
}
ai=255
aj=E&ai
ak=int32(*_i8(a,uint32(h)+1))
F=ak&ai
if 0<=ak{goto B
}
al=int32(*_i8(a,uint32(h)+2))
n=(al&127|aj<<14)&2080895
if 0<=al{goto C
}
am=int32(*_i8(a,uint32(h)+3))
v=(F<<14|am&127)&2080895
if 0<=am{goto D
}
an=int32(*_u8(a,uint32(h)+4))
G=an|n<<14
ao=base.I32_extend8_s(an)
if 0<=ao{goto E
}
ap=int32(*_i8(a,uint32(h)+5))
H=ap&255|v<<14
w=v|n<<7
if 0<=ap{goto F
}
aq=int32(*_i8(a,uint32(h)+6))
ar=aq&255|G<<14
if 0<=aq{goto G
}
as=int32(*_i8(a,uint32(h)+7))
at=as&255|H<<14
au=ar&2080895
if 0<=as{goto H
}
aY=int32(*_u8(a,uint32(h)+8))
av=15
*_i64(a,uint32(i))=base.I64_extend_i32_u(at<<8&532709120|(aY|au<<(uint(av)%32)))|base.I64_extend_i32_u(int32(uint32(ao)>>3)&av|w<<4)<<32
c:aD= *_i64(a,uint32(k)+8)
aZ= *_i32(a,uint32(b))
*_i32(a,uint32(b)+32)=aZ
x=b+48
I= *_i32(a,uint32(b)+56)
if 9<=uint32(I){goto I
}
if I!=0{goto J
}
aw=64
K:p=base.I64_extend_i32_u(aw)
L:if uint64(p)<9{p=p<<1
goto L
}
a1= *_i32(a,uint32(x))
a2=Fn22857(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto f
}
J=Fn22861(m,a1,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if J==0{goto f
}
*_i32(a,uint32(b)+48)=J
*_u32(a,uint32(b)+56)=uint32(p)
a5= *_i32(a,uint32(b)+52)
ax=J
ay=a5
M:a6=0
*_u8(a,uint32(ax+ay))=uint8(a6)
a7= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=a7+1
goto e
N:Q= *_i32(a,uint32(l1)+68)
R=(r-Q)<<5
if R!=0{goto O
}
P: *_i32(a,uint32(l1)+68)=r
*_i32(a,uint32(l1)+72)=s
S=s+q
aU= *_i32(a,uint32(d))
if aU!=0{j=S
goto d
}
b=S
goto g
q:P= *_i32(a,uint32(l1)+72)
r=L+2
aP= *_i32(a,uint32(l1)+68)
if r<aP{goto Q
}
aQ=Fn22857(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto R
}
S: *_i32(a,uint32(d))=7
goto r
Q:b=P+q
goto g
R:s=Fn22861(m,P,base.I64_extend_i32_u(r<<5))
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if s!=0{goto N
}
goto S
O:base.MemoryFill(m,s+Q<<5,int32(0),R)
goto P
s: *_i64(a,uint32(f))=base.I64_extend_i32_u(A)&255
g=1
goto b
t: *_i64(a,uint32(f))=base.I64_extend_i32_u(U<<7&16256|B)
g=2
goto b
u: *_i64(a,uint32(f))=base.I64_extend_i32_u(l|B<<7&16256)
g=3
goto b
v: *_i64(a,uint32(f))=base.I64_extend_i32_u(t|l<<7)
g=4
goto b
w: *_i64(a,uint32(f))=base.I64_extend_i32_u(C|t<<7)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
g=5
goto b
x: *_i64(a,uint32(f))=base.I64_extend_i32_u(D|C<<7&266354560)|base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
g=6
goto b
y:ad=7
*_i64(a,uint32(f))=base.I64_extend_i32_u(ac&-266354561|D<<(uint(ad)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
g=ad
goto b
z: *_i64(a,uint32(f))=base.I64_extend_i32_u(af&-266354561|ag<<7)|base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
g=8
goto b
A: *_i64(a,uint32(i))=base.I64_extend_i32_u(E)&255
goto c
B: *_i64(a,uint32(i))=base.I64_extend_i32_u(aj<<7&16256|F)
goto c
C: *_i64(a,uint32(i))=base.I64_extend_i32_u(n|F<<7&16256)
goto c
D: *_i64(a,uint32(i))=base.I64_extend_i32_u(v|n<<7)
goto c
E: *_i64(a,uint32(i))=base.I64_extend_i32_u(G|v<<7)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
goto c
F: *_i64(a,uint32(i))=base.I64_extend_i32_u(H|G<<7&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
goto c
G: *_i64(a,uint32(i))=base.I64_extend_i32_u(ar&-266354561|H<<7&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
goto c
H: *_i64(a,uint32(i))=base.I64_extend_i32_u(at&-266354561|au<<7)|base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
goto c
I:a0= *_i32(a,uint32(x))
ax=a0
ay=0
goto M
J:aw=I
goto K
n:aA=l1+4
goto o
}
func Fn24186(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,O,y,am,an,P,ao,ap,l,aq,n,ar,o,b,p,z int32
var Q,q,A,R,S,T,U,V,e,f,B,r,g,s,d,W int32
var X,Y,h,C,D,Z,aa,E,t,as,u,F,G,H,ab,ac int32
var ad,ae,af,i,v,ag,c,at,au,ah,ai,I,J,K,av,aj int32
var w,ak,L,al,j,k,x int32
_,_=as,au
N=l2
O=0
y=Fn37997(m,l1)
a=m.M
if y<=O{x=O
goto b
}
am= *_i32(a,uint32(l0)+140)
an= *_i32(a,uint32(l0)+144)
P=7
ao=Fn22857(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto e
}
if ao!=0{x=P
goto b
}
l=Fn22861(m,an,base.I64_extend_i32_u((y+am)<<2))
a=m.M
aq=m.ExcPending
if aq!=0{goto e
}
if l==0{x=P
goto b
}
n=l1+y
ar= *_i32(a,uint32(l0)+140)
o=l1
b=ar
h:p=o+1
z=int32(*_u8(a,uint32(o)))
if uint32(z)<192{goto i
}
Q=int32(*_u8(a,uint32(z)+uint32(_consts[127])))
if uint32(n)<=uint32(p){e=Q
f=p
goto f
}
q=p
A=Q
R=n-1-o
j:S=int32(*_u8(a,uint32(q)))
if S&192!=128{e=A
f=q
goto f
}
T=S&63|A<<6
U=1
V=R-U
if V!=0{q=q+U
A=T
R=V
goto j
}
e=T
f=n
f:B=65533
if e&-2==65534{s=f
d=B
goto c
}
if uint32(e)<128{s=f
d=B
goto c
}
if e&-2048==55296{s=f
d=B
goto c
}
r=f
g=e
k:if uint32(g)<=127{goto l
}
if 1048575<uint32(g){goto m
}
s=r
d=g
c:W=int32(uint32(d)>>15)&131070
X=int32(*_u16(a,uint32(W)+uint32(_consts[128])))
Y=int32(*_u16(a,uint32(W)+uint32(_consts[129])))
if uint32(X)<=uint32(Y){goto n
}
h=d&65535
C=Y
D=X
Z= -1
o:aa=C+D
E=int32(uint32(aa)>>1)
t=int32(*_u16(a,uint32(aa&-2)+uint32(_consts[130])))
as=base.B2i32(uint32(h)<uint32(t))
if uint32(h)<uint32(t){goto p
}
u=E
q:if uint32(h)<uint32(t){goto r
}
F=D
s:if uint32(h)<uint32(t){goto t
}
G=E+1
u:if G<F{C=G
D=F
Z=u
goto o
}
H=0
if u<H{i=H
goto a
}
ab=u<<1
ac=int32(*_u16(a,uint32(ab)+uint32(_consts[131])))
ad=int32(*_u16(a,uint32(ab)+uint32(_consts[130])))
if uint32(int32(uint32(ac)>>5)+ad)<=uint32(h){i=H
goto a
}
ae=ac&31
if ae!=30{i=ae
goto a
}
if(d-ad)&1!=0{goto v
}
af=9
w:i=af
a:v=s
ag=i
c=d
x:at=int32(*_u8(a,uint32(ag+(l0+148))))
if N==at{j=v
k=b
goto d
}
if 4294967246<=uint32(c-818){goto y
}
z:I=0
if b<=I{w=I
goto g
}
J=l
K=I
A:av= *_i32(a,uint32(J))
if uint32(c)<uint32(av){w=K
goto g
}
aj=K+1
if b!=aj{J=J+4
K=aj
goto A
}
w=b
g:ak=2
L=l+w<<(uint(ak)%32)
al=(b-w)<<(uint(ak)%32)
if al!=0{goto B
}
C: *_i32(a,uint32(L))=c
j=v
k=b+1
d:if uint32(j)<uint32(n){o=j
b=k
goto h
}
*_i32(a,uint32(l0)+140)=k
*_i32(a,uint32(l0)+144)=l
x=0
b:return x
e:return 0
m:v=r
ag=0
c=g
goto x
i:r=p
g=z
goto k
l: *_u8(a,uint32(l0+g))=uint8(N)
j=r
k=b
goto d
n:i=0
goto a
p:u=Z
goto q
r:F=E
goto s
t:G=C
goto u
v:af=5
goto w
y:au=base.B2i32(uint32(c)<800)
if uint32(c)<800{goto D
}
ah=221688
E:if uint32(c)<800{goto F
}
ai= -800
G:if int32(uint32(ah)>>(uint(c+ai)%32))&1!=0{j=v
k=b
goto d
}
goto z
D:ah=134389727
goto E
F:ai= -768
goto G
B:base.MemoryCopy(m,L+4,L,al)
goto C
}
func Fn24191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var z,T,U,V,f,o,e,p,A,q,g,B,W,C,b,r int32
var h,D,X,E,i,s,c,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,F,ai,aj,G,ak,d,H,I,J,k,K,L,t,N,O int32
var u,P,v,w,x,Q,y,al,R,l,j,am,an,ao,ap,aq int32
var ar,as,at,au,av,S,n int32
_,_,_,_=ac,ae,aq,as
z=0
T=m.G0
U=m.G4
if T-U<65536{goto g
}
V=m.G0
f=V+ -64
m.G0=f
if l4<=0{goto h
}
o=z
e=f
p=64
i:A=o+1
if A<l4{goto j
}
q=A
k:g=o
l:B=int32(*_i8(a,uint32(l3+g)))
if B<0{goto m
}
W=int32(*_u8(a,uint32(l0+B)))
if W!=0{goto n
}
C=g+1
if q!=C{g=C
goto l
}
b=q
c:if b==l4{goto o
}
r=b+1
if l4<=r{i=r
s=b
goto d
}
h=r
p:D=int32(*_i8(a,uint32(l3+h)))
if 0<=D{goto q
}
r:E=h+1
if l4!=E{h=E
goto p
}
i=l4
s=l4-1
d:c=i-b
if p<c{goto s
}
d=e
H=p
t:if c<=0{goto e
}
I=b+l3
J=0
if b+1!=i{goto u
}
w=J
v:x=int32(*_u8(a,uint32(w+I)))
if uint32((x-65)&255)<26{goto w
}
Q=x
x: *_u8(a,uint32(w+d))=uint8(Q)
e:y=m.T0[l5].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l1,0,d,c,b,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
R=s+2
if l4<=R{l=y
j=d
goto f
}
if y==0{o=R
e=d
p=H
goto i
}
l=y
j=d
f:if j!=f{goto y
}
z:if l!=101{goto A
}
S=0
B:n=S
b:m.G0=f- -64
return n
g:base.Wasm_trap_unreachable()
for{}
h:n=z
goto b
j:q=l4
goto k
m:b=g
goto c
n:b=g
goto c
o:l=0
j=e
goto f
C:i=h
s=h-1
goto d
q:X=int32(*_u8(a,uint32(l0+D)))
if X==0{goto C
}
goto r
s:if e!=f{goto D
}
E:F=7
ai=Fn22857(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{n=F
goto b
}
G=Fn22859(m,base.I64_extend_i32_u(c)<<1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if G==0{n=F
goto b
}
d=G
H=c<<1
goto t
D:Y= *(*int32)(unsafe.Add(a,_consts[117]))
if Y!=0{goto F
}
G:ag= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[ag].(func(*base.Module,int32))(m,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto E
F:Z= *(*int32)(unsafe.Add(a,_consts[119]))
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,e)
a=m.M
ab=m.ExcPending
if ab==0{ac=28166848
ad= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=ad-aa
ae=28166884
af= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[121]))=af-1
goto G
}
a:return 0
u:k=J
H:K=k+d
L=k+I
t=int32(*_u8(a,uint32(L)))
if uint32((t-65)&255)<26{goto I
}
N=t
J: *_u8(a,uint32(K))=uint8(N)
O=1
u=int32(*_u8(a,uint32(L+O)))
if uint32((u-65)&255)<26{goto K
}
P=u
L: *_u8(a,uint32(K+O))=uint8(P)
v=k+2
if c&2147483646!=v{k=v
goto H
}
if c&1==0{goto e
}
w=v
goto v
I:N=t|32
goto J
K:P=u|32
goto L
w:Q=x|32
goto x
y:am= *(*int32)(unsafe.Add(a,_consts[117]))
if am!=0{goto M
}
N:au= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[au].(func(*base.Module,int32))(m,j)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto z
M:an= *(*int32)(unsafe.Add(a,_consts[119]))
ao=m.T0[an].(func(*base.Module,int32)int32)(m,j)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=28166848
ar= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=ar-ao
as=28166884
at= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[121]))=at-1
goto N
A:S=l
goto B
}
func Fn25388(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,V,b,o,k,p,q,w,W,X,r,c,x,y,Y,f int32
var Z,z,d,g,A,aa,B,ab,C,ac,s,ad,D,E,F,ae int32
var G,H,af,ag,I,J,h,i,K,L,t,l,N,O,n,u int32
var P,Q,R,v,S,ah,ai,aj,T,U,ak,al,e int32
j=0
V=m.G0
b=V-256
m.G0=b
*_i32(a,uint32(l2))=j
*_i32(a,uint32(l1))=j
o=61
k=Fn37997(m,l0)
a=m.M
if k==j{e=o
goto b
}
if k&3!=0{e=o
goto b
}
p=l0+k
q=int32(*_u8(a,uint32(p-1)))
if q!=61{r=j
c=0
goto c
}
w=1
W=int32(*_u8(a,uint32(p-2)))
if W!=61{r=w
c=w
goto c
}
X=int32(*_u8(a,uint32(p-3)))
if X==61{e=o
goto b
}
r=0
c=2
c:x=int32(uint32(k)>>2)
y=x*3-c
Y= *(*int32)(unsafe.Add(a,_consts[132]))
f=m.T0[Y].(func(*base.Module,int32)int32)(m,y+1)
a=m.M
Z=m.ExcPending
if Z!=0{goto d
}
if f==0{goto e
}
base.MemoryFill(m,b,int32(255),int32(256))
base.MemoryCopy(m,b+43,int32(24610352),int32(80))
z=x-base.B2i32(q==61)
if z==0{goto f
}
d=l0
g=f
A=z
g:aa=int32(*_u8(a,uint32(d)))
B=int32(*_u8(a,uint32(b+aa)))
if B==255{goto a
}
ab=int32(*_u8(a,uint32(d+1)))
C=int32(*_u8(a,uint32(b+ab)))
if C==255{goto a
}
ac=int32(*_u8(a,uint32(d+2)))
s=int32(*_u8(a,uint32(b+ac)))
if s==255{goto a
}
ad=int32(*_u8(a,uint32(d+3)))
D=int32(*_u8(a,uint32(b+ad)))
if D==255{goto a
}
E=2
F=6
ae=D|s<<(uint(F)%32)
*_u8(a,uint32(g+E))=uint8(ae)
G=1
H=C<<(uint(F)%32)
af=int32(uint32(H|s)>>(uint(E)%32))
*_u8(a,uint32(g+G))=uint8(af)
ag=int32(uint32(B<<12|H)>>10)
*_u8(a,uint32(g))=uint8(ag)
I=g+3
J=A-G
if J!=0{d=d+4
g=I
A=J
goto g
}
h=d+4
i=I
h:if q==61{goto i
}
T=i
j:U=0
*_u8(a,uint32(T))=uint8(U)
*_i32(a,uint32(l2))=y
*_i32(a,uint32(l1))=f
e=U
b:m.G0=b+256
return e
d:return 0
e:e=27
goto b
a:ak= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[ak].(func(*base.Module,int32))(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto d
}
e=61
goto b
f:h=l0
i=f
goto h
i:K=int32(*_u8(a,uint32(h)))
if K==61{goto k
}
L=int32(*_u8(a,uint32(K+b)))
if L==255{goto a
}
t=L<<6
l=0
l:N=int32(*_u8(a,uint32(h)+1))
if N!=61{goto m
}
if uint32(c)<=uint32(l){goto a
}
n=l+1
u=t
n:P=int32(*_u8(a,uint32(h)+2))
if P!=61{goto o
}
if uint32(c)<=uint32(n){goto a
}
R=n+1
v=u<<6
p:S=int32(*_u8(a,uint32(h)+3))
if S!=61{goto q
}
if uint32(c)<=uint32(R){goto a
}
r:if r!=0{goto s
}
t:aj=int32(uint32(v)>>10)
*_u8(a,uint32(i))=uint8(aj)
T=i+(c^3)
goto j
k:t=0
l=1
goto l
m:O=int32(*_u8(a,uint32(b+N)))
if O==255{goto a
}
n=l
u=t|O
goto n
o:Q=int32(*_u8(a,uint32(b+P)))
if Q==255{goto a
}
R=n
v=u<<6|Q
goto p
q:ah=int32(*_u8(a,uint32(S+b)))
if ah!=255{goto r
}
goto a
s:ai=int32(uint32(v)>>2)
*_u8(a,uint32(i)+1)=uint8(ai)
goto t
}
func Fn25467(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,W,X,Y,A,l,Z,B,e,r,d,n,C,D,f,E int32
var F,s,t,G,aa,ab,ac,ad,H,g,I,ae,af,ag,J,o int32
var ah,ai,u,b,aj,ak,al,h,v,c,K,L,i,N,O,w int32
var x,P,am,an,ao,ap,Q,j,R,aq,ar,as,S,p,k,T int32
var y,U,at,au,av,V,q,aw,ax int32
z=0
W=m.G0
X=m.G4
if W-X<65536{goto f
}
Y=m.G0
m.G0=Y-32
A= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(A+l<<2))
if l1==Z{goto g
}
Fn37790(m,8779288,9124524,140,8874102)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
b:ax=m.G0
m.G0=ax+32
return
g:if l==0{goto h
}
ai= *_i32(a,uint32(l0)+8)
u=ai-1
*_i32(a,uint32(l0)+8)=u
if l!=u{goto i
}
j:goto b
h:B= *_i32(a,uint32(l0)+8)
if B!=0{goto k
}
Fn37790(m,8823940,9124524,125,8689940)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:goto b
k:e=B-1
*_i32(a,uint32(l0)+8)=e
if e!=0{goto m
}
n:goto l
m:r=0
d= *_i32(a,uint32(l0))
n= *_i32(a,uint32(d+e<<2))
*_i32(a,uint32(n))=r
C=int32(uint32(e)>>1)
if C==r{o=r
goto c
}
D= *_i32(a,uint32(l0)+16)
f=0
o:E=1
F=f<<(uint(E)%32)
s=F|E
t=F+2
if uint32(t)<uint32(e){goto p
}
g=s
q:I=d+g<<2
ae= *_i32(a,uint32(I))
af=m.T0[D].(func(*base.Module,int32,int32)int32)(m,ae,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto r
}
J= *_i32(a,uint32(I))
*_i32(a,uint32(J))=f
*_i32(a,uint32(d+f<<2))=J
if uint32(g)<uint32(C){f=g
goto o
}
o=g
c: *_i32(a,uint32(n))=o
*_i32(a,uint32(d+o<<2))=n
goto n
p:G=2
aa= *_i32(a,uint32(d+t<<(uint(G)%32)))
ab= *_i32(a,uint32(d+s<<(uint(G)%32)))
ac=m.T0[D].(func(*base.Module,int32,int32)int32)(m,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto s
}
H=s
t:g=H
goto q
a:return
s:H=t
goto t
r:o=f
goto c
i:b= *_i32(a,uint32(A+u<<2))
*_i32(a,uint32(b))=l
aj= *_i32(a,uint32(l0)+16)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,l1,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
h= *_i32(a,uint32(b))
v= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0))
if ak!=0{goto u
}
if h==0{q=z
goto d
}
k=h
v:T=1
y=int32(uint32(k-T)>>(uint(T)%32))
U=c+y<<2
at= *_i32(a,uint32(U))
au=m.T0[v].(func(*base.Module,int32,int32)int32)(m,b,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto w
}
V= *_i32(a,uint32(U))
*_i32(a,uint32(V))=k
*_i32(a,uint32(c+k<<2))=V
if y!=0{k=y
goto v
}
q=z
d: *_i32(a,uint32(b))=q
*_i32(a,uint32(c+q<<2))=b
goto j
u:K= *_i32(a,uint32(l0)+8)
L=int32(uint32(K)>>1)
if uint32(L)<=uint32(h){goto x
}
i=h
y:N=1
O=i<<(uint(N)%32)
w=O|N
x=O+2
if uint32(x)<uint32(K){goto z
}
j=w
A:R=c+j<<2
aq= *_i32(a,uint32(R))
ar=m.T0[v].(func(*base.Module,int32,int32)int32)(m,aq,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto B
}
S= *_i32(a,uint32(R))
*_i32(a,uint32(S))=i
*_i32(a,uint32(c+i<<2))=S
if uint32(j)<uint32(L){i=j
goto y
}
p=j
e: *_i32(a,uint32(b))=p
*_i32(a,uint32(c+p<<2))=b
goto b
x:p=h
goto e
z:P=2
am= *_i32(a,uint32(c+x<<(uint(P)%32)))
an= *_i32(a,uint32(c+w<<(uint(P)%32)))
ao=m.T0[v].(func(*base.Module,int32,int32)int32)(m,am,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto C
}
Q=w
D:j=Q
goto A
C:Q=x
goto D
B:p=i
goto e
w:q=k
goto d
}
func Fn25872(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,N,b,v,O,P,w,x,Q,R,S,g,T,s,U,V int32
var k,W,c,X,y,z,Y,A,Z,aa,B,ab,ac,C,l,ad int32
var D,i,ae,E,F,n,af,o,p,ag,G,t,q,r,ah,H int32
var u,j,I,ai,aj,ak,J,h,K,al,am,L,an,ao,ap,d int32
var aq,ar,as,at,e int32
_,_,_=O,Q,ar
f=0
N=m.G0
b=N-32
m.G0=b
v= *_i32(a,uint32(l0)+788)
switch v{case 0:goto d
case 1:goto l
default:}
w=1
x=v-w
*_i32(a,uint32(l0)+788)=x
if x!=w{goto d
}
Q=Fn25846(m,l0,l2,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn25816(m,l0,8958652)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e=f
c:m.G0=b+32
return e
d:g=l2+1
T= *_i32(a,uint32(l0)+792)
if uint32(T)<uint32(g){goto e
}
s= *_i32(a,uint32(l0)+820)
if s!=0{goto m
}
n:k=Fn25827(m,l0,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if k==0{goto e
}
if g!=0{goto o
}
p: *_i32(a,uint32(l0)+824)=g
*_i32(a,uint32(l0)+820)=k
c=k
q:Fn25836(m,l0,c,l2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if l2==0{goto f
}
y= *_i32(a,uint32(l0)+220)
z=768
Y=int32(*_u8(a,uint32(l0)+391))
if Y&32!=0{goto r
}
A=base.B2i32(y&2048==0)
s:if A==0{goto f
}
Z= *_i32(a,uint32(l0)+416)
aa=Fn14991(m,Z,c,l2)
a=m.M
*_i32(a,uint32(l0)+416)=aa
f:B=0
ab=Fn25846(m,l0,B,B)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{e=f
goto c
}
C=8998277
if l2==0{d=C
goto b
}
l=0
t:ad=int32(*_u8(a,uint32(l+c)))
if ad==0{i=l
goto u
}
D=l+1
if l2!=D{l=D
goto t
}
i=l2
u:if uint32(i-80)<4294967217{d=C
goto b
}
if uint32(l2)<uint32(i+5){goto v
}
E=8702720
F=i+c
n=int32(*_u8(a,uint32(F)+1))
switch n{case 0:goto g
case 1:goto w
default:d=E
}
b:Fn25816(m,l0,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=f
goto c
l:O=Fn25846(m,l0,l2,0)
a=m.M
P=m.ExcPending
if P==0{e=f
goto c
}
a:return 0
e:ar=Fn25846(m,l0,l2,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn25816(m,l0,8402340)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e=f
goto c
m:U= *_i32(a,uint32(l0)+824)
if uint32(g)<=uint32(U){c=s
goto q
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto n
o:base.MemoryFill(m,k,int32(0),g)
goto p
r:A=base.B2i32(y&z!=z)
goto s
x:e=3
goto c
v:Fn25816(m,l0,9041143)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=f
goto c
g:o=i+3
if uint32(l2)<=uint32(o){t=o
goto h
}
p=o
y:ag=int32(*_u8(a,uint32(p+c)))
if ag==0{t=p
goto h
}
G=p+1
if l2!=G{p=G
goto y
}
t=l2
h:q=t+1
if uint32(l2)<=uint32(q){u=q
goto i
}
r=q
z:ah=int32(*_u8(a,uint32(r+c)))
if ah==0{u=r
goto i
}
H=r+1
if l2!=H{r=H
goto z
}
u=l2
i:j=u+1
if n!=0{goto j
}
if uint32(l2)<uint32(j){goto j
}
*_i32(a,uint32(b)+28)=l2-j
h=c
k:K=j+h
al= *_i32(a,uint32(b)+28)
am=0
*_u8(a,uint32(K+al))=uint8(am)
*_i32(a,uint32(b)+24)=h+q
*_i32(a,uint32(b)+20)=h+o
*_i32(a,uint32(b)+4)=h
if n!=0{goto A
}
L=1
B: *_i32(a,uint32(b))=L
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=K
an= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+16)=an
ao=Fn25890(m,l0,l1,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto x
}
d=8402340
goto b
w:af=int32(*_u8(a,uint32(F)+2))
if af!=0{d=E
goto b
}
goto g
j:I=9041143
if n==0{d=I
goto b
}
if uint32(l2)<=uint32(j){d=I
goto b
}
*_i32(a,uint32(b)+28)= -1
ai=Fn25873(m,l0,l2,j,b+28)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==1{goto C
}
J= *_i32(a,uint32(l0)+256)
if J!=0{d=J
goto b
}
h=c
goto k
C:ak= *_i32(a,uint32(l0)+820)
h=ak
goto k
A:L=2
goto B
}
func Fn27253(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,u,j,c,d,e,f,i,k,I,b,J,K,l,v,w int32
var x,n,y,z,A,o,B,C,D,p,E,F,G,L,N,O int32
var P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,H,q,as int32
var r,s,at,h,t int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int64
g= *_i32(a,uint32(l1))
if g==0{goto d
}
u= *_i32(a,uint32(g)+4)
j= *_i32(a,uint32(g)+12)
c=g+16
d=g+48
e=g+80
f=g+112
i=8
k= *_i32(a,uint32(g)+8)
I= *_i32(a,uint32(l0)+2824)
b= *_i32(a,uint32(I)+228)
J= *_i32(a,uint32(b)+uint32(_consts[134]))
if k!=J{h=i
goto b
}
K= *_i32(a,uint32(b)+uint32(_consts[135]))
if K!=j{h=i
goto b
}
l=0
e:v=l+4
if v==36{goto f
}
w= *_i32(a,uint32(c+l))
if w<=63{goto g
}
h:x=0
i:if x==0{h=i
goto b
}
n=0
j:y=n+4
if y==36{goto k
}
z= *_i32(a,uint32(d+n))
if z<=63{goto l
}
m:A=0
n:if A==0{h=i
goto b
}
o=0
o:B=o+4
if B==36{goto p
}
C= *_i32(a,uint32(f+o))
if C<=8{goto q
}
r:D=0
s:if D==0{h=i
goto b
}
p=0
t:E=p+4
if E==36{goto u
}
F= *_i32(a,uint32(e+p))
if F<=1{goto v
}
w:G=0
x:if G==0{h=i
goto b
}
if u!=0{goto y
}
z: *_i32(a,uint32(b)+uint32(_consts[136]))=0
H=0
*_u8(a,uint32(b)+uint32(_consts[137]))=uint8(H)
t=H
c:return t
d:return 8
b:t=h
goto c
f:x=1
goto i
g:if-63<=w{l=v
goto e
}
goto h
k:A=1
goto n
l:if-63<=z{n=y
goto j
}
goto m
p:D=1
goto s
q:if-8<=C{o=B
goto o
}
goto r
u:G=1
goto x
v:if-1<=F{p=E
goto t
}
goto w
a:q= *_i32(a,uint32(b)+uint32(_consts[138]))
if q!=0{goto A
}
B:r=j*k
s=Fn26111(m,8,r)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[138]))=s
if s==0{t=2
goto c
}
if r!=0{goto C
}
D:au= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+uint32(_consts[139]))=au
av= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+uint32(_consts[140]))=av
aw= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+uint32(_consts[141]))=aw
ax= *_i64(a,uint32(c))
*_i64(a,uint32(b)+uint32(_consts[142]))=ax
ay= *_i64(a,uint32(d)+16)
*_i64(a,uint32(b)+uint32(_consts[143]))=ay
az= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+uint32(_consts[144]))=az
aA= *_i64(a,uint32(d))
*_i64(a,uint32(b)+uint32(_consts[145]))=aA
aB= *_i64(a,uint32(d)+24)
*_i64(a,uint32(b)+uint32(_consts[146]))=aB
aC= *_i64(a,uint32(e))
*_i64(a,uint32(b)+uint32(_consts[147]))=aC
aD= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+uint32(_consts[148]))=aD
aE= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b)+uint32(_consts[149]))=aE
aF= *_i64(a,uint32(e)+8)
*_i64(a,uint32(b)+uint32(_consts[150]))=aF
aG= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+uint32(_consts[151]))=aG
aH= *_i64(a,uint32(f)+16)
*_i64(a,uint32(b)+uint32(_consts[152]))=aH
aI= *_i64(a,uint32(f)+24)
*_i64(a,uint32(b)+uint32(_consts[153]))=aI
aJ= *_i64(a,uint32(f))
*_i64(a,uint32(b)+uint32(_consts[154]))=aJ
at=1
*_u8(a,uint32(b)+uint32(_consts[137]))=uint8(at)
*_i32(a,uint32(b)+uint32(_consts[155]))=k
*_i32(a,uint32(b)+uint32(_consts[156]))=j
h=0
goto b
y:L= *_i32(a,uint32(e)+28)
N= *_i32(a,uint32(e)+24)
O= *_i32(a,uint32(e)+20)
P= *_i32(a,uint32(e)+16)
Q= *_i32(a,uint32(e)+12)
R= *_i32(a,uint32(e)+8)
S= *_i32(a,uint32(e)+4)
T= *_i32(a,uint32(e))
U= *_i32(a,uint32(d)+28)
V= *_i32(a,uint32(d)+24)
W= *_i32(a,uint32(d)+20)
X= *_i32(a,uint32(d)+16)
Y= *_i32(a,uint32(d)+12)
Z= *_i32(a,uint32(d)+8)
aa= *_i32(a,uint32(d)+4)
ab= *_i32(a,uint32(d))
ac= *_i32(a,uint32(c)+28)
ad= *_i32(a,uint32(c)+24)
ae= *_i32(a,uint32(c)+20)
af= *_i32(a,uint32(c)+16)
ag= *_i32(a,uint32(c)+12)
ah= *_i32(a,uint32(c)+8)
ai= *_i32(a,uint32(c)+4)
aj= *_i32(a,uint32(c))
if L|(N|(O|(P|(Q|(R|(S|(T|(U|(V|(W|(X|(Y|(Z|(aa|(ab|(ac|(ad|(ae|(af|(ag|(ah|(ai|aj))))))))))))))))))))))!=0{goto a
}
ak= *_i32(a,uint32(f))
if ak!= -1{goto a
}
al= *_i32(a,uint32(f)+4)
if al!= -1{goto a
}
am= *_i32(a,uint32(f)+8)
if am!= -1{goto a
}
an= *_i32(a,uint32(f)+12)
if an!= -1{goto a
}
ao= *_i32(a,uint32(f)+16)
if ao!= -1{goto a
}
ap= *_i32(a,uint32(f)+20)
if ap!= -1{goto a
}
aq= *_i32(a,uint32(f)+24)
if aq!= -1{goto a
}
ar= *_i32(a,uint32(f)+28)
if ar!= -1{goto a
}
goto z
A:if q!=0{goto E
}
F: *_i32(a,uint32(b)+uint32(_consts[138]))=0
goto B
E:as= *_i32(a,uint32(q-4))
Fn38023(m,as)
a=m.M
goto F
C:base.MemoryCopy(m,s,u,r)
goto D
}
func Fn27452(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var w,W,X,h,x,y,z,A,i,j,e,d,k,B,Y,C int32
var b,D,E,F,l,G,n,o,H,p,Z,aa,f,g,q,r int32
var s,I,c,J,K,L,N,O int32
var ab,t,P,ac,Q,u,R,S,ad,T,v,U,V int64
w=0
W=int32(*_u16(a,uint32(l2)+2))
X=int32(*_u16(a,uint32(l2)))
h=l1<<2
x=base.B2i32(h==w)
if x==w{goto a
}
b:if x==0{goto c
}
d:if l9|l10!=0{goto e
}
n=0
o=l1<<2
H=base.B2i32(o==n)
if H==n{goto f
}
g:if H==0{goto h
}
i:p=1
Z=int32(*_u16(a,uint32(l2)+2))
aa=int32(*_u16(a,uint32(l2)))
f=n
j:g=f
q=l8+f<<1
k:if g<l1{goto l
}
O=f
m: *_u16(a,uint32(l7))=uint16(O)
return
a:base.MemoryFill(m,l4,int32(0),h)
goto b
c:base.MemoryFill(m,l5,int32(0),h)
goto d
e:y=1
z=0
if z<l1{goto n
}
A=z
o:i= -1
j=l8
e=0
p:if e!=A{goto q
}
O=i+1
goto m
n:A=l1
goto o
q:d=int32(*_i16(a,uint32(j)))
k=d<<2
if l9!=0{goto r
}
t=32
s:B= *_i32(a,uint32(l0+k))
if l10!=0{goto t
}
C=32
u:b=B>>31
P=base.I64_extend_i32_s(B^b-b)
D=base.B2i32(d!=0)<<1
E=int32(*_i16(a,uint32(l6+D)))
if base.I64_extend_i32_s(E<<(uint(4-l11)%32))<=t*P{goto v
}
w:G=i
x:i=G
j=j+2
e=e+1
goto p
r:ab=int64(*_u8(a,uint32(d+l9)))
t=ab
goto s
t:Y=int32(*_u8(a,uint32(d+l10)))
C=Y
goto u
v:ac=int64(*_i16(a,uint32(l3+D)))
if d!=0{goto y
}
F=X
z:Q=base.I64_extend_i32_s((y<<(uint(l11)%32)>>(uint(y)%32)+base.I32_extend16_s(F))>>(uint(l11)%32))+P
if Q<= -32768{goto A
}
u=Q
B:if 32767<=u{goto C
}
R=u
D:l=base.I32_wrap_i64(ac*(t*R)>>(uint(base.I64_extend_i32_u(21-l11))%64))
*_i32(a,uint32(l4+k))=b^l-b
*_i32(a,uint32(l5+k))=(C*E+16)>>5*l>>(uint(l11)%32)^b-b
if l!=0{G=e
goto x
}
goto w
y:F=W
goto z
A:u= -32768
goto B
C:R=32767
goto D
f:base.MemoryFill(m,l4,int32(0),o)
goto g
h:base.MemoryFill(m,l5,int32(0),o)
goto i
l:r=int32(*_u16(a,uint32(q)))
s=base.I32_extend16_s(r)<<2
I= *_i32(a,uint32(l0+s))
c=I>>31
S=base.I64_extend_i32_s(I^c-c)
J=base.B2i32(r!=0)<<1
K=int32(*_i16(a,uint32(l6+J)))
if S<<(uint(base.I64_extend_i32_u(l11+p))%64)<base.I64_extend_i32_s(K){goto E
}
ad=int64(*_i16(a,uint32(l3+J)))
if r!=0{goto F
}
L=aa
G:T=S+base.I64_extend_i32_s((p<<(uint(l11)%32)>>(uint(p)%32)+base.I32_extend16_s(L))>>(uint(l11)%32))
if T<= -32768{goto H
}
v=T
I:if 32767<=v{goto J
}
U=v
K:V=ad*U>>(uint(base.I64_extend_i32_u(16-l11))%64)
if V!=0{N=base.I32_wrap_i64(V)
*_i32(a,uint32(l4+s))=c^N-c
*_i32(a,uint32(l5+s))=K*N>>(uint(l11)%32)^c-c
f=g+1
goto j
}
E:g=g+1
q=q+2
goto k
F:L=Z
goto G
H:v= -32768
goto I
J:U=32767
goto K
}
func Fn27619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,T,n,f,e,U,cc,V,v,cd,ce,j,k,cf,w,cg int32
var ch,ci,W,cj,ck,cl,q,X,cm,cn,r,Y,co,cp,cq,cr int32
var Z,cs,ct,cu,cv,cw,cx,aa,cy,cz,ab,cA,s,x,cB,cC int32
var ac,t,l,cD,cE,ad,ae,cF,y,af,cG,cH,z,cI,ag,cJ int32
var ah,ai,cK,aj,cL,ak,o,cM,A,cN,cO,cP,cQ,al,cR,cS int32
var cT,cU,cV,cW,am,an,B,ao,ap,cX,cY,cZ,b,c,p,c0 int32
var aq,c1,c2,c3,c4,ar,c5,as,at,au,c6,av,aw,c7,c8,ax int32
var c9,ay,az,aA,da,db,aB,C,aC,aD,aE,aF,dc,dd,aG,aH int32
var de,aI,df,dg,aJ,aK,aL,dh,di,aM,aN,dj,dk,aO,dl,aP int32
var D,dm,dn,aQ,aR,aS,E,do,dp,aT,aU,dq,aV,dr,ds,dt int32
var du,aW,aX,aY,dv,dw,dx,dy,aZ,a0,dz,dA,a1,dB,a2,F int32
var dC,dD,a3,a4,a5,G,dE,dF,a6,a7,dG,a8,H,a9,dH,ba int32
var bb,bc,I,bd,dI,be,bf,bg,bh,bi,bj,bk,bl,dJ,bm,bn int32
var bo,bp,bq,J,br,bs,bt,K,dK,dL,bu,bv,bw,L,bx,N int32
var dM,dN,by,bz,dO,dP,O,bA,bB,dQ,bC,bD,bE,bF,P,bG int32
var dR,bH,bI,bJ,bK,bL,bM,bN,bO,bP,dS,bQ,dT,bR,dU,dV int32
var bS,dW,dX,bT,dY,dZ,bU,d0,d1,d2,d3,bV,d4,d5,bW,d6 int32
var d7,d8,d9,ea,g,h,eb,ec,ed,bX,i,ee,Q,bY,ef,eg int32
var eh,bZ,b0,b1,b2,ei,b3,b4,ej,ek,R,S,u,el,em,en int32
var eo,ep,eq,b5,er,b6,b7,es,b8 int32
var et,eu,ev,ew,ex,ey,b9,ez,eA,eB,ca,eC,eD,eE,cb,eF int64
var eG,eH,eI,eJ,eK,eL,eM int64
d=l5
T=0
n=m.G0
f=n+ -64
m.G0=f
e= *_i32(a,uint32(l6)+4)
U=e+l0*1336
cc= *_i32(a,uint32(U+252))
V= *_i32(a,uint32(U+268))
v=e+l0*72
cd= *_i32(a,uint32(v)+4)
ce= *_i32(a,uint32(v)+16)
j= *_i32(a,uint32(l6))
*_i32(a,uint32(f)+60)=T
k=e+224
Fn26779(m,j+243744,k,l0,l3,l2,d)
a=m.M
cf=m.ExcPending
if cf!=0{goto d
}
w=ce+l1<<1
cg= *_i32(a,uint32(e)+uint32(_consts[157]))
ch= *_i32(a,uint32(cg))
ci=int32(*_u8(a,uint32(ch)+132))
if ci!=0{goto m
}
ck= *_i32(a,uint32(l6)+16)
cl= *_i32(a,uint32(l6)+12)
q=0
X=base.B2i32(l0!=q)
cm=int32(*_u8(a,uint32(j)+uint32(_consts[158])))
cn= *_i32(a,uint32(e)+uint32(_consts[157]))
r= *_i32(a,uint32(cn))
Y=int32(*_u16(a,uint32(r)+155))
co= *_i32(a,uint32(k+Y&7<<2)+uint32(_consts[159]))
if co!=0{t=q
goto e
}
if int32(1)<<(uint(d)%32)&399376!=0{t=q
goto e
}
if X==0{goto n
}
Z=Y&128
if Z!=0{goto g
}
cs=int32(*_i8(a,uint32(r)+16))
if 0<cs{goto g
}
ct=int32(*_u8(a,uint32(r)+3))
cu=int32(*_u8(a,uint32(ct)+uint32(_consts[160])))
cv=int32(*_u8(a,uint32(cu)+uint32(_consts[161])))
s=cv
x=q
h:cB=Fn27607(m,d,x,cm)
a=m.M
cC= *_i32(a,uint32(cB<<6+s&255<<2)+uint32(_consts[162]))
if cC!=0{goto o
}
ac=0
p:t=ac
e:l=t&255
cD= *_i32(a,uint32(j)+uint32(_consts[163]))
if cD!=1{goto q
}
ae=0
r:cF=int32(*_u8(a,uint32(j)+uint32(_consts[164])))
y=2
af=d<<(uint(y)%32)
cG= *_i32(a,uint32(af)+uint32(_consts[165]))
cH= *_i32(a,uint32(af)+uint32(_consts[166]))
z=e+l0*72
cI= *_i32(a,uint32(z))
ag=int32(*_u8(a,uint32(l4)+uint32(_consts[167])))
cJ= *_i32(a,uint32(z)+24)
ah= *_i32(a,uint32(z)+40)
ai=e+l0*1336
cK= *_i32(a,uint32(ai+252))
aj= *_i32(a,uint32(ai+268))
Fn27598(m,e,cG,cH,cI+(l2*ag+l3)<<3,ag,cJ+(ah*l2+l3)<<(uint(y)%32),ah,cK+(aj*l2+l3)<<(uint(y)%32),aj,l0,l4,l3,l2,ae,cF)
a=m.M
cL=int32(*_u8(a,uint32(l6)+20))
ak=int32(*_u8(a,uint32(l6)+21))
o=n+ -28
*_u8(a,uint32(o)+1)=uint8(d)
*_u8(a,uint32(o))=uint8(l)
cM= *_i32(a,uint32(e)+uint32(_consts[157]))
A= *_i32(a,uint32(cM))
cN=int32(*_u16(a,uint32(A)+155))
cO= *_i32(a,uint32(e+cN&7<<2)+uint32(_consts[168]))
*_i32(a,uint32(o)+4)=cO
cP=int32(*_u8(a,uint32(A)+155))
if cP&128!=0{goto s
}
cQ=int32(*_i8(a,uint32(A)+16))
al=base.B2i32(0<cQ)
t:cR=int32(*_u8(a,uint32(j)+uint32(_consts[158])))
cS=Fn27607(m,d,al,cR)
a=m.M
*_u8(a,uint32(o)+16)=uint8(cS)
cT= *_i32(a,uint32(e)+uint32(_consts[169]))
*_i32(a,uint32(o)+8)=cT
cU= *_i32(a,uint32(e)+uint32(_consts[170]))
cV= *_i32(a,uint32(cU)+140)
*_i32(a,uint32(o)+12)=int32(uint32(cV)>>3)&1
cW= *_i32(a,uint32(j)+uint32(_consts[171]))
am=1
an=0
B=(base.B2i32(cL==an)|base.B2i32(ak!=2))&base.B2i32(ak!=an)
*_i32(a,uint32(f)+28)=B
*_i32(a,uint32(f)+24)=cW
*_u8(a,uint32(f)+12)=uint8(d)
*_i32(a,uint32(f)+8)=int32(base.Ui32(int32(400920))>>(uint(d)%32))&am+int32(base.Ui32(int32(6160))>>(uint(d)%32))&am
*_i64(a,uint32(f)+16)=0
*_i32(a,uint32(f)+32)=B^1
ao=j+244276
ap=n+ -56
cX=Fn27034(m,ao,k,l0,d,l)
a=m.M
*_i32(a,uint32(ap)+8)=cX
cY=Fn27032(m,ao,k,l0,d,l)
a=m.M
*_i32(a,uint32(ap)+12)=cY
Fn27603(m,e,l0,l1,l2,l3,l4,n+-28,n+-56)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto d
}
if B==0{Q=l
goto i
}
b=l3+cl
c=l2+ck
p=0
switch d{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
default:}
bo=1
bp=d<<2
bq= *_i32(a,uint32(bp)+uint32(_consts[172]))
if bq<=bo{goto y
}
J=bq
z:br= *_i32(a,uint32(bp)+uint32(_consts[173]))
bs=0
bt=bs
K=bs
A:dK=int32(*_u8(a,uint32(b+K)))
dL=int32(*_i8(a,uint32(int32(uint32(dK)>>3))+uint32(_consts[174])))
bu=bt+dL
bv=K+1
if J!=bv{bt=bu
K=bv
goto A
}
bw=1
if br<=bw{goto B
}
L=br
C:bx=bu
N=0
D:dM=int32(*_u8(a,uint32(c+N)))
dN=int32(*_i8(a,uint32(int32(uint32(dM)>>3))+uint32(_consts[174])))
by=bx+dN
bz=N+1
if L!=bz{bx=by
N=bz
goto D
}
dO=int32(*_i8(a,uint32(by)+uint32(_consts[175])))
*_i32(a,uint32(f)+4)=dO
if l0==0{goto E
}
bQ=0
switch d-4{case 0:goto F
case 1:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5:goto K
case 6:goto L
case 7:goto M
case 8:goto N
case 9:goto O
case 10:goto P
case 11:goto Q
case 12:goto R
case 13:goto S
case 14:goto T
default:g=bQ
h=bQ
}
a:eb=int32(*_u8(a,uint32(l4)+uint32(_consts[176])))
ec=int32(*_u8(a,uint32(d)+uint32(_consts[177])))
ed=int32(*_u8(a,uint32(ec)+uint32(_consts[176])))
if uint32(ed)<uint32(eb){goto U
}
bX=7
V:i=g+h+bX
b: *_i32(a,uint32(f))=i
ee= *_i32(a,uint32(l6))
Fn27601(m,ee,e,l0,l1,d,l,f,n+-4)
a=m.M
Q=l
i:bY=int32(*_u16(a,uint32(w)))
if bY!=0{goto W
}
bZ=1
X:if l0!=0{goto j
}
if bZ==0{goto j
}
b0=0
b1= *_i32(a,uint32(e)+uint32(_consts[178]))
b2=b1*l2
ei= *_i32(a,uint32(e)+uint32(_consts[179]))
*_u8(a,uint32(b2+ei+l3))=uint8(b0)
if int32(1)<<(uint(d)%32)&399376==b0{goto k
}
b3=2
b4=d<<(uint(b3)%32)
ej= *_i32(a,uint32(b4)+uint32(_consts[173]))
ek= *_i32(a,uint32(b4)+uint32(_consts[172]))
R=l3+b2
S=0
Y:if ej<=S{goto k
}
u=0
Z:if ek<=u{goto aa
}
el= *_i32(a,uint32(e)+uint32(_consts[179]))
em=0
*_u8(a,uint32(el+R+u))=uint8(em)
u=u+4
goto Z
d:return
m:W=0
*_u16(a,uint32(w))=uint16(W)
cj= *_i32(a,uint32(v)+20)
*_u8(a,uint32(cj+l1))=uint8(W)
Q=T
goto i
n:cp= *_i32(a,uint32(e)+uint32(_consts[179]))
cq= *_i32(a,uint32(e)+uint32(_consts[178]))
cr=int32(*_u8(a,uint32(cp+cq*l2+l3)))
t=cr
goto e
g:cw= *_i32(a,uint32(e)+uint32(_consts[179]))
cx= *_i32(a,uint32(e)+uint32(_consts[178]))
aa=k+X*1336
cy= *_i32(a,uint32(aa)+24)
cz= *_i32(a,uint32(aa)+20)
ab=int32(*_u8(a,uint32(int32(int64(cw+cx*(l2<<(uint(cy)%32)))+int64(l3<<(uint(cz)%32))))))
if Z!=0{s=ab
x=1
goto h
}
cA=int32(*_i8(a,uint32(r)+16))
s=ab
x=base.B2i32(0<cA)
goto h
o:ac=s
goto p
q:cE=int32(*_u8(a,uint32(j)+uint32(_consts[180])))
if cE!=1{goto ab
}
ad=0
ac:ae=ad
goto r
ab:ad=l
goto ac
s:al=1
goto t
c:i=0
goto b
x:a2=p
F=p
ad:dC=int32(*_u8(a,uint32(b+F)))
dD=int32(*_i8(a,uint32(int32(uint32(dC)>>3))+uint32(_consts[174])))
a3=a2+dD
a4=F+1
if a4!=8{a2=a3
F=a4
goto ad
}
a5=a3
G=0
ae:dE=int32(*_u8(a,uint32(c+G)))
dF=int32(*_i8(a,uint32(int32(uint32(dE)>>3))+uint32(_consts[174])))
a6=a5+dF
a7=G+1
if a7!=8{a5=a6
G=a7
goto ae
}
dG=int32(*_i8(a,uint32(a6)+uint32(_consts[175])))
*_i32(a,uint32(f)+4)=dG
if l0==0{goto af
}
et= *_i64(a,uint32(b))
bm=10
if uint32((l4-bm)&255)<6{goto ag
}
bn=7
ah:eu= *_i64(a,uint32(c))
i=base.B2i32(et!=0)+bn+base.B2i32(eu!=0)
goto b
w:aP=p
D=p
ai:dm=int32(*_u8(a,uint32(b+D)))
dn=int32(*_i8(a,uint32(int32(uint32(dm)>>3))+uint32(_consts[174])))
aQ=aP+dn
aR=D+1
if aR!=4{aP=aQ
D=aR
goto ai
}
aS=aQ
E=0
aj:do=int32(*_u8(a,uint32(c+E)))
dp=int32(*_i8(a,uint32(int32(uint32(do)>>3))+uint32(_consts[174])))
aT=aS+dp
aU=E+1
if aU!=4{aS=aT
E=aU
goto aj
}
dq=int32(*_i8(a,uint32(aT)+uint32(_consts[175])))
*_i32(a,uint32(f)+4)=dq
if l0==0{goto ak
}
dA= *_i32(a,uint32(b))
if int32(1)<<(uint(l4)%32)&3211136!=0{goto al
}
a1=7
am:dB= *_i32(a,uint32(c))
i=base.B2i32(dA!=0)+a1+base.B2i32(dB!=0)
goto b
v:ay=p
az=1
aA=p
an:da=int32(*_u8(a,uint32(b+aA)))
db=int32(*_i8(a,uint32(int32(uint32(da)>>3))+uint32(_consts[174])))
aB=ay+db
C=1
aC=0
if az&C!=0{ay=aB
az=aC
aA=C
goto an
}
aD=aB
aE=aC
aF=C
ao:dc=int32(*_u8(a,uint32(c+aE)))
dd=int32(*_i8(a,uint32(int32(uint32(dc)>>3))+uint32(_consts[174])))
aG=aD+dd
aH=1
if aF&aH!=0{aD=aG
aE=aH
aF=0
goto ao
}
de=int32(*_i8(a,uint32(aG)+uint32(_consts[175])))
*_i32(a,uint32(f)+4)=de
if l0==0{goto ap
}
dk=int32(*_u16(a,uint32(b)))
if int32(1)<<(uint(l4)%32)&3997680!=0{goto aq
}
aO=7
ar:dl=int32(*_u16(a,uint32(c)))
i=base.B2i32(dk!=0)+aO+base.B2i32(dl!=0)
goto b
u:c0=int32(*_u8(a,uint32(b)))
aq=3
c1=int32(*_i8(a,uint32(int32(uint32(c0)>>(uint(aq)%32)))+uint32(_consts[174])))
c2=int32(*_u8(a,uint32(c)))
c3=int32(*_i8(a,uint32(int32(uint32(c2)>>(uint(aq)%32)))+uint32(_consts[174])))
c4=int32(*_i8(a,uint32(c1+c3)+uint32(_consts[175])))
*_i32(a,uint32(f)+4)=c4
if l0==0{goto as
}
c8=int32(*_u8(a,uint32(b)))
if l4!=0{goto at
}
ax=7
au:c9=int32(*_u8(a,uint32(c)))
i=base.B2i32(c8!=0)+ax+base.B2i32(c9!=0)
goto b
as:if l4==0{goto c
}
ar=4
c5=int32(*_u8(a,uint32(b)))
as=c5&7
if uint32(ar)<=uint32(as){goto av
}
at=as
aw:au=4
c6=int32(*_u8(a,uint32(c)))
av=c6&7
if uint32(au)<=uint32(av){goto ax
}
aw=av
ay:c7=int32(*_u8(a,uint32(at*5+aw)+uint32(_consts[181])))
i=c7
goto b
av:at=ar
goto aw
ax:aw=au
goto ay
at:ax=10
goto au
ap:if l4==3{goto c
}
aI=4
df=int32(*_u8(a,uint32(b)+1))
dg=int32(*_u8(a,uint32(b)))
aJ=(df|dg)&7
if uint32(aI)<=uint32(aJ){goto az
}
aK=aJ
aA:aL=4
dh=int32(*_u8(a,uint32(c)+1))
di=int32(*_u8(a,uint32(c)))
aM=(dh|di)&7
if uint32(aL)<=uint32(aM){goto aB
}
aN=aM
aC:dj=int32(*_u8(a,uint32(aK*5+aN)+uint32(_consts[181])))
i=dj
goto b
az:aK=aI
goto aA
aB:aN=aL
goto aC
aq:aO=10
goto ar
ak:if l4==6{goto c
}
aV=4
dr=int32(*_u8(a,uint32(b)+3))
ds=int32(*_u8(a,uint32(b)+2))
dt=int32(*_u8(a,uint32(b)+1))
du=int32(*_u8(a,uint32(b)))
aW=(dr|(ds|(dt|du)))&7
if uint32(aV)<=uint32(aW){goto aD
}
aX=aW
aE:aY=4
dv=int32(*_u8(a,uint32(c)+3))
dw=int32(*_u8(a,uint32(c)+2))
dx=int32(*_u8(a,uint32(c)+1))
dy=int32(*_u8(a,uint32(c)))
aZ=(dv|(dw|(dx|dy)))&7
if uint32(aY)<=uint32(aZ){goto aF
}
a0=aZ
aG:dz=int32(*_u8(a,uint32(aX*5+a0)+uint32(_consts[181])))
i=dz
goto b
aD:aX=aV
goto aE
aF:a0=aY
goto aG
al:a1=10
goto am
af:if l4==9{goto c
}
a8=0
H=a8
a9=a8
aH:dH=int32(*_u8(a,uint32(b+H)))
ba=a9|dH
bb=H+1
if bb!=8{H=bb
a9=ba
goto aH
}
bc=0
I=bc
bd=bc
aI:dI=int32(*_u8(a,uint32(I+c)))
be=bd|dI
bf=I+1
if bf!=8{I=bf
bd=be
goto aI
}
bg=4
bh=ba&7
if uint32(bg)<=uint32(bh){goto aJ
}
bi=bh
aK:bj=4
bk=be&7
if uint32(bj)<=uint32(bk){goto aL
}
bl=bk
aM:dJ=int32(*_u8(a,uint32(bi*5+bl)+uint32(_consts[181])))
i=dJ
goto b
aJ:bi=bg
goto aK
aL:bl=bj
goto aM
ag:bn=bm
goto ah
y:J=bo
goto z
B:L=bw
goto C
E:dP=int32(*_u8(a,uint32(d)+uint32(_consts[177])))
if l4==dP{goto c
}
O=b
bA=0
bB=J
aN:dQ=int32(*_u8(a,uint32(O)))
bC=bA|dQ
bD=1
bE=bB-bD
if bE!=0{O=O+bD
bA=bC
bB=bE
goto aN
}
bF=0
P=c
bG=L
aO:dR=int32(*_u8(a,uint32(P)))
bH=bF|dR
bI=1
bJ=bG-bI
if bJ!=0{bF=bH
P=P+bI
bG=bJ
goto aO
}
bK=4
bL=bC&7
if uint32(bK)<=uint32(bL){goto aP
}
bM=bL
aQ:bN=4
bO=bH&7
if uint32(bN)<=uint32(bO){goto aR
}
bP=bO
aS:dS=int32(*_u8(a,uint32(bM*5+bP)+uint32(_consts[181])))
i=dS
goto b
aP:bM=bK
goto aQ
aR:bP=bN
goto aS
T:ea= *_i32(a,uint32(c))
eL= *_i64(a,uint32(b)+8)
eM= *_i64(a,uint32(b))
g=base.B2i32(eL|eM!=0)
h=base.B2i32(ea!=0)
goto a
S:d9= *_i32(a,uint32(b))
eJ= *_i64(a,uint32(c)+8)
eK= *_i64(a,uint32(c))
g=base.B2i32(d9!=0)
h=base.B2i32(eJ|eK!=0)
goto a
R:d8=int32(*_u16(a,uint32(c)))
eI= *_i64(a,uint32(b))
g=base.B2i32(eI!=0)
h=base.B2i32(d8!=0)
goto a
Q:eH= *_i64(a,uint32(c))
d7=int32(*_u16(a,uint32(b)))
g=base.B2i32(d7!=0)
h=base.B2i32(eH!=0)
goto a
P:d5=int32(*_u8(a,uint32(c)))
bW=0
d6= *_i32(a,uint32(b))
g=base.B2i32(d6!=bW)
h=base.B2i32(d5!=bW)
goto a
O:d3= *_i32(a,uint32(c))
bV=0
d4=int32(*_u8(a,uint32(b)))
g=base.B2i32(d4!=bV)
h=base.B2i32(d3!=bV)
goto a
N:eE= *_i64(a,uint32(c))
cb=0
eF= *_i64(a,uint32(b)+8)
eG= *_i64(a,uint32(b))
g=base.B2i32(eF|eG!=cb)
h=base.B2i32(eE!=cb)
goto a
M:eB= *_i64(a,uint32(b))
ca=0
eC= *_i64(a,uint32(c)+8)
eD= *_i64(a,uint32(c))
g=base.B2i32(eB!=ca)
h=base.B2i32(eC|eD!=ca)
goto a
F:ex= *_i64(a,uint32(c)+8)
ey= *_i64(a,uint32(c))
b9=0
ez= *_i64(a,uint32(b)+8)
eA= *_i64(a,uint32(b))
g=base.B2i32(ez|eA!=b9)
h=base.B2i32(ex|ey!=b9)
goto a
L:d2= *_i32(a,uint32(c))
ew= *_i64(a,uint32(b))
g=base.B2i32(ew!=0)
h=base.B2i32(d2!=0)
goto a
K:ev= *_i64(a,uint32(c))
d1= *_i32(a,uint32(b))
g=base.B2i32(d1!=0)
h=base.B2i32(ev!=0)
goto a
J:dZ=int32(*_u16(a,uint32(c)))
bU=0
d0= *_i32(a,uint32(b))
g=base.B2i32(d0!=bU)
h=base.B2i32(dZ!=bU)
goto a
I:dX= *_i32(a,uint32(c))
bT=0
dY=int32(*_u16(a,uint32(b)))
g=base.B2i32(dY!=bT)
h=base.B2i32(dX!=bT)
goto a
H:dV=int32(*_u8(a,uint32(c)))
bS=0
dW=int32(*_u16(a,uint32(b)))
g=base.B2i32(dW!=bS)
h=base.B2i32(dV!=bS)
goto a
G:dT=int32(*_u16(a,uint32(c)))
bR=0
dU=int32(*_u8(a,uint32(b)))
g=base.B2i32(dU!=bR)
h=base.B2i32(dT!=bR)
goto a
U:bX=10
goto V
W:ef=int32(*_u8(a,uint32(j)+uint32(_consts[158])))
Fn27063(m,k,cd+l1<<6,Q,d,cc+(l2*V+l3)<<2,V,bY,ef)
a=m.M
eg=m.ExcPending
if eg!=0{goto d
}
eh=int32(*_u16(a,uint32(w)))
bZ=base.B2i32(eh==0)
goto X
f:ep= *_i32(a,uint32(l6)+4)
eq= *_i32(a,uint32(ep+l0*72)+20)
b5=int32(*_u8(a,uint32(eq+l1)))
er= *_i32(a,uint32(l6)+16)
b6=d<<2
b7= *_i32(a,uint32(b6)+uint32(_consts[172]))
if b7!=0{goto aT
}
aU:b8= *_i32(a,uint32(b6)+uint32(_consts[173]))
if b8!=0{goto aV
}
aW:m.G0=f- -64
return
l:en= *_i32(a,uint32(e)+uint32(_consts[182]))
if en==0{goto f
}
Fn26367(m,k,l2,l3,d,l4)
a=m.M
eo=m.ExcPending
if eo!=0{goto d
}
goto f
j:if l0!=0{goto f
}
goto l
k:goto l
aa:R=R+b1<<(uint(b3)%32)
S=S+4
goto Y
aT:es= *_i32(a,uint32(l6)+12)
base.MemoryFill(m,es+l3,b5,b7)
goto aU
aV:base.MemoryFill(m,l2+er,b5,b8)
goto aW
}
func Fn28555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var G,b,H,I,J,K,L,c,d,w,N,O,P,Q,R,e int32
var S,T,U,x,y,z,V,i,p,j,k,q,r,l,f,A int32
var g,W,X,s,h,Y,Z,aa,n int32
var B,C,t,D int64
var o,u,E,v,F,ab,ac,ad,ae,af,ag float64
_,_=K,O
G=m.G0
b=G-80
m.G0=b
*_i64(a,uint32(l0))=0
H=Fn28549(m,b- -64,3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto c
}
c=Fn26111(m,8,72)
a=m.M
d=Fn26111(m,8,l1*l1*24)
a=m.M
if d!=0{goto d
}
w=0
e:if w==0{goto f
}
*_i32(a,uint32(l0)+24)=l3
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+4)=d
x= -1
*_f64(a,uint32(l0)+16)=base.F64_convert_i32_u(int32(int64(x<<(uint(l2)%32))^int64(x)))
y=0
if y<l1{goto g
}
z=y
h:o=base.F64_mul(base.F64_convert_i32_s(l1),float64(0.5))
V= *_i32(a,uint32(b)+64)
i=0
u=float64(0)
i:if i==z{goto j
}
E=base.F64_div(base.F64_sub(u,o),o)
k=0
v=float64(0)
k:if base.B2i32(l1==k)==0{goto l
}
i=i+1
u=base.F64_add(u,float64(1))
goto i
b:m.G0=b+80
return n
a:return 0
c: *_i32(a,uint32(b))=l1
J= *(*int32)(unsafe.Add(a,_consts[101]))
K=Fn37939(m,J,9769836,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
n=0
goto b
d:w=c
goto e
f: *_i32(a,uint32(b)+16)=l1
N= *(*int32)(unsafe.Add(a,_consts[101]))
O=Fn37939(m,N,9769788,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if c!=0{goto m
}
n:if d!=0{goto o
}
p:e=b- -64
S= *_i32(a,uint32(e))
Fn26114(m,S)
a=m.M
T= *_i32(a,uint32(e)+4)
Fn26114(m,T)
a=m.M
U= *_i32(a,uint32(e)+8)
Fn26114(m,U)
a=m.M
B=0
*_i64(a,uint32(e)+8)=B
*_i64(a,uint32(e))=B
n=0
goto b
m:Q= *_i32(a,uint32(c-4))
Fn38023(m,Q)
a=m.M
goto n
o:R= *_i32(a,uint32(d-4))
Fn38023(m,R)
a=m.M
goto p
g:z=l1
goto h
q:g=0
r:if g==24{goto s
}
t=0
*_i64(a,uint32(j)+16)=t
*_i64(a,uint32(j)+8)=t
*_i64(a,uint32(j))=t
*_i64(a,uint32(g+j))=4607182418800017408
W=Fn28548(m,b- -64)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto t
}
n=0
goto b
j:p= *_i32(a,uint32(b)+72)
j= *_i32(a,uint32(b)+68)
goto q
l:q=d+(k+l1*i)*24
*_f64(a,uint32(q))=E
C=4607182418800017408
*_i64(a,uint32(q+16))=C
F=base.F64_div(base.F64_sub(v,o),o)
*_f64(a,uint32(q+8))=F
*_i64(a,uint32(b)+48)=C
*_f64(a,uint32(b)+32)=E
*_f64(a,uint32(b)+40)=F
r=V
l=0
u:if base.B2i32(l==3)!=0{k=k+1
v=base.F64_add(v,float64(1))
goto k
}
ab= *_f64(a,uint32(b+32+l<<3))
f=0
v:if base.B2i32(f==24)!=0{r=r+24
l=l+1
goto u
}
A=f+r
ac= *_f64(a,uint32(b+32+f))
ad= *_f64(a,uint32(A))
*_f64(a,uint32(A))=base.F64_add(base.F64_mul(ab,ac),ad)
f=f+8
goto v
s:h=b- -64
Y= *_i32(a,uint32(h))
Fn26114(m,Y)
a=m.M
Z= *_i32(a,uint32(h)+4)
Fn26114(m,Z)
a=m.M
aa= *_i32(a,uint32(h)+8)
Fn26114(m,aa)
a=m.M
D=0
*_i64(a,uint32(h)+8)=D
*_i64(a,uint32(h))=D
n=1
goto b
t:s=g+c
ae= *_f64(a,uint32(p))
*_f64(a,uint32(s))=ae
af= *_f64(a,uint32(p)+8)
*_f64(a,uint32(s+24))=af
ag= *_f64(a,uint32(p)+16)
*_f64(a,uint32(s+48))=ag
g=g+8
goto r
}
func Fn29644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var ac,b,t,u,v,w,x,y,z,A,ad,ae,B,C,af,D int32
var E,F,ag,ah,G,H,o,g,h,p,I,J,K,L,ai,N int32
var O,q,i,j,k,r,aj,P,s,Q,R,l,ak,al,S,T int32
var U,am,an,ao,ap,aq,V,ar,as,at,n,au,W,X,Y,Z int32
var av,aw int32
var aa,c,d,ab,e,f int64
ac=m.G0
b=ac-16
m.G0=b
t= *_i32(a,uint32(l1)+68)
u=int32(*_i16(a,uint32(t)+2))
v=1
w= *_i32(a,uint32(l0)+uint32(_consts[183]))
if w<481{goto f
}
x=v
g:y= *_i32(a,uint32(l0)+uint32(_consts[184]))
if 641<=y{goto h
}
z=x
i:A=l10>>31
ad=int32(*_u8(a,uint32(l2)+uint32(_consts[185])))
ae=int32(*_u8(a,uint32(l2)+uint32(_consts[186])))
B=ad+ae
if uint32(int32(uint32(l10^A-A)>>(uint(B)%32)))<5{goto j
}
C=0
k:af= *_i32(a,uint32(l0)+uint32(_consts[187]))
if 7<af{goto l
}
D=0
m:aa=base.I64_extend_i32_u(int32(uint32(u*u)>>6)<<(uint(D)%32))
E= *_i32(a,uint32(l0)+uint32(_consts[188]))
if E!=0{goto n
}
c=aa
o:F=int32(*_i16(a,uint32(t)))
d=base.I64_extend_i32_u(int32(uint32(F*F)>>6))<<(uint(base.I64_extend_i32_u(base.B2i32(E!=0)))%64)
if w*y<921600{e=c
f=d
goto a
}
ag= *_i32(a,uint32(l0)+uint32(_consts[189]))
if ag==1{e=c
f=d
goto a
}
ah= *_i32(a,uint32(l1)+uint32(_consts[190]))
if uint32(ah)<3{e=c
f=d
goto a
}
if uint32(int32(uint32(l12)>>(uint(B)%32)))<1001{e=c
f=d
goto a
}
ab=4
e=int64(uint64(c)>>(uint(ab)%64))
f=int64(uint64(d)>>(uint(ab)%64))
a:G=0
if G<l7{goto p
}
H=G
q:o=H+1
g=l8
h=l9
d:p=o-1
if p!=0{goto r
}
*_i64(a,uint32(b)+8)=0
O=0
q=O
i= -2672
j=151294
k=O
s:if i==0{goto c
}
r=b+8+k
*_i32(a,uint32(r))=1
aj=int32(*_u8(a,uint32(l1+j)))
if aj!=0{goto t
}
u:q=q+72
i=i+1336
j=j+1
k=k+4
goto s
f:x=2
goto g
h:z=v
goto i
j:C=z
goto k
l:D=C
goto m
n:c=aa<<2
goto o
p:H=l7
goto q
b:m.G0=b+16
return
r:I= *_i32(a,uint32(h))
if e<=base.I64_extend_i32_u(I){goto v
}
J=0
w:if J!=0{goto b
}
K=4
L=h+K
ai= *_i32(a,uint32(g))
N=g+K
if l11==l12{o=p
g=N
h=L
goto d
}
if base.I64_extend_i32_u(ai-I)<f{o=p
g=N
h=L
goto d
}
goto b
v:J=l11
goto w
x:av= *_i32(a,uint32(b)+12)
aw= *_i32(a,uint32(b)+8)
if av&aw==0{goto b
}
*_i32(a,uint32(l6))=1
goto b
c:goto x
t:P=0
*_i32(a,uint32(r))=P
s=l1+q
Q= *_i32(a,uint32(s+140))
R=int32(*_i16(a,uint32(Q)))
l=l3+i
ak= *_i32(a,uint32(l+4032))
al= *_i32(a,uint32(l+4028))
S=int32(*_i16(a,uint32(Q)+2))
T= *_i32(a,uint32(l0)+uint32(_consts[188]))
U=j-151293
Fn29655(m,l0+243744,l3,l4,l5,P,l2,U,U)
a=m.M
am=m.ExcPending
if am!=0{goto e
}
an= *_i32(a,uint32(s+96))
ao= *_i32(a,uint32(s+112))
ap= *_i32(a,uint32(l+4036))
aq= *_i32(a,uint32(l+4052))
V=k+b
ar= *_i32(a,uint32(l0))
as=int32(*_u8(a,uint32(ak+(l2<<2+24791040+al<<1))))
at= *_i32(a,uint32(ar+as*56)+uint32(_consts[191]))
n=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,an,ao,ap,aq,V)
a=m.M
au=m.ExcPending
if au!=0{goto e
}
if T!=0{goto y
}
W=3
z:if n!=0{goto A
}
X=0
B:if X!=0{goto c
}
Y= *_i32(a,uint32(V))
if n!=Y{goto C
}
D: *_i32(a,uint32(r))=1
goto u
e:return
y:W=5
goto z
A:X=base.B2i32(uint32(int32(uint32(S*S)>>(uint(W)%32)))<=uint32(n))
goto B
C:if T!=0{goto E
}
Z=3
F:if uint32(int32(uint32(R*R)>>(uint(Z)%32)))<=uint32(Y-n){goto c
}
goto D
E:Z=4
goto F
}
func Fn29947(m*base.Module){a:=m.M
var d,s,c,b,e,f,g,h,i,j,k,l,n,o,p,q int32
var r int32
d= *(*int32)(unsafe.Add(a,_consts[192]))
s= *(*int32)(unsafe.Add(a,_consts[193]))
if d!=s{c=18890
*(*int32)(unsafe.Add(a,_consts[194]))=c
*(*int32)(unsafe.Add(a,_consts[195]))=c
*(*int32)(unsafe.Add(a,_consts[196]))=18891
*(*int32)(unsafe.Add(a,_consts[197]))=18892
*(*int32)(unsafe.Add(a,_consts[198]))=18893
*(*int32)(unsafe.Add(a,_consts[199]))=18894
*(*int32)(unsafe.Add(a,_consts[200]))=18895
*(*int32)(unsafe.Add(a,_consts[201]))=18896
*(*int32)(unsafe.Add(a,_consts[202]))=18897
*(*int32)(unsafe.Add(a,_consts[203]))=18898
*(*int32)(unsafe.Add(a,_consts[204]))=18899
*(*int32)(unsafe.Add(a,_consts[205]))=18900
*(*int32)(unsafe.Add(a,_consts[206]))=18901
*(*int32)(unsafe.Add(a,_consts[207]))=18902
*(*int32)(unsafe.Add(a,_consts[208]))=18903
*(*int32)(unsafe.Add(a,_consts[209]))=c
b=18904
*(*int32)(unsafe.Add(a,_consts[210]))=b
*(*int32)(unsafe.Add(a,_consts[211]))=b
e=18905
*(*int32)(unsafe.Add(a,_consts[212]))=e
f=18906
*(*int32)(unsafe.Add(a,_consts[213]))=f
g=18907
*(*int32)(unsafe.Add(a,_consts[214]))=g
h=18908
*(*int32)(unsafe.Add(a,_consts[215]))=h
i=18909
*(*int32)(unsafe.Add(a,_consts[216]))=i
j=18910
*(*int32)(unsafe.Add(a,_consts[217]))=j
k=18911
*(*int32)(unsafe.Add(a,_consts[218]))=k
l=18912
*(*int32)(unsafe.Add(a,_consts[219]))=l
n=18913
*(*int32)(unsafe.Add(a,_consts[220]))=n
o=18914
*(*int32)(unsafe.Add(a,_consts[221]))=o
p=18915
*(*int32)(unsafe.Add(a,_consts[222]))=p
q=18916
*(*int32)(unsafe.Add(a,_consts[223]))=q
r=18917
*(*int32)(unsafe.Add(a,_consts[224]))=r
*(*int32)(unsafe.Add(a,_consts[225]))=b
*(*int32)(unsafe.Add(a,_consts[226]))=b
*(*int32)(unsafe.Add(a,_consts[227]))=b
*(*int32)(unsafe.Add(a,_consts[228]))=e
*(*int32)(unsafe.Add(a,_consts[229]))=f
*(*int32)(unsafe.Add(a,_consts[230]))=g
*(*int32)(unsafe.Add(a,_consts[231]))=h
*(*int32)(unsafe.Add(a,_consts[232]))=i
*(*int32)(unsafe.Add(a,_consts[233]))=j
*(*int32)(unsafe.Add(a,_consts[234]))=k
*(*int32)(unsafe.Add(a,_consts[235]))=l
*(*int32)(unsafe.Add(a,_consts[236]))=n
*(*int32)(unsafe.Add(a,_consts[237]))=o
*(*int32)(unsafe.Add(a,_consts[238]))=p
*(*int32)(unsafe.Add(a,_consts[239]))=q
*(*int32)(unsafe.Add(a,_consts[240]))=r
*(*int32)(unsafe.Add(a,_consts[241]))=b
*(*int32)(unsafe.Add(a,_consts[242]))=18918
*(*int32)(unsafe.Add(a,_consts[243]))=18919
*(*int32)(unsafe.Add(a,_consts[244]))=18920
*(*int32)(unsafe.Add(a,_consts[245]))=18921
*(*int32)(unsafe.Add(a,_consts[246]))=18922
*(*int32)(unsafe.Add(a,_consts[247]))=18923
*(*int32)(unsafe.Add(a,_consts[248]))=18924
*(*int32)(unsafe.Add(a,_consts[249]))=18925
*(*int32)(unsafe.Add(a,_consts[250]))=18926
*(*int32)(unsafe.Add(a,_consts[193]))=d
}else{}
return
}
func Fn30064(m*base.Module,l0 int32){a:=m.M
var c,o,p,q,r,s,t,u,v,w,x,y,z,A,B,C int32
var D,h,E,F,b,G,H,I,J,K,L,N,O,P,Q,R int32
var S,T,U,V,g,W,X,Y,Z,aa,ab,i,j,f,e,d int32
var k,l,n int32
*_i32(a,uint32(l0)+88)=0
*_i32(a,uint32(l0)+84)=l0+61
c= *_i32(a,uint32(l0)+308)
o=int32(*_u8(a,uint32(c)+15))
*_u8(a,uint32(l0)+44)=uint8(o)
p=int32(*_u8(a,uint32(c)+14))
*_u8(a,uint32(l0)+45)=uint8(p)
q=int32(*_u8(a,uint32(c)+13))
*_u8(a,uint32(l0)+46)=uint8(q)
r=int32(*_u8(a,uint32(c)+12))
*_u8(a,uint32(l0)+47)=uint8(r)
s=int32(*_u8(a,uint32(c)+11))
*_u8(a,uint32(l0)+48)=uint8(s)
t=int32(*_u8(a,uint32(c)+10))
*_u8(a,uint32(l0)+49)=uint8(t)
u=int32(*_u8(a,uint32(c)+9))
*_u8(a,uint32(l0)+50)=uint8(u)
v=int32(*_u8(a,uint32(c)+8))
*_u8(a,uint32(l0)+51)=uint8(v)
w=int32(*_u8(a,uint32(c)+7))
*_u8(a,uint32(l0)+52)=uint8(w)
x=int32(*_u8(a,uint32(c)+6))
*_u8(a,uint32(l0)+53)=uint8(x)
y=int32(*_u8(a,uint32(c)+5))
*_u8(a,uint32(l0)+54)=uint8(y)
z=int32(*_u8(a,uint32(c)+4))
*_u8(a,uint32(l0)+55)=uint8(z)
A=int32(*_u8(a,uint32(c)+3))
*_u8(a,uint32(l0)+56)=uint8(A)
B=int32(*_u8(a,uint32(c)+2))
*_u8(a,uint32(l0)+57)=uint8(B)
C=int32(*_u8(a,uint32(c)+1))
*_u8(a,uint32(l0)+58)=uint8(C)
D=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(l0)+59)=uint8(D)
h=1
E=int32(*_u8(a,uint32(c-h)))
*_u8(a,uint32(l0)+60)=uint8(E)
F= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(l0)+320)
G=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l0)+61)=uint8(G)
H=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(l0)+62)=uint8(H)
I=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(l0)+63)=uint8(I)
J=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(l0)+64)=uint8(J)
K=int32(*_u8(a,uint32(b)+4))
*_u8(a,uint32(l0)+65)=uint8(K)
L=int32(*_u8(a,uint32(b)+5))
*_u8(a,uint32(l0)+66)=uint8(L)
N=int32(*_u8(a,uint32(b)+6))
*_u8(a,uint32(l0)+67)=uint8(N)
O=int32(*_u8(a,uint32(b)+7))
*_u8(a,uint32(l0)+68)=uint8(O)
P=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(l0)+69)=uint8(P)
Q=int32(*_u8(a,uint32(b)+9))
*_u8(a,uint32(l0)+70)=uint8(Q)
R=int32(*_u8(a,uint32(b)+10))
*_u8(a,uint32(l0)+71)=uint8(R)
S=int32(*_u8(a,uint32(b)+11))
*_u8(a,uint32(l0)+72)=uint8(S)
T=int32(*_u8(a,uint32(b)+12))
*_u8(a,uint32(l0)+73)=uint8(T)
U=int32(*_u8(a,uint32(b)+13))
*_u8(a,uint32(l0)+74)=uint8(U)
V=int32(*_u8(a,uint32(b)+14))
*_u8(a,uint32(l0)+75)=uint8(V)
g=int32(*_u8(a,uint32(b)+15))
*_u8(a,uint32(l0)+76)=uint8(g)
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(F)+40)
if X-h<=W{*_u8(a,uint32(l0)+79)=uint8(g)
*_u8(a,uint32(l0)+78)=uint8(g)
*_u8(a,uint32(l0)+77)=uint8(g)
i=g
}else{Y=int32(*_u8(a,uint32(b)+16))
*_u8(a,uint32(l0)+77)=uint8(Y)
Z=int32(*_u8(a,uint32(b)+17))
*_u8(a,uint32(l0)+78)=uint8(Z)
aa=int32(*_u8(a,uint32(b)+18))
*_u8(a,uint32(l0)+79)=uint8(aa)
ab=int32(*_u8(a,uint32(b)+19))
i=ab
}
*_u8(a,uint32(l0)+80)=uint8(i)
j= *_i32(a,uint32(l0)+40)
f= *_i32(a,uint32(j-4))
e= *_i32(a,uint32(j))
d=1
*_i32(a,uint32(l0)+124)=int32(uint32(e)>>24)&d
k=23
*_i32(a,uint32(l0)+120)=int32(uint32(e)>>(uint(k)%32))&d
*_i32(a,uint32(l0)+116)=int32(uint32(e)>>22)&d
l=19
*_i32(a,uint32(l0)+112)=int32(uint32(e)>>(uint(l)%32))&d
*_i32(a,uint32(l0)+108)=int32(uint32(e)>>18)&d
n=15
*_i32(a,uint32(l0)+104)=int32(uint32(e)>>(uint(n)%32))&d
*_i32(a,uint32(l0)+100)=int32(uint32(e)>>14)&d
*_i32(a,uint32(l0)+96)=int32(uint32(e)>>13)&d
*_i32(a,uint32(l0)+92)=int32(uint32(e)>>12)&d
*_i32(a,uint32(l0)+156)=int32(uint32(f)>>(uint(k)%32))&d
*_i32(a,uint32(l0)+152)=int32(uint32(f)>>21)&d
*_i32(a,uint32(l0)+148)=int32(uint32(f)>>(uint(l)%32))&d
*_i32(a,uint32(l0)+144)=int32(uint32(f)>>17)&d
*_i32(a,uint32(l0)+140)=int32(uint32(f)>>(uint(n)%32))&d
*_i32(a,uint32(l0)+136)=int32(uint32(f)>>11)&d
*_i32(a,uint32(l0)+132)=int32(uint32(f)>>7)&d
*_i32(a,uint32(l0)+128)=int32(uint32(f)>>3)&d
return
}
func Fn30115(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,W,u,v,w,X,b,i,x,y,z,l,h,A,B int32
var C,D,E,F,n,Y,G,Z,H,o,p,aa,I,q,J,K int32
var L,N,O,ab,ac,j,P,ad,d,Q,R,S,ae,e,r,T int32
var af,f,ag,ah int32
var k,ai,U,V,c,g int64
_=W
s=int32(4)<<(uint(l1)%32)
t=4467
W=base.B2i32(0<l1)
if 0<l1{goto c
}
u=t
d:k=base.I64_extend_i32_u(u*l0+12)
v=1
w=0
if k!=0{goto e
}
f:X=Fn38022(m,v*base.I32_wrap_i64(k))
a=m.M
b=X
b:if b==0{goto a
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=l0
i=b+12
*_i32(a,uint32(b)+8)=i
if l0<=0{goto a
}
x=i+l0<<2
y=l0-1
if y==0{goto g
}
z=4432
if 0<l1{goto h
}
l=z
i:h=4
A=x
B=i
C=0
j:D=4
E=31
F= -32
n=(A+E)&F
*_i32(a,uint32(h+B-D))=n
Y= *_i32(a,uint32(b)+8)
G=Y+h
Z= *_i32(a,uint32(G-D))
H=3312
*_i32(a,uint32(Z))=n+H
o=(n+l+E)&F
*_i32(a,uint32(G))=o
p= *_i32(a,uint32(b)+8)
aa= *_i32(a,uint32(p+h))
*_i32(a,uint32(aa))=o+H
I=o+l
q=C+2
if l0&2147483646!=q{h=h+8
A=I
B=p
C=q
goto j
}
if l0&1==0{goto k
}
J=I
K=p
L=q
l:N=L<<2
O=(J+31)& -32
*_i32(a,uint32(K+N))=O
ab= *_i32(a,uint32(b)+8)
ac= *_i32(a,uint32(ab+N))
*_i32(a,uint32(ac))=O+3312
k:if y==0{goto m
}
j=4
P=0
n:ad= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(ad+j-4))
V= -1
*_i64(a,uint32(d)+3240)=V
Q=65535
*_u16(a,uint32(d)+3248)=uint16(Q)
R=16843009
*_i32(a,uint32(d)+3304)=R
S=1
*_u8(a,uint32(d)+3308)=uint8(S)
c=0
*_i64(a,uint32(d)+3256)=c
*_i64(a,uint32(d)+3264)=c
*_i64(a,uint32(d)+3272)=c
*_i64(a,uint32(d)+3280)=c
*_i64(a,uint32(d)+3288)=c
*_i64(a,uint32(d)+3296)=c
*_i32(a,uint32(d)+3236)=l1
ae= *_i32(a,uint32(b)+8)
e= *_i32(a,uint32(ae+j))
*_i64(a,uint32(e)+3240)=V
*_u16(a,uint32(e)+3248)=uint16(Q)
*_i32(a,uint32(e)+3304)=R
*_u8(a,uint32(e)+3308)=uint8(S)
*_i64(a,uint32(e)+3256)=c
*_i64(a,uint32(e)+3264)=c
*_i64(a,uint32(e)+3272)=c
*_i64(a,uint32(e)+3280)=c
*_i64(a,uint32(e)+3288)=c
*_i64(a,uint32(e)+3296)=c
*_i32(a,uint32(e)+3236)=l1
r=P+2
if l0&2147483646!=r{j=j+8
P=r
goto n
}
if l0&1==0{goto a
}
T=r
o:af= *_i32(a,uint32(b)+8)
f= *_i32(a,uint32(af+T<<2))
*_i64(a,uint32(f)+3240)= -1
*_i32(a,uint32(f)+3236)=l1
ag=65535
*_u16(a,uint32(f)+3248)=uint16(ag)
*_i32(a,uint32(f)+3304)=16843009
ah=1
*_u8(a,uint32(f)+3308)=uint8(ah)
g=0
*_i64(a,uint32(f)+3256)=g
*_i64(a,uint32(f)+3264)=g
*_i64(a,uint32(f)+3272)=g
*_i64(a,uint32(f)+3280)=g
*_i64(a,uint32(f)+3288)=g
*_i64(a,uint32(f)+3296)=g
a:return b
c:u=int32(int64(s)+int64(t))
goto d
e:ai=base.I64_div_u_s(int64(2147418112),k)
U=base.I64_extend_i32_u(v)
if 4294967295<uint64(k*U){b=w
goto b
}
if uint64(ai)<uint64(U){b=w
goto b
}
goto f
g:J=x
K=i
L=0
goto l
h:l=int32(int64(s)+int64(z))
goto i
m:T=0
goto o
}
func Fn30262(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,b,s,L,N,l,t,O,d,g,P,n,c,o int32
var Q,R,S,p,h,q,T,U,V,u,v,W,w,x,X,i int32
var y,f,r,j,Y,k,z,A,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,B,C,D,ak,al,am,an,ao,ap,aq,ar,E,F int32
var as,at,e,au,av,G,aw,ax,ay,az,H,aA int32
I=m.G0
J=m.G4
if I-J<65536{goto e
}
K=m.G0
m.G0=K-32
b= *_i32(a,uint32(l0)+344)
s= *_i32(a,uint32(b)+24)
L= *_i32(a,uint32(b)+28)
if s<L{goto f
}
e=b
g:au= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=au+1
av= *_i32(a,uint32(l0)+244)
if 2<=av{goto h
}
G= *_i32(a,uint32(l0)+248)
aw= *_i32(a,uint32(e)+16)
ax= *_i32(a,uint32(l0)+240)
if uint32(aw)<uint32(ax-1){goto i
}
az= *_i32(a,uint32(G)+72)
*_i32(a,uint32(e)+28)=az
b: *_i64(a,uint32(e)+20)=0
H=1
j:aA=m.G0
m.G0=aA+32
return H
e:base.Wasm_trap_unreachable()
for{}
f:N= *_i32(a,uint32(l0)+240)
l=b+112
t= *_i32(a,uint32(l0)+360)
O= *_i32(a,uint32(b)+20)
d=O
g=s
k:if d!=0{goto c
}
P= *_i32(a,uint32(l0)+244)
if P<=0{goto c
}
n=0
l:c= *_i32(a,uint32(l0+248+n<<2))
o= *_i32(a,uint32(c)+4)
Q= *_i32(a,uint32(b)+16)
if uint32(Q)<uint32(N-1){goto m
}
S= *_i32(a,uint32(c)+32)
p= *_i32(a,uint32(c)+12)
h=base.I32_rem_u_s(S,p)
if h==0{i=p
goto d
}
if h<p{goto n
}
o:i=h
d:if 0<i{goto p
}
q:D=n+1
ak= *_i32(a,uint32(l0)+244)
if D<ak{n=D
goto l
}
c:al= *_i32(a,uint32(l0)+264)
am= *_i32(a,uint32(l0)+364)
an= *_i32(a,uint32(am)+8)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l,g,d,al-d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+264)
if ao!=aq-d{goto r
}
E=0
*_i32(a,uint32(b)+20)=E
F=g+1
as= *_i32(a,uint32(b)+28)
if F<as{d=E
g=F
goto k
}
at= *_i32(a,uint32(l0)+344)
e=at
goto g
m:R= *_i32(a,uint32(c)+12)
i=R
goto d
n:q=h
s:T= *_i32(a,uint32(l+o<<2))
U= *_i32(a,uint32(T+q<<2))
V= *_i32(a,uint32(c)+28)
u= *_i32(a,uint32(c)+8)
v=V+u-1
W=base.I32_rem_s(v,u)
w=(v-W)<<2
if w!=0{goto t
}
u:x=q+1
X= *_i32(a,uint32(c)+12)
if x<X{q=x
goto s
}
goto o
t:base.MemoryFill(m,U,int32(0),w)
goto u
p:y= *_i32(a,uint32(c)+28)
f=o<<2
r=f+(b+72)
j=f+(b+32)
Y= *_i32(a,uint32(j))
k=0
z=i
A=Y
v:Z= *_i32(a,uint32(l1+f))
aa= *_i32(a,uint32(Z+k))
ab= *_i32(a,uint32(t)+92)
m.T0[ab].(func(*base.Module,int32,int32,int32,int32))(m,l0,aa,A,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(j))
ae= *_i32(a,uint32(r))
af= *_i32(a,uint32(l+f))
ag= *_i32(a,uint32(af+k))
ah= *_i32(a,uint32(f+(t+12)))
m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l0,o,ad,ae,ag,y)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(j))
B= *_i32(a,uint32(r))
*_i32(a,uint32(j))=B
*_i32(a,uint32(r))=aj
C=z-1
if C!=0{k=k+4
z=C
A=B
goto v
}
goto q
a:return 0
r: *_i32(a,uint32(b)+24)=g
ar= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=ar+d
H=0
goto j
h: *_i32(a,uint32(e)+28)=1
goto b
i:ay= *_i32(a,uint32(G)+12)
*_i32(a,uint32(e)+28)=ay
goto b
}
func Fn30686(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,t,c,b,u,g,h,i,j,k,v,w,x,y,z int32
var d,l,A,B,n,C,o,p,q,D,E,e,f,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
r=m.G0
s=m.G4
if r-s<65536{goto d
}
t=m.G0
m.G0=t-32
c= *_i32(a,uint32(l0)+460)
b= *_i32(a,uint32(c)+28)
u= *_i32(a,uint32(l0)+88)
if u==0{goto e
}
*_i32(a,uint32(l0)+88)=2
if l1!=0{goto b
}
g=19600
f: *_i32(a,uint32(c)+12)=19601
*_i32(a,uint32(c)+4)=g
h= *_i32(a,uint32(l0)+132)
if h<=0{goto g
}
if uint32(h)<257{goto h
}
i=256
j=57
i:k= *_i32(a,uint32(l0))
*_i32(a,uint32(k)+24)=i
*_i32(a,uint32(k)+20)=j
v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v))
m.T0[w].(func(*base.Module,int32))(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h:y= *_i32(a,uint32(l0)+88)
if y!=2{goto j
}
z= *_i32(a,uint32(l0)+112)
d=z*6+12
l= *_i32(a,uint32(c)+36)
if l==0{goto k
}
o=l
l:if d!=0{goto m
}
n:p=0
q=40
D= *_i32(a,uint32(c)+44)
if D!=0{e=p
f=q
goto c
}
Fn30687(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=p
f=q
c: *_i32(a,uint32(c+f))=e
j:F= *_i32(a,uint32(c)+32)
if F!=0{goto o
}
p:an=m.G0
m.G0=an+32
return
d:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(c)+12)=19602
*_i32(a,uint32(c)+4)=19603
e=1
f=32
goto c
e:if l1!=0{goto b
}
g=19599
goto f
g:i=1
j=56
goto i
a:return
k:A= *_i32(a,uint32(l0)+4)
B= *_i32(a,uint32(A)+4)
n=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(c)+36)=n
o=n
goto l
m:base.MemoryFill(m,o,int32(0),d)
goto n
o:G= *_i32(a,uint32(b))
base.MemoryFill(m,G,int32(0),int32(4096))
H= *_i32(a,uint32(b)+4)
base.MemoryFill(m,H,int32(0),int32(4096))
I= *_i32(a,uint32(b)+8)
base.MemoryFill(m,I,int32(0),int32(4096))
J= *_i32(a,uint32(b)+12)
base.MemoryFill(m,J,int32(0),int32(4096))
K= *_i32(a,uint32(b)+16)
base.MemoryFill(m,K,int32(0),int32(4096))
L= *_i32(a,uint32(b)+20)
base.MemoryFill(m,L,int32(0),int32(4096))
N= *_i32(a,uint32(b)+24)
base.MemoryFill(m,N,int32(0),int32(4096))
O= *_i32(a,uint32(b)+28)
base.MemoryFill(m,O,int32(0),int32(4096))
P= *_i32(a,uint32(b)+32)
base.MemoryFill(m,P,int32(0),int32(4096))
Q= *_i32(a,uint32(b)+36)
base.MemoryFill(m,Q,int32(0),int32(4096))
R= *_i32(a,uint32(b)+40)
base.MemoryFill(m,R,int32(0),int32(4096))
S= *_i32(a,uint32(b)+44)
base.MemoryFill(m,S,int32(0),int32(4096))
T= *_i32(a,uint32(b)+48)
base.MemoryFill(m,T,int32(0),int32(4096))
U= *_i32(a,uint32(b)+52)
base.MemoryFill(m,U,int32(0),int32(4096))
V= *_i32(a,uint32(b)+56)
base.MemoryFill(m,V,int32(0),int32(4096))
W= *_i32(a,uint32(b)+60)
base.MemoryFill(m,W,int32(0),int32(4096))
X= *_i32(a,uint32(b)+64)
base.MemoryFill(m,X,int32(0),int32(4096))
Y= *_i32(a,uint32(b)+68)
base.MemoryFill(m,Y,int32(0),int32(4096))
Z= *_i32(a,uint32(b)+72)
base.MemoryFill(m,Z,int32(0),int32(4096))
aa= *_i32(a,uint32(b)+76)
base.MemoryFill(m,aa,int32(0),int32(4096))
ab= *_i32(a,uint32(b)+80)
base.MemoryFill(m,ab,int32(0),int32(4096))
ac= *_i32(a,uint32(b)+84)
base.MemoryFill(m,ac,int32(0),int32(4096))
ad= *_i32(a,uint32(b)+88)
base.MemoryFill(m,ad,int32(0),int32(4096))
ae= *_i32(a,uint32(b)+92)
base.MemoryFill(m,ae,int32(0),int32(4096))
af= *_i32(a,uint32(b)+96)
base.MemoryFill(m,af,int32(0),int32(4096))
ag= *_i32(a,uint32(b)+100)
base.MemoryFill(m,ag,int32(0),int32(4096))
ah= *_i32(a,uint32(b)+104)
base.MemoryFill(m,ah,int32(0),int32(4096))
ai= *_i32(a,uint32(b)+108)
base.MemoryFill(m,ai,int32(0),int32(4096))
aj= *_i32(a,uint32(b)+112)
base.MemoryFill(m,aj,int32(0),int32(4096))
ak= *_i32(a,uint32(b)+116)
base.MemoryFill(m,ak,int32(0),int32(4096))
al= *_i32(a,uint32(b)+120)
base.MemoryFill(m,al,int32(0),int32(4096))
am= *_i32(a,uint32(b)+124)
base.MemoryFill(m,am,int32(0),int32(4096))
*_i32(a,uint32(c)+32)=0
goto p
}
func Fn32906(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,P,b,Q,r,s,n,R,t,u,v,S,T,U,w,V int32
var W,x,y,z,A,e,X,c,Y,Z,B,aa,ab,ac,f,d int32
var C,D,g,ad,E,F,G,H,h,i,I,j,ae,J,k,af int32
var K,o,L,ag,ah,ai,aj,ak,al,N,am,an,ao,ap,aq,ar int32
var as,at,au,p,av,aw,l int32
var O,ax,ay,az,aA,aB int64
q=0
P=m.G0
b=P-112
m.G0=b
Q= *_i32(a,uint32(l1))
if q<Q{l=q
goto b
}
r=b+16
s=96
base.MemoryFill(m,r,int32(0),s)
n=Fn34420(m,l0,8557619,r,s,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+12)=n
t= *_i32(a,uint32(l1))
u=0
if base.B2i32(t<=u)&base.B2i32(t!= -124)==u{goto l
}
if n<=0{goto e
}
S=0
*_u8(a,uint32(b+16+n))=uint8(S)
O= *_i64(a,uint32(b)+16)
if O==32770348699510116{goto c
}
T= *_i32(a,uint32(b)+16)
U= *_i32(a,uint32(b)+19)
if T^1769234798|(U^6649449)==0{goto c
}
if O==28538298379954534{goto c
}
ax= *_i64(a,uint32(b)+16)
ay=int64(*_u32(a,uint32(b)+24))
if ax^8028075806769115764|(ay^7102830)!=0{goto f
}
c:w=0
*_i32(a,uint32(b)+8)=w
V=int32(*_u8(a,uint32(l0)+4))
switch V{case 0:z=9844351
goto g
case 1:goto m
case 2:goto n
default:}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+112
return l
a:return 0
d:l=0
goto b
o: *_i32(a,uint32(l1))= -128
p=Fn34278(m,84)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if p!=0{goto p
}
*_i32(a,uint32(l1))=7
goto d
f:at=Fn32907(m,b+16,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l=at
goto b
e: *_i64(a,uint32(b)+16)=32770348699510116
goto c
l:v=0
*_i32(a,uint32(l1))=v
*_i32(a,uint32(b)+12)=v
goto e
h:e=Fn35658(m,w,A,b+8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=Fn35666(m,e,25866149,0,b+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+8)
if Z==7{goto i
}
B=0
*_i32(a,uint32(b)+12)=B
*_i32(a,uint32(b)+8)=B
aa=Fn35659(m,c,b+16,b+12,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+8)
if ac==7{goto i
}
f=aa
q:d= *_i32(a,uint32(b)+12)
C=d-1
if uint32(C)<=94{goto r
}
ai= *_i32(a,uint32(b)+16)
aj= *_i32(a,uint32(b)+19)
if ai^1769234798|(aj^6649449)!=0{goto s
}
t: *_i64(a,uint32(b)+16)=32770348699510116
u:N=0
*_i32(a,uint32(b)+12)=N
*_i32(a,uint32(b)+8)=N
am=Fn35659(m,c,b+16,b+12,b+8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+8)
if ao!=7{f=am
goto q
}
i: *_i32(a,uint32(l1))=7
if c!=0{goto v
}
w:if e==0{goto d
}
Fn35641(m,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
g:A=z
goto h
m:z=l0+19
goto g
n:W= *_i32(a,uint32(l0)+28)
x= *_i32(a,uint32(W)+4)
if x!=0{goto x
}
y=9844351
y:A=y
goto h
x:y=x
goto y
j:if c!=0{goto z
}
A:if e!=0{goto B
}
C:if 95<=uint32(C){goto o
}
goto f
r:D=b+16
if d<=0{goto k
}
if d&1!=0{goto D
}
F=f
G=D
H=d
E:if d==1{goto k
}
h=F
i=G
I=H+2
F:j=int32(*_u16(a,uint32(h)))
if uint32(j)<=127{goto G
}
H:J=0
I: *_u8(a,uint32(i))=uint8(J)
k=int32(*_u16(a,uint32(h+2)))
if uint32(k)<=127{goto J
}
K:K=0
L: *_u8(a,uint32(i+1))=uint8(K)
o=2
L=I-o
if o<L{h=h+4
i=i+o
I=L
goto F
}
k:ag= *_i32(a,uint32(b)+12)
ah=0
*_u8(a,uint32(ag+(b+16)))=uint8(ah)
goto j
D:g=int32(*_u16(a,uint32(f)))
if uint32(g)<=127{goto M
}
N:E=0
O: *_u8(a,uint32(D))=uint8(E)
F=f+2
G=b+17
H=d-1
goto E
M:ad= *_i32(a,uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[251]))
if int32(uint32(ad)>>(uint(g)%32))&1!=0{E=g
goto O
}
goto N
G:ae= *_i32(a,uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[251]))
if int32(uint32(ae)>>(uint(j)%32))&1!=0{J=j
goto I
}
goto H
J:af= *_i32(a,uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[251]))
if int32(uint32(af)>>(uint(k)%32))&1!=0{K=k
goto L
}
goto K
P:aA= *_i64(a,uint32(b)+16)
aB=int64(*_u32(a,uint32(b)+24))
if aA^8028075806769115764|(aB^7102830)!=0{goto j
}
ak= *(*int32)(unsafe.Add(a,_consts[252]))
*_i32(a,uint32(b)+19)=ak
al= *(*int32)(unsafe.Add(a,_consts[253]))
*_i32(a,uint32(b)+16)=al
goto u
s:az= *_i64(a,uint32(b)+16)
if az!=28538298379954534{goto P
}
goto t
v:Fn35641(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto w
z:Fn35641(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto A
B:Fn35641(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto C
p:Fn32904(m,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
l=p
goto b
}
func Fn33273(m*base.Module,l0 int32){a:=m.M
var al,b,am,c,an,s,ao,l,G,H,ap,d,aq,t,ar,n int32
var I,J,as,e,at,u,au,o,K,L,av,v,N,f,j,O int32
var aw,p,P,ax,w,ay,x,Q,R,az,S,aA,aB,T,aC,U int32
var y,aD,h,g,aE,V,aF,W,z,aG,A,X,Y,aH,Z,aI int32
var aJ,aa,aK,ab,B,aL,q,k,aM,ac,aN,ad,C,aO,D,ae int32
var af,aP,ag,aQ,aR,ah,aS,aT,E,ai,F,aj,aU,aV,r,ak int32
var aW,i,aX,aY,aZ,a0,a1,a2 int32
_,_,_=aX,aZ,a1
al=m.G0
b=al-224
m.G0=b
*_i32(a,uint32(l0)+124)=0
am= *_i32(a,uint32(l0)+112)
if am!=0{goto g
}
h:m.G0=b+224
return
g: *_i32(a,uint32(b)+156)=25879850
c=b+160
an=8
*_u16(a,uint32(c)+4)=uint16(an)
*_i32(a,uint32(c))=26254004
s= *_i32(a,uint32(b+156))
if s==0{goto i
}
l=Fn35766(m,s)
a=m.M
G=int32(*_u16(a,uint32(c)+4))
if l<=1023{goto j
}
*_i32(a,uint32(c)+8)=l
H=G| -32
k: *_i32(a,uint32(c)+16)=s
*_u16(a,uint32(c)+4)=uint16(H)
*_i32(a,uint32(c)+12)=l+1
l:ap= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+16)=ap
*_i32(a,uint32(b)+88)=25879890
d=b+92
aq=8
*_u16(a,uint32(d)+4)=uint16(aq)
*_i32(a,uint32(d))=26254004
t= *_i32(a,uint32(b+88))
if t==0{goto m
}
n=Fn35766(m,t)
a=m.M
I=int32(*_u16(a,uint32(d)+4))
if n<=1023{goto n
}
*_i32(a,uint32(d)+8)=n
J=I| -32
o: *_i32(a,uint32(d)+16)=t
*_u16(a,uint32(d)+4)=uint16(J)
*_i32(a,uint32(d)+12)=n+1
p:as= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+12)=as
*_i32(a,uint32(b)+20)=25879922
e=b+24
at=8
*_u16(a,uint32(e)+4)=uint16(at)
*_i32(a,uint32(e))=26254004
u= *_i32(a,uint32(b+20))
if u==0{goto q
}
o=Fn35766(m,u)
a=m.M
K=int32(*_u16(a,uint32(e)+4))
if o<=1023{goto r
}
*_i32(a,uint32(e)+8)=o
L=K| -32
s: *_i32(a,uint32(e)+16)=u
*_u16(a,uint32(e)+4)=uint16(L)
*_i32(a,uint32(e)+12)=o+1
t:av= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+8)=av
v= *_i32(a,uint32(l0)+112)
N= *_i32(a,uint32(v))
if N!=0{goto u
}
F=v
v:aj= *_i32(a,uint32(F-4))
*_i32(a,uint32(l0)+124)=aj
aU=int32(*_u8(a,uint32(aj)+121))
if aU!=0{goto d
}
aV= *_i32(a,uint32(l0)+112)
r=F-8
w:if r+4==aV{goto d
}
ak= *_i32(a,uint32(r))
aW=int32(*_u8(a,uint32(ak)+121))
if aW==0{r=r-4
goto w
}
i=ak
a: *_i32(a,uint32(l0)+124)=i
d:aX=Fn35521(m,e)
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
aZ=Fn35521(m,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto c
}
a1=Fn35521(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto c
}
goto h
i:ao=2
*_u16(a,uint32(c)+4)=uint16(ao)
goto l
j:H=G&31|l<<5
goto k
m:ar=2
*_u16(a,uint32(d)+4)=uint16(ar)
goto p
n:J=I&31|n<<5
goto o
q:au=2
*_u16(a,uint32(e)+4)=uint16(au)
goto t
r:L=K&31|o<<5
goto s
u:f=N
j=v
x:O=int32(*_u16(a,uint32(f)+8))
if O&1!=0{goto y
}
p=base.I32_extend16_s(O)
P=int32(*_u16(a,uint32(c)+4))
if P&1!=0{h=p
g=f
goto e
}
ax= *_i32(a,uint32(f)+12)
if p<0{goto z
}
w=p>>5
A:ay= *_i32(a,uint32(c)+8)
x=base.I32_extend16_s(P)
if x<0{goto B
}
Q=x>>5
C:if w!=Q{h=p
g=f
goto e
}
R=f+4
az= *_i32(a,uint32(c)+16)
if x&2!=0{goto D
}
S=az
E:aA= *_i32(a,uint32(R)+16)
aB=int32(*_u16(a,uint32(R)+4))
if aB&2!=0{goto F
}
T=aA
G:aC=Fn37983(m,T,S,w<<1)
a=m.M
U= *_i32(a,uint32(j))
if aC==0{i=U
goto a
}
y=U
H:aD=int32(*_u16(a,uint32(y)+8))
h=aD
g=y
e:if h&1!=0{goto I
}
V=int32(*_u16(a,uint32(d)+4))
if V&1!=0{q=h
k=g
goto f
}
aF= *_i32(a,uint32(g)+12)
W=base.I32_extend16_s(h)
if W<0{goto J
}
z=W>>5
K:aG= *_i32(a,uint32(d)+8)
A=base.I32_extend16_s(V)
if A<0{goto L
}
X=A>>5
M:if z!=X{q=h
k=g
goto f
}
Y=g+4
aH= *_i32(a,uint32(d)+16)
if A&2!=0{goto N
}
Z=aH
O:aI= *_i32(a,uint32(Y)+16)
aJ=int32(*_u16(a,uint32(Y)+4))
if aJ&2!=0{goto P
}
aa=aI
Q:aK=Fn37983(m,aa,Z,z<<1)
a=m.M
ab= *_i32(a,uint32(j))
if aK==0{i=ab
goto a
}
B=ab
R:aL=int32(*_u16(a,uint32(B)+8))
q=aL
k=B
f:if q&1!=0{goto S
}
ac=int32(*_u16(a,uint32(e)+4))
if ac&1!=0{goto b
}
aN= *_i32(a,uint32(k)+12)
ad=base.I32_extend16_s(q)
if ad<0{goto T
}
C=ad>>5
U:aO= *_i32(a,uint32(e)+8)
D=base.I32_extend16_s(ac)
if D<0{goto V
}
ae=D>>5
W:if C!=ae{goto b
}
af=k+4
aP= *_i32(a,uint32(e)+16)
if D&2!=0{goto X
}
ag=aP
Y:aQ= *_i32(a,uint32(af)+16)
aR=int32(*_u16(a,uint32(af)+4))
if aR&2!=0{goto Z
}
ah=aQ
aa:aS=Fn37983(m,ah,ag,C<<1)
a=m.M
if base.B2i32(aS==0)==0{goto b
}
ab:aT= *_i32(a,uint32(j))
i=aT
goto a
ac:F=E
goto v
y:aw=int32(*_u16(a,uint32(c)+4))
if aw&1==0{y=f
goto H
}
i=f
goto a
z:w=ax
goto A
B:Q=ay
goto C
D:S=b+166
goto E
F:T=f+10
goto G
I:aE=int32(*_u16(a,uint32(d)+4))
if aE&1==0{B=g
goto R
}
i=g
goto a
J:z=aF
goto K
L:X=aG
goto M
N:Z=b+98
goto O
P:aa=g+10
goto Q
b:E=j+4
ai= *_i32(a,uint32(E))
if ai!=0{f=ai
j=E
goto x
}
goto ac
S:aM=int32(*_u16(a,uint32(e)+4))
if aM&1!=0{goto ab
}
goto b
T:C=aN
goto U
V:ae=aO
goto W
X:ag=b+30
goto Y
Z:ah=k+10
goto aa
c:return
}
func Fn33611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var O,l,P,Q,R,o,e,p,q,c,r,s,f,t,u,v int32
var w,x,h,i,S,T,U,b,y,z,A,d,B,V,j,W int32
var X,C,Y,Z,D,g,n,aa,ab,ac,k,ad,E,ae,af,ag int32
var ah,ai,aj,ak,al,F,am,an,ao,G,ap,aq,ar,as,at,au int32
var H,av,aw,ax,I,ay,az,aA,aB,aC,aD,J,aE,K,aF,L int32
var N,aG,aH int32
_,_,_,_,_,_,_,_,_,_,_=S,ae,ah,ak,an,aq,at,aw,az,aC,aG
O=m.G0
l=O-16
m.G0=l
P= *_i32(a,uint32(l4))
if 0<P{goto f
}
if uint32(l1-86400000)<=4122167296{goto g
}
o=l1>>31
e=l1^o-o
p=3600000
q=base.I32_div_u_s(e,p)
c=e-q*p
r=60000
s=base.I32_div_u_s(c,r)
f=c-s*r
t=base.I32_div_u_s(f&65535,int32(1000))
if 0<=l1{goto h
}
if 999<uint32(f){h=820
goto c
}
if uint32(c)<60000{goto i
}
w=816
j:if l2!=0{goto k
}
x=816
l:h=x
c:i= *_i32(a,uint32(h+l0))
S=Fn35515(m,l3,l0+680,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(i)+4)
if 0<U{goto m
}
n:K=0
aF= *_i32(a,uint32(l0)+752)
L=int32(*_i16(a,uint32(l0)+748))
if L<K{goto o
}
N=L>>5
p:aG=Fn35560(m,l3,l0+744,K,N)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d:m.G0=l+16
return l3
f:Fn35503(m,l3)
a=m.M
Q=m.ExcPending
if Q==0{goto d
}
a:return 0
g:Fn35503(m,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l4))=1
goto d
h:if 999<uint32(f){h=812
goto c
}
if uint32(c)<60000{goto q
}
u=808
r:if l2!=0{goto s
}
v=808
t:h=v
goto c
q:u=824
goto r
s:v=u
goto t
i:w=828
goto j
k:x=w
goto l
m:b=l0+572
y=base.I32_div_u_s(e,int32(36000000))
if l2!=0{goto u
}
z=0
v:if uint32(e)<36000000{goto w
}
A=y
x:d=2
B=600000
V=base.I32_div_u_s(c,B)
j=10
W=base.I32_rem_u_s(t,j)
X=base.I32_div_u_s(t,j)
C=255
Y=base.I32_rem_u_s(q&C,j)
Z=base.I32_rem_u_s(s&C,j)
D=0
g=D
y:n=0
if g<n{k=n
goto e
}
aa= *_i32(a,uint32(i)+4)
if aa<=g{k=n
goto e
}
ab= *_i32(a,uint32(i)+12)
ac= *_i32(a,uint32(ab+g<<2))
k=ac
e:ad= *_i32(a,uint32(k)+8)
switch ad{case 0:goto z
case 1:goto A
case 2:goto B
default:case 4:goto C
}
b:J=g+1
aE= *_i32(a,uint32(i)+4)
if J<aE{g=J
goto y
}
goto n
u:z=y
goto v
w:A=z
goto x
C:if base.B2i32(9999<uint32(f))==0{goto D
}
ay= *_i32(a,uint32(b+X<<(uint(d)%32)))
az=Fn35532(m,l3,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
E:aB= *_i32(a,uint32(b+W<<(uint(d)%32)))
aC=Fn35532(m,l3,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
B:if base.B2i32(599999<uint32(c))==0{goto F
}
ap= *_i32(a,uint32(b+V<<(uint(d)%32)))
aq=Fn35532(m,l3,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
G:as= *_i32(a,uint32(b+Z<<(uint(d)%32)))
at=Fn35532(m,l3,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
A:if base.B2i32(l2==D)|base.B2i32(35999999<uint32(e))!=0{goto H
}
I:aj= *_i32(a,uint32(b+Y<<(uint(d)%32)))
ak=Fn35532(m,l3,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
z:E= *_i32(a,uint32(k)+4)
ae=Fn35502(m,l3,E,0,-1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l)+12)=E
goto b
H:ag= *_i32(a,uint32(b+A<<(uint(d)%32)))
ah=Fn35532(m,l3,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto I
F:F=base.B2i32(uint32(c)<uint32(B))
J:am= *_i32(a,uint32(b))
an=Fn35532(m,l3,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
G=F-1
if G!=0{F=G
goto J
}
goto G
D:H=base.B2i32(uint32(f)<10000)
K:av= *_i32(a,uint32(b))
aw=Fn35532(m,l3,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
I=H-1
if I!=0{H=I
goto K
}
goto E
o:N=aF
goto p
}
func Fn34233(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aT,ab,ac,aU,ad,ae,aV,y,j,n,d,af,ag,z,A,F int32
var G,ah,aW,s,ai,H,I,aj,ak,J,al,K,am,L,N,B int32
var an,aX,O,P,ao,ap,aq,Q,R,S,T,U,t,q,e,u int32
var v,g,aY,V,W,ar,X,b,r,aZ,o,a0,a1,a2,as,at int32
var au,a3,av,C,D,f,h,aw,ax,ay,c,a4,az,aA,k,a5 int32
var a6,a7,aB,aC,aD,a8,w,x,Y,aE,aF,E,aG,p,aH,a9 int32
var aI,aJ,aK,aL,l,aM,ba,aN,aO,bb,bc,aP,aQ,Z,aa,aR int32
var aS,i int32
if l2<0{goto k
}
if l2!=0{goto h
}
l:ab= *_i32(a,uint32(l0)+8)
if ab==0{goto m
}
ac=1
aU= *_i32(a,uint32(l0)+12)
if 0<=aU{i=ac
goto a
}
ad=int32(*_u8(a,uint32(ab)))
if uint32(ad)<32{i=ac
goto a
}
return ad&1^3
a:return i
h:ae= *_i32(a,uint32(l0)+8)
if ae==0{goto n
}
aV= *_i32(a,uint32(l0)+12)
y=l1
j=l2
n=ae
d=aV
o:if 0<=j{goto p
}
J=int32(*_i8(a,uint32(y)))
if J==0{Z=n
aa=d
goto i
}
al= -1
if al<=d{goto q
}
K=d
r:am=y+1
if d<0{goto s
}
L=am
N=d+1
B=n
an=J
t:aX=int32(*_u8(a,uint32(B)))
if an!=aX{goto c
}
O=int32(*_i8(a,uint32(L)))
if O==0{goto u
}
P=1
ao=B+P
ap=L+P
aq=N-P
if 0<aq{L=ap
N=aq
B=ao
an=O
goto t
}
Q=ap
R=j
S=ao
T=O
U=K
j: *_i32(a,uint32(l0)+12)=U
t=Q
q=R
e=S
u=T
d:v=e+1
g=int32(*_u8(a,uint32(e)))
if uint32(g)<=15{goto v
}
if uint32(g)<=31{goto w
}
if g&1!=0{goto c
}
if uint32(g)<162{e=v
goto d
}
if uint32(g)<=215{goto x
}
if uint32(g)<=251{goto y
}
aP=1
e=v+int32(uint32(g)>>(uint(aP)%32))&aP+3
goto d
k:aT=int32(*_u8(a,uint32(l1)))
if aT==0{goto l
}
goto h
m:return 0
n:return 0
i: *_i32(a,uint32(l0)+8)=Z
*_i32(a,uint32(l0)+12)=aa
aR=1
if 0<=aa{i=aR
goto a
}
aS=int32(*_u8(a,uint32(Z)))
if uint32(aS)<32{i=aR
goto a
}
return aS&1^3
u:Z=B+1
aa=N-2
goto i
z:aQ=0
*_i32(a,uint32(l0)+8)=aQ
i=aQ
goto a
c:goto z
A:Q=z+1
R=0-G
S=A
T=ah
U=ag
goto j
p:if j!=0{goto B
}
H=n
I=d
C: *_i32(a,uint32(l0)+8)=H
*_i32(a,uint32(l0)+12)=I
aj=1
if 0<=I{i=aj
goto a
}
ak=int32(*_u8(a,uint32(H)))
if uint32(ak)<32{i=aj
goto a
}
return ak&1^3
B:af= -1
if af<=d{goto D
}
ag=d
E:z=y
A=n
F=d
G=1-j
F:ah=int32(*_i8(a,uint32(z)))
if F<0{goto A
}
aW=int32(*_u8(a,uint32(A)))
if ah!=aW{goto c
}
s=1
ai=G+s
if ai!=s{z=z+s
A=A+s
F=F-s
G=ai
goto F
}
H=j+n
I=d-j
goto C
D:ag=af
goto E
q:K=al
goto r
s:Q=am
R=j
S=n
T=J
U=K
goto j
v:if g!=0{goto G
}
aY=int32(*_u8(a,uint32(v)))
V=aY
W=e+2
H:ar=V+1
if 5<=V{goto I
}
aw=ar
ax=W
J:ay=aw+1
c=ax
K:a4=int32(*_u8(a,uint32(c)))
if a4==u{goto L
}
aF=c+2
E=int32(*_u8(a,uint32(c)+1))
if uint32(E)<162{p=aF
goto g
}
if uint32(E)<=215{p=c+3
goto g
}
if uint32(E)<=251{p=c+4
goto g
}
aG=1
p=aF+int32(uint32(E)>>(uint(aG)%32))&aG+3
g:aH=ay-1
if 2<aH{ay=aH
c=p
goto K
}
a9=int32(*_u8(a,uint32(p)))
if a9==u{goto M
}
aK=0
*_i32(a,uint32(l0)+8)=aK
aL=aK
N:l=aL
e:if l==0{goto O
}
if q<0{goto P
}
if q==0{i=l
goto a
}
ba=int32(*_u8(a,uint32(t)))
aN=q-1
aO=ba
Q:if l==2{goto c
}
bb= *_i32(a,uint32(l0)+8)
t=t+1
q=aN
e=bb
u=base.I32_extend8_s(aO)
goto d
G:V=g
W=v
goto H
I:X=ar
b=W
R:r=int32(uint32(X)>>1)
aZ=int32(*_u8(a,uint32(b)))
if u<aZ{goto S
}
av=b+2
C=X-r
D=int32(*_u8(a,uint32(b)+1))
if uint32(D)<192{f=C
h=av
goto b
}
if uint32(D)<=239{f=C
h=b+3
goto b
}
if uint32(D)<=253{f=C
h=b+4
goto b
}
f=C
h=av+D&1+3
b:if 5<f{X=f
b=h
goto R
}
aw=f
ax=h
goto J
S:o=int32(*_u8(a,uint32(b)+1))
if uint32(o)<192{goto T
}
if uint32(o)<=239{goto U
}
if uint32(o)<=253{goto V
}
as=int32(*_u8(a,uint32(b)+4))
at=int32(*_u8(a,uint32(b)+3))
au=int32(*_u8(a,uint32(b)+2))
if o==254{f=r
h=b+5+(at<<8|au<<16|as)
goto b
}
a3=int32(*_u8(a,uint32(b)+5))
f=r
h=b+6+(a3|(at<<16|au<<24|as<<8))
goto b
T:f=r
h=b+2+o
goto b
U:a0=int32(*_u8(a,uint32(b)+2))
f=r
h=a0|o<<8+b-49149
goto b
V:a1=int32(*_u8(a,uint32(b)+3))
a2=int32(*_u8(a,uint32(b)+2))
f=r
h=a1|(o<<16|a2<<8)+b-15728636
goto b
L:az=1
aA=c+az
k=int32(*_u8(a,uint32(aA)))
if k&az!=0{goto W
}
if uint32(k)<=161{goto X
}
if uint32(k)<=215{goto Y
}
if uint32(k)<=251{goto Z
}
aB=int32(*_u8(a,uint32(c)+4))
aC=int32(*_u8(a,uint32(c)+3))
aD=int32(*_u8(a,uint32(c)+2))
if k==252{goto aa
}
a8=int32(*_u8(a,uint32(c)+5))
w=a8|(aC<<16|aD<<24|aB<<8)
x=c+6
f:Y=w+x
aE=int32(*_u8(a,uint32(Y)))
if uint32(aE)<32{goto ab
}
*_i32(a,uint32(l0)+8)=Y
l=aE&1^3
goto e
W: *_i32(a,uint32(l0)+8)=aA
l=2
goto e
X:w=int32(uint32(k)>>1)-16
x=c+2
goto f
Y:a5=int32(*_u8(a,uint32(c)+2))
w=a5+k<<7-20736
x=c+3
goto f
Z:a6=int32(*_u8(a,uint32(c)+3))
a7=int32(*_u8(a,uint32(c)+2))
w=a6|(k<<15+a7<<8)-7077888
x=c+4
goto f
aa:w=aC<<8|aD<<16|aB
x=c+5
goto f
ab: *_i32(a,uint32(l0)+8)=Y
l=1
goto e
M:aI=1
*_i32(a,uint32(l0)+8)=p+aI
aJ=int32(*_u8(a,uint32(p)+1))
if uint32(aJ)<32{aL=aI
goto N
}
l=aJ&1^3
goto e
O:return 0
P:aM=int32(*_u8(a,uint32(t)))
if aM==0{i=l
goto a
}
aN=q
aO=aM
goto Q
w:bc=int32(*_u8(a,uint32(v)))
if u!=bc{goto c
}
y=t
j=q
n=e+2
d=g-17
goto o
x:e=e+2
goto d
y:e=e+3
goto d
}
func Fn35126(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,u,c,d,h,e,k,v,w,J,i,j,x,l,y,z int32
var K,L,n,A,B,o,N,p,q,r,g,O,C,P,D,E int32
var f,s,t,Q,F,G,H,R,I int32
b= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+12)
if uint32(u)<=uint32(b){goto d
}
c=b+1
d=int32(*_i8(a,uint32(b)))
h=d&255
if 0<=d{goto e
}
e= *_i32(a,uint32(l0)+4)
if uint32((d+62)&255)<=50{goto f
}
*_u8(a,uint32(e)+37)=uint8(d)
R=1
*_u8(a,uint32(e)+36)=uint8(R)
*_i32(a,uint32(l1))=12
*_i32(a,uint32(l0)+8)=c
return 65535
d: *_i32(a,uint32(l1))=8
return 65535
e: *_i32(a,uint32(l0)+8)=c
return h
g: *_i32(a,uint32(l0)+8)=b+4
I=255
return(g+r)<<12+D&I<<6+E&I-63447168
f:k=1
v=base.B2i32(4294967263<uint32(d))+base.B2i32(4294967279<uint32(d))
w=v+k
if uint32(u)<uint32(c+w){goto h
}
r=h<<6
g=int32(*_u8(a,uint32(c)))
switch w-1{case 0:goto i
case 1:goto j
default:}
P=int32(*_u8(a,uint32(int32(uint32(g)>>4))+uint32(_consts[254])))
if int32(uint32(P)>>(uint(h&7)%32))&1==0{f=c
goto a
}
D=int32(*_i8(a,uint32(b)+2))
if-65<D{goto k
}
E=int32(*_i8(a,uint32(b)+3))
if E<= -65{goto g
}
f=b+3
a: *_i32(a,uint32(l0)+8)=f
s=0
t=b
l:Q=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(e+37+base.I32_extend8_s(s)))=uint8(Q)
F=1
G=s+F
H=t+F
if uint32(H)<uint32(f){s=G
t=H
goto l
}
*_i32(a,uint32(l1))=12
*_u8(a,uint32(e)+36)=uint8(G)
return 65535
h: *_u8(a,uint32(e)+37)=uint8(d)
*_i32(a,uint32(l1))=11
J= *_i32(a,uint32(l0)+12)
if uint32(J)<=uint32(c){p=c
q=k
goto b
}
i=c
j=k
m:x=int32(*_u8(a,uint32(i)))
l=base.I32_extend8_s(x)
y=base.I32_extend8_s(j)
if y<2{goto n
}
z=0
o:if z==0{n=base.B2i32(l< -64)
goto c
}
if base.B2i32(4294967263<uint32(d))^base.B2i32(4294967279<uint32(d))!=0{goto p
}
L=int32(*_u8(a,uint32(int32(uint32(x)>>4))+uint32(_consts[254])))
n=L&(int32(1)<<(uint(d&7)%32))
c:if n==0{goto q
}
*_u8(a,uint32(y+(e+37)))=uint8(l)
A=1
B=j+A
o=i+A
N= *_i32(a,uint32(l0)+12)
if uint32(o)<uint32(N){i=o
j=B
goto m
}
p=o
q=B
b: *_i32(a,uint32(l0)+8)=p
*_u8(a,uint32(e)+36)=uint8(q)
return 65535
n:z=v
goto o
p:K=int32(*_u8(a,uint32(h&15)+uint32(_consts[255])))
n=K&(int32(1)<<(uint(int32(uint32(l&224)>>5))%32))
goto c
q: *_i32(a,uint32(l1))=12
p=i
q=j
goto b
i:if-65<base.I32_extend8_s(g){f=c
goto a
}
*_i32(a,uint32(l0)+8)=b+2
return g+r-12416
j:O=int32(*_u8(a,uint32(h&15)+uint32(_consts[255])))
if int32(uint32(O)>>(uint(int32(uint32(g)>>5))%32))&1==0{f=c
goto a
}
C=int32(*_i8(a,uint32(b)+2))
if!(-65<C){*_i32(a,uint32(l0)+8)=b+3
return C&255+(g+r)<<6-925824
}
f=b+2
goto a
k:f=b+2
goto a
}
func Fn35201(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var l,S,T,f,g,h,j,b,v,w,e,U,ar,as,V,n int32
var x,o,W,at,au,y,av,X,Y,z,p,c,A,q,r,Z int32
var aw,ax,B,ay,aa,ab,s,C,D,ac,az,aA,aB,t,ad,i int32
var ae,E,F,af,k,G,d,aC,aD,ag,H,I,J,ah,ai,aj int32
var K,ak,L,al,am,N,aE,an,O,P,aF,aG,ao,u,ap,aq int32
var Q,R int32
_,_=av,ay
l=0
*_i32(a,uint32(l6))= -1
*_i32(a,uint32(l5))=l
if l3<=l{goto a
}
S=0
if S<l3{goto g
}
T=S
h:f=l
g=l1-1
h=l
i:if g<f{goto a
}
j=h<<1
b=int32(*_u16(a,uint32(l2+j)))
v=f
w=g
j:e=base.I32_div_s(v+w,int32(2))
U=l0+e<<4
ar= *_i32(a,uint32(U)+8)
if ar<=h{goto d
}
as= *_i32(a,uint32(U)+4)
V=int32(*_u16(a,uint32(as+j)))
if uint32(V)<uint32(b){goto d
}
if uint32(b)<uint32(V){goto k
}
if f<e{goto l
}
c=f
m:if e<g{goto n
}
D=g
o:if c== -1{goto a
}
ac=4
az= *_i32(a,uint32(l0+c<<(uint(ac)%32))+8)
aA= *_i32(a,uint32(l0+D<<(uint(ac)%32))+4)
aB=int32(*_u16(a,uint32(aA+j)))
t=D-base.B2i32(uint32(b)<uint32(aB))
ad= *_i32(a,uint32(l4))
i=h+1
if i<ad{goto p
}
ae=i
q: *_i32(a,uint32(l4))=ae
if az!=i{goto r
}
E=c
s:if E!= -1{goto t
}
u:if 9<t-c{goto v
}
if t<c{goto a
}
F= *_i32(a,uint32(l4))
af=F<<1
k=c
w:G=l0+k<<4
d= *_i32(a,uint32(G)+8)
if l3<d{goto b
}
aC= *_i32(a,uint32(l5))
if d<=aC{goto b
}
aD= *_i32(a,uint32(G)+4)
ag=d<<1
H=0
if ag==H{L=H
goto e
}
I=aD
J=l2
ah=ag
x:ai=int32(*_u8(a,uint32(I)))
aj=int32(*_u8(a,uint32(J)))
if ai==aj{goto y
}
L=ai-aj
e:if L!=0{goto b
}
al= *_i32(a,uint32(l4))
if d<al{goto z
}
am=d
A: *_i32(a,uint32(l4))=am
*_i32(a,uint32(l6))=k
*_i32(a,uint32(l5))=d
c:if t!=k{k=k+1
goto w
}
a:return
g:T=l3
goto h
f:if Q<=R{v=Q
w=R
goto j
}
goto a
d:Q=e+1
R=w
goto f
k:Q=v
R=e-1
goto f
l:n=e
x=f
B:o=base.I32_div_s(n+x,int32(2))
W=l0+o<<4
at= *_i32(a,uint32(W)+8)
if at<=h{goto C
}
au= *_i32(a,uint32(W)+4)
y=int32(*_u16(a,uint32(au+j)))
av=base.B2i32(uint32(y)<uint32(b))
if uint32(y)<uint32(b){goto D
}
X=o
E:if uint32(y)<uint32(b){goto F
}
Y=x
G:z=X
p=Y
H:if p<z{n=z
x=p
goto B
}
c=p
goto m
C:z=n
p=o+1
goto H
D:X=n
goto E
F:Y=o+1
goto G
n:A=e
q=g
I:r=base.I32_div_s(A+q,int32(2))
Z=l0+r<<4
aw= *_i32(a,uint32(Z)+8)
if aw<h{goto J
}
ax= *_i32(a,uint32(Z)+4)
B=int32(*_u16(a,uint32(ax+j)))
ay=base.B2i32(uint32(b)<uint32(B))
if uint32(b)<uint32(B){goto K
}
aa=q
L:if uint32(b)<uint32(B){goto M
}
ab=r+1
N:s=aa
C=ab
O:if C<s{A=C
q=s
goto I
}
D=s
goto o
J:s=q
C=r+1
goto O
K:aa=r
goto L
M:ab=A
goto N
p:ae=ad
goto q
r:E= -1
goto s
t: *_i32(a,uint32(l5))=i
*_i32(a,uint32(l6))=E
goto u
v:if i==T{goto a
}
f=c
g=t
h=i
goto i
b:if d<l3{goto P
}
N=l3
Q:if N<=F{goto c
}
aE= *_i32(a,uint32(G)+4)
an=F
O=aE+af
P=l2+af
R:aF=int32(*_u16(a,uint32(O)))
aG=int32(*_u16(a,uint32(P)))
if aF!=aG{goto c
}
ao= *_i32(a,uint32(l4))
u=an+1
if u<ao{goto S
}
ap=u
T: *_i32(a,uint32(l4))=ap
aq=2
if u!=N{an=u
O=O+aq
P=P+aq
goto R
}
goto c
y:K=1
ak=ah-K
if ak!=0{I=I+K
J=J+K
ah=ak
goto x
}
L=H
goto e
z:am=al
goto A
P:N=d
goto Q
S:ap=ao
goto T
}
func Fn36150(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var X,Y,u,v,D,c,E,Z,F,aa,ab,p,d,i,ac,q int32
var ad,ae,af,ag,ah,ai,aj,ak,G,w,b,r,x,H,I,J int32
var al,am,j,an,ao,ap,aq,ar,as,K,k,y,e,l,at,s int32
var au,av,aw,ax,ay,az,aA,aB,L,z,A,t,n,N,aC,B int32
var O,f,g,C,aD,P,aE,aF,aG,aH,o,Q,aI,aJ,aK,aL int32
var aM,aN,aO,aP,R,S,aQ,aR,T,h,U,V,W int32
X= *_i32(a,uint32(l3)+12)
Y= *_i32(a,uint32(X)+8)
u=Y&8
v= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(v){goto i
}
c= *_i32(a,uint32(l3)+8)
if u==0{goto j
}
p=c
k:d=v
i=0
l:ac= *_i32(a,uint32(p)+20)
q=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,d,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(p))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if 127<uint32(q){b=d
r=i
goto d
}
ah= *_i32(a,uint32(p)+48)
ai=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,q,4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{b=d
r=i
goto d
}
ak=base.I32_div_u_s(-2147483601-q,int32(10))
if ak<i{goto m
}
G=i*10+q-48
w=d+af
if uint32(w)<uint32(l1){d=w
i=G
goto l
}
b=w
r=G
d:x= -201
if 100000<uint32(r){h=x
goto c
}
H= *_i32(a,uint32(l0))
I=base.B2i32(b!=H)
if I==0{goto n
}
j=r
o:if uint32(l1)<=uint32(b){goto b
}
an= *_i32(a,uint32(c)+20)
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(c))
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ao==44{goto p
}
if b==H{goto b
}
f=b
g=j
C=2
e:if uint32(l1)<=uint32(f){goto b
}
aD= *_i32(a,uint32(c)+20)
P=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,f,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(c))
aG=m.T0[aF].(func(*base.Module,int32)int32)(m,f)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
o=aG+f
Q= *_i32(a,uint32(l3)+12)
aI=int32(*_u8(a,uint32(Q)+1))
if aI&2!=0{goto q
}
R=o
S=P
r:if S!=125{goto b
}
if g== -1{goto f
}
if j<=g{goto f
}
aQ= *_i32(a,uint32(l3)+12)
aR=int32(*_u8(a,uint32(aQ)+4))
if aR&32==0{U=j
V=1
W=g
goto g
}
return-202
i:if u!=0{goto s
}
D= -100
t:return D
s:D=1
goto t
g: *_i32(a,uint32(l2)+24)=U
*_i32(a,uint32(l2)+20)=W
*_i32(a,uint32(l2)+32)=V
*_i32(a,uint32(l2))=11
*_i32(a,uint32(l0))=R
return C
f:U=g
V=0
W=j
goto g
c:return h
j:E= -100
Z= *_i32(a,uint32(c)+20)
F=m.T0[Z].(func(*base.Module,int32,int32)int32)(m,v,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if uint32(F-40)<2{h=E
goto c
}
if F==124{h=E
goto c
}
ab= *_i32(a,uint32(l3)+8)
p=ab
goto k
a:return 0
m:return-201
b:if u!=0{goto u
}
T= -123
v:h=T
goto c
n:J=0
al= *_i32(a,uint32(l3)+12)
am=int32(*_u8(a,uint32(al)+8))
if am&16==J{goto b
}
j=J
goto o
w:O=0
if aC==O{goto b
}
f=n
g=B
C=O
goto e
p:K=0
k=b+ar
if uint32(k)<uint32(l1){goto x
}
n=k
N=K
y:aC=base.B2i32(n!=k)
if n!=k{goto z
}
B= -1
A:if I==0{goto w
}
f=n
g=B
C=0
goto e
x:y= *_i32(a,uint32(l3)+8)
e=k
l=K
B:at= *_i32(a,uint32(y)+20)
s=m.T0[at].(func(*base.Module,int32,int32)int32)(m,e,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(y))
aw=m.T0[av].(func(*base.Module,int32)int32)(m,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if 127<uint32(s){A=e
t=l
goto h
}
ay= *_i32(a,uint32(y)+48)
az=m.T0[ay].(func(*base.Module,int32,int32)int32)(m,s,4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{A=e
t=l
goto h
}
aB=base.I32_div_u_s(-2147483601-s,int32(10))
if aB<l{h=x
goto c
}
L=l*10+s-48
z=e+aw
if uint32(z)<uint32(l1){e=z
l=L
goto B
}
A=z
t=L
h:if 100000<uint32(t){h=x
goto c
}
n=A
N=t
goto y
z:B=N
goto A
q:aJ= *_i32(a,uint32(Q)+16)
if P!=aJ{goto b
}
if uint32(l1)<=uint32(o){goto b
}
aK= *_i32(a,uint32(c)+20)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,o,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(c))
aO=m.T0[aN].(func(*base.Module,int32)int32)(m,o)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
R=aO+o
S=aL
goto r
u:T=1
goto v
}
func Fn36172(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var N,O,h,o,P,p,q,Q,b,R,S,i,r,T,s,t int32
var d,u,v,w,U,j,x,y,V,z,W,X,A,c,Y,Z int32
var B,e,k,C,aa,D,E,f,F,G,H,ab,l,I,J,ac int32
var K,ad,n,ae,af,L,g int32
N= *_i32(a,uint32(l7))
switch N{case 0:goto d
case 1:goto e
case 2,3:goto f
default:}
b: *_i32(a,uint32(l3))=l4
*_i32(a,uint32(l1))=l2
*_i32(a,uint32(l6))=l5
g=0
c:return g
f: *_i32(a,uint32(l7))=0
goto b
e:Q= *_i32(a,uint32(l6))
if Q==l5{goto g
}
c= *_i32(a,uint32(l1))
if uint32(l2)<uint32(c){goto h
}
B=255
if uint32(B)<=uint32(l2){goto i
}
e=l2
j:if c<=e{goto k
}
n=c
l:if uint32(l2)<uint32(n){goto m
}
L=Fn36144(m,l0+48,n,l2)
a=m.M
if L<0{g=L
goto c
}
a: *_i32(a,uint32(l7))=2
goto b
d:O= *_i32(a,uint32(l6))
switch O-1{case 0:goto n
case 1:default:goto b
}
p= *_i32(a,uint32(l1))
q=Fn36144(m,l0+48,p,p)
a=m.M
if 0<=q{goto b
}
g=q
goto c
n:h= *_i32(a,uint32(l1))
if!(255<uint32(h)){o=l0+int32(uint32(h)>>3)&536870908
P= *_i32(a,uint32(o)+16)
*_i32(a,uint32(o)+16)=int32(int64(P)|int64(int32(1)<<(uint(h)%32)))
goto b
}
return-400
g:b= *_i32(a,uint32(l1))
if l5==1{goto o
}
if uint32(l2)<uint32(b){goto p
}
A=Fn36144(m,l0+48,b,l2)
a=m.M
if 0<=A{goto a
}
g=A
goto c
o:if 255<uint32(l2|b){goto q
}
if uint32(l2)<uint32(b){goto r
}
i=l0+16
if(b+l2)&1==0{goto s
}
t=b
t:if l2==b{goto a
}
d=t
u:u=3
v=536870908
w=i+int32(uint32(d)>>(uint(u)%32))&v
U= *_i32(a,uint32(w))
j=1
*_i32(a,uint32(w))=int32(int64(U)|int64(j<<(uint(d)%32)))
x=d+j
y=i+int32(uint32(x)>>(uint(u)%32))&v
V= *_i32(a,uint32(y))
*_i32(a,uint32(y))=int32(int64(V)|int64(j<<(uint(x)%32)))
z=d+2
if l2+1!=z{d=z
goto u
}
goto a
q:return-400
r:R= *_i32(a,uint32(l8)+12)
S=int32(*_u8(a,uint32(R)+10))
if S&64!=0{goto a
}
return-203
s:r=i+int32(uint32(b)>>3)&536870908
T= *_i32(a,uint32(r))
s=1
*_i32(a,uint32(r))=int32(int64(T)|int64(s<<(uint(b)%32)))
t=b+s
goto t
p:W= *_i32(a,uint32(l8)+12)
X=int32(*_u8(a,uint32(W)+10))
if X&64!=0{goto a
}
return-203
h:Y= *_i32(a,uint32(l8)+12)
Z=int32(*_u8(a,uint32(Y)+10))
if Z&64!=0{goto a
}
return-203
i:e=B
goto j
k:k=l0+16
if(e+c)&1==0{goto v
}
E=c
w:if c!=e{goto x
}
y:ad= *_i32(a,uint32(l1))
n=ad
goto l
v:C=k+int32(uint32(c)>>3)&536870908
aa= *_i32(a,uint32(C))
D=1
*_i32(a,uint32(C))=int32(int64(aa)|int64(D<<(uint(c)%32)))
E=c+D
goto w
x:f=E
z:F=3
G=536870908
H=k+int32(uint32(f)>>(uint(F)%32))&G
ab= *_i32(a,uint32(H))
l=1
*_i32(a,uint32(H))=int32(int64(ab)|int64(l<<(uint(f)%32)))
I=f+l
J=k+int32(uint32(I)>>(uint(F)%32))&G
ac= *_i32(a,uint32(J))
*_i32(a,uint32(J))=int32(int64(ac)|int64(l<<(uint(I)%32)))
K=f+2
if e+1!=K{f=K
goto z
}
goto y
m:ae= *_i32(a,uint32(l8)+12)
af=int32(*_u8(a,uint32(ae)+10))
if af&64!=0{goto a
}
return-203
}
func Fn36248(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,k,w,x,l,y,z,n,h,o,c,p,A,B,q,C int32
var D,E,r,F,e,s,i,G,H,f,t,u,I,J,j,v int32
var d int32
var g int64
b=int32(*_u8(a,uint32(l4)))
if uint32((b-65)&255)<=25{goto k
}
if uint32((b-97)&255)<=25{goto l
}
n=l3&1
if n!=0{goto e
}
if l2==0{goto e
}
if b!=223{goto e
}
*_i64(a,uint32(l6)+68)=493921239123
g=8589934593
*_i64(a,uint32(l6)+60)=g
*_i64(a,uint32(l6)+48)=356482285683
*_i64(a,uint32(l6)+40)=g
*_i64(a,uint32(l6)+28)=356482285651
*_i64(a,uint32(l6)+20)=g
*_i64(a,uint32(l6)+8)=493921239155
*_i64(a,uint32(l6))=g
return 4
a:return d
f: *_i32(a,uint32(l6)+8)=223
*_i64(a,uint32(l6))=4294967298
C=int32(*_u8(a,uint32(l4)))
if C!=83{goto g
}
D=int32(*_u8(a,uint32(l4)+1))
if D!=83{goto g
}
e=1
h:s=l6+e*20
*_i64(a,uint32(s)+8)=493921239123
*_i64(a,uint32(s))=8589934594
i=e+1
G=int32(*_u8(a,uint32(l4)))
if G!=115{f=i
goto i
}
H=int32(*_u8(a,uint32(l4)+1))
if H==83{j=i
goto j
}
f=i
i:t=l6+f*20
*_i64(a,uint32(t)+8)=356482285683
*_i64(a,uint32(t))=8589934594
u=f+1
I=int32(*_u8(a,uint32(l4)))
if I!=115{j=u
goto j
}
J=int32(*_u8(a,uint32(l4)+1))
if J==115{d=4
goto a
}
j=u
j:v=l6+j*20
*_i64(a,uint32(v)+8)=493921239155
*_i64(a,uint32(v))=8589934594
return 4
b:d=1
goto a
k:if l2==0{goto c
}
if b!=83{goto c
}
k=l4+1
if uint32(l5)<=uint32(k){goto c
}
w=int32(*_u8(a,uint32(k)))
if w|32!=115{goto c
}
if l3&1==0{goto f
}
c: *_i64(a,uint32(l6))=4294967297
x=int32(*_u8(a,uint32(l4)))
*_i32(a,uint32(l6)+8)=x+32
goto b
l:if l2==0{goto d
}
if b!=115{goto d
}
l=l4+1
if uint32(l5)<=uint32(l){goto d
}
y=int32(*_u8(a,uint32(l)))
if y|32!=115{goto d
}
if l3&1==0{goto f
}
d: *_i64(a,uint32(l6))=4294967297
z=int32(*_u8(a,uint32(l4)))
*_i32(a,uint32(l6)+8)=z-32
goto b
e:h=0
if n!=0{d=h
goto a
}
if l0<=0{d=h
goto a
}
o=l0
c=l1
m:p= *_i32(a,uint32(c))
if b==p{goto n
}
B= *_i32(a,uint32(c+4))
if b!=B{goto o
}
*_i32(a,uint32(l6)+8)=p
*_i64(a,uint32(l6))=4294967297
goto b
n: *_i64(a,uint32(l6))=4294967297
A= *_i32(a,uint32(c+4))
*_i32(a,uint32(l6)+8)=A
goto b
o:q=o-1
if q==0{d=h
goto a
}
o=q
c=c+8
goto m
g: *_i64(a,uint32(l6)+28)=356482285651
*_i64(a,uint32(l6)+20)=8589934594
E=int32(*_u8(a,uint32(l4)))
if E!=83{goto p
}
r=2
F=int32(*_u8(a,uint32(l4)+1))
if F==115{f=r
goto i
}
e=r
goto h
p:e=2
goto h
}
func Fn36282(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,R,S,T,b,h,e,s,U,i,V,j,W,X,Y,t int32
var c,k,u,v,Z,w,g,aa,ab,x,ac,f,y,ad,ae,z int32
var af,ag,A,ah,ai,B,aj,ak,C,al,am,D,an,ao,E,l int32
var ap,aq,F,ar,G,H,n,as,I,o,p,J,at,K,L,N int32
var O,q,P,Q,au,av,d int32
_=aa
r=0
R=m.G0
S=m.G4
if R-S<65536{goto g
}
T=m.G0
b=T-80
m.G0=b
if uint32(l1)<uint32(l2){goto h
}
c=r
i:k=b+16+c
u=0
*_u8(a,uint32(k))=uint8(u)
v= *(*int32)(unsafe.Add(a,_consts[256]))
if v==u{goto c
}
*_i32(a,uint32(b)+12)=0
Z=m.G0
w=16
g=Z-w
m.G0=g
*_i32(a,uint32(g)+12)=k
*_i32(a,uint32(g)+8)=b+w
aa=Fn36271(m,v,g+8,b+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
m.G0=g+16
x= *_i32(a,uint32(b)+12)
if x==0{goto c
}
ac= *_i32(a,uint32(x))
d=ac
a:m.G0=b+80
return d
g:base.Wasm_trap_unreachable()
for{}
h:h=l1
e=r
j:s= -223
U= *_i32(a,uint32(l0)+20)
i=m.T0[U].(func(*base.Module,int32,int32)int32)(m,h,l2)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if 127<uint32(i){d=s
goto a
}
switch i-32{case 0,13:j=e
goto d
case 1,2,3,4,5,6,7,8,9,10,11,12:goto k
default:}
if i==95{j=e
goto d
}
k: *_u8(a,uint32(b+16+e))=uint8(i)
if 59<e{d=s
goto a
}
j=e+1
d:W= *_i32(a,uint32(l0))
X=m.T0[W].(func(*base.Module,int32)int32)(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
t=X+h
if uint32(t)<uint32(l2){h=t
e=j
goto j
}
c=j
goto i
b:return 0
c:f= -223
y=c-1
if 44<uint32(y){d=f
goto a
}
switch y{case 0:E=c
goto l
case 1:D=c
goto m
case 2,3:C=c
goto n
case 4:B=c
goto o
case 5,6,7,8,9,10:A=c
goto p
case 11,12,13,14:z=c
goto q
default:}
ad=int32(*_u8(a,uint32(b)+31))
ae=int32(*_u16(a,uint32(ad<<1)+uint32(_consts[257])))
z=c+ae
q:af=int32(*_u8(a,uint32(b)+27))
ag=int32(*_u16(a,uint32(af<<1)+uint32(_consts[257])))
A=z+ag
p:ah=int32(*_u8(a,uint32(b)+21))
ai=int32(*_u16(a,uint32(ah<<1)+uint32(_consts[257])))
B=A+ai
o:aj=int32(*_u8(a,uint32(b)+20))
ak=int32(*_u16(a,uint32(aj<<1)+uint32(_consts[257])))
C=B+ak
n:al=int32(*_u8(a,uint32(b)+18))
am=int32(*_u16(a,uint32(al<<1)+uint32(_consts[257])))
D=C+am
m:an=int32(*_u8(a,uint32(b)+17))
ao=int32(*_u16(a,uint32(an<<1)+uint32(_consts[257])))
E=D+ao
l:l=1
ap=int32(*_u8(a,uint32(k-l)))
aq=int32(*_u16(a,uint32(ap<<(uint(l)%32))+uint32(_consts[257])))
F=int32(*_u8(a,uint32(b)+16))
ar=int32(*_u16(a,uint32(F<<(uint(l)%32))+uint32(_consts[258])))
G=aq+(E+ar)
if 6900<uint32(G){d=f
goto a
}
H=G<<2
n=int32(*_i16(a,uint32(H)+uint32(_consts[259])))
if n<0{d=f
goto a
}
as=int32(*_u8(a,uint32(n)+uint32(_consts[260])))
if(as^F)&223!=0{d=f
goto a
}
I=n+26543012
if c==0{goto e
}
o=b+16
p=I
J=c
r:at=int32(*_u8(a,uint32(p)))
K=int32(*_u8(a,uint32(at)+uint32(_consts[261])))
L=int32(*_u8(a,uint32(o)))
N=int32(*_u8(a,uint32(L)+uint32(_consts[261])))
if L==0{goto f
}
O=255
if N&O!=K&O{goto f
}
q=1
P=J-q
if P!=0{o=o+q
p=p+q
J=P
goto r
}
e:au=int32(*_u8(a,uint32(c+I)))
if au!=0{d=f
goto a
}
av=int32(*_i16(a,uint32(H)+uint32(_consts[262])))
d=av
goto a
s:Q=255
if N&Q!=K&Q{d=f
goto a
}
goto e
f:goto s
}
func Fn37402(m*base.Module,l0 int32)int32{a:=m.M
var p,d,a3,q,a4,l,a5,a6,a7,ai,a8,aj,n,a9,ak,al int32
var am,an,ao,ba,bb,bc,ap,c,b,bd,aq,ar,be,as,r,bf int32
var s,bg,bh,bi,bj,K,at,au,bk,t,bl,bm,bn,bo,bp,bq int32
var L,av,aw,ax,ay,az,br,bs,e,aA,aB,aC,N,O,u,aD int32
var P,aE,Q,R,v,aF,S,aG,w,T,x,aH,U,aI,V,aJ int32
var g,h,i,o,bt,W,y,z,X,aK,Y,aL,aM,Z,A,B int32
var aa,aN,aO,aP,ab,C,ac,aQ,ad,aR,aS,ae,j,k,aT,aU int32
var aV,aW,aX,aY,bu,bv,bw,D,E,F,af,aZ,bx,ag,G,ah int32
var H,I,a0,J,by,a1,a2,bz,bA,f int32
_,_,_,_,_=a6,bh,bn,bw,bz
p=m.G0
d=p+ -64
m.G0=d
a3= *_i32(a,uint32(l0)+8)
Fn38023(m,a3)
a=m.M
*_i32(a,uint32(l0)+8)=0
q= *_i32(a,uint32(l0))
if 0<=q{goto o
}
p:l=Fn38022(m,128)
a=m.M
if l==0{goto q
}
*_i32(a,uint32(d)+48)=q
a6=Fn37958(m,l,128,9097492,p+-16)
a=m.M
a7=m.ExcPending
if a7!=0{goto d
}
ai=0
*_u8(a,uint32(l)+127)=uint8(ai)
a8=Fn37997(m,l)
a=m.M
ag=l
G=a8
ah=ai
H=1
I=l
f:if G!= -1{goto r
}
s:Fn38023(m,I)
a=m.M
by= *(*int32)(unsafe.Add(a,_consts[263]))
f=by
a:m.G0=d- -64
return f
t:aj=q<<3
n= *_i32(a,uint32(aj)+uint32(_consts[264]))
a9= *_i32(a,uint32(aj)+uint32(_consts[265]))
switch a9-1{case 0:goto u
case 1:goto v
case 2:goto w
default:f=n
goto a
}
o:a4= *(*int32)(unsafe.Add(a,_consts[266]))
if q<a4{goto t
}
goto p
q:a5= *(*int32)(unsafe.Add(a,_consts[263]))
f=a5
goto a
d:return 0
g:af=Fn37997(m,E)
a=m.M
if n==0{goto x
}
aZ=Fn37997(m,n)
a=m.M
if uint32(-3-aZ)<uint32(af){goto y
}
ag=E
G=af+aZ+2
ah=n
H=0
I=F
goto f
e:E=D
F=D
goto g
z:av= *_i32(a,uint32(l0)+4)
aw= *(*int32)(unsafe.Add(a,_consts[40]))
if aw==0{goto A
}
ay=aw
B:if uint32(av)<=76{goto C
}
az=0
D:br=int32(*_u16(a,uint32(az<<1)+uint32(_consts[41])))
bs= *_i32(a,uint32(ay)+20)
e=Fn37851(m,br+26781896,bs)
a=m.M
if(b^e)&3!=0{goto E
}
aA=0
aB=base.B2i32(c!=aA)
if e&3==aA{goto F
}
if c==0{goto G
}
aC=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(b))=uint8(aC)
if aC==0{goto H
}
N=1
O=b+N
u=c-N
aD=0
P=e+N
if P&3==aD{goto h
}
if u==0{goto h
}
aE=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(O))=uint8(aE)
if aE==0{j=u
k=O
goto b
}
Q=2
R=b+Q
v=c-Q
aF=0
S=e+Q
if S&3==aF{goto i
}
if v==0{goto i
}
aG=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(R))=uint8(aG)
if aG==0{j=v
k=R
goto b
}
w=3
T=b+w
x=c-w
aH=0
U=e+w
if U&w==aH{goto j
}
if x==0{goto j
}
aI=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(T))=uint8(aI)
if aI==0{j=x
k=T
goto b
}
V=4
aJ=c-V
g=aJ
h=b+V
i=e+V
o=base.B2i32(aJ!=0)
c:if o==0{ae=h
goto k
}
bt=int32(*_u8(a,uint32(i)))
if bt==0{goto I
}
if uint32(g)<4{A=g
B=h
aa=i
goto l
}
W=g
y=h
z=i
J:X= *_i32(a,uint32(z))
aK= -2139062144
if(16843008-X|X)&aK!=aK{aN=W
aO=y
aP=z
goto K
}
*_i32(a,uint32(y))=X
Y=4
aL=y+Y
aM=z+Y
Z=W-Y
if 3<uint32(Z){W=Z
y=aL
z=aM
goto J
}
A=Z
B=aL
aa=aM
l:if A==0{ae=B
goto k
}
aN=A
aO=B
aP=aa
K:ab=aN
C=aO
ac=aP
L:aQ=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(C))=uint8(aQ)
if aQ==0{goto M
}
ad=1
aR=C+ad
aS=ab-ad
if aS!=0{ab=aS
C=aR
ac=ac+ad
goto L
}
ae=aR
k:j=0
k=ae
b:if j!=0{goto N
}
O:aT=0
*_u8(a,uint32(b+ap))=uint8(aT)
aU= *_i32(a,uint32(l0)+4)
aV= *(*int32)(unsafe.Add(a,_consts[40]))
if aV==aT{goto P
}
aX=aV
Q:if uint32(aU)<=76{goto R
}
aY=0
S:bu=int32(*_u16(a,uint32(aY<<1)+uint32(_consts[41])))
bv= *_i32(a,uint32(aX)+20)
bw=Fn37851(m,bu+26781896,bv)
a=m.M
D=b
goto e
m:if L!=0{E=L
F=0
goto g
}
f=n
goto a
w:as= *_i32(a,uint32(l0)+4)
r=as&255
if r==0{f=n
goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[267]))
if bf<=r{goto T
}
K=r<<3
at=8388607
au=int32(uint32(as)>>8)&at
if au==at{goto n
}
bk= *_i32(a,uint32(K)+uint32(_consts[268]))
if bk!=1{goto n
}
t=Fn38022(m,128)
a=m.M
if t==0{goto U
}
*_i32(a,uint32(d)+16)=au
bm= *_i32(a,uint32(K)+uint32(_consts[269]))
*_i32(a,uint32(d)+20)=bm
bn=Fn37958(m,t,128,8630830,p+-48)
a=m.M
bo=m.ExcPending
if bo!=0{goto d
}
bp=0
*_u8(a,uint32(t)+127)=uint8(bp)
D=t
goto e
v:aq= *_i32(a,uint32(l0)+4)
if uint32(aq-3)<4294967287{goto V
}
ar=2-aq
W:be= *_i32(a,uint32(ar<<2)+uint32(_consts[270]))
L=be
goto m
u:ak= *_i32(a,uint32(l0)+4)
al= *(*int32)(unsafe.Add(a,_consts[40]))
if al==0{goto X
}
an=al
Y:if uint32(ak)<=76{goto Z
}
ao=0
aa:ba=int32(*_u16(a,uint32(ao<<1)+uint32(_consts[41])))
bb= *_i32(a,uint32(an)+20)
bc=Fn37851(m,ba+26781896,bb)
a=m.M
ap=Fn37997(m,bc)
a=m.M
c=ap+1
b=Fn38022(m,c)
a=m.M
if b!=0{goto z
}
bd= *(*int32)(unsafe.Add(a,_consts[263]))
f=bd
goto a
X:am=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=am
an=am
goto Y
Z:ao=ak
goto aa
V:ar=9
goto W
T:s=Fn38022(m,128)
a=m.M
if s==0{goto ab
}
*_i32(a,uint32(d)+32)=r
bh=Fn37958(m,s,128,8445118,p+-32)
a=m.M
bi=m.ExcPending
if bi!=0{goto d
}
bj=0
*_u8(a,uint32(s)+127)=uint8(bj)
D=s
goto e
ab:bg= *(*int32)(unsafe.Add(a,_consts[263]))
f=bg
goto a
n:bq= *_i32(a,uint32(K)+uint32(_consts[269]))
L=bq
goto m
U:bl= *(*int32)(unsafe.Add(a,_consts[263]))
f=bl
goto a
A:ax=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=ax
ay=ax
goto B
C:az=av
goto D
E:A=c
B=b
aa=e
goto l
F:g=c
h=b
i=e
o=aB
goto c
G:g=c
h=b
i=e
o=aB
goto c
H:j=c
k=b
goto b
h:g=u
h=O
i=P
o=base.B2i32(u!=aD)
goto c
i:g=v
h=R
i=S
o=base.B2i32(v!=aF)
goto c
j:g=x
h=T
i=U
o=base.B2i32(x!=aH)
goto c
I:j=g
k=h
goto b
M:j=ab
k=C
goto b
N:base.MemoryFill(m,k,int32(0),j)
goto O
P:aW=28255024
*(*int32)(unsafe.Add(a,_consts[40]))=aW
aX=aW
goto Q
R:aY=aU
goto S
x:ag=E
G=af
ah=0
H=1
I=F
goto f
y:Fn38023(m,F)
a=m.M
bx= *(*int32)(unsafe.Add(a,_consts[263]))
f=bx
goto a
ac: *_i32(a,uint32(d)+8)=ag
if H!=0{goto ad
}
a1=9614983
ae: *_i32(a,uint32(d)+4)=a1
if H!=0{goto af
}
a2=ah
ag: *_i32(a,uint32(d))=a2
bz=Fn37958(m,J,a0,8606163,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto d
}
*_i32(a,uint32(l0)+8)=J
Fn38023(m,I)
a=m.M
f=J
goto a
r:a0=G+1
J=Fn38022(m,a0)
a=m.M
if J!=0{goto ac
}
goto s
ad:a1=9844351
goto ae
af:a2=9844351
goto ag
}
func Fn37452(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var z,ag,f,b,q,r,A,g,B,C,ah,D,E,s,F,G int32
var H,ai,I,J,t,K,aj,u,ak,al,am,an,h,v,L,N int32
var O,ao,w,ap,aq,ar,as,at,P,au,av,d int32
var Q,c,R,S,i,aw,T,U,j,ax,ay,az,V,W,x,k int64
var aA,X,Y,aB,Z,l,n,aa,aC,ab,ac,y,o,aD,ad,ae int64
var aE,aF,e,p,af int64
z=0
Q=0
ag=m.G0
f=ag-16
m.G0=f
b=Fn38022(m,72)
a=m.M
if b==z{goto e
}
*_i32(a,uint32(b)+40)=0
c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+56)=c
q=b+4
if l1==c{goto f
}
*_i64(a,uint32(f)+8)=1
g=b+16
R=16
B=0
if l1!=0{goto g
}
h:s=1
b:if s!=0{goto i
}
j:if l2!=0{goto k
}
l:K= *_i32(a,uint32(b)+40)
if K==0{goto m
}
*_i32(a,uint32(K)+40)=0
aj= *_i32(a,uint32(b)+40)
*_i64(a,uint32(aj)+32)=0
V= *_i64(a,uint32(b)+24)
W= *_i64(a,uint32(b)+32)
if uint64(W)<uint64(V){goto n
}
x=W
o: *_i64(a,uint32(b)+24)=x
k=x
p:aA= *_i64(a,uint32(b)+8)
if uint64(k)<uint64(aA){goto q
}
r:am= *_i32(a,uint32(b))
Fn38023(m,am)
a=m.M
an= *_i32(a,uint32(b)+4)
Fn38023(m,an)
a=m.M
s:Fn38023(m,b)
a=m.M
d=0
a:m.G0=f+16
return d
e:d=0
goto a
f:r=Fn38022(m,8)
a=m.M
*_i32(a,uint32(q))=r
if r!=0{*_i64(a,uint32(r))=0
d=b
goto a
}
Fn38023(m,b)
a=m.M
A=0
if l2!=0{goto t
}
u:d=A
goto a
t: *_i32(a,uint32(l2)+4)=A
*_i32(a,uint32(l2))=14
goto u
v:h=l0
Z=l1
l=Q
n=Q
v=z
w:L=h+8
aa= *_i64(a,uint32(L))
if aa!=0{goto x
}
e=l
p=n
y:af=Z-1
if af!=0{h=h+16
Z=af
l=e
n=p
v=v+8
goto w
}
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b)+24)=e
av= *_i32(a,uint32(b)+4)
*_i64(a,uint32(av+base.I32_wrap_i64(e)<<3))=p
*_i64(a,uint32(b)+48)=p
d=b
goto a
g:S= *_i64(a,uint32(g))
i=S+l1
if uint64(S)<=uint64(i){goto z
}
A:C=0
Fn37398(m,B,14,C)
a=m.M
s=C
goto b
B:ah= *_i32(a,uint32(b))
D=Fn38025(m,ah,base.I32_wrap_i64(R*i))
a=m.M
if D==0{goto C
}
*_i64(a,uint32(g))=i
*_i32(a,uint32(b))=D
goto h
z:aw=base.I64_div_u_s(int64(4294967295),R)
if uint64(i)<=uint64(aw){goto B
}
goto A
C:E=0
Fn37398(m,B,14,E)
a=m.M
s=E
goto b
i:F=f+8
T=8
G=0
if l1!=0{goto D
}
E:t=1
c:if t!=0{goto v
}
ay= *_i64(a,uint32(g))
*_i64(a,uint32(g))=ay-l1
goto j
D:U= *_i64(a,uint32(F))
j=U+l1
if uint64(U)<=uint64(j){goto F
}
G:H=0
Fn37398(m,G,14,H)
a=m.M
t=H
goto c
H:ai= *_i32(a,uint32(q))
I=Fn38025(m,ai,base.I32_wrap_i64(T*j))
a=m.M
if I==0{goto I
}
*_i64(a,uint32(F))=j
*_i32(a,uint32(q))=I
goto E
F:ax=base.I64_div_u_s(int64(4294967295),T)
if uint64(j)<=uint64(ax){goto H
}
goto G
I:J=0
Fn37398(m,G,14,J)
a=m.M
t=J
goto c
k: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=14
goto l
m:az= *_i64(a,uint32(b)+24)
k=az
goto p
n:x=V
goto o
q:u=base.I32_wrap_i64(k)<<4
X=k
J:ak= *_i32(a,uint32(b))
al= *_i32(a,uint32(ak+u))
Fn38023(m,al)
a=m.M
Y=X+1
aB= *_i64(a,uint32(b)+8)
if uint64(Y)<uint64(aB){u=u+16
X=Y
goto J
}
goto r
x:N= *_i32(a,uint32(h))
if N!=0{at= *_i32(a,uint32(b))
P=at+base.I32_wrap_i64(l)<<4
*_i64(a,uint32(P)+8)=aa
au= *_i32(a,uint32(b)+4)
*_i64(a,uint32(au+v))=n
*_i32(a,uint32(P))=N
aF= *_i64(a,uint32(L))
e=l+1
p=aF+n
goto y
}
if l2!=0{goto K
}
L:O= *_i32(a,uint32(b)+40)
if O==0{goto M
}
*_i32(a,uint32(O)+40)=0
ao= *_i32(a,uint32(b)+40)
*_i64(a,uint32(ao)+32)=0
ab= *_i64(a,uint32(b)+24)
ac= *_i64(a,uint32(b)+32)
if uint64(ac)<uint64(ab){goto N
}
y=ac
O: *_i64(a,uint32(b)+24)=y
o=y
P:aD= *_i64(a,uint32(b)+8)
if uint64(o)<uint64(aD){goto Q
}
d:ar= *_i32(a,uint32(b))
Fn38023(m,ar)
a=m.M
as= *_i32(a,uint32(b)+4)
Fn38023(m,as)
a=m.M
goto s
K: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=18
goto L
M:aC= *_i64(a,uint32(b)+24)
o=aC
goto P
N:y=ab
goto O
Q:w=base.I32_wrap_i64(o)<<4
ad=o
R:ap= *_i32(a,uint32(b))
aq= *_i32(a,uint32(ap+w))
Fn38023(m,aq)
a=m.M
ae=ad+1
aE= *_i64(a,uint32(b)+8)
if uint64(ae)<uint64(aE){w=w+16
ad=ae
goto R
}
goto d
goto d
}
func Fn37510(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var az,k,r,N,O,P,Q,R,S,s,aA,t,b,T,U,aB int32
var aC,u,aD,v,V,W,aE,aF,w,x,aG,aH,aI,X,aJ,aK int32
var d,aL,y,z,Y,A,aM,aN,e,aO,B,C,Z,D,aP,aQ int32
var aR,aa,aS,aT,aU,c,ab,E,F,ac,ad,g,f,ae,af,ag int32
var aV,ah,ai,aW,aX,aY,l int32
var aZ,i,aj,ak,al,G,j,am,an,a0,n,a1,H,ao,ap,a2 int64
var aq,o,a3,a4,I,ar,as,a5,p,J,h,at,q,a6,au,av int64
var aw,a7,a8,a9,ba,bb,bc,bd,K,be,ax,ay,L int64
az=m.G0
k=az-16
m.G0=k
r= -1
N=18
aZ= *_i64(a,uint32(l0)+48)
if uint64(aZ)<=uint64(l1){t=N
goto d
}
O=base.I32_wrap_i64(l1)
P= *_i32(a,uint32(l0)+64)
Q=l2&8
if Q==0{goto h
}
i:S=P+O<<4
s= *_i32(a,uint32(S))
if s==0{t=N
goto d
}
if Q!=0{b=s
goto b
}
aA=int32(*_u8(a,uint32(S)+12))
if aA&1==0{b=s
goto b
}
t=23
d:Fn37398(m,l0+8,t,0)
a=m.M
b=0
b:if b==0{l=r
goto c
}
T=l0+8
U=Fn37387(m,l0,l1,l2,T)
a=m.M
if U==0{goto j
}
aB= *_i32(a,uint32(U)+48)
aC=Fn37517(m,aB,0,l2,T)
a=m.M
u=aC
k:if u==0{l=r
goto c
}
aD= *_i32(a,uint32(l0)+64)
v=aD+base.I32_wrap_i64(l1)<<4
V=l2&8
if V!=0{goto e
}
W= *_i32(a,uint32(v)+8)
if W==0{goto e
}
aE=Fn37502(m,W,l3)
a=m.M
aF=m.ExcPending
if aF!=0{goto l
}
if aE<0{goto m
}
i= *_i64(a,uint32(l3))
aj=i&64
x= *_i32(a,uint32(b)+16)
if 4294967294<=uint32(x){goto n
}
if aj!=0{goto o
}
al=i
p: *_u16(a,uint32(l3)+52)=uint16(x)
G=al|64
q: *_i64(a,uint32(l3))=G
j=G
r:am=68
if j&am!=am{n=j
goto f
}
aI=int32(*_u16(a,uint32(l3)+52))
if aI!=0{n=j
goto f
}
an=j|8
*_i64(a,uint32(l3))=an
a0= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(l3)+32)=a0
n=an
f:X= *_i32(a,uint32(v)+4)
if X==0{h=n
goto a
}
aJ=int32(*_u8(a,uint32(X)))
if aJ&32==0{h=n
goto a
}
aK=m.G0
d=aK-48
m.G0=d
aL=int32(*_u8(a,uint32(b)+7))
if aL==1{goto s
}
H=0
*_i64(a,uint32(d)+32)=H
*_i64(a,uint32(d)+40)=H
*_i64(a,uint32(d)+24)=H
y=int32(*_u16(a,uint32(b)+22))
*_i32(a,uint32(d)+12)=y&31
z=int32(*_u16(a,uint32(b)+20))
*_i32(a,uint32(d)+8)=int32(uint32(z)>>11)
*_i32(a,uint32(d)+20)=int32(uint32(y)>>9)+80
Y=5
*_i32(a,uint32(d)+4)=int32(uint32(z)>>(uint(Y)%32))&63
A=1
*_i32(a,uint32(d))=z<<(uint(A)%32)&62
*_i32(a,uint32(d)+32)= -1
*_i32(a,uint32(d)+16)=int32(uint32(y)>>(uint(Y)%32))&15-A
ao=Fn37819(m,d)
a=m.M
*_u8(a,uint32(b)+7)=uint8(A)
*_i64(a,uint32(b)+96)=ao
ap=ao
t:m.G0=d+48
*_i64(a,uint32(l3)+40)=ap
a2= *_i64(a,uint32(l3))
J=a2|16
u: *_i64(a,uint32(l3))=J
h=J
a:if V!=0{L=h
goto g
}
aT= *_i32(a,uint32(l0)+24)
if aT&8==0{L=h
goto g
}
at= *_i64(a,uint32(l0)+104)
if at==0{goto v
}
ax=h
ay=at
w: *_i64(a,uint32(l3)+40)=ay
aY=8
*_u16(a,uint32(l3)+52)=uint16(aY)
L=ax&4294967207|80
g: *_i32(a,uint32(l3)+8)=u
*_i64(a,uint32(l3)+16)=l1
*_i64(a,uint32(l3))=L|3
l=0
c:m.G0=k+16
return l
h:R= *_i32(a,uint32(P+O<<4)+4)
if R!=0{b=R
goto b
}
goto i
j:u=0
goto k
e:aq= -1
*_i64(a,uint32(l3)+16)=aq
*_i32(a,uint32(l3)+8)=0
o=0
*_i64(a,uint32(l3))=o
*_i64(a,uint32(l3)+48)=o
*_i64(a,uint32(l3)+40)=aq
*_i64(a,uint32(l3)+24)=o
*_i64(a,uint32(l3)+32)=o
aM= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l3)+48)=aM
a3= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l3)+24)=a3
aN=m.G0
e=aN-48
m.G0=e
aO=int32(*_u8(a,uint32(b)+7))
if aO==1{goto x
}
I=0
*_i64(a,uint32(e)+32)=I
*_i64(a,uint32(e)+40)=I
*_i64(a,uint32(e)+24)=I
B=int32(*_u16(a,uint32(b)+22))
*_i32(a,uint32(e)+12)=B&31
C=int32(*_u16(a,uint32(b)+20))
*_i32(a,uint32(e)+8)=int32(uint32(C)>>11)
*_i32(a,uint32(e)+20)=int32(uint32(B)>>9)+80
Z=5
*_i32(a,uint32(e)+4)=int32(uint32(C)>>(uint(Z)%32))&63
D=1
*_i32(a,uint32(e))=C<<(uint(D)%32)&62
*_i32(a,uint32(e)+32)= -1
*_i32(a,uint32(e)+16)=int32(uint32(B)>>(uint(Z)%32))&15-D
ar=Fn37819(m,e)
a=m.M
*_u8(a,uint32(b)+7)=uint8(D)
*_i64(a,uint32(b)+96)=ar
as=ar
y:m.G0=e+48
*_i64(a,uint32(l3)+40)=as
a5= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l3)+32)=a5
aP= *_i32(a,uint32(b)+16)
*_u16(a,uint32(l3)+52)=uint16(aP)
aQ=int32(*_u16(a,uint32(b)+84))
*_u16(a,uint32(l3)+54)=uint16(aQ)
aR=int32(*_u8(a,uint32(b)+6))
p=base.I64_extend_i32_u(aR<<5|220)&252
*_i64(a,uint32(l3))=p
aa= *_i32(a,uint32(v)+4)
if aa==0{h=p
goto a
}
aS=int32(*_u8(a,uint32(aa)))
if aS&1==0{h=p
goto a
}
J=p&244
goto u
l:return 0
m:w=l0+8
if w!=0{goto z
}
A:l=r
goto c
z: *_i32(a,uint32(w)+4)=0
*_i32(a,uint32(w))=15
goto A
n:if aj!=0{goto B
}
C:G=i&4294967223
goto q
B:aG=int32(*_u16(a,uint32(l3)+52))
if aG!=0{j=i
goto r
}
goto C
o:aH=int32(*_u16(a,uint32(l3)+52))
if x==aH{goto D
}
ak=i&4294967287
E:al=ak
goto p
D:ak=i
goto E
s:a1= *_i64(a,uint32(b)+96)
ap=a1
goto t
x:a4= *_i64(a,uint32(b)+96)
as=a4
goto y
v: *_i32(a,uint32(k)+12)=563657728
aU=m.G0
c=aU-48
m.G0=c
q=0
*_i64(a,uint32(c)+32)=q
*_i64(a,uint32(c)+40)=q
*_i64(a,uint32(c)+24)=q
ab=k+12
E=int32(*_u16(a,uint32(ab)+2))
*_i32(a,uint32(c)+12)=E&31
F=int32(*_u16(a,uint32(ab)))
*_i32(a,uint32(c)+8)=int32(uint32(F)>>11)
*_i32(a,uint32(c)+20)=int32(uint32(E)>>9)+80
ac=5
*_i32(a,uint32(c)+4)=int32(uint32(F)>>(uint(ac)%32))&63
ad=1
*_i32(a,uint32(c))=F<<(uint(ad)%32)&62
*_i32(a,uint32(c)+32)= -1
*_i32(a,uint32(c)+16)=int32(uint32(E)>>(uint(ac)%32))&15-ad
g=m.G0
f=g+ -64
m.G0=f
a6=Fn37818(m,c)
a=m.M
ae=g+ -16
af=g+ -12
ag=g+ -8
Fn37816(m,ae,af,g+-52,ag)
a=m.M
aV= *_i32(a,uint32(f)+12)
ah= *_i32(a,uint32(f)+52)
ai= *_i32(a,uint32(c)+32)
aW= *_i32(a,uint32(f)+48)
if ai!=aW{goto F
}
au=q
G:if 0<=ai{goto H
}
av=0
I:aw=a6-(av+base.I64_extend_i32_s(ah))
Fn37816(m,ae,af,g+-52,ag)
a=m.M
a7=int64(*_i32(a,uint32(f)+52))
aX=Fn37813(m,aw+a7,g+-48)
a=m.M
if 0<=aX{goto J
}
*(*int32)(unsafe.Add(a,_consts[39]))=61
K= -1
K:m.G0=f- -64
m.G0=c+48
*_i64(a,uint32(l0)+104)=K
be= *_i64(a,uint32(l3))
ax=be
ay=K
goto w
F:au=base.I64_extend_i32_s(aV-ah)
goto G
H:av=au
goto I
J:a8= *_i64(a,uint32(f)+56)
*_i64(a,uint32(c)+40)=a8
a9= *_i64(a,uint32(f)+48)
*_i64(a,uint32(c)+32)=a9
ba= *_i64(a,uint32(f)+40)
*_i64(a,uint32(c)+24)=ba
bb= *_i64(a,uint32(f)+32)
*_i64(a,uint32(c)+16)=bb
bc= *_i64(a,uint32(f)+24)
*_i64(a,uint32(c)+8)=bc
bd= *_i64(a,uint32(f)+16)
*_i64(a,uint32(c))=bd
K=aw
goto K
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
