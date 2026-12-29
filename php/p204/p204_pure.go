//go:build !arm64 && !amd64

package p204
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p203"
"unsafe"
)
func Fn679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var i,a,c,y,g,z,A,j,B,k,C,h,l,D,n,E int32
var o,F,p,G,d,e,q,r,H,s,t,u,I,v,w,f int32
var x int32
if l4!=0{goto d
}
p=l0-1
G=int32(*(*uint8)(unsafe.Add(b,uint32(p))))
d=p
e=G
b:if l1==2{goto e
}
t=1
switch e-10{case 0:goto f
case 1,2,3:f=t
goto a
default:}
if uint32(e-8232)<2{goto g
}
if e==133{goto h
}
return 0
d:i=l0
i:a=i-1
c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if c&192==128{i=a
goto i
}
if uint32(c)<192{d=a
e=c
goto b
}
y=int32(*(*uint8)(unsafe.Add(b,uint32(a+1))))
g=y&63
if c&32==0{goto j
}
if c&16==0{goto k
}
if c&8==0{goto l
}
k=4
C=int32(*(*uint8)(unsafe.Add(b,uint32(a+k))))
h=63
l=C&h
D=int32(*(*uint8)(unsafe.Add(b,uint32(a+3))))
n=D&h
E=int32(*(*uint8)(unsafe.Add(b,uint32(a+2))))
o=E&h
if c&k==0{goto m
}
F=int32(*(*uint8)(unsafe.Add(b,uint32(a+5))))
d=a
e=F&63|(c<<30&1073741824|g<<24|o<<18|n<<12|l<<6)
goto b
j:d=a
e=c<<6&1984|g
goto b
k:z=int32(*(*uint8)(unsafe.Add(b,uint32(a+2))))
d=a
e=z&63|(c<<12&61440|g<<6)
goto b
l:A=int32(*(*uint8)(unsafe.Add(b,uint32(a+3))))
j=63
B=int32(*(*uint8)(unsafe.Add(b,uint32(a+2))))
d=a
e=A&j|(c<<18&1835008|g<<12|B&j<<6)
goto b
m:d=a
e=c<<24&50331648|g<<18|o<<12|n<<6|l
goto b
c:return x
a: *(*int32)(unsafe.Add(b,uint32(l3)))=f
x=1
goto c
e:q=1
switch e-10{case 0:default:x=0
goto c
case 3:f=q
goto a
}
if uint32(d)<=uint32(l2){f=q
goto a
}
r=1
H=int32(*(*uint8)(unsafe.Add(b,uint32(d-r))))
if H==13{goto n
}
s=r
o:f=s
goto a
n:s=2
goto o
g:f=3
goto a
h:if l4!=0{goto p
}
w=1
q:f=w
goto a
f:if uint32(d)<=uint32(l2){f=t
goto a
}
u=1
I=int32(*(*uint8)(unsafe.Add(b,uint32(d-u))))
if I==13{goto r
}
v=u
s:f=v
goto a
r:v=2
goto s
p:w=2
goto q
}
func Fn1087(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var k,b,u,v,w,l,x,y,n,o,e,Z,z,A,g,B int32
var C,D,E,f,aa,ab,ac,ad,ae,af,ag,ah,ai,F,G,H int32
var I,aj,J,ak,al,c,am,h,K,an,ao,p,L,N,q,r int32
var ap,O,i,P,Q,R,aq,S,T,U,ar,as,at,au,V,W int32
var av,X,aw,ax,d,ay,j,Y,az,aA,s,t int32
k=0
b= *_i32(a,uint32(l1)+8)
if b==k{goto c
}
u= *_i32(a,uint32(l2))
if u==0{goto d
}
v=2
w=l5&v
if w!=0{goto e
}
l=l5&1
f:if l!=0{goto g
}
x=0
h:y=u
n=1
o=k
i:e=Fn11122(m,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
z= *_i32(a,uint32(e)+16)
if z!=0{goto j
}
q=n
r=o
k:Fn11124(m,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
O= *_i32(a,uint32(l2))
if O!=0{y=O
n=q
o=r
goto i
}
i=q
P=r
Q=w
l:if Q!=0{goto m
}
R=1
if l5&R==0{t=i
goto b
}
aq=int32(*_u8(a,uint32(b)+65))
if aq&4!=0{t=i
goto b
}
S=R
T=2
n:U=i
o:ar=Fn15058(m,b,S)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=int32(*_u8(a,uint32(b)+65))
au=at|4
*_u8(a,uint32(b)+65)=uint8(au)
V= *_i32(a,uint32(b)+60)
W= *_i32(a,uint32(b)+20)
if uint32(W)<uint32(V){goto p
}
s=U
q:if ar==T{U=s
goto o
}
t=s
b:if l4!=0{goto r
}
s:return t
c:return 0
d:i=1
P=k
Q=l5&2
goto l
e:l=v
goto f
g:x=4
goto h
a:return 0
j:A=z
g=0
B=n
C=o
t:D=A-g
E= *_i32(a,uint32(b)+56)
if uint32(D)<uint32(E){goto u
}
f=E
v:if f!=0{goto w
}
x: *_i32(a,uint32(b)+4)=f
ac=int32(*_u8(a,uint32(b)+65))
ad=ac&251|x
*_u8(a,uint32(b)+65)=uint8(ad)
ae=Fn15058(m,b,l)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if 3<=uint32(ae-1){goto y
}
ah= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0
ai= *_i32(a,uint32(b)+48)
*_i32(a,uint32(b))=ai
F=f-ah
G=F+g
H= *_i32(a,uint32(b)+60)
I= *_i32(a,uint32(b)+20)
if uint32(I)<uint32(H){goto z
}
p=B
A:L=F+C
N= *_i32(a,uint32(e)+16)
if uint32(G)<uint32(N){A=N
g=G
B=p
C=L
goto t
}
q=p
r=L
goto k
u:f=D
goto v
w:aa= *_i32(a,uint32(b))
ab= *_i32(a,uint32(e)+12)
base.MemoryCopy(m,aa,ab+g,f)
goto x
y:Fn11124(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return 0
z:aj= *_i32(a,uint32(b)+52)
J=H-I
ak=Fn11472(m,aj,J)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=Fn11121(m,l0,ak,J,1,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
h= *_i32(a,uint32(l3)+4)
if c!=h{goto B
}
C:an= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+20)=an
ao= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=ao
p=2
goto A
B: *_i32(a,uint32(c))=0
*_i32(a,uint32(c)+4)=h
if h!=0{goto D
}
K=l3
E: *_i32(a,uint32(K))=c
*_i32(a,uint32(c)+8)=l3
*_i32(a,uint32(l3)+4)=c
goto C
D:K=h
goto E
m:S=2
T=3
goto n
p:av= *_i32(a,uint32(b)+52)
X=V-W
aw=Fn11472(m,av,X)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d=Fn11121(m,l0,aw,X,1,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
j= *_i32(a,uint32(l3)+4)
if d!=j{goto F
}
G:az= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+20)=az
aA= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+16)=aA
s=2
goto q
F: *_i32(a,uint32(d))=0
*_i32(a,uint32(d)+4)=j
if j!=0{goto H
}
Y=l3
I: *_i32(a,uint32(Y))=d
*_i32(a,uint32(d)+8)=l3
*_i32(a,uint32(l3)+4)=d
goto G
H:Y=j
goto I
r: *_i32(a,uint32(l4))=P
goto s
}
func Fn1242(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,b,c,l,u,v,f,g,d,n,w,x,y,z,A,B int32
var h,C,D,E,F,o,G,H,I,J,K,i,L,N,O,P int32
var Q,R,S,T,U,V,W,j,X,Y,Z,aa,p,ab,ac,ad int32
var ae,af,k,ag,ah,ai,aj,ak,al,am,an,e,q,ao,r,ap int32
var s int32
var aq,ar,as,at int64
_,_,_,_,_,_=z,E,O,U,Z,am
t=m.G0
b=t-32
m.G0=b
c= *_i32(a,uint32(l0))
l=20
*_i32(a,uint32(b)+16)=l1+l
u= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(b)+20)=u
*_i32(a,uint32(b)+24)=l2+l
v= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+28)=v
aq= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=aq
ar= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=ar
f=b+8
g=m.G0
d=g+ -64
m.G0=d
n=1
if l3==n{goto d
}
at= *_i64(a,uint32(f))
*_i64(a,uint32(d)+56)=at
U=Fn1291(m,c,g+-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(c)+8)
j= *_i32(a,uint32(f)+4)
*_i32(a,uint32(d)+48)=j
Fn11224(m,W,9723866,g+-16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(c)+8)
Z=Fn11223(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p= -1
ab= *_i32(a,uint32(c)+8)
ac= *_i32(a,uint32(f))
ad=Fn11217(m,ab,ac,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if uint32(ad)<uint32(j){e=p
goto b
}
af= *_i32(a,uint32(c)+8)
k= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+32)=k
Fn11224(m,af,9723866,g+-32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(c)+8)
ai= *_i32(a,uint32(b))
aj=Fn11217(m,ah,ai,k)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if uint32(aj)<uint32(k){e=p
goto b
}
e:al= *_i32(a,uint32(c)+8)
am=Fn11223(m,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=0
b:m.G0=d- -64
switch e+1{case 0:goto f
case 1:s=e
goto g
case 2:goto c
default:}
r=0
Fn10898(m,r,2,8882319,r)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:s= -1
g:m.G0=b+32
return s
d:as= *_i64(a,uint32(f))
*_i64(a,uint32(d)+24)=as
w=Fn1290(m,c,g+-40)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w!=0{e=n
goto b
}
y= *_i32(a,uint32(c)+8)
z=Fn11225(m,y,0,2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(c)+8)
h= *_i32(a,uint32(f)+4)
*_i32(a,uint32(d)+16)=h
Fn11224(m,B,9723866,g+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(c)+8)
E=Fn11223(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
o= -1
G= *_i32(a,uint32(c)+8)
H= *_i32(a,uint32(f))
I=Fn11217(m,G,H,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if uint32(I)<uint32(h){e=o
goto b
}
K= *_i32(a,uint32(c)+8)
i= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d))=i
Fn11224(m,K,9723866,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c)+8)
O=Fn11223(m,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(c)+8)
R= *_i32(a,uint32(b))
S=Fn11217(m,Q,R,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if uint32(i)<=uint32(S){goto e
}
e=o
goto b
a:return 0
f:q=0
Fn10898(m,q,2,8950190,q)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
goto c
}
func Fn1404(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,ao,b,ap,aq,ar,as,at,w,K,au,av,aw,i,ax,e int32
var L,j,ay,x,N,y,z,az,aA,O,aB,P,Q,R,S,T int32
var U,k,aC,A,V,B,C,aD,aE,W,aF,X,Y,Z,aa,ab int32
var ac,l,n,t,aG,u,aH,aI,aJ,D,v,aK,aL,ad,f,aM int32
var o,p,E,ae,q,r,F,af,ag,G,H,aN,s,ah,aO,aP int32
var c,ai,aj,ak,al,aQ,aR,g,am,I,aS,an,aT,aU,aV,aW int32
var J,aX,aY,aZ,a0,a1,a2,h int32
d=0
ao=m.G0
b=ao-32
m.G0=b
ap= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
aq=Fn11538(m,ap,8696614,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq== -1{goto c
}
as= *_i32(a,uint32(b)+28)
if as==0{goto i
}
w= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(w-16))
if K==0{goto j
}
i= *_i32(a,uint32(K))
ax=m.G0
e=ax-32
m.G0=e
if i==0{c=d
goto b
}
L= *_i32(a,uint32(i)+12)
if L==0{c=d
goto b
}
j=L
k:ay= *_i32(a,uint32(j)+4)
if ay==1{goto l
}
m:T= *_i32(a,uint32(j)+24)
if T!=0{j=T
goto k
}
c=d
b:m.G0=e+32
ai= *_i32(a,uint32(w-12))
if ai!=0{goto n
}
o:ak=10401464
p:al= *_i32(a,uint32(b)+24)
aQ=int32(*_u8(a,uint32(ak)+4))
aR=m.G0
g=aR-16
m.G0=g
am=0
*_i32(a,uint32(g)+12)=am
I= -1
if al==am{h=I
goto d
}
if i==0{h=I
goto d
}
Fn15344(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if c!=0{goto q
}
an=9259183
r:aT=Fn15123(m,an,1,g+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{h=I
goto d
}
aV= *_i32(a,uint32(g)+12)
aW= *_i32(a,uint32(i)+36)
J=Fn15558(m,al,aV,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if J==0{goto s
}
Fn15660(m,J,i,0,aQ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn15550(m,J)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
h=a1
d:m.G0=g+16
if h== -1{goto t
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(h)
c:m.G0=b+32
return
a:return
i:Fn11516(m,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto c
j:au= *_i32(a,uint32(w)+16)
av= *_i32(a,uint32(au)+4)
*_i32(a,uint32(b))=av
Fn13876(m,0,9202913,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
u:U= *_i32(a,uint32(j)+12)
if U==0{c=d
goto b
}
k=U
v:aC= *_i32(a,uint32(k)+4)
if aC==1{goto w
}
x:ab= *_i32(a,uint32(k)+24)
if ab!=0{k=ab
goto v
}
c=d
goto b
l:x= *_i32(a,uint32(j)+8)
N=8792282
if x!=N{goto y
}
z:R=0
A:S=R
B:if S==0{goto u
}
goto m
y:if x==0{goto C
}
y=x
z=N
D:az=int32(*_u8(a,uint32(y)))
aA=int32(*_u8(a,uint32(az)+uint32(_consts[0])))
O=int32(*_u8(a,uint32(z)))
aB=int32(*_u8(a,uint32(O)+uint32(_consts[0])))
P=aA-aB
if P!=0{R=P
goto A
}
Q=1
if O!=0{y=y+Q
z=z+Q
goto D
}
goto z
C:S= -1
goto B
E:ac= *_i32(a,uint32(k)+12)
if ac==0{c=d
goto b
}
l=ac
F:n=e+12
t=0
aG=m.G0
u=aG-16
m.G0=u
aH= *_i32(a,uint32(l)+4)
if aH!=1{s=t
goto e
}
aI= *_i32(a,uint32(l)+8)
aJ=Fn15584(m,aI,9141379)
a=m.M
if aJ!=0{s=t
goto e
}
D=Fn15657(m,l,u+12)
a=m.M
if D==0{s=t
goto e
}
v= *_i32(a,uint32(D)+12)
if v==0{goto f
}
aK= *_i32(a,uint32(v)+4)
if aK!=3{goto f
}
aL= *_i32(a,uint32(v)+24)
if aL!=0{goto f
}
ad= *_i32(a,uint32(v)+40)
if ad!=0{f=ad
goto G
}
f:f=9844351
G:aM= *_i32(a,uint32(u)+12)
if aM==0{goto H
}
aN=Fn15655(m,f,e+20)
a=m.M
if aN==0{s=t
goto e
}
I: *_i32(a,uint32(n)+4)=f
*_i32(a,uint32(n))=D
s=1
e:m.G0=u+16
if s==0{goto J
}
aO= *_i32(a,uint32(e)+16)
aP= *_i32(a,uint32(e)+20)
c=aO+aP
goto b
w:A= *_i32(a,uint32(k)+8)
V=9090332
if A!=V{goto K
}
L:Z=0
M:aa=Z
N:if aa==0{goto E
}
goto x
K:if A==0{goto O
}
B=A
C=V
P:aD=int32(*_u8(a,uint32(B)))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[0])))
W=int32(*_u8(a,uint32(C)))
aF=int32(*_u8(a,uint32(W)+uint32(_consts[0])))
X=aE-aF
if X!=0{Z=X
goto M
}
Y=1
if W!=0{B=B+Y
C=C+Y
goto P
}
goto L
O:aa= -1
goto N
H:o=Fn37997(m,f)
a=m.M
if o==0{goto Q
}
p=0
R:E=int32(*_u8(a,uint32(p+f)))
if E!=32{goto S
}
T:ae=p+1
if o!=ae{p=ae
goto R
}
q=o
g:r=o
U:F=int32(*_u8(a,uint32(r+(f-1))))
if F!=32{goto V
}
W:af=r-1
if af!=0{r=af
goto U
}
ag=q
X:G=ag
H=0
h: *_i32(a,uint32(n)+16)=o
*_i32(a,uint32(n)+12)=H
*_i32(a,uint32(n)+8)=G
goto I
Q:ag=0
goto X
S:if E==11{q=p
goto g
}
if uint32((E-14)&255)<251{q=p
goto g
}
goto T
V:if F==11{G=q
H=r
goto h
}
if uint32((F-14)&255)<251{G=q
H=r
goto h
}
goto W
J:ah= *_i32(a,uint32(l)+24)
if ah!=0{l=ah
goto F
}
c=d
goto b
n:aj= *_i32(a,uint32(ai)+4)
if aj!=0{ak=aj
goto p
}
goto o
q:an=c
goto r
s:aY= *_i32(a,uint32(g)+12)
Fn15129(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
h=0
goto d
t: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn1417(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,W,c,A,X,n,Y,o,B,p,Z,C,aa,D,s,E int32
var t,b,ab,u,ac,ad,ae,g,F,af,G,ag,ah,H,ai,h int32
var i,I,aj,J,ak,al,K,am,e,v,L,w,an,x,ao,ap int32
var N,aq,O,P,Q,ar,as,at,R,y,q,au,d,f,av,aw int32
var ax,k,ay,az,j,aA,S,T,U,V,aB,aC,l,z int32
_,_,_=ad,ao,as
r=0
W=m.G0
c=W-16
m.G0=c
if l0==r{n=r
goto f
}
A= *_i32(a,uint32(l0))
if A==0{n=r
goto f
}
X= *_i32(a,uint32(A))
n=X
f:if n==0{goto i
}
o= *_i32(a,uint32(n)+32)
if o==0{goto d
}
if o==0{goto j
}
B= *_i32(a,uint32(o)+12)
if B!=0{goto k
}
l:aa= *_i32(a,uint32(o)+44)
D=aa
m:s=D
n:if s==0{goto d
}
*_i64(a,uint32(c)+8)=0
E= *_i32(a,uint32(s)+12)
if E==0{goto d
}
t=E
o:b=Fn15549(m,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if b!=0{goto p
}
q:R= *_i32(a,uint32(t)+24)
if R!=0{t=R
goto o
}
y= *_i32(a,uint32(c)+8)
if y==0{goto d
}
q=0
au= *_i32(a,uint32(y)+16)
*_u8(a,uint32(y+au)+20)=uint8(q)
d= *_i32(a,uint32(c)+8)
if d==q{l=q
goto e
}
f= *_i32(a,uint32(d)+16)
av= *_i32(a,uint32(c)+12)
if uint32(av)<=uint32(f){goto r
}
aw=int32(*_u8(a,uint32(d)+4))
if aw&64!=0{goto g
}
ax= *_i32(a,uint32(d))
if ax!=1{goto g
}
k=Fn11467(m,d,1,f,24)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+16)=f
az= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=az& -513
l=k
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
z=q
h:m.G0=c+16
return z
i:Fn1428(m,11,1)
a=m.M
Y=m.ExcPending
if Y==0{z= -1
goto h
}
a:return 0
d: *_i32(a,uint32(l1)+8)=1
z=0
goto h
j:s=0
goto n
k:p=B
s:Z= *_i32(a,uint32(p)+4)
if Z==14{D=p
goto m
}
C= *_i32(a,uint32(p)+24)
if C!=0{p=C
goto s
}
goto l
p:u=0
Fn15683(m,b,u,t,u,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn15551(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g=0
if b==g{h=g
goto b
}
F= *_i32(a,uint32(b)+16)
if F==0{h=g
goto b
}
af= *_i32(a,uint32(b)+12)
if af!=0{goto t
}
ah= *_i32(a,uint32(b)+28)
if ah!=0{h=g
goto b
}
H=F
u:ai=Fn15077(m,H)
a=m.M
h=ai
b:i=0
if b==i{e=i
goto c
}
I= *_i32(a,uint32(b)+16)
if I==0{e=i
goto c
}
aj= *_i32(a,uint32(b)+12)
if aj!=0{goto v
}
al= *_i32(a,uint32(b)+28)
if al!=0{e=i
goto c
}
K=I
w:am=Fn15080(m,K)
a=m.M
e=am
c:v= *_i32(a,uint32(c)+8)
if v!=0{goto x
}
x=e
y:ao=Fn13743(m,c+8,x,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
N= *_i32(a,uint32(c)+8)
aq= *_i32(a,uint32(N)+16)
O=x
P=N
Q=aq
z:if e!=0{goto A
}
B:ar= *_i32(a,uint32(c)+8)
*_i32(a,uint32(ar)+16)=O
as=Fn15550(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto q
t:G= *_i32(a,uint32(b)+20)
if G==0{h=g
goto b
}
ag= *_i32(a,uint32(b)+28)
if ag!=0{h=g
goto b
}
H=G
goto u
v:J= *_i32(a,uint32(b)+20)
if J==0{e=i
goto c
}
ak= *_i32(a,uint32(b)+28)
if ak!=0{e=i
goto c
}
K=J
goto w
x:L= *_i32(a,uint32(v)+16)
w=L+e
an= *_i32(a,uint32(c)+12)
if uint32(w)<uint32(an){O=w
P=v
Q=L
goto z
}
x=w
goto y
A:base.MemoryCopy(m,P+Q+20,h,e)
goto B
r:l=d
goto e
g:j=Fn11462(m,(f+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(j)+16)=f
*_i64(a,uint32(j))=94489280513
*_i64(a,uint32(j)+8)=0
S= *_i32(a,uint32(d)+16)
if uint32(f)<uint32(S){goto C
}
T=S
D:U=T+1
if U!=0{goto E
}
F:aB=int32(*_u8(a,uint32(d)+4))
if aB&64!=0{l=j
goto e
}
aC= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aC-1
l=j
goto e
C:T=f
goto D
E:V=20
base.MemoryCopy(m,j+V,d+V,U)
goto F
}
func Fn1804(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,J,b,v,K,i,L,o,p,N,j,e,O,q,k,w int32
var r,P,s,Q,R,x,S,y,z,A,B,t,C,l,u,T int32
var c,d,U,V,W,g,X,Y,h,Z,D,E,F,G,aa,ab int32
var ac,f,ad,H,I int32
_=Q
n=0
J=m.G0
b=J-16
m.G0=b
if l0==n{i=n
goto c
}
v= *_i32(a,uint32(l0))
if v==0{i=n
goto c
}
K= *_i32(a,uint32(v))
i=K
c:if i==0{goto e
}
*_i64(a,uint32(b)+8)=0
o=i
f:p= *_i32(a,uint32(o)+28)
if p!=0{goto g
}
h:j=o
e=0
i:O= *_i32(a,uint32(j)+4)
if uint32(O-3)<=1{goto j
}
l=e
k:if l!=0{goto l
}
ac= *(*int32)(unsafe.Add(a,_consts[1]))
f=ac
a: *_i32(a,uint32(l1))=f
ad= *_i32(a,uint32(f)+4)
if ad&64!=0{goto m
}
H=262
n: *_i32(a,uint32(l1)+8)=H
I=0
o:m.G0=b+16
return I
e:Fn1428(m,11,1)
a=m.M
L=m.ExcPending
if L==0{I= -1
goto o
}
b:return 0
g:N= *_i32(a,uint32(p)+4)
if uint32(N-3)<2{o=p
goto f
}
goto h
j:q= *_i32(a,uint32(j)+40)
if q!=0{goto p
}
t=e
q:C= *_i32(a,uint32(j)+24)
if C!=0{j=C
e=t
goto i
}
l=t
goto k
p:k=Fn37997(m,q)
a=m.M
if e!=0{goto r
}
s=k
s:Q=Fn13743(m,b+8,s,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
x= *_i32(a,uint32(b)+8)
S= *_i32(a,uint32(x)+16)
y=x
z=s
A=S
t:if k!=0{goto u
}
v:B= *_i32(a,uint32(b)+8)
*_i32(a,uint32(B)+16)=z
t=B
goto q
r:w= *_i32(a,uint32(e)+16)
r=w+k
P= *_i32(a,uint32(b)+12)
if uint32(r)<uint32(P){y=e
z=r
A=w
goto t
}
s=r
goto s
u:base.MemoryCopy(m,y+A+20,q,k)
goto v
l:u=0
T= *_i32(a,uint32(l)+16)
*_u8(a,uint32(l+T)+20)=uint8(u)
c= *_i32(a,uint32(b)+8)
if c==u{f=u
goto a
}
d= *_i32(a,uint32(c)+16)
U= *_i32(a,uint32(b)+12)
if uint32(U)<=uint32(d){goto w
}
V=int32(*_u8(a,uint32(c)+4))
if V&64!=0{goto d
}
W= *_i32(a,uint32(c))
if W!=1{goto d
}
g=Fn11467(m,c,1,d,24)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=d
Y= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=Y& -513
*_i32(a,uint32(b)+12)=d
f=g
goto a
w:f=c
goto a
d:h=Fn11462(m,(d+28)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i32(a,uint32(h)+16)=d
*_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
D= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(D){goto x
}
E=D
y:F=E+1
if F!=0{goto z
}
A:aa=int32(*_u8(a,uint32(c)+4))
if aa&64==0{goto B
}
C: *_i32(a,uint32(b)+12)=d
f=h
goto a
x:E=d
goto y
z:G=20
base.MemoryCopy(m,h+G,c+G,F)
goto A
B:ab= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ab-1
goto C
m:H=6
goto n
}
func Fn2086(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,i,j,k,l,n,o,f,p,q,r,s,t,u int64
var g int64
var v,b,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,h,N,O,P int32
_,_,_,_,_,_,_=x,y,A,B,C,E,F
c=0
v=m.G0
b=v+ -64
m.G0=b
w=27975224
d= *(*int64)(unsafe.Add(a,_consts[2]))
*(*int64)(unsafe.Add(a,_consts[2]))=c
x=27975232
e= *(*int64)(unsafe.Add(a,_consts[3]))
*(*int64)(unsafe.Add(a,_consts[3]))=c
y=27975240
z= *(*int32)(unsafe.Add(a,_consts[4]))
*(*int32)(unsafe.Add(a,_consts[4]))=0
A=27975200
i= *(*int64)(unsafe.Add(a,_consts[5]))
*(*int64)(unsafe.Add(a,_consts[5]))=c
B=27975208
j= *(*int64)(unsafe.Add(a,_consts[6]))
*(*int64)(unsafe.Add(a,_consts[6]))=c
C=27975216
k= *(*int64)(unsafe.Add(a,_consts[7]))
*(*int64)(unsafe.Add(a,_consts[7]))=c
D=27975176
l= *(*int64)(unsafe.Add(a,_consts[8]))
*(*int64)(unsafe.Add(a,_consts[8]))=c
E=27975184
n= *(*int64)(unsafe.Add(a,_consts[9]))
*(*int64)(unsafe.Add(a,_consts[9]))=c
F=27975192
o= *(*int64)(unsafe.Add(a,_consts[10]))
*(*int64)(unsafe.Add(a,_consts[10]))=c
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=o
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=l
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=D
*_i32(a,uint32(b)+4)=w
H=Fn11538(m,G,9600970,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto c
}
d:m.G0=b- -64
return
a:return
c:f=32
J= *_i32(a,uint32(l0)+16)
Fn1922(m,J-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(L-8))
N= *(*int32)(unsafe.Add(a,_consts[8]))
if N!=0{goto e
}
Fn1936(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:p= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[7]))=p
q= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[6]))=q
r= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[5]))=r
s= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[10]))=s
t= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[9]))=t
u= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[8]))=u
*(*int32)(unsafe.Add(a,_consts[4]))=z
g=32
*(*int64)(unsafe.Add(a,_consts[2]))=base.I64_extend_i32_u(base.I32_wrap_i64(d))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(d)>>(uint(f)%64))))<<(uint(g)%64)
*(*int64)(unsafe.Add(a,_consts[3]))=base.I64_extend_i32_u(base.I32_wrap_i64(e))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(e)>>(uint(f)%64))))<<(uint(g)%64)
goto d
e:Fn1935(m,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
goto b
}
func Fn2240(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,d,c,v,w,x,l,y,z,n,A,o,B,C,D,E int32
var b,p,F,G,q,r,H,h,I,J,s,K,L,N,O,e int32
var P,Q,j,R,S,k,T,f,g,U,t,V int32
var u,W int64
i=0
d=m.G0
c=d+ -64
m.G0=c
*_i32(a,uint32(c)+56)=i
*_i64(a,uint32(c)+48)=0
*_i32(a,uint32(c)+44)=i
v= *_i32(a,uint32(l0)+28)
w=int32(*_u8(a,uint32(l0)+24))
x= *(*int32)(unsafe.Add(a,_consts[11]))
*_i32(a,uint32(c)+20)=x
*_i32(a,uint32(d+-32))=d+ -20
*_i32(a,uint32(c)+16)=d+ -4
*_i32(a,uint32(c)+24)=d+ -8
*_i32(a,uint32(c)+28)=d+ -16
if w==8{goto g
}
l=i
h:y=Fn11539(m,v,l,9600435,d+-48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
n= *_i32(a,uint32(l0)+28)
if n!=4{goto i
}
j:o=0
Fn10898(m,o,8192,9554683,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[12]))
if C!=0{goto b
}
d:D= *_i32(a,uint32(c)+60)
E= *_i32(a,uint32(D))
b= *_i32(a,uint32(E-8))
if b==0{goto k
}
if b==0{goto l
}
G= *_i32(a,uint32(b)+40)
q=G
m:u= *_i64(a,uint32(c)+48)
if u!=0{goto n
}
o:r= *_i32(a,uint32(c)+56)
H= *_i32(a,uint32(r)+16)
h=0
if b==h{e=h
goto c
}
I=Fn2276(m,b,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{e=h
goto c
}
s=0
K=Fn2275(m,b,s,s,r+20,H)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{e=h
goto c
}
N=Fn2277(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
e=N
c:W= *_i64(a,uint32(c)+48)
if W!=0{goto p
}
q:if e==0{goto r
}
f=Fn37997(m,e)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
t=g+20
if f!=0{goto s
}
t: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
V=0
*_u8(a,uint32(f+t))=uint8(V)
b:m.G0=c- -64
return
g:l=l0+16
goto h
a:return
i:if n!=3{goto d
}
A=int32(*_u8(a,uint32(l0)+24))
if A!=8{goto d
}
goto j
k:p=0
Fn13876(m,p,8521324,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
l:q= -1
goto m
n:if b==0{goto u
}
*_i32(a,uint32(b)+40)=base.I32_wrap_i64(u)
u:goto o
p:if b==0{goto v
}
*_i32(a,uint32(b)+40)=q
v:goto q
r:if b==0{goto w
}
P=int32(*_u8(a,uint32(b)+44))
if P&1==0{goto x
}
Q= *_i32(a,uint32(b)+36)
j=Q
e:if b==0{goto y
}
R=int32(*_u8(a,uint32(b)+44))
if R&1==0{goto z
}
S= *_i32(a,uint32(b)+16)
k=S
f: *_i32(a,uint32(c)+4)=k
*_i32(a,uint32(c))=j
Fn10898(m,0,2,8609405,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
w:j=28
goto e
x:j=0
goto e
y:k=8761856
goto f
z:k=0
goto f
s:base.MemoryCopy(m,t,e,f)
goto t
}
func Fn2258(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,b,d,w,L,N,O,l,g,e,x,n,y,z,o,A int32
var p,B,q,C,r,D,s,P,E,F,f,c,t,Q,R,S int32
var u,T,U,G,V,W,X,h,H,j,Y,Z,i,k,aa,ab int32
var ac,ad,ae,I,af,ag,J,v int32
K=m.G0
b=K-608
m.G0=b
d= *_i32(a,uint32(l1))
w=int32(*_u8(a,uint32(d)+11))
if w!=0{goto i
}
O=int32(*_u8(a,uint32(d)+6))
if O!=45{goto j
}
E=b+96
F=b+608
f=d+32
c=E
k:t=int32(*_u8(a,uint32(f)))
if t==0{j=c
goto c
}
if 95<=uint32((t-32)&255){goto l
}
m: *_u8(a,uint32(c))=uint8(t)
h=c+1
n:if uint32(F-1)<=uint32(h){j=h
goto c
}
H=f+1
if uint32(H)<uint32(d+160){f=H
c=h
goto k
}
j=h
c:Y=0
*_u8(a,uint32(j))=uint8(Y)
*_i32(a,uint32(b))=E
Fn2297(m,8595159,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d:v= -1
f:m.G0=b+608
return v
i:L=int32(*_u8(a,uint32(d)+3))
*_i32(a,uint32(b)+84)=L
*_i32(a,uint32(b)+80)=w
Fn2297(m,9102468,b+80)
a=m.M
N=m.ExcPending
if N==0{goto d
}
a:return 0
b:k=Fn37980(m,i,b+96,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if 256<=uint32(k){goto o
}
ac= *_i32(a,uint32(b)+96)
ad=int32(*_u8(a,uint32(ac)))
switch ad{case 0,9,10,11,12,13,32:goto p
default:}
*_i32(a,uint32(b)+48)=i
Fn2297(m,9561944,b+48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:J=0
*_u8(a,uint32(d)+3)=uint8(J)
*_u8(a,uint32(d)+11)=uint8(J)
goto d
j:l=int32(*_i8(a,uint32(l2)))
if 0<l{goto q
}
r=l
D=l2
r:if r==0{i=D
goto b
}
s=r
g: *_i32(a,uint32(b)+16)=base.I32_extend8_s(s)
Fn2297(m,9575129,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
q:g=l
e=l2+1
s:x=g&255
if uint32(x-9)<5{goto h
}
n=x-32
if 15<uint32(n){s=g
goto g
}
if n==0{goto h
}
if int32(1)<<(uint(n)%32)&44032==0{s=g
goto g
}
*_u8(a,uint32(d)+11)=uint8(g)
y=int32(*_i8(a,uint32(e)))
if y<=0{i=e
goto b
}
z=y
o=e
t:A=z&255
if base.B2i32(5<=uint32(A-9))&base.B2i32(A!=32)!=0{i=o
goto b
}
p=o+1
B=int32(*_i8(a,uint32(p)))
if 0<B{z=B
o=p
goto t
}
i=p
goto b
u:r=q
D=C-1
goto r
h:q=int32(*_i8(a,uint32(e)))
C=e+1
if 0<q{g=q
e=C
goto s
}
goto u
v:if uint32(F-4)<=uint32(c){j=c
goto c
}
R=92
*_u8(a,uint32(c))=uint8(R)
S=int32(*_u8(a,uint32(f)))
u=48
T=int32(uint32(S)>>6)|u
*_u8(a,uint32(c)+1)=uint8(T)
U=int32(*_u8(a,uint32(f)))
G=7
V=int32(uint32(U)>>3)&G|u
*_u8(a,uint32(c)+2)=uint8(V)
W=int32(*_u8(a,uint32(f)))
X=W&G|u
*_u8(a,uint32(c)+3)=uint8(X)
h=c+4
goto n
l:Q= *_i32(a,uint32(l0)+40)
if Q&256==0{goto v
}
goto m
o: *_i32(a,uint32(b)+32)=k
Fn2297(m,9561175,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
p: *_u8(a,uint32(d)+3)=uint8(k)
I=0
if k!=0{v=I
goto f
}
af=int32(*_u8(a,uint32(d)+11))
if af!=47{v=I
goto f
}
*_i64(a,uint32(b)+64)=47
Fn2297(m,8445077,b- -64)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto e
goto e
}
func Fn2786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,b,s,y,ay,az,aA,aB,aC,aD,aE,l,aF,aG,z,A int32
var aH,aI,B,aJ,aK,C,t,D,E,aL,aM,g,aN,aO,i,aP int32
var u,aQ,F,n,v,aR,G,aS,aT,H,o,I,aU,j,k,J int32
var aV,w,K,L,aW,N,aX,O,P,Q,p,R,q,S,T,U int32
var V,W,X,e,f,Y,Z,aa,ab,ac,ad,ae,af,aY,aZ,a0 int32
var a1,ag,ah,a2,ai,aj,a3,a4,a5,ak,c,al,am,a6,an,ao int32
var a7,a8,a9,ap,d,ba,bb,aq int32
var ar,bc,as,r,at,bd,au,be,x,av,aw,ax,bf,bg,bh,bi int64
var bj,bk,bl,bm,bn,bo int64
h=m.G0
b=h+ -64
m.G0=b
*_i64(a,uint32(b)+56)=0
s=int32(*_u8(a,uint32(l3)+8))
if s!=4{goto k
}
as= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+56)=as
r=as
g:if 0<=r{aw=r
goto h
}
*_i64(a,uint32(b)+24)= -1
if l4==12{goto l
}
B=8505045
m: *_i32(a,uint32(b)+16)=B
aJ= *(*int32)(unsafe.Add(a,_consts[15]))
Fn13876(m,aJ,8442267,h+-48)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
d:aq= -1
n:m.G0=b- -64
return aq
e:ag=int32(*_u8(a,uint32(l2)+8))
if ag==10{goto o
}
ai=l2
aj=ag
p:switch aj&255-2{case 0,1,16:goto q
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
case 17:goto C
default:ak=8793884
}
D:c=ak
b:al=int32(*_u8(a,uint32(l3)+8))
if al==10{goto E
}
an=l3
ao=al
F:switch ao&255-2{case 0,1,16:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5:goto K
case 6:goto L
case 7:goto M
case 8,9,13,15:goto N
case 10:goto O
case 11:goto P
case 12:goto Q
case 14:goto R
case 17:goto S
default:ap=8793884
}
T:d=ap
c: *_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b))=c
ba= *_i32(a,uint32(base.I32_extend8_s(l4)<<2)+uint32(_consts[14]))
*_i32(a,uint32(b)+4)=ba
Fn13878(m,8612428,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto d
U:Fn13880(m,8848287,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto d
h:E=1
aL=Fn2785(m,l2,h+-16,E,E)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto e
}
g= *(*int32)(unsafe.Add(a,_consts[13]))
aN= *_i32(a,uint32(g)+24)
aO= *_i32(a,uint32(g)+16)
i=Fn11462(m,(aN-int32(uint32(aO^-1)>>30)&1)<<4- -64)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ax=0
*_i64(a,uint32(i)+8)=ax
*_i64(a,uint32(i))=ax
u=i+16
Fn13598(m,u,g)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
F=0
*_i32(a,uint32(u)+24)=F
n= *_i32(a,uint32(g)+24)
if n==F{goto f
}
v=i+48
aR=int32(*_u8(a,uint32(g)+19))
if aR&2==0{goto i
}
G= *_i32(a,uint32(g)+216)
if G==0{goto i
}
aS= *(*int32)(unsafe.Add(a,_consts[16]))
aT= *_i32(a,uint32(aS+G))
H=aT
V:o= *_i32(a,uint32(H))
I=o+n<<4
aU=int32(*_u8(a,uint32(g)))
if aU!=1{goto W
}
Q=n&3
if Q!=0{goto X
}
W=v
X=o
Y:if uint32((n-1)&268435455)<3{goto f
}
e=W
f=X
Z:bh= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=bh
bi= *_i64(a,uint32(f))
*_i64(a,uint32(e))=bi
Y=24
bj= *_i64(a,uint32(f+Y))
*_i64(a,uint32(e+Y))=bj
Z=16
bk= *_i64(a,uint32(f+Z))
*_i64(a,uint32(e+Z))=bk
aa=40
bl= *_i64(a,uint32(f+aa))
*_i64(a,uint32(e+aa))=bl
ab=32
bm= *_i64(a,uint32(f+ab))
*_i64(a,uint32(e+ab))=bm
ac=48
bn= *_i64(a,uint32(f+ac))
*_i64(a,uint32(e+ac))=bn
ad=56
bo= *_i64(a,uint32(f+ad))
*_i64(a,uint32(e+ad))=bo
ae= -64
af=f-ae
if af!=I{e=e-ae
f=af
goto Z
}
f:Fn14160(m,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=u
aZ= *_i32(a,uint32(b)+48)
m.T0[l0].(func(*base.Module,int32,int32,int64))(m,i,aZ,aw)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
aq=0
goto n
aa:C= *_i32(a,uint32(l))
if C<=0{goto ab
}
t= *_i32(a,uint32(l)+12)
at=int64(*_u32(a,uint32(t)))
D=C-1
if D==0{x=at
goto j
}
bd=int64(*_u32(a,uint32(t)+4))
au=bd<<28|at
if D==1{x=au
goto j
}
be=int64(*_u32(a,uint32(t)+8))
x=be<<56|au
j:av=x
ac:aw=av
goto h
k:if s==8{goto ad
}
switch s-5{case 0:goto ae
case 1:goto af
default:goto e
}
ag:l=y-16
aF= *_i32(a,uint32(l)+8)
if aF!=1{goto ah
}
z=0
ai:if z!=0{goto aa
}
*_i64(a,uint32(b)+40)= -1
if l4==12{goto aj
}
A=8505045
ak: *_i32(a,uint32(b)+32)=A
aH= *(*int32)(unsafe.Add(a,_consts[15]))
Fn13876(m,aH,8442267,h+-32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto d
ad:y= *_i32(a,uint32(l3))
ay= *_i32(a,uint32(y)+16)
az= *(*int32)(unsafe.Add(a,_consts[13]))
if ay==az{goto ag
}
goto e
af:aC= *_i32(a,uint32(l3))
aD=Fn13703(m,aC,h+-8,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=4{goto U
}
bc= *_i64(a,uint32(b)+56)
r=bc
goto g
ae:ar=Fn13638(m,l3,h+-9)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i64(a,uint32(b)+56)=ar
aB=int32(*_u8(a,uint32(b)+55))
if aB!=1{r=ar
goto g
}
goto d
a:return 0
ah:aG=Fn31602(m,l)
a=m.M
z=base.B2i32(aG<65)
goto ai
aj:A=8486277
goto ak
l:B=8486277
goto m
ab:av=0
goto ac
i:H=g+32
goto V
W:j=v
k=o
al:J=4
aV= *_i32(a,uint32(k+J))
w= *_i32(a,uint32(k))
K=8
L= *_i32(a,uint32(k+K))
*_i32(a,uint32(j+K))=L
*_i32(a,uint32(j+J))=aV
*_i32(a,uint32(j))=w
if L&65280!=0{goto am
}
an:N=12
aX= *_i32(a,uint32(k+N))
*_i32(a,uint32(j+N))=aX
O=16
P=k+O
if P!=I{j=j+O
k=P
goto al
}
goto f
am:aW= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aW+1
goto an
X:p=v
R=Q
q=o
ao:bf= *_i64(a,uint32(q)+8)
*_i64(a,uint32(p)+8)=bf
bg= *_i64(a,uint32(q))
*_i64(a,uint32(p))=bg
S=16
T=p+S
U=q+S
V=R-1
if V!=0{p=T
R=V
q=U
goto ao
}
W=T
X=U
goto Y
q:ak=8787396
goto D
x:base.Wasm_trap_unreachable()
for{}
C:c=8524527
goto b
B:c=9023364
goto b
A:c=9017202
goto b
u:c=8423666
goto b
z:c=8952703
goto b
y:c=8952984
goto b
w:c=8987399
goto b
t:c=8850815
goto b
s:c=8524692
goto b
r:c=8482294
goto b
v:a3= *_i32(a,uint32(ai))
a4= *_i32(a,uint32(a3)+16)
a5= *_i32(a,uint32(a4)+4)
c=a5+20
goto b
o:ah= *_i32(a,uint32(l2))
a2=int32(*_u8(a,uint32(ah)+16))
ai=ah+8
aj=a2
goto p
G:ap=8787396
goto T
N:base.Wasm_trap_unreachable()
for{}
S:d=8524527
goto c
R:d=9023364
goto c
Q:d=9017202
goto c
K:d=8423666
goto c
P:d=8952703
goto c
O:d=8952984
goto c
M:d=8987399
goto c
J:d=8850815
goto c
I:d=8524692
goto c
H:d=8482294
goto c
L:a7= *_i32(a,uint32(an))
a8= *_i32(a,uint32(a7)+16)
a9= *_i32(a,uint32(a8)+4)
d=a9+20
goto c
E:am= *_i32(a,uint32(l3))
a6=int32(*_u8(a,uint32(am)+16))
an=am+8
ao=a6
goto F
}
func Fn3193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,B,b,s,C,t,D,E,c,F,G,H,I,J,K,L int32
var N,u,g,O,v,w,h,P,p,Q,e,R,S,T,U,V int32
var W,X,Y,x,i,Z,aa,q,r,ab,d,ac,ad,ae,af,ag int32
var ah,ai,aj,y,j,ak,k,al,am,z,an,ao,ap,f,aq,ar int32
var as,at,au,av,aw,ax,A,l,ay,az,n int32
o=0
B=m.G0
b=B-80
m.G0=b
*_i32(a,uint32(b)+76)=o
if l1!=0{goto i
}
s=o
j:if s==0{goto k
}
t=0
D=Fn35010(m,l1,t,t,l2,l3,b+76)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= *_i32(a,uint32(b)+76)
if c<=0{goto g
}
if c==15{goto g
}
if uint32(c)<=31{goto l
}
if uint32(c+128)<=8{goto m
}
if uint32(c-65536)<=34{goto n
}
if uint32(c-65792)<=32{goto o
}
if uint32(c-66048)<=13{goto p
}
if uint32(c-66304)<=21{goto q
}
if uint32(c-66560)<=8{goto r
}
if c&-2==66816{goto s
}
u=9160398
t:g=u
b: *_i32(a,uint32(b)+8)=g
*_i64(a,uint32(b))=base.I64_extend_i32_u(c)
Fn3176(m,l4,c,8628445,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
n=o
f:m.G0=b+80
return n
i:s=l0
goto j
k:Fn3176(m,l4,27,9022553,0)
a=m.M
C=m.ExcPending
if C==0{n=o
goto f
}
a:return 0
g:v=2
w=D+1
h=Fn11476(m,v,w,v)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if h==0{n=o
goto f
}
*_i32(a,uint32(b)+76)=0
p=Fn35010(m,l1,h,w,l2,l3,b+76)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e= *_i32(a,uint32(b)+76)
if 0<e{goto u
}
q=0
*_u16(a,uint32(h+p<<1))=uint16(q)
r=Fn35005(m,l0,q,q,h,p,b+76)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d= *_i32(a,uint32(b)+76)
if d<=0{goto h
}
if d==15{goto h
}
if uint32(d)<=31{goto v
}
if uint32(d+128)<=8{goto w
}
if uint32(d-65536)<=34{goto x
}
if uint32(d-65792)<=32{goto y
}
if uint32(d-66048)<=13{goto z
}
if uint32(d-66304)<=21{goto A
}
if uint32(d-66560)<=8{goto B
}
if d&-2==66816{goto C
}
y=9160398
D:j=y
c: *_i32(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(d)
Fn3176(m,l4,d,8628445,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
E:Fn11415(m,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
n=0
goto f
l:F= *_i32(a,uint32(c<<2)+uint32(_consts[17]))
g=F
goto b
m:G= *_i32(a,uint32(c<<2)+uint32(_consts[18]))
g=G
goto b
n:H= *_i32(a,uint32(c<<2)+uint32(_consts[19]))
g=H
goto b
o:I= *_i32(a,uint32(c<<2)+uint32(_consts[20]))
g=I
goto b
p:J= *_i32(a,uint32(c<<2)+uint32(_consts[21]))
g=J
goto b
q:K= *_i32(a,uint32(c<<2)+uint32(_consts[22]))
g=K
goto b
r:L= *_i32(a,uint32(c<<2)+uint32(_consts[23]))
g=L
goto b
s:N= *_i32(a,uint32(c<<2)+uint32(_consts[24]))
u=N
goto t
u:if uint32(e)<=31{goto F
}
if uint32(e+128)<=8{goto G
}
if uint32(e-65536)<=34{goto H
}
if uint32(e-65792)<=32{goto I
}
if uint32(e-66048)<=13{goto J
}
if uint32(e-66304)<=21{goto K
}
if uint32(e-66560)<=8{goto L
}
if e&-2==66816{goto M
}
x=9160398
N:i=x
d: *_i32(a,uint32(b)+56)=i
*_i64(a,uint32(b)+48)=base.I64_extend_i32_u(e)
Fn3176(m,l4,e,8628445,b+48)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn11415(m,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
n=o
goto f
F:R= *_i32(a,uint32(e<<2)+uint32(_consts[17]))
i=R
goto d
G:S= *_i32(a,uint32(e<<2)+uint32(_consts[18]))
i=S
goto d
H:T= *_i32(a,uint32(e<<2)+uint32(_consts[19]))
i=T
goto d
I:U= *_i32(a,uint32(e<<2)+uint32(_consts[20]))
i=U
goto d
J:V= *_i32(a,uint32(e<<2)+uint32(_consts[21]))
i=V
goto d
K:W= *_i32(a,uint32(e<<2)+uint32(_consts[22]))
i=W
goto d
L:X= *_i32(a,uint32(e<<2)+uint32(_consts[23]))
i=X
goto d
M:Y= *_i32(a,uint32(e<<2)+uint32(_consts[24]))
x=Y
goto N
O: *_i32(a,uint32(k)+16)=r
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
z=0
*_i32(a,uint32(b)+76)=z
an=Fn35005(m,l0,k+20,r+1,h,p,b+76)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(k)+16)=an
Fn11415(m,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f= *_i32(a,uint32(b)+76)
if f<=0{goto P
}
if uint32(f)<=31{goto Q
}
if uint32(f+128)<=8{goto R
}
if uint32(f-65536)<=34{goto S
}
if uint32(f-65792)<=32{goto T
}
if uint32(f-66048)<=13{goto U
}
if uint32(f-66304)<=21{goto V
}
if uint32(f-66560)<=8{goto W
}
if f&-2==66816{goto X
}
A=9160398
Y:l=A
e: *_i32(a,uint32(b)+40)=l
*_i64(a,uint32(b)+32)=base.I64_extend_i32_u(f)
Fn3176(m,l4,f,8628445,b+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn11415(m,k)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
n=z
goto f
h:k=Fn11474(m,(r+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if k!=0{goto O
}
goto E
v:ac= *_i32(a,uint32(d<<2)+uint32(_consts[17]))
j=ac
goto c
w:ad= *_i32(a,uint32(d<<2)+uint32(_consts[18]))
j=ad
goto c
x:ae= *_i32(a,uint32(d<<2)+uint32(_consts[19]))
j=ae
goto c
y:af= *_i32(a,uint32(d<<2)+uint32(_consts[20]))
j=af
goto c
z:ag= *_i32(a,uint32(d<<2)+uint32(_consts[21]))
j=ag
goto c
A:ah= *_i32(a,uint32(d<<2)+uint32(_consts[22]))
j=ah
goto c
B:ai= *_i32(a,uint32(d<<2)+uint32(_consts[23]))
j=ai
goto c
C:aj= *_i32(a,uint32(d<<2)+uint32(_consts[24]))
y=aj
goto D
P:n=k
goto f
Q:aq= *_i32(a,uint32(f<<2)+uint32(_consts[17]))
l=aq
goto e
R:ar= *_i32(a,uint32(f<<2)+uint32(_consts[18]))
l=ar
goto e
S:as= *_i32(a,uint32(f<<2)+uint32(_consts[19]))
l=as
goto e
T:at= *_i32(a,uint32(f<<2)+uint32(_consts[20]))
l=at
goto e
U:au= *_i32(a,uint32(f<<2)+uint32(_consts[21]))
l=au
goto e
V:av= *_i32(a,uint32(f<<2)+uint32(_consts[22]))
l=av
goto e
W:aw= *_i32(a,uint32(f<<2)+uint32(_consts[23]))
l=aw
goto e
X:ax= *_i32(a,uint32(f<<2)+uint32(_consts[24]))
A=ax
goto Y
}
func Fn3204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,b,l,x,y,n,g,o,c,d,p,h,e,z,q,f int32
var A,r,B,s,C,i,D,E,j,F,G,k,H,I,t,J int32
var K,L,N,O,u,P,Q,R,S,T int32
var U,V,W,X,v int64
w=m.G0
b=w-80
m.G0=b
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=base.I64_extend_i32_u(l5)
l=Fn13257(m,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=l
Fn13263(m,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
n=b+16
if 0<l3{goto f
}
g:q=4
*_i32(a,uint32(b)+40)=q
*_i32(a,uint32(b)+56)=q
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(l4)
U=int64(*_i32(a,uint32(l6)))
*_i64(a,uint32(b)+48)=U
f=Fn11437(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
r=0
*_i32(a,uint32(f)+24)=r
*_i64(a,uint32(f))=111669149697
B= *_i32(a,uint32(b)+56)
*_i32(a,uint32(f)+16)=B
V= *_i64(a,uint32(b)+48)
*_i64(a,uint32(f)+8)=V
*_i32(a,uint32(b)+56)=778
*_i32(a,uint32(b)+48)=f
s= *_i32(a,uint32(l0)+28)
C=int32(*_u8(a,uint32(s)+6))
if C&4==r{k=s
goto c
}
i=Fn11446(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+28)
base.MemoryCopy(m,i,E,int32(156))
j= *_i32(a,uint32(i)+8)
F=int32(*_u8(a,uint32(j)+4))
if F&64!=0{k=i
goto c
}
G= *_i32(a,uint32(j))
*_i32(a,uint32(j))=G+1
k=i
c:H= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l0)+36)
t=0
Fn12023(m,k,H,I,b- -64,4,b,t,t)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(b)+72))
if K!=0{goto h
}
i:O=int32(*_u8(a,uint32(b)+56))
switch O-4{case 0:goto j
default:case 6:goto k
}
d:Fn13803(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn13803(m,b+32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn13803(m,b+48)
a=m.M
T=m.ExcPending
if T==0{m.G0=b+80
return
}
a:return
f:g=0
l:o=1
c=g+o
d=int32(*_u16(a,uint32(l2+g<<(uint(o)%32))))
if d&64512!=55296{h=d
e=c
goto b
}
if l3==c{h=d
e=c
goto b
}
p=int32(*_u16(a,uint32(l2+c<<1)))
if p&64512!=56320{h=d
e=c
goto b
}
h=d<<10+p-56613888
e=g+2
b:Fn11565(m,n,base.I64_extend_i32_u(h))
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e<l3{g=e
goto l
}
goto g
h:Fn3206(m,b- -64,l1,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto i
e: *_u32(a,uint32(l6))=uint32(v)
goto d
k:u= *_i32(a,uint32(b)+48)
P=int32(*_u8(a,uint32(u)+16))
if P!=4{goto d
}
X= *_i64(a,uint32(u)+8)
v=X
goto e
j:W= *_i64(a,uint32(b)+48)
v=W
goto e
}
func Fn3724(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,j,u,k int64
var v,b,w,x,y,z,A,d,l,B,C,n,D,c,E,e int32
var F,o,G,H,I,J,f,K,p,L,N,O,q,P,Q,R int32
var S,r,T,s,g,U,h,V,t,W int32
i=0
v=m.G0
b=v-96
m.G0=b
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
w= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=0
x= *(*int32)(unsafe.Add(a,_consts[25]))
*_i32(a,uint32(b)+4)=x
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b))=b+92
y=Fn11538(m,w,9602985,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto d
}
A= *_i32(a,uint32(b)+92)
d= *_i32(a,uint32(A))
l=d-24
B= *_i32(a,uint32(l))
if B==0{goto f
}
c=d-20
E= *_i32(a,uint32(c))
if E!=0{goto g
}
h:q= *_i32(a,uint32(l))
P= *_i32(a,uint32(b)+16)
if P!=0{goto i
}
t=0
Fn36000(m,q,t,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=3
d:m.G0=b+96
return
a:return
f:Fn11603(m,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
n=0
Fn13876(m,n,9048938,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto d
g:e= *_i32(a,uint32(d-8))
if e==0{goto b
}
F= *_i32(a,uint32(e))
o=F-1
*_i32(a,uint32(e))=o
if o==0{goto j
}
H= *_i32(a,uint32(e)+4)
if H&-1008!=0{goto b
}
Fn13207(m,e)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:Fn11603(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f= *_i32(a,uint32(d-4))
if f==0{goto c
}
K= *_i32(a,uint32(f))
p=K-1
*_i32(a,uint32(f))=p
if p==0{goto k
}
N= *_i32(a,uint32(f)+4)
if N&-1008!=0{goto c
}
Fn13207(m,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c: *_i32(a,uint32(c)+16)=0
j=0
*_i64(a,uint32(c)+8)=j
*_i64(a,uint32(c))=j
goto h
j:Fn13596(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
k:Fn13596(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
i:Q= *_i32(a,uint32(b)+92)
Fn36000(m,q,2611,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+32)
*_i32(a,uint32(c)+16)=S
u= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+8)=u
k= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c))=k
if base.I32_wrap_i64(k)==28090144{goto l
}
m:g= *_i32(a,uint32(d-8))
if g!=0{goto n
}
o:h= *_i32(a,uint32(d-4))
if h==0{goto e
}
V= *_i32(a,uint32(h))
*_i32(a,uint32(h))=V+1
goto e
l:r=Fn11446(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
s= *_i32(a,uint32(c))
base.MemoryCopy(m,r,s,int32(156))
*_i32(a,uint32(s)+8)=0
*_i32(a,uint32(c))=r
goto m
n:U= *_i32(a,uint32(g))
*_i32(a,uint32(g))=U+1
goto o
}
func Fn4032(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,l,b,e,v,w,c,d,f,n,x,g,o,y,z,A int32
var B,h,p,C,q,r,s,D,t,E,u,i,F,G,H,j int32
k= *_i32(a,uint32(l1))
if uint32(k)<uint32(l2){goto d
}
e:return 0
d:l=k
f:b= *_i32(a,uint32(l))
if uint32(b)<=127{goto g
}
if 194727<uint32(b){goto a
}
if uint32(b)<=65517{goto h
}
if uint32(b)<131210{goto a
}
if uint32(b)<172369{goto i
}
if uint32(b)<194708{goto a
}
if b==194727{goto a
}
c=27582848
d= -389416
b:f=int32(*_u16(a,uint32(d+(c+b<<1))))
if f!=65535{goto j
}
a:n= *_i32(a,uint32(l0)+16)
if n==0{goto k
}
x= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l0)+12)
if uint32(x)<uint32(g+o){goto l
}
if g!=0{goto m
}
n:z= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=z+A
c:H= *_i32(a,uint32(l1))
j=H+4
*_i32(a,uint32(l1))=j
if uint32(j)<uint32(l2){l=j
goto f
}
goto e
g:e= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if e!=v{*_i32(a,uint32(l0)+12)=e+1
w= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(w+e))=uint8(b)
goto c
}
return 15
j:B= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+12)
if uint32(B)<uint32(h+2){goto o
}
p=1
*_i32(a,uint32(l0)+12)=h+p
C= *_i32(a,uint32(l0)+4)
q=65535
r=157
s=base.I32_div_u_s(f&q,r)
D=s-127
*_u8(a,uint32(C+h))=uint8(D)
t= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=t+p
E= *_i32(a,uint32(l0)+4)
u=t+E
i=f-s*r
if uint32(i&q)<=62{goto p
}
G=i+98
*_u8(a,uint32(u))=uint8(G)
goto c
h:if uint32(b-167)<939{goto q
}
if uint32(b)<8211{goto a
}
if uint32(b)<40882{goto r
}
if uint32(b)<=64011{goto a
}
c=27497504
d= -128024
goto b
q:c=27430272
d= -334
goto b
r:c=27432160
d= -16422
goto b
i:c=27500528
d= -262420
goto b
k:return 1
l:return 15
m:y= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,y+o,n,g)
goto n
o:return 15
p:F=i|64
*_u8(a,uint32(u))=uint8(F)
goto c
}
func Fn4192(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,s,t,u,h,v,w,x,i,y,z,b,A,B int32
var C,D,E,F,G,g,H,j,I,J,k,K,l,n,L,N int32
var o,O,P,c,Q,R,S,T,U,d,V int32
var e,f int64
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
m.G0=r-32
s=int32(*_u8(a,uint32(l1)))
switch s{case 0:goto d
default:case 9,10,12,13,32:goto e
case 62:goto f
}
g:T= *_i32(a,uint32(l0)+44)
Fn3912(m,T,l1,41)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0))=3109
d=l1
b:V=m.G0
m.G0=V+32
return d
c:base.Wasm_trap_unreachable()
for{}
d:D=int32(*_u8(a,uint32(l0)+128))
if D!=1{goto g
}
E= *_i32(a,uint32(l0)+44)
F= *_i32(a,uint32(l0)+80)
Fn3912(m,E,F,14)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g= *_i32(a,uint32(l0)+32)
H= *_i32(a,uint32(g)+44)
j=H|4
*_i32(a,uint32(g)+44)=j
I=int32(*_u8(a,uint32(l0)+120))
if I&16!=0{goto h
}
Fn4163(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k= *_i32(a,uint32(l0)+32)
K= *_i32(a,uint32(k)+44)
l=k
n=K
i:if n&1!=0{goto j
}
o=l
k:O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(l0)+8)
c=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,l0,o,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto l
}
f=0
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
S= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=S
d=l2
goto b
f: *_i32(a,uint32(l0))=3087
t=int32(*_u8(a,uint32(l0)+120))
if t&16==0{goto m
}
n:h= *_i32(a,uint32(l0)+32)
v=int32(*_u8(a,uint32(h)+44))
if v&1!=0{goto o
}
i=h
p:y= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(l0)+8)
b=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+32)=b
if b==0{goto q
}
e=0
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
C= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=C
d=l1+1
goto b
e:d=l1+1
goto b
m:Fn4163(m,l0)
a=m.M
u=m.ExcPending
if u==0{goto n
}
a:return 0
o:Fn4164(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+32)
i=x
goto p
q:B= *_i32(a,uint32(l0)+124)
if B==0{*_i32(a,uint32(l0)+124)=1
d=l2
goto b
}
d=l2
goto b
h:l=g
n=j
goto i
j:Fn4164(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+32)
o=N
goto k
l:R= *_i32(a,uint32(l0)+124)
if R==0{*_i32(a,uint32(l0)+124)=1
d=l2
goto b
}
d=l2
goto b
}
func Fn4253(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,D,E,q,r,s,h,i,t,e,F,u,G,j,v,w int32
var f,x,y,H,I,J,k,K,L,N,z,O,P,l,Q,R int32
var b,S,A,n,o,B,g,T,p,U,c,V int32
var d int64
C=m.G0
D=m.G4
if C-D<65536{goto d
}
E=m.G0
m.G0=E-32
q=int32(*_u8(a,uint32(l1)))
if q!=62{goto e
}
*_i32(a,uint32(l0))=3087
f= *_i32(a,uint32(l0)+32)
x= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(f)+16)=x
y= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(f)+20)=y
if x==y{b=f
goto c
}
H=int32(*_u8(a,uint32(l0)+120))
if H&16==0{goto f
}
k=f
g:K=int32(*_u8(a,uint32(k)+44))
if K&1!=0{goto h
}
z=k
i:O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(l0)+8)
l=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,l0,z,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(l0)+32)=l
if l!=0{b=l
goto c
}
R= *_i32(a,uint32(l0)+124)
if R!=0{goto j
}
*_i32(a,uint32(l0)+124)=1
c=l2
a:V=m.G0
m.G0=V+32
return c
d:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
l: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
m:A= *_i32(a,uint32(l0)+72)
n= *_i32(a,uint32(l0)+68)
if uint32(A)<uint32(n+2){goto n
}
p=n
o:U=23901
*_u16(a,uint32(p))=uint16(U)
*_i32(a,uint32(l0))=3164
*_i32(a,uint32(l0)+68)=p+2
c=l1
goto a
e:r=93
if q!=r{goto m
}
s= *_i32(a,uint32(l0)+72)
h= *_i32(a,uint32(l0)+68)
if uint32(s)<uint32(h+1){goto p
}
j=h
v=r
q: *_u8(a,uint32(j))=uint8(v)
w=1
*_i32(a,uint32(l0)+68)=j+w
c=l1+w
goto a
p:i= *_i32(a,uint32(l0)+64)
t=s-i+4097
e=Fn4328(m,i,t)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(l0)+64)=e
if e==0{goto l
}
*_i32(a,uint32(l0)+72)=e+t
u=e+(h-i)
*_i32(a,uint32(l0)+68)=u
G=int32(*_u8(a,uint32(l1)))
j=u
v=G
goto q
b:return 0
c:d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
S= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=S
c=l1+1
goto a
f:Fn4163(m,l0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
J= *_i32(a,uint32(l0)+32)
k=J
goto g
h:Fn4164(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N= *_i32(a,uint32(l0)+32)
z=N
goto i
j:c=l2
goto a
n:o= *_i32(a,uint32(l0)+64)
B=A-o+4098
g=Fn4328(m,o,B)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
*_i32(a,uint32(l0)+64)=g
if g==0{goto k
}
*_i32(a,uint32(l0)+72)=g+B
p=g+(n-o)
goto o
}
func Fn4301(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,u,J,K,g,v,w,d,L,N,O,P,Q,x int32
var e,y,R,S,T,U,z,V,A,W,b,c,X,Y,B,Z int32
var aa,h,i,ab,ac,C,ad,ae,af,D,E,F,j,k,l,ag int32
var f,n,ah,o,p,ai,q,G,aj,ak,al,am,H,I int32
r= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(s)+8)
if t==1{goto h
}
u=0
i:if u==0{goto j
}
g=r
k:v= *_i32(a,uint32(g)+12)
switch v-3{case 0:w=3197
goto d
case 1:goto l
default:}
m:d=Fn4268(m,l0,l1,v)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if d==0{goto n
}
Q= *_i32(a,uint32(g)+12)
if Q!=4{goto b
}
x= *_i32(a,uint32(d)+4)
if uint32(x)<=197{goto o
}
e=0
p:if e==0{goto b
}
y= *_i32(a,uint32(e))
if y==0{goto b
}
R= *_i32(a,uint32(d)+16)
S= *_i32(a,uint32(R)+92)
T= *_i32(a,uint32(d)+4)
U= *_i32(a,uint32(e)+4)
z=Fn4332(m,S,T,y,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if z!=0{goto q
}
b:A=0
*_i32(a,uint32(l0)+56)=A
W=int32(*_u8(a,uint32(l1)+44))
if W&2!=0{goto r
}
s:return 1
h:u=r
goto i
j:J= *_i32(a,uint32(s))
K= *_i32(a,uint32(J+t<<2-4))
g=K
goto k
d: *_i32(a,uint32(l0)+56)=w
goto m
l:w=3198
goto d
a:return 0
n: *_i64(a,uint32(l0)+56)=8589934592
N= *_i32(a,uint32(l0)+60)
if N==0{goto t
}
u:O= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(O)+8)=0
P= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(P)+144)=3
return 1
t: *_i32(a,uint32(l0)+60)=16
goto u
o:e=x<<3+27817088
goto p
q: *_i32(a,uint32(d)+56)=z
goto b
r:b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(b)+8)
if c!=0{goto v
}
B=A
w:Z= *_i32(a,uint32(l1)+40)
if Z!=161{goto e
}
aa= *_i32(a,uint32(B)+12)
if aa!=4{goto e
}
h= *_i32(a,uint32(b))
i= *_i32(a,uint32(h+c<<2-4))
ab= *_i32(a,uint32(i)+4)
if ab==161{goto x
}
C=c-1
if C==0{goto c
}
Fn4265(m,l0,l1,22)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(h+C<<2))
af= *_i32(a,uint32(l1)+40)
D=ae
E=af
y:F=2
j=D
k=c-F
l=c<<(uint(F)%32)+h-8
z:ag= *_i32(a,uint32(j)+4)
if E==ag{goto A
}
if k==0{goto c
}
G= *_i32(a,uint32(l))
aj= *_i32(a,uint32(G)+12)
if aj!=2{j=G
k=k-1
l=l-4
goto z
}
c:ak= *_i32(a,uint32(l0)+48)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return al
v:X= *_i32(a,uint32(b))
Y= *_i32(a,uint32(X+c<<2-4))
B=Y
goto w
e:I= *_i32(a,uint32(b)+8)
if I==0{goto f
}
*_i32(a,uint32(b)+8)=I-1
f:goto s
B:H= *_i32(a,uint32(b)+8)
if H==0{goto C
}
*_i32(a,uint32(b)+8)=H-1
C:return 1
x:ac= *_i32(a,uint32(i)+12)
if ac==4{goto B
}
if c!=1{D=i
E=161
goto y
}
goto c
A:f= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(f)+8)
if n!=0{goto D
}
g:return 1
D:ah= *_i32(a,uint32(f))
o=ah+n<<2-4
p=n
E:ai= *_i32(a,uint32(o))
if j!=ai{goto F
}
*_i32(a,uint32(f)+8)=p-1
goto g
G: *_i32(a,uint32(f)+8)=q
goto g
F:q=p-1
if q!=0{o=o-4
p=q
goto E
}
goto G
goto f
}
func Fn4306(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aX,i,Y,j,aY,k,Z,l,aa,ab,aZ,ac,ad,a0,n int32
var ae,af,ag,o,a1,ah,p,a2,a3,ai,aj,ak,a4,a5,al,a6 int32
var a7,a8,c,q,a9,r,s,am,ba,bb,an,d,t,bc,u,v int32
var bd,w,ao,ap,aq,ar,x,be,y,as,z,at,au,bf,av,aw int32
var bg,A,ax,ay,az,B,bh,aA,C,bi,bj,aB,aC,aD,bk,bl int32
var aE,bm,bn,bo,e,D,bp,E,F,aF,bq,br,aG,f,G,bs int32
var H,I,bt,J,aH,K,bu,L,aI,N,aJ,aK,bv,aL,aM,bw int32
var O,aN,aO,aP,P,bx,aQ,Q,by,bz,aR,aS,aT,bA,bB,aU int32
var bC,bD,bE,g,R,bF,S,T,aV,bG,bH,aW,h,U,bI,V int32
var W,bJ,X,bK,bL,bM int32
_,_,_=a3,bj,bz
b= *_i32(a,uint32(l1)+40)
aX=int32(*_u8(a,uint32(l1)+44))
if aX&1!=0{goto x
}
ao=b-179
if int32(1)<<(uint(ao)%32)&1251!=0{goto y
}
ap=0
z:if ap==0{goto A
}
B:ar= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(ar)+8)
if x==0{goto g
}
be= *_i32(a,uint32(ar))
y=be+x<<2-4
as=x
C:z= *_i32(a,uint32(y))
at= *_i32(a,uint32(z)+12)
au= *_i32(a,uint32(z)+4)
if base.B2i32(35==au)&base.B2i32(at==2)!=0{aw=z
goto D
}
bf=Fn4148(m,au,at,64)
a=m.M
if bf!=0{goto g
}
av=as-1
if av!=0{y=y-4
as=av
goto C
}
g:aw=0
D:if aw==0{goto E
}
A=0
ax= *_i32(a,uint32(l0)+16)
ay= *_i32(a,uint32(ax)+8)
if ay==A{goto b
}
az=ay
B=ax
F:bh= *_i32(a,uint32(B))
aA= *_i32(a,uint32(bh+az<<2-4))
C= *_i32(a,uint32(aA)+4)
switch C-113{case 0,29,30,32,41,42,43,44:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:goto b
default:}
switch C-44{case 0,9:goto h
default:}
b:aD= *_i32(a,uint32(l0)+16)
bk= *_i32(a,uint32(aD))
bl= *_i32(a,uint32(aD)+8)
aE= *_i32(a,uint32(bk+bl<<2-4))
bm= *_i32(a,uint32(aE)+4)
if bm==35{goto G
}
H:Fn4265(m,l0,l1,22)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
I:e= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(e)+8)
if D==0{goto i
}
bp= *_i32(a,uint32(e))
E=bp+D<<2-4
F=D
J:aF= *_i32(a,uint32(E))
bq= *_i32(a,uint32(aF)+4)
if bq!=35{goto j
}
br= *_i32(a,uint32(aF)+12)
if br!=2{goto j
}
*_i32(a,uint32(e)+8)=F-1
i:f= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(f)+8)
if G!=0{goto K
}
k: *_i32(a,uint32(l0)+48)=3190
return 0
f:Fn4265(m,l0,l1,1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
return 1
c:bK=Fn4303(m,l0,l1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
return bK
l:switch b-31{case 0,9,10:goto f
case 1,2,3,5,6,7,8:goto c
case 4:goto L
default:}
if b==101{goto f
}
goto c
x:i=b-178
if 11<uint32(i){goto l
}
if int32(1)<<(uint(i)%32)&2502!=0{goto f
}
if i!=0{goto l
}
Y= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(Y)+8)
if j==0{goto m
}
aY= *_i32(a,uint32(Y))
k=aY+j<<2-4
Z=j
M:l= *_i32(a,uint32(k))
aa= *_i32(a,uint32(l)+12)
ab= *_i32(a,uint32(l)+4)
if base.B2i32(35==ab)&base.B2i32(aa==2)!=0{ad=l
goto N
}
aZ=Fn4148(m,ab,aa,64)
a=m.M
if aZ!=0{goto m
}
ac=Z-1
if ac!=0{k=k-4
Z=ac
goto M
}
m:ad=0
N:if ad==0{goto O
}
n=0
ae= *_i32(a,uint32(l0)+16)
af= *_i32(a,uint32(ae)+8)
if af==n{goto d
}
ag=af
o=ae
P:a1= *_i32(a,uint32(o))
ah= *_i32(a,uint32(a1+ag<<2-4))
p= *_i32(a,uint32(ah)+4)
switch p-113{case 0,29,30,32,41,42,43,44:goto n
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:goto d
default:}
switch p-44{case 0,9:goto n
default:}
d:ak= *_i32(a,uint32(l0)+16)
a4= *_i32(a,uint32(ak))
a5= *_i32(a,uint32(ak)+8)
al= *_i32(a,uint32(a4+a5<<2-4))
a6= *_i32(a,uint32(al)+4)
if a6==35{goto Q
}
R:Fn4265(m,l0,l1,22)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
S:c= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(c)+8)
if q==0{goto o
}
a9= *_i32(a,uint32(c))
r=a9+q<<2-4
s=q
T:am= *_i32(a,uint32(r))
ba= *_i32(a,uint32(am)+4)
if ba!=35{goto p
}
bb= *_i32(a,uint32(am)+12)
if bb!=2{goto p
}
*_i32(a,uint32(c)+8)=s-1
o:d= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(d)+8)
if t!=0{goto U
}
q: *_i32(a,uint32(l0)+48)=3190
return 0
O:Fn4265(m,l0,l1,25)
a=m.M
a0=m.ExcPending
if a0==0{return 1
}
a:return 0
n:if n==p{goto V
}
W:a3=Fn3750(m,o)
a=m.M
ai= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(ai)+8)
if aj!=0{ag=aj
o=ai
goto P
}
goto d
V:a2= *_i32(a,uint32(ah)+12)
if a2==n{goto d
}
goto W
Q:a7= *_i32(a,uint32(al)+12)
if a7==2{goto S
}
goto R
X: *_i32(a,uint32(c)+8)=0
goto o
p:an=s-1
if an!=0{r=r-4
s=an
goto T
}
goto X
U:bc= *_i32(a,uint32(d))
u=bc+t<<2-4
v=t
Y:bd= *_i32(a,uint32(u))
if bd!=27983344{goto Z
}
*_i32(a,uint32(d)+8)=v-1
goto q
aa: *_i32(a,uint32(d)+8)=w
goto q
Z:w=v-1
if w!=0{u=u-4
v=w
goto Y
}
goto aa
y:ap=base.B2i32(uint32(ao)<=10)
goto z
A:aq=b-35
if 6<uint32(aq){goto c
}
if int32(1)<<(uint(aq)%32)&97==0{goto c
}
goto B
E:Fn4265(m,l0,l1,25)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
return 1
h:if A==C{goto ab
}
ac:bj=Fn3750(m,B)
a=m.M
aB= *_i32(a,uint32(l0)+16)
aC= *_i32(a,uint32(aB)+8)
if aC!=0{az=aC
B=aB
goto F
}
goto b
ab:bi= *_i32(a,uint32(aA)+12)
if bi==A{goto b
}
goto ac
G:bn= *_i32(a,uint32(aE)+12)
if bn==2{goto I
}
goto H
ad: *_i32(a,uint32(e)+8)=0
goto i
j:aG=F-1
if aG!=0{E=E-4
F=aG
goto J
}
goto ad
K:bs= *_i32(a,uint32(f))
H=bs+G<<2-4
I=G
ae:bt= *_i32(a,uint32(H))
if bt!=27983344{goto af
}
*_i32(a,uint32(f)+8)=I-1
goto k
ag: *_i32(a,uint32(f)+8)=J
goto k
af:J=I-1
if J!=0{H=H-4
I=J
goto ae
}
goto ag
L:aH= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(aH)+8)
if K==0{goto r
}
bu= *_i32(a,uint32(aH))
L=bu+K<<2-4
aI=K
ah:N= *_i32(a,uint32(L))
aJ= *_i32(a,uint32(N)+12)
aK= *_i32(a,uint32(N)+4)
if base.B2i32(35==aK)&base.B2i32(aJ==2)!=0{aM=N
goto ai
}
bv=Fn4148(m,aK,aJ,64)
a=m.M
if bv!=0{goto r
}
aL=aI-1
if aL!=0{L=L-4
aI=aL
goto ah
}
r:aM=0
ai:if aM==0{goto aj
}
O=0
aN= *_i32(a,uint32(l0)+16)
aO= *_i32(a,uint32(aN)+8)
if aO==O{goto e
}
aP=aO
P=aN
ak:bx= *_i32(a,uint32(P))
aQ= *_i32(a,uint32(bx+aP<<2-4))
Q= *_i32(a,uint32(aQ)+4)
switch Q-113{case 0,29,30,32,41,42,43,44:goto s
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:goto e
default:}
switch Q-44{case 0,9:goto s
default:}
e:aT= *_i32(a,uint32(l0)+16)
bA= *_i32(a,uint32(aT))
bB= *_i32(a,uint32(aT)+8)
aU= *_i32(a,uint32(bA+bB<<2-4))
bC= *_i32(a,uint32(aU)+4)
if bC==35{goto al
}
am:Fn4265(m,l0,l1,22)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
an:g= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(g)+8)
if R==0{goto t
}
bF= *_i32(a,uint32(g))
S=bF+R<<2-4
T=R
ao:aV= *_i32(a,uint32(S))
bG= *_i32(a,uint32(aV)+4)
if bG!=35{goto u
}
bH= *_i32(a,uint32(aV)+12)
if bH!=2{goto u
}
*_i32(a,uint32(g)+8)=T-1
t:h= *_i32(a,uint32(l0)+20)
U= *_i32(a,uint32(h)+8)
if U!=0{goto ap
}
v: *_i32(a,uint32(l0)+48)=3190
return 1
aj:Fn4265(m,l0,l1,25)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
return 1
s:if O==Q{goto aq
}
ar:bz=Fn3750(m,P)
a=m.M
aR= *_i32(a,uint32(l0)+16)
aS= *_i32(a,uint32(aR)+8)
if aS!=0{aP=aS
P=aR
goto ak
}
goto e
aq:by= *_i32(a,uint32(aQ)+12)
if by==O{goto e
}
goto ar
al:bD= *_i32(a,uint32(aU)+12)
if bD==2{goto an
}
goto am
as: *_i32(a,uint32(g)+8)=0
goto t
u:aW=T-1
if aW!=0{S=S-4
T=aW
goto ao
}
goto as
ap:bI= *_i32(a,uint32(h))
V=bI+U<<2-4
W=U
at:bJ= *_i32(a,uint32(V))
if bJ!=27983344{goto au
}
*_i32(a,uint32(h)+8)=W-1
goto v
w: *_i32(a,uint32(h)+8)=X
goto v
au:X=W-1
if X!=0{V=V-4
W=X
goto at
}
goto w
goto w
}
func Fn4639(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,e,c,t,u,v,w,x,k,y,z,A,B,C int32
var D,E,F,G,f,H,I,J,K,L,N,O,P,Q,R,S int32
var T,U,l,n,g,V,W,h,o,X,Y,Z,aa,i,p,ab int32
var ac,ad,ae,af,ag,ah,ai,d,b,j,aj int32
q=m.G0
r=m.G4
if q-r<65536{goto f
}
s=m.G0
m.G0=s-32
e= *_i32(a,uint32(l1)+28)
if e&255==0{goto g
}
c= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=l0
switch c{case 0:goto h
default:case 10:goto i
}
if l0==10{goto d
}
if c!=13{goto d
}
i:k= -1
y= *_i32(a,uint32(l1)+24)
z= *_i32(a,uint32(l1)+16)
A=m.T0[z].(func(*base.Module,int32,int32)int32)(m,13,y)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<0{b=k
goto b
}
C= *_i32(a,uint32(l1)+24)
D= *_i32(a,uint32(l1)+16)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,10,C)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E<0{b=k
goto b
}
G= *_i32(a,uint32(l1)+28)
d=G& -65281
c: *_i32(a,uint32(l1)+28)=d
j:b=0
b:j=b
e:aj=m.G0
m.G0=aj+32
return j
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l1)+32)=l0
d=e|1
goto c
d:if c==13{goto j
}
if 18177<=uint32(e&63488){goto k
}
l:l= *_i32(a,uint32(l1)+24)
n= *_i32(a,uint32(l1)+16)
if base.B2i32(c!=61)&base.B2i32(4294967168<uint32(c-128))==0{goto m
}
ag=m.T0[n].(func(*base.Module,int32,int32)int32)(m,c,l)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag<0{goto n
}
ai= *_i32(a,uint32(l1)+28)
d=ai+256
goto c
h:t= *_i32(a,uint32(l1)+24)
u= *_i32(a,uint32(l1)+16)
v=m.T0[u].(func(*base.Module,int32,int32)int32)(m,0,t)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<0{goto o
}
x= *_i32(a,uint32(l1)+28)
d=x& -65281
goto c
a:return 0
o:j= -1
goto e
k:f= -1
H= *_i32(a,uint32(l1)+24)
I= *_i32(a,uint32(l1)+16)
J=m.T0[I].(func(*base.Module,int32,int32)int32)(m,61,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<0{b=f
goto b
}
L= *_i32(a,uint32(l1)+24)
N= *_i32(a,uint32(l1)+16)
O=m.T0[N].(func(*base.Module,int32,int32)int32)(m,13,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<0{b=f
goto b
}
Q= *_i32(a,uint32(l1)+24)
R= *_i32(a,uint32(l1)+16)
S=m.T0[R].(func(*base.Module,int32,int32)int32)(m,10,Q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S<0{b=f
goto b
}
U= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l1)+28)=U& -65281
goto l
m:g= -1
V=m.T0[n].(func(*base.Module,int32,int32)int32)(m,61,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<0{b=g
goto b
}
h=int32(uint32(c)>>4)&15
if uint32(h)<10{goto p
}
o=h+55
q:X= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(l1)+16)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,o,X)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<0{b=g
goto b
}
i=c&15
if uint32(i)<10{goto r
}
p=i+55
s:ab= *_i32(a,uint32(l1)+24)
ac= *_i32(a,uint32(l1)+16)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,p,ab)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<0{b=g
goto b
}
af= *_i32(a,uint32(l1)+28)
d=af+768
goto c
p:o=h|48
goto q
r:p=i|48
goto s
n:j= -1
goto e
}
func Fn4702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,D,E,p,q,h,r,i,b,F,s,j,G,t,u,c int32
var f,H,v,I,J,K,L,w,x,k,y,l,d,N,z,n int32
var A,O,o,e,g,P,B,Q,R,S,T int32
if base.B2i32(1<l3-l0)&base.B2i32(2<=uint32(l2))==0{goto b
}
D=int32(*_u8(a,uint32(l0)+1))
E=int32(*_u8(a,uint32(l0)))
p=D|E<<8
if p==65534{goto c
}
w=2
if uint32(l1)<=uint32(w){goto d
}
x=l1
e:if p==65279{goto f
}
k=l1
g:y=l3-(l0+k)
if uint32(l2)<uint32(y){goto h
}
l=y
i:if 2<=uint32(l){goto j
}
k:N= *(*int32)(unsafe.Add(a,_consts[1]))
return N
b:C= *(*int32)(unsafe.Add(a,_consts[1]))
return C
c:q=2
if uint32(l1)<=uint32(q){goto l
}
h=l1
m:r=l3-(l0+h)
if uint32(l2)<uint32(r){goto n
}
i=r
o:if 2<=uint32(i){goto p
}
q:F= *(*int32)(unsafe.Add(a,_consts[1]))
return F
r:s=b+i&-2
if uint32(l3)<uint32(s){goto s
}
j=s
t:G=int32(*_u8(a,uint32(j-1)))
if G&252==216{goto u
}
t=0
v:u=j+t
c=u-b
if 2<=uint32(c){goto w
}
if b==u{goto x
}
K=int32(*_u8(a,uint32(b)))
L= *_i32(a,uint32(K<<2)+uint32(_consts[26]))
return L
l:h=q
goto m
n:i=l2
goto o
p:b=l0+h&-2
if 1<l3-b{goto r
}
goto q
s:j=l3
goto t
u:t= -2
goto v
w:f=Fn11465(m,c,1,24)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(f)+16)=c
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
v=f+20
if c!=0{goto y
}
z:I=0
*_u8(a,uint32(v+c))=uint8(I)
return f
a:return 0
y:base.MemoryCopy(m,v,b,c)
goto z
x:J= *(*int32)(unsafe.Add(a,_consts[1]))
return J
A:z=d+l&-2
if uint32(l3)<uint32(z){goto B
}
n=z
C:A=n-2
O=int32(*_u8(a,uint32(A)))
if O&252==216{goto D
}
o=n
E:e=o-d
if 2<=uint32(e){goto F
}
if d==o{goto G
}
S=int32(*_u8(a,uint32(d)))
T= *_i32(a,uint32(S<<2)+uint32(_consts[26]))
return T
d:x=w
goto e
f:k=x
goto g
h:l=l2
goto i
j:d=l0+k&-2
if 1<l3-d{goto A
}
goto k
B:n=l3
goto C
D:o=A
goto E
F:g=Fn11465(m,e,1,24)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(g)+16)=e
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
B=g+20
if e!=0{goto H
}
I:Q=0
*_u8(a,uint32(B+e))=uint8(Q)
return g
H:base.MemoryCopy(m,B,d,e)
goto I
G:R= *(*int32)(unsafe.Add(a,_consts[1]))
return R
}
func Fn5125(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,r,s,b,t,u,v,w,x,d,f,y,z,A,B,C int32
var D,E,g,F,G,H,I,c,J,K,h,L,N,i,O,P int32
var e,Q,R,j,k,S,T,U,V,W,X,l,Y,Z,aa,ab int32
var n,ac,ad,ae,af,o,ag,ah,ai,aj,p,ak,al,am,an,ao int32
var ap int32
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
b=s-80
m.G0=b
*_i32(a,uint32(b)+72)=0
t= *_i32(a,uint32(l0)+28)
u= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+52)=u
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+60)=b+68
v=Fn11538(m,t,9599892,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(x))
f= *_i32(a,uint32(d-8))
if f==0{goto e
}
B= *_i32(a,uint32(f)+8)
if uint32(B)<=1{goto f
}
g= *_i32(a,uint32(f))
F= *_i32(a,uint32(g))
if F==0{goto g
}
c=Fn11470(m,1,8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(g))
h= *_i32(a,uint32(K))
L= *_i32(a,uint32(h)+864)
N= *_i32(a,uint32(L)+40)
i=m.T0[N].(func(*base.Module,int32)int32)(m,h)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c))=i
if i==0{goto h
}
e=Fn11470(m,1,12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(e)+8)=1
*_i32(a,uint32(e))=c
R= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(R-8))=e
j= *_i32(a,uint32(b)+72)
if j!=0{goto i
}
Fn13870(m,8192,9042662,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:m.G0=b+80
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:y= *_i32(a,uint32(d)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b))=z
Fn13876(m,0,9048228,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
f:C= *_i32(a,uint32(d)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+16)=D
Fn13876(m,0,9022407,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
g:G= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b)+32)=H
Fn13876(m,0,9022407,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
h:Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:k= *_i32(a,uint32(c))
S= *_i32(a,uint32(b)+68)
T= *_i32(a,uint32(k)+4)
U= *_i32(a,uint32(T))
V=m.T0[U].(func(*base.Module,int32,int32,int32)int32)(m,k,j,S)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{*_i32(a,uint32(e)+8)=2
goto b
}
X=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if X&1==0{goto c
}
l= *_i32(a,uint32(c))
Y= *_i32(a,uint32(l)+4)
Z= *_i32(a,uint32(Y)+108)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,l)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto c
}
n= *_i32(a,uint32(c))
ac= *_i32(a,uint32(n)+4)
ad= *_i32(a,uint32(ac)+116)
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,n)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
o= *_i32(a,uint32(c))
ag= *_i32(a,uint32(o)+4)
ah= *_i32(a,uint32(ag)+108)
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
p= *_i32(a,uint32(c))
ak= *_i32(a,uint32(p)+4)
al= *_i32(a,uint32(ak)+112)
am=m.T0[al].(func(*base.Module,int32)int32)(m,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn5089(m,ae,ai,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5416(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,H,d,g,I,J,v,K,i,h,j,k,L,l,n,o int32
var w,x,y,p,z,q,A,r,N,c,B,O,C,D,s,P int32
var Q,R,S,T,U,V,W,X,Y,Z,b,aa,E,ab,F,ac int32
var ad,e int32
var t,ae,af,ag int64
var u,ah,G float64
f=0
H=m.G0
d=H-32
m.G0=d
g= *_i32(a,uint32(l0-8))
I=Fn13703(m,l1,d+24,f)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
if I==4{goto g
}
v= *_i32(a,uint32(g)+32)
if v<=0{e=f
goto b
}
K= *_i32(a,uint32(g)+28)
i=K
h=f
h:j= *_i32(a,uint32(i))
if j==l1{r=h
goto e
}
k= *_i32(a,uint32(j)+16)
L= *_i32(a,uint32(l1)+16)
if k==L{goto i
}
j:A=h+1
if v!=A{i=i+24
h=A
goto h
}
e=0
b:m.G0=d+32
return e
e:Fn5384(m,g,d+8,r,0)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if l2!=0{goto k
}
Z=int32(*_u8(a,uint32(d)+16))
b=base.B2i32(Z!=1)
a:aa=int32(*_u8(a,uint32(d)+17))
if aa==0{e=b
goto b
}
E= *_i32(a,uint32(d)+8)
ab= *_i32(a,uint32(E))
F=ab-1
*_i32(a,uint32(E))=F
if F!=0{e=b
goto b
}
ac= *_i32(a,uint32(d)+8)
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad==0{e=b
goto b
}
c:return 0
g:t= *_i64(a,uint32(d)+24)
if t<0{e=f
goto b
}
ae=int64(*_i32(a,uint32(g)+32))
if ae<=t{e=f
goto b
}
r=base.I32_wrap_i64(t)
goto e
i:l=0
if k==l{q=l
goto f
}
n=j+20
o=l1+20
w=k
l:x=int32(*_u8(a,uint32(n)))
y=int32(*_u8(a,uint32(o)))
if x==y{goto m
}
q=x-y
f:if q==0{r=h
goto e
}
goto j
m:p=1
z=w-p
if z!=0{n=n+p
o=o+p
w=z
goto l
}
q=l
goto f
k:c=d+8
n:B=int32(*_u8(a,uint32(c)+8))
if B==10{Y= *_i32(a,uint32(c))
c=Y+8
goto n
}
switch B-3{case 0:goto d
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
default:}
u:b=0
goto a
t:X= *_i32(a,uint32(c))
ag= *_i64(a,uint32(X)+8)
b=base.B2i32(ag!=0)
goto a
s:S= *_i32(a,uint32(c))
T= *_i32(a,uint32(S)+20)
U= *_i32(a,uint32(T)+72)
if U==3658{goto v
}
V=Fn13669(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
b=V
goto a
r:Q= *_i32(a,uint32(c))
R= *_i32(a,uint32(Q)+24)
b=base.B2i32(R!=0)
goto a
d:b=1
goto a
q:C= *_i32(a,uint32(c))
D= *_i32(a,uint32(C)+16)
if 1<uint32(D){goto d
}
s=0
if D==s{b=s
goto a
}
P=int32(*_u8(a,uint32(C)+20))
if P==48{b=s
goto a
}
goto d
p:u= *_f64(a,uint32(c))
if base.F64_ne(u,u)!=0{goto w
}
G=u
x:if base.F64_ne(G,float64(0))!=0{goto d
}
goto u
o:af= *_i64(a,uint32(c))
b=base.B2i32(af!=0)
goto a
w:Fn13644(m,18)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
ah= *_f64(a,uint32(c))
G=ah
goto x
v:b=1
goto a
}
func Fn5523(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,k,A,g,B,C,l,n,D,E,h,o,p,F int32
var q,r,G,H,I,J,K,d,c,L,e,N,s,O,P,Q int32
var R,f,S,t,T,U,V,W,X,u,Y,v,i,Z,j,aa int32
var w,ab,x int64
y=m.G0
b=y-80
m.G0=b
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if z!=1{goto f
}
C=int32(*_u8(a,uint32(l0)+56))
if C==1{goto g
}
n=l0+48
D=Fn11608(m,n,b+32,b+12,b+8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto e
}
h= *_i32(a,uint32(b)+8)
if h!=0{goto h
}
o=9
i:if h!=0{goto j
}
p=13
k:Fn11503(m,o,1,h,p,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+80
return
f:k=1
Fn11502(m,k,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
B=m.ExcPending
if B==0{goto b
}
a:return
e:q= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(q-8))
G= *_i32(a,uint32(r)+60)
if G==0{goto l
}
d= *_i32(a,uint32(r)+4)
c=d+28
L= *_i32(a,uint32(d)+28)
if L!=0{goto m
}
n:W= *_i32(a,uint32(b)+32)
if W==0{goto b
}
X= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+16)=X
ab= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+8)=ab
x= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c))=x
if base.I32_wrap_i64(x)==28090144{goto o
}
p:i= *_i32(a,uint32(d)+40)
if i!=0{goto q
}
r:j= *_i32(a,uint32(d)+44)
if j==0{goto b
}
aa= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aa+1
goto b
g:l=0
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+32)=l
goto e
h:o=11
goto i
j:p=0
goto k
l:H= *_i32(a,uint32(q)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b))=I+20
Fn13876(m,0,9022203,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn11603(m,b+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
m:e= *_i32(a,uint32(d)+40)
if e==0{goto c
}
N= *_i32(a,uint32(e))
s=N-1
*_i32(a,uint32(e))=s
if s==0{goto s
}
P= *_i32(a,uint32(e)+4)
if P&-1008!=0{goto c
}
Fn13207(m,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:Fn11603(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f= *_i32(a,uint32(d)+44)
if f==0{goto d
}
S= *_i32(a,uint32(f))
t=S-1
*_i32(a,uint32(f))=t
if t==0{goto t
}
U= *_i32(a,uint32(f)+4)
if U&-1008!=0{goto d
}
Fn13207(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
d: *_i32(a,uint32(c)+16)=0
w=0
*_i64(a,uint32(c)+8)=w
*_i64(a,uint32(c))=w
goto n
s:Fn13596(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
t:Fn13596(m,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto d
o:u=Fn11446(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v= *_i32(a,uint32(c))
base.MemoryCopy(m,u,v,int32(156))
*_i32(a,uint32(v)+8)=0
*_i32(a,uint32(c))=u
goto p
q:Z= *_i32(a,uint32(i))
*_i32(a,uint32(i))=Z+1
goto r
}
func Fn5712(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,K,L,b,N,O,P,Q,R,S,T,s,U,V,t,k int32
var u,l,n,W,v,X,c,w,x,y,z,o,d,p,e,q int32
var Y,Z,r,A,B,C,h,i,aa,ab,ac,D,f,ad,ae,af int32
var g,ag,ah,E,ai,aj,ak,al,F,am,an,ao,G,ap,H,aq int32
var ar,as,I,at,j,au,av,aw,ax,ay,az,aA,aB int32
_=ai
J=m.G0
K=m.G4
if J-K<65536{goto h
}
L=m.G0
b=L-48
m.G0=b
*_i32(a,uint32(b)+36)=0
N=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if N!=1{goto b
}
O= *(*int32)(unsafe.Add(a,_consts[30]))
P= *(*int32)(unsafe.Add(a,_consts[31]))
if O|P&8==0{goto i
}
j:R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+36
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+44
S=Fn11538(m,R,9600424,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto c
}
s= *_i32(a,uint32(b)+44)
U=int32(*_u8(a,uint32(s)))
if U==47{goto b
}
V=Fn38006(m,s,9439340)
a=m.M
if V!=0{goto b
}
t= *(*int32)(unsafe.Add(a,_consts[32]))
if t!=0{c=t
goto d
}
k=0
u= *(*int32)(unsafe.Add(a,_consts[33]))
if u==k{c=k
goto d
}
l=u
k:n= *_i32(a,uint32(l)+12)
if n!=0{goto l
}
m:v= *_i32(a,uint32(l)+32)
if v!=0{l=v
goto k
}
c=k
d:if c==0{goto b
}
w= *_i32(a,uint32(c)+16)
if uint32(w)<7{goto b
}
x=c+20
y=9439202
z=int32(*_u8(a,uint32(x)))
if z!=0{goto n
}
C=y
o:h=C
i=0
e:aa=Fn37838(m,i)
a=m.M
ab=int32(*_u8(a,uint32(h)))
ac=Fn37838(m,ab)
a=m.M
if aa-ac!=0{goto b
}
D=0
f=Fn5851(m,x,w,D,2,D)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if f==0{goto b
}
ae= *_i32(a,uint32(b)+44)
af= *_i32(a,uint32(b)+40)
g=Fn5849(m,ae,af,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(g)+20))
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=f
if ah==47{goto p
}
E=9199108
q:ai=Fn13850(m,b+32,4096,E,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=int32(*_u8(a,uint32(g)+4))
if ak&64!=0{goto f
}
al= *_i32(a,uint32(g))
F=al-1
*_i32(a,uint32(g))=F
if F!=0{goto f
}
Fn11415(m,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f:an=int32(*_u8(a,uint32(f)+4))
if an&64!=0{goto g
}
ao= *_i32(a,uint32(f))
G=ao-1
*_i32(a,uint32(f))=G
if G!=0{goto g
}
Fn11415(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g:H= *_i32(a,uint32(b)+36)
if H!=0{goto r
}
I=0
s:at= *_i32(a,uint32(b)+32)
j=Fn11239(m,at,8,I)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+32)
Fn11415(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if j==0{goto t
}
ax= *_i32(a,uint32(j)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=ax
ay=int32(*_u16(a,uint32(j)+80))
az=ay|16
*_u16(a,uint32(j)+80)=uint16(az)
c:m.G0=b+48
return
h:base.Wasm_trap_unreachable()
for{}
b:aA= *(*int32)(unsafe.Add(a,_consts[34]))
m.T0[aA].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
i:Q=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if Q&8!=0{goto b
}
goto j
a:return
u:X= *_i32(a,uint32(n)+104)
c=X
goto d
l:W=int32(*_u8(a,uint32(n)))
if W!=1{goto u
}
goto m
n:o=c+21
d=y
p=6
e=z
v:q=int32(*_u8(a,uint32(d)))
if q==0{h=d
i=e
goto e
}
if p==0{h=d
i=e
goto e
}
if e!=q{goto w
}
x:r=1
A=d+r
B=int32(*_u8(a,uint32(o)))
if B!=0{o=o+r
d=A
p=p-r
e=B
goto v
}
C=A
goto o
w:Y=Fn37838(m,e)
a=m.M
Z=Fn37838(m,q)
a=m.M
if Y!=Z{h=d
i=e
goto e
}
goto x
p:E=9198718
goto q
r:aq= *(*int32)(unsafe.Add(a,_consts[36]))
ar=Fn13505(m,H,8450230,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
I=ar
goto s
t: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn5714(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,ak,j,I,r,J,s,t,al,K,am,f,L,N,O,P int32
var u,g,v,h,w,an,ao,x,Q,R,S,k,l,ap,aq,ar int32
var T,c,as,U,at,y,V,au,av,aw,W,X,ax,ay,az,Y int32
var z,A,aA,b,aB,aC,aD,aE,B,aF,Z,C,aa,n,o,ab int32
var aG,aH,ac,D,ad,E,F,aI,aJ,ae,aK,aL,aM,af,G,ag int32
var aN,aO,aP,aQ,aR,aS,aT,p,aU,aV,ah,aW,i,aX,aY,ai int32
var q,aZ,d int32
var aj,a0,a1,H,a2 int64
_=a0
e=0
ak=m.G0
j=ak-16
m.G0=j
I= *(*int32)(unsafe.Add(a,_consts[32]))
if I!=0{f=I
goto e
}
r=0
J= *(*int32)(unsafe.Add(a,_consts[33]))
if J==r{f=r
goto e
}
s=J
l:t= *_i32(a,uint32(s)+12)
if t!=0{goto m
}
n:K= *_i32(a,uint32(s)+32)
if K!=0{s=K
goto l
}
f=r
e:if f==0{d=e
goto a
}
L= *_i32(a,uint32(f)+16)
if uint32(L)<7{d=e
goto a
}
N=f+20
O=9439202
P=int32(*_u8(a,uint32(N)))
if P!=0{goto o
}
S=O
p:k=S
l=0
f:ap=Fn37838(m,l)
a=m.M
aq=int32(*_u8(a,uint32(k)))
ar=Fn37838(m,aq)
a=m.M
if ap-ar!=0{d=e
goto a
}
T=0
c=Fn5851(m,N,L,T,2,T)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if c==0{d=e
goto a
}
U=c+20
at= *_i32(a,uint32(c)+16)
y=0
V=Fn5892(m,U,at,y,y,y)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if V==0{goto q
}
if l1!=0{goto r
}
A=V+40
aA= *_i32(a,uint32(l0)+16)
b=Fn5849(m,l0+20,aA,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
aC=int32(*_u8(a,uint32(b)+20))
if aC==47{goto s
}
aj= *_i64(a,uint32(b)+8)
if aj==0{goto t
}
H=aj
u:B= *_i32(a,uint32(A)+16)
aF= *_i32(a,uint32(A)+12)
Z= *_i32(a,uint32(B+(aF|base.I32_wrap_i64(H))<<2))
if Z== -1{goto v
}
C=Z+B
aa= *_i32(a,uint32(C)+24)
if aa==b{E=C
goto h
}
n=C
o=aa
w:a2= *_i64(a,uint32(n)+16)
if a2!=H{goto g
}
if o==0{goto g
}
ab= *_i32(a,uint32(o)+16)
aG= *_i32(a,uint32(b)+16)
if ab!=aG{goto g
}
aH=Fn37983(m,o+20,b+20,ab)
a=m.M
if aH==0{E=n
goto h
}
g:ac= *_i32(a,uint32(n)+12)
if ac== -1{goto x
}
D=ac+B
ad= *_i32(a,uint32(D)+24)
if ad!=b{n=D
o=ad
goto w
}
E=D
h:F=E
i:if F!=0{goto j
}
y:aI=int32(*_u8(a,uint32(b)+4))
if aI&64!=0{goto k
}
aJ= *_i32(a,uint32(b))
ae=aJ-1
*_i32(a,uint32(b))=ae
if ae!=0{goto k
}
Fn11415(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
k:aL=int32(*_u8(a,uint32(c)+4))
if aL&64!=0{goto z
}
aM= *_i32(a,uint32(c))
af=aM-1
*_i32(a,uint32(c))=af
G=0
if af==G{q=G
goto c
}
d=G
a:m.G0=j+16
return d
A:am= *_i32(a,uint32(t)+104)
f=am
goto e
m:al=int32(*_u8(a,uint32(t)))
if al!=1{goto A
}
goto n
o:u=f+21
g=O
v=6
h=P
B:w=int32(*_u8(a,uint32(g)))
if w==0{k=g
l=h
goto f
}
if v==0{k=g
l=h
goto f
}
if h!=w{goto C
}
D:x=1
Q=g+x
R=int32(*_u8(a,uint32(u)))
if R!=0{u=u+x
g=Q
v=v-x
h=R
goto B
}
S=Q
goto p
C:an=Fn37838(m,h)
a=m.M
ao=Fn37838(m,w)
a=m.M
if an!=ao{k=g
l=h
goto f
}
goto D
b:return 0
c:Fn11415(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
d=q
goto a
q:av=int32(*_u8(a,uint32(c)+4))
if av&64!=0{d=e
goto a
}
aw= *_i32(a,uint32(c))
W=aw-1
*_i32(a,uint32(c))=W
if W==0{q=e
goto c
}
d=e
goto a
d:aX=int32(*_u8(a,uint32(c)+4))
if aX&64!=0{d=i
goto a
}
aY= *_i32(a,uint32(c))
ai=aY-1
*_i32(a,uint32(c))=ai
if ai!=0{d=i
goto a
}
q=i
goto c
r:X=Fn5891(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if X!=0{i=X
goto d
}
ay=int32(*_u8(a,uint32(c)+4))
if ay&64!=0{goto E
}
az= *_i32(a,uint32(c))
Y=az-1
*_i32(a,uint32(c))=Y
z=0
if Y==z{q=z
goto c
}
d=z
goto a
E:d=0
goto a
j:ag=b+20
aN=int32(*_u8(a,uint32(ag)))
if aN==47{goto F
}
*_i32(a,uint32(j)+4)=b
*_i32(a,uint32(j))=c
aS=Fn13852(m,4096,9199108,j)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
p=aS
G:aU=int32(*_u8(a,uint32(b)+4))
if aU&64!=0{i=p
goto d
}
aV= *_i32(a,uint32(b))
ah=aV-1
*_i32(a,uint32(b))=ah
if ah!=0{i=p
goto d
}
Fn11415(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
i=p
goto d
s:aD= *_i32(a,uint32(b)+16)
aE=Fn13251(m,A,b+21,aD-1)
a=m.M
if aE==0{goto y
}
goto j
t:a0=Fn13772(m,b)
a=m.M
a1= *_i64(a,uint32(b)+8)
H=a1
goto u
v:F=0
goto i
x:F=0
goto i
z:d=0
goto a
F:aO= *_i32(a,uint32(c)+16)
aP= *_i32(a,uint32(b)+16)
aQ=Fn13786(m,9439202,7,U,aO,ag,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
p=aQ
goto G
}
func Fn5757(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,p,q,d,r,s,c,e,t,u,v,f int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,g int32
var L,N,h,O,P,Q,R,S,T,U,V,W,i,X,Y,Z int32
var aa,j,ab,ac,ad,ae,af,ag,ah int32
_,_,_,_,_,_,_=u,y,F,S,Z,ac,ag
k=m.G0
b=k-96
m.G0=b
l= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(b)+84)=l
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+52)=o
*_i32(a,uint32(b)+48)=b+92
*_i32(a,uint32(b)+56)=b+84
p=Fn11538(m,n,9602933,b+48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
d= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(d)+20)
s= *_i32(a,uint32(r))
c=d-s
e= *_i32(a,uint32(c))
if e==0{goto e
}
f=int32(*_u16(a,uint32(e)+268))
w=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if w!=1{goto c
}
if f&128!=0{goto c
}
x= *(*int32)(unsafe.Add(a,_consts[40]))
y=Fn11991(m,x,0,8407940,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b:m.G0=b+96
return
a:return
e:t= *(*int32)(unsafe.Add(a,_consts[38]))
u=Fn11991(m,t,0,8520894,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
c:if f&256==0{goto d
}
A=Fn5895(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!= -1{goto d
}
C= *_i32(a,uint32(c))
D= *_i32(a,uint32(C))
*_i32(a,uint32(b)+32)=D
E= *(*int32)(unsafe.Add(a,_consts[41]))
F=Fn11991(m,E,0,8889906,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
d:H=Fn13254(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=H
J= *_i32(a,uint32(b)+92)
K= *_i32(a,uint32(J))
*_i32(a,uint32(b)+60)=c
g=0
*_i32(a,uint32(b)+80)=g
*_i32(a,uint32(b)+72)=l1
L= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+68)=L
N= *_i32(a,uint32(K)+16)
*_i32(a,uint32(b)+64)=N
h=Fn11160(m,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+76)=h
if h==0{goto f
}
U= *_i32(a,uint32(b)+92)
V=Fn8446(m,U,4333,b+60)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i= *_i32(a,uint32(b)+76)
if V==0{goto g
}
ag=Fn11207(m,i,3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
f:P= *_i32(a,uint32(c))
Q= *_i32(a,uint32(P))
*_i32(a,uint32(b))=Q
R= *(*int32)(unsafe.Add(a,_consts[41]))
S=Fn11991(m,R,0,8944413,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
g:X= *_i32(a,uint32(c))
*_i32(a,uint32(X)+224)=i
Y= *_i32(a,uint32(c))
Z=Fn5833(m,Y,b+88)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
j= *_i32(a,uint32(b)+88)
if j==0{goto b
}
*_i32(a,uint32(b)+16)=j
ab= *(*int32)(unsafe.Add(a,_consts[41]))
ac=Fn11991(m,ab,0,8635152,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+88)
Fn11415(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
goto b
}
func Fn6450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var n,a,f,o,d,p,q,g,h,i,r,s,j,k,e,t int32
var u,v,w,x,y,z,A,B,C,D,E,F,G,H,I,l int32
var J,K,c int32
var L,N,O,P int64
n=m.G0
a=n-96
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+88))=0
*(*int64)(unsafe.Add(b,uint32(a)+80))=0
f=1
*(*uint8)(unsafe.Add(b,uint32(a)+39))=uint8(f)
*(*uint8)(unsafe.Add(b,uint32(a)+38))=uint8(f)
o= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a+16)))=a+76
*(*int32)(unsafe.Add(b,uint32(a+20)))=a+48
*(*int32)(unsafe.Add(b,uint32(a+24)))=a+39
*(*int32)(unsafe.Add(b,uint32(a+28)))=a+40
*(*int32)(unsafe.Add(b,uint32(a+32)))=a+38
*(*int32)(unsafe.Add(b,uint32(a)))=a+72
*(*int32)(unsafe.Add(b,uint32(a)+4))=a- -64
*(*int32)(unsafe.Add(b,uint32(a)+8))=a+68
*(*int32)(unsafe.Add(b,uint32(a)+12))=a+60
d= -1
p=Fn11538(m,o,9600746,a)
b=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{c=d
goto b
}
g=int32(*(*uint8)(unsafe.Add(b,uint32(a)+39)))
if g==0{goto d
}
e:h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+38)))
if h!=0{goto c
}
N= *(*int64)(unsafe.Add(b,uint32(a)+40))
if 0<=N{goto c
}
f:i=0
Fn10898(m,i,2,9464946,i)
b=m.M
r=m.ExcPending
if r!=0{goto a
}
c=d
b:m.G0=a+96
return c
a:return 0
c:s= *(*int32)(unsafe.Add(b,uint32(a)+76))
j= *(*int32)(unsafe.Add(b,uint32(s)))
k= *(*int32)(unsafe.Add(b,uint32(j)+24))
if k<=0{c=d
goto b
}
e=1
Fn6483(m,a+80,g<<(uint(e)%32)^6+(h<<(uint(e)%32)^2)+k<<(uint(e)%32),9237178,10)
b=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn6484(m,a+80,9237193,5)
b=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(b,uint32(a)+72))
w= *(*int32)(unsafe.Add(b,uint32(a)+64))
Fn6484(m,a+80,v,w)
b=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *(*int32)(unsafe.Add(b,uint32(a)+68))
z= *(*int32)(unsafe.Add(b,uint32(a)+60))
Fn6484(m,a+80,y,z)
b=m.M
A=m.ExcPending
if A!=0{goto a
}
B=int32(*(*uint8)(unsafe.Add(b,uint32(a)+39)))
if B==0{goto g
}
h:E=int32(*(*uint8)(unsafe.Add(b,uint32(a)+38)))
if E==0{goto i
}
j:H=Fn6449(m,a+80,j,l1,l4)
b=m.M
I=m.ExcPending
if I!=0{goto a
}
l= *(*int32)(unsafe.Add(b,uint32(a)+80))
if H<0{goto k
}
*(*int32)(unsafe.Add(b,uint32(l2)))=l
K= *(*int32)(unsafe.Add(b,uint32(a)+84))
*(*int32)(unsafe.Add(b,uint32(l3)))=K
c=0
goto b
d:L= *(*int64)(unsafe.Add(b,uint32(a)+48))
if L<0{goto f
}
goto e
g:Fn6484(m,a+80,9187542,5)
b=m.M
C=m.ExcPending
if C!=0{goto a
}
O= *(*int64)(unsafe.Add(b,uint32(a)+48))
Fn6521(m,a+80,O)
b=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:Fn6484(m,a+80,9268562,5)
b=m.M
F=m.ExcPending
if F!=0{goto a
}
P= *(*int64)(unsafe.Add(b,uint32(a)+40))
Fn6521(m,a+80,P)
b=m.M
G=m.ExcPending
if G!=0{goto a
}
goto j
k:Fn11415(m,l)
b=m.M
J=m.ExcPending
if J!=0{goto a
}
c=d
goto b
}
func Fn6622(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,b,i,j,q,D,n,r,s,k,t,o,d,E,F,G int32
var H,I,l,J,u,e,v,K,p,L,f,w,x,c,N,y int32
var O,P,z,Q,A,R,S,T,U,g,V,B,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,h int32
C=m.G0
b=C-16
m.G0=b
i= -1
j= *_i32(a,uint32(l1)+16)
if j==0{h=i
goto b
}
q=l1+20
D= *_i32(a,uint32(q))
n= *_i32(a,uint32(l0))
r= *_i32(a,uint32(n))
s=base.I32_rem_u_s(D,r)
k=0
t=n
o=r
f:d= *_i32(a,uint32(t)+8)
if uint32(s)<uint32(k){l=o
goto e
}
E= *_i32(a,uint32(d)+4)
if uint32(E+k)<=uint32(s){l=o
goto e
}
F= *_i32(a,uint32(d))
G=Fn6590(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto g
}
I= *_i32(a,uint32(n))
l=I
e:J= *_i32(a,uint32(d)+4)
u=J+k
if uint32(u)<uint32(l){k=u
t=d
o=l
goto f
}
h:v=0
Fn10898(m,v,2,8953885,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=i
b:m.G0=b+16
return h
i:p= *_i32(a,uint32(e)+136)
if p==0{goto j
}
L= *_i32(a,uint32(p)+16)
f=L
w=p+20
k:x=f+j
c=Fn11462(m,(x+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+16)=x
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
y=c+20
if f!=0{goto l
}
m:if j!=0{goto n
}
o: *_i32(a,uint32(b))=c
O=Fn6514(m,e,0,b+12,9206186,9223099,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
z= *_i32(a,uint32(c)+4)
if z&64!=0{goto c
}
Q= *_i32(a,uint32(c))
A=Q-1
*_i32(a,uint32(c))=A
if A!=0{goto c
}
if z&128!=0{goto p
}
Fn11415(m,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:S= *_i32(a,uint32(b)+12)
T=Fn6489(m,e,S,O)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=T{goto q
}
r:B=0
Fn10898(m,B,2,8653997,B)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+12)
Fn11415(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=i
goto b
g:e= *_i32(a,uint32(d))
if e!=0{goto i
}
goto h
a:return 0
j:f=17
w=23338592
goto k
l:base.MemoryCopy(m,y,w,f)
goto m
n:base.MemoryCopy(m,f+y,q,j)
goto o
p:Fn38023(m,c)
a=m.M
goto c
s:Z= *_i32(a,uint32(b)+12)
Fn11415(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+8)
if ab!=2{goto d
}
ac=int32(*_u8(a,uint32(g)))
if ac!=58{goto d
}
ad=int32(*_u8(a,uint32(g)+1))
if ad!=49{goto d
}
Fn11415(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
h=0
goto b
q:g=Fn6501(m,e,b+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if g!=0{goto s
}
goto r
d:Fn11415(m,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
h=i
goto b
}
func Fn6958(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var s,t,e,b,u,v,w,x,y,z,A,B,C,f,D,E int32
var F,G,H,I,J,K,g,L,N,O,P,Q,R,n,h,o int32
var S,T,p,d,U,c,i,V,W,X,q,Y,Z,aa,j,ab int32
var k,ac,ad,ae,af,r,l int32
s=int32(*_u16(a,uint32(l0)+16))
if s!=0{goto g
}
e=0
h:b= *_i32(a,uint32(l0)+uint32(_consts[42]))
u= *_i32(a,uint32(l0)+uint32(_consts[43]))
if u!=2{goto f
}
v=Fn6957(m,b,9835873,16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto f
}
return-1
g:t=int32(*_i16(a,uint32(l0)+18))
e=t
goto h
f:switch e{case 0:goto i
case 1:goto j
default:}
Q=Fn6973(m,l0,l1,l2,base.B2i32(e==3))
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto c
}
return 0
a:return 0
c:n= -1
if l3!=0{l=n
goto e
}
h= *_i32(a,uint32(l0)+uint32(_consts[44]))
o= *_i32(a,uint32(h)+20)
if o==0{l=n
goto e
}
S= *_i32(a,uint32(h)+8)
T= *_i32(a,uint32(h)+16)
p=o
d=T
k:U=int32(*_u8(a,uint32(d+8)))
if U==0{goto b
}
c= *_i32(a,uint32(d))
if c==0{goto b
}
i= *_i32(a,uint32(c))
if i==b{goto b
}
if i==0{goto b
}
V=int32(*_u16(a,uint32(c)+36))
if V!=0{goto b
}
W=Fn6590(m,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto b
}
q= *_i32(a,uint32(c))
Y= *_i32(a,uint32(q))
if Y==0{goto b
}
Z=Fn6486(m,q,0,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto b
}
j= *_i32(a,uint32(c))
ab= *_i32(a,uint32(j))
k=Fn11217(m,ab,l1,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<k{goto l
}
m:if l2!=k{goto b
}
ae=int32(*_u16(a,uint32(c)+4))
*_u16(a,uint32(l0)+uint32(_consts[45]))=uint16(ae)
af= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+uint32(_consts[42]))=af
return 0
j:if b==0{goto d
}
F=Fn6590(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto d
}
H= *_i32(a,uint32(b))
if H==0{goto d
}
I=Fn6486(m,b,0,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto d
}
K= *_i32(a,uint32(b))
g=Fn11217(m,K,l1,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if 0<g{goto n
}
o:if l2!=g{goto d
}
return 0
i:if b==0{goto c
}
x=Fn6590(m,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto c
}
z= *_i32(a,uint32(b))
if z==0{goto c
}
A=Fn6486(m,b,0,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
C= *_i32(a,uint32(b))
f=Fn11217(m,C,l1,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if 0<f{goto p
}
q:if l2!=f{goto c
}
return 0
p:E= *_i32(a,uint32(b)+192)
*_i32(a,uint32(b)+192)=E+f
goto q
d:O=Fn6973(m,l0,l1,l2,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto c
}
return 0
n:N= *_i32(a,uint32(b)+192)
*_i32(a,uint32(b)+192)=N+g
goto o
e:return l
r:l= -1
goto e
b:r=p-1
if r!=0{p=r
d=d+(32-S<<2&16)
goto k
}
goto r
l:ad= *_i32(a,uint32(j)+192)
*_i32(a,uint32(j)+192)=ad+k
goto m
}
func Fn7098(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,f,X,Y,Z,g,s,aa,ab,t,ac,u,ad,d,v,w int32
var x,c,y,z,A,i,j,B,ae,C,af,D,k,E,l,ag int32
var ah,b,F,G,ai,H,I,J,n,o,K,aj,L,ak,N,p int32
var O,q,P,al,am,an,ao,ap,Q,aq,ar,as,at,R,au,av int32
var aw,S,ax,ay,az,e,aA,T,aB,aC,aD,r,U,h,aE,aF int32
var V int32
_,_,_,_,_=an,ar,av,ay,aC
W=m.G0
f=W-16
m.G0=f
X= *_i32(a,uint32(l0)+28)
if X!=0{goto h
}
Z= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(Z-16))
if g==0{goto i
}
u= *_i32(a,uint32(g)+8)
ad=int32(*_u8(a,uint32(u)+11))
if ad&1==0{goto a
}
d= *_i32(a,uint32(u)+4)
v= *_i32(a,uint32(d)+16)
w= *(*int32)(unsafe.Add(a,_consts[46]))
x= *_i32(a,uint32(w)+260)
c= *_i32(a,uint32(x)+16)
if v==c{goto j
}
b=v
F=w
k:G= *_i32(a,uint32(F)+264)
ai= *_i32(a,uint32(G)+16)
if ai==b{goto l
}
m:P=Fn12028(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if P!=0{e=P
goto c
}
*_i32(a,uint32(f))=d
am= *(*int32)(unsafe.Add(a,_consts[47]))
an=Fn11991(m,am,0,8457296,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
a:m.G0=f+16
return
h:Fn11501(m)
a=m.M
Y=m.ExcPending
if Y==0{goto a
}
b:return
i:s= *(*int32)(unsafe.Add(a,_consts[12]))
if s!=0{goto n
}
o:t=0
Fn13876(m,t,8521472,t)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto a
n:aa= *_i32(a,uint32(s)+16)
ab= *(*int32)(unsafe.Add(a,_consts[47]))
if aa==ab{goto a
}
goto o
c:aA= *_i32(a,uint32(e)+16)
if aA&268435456!=0{goto p
}
T=27996664
q:aB= *_i32(a,uint32(T))
aC=Fn11547(m,l1,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
r= *_i32(a,uint32(l1))
*_i32(a,uint32(r-8))=0
*_i32(a,uint32(r-16))=e
*_i32(a,uint32(r-12))=e
U= *_i32(a,uint32(l1))
h= *_i32(a,uint32(e)+4)
*_i32(a,uint32(U)+32)=h
aE=int32(*_u8(a,uint32(h)+4))
if aE&64!=0{goto r
}
aF= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aF+1
V=262
s: *_i32(a,uint32(U)+40)=V
goto a
t:at= *_i32(a,uint32(g)+12)
R= *_i32(a,uint32(at)+12)
if R==0{goto u
}
S= *_i32(a,uint32(R)+8)
if S!=0{e=S
goto c
}
ax= *(*int32)(unsafe.Add(a,_consts[47]))
ay=Fn11991(m,ax,0,8486103,0)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
goto a
v:ap= *_i32(a,uint32(g)+12)
Q= *_i32(a,uint32(ap)+12)
if Q!=0{e=Q
goto c
}
aq= *(*int32)(unsafe.Add(a,_consts[47]))
ar=Fn11991(m,aq,0,8681017,0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto a
j:y=20
z=d+y
A=x+y
if z==A{goto w
}
if c==0{goto d
}
i=z
j=A
B=c
x:ae=int32(*_u8(a,uint32(i)))
C=int32(*_u8(a,uint32(ae)+uint32(_consts[48])))
af=int32(*_u8(a,uint32(j)))
D=int32(*_u8(a,uint32(af)+uint32(_consts[48])))
if C==D{goto y
}
l=C-D
e:if l==0{goto v
}
ag= *(*int32)(unsafe.Add(a,_consts[46]))
ah= *_i32(a,uint32(d)+16)
b=ah
F=ag
goto k
w:l=0
goto e
d:l=base.B2i32(uint32(c)<uint32(c))-base.B2i32(uint32(c)<uint32(c))
goto e
y:k=1
E=B-k
if E!=0{i=i+k
j=j+k
B=E
goto x
}
goto d
l:H=20
I=d+H
J=G+H
if I==J{goto z
}
if b==0{goto f
}
n=I
o=J
K=b
A:aj=int32(*_u8(a,uint32(n)))
L=int32(*_u8(a,uint32(aj)+uint32(_consts[48])))
ak=int32(*_u8(a,uint32(o)))
N=int32(*_u8(a,uint32(ak)+uint32(_consts[48])))
if L==N{goto B
}
q=L-N
g:if q==0{goto t
}
goto m
z:q=0
goto g
f:q=base.B2i32(uint32(b)<uint32(b))-base.B2i32(uint32(b)<uint32(b))
goto g
B:p=1
O=K-p
if O!=0{n=n+p
o=o+p
K=O
goto A
}
goto f
u:au= *(*int32)(unsafe.Add(a,_consts[47]))
av=Fn11991(m,au,0,8680950,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
goto a
p:T=27996660
goto q
r:V=6
goto s
}
func Fn7195(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,A,B,d,h,C,D,i,E,F,j int32
var G,k,l,H,I,e,J,K,L,n,N,f,o,O,p,c int32
var P,Q,R,S,g,T,q,r,s,U,V,W,X,Y,t,u int32
var Z,aa int64
_=X
v=m.G0
b=v-48
m.G0=b
w=1
*_u8(a,uint32(b)+39)=uint8(w)
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
*_i32(a,uint32(b)+4)=b+39
y=Fn11538(m,x,9600723,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A=int32(*_u8(a,uint32(b)+39))
if A==1{goto g
}
h:B= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(B-16))
if d==0{goto i
}
F=int32(*_u8(a,uint32(d)+19))
if F&1==0{goto c
}
j= *_i32(a,uint32(d)+216)
if j==0{goto c
}
G= *(*int32)(unsafe.Add(a,_consts[16]))
k= *_i32(a,uint32(G+j))
if k!=0{goto j
}
k:H=Fn11541(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=H
d:J= *_i32(a,uint32(e)+24)
if J==0{goto l
}
K=Fn13254(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=K
n= *_i32(a,uint32(e)+20)
if n==0{goto b
}
N= *_i32(a,uint32(e)+16)
f=N
o=n<<5
m:O=int32(*_u8(a,uint32(f+8)))
if O==0{goto e
}
p= *_i32(a,uint32(f+24))
c= *_i32(a,uint32(f))
P=int32(*_u8(a,uint32(c)+8))
if P==11{goto n
}
o:Z= *_i64(a,uint32(b)+40)
aa=int64(*_u32(a,uint32(c)+12))
if Z&aa==0{goto e
}
g= *_i32(a,uint32(c))
T= *_i32(a,uint32(c)+4)
q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+24)=q
*_i32(a,uint32(b)+20)=T
*_i32(a,uint32(b)+16)=g
if q&65280==0{goto f
}
r= *_i32(a,uint32(g)+4)
if r&15!=8{goto p
}
s=0
q:if s==0{goto r
}
Fn13807(m,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f:W= *_i32(a,uint32(l1))
X=Fn13285(m,W,p,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e:t=32
u=o-t
if u!=0{f=f+t
o=u
goto m
}
b:m.G0=b+48
return
a:return
g: *_i64(a,uint32(b)+40)=7
goto h
i:h= *(*int32)(unsafe.Add(a,_consts[12]))
if h!=0{goto s
}
t:i=0
Fn13876(m,i,8521472,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
s:C= *_i32(a,uint32(h)+16)
D= *(*int32)(unsafe.Add(a,_consts[47]))
if C==D{goto b
}
goto t
c:e=d+160
goto d
j:l= *_i32(a,uint32(k)+4)
if l!=0{e=l
goto d
}
goto k
l: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
n:Q= *_i32(a,uint32(c)+24)
R=Fn11542(m,c,p,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto b
}
goto o
p:s=r&128
goto q
r:U= *_i32(a,uint32(g))
*_i32(a,uint32(g))=U+1
goto f
}
func Fn7219(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,R,c,s,S,T,t,U,u,V,v,W,w,n,X,x int32
var e,Y,y,Z,o,p,z,A,B,f,C,g,D,aa,b,ab int32
var d,ac,E,ad,ae,F,af,G,ag,h,H,I,i,J,ah,j int32
var q,ai,K,aj,ak,al,r,L,am,an,ao,ap,aq,ar,as,k int32
var at,au,N,O,P,Q,av int32
var aw,ax int64
_=am
l=0
R= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(R-16))
if c==l{goto g
}
u=1
V= *_i32(a,uint32(l0)+28)
if V!=u{goto h
}
n=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if X!=8{goto d
}
x= *_i32(a,uint32(n))
e= *_i32(a,uint32(x)+16)
if c!=e{goto i
}
b=x
j:ab= *_i32(a,uint32(b)+12)
if ab<0{goto k
}
l:ap=int32(*_u8(a,uint32(b)+15))
if ap&64!=0{goto m
}
k=b
n:at= *_i32(a,uint32(k))
*_i32(a,uint32(k))=at+1
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=k
return
b:return
g:s= *(*int32)(unsafe.Add(a,_consts[12]))
if s!=0{goto o
}
p:t=0
Fn13876(m,t,8521472,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return
o:S= *_i32(a,uint32(s)+16)
T= *(*int32)(unsafe.Add(a,_consts[47]))
if S==T{goto b
}
goto p
a:return
e:Fn11503(m,O,Q,N,0,P)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
h:v=1
Fn11502(m,v,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
w=0
N=w
O=u
P=l
Q=w
goto e
d:au= *_i32(a,uint32(c)+4)
N=au+20
O=3
P=n
Q=1
goto e
i:Y=int32(*_u8(a,uint32(c)+16))
if Y&1!=0{goto q
}
B=e
r:f= *_i32(a,uint32(B)+8)
C=base.B2i32(f==c)
if f==c{g=C
goto c
}
if f!=0{B=f
goto r
}
g=C
c:D=g
s:if D==0{goto d
}
aa= *_i32(a,uint32(n))
b=aa
goto j
q:y= *_i32(a,uint32(e)+312)
if y==0{goto t
}
Z= *_i32(a,uint32(e)+328)
o=Z
p=y-1
u:z= *_i32(a,uint32(o))
A=base.B2i32(z==c)
if z==c{g=A
goto c
}
if p!=0{o=o+4
p=p-1
goto u
}
g=A
goto c
t:D=0
goto s
k:d= *_i32(a,uint32(b)+16)
ac=int32(*_u8(a,uint32(d)+19))
if ac&2==0{goto f
}
E= *_i32(a,uint32(d)+216)
if E==0{goto f
}
ad= *(*int32)(unsafe.Add(a,_consts[16]))
ae= *_i32(a,uint32(ad+E))
F=ae
v:af= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=af&1073741823
G= *_i32(a,uint32(d)+24)
if 0<G{goto w
}
x:aw=int64(*_u32(a,uint32(b)+8))
am=Fn13312(m,28089768,aw)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+12)
if ao<0{goto b
}
goto l
f:F=d+32
goto v
w:ag= *_i32(a,uint32(F))
h=0
H=G
I=l
y:i=b+h
J=i+44
ah=int32(*_u8(a,uint32(J)))
if ah&4!=0{goto z
}
r=H
A:L=I+1
if L<r{h=h+16
H=r
I=L
goto y
}
goto x
z:j=h+ag
q= *_i32(a,uint32(j))
ai= *_i32(a,uint32(j+4))
K= *_i32(a,uint32(j+8))
*_i32(a,uint32(i+40))=K
*_i32(a,uint32(i+36))=ai
*_i32(a,uint32(i+32))=q
if K&65280!=0{goto B
}
C:ak= *_i32(a,uint32(j+12))
*_i32(a,uint32(J))=ak
al= *_i32(a,uint32(d)+24)
r=al
goto A
B:aj= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aj+1
goto C
m:ax=int64(*_u32(a,uint32(b)+8))
aq=Fn13327(m,28089768,ax)
a=m.M
ar= *_i32(a,uint32(aq))
as= *_i32(a,uint32(ar))
k=as
goto n
}
func Fn7225(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,f,aj,ak,al,c,G,am,an,H,ao,ap,aq,ar,I,J int32
var K,e,o,as,L,p,at,b,au,av,q,N,O,aw,d,r int32
var ax,P,s,Q,j,k,R,ay,az,S,t,T,u,v,U,V int32
var w,aA,W,x,X,l,n,Y,aB,aC,Z,y,aa,z,A,ab int32
var aD,aE,g,aF,aG,ac,aH,h,aI,aJ,aK,B,i,aL,aM,C int32
var aN,aO,aP,aQ,ad,aR,aS,aT,D,ae,af int32
var ag,aU,aV,E,aW,ah,aX,aY,F,aZ int64
_,_,_=aN,aU,aX
ai=m.G0
f=ai-16
m.G0=f
aj= *_i32(a,uint32(l0)+28)
if aj!=0{goto k
}
al= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(al-16))
if c==0{goto l
}
ap= *_i32(a,uint32(c)+336)
if ap==0{goto m
}
aq=Fn13254(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aq
I= *_i32(a,uint32(c)+336)
J= *_i32(a,uint32(I))
if J==0{goto b
}
K=I
e=J
o=0
n:as= *_i32(a,uint32(e)+8)
if as!=0{goto o
}
D=K
p:ae=o+1
af= *_i32(a,uint32(D+ae<<2))
if af!=0{K=D
e=af
o=ae
goto n
}
b:m.G0=f+16
return
k:Fn11501(m)
a=m.M
ak=m.ExcPending
if ak==0{goto b
}
a:return
l:G= *(*int32)(unsafe.Add(a,_consts[12]))
if G!=0{goto q
}
r:H=0
Fn13876(m,H,8521472,H)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
q:am= *_i32(a,uint32(G)+16)
an= *(*int32)(unsafe.Add(a,_consts[47]))
if am==an{goto b
}
goto r
m: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
o:L= *_i32(a,uint32(e)+4)
if L!=0{h=L
goto c
}
p=0
at= *_i32(a,uint32(e))
b=Fn13712(m,at,p)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(c)+316)
if av==0{g=p
goto f
}
q=4
N=p
s:O= *(*int32)(unsafe.Add(a,_consts[49]))
aw= *_i32(a,uint32(c)+332)
d= *_i32(a,uint32(aw+q))
ag= *_i64(a,uint32(d)+8)
if ag==0{goto t
}
E=ag
u:r= *_i32(a,uint32(O)+16)
ax= *_i32(a,uint32(O)+12)
P= *_i32(a,uint32(r+(ax|base.I32_wrap_i64(E))<<2))
if P== -1{goto v
}
s=P+r
Q= *_i32(a,uint32(s)+24)
if Q==d{u=s
goto g
}
j=s
k=Q
w:aW= *_i64(a,uint32(j)+16)
if aW!=E{goto d
}
if k==0{goto d
}
R= *_i32(a,uint32(k)+16)
ay= *_i32(a,uint32(d)+16)
if R!=ay{goto d
}
az=Fn37983(m,k+20,d+20,R)
a=m.M
if az==0{u=j
goto g
}
d:S= *_i32(a,uint32(j)+12)
if S== -1{goto x
}
t=S+r
T= *_i32(a,uint32(t)+24)
if T!=d{j=t
k=T
goto w
}
u=t
g:v=u
h:U= *_i32(a,uint32(v))
V=U+48
ah= *_i64(a,uint32(b)+8)
if ah==0{goto y
}
F=ah
z:w= *_i32(a,uint32(V)+16)
aA= *_i32(a,uint32(V)+12)
W= *_i32(a,uint32(w+(aA|base.I32_wrap_i64(F))<<2))
if W== -1{goto A
}
x=W+w
X= *_i32(a,uint32(x)+24)
if X==b{z=x
goto i
}
l=x
n=X
B:aZ= *_i64(a,uint32(l)+16)
if aZ!=F{goto e
}
if n==0{goto e
}
Y= *_i32(a,uint32(n)+16)
aB= *_i32(a,uint32(b)+16)
if Y!=aB{goto e
}
aC=Fn37983(m,n+20,b+20,Y)
a=m.M
if aC==0{z=l
goto i
}
e:Z= *_i32(a,uint32(l)+12)
if Z== -1{goto C
}
y=Z+w
aa= *_i32(a,uint32(y)+24)
if aa!=b{l=y
n=aa
goto B
}
z=y
i:A=z
j:if A!=0{goto D
}
ab=N+1
aD= *_i32(a,uint32(c)+316)
if uint32(ab)<uint32(aD){q=q+8
N=ab
goto s
}
g=0
f:aF=int32(*_u8(a,uint32(b)+4))
if aF&64!=0{h=g
goto c
}
aG= *_i32(a,uint32(b))
ac=aG-1
*_i32(a,uint32(b))=ac
if ac!=0{h=g
goto c
}
Fn11415(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
h=g
c:aI= *_i32(a,uint32(e))
aJ= *_i32(a,uint32(aI)+16)
aK= *_i32(a,uint32(h)+16)
B=aJ+aK
i=Fn11462(m,(B+30)&-8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i64(a,uint32(i))=94489280513
*_i32(a,uint32(i)+16)=B+2
*_i64(a,uint32(i)+8)=0
aM= *_i32(a,uint32(e))
C=20
*_i32(a,uint32(f))=h+C
*_i32(a,uint32(f)+4)=aM+C
aN=Fn11088(m,i+C,B+3,8609520,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(c)+336)
aQ= *_i32(a,uint32(aP+o<<2))
ad= *_i32(a,uint32(aQ)+8)
aR= *_i32(a,uint32(ad)+16)
Fn11554(m,l1,ad+20,aR,i)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(c)+336)
D=aT
goto p
D:aE= *_i32(a,uint32(U)+4)
g=aE
goto f
t:aU=Fn13772(m,d)
a=m.M
aV= *_i64(a,uint32(d)+8)
E=aV
goto u
v:v=0
goto h
x:v=0
goto h
y:aX=Fn13772(m,b)
a=m.M
aY= *_i64(a,uint32(b)+8)
F=aY
goto z
A:A=0
goto j
C:A=0
goto j
}
func Fn7260(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,R,S,T,n,o,U,p,q,r,s,t,u,v,V,c int32
var j,b,w,W,X,x,Y,f,Z,aa,ab,y,ac,ad,z,ae int32
var A,e,B,C,d,af,D,ag,k,l,E,F,G,g,H,h int32
var I,J,ah,K,L,ai,N,aj,O,ak,al,am,P,an,ao,ap int32
var aq,ar,Q,as,at,au,av int32
_,_=ak,at
i=0
R=m.G0
S=m.G4
if R-S<65536{goto h
}
T=m.G0
m.G0=T-32
n= *_i32(a,uint32(l0)+28)
if 2<=uint32(n){goto i
}
if n==0{c=i
goto c
}
q=l0+48
r=int32(*_u8(a,uint32(l0)+56))
if r==8{goto j
}
if r==1{c=i
goto c
}
s=9
t=q
u=19
v=1
k:Fn11503(m,s,v,0,u,t)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
a:av=m.G0
m.G0=av+32
return
h:base.Wasm_trap_unreachable()
for{}
c:j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-16))
if b==0{goto l
}
f= *_i32(a,uint32(b))
if f==0{goto e
}
Z=int32(*_u8(a,uint32(f)+4))
if Z&16==0{goto e
}
aa= *_i32(a,uint32(j-12))
ab= *_i32(a,uint32(b)+4)
y=Fn11641(m,aa,ab,1)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if y!=0{goto m
}
*_i32(a,uint32(l1)+8)=2
goto a
i:o=1
Fn11502(m,0,o)
a=m.M
U=m.ExcPending
if U==0{p=0
s=o
t=p
u=i
v=p
goto k
}
b:return
j:c=q
goto c
n:as= *(*int32)(unsafe.Add(a,_consts[47]))
at=Fn11970(m,as,8749854,0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto a
f:goto a
l:w= *(*int32)(unsafe.Add(a,_consts[12]))
if w!=0{goto o
}
p:x=0
Fn13876(m,x,8521472,x)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
o:W= *_i32(a,uint32(w)+16)
X= *(*int32)(unsafe.Add(a,_consts[47]))
if W==X{goto f
}
goto p
e:if c==0{goto q
}
A= *_i32(a,uint32(c))
e= *_i32(a,uint32(A)+16)
B=j-12
if f!=0{goto r
}
C=B
s:d= *_i32(a,uint32(C))
if e!=d{goto t
}
K=A
L=e
u:ai= *_i32(a,uint32(b)+8)
if L!=ai{goto g
}
N= *_i32(a,uint32(b)+12)
if N<16{goto g
}
aj=int32(*_u8(a,uint32(N+K)+8))
if aj!=0{goto v
}
O=2
w: *_i32(a,uint32(l1)+8)=O
goto a
m:ad=int32(*_u8(a,uint32(y)+8))
if ad!=0{goto x
}
z=2
y: *_i32(a,uint32(l1)+8)=z
goto a
x:z=3
goto y
q:Fn11510(m,1,8593932,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
g:ak=28089396
al= *(*int32)(unsafe.Add(a,_consts[50]))
am= *_i32(a,uint32(B))
*(*int32)(unsafe.Add(a,_consts[50]))=am
P= *_i32(a,uint32(c))
an= *_i32(a,uint32(b)+4)
ao= *_i32(a,uint32(P)+20)
ap= *_i32(a,uint32(ao)+40)
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,P,an,2,b+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[50]))=al
if aq!=0{goto z
}
Q=2
A: *_i32(a,uint32(l1)+8)=Q
goto f
r:C=f+20
goto s
t:af=int32(*_u8(a,uint32(d)+16))
if af&1!=0{goto B
}
G=e
C:g= *_i32(a,uint32(G)+8)
H=base.B2i32(g==d)
if g==d{h=H
goto d
}
if g!=0{G=g
goto C
}
h=H
d:I=h
D:if I==0{goto n
}
J= *_i32(a,uint32(c))
ah= *_i32(a,uint32(J)+16)
K=J
L=ah
goto u
B:D= *_i32(a,uint32(e)+312)
if D==0{goto E
}
ag= *_i32(a,uint32(e)+328)
k=ag
l=D-1
F:E= *_i32(a,uint32(k))
F=base.B2i32(E==d)
if E==d{h=F
goto d
}
if l!=0{k=k+4
l=l-1
goto F
}
h=F
goto d
E:I=0
goto D
v:O=3
goto w
z:Q=3
goto A
}
func Fn7312(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,K,L,N,O,c,s,P,Q,t,R,S,u,T,v int32
var w,U,V,e,d,l,W,x,n,y,f,g,z,X,Y,A int32
var o,B,p,h,Z,aa,ab,ac,ad,i,ae,af,ag,ah,ai,aj int32
var j,ak,C,al,am,an,q,ao,D,E,ap,aq,F,G,ar,k int32
var as,at,H int32
var I,au,av,r,aw int64
_,_,_,_=ac,ai,am,au
J=m.G0
b=J-48
m.G0=b
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
L=Fn11538(m,K,9223099,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L== -1{goto b
}
O= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(O-16))
if c==0{goto h
}
S=int32(*_u8(a,uint32(c)+19))
if S&1==0{goto d
}
u= *_i32(a,uint32(c)+216)
if u==0{goto d
}
T= *(*int32)(unsafe.Add(a,_consts[16]))
v= *_i32(a,uint32(T+u))
if v!=0{goto i
}
j:U=Fn11541(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=U
e:d= *_i32(a,uint32(b)+44)
I= *_i64(a,uint32(d)+8)
if I==0{goto k
}
r=I
l:l= *_i32(a,uint32(e)+16)
W= *_i32(a,uint32(e)+12)
x= *_i32(a,uint32(l+(W|base.I32_wrap_i64(r))<<2))
if x== -1{goto m
}
n=x+l
y= *_i32(a,uint32(n)+24)
if y==d{p=n
goto f
}
f=n
g=y
n:aw= *_i64(a,uint32(f)+16)
if aw!=r{goto c
}
if g==0{goto c
}
z= *_i32(a,uint32(g)+16)
X= *_i32(a,uint32(d)+16)
if z!=X{goto c
}
Y=Fn37983(m,g+20,d+20,z)
a=m.M
if Y==0{p=f
goto f
}
c:A= *_i32(a,uint32(f)+12)
if A== -1{goto o
}
o=A+l
B= *_i32(a,uint32(o)+24)
if B!=d{f=o
g=B
goto n
}
p=o
f:h=p
g:if h==0{goto p
}
i= *_i32(a,uint32(h))
ae=int32(*_u8(a,uint32(i)+12))
if ae&64==0{goto q
}
j= *_i32(a,uint32(b)+44)
ak= *_i32(a,uint32(c)+348)
if ak!=0{goto r
}
C=27996872
s:al= *_i32(a,uint32(C))
am=Fn11547(m,l1,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
q= *_i32(a,uint32(l1))
*_i32(a,uint32(q-8))=7
*_i32(a,uint32(q-16))=i
ao= *_i32(a,uint32(i)+24)
*_i32(a,uint32(q-12))=ao
D= *_i32(a,uint32(l1))
*_i32(a,uint32(D)+32)=j
E=6
ap=int32(*_u8(a,uint32(j)+4))
if ap&64!=0{goto t
}
aq= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aq+1
F=262
u: *_i32(a,uint32(D)+40)=F
G= *_i32(a,uint32(l1))
ar= *_i32(a,uint32(i)+24)
k= *_i32(a,uint32(ar)+4)
*_i32(a,uint32(G)+48)=k
as=int32(*_u8(a,uint32(k)+4))
if as&64!=0{goto v
}
at= *_i32(a,uint32(k))
*_i32(a,uint32(k))=at+1
H=262
w: *_i32(a,uint32(G)+56)=H
b:m.G0=b+48
return
a:return
h:s= *(*int32)(unsafe.Add(a,_consts[12]))
if s!=0{goto x
}
y:t=0
Fn13876(m,t,8521472,t)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
x:P= *_i32(a,uint32(s)+16)
Q= *(*int32)(unsafe.Add(a,_consts[47]))
if P==Q{goto b
}
goto y
d:e=c+160
goto e
i:w= *_i32(a,uint32(v)+4)
if w!=0{e=w
goto e
}
goto j
k:au=Fn13772(m,d)
a=m.M
av= *_i64(a,uint32(d)+8)
r=av
goto l
m:h=0
goto g
o:h=0
goto g
p:Z= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b))=Z
aa= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+4)=aa
ab= *(*int32)(unsafe.Add(a,_consts[47]))
ac=Fn11991(m,ab,0,8456945,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
q:af= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+16)=af
ag= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+20)=ag
ah= *(*int32)(unsafe.Add(a,_consts[47]))
ai=Fn11991(m,ah,0,8907180,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
r:C=27996876
goto s
t:F=E
goto u
v:H=E
goto w
}
func Fn7333(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,b,y,z,A,i,k,B,C,l,D,E,j,n,F,g int32
var o,G,h,H,p,c,d,I,q,J,K,L,N,r,s,t int32
var e,f,O,u,P,v,w,Q,R,S,T int32
_,_=L,S
x=m.G0
b=x-16
m.G0=b
y= *_i32(a,uint32(l0)+28)
if y!=0{goto d
}
A= *_i32(a,uint32(l0)+16)
i= *_i32(a,uint32(A-16))
if i==0{goto e
}
E= *_i32(a,uint32(i)+12)
j=int32(uint32(E)>>8)
if j==8388607{goto f
}
n= *(*int32)(unsafe.Add(a,_consts[51]))
if n!=0{goto g
}
h:Q= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b))=j
*_i32(a,uint32(b)+4)=Q
R= *(*int32)(unsafe.Add(a,_consts[47]))
S=Fn11991(m,R,0,9200725,b)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
a:m.G0=b+16
return
d:Fn11501(m)
a=m.M
z=m.ExcPending
if z==0{goto a
}
b:return
e:k= *(*int32)(unsafe.Add(a,_consts[12]))
if k!=0{goto i
}
j:l=0
Fn13876(m,l,8521472,l)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
i:B= *_i32(a,uint32(k)+16)
C= *(*int32)(unsafe.Add(a,_consts[47]))
if B==C{goto a
}
goto j
f:if l2==0{*_i32(a,uint32(l1)+8)=1
goto a
}
*_i32(a,uint32(l1)+8)=2
goto a
g:F= *(*int32)(unsafe.Add(a,_consts[52]))
g=F
o=n<<5
k:G=int32(*_u8(a,uint32(g+8)))
if G==0{goto c
}
h= *_i32(a,uint32(g))
H= *_i32(a,uint32(h)+84)
if H!=j{goto c
}
if l2!=0{goto l
}
K= *(*int32)(unsafe.Add(a,_consts[53]))
L=Fn11547(m,l1,K)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
r= *_i32(a,uint32(l1))
*_i32(a,uint32(r-16))=h
*_i64(a,uint32(r-12))=0
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(h)+20)
e=Fn37997(m,t)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
u=f+20
if e!=0{goto m
}
n:P=0
*_u8(a,uint32(e+u))=uint8(P)
*_i32(a,uint32(s)+40)=262
*_i32(a,uint32(s)+32)=f
goto a
c:v=32
w=o-v
if w!=0{g=g+v
o=w
goto k
}
goto h
l:p= *_i32(a,uint32(h)+20)
c=Fn37997(m,p)
a=m.M
d=Fn11462(m,(c+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=d+20
if c!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
J=0
*_u8(a,uint32(c+q))=uint8(J)
goto a
o:base.MemoryCopy(m,q,p,c)
goto p
m:base.MemoryCopy(m,u,t,e)
goto n
}
func Fn7360(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,b,k,w,x,y,i,g,d,l,z,n,o,c,A,B int32
var C,p,D,E,F,G,h,H,e,I,q,J,K,L,N,j int32
var O,P,Q,R,r,S,s,T,t,U,u,V,f,W,X,Y int32
_=O
v=m.G0
b=v-32
m.G0=b
k=Fn9432(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+24)=k
x=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if x==1{goto f
}
g:if l1==0{goto h
}
i=l0+l1
g=l0
i: *_i32(a,uint32(b)+28)=g
d=0
j:l=g+d
z=int32(*_u8(a,uint32(l)))
if z==124{goto k
}
n=1
*_i32(a,uint32(b)+28)=l+n
o=d+n
if uint32(g+o)<uint32(i){d=o
goto j
}
f= -1
b:Fn7358(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+24)
Fn9433(m,X)
a=m.M
Y=m.ExcPending
if Y==0{m.G0=b+32
return f
}
a:return 0
f:y=1
*_u8(a,uint32(k)+40)=uint8(y)
goto g
h:f=0
goto b
l:T=int32(*_u8(a,uint32(c)+4))
if T&64!=0{goto m
}
t= -1
U= *_i32(a,uint32(c))
u=U-1
*_i32(a,uint32(c))=u
if u!=0{f=t
goto b
}
Fn11415(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=t
goto b
n:f=0
goto b
k:c=Fn11462(m,(d+28)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
if d!=0{goto o
}
p:B=0
*_u8(a,uint32(d+c+20))=uint8(B)
C= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=C+1
p=Fn9439(m,b+24)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn9440(m,p,b+28,i,b+24)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto l
}
*_i32(a,uint32(b)+16)=13
*_i32(a,uint32(b)+8)=p
G=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if G!=10{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[56]))
H=int32(*_u8(a,uint32(h)+16))
if H!=7{goto c
}
e= *_i32(a,uint32(h)+8)
I= *_i32(a,uint32(e))
if uint32(I)<2{goto q
}
q=Fn13279(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(h)+16)=775
*_i32(a,uint32(h)+8)=q
K=int32(*_u8(a,uint32(e)+4))
if K&64!=0{j=q
goto d
}
L= *_i32(a,uint32(e))
*_i32(a,uint32(e))=L-1
N= *_i32(a,uint32(h)+8)
j=N
d:O=Fn13286(m,j,c,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c:Q=int32(*_u8(a,uint32(c)+4))
if Q&64!=0{goto e
}
R= *_i32(a,uint32(c))
r=R-1
*_i32(a,uint32(c))=r
if r!=0{goto e
}
Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e:s= *_i32(a,uint32(b)+28)
if uint32(s)<uint32(i){g=s
goto i
}
goto n
o:base.MemoryCopy(m,c+20,g,d)
goto p
q:j=e
goto d
m:f= -1
goto b
}
func Fn7538(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,L,b,h,u,c,v,N,i,O,P,w,j,d,Q,R int32
var e,f,S,T,x,k,l,n,g,o,y,U,p,q,z,A int32
var B,C,D,E,V,r,W,X,s,Y,Z,F,G,H,aa,I int32
var J,K,ab int32
var ac int64
var ad float64
t=0
L=m.G0
b=L-48
m.G0=b
*_i32(a,uint32(l0)+8)=1
if l2==t{goto a
}
h= *_i32(a,uint32(l2)+44)
if h==0{goto d
}
u=8991167
if h!=0{goto h
}
i:j=0
e:if j==0{goto d
}
*_i32(a,uint32(l0)+8)=1
a:m.G0=b+48
return l0
d:d= *_i32(a,uint32(l2)+12)
if d!=0{goto j
}
*_i32(a,uint32(l0)+8)=1
goto a
h:c=h
k:v= *_i32(a,uint32(c)+8)
if v==0{goto b
}
N=Fn37990(m,v,8796988)
a=m.M
if N!=0{goto b
}
i= *_i32(a,uint32(c)+36)
if i==0{goto l
}
O= *_i32(a,uint32(i)+8)
P=Fn37990(m,O,u)
a=m.M
if P==0{j=c
goto e
}
b:w= *_i32(a,uint32(c)+24)
if w!=0{c=w
goto k
}
goto i
l:if u|i!=0{goto b
}
j=c
goto e
j:Q= *_i32(a,uint32(d)+4)
if Q!=3{goto f
}
R= *_i32(a,uint32(d)+24)
if R!=0{goto f
}
e= *_i32(a,uint32(d)+40)
f=e
m:S=int32(*_u8(a,uint32(f)))
switch S{case 0:goto n
default:case 9,10,13:goto o
}
p:f=f+1
goto m
f:if l1!=0{goto q
}
K=8707918
r: *_i32(a,uint32(b)+16)=K
Fn13870(m,1,8968961,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
goto a
n:x=e-1
s:k=x+1
l=int32(*_u8(a,uint32(k)))
if l==32{x=k
goto s
}
if l!=0{goto t
}
C=e
D=0
u:E=0
*_u8(a,uint32(D+C))=uint8(E)
*(*int32)(unsafe.Add(a,_consts[57]))=E
V= *_i32(a,uint32(l2)+12)
r= *_i32(a,uint32(V)+40)
W=int32(*_i8(a,uint32(r)))
if 57<W{goto v
}
X=Fn37997(m,r)
a=m.M
s=0
Y=Fn13637(m,r,X,b+40,b+32,s,s,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
switch Y-4{case 0:goto w
case 1:goto x
default:}
v:if l1!=0{goto y
}
H=8707918
z: *_i32(a,uint32(b))=H
Fn13870(m,1,9568395,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
goto a
o:T=32
*_u8(a,uint32(f))=uint8(T)
goto p
t:n=k
g=e
o=l
y=t
A:if o!=32{goto g
}
if y!=32{goto g
}
p=g
q=32
B:z=n+1
A=int32(*_u8(a,uint32(z)))
if A!=0{n=z
g=p
o=A
y=q
goto A
}
if q==32{goto C
}
B=0
D:C=p
D=B
goto u
g: *_u8(a,uint32(g))=uint8(o)
U=int32(*_u8(a,uint32(n)))
p=g+1
q=U
goto B
C:B= -1
goto D
x: *_i32(a,uint32(l0)+8)=5
ad= *_f64(a,uint32(b)+32)
*_f64(a,uint32(l0))=ad
goto a
w: *_i32(a,uint32(l0)+8)=4
ac= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l0))=ac
goto a
c:return 0
y:F= *_i32(a,uint32(l1)+4)
if F!=0{goto E
}
G=8707918
F:H=G
goto z
E:G=F
goto F
q:I= *_i32(a,uint32(l1)+4)
if I!=0{goto G
}
J=8707918
H:K=J
goto r
G:J=I
goto H
}
func Fn7604(m*base.Module,l0 int32){a:=m.M
var b,s,N,t,O,u,P,v,Q,w,R,S,T,x,U,V int32
var W,c,X,Y,Z,y,aa,ab,ac,d,z,ad,ae,e,A,af int32
var ag,f,B,ah,ai,g,C,aj,ak,h,D,al,am,i,E,an int32
var ao,j,F,ap,aq,k,G,ar,as,l,H,at,au,n,o,I int32
var av,aw,ax,p,q,J,ay,az,aA,r,K,aB,aC,aD,aE,aF int32
var L,aG,aH int32
b= *_i32(a,uint32(l0))
s= *_i32(a,uint32(b)+8)
if s!=0{goto c
}
d:t= *_i32(a,uint32(b)+12)
if t!=0{goto e
}
f:u= *_i32(a,uint32(b)+36)
if u!=0{goto g
}
h:v= *_i32(a,uint32(b)+40)
if v!=0{goto i
}
j:w= *_i32(a,uint32(b)+16)
if w!=0{goto k
}
l:x= *_i32(a,uint32(b)+20)
if x!=0{goto m
}
n:c= *_i32(a,uint32(b)+32)
if c!=0{goto o
}
p:d= *_i32(a,uint32(b)+24)
if d!=0{goto q
}
r:Fn11415(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return
c:Fn11415(m,s)
a=m.M
N=m.ExcPending
if N==0{goto d
}
a:return
e:Fn11415(m,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto f
g:Fn11415(m,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto h
i:Fn11415(m,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto j
k:Fn13313(m,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+16)
Fn11415(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto l
m:Fn13313(m,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+20)
Fn11415(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto n
o:X= *_i32(a,uint32(c))
switch X-1{case 0,1,2:goto s
case 3:goto t
default:}
u:Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto p
b:aa= *_i32(a,uint32(y))
Fn11415(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto u
t:y=c+12
goto b
s:Y= *_i32(a,uint32(c)+12)
Fn13313(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
y=c+12
goto b
q:z= *_i32(a,uint32(d)+4)
if z!=0{goto v
}
e=d
w:A= *_i32(a,uint32(e)+8)
if A!=0{goto x
}
f=e
y:B= *_i32(a,uint32(f)+12)
if B!=0{goto z
}
g=f
A:C= *_i32(a,uint32(g)+16)
if C!=0{goto B
}
h=g
C:D= *_i32(a,uint32(h)+20)
if D!=0{goto D
}
i=h
E:E= *_i32(a,uint32(i)+24)
if E!=0{goto F
}
j=i
G:F= *_i32(a,uint32(j)+28)
if F!=0{goto H
}
k=j
I:G= *_i32(a,uint32(k)+32)
if G!=0{goto J
}
l=k
K:H= *_i32(a,uint32(l)+36)
if H!=0{goto L
}
n=l
M:o= *_i32(a,uint32(n)+40)
if o!=0{goto N
}
p=n
O:q= *_i32(a,uint32(p)+44)
if q!=0{goto P
}
r=p
Q:K= *_i32(a,uint32(r))
if K!=0{goto R
}
L=r
S:Fn11415(m,L)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto r
v:Fn11415(m,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+24)
e=ae
goto w
x:Fn11415(m,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+24)
f=ag
goto y
z:Fn11415(m,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+24)
g=ai
goto A
B:Fn11415(m,C)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+24)
h=ak
goto C
D:Fn11415(m,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(b)+24)
i=am
goto E
F:Fn11415(m,E)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+24)
j=ao
goto G
H:Fn11415(m,F)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+24)
k=aq
goto I
J:Fn11415(m,G)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+24)
l=as
goto K
L:Fn11415(m,H)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+24)
n=au
goto M
N:I= *_i32(a,uint32(o))
if I!=0{goto T
}
U:Fn11415(m,o)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+24)
p=ax
goto O
T:Fn11415(m,I)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto U
P:J= *_i32(a,uint32(q))
if J!=0{goto V
}
W:Fn11415(m,q)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+24)
r=aA
goto Q
V:Fn11415(m,J)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto W
R:Fn13313(m,K)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b)+24)
aD= *_i32(a,uint32(aC))
Fn11415(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+24)
L=aF
goto S
}
func Fn7804(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,c,E,r,F,f,G,g,d,H,l,h,I,s,J,n int32
var o,t,u,v,i,w,j,x,K,b,L,N,O,k,P,Q int32
var R,y,S,T,U,V,W,p,X,Y,Z,q,z,A,aa,ab int32
var ac,ad,ae,B,C,D,af,ag,ah,ai,aj,ak int32
var al,am,an,ao int64
_,_=ac,ah
e=m.G0
c=e+ -64
m.G0=c
E= *_i32(a,uint32(l0)+28)
if E!=1{goto f
}
g=l0+48
d= *(*int32)(unsafe.Add(a,_consts[58]))
H=int32(*_u8(a,uint32(l0)+56))
if H==8{goto g
}
p=d
h:if p==0{goto i
}
Y= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,Y+20,0,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:m.G0=c- -64
return
f:r=1
Fn11502(m,r,r)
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
c:Fn11557(m,l1,8681600,7,e+-16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
j:B= *_i32(a,uint32(b-12))
C=int32(*_u16(a,uint32(B)+2))
D=8
Fn11550(m,e+-16,8468273,9,base.I64_extend_i32_u((C<<(uint(D)%32)|int32(uint32(C)>>(uint(D)%32)))&65535))
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(k))
ah=Fn14060(m,ag,B+8,c,46)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn11555(m,e+-16,8681608,9,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
k:q=8
z= *_i32(a,uint32(b-12))
A=int32(*_u16(a,uint32(z)+2))
Fn11550(m,e+-16,8468206,q,base.I64_extend_i32_u((A<<(uint(q)%32)|int32(uint32(A)>>(uint(q)%32)))&65535))
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(k))
ac=Fn14060(m,ab,z+4,c,16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn11555(m,e+-16,8681591,8,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
g:l= *_i32(a,uint32(g))
if d==0{b=l
goto e
}
h= *_i32(a,uint32(l)+16)
if h==d{b=l
goto e
}
I=int32(*_u8(a,uint32(d)+16))
if I&1!=0{goto l
}
v=h
m:i= *_i32(a,uint32(v)+8)
w=base.B2i32(i==d)
if i==d{j=w
goto d
}
if i!=0{v=i
goto m
}
j=w
d:x=j
n:if x==0{goto o
}
K= *_i32(a,uint32(g))
b=K
e:L=Fn13254(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=L
al=int64(*_i32(a,uint32(b-32)))
Fn11550(m,l1,8577558,8,al)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=b-28
am=int64(*_i32(a,uint32(k)))
Fn11550(m,l1,8409432,9,am)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
an=int64(*_i32(a,uint32(b-24)))
Fn11550(m,l1,8914637,11,an)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
ao=int64(*_i32(a,uint32(b-20)))
Fn11550(m,l1,8787601,11,ao)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
y= *_i32(a,uint32(b-8))
if y!=0{goto p
}
q:T=Fn13254(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(c)+56)=775
*_i32(a,uint32(c)+48)=T
V= *_i32(a,uint32(k))
switch V-1{case 0:goto k
case 1:goto j
default:goto c
}
o:W= *(*int32)(unsafe.Add(a,_consts[58]))
p=W
goto h
l:s= *_i32(a,uint32(h)+312)
if s==0{goto r
}
J= *_i32(a,uint32(h)+328)
n=J
o=s-1
s:t= *_i32(a,uint32(n))
u=base.B2i32(t==d)
if t==d{j=u
goto d
}
if o!=0{n=n+4
o=o-1
goto s
}
j=u
goto d
r:x=0
goto n
p:Fn11555(m,l1,8934120,12,y)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto q
i:Fn11503(m,9,1,0,18,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
goto b
}
func Fn7908(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,w,x,y,z,A,g,B,C,D,c,E int32
var l,n,d,F,G,H,e,f,o,h,p,q,i,I,J,K int32
var L,N,O,P,Q,r,R int32
var j,S,k int64
_,_,_=C,K,P
s=m.G0
b=s-48
m.G0=b
t= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+44
u=Fn11538(m,t,8549570,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto d
}
y= *_i32(a,uint32(b)+24)
if y!=64{goto e
}
g= *_i32(a,uint32(b)+28)
if uint32(g+89)<=64{goto f
}
c=Fn11462(m,(g+92)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l= -64
n=g-l
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
d=b+32
F= *_i32(a,uint32(b)+44)
j=int64(*_u32(a,uint32(b)+28))
G= *_i32(a,uint32(b)+40)
H=m.G0
e=H-16
m.G0=e
f=c+20
o=f-l
h=base.I32_wrap_i64(j)
if h!=0{goto g
}
h:p=0
Fn37001(m,f,e+8,o,j,G)
a=m.M
S= *_i64(a,uint32(e)+8)
if S!=64{goto i
}
if d==0{i=p
goto c
}
*_i64(a,uint32(d))=j- -64
i=p
c:m.G0=e+16
if i!=0{goto j
}
k= *_i64(a,uint32(b)+32)
if base.B2i32(uint64(k)<=4294967270)&base.B2i32(uint64(k)<=uint64(base.I64_extend_i32_u(n)))==0{goto k
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
r=base.I32_wrap_i64(k)
*_i32(a,uint32(c)+16)=r
R=0
*_u8(a,uint32(r+f))=uint8(R)
b:m.G0=b+48
return
a:return
d:w= *(*int32)(unsafe.Add(a,_consts[12]))
Fn7880(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
e:z= *(*int32)(unsafe.Add(a,_consts[59]))
Fn11514(m,z,2,8838693,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
f:B= *(*int32)(unsafe.Add(a,_consts[59]))
C=Fn11970(m,B,8435638,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
g:base.MemoryCopy(m,o,F,h)
goto h
i:if d!=0{goto l
}
m:q=h- -64
if q!=0{goto n
}
o:i= -1
goto c
l: *_i64(a,uint32(d))=0
goto m
n:base.MemoryFill(m,f,int32(0),q)
goto o
j:Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[59]))
K=Fn11970(m,J,8647430,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
k:Fn11415(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[59]))
P=Fn11970(m,O,8435638,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
goto b
}
func Fn8050(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,c,b,z,A,f,g,B,q,C,h,i,D,r int32
var d,s,E,F,t,j,e,G,H,k,l,I,u,J,n,o int32
var K,v,p,L,N,O int32
_=L
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
m.G0=y-32
c= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(l0)+32)
z=int32(*_u8(a,uint32(l0)+8))
if z&4!=0{goto g
}
if uint32(c)<=uint32(b){d=b
goto a
}
C= *_i32(a,uint32(l0)+16)
h=C+b<<5+8
i=b
h:D=int32(*_u8(a,uint32(h)))
if D!=0{d=i
goto a
}
r=i+1
if c!=r{h=h+32
i=r
goto h
}
i:d=c
a:s=Fn13275(m,l0,d)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
*_i32(a,uint32(l1)+20)=s
F= *(*int32)(unsafe.Add(a,_consts[60]))
t=4
j=F+s*12+t
e= *_i32(a,uint32(l0)+20)
G=int32(*_u8(a,uint32(l0)+8))
if G&t!=0{goto j
}
if e!=0{goto k
}
*_i32(a,uint32(j))=0
d:L=Fn8051(m,l1,l0)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
O=m.G0
m.G0=O+32
return
f:base.Wasm_trap_unreachable()
for{}
g:if uint32(c)<=uint32(b){d=b
goto a
}
A= *_i32(a,uint32(l0)+16)
f=A+b<<4+8
g=b
l:B=int32(*_u8(a,uint32(f)))
if B!=0{d=g
goto a
}
q=g+1
if c!=q{f=f+16
g=q
goto l
}
goto i
c:return
b: *_i32(a,uint32(j))=p
goto d
e:p=e
goto b
k:J= *_i32(a,uint32(l0)+16)
n=0
o=J+8
m:K=int32(*_u8(a,uint32(o)))
if K!=0{p=n
goto b
}
v=n+1
if e!=v{n=v
o=o+32
goto m
}
goto e
n:H= *_i32(a,uint32(l0)+16)
k=0
l=H+8
o:I=int32(*_u8(a,uint32(l)))
if I!=0{p=k
goto b
}
u=k+1
if e!=u{k=u
l=l+16
goto o
}
goto e
j:if e!=0{goto n
}
*_i32(a,uint32(j))=0
goto d
}
func Fn8051(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aW,c,ag,ah,ai,aj,ak,al,am,aX,an,aY,aZ,ao,x,ap int32
var a0,aq,g,s,h,a1,ar,C,a2,D,E,a3,as,F,a4,G int32
var H,a5,at,y,au,a6,av,aw,i,ax,t,u,j,a7,ay,a8 int32
var I,J,a9,az,ba,K,L,bb,aA,z,aB,k,A,bc,bd,be int32
var aC,bf,bg,e,f,bh,aD,bi,N,O,bj,aE,aF,bk,P,Q int32
var bl,aG,l,bm,R,bn,bo,aH,v,aI,b,n,bp,aJ,bq,S int32
var T,br,aK,bs,U,V,bt,aL,d,aM,bu,bv,W,X,bw,aN int32
var Y,Z,bx,aO,o,w,p,by,aP,aa,bz,ab,ac,bA,aQ,ad int32
var bB,ae,af,bC,aR,B,aS,bD,aT,aU,q,aV,r int32
var bE,bF int64
_=bm
aW=m.G0
c=aW-16
m.G0=c
ag= *_i32(a,uint32(l0)+24)
if ag&33554432!=0{goto o
}
al=l0
am=ag
p:if am&16777216!=0{goto i
}
aX=int32(*_u8(a,uint32(al)+8))
if aX==8{goto i
}
r= -1
a:m.G0=c+16
return r
o:ah=l0
q:ai= *_i32(a,uint32(ah))
aj=ai-56
ak= *_i32(a,uint32(ai-32))
if ak&33554432!=0{ah=aj
goto q
}
al=aj
am=ak
goto p
i:an= *_i32(a,uint32(l0)+20)
if an== -1{goto r
}
ao=an
s:x=0
ap=12
a0= *(*int32)(unsafe.Add(a,_consts[60]))
aq=4
g=a0+ao*ap+aq
s= *_i32(a,uint32(l1)+20)
h= *_i32(a,uint32(g))
a1= *_i32(a,uint32(l1)+8)
ar=a1&aq
if ar!=0{goto t
}
F=3
if uint32(s)<=uint32(h){i=F
goto b
}
a4= *_i32(a,uint32(l1)+16)
G=h
H=a4+h<<5+8
u:a5=int32(*_u8(a,uint32(H)))
if a5!=0{y=G
au=F
goto j
}
at=G+1
if s!=at{G=at
H=H+32
goto u
}
i=F
b:ax=i
v:if ax!=1{r=x
goto a
}
w:t=0
u= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(g))
a7= *_i32(a,uint32(l1)+8)
ay=a7&4
if ay!=0{goto x
}
if uint32(u)<=uint32(j){k=t
goto c
}
ba= *_i32(a,uint32(l1)+16)
K=j
L=ba+j<<5+8
y:bb=int32(*_u8(a,uint32(L)))
if bb!=0{z=K
goto k
}
aA=K+1
if u!=aA{K=aA
L=L+32
goto y
}
k=t
c:A=k
z:if A==0{goto l
}
bc=int32(*_u8(a,uint32(A)+8))
if bc!=12{goto l
}
bd= *_i32(a,uint32(A))
be=int32(*_u8(a,uint32(bd)+8))
if be==0{goto A
}
l:aC= *_i32(a,uint32(c)+12)
bf= *_i32(a,uint32(aC)+16)
if bf==0{r=x
goto a
}
bg=int32(*_u8(a,uint32(aC)+20))
if bg!=0{r=x
goto a
}
A:e= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(g))
bh= *_i32(a,uint32(l1)+8)
aD=bh&4
if aD==0{goto B
}
aF=3
if uint32(e)<=uint32(f){v=aF
goto g
}
bk= *_i32(a,uint32(l1)+16)
P=f
Q=bk+f<<4+8
C:bl=int32(*_u8(a,uint32(Q)))
if bl!=0{l=P
goto h
}
aG=P+1
if e!=aG{P=aG
Q=Q+16
goto C
}
v=aF
g:aI=v
D:if aI==3{goto E
}
b= *_i32(a,uint32(l1)+20)
n= *_i32(a,uint32(g))
bp= *_i32(a,uint32(l1)+8)
aJ=bp&4
if aJ!=0{goto F
}
if uint32(b)<=uint32(n){goto d
}
bs= *_i32(a,uint32(l1)+16)
U=n
V=bs+n<<5+8
G:bt=int32(*_u8(a,uint32(V)))
if bt!=0{d=U
goto m
}
aL=U+1
if b!=aL{U=aL
V=V+32
goto G
}
d:w= *_i32(a,uint32(l1)+20)
p= *_i32(a,uint32(g))
by= *_i32(a,uint32(l1)+8)
aP=by&4
if aP!=0{goto H
}
ad=3
if uint32(w)<=uint32(p){q=ad
goto e
}
bB= *_i32(a,uint32(l1)+16)
ae=p
af=bB+p<<5+8
I:bC=int32(*_u8(a,uint32(af)))
if bC!=0{B=ae
aS=ad
goto n
}
aR=ae+1
if w!=aR{ae=aR
af=af+32
goto I
}
q=ad
e:aV=q
J:if aV==1{goto w
}
r=x
goto a
r:Fn8050(m,l1,l0)
a=m.M
aY=m.ExcPending
if aY==0{aZ= *_i32(a,uint32(l0)+20)
ao=aZ
goto s
}
return 0
j:if uint32(s)<=uint32(y){i=au
goto b
}
if ar!=0{goto K
}
a6= *_i32(a,uint32(l1)+16)
av=a6+y<<5
aw= *_i32(a,uint32(av)+24)
if aw!=0{goto L
}
bE= *_i64(a,uint32(av)+16)
*_i64(a,uint32(c))=bE
M:i=2
goto b
t:C=3
if uint32(s)<=uint32(h){i=C
goto b
}
a2= *_i32(a,uint32(l1)+16)
D=h
E=a2+h<<4+8
N:a3=int32(*_u8(a,uint32(E)))
if a3!=0{y=D
au=C
goto j
}
as=D+1
if s!=as{D=as
E=E+16
goto N
}
i=C
goto b
K: *_i64(a,uint32(c))=base.I64_extend_i32_u(y)
goto M
L: *_i32(a,uint32(c+ap))=aw
ax=1
goto v
k:if uint32(u)<=uint32(z){k=t
goto c
}
aB= *_i32(a,uint32(l1)+16)
if ay!=0{goto O
}
k=aB+z<<5
goto c
x:if uint32(u)<=uint32(j){k=t
goto c
}
a8= *_i32(a,uint32(l1)+16)
I=j
J=a8+j<<4+8
P:a9=int32(*_u8(a,uint32(J)))
if a9!=0{z=I
goto k
}
az=I+1
if u!=az{I=az
J=J+16
goto P
}
k=t
goto c
O:A=aB+z<<4
goto z
h:bm=base.B2i32(uint32(e)<=uint32(l))
if uint32(e)<=uint32(l){goto Q
}
R=2
R:if aD!=0{v=R
goto g
}
if uint32(e)<=uint32(l){v=R
goto g
}
bn= *_i32(a,uint32(l1)+16)
bo= *_i32(a,uint32(bn+l<<5)+24)
if bo!=0{goto S
}
aH=2
T:v=aH
goto g
B:if uint32(e)<=uint32(f){l=f
goto h
}
bi= *_i32(a,uint32(l1)+16)
N=f
O=bi+f<<5+8
U:bj=int32(*_u8(a,uint32(O)))
if bj!=0{l=N
goto h
}
aE=N+1
if e!=aE{N=aE
O=O+32
goto U
}
aI=3
goto D
Q:R=3
goto R
S:aH=1
goto T
E:r= -1
goto a
m:if uint32(b)<=uint32(d){goto d
}
aM=b-1
if aJ!=0{goto V
}
if d==aM{o=b
goto f
}
bv= *_i32(a,uint32(l1)+16)
Y=bv+d<<5+40
Z=d+1
W:bx=int32(*_u8(a,uint32(Y)))
if bx==0{goto X
}
o=Z
f: *_i32(a,uint32(g))=o
goto d
F:if uint32(b)<=uint32(n){goto d
}
bq= *_i32(a,uint32(l1)+16)
S=n
T=bq+n<<4+8
Y:br=int32(*_u8(a,uint32(T)))
if br!=0{d=S
goto m
}
aK=S+1
if b!=aK{S=aK
T=T+16
goto Y
}
goto d
Z:W=bu+d<<4+24
X=d+1
aa:bw=int32(*_u8(a,uint32(W)))
if bw==0{goto ab
}
o=X
goto f
V:if d==aM{o=b
goto f
}
bu= *_i32(a,uint32(l1)+16)
goto Z
ab:aN=X+1
if aN!=b{W=W+16
X=aN
goto aa
}
o=b
goto f
X:aO=Z+1
if aO!=b{Y=Y+32
Z=aO
goto W
}
o=b
goto f
n:if uint32(w)<=uint32(B){q=aS
goto e
}
if aP!=0{goto ac
}
bD= *_i32(a,uint32(l1)+16)
aT=bD+B<<5
aU= *_i32(a,uint32(aT)+24)
if aU!=0{goto ad
}
bF= *_i64(a,uint32(aT)+16)
*_i64(a,uint32(c))=bF
ae:q=2
goto e
H:aa=3
if uint32(w)<=uint32(p){q=aa
goto e
}
bz= *_i32(a,uint32(l1)+16)
ab=p
ac=bz+p<<4+8
af:bA=int32(*_u8(a,uint32(ac)))
if bA!=0{B=ab
aS=aa
goto n
}
aQ=ab+1
if w!=aQ{ab=aQ
ac=ac+16
goto af
}
q=aa
goto e
ac: *_i64(a,uint32(c))=base.I64_extend_i32_u(B)
goto ae
ad: *_i32(a,uint32(c+12))=aU
aV=1
goto J
}
func Fn8668(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,A,b,B,l,C,n,c,g,o,D,E,f,p,q,F int32
var G,r,s,H,I,J,K,L,N,O,P,Q,t,u,v,w int32
var R,i,x,S,h,T,j,y,U,k,V,d int32
var W,z,X int64
_=K
e=0
A=m.G0
b=A-48
m.G0=b
B= *_i32(a,uint32(l0)+24)
if B==e{d=e
goto a
}
*_i32(a,uint32(l1)+36)=2
*_i32(a,uint32(l1)+24)=b+32
*_i32(a,uint32(l1)+28)=b
l= *_i32(a,uint32(l0)+20)
if l==0{d=e
goto a
}
C= *_i32(a,uint32(l0)+16)
n=e
c=C
g=e
o=l
f:D=int32(*_u8(a,uint32(l0)+8))
if D&4!=0{goto g
}
E= *_i32(a,uint32(c)+24)
W= *_i64(a,uint32(c)+16)
f=E
z=W
p=g
q=c+32
h:F=int32(*_u8(a,uint32(c)+8))
if F==0{goto b
}
if f==0{goto i
}
*_i32(a,uint32(b)+16)=f
G=int32(*_u8(a,uint32(f)+4))
if G&64!=0{goto j
}
r=262
k:s=r
l: *_i32(a,uint32(b)+24)=s
H= *_i32(a,uint32(c))
I= *_i32(a,uint32(c)+4)
J= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=J
*_i32(a,uint32(b)+4)=I
*_i32(a,uint32(b))=H
K=Fn12021(m,l1,l2)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
N=int32(*_u8(a,uint32(b)+40))
switch N{case 0:d= -1
goto a
default:case 2:goto m
case 3:goto n
}
O=Fn13668(m,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
Fn13803(m,b+32)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
if l5==O{goto b
}
d:if l4!=0{goto o
}
p:j=1
if l3==0{d=j
goto a
}
y= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l3)+8)=y
U= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3)+4)=U
k= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=k
if y&65280==0{d=j
goto a
}
V= *_i32(a,uint32(k))
*_i32(a,uint32(k))=V+1
d=j
a:m.G0=b+48
return d
q:d=0
goto a
g:f=n
z=base.I64_extend_i32_u(g)
p=g+1
q=c+16
goto h
b:t=o-1
if t!=0{n=f
c=q
g=p
o=t
goto f
}
goto q
i: *_i64(a,uint32(b)+16)=z
s=4
goto l
j:r=6
goto k
c:return 0
n:if l5==0{goto d
}
goto b
m:if l5!=0{goto d
}
goto b
o:u= *_i32(a,uint32(b)+8)
if u&65280==0{goto r
}
if u&255==10{goto s
}
i=b
t:x= *_i32(a,uint32(i))
S= *_i32(a,uint32(x))
*_i32(a,uint32(x))=S+1
h=i
e:X= *_i64(a,uint32(h))
T= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l4)+8)=T
*_i64(a,uint32(l4))=X
goto p
r:h=b
goto e
s:v= *_i32(a,uint32(b))
w=v+8
R=int32(*_u8(a,uint32(v)+17))
if R==0{h=w
goto e
}
i=w
goto t
}
func Fn8917(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,N,x,O,o,P,Q,y,z,R,p,A,S,q,r,s int32
var t,T,U,d,e,V,b,W,f,B,X,C,D,g,c,E int32
var F,Y,G,Z,h,u,H,aa,ab,ac,v,ad,i,I,J,j int32
var k,ae,K,af,l,w,ag,ah,ai,L int32
var aj,ak int64
n=0
N= *_i32(a,uint32(l0)+28)
if N!=2{goto e
}
o=l0+48
P=int32(*_u8(a,uint32(l0)+56))
if P==6{goto f
}
y=1
z=Fn11520(m,o,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if z!=0{p=z
goto c
}
q=4
r=o
s=y
t=9
d:Fn11503(m,t,s,0,q,r)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
g:U= *_i32(a,uint32(p)+16)
d=0
e= *_i32(a,uint32(A))
V= *_i32(a,uint32(e)+24)
b=Fn11465(m,V,16,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f= *_i32(a,uint32(e)+20)
if f==0{l=d
goto b
}
B= *_i32(a,uint32(e)+16)
if f!=1{goto h
}
j=d
k=B
i:ae=int32(*_u8(a,uint32(k)+8))
if ae==0{l=j
goto b
}
ak= *_i64(a,uint32(k))
K=b+j<<4
af= *_i32(a,uint32(k)+8)
*_i32(a,uint32(K)+8)=af
*_i64(a,uint32(K))=ak
l=j+1
b:w=Fn8915(m,p+20,U,b,l,-1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn11415(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if w!=0{goto j
}
k:return
e:x=2
Fn11502(m,x,x)
a=m.M
O=m.ExcPending
if O==0{q=n
r=n
s=n
t=1
goto d
}
a:return
c:A=l0- -64
S=int32(*_u8(a,uint32(l0)+72))
if S==7{goto g
}
q=6
r=A
s=2
t=9
goto d
f:Q= *_i32(a,uint32(o))
p=Q
goto c
h:X= *_i32(a,uint32(e)+8)
C=X<<2&16
D=32-C
g=d
c=B
E=f& -2
l:F=c+8
Y=int32(*_u8(a,uint32(F)))
if Y!=0{goto m
}
h=g
n:u=c+(0-C)
H=u+40
aa=int32(*_u8(a,uint32(H)))
if aa!=0{goto o
}
i=h
p:I=c+D+D
J=E-2
if J!=0{g=i
c=I
E=J
goto l
}
if f&1==0{l=i
goto b
}
j=i
k=I
goto i
m:aj= *_i64(a,uint32(c))
G=b+g<<4
Z= *_i32(a,uint32(F))
*_i32(a,uint32(G)+8)=Z
*_i64(a,uint32(G))=aj
h=g+1
goto n
o:ab= *_i32(a,uint32(u+32))
ac= *_i32(a,uint32(u+36))
v=b+h<<4
ad= *_i32(a,uint32(H))
*_i32(a,uint32(v)+8)=ad
*_i32(a,uint32(v)+4)=ac
*_i32(a,uint32(v))=ab
i=h+1
goto p
j: *_i32(a,uint32(l1))=w
ai= *_i32(a,uint32(w)+4)
if ai&64!=0{goto q
}
L=262
r: *_i32(a,uint32(l1)+8)=L
goto k
q:L=6
goto r
}
func Fn9165(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,s,A,B,i,t,j,C,D,k,u,l,E,F,n,v int64
var o,p,q,G,H,w,I,J,K,L,d,e,N int64
var O,b,f,P,Q,g,R,S,h,T,U,V,x,y,W,X int32
var z,r int32
_=W
c=0
O=m.G0
b=O-48
m.G0=b
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
s=1
if l1==0{goto e
}
f=Fn13251(m,l1,8455635,11)
a=m.M
if f!=0{goto f
}
j=65536
g:g=Fn13251(m,l1,8455745,9)
a=m.M
if g!=0{goto h
}
l=4
i:h=Fn13251(m,l1,8600508,7)
a=m.M
if h==0{o=s
p=j
q=l
goto c
}
T=int32(*_u8(a,uint32(h)+8))
if T==4{goto j
}
F=Fn13641(m,h,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
n=F
k:if 4026531840<=n{goto l
}
v=n
m:o=v&4294967295
p=j
q=l
c:if l0==0{d=c
e=0
goto b
}
V= *_i32(a,uint32(l0)+16)
if uint32(V)<11{d=c
e=0
goto b
}
G= *_i64(a,uint32(l0)+20)
x=l0+28
H=int64(*_u8(a,uint32(x)))
if G^7580242547573940516|(H^36)==0{goto n
}
w=0
I= *_i64(a,uint32(l0)+20)
J=int64(*_u16(a,uint32(x)))
if I^7580242547573940516|(J^9316)!=w{d=c
e=w
goto b
}
y=30
o: *_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+40
W=Fn37960(m,l0+y,9010657,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
K= *_i64(a,uint32(b)+32)
L= *_i64(a,uint32(b)+24)
d=K
e=L
b:z=1
if e!=q{r=z
goto d
}
if d!=p{r=z
goto d
}
N= *_i64(a,uint32(b)+16)
r=base.B2i32(o!=N)
d:m.G0=b+48
return r
e:o=s
p=65536
q=4
goto c
f:P=int32(*_u8(a,uint32(f)+8))
if P==4{goto p
}
B=Fn13641(m,f,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
i=B
q:if 4026531840<=i{goto r
}
t=i
s:j=t&4294967295
goto g
p:A= *_i64(a,uint32(f))
i=A
goto q
a:return 0
r:t=4026531840
goto s
h:R=int32(*_u8(a,uint32(g)+8))
if R==4{goto t
}
D=Fn13641(m,g,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k=D
u:if 4026531840<=k{goto v
}
u=k
w:l=u&4294967295
goto i
t:C= *_i64(a,uint32(g))
k=C
goto u
v:u=4026531840
goto w
j:E= *_i64(a,uint32(h))
n=E
goto k
l:v=4026531840
goto m
n:y=29
goto o
}
func Fn11059(m*base.Module,l0 int32)int32{a:=m.M
var b,l,f,s,K,L,t,u,N,n,O,v,d,o,i,P int32
var Q,e,g,R,w,S,x,y,p,T,U,j,V,z,q,W int32
var A,B,X,k,c,h,C,Y,Z,aa,D,ab,E,F,G,H int32
var I,r int32
var J,ac,ad int64
_=W
b= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(l0)+12)
f=Fn37982(m,b,10,l)
a=m.M
if f!=0{goto h
}
t= *_i32(a,uint32(l0)+8)
if l<t{goto i
}
u=0
*_u8(a,uint32(b+t))=uint8(u)
H=u
I=b
j: *_i32(a,uint32(l0)+12)=H
r=I
a:return r
b:i= *_i32(a,uint32(l0))
if d<=0{e=d
g=i
goto c
}
if o==i{e=d
g=i
goto c
}
if d!=0{goto k
}
l:P= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(l0))
e=P
g=Q
c: *_i32(a,uint32(l0)+4)=g
R=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if R&1!=0{goto m
}
w=320
n:J= *_i64(a,uint32(w)+uint32(_consts[62]))
if 0<J{goto o
}
p:S= *_i32(a,uint32(l0)+8)
x=S-e
if x<=0{k=e
c=g
goto d
}
y=e
p=x
q:T= *_i32(a,uint32(l0))
U= *(*int32)(unsafe.Add(a,_consts[63]))
j=m.T0[U].(func(*base.Module,int32,int32)int32)(m,T+y,p)
a=m.M
V=m.ExcPending
if V!=0{goto r
}
z= *_i32(a,uint32(l0)+12)
if j<=0{B=z
goto s
}
q=z+j
*_i32(a,uint32(l0)+12)=q
W=28087264
ad= *(*int64)(unsafe.Add(a,_consts[64]))
*(*int64)(unsafe.Add(a,_consts[64]))=ad+base.I64_extend_i32_u(j)
A=p-j
if 0<A{y=q
p=A
goto q
}
B=q
s:X= *_i32(a,uint32(l0)+4)
k=B
c=X
d:h=Fn37982(m,c,10,k)
a=m.M
if h!=0{goto t
}
E= *_i32(a,uint32(l0)+8)
if k<E{r=0
goto a
}
F=0
*_u8(a,uint32(E+c))=uint8(F)
G=F
u:H=G
I=c
goto j
e:n=f+1
*_i32(a,uint32(l0)+4)=n
O= *_i32(a,uint32(l0)+12)
v=O+(b-n)
*_i32(a,uint32(l0)+12)=v
if b!=0{r=b
goto a
}
d=v
o=n
goto b
f:N=0
*_u8(a,uint32(f))=uint8(N)
goto e
h:if f-b<=0{goto f
}
s=f-1
K=int32(*_u8(a,uint32(s)))
if K!=13{goto f
}
L=0
*_u8(a,uint32(s))=uint8(L)
goto e
i:d=l
o=b
goto b
k:base.MemoryCopy(m,i,o,d)
goto l
m:w=480
goto n
o:ac= *(*int64)(unsafe.Add(a,_consts[64]))
if J<ac{k=e
c=g
goto d
}
goto p
r:return 0
t:if h-c<=0{goto g
}
C=h-1
Y=int32(*_u8(a,uint32(C)))
if Y!=13{goto g
}
Z=0
*_u8(a,uint32(C))=uint8(Z)
v:D=h+1
*_i32(a,uint32(l0)+4)=D
ab= *_i32(a,uint32(l0)+12)
G=ab+(c-D)
goto u
g:aa=0
*_u8(a,uint32(h))=uint8(aa)
goto v
}
func Fn11265(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var f,b,h,j,k,c,o,p,q,r,s,t,u,v,l,w int32
var g,x,y,z,A,B,d,C,i,D,E,F,G,H,I,n int32
var J,K,L,N,O,P,e,Q,R int32
var S,T,U int64
f=m.G0
b=f+ -64
m.G0=b
h= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=j|128
k=4
*_i32(a,uint32(b)+40)=k
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(l2)
*_i32(a,uint32(b)+24)=k
*_i64(a,uint32(b)+16)=l1
c=Fn11437(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(c)+16)=11
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
p=0
*_u8(a,uint32(c)+31)=uint8(p)
S= *(*int64)(unsafe.Add(a,_consts[65]))
*_i64(a,uint32(c)+20)=S
q= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(c)+27)=q
r= *_i32(a,uint32(h)+8)
s=Fn12025(m,r,c,f+-16,2,f+-48)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(c)+4))
if u&64!=0{goto c
}
v= *_i32(a,uint32(c))
l=v-1
*_i32(a,uint32(c))=l
if l!=0{goto c
}
Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:g= -1
switch s+1{case 0:goto e
case 1:goto f
default:e=g
}
b:Fn13803(m,f+-16)
a=m.M
Q=m.ExcPending
if Q==0{R= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=R&-129|j&128
m.G0=b- -64
return e
}
a:return 0
f:y=int32(*_u8(a,uint32(b)+56))
if y==0{e=g
goto b
}
z=Fn13668(m,f+-16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{e=g
goto b
}
Fn13803(m,f+-16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+56)=0
d=Fn11437(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(d)+16)=11
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
i=0
*_u8(a,uint32(d)+31)=uint8(i)
T= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(d)+20)=T
D= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(d)+27)=D
E= *_i32(a,uint32(h)+8)
F=Fn12025(m,E,d,f+-16,i,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(d)+4))
if H&64!=0{goto d
}
I= *_i32(a,uint32(d))
n=I-1
*_i32(a,uint32(d))=n
if n!=0{goto d
}
Fn11415(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d:switch F+1{case 0:goto g
case 1:goto h
default:e=g
goto b
}
e:x= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=x|1
e=g
goto b
g:L= *_i32(a,uint32(h))
N= *_i32(a,uint32(L)+12)
O= *_i32(a,uint32(N)+4)
*_i32(a,uint32(b))=O+20
Fn11193(m,l0,0,2,1,39,9602344,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=g
goto b
h:K=int32(*_u8(a,uint32(b)+56))
if K!=4{e=g
goto b
}
U= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l3))=U
e=0
goto b
}
func Fn11644(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,b,c,d,e int32
a= *(*int32)(unsafe.Add(f,uint32(l0)+16))
if a&2!=0{if l1!=0{b=8502995
}else{b=8502413
}
return b
}
if a&1!=0{if l1!=0{c=8996001
}else{c=8995714
}
return c
}
if a&268435456!=0{if l1!=0{d=8771524
}else{d=8769402
}
return d
}
if l1!=0{e=8549520
}else{e=8549002
}
return e
}
func Fn11706(m*base.Module,l0 int32)int32{a:=m.M
var t,K,b,e,l,n,o,p,L,N,O,u,P,v,w,Q int32
var x,h,y,k,z,q,R,r,S,T,A,U,B,C,D,E int32
var i,F,s,V,c,d,W,X,Y,j,Z,aa,f,ab,G,H int32
var I,J,ac,ad,ae,g int32
_,_=N,S
t=0
K=m.G0
b=K-16
m.G0=b
*_i64(a,uint32(b)+8)=0
e=t
l=t
n=23683520
e:if int32(uint32(l0)>>(uint(l)%32))&1!=0{goto f
}
i=e
g:F=l+1
if F!=7{e=i
l=F
n=n+4
goto e
}
if i!=0{goto h
}
ae= *(*int32)(unsafe.Add(a,_consts[1]))
g=ae
a:m.G0=b+16
return g
f:if e==0{goto i
}
o= *_i32(a,uint32(e)+16)
if o==0{h=e
goto c
}
p=o+2
L= *_i32(a,uint32(b)+12)
if uint32(L)<=uint32(p){goto j
}
v=e
w=o
k:Q=8236
*_u16(a,uint32(v+w)+20)=uint16(Q)
x= *_i32(a,uint32(b)+8)
*_i32(a,uint32(x)+16)=p
h=x
c:y= *_i32(a,uint32(n))
k=Fn37997(m,y)
a=m.M
if h!=0{goto l
}
r=k
m:S=Fn13743(m,b+8,r,0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
A= *_i32(a,uint32(b)+8)
U= *_i32(a,uint32(A)+16)
B=A
C=r
D=U
n:if k!=0{goto o
}
p:E= *_i32(a,uint32(b)+8)
*_i32(a,uint32(E)+16)=C
i=E
goto g
i:h=0
goto c
j:N=Fn13743(m,b+8,p,0)
a=m.M
O=m.ExcPending
if O==0{u= *_i32(a,uint32(b)+8)
P= *_i32(a,uint32(u)+16)
v=u
w=P
goto k
}
b:return 0
l:z= *_i32(a,uint32(h)+16)
q=z+k
R= *_i32(a,uint32(b)+12)
if uint32(q)<uint32(R){B=h
C=q
D=z
goto n
}
r=q
goto m
o:base.MemoryCopy(m,B+D+20,y,k)
goto p
h:s=0
V= *_i32(a,uint32(i)+16)
*_u8(a,uint32(i+V)+20)=uint8(s)
c= *_i32(a,uint32(b)+8)
if c==s{g=s
goto a
}
d= *_i32(a,uint32(c)+16)
W= *_i32(a,uint32(b)+12)
if uint32(W)<=uint32(d){goto q
}
X=int32(*_u8(a,uint32(c)+4))
if X&64!=0{goto d
}
Y= *_i32(a,uint32(c))
if Y!=1{goto d
}
j=Fn11467(m,c,1,d,24)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=d
aa= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=aa& -513
g=j
goto a
q:g=c
goto a
d:f=Fn11462(m,(d+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
G= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(G){goto r
}
H=G
s:I=H+1
if I!=0{goto t
}
u:ac=int32(*_u8(a,uint32(c)+4))
if ac&64!=0{g=f
goto a
}
ad= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ad-1
g=f
goto a
r:H=d
goto s
t:J=20
base.MemoryCopy(m,f+J,c+J,I)
goto u
}
func Fn11814(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,c,h,u,G,H,I,i,J,j,k,K,v,l,n int32
var o,w,x,y,p,z,q,L,r,N,O,P,Q,d,A,s int32
var B,R,S,f,T,U,C,V,g,W,X,t,Y,e,D,Z int32
var E,aa int32
var ab,ac int64
F=m.G0
b=F-96
m.G0=b
c= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(l1)+24)
if h&4194304!=0{goto f
}
u= *_i32(a,uint32(c)+4)
if u&262144!=0{goto g
}
d=c
A=h
h:s= *_i32(a,uint32(l1)+16)
B= *_i32(a,uint32(d)+12)
if A&776!=0{goto i
}
C=0
Fn11794(m,l0,d,B,s,C,1,C)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
g= *_i32(a,uint32(l0))
W= *_i32(a,uint32(g)+52)
*_i32(a,uint32(g)+52)=W|8388608
X= *_i32(a,uint32(g)+204)
if X!=0{goto d
}
t=g
j:Y= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+4)=Y|16
d:if d!=b+4{goto a
}
e= *_i32(a,uint32(d)+8)
D= *_i32(a,uint32(e)+4)
if D&64!=0{goto a
}
Z= *_i32(a,uint32(e))
E=Z-1
*_i32(a,uint32(e))=E
if E!=0{goto a
}
if D&128!=0{goto k
}
Fn11415(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
a:m.G0=b+96
return
f: *_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=c-48
goto a
g:if h&776==0{goto c
}
G= *_i32(a,uint32(l1)+16)
H= *_i32(a,uint32(G)+16)
I= *(*int32)(unsafe.Add(a,_consts[69]))
if H!=I{goto c
}
i= *_i32(a,uint32(c)+8)
J= *(*int32)(unsafe.Add(a,_consts[46]))
j= *_i32(a,uint32(J)+100)
if i!=j{goto l
}
m:Fn13573(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
r= *_i32(a,uint32(l1)+16)
N= *_i32(a,uint32(r))
*_i32(a,uint32(r))=N+1
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=r
goto a
c:base.MemoryFill(m,b+4,int32(0),int32(92))
*_i32(a,uint32(b)+60)=8738
*_i32(a,uint32(b)+8)=u&22544
O=1
*_u8(a,uint32(b)+4)=uint8(O)
ab= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+12)=ab
ac= *_i64(a,uint32(c)+28)
*_i64(a,uint32(b)+32)=ac
Fn13573(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q= *_i32(a,uint32(l1)+24)
d=b+4
A=Q
goto h
l:k= *_i32(a,uint32(i)+16)
K= *_i32(a,uint32(j)+16)
if k!=K{goto c
}
v=20
l=0
if k==l{q=l
goto e
}
n=i+v
o=j+v
w=k
n:x=int32(*_u8(a,uint32(n)))
y=int32(*_u8(a,uint32(o)))
if x==y{goto o
}
q=x-y
e:if q!=0{goto c
}
goto m
o:p=1
z=w-p
if z!=0{n=n+p
o=o+p
w=z
goto n
}
q=l
goto e
b:return
i:R= *_i32(a,uint32(s)+16)
Fn11794(m,l0,d,B,R,s,1,0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
f= *_i32(a,uint32(l0))
T= *_i32(a,uint32(f)+52)
*_i32(a,uint32(f)+52)=T|8388608
U= *_i32(a,uint32(f)+204)
if U==0{t=f
goto j
}
goto d
k:Fn38023(m,e)
a=m.M
goto a
}
func Fn11857(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var F,G,H,s,d,I,e,t,J,b,K,L,N,O,i,P int32
var Q,R,S,T,U,j,V,u,k,v,f,g,w,W,X,x int32
var l,y,n,h,Y,z,Z,c,aa,ab,ac,ad,A,ae,B,o int32
var p,af,ag,C,ah,ai,aj,q,ak,al,am,an,ao,ap,D int32
var E,aq,ar,r,as int64
_=aq
F=0
*_u8(a,uint32(l2))=uint8(F)
G=int32(*_u8(a,uint32(l0)+20))
if G==92{goto i
}
b=l0+20
switch l1{case 0:goto j
default:case 2:goto k
}
if l4==0{goto c
}
if l3!=0{goto l
}
z=Fn13252(m,l4,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if z==0{goto c
}
c=z
m:aa=1
*_u8(a,uint32(l2))=uint8(aa)
ab=int32(*_u8(a,uint32(c)+4))
if ab&64!=0{D=c
goto f
}
ac= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ac+1
return c
i:H=1
*_u8(a,uint32(l2))=uint8(H)
s= *_i32(a,uint32(l0)+16)
d=Fn11462(m,(s+27)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
e=s-1
*_i32(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
t=d+20
if e!=0{goto n
}
o:J=0
*_u8(a,uint32(e+t))=uint8(J)
return d
a:return 0
n:base.MemoryCopy(m,t,l0+21,e)
goto o
f:return D
b:D=l0
goto f
k:O=1
*_u8(a,uint32(l2))=uint8(O)
i= *(*int32)(unsafe.Add(a,_consts[70]))
if i!=0{goto p
}
T=int32(*_u8(a,uint32(l0)+4))
if T&64!=0{goto b
}
U= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=U+1
goto b
j:K=1
*_u8(a,uint32(l2))=uint8(K)
L=int32(*_u8(a,uint32(l0)+4))
if L&64!=0{goto b
}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=N+1
goto b
p:P= *_i32(a,uint32(i)+16)
Q= *_i32(a,uint32(l0)+16)
R=Fn13786(m,i+20,P,9165863,1,b,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return R
c:ad= *_i32(a,uint32(l0)+16)
A=Fn37982(m,b,92,ad)
a=m.M
if A==0{goto d
}
ae=1
*_u8(a,uint32(l2))=uint8(ae)
B= *(*int32)(unsafe.Add(a,_consts[71]))
if B==0{goto d
}
o=A-b
p=Fn13250(m,B,b,o)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if p==0{goto d
}
ag= *_i32(a,uint32(p)+16)
C=1
ah= *_i32(a,uint32(l0)+16)
ai=Fn13786(m,p+20,ag,9165863,C,o+b+C,ah+(o^-1))
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return ai
l:E= *_i64(a,uint32(l0)+8)
if E==0{goto q
}
r=E
r:j= *_i32(a,uint32(l4)+16)
V= *_i32(a,uint32(l4)+12)
u= *_i32(a,uint32(j+(V|base.I32_wrap_i64(r))<<2))
if u== -1{goto s
}
k=u+j
v= *_i32(a,uint32(k)+24)
if v==l0{n=k
goto g
}
f=k
g=v
t:as= *_i64(a,uint32(f)+16)
if as!=r{goto e
}
if g==0{goto e
}
w= *_i32(a,uint32(g)+16)
W= *_i32(a,uint32(l0)+16)
if w!=W{goto e
}
X=Fn37983(m,g+20,l0+20,w)
a=m.M
if X==0{n=f
goto g
}
e:x= *_i32(a,uint32(f)+12)
if x== -1{goto u
}
l=x+j
y= *_i32(a,uint32(l)+24)
if y!=l0{f=l
g=y
goto t
}
n=l
g:h=n
h:if h==0{goto c
}
Y= *_i32(a,uint32(h))
c=Y
goto m
q:aq=Fn13772(m,l0)
a=m.M
ar= *_i64(a,uint32(l0)+8)
r=ar
goto r
s:h=0
goto h
u:h=0
goto h
d:q= *(*int32)(unsafe.Add(a,_consts[70]))
if q!=0{goto v
}
ao=int32(*_u8(a,uint32(l0)+4))
if ao&64!=0{goto b
}
ap= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ap+1
goto b
v:ak= *_i32(a,uint32(q)+16)
al= *_i32(a,uint32(l0)+16)
am=Fn13786(m,q+20,ak,9165863,1,b,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
return am
}
func Fn12161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,g,A,f,B,C,b,c,j,D,k,E,l,n,F,o int32
var G,H,p,I,J,q,K,L,N,r,e,O,s,h,P,t int32
var Q,u,R,S,v,T,U,V,w,W,X,Y,Z,i,aa,x int32
var ab,y,ac,ad,ae,d int32
_=X
z= *_i32(a,uint32(l1)+8)
g=l0+z
A= *_i32(a,uint32(l1)+4)
f=l0+A
B=int32(*_u8(a,uint32(f)+8))
if B!=6{goto c
}
C=int32(*_u8(a,uint32(g)+8))
if C!=6{goto c
}
b= *_i32(a,uint32(g))
c= *_i32(a,uint32(f))
j= *_i32(a,uint32(c)+16)
if j==0{goto e
}
n= *_i32(a,uint32(b)+16)
if n==0{goto f
}
L= *_i32(a,uint32(c)+4)
N= *_i32(a,uint32(b)+4)
r=j+n
e=Fn11462(m,(r+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i32(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=1
s=e+20
h= *_i32(a,uint32(c)+16)
if h!=0{goto g
}
h:P= *_i32(a,uint32(b)+16)
t=P+1
if t!=0{goto i
}
j: *_i32(a,uint32(e)+4)=L&N&512|22
Q= *_i32(a,uint32(l1)+12)
u=l0+Q
*_i32(a,uint32(u))=e
*_i32(a,uint32(u)+8)=262
R=int32(*_u8(a,uint32(b)+4))
if R&64!=0{d=l1
goto a
}
S= *_i32(a,uint32(b))
v=S-1
*_i32(a,uint32(b))=v
if v!=0{d=l1
goto a
}
Fn11415(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
d=l1
a:return d+28
c: *_i32(a,uint32(l0))=l1
U=int32(*_u8(a,uint32(f)+8))
if U==0{goto k
}
w=f
l:W= *_i32(a,uint32(l1)+12)
X=Fn13677(m,l0+W,w,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z= *_i32(a,uint32(l1)+8)
i=l0+Z
aa=int32(*_u8(a,uint32(i)+9))
if aa==0{goto d
}
x= *_i32(a,uint32(i))
ab= *_i32(a,uint32(x))
y=ab-1
*_i32(a,uint32(x))=y
if y!=0{goto d
}
ac= *_i32(a,uint32(i))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
d:ae= *_i32(a,uint32(l0))
d=ae
goto a
e:D= *_i32(a,uint32(l1)+12)
k=l0+D
*_i32(a,uint32(k))=b
E= *_i32(a,uint32(b)+4)
if E&64!=0{goto m
}
l=262
n: *_i32(a,uint32(k)+8)=l
d=l1
goto a
m:l=6
goto n
f:F= *_i32(a,uint32(l1)+12)
o=l0+F
*_i32(a,uint32(o))=c
G=int32(*_u8(a,uint32(c)+4))
if G&64!=0{goto o
}
H= *_i32(a,uint32(c))
*_i32(a,uint32(c))=H+1
p=262
p: *_i32(a,uint32(o)+8)=p
I=int32(*_u8(a,uint32(b)+4))
if I&64!=0{d=l1
goto a
}
J= *_i32(a,uint32(b))
q=J-1
*_i32(a,uint32(b))=q
if q!=0{d=l1
goto a
}
Fn11415(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
d=l1
goto a
o:p=6
goto p
b:return 0
g:base.MemoryCopy(m,s,c+20,h)
goto h
i:base.MemoryCopy(m,s+h,b+20,t)
goto j
k:Fn12084(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
w=28089048
goto l
}
func Fn12308(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var x,b,g,y,z,o,A,h,B,C,D,E,F,i,G,p int32
var q,r,H,j,s,I,d,t,J,u,f,v,K,L,N,O int32
var P,Q,R,k,S,T,U,V,W,X,Y,l,Z,aa,ab,ac int32
var ad,w,ae,n,af,c,ag,ah,ai,e int32
var aj int64
x=m.G0
b=x-32
m.G0=b
g= *_i32(a,uint32(l0)+4)
if g&7296==0{goto b
}
if g&128==0{goto e
}
y=int32(*_u8(a,uint32(l1)+12))
if y&2!=0{goto e
}
Fn12052(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=28089048
c:m.G0=b+32
return e
b:p= *_i32(a,uint32(l2)+8)
if p&65280==0{d=l2
goto f
}
if p&255==10{goto j
}
j=l2
k:s= *_i32(a,uint32(j))
I= *_i32(a,uint32(s))
*_i32(a,uint32(s))=I+1
d=j
f:t= *_i32(a,uint32(d))
J= *_i32(a,uint32(d)+4)
u= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+24)=u
*_i32(a,uint32(b)+20)=J
*_i32(a,uint32(b)+16)=t
f= *_i32(a,uint32(l0)+28)
v=u&255
if int32(uint32(f)>>(uint(v)%32))&1!=0{goto d
}
K= *_i32(a,uint32(l5)+12)
L= *_i32(a,uint32(K)+4)
if f&29360128==0{k=f
goto g
}
if v!=8{k=f
goto g
}
N= *_i32(a,uint32(t)+16)
O= *_i32(a,uint32(l0)+20)
aj= *_i64(a,uint32(l0+24))
*_i64(a,uint32(b)+8)=aj
P=Fn12058(m,O,b+8,N)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto d
}
R= *_i32(a,uint32(l0)+28)
k=R
g:S=Fn12049(m,k,b+16,int32(uint32(L)>>31),0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto d
}
Fn12059(m,l0,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn13803(m,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=28089048
goto c
e:if l4==0{goto b
}
if g&7168==0{goto b
}
o= *(*int32)(unsafe.Add(a,_consts[50]))
if o==0{goto l
}
h=o
m:B= *_i32(a,uint32(l0)+20)
if h==B{goto n
}
C=int32(*_u8(a,uint32(l0)+5))
if C&8==0{goto o
}
D= *_i32(a,uint32(l0)+32)
E= *_i32(a,uint32(D)+20)
F=Fn13547(m,E,h)
a=m.M
i=F
h:if i!=0{goto b
}
Fn12056(m,l0,8411328)
a=m.M
G=m.ExcPending
if G==0{e=28089048
goto c
}
a:return 0
l:A=Fn12017(m)
a=m.M
h=A
goto m
n:i=1
goto h
o:i=0
goto h
j:q= *_i32(a,uint32(l2))
r=q+8
H=int32(*_u8(a,uint32(q)+17))
if H==0{d=r
goto f
}
j=r
goto k
d:W= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=W& -3
X=int32(*_u8(a,uint32(l1)+9))
if X==0{c=l1
goto i
}
Y=int32(*_u8(a,uint32(l1)+8))
if Y==10{goto p
}
n=l1
q:af= *_i32(a,uint32(n))
*_i32(a,uint32(l3))=af
c=n
i:ag= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+8)=ag
ah= *_i32(a,uint32(b)+20)
*_i32(a,uint32(c)+4)=ah
ai= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c))=ai
e=c
goto c
p:l= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(l)+24)
if Z!=0{goto r
}
w=l+8
ae=int32(*_u8(a,uint32(l)+17))
if ae==0{c=w
goto i
}
n=w
goto q
r:aa= *_i32(a,uint32(l5)+12)
ab= *_i32(a,uint32(aa)+4)
ac=Fn12092(m,l1,b+16,2,int32(uint32(ab)>>31),l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e=ac
goto c
}
func Fn12362(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,e,y,o,p,z,A,b,g,q,B,C,h,D int32
var E,f,F,G,H,I,i,r,J,K,c,j,L,N,O,P int32
var Q,R,d,S,k,T,U,l,s,V,W,X,Y,n,Z,t int32
var aa,u,ab,ac,ad,ae int32
_=Q
v=m.G0
w=m.G4
if v-w<65536{goto g
}
x=m.G0
m.G0=x-32
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l1)+32)
y= *_i32(a,uint32(l1)+8)
o=int32(*_u8(a,uint32(l1)+53))
if o&6!=0{goto h
}
switch o-1{case 0:goto i
default:b=0
case 7:goto j
}
c:g= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(y))
B= *_i32(a,uint32(l0)+40)
C= *_i32(a,uint32(l1)+44)
h=B+C
D= *_i32(a,uint32(g)+20)
E= *_i32(a,uint32(D)+36)
f=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,q,2,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if f!=0{goto k
}
Fn12359(m,g,q,h,b,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:X=int32(*_u8(a,uint32(l1)+53))
if X&6==0{goto d
}
Y= *_i32(a,uint32(l1)+32)
n=l0+Y
Z=int32(*_u8(a,uint32(n)+9))
if Z==0{goto d
}
t= *_i32(a,uint32(n))
aa= *_i32(a,uint32(t))
u=aa-1
*_i32(a,uint32(t))=u
if u!=0{goto d
}
ab= *_i32(a,uint32(n))
Fn13802(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d:ad= *_i32(a,uint32(l0))
ae=m.G0
m.G0=ae+32
return ad+56
g:base.Wasm_trap_unreachable()
for{}
h:b=l0+e
goto c
j:p=l0+e
z=int32(*_u8(a,uint32(p)+8))
if z!=0{b=p
goto c
}
Fn12090(m,e,l0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b=28089048
goto c
i:b=e
goto c
a:return 0
k:G=int32(*_u8(a,uint32(f)+8))
switch G-10{case 0:goto l
default:c=f
case 5:goto m
}
n:j= *_i32(a,uint32(h)+8)
if j==0{goto e
}
L= *_i32(a,uint32(j)+28)
if L&33554431==0{goto e
}
Fn12358(m,j,c,b,l1,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d=c
f:S=int32(*_u8(a,uint32(l1)+27))
if S==0{goto b
}
k= *_i32(a,uint32(d))
T= *_i32(a,uint32(d)+4)
U= *_i32(a,uint32(l1)+12)
l=l0+U
s= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l)+8)=s
*_i32(a,uint32(l)+4)=T
*_i32(a,uint32(l))=k
if s&65280==0{goto b
}
V= *_i32(a,uint32(k))
*_i32(a,uint32(k))=V+1
goto b
l:i= *_i32(a,uint32(f))
r=i+8
J= *_i32(a,uint32(i)+24)
if J==0{c=r
goto n
}
Fn12339(m,i,b,l1,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=r
goto f
m:H=int32(*_u8(a,uint32(l1)+27))
if H==0{goto b
}
I= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+I)+8)=1
goto b
e:O= *_i32(a,uint32(l1)+16)
P= *_i32(a,uint32(O<<2)+uint32(_consts[72]))
Q=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,c,c,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=c
goto f
}
func Fn12372(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,e,z,c,A,h,B,C,b,n,D,E,F,f,G,H int32
var o,I,i,p,J,K,g,L,j,N,O,k,q,P,d,Q int32
var r,R,s,S,t,T,u,v,U,V,l,W,w,X,x,Y int32
var Z,aa int32
var ab int64
y=m.G0
e=y-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
z= *_i32(a,uint32(l1)+4)
c=l0+z
A= *_i32(a,uint32(l1)+8)
h=l0+A
B=int32(*_u8(a,uint32(h)+8))
if B==12{goto g
}
b=h
h:n=int32(*_u8(a,uint32(b)+8))
D= *_i32(a,uint32(l1)+16)
if D==1{goto i
}
if n&255==10{goto c
}
f=Fn11437(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(f))=111669149697
ab= *_i64(a,uint32(b))
H= *_i32(a,uint32(b)+8)
*_i32(a,uint32(f)+24)=0
*_i32(a,uint32(f)+16)=H
*_i64(a,uint32(f)+8)=ab
*_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=f
i=f
p=2
j: *_i32(a,uint32(i))=p
J=int32(*_u8(a,uint32(c)+9))
if J!=0{goto k
}
l: *_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=i
g=c
d:L=int32(*_u8(a,uint32(l1)+27))
if L==0{goto e
}
j= *_i32(a,uint32(g))
N= *_i32(a,uint32(g)+4)
O= *_i32(a,uint32(l1)+12)
k=l0+O
q= *_i32(a,uint32(g)+8)
*_i32(a,uint32(k)+8)=q
*_i32(a,uint32(k)+4)=N
*_i32(a,uint32(k))=j
if q&65280==0{goto e
}
P= *_i32(a,uint32(j))
*_i32(a,uint32(j))=P+1
e:d= *_i32(a,uint32(e)+12)
if d==0{goto b
}
Q= *_i32(a,uint32(d))
r=Q-1
*_i32(a,uint32(d))=r
if r==0{goto m
}
s= *_i32(a,uint32(d)+4)
if s==26{goto n
}
u=d
v=s
o:if v&-1008!=0{goto b
}
Fn13207(m,u)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:V= *_i32(a,uint32(l1)+8)
l=l0+V
W=int32(*_u8(a,uint32(l)+9))
if W==0{goto f
}
w= *_i32(a,uint32(l))
X= *_i32(a,uint32(w))
x=X-1
*_i32(a,uint32(w))=x
if x!=0{goto f
}
Y= *_i32(a,uint32(l))
Fn13802(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f:aa= *_i32(a,uint32(l0))
m.G0=e+16
return aa+28
g:C= *_i32(a,uint32(h))
b=C
goto h
c:if b==c{g=c
goto d
}
o= *_i32(a,uint32(b))
I= *_i32(a,uint32(o))
i=o
p=I+1
goto j
i:if n&255==10{goto c
}
E=Fn12370(m,c,b,e+12,l0)
a=m.M
F=m.ExcPending
if F==0{g=E
goto d
}
a:return 0
k:K= *_i32(a,uint32(c))
*_i32(a,uint32(e)+12)=K
goto l
m:Fn13802(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
n:S=int32(*_u8(a,uint32(d)+17))
if S&2==0{goto b
}
t= *_i32(a,uint32(d)+8)
T= *_i32(a,uint32(t)+4)
u=t
v=T
goto o
}
func Fn12431(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,c,g,r,s,t,u,v,w,x,y,h,i,z,b,j int32
var A,k,l,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var d,P,Q,R,S,n,T,o,U,V,e int32
var f,W,p float64
var X,Y int64
_,_=x,R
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
I= *_i32(a,uint32(b))
b=I+8
goto i
g:r= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+r)+8)=3
return l1+28
d:return e
e:U=Fn12112(m,l0,o)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
e=U
goto d
h:s= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+s)+8)=2
t= *_i32(a,uint32(c)+8)
if t!=0{goto k
}
*_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[12]))
if v!=0{w= *_i32(a,uint32(l0))
return w
}
k:x=27830836
y= *(*int32)(unsafe.Add(a,_consts[73]))
h=y-1
*(*int32)(unsafe.Add(a,_consts[73]))=h
i= *_i32(a,uint32(l1)+8)
if h==0{goto l
}
m:z=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if z==1{o=i
goto e
}
e=i
goto d
c:return 0
l: *(*int32)(unsafe.Add(a,_consts[73]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
f:P= *(*int32)(unsafe.Add(a,_consts[12]))
if P!=0{goto n
}
R=27830836
S= *(*int32)(unsafe.Add(a,_consts[73]))
n=S-1
*(*int32)(unsafe.Add(a,_consts[73]))=n
if n==0{goto o
}
p:T=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if T!=1{e=d
goto d
}
o=d
goto e
a:O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+O)+8)=3
d=l1+28
goto f
b:L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+L)+8)=2
N= *_i32(a,uint32(l1)+8)
d=N
goto f
q:Y= *_i64(a,uint32(b))
if Y!=0{goto a
}
goto b
r:J= *_i32(a,uint32(b))
K= *_i32(a,uint32(J)+24)
if K==0{goto b
}
goto a
j:switch j-3{case 0:goto a
case 1:goto q
case 2:goto s
case 3:goto t
case 4:case 5:goto u
case 6:goto v
default:goto b
}
goto r
v:H= *_i32(a,uint32(b))
X= *_i64(a,uint32(H)+8)
if X!=0{goto a
}
goto b
u:C= *_i32(a,uint32(b))
D= *_i32(a,uint32(C)+20)
E= *_i32(a,uint32(D)+72)
if E==3658{goto a
}
F=Fn13669(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if F!=0{goto a
}
goto b
t:k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+16)
if 1<uint32(l){goto a
}
if l==0{goto b
}
B=int32(*_u8(a,uint32(k)+20))
if B!=48{goto a
}
goto b
s:f= *_f64(a,uint32(b))
if base.F64_ne(f,f)!=0{goto w
}
p=f
x:if base.F64_ne(p,float64(0))!=0{goto a
}
goto b
w:Fn13644(m,18)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
W= *_f64(a,uint32(b))
p=W
goto x
n:Q= *_i32(a,uint32(l0))
return Q
o: *(*int32)(unsafe.Add(a,_consts[73]))=65536
m.Gophper.Yield(m)
a=m.M
goto p
}
func Fn12762(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,d,C,h,o,p,D,i,e,q,E,F,G,b int32
var H,I,J,K,L,N,O,P,Q,r,R,S,T,j,U,V int32
var s,W,X,Y,t,k,f,Z,u,aa,ab,v,w,x,l,ac int32
var n,ad,ae,c,y,af,g int32
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
d=B-16
m.G0=d
*_i32(a,uint32(l0))=l1
C= *_i32(a,uint32(l1)+8)
h=l0+C
o=int32(*_u8(a,uint32(h)+8))
if o!=6{goto f
}
i=h
g:e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(d)+12)=e
q= *_i32(a,uint32(e)+16)
E= *_i32(a,uint32(i))
F= *_i32(a,uint32(e)+20)
G= *_i32(a,uint32(F)+60)
b=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,d+12,E,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b!=0{goto h
}
I= *(*int32)(unsafe.Add(a,_consts[12]))
if I==0{goto i
}
j:N= *_i32(a,uint32(l0))
g=N
b:m.G0=d+16
return g
e:base.Wasm_trap_unreachable()
for{}
h:T=int32(*_u8(a,uint32(b)))
if T!=2{goto d
}
j= *_i32(a,uint32(b)+36)
if j&1!=0{goto k
}
s=j
l:if s!=0{goto d
}
Fn12102(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d:X=int32(*_u8(a,uint32(b)+4))
if X&16==0{goto m
}
*_i32(a,uint32(d)+12)=q
t=q
k=0
n:f= *_i32(a,uint32(l1)+16)
Z= *_i32(a,uint32(b)+44)
u=f+Z+3
aa=int32(*_u8(a,uint32(b)))
if aa!=1{goto o
}
x=u
p:l=x<<4
ac= *(*int32)(unsafe.Add(a,_consts[75]))
n= *(*int32)(unsafe.Add(a,_consts[76]))
if uint32(ac-n)<uint32(l){goto q
}
*(*int32)(unsafe.Add(a,_consts[76]))=n+l
c=n
y=k
r: *_i32(a,uint32(c)+28)=f
*_i32(a,uint32(c)+24)=y
*_i32(a,uint32(c)+16)=t
*_i32(a,uint32(c)+12)=b
af= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(c)+32)=af
g=l1+28
goto b
c:r=0
Fn13876(m,r,8850268,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0))
g=S
goto b
s:Fn12086(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[12]))
if P==0{goto c
}
Q= *_i32(a,uint32(l0))
g=Q
goto b
f:switch o{case 0:goto s
default:goto c
case 10:}
p= *_i32(a,uint32(h))
D=int32(*_u8(a,uint32(p)+16))
if D!=6{goto c
}
i=p+8
goto g
a:return 0
i:J= *_i32(a,uint32(e)+16)
K= *_i32(a,uint32(i))
Fn12076(m,J,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto j
k:U= *(*int32)(unsafe.Add(a,_consts[16]))
V= *_i32(a,uint32(U+j))
s=V
goto l
m:Y= *_i32(a,uint32(d)+12)
t=Y
k=776
goto n
o:ab= *_i32(a,uint32(b)+60)
v= *_i32(a,uint32(b)+20)
if uint32(v)<uint32(f){goto t
}
w=f
u:x=ab+u-w
goto p
t:w=v
goto u
q:ad=Fn12045(m,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=ad
y=k|262144
goto r
}
func Fn12901(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,d,b,i,w,j,k,e,x,y,z,A,B,C,D,E int32
var F,G,c,H,I,f,J,l,K,n,L,N,O,P,Q,o int32
var R,S,T,p,q,U,V,W,X,g,Y,r,Z,s,aa,ab int32
var t int32
var h,ac,u float64
var ad,ae,af int64
_=S
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l1)+4)
d=l0+v
b=d
f:i=int32(*_u8(a,uint32(b)+8))
if i!=10{goto g
}
G= *_i32(a,uint32(b))
b=G+8
goto f
a:H= *(*int32)(unsafe.Add(a,_consts[12]))
if H!=0{goto h
}
if c!=0{goto i
}
X= *_i32(a,uint32(l1)+4)
g=l0+X
Y=int32(*_u8(a,uint32(g)+9))
if Y==0{goto d
}
r= *_i32(a,uint32(g))
Z= *_i32(a,uint32(r))
s=Z-1
*_i32(a,uint32(r))=s
if s!=0{goto d
}
aa= *_i32(a,uint32(g))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
d:t=l1+28
j:return t
k:ae= *_i64(a,uint32(b))
c=base.B2i32(ae!=0)
goto a
g:switch i-3{case 0:goto c
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
default:}
q:c=0
goto a
p:F= *_i32(a,uint32(b))
ad= *_i64(a,uint32(F)+8)
c=base.B2i32(ad!=0)
goto a
o:A= *_i32(a,uint32(b))
B= *_i32(a,uint32(A)+20)
C= *_i32(a,uint32(B)+72)
if C==3658{goto r
}
D=Fn13669(m,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
c=D
goto a
n:y= *_i32(a,uint32(b))
z= *_i32(a,uint32(y)+24)
c=base.B2i32(z!=0)
goto a
c:c=1
goto a
m:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
if 1<uint32(k){goto c
}
e=0
if k==e{c=e
goto a
}
x=int32(*_u8(a,uint32(j)+20))
if x==48{c=e
goto a
}
goto c
l:h= *_f64(a,uint32(b))
if base.F64_ne(h,h)!=0{goto s
}
u=h
t:if base.F64_ne(u,float64(0))!=0{goto c
}
goto q
s:Fn13644(m,18)
a=m.M
w=m.ExcPending
if w==0{ac= *_f64(a,uint32(b))
u=ac
goto t
}
b:return 0
r:c=1
goto a
h:I= *_i32(a,uint32(l1)+4)
f=l0+I
J=int32(*_u8(a,uint32(f)+9))
if J==0{goto e
}
l= *_i32(a,uint32(f))
K= *_i32(a,uint32(l))
n=K-1
*_i32(a,uint32(l))=n
if n!=0{goto e
}
L= *_i32(a,uint32(f))
Fn13802(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
e:O= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+O)+8)=0
P= *_i32(a,uint32(l0))
return P
i:af= *_i64(a,uint32(d))
Q= *_i32(a,uint32(l1)+12)
o=l0+Q
R= *_i32(a,uint32(d)+8)
*_i32(a,uint32(o)+8)=R
*_i64(a,uint32(o))=af
S=27830836
T= *(*int32)(unsafe.Add(a,_consts[73]))
p=T-1
*(*int32)(unsafe.Add(a,_consts[73]))=p
q= *_i32(a,uint32(l1)+8)
if p==0{goto u
}
v:U=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if U!=1{t=q
goto j
}
V=Fn12112(m,l0,q)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
return V
u: *(*int32)(unsafe.Add(a,_consts[73]))=65536
m.Gophper.Yield(m)
a=m.M
goto v
}
func Fn13194(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b,B,q,C,e,D,j,c,E,F,f,G,r,H,k int32
var l,s,t,u,g,v,h,w,I,n,J,K,L,N,O,P int32
var d,Q,R,S,T,U,x,o,V,W,X,y,Y,p,Z,aa int32
var z,ab,ac,ad,ae,af int32
var i,ag int64
A=m.G0
b=A-32
m.G0=b
B= *_i32(a,uint32(l0)+28)
if B!=1{goto e
}
j=l0+48
c= *(*int32)(unsafe.Add(a,_consts[77]))
E=int32(*_u8(a,uint32(l0)+56))
if E==8{goto f
}
n=c
g:if n==0{goto h
}
K= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,K+20,0,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+32
return
i: *(*int32)(unsafe.Add(a,_consts[78]))=0
Fn13860(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:q=1
Fn11502(m,q,q)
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
c:N= *(*int32)(unsafe.Add(a,_consts[79]))
if N!=0{goto j
}
d= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(d)+72)
if Q==2{goto k
}
l:S= *(*int32)(unsafe.Add(a,_consts[80]))
Fn13876(m,S,9073284,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
f:if c==0{goto c
}
F= *_i32(a,uint32(j))
f= *_i32(a,uint32(F)+16)
if f==c{goto c
}
G=int32(*_u8(a,uint32(c)+16))
if G&1!=0{goto m
}
u=f
n:g= *_i32(a,uint32(u)+8)
v=base.B2i32(g==c)
if g==c{h=v
goto d
}
if g!=0{u=g
goto n
}
h=v
d:w=h
o:if w!=0{goto c
}
I= *(*int32)(unsafe.Add(a,_consts[77]))
n=I
goto g
m:r= *_i32(a,uint32(f)+312)
if r==0{goto p
}
H= *_i32(a,uint32(f)+328)
k=H
l=r-1
q:s= *_i32(a,uint32(k))
t=base.B2i32(s==c)
if s==c{h=t
goto d
}
if l!=0{k=k+4
l=l-1
goto q
}
h=t
goto d
p:w=0
goto o
h:Fn11503(m,9,1,0,18,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
j:O= *(*int32)(unsafe.Add(a,_consts[80]))
Fn13876(m,O,8448998,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
r:U= *_i32(a,uint32(d)+192)
x= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(U)+32)=x
o= *(*int32)(unsafe.Add(a,_consts[78]))
if o!=0{goto s
}
t: *(*int32)(unsafe.Add(a,_consts[78]))=d
V= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(d)+108)=V
i=0
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b))=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
W=1
*_u8(a,uint32(b)+24)=uint8(W)
X= *_i32(a,uint32(d)+112)
*_i32(a,uint32(b))=X
y= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(b)+16)=y
Y= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(b)+12)=Y
p= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+8)=p
if y&65280!=0{goto u
}
v:Fn13187(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
z=int32(*_u8(a,uint32(b)+24))
if z&2!=0{goto i
}
*(*int32)(unsafe.Add(a,_consts[78]))=o
if z&1!=0{goto w
}
if l1!=0{goto x
}
Fn13803(m,b+8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
k:R= *_i32(a,uint32(d)+108)
if R==0{goto r
}
goto l
s: *_i32(a,uint32(o)+188)=x
goto t
u:Z= *_i32(a,uint32(p))
*_i32(a,uint32(p))=Z+1
goto v
w:ab= *_i32(a,uint32(b)+8)
Fn11965(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
x:ad= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=ad
ag= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=ag
goto b
}
func Fn13234(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,p,G,e,H,b,I,J,K,L,N,O,P,q,r,c int32
var s,t,u,j,Q,R,S,f,g,T,k,U,v,V,W,w int32
var x,d,y,z,A,l,X,Y,Z,h,aa,n,B,C,D,ab int32
var o,E,ac,i,ad int32
var ae int64
F= *_i32(a,uint32(l0)+28)
if F!=1{goto h
}
b= *_i32(a,uint32(l0)+16)
I=int32(*_u8(a,uint32(b)+64))
if I!=0{goto b
}
J= *_i32(a,uint32(b)+48)
if J==0{goto b
}
K= *_i32(a,uint32(b)+136)
if K!=0{goto b
}
Fn13228(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*_u8(a,uint32(b)+204))
O=N|4
*_u8(a,uint32(b)+204)=uint8(O)
b:P= *_i32(a,uint32(b)+48)
if P==0{goto d
}
q= *_i32(a,uint32(b)+136)
if q==0{f=b
goto e
}
r= *_i32(a,uint32(b)+148)
if r==0{goto i
}
j=r
j:Q= *_i32(a,uint32(j)+48)
if Q!=0{f=j
goto e
}
R=Fn13227(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=R
e:g= *_i32(a,uint32(f)+104)
if g==0{goto c
}
T=int32(*_u8(a,uint32(f)+204))
if T&1!=0{goto c
}
k= *_i32(a,uint32(l0)+48)
U= *_i32(a,uint32(l0)+52)
v= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(g)+8)=v
*_i32(a,uint32(g)+4)=U
*_i32(a,uint32(g))=k
if v&65280==0{goto c
}
V= *_i32(a,uint32(k))
*_i32(a,uint32(k))=V+1
c:Fn13228(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
w= *_i32(a,uint32(b)+136)
if w==0{h=b
goto f
}
x= *_i32(a,uint32(b)+148)
if x==0{goto k
}
l=x
l:X= *_i32(a,uint32(l)+48)
if X!=0{h=l
goto f
}
Y=Fn13227(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=Y
f:aa= *_i32(a,uint32(b)+48)
if aa==0{goto d
}
n=h+56
B= *_i32(a,uint32(h)+64)
if B&65280==0{i=n
goto g
}
if B&255==10{goto m
}
o=n
n:E= *_i32(a,uint32(o))
ac= *_i32(a,uint32(E))
*_i32(a,uint32(E))=ac+1
i=o
g:ae= *_i64(a,uint32(i))
ad= *_i32(a,uint32(i)+8)
*_i32(a,uint32(l1)+8)=ad
*_i64(a,uint32(l1))=ae
d:return
h:p=1
Fn11502(m,p,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
H=m.ExcPending
if H==0{return
}
a:return
i:c=q
o:s= *_i32(a,uint32(c)+136)
if s!=0{c=s
goto o
}
t= *_i32(a,uint32(c)+148)
if t!=0{goto p
}
q: *_i32(a,uint32(c)+148)=b
*_i32(a,uint32(b)+148)=c
j=c
goto j
p:u=0
*_i32(a,uint32(t)+148)=u
*_i32(a,uint32(c)+148)=u
goto q
k:d=w
r:y= *_i32(a,uint32(d)+136)
if y!=0{d=y
goto r
}
z= *_i32(a,uint32(d)+148)
if z!=0{goto s
}
t: *_i32(a,uint32(d)+148)=b
*_i32(a,uint32(b)+148)=d
l=d
goto l
s:A=0
*_i32(a,uint32(z)+148)=A
*_i32(a,uint32(d)+148)=A
goto t
m:C= *_i32(a,uint32(n))
D=C+8
ab=int32(*_u8(a,uint32(C)+17))
if ab==0{i=D
goto g
}
o=D
goto n
}
func Fn13294(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var y,z,ae,af,ag,ah,ai,aj,ak,al,e,A,c,am,B,an int64
var C,ao,D,ap,E,aq,F,ar,G,as,H,i,at,au,av int64
var b,I,J,K,L,k,d,N,l,n,o,p,q,O,P,aw int32
var Q,ax,R,S,g,r,ay,s,t,u,T,U,V,v,W,w int32
var X,az,aA,j,Y,aB,aC,aD,aE,aF,aG,aH,aI,x,Z,aJ int32
var aa,aK,aL,ab,aM,aN,aO,aP,f,h,ac,aQ,aR,aS,aT,ad int32
var aU,aV,aW int32
_,_=aD,aH
y=5381
if 8<=uint32(l2){goto l
}
d=l1
N=l2
c=y
m:switch N-1{case 0:O=d
G=c
goto c
case 1:q=d
F=c
goto d
case 2:p=d
E=c
goto e
case 3:o=d
D=c
goto f
case 4:n=d
C=c
goto g
case 5:l=d
B=c
goto h
case 6:goto n
default:H=c
}
o:i=H|int64(-9223372036854775807-1)
P= *_i32(a,uint32(l0)+8)
if P&12!=0{goto p
}
Q= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l0)+12)
R= *_i32(a,uint32(Q+(ax|base.I32_wrap_i64(i))<<2))
if R== -1{goto i
}
S=R
q:g=S+Q
at= *_i64(a,uint32(g)+16)
if at!=i{goto b
}
r= *_i32(a,uint32(g)+24)
if r==0{goto b
}
ay= *_i32(a,uint32(r)+16)
if ay!=l2{goto b
}
s=0
if l2==s{w=s
goto j
}
t=r+20
u=l1
T=l2
r:U=int32(*_u8(a,uint32(t)))
V=int32(*_u8(a,uint32(u)))
if U==V{goto s
}
w=U-V
j:if w==0{goto t
}
b:X= *_i32(a,uint32(g)+12)
if X!= -1{S=X
goto q
}
i:aF= *_i32(a,uint32(l0)+20)
aG= *_i32(a,uint32(l0)+28)
if uint32(aF)<uint32(aG){goto k
}
aH=Fn13288(m,l0,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
k:x= *_i32(a,uint32(l0)+20)
Z=1
*_i32(a,uint32(l0)+20)=x+Z
aJ= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aJ+Z
aa=(l2+28)& -8
aK= *_i32(a,uint32(l0)+16)
aL= *_i32(a,uint32(l0)+4)
ab=aL&128
if ab!=0{goto u
}
aO=Fn11462(m,aa)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f=aO
v:h=x<<5+aK
*_i32(a,uint32(f)+16)=l2
*_i32(a,uint32(f))=1
*_i32(a,uint32(f)+4)=ab|22
ac=f+20
if l2!=0{goto w
}
x:aQ=0
*_u8(a,uint32(l2+ac))=uint8(aQ)
*_i32(a,uint32(h)+24)=f
*_i64(a,uint32(h)+16)=i
aR= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aR& -17
*_i64(a,uint32(f)+8)=i
av= *_i64(a,uint32(l3))
aS= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(h)+8)=aS
*_i64(a,uint32(h))=av
aT= *_i32(a,uint32(l0)+12)
ad=(aT|base.I32_wrap_i64(i))<<2
aU= *_i32(a,uint32(l0)+16)
aV= *_i32(a,uint32(ad+aU))
*_i32(a,uint32(h)+12)=aV
aW= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aW+ad))=x<<5
return h
l:b=l1
I=l2
z=y
y:J=7
ae=int64(*_i8(a,uint32(b+J)))
af=int64(*_i8(a,uint32(b+6)))
ag=int64(*_i8(a,uint32(b+5)))
ah=int64(*_i8(a,uint32(b+4)))
ai=int64(*_i8(a,uint32(b+3)))
aj=int64(*_i8(a,uint32(b+2)))
ak=int64(*_i8(a,uint32(b+1)))
al=int64(*_i8(a,uint32(b)))
e=33
A=ae+(af+(ag+(ah+(ai+(aj+(ak+(al+z*e)*e)*e)*e)*e)*e)*e)*e
K=8
L=b+K
k=I-K
if uint32(J)<uint32(k){b=L
I=k
z=A
goto y
}
d=L
N=k
c=A
goto m
c:as=int64(*_i8(a,uint32(O)))
H=as+G*33
goto o
d:ar=int64(*_i8(a,uint32(q)))
O=q+1
G=ar+F*33
goto c
e:aq=int64(*_i8(a,uint32(p)))
q=p+1
F=aq+E*33
goto d
f:ap=int64(*_i8(a,uint32(o)))
p=o+1
E=ap+D*33
goto e
g:ao=int64(*_i8(a,uint32(n)))
o=n+1
D=ao+C*33
goto f
h:an=int64(*_i8(a,uint32(l)))
n=l+1
C=an+B*33
goto g
n:am=int64(*_i8(a,uint32(d)))
l=d+1
B=am+c*33
goto h
z:aD=Fn13267(m,l0,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto i
p:if P&8==0{goto z
}
Fn13265(m,l0)
a=m.M
aw=m.ExcPending
if aw==0{goto k
}
a:return 0
t:az=int32(*_u8(a,uint32(g)+8))
if az==12{goto A
}
j=g
B:Y= *_i32(a,uint32(l0)+48)
if Y!=0{goto C
}
D:au= *_i64(a,uint32(l3))
aC= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(j)+8)=aC
*_i64(a,uint32(j))=au
return j
s:v=1
W=T-v
if W!=0{t=t+v
u=u+v
T=W
goto r
}
w=s
goto j
A:aA= *_i32(a,uint32(g))
j=aA
goto B
C:m.T0[Y].(func(*base.Module,int32))(m,j)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto D
u:aM=Fn11413(m,aa)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
f=aM
goto v
w:base.MemoryCopy(m,ac,l1,l2)
goto x
}
func Fn13581(m*base.Module,l0 int32){a:=m.M
var B,C,D,E,c,F,G,n,o,H,I,f,J,K,L,N int32
var O,P,Q,R,p,b,q,S,g,r,T,U,h,V,W,s int32
var i,X,Y,t,j,Z,aa,u,k,ab,ac,v,ad,d,l,ae int32
var af,w,e,x,y,z,ag,ah,A,ai,aj int32
B=m.G0
C=m.G4
if B-C<65536{goto d
}
D=m.G0
m.G0=D-32
E= *_i32(a,uint32(l0)+28)
if E==0{goto a
}
c= *_i32(a,uint32(l0)+40)
if c&1!=0{goto e
}
n=c
f:if n!=0{goto a
}
o= *_i32(a,uint32(l0)+8)
if o!=0{goto g
}
f=c
h:if f&1!=0{goto i
}
O= *_i32(a,uint32(l0)+28)
P=Fn11462(m,O<<4)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(l0)+40)=P
j:R= *_i32(a,uint32(l0)+28)
if R==0{goto a
}
p=0
b=p
q=p
k:S= *_i32(a,uint32(l0)+36)
g=S+b
r=g+8
T=int32(*_u8(a,uint32(r)))
if T==12{goto l
}
ad= *_i32(a,uint32(g+4))
d= *_i32(a,uint32(g))
l= *_i32(a,uint32(l0)+40)
if l&1!=0{goto m
}
w=l
n:e=w+b
x= *_i32(a,uint32(r))
*_i32(a,uint32(e+8))=x
*_i32(a,uint32(e+4))=ad
*_i32(a,uint32(e))=d
if x&65280==0{goto c
}
y= *_i32(a,uint32(d)+4)
if y&15!=8{goto o
}
z=0
p:if z==0{goto q
}
Fn13807(m,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
c:A=q+1
ai= *_i32(a,uint32(l0)+28)
if uint32(A)<uint32(ai){b=b+16
q=A
goto k
}
a:aj=m.G0
m.G0=aj+32
return
d:base.Wasm_trap_unreachable()
for{}
e:F= *(*int32)(unsafe.Add(a,_consts[16]))
G= *_i32(a,uint32(F+c))
n=G
goto f
g:Fn13581(m,o)
a=m.M
H=m.ExcPending
if H==0{I= *_i32(a,uint32(l0)+40)
f=I
goto h
}
b:return
i:J= *(*int32)(unsafe.Add(a,_consts[16]))
K= *_i32(a,uint32(l0)+28)
L=Fn11462(m,K<<4)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(J+f))=L
goto j
l:U= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(U)+40)
if h&1!=0{goto r
}
s=h
s:i=s+b
X=int32(*_u8(a,uint32(i+8)))
if X==12{goto t
}
t=i
u:j= *_i32(a,uint32(l0)+40)
if j&1!=0{goto v
}
u=j
w: *_i32(a,uint32(u+b))=t
k= *_i32(a,uint32(l0)+40)
if k&1!=0{goto x
}
v=k
y: *_i32(a,uint32(v+b+8))=12
goto c
r:V= *(*int32)(unsafe.Add(a,_consts[16]))
W= *_i32(a,uint32(V+h))
s=W
goto s
t:Y= *_i32(a,uint32(i))
t=Y
goto u
v:Z= *(*int32)(unsafe.Add(a,_consts[16]))
aa= *_i32(a,uint32(Z+j))
u=aa
goto w
x:ab= *(*int32)(unsafe.Add(a,_consts[16]))
ac= *_i32(a,uint32(ab+k))
v=ac
goto y
m:ae= *(*int32)(unsafe.Add(a,_consts[16]))
af= *_i32(a,uint32(ae+l))
w=af
goto n
o:z=y&128
goto p
q:ag= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ag+1
goto c
}
func Fn13666(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,C,d,h,k,l,n,c,o,D,E,p,F,G,H int32
var I,J,q,i,e,j,r,s,t,f,u,K,L,v,N,O int32
var P,Q,R,w,x,S,T,U,V,W,y,X,b,Y int32
var Z,aa,z,ab,ac,g,ad int64
_=V
A=m.G0
B=m.G4
if A-B<65536{goto j
}
C=m.G0
d=C-16
m.G0=d
h=int32(*_u8(a,uint32(l1)+8))
if h==4{i=l1
goto c
}
if h==10{goto k
}
c=l1
o=h
l:if o!=8{goto d
}
D= *_i32(a,uint32(c))
E= *_i32(a,uint32(D)+20)
p= *_i32(a,uint32(E)+92)
if p==0{goto d
}
F=m.T0[p].(func(*base.Module,int32,int32,int32,int32)int32)(m,5,l0,c,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{b=0
goto b
}
d:Z=Fn13639(m,c,d+15)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(d)+15))
if I!=1{e=c
z=Z
goto e
}
Fn13659(m,9582496,c,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
q= -1
if l0==c{b=q
goto b
}
*_i32(a,uint32(l0)+8)=0
b=q
b:m.G0=d+16
return b
j:base.Wasm_trap_unreachable()
for{}
f:Fn13872(m,1,8698476,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:j=int32(*_u8(a,uint32(l2)+8))
if j==4{x=l2
goto g
}
if j==10{goto m
}
f=l2
u=j
n:if u!=8{goto h
}
K= *_i32(a,uint32(f))
L= *_i32(a,uint32(K)+20)
v= *_i32(a,uint32(L)+92)
if v==0{goto h
}
N=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,5,l0,e,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{b=0
goto b
}
h:ab=Fn13639(m,f,d+14)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(d)+14))
if Q!=1{g=ab
goto i
}
Fn13659(m,9582496,e,f)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
w= -1
if l0==e{b=w
goto b
}
*_i32(a,uint32(l0)+8)=0
b=w
goto b
c:aa= *_i64(a,uint32(i))
e=i
z=aa
goto e
k:k= *_i32(a,uint32(l1))
l=k+8
n=int32(*_u8(a,uint32(k)+16))
if n==4{i=l
goto c
}
c=l
o=n
goto l
a:return 0
i:if g==0{goto o
}
if l0==e{goto p
}
q:if g== -1{goto r
}
*_i32(a,uint32(l0)+8)=4
ad=base.I64_rem_s(z,g)
*_i64(a,uint32(l0))=ad
s:b=0
goto b
g:ac= *_i64(a,uint32(x))
g=ac
goto i
m:r= *_i32(a,uint32(l2))
s=r+8
t=int32(*_u8(a,uint32(r)+16))
if t==4{x=s
goto g
}
f=s
u=t
goto n
o:S= *(*int32)(unsafe.Add(a,_consts[33]))
if S==0{goto f
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
if T&1!=0{goto f
}
U= *(*int32)(unsafe.Add(a,_consts[83]))
V=Fn11991(m,U,0,8698476,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y= -1
if l0==e{b=y
goto b
}
*_i32(a,uint32(l0)+8)=0
b=y
goto b
p:Fn13803(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto q
r: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=0
goto s
}
func Fn14040(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,J,x,y,z,K,l,b,L,N,n,O,P,e,A,B int32
var Q,o,R,S,p,C,q,D,f,E,F,r,s,t,T,U int32
var d,c,g,G,h,V,i,j,W,u,H,I,v,X,w,Y int32
var Z int32
k=0
if l0<k{goto g
}
J= *(*int32)(unsafe.Add(a,_consts[84]))
if J<=l0{goto h
}
x= *(*int32)(unsafe.Add(a,_consts[85]))
if x==0{goto i
}
y=x+l0*20
z= *_i32(a,uint32(y))
if 0<=z{l=z
goto c
}
K=int32(*_u8(a,uint32(y)+8))
if K!=1{l=l0
goto c
}
*(*int32)(unsafe.Add(a,_consts[57]))=8
l= -1
c:b=l
a:if b<0{goto j
}
L= *(*int32)(unsafe.Add(a,_consts[86]))
if b<L{goto k
}
l:P=m.G0
e=P-16
m.G0=e
A= -1
if l2<0{goto m
}
*_i32(a,uint32(e)+12)=0
B=Fn37750(m,b,l1,l2,e+12)
a=m.M
if B!=0{goto n
}
Q= *_i32(a,uint32(e)+12)
o=Q
d:m.G0=e+16
return o
g:b=l0
goto a
h:b=l0
goto a
i:b=l0
goto a
j:return-1
o:if l2!=1{goto p
}
R= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(l1))
r=R
s=S
e:t=0
T=Fn14036(m,n,b,s,r,t,t,t)
a=m.M
U=m.ExcPending
if U!=0{goto f
}
return T
k:N= *(*int32)(unsafe.Add(a,_consts[87]))
n=N+b*12
O=int32(*_u8(a,uint32(n)))
if O!=0{goto o
}
goto l
m: *(*int32)(unsafe.Add(a,_consts[57]))=28
o=A
goto d
n: *(*int32)(unsafe.Add(a,_consts[57]))=B
o=A
goto d
q: *(*int32)(unsafe.Add(a,_consts[57]))=28
return-1
r:d=Fn38022(m,f)
a=m.M
if d==0{goto s
}
c=l1
g=0
G=l2&2147483646
t:h= *_i32(a,uint32(c+4))
if h!=0{goto u
}
i=g
v:j= *_i32(a,uint32(c+12))
if j!=0{goto w
}
u=i
x:H=c+16
I=G-2
if I!=0{c=H
g=u
G=I
goto t
}
if l2&1==0{goto b
}
v= *_i32(a,uint32(c+20))
if v==0{goto b
}
if v==0{goto b
}
X= *_i32(a,uint32(H))
base.MemoryCopy(m,u+d,X,v)
b:w=0
Y=Fn14036(m,n,b,d,f,w,w,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto f
}
Fn38023(m,d)
a=m.M
return Y
y:p=l1+4
C=l2
q=k
z:D= *_i32(a,uint32(p))
if uint32(q^2147483647)<uint32(D){goto q
}
f=q+D
E=C-1
if E!=0{p=p+8
C=E
q=f
goto z
}
if f!=0{goto r
}
F=0
r=F
s=F
goto e
p:if 0<l2{goto y
}
r=k
s=0
goto e
f:return 0
s:return-1
u:if h!=0{goto A
}
B:i=h+g
goto v
A:V= *_i32(a,uint32(c))
base.MemoryCopy(m,g+d,V,h)
goto B
w:if j!=0{goto C
}
D:u=j+i
goto x
C:W= *_i32(a,uint32(c+8))
base.MemoryCopy(m,i+d,W,j)
goto D
}
func Fn14378(m*base.Module,l0 int32){a:=m.M
var n,e,b,c,d,g,h,j,i,f,s,k,o,p,q int32
var l,r int64
n=0
base.MemoryFill(m,l0,n,int32(264))
e=Fn38022(m,16384)
a=m.M
*_i32(a,uint32(l0)+28)=e
if e!=0{goto d
}
j=0
*_i32(a,uint32(l0)+36)=j
*_i32(a,uint32(l0))=1
*_i32(a,uint32(l0)+52)=j
l=0
*_i64(a,uint32(l0)+28)=l
*_i32(a,uint32(l0)+92)=j
*_i64(a,uint32(l0)+44)=l
*_i64(a,uint32(l0)+84)=l
b:r=0
*_i64(a,uint32(l0)+100)=r
*_i64(a,uint32(l0)+108)=r
p= *_i32(a,uint32(l0)+116)
if p!=0{goto e
}
f: *_i32(a,uint32(l0)+124)=0
*_i64(a,uint32(l0)+116)=0
q= *_i32(a,uint32(l0)+128)
if q!=0{goto g
}
h: *_i32(a,uint32(l0)+136)=0
*_i64(a,uint32(l0)+128)=0
return
a: *_i32(a,uint32(l0))=1
Fn38023(m,e)
a=m.M
*_i32(a,uint32(l0)+36)=0
*_i64(a,uint32(l0)+28)=0
if b!=0{goto i
}
j: *_i32(a,uint32(l0)+52)=0
*_i64(a,uint32(l0)+44)=0
if f!=0{goto k
}
k=i
l:o=0
*_i32(a,uint32(l0)+92)=o
*_i64(a,uint32(l0)+84)=0
if k==o{goto b
}
Fn38023(m,k)
a=m.M
goto b
c:i=n
f=0
goto a
d: *_i32(a,uint32(l0)+40)=e
*_i32(a,uint32(l0)+36)=e
*_i32(a,uint32(l0)+32)=e+16384
b=Fn38022(m,32770)
a=m.M
*_i32(a,uint32(l0)+44)=b
if b==0{goto c
}
*_i32(a,uint32(l0)+56)=b
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+48)=b+32770
c=Fn38022(m,64)
a=m.M
*_i32(a,uint32(l0)+84)=c
if c==0{goto c
}
*_i32(a,uint32(l0)+92)=c
*_i32(a,uint32(l0)+88)=c- -64
d=Fn38022(m,896)
a=m.M
*_i32(a,uint32(l0)+100)=d
if d==0{goto m
}
*_i32(a,uint32(l0)+108)=d
*_i32(a,uint32(l0)+112)=d
*_i32(a,uint32(l0)+104)=d+896
g=Fn38022(m,64)
a=m.M
*_i32(a,uint32(l0)+116)=g
if g==0{i=d
f=c
goto a
}
*_i32(a,uint32(l0)+124)=g
*_i32(a,uint32(l0)+120)=g- -64
h=Fn38022(m,128)
a=m.M
*_i32(a,uint32(l0)+128)=h
if h==0{i=d
f=c
goto a
}
*_i32(a,uint32(l0)+136)=h
*_i32(a,uint32(l0)+132)=h+128
return
m:i=0
f=c
goto a
i:Fn38023(m,b)
a=m.M
goto j
k:Fn38023(m,f)
a=m.M
s= *_i32(a,uint32(l0)+100)
k=s
goto l
e:Fn38023(m,p)
a=m.M
goto f
g:Fn38023(m,q)
a=m.M
goto h
}
func Fn14568(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,L,N,f,x,y,O,z,h,b,P,A,Q,R,B,C int32
var i,S,T,D,j,k,E,U,l,n,F,V,o,d,W,X int32
var p,G,Y,c,H,q,r,I,Z,s,t,J,aa,u,e,v int32
var g,ab,ac,ad,w,ae,af int32
K=m.G0
L=m.G4
if K-L<65536{goto o
}
N=m.G0
m.G0=N-32
if l1!=0{goto p
}
q:af=m.G0
m.G0=af+32
return
o:base.Wasm_trap_unreachable()
for{}
p:f=l1
c:x= *_i32(a,uint32(f)+8)
y= *_i32(a,uint32(f)+12)
if y!=0{goto r
}
s:z= *_i32(a,uint32(f)+28)
if z==0{goto a
}
h= *_i32(a,uint32(z))
if h==15{goto d
}
if h==75{goto d
}
if h!=37{goto a
}
d:b= *_i32(a,uint32(f)+12)
if b==0{goto a
}
if b==0{goto t
}
P= *_i32(a,uint32(b)+44)
A=base.B2i32(P==4)
u:if A==0{goto e
}
Q= *_i32(a,uint32(l0)+68)
if b==0{goto v
}
R= *_i32(a,uint32(b)+44)
B=base.B2i32(R==4)
w:if B==0{goto b
}
C= *_i32(a,uint32(b)+40)
i= *_i32(a,uint32(b)+36)
if C==i{goto e
}
if C!=i+1{goto b
}
S= *_i32(a,uint32(Q)+84)
T=int32(*_u8(a,uint32(S+i)))
if T!=32{goto b
}
e:if b==0{goto x
}
D= *_i32(a,uint32(b)+44)
if D==5{goto y
}
j=base.B2i32(D==7)
f:if j==0{goto a
}
k=0
if b==k{l=k
goto g
}
E= *_i32(a,uint32(b)+28)
if E==0{l=k
goto g
}
U= *_i32(a,uint32(E)+16)
l=base.B2i32(U&16!=0)
g:if l==0{goto a
}
n=0
if b==n{o=n
goto h
}
F= *_i32(a,uint32(b)+28)
if F==0{o=n
goto h
}
V= *_i32(a,uint32(F)+16)
o=base.B2i32(V&8!=0)
h:if o!=0{goto a
}
b:d=Fn14731(m,l0,80)
a=m.M
W=m.ExcPending
if W!=0{goto i
}
X= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+4)=X
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(d)+8)=b
p= *_i32(a,uint32(b))
*_i32(a,uint32(d))=p
G= *_i32(a,uint32(d)+4)
if G!=0{goto z
}
A:Y= *_i32(a,uint32(p)+12)
if b==Y{goto B
}
C:c=b
D:if c==0{goto E
}
H= *_i32(a,uint32(c)+44)
if H==5{goto F
}
q=base.B2i32(H==7)
j:if q!=0{goto G
}
H:e= *_i32(a,uint32(c)+8)
v= *_i32(a,uint32(c)+4)
if v!=0{goto I
}
J:if e!=0{goto K
}
L:g= *_i32(a,uint32(c))
if g==0{goto k
}
ab= *_i32(a,uint32(g)+12)
if c==ab{goto M
}
N:ac= *_i32(a,uint32(g)+16)
if ac!=c{goto k
}
ad= *_i32(a,uint32(c)+4)
*_i32(a,uint32(g)+16)=ad
k: *_i32(a,uint32(c))=d
*_i32(a,uint32(c)+8)=0
w= *_i32(a,uint32(d)+16)
*_i32(a,uint32(c)+4)=w
if w!=0{goto O
}
*_i32(a,uint32(d)+12)=c
P: *_i32(a,uint32(d)+16)=c
if e!=0{c=e
goto D
}
l:Fn14541(m,l0,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto i
}
goto c
Q:if x!=0{f=x
goto c
}
goto q
r:Fn14568(m,l0,y)
a=m.M
O=m.ExcPending
if O==0{goto s
}
i:return
a:goto Q
t:A=0
goto u
v:B=0
goto w
x:j=0
goto f
y:j=1
goto f
z: *_i32(a,uint32(G)+8)=d
goto A
B: *_i32(a,uint32(p)+12)=d
goto C
E:q=0
goto j
F:q=1
goto j
G:r=0
if c==r{s=r
goto m
}
I= *_i32(a,uint32(c)+28)
if I==0{s=r
goto m
}
Z= *_i32(a,uint32(I)+16)
s=base.B2i32(Z&16!=0)
m:if s==0{goto l
}
t=0
if c==t{u=t
goto n
}
J= *_i32(a,uint32(c)+28)
if J==0{u=t
goto n
}
aa= *_i32(a,uint32(J)+16)
u=base.B2i32(aa&8!=0)
n:if u!=0{goto l
}
goto H
I: *_i32(a,uint32(v)+8)=e
goto J
K: *_i32(a,uint32(e)+4)=v
goto L
M: *_i32(a,uint32(g)+12)=e
goto N
O: *_i32(a,uint32(w)+8)=c
goto P
}
func Fn14699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ap,aq,ar,H,b,I,l,J,as,K,at,n,L,o,N,au int32
var O,c,P,p,Q,av,R,d,q,u,r,v,w,S,T,x int32
var y,U,V,z,W,X,Y,Z,aa,aw,e,A,ab,B,ac,s int32
var ad,ae,ax,h,ay,az,af,C,D,ag,ah,aA,aB,aC,ai,E int32
var i,aj,F,ak,t,al,am,aD,j,aE,aF,aG,aH,f,G,an int32
var aI,aJ,aK,g,k,aL,aM,aN,ao,aO,aP int32
ap=m.G0
aq=m.G4
if ap-aq<65536{goto k
}
ar=m.G0
m.G0=ar-32
if l1!=0{goto l
}
m:aP=m.G0
m.G0=aP+32
return
k:base.Wasm_trap_unreachable()
for{}
l:H=base.B2i32(l3!=0)
b=l1
n:I= *_i32(a,uint32(b)+8)
l=0
if b==l{n=l
goto g
}
J= *_i32(a,uint32(b)+28)
if J==0{n=l
goto g
}
as= *_i32(a,uint32(J))
K=as-1
if 63<uint32(K){n=l
goto g
}
at=int32(*_u8(a,uint32(K)+uint32(_consts[88])))
n=at
g:if n==0{goto c
}
L= *_i32(a,uint32(b)+20)
if L!=0{goto o
}
p:c=0
q:P= *_i32(a,uint32(b)+20)
if P!=0{goto r
}
s:d=0
t:if c==0{goto h
}
if d==0{goto h
}
q= *_i32(a,uint32(c)+24)
u=0
r= *_i32(a,uint32(d)+24)
if base.B2i32(q!=u)^base.B2i32(r!=u)==u{goto u
}
v:Fn14611(m,l0,b,c,578)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
w:f=1
b:G=0
if l3!=0{goto x
}
if d==0{g=H
k=G
goto d
}
an=0
if base.B2i32(f==an)&base.B2i32(l2!=an)!=0{goto c
}
if l2==0{goto y
}
z:Fn14722(m,l0,b,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g=0
k=G
d:if l2!=0{goto c
}
if c==0{goto c
}
if d|(k|(g^1))==0{goto c
}
if g==0{goto A
}
B:Fn14722(m,l0,b,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c:ao= *_i32(a,uint32(b)+12)
if ao!=0{goto C
}
i:if I!=0{b=I
goto n
}
goto m
o:o=L
D:N= *_i32(a,uint32(o)+4)
if N==0{goto E
}
au= *_i32(a,uint32(N))
if au==87{c=o
goto q
}
E:O= *_i32(a,uint32(o))
if O!=0{o=O
goto D
}
goto p
r:p=P
F:Q= *_i32(a,uint32(p)+4)
if Q==0{goto G
}
av= *_i32(a,uint32(Q))
if av==64{d=p
goto t
}
G:R= *_i32(a,uint32(p))
if R!=0{p=R
goto F
}
goto s
h:if l3==0{goto j
}
if c==0{goto j
}
e=0
A=1
if b==e{h=e
goto e
}
ab= *_i32(a,uint32(b)+28)
if ab==0{h=e
goto e
}
B= *_i32(a,uint32(ab)+12)
if B==0{h=e
goto e
}
ac= *_i32(a,uint32(B))
if ac==0{h=e
goto e
}
s=B+4
ad=ac
H:if 64!=ad{goto I
}
ax= *_i32(a,uint32(s))
h=ax
e:ay= *_i32(a,uint32(l0)+68)
az= *_i32(a,uint32(ay)+40)
if h&az==0{g=A
k=e
goto d
}
af= *_i32(a,uint32(c)+24)
if af!=0{goto J
}
K:ah=0
L:if ah!=0{goto M
}
Fn14611(m,l0,b,c,589)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=A
k=e
goto d
u:v=1
if q==0{f=v
goto b
}
if r==0{f=v
goto b
}
w=int32(*_u8(a,uint32(q)))
S=int32(*_u8(a,uint32(r)))
if w==S{goto N
}
X=w
Y=S
O:if base.I32_extend8_s(Y)<base.I32_extend8_s(X){goto P
}
Z= -1
Q:aa=Z
R:if aa==0{f=v
goto b
}
goto v
N:T=1
x=q+T
y=r+T
U=w
S:if U==0{goto T
}
V=int32(*_u8(a,uint32(y)))
z=int32(*_u8(a,uint32(x)))
W=1
if z==V{x=x+W
y=y+W
U=z
goto S
}
X=z
Y=V
goto O
T:aa=0
goto R
P:Z=1
goto Q
a:return
j:ai=0
E=base.B2i32(c!=ai)
if l2==ai{f=E
goto b
}
if d==0{f=E
goto b
}
i=0
if b==i{j=i
goto f
}
aj= *_i32(a,uint32(b)+28)
if aj==0{j=i
goto f
}
F= *_i32(a,uint32(aj)+12)
if F==0{j=i
goto f
}
ak= *_i32(a,uint32(F))
if ak==0{j=i
goto f
}
t=F+4
al=ak
U:if 87!=al{goto V
}
aD= *_i32(a,uint32(t))
j=aD
f:aE= *_i32(a,uint32(l0)+68)
aF= *_i32(a,uint32(aE)+40)
if j&aF==0{f=E
goto b
}
aG= *_i32(a,uint32(d)+24)
Fn14631(m,l0,b,8939413,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto w
I:ae= *_i32(a,uint32(s+4))
if ae!=0{s=s+8
ad=ae
goto H
}
h=e
goto e
J:C=af
W:D=int32(*_i8(a,uint32(C)))
if D==0{ah=1
goto L
}
ag=D-9
if base.B2i32(uint32(ag)<24)&int32(base.Ui32(int32(8388619))>>(uint(ag)%32))|base.B2i32(D==13)==0{C=C+1
goto W
}
goto K
M:aA= *_i32(a,uint32(c)+24)
Fn14631(m,l0,b,9021539,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g=A
k=1
goto d
V:am= *_i32(a,uint32(t+4))
if am!=0{t=t+8
al=am
goto U
}
j=i
goto f
x:g=H
k=G
goto d
y:aI= *_i32(a,uint32(d)+24)
Fn14636(m,l0,aI,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto z
A:aL= *_i32(a,uint32(c)+24)
Fn14636(m,l0,aL,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto B
C:Fn14699(m,l0,ao,l2,l3)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto i
goto i
}
func Fn15205(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,aA,f,p,aB,q,r,s,aq,aC,aD,t,u,v int32
var aE,w,x,y,ar,aF,aG,z,A,k,B,aH,g,C,aI,D int32
var E,F,as,aJ,aK,G,H,I,aL,J,K,L,at,aM,aN,N int32
var O,l,P,h,au,av,aO,i,Q,aP,R,S,T,aw,aQ,aR int32
var U,V,W,aS,X,Y,Z,ax,aT,aU,aa,ab,n,ac,aV,j int32
var ad,aW,ae,af,ag,ay,aX,aY,ah,ai,aj,aZ,ak,al,am,az int32
var a0,a1,an,ao,o,ap,a int32
_,_,_,_=aA,aH,aO,aV
if l1==0{goto k
}
switch l0-47{case 0,15:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto l
default:}
if l0==32{goto b
}
l:if l0<=255{goto m
}
e=1
aA=24055140
f=0
if uint32(l0)<=65535{goto n
}
v= *(*int32)(unsafe.Add(b,_consts[89]))
if v==0{k=f
goto c
}
if v<=0{k=f
goto c
}
aE= *(*int32)(unsafe.Add(b,_consts[90]))
w=v-1
x=f
o:y=int32(uint32(w+x)>>1)
ar=aE+y<<3
aF= *(*int32)(unsafe.Add(b,uint32(ar)))
if uint32(l0)<uint32(aF){goto p
}
aG= *(*int32)(unsafe.Add(b,uint32(ar)+4))
if uint32(l0)<=uint32(aG){goto q
}
z=w
A=y+1
r:if A<=z{w=z
x=A
goto o
}
s:k=0
c:B=k
g:if B!=0{a=e
goto a
}
if l0==12295{a=e
goto a
}
if uint32(l0-19968)<20902{a=e
goto a
}
if uint32(l0-12321)<9{a=e
goto a
}
aH=24055624
g=0
if uint32(l0)<=65535{goto t
}
I= *(*int32)(unsafe.Add(b,_consts[91]))
if I==0{l=g
goto d
}
if I<=0{l=g
goto d
}
aL= *(*int32)(unsafe.Add(b,_consts[92]))
J=I-1
K=g
u:L=int32(uint32(J+K)>>1)
at=aL+L<<3
aM= *(*int32)(unsafe.Add(b,uint32(at)))
if uint32(l0)<uint32(aM){goto v
}
aN= *(*int32)(unsafe.Add(b,uint32(at)+4))
if uint32(l0)<=uint32(aN){goto w
}
N=J
O=L+1
x:if O<=N{J=N
K=O
goto u
}
y:l=0
d:P=l
h:if P!=0{a=e
goto a
}
h=e
z:au=l0-45
if int32(1)<<(uint(au)%32)&8195!=0{goto A
}
av=0
B:if av!=0{a=h
goto a
}
if l0==95{a=h
goto a
}
if 256<=l0{goto C
}
if l0==183{a=h
goto a
}
b:a=0
a:return a
k:switch l0-47{case 0,15:goto b
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto D
default:}
if l0==32{goto b
}
D:c=1
if uint32(l0-48)<11{a=c
goto a
}
if uint32(l0&-33-65)<26{a=c
goto a
}
if uint32(l0-45)<2{a=c
goto a
}
if l0==95{a=c
goto a
}
if l0==183{a=c
goto a
}
if uint32(l0-65536)<917504{a=c
goto a
}
if uint32(l0-65008)<526{a=c
goto a
}
if uint32(l0-63744)<1232{a=c
goto a
}
if uint32(l0-12289)<43007{a=c
goto a
}
if uint32(l0-11264)<1008{a=c
goto a
}
if uint32(l0-8304)<288{a=c
goto a
}
if uint32(l0-8255)<2{a=c
goto a
}
if l0&-2==8204{a=c
goto a
}
if uint32(l0-895)<7297{a=c
goto a
}
if uint32(l0-248)<646{a=c
goto a
}
if uint32(l0-192)<23{a=c
goto a
}
if 31<=uint32(l0-216){goto b
}
a=c
goto a
m:d=1
if uint32(l0-192)<23{a=d
goto a
}
if uint32(l0&-33-65)<26{a=d
goto a
}
if uint32(l0-48)<10{a=d
goto a
}
if 247<l0{a=d
goto a
}
if 31<=uint32(l0-216){h=d
goto z
}
a=d
goto a
n:p= *(*int32)(unsafe.Add(b,_consts[93]))
if p==0{k=f
goto c
}
if p<=0{k=f
goto c
}
aB= *(*int32)(unsafe.Add(b,_consts[94]))
q=p-1
r=f
E:s=int32(uint32(q+r)>>1)
aq=aB+s<<2
aC=int32(*(*uint16)(unsafe.Add(b,uint32(aq))))
if l0<aC{goto F
}
aD=int32(*(*uint16)(unsafe.Add(b,uint32(aq)+2)))
if uint32(l0&65535)<=uint32(aD){goto G
}
t=q
u=s+1
H:if u<=t{q=t
r=u
goto E
}
goto s
F:t=s-1
u=r
goto H
G:B=1
goto g
p:z=y-1
A=x
goto r
q:B=1
goto g
t:C= *(*int32)(unsafe.Add(b,_consts[95]))
if C==0{l=g
goto d
}
if C<=0{l=g
goto d
}
aI= *(*int32)(unsafe.Add(b,_consts[96]))
D=C-1
E=g
I:F=int32(uint32(D+E)>>1)
as=aI+F<<2
aJ=int32(*(*uint16)(unsafe.Add(b,uint32(as))))
if l0<aJ{goto J
}
aK=int32(*(*uint16)(unsafe.Add(b,uint32(as)+2)))
if uint32(l0&65535)<=uint32(aK){goto K
}
G=D
H=F+1
L:if H<=G{D=G
E=H
goto I
}
goto y
J:G=F-1
H=E
goto L
K:P=1
goto h
v:N=L-1
O=K
goto x
w:P=1
goto h
A:av=base.B2i32(uint32(au)<=13)
goto B
C:aO=24055548
i=0
if uint32(l0)<=65535{goto M
}
W= *(*int32)(unsafe.Add(b,_consts[97]))
if W==0{n=i
goto e
}
if W<=0{n=i
goto e
}
aS= *(*int32)(unsafe.Add(b,_consts[98]))
X=W-1
Y=i
N:Z=int32(uint32(X+Y)>>1)
ax=aS+Z<<3
aT= *(*int32)(unsafe.Add(b,uint32(ax)))
if uint32(l0)<uint32(aT){goto O
}
aU= *(*int32)(unsafe.Add(b,uint32(ax)+4))
if uint32(l0)<=uint32(aU){goto P
}
aa=X
ab=Z+1
Q:if ab<=aa{X=aa
Y=ab
goto N
}
R:n=0
e:ac=n
i:if ac!=0{a=h
goto a
}
aV=24055688
j=0
if uint32(l0)<=65535{goto S
}
aj= *(*int32)(unsafe.Add(b,_consts[99]))
if aj==0{o=j
goto f
}
if aj<=0{o=j
goto f
}
aZ= *(*int32)(unsafe.Add(b,_consts[100]))
ak=aj-1
al=j
T:am=int32(uint32(ak+al)>>1)
az=aZ+am<<3
a0= *(*int32)(unsafe.Add(b,uint32(az)))
if uint32(l0)<uint32(a0){goto U
}
a1= *(*int32)(unsafe.Add(b,uint32(az)+4))
if uint32(l0)<=uint32(a1){goto V
}
an=ak
ao=am+1
W:if ao<=an{ak=an
al=ao
goto T
}
X:o=0
f:ap=o
j:if ap!=0{a=h
goto a
}
goto b
M:Q= *(*int32)(unsafe.Add(b,_consts[101]))
if Q==0{n=i
goto e
}
if Q<=0{n=i
goto e
}
aP= *(*int32)(unsafe.Add(b,_consts[102]))
R=Q-1
S=i
Y:T=int32(uint32(R+S)>>1)
aw=aP+T<<2
aQ=int32(*(*uint16)(unsafe.Add(b,uint32(aw))))
if l0<aQ{goto Z
}
aR=int32(*(*uint16)(unsafe.Add(b,uint32(aw)+2)))
if uint32(l0&65535)<=uint32(aR){goto aa
}
U=R
V=T+1
ab:if V<=U{R=U
S=V
goto Y
}
goto R
Z:U=T-1
V=S
goto ab
aa:ac=1
goto i
O:aa=Z-1
ab=Y
goto Q
P:ac=1
goto i
S:ad= *(*int32)(unsafe.Add(b,_consts[103]))
if ad==0{o=j
goto f
}
if ad<=0{o=j
goto f
}
aW= *(*int32)(unsafe.Add(b,_consts[104]))
ae=ad-1
af=j
ac:ag=int32(uint32(ae+af)>>1)
ay=aW+ag<<2
aX=int32(*(*uint16)(unsafe.Add(b,uint32(ay))))
if l0<aX{goto ad
}
aY=int32(*(*uint16)(unsafe.Add(b,uint32(ay)+2)))
if uint32(l0&65535)<=uint32(aY){goto ae
}
ah=ae
ai=ag+1
af:if ai<=ah{ae=ah
af=ai
goto ac
}
goto X
ad:ah=ag-1
ai=af
goto af
ae:ap=1
goto j
U:an=am-1
ao=al
goto W
V:ap=1
goto j
}
func Fn15218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var X,t,a2,a3,a4,a5,c,Y,a6,Z,u,a7,aa,ab,ac,v int32
var w,ad,a8,d,ae,h,i,j,a9,k,ba,af,ag,ah,ai,x int32
var aj,ak,al,y,am,an,ao,ap,l,z,aq,A,ar,as,at,B int32
var au,av,C,D,E,aw,ax,F,G,H,ay,bb,bc,bd,e,az int32
var n,be,o,p,bf,q,bg,aA,aB,aC,aD,I,aE,aF,aG,J int32
var aH,aI,aJ,aK,r,K,aL,L,aM,aN,aO,N,aP,aQ,O,P int32
var Q,aR,aS,R,S,T,aT,bh,bi,bj,f,aU,bk,bl,aV,U int32
var s,bm,bn,V,bo,bp,g,aW,bq,br,bs,aX,bt,W,bu,aY int32
var bv,aZ,bw,bx,by,b,bz,a0,bA,bB,a1,bC int32
X=0
t= *_i32(a,uint32(l0))
if t==X{goto b
}
a2= *_i32(a,uint32(l0)+212)
if a2!=0{goto b
}
a3= *_i32(a,uint32(l0)+208)
if a3==0{goto g
}
a4= *_i32(a,uint32(t)+72)
a5= *_i32(a,uint32(t)+68)
if a4!=a5{goto g
}
b=X
a:bz= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(bz)+68)
if a0!=0{goto p
}
h:if b==0{goto b
}
a1= *_i32(a,uint32(l0)+232)
bC= *_i32(a,uint32(a1))
if bC!= -1{goto b
}
*_i32(a,uint32(a1))= -2
b:return
g:c=1
Y= *_i32(a,uint32(l0)+232)
if Y==0{b=c
goto a
}
a6= *_i32(a,uint32(Y))
switch a6+2{case 0,3:b=c
goto a
default:}
if l2<=0{goto i
}
if l3!=0{goto i
}
Z=l2
u=l1
q:a7=int32(*_u8(a,uint32(u)))
aa=a7-9
if 23<uint32(aa){goto j
}
if int32(1)<<(uint(aa)%32)&8388627==0{goto j
}
ab=1
ac=Z-ab
if ac!=0{Z=ac
u=u+ab
goto q
}
i:v= *_i32(a,uint32(l0)+52)
if v==0{b=c
goto a
}
w= *_i32(a,uint32(l0)+8)
if w==0{goto f
}
ad= *_i32(a,uint32(v)+36)
if ad!=0{goto r
}
d=0
s:ae= *_i32(a,uint32(w)+44)
if ae!=0{goto t
}
u:az= *_i32(a,uint32(w)+48)
if az==0{goto f
}
n= *_i32(a,uint32(az)+40)
be= *_i32(a,uint32(l0)+52)
o= *_i32(a,uint32(be)+8)
p=0
bf=m.G0
q=bf-16
m.G0=q
if n==p{f=p
goto c
}
if o==0{f=p
goto c
}
bg= *_i32(a,uint32(n)+4)
if bg==0{f=p
goto c
}
aA= *_i32(a,uint32(n)+16)
aB=base.I32_rotl(aA,int32(15))
aC=aA^15104
aD=int32(*_u8(a,uint32(o)))
if aD!=0{goto v
}
aJ=aB
aK=aC
w:r=aK*9
K=base.I32_rotl(aJ+r,int32(7))*5
if d==0{O=K
P=r
goto k
}
aL=int32(*_u8(a,uint32(d)))
if aL==0{O=K
P=r
goto k
}
L=d+1
aM=aL
aN=K
aO=r
x:N=(aO+aM&255)*9
aP=base.I32_rotl(N+aN,int32(7))*5
aQ=int32(*_u8(a,uint32(L)))
if aQ!=0{L=L+1
aM=aQ
aN=aP
aO=N
goto x
}
O=aP
P=N
k:Q=0
aR=P*9
aS=5
R=base.I32_rotl(O+aR,int32(7))*aS
S=R^aR+base.I32_rotl(R,int32(14))
T=S^R+base.I32_rotl(S,int32(26))
aT=T^S+base.I32_rotl(T,aS)
bh=Fn15170(m,n,o,d,Q,aT^T+base.I32_rotl(aT,int32(24)),q+12)
a=m.M
bi= *_i32(a,uint32(q)+12)
if bi==Q{f=Q
goto c
}
bj= *_i32(a,uint32(bh)+16)
f=bj
c:m.G0=q+16
if f==0{goto f
}
aU=f
y:bk= *_i32(a,uint32(aU)+36)
switch bk-2{case 0,1:b=c
goto a
case 2:goto d
default:}
f:bl= *_i32(a,uint32(l0)+36)
aV= *_i32(a,uint32(bl)+16)
U=int32(*_u8(a,uint32(aV)))
if base.B2i32(U!=60)&base.B2i32(U!=13)!=0{b=c
goto a
}
s= *_i32(a,uint32(l0)+52)
if U!=60{goto l
}
bm= *_i32(a,uint32(s)+12)
if bm!=0{goto l
}
bn=int32(*_u8(a,uint32(aV)+1))
if bn==47{b=c
goto a
}
l:V=0
if s==V{g=V
goto m
}
bo= *_i32(a,uint32(s)+4)
if bo==18{g=V
goto m
}
bp= *_i32(a,uint32(s)+16)
g=bp
m:if g==0{goto z
}
if g==0{goto A
}
bs= *_i32(a,uint32(g)+4)
aX=base.B2i32(bs==3)
B:if aX!=0{b=c
goto a
}
bt= *_i32(a,uint32(l0)+52)
W= *_i32(a,uint32(bt)+12)
if W==0{goto d
}
if W==0{goto C
}
bu= *_i32(a,uint32(W)+4)
aY=base.B2i32(bu==3)
D:if aY!=0{b=c
goto a
}
d:bv= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(bv)+72)
if aZ==0{goto b
}
bw= *_i32(a,uint32(l0)+208)
if bw==0{goto b
}
bx= *_i32(a,uint32(l0)+4)
m.T0[aZ].(func(*base.Module,int32,int32,int32))(m,bx,l1,l2)
a=m.M
by=m.ExcPending
if by!=0{goto n
}
return
j:b=c
goto a
r:a8= *_i32(a,uint32(ad)+12)
d=a8
goto s
t:h= *_i32(a,uint32(ae)+40)
i= *_i32(a,uint32(v)+8)
j=0
a9=m.G0
k=a9-16
m.G0=k
if h==j{e=j
goto e
}
if i==0{e=j
goto e
}
ba= *_i32(a,uint32(h)+4)
if ba==0{e=j
goto e
}
af= *_i32(a,uint32(h)+16)
ag=base.I32_rotl(af,int32(15))
ah=af^15104
ai=int32(*_u8(a,uint32(i)))
if ai!=0{goto E
}
ao=ag
ap=ah
F:l=ap*9
z=base.I32_rotl(ao+l,int32(7))*5
if d==0{C=z
D=l
goto o
}
aq=int32(*_u8(a,uint32(d)))
if aq==0{C=z
D=l
goto o
}
A=d+1
ar=aq
as=z
at=l
G:B=(at+ar&255)*9
au=base.I32_rotl(B+as,int32(7))*5
av=int32(*_u8(a,uint32(A)))
if av!=0{A=A+1
ar=av
as=au
at=B
goto G
}
C=au
D=B
o:E=0
aw=D*9
ax=5
F=base.I32_rotl(C+aw,int32(7))*ax
G=F^aw+base.I32_rotl(F,int32(14))
H=G^F+base.I32_rotl(G,int32(26))
ay=H^G+base.I32_rotl(H,ax)
bb=Fn15170(m,h,i,d,E,ay^H+base.I32_rotl(ay,int32(24)),k+12)
a=m.M
bc= *_i32(a,uint32(k)+12)
if bc==E{e=E
goto e
}
bd= *_i32(a,uint32(bb)+16)
e=bd
e:m.G0=k+16
if e!=0{aU=e
goto y
}
goto u
E:x=i+1
aj=ai
ak=ag
al=ah
H:y=(al+aj&255)*9
am=base.I32_rotl(y+ak,int32(7))*5
an=int32(*_u8(a,uint32(x)))
if an!=0{x=x+1
aj=an
ak=am
al=y
goto H
}
ao=am
ap=y
goto F
v:I=o+1
aE=aD
aF=aB
aG=aC
I:J=(aG+aE&255)*9
aH=base.I32_rotl(J+aF,int32(7))*5
aI=int32(*_u8(a,uint32(I)))
if aI!=0{I=I+1
aE=aI
aF=aH
aG=J
goto I
}
aJ=aH
aK=J
goto w
z:aW= *_i32(a,uint32(l0)+52)
bq= *_i32(a,uint32(aW)+4)
if bq==1{goto d
}
br= *_i32(a,uint32(aW)+40)
if br==0{goto d
}
b=c
goto a
A:aX=0
goto B
C:aY=0
goto D
n:return
p:bA= *_i32(a,uint32(l0)+4)
m.T0[a0].(func(*base.Module,int32,int32,int32))(m,bA,l1,l2)
a=m.M
bB=m.ExcPending
if bB!=0{goto n
}
goto h
goto h
}
func Fn16308(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,y,g,z,h,A,x,B int32
var b,i,j,k,l,n,o,p,C,c,D,d,q,r,s,t int64
var u,v,w,E,e,F int64
f= *_i32(a,uint32(l0))
if f!=0{goto b
}
*_i32(a,uint32(l0))=l1
return l1
c: *_i32(a,uint32(l1)+12)=0
*_i32(a,uint32(g)+12)=l1
return l1
a: *_i32(a,uint32(l1)+12)=B
if x==0{goto d
}
*_i32(a,uint32(x)+12)=l1
return l1
e:g=f
z=y
f:if z==0{goto g
}
h= *_i32(a,uint32(g)+12)
if h==0{goto c
}
d= *_i64(a,uint32(h))
q=56
r=65280
s=40
t=16711680
u=24
v=4278190080
w=8
E=d<<(uint(q)%64)|d&r<<(uint(s)%64)|(d&t<<(uint(u)%64)|d&v<<(uint(w)%64))|(int64(uint64(d)>>(uint(w)%64))&v|int64(uint64(d)>>(uint(u)%64))&t|(int64(uint64(d)>>(uint(s)%64))&r|int64(uint64(d)>>(uint(q)%64))))
e= *_i64(a,uint32(l1))
F=e<<(uint(q)%64)|e&r<<(uint(s)%64)|(e&t<<(uint(u)%64)|e&v<<(uint(w)%64))|(int64(uint64(e)>>(uint(w)%64))&v|int64(uint64(e)>>(uint(u)%64))&t|(int64(uint64(e)>>(uint(s)%64))&r|int64(uint64(e)>>(uint(q)%64))))
A=base.B2i32(uint64(F)<uint64(E))-base.B2i32(uint64(E)<uint64(F))
if A<=0{g=h
z=A
goto f
}
x=g
B=h
goto a
b:b= *_i64(a,uint32(f))
i=56
j=65280
k=40
l=16711680
n=24
o=4278190080
p=8
C=b<<(uint(i)%64)|b&j<<(uint(k)%64)|(b&l<<(uint(n)%64)|b&o<<(uint(p)%64))|(int64(uint64(b)>>(uint(p)%64))&o|int64(uint64(b)>>(uint(n)%64))&l|(int64(uint64(b)>>(uint(k)%64))&j|int64(uint64(b)>>(uint(i)%64))))
c= *_i64(a,uint32(l1))
D=c<<(uint(i)%64)|c&j<<(uint(k)%64)|(c&l<<(uint(n)%64)|c&o<<(uint(p)%64))|(int64(uint64(c)>>(uint(p)%64))&o|int64(uint64(c)>>(uint(n)%64))&l|(int64(uint64(c)>>(uint(k)%64))&j|int64(uint64(c)>>(uint(i)%64))))
y=base.B2i32(uint64(D)<uint64(C))-base.B2i32(uint64(C)<uint64(D))
if y<=0{goto e
}
x=0
B=f
goto a
g:return 0
d: *_i32(a,uint32(l0))=l1
return l1
}
func Fn16461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,r,g,s,h,t,i,u,d,v,w,x,e,j,y,z int32
var A,B,k,C,D,E,l,F,G,H,I,J,K,L,n,N int32
var O,P,Q,R,f,S,T,U,o,V,W,p,X,Y,q,Z int32
var b int32
_,_,_=I,T,V
c=0
r=m.G0
g=r-16
m.G0=g
if l0==c{b=c
goto b
}
s= *_i32(a,uint32(l0))
if s!=0{b=c
goto b
}
h= *_i32(a,uint32(l0)+96)
t=base.B2i32(h==1)
*_i32(a,uint32(l0)+124)=t
if h==1{b=c
goto b
}
i= *_i32(a,uint32(l0)+168)
switch i{case 0:goto h
case 1:goto c
default:case 3:goto e
case 5:goto f
case 10,12:goto i
}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9133944,2931,9143032)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q=0
Fn17930(m,20,786689,q,q)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+124)=1
b=c
b:m.G0=g+16
return b
i: *_i32(a,uint32(l0)+168)=6
f=Fn16459(m,l0,l1,l2,l3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=base.B2i32(0<f)
if 0<f{goto j
}
k:if 0<f{goto l
}
p=0
m: *_i32(a,uint32(l0)+168)=i
b=p
goto b
f:Q=Fn16907(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=1{b=c
goto b
}
*_i32(a,uint32(l0)+168)=3
*_i32(a,uint32(l3))=l2
b=1
goto b
e: *_i32(a,uint32(l0)+168)=4
n= *_i32(a,uint32(l0)+2016)
*_i32(a,uint32(l0)+2016)=n& -2
N=Fn16459(m,l0,l1,l2,g+12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0)+2016)
*_i32(a,uint32(l0)+2016)=P|n&1
if N<=0{goto n
}
*_i32(a,uint32(l0)+168)=5
goto f
c: *_i32(a,uint32(l0)+168)=2
D= *_i32(a,uint32(l0))
if D==0{goto o
}
p: *_i32(a,uint32(l0)+168)=1
b=c
goto b
h:u= *_i32(a,uint32(l0)+60)
if u!=0{goto g
}
d=0
if l0==d{e=d
goto d
}
v= *_i32(a,uint32(l0))
if v!=0{e=d
goto d
}
w= *_i32(a,uint32(l0)+116)
if w!=0{e=d
goto d
}
x= *_i32(a,uint32(l0)+96)
e=base.B2i32(x==0)
d:if e==0{goto g
}
j= *_i32(a,uint32(l0)+1896)
if j!=0{goto q
}
r:z= *_i32(a,uint32(l0)+1984)
if z!=0{goto c
}
g:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133944,2876,9143032)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=0
Fn17930(m,20,786689,k,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l0)+124)=1
b=c
goto b
q:y= *_i32(a,uint32(j)+756)
if y!=0{goto c
}
goto r
a:return 0
o:E= *_i32(a,uint32(l0)+56)
if E==0{goto s
}
t:K=Fn16448(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if 0<K{goto e
}
goto p
s:l=0
*_i32(a,uint32(l0)+72)=l
*_i32(a,uint32(l0)+60)=l
Fn16895(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(G)+44)
*_i32(a,uint32(l0)+56)=H
I=Fn16667(m,l0+2708)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto t
n: *_i32(a,uint32(l0)+168)=3
b=c
goto b
j:U= *_i32(a,uint32(l0)+44)
o=0
V=Fn17205(m,U,11,o,o)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto k
l:p=f
goto m
}
func Fn16933(m*base.Module,l0 int32)int32{a:=m.M
var i,O,c,P,Q,R,j,k,S,g,u,v,T,U,w,l int32
var x,V,d,W,X,Y,y,z,e,A,B,C,D,n,Z,aa int32
var o,ab,E,b,ac,ad,p,F,ae,af,ag,G,f,ah,ai,aj int32
var H,ak,I,al,J,am,an,ao,ap,aq,K,ar,as,at,q,au int32
var av,aw,L,r,s,t,ax,h,N int32
var ay,az,aA,aB int64
_,_=ao,av
i=0
O=m.G0
c=O-16
m.G0=c
P= *_i32(a,uint32(l0)+940)
Q= *_i32(a,uint32(P)+276)
R= *_i32(a,uint32(Q))
*_i32(a,uint32(c)+12)=R
j=c+12
if j==i{g=i
goto b
}
k= *_i32(a,uint32(j))
if k==0{g=i
goto b
}
S= *_i32(a,uint32(k)+12)
*_i32(a,uint32(j))=S
g=k
b:if g!=0{goto d
}
e:N=1
f:m.G0=c+16
return N
d:u=g
g:v= *_i32(a,uint32(u)+8)
T=int32(*_u16(a,uint32(v)+8))
U= *_i32(a,uint32(v)+20)
w=(T<<1-U)&65535
l=8
x=c+l
V=m.G0
d=V-16
m.G0=d
*_i64(a,uint32(d)+8)=0
*_u8(a,uint32(d)+15)=uint8(w)
W=int32(uint32(w)>>(uint(l)%32))
*_u8(a,uint32(d)+14)=uint8(W)
X= *_i32(a,uint32(l0)+940)
Y= *_i32(a,uint32(X)+276)
y=d+l
z= *_i32(a,uint32(Y))
if z==0{goto h
}
e=z
i:A=0
B= *_i32(a,uint32(e)+12)
if B==A{C=A
goto j
}
ay= *_i64(a,uint32(e))
az= *_i64(a,uint32(y))
if ay!=az{e=B
goto i
}
C=e
j:aA= *_i64(a,uint32(e))
aB= *_i64(a,uint32(y))
if aA==aB{goto k
}
D=C
l:n=D
m:if n==0{goto n
}
E=1
*_i32(a,uint32(x))=E
b= *_i32(a,uint32(n)+8)
ac= *_i32(a,uint32(b)+4)
ad= *_i32(a,uint32(b)+20)
if ad!=0{goto o
}
p=12
p:F=ac+p
if F!=0{goto q
}
r:G=0
*_i32(a,uint32(l0)+184)=G
f= *_i32(a,uint32(l0)+940)
ah=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(f)+288)=uint8(ah)
ai=int32(*_u16(a,uint32(b)+8))
*_u16(a,uint32(f)+296)=uint16(ai)
aj= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f)+304)=aj
*_i32(a,uint32(f)+300)=G
H= *_i32(a,uint32(b)+4)
*_i32(a,uint32(f)+292)=H
ak= *_i32(a,uint32(l0)+2724)
I= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+2724)=I
*_i32(a,uint32(f)+372)=1
al= *_i32(a,uint32(l0)+2732)
J= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0)+2732)=J
*_i32(a,uint32(l0)+180)=p+H
am= *_i32(a,uint32(l0)+44)
an= *_i32(a,uint32(I)+44)
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,J,am)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+20)
if aq!=0{goto s
}
K=22
t:ar=Fn16929(m,l0,K)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l0)+2732)=al
*_i32(a,uint32(l0)+2724)=ak
at= *_i32(a,uint32(l0)+940)
q=0
*_i32(a,uint32(at)+372)=q
au= *_i32(a,uint32(l0)+44)
av=Fn17205(m,au,11,q,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
L=ar
u:m.G0=d+16
if L<=0{N= -1
goto f
}
r=c+12
s=0
if r==s{h=s
goto c
}
t= *_i32(a,uint32(r))
if t==0{h=s
goto c
}
ax= *_i32(a,uint32(t)+12)
*_i32(a,uint32(r))=ax
h=t
c:if h!=0{u=h
goto g
}
goto e
h:n=0
goto m
k:D=e
goto l
n:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9123273,1205,8964000)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o=0
Fn16899(m,l0,80,786691,o,o)
a=m.M
ab=m.ExcPending
if ab==0{*_i32(a,uint32(x))=0
L=o
goto u
}
a:return 0
o:p=E
goto p
q:ae= *_i32(a,uint32(l0)+172)
af= *_i32(a,uint32(ae)+4)
ag= *_i32(a,uint32(b)+32)
base.MemoryCopy(m,af,ag,F)
goto r
s:K=20
goto t
}
func Fn17136(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,b,e,l,i,n,o,p,d,q,x,y,z,A int32
var B,C,D,E,F,G,H,f,g,h,r,I,s,J,K,j int32
var L,N,O,k,P,Q,R,S,T,U,t,V,W,X,Y,Z int32
var c int32
u=m.G0
v=m.G4
if u-v<65536{goto g
}
w=m.G0
b=w-48
m.G0=b
*_i32(a,uint32(b)+44)=l1
e=0
*_i32(a,uint32(b)+40)=e
*_i32(a,uint32(b)+28)=e
*_i32(a,uint32(b)+24)=e
if l1==e{c=0
goto b
}
l=int32(*_u8(a,uint32(l0)))
if 6<uint32(l){goto e
}
i=1
if i<<(uint(l)%32)&70==0{goto e
}
n=0
o= *_i32(a,uint32(l0)+16)
if o==n{f=l1
g=i
h=n
goto c
}
p=0
d= *_i32(a,uint32(o)+16)
if d==p{f=l1
g=i
h=p
goto c
}
q=0
x=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,14,b+44,l0,q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto d
}
z=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,16,b+44,l0,b+28)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto d
}
B=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,17,b+44,l0,b+24)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto d
}
D= *_i32(a,uint32(b)+44)
f=D
g=0
h=d
c:r=Fn17089(m,f,b+40,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if 0<=r{goto h
}
f:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9124661,79,8688302)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
j=0
Fn17930(m,13,524301,j,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=j
b:m.G0=b+48
return c
g:base.Wasm_trap_unreachable()
for{}
e:f=l1
g=1
h=0
goto c
d:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9124661,98,8688302)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+16)=G
Fn17930(m,13,100,8607846,b+16)
a=m.M
H=m.ExcPending
if H==0{c=q
goto b
}
a:return 0
i: *_i32(a,uint32(b)+36)=s
N= *_i32(a,uint32(b)+28)
O= *_i32(a,uint32(b)+24)
k=Fn17079(m,0,b+36,r,l0,N,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+32)=k
Q= *_i32(a,uint32(b)+40)
Fn18829(m,Q,9124661,84)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if base.B2i32(k==0)|g!=0{c=k
goto b
}
S= *_i32(a,uint32(b)+44)
T=m.T0[h].(func(*base.Module,int32,int32,int32,int32)int32)(m,15,b+32,l0,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t= *_i32(a,uint32(b)+32)
if T!=0{c=t
goto b
}
Fn17094(m,t,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9124661,91,8688302)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b))=Y
Fn17930(m,13,100,8607846,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=0
goto b
h:s= *_i32(a,uint32(b)+40)
if s!=0{goto i
}
goto f
goto f
}
func Fn17213(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,b,n,C,D,o,E,p,F,G,H,q,I,g int32
var r,f,J,K,s,L,N,h,O,P,Q,t,R,S,T,d int32
var U,e,u,i,v,j,V,W,k,w,X,Y,x,Z,l,y int32
var aa,ab,c int32
var ac int64
z=m.G0
A=m.G4
if z-A<65536{goto d
}
B=m.G0
b=B-16
m.G0=b
n=0
*_i32(a,uint32(b)+12)=n
if l0==n{goto e
}
p= *_i32(a,uint32(l0)+4)
if p!=0{goto f
}
g:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9133859,522,8531641)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
q=0
Fn17930(m,32,121,q,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c= -2
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
h:l=0
if l<e{goto i
}
y=e
j:aa=m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,132,l1,l,l,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=aa
goto b
c:c= -1
goto b
e:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9133859,518,8531641)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
o=0
Fn17930(m,32,786690,o,o)
a=m.M
E=m.ExcPending
if E==0{goto c
}
a:return 0
k:g= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+8)
if r==0{goto l
}
if g==0{goto m
}
n:f=0
J=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,4,l1,f,f,f,1,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=J
o:if h<=0{c=h
goto b
}
p:O= *_i32(a,uint32(l0)+20)
if O==0{goto q
}
S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(S)+24)
d=m.T0[T].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if d<=0{goto r
}
ac= *_i64(a,uint32(l0)+64)
*_i32(a,uint32(b)+12)=d
*_i64(a,uint32(l0)+64)=ac+base.I64_extend_i32_u(d)
e=1
u=d
s:i= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if v==0{goto t
}
if i==0{goto h
}
u:j=0
V=m.T0[i].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,132,l1,j,j,j,e,b+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
k=V
v:if k<=0{c=k
goto b
}
w= *_i32(a,uint32(b)+12)
if 0<=w{c=w
goto b
}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9133859,551,8531641)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x=0
Fn17930(m,32,102,x,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
f:F= *_i32(a,uint32(p)+24)
if F!=0{goto k
}
goto g
m:s=0
L=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,4,l1,s,s,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=L
goto o
l:if g!=0{goto n
}
goto p
q:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133859,533,8531641)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
t=0
Fn17930(m,32,120,t,t)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
r:e=d
u=0
goto s
t:if i!=0{goto u
}
k=e
goto v
i:y=u
goto j
}
func Fn17382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,h,i,bs,dP,bt,dQ,bu,dR,bv,I,dS,t,bw,u,J int32
var K,bx,by,dT,dU,L,N,O,bz,dV,dW,P,dX,dY,bA,bB int32
var f,dZ,d0,bC,d1,bD,Q,d2,v,bE,w,R,S,bF,bG,d3 int32
var d4,T,U,V,bH,d5,d6,W,d7,d8,bI,bJ,g,b,c,bK int32
var bL,bM,X,Y,bN,bO,Z,aa,ab,bP,bQ,ac,ad,ae,af,bR int32
var bS,ag,ah,ai,aj,ak,bT,bU,al,am,an,ao,ap,aq,bV,bW int32
var ar,as,at,au,av,aw,ax,bX,bY,ay,az,aA,aB,aC,aD,bZ int32
var b0,aE,aF,aG,aH,aI,b1,b2,aJ,aK,aL,aM,b3,b4,aN,aO int32
var aP,b5,b6,aQ,aR,b7,b8,aS,b9,x,ca,y,cb,cc,aT,cd int32
var aU,aV,ce,aW,aX,cf,aY,aZ,cg,ch,q,d9,ci,a0,j,cj int32
var ea,eb,ec,ed,ee,ef,eg,eh,ck,ei,ej,ek,el,em,en,eo int32
var ep,eq,er,cl,es,cm,a1,et,z,cn,A,a2,a3,co,cp,eu int32
var ev,a4,a5,a6,cq,ew,ex,a7,ey,ez,cr,cs,r,ct,cu,B int32
var l,k,a8,eA,cv,eB,eC,n,s,C,a9,ba,D,eD,eE,bb int32
var eF,eG,bc,eH,eI,bd,cw,eJ,eK,eL,eM,eN,eO,cx,eP,cy int32
var be,eQ,E,cz,F,bf,bg,cA,cB,eR,eS,bh,bi,bj,cC,eT int32
var eU,bk,eV,eW,cD,cE,o,cF,eX,cG,bl,eY,G,cH,H,bm int32
var bn,cI,cJ,eZ,e0,bo,bp,bq,cK,e1,e2,br,e3,e4,cL,cM int32
var e5,e6,cN,e7,e8,e9,fa,d,cO,e,cP,fb,fc,fd,fe,ff int64
var fg,cQ,cR,cS,fh,fi,fj,fk,fl,fm,fn,fo,cT,cU,cV,cW int64
var fp,fq,fr,fs,ft,fu,fv,fw,fx,fy,cX,cY,cZ,c0,c1,fz int64
var fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,c2,c3,c4,c5,c6 int64
var c7,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,c8 int64
var c9,da,db,dc,dd,de,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8 int64
var f9,ga,gb,gc,gd,ge,df,dg,dh,di,dj,dk,dl,dm,gf,gg int64
var gh,gi,gj,gk,gl,gm,gn,gp,gq,gr,gs,gt,dn,do,dp,dq int64
var dr,ds,dt,gu,gv,gw,gx,gy,gz,gA,gB,gC,gD,gE,gF,du int64
var dv,dw,dx,dy,dz,gG,gH,gI,gJ,gK,gL,gM,gN,gO,gP,dA int64
var dB,dC,dD,dE,gQ,gR,gS,gT,gU,gV,gW,gX,dF,dG,dH,dI int64
var gY,gZ,g0,g1,g2,g3,dJ,dK,dL,g4,g5,g6,g7,dM,dN,g8 int64
var g9,dO int64
_=eA
p=0
h= *_i32(a,uint32(l1)+4)
if h!=0{goto x
}
y:bs=0
*_i32(a,uint32(l0)+4)=bs
*_i32(a,uint32(l0)+12)=bs
return 1
z:Fn17286(m,l3)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
if l0!=l1{goto A
}
B:bt=Fn17288(m,l3)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if bt!=0{f=bt
goto f
}
if l3!=0{goto C
}
g:return 0
x:i= *_i32(a,uint32(l2)+4)
if i!=0{goto z
}
goto y
a:return 0
f:if h!=8{goto h
}
if i!=8{goto h
}
dZ=Fn17313(m,f,16)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if dZ==0{goto D
}
*_i32(a,uint32(f)+4)=16
g= *_i32(a,uint32(f))
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l2))
e5=int64(*_u32(a,uint32(c)))
e6=int64(*_u32(a,uint32(b)))
cN=e5*e6
*_u32(a,uint32(g))=uint32(cN)
e7=int64(*_u32(a,uint32(c)))
e8=int64(*_u32(a,uint32(b)+4))
e9=int64(*_u32(a,uint32(c)+4))
fa=int64(*_u32(a,uint32(b)))
d=32
cO=e9*fa+int64(uint64(cN)>>(uint(d)%64))
e=4294967295
cP=e7*e8+cO&e
*_u32(a,uint32(g)+4)=uint32(cP)
fb=int64(*_u32(a,uint32(c)+8))
fc=int64(*_u32(a,uint32(b)))
fd=int64(*_u32(a,uint32(c)+4))
fe=int64(*_u32(a,uint32(b)+4))
bK=base.I32_wrap_i64(int64(uint64(cP)>>(uint(d)%64)))
bL=bK+base.I32_wrap_i64(int64(uint64(cO)>>(uint(d)%64)))
ff=int64(*_u32(a,uint32(c)))
fg=int64(*_u32(a,uint32(b)+8))
cQ=base.I64_extend_i32_u(bL)+ff*fg
cR=fd*fe+cQ&e
cS=fb*fc+cR&e
*_u32(a,uint32(g)+8)=uint32(cS)
fh=int64(*_u32(a,uint32(c)))
fi=int64(*_u32(a,uint32(b)+12))
fj=int64(*_u32(a,uint32(c)+4))
fk=int64(*_u32(a,uint32(b)+8))
fl=int64(*_u32(a,uint32(c)+8))
fm=int64(*_u32(a,uint32(b)+4))
bM=base.I32_wrap_i64(int64(uint64(cQ)>>(uint(d)%64)))
X=bM+base.B2i32(uint32(bL)<uint32(bK))
Y=X+base.I32_wrap_i64(int64(uint64(cR)>>(uint(d)%64)))
bN=Y+base.I32_wrap_i64(int64(uint64(cS)>>(uint(d)%64)))
fn=int64(*_u32(a,uint32(c)+12))
fo=int64(*_u32(a,uint32(b)))
cT=base.I64_extend_i32_u(bN)+fn*fo
cU=fl*fm+cT&e
cV=fj*fk+cU&e
cW=fh*fi+cV&e
*_u32(a,uint32(g)+12)=uint32(cW)
fp=int64(*_u32(a,uint32(c)+16))
fq=int64(*_u32(a,uint32(b)))
fr=int64(*_u32(a,uint32(c)+12))
fs=int64(*_u32(a,uint32(b)+4))
ft=int64(*_u32(a,uint32(c)+8))
fu=int64(*_u32(a,uint32(b)+8))
fv=int64(*_u32(a,uint32(c)+4))
fw=int64(*_u32(a,uint32(b)+12))
bO=base.B2i32(uint32(X)<uint32(bM))+base.B2i32(uint32(Y)<uint32(X))+base.B2i32(uint32(bN)<uint32(Y))
Z=bO+base.I32_wrap_i64(int64(uint64(cT)>>(uint(d)%64)))
aa=Z+base.I32_wrap_i64(int64(uint64(cU)>>(uint(d)%64)))
ab=aa+base.I32_wrap_i64(int64(uint64(cV)>>(uint(d)%64)))
bP=ab+base.I32_wrap_i64(int64(uint64(cW)>>(uint(d)%64)))
fx=int64(*_u32(a,uint32(c)))
fy=int64(*_u32(a,uint32(b)+16))
cX=base.I64_extend_i32_u(bP)+fx*fy
cY=fv*fw+cX&e
cZ=ft*fu+cY&e
c0=fr*fs+cZ&e
c1=fp*fq+c0&e
*_u32(a,uint32(g)+16)=uint32(c1)
fz=int64(*_u32(a,uint32(c)))
fA=int64(*_u32(a,uint32(b)+20))
fB=int64(*_u32(a,uint32(c)+4))
fC=int64(*_u32(a,uint32(b)+16))
fD=int64(*_u32(a,uint32(c)+8))
fE=int64(*_u32(a,uint32(b)+12))
fF=int64(*_u32(a,uint32(c)+12))
fG=int64(*_u32(a,uint32(b)+8))
fH=int64(*_u32(a,uint32(c)+16))
fI=int64(*_u32(a,uint32(b)+4))
bQ=base.B2i32(uint32(Z)<uint32(bO))+base.B2i32(uint32(aa)<uint32(Z))+base.B2i32(uint32(ab)<uint32(aa))+base.B2i32(uint32(bP)<uint32(ab))
ac=bQ+base.I32_wrap_i64(int64(uint64(cX)>>(uint(d)%64)))
ad=ac+base.I32_wrap_i64(int64(uint64(cY)>>(uint(d)%64)))
ae=ad+base.I32_wrap_i64(int64(uint64(cZ)>>(uint(d)%64)))
af=ae+base.I32_wrap_i64(int64(uint64(c0)>>(uint(d)%64)))
bR=af+base.I32_wrap_i64(int64(uint64(c1)>>(uint(d)%64)))
fJ=int64(*_u32(a,uint32(c)+20))
fK=int64(*_u32(a,uint32(b)))
c2=base.I64_extend_i32_u(bR)+fJ*fK
c3=fH*fI+c2&e
c4=fF*fG+c3&e
c5=fD*fE+c4&e
c6=fB*fC+c5&e
c7=fz*fA+c6&e
*_u32(a,uint32(g)+20)=uint32(c7)
fL=int64(*_u32(a,uint32(c)+24))
fM=int64(*_u32(a,uint32(b)))
fN=int64(*_u32(a,uint32(c)+20))
fO=int64(*_u32(a,uint32(b)+4))
fP=int64(*_u32(a,uint32(c)+16))
fQ=int64(*_u32(a,uint32(b)+8))
fR=int64(*_u32(a,uint32(c)+12))
fS=int64(*_u32(a,uint32(b)+12))
fT=int64(*_u32(a,uint32(c)+8))
fU=int64(*_u32(a,uint32(b)+16))
fV=int64(*_u32(a,uint32(c)+4))
fW=int64(*_u32(a,uint32(b)+20))
bS=base.B2i32(uint32(ac)<uint32(bQ))+base.B2i32(uint32(ad)<uint32(ac))+base.B2i32(uint32(ae)<uint32(ad))+base.B2i32(uint32(af)<uint32(ae))+base.B2i32(uint32(bR)<uint32(af))
ag=bS+base.I32_wrap_i64(int64(uint64(c2)>>(uint(d)%64)))
ah=ag+base.I32_wrap_i64(int64(uint64(c3)>>(uint(d)%64)))
ai=ah+base.I32_wrap_i64(int64(uint64(c4)>>(uint(d)%64)))
aj=ai+base.I32_wrap_i64(int64(uint64(c5)>>(uint(d)%64)))
ak=aj+base.I32_wrap_i64(int64(uint64(c6)>>(uint(d)%64)))
bT=ak+base.I32_wrap_i64(int64(uint64(c7)>>(uint(d)%64)))
fX=int64(*_u32(a,uint32(c)))
fY=int64(*_u32(a,uint32(b)+24))
c8=base.I64_extend_i32_u(bT)+fX*fY
c9=fV*fW+c8&e
da=fT*fU+c9&e
db=fR*fS+da&e
dc=fP*fQ+db&e
dd=fN*fO+dc&e
de=fL*fM+dd&e
*_u32(a,uint32(g)+24)=uint32(de)
fZ=int64(*_u32(a,uint32(c)))
f0=int64(*_u32(a,uint32(b)+28))
f1=int64(*_u32(a,uint32(c)+4))
f2=int64(*_u32(a,uint32(b)+24))
f3=int64(*_u32(a,uint32(c)+8))
f4=int64(*_u32(a,uint32(b)+20))
f5=int64(*_u32(a,uint32(c)+12))
f6=int64(*_u32(a,uint32(b)+16))
f7=int64(*_u32(a,uint32(c)+16))
f8=int64(*_u32(a,uint32(b)+12))
f9=int64(*_u32(a,uint32(c)+20))
ga=int64(*_u32(a,uint32(b)+8))
gb=int64(*_u32(a,uint32(c)+24))
gc=int64(*_u32(a,uint32(b)+4))
bU=base.B2i32(uint32(ag)<uint32(bS))+base.B2i32(uint32(ah)<uint32(ag))+base.B2i32(uint32(ai)<uint32(ah))+base.B2i32(uint32(aj)<uint32(ai))+base.B2i32(uint32(ak)<uint32(aj))+base.B2i32(uint32(bT)<uint32(ak))
al=bU+base.I32_wrap_i64(int64(uint64(c8)>>(uint(d)%64)))
am=al+base.I32_wrap_i64(int64(uint64(c9)>>(uint(d)%64)))
an=am+base.I32_wrap_i64(int64(uint64(da)>>(uint(d)%64)))
ao=an+base.I32_wrap_i64(int64(uint64(db)>>(uint(d)%64)))
ap=ao+base.I32_wrap_i64(int64(uint64(dc)>>(uint(d)%64)))
aq=ap+base.I32_wrap_i64(int64(uint64(dd)>>(uint(d)%64)))
bV=aq+base.I32_wrap_i64(int64(uint64(de)>>(uint(d)%64)))
gd=int64(*_u32(a,uint32(c)+28))
ge=int64(*_u32(a,uint32(b)))
df=base.I64_extend_i32_u(bV)+gd*ge
dg=gb*gc+df&e
dh=f9*ga+dg&e
di=f7*f8+dh&e
dj=f5*f6+di&e
dk=f3*f4+dj&e
dl=f1*f2+dk&e
dm=fZ*f0+dl&e
*_u32(a,uint32(g)+28)=uint32(dm)
gf=int64(*_u32(a,uint32(c)+28))
gg=int64(*_u32(a,uint32(b)+4))
gh=int64(*_u32(a,uint32(c)+24))
gi=int64(*_u32(a,uint32(b)+8))
gj=int64(*_u32(a,uint32(c)+20))
gk=int64(*_u32(a,uint32(b)+12))
gl=int64(*_u32(a,uint32(c)+16))
gm=int64(*_u32(a,uint32(b)+16))
gn=int64(*_u32(a,uint32(c)+12))
gp=int64(*_u32(a,uint32(b)+20))
gq=int64(*_u32(a,uint32(c)+8))
gr=int64(*_u32(a,uint32(b)+24))
bW=base.B2i32(uint32(al)<uint32(bU))+base.B2i32(uint32(am)<uint32(al))+base.B2i32(uint32(an)<uint32(am))+base.B2i32(uint32(ao)<uint32(an))+base.B2i32(uint32(ap)<uint32(ao))+base.B2i32(uint32(aq)<uint32(ap))+base.B2i32(uint32(bV)<uint32(aq))
ar=bW+base.I32_wrap_i64(int64(uint64(df)>>(uint(d)%64)))
as=ar+base.I32_wrap_i64(int64(uint64(dg)>>(uint(d)%64)))
at=as+base.I32_wrap_i64(int64(uint64(dh)>>(uint(d)%64)))
au=at+base.I32_wrap_i64(int64(uint64(di)>>(uint(d)%64)))
av=au+base.I32_wrap_i64(int64(uint64(dj)>>(uint(d)%64)))
aw=av+base.I32_wrap_i64(int64(uint64(dk)>>(uint(d)%64)))
ax=aw+base.I32_wrap_i64(int64(uint64(dl)>>(uint(d)%64)))
bX=ax+base.I32_wrap_i64(int64(uint64(dm)>>(uint(d)%64)))
gs=int64(*_u32(a,uint32(c)+4))
gt=int64(*_u32(a,uint32(b)+28))
dn=base.I64_extend_i32_u(bX)+gs*gt
do=gq*gr+dn&e
dp=gn*gp+do&e
dq=gl*gm+dp&e
dr=gj*gk+dq&e
ds=gh*gi+dr&e
dt=gf*gg+ds&e
*_u32(a,uint32(g)+32)=uint32(dt)
gu=int64(*_u32(a,uint32(c)+8))
gv=int64(*_u32(a,uint32(b)+28))
gw=int64(*_u32(a,uint32(c)+12))
gx=int64(*_u32(a,uint32(b)+24))
gy=int64(*_u32(a,uint32(c)+16))
gz=int64(*_u32(a,uint32(b)+20))
gA=int64(*_u32(a,uint32(c)+20))
gB=int64(*_u32(a,uint32(b)+16))
gC=int64(*_u32(a,uint32(c)+24))
gD=int64(*_u32(a,uint32(b)+12))
bY=base.B2i32(uint32(ar)<uint32(bW))+base.B2i32(uint32(as)<uint32(ar))+base.B2i32(uint32(at)<uint32(as))+base.B2i32(uint32(au)<uint32(at))+base.B2i32(uint32(av)<uint32(au))+base.B2i32(uint32(aw)<uint32(av))+base.B2i32(uint32(ax)<uint32(aw))+base.B2i32(uint32(bX)<uint32(ax))
ay=bY+base.I32_wrap_i64(int64(uint64(dn)>>(uint(d)%64)))
az=ay+base.I32_wrap_i64(int64(uint64(do)>>(uint(d)%64)))
aA=az+base.I32_wrap_i64(int64(uint64(dp)>>(uint(d)%64)))
aB=aA+base.I32_wrap_i64(int64(uint64(dq)>>(uint(d)%64)))
aC=aB+base.I32_wrap_i64(int64(uint64(dr)>>(uint(d)%64)))
aD=aC+base.I32_wrap_i64(int64(uint64(ds)>>(uint(d)%64)))
bZ=aD+base.I32_wrap_i64(int64(uint64(dt)>>(uint(d)%64)))
gE=int64(*_u32(a,uint32(c)+28))
gF=int64(*_u32(a,uint32(b)+8))
du=base.I64_extend_i32_u(bZ)+gE*gF
dv=gC*gD+du&e
dw=gA*gB+dv&e
dx=gy*gz+dw&e
dy=gw*gx+dx&e
dz=gu*gv+dy&e
*_u32(a,uint32(g)+36)=uint32(dz)
gG=int64(*_u32(a,uint32(c)+28))
gH=int64(*_u32(a,uint32(b)+12))
gI=int64(*_u32(a,uint32(c)+24))
gJ=int64(*_u32(a,uint32(b)+16))
gK=int64(*_u32(a,uint32(c)+20))
gL=int64(*_u32(a,uint32(b)+20))
gM=int64(*_u32(a,uint32(c)+16))
gN=int64(*_u32(a,uint32(b)+24))
b0=base.B2i32(uint32(ay)<uint32(bY))+base.B2i32(uint32(az)<uint32(ay))+base.B2i32(uint32(aA)<uint32(az))+base.B2i32(uint32(aB)<uint32(aA))+base.B2i32(uint32(aC)<uint32(aB))+base.B2i32(uint32(aD)<uint32(aC))+base.B2i32(uint32(bZ)<uint32(aD))
aE=b0+base.I32_wrap_i64(int64(uint64(du)>>(uint(d)%64)))
aF=aE+base.I32_wrap_i64(int64(uint64(dv)>>(uint(d)%64)))
aG=aF+base.I32_wrap_i64(int64(uint64(dw)>>(uint(d)%64)))
aH=aG+base.I32_wrap_i64(int64(uint64(dx)>>(uint(d)%64)))
aI=aH+base.I32_wrap_i64(int64(uint64(dy)>>(uint(d)%64)))
b1=aI+base.I32_wrap_i64(int64(uint64(dz)>>(uint(d)%64)))
gO=int64(*_u32(a,uint32(c)+12))
gP=int64(*_u32(a,uint32(b)+28))
dA=base.I64_extend_i32_u(b1)+gO*gP
dB=gM*gN+dA&e
dC=gK*gL+dB&e
dD=gI*gJ+dC&e
dE=gG*gH+dD&e
*_u32(a,uint32(g)+40)=uint32(dE)
gQ=int64(*_u32(a,uint32(c)+16))
gR=int64(*_u32(a,uint32(b)+28))
gS=int64(*_u32(a,uint32(c)+20))
gT=int64(*_u32(a,uint32(b)+24))
gU=int64(*_u32(a,uint32(c)+24))
gV=int64(*_u32(a,uint32(b)+20))
b2=base.B2i32(uint32(aE)<uint32(b0))+base.B2i32(uint32(aF)<uint32(aE))+base.B2i32(uint32(aG)<uint32(aF))+base.B2i32(uint32(aH)<uint32(aG))+base.B2i32(uint32(aI)<uint32(aH))+base.B2i32(uint32(b1)<uint32(aI))
aJ=b2+base.I32_wrap_i64(int64(uint64(dA)>>(uint(d)%64)))
aK=aJ+base.I32_wrap_i64(int64(uint64(dB)>>(uint(d)%64)))
aL=aK+base.I32_wrap_i64(int64(uint64(dC)>>(uint(d)%64)))
aM=aL+base.I32_wrap_i64(int64(uint64(dD)>>(uint(d)%64)))
b3=aM+base.I32_wrap_i64(int64(uint64(dE)>>(uint(d)%64)))
gW=int64(*_u32(a,uint32(c)+28))
gX=int64(*_u32(a,uint32(b)+16))
dF=base.I64_extend_i32_u(b3)+gW*gX
dG=gU*gV+dF&e
dH=gS*gT+dG&e
dI=gQ*gR+dH&e
*_u32(a,uint32(g)+44)=uint32(dI)
gY=int64(*_u32(a,uint32(c)+28))
gZ=int64(*_u32(a,uint32(b)+20))
g0=int64(*_u32(a,uint32(c)+24))
g1=int64(*_u32(a,uint32(b)+24))
b4=base.B2i32(uint32(aJ)<uint32(b2))+base.B2i32(uint32(aK)<uint32(aJ))+base.B2i32(uint32(aL)<uint32(aK))+base.B2i32(uint32(aM)<uint32(aL))+base.B2i32(uint32(b3)<uint32(aM))
aN=b4+base.I32_wrap_i64(int64(uint64(dF)>>(uint(d)%64)))
aO=aN+base.I32_wrap_i64(int64(uint64(dG)>>(uint(d)%64)))
aP=aO+base.I32_wrap_i64(int64(uint64(dH)>>(uint(d)%64)))
b5=aP+base.I32_wrap_i64(int64(uint64(dI)>>(uint(d)%64)))
g2=int64(*_u32(a,uint32(c)+20))
g3=int64(*_u32(a,uint32(b)+28))
dJ=base.I64_extend_i32_u(b5)+g2*g3
dK=g0*g1+dJ&e
dL=gY*gZ+dK&e
*_u32(a,uint32(g)+48)=uint32(dL)
g4=int64(*_u32(a,uint32(c)+24))
g5=int64(*_u32(a,uint32(b)+28))
b6=base.B2i32(uint32(aN)<uint32(b4))+base.B2i32(uint32(aO)<uint32(aN))+base.B2i32(uint32(aP)<uint32(aO))+base.B2i32(uint32(b5)<uint32(aP))
aQ=b6+base.I32_wrap_i64(int64(uint64(dJ)>>(uint(d)%64)))
aR=aQ+base.I32_wrap_i64(int64(uint64(dK)>>(uint(d)%64)))
b7=aR+base.I32_wrap_i64(int64(uint64(dL)>>(uint(d)%64)))
g6=int64(*_u32(a,uint32(c)+28))
g7=int64(*_u32(a,uint32(b)+24))
dM=base.I64_extend_i32_u(b7)+g6*g7
dN=g4*g5+dM&e
*_u32(a,uint32(g)+52)=uint32(dN)
g8=int64(*_u32(a,uint32(c)+28))
g9=int64(*_u32(a,uint32(b)+28))
b8=base.B2i32(uint32(aQ)<uint32(b6))+base.B2i32(uint32(aR)<uint32(aQ))+base.B2i32(uint32(b7)<uint32(aR))
aS=b8+base.I32_wrap_i64(int64(uint64(dM)>>(uint(d)%64)))
b9=aS+base.I32_wrap_i64(int64(uint64(dN)>>(uint(d)%64)))
dO=g8*g9+base.I64_extend_i32_u(b9)
*_u32(a,uint32(g)+56)=uint32(dO)
*_i32(a,uint32(g)+60)=base.I32_wrap_i64(int64(uint64(dO)>>(uint(d)%64)))+(base.B2i32(uint32(aS)<uint32(b8))+base.B2i32(uint32(b9)<uint32(aS)))
d:eL= *_i32(a,uint32(l2)+12)
eM= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(f)+12)=eL^eM
if l0==f{goto i
}
eN=Fn17312(m,l0,f)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
if eN!=0{goto i
}
if l3!=0{goto E
}
j:return 0
A:if l2!=l0{f=l0
goto f
}
goto B
C:bu= *_i32(a,uint32(l3)+36)
if bu!=0{goto F
}
dR= *_i32(a,uint32(l3)+24)
bv=dR-1
*_i32(a,uint32(l3)+24)=bv
I= *_i32(a,uint32(l3)+32)
dS= *_i32(a,uint32(l3)+20)
t= *_i32(a,uint32(dS+bv<<2))
if uint32(I)<=uint32(t){goto k
}
bw= *_i32(a,uint32(l3)+12)
u=I-t
*_i32(a,uint32(l3)+12)=bw-u
J=1
K=(bw-J)&15
if u&J==0{L=u
N=K
goto l
}
bx=1
by=u-bx
if K!=0{L=by
N=K-bx
goto l
}
dT= *_i32(a,uint32(l3)+4)
dU= *_i32(a,uint32(dT)+320)
*_i32(a,uint32(l3)+4)=dU
L=by
N=15
l:if I==t+J{goto k
}
O=N
bz=L
G:if O==0{goto H
}
P=O-1
I:if P!=0{goto J
}
dX= *_i32(a,uint32(l3)+4)
dY= *_i32(a,uint32(dX)+320)
*_i32(a,uint32(l3)+4)=dY
bA=15
K:bB=bz-2
if bB!=0{O=bA
bz=bB
goto G
}
k: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=t
goto g
F: *_i32(a,uint32(l3)+36)=bu-1
goto g
H:dV= *_i32(a,uint32(l3)+4)
dW= *_i32(a,uint32(dV)+320)
*_i32(a,uint32(l3)+4)=dW
P=15
goto I
J:bA=P-1
goto K
b:if l3!=0{goto L
}
m:return o
h:x=h+i
if h<16{goto e
}
if i<16{goto e
}
ca=h-i
if 2<uint32(ca+1){goto e
}
if ca<0{goto M
}
y=h
N:cb=0
cc=16
aT=int32(uint32(y)>>(uint(cc)%32))
if aT!=0{goto O
}
cd=cb
P:if aT!=0{goto Q
}
aU=y
R:aV=int32(uint32(aU)>>8)
if aV!=0{goto S
}
ce=0
T:if aV!=0{goto U
}
aW=aU
V:aX=int32(uint32(aW)>>4)
if aX!=0{goto W
}
cf=0
X:if aX!=0{goto Y
}
aY=aW
Z:aZ=int32(uint32(aY)>>2)
if aZ!=0{goto aa
}
cg=0
ab:if aZ!=0{goto ac
}
ch=aY
ad:q=Fn17288(m,l3)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if q==0{o=p
goto b
}
ci=1
a0=base.B2i32(y!=cb)|cd|ce|cf|cg+base.B2i32(1<uint32(ch))-ci
j=ci<<(uint(a0)%32)
if base.B2i32(h<=j)&base.B2i32(i<=j)==0{goto ae
}
ck=int32(4)<<(uint(a0)%32)
ei=Fn17313(m,q,ck)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei==0{o=p
goto b
}
ek=Fn17313(m,f,ck)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
if ek==0{o=p
goto b
}
em= *_i32(a,uint32(f))
en= *_i32(a,uint32(l1))
eo= *_i32(a,uint32(l2))
ep= *_i32(a,uint32(q))
Fn17378(m,em,en,eo,j,h-j,i-j,ep)
a=m.M
*_i32(a,uint32(f)+4)=x
goto d
D:if l3!=0{goto af
}
n:return 0
af:bC= *_i32(a,uint32(l3)+36)
if bC!=0{goto ag
}
d1= *_i32(a,uint32(l3)+24)
bD=d1-1
*_i32(a,uint32(l3)+24)=bD
Q= *_i32(a,uint32(l3)+32)
d2= *_i32(a,uint32(l3)+20)
v= *_i32(a,uint32(d2+bD<<2))
if uint32(Q)<=uint32(v){goto o
}
bE= *_i32(a,uint32(l3)+12)
w=Q-v
*_i32(a,uint32(l3)+12)=bE-w
R=1
S=(bE-R)&15
if w&R==0{T=w
U=S
goto p
}
bF=1
bG=w-bF
if S!=0{T=bG
U=S-bF
goto p
}
d3= *_i32(a,uint32(l3)+4)
d4= *_i32(a,uint32(d3)+320)
*_i32(a,uint32(l3)+4)=d4
T=bG
U=15
p:if Q==v+R{goto o
}
V=U
bH=T
ah:if V==0{goto ai
}
W=V-1
aj:if W!=0{goto ak
}
d7= *_i32(a,uint32(l3)+4)
d8= *_i32(a,uint32(d7)+320)
*_i32(a,uint32(l3)+4)=d8
bI=15
al:bJ=bH-2
if bJ!=0{V=bI
bH=bJ
goto ah
}
o: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=v
goto n
ag: *_i32(a,uint32(l3)+36)=bC-1
goto n
ai:d5= *_i32(a,uint32(l3)+4)
d6= *_i32(a,uint32(d5)+320)
*_i32(a,uint32(l3)+4)=d6
W=15
goto aj
ak:bI=W-1
goto al
e:eq=Fn17313(m,f,x)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq==0{goto am
}
*_i32(a,uint32(f)+4)=x
r= *_i32(a,uint32(f))
ct= *_i32(a,uint32(l1))
cu= *_i32(a,uint32(l2))
if i<=h{goto an
}
B=h
l=cu
k=i
a8=ct
ao:if B<=0{goto ap
}
cv=r+k<<2
eB= *_i32(a,uint32(a8))
eC=Fn17290(m,r,l,k,eB)
a=m.M
*_i32(a,uint32(cv))=eC
if B==1{goto c
}
n=B
s=0
aq:C=s+cv
a9=4
ba=r+s
D=s+a8
eD= *_i32(a,uint32(D+a9))
eE=Fn17289(m,ba+a9,l,k,eD)
a=m.M
*_i32(a,uint32(C+a9))=eE
if n==2{goto c
}
bb=8
eF= *_i32(a,uint32(D+bb))
eG=Fn17289(m,ba+bb,l,k,eF)
a=m.M
*_i32(a,uint32(C+bb))=eG
if uint32(n)<4{goto c
}
bc=12
eH= *_i32(a,uint32(D+bc))
eI=Fn17289(m,ba+bc,l,k,eH)
a=m.M
*_i32(a,uint32(C+bc))=eI
if n==4{goto c
}
bd=16
cw=s+bd
eJ= *_i32(a,uint32(D+bd))
eK=Fn17289(m,cw+r,l,k,eJ)
a=m.M
*_i32(a,uint32(C+bd))=eK
if 5<uint32(n){n=n-4
s=cw
goto aq
}
c:goto d
M:y=i
goto N
O:cd=cc
goto P
Q:aU=aT
goto R
S:ce=8
goto T
U:aW=aV
goto V
W:cf=4
goto X
Y:aY=aX
goto Z
aa:cg=2
goto ab
ac:ch=aZ
goto ad
ae:cj=int32(8)<<(uint(a0)%32)
ea=Fn17313(m,q,cj)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea==0{o=p
goto b
}
ec=Fn17313(m,f,cj)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if ec==0{o=p
goto b
}
ee= *_i32(a,uint32(f))
ef= *_i32(a,uint32(l1))
eg= *_i32(a,uint32(l2))
eh= *_i32(a,uint32(q))
Fn17380(m,ee,ef,eg,j,h-j,i-j,eh)
a=m.M
*_i32(a,uint32(f)+4)=x
goto d
am:if l3!=0{goto ar
}
q:return 0
ar:cl= *_i32(a,uint32(l3)+36)
if cl!=0{goto as
}
es= *_i32(a,uint32(l3)+24)
cm=es-1
*_i32(a,uint32(l3)+24)=cm
a1= *_i32(a,uint32(l3)+32)
et= *_i32(a,uint32(l3)+20)
z= *_i32(a,uint32(et+cm<<2))
if uint32(a1)<=uint32(z){goto r
}
cn= *_i32(a,uint32(l3)+12)
A=a1-z
*_i32(a,uint32(l3)+12)=cn-A
a2=1
a3=(cn-a2)&15
if A&a2==0{a4=A
a5=a3
goto s
}
co=1
cp=A-co
if a3!=0{a4=cp
a5=a3-co
goto s
}
eu= *_i32(a,uint32(l3)+4)
ev= *_i32(a,uint32(eu)+320)
*_i32(a,uint32(l3)+4)=ev
a4=cp
a5=15
s:if a1==z+a2{goto r
}
a6=a5
cq=a4
at:if a6==0{goto au
}
a7=a6-1
av:if a7!=0{goto aw
}
ey= *_i32(a,uint32(l3)+4)
ez= *_i32(a,uint32(ey)+320)
*_i32(a,uint32(l3)+4)=ez
cr=15
ax:cs=cq-2
if cs!=0{a6=cr
cq=cs
goto at
}
r: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=z
goto q
as: *_i32(a,uint32(l3)+36)=cl-1
goto q
au:ew= *_i32(a,uint32(l3)+4)
ex= *_i32(a,uint32(ew)+320)
*_i32(a,uint32(l3)+4)=ex
a7=15
goto av
aw:cr=a7-1
goto ax
an:B=i
l=ct
k=h
a8=cu
goto ao
ap:eA=Fn17290(m,r,l,k,0)
a=m.M
goto c
i:o=1
goto b
E:cx= *_i32(a,uint32(l3)+36)
if cx!=0{goto ay
}
eP= *_i32(a,uint32(l3)+24)
cy=eP-1
*_i32(a,uint32(l3)+24)=cy
be= *_i32(a,uint32(l3)+32)
eQ= *_i32(a,uint32(l3)+20)
E= *_i32(a,uint32(eQ+cy<<2))
if uint32(be)<=uint32(E){goto t
}
cz= *_i32(a,uint32(l3)+12)
F=be-E
*_i32(a,uint32(l3)+12)=cz-F
bf=1
bg=(cz-bf)&15
if F&bf==0{bh=F
bi=bg
goto u
}
cA=1
cB=F-cA
if bg!=0{bh=cB
bi=bg-cA
goto u
}
eR= *_i32(a,uint32(l3)+4)
eS= *_i32(a,uint32(eR)+320)
*_i32(a,uint32(l3)+4)=eS
bh=cB
bi=15
u:if be==E+bf{goto t
}
bj=bi
cC=bh
az:if bj==0{goto aA
}
bk=bj-1
aB:if bk!=0{goto aC
}
eV= *_i32(a,uint32(l3)+4)
eW= *_i32(a,uint32(eV)+320)
*_i32(a,uint32(l3)+4)=eW
cD=15
aD:cE=cC-2
if cE!=0{bj=cD
cC=cE
goto az
}
t: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=E
goto j
ay: *_i32(a,uint32(l3)+36)=cx-1
goto j
aA:eT= *_i32(a,uint32(l3)+4)
eU= *_i32(a,uint32(eT)+320)
*_i32(a,uint32(l3)+4)=eU
bk=15
goto aB
aC:cD=bk-1
goto aD
L:cF= *_i32(a,uint32(l3)+36)
if cF!=0{goto aE
}
eX= *_i32(a,uint32(l3)+24)
cG=eX-1
*_i32(a,uint32(l3)+24)=cG
bl= *_i32(a,uint32(l3)+32)
eY= *_i32(a,uint32(l3)+20)
G= *_i32(a,uint32(eY+cG<<2))
if uint32(bl)<=uint32(G){goto v
}
cH= *_i32(a,uint32(l3)+12)
H=bl-G
*_i32(a,uint32(l3)+12)=cH-H
bm=1
bn=(cH-bm)&15
if H&bm==0{bo=H
bp=bn
goto w
}
cI=1
cJ=H-cI
if bn!=0{bo=cJ
bp=bn-cI
goto w
}
eZ= *_i32(a,uint32(l3)+4)
e0= *_i32(a,uint32(eZ)+320)
*_i32(a,uint32(l3)+4)=e0
bo=cJ
bp=15
w:if bl==G+bm{goto v
}
bq=bp
cK=bo
aF:if bq==0{goto aG
}
br=bq-1
aH:if br!=0{goto aI
}
e3= *_i32(a,uint32(l3)+4)
e4= *_i32(a,uint32(e3)+320)
*_i32(a,uint32(l3)+4)=e4
cL=15
aJ:cM=cK-2
if cM!=0{bq=cL
cK=cM
goto aF
}
v: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=G
goto m
aE: *_i32(a,uint32(l3)+36)=cF-1
goto m
aG:e1= *_i32(a,uint32(l3)+4)
e2= *_i32(a,uint32(e1)+320)
*_i32(a,uint32(l3)+4)=e2
br=15
goto aH
aI:cL=br-1
goto aJ
}
func Fn17456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,p,q,r,b,s,d,t,u,v,w,g,x,y,z,h int32
var i,A,B,C,D,j,k,E,l,F,n,G,H,I,J,K int32
var o,L,N,O,P,Q,R,S,e,c,T int32
var U,V,W,X int64
f=0
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
b= *_i32(a,uint32(l0)+40)
if b==0{e=f
goto b
}
if l0==0{goto f
}
s= *_i32(a,uint32(l0)+44)
d=s
g:switch l1-101{case 0:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47:goto i
case 48:goto j
case 49:goto k
case 50:goto l
case 51:goto m
case 52:goto n
case 53:goto o
default:}
switch l1-2{case 0:goto p
default:case 9:goto q
}
i:if d==0{e=f
goto b
}
R=Fn17205(m,d,l1,l2,l3)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
e=R
b:c=e
a:T=m.G0
m.G0=T+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:d=0
goto g
p:if d==0{goto r
}
P=Fn17205(m,d,2,l2,l3)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
c=P
goto a
q:if d==0{e=f
goto b
}
h= *_i32(a,uint32(b))
if h==2{goto s
}
l=h
t:if l==5{goto u
}
v:H= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=H& -16
I= *_i32(a,uint32(b))
if I!=6{e=0
goto b
}
J=Fn17205(m,d,11,l2,l3)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
o= *_i32(a,uint32(l0)+44)
L= *_i32(a,uint32(o)+32)
*_i32(a,uint32(l0)+32)=L
N= *_i32(a,uint32(l0)+28)
O= *_i32(a,uint32(o)+28)
*_i32(a,uint32(l0)+28)=N|O&15
c=J
goto a
h:if d==0{e=f
goto b
}
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=u& -16
v=Fn17205(m,d,101,l2,l3)
a=m.M
w=m.ExcPending
if w!=0{goto c
}
g= *_i32(a,uint32(l0)+44)
x= *_i32(a,uint32(g)+32)
*_i32(a,uint32(l0)+32)=x
y= *_i32(a,uint32(l0)+28)
z= *_i32(a,uint32(g)+28)
*_i32(a,uint32(l0)+28)=y|z&15
c=v
goto a
o:t= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l3))=t
c=1
goto a
n: *_i32(a,uint32(b)+60)=l3
c=1
goto a
m:X= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l3))=X
c=1
goto a
l:W= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+40)=W
c=1
goto a
k:V= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l3))=V
c=1
goto a
j:U= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+32)=U
c=1
goto a
c:return 0
s:i= *_i32(a,uint32(b)+40)
if i==0{goto d
}
A=m.T0[i].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+48,b+52,b+60)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
if A!=0{goto d
}
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=C& -16
k=0
w:if k==0{e=f
goto b
}
E= *_i32(a,uint32(b))
l=E
goto t
d:D= *_i32(a,uint32(b)+52)
if 0<D{goto x
}
j=6
y: *_i32(a,uint32(b))=j
k=1
goto w
x:j=5
goto y
u:F= *_i32(a,uint32(b)+44)
n=Fn17452(m,l0,b,F,6)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if n<=0{e=n
goto b
}
goto v
r:c=1
goto a
}
func Fn17565(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,z,f,A,B,r,C,s,D,E,i,F,G,t,H,h int32
var I,J,u,K,L,o,N,p,O,v,k,P,w,Q,R,b int32
var g,j,S,T,U,x,V,W,X,Y,l,Z,aa,ab,ac,q int32
var ad,n,ae,af,ag,ah,ai,y,aj,d,e,ak,al int32
_,_,_=D,Q,ak
c=0
z=m.G0
f=z-4096
m.G0=f
if l0==c{goto h
}
if l2&1==0{h=l0
goto d
}
r=Fn17197(m,24127388)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
s=0
D=Fn17205(m,r,130,s,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i=r
i:if i==0{goto j
}
if l0==i{h=i
goto d
}
b=i
g=c
c:j=Fn17207(m,l1,f,4096)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if j<=0{goto k
}
X=Fn17210(m,b,f,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==j{goto c
}
e:d=b
e=0
b:if l0!=d{goto l
}
f:m.G0=f+4096
return e
m:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9131675,66,8482810)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
y=0
Fn17930(m,46,524320,y,y)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=h
e=c
goto b
d:I= *_i32(a,uint32(l1)+4)
J= *_i32(a,uint32(I))
if J!=522{b=h
g=c
goto c
}
u=0
*_i32(a,uint32(f))=u
K=Fn17205(m,l1,129,u,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K<=0{b=h
g=c
goto c
}
o= *_i32(a,uint32(f))
if o==0{b=h
g=c
goto c
}
if o==0{goto n
}
N= *_i32(a,uint32(o))
p=N
o:if p==0{goto p
}
O= *_i32(a,uint32(p)+16)
v=O
q:if v&2097152==0{b=h
g=c
goto c
}
k=Fn17197(m,24127388)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if k==0{goto m
}
w=0
Q=Fn17205(m,k,130,w,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b=k
g=k
goto c
h:A=Fn17197(m,24127500)
a=m.M
B=m.ExcPending
if B==0{i=A
goto i
}
a:return 0
j:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9131675,44,8482810)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
t=0
Fn17930(m,46,524334,t,t)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=0
e=c
goto b
n:p=0
goto o
p:v=0
goto q
g:l=1
if l2&l!=0{goto r
}
if g==0{d=b
e=l
goto b
}
s:n=Fn17207(m,g,f,4096)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if n<0{goto e
}
if n==0{d=b
e=l
goto b
}
af=Fn17210(m,l0,f,n)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==n{goto s
}
goto e
t:if j<0{d=b
e=c
goto b
}
goto g
k:T= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(T))
if U!=522{goto t
}
x=0
V=Fn17205(m,l1,113,x,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if j!=0{d=b
e=c
goto b
}
if 0<V{goto g
}
d=b
e=c
goto b
r:Z=Fn17476(m,b,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{d=b
e=l
goto b
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9131675,94,8482810)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
q=0
Fn17930(m,46,140,q,q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d=b
e=q
goto b
l:ak=Fn17198(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto f
goto f
}
func Fn18055(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,y,z,n,A,h,B,o,C,D,p,i,E,F,G,q int32
var j,H,b,I,J,K,r,L,N,O,P,Q,R,s,S,e int32
var T,U,V,t,W,X,Y,u,Z,k,c,l,f,aa,ab,ac int32
var d,ad,ae,af,ag,v,ah,ai,aj,ak,al,am,an,ao,w,ap int32
var g,aq int32
_=af
x=m.G0
y=m.G4
if x-y<65536{goto h
}
z=m.G0
m.G0=z-32
n=Fn18739(m,l0,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=Fn19213(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h==0{goto e
}
if n==0{goto e
}
if l2!=0{goto i
}
i=Fn18739(m,l0,14)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if i!=0{goto j
}
f:q=0
j=Fn19247(m,l0,l1,q,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if j!=0{goto k
}
l:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9129559,485,8593534)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
r=0
Fn17930(m,6,786691,r,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
g=0
c:aq=m.G0
m.G0=aq+32
return g
h:base.Wasm_trap_unreachable()
for{}
a:return 0
g:g=0
goto c
e:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9129559,507,8593534)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
w=0
Fn17930(m,6,786691,w,w)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto g
i:o=Fn18739(m,l0,14)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if o!=0{goto m
}
p=0
n:if p==0{goto f
}
goto g
m:D=int32(*_u8(a,uint32(o)+4))
p=D&1
goto n
j:F=int32(*_u8(a,uint32(i)+4))
G=F|1
*_u8(a,uint32(i)+4)=uint8(G)
goto f
o:N=Fn19247(m,l0,l1,b,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto p
}
e=Fn18739(m,l0,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if e==0{goto q
}
X= *_i32(a,uint32(e)+16)
Y= *_i32(a,uint32(X))
if base.B2i32(Y==1)==0{goto b
}
u= *_i32(a,uint32(e)+8)
if u==0{goto r
}
Z= *_i32(a,uint32(u))
k=Z
s:if 0<k{goto t
}
b:Fn18829(m,b,9129559,496)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(h))
Fn19245(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(h))=l1
ak=Fn19230(m,n)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17902(m,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
g=ak
goto c
k:b=Fn18826(m,j,9129559,483)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b!=0{goto o
}
goto l
p:Fn18829(m,b,9129559,491)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9129559,492,8593534)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
s=0
Fn17930(m,6,786691,s,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
g=0
goto c
q:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
t=0
Fn17930(m,15,786691,t,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
r:k= -1
goto s
t:c=0
u:l= *_i32(a,uint32(e)+8)
f=0
if l==f{d=f
goto d
}
if c<0{d=f
goto d
}
aa= *_i32(a,uint32(l))
if aa<=c{d=f
goto d
}
ab= *_i32(a,uint32(l)+4)
ac= *_i32(a,uint32(ab+c<<2))
d=ac
d:ad= *_i32(a,uint32(d)+16)
ae= *_i32(a,uint32(d)+12)
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,b,ad)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v=c+1
if k!=v{c=v
goto u
}
goto b
goto b
}
func Fn18091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var s,b,t,o,u,v,i,w,c,x,y,z,j,A,e,B int32
var C,D,k,E,p,F,G,H,I,l,J,K,L,N,O,P int32
var Q,R,S,T,d,U,V,W,X,n,Y,q,Z,aa,ab,ac int32
var r,ad,ae,f,af,g,h,ag int32
var ah,ai,aj,ak,al,am,an int64
s=m.G0
b=s-96
m.G0=b
if l0==0{goto f
}
t= *_i32(a,uint32(l0))
o=t
g:if o==0{goto h
}
c=Fn17040(m,24173816,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if c==0{goto i
}
e=Fn18078(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if e<0{goto j
}
p= *_i32(a,uint32(c)+16)
if p==0{goto e
}
F=Fn16999(m,b+32,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto k
}
l:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9121166,280,8429987)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l=0
Fn17930(m,6,123,l,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=l
c:if e==0{g=c
h=f
goto b
}
Fn18832(m,b+32,e)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
g=c
h=f
b:Fn17094(m,g,24173816)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
m.G0=b+96
return h
f:o=0
goto g
h:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9121166,254,8429987)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=0
Fn17930(m,6,131,i,i)
a=m.M
w=m.ExcPending
if w==0{g=i
h=0
goto b
}
a:return 0
i:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9121166,263,8429987)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
j=0
Fn17930(m,6,114,j,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
g=j
h=0
goto b
j:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9121166,269,8429987)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=0
Fn17930(m,6,130,k,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=c
h=k
goto b
e:K= *_i32(a,uint32(c)+4)
L=Fn16999(m,b+8,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto d
}
O= *_i32(a,uint32(c)+8)
P=Fn16999(m,b+16,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto d
}
R= *_i32(a,uint32(c)+12)
S=Fn16999(m,b+24,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto d
}
d=0
ai= *_i64(a,uint32(b)+8)
aj= *_i64(a,uint32(b)+16)
ak= *_i64(a,uint32(b)+24)
U=Fn18606(m,d,d,d,d,ai,aj,ak,d,d,l7,l8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto m
}
d:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9121166,291,8429987)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
n=0
Fn17930(m,6,171,n,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f=n
goto c
k:ah= *_i64(a,uint32(b)+32)
if ah==base.I64_extend_i32_u(e){goto e
}
goto l
m:q= *_i32(a,uint32(c))
Z= *_i32(a,uint32(q)+8)
aa= *_i32(a,uint32(q))
al= *_i64(a,uint32(b)+8)
am= *_i64(a,uint32(b)+16)
an= *_i64(a,uint32(b)+24)
ab=Fn18606(m,l1,l2,Z,aa,al,am,an,b+32,e,l7,l8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{f=d
goto c
}
r=0
ad=Fn18031(m,l0,r,b+32,r,l6)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f=ad
goto c
}
func Fn18311(m*base.Module,l0 int32,l1 int32){a:=m.M
var ak,b,al,am,an,ao,w,x,y,z,A,B,C,D,E,F int32
var G,H,I,J,K,L,N,O,P,Q,c,R,S,T,U,V int32
var W,X,Y,Z,r,s,d,e,f,aa,ap,ab,aq,g,ar,t int32
var as,ac,p,u,at,h,ad,au,v,av,aw,i,ax,ay,ae,az int32
var j,af,aA,ag,aB,aC,k,aD,aE,aF,l,aG,aH,ah,aI,n int32
var aJ,aK,aL,o,aM,ai,aN,aO,q,aP,aQ,aR,aS,aT int32
var aj,aU,aV,aW int64
ak=m.G0
b=ak-336
m.G0=b
aj= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+304)=aj
aU= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+328)=aU
aV= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+312)=aV
aW= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+320)=aW
al=base.I32_wrap_i64(aj)&248
*_u8(a,uint32(b)+304)=uint8(al)
am=int32(*_u8(a,uint32(b)+335))
an=am&63|64
*_u8(a,uint32(b)+335)=uint8(an)
Fn18297(m,b+144,b+304)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
w= *_i32(a,uint32(b)+184)
x= *_i32(a,uint32(b)+224)
*_i32(a,uint32(b)+96)=w+x
y= *_i32(a,uint32(b)+188)
z= *_i32(a,uint32(b)+228)
*_i32(a,uint32(b)+100)=y+z
A= *_i32(a,uint32(b)+192)
B= *_i32(a,uint32(b)+232)
*_i32(a,uint32(b)+104)=A+B
C= *_i32(a,uint32(b)+196)
D= *_i32(a,uint32(b)+236)
*_i32(a,uint32(b)+108)=C+D
E= *_i32(a,uint32(b)+200)
F= *_i32(a,uint32(b)+240)
*_i32(a,uint32(b)+112)=E+F
G= *_i32(a,uint32(b)+204)
H= *_i32(a,uint32(b)+244)
*_i32(a,uint32(b)+116)=G+H
*_i32(a,uint32(b)+48)=x-w
*_i32(a,uint32(b)+52)=z-y
*_i32(a,uint32(b)+56)=B-A
*_i32(a,uint32(b)+60)=D-C
*_i32(a,uint32(b)+64)=F-E
*_i32(a,uint32(b)+68)=H-G
I= *_i32(a,uint32(b)+208)
J= *_i32(a,uint32(b)+248)
*_i32(a,uint32(b)+120)=I+J
K= *_i32(a,uint32(b)+212)
L= *_i32(a,uint32(b)+252)
*_i32(a,uint32(b)+124)=K+L
N= *_i32(a,uint32(b)+216)
O= *_i32(a,uint32(b)+256)
*_i32(a,uint32(b)+128)=N+O
P= *_i32(a,uint32(b)+220)
Q= *_i32(a,uint32(b)+260)
*_i32(a,uint32(b)+132)=P+Q
*_i32(a,uint32(b)+72)=J-I
*_i32(a,uint32(b)+76)=L-K
*_i32(a,uint32(b)+80)=O-N
*_i32(a,uint32(b)+84)=Q-P
Fn18304(m,b,b+48)
a=m.M
c=b+96
Fn18302(m,c,c,b)
a=m.M
R= *_i32(a,uint32(c)+32)
S= *_i32(a,uint32(c)+28)
T= *_i32(a,uint32(c)+24)
U= *_i32(a,uint32(c)+20)
V= *_i32(a,uint32(c)+16)
W= *_i32(a,uint32(c)+12)
X= *_i32(a,uint32(c)+8)
Y= *_i32(a,uint32(c)+4)
Z= *_i32(a,uint32(c))
r= *_i32(a,uint32(c)+36)
s=19
d=25
e=26
f=((R+(S+(T+(U+(V+(W+(X+(Y+(Z+(r*s+16777216)>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32)+r)>>(uint(d)%32)*s+Z
*_u8(a,uint32(l0))=uint8(f)
aa=16
ap=int32(uint32(f)>>(uint(aa)%32))
*_u8(a,uint32(l0)+2)=uint8(ap)
ab=8
aq=int32(uint32(f)>>(uint(ab)%32))
*_u8(a,uint32(l0)+1)=uint8(aq)
g=Y+f>>(uint(e)%32)
ar=int32(uint32(g)>>14)
*_u8(a,uint32(l0)+5)=uint8(ar)
t=6
as=int32(uint32(g)>>(uint(t)%32))
*_u8(a,uint32(l0)+4)=uint8(as)
ac=24
p=3
u=2
at=int32(uint32(f)>>(uint(ac)%32))&p|g<<(uint(u)%32)
*_u8(a,uint32(l0)+3)=uint8(at)
h=X+g>>(uint(d)%32)
ad=13
au=int32(uint32(h)>>(uint(ad)%32))
*_u8(a,uint32(l0)+8)=uint8(au)
v=5
av=int32(uint32(h)>>(uint(v)%32))
*_u8(a,uint32(l0)+7)=uint8(av)
aw=h<<(uint(p)%32)|int32(uint32(g&29360128)>>22)
*_u8(a,uint32(l0)+6)=uint8(aw)
i=W+h>>(uint(e)%32)
ax=int32(uint32(i)>>11)
*_u8(a,uint32(l0)+11)=uint8(ax)
ay=int32(uint32(i)>>(uint(p)%32))
*_u8(a,uint32(l0)+10)=uint8(ay)
ae=21
az=i<<(uint(v)%32)|int32(uint32(h&65011712)>>(uint(ae)%32))
*_u8(a,uint32(l0)+9)=uint8(az)
j=V+i>>(uint(d)%32)
af=18
aA=int32(uint32(j)>>(uint(af)%32))
*_u8(a,uint32(l0)+15)=uint8(aA)
ag=10
aB=int32(uint32(j)>>(uint(ag)%32))
*_u8(a,uint32(l0)+14)=uint8(aB)
aC=int32(uint32(j)>>(uint(u)%32))
*_u8(a,uint32(l0)+13)=uint8(aC)
k=U+j>>(uint(e)%32)
*_u8(a,uint32(l0)+16)=uint8(k)
aD=j<<(uint(t)%32)|int32(uint32(i&33030144)>>(uint(s)%32))
*_u8(a,uint32(l0)+12)=uint8(aD)
aE=int32(uint32(k)>>(uint(aa)%32))
*_u8(a,uint32(l0)+18)=uint8(aE)
aF=int32(uint32(k)>>(uint(ab)%32))
*_u8(a,uint32(l0)+17)=uint8(aF)
l=T+k>>(uint(d)%32)
aG=int32(uint32(l)>>15)
*_u8(a,uint32(l0)+21)=uint8(aG)
aH=int32(uint32(l)>>7)
*_u8(a,uint32(l0)+20)=uint8(aH)
ah=1
aI=int32(uint32(k)>>(uint(ac)%32))&ah|l<<(uint(ah)%32)
*_u8(a,uint32(l0)+19)=uint8(aI)
n=S+l>>(uint(e)%32)
aJ=int32(uint32(n)>>(uint(ad)%32))
*_u8(a,uint32(l0)+24)=uint8(aJ)
aK=int32(uint32(n)>>(uint(v)%32))
*_u8(a,uint32(l0)+23)=uint8(aK)
aL=n<<(uint(p)%32)|int32(uint32(l&58720256)>>23)
*_u8(a,uint32(l0)+22)=uint8(aL)
o=R+n>>(uint(d)%32)
aM=int32(uint32(o)>>12)
*_u8(a,uint32(l0)+27)=uint8(aM)
ai=4
aN=int32(uint32(o)>>(uint(ai)%32))
*_u8(a,uint32(l0)+26)=uint8(aN)
aO=o<<(uint(ai)%32)|int32(uint32(n&31457280)>>(uint(ae)%32))
*_u8(a,uint32(l0)+25)=uint8(aO)
q=r+o>>(uint(e)%32)
aP=int32(uint32(q)>>(uint(ag)%32))
*_u8(a,uint32(l0)+30)=uint8(aP)
aQ=int32(uint32(q)>>(uint(u)%32))
*_u8(a,uint32(l0)+29)=uint8(aQ)
aR=int32(uint32(q&33292288)>>(uint(af)%32))
*_u8(a,uint32(l0)+31)=uint8(aR)
aS=q<<(uint(t)%32)|int32(uint32(o&66060288)>>20)
*_u8(a,uint32(l0)+28)=uint8(aS)
Fn18832(m,b+304,32)
a=m.M
aT=m.ExcPending
if aT==0{m.G0=b+336
return
}
a:return
}
func Fn18896(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,w,x,h,y,z,c,A,e,i,j,f,k,B,l,n int32
var C,D,E,o,F,d,p,q,g,r,G,s,t,H,I,J int32
var u,K,L,N,v,O int32
b= *_i32(a,uint32(l0)+8)
if b==0{goto b
}
z= *_i32(a,uint32(l0)+4)
switch z-1{case 0:goto c
case 1:goto d
default:}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9123201,209,8481238)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
v=0
Fn17930(m,15,124,v,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
b:Fn17928(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn17929(m,9123201,202,8481238)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn17930(m,15,786690,h,h)
a=m.M
y=m.ExcPending
if y==0{return 0
}
a:return 0
d:d= *_i32(a,uint32(l0)+12)
if uint32(d)<uint32(l2){goto e
}
q=l2+b
if d!=l2{goto f
}
g:H=int32(*_i8(a,uint32(q-1)))
if 0<=H{goto h
}
i:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9123201,156,8668006)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
u=0
Fn17930(m,15,126,u,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
c:c= *_i32(a,uint32(l0)+12)
A=int32(*_i8(a,uint32(b+c-1)))
e=A>>7
if uint32(c)<uint32(l2){goto j
}
j=l2+b
if c!=l2{goto k
}
l:C=int32(*_u8(a,uint32(j-1)))
if 0<=base.I32_extend8_s(C^e){goto m
}
n:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9123201,156,8668006)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
o=0
Fn17930(m,15,126,o,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
j:i=l2-c
if i!=0{goto o
}
p:if c!=0{goto q
}
r:return 1
o:base.MemoryFill(m,c+l1,e,i)
goto p
q:base.MemoryCopy(m,l1,b,c)
goto r
m:if l2!=0{goto s
}
t:return 1
k:f=j
k=c-l2
u:B=int32(*_u8(a,uint32(f)))
if B!=e&255{goto n
}
l=1
n=k-l
if n!=0{f=f+l
k=n
goto u
}
goto l
s:base.MemoryCopy(m,l1,b,l2)
goto t
e:p=l2-d
if p!=0{goto v
}
w:if d!=0{goto x
}
y:return 1
v:base.MemoryFill(m,d+l1,int32(0),p)
goto w
x:base.MemoryCopy(m,l1,b,d)
goto y
h:if l2!=0{goto z
}
A:return 1
f:g=q
r=d-l2
B:G=int32(*_u8(a,uint32(g)))
if G!=0{goto i
}
s=1
t=r-s
if t!=0{g=g+s
r=t
goto B
}
goto g
z:base.MemoryCopy(m,l1,b,l2)
goto A
}
func Fn20392(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,D,e,x,y,c,i,j,k,l,n,o,p,E,F,G int32
var H,t,I,J,K,q,r,s,f,g,h,z,A,L,N,O int32
var P,u,Q,R,S,T,U,v,V,B,C,W,X,Y,Z,w int32
var aa,b int32
var ab,ac int64
d=0
D=m.G0
e=D-32
m.G0=e
if l0==d{b=d
goto b
}
x=1
if l1==0{b=x
goto b
}
y= *_i32(a,uint32(l1))
if y==0{b=x
goto b
}
c=l1
i=0
j=y
k=d
l=d
n=d
o=d
p=d
h:E=int32(*_u8(a,uint32(j)))
switch E-105{case 0:goto i
default:q=i
r=k
s=l
f=n
g=o
h=p
case 2:goto j
case 12:goto k
}
c:z=c+20
A= *_i32(a,uint32(z))
if A!=0{c=z
i=q
j=A
k=r
l=s
n=f
o=g
p=h
goto h
}
if f==0{goto f
}
L=Fn18902(m,f,16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto f
}
Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9135708,114,8569067)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
u=0
Fn17930(m,57,104,u,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b=u
b:m.G0=e+32
return b
d:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9112814,t,8675635)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(e))=j
Fn17930(m,57,252,9040380,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=0
goto b
l:if k==0{q=i
r=c
s=l
f=n
g=o
h=c
goto c
}
t=68
goto d
e:q=i
r=k
s=l
f=n
g=o
h=p
goto c
k:H=Fn37990(m,8438283,j+1)
a=m.M
if H==0{goto l
}
goto e
j:G=Fn37990(m,8762351,j+1)
a=m.M
if G!=0{goto e
}
if l==0{q=i
r=k
s=c
f=n
g=c
h=p
goto c
}
t=57
goto d
i:F=Fn37990(m,8762365,j+1)
a=m.M
if F!=0{goto e
}
if i==0{q=c
r=k
s=l
f=c
g=o
h=p
goto c
}
t=46
goto d
a:return 0
f:if g==0{goto g
}
R=Fn18902(m,g,32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto g
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9135708,119,8569067)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v=0
Fn17930(m,57,104,v,v)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=v
goto b
g:B=1
if h==0{b=B
goto b
}
ab= *_i64(a,uint32(l0)+160)
*_i64(a,uint32(e)+16)=ab
ac= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(e)+24)=ac
C=16
W=Fn18917(m,h,e+C,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{b=B
goto b
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9135708,129,8569067)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
w=0
Fn17930(m,57,104,w,w)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=w
goto b
}
func Fn22851(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,i,f,j,g,k,l,n,h,o,p,q,c,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z int32
_,_,_,_=C,E,U,W
if l1!=0{goto h
}
i:return
h:b=l1
j:d= *_i32(a,uint32(b)+36)
e= *_i32(a,uint32(b)+16)
if e!=0{goto k
}
l:f= *_i32(a,uint32(b)+20)
if f!=0{goto m
}
n:g= *_i32(a,uint32(b)+8)
if g!=0{goto o
}
p:l= *_i32(a,uint32(b)+24)
Fn22854(m,l0,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
h= *_i32(a,uint32(b)+28)
if h!=0{goto q
}
r:p= *_i32(a,uint32(b)+12)
Fn23321(m,l0,p)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
c= *_i32(a,uint32(b)+32)
if c!=0{goto s
}
t:if l0==0{goto d
}
b:I= *_i32(a,uint32(l0)+356)
if uint32(I)<=uint32(b){goto e
}
J= *_i32(a,uint32(l0)+348)
if uint32(J)<=uint32(b){goto u
}
L= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(L){goto e
}
N= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=N
*_i32(a,uint32(l0)+336)=b
c:if d!=0{b=d
goto j
}
goto i
k:Fn22853(m,l0,e)
a=m.M
i=m.ExcPending
if i==0{goto l
}
a:return
m:Fn23061(m,l0,f)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
goto n
o:Fn23322(m,l0,g,1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
goto p
q:Fn23413(m,l0,h)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
goto r
d:Q= *(*int32)(unsafe.Add(a,_consts[105]))
if Q!=0{goto v
}
w:Y= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[Y].(func(*base.Module,int32))(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
s:if l0==0{goto f
}
r= *_i32(a,uint32(l0)+356)
if uint32(r)<=uint32(c){goto g
}
s= *_i32(a,uint32(l0)+348)
if uint32(s)<=uint32(c){goto x
}
u= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(u){goto g
}
v= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=v
*_i32(a,uint32(l0)+336)=c
goto b
f:y= *(*int32)(unsafe.Add(a,_consts[105]))
if y!=0{goto y
}
z:G= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[G].(func(*base.Module,int32))(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto t
g:w= *_i32(a,uint32(l0)+528)
if w==0{goto f
}
Fn22852(m,l0,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
x:t= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=t
*_i32(a,uint32(l0)+344)=c
goto b
y:z= *(*int32)(unsafe.Add(a,_consts[107]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=28166848
D= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=D-A
E=28166884
F= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=F-1
goto z
e:O= *_i32(a,uint32(l0)+528)
if O==0{goto d
}
Fn22852(m,l0,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
u:K= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=K
*_i32(a,uint32(l0)+344)=b
goto c
v:R= *(*int32)(unsafe.Add(a,_consts[107]))
S=m.T0[R].(func(*base.Module,int32)int32)(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=28166848
V= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=V-S
W=28166884
X= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=X-1
goto w
}
func Fn23205(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,f,j,k,b,l,c,n,g,o,p,h,d,q,r int32
var s,t,u,v,x,w int32
e=int32(*_u8(a,uint32(l0)))
i=base.I32_extend8_s(e)
if 0<=i{*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
return 1
}
f=int32(*_i8(a,uint32(l0)+1))
if 0<=f{*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)&255|base.I64_extend_i32_u(i)&127<<7
return 2
}
j=f&255
k=int32(*_i8(a,uint32(l0)+2))
b=(k&127|e<<14)&2080895
if 0<=k{*_i64(a,uint32(l1))=base.I64_extend_i32_u(b|j<<7&16256)
return 3
}
l=int32(*_i8(a,uint32(l0)+3))
c=(l&127|j<<14)&2080895
if 0<=l{*_i64(a,uint32(l1))=base.I64_extend_i32_u(c|b<<7)
return 4
}
n=int32(*_u8(a,uint32(l0)+4))
g=n|b<<14
o=base.I32_extend8_s(n)
if 0<=o{*_i64(a,uint32(l1))=base.I64_extend_i32_u(g|c<<7)|base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
return 5
}
p=int32(*_i8(a,uint32(l0)+5))
h=p&255|c<<14
d=c|b<<7
if 0<=p{*_i64(a,uint32(l1))=base.I64_extend_i32_u(h|g<<7&266354560)|base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
return 6
}
q=int32(*_i8(a,uint32(l0)+6))
r=q&255|g<<14
if 0<=q{s=7
*_i64(a,uint32(l1))=base.I64_extend_i32_u(r&-266354561|h<<(uint(s)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
return s
}
t=int32(*_i8(a,uint32(l0)+7))
u=t&255|h<<14
v=r&2080895
if 0<=t{*_i64(a,uint32(l1))=base.I64_extend_i32_u(u&-266354561|v<<7)|base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
return 8
}
x=int32(*_u8(a,uint32(l0)+8))
w=15
*_i64(a,uint32(l1))=base.I64_extend_i32_u(u<<8&532709120|(x|v<<(uint(w)%32)))|base.I64_extend_i32_u(int32(uint32(o)>>3)&w|d<<4)<<32
return 9
}
func Fn23300(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,c,I,J,s,K,L,t,N,k,u,O,l,v,n,P int32
var d,f,g,w,Q,x,R,h,b,S,T,U,y,z,V,W int32
var A,X,B,o,C,Y,D,E,p,Z,aa,q,F,r,e,ab int32
var i,ac,ad,ae,G,j int32
H=m.G0
c=H-16
m.G0=c
I= *_i32(a,uint32(l1)+28)
J= *_i32(a,uint32(l1)+32)
s= *_i32(a,uint32(l0)+116)
K= *_i32(a,uint32(l0)+40)
L=int32(*_u16(a,uint32(l0)+48))
t=Fn23299(m,s,K,l1,0,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if t!=0{j=t
goto b
}
k=I+J
u=int32(*_u16(a,uint32(l0)+48))
O= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(u+O))
v=8
n= *_i32(a,uint32(s)+52)
P= *_i32(a,uint32(n)+40)
d=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(l,v)
f=u
g=P-4
d:w= *_i32(a,uint32(n))
Q= *_i32(a,uint32(w)+220)
x=m.T0[Q].(func(*base.Module,int32,int32,int32,int32)int32)(m,w,d,c+12,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if x!=0{j=x
goto b
}
h= *_i32(a,uint32(c)+12)
b= *_i32(a,uint32(h)+8)
S= *_i32(a,uint32(b)+4)
if S==d{goto e
}
*_i32(a,uint32(b)+72)=h
*_i32(a,uint32(b)+52)=n
*_i32(a,uint32(b)+4)=d
U= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b)+56)=U
if d==1{goto f
}
y=0
g: *_u8(a,uint32(b)+9)=uint8(y)
z=h
h:V= *_i32(a,uint32(z)+32)
if V==1{goto i
}
j: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=82563
*_i32(a,uint32(c))=8713303
A=11
Fn22847(m,A,9158234,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
q=A
F=d
r=g
k:e= *_i32(a,uint32(b)+72)
if e==0{goto c
}
ab=int32(*_u8(a,uint32(e)+28))
if ab&32!=0{goto l
}
Fn22906(m,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c:if q!=0{j=q
goto b
}
G=f+r
if G<k{d=F
f=G
g=r
goto d
}
j=0
b:m.G0=c+16
return j
a:return 0
e:T= *_i32(a,uint32(b)+72)
z=T
goto h
f:y=100
goto g
m:if uint32(f+g)<uint32(k){goto n
}
Y= *_i32(a,uint32(b)+56)
D=Y
E=d
p=k-f
o:Z=Fn23299(m,b,D+4,l1,f,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
q=Z
F=E
r=p
goto k
i:W=int32(*_u8(a,uint32(b)))
if W==0{goto m
}
goto j
n:B= *_i32(a,uint32(b)+56)
o= *_i32(a,uint32(B))
C=8
D=B
E=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(C)%32))^base.I32_rotr(o,C)
p=g
goto o
l:i= *_i32(a,uint32(e)+20)
ac= *_i32(a,uint32(i)+144)
*_i32(a,uint32(i)+144)=e
*_i32(a,uint32(e)+16)=ac
ad= *_i32(a,uint32(i)+128)
*_i32(a,uint32(i)+128)=ad-1
goto c
}
func Fn23412(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,d,k,e,g,c,l,n,o,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,h,D,E,b,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,i,Y,Z int32
var j,aa int32
_,_,_,_=x,z,R,T
f=0
d= *_i32(a,uint32(l1)+4)
if d==f{goto d
}
k=int32(*_i16(a,uint32(l1)+34))
if 0<k{goto i
}
b=d
j:F= *_i32(a,uint32(l0)+356)
if uint32(F)<=uint32(b){goto e
}
G= *_i32(a,uint32(l0)+348)
if uint32(G)<=uint32(b){goto k
}
I= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(I){goto e
}
J= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=J
*_i32(a,uint32(l0)+336)=b
b:X=int32(*_u8(a,uint32(l1)+43))
if X!=0{goto f
}
i= *_i32(a,uint32(l1)+52)
if i==0{goto f
}
Fn23061(m,l0,i)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f:Z= *_i32(a,uint32(l0)+528)
if Z!=0{goto d
}
j=0
*_u16(a,uint32(l1)+34)=uint16(j)
*_i32(a,uint32(l1)+4)=j
aa=int32(*_u8(a,uint32(l1)+43))
if aa!=0{goto d
}
*_i32(a,uint32(l1)+52)=0
d:return
i:e=d
g=f
l:c= *_i32(a,uint32(e))
if c==0{goto c
}
if l0==0{goto g
}
l= *_i32(a,uint32(l0)+356)
if uint32(l)<=uint32(c){goto h
}
n= *_i32(a,uint32(l0)+348)
if uint32(n)<=uint32(c){goto m
}
p= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(p){goto h
}
q= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=q
*_i32(a,uint32(l0)+336)=c
c:h=g+1
D=int32(*_i16(a,uint32(l1)+34))
if h<D{e=e+12
g=h
goto l
}
E= *_i32(a,uint32(l1)+4)
b=E
goto j
g:t= *(*int32)(unsafe.Add(a,_consts[105]))
if t!=0{goto n
}
o:B= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[B].(func(*base.Module,int32))(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
h:r= *_i32(a,uint32(l0)+528)
if r==0{goto g
}
Fn22852(m,l0,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto c
m:o= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=o
*_i32(a,uint32(l0)+344)=c
goto c
a:return
n:u= *(*int32)(unsafe.Add(a,_consts[107]))
v=m.T0[u].(func(*base.Module,int32)int32)(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=28166848
y= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=y-v
z=28166884
A= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=A-1
goto o
e:K= *_i32(a,uint32(l0)+528)
if K!=0{goto p
}
if b==0{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[105]))
if N!=0{goto q
}
r:V= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[V].(func(*base.Module,int32))(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
k:H= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=H
*_i32(a,uint32(l0)+344)=b
goto b
p:Fn22852(m,l0,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
q:O= *(*int32)(unsafe.Add(a,_consts[107]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=28166848
S= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=S-P
T=28166884
U= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=U-1
goto r
}
func Fn23474(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,d,f,b,e,o,g,h,j,p,q,r,k,s,t,u int32
var v,i,w,x,y,z,l,A,B,c,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T int32
_,_=O,Q
n=m.G0
d=n-32
m.G0=d
f= *_i32(a,uint32(l1)+4)
if f==0{goto c
}
if l2!=0{goto h
}
i: *_i32(a,uint32(d))=f
Fn22913(m,l0,8621160,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c:m.G0=d+32
return
j:x= *_i32(a,uint32(e)+8)
y=Fn23514(m,b,x,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l1)+8)=y
l= *_i32(a,uint32(e)+12)
if l!=0{goto k
}
l:c= *_i32(a,uint32(l1)+4)
if c==0{goto b
}
if b==0{goto e
}
C= *_i32(a,uint32(b)+356)
if uint32(C)<=uint32(c){goto f
}
D= *_i32(a,uint32(b)+348)
if uint32(D)<=uint32(c){goto m
}
F= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(F){goto f
}
G= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=G
*_i32(a,uint32(b)+336)=c
b: *_i32(a,uint32(l1)+4)=0
goto c
d: *_i32(a,uint32(d)+20)=f
*_i32(a,uint32(d)+16)=i
Fn22913(m,l0,8621179,d+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto c
n:t= *_i32(a,uint32(e)+12)
if t==0{goto g
}
u= *_i32(a,uint32(l1)+12)
if u==0{goto g
}
i=8900931
goto d
h:b= *_i32(a,uint32(l0))
e=l2
o:o= *_i32(a,uint32(e))
g=0
p:h=int32(*_u8(a,uint32(g+o)))
j=int32(*_u8(a,uint32(g+f)))
if h==j{goto q
}
q=int32(*_u8(a,uint32(h)+uint32(_consts[110])))
r=int32(*_u8(a,uint32(j)+uint32(_consts[110])))
if q!=r{goto r
}
s:g=g+1
goto p
r:k= *_i32(a,uint32(e)+36)
if k!=0{e=k
goto o
}
goto i
q:if h!=0{goto s
}
p= *_i32(a,uint32(l1)+8)
if p==0{goto n
}
i=8901006
goto d
a:return
g:v=int32(*_u8(a,uint32(e)+19))
if v!=0{goto j
}
i=8736326
goto d
k:A=Fn23514(m,b,l,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l1)+12)=A
goto l
e:J= *(*int32)(unsafe.Add(a,_consts[105]))
if J!=0{goto t
}
u:S= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[S].(func(*base.Module,int32))(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
f:H= *_i32(a,uint32(b)+528)
if H==0{goto e
}
Fn22852(m,b,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
m:E= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=E
*_i32(a,uint32(b)+344)=c
goto b
t:K= *(*int32)(unsafe.Add(a,_consts[107]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[108]))
*(*int32)(unsafe.Add(a,_consts[108]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[109]))
*(*int32)(unsafe.Add(a,_consts[109]))=R-1
goto u
}
func Fn23666(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,s,t,u,v,w,e,x,f,y,z,A,g,B,C int32
var D,E,h,F,G,i,H,I,j,k,l,J,K,L,N,n int32
var O,P,o,p,Q,q,R,S,r,T,c int32
_,_,_,_,_,_=y,B,F,H,K,O
b=1
d= *_i32(a,uint32(l1)+4)
if d&b!=0{c=b
goto a
}
if d&2!=0{goto g
}
h:t=int32(*_u8(a,uint32(l1)))
switch t-43{case 0,1:goto i
case 2,3,8,9,115,129,132,134:c=b
goto a
default:case 6:goto j
case 7:goto k
case 10,11,12,13,14,15:goto l
case 125:goto m
}
d:c=0
a:return c
g:s=int32(*_u16(a,uint32(l0)+22))
if s!=0{c=b
goto a
}
goto h
l:o= *_i32(a,uint32(l1)+16)
p= *_i32(a,uint32(l1)+12)
Q=int32(*_u8(a,uint32(p)))
if Q!=168{goto e
}
q= *_i32(a,uint32(p)+44)
if q==0{goto e
}
R=int32(*_u8(a,uint32(q)+43))
if R==1{c=b
goto a
}
e:S=int32(*_u8(a,uint32(o)))
if S!=168{goto d
}
r= *_i32(a,uint32(o)+44)
if r==0{goto d
}
T=int32(*_u8(a,uint32(r)+43))
if T==1{c=b
goto a
}
goto d
j:i= *_i32(a,uint32(l1)+12)
if i!=0{goto n
}
f:j= *_i32(a,uint32(l1)+20)
k= *_i32(a,uint32(j)+8)
l= *_i32(a,uint32(j)+24)
if k==0{goto c
}
J=int32(*_u16(a,uint32(l0)+20))
if J!=0{goto c
}
K=Fn23462(m,l0,k)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N=int32(*_u16(a,uint32(l0)+20))
if N==0{goto c
}
n=0
*_u16(a,uint32(l0)+20)=uint16(n)
if l==n{goto c
}
O=Fn23462(m,l0,l)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c:return 1
k:if d&4096!=0{c=b
goto a
}
D= *_i32(a,uint32(l1)+20)
E= *_i32(a,uint32(D))
if E<=0{c=b
goto a
}
h= *_i32(a,uint32(l1)+12)
if h==0{c=b
goto a
}
F=Fn23462(m,l0,h)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
return 1
i:e= *_i32(a,uint32(l1)+12)
if e==0{c=b
goto a
}
x=int32(*_u16(a,uint32(l0)+20))
if x!=0{c=b
goto a
}
f= *_i32(a,uint32(l1)+16)
y=Fn23462(m,l0,e)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=int32(*_u16(a,uint32(l0)+20))
if A==0{c=b
goto a
}
g=0
*_u16(a,uint32(l0)+20)=uint16(g)
if f==g{c=b
goto a
}
B=Fn23462(m,l0,f)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
return 1
m:u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(l1)+28)
if u!=v{c=b
goto a
}
w=1
*_u16(a,uint32(l0)+20)=uint16(w)
return 2
b:return 0
n:H=Fn23462(m,l0,i)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
goto f
goto f
}
func Fn23971(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,f,o,p,z,A,B,C,D,b,h,k,E,F,q,G int32
var H,I,c,g,r,s,J,K,L,N,O,d,i,l,P,Q int32
var t,R,S,T,e,U,V,W,u,X,Y,j,Z,aa,v,w int32
var x,ab int32
var y,ac,ad int64
n=0
f= *_i32(a,uint32(l2))
o=int32(*_u16(a,uint32(f)+16))
p=514
if o&p!=p{goto d
}
z=int32(*_u8(a,uint32(f)+18))
if z!=1{goto d
}
A= *_i32(a,uint32(f)+8)
b=f
h=A
e:k=int32(*_u16(a,uint32(b)+16))
if k&2==0{goto f
}
E=int32(*_u8(a,uint32(b)+18))
if E!=1{goto f
}
F= *_i32(a,uint32(b)+12)
c=F
b:g= *_i32(a,uint32(l2)+4)
r=int32(*_u16(a,uint32(g)+16))
s=514
if r&s!=s{goto g
}
J=int32(*_u8(a,uint32(g)+18))
if J!=1{goto g
}
K= *_i32(a,uint32(g)+8)
d=g
i=K
h:l=int32(*_u16(a,uint32(d)+16))
if l&2==0{goto i
}
P=int32(*_u8(a,uint32(d)+18))
if P!=1{goto i
}
Q= *_i32(a,uint32(d)+12)
e=Q
c:if h!=0{goto k
}
l:Fn22991(m,l0,i,e,1,-1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return
d:if o&1!=0{b=f
h=n
goto e
}
B=Fn22866(m,f,1)
a=m.M
C=m.ExcPending
if C==0{D= *_i32(a,uint32(l2))
b=D
h=B
goto e
}
a:return
f:if k&16!=0{goto m
}
if k&1!=0{c=0
goto b
}
H=Fn22983(m,b,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=H
goto b
m:q= *_i32(a,uint32(b)+12)
if k&1024==0{c=q
goto b
}
G= *_i32(a,uint32(b))
c=G+q
goto b
g:if r&1!=0{d=g
i=n
goto h
}
L=Fn22866(m,g,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l2)+4)
d=O
i=L
goto h
i:if l&16!=0{goto n
}
if l&1!=0{e=0
goto c
}
S=Fn22983(m,d,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=S
goto c
n:t= *_i32(a,uint32(d)+12)
if l&1024==0{e=t
goto c
}
R= *_i32(a,uint32(d))
e=R+t
goto c
o:W= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(W)+8)
X=Fn22857(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto p
}
q:Fn22993(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return
k:U=int32(*_u8(a,uint32(h)))
if U!=0{goto o
}
goto l
r:ac= *_i64(a,uint32(u)+64)
*_i64(a,uint32(j)+8)=ac
ad= *_i64(a,uint32(u)+56)
*_i64(a,uint32(j))=ad
v=j+16
if c!=0{goto s
}
t:w=v+c
x=0
*_u8(a,uint32(w))=uint8(x)
if i==x{goto j
}
if e==0{goto j
}
base.MemoryCopy(m,w+1,i,e)
j:Fn22991(m,l0,j,base.I32_wrap_i64(y),0,15565)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
p:y=base.I64_extend_i32_s(c)+base.I64_extend_i32_s(e)+17
j=Fn22859(m,y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if j!=0{goto r
}
goto q
s:base.MemoryCopy(m,v,h,c)
goto t
}
func Fn24086(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,i,j,k,f,l,b,n,c,o,g,p,q,h,d,r int32
var s,t,u,v,w,y,x int32
e=int32(*_i8(a,uint32(l0)))
if 0<=e{*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)&255
return 1
}
i=255
j=e&i
k=int32(*_i8(a,uint32(l0)+1))
f=k&i
if 0<=k{*_i64(a,uint32(l1))=base.I64_extend_i32_u(j<<7&16256|f)
return 2
}
l=int32(*_i8(a,uint32(l0)+2))
b=(l&127|j<<14)&2080895
if 0<=l{*_i64(a,uint32(l1))=base.I64_extend_i32_u(b|f<<7&16256)
return 3
}
n=int32(*_i8(a,uint32(l0)+3))
c=(f<<14|n&127)&2080895
if 0<=n{*_i64(a,uint32(l1))=base.I64_extend_i32_u(c|b<<7)
return 4
}
o=int32(*_u8(a,uint32(l0)+4))
g=o|b<<14
p=base.I32_extend8_s(o)
if 0<=p{*_i64(a,uint32(l1))=base.I64_extend_i32_u(g|c<<7)|base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
return 5
}
q=int32(*_i8(a,uint32(l0)+5))
h=q&255|c<<14
d=c|b<<7
if 0<=q{*_i64(a,uint32(l1))=base.I64_extend_i32_u(h|g<<7&266354560)|base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
return 6
}
r=int32(*_i8(a,uint32(l0)+6))
s=r&255|g<<14
if 0<=r{t=7
*_i64(a,uint32(l1))=base.I64_extend_i32_u(s&-266354561|h<<(uint(t)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
return t
}
u=int32(*_i8(a,uint32(l0)+7))
v=u&255|h<<14
w=s&2080895
if 0<=u{*_i64(a,uint32(l1))=base.I64_extend_i32_u(v&-266354561|w<<7)|base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
return 8
}
y=int32(*_u8(a,uint32(l0)+8))
x=15
*_i64(a,uint32(l1))=base.I64_extend_i32_u(v<<8&532709120|(y|w<<(uint(x)%32)))|base.I64_extend_i32_u(int32(uint32(p)>>3)&x|d<<4)<<32
return 9
}
func Fn24095(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,a2,b,V,W,X,k,Y,B,a3,a4,i,l,C,c,q int32
var Z,r,a5,aa,ab,ac,ad,d,D,ae,af,ag,E,ah,n,ai int32
var s,aj,F,ak,al,G,t,am,an,ao,ap,aq,ar,a6,as,e int32
var a7,u,v,j,f,H,at,au,av,I,aw,o,ax,w,ay,J int32
var az,aA,K,x,aB,aC,aD,aE,aF,aG,a8,aH,g,aI,aJ,a9 int32
var ba,aK,L,bb,aL,N,aM,y,bc,z,bd,h,be,bf,bg,aN int32
var aO,aP,O,aQ,bh,aR,P,bi,bj,bk,A,aS,Q,aT,aU,aV int32
var bl,bm,R,S,T,aW,aX,bn,p int32
var aY,aZ,bo,bp,bq,a0,a1 int64
U=0
a2=m.G0
b=a2-16
m.G0=b
V= *_i32(a,uint32(l1)+12)
W= *_i32(a,uint32(V)+8)
X= *_i32(a,uint32(l1)+52)
if W<X{goto j
}
k=X
k:aY= *_i64(a,uint32(l1)+24)
Y=base.I32_wrap_i64(aY)
if k<=Y{y=U
goto d
}
B= *_i32(a,uint32(V))
a3= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(a3)+68)
i=Y
l=U
C=0
aZ=aY
l:c=i+B
q=int32(*_u8(a,uint32(c)))
Z=base.I32_extend8_s(q)
if base.B2i32(a4!=1)==0{goto m
}
if 0<=Z{u=q
v=1
goto e
}
ab=int32(*_i8(a,uint32(c)+1))
ac=ab&255
if 0<=ab{goto n
}
ad=int32(*_i8(a,uint32(c)+2))
if 0<=ad{goto o
}
d=b+8
D=int32(*_i8(a,uint32(c)))
if 0<=D{goto p
}
ae=255
af=D&ae
ag=int32(*_i8(a,uint32(c)+1))
E=ag&ae
if 0<=ag{goto q
}
ah=int32(*_i8(a,uint32(c)+2))
n=(ah&127|af<<14)&2080895
if 0<=ah{goto r
}
ai=int32(*_i8(a,uint32(c)+3))
s=(E<<14|ai&127)&2080895
if 0<=ai{goto s
}
aj=int32(*_u8(a,uint32(c)+4))
F=aj|n<<14
ak=base.I32_extend8_s(aj)
if 0<=ak{goto t
}
al=int32(*_i8(a,uint32(c)+5))
G=al&255|s<<14
t=s|n<<7
if 0<=al{goto u
}
am=int32(*_i8(a,uint32(c)+6))
an=am&255|F<<14
if 0<=am{goto v
}
ap=int32(*_i8(a,uint32(c)+7))
aq=ap&255|G<<14
ar=an&2080895
if 0<=ap{goto w
}
a6=int32(*_u8(a,uint32(c)+8))
as=15
*_i64(a,uint32(d))=base.I64_extend_i32_u(aq<<8&532709120|(a6|ar<<(uint(as)%32)))|base.I64_extend_i32_u(int32(uint32(ak)>>3)&as|t<<4)<<32
e=9
a:a7= *_i32(a,uint32(b)+8)
u=a7&2147483647
v=e
e:j=i+v+int32(uint32(u)>>1)
f:if k<=j{y=l
goto d
}
f=j+B
H=int32(*_i8(a,uint32(f)))
if 0<=H{goto x
}
at=255
au=H&at
av=int32(*_i8(a,uint32(f)+1))
I=av&at
if 0<=av{goto y
}
aw=int32(*_i8(a,uint32(f)+2))
o=(aw&127|au<<14)&2080895
if 0<=aw{goto z
}
ax=int32(*_i8(a,uint32(f)+3))
w=(I<<14|ax&127)&2080895
if 0<=ax{goto A
}
ay=int32(*_u8(a,uint32(f)+4))
J=ay|o<<14
az=base.I32_extend8_s(ay)
if 0<=az{goto B
}
aA=int32(*_i8(a,uint32(f)+5))
K=aA&255|w<<14
x=w|o<<7
if 0<=aA{goto C
}
aB=int32(*_i8(a,uint32(f)+6))
aC=aB&255|J<<14
if 0<=aB{goto D
}
aE=int32(*_i8(a,uint32(f)+7))
aF=aE&255|K<<14
aG=aC&2080895
if 0<=aE{goto E
}
a8=int32(*_u8(a,uint32(f)+8))
aH=15
*_i64(a,uint32(b))=base.I64_extend_i32_u(aF<<8&532709120|(a8|aG<<(uint(aH)%32)))|base.I64_extend_i32_u(int32(uint32(az)>>3)&aH|x<<4)<<32
g=9
b:bo= *_i64(a,uint32(l1)+88)
bp= *_i64(a,uint32(b))
*_i64(a,uint32(l1)+88)=bo+bp
aI= *_i32(a,uint32(l1)+64)
aJ= *_i32(a,uint32(l1)+60)
if l<aJ{goto F
}
a9=Fn22857(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto g
}
if a9==0{goto G
}
H: *_i32(a,uint32(l0)+44)=7
y=l
d: *_i32(a,uint32(l1)+56)=y
bc=m.G0
z=bc-16
m.G0=z
bd= *_i32(a,uint32(l0)+44)
if bd==0{goto I
}
J:m.G0=z+16
m.G0=b+16
return
j:k=W
goto k
K:y=aM
goto d
m:if Z!=0{j=i
goto f
}
r=i+1
if k<=r{goto L
}
a5=int32(*_u8(a,uint32(r+B)))
if a5!=0{goto M
}
aa=i+2
N:j=aa
goto f
L:j=r
goto f
M:aa=r
goto N
n:u=q<<7&16256|ac
v=2
goto e
o:u=ac<<7&16256|q<<14&2080768|ad
v=3
goto e
p: *_i64(a,uint32(d))=base.I64_extend_i32_u(D)&255
e=1
goto a
q: *_i64(a,uint32(d))=base.I64_extend_i32_u(af<<7&16256|E)
e=2
goto a
r: *_i64(a,uint32(d))=base.I64_extend_i32_u(n|E<<7&16256)
e=3
goto a
s: *_i64(a,uint32(d))=base.I64_extend_i32_u(s|n<<7)
e=4
goto a
t: *_i64(a,uint32(d))=base.I64_extend_i32_u(F|s<<7)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
e=5
goto a
u: *_i64(a,uint32(d))=base.I64_extend_i32_u(G|F<<7&266354560)|base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
e=6
goto a
v:ao=7
*_i64(a,uint32(d))=base.I64_extend_i32_u(an&-266354561|G<<(uint(ao)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
e=ao
goto a
w: *_i64(a,uint32(d))=base.I64_extend_i32_u(aq&-266354561|ar<<7)|base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
e=8
goto a
x: *_i64(a,uint32(b))=base.I64_extend_i32_u(H)&255
g=1
goto b
y: *_i64(a,uint32(b))=base.I64_extend_i32_u(au<<7&16256|I)
g=2
goto b
z: *_i64(a,uint32(b))=base.I64_extend_i32_u(o|I<<7&16256)
g=3
goto b
A: *_i64(a,uint32(b))=base.I64_extend_i32_u(w|o<<7)
g=4
goto b
B: *_i64(a,uint32(b))=base.I64_extend_i32_u(J|w<<7)|base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
g=5
goto b
C: *_i64(a,uint32(b))=base.I64_extend_i32_u(K|J<<7&266354560)|base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
g=6
goto b
D:aD=7
*_i64(a,uint32(b))=base.I64_extend_i32_u(aC&-266354561|K<<(uint(aD)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(x)>>11))<<32
g=aD
goto b
E: *_i64(a,uint32(b))=base.I64_extend_i32_u(aF&-266354561|aG<<7)|base.I64_extend_i32_u(int32(uint32(x)>>4))<<32
g=8
goto b
F:aL=aI
a0=aZ
O:N=j+g
a1=base.I64_extend_i32_s(N)
*_i64(a,uint32(l1)+24)=a1
*_u32(a,uint32(aL+C))=uint32(a0)
*_i64(a,uint32(b))=0
aM=l+1
if N<k{i=N
l=aM
C=C+4
aZ=a1
goto l
}
goto K
P: *_i32(a,uint32(l1)+60)=aK
*_i32(a,uint32(l1)+64)=L
bq= *_i64(a,uint32(l1)+24)
aL=L
a0=bq
goto O
g:return
G:aK=aJ+8
L=Fn22861(m,aI,base.I64_extend_i32_s(aK)<<2)
a=m.M
bb=m.ExcPending
if bb!=0{goto g
}
if L!=0{goto P
}
goto H
I:h= *_i32(a,uint32(l1)+24)
be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+68)
if bf==1{goto Q
}
bj= *_i32(a,uint32(l1)+12)
bk= *_i32(a,uint32(bj))
A=bk+h
aS=int32(*_i8(a,uint32(A)))
Q=aS&255
if 0<=aS{goto R
}
aT=int32(*_i8(a,uint32(A)+1))
aU=aT&255
if 0<=aT{goto S
}
aV=int32(*_i8(a,uint32(A)+2))
if 0<=aV{goto T
}
bl=Fn24086(m,A,z+8)
a=m.M
bm= *_i32(a,uint32(z)+8)
R=bl
S=bm&2147483647
h:T=S
aW=R+h
U:aX=1
*_i32(a,uint32(l1)+96)=int32(uint32(T)>>(uint(aX)%32))
bn=T&aX
*_u8(a,uint32(l1)+100)=uint8(bn)
p=aW
c: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(p)
goto J
Q:bg=0
*_u8(a,uint32(l1)+100)=uint8(bg)
*_i32(a,uint32(l1)+96)=1
aN= *_i32(a,uint32(l1)+52)
aO= *_i32(a,uint32(l1)+12)
aP= *_i32(a,uint32(aO)+8)
if aN<aP{goto V
}
O=aP
W:if O<=h{goto X
}
aQ= *_i32(a,uint32(aO))
bh=int32(*_u8(a,uint32(aQ+h)))
if bh!=0{goto Y
}
aR=1
*_u8(a,uint32(l1)+100)=uint8(aR)
P=h+aR
if O<=P{goto i
}
bi=int32(*_u8(a,uint32(P+aQ)))
if bi!=0{goto i
}
*_i32(a,uint32(l1)+96)=1
p=h+2
goto c
V:O=aN
goto W
X:p=h
goto c
Y:p=h
goto c
i: *_i32(a,uint32(l1)+96)=0
p=P
goto c
R:T=Q
aW=h+1
goto U
S:R=2
S=Q<<7&16256|aU
goto h
T:R=3
S=aU<<7&16256|Q<<14&2080768|aV
goto h
}
func Fn24139(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,x,c,e,d,i,q,j,y,r,z,A,B,k,C,D int32
var s,t,E,F,G,H,I,J,K,b,L,N,O,P,l,Q int32
var g,n,R,u,S,T,U int32
var f,V,W,h,X,o,Y,v,w int64
p=0
x=m.G0
c=x-16
m.G0=c
*_i32(a,uint32(c)+12)=p
*_i64(a,uint32(c))=0
if l3==p{goto b
}
e=l4-1
*_i32(a,uint32(l1)+8)=e
d= *_i32(a,uint32(l1))
i= *_i32(a,uint32(d)+24)
*_i32(a,uint32(l1)+4)=i
if e==0{goto b
}
q=e+i
j= *_i32(a,uint32(d)+28)
if uint32(q)<=uint32(j){goto g
}
if j!=0{goto h
}
r=64
i:f=base.I64_extend_i32_s(r)
j:if uint64(f)<uint64(base.I64_extend_i32_u(q)){f=f<<1
goto j
}
z= *_i32(a,uint32(d)+20)
A=Fn22857(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A!=0{goto c
}
k=Fn22861(m,z,f)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k==0{goto c
}
*_i32(a,uint32(d)+20)=k
*_u32(a,uint32(d)+28)=uint32(f)
D= *_i32(a,uint32(d)+24)
s=D
t=k
k:if e!=0{goto l
}
m:E= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=E+e
b:F= *_i32(a,uint32(l2)+8)
G= *_i32(a,uint32(l2)+12)
H=Fn24092(m,F,G,c+12,c)
a=m.M
if H==0{goto d
}
n:m.G0=c+16
return
c: *_i32(a,uint32(l0)+44)=7
goto b
g:y= *_i32(a,uint32(d)+20)
s=i
t=y
goto k
h:r=j
goto i
a:return
l:base.MemoryCopy(m,s+t,l3+1,e)
goto m
d:I= *_i32(a,uint32(l0)+44)
if I!=0{goto e
}
V= *_i64(a,uint32(l2))
J= *_i32(a,uint32(l1)+8)
K= *_i32(a,uint32(l1)+4)
W= *_i64(a,uint32(c))
b= *_i32(a,uint32(l1))
h= *_i64(a,uint32(b)+8)
X= *_i64(a,uint32(b))
if h!=X{goto o
}
N= *_i32(a,uint32(b)+16)
O=Fn22857(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto f
}
if h==0{goto p
}
o=h<<1
q:l=Fn22861(m,N,o*24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if l==0{goto f
}
*_i64(a,uint32(b))=o
*_i32(a,uint32(b)+16)=l
Y= *_i64(a,uint32(b)+8)
g=l
v=Y
r:n=24
*_i64(a,uint32(g+base.I32_wrap_i64(v)*n))=V
R= *_i32(a,uint32(b)+8)
*_i64(a,uint32(g+R*n)+8)=W
w= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=w+1
u=g+base.I32_wrap_i64(w)*n
*_i32(a,uint32(u)+20)=J
*_i32(a,uint32(u)+16)=K
e:S= *_i32(a,uint32(l2)+8)
T= *_i32(a,uint32(l2)+12)
U=Fn24092(m,S,T,c+12,c)
a=m.M
if U==0{goto d
}
goto n
f: *_i32(a,uint32(l0)+44)=7
goto e
o:L= *_i32(a,uint32(b)+16)
g=L
v=h
goto r
p:o=64
goto q
}
func Fn24301(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,e,k,l,f,A,n,B,C,o,D,p,E,q,r,F int32
var g,G,s,H,I,c,J,K,L,N,d,O,P,t,Q,R int32
var S,T,U,V,u,W,X,Y,Z,aa,v,ab,ac,ad,ae,af int32
var ag,w,ah,b int32
var ai,h,aj,i,x,y,j int64
z=m.G0
e=z-16
m.G0=e
if 1<uint32(l1){b=43
goto a
}
k= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(k+l1<<2)+192)
if l!=0{goto g
}
h:B=1
*_u8(a,uint32(l2))=uint8(B)
i:b=0
a:m.G0=e+16
return b
j:C=0
*_u8(a,uint32(l2))=uint8(C)
o=k+l1<<4+224
ai= *_i64(a,uint32(o))
if ai<=0{goto k
}
p=1
l:if p==0{goto m
}
q= *_i32(a,uint32(l0)+16)
h=0
r=q+l1<<4+224
aj= *_i64(a,uint32(r))
if aj==h{j=h
goto d
}
i= *_i64(a,uint32(q)+256)
if i<=0{j=h
goto d
}
F=Fn24802(m,l0)
a=m.M
x=Fn25426(m,F,r)
a=m.M
if x==i{goto n
}
y=i-x
o:j=y
d:if 0<=j{goto e
}
g=28
G=int32(*_u8(a,uint32(l0)+1075))
if G&64==0{b=g
goto a
}
s= *_i32(a,uint32(l0)+2064)
if s!=0{goto p
}
q:Fn24489(m,l0,8453357,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
b=g
goto a
g:f=l
r:A=int32(*_u8(a,uint32(f)+17))
if A&3==1{goto j
}
n= *_i32(a,uint32(f)+4)
if n!=0{f=n
goto r
}
goto h
e:c=f
s:J=int32(*_u8(a,uint32(c)+17))
if J&2==0{goto t
}
u:w= *_i32(a,uint32(c)+4)
if w!=0{c=w
goto s
}
ah=1
*_u8(a,uint32(l2))=uint8(ah)
goto i
k:D= *_i32(a,uint32(o)+8)
p=base.B2i32(0<D)
goto l
m:Fn24397(m,l0,l1)
a=m.M
E=m.ExcPending
if E==0{goto e
}
b:return 0
n:y= -1
goto o
p:H= *_i32(a,uint32(s)+4)
if H<=0{b=g
goto a
}
goto q
t:K=0
*_u8(a,uint32(e)+15)=uint8(K)
L= *_i32(a,uint32(c))
N= *_i32(a,uint32(L)+20)
d=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,c,l0,e+15)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if d!=0{goto v
}
U=int32(*_u8(a,uint32(e)+15))
if U==0{goto w
}
if l0==0{goto c
}
aa=int32(*_u8(a,uint32(l0)+1075))
if aa&64==0{goto c
}
v= *_i32(a,uint32(l0)+2064)
if v!=0{goto x
}
f:ac= *_i32(a,uint32(c))
ad= *_i32(a,uint32(ac)+8)
if ad<=0{goto c
}
Fn24491(m,l0,c,8408852,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
c:af=int32(*_u8(a,uint32(c)+17))
ag=af|2
*_u8(a,uint32(c)+17)=uint8(ag)
goto u
v:if l0==0{b=d
goto a
}
P=int32(*_u8(a,uint32(l0)+1075))
if P&64==0{b=d
goto a
}
t= *_i32(a,uint32(l0)+2064)
if t!=0{goto y
}
z:R= *_i32(a,uint32(c))
S= *_i32(a,uint32(R)+8)
if S<=0{b=d
goto a
}
*_i32(a,uint32(e))=d
Fn24491(m,l0,c,9099852,e)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
b=d
goto a
y:Q= *_i32(a,uint32(t)+4)
if Q<=0{b=d
goto a
}
goto z
w:if l0==0{b=d
goto a
}
V=int32(*_u8(a,uint32(l0)+1075))
if V&64==0{b=d
goto a
}
u= *_i32(a,uint32(l0)+2064)
if u!=0{goto A
}
B:X= *_i32(a,uint32(c))
Y= *_i32(a,uint32(X)+8)
if Y<=0{b=d
goto a
}
Fn24491(m,l0,c,8505395,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
b=d
goto a
A:W= *_i32(a,uint32(u)+4)
if W<=0{b=d
goto a
}
goto B
x:ab= *_i32(a,uint32(v)+4)
if ab<=0{goto c
}
goto f
goto f
}
func Fn24424(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,h,l,H,r,s,b,n,I,J,K,t,L,u,N,v int32
var O,w,x,y,P,e,Q,z,i,A,R,S,T,U,d,c int32
var B,j,o,C,V,D,W,X,Y,E,g,Z,F,aa,ab,ac int32
var ad,f,ae,af,p,ag,ah,k int32
var q int64
G=m.G0
h=G-16
m.G0=h
l= *_i32(a,uint32(l0)+40)
if l==0{goto d
}
H=int32(*_u8(a,uint32(l)+4))
if H&32==0{goto d
}
b=l+56
e:n= *_i32(a,uint32(b)+64)
if n==0{goto f
}
I=int32(*_u8(a,uint32(n)+4))
if I&32==0{goto f
}
Fn24446(m,n,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f:K=int32(*_u8(a,uint32(b)+68))
t=1
L=K|t
*_u8(a,uint32(b)+68)=uint8(L)
u= *_i32(a,uint32(l1)+100)
N=Fn37997(m,u)
a=m.M
v=Fn24535(m,b,u,N+t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if v!=0{d=v
goto g
}
w=27
x= *_i32(a,uint32(l1)+100)
y=Fn37997(m,x)
a=m.M
P= *(*int32)(unsafe.Add(a,_consts[111]))
e=m.T0[P].(func(*base.Module,int32,int32)int32)(m,1,y+24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if e==0{f=w
goto b
}
z=0
*_i32(a,uint32(e)+8)=z
*_i32(a,uint32(e)+12)=z
*_i64(a,uint32(e))=0
i=y+1
*_i32(a,uint32(e)+16)=i
A=e+20
if i!=0{goto j
}
k:R=Fn24533(m,b,A,i,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{d=e
goto g
}
T= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[T].(func(*base.Module,int32))(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
f=w
b:ae=int32(*_u8(a,uint32(b)+68))
af=ae&254
*_u8(a,uint32(b)+68)=uint8(af)
p= *_i32(a,uint32(b)+64)
if p==0{k=f
goto c
}
ag=int32(*_u8(a,uint32(p)+4))
if ag&32==0{k=f
goto c
}
Fn24448(m,p,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
k=f
c:m.G0=h+16
return k
l:k=2
goto c
d:r= *_i32(a,uint32(l0)+44)
if r!=0{goto m
}
s= *_i32(a,uint32(l0)+20)
if s==0{goto l
}
b=s+368
goto e
m:b=r+368
goto e
a:return 0
g:c=l1+68
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=d
B= *_i32(a,uint32(d)+12)
if B==0{goto n
}
j= *_i32(a,uint32(d)+4)
o=j+12
if j!=0{goto o
}
C=d
p:V= *_i32(a,uint32(C))
*_i32(a,uint32(c)+8)=j
*_i32(a,uint32(c)+12)=V
if j!=0{goto q
}
W= *_i32(a,uint32(d))
*_i32(a,uint32(W)+8)=c
*_i32(a,uint32(d))=c
h: *_i32(a,uint32(d)+12)=B+1
X= *_i32(a,uint32(l1)+440)
*_i32(a,uint32(l1)+440)=X|8388608
q= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1))=q
*_i64(a,uint32(b)+32)=q+1
Y= *_i32(a,uint32(b)+24)
E=Y+1
*_i32(a,uint32(b)+24)=E
g=0
Z=int32(*_u8(a,uint32(l0)+1075))
if Z&64==g{f=g
goto b
}
F= *_i32(a,uint32(l0)+2064)
if F!=0{goto r
}
ac= *(*int32)(unsafe.Add(a,_consts[113]))
if ac<=0{f=g
goto b
}
s: *_i32(a,uint32(h)+8)=E
*_i64(a,uint32(h))=q
Fn24494(m,l0,8557704,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=g
goto b
j:base.MemoryCopy(m,A,x,i)
goto k
n: *_i64(a,uint32(c)+8)=0
*_i32(a,uint32(d))=c
*_i32(a,uint32(d)+4)=c
goto h
o:C=o
goto p
i: *_i32(a,uint32(o))=c
goto h
t: *_i32(a,uint32(d)+4)=c
goto i
q:D= *_i32(a,uint32(o))
if D==0{goto t
}
*_i32(a,uint32(D)+8)=c
goto i
r:aa= *_i32(a,uint32(F)+4)
if aa<=0{f=g
goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[113]))
if 0<ab{goto s
}
f=g
goto b
}
func Fn24685(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,x,e,o,y,z,d,A,B,C,D,p,E,k,F,G int32
var b,H,I,q,J,K,r,g,s,L,h,N,t,O,u,i int32
var l,n,P,Q,R,S,T,U,V,v,W,X,Y,w,c int32
var j,Z int64
f=0
x=m.G0
e=x-144
m.G0=e
if l0==f{goto e
}
o= *_i32(a,uint32(l0)+28)
if o!=0{goto f
}
g:j=0
*_i64(a,uint32(l0)+24)=j
*_i64(a,uint32(l0)+16)=j
d=0
*_i32(a,uint32(l0)+100)=d
*_i64(a,uint32(l0)+92)=j
*_i64(a,uint32(l0)+64)=j
*_i32(a,uint32(l0)+36)=d
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+360)=1
*_i32(a,uint32(l0)+72)=d
A= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=A& -5
*_i32(a,uint32(l0)+32)=l0
if l1==d{c=d
goto b
}
B=Fn14104(m,l1,e)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{c=26
goto b
}
D= *(*int32)(unsafe.Add(a,_consts[114]))
p=m.T0[D].(func(*base.Module,int32)int32)(m,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+16)=p
k=27
if p==0{c=k
goto b
}
*_i64(a,uint32(l0)+64)= -1
F= *_i32(a,uint32(e)+24)
if F&61440==32768{goto h
}
i: *_i32(a,uint32(l0)+28)=16268
*_i32(a,uint32(l0)+20)=16269
*_i32(a,uint32(l0)+8)=2
G= *(*int32)(unsafe.Add(a,_consts[114]))
b=m.T0[G].(func(*base.Module,int32)int32)(m,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if b==0{c=k
goto b
}
I= *(*int32)(unsafe.Add(a,_consts[114]))
q=9510092
if b==0{l=q
goto d
}
J=int32(*_u8(a,uint32(b)))
if J==0{l=q
goto d
}
K=Fn37997(m,b)
a=m.M
r=K-1
if r==0{i=f
goto c
}
g=r
j:s=b+g
L=int32(*_u8(a,uint32(s)))
if L!=47{goto k
}
O=0
*_u8(a,uint32(s))=uint8(O)
u=g-1
if u!=0{g=u
goto j
}
i=f
c:l=b+i
d:n=m.T0[I].(func(*base.Module,int32)int32)(m,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[Q].(func(*base.Module,int32))(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if n==0{c=k
goto b
}
S= *_i32(a,uint32(l0)+52)
T= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[T].(func(*base.Module,int32))(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+52)=0
V= *(*int32)(unsafe.Add(a,_consts[114]))
v=m.T0[V].(func(*base.Module,int32)int32)(m,n)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+52)=v
X= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[X].(func(*base.Module,int32))(m,n)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if v!=0{goto l
}
w=27
m:c=w
b:m.G0=e+144
return c
e:c=43
goto b
f:y= *_i32(a,uint32(l0)+32)
m.T0[o].(func(*base.Module,int32))(m,y)
a=m.M
z=m.ExcPending
if z==0{goto g
}
a:return 0
h:Z= *_i64(a,uint32(e)+48)
*_i64(a,uint32(l0)+64)=Z
*_i32(a,uint32(l0)+24)=16267
goto i
k:h=g
n:N=int32(*_u8(a,uint32(b+h-1)))
if N==47{goto o
}
t=h-1
if t!=0{h=t
goto n
}
i=f
goto c
o:i=h
goto c
l:w=0
goto m
}
func Fn27448(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var s,N,O,h,t,i,j,u,v,c,k,l,P,w,Q,x int32
var y,z,A,B,e,n,f,d,o,C,b,D,R,p,E,F int32
var g,S,G,q,H,r,T,I,U,J,K,V int32
var L,W,X int64
s=0
N=int32(*_i16(a,uint32(l2)))
O=int32(*_i16(a,uint32(l2)+2))
h=l1<<2
t=base.B2i32(h==s)
if t==s{goto b
}
c:if t==0{goto d
}
e:i=1
j=i<<(uint(l13)%32)>>(uint(i)%32)
u=(j+O)>>(uint(l13)%32)
v=(N+j)>>(uint(l13)%32)
c=l1
k=l1<<(uint(i)%32)+l10-2
f:if c<=0{goto a
}
l=int32(*_i16(a,uint32(k)))
if l11!=0{goto g
}
w=32
h:Q= *_i32(a,uint32(l0+l<<2))
x=w*Q
if l!=0{goto i
}
y=v
j:z=y<<5
if z<=x{goto a
}
if 0-z<x{c=c-1
k=k-2
goto f
}
a:A=0
if A<c{goto k
}
B=A
l:e=0
n=l10
f= -1
m:if e!=B{goto n
}
V=f+1
*_u16(a,uint32(l9))=uint16(V)
return
b:base.MemoryFill(m,l6,int32(0),h)
goto c
d:base.MemoryFill(m,l7,int32(0),h)
goto e
g:P=int32(*_u8(a,uint32(l+l11)))
w=P
goto h
i:y=u
goto j
k:B=c
goto l
n:d=int32(*_i16(a,uint32(n)))
o=d<<2
C= *_i32(a,uint32(l0+o))
b=C>>31
D=C^b-b
if l11!=0{goto o
}
p=32
p:if d!=0{goto q
}
E=v
r:if E<<5<=D*(p&255){goto s
}
K=f
t:e=e+1
n=n+2
f=K
goto m
o:R=int32(*_u8(a,uint32(l11+d)))
p=R
goto p
q:E=u
goto r
s:F= -32768
g=base.B2i32(d!=0)<<1
S=int32(*_i16(a,uint32(l3+g)))
G=(j+S)>>(uint(l13)%32)+D
if G<=F{goto u
}
q=G
v:if 32767<=q{goto w
}
H=q
x:L=base.I64_extend_i32_s(H)*(base.I64_extend_i32_u(p)&255)
W=int64(*_i16(a,uint32(l4+g)))
X=int64(*_i16(a,uint32(l5+g)))
r=base.I32_wrap_i64((L*W>>16+L)*X>>(uint(base.I64_extend_i32_u(21-l13))%64))
*_i32(a,uint32(l6+o))=b^r-b
if l12!=0{goto y
}
I=32
z:U=int32(*_i16(a,uint32(l8+g)))
*_i32(a,uint32(l7+o))=(I*U+16)>>5*r>>(uint(l13)%32)^b-b
if r!=0{goto A
}
J=f
B:K=J
goto t
u:q=F
goto v
w:H=32767
goto x
y:T=int32(*_u8(a,uint32(l12+d)))
I=T
goto z
A:J=e
goto B
}
func Fn28557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var f,q,g,b,r,ad,h,i,aD,ae,c,aE,j,s,t,af int32
var ag,ah,d,u,v,ai,aj,ak,w,aF,k,x,y,al,am,an int32
var e,z,A,ao,ap,aq,aG,ar,as,at,B,au,C,l,D,E int32
var F,G,H,av,aw,I,ax,J,n,K,L,N,O,P,ay,Q int32
var az,R,aA,S,o,T,U,V,W,X,aB,Y,p,Z,aC int32
var aH,aI,aa,aJ,aK,ab,aL,aM,ac,aN,aO,aP,aQ float64
f=0
q=m.G0
g=q+ -64
m.G0=g
b= *_i32(a,uint32(l0)+12)
if f<b{r=b
}else{r=f
}
ad=1
h=l2-ad
i=l3-ad
aD= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(l0)+4)
c=b*b
aE= *_i32(a,uint32(l0)+24)
if aE!=0{j=f
s=l8
for{if j==r{break
}
t=l6+j
if t<i{af=t
}else{af=i
}
ag=0
if ag<=t{ah=af
}else{ah=ag
}
d=l5
u=b
v=s
for{if u!=0{if d<h{ai=d
}else{ai=h
}
aj=0
if aj<=d{ak=ai
}else{ak=aj
}
w=1
aF=int32(*_u16(a,uint32(l1+ah*l4<<1+ak<<(uint(w)%32))))
aH= *_f64(a,uint32(l0)+16)
*_f64(a,uint32(v))=base.F64_div(base.F64_convert_i32_u(aF),aH)
d=d+w
u=u-w
v=v+8
continue
}
break
break
}
j=j+1
s=s+b<<3
continue
break
}
}else{k=f
x=l8
for{if k==r{break
}
y=l6+k
if y<i{al=y
}else{al=i
}
am=0
if am<=y{an=al
}else{an=am
}
e=l5
z=b
A=x
for{if z!=0{if e<h{ao=e
}else{ao=h
}
ap=0
if ap<=e{aq=ao
}else{aq=ap
}
aG=int32(*_u8(a,uint32(l1+an*l4+aq)))
aI= *_f64(a,uint32(l0)+16)
*_f64(a,uint32(A))=base.F64_div(base.F64_convert_i32_u(aG),aI)
ar=1
e=e+ar
z=z-ar
A=A+8
continue
}
break
break
}
k=k+1
x=x+b<<3
continue
break
}
}
as=0
if as<c{at=c
}else{at=as
}
B=l8
au=g
C=0
for{if base.B2i32(C==1)==0{l=au
D=0
E=ae
for{if base.B2i32(3==D)==0{F=E
G=at
aa=float64(0)
H=B
for{if G!=0{aJ= *_f64(a,uint32(H))
aK= *_f64(a,uint32(F))
F=F+24
G=G-1
aa=base.F64_add(base.F64_mul(aJ,aK),aa)
H=H+8
continue
}
break
break
}
*_f64(a,uint32(l))=aa
av=8
l=l+av
D=D+1
E=E+av
continue
}
break
break
}
B=B+c<<3
au=l
C=C+1
continue
}
break
break
}
aw=3
I=aD
ax=q+ -32
J=0
for{if base.B2i32(J==aw)==0{n=ax
K=0
L=g
for{if base.B2i32(1==K)==0{N=L
O=aw
ab=float64(0)
P=I
for{if O!=0{aL= *_f64(a,uint32(P))
aM= *_f64(a,uint32(N))
N=N+8
O=O-1
ab=base.F64_add(base.F64_mul(aL,aM),ab)
P=P+8
continue
}
break
break
}
*_f64(a,uint32(n))=ab
ay=8
n=n+ay
K=K+1
L=L+ay
continue
}
break
break
}
I=I+24
ax=n
J=J+1
continue
}
break
break
}
Q=0
if Q<c{az=c
}else{az=Q
}
R=ae
aA=l7
S=Q
for{if base.B2i32(S==az)==0{o=aA
T=0
U=q+ -32
for{if base.B2i32(1==T)==0{V=U
W=3
ac=float64(0)
X=R
for{if W!=0{aN= *_f64(a,uint32(X))
aO= *_f64(a,uint32(V))
V=V+8
W=W-1
ac=base.F64_add(base.F64_mul(aN,aO),ac)
X=X+8
continue
}
break
break
}
*_f64(a,uint32(o))=ac
aB=8
o=o+aB
T=T+1
U=U+aB
continue
}
break
break
}
R=R+24
aA=o
S=S+1
continue
}
break
break
}
Y=l7
p=l8
Z=c
for{if Z!=0{aP= *_f64(a,uint32(p))
aQ= *_f64(a,uint32(Y))
*_f64(a,uint32(p))=base.F64_sub(aP,aQ)
aC=8
Y=Y+aC
p=p+aC
Z=Z-1
continue
}
break
break
}
m.G0=g- -64
return
}
func Fn29484(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){b:=m.M
var i,j,k,l,n,g,h,o,p,q,r,s,d,c,t,O int32
var P,B,Q,C,R,D,S,E,T,F,U,G,e,f int32
var V,u,a,H,v,W,I,w,X,J,x,Y,K,y,Z,L float64
var z,N,A float64
i=l0
j=l1
k=l2
l=l3
n=l4
g=0
b:if g!=2{goto c
}
return
d:f=2048
i=i+f
j=j+f
k=k+f
l=l+f
n=n+f
g=g+1
goto b
c:h=0
o=n
p=l
q=k
r=j
s=i
e:if h==2{goto d
}
d=g*80+25558304+h*40
c= -1024
t=0
f:if c==0{e=1024
h=h+1
o=o+e
p=p+e
q=q+e
r=r+e
s=s+e
goto e
}
V= *(*float64)(unsafe.Add(b,uint32(d)))
switch l6-8{case 0:u=float64(0.25)
goto a
default:a=float64(-1)
case 2:goto g
case 4:goto h
}
i:H=base.F64_mul(a,base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(float64(1e-06),a),float64(-0.0004)),a),V))
if base.F64_gt(a,H)!=0{goto j
}
v=a
k:if base.F64_le(v,float64(2))!=0{goto l
}
P=Fn29508(m,v,l6,0,255)
b=m.M
B=P
m: *(*int32)(unsafe.Add(b,uint32(c+s+1024)))=B
W= *(*float64)(unsafe.Add(b,uint32(d)+8))
I=base.F64_mul(a,base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(float64(2.1e-06),a),float64(-0.00125)),a),W))
if base.F64_gt(a,I)!=0{goto n
}
w=a
o:if base.F64_le(w,float64(2))!=0{goto p
}
Q=Fn29508(m,w,l6,0,255)
b=m.M
C=Q
q: *(*int32)(unsafe.Add(b,uint32(c+r+1024)))=C
X= *(*float64)(unsafe.Add(b,uint32(d)+16))
J=base.F64_mul(a,base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(float64(1.5e-06),a),float64(-0.0009)),a),X))
if base.F64_gt(a,J)!=0{goto r
}
x=a
s:if base.F64_le(x,float64(2))!=0{goto t
}
R=Fn29508(m,x,l6,0,255)
b=m.M
D=R
u: *(*int32)(unsafe.Add(b,uint32(c+q+1024)))=D
Y= *(*float64)(unsafe.Add(b,uint32(d)+24))
K=base.F64_mul(a,base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(float64(2.1e-06),a),float64(-0.00125)),a),Y))
if base.F64_gt(a,K)!=0{goto v
}
y=a
w:if base.F64_le(y,float64(2))!=0{goto x
}
S=Fn29508(m,y,l6,0,255)
b=m.M
E=S
y: *(*int32)(unsafe.Add(b,uint32(c+p+1024)))=E
Z= *(*float64)(unsafe.Add(b,uint32(d)+32))
L=base.F64_mul(a,base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(float64(2.71e-06),a),float64(-0.00113)),a),Z))
if base.F64_gt(a,L)!=0{goto z
}
z=a
A:if base.F64_le(z,float64(2))!=0{goto B
}
T=Fn29508(m,z,l6,0,255)
b=m.M
F=T
C: *(*int32)(unsafe.Add(b,uint32(c+o+1024)))=F
N=base.F64_mul(a,base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(float64(2.71e-06),a),float64(-0.00113)),a),float64(0.7)))
if base.F64_gt(a,N)!=0{goto D
}
A=a
E:if base.F64_le(A,float64(2))!=0{goto F
}
U=Fn29508(m,A,l6,0,255)
b=m.M
G=U
G: *(*int32)(unsafe.Add(b,uint32(l5+c+1024)))=G
c=c+4
t=t+1
goto f
a:O=Fn27029(m,t,0,l6)
b=m.M
a=base.F64_mul(u,base.F64_convert_i32_s(O))
goto i
h:u=float64(0.015625)
goto a
g:u=float64(0.0625)
goto a
j:v=H
goto k
l:B=0
goto m
n:w=I
goto o
p:C=0
goto q
r:x=J
goto s
t:D=0
goto u
v:y=K
goto w
x:E=0
goto y
z:z=L
goto A
B:F=0
goto C
D:A=N
goto E
F:G=0
goto G
}
func Fn29837(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,g,c,P,h,i,d,a,j,k,l,p,q,r,Q,s int32
var R,t,S,u,T,v,w,x,y,z,n,A,B,C,e,D int32
var E,F,G,H,I,J,K,L,N,o,O int32
f= *(*int32)(unsafe.Add(b,uint32(l1)))
g= *(*int32)(unsafe.Add(b,uint32(f)+28))
c= *(*int32)(unsafe.Add(b,uint32(f)+44))
P= *(*int32)(unsafe.Add(b,uint32(l0)+8))
h=c*P
i=g+h
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
a= *(*int32)(unsafe.Add(b,uint32(l0)+12))
j= *(*int32)(unsafe.Add(b,uint32(l0)+104))
if j!=0{goto b
}
if g==0{goto a
}
if d<=0{goto a
}
z=d&7
if 8<=uint32(d){goto c
}
L=i
d:N=z
o=L
e:if a!=0{goto f
}
g:O=N-1
if O!=0{N=O
o=o+c
goto e
}
a:return 0
b:if d<=0{goto a
}
if d!=1{goto h
}
x=j
y=i
i:if a==0{goto a
}
base.MemoryCopy(m,y,x,a)
return 0
h:k=j
l=i
p=d&2147483646
j:q=0
r=base.B2i32(a==q)
if r==q{goto k
}
l:Q= *(*int32)(unsafe.Add(b,uint32(l0)))
s=k+Q
R= *(*int32)(unsafe.Add(b,uint32(f)+44))
t=l+R
if r==0{goto m
}
n:S= *(*int32)(unsafe.Add(b,uint32(f)+44))
u=t+S
T= *(*int32)(unsafe.Add(b,uint32(l0)))
v=s+T
w=p-2
if w!=0{k=v
l=u
p=w
goto j
}
if d&1==0{goto a
}
x=v
y=u
goto i
k:base.MemoryCopy(m,l,k,a)
goto l
m:base.MemoryCopy(m,t,s,a)
goto n
c:n=g
A=d&2147483640
o:B=n+h
C=0
e=base.B2i32(a==C)
if e==C{goto p
}
q:D=B+c
if e==0{goto r
}
s:E=D+c
if e==0{goto t
}
u:F=E+c
if e==0{goto v
}
w:G=F+c
if e==0{goto x
}
y:H=G+c
if e==0{goto z
}
A:I=H+c
if e==0{goto B
}
C:if e==0{goto D
}
E:J=n+c<<3
K=A-8
if K!=0{n=J
A=K
goto o
}
if z==0{goto a
}
L=J+h
goto d
p:base.MemoryFill(m,B,int32(255),a)
goto q
r:base.MemoryFill(m,D,int32(255),a)
goto s
t:base.MemoryFill(m,E,int32(255),a)
goto u
v:base.MemoryFill(m,F,int32(255),a)
goto w
x:base.MemoryFill(m,G,int32(255),a)
goto y
z:base.MemoryFill(m,H,int32(255),a)
goto A
B:base.MemoryFill(m,I,int32(255),a)
goto C
D:base.MemoryFill(m,I+c,int32(255),a)
goto E
f:base.MemoryFill(m,o,int32(255),a)
goto g
}
func Fn30380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,N,O,P,r,f,h,c,b,s,d,t,u,i,Q,v int32
var R,S,w,T,U,x,V,W,y,X,l,z,n,A,Y,B int32
var Z,C,aa,o,D,E,F,e,j,G,ab,g,ac,ad,p,ae int32
var af,ag,H,I,J,q,K,ah,ai,aj,L,ak int32
k=0
N= *_i32(a,uint32(l1)+28)
O= *_i32(a,uint32(l0)+332)
P= *_i32(a,uint32(O)+20)
if P!=0{goto c
}
r=3
d:f=N<<(uint(r)%32)
h= *_i32(a,uint32(l0)+236)
if h<=0{goto a
}
c= *_i32(a,uint32(l0)+28)
b=f<<1-c
if b<=0{goto a
}
s=h&3
if 4<=uint32(h){goto e
}
z=k
f:n=l2+z<<2
A=s
g:if b!=0{goto h
}
i:C=A-1
if C!=0{n=n+4
A=C
goto g
}
a:aa= *_i32(a,uint32(l1)+12)
if aa<=0{goto b
}
if f==0{goto b
}
o=0
j:D=o<<2
E= *_i32(a,uint32(l2+D))
F= *_i32(a,uint32(l3+D))
if f!=1{goto k
}
q=E
K=F
l:ah=int32(*_u8(a,uint32(q)))
ai=int32(*_u8(a,uint32(q)+1))
aj=int32(uint32(ah+ai)>>1)
*_u8(a,uint32(K))=uint8(aj)
m:L=o+1
ak= *_i32(a,uint32(l1)+12)
if L<ak{o=L
goto j
}
b:return
c:r=k
goto d
e:d=l2
t=k
n:u=0
i=base.B2i32(b==u)
if i==u{goto o
}
p:if i==0{goto q
}
r:if i==0{goto s
}
t:if i==0{goto u
}
v:l=t+4
if h&2147483644!=l{d=d+16
t=l
goto n
}
if s==0{goto a
}
z=l
goto f
o:Q= *_i32(a,uint32(d))
v=Q+c
R=int32(*_u8(a,uint32(v-1)))
base.MemoryFill(m,v,R,b)
goto p
q:S= *_i32(a,uint32(d+4))
w=S+c
T=int32(*_u8(a,uint32(w-1)))
base.MemoryFill(m,w,T,b)
goto r
s:U= *_i32(a,uint32(d+8))
x=U+c
V=int32(*_u8(a,uint32(x-1)))
base.MemoryFill(m,x,V,b)
goto t
u:W= *_i32(a,uint32(d+12))
y=W+c
X=int32(*_u8(a,uint32(y-1)))
base.MemoryFill(m,y,X,b)
goto v
h:Y= *_i32(a,uint32(n))
B=Y+c
Z=int32(*_u8(a,uint32(B-1)))
base.MemoryFill(m,B,Z,b)
goto i
k:e=E
j=F
G=f& -2
w:ab=int32(*_u8(a,uint32(e)))
g=1
ac=int32(*_u8(a,uint32(e+g)))
ad=int32(uint32(ab+ac)>>(uint(g)%32))
*_u8(a,uint32(j))=uint8(ad)
p=2
ae=int32(*_u8(a,uint32(e+p)))
af=int32(*_u8(a,uint32(e+3)))
ag=int32(uint32(ae+af+g)>>(uint(g)%32))
*_u8(a,uint32(j+g))=uint8(ag)
H=j+p
I=e+4
J=G-p
if J!=0{e=I
j=H
G=J
goto w
}
if f&1==0{goto m
}
q=I
K=H
goto l
}
func Fn30386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,V,W,X,s,e,t,u,g,h,v,w,i,x,Y,j int32
var c,k,y,z,A,B,C,D,E,F,b,G,l,H,I,J int32
var n,K,L,N,d,f,O,Z,o,aa,p,ab,P,ac,ad,ae int32
var Q,R,S,q,T,af,ag,ah,U int32
r=0
V= *_i32(a,uint32(l1)+28)
W= *_i32(a,uint32(l0)+332)
X= *_i32(a,uint32(W)+20)
if X!=0{goto c
}
s=3
d:e=V<<(uint(s)%32)
t= *_i32(a,uint32(l0)+236)
if t<=0{goto a
}
u=e<<1
g= *_i32(a,uint32(l0)+28)
h=u-g
if h<=0{goto a
}
v=h&7
w=g-u
i=r
e:x=2
Y= *_i32(a,uint32(l2+i<<(uint(x)%32)))
j=Y+g<<1
c=int32(*_u16(a,uint32(j-x)))
if v!=0{goto f
}
E=j
F=h
g:if base.B2i32(4294967288<uint32(w))==0{goto h
}
i:I=i+1
if I!=t{i=I
goto e
}
a:J= *_i32(a,uint32(l1)+12)
if J<=0{goto b
}
if e==0{goto b
}
n=0
j:K=n<<2
L= *_i32(a,uint32(l2+K))
N= *_i32(a,uint32(l3+K))
if e!=1{goto k
}
q=L
T=N
l:af=int32(*_i16(a,uint32(q)))
ag=int32(*_i16(a,uint32(q)+2))
ah=int32(uint32(af+ag)>>1)
*_u16(a,uint32(T))=uint16(ah)
m:U=n+1
if U!=J{n=U
goto j
}
b:return
c:s=r
goto d
f:k=j
y=w
z=v
n: *_u16(a,uint32(k))=uint16(c)
A=1
B=y+A
C=k+2
D=z-A
if D!=0{k=C
y=B
z=D
goto n
}
E=C
F=0-B
goto g
h:b=E
G=F+8
o: *_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
l=8
*_u16(a,uint32(b+l))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
H=G-l
if l<H{b=b+16
G=H
goto o
}
goto i
k:d=L
f=N
O=e& -2
p:Z=int32(*_i16(a,uint32(d)))
o=2
aa=int32(*_i16(a,uint32(d+o)))
p=1
ab=int32(uint32(Z+aa)>>(uint(p)%32))
*_u16(a,uint32(f))=uint16(ab)
P=4
ac=int32(*_i16(a,uint32(d+P)))
ad=int32(*_i16(a,uint32(d+6)))
ae=int32(uint32(ac+ad+p)>>(uint(p)%32))
*_u16(a,uint32(f+o))=uint16(ae)
Q=f+P
R=d+8
S=O-o
if S!=0{d=R
f=Q
O=S
goto p
}
if e&1==0{goto m
}
q=R
T=Q
goto l
}
func Fn30391(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,V,W,X,s,e,t,u,g,h,v,w,i,x,Y,j int32
var c,k,y,z,A,B,C,D,E,F,b,G,l,H,I,J int32
var n,K,L,N,d,f,O,Z,o,aa,p,ab,P,ac,ad,ae int32
var Q,R,S,q,T,af,ag,ah,U int32
r=0
V= *_i32(a,uint32(l1)+28)
W= *_i32(a,uint32(l0)+332)
X= *_i32(a,uint32(W)+20)
if X!=0{goto c
}
s=3
d:e=V<<(uint(s)%32)
t= *_i32(a,uint32(l0)+236)
if t<=0{goto a
}
u=e<<1
g= *_i32(a,uint32(l0)+28)
h=u-g
if h<=0{goto a
}
v=h&7
w=g-u
i=r
e:x=2
Y= *_i32(a,uint32(l2+i<<(uint(x)%32)))
j=Y+g<<1
c=int32(*_u16(a,uint32(j-x)))
if v!=0{goto f
}
E=j
F=h
g:if base.B2i32(4294967288<uint32(w))==0{goto h
}
i:I=i+1
if I!=t{i=I
goto e
}
a:J= *_i32(a,uint32(l1)+12)
if J<=0{goto b
}
if e==0{goto b
}
n=0
j:K=n<<2
L= *_i32(a,uint32(l2+K))
N= *_i32(a,uint32(l3+K))
if e!=1{goto k
}
q=L
T=N
l:af=int32(*_u16(a,uint32(q)))
ag=int32(*_u16(a,uint32(q)+2))
ah=int32(uint32(af+ag)>>1)
*_u16(a,uint32(T))=uint16(ah)
m:U=n+1
if U!=J{n=U
goto j
}
b:return
c:s=r
goto d
f:k=j
y=w
z=v
n: *_u16(a,uint32(k))=uint16(c)
A=1
B=y+A
C=k+2
D=z-A
if D!=0{k=C
y=B
z=D
goto n
}
E=C
F=0-B
goto g
h:b=E
G=F+8
o: *_u16(a,uint32(b))=uint16(c)
*_u16(a,uint32(b+14))=uint16(c)
*_u16(a,uint32(b+12))=uint16(c)
*_u16(a,uint32(b+10))=uint16(c)
l=8
*_u16(a,uint32(b+l))=uint16(c)
*_u16(a,uint32(b+6))=uint16(c)
*_u16(a,uint32(b+4))=uint16(c)
*_u16(a,uint32(b+2))=uint16(c)
H=G-l
if l<H{b=b+16
G=H
goto o
}
goto i
k:d=L
f=N
O=e& -2
p:Z=int32(*_u16(a,uint32(d)))
o=2
aa=int32(*_u16(a,uint32(d+o)))
p=1
ab=int32(uint32(Z+aa)>>(uint(p)%32))
*_u16(a,uint32(f))=uint16(ab)
P=4
ac=int32(*_u16(a,uint32(d+P)))
ad=int32(*_u16(a,uint32(d+6)))
ae=int32(uint32(ac+ad+p)>>(uint(p)%32))
*_u16(a,uint32(f+o))=uint16(ae)
Q=f+P
R=d+8
S=O-o
if S!=0{d=R
f=Q
O=S
goto p
}
if e&1==0{goto m
}
q=R
T=Q
goto l
}
func Fn30507(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,G,H,h,i,I,J,K,L,N,O,P,Q,b int32
var e,j,R,k,S,T,U,l,V,W,X,Y,n,o,p,c int32
var f,q,d,r,s,t,Z,u,aa,ab,v,ac,ad,ae,g,w int32
var x,y,af,ag,ah,z,ai,aj,A,ak,B,C,al int32
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+320)
H= *_i32(a,uint32(l0)+428)
e:h= *_i32(a,uint32(l0)+144)
i= *_i32(a,uint32(l0)+152)
if i<=h{goto f
}
g:K= *_i32(a,uint32(l0)+436)
L= *_i32(a,uint32(K))
N=m.T0[L].(func(*base.Module,int32)int32)(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!=0{goto e
}
C=0
h:al=m.G0
m.G0=al+32
return C
d:base.Wasm_trap_unreachable()
for{}
c:P= *_i32(a,uint32(l0)+36)
if 0<P{goto i
}
j:aj= *_i32(a,uint32(l0)+156)
A=aj+1
*_i32(a,uint32(l0)+156)=A
ak= *_i32(a,uint32(l0)+320)
if uint32(A)<uint32(ak){goto k
}
B=4
l:C=B
goto h
f:if h!=i{goto c
}
I= *_i32(a,uint32(l0)+148)
J= *_i32(a,uint32(l0)+156)
if uint32(J)<uint32(I){goto c
}
goto g
b:return 0
i:Q= *_i32(a,uint32(l0)+216)
b=Q
e=0
m:j=e<<2
R= *_i32(a,uint32(H+136+j))
k= *_i32(a,uint32(b)+12)
S= *_i32(a,uint32(l0)+156)
T= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(T)+28)
l=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,R,k*S,k,0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
W= *_i32(a,uint32(l0)+156)
if uint32(W)<uint32(G-1){goto n
}
Y= *_i32(a,uint32(b)+32)
n= *_i32(a,uint32(b)+12)
o=base.I32_rem_u_s(Y,n)
if o!=0{goto o
}
p=n
p:c=p
q:if c<=0{goto a
}
f=l1+j
q=0
if c!=1{goto r
}
w=q
s:x= *_i32(a,uint32(b)+28)
if x==0{goto a
}
y=w<<2
af= *_i32(a,uint32(f))
ag= *_i32(a,uint32(y+af))
ah= *_i32(a,uint32(y+l))
base.MemoryCopy(m,ag,ah,x)
a:z=e+1
ai= *_i32(a,uint32(l0)+36)
if z<ai{b=b+84
e=z
goto m
}
goto j
n:X= *_i32(a,uint32(b)+12)
c=X
goto q
o:p=o
goto p
r:d=4
r=q
t:s=d+l
t= *_i32(a,uint32(b)+28)
if t!=0{goto u
}
v:v= *_i32(a,uint32(b)+28)
if v!=0{goto w
}
x:g=r+2
if c&2147483646!=g{d=d+8
r=g
goto t
}
if c&1==0{goto a
}
w=g
goto s
u:Z= *_i32(a,uint32(f))
u=4
aa= *_i32(a,uint32(Z+d-u))
ab= *_i32(a,uint32(s-u))
base.MemoryCopy(m,aa,ab,t)
goto v
w:ac= *_i32(a,uint32(f))
ad= *_i32(a,uint32(ac+d))
ae= *_i32(a,uint32(s))
base.MemoryCopy(m,ad,ae,v)
goto x
k:B=3
goto l
}
func Fn30570(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,V,q,W,r,X,s,t,c,g,u,v,w,x,y,z int32
var b,h,k,l,A,Y,Z,d,B,aa,e,C,ab,n,ac,ad int32
var D,ae,E,F,af,G,ag,H,ah,I,ai,o,aj,ak,al,J int32
var K,L,N,O,f,P,Q,R,am,an,i,p,ao,S,T,ap int32
var aq,ar,U,as,at,au,av,aw int32
j=l2<<2
V= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(j+V))
W= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(W+j))
X= *_i32(a,uint32(l1))
s= *_i32(a,uint32(X+j))
t= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
u= *_i32(a,uint32(g)+52)
v= *_i32(a,uint32(g)+48)
w= *_i32(a,uint32(g)+44)
x= *_i32(a,uint32(g)+40)
y= *_i32(a,uint32(l0)+112)
z=int32(uint32(y)>>1)
if z!=0{b=t
h=s
k=q
l=r
A=z
for{Y=int32(*_i16(a,uint32(l)))
Z=int32(*_i16(a,uint32(k)))
d=2
B=Z<<(uint(d)%32)
aa= *_i32(a,uint32(x+B))
e=1
C=c+aa<<(uint(e)%32)
ab=int32(*_i16(a,uint32(h)))
n=ab<<(uint(e)%32)
ac=int32(*_u16(a,uint32(C+n)))
*_u16(a,uint32(b))=uint16(ac)
ad= *_i32(a,uint32(B+v))
D=Y<<(uint(d)%32)
ae= *_i32(a,uint32(u+D))
E=16
F=c+(ad+ae)>>(uint(E)%32)<<(uint(e)%32)
af=int32(*_u16(a,uint32(F+n)))
*_u16(a,uint32(b+d))=uint16(af)
G=4
ag= *_i32(a,uint32(D+w))
H=c+ag<<(uint(e)%32)
ah=int32(*_u16(a,uint32(H+n)))
*_u16(a,uint32(b+G))=uint16(ah)
I=4095
*_u16(a,uint32(b+6))=uint16(I)
ai=int32(*_i16(a,uint32(h+d)))
o=ai<<(uint(e)%32)
aj=int32(*_u16(a,uint32(C+o)))
*_u16(a,uint32(b+8))=uint16(aj)
ak=int32(*_u16(a,uint32(o+F)))
*_u16(a,uint32(b+10))=uint16(ak)
al=int32(*_u16(a,uint32(o+H)))
*_u16(a,uint32(b+12))=uint16(al)
*_u16(a,uint32(b+14))=uint16(I)
J=h+G
K=b+E
L=k+d
N=l+d
O=A-e
if O!=0{b=K
h=J
k=L
l=N
A=O
continue
}
break
break
}
f=K
P=J
Q=L
R=N
}else{f=t
P=s
Q=q
R=r
}
if y&1!=0{am=int32(*_i16(a,uint32(R)))
an=int32(*_i16(a,uint32(P)))
i=1
p=an<<(uint(i)%32)
ao=int32(*_i16(a,uint32(Q)))
S=2
T=ao<<(uint(S)%32)
ap= *_i32(a,uint32(x+T))
aq=int32(*_u16(a,uint32(p+(c+ap<<(uint(i)%32)))))
*_u16(a,uint32(f))=uint16(aq)
ar= *_i32(a,uint32(T+v))
U=am<<(uint(S)%32)
as= *_i32(a,uint32(u+U))
at=int32(*_u16(a,uint32(c+(ar+as)>>16<<(uint(i)%32)+p)))
*_u16(a,uint32(f)+2)=uint16(at)
au= *_i32(a,uint32(U+w))
av=int32(*_u16(a,uint32(c+au<<(uint(i)%32)+p)))
*_u16(a,uint32(f)+4)=uint16(av)
aw=4095
*_u16(a,uint32(f)+6)=uint16(aw)
}else{}
return
}
func Fn30572(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,V,q,W,r,X,s,t,c,g,u,v,w,x,y,z int32
var b,h,k,l,A,Y,B,Z,d,C,aa,e,D,ab,n,ac int32
var ad,E,ae,F,G,af,ag,H,ah,I,ai,o,aj,ak,al,J int32
var K,L,N,O,f,P,Q,R,am,an,i,p,ao,S,T,ap int32
var aq,ar,U,as,at,au,av,aw int32
j=l2<<2
V= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(j+V))
W= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(W+j))
X= *_i32(a,uint32(l1))
s= *_i32(a,uint32(X+j))
t= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
u= *_i32(a,uint32(g)+52)
v= *_i32(a,uint32(g)+48)
w= *_i32(a,uint32(g)+44)
x= *_i32(a,uint32(g)+40)
y= *_i32(a,uint32(l0)+112)
z=int32(uint32(y)>>1)
if z!=0{b=t
h=s
k=q
l=r
A=z
for{Y=int32(*_i16(a,uint32(l)))
B=4
Z=int32(*_i16(a,uint32(k)))
d=2
C=Z<<(uint(d)%32)
aa= *_i32(a,uint32(x+C))
e=1
D=c+aa<<(uint(e)%32)
ab=int32(*_i16(a,uint32(h)))
n=ab<<(uint(e)%32)
ac=int32(*_u16(a,uint32(D+n)))
*_u16(a,uint32(b+B))=uint16(ac)
ad= *_i32(a,uint32(C+v))
E=Y<<(uint(d)%32)
ae= *_i32(a,uint32(u+E))
F=16
G=c+(ad+ae)>>(uint(F)%32)<<(uint(e)%32)
af=int32(*_u16(a,uint32(G+n)))
*_u16(a,uint32(b+d))=uint16(af)
ag= *_i32(a,uint32(E+w))
H=c+ag<<(uint(e)%32)
ah=int32(*_u16(a,uint32(H+n)))
*_u16(a,uint32(b))=uint16(ah)
I=4095
*_u16(a,uint32(b+6))=uint16(I)
ai=int32(*_i16(a,uint32(h+d)))
o=ai<<(uint(e)%32)
aj=int32(*_u16(a,uint32(D+o)))
*_u16(a,uint32(b+12))=uint16(aj)
ak=int32(*_u16(a,uint32(o+G)))
*_u16(a,uint32(b+10))=uint16(ak)
al=int32(*_u16(a,uint32(o+H)))
*_u16(a,uint32(b+8))=uint16(al)
*_u16(a,uint32(b+14))=uint16(I)
J=h+B
K=b+F
L=k+d
N=l+d
O=A-e
if O!=0{b=K
h=J
k=L
l=N
A=O
continue
}
break
break
}
f=K
P=J
Q=L
R=N
}else{f=t
P=s
Q=q
R=r
}
if y&1!=0{am=int32(*_i16(a,uint32(R)))
an=int32(*_i16(a,uint32(P)))
i=1
p=an<<(uint(i)%32)
ao=int32(*_i16(a,uint32(Q)))
S=2
T=ao<<(uint(S)%32)
ap= *_i32(a,uint32(x+T))
aq=int32(*_u16(a,uint32(p+(c+ap<<(uint(i)%32)))))
*_u16(a,uint32(f)+4)=uint16(aq)
ar= *_i32(a,uint32(T+v))
U=am<<(uint(S)%32)
as= *_i32(a,uint32(u+U))
at=int32(*_u16(a,uint32(c+(ar+as)>>16<<(uint(i)%32)+p)))
*_u16(a,uint32(f)+2)=uint16(at)
au= *_i32(a,uint32(U+w))
av=int32(*_u16(a,uint32(c+au<<(uint(i)%32)+p)))
*_u16(a,uint32(f))=uint16(av)
aw=4095
*_u16(a,uint32(f)+6)=uint16(aw)
}else{}
return
}
func Fn30573(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,V,q,W,r,X,s,t,c,g,u,v,w,x,y,z int32
var b,h,k,l,A,Y,Z,d,B,aa,e,C,ab,n,ac,D int32
var ad,E,ae,F,G,af,ag,H,ah,I,ai,o,aj,ak,al,J int32
var K,L,N,O,f,P,Q,R,am,an,i,p,ao,S,T,ap int32
var aq,ar,U,as,at,au,av,aw int32
j=l2<<2
V= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(j+V))
W= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(W+j))
X= *_i32(a,uint32(l1))
s= *_i32(a,uint32(X+j))
t= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
u= *_i32(a,uint32(g)+52)
v= *_i32(a,uint32(g)+48)
w= *_i32(a,uint32(g)+44)
x= *_i32(a,uint32(g)+40)
y= *_i32(a,uint32(l0)+112)
z=int32(uint32(y)>>1)
if z!=0{b=t
h=s
k=q
l=r
A=z
for{Y=int32(*_i16(a,uint32(l)))
Z=int32(*_i16(a,uint32(k)))
d=2
B=Z<<(uint(d)%32)
aa= *_i32(a,uint32(x+B))
e=1
C=c+aa<<(uint(e)%32)
ab=int32(*_i16(a,uint32(h)))
n=ab<<(uint(e)%32)
ac=int32(*_u16(a,uint32(C+n)))
*_u16(a,uint32(b+6))=uint16(ac)
D=4
ad= *_i32(a,uint32(B+v))
E=Y<<(uint(d)%32)
ae= *_i32(a,uint32(u+E))
F=16
G=c+(ad+ae)>>(uint(F)%32)<<(uint(e)%32)
af=int32(*_u16(a,uint32(G+n)))
*_u16(a,uint32(b+D))=uint16(af)
ag= *_i32(a,uint32(E+w))
H=c+ag<<(uint(e)%32)
ah=int32(*_u16(a,uint32(H+n)))
*_u16(a,uint32(b+d))=uint16(ah)
I=4095
*_u16(a,uint32(b))=uint16(I)
ai=int32(*_i16(a,uint32(h+d)))
o=ai<<(uint(e)%32)
aj=int32(*_u16(a,uint32(C+o)))
*_u16(a,uint32(b+14))=uint16(aj)
ak=int32(*_u16(a,uint32(o+G)))
*_u16(a,uint32(b+12))=uint16(ak)
al=int32(*_u16(a,uint32(o+H)))
*_u16(a,uint32(b+10))=uint16(al)
*_u16(a,uint32(b+8))=uint16(I)
J=h+D
K=b+F
L=k+d
N=l+d
O=A-e
if O!=0{b=K
h=J
k=L
l=N
A=O
continue
}
break
break
}
f=K
P=J
Q=L
R=N
}else{f=t
P=s
Q=q
R=r
}
if y&1!=0{am=int32(*_i16(a,uint32(R)))
an=int32(*_i16(a,uint32(P)))
i=1
p=an<<(uint(i)%32)
ao=int32(*_i16(a,uint32(Q)))
S=2
T=ao<<(uint(S)%32)
ap= *_i32(a,uint32(x+T))
aq=int32(*_u16(a,uint32(p+(c+ap<<(uint(i)%32)))))
*_u16(a,uint32(f)+6)=uint16(aq)
ar= *_i32(a,uint32(T+v))
U=am<<(uint(S)%32)
as= *_i32(a,uint32(u+U))
at=int32(*_u16(a,uint32(c+(ar+as)>>16<<(uint(i)%32)+p)))
*_u16(a,uint32(f)+4)=uint16(at)
au= *_i32(a,uint32(U+w))
av=int32(*_u16(a,uint32(c+au<<(uint(i)%32)+p)))
*_u16(a,uint32(f)+2)=uint16(av)
aw=4095
*_u16(a,uint32(f))=uint16(aw)
}else{}
return
}
func Fn30574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,V,q,W,r,X,s,t,c,g,u,v,w,x,y,z int32
var b,h,k,l,A,Y,d,Z,B,aa,e,C,ab,n,ac,D int32
var ad,E,ae,F,G,af,ag,H,ah,I,ai,o,aj,ak,al,J int32
var K,L,N,O,f,P,Q,R,am,an,i,p,ao,S,T,ap int32
var aq,ar,U,as,at,au,av,aw int32
j=l2<<2
V= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(j+V))
W= *_i32(a,uint32(l1)+4)
r= *_i32(a,uint32(W+j))
X= *_i32(a,uint32(l1))
s= *_i32(a,uint32(X+j))
t= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
u= *_i32(a,uint32(g)+52)
v= *_i32(a,uint32(g)+48)
w= *_i32(a,uint32(g)+44)
x= *_i32(a,uint32(g)+40)
y= *_i32(a,uint32(l0)+112)
z=int32(uint32(y)>>1)
if z!=0{b=t
h=s
k=q
l=r
A=z
for{Y=int32(*_i16(a,uint32(l)))
d=2
Z=int32(*_i16(a,uint32(k)))
B=Z<<(uint(d)%32)
aa= *_i32(a,uint32(x+B))
e=1
C=c+aa<<(uint(e)%32)
ab=int32(*_i16(a,uint32(h)))
n=ab<<(uint(e)%32)
ac=int32(*_u16(a,uint32(C+n)))
*_u16(a,uint32(b+d))=uint16(ac)
D=4
ad= *_i32(a,uint32(B+v))
E=Y<<(uint(d)%32)
ae= *_i32(a,uint32(u+E))
F=16
G=c+(ad+ae)>>(uint(F)%32)<<(uint(e)%32)
af=int32(*_u16(a,uint32(G+n)))
*_u16(a,uint32(b+D))=uint16(af)
ag= *_i32(a,uint32(E+w))
H=c+ag<<(uint(e)%32)
ah=int32(*_u16(a,uint32(H+n)))
*_u16(a,uint32(b+6))=uint16(ah)
I=4095
*_u16(a,uint32(b))=uint16(I)
ai=int32(*_i16(a,uint32(h+d)))
o=ai<<(uint(e)%32)
aj=int32(*_u16(a,uint32(C+o)))
*_u16(a,uint32(b+10))=uint16(aj)
ak=int32(*_u16(a,uint32(o+G)))
*_u16(a,uint32(b+12))=uint16(ak)
al=int32(*_u16(a,uint32(o+H)))
*_u16(a,uint32(b+14))=uint16(al)
*_u16(a,uint32(b+8))=uint16(I)
J=h+D
K=b+F
L=k+d
N=l+d
O=A-e
if O!=0{b=K
h=J
k=L
l=N
A=O
continue
}
break
break
}
f=K
P=J
Q=L
R=N
}else{f=t
P=s
Q=q
R=r
}
if y&1!=0{am=int32(*_i16(a,uint32(R)))
an=int32(*_i16(a,uint32(P)))
i=1
p=an<<(uint(i)%32)
ao=int32(*_i16(a,uint32(Q)))
S=2
T=ao<<(uint(S)%32)
ap= *_i32(a,uint32(x+T))
aq=int32(*_u16(a,uint32(p+(c+ap<<(uint(i)%32)))))
*_u16(a,uint32(f)+2)=uint16(aq)
ar= *_i32(a,uint32(T+v))
U=am<<(uint(S)%32)
as= *_i32(a,uint32(u+U))
at=int32(*_u16(a,uint32(c+(ar+as)>>16<<(uint(i)%32)+p)))
*_u16(a,uint32(f)+4)=uint16(at)
au= *_i32(a,uint32(U+w))
av=int32(*_u16(a,uint32(c+au<<(uint(i)%32)+p)))
*_u16(a,uint32(f)+6)=uint16(av)
aw=4095
*_u16(a,uint32(f))=uint16(aw)
}else{}
return
}
func Fn30676(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,b,c,f,i,q,S,T,r,s,t,U,u,v,j,w int32
var x,V,y,g,z,W,k,X,A,Y,l,B,C,d,n,h int32
var D,Z,aa,e,ab,ac,ad,E,F,ae,G,af,H,ag,ah,ai int32
var I,J,K,L,o,N,O,aj,ak,al,am,an,P,Q,R int32
p=0
if l3<=p{goto a
}
b= *_i32(a,uint32(l0)+112)
c= *_i32(a,uint32(l0)+460)
f= *_i32(a,uint32(l0)+120)
if f<=0{goto b
}
if b==0{goto c
}
j=p
d:w=j<<2
x=l2+w
V= *_i32(a,uint32(x))
if b!=0{goto e
}
f:y= *_i32(a,uint32(c)+52)
g=0
g:z=g<<2
W= *_i32(a,uint32(c+56+z))
k=W+y<<6
X= *_i32(a,uint32(w+l1))
A=X+g
Y= *_i32(a,uint32(c)+28)
l= *_i32(a,uint32(Y+z))
B= *_i32(a,uint32(x))
C=0
if b!=1{goto h
}
o=B
N=A
O=C
i:aj=int32(*_u8(a,uint32(o)))
ak=int32(*_u8(a,uint32(N)))
al= *_i32(a,uint32(k+O<<2))
am=int32(*_u8(a,uint32(ak+(l+al))))
an=aj+am
*_u8(a,uint32(o))=uint8(an)
j:P=g+1
if P!=f{g=P
goto g
}
Q=1
*_i32(a,uint32(c)+52)=(y+Q)&15
R=j+Q
if R!=l3{j=R
goto d
}
a:return
b:i=l2
q=l3
k:S= *_i32(a,uint32(i))
if b!=0{goto l
}
m:T= *_i32(a,uint32(c)+52)
r=1
*_i32(a,uint32(c)+52)=(T+r)&15
s=q-r
if s!=0{i=i+4
q=s
goto k
}
goto a
l:base.MemoryFill(m,S,int32(0),b)
goto m
c:t=l3
n:U= *_i32(a,uint32(c)+52)
u=1
*_i32(a,uint32(c)+52)=(U+u)&15
v=t-u
if v!=0{t=v
goto n
}
goto a
e:base.MemoryFill(m,V,int32(0),b)
goto f
h:d=B
n=A
h=C
D=b& -2
o:Z=int32(*_u8(a,uint32(d)))
aa=int32(*_u8(a,uint32(n)))
e=2
ab= *_i32(a,uint32(k+h<<(uint(e)%32)))
ac=int32(*_u8(a,uint32(aa+(l+ab))))
ad=Z+ac
*_u8(a,uint32(d))=uint8(ad)
E=1
F=d+E
ae=int32(*_u8(a,uint32(F)))
G=n+f
af=int32(*_u8(a,uint32(G)))
H=15
ag= *_i32(a,uint32(k+(h+E)&H<<(uint(e)%32)))
ah=int32(*_u8(a,uint32(af+(l+ag))))
ai=ae+ah
*_u8(a,uint32(F))=uint8(ai)
I=d+e
J=(h+e)&H
K=G+f
L=D-e
if L!=0{d=I
n=K
h=J
D=L
goto o
}
if b&1==0{goto j
}
o=I
N=K
O=J
goto i
}
func Fn31113(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,e,z,A,B,h,C,D,p,E,c,i,F,G int32
var q,j,b,r,k,f,d,l,s,t,n,g,u,v int32
var o int64
w=m.G0
x=m.G4
if w-x<65536{goto c
}
y=m.G0
e=y-16
m.G0=e
z= *_i32(a,uint32(l1)+72)
A= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(e)+12)=0
B= *_i32(a,uint32(l1)+36)
h=m.T0[B].(func(*base.Module,int32)int32)(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if h<0{goto a
}
D= *_i32(a,uint32(z)+4)
p=base.I32_div_u_s(D,int32(100))
E= *_i32(a,uint32(l0)+304)
if E!=0{goto a
}
if uint32(h)<uint32(p){goto d
}
c=p
e:i=Fn30732(m,A,252,0,c,0,e+12)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(l0)+304)=i
G= *_i32(a,uint32(e)+12)
if G!=0{goto a
}
*_i32(a,uint32(l0)+300)=c
if c==0{goto a
}
q=c&3
j=0
if 4<=uint32(c){goto f
}
s=j
g:t=252
n=j
h:g=n+(i+s*t)
*_i32(a,uint32(g+116))=1
*_i64(a,uint32(g+108))=30067367936
*_i32(a,uint32(g+180))=3932
u=4
*_i32(a,uint32(g+u))=u
v=n+252
if q*t!=v{n=v
goto h
}
a:m.G0=e+16
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:c=h
goto e
f:b=i
r=j
i:k=1
*_i32(a,uint32(b+116))=k
o=30067367936
*_i64(a,uint32(b+108))=o
f=3932
*_i32(a,uint32(b+180))=f
d=4
*_i32(a,uint32(b+d))=d
*_i32(a,uint32(b+368))=k
*_i32(a,uint32(b+432))=f
*_i32(a,uint32(b+256))=d
*_i32(a,uint32(b+620))=k
*_i64(a,uint32(b+360))=o
*_i32(a,uint32(b+684))=f
*_i32(a,uint32(b+508))=d
*_i64(a,uint32(b+868))=4294967303
*_i64(a,uint32(b+612))=o
*_i32(a,uint32(b+936))=f
*_i32(a,uint32(b+760))=d
*_i32(a,uint32(b+864))=2596864
l=r+d
if c&67108860!=l{b=b+1008
r=l
goto i
}
if q==0{goto a
}
s=l
goto g
}
func Fn31385(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,r,j,y,g,k,P,z,l,A,b,c,h,Q,s,f int32
var R,t,S,T,U,B,n,V,C,u,W,D,X,Y,i,E int32
var F,d,e,G,v,w,H,Z,I,J,o,K,L,aa,N,p int32
var O,q,ab,ac int32
x= *_i32(a,uint32(l0)+48)
r=l1<<2
j= *_i32(a,uint32(x+r))
y= *_i32(a,uint32(l0)+44)
g= *_i32(a,uint32(y+r))
if j==g{goto d
}
k=j-g
P=base.I32_div_s(k,int32(8))
z= *_i32(a,uint32(l0)+40)
l= *_i32(a,uint32(z+r))
A=l
b=2147483647
c=0
e:h= *_i32(a,uint32(A)+32)
Q=int32(*_u8(a,uint32(h)))
if Q&3!=0{d=b
e=c
goto a
}
s= *_i32(a,uint32(h)+36)
f= *_i32(a,uint32(s)+20)
R= *_i32(a,uint32(h)+20)
if f!=R{d=b
e=c
goto a
}
if f==j{d=b
e=c
goto a
}
if f==g{d=b
e=c
goto a
}
t= *_i32(a,uint32(h)+32)
S= *_i32(a,uint32(t)+20)
if S!=f{d=b
e=c
goto a
}
T=int32(*_u8(a,uint32(s)))
if T&3==0{d=b
e=c
goto a
}
U=int32(*_u8(a,uint32(t)))
if U&3==0{d=b
e=c
goto a
}
B=s
f:n= *_i32(a,uint32(B)+36)
V=int32(*_u8(a,uint32(n)))
if V&3!=0{B=n
goto f
}
C=t
g:u= *_i32(a,uint32(C)+32)
W=int32(*_u8(a,uint32(u)))
if W&3!=0{C=u
goto g
}
D= *_i32(a,uint32(u)+20)
if D<=f{goto b
}
X= *_i32(a,uint32(n)+20)
if X<=f{goto b
}
i=f-g
h:if i<P{d=b
e=c
goto a
}
if i<b{goto i
}
E=b
j:if c!=0{goto k
}
F=i
l:d=F
e=1
a:if h!=l{A=h
b=d
c=e
goto e
}
G= *_i32(a,uint32(l0)+36)
if 0<G{goto m
}
n:if e!=0{goto o
}
p=64
p:if p<=k{goto q
}
O=l
r:q= *_i32(a,uint32(O)+32)
ab= *_i32(a,uint32(q)+20)
ac=base.I32_div_s((ab-g)*p,k)
*_i32(a,uint32(q)+20)=ac+g
if q!=l{O=q
goto r
}
return p-k
d:return 0
b:if f<=D{d=b
e=c
goto a
}
Y= *_i32(a,uint32(n)+20)
if f<=Y{d=b
e=c
goto a
}
i=j-f
goto h
i:E=i
goto j
k:F=E
goto l
m:v=0
s:w=v<<2
H= *_i32(a,uint32(y+w))
if H<g{goto c
}
Z= *_i32(a,uint32(w+x))
if Z<=H{goto c
}
I= *_i32(a,uint32(w+z))
J=I
t:o= *_i32(a,uint32(J)+32)
K=int32(*_u16(a,uint32(o)))
if K&3!=0{goto u
}
L=72
v:aa=L|K
*_u16(a,uint32(o))=uint16(aa)
if o!=I{J=o
goto t
}
c:N=v+1
if N!=G{v=N
goto s
}
goto n
u:L=64
goto v
o:p=d- -64
goto p
q:return 0
}
func Fn32043(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,q,r,L,d,e,s,N,t,u,O,v,l,P int32
var n,w,Q,x,R,S,y,T,z,U,i,A,V,W,o,X int32
var B,Y,f,C,g,D,Z,E,aa,ab,ac,ad,ae,F,af,ag int32
var j,k,ah,p,G,ai,aj,ak,al,h,H,b,c,am int32
var an,ao,ap,aq float64
var ar,as int64
I=m.G0
J=m.G4
if I-J<65536{goto e
}
K=m.G0
m.G0=K-32
q=1
if l0==l1{b=q
goto a
}
r= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(l1)+24)
if r!=L{goto f
}
switch r{case 0:goto g
case 1:goto h
case 2,5:goto i
case 3:goto j
case 4:goto k
case 6:goto l
default:b=q
}
a:c=b&1
b:am=m.G0
m.G0=am+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:c=0
goto b
l:f= *_i32(a,uint32(l0)+8)
if f==0{goto m
}
C=0
g= *_i32(a,uint32(l1)+8)
if g==C{b=C
goto a
}
D=0
if f==g{H=1
goto n
}
Z= *_i32(a,uint32(f))
E=4
aa= *_i32(a,uint32(Z-E))
ab= *_i32(a,uint32(aa)+4)
ac= *_i32(a,uint32(g))
ad= *_i32(a,uint32(ac-E))
ae= *_i32(a,uint32(ad)+4)
if ab!=ae{h=D
goto c
}
F=8
af=Fn32043(m,f+F,g+F)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
if af==0{h=D
goto c
}
j= *_i32(a,uint32(f)+104)
k=0
ah=base.B2i32(j==k)
p= *_i32(a,uint32(g)+104)
G=base.B2i32(ah^base.B2i32(p==k)==k)
if j==k{h=G
goto c
}
if p==0{h=G
goto c
}
ai= *_i32(a,uint32(j))
aj= *_i32(a,uint32(ai)+16)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,j,p)
a=m.M
al=m.ExcPending
if al!=0{goto d
}
h=ak
c:H=h
n:b=H
goto a
k:z= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(l1)+12)
if z!=U{b=0
goto a
}
if z<=0{b=1
goto a
}
i=0
A=0
o:V= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(l1)+8)
o=Fn32043(m,V+i,W+i)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
if o==0{b=o
goto a
}
B=A+1
Y= *_i32(a,uint32(l0)+12)
if B<Y{i=i+96
A=B
goto o
}
b=o
goto a
j:d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l0)+8)
s=int32(*_u16(a,uint32(e)+4))
if s&1!=0{goto p
}
t=0
u=int32(*_u16(a,uint32(d)+4))
if u&1!=0{b=t
goto a
}
O= *_i32(a,uint32(e)+8)
v=base.I32_extend16_s(s)
if v<0{goto q
}
l=v>>5
r:P= *_i32(a,uint32(d)+8)
n=base.I32_extend16_s(u)
if n<0{goto s
}
w=n>>5
t:if l!=w{b=t
goto a
}
Q= *_i32(a,uint32(d)+16)
if n&2!=0{goto u
}
x=Q
v:R= *_i32(a,uint32(e)+16)
S=int32(*_u16(a,uint32(e)+4))
if S&2!=0{goto w
}
y=R
x:T=Fn37983(m,y,x,l<<1)
a=m.M
c=base.B2i32(base.B2i32(T==0)!=0)
goto b
i:ar= *_i64(a,uint32(l0)+8)
as= *_i64(a,uint32(l1)+8)
c=base.B2i32(ar==as)
goto b
h:ap= *_f64(a,uint32(l0)+8)
aq= *_f64(a,uint32(l1)+8)
c=base.F64_eq(ap,aq)
goto b
g:an= *_f64(a,uint32(l0)+8)
ao= *_f64(a,uint32(l1)+8)
c=base.F64_eq(an,ao)
goto b
p:N=int32(*_u16(a,uint32(d)+4))
c=N&1
goto b
q:l=O
goto r
s:w=P
goto t
u:x=d+6
goto v
w:y=e+6
goto x
d:return 0
m:c=0
goto b
}
func Fn32512(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aj,b,ak,al,B,C,D,E,o,am,an,ao,p,F,G,H int32
var I,J,ap,q,aq,r,s,t,K,L,N,O,P,ar,u,as int32
var v,at,w,Q,R,S,T,U,au,x,av,y,e,z,V,W int32
var X,Y,Z,aw,A,ax,f,ay,az,aA,aa,ab,ac,h,ad,aB int32
var aC,aD,aE,aF,g,ae,aG,i,aH,aI,aJ,aK,aL,j,af,aM int32
var aN,aO,aP,aQ,aR,aS,k,ag,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,ah,c,a2,l,a3,a4,a5,a6,a7,d,n,ai,a8,a9,ba int32
var bb,bc,bd int32
_,_,_,_,_=aE,aK,aP,aR,aW
aj=m.G0
b=aj-112
m.G0=b
ak=int32(*_u8(a,uint32(l1)+4))
switch ak{case 0:D=9844351
goto c
case 1:goto r
case 2:goto s
default:}
base.Wasm_trap_unreachable()
for{}
d:o=Fn35658(m,8498458,E,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l3))
if 0<an{goto t
}
p=int32(*_i8(a,uint32(l2)+10))
if p== -1{goto u
}
F= *_i32(a,uint32(l2)+4)
if F!=0{goto v
}
I= -1
if p<0{q=I
goto e
}
J=int32(*_i16(a,uint32(l2)+8))
if J<0{q=I
goto e
}
ap= *_i32(a,uint32(p<<2)+uint32(_consts[115]))
q=ap+J
e:aq= *_i32(a,uint32(q<<2)+uint32(_consts[116]))
r=aq
f:s=Fn37997(m,r)
a=m.M
if s<8{goto g
}
t=int32(*_i8(a,uint32(l2)+10))
if t== -1{goto w
}
K= *_i32(a,uint32(l2)+4)
if K!=0{goto x
}
O= -1
if t<0{u=O
goto h
}
P=int32(*_i16(a,uint32(l2)+8))
if P<0{u=O
goto h
}
ar= *_i32(a,uint32(t<<2)+uint32(_consts[115]))
u=ar+P
h:as= *_i32(a,uint32(u<<2)+uint32(_consts[116]))
v=as
i:at=Fn37990(m,v+s-7,8710682)
a=m.M
if at!=0{goto g
}
w=int32(*_i8(a,uint32(l2)+10))
if w== -1{goto y
}
Q= *_i32(a,uint32(l2)+4)
if Q!=0{goto z
}
T= -1
if w<0{x=T
goto j
}
U=int32(*_i16(a,uint32(l2)+8))
if U<0{x=T
goto j
}
au= *_i32(a,uint32(w<<2)+uint32(_consts[115]))
x=au+U
j:av= *_i32(a,uint32(x<<2)+uint32(_consts[116]))
y=av
k:aa=s-7
ab=y
A:ac=0
*_i32(a,uint32(b)+108)=ac
*_i32(a,uint32(b)+60)=40
*_u16(a,uint32(b)+64)=uint16(ac)
*_i32(a,uint32(b)+56)=b+65
h=b+48
ad=9437060
*_i32(a,uint32(h))=ad
aB=Fn37997(m,ad)
a=m.M
*_i32(a,uint32(h)+4)=aB
aC= *_i32(a,uint32(h))
aD= *_i32(a,uint32(h)+4)
aE=Fn34270(m,b+56,aC,aD,l3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=b+40
ae=int32(*_i8(a,uint32(l2)+10))
if ae== -1{goto B
}
aG= *_i32(a,uint32(ae<<2)+uint32(_consts[117]))
i=aG
C: *_i32(a,uint32(g))=i
if i==0{goto D
}
aH=Fn37997(m,i)
a=m.M
*_i32(a,uint32(g)+4)=aH
E:aI= *_i32(a,uint32(g))
aJ= *_i32(a,uint32(g)+4)
aK=Fn34270(m,b+56,aI,aJ,l3)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
j=b+32
af=9440401
*_i32(a,uint32(j))=af
aM=Fn37997(m,af)
a=m.M
*_i32(a,uint32(j)+4)=aM
aN= *_i32(a,uint32(j))
aO= *_i32(a,uint32(j)+4)
aP=Fn34270(m,b+56,aN,aO,l3)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn34270(m,b+56,ab,aa,l3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
k=b+24
ag=8676721
*_i32(a,uint32(k))=ag
aT=Fn37997(m,ag)
a=m.M
*_i32(a,uint32(k)+4)=aT
aU= *_i32(a,uint32(k))
aV= *_i32(a,uint32(k)+4)
aW=Fn34270(m,b+56,aU,aV,l3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+20)=aY
*_i32(a,uint32(b)+16)=0
aZ= *_i32(a,uint32(b)+56)
a0=Fn35659(m,o,aZ,b+16,b+20)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
ah= *_i32(a,uint32(b)+20)
if ah<=0{goto F
}
a9=2
*_u16(a,uint32(l0)+4)=uint16(a9)
*_i32(a,uint32(l0))=26254004
G:ba=int32(*_u8(a,uint32(b)+64))
if ba==0{goto l
}
bb= *_i32(a,uint32(b)+56)
Fn34280(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
l:if o!=0{goto H
}
m:m.G0=b+112
return
c:E=D
goto d
r:D=l1+19
goto c
s:al= *_i32(a,uint32(l1)+28)
B= *_i32(a,uint32(al)+4)
if B!=0{goto I
}
C=9844351
J:E=C
goto d
I:C=B
goto J
a:return
t:ao=2
*_u16(a,uint32(l0)+4)=uint16(ao)
*_i32(a,uint32(l0))=26254004
goto l
g:e=b+56
z=int32(*_i8(a,uint32(l2)+10))
if z== -1{goto K
}
V= *_i32(a,uint32(l2)+4)
if V!=0{goto L
}
Y= -1
if z<0{A=Y
goto n
}
Z=int32(*_i16(a,uint32(l2)+8))
if Z<0{A=Y
goto n
}
aw= *_i32(a,uint32(z<<2)+uint32(_consts[115]))
A=aw+Z
n:ax= *_i32(a,uint32(A<<2)+uint32(_consts[116]))
f=ax
o: *_i32(a,uint32(e))=f
if f==0{goto M
}
ay=Fn37997(m,f)
a=m.M
*_i32(a,uint32(e)+4)=ay
N:az= *_i32(a,uint32(e)+4)
aA= *_i32(a,uint32(e))
aa=az
ab=aA
goto A
u:r=9844351
goto f
v:G= *_i32(a,uint32(F)+52)
if G!=0{goto O
}
H=9844351
P:r=H
goto f
O:H=G
goto P
w:v=9844351
goto i
x:L= *_i32(a,uint32(K)+52)
if L!=0{goto Q
}
N=9844351
R:v=N
goto i
Q:N=L
goto R
y:y=9844351
goto k
z:R= *_i32(a,uint32(Q)+52)
if R!=0{goto S
}
S=9844351
T:y=S
goto k
S:S=R
goto T
K:f=9844351
goto o
L:W= *_i32(a,uint32(V)+52)
if W!=0{goto U
}
X=9844351
V:f=X
goto o
U:X=W
goto V
M: *_i32(a,uint32(e)+4)=0
goto N
B:i=9844351
goto C
D: *_i32(a,uint32(g)+4)=0
goto E
F: *_i32(a,uint32(l3))=ah
*_i32(a,uint32(b)+12)=a0
c= *_i32(a,uint32(b)+16)
a2=8
*_u16(a,uint32(l0)+4)=uint16(a2)
*_i32(a,uint32(l0))=26254004
l= *_i32(a,uint32(b+12))
if l==0{goto W
}
if c< -1{goto b
}
if 0&base.B2i32(c== -1)!=0{goto b
}
if c== -1{goto X
}
a4=int32(*_u16(a,uint32(l+c<<1)))
if a4!=0{goto b
}
d=c
n=8
p:if d<=1023{goto Y
}
*_i32(a,uint32(l0)+8)=d
ai=n| -32
Z: *_i32(a,uint32(l0)+16)=l
*_u16(a,uint32(l0)+4)=uint16(ai)
*_i32(a,uint32(l0)+12)=d+1
q:a8= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=a8
goto G
W:a3=2
*_u16(a,uint32(l0)+4)=uint16(a3)
goto q
X:if c!= -1{d=c
n=8
goto p
}
a6=Fn35766(m,l)
a=m.M
a7=int32(*_u16(a,uint32(l0)+4))
d=a6
n=a7
goto p
b:a5=1
*_u16(a,uint32(l0)+4)=uint16(a5)
*_i64(a,uint32(l0)+12)=0
goto q
Y:ai=n&31|d<<5
goto Z
H:Fn35641(m,o)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto m
goto m
}
func Fn33428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{var e,w,x,V,y,k,W,z,X,l,n,o,p,A,h,B int32
var q,r,C,Y,i,Z,s,D,E,F,aa,G,ab,H,I,J int32
var K,t,u,ac,v,L,M,ad,N,j,a,c,f,O,P,b int32
var Q,R,ae,S,T,af,ag,ah,d,U,g int32
e=l5+l6
if 86400000<=e{goto d
}
if 0<=e{j=l0
a=l3
c=l4
f=e
goto c
}
I=l0
J=l3
K=l4
t=e
e:u=J-1
ac=base.B2i32(base.I32_extend8_s(u)<=0)
if base.I32_extend8_s(u)<=0{goto f
}
v=u
g:L=t+86400000
M=I-ac
ad=base.I32_rem_s(base.I32_extend8_s(K)+5,int32(7))
N=ad+1
if uint32(t)<4208567296{I=M
J=v
K=N
t=L
goto e
}
j=M
a=v
c=N
f=L
c:O=base.I32_extend8_s(j)
if O<l8{g= -1
goto b
}
P=1
if l8<O{g=P
goto b
}
if l10<l1{goto h
}
b=l1
i:switch l7-1{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
default:d=0
}
a:U=base.I32_extend8_s(a)
if U<d{goto n
}
if d<U{g=P
goto b
}
if f<l11{g= -1
goto b
}
g=base.B2i32(l11<f)
b:return g
d:w=86400000
x=l5+l6-w
V=base.I32_div_u_s(x,w)
if V&1==0{goto o
}
l=l0
n=l3
o=l4
p=e
p:if uint32(x)<86400000{j=l
a=n
c=o
f=p
goto c
}
A=l
h=n
B=o
q=p
q:r=1
C=2
Y=base.B2i32(l1<base.I32_extend8_s(h+r))
if l1<base.I32_extend8_s(h+r){goto r
}
i=h+C
s:Z=base.B2i32(l1<base.I32_extend8_s(i))
if l1<base.I32_extend8_s(i){goto t
}
s=i
u:D=A+Y+Z
E=q-172800000
F=7
aa=base.I32_rem_s(base.I32_extend8_s(B),F)
G=1
ab=base.I32_rem_s(base.I32_extend8_s(aa+G),F)
H=ab+G
if 259199999<q{A=D
h=s
B=H
q=E
goto q
}
j=D
a=s
c=H
f=E
goto c
o:y=1
k=l3+y
W=base.B2i32(l1<base.I32_extend8_s(k))
if l1<base.I32_extend8_s(k){goto v
}
z=k
w:X=base.I32_rem_s(l4,int32(7))
l=l0+W
n=z
o=X+1
p=e-86400000
goto p
v:z=y
goto w
r:i=C
goto s
t:s=r
goto u
f:v=l2
goto g
h:b=l10
goto i
m:ah=base.I32_rem_s(base.I32_extend8_s(c)+(b-l9)-base.I32_extend8_s(a)+49,int32(7))
d=b-ah
goto a
l:ag=base.I32_rem_s(base.I32_extend8_s(a)+(l9-(b+base.I32_extend8_s(c)))+49,int32(7))
d=ag+b
goto a
k:Q=b*7
if 0<b{goto x
}
S=7
T=l1+S
af=base.I32_rem_s(T+base.I32_extend8_s(c)-(l9+base.I32_extend8_s(a)),S)
d=T+Q-af
goto a
j:d=b
goto a
x:R=7
ae=base.I32_rem_s(base.I32_extend8_s(a)+(l9+base.I32_extend8_s(c^-1))+R,R)
d=Q+ae-6
goto a
n:return-1
}
func Fn33469(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bi,b,B,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,c,bu int32
var ag,C,ah,bv,D,h,E,ai,i,bw,aj,ak,al,am,bx,F int32
var G,by,an,ao,ap,bz,aq,j,g,H,bA,ar,I,bB,as,k int32
var at,au,J,av,bC,K,aw,ax,ay,L,az,l,bD,aA,aB,n int32
var o,N,O,bE,e,bF,aC,P,p,Q,aD,aE,aF,R,aG,S int32
var T,bG,bH,aH,d,bI,aI,aJ,bJ,f,q,aK,aL,bK,aM,bL int32
var aN,U,bM,V,aO,bN,aP,bO,r,aQ,aR,bP,aS,bQ,aT,W int32
var bR,X,aU,bS,aV,bT,s,t,aW,aX,bU,aY,bV,aZ,Y,bW int32
var Z,a0,bX,a1,bY,u,a2,a3,bZ,a4,b0,a5,aa,b1,ab,a6 int32
var b2,a7,b3,v,ac,a8,b4,a9,ba,b5,b6,b7,w,ad,b8,b9 int32
var ca,x,bb,bc,cb,bd,cc,be,ae,cd,af,bf,ce,bg,cf,y int32
var z,cg,ch,ci,cj,bh,ck,cl,A int32
_,_,_,_,_=bG,b9,cg,ci,ck
bi=m.G0
b=bi-160
m.G0=b
B=3
bj= *_i32(a,uint32(l3))
if 0<bj{A=B
goto b
}
bk= *_i32(a,uint32(l2))
bl= *_i32(a,uint32(bk)+12)
bm=m.T0[bl].(func(*base.Module,int32)int32)(m,l2)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!=3{A=B
goto b
}
bo= *_i32(a,uint32(l2))
bp= *_i32(a,uint32(bo)+20)
bq=m.T0[bp].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+156,l3)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(l3))
if 0<bs{A=B
goto b
}
bt= *_i32(a,uint32(b)+156)
c=Fn35508(m,b+92,bq,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
ag=0
C=17
ah=int32(*_u16(a,uint32(c)+4))
if ah&1!=0{goto o
}
bv= *_i32(a,uint32(c)+8)
D=base.I32_extend16_s(ah)
if D<0{goto p
}
h=D>>5
q:if ag<h{goto r
}
E=h
s:ai=h-E
if C<ai{goto t
}
i=ai
u:bw= *_i32(a,uint32(c)+16)
aj=25883136
if C!=i{goto v
}
ak=1
if i==0{F=ak
goto k
}
if D&2!=0{goto w
}
al=bw
x:am=E<<1+al
if am==aj{F=ak
goto k
}
bx=Fn35777(m,am,aj,i)
a=m.M
F=base.B2i32(bx==0)
k:G=F
l:if G!=0{goto y
}
*_i32(a,uint32(b)+12)=25883136
c: *_i32(a,uint32(l3))=5
bh=3
z:ck=Fn35521(m,c)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
A=bh
b:m.G0=b+160
return A
a:return 0
o:G=0
goto l
p:h=bv
goto q
r:E=ag
goto s
t:i=C
goto u
v:G=0
goto l
w:al=c+6
goto x
y:by= *_i32(a,uint32(c)+8)
an=int32(*_i16(a,uint32(c)+4))
*_i32(a,uint32(b)+20)=25883136
if an<0{goto A
}
ao=an>>5
B:if ao<18{goto c
}
ap=47
bz= *_i32(a,uint32(c)+8)
aq=int32(*_i16(a,uint32(c)+4))
if aq<0{goto C
}
j=aq>>5
D:if 17<=j{goto E
}
g=j
F:H=j-g
bA= *_i32(a,uint32(c)+16)
ar=int32(*_u16(a,uint32(c)+4))
if ar&2!=0{goto G
}
I=bA
H:bB= *_i32(a,uint32(c)+8)
as=base.I32_extend16_s(ar)
if as<0{goto I
}
k=as>>5
J:if g<k{goto K
}
at=k
L:au=0
if au<=g{goto M
}
J=au
N:av=0
bC=m.G0
K=bC-16
m.G0=K
*_u16(a,uint32(K)+14)=uint16(ap)
aw=k-J
if H<aw{goto O
}
ax=aw
P:ay=0
if ay<=H{goto Q
}
L=ay
R:if L<=0{n=av
goto m
}
az=L<<1
l=I+J<<1
S:bD=int32(*_u16(a,uint32(l)))
if ap==bD{goto T
}
aA=2
aB=az-aA
if aB!=0{az=aB
l=l+aA
goto S
}
n=av
m:m.G0=K+16
if n!=0{goto U
}
o= -1
V:if o<18{goto c
}
N=17
O=o-N
bE=m.G0
e=bE-16
m.G0=e
bF= *_i32(a,uint32(c)+8)
aC=int32(*_u16(a,uint32(c)+4))
P=base.I32_extend16_s(aC)
if P<0{goto W
}
p=P>>5
X:if N<p{goto Y
}
Q=p
Z:if aC&17==0{goto aa
}
ab:S= -2
T=c+6
n: *_i32(a,uint32(e)+12)=T+Q<<1
bG=Fn35510(m,b+28,0,e+12,S)
a=m.M
bH= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=bH
m.G0=e+16
aH=0
d=l0+376
bI= *_i32(a,uint32(c)+8)
aI=int32(*_i16(a,uint32(c)+4))
if aI<aH{goto ac
}
aJ=aI>>5
ad:Fn32796(m,d,c,o+1,aJ)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
f=l0+244
q=b+28
aK=0
aL=int32(*_u16(a,uint32(f)+4))
if aL&1!=0{goto ae
}
aM=int32(*_u16(a,uint32(q)+4))
if aM&1!=0{r=aK
goto d
}
bL= *_i32(a,uint32(f)+8)
aN=base.I32_extend16_s(aL)
if aN<0{goto af
}
U=aN>>5
ag:bM= *_i32(a,uint32(q)+8)
V=base.I32_extend16_s(aM)
if V<0{goto ah
}
aO=V>>5
ai:if U!=aO{r=aK
goto d
}
bN= *_i32(a,uint32(q)+16)
if V&2!=0{goto aj
}
aP=bN
ak:bO=Fn35533(m,f,aP,U)
a=m.M
r=base.B2i32(bO!=0)
d:if r&1!=0{goto al
}
am:t=b+28
aW=0
aX=int32(*_u16(a,uint32(f)+4))
if aX&1!=0{goto an
}
aY=int32(*_u16(a,uint32(t)+4))
if aY&1!=0{u=aW
goto e
}
bV= *_i32(a,uint32(f)+8)
aZ=base.I32_extend16_s(aX)
if aZ<0{goto ao
}
Y=aZ>>5
ap:bW= *_i32(a,uint32(t)+8)
Z=base.I32_extend16_s(aY)
if Z<0{goto aq
}
a0=Z>>5
ar:if Y!=a0{u=aW
goto e
}
bX= *_i32(a,uint32(t)+16)
if Z&2!=0{goto as
}
a1=bX
at:bY=Fn35533(m,f,a1,Y)
a=m.M
u=base.B2i32(bY!=0)
e:if(u^-1)&1==0{goto f
}
a2=0
a3=int32(*_u16(a,uint32(l1)+4))
if a3&1!=0{goto au
}
a4=int32(*_u16(a,uint32(d)+4))
if a4&1!=0{v=a2
goto g
}
b0= *_i32(a,uint32(l1)+8)
a5=base.I32_extend16_s(a3)
if a5<0{goto av
}
aa=a5>>5
aw:b1= *_i32(a,uint32(d)+8)
ab=base.I32_extend16_s(a4)
if ab<0{goto ax
}
a6=ab>>5
ay:if aa!=a6{v=a2
goto g
}
b2= *_i32(a,uint32(d)+16)
if ab&2!=0{goto az
}
a7=b2
aA:b3=Fn35533(m,l1,a7,aa)
a=m.M
v=base.B2i32(b3!=0)
g:if v&1==0{goto f
}
*_i32(a,uint32(b)+24)=25882368
ac=b+28
a8=0
b4= *_i32(a,uint32(ac)+8)
a9=int32(*_i16(a,uint32(ac)+4))
if a9<a8{goto aB
}
ba=a9>>5
aC:b5= *_i32(a,uint32(b+24))
b6=Fn35535(m,ac,a8,ba,b5,0,9)
a=m.M
b7= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+16)=b7
if b6==0{goto aD
}
w=l0+308
ad=1
b8=int32(*_u8(a,uint32(l0)+312))
if b8&ad!=0{goto aE
}
x=b+28
bb=0
bc=int32(*_u16(a,uint32(w)+4))
if bc&1!=0{goto aF
}
bd=int32(*_u16(a,uint32(x)+4))
if bd&1!=0{y=bb
goto h
}
cc= *_i32(a,uint32(w)+8)
be=base.I32_extend16_s(bc)
if be<0{goto aG
}
ae=be>>5
aH:cd= *_i32(a,uint32(x)+8)
af=base.I32_extend16_s(bd)
if af<0{goto aI
}
bf=af>>5
aJ:if ae!=bf{y=bb
goto h
}
ce= *_i32(a,uint32(x)+16)
if af&2!=0{goto aK
}
bg=ce
aL:cf=Fn35533(m,w,bg,ae)
a=m.M
y=base.B2i32(cf!=0)
h:if y&1==0{goto f
}
z=ad
i:cg=Fn35521(m,b+28)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
bh=z
goto z
A:ao=by
goto B
C:j=bz
goto D
E:g=17
goto F
G:I=c+6
goto H
I:k=bB
goto J
K:at=g
goto L
M:J=at
goto N
O:ax=H
goto P
Q:L=ax
goto R
T:n=l
goto m
U:o=(n-I)>>1
goto V
W:p=bF
goto X
Y:Q=N
goto Z
aa:aD=p-Q
if O<aD{goto aM
}
aE=aD
aN:aF=0
if aF<=O{goto aO
}
R=aF
aP:if P&2!=0{goto aQ
}
aG= *_i32(a,uint32(c)+16)
if aG!=0{S=R
T=aG
goto n
}
goto ab
aM:aE=O
goto aN
aO:R=aE
goto aP
aQ:S=R
T=c+6
goto n
ac:aJ=bI
goto ad
f:ci=Fn35521(m,b+28)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto c
ae:bK=int32(*_u16(a,uint32(q)+4))
r=bK
goto d
af:U=bL
goto ag
ah:aO=bM
goto ai
aj:aP=b+34
goto ak
al:aQ=0
aR=int32(*_u16(a,uint32(l1)+4))
if aR&1!=0{goto aR
}
aS=int32(*_u16(a,uint32(d)+4))
if aS&1!=0{s=aQ
goto j
}
bQ= *_i32(a,uint32(l1)+8)
aT=base.I32_extend16_s(aR)
if aT<0{goto aS
}
W=aT>>5
aT:bR= *_i32(a,uint32(d)+8)
X=base.I32_extend16_s(aS)
if X<0{goto aU
}
aU=X>>5
aV:if W!=aU{s=aQ
goto j
}
bS= *_i32(a,uint32(d)+16)
if X&2!=0{goto aW
}
aV=bS
aX:bT=Fn35533(m,l1,aV,W)
a=m.M
s=base.B2i32(bT!=0)
j:if(s^-1)&1!=0{z=aH
goto i
}
goto am
aR:bP=int32(*_u16(a,uint32(d)+4))
s=bP
goto j
aS:W=bQ
goto aT
aU:aU=bR
goto aV
aW:aV=l0+382
goto aX
an:bU=int32(*_u16(a,uint32(t)+4))
u=bU
goto e
ao:Y=bV
goto ap
aq:a0=bW
goto ar
as:a1=b+34
goto at
au:bZ=int32(*_u16(a,uint32(d)+4))
v=bZ
goto g
av:aa=b0
goto aw
ax:a6=b1
goto ay
az:a7=l0+382
goto aA
aB:ba=b4
goto aC
aD:z=2
goto i
aE:b9=Fn35527(m,w,b+28)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
z=ad
goto i
aF:cb=int32(*_u16(a,uint32(x)+4))
y=cb
goto h
aG:ae=cc
goto aH
aI:bf=cd
goto aJ
aK:bg=b+34
goto aL
}
func Fn34204(m*base.Module,l0 int32)int32{a:=m.M
var p,c,q,i,j,d,r,e,s,k,f,t,g,u,b,v int32
var w,l,x,n,o,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,h,ao int32
var ap,aq,ar,as int32
_,_,_,_,_,_,_,_,_,_,_,_,_=y,B,E,J,O,R,W,aa,ad,ai,am,ap,ar
p=m.G0
c=p+ -64
m.G0=c
q=2
*_u16(a,uint32(c)+4)=uint16(q)
*_i32(a,uint32(c))=26254004
i=31
j=l0>>(uint(i)%32)
d=l0^j-j
r=base.I32_div_u_s(d,int32(3600000))
e=r&255
s=base.I32_div_u_s(d,int32(60000))
k=60
f=base.I32_rem_u_s(s&65535,k)
t=base.I32_div_u_s(d,int32(1000))
g=base.I32_rem_u_s(t,k)
u=m.G0
b=u-16
m.G0=b
v=int32(*_u8(a,uint32(c)+4))
if v&1!=0{goto d
}
e:l=0
x= *_i32(a,uint32(c)+8)
n=int32(*_i16(a,uint32(c)+4))
if n<l{goto f
}
o=n>>5
g:y=Fn35518(m,c,l,o,25894852,0,-1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if e|f==0{goto b
}
if int32(uint32(l0)>>(uint(i)%32))!=0{goto h
}
D=43
*_u16(a,uint32(b)+14)=uint16(D)
E=Fn35502(m,c,b+14,0,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i:G=base.I32_rem_u_s(e,int32(100))
H=base.I32_div_u_s(G,int32(10))
I=H|48
*_u16(a,uint32(b)+14)=uint16(I)
J=Fn35502(m,c,b+14,0,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=base.I32_rem_u_s(e,int32(10))
N=L|48
*_u16(a,uint32(b)+14)=uint16(N)
O=Fn35502(m,c,b+14,0,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=58
*_u16(a,uint32(b)+14)=uint16(Q)
R=Fn35502(m,c,b+14,0,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=base.I32_rem_u_s(f,int32(100))
U=base.I32_div_u_s(T,int32(10))
V=U|48
*_u16(a,uint32(b)+14)=uint16(V)
W=Fn35502(m,c,b+14,0,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=base.I32_rem_u_s(f,int32(10))
Z=Y|48
*_u16(a,uint32(b)+14)=uint16(Z)
aa=Fn35502(m,c,b+14,0,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if g==0{goto b
}
ac=58
*_u16(a,uint32(b)+14)=uint16(ac)
ad=Fn35502(m,c,b+14,0,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=base.I32_rem_u_s(g,int32(100))
ag=base.I32_div_u_s(af,int32(10))
ah=ag|48
*_u16(a,uint32(b)+14)=uint16(ah)
ai=Fn35502(m,c,b+14,0,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=base.I32_rem_u_s(g,int32(10))
al=ak|48
*_u16(a,uint32(b)+14)=uint16(al)
am=Fn35502(m,c,b+14,0,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:m.G0=b+16
h=Fn34278(m,136)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if h!=0{goto j
}
c:ar=Fn35521(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
m.G0=c- -64
return h
d:w=2
*_u16(a,uint32(c)+4)=uint16(w)
goto e
f:o=x
goto g
a:return 0
h:A=45
*_u16(a,uint32(b)+14)=uint16(A)
B=Fn35502(m,c,b+14,0,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j:ap=Fn33420(m,h,l0,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
goto c
}
func Fn34303(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,b,C,D,E,F,G,H,I,J,K,t,L,n,N,g int32
var O,P,u,Q,o,R,S,e,i,p,j,T,U,V,W,X int32
var Y,c,v,Z,aa,w,ab,ac,ad,ae,af,x,ag,ah,y,ai int32
var h,aj,z,ak,k,al,A,am,q,an,ao,l int32
var ap,r,f,d,s,aq int64
_,_,_=I,Z,an
B=m.G0
b=B-16
m.G0=b
C= *_i32(a,uint32(l0)+120)
Fn35793(m,C,base.I64_extend_i32_s(l1))
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+120)
F=Fn35790(m,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=32{goto e
}
f: *_i32(a,uint32(b))=0
K= *_i32(a,uint32(l0)+112)
t= *_i32(a,uint32(K)+8)
L= *_i32(a,uint32(t)+4)
*_i32(a,uint32(b)+4)=L
ap= *_i64(a,uint32(t)+8)
*_i64(a,uint32(b)+8)=ap
n= -1
r= -1
g:N= *_i32(a,uint32(l0)+120)
g=Fn35790(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if g!= -1{goto h
}
v=n
s=r
i:Z=Fn32234(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if s<0{l=0
goto c
}
w=1
switch v-w{case 0:goto j
case 1:l=w
goto c
default:}
k:l=0
c:m.G0=b+16
return l
a:return 0
e:H= *_i32(a,uint32(l0)+120)
I=Fn35789(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto f
h:if 65536<=g{goto l
}
u=g
m:Q=Fn34939(m,b,u)
a=m.M
o=Q
n:if o<2{c=n
d=r
goto b
}
R= *_i32(a,uint32(l0)+120)
f=Fn35792(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e= *_i32(a,uint32(b)+8)
i=int32(*_i16(a,uint32(e)))
p=i&65535
if i<0{goto o
}
if uint32(i)<=16447{goto p
}
if uint32(i)<=32703{goto q
}
X=int32(*_u16(a,uint32(e)+4))
Y=int32(*_u16(a,uint32(e)+2))
c=X|Y<<16
d=f
b:if o&1!=0{n=c
r=d
goto g
}
v=c
s=d
goto i
l:P=Fn34939(m,b,(int32(uint32(g)>>10)+55232)&65535)
a=m.M
if P&1==0{o=0
goto n
}
u=g&1023|56320
goto m
o:j=p&32767
if uint32(j)<16384{c=j
d=f
goto b
}
if j==32767{U=int32(*_u16(a,uint32(e)+4))
V=int32(*_u16(a,uint32(e)+2))
c=U|V<<16
d=f
goto b
}
T=int32(*_u16(a,uint32(e)+2))
c=T|j<<16-1073741824
d=f
goto b
p:c=int32(uint32(p)>>6)-1
d=f
goto b
q:W=int32(*_u16(a,uint32(e)+2))
c=W|p<<10&33488896-16842752
d=f
goto b
j:ab= *_i32(a,uint32(l0)+112)
ac= *_i32(a,uint32(ab)+4)
if ac==0{goto k
}
ad= *_i32(a,uint32(l0)+120)
Fn35793(m,ad,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b))=0
af= *_i32(a,uint32(l0)+112)
x= *_i32(a,uint32(af)+4)
ag= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b)+4)=ag
aq= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+8)=aq
ah= *_i32(a,uint32(l0)+120)
y=Fn35789(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if y== -1{goto r
}
h=y
s:if 65536<=h{goto t
}
z=h
u:ak=Fn34939(m,b,z)
a=m.M
k=ak
v:if k&1==0{q=k
goto d
}
al= *_i32(a,uint32(l0)+120)
A=Fn35789(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if A!= -1{h=A
goto s
}
q=k
d:an=Fn32234(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
l=base.B2i32(q!=0)
goto c
r:q=3
goto d
t:aj=Fn34939(m,b,(int32(uint32(h)>>10)+55232)&65535)
a=m.M
if aj&1==0{k=0
goto v
}
z=h&1023|56320
goto u
}
func Fn34365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,an,b,ao,q,ap,aq,ar,as,at,au,av,z,A,r,s int32
var h,l,B,C,D,E,F,G,H,I,J,K,t,u,aw,v int32
var ax,ay,w,az,L,aA,N,n,O,i,P,Q,R,S,e,T int32
var U,x,y,V,aB,W,X,Y,Z,aa,ab,ac,c,d,ad,aC int32
var ae,aD,af,aE,ag,aF,o,aG,aH,aI,aJ,ah,j,ai,aj,ak int32
var al,f,aK,aL,aM,am,aN,aO,p,aP,aQ,aR,k int32
var aS int64
g=0
an=m.G0
b=an-128
m.G0=b
if l5==g{k=g
goto b
}
ao= *_i32(a,uint32(l5))
if 0<ao{k=g
goto b
}
if 0<=l4{goto m
}
n: *_i32(a,uint32(l5))=1
k=g
b:m.G0=b+128
return k
g:q=0
*_i32(a,uint32(b)+124)=q
*_i32(a,uint32(b)+76)=40
*_u16(a,uint32(b)+80)=uint16(q)
*_i32(a,uint32(b)+72)=b+81
if l1==q{goto f
}
ap=int32(*_u8(a,uint32(l1)))
if ap==0{goto f
}
*_i32(a,uint32(b)+8)=l1
aq=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(b)+12)=aq
aS= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b))=aS
Fn35300(m,b+16,l0,b,l5)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn34265(m,b+72,b+16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=int32(*_u8(a,uint32(b)+24))
if at==0{goto f
}
au= *_i32(a,uint32(b)+16)
Fn34280(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f:if l1==0{goto o
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
A=int32(*_u8(a,uint32(l1)))
if A!=0{goto p
}
I=z
q:if I&255!=0{goto r
}
J=0
s:K=J
t:t=K
h:if t==0{goto u
}
am= *_i32(a,uint32(b)+72)
aN=Fn34361(m,8859707,l2,25896736,l1,am,am,l3,l4,l5)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
p=aN
i:aP=int32(*_u8(a,uint32(b)+80))
if aP==0{k=p
goto b
}
aQ= *_i32(a,uint32(b)+72)
Fn34280(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
k=p
goto b
m:if l3!=0{goto g
}
if l4==0{goto g
}
goto n
a:return 0
o:t= -1
goto h
p:r=l1+1
s=25896717
h=z
l=A
v:if h&255==0{goto w
}
if uint32((l-65)&255)<26{goto x
}
B=l
y:C=255
if uint32((h-65)&C)<26{goto z
}
D=h
A:E=B&C-D&255
if E!=0{K=E
goto t
}
F=int32(*_u8(a,uint32(s)))
G=int32(*_u8(a,uint32(r)))
H=1
if G!=0{r=r+H
s=s+H
h=F
l=G
goto v
}
I=F
goto q
w:t=1
goto h
x:B=l|32
goto y
z:D=h|32
goto A
r:J= -1
goto s
u: *_i32(a,uint32(b)+16)=0
u=Fn35658(m,8636814,l2,l5)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
v=Fn35666(m,u,25896725,0,l5)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+72)
w=Fn35660(m,v,ay,0,l5)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
L=Fn35656(m,w,1,b+16,l5)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
N= *_i32(a,uint32(l5))
if 0<N{goto B
}
C:if L!=0{goto D
}
e= *_i32(a,uint32(b)+124)
if e<=l4{goto E
}
*_i32(a,uint32(l5))=15
f=e
c:if w!=0{goto F
}
G:if v!=0{goto H
}
j:if u==0{p=f
goto i
}
Fn35641(m,u)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
p=f
goto i
B:if N!=2{f=g
goto c
}
*_i32(a,uint32(l5))= -127
goto C
D:n= *_i32(a,uint32(b)+16)
if!(n<=l4){*_i32(a,uint32(l5))=15
f=n
goto c
}
if n<=0{goto k
}
O=n<<1
if O==0{goto k
}
base.MemoryCopy(m,l3,L,O)
k:i= *_i32(a,uint32(b)+16)
if l5==0{goto d
}
if i<0{goto d
}
P= *_i32(a,uint32(l5))
if 0<P{goto d
}
if i<l4{goto I
}
if l4==i{goto J
}
R=15
K:S=R
L: *_i32(a,uint32(l5))=S
d:f=i
goto c
I:Q=0
*_u16(a,uint32(l3+i<<1))=uint16(Q)
if P== -124{S=Q
goto L
}
goto d
J:R= -124
goto K
E:T= *_i32(a,uint32(b)+72)
if e<=0{goto l
}
U=e&7
if U==0{goto M
}
x=T
y=l3
V=U
N:aB=int32(*_u8(a,uint32(x)))
*_u16(a,uint32(y))=uint16(aB)
W=y+2
X=1
Y=x+X
Z=V-X
if Z!=0{x=Y
y=W
V=Z
goto N
}
aa=Y
ab=W
ac=e& -8
O:if uint32(e)<8{goto l
}
c=aa
d=ab
ad=ac+8
P:aC=int32(*_u8(a,uint32(c)))
*_u16(a,uint32(d))=uint16(aC)
ae=2
aD=int32(*_u8(a,uint32(c+1)))
*_u16(a,uint32(d+ae))=uint16(aD)
af=4
aE=int32(*_u8(a,uint32(c+ae)))
*_u16(a,uint32(d+af))=uint16(aE)
ag=6
aF=int32(*_u8(a,uint32(c+3)))
*_u16(a,uint32(d+ag))=uint16(aF)
o=8
aG=int32(*_u8(a,uint32(c+af)))
*_u16(a,uint32(d+o))=uint16(aG)
aH=int32(*_u8(a,uint32(c+5)))
*_u16(a,uint32(d+10))=uint16(aH)
aI=int32(*_u8(a,uint32(c+ag)))
*_u16(a,uint32(d+12))=uint16(aI)
aJ=int32(*_u8(a,uint32(c+7)))
*_u16(a,uint32(d+14))=uint16(aJ)
ah=ad-o
if o<ah{c=c+o
d=d+16
ad=ah
goto P
}
l:j= *_i32(a,uint32(b)+124)
if l5==0{goto e
}
if j<0{goto e
}
ai= *_i32(a,uint32(l5))
if 0<ai{goto e
}
if j<l4{goto Q
}
if l4==j{goto R
}
ak=15
S:al=ak
T: *_i32(a,uint32(l5))=al
e:f=j
goto c
M:aa=T
ab=l3
ac=e
goto O
Q:aj=0
*_u16(a,uint32(l3+j<<1))=uint16(aj)
if ai== -124{al=aj
goto T
}
goto e
R:ak= -124
goto S
F:Fn35641(m,w)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto G
H:Fn35641(m,v)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto j
goto j
}
func Fn34913(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,h,u,v,w,c,d,i,j,b,f,k,l,n,x,o int32
var y,z,g,p,q,r,A,s,B,C,e int32
if uint32(l0)<=55295{goto e
}
if uint32(l0)<=65535{goto f
}
if 1114111<uint32(l0){c=3596
goto b
}
if 919551<uint32(l0){c=13540
goto b
}
v=int32(*_u16(a,uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[120])))
w=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&126+v<<1)+uint32(_consts[119])))
c=l0&31+w<<2
b:d=int32(*_u16(a,uint32(c<<1)+uint32(_consts[119])))
if d&8==0{goto g
}
i=int32(uint32(d)>>3)&8190
j=int32(*_i16(a,uint32(i)+uint32(_consts[121])))
if 0<=j{goto c
}
if l1&7==0{goto h
}
if l0==73{goto i
}
if l0!=304{goto c
}
return 105
a:return e
e:t=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[119])))
c=l0&31+t<<2
goto b
f:if uint32(l0)<56320{goto j
}
h=0
k:u=int32(*_u16(a,uint32(int32(uint32(l0)>>4)&268435454+h)+uint32(_consts[119])))
c=l0&31+u<<2
goto b
j:h=640
goto k
g:if d&2==0{e=l0
goto a
}
return l0+base.I32_extend16_s(d)>>7
c:b=j&65535
if b&512!=0{e=l0
goto a
}
f=i+26021906
if b&16!=0{goto l
}
k=0
m:if k==0{goto n
}
l=int32(*_u8(a,uint32(b&15)+uint32(_consts[122])))
n=0
if b&256==n{goto o
}
o=f+l<<2
y=int32(*_u16(a,uint32(o)))
z=int32(*_u16(a,uint32(o)+2))
g=y<<16|z
p:if b&1024!=0{goto q
}
p=g
r:return p+l0
h:if l0==73{goto s
}
if l0==304{e=l0
goto a
}
goto c
s:return 105
i:return 305
d:r=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(q)%32))^int64(int32(-1)))&b)+uint32(_consts[122])))
if b&256==0{goto t
}
s=f+r<<2
B=int32(*_u16(a,uint32(s)))
C=int32(*_u16(a,uint32(s)+2))
e=B<<16|C
goto a
u:if b&1==0{e=l0
goto a
}
q=0
goto d
l:k=d&2
goto m
n:if b&2==0{goto u
}
q=1
goto d
o:x=int32(*_u16(a,uint32(f+l<<1)))
g=x
goto p
q:p=n-g
goto r
t:A=int32(*_u16(a,uint32(f+r<<1)))
return A
}
func Fn35877(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var G,g,o,e,H,p,I,b,h,i,d,q,J,r,s,j int32
var t,K,u,v,L,w,x,N,y,z,A,O,k,l,B,P int32
var C,n,c,D,Q,f,R,E,S,T,F int32
G= *_i32(a,uint32(l2))
if G<=0{goto d
}
e:return
d:if l1<0{goto f
}
g= *_i32(a,uint32(l0)+8)
if g<l1{goto g
}
h:b= *_i32(a,uint32(l0)+4)
if l1<=b{goto i
}
k=(l1-b)&3
if k!=0{goto j
}
n=b
k:if 4294967292<uint32(b-l1){goto a
}
c=n<<2
D=l1-n
l:Q= *_i32(a,uint32(l0)+12)
f=0
*_i32(a,uint32(Q+c))=f
R= *_i32(a,uint32(l0)+12)
E=4
*_i32(a,uint32(R+c+E))=f
S= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(S+c+8))=f
T= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(T+c+12))=f
F=D-E
if F!=0{c=c+16
D=F
goto l
}
a: *_i32(a,uint32(l0)+4)=l1
goto e
f: *_i32(a,uint32(l2))=1
return
g:if 1073741824<=g{goto m
}
o=g<<1
if l1<o{goto n
}
e=l1
o:if 536870912<=uint32(e){goto p
}
H= *_i32(a,uint32(l0)+12)
p=Fn34279(m,H,e<<2)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
if p==0{goto q
}
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(l0)+12)=p
goto h
m: *_i32(a,uint32(l2))=1
return
n:e=o
goto o
p: *_i32(a,uint32(l2))=1
return
c:return
q: *_i32(a,uint32(l2))=7
return
i:if uint32(b)<=uint32(l1){goto a
}
h=b
i=b<<2
r:d=h-1
q= *_i32(a,uint32(l0)+4)
if q<h{goto b
}
J= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(J+d<<2))
s=q-1
if uint32(d)<uint32(s){goto s
}
z=s
t: *_i32(a,uint32(l0)+4)=z
if r==0{goto b
}
A= *_i32(a,uint32(l0)+16)
if A==0{goto b
}
m.T0[A].(func(*base.Module,int32))(m,r)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
b:if l1<d{h=d
i=i-4
goto r
}
goto a
s:j=i
t=d
u:K= *_i32(a,uint32(l0)+12)
u=K+j
v=4
L= *_i32(a,uint32(u))
*_i32(a,uint32(u-v))=L
w=1
x=t+w
N= *_i32(a,uint32(l0)+4)
y=N-w
if x<y{j=j+v
t=x
goto u
}
z=y
goto t
j:l=b<<2
B=k
v:P= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(P+l))=0
C=B-1
if C!=0{l=l+4
B=C
goto v
}
n=k+b
goto k
}
func Fn36231(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var d,e,F,x,l,g,y,G,H,I,h,n,f,J,K,i int32
var o,L,N,z,p,q,r,O,P,j,Q,R,s,S,t,b int32
var A,T,u,U,V,W,X,Y,Z,aa,ab,ac,ad,B,ae,C int32
var v,D,E,w,k,af,ag,ah,c int32
d=0
e=l3
d:F= *_i32(a,uint32(l0)+88)
switch F-1{case 0,1,2:goto h
case 3:goto i
default:t=e
}
j:if t!=0{b=t
goto e
}
return 0
a:return c
c:C=1
v= *_i32(a,uint32(l0)+384)
if v== -1{c=C
goto a
}
D=b-l1
if uint32(D)<uint32(v){goto k
}
E=b-v
l: *_i32(a,uint32(l6))=E
w= *_i32(a,uint32(l0)+380)
if w==0{goto m
}
if uint32(D)<uint32(w){k=l1
goto f
}
k=b-w
f: *_i32(a,uint32(l7))=k
af= *_i32(a,uint32(l0)+68)
ag=Fn36241(m,af,l5,k)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i32(a,uint32(l7))=ag
c=C
goto a
n:return 0
e:A= *_i32(a,uint32(l0)+108)
if A!=512{goto o
}
if l2==b{goto c
}
Z= *_i32(a,uint32(l0)+68)
aa= *_i32(a,uint32(Z)+16)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,b,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if ab!=0{goto c
}
ad= *_i32(a,uint32(l0)+68)
B=Fn36242(m,ad,l5,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if B!=0{e=B
goto d
}
goto n
i:if e==0{c=d
goto a
}
if uint32(e)<uint32(l4){c=d
goto a
}
P= *_i32(a,uint32(l0)+68)
j=e
p:Q=int32(*_u8(a,uint32(j)))
R=int32(*_u8(a,uint32(l0+120+Q)))
if R!=0{b=j
goto e
}
s=Fn36242(m,P,l5,j)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if s==0{c=d
goto a
}
if uint32(l4)<=uint32(s){j=s
goto p
}
c=d
goto a
h:x= *_i32(a,uint32(l0)+68)
l= *_i32(a,uint32(l0)+112)
g= *_i32(a,uint32(l0)+116)
y=l2+(l-g)
if uint32(y)<=uint32(e){goto q
}
h=e
r:if h==0{c=d
goto a
}
if uint32(h)<uint32(l4){c=d
goto a
}
n=l+1
f=h
s:J=int32(*_u8(a,uint32(f)))
K=int32(*_u8(a,uint32(l)))
if J==K{goto t
}
u:r=Fn36242(m,x,l5,f)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if r==0{c=d
goto a
}
if uint32(l4)<=uint32(r){f=r
goto s
}
c=d
goto a
q:G= *_i32(a,uint32(x)+56)
H=m.T0[G].(func(*base.Module,int32,int32)int32)(m,l5,y)
a=m.M
I=m.ExcPending
if I==0{h=H
goto r
}
b:return 0
t:if uint32(g)<=uint32(n){q=n
goto g
}
i=n
o=f+1
v:L=int32(*_u8(a,uint32(i)))
N=int32(*_u8(a,uint32(o)))
if L!=N{q=i
goto g
}
z=1
p=i+z
if uint32(p)<uint32(g){i=p
o=o+z
goto v
}
q=p
g:if q==g{t=f
goto j
}
goto u
o:if A!=32{goto c
}
if l1==b{goto c
}
T= *_i32(a,uint32(l0)+68)
u=Fn36242(m,T,l1,b)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if u==0{goto c
}
V= *_i32(a,uint32(l0)+68)
W= *_i32(a,uint32(V)+16)
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,u,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X==0{e=u
goto d
}
goto c
k:E=l1
goto l
m:k=b
goto f
}
func Fn36458(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,s,t,d,j,u,b,v,k,w,l,x,f,g,n,y int32
var z,A,B,C,D,h,o,E,c,i,F,p,G,H,I,J int32
var e,K,L,N,O,q int32
var P,Q int64
r=m.G0
s=m.G4
if r-s<65536{goto f
}
t=m.G0
d=t-16
m.G0=d
*_i32(a,uint32(d)+12)=l4
*_i32(a,uint32(d)+8)=l3
j=d+8
u=m.G0
b=u-2112
m.G0=b
*_i32(a,uint32(b)+2108)=l1
if 49<=uint32(l1){goto c
}
if base.I32_wrap_i64(int64(base.Ui64(int64(286014822275073))>>(uint(base.I64_extend_i32_u(l1))%64)))&1==0{goto c
}
v=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
q=v
g:m.G0=b+2112
m.G0=d+16
return q
f:base.Wasm_trap_unreachable()
for{}
c:k= *_i32(a,uint32(j)+4)
if k==0{goto h
}
w= *_i32(a,uint32(j))
*_i32(a,uint32(b)+36)=w
*_i32(a,uint32(b)+32)=k
l=Fn37958(m,b+48,2048,9716489,b+32)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
f=l
g=l+(b+48)
i:n=2048-f
y= *_i32(a,uint32(l0)+96)
switch y{case 0,1:goto j
case 2:goto k
default:h=0
}
d: *_i32(a,uint32(b)+44)=f+h
*_i32(a,uint32(b)+40)=b+48
o= *_i32(a,uint32(l0)+128)
if o==0{goto b
}
Fn36457(m,o,b+40,b+2108,l2,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c= *_i32(a,uint32(l0)+128)
i= *_i32(a,uint32(l0)+144)
if i==0{goto e
}
P= *_i64(a,uint32(i)+8)
Q= *_i64(a,uint32(c)+112)
if P==Q{goto e
}
Fn36459(m,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
e:p= *_i32(a,uint32(c)+540)
if p==0{goto b
}
G= *_i32(a,uint32(p)+20)
if G==31{goto l
}
m:I= *_i32(a,uint32(c)+508)
J= *_i32(a,uint32(c)+500)
e=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,c,2080,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if e==0{goto b
}
L= *_i32(a,uint32(c)+540)
base.MemoryCopy(m,e,L,int32(2080))
N= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(e)+16)=N
*_i32(a,uint32(l0)+144)=e
b:O= *_i32(a,uint32(b)+2108)
q=O
goto g
h:f=0
g=b+48
goto i
a:return 0
k: *_i32(a,uint32(b)+16)=l0+16540
C=Fn37958(m,g,n,8621941,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h=C
goto d
j:z=int32(*_u16(a,uint32(l0)+16))
*_i32(a,uint32(b)+4)=z
*_i32(a,uint32(b))=l0+16540
A=Fn37958(m,g,n,9094954,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
h=A
goto d
l:H= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=H+1
goto m
}
func Fn36630(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ae,af,ag,c,ah,ai,aj,F,b,e,v,f,G,H,I,ak int32
var J,K,al,L,l,am,N,w,an,O,r,ao,ap,o,d,aq int32
var ar,as,x,y,P,Q,R,at,S,T,au,s,av,aw,z,g int32
var ax,ay,az,aA,A,B,U,V,W,aB,X,Y,aC,t,aD,aE int32
var C,h,aF,aG,aH,aI,D,i,p,Z,aa,aJ,ab,n,aK,ac int32
var E,aL,ad,u,aM,aN,q,j,aO,aP,aQ,aR,aS,aT int32
var k,aU,aV int64
_,_,_=ai,ar,aO
ae=m.G0
af=m.G4
if ae-af<65536{goto j
}
ag=m.G0
c=ag-1040
m.G0=c
ah= *_i32(a,uint32(l0))
if ah==0{goto f
}
*_i32(a,uint32(c)+12)=l2
ai=Fn36862(m,c+16,1024,l1,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
F=0
*_u8(a,uint32(c)+1039)=uint8(F)
b=Fn38022(m,160)
a=m.M
if b==F{goto f
}
k=0
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
*_i64(a,uint32(b))=k
*_i64(a,uint32(b)+144)=k
*_i64(a,uint32(b)+116)=k
e=0
*_i32(a,uint32(b)+96)=e
*_u8(a,uint32(b)+32)=uint8(e)
*_i64(a,uint32(b)+24)=25769803776
*_i64(a,uint32(b)+128)=k
*_i64(a,uint32(b)+133)=k
*_i64(a,uint32(b)+152)=687194767360
*_i32(a,uint32(b)+124)=e
aU= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+100)=aU
aV= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+108)=aV
v=Fn37997(m,c+16)
a=m.M
f=v+6
if b==e{o=e
goto b
}
if f==0{goto k
}
G= *_i32(a,uint32(b)+148)
H=base.I32_rem_s(G,int32(8))
if H==0{goto l
}
I=8-H
*_i32(a,uint32(b)+148)=I+G
ak= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+152)=ak-I
l:J= *_i32(a,uint32(b)+152)
if uint32(f)<=uint32(J){goto m
}
if 1024<=uint32(f){goto n
}
r=Fn38022(m,2048)
a=m.M
if r==0{o=e
goto b
}
ao= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=r
*_i32(a,uint32(r))=ao
ap= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=ap+2048
*_i32(a,uint32(b)+152)=2040-f
*_i32(a,uint32(b)+148)=v+14
o=8+r
b:d=o
c:if d!=0{goto o
}
p:x=12
y=0
if b==y{z=y
goto g
}
P= *_i32(a,uint32(b)+148)
Q=base.I32_rem_s(P,int32(8))
if Q==0{goto q
}
R=8-Q
*_i32(a,uint32(b)+148)=R+P
at= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+152)=at-R
q:S= *_i32(a,uint32(b)+152)
if uint32(x)<=uint32(S){goto r
}
s=Fn38022(m,2048)
a=m.M
if s==0{z=y
goto g
}
av= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=s
*_i32(a,uint32(s))=av
aw= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=aw+2048
*_i32(a,uint32(b)+152)=2028
*_i32(a,uint32(b)+148)=20
z=8+s
g:g=z
s:if g!=0{goto t
}
u:A=12
B=0
if b==B{C=B
goto h
}
U= *_i32(a,uint32(b)+148)
V=base.I32_rem_s(U,int32(8))
if V==0{goto v
}
W=8-V
*_i32(a,uint32(b)+148)=W+U
aB= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+152)=aB-W
v:X= *_i32(a,uint32(b)+152)
if uint32(A)<=uint32(X){goto w
}
t=Fn38022(m,2048)
a=m.M
if t==0{C=B
goto h
}
aD= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=t
*_i32(a,uint32(t))=aD
aE= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=aE+2048
*_i32(a,uint32(b)+152)=2028
*_i32(a,uint32(b)+148)=20
C=8+t
h:h=C
x:if h!=0{goto y
}
z:D=Fn37997(m,c+16)
a=m.M
i=D+2
p=0
if b==p{q=p
goto d
}
if i==0{goto A
}
Z= *_i32(a,uint32(b)+152)
if uint32(i)<=uint32(Z){goto B
}
if 1024<=uint32(i){goto C
}
u=Fn38022(m,2048)
a=m.M
if u==0{q=p
goto d
}
aM= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=u
*_i32(a,uint32(u))=aM
aN= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=aN+2048
*_i32(a,uint32(b)+152)=2044-i
*_i32(a,uint32(b)+148)=D+6
q=4+u
d:j=q
e: *_i32(a,uint32(b)+128)=j
if j!=0{goto D
}
*_i32(a,uint32(b+128))=9722635
i:aQ= *_i32(a,uint32(b)+104)
aR= *_i32(a,uint32(b)+100)
m.T0[aR].(func(*base.Module,int32,int32))(m,aQ,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn36628(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f:m.G0=c+1040
return
j:base.Wasm_trap_unreachable()
for{}
a:return
k:d=b+140
goto c
m: *_i32(a,uint32(b)+152)=J-f
K= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=K+f
al= *_i32(a,uint32(b)+144)
d=K+al
goto c
n:if 4294967287<uint32(f){o=e
goto b
}
L=v+14
l=Fn38022(m,L)
a=m.M
if l==0{o=e
goto b
}
am= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=am+L
N=l+8
w= *_i32(a,uint32(b)+144)
if w==0{O=0
*_i32(a,uint32(b)+152)=O
*_i32(a,uint32(b)+144)=l
*_i32(a,uint32(l))=O
d=N
goto c
}
an= *_i32(a,uint32(w))
*_i32(a,uint32(l))=an
*_i32(a,uint32(w))=l
d=N
goto c
o:aq=77
*_u8(a,uint32(d)+4)=uint8(aq)
ar=Fn37985(m,d+5,c+16)
a=m.M
as= *_i32(a,uint32(b)+132)
*_i32(a,uint32(d))=as
*_i32(a,uint32(b)+132)=d
goto p
r: *_i32(a,uint32(b)+152)=S-x
T= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=T+x
au= *_i32(a,uint32(b)+144)
g=T+au
goto s
t:ax=83
*_u8(a,uint32(g)+4)=uint8(ax)
ay= *(*int32)(unsafe.Add(a,_consts[124]))
*_i32(a,uint32(g)+5)=ay
az= *(*int32)(unsafe.Add(a,_consts[125]))
*_i32(a,uint32(g)+8)=az
aA= *_i32(a,uint32(b)+132)
*_i32(a,uint32(g))=aA
*_i32(a,uint32(b)+132)=g
goto u
w: *_i32(a,uint32(b)+152)=X-A
Y= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=Y+A
aC= *_i32(a,uint32(b)+144)
h=Y+aC
goto x
y:aF=86
*_u8(a,uint32(h)+4)=uint8(aF)
aG= *(*int32)(unsafe.Add(a,_consts[124]))
*_i32(a,uint32(h)+5)=aG
aH= *(*int32)(unsafe.Add(a,_consts[125]))
*_i32(a,uint32(h)+8)=aH
aI= *_i32(a,uint32(b)+132)
*_i32(a,uint32(h))=aI
*_i32(a,uint32(b)+132)=h
goto z
A:j=b+140
goto e
B: *_i32(a,uint32(b)+152)=Z-i
aa= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=aa+i
aJ= *_i32(a,uint32(b)+144)
j=aa+aJ
goto e
C:if 4294967287<uint32(i){q=p
goto d
}
ab=D+10
n=Fn38022(m,ab)
a=m.M
if n==0{q=p
goto d
}
aK= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=aK+ab
ac=n+8
E= *_i32(a,uint32(b)+144)
if E==0{ad=0
*_i32(a,uint32(b)+152)=ad
*_i32(a,uint32(b)+144)=n
*_i32(a,uint32(n))=ad
j=ac
goto e
}
aL= *_i32(a,uint32(E))
*_i32(a,uint32(n))=aL
*_i32(a,uint32(E))=n
j=ac
goto e
D: *_i32(a,uint32(c))=c+16
aO=Fn36869(m,j,9742251,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto i
goto i
}
func Fn36686(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,Q,R,v,D,E,e,F,G,w,b,n,H,f,I int32
var x,J,S,g,o,T,p,y,q,K,r,h,d,i,z,L int32
var A,N,O,B,C,j,k,s,t,P,u int32
c=0
if l0==c{u=c
goto a
}
l=Fn37997(m,l0)
a=m.M
Q=int32(*_u8(a,uint32(l0)))
if Q!=92{goto d
}
R=int32(*_u8(a,uint32(l0)+1))
if R!=120{goto d
}
v=1
D=int32(uint32(l-2)>>(uint(v)%32))
if uint32(D)<=uint32(v){goto h
}
E=D
i:e=Fn38022(m,E)
a=m.M
if e==0{u=c
goto a
}
F=int32(*_u8(a,uint32(l0)+2))
if F!=0{goto j
}
K=e
k:s=K-e
t=e
e:P=Fn38025(m,t,s+1)
a=m.M
if P==0{goto l
}
*_i32(a,uint32(l1))=s
u=P
a:return u
d:r=Fn38022(m,l+1)
a=m.M
if r==0{u=c
goto a
}
if l==0{s=c
t=r
goto e
}
h=c
d=c
m:i=h+1
z=l0+h
L=int32(*_u8(a,uint32(z)))
if L!=92{B=L
C=i
goto f
}
A=int32(*_u8(a,uint32(l0+i)))
if A==92{goto n
}
if A&252!=48{goto o
}
N=int32(*_u8(a,uint32(z+2)))
if N&248!=48{goto p
}
O=int32(*_u8(a,uint32(z+3)))
if O&248!=48{goto q
}
B=A<<6+N<<3+O+80
C=h+4
f: *_u8(a,uint32(d+r))=uint8(B)
j=C
k=d+1
b:if uint32(j)<uint32(l){h=j
d=k
goto m
}
s=k
t=r
goto e
h:E=v
goto i
j:G=F
w=l0+2
b=e
r:n=w+1
H=G&255
if 126<uint32(H){goto s
}
f=int32(*_u8(a,uint32(n)))
if f==0{goto t
}
I=int32(*_u8(a,uint32(H)+uint32(_consts[126])))
if I==255{goto u
}
x=w+2
if 126<uint32(f){g=x
o=b
goto c
}
J=int32(*_u8(a,uint32(f)+uint32(_consts[126])))
if J==255{g=x
o=b
goto c
}
S=J|I<<4
*_u8(a,uint32(b))=uint8(S)
g=x
o=b+1
c:T=int32(*_u8(a,uint32(g)))
p=T
y=g
q=o
g:if p&255!=0{G=p
w=y
b=q
goto r
}
K=q
goto k
s:g=n
o=b
goto c
t:p=f
y=n
q=b
goto g
u:p=f
y=n
q=b
goto g
n:B=92
C=h+2
goto f
o:j=i
k=d
goto b
p:j=i
k=d
goto b
q:j=i
k=d
goto b
l:Fn38023(m,t)
a=m.M
return 0
}
func Fn36946(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,B,x,q,C,y,r,g,D,h,i,j,k,l,E,n int64
var s,F,G,H,I,J,aI,aJ,aK,K,L,N,aL int64
var O,z,aM,P,Q,aN,aO,R,aP,aQ,aR,aS,aT,S,T,U int32
var V,t,d,W,X,Y,Z,aa,aU,c,aV,ab,aW,aX,aY,ac int32
var ad,ae,af,ag,ah,ai,aZ,a0,a1,a2,aj,b,ak,al,A,am int32
var an,e,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,o,az,u int32
var aA,aB,a3,aC,aD,aE,aF,aG,a4,p,f,a5,v,a6,a7,a8 int32
var aH int32
w= *_i64(a,uint32(l0+56))
if w!=0{O=l0- -64
z=base.I32_wrap_i64(w)
aM=1
*_u8(a,uint32(O+z))=uint8(aM)
if 15<uint64(w+1){}else{P=15-z
if P==0{}else{base.MemoryFill(m,l0+z+65,int32(0),P)
}
}
Q=l0+80
aN=1
*_u8(a,uint32(Q))=uint8(aN)
aO=int32(*_u8(a,uint32(Q)))
if aO!=0{R=0
}else{R=16777216
}
aP= *_i32(a,uint32(l0+36))
aQ= *_i32(a,uint32(l0+32))
aR= *_i32(a,uint32(l0+28))
aS= *_i32(a,uint32(l0+24))
aT= *_i32(a,uint32(l0+20))
S= *_i32(a,uint32(l0+16))
T= *_i32(a,uint32(l0+12))
B=base.I64_extend_i32_u(T)
U= *_i32(a,uint32(l0+8))
x=base.I64_extend_i32_u(U)
V= *_i32(a,uint32(l0+4))
q=base.I64_extend_i32_u(V)
t=5
C=base.I64_extend_i32_u(U*t)
y=base.I64_extend_i32_u(T*t)
r=base.I64_extend_i32_u(S*t)
g=int64(*_u32(a,uint32(l0)))
d=O
D=16
W=aT
X=aP
Y=aQ
Z=aR
aa=aS
for{aU= *_i32(a,uint32(d+3))
c=67108863
h=base.I64_extend_i32_u(int32(uint32(aU)>>2)&c+aa)
aV= *_i32(a,uint32(d))
i=base.I64_extend_i32_u(aV&c+W)
ab=6
aW= *_i32(a,uint32(d+ab))
j=base.I64_extend_i32_u(int32(uint32(aW)>>4)&c+Z)
aX= *_i32(a,uint32(d+9))
k=base.I64_extend_i32_u(int32(uint32(aX)>>(uint(ab)%32))+Y)
aY= *_i32(a,uint32(d+12))
l=base.I64_extend_i32_u(X+R+int32(uint32(aY)>>8))
E=h*r+i*g+j*y+k*C+l*base.I64_extend_i32_u(V*t)
n=26
s=4294967295
F=h*g+i*q+j*r+k*y+l*C+int64(uint64(E)>>(uint(n)%64))&s
G=h*q+i*x+j*g+k*r+l*y+int64(uint64(F)>>(uint(n)%64))&s
H=h*x+i*B+j*q+k*g+l*r+int64(uint64(G)>>(uint(n)%64))&s
I=h*B+i*base.I64_extend_i32_u(S)+j*x+k*q+l*g+int64(uint64(H)>>(uint(n)%64))&s
ac=base.I32_wrap_i64(int64(uint64(I)>>(uint(n)%64)))*5+base.I32_wrap_i64(E)&c
ad=int32(uint32(ac)>>26)+base.I32_wrap_i64(F)&c
ae=base.I32_wrap_i64(G)&c
af=base.I32_wrap_i64(H)&c
ag=base.I32_wrap_i64(I)&c
ah=ac&c
J=D-16
if 15<uint64(J){d=d+16
D=J
W=ah
X=ag
Y=af
Z=ae
aa=ad
continue
}
break
break
}
*_i32(a,uint32(l0+36))=ag
*_i32(a,uint32(l0+32))=af
*_i32(a,uint32(l0+28))=ae
*_i32(a,uint32(l0+24))=ad
*_i32(a,uint32(l0+20))=ah
}else{}
aI=int64(*_u32(a,uint32(l0+52)))
aJ=int64(*_u32(a,uint32(l0+48)))
aK=int64(*_u32(a,uint32(l0+44)))
ai=20
aZ= *_i32(a,uint32(l0+ai))
a0= *_i32(a,uint32(l0+36))
a1= *_i32(a,uint32(l0+32))
a2= *_i32(a,uint32(l0+28))
aj= *_i32(a,uint32(l0+24))
b=26
ak=a2+int32(uint32(aj)>>(uint(b)%32))
al=a1+int32(uint32(ak)>>(uint(b)%32))
A=a0+int32(uint32(al)>>(uint(b)%32))
am=5
an=aZ+int32(uint32(A)>>(uint(b)%32))*am
e=67108863
ao=an&e
ap=ao+am
aq=aj&e+int32(uint32(an)>>(uint(b)%32))
ar=int32(uint32(ap)>>(uint(b)%32))+aq
as=ak&e
at=int32(uint32(ar)>>(uint(b)%32))+as
au=al&e
av=int32(uint32(at)>>(uint(b)%32))+au
aw=int32(uint32(av)>>(uint(b)%32))+A&e
ax=aw-67108864
ay=31
o=ax>>(uint(ay)%32)
az=int32(uint32(ax)>>(uint(ay)%32))-1
u=az&e
aA=o&aq|u&ar
aB=aA<<(uint(b)%32)|(u&ap|o&ao)
a3= *_i32(a,uint32(l0+40))
aC=aB+a3
*_i32(a,uint32(l1))=aC
aD=o&as|u&at
K=base.I64_extend_i32_u(base.B2i32(uint32(aC)<uint32(aB)))+(aK+base.I64_extend_i32_u(int32(uint32(aA)>>6)|aD<<(uint(ai)%32)))
*_u32(a,uint32(l1+4))=uint32(K)
aE=8
aF=o&au|u&av
aG=12
L=32
N=aJ+base.I64_extend_i32_u(aF<<14|int32(uint32(aD)>>(uint(aG)%32)))+int64(uint64(K)>>(uint(L)%64))
*_u32(a,uint32(l1+aE))=uint32(N)
aL=aI+base.I64_extend_i32_u((az&aw|o&A)<<(uint(aE)%32)|int32(uint32(aF)>>18))+int64(uint64(N)>>(uint(L)%64))
*_u32(a,uint32(l1+aG))=uint32(aL)
a4=m.G0
p=a4-16
*_i32(a,uint32(p)+12)=l0
f=0
for{a5= *_i32(a,uint32(p)+12)
v=0
*_u8(a,uint32(a5+f))=uint8(v)
a6= *_i32(a,uint32(p)+12)
*_u8(a,uint32(a6+f+1))=uint8(v)
a7= *_i32(a,uint32(p)+12)
*_u8(a,uint32(a7+f+2))=uint8(v)
a8= *_i32(a,uint32(p)+12)
*_u8(a,uint32(a8+f+3))=uint8(v)
aH=f+4
if 88!=aH{f=aH
continue
}
break
break
}
return
}
func Fn37215(m*base.Module,l0 int32,l1 int32){a:=m.M
var aY,aZ,a0,c,z,ac,a1,A,B,a2,ad,a3,C,ae,a4,D int32
var E,a5,n,o,af,ag,ah,a6,ai,aj,a7,g,ak,a8,a9,ba int32
var F,bb,bc,bd,be,e,p,q,bf,bg,al,r,am,an,bh,ao int32
var bi,bj,bk,G,ap,bl,bm,s,bn,bo,bp,H,I,aq,bq,J int32
var br,K,bs,b,h,ar,L,N,as,bt,at,t,au,O,P,av int32
var bu,aw,u,Q,ax,bv,f,ay,R,az,S,T,aA,bw,aB,v int32
var bx,aC,U,aD,V,W,aE,by,aF,w,aG,aH,i,aI,aJ,X int32
var aK,aL,aM,bz,d,aN,j,aO,bA,aP,k,aQ,Y,Z,aR,bB int32
var aS,x,aT,aa,ab,aU,bC,aV,y,aW,l,bD,bE,bF,bG,bH int32
var aX,bI,bJ,bK int32
aY=m.G0
aZ=m.G4
if aY-aZ<65536{goto x
}
a0=m.G0
c=a0-16
m.G0=c
if l1!=1{goto y
}
ad= *_i32(a,uint32(l0)+16)
if ad!=0{goto z
}
A:C=0
if l0==C{D=C
goto m
}
ae= *_i32(a,uint32(l0)+12)
if ae==0{D=C
goto m
}
a4= *_i32(a,uint32(ae)+100)
D=a4
m:E=0
Fn37099(m,D,E,E,9756331,E)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
n:m.G0=c+16
return
x:base.Wasm_trap_unreachable()
for{}
y:z=0
if l0==z{A=z
goto o
}
ac= *_i32(a,uint32(l0)+12)
if ac==0{A=z
goto o
}
a1= *_i32(a,uint32(ac)+100)
A=a1
o:B=0
Fn37099(m,A,B,B,9755458,B)
a=m.M
a2=m.ExcPending
if a2==0{*_i32(a,uint32(l0)+8)=12
goto n
}
a:return
B:n=0
if l0==n{g=n
goto p
}
o= *_i32(a,uint32(l0)+20)
if o<=0{g=n
goto p
}
af=1
ag=o-af
*_i32(a,uint32(l0)+20)=ag
ah= *_i32(a,uint32(l0)+28)
if o!=af{goto C
}
ai=n
D: *_i32(a,uint32(l0)+16)=ai
aj=ah+ag<<2
a7= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=0
g=a7
p:ak= *_i32(a,uint32(g)+24)
if ak==0{goto E
}
F=Fn15347(m,ak,c+12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if F==0{goto F
}
e= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(c)+12)
q=0
if e==q{s=q
goto e
}
if p==0{s=q
goto e
}
bf=Fn15581(m,p,8792038)
a=m.M
if bf!=0{s=8994066
goto e
}
bg= *_i32(a,uint32(e)+56)
if bg==0{goto q
}
al= *_i32(a,uint32(e)+60)
if al<=0{goto q
}
r=0
am=al
an=q
G:bh= *_i32(a,uint32(e)+56)
ao= *_i32(a,uint32(bh+r))
if ao!=0{goto H
}
G=am
I:ap=an+1
if ap<G{r=r+4
am=G
an=ap
goto G
}
q:bl= *_i32(a,uint32(e)+88)
bm=Fn15177(m,bl,p)
a=m.M
s=bm
e:H=s
J:if H!=0{b=F
h=H
goto r
}
I=0
if l0==I{J=I
goto s
}
aq= *_i32(a,uint32(l0)+12)
if aq==0{J=I
goto s
}
bq= *_i32(a,uint32(aq)+100)
J=bq
s:br= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c))=br
K=0
Fn37099(m,J,K,K,9763329,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
b=F
h=K
r:ar=8772801
if h==ar{goto K
}
if h==0{goto L
}
L=h
N=ar
M:as=int32(*_u8(a,uint32(L)))
bt=int32(*_u8(a,uint32(N)))
if as!=bt{goto N
}
at=1
if as!=0{L=L+at
N=N+at
goto M
}
t=1
f:if t==0{l=9844351
goto c
}
au=8651239
if b==au{goto O
}
if b==0{goto P
}
O=b
P=au
Q:av=int32(*_u8(a,uint32(O)))
bu=int32(*_u8(a,uint32(P)))
if av!=bu{goto R
}
aw=1
if av!=0{O=O+aw
P=P+aw
goto Q
}
u=1
g:if u!=0{goto S
}
aQ=8742621
if b==aQ{goto T
}
if b==0{goto U
}
Y=b
Z=aQ
V:aR=int32(*_u8(a,uint32(Y)))
bB=int32(*_u8(a,uint32(Z)))
if aR!=bB{goto W
}
aS=1
if aR!=0{Y=Y+aS
Z=Z+aS
goto V
}
x=1
h:if x!=0{l=9433393
goto c
}
aT=8785545
if b==aT{goto X
}
if b==0{goto Y
}
aa=b
ab=aT
Z:aU=int32(*_u8(a,uint32(aa)))
bC=int32(*_u8(a,uint32(ab)))
if aU!=bC{goto aa
}
aV=1
if aU!=0{aa=aa+aV
ab=ab+aV
goto Z
}
y=1
i:if y!=0{goto ab
}
aW=9844351
ac:l=aW
c:bD=Fn16175(m,l)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn16145(m,l0,bD)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if b!=0{goto ad
}
t:aX= *_i32(a,uint32(c)+12)
if aX==0{goto u
}
bI= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[bI].(func(*base.Module,int32))(m,aX)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
u:Fn16142(m,g)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto n
z:a3= *_i32(a,uint32(ad))
if a3==4{goto B
}
goto A
C:a6= *_i32(a,uint32(ah+o<<2-8))
ai=a6
goto D
E:a8=Fn16175(m,9844351)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn16145(m,l0,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto u
F:bc= *_i32(a,uint32(g)+24)
bd=Fn15578(m,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
b=bd
h=0
goto r
ae:bn= *_i32(a,uint32(e)+56)
bo= *_i32(a,uint32(bn+r))
bp= *_i32(a,uint32(bo)+8)
H=bp
goto J
H:bi= *_i32(a,uint32(ao)+12)
bj=Fn15581(m,bi,p)
a=m.M
if bj!=0{goto ae
}
bk= *_i32(a,uint32(e)+60)
G=bk
goto I
K:t=1
goto f
L:t=0
goto f
N:t=0
goto f
O:u=1
goto g
P:u=0
goto g
R:u=0
goto g
S:Q=0
if l0==Q{f=Q
goto v
}
ax= *_i32(a,uint32(l0)+12)
if ax==0{f=Q
goto v
}
bv= *_i32(a,uint32(ax)+100)
f=bv
v:if f==0{goto b
}
ay= *_i32(a,uint32(f)+100)
if ay==0{goto b
}
R= *_i32(a,uint32(ay)+8)
az=8955414
if R==az{goto af
}
if R==0{goto ag
}
S=R
T=az
ah:aA=int32(*_u8(a,uint32(S)))
bw=int32(*_u8(a,uint32(T)))
if aA!=bw{goto ai
}
aB=1
if aA!=0{S=S+aB
T=T+aB
goto ah
}
v=1
j:if v==0{goto b
}
bx= *_i32(a,uint32(f)+100)
aC= *_i32(a,uint32(bx)+20)
if aC==0{goto b
}
U= *_i32(a,uint32(aC)+8)
aD=8894421
if U==aD{goto aj
}
if U==0{goto ak
}
V=U
W=aD
al:aE=int32(*_u8(a,uint32(V)))
by=int32(*_u8(a,uint32(W)))
if aE!=by{goto am
}
aF=1
if aE!=0{V=V+aF
W=W+aF
goto al
}
w=1
k:if w==0{goto b
}
aG= *_i32(a,uint32(f))
if aG==0{goto b
}
aH= *_i32(a,uint32(aG)+16)
if aH==0{goto b
}
i= *_i32(a,uint32(aH)+72)
if i==0{goto b
}
aI=8807574
aJ=0
if i==aJ{goto l
}
X=Fn37997(m,aI)
a=m.M
if X<=0{goto an
}
aK=int32(*_u8(a,uint32(i)))
if aK==0{goto l
}
aL=0
if aL<X{goto ao
}
aM=aL
ap:bz=int32(*(*uint8)(unsafe.Add(a,_consts[128])))
d=i
aN=aK
aq:if aN&255!=bz{goto w
}
if d==aI{goto ar
}
j=0
as:aO=int32(*_u8(a,uint32(d+j)))
bA=int32(*_u8(a,uint32(j)+uint32(_consts[128])))
if aO!=bA{goto w
}
if j==aM-1{goto at
}
if aO!=0{j=j+1
goto as
}
k=d
d:if k!=0{l=9529622
goto c
}
b:l=8497670
goto c
af:v=1
goto j
ag:v=0
goto j
ai:v=0
goto j
aj:w=1
goto k
ak:w=0
goto k
am:w=0
goto k
l:k=aJ
goto d
an:k=i
goto d
ao:aM=X
goto ap
w:aP=int32(*_u8(a,uint32(d)+1))
if aP!=0{d=d+1
aN=aP
goto aq
}
goto l
ar:k=d
goto d
at:k=d
goto d
T:x=1
goto h
U:x=0
goto h
W:x=0
goto h
X:y=1
goto i
Y:y=0
goto i
aa:y=0
goto i
ab:aW=9437675
goto ac
ad:bG= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[bG].(func(*base.Module,int32))(m,b)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto t
goto t
}
func Fn37277(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,J,K,L,b,N,O,c,P,Q,R,S,T,U,e,V int32
var u,l,W,i,X,v,Y,d,Z,w,x,y,n,z,j,aa int32
var k,ab,A,ac,o,p,q,r,B,ad,C,g,ae,h,D,af int32
var s,E,ag,F,t,ah,ai,aj,G,H,f,ak,al,am,an,ao int32
var ap int32
I=m.G0
J=m.G4
if I-J<65536{goto k
}
K=m.G0
m.G0=K-32
if l1!=2{goto l
}
b=Fn16153(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l0)+8)
if O!=0{goto c
}
c=Fn16153(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0)+8)
if Q!=0{goto m
}
if b==0{f=c
goto d
}
S= *_i32(a,uint32(b))
if S==0{f=c
goto d
}
T= *_i32(a,uint32(b)+8)
if T==0{f=c
goto d
}
U= *(*int32)(unsafe.Add(a,_consts[129]))
e=m.T0[U].(func(*base.Module,int32)int32)(m,12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if e!=0{goto n
}
H=0
o:f=H
d:if c!=f{goto p
}
i:Fn16157(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn16165(m,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn16145(m,l0,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c:ap=m.G0
m.G0=ap+32
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn16139(m,l0,12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
goto c
a:return
m:Fn16157(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
n:u=0
*_i32(a,uint32(e)+8)=u
*_i64(a,uint32(e))=0
if c==u{goto b
}
l= *_i32(a,uint32(c))
if l==0{goto b
}
W= *_i32(a,uint32(c)+8)
if W==0{goto b
}
if l<=0{goto b
}
i=0
q:X= *_i32(a,uint32(c))
if X<=i{t=0
goto j
}
v=0
Y= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(Y+i<<2))
if d==v{t=v
goto j
}
Z= *_i32(a,uint32(d)+4)
if Z!=18{goto r
}
x= *_i32(a,uint32(b))
if x<=0{goto g
}
y=0
n=y
z=y
j=x
s:aa= *_i32(a,uint32(b)+8)
k= *_i32(a,uint32(aa+n))
ab= *_i32(a,uint32(k)+4)
if ab!=18{h=j
goto h
}
if d==k{goto e
}
A= *_i32(a,uint32(d))
if A==0{h=j
goto h
}
ac= *_i32(a,uint32(k))
if ac!=A{h=j
goto h
}
o= *_i32(a,uint32(d)+12)
p= *_i32(a,uint32(k)+12)
if o==p{goto t
}
if o==0{goto u
}
if p==0{goto v
}
q=o
r=p
w:B=int32(*_u8(a,uint32(q)))
ad=int32(*_u8(a,uint32(r)))
if B!=ad{goto x
}
C=1
if B!=0{q=q+C
r=r+C
goto w
}
g=1
f:if g!=0{goto e
}
ae= *_i32(a,uint32(b))
h=ae
h:D=z+1
if D<h{n=n+4
z=D
j=h
goto s
}
g:t=d
j:ah=Fn16161(m,e,t)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if 0<=ah{goto e
}
Fn16157(m,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f=0
goto d
b:H=e
goto o
e:G=i+1
if G!=l{i=G
goto q
}
goto b
y:af= *_i32(a,uint32(b)+8)
s=af
E=w
z:ag= *_i32(a,uint32(s))
if ag==d{goto e
}
F=E-1
if F!=0{s=s+4
E=F
goto z
}
goto g
r:w= *_i32(a,uint32(b))
if 0<w{goto y
}
goto g
t:g=1
goto f
u:g=0
goto f
v:g=0
goto f
x:g=0
goto f
p:Fn16157(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto i
goto i
}
func Fn37342(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,b,h,p,D,q,i,j,r,v,E,w,c,s,x,k int32
var y,t,z,u,F,l,G,H,d,I,n,J,K,e,A,L int32
var N,f,O,P,g,Q,B,R,S,T,o,U,V int32
C=m.G0
b=C-112
h= *_i32(a,uint32(l2)+4)
if 0<h{goto a
}
p= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(p){goto a
}
*_i32(a,uint32(l0))=p+1
D=45
*_u8(a,uint32(p))=uint8(D)
a:if h<=0{goto d
}
q=h
e:if q<=0{goto f
}
i=q
j=0
g:r=10
v=base.I32_div_u_s(i,r)
E=i-v*r|48
*_u8(a,uint32(j+b))=uint8(E)
w=j+1
if uint32(i)<uint32(r){goto h
}
if uint32(j)<98{i=v
j=w
goto g
}
h:c=b+w
i:if 3<c-b{goto j
}
s=b|4
x=s-c
if x==0{k=s
goto b
}
base.MemoryFill(m,c,int32(48),x)
k=s
b:if uint32(k)<=uint32(b){goto c
}
y=k
k:t= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(t){goto c
}
z=1
u=y-z
F=int32(*_u8(a,uint32(u)))
*_i32(a,uint32(l0))=t+z
*_u8(a,uint32(t))=uint8(F)
if uint32(b)<uint32(u){y=u
goto k
}
c:l= *_i32(a,uint32(l0))
if uint32(l)<uint32(l1){goto l
}
d=l
m:I= *_i32(a,uint32(l2)+8)
n=I&15
if uint32(d)<uint32(l1){goto n
}
e=d
o:if uint32(e)<uint32(l1){goto p
}
f=e
q:if uint32(f)<uint32(l1){goto r
}
g=f
s:Q= *_i32(a,uint32(l2)+8)
B=int32(uint32(Q)>>4)&31
if uint32(g)<uint32(l1){goto t
}
o=g
u:if uint32(o)<uint32(l1){goto v
}
w:return
d:q=1-h
goto e
f:c=b
goto i
j:k=c
goto b
l: *_i32(a,uint32(l0))=l+1
G=45
*_u8(a,uint32(l))=uint8(G)
H= *_i32(a,uint32(l0))
d=H
goto m
n: *_i32(a,uint32(l0))=d+1
J=base.B2i32(9<uint32(n))|48
*_u8(a,uint32(d))=uint8(J)
K= *_i32(a,uint32(l0))
e=K
goto o
p: *_i32(a,uint32(l0))=e+1
if uint32(n)<10{goto x
}
A=n+246
y:L=A|48
*_u8(a,uint32(e))=uint8(L)
N= *_i32(a,uint32(l0))
f=N
goto q
x:A=n
goto y
r: *_i32(a,uint32(l0))=f+1
O=45
*_u8(a,uint32(f))=uint8(O)
P= *_i32(a,uint32(l0))
g=P
goto s
t: *_i32(a,uint32(l0))=g+1
R=base.I32_div_u_s(B,int32(10))
S=R|48
*_u8(a,uint32(g))=uint8(S)
T= *_i32(a,uint32(l0))
o=T
goto u
v: *_i32(a,uint32(l0))=o+1
U=base.I32_rem_u_s(B,int32(10))
V=U|48
*_u8(a,uint32(o))=uint8(V)
goto w
}
func Fn37611(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var s,t,f,N,g,u,h,c,e,O,P,Q,R,S,i,a int32
var v,d,w,T,x,y,U,z,A,j,k,V,B,l,W,n int32
var C,D,E,o,F,G,p,q,H,r,I,J,K,L int32
s=0
if 5<=uint32(l4){goto c
}
L=s
d:return L
c:t=l1+5
f=l4-4
N= *(*int32)(unsafe.Add(b,uint32(l0)))
g=0
u=s
h=N
e:c=u
f:e=l3+c
O=int32(*(*uint8)(unsafe.Add(b,uint32(e))))
if O&254==232{a=c
goto a
}
P=int32(*(*uint8)(unsafe.Add(b,uint32(e+1))))
if P&254!=232{goto g
}
a=c+1
a:if uint32(f)<=uint32(a){goto h
}
v=a-g
if uint32(v)<=3{goto i
}
d=0
j:w=a+4
T=int32(*(*uint8)(unsafe.Add(b,uint32(l3+w))))
x=1
if uint32(x)<uint32((T+x)&255){goto b
}
if d==0{goto k
}
if 4<uint32(d){goto b
}
if d==3{goto b
}
j=1
k=l3+a+j
V=int32(*(*uint8)(unsafe.Add(b,uint32(k+int32(uint32(d)>>(uint(j)%32))))))
if uint32((V+j)&255)<2{goto b
}
B=a+t
if l2!=0{goto l
}
l=0-B
m:W= *(*int32)(unsafe.Add(b,uint32(k)))
n=l+W
C=d<<2&24
D=1
if(int32(uint32(n)>>(uint(C)%32))+D)&254!=0{goto n
}
E=l+(n^(int32(256)<<(uint(C)%32)-D))
o:o=E
F=k
p: *(*int32)(unsafe.Add(b,uint32(F)))=0-o&16777216|o&33554431
G=w
p=d
q:q=G+1
if uint32(q)<uint32(f){g=a
u=q
h=p
goto e
}
H=a
r=q
I=p
r:J=r-H
if uint32(J)<=3{goto s
}
K=0
t: *(*int32)(unsafe.Add(b,uint32(l0)))=K
L=r
goto d
u:a=c+4
goto a
v:a=c+3
goto a
w:a=c+2
goto a
g:Q=int32(*(*uint8)(unsafe.Add(b,uint32(e+2))))
if Q&254==232{goto w
}
R=int32(*(*uint8)(unsafe.Add(b,uint32(e+3))))
if R&254==232{goto v
}
S=int32(*(*uint8)(unsafe.Add(b,uint32(e+4))))
if S&254==232{goto u
}
i=c+5
if uint32(i)<uint32(f){c=i
goto f
}
a=i
goto a
h:H=g
r=f
I=h
goto r
i:d=int32(uint32(h)>>(uint(v)%32))
goto j
b:G=a
p=d|8
goto q
k:y=l3+a
U= *(*int32)(unsafe.Add(b,uint32(y)+1))
z=a+t
if l2!=0{goto x
}
A=0-z
y:o=U+A
F=y+1
goto p
x:A=z
goto y
l:l=B
goto m
n:E=n
goto o
s:K=int32(uint32(I)>>(uint(J)%32))
goto t
}
func Fn38001(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,K,L,r,s,h,N,t,O,u,v,i,P,w,Q,j int32
var x,k,R,y,S,z,T,b,c,d,g,ad,A,l,n,B int32
var U,C,V,W,D,o,p,E,X,Y,Z,F,q,G,aa,H int32
var ab,ac,I,e,f int32
if(l0^l1)&3!=0{goto h
}
J=0
K=base.B2i32(l2!=J)
if l1&3==J{goto i
}
if l2==0{goto j
}
L=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0))=uint8(L)
if L==0{goto k
}
r=1
s=l0+r
h=l2-r
N=0
t=l1+r
if t&3==N{goto c
}
if h==0{goto c
}
O=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(s))=uint8(O)
if O==0{e=h
f=s
goto a
}
u=2
v=l0+u
i=l2-u
P=0
w=l1+u
if w&3==P{goto d
}
if i==0{goto d
}
Q=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(Q)
if Q==0{e=i
f=v
goto a
}
j=3
x=l0+j
k=l2-j
R=0
y=l1+j
if y&j==R{goto e
}
if k==0{goto e
}
S=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(x))=uint8(S)
if S==0{e=k
f=x
goto a
}
z=4
T=l2-z
b=T
c=l0+z
d=l1+z
g=base.B2i32(T!=0)
b:if g==0{I=c
goto f
}
ad=int32(*_u8(a,uint32(d)))
if ad==0{goto l
}
if uint32(b)<4{o=b
p=c
E=d
goto g
}
A=b
l=c
n=d
m:B= *_i32(a,uint32(n))
U= -2139062144
if(16843008-B|B)&U!=U{X=A
Y=l
Z=n
goto n
}
*_i32(a,uint32(l))=B
C=4
V=l+C
W=n+C
D=A-C
if 3<uint32(D){A=D
l=V
n=W
goto m
}
o=D
p=V
E=W
g:if o==0{I=p
goto f
}
X=o
Y=p
Z=E
n:F=X
q=Y
G=Z
o:aa=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(q))=uint8(aa)
if aa==0{goto p
}
H=1
ab=q+H
ac=F-H
if ac!=0{F=ac
q=ab
G=G+H
goto o
}
I=ab
f:e=0
f=I
a:if e!=0{goto q
}
r:return l0
h:o=l2
p=l0
E=l1
goto g
i:b=l2
c=l0
d=l1
g=K
goto b
j:b=l2
c=l0
d=l1
g=K
goto b
k:e=l2
f=l0
goto a
c:b=h
c=s
d=t
g=base.B2i32(h!=N)
goto b
d:b=i
c=v
d=w
g=base.B2i32(i!=P)
goto b
e:b=k
c=x
d=y
g=base.B2i32(k!=R)
goto b
l:e=b
f=c
goto a
p:e=F
f=q
goto a
q:base.MemoryFill(m,f,int32(0),e)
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
