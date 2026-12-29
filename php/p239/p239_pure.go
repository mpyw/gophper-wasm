//go:build !arm64 && !amd64

package p239
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p238"
"math"
"unsafe"
)
func Fn366(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var n,aB,c,H,aC,aD,aE,aF,aG,b,r,I,J,aH,aI,aJ int32
var K,s,L,g,N,O,d,P,Q,R,t,S,h,T,U,e int32
var V,W,X,u,Y,i,Z,aa,f,ab,ac,ad,k,ae,aK,aL int32
var af,o int32
var aM,v,ag,ah,ai,aj,ak,w,al,am,an,l,aN,aO,ao,aP int64
var x,aQ,aR,ap,aq,ar,as,at,au,av,aS,j,aw,p,aT,y int64
var aU,aV,aW,ax,aX,aY,z,aZ,a0,a1,A,a2,a3,a4,a5,a6 int64
var B,a7,a8,a9,ay,ba,bb,C,bc,bd,be,D,bf,bg,bh,bi int64
var az,q,bj,E,bk,bl,bm,aA,bn,bo,F,bp,bq,br,G,bs int64
var bt,bu,bv,bw,bx int64
n=0
aB=m.G0
c=aB-336
m.G0=c
base.MemoryFill(m,c+8,n,int32(104))
H= *_i32(a,uint32(l0)+140)
aC= *_i32(a,uint32(H)+36)
if aC==n{goto b
}
b=c+112
r=0
*_i32(a,uint32(b)+212)=r
*_i64(a,uint32(b)+204)=4294967297
*_i64(a,uint32(b)+176)=l1
*_i32(a,uint32(b)+68)=r
*_i32(a,uint32(b)+56)=r
v=86400
ag=base.I64_div_s(l1,v)
ah=l1-ag*v
ai=ah>>63
aj=ai&v+ah
I=base.I32_wrap_i64(aj)
J=60
aH=base.I32_rem_u_s(I,J)
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(aH)
aI=base.I32_div_u_s(I,int32(3600))
ak=base.I64_extend_i32_u(aI)
*_i64(a,uint32(b)+24)=ak
aJ=base.I32_div_s(base.I32_wrap_i64(ak*4294963696+aj),J)
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(aJ)
w=ag+ai
al=w+719468
if w< -719468{goto c
}
am=al
d:an=base.I64_div_s(am,int64(146097))
l=an*-146097+al
aN=base.I64_div_u_s(l,int64(36524))
aO=base.I64_div_u_s(l,int64(146096))
ao=1460
aP=base.I64_div_u_s(l,ao)
x=l+aN-(aO+aP)
aQ=base.I64_div_u_s(x,ao)
aR=base.I64_div_u_s(x,int64(36500))
ap=base.I64_div_u_s(x,int64(365))
aq=l-aQ+aR+ap*-365
ar=aq*5+2
if uint64(ar)<1530{goto e
}
as= -9
f:at=153
au=base.I64_div_u_s(ar,at)
av=as+au
*_i64(a,uint32(b)+8)=av
aS=base.I64_div_u_s(au*at+2,int64(5))
*_i64(a,uint32(b)+16)=aq-aS+1
*_i64(a,uint32(b))=base.I64_extend_i32_u(base.B2i32(av<3))+(ap+an*400)
j= *_i64(a,uint32(c)+112)
aw=1
p=j-aw
K=8
s=c+K
L= *_i32(a,uint32(s))
g=s+L<<3
N=g+56
O=g+K
d= *_i32(a,uint32(l0)+140)
P= *_i32(a,uint32(d)+32)
aT=Fn365(m,P,p)
a=m.M
y=p-aw
aU=base.I64_div_s(y,int64(4))
aV=base.I64_div_s(y,int64(-100))
aW=base.I64_div_s(y,int64(400))
ax=(p*365+aU+aV+aW)*86400-62167132800
aX=int64(*_i32(a,uint32(P)+16))
aY= *_i64(a,uint32(d)+8)
z=aT+ax+aX-aY
Q= *_i32(a,uint32(d)+36)
aZ=Fn365(m,Q,p)
a=m.M
a0=int64(*_i32(a,uint32(Q)+16))
a1= *_i64(a,uint32(d)+24)
A=aZ+ax+a0-a1
if z<A{goto g
}
*_i64(a,uint32(O))=A
*_i64(a,uint32(g+16))=z
a4=int64(*_i32(a,uint32(d)+44))
*_i64(a,uint32(g+64))=a4
a5=int64(*_i32(a,uint32(d)+40))
*_i64(a,uint32(N))=a5
h: *_i32(a,uint32(s))=L+2
R=8
t=c+R
S= *_i32(a,uint32(t))
h=t+S<<3
T=h+56
U=h+R
e= *_i32(a,uint32(l0)+140)
V= *_i32(a,uint32(e)+32)
a6=Fn365(m,V,j)
a=m.M
B=j-1
a7=base.I64_div_s(B,int64(4))
a8=base.I64_div_s(B,int64(-100))
a9=base.I64_div_s(B,int64(400))
ay=(j*365+a7+a8+a9)*86400-62167132800
ba=int64(*_i32(a,uint32(V)+16))
bb= *_i64(a,uint32(e)+8)
C=a6+ay+ba-bb
W= *_i32(a,uint32(e)+36)
bc=Fn365(m,W,j)
a=m.M
bd=int64(*_i32(a,uint32(W)+16))
be= *_i64(a,uint32(e)+24)
D=bc+ay+bd-be
if C<D{goto i
}
*_i64(a,uint32(U))=D
*_i64(a,uint32(h+16))=C
bh=int64(*_i32(a,uint32(e)+44))
*_i64(a,uint32(h+64))=bh
bi=int64(*_i32(a,uint32(e)+40))
*_i64(a,uint32(T))=bi
j: *_i32(a,uint32(t))=S+2
az=1
q=j+az
X=8
u=c+X
Y= *_i32(a,uint32(u))
i=u+Y<<3
Z=i+56
aa=i+X
f= *_i32(a,uint32(l0)+140)
ab= *_i32(a,uint32(f)+32)
bj=Fn365(m,ab,q)
a=m.M
E=q-az
bk=base.I64_div_s(E,int64(4))
bl=base.I64_div_s(E,int64(-100))
bm=base.I64_div_s(E,int64(400))
aA=(q*365+bk+bl+bm)*86400-62167132800
bn=int64(*_i32(a,uint32(ab)+16))
bo= *_i64(a,uint32(f)+8)
F=bj+aA+bn-bo
ac= *_i32(a,uint32(f)+36)
bp=Fn365(m,ac,q)
a=m.M
bq=int64(*_i32(a,uint32(ac)+16))
br= *_i64(a,uint32(f)+24)
G=bp+aA+bq-br
if F<G{goto k
}
*_i64(a,uint32(aa))=G
*_i64(a,uint32(i+16))=F
bu=int64(*_i32(a,uint32(f)+44))
*_i64(a,uint32(i+64))=bu
bv=int64(*_i32(a,uint32(f)+40))
*_i64(a,uint32(Z))=bv
l: *_i32(a,uint32(u))=Y+2
ad= *_i32(a,uint32(c)+8)
if uint32(ad)<2{o=n
goto a
}
k=c- -64
ae=ad-1
m:bw= *_i64(a,uint32(k-40))
if l1<bw{goto n
}
af=ae-1
if af!=0{k=k+8
ae=af
goto m
}
o=n
a:m.G0=c+336
return o
b:if l2!=0{goto o
}
p:aF= *_i32(a,uint32(l0)+88)
aG= *_i32(a,uint32(H)+40)
o=aF+aG*20
goto a
o:aD= *_i32(a,uint32(l0)+80)
aE= *_i32(a,uint32(l0)+56)
aM= *_i64(a,uint32(aD+aE<<3-8))
*_i64(a,uint32(l2))=aM
goto p
c:am=w+573372
goto d
e:as=3
goto f
g: *_i64(a,uint32(O))=z
*_i64(a,uint32(g+16))=A
a2=int64(*_i32(a,uint32(d)+44))
*_i64(a,uint32(N))=a2
a3=int64(*_i32(a,uint32(d)+40))
*_i64(a,uint32(g+64))=a3
goto h
i: *_i64(a,uint32(U))=C
*_i64(a,uint32(h+16))=D
bf=int64(*_i32(a,uint32(e)+44))
*_i64(a,uint32(T))=bf
bg=int64(*_i32(a,uint32(e)+40))
*_i64(a,uint32(h+64))=bg
goto j
k: *_i64(a,uint32(aa))=F
*_i64(a,uint32(i+16))=G
bs=int64(*_i32(a,uint32(f)+44))
*_i64(a,uint32(Z))=bs
bt=int64(*_i32(a,uint32(f)+40))
*_i64(a,uint32(i+64))=bt
goto l
n:if l2!=0{goto q
}
r:aK= *_i32(a,uint32(l0)+88)
aL= *_i32(a,uint32(k))
o=aK+aL*20
goto a
q:bx= *_i64(a,uint32(k-48))
*_i64(a,uint32(l2))=bx
goto r
}
func Fn623(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,K,L,u,N,v,d,n,w,o,x,b,f,p,y,z int32
var g,q,e,h,A,B,O,C,P,D,Q,R,r,s,t,E int32
var S,T,F,G,H,I,i,j,k,l,J int32
c=0
K= *(*int32)(unsafe.Add(a,_consts[0]))
L=Fn18785(m,l0+24,K)
a=m.M
u= *_i32(a,uint32(L)+4)
N= *_i32(a,uint32(u)+88)
v=int32(*_u16(a,uint32(u)+92))
d=2
if l4<=0{i=c
j=c
k=d
goto a
}
n=int32(*_u8(a,uint32(l3)))
if n==0{i=c
j=c
k=d
goto a
}
if uint32(l4-1)<uint32(n){i=c
j=c
k=d
goto a
}
*_i32(a,uint32(l1))=l3+1
*_u8(a,uint32(l2))=uint8(n)
if v<=0{l=d
goto b
}
w=v
o=N
d:x=w-1
b=int32(*_u8(a,uint32(o)))
if uint32(x)<uint32(b){l=d
goto b
}
f=o+1
if b==0{goto c
}
p=l3
y=l4
e:z=y-1
g=int32(*_u8(a,uint32(p)))
if uint32(z)<uint32(g){goto c
}
q=p+1
if g==b{goto f
}
g:H=z-g
if H==0{goto c
}
p=q+g
y=H
goto e
b:if l!=1{goto h
}
J=0
i:return J
a: *_i32(a,uint32(l1))=j
*_u8(a,uint32(l2))=uint8(i)
l=k
goto b
j:l=d
goto b
c:I=x-b
if I!=0{w=I
o=b+f
goto d
}
goto j
k:i=b
j=f
k=1
goto a
f:e=0
if b==e{goto l
}
if b!=1{goto m
}
t=e
E=e
n:S=int32(*_u8(a,uint32(q+t)))
T=int32(*_u8(a,uint32(f+t)))
F=E|(S^T)
o:G=F
p:if G==0{goto k
}
goto g
l:G=0
goto p
m:h=e
A=e
q:B=q+h
O=int32(*_u8(a,uint32(B)))
C=f+h
P=int32(*_u8(a,uint32(C)))
D=1
Q=int32(*_u8(a,uint32(B+D)))
R=int32(*_u8(a,uint32(C+D)))
r=A|(O^P)|(Q^R)
s=h+2
if b&-2!=s{h=s
A=r
goto q
}
if b&1==0{F=r
goto o
}
t=s
E=r
goto n
h:J=3
goto i
}
func Fn799(m*base.Module,l0 int32){a:=m.M
var c,i,j,k,g,l,h,u,d,v,w,n,x,y,e,o int32
var z,p,A,q,r,f,B,C,D,E,F,b,G,s,t,H int32
var I,J,K,L int32
_=D
c=l0-8
i= *_i32(a,uint32(c))
if i!=0{goto d
}
e:q=0
*_i32(a,uint32(c))=q
*_i32(a,uint32(l0-12))= -1
r=l0-20
f= *_i32(a,uint32(r))
if f==q{goto b
}
B=int32(*_u8(a,uint32(f)+8))
if B==1{goto f
}
b=f
g:G= *_i32(a,uint32(b)+16)
s=G-1
*_i32(a,uint32(b)+16)=s
t=b+16
if s==0{goto h
}
J= *_i32(a,uint32(b)+20)
if J&-1008!=0{goto b
}
Fn13207(m,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:Fn13600(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
d:j=l0-12
k= *_i32(a,uint32(j))
if 0<k{goto i
}
p=i
j:Fn11415(m,p)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto e
i:g=0
l=0
h=k
k:u= *_i32(a,uint32(c))
d= *_i32(a,uint32(u+g))
v=int32(*_u8(a,uint32(d)+4))
if v&64!=0{e=h
goto c
}
w= *_i32(a,uint32(d))
n=w-1
*_i32(a,uint32(d))=n
if n!=0{e=h
goto c
}
Fn11415(m,d)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(j))
e=y
c:o=l+1
if o<e{g=g+4
l=o
h=e
goto k
}
z= *_i32(a,uint32(c))
p=z
goto j
a:return
f:C= *_i32(a,uint32(f))
D=Fn22903(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(r))
b=F
goto g
h:Fn13596(m,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn13600(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return
}
func Fn1429(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,G,H,d,c,I,J,o,K,L,N,p,q,r int32
var e,f,s,O,t,P,u,g,v,h,Q,w,x,y,i,j int32
var z,R,A,S,B,k,C,l,T,U,V,n,D int32
E=m.G0
b=E-16
m.G0=b
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+8
*_i32(a,uint32(b))=b+12
G=Fn11538(m,F,9208792,b)
a=m.M
H=m.ExcPending
if H!=0{goto f
}
if G!= -1{goto g
}
h:m.G0=b+16
return
f:return
g:d= *_i32(a,uint32(b)+12)
c= *_i32(a,uint32(b)+8)
I= *_i32(a,uint32(c)+16)
switch I{case 0:goto b
default:case 3:goto i
}
a:n=0
c:if n!=0{goto j
}
D=2
k: *_i32(a,uint32(l1)+8)=D
goto h
b:p= *_i32(a,uint32(d)+16)
if p==3{goto l
}
w=p
m:if w!=4{goto a
}
x=d+20
y=8913237
if x==y{goto n
}
i=x
j=y
z=4
o:R=int32(*_u8(a,uint32(i)))
A=int32(*_u8(a,uint32(R)+uint32(_consts[1])))
S=int32(*_u8(a,uint32(j)))
B=int32(*_u8(a,uint32(S)+uint32(_consts[1])))
if A==B{goto p
}
l=A-B
d:if l!=0{goto a
}
T= *_i32(a,uint32(c)+16)
if T!=3{goto a
}
U=int32(*_u16(a,uint32(c)+20))
V=int32(*_u8(a,uint32(c+22)))
if U^11825|(V^48)!=0{goto a
}
n=1
goto c
i:J=int32(*_u16(a,uint32(c)+20))
o=c+22
K=int32(*_u8(a,uint32(o)))
if J^11825|(K^48)==0{goto b
}
L=int32(*_u16(a,uint32(c)+20))
N=int32(*_u8(a,uint32(o)))
if L^11826|(N^48)!=0{goto a
}
goto b
l:q=d+20
r=9258711
if q==r{goto q
}
e=q
f=r
s=3
r:O=int32(*_u8(a,uint32(e)))
t=int32(*_u8(a,uint32(O)+uint32(_consts[1])))
P=int32(*_u8(a,uint32(f)))
u=int32(*_u8(a,uint32(P)+uint32(_consts[1])))
if t==u{goto s
}
h=t-u
e:if h==0{n=1
goto c
}
Q= *_i32(a,uint32(d)+16)
w=Q
goto m
q:h=0
goto e
t:h=0
goto e
s:g=1
v=s-g
if v!=0{e=e+g
f=f+g
s=v
goto r
}
goto t
n:l=0
goto d
u:l=0
goto d
p:k=1
C=z-k
if C!=0{i=i+k
j=j+k
z=C
goto o
}
goto u
j:D=3
goto k
}
func Fn1671(m*base.Module,l0 int32)int64{a:=m.M
var b,t,u,j,f,k,v,d,l,n,e,o,w,p,g,x int32
var c,y,q,r,z,A,B,C,D,E,F,G int32
var s,h,i int64
b= *_i32(a,uint32(l0))
t= *_i32(a,uint32(b)+52)
u=int32(*_u8(a,uint32(t)+20))
if u!=1{goto b
}
j= *_i32(a,uint32(b))
f=0
if j==f{d=f
goto c
}
k= *_i32(a,uint32(j))
if k==0{d=f
goto c
}
v= *_i32(a,uint32(k))
d=v
c:if d==0{goto h
}
l= *_i32(a,uint32(d))
if l==0{goto a
}
n= *_i32(a,uint32(l)+8)
if n!=0{goto i
}
p= *_i32(a,4)
if p==0{goto a
}
g=p
d:x= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+28)=x
a:c= *_i32(a,uint32(b)+32)
if c!=0{goto j
}
k: *_i64(a,uint32(b)+8)= -1
b:C= *_i32(a,uint32(b)+52)
D= *_i32(a,uint32(C))
h=m.T0[D].(func(*base.Module,int32)int64)(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto e
}
F= *_i32(a,uint32(b)+52)
G=int32(*_u8(a,uint32(F)+20))
if G!=1{i=h
goto f
}
*_i64(a,uint32(b)+8)=h
i=h
f:return i
h:return 0
i:e= *_i32(a,uint32(n)+4)
if e==0{goto a
}
o= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(e)+8)
if o!=w{g=e
goto d
}
if o== -1{g=e
goto d
}
s= *_i64(a,uint32(b)+8)
if s<0{goto b
}
i=s
goto f
j:y= *_i32(a,uint32(c)+16)
q=y-1
*_i32(a,uint32(c)+16)=q
r=c+16
if q==0{goto l
}
A= *_i32(a,uint32(c)+20)
if A&-1008!=0{goto g
}
Fn13207(m,r)
a=m.M
B=m.ExcPending
if B!=0{goto e
}
g: *_i64(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=0
goto k
l:Fn13596(m,r)
a=m.M
z=m.ExcPending
if z==0{goto g
}
e:return 0
}
func Fn1762(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f,g,h,i,j,k,l,n int32
c=m.G0
a=c-128
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+116))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+112))=9258523
Fn9007(m,2,a+112)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+100))=9363644
*(*int32)(unsafe.Add(b,uint32(a)+96))=8743635
Fn9007(m,2,a+96)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+84))=9395937
*(*int32)(unsafe.Add(b,uint32(a)+80))=8743356
Fn9007(m,2,a+80)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+68))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+64))=8467750
Fn9007(m,2,a- -64)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+52))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+48))=8467395
Fn9007(m,2,a+48)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+36))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+32))=8467320
Fn9007(m,2,a+32)
b=m.M
j=m.ExcPending
if j!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+20))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+16))=8467611
Fn9007(m,2,a+16)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8467794
Fn9007(m,2,a)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn9008(m)
b=m.M
n=m.ExcPending
if n==0{m.G0=a+128
return
}
a:return
}
func Fn1807(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ap,i,j,aq,f,t,ar,u,v,S,as,T,U,V,w,x int32
var at,y,W,z,A,X,au,B,Y,av,k,c,aw,d,C,ax int32
var ay,D,E,Z,az,aa,ab,ac,F,G,aA,H,ad,l,e,b int32
var aB,n,aC,o,aD,aE,ae,aF,af,ag,g,aG,aH,aI,aJ,ah int32
var aK,p,aL,h,I,aM,J,K,ai,aN,aj,ak,al,L,N,aO int32
var O,am,P,Q,an,aP,R,ao,aQ int32
var q,r,s int64
_=aG
ap=m.G0
i=ap-16
m.G0=i
j= *(*int32)(unsafe.Add(a,_consts[2]))
aq=m.G0
f=aq-32
q=0
*_i64(a,uint32(f)+24)=q
*_i64(a,uint32(f)+16)=q
*_i64(a,uint32(f)+8)=q
*_i64(a,uint32(f))=q
t=int32(*_u8(a,uint32(j)))
if t==0{goto h
}
ar=int32(*_u8(a,uint32(j)+1))
if ar!=0{goto i
}
A=0
j:X=A+1
au=int32(*_u8(a,uint32(l1+A)))
if au==t{A=X
goto j
}
B=X-1
c:Y=B+l1
av=int32(*_u8(a,uint32(Y)))
if av!=0{goto k
}
l:m.G0=i+16
return
h:B=0
goto c
i:u=j+1
v=t
m:S=f+int32(uint32(v)>>3)&28
as= *_i32(a,uint32(S))
T=1
*_i32(a,uint32(S))=int32(int64(as)|int64(T<<(uint(v)%32)))
U=int32(*_u8(a,uint32(u)))
if U!=0{u=u+T
v=U
goto m
}
V=int32(*_u8(a,uint32(l1)))
if V==0{z=l1
goto d
}
w=l1
x=V
n:at= *_i32(a,uint32(f+int32(uint32(x)>>3)&28))
if int32(uint32(at)>>(uint(x)%32))&1==0{z=w
goto d
}
y=w+1
W=int32(*_u8(a,uint32(y)))
if W!=0{w=y
x=W
goto n
}
z=y
d:B=z-l1
goto c
k:k=j
c=Y
o:aw=m.G0
d=aw-32
m.G0=d
C=int32(*_u8(a,uint32(k)))
if C!=0{goto p
}
q:ay=Fn37989(m,c,base.I32_extend8_s(C))
a=m.M
l=ay
a:m.G0=d+32
e=l-c
b=Fn11462(m,(e+28)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
n=b+20
if e!=0{goto r
}
s:aC=0
*_u8(a,uint32(e+n))=uint8(aC)
if l2!=0{goto t
}
ag=262
u:g=e+c
*_i32(a,uint32(i)+8)=ag
*_i32(a,uint32(i))=b
aG=Fn13284(m,l0,b,i)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
aI=int32(*_u8(a,uint32(b)+4))
if aI&64!=0{goto e
}
aJ= *_i32(a,uint32(b))
ah=aJ-1
*_i32(a,uint32(b))=ah
if ah!=0{goto e
}
Fn11415(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
e:p= *(*int32)(unsafe.Add(a,_consts[2]))
aL=m.G0
h=aL-32
s=0
*_i64(a,uint32(h)+24)=s
*_i64(a,uint32(h)+16)=s
*_i64(a,uint32(h)+8)=s
*_i64(a,uint32(h))=s
I=int32(*_u8(a,uint32(p)))
if I==0{goto v
}
aM=int32(*_u8(a,uint32(p)+1))
if aM!=0{goto w
}
Q=0
x:an=Q+1
aP=int32(*_u8(a,uint32(g+Q)))
if aP==I{Q=an
goto x
}
R=an-1
f:ao=R+g
aQ=int32(*_u8(a,uint32(ao)))
if aQ!=0{k=p
c=ao
goto o
}
goto l
y:r=0
*_i64(a,uint32(d)+24)=r
*_i64(a,uint32(d)+16)=r
*_i64(a,uint32(d)+8)=r
*_i64(a,uint32(d))=r
D=k+1
E=C
z:Z=d+int32(uint32(E)>>3)&28
az= *_i32(a,uint32(Z))
aa=1
*_i32(a,uint32(Z))=int32(int64(az)|int64(aa<<(uint(E)%32)))
ab=int32(*_u8(a,uint32(D)))
if ab!=0{D=D+aa
E=ab
goto z
}
ac=int32(*_u8(a,uint32(c)))
if ac==0{l=c
goto a
}
F=c
G=ac
A:aA= *_i32(a,uint32(d+int32(uint32(G)>>3)&28))
if int32(uint32(aA)>>(uint(G)%32))&1!=0{l=F
goto a
}
H=F+1
ad=int32(*_u8(a,uint32(H)))
if ad!=0{F=H
G=ad
goto A
}
l=H
goto a
p:ax=int32(*_u8(a,uint32(k)+1))
if ax!=0{goto y
}
goto q
b:return
r:base.MemoryCopy(m,n,c,e)
goto s
t:if e!=0{goto B
}
C:aF=int32(*_u8(a,uint32(b)+4))
if aF&64!=0{goto D
}
af=262
E:ag=af
goto u
B:o=n
F:aD=int32(*_u8(a,uint32(o)))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[1])))
*_u8(a,uint32(o))=uint8(aE)
ae=o+1
if uint32(ae)<uint32(n+e){o=ae
goto F
}
goto C
D:af=6
goto E
v:R=0
goto f
w:J=p+1
K=I
G:ai=h+int32(uint32(K)>>3)&28
aN= *_i32(a,uint32(ai))
aj=1
*_i32(a,uint32(ai))=int32(int64(aN)|int64(aj<<(uint(K)%32)))
ak=int32(*_u8(a,uint32(J)))
if ak!=0{J=J+aj
K=ak
goto G
}
al=int32(*_u8(a,uint32(g)))
if al==0{P=g
goto g
}
L=g
N=al
H:aO= *_i32(a,uint32(h+int32(uint32(N)>>3)&28))
if int32(uint32(aO)>>(uint(N)%32))&1==0{P=L
goto g
}
O=L+1
am=int32(*_u8(a,uint32(O)))
if am!=0{L=O
N=am
goto H
}
P=O
g:R=P-g
goto f
}
func Fn1970(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,b,q,r,s,e,t,i,j,c,u,v,w,x,y int32
var z,k,l,n,d,A,B,C,D,E,F,o,p,G int32
var f int64
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l1))
b=Fn11470(m,1,28)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn11470(m,8,32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=r
e=Fn11437(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(b)+16)=34359738376
*_i32(a,uint32(b)+4)=e
*_i64(a,uint32(b)+8)=0
f= -1
*_i64(a,uint32(e))=f
*_i64(a,uint32(e)+8)=f
*_i64(a,uint32(e)+16)=f
*_i64(a,uint32(e)+24)=f
i= *_i32(a,uint32(g)+8)
if i!=0{goto e
}
f:l= *_i32(a,uint32(h)+8)
if l!=0{goto g
}
b:p=Fn11470(m,1,4)
a=m.M
G=m.ExcPending
if G==0{*_i32(a,uint32(p))=b
return p
}
a:return 0
e:j= *_i32(a,uint32(g))
c=j
h:u=int32(*_u8(a,uint32(c+8)))
if u==0{goto c
}
v=Fn1942(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn1943(m,h,c,v)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto c
}
Fn1957(m,b,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:k=c+32
if uint32(k)<uint32(j+i<<5){c=k
goto h
}
goto f
g:n= *_i32(a,uint32(h))
d=n
i:A=int32(*_u8(a,uint32(d+8)))
if A==0{goto d
}
B=Fn1942(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn1943(m,g,d,B)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto d
}
Fn1957(m,b,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:o=d+32
if uint32(o)<uint32(n+l<<5){d=o
goto i
}
goto b
goto b
}
func Fn2007(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var U,b,V,W,p,X,q,Y,Z,r,aa,ab,ac,e,ad,ae int32
var f,af,ag,s,i,n,ah,t,ai,aj,u,j,v,ak,g,h int32
var w,al,o,x,y,am,z,an,A,B,C,k,D,l,E,F int32
var G,H,I,J,c,d,K,L,N,O,P,Q,R,S,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,T int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH int64
U=m.G0
b=U-16
m.G0=b
*_i32(a,uint32(b)+8)=l2
V=Fn9432(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+12)=V
p=Fn9439(m,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
q=l2+l3
Y=Fn9440(m,p,b+8,q,b+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto c
}
r=Fn9439(m,b+12)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn9440(m,r,b+8,q,b+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto c
}
e= *(*int32)(unsafe.Add(a,_consts[3]))
ad= *_i32(a,uint32(e)+24)
ae= *_i32(a,uint32(e)+16)
f=Fn11462(m,(ad-int32(uint32(ae^-1)>>30)&1)<<4+48)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn13598(m,f,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
s=0
*_i32(a,uint32(f)+24)=s
i= *_i32(a,uint32(e)+24)
if i==s{goto b
}
n=f+32
ah=int32(*_u8(a,uint32(e)+19))
if ah&2==0{goto d
}
t= *_i32(a,uint32(e)+216)
if t==0{goto d
}
ai= *(*int32)(unsafe.Add(a,_consts[4]))
aj= *_i32(a,uint32(ai+t))
u=aj
e:j= *_i32(a,uint32(u))
v=j+i<<4
ak=int32(*_u8(a,uint32(e)))
if ak!=1{goto f
}
C=i&3
if C!=0{goto g
}
I=n
J=j
h:if uint32((i-1)&268435455)<3{goto b
}
c=I
d=J
i:aA= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aA
aB= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aB
K=24
aC= *_i64(a,uint32(d+K))
*_i64(a,uint32(c+K))=aC
L=16
aD= *_i64(a,uint32(d+L))
*_i64(a,uint32(c+L))=aD
N=40
aE= *_i64(a,uint32(d+N))
*_i64(a,uint32(c+N))=aE
O=32
aF= *_i64(a,uint32(d+O))
*_i64(a,uint32(c+O))=aF
P=48
aG= *_i64(a,uint32(d+P))
*_i64(a,uint32(c+P))=aG
Q=56
aH= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=aH
R= -64
S=d-R
if S!=v{c=c-R
d=S
goto i
}
b: *_i32(a,uint32(f)+20)=27974944
ao= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11631(m,ao,f,8418371,3,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[3]))
Fn11631(m,aq,f,8884994,5,r)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=f
as= *_i32(a,uint32(b)+12)
Fn9433(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
T=0
j:m.G0=b+16
return T
a:return 0
c:au= *_i32(a,uint32(b)+12)
Fn9433(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[5]))
Fn1920(m,aw,9146344,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
T= -1
goto j
d:u=e+32
goto e
f:g=n
h=j
k:w=4
al= *_i32(a,uint32(h+w))
o= *_i32(a,uint32(h))
x=8
y= *_i32(a,uint32(h+x))
*_i32(a,uint32(g+x))=y
*_i32(a,uint32(g+w))=al
*_i32(a,uint32(g))=o
if y&65280!=0{goto l
}
m:z=12
an= *_i32(a,uint32(h+z))
*_i32(a,uint32(g+z))=an
A=16
B=h+A
if B!=v{g=g+A
h=B
goto k
}
goto b
l:am= *_i32(a,uint32(o))
*_i32(a,uint32(o))=am+1
goto m
g:k=n
D=C
l=j
n:ay= *_i64(a,uint32(l)+8)
*_i64(a,uint32(k)+8)=ay
az= *_i64(a,uint32(l))
*_i64(a,uint32(k))=az
E=16
F=k+E
G=l+E
H=D-1
if H!=0{k=F
D=H
l=G
goto n
}
I=F
J=G
goto h
}
func Fn2013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,b,d,l,n,o,e,f,p,q,r,s,t,g,u,v int32
var c,w,h,i,x,y,z,A,B,C,D,E,F,G,j int32
k=m.G0
b=k-16
m.G0=b
d=Fn1982(m)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+8)=l2
n=Fn9432(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+12)=n
if l3!=0{goto c
}
b:g= *(*int32)(unsafe.Add(a,_consts[6]))
u= *_i32(a,uint32(g)+24)
v= *_i32(a,uint32(g)+16)
c=Fn11462(m,(u-int32(uint32(v^-1)>>30)&1)<<4+128)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=80
base.MemoryFill(m,c,int32(0),h)
i=c+h
x= *(*int32)(unsafe.Add(a,_consts[6]))
Fn13598(m,i,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=0
*_u8(a,uint32(c)+76)=uint8(z)
*_i32(a,uint32(c))=d
*_i32(a,uint32(c)+100)=27975048
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=i
A= *_i32(a,uint32(b)+12)
Fn9433(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=0
d:m.G0=b+16
return j
a:return 0
e:Fn1985(m,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(b)+12)
Fn9433(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[5]))
Fn1920(m,F,9146344,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j= -1
goto d
c:e=l2+l3
f:f=Fn9439(m,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn9440(m,f,b+8,e,b+12)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{goto e
}
Fn1987(m,d,f,1262)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+8)
if t!=e{goto f
}
goto b
goto b
}
func Fn2054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,f,k,l,d,g,h,n,o,p,i,q,r,s,b,t int32
var u,e,v,w,c int32
var x,y,z int64
j=m.G0
f=j-16
m.G0=f
k=int32(*_u8(a,uint32(l1)+8))
if k==10{goto c
}
d=l1
d:g= *_i32(a,uint32(l0-8))
if l2==3{goto e
}
f:i=int32(*_u8(a,uint32(d)+8))
if i!=4{goto g
}
y= *_i64(a,uint32(d))
b=Fn1926(m,g,y)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if b==0{goto h
}
switch l2{case 0,3:c=b
goto a
default:}
u=int32(*_u8(a,uint32(b)+8))
if u==10{c=b
goto a
}
e=Fn11437(m)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i64(a,uint32(e))=111669149697
z= *_i64(a,uint32(b))
w= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e)+24)=0
*_i32(a,uint32(e)+16)=w
*_i64(a,uint32(e)+8)=z
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=e
c=b
a:m.G0=f+16
return c
c:l= *_i32(a,uint32(l1))
d=l+8
goto d
e:h=28089048
n=int32(*_u8(a,uint32(d)+8))
if n!=4{c=h
goto a
}
x= *_i64(a,uint32(d))
o=Fn1932(m,g,x,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o==0{c=h
goto a
}
goto f
b:return 0
g:q= *(*int32)(unsafe.Add(a,_consts[7]))
r= *_i32(a,uint32(i<<2)+uint32(_consts[8]))
*_i32(a,uint32(f))=r
Fn1920(m,q,8754563,f)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c=0
goto a
h:c=0
goto a
}
func Fn2758(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,c,b,p,q,r,s,t,u,v,w,x,y,z,A,d int32
var B,e,C,D,E,F,f,g,h,G,i,H,j,k,l,I int32
var n,J int32
_,_=v,F
o=m.G0
c=o-16
m.G0=c
b=Fn14354(m,9238706,l2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b== -1{goto c
}
w= *_i32(a,uint32(l1))
x=Fn37997(m,w)
a=m.M
*_i32(a,uint32(c)+8)=1024
*_i32(a,uint32(c)+12)=x+1
y=Fn14357(m,b,l1,c+12,l0,c+8)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto d
}
j= *_i32(a,uint32(b))
if j!= -1{goto e
}
f:k= *_i32(a,uint32(b)+4)
if k!= -1{goto g
}
h:l= *_i32(a,uint32(b)+8)
if l!= -1{goto i
}
j:I= *_i32(a,uint32(b)+20)
Fn38023(m,I)
a=m.M
n= *_i32(a,uint32(b)+24)
J= *_i32(a,uint32(b)+20)
if n!=J{goto k
}
l:Fn38023(m,b)
a=m.M
b:m.G0=c+16
return
a:return
c:Fn2708(m,8649513,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[9]))
if r==28{goto m
}
n:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(l1))
v=Fn37985(m,t,u)
a=m.M
goto b
m: *_i32(a,uint32(c)+4)=l2
*_i32(a,uint32(c))=9238706
Fn2708(m,9585951,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto n
d:A= *(*int32)(unsafe.Add(a,_consts[9]))
d=A-1
if uint32(d)<=27{goto o
}
e=8761397
p:Fn2708(m,e,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l1))
F=Fn37985(m,D,E)
a=m.M
f= *_i32(a,uint32(b))
if f!= -1{goto q
}
r:g= *_i32(a,uint32(b)+4)
if g!= -1{goto s
}
t:h= *_i32(a,uint32(b)+8)
if h!= -1{goto u
}
v:G= *_i32(a,uint32(b)+20)
Fn38023(m,G)
a=m.M
i= *_i32(a,uint32(b)+24)
H= *_i32(a,uint32(b)+20)
if i!=H{goto w
}
x:Fn38023(m,b)
a=m.M
goto b
o:B= *_i32(a,uint32(d<<2)+uint32(_consts[10]))
e=B
goto p
q:Fn37849(m,f)
a=m.M
goto r
s:Fn37849(m,g)
a=m.M
goto t
u:Fn37849(m,h)
a=m.M
goto v
w:Fn38023(m,i)
a=m.M
goto x
e:Fn37849(m,j)
a=m.M
goto f
g:Fn37849(m,k)
a=m.M
goto h
i:Fn37849(m,l)
a=m.M
goto j
k:Fn38023(m,n)
a=m.M
goto l
}
func Fn2801(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,g,ag,u,ah,h,ai,aj,v,ak,w,x,al,y,z,am int32
var an,ao,A,b,ap,p,q,B,aq,e,ar,as,f,at,r,au int32
var C,k,s,av,D,aw,ax,E,l,F,ay,i,j,G,az,t int32
var H,I,aA,J,aB,K,L,N,n,O,o,P,Q,R,S,T int32
var U,c,d,V,W,X,Y,Z,aa,ab,ac,aC,aD,ad,aE,aF int32
var aG int32
var ae,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int64
af=m.G0
g=af-16
m.G0=g
ag= *_i32(a,uint32(l0)+28)
if ag!=1{goto f
}
h=l0+48
ai=Fn2785(m,h,g+12,1,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai!=0{goto g
}
v=1
ak= *(*int32)(unsafe.Add(a,_consts[11]))
if ak!=0{p=h
q=v
goto d
}
w=int32(*_u8(a,uint32(h)+8))
if w==10{goto h
}
y=h
z=w
i:switch z&255-2{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
case 7:goto q
case 8,9,13,15:goto r
case 10:goto s
case 11:goto t
case 12:goto u
case 14:goto v
case 16:goto w
case 17:goto x
default:A=8793884
}
y:b=A
a: *_i32(a,uint32(g))=b
Fn11510(m,1,8752155,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
p=h
q=v
d:B=0
Fn11503(m,1,q,B,B,p)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
z:m.G0=g+16
return
g:e= *(*int32)(unsafe.Add(a,_consts[12]))
ar= *_i32(a,uint32(e)+24)
as= *_i32(a,uint32(e)+16)
f=Fn11462(m,(ar-int32(uint32(as^-1)>>30)&1)<<4- -64)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
ae=0
*_i64(a,uint32(f)+8)=ae
*_i64(a,uint32(f))=ae
r=f+16
Fn13598(m,r,e)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
C=0
*_i32(a,uint32(r)+24)=C
k= *_i32(a,uint32(e)+24)
if k==C{goto c
}
s=f+48
av=int32(*_u8(a,uint32(e)+19))
if av&2==0{goto e
}
D= *_i32(a,uint32(e)+216)
if D==0{goto e
}
aw= *(*int32)(unsafe.Add(a,_consts[4]))
ax= *_i32(a,uint32(aw+D))
E=ax
A:l= *_i32(a,uint32(E))
F=l+k<<4
ay=int32(*_u8(a,uint32(e)))
if ay!=1{goto B
}
N=k&3
if N!=0{goto C
}
T=s
U=l
D:if uint32((k-1)&268435455)<3{goto c
}
c=T
d=U
E:aJ= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aJ
aK= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aK
V=24
aL= *_i64(a,uint32(d+V))
*_i64(a,uint32(c+V))=aL
W=16
aM= *_i64(a,uint32(d+W))
*_i64(a,uint32(c+W))=aM
X=40
aN= *_i64(a,uint32(d+X))
*_i64(a,uint32(c+X))=aN
Y=32
aO= *_i64(a,uint32(d+Y))
*_i64(a,uint32(c+Y))=aO
Z=48
aP= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=aP
aa=56
aQ= *_i64(a,uint32(d+aa))
*_i64(a,uint32(c+aa))=aQ
ab= -64
ac=d-ab
if ac!=F{c=c-ab
d=ac
goto E
}
c:Fn14160(m,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=r
aD= *_i32(a,uint32(g)+12)
ad=Fn31601(m,aD,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if ad!=0{goto F
}
*_i32(a,uint32(f)+8)=0
goto z
f:u=1
Fn11502(m,u,u)
a=m.M
ah=m.ExcPending
if ah==0{p=0
q=0
goto d
}
b:return
w:A=8787396
goto y
k:b=8879606
goto a
j:b=8905609
goto a
r:base.Wasm_trap_unreachable()
for{}
x:b=8524527
goto a
v:b=9023364
goto a
u:b=9017202
goto a
o:b=8423666
goto a
t:b=8952703
goto a
s:b=8952984
goto a
q:b=8987399
goto a
n:b=8850815
goto a
m:b=8524692
goto a
l:b=8482294
goto a
p:am= *_i32(a,uint32(y))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
b=ao+20
goto a
h:x= *_i32(a,uint32(h))
al=int32(*_u8(a,uint32(x)+16))
y=x+8
z=al
goto i
e:E=e+32
goto A
B:i=s
j=l
G:G=4
az= *_i32(a,uint32(j+G))
t= *_i32(a,uint32(j))
H=8
I= *_i32(a,uint32(j+H))
*_i32(a,uint32(i+H))=I
*_i32(a,uint32(i+G))=az
*_i32(a,uint32(i))=t
if I&65280!=0{goto H
}
I:J=12
aB= *_i32(a,uint32(j+J))
*_i32(a,uint32(i+J))=aB
K=16
L=j+K
if L!=F{i=i+K
j=L
goto G
}
goto c
H:aA= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aA+1
goto I
C:n=s
O=N
o=l
J:aH= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=aH
aI= *_i64(a,uint32(o))
*_i64(a,uint32(n))=aI
P=16
Q=n+P
R=o+P
S=O-1
if S!=0{n=Q
O=S
o=R
goto J
}
T=Q
U=R
goto D
K:Fn14149(m,9722699)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
F:if ad== -2{goto K
}
Fn14151(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2813(m*base.Module,l0 int32,l1 int32){a:=m.M
var an,e,ao,x,ap,g,aq,ar,y,as,z,A,at,B,C,au int32
var av,aw,D,b,ax,q,r,E,ay,k,az,aA,F,aB,f,aC int32
var aD,h,aE,s,aF,G,l,t,aG,H,aH,aI,I,n,J,aJ int32
var i,j,K,aK,u,L,N,aL,O,aM,P,Q,R,o,S,p int32
var T,U,V,W,X,Y,c,d,Z,aa,ab,ac,ad,ae,af,ag int32
var aN,ah,v,ai,aO int32
var aj,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,ak,aZ,al,a0,w int64
var am int64
an=m.G0
e=an-32
m.G0=e
ao= *_i32(a,uint32(l0)+28)
if ao!=1{goto h
}
g=l0+48
aq=Fn2785(m,g,e+28,1,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq!=0{goto i
}
y=1
as= *(*int32)(unsafe.Add(a,_consts[11]))
if as!=0{q=g
r=y
goto d
}
z=int32(*_u8(a,uint32(g)+8))
if z==10{goto j
}
B=g
C=z
k:switch C&255-2{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto r
case 7:goto s
case 8,9,13,15:goto t
case 10:goto u
case 11:goto v
case 12:goto w
case 14:goto x
case 16:goto y
case 17:goto z
default:D=8793884
}
A:b=D
a: *_i32(a,uint32(e)+16)=b
Fn11510(m,1,8752155,e+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
q=g
r=y
d:E=0
Fn11503(m,1,r,E,E,q)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
e:m.G0=e+32
return
i:k= *_i32(a,uint32(e)+28)
az= *_i32(a,uint32(k)+8)
if az!=1{goto B
}
F=0
C:if F==0{goto D
}
f= *(*int32)(unsafe.Add(a,_consts[12]))
aC= *_i32(a,uint32(f)+24)
aD= *_i32(a,uint32(f)+16)
h=Fn11462(m,(aC-int32(uint32(aD^-1)>>30)&1)<<4- -64)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
aj=0
*_i64(a,uint32(h)+8)=aj
*_i64(a,uint32(h))=aj
s=h+16
Fn13598(m,s,f)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
G=0
*_i32(a,uint32(s)+24)=G
l= *_i32(a,uint32(f)+24)
if l==G{goto c
}
t=h+48
aG=int32(*_u8(a,uint32(f)+19))
if aG&2==0{goto f
}
H= *_i32(a,uint32(f)+216)
if H==0{goto f
}
aH= *(*int32)(unsafe.Add(a,_consts[4]))
aI= *_i32(a,uint32(aH+H))
I=aI
E:n= *_i32(a,uint32(I))
J=n+l<<4
aJ=int32(*_u8(a,uint32(f)))
if aJ!=1{goto F
}
R=l&3
if R!=0{goto G
}
X=t
Y=n
H:if uint32((l-1)&268435455)<3{goto c
}
c=X
d=Y
I:aR= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aR
aS= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aS
Z=24
aT= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=aT
aa=16
aU= *_i64(a,uint32(d+aa))
*_i64(a,uint32(c+aa))=aU
ab=40
aV= *_i64(a,uint32(d+ab))
*_i64(a,uint32(c+ab))=aV
ac=32
aW= *_i64(a,uint32(d+ac))
*_i64(a,uint32(c+ac))=aW
ad=48
aX= *_i64(a,uint32(d+ad))
*_i64(a,uint32(c+ad))=aX
ae=56
aY= *_i64(a,uint32(d+ae))
*_i64(a,uint32(c+ae))=aY
af= -64
ag=d-af
if ag!=J{c=c-af
d=ag
goto I
}
c:Fn14160(m,h)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=s
ah= *_i32(a,uint32(k))
if ah<=0{goto J
}
v= *_i32(a,uint32(k)+12)
ak=int64(*_u32(a,uint32(v)))
ai=ah-1
if ai==0{w=ak
goto g
}
aZ=int64(*_u32(a,uint32(v)+4))
al=aZ<<28|ak
if ai==1{w=al
goto g
}
a0=int64(*_u32(a,uint32(v)+8))
w=a0<<56|al
g:am=w
K:Fn14208(m,h,am)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
goto e
h:x=1
Fn11502(m,x,x)
a=m.M
ap=m.ExcPending
if ap==0{q=0
r=0
goto d
}
b:return
y:D=8787396
goto A
m:b=8879606
goto a
l:b=8905609
goto a
t:base.Wasm_trap_unreachable()
for{}
z:b=8524527
goto a
x:b=9023364
goto a
w:b=9017202
goto a
q:b=8423666
goto a
v:b=8952703
goto a
u:b=8952984
goto a
s:b=8987399
goto a
p:b=8850815
goto a
o:b=8524692
goto a
n:b=8482294
goto a
r:au= *_i32(a,uint32(B))
av= *_i32(a,uint32(au)+16)
aw= *_i32(a,uint32(av)+4)
b=aw+20
goto a
j:A= *_i32(a,uint32(g))
at=int32(*_u8(a,uint32(A)+16))
B=A+8
C=at
goto k
B:aA=Fn31602(m,k)
a=m.M
F=base.B2i32(aA<65)
goto C
D: *_i64(a,uint32(e))= -1
Fn11511(m,1,8442270,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto e
f:I=f+32
goto E
F:i=t
j=n
L:K=4
aK= *_i32(a,uint32(j+K))
u= *_i32(a,uint32(j))
L=8
N= *_i32(a,uint32(j+L))
*_i32(a,uint32(i+L))=N
*_i32(a,uint32(i+K))=aK
*_i32(a,uint32(i))=u
if N&65280!=0{goto M
}
N:O=12
aM= *_i32(a,uint32(j+O))
*_i32(a,uint32(i+O))=aM
P=16
Q=j+P
if Q!=J{i=i+P
j=Q
goto L
}
goto c
M:aL= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aL+1
goto N
G:o=t
S=R
p=n
O:aP= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=aP
aQ= *_i64(a,uint32(p))
*_i64(a,uint32(o))=aQ
T=16
U=o+T
V=p+T
W=S-1
if W!=0{o=U
S=W
p=V
goto O
}
X=U
Y=V
goto H
J:am=0
goto K
}
func Fn2838(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,X,d,Y,z,Z,l,f,aa,ab,ac,A,B,ad,C,D int32
var ae,af,ag,E,b,ah,n,ai,F,aj,ak,i,j,k,G,al int32
var am,g,an,o,H,p,ao,I,q,r,J,ap,K,L,aq,s int32
var N,t,ar,O,u,v,P,Q,R int32
var S,as,c,T,U,w,V,h,W,x,e int64
y=0
X=m.G0
d=X-48
m.G0=d
Y= *_i32(a,uint32(l0)+28)
if Y!=2{goto i
}
l=1
f=l0+48
aa=Fn2785(m,f,d+44,l,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if aa==0{goto j
}
n=l0- -64
ai=int32(*_u8(a,uint32(l0)+72))
if ai==4{goto k
}
F=2
aj=Fn11526(m,n,d+32,F)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
if aj!=0{goto l
}
i=n
j=F
k=9
d:G=0
Fn11503(m,k,j,G,G,i)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
f:m.G0=d+48
return
g:if 137438953408<=uint64(c){goto m
}
g= *_i32(a,uint32(d)+44)
an= *_i32(a,uint32(g)+8)
if an!=1{goto n
}
aq=Fn31600(m,g)
a=m.M
V=base.I64_extend_i32_s(aq)
if uint64(c)<=uint64(V){goto o
}
h=c
p:s= *_i32(a,uint32(g))
if uint64(base.I64_extend_i32_s(s)*28)<=uint64(h){goto q
}
N= *_i32(a,uint32(g)+12)
W=base.I64_div_u_s(h,int64(28))
t=base.I32_wrap_i64(W)
ar= *_i32(a,uint32(N+t<<2))
O=int32(uint32(ar)>>(uint(base.I32_wrap_i64(h-W*28))%32))
if O==0{goto r
}
e=h+base.I64_extend_i32_u(base.I32_ctz(O))
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
goto f
l:as= *_i64(a,uint32(d)+32)
c=as
goto g
i:z=2
Fn11502(m,z,z)
a=m.M
Z=m.ExcPending
if Z==0{i=y
j=y
k=1
goto d
}
c:return
j:ac= *(*int32)(unsafe.Add(a,_consts[11]))
if ac!=0{i=f
j=l
k=1
goto d
}
A=int32(*_u8(a,uint32(f)+8))
if A==10{goto s
}
C=f
D=A
t:switch D&255-2{case 0:goto u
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
default:E=8793884
}
J:b=E
a: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
i=f
j=l
k=1
goto d
H:E=8787396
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
A:ae= *_i32(a,uint32(C))
af= *_i32(a,uint32(ae)+16)
ag= *_i32(a,uint32(af)+4)
b=ag+20
goto a
s:B= *_i32(a,uint32(f))
ad=int32(*_u8(a,uint32(B)+16))
C=B+8
D=ad
goto t
k:S= *_i64(a,uint32(n))
*_i64(a,uint32(d)+32)=S
c=S
goto g
m: *_i64(a,uint32(d))=277025390591
Fn11511(m,2,9106312,d)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
goto f
n:o= *_i32(a,uint32(g))
T=base.I64_extend_i32_s(o)*28
if uint64(T)<=uint64(c){goto K
}
H= *_i32(a,uint32(g)+12)
U=base.I64_div_u_s(c,int64(28))
p=base.I32_wrap_i64(U)
ao= *_i32(a,uint32(H+p<<2))
I=int32(uint32((ao^-1)&268435455)>>(uint(base.I32_wrap_i64(c-U*28))%32))
if I==0{goto L
}
e=c+base.I64_extend_i32_u(base.I32_ctz(I))
goto b
K:e=c
goto b
h:e=T
goto b
M:r=p<<2+H+4
w=base.I64_extend_i32_s(q)*28
J=q
N:ap= *_i32(a,uint32(r))
K=(ap^ -1)&268435455
if K==0{goto O
}
e=base.I64_extend_i32_u(base.I32_ctz(K))+w
goto b
L:q=p+1
if o<=q{goto h
}
goto M
O:L=J+1
if L<o{r=r+4
w=w+28
J=L
goto N
}
goto h
P:e= -1
goto b
o:if!(uint64(c)<uint64(V)){h=c+1
goto p
}
e=c
goto b
q:e= -1
goto b
e:goto P
Q:v=t<<2+N+4
x=base.I64_extend_i32_s(u)*28
P=u
R:Q= *_i32(a,uint32(v))
if Q==0{goto S
}
e=base.I64_extend_i32_u(base.I32_ctz(Q))+x
goto b
r:u=t+1
if s<=u{goto e
}
goto Q
S:R=P+1
if R<s{v=v+4
x=x+28
P=R
goto R
}
goto e
goto e
}
func Fn2839(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,X,d,Y,y,Z,k,f,aa,ab,ac,z,A,ad,B,C int32
var ae,af,ag,D,b,ah,l,ai,E,aj,ak,h,i,j,F,al int32
var am,g,an,n,G,o,ao,H,p,q,I,J,K,ap,r,L int32
var s,aq,N,t,u,O,ar,P,Q int32
var R,as,c,S,v,T,U,V,w,W,e int64
x=0
X=m.G0
d=X-48
m.G0=d
Y= *_i32(a,uint32(l0)+28)
if Y!=2{goto j
}
k=1
f=l0+48
aa=Fn2785(m,f,d+44,k,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if aa==0{goto k
}
l=l0- -64
ai=int32(*_u8(a,uint32(l0)+72))
if ai==4{goto l
}
E=2
aj=Fn11526(m,l,d+32,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
if aj!=0{goto m
}
h=l
i=E
j=9
d:F=0
Fn11503(m,j,i,F,F,h)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
f:m.G0=d+48
return
g:if 137438953408<=uint64(c){goto n
}
g= *_i32(a,uint32(d)+44)
an= *_i32(a,uint32(g)+8)
if an!=1{goto o
}
ap=Fn31600(m,g)
a=m.M
T=base.I64_extend_i32_s(ap)
if uint64(c)<=uint64(T){goto p
}
r= *_i32(a,uint32(g))
U=base.I64_extend_i32_s(r)*28
if uint64(U)<=uint64(c){goto q
}
L= *_i32(a,uint32(g)+12)
V=base.I64_div_u_s(c,int64(28))
s=base.I32_wrap_i64(V)
aq= *_i32(a,uint32(L+s<<2))
N=int32(uint32((aq^-1)&268435455)>>(uint(base.I32_wrap_i64(c-V*28))%32))
if N==0{goto r
}
e=c+base.I64_extend_i32_u(base.I32_ctz(N))
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
goto f
m:as= *_i64(a,uint32(d)+32)
c=as
goto g
j:y=2
Fn11502(m,y,y)
a=m.M
Z=m.ExcPending
if Z==0{h=x
i=x
j=1
goto d
}
c:return
k:ac= *(*int32)(unsafe.Add(a,_consts[11]))
if ac!=0{h=f
i=k
j=1
goto d
}
z=int32(*_u8(a,uint32(f)+8))
if z==10{goto s
}
B=f
C=z
t:switch C&255-2{case 0:goto u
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
default:D=8793884
}
J:b=D
a: *_i32(a,uint32(d)+16)=b
Fn11510(m,1,8752155,d+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
h=f
i=k
j=1
goto d
H:D=8787396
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
A:ae= *_i32(a,uint32(B))
af= *_i32(a,uint32(ae)+16)
ag= *_i32(a,uint32(af)+4)
b=ag+20
goto a
s:A= *_i32(a,uint32(f))
ad=int32(*_u8(a,uint32(A)+16))
B=A+8
C=ad
goto t
l:R= *_i64(a,uint32(l))
*_i64(a,uint32(d)+32)=R
c=R
goto g
n: *_i64(a,uint32(d))=277025390591
Fn11511(m,2,9106312,d)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
goto f
o:n= *_i32(a,uint32(g))
if uint64(base.I64_extend_i32_s(n)*28)<=uint64(c){goto K
}
G= *_i32(a,uint32(g)+12)
S=base.I64_div_u_s(c,int64(28))
o=base.I32_wrap_i64(S)
ao= *_i32(a,uint32(G+o<<2))
H=int32(uint32(ao)>>(uint(base.I32_wrap_i64(c-S*28))%32))
if H==0{goto L
}
e=c+base.I64_extend_i32_u(base.I32_ctz(H))
goto b
K:e= -1
goto b
h:e= -1
goto b
M:q=o<<2+G+4
v=base.I64_extend_i32_s(p)*28
I=p
N:J= *_i32(a,uint32(q))
if J==0{goto O
}
e=base.I64_extend_i32_u(base.I32_ctz(J))+v
goto b
L:p=o+1
if n<=p{goto h
}
goto M
O:K=I+1
if K<n{q=q+4
v=v+28
I=K
goto N
}
goto h
i:e=W
goto b
p:W=T
goto i
q:e=c
goto b
e:W=U
goto i
P:u=s<<2+L+4
w=base.I64_extend_i32_s(t)*28
O=t
Q:ar= *_i32(a,uint32(u))
P=(ar^ -1)&268435455
if P==0{goto R
}
e=base.I64_extend_i32_u(base.I32_ctz(P))+w
goto b
r:t=s+1
if r<=t{goto e
}
goto P
R:Q=O+1
if Q<r{u=u+4
w=w+28
O=Q
goto Q
}
goto e
goto e
}
func Fn2841(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,w,x,e,d,f,g,y,h,z,i,A int32
var j,k,l,c,B,n,C,o,p,D,E,F,G,H,q,r int32
var I,J,K,L,N,O,P,Q int32
_,_=G,P
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=0{goto c
}
v=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=v
x= *_i32(a,uint32(l0)+16)
e=16
d=x-e
f=Fn31602(m,d)
a=m.M
if f==0{goto d
}
g=base.I32_ctz(e)
y=base.I32_div_u_s(g+f-1,g)
h=y
e:z= *_i32(a,uint32(d))
if z==0{goto f
}
i=1
A= *_i32(a,uint32(d)+8)
if A==i{goto g
}
j=i
h:k=j
i:l=h+int32(uint32(k)>>31)
c=Fn11462(m,(l+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
n=c+20
Fn14169(m,n,16,d)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o= *_i32(a,uint32(c)+16)
p=n+o
D=int32(*_u8(a,uint32(p-1)))
if D==0{goto j
}
E=0
*_u8(a,uint32(p))=uint8(E)
k: *_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=c
F= *_i32(a,uint32(l1))
G=Fn13301(m,F,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q)+24)
if r==0{goto b
}
I= *_i32(a,uint32(r)+24)
if I==0{goto b
}
J=Fn13540(m,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn13345(m,J,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=L
O= *_i32(a,uint32(l1))
P=Fn13301(m,O,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{goto b
}
a:return
d:h=1
goto e
f:k=0
goto i
g:j= -1
goto h
j: *_i32(a,uint32(c)+16)=o-1
goto k
}
func Fn3067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,n,c,o,p,q,r,e,d,b,s,t,u,f int32
var v,g,w,x,h,y,i,z,A,B int32
var C,D,E int64
_=w
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
n=1
*(*uint8)(unsafe.Add(a,_consts[13]))=uint8(n)
c= -384
f:o= *_i32(a,uint32(c)+uint32(_consts[14]))
if o==0{goto g
}
p= *_i32(a,uint32(c)+uint32(_consts[15]))
if p==0{goto h
}
q= *_i32(a,uint32(c)+uint32(_consts[16]))
if q==0{goto i
}
r= *_i32(a,uint32(c)+uint32(_consts[17]))
if r==0{goto j
}
e=c+48
if e!=0{c=e
goto f
}
k:b=Fn11439(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+16)=26
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
t=0
*_u8(a,uint32(b)+46)=uint8(t)
C= *(*int64)(unsafe.Add(a,_consts[18]))
*_i64(a,uint32(b)+20)=C
D= *(*int64)(unsafe.Add(a,_consts[19]))
*_i64(a,uint32(b)+28)=D
E= *(*int64)(unsafe.Add(a,_consts[20]))
*_i64(a,uint32(b)+36)=E
u=int32(*(*uint16)(unsafe.Add(a,_consts[21])))
*_u16(a,uint32(b)+44)=uint16(u)
f=Fn11943(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if f==0{goto d
}
g= *_i32(a,uint32(f))
if g==0{goto d
}
w=m.T0[g].(func(*base.Module,int32,int32,int32,int32)int32)(m,8405343,2107,2108,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d:h= *_i32(a,uint32(b)+4)
if h&64!=0{goto c
}
y= *_i32(a,uint32(b))
i=y-1
*_i32(a,uint32(b))=i
if i!=0{goto c
}
if h&128!=0{goto l
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:Fn13406(m,21324912,l1,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=m.G0
m.G0=B+32
return 0
e:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(d)+12)=0
*_i32(a,uint32(d)+8)=2106
*_i32(a,uint32(d)+4)=2105
*_i32(a,uint32(d))=8405343
goto k
g:d=c+27822960
goto b
h:d=c+27822972
goto b
i:d=c+27822984
goto b
j:d=c+27822996
goto b
a:return 0
l:Fn38023(m,b)
a=m.M
goto c
}
func Fn3139(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,p,c,q,g,r,h,s,f,t,i,u,j,v,w int32
var x,k,y,l,z,n,A,o,B,d int32
e= -1
b=Fn3127(m,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if b==0{d=e
goto b
}
c=Fn3127(m,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c==0{goto d
}
f=0
t= *(*int32)(unsafe.Add(a,_consts[22]))
i=20
u= *_i32(a,uint32(b)+16)
j=1
v= *_i32(a,uint32(c)+16)
w=Fn33179(m,t,b+i,int32(uint32(u)>>(uint(j)%32)),c+i,int32(uint32(v)>>(uint(j)%32)))
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_s(w)
k= *_i32(a,uint32(b)+4)
if k&64!=0{goto c
}
y= *_i32(a,uint32(b))
l=y-1
*_i32(a,uint32(b))=l
if l!=0{goto c
}
if k&128!=0{goto e
}
Fn11415(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:n= *_i32(a,uint32(c)+4)
if n&64!=0{d=f
goto b
}
A= *_i32(a,uint32(c))
o=A-1
*_i32(a,uint32(c))=o
if o!=0{d=f
goto b
}
if n&128!=0{goto f
}
Fn11415(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=f
b:return d
a:return 0
d:g= *_i32(a,uint32(b)+4)
if g&64!=0{d=e
goto b
}
r= *_i32(a,uint32(b))
h=r-1
*_i32(a,uint32(b))=h
if h!=0{d=e
goto b
}
if g&128!=0{goto g
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return-1
g:Fn38023(m,b)
a=m.M
return-1
e:Fn38023(m,b)
a=m.M
goto c
f:Fn38023(m,c)
a=m.M
return 0
}
func Fn3190(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,c,j,q,r,s,t,k,g,i,l,u,h,v,w,x int32
var y,b,z,A,B,C,D,E,F,G,n,d,H,e,f,I int32
var o,J int32
p=m.G0
c=p-160
m.G0=c
j= *_i32(a,uint32(l0)+16)
q=127
*_u8(a,uint32(c)+31)=uint8(q)
*_i32(a,uint32(c)+24)=0
r= *_i32(a,uint32(l0)+28)
if r!=0{goto e
}
Fn3105(m,j-8)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
k=j-56
g= *_i32(a,uint32(k))
if g==0{goto f
}
i=c+31
l=c+24
u= *_i32(a,uint32(l))
if u<=0{goto g
}
c:b= *_i32(a,uint32(c)+24)
if 0<b{goto h
}
e=int32(*_i8(a,uint32(c)+31))
f=Fn11462(m,(e+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
o=f+20
if e!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
J=0
*_u8(a,uint32(e+o))=uint8(J)
d:m.G0=c+160
return
e:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{goto d
}
b:return
f: *_i32(a,uint32(l1)+8)=1
goto d
g:h=int32(*_i8(a,uint32(g)+61))
if h<=0{goto k
}
w=int32(*_i8(a,uint32(i)))
if w<h{goto l
}
if h!=0{goto m
}
n:y=int32(*_u8(a,uint32(g)+61))
*_u8(a,uint32(i))=uint8(y)
goto c
k:v=0
*_u8(a,uint32(i))=uint8(v)
goto c
l: *_i32(a,uint32(l))=8
goto c
m:x= *_i32(a,uint32(g)+20)
base.MemoryCopy(m,c+32,x,h)
goto n
h:if uint32(b)<=31{goto o
}
if uint32(b+128)<=8{goto p
}
if uint32(b-65536)<=34{goto q
}
if uint32(b-65792)<=32{goto r
}
if uint32(b-66048)<=13{goto s
}
if uint32(b-66304)<=21{goto t
}
if uint32(b-66560)<=8{goto u
}
if b&-2==66816{goto v
}
n=9160398
w:d=n
a: *_i32(a,uint32(c)+8)=d
*_i64(a,uint32(c))=base.I64_extend_i32_u(b)
Fn3176(m,k,b,8628445,c)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto d
o:z= *_i32(a,uint32(b<<2)+uint32(_consts[23]))
d=z
goto a
p:A= *_i32(a,uint32(b<<2)+uint32(_consts[24]))
d=A
goto a
q:B= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
d=B
goto a
r:C= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
d=C
goto a
s:D= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
d=D
goto a
t:E= *_i32(a,uint32(b<<2)+uint32(_consts[28]))
d=E
goto a
u:F= *_i32(a,uint32(b<<2)+uint32(_consts[29]))
d=F
goto a
v:G= *_i32(a,uint32(b<<2)+uint32(_consts[30]))
n=G
goto w
i:base.MemoryCopy(m,o,c+32,e)
goto j
}
func Fn3339(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,n,b,o,d,p,q,r,s,e,f,t,u,v,g int32
var w,c,h,x,y,z,A,B,C,i,D,E int32
var j int64
k=m.G0
l=m.G4
if k-l<65536{goto c
}
n=m.G0
b=n-32
m.G0=b
o=1
*_u8(a,uint32(b)+23)=uint8(o)
d=0
*_i32(a,uint32(b)+16)=d
Fn3096(m,d)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+4)=s
e=16
*_i32(a,uint32(b))=b+e
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+23
if r==8{goto d
}
f=0
e:t=Fn11539(m,q,f,9600722,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(v))
Fn3096(m,g-16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c= *_i32(a,uint32(g-8))
if c==0{goto f
}
y=int32(*_u8(a,uint32(b)+23))
if y==1{goto g
}
j= *_i64(a,uint32(b)+24)
if 24<=uint64(j){goto h
}
Fn31694(m,c,base.I32_wrap_i64(j))
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=3
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:f=l0+e
goto e
f:h=0
Fn13876(m,h,8684739,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:base.MemoryFill(m,c+4,int32(0),int32(120))
z=2
*_u8(a,uint32(c)+124)=uint8(z)
A=int32(*_u8(a,uint32(c)+140))
B=A&240
*_u8(a,uint32(c)+140)=uint8(B)
goto i
h:C=int32(*_u8(a,uint32(l0)+24))
if C==8{goto j
}
i=2
k:Fn11511(m,i,9015892,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
j:i=1
goto k
}
func Fn3353(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,f,p,q,r,s,g,t,u,v,h,w,e int32
var i,x,y,z,j,A,c,d,B,k,C int32
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
b=o-16
m.G0=b
f=0
*_i32(a,uint32(b)+12)=f
Fn3096(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(l0)+28)
r=int32(*_u8(a,uint32(l0)+24))
s= *(*int32)(unsafe.Add(a,_consts[31]))
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(b))=b+12
if r==8{goto d
}
g=0
e:t=Fn11539(m,q,g,9242667,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto b
}
v= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(v))
Fn3096(m,h-16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e= *_i32(a,uint32(h-8))
if e==0{goto f
}
y= *_i32(a,uint32(e))
z= *_i32(a,uint32(y)+92)
j=m.T0[z].(func(*base.Module,int32)int32)(m,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=Fn37997(m,j)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
k=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
C=0
*_u8(a,uint32(c+k))=uint8(C)
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d:g=l0+16
goto e
f:i=0
Fn13876(m,i,8684739,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
g:base.MemoryCopy(m,k,j,c)
goto h
}
func Fn3399(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,k,b,l,n,o,p,g,q,r,s,e,t,u,h,v int32
var i,c,d,w,j,x int32
f=0
k=m.G0
b=k-16
m.G0=b
*_i32(a,uint32(b)+12)=f
Fn3096(m,f)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
n= *_i32(a,uint32(l0)+28)
o=int32(*_u8(a,uint32(l0)+24))
p= *(*int32)(unsafe.Add(a,_consts[32]))
*_i32(a,uint32(b)+4)=p
*_i32(a,uint32(b))=b+12
if o==8{goto c
}
g=0
d:q=Fn11539(m,n,g,9242667,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(s))
Fn3096(m,e-32)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(e-24))
if u==0{goto e
}
i= *_i32(a,uint32(e-20))
if i!=0{goto f
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
a:return
c:g=l0+16
goto d
e:h=0
Fn13876(m,h,8656438,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
f:c= *_i32(a,uint32(e-16))
d=Fn11462(m,(c+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
x=0
*_u8(a,uint32(c+j))=uint8(x)
goto b
g:base.MemoryCopy(m,j,i,c)
goto h
}
func Fn3686(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,q,r,f,g,s,t,h,u,e int32
var v,c,d,w,i,x,y int32
j=m.G0
b=j-32
m.G0=b
k= *_i32(a,uint32(l0)+28)
l= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(b)+4)=l
n= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+12)=n
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
o=Fn11538(m,k,9241041,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto b
}
q= *_i32(a,uint32(b)+28)
r= *_i32(a,uint32(q))
f= *_i32(a,uint32(r-24))
if f==0{goto c
}
t= *_i32(a,uint32(b)+24)
h= *_i32(a,uint32(t))
u= *_i32(a,uint32(h-24))
e=Fn35959(m,f,u,h-20)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e==0{goto d
}
c=Fn37997(m,e)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=d+20
if c!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
x=0
*_u8(a,uint32(c+i))=uint8(x)
Fn35945(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+32
return
a:return
c:g=0
Fn13876(m,g,9048938,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
d: *_i32(a,uint32(l1)+8)=2
goto b
e:base.MemoryCopy(m,i,e,c)
goto f
}
func Fn3848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,S,d,T,b,U,V,W,X,v,p,g,w,e,x,y int32
var Y,Z,z,q,A,aa,i,B,j,C,ab,D,ac,E,ad,c int32
var ae,af,ag,k,r,l,ah,ai,aj,ak,F,G,al,am,H,an int32
var ao,ap,s,h,I,f,J,K,aq,ar,L,t,N,as,n,O int32
var o,P,at,Q,au,R int32
_,_=W,af
u=0
S=m.G0
d=S-32
m.G0=d
*_i32(a,uint32(l0)+164)=u
T= *_i32(a,uint32(l0)+20)
*_u8(a,uint32(T)+51)=uint8(u)
b= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(l1)+56)
if U==27{goto g
}
h:v= *_i32(a,uint32(b)+4)
if v==0{goto i
}
ao= *_i32(a,uint32(b)+8)
ap= *_i32(a,uint32(ao)+24)
if ap==14{goto j
}
k:s= *_i32(a,uint32(b)+4)
if s==0{goto a
}
if l2==s{goto a
}
h= *_i32(a,uint32(s)+24)
I=511
f= *_i32(a,uint32(l2)+24)
J=261632
K=133955584
aq= *_i32(a,uint32(l2)+8)
if aq==0{t=h&I+f&I|(h&J+f&J|(h&K+f&K|f&-134217728))
goto b
}
ar= *_i32(a,uint32(b)+12)
if ar==1{t=f|h
goto b
}
if uint32(f)<uint32(h){goto l
}
L=f
m:t=L
b: *_i32(a,uint32(l2)+24)=t
a:N= *_i32(a,uint32(b))
if N!=0{goto n
}
o: *_i32(a,uint32(b)+4)=l2
n=l2
p:O= *_i32(a,uint32(n)+16)
if O!=0{n=O
goto p
}
*_i32(a,uint32(b))=n
o= *_i32(a,uint32(n)+8)
*_i32(a,uint32(b)+8)=o
if o!=0{goto q
}
R=0
r: *_i32(a,uint32(b)+16)=R
*_i32(a,uint32(b)+12)=1
s:m.G0=d+32
return 0
g:V= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(d)+16)=21374448
W=Fn3805(m,V,8720978,d+16)
a=m.M
X=m.ExcPending
if X==0{goto h
}
c:return 0
i:p= *_i32(a,uint32(b)+4)
if p==0{goto d
}
if l2==p{goto d
}
g= *_i32(a,uint32(p)+24)
w=511
e= *_i32(a,uint32(l2)+24)
x=261632
y=133955584
Y= *_i32(a,uint32(l2)+8)
if Y==0{q=g&w+e&w|(g&x+e&x|(g&y+e&y|e&-134217728))
goto e
}
Z= *_i32(a,uint32(b)+12)
if Z==1{q=e|g
goto e
}
if uint32(e)<uint32(g){goto t
}
z=e
u:q=z
e: *_i32(a,uint32(l2)+24)=q
d:A= *_i32(a,uint32(b))
if A!=0{goto v
}
w: *_i32(a,uint32(b)+4)=l2
i=l2
x:B= *_i32(a,uint32(i)+16)
if B!=0{i=B
goto x
}
*_i32(a,uint32(b))=i
j= *_i32(a,uint32(i)+8)
*_i32(a,uint32(b)+8)=j
if j!=0{goto y
}
E=0
z: *_i32(a,uint32(b)+16)=E
*_i32(a,uint32(b)+12)=1
ad= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(ad)+4)
ae= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(d)+4)=c+8
*_i32(a,uint32(d))=21374448
af=Fn3805(m,ae,9557548,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
k= *_i32(a,uint32(c)+44)
r= *_i32(a,uint32(c)+40)
if r!=0{goto A
}
B:if k!=0{goto C
}
D:l= *_i32(a,uint32(c)+48)
ah= *_i32(a,uint32(l))
if c==ah{goto E
}
F:aj= *_i32(a,uint32(l)+4)
if c==aj{goto G
}
H:Fn3827(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
F= *_i32(a,uint32(l0)+20)
G=F-52
al= *_i32(a,uint32(l0)+12)
if uint32(G)<=uint32(al){goto f
}
am= *_i32(a,uint32(l0)+16)
if uint32(am)<=uint32(G){goto f
}
H=1
*_u8(a,uint32(F-H))=uint8(H)
f:an=1
*_u8(a,uint32(b)+25)=uint8(an)
goto s
t:z=g
goto u
v:aa= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(aa)+28)=A
goto w
y:C= *_i32(a,uint32(j)+24)
ab= *_i32(a,uint32(j))
if ab==7{goto I
}
D=C*36+21374400
J:ac= *_i32(a,uint32(D)+16)
E=ac
goto z
I:D=C*36+21373696
goto J
A: *_i32(a,uint32(r)+44)=k
goto B
C: *_i32(a,uint32(k)+40)=r
goto D
E:ai= *_i32(a,uint32(c)+40)
*_i32(a,uint32(l))=ai
goto F
G: *_i32(a,uint32(l)+4)=k
goto H
j: *_i32(a,uint32(v)+24)=0
goto k
l:L=h
goto m
n:as= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(as)+28)=N
goto o
q:P= *_i32(a,uint32(o)+24)
at= *_i32(a,uint32(o))
if at==7{goto K
}
Q=P*36+21374400
L:au= *_i32(a,uint32(Q)+16)
R=au
goto r
K:Q=P*36+21373696
goto L
}
func Fn4054(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,b,c,n,o,d,p,i,q,j,r,s,k,t int32
var u,l,v,w,e int32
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
q=int32(uint32(i)>>18)|216
*_u8(a,uint32(p+b))=uint8(q)
j= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=j+d
r= *_i32(a,uint32(l0)+4)
s=int32(uint32(i)>>10)
*_u8(a,uint32(j+r))=uint8(s)
k= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=k+d
t= *_i32(a,uint32(l0)+4)
u=int32(uint32(c)>>8)&3|220
*_u8(a,uint32(k+t))=uint8(u)
f:l= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=l+1
v= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(l+v))=uint8(c)
w= *_i32(a,uint32(l1))
e=w+4
*_i32(a,uint32(l1))=e
if uint32(e)<uint32(l2){g=e
goto c
}
goto b
d:if!(uint32(h)<uint32(b+2)){*_i32(a,uint32(l0)+12)=b+1
n= *_i32(a,uint32(l0)+4)
o=int32(uint32(c)>>8)
*_u8(a,uint32(n+b))=uint8(o)
goto f
}
return 15
e:return 15
}
func Fn4209(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,l,g,j,d,n,e,o,p,h,k,f,q,i,r int32
c= *_i32(a,uint32(l0)+72)
b= *_i32(a,uint32(l0)+68)
l=int32(*_u8(a,uint32(l1)))
if l==45{goto b
}
if uint32(c)<uint32(b+2){goto c
}
i=b
d:r=11553
*_u16(a,uint32(i))=uint16(r)
*_i32(a,uint32(l0))=3130
*_i32(a,uint32(l0)+68)=i+2
return l1
e: *_i32(a,uint32(l0)+124)=2
return l2
f: *_i32(a,uint32(l0)+124)=2
return l2
b:if uint32(c)<uint32(b+3){goto g
}
e=b
h:o=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
*_u8(a,uint32(e)+2)=uint8(o)
p=int32(*(*uint16)(unsafe.Add(a,_consts[36])))
*_u16(a,uint32(e))=uint16(p)
*_i32(a,uint32(l0)+68)=e+3
*_i32(a,uint32(l0))=3136
return l1+1
g:g= *_i32(a,uint32(l0)+64)
j=c-g+4099
d=Fn4328(m,g,j)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+64)=d
if d==0{goto f
}
*_i32(a,uint32(l0)+72)=d+j
e=d+(b-g)
goto h
a:return 0
c:h= *_i32(a,uint32(l0)+64)
k=c-h+4098
f=Fn4328(m,h,k)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l0)+64)=f
if f==0{goto e
}
*_i32(a,uint32(l0)+72)=f+k
i=f+(b-h)
goto d
}
func Fn4293(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,b,j,p,q,r,s,t,u,v,w,x,y,z,c,f int32
var d,g,A,k,l,n,h,i,B,C,D,E,F,G,e int32
var H,I,J,K,L,N int64
o=m.G0
b=o-48
m.G0=b
j= *_i32(a,uint32(l1)+40)
switch j-1{case 0:goto g
case 1:goto h
case 2:goto c
case 3:goto i
case 4:goto f
default:}
if j==101{goto f
}
if j!=138{goto c
}
p=Fn4311(m,l0,l1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=p
b:m.G0=b+48
return e
d:e=1
goto b
c:Fn4265(m,l0,l1,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto d
h:H= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=H
I= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=I
J= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=J
K= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=K
L= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=L
N= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=N
c= *_i32(a,uint32(b)+16)
f= *_i32(a,uint32(b)+20)
if uint32(f)<=uint32(c){goto j
}
d=c
g=c
k:A=int32(*_u8(a,uint32(d)))
k=A-9
if 23<uint32(k){goto l
}
if int32(1)<<(uint(k)%32)&8388627==0{goto m
}
l=1
n=d+l
if n!=f{d=n
g=g+l
goto k
}
h=f
i=f
e: *_i32(a,uint32(b)+16)=i
B= *_i32(a,uint32(b))
*_i32(a,uint32(b))=B+(h-c)
*_i32(a,uint32(l0)+60)=0
C= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(b)+20)
if C!=D{goto c
}
E=Fn4303(m,l0,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=E
goto b
g:z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z)+144)=3
*_i32(a,uint32(l0)+60)=0
goto d
f:x=Fn4303(m,l0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=x
goto b
i:r= *_i32(a,uint32(l0)+4)
s=Fn4274(m,l0,l1,r)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto d
}
u= *_i32(a,uint32(l0)+60)
if u==0{goto n
}
o:v= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(v)+8)=0
w= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(w)+144)=3
e=1
goto b
a:return 0
n: *_i32(a,uint32(l0)+60)=16
goto o
j:h=c
i=c
goto e
l:h=g
i=d
goto e
m:h=g
i=d
goto e
}
func Fn4342(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var e,p,f,q,r,s,t,u,v,w,x,i,g,h,a,y int32
var z,A,j,B,C,k,c,l,D,n,o,d int32
e=0
p=m.G0
f=p-16
m.G0=f
*(*int32)(unsafe.Add(b,uint32(f)+12))=l0
if l2&4!=0{goto g
}
if uint32(l1)<4{goto d
}
u= *(*int32)(unsafe.Add(b,uint32(l0)))
if u|32!=120{goto d
}
v= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if v|32!=110{goto d
}
w= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if w!=45{goto d
}
x= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if x!=45{goto d
}
d=e
b:m.G0=f+16
return d
e:d=1
goto b
d:i=l1<<2
if i==0{goto e
}
g=l0
h: *(*int32)(unsafe.Add(b,uint32(f)+12))=g+4
h=0
a= *(*int32)(unsafe.Add(b,uint32(g)))
if a==46{d=h
goto b
}
if 1114110<uint32(a){c=21712432
goto a
}
if uint32(a)<=210041{goto i
}
if uint32(a)<917505{goto c
}
if uint32(a)<=983040{goto j
}
if uint32(a)<1048573{goto c
}
k=21712656
if uint32(a)<1048577{c=k
goto a
}
if uint32(a)<1114109{goto c
}
if a!=1114110{c=k
goto a
}
c:c=21712432
a:l=int32(*(*uint16)(unsafe.Add(b,uint32(c)+2)))
if l!=0{goto k
}
n=2
l:switch n&255-1{case 0:goto m
default:d=h
goto b
case 4:goto f
}
g:if 5<=uint32(l1){goto n
}
if l1==0{goto e
}
o:s= *(*int32)(unsafe.Add(b,uint32(l0)))
if s==45{d=e
goto b
}
t= *(*int32)(unsafe.Add(b,uint32(l0+l1<<2-4)))
if t!=45{goto d
}
d=e
goto b
n:q= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if q==45{d=e
goto b
}
r= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if r!=45{goto o
}
d=e
goto b
f:o= *(*int32)(unsafe.Add(b,uint32(f)+12))
if uint32(o)<uint32(l0+i){g=o
goto h
}
goto e
m:if l2&32!=0{d=h
goto b
}
goto f
i:if uint32(a)<=83526{goto p
}
if uint32(a)<90368{goto c
}
if uint32(a)<=101874{goto q
}
if uint32(a)<110576{goto c
}
j=2
B= *(*int32)(unsafe.Add(b,uint32(a<<(uint(j)%32))+uint32(_consts[37])))
c=B<<(uint(j)%32)+21712432
goto a
p:if uint32(a)<=57344{goto r
}
if uint32(a)<63743{goto c
}
z=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[38]))))
c=z<<2+21712432
goto a
r:y=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[39]))))
c=y<<2+21712432
goto a
q:A=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[40]))))
c=A<<2+21712432
goto a
j:if uint32(a)<=917999{goto s
}
if a!=983040{goto c
}
c=21712656
goto a
s:C=int32(*(*uint16)(unsafe.Add(b,uint32(a<<1)+uint32(_consts[41]))))
c=C<<2+21712432
goto a
k:D=int32(*(*uint8)(unsafe.Add(b,uint32(l<<2)+uint32(_consts[42]))))
n=D
goto l
}
func Fn4345(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,j,d,e,f,c,t,u,k,l,n,v,b,w,x,o int32
var g,y,p,q,z,r,A,s,B,h int32
i= *_i32(a,uint32(l2)+uint32(_consts[43]))
j= *_i32(a,uint32(l2)+uint32(_consts[44]))
if uint32(i)<uint32(j+l1+6){goto d
}
g=j
e:if l3==0{goto f
}
q=g
g:if l1!=0{goto h
}
i:z= *_i32(a,uint32(l2)+uint32(_consts[44]))
r=z+l1
*_i32(a,uint32(l2)+uint32(_consts[44]))=r+1
A=46
*_u8(a,uint32(r))=uint8(A)
s=0
B= *_i32(a,uint32(l2)+uint32(_consts[44]))
*_u8(a,uint32(B))=uint8(s)
h=s
a:return h
d:d=2
e= *_i32(a,uint32(l2)+uint32(_consts[45]))
f=l1+(i-e)<<(uint(d)%32)+6
if l2==e{goto j
}
n=Fn4328(m,e,f)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if n==0{h=d
goto a
}
b=n
c: *_i32(a,uint32(l2)+uint32(_consts[43]))=b+f
w= *_i32(a,uint32(l2)+uint32(_consts[45]))
*_i32(a,uint32(l2)+uint32(_consts[45]))=b
x= *_i32(a,uint32(l2)+uint32(_consts[44]))
o=b+(x-w)
*_i32(a,uint32(l2)+uint32(_consts[44]))=o
g=o
goto e
j:c=Fn4327(m,f)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if c==0{h=d
goto a
}
u= *_i32(a,uint32(l2)+uint32(_consts[44]))
k= *_i32(a,uint32(l2)+uint32(_consts[45]))
l=u-k
if l==0{b=c
goto c
}
base.MemoryCopy(m,c,k,l)
b=c
goto c
b:return 0
f: *_i32(a,uint32(g))=757952120
y= *_i32(a,uint32(l2)+uint32(_consts[44]))
p=y+4
*_i32(a,uint32(l2)+uint32(_consts[44]))=p
q=p
goto g
h:base.MemoryCopy(m,q,l0,l1)
goto i
}
func Fn4924(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,d,f,g,h,i,j,c,k,l,n,o,p,q,r int32
var s,t,u,v,w int32
var x int64
_,_=o,r
e=m.G0
b=e-32
m.G0=b
*_i32(a,uint32(b)+24)=0
d= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+4)=b+24
g=int32(*(*uint8)(unsafe.Add(a,_consts[46])))
h=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
i=Fn11538(m,f,8391131,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if i== -1{goto b
}
c= *_i32(a,uint32(b)+28)
if c==0{goto c
}
x= *_i64(a,uint32(d-16))
*(*uint8)(unsafe.Add(a,_consts[46]))=uint8(base.B2i32(x!=0))
k=int32(*_u8(a,uint32(d-8)))
*(*uint8)(unsafe.Add(a,_consts[47]))=uint8(k)
l= *_i32(a,uint32(b)+24)
if l==0{goto d
}
q= *_i32(a,uint32(c)+16)
r=Fn4886(m,b+8,c+20,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(b)+24)
u=Fn4936(m,l1,t,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto e
}
f:Fn13803(m,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g: *(*uint8)(unsafe.Add(a,_consts[47]))=uint8(h)
*(*uint8)(unsafe.Add(a,_consts[46]))=uint8(g)
b:m.G0=b+32
return
a:return
c: *_i32(a,uint32(l1)+8)=1
goto b
d:n= *_i32(a,uint32(c)+16)
o=Fn4886(m,l1,c+20,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto g
e: *_i32(a,uint32(l1)+8)=1
goto f
}
func Fn5015(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,i,j,k,f,l,n,o,d,e,p,q,r,s,t int32
var u,v,w,g,x,y,z,h,A,B,C int32
var D int64
c=m.G0
b=c+ -64
m.G0=b
i= *_i32(a,uint32(l0)+28)
j=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+52)=k
*_i32(a,uint32(b)+48)=c+ -4
if j==8{goto c
}
f=0
d:l=Fn11539(m,i,f,9242667,c+-16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(o))
e= *_i32(a,uint32(d-8))
if e==0{goto e
}
s= *_i32(a,uint32(e)+8)
if uint32(s)<=1{goto f
}
w= *_i32(a,uint32(e))
g= *_i32(a,uint32(w))
if g==0{goto g
}
h= *_i32(a,uint32(g))
A= *_i32(a,uint32(h)+864)
B= *_i32(a,uint32(A)+80)
D=m.T0[B].(func(*base.Module,int32)int64)(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=D
b:m.G0=b- -64
return
c:f=l0+16
goto d
a:return
e:p= *_i32(a,uint32(d)+16)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b))=q
Fn13876(m,0,9048228,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
f:t= *_i32(a,uint32(d)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b)+16)=u
Fn13876(m,0,9022407,c+-48)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
g:x= *_i32(a,uint32(d)+16)
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b)+32)=y
Fn13876(m,0,9022407,c+-32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn5037(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,c,b,k,l,n,f,o,p,q,d,e,r,s,t int32
var u,v,w,x,y,g,z,A,B,h,C,D,E int32
i=m.G0
j=m.G4
if i-j<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
n= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+48)=c+ -4
if l==8{goto d
}
f=0
e:o=Fn11539(m,k,f,9242667,c+-16)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o== -1{goto b
}
q= *_i32(a,uint32(b)+60)
d= *_i32(a,uint32(q))
e= *_i32(a,uint32(d-8))
if e==0{goto f
}
u= *_i32(a,uint32(e)+8)
if uint32(u)<=1{goto g
}
y= *_i32(a,uint32(e))
g= *_i32(a,uint32(y))
if g==0{goto h
}
h= *_i32(a,uint32(g))
C= *_i32(a,uint32(h)+864)
D= *_i32(a,uint32(C)+84)
m.T0[D].(func(*base.Module,int32,int32))(m,h,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:f=l0+16
goto e
a:return
f:r= *_i32(a,uint32(d)+16)
s= *_i32(a,uint32(r)+4)
*_i32(a,uint32(b))=s
Fn13876(m,0,9048228,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
g:v= *_i32(a,uint32(d)+16)
w= *_i32(a,uint32(v)+4)
*_i32(a,uint32(b)+16)=w
Fn13876(m,0,9022407,c+-48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:z= *_i32(a,uint32(d)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+32)=A
Fn13876(m,0,9022407,c+-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
goto b
}
func Fn5045(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,g,J,K,u,L,l,v,N,O,c,d,w,x,P,y int32
var h,e,Q,z,R,n,o,A,B,C,i,D,j,E,S,p int32
var F,T,U,V,b,W,X,f,q,Y,r,Z,G,aa,s,t int32
var k,H,ab,ac,ad,ae int32
I=m.G0
g=I-16
m.G0=g
J= *_i32(a,uint32(l1))
K= *_i32(a,uint32(J)+24)
u=Fn13257(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l= *_i32(a,uint32(l1))
v= *_i32(a,uint32(l)+20)
if v!=0{goto f
}
g:Fn13803(m,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=u
h:m.G0=g+16
return
a:return
i:ac= *_i32(a,uint32(p)+16)
ad= *_i32(a,uint32(ac)+4)
*_i32(a,uint32(g))=ad
Fn13876(m,0,9048228,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto h
f:N= *_i32(a,uint32(l)+8)
O= *_i32(a,uint32(l)+16)
c=l0
d=O
w=v
j:x=8
P=int32(*_u8(a,uint32(d+x)))
if P!=x{k=c
goto b
}
y= *_i32(a,uint32(d))
h= *_i32(a,uint32(y)+16)
e= *(*int32)(unsafe.Add(a,_consts[48]))
if h!=e{goto k
}
p=y
l:F= *_i32(a,uint32(p-8))
if F==0{goto i
}
T= *_i32(a,uint32(F))
U= *_i32(a,uint32(T))
V= *_i32(a,uint32(c))
if U!=V{k=c
goto b
}
b=Fn13301(m,u,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b!=0{goto m
}
n:k=c+4
b:H=w-1
if H!=0{c=k
d=d+(32-N<<2&16)
w=H
goto j
}
goto g
k:Q=int32(*_u8(a,uint32(e)+16))
if Q&1!=0{goto o
}
C=h
p:i= *_i32(a,uint32(C)+8)
D=base.B2i32(i==e)
if i==e{j=D
goto c
}
if i!=0{C=i
goto p
}
j=D
c:E=j
q:if E==0{k=c
goto b
}
S= *_i32(a,uint32(d))
p=S
goto l
o:z= *_i32(a,uint32(h)+312)
if z==0{goto r
}
R= *_i32(a,uint32(h)+328)
n=R
o=z-1
s:A= *_i32(a,uint32(n))
B=base.B2i32(A==e)
if A==e{j=B
goto c
}
if o!=0{n=n+4
o=o-1
goto s
}
j=B
goto c
r:E=0
goto q
m:X=int32(*_u8(a,uint32(b)+9))
if X==0{goto d
}
f= *_i32(a,uint32(b))
q= *_i32(a,uint32(f))
Y=int32(*_u8(a,uint32(b)+8))
if Y!=10{goto t
}
if q!=1{goto u
}
r= *_i32(a,uint32(f)+8)
Z= *_i32(a,uint32(f)+12)
G= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+8)=G
*_i32(a,uint32(b)+4)=Z
*_i32(a,uint32(b))=r
if G&65280==0{goto d
}
aa= *_i32(a,uint32(r))
s=aa
t=r
e: *_i32(a,uint32(t))=s+1
d:goto n
t:s=q
t=f
goto e
u:s=q
t=f
goto e
}
func Fn5066(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,b,d,f,g,p,q,r,s,h,i,t,j,k,u,v int32
var w,l,x,y,z,n,A,B,c int32
var e int64
o=m.G0
b=o-48
m.G0=b
d= *_i32(a,uint32(l0))
if d!=0{goto c
}
d:g= -1
if l2!=0{c=g
goto a
}
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b))=q
Fn13876(m,0,9048228,b)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c=g
a:m.G0=b+48
return c
e:s= *_i32(a,uint32(d)+8)
if uint32(s)<=1{goto f
}
j= *_i32(a,uint32(f))
if j==0{goto g
}
l= *_i32(a,uint32(j))
x= *_i32(a,uint32(l)+864)
y= *_i32(a,uint32(x)+120)
e=m.T0[y].(func(*base.Module,int32)int64)(m,l)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if uint64(e)<=9223372036854775806{goto h
}
*_i64(a,uint32(b)+32)=e
n=0
A=Fn13852(m,n,8442292,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=A
c=n
goto a
c:f= *_i32(a,uint32(d))
if f!=0{goto e
}
goto d
b:return 0
f:h= -1
if l2!=0{c=h
goto a
}
i=0
Fn13876(m,i,8505515,i)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
c=h
goto a
g:k= -1
if l2!=0{c=k
goto a
}
u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b)+16)=v
Fn13876(m,0,9022407,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c=k
goto a
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
c=0
goto a
}
func Fn5278(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,T,U,V,W,d,z,A,X,b,j,Y,B,k,C int32
var e,f,D,Z,aa,E,l,F,n,o,G,ab,ac,H,g,I int32
var J,ad,c,p,ae,K,q,L,h,i,N,af,ag,O,r,P int32
var s,t,Q,ah,ai,aj,u,ak int32
var R,al,am,v,an,S,ao,ap,w,aq int64
_,_=al,ao
x=0
*_i64(a,uint32(l0))=0
y= *_i32(a,uint32(l1)+8)
if y==x{goto c
}
T= *(*int32)(unsafe.Add(a,_consts[49]))
U=Fn13252(m,T,y)
a=m.M
V=m.ExcPending
if V!=0{goto i
}
if U!=0{goto c
}
*_i32(a,uint32(l0))=9604321
u=l1+8
d:ak= *_i32(a,uint32(u))
*_i32(a,uint32(l0)+4)=ak+20
return-1
c:W= *_i32(a,uint32(l1)+312)
if W!=0{goto j
}
k:ac= *_i32(a,uint32(l1)+316)
if ac==0{goto l
}
H=0
g=H
I=H
m:J= *(*int32)(unsafe.Add(a,_consts[49]))
ad= *_i32(a,uint32(l1)+332)
c= *_i32(a,uint32(ad+g+4))
S= *_i64(a,uint32(c)+8)
if S==0{goto n
}
w=S
o:p= *_i32(a,uint32(J)+16)
ae= *_i32(a,uint32(J)+12)
K= *_i32(a,uint32(p+(ae|base.I32_wrap_i64(w))<<2))
if K== -1{goto p
}
q=K+p
L= *_i32(a,uint32(q)+24)
if L==c{s=q
goto e
}
h=q
i=L
q:aq= *_i64(a,uint32(h)+16)
if aq!=w{goto a
}
if i==0{goto a
}
N= *_i32(a,uint32(i)+16)
af= *_i32(a,uint32(c)+16)
if N!=af{goto a
}
ag=Fn37983(m,i+20,c+20,N)
a=m.M
if ag==0{s=h
goto e
}
a:O= *_i32(a,uint32(h)+12)
if O== -1{goto r
}
r=O+p
P= *_i32(a,uint32(r)+24)
if P!=c{h=r
i=P
goto q
}
s=r
e:t=s
f:if t==0{goto s
}
Q=I+1
ah= *_i32(a,uint32(l1)+316)
if uint32(Q)<uint32(ah){g=g+8
I=Q
goto m
}
return 0
i:return 0
t: *_i32(a,uint32(l0))=9606868
aj= *_i32(a,uint32(l1)+328)
u=aj+d
goto d
j:d=0
z=x
u:A= *(*int32)(unsafe.Add(a,_consts[49]))
X= *_i32(a,uint32(l1)+328)
b= *_i32(a,uint32(X+d+4))
R= *_i64(a,uint32(b)+8)
if R==0{goto v
}
v=R
w:j= *_i32(a,uint32(A)+16)
Y= *_i32(a,uint32(A)+12)
B= *_i32(a,uint32(j+(Y|base.I32_wrap_i64(v))<<2))
if B== -1{goto x
}
k=B+j
C= *_i32(a,uint32(k)+24)
if C==b{n=k
goto g
}
e=k
f=C
y:an= *_i64(a,uint32(e)+16)
if an!=v{goto b
}
if f==0{goto b
}
D= *_i32(a,uint32(f)+16)
Z= *_i32(a,uint32(b)+16)
if D!=Z{goto b
}
aa=Fn37983(m,f+20,b+20,D)
a=m.M
if aa==0{n=e
goto g
}
b:E= *_i32(a,uint32(e)+12)
if E== -1{goto z
}
l=E+j
F= *_i32(a,uint32(l)+24)
if F!=b{e=l
f=F
goto y
}
n=l
g:o=n
h:if o==0{goto t
}
G=z+1
ab= *_i32(a,uint32(l1)+312)
if uint32(G)<uint32(ab){d=d+8
z=G
goto u
}
goto k
v:al=Fn13772(m,b)
a=m.M
am= *_i64(a,uint32(b)+8)
v=am
goto w
x:o=0
goto h
z:o=0
goto h
l:return 0
s: *_i32(a,uint32(l0))=9604360
ai= *_i32(a,uint32(l1)+332)
u=ai+g
goto d
n:ao=Fn13772(m,c)
a=m.M
ap= *_i64(a,uint32(c)+8)
w=ap
goto o
p:t=0
goto f
r:t=0
goto f
}
func Fn5577(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t int64
_,_=j,n
c=m.G0
d=m.G4
if c-d<65536{goto b
}
e=m.G0
a=e-368
m.G0=a
Fn9005(m)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+100))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+96))=8467719
Fn9007(m,2,a+96)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+84))=27992336
*(*int32)(unsafe.Add(b,uint32(a)+80))=8743791
Fn9007(m,2,a+80)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+68))=9066992
*(*int32)(unsafe.Add(b,uint32(a)+64))=8466389
Fn9007(m,2,a- -64)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
s= *(*int64)(unsafe.Add(b,_consts[50]))
*(*int64)(unsafe.Add(b,uint32(a)+48))=s
j=Fn11088(m,a+112,256,9012999,a+48)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+32))=8572729
*(*int32)(unsafe.Add(b,uint32(a)+36))=a+112
Fn9007(m,2,a+32)
b=m.M
l=m.ExcPending
if l!=0{goto a
}
t= *(*int64)(unsafe.Add(b,_consts[51]))
*(*int64)(unsafe.Add(b,uint32(a)+16))=t
n=Fn11088(m,a+112,256,9012999,a+16)
b=m.M
o=m.ExcPending
if o!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)))=8572765
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+112
Fn9007(m,2,a)
b=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn9008(m)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn11006(m,l0)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
m.G0=a+368
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn5622(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,b,q,g,i,j,r,s,t,h,k,c,d,u,v,w int32
var x,y,z,e,A,l,B,C,D,n,E,F,G int32
var f,o int64
_=F
p=m.G0
b=p-16
m.G0=b
if l0==0{goto d
}
q= *_i32(a,uint32(l0))
g=q
e:if 0<g{goto f
}
g:m.G0=b+16
return
d:g=0
goto e
f:i=l2&2
j=l2&1
f=0
h:r=Fn13254(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=r
if l0==0{goto i
}
t= *_i32(a,uint32(l0)+4)
h=t
j:if h!=0{goto k
}
l:E= *_i32(a,uint32(l1))
F=Fn13303(m,E,f,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=f+1
if o!=base.I64_extend_i32_u(g){f=o
goto h
}
goto g
a:return
i:h=0
goto j
k:k=base.I32_wrap_i64(f)
c=0
m:d=Fn36666(m,l0,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn36675(m,l0,k,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto n
}
e=Fn36673(m,l0,k,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if e==0{goto b
}
l=Fn37997(m,e)
a=m.M
if j!=0{goto o
}
c:if i==0{goto b
}
Fn11572(m,b,e,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:n=c+1
if h!=n{c=n
goto m
}
goto l
n:if j!=0{goto p
}
q:if i==0{goto b
}
Fn11566(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
p:x=Fn37997(m,d)
a=m.M
Fn11551(m,b,d,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto q
o:B=Fn37997(m,d)
a=m.M
Fn11556(m,b,d,B,e,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn5696(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,n,y,c,z,d,b,A,B,e,C,o,D,h,i,p int32
var q,r,f,s,g,t,E,j,F,G,H,k,I,J,u,K int32
var L,l,N,v,w,O,P,Q,R int32
x= *_i32(a,uint32(l0)+28)
if x!=2{goto e
}
d=l0+48
b= *(*int32)(unsafe.Add(a,_consts[52]))
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto f
}
j=b
g:if j==0{goto h
}
G= *_i32(a,uint32(j)+4)
Fn11503(m,3,1,G+20,0,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
e:n=2
Fn11502(m,n,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
z=m.ExcPending
if z==0{return
}
a:return
b:k=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==6{goto i
}
u=Fn11520(m,k,2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if u!=0{l=u
goto d
}
Fn11503(m,9,2,0,4,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
f:if b==0{goto b
}
B= *_i32(a,uint32(d))
e= *_i32(a,uint32(B)+16)
if e==b{goto b
}
C=int32(*_u8(a,uint32(b)+16))
if C&1!=0{goto j
}
r=e
k:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto c
}
if f!=0{r=f
goto k
}
g=s
c:t=g
l:if t!=0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[52]))
j=E
goto g
j:o= *_i32(a,uint32(e)+312)
if o==0{goto m
}
D= *_i32(a,uint32(e)+328)
h=D
i=o-1
n:p= *_i32(a,uint32(h))
q=base.B2i32(p==b)
if p==b{g=q
goto c
}
if i!=0{h=h+4
i=i-1
goto n
}
g=q
goto c
m:t=0
goto l
h:Fn11503(m,9,1,0,18,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
d:N= *_i32(a,uint32(d))
v= *_i32(a,uint32(N-16))
if v==0{goto o
}
P= *_i32(a,uint32(l)+16)
Q=Fn36659(m,v,l+20,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(Q)
return
i:J= *_i32(a,uint32(k))
l=J
goto d
o:w=0
Fn13876(m,w,9048978,w)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
}
func Fn5779(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,i,b,j,k,l,f,n,o,c,p,q,r,d,s,t int32
var u,v,w,x,y,g,z,h,A int32
_,_,_=q,u,x
e=0
i=m.G0
b=i-16
m.G0=b
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=e
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
k=Fn11538(m,j,9599903,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto b
}
f= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(f)+20)
o= *_i32(a,uint32(n))
c= *_i32(a,uint32(f-o))
if c==0{goto d
}
d=int32(*_u16(a,uint32(c)+268))
s=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if s!=1{goto c
}
if d&128!=0{goto c
}
t= *(*int32)(unsafe.Add(a,_consts[55]))
u=Fn11991(m,t,0,8407989,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:m.G0=b+16
return
a:return
d:p= *(*int32)(unsafe.Add(a,_consts[53]))
q=Fn11991(m,p,0,8520894,0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto b
c:if d&32!=0{goto e
}
if d&64!=0{goto f
}
g=1
g:z= *_i32(a,uint32(b)+12)
h=Fn5761(m,c,g,z,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if h!=0{goto h
}
*_i32(a,uint32(l1)+8)=1
goto b
e:w= *(*int32)(unsafe.Add(a,_consts[55]))
x=Fn11991(m,w,0,8739225,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
f:g=2
goto g
h: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=h
goto b
}
func Fn5880(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,n,c,h,o,p,b,q,e,i,r,s,t,j,u,v int32
var f,w,x,y,k,z,A,B,C,D,E,F,G,H,d int32
var l int64
_,_,_=s,C,G
g=0
n=m.G0
c=n-16
m.G0=c
h=l1+24
Fn5837(m,h,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn5834(m,h)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
b= *_i32(a,uint32(l1)+40)
if b!=0{goto d
}
e=0
e: *_i32(a,uint32(l1))=e
*_i32(a,uint32(l1)+8)=e
i= *_i32(a,uint32(l1)+80)
if i==0{goto c
}
r= *_i32(a,uint32(l1)+88)
if r!=2{goto c
}
s=Fn11207(m,i,3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c:j=2
*_i32(a,uint32(l1)+88)=j
u=int32(*_u16(a,uint32(l1)+122))
v=u|j
*_u16(a,uint32(l1)+122)=uint16(v)
f=Fn11160(m,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
l=0
*_i64(a,uint32(l1)+56)=l
*_i32(a,uint32(l1)+80)=f
*_i64(a,uint32(l1)+64)=l
if f==0{goto f
}
if b==0{d=g
goto b
}
k= *_i32(a,uint32(b)+16)
z=Fn11217(m,f,b+20,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==k{d=g
goto b
}
B= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(c))=B+20
C=Fn13850(m,l2,0,9592774,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1)+104)
F= *_i32(a,uint32(l1)+48)
G=Fn13309(m,E+40,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=2
b:m.G0=c+16
return d
a:return 0
d:q= *_i32(a,uint32(b)+16)
e=q
goto e
f:x=Fn11471(m,8944369)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l2))=x
d= -1
goto b
}
func Fn6283(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,g,b,o,p,q,h,i,r,s,j,t,u,k,v,w int32
var x,f,c,d,y,l,z,e int32
_=w
n=m.G0
g=16
b=n-g
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=b+12
h=2
if p==8{goto c
}
i=0
d:r=Fn11539(m,o,i,9242667,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{e=h
goto b
}
j= *_i32(a,uint32(b)+12)
t=int32(*_u8(a,uint32(j)+8))
if t==8{goto e
}
f:v= *(*int32)(unsafe.Add(a,_consts[57]))
w=Fn11970(m,v,8421528,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
e=h
b: *_i32(a,uint32(l1)+8)=e
m.G0=b+16
return
c:i=l0+g
goto d
a:return
g:f= *_i32(a,uint32(k)+176)
if f==0{goto h
}
c= *_i32(a,uint32(f)+16)
d=Fn11462(m,(c+28)&-8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
if c!=0{goto i
}
j: *_i32(a,uint32(l1))=d
z=0
*_u8(a,uint32(c+l))=uint8(z)
e=262
goto b
e:u= *_i32(a,uint32(j))
k= *_i32(a,uint32(u-8))
if k!=0{goto g
}
goto f
h:e=1
goto b
i:base.MemoryCopy(m,l,f+20,c)
goto j
}
func Fn6362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,u,b,g,h,v,i,j,w,e,k,l,n,x,o,p int32
var q,r,y,s,f,c,z,A,B,C,D,E,t int32
d=0
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=0
g= *_i32(a,uint32(l0)+28)
if 2<=uint32(g){goto d
}
if g==0{goto e
}
j=3
w=int32(*_u8(a,uint32(l0)+56))
e=(w-1)&255
if uint32(e)<uint32(j){goto f
}
k=1
l=l0+48
n=Fn11523(m,l,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if n!=2{goto g
}
o=9
p=k
q=l
r=j
h:Fn11503(m,o,p,0,r,q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
t= -1
i:m.G0=b+16
return t
b:z=Fn37997(m,l1)
a=m.M
Fn6483(m,b,c^1,l1,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c!=0{goto c
}
if f!=0{goto j
}
Fn6484(m,b,9321441,4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c:D= *_i32(a,uint32(b))
*_i32(a,uint32(l2))=D
E= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l3))=E
t=0
goto i
g:s=0
f=base.B2i32(n==s)
c=s
goto b
f:f=base.B2i32(e!=2)
c=base.B2i32(e==0)
goto b
d:h=1
Fn11502(m,0,h)
a=m.M
v=m.ExcPending
if v==0{o=h
p=0
q=d
r=d
goto h
}
a:return 0
e:i=1
f=i
c=i
goto b
j:Fn6484(m,b,9321440,5)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn6382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,s,b,k,c,t,d,u,v,l,n,w,o,x,f,g int32
var h,i,y,z,A,B,j,p,C,q,D,E,r int32
e=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+8)=e
*_i64(a,uint32(b))=0
k=1
c= *_i32(a,uint32(l0)+28)
if uint32(c)<=uint32(k){goto d
}
d=l0+48
u=int32(*_u8(a,uint32(l0)+56))
if u==6{goto e
}
l=1
n=Fn11520(m,d,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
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
y=m.ExcPending
if y!=0{goto a
}
r= -1
f:m.G0=b+16
return r
g:z=Fn37997(m,l2)
a=m.M
Fn6483(m,b,c,l2,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn6526(m,b,o,l1,l5)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=l0- -64
p=c-1
h:Fn6523(m,b,j,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
q=p-1
if q!=0{j=j+16
p=q
goto h
}
D= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=D
E= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l4))=E
r=0
goto f
d:Fn11502(m,2,-1)
a=m.M
t=m.ExcPending
if t==0{f=k
g=e
h=e
i=0
goto c
}
a:return 0
b:x=int32(*_u8(a,uint32(l0)+27))
if x&8==0{goto g
}
f=10
g=c
h=d
i=0
goto c
e:v= *_i32(a,uint32(d))
o=v
goto b
}
func Fn6481(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,d,j,k,b,c,l,n,o,p,q,e,r,f,s,g int32
var t,h,u int32
i=m.G0
d=i-16
m.G0=d
j=Fn6482(m,l1,d+12,d+8)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j== -1{goto a
}
b= *_i32(a,uint32(d)+8)
c= *_i32(a,uint32(d)+12)
Fn6480(m,l0)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
if c==0{goto d
}
n=int32(*_u8(a,uint32(c)+4))
if n&64!=0{goto d
}
o= *_i32(a,uint32(c))
*_i32(a,uint32(c))=o+1
d: *_i32(a,uint32(l0)+16)=c
if b==0{goto e
}
p=int32(*_u8(a,uint32(b)+4))
if p&64!=0{goto e
}
q= *_i32(a,uint32(b))
*_i32(a,uint32(b))=q+1
e: *_i32(a,uint32(l0)+20)=b
if c==0{goto c
}
e= *_i32(a,uint32(c)+4)
if e&64!=0{goto c
}
r= *_i32(a,uint32(c))
f=r-1
*_i32(a,uint32(c))=f
if f!=0{goto c
}
if e&128!=0{goto f
}
Fn11415(m,c)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
c:if b==0{goto a
}
g= *_i32(a,uint32(b)+4)
if g&64!=0{goto a
}
t= *_i32(a,uint32(b))
h=t-1
*_i32(a,uint32(b))=h
if h!=0{goto a
}
if g&128!=0{goto g
}
Fn11415(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
a:m.G0=d+16
return
b:return
f:Fn38023(m,c)
a=m.M
goto c
g:Fn38023(m,b)
a=m.M
goto a
}
func Fn6545(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var B,b,c,C,D,E,F,n,e,d,g,o,p,q,G,r int32
var s,t,u,h,v,H,w,I,J,x,K,i,L,N,O,P int32
var j,Q,R,S,T,U,f int32
var y,z,A,k,l,V int64
_=T
B=m.G0
b=B-32
m.G0=b
if l4== -559038242{goto f
}
i=Fn6501(m,l2,b+28)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if i==0{goto g
}
N= *_i32(a,uint32(b)+28)
Fn6502(m,l2,i,N,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn11415(m,i)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=0
h:Q=int32(*_u16(a,uint32(l2)+148))
if Q==0{goto i
}
S= *_i32(a,uint32(l3))
T=Fn13302(m,S,b+8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f=j
b:m.G0=b+32
return f
f:c=Fn6501(m,l2,b+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c!=0{goto j
}
k:E=int32(*_u16(a,uint32(l2)+148))
if E==0{goto l
}
Fn11567(m,l3,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
m:n= -1
if c!=0{x=n
goto c
}
f=n
goto b
c:Fn11415(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f=x
goto b
n:y=0
e=c+1
d:d=e+1
g=int32(*_i8(a,uint32(e)))
o=g&255
if o==32{e=d
goto d
}
if 4294967290<uint32(g-14){e=d
goto d
}
p=1
switch o-43{case 0:q=p
goto e
default:case 2:goto o
}
r=d-1
s=g
t=p
p:u=s-48
if uint32(u)<=9{goto q
}
k=y
r:if t!=0{goto s
}
l=k
t:I=int32(*_u16(a,uint32(l2)+148))
if I==0{goto u
}
Fn11565(m,l3,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
v:x=0
goto c
a:return 0
j:D=int32(*_u8(a,uint32(c)))
if D==58{goto n
}
goto k
l: *_i32(a,uint32(l1)+8)=2
goto m
e:G=int32(*_i8(a,uint32(d)))
r=d
s=G
t=q
goto p
o:q=0
goto e
q:h=r+1
v=u
z=y
w:A=z*10-base.I64_extend_i32_u(v)
H=int32(*_i8(a,uint32(h)))
w=H-48
if uint32(w)<10{h=h+1
v=w
z=A
goto w
}
k=A
goto r
s:l=0-k
goto t
u: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=l
goto v
g: *_i32(a,uint32(b)+16)=2
j= -1
goto h
i:R= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=R
V= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=V
f=j
goto b
}
func Fn6628(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,d,p,g,ar,as,at,b,c,au,av,H,q,r,i,aw int32
var I,h,J,e,ax,K,L,j,N,s,t,ay,az,O,k,P int32
var aA,u,Q,R,S,T,v,aB,U,aC,V,l,W,w,x,aD int32
var aE,X,n,Y,aF,y,Z,aa,ab,ac,z,aG,ad,aH,ae,af int32
var A,ag,B,C,aI,ah,o,ai,aj,D,aJ,aK,E,ak,al,F int32
var aL,am,aM,f,an,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var ao,aY,aZ,a0,ap,G int32
aq=m.G0
d=aq-16
m.G0=d
p= *_i32(a,uint32(l1)+16)
g= *_i32(a,uint32(l0))
ar= *_i32(a,uint32(g))
as= *_i32(a,uint32(ar)+136)
at= *_i32(a,uint32(as)+16)
b=p+at
c=Fn11462(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(g))
H= *_i32(a,uint32(av)+136)
q= *_i32(a,uint32(H)+16)
if q!=0{goto f
}
g:if p!=0{goto h
}
i:r=0
if b<=r{h=r
goto d
}
i=r
j:aw=int32(*_u8(a,uint32(c+i)))
if aw==123{h=i
goto d
}
I=i+1
if b!=I{i=I
goto j
}
k:if b<=0{goto l
}
L=0
if b!=1{goto m
}
T=c
v=L
n:aB=int32(*_u8(a,uint32(T)))
U=8
aC=int32(*_u16(a,uint32((aB^int32(uint32(v&65280)>>(uint(U)%32)))<<1)+uint32(_consts[58])))
f=aC^v<<(uint(U)%32)
b: *_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=c
an=0
aN=Fn6514(m,an,an,d+12,9263302,8635180,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn11415(m,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(d)+12)
aR=Fn6974(m,g,base.I32_extend16_s(f&16383),aQ,aN)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<=aR{goto o
}
p:aU= *_i32(a,uint32(d)+12)
Fn11415(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
G= -1
e:m.G0=d+16
return G
a:return 0
f:base.MemoryCopy(m,c,H+20,q)
goto g
h:base.MemoryCopy(m,c+q,l1+20,p)
goto i
q:if e<=0{goto r
}
ae=c+h
af=0
if e!=1{goto s
}
al=ae
F=af
t:aL=int32(*_u8(a,uint32(al)+1))
am=8
aM=int32(*_u16(a,uint32((aL^int32(uint32(F&65280)>>(uint(am)%32)))<<1)+uint32(_consts[58])))
f=aM^F<<(uint(am)%32)
goto b
c:if b<=0{goto u
}
V=0
if b!=1{goto v
}
ac=c
z=V
w:aG=int32(*_u8(a,uint32(ac)))
ad=8
aH=int32(*_u16(a,uint32((aG^int32(uint32(z&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[58])))
f=aH^z<<(uint(ad)%32)
goto b
x:if h^-1+b==e{goto c
}
if e!=0{goto q
}
goto c
d:if b==h{goto k
}
J=h+1
if b<=J{goto c
}
e=0
y:ax=int32(*_u8(a,uint32(e+(c+J))))
if ax==125{goto x
}
K=e+1
if h^-1+b!=K{e=K
goto y
}
goto c
l:f=0
goto b
m:j=c
N=b&2147483646
s=L
z:t=1
ay=int32(*_u8(a,uint32(j+t)))
az=int32(*_u8(a,uint32(j)))
O=65280
k=8
P=int32(*_u16(a,uint32((az^int32(uint32(s&O)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[58])))
aA=int32(*_u16(a,uint32((ay^int32(uint32((P^s<<(uint(k)%32))&O)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[58])))
u=aA^P<<(uint(k)%32)
Q=2
R=j+Q
S=N-Q
if S!=0{j=R
N=S
s=u
goto z
}
if b&1==0{f=u
goto b
}
T=R
v=u
goto n
u:f=0
goto b
v:l=c
W=b&2147483646
w=V
A:x=1
aD=int32(*_u8(a,uint32(l+x)))
aE=int32(*_u8(a,uint32(l)))
X=65280
n=8
Y=int32(*_u16(a,uint32((aE^int32(uint32(w&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[58])))
aF=int32(*_u16(a,uint32((aD^int32(uint32((Y^w<<(uint(n)%32))&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[58])))
y=aF^Y<<(uint(n)%32)
Z=2
aa=l+Z
ab=W-Z
if ab!=0{l=aa
W=ab
w=y
goto A
}
if b&1==0{f=y
goto b
}
ac=aa
z=y
goto w
r:f=0
goto b
s:A=ae
ag=e&2147483646
B=af
B:C=1
aI=int32(*_u8(a,uint32(A+C)))
ah=65280
o=8
ai=int32(*_u16(a,uint32((aI^int32(uint32(B&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[58])))
aj=2
D=A+aj
aJ=int32(*_u8(a,uint32(D)))
aK=int32(*_u16(a,uint32((int32(uint32((ai^B<<(uint(o)%32))&ah)>>(uint(o)%32))^aJ)<<(uint(C)%32))+uint32(_consts[58])))
E=aK^ai<<(uint(o)%32)
ak=ag-aj
if ak!=0{A=D
ag=ak
B=E
goto B
}
if e&1==0{f=E
goto b
}
al=D
F=E
goto t
C:aW= *_i32(a,uint32(d)+12)
Fn11415(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ao=Fn6953(m,g,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if ao==0{G= -1
goto e
}
aZ= *_i32(a,uint32(g)+uint32(_consts[59]))
Fn6952(m,ao,1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto D
}
ap=0
E:G=ap
goto e
o:aT= *_i32(a,uint32(g)+uint32(_consts[59]))
if aT==0{goto C
}
goto p
D:ap= -1
goto E
}
func Fn6643(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,j,b,k,l,n,f,g,o,p,h,q,r,d,s,i int32
var t,u int32
var c int64
e=0
j=m.G0
b=j-96
m.G0=b
c=0
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
k= *_i32(a,uint32(l0)+28)
l=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b)+32)=e
n= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=b+92
*_i32(a,uint32(b)+8)=b+40
f=16
*_i32(a,uint32(b)+12)=b+f
if l==8{goto c
}
g=e
d:o=Fn11539(m,k,g,8863199,b)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
if o== -1{goto e
}
h= *_i32(a,uint32(b)+92)
q=int32(*_u8(a,uint32(h)+8))
if q==8{goto f
}
g: *_i32(a,uint32(l1)+8)=2
a:m.G0=b+96
return
c:g=l0+f
goto d
b:return
e: *_i32(a,uint32(l1)+8)=2
goto a
h:s= *_i32(a,uint32(l0)+28)
if s==0{goto i
}
Fn6682(m,d,b+40,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
goto a
f:r= *_i32(a,uint32(h))
d= *_i32(a,uint32(r-8))
if d!=0{goto h
}
goto g
i:i=0
Fn6682(m,d,i,i)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
goto a
goto a
}
func Fn7190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var f,o,b,g,p,q,r,s,h,i,c,k,t,u,v,j int32
var l,w,d,x,y,n,z,A,e int32
_,_=r,z
f=0
o=m.G0
b=o-16
m.G0=b
g= *_i32(a,uint32(l0)+4)
if g&4!=0{goto d
}
if l3&base.I64_extend_i32_u(g)!=0{goto b
}
e=f
a:m.G0=b+16
return e
b:q= *(*int32)(unsafe.Add(a,_consts[61]))
r=Fn11547(m,b,q)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
h= *_i32(a,uint32(b))
*_i32(a,uint32(h-8))=1
*_i32(a,uint32(h-16))=l0
*_i32(a,uint32(h-12))=l1
i= *_i32(a,uint32(b))
c= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(i)+32)=c
k=6
t=int32(*_u8(a,uint32(c)+4))
if t&64==0{goto e
}
j=i
l=k
f: *_i32(a,uint32(i)+40)=l
w= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(w)+4)
*_i32(a,uint32(j)+48)=d
x=int32(*_u8(a,uint32(d)+4))
if x&64!=0{goto g
}
y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y+1
n=262
h: *_i32(a,uint32(j)+56)=n
z=Fn13302(m,l2,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
e=1
goto a
d:if l3&base.I64_extend_i32_u(g)==0{e=f
goto a
}
p= *_i32(a,uint32(l0)+12)
if p!=l1{e=f
goto a
}
goto b
c:return 0
e:u= *_i32(a,uint32(c))
*_i32(a,uint32(c))=u+1
v= *_i32(a,uint32(b))
j=v
l=262
goto f
g:n=k
goto h
}
func Fn7420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var N,q,O,P,Q,R,S,T,r,s,t,c,d,u,U,v int32
var V,w,e,x,f,W,g,y,z,h,i,A,X,B,Y,C int32
var j,D,k,Z,E,F,G,l,n,H,aa,I,ab,J,o,K int32
var p,b,L,ac int32
if l5!=16{goto d
}
N=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if N&1==0{goto d
}
q=0
Fn13876(m,q,8767830,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return-1
d:P= *(*int32)(unsafe.Add(a,_consts[63]))
if P==2{goto j
}
if l5==8{goto e
}
R=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if R&1==0{goto e
}
Fn7365(m,8485191)
a=m.M
S=m.ExcPending
if S==0{return-1
}
a:return 0
j:Fn7367(m,2,8875545)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return-1
e:if l1==0{goto b
}
T= *_i32(a,uint32(l1)+16)
if T==0{goto b
}
r= *_i32(a,uint32(l1)+16)
if r==6{goto k
}
g=r
l:if g==3{goto m
}
E=g
n:if E!=4{b=0
goto c
}
F=l1+20
G=8927351
if F==G{goto o
}
l=F
n=G
H=4
p:aa=int32(*_u8(a,uint32(l)))
I=int32(*_u8(a,uint32(aa)+uint32(_consts[1])))
ab=int32(*_u8(a,uint32(n)))
J=int32(*_u8(a,uint32(ab)+uint32(_consts[1])))
if I==J{goto q
}
p=I-J
f:b=base.B2i32(p==0)
c:if b!=0{goto b
}
L=0
Fn10898(m,L,2,9598929,L)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return-1
b: *_i32(a,uint32(l2+l3))=l1
return 0
k:s=l1+20
t=8518014
if s==t{goto r
}
c=s
d=t
u=6
s:U=int32(*_u8(a,uint32(c)))
v=int32(*_u8(a,uint32(U)+uint32(_consts[1])))
V=int32(*_u8(a,uint32(d)))
w=int32(*_u8(a,uint32(V)+uint32(_consts[1])))
if v==w{goto t
}
f=v-w
g:if f==0{b=1
goto c
}
W= *_i32(a,uint32(l1)+16)
g=W
goto l
r:f=0
goto g
u:f=0
goto g
t:e=1
x=u-e
if x!=0{c=c+e
d=d+e
u=x
goto s
}
goto u
m:y=l1+20
z=8431881
if y==z{goto v
}
h=y
i=z
A=3
w:X=int32(*_u8(a,uint32(h)))
B=int32(*_u8(a,uint32(X)+uint32(_consts[1])))
Y=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(Y)+uint32(_consts[1])))
if B==C{goto x
}
k=B-C
h:if k==0{b=1
goto c
}
Z= *_i32(a,uint32(l1)+16)
E=Z
goto n
v:k=0
goto h
y:k=0
goto h
x:j=1
D=A-j
if D!=0{h=h+j
i=i+j
A=D
goto w
}
goto y
o:p=0
goto f
i:p=0
goto f
q:o=1
K=H-o
if K!=0{l=l+o
n=n+o
H=K
goto p
}
goto i
goto i
}
func Fn7443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var g,b,d,h,i,e,j,k,f,l,c,n,o,p,q,r int32
var s,t,u,v,w,x,y int32
g=m.G0
b=g-48
m.G0=b
*_i32(a,uint32(b)+16)=l1
d=6
h=int32(*_u8(a,uint32(l1)+4))
if h&64!=0{goto c
}
i= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=i+1
e=262
d: *_i32(a,uint32(b)+24)=e
*_i32(a,uint32(b)+32)=l2
j=int32(*_u8(a,uint32(l2)+4))
if j&64!=0{goto e
}
k= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=k+1
f=262
f: *_i32(a,uint32(b)+40)=f
l=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if l==1{goto g
}
o=1
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(o)
p=Fn12020(m,0,27997096,b,2,b+16)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto h
}
s=int32(*_u8(a,uint32(b)+8))
if s!=0{goto b
}
*_i32(a,uint32(b)+8)=1
b:t=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(t)
i:Fn13803(m,b+16)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn13803(m,b+32)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn7440(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn13803(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.G0=b+48
return w
c:e=d
goto d
e:f=d
goto f
g:c=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(c)
*_i32(a,uint32(b)+8)=c
Fn10898(m,c,2,8662288,c)
a=m.M
n=m.ExcPending
if n==0{goto i
}
a:return 0
h:Fn13803(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto b
}
func Fn7446(m*base.Module,l0 int32)int32{a:=m.M
var o,c,p,q,e,r,s,f,t,u,v,w,h,x,y,z int32
var A,g,i,j,B,k,l,C,D,E,n,b,F,G,H,I int32
var J,d int32
o=m.G0
c=o-32
m.G0=c
p=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if p!=0{goto d
}
I=Fn7353(m)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
d=I
c:m.G0=c+32
return d
d:q=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if q==1{goto e
}
s=1
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(s)
f=0
t=Fn12020(m,f,27997144,c+16,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if t== -1{goto f
}
h=int32(*_u8(a,uint32(c)+24))
if h==0{goto g
}
y=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(y)
if h==6{goto h
}
i:z= *(*int32)(unsafe.Add(a,_consts[11]))
if z==0{goto j
}
k:Fn13803(m,c+16)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
d=0
goto c
e:e=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(e)
Fn10898(m,e,2,8662288,e)
a=m.M
r=m.ExcPending
if r==0{d=e
goto c
}
b:return 0
f:Fn13803(m,c+16)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(w)
d=f
goto c
h:H= *_i32(a,uint32(c)+16)
d=H
goto c
g:x=0
*(*uint8)(unsafe.Add(a,_consts[65]))=uint8(x)
*_i32(a,uint32(c)+24)=1
goto i
j:A= *(*int32)(unsafe.Add(a,_consts[7]))
g=c+16
i=int32(*_u8(a,uint32(g)+8))
if i==10{goto l
}
k=g
l=i
m:switch l&255-2{case 0,1,16:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8,9,13,15:goto u
case 10:goto v
case 11:goto w
case 12:goto x
case 14:goto y
case 17:goto z
default:n=8793884
}
A:b=n
a: *_i32(a,uint32(c))=b
Fn13876(m,A,8756548,c)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto k
n:n=8787396
goto A
u:base.Wasm_trap_unreachable()
for{}
z:b=8524527
goto a
y:b=9023364
goto a
x:b=9017202
goto a
r:b=8423666
goto a
w:b=8952703
goto a
v:b=8952984
goto a
t:b=8987399
goto a
q:b=8850815
goto a
p:b=8524692
goto a
o:b=8482294
goto a
s:C= *_i32(a,uint32(k))
D= *_i32(a,uint32(C)+16)
E= *_i32(a,uint32(D)+4)
b=E+20
goto a
l:j= *_i32(a,uint32(g))
B=int32(*_u8(a,uint32(j)+16))
k=j+8
l=B
goto m
}
func Fn7465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,b,l,g,h,e,f,n,i,o,c,p,q,r,j,s int32
var t,u,k,v int32
d=Fn37997(m,l4)
a=m.M
b=Fn11462(m,(d+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=b+20
if d!=0{goto d
}
e:h=0
*_u8(a,uint32(d+g))=uint8(h)
if l5!=0{goto f
}
c=h
g:Fn7466(m,l0,l1,l2,l3,b,c,l6)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=int32(*_u8(a,uint32(b)+4))
if q&64!=0{goto c
}
r= *_i32(a,uint32(b))
j=r-1
*_i32(a,uint32(b))=j
if j!=0{goto c
}
Fn11415(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:if c==0{goto b
}
t=int32(*_u8(a,uint32(c)+4))
if t&64!=0{goto b
}
u= *_i32(a,uint32(c))
k=u-1
*_i32(a,uint32(c))=k
if k!=0{goto b
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:return
a:return
d:base.MemoryCopy(m,g,l4,d)
goto e
f:e=Fn37997(m,l5)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
i=f+20
if e!=0{goto h
}
i:o=0
*_u8(a,uint32(e+i))=uint8(o)
c=f
goto g
h:base.MemoryCopy(m,i,l5,e)
goto i
}
func Fn7473(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,s,b,t,u,v,i,j,k,c,l,n,e,w,x,d int32
var o,p,f,q,y,z,A,r,B,C,g,D,E,F int32
h=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=h
*_u8(a,uint32(b)+11)=uint8(h)
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+11
u=Fn11538(m,t,9140536,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto b
}
i= *_i32(a,uint32(l0)+16)
j=i-44
k= *_i32(a,uint32(j))
if k==3{goto b
}
c=i-72
l= *_i32(a,uint32(c))
if l!=0{goto c
}
d:e=0
Fn13876(m,e,9022258,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(j))
d=x
o=e
e:if d!=0{goto f
}
g=o
g:if g==0{goto b
}
D= *_i32(a,uint32(b)+12)
E=int32(*_u8(a,uint32(b)+11))
Fn7466(m,c,g,l1,2,0,D,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+16
return
a:return
c:n= *_i32(a,uint32(l))
if n!=0{d=k
o=n
goto e
}
goto d
f:p= *_i32(a,uint32(c))
if p!=0{goto h
}
i:q=0
Fn13876(m,q,9022258,q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
j:if uint32(d)<=3{goto k
}
r=f
l:B=Fn7461(m,c,r,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
g=B
goto g
h:f= *_i32(a,uint32(p))
if f!=0{goto j
}
goto i
k:z=int32(*_u8(a,uint32(d)+uint32(_consts[67])))
A= *_i32(a,uint32(f+z))
r=A
goto l
}
func Fn7525(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var k,b,c,v,l,w int64
var E,d,F,g,G,n,H,x,o,h,p,q,y,I,z,e int32
var J,r,K,s,t,u,A,L,B,f,C,i,D,j int32
k=0
E= *_i32(a,uint32(l0)+28)
if E!=0{goto k
}
if l1!=0{j=0
goto d
}
if l3!=0{D=l2
w=k
goto f
}
j=l2
d:return j
f: *_i64(a,uint32(l3))=w
j=D
goto d
e:if l3==0{j=i
goto d
}
D=i
w=l
goto f
g:l=v
i=0
goto e
l:d=l2
b=k
m:if l1<0{goto h
}
if b<=l1{goto h
}
l=b
i=d
goto e
k:if l2!=0{goto l
}
v=k
goto g
n:v=c
goto g
h:F= *_i32(a,uint32(d)+4)
if F!=1{c=b
goto a
}
g= *_i32(a,uint32(d)+36)
G= *_i32(a,uint32(l0)+24)
n= *_i32(a,uint32(l0)+20)
if n==0{goto o
}
if g==0{c=b
goto a
}
p:if G!=0{goto q
}
x=8
r:o= *_i32(a,uint32(g+x))
if n!=0{goto s
}
h=0
t:if o==h{goto u
}
if o==0{goto v
}
if h==0{goto w
}
p=o
q=h
x:y=int32(*_u8(a,uint32(p)))
I=int32(*_u8(a,uint32(q)))
if y!=I{goto y
}
z=1
if y!=0{p=p+z
q=q+z
goto x
}
e=1
b:if e==0{c=b
goto a
}
i:J= *_i32(a,uint32(l0)+28)
switch J-1{case 0:goto z
case 1:goto j
default:c=b
}
a:C= *_i32(a,uint32(d)+24)
if C!=0{d=C
b=c
goto m
}
goto n
o:if g==0{goto i
}
H= *_i32(a,uint32(g)+12)
if H!=0{goto p
}
goto i
q:x=12
goto r
s:h=n+20
goto t
u:e=1
goto b
v:e=0
goto b
w:e=0
goto b
y:e=0
goto b
j:if l1==b{goto A
}
c=b+1
goto a
z:r= *_i32(a,uint32(d)+8)
K= *_i32(a,uint32(l0)+16)
s=K+20
if r==s{goto B
}
if r==0{goto C
}
if s==0{goto D
}
t=r
u=s
E:A=int32(*_u8(a,uint32(t)))
L=int32(*_u8(a,uint32(u)))
if A!=L{goto F
}
B=1
if A!=0{t=t+B
u=u+B
goto E
}
f=1
c:if f==0{c=b
goto a
}
goto j
B:f=1
goto c
C:f=0
goto c
D:f=0
goto c
F:f=0
goto c
A:l=l1
i=d
goto e
}
func Fn7582(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,b,g,l,h,i,n,e,o,p,q,f,c,d,r,j int32
var s,t,u,v,w,x,y,z,A,B int32
k=m.G0
b=k-16
m.G0=b
if l1==0{goto b
}
g= *_i32(a,uint32(l1)+20)
if g==0{goto b
}
l=int32(*_u8(a,uint32(g)+24))
if l==0{goto b
}
h=0
i=Fn15409(m,l2,h,h,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
e=Fn15087(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn15682(m,e,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{goto d
}
q= *_i32(a,uint32(e))
f=q
e:c=Fn37997(m,f)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
if c!=0{goto f
}
g:s=0
*_u8(a,uint32(c+j))=uint8(s)
*_i32(a,uint32(b)+8)=262
*_i32(a,uint32(b))=d
Fn15092(m,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn15359(m,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l1)+20)
w=Fn12020(m,0,v+16,l0,1,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto h
}
A= *(*int32)(unsafe.Add(a,_consts[11]))
if A!=0{goto i
}
j:Fn13803(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c:m.G0=b+16
return l0
b: *_i32(a,uint32(l0)+8)=1
goto c
a:return 0
d:f=0
goto e
f:base.MemoryCopy(m,j,f,c)
goto g
h:Fn13870(m,1,8812142,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
i: *_i32(a,uint32(l0)+8)=1
goto j
}
func Fn7681(m*base.Module,l0 int32)int32{a:=m.M
var s,t,u,v,w,c,x,h,e,f,b,i,y,j,k,l int32
var g,n,o,z,A,p,d,q,r int32
_=s
s=28086491
t=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
u=1
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(u)
v=Fn15263(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[68]))=uint8(t)
c=Fn7682(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto c
}
h= *_i32(a,uint32(c)+12)
if h==0{goto c
}
e=h
f=c
e:b=e
f:i= *_i32(a,uint32(b)+24)
y= *_i32(a,uint32(b)+4)
switch y-1{case 0,3:goto g
default:case 2:goto h
case 13:goto b
}
d:Fn15401(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn15359(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:if i!=0{b=i
goto f
}
d=f
i:if c==d{goto c
}
q= *_i32(a,uint32(d)+24)
r= *_i32(a,uint32(d)+20)
if q==0{d=r
goto i
}
e=q
f=r
goto e
a:return 0
c:return c
g:p= *_i32(a,uint32(b)+12)
if p!=0{e=p
f=b
goto e
}
goto b
h:j= *_i32(a,uint32(b)+40)
k=int32(*_u8(a,uint32(j)))
if k==0{goto d
}
l=k
g=j+1
j:n=l&255-9
if 23<uint32(n){goto b
}
if int32(1)<<(uint(n)%32)&8388627==0{goto b
}
o=int32(*_u8(a,uint32(g)))
if o!=0{l=o
g=g+1
goto j
}
goto d
goto d
}
func Fn7796(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,x,c,y,d,n,i,b,e,z,o,A,j,k,p,q int32
var r,f,s,g,t,B,h,C,u,D,E,v,w,F,G,H int32
var I,J int64
l= *_i32(a,uint32(l0)+28)
if 2<=uint32(l){goto e
}
if l==0{goto c
}
d=l0+48
n=int32(*_u8(a,uint32(l0)+56))
if n==8{goto f
}
v=n
g:if v&255==1{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[69]))
if w==0{goto h
}
G= *_i32(a,uint32(w)+4)
Fn11503(m,4,1,G+20,0,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return
e:Fn11502(m,0,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
y=m.ExcPending
if y==0{return
}
a:return
c: *_i32(a,uint32(l1)+8)=4
J=int64(*(*int32)(unsafe.Add(a,_consts[70])))
*_i64(a,uint32(l1))=J
return
i:I=int64(*_i32(a,uint32(h-24)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=I
return
f:i= *_i32(a,uint32(d))
b= *(*int32)(unsafe.Add(a,_consts[69]))
if b==0{h=i
goto d
}
e= *_i32(a,uint32(i)+16)
if e==b{h=i
goto d
}
z=int32(*_u8(a,uint32(b)+16))
if z&1!=0{goto j
}
r=e
k:f= *_i32(a,uint32(r)+8)
s=base.B2i32(f==b)
if f==b{g=s
goto b
}
if f!=0{r=f
goto k
}
g=s
b:t=g
l:if t==0{goto m
}
B= *_i32(a,uint32(d))
h=B
d:C= *_i32(a,uint32(h-32))
if 0<=C{goto i
}
u=0
Fn11514(m,u,1,9049039,u)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return
m:E=int32(*_u8(a,uint32(l0)+56))
v=E
goto g
j:o= *_i32(a,uint32(e)+312)
if o==0{goto n
}
A= *_i32(a,uint32(e)+328)
j=A
k=o-1
o:p= *_i32(a,uint32(j))
q=base.B2i32(p==b)
if p==b{g=q
goto b
}
if k!=0{j=j+4
k=k-1
goto o
}
g=q
goto b
n:t=0
goto l
h:Fn11503(m,9,1,0,19,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return
}
func Fn7938(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,g,h,i,j,k,l,n,o,p,c,q,r int32
var s,t,u,v,w,x,y,z int32
_=x
d=m.G0
b=d-32
m.G0=b
e= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
f=Fn11538(m,e,8549570,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if f== -1{goto c
}
j= *_i32(a,uint32(b)+20)
if j!=32{goto d
}
n= *_i32(a,uint32(b)+16)
if n!=32{goto e
}
c=Fn11440(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(c)+16)=32
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
r= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(b)+24)
t=Fn36996(m,c+20,r,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto f
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
z=0
*_u8(a,uint32(c)+52)=uint8(z)
b:m.G0=b+32
return
a:return
c:h= *(*int32)(unsafe.Add(a,_consts[11]))
Fn7880(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
d:k= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,k,1,8839749,0)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto b
e:o= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,o,2,8837478,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto b
f:Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[71]))
x=Fn11970(m,w,8647430,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
goto b
}
func Fn7988(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,B,C,D,E,F,G,H,I,J,K,l,d,L,b int32
var n,i,N,e,O,o,p,P,q,r,s,t,f,Q,j,g int32
var u,k,v,w,h,R,x,y,S,T int32
var z int64
A=m.G0
c=A-32
m.G0=c
B= *_i32(a,uint32(l0)+28)
C= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(c)+4)=C
*_i32(a,uint32(c))=c+28
*_i32(a,uint32(c)+8)=c+16
D=Fn11538(m,B,8805101,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto c
}
z= *_i64(a,uint32(c)+16)
if z<=0{goto d
}
J= *_i32(a,uint32(c)+28)
K= *_i32(a,uint32(J))
l=base.I32_wrap_i64(z)
d=Fn11462(m,(l+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
b=K-256
n=d+20
i= *_i32(a,uint32(c)+16)
N=m.G0
e=N-16
m.G0=e
O=int32(*_u8(a,uint32(b+228)))
if O==0{goto e
}
f:if i!=0{goto g
}
h:m.G0=e+16
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
S= *_i32(a,uint32(c)+16)
T=0
*_u8(a,uint32(n+S))=uint8(T)
b:m.G0=c+32
return
a:return
c:F= *(*int32)(unsafe.Add(a,_consts[11]))
Fn7880(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
d:H= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,H,2,9435437,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
e:o=b+224
p= *_i32(a,uint32(o))
switch p-167{case 0:goto i
case 1:goto j
default:r=p
}
k:Fn36923(m,b,b+229,r,1)
a=m.M
s=128
l: *_u8(a,uint32(e)+15)=uint8(s)
t=1
Fn36923(m,b,e+15,167,t)
a=m.M
Fn36922(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(t)
*_i32(a,uint32(b+224))=0
goto f
j:Fn36922(m,b)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto k
i:P=int32(*_u8(a,uint32(b+229)))
s=P^ -128
goto l
g:f=b+224
Q= *_i32(a,uint32(f))
j=Q
g=0
m:if j==168{goto n
}
k=j
o:v=168-k
w=i-g
if uint32(v)<uint32(w){goto p
}
h=w
q:Fn36924(m,b,n+g,k,h)
a=m.M
R= *_i32(a,uint32(f))
x=R+h
*_i32(a,uint32(f))=x
y=g+h
if uint32(y)<uint32(i){j=x
g=y
goto m
}
goto h
n:Fn36922(m,b)
a=m.M
u=0
*_i32(a,uint32(f))=u
k=u
goto o
p:h=v
goto q
}
func Fn7992(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,B,C,D,E,F,G,H,I,J,K,l,d,L,b int32
var n,i,N,e,O,o,p,P,q,r,s,t,f,Q,j,g int32
var u,k,v,w,h,R,x,y,S,T int32
var z int64
A=m.G0
c=A-32
m.G0=c
B= *_i32(a,uint32(l0)+28)
C= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(c)+4)=C
*_i32(a,uint32(c))=c+28
*_i32(a,uint32(c)+8)=c+16
D=Fn11538(m,B,8805101,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto c
}
z= *_i64(a,uint32(c)+16)
if z<=0{goto d
}
J= *_i32(a,uint32(c)+28)
K= *_i32(a,uint32(J))
l=base.I32_wrap_i64(z)
d=Fn11462(m,(l+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
b=K-256
n=d+20
i= *_i32(a,uint32(c)+16)
N=m.G0
e=N-16
m.G0=e
O=int32(*_u8(a,uint32(b+228)))
if O==0{goto e
}
f:if i!=0{goto g
}
h:m.G0=e+16
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
S= *_i32(a,uint32(c)+16)
T=0
*_u8(a,uint32(n+S))=uint8(T)
b:m.G0=c+32
return
a:return
c:F= *(*int32)(unsafe.Add(a,_consts[11]))
Fn7880(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
d:H= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,H,2,9435437,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
e:o=b+224
p= *_i32(a,uint32(o))
switch p-135{case 0:goto i
case 1:goto j
default:r=p
}
k:Fn36923(m,b,b+229,r,1)
a=m.M
s=128
l: *_u8(a,uint32(e)+15)=uint8(s)
t=1
Fn36923(m,b,e+15,135,t)
a=m.M
Fn36922(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(t)
*_i32(a,uint32(b+224))=0
goto f
j:Fn36922(m,b)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto k
i:P=int32(*_u8(a,uint32(b+229)))
s=P^ -128
goto l
g:f=b+224
Q= *_i32(a,uint32(f))
j=Q
g=0
m:if j==136{goto n
}
k=j
o:v=136-k
w=i-g
if uint32(v)<uint32(w){goto p
}
h=w
q:Fn36924(m,b,n+g,k,h)
a=m.M
R= *_i32(a,uint32(f))
x=R+h
*_i32(a,uint32(f))=x
y=g+h
if uint32(y)<uint32(i){j=x
g=y
goto m
}
goto h
n:Fn36922(m,b)
a=m.M
u=0
*_i32(a,uint32(f))=u
k=u
goto o
p:h=v
goto q
}
func Fn7996(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,B,C,D,E,F,G,H,I,J,K,l,d,L,b int32
var n,i,N,e,O,o,p,P,q,r,s,t,f,Q,j,g int32
var u,k,v,w,h,R,x,y,S,T int32
var z int64
A=m.G0
c=A-32
m.G0=c
B= *_i32(a,uint32(l0)+28)
C= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(c)+4)=C
*_i32(a,uint32(c))=c+28
*_i32(a,uint32(c)+8)=c+16
D=Fn11538(m,B,8805101,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto c
}
z= *_i64(a,uint32(c)+16)
if z<=0{goto d
}
J= *_i32(a,uint32(c)+28)
K= *_i32(a,uint32(J))
l=base.I32_wrap_i64(z)
d=Fn11462(m,(l+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
b=K-256
n=d+20
i= *_i32(a,uint32(c)+16)
N=m.G0
e=N-16
m.G0=e
O=int32(*_u8(a,uint32(b+228)))
if O==0{goto e
}
f:if i!=0{goto g
}
h:m.G0=e+16
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
S= *_i32(a,uint32(c)+16)
T=0
*_u8(a,uint32(n+S))=uint8(T)
b:m.G0=c+32
return
a:return
c:F= *(*int32)(unsafe.Add(a,_consts[11]))
Fn7880(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
d:H= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,H,2,9435437,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
e:o=b+224
p= *_i32(a,uint32(o))
switch p-167{case 0:goto i
case 1:goto j
default:r=p
}
k:Fn36923(m,b,b+229,r,1)
a=m.M
s=128
l: *_u8(a,uint32(e)+15)=uint8(s)
t=1
Fn36923(m,b,e+15,167,t)
a=m.M
Fn36925(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(t)
*_i32(a,uint32(b+224))=0
goto f
j:Fn36925(m,b)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto k
i:P=int32(*_u8(a,uint32(b+229)))
s=P^ -128
goto l
g:f=b+224
Q= *_i32(a,uint32(f))
j=Q
g=0
m:if j==168{goto n
}
k=j
o:v=168-k
w=i-g
if uint32(v)<uint32(w){goto p
}
h=w
q:Fn36924(m,b,n+g,k,h)
a=m.M
R= *_i32(a,uint32(f))
x=R+h
*_i32(a,uint32(f))=x
y=g+h
if uint32(y)<uint32(i){j=x
g=y
goto m
}
goto h
n:Fn36925(m,b)
a=m.M
u=0
*_i32(a,uint32(f))=u
k=u
goto o
p:h=v
goto q
}
func Fn8000(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,c,B,C,D,E,F,G,H,I,J,K,l,d,L,b int32
var n,i,N,e,O,o,p,P,q,r,s,t,f,Q,j,g int32
var u,k,v,w,h,R,x,y,S,T int32
var z int64
A=m.G0
c=A-32
m.G0=c
B= *_i32(a,uint32(l0)+28)
C= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(c)+4)=C
*_i32(a,uint32(c))=c+28
*_i32(a,uint32(c)+8)=c+16
D=Fn11538(m,B,8805101,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto c
}
z= *_i64(a,uint32(c)+16)
if z<=0{goto d
}
J= *_i32(a,uint32(c)+28)
K= *_i32(a,uint32(J))
l=base.I32_wrap_i64(z)
d=Fn11462(m,(l+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(d)+16)=l
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
b=K-256
n=d+20
i= *_i32(a,uint32(c)+16)
N=m.G0
e=N-16
m.G0=e
O=int32(*_u8(a,uint32(b+228)))
if O==0{goto e
}
f:if i!=0{goto g
}
h:m.G0=e+16
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
S= *_i32(a,uint32(c)+16)
T=0
*_u8(a,uint32(n+S))=uint8(T)
b:m.G0=c+32
return
a:return
c:F= *(*int32)(unsafe.Add(a,_consts[11]))
Fn7880(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
d:H= *(*int32)(unsafe.Add(a,_consts[71]))
Fn11514(m,H,2,9435437,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
e:o=b+224
p= *_i32(a,uint32(o))
switch p-135{case 0:goto i
case 1:goto j
default:r=p
}
k:Fn36923(m,b,b+229,r,1)
a=m.M
s=128
l: *_u8(a,uint32(e)+15)=uint8(s)
t=1
Fn36923(m,b,e+15,135,t)
a=m.M
Fn36925(m,b)
a=m.M
*_u8(a,uint32(b+228))=uint8(t)
*_i32(a,uint32(b+224))=0
goto f
j:Fn36925(m,b)
a=m.M
q=0
*_i32(a,uint32(o))=q
r=q
goto k
i:P=int32(*_u8(a,uint32(b+229)))
s=P^ -128
goto l
g:f=b+224
Q= *_i32(a,uint32(f))
j=Q
g=0
m:if j==136{goto n
}
k=j
o:v=136-k
w=i-g
if uint32(v)<uint32(w){goto p
}
h=w
q:Fn36924(m,b,n+g,k,h)
a=m.M
R= *_i32(a,uint32(f))
x=R+h
*_i32(a,uint32(f))=x
y=g+h
if uint32(y)<uint32(i){j=x
g=y
goto m
}
goto h
n:Fn36925(m,b)
a=m.M
u=0
*_i32(a,uint32(f))=u
k=u
goto o
p:h=v
goto q
}
func Fn8018(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,d,h,e,f,i,j,k,l,n,c int32
var o,p,q,r,s,t,u int64
_=i
g=m.G0
b=g-48
m.G0=b
*_i64(a,uint32(b)+40)=0
*_i64(a,uint32(b)+32)=1
*_i64(a,uint32(b)+24)=65536
*_i64(a,uint32(b)+16)=4
d= -1
if l1==0{c=d
goto b
}
h= *_i32(a,uint32(l1)+16)
if uint32(h)<11{c=d
goto b
}
o= *_i64(a,uint32(l1)+20)
e=l1+28
p=int64(*_u8(a,uint32(e)))
if o^7580242547573940516|(p^36)==0{goto c
}
q= *_i64(a,uint32(l1)+20)
r=int64(*_u16(a,uint32(e)))
if q^7580242547573940516|(r^9316)!=0{c=d
goto b
}
f=30
d: *_i32(a,uint32(b)+12)=b+32
*_i32(a,uint32(b)+8)=b+16
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+40
i=Fn37960(m,l1+f,9010657,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
s= *_i64(a,uint32(b)+24)
Fn11550(m,l0,8455635,11,s)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
t= *_i64(a,uint32(b)+16)
Fn11550(m,l0,8455745,9,t)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
u= *_i64(a,uint32(b)+32)
Fn11550(m,l0,8600508,7,u)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
b:m.G0=b+48
return c
c:f=29
goto d
a:return 0
}
func Fn8158(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,b,e,f,o,p,g,d,c,h,q,i,r,j,s int32
var t,u,v,k,w int32
var x int64
_=o
l= *_i32(a,uint32(l0)+28)
if l!=0{goto f
}
b= *_i32(a,uint32(l0)+16)
x= *_i64(a,uint32(b-4144))
*_i64(a,uint32(b-4120))=0
e=b-4128
f= *_i32(a,uint32(e))
if f!=0{goto g
}
h:g=b-4152
d=b-4100
d:c= *_i32(a,uint32(g))
if c!=0{goto i
}
j:j= *_i32(a,uint32(e))
if j!=0{goto k
}
e:u=0
*_u8(a,uint32(d))=uint8(u)
l:if x&4096==0{goto a
}
v=int32(*_u8(a,uint32(d)))
if v!=46{goto a
}
k=int32(*_u8(a,uint32(b-4099)))
if k==0{goto d
}
if k!=46{goto a
}
w=int32(*_u8(a,uint32(b-4098)))
if w==0{goto d
}
a:return
f:Fn11501(m)
a=m.M
n=m.ExcPending
if n==0{return
}
b:return
g:o=Fn11225(m,f,0,0)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto h
i:h= *_i32(a,uint32(c)+4)
if h&64!=0{goto c
}
q= *_i32(a,uint32(c))
i=q-1
*_i32(a,uint32(c))=i
if i!=0{goto c
}
if h&128!=0{goto m
}
Fn11415(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c: *_i32(a,uint32(g))=0
goto j
m:Fn38023(m,c)
a=m.M
goto c
k:s=Fn11240(m,j,d)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s!=0{goto l
}
goto e
goto e
}
func Fn8269(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,c,g,p,h,q,r,s,t,u,v,i int32
var d,e,w,j,x int32
var y,z,f,A int64
_=u
k=m.G0
b=k-16
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
n=Fn11538(m,l,8391991,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n== -1{goto c
}
c= *_i32(a,uint32(b)+12)
if c==0{goto d
}
h= *_i32(a,uint32(l0)+16)
q=int32(*_u8(a,uint32(c)+8))
if q==4{goto e
}
z=Fn8268(m,c)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[11]))
if s!=0{goto a
}
f=z
f:A= *_i64(a,uint32(h-32))
if uint64(A)<=uint64(f){goto g
}
i= *_i32(a,uint32(h-24))
if i==0{goto a
}
d=i+base.I32_wrap_i64(f)<<4
e= *_i32(a,uint32(d))
w= *_i32(a,uint32(d)+4)
j= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1)+4)=w
*_i32(a,uint32(l1))=e
if j&65280==0{goto c
}
x= *_i32(a,uint32(e))
*_i32(a,uint32(e))=x+1
c:m.G0=b+16
return
b:return
a: *_i32(a,uint32(l1)+8)=1
goto c
d:g=0
Fn13876(m,g,8423851,g)
a=m.M
p=m.ExcPending
if p!=0{goto b
}
goto a
e:y= *_i64(a,uint32(c))
f=y
goto f
g:t= *(*int32)(unsafe.Add(a,_consts[76]))
u=Fn11970(m,t,8961318,0)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
goto a
}
func Fn8367(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,t,g,h,i,u,v,j,w,x,c,y,k int32
var l,z,e,n,A,B,b,C,D,E,F,f,d,G,o,H int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+28)
if s!=0{goto e
}
g= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(g-88))
if h==0{goto f
}
v= *_i32(a,uint32(g-84))
j= *_i32(a,uint32(h+v*40))
w= *_i32(a,uint32(j)+64)
x= *_i32(a,uint32(w)+8)
c=m.T0[x].(func(*base.Module,int32)int32)(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c!=0{goto g
}
h: *_i32(a,uint32(l1)+8)=1
b:H=m.G0
m.G0=H+32
return
d:base.Wasm_trap_unreachable()
for{}
e:Fn11501(m)
a=m.M
t=m.ExcPending
if t==0{goto b
}
a:return
f:i=0
Fn13876(m,i,9057933,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
c: *_i32(a,uint32(l1))=d
G= *_i32(a,uint32(d)+4)
if G&64!=0{goto i
}
o=262
j: *_i32(a,uint32(l1)+8)=o
goto b
g:k=int32(*_u8(a,uint32(c)+8))
if k==10{goto k
}
e=c
n=k
l:switch n&255-6{case 0:goto m
case 1:goto n
default:}
E=Fn13655(m,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=E
o:if f!=0{d=f
goto c
}
goto h
m:b= *_i32(a,uint32(e))
C=int32(*_u8(a,uint32(b)+4))
if C&64!=0{d=b
goto c
}
D= *_i32(a,uint32(b))
*_i32(a,uint32(b))=D+1
d=b
goto c
n:A= *(*int32)(unsafe.Add(a,_consts[77]))
B= *_i32(a,uint32(A)+208)
f=B
goto o
k:l= *_i32(a,uint32(c))
z=int32(*_u8(a,uint32(l)+16))
e=l+8
n=z
goto l
i:o=6
goto j
}
func Fn8420(m*base.Module,l0 int32,l1 int32){a:=m.M
var ac,c,ad,ae,af,g,ag,D,ah,ai,aj,ak,al,am,an,d int32
var b,o,h,ao,p,q,f,E,r,F,G,H,s,ap,I,J int32
var K,aq,e,L,ar,as,N,at,O,au,P,Q,i,av,R,t int32
var u,v,aw,S,w,T,j,k,U,ax,ay,V,x,W,y,z int32
var X,Y int32
var Z,A,aa,B,l,n,az,aA,ab,aB,aC,C,aD int64
_,_=am,aB
ac=m.G0
c=ac-32
m.G0=c
ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+16)=c+20
ae=Fn11538(m,ad,9223099,c+16)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
if ae== -1{goto d
}
g= *_i32(a,uint32(l0)+16)
ag= *_i32(a,uint32(g-56))
if ag== -1{goto k
}
ai=int32(*_u8(a,uint32(g-47)))
if ai&1==0{goto l
}
d= *_i32(a,uint32(g-16))
b= *_i32(a,uint32(c)+20)
o=int32(*_i8(a,uint32(b)+20))
if 57<o{goto b
}
h= *_i32(a,uint32(b)+16)
if o<=47{goto m
}
n:p=b+20
q=c+24
f=0
E=int32(*_u8(a,uint32(p)))
r=base.B2i32(E==45)
F=p+r
Z=int64(*_i8(a,uint32(F)))
if base.B2i32(1<uint32(h))&base.B2i32(Z==48)!=0{e=f
goto a
}
if 19<h-r{e=f
goto a
}
A=Z-48
*_i64(a,uint32(q))=A
if E==45{goto o
}
G=1
p:if h!=G{goto q
}
l=A
r:aq=int32(*_u8(a,uint32(p)))
if aq==45{goto s
}
if l<0{e=f
goto a
}
t:e=1
a:if e==0{goto b
}
n= *_i64(a,uint32(c)+24)
L=0
ar=int32(*_u8(a,uint32(d)+8))
if ar&4!=0{goto u
}
O= *_i32(a,uint32(d)+16)
au= *_i32(a,uint32(d)+12)
P= *_i32(a,uint32(O+(au|base.I32_wrap_i64(n))<<2))
if P== -1{t=L
goto e
}
Q=P
v:i=Q+O
aA= *_i64(a,uint32(i)+16)
if aA!=n{goto g
}
av= *_i32(a,uint32(i)+24)
if av!=0{goto g
}
u=i
h:X=u
w:if X!=0{goto x
}
Y=2
y: *_i32(a,uint32(l1)+8)=Y
d:m.G0=c+32
return
c:return
k:D=0
Fn13876(m,D,9057933,D)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
goto d
l:aj= *_i32(a,uint32(g)+16)
ak= *_i32(a,uint32(aj)+4)
*_i32(a,uint32(c))=ak
al= *(*int32)(unsafe.Add(a,_consts[53]))
am=Fn11991(m,al,0,9516328,c)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
goto d
b:ab= *_i64(a,uint32(b)+8)
if ab==0{goto z
}
C=ab
A:v= *_i32(a,uint32(d)+16)
aw= *_i32(a,uint32(d)+12)
S= *_i32(a,uint32(v+(aw|base.I32_wrap_i64(C))<<2))
if S== -1{goto B
}
w=S+v
T= *_i32(a,uint32(w)+24)
if T==b{y=w
goto i
}
j=w
k=T
C:aD= *_i64(a,uint32(j)+16)
if aD!=C{goto f
}
if k==0{goto f
}
U= *_i32(a,uint32(k)+16)
ax= *_i32(a,uint32(b)+16)
if U!=ax{goto f
}
ay=Fn37983(m,k+20,b+20,U)
a=m.M
if ay==0{y=j
goto i
}
f:V= *_i32(a,uint32(j)+12)
if V== -1{goto D
}
x=V+v
W= *_i32(a,uint32(x)+24)
if W!=b{j=x
k=W
goto C
}
y=x
i:z=y
j:X=z
goto w
m:if o!=45{goto b
}
ao=int32(*_u8(a,uint32(b)+21))
if uint32((ao-58)&255)<246{goto b
}
goto n
o:G=2
goto p
q:H=r^ -1+h
aa=A
s=F+1
E:ap=int32(*_u8(a,uint32(s)))
I=ap-48
if 9<uint32(I&255){e=f
goto a
}
B=aa*10+base.I64_extend_i32_u(I)&255
*_i64(a,uint32(q))=B
J=1
K=H-J
if K!=0{H=K
aa=B
s=s+J
goto E
}
l=B
goto r
s:if l-1<0{e=f
goto a
}
*_i64(a,uint32(q))=0-l
goto t
e:u=t
goto h
u:az=int64(*_u32(a,uint32(d)+20))
if uint64(n)<uint64(az){goto F
}
G:u=0
goto h
F:as= *_i32(a,uint32(d)+16)
N=as+base.I32_wrap_i64(n)<<4
at=int32(*_u8(a,uint32(N)+8))
if at!=0{t=N
goto e
}
goto G
H:t=L
goto e
g:R= *_i32(a,uint32(i)+12)
if R!= -1{Q=R
goto v
}
goto H
z:aB=Fn13772(m,b)
a=m.M
aC= *_i64(a,uint32(b)+8)
C=aC
goto A
B:z=0
goto j
D:z=0
goto j
x:Y=3
goto y
}
func Fn8670(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,f,n,c,o,p,q,r,g,s,t,d,h,i int32
var u,v,e,w,x,j int32
var y,z,A,B,C,D int64
k=m.G0
b=k-128
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+56)=0
if l!=2{goto c
}
p=int32(*_u8(a,uint32(l0)+56))
if p!=7{goto d
}
r= *_i32(a,uint32(l0)+48)
g=l0- -64
s=Fn11608(m,g,b+80,b+60,b+56)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto e
}
Fn11603(m,b+60)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
y= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+8)=y
z= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+16)=z
A= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+24)=A
B= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+32)=B
C= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+40)=C
D= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+48)=D
e=0
w=Fn8668(m,r,b+8,b+60,e,e,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==1{goto f
}
j=2
g: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+128
return
c:f=2
Fn11502(m,f,f)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
d:Fn11503(m,9,1,0,6,l0+48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:d= *_i32(a,uint32(b)+56)
if d!=0{goto h
}
h=9
i:if d!=0{goto j
}
i=12
k:Fn11503(m,h,2,d,i,g)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
h:h=2
goto i
j:i=0
goto k
f:j=3
goto g
}
func Fn8671(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,e,n,c,o,p,q,r,f,s,t,d,g,h int32
var u,v,i,w,x,j int32
var y,z,A,B,C,D int64
k=m.G0
b=k-128
m.G0=b
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+56)=0
if l!=2{goto c
}
p=int32(*_u8(a,uint32(l0)+56))
if p!=7{goto d
}
r= *_i32(a,uint32(l0)+48)
f=l0- -64
s=Fn11608(m,f,b+80,b+60,b+56)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto e
}
Fn11603(m,b+60)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
y= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+8)=y
z= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+16)=z
A= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+24)=A
B= *_i64(a,uint32(b)+104)
*_i64(a,uint32(b)+32)=B
C= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+40)=C
D= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+48)=D
i=0
w=Fn8668(m,r,b+8,b+60,i,i,1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto f
}
j=3
g: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+128
return
c:e=2
Fn11502(m,e,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
c=0
Fn11503(m,1,c,c,c,c)
a=m.M
o=m.ExcPending
if o==0{goto b
}
a:return
d:Fn11503(m,9,1,0,6,l0+48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto b
e:d= *_i32(a,uint32(b)+56)
if d!=0{goto h
}
g=9
i:if d!=0{goto j
}
h=12
k:Fn11503(m,g,2,d,h,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
h:g=2
goto i
j:h=0
goto k
f:j=2
goto g
}
func Fn8960(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,y,b,g,h,z,c,A,B,i,j,C,k,d,D,l int32
var E,F,n,o,p,q,r,s,t,G,u,v,H,I,w int32
var x,J,e int64
f=0
y=m.G0
b=y-16
m.G0=b
*_i64(a,uint32(b)+8)=11
g= *_i32(a,uint32(l0)+28)
if uint32(g-3)<=4294967293{goto d
}
c=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==6{goto e
}
i=1
j=Fn11520(m,c,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if j!=0{k=j
goto c
}
n=c
o=i
p=4
f:q=9
r=p
s=n
t=o
g:Fn11503(m,q,t,0,r,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
h:m.G0=b+16
return
b:u=0
v=Fn8952(m,k,u,base.I32_wrap_i64(e),u)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1))=v
I= *_i32(a,uint32(v)+4)
if I&64!=0{goto i
}
w=262
j: *_i32(a,uint32(l1)+8)=w
goto h
k:J= *_i64(a,uint32(b)+8)
e=J
goto b
d:h=1
Fn11502(m,h,2)
a=m.M
z=m.ExcPending
if z==0{q=h
r=0
s=f
t=f
goto g
}
a:return
c:if g==1{goto l
}
d=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D==4{goto m
}
l=2
E=Fn11526(m,d,b+8,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto k
}
n=d
o=l
p=0
goto f
e:B= *_i32(a,uint32(c))
k=B
goto c
l:e=11
goto b
m:x= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=x
e=x
goto b
i:w=6
goto j
}
func Fn9121(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,c,i,u,j,v,f,w,k,x,y,l,n,o,p,z int32
var d,b,A,B,g,q,C int32
var r,D,e,h,s int64
t=m.G0
c=t-16
m.G0=c
i=1
u= *_i32(a,uint32(l0)+28)
if u!=i{goto c
}
f=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w==4{goto d
}
k=1
x=Fn11526(m,f,c+8,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto e
}
l=k
n=f
o=9
f:p=0
Fn11503(m,o,l,p,p,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g:m.G0=c+16
return
b:if e==0{goto h
}
d=64-base.I32_wrap_i64(base.I64_clz(e))
i:b=Fn11462(m,(d+28)&248)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
B=0
*_u8(a,uint32(d+b)+20)=uint8(B)
g=d+19
h=e
j:q=1
C=int32(*_u8(a,uint32(base.I32_wrap_i64(h)&q)+uint32(_consts[78])))
*_u8(a,uint32(g+b))=uint8(C)
s=int64(uint64(h)>>1)
if s!=0{g=g-q
h=s
goto j
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
goto g
e:D= *_i64(a,uint32(c)+8)
e=D
goto b
c:j=1
Fn11502(m,j,j)
a=m.M
v=m.ExcPending
if v==0{l=0
n=0
o=i
goto f
}
a:return
d:r= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=r
e=r
goto b
h:d=1
goto i
}
func Fn9123(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,i,t,j,u,f,v,k,w,x,l,n,o,p,y int32
var d,b,z,A,g,B int32
var q,C,e,h,r int64
s=m.G0
c=s-16
m.G0=c
i=1
t= *_i32(a,uint32(l0)+28)
if t!=i{goto c
}
f=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto d
}
k=1
w=Fn11526(m,f,c+8,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto e
}
l=k
n=f
o=9
f:p=0
Fn11503(m,o,l,p,p,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g:m.G0=c+16
return
b:if e==0{goto h
}
d=int32(uint32(67-base.I32_wrap_i64(base.I64_clz(e)))>>2)
i:b=Fn11462(m,(d+28)&56)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
A=0
*_u8(a,uint32(d+b)+20)=uint8(A)
g=d+19
h=e
j:B=int32(*_u8(a,uint32(base.I32_wrap_i64(h)&15)+uint32(_consts[78])))
*_u8(a,uint32(g+b))=uint8(B)
r=int64(uint64(h)>>4)
if r!=0{g=g-1
h=r
goto j
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
goto g
e:C= *_i64(a,uint32(c)+8)
e=C
goto b
c:j=1
Fn11502(m,j,j)
a=m.M
u=m.ExcPending
if u==0{l=0
n=0
o=i
goto f
}
a:return
d:q= *_i64(a,uint32(f))
*_i64(a,uint32(c)+8)=q
e=q
goto b
h:d=1
goto i
}
func Fn9166(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,h,e,f,i,j,k,l,n int32
var c,o,p,q,r,s,d,t,u int64
_=i
g=m.G0
b=g-48
m.G0=b
*_i64(a,uint32(b)+40)=0
c=65536
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=1
if l1==0{d=c
goto b
}
h= *_i32(a,uint32(l1)+16)
if uint32(h)<11{d=c
goto b
}
o= *_i64(a,uint32(l1)+20)
e=l1+28
p=int64(*_u8(a,uint32(e)))
if o^7580242547573940516|(p^36)==0{goto c
}
q= *_i64(a,uint32(l1)+20)
r=int64(*_u16(a,uint32(e)))
if q^7580242547573940516|(r^9316)!=0{d=c
goto b
}
f=30
d: *_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+40
i=Fn37960(m,l1+f,9010657,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
s= *_i64(a,uint32(b)+32)
d=s
b:Fn11550(m,l0,8455635,11,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
t= *_i64(a,uint32(b)+24)
Fn11550(m,l0,8455745,9,t)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
u= *_i64(a,uint32(b)+16)
Fn11550(m,l0,8600508,7,u)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
m.G0=b+48
return 0
c:f=29
goto d
a:return 0
}
func Fn9531(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,o,b,p,q,r,g,h,s,t,u,v,e,w,x,y int32
var i,z,j,k,c,A,d,B,l,C,D int32
var n int64
f=0
o=m.G0
b=o-32
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[79]))
*_i32(a,uint32(b)+4)=r
g=8
*_i32(a,uint32(b))=b+g
if q==g{goto b
}
h=f
c:s=Fn11539(m,p,h,9242667,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto d
}
e:m.G0=b+32
return
b:h=l0+16
goto c
a:return
d:u= *_i32(a,uint32(b)+8)
v= *_i32(a,uint32(u))
e=b+12
n=0
*_i64(a,uint32(e)+12)=n
*_i64(a,uint32(e)+4)=n
*_i32(a,uint32(e))=27832196
w= *_i32(a,uint32(v-4))
x= *_i32(a,uint32(w))
Fn14757(m,x,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i= *_i32(a,uint32(b)+20)
if i!=0{goto f
}
c=f
g:A= *_i32(a,uint32(b)+16)
d=Fn11462(m,(c+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
if c!=0{goto h
}
i: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
C=0
*_u8(a,uint32(c+l))=uint8(C)
Fn14434(m,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto e
f:z= *_i32(a,uint32(b)+16)
j=0
*_u8(a,uint32(z+i-1))=uint8(j)
k= *_i32(a,uint32(b)+20)
c=k-base.B2i32(k!=j)
goto g
h:base.MemoryCopy(m,l,A,c)
goto i
}
func Fn9631(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,i,j,b,k,l,c,n,e,o,p,d,q,r,s,t int32
var u,v,w,x,y,f,z,A,g,B,C,D,E,F,G,H int32
var I int32
_,_,_=w,E,H
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-48
m.G0=b
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
c= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(c-4))
e=0
o= *_i32(a,uint32(c-8))
p= *_i32(a,uint32(o)+12)
d=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,n,e,e)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if d==0{goto e
}
*_i32(a,uint32(b)+32)=d
y= *_i32(a,uint32(d)+4)
if y&64!=0{goto f
}
f=262
g: *_i32(a,uint32(b)+40)=f
z=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=z
g=Fn13254(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=g
Fn13292(m,g,8814545,3,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l1))
E=Fn13301(m,D,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+24)=7
*_i32(a,uint32(b)+16)=23707240
G= *_i32(a,uint32(l1))
H=Fn13301(m,G,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=b+48
return
c:base.Wasm_trap_unreachable()
for{}
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
e:r= *(*int32)(unsafe.Add(a,_consts[80]))
if r!=0{goto h
}
t= *_i32(a,uint32(c)+16)
u= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b))=u
v= *(*int32)(unsafe.Add(a,_consts[81]))
w=Fn11991(m,v,0,8850072,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
h:Fn11491(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:f=6
goto g
}
func Fn9799(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,o,p,h,i,e,q,r,s,t,u,f,b,v,j,g int32
var w,c,x,y,z,k,A,l,B,C,D,E,d int32
n=m.G0
o=m.G4
if n-o<65536{goto g
}
p=m.G0
h=p-96
m.G0=h
i=2
if l0==0{d=i
goto a
}
if l1==0{d=i
goto a
}
if l2==0{goto h
}
e=0
if l2==e{f=e
goto b
}
q= *_i32(a,uint32(l2))
if q==0{f=e
goto b
}
r= *_i32(a,uint32(l2)+4)
if r==0{f=e
goto b
}
s= *_i32(a,uint32(l2)+8)
if s==0{f=e
goto b
}
t= *_i32(a,uint32(l2)+12)
if t==0{f=e
goto b
}
u= *_i32(a,uint32(l2)+16)
f=base.B2i32(u!=0)
b:if f==1{b=l2
goto d
}
d=10
a:m.G0=h+96
return d
g:base.Wasm_trap_unreachable()
for{}
d:if uint32(l1)<=uint32(l0){goto e
}
v=int32(*_u8(a,uint32(l0)))
if v|32==118{goto e
}
d=1
goto a
h:b=27826728
goto d
e:j=3
g=l1-l0
if 4294967290<uint32(g){d=j
goto a
}
w= *_i32(a,uint32(b))
c=m.T0[w].(func(*base.Module,int32,int32)int32)(m,b,g+5)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if c==0{d=j
goto a
}
y=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
*_u8(a,uint32(c)+2)=uint8(y)
z=int32(*(*uint16)(unsafe.Add(a,_consts[83])))
*_u16(a,uint32(c))=uint16(z)
k=c+3
if g!=0{goto i
}
j:A=93
*_u16(a,uint32(g+k))=uint16(A)
l=Fn9781(m,h+12,c,g+c+4,b)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if l==0{goto k
}
f:D= *_i32(a,uint32(b)+16)
m.T0[D].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
E=m.ExcPending
if E==0{d=l
goto a
}
c:return 0
i:base.MemoryCopy(m,k,l0,g)
goto j
k:Fn9780(m,h+12,b)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
goto f
goto f
}
func Fn9888(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,f,A,n,o,p,B,C,D,E,F,G,b,c,q,r int32
var s,d,e,t,H,I,J,u,K,g,h,i,v,w,x,j int32
var y,k,L,N,z int32
if l1!=0{goto d
}
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l0)+12)
G=base.I32_rem_u_s(int32(-1237862857),F)
b=0
c=0
q=E+G<<2
e:r= *_i32(a,uint32(q))
s= *_i32(a,uint32(r))
if s==0{goto b
}
d=s
f:e= *_i32(a,uint32(d))
t= *_i32(a,uint32(e)+12)
if l1==0{goto g
}
if t==1{goto a
}
I= *_i32(a,uint32(e)+8)
if b!=I{goto a
}
J=int32(*_u8(a,uint32(c)))
u= *_i32(a,uint32(e)+4)
K=int32(*_u8(a,uint32(u)))
if J!=K{goto a
}
g=0
if b==g{k=g
goto c
}
h=c
i=u
v=b
h:w=int32(*_u8(a,uint32(h)))
x=int32(*_u8(a,uint32(i)))
if w==x{goto i
}
k=w-x
c:if k!=0{goto a
}
j:Fn9924(m,r,d,l0)
a=m.M
L=m.ExcPending
if L!=0{goto k
}
N= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=N-1
b:return
d:if l2==0{goto l
}
l=5381
f=l1
m:A=int32(*_i8(a,uint32(f)))
n=A^l*33
o=f+1
if uint32(o)<uint32(l1+l2){l=n
f=o
goto m
}
p=n
n:B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+12)
D=base.I32_rem_u_s(p,C)
b=l2
c=l1
q=B+D<<2
goto e
l:p=5381
goto n
a:z= *_i32(a,uint32(d)+8)
if z!=0{d=z
goto f
}
goto b
g:if t==0{goto a
}
H= *_i32(a,uint32(e)+4)
if H==c{goto j
}
goto a
i:j=1
y=v-j
if y!=0{h=h+j
i=i+j
v=y
goto h
}
k=g
goto c
k:return
}
func Fn9889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,e,B,p,q,r,C,D,E,F,G,H,c,d,s,f int32
var I,t,g,b,u,J,K,L,v,N,h,i,j,w,x,y int32
var k,z,l,O,A,n int32
if l1!=0{goto d
}
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+12)
H=base.I32_rem_u_s(int32(-1237862857),G)
c=0
d=0
s=F+H<<2
e:f=0
I= *_i32(a,uint32(s))
t= *_i32(a,uint32(I))
if t==f{n=f
goto b
}
g=t
f:b= *_i32(a,uint32(g))
u= *_i32(a,uint32(b)+12)
if l1==0{goto g
}
if u==1{goto a
}
K= *_i32(a,uint32(b)+8)
if c!=K{goto a
}
L=int32(*_u8(a,uint32(d)))
v= *_i32(a,uint32(b)+4)
N=int32(*_u8(a,uint32(v)))
if L!=N{goto a
}
h=0
if c==h{l=h
goto c
}
i=d
j=v
w=c
h:x=int32(*_u8(a,uint32(i)))
y=int32(*_u8(a,uint32(j)))
if x==y{goto i
}
l=x-y
c:if l!=0{goto a
}
j:O= *_i32(a,uint32(b))
*_i32(a,uint32(l3))=O
n=1
b:return n
d:if l2==0{goto k
}
o=5381
e=l1
l:B=int32(*_i8(a,uint32(e)))
p=B^o*33
q=e+1
if uint32(q)<uint32(l1+l2){o=p
e=q
goto l
}
r=p
m:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+12)
E=base.I32_rem_u_s(r,D)
c=l2
d=l1
s=C+E<<2
goto e
k:r=5381
goto m
n:n=f
goto b
a:A= *_i32(a,uint32(g)+8)
if A!=0{g=A
goto f
}
goto n
g:if u==0{goto a
}
J= *_i32(a,uint32(b)+4)
if J==d{goto j
}
goto a
i:k=1
z=w-k
if z!=0{i=i+k
j=j+k
w=z
goto h
}
l=h
goto c
}
func Fn9969(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,c,b,w,h,n,o,x,y,z,e,A,d,p,q,i int32
var B,j,C,k,l,f,r,D,s,E,F,g,G,t,u int32
_=x
v=m.G0
c=v-16
m.G0=c
b=Fn11462(m,(l1+27)&-8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=l1-1
*_i32(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
n=b+20
if h!=0{goto d
}
e:o=0
*_u8(a,uint32(n+h))=uint8(o)
x=Fn11837(m,b,c+12,c+8,c+4)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(c)+8)
e= *_i32(a,uint32(c)+4)
A=0
d=Fn38022(m,20)
a=m.M
*_u8(a,uint32(d)+16)=uint8(A)
p=1
*_i32(a,uint32(d)+12)=p
q=e+p
*_i32(a,uint32(d)+4)=q
*_i32(a,uint32(d))=e
i=Fn38022(m,q)
a=m.M
*_i32(a,uint32(d)+8)=i
if e!=0{goto f
}
g:B=0
*_u8(a,uint32(e+i))=uint8(B)
j= *_i32(a,uint32(c)+12)
if j!=0{goto h
}
f=o
i: *_i32(a,uint32(l3))=f
r= *_i32(a,uint32(b)+4)
if r&64!=0{g=f
goto b
}
D= *_i32(a,uint32(b))
s=D-1
*_i32(a,uint32(b))=s
if s!=0{g=f
goto b
}
if r&128!=0{goto j
}
Fn11415(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l3))
g=F
b:if g!=0{goto k
}
u=9114399
l: *_i32(a,uint32(l2))=u
m.G0=c+16
return d
a:return 0
d:base.MemoryCopy(m,n,l0,h)
goto e
f:base.MemoryCopy(m,i,z,e)
goto g
h:C=Fn37997(m,j)
a=m.M
k=C+1
l=Fn38022(m,k)
a=m.M
if l==0{goto c
}
if k==0{goto c
}
base.MemoryCopy(m,l,j,k)
c:f=l
goto i
j:Fn38023(m,b)
a=m.M
g=f
goto b
k:G=int32(*_u8(a,uint32(g)))
if G==42{goto m
}
t=8891405
n:u=t
goto l
m:t=9037322
goto n
}
func Fn9971(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var as,b,c,r,s,at,au,V,d,av,W,X,t,u,aw,ax int32
var ay,az,e,v,w,aA,aB,Y,f,aC,Z,aa,x,y,aD,aE int32
var aF,aG,aH,ab,aI,g,z,A,aJ,aK,ac,h,aL,ad,ae,B int32
var C,aM,aN,aO,aP,af,aQ,i,D,E,aR,aS,ag,j,aT,ah int32
var ai,F,G,aU,aV,aW,aX,aY,H,aZ,a0,a1,a2,k,I,J int32
var a3,a4,aj,l,a5,ak,al,K,L,a6,a7,a8,a9,n,N,O int32
var ba,bb,am,o,bc,an,ao,P,Q,bd,be,bf,bg,p,R,S int32
var bh,bi,ap,q,bj,aq,ar,T,U,bk,bl,bm,bn int32
as=m.G0
b=as-32
m.G0=b
if l2!=0{goto r
}
e=1
v= *_i32(a,uint32(l0)+4)
if v==0{goto a
}
w= *_i32(a,uint32(l0))
if w==0{goto a
}
if uint32(v-1)<uint32(e+w){goto a
}
aA= *_i32(a,uint32(l0)+8)
x=aA
y=w
h:base.MemoryCopy(m,x+y,int32(9560759),e)
aD= *_i32(a,uint32(l0)+8)
aE= *_i32(a,uint32(l0))
aF=0
*_u8(a,uint32(aD+aE+e))=uint8(aF)
aG= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aG+e
s:aH=int32(*_u8(a,uint32(l1)+8))
switch aH{case 0,1,2,3,4,5,12:goto t
case 6:goto u
case 7:goto v
default:}
aY= *_i32(a,uint32(l1))
H=aY
i:aZ= *_i32(a,uint32(H))
*_i32(a,uint32(b)+16)=aZ
Fn9948(m,l0,9092201,b+16)
a=m.M
a0=m.ExcPending
if a0!=0{goto j
}
k:a1=int32(*_u8(a,uint32(l1)+8))
*_i32(a,uint32(b))=base.B2i32(a1==10)
Fn9948(m,l0,9093323,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto j
}
w:if l2!=0{goto x
}
p=2
R= *_i32(a,uint32(l0)+4)
if R==0{goto b
}
S= *_i32(a,uint32(l0))
if S==0{goto b
}
if uint32(R-1)<uint32(p+S){goto b
}
bh= *_i32(a,uint32(l0)+8)
T=bh
U=S
l:base.MemoryCopy(m,T+U,int32(9358997),p)
bk= *_i32(a,uint32(l0)+8)
bl= *_i32(a,uint32(l0))
bm=0
*_u8(a,uint32(bk+bl+p))=uint8(bm)
bn= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bn+p
y:m.G0=b+32
return
r:c=4
r= *_i32(a,uint32(l0)+4)
if r==0{goto c
}
s= *_i32(a,uint32(l0))
if s==0{goto c
}
if uint32(r-1)<uint32(c+s){goto c
}
at= *_i32(a,uint32(l0)+8)
t=at
u=s
m:base.MemoryCopy(m,t+u,int32(9560589),c)
aw= *_i32(a,uint32(l0)+8)
ax= *_i32(a,uint32(l0))
ay=0
*_u8(a,uint32(aw+ax+c))=uint8(ay)
az= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=az+c
goto s
c:au= *_i32(a,uint32(l0)+8)
V=1028
d=Fn38025(m,au,r+V)
a=m.M
*_i32(a,uint32(l0)+8)=d
av= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=av+V
W= *_i32(a,uint32(l0))
if W!=0{t=d
u=W
goto m
}
X=0
*_u8(a,uint32(d))=uint8(X)
t=d
u=X
goto m
a:aB= *_i32(a,uint32(l0)+8)
Y=1025
f=Fn38025(m,aB,v+Y)
a=m.M
*_i32(a,uint32(l0)+8)=f
aC= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aC+Y
Z= *_i32(a,uint32(l0))
if Z!=0{x=f
y=Z
goto h
}
aa=0
*_u8(a,uint32(f))=uint8(aa)
x=f
y=aa
goto h
t:k=20
I= *_i32(a,uint32(l0)+4)
if I==0{goto d
}
J= *_i32(a,uint32(l0))
if J==0{goto d
}
if uint32(I-1)<uint32(k+J){goto d
}
a3= *_i32(a,uint32(l0)+8)
K=a3
L=J
n:base.MemoryCopy(m,K+L,int32(9427899),k)
a6= *_i32(a,uint32(l0)+8)
a7= *_i32(a,uint32(l0))
a8=0
*_u8(a,uint32(a6+a7+k))=uint8(a8)
a9= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=a9+k
goto w
v:af= *_i32(a,uint32(l1))
aQ=int32(*_u8(a,uint32(af)+4))
if aQ&64==0{H=af
goto i
}
i=9
D= *_i32(a,uint32(l0)+4)
if D==0{goto e
}
E= *_i32(a,uint32(l0))
if E==0{goto e
}
if uint32(D-1)<uint32(i+E){goto e
}
aR= *_i32(a,uint32(l0)+8)
F=aR
G=E
o:base.MemoryCopy(m,F+G,int32(8950663),i)
aU= *_i32(a,uint32(l0)+8)
aV= *_i32(a,uint32(l0))
aW=0
*_u8(a,uint32(aU+aV+i))=uint8(aW)
aX= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aX+i
goto k
u:ab= *_i32(a,uint32(l1))
aI=int32(*_u8(a,uint32(ab)+4))
if aI&64==0{H=ab
goto i
}
g=8
z= *_i32(a,uint32(l0)+4)
if z==0{goto f
}
A= *_i32(a,uint32(l0))
if A==0{goto f
}
if uint32(z-1)<uint32(g+A){goto f
}
aJ= *_i32(a,uint32(l0)+8)
B=aJ
C=A
p:base.MemoryCopy(m,B+C,int32(9055065),g)
aM= *_i32(a,uint32(l0)+8)
aN= *_i32(a,uint32(l0))
aO=0
*_u8(a,uint32(aM+aN+g))=uint8(aO)
aP= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aP+g
goto k
f:aK= *_i32(a,uint32(l0)+8)
ac=1032
h=Fn38025(m,aK,z+ac)
a=m.M
*_i32(a,uint32(l0)+8)=h
aL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aL+ac
ad= *_i32(a,uint32(l0))
if ad!=0{B=h
C=ad
goto p
}
ae=0
*_u8(a,uint32(h))=uint8(ae)
B=h
C=ae
goto p
e:aS= *_i32(a,uint32(l0)+8)
ag=1033
j=Fn38025(m,aS,D+ag)
a=m.M
*_i32(a,uint32(l0)+8)=j
aT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aT+ag
ah= *_i32(a,uint32(l0))
if ah!=0{F=j
G=ah
goto o
}
ai=0
*_u8(a,uint32(j))=uint8(ai)
F=j
G=ai
goto o
j:return
d:a4= *_i32(a,uint32(l0)+8)
aj=1044
l=Fn38025(m,a4,I+aj)
a=m.M
*_i32(a,uint32(l0)+8)=l
a5= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a5+aj
ak= *_i32(a,uint32(l0))
if ak!=0{K=l
L=ak
goto n
}
al=0
*_u8(a,uint32(l))=uint8(al)
K=l
L=al
goto n
x:n=5
N= *_i32(a,uint32(l0)+4)
if N==0{goto g
}
O= *_i32(a,uint32(l0))
if O==0{goto g
}
if uint32(N-1)<uint32(n+O){goto g
}
ba= *_i32(a,uint32(l0)+8)
P=ba
Q=O
q:base.MemoryCopy(m,P+Q,int32(9339106),n)
bd= *_i32(a,uint32(l0)+8)
be= *_i32(a,uint32(l0))
bf=0
*_u8(a,uint32(bd+be+n))=uint8(bf)
bg= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=bg+n
goto y
g:bb= *_i32(a,uint32(l0)+8)
am=1029
o=Fn38025(m,bb,N+am)
a=m.M
*_i32(a,uint32(l0)+8)=o
bc= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bc+am
an= *_i32(a,uint32(l0))
if an!=0{P=o
Q=an
goto q
}
ao=0
*_u8(a,uint32(o))=uint8(ao)
P=o
Q=ao
goto q
b:bi= *_i32(a,uint32(l0)+8)
ap=1026
q=Fn38025(m,bi,R+ap)
a=m.M
*_i32(a,uint32(l0)+8)=q
bj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bj+ap
aq= *_i32(a,uint32(l0))
if aq!=0{T=q
U=aq
goto l
}
ar=0
*_u8(a,uint32(q))=uint8(ar)
T=q
U=ar
goto l
}
func Fn10009(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,b,l,n,t,o,p,u,c,d,v,e,w,x,q,y int32
var f,g,h,z,A,r,B,i,j,k int32
s=m.G0
b=s-32
m.G0=b
l=1
n=int32(*_u8(a,uint32(l1)))
switch n-46{case 0:goto g
case 1:k=l
goto a
default:}
if n!=0{goto h
}
*_i32(a,uint32(l0))=6
t= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=t
o= *_i32(a,uint32(l0)+8)
if o!=0{goto i
}
j:p=8394412
u=Fn37997(m,p)
a=m.M
c=u+1
d=Fn38022(m,c)
a=m.M
if d==0{goto b
}
if c==0{goto b
}
base.MemoryCopy(m,d,p,c)
b: *_i32(a,uint32(l0)+8)=d
c:k=0
a:m.G0=b+32
return k
h: *_i32(a,uint32(b))=l1
h=Fn9949(m,9571037,b)
a=m.M
z=m.ExcPending
if z!=0{goto d
}
*_i32(a,uint32(l0))=6
A= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=A
r= *_i32(a,uint32(l0)+8)
if r!=0{goto k
}
l:B=Fn37997(m,h)
a=m.M
i=B+1
j=Fn38022(m,i)
a=m.M
if j==0{goto e
}
if i==0{goto e
}
base.MemoryCopy(m,j,h,i)
e: *_i32(a,uint32(l0)+8)=j
Fn38023(m,h)
a=m.M
goto c
g:v=int32(*_u8(a,uint32(l1)+1))
if v==47{k=l
goto a
}
*_i32(a,uint32(b)+16)=l1
e=Fn9949(m,9571086,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto d
}
*_i32(a,uint32(l0))=6
x= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=x
q= *_i32(a,uint32(l0)+8)
if q!=0{goto m
}
n:y=Fn37997(m,e)
a=m.M
f=y+1
g=Fn38022(m,f)
a=m.M
if g==0{goto f
}
if f==0{goto f
}
base.MemoryCopy(m,g,e,f)
f: *_i32(a,uint32(l0)+8)=g
Fn38023(m,e)
a=m.M
goto c
i:Fn38023(m,o)
a=m.M
goto j
d:return 0
m:Fn38023(m,q)
a=m.M
goto n
k:Fn38023(m,r)
a=m.M
goto l
}
func Fn10698(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,o,d,e,f,p,g,q,r,s,t,u,h,v,b int32
var i,j,w,x,y,z,A,B,c,k,C int32
var D int64
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
m.G0=o-32
d=1
if l1!=202{goto e
}
b= *_i32(a,uint32(l2))
if uint32(b)<4096{c=d
goto b
}
*_i32(a,uint32(l0)+4)=b
i=int32(*_u8(a,uint32(l0)+12))
j= *_i32(a,uint32(l0))
if j==0{goto f
}
z= *(*int32)(unsafe.Add(a,_consts[86]))
A=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,j,b,i&1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0))=A
c:c=0
b:k=c
g:C=m.G0
m.G0=C+32
return k
d:base.Wasm_trap_unreachable()
for{}
e:if l1!=35{goto h
}
f=int32(*_u8(a,uint32(l0)+12))
p= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(p)+16)
if g!=0{goto i
}
j:if l2!=0{goto k
}
h=0
l:v= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(v)+16)=h
k=0
goto g
h:if l1!=1{c=d
goto b
}
e= *_i32(a,uint32(l0)+8)
D= *_i64(a,uint32(e)+8)
*_i64(a,uint32(e)+8)=D|1
goto c
i:q= *(*int32)(unsafe.Add(a,_consts[84]))
m.T0[q].(func(*base.Module,int32,int32))(m,g,f&1)
a=m.M
r=m.ExcPending
if r==0{goto j
}
a:return 0
k:s= *(*int32)(unsafe.Add(a,_consts[85]))
t=m.T0[s].(func(*base.Module,int32,int32)int32)(m,l2,f&1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=t
goto l
f:w= *(*int32)(unsafe.Add(a,_consts[87]))
x=m.T0[w].(func(*base.Module,int32,int32)int32)(m,b,i&1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l0))=x
goto c
}
func Fn10991(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,k,l,e,b,n,d,o,f,p,q,r,g,h,s int32
var t,i,u,v,w int32
j=m.G0
c=j-16
m.G0=c
k= *_i32(a,uint32(l0)+28)
if k!=0{goto d
}
e= *(*int32)(unsafe.Add(a,_consts[88]))
if e!=0{goto e
}
*_i32(a,uint32(l1)+8)=1
Fn10898(m,8786758,8,8828662,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
d:Fn11501(m)
a=m.M
l=m.ExcPending
if l==0{goto b
}
a:return
c: *_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1))=g
s=Fn10967(m,0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[88]))
u= *_i32(a,uint32(i))
v= *_i32(a,uint32(i)+8)
*_i32(a,uint32(c)+4)=v
*_i32(a,uint32(c))=u+20
Fn10898(m,8786758,8,9535716,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:r= *(*int32)(unsafe.Add(a,_consts[89]))
g=r
h=6
goto c
e:b= *_i32(a,uint32(e)+24)
if b==0{goto f
}
n= *_i32(a,uint32(e)+16)
d=Fn11462(m,(b+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
if b!=0{goto g
}
h:p=0
*_u8(a,uint32(b+f))=uint8(p)
g=d
h=262
goto c
g:base.MemoryCopy(m,f,n,b)
goto h
}
func Fn11044(m*base.Module,l0 int32)int32{a:=m.M
var A,B,C,f,l,n,D,o,p,q,E,r,F,G,g,s int32
var h,t,i,b,c,j,H,I,u,v,w,d,e,J,K,L int32
var k,N,O,P,x,Q,y,R,S,T,U,V,W,z,X,Y int32
_=V
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
m.G0=C-32
f= *(*int32)(unsafe.Add(a,_consts[90]))
if f==0{goto a
}
l=80
n=Fn37989(m,f,l)
a=m.M
D=int32(*_u8(a,uint32(n)))
if D==l{goto g
}
o=0
h:if o==0{goto i
}
G=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if G!=0{goto a
}
j:g= *(*int32)(unsafe.Add(a,_consts[91]))
if g==0{goto a
}
s=9182133
h=0
t=int32(*_u8(a,uint32(g)))
if t==h{d=s
e=h
goto c
}
i=g+1
b=s
c=t
k:j=int32(*_u8(a,uint32(b)))
if j==0{goto l
}
if c==j{goto d
}
H=Fn37838(m,c)
a=m.M
I=Fn37838(m,j)
a=m.M
if H==I{goto d
}
d=b
e=c
c:J=Fn37838(m,e)
a=m.M
K=int32(*_u8(a,uint32(d)))
L=Fn37838(m,K)
a=m.M
if J-L!=0{goto a
}
k=0
N= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[N].(func(*base.Module,int32,int32,int32))(m,k,k,k)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
m:V=Fn13286(m,28089216,l0,28086360)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
z= *(*int32)(unsafe.Add(a,_consts[93]))
X= *_i32(a,uint32(z))
*_i32(a,uint32(z))=X+1
Y=m.G0
m.G0=Y+32
return 0
f:base.Wasm_trap_unreachable()
for{}
a:P=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
if P==0{goto e
}
x= *(*int32)(unsafe.Add(a,_consts[93]))
Q= *_i32(a,uint32(x))
y=Q-1
*_i32(a,uint32(x))=y
if y!=0{goto e
}
R= *(*int32)(unsafe.Add(a,_consts[93]))
Fn13802(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
e:T=Fn13254(m)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[95]))=775
*(*int32)(unsafe.Add(a,_consts[93]))=T
goto m
g:o=n
goto h
i:p=112
q=Fn37989(m,f,p)
a=m.M
E=int32(*_u8(a,uint32(q)))
if E==p{goto n
}
r=0
o:if r==0{goto a
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if F&1==0{goto j
}
goto a
n:r=q
goto o
p:d=v
e=h
goto c
l:d=b
e=c
goto c
d:u=1
v=b+u
w=int32(*_u8(a,uint32(i)))
if w!=0{i=i+u
b=v
c=w
goto k
}
goto p
b:return 0
}
func Fn11212(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,i,f,c,j,k,l,n,o,e,p,q,d,r,h,s int32
var t,g int32
b=Fn11474(m,(l1+28)&-8)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b==0{g=0
goto b
}
*_i32(a,uint32(b)+16)=l1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
f=b+20
c=Fn11211(m,l0,f,l1)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if c<0{goto d
}
*_i32(a,uint32(b)+16)=c
l=0
*_u8(a,uint32(c+f))=uint8(l)
if uint32(int32(uint32(l1)>>1))<=uint32(c){goto e
}
n=int32(*_u8(a,uint32(b)+4))
if n&64!=0{goto c
}
o= *_i32(a,uint32(b))
if o!=1{goto c
}
e=Fn11467(m,b,1,c,24)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+16)=c
q= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=q& -513
return e
b:return g
a:return 0
d:Fn11415(m,b)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
e:return b
c:d=Fn11462(m,(c+28)&-8)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=c+1
if h!=0{goto f
}
g:s=int32(*_u8(a,uint32(b)+4))
if s&64!=0{g=d
goto b
}
t= *_i32(a,uint32(b))
*_i32(a,uint32(b))=t-1
g=d
goto b
f:base.MemoryCopy(m,d+20,f,h)
goto g
}
func Fn11222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,I,l,J,K,f,ah,ai,L,q,r,s,N,aj,O,ak int32
var t,n,al,u,v,w,P,Q,R,x,S,y,T,z,am,b int32
var U,c,A,d,V,W,X,g,B,p,an,h,Y,ao,ap,Z int32
var aq,aa,C,D,E,F,ab,ar,G,ac,H,e,o,as,at,ad int32
var ae,au,av,af,i,j int32
var aw,ag int64
k=0
aw= *_i64(a,uint32(l0)+144)
ag= *_i64(a,uint32(l0)+136)
I=base.I32_wrap_i64(aw-ag)
if uint32(l1)<uint32(I){goto e
}
l=I
f:if uint32(l)<=uint32(l2){j=k
goto a
}
J=base.I32_wrap_i64(ag)
K= *_i32(a,uint32(l0)+128)
f=J+(K+l2)
if l4==1{goto g
}
L=l-l2
if uint32(L)<uint32(l4){j=k
goto a
}
q=l+K+J
if base.B2i32(1023<uint32(L))&base.B2i32(9<=uint32(l4))==0{goto h
}
z=0
am=m.G0
b=am-1024
m.G0=b
U=l4-1
if uint32(q-f)<=uint32(U){goto i
}
c=l4+1
A= -1024
j:d=b+A
*_i32(a,uint32(d+1052))=c
*_i32(a,uint32(d+1048))=c
*_i32(a,uint32(d+1044))=c
*_i32(a,uint32(d+1040))=c
*_i32(a,uint32(d+1036))=c
*_i32(a,uint32(d+1032))=c
*_i32(a,uint32(d+1028))=c
*_i32(a,uint32(d+1024))=c
V=A+32
if V!=0{A=V
goto j
}
W=3
X=l4&W
if uint32(W)<=uint32(U){goto k
}
D=z
l:E=l4-D
F=l3+D
ab=X
m:ar=int32(*_u8(a,uint32(F)))
*_i32(a,uint32(b+ar<<2))=E
G=1
ac=ab-G
if ac!=0{E=E-G
F=F+G
ab=ac
goto m
}
n:H=q-l4
if uint32(H)<uint32(f){goto o
}
e=f
p:o=0
q:as=int32(*_u8(a,uint32(l3+o)))
at=int32(*_u8(a,uint32(e+o)))
if as!=at{goto r
}
ad=o+1
if l4!=ad{o=ad
goto q
}
i=e
b:m.G0=b+1024
j=i
a:return j
e:l=l1
goto f
g:ah=int32(*_i8(a,uint32(l3)))
ai=Fn37982(m,f,ah,l-l2)
a=m.M
return ai
h:r=q-l4
if uint32(r)<uint32(f){j=k
goto a
}
s=1
N=l4-2
aj=int32(*_i8(a,uint32(l3)))
O=l4-s
ak=int32(*_u8(a,uint32(l3+O)))
t=f
s:n=Fn37982(m,t,aj,r+s-t)
a=m.M
if n==0{j=k
goto a
}
al=int32(*_u8(a,uint32(n+O)))
if ak!=al{goto c
}
u=0
if N==u{y=u
goto d
}
v=l3+s
w=n+1
P=N
t:Q=int32(*_u8(a,uint32(v)))
R=int32(*_u8(a,uint32(w)))
if Q==R{goto u
}
y=Q-R
d:if y!=0{goto c
}
return n
v:j=k
goto a
c:T=n+1
if uint32(T)<=uint32(r){t=T
goto s
}
goto v
u:x=1
S=P-x
if S!=0{v=v+x
w=w+x
P=S
goto t
}
y=u
goto d
i:i=z
goto b
k:g=l4
B=z
w:p=l3+B
an=int32(*_u8(a,uint32(p)))
h=2
*_i32(a,uint32(b+an<<(uint(h)%32)))=g
Y=1
ao=int32(*_u8(a,uint32(p+Y)))
*_i32(a,uint32(b+ao<<(uint(h)%32)))=g-Y
ap=int32(*_u8(a,uint32(p+h)))
*_i32(a,uint32(b+ap<<(uint(h)%32)))=g-h
Z=3
aq=int32(*_u8(a,uint32(p+Z)))
*_i32(a,uint32(b+aq<<(uint(h)%32)))=g-Z
aa=4
C=B+aa
if l4&-4!=C{g=g-aa
B=C
goto w
}
if X==0{goto n
}
D=C
goto l
o:i=0
goto b
x:i=ae
goto b
r:if l4==o{goto y
}
ae=0
if e==H{i=ae
goto b
}
au=int32(*_u8(a,uint32(e+l4)))
av= *_i32(a,uint32(b+au<<2))
af=e+av
if uint32(af)<=uint32(H){e=af
goto p
}
goto x
y:i=e
goto b
}
func Fn11361(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var f,g,h,i,j,k,d,l,n,o,p,b,a,q,r,e int32
var c,s int32
f=0
if l2&1023==f{e=l2
c=f
}else{g=l2<<1&2|l2
if l0&538968071!=0{h=6291456
}else{h=4194304
}
if l0&12582912!=0{i=h
}else{i=6291456
}
if l3==0{e=g
c=i
}else{if l1&572!=0{if l0&538968071!=0{j=6291456
}else{j=4194304
}
if l0&12582912!=0{k=j
}else{k=6291456
}
d=k
}else{d=0
}
if l1&64==0{b=d
}else{l=d|8388608
if l3==1{b=l
}else{if l0&7!=0{n=10485760
}else{n=l
}
if l0&538968064!=0{o=6291456
}else{o=4194304
}
if l0&12582912!=0{p=o
}else{p=6291456
}
b=n|p
}
}
if l1&3!=0{a=b|8388608
}else{a=b
}
if a&8388608!=0{q=a|4194304
}else{q=a
}
if l0&2097152!=0{r=q
}else{r=a
}
e=g
c=r
}
}
if c&14680064!=0{s=e<<10&1046528
}else{s=0
}
return c|s
}
func Fn11540(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,d,q,e,r,s,t,f,c,g,h,i,u,j,v,w int32
var k,b,x,l,y,z,A,n,B,C,o int32
_,_,_,_=r,v,y,B
p=int32(*_u8(a,uint32(l1)+8))
if p&4==0{goto f
}
g:return
f:d= *_i32(a,uint32(l0))
q= *_i32(a,uint32(d)+20)
e= *_i32(a,uint32(q)+24)
r=28089396
s= *(*int32)(unsafe.Add(a,_consts[96]))
t= *_i32(a,uint32(d)+16)
*(*int32)(unsafe.Add(a,_consts[96]))=t
f= *_i32(a,uint32(l1)+20)
if f==0{goto b
}
c= *_i32(a,uint32(l1)+16)
g=f<<5
h=32
i=g-h
if i&h==0{goto h
}
k=c
i:if i==0{goto b
}
b=k
j:x=int32(*_u8(a,uint32(b+8)))
if x==0{goto c
}
l= *_i32(a,uint32(b+24))
if l==0{goto c
}
y=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,l,b,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c:A=int32(*_u8(a,uint32(b+40)))
if A==0{goto d
}
n= *_i32(a,uint32(b+56))
if n==0{goto d
}
B=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,n,b+32,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d:o=b- -64
if o!=c+g{b=o
goto j
}
b: *(*int32)(unsafe.Add(a,_consts[96]))=s
goto g
h:u=int32(*_u8(a,uint32(c)+8))
if u==0{goto e
}
j= *_i32(a,uint32(c)+24)
if j==0{goto e
}
v=m.T0[e].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,j,c,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e:k=c+32
goto i
a:return
}
func Fn11638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,d,c,k,e,f,l,n,b,o,g,h,p,q,r,s int32
var t,u,i,v int32
_,_=l,r
j=m.G0
d=j-16
m.G0=d
c=Fn11462(m,(l5+28)&-8)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(c)+16)=l5
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=22
e=c+20
if l5!=0{goto c
}
d:f=0
*_u8(a,uint32(l5+e))=uint8(f)
*_i32(a,uint32(c))=f
l=28089396
n= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=l0
*_i32(a,uint32(d)+8)=262
*_i32(a,uint32(d))=c
b=Fn11462(m,(l3+28)&-8)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
g=b+20
if l3!=0{goto e
}
f:h=0
*_u8(a,uint32(l3+g))=uint8(h)
p= *_i32(a,uint32(l1)+20)
q= *_i32(a,uint32(p)+24)
r=m.T0[q].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,b,d,h)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=int32(*_u8(a,uint32(b)+4))
if t&64!=0{goto b
}
u= *_i32(a,uint32(b))
i=u-1
*_i32(a,uint32(b))=i
if i!=0{goto b
}
Fn11415(m,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[96]))=n
m.G0=d+16
return
a:return
c:base.MemoryCopy(m,e,l4,l5)
goto d
e:base.MemoryCopy(m,g,l2,l3)
goto f
}
func Fn11658(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,d,k,g,l,n,h,b,u,c,v,i,j,o,p,f int32
var w,q,x,e,r,y,s int32
t=l0
d= *(*int32)(unsafe.Add(a,_consts[97]))
k= *_i32(a,uint32(d)+4)
g= *_i32(a,uint32(d))
if 32<=uint32(k-g){goto b
}
l=48
n=k-d
if uint32(n)<uint32(l){goto c
}
h=n
d:b=Fn11462(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
*_i32(a,uint32(b)+8)=d
*(*int32)(unsafe.Add(a,_consts[97]))=b
*_i32(a,uint32(b)+4)=b+h
*_i32(a,uint32(b))=b+48
c=b+16
f: *_u16(a,uint32(c)+2)=uint16(t)
v=1536
*_u16(a,uint32(c))=uint16(v)
i= -1
j=c+8
o=6
g:p= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=p+4
f= *_i32(a,uint32(p))
*_i32(a,uint32(j))=f
if i!= -1{e=i
goto a
}
if f==0{goto h
}
w=int32(*_u16(a,uint32(f)))
if w&65534==64{goto i
}
q=4
j:x= *_i32(a,uint32(f+q))
e=x
a:r=o-1
if r!=0{i=e
j=j+4
o=r
goto g
}
y= *(*int32)(unsafe.Add(a,_consts[98]))
if e== -1{goto k
}
s=e
l: *_i32(a,uint32(c)+4)=s
return c
b: *_i32(a,uint32(d))=g+32
c=g
goto f
c:h=l
goto d
e:return 0
h:e= -1
goto a
i:q=20
goto j
k:s=y
goto l
}
func Fn11850(m*base.Module,l0 int32)int32{c:=m.M
var k,s,e,l,t,n,f,u,v,w,d int32
var a,o,g,p,b,q,h,r float64
var i,j int64
k=0
s=m.G0
e=s-16
m.G0=e
l=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+8)))
switch l-5{case 0:goto d
default:n=l
case 2:d=k
goto a
}
e:if n!=6{d=1
goto a
}
*(*int64)(unsafe.Add(c,uint32(e)+8))=0
f=0
u= *(*int32)(unsafe.Add(c,uint32(l0)))
v=Fn13703(m,u,f,e+8)
c=m.M
w=m.ExcPending
if w!=0{goto f
}
switch v{case 0:d=f
goto a
default:case 5:goto g
}
h:d=1
a:m.G0=e+16
return d
d:a= *(*float64)(unsafe.Add(c,uint32(l0)))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(a)<<1){i=0
goto b
}
if base.F64_lt(a,float64(-9.223372036854776e+18))|base.F64_ge(a,float64(9.223372036854776e+18))!=0{goto i
}
i=base.I64_trunc_sat_f64_s(a)
b:if base.F64_ne(base.F64_convert_i64_s(i),a)!=0{d=k
goto a
}
t=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+8)))
n=t
goto e
i:o=float64(1.8446744073709552e+19)
g=base.F64_copysign(base.F64_sub(a,base.F64_mul(base.F64_trunc(base.F64_mul(a,float64(5.421010862427522e-20))),o)),a)
if base.F64_lt(g,float64(0))!=0{goto j
}
p=g
k:i=base.I64_trunc_sat_f64_u(p)
goto b
j:p=base.F64_add(g,o)
goto k
g:b= *(*float64)(unsafe.Add(c,uint32(e)+8))
if 18437736874454810623<uint64(base.I64_reinterpret_f64(b)<<1){j=0
goto c
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto l
}
j=base.I64_trunc_sat_f64_s(b)
c:if base.F64_ne(b,base.F64_convert_i64_s(j))!=0{d=f
goto a
}
goto h
f:return 0
l:q=float64(1.8446744073709552e+19)
h=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),q)),b)
if base.F64_lt(h,float64(0))!=0{goto m
}
r=h
n:j=base.I64_trunc_sat_f64_u(r)
goto c
m:r=base.F64_add(h,q)
goto n
}
func Fn12111(m*base.Module,l0 int32){a:=m.M
var n,o,p,g,q,r,h,i,s,t,u,j,v,w,x,k int32
var c,b,y,d,z,e,A,B,l,f,C,D,E,F int32
_,_=q,A
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
m.G0=p-32
g=m.G0
q=27830836
r= *(*int32)(unsafe.Add(a,_consts[99]))
h=r-1
*(*int32)(unsafe.Add(a,_consts[99]))=h
i= *_i32(a,uint32(l0))
if h==0{goto d
}
e:s=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if s==1{goto f
}
j=i
g:v= *(*int32)(unsafe.Add(a,_consts[101]))
if uint32(g)<=uint32(v){goto h
}
k=j
i:c=l0
b=k
a:y= *_i32(a,uint32(b))
d=m.T0[y].(func(*base.Module,int32,int32)int32)(m,c,b)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if d&1==0{b=d
goto a
}
e=d& -2
if e!=0{goto j
}
m.G0=g
F=m.G0
m.G0=F+32
return
c:base.Wasm_trap_unreachable()
for{}
d: *(*int32)(unsafe.Add(a,_consts[99]))=65536
m.Gophper.Yield(m)
a=m.M
goto e
f:t=Fn12112(m,l0,i)
a=m.M
u=m.ExcPending
if u==0{j=t& -2
goto g
}
b:return
h:Fn12081(m)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[102]))=0
x= *_i32(a,uint32(l0))
k=x
goto i
j:A=27830836
B= *(*int32)(unsafe.Add(a,_consts[99]))
l=B-1
*(*int32)(unsafe.Add(a,_consts[99]))=l
f= *(*int32)(unsafe.Add(a,_consts[103]))
if l==0{goto k
}
l:C=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if C!=1{c=f
b=e
goto a
}
D=Fn12112(m,f,e)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=f
b=D& -2
goto a
k: *(*int32)(unsafe.Add(a,_consts[99]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
}
func Fn12117(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,c,h,i,r,j,k,l,s,n,t,u int32
var v,d,e,o,p,w int64
var x,y,z,A,f,g float64
q= *_i32(a,uint32(l1)+8)
b=l0+q
c= *_i32(a,uint32(l1)+4)
h= *_i32(a,uint32(c)+8)
if h!=4{goto c
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto d
}
r= *_i32(a,uint32(l1)+12)
j=l0+r
d= *_i64(a,uint32(b))
e= *_i64(a,uint32(c))
o=e+d
if base.B2i32(d<0)!=base.B2i32(o<e){goto e
}
p=o
k=4
f: *_i32(a,uint32(j)+8)=k
*_i64(a,uint32(j))=p
return l1+28
a:t=Fn12116(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
return t
b:s= *_i32(a,uint32(l1)+12)
n=l0+s
*_i32(a,uint32(n)+8)=5
*_f64(a,uint32(n))=base.F64_add(f,g)
return l1+28
h:l= *_i32(a,uint32(b)+8)
if l!=5{goto i
}
z= *_f64(a,uint32(c))
A= *_f64(a,uint32(b))
f=z
g=A
goto b
c:if h==5{goto h
}
goto a
d:if i!=5{goto a
}
v= *_i64(a,uint32(c))
x= *_f64(a,uint32(b))
f=base.F64_convert_i64_s(v)
g=x
goto b
e:p=base.I64_reinterpret_f64(base.F64_add(base.F64_convert_i64_s(e),base.F64_convert_i64_s(d)))
k=5
goto f
i:if l!=4{goto a
}
y= *_f64(a,uint32(c))
w= *_i64(a,uint32(b))
f=y
g=base.F64_convert_i64_s(w)
goto b
g:return 0
}
func Fn12119(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,q,c,h,i,r,j,k,l,s,n,t,u int32
var v,d,e,o,p,w int64
var x,y,z,A,f,g float64
b= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(l1)+4)
c=l0+q
h= *_i32(a,uint32(c)+8)
if h!=4{goto c
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto d
}
r= *_i32(a,uint32(l1)+12)
j=l0+r
d= *_i64(a,uint32(b))
e= *_i64(a,uint32(c))
o=e+d
if base.B2i32(d<0)!=base.B2i32(o<e){goto e
}
p=o
k=4
f: *_i32(a,uint32(j)+8)=k
*_i64(a,uint32(j))=p
return l1+28
a:t=Fn12116(m,l0,l1,c,b)
a=m.M
u=m.ExcPending
if u!=0{goto g
}
return t
b:s= *_i32(a,uint32(l1)+12)
n=l0+s
*_i32(a,uint32(n)+8)=5
*_f64(a,uint32(n))=base.F64_add(f,g)
return l1+28
h:l= *_i32(a,uint32(b)+8)
if l!=5{goto i
}
z= *_f64(a,uint32(c))
A= *_f64(a,uint32(b))
f=z
g=A
goto b
c:if h==5{goto h
}
goto a
d:if i!=5{goto a
}
v= *_i64(a,uint32(c))
x= *_f64(a,uint32(b))
f=base.F64_convert_i64_s(v)
g=x
goto b
e:p=base.I64_reinterpret_f64(base.F64_add(base.F64_convert_i64_s(e),base.F64_convert_i64_s(d)))
k=5
goto f
i:if l!=4{goto a
}
y= *_f64(a,uint32(c))
w= *_i64(a,uint32(b))
f=y
g=base.F64_convert_i64_s(w)
goto b
g:return 0
}
func Fn12120(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,r,c,h,i,s,j,k,l,t,n,u,v int32
var w,d,e,o,p,x int64
var y,z,A,B,f,g float64
q= *_i32(a,uint32(l1)+8)
b=l0+q
r= *_i32(a,uint32(l1)+4)
c=l0+r
h= *_i32(a,uint32(c)+8)
if h!=4{goto c
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto d
}
s= *_i32(a,uint32(l1)+12)
j=l0+s
d= *_i64(a,uint32(b))
e= *_i64(a,uint32(c))
o=e+d
if base.B2i32(d<0)!=base.B2i32(o<e){goto e
}
p=o
k=4
f: *_i32(a,uint32(j)+8)=k
*_i64(a,uint32(j))=p
return l1+28
a:u=Fn12116(m,l0,l1,c,b)
a=m.M
v=m.ExcPending
if v!=0{goto g
}
return u
b:t= *_i32(a,uint32(l1)+12)
n=l0+t
*_i32(a,uint32(n)+8)=5
*_f64(a,uint32(n))=base.F64_add(f,g)
return l1+28
h:l= *_i32(a,uint32(b)+8)
if l!=5{goto i
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
f=A
g=B
goto b
c:if h==5{goto h
}
goto a
d:if i!=5{goto a
}
w= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
f=base.F64_convert_i64_s(w)
g=y
goto b
e:p=base.I64_reinterpret_f64(base.F64_add(base.F64_convert_i64_s(e),base.F64_convert_i64_s(d)))
k=5
goto f
i:if l!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
f=z
g=base.F64_convert_i64_s(x)
goto b
g:return 0
}
func Fn12125(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,r,c,h,i,s,j,k,l,t,n,u,v int32
var w,d,e,o,p,x int64
var y,z,A,B,f,g float64
q= *_i32(a,uint32(l1)+8)
b=l0+q
r= *_i32(a,uint32(l1)+4)
c=l0+r
h= *_i32(a,uint32(c)+8)
if h!=4{goto c
}
i= *_i32(a,uint32(b)+8)
if i!=4{goto d
}
s= *_i32(a,uint32(l1)+12)
j=l0+s
d= *_i64(a,uint32(c))
e= *_i64(a,uint32(b))
o=d-e
if base.B2i32(d<e)!=base.B2i32(o<0){goto e
}
p=o
k=4
f: *_i32(a,uint32(j)+8)=k
*_i64(a,uint32(j))=p
return l1+28
a:u=Fn12122(m,l0,l1,c,b)
a=m.M
v=m.ExcPending
if v!=0{goto g
}
return u
b:t= *_i32(a,uint32(l1)+12)
n=l0+t
*_i32(a,uint32(n)+8)=5
*_f64(a,uint32(n))=base.F64_sub(f,g)
return l1+28
h:l= *_i32(a,uint32(b)+8)
if l!=5{goto i
}
A= *_f64(a,uint32(c))
B= *_f64(a,uint32(b))
f=A
g=B
goto b
c:if h==5{goto h
}
goto a
d:if i!=5{goto a
}
w= *_i64(a,uint32(c))
y= *_f64(a,uint32(b))
f=base.F64_convert_i64_s(w)
g=y
goto b
e:p=base.I64_reinterpret_f64(base.F64_sub(base.F64_convert_i64_s(d),base.F64_convert_i64_s(e)))
k=5
goto f
i:if l!=4{goto a
}
z= *_f64(a,uint32(c))
x= *_i64(a,uint32(b))
f=z
g=base.F64_convert_i64_s(x)
goto b
g:return 0
}
func Fn12560(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,d,c,r,s,f,g,h,t,i,j,u,k,l,v,w int32
var x,n,b,y,z,A,B,C,D,E,o,p,F,G,H,e int32
var I int64
_=D
q=m.G0
d=q-16
m.G0=d
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+4)
r=int32(*_u8(a,uint32(c)+8))
if r==7{goto d
}
i=int32(*_u8(a,uint32(c)+8))
if i==10{goto e
}
k=c
l=i
f:switch l&255-2{case 0:goto g
case 1:goto h
case 2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 8,9,13,15:goto o
case 10:goto p
case 11:goto q
case 12:goto r
case 14:goto s
case 16:goto t
case 17:goto u
default:n=8793884
}
v:b=n
a: *_i32(a,uint32(d))=b
Fn13870(m,2,8753679,d)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+z)+8)=0
A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+A)+12)= -1
B= *(*int32)(unsafe.Add(a,_consts[11]))
if B!=0{goto w
}
D=27830836
E= *(*int32)(unsafe.Add(a,_consts[99]))
o=E-1
*(*int32)(unsafe.Add(a,_consts[99]))=o
p= *_i32(a,uint32(l1)+8)
if o==0{goto x
}
y:F=int32(*(*uint8)(unsafe.Add(a,_consts[100])))
if F!=1{e=p
goto b
}
G=Fn12112(m,l0,p)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
e=G
b:m.G0=d+16
return e
d:I= *_i64(a,uint32(c))
s= *_i32(a,uint32(l1)+12)
f=l0+s
g= *_i32(a,uint32(c)+8)
*_i32(a,uint32(f)+8)=g
*_i64(a,uint32(f))=I
if g&65280!=0{goto z
}
A: *_i32(a,uint32(f)+12)=0
e=l1+28
goto b
z:h= *_i32(a,uint32(c))
t= *_i32(a,uint32(h))
*_i32(a,uint32(h))=t+1
goto A
t:n=8787396
goto v
h:b=8879606
goto a
g:b=8905609
goto a
o:base.Wasm_trap_unreachable()
for{}
u:b=8524527
goto a
s:b=9023364
goto a
r:b=9017202
goto a
l:b=8423666
goto a
q:b=8952703
goto a
p:b=8952984
goto a
n:b=8987399
goto a
k:b=8850815
goto a
j:b=8524692
goto a
i:b=8482294
goto a
m:v= *_i32(a,uint32(k))
w= *_i32(a,uint32(v)+16)
x= *_i32(a,uint32(w)+4)
b=x+20
goto a
e:j= *_i32(a,uint32(c))
u=int32(*_u8(a,uint32(j)+16))
k=j+8
l=u
goto f
c:return 0
w:C= *_i32(a,uint32(l0))
e=C
goto b
x: *(*int32)(unsafe.Add(a,_consts[99]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
}
func Fn12800(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,d,n,o,p,q,b,r,s,e,t,g,u,h,v,w int32
var x,y,f,c,z,A,B,i,C,D,j,E,k int32
var F,G int64
l=m.G0
d=l-16
m.G0=d
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+8)
o= *_i32(a,uint32(n))
p= *_i32(a,uint32(l0)+40)
q= *_i32(a,uint32(l1)+12)
b=Fn12109(m,l0+4,o,d+12,p+q)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if b==0{goto d
}
y= *_i32(a,uint32(l1)+4)
f=l0+y
c= *_i32(a,uint32(f))
z=int32(*_u8(a,uint32(f)+8))
if z==10{goto e
}
G= *_i64(a,uint32(f)+4)
*_i64(a,uint32(b)+4)=G
*_i32(a,uint32(b))=c
a:k=l1+28
f:m.G0=d+16
return k
b:return 0
d:s= *_i32(a,uint32(l1)+4)
e=l0+s
t=int32(*_u8(a,uint32(e)+9))
if t==0{goto c
}
g= *_i32(a,uint32(e))
u= *_i32(a,uint32(g))
h=u-1
*_i32(a,uint32(g))=h
if h!=0{goto c
}
v= *_i32(a,uint32(e))
Fn13802(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
c:x= *_i32(a,uint32(l0))
k=x
goto f
e:F= *_i64(a,uint32(c)+8)
A= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=A
*_i64(a,uint32(b))=F
B= *_i32(a,uint32(c))
i=B-1
*_i32(a,uint32(c))=i
if i==0{goto g
}
D=int32(*_u8(a,uint32(b)+9))
if D==0{goto a
}
j= *_i32(a,uint32(b))
E= *_i32(a,uint32(j))
*_i32(a,uint32(j))=E+1
goto a
g:Fn11458(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
goto a
}
func Fn12897(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,B,C,q,D,b,E,F,G,H,I,J,K,L int32
var N,O,P,c,Q,R,j,S,T,g,U,k,V,r,s,W int32
var X,Y,Z,t,l,aa,ab,e,ac,ad,ae,af,ag,d,ah,ai int32
var n,aj,ak,h,al,o,am,u,v,an,ao,ap,aq,w,p,ar int32
var as,f,at,au,av,x,i,aw int32
y=m.G0
z=m.G4
if y-z<65536{goto e
}
A=m.G0
m.G0=A-32
*_i32(a,uint32(l0))=l1
B=int32(*_u8(a,uint32(l1)+24))
C= *_i32(a,uint32(B<<2)+uint32(_consts[104]))
q=m.T0[C].(func(*base.Module,int32)int32)(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
b= *_i32(a,uint32(l0))
switch q{case 0:x=b
goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
default:}
af= *(*int32)(unsafe.Add(a,_consts[105]))
ag= *(*int32)(unsafe.Add(a,_consts[106]))
d= *_i32(a,uint32(ag+q&255<<2))
if d&65536!=0{goto k
}
n=0
l:if d&131072!=0{goto m
}
h=n
n:if uint32(d)<262144{f=h
goto a
}
if d&524288!=0{goto o
}
if d&1048576!=0{goto p
}
if d&262144!=0{goto q
}
if d&16777216!=0{goto r
}
if d&2097152!=0{goto s
}
if d&33554432==0{f=h
goto a
}
as= *(*int32)(unsafe.Add(a,_consts[107]))
f=h<<1|base.B2i32(as!= -1)
a:at= *_i32(a,uint32(af+(f+d&65535)<<2))
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
x=au
f:i=x
d:aw=m.G0
m.G0=aw+32
return i
e:base.Wasm_trap_unreachable()
for{}
c:return 0
h:N= *(*int32)(unsafe.Add(a,_consts[105]))
O= *(*int32)(unsafe.Add(a,_consts[106]))
P=int32(*_u8(a,uint32(b)+24))
c= *_i32(a,uint32(O+P<<2))
if c&65536!=0{goto t
}
j=0
u:if c&131072!=0{goto v
}
g=j
w:if uint32(c)<262144{e=g
goto b
}
if c&524288!=0{goto x
}
if c&1048576!=0{goto y
}
if c&262144!=0{goto z
}
if c&16777216!=0{goto A
}
if c&2097152!=0{goto B
}
if c&33554432==0{e=g
goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[107]))
e=g<<1|base.B2i32(ab!= -1)
b:ac= *_i32(a,uint32(N+(e+c&65535)<<2))
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,l0,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
i=ad
goto d
j:i=b|1
goto d
i:K= *(*int32)(unsafe.Add(a,_consts[103]))
L= *_i32(a,uint32(K))
i=L|1
goto d
g:E=int32(*_u8(a,uint32(l0)+27))
if E&1!=0{goto C
}
I=Fn12476(m,l0,b)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
i=I
goto d
C:F= *_i32(a,uint32(l0)+32)
*(*int32)(unsafe.Add(a,_consts[103]))=F
G= *_i32(a,uint32(l0)+8)
Fn13221(m,G,1)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
i=1
goto d
t:Q=int32(*_u8(a,uint32(b)+25))
R= *_i32(a,uint32(Q<<2)+uint32(_consts[108]))
j=R
goto u
v:S=int32(*_u8(a,uint32(b)+26))
T= *_i32(a,uint32(S<<2)+uint32(_consts[108]))
g=T+j*5
goto w
x:U=int32(*_u8(a,uint32(b)+27))
k=g<<1|base.B2i32(U!=0)
V= *(*int32)(unsafe.Add(a,_consts[107]))
if V!= -1{goto D
}
r=k
E:if int32(uint32(c&33554432)>>25)!=0{goto F
}
s=k
G:e=s
goto b
D:r=k+2
goto E
F:s=r
goto G
y:W= *_i32(a,uint32(b)+8)
e=g<<1|base.B2i32(uint32(W)<13)
goto b
z:X=int32(*_u8(a,uint32(b)+53))
Y= *_i32(a,uint32(X<<2)+uint32(_consts[108]))
e=Y+g*5
goto b
A:Z= *_i32(a,uint32(b)+16)
t=1
e=Z&t|g<<(uint(t)%32)
goto b
B:l=g*3
aa=int32(*_u8(a,uint32(b)+27))
switch aa-18{case 0:goto H
default:e=l
goto b
case 16:}
e=l+2
goto b
H:e=l+1
goto b
k:ah=int32(*_u8(a,uint32(b)+25))
ai= *_i32(a,uint32(ah<<2)+uint32(_consts[108]))
n=ai
goto l
m:aj=int32(*_u8(a,uint32(b)+26))
ak= *_i32(a,uint32(aj<<2)+uint32(_consts[108]))
h=ak+n*5
goto n
o:al=int32(*_u8(a,uint32(b)+27))
o=h<<1|base.B2i32(al!=0)
am= *(*int32)(unsafe.Add(a,_consts[107]))
if am!= -1{goto I
}
u=o
J:if int32(uint32(d&33554432)>>25)!=0{goto K
}
v=o
L:f=v
goto a
I:u=o+2
goto J
K:v=u
goto L
p:an= *_i32(a,uint32(b)+8)
f=h<<1|base.B2i32(uint32(an)<13)
goto a
q:ao=int32(*_u8(a,uint32(b)+53))
ap= *_i32(a,uint32(ao<<2)+uint32(_consts[108]))
f=ap+h*5
goto a
r:aq= *_i32(a,uint32(b)+16)
w=1
f=aq&w|h<<(uint(w)%32)
goto a
s:p=h*3
ar=int32(*_u8(a,uint32(b)+27))
switch ar-18{case 0:goto M
default:f=p
goto a
case 16:}
f=p+2
goto a
M:f=p+1
goto a
}
func Fn13206(m*base.Module,l0 int32)int32{a:=m.M
var f,n,b,o,g,p,h,q,d,r,e,s,i int32
var c,j,k,l,t,u,v int64
_=o
f=l0
n=m.G0
b=n-16
m.G0=b
o=28093212
g=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
*(*uint8)(unsafe.Add(a,_consts[109]))=uint8(f)
if f==0{goto a
}
if g&1!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[110]))
if p!=0{goto a
}
h=Fn11413(m,65536)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
d=0
*_i32(a,uint32(h))=d
*(*int32)(unsafe.Add(a,_consts[110]))=h
*(*int64)(unsafe.Add(a,_consts[111]))=70368744187665
c=0
*(*int64)(unsafe.Add(a,_consts[112]))=c
*(*int64)(unsafe.Add(a,_consts[113]))=c
*(*int64)(unsafe.Add(a,_consts[114]))=4294967296
*(*int64)(unsafe.Add(a,_consts[115]))=c
*(*int64)(unsafe.Add(a,_consts[116]))=c
*(*int64)(unsafe.Add(a,_consts[117]))=c
*(*int32)(unsafe.Add(a,_consts[118]))=1
*(*int32)(unsafe.Add(a,_consts[119]))=d
*(*int32)(unsafe.Add(a,_consts[120]))=d
*(*uint8)(unsafe.Add(a,_consts[121]))=uint8(d)
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
r=m.G0
e=r-16
m.G0=e
s= *(*int32)(unsafe.Add(a,_consts[122]))
i=Fn37745(m,s,1,e+8)
a=m.M
if i!=0{goto c
}
*_i32(a,uint32(b)+12)=0
j= *_i64(a,uint32(e)+8)
k=1000000000
l=base.I64_div_u_s(j,k)
*_i64(a,uint32(b))=l
t=j-l*k
*_u32(a,uint32(b)+8)=uint32(t)
d:m.G0=e+16
u=int64(*_i32(a,uint32(b)+8))
v= *_i64(a,uint32(b))
*(*int64)(unsafe.Add(a,_consts[123]))=u+v*1000000000
a:m.G0=b+16
return g&1
b:return 0
c: *(*int32)(unsafe.Add(a,_consts[9]))=i
goto d
}
func Fn13555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,b,g,i,j,o,p,c,q,r,s,t,u,k,h,v int32
var w,x,y,e,z,A,f,B,C,l,D,E,F,d int32
var G int64
n=m.G0
b=n-16
m.G0=b
g= *(*int32)(unsafe.Add(a,_consts[103]))
if g==0{goto a
}
i= *_i32(a,uint32(g)+12)
if i==0{goto a
}
j= *_i32(a,uint32(i)+52)
if j==0{goto a
}
o= *_i32(a,uint32(l0)+32)
p= *_i32(a,uint32(j)+32)
if o!=p{goto a
}
c= *_i32(a,uint32(g)+16)
if l3!=c{goto d
}
e:h=0
v=int32(*_u8(a,uint32(l0)+5))
if v&2==h{d=h
goto b
}
w= *_i32(a,uint32(l3)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b))=8773471
Fn13876(m,0,9199801,b)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
d=h
b:m.G0=b+16
return d
a:e=1
z= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=z+e
A= *_i32(a,uint32(l3)+16)
f=0
Fn12023(m,l2,l3,A,l4,f,f,f,f)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
C= *_i32(a,uint32(l3))
l=C-1
*_i32(a,uint32(l3))=l
if l==0{goto f
}
E= *_i32(a,uint32(l3)+4)
if E&-1008!=0{d=e
goto b
}
Fn13207(m,l3)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
d=e
goto b
d:q= *_i32(a,uint32(c)+12)
if q&-1073741824!=1073741824{goto a
}
r=int32(*_u8(a,uint32(c)+15))
if r&64!=0{goto g
}
k=c
h:if k!=l3{goto a
}
goto e
g:G=int64(*_u32(a,uint32(c)+8))
s=Fn13327(m,28089768,G)
a=m.M
t= *_i32(a,uint32(s))
u= *_i32(a,uint32(t))
k=u
goto h
c:return 0
f:Fn13596(m,l3)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
d=e
goto b
}
func Fn13597(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,j,b,e,k,f,l,g,h,i int32
c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c)+124)
if d!=0{goto b
}
c:i=0
d:return i
b:j= *_i32(a,uint32(c)+120)
b=j
e=d<<5
e:k=int32(*_u8(a,uint32(b+8)))
if k!=0{goto f
}
a:g=32
h=e-g
if h!=0{b=b+g
e=h
goto e
}
goto c
f:f= *_i32(a,uint32(b))
l= *_i32(a,uint32(f))
if l==l1-l0{i=f
goto d
}
goto a
goto a
}
func Fn13739(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,j,k,f,l,n,o,c,p,q,r,g,s,t,u,d int32
var v,w,x,h,y,z,A,e,B,C,i,D int32
var E,F,G int64
b=28090392
j= *(*int32)(unsafe.Add(a,_consts[124]))
*(*int32)(unsafe.Add(a,_consts[125]))=j
k=int32(*_u8(a,uint32(l0)+57))
if k!=0{goto b
}
c:r=int32(*_u8(a,uint32(l0)+97))
if r!=0{goto d
}
e:x=int32(*_u8(a,uint32(l0)+145))
if x!=0{goto f
}
g:i= *(*int32)(unsafe.Add(a,_consts[124]))
*_i32(a,uint32(l1))=i
D= *(*int32)(unsafe.Add(a,_consts[125]))
*_i32(a,uint32(l2))=(D-i)>>4
return 0
b:f= *(*int32)(unsafe.Add(a,_consts[125]))
l= *(*int32)(unsafe.Add(a,_consts[126]))
if f==l{goto h
}
c=f
i:E= *_i64(a,uint32(l0)+48)
p= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(c)+8)=p
*_i64(a,uint32(c))=E
q= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=q+16
goto c
h:Fn13218(m,b)
a=m.M
n=m.ExcPending
if n==0{o= *(*int32)(unsafe.Add(a,_consts[125]))
c=o
goto i
}
a:return 0
d:g= *(*int32)(unsafe.Add(a,_consts[125]))
s= *(*int32)(unsafe.Add(a,_consts[126]))
if g==s{goto j
}
d=g
k:F= *_i64(a,uint32(l0)+88)
v= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(d)+8)=v
*_i64(a,uint32(d))=F
w= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=w+16
goto e
j:Fn13218(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[125]))
d=u
goto k
f:h= *(*int32)(unsafe.Add(a,_consts[125]))
y= *(*int32)(unsafe.Add(a,_consts[126]))
if h==y{goto l
}
e=h
m:G= *_i64(a,uint32(l0)+136)
B= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(e)+8)=B
*_i64(a,uint32(e))=G
C= *(*int32)(unsafe.Add(a,_consts[125]))
*(*int32)(unsafe.Add(a,_consts[125]))=C+16
goto g
l:Fn13218(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[125]))
e=A
goto m
}
func Fn13770(m*base.Module,l0 int32){a:=m.M
var k,l,n,o,d,p,q,e,f,r,c,s,t,g,u,h int32
var v,b,i,w,j,x,y int32
_=p
k=m.G0
l=m.G4
if k-l<65536{goto f
}
n=m.G0
m.G0=n-32
o=int32(*_u8(a,uint32(l0)+28))
switch o-1{case 0:goto g
case 1:goto h
default:}
d:c= *_i32(a,uint32(l0)+24)
if c!=0{goto i
}
j:h= *_i32(a,uint32(l0)+32)
if h!=0{goto k
}
l:b= *_i32(a,uint32(l0)+20)
if b!=0{goto m
}
n:y=m.G0
m.G0=y+32
return
f:base.Wasm_trap_unreachable()
for{}
a: *_i32(a,uint32(l0))=0
goto d
h:e= *_i32(a,uint32(l0)+16)
if e==0{goto a
}
f= *_i32(a,uint32(l0))
if f==0{goto a
}
m.T0[e].(func(*base.Module,int32))(m,f)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
goto a
g:d= *_i32(a,uint32(l0))
if d==0{goto d
}
p=Fn37923(m,d)
a=m.M
q=m.ExcPending
if q==0{goto a
}
b:return
i:s=int32(*_u8(a,uint32(c)+4))
if s&64!=0{goto e
}
t= *_i32(a,uint32(c))
g=t-1
*_i32(a,uint32(c))=g
if g!=0{goto e
}
Fn11415(m,c)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
e: *_i32(a,uint32(l0)+24)=0
goto j
k:Fn11415(m,h)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(l0)+32)=0
goto l
m:i= *_i32(a,uint32(b)+4)
if i&64!=0{goto c
}
w= *_i32(a,uint32(b))
j=w-1
*_i32(a,uint32(b))=j
if j!=0{goto c
}
if i&128!=0{goto o
}
Fn11415(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
c: *_i32(a,uint32(l0)+20)=0
goto n
o:Fn38023(m,b)
a=m.M
goto c
}
func Fn13891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,p,q,r,s,t,g,c,u,h,v,b,d,i,j,w int32
var x,y,k,l,n,e,f,z int32
o=m.G0
p=m.G4
if o-p<65536{goto c
}
q=m.G0
m.G0=q-32
r=int32(*(*uint8)(unsafe.Add(a,_consts[127])))
if r!=1{goto d
}
s=27831372
t= *(*int32)(unsafe.Add(a,_consts[128]))
if t!=0{goto e
}
g=0
f:if g==0{goto g
}
if l1!=0{goto h
}
c=0
i:if l1!=0{goto j
}
h=0
k:v=m.G0
b=v-16
m.G0=b
d=0
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
if c==d{goto l
}
j= -1
w= *(*int32)(unsafe.Add(a,_consts[129]))
x=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,h,b+12,b+8,1)
a=m.M
y=m.ExcPending
if y!=0{goto m
}
if x== -1{e=j
goto a
}
k= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(b)+8)
if l==0{goto n
}
n= *(*int32)(unsafe.Add(a,_consts[130]))
if n!=0{goto o
}
p: *(*int32)(unsafe.Add(a,_consts[131]))=l
*(*int32)(unsafe.Add(a,_consts[130]))=k
q:e=0
a:m.G0=b+16
f=e
b:z=m.G0
m.G0=z+32
return f
c:base.Wasm_trap_unreachable()
for{}
d:f= -1
goto b
e:g=s
goto f
g:f=0
goto b
h:c=l1+20
goto i
j:u= *_i32(a,uint32(l1)+16)
h=u
goto k
l:i= *(*int32)(unsafe.Add(a,_consts[130]))
if i!=0{goto r
}
s: *(*int64)(unsafe.Add(a,_consts[130]))=0
goto q
r:Fn38023(m,i)
a=m.M
goto s
m:return 0
n:Fn38023(m,k)
a=m.M
e=j
goto a
o:Fn38023(m,n)
a=m.M
goto p
}
func Fn13960(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,c,n,d,e,b,f,o,g,p,q,r,h,s,t,u int32
var i,j,v,k,w,x int32
_,_=p,v
l=m.G0
c=l-16
m.G0=c
n= *_i32(a,uint32(l0)+uint32(_consts[132]))
if n!=0{goto c
}
d:if l1==0{goto e
}
i= *_i32(a,uint32(l0)+8)
if i<0{goto a
}
j=i
f:v=Fn14042(m,j)
a=m.M
k=0
*_i32(a,uint32(l0)+28)=k
*_i32(a,uint32(l0)+8)= -1
*_i32(a,uint32(l0)+20)=k
w= *_i32(a,uint32(l0)+uint32(_consts[133]))
m.T0[w].(func(*base.Module))(m)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:m.G0=c+16
return
c:base.MemoryFill(m,l0+8268,int32(0),int32(516))
g:d= *_i32(a,uint32(l0)+uint32(_consts[134]))
e= *_i32(a,uint32(d)+4)
if e!=0{goto h
}
*_i32(a,uint32(d))=0
i:b= *_i32(a,uint32(l0)+uint32(_consts[135]))
f= *_i32(a,uint32(b)+8)
if f!=0{goto j
}
*_i32(a,uint32(l0)+uint32(_consts[132]))=0
*_i32(a,uint32(b))=b+12
goto d
h: *_i32(a,uint32(l0)+uint32(_consts[134]))=e
Fn38023(m,d)
a=m.M
goto g
j: *_i32(a,uint32(l0)+uint32(_consts[135]))=f
Fn38023(m,b)
a=m.M
goto i
e:o= *_i32(a,uint32(l0)+16)
if o!=0{goto a
}
g= *_i32(a,uint32(l0)+8)
if g<0{goto a
}
p=Fn14041(m,g,2)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
k:r= *_i32(a,uint32(l0)+8)
h=8
s=Fn14031(m,r,c+h,h,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if 0<s{goto k
}
u= *_i32(a,uint32(l0)+8)
j=u
goto f
b:return
}
func Fn14155(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,l,n,o,p,f,q,g,h,r,i,s,j,t,k int32
var u,d,e,v,w int32
var x,y,z,A,B,C,D,E int64
b=m.G0
c=b+ -64
m.G0=c
Fn14153(m,b+-44,b+-60)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn14154(m,b+-44,b+-60,l2,l3)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l4==0{goto b
}
o= *_i32(a,uint32(c)+4)
if o==0{goto b
}
p= *_i32(a,uint32(c)+12)
f=1
q= *_i32(a,uint32(l3)+8)
if base.B2i32(p==f)^base.B2i32(q==f)==base.B2i32(l4==2){goto b
}
g=0
*_i32(a,uint32(c)+60)=g
*_i64(a,uint32(c)+52)=1
*_i32(a,uint32(c)+44)=g
*_i64(a,uint32(c)+36)=12884901889
*_i32(a,uint32(c)+48)=b+ -12
if l4!=1{goto d
}
*_i32(a,uint32(c)+44)=1
j=b+ -44
Fn14156(m,j,j,b+-28)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
k=b+ -60
Fn14156(m,k,k,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b:if l0!=0{goto e
}
f:if l1!=0{goto g
}
c:Fn31597(m,b+-44)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn31597(m,b+-60)
a=m.M
w=m.ExcPending
if w==0{m.G0=c- -64
return
}
a:return
d:h=b+ -44
Fn14156(m,h,h,b+-28)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=b+ -60
Fn14157(m,i,i,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
e:d=b+ -44
x= *_i64(a,uint32(l0)+8)
y= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l0)+8)=y
z= *_i64(a,uint32(l0))
A= *_i64(a,uint32(d))
*_i64(a,uint32(l0))=A
*_i64(a,uint32(d))=z
*_i64(a,uint32(d)+8)=x
goto f
g:e=b+ -60
B= *_i64(a,uint32(l1)+8)
C= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l1)+8)=C
D= *_i64(a,uint32(l1))
E= *_i64(a,uint32(e))
*_i64(a,uint32(l1))=E
*_i64(a,uint32(e))=D
*_i64(a,uint32(e)+8)=B
goto c
goto c
}
func Fn14234(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,v,j,O,k,w,l,n,P,x,Q,y,c,d int32
var z,A,B,C,o,p,D,E,R,S,T,h,e,F,G,U int32
var q,r,s,H,i,I,t,J,K,L,u,N,V,W,X,Y int32
_,_=S,X
b=0
if l0==b{goto d
}
q=l0
r=b
s=b
H=b
e:i=Fn37997(m,q)
a=m.M
I=s+i+1
if uint32(H)<uint32(I){goto f
}
u=r
g:N=u+s
if i!=0{goto h
}
i:V=0
*_u8(a,uint32(N+i))=uint8(V)
return u
d:f=9298737
g=0
Fn37763(m)
a=m.M
v=Fn37989(m,f,61)
a=m.M
if f==v{goto j
}
j=v-f
O=int32(*_u8(a,uint32(j)+uint32(_consts[136])))
if O!=0{c=g
goto a
}
k= *(*int32)(unsafe.Add(a,_consts[137]))
if k==0{c=g
goto a
}
w= *_i32(a,uint32(k))
if w==0{c=g
goto a
}
l=w
n=k+4
k:P=Fn38000(m,f,l,j)
a=m.M
if P==0{goto l
}
m:y= *_i32(a,uint32(n))
if y!=0{l=y
n=n+4
goto k
}
c=g
a:d=c
n:if d==0{goto o
}
z=Fn37997(m,d)
a=m.M
A=z+1
if A!=0{B=A
C=z
goto b
}
h=0
e= -1
F=b
p:if e!=0{goto q
}
r:U=0
*_u8(a,uint32(h+e))=uint8(U)
q=8399991
r=h
s=e
H=F
goto e
b:o=1
p=B<<(uint(o)%32)
if uint32(p)<=uint32(o){goto s
}
D=p
t:E=Fn38022(m,D)
a=m.M
if E!=0{h=E
e=C
F=p
goto p
}
R= *(*int32)(unsafe.Add(a,_consts[138]))
S=Fn37951(m,9722571,24,1,R)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
j:d=0
goto n
u:c=x+1
goto a
l:x=l+j
Q=int32(*_u8(a,uint32(x)))
if Q==61{goto u
}
goto m
o:B=2
C=1
goto b
s:D=o
goto t
c:return 0
q:if d!=0{goto v
}
G=9510092
w:base.MemoryCopy(m,h,G,e)
goto r
v:G=d
goto w
x:W= *(*int32)(unsafe.Add(a,_consts[138]))
X=Fn37951(m,9722571,24,1,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
f:t=1
J=I<<(uint(t)%32)
if uint32(J)<=uint32(t){goto y
}
K=J
z:L=Fn38025(m,r,K)
a=m.M
if L==0{goto x
}
u=L
goto g
y:K=t
goto z
h:base.MemoryCopy(m,N,q,i)
goto i
}
func Fn14369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,i,j,k,l,w,c,n,e,o,f,x,y,b,z,p int32
var g,A,B,C,D,q,r,s,t,u,h,v,E,F,G int32
d= *_i32(a,uint32(l3))
i= *_i32(a,uint32(l4))
if d!=i{goto a
}
b:return 1
a:j=i-d
k= *_i32(a,uint32(l2))
l= *_i32(a,uint32(l1))
if k-l<=j{goto c
}
u=d
h=j
v=l
d:if h!=0{goto e
}
f:E= *_i32(a,uint32(l1))
F= *_i32(a,uint32(l4))
G= *_i32(a,uint32(l3))
*_i32(a,uint32(l1))=E+(F-G)
goto b
c:w= *_i32(a,uint32(l0))
c=w
n=k
g:e=1
o=(n-c)<<(uint(e)%32)
if uint32(o)<=uint32(e){goto h
}
f=o
i:if c!=0{goto j
}
y=Fn38022(m,f)
a=m.M
b=y
k:if b==0{goto l
}
z= *_i32(a,uint32(l2))
p= *_i32(a,uint32(l0))
g=z-p
if g!=0{goto m
}
n:A= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=b+(A-p)
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(l0))
*_i32(a,uint32(l2))=b+(B-C)<<1
*_i32(a,uint32(l0))=b
D= *_i32(a,uint32(l4))
q= *_i32(a,uint32(l3))
r=D-q
s= *_i32(a,uint32(l2))
t= *_i32(a,uint32(l1))
if s-t<=r{c=b
n=s
goto g
}
u=q
h=r
v=t
goto d
h:f=e
goto i
j:x=Fn38025(m,c,f)
a=m.M
b=x
goto k
l:return 0
m:base.MemoryFill(m,b+g,int32(0),g)
goto n
e:base.MemoryCopy(m,v,u,h)
goto f
}
func Fn14371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,e,d,r,h,l,i,s,t,b,u,v,w,x,y,z int32
var A,B,c,f,j,k,n,C,D,E,o,p,q,F int32
g= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l2))
d= *_i32(a,uint32(l0))
r= *_i32(a,uint32(l1))
if d!=r{c=g
f=d
j=e
goto a
}
if g!=e{c=g
f=d
j=e
goto a
}
h=1
l=(e-d)<<(uint(h)%32)
if uint32(l)<=uint32(h){goto b
}
i=l
c:if d!=0{goto d
}
t=Fn38022(m,i)
a=m.M
b=t
e:if b==0{goto f
}
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=b+(u-v)
w= *_i32(a,uint32(l2))
x= *_i32(a,uint32(l0))
*_i32(a,uint32(l2))=b+(w-x)
y= *_i32(a,uint32(l3))
z= *_i32(a,uint32(l0))
*_i32(a,uint32(l3))=b+(y-z)<<1
*_i32(a,uint32(l0))=b
A= *_i32(a,uint32(l3))
B= *_i32(a,uint32(l2))
c=A
f=b
j=B
a:if c==j{goto g
}
h:return 1
b:i=h
goto c
d:s=Fn38025(m,d,i)
a=m.M
b=s
goto e
f:return 0
g:k= *_i32(a,uint32(l1))
if c==k{goto i
}
n=c-k
if n!=0{goto j
}
k:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(l2))
o=D
p=C
q=E
l: *_i32(a,uint32(l2))=q-o+p
F= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=F
goto h
i:o=c
p=f
q=c
goto l
j:base.MemoryCopy(m,f,k,n)
goto k
}
func Fn14447(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,v,F,w,G,j,H,x,I,e,y,k,l,n,i,c int32
var J,o,f,K,p,q,r,s,z,A,d,L,t,g,B,N int32
var u,C,D,E,h int32
b=0
if l0==b{j=b
goto b
}
v=0
F=int32(*_u8(a,uint32(l0)))
if F==v{j=v
goto b
}
w=1
G=Fn37997(m,l0+w)
a=m.M
j=G+w
b:if l1==0{e=b
goto c
}
H=int32(*_u8(a,uint32(l1)))
if H==0{e=b
goto c
}
x=1
I=Fn37997(m,l1+x)
a=m.M
e=I+x
c:y=j-e
if y<0{h=b
goto a
}
k=1
l=l0+k
n=b
h:i=l0+n
c=int32(*_i8(a,uint32(i)))
if 127<uint32(c){o=c
goto d
}
J= *_i32(a,uint32(c<<2)+uint32(_consts[139]))
if J&64==0{o=c
goto d
}
o=c+32
d:f=int32(*_i8(a,uint32(l1)))
if 127<uint32(f){p=f
goto e
}
K= *_i32(a,uint32(f<<2)+uint32(_consts[139]))
if K&64==0{p=f
goto e
}
p=f+32
e:if o==p{goto i
}
C=e
j:if C==0{h=i
goto a
}
D=1
E=n+D
if E!=y+k{l=l+D
n=E
goto h
}
h=0
a:return h
i:q=e
r=l
s=l1+k
z=c
k:if z&255==0{h=i
goto a
}
if q==0{h=i
goto a
}
A=q-1
d=int32(*_i8(a,uint32(r)))
if 127<uint32(d){t=d
goto f
}
L= *_i32(a,uint32(d<<2)+uint32(_consts[139]))
if L&64==0{t=d
goto f
}
t=d+32
f:g=int32(*_i8(a,uint32(s)))
B=1
if 127<uint32(g){u=g
goto g
}
N= *_i32(a,uint32(g<<2)+uint32(_consts[139]))
if N&64==0{u=g
goto g
}
u=g+32
g:if u==t{q=A
r=r+B
s=s+B
z=d
goto k
}
C=A
goto j
}
func Fn14649(m*base.Module,l0 int32)int32{a:=m.M
var b,K,r,L,j,s,N,t,d,O,k,u,v,P,w,e int32
var Q,l,x,y,R,z,f,S,n,A,B,T,C,g,U,o int32
var D,E,V,F,h,W,p,G,H,X,I,i,Y,q,J,c int32
b=0
if l0==b{j=b
goto b
}
K=int32(*_u8(a,uint32(l0)))
if K==0{j=b
goto b
}
r=1
L=Fn37997(m,l0+r)
a=m.M
j=L+r
b:if j!=6{c=b
goto a
}
s=int32(*_i8(a,uint32(l0)))
if uint32(s)<=127{goto o
}
t=0
p:if t!=0{goto c
}
d=int32(*_i8(a,uint32(l0)))
if 127<uint32(d){k=d
goto d
}
O= *_i32(a,uint32(d<<2)+uint32(_consts[139]))
if O&64==0{k=d
goto d
}
k=d+32
d:u=k&255
if uint32(u-97)<6{goto c
}
if u!=0{c=b
goto a
}
c:v=int32(*_i8(a,uint32(l0)+1))
if uint32(v)<=127{goto q
}
w=0
r:if w!=0{goto e
}
e=int32(*_i8(a,uint32(l0)+1))
if 127<uint32(e){l=e
goto f
}
Q= *_i32(a,uint32(e<<2)+uint32(_consts[139]))
if Q&64==0{l=e
goto f
}
l=e+32
f:x=l&255
if uint32(x-97)<6{goto e
}
if x!=0{c=b
goto a
}
e:y=int32(*_i8(a,uint32(l0)+2))
if uint32(y)<=127{goto s
}
z=0
t:if z!=0{goto g
}
f=int32(*_i8(a,uint32(l0)+2))
if 127<uint32(f){n=f
goto h
}
S= *_i32(a,uint32(f<<2)+uint32(_consts[139]))
if S&64==0{n=f
goto h
}
n=f+32
h:A=n&255
if uint32(A-97)<6{goto g
}
if A!=0{c=b
goto a
}
g:B=int32(*_i8(a,uint32(l0)+3))
if uint32(B)<=127{goto u
}
C=0
v:if C!=0{goto i
}
g=int32(*_i8(a,uint32(l0)+3))
if 127<uint32(g){o=g
goto j
}
U= *_i32(a,uint32(g<<2)+uint32(_consts[139]))
if U&64==0{o=g
goto j
}
o=g+32
j:D=o&255
if uint32(D-97)<6{goto i
}
if D!=0{c=b
goto a
}
i:E=int32(*_i8(a,uint32(l0)+4))
if uint32(E)<=127{goto w
}
F=0
x:if F!=0{goto k
}
h=int32(*_i8(a,uint32(l0)+4))
if 127<uint32(h){p=h
goto l
}
W= *_i32(a,uint32(h<<2)+uint32(_consts[139]))
if W&64==0{p=h
goto l
}
p=h+32
l:G=p&255
if uint32(G-97)<6{goto k
}
if G!=0{c=b
goto a
}
k:H=int32(*_i8(a,uint32(l0)+5))
if uint32(H)<=127{goto y
}
I=0
z:if I!=0{goto m
}
i=int32(*_i8(a,uint32(l0)+5))
if 127<uint32(i){q=i
goto n
}
Y= *_i32(a,uint32(i<<2)+uint32(_consts[139]))
if Y&64==0{q=i
goto n
}
q=i+32
n:J=q&255
if uint32(J-97)<6{goto m
}
if J!=0{c=b
goto a
}
m:c=1
a:return c
o:N= *_i32(a,uint32(s<<2)+uint32(_consts[139]))
t=N&1
goto p
q:P= *_i32(a,uint32(v<<2)+uint32(_consts[139]))
w=P&1
goto r
s:R= *_i32(a,uint32(y<<2)+uint32(_consts[139]))
z=R&1
goto t
u:T= *_i32(a,uint32(B<<2)+uint32(_consts[139]))
C=T&1
goto v
w:V= *_i32(a,uint32(E<<2)+uint32(_consts[139]))
F=V&1
goto x
y:X= *_i32(a,uint32(H<<2)+uint32(_consts[139]))
I=X&1
goto z
}
func Fn15036(m*base.Module,l0 int32)int32{a:=m.M
var t,u,v,b,w,x,y,z,A,g,B,h,C,D,E,i int32
var c int32
var j,k,l,d,F,n,o,e,p,q,f,G,r,s int64
t= *_i32(a,uint32(l0)+116)
if t!=0{goto c
}
d:j= *_i64(a,uint32(l0)+96)
k=int64(*_u32(a,uint32(l0)+28))
if j<k{goto e
}
l=k
f:b=base.I32_wrap_i64(l)
if b!=0{goto g
}
h: *_i32(a,uint32(l0)+116)=b
x= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+112)=x
y=Fn15037(m,l0,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+116)
d=base.I64_extend_i32_u(b-A)
F= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=d+F
n= *_i64(a,uint32(l0)+96)
o=n-d
*_i64(a,uint32(l0)+96)=o
g= -1
if y==g{c=g
goto b
}
if d!=n{goto i
}
j:c=0
b:return c
c:u=Fn15037(m,l0,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{c= -1
goto b
}
goto d
a:return 0
e:l=j
goto f
g:w= *_i32(a,uint32(l0)+36)
base.MemoryFill(m,w,int32(0),b)
goto h
i:e=o
k:B= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+112)=B
p=int64(*_u32(a,uint32(l0)+28))
if e<p{goto l
}
q=p
m:h=base.I32_wrap_i64(q)
*_i32(a,uint32(l0)+116)=h
C=Fn15037(m,l0,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+116)
f=base.I64_extend_i32_u(h-E)
G= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=f+G
r= *_i64(a,uint32(l0)+96)
s=r-f
*_i64(a,uint32(l0)+96)=s
i= -1
if C==i{c=i
goto b
}
if f!=r{e=s
goto k
}
goto j
l:q=e
goto m
}
func Fn15131(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,h,l,n,o,b,c,d,p,B,q,r,e,i,j,k int32
var s,t,u,v,w,x,y,z,A,f int32
g= -1
if l1==0{f=g
goto a
}
if l2==0{f=g
goto a
}
if l4==0{f=g
goto a
}
if l3==0{goto e
}
l= *_i32(a,uint32(l4))
if l<=0{j=l3
k=l1
goto b
}
n= *_i32(a,uint32(l2))
if n<=0{goto f
}
o=l3+l
b=l3
c=l1
g:d=int32(*_i8(a,uint32(b)))
if d<0{goto h
}
q=b
r=d
i: *_u8(a,uint32(c))=uint8(r)
e=q+1
if uint32(e)<uint32(o){goto j
}
j=e
k=c+1
b:s=k-l1
y=j
z=s
A=s
k: *_i32(a,uint32(l2))=z
*_i32(a,uint32(l4))=y-l3
f=A
a:return f
e:h=0
*_i32(a,uint32(l4))=h
*_i32(a,uint32(l2))=h
return h
c:y=v
z=w-l1
A=x
goto k
d:v=t
w=u
x= -3
goto c
f:t=l3
u=l1
goto d
h:p= -2
if d&p!= -62{v=b
w=c
x=p
goto c
}
if o-b<2{j=b
k=c
goto b
}
B=int32(*_u8(a,uint32(b)+1))
q=b+1
r=B&63|d<<6
goto i
j:i=c+1
if uint32(n+l1)<=uint32(i){t=e
u=i
goto d
}
b=e
c=i
goto g
}
func Fn15165(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,c,d,b,p,e,q,r,s,f,t,u,g,v int32
var w,h,x,y,i,z,j,A,B,k,C,D,E,F int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
if l0!=0{goto f
}
g:F=m.G0
m.G0=F+32
return
e:base.Wasm_trap_unreachable()
for{}
f:c= *_i32(a,uint32(l0))
if c!=0{goto h
}
i:k= *_i32(a,uint32(l0)+12)
if k!=0{goto j
}
c:D= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[D].(func(*base.Module,int32))(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto g
h:d= *_i32(a,uint32(l0)+4)
if d!=0{goto k
}
j=c
l:A= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[A].(func(*base.Module,int32))(m,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto i
k:b=c
m:p= *_i32(a,uint32(b))
if p==0{goto b
}
if l1==0{goto d
}
e= *_i32(a,uint32(b+16))
if e==0{goto d
}
q= *_i32(a,uint32(b+4))
m.T0[l1].(func(*base.Module,int32,int32))(m,e,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d:s= *_i32(a,uint32(l0)+12)
if s!=0{goto b
}
f= *_i32(a,uint32(b+4))
if f!=0{goto n
}
o:g= *_i32(a,uint32(b+8))
if g!=0{goto p
}
q:h= *_i32(a,uint32(b+12))
if h==0{goto b
}
x= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[x].(func(*base.Module,int32))(m,h)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:i=b+20
if uint32(i)<uint32(c+d*20){b=i
goto m
}
z= *_i32(a,uint32(l0))
j=z
goto l
a:return
n:t= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[t].(func(*base.Module,int32))(m,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto o
p:v= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[v].(func(*base.Module,int32))(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto q
j:Fn15097(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
goto c
}
func Fn15200(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,i,j,k,f,l,n,c,o,p,q,r,g,s,e int32
var h,t int32
d=m.G0
b=d+ -64
m.G0=b
i= *_i32(a,uint32(l0)+28)
if i!=1{goto f
}
g: *_i32(a,uint32(b))=l1
f=0
Fn15275(m,l0,1,26,3,l1,f,f,f,9766928,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
b: *_i32(a,uint32(l0)+100)=0
m.G0=b- -64
return
c:n= *_i32(a,uint32(l0)+104)
if n!=0{goto h
}
p= *_i32(a,uint32(l0)+276)
if p&-9==0{goto i
}
d: *_i32(a,uint32(b)+32)=l1
g=0
Fn15275(m,l0,1,27,2,l1,g,g,g,9766928,d+-32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
f:j= *_i32(a,uint32(l0)+88)
if j!=0{goto c
}
k= *_i32(a,uint32(l0)+92)
if k!=0{goto c
}
goto g
a:return
h:c=0
*_i32(a,uint32(l0)+100)=c
*_i32(a,uint32(b)+52)=c
*_i32(a,uint32(b)+48)=l1
Fn15275(m,l0,4,26,2,l1,c,c,c,9766928,d+-16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto b
e:e=0
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=l1
h=1
Fn15275(m,l0,h,27,h,l1,e,e,e,9766928,d+-48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
i:q= *_i32(a,uint32(l0)+16)
if q==0{goto e
}
r=int32(*_u8(a,uint32(l0)+362))
if r&128!=0{goto e
}
goto d
goto d
}
func Fn15245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,l,i,c,n,o,j,p,q,r,e,s,k,t,f,u int32
var g,v,h,d,w int32
b= *_i32(a,uint32(l0)+192)
l= *_i32(a,uint32(l0)+188)
if b<=l{goto d
}
k= *_i32(a,uint32(l0)+344)
if k!=0{g=k
goto c
}
t= *(*int32)(unsafe.Add(a,_consts[142]))
f=m.T0[t].(func(*base.Module,int32)int32)(m,b<<4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+344)=f
if f==0{goto b
}
g=f
c:v= *_i32(a,uint32(l0)+196)
h= *_i32(a,uint32(l0)+188)
*_i32(a,uint32(v+h<<2))=l1
*_i32(a,uint32(l0)+188)=h+1
d=g+h<<4
*_i32(a,uint32(d)+12)=l5
*_i32(a,uint32(d)+8)=l4
*_i32(a,uint32(d)+4)=l3
*_i32(a,uint32(d))=l2
*_i32(a,uint32(l0)+184)=l1
return
b:Fn15273(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return
d:if b<=0{goto e
}
if 107374182<uint32(b){goto b
}
i=1
c=int32(uint32(b+i)>>(uint(i)%32))+b
f:n= *_i32(a,uint32(l0)+196)
o= *(*int32)(unsafe.Add(a,_consts[141]))
j=m.T0[o].(func(*base.Module,int32,int32)int32)(m,n,c<<2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if j==0{goto b
}
*_i32(a,uint32(l0)+196)=j
q= *_i32(a,uint32(l0)+344)
r= *(*int32)(unsafe.Add(a,_consts[141]))
e=m.T0[r].(func(*base.Module,int32,int32)int32)(m,q,c<<4)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e==0{goto b
}
*_i32(a,uint32(l0)+192)=c
*_i32(a,uint32(l0)+344)=e
g=e
goto c
e:c=10
goto f
a:return
}
func Fn15296(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,o,p,b,q,r,e,f,s,t,g,u,h,v,w int32
var i,j,x,k,y,z,A,d,B int32
var c int64
l=m.G0
n=m.G4
if l-n<65536{goto f
}
o=m.G0
m.G0=o-32
p= *(*int32)(unsafe.Add(a,_consts[142]))
b=m.T0[p].(func(*base.Module,int32)int32)(m,68)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto g
}
c=0
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+60)=c
*_i64(a,uint32(b)+52)=c
*_i64(a,uint32(b)+44)=c
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=l0
*_i64(a,uint32(b)+28)=4294967297
e= *_i32(a,uint32(l0)+16)
if e==0{goto c
}
if b==0{goto c
}
f= *_i32(a,uint32(e))
*_i32(a,uint32(b)+16)=f
*_i32(a,uint32(b)+12)=f
s= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+20)=f+s
c:if l1==0{goto h
}
t= *(*int32)(unsafe.Add(a,_consts[143]))
g=m.T0[t].(func(*base.Module,int32)int32)(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+4)=g
if g!=0{goto i
}
h= *_i32(a,uint32(b)+48)
if h!=0{goto j
}
k:i= *_i32(a,uint32(b)+40)
if i==0{goto d
}
j= *_i32(a,uint32(b)+12)
if j==0{goto d
}
m.T0[i].(func(*base.Module,int32))(m,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d:k= *_i32(a,uint32(b))
if k!=0{goto l
}
e:z= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[z].(func(*base.Module,int32))(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
d=0
b:B=m.G0
m.G0=B+32
return d
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:Fn15548(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=0
goto b
h:d=b
goto b
i:d=b
goto b
j:v= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[v].(func(*base.Module,int32))(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto k
l:Fn15548(m,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
goto e
}
func Fn15384(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,b,s,t,f,h,i,j,g,u,v,w,x,y,z,A int32
var c,k,l,n,B,o,p,q,C,e,D,E,F,G,H,I int32
var d int64
if l1!=0{goto f
}
g:return 0
f:r= *(*int32)(unsafe.Add(a,_consts[142]))
b=m.T0[r].(func(*base.Module,int32)int32)(m,60)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if b==0{goto h
}
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b))=d
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+4)=5
t=int32(*_u8(a,uint32(l1)))
if t==38{goto i
}
z=Fn15578(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
c: *_i32(a,uint32(b)+8)=c
if c!=0{goto j
}
Fn15359(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
h:goto g
a:return 0
i:f=l1+1
if f==0{goto k
}
h=Fn37997(m,f)
a=m.M
i=0
if i<h{goto l
}
j=i
m:g=j
n:u=int32(*_u8(a,uint32(l1+g)))
if u==59{goto o
}
x=Fn15577(m,f,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
goto c
k:g=0
goto n
l:j=h
goto m
o:v=Fn15577(m,f,g-1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c=v
goto c
j:if l0==0{goto b
}
k= *_i32(a,uint32(l0)+44)
if k==0{goto d
}
l= *_i32(a,uint32(k)+48)
if l==0{goto d
}
n=Fn15177(m,l,c)
a=m.M
if n!=0{e=n
goto e
}
d:B= *_i32(a,uint32(l0)+40)
if B==1{goto b
}
o= *_i32(a,uint32(l0)+48)
if o==0{goto b
}
p= *_i32(a,uint32(o)+48)
if p==0{goto b
}
q=Fn15177(m,p,c)
a=m.M
if q!=0{e=q
goto e
}
b:C=Fn15111(m,c)
a=m.M
e=C
e:if e!=0{goto p
}
q:E= *(*int32)(unsafe.Add(a,_consts[144]))
if E==0{goto r
}
F= *(*int32)(unsafe.Add(a,_consts[145]))
if F==0{goto s
}
G= *(*int32)(unsafe.Add(a,_consts[145]))
m.T0[G].(func(*base.Module,int32))(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return b
p: *_i32(a,uint32(b)+16)=e
*_i32(a,uint32(b)+12)=e
D= *_i32(a,uint32(e)+40)
*_i32(a,uint32(b)+40)=D
goto q
r:return b
s:return b
}
func Fn15455(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,b,j,V,v,e,k,W,l,w,x,y,z,A,B,c int32
var n,X,o,C,D,E,F,Y,G,H,f,p,Z,q,I,J int32
var K,L,N,O,d,r,aa,s,P,Q,R,ab,S,ac,ad,ae int32
var g,h,T,af,ag,ah,ai,aj,t,u,i int32
U=m.G0
b=U-16
m.G0=b
j= *_i32(a,uint32(l1))
V=int32(*_u8(a,uint32(j)))
if V!=47{goto q
}
*_i32(a,uint32(b)+12)=j+1
v=b+12
e= *_i32(a,uint32(v))
k=int32(*_u8(a,uint32(e)))
W=Fn15456(m,l0,e)
a=m.M
if W!=0{goto a
}
l=k-33
if 31<uint32(l){goto b
}
if int32(1)<<(uint(l)%32)&-1778380823!=0{goto a
}
if l!=4{goto b
}
w=int32(*_u8(a,uint32(e)+1))
if uint32((w-48)&255)<10{goto j
}
switch w&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto j
default:}
b:E=1
r:if E!=0{goto k
}
s:F= *_i32(a,uint32(b)+12)
Y=int32(*_u8(a,uint32(F)))
if Y!=47{goto k
}
G=1
*_i32(a,uint32(b)+12)=F+G
H=b+12
f= *_i32(a,uint32(H))
p=int32(*_u8(a,uint32(f)))
Z=Fn15456(m,l0,f)
a=m.M
if Z!=0{goto c
}
q=p-33
if 31<uint32(q){goto d
}
if int32(1)<<(uint(q)%32)&-1778380823!=0{goto c
}
if q!=4{goto d
}
I=int32(*_u8(a,uint32(f)+1))
if uint32((I-48)&255)<10{goto l
}
switch I&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto l
default:}
d:R=0
t:if R==0{goto s
}
i=G
i:m.G0=b+16
return i
q:i=1
goto i
k:if l0==0{goto u
}
S= *_i32(a,uint32(l0)+24)
if S!=0{goto v
}
g=j
w:h= *_i32(a,uint32(b)+12)
if g!=h{goto x
}
*_i32(a,uint32(l0)+24)=0
u=h
m: *_i32(a,uint32(l1))=u
i=0
goto i
a:y=0
if k==y{goto b
}
z=e
A=k
y:if A==37{goto z
}
B=1
A:c=z+B
n=int32(*_u8(a,uint32(c)))
X=Fn15456(m,l0,c)
a=m.M
if X!=0{goto e
}
o=n-33
if 31<uint32(o){goto f
}
if int32(1)<<(uint(o)%32)&-1778380823!=0{goto e
}
if o!=4{goto f
}
C=int32(*_u8(a,uint32(c)+1))
if uint32((C-48)&255)<10{goto n
}
switch C&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto n
default:}
f: *_i32(a,uint32(v))=c
E=0
goto r
j:x=int32(*_u8(a,uint32(e)+2))
if uint32((x-48)&255)<10{goto a
}
switch x&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto a
default:goto b
}
z:B=3
goto A
e:if y!=n{z=c
A=n
goto y
}
goto f
n:D=int32(*_u8(a,uint32(c)+2))
if uint32((D-48)&255)<10{goto e
}
switch D&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto e
default:goto f
}
c:K=0
if p==K{goto d
}
L=f
N=p
B:if N==37{goto C
}
O=1
D:d=L+O
r=int32(*_u8(a,uint32(d)))
aa=Fn15456(m,l0,d)
a=m.M
if aa!=0{goto g
}
s=r-33
if 31<uint32(s){goto h
}
if int32(1)<<(uint(s)%32)&-1778380823!=0{goto g
}
if s!=4{goto h
}
P=int32(*_u8(a,uint32(d)+1))
if uint32((P-48)&255)<10{goto o
}
switch P&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto o
default:}
h: *_i32(a,uint32(H))=d
R=0
goto t
l:J=int32(*_u8(a,uint32(f)+2))
if uint32((J-48)&255)<10{goto c
}
switch J&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto c
default:goto d
}
C:O=3
goto D
g:if K!=r{L=d
N=r
goto B
}
goto h
o:Q=int32(*_u8(a,uint32(d)+2))
if uint32((Q-48)&255)<10{goto g
}
switch Q&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto g
default:goto h
}
u:ab= *_i32(a,uint32(b)+12)
u=ab
goto m
v:ac= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[ac].(func(*base.Module,int32))(m,S)
a=m.M
ad=m.ExcPending
if ad==0{ae= *_i32(a,uint32(l1))
g=ae
goto w
}
p:return 0
x:T=h-g
af=int32(*_u8(a,uint32(l0)+36))
if af&2!=0{goto E
}
ai=Fn15458(m,g,T)
a=m.M
aj=m.ExcPending
if aj!=0{goto p
}
t=ai
F: *_i32(a,uint32(l0)+24)=t
if t!=0{u=h
goto m
}
i= -1
goto i
E:ag=Fn15577(m,g,T)
a=m.M
ah=m.ExcPending
if ah!=0{goto p
}
t=ag
goto F
}
func Fn15645(m*base.Module,l0 int32){a:=m.M
var l,g,c,n,o,p,q,r,s,b,d,t,u,e,v,f int32
var w,h,i,j,k,x,y,z,A,B int32
_=q
l=int32(*_u8(a,uint32(l0)+362))
if l&8!=0{goto e
}
g=10000000
f:c= *_i32(a,uint32(l0)+36)
n=int32(*_u8(a,uint32(c)+52))
if n&64!=0{b=c
goto c
}
o= *_i32(a,uint32(c)+20)
p= *_i32(a,uint32(c)+16)
if 1<o-p{b=c
goto c
}
q=Fn15280(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+36)
b=s
c:d= *_i32(a,uint32(b)+16)
t=int32(*_u8(a,uint32(d)))
switch t-45{case 0:goto g
default:case 17:e=1
goto d
}
h:f=Fn15643(m,l0,24091836,1,0,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if f==0{goto i
}
h=f
i=f
j:j= *_i32(a,uint32(l0))
if j==0{goto b
}
k= *_i32(a,uint32(j)+80)
if k==0{goto b
}
x= *_i32(a,uint32(l0)+212)
if x!=0{goto b
}
y= *_i32(a,uint32(l0)+4)
m.T0[k].(func(*base.Module,int32,int32))(m,y,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:A= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[A].(func(*base.Module,int32))(m,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i:return
e:g=1000000000
goto f
a:return
d: *_i32(a,uint32(b)+16)=e+d
v= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=v+e
h=9844351
i=0
goto j
g:u=int32(*_u8(a,uint32(d)+1))
if u!=62{goto h
}
e=2
goto d
}
func Fn15745(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,d,i,p,j,q,r,f,e,g,s,k,t,b,l,u int32
var v,n,w,x,y,z,A,h,B,C,c int32
o=m.G0
d=o-160
m.G0=d
i= -1
if l0==0{c=i
goto a
}
p= *_i32(a,uint32(l0)+8)
if p==0{c=i
goto a
}
j= *_i32(a,uint32(l0))
if j!=0{c=j
goto a
}
if l2==0{goto d
}
f=Fn37997(m,l2)
a=m.M
e=Fn37997(m,l1)
a=m.M
g=f+e
if g<149{b=d
goto c
}
s= *(*int32)(unsafe.Add(a,_consts[142]))
k=m.T0[s].(func(*base.Module,int32)int32)(m,g+2)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if k!=0{b=k
goto c
}
*_i32(a,uint32(l0))= -5
c= -1
a:m.G0=d+160
return c
d:q=Fn15742(m,l0,l1,l3,0)
a=m.M
r=m.ExcPending
if r==0{c=q
goto a
}
b:return 0
c:if e!=0{goto e
}
f:l=e+b
u=124
*_u8(a,uint32(l))=uint8(u)
if f!=0{goto g
}
h:v=0
*_u8(a,uint32(b+g+1))=uint8(v)
n= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(n)+40)
if w!=0{goto i
}
z=Fn15742(m,l0,b,l3,1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
h=z
j:if b==d{c=h
goto a
}
B= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[B].(func(*base.Module,int32))(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
c=h
goto a
e:base.MemoryCopy(m,b,l1,e)
goto f
g:base.MemoryCopy(m,l+1,l2,f)
goto h
i:x=Fn15743(m,l0,n,b,l3)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
h=x
goto j
}
func Fn15862(m*base.Module,l0 int32)int32{a:=m.M
var ao,ap,aq,x,n,ar,d,as,at,au,y,o,av,aw,ax,z int32
var p,A,B,C,q,D,E,i,ay,F,G,az,H,I,g,aA int32
var J,b,aB,aC,aD,K,r,aE,aF,aG,L,s,N,O,P,t int32
var Q,R,j,aH,S,T,aI,U,V,e,aJ,W,X,c,aK,aL int32
var aM,Y,u,aN,aO,aP,Z,v,aa,ab,ac,w,ad,ae,k,aQ int32
var af,ag,aR,ah,ai,f,aS,aj,l,aT,ak,al,aU,am,an,h int32
var aV int32
ao=m.G0
ap=m.G4
if ao-ap<65536{goto u
}
aq=m.G0
m.G0=aq-32
if l0==0{h= -1
goto a
}
x=1
n=int32(*_u16(a,uint32(l0)+50))
if n&x!=0{h=x
goto a
}
if n&2!=0{h=0
goto a
}
ar= *_i32(a,uint32(l0))
switch ar+1{case 0,11,12,13,14,17:goto v
case 1,4:ak=n
goto m
case 2,3,5,6,7,8,9,10:goto e
default:h= -1
case 18:goto w
case 19,20,21:goto x
}
a:aV=m.G0
m.G0=aV+32
return h
u:base.Wasm_trap_unreachable()
for{}
n: *_u16(a,uint32(l0)+50)=uint16(an)
h=am
goto a
e:aU=int32(*_u16(a,uint32(l0)+50))
am=0
an=aU|2
goto n
m:al=1
am=al
an=ak|al
goto n
i:switch l{case 0:goto e
case 1:goto y
default:h=l
goto a
}
x:X= *_i32(a,uint32(l0)+24)
if X==0{h=1
goto a
}
c=X
z:aK=m.G0
aL=m.G4
if aK-aL<65536{goto A
}
aM=m.G0
m.G0=aM-32
if c==0{f= -1
goto b
}
Y=1
u=int32(*_u16(a,uint32(c)+50))
if u&Y!=0{f=Y
goto b
}
if u&2!=0{f=0
goto b
}
aN= *_i32(a,uint32(c))
switch aN+1{case 0,11,12,13,14,17:goto B
case 1,4:af=u
goto o
case 2,3,5,6,7,8,9,10:goto f
default:f= -1
case 18:goto C
case 19,20,21:goto D
}
b:aS=m.G0
m.G0=aS+32
if f!=1{l=f
goto i
}
aj= *_i32(a,uint32(c)+32)
if aj!=0{c=aj
goto z
}
h=1
goto a
w:J= *_i32(a,uint32(l0)+24)
if J==0{goto e
}
b=J
E:aB=m.G0
aC=m.G4
if aB-aC<65536{goto F
}
aD=m.G0
m.G0=aD-32
if b==0{e= -1
goto c
}
K=1
r=int32(*_u16(a,uint32(b)+50))
if r&K!=0{e=K
goto c
}
if r&2!=0{e=0
goto c
}
aE= *_i32(a,uint32(b))
switch aE+1{case 0,11,12,13,14,17:goto G
case 1,4:S=r
goto p
case 2,3,5,6,7,8,9,10:goto g
default:e= -1
case 18:goto H
case 19,20,21:goto I
}
c:aJ=m.G0
m.G0=aJ+32
if e!=0{l=e
goto i
}
W= *_i32(a,uint32(b)+32)
if W!=0{b=W
goto E
}
goto e
v:d= *_i32(a,uint32(l0)+24)
as=m.G0
at=m.G4
if as-at<65536{goto J
}
au=m.G0
m.G0=au-32
if d==0{g= -1
goto d
}
y=1
o=int32(*_u16(a,uint32(d)+50))
if o&y!=0{g=y
goto d
}
if o&2!=0{g=0
goto d
}
av= *_i32(a,uint32(d))
switch av+1{case 0,11,12,13,14,17:goto K
case 1,4:F=o
goto q
case 2,3,5,6,7,8,9,10:goto h
default:g= -1
case 18:goto L
case 19,20,21:goto M
}
d:aA=m.G0
m.G0=aA+32
l=g
goto i
J:base.Wasm_trap_unreachable()
for{}
r: *_u16(a,uint32(d)+50)=uint16(I)
g=H
goto d
h:az=int32(*_u16(a,uint32(d)+50))
H=0
I=az|2
goto r
q:G=1
H=G
I=F|G
goto r
j:switch i{case 0:goto h
case 1:goto N
default:g=i
goto d
}
M:C= *_i32(a,uint32(d)+24)
if C==0{g=1
goto d
}
q=C
O:D=Fn15862(m,q)
a=m.M
if D!=1{i=D
goto j
}
E= *_i32(a,uint32(q)+32)
if E!=0{q=E
goto O
}
g=1
goto d
L:z= *_i32(a,uint32(d)+24)
if z==0{goto h
}
p=z
P:A=Fn15862(m,p)
a=m.M
if A!=0{i=A
goto j
}
B= *_i32(a,uint32(p)+32)
if B!=0{p=B
goto P
}
goto h
K:aw= *_i32(a,uint32(d)+24)
ax=Fn15862(m,aw)
a=m.M
i=ax
goto j
N:ay=int32(*_u16(a,uint32(d)+50))
F=ay
goto q
F:base.Wasm_trap_unreachable()
for{}
s: *_u16(a,uint32(b)+50)=uint16(V)
e=U
goto c
g:aI=int32(*_u16(a,uint32(b)+50))
U=0
V=aI|2
goto s
p:T=1
U=T
V=S|T
goto s
k:switch j{case 0:goto g
case 1:goto Q
default:e=j
goto c
}
I:P= *_i32(a,uint32(b)+24)
if P==0{e=1
goto c
}
t=P
R:Q=Fn15862(m,t)
a=m.M
if Q!=1{j=Q
goto k
}
R= *_i32(a,uint32(t)+32)
if R!=0{t=R
goto R
}
e=1
goto c
H:L= *_i32(a,uint32(b)+24)
if L==0{goto g
}
s=L
S:N=Fn15862(m,s)
a=m.M
if N!=0{j=N
goto k
}
O= *_i32(a,uint32(s)+32)
if O!=0{s=O
goto S
}
goto g
G:aF= *_i32(a,uint32(b)+24)
aG=Fn15862(m,aF)
a=m.M
j=aG
goto k
Q:aH=int32(*_u16(a,uint32(b)+50))
S=aH
goto p
A:base.Wasm_trap_unreachable()
for{}
t: *_u16(a,uint32(c)+50)=uint16(ai)
f=ah
goto b
f:aR=int32(*_u16(a,uint32(c)+50))
ah=0
ai=aR|2
goto t
o:ag=1
ah=ag
ai=af|ag
goto t
l:switch k{case 0:goto f
case 1:goto T
default:f=k
goto b
}
D:ac= *_i32(a,uint32(c)+24)
if ac==0{f=1
goto b
}
w=ac
U:ad=Fn15862(m,w)
a=m.M
if ad!=1{k=ad
goto l
}
ae= *_i32(a,uint32(w)+32)
if ae!=0{w=ae
goto U
}
f=1
goto b
C:Z= *_i32(a,uint32(c)+24)
if Z==0{goto f
}
v=Z
V:aa=Fn15862(m,v)
a=m.M
if aa!=0{k=aa
goto l
}
ab= *_i32(a,uint32(v)+32)
if ab!=0{v=ab
goto V
}
goto f
B:aO= *_i32(a,uint32(c)+24)
aP=Fn15862(m,aO)
a=m.M
k=aP
goto l
T:aQ=int32(*_u16(a,uint32(c)+50))
af=aQ
goto o
y:aT=int32(*_u16(a,uint32(l0)+50))
ak=aT
goto m
}
func Fn15932(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,k,s,c,t,e,u,b,d,l,v,n,g,w int32
var x,h,y,z,i,o,f,A,j,B int32
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
k= *_i32(a,uint32(l0))
if k==0{goto e
}
b=k
f:d= *_i32(a,uint32(b)+8)
l= *_i32(a,uint32(b)+4)
if l<d{goto g
}
if 0<d{goto h
}
g=l1
i:w= *_i32(a,uint32(b))
x= *(*int32)(unsafe.Add(a,_consts[141]))
h=m.T0[x].(func(*base.Module,int32,int32)int32)(m,w,g<<2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if h==0{goto b
}
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b))=h
z= *_i32(a,uint32(b)+4)
i=z
o=h
j: *_i32(a,uint32(b)+4)=i+1
*_i32(a,uint32(o+i<<2))=l2
j=0
c:B=m.G0
m.G0=B+32
return j
d:base.Wasm_trap_unreachable()
for{}
e:s= *(*int32)(unsafe.Add(a,_consts[142]))
c=m.T0[s].(func(*base.Module,int32)int32)(m,12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if c==0{goto k
}
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
*_i32(a,uint32(l0))=c
b=c
goto f
a:return 0
k:e=0
Fn15147(m,e,e,e,16,e)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0))=0
j= -1
goto c
b:f=0
Fn15147(m,f,f,f,16,f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j= -1
goto c
g:v= *_i32(a,uint32(b))
i=l
o=v
goto j
h:if 536870911<uint32(d){goto b
}
n=1
g=int32(uint32(d+n)>>(uint(n)%32))+d
goto i
}
func Fn16013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,e,b,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,d int32
c=0
if l0==c{d=c
goto b
}
if l1==0{d=c
goto b
}
e= *(*int32)(unsafe.Add(a,_consts[142]))
b=m.T0[e].(func(*base.Module,int32)int32)(m,20)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+12)=0
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b))=l2
l= *_i32(a,uint32(l0)+28)
n= *_i32(a,uint32(l)+16)
o=Fn15932(m,n+48,10,b)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o<0{goto e
}
if 7<uint32(l2){goto c
}
x= *_i32(a,uint32(l0)+28)
y=Fn15932(m,x+20,10,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if 0<=y{goto c
}
*_i32(a,uint32(l0)+16)=2
A= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=A+1
B= *_i32(a,uint32(l0)+24)
C= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0)+4)
Fn15147(m,B,C,D,16,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c:d=b
b:return d
a:return 0
d: *_i32(a,uint32(l0)+16)=2
g= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=g+1
h= *_i32(a,uint32(l0)+24)
i= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+4)
Fn15147(m,h,i,j,16,0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return 0
e: *_i32(a,uint32(l0)+16)=2
q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=q+1
r= *_i32(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+8)
t= *_i32(a,uint32(l0)+4)
Fn15147(m,r,s,t,16,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[140]))
m.T0[v].(func(*base.Module,int32))(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
return 0
}
func Fn16283(m*base.Module,l0 int32)int32{a:=m.M
var c,k,l,b,n,o,p,q,r,s,t,g,u,v,d,w int32
var x,y,h,z,i,e int32
var j,A,f int64
c=0
if l0==c{e=c
goto a
}
k= *_i32(a,uint32(l0))
if k!=0{e=c
goto a
}
Fn16659(m,l0+2708)
a=m.M
l=m.ExcPending
if l!=0{goto b
}
b= *_i32(a,uint32(l0)+940)
if b!=0{goto e
}
f:w=Fn16324(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{e=c
goto a
}
y= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(y))
if h==131071{goto g
}
z=int32(*_u8(a,uint32(l0)+2009))
if z&128!=0{goto h
}
*_i32(a,uint32(l0)+36)=h
c:e=1
a:return e
b:return 0
e:n= *_i32(a,uint32(b)+280)
o= *_i32(a,uint32(b)+284)
p= *_i32(a,uint32(b)+276)
q= *_i32(a,uint32(b)+272)
r= *_i32(a,uint32(b)+376)
Fn16282(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+940)
g=0
base.MemoryFill(m,t,g,int32(384))
u= *_i32(a,uint32(l0)+940)
*_i32(a,uint32(u)+376)=r
j=0
if l0==g{f=j
goto d
}
v= *_i32(a,uint32(l0))
if v!=0{f=j
goto d
}
A= *_i64(a,uint32(l0)+2008)
f=A
d:d= *_i32(a,uint32(l0)+940)
if f&4096!=0{goto i
}
j: *_i32(a,uint32(d)+276)=p
*_i32(a,uint32(d)+272)=q
goto f
i: *_i32(a,uint32(d)+280)=n
*_i32(a,uint32(d)+284)=o
goto j
g: *_i32(a,uint32(l0)+36)=65277
goto c
h:i=256
*_i32(a,uint32(l0)+2036)=i
*_i32(a,uint32(l0)+36)=i
goto c
}
func Fn16333(m*base.Module,l0 int32)int32{a:=m.M
var h,l,n,o,f,p,q,d,r,s,t,e,g,i,u,v int32
var w,x,y,z,A,c,B,C,D,E,j,F,k,G,b int32
_=D
h=0
l=m.G0
n=m.G4
if l-n<65536{goto g
}
o=m.G0
f=o-16
m.G0=f
if l0==0{b=h
goto a
}
p= *_i32(a,uint32(l0))
if p!=0{b=h
goto a
}
q= *_i32(a,uint32(l0)+68)
if q==0{goto h
}
i: *_i32(a,uint32(l0)+72)=3
b=1
a:m.G0=f+16
return b
g:base.Wasm_trap_unreachable()
for{}
j:g= *_i32(a,uint32(l0)+72)
if g&1==0{goto k
}
w= *_i32(a,uint32(l0)+312)
if 0<w{goto l
}
if g&2!=0{goto b
}
c=0
B= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(B)+72)
D=m.T0[C].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,c,c,c,c,c,f+12)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
j= *_i32(a,uint32(l0)+72)
if j&2!=0{k=j
goto e
}
b= -1
goto a
h:d=0
if l0==d{e=d
goto d
}
r= *_i32(a,uint32(l0))
if r!=0{e=d
goto d
}
s= *_i32(a,uint32(l0)+116)
if s!=0{e=d
goto d
}
t= *_i32(a,uint32(l0)+96)
e=base.B2i32(t==0)
d:if e==0{goto j
}
goto i
e:if k!=3{goto f
}
G= *_i32(a,uint32(l0)+312)
if G!=0{goto f
}
b=1
goto a
b:F= *_i32(a,uint32(l0)+72)
k=F
goto e
k:i=1
*_i32(a,uint32(l0)+72)=g|i
Fn16348(m,l0,i,0)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
v= *_i32(a,uint32(l0)+312)
if v<=0{goto b
}
b= -1
goto a
c:return 0
l:x= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(x)+80)
z=m.T0[y].(func(*base.Module,int32)int32)(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z== -1{b= -1
goto a
}
goto b
f:b=0
goto a
}
func Fn16548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,v,b,w,d,l,h,n,x,i,j,o,p,c,e,q int32
var r,s,y,z,g,A,B,t,u,f int32
k=0
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=k
if l0!=0{goto d
}
e: *_i32(a,uint32(l4))=80
f= -1
b:m.G0=b+16
return f
f:d=0
l=b+8
*_i32(a,uint32(l))=d
h= *_i32(a,uint32(l0)+720)
if h==d{i=d
goto c
}
n= *_i32(a,uint32(h)+12)
if n==0{i=d
goto c
}
*_i32(a,uint32(b+12))=n
x= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l))=x
i=1
c:if i==0{f=d
goto b
}
j=0
*_i32(a,uint32(l2))=j
*_i32(a,uint32(l3))=j
o= *_i32(a,uint32(b)+12)
if o==j{goto a
}
p= *_i32(a,uint32(b)+8)
if p<=0{goto a
}
c=o
e=p
g:q=0
if e==q{f=q
goto b
}
if uint32(e)<6{goto a
}
if e&-2==6{goto a
}
r=8
s=e-r
y=int32(*_u8(a,uint32(c)+7))
z=int32(*_u8(a,uint32(c)+6))
g=y|z<<(uint(r)%32)
if uint32(s)<uint32(g){goto a
}
A=int32(*_u8(a,uint32(c)+4))
B=int32(*_u8(a,uint32(c)+5))
t=8
u=c+t
if B|A<<(uint(t)%32)!=l1{c=u+g
e=s-g
goto g
}
*_i32(a,uint32(l3))=g
*_i32(a,uint32(l2))=u
f=1
goto b
d:w= *_i32(a,uint32(l0))
if w==0{goto f
}
goto e
a: *_i32(a,uint32(l4))=80
f= -1
goto b
}
func Fn16674(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,r,f,g,h,s,t,i,u,b,v,j,k,c,w,x int32
var l,n,y,d,z,o,A,B,p,q,C int32
e= *_i32(a,uint32(l0)+1896)
r= *_i32(a,uint32(l0)+60)
if r==0{goto c
}
b= *_i32(a,uint32(l0)+uint32(_consts[147]))
v= *_i32(a,uint32(l0)+2232)
if v==2{goto d
}
c=b
e:if c!=0{d=c
goto b
}
f:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9135179,159,8807110)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if l3!=0{goto g
}
l=10
h:n=0
Fn16899(m,l0,l,164,n,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return 0
b:z= *_i32(a,uint32(l0)+uint32(_consts[146]))
o=z+l1
if uint64(base.I64_extend_i32_u(d)+base.I64_extend_i32_u(l2))<uint64(base.I64_extend_i32_u(o)){goto i
}
*_i32(a,uint32(l0)+uint32(_consts[146]))=o
return 1
c:f= *_i32(a,uint32(e)+756)
if f!=0{d=f
goto b
}
g= *_i32(a,uint32(l0)+1900)
if g!=0{goto j
}
k:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9135179,132,9142873)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto f
j:h= *_i32(a,uint32(g)+756)
if h!=0{d=h
goto b
}
goto k
a:return 0
d:j= *_i32(a,uint32(e)+756)
if uint32(b)<uint32(j){goto l
}
k=j
m:c=k
goto e
l:k=b
goto m
g:l=80
goto h
i:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9135179,168,8807110)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l3!=0{goto n
}
p=10
o:q=0
Fn16899(m,l0,p,164,q,q)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
n:p=80
goto o
}
func Fn16701(m*base.Module,l0 int32)int32{a:=m.M
var q,r,s,t,u,v,g,b,w,h,x,c,y,z,d,e int32
var i,j,k,l,f,n,A,B,C,D,o,p,E int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
m.G0=s-32
t= *_i32(a,uint32(l0)+992)
if t==0{goto e
}
o=1
f:p=o
g:E=m.G0
m.G0=E+32
return p
d:base.Wasm_trap_unreachable()
for{}
e:u= *_i32(a,uint32(l0)+2500)
v= *_i32(a,uint32(l0)+8)
if v!=0{goto h
}
g=5
i:b=u+g
w=int32(*_u8(a,uint32(l0)+50))
if w&2!=0{goto b
}
h= *_i32(a,uint32(l0)+2672)
if h==0{d=b+1351
goto c
}
x= *_i32(a,uint32(l0)+2660)
c=0
y=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,x,15,c,c,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
d=b+1351
c:e=1
i= *_i32(a,uint32(l0)+996)
j= *_i32(a,uint32(l0)+2680)
if uint32(j)<=uint32(e){goto j
}
k=j
k:l=d*k
if uint32(l)<uint32(i){goto l
}
f=l
m:n=Fn18826(m,f,9125522,261)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n==0{goto n
}
*_i32(a,uint32(l0)+1000)=f
*_i32(a,uint32(l0)+992)=n
o=e
goto f
h:g=13
goto i
b:d=b+327
goto c
a:return 0
j:k=e
goto k
l:f=i
goto m
n:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9125522,267,8669649)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn16699(m,l0,-1,524303)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p=0
goto g
}
func Fn16803(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,l,n,o,b,u,v,w,p,x,g,y,z,A,B,C int32
var D,E,h,d,q,f,F,G,H,e,I,J,r,i,K,L int32
var s,N,O,P,Q,c,R,S,j,T,k int32
var U int64
if l0==0{goto d
}
t= *_i32(a,uint32(l0))
if t!=0{goto d
}
l= *_i32(a,uint32(l0)+2600)
if l!=0{b=l
goto f
}
n= *_i32(a,uint32(l0)+4)
if n==0{goto d
}
o= *_i32(a,uint32(n)+596)
if o!=0{b=o
goto f
}
d:b=0
f:if b==0{goto i
}
if l2!=128{goto c
}
u= *_i32(a,uint32(l0)+60)
if u!=0{goto c
}
v= *_i32(a,uint32(l0)+2284)
if v==0{goto c
}
w= *_i32(a,uint32(l0)+2436)
if w!=0{goto c
}
p=Fn16749(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if uint32(p)<2{k=p
goto g
}
c:g=626
y=Fn18870(m,l1,14,2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{c=g
goto b
}
A=Fn18859(m,l1,2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{c=g
goto b
}
C=Fn18859(m,l1,2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{c=g
goto b
}
if b==0{goto j
}
E= *_i32(a,uint32(b))
h=E
k:if 0<h{goto l
}
h:i=643
K=Fn18860(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{c=i
goto b
}
s=1
N=Fn18870(m,l1,0,s)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{c=i
goto b
}
P=Fn18860(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{k=s
goto g
}
c=i
b:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9121362,c,8688749)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j=0
Fn16899(m,l0,80,786691,j,j)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
k=j
g:return k
i:return 2
a:return 0
j:h= -1
goto k
l:d=0
m:q=635
f=0
if b==f{e=f
goto e
}
if d<0{e=f
goto e
}
F= *_i32(a,uint32(b))
if F<=d{e=f
goto e
}
G= *_i32(a,uint32(b)+4)
H= *_i32(a,uint32(G+d<<2))
e=H
e:if e==0{c=q
goto b
}
U=int64(*_u32(a,uint32(e)+4))
I=Fn18870(m,l1,U,2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{c=q
goto b
}
r=d+1
if h!=r{d=r
goto m
}
goto h
goto h
}
func Fn16911(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,d,g,h,i,j,k,l,b,n,o,p,q,r,s,t int32
var u,v,c,f,w,x int32
e= *_i32(a,uint32(l0)+116)
switch e-13{case 0:goto e
case 1,2,3,4,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36:goto a
case 5:goto f
case 37:goto d
case 38:goto g
default:}
if e==1{goto h
}
a:c=2
c:return c
h:f=1
w=Fn16957(m,l0,f,f)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
return w
d:u=Fn16957(m,l0,0,1)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
return u
g:t= *_i32(a,uint32(l0)+168)
switch t{case 0,7:c=2
goto c
default:goto d
}
f:p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(p)+116)
r=int32(*_u8(a,uint32(q)+40))
if r&8==0{goto a
}
s= *_i32(a,uint32(l0)+952)
if s==0{goto a
}
*_i32(a,uint32(l0)+148)=0
goto a
e:d=0
*_i32(a,uint32(l0)+72)=d
g= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(g)+116)
i=int32(*_u8(a,uint32(h)+40))
if i&8!=0{goto i
}
l= *_i32(a,uint32(l0)+2232)
if l!=1{goto a
}
b=0
n=Fn16668(m,l0,65536,1,b,b,b,b,b,b,b,b,b,b,b,b,b,b,b)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
if n!=0{goto a
}
c=d
goto c
i:j=Fn16314(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if j!=0{goto a
}
c=d
goto c
b:return 0
}
func Fn17287(m*base.Module,l0 int32){a:=m.M
var k,t,l,d,u,b,n,c,e,f,o,p,v,w,g,h int32
var i,q,x,y,j,z,A,r,s int32
if l0!=0{goto c
}
d:return
c:k= *_i32(a,uint32(l0)+36)
if k!=0{goto e
}
t= *_i32(a,uint32(l0)+24)
l=t-1
*_i32(a,uint32(l0)+24)=l
d= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(u+l<<2))
if uint32(d)<=uint32(b){goto a
}
n= *_i32(a,uint32(l0)+12)
c=d-b
*_i32(a,uint32(l0)+12)=n-c
e=1
f=(n-e)&15
if c&e==0{g=c
h=f
goto b
}
o=1
p=c-o
if f!=0{g=p
h=f-o
goto b
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(v)+320)
*_i32(a,uint32(l0)+4)=w
g=p
h=15
b:if d==b+e{goto a
}
i=h
q=g
f:if i==0{goto g
}
j=i-1
h:if j!=0{goto i
}
z= *_i32(a,uint32(l0)+4)
A= *_i32(a,uint32(z)+320)
*_i32(a,uint32(l0)+4)=A
r=15
j:s=q-2
if s!=0{i=r
q=s
goto f
}
a: *_i32(a,uint32(l0)+40)=0
*_i32(a,uint32(l0)+32)=b
goto d
e: *_i32(a,uint32(l0)+36)=k-1
return
g:x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(x)+320)
*_i32(a,uint32(l0)+4)=y
j=15
goto h
i:r=j-1
goto j
}
func Fn17593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,t,f,u,b,v,w,g,h,i,j,k,l,c,x,y int32
var d,e,z,n,A,B,C,D,o,E,p,q,F,G,H,r int32
if l3==0{goto b
}
b=Fn17592(m,l0,l1,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b==0{goto c
}
w=int32(*_i8(a,uint32(b)))
if l0==0{goto d
}
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+32)
if h!=0{goto e
}
i=11112
f:j= *_i32(a,uint32(g)+28)
if j!=0{goto g
}
k=11113
h:l=i
c=k
i:x=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l0,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto j
}
d=0
e=b
k:z=int32(*_i8(a,uint32(e)))
n=m.T0[l].(func(*base.Module,int32,int32)int32)(m,l0,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=base.I32_div_u_s(n^2147483647,int32(10))
if B<d{goto l
}
p=n+d*10
q=e+1
F=int32(*_i8(a,uint32(q)))
G=m.T0[c].(func(*base.Module,int32,int32)int32)(m,l0,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{d=p
e=q
goto k
}
r=p
m: *_i32(a,uint32(l3))=r
return 1
b:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9134044,340,8996310)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn17930(m,14,786690,f,f)
a=m.M
u=m.ExcPending
if u==0{return 0
}
a:return 0
c:return 0
d:l=11112
c=11113
goto i
e:i=h
goto f
g:k=j
goto h
j:r=0
goto m
l:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9134044,359,8996310)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o=0
Fn17930(m,14,121,o,o)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
}
func Fn17629(m*base.Module,l0 int32){a:=m.M
var j,k,l,d,e,b,n,f,o,p,q,c,g,r,s,t int32
var u,h,v,w,x,y,z,A,B,C,D,E,i,F,G int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
if l0==0{goto f
}
d= *_i32(a,uint32(l0)+8)
e=1
*_i32(a,uint32(l0)+8)=d-e
if d<=e{goto g
}
b:G=m.G0
m.G0=G+32
return
e:base.Wasm_trap_unreachable()
for{}
f:goto b
h:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9133838,64,8967750)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i=0
Fn17930(m,37,107,i,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
g:b= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(l0)+12))
if n&4!=0{c=b
goto c
}
f= *_i32(a,uint32(b)+8)
if f==0{c=b
goto c
}
o=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{goto h
}
q= *_i32(a,uint32(l0))
c=q
c:g= *_i32(a,uint32(c)+32)
if g==0{goto d
}
r=m.T0[g].(func(*base.Module,int32)int32)(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto d
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9133838,70,8967750)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,37,102,h,h)
a=m.M
v=m.ExcPending
if v==0{goto b
}
a:return
d:w= *_i32(a,uint32(l0)+4)
Fn19439(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+32)
Fn18829(m,y,9133838,75)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+36)
Fn18829(m,A,9133838,76)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18829(m,l0,9133838,78)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
goto b
}
func Fn17750(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,s,t,g,h,i,u,v,j,w,k,e,x,d,y int32
var l,n,o,z,A,p,B,q,C,D,b,f,E int32
c=0
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
g= *_i32(a,uint32(l0)+8)
if g==0{b=c
goto b
}
h= *_i32(a,uint32(g))
if h==0{b=c
goto b
}
i= *_i32(a,uint32(h)+156)
if i==0{goto f
}
k=0
e=m.T0[i].(func(*base.Module,int32,int32,int32)int32)(m,l0,k,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e==0{b=c
goto b
}
d=Fn18826(m,e,9118823,997)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if d==0{b=c
goto b
}
l= *_i32(a,uint32(l0)+8)
if l==0{goto c
}
n= *_i32(a,uint32(l))
if n==0{goto c
}
o= *_i32(a,uint32(n)+156)
if o==0{goto g
}
q=m.T0[o].(func(*base.Module,int32,int32,int32)int32)(m,l0,d,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if q!=0{goto h
}
c:Fn18829(m,d,9118823,1001)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=0
d:E=m.G0
m.G0=E+32
return f
e:base.Wasm_trap_unreachable()
for{}
b:f=b
goto d
f:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9118823,922,8517762)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
j=0
Fn17930(m,16,786689,j,j)
a=m.M
w=m.ExcPending
if w==0{f=0
goto d
}
a:return 0
h: *_i32(a,uint32(l1))=d
b=q
goto b
g:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118823,922,8517762)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=0
Fn17930(m,16,786689,p,p)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
goto c
}
func Fn17778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,o,p,b,e,q,r,f,s,t,c,g,h,u,i,j int32
var v,k,w,x,y,z,l,A,B,C,d,D int32
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
m.G0=p-32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+84)
if e==0{goto f
}
t= *_i32(a,uint32(l1))
if b!=t{goto a
}
c= *_i32(a,uint32(l0)+16)
if c!=0{goto g
}
w= *_i32(a,uint32(l2))
if b!=w{goto a
}
x= *_i32(a,uint32(l3))
if b==x{goto c
}
a:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
Fn17929(m,9134136,975,9076678)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
l=0
Fn17930(m,16,101,l,l)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
d=0
d:D=m.G0
m.G0=D+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
Fn17929(m,9134136,970,9076678)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
f=0
Fn17930(m,16,786689,f,f)
a=m.M
s=m.ExcPending
if s==0{d=0
goto d
}
b:return 0
c:B=m.T0[e].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=B
goto d
g:g= *_i32(a,uint32(l1)+4)
if c!=g{goto h
}
h=0
i:if h!=0{goto a
}
u= *_i32(a,uint32(l2))
if b!=u{goto a
}
i= *_i32(a,uint32(l2)+4)
if c!=i{goto j
}
j=0
k:if j!=0{goto a
}
v= *_i32(a,uint32(l3))
if b!=v{goto a
}
k= *_i32(a,uint32(l3)+4)
if k==0{goto c
}
if k!=c{goto a
}
goto c
h:h=g
goto i
j:j=i
goto k
}
func Fn18146(m*base.Module,l0 int32)int32{a:=m.M
var l,n,o,b,p,f,q,r,s,g,t,u,h,v,w,x int32
var c,i,y,j,z,A,B,C,k,D,E,e,F int32
var d int64
l=m.G0
n=m.G4
if l-n<65536{goto c
}
o=m.G0
m.G0=o-32
b=Fn18827(m,112,9134025,72)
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
*_i32(a,uint32(b)+104)=f
if f==0{goto f
}
*_i32(a,uint32(b)+96)=l0
*_i32(a,uint32(b)+84)=1
h= *(*int32)(unsafe.Add(a,_consts[148]))
*_i32(a,uint32(b)+100)=h
v= *_i32(a,uint32(h)+24)
*_i32(a,uint32(b)+76)=v
w=Fn18786(m,6,b,b+88)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{goto g
}
h:Fn18147(m,b)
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
Fn17929(m,9134025,79,8709787)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=0
Fn17930(m,5,524303,g,g)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn18829(m,b,9134025,80)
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
y= *_i32(a,uint32(b)+100)
j= *_i32(a,uint32(y)+16)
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
Fn17929(m,9134025,102,8709787)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=0
Fn17930(m,5,786693,k,k)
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
func Fn18769(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,s,b,l,t,n,d,e,f,g,o,h,p,u,i,q int32
var v,r,w,x,j int32
var c int64
k=0
s=m.G0
b=s-80
m.G0=b
if l0==k{goto d
}
n=l0
e:c=0
*_i64(a,uint32(b+72))=c
*_i64(a,uint32(b- -64))=c
*_i64(a,uint32(b+56))=c
*_i64(a,uint32(b+48))=c
*_i64(a,uint32(b+40))=c
*_i64(a,uint32(b+32))=c
*_i64(a,uint32(b+24))=c
d=b+16
*_i64(a,uint32(d))=c
*_i32(a,uint32(b)+12)=d
e=64
*_i32(a,uint32(b)+8)=e
if uint32(e)<=uint32(l2){goto f
}
f=l2
g:if l1==0{goto a
}
if l2==0{goto a
}
g=l1
o=f
h=d
h:p=int32(*_u8(a,uint32(g)))
if p==0{goto a
}
u=p&223
*_u8(a,uint32(h))=uint8(u)
i=1
q=o-i
if q!=0{g=g+i
o=q
h=h+i
goto h
}
a: *_i32(a,uint32(b)+4)=f
v= *_i32(a,uint32(n)+4)
r=Fn18760(m,v,b+4)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if r==0{goto i
}
x= *_i32(a,uint32(r))
j=x
c:m.G0=b+80
return j
d:l=Fn18764(m,0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if l==0{j=k
goto c
}
n=l
goto e
b:return 0
f:f=e
goto g
i:j=0
goto c
}
func Fn19065(m*base.Module,l0 int32)int32{a:=m.M
var e,l,b,f,d,n,g,h,o,p,q,r,s,t,u,v int32
var w,x,y,z,i,A,B,C,j,D,E,F,k,c int32
_=r
e=0
l=m.G0
b=l-16
m.G0=b
*_i32(a,uint32(b)+12)=l0
if l0==e{c=e
goto b
}
f= *_i32(a,uint32(l0)+8)
if f!=0{c=f
goto b
}
d=0
n= *_i32(a,uint32(l0)+12)
if n==d{c=d
goto b
}
g=0
h=Fn19051(m,b+12,24329920,1350,4,11748,g,g)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h!=0{goto d
}
r=Fn18804(m,64)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn19032(m,28164096,11739)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[149]))
if v==0{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[150]))
x= *_i32(a,uint32(w))
if x==1{goto e
}
c:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9122570,330,9017510)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=0
Fn17930(m,8,786703,i,i)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=d
b:m.G0=b+16
return c
a:return 0
d:p= *_i32(a,uint32(h))
q= *_i32(a,uint32(p*24)+uint32(_consts[151]))
c=q
goto b
e: *_i32(a,uint32(b)+4)=0
B= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=B
C= *(*int32)(unsafe.Add(a,_consts[152]))
j=Fn18716(m,C,b+4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if j!=0{goto f
}
k=d
g:c=k
goto b
f:E= *_i32(a,uint32(j)+4)
F= *_i32(a,uint32(E)+8)
k=F
goto g
}
func Fn19214(m*base.Module,l0 int32)int32{a:=m.M
var c,q,b,r,d,s,e,t,f,u,g,v,h,w,i,x int32
var j,y,k,z,A,l,n,B,o,p,C,D,E,F int32
c=Fn18827(m,12,9118368,304)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if c!=0{goto e
}
o=0
f:return o
c:Fn19215(m,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c)+8)
Fn19031(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn18829(m,c,9118368,323)
a=m.M
F=m.ExcPending
if F==0{return 0
}
a:return 0
e: *_i32(a,uint32(c))=l0
b=Fn18721(m,4,16,9118368,274)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b!=0{goto g
}
d:l=0
*_i32(a,uint32(c)+4)=l
p=l
goto c
h: *_i32(a,uint32(c)+4)=b
n=Fn19029(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(c)+8)=n
if n==0{p=b
goto c
}
o=c
goto f
g:d=Fn19013(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b))=d
if d==0{goto b
}
e=Fn19029(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto b
}
f=Fn19013(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+16)=f
if f==0{goto b
}
g=Fn19029(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(b)+20)=g
if g==0{goto b
}
h=Fn19013(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+32)=h
if h==0{goto b
}
i=Fn19029(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+36)=i
if i==0{goto b
}
j=Fn19013(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+48)=j
if j==0{goto b
}
k=Fn19029(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+52)=k
if k!=0{goto h
}
b:Fn19215(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto d
goto d
}
func Fn19536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,b,o,h,f,p,q,r,d,s,t,u,v,w,i,x int32
var y,z,A,B,C,j,e,D,E,g,F,G,H,c,I,J int32
var K,L,N,O,P,Q,R,S,k,T,l int32
_,_,_,_,_,_,_=s,v,y,D,I,L,P
n=m.G0
b=n-32
m.G0=b
if l1==0{goto e
}
o= *_i32(a,uint32(l1))
h=o
f:if h<=0{goto c
}
f=0
if l1==f{d=f
goto d
}
p= *_i32(a,uint32(l1))
if p<=f{d=f
goto d
}
q= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(q+0))
d=r
d: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=l3
s=Fn17237(m,l2,9612236,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(d))
v=Fn17011(m,l2,u)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=l3+2
x= *_i32(a,uint32(d)+4)
if x!=0{goto g
}
h:if l1==0{goto i
}
C= *_i32(a,uint32(l1))
j=C
j:if j<2{goto c
}
e=1
k:D=Fn17213(m,l2,9843598)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=0
if l1==g{c=g
goto b
}
if e<0{c=g
goto b
}
F= *_i32(a,uint32(l1))
if F<=e{c=g
goto b
}
G= *_i32(a,uint32(l1)+4)
H= *_i32(a,uint32(G+e<<2))
c=H
b: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=l3
I=Fn17237(m,l2,9612236,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(c))
L=Fn17011(m,l2,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+4)
if O!=0{goto l
}
m:k=e+1
if l1==0{goto n
}
T= *_i32(a,uint32(l1))
l=T
o:if k<l{e=k
goto k
}
c:m.G0=b+32
return 1
e:h= -1
goto f
a:return 0
g:y=Fn17213(m,l2,9843598)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(d)+4)
Fn19537(m,l2,A,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto h
i:j= -1
goto j
l:P=Fn17213(m,l2,9843598)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(c)+4)
Fn19537(m,l2,R,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto m
n:l= -1
goto o
}
func Fn19601(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,c,p,C,D,d,E,q,e,g,F,G,H,f,r,I int32
var J,h,i,j,s,t,u,k,v,l,w,K,x,b,L,N int32
var y,O,z,n,P,A,Q,R,S,T,U,o int32
B=m.G0
c=B-16
m.G0=c
p=8
C=l1<<(uint(p)%32)|int32(uint32(l1&65280)>>(uint(p)%32))
*_u16(a,uint32(c)+13)=uint16(C)
if l2!=0{goto f
}
d=2
g:if l0==0{goto h
}
E= *_i32(a,uint32(l0))
q=E
i:if 0<q{goto j
}
k:b=Fn17099(m,24352168)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b==0{goto b
}
N= *_i32(a,uint32(b)+4)
if N==0{goto l
}
m:z= *_i32(a,uint32(b))
if z==0{goto n
}
A=z
o:Q=Fn17049(m,A,c+13,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto b
}
S=Fn19448(m,l0,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{o=b
goto d
}
b:Fn17094(m,b,24352168)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
o=0
d:m.G0=c+16
return o
f:D= *_i32(a,uint32(l2))
*_u8(a,uint32(c)+15)=uint8(D)
d=3
goto g
h:q= -1
goto i
j:e=0
p:g=0
if l0==g{f=g
goto c
}
if e<0{f=g
goto c
}
F= *_i32(a,uint32(l0))
if F<=e{f=g
goto c
}
G= *_i32(a,uint32(l0)+4)
H= *_i32(a,uint32(G+e<<2))
f=H
c:r= *_i32(a,uint32(f))
I= *_i32(a,uint32(r))
if d==I{goto q
}
r:w=e+1
if l0==0{goto s
}
K= *_i32(a,uint32(l0))
x=K
t:if w<x{e=w
goto p
}
goto k
q:J= *_i32(a,uint32(r)+8)
h=0
if d==h{l=h
goto e
}
i=J
j=c+13
s=d
u:t=int32(*_u8(a,uint32(i)))
u=int32(*_u8(a,uint32(j)))
if t==u{goto v
}
l=t-u
e:if l==0{o=f
goto d
}
goto r
v:k=1
v=s-k
if v!=0{i=i+k
j=j+k
s=v
goto u
}
l=h
goto e
s:x= -1
goto t
a:return 0
l:y=Fn17099(m,24352088)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+4)=y
if y==0{goto b
}
goto m
n:n=Fn17054(m,4)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b))=n
if n==0{goto b
}
A=n
goto o
}
func Fn19741(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,A,e,b,B,d,f,C,D,E,c,h,i,j,k,l int32
var n,o,F,G,H,p,q,r,s,t,u,v,I,J,K,w int32
var x,L,N,O,y,P,Q,z,R,S int32
_=N
g=0
if l2==g{goto g
}
A= *_i32(a,uint32(l2))
e=A
h:b=Fn19436(m,e)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b!=0{goto i
}
j:if b!=0{goto k
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9126157,388,8498049)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
z=0
Fn17930(m,34,524303,z,z)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return 0
b:Fn19451(m,b,301)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return 0
g:e= -1
goto h
a:return 0
i: *_i32(a,uint32(b)+20)=12168
goto j
k:if 0<e{goto l
}
m:return b
l:d=g
n:f=0
if l2==f{c=f
goto c
}
if d<0{c=f
goto c
}
C= *_i32(a,uint32(l2))
if C<=d{c=f
goto c
}
D= *_i32(a,uint32(l2)+4)
E= *_i32(a,uint32(D+d<<2))
c=E
c:h= *_i32(a,uint32(c)+4)
i=8797395
j=Fn37997(m,i)
a=m.M
k=Fn38000(m,h,i,j)
a=m.M
if k!=0{goto o
}
l=int32(*_u8(a,uint32(h+j)))
n=base.B2i32(l!=46)&base.B2i32(l!=0)
p:if n!=0{goto d
}
o= *_i32(a,uint32(c)+8)
if o==0{goto d
}
F=Fn37990(m,o,8406078)
a=m.M
if F!=0{goto d
}
G=Fn19742(m,l1,b,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto b
}
f:y=d+1
if e!=y{d=y
goto n
}
goto m
d:p= *_i32(a,uint32(c)+4)
q=8797395
r=Fn37997(m,q)
a=m.M
s=Fn38000(m,p,q,r)
a=m.M
if s!=0{goto q
}
t=int32(*_u8(a,uint32(p+r)))
u=base.B2i32(t!=46)&base.B2i32(t!=0)
r:if u!=0{goto e
}
v= *_i32(a,uint32(c)+8)
if v==0{goto e
}
I=Fn37990(m,v,8874216)
a=m.M
if I!=0{goto e
}
J=Fn19742(m,l1,b,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto b
}
goto f
o:n=k
goto p
e:w=0
x=Fn19743(m,w,l1,c,w)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if x==0{goto b
}
N=Fn19448(m,b,x)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto f
q:u=s
goto r
}
func Fn20091(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,v,i,q,c,d,j,k,e,f,w,x,y,r,z,A int32
var B,g,h,l,n,s,t,o,p,C,D,E,u int32
b=0
v=m.G0
i=v-16
m.G0=i
if l0==b{goto c
}
if l1==0{o=b
p=b
goto d
}
q= *_i32(a,uint32(l1))
if q==0{o=b
p=b
goto d
}
c=l1
d=q
j=b
k=b
e=b
f=b
g:w=int32(*_u8(a,uint32(d)))
switch w-100{case 0:goto h
default:g=j
h=k
l=e
n=f
case 12:goto i
}
b:s=c+20
t= *_i32(a,uint32(s))
if t!=0{c=s
d=t
j=g
k=h
e=l
f=n
goto g
}
o=g
p=h
d:C= *_i32(a,uint32(l0))
D=Fn20070(m,l0+8,p,o,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
u=base.B2i32(D!=0)
j:m.G0=i+16
return u
c:u=0
goto j
e:g=j
h=k
l=e
n=f
goto b
f:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9112371,r,8674084)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(i))=d
Fn17930(m,57,252,9040380,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
i:y=Fn37990(m,8594314,d+1)
a=m.M
if y!=0{goto e
}
if f==0{g=c
h=k
l=e
n=c
goto b
}
r=92
goto f
h:x=Fn37990(m,8464904,d+1)
a=m.M
if x!=0{goto e
}
if e==0{g=j
h=c
l=c
n=f
goto b
}
r=81
goto f
a:return 0
}
func Fn20647(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b,w,x,c,d,i,e,j,k,l,f,n,o,g,p int32
var h,q,r,s,t,y,u int32
v=m.G0
b=v-16
m.G0=b
w=Fn18855(m,l1,128,b+8)
a=m.M
x=m.ExcPending
if x!=0{return 0
}
if w==0{u=0
}else{c=0
for{d=4
i=l0+c
e= *_i32(a,uint32(i))
j=d-e
k=8380422
l=31
f=j&(e-k)>>(uint(l)%32)
*_i32(a,uint32(b)+12)=f
n= -1
o=f^n
*_i32(a,uint32(b)+12)=o
g= *_i32(a,uint32(i+d))
p=d-g
h=p&(g-k)>>(uint(l)%32)
*_i32(a,uint32(b)+12)=h
q=h^n
*_i32(a,uint32(b)+12)=q
r=1
s= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=s+r
t=5
y=j&o|f&(t-e)|(p&q|h&(t-g))<<(uint(d)%32)
*_u8(a,uint32(s))=uint8(y)
if uint32(c)<1016{c=c+8
continue
}
break
break
}
u=r
}
m.G0=b+16
return u
}
func Fn20925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,h,b,i,g,j,d,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,e,D,f int32
_=o
c=0
h=m.G0
b=h-5664
m.G0=b
if l0==c{f=c
goto b
}
i= *_i32(a,uint32(l3)+40)
if i==0{f=c
goto b
}
g= *_i32(a,uint32(l3))
if l1==0{goto d
}
j= *_i32(a,uint32(g)+20)
if l2!=j{goto d
}
d=Fn17984(m)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if d!=0{goto e
}
d:l= *_i32(a,uint32(l3)+4)
n= *_i32(a,uint32(g)+52)
o=Fn19282(m,l,l0,32,n)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
f=c
b:m.G0=b+5664
return f
e:q= *_i32(a,uint32(g)+32)
switch q-1454{case 0:goto f
case 1:goto g
case 2:goto h
default:e=c
}
c:Fn17985(m,d)
a=m.M
D=m.ExcPending
if D==0{f=e
goto b
}
a:return 0
h:z=Fn20926(m,l0,l1,b+4096,b,d,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn18832(m,b,4096)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18832(m,b+4096,1568)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=z
goto c
g:v=Fn20926(m,l0,l1,b+4096,b,d,l3)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn18832(m,b,3072)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn18832(m,b+4096,1088)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
e=v
goto c
f:r=Fn20926(m,l0,l1,b+4096,b,d,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn18832(m,b,2048)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn18832(m,b+4096,768)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
e=r
goto c
}
func Fn21111(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,e,g,b,n,o,p,h,q,r,i,s,t,c,u,v int32
var w,j,x,k,y,z,A,l,B,C,f int32
d=0
e= *_i32(a,uint32(l0)+8)
if e==d{f=d
goto b
}
g= *_i32(a,uint32(e)+16)
if g==0{goto c
}
b=Fn19055(m,g)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{f=d
goto b
}
o= *_i32(a,uint32(e)+20)
if o&1==0{goto c
}
if b==0{goto d
}
p= *_i32(a,uint32(b)+12)
h=p
e:if h==0{goto f
}
*_i32(a,uint32(l4))=6
*_i32(a,uint32(l3))=b
g:f=1
b:return f
c:c=Fn17051(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if c==0{goto h
}
k=Fn17701(m,l0,c+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c))=k
if k<=0{goto i
}
*_i32(a,uint32(l3))=c
*_i32(a,uint32(l4))=16
goto g
a:return 0
d:h=0
goto e
f:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9118415,713,8569845)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
i=0
Fn17930(m,57,209,i,i)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17014(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
h:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9118415,672,8569127)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,57,524301,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return 0
i:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9118415,678,8569127)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l=0
Fn17930(m,57,524301,l,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17052(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
return 0
}
func Fn21464(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,o,p,b,q,r,h,c,s,t,i,d,k,e,l,f int32
var u,v,w,x,g,j,y int32
n=m.G0
o=m.G4
if n-o<65536{goto g
}
p=m.G0
m.G0=p-32
b=l0
h:q= *_i32(a,uint32(b))
switch q{case 0:goto i
case 1:goto j
default:}
b=b+8
goto h
g:base.Wasm_trap_unreachable()
for{}
b:y=m.G0
m.G0=y+32
return j
c:c=l0
k:s= *_i32(a,uint32(c))
switch s{case 0:goto l
default:case 10:goto m
}
c=c+8
goto k
i:h=0
goto c
j:r= *_i32(a,uint32(b+4))
h=r
goto c
d:d=l0
n:k= *_i32(a,uint32(d))
if k==0{goto o
}
if k!=40{goto p
}
e=0
if h==e{g=e
goto a
}
l= *_i32(a,uint32(d+4))
if l==0{g=e
goto a
}
if i==0{g=e
goto a
}
f=m.T0[h].(func(*base.Module,int32)int32)(m,l1)
a=m.M
u=m.ExcPending
if u!=0{goto e
}
if f==0{goto f
}
v=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,f,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto e
}
if v==0{goto f
}
j=f
goto b
l:i=0
goto d
m:t= *_i32(a,uint32(c+4))
i=t
goto d
a:j=g
goto b
o:g=0
goto a
p:d=d+8
goto n
f:m.T0[i].(func(*base.Module,int32))(m,f)
a=m.M
x=m.ExcPending
if x==0{j=0
goto b
}
e:return 0
}
func Fn21533(m*base.Module,l0 int32)int32{a:=m.M
var i,b,j,k,l,n,o,p,q,r,s,t,u,v,w,x int32
var y,z,A,B,C,D,E,F,G,H,I,d,e,c,f,J int32
var K,g,L,h,N,O,P,Q int32
i= *_i32(a,uint32(l0))
b=Fn18827(m,68,9130851,110)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
if b!=0{goto c
}
d:return 0
a:return 0
c: *_i32(a,uint32(b))=i
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(l0)+20)
n=Fn20074(m,k,l,b+16,b+20)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if n==0{goto b
}
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+28)
r=Fn20074(m,p,q,b+24,b+28)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r==0{goto b
}
t= *_i32(a,uint32(l0)+32)
u= *_i32(a,uint32(l0)+36)
v=Fn20074(m,t,u,b+32,b+36)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto b
}
x= *_i32(a,uint32(l0)+40)
y= *_i32(a,uint32(l0)+44)
z=Fn20074(m,x,y,b+40,b+44)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto b
}
B= *_i32(a,uint32(l0)+48)
C= *_i32(a,uint32(l0)+52)
D=Fn20074(m,B,C,b+48,b+52)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto b
}
F= *_i32(a,uint32(l0)+56)
G= *_i32(a,uint32(l0)+60)
H=Fn20074(m,F,G,b+56,b+60)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
d=8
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
g:if h!=0{N= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=N
O= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+64)=O
return b
}
b:Fn21534(m,b,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn18829(m,b,9130851,123)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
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
func Fn21654(m*base.Module,l0 int32)int32{a:=m.M
var h,b,i,d,e,j,f,g,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F int32
var c int64
h= *_i32(a,uint32(l0))
b=Fn18827(m,28,9130394,132)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
if b!=0{goto d
}
e:return 0
a:return 0
d: *_i32(a,uint32(b))=h
d= *_i32(a,uint32(l0)+4)
if d!=0{goto f
}
g:f= *_i32(a,uint32(l0)+8)
if f!=0{goto h
}
c:l= *_i32(a,uint32(l0)+12)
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
if s!=0{return b
}
b:u= *_i32(a,uint32(b))
v= *_i32(a,uint32(b)+4)
Fn18459(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+8)
Fn18459(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(b)+12)
A= *_i32(a,uint32(b)+16)
Fn18831(m,z,A,9130394,156)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+20)
D= *_i32(a,uint32(b)+24)
Fn18831(m,C,D,9130394,157)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=0
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=u
Fn18829(m,b,9130394,145)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto e
f:e=Fn18460(m,d)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto b
}
goto g
h:g=Fn18460(m,f)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+8)=g
if g==0{goto b
}
goto c
goto c
}
func Fn21678(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,s,c,j,h,d,e,t,u,b,k,l,n,v,w,i int32
var x,o,y,p,q,r,z,A,B,C,D,f int32
g=0
s=m.G0
c=s-16
m.G0=c
if l0==g{f=g
goto c
}
if l1==0{goto b
}
j= *_i32(a,uint32(l1))
if j==0{goto b
}
h=l1
d=j
e=g
e:t=int32(*_u8(a,uint32(d)))
if t!=115{b=e
goto d
}
u=Fn37990(m,8873217,d+1)
a=m.M
if u!=0{b=e
goto d
}
if e!=0{goto f
}
b=h
d:k=h+20
l= *_i32(a,uint32(k))
if l!=0{h=k
d=l
e=b
goto e
}
if b==0{goto b
}
n= *_i32(a,uint32(l0+4))
if n==0{goto g
}
o=Fn18082(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
p=0
if p<o{goto h
}
q=p
i:r=q
j:z=Fn18902(m,b,r)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto b
}
f=0
c:m.G0=c+16
return f
f:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9112137,335,8674858)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(c))=d
Fn17930(m,57,252,9040380,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=0
goto c
b:f=1
goto c
g:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9131015,441,8870373)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
i=0
Fn17930(m,57,129,i,i)
a=m.M
x=m.ExcPending
if x==0{r=i
goto j
}
a:return 0
h:q=o
goto i
}
func Fn21785(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,o,p,q,b,d,r,h,s,i,j,k,t,u,l,v int32
var w,n,x,y,g,z,A,B,C,e,D,f int32
c=0
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
b=q-16
m.G0=b
if l1&7==0{f=c
goto d
}
if l0==0{f=c
goto d
}
d=Fn18877(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if d==0{f=c
goto d
}
if l1&132!=0{goto g
}
if l1&3==0{goto b
}
h:i=0
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=i
j=b+8
k=b+12
if j!=0{goto i
}
j:if k!=0{goto k
}
l:if l1&1==0{goto e
}
l= *_i32(a,uint32(b)+12)
if l==0{goto e
}
v=Fn18891(m,d,0,8438167,l)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto m
}
e:n= *_i32(a,uint32(b)+8)
if n==0{goto b
}
x=Fn18891(m,d,0,9137268,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto b
}
m:e=c
c:Fn18878(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=e
d:m.G0=b+16
return f
f:base.Wasm_trap_unreachable()
for{}
a:return 0
b:g=Fn18887(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if g==0{e=c
goto c
}
A=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,g,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn18936(m,g)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
e=A
goto c
g:h=Fn18679(m,l0+8,d,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l1&3!=0{goto n
}
if h==0{e=c
goto c
}
goto b
n:if h==0{e=c
goto c
}
goto h
i:t= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(j))=t
goto j
k:u= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(k))=u
goto l
}
func Fn21834(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,S,T,d,U,A,V,B,i,j,W,X,e,Y,q,r int32
var f,k,C,D,Z,E,aa,F,ab,ac,s,t,u,G,ad,ae int32
var H,I,v,w,l,n,af,ag,g,ah,h,o,J,K,ai,L int32
var aj,N,ak,al,x,y,z,O,am,an,P,Q,b,c,R int32
p=0
if l2&4!=0{goto c
}
d=1
d:if l2&3!=0{goto e
}
R=d
f:return R
c:S= *_i32(a,uint32(l0)+76)
T= *_i32(a,uint32(l1)+76)
d=base.B2i32(S==T)
goto d
e:if l2&2==0{goto b
}
U=int32(*_u8(a,uint32(l0)+8))
A=U&1
if A==0{goto b
}
V=int32(*_u8(a,uint32(l1)+8))
B=V&1
if B==0{goto b
}
i=0
j=1
if d==i{b=i
c=j
goto a
}
W= *_i32(a,uint32(l0)+76)
X= *_i32(a,uint32(l1)+76)
if W!=X{b=i
c=j
goto a
}
e= *_i32(a,uint32(l0)+72)
Y= *_i32(a,uint32(l1)+72)
if e!=Y{b=i
c=j
goto a
}
if A!=0{goto g
}
q=0
h:if B!=0{goto i
}
r=0
j:f=0
if e==f{goto k
}
if e!=1{goto l
}
u=f
G=f
m:ad=int32(*_u8(a,uint32(q+u)))
ae=int32(*_u8(a,uint32(r+u)))
H=G|(ad^ae)
n:I=H
o:b=base.B2i32(I==0)
c=j
a:R=b&c
goto f
b:if l2&1==0{goto p
}
v= *_i32(a,uint32(l0)+68)
if v==0{goto q
}
w= *_i32(a,uint32(l1)+68)
if w==0{goto r
}
l=0
n=1
if d==l{b=l
c=n
goto a
}
af= *_i32(a,uint32(l0)+76)
ag= *_i32(a,uint32(l1)+76)
if af!=ag{b=l
c=n
goto a
}
g= *_i32(a,uint32(l0)+72)
ah= *_i32(a,uint32(l1)+72)
if g!=ah{b=l
c=n
goto a
}
h=0
if g==h{goto s
}
if g!=1{goto t
}
z=h
O=h
u:am=int32(*_u8(a,uint32(v+z)))
an=int32(*_u8(a,uint32(w+z)))
P=O|(am^an)
v:Q=P
w:b=base.B2i32(Q==0)
c=n
goto a
g:q=l0+9
goto h
i:r=l1+9
goto j
k:I=0
goto o
l:k=f
C=f
x:D=q+k
Z=int32(*_u8(a,uint32(D)))
E=r+k
aa=int32(*_u8(a,uint32(E)))
F=1
ab=int32(*_u8(a,uint32(D+F)))
ac=int32(*_u8(a,uint32(E+F)))
s=C|(Z^aa)|(ab^ac)
t=k+2
if e&-2!=t{k=t
C=s
goto x
}
if e&1==0{H=s
goto n
}
u=t
G=s
goto m
p:b=d
c=p
goto a
q:b=d
c=p
goto a
r:b=d
c=p
goto a
s:Q=0
goto w
t:o=h
J=h
y:K=v+o
ai=int32(*_u8(a,uint32(K)))
L=w+o
aj=int32(*_u8(a,uint32(L)))
N=1
ak=int32(*_u8(a,uint32(K+N)))
al=int32(*_u8(a,uint32(L+N)))
x=J|(ai^aj)|(ak^al)
y=o+2
if g&-2!=y{o=y
J=x
goto y
}
if g&1==0{P=x
goto v
}
z=y
O=x
goto u
}
func Fn23036(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,n,d,e,o,p,q,f,r,s,t,g,h int32
var u,v,w,x,y,i,z,A,B,C,c,D int32
j=m.G0
k=m.G4
if j-k<65536{goto e
}
l=m.G0
m.G0=l-32
b= *_i32(a,uint32(l0)+8)
if b==0{goto f
}
n=int32(*_u8(a,uint32(l0)+18))
if n!=1{goto a
}
d=int32(*_u16(a,uint32(l0)+16))
if d&512!=0{goto g
}
if d&24578!=2{goto a
}
if d&4096!=0{goto h
}
h= *_i32(a,uint32(l0)+12)
u= *_i32(a,uint32(l0)+24)
if u<=h{goto a
}
v=0
*_u8(a,uint32(h+b))=uint8(v)
c:w=int32(*_u16(a,uint32(l0)+16))
x=w|512
*_u16(a,uint32(l0)+16)=uint16(x)
y= *_i32(a,uint32(l0)+8)
i=y
i:z=Fn23116(m,i,l1)
a=m.M
c=z
b:D=m.G0
m.G0=D+32
return c
e:base.Wasm_trap_unreachable()
for{}
f: *_i64(a,uint32(l1))=0
c=0
goto b
a:A= *_i32(a,uint32(l0)+12)
if A==0{goto j
}
B=Fn23242(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto d
}
c=B
goto b
g:i=b
goto i
h:e= *_i32(a,uint32(l0)+36)
if e==15565{goto k
}
g=e
l:if g==15566{goto c
}
goto a
k:o= *(*int32)(unsafe.Add(a,_consts[153]))
p=m.T0[o].(func(*base.Module,int32)int32)(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto d
}
f= *_i32(a,uint32(l0)+12)
if uint32(f+1)<=uint32(p){goto m
}
t= *_i32(a,uint32(l0)+36)
g=t
goto l
d:return 0
m:r= *_i32(a,uint32(l0)+8)
s=0
*_u8(a,uint32(r+f))=uint8(s)
goto c
j: *_i64(a,uint32(l1))=0
c=0
goto b
}
func Fn23043(m*base.Module,l0 int32)int32{a:=m.M
var b,k,l,n,o,d,p,e,q,r,g,s,h,t,c,i int32
var f,j,u,v int32
_=u
b= *_i32(a,uint32(l0))
k=int32(*_u16(a,uint32(b)+308))
if uint32(k)<=231{goto e
}
d= *_i32(a,uint32(b)+336)
if d!=0{goto f
}
e= *_i32(a,uint32(b)+332)
if e!=0{goto g
}
r= *_i32(a,uint32(b)+328)
*_i32(a,uint32(b)+328)=r+1
a:g=Fn23054(m,b,232)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if g!=0{c=g
goto c
}
h:return 0
c:base.MemoryFill(m,c+104,int32(0),int32(128))
*_i32(a,uint32(c))=b
i=b+4
f= *_i32(a,uint32(b)+4)
if f!=0{goto i
}
j: *_i32(a,uint32(c)+4)=i
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(i))=c
*_i32(a,uint32(c)+12)=l0
*_i32(a,uint32(l0)+8)=c
j=0
u=Fn23055(m,c,8,j,1,j)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
return c
d:t= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=t+1
c=h
goto c
e:l= *_i32(a,uint32(b)+304)
if l==0{goto k
}
o=int32(*_u8(a,uint32(b)+87))
if o==0{goto a
}
goto h
k:n= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+324)=n+1
goto a
f:p= *_i32(a,uint32(d))
*_i32(a,uint32(b)+336)=p
h=d
goto d
g:q= *_i32(a,uint32(e))
*_i32(a,uint32(b)+332)=q
h=e
goto d
b:return 0
i: *_i32(a,uint32(f)+4)=c+8
goto j
}
func Fn23062(m*base.Module,l0 int32)int32{a:=m.M
var e,f,g,d,b,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,c,H int32
_,_=z,B
e=m.G0
f=m.G4
if e-f<65536{goto e
}
g=m.G0
m.G0=g-32
if l0==0{goto f
}
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(l0)+20)
if b==0{goto c
}
h= *_i32(a,uint32(b)+356)
if uint32(h)<=uint32(l0){goto d
}
i= *_i32(a,uint32(b)+348)
if uint32(i)<=uint32(l0){goto g
}
n= *_i32(a,uint32(b)+352)
if uint32(l0)<uint32(n){goto d
}
o= *_i32(a,uint32(b)+336)
*_i32(a,uint32(l0))=o
*_i32(a,uint32(b)+336)=l0
p=Fn22907(m,d)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c=p
b:H=m.G0
m.G0=H+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:c=0
goto b
c:v= *(*int32)(unsafe.Add(a,_consts[154]))
if v!=0{goto h
}
i:D= *(*int32)(unsafe.Add(a,_consts[157]))
m.T0[D].(func(*base.Module,int32))(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn22907(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
goto b
d:r= *_i32(a,uint32(b)+528)
if r==0{goto c
}
Fn22852(m,b,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=Fn22907(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c=t
goto b
g:j= *_i32(a,uint32(b)+344)
*_i32(a,uint32(l0))=j
*_i32(a,uint32(b)+344)=l0
k=Fn22907(m,d)
a=m.M
l=m.ExcPending
if l==0{c=k
goto b
}
a:return 0
h:w= *(*int32)(unsafe.Add(a,_consts[153]))
x=m.T0[w].(func(*base.Module,int32)int32)(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=28166848
A= *(*int32)(unsafe.Add(a,_consts[155]))
*(*int32)(unsafe.Add(a,_consts[155]))=A-x
B=28166884
C= *(*int32)(unsafe.Add(a,_consts[156]))
*(*int32)(unsafe.Add(a,_consts[156]))=C-1
goto i
}
func Fn23079(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,b,c,i,f,j,k,g,l,n,o,p,q,r,e,s int32
var d int32
h=m.G0
b=h-32
m.G0=b
c= *_i32(a,uint32(l0)+404)
if c==0{goto c
}
*_i32(a,uint32(b)+28)=l2
switch l1-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
*_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=163260
*_i32(a,uint32(b)+16)=8900726
Fn22847(m,21,9158234,b+16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
h:e=21
*_i32(a,uint32(l0)+64)=e
Fn22921(m,l0,e)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
d=e
a:m.G0=b+32
return d
c: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=163238
*_i32(a,uint32(b))=8900726
Fn22847(m,21,9158234,b)
a=m.M
i=m.ExcPending
if i==0{goto h
}
b:return 0
g:p= *_i32(a,uint32(c))
q=1
*_u8(a,uint32(p)+17)=uint8(q)
d=0
goto a
f:n= *_i32(a,uint32(c))
o=2
*_u8(a,uint32(n)+18)=uint8(o)
d=0
goto a
e:g=0
l= *_i32(a,uint32(c))
*_u8(a,uint32(l)+18)=uint8(g)
d=g
goto a
d:f= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=f+4
j= *_i32(a,uint32(c))
k= *_i32(a,uint32(f))
*_u8(a,uint32(j)+16)=uint8(k)
d=0
goto a
}
func Fn23246(m*base.Module,l0 int32)int32{a:=m.M
var by,q,aB,bz,bA,aC,aD,bB,bC,aE,bD,bE,bF,bG,bH,bI int32
var aF,bJ,aG,aH,u,G,aI,H,aJ,I,J,aK,v,aL,aM,K int32
var L,N,aN,aO,b,O,w,f,j,aP,bK,P,Q,k,g,x int32
var bL,R,d,y,bM,aQ,S,T,U,aR,aS,aT,r,V,aU,bN int32
var bO,aV,l,aW,z,W,X,Y,bP,bQ,Z,aX,aY,aa,aZ,a0 int32
var A,ab,a1,ac,a2,ad,ae,a3,B,a4,a5,af,ag,ah,a6,a7 int32
var c,ai,C,h,n,a8,bR,aj,ak,o,i,D,bS,al,e,E int32
var bT,a9,am,an,ao,ba,bb,bc,s,ap,bd,bU,bV,be,p,bf int32
var F,aq,ar,as,bW,bX,at,bg,bh,au,bi,t int32
var bj,av,bk,aw,bl,ax,bm,bn,bo,bp,bq,ay,br,az,bs,aA int64
var bt,bu,bv,bw,bY,bx int64
by=m.G0
q=by-16
m.G0=q
aB=int32(*_u16(a,uint32(l0)+16))
if aB&1024==0{goto d
}
bz= *_i32(a,uint32(l0))
bA= *_i32(a,uint32(l0)+12)
aC=bz+bA
if aC<=0{goto t
}
aD=aC
u:bB=Fn22914(m,l0,aD,1)
a=m.M
bC=m.ExcPending
if bC!=0{goto e
}
if bB!=0{bx=0
goto v
}
aE= *_i32(a,uint32(l0))
if aE!=0{goto w
}
x:bF= *_i32(a,uint32(l0)+12)
bG= *_i32(a,uint32(l0))
*_i32(a,uint32(l0)+12)=bF+bG
bH=int32(*_u16(a,uint32(l0)+16))
bI=bH&63999
*_u16(a,uint32(l0)+16)=uint16(bI)
d:aF=Fn23036(m,l0,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto e
}
aG=aF&2
if aF<=0{goto y
}
a0=8
if aG!=0{t=a0
goto a
}
A= *_i32(a,uint32(l0)+8)
ab=q+8
a1= *_i32(a,uint32(l0)+12)
ac=int32(*_u8(a,uint32(l0)+18))
a2=0
bq=0
ad=1
if ac==ad{goto z
}
ae=3-ac
a3=a1& -2
if a3<=ae{ag=ae
ah=a2
goto f
}
B=ae
A:a4=int32(*_u8(a,uint32(A+B)))
a5=base.B2i32(a4!=0)
if a4!=0{ag=B
ah=a5
goto f
}
af=B+2
if af<a3{B=af
goto A
}
ag=af
ah=a5
f:a6=1
a7=ag^a6
c=2
ai=ah
C=A+ac&a6
B:h=A+a7
if uint32(h)<=uint32(C){o=C
i=ad
goto g
}
n=C
C:a8=int32(*_u8(a,uint32(n)))
bR=int32(*_u8(a,uint32(a8)+uint32(_consts[158])))
if bR&1!=0{goto D
}
switch a8-43{case 0:goto E
default:ak=n
case 2:goto F
}
h:o=ak
i=ad
g:if uint32(h)<=uint32(o){e=o
goto i
}
D=o
G:bS=int32(*_u8(a,uint32(D)))
if bS!=48{e=D
goto i
}
al=D+c
if uint32(al)<uint32(h){D=al
goto G
}
e=al
i:if uint32(h)<=uint32(e){goto H
}
E=0
ay=bq
I:bT=int32(*_i8(a,uint32(E+e)))
a9=bT-48
if 9<uint32(a9){an=E
az=ay
ao=ai
goto J
}
br=base.I64_extend_i32_u(a9)+ay*10
am=E+c
if uint32(e+am)<uint32(h){E=am
ay=br
goto I
}
an=am
az=br
ao=1
J:if 0<=az{ba=ao
bb=an
aA=az
goto j
}
if i!=0{goto K
}
bs=int64(-9223372036854775807-1)
L:bc=ao
s=an
bu=bs
M: *_i64(a,uint32(ab))=bu
if s!=0{goto k
}
if o!=e{goto k
}
p= -1
b:bf=c*19
if uint32(s)<uint32(bf){au=p
goto l
}
if uint32(bf)<uint32(s){goto N
}
F=0
aq=e
O:ar=int32(*_u8(a,uint32(aq)))
as=int32(*_u8(a,uint32(F)+uint32(_consts[159])))
bW=base.B2i32(ar!=as)
if bW==0{goto P
}
Q:if ar!=as{goto R
}
bX=int32(*_i8(a,uint32(e+c*18)))
at=bX-56
S:if at<0{au=p
goto l
}
if i!=0{goto T
}
bv=int64(-9223372036854775807-1)
U: *_i64(a,uint32(ab))=bv
if i!=0{goto V
}
bg=p
W:if at!=0{goto X
}
bh=bg
Y:au=bh
l:bi=au
Z:if bi!=0{t=a0
goto a
}
aa:bY= *_i64(a,uint32(q)+8)
bx=bY
v: *_i64(a,uint32(l0))=bx
t=4
a:m.G0=q+16
return t
t:if aB&16==0{goto d
}
aD=1
goto u
e:return 0
w:bD= *_i32(a,uint32(l0)+8)
bE= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,bD+bE,int32(0),aE)
goto x
y:aH=8
if aG!=0{t=aH
goto a
}
u= *_i32(a,uint32(l0)+8)
G=q+8
aI= *_i32(a,uint32(l0)+12)
H=int32(*_u8(a,uint32(l0)+18))
aJ=0
bj=0
I=1
if H==I{goto ab
}
J=3-H
aK=aI& -2
if aK<=J{L=J
N=aJ
goto m
}
v=J
ac:aL=int32(*_u8(a,uint32(u+v)))
aM=base.B2i32(aL!=0)
if aL!=0{L=v
N=aM
goto m
}
K=v+2
if K<aK{v=K
goto ac
}
L=K
N=aM
m:aN=1
aO=L^aN
b=2
O=N
w=u+H&aN
ad:f=u+aO
if uint32(f)<=uint32(w){k=w
g=I
goto n
}
j=w
ae:aP=int32(*_u8(a,uint32(j)))
bK=int32(*_u8(a,uint32(aP)+uint32(_consts[158])))
if bK&1!=0{goto af
}
switch aP-43{case 0:goto ag
default:Q=j
case 2:goto ah
}
o:k=Q
g=I
n:if uint32(f)<=uint32(k){d=k
goto p
}
x=k
ai:bL=int32(*_u8(a,uint32(x)))
if bL!=48{d=x
goto p
}
R=x+b
if uint32(R)<uint32(f){x=R
goto ai
}
d=R
p:if uint32(f)<=uint32(d){goto aj
}
y=0
av=bj
ak:bM=int32(*_i8(a,uint32(y+d)))
aQ=bM-48
if 9<uint32(aQ){T=y
aw=av
U=O
goto al
}
bk=base.I64_extend_i32_u(aQ)+av*10
S=y+b
if uint32(d+S)<uint32(f){y=S
av=bk
goto ak
}
T=S
aw=bk
U=1
al:if 0<=aw{aR=U
aS=T
ax=aw
goto q
}
if g!=0{goto am
}
bl=int64(-9223372036854775807-1)
an:aT=U
r=T
bn=bl
ao: *_i64(a,uint32(G))=bn
if r!=0{goto r
}
if k!=d{goto r
}
l= -1
c:aW=b*19
if uint32(r)<uint32(aW){aa=l
goto s
}
if uint32(aW)<uint32(r){goto ap
}
z=0
W=d
aq:X=int32(*_u8(a,uint32(W)))
Y=int32(*_u8(a,uint32(z)+uint32(_consts[159])))
bP=base.B2i32(X!=Y)
if bP==0{goto ar
}
as:if X!=Y{goto at
}
bQ=int32(*_i8(a,uint32(d+b*18)))
Z=bQ-56
au:if Z<0{aa=l
goto s
}
if g!=0{goto av
}
bo=int64(-9223372036854775807-1)
aw: *_i64(a,uint32(G))=bo
if g!=0{goto ax
}
aX=l
ay:if Z!=0{goto az
}
aY=aX
aA:aa=aY
s:aZ=aa
aB:if aZ<=1{goto aa
}
t=aH
goto a
ab:aO=aI
b=1
O=aJ
w=u
goto ad
af:P=j+b
if uint32(P)<uint32(f){j=P
goto ae
}
Q=P
goto o
ag:Q=j+b
goto o
ah:k=j+b
g=0
goto n
q:if g!=0{goto aC
}
bm=0-ax
aD:aT=aR
r=aS
bn=bm
goto ao
aj:aR=1
aS=0
ax=bj
goto q
am:bl=9223372036854775807
goto an
aC:bm=ax
goto aD
r:if aT!=0{l=O
goto c
}
V=r+d
aE:aU=1
bN=int32(*_u8(a,uint32(V)))
bO=int32(*_u8(a,uint32(bN)+uint32(_consts[158])))
if bO&aU==0{l=aU
goto c
}
aV=V+b
if uint32(aV)<uint32(f){V=aV
goto aE
}
l=0
goto c
ap:if g!=0{goto aF
}
bp=int64(-9223372036854775807-1)
aG: *_i64(a,uint32(G))=bp
aZ=2
goto aB
ar:if uint32(z)<17{z=z+1
W=W+b
goto aq
}
goto as
at:Z=(base.I32_extend8_s(X)-base.I32_extend8_s(Y))*10
goto au
av:bo=9223372036854775807
goto aw
ax:aX=3
goto ay
az:aY=2
goto aA
aF:bp=9223372036854775807
goto aG
z:a7=a1
c=1
ai=a2
C=A
goto B
D:aj=n+c
if uint32(aj)<uint32(h){n=aj
goto C
}
ak=aj
goto h
E:ak=n+c
goto h
F:o=n+c
i=0
goto g
j:if i!=0{goto aH
}
bt=0-aA
aI:bc=ba
s=bb
bu=bt
goto M
H:ba=1
bb=0
aA=bq
goto j
K:bs=9223372036854775807
goto L
aH:bt=aA
goto aI
k:if bc!=0{p=ai
goto b
}
ap=s+e
aJ:bd=1
bU=int32(*_u8(a,uint32(ap)))
bV=int32(*_u8(a,uint32(bU)+uint32(_consts[158])))
if bV&bd==0{p=bd
goto b
}
be=ap+c
if uint32(be)<uint32(h){ap=be
goto aJ
}
p=0
goto b
N:if i!=0{goto aK
}
bw=int64(-9223372036854775807-1)
aL: *_i64(a,uint32(ab))=bw
bi=2
goto Z
P:if uint32(F)<17{F=F+1
aq=aq+c
goto O
}
goto Q
R:at=(base.I32_extend8_s(ar)-base.I32_extend8_s(as))*10
goto S
T:bv=9223372036854775807
goto U
V:bg=3
goto W
X:bh=2
goto Y
aK:bw=9223372036854775807
goto aL
}
func Fn23338(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var i,x,y,z,j,d,A,B,C,D,e,f,k,l,g,E int32
var n,o,b,p,q,r,s,F,G,H,I,c int32
var t,J,u,v,w,h int64
i= *(*int32)(unsafe.Add(a,_consts[160]))
if i!=0{goto d
}
e:z= *_i32(a,uint32(l1)+44)
if z!=0{goto f
}
g: *_i64(a,uint32(l1))=l3
t= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l1)+8)=t
j= *_i32(a,uint32(l2))
*_i32(a,uint32(l1)+24)=j
d= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(d)+24)
J=int64(*_i32(a,uint32(A)+172))
if J<t{e=d
goto c
}
B= *_i32(a,uint32(j))
C= *_i32(a,uint32(B))
if C<3{e=d
goto c
}
*_i32(a,uint32(l1)+44)=0
D= *_i32(a,uint32(l0)+12)
e=D
c:f= *_i32(a,uint32(e)+12)
u=base.I64_extend_i32_s(f)
v=base.I64_rem_s(l3,u)
k=0
l= *_i32(a,uint32(l1)+36)
if l==k{goto h
}
o=l
b=k
i:if v==0{c=b
goto a
}
if b!=0{c=b
goto a
}
p= *_i32(a,uint32(l1)+24)
q=base.I32_wrap_i64(v)
w= *_i64(a,uint32(l1)+8)
h= *_i64(a,uint32(l1))
r=f-q
if w<h+base.I64_extend_i32_s(r){goto j
}
s=r
k:F= *_i32(a,uint32(p))
G= *_i32(a,uint32(F)+8)
H=m.T0[G].(func(*base.Module,int32,int32,int32,int64)int32)(m,p,o+q,s,h)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
c=H
a:return c
d:x=m.T0[i].(func(*base.Module,int32)int32)(m,201)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x!=0{c=266
goto a
}
goto e
b:return 0
f: *_i32(a,uint32(l1)+44)=0
goto g
h:g=Fn22859(m,u)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
*_i32(a,uint32(l1)+40)=f
*_i32(a,uint32(l1)+36)=g
if g!=0{goto l
}
n=7
m:o=g
b=n
goto i
l:n=0
goto m
j:s=base.I32_wrap_i64(w-h)
goto k
}
func Fn23518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,q,f,b,G,H,g,r,h,i,j,s,I,J int32
var t,K,L,u,N,v,O,P,Q,w,k,c,R,S,l,x int32
var n,o,p,y,T,U,z,V,W,A,X,Y,Z,B,d,aa int32
var C,e,ab int32
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
m.G0=F-32
q= *_i32(a,uint32(l1))
if 0<q{goto h
}
i:e=0
e:ab=m.G0
m.G0=ab+32
return e
g:base.Wasm_trap_unreachable()
for{}
h:f=0
j:b=l1+8+f*48
if b==l0{goto a
}
G= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(b)+8)
if G!=H{goto b
}
g= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(l0)+4)
if r==0{goto k
}
if g==0{goto b
}
h=g
i=r
l:j=int32(*_u8(a,uint32(i)))
s=int32(*_u8(a,uint32(h)))
if j==s{goto m
}
I=int32(*_u8(a,uint32(j)+uint32(_consts[161])))
J=int32(*_u8(a,uint32(s)+uint32(_consts[161])))
if I!=J{goto b
}
n:t=1
h=h+t
i=i+t
goto l
a:C=f+1
if C!=q{f=C
goto j
}
goto i
b:K=int32(*_u8(a,uint32(b)+13))
if K&4==0{goto a
}
L= *_i32(a,uint32(b)+44)
u= *_i32(a,uint32(L))
N=int32(*_u8(a,uint32(u)+5))
if N&8==0{goto a
}
v= *_i32(a,uint32(u)+24)
O=m.G0
P=m.G4
if O-P<65536{goto o
}
Q=m.G0
m.G0=Q-32
w= *_i32(a,uint32(v))
if 0<w{goto p
}
q:d=0
f:aa=m.G0
m.G0=aa+32
if d==0{goto a
}
e=1
goto e
k:if g!=0{goto b
}
e=1
goto e
m:if j!=0{goto n
}
e=1
goto e
o:base.Wasm_trap_unreachable()
for{}
p:k=0
r:c=v+8+k*48
if c==l0{goto c
}
R= *_i32(a,uint32(l0)+8)
S= *_i32(a,uint32(c)+8)
if R!=S{goto d
}
l= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(l0)+4)
if x==0{goto s
}
if l==0{goto d
}
n=l
o=x
t:p=int32(*_u8(a,uint32(o)))
y=int32(*_u8(a,uint32(n)))
if p==y{goto u
}
T=int32(*_u8(a,uint32(p)+uint32(_consts[161])))
U=int32(*_u8(a,uint32(y)+uint32(_consts[161])))
if T!=U{goto d
}
v:z=1
n=n+z
o=o+z
goto t
c:B=k+1
if B!=w{k=B
goto r
}
goto q
d:V=int32(*_u8(a,uint32(c)+13))
if V&4==0{goto c
}
W= *_i32(a,uint32(c)+44)
A= *_i32(a,uint32(W))
X=int32(*_u8(a,uint32(A)+5))
if X&8==0{goto c
}
Y= *_i32(a,uint32(A)+24)
Z=Fn23518(m,l0,Y)
a=m.M
if Z==0{goto c
}
d=1
goto f
s:if l!=0{goto d
}
d=1
goto f
u:if p!=0{goto v
}
d=1
goto f
}
func Fn23532(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,p,q,r,b,c,j,s,k,l,n,t,o,u,g,v int32
var w,x,h,y,e,i,z,A,B,d int32
_=z
f=0
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-32
m.G0=b
if l0==0{d=f
goto a
}
c=l0
e:j= *_i32(a,uint32(c)+4)
if j&532480!=0{goto f
}
t=int32(*_u8(a,uint32(c)))
o=t
g:switch o&255-44{case 0:goto h
default:e=c
case 8:goto i
}
b: *_i32(a,uint32(b)+28)=l1
i=0
*_u16(a,uint32(b)+24)=uint16(i)
*_i64(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=15653
*_u16(a,uint32(b)+26)=uint16(base.B2i32(l2!=i))
if e==i{d=f
goto a
}
z=Fn23462(m,b+4,e)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
B=int32(*_u16(a,uint32(b)+24))
d=B
a:m.G0=b+32
return d
d:base.Wasm_trap_unreachable()
for{}
f:if j&524288!=0{goto j
}
k=int32(*_u8(a,uint32(c)))
if k!=114{o=k
goto g
}
l=c+12
k:n= *_i32(a,uint32(l))
if n!=0{c=n
goto e
}
d=f
goto a
j:s= *_i32(a,uint32(c)+20)
l=s+8
goto k
h:g=c
l:v= *_i32(a,uint32(g)+12)
w=Fn23532(m,v,l1,l2)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if w!=0{goto m
}
h= *_i32(a,uint32(g)+16)
y=int32(*_u8(a,uint32(h)))
if y==44{g=h
goto l
}
e=h
goto b
i:u= *_i32(a,uint32(c)+12)
e=u
goto b
c:return 0
m:d=1
goto a
}
func Fn23533(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,N,O,b,e,P,h,i,Q,R,j,S,k,u,v,w int32
var T,U,V,c,f,W,l,n,X,Y,o,Z,p,x,y,aa int32
var z,A,ab,ac,B,ad,C,D,ae,E,af,ag,ah,d,g,ai int32
var q,r,aj,ak,s,al,t,F,G,am,H,I,an,ao,J,ap int32
var K,aq int32
L=m.G0
N=m.G4
if L-N<65536{goto g
}
O=m.G0
m.G0=O-32
if l0!=0{goto h
}
i:aq=m.G0
m.G0=aq+32
return
g:base.Wasm_trap_unreachable()
for{}
h:b=l0
j:e= *_i32(a,uint32(b)+4)
if base.B2i32(l1<0)==0{goto k
}
h=e& -4
l: *_i32(a,uint32(b)+4)=h
i=h
d:Q=int32(*_u8(a,uint32(b)))
switch Q-168{case 0:goto m
default:case 4:goto n
}
a:E= *_i32(a,uint32(b)+12)
af=m.G0
ag=m.G4
if af-ag<65536{goto o
}
ah=m.G0
m.G0=ah-32
if E!=0{goto p
}
q:ap=m.G0
m.G0=ap+32
K= *_i32(a,uint32(b)+16)
if K!=0{b=K
goto j
}
goto i
k:if e&1==0{i=e
goto d
}
P= *_i32(a,uint32(b)+36)
if P!=l1{i=e
goto d
}
h=e&-4|2
goto l
n:j= *_i32(a,uint32(b)+20)
if j==0{goto a
}
S= *_i32(a,uint32(j))
if S<=0{goto a
}
k=8
u=j
v=0
r:w= *_i32(a,uint32(k+u))
T=m.G0
U=m.G4
if T-U<65536{goto s
}
V=m.G0
m.G0=V-32
if w!=0{goto t
}
u:ad=m.G0
m.G0=ad+32
C=v+1
D= *_i32(a,uint32(b)+20)
ae= *_i32(a,uint32(D))
if C<ae{k=k+16
u=D
v=C
goto r
}
goto a
m:if l2!=0{goto a
}
R= *_i32(a,uint32(b)+28)
if R!=l1{goto a
}
*_i32(a,uint32(b)+4)=i& -2097153
goto a
s:base.Wasm_trap_unreachable()
for{}
t:c=w
v:f= *_i32(a,uint32(c)+4)
if base.B2i32(l1<0)==0{goto w
}
l=f& -4
x: *_i32(a,uint32(c)+4)=l
n=l
e:X=int32(*_u8(a,uint32(c)))
switch X-168{case 0:goto y
default:case 4:goto z
}
b:ac= *_i32(a,uint32(c)+12)
Fn23533(m,ac,l1,l2)
a=m.M
B= *_i32(a,uint32(c)+16)
if B!=0{c=B
goto v
}
goto u
w:if f&1==0{n=f
goto e
}
W= *_i32(a,uint32(c)+36)
if W!=l1{n=f
goto e
}
l=f&-4|2
goto x
z:o= *_i32(a,uint32(c)+20)
if o==0{goto b
}
Z= *_i32(a,uint32(o))
if Z<=0{goto b
}
p=8
x=o
y=0
A:aa= *_i32(a,uint32(p+x))
Fn23533(m,aa,l1,l2)
a=m.M
z=y+1
A= *_i32(a,uint32(c)+20)
ab= *_i32(a,uint32(A))
if z<ab{p=p+16
x=A
y=z
goto A
}
goto b
y:if l2!=0{goto b
}
Y= *_i32(a,uint32(c)+28)
if Y!=l1{goto b
}
*_i32(a,uint32(c)+4)=n& -2097153
goto b
o:base.Wasm_trap_unreachable()
for{}
p:d=E
B:g= *_i32(a,uint32(d)+4)
if base.B2i32(l1<0)==0{goto C
}
q=g& -4
D: *_i32(a,uint32(d)+4)=q
r=q
f:aj=int32(*_u8(a,uint32(d)))
switch aj-168{case 0:goto E
default:case 4:goto F
}
c:ao= *_i32(a,uint32(d)+12)
Fn23533(m,ao,l1,l2)
a=m.M
J= *_i32(a,uint32(d)+16)
if J!=0{d=J
goto B
}
goto q
C:if g&1==0{r=g
goto f
}
ai= *_i32(a,uint32(d)+36)
if ai!=l1{r=g
goto f
}
q=g&-4|2
goto D
F:s= *_i32(a,uint32(d)+20)
if s==0{goto c
}
al= *_i32(a,uint32(s))
if al<=0{goto c
}
t=8
F=s
G=0
G:am= *_i32(a,uint32(t+F))
Fn23533(m,am,l1,l2)
a=m.M
H=G+1
I= *_i32(a,uint32(d)+20)
an= *_i32(a,uint32(I))
if H<an{t=t+16
F=I
G=H
goto G
}
goto c
E:if l2!=0{goto c
}
ak= *_i32(a,uint32(d)+28)
if ak!=l1{goto c
}
*_i32(a,uint32(d)+4)=r& -2097153
goto c
}
func Fn23599(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,n,h,o,p,q,e,r,s,t,u,i,b,j,f,v int32
var w,c,x,y,z,A,B,C,k,l,g int32
_=y
d=0
n=int32(*_u8(a,uint32(l2)+28))
if n&8==d{g=d
goto a
}
h= *_i32(a,uint32(l0))
o=int32(*_u8(a,uint32(h)+24))
if o&4!=0{g=d
goto a
}
p= *_i32(a,uint32(h)+16)
q= *_i32(a,uint32(p+l1<<4)+12)
e= *_i32(a,uint32(q)+72)
if e==0{goto b
}
r=int32(*_u8(a,uint32(e)+28))
if r&128!=0{goto b
}
s=int32(*_u8(a,uint32(e)+43))
if s==1{goto b
}
t=int32(*_u16(a,uint32(e)+34))
if t==2{goto d
}
b: *_i32(a,uint32(l0)+12)=523
u= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=u+1
return 0
a:return g
d:i= *_i32(a,uint32(l0)+120)
if i!=0{goto e
}
b=l0
f:j=b+116
g:f= *_i32(a,uint32(j))
if f==0{goto h
}
v= *_i32(a,uint32(f)+4)
if v!=l2{j=f
goto g
}
w= *_i32(a,uint32(f)+12)
return w
e:b=i
goto f
h:c=Fn22872(m,h,16)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y=Fn23516(m,b,15634,c)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
A= *_i32(a,uint32(l0))
B=int32(*_u8(a,uint32(A)+87))
if B!=0{g=d
goto a
}
*_i32(a,uint32(c)+8)=l1
*_i32(a,uint32(c)+4)=l2
C= *_i32(a,uint32(b)+116)
*_i32(a,uint32(c))=C
*_i32(a,uint32(b)+116)=c
k= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b)+48)=k+4
l=k+2
*_i32(a,uint32(c)+12)=l
g=l
goto a
c:return 0
}
func Fn23674(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,h,i,r,s,f,b,t,d,j,u,e,k,l,n int32
var v,o,w,p,x,y,z,A,q,B,C int32
g=0
if l0==g{goto a
}
c=l0+60
h= *_i32(a,uint32(l0)+60)
if h==0{goto e
}
i=0
r=Fn23659(m,i,h,l1,i)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if r!=0{goto f
}
f= *_i32(a,uint32(c))
*_i32(a,uint32(l1)+36)=f
if f==0{goto d
}
*_i32(a,uint32(f)+32)=l1+36
d: *_i32(a,uint32(l1)+32)=c
*_i32(a,uint32(c))=l1
return
a:return
f:b= *_i32(a,uint32(l1)+8)
t= *_i32(a,uint32(c))
d= *_i32(a,uint32(t)+8)
if b|d==0{goto a
}
if b==0{goto b
}
if d==0{goto b
}
j= *_i32(a,uint32(b))
u= *_i32(a,uint32(d))
if j!=u{goto b
}
if j<=0{goto a
}
e=0
k=g
g:l=b+e
n=16
v=int32(*_u8(a,uint32(l+n)))
o=e+d
w=int32(*_u8(a,uint32(o+n)))
if v!=w{goto b
}
p=8
x= *_i32(a,uint32(l+p))
y= *_i32(a,uint32(o+p))
z=Fn23652(m,0,x,y,-1)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
if z!=0{goto b
}
q=k+1
B= *_i32(a,uint32(b))
if q<B{e=e+16
k=q
goto g
}
goto a
e: *_i32(a,uint32(l1)+36)=0
goto d
c:return
b:C= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=C|33554432
goto a
}
func Fn23676(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,r,g,s,t,u,v,b,h,w,i,x,j,d,y,k int32
var z,l,n,e,A,o,B,p,q,C,D,E int32
var f int64
c=l2
r=int32(*_u16(a,uint32(l1)+52))
if c<=r{goto a
}
f=base.I64_extend_i32_u(c)*9
g= *_i32(a,uint32(l0))
if g!=0{goto b
}
u=Fn22859(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto c
}
b=u
d:if b==0{goto e
}
h=base.I32_wrap_i64(f)
if h!=0{goto f
}
g:w=int32(*_u16(a,uint32(l1)+52))
i=w<<2
if i!=0{goto h
}
i: *_i32(a,uint32(l1)+32)=b
j=2
d=b+c<<(uint(j)%32)
y=int32(*_u16(a,uint32(l1)+50))
k=y<<1+j
if k!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=d
l=1
n=c<<(uint(l)%32)
e=d+n
A=int32(*_u16(a,uint32(l1)+52))
o=A<<(uint(l)%32)
if o!=0{goto l
}
m: *_i32(a,uint32(l1)+4)=e
p=e+n
q=int32(*_u16(a,uint32(l1)+52))
if q!=0{goto n
}
o: *_u16(a,uint32(l1)+52)=uint16(c)
*_i32(a,uint32(l1)+28)=p
D=int32(*_u16(a,uint32(l1)+55))
E=D|16
*_u16(a,uint32(l1)+55)=uint16(E)
return 0
a:return 0
b:s=Fn22872(m,g,f)
a=m.M
t=m.ExcPending
if t==0{b=s
goto d
}
c:return 0
e:return 7
f:base.MemoryFill(m,b,int32(0),h)
goto g
h:x= *_i32(a,uint32(l1)+32)
base.MemoryCopy(m,b,x,i)
goto i
j:z= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,d,z,k)
goto k
l:B= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,e,B,o)
goto m
n:C= *_i32(a,uint32(l1)+28)
base.MemoryCopy(m,p,C,q)
goto o
}
func Fn23682(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,c,d,b,r,s,t,u,v,w,x,i,y,g,j int32
var k,l,z int32
var n,o,h,A,p,q,B int64
e= *_i32(a,uint32(l1)+24)
f= *_i32(a,uint32(e))
if f==0{goto b
}
c= *_i32(a,uint32(l0)+24)
n= *_i64(a,uint32(c)+8)
o=n+base.I64_extend_i32_s(f)
*_i64(a,uint32(c)+8)=o
h=o<<2
d= *_i32(a,uint32(c))
b= *_i32(a,uint32(c)+16)
if b==0{goto d
}
t= *_i32(a,uint32(d)+356)
if uint32(t)<=uint32(b){goto a
}
u= *_i32(a,uint32(d)+348)
if uint32(u)<=uint32(b){goto e
}
v= *_i32(a,uint32(d)+352)
if uint32(b)<uint32(v){goto a
}
A=int64(*_u16(a,uint32(d)+310))
if uint64(h)<=uint64(A){g=b
j=f
goto c
}
a:w=Fn22873(m,d,b,h)
a=m.M
x=m.ExcPending
if x!=0{goto f
}
i=w
g:if i==0{goto h
}
y= *_i32(a,uint32(e))
g=i
j=y
c: *_i32(a,uint32(c)+16)=g
if j<=0{goto b
}
k=g+base.I32_wrap_i64(n)<<2
l=e+24
p=0
i:z= *_i32(a,uint32(l))
*_i32(a,uint32(k))=z
q=p+1
B=int64(*_i32(a,uint32(e)))
if q<B{k=k+4
l=l+48
p=q
goto i
}
b:return 0
h: *_i64(a,uint32(c)+8)=0
return 2
d:r=Fn22872(m,d,h)
a=m.M
s=m.ExcPending
if s==0{i=r
goto g
}
f:return 0
e:if 129<=uint64(h){goto a
}
g=b
j=f
goto c
}
func Fn23734(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,A,l,B,n,C,g,o,p,d,q,e,D,E,F,G int32
var b,H,f,I,r,h,s,i,J,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,t,aa,j,ab,ac,k,ad,ae int32
var u,v,af,w,ag,ah,x,ai,aj,y,c int32
z= *_i32(a,uint32(l0)+4)
A=int32(*_u8(a,uint32(z)))
if A!=0{c=1
goto a
}
l=0
B=int32(*_u8(a,uint32(l1)))
if B!=168{c=l
goto a
}
n= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l0)+20)
if n&(C|32)!=0{c=l
goto a
}
g=1
o= *_i32(a,uint32(l0)+8)
if o<=0{c=g
goto a
}
p= *_i32(a,uint32(l0)+24)
d=4
q=o
i:e= *_i32(a,uint32(d+p-4))
if e==l1{goto c
}
D= *_i32(a,uint32(e)+28)
E= *_i32(a,uint32(l1)+28)
if D!=E{goto c
}
F=int32(*_u16(a,uint32(e)+32))
G=int32(*_u16(a,uint32(l1)+32))
if F!=G{goto c
}
if l2!=0{goto j
}
u=p
v=n
k: *_i32(a,uint32(l1)+4)=v&-8388641|32
af= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=af+1
w= *_i32(a,uint32(d+u))
if w==0{goto l
}
ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(ag))
x=0
ai=Fn23499(m,ah,w,x,x)
a=m.M
aj=m.ExcPending
if aj!=0{goto m
}
*_i32(a,uint32(l1)+12)=ai
return 1
a:return c
n:c=g
goto a
c:y=q-1
if y!=0{d=d+8
q=y
goto i
}
goto n
j:b=e
b:H=int32(*_u8(a,uint32(b)))
f=H
o:switch f-139{case 0:goto p
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto d
case 29:goto q
case 31:goto r
case 33:goto s
case 38:goto e
case 39:goto t
default:}
if f==36{goto u
}
d:Y=int32(*_u16(a,uint32(b)+5))
if Y&1056!=0{goto v
}
if f==176{goto w
}
x:aa=int32(*_u8(a,uint32(b)+1))
j=aa
f:k=base.I32_extend8_s(j)
g:if k<66{c=g
goto a
}
ad= *_i32(a,uint32(l1)+4)
ae= *_i32(a,uint32(l0)+24)
u=ae
v=ad
goto k
u:ab= *_i32(a,uint32(b)+8)
ac=Fn23415(m,ab,0)
a=m.M
k=base.I32_extend8_s(ac)
goto g
e:W= *_i32(a,uint32(b)+20)
X= *_i32(a,uint32(W+8))
b=X
goto b
s:V=int32(*_u8(a,uint32(b)+1))
if V!=88{goto d
}
goto e
t:Q= *_i32(a,uint32(b)+12)
R= *_i32(a,uint32(Q)+20)
S= *_i32(a,uint32(R)+20)
T=int32(*_i16(a,uint32(b)+32))
U= *_i32(a,uint32(S+T<<4+8))
b=U
goto b
p:N= *_i32(a,uint32(b)+20)
O= *_i32(a,uint32(N)+20)
P= *_i32(a,uint32(O+8))
b=P
goto b
h:s=68
i=int32(*_i16(a,uint32(b)+32))
if i<0{j=s
goto f
}
J=int32(*_i16(a,uint32(h)+34))
if J<=i{j=s
goto f
}
K= *_i32(a,uint32(h)+4)
L=int32(*_u8(a,uint32(K+i*12)+5))
k=base.I32_extend8_s(L)
goto g
r:r= *_i32(a,uint32(b)+44)
if r==0{goto d
}
h=r
goto h
q:I= *_i32(a,uint32(b)+44)
h=I
goto h
v:Z= *_i32(a,uint32(b+12))
b=Z
goto b
w:t=int32(*_u8(a,uint32(b)+2))
if t!=176{f=t
goto o
}
goto x
l: *_i32(a,uint32(l1)+12)=0
return 1
m:return 0
}
func Fn23744(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,q,h,i,r,j,s,t,u,k,b,l,v,d,w,x int32
var y,z,c,A,e,f,n,B,C,o,p,D int32
_=x
if l1==0{goto b
}
g=int32(*_u8(a,uint32(l1)))
if g==176{goto d
}
h=g
e:i=h&255
if i!=177{goto f
}
j=l1
g:s= *_i32(a,uint32(j)+20)
t= *_i32(a,uint32(s))
if t<2{goto b
}
u=int32(*_u8(a,uint32(l1)+5))
if u&16!=0{goto h
}
if l3==0{goto c
}
A= *_i32(a,uint32(l1)+20)
e=A+8
f=l2
n=l3
i:B= *_i32(a,uint32(e))
Fn23480(m,l0,B,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=1
p=n-o
if p!=0{e=e+16
f=f+o
n=p
goto i
}
c:return
b:Fn23480(m,l0,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
d:q=int32(*_u8(a,uint32(l1)+2))
h=q
goto e
f:if i!=139{goto b
}
r= *_i32(a,uint32(l1)+20)
j=r
goto g
h:k=l3-1
b= *_i32(a,uint32(l0)+8)
l=Fn23643(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d= *_i32(a,uint32(b)+108)
w= *_i32(a,uint32(b)+112)
if w<=d{goto j
}
*_i32(a,uint32(b)+108)=d+1
z= *_i32(a,uint32(b)+104)
c=z+d*20
*_i32(a,uint32(c)+16)=0
*_i32(a,uint32(c)+12)=k
*_i32(a,uint32(c)+8)=l2
*_i32(a,uint32(c)+4)=l
*_i32(a,uint32(c))=82
return
a:return
j:x=Fn23055(m,b,82,l,l2,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
return
}
func Fn23745(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,r,s,t,h,u,v,b,w,i,j,e,c,k,x int32
var y,l,z,n,A,B,d,C,o,p int32
var q,D,E int64
f=int32(*_u16(a,uint32(l1)+10))
if f&4!=0{goto a
}
g= *_i32(a,uint32(l0))
if g!=0{goto b
}
c:q= *_i64(a,uint32(l0)+88)
D= *_i64(a,uint32(l1)+40)
if q&D!=0{goto a
}
t=f|4
*_u16(a,uint32(l1)+10)=uint16(t)
h= *_i32(a,uint32(l1)+16)
if h<0{goto a
}
u= *_i32(a,uint32(l1)+4)
v= *_i32(a,uint32(u)+24)
b=v+h*48
w=int32(*_u8(a,uint32(b)+14))
i=w-1
*_u8(a,uint32(b)+14)=uint8(i)
if i&255!=0{goto a
}
j=int32(*_u16(a,uint32(b)+10))
if j&4!=0{goto a
}
e=j
c=b
k=b+10
d:if g!=0{goto e
}
f:E= *_i64(a,uint32(c)+40)
if E&q!=0{goto a
}
if e&1024!=0{goto g
}
l=4
h:z=l|e
*_u16(a,uint32(k))=uint16(z)
n= *_i32(a,uint32(c)+16)
if n<0{goto a
}
A= *_i32(a,uint32(c)+4)
B= *_i32(a,uint32(A)+24)
d=B+n*48
C=int32(*_u8(a,uint32(d)+14))
o=C-1
*_u8(a,uint32(d)+14)=uint8(o)
if o&255!=0{goto a
}
p=int32(*_u16(a,uint32(d)+10))
if p&4==0{e=p
c=d
k=d+10
goto d
}
a:return
b:r= *_i32(a,uint32(l1))
s=int32(*_u8(a,uint32(r)+4))
if s&1==0{goto a
}
goto c
e:x= *_i32(a,uint32(c))
y=int32(*_u8(a,uint32(x)+4))
if y&1==0{goto a
}
goto f
g:l=512
goto h
}
func Fn24031(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var h,l,c,i,n,b,o,p,d,q,r,s,t,u,f,v int32
var j,w,g,x,y,z,A,B,e int32
var C,k int64
h=0
l=m.G0
c=l-16
m.G0=c
*_i32(a,uint32(c)+12)=h
i=Fn23999(m,l0,3,c+12,h)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if i!=0{e=i
goto b
}
b= *_i32(a,uint32(c)+12)
o=Fn23021(m,b,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o!=0{goto c
}
d= *_i32(a,uint32(b)+100)
q=int32(*_u8(a,uint32(d)+17))
if q&144!=0{goto e
}
s=4
*_u16(a,uint32(d)+16)=uint16(s)
*_i64(a,uint32(d))=l1
c:t=Fn22901(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=100{goto f
}
*_i32(a,uint32(l0)+28)=b
g:e=0
b:m.G0=c+16
return e
a:return 0
e:Fn22916(m,d,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
goto c
f:if b==0{goto g
}
f= *_i32(a,uint32(b))
C= *_i64(a,uint32(b)+136)
if 0<C{goto h
}
i:j=Fn22911(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g=0
*_i32(a,uint32(b)+36)=g
x=1
*_u8(a,uint32(b)+151)=uint8(x)
k=0
*_i64(a,uint32(b)+40)=k
y=65282
*_u16(a,uint32(b)+148)=uint16(y)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=k
*_i32(a,uint32(b)+48)=g
if j==g{goto j
}
d:A=Fn22912(m,f,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=A
goto b
h:Fn22910(m,f,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
j:z=int32(*_u8(a,uint32(f)+87))
if z==0{e=0
goto b
}
goto d
goto d
}
func Fn24396(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var f,q,g,H,I,h,e,r,s,t,u,i,J,K,L,j int64
var k,v,w,l,N,O,P,n,x,b,c,y,z,o int64
var d,Q,p,A,R,S,T,U,V,B,C,D,E,F,G int32
f=0
d= *_i32(a,uint32(l0)+16)
if d==0{goto b
}
q= *_i64(a,uint32(d)+224)
if 0<q{goto c
}
Q= *_i32(a,uint32(d)+232)
if Q<=0{goto b
}
if q!=0{goto c
}
return 0
a:return o
b:U= *_i32(a,uint32(l0)+8)
if 7<=uint32(U){goto g
}
t=0
u= *_i64(a,uint32(l0)+960)
if u<=t{goto h
}
i=u
i:if l1==0{goto j
}
C=l1
k:switch int32(1){case 0:D=1360
goto d
case 1:goto l
default:j=0
}
m:if i==j{goto n
}
k=i-j
o:v= *_i64(a,uint32(l0)+952)
if v==0{b=t
c=k
goto p
}
w=k
l=v
q:if l1==0{goto r
}
F=l1
s:switch int32(0){case 0:G=1360
goto e
case 1:goto t
default:n=0
}
u:if n==l{goto v
}
x=l-n
w:b=x
c=w
p:if c==0{goto x
}
if c<b{goto y
}
y=b
z:if b==0{goto A
}
z=y
B:o=z
goto a
c:g= *_i64(a,uint32(d)+256)
if g<=0{o=f
goto a
}
p=l0+1096
Fn25425(m,p)
a=m.M
A=d+224
H= *_i64(a,uint32(p))
I= *_i64(a,uint32(A))
h=H-I
if 9223372036854774<h{goto C
}
if h< -9223372036854774{goto D
}
R= *_i32(a,uint32(p)+8)
S= *_i32(a,uint32(A)+8)
T=base.I32_div_s(R-S,int32(1000))
e=base.I64_extend_i32_s(T)+h*1000
f:if g==e{goto E
}
r=g-e
F:return r
C:e=9223372036854775807
goto f
D:e=int64(-9223372036854775807-1)
goto f
E:r= -1
goto F
g:s= *_i64(a,uint32(l0)+952)
if s==0{goto G
}
V=int32(*_u8(a,uint32(l0)+1072))
if V&1==0{w=f
l=s
goto q
}
o=f
goto a
G:return 0
h:i=300000
goto i
j:B=l0+1096
Fn25425(m,B)
a=m.M
C=B
goto k
d:J=Fn25427(m,C,l0+1112)
a=m.M
K= *_i64(a,uint32(l0+D))
L=base.I64_div_s(J-K,int64(1000))
j=L
goto m
l:D=1368
goto d
n:k= -1
goto o
r:E=l0+1096
Fn25425(m,E)
a=m.M
F=E
goto s
e:N=Fn25427(m,F,l0+1112)
a=m.M
O= *_i64(a,uint32(l0+G))
P=base.I64_div_s(N-O,int64(1000))
n=P
goto u
t:G=1368
goto e
v:x= -1
goto w
x:return b
y:y=c
goto z
A:z=c
goto B
}
func Fn24520(m*base.Module)int32{a:=m.M
var g,b,h,i,j,k,l,n,o,p,q,r,c,s,d,t int32
var u,v,w,x,y,z,e,f int32
_,_,_,_,_=h,l,r,t,v
g=m.G0
b=g-16
m.G0=b
h=28167376
i= *(*int32)(unsafe.Add(a,_consts[162]))
*(*int32)(unsafe.Add(a,_consts[162]))=1
if i!=0{goto a
}
e:o= *(*int32)(unsafe.Add(a,_consts[163]))
if o!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[164]))=3206
*(*int32)(unsafe.Add(a,_consts[163]))=1
*(*int32)(unsafe.Add(a,_consts[165]))=3209
*(*int32)(unsafe.Add(a,_consts[166]))=3207
*(*int32)(unsafe.Add(a,_consts[167]))=16186
*(*int32)(unsafe.Add(a,_consts[168]))=3208
p=Fn25305(m)
a=m.M
q=m.ExcPending
if q!=0{goto c
}
if p!=0{goto f
}
v=28167380
w= *(*int32)(unsafe.Add(a,_consts[163]))
*(*int32)(unsafe.Add(a,_consts[163]))=w-1
*(*int32)(unsafe.Add(a,_consts[162]))=0
f=0
g:m.G0=b+16
return f
a:j= *(*int32)(unsafe.Add(a,_consts[162]))
if j!=0{goto d
}
h:l=28167376
n= *(*int32)(unsafe.Add(a,_consts[162]))
*(*int32)(unsafe.Add(a,_consts[162]))=1
if n!=0{goto a
}
goto e
d:Fn37729(m)
a=m.M
k= *(*int32)(unsafe.Add(a,_consts[162]))
if k!=0{goto d
}
goto h
b: *(*int32)(unsafe.Add(a,_consts[162]))=0
x=Fn25182(m,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
z= *_i32(a,uint32(b)+12)
if x!=0{goto i
}
e=z
j:f=e
goto g
c:return 0
f:r=28167996
c= *(*int32)(unsafe.Add(a,_consts[169]))
if c!=0{goto k
}
s= *(*int32)(unsafe.Add(a,_consts[169]))
d=s
l: *(*int32)(unsafe.Add(a,_consts[169]))=d+1
t=28168000
u= *(*int32)(unsafe.Add(a,_consts[170]))
*(*int32)(unsafe.Add(a,_consts[170]))=u
goto b
k:d=c
goto l
i:e=0
goto j
}
func Fn24545(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,ad,j,ae,O,af,P,d,B,f,e,g,Q,ag,ah,ai int32
var b,c,aj,k,ak,n,C,D,E,R,al,am,an,S,F,G int32
var o,T,p,q,r,ao,ap,aq,U,s,V,W,X,h,i,t int32
var H,I,J,Y,ar,as,at,Z,K,L,u,aa,v,w,x,au int32
var av,aw,ab,y,z,N,A int32
var ac,ax,ay,az int64
_=ae
l=0
if l0==l{goto j
}
ad=m.G0
j=ad-16
m.G0=j
*_i64(a,uint32(j)+8)=0
ac=1000000000
ae=Fn37745(m,0,ac,j+8)
a=m.M
ax= *_i64(a,uint32(j)+8)
ay=base.I64_div_u_s(ax,ac)
m.G0=j+16
O=l2-1
if 2047<uint32(O){A=l
goto b
}
af=int32(*_u8(a,uint32(l1+l2-1)))
P= *_i32(a,uint32(l0))
if P==0{A=l
goto b
}
if af==46{goto k
}
d=l2
l:B=P
f=0
e=l
m:g= *_i32(a,uint32(B)+4)
Q= *_i32(a,uint32(B)+12)
az= *_i64(a,uint32(g)+16)
if az<=ay{goto n
}
b=g+25
c=Fn37997(m,b)
a=m.M
if l3==0{h=f
i=e
goto a
}
aj=int32(*_u8(a,uint32(g)+24))
if aj&1==0{h=f
i=e
goto a
}
if uint32(d)<=uint32(c){h=f
i=e
goto a
}
k=l1+(d-c)
ak=int32(*_u8(a,uint32(k-1)))
if ak!=46{h=f
i=e
goto a
}
if k==0{goto g
}
if b==0{goto g
}
n=int32(*_u8(a,uint32(k)))
if c==0{goto o
}
if n==0{goto p
}
C=k+1
D=b
E=c
R=n
q:al=int32(*_u8(a,uint32(R)+uint32(_consts[171])))
am=int32(*_u8(a,uint32(D)))
an=int32(*_u8(a,uint32(am)+uint32(_consts[171])))
if al!=an{goto r
}
S=1
F=D+S
G=E-S
o=int32(*_u8(a,uint32(C)))
if o==0{p=F
q=o
r=G
goto c
}
T=1
if E!=T{C=C+T
D=F
E=G
R=o
goto q
}
p=F
q=o
r=G
c:if r==0{goto s
}
ao=int32(*_u8(a,uint32(q)+uint32(_consts[171])))
ap=int32(*_u8(a,uint32(p)))
aq=int32(*_u8(a,uint32(ap)+uint32(_consts[171])))
s=base.B2i32(ao==aq)
d:V=base.B2i32(s!=0)&base.B2i32(uint32(e)<uint32(c))
if V!=0{goto t
}
W=f
u:if V!=0{goto v
}
X=e
w:h=W
i=X
a:if c!=d{z=h
N=i
goto h
}
if l1==0{goto i
}
if b==0{goto i
}
t=int32(*_u8(a,uint32(l1)))
if d==0{goto x
}
if t==0{goto y
}
H=l1+1
I=b
J=d
Y=t
z:ar=int32(*_u8(a,uint32(Y)+uint32(_consts[171])))
as=int32(*_u8(a,uint32(I)))
at=int32(*_u8(a,uint32(as)+uint32(_consts[171])))
if ar!=at{goto A
}
Z=1
K=I+Z
L=J-Z
u=int32(*_u8(a,uint32(H)))
if u==0{v=K
w=u
x=L
goto e
}
aa=1
if J!=aa{H=H+aa
I=K
J=L
Y=u
goto z
}
v=K
w=u
x=L
e:if x==0{goto B
}
au=int32(*_u8(a,uint32(w)+uint32(_consts[171])))
av=int32(*_u8(a,uint32(v)))
aw=int32(*_u8(a,uint32(av)+uint32(_consts[171])))
y=base.B2i32(au==aw)
f:if y!=0{A=g
goto b
}
z=h
N=i
h:if Q!=0{B=Q
f=z
e=N
goto m
}
A=z
b:return A
j:return 0
k:d=O
goto l
n:Fn24677(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto C
}
ah= *(*int32)(unsafe.Add(a,_consts[165]))
m.T0[ah].(func(*base.Module,int32))(m,g)
a=m.M
ai=m.ExcPending
if ai==0{z=f
N=e
goto h
}
C:return 0
g:U=0
s=base.B2i32(k|b==U)&base.B2i32(c!=U)
goto d
o:p=b
q=n
r=c
goto c
p:p=b
q=n
r=c
goto c
r:s=0
goto d
s:s=1
goto d
t:W=g
goto u
v:X=c
goto w
i:ab=0
y=base.B2i32(l1|b==ab)&base.B2i32(d!=ab)
goto f
x:v=b
w=t
x=d
goto e
y:v=b
w=t
x=d
goto e
A:y=0
goto f
B:y=1
goto f
}
func Fn24582(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,b,r,s,h,i,j,t,u,c,v,d,w,k,l,x int32
var n,e,f,y,o,z,A,p,g int32
q=m.G0
b=q-16
m.G0=b
Fn24485(m,l0,1,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(l0)+192)
h=100
if uint32(s-h)<uint32(h){goto e
}
i=4
f:j=Fn25019(m,l0,i,l1,l2)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if j!=0{g=j
goto b
}
if uint32(l2)<=307199{goto g
}
x= *_i32(a,uint32(l0)+180)
n=x+l2
if n==0{goto c
}
e=n
f=307200
d: *_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=e
Fn24486(m,l0,8447213,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g=56
b:m.G0=b+16
return g
a:return 0
e:i=36
goto f
c:o=0
z= *_i32(a,uint32(l0)+192)
if uint32(z-100)<=99{goto h
}
p=o
i: *_i32(a,uint32(l0)+184)=p
g=o
goto b
g:u= *_i32(a,uint32(l0)+2364)
c=u+l2
*_i32(a,uint32(l0)+2364)=c
v= *_i32(a,uint32(l0)+180)
d=v+l2
*_i32(a,uint32(l0)+180)=d
w= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=w+l2
k=307200
if uint32(k)<uint32(d){e=d
f=k
goto d
}
l=6144000
if uint32(l)<uint32(c){e=c
f=l
goto d
}
goto c
h:A= *_i32(a,uint32(l0)+176)
p=A
goto i
}
func Fn24969(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,y,z int64
var k,b,A,l,i,B,C,n,o,p,f,q,D,E,r,s int32
var t,u,F,v,G,w,H,I,J,c,g,x,K,L,j,d int32
var N,e int32
*_i32(a,uint32(l4))=0
h= *_i64(a,uint32(l0)+464)
if h!=0{goto f
}
b=l2
g:A=int32(*_u8(a,uint32(l0)+277))
if A&32!=0{goto h
}
i:u=Fn25145(m,l0,l1,b,0,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if u==0{goto c
}
e=u
b:return e
f:if h<base.I64_extend_i32_u(l2-l3){goto j
}
k=l2
k:b=k
goto g
j:k=l3+base.I32_wrap_i64(h)
goto k
d:g=0
if c==g{e=g
goto b
}
if l3!=0{goto l
}
j=c
m:if uint32(j)<=uint32(l3){e=g
goto b
}
d=j-l3
Fn24485(m,l0,4,l1+l3,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
y= *_i64(a,uint32(l0)+144)
*_i64(a,uint32(l0)+144)=y+base.I64_extend_i32_u(d)
if d!=0{goto n
}
o:e=g
goto b
c:J= *_i32(a,uint32(l4))
c=J
goto d
e:v=Fn25145(m,l0,l1,b,1,l4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if v!=0{e=v
goto b
}
w= *_i32(a,uint32(l4))
if b!=w{c=w
goto d
}
H=int32(*_u16(a,uint32(l0)+277))
I=H|64
*_u16(a,uint32(l0)+277)=uint16(I)
goto c
h:l=l0+212
i= *_i32(a,uint32(l))
if i==0{goto p
}
B= *_i32(a,uint32(i)+8)
C= *_i32(a,uint32(i)+12)
n=base.B2i32(uint32(C)<=uint32(B))
q:if n!=0{goto e
}
o=0
p= *_i32(a,uint32(l))
if p==o{goto r
}
f=p
q=o
s:D= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+8)
r=D+q-E
s= *_i32(a,uint32(f))
if s!=0{f=s
q=r
goto s
}
t=r
t:if t==b{goto e
}
goto i
p:n=1
goto q
r:t=0
goto t
a:return 0
l:if uint32(l3)<uint32(c){goto u
}
x=c
v:Fn24485(m,l0,2,l1,x)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l4))
j=L
goto m
u:x=l3
goto v
n:z= *_i64(a,uint32(l0)+1136)
*_i64(a,uint32(l0)+1136)=z+base.I64_extend_i32_u(d)
Fn24962(m,l0+1152,d)
a=m.M
goto o
}
func Fn25079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,L,c,t,N,O,P,Q,R,u,g,S,v,w,x,l int32
var y,n,z,e,A,B,C,f,D,E,h,o,p,F,G,H int32
var T,I,b int32
var i,q,r,J,U,s,K,j,k int64
d=0
L=m.G0
c=L-32
m.G0=c
t=Fn25192(m,l1,8746156)
a=m.M
N=m.ExcPending
if N!=0{goto e
}
if uint32(l3)<4{b=d
goto a
}
if t==0{b=d
goto a
}
O=int32(*_u8(a,uint32(l2)))
if 9<uint32((O-48)&255){b=d
goto a
}
P=int32(*_u8(a,uint32(l2)+1))
if 9<uint32((P-48)&255){b=d
goto a
}
Q=int32(*_u8(a,uint32(l2)+2))
if 9<uint32((Q-48)&255){b=d
goto a
}
R=base.B2i32(l3==5)
if R==0{goto f
}
g: *_i32(a,uint32(c)+12)=c+26
if l3==5{goto h
}
g=3
i:if g!=0{goto j
}
k:S=0
*_u8(a,uint32(c+26+g))=uint8(S)
v=c+12
w=c+16
if l3==5{goto l
}
i=999
m:q=0
*_i64(a,uint32(w))=q
x=8
l= *_i32(a,uint32(v))
y=int32(*_u8(a,uint32(l)))
if uint32((y-58)&255)<246{o=x
goto c
}
n=int32(*_u8(a,uint32(y)+uint32(_consts[172])))
if n==0{o=x
goto c
}
if 10<=i{goto n
}
C=n
f=l+1
K=q
o:j=K*10+base.I64_extend_i32_u(C)&15
if i<j{goto p
}
D=int32(*_u8(a,uint32(f)))
if uint32((D-58)&255)<246{h=f
k=j
goto b
}
E=int32(*_u8(a,uint32(D)+uint32(_consts[172])))
if E!=0{C=E
f=f+1
K=j
goto o
}
h=f
k=j
b: *_i32(a,uint32(v))=h
*_i64(a,uint32(w))=k
o=0
c:p=o
d:if p!=0{b=d
goto a
}
F=1
G= *_i32(a,uint32(c)+16)
if G!=F{goto q
}
H=0
r: *_i32(a,uint32(l4))=H
b=F
a:m.G0=c+32
return b
e:return 0
s:if u!=45{b=d
goto a
}
T= *_i32(a,uint32(t)+108)
switch T-2{case 0,5:goto t
default:b=d
goto a
}
f:u=int32(*_u8(a,uint32(l2)+3))
if u!=32{goto s
}
goto g
h:g=5
goto i
j:base.MemoryCopy(m,c+26,l2,g)
goto k
l:i=99999
goto m
n:z=n
e=l+1
r=q
u:J=base.I64_extend_i32_u(z)&15
U=base.I64_div_s(i-J,int64(10))
if U<r{goto v
}
s=r*10+J
A=int32(*_u8(a,uint32(e)))
if uint32((A-58)&255)<246{h=e
k=s
goto b
}
B=int32(*_u8(a,uint32(A)+uint32(_consts[172])))
if B!=0{z=B
e=e+1
r=s
goto u
}
h=e
k=s
goto b
v:p=7
goto d
p:p=7
goto d
q:H=G
goto r
t:I=1
*_i32(a,uint32(l4))=I
b=I
goto a
}
func Fn25315(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,k,l,n,b,g,h,e,o,p,q,r,s,t,f,u int32
var v,i,w,x,y,z,A,B,C,j,D,E,c int32
d=0
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
b=n-16
m.G0=b
g=1
*_u8(a,uint32(l2))=uint8(g)
h=int32(*_u8(a,uint32(l0)+17))
if h&g==0{c=d
goto a
}
if h&2!=0{c=d
goto a
}
e= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(e)+108)
if o!=3{c=d
goto a
}
p= *(*int32)(unsafe.Add(a,_consts[173]))
q= *_i32(a,uint32(p)+28)
if q==0{c=d
goto a
}
r= *_i32(a,uint32(e)+36)
*_i32(a,uint32(e)+36)=l1
s= *_i32(a,uint32(e))
t= *_i32(a,uint32(s)+28)
f=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,1,l2)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
if l1==0{goto b
}
v=int32(*_u8(a,uint32(l1)+1075))
if v&64==0{goto b
}
i= *_i32(a,uint32(l1)+2064)
if i!=0{goto e
}
f:x= *_i32(a,uint32(l0))
y= *_i32(a,uint32(x)+8)
if y<=0{goto b
}
z=int32(*_u8(a,uint32(l2)))
*_i32(a,uint32(b)+4)=z
*_i32(a,uint32(b))=f
Fn24491(m,l1,l0,9093431,b)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
b:B= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(B)+36)=r
if f!=0{goto g
}
C=int32(*_u8(a,uint32(l2)))
j=C<<1
h:D=int32(*_u8(a,uint32(l0)+17))
E=j|D&253
*_u8(a,uint32(l0)+17)=uint8(E)
c=f
a:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
c:return 0
e:w= *_i32(a,uint32(i)+4)
if w<=0{goto b
}
goto f
g:j=2
goto h
}
func Fn25415(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var g,h,n,x,i,o,d,e int64
var p,j,q,k,r,b,s,t,u,c,v,w,f,l int32
g=0
*_i64(a,uint32(l1))=g
p=8
j= *_i32(a,uint32(l0))
q=int32(*_u8(a,uint32(j)))
if uint32((q-58)&255)<246{l=p
goto b
}
k=int32(*_u8(a,uint32(q)+uint32(_consts[172])))
if k==0{l=p
goto b
}
if 10<=l2{goto c
}
u=k
c=j+1
o=g
d:d=o*10+base.I64_extend_i32_u(u)&15
if l2<d{goto e
}
v=int32(*_u8(a,uint32(c)))
if uint32((v-58)&255)<246{f=c
e=d
goto a
}
w=int32(*_u8(a,uint32(v)+uint32(_consts[172])))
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
x=base.I64_div_s(l2-n,int64(10))
if x<h{goto g
}
i=h*10+n
s=int32(*_u8(a,uint32(b)))
if uint32((s-58)&255)<246{f=b
e=i
goto a
}
t=int32(*_u8(a,uint32(s)+uint32(_consts[172])))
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
func Fn25417(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var g,h,n,x,i,o,d,e int64
var p,j,q,k,r,b,s,t,u,c,v,w,f,l int32
g=0
*_i64(a,uint32(l1))=g
p=8
j= *_i32(a,uint32(l0))
q=int32(*_u8(a,uint32(j)))
if uint32((q-56)&255)<248{l=p
goto b
}
k=int32(*_u8(a,uint32(q)+uint32(_consts[172])))
if k==0{l=p
goto b
}
if 8<=l2{goto c
}
u=k
c=j+1
o=g
d:d=base.I64_extend_i32_u(u)&15+o<<3
if l2<d{goto e
}
v=int32(*_u8(a,uint32(c)))
if uint32((v-56)&255)<248{f=c
e=d
goto a
}
w=int32(*_u8(a,uint32(v)+uint32(_consts[172])))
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
x=base.I64_div_s(l2-n,int64(8))
if x<h{goto g
}
i=h<<3+n
s=int32(*_u8(a,uint32(b)))
if uint32((s-56)&255)<248{f=b
e=i
goto a
}
t=int32(*_u8(a,uint32(s)+uint32(_consts[172])))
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
func Fn25853(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var v,b,d,j,e,k,w,x,y,h,l,n,i,f,c,g int32
var z,A,B,o,p,C,D,E,q,r,F,G,H,s,t,I int32
var J,K,u int32
v=int32(*_u8(a,uint32(l0)+11))
b=int32(uint32(v+7)>>3)
d= *_i32(a,uint32(l0)+4)
if uint32(d)<=uint32(b){}else{j=(d-b)&3
if j==0{n=b
i=b+l1
}else{e=0
for{k=e+(l1+b)
w=int32(*_u8(a,uint32(e+l1)))
x=int32(*_u8(a,uint32(k)))
y=w+x
*_u8(a,uint32(k))=uint8(y)
h=e+1
if j!=h{e=h
continue
}
break
break
}
l=h+b
n=l
i=l+l1
}
if 4294967292<uint32(b-d){}else{f=0
for{c=f+i
g=i-b+f
z=int32(*_u8(a,uint32(g)))
A=int32(*_u8(a,uint32(c)))
B=z+A
*_u8(a,uint32(c))=uint8(B)
o=1
p=c+o
C=int32(*_u8(a,uint32(g+o)))
D=int32(*_u8(a,uint32(p)))
E=C+D
*_u8(a,uint32(p))=uint8(E)
q=2
r=c+q
F=int32(*_u8(a,uint32(g+q)))
G=int32(*_u8(a,uint32(r)))
H=F+G
*_u8(a,uint32(r))=uint8(H)
s=3
t=c+s
I=int32(*_u8(a,uint32(g+s)))
J=int32(*_u8(a,uint32(t)))
K=I+J
*_u8(a,uint32(t))=uint8(K)
u=f+4
if d-n!=u{f=u
continue
}
break
break
}
}
}
return
}
func Fn25910(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,c,r,b,e,s,h,t,i,u,v,w,x,y,f,z int32
var j,k,A,l,B,C,D,n,o,E,p,F,G,g,q,H int32
var I int32
d=l1
c=l3
r=m.G0
b=r-16
m.G0=b
if l0!=0{goto c
}
d:m.G0=b+16
return
e:Fn25806(m,l0,8771602)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
c:if c<0{goto e
}
*_i32(a,uint32(l0)+832)=34
*_u8(a,uint32(b)+11)=uint8(d)
e=8
s=int32(uint32(d)>>(uint(e)%32))
*_u8(a,uint32(b)+10)=uint8(s)
h=16
t=int32(uint32(d)>>(uint(h)%32))
*_u8(a,uint32(b)+9)=uint8(t)
i=24
u=int32(uint32(d)>>(uint(i)%32))
*_u8(a,uint32(b)+8)=uint8(u)
*_u8(a,uint32(b)+7)=uint8(c)
v=int32(uint32(c)>>(uint(e)%32))
*_u8(a,uint32(b)+6)=uint8(v)
w=int32(uint32(c)>>(uint(h)%32))
*_u8(a,uint32(b)+5)=uint8(w)
x=int32(uint32(c)>>(uint(i)%32))
*_u8(a,uint32(b)+4)=uint8(x)
Fn25902(m,l0,b+4,e)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0)+388)=d
f=0
z=Fn14991(m,f,f,f)
a=m.M
*_i32(a,uint32(l0)+416)=z
j= *_i32(a,uint32(l0)+220)
k=768
A=int32(*_u8(a,uint32(l0)+391))
if A&32!=0{goto f
}
l=base.B2i32(j&2048==0)
g:if l==0{goto h
}
B= *_i32(a,uint32(l0)+416)
C=Fn14991(m,B,b+8,4)
a=m.M
*_i32(a,uint32(l0)+416)=C
h: *_i32(a,uint32(l0)+832)=66
if l2==0{goto a
}
if c==0{goto a
}
Fn25902(m,l0,l2,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if c==0{goto a
}
n= *_i32(a,uint32(l0)+220)
o=768
E=int32(*_u8(a,uint32(l0)+391))
if E&32!=0{goto i
}
p=base.B2i32(n&2048==0)
j:if p==0{goto a
}
F= *_i32(a,uint32(l0)+416)
G=Fn14991(m,F,l2,c)
a=m.M
*_i32(a,uint32(l0)+416)=G
a: *_i32(a,uint32(l0)+832)=130
g= *_i32(a,uint32(l0)+416)
q=8
*_i32(a,uint32(b)+12)=int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(g,q)
Fn25902(m,l0,b+12,4)
a=m.M
H=m.ExcPending
if H==0{goto d
}
b:return
f:l=base.B2i32(j&k!=k)
goto g
i:p=base.B2i32(n&o!=o)
goto j
}
func Fn26059(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){b:=m.M
var k,e,c,A,l,n,d,f,o,g,p,a,q,B,C,r int32
var D,E,h,i,s,t,u,j,v,F,w,x,y,G,z int32
k=1
e=l3>>16
if e<=k{goto a
}
c=e
b:A=base.I32_div_s(int32(65536),c*l1)
if 0<l0{goto c
}
d:return
a:c=k
goto b
c:l=2
n=c&3
d=l4+l2<<(uint(l)%32)
f=l5
o=0
e:g=0
if e<4{goto f
}
p=0
a=d
q=g
g:B= *(*int32)(unsafe.Add(b,uint32(a+12)))
C= *(*int32)(unsafe.Add(b,uint32(a+8)))
r=4
D= *(*int32)(unsafe.Add(b,uint32(a+r)))
E= *(*int32)(unsafe.Add(b,uint32(a)))
h=B+(C+(D+(E+q)))
i=p-r
if 0-c&-4!=i{p=i
a=a+16
q=h
goto g
}
if n==0{y=h
goto h
}
s=h
t=0-i
i:u=n
j=d+t<<2
v=s
j:F= *(*int32)(unsafe.Add(b,uint32(j)))
w=F+v
x=u-1
if x!=0{u=x
j=j+4
v=w
goto j
}
y=w
h:G=int32(uint32(y*A)>>16)
*(*uint16)(unsafe.Add(b,uint32(f)))=uint16(G)
z=o+1
if z!=l0{d=d+c<<(uint(l)%32)
f=f+2
o=z
goto e
}
goto d
f:s=g
t=g
goto i
}
func Fn26208(m*base.Module,l0 int32){a:=m.M
var h,v,w,x,b,e,d,y,i,z,j,A,B,C,D,E int32
var k,f,l,g,n,F,G,o,p,H,I,q,r,c,J,K int32
var s,t,L,u,N int32
_=D
h=0
v=m.G0
w=m.G4
if v-w<65536{goto b
}
x=m.G0
m.G0=x-32
b=h
e=h
c:d= *_i32(a,uint32(l0)+12)
y=int32(*_u8(a,uint32(l0)+16))
if uint32(y)<=uint32(e){goto d
}
i=d+b
z= *_i32(a,uint32(i))
if z<=0{g=d
goto a
}
j=i+1216
A= *_i32(a,uint32(j))
if A==0{g=d
goto a
}
B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+8)
D=m.T0[C].(func(*base.Module,int32,int32)int32)(m,B,j)
a=m.M
E=m.ExcPending
if E!=0{goto e
}
k= *_i32(a,uint32(l0)+12)
f=k+b
l=0
*_i32(a,uint32(f))=l
*_i32(a,uint32(f+1224))=l
*_i64(a,uint32(f+1216))=0
g=k
a:n= *_i32(a,uint32(g+b+76))
if n!=0{goto f
}
g:G= *_i32(a,uint32(l0)+12)
o=G+b
*_i32(a,uint32(o+76))=0
p= *_i32(a,uint32(o+80))
if p!=0{goto h
}
i:I= *_i32(a,uint32(l0)+12)
q=I+b
r=0
*_i32(a,uint32(q+80))=r
c=q+1228
if c==r{goto j
}
J= *_i32(a,uint32(c)+80)
if J!=0{goto k
}
l:s= *_i32(a,uint32(c)+68)
if s!=0{goto m
}
n:t= *_i32(a,uint32(c)+72)
if t!=0{goto o
}
p:Fn26182(m,c)
a=m.M
base.MemoryFill(m,c,int32(0),int32(148))
j:b=b+22668
e=e+1
goto c
b:base.Wasm_trap_unreachable()
for{}
q:N=m.G0
m.G0=N+32
return
d:if d!=0{goto r
}
s:u=0
*_u8(a,uint32(l0)+16)=uint8(u)
*_i32(a,uint32(l0)+12)=u
goto q
e:return
f:F= *_i32(a,uint32(n-4))
Fn38023(m,F)
a=m.M
goto g
h:H= *_i32(a,uint32(p-4))
Fn38023(m,H)
a=m.M
goto i
k:K= *_i32(a,uint32(c)+76)
Fn26114(m,K)
a=m.M
goto l
m:Fn26177(m,s)
a=m.M
goto n
o:Fn26180(m,t)
a=m.M
goto p
r:L= *_i32(a,uint32(d-4))
Fn38023(m,L)
a=m.M
goto s
}
func Fn26826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var g,h,d,e,w,x,k,l,b,n,c,f,al,y,am,an int32
var ao,z,ap,aq,o,i,A,p,B,C,D,E,F,G,q,H int32
var I,J,K,L,N,O,P,Q,R,S,r,T,j,U,V,W int32
var s,X,ar,Y,Z,aa,ab,t,ac,as,ad,ae,af,ag,u,ah int32
var at,ai,aj,v,ak,au int32
if l0==0{goto a
}
if l2!=0{g=int32(*_u8(a,uint32(l10)))
h=int32(*_u8(a,uint32(l9)))
d=int32(*_u8(a,uint32(l8)))
e=int32(*_u8(a,uint32(l7)))
w=int32(*_u8(a,uint32(l6)))
x=4
k=w+x
l=int32(*_u8(a,uint32(l3)))
b=3
n=int32(*_u8(a,uint32(l4)))
c=1
f=int32(*_u8(a,uint32(l5)))
al=int32(uint32(e+(k+l*b+n<<(uint(c)%32)+f))>>(uint(b)%32))
*_u8(a,uint32(l4))=uint8(al)
y=k+n
am=int32(uint32(d+(e+(y+(f+l)<<(uint(c)%32))))>>(uint(b)%32))
*_u8(a,uint32(l5))=uint8(am)
an=int32(uint32(h+(d+(f+(n+(e+l))+w<<(uint(c)%32)))+x)>>(uint(b)%32))
*_u8(a,uint32(l6))=uint8(an)
ao=int32(uint32(g+(h+(d+(f+y+e<<(uint(c)%32)))))>>(uint(b)%32))
*_u8(a,uint32(l7))=uint8(ao)
z=e+k
ap=int32(uint32(h+(f+z)+(d+g)<<(uint(c)%32))>>(uint(b)%32))
*_u8(a,uint32(l8))=uint8(ap)
aq=int32(uint32(g+(d+z)+(g+h)<<(uint(c)%32))>>(uint(b)%32))
*_u8(a,uint32(l9))=uint8(aq)
return
}
a:o= -128
i=127
A=int32(*_u8(a,uint32(l7)))
p=128
B=base.I32_extend8_s(A^p)
C=int32(*_u8(a,uint32(l5)))
D=base.I32_extend8_s(C^p)
E=int32(*_u8(a,uint32(l8)))
F=base.I32_extend8_s(E^p)
G=D-F
if i<=G{goto b
}
q=G
c:if q<= -128{goto d
}
H=q
e:I=int32(*_u8(a,uint32(l6)))
J=C-I
K=31
L=J>>(uint(K)%32)
N=E-A
O=N>>(uint(K)%32)
P=base.B2i32(uint32(J^L-L)<=uint32(l1))&base.B2i32(uint32(N^O-O)<=uint32(l1))
if P!=0{goto f
}
Q=H
g:R=base.I32_extend8_s(I^128)
S=Q+(B-R)*3
if S<= -128{goto h
}
r=S
i:if 127<=r{goto j
}
T=r
k:j=l0&T
if 123<=j{goto l
}
U=j
m:V=base.I32_extend8_s(U+4)>>3
W=B-V
if 127<=W{goto n
}
s=W
o:if s<= -128{goto p
}
X=s
q:ar=X^128
*_u8(a,uint32(l7))=uint8(ar)
Y=124
if Y<=j{goto r
}
Z=j
s:aa=3
ab=R+base.I32_extend8_s(Z+aa)>>(uint(aa)%32)
if 127<=ab{goto t
}
t=ab
u:if t<= -128{goto v
}
ac=t
w:as=ac^128
*_u8(a,uint32(l6))=uint8(as)
ad=1
if P!=0{goto x
}
ae=0
y:af=base.I32_extend8_s(ae)
ag=F-af
if 127<=ag{goto z
}
u=ag
A:if u<= -128{goto B
}
ah=u
C:at=ah^128
*_u8(a,uint32(l8))=uint8(at)
ai=127
aj=af+D
if ai<=aj{goto D
}
v=aj
E:if v<= -128{goto F
}
ak=v
G:au=ak^128
*_u8(a,uint32(l5))=uint8(au)
return
b:q=i
goto c
d:H=o
goto e
f:Q=0
goto g
h:r=o
goto i
j:T=i
goto k
l:U=123
goto m
n:s=i
goto o
p:X=o
goto q
r:Z=Y
goto s
t:t=127
goto u
v:ac= -128
goto w
x:ae=int32(uint32(V+ad)>>(uint(ad)%32))
goto y
z:u=127
goto A
B:ah= -128
goto C
D:v=ai
goto E
F:ak= -128
goto G
}
func Fn26841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,o,ay,az,x,F,G,y,H,p,I,i,J,j,K,q int32
var L,z,N,O,P,Q,c,R,S,T,U,e,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,aA,f,ai,g,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,A,r,s,t,u,B,v,w int32
var k,l,au,av,C,D,d,E,h,n,aB,aw,aC,aD,aE,ax int32
var aF,aG int32
b=l1<<1
o=0
b:if o==8{return
}
ay=int32(*_u8(a,uint32(l3)))
az=int32(*_u8(a,uint32(l2)))
x=o+(l0-l1<<3)
F=int32(*_u16(a,uint32(x)))
G=x+b
y=int32(*_u16(a,uint32(G)))
H=b+G
p=int32(*_u16(a,uint32(H)))
I=b+H
i=int32(*_u16(a,uint32(I)))
J=b+I
j=int32(*_u16(a,uint32(J)))
K=b+J
q=int32(*_u16(a,uint32(K)))
L=b+K
z=int32(*_u16(a,uint32(L)))
N=b+L
O=int32(*_u16(a,uint32(N)))
P=l5-8
Q=p-q
c=31
R=Q>>(uint(c)%32)
S=1
T=i-j
U=T>>(uint(c)%32)
e=base.I32_extend16_s(ay<<(uint(P)%32))
V=O-z
W=V>>(uint(c)%32)
X=z-q
Y=X>>(uint(c)%32)
Z=q-j
aa=Z>>(uint(c)%32)
ab=p-i
ac=ab>>(uint(c)%32)
ad=F-y
ae=ad>>(uint(c)%32)
af=y-p
ag=af>>(uint(c)%32)
ah=0-base.B2i32(int32(uint32(Q^R-R)>>(uint(S)%32))+(T^U-U)<<(uint(S)%32)<=base.I32_extend16_s(az<<(uint(P)%32)))&(base.B2i32(V^W-W<=e)&(base.B2i32(X^Y-Y<=e)&(base.B2i32(Z^aa-aa<=e)&(base.B2i32(ab^ac-ac<=e)&(base.B2i32(ad^ae-ae<=e)&base.B2i32(af^ag-ag<=e))))))
aA=int32(*_u8(a,uint32(l4)))
f=int32(65536)<<(uint(l5-8)%32)>>16
ai=O-j
g=31
aj=ai>>(uint(g)%32)
ak=F-i
al=ak>>(uint(g)%32)
am=z-j
an=am>>(uint(g)%32)
ao=y-i
ap=ao>>(uint(g)%32)
aq=p-i
ar=aq>>(uint(g)%32)
as=q-j
at=as>>(uint(g)%32)
A=N+l1*-12
r=b+A
s=b+r
t=b+s
u=b+t
B=b+u
if ah==0{goto a
}
if 0-base.B2i32(ai^aj-aj<=f)&(base.B2i32(ak^al-al<=f)&(base.B2i32(am^an-an<=f)&(base.B2i32(ao^ap-ap<=f)&(base.B2i32(aq^ar-ar<=f)&base.B2i32(as^at-at<=f)))))==0{goto a
}
v=int32(*_u16(a,uint32(b+B)))
w=int32(*_u16(a,uint32(B)))
k=int32(*_u16(a,uint32(u)))
l=int32(*_u16(a,uint32(r)))
au=int32(*_u16(a,uint32(s)))
av=4
C=au+av
D=int32(*_u16(a,uint32(x)))
d=3
E=int32(*_u16(a,uint32(A)))
h=1
n=int32(*_u16(a,uint32(t)))
aB=int32(uint32(l+(C+D*d+E<<(uint(h)%32))+n)>>(uint(d)%32))
*_u16(a,uint32(A))=uint16(aB)
aw=C+E
aC=int32(uint32(k+(n+(aw+(l+D)<<(uint(h)%32))))>>(uint(d)%32))
*_u16(a,uint32(r))=uint16(aC)
aD=int32(uint32(w+(k+(l+(E+(n+D))+au<<(uint(h)%32)))+av)>>(uint(d)%32))
*_u16(a,uint32(s))=uint16(aD)
aE=int32(uint32(v+(w+(k+(aw+l+n<<(uint(h)%32)))))>>(uint(d)%32))
*_u16(a,uint32(t))=uint16(aE)
ax=C+n
aF=int32(uint32(w+(l+ax)+(k+v)<<(uint(h)%32))>>(uint(d)%32))
*_u16(a,uint32(u))=uint16(aF)
aG=int32(uint32(v+(k+ax)+(v+w)<<(uint(h)%32))>>(uint(d)%32))
*_u16(a,uint32(B))=uint16(aG)
c:o=o+2
goto b
a:Fn26836(m,ah,aA,r,s,t,u,l5)
a=m.M
goto c
}
func Fn26844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var h,i,e,f,p,q,k,l,c,n,d,g,O,r,P,Q int32
var R,s,S,T,t,u,b,v,w,x,U,y,z,A,B,C int32
var D,E,F,G,H,I,J,j,V,K,W,X,L,Y,Z,aa int32
var ab,N,o,ac,ad,ae,af int32
if l0==0{goto a
}
if l2!=0{h=int32(*_u16(a,uint32(l10)))
i=int32(*_u16(a,uint32(l9)))
e=int32(*_u16(a,uint32(l8)))
f=int32(*_u16(a,uint32(l5)))
p=int32(*_u16(a,uint32(l6)))
q=4
k=p+q
l=int32(*_u16(a,uint32(l3)))
c=3
n=int32(*_u16(a,uint32(l4)))
d=1
g=int32(*_u16(a,uint32(l7)))
O=int32(uint32(f+(k+l*c+n<<(uint(d)%32))+g)>>(uint(c)%32))
*_u16(a,uint32(l4))=uint16(O)
r=k+n
P=int32(uint32(e+(g+(r+(f+l)<<(uint(d)%32))))>>(uint(c)%32))
*_u16(a,uint32(l5))=uint16(P)
Q=int32(uint32(i+(e+(f+(n+(g+l))+p<<(uint(d)%32)))+q)>>(uint(c)%32))
*_u16(a,uint32(l6))=uint16(Q)
R=int32(uint32(h+(i+(e+(r+f+g<<(uint(d)%32)))))>>(uint(c)%32))
*_u16(a,uint32(l7))=uint16(R)
s=k+g
S=int32(uint32(i+(f+s)+(e+h)<<(uint(d)%32))>>(uint(c)%32))
*_u16(a,uint32(l8))=uint16(S)
T=int32(uint32(h+(e+s)+(h+i)<<(uint(d)%32))>>(uint(c)%32))
*_u16(a,uint32(l9))=uint16(T)
return
}
a:t=int32(*_u16(a,uint32(l5)))
u=l11-8
b=int32(128)<<(uint(u)%32)
v=base.I32_extend16_s(t-b)
w=int32(*_u16(a,uint32(l8)))
x=base.I32_extend16_s(w-b)
U=Fn26837(m,v-x,l11)
a=m.M
y=base.I32_extend16_s(l1<<(uint(u)%32))
z=int32(*_u16(a,uint32(l6)))
A=t-z
B=31
C=A>>(uint(B)%32)
D=int32(*_u16(a,uint32(l7)))
E=w-D
F=E>>(uint(B)%32)
G=base.B2i32(A^C-C<=y)&base.B2i32(E^F-F<=y)
if G!=0{goto b
}
H=U
c:I=base.I32_extend16_s(D-b)
J=base.I32_extend16_s(z-b)
j=3
V=Fn26837(m,H+(I-J)*j,l11)
a=m.M
K=V&l0
W=Fn26837(m,K+4,l11)
a=m.M
X=Fn26837(m,K+j,l11)
a=m.M
L=W>>(uint(j)%32)
Y=Fn26837(m,I-L,l11)
a=m.M
Z=int32(int64(Y)+int64(b))
*_u16(a,uint32(l7))=uint16(Z)
aa=Fn26837(m,X>>(uint(j)%32)+J,l11)
a=m.M
ab=int32(int64(aa)+int64(b))
*_u16(a,uint32(l6))=uint16(ab)
N=1
if G!=0{goto d
}
o=0
e:ac=Fn26837(m,x-o,l11)
a=m.M
ad=int32(int64(ac)+int64(b))
*_u16(a,uint32(l8))=uint16(ad)
ae=Fn26837(m,o+v,l11)
a=m.M
af=int32(int64(ae)+int64(b))
*_u16(a,uint32(l5))=uint16(af)
return
b:H=0
goto c
d:o=(L+N)>>(uint(N)%32)
goto e
}
func Fn27048(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,i,d,j,k,g,l,n,o,p,q,e,r int64
var h,f,s,t,u,v int32
b=int64(*_i32(a,uint32(l0)+12))
c=int64(*_i32(a,uint32(l0)+8))
i=int64(*_i32(a,uint32(l0)+4))
d=int64(*_i32(a,uint32(l0)))
if b|(c|(i|d))==0{h=0
s=h
t=h
u=0
v=h
}else{f=l2*20+25278240
j=int64(*_i32(a,uint32(f-188)))
k=j*i
g=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
l=k+g
n=int64(*_i32(a,uint32(f-192)))
o=int64(*_i32(a,uint32(f-184)))
p=int64(*_i32(a,uint32(f-196)))
q=n*d-(o*b+p*c)
e=base.I64_extend_i32_u(l2)
r=b*n+d*p+c*o
s=base.I32_wrap_i64(((d-c+b)*j+g)>>(uint(e)%64))
t=base.I32_wrap_i64((l+q)>>(uint(e)%64))
u=base.I32_wrap_i64((l+r)>>(uint(e)%64))
v=base.I32_wrap_i64((g-k+q+r)>>(uint(e)%64))
}
*_i32(a,uint32(l1)+8)=s
*_i32(a,uint32(l1)+12)=v
*_i32(a,uint32(l1)+4)=t
*_i32(a,uint32(l1))=u
return
}
func Fn27121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q int32
var r,s int64
*_i32(a,uint32(l0)+160)=l9
*_i32(a,uint32(l0)+144)=l8
*_i32(a,uint32(l0)+140)=l7
*_i32(a,uint32(l0)+132)=l6
*_i32(a,uint32(l0)+128)=l5
*_i32(a,uint32(l0)+104)=l4
*_i32(a,uint32(l0)+100)=l3
*_i32(a,uint32(l0)+96)=l2
*_i32(a,uint32(l0)+92)=l1
*_i64(a,uint32(l0))=0
b=4096
c=288
d=10
*_i32(a,uint32(l0)+168)=b-int32(uint32(c)>>(uint(l5)%32))<<(uint(d)%32)
*_i32(a,uint32(l0)+164)=b-int32(uint32(c)>>(uint(l6)%32))<<(uint(d)%32)
if l9!=0{e=25279624
o=e
p=e
}else{f=25282176
g=int32(*_u8(a,uint32(l12)))
if g!=4{h=25280768
}else{h=f
}
if 5<=l2{i=f
}else{i=h
}
j=25282176
k=int32(*_u8(a,uint32(l12)+2))
if k!=4{l=25280768
}else{l=j
}
if 5<=l1{n=j
}else{n=l
}
o=i+g<<3
p=n+k<<3
}
*_i32(a,uint32(l0)+136)=l10
*_i32(a,uint32(l0)+88)=o
*_i32(a,uint32(l0)+84)=p
r= *_i64(a,uint32(l11))
*_i64(a,uint32(l0)+108)=r
s= *_i64(a,uint32(l11)+8)
*_i64(a,uint32(l0)+116)=s
q= *_i32(a,uint32(l11)+16)
*_i32(a,uint32(l0)+124)=q
return
}
func Fn27413(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,i,f,w,x,g,y,j,k,z,l,c,d,n,o,p int32
var A,e,B,C,q,D,E,F,G,H,r,I,s,J,K,t int32
var L,N,O,P,Q,R,u,b int32
var S,T,U,V,W,X float64
var Y,v,Z int64
h=0
i= *_i32(a,uint32(l1))
if i==h{goto e
}
f= *_i32(a,uint32(l0)+2824)
w=int32(*_i8(a,uint32(f)+uint32(_consts[174])))
x=int32(*_u8(a,uint32(f)+uint32(_consts[175])))
g=h
f:y= *_i32(a,uint32(f)+uint32(_consts[176]))
if g<=y{goto g
}
return 0
e:return 8
b:g=g+1
goto f
g:j=g<<2
k=i+j
*_i32(a,uint32(k))=31
z= *_i32(a,uint32(f)+uint32(_consts[177]))
if int32(uint32(z)>>(uint(g)%32))&1==0{goto b
}
l=int32(*_u8(a,uint32(g+(f+50129))))
c= *_i32(a,uint32(j+(f+24072)))
d=0
h:if d==28{goto b
}
if d&26==2{goto c
}
if int32(1)<<(uint(d)%32)&133172224!=0{goto i
}
n=0
j:if n!=0{goto c
}
if d==27{goto c
}
o=c+d*1968
p=int32(*_u8(a,uint32(o)+uint32(_consts[178])))
if p==7{goto d
}
if p==0{goto d
}
b=19
a:if b==21{*_i32(a,uint32(k))=d
goto b
}
c:d=d+1
goto h
i:n=base.B2i32(uint32(d)<=26)
goto j
d:A= *_i32(a,uint32(c)+60)
e=d*80
B= *_i32(a,uint32(e)+uint32(_consts[179]))
if B<A{goto k
}
C= *_i32(a,uint32(c)+64)
q=e+25383696
D= *_i32(a,uint32(e)+uint32(_consts[180]))
if D<C{goto l
}
E= *_i32(a,uint32(c)+68)
F= *_i32(a,uint32(e)+uint32(_consts[181]))
if F<E{goto m
}
G= *_i32(a,uint32(c)+84)
H= *_i32(a,uint32(e)+uint32(_consts[182]))
if H<G{goto n
}
r= *_i32(a,uint32(e)+uint32(_consts[183]))
I= *_i32(a,uint32(c)+80)
if r<I{goto o
}
s= *_i32(a,uint32(c)+72)
J= *_i32(a,uint32(e)+uint32(_consts[184]))
if J<s{goto p
}
S= *_f64(a,uint32(o)+uint32(_consts[185]))
Y= *_i64(a,uint32(e)+uint32(_consts[186]))
if base.F64_gt(S,base.F64_convert_i64_s(Y))!=0{goto q
}
v= *_i64(a,uint32(c)+96)
Z= *_i64(a,uint32(e)+uint32(_consts[187]))
if Z<v{goto r
}
K= *_i32(a,uint32(c)+76)
if r*120<K{goto s
}
t= *_i32(a,uint32(c)+4)
if 9437184<t{goto t
}
L= *_i32(a,uint32(c)+8)
if 4096<L{goto u
}
N= *_i32(a,uint32(c)+12)
if N<8{goto v
}
O= *_i32(a,uint32(c)+16)
if O<8{goto w
}
P= *_i32(a,uint32(c)+24)
if P<16{goto x
}
Q= *_i32(a,uint32(c)+28)
if Q<16{goto y
}
R= *_i32(a,uint32(c)+20)
if R==0{goto z
}
T= *_f64(a,uint32(c)+48)
U=Fn29244(m,q,l,x,v)
a=m.M
if base.F64_lt(T,U)!=0{goto A
}
V= *_f64(a,uint32(c)+32)
W= *_f64(a,uint32(c)+40)
X=Fn29241(m,q,l,w)
a=m.M
if base.F64_gt(base.F64_div(base.F64_mul(V,float64(8)),W),X)==0{goto B
}
b=18
goto a
k:b=0
goto a
l:b=1
goto a
m:b=2
goto a
n:b=5
goto a
o:b=6
goto a
p:b=13
goto a
q:b=14
goto a
r:b=15
goto a
s:b=7
goto a
t:b=8
goto a
u:b=9
goto a
v:b=10
goto a
w:b=11
goto a
x:b=3
goto a
y:b=4
goto a
z:b=12
goto a
A:b=16
goto a
B:if int32(1)<<(uint(d)%32)&268422348==0{goto C
}
if t*s<588251137{goto D
}
u=17
E:b=u
goto a
C:b=21
goto a
D:u=21
goto E
}
func Fn27426(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,A,q int32
var r,s,t,u,v,B,w,x,C,y,z,D,E,F,G,H int32
b=int32(*_u16(a,uint32(l0+l1*12)))
c=int32(*_u16(a,uint32(l0+l1*14)))
d=b-c
e=int32(*_u16(a,uint32(l0+l1<<3)))
f=int32(*_u16(a,uint32(l0+l1*10)))
g=e-f
h=d+g
i=int32(*_u16(a,uint32(l0+l1<<2)))
j=int32(*_u16(a,uint32(l0+l1*6)))
k=i-j
l=int32(*_u16(a,uint32(l0)))
n=int32(*_u16(a,uint32(l0+l1<<1)))
o=l-n
p=k+o
A=h+p
*_u16(a,uint32(l2)+14)=uint16(A)
q=b+c
r=e+f
s=q+r
t=i+j
u=n+l
v=t+u
B=s+v
*_u16(a,uint32(l2))=uint16(B)
w=g-d
x=o-k
C=w+x
*_u16(a,uint32(l2)+8)=uint16(C)
y=r-q
z=u-t
D=y+z
*_u16(a,uint32(l2)+6)=uint16(D)
E=p-h
*_u16(a,uint32(l2)+12)=uint16(E)
F=v-s
*_u16(a,uint32(l2)+4)=uint16(F)
G=x-w
*_u16(a,uint32(l2)+10)=uint16(G)
H=z-y
*_u16(a,uint32(l2)+2)=uint16(H)
return
}
func Fn27427(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var am,f,h,b,i,c,g,k,l,n,j,o,an,ao,d,p int32
var q,r,s,t,u,v,w,x,y,z,A,B,C,ap,D,E int32
var F,G,H,I,aq,J,K,ar,L,N,as,at,au,av,aw,e int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ax,ac int32
var ad,ae,af,ag,ah,ay,ai,aj,az,ak,al,aA,aB,aC,aD,aE int32
am=m.G0
f=am-256
m.G0=f
h=0
b=f+128
for{if h==16{break
}
e=l0+h
O=int32(*_u16(a,uint32(e+l1*12)))
P=int32(*_u16(a,uint32(e+l1*14)))
Q=O-P
R=int32(*_u16(a,uint32(e+l1<<3)))
S=int32(*_u16(a,uint32(e+l1*10)))
T=R-S
U=Q+T
V=int32(*_u16(a,uint32(e+l1<<2)))
W=int32(*_u16(a,uint32(e+l1*6)))
X=V-W
Y=int32(*_u16(a,uint32(e)))
Z=int32(*_u16(a,uint32(e+l1<<1)))
aa=Y-Z
ab=X+aa
ax=U+ab
*_u16(a,uint32(b)+14)=uint16(ax)
ac=O+P
ad=R+S
ae=ac+ad
af=V+W
ag=Z+Y
ah=af+ag
ay=ae+ah
*_u16(a,uint32(b))=uint16(ay)
ai=T-Q
aj=aa-X
az=ai+aj
*_u16(a,uint32(b)+8)=uint16(az)
ak=ad-ac
al=ag-af
aA=ak+al
*_u16(a,uint32(b)+6)=uint16(aA)
aB=ab-U
*_u16(a,uint32(b)+12)=uint16(aB)
aC=ah-ae
*_u16(a,uint32(b)+4)=uint16(aC)
aD=aj-ai
*_u16(a,uint32(b)+10)=uint16(aD)
aE=al-ak
*_u16(a,uint32(b)+2)=uint16(aE)
h=h+2
b=b+16
continue
break
}
i=0
c=f
for{if i==16{break
}
d=f+128+i
p=int32(*_u16(a,uint32(d+96)))
q=int32(*_u16(a,uint32(d+112)))
r=p-q
s=int32(*_u16(a,uint32(d+64)))
t=int32(*_u16(a,uint32(d+80)))
u=s-t
v=r+u
w=int32(*_u16(a,uint32(d+32)))
x=int32(*_u16(a,uint32(d+48)))
y=w-x
z=int32(*_u16(a,uint32(d)))
A=int32(*_u16(a,uint32(d+16)))
B=z-A
C=y+B
ap=v+C
*_u16(a,uint32(c)+14)=uint16(ap)
D=p+q
E=s+t
F=D+E
G=w+x
H=A+z
I=G+H
aq=F+I
*_u16(a,uint32(c))=uint16(aq)
J=u-r
K=B-y
ar=J+K
*_u16(a,uint32(c)+8)=uint16(ar)
L=E-D
N=H-G
as=L+N
*_u16(a,uint32(c)+6)=uint16(as)
at=C-v
*_u16(a,uint32(c)+12)=uint16(at)
au=I-F
*_u16(a,uint32(c)+4)=uint16(au)
av=K-J
*_u16(a,uint32(c)+10)=uint16(av)
aw=N-L
*_u16(a,uint32(c)+2)=uint16(aw)
i=i+2
c=c+16
continue
break
}
g=0
for{if g==128{break
}
ao=int32(*_u16(a,uint32(g+f)))
*_u16(a,uint32(l2+g))=uint16(ao)
g=g+2
continue
break
}
k=f
l=0
n=l2
for{if l==8{break
}
j=0
o=k
for{if j==16{break
}
an=int32(*_u16(a,uint32(o)))
*_u16(a,uint32(n+j))=uint16(an)
j=j+2
o=o+16
continue
break
}
k=k+2
l=l+1
n=n+16
continue
break
}
m.G0=f+256
return
}
func Fn27605(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,I,h,i,J,d,c,K,r,s,t,L,u,N,O,e int32
var P,Q,R,S,j,v,w,T,x,U,k,V,y,z,l,n int32
var f,W,o,A,p,B,q,C,g,D,E,F,G,H,X int32
b=l0+l1*72
I= *_i32(a,uint32(b)+16)
h=I+l2<<1
i=l2<<6
J= *_i32(a,uint32(b)+8)
d=i+J
c=int32(*_u8(a,uint32(l3)+1))
K=int32(*_u8(a,uint32(l3)))
r=3
s=c<<7+25324160+K<<(uint(r)%32)
t= *_i32(a,uint32(l4)+24)
if t==r{goto a
}
L= *_i32(a,uint32(b)+4)
u=L+i
N= *_i32(a,uint32(b)+12)
if 12<uint32(c){goto b
}
if int32(1)<<(uint(c)%32)&6160==0{goto b
}
e=1024
c:P= *_i32(a,uint32(l0)+uint32(_consts[188]))
if P==0{goto e
}
j=e<<2
v=0
w=base.B2i32(j==v)
if w==v{goto f
}
g:if w==0{goto h
}
i:T=0
*_u16(a,uint32(h))=uint16(T)
a:x=0
U= *_i32(a,uint32(l4)+20)
if U==x{goto j
}
H=x
k:X= *_i32(a,uint32(b)+20)
*_u8(a,uint32(X+l2))=uint8(H)
return
b:if!(uint32((c-17)&255)<2){O= *_i32(a,uint32(c<<2)+uint32(_consts[189]))
e=O
goto c
}
e=512
goto c
e:Q= *_i32(a,uint32(l3)+12)
R= *_i32(a,uint32(t<<3+Q<<2)+uint32(_consts[190]))
m.T0[R].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,i+N,e,b,d,u,h,s,l4)
a=m.M
S=m.ExcPending
if S==0{goto a
}
return
f:base.MemoryFill(m,d,int32(0),j)
goto g
h:base.MemoryFill(m,u,int32(0),j)
goto i
j:k=int32(*_u16(a,uint32(h)))
if k!=0{goto l
}
G=0
m:H=G&255
goto k
l:V= *_i32(a,uint32(s))
y=0
if y<k{goto n
}
z=y
o:l=V
n=z
f=0
p:if n==0{q=f
goto d
}
W=int32(*_i16(a,uint32(l)))
o= *_i32(a,uint32(d+W<<2))
if o!=0{goto q
}
B=f
r:l=l+2
n=n-1
f=B
goto p
n:z=k
goto o
s:C=7
if C<=q{goto t
}
g=q
u:D= *_i32(a,uint32(d))
if D!=0{goto v
}
E=g
w:if D<0{goto x
}
F=E
y:G=F
goto m
d:goto s
q:A=o>>31
p=f+(o^A-A)
if 7<p{q=p
goto d
}
B=p
goto r
t:g=C
goto u
v:E=g+16
goto w
x:F=g|8
goto y
}
func Fn28544(m*base.Module,l0 int32)int32{a:=m.M
var g,y,d,b,k,z,A,B,C,l,D,E,c,n,o,h int32
var p,i,q,r,j,s,e,t,u,F,G,v,w,H,f int32
var x int64
_=B
g=0
y=m.G0
d=y-16
m.G0=d
b=Fn26111(m,8,20)
a=m.M
if b==0{goto d
}
*_i32(a,uint32(b)+16)=0
x=0
*_i64(a,uint32(b)+8)=x
*_i64(a,uint32(b))=x
if base.I32_popcnt(l0)==1{goto e
}
f:if b!=0{goto g
}
h: *_i32(a,uint32(d))=l0
A= *(*int32)(unsafe.Add(a,_consts[138]))
B=Fn37939(m,A,9771162,d)
a=m.M
C=m.ExcPending
if C!=0{goto i
}
f=g
a:m.G0=d+16
return f
d:f=g
goto a
j: *_i32(a,uint32(b)+8)=l0
l=k<<2
D= *_i32(a,uint32(l)+uint32(_consts[191]))
*_i32(a,uint32(b)+16)=D
E= *_i32(a,uint32(l)+uint32(_consts[192]))
*_i32(a,uint32(b)+12)=E
c=l0*l0<<3
n=0
o=35
if uint64(2147418112-base.I64_extend_i32_u(o))<uint64(base.I64_extend_i32_u(c)){i=n
goto b
}
h=Fn38022(m,c+o)
a=m.M
if h==0{i=n
goto b
}
p=(h+35)& -32
*_i32(a,uint32(p-4))=h
i=p
b: *_i32(a,uint32(b))=i
q=0
r=35
if uint64(2147418112-base.I64_extend_i32_u(r))<uint64(base.I64_extend_i32_u(c)){e=q
goto c
}
j=Fn38022(m,c+r)
a=m.M
if j==0{e=q
goto c
}
s=(j+35)& -32
*_i32(a,uint32(s-4))=j
e=s
c: *_i32(a,uint32(b)+4)=e
t= *_i32(a,uint32(b))
if e!=0{goto k
}
u=0
l:if u==0{goto m
}
v=0
w=base.B2i32(c==v)
if w==v{goto n
}
o:if w==0{goto p
}
q:f=b
goto a
e:k=base.I32_ctz(l0)-1
if uint32(k)<5{goto j
}
goto f
g:z= *_i32(a,uint32(b-4))
Fn38023(m,z)
a=m.M
goto h
i:return 0
k:u=t
goto l
m:if b!=0{goto r
}
s:f=g
goto a
r:F= *_i32(a,uint32(b))
Fn26114(m,F)
a=m.M
G= *_i32(a,uint32(b)+4)
Fn26114(m,G)
a=m.M
Fn26114(m,b)
a=m.M
goto s
n:base.MemoryFill(m,t,int32(0),c)
goto o
p:H= *_i32(a,uint32(b)+4)
base.MemoryFill(m,H,int32(0),c)
goto q
}
func Fn29322(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,F,u,b,f,c,v,G,H,g,w,x,y,h,z,A int32
var B,I,i,j,d,k,l,n,C,o,p,q,J,D,r,s int32
var E,t int32
e=0
F=m.G0
u=F-32
if l1<=e{t=0
}else{if l1==1{t=l2
}else{b=e
f=l1-1
c=e
for{if f!=0{v=l0+b
G= *_i32(a,uint32(v+4))
H= *_i32(a,uint32(v))
g=G-H
*_i32(a,uint32(b+u))=g
if c<g{w=g
}else{w=c
}
b=b+4
f=f-1
c=w
continue
}
break
break
}
x=1
y=l3^x+c
if 2<=y{h=32-base.I32_clz(y-x)
}else{h=0
}
z=l2-3
if z<h{A=h
}else{A=z
}
B=1
I= *_i32(a,uint32(l0))
j=l2+2
k=A
n=l1-B
o=B<<(uint(l2)%32)-(l3+I)
q=u
i=j
d=k
l=n
C=o
p=q
for{if l==0{t=i
break
}
J= *_i32(a,uint32(p))
D=1
r=C-J
if 2<=r{s=32-base.I32_clz(r-D)
}else{s=0
}
if d<s{E=d
}else{E=s
}
j=i+d
k=E
n=l-D
o=r
q=p+4
i=j
d=k
l=n
C=o
p=q
continue
break
}
}
}
return t
}
func Fn29383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var v,ad,F,G,H,w,ae,I,af,ag,ah,ai,j,k,aj,J int32
var ak,al,l,n int32
var x,y,o,p,q,K,L,b,z,r,N,O,P,d,Q,R float64
var A,S,B,e,T,s,c,C,t,U,V,W,f,X,Y,D float64
var Z,E,g,aa,u float64
var h,ab,i,ac int64
v=0
ad=int32(*_u8(a,uint32(l2)+uint32(_consts[193])))
F=2
G= *_i32(a,uint32(l1)+uint32(_consts[194]))
H=31
w=3
ae=int32(*_u8(a,uint32(l2)+uint32(_consts[195])))
I= *_i32(a,uint32(l1)+uint32(_consts[196]))
af= *_i32(a,uint32(l1)+uint32(_consts[197]))
ag= *_i32(a,uint32(af)+140)
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+uint32(_consts[198]))
j=v
x=float64(2.147483647e+09)
y=float64(0)
i:if j<ad<<(uint(F)%32)-G>>(uint(H)%32)&int32(uint32(v-G)>>(uint(w)%32)){goto j
}
b=base.F64_mul(x,float64(0.0625))
z=float64(0)
h=base.I64_reinterpret_f64(b)
if h<=4601133429810003967{goto k
}
if uint64(h)<=9218868437227405311{goto c
}
s=b
a: *_f64(a,uint32(l3))=s
c=base.F64_mul(y,float64(0.0625))
C=float64(0)
i=base.I64_reinterpret_f64(c)
if i<=4601133429810003967{goto l
}
if uint64(i)<=9218868437227405311{goto d
}
u=c
b: *_f64(a,uint32(l4))=u
return
j:k=0
o=x
p=y
m:if ae<<(uint(F)%32)-I>>(uint(H)%32)&int32(uint32(v-I)>>(uint(w)%32))<=k{goto n
}
aj= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(l1)+40)
ak=Fn29770(m,ai,aj+j*J+k,J,int32(uint32(ag)>>(uint(w)%32))&1)
a=m.M
al=m.ExcPending
if al!=0{goto o
}
q=base.F64_convert_i32_s(ak)
if base.F64_gt(p,q)!=0{goto p
}
K=q
q:if base.F64_lt(o,q)!=0{goto r
}
L=q
s:k=k+4
o=L
p=K
goto m
n:j=j+4
x=o
y=p
goto i
o:return
p:K=p
goto q
r:L=o
goto s
e:s=T
goto a
f:A=base.F64_div(d,base.F64_add(d,float64(2)))
S=base.F64_mul(d,base.F64_mul(d,float64(0.5)))
B=base.F64_mul(A,A)
e=base.F64_mul(B,B)
T=base.F64_add(base.F64_mul(Q,float64(0.6931471803691238)),base.F64_add(d,base.F64_sub(base.F64_add(base.F64_mul(A,base.F64_add(S,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(B,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),R),S)))
goto e
c:r=base.F64_add(b,float64(1))
ab=base.I64_reinterpret_f64(r)
l=base.I32_wrap_i64(int64(uint64(ab)>>32))+614242
if uint32(l)<=1129316351{goto t
}
O=z
u:P=base.F64_convert_i32_s(int32(uint32(l)>>20)-1023)
d=base.F64_add(base.F64_reinterpret_i64(ab&4294967295|base.I64_extend_i32_u(l&1048575+1072079006)<<32),float64(-1))
Q=P
R=base.F64_add(base.F64_mul(P,float64(1.9082149292705877e-10)),O)
goto f
k:if 13830554455654793216<=uint64(h){goto v
}
if uint32(base.I32_wrap_i64(int64(uint64(h)>>31)))<2034237440{goto w
}
if 13822319959671308288<=uint64(h){goto c
}
d=b
Q=z
R=z
goto f
v:if base.F64_eq(b,float64(-1))!=0{T=math.Float64frombits(uint64(0xfff0000000000000))
goto e
}
s=base.F64_div(base.F64_sub(b,b),float64(0))
goto a
w:s=b
goto a
t:if 1074790399<uint32(l){goto x
}
N=base.F64_sub(b,base.F64_add(r,float64(-1)))
y:O=base.F64_div(N,r)
goto u
x:N=base.F64_add(base.F64_sub(b,r),float64(1))
goto y
g:u=aa
goto b
h:D=base.F64_div(f,base.F64_add(f,float64(2)))
Z=base.F64_mul(f,base.F64_mul(f,float64(0.5)))
E=base.F64_mul(D,D)
g=base.F64_mul(E,E)
aa=base.F64_add(base.F64_mul(X,float64(0.6931471803691238)),base.F64_add(f,base.F64_sub(base.F64_add(base.F64_mul(D,base.F64_add(Z,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(E,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,base.F64_add(base.F64_mul(g,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),Y),Z)))
goto g
d:t=base.F64_add(c,float64(1))
ac=base.I64_reinterpret_f64(t)
n=base.I32_wrap_i64(int64(uint64(ac)>>32))+614242
if uint32(n)<=1129316351{goto z
}
V=C
A:W=base.F64_convert_i32_s(int32(uint32(n)>>20)-1023)
f=base.F64_add(base.F64_reinterpret_i64(ac&4294967295|base.I64_extend_i32_u(n&1048575+1072079006)<<32),float64(-1))
X=W
Y=base.F64_add(base.F64_mul(W,float64(1.9082149292705877e-10)),V)
goto h
l:if 13830554455654793216<=uint64(i){goto B
}
if uint32(base.I32_wrap_i64(int64(uint64(i)>>31)))<2034237440{goto C
}
if 13822319959671308288<=uint64(i){goto d
}
f=c
X=C
Y=C
goto h
B:if base.F64_eq(c,float64(-1))!=0{aa=math.Float64frombits(uint64(0xfff0000000000000))
goto g
}
u=base.F64_div(base.F64_sub(c,c),float64(0))
goto b
C:u=c
goto b
z:if 1074790399<uint32(n){goto D
}
U=base.F64_sub(c,base.F64_add(t,float64(-1)))
E:V=base.F64_div(U,t)
goto A
D:U=base.F64_add(base.F64_sub(c,t),float64(1))
goto E
}
func Fn29454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var c,d,b,u,e,j,k,v,f,h,w,x,l,n,g,o int32
var p,q,i,r,s,t int32
c= *_i32(a,uint32(l5))
d=56
b=l3+c*d
u= *_i32(a,uint32(b))
e= *_i32(a,uint32(b)+4)
j=base.B2i32(l0!=u)+base.B2i32(l1!=e)
k= *_i32(a,uint32(l4))
v= *_i32(a,uint32(b)+48)
f=k*d+l3-d
h=k-1
for{if h<=c{break
}
t=56
base.MemoryCopy(m,f+j*d,f,t)
f=f-t
h=h-1
continue
break
}
w= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=w+j
x= *_i32(a,uint32(b))
if x<l0{l=1
*_i32(a,uint32(b)+4)=l0-l
n=c+l
*_i32(a,uint32(l3+n*56))=l0
g=n
}else{g=c
}
o=l3+g*56
*_i32(a,uint32(o)+48)=l2
if e<=l1{r=e
s=g
}else{p=1
q=g+p
i=l3+q*56
*_i32(a,uint32(i)+48)=v
*_i32(a,uint32(i)+4)=e
*_i32(a,uint32(i))=l1+p
r=l1
s=q
}
*_i32(a,uint32(o)+4)=r
*_i32(a,uint32(l5))=s
return
}
func Fn29545(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{a:=m.M
var Q,c,ar,as,d,b,R,S,at,au,T,n,U,V,W,j int32
var X,o,p,q,r,f,s,av,aw,ax,t,Y,Z,aa,u,v int32
var w,x,y,z,g,A,ay,az,aA,B,ab,ac,ad,C,D,E int32
var F,h,G,aB,aC,aD,H,ae,af,ag,I,J,K,L,i,N int32
var aE,aF,aG,aH,ah,ai,aj,aI,e,aJ,aK,aL,ak,al,aM,aN int32
var aO,O,am,k,P,aP,aQ,aR,an,aS,aT int32
var l,aU,ao,aV,aW,ap,aq,aX,aY int64
Q=m.G0
c=(Q-65568)& -32
m.G0=c
ar= *_i32(a,uint32(l0)+uint32(_consts[199]))
as= *_i32(a,uint32(ar))
d=int32(*_u8(a,uint32(l1)+uint32(_consts[200])))
b=int32(*_u8(a,uint32(l1)+uint32(_consts[201])))
R= *_i32(a,uint32(l0)+40)
S= *_i32(a,uint32(l0)+24)
at= *_i32(a,uint32(l0)+uint32(_consts[197]))
au=int32(*_u8(a,uint32(at)+140))
if au&8!=0{T=int32(uint32(l3)>>1)
n=0
if n<d{U=d
}else{U=n
}
V=0
if V<b{W=b
}else{W=V
}
j=1
X=b<<(uint(j)%32)
o=c+32800
p=T<<(uint(j)%32)
q=S<<(uint(j)%32)
r=n
for{if base.B2i32(r==U)==0{f=0
s=W
for{if s!=0{av=int32(*_u16(a,uint32(f+q)))
aw=int32(*_u16(a,uint32(f+p)))
ax=av-aw
*_u16(a,uint32(f+o))=uint16(ax)
f=f+2
s=s-1
continue
}
break
break
}
o=o+X
p=p+X
q=R<<(uint(j)%32)+q
r=r+1
continue
}
break
break
}
t=0
if t<d{Y=d
}else{Y=t
}
Z=0
if Z<b{aa=b
}else{aa=Z
}
u=1
v=b<<(uint(u)%32)
w=c+32
x=int32(uint32(l2)>>1)<<(uint(u)%32)
y=T<<(uint(u)%32)
z=t
for{if base.B2i32(z==Y)==0{g=0
A=aa
for{if A!=0{ay=int32(*_u16(a,uint32(g+y)))
az=int32(*_u16(a,uint32(g+x)))
aA=ay-az
*_u16(a,uint32(g+w))=uint16(aA)
g=g+2
A=A-1
continue
}
break
break
}
w=w+v
x=x+v
y=v+y
z=z+1
continue
}
break
break
}
}else{B=0
if B<d{ab=d
}else{ab=B
}
ac=0
if ac<b{ad=b
}else{ad=ac
}
C=c+32800
D=S
E=l3
F=B
for{if base.B2i32(F==ab)==0{h=0
G=C
for{if base.B2i32(h==ad)==0{aB=int32(*_u8(a,uint32(h+D)))
aC=int32(*_u8(a,uint32(h+E)))
aD=aB-aC
*_u16(a,uint32(G))=uint16(aD)
h=h+1
G=G+2
continue
}
break
break
}
C=C+b<<1
D=D+R
E=E+b
F=F+1
continue
}
break
break
}
H=0
if H<d{ae=d
}else{ae=H
}
af=0
if af<b{ag=b
}else{ag=af
}
I=c+32
J=l3
K=l2
L=H
for{if base.B2i32(L==ae)==0{i=0
N=I
for{if base.B2i32(i==ag)==0{aE=int32(*_u8(a,uint32(i+J)))
aF=int32(*_u8(a,uint32(i+K)))
aG=aE-aF
*_u16(a,uint32(N))=uint16(aG)
i=i+1
N=N+2
continue
}
break
break
}
I=I+b<<1
J=J+b
K=K+b
L=L+1
continue
}
break
break
}
}
aH=255
*_u8(a,uint32(c)+31)=uint8(aH)
ah=0
ai=c+31
aj=16
aI=m.G0
e=aI-aj
m.G0=e
aJ= *_i32(a,uint32(l1<<4)+uint32(_consts[202]))
aK=int32(*_u8(a,uint32(l1)+uint32(_consts[201])))
aL=int32(*_u8(a,uint32(l1)+uint32(_consts[200])))
ak=aK*aL
al=l0+l1<<6+29392
aM= *_i32(a,uint32(l0)+uint32(_consts[197]))
aN=int32(*_u8(a,uint32(aM)+140))
if aN&8!=0{aO= *_i32(a,uint32(l0)+uint32(_consts[203]))
O=aO<<1-16
}else{O=ah
}
am=1
k=0
l=9223372036854775807
for{P=base.I32_extend8_s(k)
if P<base.I32_extend8_s(aJ){aP=Fn26784(m,P,ah,l1)
a=m.M
aU=Fn29798(m,c+32800,c+32,aP,ak)
a=m.M
ao=int64(uint64(aU+base.I64_extend_i32_s(am<<(uint(O)%32)>>(uint(am)%32)))>>(uint(base.I64_extend_i32_u(O))%64))
Fn29556(m,l0,l1,0,ao,ak,e+12,e)
a=m.M
aV= *_i64(a,uint32(e))
aQ= *_i32(a,uint32(e)+12)
aR= *_i32(a,uint32(al+P<<2))
an=aQ+aR
*_i32(a,uint32(e)+12)=an
aW=int64(*_i32(a,uint32(l0)+uint32(_consts[204])))
ap=aV<<7+(aW*base.I64_extend_i32_s(an)+256)>>9
if ap<l{*_u8(a,uint32(ai))=uint8(k)
*_i64(a,uint32(c+aj))=ao
aq=ap
}else{aq=l
}
k=k+1
l=aq
continue
}
break
break
}
aS=int32(*_i8(a,uint32(ai)))
aX=int64(*_i32(a,uint32(al+aS<<2)))
aY=int64(*_i32(a,uint32(l0)+uint32(_consts[204])))
m.G0=e+16
aT=int32(*_u8(a,uint32(c)+31))
*_u8(a,uint32(as)+65)=uint8(aT)
m.G0=Q
return l-(aX*aY+256)>>9
}
func Fn29684(m*base.Module,l0 int32){a:=m.M
var c,j,k,d,f,l,e,n,g,o,p,q,w,x,h,r int32
var s,y,t,u,b,i int32
var v int64
c=0
j= *_i32(a,uint32(l0)+uint32(_consts[205]))
if c<j{goto b
}
k=c
c:d=c
f=c
d:if base.B2i32(d==k)==0{goto e
}
return
b:k=j
goto c
e:l= *_i32(a,uint32(l0)+uint32(_consts[206]))
e= *_i32(a,uint32(l0)+uint32(_consts[207]))
n=e*13568
g=l+n*d
o=g+n
p= *_i32(a,uint32(o-13044))
if p!=0{goto f
}
g:w= *_i32(a,uint32(g)+536)
x= *_i32(a,uint32(g)+524)
h=x
r=w
h:s=r>>1
y=base.I32_div_s(h,int32(3))
if base.B2i32(y<=s)&base.B2i32(s<=h)!=0{goto a
}
t=0
if t<e{goto i
}
u=t
j:b=l+f*e
i=u
k:if i==0{goto a
}
*_i64(a,uint32(b+588))=0
v= *_i64(a,uint32(b)+uint32(_consts[208]))
*_i64(a,uint32(b)+uint32(_consts[209]))=v
*_i64(a,uint32(b)+uint32(_consts[210]))=v
b=b+13568
i=i-1
goto k
f:q= *_i32(a,uint32(o-13032))
if q!=0{h=p
r=q
goto h
}
goto g
a:d=d+1
f=f+13568
goto d
i:u=e
goto j
}
func Fn29720(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var i,j,b,x,k,l,c,n,o,d,p,q,r,y,s,t int32
var e,u,v,w,f,g,h int32
i= *_i32(a,uint32(l0)+uint32(_consts[211]))
if 0<=i{goto c
}
x=int32(*_u8(a,uint32(l2)+uint32(_consts[214])))
k=1
l= *_i32(a,uint32(l0+l1*1336+248))
c=x-(l4<<2+(k<<(uint(l)%32)>>(uint(k)%32)-i)>>(uint(l)%32))
if c<l6{goto d
}
n=l6
e:o=0
if o<=c{goto f
}
d=o
g:p= *_i32(a,uint32(l0)+uint32(_consts[212]))
if 0<=p{f=d
g=l5
goto h
}
q=d
r=p
i:y=int32(*_u8(a,uint32(l2)+uint32(_consts[213])))
s=1
t= *_i32(a,uint32(l0+l1*1336+244))
e=y-(l3<<2+(s<<(uint(t)%32)>>(uint(s)%32)-r)>>(uint(t)%32))
if e<l5{goto j
}
u=l5
k:v=0
if v<=e{goto l
}
w=v
m:f=q
g=w
h:if l7==0{goto a
}
if l8==0{goto a
}
*_i32(a,uint32(l7))=g
*_i32(a,uint32(l8))=f
a:h=base.B2i32(f<l6)|base.B2i32(g<l5)
b:return h
c:j= *_i32(a,uint32(l0)+uint32(_consts[212]))
if j<0{q=l6
r=j
goto i
}
b=0
if l7==b{h=b
goto b
}
if l8==0{h=b
goto b
}
*_i32(a,uint32(l8))=l6
*_i32(a,uint32(l7))=l5
return 0
d:n=c
goto e
f:d=n
goto g
j:u=e
goto k
l:w=u
goto m
}
func Fn29800(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var h,c,d,i,e,j,k,f,q,l,r,n,s,t,o,u int32
var v,w,g,p,x,a int32
h=3
c=2
d=int32(uint32(l1)>>(uint(c)%32))
i=int32(uint32(l2)>>(uint(h)%32))&1|d&c
e=l2&31
j=int32(uint32(e)>>4)
k=int32(uint32(l1)>>(uint(h)%32))
f=j|k&c
switch l3-6{case 0,1,2:g=2
p=1
x=int32(*(*uint8)(unsafe.Add(b,uint32(l0+f<<4+i<<(uint(g)%32)+int32(uint32(l1)>>(uint(p)%32))&g+int32(uint32(l2)>>(uint(g)%32))&p)+41)))
a=x
case 3:w=int32(*(*uint8)(unsafe.Add(b,uint32(l0+f<<2+i)+25)))
a=w
case 4:v=int32(*(*uint8)(unsafe.Add(b,uint32(l0+d&4+int32(uint32(e)>>3))+17)))
a=v
case 5:o=1
u=int32(*(*uint8)(unsafe.Add(b,uint32(l0+j<<(uint(o)%32)+k&o+d&4)+9)))
a=u
case 6:t=int32(*(*uint8)(unsafe.Add(b,uint32(l0+f)+5)))
a=t
case 7:if e!=0{n=4
}else{n=3
}
s=int32(*(*uint8)(unsafe.Add(b,uint32(l0+n))))
a=s
case 8:if l1&31!=0{l=2
}else{l=1
}
r=int32(*(*uint8)(unsafe.Add(b,uint32(l0+l))))
a=r
case 9:q=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
a=q
default:a=0
}
return a
}
func Fn29965(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var o,f,g,p,b,c,q,D,d,E,e,F,r,G,H,I int32
var J,K,L,s,N,O,P,h,i,j,t,u,v,k,l,w int32
var Q,R,S,n,x,y,z,A,B,C int32
if l4<=l3{goto a
}
if l5<=0{goto a
}
o=l5&3
f=l0
g=l2
p=l3
b:if base.B2i32(uint32(l5)<4)==0{goto c
}
u=f
v=g
d:k=u
l=v
w=o
e:Q=int32(*_u8(a,uint32(k)))
R= *_i32(a,uint32(l1+Q<<2))
S=int32(uint32(R)>>8)
*_u8(a,uint32(l))=uint8(S)
n=1
x=l+n
y=k+n
z=w-n
if z!=0{k=y
l=x
w=z
goto e
}
A=y
B=x
f:C=p+1
if C!=l4{f=A
g=B
p=C
goto b
}
a:return
c:b=f
c=g
q=l5&2147483644
g:D=int32(*_u8(a,uint32(b)))
d=2
E= *_i32(a,uint32(l1+D<<(uint(d)%32)))
e=8
F=int32(uint32(E)>>(uint(e)%32))
*_u8(a,uint32(c))=uint8(F)
r=1
G=int32(*_u8(a,uint32(b+r)))
H= *_i32(a,uint32(l1+G<<(uint(d)%32)))
I=int32(uint32(H)>>(uint(e)%32))
*_u8(a,uint32(c+r))=uint8(I)
J=int32(*_u8(a,uint32(b+d)))
K= *_i32(a,uint32(l1+J<<(uint(d)%32)))
L=int32(uint32(K)>>(uint(e)%32))
*_u8(a,uint32(c+d))=uint8(L)
s=3
N=int32(*_u8(a,uint32(b+s)))
O= *_i32(a,uint32(l1+N<<(uint(d)%32)))
P=int32(uint32(O)>>(uint(e)%32))
*_u8(a,uint32(c+s))=uint8(P)
h=4
i=c+h
j=b+h
t=q-h
if t!=0{b=j
c=i
q=t
goto g
}
if o==0{A=j
B=i
goto f
}
u=j
v=i
goto d
}
func Fn29966(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,D,q,r,s,t,d,E,c,f,u,g,F,v,h int32
var G,w,i,x,y,j,k,l,z,H,n,e,o,A,B,C int32
p=0
b= *_i32(a,uint32(l0)+8)
if p<b{D= *_i32(a,uint32(l0)+52)
q=D*b
r= *_i32(a,uint32(l0)+80)
s=2
t=b<<(uint(s)%32)
d= *_i32(a,uint32(l0)+36)
E= *_i32(a,uint32(l0)+44)
c=p
f=r+t
for{u=l1+c
g=int32(*_u8(a,uint32(u)))
if base.B2i32(E<s)==0{F=int32(*_u8(a,uint32(b+u)))
v=F
}else{v=g
}
*_i32(a,uint32(r+c<<2))=d*g
h=b+c
if h<q{G= *_i32(a,uint32(l0)+40)
w=d
i=v
x=g
y=h
j=f
k=h
for{l=w-G
if l<0{z=b+k
H=int32(*_u8(a,uint32(l1+z)))
n=l+d
e=H
o=i
A=z
}else{n=l
e=i
o=x
A=k
}
*_i32(a,uint32(j))=(o-e)*n+e*d
B=b+y
if B<q{w=n
i=e
x=o
y=B
j=j+t
k=A
continue
}
break
break
}
}else{}
C=c+1
if C!=b{c=C
f=f+4
continue
}
break
break
}
}else{}
return
}
func Fn29985(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,e,f,b,i,D,j,g,k,l,n,o,p,q,r,s int32
var t,u,v,w,h,E,x,y,z,A,B,F,c,C int32
if 0<l4{d=l0
e=l1
f=l2
b=l3
i=l4
for{D=int32(*_u8(a,uint32(d)))
j=8
g=int32(uint32(D*19077)>>(uint(j)%32))
k=int32(*_u8(a,uint32(f)))
l=g+int32(uint32(k*26149)>>(uint(j)%32))
n=14234
o=l-n
p=248
if uint32(n)<=uint32(l){q=p
}else{q=0
}
if uint32(o)<16384{r=int32(uint32(o)>>6)&p
}else{r=q
}
s=int32(*_u8(a,uint32(e)))
t=8
u=g-(int32(uint32(s*6419)>>(uint(t)%32))+int32(uint32(k*13320)>>(uint(t)%32)))
v=u+8708
if-8708<=u{w=255
}else{w=0
}
if uint32(v)<16384{h=int32(uint32(v)>>6)
}else{h=w
}
E=r|int32(uint32(h)>>5)
*_u8(a,uint32(b))=uint8(E)
x=int32(uint32(s*33050)>>8)+g
y=17685
z=x-y
if uint32(y)<=uint32(x){A=248
}else{A=0
}
if uint32(z)<16384{B=int32(uint32(z)>>6)
}else{B=A
}
F=h<<3&224|int32(uint32(B)>>3)
*_u8(a,uint32(b+1))=uint8(F)
c=1
C=i-c
if C!=0{d=d+c
e=e+c
f=f+c
b=b+2
i=C
continue
}
break
break
}
}else{}
return
}
func Fn30356(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,e,h,i,c,j,k,l,n,o,p,q,r,s,t,u int32
var v,w,x,y,z,A,b,f,B,C,D,g,E,F int32
var G,H int64
d= *_i32(a,uint32(l1))
if d==0{goto a
}
i= *_i32(a,uint32(l0)+16)
if i!=0{goto b
}
c=d
c:j=int32(*_u8(a,uint32(l2)+16))
*_u8(a,uint32(c)+16)=uint8(j)
G= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(c)+8)=G
H= *_i64(a,uint32(l2))
*_i64(a,uint32(c))=H
k=int32(*_u8(a,uint32(l2)+16))
l=int32(*_u8(a,uint32(l2)+15))
n=int32(*_u8(a,uint32(l2)+14))
o=int32(*_u8(a,uint32(l2)+13))
p=int32(*_u8(a,uint32(l2)+12))
q=int32(*_u8(a,uint32(l2)+11))
r=int32(*_u8(a,uint32(l2)+10))
s=int32(*_u8(a,uint32(l2)+9))
t=int32(*_u8(a,uint32(l2)+8))
u=int32(*_u8(a,uint32(l2)+7))
v=int32(*_u8(a,uint32(l2)+6))
w=int32(*_u8(a,uint32(l2)+5))
x=int32(*_u8(a,uint32(l2)+4))
y=int32(*_u8(a,uint32(l2)+3))
z=int32(*_u8(a,uint32(l2)+1))
A=int32(*_u8(a,uint32(l2)+2))
b=k+(l+(n+(o+(p+(q+(r+(s+(t+(u+(v+(w+(x+(y+(z+A))))))))))))))
if uint32(b-257)<=4294967039{goto d
}
e:if b!=0{goto f
}
g:g=256-b
if g!=0{goto h
}
i:F= *_i32(a,uint32(l1))
*_i32(a,uint32(F)+276)=0
b:return
a:e=Fn30354(m,l0)
a=m.M
h=m.ExcPending
if h==0{*_i32(a,uint32(l1))=e
c=e
goto c
}
j:return
d:f= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+20)=8
B= *_i32(a,uint32(f))
m.T0[B].(func(*base.Module,int32))(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto j
}
goto e
f:D= *_i32(a,uint32(l1))
base.MemoryCopy(m,D+17,l3,b)
goto g
h:E= *_i32(a,uint32(l1))
base.MemoryFill(m,E+b+17,int32(0),g)
goto i
}
func Fn30419(m*base.Module,l0 int32){a:=m.M
var b,k,l,n,o,p,q,r,s,t,u,v,w,x,y,h int32
var z,A,B,C,c,d,e,f,g,i,j int32
b= *_i32(a,uint32(l0)+456)
k= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(k))
n=m.T0[l].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(b)+20)=n
p= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(p))
r=m.T0[q].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+24)=r
t= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(t))
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+28)=v
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(x))
h=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1024)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+32)=h
A= *_i32(a,uint32(b)+28)
B= *_i32(a,uint32(b)+24)
C= *_i32(a,uint32(b)+20)
c=0
d= -11728000
e= -14831872
f=5990656
g=2919680
b:i=16
*_i32(a,uint32(c+C))=d>>(uint(i)%32)
*_i32(a,uint32(c+A))=f
*_i32(a,uint32(c+B))=e>>(uint(i)%32)
*_i32(a,uint32(c+h))=g
j=c+4
if j!=1024{c=j
d=d+91881
e=e+116130
f=f-46802
g=g-22554
goto b
}
return
a:return
}
func Fn30706(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,h,i,j,k,l,f,g,C,D,n,o,p,q,r,s int32
var t,c,u,d,v,e,E,F,w,G,H,x,I,J,y,K int32
var L,z,A,B int32
if l4<=0{}else{b=l5<<1
h=2
i=l0+l1<<(uint(h)%32)
j=l2+l3<<(uint(h)%32)
k=l4&3
if k==0{r=l4
s=j
t=i
}else{l=k
f=j
g=i
for{if b!=0{C= *_i32(a,uint32(f))
D= *_i32(a,uint32(g))
base.MemoryCopy(m,C,D,b)
}else{}
n=4
o=f+n
p=g+n
q=l-1
if q!=0{l=q
f=o
g=p
continue
}
break
break
}
r=l4& -4
s=o
t=p
}
if uint32(l4)<4{}else{c=s
u=r+4
d=t
for{v=0
e=base.B2i32(b==v)
if e==v{E= *_i32(a,uint32(c))
F= *_i32(a,uint32(d))
base.MemoryCopy(m,E,F,b)
}else{}
if e==0{w=4
G= *_i32(a,uint32(c+w))
H= *_i32(a,uint32(d+w))
base.MemoryCopy(m,G,H,b)
}else{}
if e==0{x=8
I= *_i32(a,uint32(c+x))
J= *_i32(a,uint32(d+x))
base.MemoryCopy(m,I,J,b)
}else{}
if e==0{y=12
K= *_i32(a,uint32(c+y))
L= *_i32(a,uint32(d+y))
base.MemoryCopy(m,K,L,b)
}else{}
z=16
A=4
B=u-A
if A<B{c=c+z
u=B
d=d+z
continue
}
break
break
}
}
}
return
}
func Fn30732(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var p,q,r,h,s,t,u,v,i,w,j,x,f,y,k,l int32
var b,d,g,n,c,o,e,z int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
if l1|l2|l3<0{goto f
}
if l3!=0{goto g
}
h=0
h:if h==0{goto i
}
u=base.I32_div_u_s(int32(2147483647),l1)
if u<l3{goto j
}
if l2==0{goto k
}
x= *_i32(a,uint32(l0)+12)
f=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1*l2,l1*l3,l4)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if f!=0{goto l
}
k=64
m:if f!=0{goto n
}
l=l4
o:b=k
d=l
p:if l3<=l2{c=b
goto a
}
if b!=0{c=b
goto a
}
if d==0{c=b
goto a
}
g=0
n=(l3-l2)*l1
if n==g{c=g
goto a
}
base.MemoryFill(m,d+l1*l2,int32(0),n)
c=g
a: *_i32(a,uint32(l5))=c
e=d
b:z=m.G0
m.G0=z+32
return e
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l5))=6
e=l4
goto b
d:o=0
*_i32(a,uint32(l5))=o
e=o
goto b
g:h=l1
goto h
i:if l4==0{goto d
}
s= *_i32(a,uint32(l0)+8)
m.T0[s].(func(*base.Module,int32,int32))(m,l0,l4)
a=m.M
t=m.ExcPending
if t==0{goto d
}
c:return 0
j: *_i32(a,uint32(l5))=10
e=l4
goto b
k:v= *_i32(a,uint32(l0)+4)
i=m.T0[v].(func(*base.Module,int32,int32)int32)(m,l0,l1*l3)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
if i!=0{goto q
}
j=64
r:b=j
d=i
goto p
q:j=0
goto r
l:k=0
goto m
n:l=f
goto o
}
func Fn30755(m*base.Module,l0 int32)int32{a:=m.M
var l,r,s,t,u,f,n,o,p,v,w,c,g,q,x,i int32
var y,b,z,j,k,d,e,h,A int32
l=0
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
m.G0=t-32
u= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(u)+100)
n= *_i32(a,uint32(l0)+156)
o= *_i32(a,uint32(n)+4)
if o&1!=0{goto d
}
*_i32(a,uint32(n)+4)=o|1
e:c= *_i32(a,uint32(l0)+76)
g= *_i32(a,uint32(l0)+84)
if c|g<0{goto f
}
if g==0{goto g
}
if c==0{d=l
e=l
goto a
}
x=base.I32_div_u_s(int32(2147483647),g)
if x<c{goto h
}
i=c*g
y= *_i32(a,uint32(f)+4)
b=m.T0[y].(func(*base.Module,int32,int32)int32)(m,f,i)
a=m.M
z=m.ExcPending
if z!=0{goto i
}
if b!=0{goto j
}
j=64
k:if c<=0{d=b
e=j
goto a
}
if b==0{d=b
e=j
goto a
}
k=0
if i==k{d=b
e=k
goto a
}
base.MemoryFill(m,b,int32(0),i)
d=b
e=k
a: *_i32(a,uint32(l0)+88)=d
h=e
b:A=m.G0
m.G0=A+32
return h
c:base.Wasm_trap_unreachable()
for{}
d:p= *_i32(a,uint32(l0)+88)
if p!=0{goto l
}
m: *_i32(a,uint32(l0)+88)=0
goto e
l:v= *_i32(a,uint32(f)+8)
m.T0[v].(func(*base.Module,int32,int32))(m,f,p)
a=m.M
w=m.ExcPending
if w==0{goto m
}
i:return 0
f: *_i32(a,uint32(l0)+88)=0
h=6
goto b
g:q=0
*_i32(a,uint32(l0)+88)=q
h=q
goto b
h: *_i32(a,uint32(l0)+88)=0
h=10
goto b
j:j=0
goto k
}
func Fn30836(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,b,c,d,h,i,j,k,l,n,o,p,q,r int64
var s,t,u int64
if l0==0{}else{if l1==0{}else{e=int64(*_i32(a,uint32(l0)+12))
f=int64(*_i32(a,uint32(l1)+12))
g=e*f
b=63
c=32768
d=16
h=int64(*_i32(a,uint32(l0)+8))
i=int64(*_i32(a,uint32(l1)+4))
j=h*i
*_i32(a,uint32(l1)+12)=base.I32_wrap_i64(int64(uint64(g+g>>(uint(b)%64)+c)>>(uint(d)%64)))+base.I32_wrap_i64(int64(uint64(j+j>>(uint(b)%64)+c)>>(uint(d)%64)))
k=int64(*_i32(a,uint32(l1)+8))
l=e*k
n=int64(*_i32(a,uint32(l1)))
o=h*n
*_i32(a,uint32(l1)+8)=base.I32_wrap_i64(int64(uint64(l+l>>(uint(b)%64)+c)>>(uint(d)%64)))+base.I32_wrap_i64(int64(uint64(o+o>>(uint(b)%64)+c)>>(uint(d)%64)))
p=int64(*_i32(a,uint32(l0)+4))
q=f*p
r=int64(*_i32(a,uint32(l0)))
s=i*r
*_i32(a,uint32(l1)+4)=base.I32_wrap_i64(int64(uint64(q+q>>(uint(b)%64)+c)>>(uint(d)%64)))+base.I32_wrap_i64(int64(uint64(s+s>>(uint(b)%64)+c)>>(uint(d)%64)))
t=p*k
u=n*r
*_i32(a,uint32(l1))=base.I32_wrap_i64(int64(uint64(t+t>>(uint(b)%64)+c)>>(uint(d)%64)))+base.I32_wrap_i64(int64(uint64(u+u>>(uint(b)%64)+c)>>(uint(d)%64)))
}
}
return
}
func Fn30921(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,t,c,i,j,u,v,w,k,x,y,f,l,z,n int32
var A,g,B,o,d,p,q,C,D,h,r,E,s,F,G,H int32
var I,J int32
b= *_i32(a,uint32(l0)+100)
e= *_i32(a,uint32(l1)+4)
if e!=0{goto b
}
c:g= *_i32(a,uint32(l1)+16)
if g!=0{goto d
}
e:G= *_i32(a,uint32(l1)+20)
Fn30730(m,b,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+20)=0
I= *_i32(a,uint32(l1)+24)
Fn30730(m,b,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+24)=0
return
b:t= *_i32(a,uint32(l1))
if t!=0{goto f
}
n=e
g:Fn30730(m,b,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l1)+4)=0
goto c
f:c=12
i=e
j=0
h:u= *_i32(a,uint32(c+i-4))
Fn30730(m,b,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l1)+4)
k=w+c
*_i32(a,uint32(k-4))=0
x= *_i32(a,uint32(k))
Fn30730(m,b,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(f+c))=0
l=j+1
z= *_i32(a,uint32(l1))
if uint32(l)<uint32(z){c=c+20
i=f
j=l
goto h
}
n=f
goto g
a:return
d:B= *_i32(a,uint32(l1)+12)
if B!=0{goto i
}
s=g
j:Fn30730(m,b,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
goto e
i:o=0
d=o
p=g
q=o
k:C= *_i32(a,uint32(d+p))
Fn30730(m,b,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(h+d))=0
r=q+1
E= *_i32(a,uint32(l1)+12)
if uint32(r)<uint32(E){d=d+4
p=h
q=r
goto k
}
s=h
goto j
}
func Fn31072(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,x,y,z,l,b,A,f,n,o,g,p,B,C,D,q int32
var e,r,E,s,F,G,t,H,I,h,i,J,j,u,K,L int32
var N,O,P,Q,k,R,v,S,c,w,T int32
d=0
x=m.G0
y=m.G4
if x-y<65536{goto e
}
z=m.G0
m.G0=z-32
l= *_i32(a,uint32(l0)+96)
b= *_i32(a,uint32(l0)+760)
A=int32(*_u8(a,uint32(b)+24))
if A==2{goto f
}
t=Fn30793(m,l,8559681,1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if t==0{c=d
goto a
}
I= *_i32(a,uint32(b)+20)
if I==0{c=d
goto a
}
h=0
i=d
g:J= *_i32(a,uint32(b)+1188)
j=int32(*_u16(a,uint32(J+h)))
if 391<=uint32(j){goto h
}
O= *_i32(a,uint32(t)+20)
P=m.T0[O].(func(*base.Module,int32)int32)(m,j)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
k=P
i:if k==0{goto d
}
R=Fn37990(m,l1,k)
a=m.M
if R==0{c=i
goto a
}
d:v=i+1
S= *_i32(a,uint32(b)+20)
if uint32(v)<uint32(S){h=h+2
i=v
goto g
}
c=0
a:w=c
j:T=m.G0
m.G0=T+32
return w
e:base.Wasm_trap_unreachable()
for{}
f:f= *_i32(a,uint32(l)+4)
if f==0{goto k
}
n= *_i32(a,uint32(f)+16)
if n==0{goto l
}
o=f+20
g=o
m:p= *_i32(a,uint32(g))
B= *_i32(a,uint32(p))
C= *_i32(a,uint32(B)+8)
D=Fn37990(m,C,8482298)
a=m.M
if D==0{goto n
}
q=g+4
if uint32(q)<uint32(o+n<<2){g=q
goto m
}
e=0
c:r=Fn30793(m,e,8518190,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if r==0{c=d
goto a
}
s= *_i32(a,uint32(r)+4)
if s==0{c=d
goto a
}
F=m.T0[s].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
w=F
goto j
k:e=0
goto c
l:e=0
goto c
n:e=p
goto c
b:return 0
h:u=j-391
K= *_i32(a,uint32(b)+1356)
if uint32(K)<=uint32(u){goto d
}
L= *_i32(a,uint32(b)+1360)
N= *_i32(a,uint32(L+u<<2))
k=N
goto i
}
func Fn31393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,k,F,l,n,c,u,o,d,b,v,f,g,w,x,y int32
var p,q,r,G,s,z,h,e,t,A int32
var B,i,C,D,H,E int64
_=F
if uint32(l1)<uint32(l0){}else{j= *_i32(a,uint32(l2)+28)
k= *_i32(a,uint32(l3)+28)
F=base.B2i32(k<j)
if k<j{l=l2
}else{l=l3
}
n= *_i32(a,uint32(l)+24)
c= *_i32(a,uint32(l)+28)
u=n-c
if k<j{o=l3
}else{o=l2
}
d= *_i32(a,uint32(o)+24)
b= *_i32(a,uint32(o)+28)
v=d-b
if base.B2i32(d!=n)&base.B2i32(b!=c)==0{f=l0
for{g= *_i32(a,uint32(f+28))
if g<c{w=d
}else{w=g+u
}
if b<g{x=w
}else{x=g+v
}
*_i32(a,uint32(f+24))=x
y=f+40
if uint32(y)<=uint32(l1){f=y
continue
}
break
break
}
}else{p=n-d
q=c-b
r=0
B=base.I64_extend_i32_s(q)
G=base.B2i32(q<r)
if q<r{i=0-B
}else{i=B
}
if i==0{s=2147483647
}else{C=base.I64_extend_i32_s(p)
if p<0{D=0-C
}else{D=C
}
H=base.I64_div_u_s(D<<16+int64(uint64(i)>>1),i)
s=base.I32_wrap_i64(H)
}
if base.B2i32(p<0)^G!=0{z=r-s
}else{z=s
}
h=l0
for{e= *_i32(a,uint32(h+28))
if e<=b{t=e+v
}else{if c<=e{t=e+u
}else{E=base.I64_extend_i32_s(e-b)*base.I64_extend_i32_s(z)
t=d+base.I32_wrap_i64(int64(uint64(E+E>>63+32768)>>16))
}
}
*_i32(a,uint32(h+24))=t
A=h+40
if uint32(A)<=uint32(l1){h=A
continue
}
break
break
}
}
}
return
}
func Fn31462(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,j,k,b,l,n,d,o,p,q,r,s,t,u,v,w int32
var x,y,e,z,A,B,f,g,C,D,E,F,h,G,c int32
_=w
i=m.G0
j=m.G4
if i-j<65536{goto c
}
k=m.G0
b=k-16
m.G0=b
if l2!=0{goto d
}
l=int32(*_u8(a,uint32(l0)+65))
if l==0{goto e
}
n= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(n))
o= *_i32(a,uint32(l0)+76)
p=int32(*_u8(a,uint32(l0)+64))
if p==0{goto f
}
g:v= *_i32(a,uint32(l0)+80)
w=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,l1,1,l0+84)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h:y= *_i32(a,uint32(l1)+84)
e=0
z= *_i32(a,uint32(l1)+76)
A=Fn30732(m,d,y,e,z,e,b+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+88)=A
f= *_i32(a,uint32(b)+12)
if f!=0{c=f
goto b
}
g=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l1,l0+84)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+12)=g
if g!=0{goto i
}
h= *_i32(a,uint32(l1)+156)
G= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=G|1
c=0
b:m.G0=b+16
return c
c:base.Wasm_trap_unreachable()
for{}
d:c=132
goto b
e:c=158
goto b
f:q= *_i32(a,uint32(l0)+68)
r=m.T0[q].(func(*base.Module,int32)int32)(m,l0+84)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t=1
*_u8(a,uint32(l0)+64)=uint8(t)
*_i32(a,uint32(b)+12)=r
u=int32(*_u8(a,uint32(l0)+65))
if u==0{goto h
}
goto g
a:return 0
i:D= *_i32(a,uint32(l1)+88)
Fn30730(m,d,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l1)+88)=0
F= *_i32(a,uint32(b)+12)
c=F
goto b
}
func Fn31583(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,d,p,q,c,h,r,s,t,i,u,j,v,w,k int32
var e,x,f,y,l,n,g,z int32
o=m.G0
b=o-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l0)+12)
if d!=p{goto e
}
*_i32(a,uint32(b)+12)=0
c=d<<1+16
h= *_i32(a,uint32(l0)+8)
r=base.I32_div_u_s(int32(2147483647),h)
if uint32(r)<uint32(c){goto b
}
s= *_i32(a,uint32(l0))
t= *_i32(a,uint32(l0)+20)
i=h*c
u= *_i32(a,uint32(l0)+24)
j=Fn30786(m,s,1,t,i,u,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto f
}
*_i32(a,uint32(l0)+24)=j
w= *_i32(a,uint32(b)+12)
if w!=0{goto b
}
*_i32(a,uint32(l0)+20)=i
*_i32(a,uint32(l0)+12)=c
k= *_i32(a,uint32(l0)+16)
if uint32(k)<=uint32(c){l=k
n=j
goto c
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto d
}
x= *_i32(a,uint32(e))
if x!=0{goto d
}
*_i32(a,uint32(e))=130
d: *_i32(a,uint32(l0)+16)=c
a:m.G0=b+16
return
c:g= *_i32(a,uint32(l0)+8)
if g!=0{goto g
}
h:z= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=z+1
goto a
e:q= *_i32(a,uint32(l0)+24)
l=d
n=q
goto c
b:f= *_i32(a,uint32(l0)+4)
if f==0{goto a
}
y= *_i32(a,uint32(f))
if y!=0{goto a
}
*_i32(a,uint32(f))=64
goto a
f:return
g:base.MemoryCopy(m,n+l*g,l1,g)
goto h
}
func Fn31619(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,y,f,z,l,A,n,B,o,C,b,D,p,q,r,s int32
var c,t,u,g,v,h,d,E,i,j,F,w,x,e int32
if l1<0{goto f
}
if l0!=l2{goto g
}
h:f=base.I32_div_u_s(l1,int32(28))
z= *_i32(a,uint32(l2))
l=f+z
A= *_i32(a,uint32(l2)+4)
if A<=l{goto i
}
j:if 28<=uint32(l1){goto k
}
l:b=l1-f*28
if b==0{goto a
}
D= *_i32(a,uint32(l2))
if D<=0{goto a
}
p= -1
q=0
r= *_i32(a,uint32(l2)+12)
s=q
c=r
t=q
m:u= *_i32(a,uint32(c))
*_i32(a,uint32(c))=int32(int64(u<<(uint(b)%32))|int64(s))&268435455
g=int32(uint32(u)>>(uint(28-b)%32))&int32(int64(p<<(uint(b)%32))^int64(p))
v=t+1
h= *_i32(a,uint32(l2))
if v<h{s=g
c=c+4
t=v
goto m
}
if g==0{goto a
}
*_i32(a,uint32(l2))=h+1
*_i32(a,uint32(r+h<<2))=g
a:d= *_i32(a,uint32(l2))
if 0<d{goto n
}
if d!=0{goto d
}
e: *_i32(a,uint32(l2)+8)=0
d:e=0
b:return e
f:return-3
g:k=Fn31601(m,l0,l2)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
if k!=0{e=k
goto b
}
goto h
c:return 0
i:n=Fn31607(m,l2,l+1)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if n!=0{e=n
goto b
}
goto j
k:o=Fn31614(m,l2,f)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
if o!=0{e=o
goto b
}
goto l
n:E= *_i32(a,uint32(l2)+12)
i=E+d<<2-4
j=d+1
o:F= *_i32(a,uint32(i))
if F!=0{goto d
}
*_i32(a,uint32(l2))=j-2
w=1
x=j-w
if w<x{i=i-4
j=x
goto o
}
goto e
goto e
}
func Fn31620(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,C,j,D,E,k,F,l,G,H,n,d,e,o,p,f int32
var I,q,g,r,s,t,u,b,J,h,i,K,v,w,x,y int32
var z,L,A,B int64
c= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l2)+4)
if C<=c{goto d
}
k=c
e:F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l2)+8)=F
l= *_i32(a,uint32(l2)+12)
G= *_i32(a,uint32(l2))
if k<=0{goto f
}
H= *_i32(a,uint32(l0)+12)
n=0
d=H
e=l
z=0
g:L=int64(*_u32(a,uint32(d)))
A=L*base.I64_extend_i32_u(l1)+z&4294967295
*_i32(a,uint32(e))=base.I32_wrap_i64(A)&268435455
B=int64(uint64(A)>>28)
o=4
p=e+o
f=n+1
I= *_i32(a,uint32(l0))
if f<I{n=f
d=d+o
e=p
z=B
goto g
}
q=base.I32_wrap_i64(B)
g=p
r=f^ -1
h: *_i32(a,uint32(g))=q
s=r+G
if s<=0{goto a
}
t=s<<2
if t==0{goto a
}
base.MemoryFill(m,g+4,int32(0),t)
a:u= *_i32(a,uint32(l0))
b=u+1
*_i32(a,uint32(l2))=b
if 0<b{goto i
}
if b!=0{goto b
}
c: *_i32(a,uint32(l2)+8)=0
b:x=0
j:return x
d:j=Fn31607(m,l2,c+1)
a=m.M
D=m.ExcPending
if D!=0{goto k
}
if j!=0{x=j
goto j
}
E= *_i32(a,uint32(l0))
k=E
goto e
k:return 0
f:q=0
g=l
r= -1
goto h
i:y=2
J= *_i32(a,uint32(l2)+12)
h=J+b<<(uint(y)%32)-4
i=u+y
l:K= *_i32(a,uint32(h))
if K!=0{goto b
}
*_i32(a,uint32(l2))=i-2
v=1
w=i-v
if v<w{h=h-4
i=w
goto l
}
goto c
goto c
}
func Fn31692(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,c,e,u,f,v,w,x,g,y,h,i,j,k int32
var z,l,A,B,C,n,D,E,F,o,G,d,H,I,p,J int32
var q,K,b int32
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
c=t-16
m.G0=c
e=0
u= *_i32(a,uint32(l1))
if e<u{b=e
goto a
}
f=int32(*_u8(a,uint32(l0)+140))
if f&1==0{goto d
}
l=f
e:if l&2==0{goto f
}
g:d= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(c)+12)=d
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(H)+136)
p=m.T0[I].(func(*base.Module,int32)int32)(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
q=d+p
*_i32(a,uint32(c+12))=q
if base.B2i32(p<0)^base.B2i32(q<d)!=0{goto h
}
K= *_i32(a,uint32(c)+12)
b=K
a:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v)+124)
m.T0[w].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
g=0
y= *_i32(a,uint32(l1))
if g<y{b=g
goto a
}
h=int32(*_u8(a,uint32(l0)+140))
if h&20==4{goto i
}
i= -12
j:j=i&h|1
*_u8(a,uint32(l0)+140)=uint8(j)
k=0
z= *_i32(a,uint32(l1))
if k<z{b=k
goto a
}
l=j
goto e
b:return 0
i:i= -10
goto j
f:A= *_i32(a,uint32(l0))
B= *_i32(a,uint32(A)+128)
m.T0[B].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
n=0
D= *_i32(a,uint32(l1))
if n<D{b=n
goto a
}
E=int32(*_u8(a,uint32(l0)+140))
F=E|6
*_u8(a,uint32(l0)+140)=uint8(F)
o=0
G= *_i32(a,uint32(l1))
if o<G{b=o
goto a
}
goto g
h: *_i32(a,uint32(l1))=1
b=0
goto a
}
func Fn31751(m*base.Module,l0 float64,l1 int32,l2 int32){a:=m.M
var B,C,D,E,v,b,Q,p,q,R,S,T,U,g,V,r float64
var s,W,X,Y,Z,h,F,G,H,j,aa,ab,ac,ad,t,e float64
var f,c,w,d,I,J,ae,af,K,L,x,u,N float64
var ag,k,y,ah,ai,l,z,aj,ak,n,A,al,i,o,O int32
var P int64
B=base.F64_mul(base.F64_add(l0,float64(-2.4478915e+06)),float64(0.017202791632524146))
C=float64(6.283185307179586)
D=float64(-6.283185307179586)
E=base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(B,C)),D),B),float64(4.87650757829735)),float64(-4.935239984568769))
v=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(E,C)),D),E)
*_f64(a,uint32(l2))=v
b=v
g:ag=m.G0
k=ag-16
m.G0=k
y=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(y)<=1072243195{goto h
}
if 2146435072<=uint32(y){g=base.F64_sub(b,b)
goto a
}
ah=Fn37864(m,b,k)
a=m.M
p= *_f64(a,uint32(k)+8)
q= *_f64(a,uint32(k))
switch ah&3-1{case 0:goto i
case 1:goto j
case 2:goto k
default:}
R=Fn37863(m,q,p)
a=m.M
g=R
a:m.G0=k+16
ai=m.G0
l=ai-16
m.G0=l
z=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32))&2147483647
if uint32(z)<=1072243195{goto l
}
if 2146435072<=uint32(z){goto m
}
aj=Fn37864(m,b,l)
a=m.M
r= *_f64(a,uint32(l)+8)
s= *_f64(a,uint32(l))
switch aj&3-1{case 0:goto n
case 1:goto o
case 2:goto p
default:}
W=Fn37865(m,s,r,1)
a=m.M
h=W
b:m.G0=l+16
F=float64(-0.016713)
G=base.F64_sub(base.F64_add(base.F64_mul(h,F),b),v)
H=base.F64_sub(b,base.F64_div(G,base.F64_add(base.F64_mul(g,F),float64(1))))
if base.F64_gt(base.F64_abs(G),float64(1e-05))!=0{b=H
goto g
}
j=base.F64_mul(H,float64(0.5))
ak=m.G0
n=ak-16
m.G0=n
A=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32))&2147483647
if uint32(A)<=1072243195{goto q
}
if 2146435072<=uint32(A){goto r
}
al=Fn37864(m,j,n)
a=m.M
ab= *_f64(a,uint32(n))
ac= *_f64(a,uint32(n)+8)
ad=Fn37894(m,ab,ac,al&1)
a=m.M
t=ad
d:m.G0=n+16
e=base.F64_mul(t,float64(1.016855026112798))
P=base.I64_reinterpret_f64(e)
i=base.I32_wrap_i64(int64(uint64(P)>>32))&2147483647
if 1141899264<=uint32(i){goto s
}
if uint32(i)<=1071382527{goto t
}
f=base.F64_abs(e)
if uint32(i)<=1072889855{goto u
}
if uint32(i)<=1073971199{goto v
}
c=base.F64_div(float64(-1),f)
o=3
c:w=base.F64_mul(c,c)
d=base.F64_mul(w,w)
I=base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(-0.036531572744216916)),float64(-0.058335701337905735))),float64(-0.0769187620504483))),float64(-0.11111110405462356))),float64(-0.19999999999876483)))
J=base.F64_mul(w,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,base.F64_add(base.F64_mul(d,float64(0.016285820115365782)),float64(0.049768779946159324))),float64(0.06661073137387531))),float64(0.09090887133436507))),float64(0.14285714272503466))),float64(0.3333333333333293)))
if uint32(i)<=1071382527{goto w
}
O=o<<3
ae= *_f64(a,uint32(O)+uint32(_consts[215]))
af= *_f64(a,uint32(O)+uint32(_consts[216]))
K=base.F64_sub(ae,base.F64_sub(base.F64_sub(base.F64_mul(c,base.F64_add(I,J)),af),c))
if P<0{goto x
}
L=K
y:x=L
e:u=x
f:N=base.F64_add(base.F64_add(u,u),float64(4.935239984568769))
*_f64(a,uint32(l1))=base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(N,float64(6.283185307179586))),float64(-6.283185307179586)),N)
return
h:if uint32(y)<1044816030{g=float64(1)
goto a
}
Q=Fn37863(m,b,float64(0))
a=m.M
g=Q
goto a
k:U=Fn37865(m,q,p,1)
a=m.M
g=U
goto a
j:T=Fn37863(m,q,p)
a=m.M
g=base.F64_neg(T)
goto a
i:S=Fn37865(m,q,p,1)
a=m.M
g=base.F64_neg(S)
goto a
l:if uint32(z)<1045430272{h=b
goto b
}
V=Fn37865(m,b,float64(0),0)
a=m.M
h=V
goto b
m:h=base.F64_sub(b,b)
goto b
p:Z=Fn37863(m,s,r)
a=m.M
h=base.F64_neg(Z)
goto b
o:Y=Fn37865(m,s,r,1)
a=m.M
h=base.F64_neg(Y)
goto b
n:X=Fn37863(m,s,r)
a=m.M
h=X
goto b
q:if uint32(A)<1044381696{t=j
goto d
}
aa=Fn37894(m,j,float64(0),0)
a=m.M
t=aa
goto d
r:t=base.F64_sub(j,j)
goto d
s:if base.F64_ne(e,e)!=0{x=e
goto e
}
u=base.F64_copysign(float64(1.5707963267948966),e)
goto f
t:if 1044381696<=uint32(i){c=e
o= -1
goto c
}
x=e
goto e
u:if!(uint32(i)<=1072037887){c=base.F64_div(base.F64_add(f,float64(-1)),base.F64_add(f,float64(1)))
o=1
goto c
}
c=base.F64_div(base.F64_add(base.F64_add(f,f),float64(-1)),base.F64_add(f,float64(2)))
o=0
goto c
v:c=base.F64_div(base.F64_add(f,float64(-1.5)),base.F64_add(base.F64_mul(f,float64(1.5)),float64(1)))
o=2
goto c
w:u=base.F64_sub(c,base.F64_mul(c,base.F64_add(I,J)))
goto f
x:L=base.F64_neg(K)
goto y
}
func Fn31936(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,q,r,s,t,i,c,j,h,u,k,v,w,x,y int32
var z,l,A,B,C,d,e,n,f,D,o,E,F,G,H,I int32
var g int64
_,_,_,_=t,v,F,H
p=m.G0
b=p-384
m.G0=b
q= *_i32(a,uint32(l4))
if 0<q{goto c
}
r= *_i32(a,uint32(l0)+112)
if r==0{goto d
}
*_i32(a,uint32(b))=25842336
t=Fn32068(m,b+4)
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
u=17
*_u8(a,uint32(h)+10)=uint8(u)
k=0
*_u16(a,uint32(h)+8)=uint16(k)
*_i32(a,uint32(h)+4)=k
*_i32(a,uint32(h))=25849780
*_i32(a,uint32(b)+364)=9844351
v=Fn32396(m,c,l1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
x= *_i32(a,uint32(l0)+112)
Fn32450(m,x+752,b,l4)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *_i32(a,uint32(l4))
if 0<z{goto a
}
l=int32(*_i16(a,uint32(l2)+4))
A= *_i32(a,uint32(l2)+8)
*_i64(a,uint32(l3)+8)=0
B=Fn32094(m,b,l3,l4)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l<0{goto e
}
d=l>>5
f:if d==0{goto a
}
if B==0{goto a
}
e=b+368
n=0
*_u16(a,uint32(e)+12)=uint16(n)
*_i32(a,uint32(e)+8)=l3
*_i32(a,uint32(e))=25842484
*_i32(a,uint32(e)+4)=n
if d==0{goto a
}
f= *_i32(a,uint32(e)+8)
D= *_i32(a,uint32(f)+4)
if D== -1{goto a
}
o= *_i32(a,uint32(f)+8)
if o== -1{goto a
}
*_i32(a,uint32(f)+8)=d+o
E= *_i32(a,uint32(f)+12)
*_i32(a,uint32(f)+12)=E+d
a: *_i32(a,uint32(b)+372)=l2
*_i32(a,uint32(b)+368)=26254056
F=Fn32091(m,b,b+368,l4)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H=Fn32623(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
c:m.G0=b+384
return l2
d: *_i32(a,uint32(l4))=7
Fn35503(m,l2)
a=m.M
s=m.ExcPending
if s==0{goto c
}
b:return 0
e:d=A
goto f
}
func Fn32074(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,j,d,k,f,h,s,i,t,g,e,b,l,u int32
var n,o,c int32
p= *_i32(a,uint32(l0)+124)
q= *_i32(a,uint32(l0)+4)
r=int32(*_u8(a,uint32(l0)))
if r!=0{goto c
}
j=l0+4
d:d=p<<1+j
k=1
f=l1-k
h=int32(*_u16(a,uint32(d+f<<(uint(k)%32))))
if l1<2{g=h
e=f
goto b
}
if h&64512!=56320{g=h
e=f
goto b
}
s=int32(*_u16(a,uint32(d+l1<<1-4)))
if s&64512==55296{goto e
}
i=f
f:t=int32(*_u16(a,uint32(d+i<<1)))
g=t
e=i
b:b=g&65535
if g&63488!=55296{c=b
goto a
}
if b&1024==0{goto g
}
if e<=0{c=b
goto a
}
o=int32(*_u16(a,uint32(d+e<<1-2)))
if o&64512!=55296{c=b
goto a
}
c=b+o<<10-56613888
a:return c
c:j=q
goto d
e:i=l1-2
goto f
g:l=e+1
u= *_i32(a,uint32(l0)+128)
if l==u{c=b
goto a
}
n=int32(*_u16(a,uint32(d+l<<1)))
if n&64512!=56320{c=b
goto a
}
return b<<10+n-56613888
}
func Fn32461(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,n,d,o,p,e,q,r,f,s,g,h,t,i,j,k int32
var l,u,b int32
c= *_i32(a,uint32(l2))
n= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(l1))
o= *_i32(a,uint32(d)+8)
if o<0{goto d
}
e:if o<=0{goto b
}
if 0<=n{goto b
}
return-1
a:return b
d:if 0<n{b=1
goto a
}
goto e
b:p= *(*int32)(unsafe.Add(a,_consts[217]))
e= *_i32(a,uint32(d))
q=2
r= *_i32(a,uint32(p+e<<(uint(q)%32)))
f= *_i32(a,uint32(c))
s= *_i32(a,uint32(p+f<<(uint(q)%32)))
if r<s{goto f
}
g=1
if s<r{b=g
goto a
}
if e<f{goto g
}
if f<e{b=g
goto a
}
h= *_i32(a,uint32(d)+4)
t=h+51
if uint32(t)<4294967288{goto h
}
i=h*3+180
i:j= *_i32(a,uint32(c)+4)
k=j+59
if uint32(k)<8{goto j
}
l=j-30
k:if i<l{b=g
goto a
}
if l<i{b= -1
goto a
}
u=base.B2i32(4294967287<uint32(t))
if u==0{goto l
}
c:b=0-u&base.B2i32(7<uint32(k))
goto a
f:return-1
g:return-1
h:i=h-30
goto i
j:l=j*3+180
goto k
l:if uint32(k)<8{b=1
goto a
}
goto c
goto c
}
func Fn32594(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,H,d,I,J,K,L,t,u,v,b,w,N,x,y,e int32
var z,O,P,Q,R,f,S,T,U,V,A,h,B,k,p,W int32
var q,X,l,i,c,C,Y,D,E,g,F,Z,aa,ab,ac,j int32
var G,n,ad,ae,af,r,ag,ah,ai,aj,s,ak,al int32
_=ai
o=0
H=m.G0
d=H+ -64
m.G0=d
if l3<=l2{j=o
goto d
}
I=int32(*_u8(a,uint32(l0)+304))
if I&1!=0{f=o
goto e
}
J= *_i32(a,uint32(l1)+124)
K= *_i32(a,uint32(l1)+4)
L=int32(*_u8(a,uint32(l1)))
if L!=0{goto g
}
t=l1+4
h:u=J<<1+t
v=u+l2<<1
b=int32(*_u16(a,uint32(v)))
if b&63488!=55296{e=b
goto b
}
if b&1024==0{goto i
}
if l2<=0{e=b
goto b
}
y=int32(*_u16(a,uint32(v-2)))
if y&64512!=55296{e=b
goto b
}
e=b+y<<10-56613888
b:z=e
j:O=Fn35425(m,l0+284,z)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{f=o
goto e
}
Q=Fn32077(m,l1,l2,l0+436,0,l4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=Q
e:S=int32(*_u8(a,uint32(l0)+520))
if S&1!=0{j=f
goto d
}
T= *_i32(a,uint32(l1)+124)
U= *_i32(a,uint32(l1)+4)
V=int32(*_u8(a,uint32(l1)))
if V!=0{goto k
}
A=l1+4
l:h=T<<1+A
B=1
k=l3-B
p=int32(*_u16(a,uint32(h+k<<(uint(B)%32))))
if l3<2{l=p
i=k
goto f
}
if p&64512!=56320{l=p
i=k
goto f
}
W=int32(*_u16(a,uint32(h+l3<<1-4)))
if W&64512==55296{goto m
}
q=k
n:X=int32(*_u16(a,uint32(h+q<<1)))
l=X
i=q
f:c=l&65535
if l&63488!=55296{g=c
goto c
}
if c&1024==0{goto o
}
if i<=0{g=c
goto c
}
E=int32(*_u16(a,uint32(h+i<<1-2)))
if E&64512!=55296{g=c
goto c
}
g=c+E<<10-56613888
c:F=g
p:Z=Fn35425(m,l0+500,F)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{j=f
goto d
}
ab=Fn32077(m,l1,l3+f,l0+652,0,l4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
j=ab+f
d:G=l3+j
n=Fn32080(m,l1,l2,l0+4,l4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(l0)+268))
if ae==1{goto q
}
s=n
r:ak=Fn32080(m,l1,s+G,l0+136,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
m.G0=d- -64
return ak+(s+j)
g:t=K
goto h
i:w=l2+1
N= *_i32(a,uint32(l1)+128)
if w==N{e=b
goto b
}
x=int32(*_u16(a,uint32(u+w<<1)))
if x&64512!=56320{e=b
goto b
}
z=b<<10+x-56613888
goto j
a:return 0
k:A=U
goto l
m:q=l3-2
goto n
o:C=i+1
Y= *_i32(a,uint32(l1)+128)
if C==Y{g=c
goto c
}
D=int32(*_u16(a,uint32(h+C<<1)))
if D&64512!=56320{g=c
goto c
}
F=c<<10+D-56613888
goto p
q:af=2
*_u16(a,uint32(d)+4)=uint16(af)
*_i32(a,uint32(d))=26254004
r=0
ag=Fn32079(m,l1,l2+n,n+G,d,r,r,r,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn35521(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
s=ag+n
goto r
}
func Fn32640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,p,b,e,q,r,s,f,t,u,g,v,w,x,y int32
var h,c,z,A,i,B,C,j,k,D,E,d,F,G,l,H int32
var I int32
_,_=D,F
n=m.G0
o=m.G4
if n-o<65536{goto c
}
p=m.G0
b=p-128
m.G0=b
e= *_i32(a,uint32(l0)+260)
q= *_i32(a,uint32(e))
r= *_i32(a,uint32(q)+8)
m.T0[r].(func(*base.Module,int32,int32,int32,int32))(m,e,l1,l2,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f=l2+96
Fn32696(m,f,l1,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l2)+184)
if u==0{goto d
}
e:m.G0=b+128
return
c:base.Wasm_trap_unreachable()
for{}
a:return
d: *_i32(a,uint32(b)+64)=0
g= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(g))
w= *_i32(a,uint32(v)+36)
x=m.T0[w].(func(*base.Module,int32,int32,int32)int32)(m,g,-8,b- -64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto f
}
l=8
g:H=Fn32424(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l0)+256)=l
*_i32(a,uint32(l0)+252)=H
*_i32(a,uint32(l2)+184)=l0+4
goto e
f:h= *_i32(a,uint32(l0)+248)
c=Fn32395(m,b,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn32696(m,f,c,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=5
if h==0{d=i
goto b
}
B= *_i32(a,uint32(l3))
if 0<B{d=i
goto b
}
Fn33117(m,b- -64,h,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=Fn33534(m,b- -64)
a=m.M
if j<0{goto h
}
k=j
i:D=Fn35521(m,b- -64)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=k
b:F=Fn32393(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=d
goto g
h:k=5
goto i
}
func Fn32725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,j,g,k,l,n,o,p,q,h,d,e,c,f,r,s int32
var t,u,v,w,x,y,z,i,A int32
var B float64
var C int64
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l2)+396)=b
j= *_i32(a,uint32(l2)+356)
if j<b{goto d
}
h=b
e:if h<=0{goto a
}
d=0
e=d
c=d
f=d
f:r= *_i32(a,uint32(l0)+4)
s= *_i32(a,uint32(r+c))
t= *_i32(a,uint32(s+8)+24)
switch t-1{case 0:goto g
default:case 4:goto h
}
base.Wasm_trap_unreachable()
for{}
a:return
d:if b<=0{goto a
}
g=Fn34278(m,b<<3)
a=m.M
k=m.ExcPending
if k!=0{goto b
}
if g==0{goto a
}
l=int32(*_u8(a,uint32(l2)+360))
if l!=0{goto i
}
j:p=1
*_u8(a,uint32(l2)+360)=uint8(p)
*_i32(a,uint32(l2)+356)=b
*_i32(a,uint32(l2)+352)=g
q= *_i32(a,uint32(l2)+396)
h=q
goto e
b:return
i:n= *_i32(a,uint32(l2)+352)
Fn34280(m,n)
a=m.M
o=m.ExcPending
if o!=0{goto b
}
goto j
c:if base.B2i32(l3<=d)==0{goto a
}
i=e+1
A= *_i32(a,uint32(l2)+396)
if i<A{e=i
c=c+4
f=f+8
goto f
}
goto a
h:x= *_i32(a,uint32(l2)+352)
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y+c))
C= *_i64(a,uint32(z)+16)
*_i64(a,uint32(x+f))=C
goto c
g:u= *_i32(a,uint32(l0)+4)
v= *_i32(a,uint32(u+c))
B= *_f64(a,uint32(v)+16)
Fn32429(m,l1,B)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
*_i32(a,uint32(l2)+392)=e
goto c
}
func Fn32974(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var C,c,d,q,r,e,i,D,s,t,j,b,f,E,k,F int32
var l,u,v,G,w,x,g,h,H,I,y,z,A int32
var n,o,B,p int64
if l0<0{goto c
}
if l0==0{goto d
}
n=l0
c=512
d=l1
e:q=0
r=base.B2i32(c!=q)
if c==q{b=d
f=r
goto a
}
if n==0{b=d
f=r
goto a
}
o=n
e=c-1
i=d
f:B=10
p=base.I64_div_s(o,B)
D=int32(*_u8(a,uint32(base.I32_wrap_i64(o-p*B))+uint32(_consts[218])))
*_u16(a,uint32(i))=uint16(D)
s=0
t=base.B2i32(e!=s)
j=i+2
if e==s{b=j
f=t
goto a
}
if p!=0{o=p
e=e-1
i=j
goto f
}
b=j
f=t
a:if f==0{l=b
goto g
}
k=b
h:F=0
*_u16(a,uint32(k))=uint16(F)
l=k
g:u=2
v=l-u
G=int32(*_u16(a,uint32(l1)))
if G==45{goto i
}
w=0
j:x=l1+w
if uint32(x)<uint32(v){goto k
}
b:return(l-l1)>>1
d:E=48
*_u16(a,uint32(l1))=uint16(E)
k=l1+2
goto h
c:C=45
*_u16(a,uint32(l1))=uint16(C)
n=0-l0
c=511
d=l1+2
goto e
i:w=u
goto j
k:g=v
h=x
l:H=int32(*_u16(a,uint32(g)))
I=int32(*_u16(a,uint32(h)))
*_u16(a,uint32(g))=uint16(I)
*_u16(a,uint32(h))=uint16(H)
y=2
z=g-y
A=h+y
if uint32(A)<uint32(z){g=z
h=A
goto l
}
goto b
goto b
}
func Fn33056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,f,h,b,q,g,r,s,e,i,t,j,k,u,v,w int32
var d,x,l,c,y,z,A,n,B,C,o,D,E int32
_,_,_=r,u,D
p=m.G0
f=p+ -64
m.G0=f
if l3!=0{goto d
}
e:m.G0=f- -64
return
d:if l1<l2{goto f
}
h=l1
g:b=Fn35514(m,f,l0+324)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
g=l1
h:r=Fn35532(m,b,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e= *_i32(a,uint32(l0)+388)
if e!=0{goto i
}
j:Fn35440(m,l3,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d=int32(*_i16(a,uint32(b)+4))
x= *_i32(a,uint32(l0)+332)
l=int32(*_i16(a,uint32(l0)+328))
if l<0{goto k
}
c=l>>5
l:if c!=0{goto c
}
if d&1==0{goto c
}
y=int32(*_u8(a,uint32(b)+4))
if y&1!=0{goto m
}
b:o=g+1
if h+1!=o{g=o
goto h
}
D=Fn35521(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto e
f:h=l2
goto g
a:return
i:i=0
t= *_i32(a,uint32(e)+8)
j=int32(*_i16(a,uint32(e)+4))
if j<i{goto n
}
k=j>>5
o:u=Fn35560(m,b,e,i,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto j
n:k=t
goto o
c:A= *_i32(a,uint32(b)+8)
if d<0{goto p
}
n=d>>5
q:if uint32(n)<=uint32(c){goto b
}
if c<=1023{goto r
}
*_i32(a,uint32(b)+8)=c
C=d|65504
*_u16(a,uint32(b)+4)=uint16(C)
goto b
k:c=x
goto l
m:z=2
*_u16(a,uint32(b)+4)=uint16(z)
goto b
p:n=A
goto q
r:B=d&31|c<<5
*_u16(a,uint32(b)+4)=uint16(B)
goto b
}
func Fn33076(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,s,t,u,j,v,k,w,l,d,x,e,n,o,y int32
var p,z,A,q,B,f,g,C,D,E,F,h,i,G,H,I int32
var J,b int32
var K,L int64
c=0
K= *_i64(a,uint32(l0))
L= *_i64(a,uint32(l1))
if K!=L{goto a
}
r= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l1)+8)
if r!=s{goto a
}
t=int32(*_u16(a,uint32(l0)+12))
u=int32(*_u16(a,uint32(l1)+12))
if t!=u{goto a
}
j=int32(*_u16(a,uint32(l0)+20))
if j&1!=0{goto d
}
k=int32(*_u16(a,uint32(l1)+20))
if k&1!=0{b=c
goto b
}
w= *_i32(a,uint32(l0)+24)
l=base.I32_extend16_s(j)
if l<0{goto e
}
d=l>>5
f:x= *_i32(a,uint32(l1)+24)
e=base.I32_extend16_s(k)
if e<0{goto g
}
n=e>>5
h:if d!=n{b=c
goto b
}
o=l0+16
y= *_i32(a,uint32(l1)+32)
if e&2!=0{goto i
}
p=y
j:z= *_i32(a,uint32(o)+16)
A=int32(*_u16(a,uint32(o)+4))
if A&2!=0{goto k
}
q=z
l:B=Fn37983(m,q,p,d<<1)
a=m.M
if base.B2i32(B==0)==0{b=c
goto b
}
m:f= *_i32(a,uint32(l1)+80)
g= *_i32(a,uint32(l0)+80)
if g!=0{goto n
}
if f!=0{goto a
}
o:h= *_i32(a,uint32(l1)+84)
i= *_i32(a,uint32(l0)+84)
if i!=0{goto p
}
if h!=0{goto a
}
b=1
b:return b
a:return 0
d:v=int32(*_u16(a,uint32(l1)+20))
if v&1!=0{goto m
}
goto a
e:d=w
goto f
g:n=x
goto h
i:p=l1+22
goto j
k:q=l0+22
goto l
n:if f==0{goto a
}
C= *_i32(a,uint32(g))
D= *_i32(a,uint32(C)+12)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,g,f)
a=m.M
F=m.ExcPending
if F!=0{goto c
}
if E==0{goto a
}
goto o
c:return 0
p:if h==0{goto a
}
G= *_i32(a,uint32(i))
H= *_i32(a,uint32(G)+12)
I=m.T0[H].(func(*base.Module,int32,int32)int32)(m,i,h)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
return I
}
func Fn33268(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var p,b,q,i,j,k,c,d,e,f,r,g,s,h,t,u int32
var v,w,x,y,z,l,A,n,o,B,C,D,E,F,G int32
_=B
p=m.G0
b=p-32
m.G0=b
q= *_i32(a,uint32(l5))
if 0<q{goto b
}
i=Fn37997(m,l2)
a=m.M
if 16<=i{goto e
}
j=i+1
if j!=0{goto f
}
g:k=b+16
if k!=0{goto h
}
i:f=Fn35658(m,8794451,l1,l5)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
g=Fn35666(m,f,25888104,0,l5)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn35660(m,g,b+16,0,l5)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35668(m,h,8989022,b+12,l5)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l5))
if 0<w{goto c
}
x= *_i32(a,uint32(b)+12)
y=int32(*_u8(a,uint32(l3)+4))
if y&1!=0{goto j
}
k:l=0
A= *_i32(a,uint32(l3)+8)
n=int32(*_i16(a,uint32(l3)+4))
if n<l{goto l
}
o=n>>5
m:B=Fn35518(m,l3,l,o,u,0,x)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(l3)+4))
if D&1==0{goto c
}
*_i32(a,uint32(l5))=7
c:if h!=0{goto n
}
o:if g!=0{goto p
}
d:if f==0{goto b
}
Fn35641(m,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+32
return
e: *_i32(a,uint32(l5))=1
goto b
f:base.MemoryCopy(m,b+16,l2,j)
goto g
h:c=k
q:d=int32(*_u8(a,uint32(c)))
if uint32((d-65)&255)<26{goto r
}
e=d
s: *_u8(a,uint32(c))=uint8(e)
if e&255!=0{c=c+1
goto q
}
goto i
r:e=d|32
goto s
a:return
j:z=2
*_u16(a,uint32(l3)+4)=uint16(z)
goto k
l:o=A
goto m
n:Fn35641(m,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto o
p:Fn35641(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto d
goto d
}
func Fn33630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,t,P,u,v,Q,n,o,R,p,w,d,x,y,z,f int32
var b,S,T,U,V,W,X,Y,Z,aa,ab,ac,A,ad,ae,af int32
var i,B,C,q,c,ag,D,E,g,F,G,H,ah,j,e,I int32
var ai,J,K,h,aj,L,k,N,O,r,s int32
l=0
*_i32(a,uint32(l3))=l
t= -1
P= *_i32(a,uint32(l1)+8)
u=int32(*_i16(a,uint32(l1)+4))
if u<l{goto g
}
v=u>>5
h:if v<=l2{s=t
goto d
}
Q= *_i32(a,uint32(l1)+8)
n=int32(*_i16(a,uint32(l1)+4))
if n<0{goto i
}
o=n>>5
j:if uint32(o)<=uint32(l2){f=65535
goto b
}
R= *_i32(a,uint32(l1)+16)
if n&2!=0{goto k
}
p=R
l:w=p+l2<<1
d=int32(*_u16(a,uint32(w)))
if d&63488!=55296{f=d
goto b
}
if d&1024==0{goto m
}
if l2<=0{f=d
goto b
}
z=int32(*_u16(a,uint32(w-2)))
if z&64512!=55296{f=d
goto b
}
f=d+z<<10-56613888
b:b=f
n:S= *_i32(a,uint32(l0)+572)
if b==S{c=l
goto a
}
T= *_i32(a,uint32(l0)+576)
if T==b{goto o
}
U= *_i32(a,uint32(l0)+580)
if U==b{goto p
}
V= *_i32(a,uint32(l0)+584)
if V==b{goto q
}
W= *_i32(a,uint32(l0)+588)
if W==b{goto r
}
X= *_i32(a,uint32(l0)+592)
if X==b{goto s
}
Y= *_i32(a,uint32(l0)+596)
if Y==b{goto t
}
Z= *_i32(a,uint32(l0)+600)
if Z==b{goto u
}
aa= *_i32(a,uint32(l0)+604)
if aa==b{goto v
}
ab= *_i32(a,uint32(l0)+608)
if ab==b{goto w
}
if uint32(b)<=55295{goto x
}
if uint32(b)<=65535{goto y
}
if 1114111<uint32(b){i=4756
goto c
}
ae=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[219])))
af=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+ae<<1)+uint32(_consts[220])))
i=b&31+af<<2
c:B=1
C=int32(*_u16(a,uint32(i<<(uint(B)%32))+uint32(_consts[220])))
if 704<=uint32(C){goto z
}
q=int32(uint32(C)>>6)-B
A:if 9<uint32(q){s=t
goto d
}
c=q
a:ag= *_i32(a,uint32(l1)+8)
D=int32(*_u16(a,uint32(l1)+4))
E=base.I32_extend16_s(D)
if E<0{goto B
}
g=E>>5
C:if l2<g{goto D
}
F=g
E:G=0
if G<=l2{goto F
}
H=G
G:ah= *_i32(a,uint32(l1)+16)
if D&2!=0{goto H
}
j=ah
I:e=H
I=2
J:if e<g{goto K
}
if 0<=g{r=e
goto e
}
J=int32(*_u16(a,uint32(j+e<<1)))
if J==0{r=e
goto e
}
K=J
L:h=e+1
if K&64512!=55296{k=h
goto f
}
if h==g{k=h
goto f
}
aj=int32(*_u16(a,uint32(j+h<<1)))
if aj&64512==56320{goto M
}
L=h
N:k=L
f:N=1
O=I-N
if N<O{e=k
I=O
goto J
}
r=k
e: *_i32(a,uint32(l3))=r-l2
s=c
d:return s
g:v=P
goto h
i:o=Q
goto j
k:p=l1+6
goto l
m:x=l2+1
if x==o{f=d
goto b
}
y=int32(*_u16(a,uint32(p+x<<1)))
if y&64512!=56320{f=d
goto b
}
b=d<<10+y-56613888
goto n
o:c=1
goto a
p:c=2
goto a
q:c=3
goto a
r:c=4
goto a
s:c=5
goto a
t:c=6
goto a
u:c=7
goto a
v:c=8
goto a
w:c=9
goto a
x:ac=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[220])))
i=b&31+ac<<2
goto c
y:if uint32(b)<56320{goto O
}
A=0
P:ad=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+A)+uint32(_consts[220])))
i=b&31+ad<<2
goto c
O:A=640
goto P
z:q= -1
goto A
B:g=ag
goto C
D:F=l2
goto E
F:H=F
goto G
H:j=l1+6
goto I
K:ai=int32(*_u16(a,uint32(j+e<<1)))
K=ai
goto L
M:L=e+2
goto N
}
func Fn34375(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,b,p,q,r,c,s,g,h,i,t,j,u,v,w,k int32
var l,n,d,x,y,z,A,B,C,D,e,o,E,F,G,H int32
var I,J,K int32
_,_,_,_=B,F,H,J
f=m.G0
b=f+ -64
m.G0=b
p= *_i32(a,uint32(l0)+592)
if p==513{goto g
}
h:c=l0+44
Fn34369(m,c,8596734,0,l1,l2)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
g=int32(*_u16(a,uint32(l2)+4))
if g&1==0{e=g
goto c
}
h=95
i=Fn37989(m,l1,h)
a=m.M
t=int32(*_u8(a,uint32(i)))
if t==h{goto i
}
j=0
j:if j!=0{e=1
goto c
}
Fn34413(m,b,l1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=int32(*_u8(a,uint32(b)+4))
switch v{case 0:n=9844351
goto d
case 1:goto k
case 2:goto l
default:}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b- -64
return
g:Fn34369(m,l0+44,8468716,0,l1,l2)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(l2)+4))
if r&1==0{goto b
}
goto h
a:return
m:J=Fn34397(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
c:if l3==0{goto b
}
if e&1==0{goto b
}
o=Fn35512(m,b,l1,-1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn35515(m,l2,o,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn35521(m,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i:j=i
goto j
e:x= *_i32(a,uint32(l0)+592)
if x==513{goto n
}
f:Fn34369(m,c,8596734,0,d,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn34397(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u16(a,uint32(l2)+4))
e=D
goto c
d:d=n
goto e
k:n=f+ -45
goto d
l:w= *_i32(a,uint32(b)+28)
k= *_i32(a,uint32(w)+4)
if k!=0{goto o
}
l=9844351
p:d=l
goto e
o:l=k
goto p
n:Fn34369(m,c,8468716,0,d,l2)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(l2)+4))
if z&1==0{goto m
}
goto f
goto f
}
func Fn34810(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var l,n,o,p,q,r,s,t,u,d,g,v,w,c,x,y int32
var z,h,b,i,e,A,B,C,f,j,D,k,E,F,G,H int32
var I,J int32
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
m.G0=o-32
p= *_i32(a,uint32(l2))
if 0<p{goto c
}
if l1==0{goto f
}
q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+20)
s=m.T0[r].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto c
}
Fn35368(m,28250484)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
if d==0{goto g
}
h= *_i32(a,uint32(d)+4)
if 0<h{goto h
}
k=d
i:Fn35878(m,k,l1,l2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b:I= *(*int32)(unsafe.Add(a,_consts[221]))
Fn37808(m,I)
a=m.M
c:J=m.G0
m.G0=J+32
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l2))=1
goto c
a:return
j:F= *_i32(a,uint32(c))
G= *_i32(a,uint32(F)+4)
m.T0[G].(func(*base.Module,int32))(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
g:g=Fn34278(m,24)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if g==0{goto k
}
c=Fn35872(m,g,5,l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l2))
if 0<y{goto j
}
*_i32(a,uint32(l0)+4)=c
Fn35878(m,c,l1,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
k:w= *_i32(a,uint32(l2))
if 0<w{goto b
}
*_i32(a,uint32(l2))=7
goto b
h:b=0
l:i= *_i32(a,uint32(l0)+4)
e=0
if b<e{f=e
goto d
}
A= *_i32(a,uint32(i)+4)
if A<=b{f=e
goto d
}
B= *_i32(a,uint32(i)+12)
C= *_i32(a,uint32(B+b<<2))
f=C
d:if f==l1{goto b
}
j=b+1
if h!=j{b=j
goto l
}
D= *_i32(a,uint32(l0)+4)
k=D
goto i
}
func Fn34884(m*base.Module,l0 int32)int32{a:=m.M
var h,d,i,j,k,b,l,e,c,f,g,n int32
if uint32(l0)<=55295{goto c
}
if uint32(l0)<=65535{goto d
}
if 1114111<uint32(l0){b=3796
goto a
}
j=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[222])))
k=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+j<<1)+uint32(_consts[223])))
b=l0&31+k<<2
a:l=int32(*_i16(a,uint32(b<<1)+uint32(_consts[223])))
e=l>>13
if e== -4{goto e
}
return l0+e
c:h=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[223])))
b=l0&31+h<<2
goto a
d:if uint32(l0)<56320{goto f
}
d=0
g:i=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+d)+uint32(_consts[223])))
b=l0&31+i<<2
goto a
f:d=640
goto g
e:c= -156
h:f= *_i32(a,uint32(c)+uint32(_consts[224]))
g=f&2097151
if g==l0{goto i
}
if g<=l0{goto j
}
b:return l0
i:n= *_i32(a,uint32(int32(uint32(f)>>19)&8188)+uint32(_consts[225]))
return n&2097151
j:if c!=0{c=c+4
goto h
}
goto b
goto b
}
func Fn35044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d,c,t,i,j,k,l,n,o,p,f,h,e,q,b,g int32
var u,r,s int32
d=l1
c= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(c){b=d
g=c
goto a
}
if d<=65535{goto b
}
t=int32(uint32(d)>>10)-10304
*_u16(a,uint32(c))=uint16(t)
i=d&1023| -9216
j=2
k=c+j
if uint32(l3)<=uint32(k){goto c
}
*_u16(a,uint32(k))=uint16(i)
l=4
n=1
d:o=n
p=l
f= -1
e:h=c+p
if l4==0{b=f
g=h
goto a
}
e= *_i32(a,uint32(l4))
if e==0{b=f
g=h
goto a
}
*_i32(a,uint32(e))=l5
if o!=0{goto f
}
q=e+4
g: *_i32(a,uint32(l4))=q
b=f
g=h
a: *_i32(a,uint32(l2))=g
if 0<=b{goto h
}
i:return
b: *_u16(a,uint32(c))=uint16(d)
l=2
n=0
goto d
c:o=0
p=j
f=i&57343
goto e
f: *_i32(a,uint32(e)+4)=l5
q=e+8
goto g
h:if l0!=0{goto j
}
k: *_i32(a,uint32(l6))=15
goto i
j:if uint32(b)<=65535{goto l
}
u=b&1023|56320
*_u16(a,uint32(l0)+118)=uint16(u)
r=int32(uint32(b)>>10)-10304
s=2
m: *_u8(a,uint32(l0)+65)=uint8(s)
*_u16(a,uint32(l0)+116)=uint16(r)
goto k
l:r=b
s=1
goto m
}
func Fn35241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,h,l,b,n,o,e,i,c,p,q,d,j,f,r,s int32
var k,t int32
g=l3
h=0
l= *_i32(a,uint32(l4))
if l<=h{goto c
}
k=h
d:return k
b:Fn34280(m,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
return 0
c:b=Fn34278(m,52)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if b==0{goto e
}
o= *_i32(a,uint32(l4))
if o<=0{goto f
}
g:q=1
*_u8(a,uint32(b)+49)=uint8(q)
goto b
a:return 0
e: *_i32(a,uint32(l4))=7
return 0
h:d=c
i: *_i64(a,uint32(d))=2147483649
*_i32(a,uint32(d+8))=0
j=d+12
if uint32(j)<uint32(i+c){d=j
goto i
}
f=0
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+24)=f
r=1
*_u8(a,uint32(b)+49)=uint8(r)
*_i32(a,uint32(b)+32)=base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(e),float32(0.5)))
s= *_i32(a,uint32(l4))
if f<s{goto b
}
k=b
goto d
f: *_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=l0
*_u8(a,uint32(b)+48)=uint8(g)
*_i64(a,uint32(b)+40)=1056964608
e= *_i32(a,uint32(g<<2)+uint32(_consts[226]))
*_i32(a,uint32(b)+28)=e
i=e*12
c=Fn34278(m,i)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b))=c
if c!=0{goto h
}
*_i32(a,uint32(l4))=7
goto g
}
func Fn35346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var i,c,o,d,e,p,j,f,k,l,q,r,s,t,u,b int32
var v,g,w,x,y,z,n,A,h int32
_=y
i=0
c= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l0))
if c==o{goto e
}
f:b=Fn34278(m,56)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto g
}
b:n= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=n+1
A= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(A+n<<2))=b
h=b
c:return h
e:if c==8{goto h
}
d=c<<1
i:if d<=0{h=i
goto c
}
e=Fn34278(m,d<<2)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if e==0{h=i
goto c
}
if c<=0{goto d
}
j= *_i32(a,uint32(l0)+8)
if c<j{goto j
}
f=j
k:if f<d{goto l
}
k=d
m:l=k<<2
if l==0{goto d
}
q= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,e,q,l)
d:r=int32(*_u8(a,uint32(l0)+12))
if r!=0{goto n
}
o:u=1
*_u8(a,uint32(l0)+12)=uint8(u)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+4)=e
goto f
h:d=32
goto i
a:return 0
j:f=c
goto k
l:k=f
goto m
n:s= *_i32(a,uint32(l0)+4)
Fn34280(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto o
g:g=0
*_u8(a,uint32(b)+8)=uint8(g)
w= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+52)=g
*_i32(a,uint32(b)+4)=40
x= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=b+9
*_u8(a,uint32(b)+9)=uint8(g)
y=Fn34270(m,b,x,w,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
goto b
}
func Fn35656(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,af,q,ag,ah,b,ai,r,E,t,F,aj,ak,d,n,al int32
var am,an,ao,ap,u,aq,i,j,ar,c,k,h,o,G,H,v int32
var I,w,J,x,as,K,at,au,L,N,O,P,y,av,aw,Q int32
var R,z,S,ax,T,U,V,W,X,A,ay,Y,Z,az,g,B int32
var aA,aB,aC,s,p,C,aD,aa,aE,aF,aG,ab,aH,D,ac,aI int32
var ad,l,ae,aJ,aK,aL,aM,e int32
f=0
af=m.G0
q=af-16
m.G0=q
*_i32(a,uint32(q)+12)=f
if l3==f{e=f
goto a
}
ag= *_i32(a,uint32(l3))
if 0<ag{e=f
goto a
}
if l0==0{goto h
}
if l1<0{goto f
}
ah= *_i32(a,uint32(l0)+108)
if ah<=l1{goto f
}
b= *_i32(a,uint32(l0)+88)
switch int32(uint32(b)>>28){case 0,6:goto i
case 1,7,14:goto j
case 2,4,5:goto k
case 3:goto l
case 8,9:goto m
default:}
*_i32(a,uint32(l3))=5
e=f
a:m.G0=q+16
return e
h: *_i32(a,uint32(l3))=1
e=f
goto a
f: *_i32(a,uint32(l3))=2
e=f
goto a
j: *_i32(a,uint32(l3))=17
e=f
goto a
l:aL=Fn35652(m,l0,b,l1,l2,l3)
a=m.M
aM=m.ExcPending
if aM!=0{goto e
}
e=aL
goto a
m:aC= *_i32(a,uint32(l0)+4)
s=aC+20
p= -1
if l1<0{l=p
goto c
}
C=b&268435455
switch int32(uint32(b)>>28)-8{case 0:goto n
case 1:goto o
default:l=p
}
c:ae=l
p:aJ=Fn35652(m,l0,ae,l1,l2,l3)
a=m.M
aK=m.ExcPending
if aK!=0{goto e
}
e=aJ
goto a
k:ar= *_i32(a,uint32(l0)+4)
c=ar+20
k=q+12
h= -1
if l1<0{g=h
goto b
}
o=b&268435455
switch int32(uint32(b)>>28)-2{case 0:goto q
default:g=h
case 2:goto r
case 3:goto s
}
b:B=g
g:aA=Fn35652(m,l0,B,l1,l2,l3)
a=m.M
aB=m.ExcPending
if aB!=0{goto e
}
e=aA
goto a
i:ai= *_i32(a,uint32(l0)+4)
r=ai+20
E=0
if b&-268435456==1610612736{goto t
}
if 268435455<uint32(b){i=E
j=E
goto d
}
if b!=0{goto u
}
u=26272368
v:aq= *_i32(a,uint32(u))
i=u+4
j=aq
d:if l2!=0{goto w
}
x:e=i
goto a
t:t=b&268435455
F= *_i32(a,uint32(r)+28)
if t<F{goto y
}
ak= *_i32(a,uint32(r)+8)
d=ak+(t-F)<<1
z:n=int32(*_u16(a,uint32(d)))
if n&64512!=56320{goto A
}
if uint32(n)<=57326{goto B
}
if uint32(n)<=57342{goto C
}
an=int32(*_u16(a,uint32(d)+4))
ao=int32(*_u16(a,uint32(d)+2))
i=d+6
j=an|ao<<16
goto d
y:aj= *_i32(a,uint32(r)+24)
d=aj+t<<1
goto z
A:al=Fn35766(m,d)
a=m.M
i=d
j=al
goto d
B:i=d+2
j=n&1023
goto d
C:am=int32(*_u16(a,uint32(d)+2))
i=d+4
j=am|n<<16+537985024
goto d
u:ap= *_i32(a,uint32(r)+4)
u=ap+b<<2
goto v
w: *_i32(a,uint32(l2))=j
goto x
r:if o==0{g=h
goto b
}
U= *_i32(a,uint32(c)+4)
V=U+o<<2
W= *_i32(a,uint32(V))
if W<=l1{g=h
goto b
}
X=V+4
if k!=0{goto D
}
E:Z=2
az= *_i32(a,uint32(X+W<<(uint(Z)%32)+l1<<(uint(Z)%32)))
g=az
goto b
s:au= *_i32(a,uint32(c)+8)
L=au+o<<1
N=int32(*_u16(a,uint32(L)))
if uint32(N)<=uint32(l1){g=h
goto b
}
O=L+2
if k!=0{goto F
}
G:R=1
z=int32(*_u16(a,uint32(O+l1<<(uint(R)%32)+N<<(uint(R)%32))))
S= *_i32(a,uint32(c)+32)
if S<=z{goto H
}
T=z
I:B=T|1610612736
goto g
q:if o==0{g=h
goto b
}
G= *_i32(a,uint32(c)+4)
H=G+o<<2
v=int32(*_u16(a,uint32(H)))
if uint32(v)<=uint32(l1){g=h
goto b
}
I=H+2
w=1
if k!=0{goto J
}
K:at= *_i32(a,uint32(I+v<<(uint(w)%32)+(v^-1)&w<<(uint(w)%32)+l1<<2))
B=at
goto g
J:J= *_i32(a,uint32(c)+20)
x=int32(*_u16(a,uint32(I+l1<<1)))
if x<J{goto L
}
as= *_i32(a,uint32(c)+12)
K=as+x-J
M: *_i32(a,uint32(k))=K
goto K
L:K=x+G
goto M
F:P= *_i32(a,uint32(c)+20)
y=int32(*_u16(a,uint32(O+l1<<1)))
if y<P{goto N
}
aw= *_i32(a,uint32(c)+12)
Q=aw+y-P
O: *_i32(a,uint32(k))=Q
goto G
N:av= *_i32(a,uint32(c)+4)
Q=av+y
goto O
H:ax= *_i32(a,uint32(c)+28)
T=ax+(z-S)
goto I
D:A= *_i32(a,uint32(X+l1<<2))
if 0<=A{goto P
}
ay= *_i32(a,uint32(c)+12)
Y=ay+A&2147483647
Q: *_i32(a,uint32(k))=Y
goto E
P:Y=A+U
goto Q
e:return 0
o:aG= *_i32(a,uint32(s)+8)
ab=aG+C<<1
aH=int32(*_u16(a,uint32(ab)))
if uint32(aH)<=uint32(l1){l=p
goto c
}
D=int32(*_u16(a,uint32(ab+l1<<1)+2))
ac= *_i32(a,uint32(s)+32)
if ac<=D{goto R
}
ad=D
S:l=ad|1610612736
goto c
n:if C==0{l=p
goto c
}
aD= *_i32(a,uint32(s)+4)
aa=aD+C<<2
aE= *_i32(a,uint32(aa))
if aE<=l1{l=p
goto c
}
aF= *_i32(a,uint32(aa+l1<<2)+4)
ae=aF
goto p
R:aI= *_i32(a,uint32(s)+28)
ad=aI+(D-ac)
goto S
}
func Fn35947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,f,g,h,i,c,j,k,l,n,e,o,p,q int32
var r,s,t,u,v int64
d=m.G0
b=d+ -64
m.G0=b
f=int32(*(*uint8)(unsafe.Add(a,_consts[227])))
if f&1!=0{goto b
}
c:if l0!=0{goto d
}
Fn37790(m,9260851,9126149,95,8765709)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn36001(m,1,9746322,0)
a=m.M
g=m.ExcPending
if g==0{goto c
}
a:return 0
e:Fn37790(m,9260256,9126149,97,8765709)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:Fn37790(m,9532266,9126149,96,8765709)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:h= *_i32(a,uint32(l0))
i=int32(*_u16(a,uint32(h)+48))
if i!=2{goto f
}
if l1==0{goto e
}
c= *_i32(a,uint32(l1)+8)
r= *_i64(a,uint32(c))
*_i64(a,uint32(b)+16)=r
s= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+24)=s
t= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+32)=t
u= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+40)=u
v= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+48)=v
j= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+56)=j
*_i32(a,uint32(b))=d+ -4
k=Fn36063(m,d+-48,9140621,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto g
}
n= *_i32(a,uint32(b)+60)
e=n
h:m.G0=b- -64
return e
g: *_i32(a,uint32(l0)+4)= -4
e=0
goto h
}
func Fn36192(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,af,ag,b,s,ah,n,ai,aj,ak,al,c,t,am,o,an int32
var u,v,ao,ap,w,x,aq,y,ar,as,at,z,A,B,C,f int32
var au,j,av,D,aw,ax,E,F,ay,G,az,aA,aB,H,aC,aD int32
var aE,d,I,aF,p,aG,J,K,aH,aI,L,N,aJ,O,aK,aL int32
var aM,P,Q,R,S,g,aN,k,aO,T,aP,aQ,aR,e,U,aS int32
var q,aT,V,W,aU,aV,X,Y,aW,Z,aX,aY,aZ,aa,ab,ac int32
var ad,h,a0,l,a1,i,a2,r,a3 int32
ae=m.G0
af=m.G4
if ae-af<65536{goto r
}
ag=m.G0
m.G0=ag-32
b=l0
i:s=0
ah= *_i32(a,uint32(b))
switch ah-4{case 0:goto a
case 1:goto s
case 2:goto t
case 3,4:goto u
default:i=s
}
e:r=i
j:a3=m.G0
m.G0=a3+32
return r
r:base.Wasm_trap_unreachable()
for{}
a:a2= *_i32(a,uint32(b)+12)
b=a2
goto i
s:ax= *_i32(a,uint32(b)+16)
switch ax{case 0:goto v
default:goto a
case 3:goto w
}
t:aw= *_i32(a,uint32(b)+16)
if 15<aw{i=s
goto e
}
goto a
u:n=b
x:ai= *_i32(a,uint32(n)+12)
aj=m.G0
ak=m.G4
if aj-ak<65536{goto y
}
al=m.G0
m.G0=al-32
c=ai
k:t=0
am= *_i32(a,uint32(c))
switch am-4{case 0:goto b
case 1:goto z
case 2:goto A
case 3,4:goto B
default:f=t
}
f:j=f
l:av=m.G0
m.G0=av+32
if j!=0{i=j
goto e
}
D= *_i32(a,uint32(n)+16)
if D!=0{n=D
goto x
}
r=0
goto j
y:base.Wasm_trap_unreachable()
for{}
b:au= *_i32(a,uint32(c)+12)
c=au
goto k
z:ap= *_i32(a,uint32(c)+16)
switch ap{case 0:goto C
default:goto b
case 3:goto D
}
A:ao= *_i32(a,uint32(c)+16)
if 15<ao{f=t
goto f
}
goto b
B:o=c
E:an= *_i32(a,uint32(o)+12)
u=Fn36192(m,an,l1)
a=m.M
if u!=0{f=u
goto f
}
v= *_i32(a,uint32(o)+16)
if v!=0{o=v
goto E
}
j=0
goto l
D:z= *_i32(a,uint32(c)+20)
if z!=0{goto F
}
G:B= *_i32(a,uint32(c)+24)
if B==0{goto b
}
C=Fn36192(m,B,l1)
a=m.M
if C==0{goto b
}
f=C
goto f
C:w= *_i32(a,uint32(c)+4)
x=192
if w&x!=x{goto b
}
*_i32(a,uint32(c)+4)=w|8
aq= *_i32(a,uint32(c)+12)
y=1
ar=Fn36208(m,aq,l1,y)
a=m.M
if!(uint32(y)<uint32(ar)){as= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=as& -9
at= *_i32(a,uint32(c)+12)
c=at
goto k
}
j= -221
goto l
F:A=Fn36192(m,z,l1)
a=m.M
if A!=0{f=A
goto f
}
goto G
w:H= *_i32(a,uint32(b)+20)
if H!=0{goto H
}
I:T= *_i32(a,uint32(b)+24)
if T==0{goto a
}
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto J
}
aR=m.G0
m.G0=aR-32
e=T
m:U=0
aS= *_i32(a,uint32(e))
switch aS-4{case 0:goto c
case 1:goto K
case 2:goto L
case 3,4:goto M
default:h=U
}
g:l=h
n:a1=m.G0
m.G0=a1+32
if l==0{goto a
}
i=l
goto e
v:E= *_i32(a,uint32(b)+4)
F=192
if E&F!=F{goto a
}
*_i32(a,uint32(b)+4)=E|8
ay= *_i32(a,uint32(b)+12)
G=1
az=Fn36208(m,ay,l1,G)
a=m.M
if!(uint32(G)<uint32(az)){aA= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aA& -9
aB= *_i32(a,uint32(b)+12)
b=aB
goto i
}
r= -221
goto j
H:aC=m.G0
aD=m.G4
if aC-aD<65536{goto N
}
aE=m.G0
m.G0=aE-32
d=H
o:I=0
aF= *_i32(a,uint32(d))
switch aF-4{case 0:goto d
case 1:goto O
case 2:goto P
case 3,4:goto Q
default:g=I
}
h:k=g
p:aO=m.G0
m.G0=aO+32
if k!=0{i=k
goto e
}
goto I
N:base.Wasm_trap_unreachable()
for{}
d:aN= *_i32(a,uint32(d)+12)
d=aN
goto o
O:aI= *_i32(a,uint32(d)+16)
switch aI{case 0:goto R
default:goto d
case 3:goto S
}
P:aH= *_i32(a,uint32(d)+16)
if 15<aH{g=I
goto h
}
goto d
Q:p=d
T:aG= *_i32(a,uint32(p)+12)
J=Fn36192(m,aG,l1)
a=m.M
if J!=0{g=J
goto h
}
K= *_i32(a,uint32(p)+16)
if K!=0{p=K
goto T
}
k=0
goto p
S:P= *_i32(a,uint32(d)+20)
if P!=0{goto U
}
V:R= *_i32(a,uint32(d)+24)
if R==0{goto d
}
S=Fn36192(m,R,l1)
a=m.M
if S==0{goto d
}
g=S
goto h
R:L= *_i32(a,uint32(d)+4)
N=192
if L&N!=N{goto d
}
*_i32(a,uint32(d)+4)=L|8
aJ= *_i32(a,uint32(d)+12)
O=1
aK=Fn36208(m,aJ,l1,O)
a=m.M
if!(uint32(O)<uint32(aK)){aL= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aL& -9
aM= *_i32(a,uint32(d)+12)
d=aM
goto o
}
k= -221
goto p
U:Q=Fn36192(m,P,l1)
a=m.M
if Q!=0{g=Q
goto h
}
goto V
J:base.Wasm_trap_unreachable()
for{}
c:a0= *_i32(a,uint32(e)+12)
e=a0
goto m
K:aV= *_i32(a,uint32(e)+16)
switch aV{case 0:goto W
default:goto c
case 3:goto X
}
L:aU= *_i32(a,uint32(e)+16)
if 15<aU{h=U
goto g
}
goto c
M:q=e
Y:aT= *_i32(a,uint32(q)+12)
V=Fn36192(m,aT,l1)
a=m.M
if V!=0{h=V
goto g
}
W= *_i32(a,uint32(q)+16)
if W!=0{q=W
goto Y
}
l=0
goto n
X:aa= *_i32(a,uint32(e)+20)
if aa!=0{goto Z
}
q:ac= *_i32(a,uint32(e)+24)
if ac==0{goto c
}
ad=Fn36192(m,ac,l1)
a=m.M
if ad==0{goto c
}
h=ad
goto g
W:X= *_i32(a,uint32(e)+4)
Y=192
if X&Y!=Y{goto c
}
*_i32(a,uint32(e)+4)=X|8
aW= *_i32(a,uint32(e)+12)
Z=1
aX=Fn36208(m,aW,l1,Z)
a=m.M
if!(uint32(Z)<uint32(aX)){aY= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aY& -9
aZ= *_i32(a,uint32(e)+12)
e=aZ
goto m
}
l= -221
goto n
Z:ab=Fn36192(m,aa,l1)
a=m.M
if ab!=0{h=ab
goto g
}
goto q
goto q
}
func Fn36216(m*base.Module,l0 int32)int32{a:=m.M
var ag,ah,ai,b,r,aj,s,ak,al,am,an,c,t,ao,u,ap int32
var aq,G,ar,as,H,at,au,av,I,aw,ax,ay,J,az,aA,aB int32
var aC,v,K,g,l,aD,L,aE,aF,N,aG,aH,aI,aJ,d,w int32
var aK,x,aL,aM,O,aN,aO,P,aP,aQ,aR,Q,aS,aT,aU,R int32
var aV,aW,aX,aY,y,S,h,n,aZ,a0,T,a1,a2,a3,a4,e int32
var z,a5,A,a6,a7,U,a8,a9,V,ba,bb,bc,W,bd,be,bf int32
var X,bg,bh,bi,bj,B,Y,i,o,bk,bl,Z,bm,bn,bo,f int32
var C,bp,D,bq,br,aa,bs,bt,ab,bu,bv,bw,ac,bx,by,bz int32
var ad,bA,bB,bC,bD,E,ae,j,p,bE,bF,bG,bH,F,af,k int32
var q,bI int32
ag=m.G0
ah=m.G4
if ag-ah<65536{goto v
}
ai=m.G0
m.G0=ai-32
b=l0
r=0
k:aj= *_i32(a,uint32(b))
switch aj-4{case 0:goto w
case 1:goto x
case 2:goto y
case 3,4:goto z
default:k=r
case 6:goto A
}
a:q=k
f:bI=m.G0
m.G0=bI+32
return q
v:base.Wasm_trap_unreachable()
for{}
l:af=0
if F!=0{b=F
r=af
goto k
}
k=af
goto a
A:bH=int32(*_u8(a,uint32(b)+7))
k=bH&1
goto a
y:bG= *_i32(a,uint32(b)+12)
F=bG
goto l
x:aF= *_i32(a,uint32(b)+16)
if aF==0{goto B
}
T=1
a1= *_i32(a,uint32(b)+12)
a2=m.G0
a3=m.G4
if a2-a3<65536{goto C
}
a4=m.G0
m.G0=a4-32
e=a1
z=0
m:a5= *_i32(a,uint32(e))
switch a5-4{case 0:goto D
case 1:goto E
case 2:goto F
case 3,4:goto G
default:i=z
case 6:goto H
}
b:o=i
g:bk=m.G0
m.G0=bk+32
if o!=0{k=T
goto a
}
bl= *_i32(a,uint32(b)+16)
if bl!=3{goto I
}
Z= *_i32(a,uint32(b)+20)
if Z!=0{goto J
}
K:bF= *_i32(a,uint32(b)+24)
F=bF
goto l
w:aE= *_i32(a,uint32(b)+12)
b=aE
goto k
z:s=b
L:ak= *_i32(a,uint32(s)+12)
al=m.G0
am=m.G4
if al-am<65536{goto M
}
an=m.G0
m.G0=an-32
c=ak
t=0
n:ao= *_i32(a,uint32(c))
switch ao-4{case 0:goto N
case 1:goto O
case 2:goto P
case 3,4:goto Q
default:g=t
case 6:goto R
}
c:l=g
h:aD=m.G0
m.G0=aD+32
if l!=0{goto S
}
L= *_i32(a,uint32(s)+16)
if L!=0{s=L
goto L
}
q=0
goto f
M:base.Wasm_trap_unreachable()
for{}
o:K=0
if v!=0{c=v
t=K
goto n
}
g=K
goto c
R:aC=int32(*_u8(a,uint32(c)+7))
g=aC&1
goto c
P:aB= *_i32(a,uint32(c)+12)
v=aB
goto o
O:as= *_i32(a,uint32(c)+16)
if as==0{goto T
}
I=1
aw= *_i32(a,uint32(c)+12)
ax=Fn36216(m,aw)
a=m.M
if ax!=0{g=I
goto c
}
ay= *_i32(a,uint32(c)+16)
if ay!=3{goto U
}
J= *_i32(a,uint32(c)+20)
if J!=0{goto V
}
W:aA= *_i32(a,uint32(c)+24)
v=aA
goto o
N:ar= *_i32(a,uint32(c)+12)
c=ar
goto n
Q:u=c
X:ap= *_i32(a,uint32(u)+12)
aq=Fn36216(m,ap)
a=m.M
if aq!=0{goto Y
}
G= *_i32(a,uint32(u)+16)
if G!=0{u=G
goto X
}
l=0
goto h
Y:l=1
goto h
T:H= *_i32(a,uint32(c)+4)
if H&8!=0{g=t
goto c
}
*_i32(a,uint32(c)+4)=H|8
at= *_i32(a,uint32(c)+12)
au=Fn36216(m,at)
a=m.M
av= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=av& -9
l=au
goto h
U:l=0
goto h
V:az=Fn36216(m,J)
a=m.M
if az!=0{g=I
goto c
}
goto W
S:q=1
goto f
B:N= *_i32(a,uint32(b)+4)
if N&8!=0{k=r
goto a
}
*_i32(a,uint32(b)+4)=N|8
aG= *_i32(a,uint32(b)+12)
aH=m.G0
aI=m.G4
if aH-aI<65536{goto Z
}
aJ=m.G0
m.G0=aJ-32
d=aG
w=0
p:aK= *_i32(a,uint32(d))
switch aK-4{case 0:goto aa
case 1:goto ab
case 2:goto ac
case 3,4:goto ad
default:h=w
case 6:goto ae
}
d:n=h
i:aZ=m.G0
m.G0=aZ+32
a0= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=a0& -9
q=n
goto f
Z:base.Wasm_trap_unreachable()
for{}
q:S=0
if y!=0{d=y
w=S
goto p
}
h=S
goto d
ae:aY=int32(*_u8(a,uint32(d)+7))
h=aY&1
goto d
ac:aX= *_i32(a,uint32(d)+12)
y=aX
goto q
ab:aO= *_i32(a,uint32(d)+16)
if aO==0{goto af
}
Q=1
aS= *_i32(a,uint32(d)+12)
aT=Fn36216(m,aS)
a=m.M
if aT!=0{h=Q
goto d
}
aU= *_i32(a,uint32(d)+16)
if aU!=3{goto ag
}
R= *_i32(a,uint32(d)+20)
if R!=0{goto ah
}
ai:aW= *_i32(a,uint32(d)+24)
y=aW
goto q
aa:aN= *_i32(a,uint32(d)+12)
d=aN
goto p
ad:x=d
aj:aL= *_i32(a,uint32(x)+12)
aM=Fn36216(m,aL)
a=m.M
if aM!=0{goto ak
}
O= *_i32(a,uint32(x)+16)
if O!=0{x=O
goto aj
}
n=0
goto i
ak:n=1
goto i
af:P= *_i32(a,uint32(d)+4)
if P&8!=0{h=w
goto d
}
*_i32(a,uint32(d)+4)=P|8
aP= *_i32(a,uint32(d)+12)
aQ=Fn36216(m,aP)
a=m.M
aR= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aR& -9
n=aQ
goto i
ag:n=0
goto i
ah:aV=Fn36216(m,R)
a=m.M
if aV!=0{h=Q
goto d
}
goto ai
C:base.Wasm_trap_unreachable()
for{}
r:Y=0
if B!=0{e=B
z=Y
goto m
}
i=Y
goto b
H:bj=int32(*_u8(a,uint32(e)+7))
i=bj&1
goto b
F:bi= *_i32(a,uint32(e)+12)
B=bi
goto r
E:a9= *_i32(a,uint32(e)+16)
if a9==0{goto al
}
W=1
bd= *_i32(a,uint32(e)+12)
be=Fn36216(m,bd)
a=m.M
if be!=0{i=W
goto b
}
bf= *_i32(a,uint32(e)+16)
if bf!=3{goto am
}
X= *_i32(a,uint32(e)+20)
if X!=0{goto an
}
ao:bh= *_i32(a,uint32(e)+24)
B=bh
goto r
D:a8= *_i32(a,uint32(e)+12)
e=a8
goto m
G:A=e
ap:a6= *_i32(a,uint32(A)+12)
a7=Fn36216(m,a6)
a=m.M
if a7!=0{goto aq
}
U= *_i32(a,uint32(A)+16)
if U!=0{A=U
goto ap
}
o=0
goto g
aq:o=1
goto g
al:V= *_i32(a,uint32(e)+4)
if V&8!=0{i=z
goto b
}
*_i32(a,uint32(e)+4)=V|8
ba= *_i32(a,uint32(e)+12)
bb=Fn36216(m,ba)
a=m.M
bc= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bc& -9
o=bb
goto g
am:o=0
goto g
an:bg=Fn36216(m,X)
a=m.M
if bg!=0{i=W
goto b
}
goto ao
I:q=0
goto f
J:bm=m.G0
bn=m.G4
if bm-bn<65536{goto ar
}
bo=m.G0
m.G0=bo-32
f=Z
C=0
s:bp= *_i32(a,uint32(f))
switch bp-4{case 0:goto as
case 1:goto at
case 2:goto au
case 3,4:goto av
default:j=C
case 6:goto aw
}
e:p=j
j:bE=m.G0
m.G0=bE+32
if p!=0{k=T
goto a
}
goto K
ar:base.Wasm_trap_unreachable()
for{}
t:ae=0
if E!=0{f=E
C=ae
goto s
}
j=ae
goto e
aw:bD=int32(*_u8(a,uint32(f)+7))
j=bD&1
goto e
au:bC= *_i32(a,uint32(f)+12)
E=bC
goto t
at:bt= *_i32(a,uint32(f)+16)
if bt==0{goto ax
}
ac=1
bx= *_i32(a,uint32(f)+12)
by=Fn36216(m,bx)
a=m.M
if by!=0{j=ac
goto e
}
bz= *_i32(a,uint32(f)+16)
if bz!=3{goto ay
}
ad= *_i32(a,uint32(f)+20)
if ad!=0{goto az
}
u:bB= *_i32(a,uint32(f)+24)
E=bB
goto t
as:bs= *_i32(a,uint32(f)+12)
f=bs
goto s
av:D=f
aA:bq= *_i32(a,uint32(D)+12)
br=Fn36216(m,bq)
a=m.M
if br!=0{goto aB
}
aa= *_i32(a,uint32(D)+16)
if aa!=0{D=aa
goto aA
}
p=0
goto j
aB:p=1
goto j
ax:ab= *_i32(a,uint32(f)+4)
if ab&8!=0{j=C
goto e
}
*_i32(a,uint32(f)+4)=ab|8
bu= *_i32(a,uint32(f)+12)
bv=Fn36216(m,bu)
a=m.M
bw= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bw& -9
p=bv
goto j
ay:p=0
goto j
az:bA=Fn36216(m,ad)
a=m.M
if bA!=0{j=ac
goto e
}
goto u
goto u
}
func Fn36614(m*base.Module,l0 int32){a:=m.M
var h,i,j,b,k,l,c,n,o,p,q,r,s,t,u,v int32
var d,e,w,f,x,y,z,A,g,B int32
_=z
h=m.G0
i=m.G4
if h-i<65536{goto c
}
j=m.G0
b=j-16
m.G0=b
if l0==0{goto b
}
Fn36599(m,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=int32(*_u8(a,uint32(l0)+274))
if l==1{goto d
}
e:Fn36594(m,l0,1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0)+256)=1
b:m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
a:return
f:t=Fn36595(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto b
}
v= *_i32(a,uint32(l0)+248)
if v<=0{goto b
}
d=8
e=0
g: *_i32(a,uint32(b)+12)=l0
w= *_i32(a,uint32(l0)+244)
f=w+d
x= *_i32(a,uint32(f))
y= *_i32(a,uint32(f-8))
z=m.T0[y].(func(*base.Module,int32,int32,int32)int32)(m,1,b+12,x)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=e+1
B= *_i32(a,uint32(l0)+248)
if g<B{d=d+20
e=g
goto g
}
goto b
d:c=0
*_i32(a,uint32(l0)+808)=c
*_i32(a,uint32(l0)+820)=c
*_i64(a,uint32(l0)+800)=0
n=int32(*_u8(a,uint32(l0)+184))
if n==c{goto h
}
i: *_i32(a,uint32(l0)+256)=8
p= *_i32(a,uint32(l0)+676)
if p==6{goto j
}
k:q=Fn36597(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==2{goto f
}
goto e
h: *_i32(a,uint32(l0)+308)= -1
o=256
*_u16(a,uint32(l0)+684)=uint16(o)
goto i
j: *_i32(a,uint32(l0)+676)=5
goto k
}
func Fn36810(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,n,b,c,e,d,f,u,o,v,w,p,x,q,y,i int32
var j,k,r,s,t,g,h int32
l=0
if l2<=l{goto c
}
b=l0
c=l1
e=l2
d=l
d:f=int32(*_u8(a,uint32(b)))
switch f-142{case 0:goto e
case 1:goto f
default:}
if f==0{g=c
h=d
goto a
}
if base.I32_extend8_s(f)<0{goto g
}
i=f
j= -1
k=b+1
b: *_i32(a,uint32(c))=i
r=d+1
s=c+4
t=e+j
if 0<t{b=k
c=s
e=t
d=r
goto d
}
g=s
h=r
a: *_i32(a,uint32(g))=0
return h
c:n=0
*_i32(a,uint32(l1))=n
return n
f:if uint32(e)<3{g=c
h=d
goto a
}
w=int32(*_u8(a,uint32(b)+1))
p=w<<8|9371648
*_i32(a,uint32(c))=p
x=int32(*_u8(a,uint32(b)+2))
i=p|x
j= -3
k=b+3
goto b
e:if uint32(e)<3{g=c
h=d
goto a
}
u=int32(*_u8(a,uint32(b)+1))
o=u<<8|9306112
*_i32(a,uint32(c))=o
v=int32(*_u8(a,uint32(b)+2))
i=o|v
j= -3
k=b+3
goto b
g:if e==1{g=c
h=d
goto a
}
q=f<<8
*_i32(a,uint32(c))=q
y=int32(*_u8(a,uint32(b)+1))
i=q|y
j= -2
k=b+2
goto b
}
func Fn37654(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,h,q,f,r,i,j,b,s,t,c,k,l,d,u int32
var v,w,g int32
var e,n,x,y,z,A int64
o= *_i32(a,uint32(l0)+16)
if o!=23729{goto d
}
e: *_i32(a,uint32(l0)+16)=23729
h=11
if l2==0{g=h
goto b
}
q= *_i32(a,uint32(l2))
if 1<uint32(q){goto f
}
f= *_i32(a,uint32(l2)+8)
if 15<uint32(f){g=h
goto b
}
if uint32(f)<=15{goto g
}
i=0
h:if i==0{goto i
}
j= *_i32(a,uint32(l0))
if j==0{goto j
}
c=j
k=f
k:n=0
*_i64(a,uint32(c)+56)=n
*_i32(a,uint32(c)+48)=l2
l=0
*_i32(a,uint32(c)+52)=l
*_i64(a,uint32(c)+64)=n
*_i32(a,uint32(c)+72)=l
d=c+80
switch k-1{case 0:goto l
default:case 3:goto m
case 9:goto n
}
a:u= *_i32(a,uint32(l2)+32)
v=Fn37597(m,c,l1,u,23709,1)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
g=v
b:return g
d:Fn37545(m,l0,l1)
a=m.M
p=m.ExcPending
if p==0{goto e
}
c:return 0
f:return 8
g:r=int32(*_u8(a,uint32(f)+uint32(_consts[228])))
i=r
goto h
i:return 3
j:b=Fn37541(m,184,l1)
a=m.M
s=m.ExcPending
if s!=0{goto c
}
if b!=0{*_i32(a,uint32(l0)+40)=23730
*_i32(a,uint32(l0)+24)=23731
*_i32(a,uint32(l0)+20)=23732
*_i32(a,uint32(l0))=b
e=0
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+8)= -1
t= *_i32(a,uint32(l2)+8)
c=b
k=t
goto k
}
return 5
n: *_i64(a,uint32(d)+96)=0
x= *(*int64)(unsafe.Add(a,_consts[229]))
*_i64(a,uint32(d)+88)=x
y= *(*int64)(unsafe.Add(a,_consts[230]))
*_i64(a,uint32(d)+80)=y
z= *(*int64)(unsafe.Add(a,_consts[231]))
*_i64(a,uint32(d)+72)=z
A= *(*int64)(unsafe.Add(a,_consts[232]))
*_i64(a,uint32(d)+64)=A
goto a
m: *_i64(a,uint32(d)+64)=0
goto a
l: *_i32(a,uint32(d)+64)=0
goto a
}
func Fn37784(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,af,e,E,F,t,f,G,H,I,u,b,v,g,J,w int32
var K,L,k,l,N,O,ag,P,n,ah,c,h,Q,R,o,S int32
var x,ai,T,y,U,V,W,i,z,X,A,Y,B,p,Z,aa int32
var q,aj,d,j,ab,ac,r,ad,C,ak,ae,D int32
s=0
af= *(*int32)(unsafe.Add(a,_consts[137]))
if af== -1{goto i
}
j:e= *(*int32)(unsafe.Add(a,_consts[137]))
if e==0{i=s
goto d
}
E= *_i32(a,uint32(e))
if E==0{i=s
goto d
}
F=l1+1
t=e
f=E
G=s
k:if F==0{goto l
}
H=int32(*_u8(a,uint32(l0)))
if H==0{goto m
}
I=1
u=l0+I
b=f
v=F-I
g=H
n:J=int32(*_u8(a,uint32(b)))
if g!=J{k=b
l=g
goto a
}
if J==0{k=b
l=g
goto a
}
if v==0{k=b
l=g
goto a
}
w=1
K=b+w
L=int32(*_u8(a,uint32(u)))
if L!=0{u=u+w
b=K
v=v-w
g=L
goto n
}
k=K
l=0
a:N=k
O=l
o:ag=int32(*_u8(a,uint32(N)))
P=O-ag
p:if P==0{goto q
}
U=G+1
V=t+4
W= *_i32(a,uint32(V))
if W!=0{t=V
f=W
G=U
goto k
}
i=U
d:z=i<<2
X=z+8
A= *(*int32)(unsafe.Add(a,_consts[233]))
if A==e{goto r
}
B=Fn38022(m,X)
a=m.M
if B==0{goto e
}
if i==0{goto f
}
if z==0{goto f
}
base.MemoryCopy(m,B,e,z)
f:Fn38023(m,A)
a=m.M
p=B
s: *(*int32)(unsafe.Add(a,_consts[233]))=p
*(*int32)(unsafe.Add(a,_consts[137]))=p
Z=p+i<<2
*_i32(a,uint32(Z))=l0
*_i32(a,uint32(Z+4))=0
if l2!=0{goto t
}
u:return 0
i:Fn37764(m)
a=m.M
goto j
l:P=0
goto p
m:N=f
O=0
goto o
q: *_i32(a,uint32(t))=l0
n= *(*int32)(unsafe.Add(a,_consts[234]))
if n!=0{goto v
}
x=l2
w:if x==0{goto b
}
ai= *(*int32)(unsafe.Add(a,_consts[235]))
T=n<<2
y=Fn38025(m,ai,T+4)
a=m.M
if y==0{goto b
}
*(*int32)(unsafe.Add(a,_consts[235]))=y
*(*int32)(unsafe.Add(a,_consts[234]))=n+1
*_i32(a,uint32(y+T))=x
b:return 0
v:ah= *(*int32)(unsafe.Add(a,_consts[235]))
c=l2
h=ah
Q=n
x:R= *_i32(a,uint32(h))
if f==R{goto y
}
if R!=0{o=c
goto g
}
if c==0{o=c
goto g
}
*_i32(a,uint32(h))=c
o=0
g:S=Q-1
if S!=0{c=o
h=h+4
Q=S
goto x
}
x=o
goto w
y: *_i32(a,uint32(h))=c
Fn38023(m,f)
a=m.M
goto b
e:Fn38023(m,l2)
a=m.M
return-1
r:Y=Fn38025(m,A,X)
a=m.M
if Y!=0{p=Y
goto s
}
goto e
t:aa=0
q= *(*int32)(unsafe.Add(a,_consts[234]))
if q!=0{goto z
}
C=l2
A:if C==0{goto c
}
ak= *(*int32)(unsafe.Add(a,_consts[235]))
ae=q<<2
D=Fn38025(m,ak,ae+4)
a=m.M
if D==0{goto c
}
*(*int32)(unsafe.Add(a,_consts[235]))=D
*(*int32)(unsafe.Add(a,_consts[234]))=q+1
*_i32(a,uint32(D+ae))=C
c:goto u
z:aj= *(*int32)(unsafe.Add(a,_consts[235]))
d=l2
j=aj
ab=q
B:ac= *_i32(a,uint32(j))
if aa==ac{goto C
}
if ac!=0{r=d
goto h
}
if d==0{r=d
goto h
}
*_i32(a,uint32(j))=d
r=0
h:ad=ab-1
if ad!=0{d=r
j=j+4
ab=ad
goto B
}
C=r
goto A
C: *_i32(a,uint32(j))=d
Fn38023(m,aa)
a=m.M
goto c
}
func Fn37910(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o int32
b=int32(*_u8(a,uint32(l0)))
switch b-97{case 0:goto b
case 1:goto c
case 2:goto d
case 3:goto e
default:case 6:goto f
case 11:goto g
case 15:goto h
case 18:goto i
case 20:goto j
case 23:goto k
}
a:return 0
k:o=Fn37990(m,l0,26958050)
a=m.M
if o!=0{goto a
}
return 12
j:n=Fn37990(m,l0,26958044)
a=m.M
if n!=0{goto a
}
return 11
i:l=Fn37990(m,l0,26958038)
a=m.M
if l!=0{goto a
}
return 10
h:j=Fn37990(m,l0,26958026)
a=m.M
if j==0{goto l
}
k=Fn37990(m,l0,26958032)
a=m.M
if k!=0{goto a
}
return 9
g:i=Fn37990(m,l0,26958020)
a=m.M
if i!=0{goto a
}
return 7
f:h=Fn37990(m,l0,26958014)
a=m.M
if h!=0{goto a
}
return 6
e:g=Fn37990(m,l0,26958008)
a=m.M
if g!=0{goto a
}
return 5
d:f=Fn37990(m,l0,26958002)
a=m.M
if f!=0{goto a
}
return 4
c:e=Fn37990(m,l0,26957996)
a=m.M
if e!=0{goto a
}
return 3
b:c=Fn37990(m,l0,26957984)
a=m.M
if c==0{goto m
}
d=Fn37990(m,l0,26957990)
a=m.M
if d!=0{goto a
}
return 2
m:return 1
l:return 8
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
