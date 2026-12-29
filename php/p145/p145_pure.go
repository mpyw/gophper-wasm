//go:build !arm64 && !amd64

package p145
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p144"
"unsafe"
)
func Fn655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var z,o,p,A,B,b,q,C,aa,c,ab,l,ac,ad,D,ae int32
var af,t,E,ag,F,ah,G,ai,f,aj,ak,H,I,J,i,K int32
var al,L,u,v,e,w,x,N,O,d,am,n,an,ao,P,ap int32
var aq,y,Q,R,ar,S,as,T,U,at,g,au,av,aw,ax,V int32
var ay,r,az,aA,W,h,j,s,X,Y,k,aB,Z int32
z= *_i32(a,uint32(l0))
o=z+1
if l3!=125{b=o
goto d
}
if uint32(l1)<=uint32(o){b=o
goto d
}
p=o
j:A=int32(*_u8(a,uint32(p)))
if base.B2i32(A!=32)&base.B2i32(A!=9)!=0{b=p
goto d
}
B=p+1
if B!=l1{p=B
goto j
}
b=l1
d:q=int32(*_u8(a,uint32(z)))
if uint32(l1)<=uint32(b){goto k
}
*_i32(a,uint32(l5))=b
aa= *_i32(a,uint32(l8)+28)
*_i32(a,uint32(l4))=b-aa
if l2==0{goto f
}
if q==42{goto f
}
c=int32(*_u8(a,uint32(b)))
if uint32(c)<192{f=c
goto a
}
ab=int32(*_u8(a,uint32(b)+1))
l=ab&63
if c&32==0{goto l
}
if c&16==0{goto m
}
if c&8==0{goto n
}
af=int32(*_u8(a,uint32(b)+4))
t=63
E=af&t
ag=int32(*_u8(a,uint32(b)+3))
F=ag&t
ah=int32(*_u8(a,uint32(b)+2))
G=ah&t
if c&4==0{goto o
}
ai=int32(*_u8(a,uint32(b)+5))
f=ai&63|(c<<30&1073741824|l<<24|G<<18|F<<12|E<<6)
a:aj=int32(*_u16(a,uint32(int32(uint32(f)>>6)&33554430)+uint32(_consts[0])))
ak=int32(*_u16(a,uint32(aj<<8+10300960+f&127<<1)))
H=int32(*_u8(a,uint32(ak*12)+uint32(_consts[1])))
if H!=13{goto p
}
*_i32(a,uint32(l7))=144
*_i32(a,uint32(l0))=b
return 0
k:if q!=42{goto q
}
C=160
r: *_i32(a,uint32(l7))=C
*_i32(a,uint32(l0))=b
return 0
q:C=162
goto r
b:j=h+b
if 129<=h{goto s
}
*_i32(a,uint32(l6))=h
if q!=42{goto t
}
Z=j
u: *_i32(a,uint32(l0))=Z
return 1
v:h=N+i
goto b
f:if q==42{goto g
}
ax=int32(*_u8(a,uint32(b)))
if 9<uint32((ax-48)&255){goto g
}
*_i32(a,uint32(l7))=144
*_i32(a,uint32(l0))=b
return 0
l:f=c<<6&1984|l
goto a
m:ac=int32(*_u8(a,uint32(b)+2))
f=ac&63|(c<<12&61440|l<<6)
goto a
n:ad=int32(*_u8(a,uint32(b)+3))
D=63
ae=int32(*_u8(a,uint32(b)+2))
f=ad&D|(c<<18&1835008|l<<12|ae&D<<6)
goto a
o:f=c<<24&50331648|l<<18|G<<12|F<<6|E
goto a
p:I=H
J=f
i=0
w:K=I&255
if K==13{goto h
}
if J==95{goto h
}
al= *_i32(a,uint32(K<<2)+uint32(_consts[2]))
if al!=1{h=i
goto b
}
h:L=i+1
if uint32(l1)<=uint32(b+L){h=L
goto b
}
u=1
v=b
x:e=v+i
w=int32(*_i8(a,uint32(e+1)))
if w< -64{goto y
}
d=w&255
if uint32(w)<4294967232{g=d
goto c
}
am=int32(*_u8(a,uint32(e+2)))
n=am&63
if d&32==0{g=d<<6&1984|n
goto c
}
if d&16==0{goto z
}
if d&8==0{goto A
}
aq=int32(*_u8(a,uint32(e+5)))
y=63
Q=aq&y
R=4
ar=int32(*_u8(a,uint32(e+R)))
S=ar&y
as=int32(*_u8(a,uint32(e+3)))
T=as&y
if d&R==0{g=d<<24&50331648|n<<18|T<<12|S<<6|Q
goto c
}
U=6
at=int32(*_u8(a,uint32(e+U)))
g=at&63|(d<<30&1073741824|n<<24|T<<18|S<<12|Q<<(uint(U)%32))
c:au=int32(*_u16(a,uint32(int32(uint32(g)>>6)&33554430)+uint32(_consts[0])))
av=int32(*_u16(a,uint32(au<<8+10300960+g&127<<1)))
aw=int32(*_u8(a,uint32(av*12)+uint32(_consts[1])))
I=aw
J=g
i=u+i
goto w
y:x=1
N=u+x
O=v+x
if uint32(O+i+x)<uint32(l1){u=N
v=O
goto x
}
goto v
z:an=int32(*_u8(a,uint32(e+3)))
g=an&63|(d<<12&61440|n<<6)
goto c
A:ao=int32(*_u8(a,uint32(e+4)))
P=63
ap=int32(*_u8(a,uint32(e+3)))
g=ao&P|(d<<18&1835008|n<<12|ap&P<<6)
goto c
g:V=l1-b
ay= *_i32(a,uint32(l8)+16)
r=0
B:az=int32(*_u8(a,uint32(r+b)))
aA=int32(*_u8(a,uint32(ay+az)))
if aA&16==0{h=r
goto b
}
W=r+1
if V!=W{r=W
goto B
}
h=V
goto b
s: *_i32(a,uint32(l7))=148
*_i32(a,uint32(l0))=j
return 0
t:if h==0{goto C
}
if l3!=125{k=j
goto e
}
if uint32(l1)<=uint32(j){k=j
goto e
}
s=j
D:X=int32(*_u8(a,uint32(s)))
if base.B2i32(X!=32)&base.B2i32(X!=9)!=0{k=s
goto e
}
Y=s+1
if uint32(Y)<uint32(l1){s=Y
goto D
}
k=l1
e:if uint32(k)<uint32(l1){goto E
}
i: *_i32(a,uint32(l7))=142
*_i32(a,uint32(l0))=k
return 0
C: *_i32(a,uint32(l7))=162
*_i32(a,uint32(l0))=j
return 0
F:Z=k+1
goto u
E:aB=int32(*_u8(a,uint32(k)))
if l3==aB{goto F
}
goto i
goto i
}
func Fn3256(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,ap,aq,ar,b,O,s,as,v,at,au,P,Q,av,w,x int32
var t,aw,R,ax,ay,y,az,S,aA,aB,z,aC,T,aD,aE,U int32
var d,i,aF,aG,aH,aI,aJ,j,aK,aL,aM,aN,k,A,V,l int32
var B,W,X,aO,e,c,Y,C,D,Z,aa,ab,aP,ac,f,n int32
var aQ,aR,aS,o,aT,ad,aU,aV,aW,ae,aX,E,aY,aZ,a0,a1 int32
var a2,g,a3,a4,a5,p,a6,a7,a8,q,a9,af,ba,F,G,H int32
var I,J,K,bb int32
var ag,bc,bd,be,L,ah,ai,bf,bg,aj,u,ak,r,al,am,N int64
var an,ao int64
_=aV
h=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto k
}
ar=m.G0
b=ar-144
m.G0=b
O=112
base.MemoryFill(m,b+32,int32(0),O)
*_i32(a,uint32(b)+44)=O
*_i32(a,uint32(b)+32)=878368812
ag=0
*_i64(a,uint32(b)+16)=ag
*_i64(a,uint32(b)+8)=ag
s= *_i32(a,uint32(l0)+28)
if uint32(s-6)<=4294967291{goto l
}
v=l0+48
at=int32(*_u8(a,uint32(l0)+56))
if at==6{goto m
}
P=1
Q=Fn11520(m,v,P)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if Q!=0{w=Q
goto e
}
H=v
I=4
J=P
K=9
f:Fn11503(m,K,J,0,I,H)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
b:m.G0=b+144
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn11502(m,2,5)
a=m.M
as=m.ExcPending
if as==0{H=h
I=h
J=h
K=1
goto f
}
a:return
e:x=l0- -64
t= *_i32(a,uint32(w)+16)
aw=int32(*_u8(a,uint32(l0)+72))
if aw==4{goto n
}
R=2
ax=Fn11526(m,x,b+24,R)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{F=x
G=R
goto d
}
o:if s==2{d=h
goto g
}
y=l0+80
az=int32(*_u8(a,uint32(l0)+88))
if az==4{goto p
}
S=3
aA=Fn11526(m,y,b+8,S)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{F=y
G=S
goto d
}
q:if uint32(s)<4{d=h
goto g
}
z=l0+96
aC=int32(*_u8(a,uint32(l0)+104))
if aC==4{goto r
}
T=4
aD=Fn11526(m,z,b+16,T)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{F=z
G=T
goto d
}
s:if s==5{goto t
}
U=0
u:d=U
g:L= *_i64(a,uint32(b)+16)
if L<0{goto v
}
ai=L
w:if d!=0{goto x
}
y:bg= *_i64(a,uint32(b)+8)
if 3<=uint64(bg){goto z
}
aj= *_i64(a,uint32(b)+16)
if uint64(aj)<=2147483647{goto A
}
B:Fn3101(m,1,8848852)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:au= *_i32(a,uint32(v))
w=au
goto e
d:H=F
I=0
J=G
K=9
goto f
n:bc= *_i64(a,uint32(x))
*_i64(a,uint32(b)+24)=bc
goto o
p:bd= *_i64(a,uint32(y))
*_i64(a,uint32(b)+8)=bd
goto q
r:be= *_i64(a,uint32(z))
*_i64(a,uint32(b)+16)=be
goto s
t:U=l0+112
goto u
v:ah=L+base.I64_extend_i32_u(t)
*_i64(a,uint32(b)+16)=ah
ai=ah
goto w
x:i= *_i32(a,uint32(d))
aF= *_i32(a,uint32(i)+24)
if aF!=0{goto C
}
Fn13804(m,i+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(i)+16)=4
bf= *_i64(a,uint32(b)+16)
*_i64(a,uint32(i)+8)=bf
D:aI= *(*int32)(unsafe.Add(a,_consts[3]))
if aI!=0{goto b
}
goto y
C:Fn11616(m,i,ai)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto D
z:Fn11511(m,3,9210449,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
E:u= *_i64(a,uint32(b)+24)
if u<0{goto F
}
if 2147483648<=uint64(u){goto G
}
if u==0{goto H
}
k=w+20
A=k+j
V=int32(*_i8(a,uint32(A)))
if 0<=V{e=j
c=A
goto c
}
if uint32((V+62)&255)<51{e=j
c=A
goto c
}
l=j
I:B=l+k
W=int32(*_i8(a,uint32(B)))
if 0<=W{e=l
c=B
goto c
}
if 204<uint32((W+11)&255){e=l
c=B
goto c
}
X=l+1
if uint32(k+X)<uint32(k+t){l=X
goto I
}
Fn3101(m,1,8848035)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
A:j=base.I32_wrap_i64(aj)
if uint32(j)<uint32(t){goto E
}
goto B
F:Fn11511(m,2,9434711,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
G:Fn11511(m,2,8959646,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
H: *_i32(a,uint32(l1)+8)=6
aN= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(l1))=aN
goto b
c:ak=u+1
Y=k-c+t
r=base.I64_extend_i32_u(Y)
if ak<r{goto J
}
al=r
K:C=base.I32_wrap_i64(al)
if C!=0{goto L
}
M:N=base.I64_extend_i32_s(C)
h:if N!= -1{goto N
}
*_i32(a,uint32(b)+4)=0
aV=Fn35802(m,b+32,c,r,b+4)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ae= *_i32(a,uint32(b)+4)
if 0<ae{goto O
}
*_i32(a,uint32(b)+4)=0
E=Fn3266(m,b+4)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn34895(m,E,b+32,b+4)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+24)
a1= *_i32(a,uint32(b)+8)
a2= *_i32(a,uint32(a1<<2)+uint32(_consts[5]))
g=m.T0[a2].(func(*base.Module,int32,int32,int32,int32)int32)(m,E,a0,c,Y)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn35801(m,b+32)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn32794(m,E)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if d==0{goto i
}
p= *_i32(a,uint32(d))
a6= *_i32(a,uint32(p)+24)
if a6!=0{goto P
}
Fn13804(m,p+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(p)+16)=4
*_i64(a,uint32(p)+8)=base.I64_extend_i32_s(e+g)
i:q=Fn11462(m,(g+28)&-8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(q)+16)=g
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
af=q+20
if g!=0{goto Q
}
R: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=q
ba=0
*_u8(a,uint32(g+af))=uint8(ba)
goto b
J:al=ak
goto K
L:D=c
Z=C
S:am= -1
aa=int32(*_i8(a,uint32(D)))
if aa<0{N=am
goto h
}
ab=D+1
if aa==13{goto T
}
U:ac=Z-1
if ac!=0{D=ab
Z=ac
goto S
}
goto M
T:aP=int32(*_u8(a,uint32(ab)))
if aP==10{N=am
goto h
}
goto U
N:an= *_i64(a,uint32(b)+24)
if an<r{goto V
}
ao=r
W:f=base.I32_wrap_i64(ao)
if d==0{goto j
}
n= *_i32(a,uint32(d))
aQ= *_i32(a,uint32(n)+24)
if aQ!=0{goto X
}
Fn13804(m,n+8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(n)+16)=4
*_i64(a,uint32(n)+8)=base.I64_extend_i32_u(e+f)
j:o=Fn11462(m,(f+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(o)+16)=f
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
ad=o+20
if f!=0{goto Y
}
Z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=o
aU=0
*_u8(a,uint32(f+ad))=uint8(aU)
goto b
V:ao=an
goto W
X:Fn11616(m,n,base.I64_extend_i32_u(e+f))
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto j
Y:base.MemoryCopy(m,ad,c,f)
goto Z
O: *(*int32)(unsafe.Add(a,_consts[6]))=ae
Fn3097(m,0,8451031)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
P:Fn11616(m,p,base.I64_extend_i32_s(e+g))
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto i
Q:base.MemoryCopy(m,af,c,g)
goto R
}
func Fn3393(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,ae,b,af,ag,I,ah,s,ai,aj,J,K,ak,t,u,L int32
var al,N,am,an,v,O,P,Q,ao,R,w,ap,i,j,aq,ar int32
var as,at,au,av,c,x,aw,d,ax,S,ay,y,az,aA,aB,aC int32
var aD,aE,aF,k,z,T,aG,aH,aI,aJ,aK,aL,aM,l,aN,U int32
var A,e,aO,V,g,B,aP,n,aQ,aR,aS,aT,aU,aV,W,aW int32
var X,aX,Y,C,aY,aZ,a0,a1,a2,a3,a4,a5,D,a6,a7,E int32
var a8,a9,ba,F,bb,bc,bd,G,be,bf,bg,H,bh,bi,bj,bk int32
var Z,bl,bm,bn,aa,bo,bp,bq,br,bs,bt,bu,ab,bv,bw,bx int32
var ac,by,bz,o,p,q,r,bA,h,bB,bC int32
var bD,ad int64
_,_,_,_,_,_,_,_=aq,az,aK,a9,bc,bf,by,bB
f=0
ae=m.G0
b=ae-208
m.G0=b
*_i32(a,uint32(b)+136)=26254004
af=2
*_u16(a,uint32(b)+140)=uint16(af)
Fn3096(m,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
I= *_i32(a,uint32(l0)+28)
if I&-2!=2{goto l
}
s=l0+48
ai=int32(*_u8(a,uint32(l0)+56))
if ai==6{goto m
}
J=1
K=Fn11520(m,s,J)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if K!=0{t=K
goto g
}
o=9
p=s
q=J
r=4
d:Fn11503(m,o,q,0,r,p)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
h= -1
c:bB=Fn35521(m,b+136)
a=m.M
bC=m.ExcPending
if bC==0{m.G0=b+208
return h
}
a:return 0
l:Fn11502(m,2,3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
o=1
p=f
q=f
r=f
goto d
g:u=l0- -64
L= *_i32(a,uint32(t)+16)
al=int32(*_u8(a,uint32(l0)+72))
if al==4{goto n
}
N=2
am=Fn11526(m,u,b+200,N)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto h
}
o=9
p=u
q=N
r=f
goto d
m:aj= *_i32(a,uint32(s))
t=aj
goto g
h:if I==2{i=f
j=0
goto e
}
v=l0+80
O=int32(*_u8(a,uint32(l0)+88))
if O!=6{goto o
}
R= *_i32(a,uint32(v))
if R!=0{w=R
goto i
}
i=f
j=0
e:if 157<=uint32(L){goto p
}
c= *_i32(a,uint32(l1))
x=c-16
Fn3096(m,x)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=c-8
ax= *_i32(a,uint32(d))
if ax!=0{goto q
}
if j==0{goto f
}
if i==0{goto f
}
y=c-12
az=Fn3115(m,b+136,j,i,y)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(y))
*(*int32)(unsafe.Add(a,_consts[6]))=aB
aC= *_i32(a,uint32(y))
if aC<=0{goto f
}
Fn3104(m,x,9382704)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
h= -1
goto c
n:bD= *_i64(a,uint32(u))
*_i64(a,uint32(b)+200)=bD
goto h
i:ap= *_i32(a,uint32(w)+16)
i=ap
j=w+20
goto e
o:if O==1{i=f
j=0
goto e
}
P=3
Q=Fn11520(m,v,P)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if Q!=0{w=Q
goto i
}
o=9
p=v
q=P
r=5
goto d
p: *_i32(a,uint32(b))=156
aq=Fn13850(m,b+28,0,8553833,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+28)
Fn3101(m,1,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+28)
Fn11415(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
h= -1
goto c
q:S=0
Fn13876(m,S,9036909,S)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
h= -1
goto c
f:if L!=0{goto r
}
aE=Fn3107(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
k=aE
s:z=0
T=Fn34401(m,b+28,k,z,z,z)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn34414(m,T)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=int32(*_u8(a,uint32(aH)))
aK=Fn34397(m,T)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aJ==0{goto t
}
l=Fn3108(m,k)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if l!=0{goto u
}
U=k
v:A=0
e=Fn34401(m,b+100,U,A,A,A)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
ad= *_i64(a,uint32(b)+200)
V=base.I32_wrap_i64(ad)
if 15<uint64(ad){goto j
}
switch V-1{case 0,1,2,3,9,10,11,12:goto j
case 4:goto w
case 5:goto x
case 6:goto y
case 7:goto z
case 8:goto A
case 13:goto B
case 14:goto C
default:}
g=c-12
B=Fn34278(m,2436)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if B!=0{goto D
}
aV= *_i32(a,uint32(g))
if 0<aV{goto b
}
W=Fn34278(m,116)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if W!=0{Y=W
goto k
}
*_i32(a,uint32(d))=0
b:if l!=0{goto E
}
F:ab=c-12
bv= *_i32(a,uint32(ab))
*(*int32)(unsafe.Add(a,_consts[6]))=bv
bw= *_i32(a,uint32(ab))
if 0<bw{goto G
}
ac=0
H:by=Fn34397(m,e)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
h=ac
goto c
r:k=t+20
goto s
t: *_i32(a,uint32(b)+16)=k
Fn11511(m,1,9018444,b+16)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
h= -1
goto c
u:U=l
goto v
j:bs=Fn32779(m,e,V,c-12)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(d))=bs
goto b
C:bq=Fn31798(m,e,1,c-12)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(d))=bq
goto b
B:bo=Fn31798(m,e,0,c-12)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(d))=bo
goto b
z:H=0
*_i32(a,uint32(b)+28)=H
bh=Fn34420(m,e,8557619,H,H,b+28)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if 0<bh{goto I
}
Z=Fn34278(m,268)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if Z!=0{goto J
}
aa=0
K: *_i32(a,uint32(d))=aa
goto b
y:G=Fn34278(m,268)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if G!=0{goto L
}
M: *_i32(a,uint32(d))=G
goto b
x:F=Fn34278(m,268)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if F!=0{goto N
}
O: *_i32(a,uint32(d))=F
goto b
w:E=Fn34278(m,268)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if E!=0{goto P
}
Q: *_i32(a,uint32(d))=E
goto b
A:D=Fn34278(m,268)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if D!=0{goto R
}
S: *_i32(a,uint32(d))=D
goto b
T: *_i32(a,uint32(d))=0
a3= *_i32(a,uint32(n))
a4= *_i32(a,uint32(a3)+4)
m.T0[a4].(func(*base.Module,int32))(m,n)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
k:C=Fn31907(m,Y,B,g)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(g))
if aZ<=0{goto U
}
V: *_i32(a,uint32(d))=C
goto b
W:X=Fn34278(m,116)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if X==0{goto T
}
Y=X
goto k
D:n=Fn31889(m,B,e,g)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(g))
if aR<=0{goto W
}
aS= *_i32(a,uint32(n))
aT= *_i32(a,uint32(aS)+4)
m.T0[aT].(func(*base.Module,int32))(m,n)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
U:a0= *_i32(a,uint32(C)+112)
Fn32666(m,b+136,a0+8,1,g)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn31908(m,C,g)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto V
R:Fn33274(m,D,b+136,e,b+28,c-12)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto S
P:a9=Fn33275(m,E,0,e,c-12)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto Q
N:bc=Fn33275(m,F,1,e,c-12)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto O
L:bf=Fn33275(m,G,2,e,c-12)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto M
I:bj=Fn32779(m,e,1,c-12)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(d))=bj
goto b
J:bm=Fn33275(m,Z,3,e,c-12)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aa=bm
goto K
E:Fn11415(m,l)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto F
G:Fn3104(m,x,9060747)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
ac= -1
goto H
}
func Fn4417(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var cF,L,cG,a5,cH,cI,cJ,cK,cL,cM,g,j,e,T,d,a6 int32
var N,cN,cO,U,cP,cQ,a7,ak,a8,c,h,b,O,cR,cS,a9 int32
var al,ba,bb,cT,bc,cU,am,P,cV,an,ao,ap,bd,be,bf,aq int32
var bg,ar,bh,as,cW,k,bi,p,at,q,bj,bk,bl,D,au,V int32
var cX,E,bm,cY,cZ,bn,c0,bo,av,aw,ax,ay,bp,c1,az,bq int32
var aA,x,Q,c2,c3,br,bs,c4,c5,bt,F,i,c6,bu,aB,W int32
var c7,bv,aC,aD,bw,bx,by,bz,c8,bA,c9,bB,bC,aE,X,da int32
var bD,r,db,aF,aG,aH,bE,bF,bG,aI,bH,aJ,Y,dc,l,Z int32
var s,aK,t,bI,bJ,aa,bK,dd,bL,aL,bM,bN,bO,bP,aM,y int32
var aN,ab,bQ,de,G,df,bR,dg,dh,bS,bT,z,R,di,dj,bU int32
var dk,dl,bV,H,aO,bW,dm,aP,bX,dn,ac,do,dp,bY,ad,aQ int32
var A,dq,bZ,aR,ae,dr,b0,aS,aT,b1,b2,b3,b4,ds,b5,dt int32
var b6,b7,aU,af,du,b8,u,dv,aV,aW,aX,b9,ca,cb,aY,cc int32
var aZ,ag,dw,n,ah,v,a0,w,cd,ce,ai,cf,dx,cg,a1,ch int32
var ci,cj,ck,a2,B,a3,aj,cl,dy,I,dz,cm,dA,dB,cn,co int32
var C,S,dC,dD,cp,dE,dF,cq,J,o,K,cr,a4,cs,dG,ct int32
var cu,f,cv,dH,cw,dI int32
var cx,cy,cz,cA,cB,cC,cD,cE int64
cF=m.G0
L=cF-16
m.G0=L
cG= *_i32(a,uint32(l2))
if 5<=uint32(cG-21){goto t
}
g=l1
j=l0
u:e=j+20
T= *_i32(a,uint32(j)+16)
d=e+T
if l3<0{goto v
}
if l3!=0{goto w
}
ak=e
x:if uint32(d)<uint32(ak){goto y
}
a8=ak
z:c=a8
A:h= -1
b= *_i32(a,uint32(g)+16)
if uint32(T)<uint32(b){f=h
goto a
}
if l4==0{goto B
}
i=g+20
if 0<=l3{goto C
}
if b==0{ad=c
goto j
}
aO=i
bW=b
D:dm=int32(*_i8(a,uint32(aO)))
aP=bW-base.B2i32(dm< -64)
bX=aO+1
if uint32(bX)<uint32(i+b){aO=bX
bW=aP
goto D
}
if aP==0{ad=c
goto j
}
dn= *(*int32)(unsafe.Add(a,_consts[7]))
ac=c
cC=base.I64_extend_i32_u(aP)+1
E:if uint32(d)<=uint32(ac){goto F
}
do=int32(*_u8(a,uint32(ac)))
dp=int32(*_u8(a,uint32(dn+do)))
bY=ac+dp
cD=1
cE=cC-cD
if cD<cE{ac=bY
cC=cE
goto E
}
ad=bY
j:if uint32(d)<uint32(ad){goto G
}
aQ=ad
H:if aQ!=0{A=aQ
goto I
}
F:A=d
I:switch b{case 0:o=A
goto b
case 1:goto J
default:}
aT=A-e
b1=0
if b1<aT{goto K
}
b2=b1
L:if uint32(b2)<uint32(b){f=h
goto a
}
if base.B2i32(1023<aT)&base.B2i32(3<=uint32(b))==0{goto M
}
ag=0
dw=m.G0
n=dw-1024
m.G0=n
ah=b-1
if uint32(A-e)<=uint32(ah){J=ag
goto c
}
v=b+1
a0= -1024
N:w=a0+n
*_i32(a,uint32(w+1052))=v
*_i32(a,uint32(w+1048))=v
*_i32(a,uint32(w+1044))=v
*_i32(a,uint32(w+1040))=v
*_i32(a,uint32(w+1036))=v
*_i32(a,uint32(w+1032))=v
*_i32(a,uint32(w+1028))=v
*_i32(a,uint32(w+1024))=v
cd=a0+32
if cd!=0{a0=cd
goto N
}
if ah<0{goto k
}
ce=b&3
if ce!=0{goto O
}
ci=b
cj=ah
P:if uint32(ah)<3{goto k
}
a2=ci
a3=cj-3
ck=a2
B=a3
Q:aj=i+B
cl=3
dy=int32(*_u8(a,uint32(aj+cl)))
I=2
*_i32(a,uint32(n+dy<<(uint(I)%32)))=ck
dz=int32(*_u8(a,uint32(aj+I)))
*_i32(a,uint32(n+dz<<(uint(I)%32)))=B+cl
cm=1
dA=int32(*_u8(a,uint32(aj+cm)))
*_i32(a,uint32(n+dA<<(uint(I)%32)))=B+I
dB=int32(*_u8(a,uint32(aj)))
*_i32(a,uint32(n+dB<<(uint(I)%32)))=B+cm
cn=B-4
if cn!= -4{a2=B
a3=cn
ck=a2
B=a3
goto Q
}
k:co=A-b
if uint32(co)<uint32(e){J=ag
goto c
}
C=co
R:S=0
S:dC=int32(*_u8(a,uint32(i+S)))
dD=int32(*_u8(a,uint32(S+C)))
if dC!=dD{goto T
}
cp=S+1
if b!=cp{S=cp
goto S
}
J=C
c:m.G0=n+1024
o=J
b:if o==0{f=h
goto a
}
K=o
f:cr=K-e
if cr==0{goto U
}
a4=e
cs=cr
V:dG=int32(*_i8(a,uint32(a4)))
ct=cs-base.B2i32(dG< -64)
cu=a4+1
if uint32(cu)<uint32(K){a4=cu
cs=ct
goto V
}
f=ct
a:if l0==j{goto g
}
cv= *_i32(a,uint32(j)+4)
if cv&64!=0{goto g
}
if cv&128!=0{goto W
}
Fn11415(m,j)
a=m.M
dH=m.ExcPending
if dH!=0{goto h
}
g:if l1==g{goto i
}
cw= *_i32(a,uint32(g)+4)
if cw&64!=0{goto i
}
if cw&128!=0{goto X
}
Fn11415(m,g)
a=m.M
dI=m.ExcPending
if dI!=0{goto h
}
i:m.G0=L+16
return f
t:a5=0
*_i32(a,uint32(L)+12)=a5
cH= *_i32(a,uint32(l0)+16)
cI=Fn4756(m,l0+20,cH,l2,23248256,a5,4,L+12)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto h
}
cK= *_i32(a,uint32(l1)+16)
cL=Fn4756(m,l1+20,cK,l2,23248256,0,4,L+12)
a=m.M
cM=m.ExcPending
if cM==0{g=cL
j=cI
goto u
}
h:return 0
v:a6= -16
if T<=0{f=a6
goto a
}
N=T
cx=l3
Y:cN=int32(*_i8(a,uint32(N+(j+19))))
cy=cx+base.I64_extend_i32_u(base.B2i32(-65<cN))
if!(cy<0){c=N+j+19
goto A
}
if 22<=N+20{N=N-1
cx=cy
goto Y
}
f=a6
goto a
w:cO= *(*int32)(unsafe.Add(a,_consts[7]))
U=e
cz=l3+1
Z:if uint32(d)<=uint32(U){goto aa
}
cP=int32(*_u8(a,uint32(U)))
cQ=int32(*_u8(a,uint32(cO+cP)))
a7=U+cQ
cA=1
cB=cz-cA
if cA<cB{U=a7
cz=cB
goto Z
}
ak=a7
goto x
aa:f= -16
goto a
y:a8=d
goto z
B:O=g+20
switch b{case 0:o=c
goto b
case 1:goto ab
default:}
a9=d-c
if uint32(a9)<uint32(b){f=h
goto a
}
if base.B2i32(1023<uint32(a9))&base.B2i32(9<=uint32(b))==0{goto ac
}
as=0
cW=m.G0
k=cW-1024
m.G0=k
bi=b-1
if uint32(d-c)<=uint32(bi){goto ad
}
p=b+1
at= -1024
ae:q=k+at
*_i32(a,uint32(q+1052))=p
*_i32(a,uint32(q+1048))=p
*_i32(a,uint32(q+1044))=p
*_i32(a,uint32(q+1040))=p
*_i32(a,uint32(q+1036))=p
*_i32(a,uint32(q+1032))=p
*_i32(a,uint32(q+1028))=p
*_i32(a,uint32(q+1024))=p
bj=at+32
if bj!=0{at=bj
goto ae
}
bk=3
bl=b&bk
if uint32(bk)<=uint32(bi){goto af
}
aw=as
ag:ax=b-aw
ay=O+aw
bp=bl
ah:c1=int32(*_u8(a,uint32(ay)))
*_i32(a,uint32(k+c1<<2))=ax
az=1
bq=bp-az
if bq!=0{ax=ax-az
ay=ay+az
bp=bq
goto ah
}
ai:aA=d-b
if uint32(aA)<uint32(c){goto aj
}
x=c
ak:Q=0
al:c2=int32(*_u8(a,uint32(O+Q)))
c3=int32(*_u8(a,uint32(x+Q)))
if c2!=c3{goto am
}
br=Q+1
if b!=br{Q=br
goto al
}
F=x
d:m.G0=k+1024
o=F
goto b
ab:cR=int32(*_i8(a,uint32(O)))
cS=Fn37982(m,c,cR,d-c)
a=m.M
o=cS
goto b
ac:al=d-b
if uint32(al)<uint32(c){f=h
goto a
}
ba=b-2
bb=1
cT=int32(*_i8(a,uint32(g)+20))
bc=b-bb
cU=int32(*_u8(a,uint32(O+bc)))
am=c
an:P=Fn37982(m,am,cT,al+bb-am)
a=m.M
if P==0{f=h
goto a
}
cV=int32(*_u8(a,uint32(P+bc)))
if cV==cU{goto ao
}
ap:bh=P+1
if uint32(bh)<=uint32(al){am=bh
goto an
}
f=h
goto a
ao:an=0
if ba==an{ar=an
goto l
}
ao=g+21
ap=P+1
bd=ba
aq:be=int32(*_u8(a,uint32(ao)))
bf=int32(*_u8(a,uint32(ap)))
if be==bf{goto ar
}
ar=be-bf
l:if ar==0{K=P
goto f
}
goto ap
ar:aq=1
bg=bd-aq
if bg!=0{ao=ao+aq
ap=ap+aq
bd=bg
goto aq
}
ar=an
goto l
ad:F=as
goto d
af:D=b
au=as
as:V=O+au
cX=int32(*_u8(a,uint32(V)))
E=2
*_i32(a,uint32(k+cX<<(uint(E)%32)))=D
bm=1
cY=int32(*_u8(a,uint32(V+bm)))
*_i32(a,uint32(k+cY<<(uint(E)%32)))=D-bm
cZ=int32(*_u8(a,uint32(V+E)))
*_i32(a,uint32(k+cZ<<(uint(E)%32)))=D-E
bn=3
c0=int32(*_u8(a,uint32(V+bn)))
*_i32(a,uint32(k+c0<<(uint(E)%32)))=D-bn
bo=4
av=au+bo
if b&-4!=av{D=D-bo
au=av
goto as
}
if bl==0{goto ai
}
aw=av
goto ag
aj:F=0
goto d
at:F=bs
goto d
am:if b==Q{goto au
}
bs=0
if x==aA{F=bs
goto d
}
c4=int32(*_u8(a,uint32(x+b)))
c5= *_i32(a,uint32(k+c4<<2))
bt=x+c5
if uint32(bt)<=uint32(aA){x=bt
goto ak
}
goto at
au:F=x
goto d
C:switch b{case 0:K=d
goto f
case 1:goto av
default:}
aD=d-c
bw=0
if bw<aD{goto aw
}
bx=bw
ax:if uint32(bx)<uint32(b){f=h
goto a
}
if base.B2i32(1023<aD)&base.B2i32(3<=uint32(b))==0{goto ay
}
Y=0
dc=m.G0
l=dc-1024
m.G0=l
Z=b-1
if uint32(d-c)<=uint32(Z){H=Y
goto e
}
s=b+1
aK= -1024
az:t=aK+l
*_i32(a,uint32(t+1052))=s
*_i32(a,uint32(t+1048))=s
*_i32(a,uint32(t+1044))=s
*_i32(a,uint32(t+1040))=s
*_i32(a,uint32(t+1036))=s
*_i32(a,uint32(t+1032))=s
*_i32(a,uint32(t+1028))=s
*_i32(a,uint32(t+1024))=s
bI=aK+32
if bI!=0{aK=bI
goto az
}
if Z<0{goto m
}
bJ=b&3
if bJ!=0{goto aA
}
bN=b
bO=Z
aB:if uint32(Z)<3{goto m
}
aM=bN
aN=bO-3
bP=aM
y=aN
aC:ab=i+y
bQ=3
de=int32(*_u8(a,uint32(ab+bQ)))
G=2
*_i32(a,uint32(l+de<<(uint(G)%32)))=bP
df=int32(*_u8(a,uint32(ab+G)))
*_i32(a,uint32(l+df<<(uint(G)%32)))=y+bQ
bR=1
dg=int32(*_u8(a,uint32(ab+bR)))
*_i32(a,uint32(l+dg<<(uint(G)%32)))=y+G
dh=int32(*_u8(a,uint32(ab)))
*_i32(a,uint32(l+dh<<(uint(G)%32)))=y+bR
bS=y-4
if bS!= -4{aM=y
aN=bS
bP=aM
y=aN
goto aC
}
m:bT=d-b
if uint32(bT)<uint32(c){H=Y
goto e
}
z=bT
aD:R=0
aE:di=int32(*_u8(a,uint32(i+R)))
dj=int32(*_u8(a,uint32(R+z)))
if di!=dj{goto aF
}
bU=R+1
if b!=bU{R=bU
goto aE
}
H=z
e:m.G0=l+1024
o=H
goto b
av:c6=int32(*_i8(a,uint32(i)))
bu=d-c
aB=0
if bu==aB{aC=aB
goto n
}
W=bu
aG:c7=int32(*_u8(a,uint32(W+(c-1))))
if c6&255!=c7{goto aH
}
aC=c+W-1
n:o=aC
goto b
aH:bv=W-1
if bv!=0{W=bv
goto aG
}
aC=aB
goto n
aw:bx=aD
goto ax
ay:by=1
bz=b-2
c8=int32(*_i8(a,uint32(g)+20))
bA=b-by
c9=int32(*_u8(a,uint32(i+bA)))
bB=d-b
aI:bC=bB+(by-c)
aE=0
if bC==aE{r=aE
goto o
}
X=bC
aJ:da=int32(*_u8(a,uint32(X+(c-1))))
if c8&255!=da{goto aK
}
r=c+X-1
o:if r==0{f=h
goto a
}
db=int32(*_u8(a,uint32(r+bA)))
if db==c9{goto aL
}
aM:if uint32(c)<=uint32(r){bB=r-1
goto aI
}
f=h
goto a
aK:bD=X-1
if bD!=0{X=bD
goto aJ
}
r=aE
goto o
aL:aF=0
if bz==aF{aJ=aF
goto p
}
aG=g+21
aH=r+1
bE=bz
aN:bF=int32(*_u8(a,uint32(aG)))
bG=int32(*_u8(a,uint32(aH)))
if bF==bG{goto aO
}
aJ=bF-bG
p:if aJ==0{K=r
goto f
}
goto aM
aO:aI=1
bH=bE-aI
if bH!=0{aG=aG+aI
aH=aH+aI
bE=bH
goto aN
}
aJ=aF
goto p
aA:aa=b
bK=bJ
aP:dd=int32(*_u8(a,uint32(aa+(i-1))))
*_i32(a,uint32(l+dd<<2))=aa
bL=1
aL=aa-bL
bM=bK-bL
if bM!=0{aa=aL
bK=bM
goto aP
}
bN=aL
bO=aL-1
goto aB
aQ:H=Y
goto e
aF:if b==R{goto aR
}
if c==z{H=Y
goto e
}
dk=int32(*_u8(a,uint32(z-1)))
dl= *_i32(a,uint32(l+dk<<2))
bV=z-dl
if uint32(c)<=uint32(bV){z=bV
goto aD
}
goto aQ
aR:H=z
goto e
G:aQ=d
goto H
J:dq=int32(*_i8(a,uint32(i)))
bZ=A-e
aR=0
if bZ==aR{aS=aR
goto q
}
ae=bZ
aS:dr=int32(*_u8(a,uint32(ae+(e-1))))
if dq&255!=dr{goto aT
}
aS=e+ae-1
q:o=aS
goto b
aT:b0=ae-1
if b0!=0{ae=b0
goto aS
}
aS=aR
goto q
K:b2=aT
goto L
M:b3=1
b4=b-2
ds=int32(*_i8(a,uint32(g)+20))
b5=b-b3
dt=int32(*_u8(a,uint32(i+b5)))
b6=A-b
aU:b7=b6+(b3-e)
aU=0
if b7==aU{u=aU
goto r
}
af=b7
aV:du=int32(*_u8(a,uint32(af+(e-1))))
if ds&255!=du{goto aW
}
u=e+af-1
r:if u==0{f=h
goto a
}
dv=int32(*_u8(a,uint32(u+b5)))
if dv==dt{goto aX
}
aY:if uint32(e)<=uint32(u){b6=u-1
goto aU
}
f=h
goto a
aW:b8=af-1
if b8!=0{af=b8
goto aV
}
u=aU
goto r
aX:aV=0
if b4==aV{aZ=aV
goto s
}
aW=g+21
aX=u+1
b9=b4
aZ:ca=int32(*_u8(a,uint32(aW)))
cb=int32(*_u8(a,uint32(aX)))
if ca==cb{goto a0
}
aZ=ca-cb
s:if aZ==0{K=u
goto f
}
goto aY
a0:aY=1
cc=b9-aY
if cc!=0{aW=aW+aY
aX=aX+aY
b9=cc
goto aZ
}
aZ=aV
goto s
O:ai=b
cf=ce
a1:dx=int32(*_u8(a,uint32(ai+(i-1))))
*_i32(a,uint32(n+dx<<2))=ai
cg=1
a1=ai-cg
ch=cf-cg
if ch!=0{ai=a1
cf=ch
goto a1
}
ci=a1
cj=a1-1
goto P
a2:J=ag
goto c
T:if b==S{goto a3
}
if e==C{J=ag
goto c
}
dE=int32(*_u8(a,uint32(C-1)))
dF= *_i32(a,uint32(n+dE<<2))
cq=C-dF
if uint32(e)<=uint32(cq){C=cq
goto R
}
goto a2
a3:J=C
goto c
U:f=0
goto a
W:Fn38023(m,j)
a=m.M
goto g
X:Fn38023(m,g)
a=m.M
goto i
}
func Fn4458(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,aG,aH,aI,b,z,aJ,A,aK,aL,V,W,aM,B,X,C int32
var aN,aO,D,Y,Z,aa,aP,aQ,e,ab,ac,ad,ae,af,aR,h int32
var i,p,aS,q,aT,ag,r,E,aU,F,aV,ah,aW,ai,s,G int32
var H,t,f,aX,aY,aj,aZ,ak,a0,u,I,al,J,am,K,a1 int32
var an,v,ao,L,ap,aq,a2,g,w,ar,N,O,P,as,a3,at int32
var au,av,aw,ax,Q,R,S,x,y,a4,ay,a5,a6,a7,az,aA int32
var aB,j,aC,T,aD,aE,a8,a9,ba,bb,bc,bd,c,U,be,bf int32
var bg,bh,aF,bi,k,l,n,o,bj int32
var bk int64
d=0
aG=m.G0
aH=m.G4
if aG-aH<65536{goto k
}
aI=m.G0
b=aI-1856
m.G0=b
z= *_i32(a,uint32(l0)+28)
if uint32(z-5)<=4294967292{goto l
}
A=l0+48
aK=int32(*_u8(a,uint32(l0)+56))
if aK==6{goto m
}
V=1
W=Fn11520(m,A,V)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if W!=0{B=W
goto f
}
k=A
l=4
n=V
o=9
b:Fn11503(m,o,n,0,l,k)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
d:m.G0=b+1856
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn11502(m,2,4)
a=m.M
aJ=m.ExcPending
if aJ==0{k=d
l=0
n=d
o=1
goto b
}
a:return
f:X=l0- -64
C=9
aN=int32(*_u8(a,uint32(l0)+72))
if aN!=7{goto n
}
aO= *_i32(a,uint32(X))
if z==2{goto o
}
D=l0+80
Y=int32(*_u8(a,uint32(l0)+88))
if Y!=6{goto p
}
aQ= *_i32(a,uint32(D))
e=aQ
g:if z!=4{h=e
i=d
goto c
}
ab=int32(*_u8(a,uint32(l0)+104))
if ab==3{goto q
}
ac=2
if ab==ac{h=e
i=d
goto c
}
ad=4
ae=l0+96
af=Fn11523(m,ae,ad)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if af==2{k=ae
l=ac
n=ad
o=C
goto b
}
h=e
i=base.B2i32(af!=0)
c:p=Fn4414(m,h,3)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if p==0{goto d
}
q=Fn4459(m,aO,b+4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if q==0{goto d
}
ag= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+44)=0
*_i32(a,uint32(b)+40)=B+20
r= *_i32(a,uint32(B)+16)
*_i32(a,uint32(b)+36)=r
*_i64(a,uint32(b)+16)=0
bk= *(*int64)(unsafe.Add(a,_consts[8]))
E=Fn11462(m,r+21)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i64(a,uint32(b)+24)=base.I64_rotl(bk,int64(32))
*_i32(a,uint32(b)+32)=E
F=E+20
*_i32(a,uint32(b)+8)=F
*_i32(a,uint32(b)+12)=F+r
if r!=0{goto h
}
c=E
U=F
r: *_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=U-c-20
be=0
*_u8(a,uint32(U))=uint8(be)
if p!=23248256{goto i
}
bf= *_i32(a,uint32(b)+28)
if bf==4{goto i
}
bg= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bg|512
i: *_i32(a,uint32(l1))=c
bh= *_i32(a,uint32(c)+4)
if bh&64!=0{goto s
}
aF=262
t: *_i32(a,uint32(l1)+8)=aF
Fn11415(m,q)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto d
m:aL= *_i32(a,uint32(A))
B=aL
goto f
n:k=X
l=6
n=2
o=C
goto b
o:h=d
i=d
goto c
p:if Y==1{e=d
goto g
}
Z=3
aa=Fn11520(m,D,Z)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aa!=0{e=aa
goto g
}
k=D
l=5
n=Z
o=C
goto b
q:h=e
i=1
goto c
h:aV= *_i32(a,uint32(p)+32)
ah=m.T0[aV].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+40,b+36,b+1728,32,b+44)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if ah==0{goto u
}
ai=0
s=ai
G=b- -64
H=ai
v:t= *_i32(a,uint32(b+1728+H<<2))
if ag!=0{goto w
}
x: *_i32(a,uint32(G))=t
aC=s
y:T=aC+4
aD=H+1
if aD!=ah{s=T
G=T+(b- -64)
H=aD
goto v
}
aE=T
z:a8= *_i32(a,uint32(b)+36)
a9= *_i32(a,uint32(p)+36)
m.T0[a9].(func(*base.Module,int32,int32,int32,int32))(m,b- -64,aE>>2,b+8,base.B2i32(a8==0))
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+36)
if bb!=0{goto h
}
bc= *_i32(a,uint32(b)+8)
bd= *_i32(a,uint32(b)+32)
c=bd
U=bc
goto r
u:aE=0
goto z
A:aZ= *_i32(a,uint32(f+12))
ak=8
a0= *_i32(a,uint32(f+ak))
*_i64(a,uint32(G))=150323855398
u=aZ&(a0+t)
I=s+ak
if i!=0{goto B
}
if u==0{N=I
goto j
}
v=u
ao=16
C:L=ao-1
ap=10
aq=base.I32_div_u_s(v,ap)
a2=int32(*_u8(a,uint32(v-aq*ap)+uint32(_consts[9])))
*_u8(a,uint32(L+(b+48)))=uint8(a2)
if 9<uint32(v){v=aq
ao=L
goto C
}
g=L
w=I
D:if 15<g{j=w
goto e
}
ar=(0-g)&3
if ar!=0{goto E
}
ax=g
Q=w
F:if uint32(g-13)<3{j=Q
goto e
}
R=ax
S=Q
G:x=b- -64+S
y=b+48+R
a4=int32(*_u8(a,uint32(y)))
*_i32(a,uint32(x))=a4
ay=4
a5=int32(*_u8(a,uint32(y+1)))
*_i32(a,uint32(x+ay))=a5
a6=int32(*_u8(a,uint32(y+2)))
*_i32(a,uint32(x+8))=a6
a7=int32(*_u8(a,uint32(y+3)))
*_i32(a,uint32(x+12))=a7
az=16
aA=S+az
aB=R+ay
if aB!=az{R=aB
S=aA
goto G
}
j=aA
e: *_i32(a,uint32(b- -64+j))=59
aC=j
goto y
w:f=q
H:aX= *_i32(a,uint32(f))
if uint32(aX)<=uint32(t){goto I
}
J:aj=f+16
if uint32(aj)<uint32(q+ag<<2){f=aj
goto H
}
goto x
I:aY= *_i32(a,uint32(f+4))
if uint32(t)<=uint32(aY){goto A
}
goto J
E:O=g
P=w
as=ar
K:a3=int32(*_u8(a,uint32(b+48+O)))
*_i32(a,uint32(b- -64+P))=a3
at=P+4
au=1
av=O+au
aw=as-au
if aw!=0{O=av
P=at
as=aw
goto K
}
ax=av
Q=at
goto F
j: *_i32(a,uint32(b- -64+N))=48
j=N+4
goto e
B: *_i32(a,uint32(b- -64+I))=120
al=s+12
if u==0{N=al
goto j
}
J=u
am=16
L:K=am-1
a1=int32(*_u8(a,uint32(J&15)+uint32(_consts[10])))
*_u8(a,uint32(K+(b+48)))=uint8(a1)
an=int32(uint32(J)>>4)
if an!=0{J=an
am=K
goto L
}
g=K
w=al
goto D
s:aF=6
goto t
}
func Fn4547(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,r,Y,Z,aa,ab,ac,ad,E,bu,bv,ae,af,ag,ah,F int32
var c,d,j,b,ai,bw,v,aj,G,bx,H,ak,al,am,w,x int32
var y,by,bz,an,l,n,bA,bB,bC,bD,ao,s,ap,aq,ar,I int32
var as,e,at,au,av,aw,ax,ay,az,J,bE,bF,aA,aB,k,aC int32
var bG,bH,bI,bJ,aD,K,L,aE,aF,aG,aH,aI,aJ,N,bK,bL int32
var aK,aL,z,aM,bM,bN,O,bO,P,aN,aO,aP,aQ,aR,aS,Q int32
var bP,bQ,aT,aU,A,aV,aW,bR,bS,t,aX,bT,bU,aY,R,aZ int32
var bV,S,a0,a1,a2,a3,a4,a5,T,bW,bX,a6,a7,B,a8,a9 int32
var bY,bZ,u,ba,b0,b1,U,b2,b3,b4,b5,o,p,bb,f,i int32
var b6,bc,C,bd,be,bf,bg,V,b7,b8,bh,bi,W,bj,b9,bk int32
var bl,bm,bn,bo,bp,bq,X,ca,cb,br,bs,D,bt,cc,cd,g int32
var h int32
q= *_i32(a,uint32(l2)+4)
r= *_i32(a,uint32(l2))
if uint32(q-r)<uint32(l1){goto n
}
if l1==0{f=r
i=q
goto o
}
ag=r
ah=q
p:F=l0
c=ag
d=ah
j=l1+3
q:b= *_i32(a,uint32(F))
if uint32(b)<=1119{v=b<<1+22603168
goto f
}
if b==8254{w=65662
goto d
}
if uint32(b+-8192)<=4351{v=b<<1+22589024
goto f
}
if uint32(b-19968)<=20991{v=b<<1+22574176
goto f
}
ai= *(*int32)(unsafe.Add(a,_consts[11]))
if uint32(b)<uint32(ai){goto i
}
bw= *(*int32)(unsafe.Add(a,_consts[12]))
if uint32(bw)<=uint32(b){goto i
}
v=(b-ai)<<1+22656096
f:aj=int32(*_u16(a,uint32(v)))
if aj!=0{H=aj
goto j
}
r:if b<=65292{goto s
}
switch b-65504{case 0:goto t
case 1:goto u
case 2:goto v
default:}
if b!=65293{goto w
}
e=8541
b:if e!=0{goto x
}
at=b
y:if at!=0{goto k
}
if uint32(e)<=127{goto z
}
if uint32(e-160)<=63{goto A
}
if uint32(e)<=37502{goto B
}
if uint32(e)<65536{goto k
}
S=j+1
if uint32(d-c)<uint32(S){goto C
}
B=c
a8=d
D:a9= *_i32(a,uint32(l2)+8)
if a9==2{goto E
}
u=B
ba=a9
F:if ba!=1{goto G
}
U=u
H:b2=e&127
*_u8(a,uint32(U))=uint8(b2)
o=a8
p=U+1
e:bb=j-1
if bb!=3{F=F+4
c=p
d=o
j=bb
goto q
}
f=p
i=o
o:if l3==0{g=f
h=i
goto a
}
b6= *_i32(a,uint32(l2)+8)
switch b6{case 0:g=f
h=i
goto a
default:case 2:goto I
}
if uint32(i-f)<=2{goto J
}
D=f
bt=i
K:cc=66
*_u8(a,uint32(D)+2)=uint8(cc)
cd=10267
*_u16(a,uint32(D))=uint16(cd)
g=D+3
h=bt
a: *_i32(a,uint32(l2)+4)=h
*_i32(a,uint32(l2))=g
return
n:Y= *_i32(a,uint32(l2)+24)
Z=1
aa=q-Y-20
ab=int32(uint32(aa)>>(uint(Z)%32))
if uint32(l1)<uint32(ab){goto L
}
ac=l1
M:ad=ac+aa
E=Fn11479(m,Y,Z,ad,21)
a=m.M
bu=m.ExcPending
if bu!=0{goto c
}
if E==0{g=r
h=q
goto a
}
bv= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=E
ae=20
af=E+ae
ag=af+(r-bv)-ae
ah=ad+af
goto p
L:ac=ab
goto M
c:return
N:e=8514
goto b
l:e=as+11553
goto b
g:e=I
goto b
d:x=22656560
y=1
O:by=int32(*_u16(a,uint32(x)))
if by==b{goto P
}
bz=int32(*_u16(a,uint32(x+2)))
if b==bz{as=y
goto l
}
an=y+2
if an!=95{x=x+4
y=an
goto O
}
l=22657088
n=3
Q:bA=int32(*_u16(a,uint32(l)))
if bA!=b{goto R
}
s=n-3
h:ap=65535
aq=94
ar=base.I32_div_u_s(s&ap,aq)
I=(s-ar*aq+ar<<8+31009)&ap
goto g
j:ak=65535
al=H&ak
am=32640
if uint32((H+am)&ak)<=uint32(am){w=al
goto d
}
I=al
goto g
i:G=b-57344
if 1879<uint32(G){goto r
}
bx=base.I32_div_u_s(G&65535,int32(94))
H=bx*162+G+32545
goto j
m:w=0
goto d
S:if b==8741{goto N
}
goto m
s:if b==0{goto T
}
if b!=165{goto S
}
w=65628
goto d
T:e=b
goto b
v:e=8780
goto b
u:e=8562
goto b
t:e=8561
goto b
w:if b!=65340{goto m
}
e=8512
goto b
P:as=y-1
goto l
U:s=n-1
goto h
V:s=n-2
goto h
R:bB=int32(*_u16(a,uint32(l+2)))
if b==bB{goto V
}
bC=int32(*_u16(a,uint32(l+4)))
if b==bC{goto U
}
bD=int32(*_u16(a,uint32(l+6)))
if b==bD{s=n
goto h
}
ao=n+4
if ao!=379{l=l+8
n=ao
goto Q
}
I=w
goto g
k: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3339,l2)
a=m.M
b3=m.ExcPending
if b3!=0{goto c
}
b4= *_i32(a,uint32(l2)+4)
b5= *_i32(a,uint32(l2))
o=b4
p=b5
goto e
x:at=0
goto y
z:if uint32(d-c)<uint32(j){goto W
}
k=c
aC=d
X:bG= *_i32(a,uint32(l2)+8)
switch bG{case 0:K=k
goto Y
default:case 2:goto Z
}
bI=66
*_u8(a,uint32(k)+2)=uint8(bI)
bJ=10267
*_u16(a,uint32(k))=uint16(bJ)
aD=k+3
aa: *_i32(a,uint32(l2)+8)=0
K=aD
Y: *_u8(a,uint32(K))=uint8(e)
o=aC
p=K+1
goto e
W:au= *_i32(a,uint32(l2)+24)
av=1
aw=d-au-20
ax=int32(uint32(aw)>>(uint(av)%32))
if uint32(j)<uint32(ax){goto ab
}
ay=j
ac:az=ay+aw
J=Fn11479(m,au,av,az,21)
a=m.M
bE=m.ExcPending
if bE!=0{goto c
}
if J==0{g=c
h=d
goto a
}
bF= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
aA=20
aB=J+aA
k=aB+(c-bF)-aA
aC=aB+az
goto X
ab:ay=ax
goto ac
Z:bH=15
*_u8(a,uint32(k))=uint8(bH)
aD=k+1
goto aa
A:L=j-2
if uint32(d-c)<uint32(L){goto ad
}
z=c
aM=d
ae:bM= *_i32(a,uint32(l2)+8)
if bM!=2{goto af
}
O=z
ag:bO=e&127
*_u8(a,uint32(O))=uint8(bO)
o=aM
p=O+1
goto e
ad:aE= *_i32(a,uint32(l2)+24)
aF=1
aG=d-aE-20
aH=int32(uint32(aG)>>(uint(aF)%32))
if uint32(L)<uint32(aH){goto ah
}
aI=L
ai:aJ=aI+aG
N=Fn11479(m,aE,aF,aJ,21)
a=m.M
bK=m.ExcPending
if bK!=0{goto c
}
if N==0{g=c
h=d
goto a
}
bL= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=N
aK=20
aL=N+aK
z=aL+(c-bL)-aK
aM=aL+aJ
goto ae
ah:aI=aH
goto ai
af:bN=14
*_u8(a,uint32(z))=uint8(bN)
*_i32(a,uint32(l2)+8)=2
O=z+1
goto ag
B:P=j+2
if uint32(d-c)<uint32(P){goto aj
}
A=c
aV=d
ak:aW= *_i32(a,uint32(l2)+8)
if aW==2{goto al
}
t=A
aX=aW
am:if aX!=3{goto an
}
R=t
ao:aZ=8
bV=e<<(uint(aZ)%32)|int32(uint32(e&65280)>>(uint(aZ)%32))
*_u16(a,uint32(R))=uint16(bV)
o=aV
p=R+2
goto e
aj:aN= *_i32(a,uint32(l2)+24)
aO=1
aP=d-aN-20
aQ=int32(uint32(aP)>>(uint(aO)%32))
if uint32(P)<uint32(aQ){goto ap
}
aR=P
aq:aS=aR+aP
Q=Fn11479(m,aN,aO,aS,21)
a=m.M
bP=m.ExcPending
if bP!=0{goto c
}
if Q==0{g=c
h=d
goto a
}
bQ= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Q
aT=20
aU=Q+aT
A=aU+(c-bQ)-aT
aV=aU+aS
goto ak
ap:aR=aQ
goto aq
al:bR=15
*_u8(a,uint32(A))=uint8(bR)
bS= *_i32(a,uint32(l2)+8)
t=A+1
aX=bS
goto am
an:bT=66
*_u8(a,uint32(t)+2)=uint8(bT)
bU=9243
*_u16(a,uint32(t))=uint16(bU)
aY=3
*_i32(a,uint32(l2)+8)=aY
R=t+aY
goto ao
C:a0= *_i32(a,uint32(l2)+24)
a1=1
a2=d-a0-20
a3=int32(uint32(a2)>>(uint(a1)%32))
if uint32(S)<uint32(a3){goto ar
}
a4=S
as:a5=a4+a2
T=Fn11479(m,a0,a1,a5,21)
a=m.M
bW=m.ExcPending
if bW!=0{goto c
}
if T==0{g=c
h=d
goto a
}
bX= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=T
a6=20
a7=T+a6
B=a7+(c-bX)-a6
a8=a7+a5
goto D
ar:a4=a3
goto as
E:bY=15
*_u8(a,uint32(B))=uint8(bY)
bZ= *_i32(a,uint32(l2)+8)
u=B+1
ba=bZ
goto F
G:b0=74
*_u8(a,uint32(u)+2)=uint8(b0)
b1=10267
*_u16(a,uint32(u))=uint16(b1)
*_i32(a,uint32(l2)+8)=1
U=u+3
goto H
I:if f==i{goto at
}
W=f
bj=i
au:b9=15
*_u8(a,uint32(W))=uint8(b9)
g=W+1
h=bj
goto a
at:bc= *_i32(a,uint32(l2)+24)
C=1
bd=f-bc-20
be=int32(uint32(bd)>>(uint(C)%32))
if uint32(be)<=uint32(C){goto av
}
bf=be
aw:bg=bf+bd
V=Fn11479(m,bc,C,bg,21)
a=m.M
b7=m.ExcPending
if b7!=0{goto c
}
if V==0{g=f
h=i
goto a
}
b8= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=V
bh=20
bi=V+bh
W=bi+(f-b8)-bh
bj=bg+bi
goto au
av:bf=C
goto aw
J:bk= *_i32(a,uint32(l2)+24)
bl=1
bm=3
bn=i-bk-20
bo=int32(uint32(bn)>>(uint(bl)%32))
if uint32(bo)<=uint32(bm){goto ax
}
bp=bo
ay:bq=bp+bn
X=Fn11479(m,bk,bl,bq,21)
a=m.M
ca=m.ExcPending
if ca!=0{goto c
}
if X==0{g=f
h=i
goto a
}
cb= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=X
br=20
bs=X+br
D=bs+(f-cb)-br
bt=bq+bs
goto K
ax:bp=bm
goto ay
}
func Fn4575(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,o,p,N,O,P,Q,R,S,z,aA,aB,T,U,A,B int32
var C,V,c,e,q,b,aC,W,aD,r,D,E,X,Y,Z,F int32
var aa,ab,ac,s,t,aE,aF,ad,h,i,aG,aH,aI,aJ,ae,aK int32
var G,u,v,af,ag,ah,ai,aj,ak,H,aL,aM,al,am,w,aN int32
var j,I,J,an,aO,ao,d,ap,aP,aQ,x,K,aq,ar,as,at int32
var au,av,L,aR,aS,aw,ax,k,ay,aT,az,aU,aV,f,g,l int32
var n int32
y=l1<<1
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(o-p)<uint32(y){goto n
}
A=p
B=o
o:if l1==0{l=A
n=B
goto c
}
C=l0
V=l1
c=A
e=B
p:q=V-1
b= *_i32(a,uint32(C))
if b==8254{goto q
}
if b==175{goto r
}
if b==0{goto s
}
if uint32(b)<=1119{r=b<<1+22603168
goto f
}
if uint32(b+-8192)<=4351{r=b<<1+22589024
goto f
}
if uint32(b-19968)<=20991{r=b<<1+22574176
goto f
}
W= *(*int32)(unsafe.Add(a,_consts[11]))
if uint32(b)<uint32(W){goto i
}
aD= *(*int32)(unsafe.Add(a,_consts[12]))
if uint32(aD)<=uint32(b){goto i
}
r=(b-W)<<1+22656096
f:D=int32(*_u16(a,uint32(r)))
if D!=41713{goto t
}
d=11618
a:ap=128
aP=d|ap
*_u8(a,uint32(c)+1)=uint8(aP)
aQ=int32(uint32(d)>>8)|ap
*_u8(a,uint32(c))=uint8(aQ)
u:f=c+2
g=e
b:if q!=0{C=C+4
V=q
c=f
e=g
goto p
}
l=f
n=g
c: *_i32(a,uint32(l2)+4)=n
*_i32(a,uint32(l2))=l
return
n:N= *_i32(a,uint32(l2)+24)
O=1
P=o-N-20
Q=int32(uint32(P)>>(uint(O)%32))
if uint32(y)<uint32(Q){goto v
}
R=y
w:S=R+P
z=Fn11479(m,N,O,S,21)
a=m.M
aA=m.ExcPending
if aA!=0{goto d
}
if z==0{l=p
n=o
goto c
}
aB= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=z
T=20
U=z+T
A=U+(p-aB)-T
B=U+S
goto o
v:R=Q
goto w
d:return
g:K=q<<1+3
if uint32(e-c)<uint32(K){goto x
}
k=c
ay=e
y:aT=143
*_u8(a,uint32(k))=uint8(aT)
az=128
aU=x|az
*_u8(a,uint32(k)+2)=uint8(aU)
aV=int32(uint32(x)>>8)|az
*_u8(a,uint32(k)+1)=uint8(aV)
f=k+3
g=ay
goto b
j:d=ao+11553
goto a
z:an=j&65535
if uint32(an)<=255{goto A
}
if 32895<uint32(an){x=I
goto g
}
d=I
goto a
h: *_u8(a,uint32(c))=uint8(J)
f=c+1
g=e
goto b
q:J=126
goto h
r:x=41652
goto g
s:aC=0
*_u8(a,uint32(c))=uint8(aC)
f=c+1
g=e
goto b
k:I=j&65535
if 127<uint32(I){goto z
}
J=j
goto h
l:if b<=65292{goto B
}
switch b-65504{case 0:goto C
case 1:goto D
case 2:goto E
default:}
if b==65293{goto F
}
if b!=65340{goto m
}
d=8512
goto a
t:if D!=0{j=D
goto k
}
goto l
i:E=b-57344
if uint32(E)<=939{goto G
}
F=b-58284
if 939<uint32(F){goto l
}
aa=65535
ab=94
ac=base.I32_div_u_s(F&aa,ab)
x=(F-ac*ab-2655)&aa+ac<<8&65280
goto g
G:X=65535
Y=94
Z=base.I32_div_u_s(E&X,Y)
d=(E-Z*Y+Z<<8+29985)&X
goto a
m:s=22656560
t=1
H:aE=int32(*_u16(a,uint32(s)))
if aE==b{goto I
}
aF=int32(*_u16(a,uint32(s+2)))
if b==aF{ao=t
goto j
}
ad=t+2
if ad!=95{s=s+4
t=ad
goto H
}
h=22657840
i=3
J:aG=int32(*_u16(a,uint32(h)))
if b==aG{goto K
}
aH=int32(*_u16(a,uint32(h+2)))
if b==aH{goto L
}
aI=int32(*_u16(a,uint32(h+4)))
if b==aI{goto M
}
aJ=int32(*_u16(a,uint32(h+6)))
if b==aJ{w=i
goto e
}
ae=i+4
if ae!=391{h=h+8
i=ae
goto J
}
*_i32(a,uint32(l2)+4)=e
*_i32(a,uint32(l2))=c
Fn4757(m,b,3351,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto d
}
G=q<<1
u= *_i32(a,uint32(l2)+4)
v= *_i32(a,uint32(l2))
if uint32(G)<=uint32(u-v){f=v
g=u
goto b
}
af= *_i32(a,uint32(l2)+24)
ag=1
ah=u-af-20
ai=int32(uint32(ah)>>(uint(ag)%32))
if uint32(G)<uint32(ai){goto N
}
aj=G
O:ak=aj+ah
H=Fn11479(m,af,ag,ak,21)
a=m.M
aL=m.ExcPending
if aL!=0{goto d
}
if H==0{l=v
n=u
goto c
}
aM= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=H
al=20
am=H+al
f=am+(v-aM)-al
g=am+ak
goto b
E:d=8780
goto a
D:d=8562
goto a
C:d=8561
goto a
F:d=8541
goto a
P:if b!=8741{goto m
}
d=8514
goto a
B:if b==165{goto Q
}
if b!=8212{goto P
}
d=8509
goto a
Q:J=92
goto h
I:ao=t-1
goto j
e:aN=int32(*_u16(a,uint32(w<<1)+uint32(_consts[13])))
j=aN
goto k
M:w=i-1
goto e
L:w=i-2
goto e
K:w=i-3
goto e
N:aj=ai
goto O
A: *_u8(a,uint32(c)+1)=uint8(j)
aO=142
*_u8(a,uint32(c))=uint8(aO)
goto u
x:aq= *_i32(a,uint32(l2)+24)
ar=1
as=e-aq-20
at=int32(uint32(as)>>(uint(ar)%32))
if uint32(K)<uint32(at){goto R
}
au=K
S:av=au+as
L=Fn11479(m,aq,ar,av,21)
a=m.M
aR=m.ExcPending
if aR!=0{goto d
}
if L==0{l=c
n=e
goto c
}
aS= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=L
aw=20
ax=L+aw
k=ax+(c-aS)-aw
ay=ax+av
goto y
R:au=at
goto S
}
func Fn4591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,C,o,k,h,s,f,l,g,e,v,D,d,E,F,i int32
var G,n,w,x,y,H,z,P,Q,A,B,I,R,J,K,L int32
var N,j,q,S,T,O,U,a,b,t,r,p int32
u= *(*int32)(unsafe.Add(c,uint32(l0)))
C= *(*int32)(unsafe.Add(c,uint32(l1)))
o=u+C
if C==0{goto h
}
if l3==0{goto h
}
k=l2
h=u
i:s=h+1
f=int32(*(*int8)(unsafe.Add(c,uint32(h))))
l=f&255
if 0<=f{a=s
b=l
goto a
}
if l==128{goto j
}
if l==255{goto k
}
if s==o{goto l
}
g=h+2
e=int32(*(*uint8)(unsafe.Add(c,uint32(h)+1)))
if 4294967173<=uint32(f){goto m
}
if uint32(e)<48{goto c
}
n:if 57<uint32(e){goto e
}
if uint32(o)<=uint32(g){goto o
}
v=h+3
D=int32(*(*uint8)(unsafe.Add(c,uint32(h)+2)))
if 125<uint32((D+127)&255){goto p
}
if uint32(o)<=uint32(v){goto q
}
d=h+4
E=int32(*(*uint8)(unsafe.Add(c,uint32(h)+3)))
if 9<uint32((E-48)&255){goto r
}
F=10
i=((l*F+e)*126+D)*F+E
if uint32((f+112)&255)<=83{goto s
}
switch i-1726294{case 0:a=d
b=59277
goto a
case 1:goto t
case 2:goto u
default:}
if uint32(i-1726297)<=6{goto v
}
n=i-1687218
switch n-19057{case 0:goto w
case 1:goto x
default:}
if n!=7457{goto y
}
a=d
b=59335
a: *(*int32)(unsafe.Add(c,uint32(k)))=b
t=k+4
if uint32(o)<=uint32(a){r=t
p=a
goto d
}
if uint32(t)<uint32(l2+l3<<2){k=t
h=a
goto i
}
r=t
p=a
d: *(*int32)(unsafe.Add(c,uint32(l0)))=p
*(*int32)(unsafe.Add(c,uint32(l1)))=o-p
return(r-l2)>>2
h:r=l2
p=u
goto d
j:a=s
b= -1
goto a
k:a=s
b= -1
goto a
l: *(*int32)(unsafe.Add(c,uint32(k)))= -1
r=k+4
p=o
goto d
c:K=e+ -64
if 6<uint32((f+95)&255){goto f
}
if e==127{goto f
}
if 96<uint32(K&255){goto f
}
if base.I32_extend8_s(e)<0{goto z
}
L= -64
A:a=g
b=l*96+e+L+43110
goto a
e:if 6<=uint32((f+86)&255){goto B
}
if uint32((e+1)&255)<162{goto c
}
C:if 4294967287<uint32(f){goto D
}
J= -170
E:a=g
b=(J+l)*94+e+57183
goto a
m:if 83<uint32((f+112)&255){goto e
}
if 47<uint32(e){goto n
}
goto e
o: *(*int32)(unsafe.Add(c,uint32(k)))= -1
r=k+4
p=g
goto d
p:a=v
b= -1
goto a
q:a=v
b= -1
goto a
r:a=d
b= -1
goto a
s:if 2924793<uint32(i){goto F
}
G=i-1810682
G:a=d
b=G
goto a
F:G= -1
goto G
t:a=d
b=59279
goto a
u:a=d
b=59278
goto a
v:a=d
b=i-1667017
goto a
y:if uint32(i-1706277)<=1{goto H
}
switch n-19061{case 0:a=d
b=59442
goto a
case 1:goto I
case 2:goto J
case 3:goto K
default:}
if 39419<uint32(n){goto L
}
w=0
x=205
M:y=w+x
H=1
z=y>>(uint(H)%32)
P=int32(*(*uint16)(unsafe.Add(c,uint32(y&2147483646<<(uint(H)%32))+uint32(_consts[14]))))
if uint32(n)<uint32(P){goto N
}
Q=int32(*(*uint16)(unsafe.Add(c,uint32(y<<1|2)+uint32(_consts[14]))))
if uint32(n&65535)<=uint32(Q){I=z
goto O
}
A=z+1
B=x
P:if A<=B{w=A
x=B
goto M
}
I= -1
O:R=int32(*(*uint16)(unsafe.Add(c,uint32(I<<1)+uint32(_consts[15]))))
a=d
b=n+R
goto a
x:a=d
b=59430
goto a
w:a=d
b=59422
goto a
H:a=d
b=i-1646842
goto a
K:a=d
b=59492
goto a
J:a=d
b=59476
goto a
I:a=d
b=59459
goto a
L:a=d
b= -1
goto a
N:A=w
B=z-1
goto P
B:if uint32(f)<4294967288{goto c
}
if 162<=uint32((e+1)&255){goto C
}
goto c
D:J= -242
goto E
f:if e==127{goto Q
}
if 190<uint32(K&255){goto R
}
N=l*192+e
j=N-24832
if uint32(j)<6443{goto b
}
q=N-24768
if uint32(j)<=7870{goto S
}
if uint32(j)<16698{goto b
}
if uint32(j)<=16702{goto T
}
if 80<uint32(q-24080){goto b
}
O=int32(*(*uint16)(unsafe.Add(c,uint32(q<<1)+uint32(_consts[16]))))
if O!=0{a=g
b=O
goto a
}
b:if uint32(f)<4294967210{goto g
}
if uint32((f+80)&255)<72{goto g
}
if uint32(e)<=160{goto g
}
a=g
b= -1
goto a
z:L= -65
goto A
Q:a=g
b= -1
goto a
R:a=g
b= -1
goto a
S:if j==6499{goto b
}
if j==7615{goto b
}
if 4294967282<uint32(q-7830){goto b
}
if j==7807{goto b
}
S=int32(*(*uint16)(unsafe.Add(c,uint32(q<<1)+uint32(_consts[17]))))
a=g
b=S
goto a
T:T=int32(*(*uint16)(unsafe.Add(c,uint32(q<<1)+uint32(_consts[18]))))
a=g
b=T
goto a
g:U=int32(*(*uint16)(unsafe.Add(c,uint32(j<<1)+uint32(_consts[19]))))
a=g
b=U
goto a
}
func Fn4619(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,t,L,g,u,l,N,n,v,o,h,i,O,P int32
var w,d,e,Q,R,S,T,x,U,V,f,y,z,A,B,C int32
var D,E,F,p,W,q,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,c,an,r,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,s,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,G,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,j,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,H,bg,bh,bi,bj,bk,bl,bm,bn,b,k,bo int32
I=m.G0
J=m.G4
if I-J<65536{goto o
}
K=m.G0
m.G0=K-32
if uint32(l0)<=1119{g=l0<<1+22603168
goto f
}
if uint32(l0+-8192)<=4351{g=l0<<1+22589024
goto f
}
if uint32(l0-19968)<=20991{g=l0<<1+22574176
goto f
}
t= *(*int32)(unsafe.Add(a,_consts[11]))
if l0<t{goto j
}
L= *(*int32)(unsafe.Add(a,_consts[12]))
if L<=l0{goto j
}
g=(l0-t)<<1+22656096
f:u=int32(*_u16(a,uint32(g)))
if u!=0{n=u
goto k
}
p:if l0<=65339{goto q
}
switch l0-65504{case 0:goto r
case 1:goto s
case 2:goto t
default:}
if l0!=65340{goto g
}
c=8512
c:if uint32(c-161)<=62{goto u
}
if uint32(c)<=32382{goto v
}
if 37502<uint32(c){goto d
}
aZ=int32(*_u8(a,uint32(l1)+29))
if aZ<<8!=2048{goto w
}
l: *_i32(a,uint32(l1)+28)=2048
H= -1
bg= *_i32(a,uint32(l1)+24)
bh= *_i32(a,uint32(l1)+16)
bi=m.T0[bh].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>8)-94,bg)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi<0{b=H
goto b
}
bk= *_i32(a,uint32(l1)+24)
bl= *_i32(a,uint32(l1)+16)
bm=m.T0[bl].(func(*base.Module,int32,int32)int32)(m,c&127,bk)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if 0<=bm{goto d
}
b=H
b:k=b
h:bo=m.G0
m.G0=bo+32
return k
o:base.Wasm_trap_unreachable()
for{}
d:b=0
goto b
x: *_i32(a,uint32(l1)+28)=0
goto d
i:W=int32(*_u8(a,uint32(l1)+29))
if W!=0{goto y
}
z:aj= *_i32(a,uint32(l1)+24)
ak= *_i32(a,uint32(l1)+16)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,p,aj)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<=al{goto x
}
k= -1
goto h
g:h=22656560
i=1
A:O=int32(*_u16(a,uint32(h)))
if O==l0{goto B
}
P=int32(*_u16(a,uint32(h+2)))
if l0==P{E=i
goto m
}
w=i+2
if w!=95{h=h+4
i=w
goto A
}
d=22657840
e=3
C:Q=int32(*_u16(a,uint32(d)))
if Q==l0{goto D
}
R=int32(*_u16(a,uint32(d+2)))
if l0==R{goto E
}
S=int32(*_u16(a,uint32(d+4)))
if l0==S{goto F
}
T=int32(*_u16(a,uint32(d+6)))
if l0==T{f=e
goto e
}
x=e+4
if x!=391{d=d+8
e=x
goto C
}
if l0==0{goto G
}
U=Fn4752(m,l0,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if 0<=U{goto d
}
k= -1
goto h
k:v=24159
if uint32((n+v)&65535)<=uint32(v){goto g
}
o=n&65535
if 127<uint32(o){c=o
goto c
}
p=o
goto i
j:l=l0-57344
if 1879<uint32(l){goto p
}
N=base.I32_div_u_s(l&65535,int32(94))
n=N*162+l+32545
goto k
H:c=8514
goto c
q:if l0==165{goto I
}
if l0==8741{goto H
}
if l0!=65293{goto g
}
c=8541
goto c
I:c=8559
goto c
t:c=8780
goto c
s:c=8562
goto c
r:c=8561
goto c
n:if l0!=0{c=F
goto c
}
p=0
goto i
m:F=E+11553
goto n
B:E=i-1
goto m
e:if 20<uint32(f){goto J
}
y=8634
K:if 27<uint32(f){goto L
}
z=y
M:A=f+z
B=65535
C=94
D=base.I32_div_u_s(A&B,C)
F=D<<8+(A-D*C+33)&B+8448
goto n
E:f=e-2
goto e
F:f=e-1
goto e
D:f=e-3
goto e
G:p=0
goto i
a:return 0
J:y=8624
goto K
L:z=8244
goto M
y:q= -1
X= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(l1)+16)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,27,X)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<0{b=q
goto b
}
ab= *_i32(a,uint32(l1)+24)
ac= *_i32(a,uint32(l1)+16)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,40,ab)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<0{b=q
goto b
}
af= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+16)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,66,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<0{b=q
goto b
}
goto z
u:an=int32(*_u8(a,uint32(l1)+29))
if an<<8!=256{goto N
}
O: *_i32(a,uint32(l1)+28)=256
aA= *_i32(a,uint32(l1)+24)
aB= *_i32(a,uint32(l1)+16)
aC=m.T0[aB].(func(*base.Module,int32,int32)int32)(m,c&127,aA)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if 0<=aC{goto d
}
k= -1
goto h
N:r= -1
ao= *_i32(a,uint32(l1)+24)
ap= *_i32(a,uint32(l1)+16)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,27,ao)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq<0{b=r
goto b
}
as= *_i32(a,uint32(l1)+24)
at= *_i32(a,uint32(l1)+16)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,40,as)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au<0{b=r
goto b
}
aw= *_i32(a,uint32(l1)+24)
ax= *_i32(a,uint32(l1)+16)
ay=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,73,aw)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<0{b=r
goto b
}
goto O
v:aE=int32(*_u8(a,uint32(l1)+29))
if aE<<8!=512{goto P
}
Q: *_i32(a,uint32(l1)+28)=512
G= -1
aR= *_i32(a,uint32(l1)+24)
aS= *_i32(a,uint32(l1)+16)
aT=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>8),aR)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT<0{b=G
goto b
}
aV= *_i32(a,uint32(l1)+24)
aW= *_i32(a,uint32(l1)+16)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,c&127,aV)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if 0<=aX{goto d
}
b=G
goto b
P:s= -1
aF= *_i32(a,uint32(l1)+24)
aG= *_i32(a,uint32(l1)+16)
aH=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,27,aF)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH<0{b=s
goto b
}
aJ= *_i32(a,uint32(l1)+24)
aK= *_i32(a,uint32(l1)+16)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,36,aJ)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<0{b=s
goto b
}
aN= *_i32(a,uint32(l1)+24)
aO= *_i32(a,uint32(l1)+16)
aP=m.T0[aO].(func(*base.Module,int32,int32)int32)(m,66,aN)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP<0{b=s
goto b
}
goto Q
w:j= -1
a0= *_i32(a,uint32(l1)+24)
a1= *_i32(a,uint32(l1)+16)
a2=m.T0[a1].(func(*base.Module,int32,int32)int32)(m,27,a0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2<0{b=j
goto b
}
a4= *_i32(a,uint32(l1)+24)
a5= *_i32(a,uint32(l1)+16)
a6=m.T0[a5].(func(*base.Module,int32,int32)int32)(m,36,a4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6<0{b=j
goto b
}
a8= *_i32(a,uint32(l1)+24)
a9= *_i32(a,uint32(l1)+16)
ba=m.T0[a9].(func(*base.Module,int32,int32)int32)(m,40,a8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba<0{b=j
goto b
}
bc= *_i32(a,uint32(l1)+24)
bd= *_i32(a,uint32(l1)+16)
be=m.T0[bd].(func(*base.Module,int32,int32)int32)(m,63,bc)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<0{b=j
goto b
}
goto l
goto l
}
func Fn4780(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,b,h,ac,l,ad,s,ae,af,y,ag,ah,ai,n,aj,z int32
var ak,al,c,am,an,j,ao,ap,aq,ar,as,at,au,A,o,B int32
var C,D,av,E,aw,p,ax,t,F,ay,az,aA,u,G,H,aB int32
var q,I,aC,aD,d,aE,aF,k,aG,aH,aI,aJ,aK,aL,aM,J int32
var K,L,aN,aO,r,aP,v,N,aQ,aR,aS,i,f,g,O,P int32
var Q,w,R,S,aT,x,T,U,aU,aV,V,aW,aX,W,aY,aZ int32
var X,a0,a1,Y,a2,a3,Z,a4,aa int32
var e,a5,a6,a7,a8,a9,ba,bb,bc int64
ab=m.G0
b=ab-176
m.G0=b
e=0
*_i64(a,uint32(b)+168)=e
*_i64(a,uint32(b)+160)=e
*_i64(a,uint32(b)+152)=e
*_i64(a,uint32(b)+144)=e
*_i64(a,uint32(b)+136)=e
*_i64(a,uint32(b)+128)=e
*_i64(a,uint32(b)+120)=e
*_i64(a,uint32(b)+112)=e
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=e
*_i64(a,uint32(b)+88)=e
h= *_i32(a,uint32(l0)+28)
if l2!=0{goto i
}
*_i32(a,uint32(b)+8)=0
if uint32(h-4)<=4294967292{goto j
}
z=l0+48
ak=int32(*_u8(a,uint32(l0)+56))
if ak==10{goto k
}
c=z
l:am=int32(*_u8(a,uint32(c)+8))
if am!=7{goto m
}
j= *_i32(a,uint32(c))
ao= *_i32(a,uint32(j))
if uint32(ao)<2{goto d
}
ap=Fn13279(m,j)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=ap
ar=int32(*_u8(a,uint32(j)+4))
if ar&64!=0{goto d
}
as= *_i32(a,uint32(j))
*_i32(a,uint32(j))=as-1
at=int32(*_u8(a,uint32(c)+8))
if at==7{goto d
}
Fn11503(m,9,1,0,6,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=b+176
return
n:if R!=0{}
*_i64(a,uint32(Q-8))=0
aV= *_i32(a,uint32(i))
V=0
Fn4769(m,b+160,aV,V,V)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(b)+112)
if aX!=0{goto o
}
Y=0
a2=Fn4771(m,w,g,b+160,Y,f,Y)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Z=a2
p:Fn4772(m,b+160)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if Z!=0{goto q
}
aa=2
r: *_i32(a,uint32(l1)+8)=aa
goto b
s:x= *_i32(a,uint32(b)+8)
if x!=0{goto t
}
T=9
u:if x!=0{goto v
}
U=13
w:Fn11503(m,T,4,x,U,N)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
c:O=16
P=l0+O
Q= *_i32(a,uint32(P))
w=Q-O
R= *_i32(a,uint32(w))
if R!=0{goto n
}
S=0
Fn13876(m,S,9058008,S)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
f:I=l0- -64
aC=int32(*_u8(a,uint32(l0)+72))
if aC==10{goto x
}
d=I
y:aE=int32(*_u8(a,uint32(d)+8))
if aE!=7{goto z
}
k= *_i32(a,uint32(d))
aG= *_i32(a,uint32(k))
if uint32(aG)<2{goto e
}
aH=Fn13279(m,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=aH
aJ=int32(*_u8(a,uint32(k)+4))
if aJ&64!=0{goto e
}
aK= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aK-1
aL=int32(*_u8(a,uint32(d)+8))
if aL==7{goto e
}
Fn11503(m,9,2,0,6,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
i: *_i32(a,uint32(b)+8)=0
if uint32(h-5)<=4294967292{goto A
}
s=l0+48
ae=int32(*_u8(a,uint32(l0)+56))
if ae==6{goto B
}
y=Fn11520(m,s,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if y!=0{q=y
goto f
}
Fn11503(m,9,1,0,4,s)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
A:Fn11502(m,2,4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
ad=m.ExcPending
if ad==0{goto b
}
a:return
B:af= *_i32(a,uint32(s))
q=af
goto f
j:Fn11502(m,1,3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
n=0
Fn11503(m,1,n,n,n,n)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
k:al= *_i32(a,uint32(z))
c=al+8
goto l
m:Fn11503(m,9,1,0,6,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
d:A=1
o=0
if h==A{i=c
f=o
g=o
goto c
}
B=int32(*_u8(a,uint32(l0)+72))
if B==3{p=A
goto g
}
if B!=2{goto C
}
p=0
g:if h!=3{goto D
}
ax=int32(*_u8(a,uint32(l0)+88))
if ax==1{goto E
}
F=l0+80
ay=Fn11608(m,F,b+112,b+88,b+8)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto F
}
G:Fn11603(m,b+88)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
i=c
f=p
g=o
goto c
C:C=l0- -64
D=Fn11523(m,C,2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if D!=2{p=base.B2i32(D!=0)
goto g
}
E=2
Fn11503(m,9,E,0,E,C)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
D:i=c
f=p
g=o
goto c
F:u= *_i32(a,uint32(b)+8)
if u!=0{goto H
}
G=9
I:if u!=0{goto J
}
H=13
K:Fn11503(m,G,3,u,H,F)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
E:t=0
*_i32(a,uint32(b)+88)=t
*_i32(a,uint32(b)+112)=t
*_i32(a,uint32(b)+8)=t
goto G
H:G=11
goto I
J:H=0
goto K
x:aD= *_i32(a,uint32(I))
d=aD+8
goto y
z:Fn11503(m,9,2,0,6,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
e:if h==2{goto L
}
J=int32(*_u8(a,uint32(l0)+88))
if J==3{r=1
goto h
}
if J!=2{goto M
}
r=0
h:if h!=4{i=d
f=r
g=q
goto c
}
aP=int32(*_u8(a,uint32(l0)+104))
if aP==1{goto N
}
N=l0+96
aQ=Fn11608(m,N,b+112,b+88,b+8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto s
}
O:Fn11603(m,b+88)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
i=d
f=r
g=q
goto c
L:i=d
f=0
g=q
goto c
M:K=l0+80
L=Fn11523(m,K,3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if L!=2{r=base.B2i32(L!=0)
goto h
}
Fn11503(m,9,3,0,2,K)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
N:v=0
*_i32(a,uint32(b)+88)=v
*_i32(a,uint32(b)+112)=v
*_i32(a,uint32(b)+8)=v
goto O
t:T=11
goto u
v:U=0
goto w
o:W=0
*_i32(a,uint32(b)+12)=W
a5= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+16)=a5
a6= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+24)=a6
a7= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+32)=a7
a8= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+40)=a8
a9= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+48)=a9
ba= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+56)=ba
bb= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+64)=bb
bc= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+72)=bc
aY= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+80)=aY
aZ=int32(*_u8(a,uint32(l0)+24))
if aZ==8{goto P
}
X=W
Q: *_i32(a,uint32(b)+8)=X
*_i32(a,uint32(b)+84)=0
a0=Fn4771(m,w,g,b+160,3552,f,b+8)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Z=a0
goto p
P:X=P
goto Q
q:aa=3
goto r
}
func Fn5148(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,b,K,L,c,N,d,e,O,f,g,h,n,o,p,i int32
var q,j,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,r,s int32
var ar,t,u,as,at,v,w,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD,x,y,aE,z,A,aF,aG,aH,aI,aJ,aK,aL,aM,aN,B int32
var C,aO,aP,aQ,D,E,aR,F,G,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,k,a1,l,H,a2,a3,a4,I,a5,a6 int32
var a7,a8,a9,ba,bb,bc,bd,be,bf,bg int64
var bh float64
_=a3
J=m.G0
b=J-48
m.G0=b
K= *_i32(a,uint32(l0)+28)
if K!=0{goto g
}
c= *(*int32)(unsafe.Add(a,_consts[20]))
if c==0{goto b
}
N=int32(*_u8(a,uint32(c)))
if N==0{goto b
}
d=Fn37997(m,c)
a=m.M
e= *(*int32)(unsafe.Add(a,_consts[21]))
if e==0{goto c
}
O=Fn37997(m,e)
a=m.M
if uint32(O)<uint32(d){goto c
}
f=0
if d==f{j=f
goto d
}
g=e
h=c
n=d
h:o=int32(*_u8(a,uint32(g)))
p=int32(*_u8(a,uint32(h)))
if o==p{goto i
}
j=o-p
d:if j==0{goto b
}
c:Fn13870(m,2,8874591,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
e:m.G0=b+48
return
g:Fn11501(m)
a=m.M
L=m.ExcPending
if L==0{goto e
}
a:return
b:Q=Fn13254(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=Q
S=Fn13254(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+40)=775
*_i32(a,uint32(b)+32)=S
U=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
Fn11552(m,b+32,8952780,14,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*(*uint8)(unsafe.Add(a,_consts[23])))
Fn11552(m,b+32,8816895,18,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
Fn11552(m,b+32,8996803,15,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
Fn11552(m,b+32,8559574,27,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
Fn11552(m,b+32,8736628,27,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
Fn11552(m,b+32,8475740,21,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
Fn11552(m,b+32,8427403,16,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
Fn11552(m,b+32,8827234,23,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
a7= *(*int64)(unsafe.Add(a,_consts[30]))
Fn11550(m,b+32,8797805,27,a7)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
a8= *(*int64)(unsafe.Add(a,_consts[31]))
Fn11550(m,b+32,8714987,26,a8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
a9= *(*int64)(unsafe.Add(a,_consts[32]))
Fn11550(m,b+32,8669371,31,a9)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
ba= *(*int64)(unsafe.Add(a,_consts[33]))
Fn11550(m,b+32,8592013,29,ba)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
bh= *(*float64)(unsafe.Add(a,_consts[34]))
Fn11553(m,b+32,8963601,29,bh)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
bb= *(*int64)(unsafe.Add(a,_consts[35]))
Fn11550(m,b+32,8452914,29,bb)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
bc= *(*int64)(unsafe.Add(a,_consts[36]))
Fn11550(m,b+32,8685973,23,bc)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[37]))
if r!=0{goto j
}
s=9844351
k:Fn11555(m,b+32,8799260,30,s)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[38]))
if t!=0{goto l
}
u=9844351
m:Fn11555(m,b+32,8934415,26,u)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
bd= *(*int64)(unsafe.Add(a,_consts[39]))
Fn11550(m,b+32,8870386,21,bd)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[40]))
if v!=0{goto n
}
w=9844351
o:Fn11555(m,b+32,8836838,17,w)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
Fn11552(m,b+32,8401838,22,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
Fn11552(m,b+32,8537563,21,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
Fn11552(m,b+32,8576558,23,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
Fn11552(m,b+32,8986401,28,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
be= *(*int64)(unsafe.Add(a,_consts[45]))
Fn11550(m,b+32,8797896,26,be)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[46]))
if x!=0{goto p
}
y=9844351
q:Fn11555(m,b+32,8827258,21,y)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[47]))
if z!=0{goto r
}
A=9844351
s:Fn11555(m,b+32,8958400,18,A)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
Fn11552(m,b+32,8407661,28,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
Fn11552(m,b+32,8407571,23,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
Fn11552(m,b+32,8572958,37,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
bf= *(*int64)(unsafe.Add(a,_consts[51]))
Fn11550(m,b+32,8722303,30,bf)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
bg= *(*int64)(unsafe.Add(a,_consts[52]))
Fn11550(m,b+32,8798013,23,bg)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[20]))
if B!=0{goto t
}
C=9844351
u:Fn11555(m,b+32,8814908,20,C)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
Fn11552(m,b+32,8596760,23,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[54]))
if D!=0{goto v
}
E=9844351
w:Fn11555(m,b+32,9077686,15,E)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[55]))
if F!=0{goto x
}
G=9844351
y:Fn11555(m,b+32,8661483,20,G)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn11557(m,l1,8579065,10,b+32)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn13254(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=aU
Fn11555(m,b+16,8742621,7,9432964)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn11555(m,b+16,8935450,20,8958481)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn11557(m,l1,8742621,7,b+16)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn13254(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aZ
k=0
a1= *(*int32)(unsafe.Add(a,_consts[56]))
if k<a1{goto z
}
f:Fn11557(m,l1,8458173,9,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto e
i:i=1
q=n-i
if q!=0{g=g+i
h=h+i
n=q
goto h
}
j=f
goto d
j:s=r
goto k
l:u=t
goto m
n:w=v
goto o
p:y=x
goto q
r:A=z
goto s
t:C=B
goto u
v:E=D
goto w
x:G=F
goto y
z:l=k
H=k
A:a2= *(*int32)(unsafe.Add(a,_consts[57]))
a3=Fn5149(m,a2+l,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
I=H+1
a5= *(*int32)(unsafe.Add(a,_consts[56]))
if I<a5{l=l+12
H=I
goto A
}
goto f
goto f
}
func Fn6680(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64)int32{a:=m.M
var ap,b,z,f,g,aq,A,ar,c,as,B,h,at,C,D,E int32
var au,r,u,F,G,i,j,av,H,aw,I,ax,ay,az,J,aA int32
var K,aB,aC,v,w,aD,L,aE,N,aF,aG,O,aH,P,aI,Q int32
var aJ,R,aK,aL,s,x,S,k,l,aM,T,aN,U,d,aO,n int32
var aP,V,aQ,W,aR,aS,o,t,X,Y,Z,e,p,aT,aa,ab int32
var aU,ac,y,aV,ad,ae,aW,af,aX,ag,aY,aZ,a0,a1,a2,ah int32
var a3,ai,a4,a5,q,aj,a6,ak,a7,al,a8,a9,am,ba,bb,an int32
var bc,ao,bd,be,bf int32
_,_=ax,a0
ap=m.G0
b=ap-48
m.G0=b
z= *_i32(a,uint32(l5))
f=Fn37997(m,z)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
A=g+20
if f!=0{goto k
}
l:ar=0
*_u8(a,uint32(f+A))=uint8(ar)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=g
c=Fn11470(m,l4,16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
B=(l1+28)& -8
h=Fn11462(m,B)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(h)+16)=l1
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
C=h+20
D=0
E=base.B2i32(l1==D)
if E==D{goto m
}
n: *_i32(a,uint32(c)+8)=262
*_i32(a,uint32(c))=h
au=0
*_u8(a,uint32(l1+C))=uint8(au)
if 2<=uint32(l4){goto o
}
p:ax=Fn12020(m,l2,b+32,b,l4,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(b)+41))
if az==0{goto c
}
J= *_i32(a,uint32(b)+32)
aA= *_i32(a,uint32(J))
K=aA-1
*_i32(a,uint32(J))=K
if K!=0{goto c
}
aB= *_i32(a,uint32(b)+32)
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c:v=0
q:w=v+c
aD=int32(*_u8(a,uint32(w+9)))
if aD==0{goto d
}
L= *_i32(a,uint32(w))
aE= *_i32(a,uint32(L))
N=aE-1
*_i32(a,uint32(L))=N
if N!=0{goto d
}
aF= *_i32(a,uint32(w))
Fn13802(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d:O=v+16
if l4<<4!=O{v=O
goto q
}
Fn11415(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
P=int32(*_u8(a,uint32(b)+8))
if P!=7{goto r
}
s= *_i32(a,uint32(b))
x= *_i32(a,uint32(s)+24)
S= *_i32(a,uint32(l6))
k=Fn37997(m,S)
a=m.M
l=Fn11462(m,(k+28)&-8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
T=l+20
if k!=0{goto s
}
t:aN=0
*_u8(a,uint32(k+T))=uint8(aN)
*_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=l
U=x+1
d=Fn11470(m,U,16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
n=Fn11462(m,B)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(n)+16)=l1
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
V=n+20
if E==0{goto u
}
v: *_i32(a,uint32(d)+8)=262
*_i32(a,uint32(d))=n
aQ=0
*_u8(a,uint32(l1+V))=uint8(aQ)
W= *_i32(a,uint32(s)+20)
if W!=0{goto w
}
x:aW=int32(*_u8(a,uint32(b)+9))
if aW==0{goto e
}
af= *_i32(a,uint32(b))
aX= *_i32(a,uint32(af))
ag=aX-1
*_i32(a,uint32(af))=ag
if ag!=0{goto e
}
aY= *_i32(a,uint32(b))
Fn13802(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e:a0=Fn12020(m,l3,b+16,b,U,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(b)+25))
if a2==0{goto f
}
ah= *_i32(a,uint32(b)+16)
a3= *_i32(a,uint32(ah))
ai=a3-1
*_i32(a,uint32(ah))=ai
if ai!=0{goto f
}
a4= *_i32(a,uint32(b)+16)
Fn13802(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f:if uint32(x)<=2147483646{goto y
}
g:Fn11415(m,d)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(b)+9))
if bb==0{goto h
}
an= *_i32(a,uint32(b))
bc= *_i32(a,uint32(an))
ao=bc-1
*_i32(a,uint32(an))=ao
if ao!=0{goto h
}
bd= *_i32(a,uint32(b))
Fn13802(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
h:Fn6681(m,l0,l1,l3,l7)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b:m.G0=b+48
return base.B2i32(P==7)
a:return 0
k:base.MemoryCopy(m,A,z,f)
goto l
m:base.MemoryCopy(m,C,l0,l1)
goto n
o:r=c+24
u=l5+4
F=l4-1
z:G= *_i32(a,uint32(u))
i=Fn37997(m,G)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
H=j+20
if i!=0{goto A
}
B: *_i32(a,uint32(r))=262
*_i32(a,uint32(r-8))=j
aw=0
*_u8(a,uint32(i+H))=uint8(aw)
I=F-1
if I!=0{r=r+16
u=u+4
F=I
goto z
}
goto p
A:base.MemoryCopy(m,H,G,i)
goto B
r:aI=int32(*_u8(a,uint32(b)+9))
if aI==0{goto b
}
Q= *_i32(a,uint32(b))
aJ= *_i32(a,uint32(Q))
R=aJ-1
*_i32(a,uint32(Q))=R
if R!=0{goto b
}
aK= *_i32(a,uint32(b))
Fn13802(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
s:base.MemoryCopy(m,T,S,k)
goto t
u:base.MemoryCopy(m,V,l0,l1)
goto v
w:aR= *_i32(a,uint32(s)+8)
aS= *_i32(a,uint32(s)+16)
o=aS
t=1
X=W
C:Y=o+8
Z=int32(*_u8(a,uint32(Y)))
if Z!=0{goto D
}
ad=t
E:ae=X-1
if ae!=0{o=32-aR<<2&16+o
t=ad
X=ae
goto C
}
goto x
D:e=d+t<<4
p= *_i32(a,uint32(o))
if Z!=10{goto F
}
ab= *_i32(a,uint32(p)+8)
aU= *_i32(a,uint32(p)+12)
ac= *_i32(a,uint32(p)+16)
*_i32(a,uint32(e)+8)=ac
*_i32(a,uint32(e)+4)=aU
*_i32(a,uint32(e))=ab
if ac&65280==0{goto i
}
y=ab
G:aV= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aV+1
i:ad=t+1
goto E
F:aT= *_i32(a,uint32(o+4))
aa= *_i32(a,uint32(Y))
*_i32(a,uint32(e)+8)=aa
*_i32(a,uint32(e)+4)=aT
*_i32(a,uint32(e))=p
if aa&65280!=0{y=p
goto G
}
goto i
y:q=d
aj=x+1
H:a6=int32(*_u8(a,uint32(q+9)))
if a6==0{goto j
}
ak= *_i32(a,uint32(q))
a7= *_i32(a,uint32(ak))
al=a7-1
*_i32(a,uint32(ak))=al
if al!=0{goto j
}
a8= *_i32(a,uint32(q))
Fn13802(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
j:am=aj-1
if am!=0{q=q+16
aj=am
goto H
}
goto g
goto g
}
func Fn7154(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var a4,c,a5,a6,a7,a8,a9,g,o,Q,p,ba,q,bb,bc,R int32
var bd,S,h,T,U,V,r,i,be,bf,bg,W,bh,X,Y,Z int32
var aa,j,bi,bj,bk,bl,ab,bm,bn,ac,ad,ae,bo,af,bp,s int32
var bq,ag,ah,br,ai,aj,bs,bt,bu,ak,b,e,al,am,bv,bw int32
var t,an,u,bx,v,by,bz,ao,bA,ap,aq,ar,as,bB,bC,w int32
var at,x,bD,y,bE,bF,au,bG,av,aw,ax,ay,bH,bI,bJ,bK int32
var bL,az,k,z,aA,A,bM,B,bN,bO,aB,bP,aC,C,aD,aE int32
var bQ,aF,l,D,aG,E,bR,F,bS,bT,aH,bU,aI,G,aJ,aK int32
var bV,aL,bW,f,H,n,I,aM,J,bX,K,bY,bZ,aN,b0,aO int32
var aP,aQ,aR,aS,b1,b2,aT,b3,aU,L,b4,d,aV,N,aW,O int32
var b5,P,b6,b7,aX,b8,aY,aZ,a0,a1,b9,ca,cb,a2,cc,a3 int32
var cd int32
var ce int64
var cf float64
_,_,_,_,_,_,_,_,_=bb,bf,bj,by,bE,bN,bS,bY,b6
a4=m.G0
c=a4-32
m.G0=c
a5=int32(*_u8(a,uint32(l2)+8))
if a5==11{goto i
}
j:a9= *_i32(a,uint32(l2)+16)
if a9!=0{goto k
}
l:ac= *_i32(a,uint32(l2)+12)
if ac&4!=0{goto m
}
ad=9037322
n:if ac&1!=0{goto o
}
ae=ad
p:bo=int32(*_u8(a,uint32(l2)+12))
if bo&32!=0{goto q
}
af=9844351
r:bp= *_i32(a,uint32(l2)+32)
if bp&33554431==0{goto f
}
ce= *_i64(a,uint32(l2)+28)
*_i64(a,uint32(c)+24)=ce
s=Fn11835(m,c+24)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if s==0{goto f
}
e=s
al=0
am=s+20
s: *_i32(a,uint32(c+16))=l1
*_i32(a,uint32(c)+12)=am
*_i32(a,uint32(c)+8)=ae
*_i32(a,uint32(c)+4)=af
*_i32(a,uint32(c))=l3
Fn13747(m,l0,9603498,c)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=int32(*_u8(a,uint32(l2)+8))
switch bw-2{case 0:goto t
case 1:goto u
default:case 3:goto v
case 4:goto w
case 5:goto x
case 6:goto y
}
aL=Fn13655(m,l2)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
f=aL
H=aL
z:n= *_i32(a,uint32(H)+16)
I= *_i32(a,uint32(l0))
if I!=0{goto A
}
K=n
B:bY=Fn13743(m,l0,K,0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
aN= *_i32(a,uint32(l0))
b0= *_i32(a,uint32(aN)+16)
aO=K
aP=aN
aQ=b0
C:if n!=0{goto D
}
E:aS= *_i32(a,uint32(l0))
*_i32(a,uint32(aS)+16)=aO
if f==0{L=aS
goto g
}
b1=int32(*_u8(a,uint32(f)+4))
if b1&64!=0{goto e
}
b2= *_i32(a,uint32(f))
aT=b2-1
*_i32(a,uint32(f))=aT
if aT!=0{goto e
}
Fn11415(m,f)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
e:aU= *_i32(a,uint32(l0))
if aU!=0{L=aU
goto g
}
P=3
F:b6=Fn13743(m,l0,P,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aX= *_i32(a,uint32(l0))
b8= *_i32(a,uint32(aX)+16)
aY=P
aZ=b8
a0=aX
G:a1=aZ+a0
b9=int32(*(*uint8)(unsafe.Add(a,_consts[58])))
*_u8(a,uint32(a1)+22)=uint8(b9)
ca=int32(*(*uint16)(unsafe.Add(a,_consts[59])))
*_u16(a,uint32(a1)+20)=uint16(ca)
cb= *_i32(a,uint32(l0))
*_i32(a,uint32(cb)+16)=aY
if al!=0{goto d
}
a2= *_i32(a,uint32(e)+4)
if a2&64!=0{goto d
}
cc= *_i32(a,uint32(e))
a3=cc-1
*_i32(a,uint32(e))=a3
if a3!=0{goto d
}
if a2&128!=0{goto H
}
Fn11415(m,e)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
d:m.G0=c+32
return
i:a6= *_i32(a,uint32(l2)+24)
a7=Fn11542(m,l2,l1,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7== -1{goto d
}
goto j
a:return
k:g=Fn37997(m,l3)
a=m.M
o= *_i32(a,uint32(l0))
if o!=0{goto I
}
q=g
J:bb=Fn13743(m,l0,q,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
R= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(R)+16)
S=R
h=q
T=bd
K:if g!=0{goto L
}
M:U= *_i32(a,uint32(l0))
*_i32(a,uint32(U)+16)=h
V= *_i32(a,uint32(l2)+16)
r= *_i32(a,uint32(V)+16)
i=r+h
be= *_i32(a,uint32(l0)+4)
if uint32(be)<=uint32(i){goto N
}
X=h
Y=U
O:if r!=0{goto P
}
Q:aa= *_i32(a,uint32(l0))
*_i32(a,uint32(aa)+16)=i
j=i+1
bi= *_i32(a,uint32(l0)+4)
if uint32(bi)<=uint32(j){goto R
}
ab=aa
S:bm=10
*_u8(a,uint32(ab+j+19))=uint8(bm)
bn= *_i32(a,uint32(l0))
*_i32(a,uint32(bn)+16)=j
goto l
I:Q= *_i32(a,uint32(o)+16)
p=Q+g
ba= *_i32(a,uint32(l0)+4)
if uint32(p)<uint32(ba){S=o
h=p
T=Q
goto K
}
q=p
goto J
L:base.MemoryCopy(m,S+T+20,l3,g)
goto M
N:bf=Fn13743(m,l0,i,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
W= *_i32(a,uint32(l0))
bh= *_i32(a,uint32(W)+16)
X=bh
Y=W
goto O
P:Z=20
base.MemoryCopy(m,X+Y+Z,V+Z,r)
goto Q
R:bj=Fn13743(m,l0,j,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l0))
ab=bl
goto S
m:ad=8891405
goto n
o:ae=9114399
goto p
q:af=9605802
goto r
f:ag=int32(*_u8(a,uint32(l2)+8))
if ag==10{goto T
}
ai=l2
aj=ag
U:switch aj&255-2{case 0,1,16:goto V
case 2:goto W
case 3:goto X
case 4:goto Y
case 5:goto Z
case 6:goto aa
case 7:goto ab
case 8,9,13,15:goto ac
case 10:goto ad
case 11:goto ae
case 12:goto af
case 14:goto ag
case 17:goto ah
default:ak=8793884
}
ai:b=ak
b:e=0
al=1
am=b
goto s
V:ak=8787396
goto ai
ac:base.Wasm_trap_unreachable()
for{}
ah:b=8524527
goto b
ag:b=9023364
goto b
af:b=9017202
goto b
Z:b=8423666
goto b
ae:b=8952703
goto b
ad:b=8952984
goto b
ab:b=8987399
goto b
Y:b=8850815
goto b
X:b=8524692
goto b
W:b=8482294
goto b
aa:bs= *_i32(a,uint32(ai))
bt= *_i32(a,uint32(bs)+16)
bu= *_i32(a,uint32(bt)+4)
b=bu+20
goto b
T:ah= *_i32(a,uint32(l2))
br=int32(*_u8(a,uint32(ah)+16))
ai=ah+8
aj=br
goto U
h:O=N+3
b5= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(b5){aY=O
aZ=N
a0=aW
goto G
}
P=O
goto F
c:aV= *_i32(a,uint32(l0))
*_i32(a,uint32(aV)+16)=d
N=d
aW=aV
goto h
g:b4= *_i32(a,uint32(L)+16)
N=b4
aW=L
goto h
w:bV= *_i32(a,uint32(l2))
f=0
H=bV
goto z
u:bQ= *(*int32)(unsafe.Add(a,_consts[60]))
aF= *_i32(a,uint32(bQ)+244)
l= *_i32(a,uint32(aF)+16)
D= *_i32(a,uint32(l0))
if D!=0{goto aj
}
F=l
ak:bS=Fn13743(m,l0,F,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aH= *_i32(a,uint32(l0))
bU= *_i32(a,uint32(aH)+16)
aI=aH
G=F
aJ=bU
al:if l==0{d=G
goto c
}
aK=20
base.MemoryCopy(m,aI+aJ+aK,aF+aK,l)
d=G
goto c
t:bL= *(*int32)(unsafe.Add(a,_consts[60]))
az= *_i32(a,uint32(bL)+240)
k= *_i32(a,uint32(az)+16)
z= *_i32(a,uint32(l0))
if z!=0{goto am
}
B=k
an:bN=Fn13743(m,l0,B,0)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aB= *_i32(a,uint32(l0))
bP= *_i32(a,uint32(aB)+16)
aC=aB
C=B
aD=bP
ao:if k==0{d=C
goto c
}
aE=20
base.MemoryCopy(m,aC+aD+aE,az+aE,k)
d=C
goto c
v:cf= *_f64(a,uint32(l2))
bJ= *(*int32)(unsafe.Add(a,_consts[61]))
Fn13746(m,l0,cf,bJ,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto e
y:w= *_i32(a,uint32(l0))
if w==0{goto ap
}
at= *_i32(a,uint32(w)+16)
x=at+6
bD= *_i32(a,uint32(l0)+4)
if uint32(x)<uint32(bD){av=at
aw=x
ax=w
goto aq
}
y=x
ar:bE=Fn13743(m,l0,y,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
au= *_i32(a,uint32(l0))
bG= *_i32(a,uint32(au)+16)
av=bG
aw=y
ax=au
aq:ay=av+ax
bH=int32(*(*uint16)(unsafe.Add(a,_consts[62])))
*_u16(a,uint32(ay)+24)=uint16(bH)
bI= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(ay)+20)=bI
d=aw
goto c
x:t= *_i32(a,uint32(l0))
if t==0{goto as
}
an= *_i32(a,uint32(t)+16)
u=an+5
bx= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(bx){ap=an
aq=u
ar=t
goto at
}
v=u
au:by=Fn13743(m,l0,v,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ao= *_i32(a,uint32(l0))
bA= *_i32(a,uint32(ao)+16)
ap=bA
aq=v
ar=ao
at:as=ap+ar
bB=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
*_u8(a,uint32(as)+24)=uint8(bB)
bC= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(as)+20)=bC
d=aq
goto c
as:v=5
goto au
ap:y=6
goto ar
am:aA= *_i32(a,uint32(z)+16)
A=aA+k
bM= *_i32(a,uint32(l0)+4)
if uint32(A)<uint32(bM){aC=z
C=A
aD=aA
goto ao
}
B=A
goto an
aj:aG= *_i32(a,uint32(D)+16)
E=aG+l
bR= *_i32(a,uint32(l0)+4)
if uint32(E)<uint32(bR){aI=D
G=E
aJ=aG
goto al
}
F=E
goto ak
A:aM= *_i32(a,uint32(I)+16)
J=aM+n
bX= *_i32(a,uint32(l0)+4)
if uint32(J)<uint32(bX){aO=J
aP=I
aQ=aM
goto C
}
K=J
goto B
D:aR=20
base.MemoryCopy(m,aP+aQ+aR,H+aR,n)
goto E
H:Fn38023(m,e)
a=m.M
goto d
}
func Fn7790(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,at,au,av,F,q,r,G,H,I,h,J,K,L,N,O int64
var P int64
var aw,b,Q,ax,i,ay,j,c,az,aA,k,aB,R,aC,s,t int32
var S,T,U,l,V,n,W,aD,u,aE,v,aF,aG,X,aH,aI int32
var aJ,aK,w,x,e,aL,aM,aN,Y,aO,y,aP,aQ,aR,Z,aS int32
var z,aT,aU,aa,aV,aW,f,A,ab,ac,aX,aY,aZ,o,B,g int32
var ad,ae,a0,a1,a2,C,a3,af,a4,a5,ag,ah,ai,aj,a6,a7 int32
var a8,a9,ba,bb,ak,al,bc,bd,be,bf,bg,am,an,bh,bi,bj int32
var bk,ao,ap,bl,bm,bn,bo,bp,aq,ar,bq,br,bs,p,d,bt int32
var bu,D,as,bv int32
E=0
aw=m.G0
b=aw-192
m.G0=b
*_i64(a,uint32(b)+56)=E
Q= *_i32(a,uint32(l0)+28)
if uint32(Q-7)<=4294967293{goto l
}
j=l0+48
c= *(*int32)(unsafe.Add(a,_consts[66]))
az=int32(*_u8(a,uint32(l0)+56))
if az==8{goto m
}
u=c
n:if u!=0{goto o
}
Fn11503(m,9,1,0,18,j)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b:m.G0=b+192
return
l:Fn11502(m,5,6)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
ay=m.ExcPending
if ay==0{goto b
}
a:return
f:x=l0+80
e= *_i32(a,uint32(w)+16)
aL=int32(*_u8(a,uint32(l0)+88))
if aL==4{goto p
}
aM=Fn11526(m,x,b+72,3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto g
}
Y=0
Fn11503(m,9,3,Y,Y,x)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
o:aJ= *_i32(a,uint32(u)+4)
Fn11503(m,3,1,aJ+20,0,j)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
c:v=l0- -64
aF=int32(*_u8(a,uint32(l0)+72))
if aF==6{goto q
}
X=Fn11520(m,v,2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if X!=0{w=X
goto f
}
Fn11503(m,9,2,0,4,v)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
m:if c==0{goto c
}
aA= *_i32(a,uint32(j))
k= *_i32(a,uint32(aA)+16)
if k==c{goto c
}
aB=int32(*_u8(a,uint32(c)+16))
if aB&1!=0{goto r
}
U=k
s:l= *_i32(a,uint32(U)+8)
V=base.B2i32(l==c)
if l==c{n=V
goto d
}
if l!=0{U=l
goto s
}
n=V
d:W=n
t:if W!=0{goto c
}
aD= *(*int32)(unsafe.Add(a,_consts[66]))
u=aD
goto n
r:R= *_i32(a,uint32(k)+312)
if R==0{goto u
}
aC= *_i32(a,uint32(k)+328)
s=aC
t=R-1
v:S= *_i32(a,uint32(s))
T=base.B2i32(S==c)
if S==c{n=T
goto d
}
if t!=0{s=s+4
t=t-1
goto v
}
n=T
goto d
u:W=0
goto t
q:aG= *_i32(a,uint32(v))
w=aG
goto f
g:y=l0+96
aP=int32(*_u8(a,uint32(l0)+104))
if aP==4{goto w
}
aQ=Fn11526(m,y,b- -64,4)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto h
}
Z=0
Fn11503(m,9,4,Z,Z,y)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
p:at= *_i64(a,uint32(x))
*_i64(a,uint32(b)+72)=at
goto g
h:z=l0+112
aT=int32(*_u8(a,uint32(l0)+120))
if aT==6{goto x
}
aa=Fn11520(m,z,5)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aa!=0{f=aa
goto i
}
Fn11503(m,9,5,0,4,z)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
w:au= *_i64(a,uint32(y))
*_i64(a,uint32(b)+64)=au
goto h
i:if Q==5{goto y
}
A=l0+128
ab=int32(*_u8(a,uint32(l0)+136))
if ab!=4{goto z
}
av= *_i64(a,uint32(A))
F=av
ac=0
A: *_i64(a,uint32(b)+56)=F
o=ac
j:B= *_i32(a,uint32(j))
g=B-32
ad= *_i32(a,uint32(g))
if ad<0{goto B
}
q= *_i64(a,uint32(b)+56)
if 65536<=uint64(q){goto C
}
r= *_i64(a,uint32(b)+72)
if r<0{goto D
}
C=w+20
a3= *_i32(a,uint32(B-28))
switch a3-1{case 0:goto E
case 1:goto F
case 2:goto G
default:}
Fn11511(m,1,9374769,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
x:aU= *_i32(a,uint32(z))
f=aU
goto i
y:o=1
goto j
H:aX=Fn11526(m,A,b+56,6)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{o=0
goto j
}
Fn11503(m,9,6,0,1,A)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
z:if ab!=1{goto H
}
F=E
ac=1
goto A
B:ae=0
Fn11514(m,ae,1,9049039,ae)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
C: *_i32(a,uint32(b))=65535
Fn11511(m,6,8446915,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
D:Fn11511(m,3,9434711,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
e:if p== -1{goto I
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(p)
goto b
J:bp= *_i32(a,uint32(g))
N=4026531840
O= *_i64(a,uint32(b)+72)
if N<=O{goto K
}
P=O
L:aq=base.I32_wrap_i64(P)
if uint32(e)<uint32(aq){goto M
}
ar=aq
N:bq= *_i32(a,uint32(b)+64)
br=Fn14039(m,bp,C,ar,bq,b+80,16)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
p=br
goto e
F:if o!=0{goto O
}
h=0
*_i64(a,uint32(b)+80)=h
*_i64(a,uint32(b)+104)=h
*_i64(a,uint32(b)+96)=h
*_i64(a,uint32(b)+88)=h
bg=2
*_u16(a,uint32(b)+80)=uint16(bg)
am=base.I32_wrap_i64(q)
an=8
bh=(am<<(uint(an)%32)|int32(uint32(am)>>(uint(an)%32)))&65535
*_u16(a,uint32(b)+82)=uint16(bh)
bi=Fn7863(m,b+80,f,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto P
}
bk= *_i32(a,uint32(g))
J=4026531840
K= *_i64(a,uint32(b)+72)
if J<=K{goto Q
}
L=K
R:ao=base.I32_wrap_i64(L)
if uint32(e)<uint32(ao){goto S
}
ap=ao
T:bl= *_i32(a,uint32(b)+64)
bm=Fn14039(m,bk,C,ap,bl,b+80,32)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
p=bm
goto e
E:if o!=0{goto U
}
I=0
*_i64(a,uint32(b)+80)=I
*_i64(a,uint32(b)+88)=I
bb=1
*_u16(a,uint32(b)+80)=uint16(bb)
ak=base.I32_wrap_i64(q)
al=8
bc=(ak<<(uint(al)%32)|int32(uint32(ak)>>(uint(al)%32)))&65535
*_u16(a,uint32(b)+82)=uint16(bc)
bd=Fn7864(m,b+80,f,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto J
}
*_i32(a,uint32(l1)+8)=2
goto b
G:base.MemoryFill(m,b+80,int32(0),int32(112))
af= *_i32(a,uint32(f)+16)
if 108<=uint32(af){goto V
}
a5=3
*_u16(a,uint32(b)+80)=uint16(a5)
ag=b+80|2
ah=af+1
if ah!=0{goto W
}
X:G=4026531840
if uint64(G)<=uint64(r){goto Y
}
H=r
Z:ai=base.I32_wrap_i64(H)
if uint32(e)<uint32(ai){goto aa
}
aj=ai
ab:a6= *_i32(a,uint32(b)+64)
a7=Fn37997(m,ag)
a=m.M
a8=Fn14039(m,ad,C,aj,a6,b+80,a7+2)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
p=a8
goto e
V: *_i32(a,uint32(b)+16)=108
Fn11511(m,5,9099411,b+16)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
W:base.MemoryCopy(m,ag,f+20,ah)
goto X
Y:H=G
goto Z
aa:aj=e
goto ab
U:Fn11511(m,6,9195165,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
O:Fn11511(m,6,9374528,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
P: *_i32(a,uint32(l1)+8)=2
goto b
Q:L=J
goto R
S:ap=e
goto T
K:P=N
goto L
M:ar=e
goto N
I:d= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[68]))=d
*_i32(a,uint32(B-24))=d
if d==6{goto k
}
if d==26{goto k
}
if d<= -10001{goto ac
}
bu=Fn37789(m,d)
a=m.M
D=bu
ad:if D!=0{goto ae
}
as=9844351
af: *_i32(a,uint32(b)+40)=as
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=8511691
Fn10898(m,0,2,8631619,b+32)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
k: *_i32(a,uint32(l1)+8)=2
goto b
ac:bt=Fn14059(m,-10000-d)
a=m.M
D=bt
goto ad
ae:as=D
goto af
}
func Fn9818(m*base.Module,l0 int32){a:=m.M
var aa,ab,ac,s,A,ad,t,ae,i,af,ag,ah,ai,aj,ak,j int32
var k,al,B,C,u,l,D,E,am,an,ao,F,G,ap,b,aq int32
var H,ar,as,at,au,av,aw,ax,v,ay,az,aA,aB,d,aC,aD int32
var aE,I,e,aF,aG,J,w,x,aH,K,aI,L,aJ,aK,aL,aM int32
var aN,aO,aP,n,aQ,aR,aS,aT,aU,aV,aW,aX,aY,N,aZ,O int32
var a0,a1,f,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,P,bd int32
var Q,be,bf,R,bg,bh,y,g,bi,bj,bk,bl,bm,bn,bo,bp int32
var bq,br,bs,h,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,S int32
var T,z,c,bE,bF,bG,bH,U,bI,bJ,bK,bL,V,bM,W,bN int32
var bO,bP,bQ,o,p,bR,bS,X,bT,bU,bV,q,bW,bX,bY,bZ int32
var b0,b1,b2,b3,b4,r,b5,Y,Z,b6 int32
_,_,_,_,_=aW,ba,bq,bB,b2
aa=m.G0
ab=m.G4
if aa-ab<65536{goto q
}
ac=m.G0
m.G0=ac-32
s= *(*int32)(unsafe.Add(a,_consts[69]))
if s==0{goto g
}
A= *(*int32)(unsafe.Add(a,_consts[70]))
if A==0{goto g
}
ad=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if ad&1==0{goto g
}
t= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(A))
i= *_i32(a,uint32(ae)+20)
if s&2!=0{goto r
}
F=s
s:if F&4==0{goto g
}
G= *_i32(a,uint32(t)+104)
ap=m.G0
b=ap-32
m.G0=b
aq= *(*int32)(unsafe.Add(a,_consts[72]))
if aq!=0{goto t
}
u:ax=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if ax!=1{goto c
}
v= *(*int32)(unsafe.Add(a,_consts[74]))
if v==0{goto c
}
ay= *_i32(a,uint32(v)+4)
if ay==0{goto c
}
az= *_i32(a,uint32(v)+12)
if az==0{goto c
}
aA=Fn10055(m,G,i,b+28,b+24,b+23)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==1{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[74]))
aC= *_i32(a,uint32(d)+12)
aD= *_i32(a,uint32(d)+8)
aE= *_i32(a,uint32(d)+4)
I=1
e=aC+aD*(aE-I)
aF=int32(*_u8(a,uint32(e)+28))
if aF&I==0{goto d
}
aG=int32(*_u8(a,uint32(e)+16))
if aG&16==0{goto d
}
J= *(*int32)(unsafe.Add(a,_consts[70]))
w= *_i32(a,uint32(J)+12)
if w==0{goto d
}
x= *_i32(a,uint32(w)+64)
if uint32(x)<2{goto d
}
aH= *_i32(a,uint32(J))
K= *_i32(a,uint32(w)+68)
aI=base.I32_div_s(aH-K,int32(28))
if x-2!=aI{goto d
}
L=K+x*28
aJ=int32(*_u8(a,uint32(L-4)))
if aJ!=62{goto d
}
aK=int32(*_u8(a,uint32(L-3)))
if aK==1{goto c
}
d:aL=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(aL)
aM= *(*int32)(unsafe.Add(a,_consts[76]))
if aM!=0{goto v
}
aY= *(*int32)(unsafe.Add(a,_consts[77]))
if aY==0{goto h
}
N= *(*int32)(unsafe.Add(a,_consts[78]))
aZ=int32(*_u16(a,uint32(e)+28))
O=int32(uint32(aZ)>>1)
if N<=O{goto w
}
x:f=0
*(*int32)(unsafe.Add(a,_consts[77]))=f
a2= *_i32(a,uint32(b)+28)
a3= *_i32(a,uint32(b)+24)
a4= *(*int32)(unsafe.Add(a,_consts[79]))
a5= *_i32(a,uint32(a4)+16)
a6=m.T0[a5].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,d,a2,a3,2,f,f,f,f,f)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto b
}
a8=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if a8==1{goto y
}
z: *(*int64)(unsafe.Add(a,_consts[80]))=0
bb=0
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(bb)
b:b4=int32(*_u8(a,uint32(b)+23))
if b4!=1{goto c
}
r= *_i32(a,uint32(b)+28)
b5= *_i32(a,uint32(r)+12)
Y=b5-1
*_i32(a,uint32(r)+12)=Y
if Y==0{goto A
}
c:m.G0=b+32
g:b6=m.G0
m.G0=b6+32
return
q:base.Wasm_trap_unreachable()
for{}
r:af= *_i32(a,uint32(t)+104)
ag=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if ag!=1{goto j
}
ah= *(*int32)(unsafe.Add(a,_consts[82]))
ai= *_i32(a,uint32(t+ah<<2+132))
if ai!=0{goto j
}
aj=Fn10025(m,af)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j= *_i32(a,uint32(aj)+12)
k= *_i32(a,uint32(j))
if uint32(i)<uint32(k){goto B
}
B=1
C=i+B
u=Fn38024(m,B,C)
a=m.M
l= *_i32(a,uint32(j)+4)
if k!=0{goto C
}
if l==0{goto k
}
l:Fn38023(m,l)
a=m.M
k: *_i32(a,uint32(j))=C
*_i32(a,uint32(j)+4)=u
D=u
D:E=i+D
am=int32(*_u8(a,uint32(E)))
an=am|1
*_u8(a,uint32(E))=uint8(an)
j:ao= *(*int32)(unsafe.Add(a,_consts[69]))
F=ao
goto s
a:return
B:al= *_i32(a,uint32(j)+4)
D=al
goto D
C:if l==0{goto k
}
if k==0{goto l
}
base.MemoryCopy(m,u,l,k)
goto l
t:H=0
*(*int32)(unsafe.Add(a,_consts[72]))=H
ar=int32(*(*uint8)(unsafe.Add(a,_consts[69])))
if ar&4==H{goto i
}
as=Fn10046(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto i
}
au=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if au&1!=0{goto i
}
Fn10045(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
i:Fn10048(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto u
v:aN= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int64)(unsafe.Add(a,_consts[76]))=0
aO= *_i32(a,uint32(b)+28)
aP= *_i32(a,uint32(b)+24)
n=0
aQ= *(*int32)(unsafe.Add(a,_consts[79]))
aR= *_i32(a,uint32(aQ)+16)
aS=m.T0[aR].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,d,aO,aP,1,n,n,n,aN,n)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto b
}
aU=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if aU==1{goto E
}
F: *(*int64)(unsafe.Add(a,_consts[80]))=0
aX=0
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(aX)
goto b
E:aV= *(*int32)(unsafe.Add(a,_consts[84]))
aW=Fn14042(m,aV)
a=m.M
goto F
h:bc= *(*int32)(unsafe.Add(a,_consts[85]))
if bc==0{goto m
}
P= *(*int32)(unsafe.Add(a,_consts[86]))
if P!=0{goto G
}
R=1
bg= *(*int32)(unsafe.Add(a,_consts[87]))
bh=int32(*_u16(a,uint32(e)+28))
if int32(uint32(bh)>>(uint(R)%32))<=bg{y=R
goto n
}
o:y=0
n:if y==0{goto m
}
g=0
*(*int32)(unsafe.Add(a,_consts[85]))=g
bi= *_i32(a,uint32(b)+28)
bj= *_i32(a,uint32(b)+24)
bk= *(*int32)(unsafe.Add(a,_consts[79]))
bl= *_i32(a,uint32(bk)+16)
bm=m.T0[bl].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,d,bi,bj,2,g,g,g,g,g)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!=0{goto b
}
bo=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if bo==1{goto H
}
I: *(*int64)(unsafe.Add(a,_consts[80]))=0
br=0
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(br)
goto b
w:if O!=N{goto h
}
a0= *_i32(a,uint32(e)+24)
a1= *(*int32)(unsafe.Add(a,_consts[88]))
if uint32(a0)<=uint32(a1){goto h
}
goto x
y:a9= *(*int32)(unsafe.Add(a,_consts[84]))
ba=Fn14042(m,a9)
a=m.M
goto z
m:bs= *(*int32)(unsafe.Add(a,_consts[89]))
if bs!=0{goto J
}
bD=int32(*_u8(a,uint32(e)+55))
if bD!=1{goto b
}
S= *(*int32)(unsafe.Add(a,_consts[90]))
if S==0{goto b
}
T= *_i32(a,uint32(S))
if T==0{goto b
}
z=T
K:c= *_i32(a,uint32(z))
bE= *(*int32)(unsafe.Add(a,_consts[79]))
bF= *_i32(a,uint32(bE)+12)
bG=m.T0[bF].(func(*base.Module,int32,int32,int32,int32)int32)(m,28082012,c,G,i)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto e
}
U= *_i32(a,uint32(c)+40)
if U!=0{goto L
}
M:bP= *_i32(a,uint32(c)+48)
if bP!=0{goto N
}
O:bQ= *_i32(a,uint32(c)+52)
o=bQ+1
*_i32(a,uint32(c)+52)=o
p= *_i32(a,uint32(c)+56)
if p==0{goto f
}
bR= *_i32(a,uint32(c)+60)
switch bR{case 0:goto f
case 1:goto P
case 2:goto Q
case 3:goto R
default:}
e:X= *_i32(a,uint32(z)+8)
if X!=0{z=X
goto K
}
goto b
G:bd= *(*int32)(unsafe.Add(a,_consts[74]))
if P!=bd{goto o
}
Q=1
be= *(*int32)(unsafe.Add(a,_consts[87]))
bf=int32(*_u16(a,uint32(e)+28))
if be<int32(uint32(bf)>>(uint(Q)%32)){goto o
}
y=Q
goto n
H:bp= *(*int32)(unsafe.Add(a,_consts[84]))
bq=Fn14042(m,bp)
a=m.M
goto I
J:h=0
*(*int32)(unsafe.Add(a,_consts[89]))=h
bt= *_i32(a,uint32(b)+28)
bu= *_i32(a,uint32(b)+24)
bv= *(*int32)(unsafe.Add(a,_consts[79]))
bw= *_i32(a,uint32(bv)+16)
bx=m.T0[bw].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,d,bt,bu,2,h,h,h,h,h)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{goto b
}
bz=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if bz==1{goto S
}
T: *(*int64)(unsafe.Add(a,_consts[80]))=0
bC=0
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(bC)
goto b
S:bA= *(*int32)(unsafe.Add(a,_consts[84]))
bB=Fn14042(m,bA)
a=m.M
goto T
U:bT= *(*int32)(unsafe.Add(a,_consts[74]))
bU= *_i32(a,uint32(b)+28)
bV= *_i32(a,uint32(b)+24)
q=0
bW= *(*int32)(unsafe.Add(a,_consts[79]))
bX= *_i32(a,uint32(bW)+16)
bY=m.T0[bX].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,28082012,bT,bU,bV,1,q,q,q,c,q)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto b
}
b0=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if b0==1{goto V
}
W: *(*int64)(unsafe.Add(a,_consts[80]))=0
b3=0
*(*uint8)(unsafe.Add(a,_consts[73]))=uint8(b3)
goto b
f:goto U
L:bI=Fn10052(m,U,b,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{goto e
}
bK=int32(*_u8(a,uint32(b)+8))
bL=int32(*_u8(a,uint32(b)+9))
if bL==0{goto p
}
V= *_i32(a,uint32(b))
bM= *_i32(a,uint32(V))
W=bM-1
*_i32(a,uint32(V))=W
if W!=0{goto p
}
bN= *_i32(a,uint32(b))
Fn13802(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
p:if bK&255!=3{goto e
}
goto M
N: *_i32(a,uint32(c)+44)=1
goto O
P:if p<=o{goto f
}
goto e
R:bS=base.I32_rem_s(o,p)
if bS!=0{goto e
}
goto f
Q:if o==p{goto f
}
goto e
V:b1= *(*int32)(unsafe.Add(a,_consts[84]))
b2=Fn14042(m,b1)
a=m.M
goto W
A:Z= *_i32(a,uint32(r)+8)
if Z!=0{goto X
}
Y:Fn38023(m,r)
a=m.M
goto c
X:Fn38023(m,Z)
a=m.M
goto Y
}
func Fn10106(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var am,be,d,an,b,f,g,bf,bg,ao,bh,ap,l,bi,K,aq int32
var bj,bk,ar,bl,as,n,bm,L,at,N,bn,bo,au,o,bp,O int32
var av,aw,bq,P,y,br,z,G,bs,ax,bt,Q,ay,bu,R,az int32
var e,c,bv,bw,bx,h,i,by,bz,aA,bA,aB,p,bB,S,aC int32
var bC,bD,aD,bE,aE,q,bF,T,aF,U,bG,bH,aG,r,bI,V int32
var aH,aI,bJ,W,A,bK,B,H,bL,aJ,bM,X,aK,bN,Y,aL int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,C,Z,aM int32
var s,aN,aa,aO,ab,aP,aQ,b1,b2,b3,b4,b5,b6,b7,b8,b9 int32
var ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp int32
var cq,cr,cs,ct,aR,cu,ac,D,cv,cw,aS,t,cx,ad,aT,cy int32
var aU,u,cz,ae,aV,j,k,cA,cB,aW,cC,aX,v,cD,af,aY int32
var cE,cF,aZ,cG,a0,w,cH,ag,a1,ah,cI,cJ,a2,x,cK,ai int32
var a3,a4,cL,aj,E,cM,F,I,cN,a5,cO,ak,a6,cP,al,a7 int32
var a8,a9,ba,bb,J,bc,bd int64
am=0
be=m.G0
d=be-48
m.G0=d
an= *_i32(a,uint32(l2)+52)
if an!=0{goto k
}
l:f=Fn38022(m,24)
a=m.M
a8=0
*_i64(a,uint32(f)+4)=a8
*_i32(a,uint32(f))=8649546
*_i64(a,uint32(f)+12)=a8
*_i32(a,uint32(f)+20)=0
g=Fn38022(m,24)
a=m.M
a9=0
*_i64(a,uint32(g)+4)=a9
*_i32(a,uint32(g))=8965495
*_i64(a,uint32(g)+12)=a9
*_i32(a,uint32(g)+20)=0
bf= *_i32(a,uint32(l0))
bg= *(*int32)(unsafe.Add(a,_consts[91]))
ao= *_i32(a,uint32(bg<<2)+uint32(_consts[92]))
bh=Fn37997(m,ao)
a=m.M
ap=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=6
*_i32(a,uint32(l))=8530283
bi=Fn9952(m,ao,bh)
a=m.M
*_i32(a,uint32(l)+16)=ap
*_i32(a,uint32(l)+12)=ap
*_i32(a,uint32(l)+8)=bi
K=bf+8
m:aq= *_i32(a,uint32(K))
if aq!=0{K=aq+12
goto m
}
*_i32(a,uint32(K))=l
bj= *_i32(a,uint32(l0))
bk= *(*int32)(unsafe.Add(a,_consts[93]))
ar= *_i32(a,uint32(bk<<2)+uint32(_consts[94]))
bl=Fn37997(m,ar)
a=m.M
as=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=6
*_i32(a,uint32(n))=8711517
bm=Fn9952(m,ar,bl)
a=m.M
*_i32(a,uint32(n)+16)=as
*_i32(a,uint32(n)+12)=as
*_i32(a,uint32(n)+8)=bm
L=bj+8
n:at= *_i32(a,uint32(L))
if at!=0{L=at+12
goto n
}
*_i32(a,uint32(L))=n
*_i32(a,uint32(d))=3
N=Fn9949(m,8447544,d)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=Fn37997(m,N)
a=m.M
au=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=4
*_i32(a,uint32(o))=8984818
bp=Fn9952(m,N,bo)
a=m.M
*_i32(a,uint32(o)+16)=au
*_i32(a,uint32(o)+12)=au
*_i32(a,uint32(o)+8)=bp
Fn38023(m,N)
a=m.M
O=f+8
o:av= *_i32(a,uint32(O))
if av!=0{O=av+12
goto o
}
*_i32(a,uint32(O))=o
aw=8561648
bq=Fn37997(m,aw)
a=m.M
P=bq+1
y=Fn38022(m,P)
a=m.M
if y==0{goto d
}
if P==0{goto d
}
base.MemoryCopy(m,y,aw,P)
d:br=Fn37997(m,y)
a=m.M
z=Fn38022(m,16)
a=m.M
*_i64(a,uint32(z)+4)=1
G= *_i32(a,uint32(g)+4)
if G!=0{goto p
}
q: *_i32(a,uint32(z)+12)=br
*_i32(a,uint32(z))=y
*_i32(a,uint32(g)+4)=z
bt=Fn38006(m,y,9357596)
a=m.M
if bt!=0{goto r
}
s:Q=f+12
t:ay= *_i32(a,uint32(Q))
if ay!=0{Q=ay+16
goto t
}
*_i32(a,uint32(Q))=g
bu= *_i32(a,uint32(l0))
R=bu+12
u:az= *_i32(a,uint32(R))
if az!=0{R=az+16
goto u
}
*_i32(a,uint32(R))=f
c:m.G0=d+48
return
v:e= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(an)+8)
bv=Fn37990(m,c,8857443)
a=m.M
if bv==0{goto w
}
bO=Fn37990(m,c,8761203)
a=m.M
if bO==0{goto x
}
bS=Fn37990(m,c,9143167)
a=m.M
if bS==0{goto y
}
bW=Fn37990(m,c,8822256)
a=m.M
if bW==0{goto z
}
b1=Fn37990(m,c,8765447)
a=m.M
if b1==0{goto A
}
b5=Fn37990(m,c,8593720)
a=m.M
if b5==0{goto B
}
b9=Fn37990(m,c,8807073)
a=m.M
if b9==0{goto C
}
cd=Fn37990(m,c,8534818)
a=m.M
if cd==0{goto D
}
ch=Fn37990(m,c,8571153)
a=m.M
if ch==0{goto E
}
cl=Fn37990(m,c,8880439)
a=m.M
if cl==0{goto F
}
cp=Fn37990(m,c,8880491)
a=m.M
if cp!=0{goto G
}
cq= *_i32(a,uint32(b)+8)
cr=Fn37981(m,cq,0,10)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[95]))=cr
b:ct= *_i32(a,uint32(l2)+52)
aR= *_i32(a,uint32(ct)+8)
cu=Fn37997(m,aR)
a=m.M
ac=cu+1
D=Fn38022(m,ac)
a=m.M
if D==0{goto e
}
if ac==0{goto e
}
base.MemoryCopy(m,D,aR,ac)
e:cv= *_i32(a,uint32(l0))
cw=Fn37997(m,D)
a=m.M
aS=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=7
*_i32(a,uint32(t))=8910146
cx=Fn9952(m,D,cw)
a=m.M
*_i32(a,uint32(t)+16)=aS
*_i32(a,uint32(t)+12)=aS
*_i32(a,uint32(t)+8)=cx
Fn38023(m,D)
a=m.M
ad=cv+8
H:aT= *_i32(a,uint32(ad))
if aT!=0{ad=aT+12
goto H
}
*_i32(a,uint32(ad))=t
cy= *_i32(a,uint32(l0))
aU=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=7
*_i32(a,uint32(u))=8546690
cz=Fn9952(m,9426750,1)
a=m.M
*_i32(a,uint32(u)+16)=aU
*_i32(a,uint32(u)+12)=aU
*_i32(a,uint32(u)+8)=cz
ae=cy+8
I:aV= *_i32(a,uint32(ae))
if aV!=0{ae=aV+12
goto I
}
*_i32(a,uint32(ae))=u
goto c
k:b= *_i32(a,uint32(l2)+84)
if b!=0{goto v
}
goto l
a:return
p:bs= *_i32(a,uint32(G)+4)
if bs==0{goto f
}
ax= *_i32(a,uint32(G))
if ax==0{goto f
}
Fn38023(m,ax)
a=m.M
f:Fn38023(m,G)
a=m.M
goto q
r: *_i32(a,uint32(z)+8)=1
goto s
G:j=Fn38022(m,24)
a=m.M
bc=0
*_i64(a,uint32(j)+4)=bc
*_i32(a,uint32(j))=8649546
*_i64(a,uint32(j)+12)=bc
*_i32(a,uint32(j)+20)=0
k=Fn38022(m,24)
a=m.M
bd=0
*_i64(a,uint32(k)+4)=bd
*_i32(a,uint32(k))=8965495
*_i64(a,uint32(k)+12)=bd
*_i32(a,uint32(k)+20)=0
cA= *_i32(a,uint32(l0))
cB= *(*int32)(unsafe.Add(a,_consts[91]))
aW= *_i32(a,uint32(cB<<2)+uint32(_consts[92]))
cC=Fn37997(m,aW)
a=m.M
aX=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=6
*_i32(a,uint32(v))=8530283
cD=Fn9952(m,aW,cC)
a=m.M
*_i32(a,uint32(v)+16)=aX
*_i32(a,uint32(v)+12)=aX
*_i32(a,uint32(v)+8)=cD
af=cA+8
J:aY= *_i32(a,uint32(af))
if aY!=0{af=aY+12
goto J
}
*_i32(a,uint32(af))=v
cE= *_i32(a,uint32(l0))
cF= *(*int32)(unsafe.Add(a,_consts[93]))
aZ= *_i32(a,uint32(cF<<2)+uint32(_consts[94]))
cG=Fn37997(m,aZ)
a=m.M
a0=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+4)=6
*_i32(a,uint32(w))=8711517
cH=Fn9952(m,aZ,cG)
a=m.M
*_i32(a,uint32(w)+16)=a0
*_i32(a,uint32(w)+12)=a0
*_i32(a,uint32(w)+8)=cH
ag=cE+8
K:a1= *_i32(a,uint32(ag))
if a1!=0{ag=a1+12
goto K
}
*_i32(a,uint32(ag))=w
*_i32(a,uint32(d)+32)=3
ah=Fn9949(m,8447544,d+32)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=Fn37997(m,ah)
a=m.M
a2=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+4)=4
*_i32(a,uint32(x))=8984818
cK=Fn9952(m,ah,cJ)
a=m.M
*_i32(a,uint32(x)+16)=a2
*_i32(a,uint32(x)+12)=a2
*_i32(a,uint32(x)+8)=cK
Fn38023(m,ah)
a=m.M
ai=j+8
L:a3= *_i32(a,uint32(ai))
if a3!=0{ai=a3+12
goto L
}
*_i32(a,uint32(ai))=x
a4=8561648
cL=Fn37997(m,a4)
a=m.M
aj=cL+1
E=Fn38022(m,aj)
a=m.M
if E==0{goto g
}
if aj==0{goto g
}
base.MemoryCopy(m,E,a4,aj)
g:cM=Fn37997(m,E)
a=m.M
F=Fn38022(m,16)
a=m.M
*_i64(a,uint32(F)+4)=1
I= *_i32(a,uint32(k)+4)
if I!=0{goto M
}
N: *_i32(a,uint32(F)+12)=cM
*_i32(a,uint32(F))=E
*_i32(a,uint32(k)+4)=F
cO=Fn38006(m,E,9357596)
a=m.M
if cO!=0{goto O
}
P:ak=j+12
Q:a6= *_i32(a,uint32(ak))
if a6!=0{ak=a6+16
goto Q
}
*_i32(a,uint32(ak))=k
cP= *_i32(a,uint32(l0))
al=cP+12
R:a7= *_i32(a,uint32(al))
if a7!=0{al=a7+16
goto R
}
*_i32(a,uint32(al))=j
goto c
w:bw= *_i32(a,uint32(b)+8)
bx=Fn37990(m,bw,9425708)
a=m.M
if bx==0{goto b
}
h=Fn38022(m,24)
a=m.M
ba=0
*_i64(a,uint32(h)+4)=ba
*_i32(a,uint32(h))=8649546
*_i64(a,uint32(h)+12)=ba
*_i32(a,uint32(h)+20)=0
i=Fn38022(m,24)
a=m.M
bb=0
*_i64(a,uint32(i)+4)=bb
*_i32(a,uint32(i))=8965495
*_i64(a,uint32(i)+12)=bb
*_i32(a,uint32(i)+20)=0
by= *_i32(a,uint32(l0))
bz= *(*int32)(unsafe.Add(a,_consts[91]))
aA= *_i32(a,uint32(bz<<2)+uint32(_consts[92]))
bA=Fn37997(m,aA)
a=m.M
aB=0
p=Fn38022(m,20)
a=m.M
*_i32(a,uint32(p)+4)=6
*_i32(a,uint32(p))=8530283
bB=Fn9952(m,aA,bA)
a=m.M
*_i32(a,uint32(p)+16)=aB
*_i32(a,uint32(p)+12)=aB
*_i32(a,uint32(p)+8)=bB
S=by+8
S:aC= *_i32(a,uint32(S))
if aC!=0{S=aC+12
goto S
}
*_i32(a,uint32(S))=p
bC= *_i32(a,uint32(l0))
bD= *(*int32)(unsafe.Add(a,_consts[93]))
aD= *_i32(a,uint32(bD<<2)+uint32(_consts[94]))
bE=Fn37997(m,aD)
a=m.M
aE=0
q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(q)+4)=6
*_i32(a,uint32(q))=8711517
bF=Fn9952(m,aD,bE)
a=m.M
*_i32(a,uint32(q)+16)=aE
*_i32(a,uint32(q)+12)=aE
*_i32(a,uint32(q)+8)=bF
T=bC+8
T:aF= *_i32(a,uint32(T))
if aF!=0{T=aF+12
goto T
}
*_i32(a,uint32(T))=q
*_i32(a,uint32(d)+16)=900
U=Fn9949(m,8447544,d+16)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn37997(m,U)
a=m.M
aG=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=4
*_i32(a,uint32(r))=8984818
bI=Fn9952(m,U,bH)
a=m.M
*_i32(a,uint32(r)+16)=aG
*_i32(a,uint32(r)+12)=aG
*_i32(a,uint32(r)+8)=bI
Fn38023(m,U)
a=m.M
V=h+8
U:aH= *_i32(a,uint32(V))
if aH!=0{V=aH+12
goto U
}
*_i32(a,uint32(V))=r
aI=9031527
bJ=Fn37997(m,aI)
a=m.M
W=bJ+1
A=Fn38022(m,W)
a=m.M
if A==0{goto h
}
if W==0{goto h
}
base.MemoryCopy(m,A,aI,W)
h:bK=Fn37997(m,A)
a=m.M
B=Fn38022(m,16)
a=m.M
*_i64(a,uint32(B)+4)=1
H= *_i32(a,uint32(i)+4)
if H!=0{goto V
}
W: *_i32(a,uint32(B)+12)=bK
*_i32(a,uint32(B))=A
*_i32(a,uint32(i)+4)=B
bM=Fn38006(m,A,9357596)
a=m.M
if bM!=0{goto X
}
Y:X=h+12
Z:aK= *_i32(a,uint32(X))
if aK!=0{X=aK+16
goto Z
}
*_i32(a,uint32(X))=i
bN= *_i32(a,uint32(l0))
Y=bN+12
aa:aL= *_i32(a,uint32(Y))
if aL!=0{Y=aL+16
goto aa
}
*_i32(a,uint32(Y))=h
goto c
V:bL= *_i32(a,uint32(H)+4)
if bL==0{goto i
}
aJ= *_i32(a,uint32(H))
if aJ==0{goto i
}
Fn38023(m,aJ)
a=m.M
i:Fn38023(m,H)
a=m.M
goto W
X: *_i32(a,uint32(B)+8)=1
goto Y
x:bP= *_i32(a,uint32(b)+8)
bQ=Fn37981(m,bP,0,10)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(e))=bQ
goto b
y:bT= *_i32(a,uint32(b)+8)
bU=Fn37981(m,bT,0,10)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(e)+4)=bU
goto b
z:bX= *_i32(a,uint32(b)+8)
bY=Fn37981(m,bX,0,10)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(e)+8)=bY
b0= *_i32(a,uint32(e)+28)
Fn38023(m,b0)
a=m.M
C= *_i32(a,uint32(e)+8)
Z=Fn38022(m,C<<4)
a=m.M
*_i32(a,uint32(e)+28)=Z
if C<=0{goto b
}
aM=C&3
if 4<=uint32(C){goto ab
}
aO=am
ac:ab=Z+aO<<4
aP=aM
ad: *_i64(a,uint32(ab))=0
aQ=aP-1
if aQ!=0{ab=ab+16
aP=aQ
goto ad
}
goto b
ab:s=Z
aN=am
ae:J=0
*_i64(a,uint32(s))=J
*_i64(a,uint32(s+48))=J
*_i64(a,uint32(s+32))=J
*_i64(a,uint32(s+16))=J
aa=aN+4
if C&2147483644!=aa{s=s- -64
aN=aa
goto ae
}
if aM==0{goto b
}
aO=aa
goto ac
A:b2= *_i32(a,uint32(b)+8)
b3=Fn37981(m,b2,0,10)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(e)+12)=b3
goto b
B:b6= *_i32(a,uint32(b)+8)
b7=Fn37981(m,b6,0,10)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(e)+16)=b7
goto b
C:ca= *_i32(a,uint32(b)+8)
cb=Fn37981(m,ca,0,10)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[96]))=cb
goto b
D:ce= *_i32(a,uint32(b)+8)
cf=Fn37981(m,ce,0,10)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[97]))=cf
goto b
E:ci= *_i32(a,uint32(b)+8)
cj=Fn37981(m,ci,0,10)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[98]))=cj
goto b
F:cm= *_i32(a,uint32(b)+8)
cn=Fn37981(m,cm,0,10)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[99]))=cn
goto b
M:cN= *_i32(a,uint32(I)+4)
if cN==0{goto j
}
a5= *_i32(a,uint32(I))
if a5==0{goto j
}
Fn38023(m,a5)
a=m.M
j:Fn38023(m,I)
a=m.M
goto N
O: *_i32(a,uint32(F)+8)=1
goto P
}
func Fn10366(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,af,b,ag,ah,ai,B,aj,ak,al,am,c,C,an,u,D int32
var E,v,ao,w,F,ap,aq,x,q,r,s,y,h,p,G,ar int32
var H,as,I,at,J,au,K,av,aw,f,i,ax,ay,L,az,aA int32
var t,aB,j,aC,aD,e,aE,z,aF,aG,k,aH,aI,aJ,l,aK int32
var aL,aM,n,aN,aO,aP,N,aQ,aR,O,P,aS,aT,Q,aU,aV int32
var R,aW,S,aX,T,aY,U,aZ,V,a0,a1,W,X,a2,a3,Y int32
var a4,a5,Z,a6,A,a7,aa,a8,a9,ab,ba,d,ac,bb,g,ad int32
var ae int32
_,_,_,_,_=ax,aC,aH,aK,aN
o=0
af=m.G0
b=af-128
m.G0=b
*_i32(a,uint32(b)+108)=o
*_i32(a,uint32(b)+104)=o
*_i32(a,uint32(b)+100)=o
*_u8(a,uint32(b)+99)=uint8(o)
ag= *_i32(a,uint32(l0)+28)
ah=int32(*_u8(a,uint32(l0)+24))
ai= *(*int32)(unsafe.Add(a,_consts[100]))
*_i32(a,uint32(b)+20)=ai
*_i32(a,uint32(b+32))=b+120
*_i32(a,uint32(b+36))=b+112
*_i32(a,uint32(b+40))=b+99
*_i32(a,uint32(b+44))=b+108
*_i32(a,uint32(b+48))=b+92
*_i32(a,uint32(b+52))=b+104
*_i32(a,uint32(b+56))=b+88
*_i32(a,uint32(b+60))=b+100
*_i32(a,uint32(b- -64))=b+84
*_i32(a,uint32(b)+16)=b+80
*_i32(a,uint32(b)+24)=b+124
*_i32(a,uint32(b)+28)=b+116
if ah==8{goto h
}
B=o
i:aj=Fn11539(m,ag,B,9600361,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto d
}
al= *_i32(a,uint32(b)+80)
am= *_i32(a,uint32(al))
c= *_i32(a,uint32(am-8))
if c==0{goto j
}
u= *_i32(a,uint32(b)+124)
if u==0{goto k
}
D=1
E=0
v=Fn15204(m,u,-1,E)
a=m.M
if v==E{w=D
goto e
}
if u==v{w=D
goto e
}
ao=int32(*_u8(a,uint32(v)))
w=base.B2i32(ao&255!=0)
e:F=w
l:if F!=0{goto m
}
x=int32(*_u8(a,uint32(b)+99))
q= *_i32(a,uint32(b)+124)
r= *_i32(a,uint32(b)+108)
s= *_i32(a,uint32(b)+100)
y= *_i32(a,uint32(b)+120)
h= -1
p= *_i32(a,uint32(b)+104)
if p!=0{goto f
}
if r!=0{goto f
}
if y==0{g=h
goto c
}
f:if s!=0{goto n
}
G=0
o:if G!=0{g=h
goto c
}
if r|p==0{goto p
}
K=Fn16110(m,c,x,q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if K== -1{g=h
goto c
}
aw=m.G0
f=aw-80
m.G0=f
if c==0{goto q
}
L= *_i32(a,uint32(c)+4)
if L==0{goto r
}
az= *_i32(a,uint32(L))
aA= *_i32(a,uint32(az))
t=aA
s:if t==0{goto t
}
e= -1
if t==0{goto u
}
aE= *_i32(a,uint32(t)+8)
z=aE
v:if z==0{d=e
goto b
}
aF= *_i32(a,uint32(z)+4)
switch aF-13{case 0:goto g
default:case 2:goto w
}
aJ= *_i32(a,uint32(c)+32)
*_i32(a,uint32(f)+32)=9832335
l=0
aK=Fn15158(m,l,l,l,aJ,l,25,1,3,l,l,l,l,l,8635152,f+32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=e
b:m.G0=f+80
if d<0{g=h
goto c
}
ac=Fn16096(m,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ac== -1{g=h
goto c
}
g=d+K+ac
c:ad=g
x:if ad== -1{goto y
}
ae=3
z: *_i32(a,uint32(l1)+8)=ae
d:m.G0=b+128
return
h:B=l0+16
goto i
a:return
j:C=0
Fn13876(m,C,8520852,C)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto d
k:F= -1
goto l
m: *_i32(a,uint32(b))=8937192
ap= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+4)=ap
Fn11511(m,2,8759905,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
n:G=x
goto o
p:if q==0{g=h
goto c
}
if y==0{g=h
goto c
}
ar=int32(*_u8(a,uint32(q)))
if ar==0{g=h
goto c
}
H=Fn16110(m,c,x,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if H== -1{g=h
goto c
}
I=Fn16099(m,c,y)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if I== -1{g=h
goto c
}
J=Fn16096(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if J== -1{g=h
goto c
}
ad=I+H+J
goto x
q: *_i32(a,uint32(f))=9832748
i=0
ax=Fn15158(m,i,i,i,i,i,25,1,3,i,i,i,i,i,8635152,f)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d= -1
goto b
r:t=0
goto s
t:aB= *_i32(a,uint32(c)+32)
*_i32(a,uint32(f)+16)=9832335
j=0
aC=Fn15158(m,j,j,j,aB,j,25,1,3,j,j,j,j,j,8635152,f+16)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d= -1
goto b
u:z=0
goto v
g:if r!=0{goto A
}
S=0
if p==S{A=S
goto B
}
aX= *_i32(a,uint32(c))
T=Fn15573(m,aX,9254357)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if T<0{d=e
goto b
}
U=T
C:aZ= *_i32(a,uint32(c))
V=Fn15573(m,aZ,9718121)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if V<0{d=e
goto b
}
a1= *_i32(a,uint32(c))
W=c+28
X=Fn15539(m,a1,1,W)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if X<0{d=e
goto b
}
a3= *_i32(a,uint32(c))
Y=Fn15573(m,a3,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if Y<0{d=e
goto b
}
a5= *_i32(a,uint32(c))
Z=Fn15539(m,a5,1,W)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if Z<0{d=e
goto b
}
A=U+V+X+Y+Z
B:if s==0{goto D
}
a7= *_i32(a,uint32(c))
aa=Fn15573(m,a7,9609316)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if aa<0{d=e
goto b
}
a9= *_i32(a,uint32(c))
ab=Fn15573(m,a9,s)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if ab<0{d=e
goto b
}
d=A+aa+ab
goto b
w:if s==0{goto g
}
aG= *_i32(a,uint32(c)+32)
*_i32(a,uint32(f)+64)=9831073
k=0
aH=Fn15158(m,k,k,k,aG,k,25,1,3,k,k,k,k,k,8635152,f- -64)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d=e
goto b
A:if p==0{goto E
}
aP= *_i32(a,uint32(c))
N=Fn15573(m,aP,9609296)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if N<0{d=e
goto b
}
aR= *_i32(a,uint32(c))
O=c+28
P=Fn15539(m,aR,1,O)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if P<0{d=e
goto b
}
aT= *_i32(a,uint32(c))
Q=Fn15573(m,aT,r)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if Q<0{d=e
goto b
}
aV= *_i32(a,uint32(c))
R=Fn15539(m,aV,1,O)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if R<0{d=e
goto b
}
U=N+P+Q+R
goto C
E:aM= *_i32(a,uint32(c)+32)
*_i32(a,uint32(f)+48)=9832942
n=0
aN=Fn15158(m,n,n,n,aM,n,25,1,3,n,n,n,n,n,8635152,f+48)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=e
goto b
D:d=A
goto b
y:ae=2
goto z
}
func Fn10392(m*base.Module,l0 int32,l1 int32){a:=m.M
var az,aA,aB,b,aC,aD,aE,k,l,aF,N,aG,aH,w,aI,aJ int32
var x,aK,aL,aM,aN,aO,O,aP,P,aQ,aR,aS,Q,R,S,aT int32
var aU,c,aV,aW,aX,aY,y,T,aZ,a0,n,a1,a2,a3,a4,a5 int32
var a6,o,a7,a8,z,a9,ba,bb,bc,bd,be,bf,U,bg,bh,V int32
var d,bi,W,f,A,p,g,B,X,bj,bk,Y,bl,h,Z,bm int32
var e,bn,aa,bo,bp,bq,br,ab,bs,bt,bu,bv,bw,ac,bx,ad int32
var by,ae,C,af,D,ag,bz,bA,bB,q,bC,bD,bE,bF,i,bG int32
var ah,bH,bI,bJ,ai,aj,ak,bK,bL,bM,r,bN,al,bO,am,bP int32
var bQ,bR,an,bS,bT,bU,ao,ap,s,bV,aq,E,ar,j,bW,F int32
var as,G,H,at,bX,au,t,bY,I,av,J,K,aw,bZ,ax,u int32
var ay,b0,v,b1,b2,b3 int32
var L int64
_,_,_,_,_,_=a7,a9,bb,bd,bf,bK
az=m.G0
aA=m.G4
if az-aA<65536{goto q
}
aB=m.G0
b=aB-48
m.G0=b
*_i32(a,uint32(b)+40)=0
aC= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+40
aD=Fn11538(m,aC,8707474,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD== -1{goto b
}
k=l0+16
l= *_i32(a,uint32(k))
aF= *_i32(a,uint32(l-48))
if aF!=0{goto r
}
aH= *_i32(a,uint32(b)+40)
w=Fn442(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if w==0{goto s
}
x= *_i32(a,uint32(b)+40)
aK= *_i32(a,uint32(x))
aL= *_i32(a,uint32(aK)+20)
aM= *_i32(a,uint32(aL)+12)
if aM==0{goto t
}
*_i32(a,uint32(b)+16)=0
aO= *_i32(a,uint32(w)+4)
switch aO-9{case 0,4:R=x
goto u
default:}
O= *_i32(a,uint32(w)+32)
if O==0{goto v
}
P= *_i32(a,uint32(x))
aQ= *_i32(a,uint32(P)+20)
aR= *_i32(a,uint32(aQ))
Fn1735(m,O,b+8,P-aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Q=b+8
*_i32(a,uint32(b)+40)=Q
R=Q
u:S= *_i32(a,uint32(R))
aT= *_i32(a,uint32(S)+20)
aU= *_i32(a,uint32(aT)+12)
c=m.T0[aU].(func(*base.Module,int32)int32)(m,S)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn13803(m,b+8)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if c==0{goto b
}
*_i32(a,uint32(b)+32)=776
*_i32(a,uint32(b)+24)=c
aX=Fn442(m,b+24)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
y= *_i32(a,uint32(c))
if uint32(y)<=1{goto w
}
*_i32(a,uint32(c))=y-1
a4= *_i32(a,uint32(c)+4)
if a4&-1008!=0{goto h
}
Fn13207(m,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
h:Fn11511(m,1,9556271,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
b:m.G0=b+48
return
q:base.Wasm_trap_unreachable()
for{}
a:return
r:N=0
Fn13876(m,N,8544902,N)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
s:Fn11510(m,1,8968912,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
t:Fn11510(m,1,8968544,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
v:Fn11511(m,1,8488334,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
x:o= *_i32(a,uint32(aX)+32)
a7=28160004
a8= *(*int32)(unsafe.Add(a,_consts[101]))
z=0
*(*int32)(unsafe.Add(a,_consts[101]))=z
a9=28159992
ba= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=z
bb=28160008
bc= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=z
bd=28160012
be= *(*int32)(unsafe.Add(a,_consts[104]))
*(*int32)(unsafe.Add(a,_consts[104]))=0
bf=28160000
U= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=1
*(*int32)(unsafe.Add(a,_consts[104]))=1
*(*int32)(unsafe.Add(a,_consts[101]))=6
bg= *_i32(a,uint32(n)+4)
bh=int32(*_u8(a,uint32(bg)+24))
if bh!=2{goto d
}
V= *_i32(a,uint32(o)+12)
if V==0{goto d
}
d=V
i:bi= *_i32(a,uint32(d)+4)
if bi!=1{goto j
}
W= *_i32(a,uint32(d)+44)
if W!=0{goto y
}
z:ae= *_i32(a,uint32(d)+12)
if ae!=0{d=ae
goto i
}
j:C=d
A:af= *_i32(a,uint32(C)+24)
if af!=0{d=af
goto i
}
D= *_i32(a,uint32(C)+20)
if D==o{goto d
}
if D!=0{C=D
goto A
}
ag=0
Fn13876(m,ag,9479599,ag)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
d:bA= *(*int32)(unsafe.Add(a,_consts[106]))
if bA==0{goto B
}
C:if o==0{goto k
}
q=Fn37083(m,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if q==0{goto k
}
bD=Fn37093(m,q,o)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{i=q
goto D
}
Fn37085(m,q)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
k:i=0
D: *(*int32)(unsafe.Add(a,_consts[101]))=a8
*(*int32)(unsafe.Add(a,_consts[102]))=ba
*(*int32)(unsafe.Add(a,_consts[103]))=bc
*(*int32)(unsafe.Add(a,_consts[104]))=be
*(*int32)(unsafe.Add(a,_consts[105]))=U
if U==0{goto E
}
F:if i==0{goto G
}
ai= *_i32(a,uint32(n)+4)
*_i32(a,uint32(ai))=0
aj=l-40
ak= *_i32(a,uint32(aj))
if ak!=0{goto H
}
r=ai
I: *_i32(a,uint32(aj))=r
bN= *_i32(a,uint32(r)+20)
al=1
*_i32(a,uint32(r)+20)=bN+al
bO= *_i32(a,uint32(c))
am=bO-al
*_i32(a,uint32(c))=am
if am==0{goto J
}
bQ= *_i32(a,uint32(c)+4)
if bQ&-1008!=0{goto l
}
Fn13207(m,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
l:an=l-56
bS= *_i32(a,uint32(k))
bT=Fn13668(m,bS+48)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT!=0{goto m
}
ao= *_i32(a,uint32(i)+16)
if ao==0{goto n
}
ap= *_i32(a,uint32(ao)+12)
if ap==0{goto n
}
s=ap
K:bV= *_i32(a,uint32(s)+4)
if bV==1{goto L
}
aq= *_i32(a,uint32(s)+24)
if aq!=0{s=aq
goto K
}
n:E=0
M:if E==0{goto e
}
ar= *_i32(a,uint32(E)+12)
if ar==0{goto e
}
j=ar
N:bW= *_i32(a,uint32(j)+4)
if bW!=1{goto o
}
F= *_i32(a,uint32(j)+8)
as=8418371
if F==as{goto O
}
if F==0{goto P
}
G=F
H=as
Q:at=int32(*_u8(a,uint32(G)))
bX=int32(*_u8(a,uint32(H)))
if at!=bX{goto R
}
au=1
if at!=0{G=G+au
H=H+au
goto Q
}
t=1
f:if t==0{goto o
}
bY= *_i32(a,uint32(j)+36)
I= *_i32(a,uint32(bY)+8)
av=8772801
if I==av{goto S
}
if I==0{goto T
}
J=I
K=av
U:aw=int32(*_u8(a,uint32(J)))
bZ=int32(*_u8(a,uint32(K)))
if aw!=bZ{goto V
}
ax=1
if aw!=0{J=J+ax
K=K+ax
goto U
}
u=1
g:if u!=0{goto m
}
o:ay= *_i32(a,uint32(j)+24)
if ay!=0{j=ay
goto N
}
e:v= *_i32(a,uint32(an))
if v!=0{goto W
}
X:b3= *_i32(a,uint32(k))
*_i32(a,uint32(i)+168)=k
*_i32(a,uint32(b3-56))=i
*_i32(a,uint32(l1)+8)=3
goto b
w:T= *_i32(a,uint32(b)+24)
aZ= *_i32(a,uint32(T)+20)
a0= *_i32(a,uint32(aZ))
n=T-a0
a1= *_i32(a,uint32(n)+4)
a2= *_i32(a,uint32(a1)+20)
if uint32(a2)<2{goto x
}
*_i32(a,uint32(c))=y-1
Fn13596(m,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto h
y:f=W
Y:A= *(*int32)(unsafe.Add(a,_consts[107]))
p=0
g= *_i32(a,uint32(f)+36)
if g==p{h=p
goto c
}
B= *_i32(a,uint32(g)+16)
if A==B{goto Z
}
if B&1!=0{goto aa
}
X=B
ab:if X!=0{h=p
goto c
}
bj= *_i32(a,uint32(g)+8)
bk=Fn15581(m,bj,A)
a=m.M
if bk==0{h=p
goto c
}
Y=1
bl= *_i32(a,uint32(g)+16)
if bl!=0{h=Y
goto c
}
*_i32(a,uint32(g)+16)=A
h=Y
c:Z=h
ac:if Z!=0{goto ad
}
ae:ad= *_i32(a,uint32(f)+24)
if ad!=0{f=ad
goto Y
}
af:by= *_i32(a,uint32(d)+4)
if by!=1{goto j
}
goto z
Z:Z=1
goto ac
aa:X=0
goto ab
ad:bm= *(*int32)(unsafe.Add(a,_consts[108]))
e=m.T0[bm].(func(*base.Module,int32)int32)(m,24)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if e==0{goto af
}
aa=Fn449(m,f,b+47)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
L=0
*_i64(a,uint32(e))=L
*_i64(a,uint32(e)+16)=L
*_i64(a,uint32(e)+8)=L
*_i32(a,uint32(e)+4)=18
bp=int32(*_u8(a,uint32(b)+47))
if bp!=0{goto ag
}
bq=Fn15578(m,aa)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
ab=bq
ah: *_i32(a,uint32(e)+8)=ab
bs= *_i32(a,uint32(f)+36)
bt= *_i32(a,uint32(bs)+12)
if bt!=0{goto ai
}
ac=0
aj: *_i32(a,uint32(e)+12)=ac
bx= *_i32(a,uint32(d)+48)
*_i32(a,uint32(d)+48)=e
*_i32(a,uint32(e))=bx
goto ae
ag:ab=aa
goto ah
ai:bu= *_i32(a,uint32(f)+8)
bv=Fn15578(m,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
ac=bv
goto aj
B:bB=Fn38022(m,4)
a=m.M
*(*int32)(unsafe.Add(a,_consts[106]))=bB
goto C
E: *(*int32)(unsafe.Add(a,_consts[109]))=1
goto F
G:bG= *_i32(a,uint32(c))
ah=bG-1
*_i32(a,uint32(c))=ah
if ah==0{goto ak
}
bI= *_i32(a,uint32(c)+4)
if bI&-1008!=0{goto p
}
Fn13207(m,c)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
p: *_i32(a,uint32(l1)+8)=2
goto b
ak:Fn13596(m,c)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto p
H:bK=Fn416(m,ak)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(n)+4)
r=bM
goto I
J:Fn13596(m,c)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto l
m:b0=1
*_u8(a,uint32(l-44))=uint8(b0)
goto e
L:E=s
goto M
O:t=1
goto f
P:t=0
goto f
R:t=0
goto f
S:u=1
goto g
T:u=0
goto g
V:u=0
goto g
W:b1= *_i32(a,uint32(v)+168)
if b1!=0{goto al
}
am:Fn37085(m,v)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(an))=0
goto X
al: *_i32(a,uint32(v)+168)=0
goto am
}
func Fn12453(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aj,j,ak,k,al,am,b,c,o,an,w,ao,x,ap,aq,y int32
var q,ar,z,as,A,at,au,B,C,av,D,aw,E,g,ax,ay int32
var F,az,G,H,aA,I,aB,aC,J,K,h,aD,L,r,aE,N int32
var aF,O,aG,aH,P,aI,aJ,aK,Q,p,aL,aM,l,aN,aO,aP int32
var aQ,d,aR,n,aS,aT,aU,aV,e,R,aW,S,aX,T,aY,aZ int32
var U,V,a0,W,a1,X,a2,a3,Y,Z,i,a4,aa,s,a5,ab int32
var a6,a7,a8,ac,a9,ba,ad,bb,bc,bd,ae,t,be,bf,u,bg int32
var af,bh,ag,bi,bj,bk,v,bl,ah,bm,ai,bn,bo,bp,f int32
aj= *_i32(a,uint32(l1)+8)
j=l0+aj
ak= *_i32(a,uint32(l1)+4)
k=l0+ak
al=int32(*_u8(a,uint32(k)+8))
if al!=6{goto e
}
am=int32(*_u8(a,uint32(j)+8))
if am!=6{goto e
}
b= *_i32(a,uint32(j))
c= *_i32(a,uint32(k))
o= *_i32(a,uint32(c)+16)
if o==0{goto n
}
q= *_i32(a,uint32(b)+16)
if q==0{goto o
}
C= *_i32(a,uint32(c)+4)
av= *_i32(a,uint32(b)+4)
D=C&av&512
if C&64!=0{goto f
}
aw= *_i32(a,uint32(c))
if aw!=1{goto f
}
E=o+q
g=Fn11467(m,c,1,E,24)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(g)+16)=E
ay= *_i32(a,uint32(g)+4)
F=ay& -513
*_i32(a,uint32(g)+4)=F
*_i64(a,uint32(g)+8)=0
az= *_i32(a,uint32(b)+16)
G=az+1
if G!=0{goto p
}
q: *_i32(a,uint32(g)+4)=F|D
aA= *_i32(a,uint32(l1)+12)
I=l0+aA
*_i32(a,uint32(I)+8)=262
*_i32(a,uint32(I))=g
aB=int32(*_u8(a,uint32(b)+4))
if aB&64!=0{f=l1
goto b
}
aC= *_i32(a,uint32(b))
J=aC-1
*_i32(a,uint32(b))=J
if J==0{p=b
goto d
}
f=l1
b:return f+28
e: *_i32(a,uint32(l0))=l1
aM=int32(*_u8(a,uint32(k)+8))
if aM==6{goto r
}
aP=Fn13655(m,k)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
d=aP
g:aR=int32(*_u8(a,uint32(j)+8))
if aR==6{goto s
}
aU=Fn13655(m,j)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e=aU
h:R= *_i32(a,uint32(d)+16)
if R==0{goto t
}
V= *_i32(a,uint32(e)+16)
if V==0{goto u
}
Z=R+V
i=Fn11462(m,(Z+28)&-8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(i)+16)=Z
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i))=1
aa=i+20
s= *_i32(a,uint32(d)+16)
if s!=0{goto v
}
w:a5= *_i32(a,uint32(e)+16)
ab=a5+1
if ab!=0{goto x
}
y:a6= *_i32(a,uint32(e)+4)
a7= *_i32(a,uint32(d)+4)
a8= *_i32(a,uint32(l1)+12)
ac=l0+a8
*_i32(a,uint32(ac))=i
*_i32(a,uint32(ac)+8)=262
*_i32(a,uint32(i)+4)=a6&a7&512|22
a9=int32(*_u8(a,uint32(d)+4))
if a9&64!=0{goto i
}
ba= *_i32(a,uint32(d))
ad=ba-1
*_i32(a,uint32(d))=ad
if ad!=0{goto i
}
Fn11415(m,d)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
i:bc=int32(*_u8(a,uint32(e)+4))
if bc&64!=0{goto c
}
bd= *_i32(a,uint32(e))
ae=bd-1
*_i32(a,uint32(e))=ae
if ae!=0{goto c
}
t=e
j:Fn11415(m,t)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c:bf= *_i32(a,uint32(l1)+4)
u=l0+bf
bg=int32(*_u8(a,uint32(u)+9))
if bg==0{goto k
}
af= *_i32(a,uint32(u))
bh= *_i32(a,uint32(af))
ag=bh-1
*_i32(a,uint32(af))=ag
if ag!=0{goto k
}
bi= *_i32(a,uint32(u))
Fn13802(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
k:bk= *_i32(a,uint32(l1)+8)
v=l0+bk
bl=int32(*_u8(a,uint32(v)+9))
if bl==0{goto l
}
ah= *_i32(a,uint32(v))
bm= *_i32(a,uint32(ah))
ai=bm-1
*_i32(a,uint32(ah))=ai
if ai!=0{goto l
}
bn= *_i32(a,uint32(v))
Fn13802(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
l:bp= *_i32(a,uint32(l0))
f=bp
goto b
d:Fn11415(m,p)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
f=l1
goto b
n:an= *_i32(a,uint32(l1)+12)
w=l0+an
*_i32(a,uint32(w))=b
ao= *_i32(a,uint32(b)+4)
if ao&64!=0{goto z
}
x=262
A: *_i32(a,uint32(w)+8)=x
ap=int32(*_u8(a,uint32(c)+4))
if ap&64!=0{f=l1
goto b
}
aq= *_i32(a,uint32(c))
y=aq-1
*_i32(a,uint32(c))=y
if y==0{p=c
goto d
}
f=l1
goto b
z:x=6
goto A
o:ar= *_i32(a,uint32(l1)+12)
z=l0+ar
*_i32(a,uint32(z))=c
as= *_i32(a,uint32(c)+4)
if as&64!=0{goto B
}
A=262
C: *_i32(a,uint32(z)+8)=A
at=int32(*_u8(a,uint32(b)+4))
if at&64!=0{f=l1
goto b
}
au= *_i32(a,uint32(b))
B=au-1
*_i32(a,uint32(b))=B
if B==0{p=b
goto d
}
f=l1
goto b
B:A=6
goto C
f:K=o+q
h=Fn11462(m,(K+28)&-8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(h)+16)=K
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h))=1
L=h+20
r= *_i32(a,uint32(c)+16)
if r!=0{goto D
}
E:aE= *_i32(a,uint32(b)+16)
N=aE+1
if N!=0{goto F
}
G: *_i32(a,uint32(h)+4)=D|22
aF= *_i32(a,uint32(l1)+12)
O=l0+aF
*_i32(a,uint32(O))=h
*_i32(a,uint32(O)+8)=262
aG=int32(*_u8(a,uint32(c)+4))
if aG&64!=0{goto m
}
aH= *_i32(a,uint32(c))
P=aH-1
*_i32(a,uint32(c))=P
if P!=0{goto m
}
Fn11415(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
m:aJ=int32(*_u8(a,uint32(b)+4))
if aJ&64!=0{f=l1
goto b
}
aK= *_i32(a,uint32(b))
Q=aK-1
*_i32(a,uint32(b))=Q
if Q!=0{f=l1
goto b
}
p=b
goto d
a:return 0
p:H=20
base.MemoryCopy(m,g+o+H,b+H,G)
goto q
D:base.MemoryCopy(m,L,c+20,r)
goto E
F:base.MemoryCopy(m,L+r,b+20,N)
goto G
r:l= *_i32(a,uint32(k))
aN=int32(*_u8(a,uint32(l)+4))
if aN&64!=0{d=l
goto g
}
aO= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aO+1
d=l
goto g
s:n= *_i32(a,uint32(j))
aS=int32(*_u8(a,uint32(n)+4))
if aS&64!=0{e=n
goto h
}
aT= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aT+1
e=n
goto h
t:aW= *_i32(a,uint32(l1)+12)
S=l0+aW
*_i32(a,uint32(S))=e
aX= *_i32(a,uint32(e)+4)
if aX&64!=0{goto H
}
T=262
I: *_i32(a,uint32(S)+8)=T
aY=int32(*_u8(a,uint32(d)+4))
if aY&64!=0{goto c
}
aZ= *_i32(a,uint32(d))
U=aZ-1
*_i32(a,uint32(d))=U
if U==0{t=d
goto j
}
goto c
H:T=6
goto I
u:a0= *_i32(a,uint32(l1)+12)
W=l0+a0
*_i32(a,uint32(W))=d
a1= *_i32(a,uint32(d)+4)
if a1&64!=0{goto J
}
X=262
K: *_i32(a,uint32(W)+8)=X
a2=int32(*_u8(a,uint32(e)+4))
if a2&64!=0{goto c
}
a3= *_i32(a,uint32(e))
Y=a3-1
*_i32(a,uint32(e))=Y
if Y==0{t=e
goto j
}
goto c
J:X=6
goto K
v:base.MemoryCopy(m,aa,d+20,s)
goto w
x:base.MemoryCopy(m,aa+s,e+20,ab)
goto y
}
func Fn12591(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aS,aT,aU,aV,p,x,T,U,V,W,X,Y,aW,aX,aY,aZ int32
var Z,d,a0,a1,a2,k,a3,h,aa,a4,ab,a5,i,a6,ac,a7 int32
var a8,ad,y,a9,z,ba,bb,c,ae,af,bc,A,bd,be,ag,l int32
var ah,ai,aj,B,ak,al,am,an,e,ao,g,ap,aq,ar,bf,q int32
var bg,f,as,bh,bi,r,s,C,bj,at,D,E,F,au,av,aw int32
var G,ax,H,bk,I,J,bl,ay,K,az,t,u,aA,bm,bn,aB int32
var L,aC,N,n,bo,bp,aD,aE,bq,j,aF,aG,aH,br,O,aI int32
var bs,v,bt,aJ,bu,bv,bw,bx,by,bz,b,bA,bB,aK,aL,aM int32
var bC,P,aN,bD,w,bE,aO,bF,bG,o,aP,bH,bI,Q,R,bJ int32
var aQ,bK,bL,S,bM int32
var bN,bO,aR,bP,bQ,bR,bS int64
aS=m.G0
aT=m.G4
if aS-aT<65536{goto p
}
aU=m.G0
m.G0=aU-32
*_i32(a,uint32(l0))=l1
aV= *_i32(a,uint32(l1)+4)
p=l0+aV
x=int32(*_u8(a,uint32(p)+8))
if x==8{Z=p
goto g
}
if x==10{goto q
}
X=p
Y=x
r:if Y==0{goto s
}
t:aX= *_i32(a,uint32(l1)+8)
Fn11496(m,X,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
aZ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aZ)+8)=1
a:bL= *_i32(a,uint32(l0))
S=bL+28
h:bM=m.G0
m.G0=bM+32
return S
p:base.Wasm_trap_unreachable()
for{}
g:d= *_i32(a,uint32(Z))
a0= *_i32(a,uint32(d)+16)
a1= *_i32(a,uint32(l0)+40)
a2= *_i32(a,uint32(l1)+16)
k=a1+a2&-2
a3= *_i32(a,uint32(k))
if a0!=a3{goto b
}
h= *_i32(a,uint32(k)+4)
if 16<=h{aD=h
goto i
}
if 0<h{goto u
}
q= *_i32(a,uint32(d)+24)
if q==0{goto b
}
bg= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(bg))
if h!= -1{goto v
}
I=q
w:J= *_i32(a,uint32(I)+16)
bl= *_i32(a,uint32(I)+12)
aR= *_i64(a,uint32(f)+8)
ay= *_i32(a,uint32(J+(bl|base.I32_wrap_i64(aR))<<2))
if ay== -1{goto x
}
K=ay+J
az= *_i32(a,uint32(K)+24)
if az==f{N=K
goto j
}
t=K
u=az
y:bP= *_i64(a,uint32(t)+16)
if bP!=aR{goto e
}
if u==0{goto e
}
aA= *_i32(a,uint32(u)+16)
bm= *_i32(a,uint32(f)+16)
if aA!=bm{goto e
}
bn=Fn37983(m,u+20,f+20,aA)
a=m.M
if bn==0{N=t
goto j
}
e:aB= *_i32(a,uint32(t)+12)
if aB== -1{goto z
}
L=aB+J
aC= *_i32(a,uint32(L)+24)
if aC!=f{t=L
u=aC
goto y
}
N=L
j:n=N
k:if n==0{goto b
}
bo= *_i32(a,uint32(d)+24)
bp= *_i32(a,uint32(bo)+16)
*_i32(a,uint32(k)+4)=bp-n-2
j=n
f:aF= *_i32(a,uint32(j)+8)
if aF&65280==0{v=j
goto l
}
if aF&255==10{goto A
}
O=j
B:aI= *_i32(a,uint32(O))
bs= *_i32(a,uint32(aI))
*_i32(a,uint32(aI))=bs+1
v=O
l:bQ= *_i64(a,uint32(v))
bt= *_i32(a,uint32(l1)+12)
aJ=l0+bt
bu= *_i32(a,uint32(v)+8)
*_i32(a,uint32(aJ)+8)=bu
*_i64(a,uint32(aJ))=bQ
S=l1+28
goto h
q:T= *_i32(a,uint32(p))
U=8
V=T+U
W=int32(*_u8(a,uint32(T)+16))
if W==U{Z=V
goto g
}
X=V
Y=W
goto r
s:Fn12084(m,l0)
a=m.M
aW=m.ExcPending
if aW==0{goto t
}
c:return 0
b:bv= *_i32(a,uint32(l1)+8)
bw= *_i32(a,uint32(bv))
bx= *_i32(a,uint32(l1)+12)
by= *_i32(a,uint32(d)+20)
bz= *_i32(a,uint32(by)+20)
b=m.T0[bz].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,bw,0,k,l0+bx)
a=m.M
bA=m.ExcPending
if bA!=0{goto c
}
bB= *_i32(a,uint32(l1)+12)
if b!=l0+bB{goto C
}
bG=int32(*_u8(a,uint32(b)+8))
if bG!=10{goto a
}
o= *_i32(a,uint32(b))
aP= *_i32(a,uint32(o))
if aP==1{goto D
}
*_i32(a,uint32(o))=aP-1
Q= *_i32(a,uint32(b))
R= *_i32(a,uint32(Q)+8)
bJ= *_i32(a,uint32(Q)+12)
aQ= *_i32(a,uint32(Q)+16)
*_i32(a,uint32(b)+8)=aQ
*_i32(a,uint32(b)+4)=bJ
*_i32(a,uint32(b))=R
if aQ&65280==0{goto a
}
bK= *_i32(a,uint32(R))
*_i32(a,uint32(R))=bK+1
goto a
i:aE=aD+d
bq= *_i32(a,uint32(aE)+8)
if bq==0{goto b
}
j=aE
goto f
u:aa= *_i32(a,uint32(k)+8)
if h&2!=0{bf= *_i32(a,uint32(aa))
aD=bf
goto i
}
if h&8==0{goto b
}
a4= *_i32(a,uint32(d))
ab=1
*_i32(a,uint32(d))=a4+ab
a5= *_i32(a,uint32(aa)+36)
i= *_i32(a,uint32(a5))
a6= *_i32(a,uint32(i)+44)
ac=a6+3
a7=int32(*_u8(a,uint32(i)))
if a7!=ab{goto E
}
ad=ac
F:y=ad<<4
a9= *(*int32)(unsafe.Add(a,_consts[110]))
z= *(*int32)(unsafe.Add(a,_consts[111]))
if uint32(a9-z)<uint32(y){goto G
}
*(*int32)(unsafe.Add(a,_consts[111]))=y+z
c=z
ae=2097928
H: *_i32(a,uint32(c)+32)=l0
af=0
*_i32(a,uint32(c)+28)=af
*_i32(a,uint32(c)+24)=ae
*_i32(a,uint32(c)+16)=d
*_i32(a,uint32(c)+12)=i
*_i32(a,uint32(c)+4)=af
bc= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=l0+bc
A= *_i32(a,uint32(i)+36)
if A&1!=0{goto I
}
ag=A
J: *(*int32)(unsafe.Add(a,_consts[70]))=c
*_i32(a,uint32(c)+40)=ag
l= *_i32(a,uint32(i)+60)
if l==0{goto m
}
ah=c+48
ai=l&7
if ai==0{goto K
}
aj=ai
B=ah
L: *_i32(a,uint32(B+8))=0
ak=B+16
al=aj-1
if al!=0{aj=al
B=ak
goto L
}
am=ak
an=l& -8
M:if uint32(l)<8{goto m
}
e=am
ao=an
N:g=0
*_i32(a,uint32(e+120))=g
*_i32(a,uint32(e+104))=g
*_i32(a,uint32(e+88))=g
*_i32(a,uint32(e+72))=g
*_i32(a,uint32(e+56))=g
*_i32(a,uint32(e+40))=g
*_i32(a,uint32(e+24))=g
ap=8
*_i32(a,uint32(e+ap))=g
aq=ao-ap
if aq!=0{e=e+128
ao=aq
goto N
}
m:ar= *_i32(a,uint32(i)+68)
*_i32(a,uint32(c))=ar
S=ar|1
goto h
E:a8= *_i32(a,uint32(i)+60)
ad=a8+ac
goto F
G:ba=Fn12045(m,y)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
c=ba
ae=2360072
goto H
I:bd= *(*int32)(unsafe.Add(a,_consts[112]))
be= *_i32(a,uint32(bd+A))
ag=be
goto J
K:am=ah
an=l
goto M
v:as= -2-h
bh= *_i32(a,uint32(q)+20)
if uint32(bh<<5)<=uint32(as){goto d
}
bi= *_i32(a,uint32(q)+16)
r=bi+as
s= *_i32(a,uint32(r)+24)
if s==f{j=r
goto f
}
if s==0{goto d
}
bN= *_i64(a,uint32(r)+16)
bO= *_i64(a,uint32(f)+8)
if bN!=bO{goto d
}
C= *_i32(a,uint32(s)+16)
bj= *_i32(a,uint32(f)+16)
if C!=bj{goto d
}
at=20
D=0
if C==D{H=D
goto n
}
E=s+at
F=f+at
au=C
O:av=int32(*_u8(a,uint32(E)))
aw=int32(*_u8(a,uint32(F)))
if av==aw{goto P
}
H=av-aw
n:if H==0{j=r
goto f
}
d: *_i32(a,uint32(k)+4)= -1
bk= *_i32(a,uint32(d)+24)
I=bk
goto w
P:G=1
ax=au-G
if ax!=0{E=E+G
F=F+G
au=ax
goto O
}
H=D
goto n
x:n=0
goto k
z:n=0
goto k
A:aG= *_i32(a,uint32(j))
aH=aG+8
br=int32(*_u8(a,uint32(aG)+17))
if br==0{v=aH
goto l
}
O=aH
goto B
C:aK= *_i32(a,uint32(b)+8)
if aK&65280==0{w=b
goto o
}
if aK&255==10{goto Q
}
P=b
R:aN= *_i32(a,uint32(P))
bD= *_i32(a,uint32(aN))
*_i32(a,uint32(aN))=bD+1
w=P
o:bR= *_i64(a,uint32(w))
bE= *_i32(a,uint32(l1)+12)
aO=l0+bE
bF= *_i32(a,uint32(w)+8)
*_i32(a,uint32(aO)+8)=bF
*_i64(a,uint32(aO))=bR
goto a
Q:aL= *_i32(a,uint32(b))
aM=aL+8
bC=int32(*_u8(a,uint32(aL)+17))
if bC==0{w=aM
goto o
}
P=aM
goto R
D:bS= *_i64(a,uint32(o)+8)
bH= *_i32(a,uint32(o)+16)
*_i32(a,uint32(b)+8)=bH
*_i64(a,uint32(b))=bS
Fn11458(m,o)
a=m.M
bI=m.ExcPending
if bI!=0{goto c
}
goto a
goto a
}
func Fn13749(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,aZ,b,a0,j,U,k,a1,l,a2,a3,V,a4,W,X,Y int32
var a5,n,Z,o,a6,p,a7,a8,aa,a9,ab,ac,ad,ba,q,ae int32
var r,bb,s,bc,bd,af,be,ag,ah,ai,aj,bf,bg,bh,bi,bj int32
var ak,bk,t,bl,u,bm,bn,al,v,bo,w,e,x,am,y,bp int32
var z,bq,br,an,bs,ao,ap,aq,bt,A,bu,B,bv,C,bw,bx int32
var by,D,ar,bz,bA,E,as,at,bB,c,bC,au,F,bD,G,bE int32
var bF,av,bG,aw,H,ax,ay,bH,bI,az,bJ,aA,aB,I,bK,J int32
var bL,bM,bN,aC,K,bO,bP,aD,bQ,aE,bR,aF,f,L,aG,N int32
var bS,O,bT,bU,aH,bV,g,aI,aJ,aK,aL,d,bW,bX,bY,aM int32
var bZ,aN,aO,b0,aP,b1,aQ,P,Q,b2,b3,b4,aR,b5,aS,aT int32
var aU,b6,R int32
var b7 float64
var S,h,aV,aW,i,aX,aY int64
_,_,_,_,_,_,_,_,_,_=a2,a7,bc,bq,bw,bE,bL,bT,bX,b3
T=int32(*_u8(a,uint32(l1)+8))
if uint32(T)<=6{goto d
}
aD= -1
if T!=8{R=aD
goto c
}
bQ= *_i32(a,uint32(l1))
aE= *_i32(a,uint32(bQ)+16)
bR=int32(*_u8(a,uint32(aE)+19))
if bR&16==0{R=aD
goto c
}
aF= *_i32(a,uint32(aE)+4)
f= *_i32(a,uint32(aF)+16)
L= *_i32(a,uint32(l0))
if L!=0{goto e
}
O=f
f:bT=Fn13743(m,l0,O,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
aH= *_i32(a,uint32(l0))
bV= *_i32(a,uint32(aH)+16)
g=O
aI=aH
aJ=bV
g:if f!=0{goto h
}
i:aL= *_i32(a,uint32(l0))
*_i32(a,uint32(aL)+16)=g
d=g+2
bW= *_i32(a,uint32(l0)+4)
if uint32(bW)<=uint32(d){goto j
}
aN=aL
aO=g
k:b0=14906
*_u16(a,uint32(aO+aN)+20)=uint16(b0)
aP= *_i32(a,uint32(l0))
*_i32(a,uint32(aP)+16)=d
b1= *_i32(a,uint32(l1))
aQ= *_i32(a,uint32(b1)+32)
P= *_i32(a,uint32(aQ)+16)
Q=P+d
b2= *_i32(a,uint32(l0)+4)
if uint32(b2)<=uint32(Q){goto l
}
aS=d
aT=aP
m:if P!=0{goto n
}
o:b6= *_i32(a,uint32(l0))
*_i32(a,uint32(b6)+16)=Q
p:R=0
c:return R
d:aZ=m.G0
b=aZ-32
m.G0=b
a0=int32(*_u8(a,uint32(l1)+8))
switch a0-2{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
default:}
j= *_i32(a,uint32(l0))
if j==0{goto v
}
U= *_i32(a,uint32(j)+16)
k=U+4
a1= *_i32(a,uint32(l0)+4)
if uint32(k)<uint32(a1){W=j
X=k
Y=U
goto w
}
l=k
x:a2=Fn13743(m,l0,l,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
V= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(V)+16)
W=V
X=l
Y=a4
w: *_i32(a,uint32(W+Y)+20)=1280070990
a5= *_i32(a,uint32(l0))
*_i32(a,uint32(a5)+16)=X
b:m.G0=b+32
goto p
u:A= *_i32(a,uint32(l0))
if A==0{goto y
}
bu= *_i32(a,uint32(A)+16)
B=bu+1
bv= *_i32(a,uint32(l0)+4)
if uint32(B)<uint32(bv){D=B
ar=A
goto z
}
C=B
A:bw=Fn13743(m,l0,C,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l0))
D=C
ar=by
z:bz=39
*_u8(a,uint32(D+ar+19))=uint8(bz)
bA= *_i32(a,uint32(l0))
*_i32(a,uint32(bA)+16)=D
E= *_i32(a,uint32(l1))
as= *_i32(a,uint32(E)+16)
if uint32(l2)<uint32(as){goto B
}
at=as
C:Fn13745(m,l0,E+20,at)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
c= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(E)+16)
if uint32(l2)<uint32(bC){goto D
}
if c==0{goto E
}
bJ= *_i32(a,uint32(c)+16)
aA=c
aB=bJ
F:I=aB+1
bK= *_i32(a,uint32(l0)+4)
if uint32(I)<uint32(bK){aC=aA
K=I
goto G
}
J=I
H:bL=Fn13743(m,l0,J,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l0))
aC=bN
K=J
G:bO=39
*_u8(a,uint32(aC+K+19))=uint8(bO)
bP= *_i32(a,uint32(l0))
*_i32(a,uint32(bP)+16)=K
goto b
s:ak=b+31
S= *_i64(a,uint32(l1))
if S<0{goto I
}
bn=0
*_u8(a,uint32(b)+31)=uint8(bn)
al=ak
i=S
J:v=al-1
aX=10
aY=base.I64_div_u_s(i,aX)
bo=base.I32_wrap_i64(i-aY*aX)|48
*_u8(a,uint32(v))=uint8(bo)
if 9<uint64(i){al=v
i=aY
goto J
}
w=v
K:e=ak-w
x= *_i32(a,uint32(l0))
if x!=0{goto L
}
z=e
M:bq=Fn13743(m,l0,z,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
an= *_i32(a,uint32(l0))
bs= *_i32(a,uint32(an)+16)
ao=z
ap=an
aq=bs
N:if e!=0{goto O
}
P:bt= *_i32(a,uint32(l0))
*_i32(a,uint32(bt)+16)=ao
goto b
t:b7= *_f64(a,uint32(l1))
bi= *(*int32)(unsafe.Add(a,_consts[61]))
Fn13746(m,l0,b7,bi,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
q:q= *_i32(a,uint32(l0))
if q==0{goto Q
}
ae= *_i32(a,uint32(q)+16)
r=ae+5
bb= *_i32(a,uint32(l0)+4)
if uint32(r)<uint32(bb){ag=q
ah=r
ai=ae
goto R
}
s=r
S:bc=Fn13743(m,l0,s,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
af= *_i32(a,uint32(l0))
be= *_i32(a,uint32(af)+16)
ag=af
ah=s
ai=be
R:aj=ag+ai
bf=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
*_u8(a,uint32(aj)+24)=uint8(bf)
bg= *(*int32)(unsafe.Add(a,_consts[114]))
*_i32(a,uint32(aj)+20)=bg
bh= *_i32(a,uint32(l0))
*_i32(a,uint32(bh)+16)=ah
goto b
r:n= *_i32(a,uint32(l0))
if n==0{goto T
}
Z= *_i32(a,uint32(n)+16)
o=Z+4
a6= *_i32(a,uint32(l0)+4)
if uint32(o)<uint32(a6){ab=n
ac=o
ad=Z
goto U
}
p=o
V:a7=Fn13743(m,l0,p,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
aa= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(aa)+16)
ab=aa
ac=p
ad=a9
U: *_i32(a,uint32(ab+ad)+20)=1702195828
ba= *_i32(a,uint32(l0))
*_i32(a,uint32(ba)+16)=ac
goto b
v:l=4
goto x
a:return 0
T:p=4
goto V
Q:s=5
goto S
I:bk=0
*_u8(a,uint32(b)+31)=uint8(bk)
t=b+30
h=0-S
W:aV=10
aW=base.I64_div_u_s(h,aV)
bl=base.I32_wrap_i64(h-aW*aV)|48
*_u8(a,uint32(t))=uint8(bl)
u=t-1
if 9<uint64(h){t=u
h=aW
goto W
}
bm=45
*_u8(a,uint32(u))=uint8(bm)
w=u
goto K
L:am= *_i32(a,uint32(x)+16)
y=am+e
bp= *_i32(a,uint32(l0)+4)
if uint32(y)<uint32(bp){ao=y
ap=x
aq=am
goto N
}
z=y
goto M
O:base.MemoryCopy(m,ap+aq+20,w,e)
goto P
y:C=1
goto A
B:at=l2
goto C
D:if c==0{goto X
}
au= *_i32(a,uint32(c)+16)
F=au+3
bD= *_i32(a,uint32(l0)+4)
if uint32(F)<uint32(bD){aw=c
H=F
ax=au
goto Y
}
G=F
Z:bE=Fn13743(m,l0,G,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
av= *_i32(a,uint32(l0))
bG= *_i32(a,uint32(av)+16)
aw=av
H=G
ax=bG
Y:ay=aw+ax
bH=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
*_u8(a,uint32(ay)+22)=uint8(bH)
bI=int32(*(*uint16)(unsafe.Add(a,_consts[116])))
*_u16(a,uint32(ay)+20)=uint16(bI)
az= *_i32(a,uint32(l0))
*_i32(a,uint32(az)+16)=H
aA=az
aB=H
goto F
X:G=3
goto Z
E:J=1
goto H
e:aG= *_i32(a,uint32(L)+16)
N=aG+f
bS= *_i32(a,uint32(l0)+4)
if uint32(N)<uint32(bS){g=N
aI=L
aJ=aG
goto g
}
O=N
goto f
h:aK=20
base.MemoryCopy(m,aI+aJ+aK,aF+aK,f)
goto i
j:bX=Fn13743(m,l0,d,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aM= *_i32(a,uint32(l0))
bZ= *_i32(a,uint32(aM)+16)
aN=aM
aO=bZ
goto k
l:b3=Fn13743(m,l0,Q,0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aR= *_i32(a,uint32(l0))
b5= *_i32(a,uint32(aR)+16)
aS=b5
aT=aR
goto m
n:aU=20
base.MemoryCopy(m,aS+aT+aU,aQ+aU,P)
goto o
}
func Fn14451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,ap,aq,ar,J,i,aa,as,ab,ac,e,j,h,K,L,s int32
var o,ad,N,t,ae,O,u,af,P,v,ag,Q,R,w,S,at int32
var au,av,aw,ax,ay,x,az,y,p,aA,aB,aC,aD,aE,aF,T int32
var aG,z,aH,aI,aJ,aK,aL,aM,U,aN,A,aO,aP,aQ,aR,aS int32
var aT,V,aU,B,aV,aW,aX,aY,aZ,a0,W,a1,C,a2,a3,a4 int32
var a5,a6,a7,X,a8,d,f,g,D,ah,E,a9,Y,ba,ai,q int32
var F,aj,bb,bc,G,ak,al,am,H,I,an,ao,k,l,n,bd int32
var be,bf,b,c,Z int32
_=as
r=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto j
}
ar=m.G0
J=ar-16
m.G0=J
if l1== -1{goto k
}
i=1
if uint32(l1)<128{goto l
}
if l1&224==192{goto m
}
if l1&240==224{goto n
}
if l1&248==240{goto o
}
if l1&252==248{goto p
}
aa=1
as=base.B2i32(l1&254==252)
if l1&254==252{goto q
}
ab=l1
r:if l1&254==252{goto s
}
ac=1
t:e=ab
j=aa
h=ac
e:if l2!=0{goto u
}
K=J+15
v:if l2!=0{goto w
}
if l3==0{goto x
}
if uint32(h)<2{goto y
}
at= *_i32(a,uint32(l3))
au= *_i32(a,uint32(l3)+12)
av=m.T0[au].(func(*base.Module,int32)int32)(m,at)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
if av!=0{d=e
goto b
}
ax= *_i32(a,uint32(l3))
ay= *_i32(a,uint32(l3)+4)
x=m.T0[ay].(func(*base.Module,int32)int32)(m,ax)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
*_u8(a,uint32(K))=uint8(x)
if x&192!=128{goto z
}
y=x&63|e<<6
p=h-2
if p==0{d=y
goto b
}
aA= *_i32(a,uint32(l3))
aB= *_i32(a,uint32(l3)+12)
aC=m.T0[aB].(func(*base.Module,int32)int32)(m,aA)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
if aC!=0{d=y
goto b
}
aE= *_i32(a,uint32(l3))
aF= *_i32(a,uint32(l3)+4)
T=m.T0[aF].(func(*base.Module,int32)int32)(m,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
if T&192!=128{goto A
}
z=T&63|y<<6
if p==1{d=z
goto b
}
aH= *_i32(a,uint32(l3))
aI= *_i32(a,uint32(l3)+12)
aJ=m.T0[aI].(func(*base.Module,int32)int32)(m,aH)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
if aJ!=0{d=z
goto b
}
aL= *_i32(a,uint32(l3))
aM= *_i32(a,uint32(l3)+4)
U=m.T0[aM].(func(*base.Module,int32)int32)(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto c
}
if U&192!=128{goto B
}
A=U&63|z<<6
if p==2{d=A
goto b
}
aO= *_i32(a,uint32(l3))
aP= *_i32(a,uint32(l3)+12)
aQ=m.T0[aP].(func(*base.Module,int32)int32)(m,aO)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
if aQ!=0{d=A
goto b
}
aS= *_i32(a,uint32(l3))
aT= *_i32(a,uint32(l3)+4)
V=m.T0[aT].(func(*base.Module,int32)int32)(m,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
if V&192!=128{goto C
}
B=V&63|A<<6
if p==3{d=B
goto b
}
aV= *_i32(a,uint32(l3))
aW= *_i32(a,uint32(l3)+12)
aX=m.T0[aW].(func(*base.Module,int32)int32)(m,aV)
a=m.M
aY=m.ExcPending
if aY!=0{goto c
}
if aX!=0{d=B
goto b
}
aZ= *_i32(a,uint32(l3))
a0= *_i32(a,uint32(l3)+4)
W=m.T0[a0].(func(*base.Module,int32)int32)(m,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
if W&192!=128{goto D
}
C=W&63|B<<6
if p==4{d=C
goto b
}
a2= *_i32(a,uint32(l3))
a3= *_i32(a,uint32(l3)+12)
a4=m.T0[a3].(func(*base.Module,int32)int32)(m,a2)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
if a4!=0{d=C
goto b
}
a6= *_i32(a,uint32(l3))
a7= *_i32(a,uint32(l3)+4)
X=m.T0[a7].(func(*base.Module,int32)int32)(m,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto c
}
if X&192!=128{goto E
}
d=X&63|C<<6
b:f=d
g=h
D=j
f:if D!=0{b=f
c=g
goto a
}
if 1114111<uint32(f){b=f
c=g
goto a
}
if f&-2==65534{b=f
c=g
goto a
}
ah=g<<2
E= *_i32(a,uint32(ah)+uint32(_consts[117]))
a9= *_i32(a,uint32(E*20)+uint32(_consts[118]))
if uint32(f)<uint32(a9){b=f
c=g
goto a
}
Y= *_i32(a,uint32(ah)+uint32(_consts[119]))
ba= *_i32(a,uint32(Y*20)+uint32(_consts[120]))
if uint32(ba)<uint32(f){b=f
c=g
goto a
}
if E<Y{goto F
}
ao= -1
G: *_i32(a,uint32(l4))=g
*_i32(a,uint32(l0))=f
Z=ao
i:m.G0=J+16
return Z
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(l0))= -1
*_i32(a,uint32(l4))=1
Z=0
goto i
a: *_i32(a,uint32(l4))=c
*_i32(a,uint32(l0))=b
Z= -1
goto i
d:if k== -1{b=l
c=n
goto a
}
bd= *_i32(a,uint32(l3))
be= *_i32(a,uint32(l3)+8)
m.T0[be].(func(*base.Module,int32,int32))(m,bd,k&255)
a=m.M
bf=m.ExcPending
if bf!=0{goto c
}
b=l
c=n
goto a
l:f=l1
g=i
D=r
goto f
m:e=l1&31
j=r
h=2
goto e
n:e=l1&15
j=r
h=3
goto e
o:e=l1&7
j=r
h=4
goto e
p:e=l1&3
j=1
h=5
goto e
q:ab=l1&aa
goto r
s:ac=6
goto t
u:K=l2
goto v
w:if uint32(h)<2{f=e
g=i
D=j
goto f
}
L=int32(*_u8(a,uint32(K)))
if L==0{b=e
c=i
goto a
}
if L&192!=128{b=e
c=i
goto a
}
s=L&63|e<<6
o=h-2
if o==0{d=s
goto b
}
ad=2
N=int32(*_u8(a,uint32(l2)+1))
if N==0{b=s
c=ad
goto a
}
if N&192!=128{b=s
c=ad
goto a
}
t=N&63|s<<6
if o==1{d=t
goto b
}
ae=3
O=int32(*_u8(a,uint32(l2)+2))
if O==0{b=t
c=ae
goto a
}
if O&192!=128{b=t
c=ae
goto a
}
u=O&63|t<<6
if o==2{d=u
goto b
}
af=4
P=int32(*_u8(a,uint32(l2)+3))
if P==0{b=u
c=af
goto a
}
if P&192!=128{b=u
c=af
goto a
}
v=P&63|u<<6
if o==3{d=v
goto b
}
ag=5
Q=int32(*_u8(a,uint32(l2)+4))
if Q==0{b=v
c=ag
goto a
}
if Q&192!=128{b=v
c=ag
goto a
}
R=6
w=Q&63|v<<(uint(R)%32)
if o==4{d=w
goto b
}
S=int32(*_u8(a,uint32(l2)+5))
if S==0{b=w
c=R
goto a
}
if S&192!=128{b=w
c=R
goto a
}
d=S&63|w<<6
goto b
x:b=e
c=i
goto a
y:f=e
g=i
D=j
goto f
c:return 0
z:k=x
l=e
n=i
goto d
A:k=T
l=y
n=2
goto d
B:k=U
l=z
n=3
goto d
C:k=V
l=A
n=4
goto d
D:k=W
l=B
n=5
goto d
E:k=X
l=C
n=6
goto d
F:ai=l1&255
q=1
F=E*20+23816429
aj=Y-E
H:bb=int32(*_u8(a,uint32(F-1)))
if uint32(bb)<=uint32(ai){goto I
}
al=1
if(q|base.B2i32(g==al))&al==0{goto g
}
H=q
I=0-q&1
h:an=aj-1
if an!=0{q=H
F=F+20
aj=an
goto H
}
ao=I
goto G
g:am=0
H=am
I=am
goto h
I:bc=int32(*_u8(a,uint32(F)))
G=base.B2i32(uint32(bc)<uint32(ai))&q
ak=0-G
if G!=0{H=G
I=ak
goto h
}
if g==1{H=G
I=ak
goto h
}
goto g
goto g
}
func Fn15261(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,aE,d,aF,aG,i,aH,R,s,aI,aJ,S,aK,aL,aM,aN int32
var T,aO,aP,t,j,u,aQ,aR,aS,U,v,aT,aU,aV,aW,aX int32
var V,w,e,c,W,X,F,Y,k,Z,l,aa,x,ab,aY,ac int32
var aZ,y,z,a0,ad,A,ae,af,G,a1,ag,ah,a2,a3,a4,ai int32
var H,a5,a6,a7,a8,aj,a9,g,I,ba,f,bb,ak,J,bc,B int32
var K,bd,L,al,be,am,an,bf,ao,ap,N,aq,bg,ar,bh,n int32
var as,bi,at,bj,bk,bl,C,au,av,bm,aw,ax,O,ay,bn,D int32
var o,az,bo,h,p,P,bp,E,Q,bq,br,aA,bs,bt,aB,bu int32
var bv,q,aC,bw,bx,aD,by,bz,b int32
var bA int64
_=a0
r=0
aE=m.G0
d=aE-32
m.G0=d
if l1==r{goto f
}
aF= *_i32(a,uint32(l1)+4)
aG= *_i32(a,uint32(l0)+312)
if aF!=aG{goto f
}
b=r
a:m.G0=d+32
return b
f:i= *_i32(a,uint32(l0)+332)
aH= *_i32(a,uint32(l0)+328)
if i<=aH{goto m
}
n:if l1!=0{goto o
}
p:j= *_i32(a,uint32(l0)+484)
u= *_i32(a,uint32(j)+20)
if u==2147483647{goto c
}
aQ= *_i32(a,uint32(j))
aR= *_i32(a,uint32(aQ+u*20)+12)
aS= *_i32(a,uint32(j)+16)
if aR==aS{goto q
}
aU=int32(*_u8(a,uint32(l0)+361))
if aU&32==0{goto c
}
aV= *_i32(a,uint32(l2)+4)
aW= *_i32(a,uint32(l0)+336)
aX= *_i32(a,uint32(aW+u<<3)+4)
if aV!=aX{goto c
}
b=0
goto a
g:Fn15273(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
b= -1
goto a
d:Fn15273(m,l0)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
goto g
m:if i<=0{goto r
}
if 89478485<uint32(i){goto d
}
R=1
s=int32(uint32(i+R)>>(uint(R)%32))+i
s:aI= *_i32(a,uint32(l0)+336)
aJ= *(*int32)(unsafe.Add(a,_consts[121]))
S=m.T0[aJ].(func(*base.Module,int32,int32)int32)(m,aI,s<<3)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if S==0{goto d
}
*_i32(a,uint32(l0)+336)=S
aL= *_i32(a,uint32(l0)+484)
aM= *_i32(a,uint32(aL))
aN= *(*int32)(unsafe.Add(a,_consts[121]))
T=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,aM,s*20)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if T==0{goto d
}
*_i32(a,uint32(l0)+332)=s
aP= *_i32(a,uint32(l0)+484)
*_i32(a,uint32(aP))=T
goto n
r:s=16
goto s
b:return 0
e:bp= *_i32(a,uint32(l0)+336)
E=bp+h<<3
if l1==0{goto t
}
bs= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(E))=bs
bt= *_i32(a,uint32(p))
aB=bt+h*20
*_i32(a,uint32(aB))=0
bu= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(E)+4)=bu
bv= *_i32(a,uint32(l1))
q=aB
aC=bv
u: *_i32(a,uint32(q)+4)=aC
*_i32(a,uint32(q)+16)=P
bw= *_i32(a,uint32(l2))
*_i32(a,uint32(q)+8)=bw
bx= *_i32(a,uint32(p)+16)
*_i32(a,uint32(q)+12)=bx
aD=1
*_i32(a,uint32(l0)+328)=h+aD
b=aD
goto a
v:w= *_i32(a,uint32(l1))
e= *_i32(a,uint32(l0)+484)
c= *_i32(a,uint32(e)+4)
if c==0{goto h
}
W= *_i32(a,uint32(e)+12)
X=w&(c-1)
F=W+X<<3
Y= *_i32(a,uint32(F))
if Y!=0{goto w
}
af=F
G=r
x:a1= *_i32(a,uint32(e)+8)
ag=1
if uint32(int32(uint32(c)>>(uint(ag)%32)))<uint32(a1+ag){goto y
}
if G!=0{goto z
}
ah=af
A:D=ah
o=e
i: *_i32(a,uint32(D))=w
az= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(D)+4)=az
bo= *_i32(a,uint32(o)+8)
*_i32(a,uint32(o)+8)=bo+1
h=az
p=o
P=2147483647
goto e
o:t= *_i32(a,uint32(l1)+4)
if t!=0{goto v
}
goto p
c:V= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(j)+20)=V
h=V
p=j
P=u
goto e
q:if l3!=0{goto B
}
U=8565601
*_i32(a,uint32(d))=U
v=0
Fn15275(m,l0,1,42,3,U,v,v,v,9766422,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
b=v
goto a
B:b=0
goto a
h:if c!=0{goto C
}
g=16
D:I=g<<3
ba= *(*int32)(unsafe.Add(a,_consts[108]))
f=m.T0[ba].(func(*base.Module,int32)int32)(m,I)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
if f==0{goto g
}
if I!=0{goto E
}
F:ak=g-1
J= *_i32(a,uint32(l0)+484)
bc= *_i32(a,uint32(J)+4)
if bc!=0{goto G
}
at=J
H:bj= *_i32(a,uint32(at)+12)
bk= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bk].(func(*base.Module,int32))(m,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
C= *_i32(a,uint32(l0)+484)
*_i32(a,uint32(C)+12)=f
*_i32(a,uint32(C)+4)=g
au=w&ak
av=f+au<<3
bm= *_i32(a,uint32(av))
if bm==0{D=av
o=C
goto i
}
aw=au
I:ax=aw+1
if ax!=g{goto J
}
O=0
K:ay=f+O<<3
bn= *_i32(a,uint32(ay))
if bn!=0{aw=O
goto I
}
D=ay
o=C
goto i
y:if 0<=c{goto h
}
Fn15273(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
b= -1
goto a
L:a2= *_i32(a,uint32(e))
a3= *_i32(a,uint32(a2+x*20)+12)
a4= *_i32(a,uint32(e)+16)
if a3==a4{goto M
}
a6=int32(*_u8(a,uint32(l0)+361))
if a6&32==0{goto j
}
a7= *_i32(a,uint32(l2)+4)
a8= *_i32(a,uint32(ac+4))
if a7!=a8{goto j
}
b=0
goto a
w:k=F
Z=X
l=r
aa=Y
N:x= *_i32(a,uint32(k)+4)
if x==2147483647{goto O
}
if aa!=w{y=l
goto k
}
aY= *_i32(a,uint32(l0)+336)
ac=aY+x<<3
aZ= *_i32(a,uint32(ac))
if aZ==t{goto L
}
y=l
k:z=Z+1
a0=base.B2i32(z==c)
if z==c{goto P
}
ad=z
Q:if z==c{goto R
}
A=k+8
S:ae= *_i32(a,uint32(A))
if ae!=0{k=A
Z=ad
l=y
aa=ae
goto N
}
af=A
G=y
goto x
O:if l!=0{goto T
}
ab=k
U:y=ab
goto k
T:ab=l
goto U
P:ad=0
goto Q
R:A=W
goto S
z:ah=G
goto A
M:if l3!=0{goto V
}
*_i32(a,uint32(d)+20)=t
ai=8565601
*_i32(a,uint32(d)+16)=ai
H=0
Fn15275(m,l0,1,42,3,ai,t,H,H,9766365,d+16)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
b=H
goto a
V:b=0
goto a
j:aj= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(k)+4)=aj
h=aj
p=e
P=x
goto e
C:g=c<<1
goto D
E:base.MemoryFill(m,f,int32(0),I)
goto F
G:B=J
K=0
W:bd= *_i32(a,uint32(B)+12)
L=bd+K<<3
al= *_i32(a,uint32(L))
if al==0{n=B
goto l
}
be= *_i32(a,uint32(L)+4)
if be==2147483647{n=B
goto l
}
am=al&ak
an=f+am<<3
bf= *_i32(a,uint32(an))
if bf!=0{goto X
}
ar=an
Y:bA= *_i64(a,uint32(L))
*_i64(a,uint32(ar))=bA
bh= *_i32(a,uint32(l0)+484)
n=bh
l:as=K+1
bi= *_i32(a,uint32(n)+4)
if uint32(as)<uint32(bi){B=n
K=as
goto W
}
at=n
goto H
X:ao=am
Z:ap=ao+1
if ap!=g{goto aa
}
N=0
ab:aq=f+N<<3
bg= *_i32(a,uint32(aq))
if bg!=0{ao=N
goto Z
}
ar=aq
goto Y
aa:N=ap
goto ab
J:O=ax
goto K
t:Q=0
*_i32(a,uint32(E))=Q
bq= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(E)+4)=bq
br= *_i32(a,uint32(p))
aA=br+h*20
*_i32(a,uint32(aA))=Q
q=aA
aC=Q
goto u
}
func Fn15961(m*base.Module,l0 int32){a:=m.M
var aw,u,ax,e,v,ay,w,i,x,az,aA,y,aB,z,j,A int32
var aC,B,aD,aE,aF,aG,aH,C,aI,aJ,D,aK,aL,E,aM,F int32
var k,G,aN,H,I,aO,aP,aQ,J,aR,aS,K,aT,aU,L,f int32
var N,O,aV,aW,P,aX,aY,aZ,Q,R,l,S,a0,b,a1,T int32
var a2,a3,U,a4,a5,a6,V,a7,a8,W,a9,X,ba,bb,bc,Y int32
var n,Z,bd,aa,be,ab,bf,o,ac,bg,bh,bi,bj,bk,bl,ad int32
var bm,bn,ae,p,af,c,ag,ah,ai,aj,q,ak,al,bo,am,bp int32
var bq,br,r,an,bs,ao,bt,bu,g,bv,bw,ap,s,aq,ar,bx int32
var as,by,bz,bA,bB,bC,at,t,bD,h,au,bE,bF,bG,bH,av int32
var bI,bJ,bK int32
var d int64
aw= *_i32(a,uint32(l0)+92)
if aw==0{goto c
}
u= *_i32(a,uint32(l0)+20)
if u==0{goto c
}
Fn15880(m,u)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
c:e=0
*_i32(a,uint32(l0)+84)=e
*_i32(a,uint32(l0)+152)=e
*_i32(a,uint32(l0)+184)=e
*_i32(a,uint32(l0)+160)=e
*_i32(a,uint32(l0)+24)=e
v= *_i32(a,uint32(l0)+72)
if v!=0{goto h
}
i:w= *_i32(a,uint32(l0)+112)
if w!=0{goto j
}
k:y= *_i32(a,uint32(l0)+128)
if y!=0{goto l
}
m:E= *_i32(a,uint32(l0)+140)
if E!=0{goto n
}
o:L= *_i32(a,uint32(l0)+116)
if L!=0{goto p
}
q:Q= *_i32(a,uint32(l0)+168)
if Q!=0{goto r
}
s:bb= *_i32(a,uint32(l0)+100)
if bb==0{goto b
}
bc= *_i32(a,uint32(l0)+104)
if bc<=0{goto b
}
Y=0
n=Y
Z=Y
t:bd= *_i32(a,uint32(l0)+100)
aa= *_i32(a,uint32(bd+n))
if aa==0{goto b
}
Fn15888(m,l0,aa)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ab=Z+1
bf= *_i32(a,uint32(l0)+104)
if ab<bf{n=n+4
Z=ab
goto t
}
b:o= *_i32(a,uint32(l0)+180)
ac= *_i32(a,uint32(o))
if ac!=0{goto u
}
v: *_i64(a,uint32(o)+4)=0
bi= *_i32(a,uint32(l0)+156)
Fn15097(m,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn15095(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(l0)+156)=bk
ad= *_i32(a,uint32(l0)+48)
if ad!=0{goto w
}
x:ae= *_i32(a,uint32(l0)+124)
if ae!=0{goto y
}
z:return
a:return
h:Fn16058(m,v)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l0)+72)=0
goto i
j:i=w
A:x= *_i32(a,uint32(i))
az= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[az].(func(*base.Module,int32))(m,i)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if x!=0{i=x
goto A
}
*_i32(a,uint32(l0)+112)=0
goto k
l:aB= *_i32(a,uint32(l0)+132)
if 0<aB{goto B
}
D=y
C:aK= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[aK].(func(*base.Module,int32))(m,D)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
*_i64(a,uint32(l0)+128)=0
goto m
B:z=0
j=z
A=z
D:aC= *_i32(a,uint32(l0)+128)
B= *_i32(a,uint32(aC+j))
aD= *_i32(a,uint32(B)+4)
aE= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[aE].(func(*base.Module,int32))(m,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[aG].(func(*base.Module,int32))(m,B)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
C=A+1
aI= *_i32(a,uint32(l0)+132)
if C<aI{j=j+4
A=C
goto D
}
aJ= *_i32(a,uint32(l0)+128)
D=aJ
goto C
n:aM= *_i32(a,uint32(l0)+144)
if 0<aM{goto E
}
K=E
F:aT= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[aT].(func(*base.Module,int32))(m,K)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l0)+148)=0
*_i64(a,uint32(l0)+140)=0
goto o
E:F=0
k=F
G=F
G:aN= *_i32(a,uint32(l0)+140)
H= *_i32(a,uint32(aN+k))
I= *_i32(a,uint32(H)+4)
if I!=0{goto H
}
I:aP= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[aP].(func(*base.Module,int32))(m,H)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
J=G+1
aR= *_i32(a,uint32(l0)+144)
if J<aR{k=k+4
G=J
goto G
}
aS= *_i32(a,uint32(l0)+140)
K=aS
goto F
H:Fn16058(m,I)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto I
p:f=L
J:N= *_i32(a,uint32(f)+4)
O= *_i32(a,uint32(f)+12)
if O!=0{goto K
}
L:P= *_i32(a,uint32(f)+32)
if P!=0{goto M
}
N:aY= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[aY].(func(*base.Module,int32))(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if N!=0{f=N
goto J
}
*_i32(a,uint32(l0)+116)=0
goto q
K:aV= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[aV].(func(*base.Module,int32))(m,O)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto L
M:Fn15687(m,P)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto N
r:if 0<Q{goto O
}
P: *_i32(a,uint32(l0)+168)=0
goto s
O:R=0
l=R
S=R
Q:a0= *_i32(a,uint32(l0)+164)
b= *_i32(a,uint32(a0+l))
a1=int32(*_u8(a,uint32(b)+32))
if a1&1==0{goto d
}
T= *_i32(a,uint32(b)+12)
if T!=0{goto R
}
S:U= *_i32(a,uint32(b)+16)
if U==0{goto d
}
a4= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[a4].(func(*base.Module,int32))(m,U)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d:a6=int32(*_u8(a,uint32(b)+32))
if a6&2==0{goto e
}
V= *_i32(a,uint32(b)+20)
if V==0{goto e
}
a7= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[a7].(func(*base.Module,int32))(m,V)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
e:W= *_i32(a,uint32(b)+24)
if W!=0{goto T
}
U: *_i32(a,uint32(b)+56)=0
d=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
X=S+1
ba= *_i32(a,uint32(l0)+168)
if X<ba{l=l+4
S=X
goto Q
}
goto P
R:a2= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[a2].(func(*base.Module,int32))(m,T)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto S
T:Fn16058(m,W)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto U
u:bg= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bg].(func(*base.Module,int32))(m,ac)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(o))=0
goto v
w:bm= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bm].(func(*base.Module,int32))(m,ad)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l0)+48)=0
goto x
y:p=ae
V:af= *_i32(a,uint32(p)+12)
c=p
W:ag= *_i32(a,uint32(c)+8)
ah= *_i32(a,uint32(c)+24)
if ah!=0{goto X
}
Y:g= *_i32(a,uint32(c)+32)
if g!=0{goto Z
}
aa:av= *_i32(a,uint32(c)+36)
if av!=0{goto ab
}
f:bJ= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bJ].(func(*base.Module,int32))(m,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if ag!=0{c=ag
goto W
}
if af!=0{p=af
goto V
}
*_i32(a,uint32(l0)+124)=0
goto z
X:ai= *_i32(a,uint32(c)+28)
if 0<ai{goto ac
}
ao=ah
ad:bt= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bt].(func(*base.Module,int32))(m,ao)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto Y
ac:aj=0
q=aj
ak=aj
al=ai
ae:bo= *_i32(a,uint32(c)+24)
am= *_i32(a,uint32(bo+q))
if am!=0{goto af
}
r=al
ag:an=ak+1
if an<r{q=q+4
ak=an
al=r
goto ae
}
bs= *_i32(a,uint32(c)+24)
ao=bs
goto ad
af:bp= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bp].(func(*base.Module,int32))(m,am)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(c)+28)
r=br
goto ag
Z:bv= *_i32(a,uint32(c)+20)
if bv!=24{h=g
goto g
}
bw= *_i32(a,uint32(g)+4)
if bw<=0{h=g
goto g
}
ap=0
s=ap
aq=g
ar=ap
ah:bx= *_i32(a,uint32(aq))
as= *_i32(a,uint32(bx+s))
by= *_i32(a,uint32(as)+4)
bz= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bz].(func(*base.Module,int32))(m,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bB].(func(*base.Module,int32))(m,as)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
at=ar+1
t= *_i32(a,uint32(c)+32)
bD= *_i32(a,uint32(t)+4)
if at<bD{s=s+4
aq=t
ar=at
goto ah
}
h=t
g:au= *_i32(a,uint32(h))
if au!=0{goto ai
}
aj:bG= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bG].(func(*base.Module,int32))(m,h)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto aa
ai:bE= *(*int32)(unsafe.Add(a,_consts[122]))
m.T0[bE].(func(*base.Module,int32))(m,au)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto aj
ab:Fn15165(m,av,10421)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto f
goto f
}
func Fn16420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,aa,b,C,ab,D,ac,l,ad,ae,E,af,q,ag,ah,F int32
var ai,u,n,G,H,I,aj,v,ak,al,am,an,ao,J,ap,w int32
var x,K,k,aq,ar,as,at,au,av,aw,ax,ay,y,az,aA,r int32
var s,L,aB,aC,c,aD,aE,aF,aG,d,aH,aI,aJ,N,aK,aL int32
var aM,aN,aO,aP,O,aQ,aR,aS,aT,aU,t,z,aV,aW,aX,A int32
var aY,aZ,a0,o,a1,a2,P,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,Q,i,bd,R,S,be,bf,e,bg,bh,B,bi,bj,bk,bl int32
var T,bm,bn,bo,U,V,p,bp,W,bq,br,bs,bt,bu,bv,X int32
var Y,bw,bx,f,g,by,bz int32
var h,Z,bA,bB,bC int64
_,_,_,_,_=aM,aR,bd,bs,bw
j=0
aa=m.G0
b=aa-208
m.G0=b
*_i32(a,uint32(b)+72)=j
C= *_i32(a,uint32(l0)+4)
ab=Fn16340(m,l0)
a=m.M
D=ab&255
if uint32(D)<=14{goto g
}
l=j
h:if l==0{goto i
}
q= *_i32(a,uint32(l0)+2312)
if q==0{goto j
}
u= *_i32(a,uint32(l0)+60)
n= *_i32(a,uint32(l0)+2316)
if l1==0{goto k
}
I= -8
if u!=0{goto l
}
aj= *_i32(a,uint32(l0)+2500)
if aj!=0{w=n
x=I
goto d
}
v=0
ak= *_i32(a,uint32(C))
al=Fn19282(m,ak,l2,8,v)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<al{f=v
g=1
goto c
}
Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9127954,1062,8772985)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
J=0
Fn16899(m,l0,80,424,J,J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f=v
g=0
c:Fn18829(m,0,9127954,1107)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17985(m,f)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
m.G0=b+208
return g
g:ac= *_i32(a,uint32(C+D<<2)+840)
l=ac
goto h
i:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9127954,1038,8772985)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
E=0
Fn16899(m,l0,80,424,E,E)
a=m.M
af=m.ExcPending
if af==0{f=j
g=j
goto c
}
a:return 0
j:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9127954,1042,8772985)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
F=0
Fn16899(m,l0,80,424,F,F)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=j
g=j
goto c
d:K=w+q+x
*_i64(a,uint32(K))=0
k=Fn17984(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if k==0{goto e
}
ar=Fn17991(m,k,l)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar<=0{goto e
}
at=Fn17992(m,k,q,n)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{goto e
}
av=Fn17994(m,k,b,b+72)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if 0<av{goto m
}
e:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9127954,1078,8772985)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
y=0
Fn16899(m,l0,80,786691,y,y)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f=k
g=y
goto c
k:G=n-l3
if u!=0{goto n
}
H=G-4
o:w=H
x=30
goto d
n:H=G
goto o
l:w=n
x=I
goto d
m:Fn17985(m,k)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
r= *_i32(a,uint32(b)+72)
h=0
*_i64(a,uint32(b)+80)=h
*_i64(a,uint32(b)+88)=h
*_i64(a,uint32(b)+96)=h
*_i64(a,uint32(b)+104)=h
*_i64(a,uint32(b)+112)=h
*_i64(a,uint32(b)+120)=h
*_i64(a,uint32(b)+128)=h
*_i64(a,uint32(b)+136)=h
*_i32(a,uint32(b)+76)=0
s=961
L= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(L))
aC= *_i32(a,uint32(L)+672)
c=Fn18620(m,aB,9286569,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if c==0{e=s
goto b
}
aE=Fn18398(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=1{e=s
goto b
}
aG=m.G0
d=aG-80
m.G0=d
*_i32(a,uint32(d)+76)=1
if c!=0{goto p
}
q:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9134002,907,8969452)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
N=0
Fn17930(m,6,147,N,N)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
A= -2
f:m.G0=d+80
if A!=1{e=s
goto b
}
aY= *_i32(a,uint32(c)+24)
aZ=Fn18639(m,c,l,base.B2i32(aY==0),2048,4099)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=1{e=s
goto b
}
o=977
a1= *_i32(a,uint32(c)+24)
a2= *_i32(a,uint32(l0)+60)
if a2!=0{goto r
}
P=2540
s:a3=Fn18640(m,c,base.B2i32(a1==0),8418371,2048,4101,l0+P,32)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=1{e=o
goto b
}
a5= *_i32(a,uint32(c)+24)
a6=Fn18640(m,c,base.B2i32(a5==0),8498039,2048,4100,b+80,r)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=1{e=o
goto b
}
a8=Fn18400(m,c,0,b+76)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=1{e=o
goto b
}
ba= *_i32(a,uint32(b)+76)
if r!=ba{e=o
goto b
}
bb=Fn18400(m,c,b+144,b+76)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=1{e=o
goto b
}
Q=988
if uint32(r)<8{e=Q
goto b
}
i=1
bd=base.B2i32(l1==i)
if l1==i{goto t
}
R=24116288
u:if l1==i{goto v
}
S=23
w:be=Fn16643(m,l0,l,b+144,R,S,b,r,l2,8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto x
}
e=Q
b:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9127954,e,8694354)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
B=0
Fn16899(m,l0,80,786691,B,B)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn18622(m,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9127954,1088,8772985)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
T=0
Fn16899(m,l0,80,786691,T,T)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
f=B
g=0
goto c
x:Fn18622(m,c)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(l0)+60)
if bo!=0{goto y
}
U=l0+2504
z:if l1==1{goto A
}
V=l2
B:bC= *_i64(a,uint32(V))
*_i64(a,uint32(K))=bC
p=0
bp= *_i32(a,uint32(l0)+60)
if bp==p{f=p
g=i
goto c
}
W= *_i32(a,uint32(l0)+1856)
if W!=0{goto C
}
bq= *_i32(a,uint32(l0)+2320)
br= *_i32(a,uint32(l0)+2324)
bs=Fn16418(m,l0,bq,br)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(l0)+60)
if bu==0{f=p
g=i
goto c
}
bv= *_i32(a,uint32(l0)+1856)
X=bv
D:if X!=2{f=p
g=i
goto c
}
if u!=0{goto E
}
Y=l3+4
F:bw=Fn16418(m,l0,q,n-Y)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
f=p
g=i
goto c
G:aL= *_i32(a,uint32(c)+24)
if aL==0{goto H
}
t=d+32
*_i64(a,uint32(t)+12)= -4294967292
*_i32(a,uint32(t)+8)=d+76
*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=8972887
z=d+12
*_i32(a,uint32(z)+16)=0
Z=0
*_i64(a,uint32(z)+8)=Z
*_i64(a,uint32(z))=Z
aV= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+68)=aV
bA= *_i64(a,uint32(d)+20)
*_i64(a,uint32(d)+60)=bA
bB= *_i64(a,uint32(d)+12)
*_i64(a,uint32(d)+52)=bB
aW=Fn18629(m,c,d+32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
A=aW
goto f
p:aH=int32(*_u8(a,uint32(c)+1))
if aH&8!=0{goto G
}
goto q
H:aM=Fn17932(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9134002,1183,9143746)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
O=0
Fn17930(m,6,147,O,O)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn17933(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn18635(m,c,-1,2048,4103,1,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
A=aT
goto f
r:P=260
goto s
t:R=24116256
goto u
v:S=27
goto w
y:U=l2
goto z
A:V=U
goto B
C:X=W
goto D
E:Y=l3
goto F
}
func Fn16436(m*base.Module,l0 int32){a:=m.M
var r,s,t,u,v,w,h,x,y,z,A,B,C,D,E,F int32
var G,H,I,J,f,K,L,N,O,P,Q,R,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,g,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var aR,i,aS,aT,aU,j,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4 int32
var a5,a6,a7,a8,a9,k,ba,bb,d,l,c,bc,n,bd,be,bf int32
var bg,o,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,b,bt int32
var bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,bR,e,p,bS,bT,q,bU,bV int32
_,_,_,_=B,E,G,ab
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
m.G0=t-32
if l0==0{goto b
}
u= *_i32(a,uint32(l0))
if u!=0{goto b
}
v= *_i32(a,uint32(l0)+48)
if v!=0{goto f
}
g:G=Fn16664(m,l0+2708)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+956)
Fn19936(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f= *_i32(a,uint32(l0)+964)
if f!=0{goto h
}
i:Fn19451(m,f,10592)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l0)+964)=0
L= *_i32(a,uint32(l0)+968)
Fn19522(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+968)=0
O= *_i32(a,uint32(l0)+976)
Fn20024(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i64(a,uint32(l0)+984)= -1
*_i64(a,uint32(l0)+972)=0
Q= *_i32(a,uint32(l0)+172)
Fn17401(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+1000)
Fn19439(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+1004)
Fn19439(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+1008)
Fn19439(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+996)
Fn19439(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+1896)
if aa!=0{goto j
}
k:af= *_i32(a,uint32(l0)+1900)
Fn16556(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0)+1904)
Fn18829(m,ah,9133944,1525)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+1784)
Fn16358(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+uint32(_consts[123]))
Fn18829(m,al,9133944,1528)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+2092)
Fn18829(m,an,9133944,1531)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+2596)
Fn16427(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+2144)
Fn18829(m,ar,9133944,1533)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l0)+2152)
Fn18829(m,at,9133944,1534)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0)+2160)
Fn18829(m,av,9133944,1535)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l0)+2176)
Fn18829(m,ax,9133944,1536)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l0)+2184)
Fn18829(m,az,9133944,1537)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0)+2168)
Fn18829(m,aB,9133944,1538)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+2116)
Fn19451(m,aD,10593)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0)+2120)
Fn18829(m,aF,9133944,1542)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i64(a,uint32(l0)+2120)=0
aH= *_i32(a,uint32(l0)+2112)
Fn19451(m,aH,10594)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g= *_i32(a,uint32(l0)+2128)
if g!=0{goto l
}
m:Fn19451(m,g,10557)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l0)+2128)=0
aK= *_i32(a,uint32(l0)+2588)
Fn17623(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+2100)
Fn18829(m,aM,9133944,1552)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+2208)
Fn18829(m,aO,9133944,1554)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+2240)
Fn18829(m,aQ,9133944,1555)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
i= *_i32(a,uint32(l0)+2572)
if i!=0{goto n
}
j=0
o:Fn18829(m,j,9133944,1558)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(l0)+2624)
Fn18829(m,aW,9133944,1559)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l0)+2636)
Fn17985(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+1996)
Fn19451(m,a0,10555)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0)+2000)
Fn19451(m,a2,10555)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(l0)+uint32(_consts[124]))
Fn18829(m,a4,9133944,1565)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l0)+uint32(_consts[125]))
Fn18829(m,a6,9133944,1566)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l0)+1988)
Fn19522(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
k= *_i32(a,uint32(l0)+12)
if k!=0{goto p
}
q:d= *_i32(a,uint32(l0)+uint32(_consts[126]))
if d!=0{goto r
}
s:bj= *_i32(a,uint32(l0)+2216)
Fn18829(m,bj,9133944,1576)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *_i32(a,uint32(l0)+2600)
Fn19439(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l0)+44)
Fn17223(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
bp= *_i32(a,uint32(l0)+40)
Fn17223(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
br= *_i32(a,uint32(l0)+744)
Fn18829(m,br,9133944,1593)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
b=l0+2284
if b!=0{goto t
}
b:bV=m.G0
m.G0=bV+32
return
e:base.Wasm_trap_unreachable()
for{}
f:w= *_i32(a,uint32(l0)+44)
h=Fn17221(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+44)=h
y= *_i32(a,uint32(l0)+2732)
z= *_i32(a,uint32(l0)+2724)
A= *_i32(a,uint32(z)+44)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,y,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+48)
E=Fn17198(m,D)
a=m.M
F=m.ExcPending
if F==0{*_i32(a,uint32(l0)+48)=0
goto g
}
a:return
h: *_i32(a,uint32(f)+24)=10591
goto i
j:ab=Fn16567(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+1896)
Fn16556(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto k
l: *_i32(a,uint32(g)+24)=10595
goto m
n:aS= *_i32(a,uint32(i)+620)
Fn18829(m,aS,9133944,1557)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(l0)+2572)
j=aU
goto o
p:ba= *_i32(a,uint32(k)+36)
m.T0[ba].(func(*base.Module,int32))(m,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto q
r:l= *_i32(a,uint32(d))
if l!=0{goto u
}
v:Fn18829(m,d,9122269,41)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto s
u:c=l
w:bc= *_i32(a,uint32(c)+20)
if bc!=0{goto c
}
n= *_i32(a,uint32(c)+12)
if n==0{goto c
}
bd= *_i32(a,uint32(c))
be= *_i32(a,uint32(c)+4)
bf= *_i32(a,uint32(c)+8)
m.T0[n].(func(*base.Module,int32,int32,int32,int32))(m,d,bd,be,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c:o= *_i32(a,uint32(c)+24)
Fn18829(m,c,9122269,37)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if o!=0{c=o
goto w
}
goto v
t:bt= *_i32(a,uint32(b))
Fn16414(m,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(b)+8)
Fn18829(m,bv,9127954,185)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(b)+12)
Fn18829(m,bx,9127954,186)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(b)+24)
Fn18829(m,bz,9127954,187)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+28)
Fn18829(m,bB,9127954,188)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(b)+36)
Fn18829(m,bD,9127954,189)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(b)+156)
Fn18829(m,bF,9127954,190)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(b)+160)
Fn18829(m,bH,9127954,191)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ= *_i32(a,uint32(b)+168)
Fn18829(m,bJ,9127954,192)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(b)+176)
Fn18829(m,bL,9127954,193)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(b)+184)
Fn18697(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP= *_i32(a,uint32(b)+44)
Fn18829(m,bP,9127954,195)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(b)+252)
if bR!=0{goto x
}
d: *_i32(a,uint32(b)+252)=0
goto b
x:e=l0+2512
p=0
y:bS= *_i32(a,uint32(e))
Fn18570(m,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
*_i32(a,uint32(e))=0
q=p+1
bU= *_i32(a,uint32(b)+252)
if q!=bU{e=e+4
p=q
goto y
}
goto d
goto d
}
func Fn16589(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aT,f,d,l,R,aU,aV,aW,aX,aY,h,aZ,a0,a1,S,a2 int32
var b,T,n,U,a3,V,W,i,a4,a5,a6,o,a7,a8,X,a9 int32
var g,Y,p,Z,ba,aa,ab,j,bb,bc,bd,ac,be,bf,ad,bg int32
var ae,q,af,bh,ag,ah,r,bi,bj,ai,bk,bl,aj,bm,ak,s int32
var al,bn,am,an,k,bo,bp,bq,ao,br,bs,ap,bt,aq,t,ar int32
var bu,as,at,u,bv,bw,bx,by,v,bz,au,w,av,bA,aw,ax int32
var x,bB,bC,ay,bD,bE,y,bF,az,aA,z,aB,bG,aC,aD,A int32
var B,bH,bI,bJ,bK,C,bL,aE,D,aF,bM,aG,aH,E,bN,bO int32
var bP,bQ,F,bR,aI,G,aJ,bS,aK,aL,H,I,bT,bU,bV,bW int32
var J,bX,aM,K,aN,bY,aO,aP,L,bZ,b0,b1,b2,N,b3,b4 int32
var b5,aQ,b6,b7,b8,b9,ca,aR,cb,cc,cd,aS,ce,cf,O,P int32
var e,c,cg,ch,ci,cj,ck,cl,Q int32
_,_=b6,ce
aT=m.G0
f=aT-16
m.G0=f
d= *_i32(a,uint32(l1))
*_i32(a,uint32(f)+8)=0
l= *_i32(a,uint32(d)+984)
R= *_i32(a,uint32(d)+980)
if l==R{goto q
}
S=R
r:a2= *_i32(a,uint32(d)+976)
b=a2+S*40
if l0==0{goto d
}
T= *_i32(a,uint32(l0))
if T==0{goto d
}
n=l0
U=T
s:a3=Fn37990(m,8936385,U)
a=m.M
if a3==0{goto t
}
V=n+20
W= *_i32(a,uint32(V))
if W!=0{n=V
U=W
goto s
}
d:i=0
u:if i!=0{goto v
}
w:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9134275,268,8558466)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
o=0
Fn17930(m,20,524550,o,o)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
O=o
P=b
x:if P==0{Q=O
goto e
}
e=O
c=P
b:cg= *_i32(a,uint32(c))
Fn18829(m,cg,9134275,363)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci= *_i32(a,uint32(c)+4)
Fn18829(m,ci,9134275,364)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck= *_i32(a,uint32(c)+8)
Fn18829(m,ck,9134275,365)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
Q=e
e:m.G0=f+16
return Q
q:if l==0{goto y
}
aW= *_i32(a,uint32(d)+976)
aX=Fn18723(m,aW,l+10,40,9134275,254)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
h=aX
z:if h==0{goto A
}
*_i32(a,uint32(d)+976)=h
aZ= *_i32(a,uint32(d)+984)
base.MemoryFill(m,h+aZ*40,int32(0),int32(400))
a0= *_i32(a,uint32(d)+984)
*_i32(a,uint32(d)+984)=a0+10
a1= *_i32(a,uint32(d)+980)
S=a1
goto r
y:aU=Fn18720(m,10,40,9134275,249)
a=m.M
aV=m.ExcPending
if aV==0{h=aU
goto z
}
a:return 0
A:Q=0
goto e
B:a8= *_i32(a,uint32(i)+8)
X=Fn18840(m,a8,9134275,271)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b))=X
g=0
if X==g{e=g
c=b
goto b
}
if l0==0{goto f
}
Y= *_i32(a,uint32(l0))
if Y==0{goto f
}
p=l0
Z=Y
C:ba=Fn37990(m,8802477,Z)
a=m.M
if ba==0{goto D
}
aa=p+20
ab= *_i32(a,uint32(aa))
if ab!=0{p=aa
Z=ab
goto C
}
f:j=0
E:if j!=0{goto F
}
G:Fn17928(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17929(m,9134275,277,8558466)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ac=0
Fn17930(m,20,524550,ac,ac)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
e=g
c=b
goto b
t:i=n
goto u
v:a4= *_i32(a,uint32(i)+4)
if a4==4{goto B
}
goto w
H:bf= *_i32(a,uint32(j)+8)
ad=Fn18840(m,bf,9134275,280)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(b)+4)=ad
if ad==0{e=g
c=b
goto b
}
if l0==0{goto g
}
ae= *_i32(a,uint32(l0))
if ae==0{goto g
}
q=l0
af=ae
I:bh=Fn37990(m,9021147,af)
a=m.M
if bh==0{goto J
}
ag=q+20
ah= *_i32(a,uint32(ag))
if ah!=0{q=ag
af=ah
goto I
}
g:r=0
K:if r==0{goto h
}
bi=Fn18900(m,r,f+12)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto h
}
ai= *_i32(a,uint32(f)+12)
if uint32(ai)<65536{goto L
}
h:Fn17928(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn17929(m,9134275,286,8558466)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
aj=0
Fn17930(m,20,524550,aj,aj)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e=g
c=b
goto b
D:j=p
goto E
F:bb= *_i32(a,uint32(j)+4)
if bb==4{goto H
}
goto G
L: *_u16(a,uint32(b)+16)=uint16(ai)
if l0==0{goto i
}
ak= *_i32(a,uint32(l0))
if ak==0{goto i
}
s=l0
al=ak
M:bn=Fn37990(m,8860036,al)
a=m.M
if bn==0{goto N
}
am=s+20
an= *_i32(a,uint32(am))
if an!=0{s=am
al=an
goto M
}
i:k=0
O:if k!=0{goto P
}
Q:Fn17928(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17929(m,9134275,293,8558466)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
ao=0
Fn17930(m,20,524550,ao,ao)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
e=g
c=b
goto b
J:r=q
goto K
R:bs= *_i32(a,uint32(k)+8)
ap=Fn18840(m,bs,9134275,296)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i32(a,uint32(b)+8)=ap
if ap==0{e=g
c=b
goto b
}
if l0==0{goto j
}
aq= *_i32(a,uint32(l0))
if aq==0{goto j
}
t=l0
ar=aq
S:bu=Fn37990(m,8541439,ar)
a=m.M
if bu==0{goto T
}
as=t+20
at= *_i32(a,uint32(as))
if at!=0{t=as
ar=at
goto S
}
j:u=0
U:if u!=0{goto V
}
W:Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9134275,302,8558466)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
v=0
Fn17930(m,20,524550,v,v)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
e=v
c=b
goto b
N:k=s
goto O
P:bo= *_i32(a,uint32(k)+4)
if bo==4{goto R
}
goto Q
X:if l0==0{goto k
}
au= *_i32(a,uint32(l0))
if au==0{goto k
}
w=l0
av=au
Y:bA=Fn37990(m,8779801,av)
a=m.M
if bA==0{goto Z
}
aw=w+20
ax= *_i32(a,uint32(aw))
if ax!=0{w=aw
av=ax
goto Y
}
k:x=0
aa:if x==0{goto ab
}
bB=Fn18900(m,x,f+8)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto ac
}
ad:Fn17928(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17929(m,9134275,308,8558466)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
y=0
Fn17930(m,20,524550,y,y)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
e=y
c=b
goto b
T:u=t
goto U
V:bv=Fn18900(m,u,b+12)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{goto X
}
goto W
l: *_u8(a,uint32(b)+36)=uint8(az)
if l0==0{goto m
}
aA= *_i32(a,uint32(l0))
if aA==0{goto m
}
z=l0
aB=aA
ae:bG=Fn37990(m,8570531,aB)
a=m.M
if bG==0{goto af
}
aC=z+20
aD= *_i32(a,uint32(aC))
if aD!=0{z=aC
aB=aD
goto ae
}
m:A=0
ag:if A!=0{goto ah
}
ai:Fn17928(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn17929(m,9134275,315,8558466)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
C=0
Fn17930(m,20,524550,C,C)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
e=C
c=b
goto b
Z:x=w
goto aa
ab:az=0
goto l
ac:ay= *_i32(a,uint32(f)+8)
if uint32(ay)<2{az=ay
goto l
}
goto ad
aj:if l0==0{goto n
}
aE= *_i32(a,uint32(l0))
if aE==0{goto n
}
D=l0
aF=aE
ak:bM=Fn37990(m,8570519,aF)
a=m.M
if bM==0{goto al
}
aG=D+20
aH= *_i32(a,uint32(aG))
if aH!=0{D=aG
aF=aH
goto ak
}
n:E=0
am:if E!=0{goto an
}
ao:Fn17928(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17929(m,9134275,321,8558466)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
F=0
Fn17930(m,20,524550,F,F)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
e=F
c=b
goto b
af:A=z
goto ag
ah:B=b+20
bH=Fn18895(m,A,B)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH!=0{goto aj
}
goto ai
ap:if l0==0{goto o
}
aI= *_i32(a,uint32(l0))
if aI==0{goto o
}
G=l0
aJ=aI
aq:bS=Fn37990(m,8570491,aJ)
a=m.M
if bS==0{goto ar
}
aK=G+20
aL= *_i32(a,uint32(aK))
if aL!=0{G=aK
aJ=aL
goto aq
}
o:H=0
as:if H!=0{goto at
}
au:Fn17928(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn17929(m,9134275,327,8558466)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
J=0
Fn17930(m,20,524550,J,J)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
e=J
c=b
goto b
al:E=D
goto am
an:bN=Fn18895(m,E,b+24)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto ap
}
goto ao
av:if l0==0{goto p
}
aM= *_i32(a,uint32(l0))
if aM==0{goto p
}
K=l0
aN=aM
aw:bY=Fn37990(m,8570478,aN)
a=m.M
if bY==0{goto ax
}
aO=K+20
aP= *_i32(a,uint32(aO))
if aP!=0{K=aO
aN=aP
goto aw
}
p:L=0
ay:if L!=0{goto az
}
aA:Fn17928(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17929(m,9134275,333,8558466)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
N=0
Fn17930(m,20,524550,N,N)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
e=N
c=b
goto b
ar:H=G
goto as
at:I=b+28
bT=Fn18895(m,H,I)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT!=0{goto av
}
goto au
aB:b4=int32(*_u16(a,uint32(b)+16))
if 4<uint32((b4-256)&65535){goto c
}
b5= *_i32(a,uint32(B))
if 772<=b5{goto aC
}
aD:aQ= *_i32(a,uint32(I))
if aQ==256{goto c
}
if 65276<aQ{goto c
}
*_i32(a,uint32(I))=65279
c:b6=Fn17932(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(d))
b9= *_i32(a,uint32(b)+8)
ca= *_i32(a,uint32(d)+672)
aR=Fn18435(m,b8,b9,ca)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aR!=0{goto aE
}
aS=b
aF:ce=Fn17933(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
O=1
P=aS
goto x
ax:L=K
goto ay
az:bZ=Fn18895(m,L,b+32)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{goto aB
}
goto aA
aC: *_i32(a,uint32(B))=769
goto aD
aE:cc= *_i32(a,uint32(d)+980)
*_i32(a,uint32(d)+980)=cc+1
Fn18433(m,aR)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aS=0
goto aF
}
func Fn19160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var x,bf,e,y,P,z,ak,bg,f,bh,i,A,al,j,B,am int32
var k,an,ao,ap,aq,ar,Q,R,as,at,au,av,aw,C,D,p int32
var c,S,ax,q,bi,ay,az,aA,aB,aC,r,T,aD,g,E,aE int32
var aF,bj,U,aG,bk,bl,bm,aH,aI,V,aJ,F,W,aK,bn,aL int32
var bo,aM,aN,bp,aO,aP,aQ,aR,aS,X,bq,h,G,l,H,aT int32
var n,aU,aV,aW,aX,aY,Y,Z,aZ,a0,a1,a2,a3,I,J,s int32
var d,t,aa,br,bs,bt,bu,ab,a4,a5,a6,ac,bv,a7,ad,a8 int32
var bw,ae,o,bx,by,a9,ba,bz,b,K,af,bA,ag,bB,bC,u int32
var ah,bD,bb,bE,bc,v,bF,w,bG,L,bH,N,bI,ai,bJ,bK int32
var bL,bM,O,bN,bO,bP,bQ,bR,aj,bS,bd int32
var bT,bU,bV,bW,bX,bY,bZ,b0,be,b1,b2 int64
x=0
bf=m.G0
e=bf-16
m.G0=e
if l0==x{goto l
}
P=e+12
z=e+8
ak=0
bg=m.G0
f=bg-16
m.G0=f
*_i32(a,uint32(f)+12)=ak
if l1== -1{goto m
}
i=l1
n:if 0<i{goto o
}
a6=2
ac=Fn18826(m,a6,9127147,120)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if ac!=0{a7=ac
ad=ac
a8=a6
goto j
}
o=0
d:m.G0=f+16
if o==0{goto p
}
bx= *_i32(a,uint32(e)+12)
by= *_i32(a,uint32(e)+8)
a9=bx
ba=by
q:bz=m.G0
b=bz-160
m.G0=b
*_i32(a,uint32(b)+152)=l5
*_i32(a,uint32(b)+156)=l4
K=0
if l6<=K{O=K
goto g
}
af=Fn18405(m,l9,9286617,l10)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if af==0{O=K
goto g
}
ag=Fn18401(m,af)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn18407(m,af)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if ag==0{O=K
goto g
}
u=b+32
ah=Fn18080(m,l8)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bb=0
if ah==bb{bc=bb
goto r
}
bE=Fn37997(m,ah)
a=m.M
bc=bE
r: *_i32(a,uint32(u)+16)= -1
*_i32(a,uint32(u)+12)=bc
*_i32(a,uint32(u)+8)=ah
*_i32(a,uint32(u)+4)=4
*_i32(a,uint32(u))=8464842
v=b+12
*_i32(a,uint32(v)+16)= -1
*_i32(a,uint32(v)+12)=ba
*_i32(a,uint32(v)+8)=a9
*_i32(a,uint32(v)+4)=5
*_i32(a,uint32(v))=8547355
bF= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=bF
bT= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=bT
bU= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=bU
w=b+12
*_i32(a,uint32(w)+16)= -1
*_i32(a,uint32(w)+12)=l3
*_i32(a,uint32(w)+8)=l2
*_i32(a,uint32(w)+4)=5
*_i32(a,uint32(w))=8498039
bG= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=bG
bV= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=bV
bW= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=bW
L=b+12
*_i64(a,uint32(L)+12)= -4294967292
*_i32(a,uint32(L)+8)=b+156
*_i32(a,uint32(L)+4)=1
*_i32(a,uint32(L))=9021539
bH= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=bH
bX= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=bX
bY= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=bY
N=b+12
*_i64(a,uint32(N)+12)= -4294967292
*_i32(a,uint32(N)+8)=b+152
*_i32(a,uint32(N)+4)=1
*_i32(a,uint32(N))=8658652
bI= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+128)=bI
bZ= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+120)=bZ
b0= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+112)=b0
ai=b+12
*_i32(a,uint32(ai)+16)=0
be=0
*_i64(a,uint32(ai)+8)=be
*_i64(a,uint32(ai))=be
bJ= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+148)=bJ
b1= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+140)=b1
b2= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+132)=b2
bK=Fn18403(m,ag,l7,l6,b+32)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn18402(m,ag)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
O=base.B2i32(bK!=0)
g:m.G0=b+160
bN= *_i32(a,uint32(e)+12)
bO= *_i32(a,uint32(e)+8)
Fn18831(m,bN,bO,9118954,67)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bd=O
s:m.G0=e+16
return bd
p:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9118954,62,8430639)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
aj=0
Fn17930(m,35,524323,aj,aj)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bd=aj
goto s
l:y=0
*_i32(a,uint32(e)+8)=y
*_i32(a,uint32(e)+12)=y
a9=y
ba=y
goto q
m:bh=Fn37997(m,l0)
a=m.M
i=bh
goto n
k: *_i32(a,uint32(P))=ae
o=ae
goto d
j:bw=0
*_u16(a,uint32(a7))=uint16(bw)
if z!=0{goto t
}
u:if P==0{o=ad
goto d
}
ae=ad
goto k
o:A=ak
al=x
v:j=A+l0
B=i-A
if B<=0{goto w
}
am=int32(*_i8(a,uint32(j)))
k=am&255
if 0<=am{C=k
D=1
goto h
}
if k&224==192{goto x
}
if k&240==224{goto y
}
if k&248!=240{goto z
}
if uint32(B)<4{goto A
}
R= -3
as=int32(*_u8(a,uint32(j)+1))
if as&192!=128{p=R
goto e
}
at=int32(*_i8(a,uint32(j)+2))
if-65<at{p=R
goto e
}
au=int32(*_i8(a,uint32(j)+3))
if-65<au{p=R
goto e
}
av=as<<12&258048|k<<18&1835008
if uint32(av-1114112)<4293918720{goto B
}
aw=63
C=au&aw|at&aw<<6|av
D=4
h: *_i32(a,uint32(f+12))=C
p=D
e:c=p
b:if c<0{goto C
}
aO= *_i32(a,uint32(f)+12)
if 1114111<uint32(aO){o=x
goto d
}
if 65535<uint32(aO){goto D
}
aP=2
E:aQ=aP+al
aR=A+c
if aR<i{A=aR
al=aQ
goto v
}
aS=aQ+2
X=Fn18826(m,aS,9127147,120)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if X==0{o=x
goto d
}
h=X
G=0
F:l=l0+G
H=i-G
if H<=0{goto G
}
aT=int32(*_i8(a,uint32(l)))
n=aT&255
if 0<=aT{I=n
J=1
goto i
}
if n&224==192{goto H
}
if n&240==224{goto I
}
if n&248!=240{goto J
}
if uint32(H)<4{goto K
}
Z= -3
aZ=int32(*_u8(a,uint32(l)+1))
if aZ&192!=128{s=Z
goto f
}
a0=int32(*_i8(a,uint32(l)+2))
if-65<a0{s=Z
goto f
}
a1=int32(*_i8(a,uint32(l)+3))
if-65<a1{s=Z
goto f
}
a2=aZ<<12&258048|n<<18&1835008
if uint32(a2-1114112)<4293918720{goto L
}
a3=63
I=a1&a3|a0&a3<<6|a2
J=4
i: *_i32(a,uint32(f+12))=I
s=J
f:d=s
c:t= *_i32(a,uint32(f)+12)
if 65536<=uint32(t){goto M
}
bt=int32(uint32(t)>>8)
*_u8(a,uint32(h))=uint8(bt)
bu= *_i32(a,uint32(f)+12)
ab=h+2
a4=bu
N: *_u8(a,uint32(h)+1)=uint8(a4)
a5=G+d
if a5<i{h=ab
G=a5
goto F
}
a7=ab
ad=X
a8=aS
goto j
w:c=0
goto b
x:if B==1{goto O
}
an=int32(*_u8(a,uint32(j)+1))
if an&192!=128{goto P
}
ao=k<<6&1984
if uint32(ao)<128{goto Q
}
C=an&63|ao
D=2
goto h
O:c= -1
goto b
P:c= -3
goto b
Q:c= -4
goto b
y:if uint32(B)<3{goto R
}
ap= -3
aq=int32(*_u8(a,uint32(j)+1))
if aq&192!=128{p=ap
goto e
}
ar=int32(*_i8(a,uint32(j)+2))
if-65<ar{p=ap
goto e
}
Q=aq<<6&4032|k<<12&61440
if uint32(Q)<2048{goto S
}
if Q&63488!=55296{goto T
}
c= -2
goto b
R:c= -1
goto b
S:c= -4
goto b
T:C=Q|ar&63
D=3
goto h
z:c= -2
goto b
A:c= -1
goto b
B:c= -4
goto b
C:S=i<<1
ax=S+2
q=Fn18826(m,ax,9127147,29)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if q==0{goto U
}
ay=S-2
az=1
aA=int32(uint32(ay)>>(uint(az)%32))+az
aB=aA&3
aC=0
if 6<=uint32(ay){goto V
}
V=aC
W:aJ=1
F=V+q
W=l0+int32(uint32(V)>>(uint(aJ)%32))
aK=aB<<(uint(aJ)%32)
X:bn=0
*_u8(a,uint32(F))=uint8(bn)
aL=1
bo=int32(*_u8(a,uint32(W)))
*_u8(a,uint32(F+aL))=uint8(bo)
aM=2
aN=aK-aM
if aN!=0{F=F+aM
W=W+aL
aK=aN
goto X
}
Y:bp=0
*_u16(a,uint32(q+S))=uint16(bp)
if z!=0{goto Z
}
aa:if P!=0{ae=q
goto k
}
o=q
goto d
a:return 0
U:o=0
goto d
V:r=l0
T=aC
aD=aA& -4
ab:g=T+q
E=0
*_u8(a,uint32(g))=uint8(E)
aE=2
*_u8(a,uint32(g+aE))=uint8(E)
aF=1
bj=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(g+aF))=uint8(bj)
U=4
*_u8(a,uint32(g+U))=uint8(E)
aG=3
bk=int32(*_u8(a,uint32(r+aF)))
*_u8(a,uint32(g+aG))=uint8(bk)
*_u8(a,uint32(g+6))=uint8(E)
bl=int32(*_u8(a,uint32(r+aE)))
*_u8(a,uint32(g+5))=uint8(bl)
bm=int32(*_u8(a,uint32(r+aG)))
*_u8(a,uint32(g+7))=uint8(bm)
aH=T+8
aI=aD-U
if aI!=0{r=r+U
T=aH
aD=aI
goto ab
}
if aB==0{goto Y
}
V=aH
goto W
Z: *_i32(a,uint32(z))=ax
goto aa
D:aP=4
goto E
G:d=0
goto c
H:if H==1{goto ac
}
aU=int32(*_u8(a,uint32(l)+1))
if aU&192!=128{goto ad
}
aV=n<<6&1984
if uint32(aV)<128{goto ae
}
I=aU&63|aV
J=2
goto i
ac:d= -1
goto c
ad:d= -3
goto c
ae:d= -4
goto c
I:if uint32(H)<3{goto af
}
aW= -3
aX=int32(*_u8(a,uint32(l)+1))
if aX&192!=128{s=aW
goto f
}
aY=int32(*_i8(a,uint32(l)+2))
if-65<aY{s=aW
goto f
}
Y=aX<<6&4032|n<<12&61440
if uint32(Y)<2048{goto ag
}
if Y&63488!=55296{goto ah
}
d= -2
goto c
af:d= -1
goto c
ag:d= -4
goto c
ah:I=Y|aY&63
J=3
goto i
J:d= -2
goto c
K:d= -1
goto c
L:d= -4
goto c
M:aa=t-65536
*_i32(a,uint32(f)+12)=aa
*_u8(a,uint32(h)+3)=uint8(t)
br=int32(uint32(t)>>8)&3|220
*_u8(a,uint32(h)+2)=uint8(br)
bs=int32(uint32(aa)>>18)+216
*_u8(a,uint32(h))=uint8(bs)
ab=h+4
a4=int32(uint32(aa)>>10)
goto N
t: *_i32(a,uint32(z))=a8
goto u
}
func Fn20403(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,ad,ae,af,q,R,S,T,g,j,c,r,s,t,k,l int32
var n,o,u,v,ag,ah,ai,aj,U,ak,V,al,am,W,X,an int32
var D,ao,B,ap,aq,ar,w,d,e,f,x,y,z,A,h,i int32
var Y,Z,as,at,au,av,E,aw,ax,ay,az,F,aA,aB,aC,aD int32
var aE,G,aF,aG,aH,aI,H,aJ,aK,aL,aM,I,aN,C,aO,aP int32
var J,aQ,aa,aR,aS,aT,K,aU,aV,ab,aW,aX,aY,L,aZ,a0 int32
var a1,a2,N,a3,a4,a5,O,a6,ac,a7,a8,a9,P,ba,bb,bc int32
var bd,be,bf,bg,bh,Q,bi,b int32
p=0
ad=m.G0
ae=m.G4
if ad-ae<65536{goto h
}
af=m.G0
q=af-16
m.G0=q
R=1
if l1==0{b=R
goto b
}
S= *_i32(a,uint32(l1))
if S==0{b=R
goto b
}
T= *_i32(a,uint32(l0)+112)
g=l1
j=0
c=S
r=p
s=p
t=p
k=p
l=p
n=p
o=p
u=p
v=p
i:ag=int32(*_u8(a,uint32(c)))
switch ag-105{case 0:goto j
default:w=j
d=r
e=s
f=t
x=k
y=l
z=n
A=o
h=u
i=v
case 2:goto k
case 11:goto l
}
c:Y=g+20
Z= *_i32(a,uint32(Y))
if Z!=0{g=Y
j=w
c=Z
r=d
s=e
t=f
k=x
l=y
n=z
o=A
u=h
v=i
goto i
}
if i==0{goto f
}
as=Fn18900(m,i,q+12)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto m
}
ax= *_i32(a,uint32(q)+12)
if ax==32{goto f
}
Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9134896,178,8568460)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
F=0
Fn17930(m,57,105,F,F)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b=F
b:m.G0=q+16
return b
h:base.Wasm_trap_unreachable()
for{}
d:w=j
d=r
e=s
f=t
x=k
y=l
z=n
A=o
h=u
i=v
goto c
e:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9112625,B,8673979)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(q))=c
Fn17930(m,57,252,9040380,q)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b=0
goto b
l:aj=int32(*_u8(a,uint32(c)+1))
switch aj-97{case 0:goto n
default:w=j
d=r
e=s
f=t
x=k
y=l
z=n
A=o
h=u
i=v
goto c
case 11:goto o
}
k:ai=Fn37990(m,8762351,c+1)
a=m.M
if ai!=0{goto d
}
if n==0{w=j
d=r
e=s
f=t
x=k
y=l
z=g
A=o
h=u
i=g
goto c
}
B=167
goto e
j:ah=Fn37990(m,8762365,c+1)
a=m.M
if ah!=0{goto d
}
if j==0{w=g
d=r
e=s
f=t
x=k
y=l
z=n
A=o
h=g
i=v
goto c
}
B=156
goto e
o:al=int32(*_u8(a,uint32(c)+2))
if al!=115{goto d
}
am=int32(*_u8(a,uint32(c)+3))
switch am-97{case 0:goto p
default:w=j
d=r
e=s
f=t
x=k
y=l
z=n
A=o
h=u
i=v
goto c
case 8:goto q
}
n:U=int32(*_u8(a,uint32(c)+2))
if U!=103{goto r
}
ak=int32(*_u8(a,uint32(c)+3))
V=ak
s:if V!=0{goto d
}
if l==0{w=j
d=g
e=s
f=t
x=k
y=g
z=n
A=o
h=u
i=v
goto c
}
B=182
goto e
r:V=103-U
goto s
q:ao=Fn37990(m,9023374,c+4)
a=m.M
if ao!=0{goto d
}
if k==0{w=j
d=r
e=s
f=g
x=g
y=l
z=n
A=o
h=u
i=v
goto c
}
B=212
goto e
p:W=int32(*_u8(a,uint32(c)+4))
if W!=97{goto t
}
X=int32(*_u8(a,uint32(c)+5))
if X!=100{goto u
}
an=int32(*_u8(a,uint32(c)+6))
D=an
g:if D!=0{goto d
}
if o==0{w=j
d=r
e=g
f=t
x=k
y=l
z=n
A=g
h=u
i=v
goto c
}
B=201
goto e
t:D=97-W
goto g
u:D=100-X
goto g
a:return 0
f:if h!=0{goto v
}
w:if d!=0{goto x
}
y:if e!=0{goto z
}
A:ac=1
if f==0{b=ac
goto b
}
a7= *_i32(a,uint32(f)+4)
if a7!=5{goto B
}
bb= *_i32(a,uint32(f)+8)
bc= *_i32(a,uint32(f)+12)
bd= *_i32(a,uint32(T)+24)
be=m.T0[bd].(func(*base.Module,int32,int32,int32)int32)(m,l0,bb,bc)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{b=ac
goto b
}
Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9134896,235,8568460)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Q=0
Fn17930(m,57,109,Q,Q)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
b=Q
goto b
m:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9134896,174,8568460)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
E=0
Fn17930(m,57,103,E,E)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b=E
goto b
v:aB=Fn18900(m,h,q+12)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto C
}
aG= *_i32(a,uint32(q)+12)
if aG!=12{goto D
}
*_i32(a,uint32(l0)+696)=0
goto w
C:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9134896,185,8568460)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
G=0
Fn17930(m,57,103,G,G)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b=G
goto b
D:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9134896,189,8568460)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
H=0
Fn17930(m,57,109,H,H)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b=H
goto b
x:aK= *_i32(a,uint32(d)+4)
if aK!=5{goto E
}
C= *_i32(a,uint32(d)+12)
if uint32(C-17)<=4294967279{goto F
}
aa= *_i32(a,uint32(d)+8)
if aa!=0{goto G
}
ab=C
H: *_i32(a,uint32(l0)+684)=ab
goto y
E:Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9134896,197,8568460)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
I=0
Fn17930(m,57,103,I,I)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
b=I
goto b
F:Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9134896,201,8568460)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
J=0
Fn17930(m,57,118,J,J)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b=J
goto b
G:aR=int32(*_u8(a,uint32(l0)+80))
if aR&2!=0{goto I
}
if C!=0{goto J
}
K:aV= *_i32(a,uint32(d)+12)
ab=aV
goto H
I:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9134896,206,8568460)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
K=0
Fn17930(m,57,120,K,K)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b=K
goto b
J:base.MemoryCopy(m,l0+628,aa,C)
goto K
z:aW= *_i32(a,uint32(e)+4)
if aW!=5{goto L
}
a0= *_i32(a,uint32(e)+8)
a1= *_i32(a,uint32(e)+12)
a2= *_i32(a,uint32(T)+20)
N=m.T0[a2].(func(*base.Module,int32,int32,int32)int32)(m,l0,a0,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(q)+12)=N
if N==0{goto M
}
*_i32(a,uint32(l0)+692)=N
goto A
L:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9134896,216,8568460)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
L=0
Fn17930(m,57,103,L,L)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
b=L
goto b
M:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9134896,221,8568460)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
O=0
Fn17930(m,57,115,O,O)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
b=O
goto b
B:Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9134896,229,8568460)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
P=0
Fn17930(m,57,103,P,P)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
b=P
goto b
}
func Fn21624(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,ar,J,V,b,e,l,n,o,p,q,r,s,u,v,w int32
var x,y,z,A,as,at,au,av,W,aw,X,Y,ax,Z,ay,az int32
var aA,I,aB,aC,aD,B,C,D,E,F,G,H,f,g,h,i int32
var j,k,t,aa,ab,ac,aE,ad,N,ae,aF,aG,K,aH,aI,aJ int32
var aK,aL,aM,aN,aO,af,aP,aQ,aR,aS,ag,ah,ai,aT,aU,aj int32
var aV,aW,aX,ak,al,aY,aZ,O,a0,a1,a2,a3,P,am,a4,a5 int32
var a6,a7,a8,an,a9,ao,ba,bb,L,ap,aq,bc,bd,be,bf,bg int32
var Q,bh,R,bi,S,bj,bk,T,bl,bm,bn,bo,U,bp,bq,c int32
d=0
ar=m.G0
J=ar-16
m.G0=J
if l1==d{c=1
goto b
}
if l0==0{goto m
}
V= *_i32(a,uint32(l1))
if V!=0{goto n
}
bq= *_i32(a,uint32(l0))
if bq!=0{}
g:c=1
b:m.G0=J+16
return c
m:c=0
goto b
n:b=l1
e=V
l=d
n=d
o=d
p=d
q=d
r=d
s=d
u=d
v=d
w=d
x=d
y=d
z=d
A=d
o:as=int32(*_u8(a,uint32(e)))
switch as-99{case 0:goto p
default:B=l
C=n
D=o
E=p
F=q
G=r
H=s
f=u
g=v
h=w
i=x
j=y
k=z
t=A
case 6:goto q
case 8:goto r
case 9:goto s
case 13:goto t
case 16:goto u
}
c:aa=b+20
ab= *_i32(a,uint32(aa))
if ab!=0{b=aa
e=ab
l=B
n=C
o=D
p=E
q=F
r=G
s=H
u=f
v=g
w=h
x=i
y=j
z=k
A=t
goto o
}
ac= *_i32(a,uint32(l0))
if ac==0{goto v
}
aE= *_i32(a,uint32(ac)+4)
ad=aE
w:if f==0{goto f
}
N=0
ae=l0+4
aF=Fn20066(m,ae,f,t,ad)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{c=N
goto b
}
K= *_i32(a,uint32(ae))
if K==0{c=N
goto b
}
aH=Fn18072(m,K,9223971)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto f
}
aJ=Fn18072(m,K,9224063)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto f
}
aL=Fn18072(m,K,9224013)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto f
}
Fn17928(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn17929(m,9130689,243,8568086)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
af=0
Fn17930(m,57,260,af,af)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
c=N
goto b
d:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9111752,I,8672618)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(J))=e
Fn17930(m,57,252,9040380,J)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=0
goto b
x:if n==0{B=l
C=b
D=o
E=p
F=q
G=r
H=s
f=u
g=v
h=w
i=x
j=y
k=b
t=A
goto c
}
I=125
goto d
e:B=l
C=n
D=o
E=p
F=q
G=r
H=s
f=u
g=v
h=w
i=x
j=y
k=z
t=A
goto c
u:aA=Fn37990(m,8498094,e+1)
a=m.M
if aA==0{goto x
}
goto e
t:az=Fn37990(m,8594314,e+1)
a=m.M
if az!=0{goto e
}
if o==0{B=l
C=n
D=b
E=p
F=q
G=r
H=s
f=u
g=v
h=w
i=x
j=y
k=z
t=b
goto c
}
I=114
goto d
s:ay=Fn37990(m,8800060,e+1)
a=m.M
if ay!=0{goto e
}
if p==0{B=l
C=n
D=o
E=b
F=q
G=r
H=s
f=u
g=v
h=w
i=x
j=b
k=z
t=A
goto c
}
I=103
goto d
r:av=int32(*_u8(a,uint32(e)+1))
switch av-100{case 0:goto y
case 1:goto z
default:B=l
C=n
D=o
E=p
F=q
G=r
H=s
f=u
g=v
h=w
i=x
j=y
k=z
t=A
goto c
}
q:au=Fn37990(m,8429099,e+1)
a=m.M
if au!=0{goto e
}
if s==0{B=l
C=n
D=o
E=p
F=q
G=r
H=b
f=u
g=b
h=w
i=x
j=y
k=z
t=A
goto c
}
I=65
goto d
p:at=Fn37990(m,8667469,e+1)
a=m.M
if at!=0{goto e
}
if l==0{B=b
C=n
D=o
E=p
F=q
G=r
H=s
f=b
g=v
h=w
i=x
j=y
k=z
t=A
goto c
}
I=54
goto d
z:Y=int32(*_u8(a,uint32(e)+2))
if Y!=121{goto A
}
ax=int32(*_u8(a,uint32(e)+3))
Z=ax
B:if Z!=0{goto e
}
if q==0{B=l
C=n
D=o
E=p
F=b
G=r
H=s
f=u
g=v
h=w
i=b
j=y
k=z
t=A
goto c
}
I=91
goto d
y:W=int32(*_u8(a,uint32(e)+2))
if W!=114{goto C
}
aw=int32(*_u8(a,uint32(e)+3))
X=aw
D:if X!=0{goto e
}
if r==0{B=l
C=n
D=o
E=p
F=q
G=b
H=s
f=u
g=v
h=b
i=x
j=y
k=z
t=A
goto c
}
I=80
goto d
C:X=114-W
goto D
A:Z=121-Y
goto B
a:return 0
v:ad=0
goto w
f:if i==0{goto h
}
aQ= *_i32(a,uint32(l0)+12)
aR= *_i32(a,uint32(l0)+16)
Fn18831(m,aQ,aR,9130689,144)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
ag=0
ah=l0+12
ai=l0+16
aT=Fn18914(m,i,ah,ag,ai)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{c=ag
goto b
}
aj= *_i32(a,uint32(l0+4))
if aj==0{goto h
}
aV= *_i32(a,uint32(ah))
if aV==0{goto E
}
aW= *_i32(a,uint32(aj)+8)
aX= *_i32(a,uint32(ai))
if aW==aX{goto h
}
ak=183
al=105
F:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9130689,ak,8413420)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
O=0
Fn17930(m,57,al,O,O)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=O
goto b
h:if k==0{goto i
}
a1= *_i32(a,uint32(l0)+20)
a2= *_i32(a,uint32(l0)+24)
Fn18831(m,a1,a2,9130689,144)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i64(a,uint32(l0)+20)=0
P=0
am=l0+24
a4=Fn18914(m,k,l0+20,P,am)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{c=P
goto b
}
a6= *_i32(a,uint32(am))
if 13<uint32(a6){goto i
}
Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9130689,257,8568086)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
an=0
Fn17930(m,57,112,an,an)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=P
goto b
E:ak=179
al=128
goto F
i:if h==0{goto j
}
ao=l0+36
ba=Fn18900(m,h,ao)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto G
}
L= *_i32(a,uint32(ao))
if L==0{goto j
}
if L&(L-1)!=0{goto k
}
ap=base.I32_ctz(L)
if 24<uint32(ap){goto k
}
*_i32(a,uint32(l0)+40)=ap
j:if j==0{goto l
}
aq=l0+44
bc=Fn18900(m,j,aq)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto H
}
be= *_i32(a,uint32(aq))
if uint32(be)<8{goto l
}
Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9130689,280,8568086)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Q=0
Fn17930(m,57,257,Q,Q)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
c=Q
goto b
k:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9130689,269,8568086)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
U=0
Fn17930(m,57,256,U,U)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c=U
goto b
G:c=0
goto b
l:if g==0{goto g
}
R=l0+28
bi= *_i32(a,uint32(R))
S=l0+32
bj= *_i32(a,uint32(S))
Fn18831(m,bi,bj,9130689,144)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
T=0
*_i32(a,uint32(S))=T
*_i32(a,uint32(R))=T
bl=Fn18914(m,g,R,T,S)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto g
}
c=0
goto b
H:c=0
goto b
goto g
}
func Fn21771(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,aD,S,ah,b,d,p,y,q,r,s,t,u,v,w,z int32
var A,B,x,C,D,E,F,G,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,ai,aj,aO,W,aP,R,aQ,aR,aS,H,e,I,J,K int32
var L,N,O,P,f,g,h,Q,j,k,l,n,o,ak,al,aT int32
var X,T,Y,aU,Z,aV,am,an,aW,ao,U,aa,aX,ab,aY,ap int32
var aq,aZ,ar,V,ac,a0,ad,a1,as,at,a2,au,ae,av,a3,a4 int32
var af,a5,a6,a7,a8,a9,ba,bb,aw,bc,ag,ax,bd,be,bf,ay int32
var bg,bh,bi,bj,bk,az,bl,bm,bn,bo,aA,bp,aB,bq,br,bs int32
var bt,aC,bu,i int32
c=0
aD=m.G0
S=aD-16
m.G0=S
if l0==c{goto m
}
if l1==0{goto f
}
ah= *_i32(a,uint32(l1))
if ah==0{goto f
}
b=l1
d=ah
p=c
y=c
q=c
r=c
s=c
t=c
u=c
v=c
w=c
z=c
A=c
B=c
x=c
C=c
D=c
E=c
F=c
G=c
n:aE=int32(*_u8(a,uint32(d)))
switch aE-100{case 0:goto o
default:H=p
e=y
I=q
J=r
K=s
L=t
N=u
O=v
P=w
f=z
g=A
h=B
Q=x
j=C
k=D
l=E
n=F
o=G
case 3:goto p
case 4:goto q
case 12:goto r
case 13:goto s
case 15:goto t
case 16:goto u
}
c:ak=b+20
al= *_i32(a,uint32(ak))
if al!=0{b=ak
d=al
p=H
y=e
q=I
r=J
s=K
t=L
u=N
v=O
w=P
z=f
A=g
B=h
x=Q
C=j
D=k
E=l
F=n
G=o
goto n
}
if h!=0{goto v
}
w:if j==0{goto h
}
a6=Fn18895(m,j,l0+28)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto h
}
i=0
b:m.G0=S+16
return i
m:i=0
goto b
f:i=1
goto b
e:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9109980,R,8675912)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(S))=d
Fn17930(m,57,252,9040380,S)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
i=0
goto b
x:if q==0{H=p
e=y
I=b
J=r
K=s
L=t
N=u
O=v
P=w
f=z
g=A
h=b
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
}
R=453
goto e
d:H=p
e=y
I=q
J=r
K=s
L=t
N=u
O=v
P=w
f=z
g=A
h=B
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
u:aP=Fn37990(m,8924492,d+1)
a=m.M
if aP==0{goto x
}
goto d
t:aN=int32(*_u8(a,uint32(d)+1))
if aN!=101{goto d
}
ai=int32(*_u8(a,uint32(d)+2))
if ai!=101{goto y
}
aj=int32(*_u8(a,uint32(d)+3))
if aj!=100{goto z
}
aO=int32(*_u8(a,uint32(d)+4))
W=aO
i:if W!=0{goto d
}
if x==0{H=p
e=b
I=q
J=r
K=s
L=t
N=u
O=v
P=w
f=z
g=A
h=B
Q=b
j=C
k=D
l=E
n=F
o=G
goto c
}
R=427
goto e
s:aM=Fn37990(m,8541551,d+1)
a=m.M
if aM!=0{goto d
}
if r==0{H=p
e=y
I=q
J=b
K=s
L=t
N=u
O=v
P=w
f=z
g=A
h=B
Q=x
j=C
k=D
l=E
n=F
o=b
goto c
}
R=412
goto e
r:aI=int32(*_u8(a,uint32(d)+1))
switch aI-98{case 0:goto A
case 1:goto B
default:H=p
e=y
I=q
J=r
K=s
L=t
N=u
O=v
P=w
f=z
g=A
h=B
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
case 16:goto C
}
q:aH=Fn37990(m,8428798,d+1)
a=m.M
if aH!=0{goto d
}
if v==0{H=p
e=y
I=q
J=r
K=s
L=t
N=u
O=b
P=w
f=z
g=A
h=B
Q=x
j=C
k=b
l=E
n=F
o=G
goto c
}
R=363
goto e
p:aG=Fn37990(m,8428798,d+1)
a=m.M
if aG!=0{goto d
}
if w==0{H=p
e=y
I=q
J=r
K=s
L=t
N=u
O=v
P=b
f=z
g=A
h=B
Q=x
j=b
k=D
l=E
n=F
o=G
goto c
}
R=352
goto e
o:aF=Fn37990(m,8464904,d+1)
a=m.M
if aF!=0{goto d
}
if p==0{H=b
e=y
I=q
J=r
K=s
L=t
N=u
O=v
P=w
f=b
g=A
h=B
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
}
R=341
goto e
C:aL=Fn37990(m,8594315,d+2)
a=m.M
if aL!=0{goto d
}
if s==0{H=p
e=y
I=q
J=r
K=b
L=t
N=u
O=v
P=w
f=z
g=b
h=B
Q=x
j=C
k=D
l=E
n=F
o=G
goto c
}
R=400
goto e
B:aK=Fn37990(m,8657191,d+2)
a=m.M
if aK!=0{goto d
}
if t==0{H=p
e=y
I=q
J=r
K=s
L=b
N=u
O=v
P=w
f=z
g=A
h=B
Q=x
j=C
k=D
l=E
n=b
o=G
goto c
}
R=389
goto e
A:aJ=Fn37990(m,8541645,d+2)
a=m.M
if aJ!=0{goto d
}
if u==0{H=p
e=y
I=q
J=r
K=s
L=t
N=b
O=v
P=w
f=z
g=A
h=B
Q=x
j=C
k=D
l=b
n=F
o=G
goto c
}
R=378
goto e
y:W=101-ai
goto i
z:W=100-aj
goto i
a:return 0
v:aT= *_i32(a,uint32(h)+4)
if aT!=4{goto j
}
X= *_i32(a,uint32(h)+8)
T=8497425
Y=X
D:aU=int32(*_i8(a,uint32(T)))
Z=Fn18778(m,aU)
a=m.M
aV=int32(*_i8(a,uint32(Y)))
am=Fn18778(m,aV)
a=m.M
if Z!=am{ao=am
goto E
}
an=1
aW=int32(*_u8(a,uint32(T)))
if aW!=0{T=T+an
Y=Y+an
goto D
}
ao=Z
E:if Z-ao==0{ae=24485296
goto k
}
U=9389477
aa=X
F:aX=int32(*_i8(a,uint32(U)))
ab=Fn18778(m,aX)
a=m.M
aY=int32(*_i8(a,uint32(aa)))
ap=Fn18778(m,aY)
a=m.M
if ab!=ap{ar=ap
goto G
}
aq=1
aZ=int32(*_u8(a,uint32(U)))
if aZ!=0{U=U+aq
aa=aa+aq
goto F
}
ar=ab
G:if ab-ar==0{ae=24485304
goto k
}
V=9404692
ac=X
H:a0=int32(*_i8(a,uint32(V)))
ad=Fn18778(m,a0)
a=m.M
a1=int32(*_i8(a,uint32(ac)))
as=Fn18778(m,a1)
a=m.M
if ad!=as{au=as
goto I
}
at=1
a2=int32(*_u8(a,uint32(V)))
if a2!=0{V=V+at
ac=ac+at
goto H
}
au=ad
I:if ad-au!=0{goto j
}
ae=24485312
k:av= *_i32(a,uint32(ae)+4)
if av!= -1{goto J
}
j:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9122092,522,8569310)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
af=0
Fn17930(m,57,524550,af,af)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
i=af
goto b
J: *_i32(a,uint32(l0)+32)=av
goto w
h:if n==0{goto K
}
a8=Fn18895(m,n,l0+36)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{i=0
goto b
}
K:if k==0{goto L
}
ba=Fn18895(m,k,l0+40)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{i=0
goto b
}
L:if e==0{goto g
}
aw=0
bc= *_i32(a,uint32(e)+4)
if bc!=5{i=aw
goto b
}
ag= *_i32(a,uint32(e)+12)
ax= *_i32(a,uint32(e)+8)
bd= *_i32(a,uint32(l0)+20)
be= *_i32(a,uint32(l0)+24)
Fn18831(m,bd,be,9122092,494)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i64(a,uint32(l0)+20)=0
if ax==0{goto g
}
if ag==0{goto g
}
ay=Fn18843(m,ax,ag,9122092,498)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l0)+20)=ay
if ay==0{i=aw
goto b
}
*_i32(a,uint32(l0)+24)=ag
g:if l==0{goto M
}
bh=Fn18900(m,l,l0+12)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{i=0
goto b
}
M:if o==0{goto N
}
bj=Fn18900(m,o,l0+16)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{i=0
goto b
}
N:if f!=0{goto O
}
l:if g==0{goto f
}
aB=0
bq= *_i32(a,uint32(g)+4)
if bq!=4{i=aB
goto b
}
br= *_i32(a,uint32(l0)+48)
Fn18829(m,br,9122092,567)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(g)+8)
aC=Fn18840(m,bt,9122092,568)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l0)+48)=aC
if aC==0{i=aB
goto b
}
goto f
O:az=0
bl= *_i32(a,uint32(f)+4)
if bl!=4{i=az
goto b
}
bm= *_i32(a,uint32(l0)+44)
Fn18829(m,bm,9122092,558)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(f)+8)
aA=Fn18840(m,bo,9122092,559)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(l0)+44)=aA
if aA==0{i=az
goto b
}
goto l
goto l
}
func Fn23967(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var B,al,am,an,b,C,ao,D,ap,aq,g,ar,as,at,q,c int32
var au,E,F,av,G,aw,ax,H,ay,r,s,az,I,aA,aB,J int32
var aC,aD,aE,t,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,u,e int32
var k,aP,K,aQ,v,aR,aS,w,aT,L,aU,N,l,x,aV,aW int32
var O,P,aX,aY,Q,aZ,n,a0,R,S,o,p,T,U,y,V int32
var W,h,a1,a2,a3,a4,d,a5,a6,X,z,a7,f,a8 int32
var Y,a9,ba,bb,Z,bc int64
var aa,ab,ac,bd,be,i,bf,bg,ad,ae,af,bh,ag,ah,bi,ai float64
var A,aj,bj,ak,j float64
_,_=aJ,aL
B=0
al=m.G0
am=m.G4
if al-am<65536{goto j
}
an=m.G0
b=an-32
m.G0=b
C=0
*_i32(a,uint32(b)+4)=C
ao= *_i32(a,uint32(l0)+60)
D=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,l1,C)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if D==0{goto k
}
e=D
l:k= *_i32(a,uint32(e)+20)
aP= *_i32(a,uint32(e))
K=aP<<3
if K!=0{goto m
}
n:aQ= *_i32(a,uint32(l0)+32)
v=m.T0[aQ].(func(*base.Module,int32,int32)int32)(m,l1,b+4)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if v!=0{goto g
}
aS= *_i32(a,uint32(b)+4)
if aS<=0{goto g
}
w=0
o:aT= *_i32(a,uint32(l0)+36)
L=m.T0[aT].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,w,b+24,b+16,b+8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if L!=0{d=L
goto b
}
N= *_i32(a,uint32(b)+16)
if l3<=N{i=float64(1)
goto d
}
l= *_i32(a,uint32(l4+N<<2))
x=int32(*_u16(a,uint32(l)+16))
if x&8!=0{goto p
}
if x&36!=0{goto q
}
if x&18==0{i=float64(0)
goto d
}
be=Fn22865(m,l)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
i=be
d:aW= *_i32(a,uint32(b)+24)
O=k+aW<<3
bf= *_f64(a,uint32(O))
*_f64(a,uint32(O))=base.F64_add(i,bf)
P=w+1
aX= *_i32(a,uint32(b)+4)
if P<aX{w=P
goto o
}
r:aY= *_i32(a,uint32(l0)+48)
Q=m.T0[aY].(func(*base.Module,int32,int32,int32)int32)(m,l1,-1,b+24)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if Q!=0{d=Q
goto b
}
n= *_i32(a,uint32(e))
if n<=0{goto s
}
a0= *_i32(a,uint32(b)+24)
bg= *_f64(a,uint32(e)+8)
ad=base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(a0),float64(0.75)),bg),float64(0.25))
R= *_i32(a,uint32(e)+16)
if n==1{goto t
}
ae=base.F64_mul(ad,float64(1.2))
S=0
o=k
p=R
af=float64(0)
u:T=8
bh= *_f64(a,uint32(p+T))
ag= *_f64(a,uint32(o+T))
ah=float64(2.2)
bi= *_f64(a,uint32(p))
ai= *_f64(a,uint32(o))
A=base.F64_add(base.F64_mul(bh,base.F64_div(base.F64_mul(ag,ah),base.F64_add(ae,ag))),base.F64_add(base.F64_mul(bi,base.F64_div(base.F64_mul(ai,ah),base.F64_add(ae,ai))),af))
U=16
y=S+2
if n&2147483646!=y{S=y
o=o+U
p=p+U
af=A
goto u
}
if n&1==0{j=A
goto h
}
V=y
aj=A
v:W=V<<3
bj= *_f64(a,uint32(R+W))
ak= *_f64(a,uint32(W+k))
j=base.F64_add(base.F64_mul(bj,base.F64_div(base.F64_mul(ak,float64(2.2)),base.F64_add(base.F64_mul(ad,float64(1.2)),ak))),aj)
h:h= *_i32(a,uint32(l2))
a1=int32(*_u8(a,uint32(h)+17))
if a1&144!=0{goto w
}
a3=1
*_u16(a,uint32(h)+16)=uint16(a3)
x:if base.F64_ne(j,j)!=0{goto e
}
a4=8
*_u16(a,uint32(h)+16)=uint16(a4)
*_f64(a,uint32(h))=base.F64_neg(j)
e:m.G0=b+32
return
j:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(l2)+20)=d
a5= *_i32(a,uint32(l2))
a6=int32(*_u8(a,uint32(a5)+16))
if a6&1==0{goto e
}
switch d-100{case 0:goto y
case 1:goto z
default:}
if d==516{f=9269090
goto c
}
X=8646069
z=d&255
if 28<uint32(z){f=X
goto c
}
if int32(1)<<(uint(z)%32)&21037060!=0{f=X
goto c
}
a7= *_i32(a,uint32(z<<2)+uint32(_consts[127]))
f=a7
c:Fn22991(m,l2,f,-1,1,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto e
i:d=7
goto b
a:return
k:Y=0
*_i64(a,uint32(b)+24)=Y
*_i64(a,uint32(b)+16)=Y
aq= *_i32(a,uint32(l0)+24)
g=m.T0[aq].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn22857(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto i
}
q=g<<4+24
c=Fn22859(m,base.I64_extend_i32_u(q))
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if c==0{goto i
}
if q!=0{goto A
}
B:E=24
F=c+E
*_i32(a,uint32(c)+16)=F
*_i32(a,uint32(c))=g
*_i32(a,uint32(c)+20)=F+g<<3
av= *_i32(a,uint32(l0)+12)
G=m.T0[av].(func(*base.Module,int32,int32)int32)(m,l1,b+E)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if G!=0{t=G
goto f
}
ax= *_i32(a,uint32(l0)+16)
H=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,l1,-1,b+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if H!=0{t=H
goto f
}
a9= *_i64(a,uint32(b)+16)
ba= *_i64(a,uint32(b)+24)
*_f64(a,uint32(c)+8)=base.F64_div(base.F64_convert_i64_s(a9),base.F64_convert_i64_s(ba))
if 0<g{goto C
}
D:aC= *_i32(a,uint32(l0)+56)
aD=m.T0[aC].(func(*base.Module,int32,int32,int32)int32)(m,l1,c,15565)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
u=aD
E:if u!=0{d=u
goto b
}
e=c
goto l
A:base.MemoryFill(m,c,int32(0),q)
goto B
f:aF= *(*int32)(unsafe.Add(a,_consts[128]))
if aF!=0{goto F
}
G:aN= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[aN].(func(*base.Module,int32))(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
u=t
goto E
C:r=B
s=B
H: *_i64(a,uint32(b)+8)=0
az= *_i32(a,uint32(l0)+52)
I=m.T0[az].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,s,b+8,15692)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if I!=0{t=I
goto f
}
bb= *_i64(a,uint32(b)+24)
Z= *_i64(a,uint32(b)+8)
aa=float64(0.5)
ab=Fn37880(m,base.F64_div(base.F64_add(base.F64_convert_i64_s(bb-Z),aa),base.F64_add(base.F64_convert_i64_s(Z),aa)))
a=m.M
aB= *_i32(a,uint32(c)+16)
if base.F64_le(ab,float64(0))!=0{goto I
}
ac=ab
J: *_f64(a,uint32(aB+r))=ac
J=s+1
if g!=J{r=r+8
s=J
goto H
}
goto D
I:ac=float64(1e-06)
goto J
F:aG= *(*int32)(unsafe.Add(a,_consts[130]))
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=28166848
aK= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=aK-aH
aL=28166884
aM= *(*int32)(unsafe.Add(a,_consts[132]))
*(*int32)(unsafe.Add(a,_consts[132]))=aM-1
goto G
m:base.MemoryFill(m,k,int32(0),K)
goto n
g:if v!=0{d=v
goto b
}
goto r
p:bd= *_f64(a,uint32(l))
i=bd
goto d
q:bc= *_i64(a,uint32(l))
i=base.F64_convert_i64_s(bc)
goto d
s:j=float64(0)
goto h
t:V=0
aj=float64(0)
goto v
w:Fn22918(m,h)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto x
z:f=8953956
goto c
y:f=8953370
goto c
}
func Fn24078(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){a:=m.M
var bw,bx,by,P,bz,c,d,aq,f,o,bA,z,b,e,bB,Q int32
var ar,A,bC,R,bD,as,bE,p,k,bF,bG,bH,at,bI,bJ,S int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,T,au,av,aw int32
var q,bW,ax,bX,bY,g,h,U,ay,az,aA,V,aB,r,aC,B int32
var aD,W,aE,aF,X,C,aG,aH,aI,aJ,aK,aL,bZ,aM,i,b0 int32
var D,b1,j,b2,b3,b4,aN,aO,aP,Y,aQ,b5,aR,Z,b6,b7 int32
var b8,E,aS,aa,aT,aU,aV,b9,ca,ab,ac,ad,aW,aX,cb,s int32
var aY,cc,cd,aZ,ae,a0,ce,cf,a1,cg,ch,ci,F,cj,ck,cl int32
var cm,cn,co,cp,cq,l,cr,cs,ct,a2,cu,G,a3,cv,a4,t int32
var af,a5,a6,ag,a7,cw,a8,a9,u,cx,cy,ah,ba,cz,v,bb int32
var bc,H,cA,bd,be,bf,bg,cB,cC,w,I,cD,bh,J,cE,K int32
var cF,ai,aj,ak,cG,cH,bi,bj,cI,cJ,bk,al,bl,bm,x,bn int32
var cK,cL,cM,am,cN,cO,an,bo,cP,L,cQ,cR,cS,cT,cU,cV int32
var cW,N int32
var n,cX,cY,cZ,bp,bq,br,bs,ao,O,bt,y,ap,bu,bv,c0 int64
_,_=bO,bQ
bw=m.G0
bx=m.G4
if bw-bx<65536{goto v
}
by=m.G0
P=by-32
m.G0=P
bz= *_i32(a,uint32(l0)+44)
if bz!=0{N=P
goto g
}
c=l0
d=l1
n=l3
aq=base.B2i32(l2==0)
f=P
o=l1+80
w:bA= *_i32(a,uint32(d)+72)
z=int32(*_u16(a,uint32(bA)+4))
*_i32(a,uint32(f)+28)=0
b=o+z*104
if aq&1!=0{goto i
}
e= *_i32(a,uint32(b)+68)
if e==0{goto i
}
bB= *_i32(a,uint32(b)+4)
Q=bB&2
if Q==0{goto x
}
y:aY=0
cc= *_i32(a,uint32(e)+16)
if cc!=0{ae=aY
goto j
}
cZ= *_i64(a,uint32(e)+32)
if cZ<=n{ae=aY
goto j
}
Fn24088(m,c,e,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
aZ= *_i32(a,uint32(c)+44)
if aZ==0{goto y
}
ae=aZ
j:a0= *_i32(a,uint32(e)+24)
ce= *_i32(a,uint32(b)+8)
if ce<=a0{a1=ae
goto k
}
*_i32(a,uint32(b)+8)=a0+1
Fn24089(m,c,b)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
c:ci= *_i32(a,uint32(b)+12)
if ci==0{goto h
}
bp= *_i64(a,uint32(b)+88)
if Q!=0{goto z
}
if bp<n{goto l
}
l=0
d:if l!=0{goto h
}
cr= *_i32(a,uint32(f)+28)
if cr==0{goto A
}
h:cs= *_i32(a,uint32(d)+52)
ah=cs+z
B:if ah<2{goto m
}
ba=ah
C:cz= *_i32(a,uint32(c)+44)
if cz!=0{goto m
}
v=int32(uint32(ba)>>1)
bb= *_i32(a,uint32(d)+72)
bc=2
H=bb+v<<(uint(bc)%32)
cA= *_i32(a,uint32(d)+52)
bd=base.I32_div_s(cA,bc)
if bd<=v{goto D
}
bg=bb+v<<3
cB=int32(*_u16(a,uint32(bg)+4))
cC=int32(*_u16(a,uint32(bg)))
w=cB
I=cC
E:cD=0
*_u8(a,uint32(H)+2)=uint8(cD)
bh=d+80
J=bh+I*104
cE= *_i32(a,uint32(J)+12)
if cE!=0{goto F
}
bm=w
G: *_u16(a,uint32(H))=uint16(bm)
x=0
n:if x!=0{goto H
}
am=v
I:if 1<am{ba=am
goto C
}
m:cN= *_i32(a,uint32(d)+72)
cO=int32(*_u16(a,uint32(cN)+4))
an=o+cO*104
c0= *_i64(a,uint32(an)+88)
*_i64(a,uint32(d)+64)=c0
bo= *_i32(a,uint32(an)+12)
cP=base.B2i32(bo==0)
*_u8(a,uint32(d)+16)=uint8(cP)
if bo==0{N=f
goto g
}
L=an
o:cQ=int32(*_u8(a,uint32(d)+60))
if cQ!=0{goto J
}
p:cS=Fn24091(m,d)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if cS!=0{goto q
}
cU= *_i32(a,uint32(d)+48)
m.T0[cU].(func(*base.Module,int32,int32))(m,d,L)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
N=f
g:m.G0=N+32
return
v:base.Wasm_trap_unreachable()
for{}
K:N=f
goto g
A:br= *_i64(a,uint32(b)+88)
bs= *_i64(a,uint32(d)+64)
if br==bs{goto L
}
a2=base.B2i32(br<bs)
cu= *_i32(a,uint32(d)+56)
if a2!=cu{L=b
goto o
}
G=a2
M:if G!=0{goto N
}
ao=9223372036854775807
O: *_i64(a,uint32(d)+64)=ao
a3= *_i32(a,uint32(d)+72)
cv= *_i32(a,uint32(d)+52)
a4=cv+z
t=b
af=a4
a5=z^1
O=ao
P:a6=2
ag=base.I32_div_s(af,a6)
a7=a3+ag<<(uint(a6)%32)
cw=int32(*_u8(a,uint32(a7)+2))
if cw==0{u=t
ap=O
goto r
}
bt= *_i64(a,uint32(t)+88)
a8=o+a5*104
y= *_i64(a,uint32(a8)+88)
if bt==y{ah=a4
goto B
}
if base.B2i32(bt<y)!=G{goto Q
}
a9=a8
R: *_i64(a,uint32(d)+64)=y
u=a9
ap=y
r:cx=base.I32_div_s(u-o,int32(104))
*_u16(a,uint32(a7))=uint16(cx)
if af&-2==2{L=u
goto o
}
cy=int32(*_u16(a,uint32(a3+(ag^1)<<2)))
t=u
af=ag
a5=cy
O=ap
goto P
i:co= *_i32(a,uint32(b)+36)
m.T0[co].(func(*base.Module,int32,int32,int32))(m,c,b,f+28)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *_i32(a,uint32(b)+12)
l=base.B2i32(cq==0)
goto d
k:if a1!=0{goto c
}
cg= *_i32(a,uint32(b)+36)
m.T0[cg].(func(*base.Module,int32,int32,int32))(m,c,b,0)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto c
x:ar= *_i32(a,uint32(b)+8)
A=0
bC= *_i32(a,uint32(e)+16)
if bC!=0{p=A
k=ar
goto e
}
cX= *_i64(a,uint32(e)+32)
if n<=cX{p=A
k=ar
goto e
}
S:R= *_i32(a,uint32(e)+24)
Fn24084(m,c,e,0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
as= *_i32(a,uint32(c)+44)
if as!=0{goto T
}
bE= *_i32(a,uint32(e)+16)
if bE!=0{p=A
k=R
goto e
}
cY= *_i64(a,uint32(e)+32)
if cY<n{goto S
}
p=A
k=R
e:bF= *_i32(a,uint32(b)+8)
if k<=bF{a1=p
goto k
}
bG= *_i32(a,uint32(b))
bH= *_i32(a,uint32(bG)+8)
if bH<k{goto U
}
S= *_i32(a,uint32(b)+16)
if S!=0{goto V
}
W: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+8)=k-1
X:bU= *_i32(a,uint32(c)+44)
if bU!=0{goto c
}
Fn24085(m,c,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
T= *_i32(a,uint32(b)+12)
if T==0{goto c
}
au= *_i32(a,uint32(T))
av=int32(*_u16(a,uint32(au)))
aw=8
q=(av<<(uint(aw)%32)|int32(uint32(av)>>(uint(aw)%32)))&65535
if q==0{goto X
}
if 4<=uint32(q){goto Y
}
Z: *_i32(a,uint32(c)+44)=267
ax= *_i32(a,uint32(c))
bX= *_i32(a,uint32(ax)+12)
*_i32(a,uint32(f)+16)=bX
Fn24032(m,ax,9593061,f+16)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto c
T:p=as
k=R
goto e
a:return
U: *_i32(a,uint32(c)+44)=267
at= *_i32(a,uint32(c))
bI= *_i32(a,uint32(at)+12)
*_i32(a,uint32(f))=bI
Fn24032(m,at,9593061,f)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto c
V:bK= *(*int32)(unsafe.Add(a,_consts[128]))
if bK!=0{goto aa
}
ab:bS= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[bS].(func(*base.Module,int32))(m,S)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
goto W
aa:bL= *(*int32)(unsafe.Add(a,_consts[130]))
bM=m.T0[bL].(func(*base.Module,int32)int32)(m,S)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=28166848
bP= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=bP-bM
bQ=28166884
bR= *(*int32)(unsafe.Add(a,_consts[132]))
*(*int32)(unsafe.Add(a,_consts[132]))=bR-1
goto ab
ac:g=q+au
h=b+88
U=int32(*_i8(a,uint32(g)))
if 0<=U{goto ad
}
ay=255
az=U&ay
aA=int32(*_i8(a,uint32(g)+1))
V=aA&ay
if 0<=aA{goto ae
}
aB=int32(*_i8(a,uint32(g)+2))
r=(aB&127|az<<14)&2080895
if 0<=aB{goto af
}
aC=int32(*_i8(a,uint32(g)+3))
B=(V<<14|aC&127)&2080895
if 0<=aC{goto ag
}
aD=int32(*_u8(a,uint32(g)+4))
W=aD|r<<14
aE=base.I32_extend8_s(aD)
if 0<=aE{goto ah
}
aF=int32(*_i8(a,uint32(g)+5))
X=aF&255|B<<14
C=B|r<<7
if 0<=aF{goto ai
}
aG=int32(*_i8(a,uint32(g)+6))
aH=aG&255|W<<14
if 0<=aG{goto aj
}
aJ=int32(*_i8(a,uint32(g)+7))
aK=aJ&255|X<<14
aL=aH&2080895
if 0<=aJ{goto ak
}
bZ=int32(*_u8(a,uint32(g)+8))
aM=15
*_i64(a,uint32(h))=base.I64_extend_i32_u(aK<<8&532709120|(bZ|aL<<(uint(aM)%32)))|base.I64_extend_i32_u(int32(uint32(aE)>>3)&aM|C<<4)<<32
i=9
b: *_i64(a,uint32(b)+24)=base.I64_extend_i32_u(i+q)
b0=m.G0
D=b0-16
m.G0=D
b1= *_i32(a,uint32(c)+44)
if b1==0{goto al
}
am:m.G0=D+16
goto c
Y:bW= *_i32(a,uint32(T)+8)
if q<bW{goto ac
}
goto Z
ad: *_i64(a,uint32(h))=base.I64_extend_i32_u(U)&255
i=1
goto b
ae: *_i64(a,uint32(h))=base.I64_extend_i32_u(az<<7&16256|V)
i=2
goto b
af: *_i64(a,uint32(h))=base.I64_extend_i32_u(r|V<<7&16256)
i=3
goto b
ag: *_i64(a,uint32(h))=base.I64_extend_i32_u(B|r<<7)
i=4
goto b
ah: *_i64(a,uint32(h))=base.I64_extend_i32_u(W|B<<7)|base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
i=5
goto b
ai: *_i64(a,uint32(h))=base.I64_extend_i32_u(X|W<<7&266354560)|base.I64_extend_i32_u(int32(uint32(C)>>18))<<32
i=6
goto b
aj:aI=7
*_i64(a,uint32(h))=base.I64_extend_i32_u(aH&-266354561|X<<(uint(aI)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(C)>>11))<<32
i=aI
goto b
ak: *_i64(a,uint32(h))=base.I64_extend_i32_u(aK&-266354561|aL<<7)|base.I64_extend_i32_u(int32(uint32(C)>>4))<<32
i=8
goto b
al:j= *_i32(a,uint32(b)+24)
b2= *_i32(a,uint32(c))
b3= *_i32(a,uint32(b2)+68)
if b3==1{goto an
}
b7= *_i32(a,uint32(b)+12)
b8= *_i32(a,uint32(b7))
E=b8+j
aS=int32(*_i8(a,uint32(E)))
aa=aS&255
if 0<=aS{goto ao
}
aT=int32(*_i8(a,uint32(E)+1))
aU=aT&255
if 0<=aT{goto ap
}
aV=int32(*_i8(a,uint32(E)+2))
if 0<=aV{goto aq
}
b9=Fn24086(m,E,D+8)
a=m.M
ca= *_i32(a,uint32(D)+8)
ab=b9
ac=ca&2147483647
s:ad=ac
aW=ab+j
ar:aX=1
*_i32(a,uint32(b)+96)=int32(uint32(ad)>>(uint(aX)%32))
cb=ad&aX
*_u8(a,uint32(b)+100)=uint8(cb)
s=aW
f: *_i64(a,uint32(b)+24)=base.I64_extend_i32_s(s)
goto am
an:b4=0
*_u8(a,uint32(b)+100)=uint8(b4)
*_i32(a,uint32(b)+96)=1
aN= *_i32(a,uint32(b)+52)
aO= *_i32(a,uint32(b)+12)
aP= *_i32(a,uint32(aO)+8)
if aN<aP{goto as
}
Y=aP
at:if Y<=j{goto au
}
aQ= *_i32(a,uint32(aO))
b5=int32(*_u8(a,uint32(aQ+j)))
if b5!=0{goto av
}
aR=1
*_u8(a,uint32(b)+100)=uint8(aR)
Z=j+aR
if Y<=Z{goto t
}
b6=int32(*_u8(a,uint32(Z+aQ)))
if b6!=0{goto t
}
*_i32(a,uint32(b)+96)=1
s=j+2
goto f
as:Y=aN
goto at
au:s=j
goto f
av:s=j
goto f
t: *_i32(a,uint32(b)+96)=0
s=Z
goto f
ao:ad=aa
aW=j+1
goto ar
ap:ab=2
ac=aa<<7&16256|aU
goto s
aq:ab=3
ac=aU<<7&16256|aa<<14&2080768|aV
goto s
l:F=0
cj= *_i32(a,uint32(c)+44)
if cj!=0{l=F
goto d
}
aw:ck= *_i32(a,uint32(b)+36)
m.T0[ck].(func(*base.Module,int32,int32,int32))(m,c,b,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(b)+12)
if cm==0{goto h
}
bq= *_i64(a,uint32(b)+88)
if Q==0{goto ax
}
if bq<=n{l=F
goto d
}
ay:cn= *_i32(a,uint32(c)+44)
if cn==0{goto aw
}
l=F
goto d
z:if n<bp{goto l
}
l=0
goto d
ax:if bq<n{goto ay
}
l=F
goto d
L:ct= *_i32(a,uint32(d)+56)
G=ct
goto M
N:ao=int64(-9223372036854775807-1)
goto O
Q:if G!=base.B2i32(O<y){u=t
ap=O
goto r
}
a9=t
goto R
D:be=1
bf=(v-bd)<<(uint(be)%32)
w=bf|be
I=bf
goto E
F:K=bh+w*104
cF= *_i32(a,uint32(K)+12)
if cF==0{goto az
}
ai= *_i32(a,uint32(J)+76)
aj= *_i32(a,uint32(K)+76)
if ai<aj{goto aA
}
ak=aj
aB:if 0<ak{goto aC
}
aD:bj=ai-aj
if bj!=0{al=bj
goto u
}
cI=1
*_u8(a,uint32(H)+2)=uint8(cI)
bu= *_i64(a,uint32(J)+88)
bv= *_i64(a,uint32(K)+88)
if bu==bv{goto aE
}
cJ= *_i32(a,uint32(d)+56)
if cJ==base.B2i32(bv<bu){goto aF
}
bk=1
aG:al=bk
u:if al<0{goto aH
}
bl=w
aI:bm=bl
goto G
az: *_u16(a,uint32(H))=uint16(I)
x=0
goto n
aA:ak=ai
goto aB
aC:cG= *_i32(a,uint32(J)+72)
cH= *_i32(a,uint32(K)+72)
bi=Fn37983(m,cG,cH,ak)
a=m.M
if bi!=0{al=bi
goto u
}
goto aD
aE:x=w
goto n
aF:bk= -1
goto aG
aH:bl=I
goto aI
H:bn=o+x*104
cK= *_i32(a,uint32(bn)+36)
m.T0[cK].(func(*base.Module,int32,int32,int32))(m,c,bn,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM= *_i32(a,uint32(d)+52)
am=cM+x
goto I
q:cW= *_i32(a,uint32(c)+44)
if cW==0{aq=1
goto w
}
goto K
J:cR= *_i32(a,uint32(L)+96)
if cR==0{goto q
}
goto p
goto p
}
func Fn24240(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var al,am,i,c,G,H,an,t,ao,l,u,ap,aq,I,ar,d int32
var v,J,as,at,K,au,av,aw,L,n,N,ax,ay,o,az,aA int32
var aB,aC,aD,aE,b,w,aF,O,aG,x,aH,aI,aJ,P,aK,y int32
var aL,p,e,aM,aN,Q,aO,R,aP,aQ,aR,z,aS,aT,q,aU int32
var S,A,aV,T,aW,f,U,B,h,V,aX,aY,W,C,aZ,a0 int32
var g,a1,X,r,Y,j,Z,aa,D,ab,ac,E,ad,a2,ae,a3 int32
var af,a4,ag,a5,a6,a7,s,ah,k,a8,a9,ba,bb,bc,bd,be int32
var bf,bg,bh,bi,bj,ai,F,bk,bl,bm,aj int32
var bn,bo,bp,bq,br,bs,bt,bu,bv,ak,bw,bx,by,bz,bA,bB int64
var bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL int64
_,_,_,_=as,aD,be,bg
al=m.G0
am=m.G4
if al-am<65536{goto g
}
i=m.G0
c=i+ -64
m.G0=c
G=0
*_i32(a,uint32(c))=G
H=Fn24230(m,l0,1,G,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if H!=0{f=H
goto b
}
t=Fn24228(m,l0,l1,i+-60,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if t!=0{n=t
goto d
}
l= *_i32(a,uint32(c)+4)
if l==0{n=t
goto d
}
u= *_i32(a,uint32(l)+24)
ap=int32(*_u8(a,uint32(u)+2))
aq=int32(*_u8(a,uint32(u)+3))
I=ap<<8|aq
if I!=0{goto h
}
i:as=Fn24232(m,l0,l)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f=267
b:U= *_i32(a,uint32(l0)+68)
if U!=0{goto j
}
F=f
k:bk= *_i32(a,uint32(c))
bl=Fn24232(m,l0,bk)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
m.G0=c- -64
if F!=0{goto l
}
aj=bl
m:return aj
g:base.Wasm_trap_unreachable()
for{}
a:return 0
d:if n!=0{f=n
goto b
}
N= *_i32(a,uint32(l0)+92)
ax=Fn23021(m,N,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto e
}
o= *_i32(a,uint32(N)+100)
az=int32(*_u8(a,uint32(o)+17))
if az&144!=0{goto n
}
aB=4
*_u16(a,uint32(o)+16)=uint16(aB)
*_i64(a,uint32(o))=l1
e:aC= *_i32(a,uint32(l0)+92)
aD=Fn22901(m,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b= *_i32(a,uint32(l0)+92)
if b==0{goto f
}
w= *_i32(a,uint32(b))
bv= *_i64(a,uint32(b)+136)
if 0<bv{goto o
}
p:O=Fn22911(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
x=0
*_i32(a,uint32(b)+36)=x
aH=1
*_u8(a,uint32(b)+151)=uint8(aH)
ak=0
*_i64(a,uint32(b)+40)=ak
aI=65282
*_u16(a,uint32(b)+148)=uint16(aI)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=ak
*_i32(a,uint32(b)+48)=x
if O==x{goto q
}
r:P=Fn22912(m,w,O)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if P!=0{f=P
goto b
}
f:y=0
aL= *_i32(a,uint32(l0)+28)
if aL<=y{f=y
goto b
}
p= *_i32(a,uint32(c))
e= *_i32(a,uint32(p)+24)
aM=int32(*_u8(a,uint32(e)+2))
aN=int32(*_u8(a,uint32(e)+3))
if aM<<8|aN!=1{f=y
goto b
}
*_i32(a,uint32(c)+8)=0
bw=int64(*_u8(a,uint32(e+11)))
bx=int64(*_u8(a,uint32(e+5)))
by=int64(*_u8(a,uint32(e+4)))
bz=int64(*_u8(a,uint32(e+6)))
bA=int64(*_u8(a,uint32(e+7)))
bB=int64(*_u8(a,uint32(e+8)))
bC=int64(*_u8(a,uint32(e+9)))
bD=int64(*_u8(a,uint32(e+10)))
Q=Fn24230(m,l0,bw+(bx<<48|by<<56|bz<<40|bA<<32|bB<<24|bC<<16|bD<<8),p,i+-56)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
R= *_i32(a,uint32(c)+8)
if Q==0{goto s
}
z=Q
t:aS=Fn24232(m,l0,R)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if z!=0{goto u
}
q=aS
v:if q!=0{f=q
goto b
}
aU= *_i32(a,uint32(l0)+28)
S=1
A=aU-S
*_i32(a,uint32(l0)+28)=A
aV= *_i32(a,uint32(p)+24)
T=8
aW=A<<(uint(T)%32)|int32(uint32(A&65280)>>(uint(T)%32))
*_u16(a,uint32(aV))=uint16(aW)
*_i32(a,uint32(p)+20)=S
f=q
goto b
w:K=Fn24251(m,l0,l,v,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn24232(m,l0,l)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if K!=0{goto x
}
L=av
y:n=L
goto d
h:ar=int32(*_u8(a,uint32(l0)+23))
d=u
v=0
z:bn=int64(*_u8(a,uint32(d+11)))
bo=int64(*_u8(a,uint32(d+5)))
bp=int64(*_u8(a,uint32(d+4)))
bq=int64(*_u8(a,uint32(d+6)))
br=int64(*_u8(a,uint32(d+7)))
bs=int64(*_u8(a,uint32(d+8)))
bt=int64(*_u8(a,uint32(d+9)))
bu=int64(*_u8(a,uint32(d+10)))
if bn+(bo<<48|bp<<56|bq<<40|br<<32|bs<<24|bt<<16|bu<<8)==l1{goto w
}
J=v+1
if I!=J{d=d+ar
v=J
goto z
}
goto i
x:L=K
goto y
n:Fn22916(m,o,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto e
o:Fn22910(m,w,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto p
q:aJ=int32(*_u8(a,uint32(w)+87))
if aJ==0{goto f
}
goto r
s:aP= *_i32(a,uint32(l0)+28)
aQ=Fn24252(m,l0,R,aP-1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
z=aQ
goto t
u:q=z
goto v
j:B=f
h=U
A:if B!=0{k=B
goto c
}
V= *_i32(a,uint32(h)+24)
aX=int32(*_u8(a,uint32(V)+2))
aY=int32(*_u8(a,uint32(V)+3))
W=aX<<8|aY
if W==0{goto B
}
C=0
C:aZ= *_i32(a,uint32(h)+24)
a0=int32(*_u8(a,uint32(l0)+23))
g=aZ+C*a0
bE=int64(*_u8(a,uint32(g+5)))
bF=int64(*_u8(a,uint32(g+4)))
bG=int64(*_u8(a,uint32(g+6)))
bH=int64(*_u8(a,uint32(g+7)))
bI=int64(*_u8(a,uint32(g+8)))
bJ=int64(*_u8(a,uint32(g+9)))
bK=int64(*_u8(a,uint32(g+10)))
bL=int64(*_u8(a,uint32(g+11)))
*_i64(a,uint32(c)+8)=bE<<48|bF<<56|bG<<40|bH<<32|bI<<24|bJ<<16|bK<<8+bL
a1=int32(*_u8(a,uint32(l0)+21))
X=0
r=X
Y=X
D:j=8
Z=i+ -56+r
aa=r+(g+12)
D= *_i32(a,uint32(aa))
ab=16
ac= -16711936
*_i32(a,uint32(Z+j))=int32(uint32((D^base.I32_rotr(D,ab))&ac)>>(uint(j)%32))^base.I32_rotr(D,j)
E= *_i32(a,uint32(aa+4))
*_i32(a,uint32(Z+12))=int32(uint32((E^base.I32_rotr(E,ab))&ac)>>(uint(j)%32))^base.I32_rotr(E,j)
ad=Y+2
if uint32(ad)<uint32(a1){r=r+j
Y=ad
goto D
}
a2= *_i32(a,uint32(h)+8)
ae=Fn24241(m,l0,i+-56,a2,i+-4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if ae!=0{k=ae
goto c
}
af= *_i32(a,uint32(c)+60)
a4= *_i32(a,uint32(h)+8)
ag=Fn24242(m,l0,af,i+-56,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn24232(m,l0,af)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if ag!=0{goto E
}
s=a6
F:if s!=0{k=s
goto c
}
ah=C+1
if uint32(ah)<uint32(W){C=ah
goto C
}
k=s
c:a8= *_i32(a,uint32(h)+28)
*_i32(a,uint32(l0)+68)=a8
a9= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=a9-1
ba= *(*int32)(unsafe.Add(a,_consts[128]))
if ba!=0{goto G
}
H:bi= *(*int32)(unsafe.Add(a,_consts[129]))
m.T0[bi].(func(*base.Module,int32))(m,h)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
ai= *_i32(a,uint32(l0)+68)
if ai!=0{B=k
h=ai
goto A
}
F=k
goto k
B:k=0
goto c
E:s=ag
goto F
G:bb= *(*int32)(unsafe.Add(a,_consts[130]))
bc=m.T0[bb].(func(*base.Module,int32)int32)(m,h)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=28166848
bf= *(*int32)(unsafe.Add(a,_consts[131]))
*(*int32)(unsafe.Add(a,_consts[131]))=bf-bc
bg=28166884
bh= *(*int32)(unsafe.Add(a,_consts[132]))
*(*int32)(unsafe.Add(a,_consts[132]))=bh-1
goto H
l:aj=F
goto m
}
func Fn24364(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ah,ai,aj,b,ak,al,c,am,an,r,E,ao,ap,aq,ar,as int32
var F,at,au,av,aw,ax,ay,az,s,aA,aB,G,aC,aD,aE,aF int32
var aG,aH,H,I,aI,aJ,aK,t,aL,aM,aN,aO,aP,g,J,aQ int32
var aR,aS,aT,aU,K,aV,aW,aX,aY,h,l,aZ,a0,u,L,N int32
var e,i,v,a1,O,P,Q,R,a2,a3,a4,a5,S,w,n,a6 int32
var a7,a8,a9,ba,bb,bc,j,x,T,U,bd,be,bf,V,bg,bh int32
var bi,bj,W,bk,bl,bm,bn,bo,y,bp,bq,br,X,bs,bt,bu int32
var bv,bw,bx,by,z,Y,Z,f,k,A,bz,aa,ab,ac,ad,bA int32
var bB,bC,bD,bE,ae,B,o,bF,bG,bH,bI,d int32
var af,p,C,bJ,bK,D,q,ag,bL,bM int64
_,_=a4,ba
ah=m.G0
ai=m.G4
if ah-ai<65536{goto p
}
aj=m.G0
b=aj-624
m.G0=b
ak=int32(*_u8(a,uint32(l0)+17))
if ak&1!=0{goto q
}
c= *_i32(a,uint32(l0)+8)
am=0
*_u8(a,uint32(l2))=uint8(am)
af= *_i64(a,uint32(l1)+760)
if af<=0{goto r
}
p=af
s:an=Fn24802(m,l1)
a=m.M
C=Fn24396(m,l1,an)
a=m.M
if base.B2i32(C!=0)&base.B2i32(C<p)!=0{goto t
}
r=l1+1096
Fn25425(m,r)
a=m.M
E=c+264
bJ= *_i64(a,uint32(r))
bK= *_i64(a,uint32(E))
D=bJ-bK
if 9223372036854774<D{goto u
}
if D< -9223372036854774{goto v
}
ao= *_i32(a,uint32(r)+8)
ap= *_i32(a,uint32(E)+8)
aq=base.I32_div_s(ao-ap,int32(1000))
q=base.I64_extend_i32_s(aq)+D*1000
j:if p==q{goto w
}
ag=p-q
x:if 0<=ag{goto y
}
w:Fn24486(m,l1,8519465,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=12
b:m.G0=b+624
return d
p:base.Wasm_trap_unreachable()
for{}
k:d=0
goto b
q:al=1
*_u8(a,uint32(l2))=uint8(al)
goto k
r:p=60000
goto s
y:as=int32(*_u8(a,uint32(l1)+1075))
if as&64==0{goto g
}
F= *_i32(a,uint32(l1)+2064)
if F!=0{goto z
}
A:au= *_i32(a,uint32(l0))
av= *_i32(a,uint32(au)+8)
if av<=0{goto g
}
aw= *_i32(a,uint32(c)+160)
ax=int32(*_u16(a,uint32(c)+258))
*_i32(a,uint32(b)+88)=ax
*_i32(a,uint32(b)+84)=c+210
*_i32(a,uint32(b)+80)=aw
Fn24491(m,l1,l0,9094572,b+80)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g:az= *_i32(a,uint32(c)+160)
s=Fn24986(m,az,-1,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=int32(*_u8(a,uint32(l1)+1075))
if aB&64==0{goto h
}
G= *_i32(a,uint32(l1)+2064)
if G!=0{goto B
}
C:aD= *_i32(a,uint32(l0))
aE= *_i32(a,uint32(aD)+8)
if aE<=0{goto h
}
*_i32(a,uint32(b)+64)=s
Fn24491(m,l1,l0,8433051,b- -64)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
h:if s== -1{goto D
}
aH= *_i32(a,uint32(l1)+1072)
H=aH&1073741824
if s&1!=0{goto E
}
g=0
if H==g{d=g
goto b
}
J= *_i32(a,uint32(l1)+2064)
if J!=0{goto F
}
G:aR= *_i32(a,uint32(l0))
aS= *_i32(a,uint32(aR)+8)
if aS<=0{d=g
goto b
}
Fn24491(m,l1,l0,8505361,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d=g
goto b
t:ag=C
goto x
u:q=9223372036854775807
goto j
v:q=int64(-9223372036854775807-1)
goto j
a:return 0
z:at= *_i32(a,uint32(F)+4)
if at<=0{goto g
}
goto A
B:aC= *_i32(a,uint32(G)+4)
if aC<=0{goto h
}
goto C
D:Fn24486(m,l1,8519426,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
d=10
goto b
H:aU=int32(*_u8(a,uint32(l1)+1075))
if aU&64==0{goto l
}
K= *_i32(a,uint32(l1)+2064)
if K!=0{goto I
}
J:Fn24489(m,l1,8654294,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
l:aX=int32(*_u8(a,uint32(c)+317))
aY=aX&249|4
*_u8(a,uint32(c)+317)=uint8(aY)
h= *_i32(a,uint32(c)+160)
if h== -1{goto m
}
l= *_i32(a,uint32(l0)+12)
if l!=0{goto K
}
L:ba=Fn14042(m,h)
a=m.M
m: *_i32(a,uint32(c)+160)=t
bb= *_i32(a,uint32(l0)+12)
bc=int32(*_i8(a,uint32(l0)+16))
*_i32(a,uint32(bb+bc<<2+216))=t
j= *_i32(a,uint32(l0)+8)
x=0
*_u16(a,uint32(j)+256)=uint16(x)
*_u8(a,uint32(j)+164)=uint8(x)
T=128
*_i32(a,uint32(b)+492)=T
U=b+496
base.MemoryFill(m,U,x,T)
bd= *_i32(a,uint32(j)+160)
be=Fn14028(m,bd,U,b+492)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto M
}
bj= *_i32(a,uint32(b)+492)
W=Fn24365(m,b+496,bj,j+164,j+256)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if W==0{goto n
}
*_i32(a,uint32(b)+32)=W
Fn24486(m,l1,9099917,b+32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
n:Fn24352(m,l0,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=int32(*_u8(a,uint32(c)+317))
bo=bn|16
*_u8(a,uint32(c)+317)=uint8(bo)
y=l1+1096
Fn25425(m,y)
a=m.M
bL= *_i64(a,uint32(y)+8)
*_i64(a,uint32(c)+288)=bL
bM= *_i64(a,uint32(y))
*_i64(a,uint32(c)+280)=bM
bp=int32(*_u8(a,uint32(l0)+17))
bq=bp|1
*_u8(a,uint32(l0)+17)=uint8(bq)
br=int32(*_u8(a,uint32(l1)+1075))
if br&64==0{goto i
}
X= *_i32(a,uint32(l1)+2064)
if X!=0{goto N
}
O:bt= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(bt)+8)
if bu<=0{goto i
}
bv= *_i32(a,uint32(c)+160)
bw=int32(*_u16(a,uint32(c)+256))
*_i32(a,uint32(b)+24)=bw
*_i32(a,uint32(b)+20)=c+164
*_i32(a,uint32(b)+16)=bv
Fn24491(m,l1,l0,9534035,b+16)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
i:by= *_i32(a,uint32(l1)+368)
if by!=0{goto P
}
Q:bI=1
*_u8(a,uint32(l2))=uint8(bI)
goto k
E:if H==0{goto o
}
I= *_i32(a,uint32(l1)+2064)
if I!=0{goto R
}
S:Fn24489(m,l1,8654140,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
o: *_i32(a,uint32(b)+92)=128
aK= *_i32(a,uint32(c)+160)
t=Fn14025(m,aK,b+96,b+92,24576)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if t!= -1{goto H
}
aM= *(*int32)(unsafe.Add(a,_consts[67]))
aN=Fn25408(m,aM,b+224,256)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b))=aN
Fn24486(m,l1,8622062,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d=10
goto b
R:aI= *_i32(a,uint32(I)+4)
if aI<=0{goto o
}
goto S
F:aQ= *_i32(a,uint32(J)+4)
if aQ<=0{d=g
goto b
}
goto G
I:aV= *_i32(a,uint32(K)+4)
if aV<=0{goto l
}
goto J
K:aZ= *_i32(a,uint32(l)+264)
if aZ!=0{goto T
}
Fn24762(m,l1,h)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto L
T:Fn24762(m,l1,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
u=b+224
L=0
N=16386
*_u16(a,uint32(u)+4)=uint16(L)
if l1==0{goto c
}
e= *_i32(a,uint32(l1)+20)
if e==0{goto c
}
i=int32(*_u16(a,uint32(e)+84))
if i==0{goto U
}
v=i<<1
V:a1=int32(*_u16(a,uint32(v+(e+84))))
if N==a1{goto c
}
O=v-2
if O!=0{v=O
goto V
}
if 14<uint32(i){goto c
}
P=i
W:Q=1
*_u16(a,uint32(e+P<<(uint(Q)%32))+86)=uint16(N)
*_i32(a,uint32(u))=e
R=i+Q
*_u16(a,uint32(e)+84)=uint16(R)
*_u16(a,uint32(u)+4)=uint16(R)
c:a2= *_i32(a,uint32(l)+268)
a3= *_i32(a,uint32(l)+264)
a4=m.T0[a3].(func(*base.Module,int32,int32)int32)(m,a2,h)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
S=b+224
w=int32(*_u16(a,uint32(S)+4))
if w==0{goto d
}
n= *_i32(a,uint32(S))
if n==0{goto d
}
a6= *_i32(a,uint32(n))
if a6!=764702{goto d
}
a7=int32(*_u16(a,uint32(n)+84))
if uint32(a7)<uint32(w){goto d
}
a8=w-1
*_u16(a,uint32(n)+84)=uint16(a8)
d:goto m
U:P=L
goto W
M:V= *(*int32)(unsafe.Add(a,_consts[67]))
bg=Fn25408(m,V,b+224,256)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b)+52)=bg
*_i32(a,uint32(b)+48)=V
Fn24486(m,l1,8631106,b+48)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto n
N:bs= *_i32(a,uint32(X)+4)
if bs<=0{goto i
}
goto O
P:z=b+224
Y=0
Z=16396
*_u16(a,uint32(z)+4)=uint16(Y)
if l1==0{goto e
}
f= *_i32(a,uint32(l1)+20)
if f==0{goto e
}
k=int32(*_u16(a,uint32(f)+84))
if k==0{goto X
}
A=k<<1
Y:bz=int32(*_u16(a,uint32(A+(f+84))))
if Z==bz{goto e
}
aa=A-2
if aa!=0{A=aa
goto Y
}
if 14<uint32(k){goto e
}
ab=k
Z:ac=1
*_u16(a,uint32(f+ab<<(uint(ac)%32))+86)=uint16(Z)
*_i32(a,uint32(z))=f
ad=k+ac
*_u16(a,uint32(f)+84)=uint16(ad)
*_u16(a,uint32(z)+4)=uint16(ad)
e:bA= *_i32(a,uint32(l1)+372)
bB= *_i32(a,uint32(c)+160)
bC= *_i32(a,uint32(l1)+368)
bD=m.T0[bC].(func(*base.Module,int32,int32,int32)int32)(m,bA,bB,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ae=b+224
B=int32(*_u16(a,uint32(ae)+4))
if B==0{goto f
}
o= *_i32(a,uint32(ae))
if o==0{goto f
}
bF= *_i32(a,uint32(o))
if bF!=764702{goto f
}
bG=int32(*_u16(a,uint32(o)+84))
if uint32(bG)<uint32(B){goto f
}
bH=B-1
*_u16(a,uint32(o)+84)=uint16(bH)
f:if bD!=0{d=42
goto b
}
goto Q
X:ab=Y
goto Z
}
func Fn24592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,a1,h,a2,b,a3,S,k,u,D,T,E,a4,U,V,W int32
var v,X,Y,w,a5,a6,a7,a8,l,a9,ba,Z,aa,bb,bc,bd int32
var be,bf,ab,ac,c,x,i,bg,bh,n,ad,ae,af,ag,bi,bj int32
var g,y,j,ah,ai,bk,bl,bm,F,e,bn,bo,aj,ak,bp,al int32
var am,an,G,ao,ap,aq,bq,ar,H,as,at,br,au,av,aw,bs int32
var bt,bu,bv,bw,bx,ax,by,ay,bz,bA,o,az,bB,bC,p,q int32
var d,r,bD,bE,bF,aA,aB,bG,aC,aD,aE,I,aF,aG,aH,bH int32
var aI,J,aJ,aK,bI,aL,aM,aN,bJ,bK,bL,bM,aO,bN,aP,bO int32
var bP,bQ,bR,bS,aQ,K,z,aR,L,bT,aS,aT,aU,A,aV,aW int32
var B,bU,bV,bW,bX,aX,bY,bZ,b0,b1,C,b2,aY,aZ,b3,a0 int32
var N,b4,b5,O,b6,b7,P,b8,b9,ca,cb,cc,Q,cd,s,t int32
var ce,f int32
R=0
a1=m.G0
h=a1-16
m.G0=h
a2=int32(*_u8(a,uint32(l0)+277))
if a2&1==R{goto q
}
b= *_i32(a,uint32(l0)+16)
if l2==0{goto k
}
a3= *_i32(a,uint32(l0)+2164)
if a3&4194304==0{goto k
}
S=int32(*_u8(a,uint32(l1)))
if base.B2i32(S!=32)&base.B2i32(S!=9)==0{goto r
}
l=l0+1600
a9= *_i32(a,uint32(l))
ba= *_i32(a,uint32(l)+4)
Z=0
aa=Fn24591(m,l0,a9,ba,Z,Z,h+12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(l)+4)
if bc!=0{goto s
}
t: *_i32(a,uint32(l)+4)=0
if aa!=0{f=aa
goto b
}
bf= *_i32(a,uint32(l0)+2164)
ab=bf
u: *_i32(a,uint32(l0)+2164)=ab& -4194305
k:ac=0
*_i32(a,uint32(l3))=ac
if l2==ac{goto c
}
c=l0+1600
x=l1
i=l2
v:bg=int32(*_u8(a,uint32(l0)+277))
if bg&1==0{goto c
}
bh=int32(*_u8(a,uint32(l0)+2166))
if bh&128==0{goto w
}
n=0
x:ad=x+n
ae=int32(*_u8(a,uint32(ad)))
if base.B2i32(ae!=32)&base.B2i32(ae!=9)!=0{goto y
}
af=n+1
if i!=af{n=af
goto x
}
g=x+i
y=i
j=0
l:ah=Fn37982(m,g,10,j)
a=m.M
if ah==0{goto z
}
o=ah-g+1
*_i32(a,uint32(h)+8)=o
az=Fn25394(m,c,g,o)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if az!=0{f=az
goto b
}
bC= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=bC+(o+y)
p=g+o
q=j-o
d= *_i32(a,uint32(c)+4)
r= *_i32(a,uint32(c))
bD= *_i32(a,uint32(l0)+188)
if bD==0{goto A
}
if d==0{goto g
}
bS=int32(*_u8(a,uint32(r)))
switch bS-10{case 0,3:goto g
default:}
if q==0{goto B
}
aQ=int32(*_u8(a,uint32(p)))
if base.B2i32(aQ!=32)&base.B2i32(aQ!=9)!=0{goto g
}
K= *_i32(a,uint32(c))
z= *_i32(a,uint32(c)+4)
if z==0{goto h
}
aR=int32(*_u8(a,uint32(z+K-1)))
if aR==10{goto C
}
aS=z
aT=aR
D:aU=aS-base.B2i32(aT&255==13)
if aU==0{goto h
}
A=aU
E:aV=int32(*_u8(a,uint32(A+(K-1))))
if base.B2i32(aV!=32)&base.B2i32(aV!=9)!=0{B=A
goto F
}
aW=A-1
if aW!=0{A=aW
goto E
}
h:B=0
F:bU= *_i32(a,uint32(c)+4)
if uint32(B)<=uint32(bU){goto G
}
H:bX= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=bX|8388608
a0=p
N=q
I:if N!=0{x=a0
i=N
goto v
}
c:b4=int32(*_u16(a,uint32(l0)+277))
if b4&1!=0{goto i
}
Fn25153(m,l0+1600)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
i:O=0
b6=int32(*_u8(a,uint32(l0)+277))
if b6&1!=0{f=O
goto b
}
b7=int32(*_u8(a,uint32(l0)+279))
if b7&1!=0{Q=O
goto m
}
P=l0+1600
b8= *_i32(a,uint32(P)+4)
if b8==0{Q=O
goto m
}
b9= *_i32(a,uint32(P))
ca= *_i32(a,uint32(P)+4)
cb=Fn25019(m,l0,1,b9,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Q=cb
m:Fn25153(m,l0+1600)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
f=Q
b:m.G0=h+16
return f
q: *_i32(a,uint32(l3))=0
f=R
goto b
r:k=l0+1600
u= *_i32(a,uint32(k)+4)
D= *_i32(a,uint32(k))
if u==0{goto j
}
T=int32(*_u8(a,uint32(u+D-1)))
if T==10{goto J
}
U=u
V=T
K:W=U-base.B2i32(V&255==13)
if W==0{goto j
}
v=W
L:X=int32(*_u8(a,uint32(v+(D-1))))
if base.B2i32(X!=32)&base.B2i32(X!=9)!=0{w=v
goto M
}
Y=v-1
if Y!=0{v=Y
goto L
}
j:w=0
M:a5= *_i32(a,uint32(k)+4)
if uint32(w)<=uint32(a5){goto N
}
O:a8= *_i32(a,uint32(l0)+2164)
ab=a8|8388608
goto u
J:E=u-1
if E==0{goto j
}
a4=int32(*_u8(a,uint32(E+D-1)))
U=E
V=a4
goto K
N: *_i32(a,uint32(k)+4)=w
a6= *_i32(a,uint32(k))
a7=0
*_u8(a,uint32(a6+w))=uint8(a7)
goto O
a:return 0
s:bd= *_i32(a,uint32(l))
be=0
*_u8(a,uint32(bd))=uint8(be)
goto t
d:Fn24486(m,l0,s,0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
f=t
goto b
n:s=9024485
t=1
goto d
w:g=x
y=0
j=i
goto l
y:ag=Fn25394(m,c,9718121,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if ag!=0{f=ag
goto b
}
bj= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=bj& -8388609
g=ad
y=n
j=i-n
goto l
z:ai=Fn25394(m,c,g,j)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if ai!=0{f=ai
goto b
}
bl= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=bl+(y+j)
bm= *_i32(a,uint32(l0)+188)
if bm!=0{goto c
}
F= *_i32(a,uint32(c))
e= *_i32(a,uint32(c)+4)
bn= *_i32(a,uint32(b)+36)
bo=int32(*_u8(a,uint32(bn)+10))
if bo&4!=0{goto P
}
am=2
an= *_i32(a,uint32(l0)+748)
if an==0{H=am
goto o
}
G=an
Q:ao= *_i32(a,uint32(G))
ap=Fn37997(m,ao)
a=m.M
if uint32(ap)<uint32(e){goto R
}
aq=e
S:bq=Fn25110(m,ao,F,aq)
a=m.M
if bq==0{goto T
}
if 4<uint32(e){av=1
goto U
}
H=0
o:as=5
if uint32(as)<=uint32(e){goto V
}
at=e
W:br=Fn25110(m,9437747,F,at)
a=m.M
if br!=0{goto X
}
au=H
Y:av=au
U:aw=av
Z:if aw!=2{goto c
}
bs=int32(*_u16(a,uint32(l0)+277))
bt=bs&65534
*_u16(a,uint32(l0)+277)=uint16(bt)
if b==0{goto e
}
switch int32(2){case 0:goto aa
case 1:goto ab
case 2:goto ac
default:}
e:ax=8928343
by=int32(*_u8(a,uint32(l0)+197))
if 9<uint32(by){s=ax
t=8
goto d
}
ay=8
bz=int32(*_u8(a,uint32(b)+440))
if bz&ay!=0{s=ax
t=ay
goto d
}
bA=int32(*_u8(a,uint32(l0)+2108))
if bA&4!=0{goto i
}
goto n
P:aj=5
if uint32(aj)<=uint32(e){goto ad
}
ak=e
ae:bp=Fn25110(m,9437753,F,ak)
a=m.M
if bp!=0{goto af
}
al=2
ag:aw=al
goto Z
ad:ak=aj
goto ae
af:al=base.B2i32(4<uint32(e))
goto ag
R:aq=ap
goto S
T:ar= *_i32(a,uint32(G)+4)
if ar!=0{G=ar
goto Q
}
H=am
goto o
V:at=as
goto W
X:au=base.B2i32(4<uint32(e))
goto Y
ac:bw=Fn24323(m,b)
a=m.M
if bw!=0{goto e
}
bx= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=bx|4
goto e
ab:bv= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=bv|4
goto e
aa:bu= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=bu& -5
goto e
B:b3= *_i32(a,uint32(l0)+2164)
*_i32(a,uint32(l0)+2164)=b3|4194304
goto c
g:aX=Fn24591(m,l0,r,d,p,q,h+8)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(c)+4)
if bZ!=0{goto ah
}
ai: *_i32(a,uint32(c)+4)=0
C= *_i32(a,uint32(h)+8)
if C!=0{goto aj
}
aY=p
aZ=q
ak:if aX==0{a0=aY
N=aZ
goto I
}
f=aX
goto b
A:bE= *_i32(a,uint32(b)+36)
bF=int32(*_u8(a,uint32(bE)+10))
if bF&4!=0{goto al
}
aD=2
aE= *_i32(a,uint32(l0)+748)
if aE==0{J=aD
goto p
}
I=aE
am:aF= *_i32(a,uint32(I))
aG=Fn37997(m,aF)
a=m.M
if uint32(aG)<uint32(d){goto an
}
aH=d
ao:bH=Fn25110(m,aF,r,aH)
a=m.M
if bH==0{goto ap
}
if 4<uint32(d){aM=1
goto aq
}
J=0
p:aJ=5
if uint32(aJ)<=uint32(d){goto ar
}
aK=d
as:bI=Fn25110(m,9437747,r,aK)
a=m.M
if bI!=0{goto at
}
aL=J
au:aM=aL
aq:aN=aM
av:if aN!=2{goto g
}
if b==0{goto f
}
switch int32(2){case 0:goto aw
case 1:goto ax
case 2:goto ay
default:}
f:aO=8928343
bN=int32(*_u8(a,uint32(l0)+197))
if 9<uint32(bN){s=aO
t=8
goto d
}
aP=8
bO=int32(*_u8(a,uint32(b)+440))
if bO&aP!=0{s=aO
t=aP
goto d
}
bP=int32(*_u8(a,uint32(l0)+2108))
if bP&4==0{goto n
}
bQ=int32(*_u16(a,uint32(l0)+277))
bR=bQ&65534
*_u16(a,uint32(l0)+277)=uint16(bR)
goto i
al:aA=5
if uint32(aA)<=uint32(d){goto az
}
aB=d
aA:bG=Fn25110(m,9437753,r,aB)
a=m.M
if bG!=0{goto aB
}
aC=2
aC:aN=aC
goto av
az:aB=aA
goto aA
aB:aC=base.B2i32(4<uint32(d))
goto aC
an:aH=aG
goto ao
ap:aI= *_i32(a,uint32(I)+4)
if aI!=0{I=aI
goto am
}
J=aD
goto p
ar:aK=aJ
goto as
at:aL=base.B2i32(4<uint32(d))
goto au
ay:bL=Fn24323(m,b)
a=m.M
if bL!=0{goto f
}
bM= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=bM|4
goto f
ax:bK= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=bK|4
goto f
aw:bJ= *_i32(a,uint32(b)+440)
*_i32(a,uint32(b)+440)=bJ& -5
goto f
C:L=z-1
if L==0{goto h
}
bT=int32(*_u8(a,uint32(L+K-1)))
aS=L
aT=bT
goto D
G: *_i32(a,uint32(c)+4)=B
bV= *_i32(a,uint32(c))
bW=0
*_u8(a,uint32(bV+B))=uint8(bW)
goto H
ah:b0= *_i32(a,uint32(c))
b1=0
*_u8(a,uint32(b0))=uint8(b1)
goto ai
aj:b2= *_i32(a,uint32(l3))
*_i32(a,uint32(l3))=b2+C
aY=p+C
aZ=q-C
goto ak
}
func Fn25344(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,p,ad,ae,af,q,ag,r,ah,s,ai,t,aj,ak,al,g int32
var am,an,c,ao,u,k,ap,h,aq,ar,d,as,v,l,at,i int32
var au,av,e,aw,w,n,ax,x,ay,y,az,z,aA,A,aB,B int32
var aC,C,aD,D,aE,E,aF,F,aG,G,aH,H,aI,I,aJ,J int32
var aK,K,aL,L,aM,N,aN,O,aO,P,aP,Q,aQ,R,aR,S int32
var aS,T,aT,U,aU,V,aV,W,aW,X,aX,Y,aY,Z,aZ,j int32
var a0,a1,f,a2,aa,ab,o,a3,b int32
ac=int32(*_u8(a,uint32(l1)+78))
p=ac|32
*_u8(a,uint32(l1)+78)=uint8(p)
ad=int32(*_u8(a,uint32(l0)+77))
*_u8(a,uint32(l1)+77)=uint8(ad)
ae= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l1)+72)=ae
af=int32(*_u8(a,uint32(l0)+78))
q=af&1|p&-2
*_u8(a,uint32(l1)+78)=uint8(q)
ag=int32(*_u8(a,uint32(l0)+78))
r=q&-3|ag&2
*_u8(a,uint32(l1)+78)=uint8(r)
ah=int32(*_u8(a,uint32(l0)+78))
s=r&-5|ah&4
*_u8(a,uint32(l1)+78)=uint8(s)
ai=int32(*_u8(a,uint32(l0)+78))
t=s&-9|ai&8
*_u8(a,uint32(l1)+78)=uint8(t)
aj=int32(*_u8(a,uint32(l0)+78))
ak=t&239|aj&16
*_u8(a,uint32(l1)+78)=uint8(ak)
al=int32(*_u8(a,uint32(l0)+76))
*_u8(a,uint32(l1)+76)=uint8(al)
g= *_i32(a,uint32(l0)+52)
if g!=0{goto c
}
d:h= *_i32(a,uint32(l0)+56)
if h!=0{goto e
}
f:i= *_i32(a,uint32(l0)+60)
if i!=0{goto g
}
h:x= *_i32(a,uint32(l0))
if x!=0{goto i
}
*_i32(a,uint32(l1))=0
j:z= *_i32(a,uint32(l0)+4)
if z!=0{goto k
}
*_i32(a,uint32(l1)+4)=0
l:B= *_i32(a,uint32(l0)+8)
if B!=0{goto m
}
*_i32(a,uint32(l1)+8)=0
n:D= *_i32(a,uint32(l0)+16)
if D!=0{goto o
}
*_i32(a,uint32(l1)+16)=0
p:F= *_i32(a,uint32(l0)+20)
if F!=0{goto q
}
*_i32(a,uint32(l1)+20)=0
r:H= *_i32(a,uint32(l0)+28)
if H!=0{goto s
}
*_i32(a,uint32(l1)+28)=0
t:J= *_i32(a,uint32(l0)+68)
if J!=0{goto u
}
*_i32(a,uint32(l1)+68)=0
v:L= *_i32(a,uint32(l0)+24)
if L!=0{goto w
}
*_i32(a,uint32(l1)+24)=0
x:O= *_i32(a,uint32(l0)+32)
if O!=0{goto y
}
*_i32(a,uint32(l1)+32)=0
z:Q= *_i32(a,uint32(l0)+12)
if Q!=0{goto A
}
*_i32(a,uint32(l1)+12)=0
B:S= *_i32(a,uint32(l0)+36)
if S!=0{goto C
}
*_i32(a,uint32(l1)+36)=0
D:U= *_i32(a,uint32(l0)+40)
if U!=0{goto E
}
*_i32(a,uint32(l1)+40)=0
F:W= *_i32(a,uint32(l0)+44)
if W!=0{goto G
}
*_i32(a,uint32(l1)+44)=0
H:Y= *_i32(a,uint32(l0)+48)
if Y!=0{goto I
}
*_i32(a,uint32(l1)+48)=0
J:j= *_i32(a,uint32(l0)+64)
if j==0{goto K
}
a0= *_i32(a,uint32(j)+4)
a1= *(*int32)(unsafe.Add(a,_consts[133]))
f=m.T0[a1].(func(*base.Module,int32)int32)(m,a0+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if f==0{b=0
goto b
}
aa=f+12
*_i32(a,uint32(f))=aa
ab=1
*_i32(a,uint32(f)+8)=ab
o= *_i32(a,uint32(j)+4)
*_i32(a,uint32(f)+4)=o
if o!=0{goto L
}
M: *_i32(a,uint32(l1)+64)=f
b=ab
b:return b
c:am= *_i32(a,uint32(g)+4)
an= *(*int32)(unsafe.Add(a,_consts[133]))
c=m.T0[an].(func(*base.Module,int32)int32)(m,am+12)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if c==0{b=0
goto b
}
u=c+12
*_i32(a,uint32(c))=u
*_i32(a,uint32(c)+8)=1
k= *_i32(a,uint32(g)+4)
*_i32(a,uint32(c)+4)=k
if k!=0{goto N
}
O: *_i32(a,uint32(l1)+52)=c
goto d
a:return 0
N:ap= *_i32(a,uint32(g))
base.MemoryCopy(m,u,ap,k)
goto O
e:aq= *_i32(a,uint32(h)+4)
ar= *(*int32)(unsafe.Add(a,_consts[133]))
d=m.T0[ar].(func(*base.Module,int32)int32)(m,aq+12)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if d==0{b=0
goto b
}
v=d+12
*_i32(a,uint32(d))=v
*_i32(a,uint32(d)+8)=1
l= *_i32(a,uint32(h)+4)
*_i32(a,uint32(d)+4)=l
if l!=0{goto P
}
Q: *_i32(a,uint32(l1)+56)=d
goto f
P:at= *_i32(a,uint32(h))
base.MemoryCopy(m,v,at,l)
goto Q
g:au= *_i32(a,uint32(i)+4)
av= *(*int32)(unsafe.Add(a,_consts[133]))
e=m.T0[av].(func(*base.Module,int32)int32)(m,au+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if e==0{b=0
goto b
}
w=e+12
*_i32(a,uint32(e))=w
*_i32(a,uint32(e)+8)=1
n= *_i32(a,uint32(i)+4)
*_i32(a,uint32(e)+4)=n
if n!=0{goto R
}
S: *_i32(a,uint32(l1)+60)=e
goto h
R:ax= *_i32(a,uint32(i))
base.MemoryCopy(m,w,ax,n)
goto S
i:ay= *(*int32)(unsafe.Add(a,_consts[134]))
y=m.T0[ay].(func(*base.Module,int32)int32)(m,x)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1))=y
if y!=0{goto j
}
b=0
goto b
k:aA= *(*int32)(unsafe.Add(a,_consts[134]))
A=m.T0[aA].(func(*base.Module,int32)int32)(m,z)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+4)=A
if A!=0{goto l
}
b=0
goto b
m:aC= *(*int32)(unsafe.Add(a,_consts[134]))
C=m.T0[aC].(func(*base.Module,int32)int32)(m,B)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l1)+8)=C
if C!=0{goto n
}
b=0
goto b
o:aE= *(*int32)(unsafe.Add(a,_consts[134]))
E=m.T0[aE].(func(*base.Module,int32)int32)(m,D)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+16)=E
if E!=0{goto p
}
b=0
goto b
q:aG= *(*int32)(unsafe.Add(a,_consts[134]))
G=m.T0[aG].(func(*base.Module,int32)int32)(m,F)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+20)=G
if G!=0{goto r
}
b=0
goto b
s:aI= *(*int32)(unsafe.Add(a,_consts[134]))
I=m.T0[aI].(func(*base.Module,int32)int32)(m,H)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l1)+28)=I
if I!=0{goto t
}
b=0
goto b
u:aK= *(*int32)(unsafe.Add(a,_consts[134]))
K=m.T0[aK].(func(*base.Module,int32)int32)(m,J)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l1)+68)=K
if K!=0{goto v
}
b=0
goto b
w:aM= *(*int32)(unsafe.Add(a,_consts[134]))
N=m.T0[aM].(func(*base.Module,int32)int32)(m,L)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l1)+24)=N
if N!=0{goto x
}
b=0
goto b
y:aO= *(*int32)(unsafe.Add(a,_consts[134]))
P=m.T0[aO].(func(*base.Module,int32)int32)(m,O)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l1)+32)=P
if P!=0{goto z
}
b=0
goto b
A:aQ= *(*int32)(unsafe.Add(a,_consts[134]))
R=m.T0[aQ].(func(*base.Module,int32)int32)(m,Q)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l1)+12)=R
if R!=0{goto B
}
b=0
goto b
C:aS= *(*int32)(unsafe.Add(a,_consts[134]))
T=m.T0[aS].(func(*base.Module,int32)int32)(m,S)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+36)=T
if T!=0{goto D
}
b=0
goto b
E:aU= *(*int32)(unsafe.Add(a,_consts[134]))
V=m.T0[aU].(func(*base.Module,int32)int32)(m,U)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l1)+40)=V
if V!=0{goto F
}
b=0
goto b
G:aW= *(*int32)(unsafe.Add(a,_consts[134]))
X=m.T0[aW].(func(*base.Module,int32)int32)(m,W)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l1)+44)=X
if X!=0{goto H
}
b=0
goto b
I:aY= *(*int32)(unsafe.Add(a,_consts[134]))
Z=m.T0[aY].(func(*base.Module,int32)int32)(m,Y)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l1)+48)=Z
if Z!=0{goto J
}
b=0
goto b
K:return 1
L:a3= *_i32(a,uint32(j))
base.MemoryCopy(m,aa,a3,o)
goto M
}
func Fn25791(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,d,aa,ab,e,s,ac,ad,ae,t,af,ag,u,ah,v,ai int32
var aj,ak,w,al,am,an,x,ao,f,ap,aq,ar,as,at,au,g int32
var av,aw,ax,ay,y,z,az,A,h,B,aA,aB,aC,C,aD,aE int32
var D,aF,aG,aH,E,aI,aJ,aK,aL,aM,i,aN,aO,b,F,aP int32
var aQ,aR,aS,aT,aU,G,aV,aW,H,aX,aY,j,aZ,a0,a1,a2 int32
var a3,a4,I,J,k,a5,a6,l,K,a7,a8,a9,L,ba,bb,N int32
var bc,O,bd,be,bf,n,P,bg,bh,Q,bi,o,bj,bk,bl,bm int32
var p,bn,bo,R,bp,bq,c,S,br,T,q,U,bs,bt,bu,V int32
var bv,bw,W,bx,by,X,bz,Y,Z int32
r=0
if l0==r{goto e
}
if l1==0{goto e
}
d= *_i32(a,uint32(l1)+96)
if d==0{goto b
}
aa= *_i32(a,uint32(l1)+200)
if l2&aa&16384==0{goto b
}
if l3== -1{goto f
}
v=l3*28
ai= *_i32(a,uint32(d+v)+4)
Fn25824(m,l0,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(ak+v)+4)=0
b:w= *_i32(a,uint32(l1)+200)
if l2&w&8192!=0{goto g
}
f=w
h:if l2&f&256!=0{goto i
}
g=f
j:if l2&g&128!=0{goto k
}
E=g
l:if E&l2&16!=0{goto m
}
n:i= *_i32(a,uint32(l1)+212)
if i==0{goto c
}
aN= *_i32(a,uint32(l1)+200)
if l2&aN&32==0{goto c
}
if l3== -1{goto o
}
j=l3<<4
aZ= *_i32(a,uint32(i+j))
Fn25824(m,l0,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l1)+212)
a2= *_i32(a,uint32(a1+j)+8)
Fn25824(m,l0,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(l1)+212)
I=a4+j
J=0
*_i32(a,uint32(I)+8)=J
*_i32(a,uint32(I))=J
c:k= *_i32(a,uint32(l1)+204)
if k==0{goto d
}
a5= *_i32(a,uint32(l1)+200)
if l2&a5&512==0{goto d
}
if l3== -1{goto p
}
O=l3*20
bd= *_i32(a,uint32(k+O)+8)
Fn25824(m,l0,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l1)+204)
*_i32(a,uint32(bf+O)+8)=0
d:n= *_i32(a,uint32(l1)+200)
if l2&n&32768!=0{goto q
}
o=n
r:if l2&o&8!=0{goto s
}
p=o
t:if l2&p&4096!=0{goto u
}
c=p
v:if l2&c&64!=0{goto w
}
Y=c
x:if l3== -1{goto y
}
Z=l2& -16929
z: *_i32(a,uint32(l1)+200)=Y&(Z^ -1)
e:return
f:ab= *_i32(a,uint32(l1)+88)
if 0<ab{goto A
}
u=d
B:Fn25824(m,l0,u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i64(a,uint32(l1)+88)=0
*_i32(a,uint32(l1)+96)=0
goto b
A:e=4
s=r
C:ac= *_i32(a,uint32(l1)+96)
ad= *_i32(a,uint32(ac+e))
Fn25824(m,l0,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
t=s+1
af= *_i32(a,uint32(l1)+88)
if t<af{e=e+28
s=t
goto C
}
ag= *_i32(a,uint32(l1)+96)
u=ag
goto B
a:return
g:al= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=al& -17
am= *_i32(a,uint32(l1)+116)
Fn25824(m,l0,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
x=0
*_u16(a,uint32(l1)+22)=uint16(x)
*_i32(a,uint32(l1)+116)=x
ao= *_i32(a,uint32(l1)+200)
f=ao
goto h
i:ap= *_i32(a,uint32(l1)+224)
Fn25824(m,l0,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l1)+228)
Fn25824(m,l0,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i64(a,uint32(l1)+224)=0
at= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=at& -16385
au= *_i32(a,uint32(l1)+200)
g=au
goto j
k:av= *_i32(a,uint32(l1)+176)
Fn25824(m,l0,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l1)+188)
Fn25824(m,l0,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
y=0
*_i32(a,uint32(l1)+188)=y
*_i32(a,uint32(l1)+176)=y
z= *_i32(a,uint32(l1)+192)
if z!=0{goto D
}
E:aG= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=aG& -1025
aH= *_i32(a,uint32(l1)+200)
E=aH
goto l
D:az=int32(*_u8(a,uint32(l1)+197))
if az!=0{goto F
}
D=z
G:Fn25824(m,l0,D)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+192)=0
goto E
F:A=0
h=A
B=A
H:aA= *_i32(a,uint32(l1)+192)
aB= *_i32(a,uint32(aA+h))
Fn25824(m,l0,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
C=B+1
aD=int32(*_u8(a,uint32(l1)+197))
if uint32(C)<uint32(aD){h=h+4
B=C
goto H
}
aE= *_i32(a,uint32(l1)+192)
D=aE
goto G
m:aI= *_i32(a,uint32(l1)+44)
Fn25824(m,l0,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l1)+48)
Fn25824(m,l0,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i64(a,uint32(l1)+44)=0
aM= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=aM& -4097
goto n
o:aO= *_i32(a,uint32(l1)+216)
if 0<aO{goto I
}
H=i
J:Fn25824(m,l0,H)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i64(a,uint32(l1)+212)=0
aY= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=aY& -8193
goto c
I:b=8
F=0
K:aP= *_i32(a,uint32(l1)+212)
aQ= *_i32(a,uint32(aP+b-8))
Fn25824(m,l0,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l1)+212)
aT= *_i32(a,uint32(aS+b))
Fn25824(m,l0,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
G=F+1
aV= *_i32(a,uint32(l1)+216)
if G<aV{b=b+16
F=G
goto K
}
aW= *_i32(a,uint32(l1)+212)
H=aW
goto J
p:a6= *_i32(a,uint32(l1)+208)
if 0<a6{goto L
}
N=k
M:Fn25824(m,l0,N)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i64(a,uint32(l1)+204)=0
goto d
L:l=8
K=0
N:a7= *_i32(a,uint32(l1)+204)
a8= *_i32(a,uint32(a7+l))
Fn25824(m,l0,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
L=K+1
ba= *_i32(a,uint32(l1)+208)
if L<ba{l=l+20
K=L
goto N
}
bb= *_i32(a,uint32(l1)+204)
N=bb
goto M
q:P= *_i32(a,uint32(l1)+168)
if P!=0{goto O
}
Q=n
P:bi= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=bi& -65537
o=Q
goto r
O:Fn25824(m,l0,P)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+168)=0
bh= *_i32(a,uint32(l1)+200)
Q=bh
goto P
s:bj= *_i32(a,uint32(l1)+172)
Fn25824(m,l0,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(l1)+172)=0
bl= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=bl& -65
bm= *_i32(a,uint32(l1)+200)
p=bm
goto t
u:bn= *_i32(a,uint32(l1)+16)
Fn25824(m,l0,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
R=0
*_i32(a,uint32(l1)+16)=R
*_u16(a,uint32(l1)+20)=uint16(R)
bp= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=bp& -9
bq= *_i32(a,uint32(l1)+200)
c=bq
goto v
w:S= *_i32(a,uint32(l1)+232)
if S!=0{goto Q
}
X=c
R:bz= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=bz& -32769
Y=X
goto x
Q:br= *_i32(a,uint32(l1)+4)
if br!=0{goto S
}
W=S
T:Fn25824(m,l0,W)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l1)+232)=0
by= *_i32(a,uint32(l1)+200)
X=by
goto R
S:T=0
q=T
U=T
U:bs= *_i32(a,uint32(l1)+232)
bt= *_i32(a,uint32(bs+q))
Fn25824(m,l0,bt)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
V=U+1
bv= *_i32(a,uint32(l1)+4)
if uint32(V)<uint32(bv){q=q+4
U=V
goto U
}
bw= *_i32(a,uint32(l1)+232)
W=bw
goto T
y:Z=l2
goto z
}
func Fn26183(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32)int32{a:=m.M
var aP,aQ,aR,d,u,aa,ab,ac,r,v,ad,ae,af,ag,ah,ai int32
var aj,w,x,i,y,aS,aT,ak,al,aU,j,am,an,z,ao,k int32
var ap,aq,s,ar,A,B,as,at,au,av,l,aV,aW,C,aw,aX int32
var ax,D,b,ay,az,E,e,aA,aY,F,G,H,aB,aZ,I,J int32
var g,a0,h,n,o,K,L,aC,aD,N,aE,p,O,P,Q,a1 int32
var a2,aF,a3,a4,R,aG,S,T,aH,aI,aJ,U,a5,t,V,a6 int32
var W,a7,aK,X,q,a8,aL,c,a9 int32
var aM,aN,Y,f,aO,Z,ba,bb int64
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto l
}
aR=m.G0
m.G0=aR-32
d=2
if l0==0{c=d
goto a
}
if l6&31!=0{c=d
goto a
}
u=(l2+7)& -8
aa=u>>(uint(l4)%32)
ab=1
aM=base.I64_extend_i32_s(l7)
ac=l6<<(uint(ab)%32)
r=(l1+ac+31)& -32
aN=aM+base.I64_extend_i32_s(r)*base.I64_extend_i32_s(ac+u)
if l12!=0{goto m
}
v=r>>(uint(l3)%32)
ad=l6>>(uint(l4)%32)
ae=v*ad
af=v
Y=base.I64_extend_i32_s(v)*base.I64_extend_i32_s(ad<<1+aa)+aM
n:f=base.I64_extend_i32_s(l5+ab)*(aN+Y<<1)
if l11!=0{goto o
}
aO=f
p:if 268427264<uint64(aO){c=d
goto a
}
if l9!=0{goto q
}
bb=int64(*_u32(a,uint32(l0)+80))
if uint64(f)<=uint64(bb){goto b
}
al= *_i32(a,uint32(l0)+76)
if al!=0{goto r
}
s: *_i64(a,uint32(l0)+76)=0
if 4294967295<uint64(f){c=d
goto a
}
j=base.I32_wrap_i64(f)
am=0
an=35
if uint64(2147418112-base.I64_extend_i32_u(an))<uint64(base.I64_extend_i32_u(j)){k=am
goto d
}
z=Fn38022(m,j+an)
a=m.M
if z==0{k=am
goto d
}
ao=(z+35)& -32
*_i32(a,uint32(ao-4))=z
k=ao
d: *_i32(a,uint32(l0)+76)=k
if k==0{c=d
goto a
}
*_i32(a,uint32(l0)+80)=j
if j==0{goto b
}
base.MemoryFill(m,k,int32(0),j)
b: *_i32(a,uint32(l0)+24)=l2
*_i32(a,uint32(l0)+16)=l1
*_i32(a,uint32(l0)+32)=r
*_i32(a,uint32(l0)+8)=u
ap=(l1+7)& -8
*_i32(a,uint32(l0))=ap
*_i32(a,uint32(l0)+96)=l4
*_i32(a,uint32(l0)+92)=l3
*_u32(a,uint32(l0)+88)=uint32(f)
*_i32(a,uint32(l0)+84)=l6
*_i32(a,uint32(l0)+36)=af
*_i32(a,uint32(l0)+12)=aa
*_i32(a,uint32(l0)+4)=ap>>(uint(l3)%32)
if l5!=0{goto t
}
aq=0
u: *_i32(a,uint32(l0)+140)=aq
*_i32(a,uint32(l0)+28)=(l2+l4)>>(uint(l4)%32)
*_i32(a,uint32(l0)+20)=(l1+l3)>>(uint(l3)%32)
s=l7-base.B2i32(l7!=0)
ar= *_i32(a,uint32(l0)+76)
if l5!=0{goto v
}
A=ar
w:B=s^ -1
*_i32(a,uint32(l0)+40)=(s+(A+l6*r+l6))&B
as=0
*_i32(a,uint32(l0)+52)=as
if l12!=0{goto x
}
at=A+base.I32_wrap_i64(aN)+ae+l6>>(uint(l3)%32)
au=(s+at)&B
av=(s+(at+base.I32_wrap_i64(Y)))&B
y: *_i32(a,uint32(l0)+48)=av
*_i32(a,uint32(l0)+44)=au
l= *_i32(a,uint32(l0)+68)
if l!=0{goto z
}
A:C= *_i32(a,uint32(l0)+72)
if C!=0{goto B
}
C:if l11!=0{goto D
}
E:aL=0
*_i32(a,uint32(l0)+136)=aL
c=aL
a:a9=m.G0
m.G0=a9+32
return c
l:base.Wasm_trap_unreachable()
for{}
m:ae=0
af=0
Y=0
goto n
o:if l1<l2{goto F
}
ag=l2
G:ah=base.I32_clz(ag)^31
if uint32(ah)<=4{goto H
}
ai=ah
I:aj=ai-3
x=16
y=base.B2i32(l5==0)
w=x
i=y
J:if aj==i{goto K
}
x=(l2>>(uint(i)%32)+32)*((l1>>(uint(i)%32)+63)&-32)+w
y=i+1
w=x
i=y
goto J
F:ag=l1
goto G
H:ai=4
goto I
K:aO=f+base.I64_extend_i32_u(aj<<4+w+16)+32776
goto p
q:Z=f+31
if 4294967295<uint64(Z){c=d
goto a
}
aS=m.T0[l9].(func(*base.Module,int32,int32,int32)int32)(m,l10,base.I32_wrap_i64(Z),l8)
a=m.M
aT=m.ExcPending
if aT!=0{goto L
}
if aS<0{c=d
goto a
}
ak= *_i32(a,uint32(l8))
if ak==0{c=d
goto a
}
ba=int64(*_u32(a,uint32(l8)+4))
if uint64(ba)<uint64(Z){c=d
goto a
}
*_i32(a,uint32(l0)+76)=(ak+31)& -32
goto b
L:return 0
r:aU= *_i32(a,uint32(al-4))
Fn38023(m,aU)
a=m.M
goto s
t:aq=8
goto u
v:A=int32(uint32(ar)>>1)
goto w
x:au=as
av=0
goto y
z:if l!=0{goto M
}
N: *_i32(a,uint32(l0)+68)=0
goto A
M:aV= *_i32(a,uint32(l)+8)
Fn26114(m,aV)
a=m.M
aW= *_i32(a,uint32(l)+12)
Fn26114(m,aW)
a=m.M
Fn26114(m,l)
a=m.M
goto N
B:if C!=0{goto O
}
P: *_i32(a,uint32(l0)+72)=0
goto C
O:Fn26114(m,C)
a=m.M
goto P
D:aw=0
aX=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(aX)<16{goto e
}
ax=16
D=Fn26112(m,ax)
a=m.M
if D==0{goto e
}
base.MemoryFill(m,D,int32(0),ax)
b=D
Q:if b==0{W=aw
goto f
}
if l1<l2{goto R
}
ay=l2
S:az=base.I32_clz(ay)^31
if uint32(az)<=4{goto T
}
E=az
U:e=E-3
aA=16
if e!=0{goto V
}
W:F=e*aA
G=Fn26112(m,F)
a=m.M
if G==0{goto g
}
if F!=0{goto X
}
Y:H=G
Z: *_i32(a,uint32(b)+12)=H
if H==0{goto aa
}
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=e
aB=4
if e!=0{goto ab
}
ac:I=e*aB
J=Fn26112(m,I)
a=m.M
if J==0{goto h
}
if I!=0{goto ad
}
ae:g=J
af:if g==0{goto ag
}
h=base.B2i32(l5!=aw)^1
n=h
o=16
K=g+h<<2
L=h<<4|12
ah:if n==e{goto ai
}
a4= *_i32(a,uint32(b)+12)
R=a4+L
aG=l1>>(uint(n)%32)
S=(aG+63)& -32
*_i32(a,uint32(R))=S
T=4
aH=l2>>(uint(n)%32)
*_i32(a,uint32(R-T))=aH
*_i32(a,uint32(R-8))=aG
aI=16
*_i32(a,uint32(K))=o+S<<(uint(T)%32)+aI
n=n+1
o=S*(aH+32)+o
K=K+T
L=L+aI
goto ah
f: *_i32(a,uint32(l0)+68)=W
if W==0{c=d
goto a
}
a7=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(a7)<32776{goto i
}
aK=32776
X=Fn26112(m,aK)
a=m.M
if X==0{goto i
}
base.MemoryFill(m,X,int32(0),aK)
q=X
aj:if q!=0{goto ak
}
al: *_i32(a,uint32(l0)+72)=q
if q==0{c=d
goto a
}
goto E
e:b=0
goto Q
R:ay=l1
goto S
T:E=4
goto U
g:H=0
goto Z
V:aY=base.I32_div_u_s(int32(2147418101),e)
if uint32(aY)<uint32(aA){goto g
}
goto W
X:base.MemoryFill(m,G,int32(0),F)
goto Y
c:if t!=0{goto am
}
an:W=V
goto f
aa:t=b
V=0
goto c
j:if U!=0{goto ao
}
ap:t=aJ
V=0
goto c
h:g=0
goto af
ab:aZ=base.I32_div_u_s(int32(2147418101),e)
if uint32(aZ)<uint32(aB){goto h
}
goto ac
ad:base.MemoryFill(m,J,int32(0),I)
goto ae
ag:a0= *_i32(a,uint32(b)+12)
aJ=b
U=a0
goto j
aq:aJ=g
U=b
goto j
ai:aC=0
aD=35
if uint64(2147418112-base.I64_extend_i32_u(aD))<uint64(base.I64_extend_i32_u(o)){p=aC
goto k
}
N=Fn38022(m,o+aD)
a=m.M
if N==0{p=aC
goto k
}
aE=(N+35)& -32
*_i32(a,uint32(aE-4))=N
p=aE
k: *_i32(a,uint32(b)+8)=p
if p!=0{goto ar
}
aF= *_i32(a,uint32(b)+12)
if aF!=0{goto as
}
at:goto aq
ar:O=E-h-3
P=h<<4
Q=g+h<<2
au:if O==0{t=g
V=b
goto c
}
a1= *_i32(a,uint32(b)+12)
a2= *_i32(a,uint32(Q))
*_i32(a,uint32(a1+P))=p+a2
O=O-1
P=P+16
Q=Q+4
goto au
as:a3= *_i32(a,uint32(aF-4))
Fn38023(m,a3)
a=m.M
goto at
ao:a5= *_i32(a,uint32(U-4))
Fn38023(m,a5)
a=m.M
goto ap
am:a6= *_i32(a,uint32(t-4))
Fn38023(m,a6)
a=m.M
goto an
i:q=0
goto aj
ak:a8=0
*_u8(a,uint32(q))=uint8(a8)
goto al
}
func Fn26223(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32){a:=m.M
var G,H,I,J,aS,l,f,K,L,aT,N,n,o,O,P,Q int32
var R,b,S,T,U,V,W,g,p,X,Y,Z,aa,q,h,ab int32
var ac,ad,ae,af,e,ag,u,i,ah,ai,aj,v,j,w,x,r int32
var s,ak,al,aU,aV,am,y,aW,an,aX,aY,aZ,ao,ap,aq,c int32
var ar,as,at,au,av,aw,z,ax,ay,d,az,aA,aB,aC,aD,aE int32
var A,a0,a1,B,aF,aG,aH,t,C,D,E,k,aI,a2,F,aJ int32
var aK,aL,aM,a3 int32
var aN,a4,a5,aO,a6,aP,aQ,a7,a8,a9,aR int64
G=int32(*_i16(a,uint32(l0)+24))
H=int32(*_i16(a,uint32(l0)+26))
I=int32(*_i16(a,uint32(l0)+28))
J=int32(*_i16(a,uint32(l0)+30))
aS=m.G0
l=aS-480
m.G0=l
f= *_i32(a,uint32(l14)+12)
K= *_i32(a,uint32(l14)+24)
if K!=0{L= *_i32(a,uint32(l14)+16)
N=L
n=L
}else{aT= *_i32(a,uint32(l14)+16)
N=aT
n=14-f
}
o= -1
O=14
P=l13+O
Q=N+f
R=P-Q
b=1
S=O-Q
T=l2-b
U=l3-b
V=b<<(uint(n)%32)>>(uint(b)%32)
W=2
g=l7
p=l9
for{if g<l7+l9{X=8
if X<=p{Y=X
}else{Y=p
}
Z=Y-4
if Z<= -4{aa= -4
}else{aa=Z
}
aN=base.I64_extend_i32_s((g+4)<<(uint(l12)%32))
q=l8
h=l6
for{if l6+l8<=h{break
}
ac=8
if ac<=q{ad=ac
}else{ad=q
}
ae=ad-4
if ae<= -4{af= -4
}else{af=ae
}
a4=int64(*_i32(a,uint32(l0)))
a5=int64(*_i32(a,uint32(l0)+12))
aO=base.I64_extend_i32_s((h+4)<<(uint(l11)%32))
a6=int64(*_i32(a,uint32(l0)+8))
aP=(a4+(a5*aN+aO*a6))>>(uint(base.I64_extend_i32_u(l11))%64)
aQ=16
a7=int64(*_i32(a,uint32(l0)+4))
a8=int64(*_i32(a,uint32(l0)+20))
a9=int64(*_i32(a,uint32(l0)+16))
aR=(a7+(a8*aN+a9*aO))>>(uint(base.I64_extend_i32_u(l12))%64)
e= -7
for{if e==8{break
}
B=base.I32_wrap_i64(int64(uint64(aR)>>(uint(aQ)%64)))+e
if B<U{aF=B
}else{aF=U
}
aG=0
if aG<=B{aH=aF
}else{aH=aG
}
t= -4
C=base.I32_wrap_i64(int64(uint64(aP)>>(uint(aQ)%64)))-7
D=(e+4)*H+(base.I32_wrap_i64(aP)&65532-(G+H)<<(uint(W)%32))&-64
for{if t==4{break
}
E=b<<(uint(l13+6)%32)
k=0
for{if k==8{break
}
a2=int32(*_i8(a,uint32(k+((D+512)>>10<<3+24789408))))
F=k+C
if F<T{aJ=F
}else{aJ=T
}
aK=0
if aK<=F{aL=aJ
}else{aL=aK
}
aM=1
a3=int32(*_u16(a,uint32(l1+aH*l4<<1+aL<<(uint(aM)%32))))
E=a2*a3+E
k=k+aM
continue
break
}
*_i32(a,uint32(l+e<<5+t<<2+240))=(E+b<<(uint(f)%32)>>(uint(b)%32))>>(uint(f)%32)
aI=1
t=t+aI
C=C+aI
D=D+G
continue
break
}
e=e+1
continue
break
}
ag=h-l6
u=l
i= -4
for{if i==aa{break
}
ai=i+(g+(4-l7))
aj=ai*l10<<1
v=u
j= -4
w=(i+4)*J+(base.I32_wrap_i64(aR)&65532-(I+J)<<(uint(W)%32))&-64
for{if j==af{break
}
x=v
r=b<<(uint(P-f)%32)
s=0
for{if s==8{break
}
a0= *_i32(a,uint32(x))
a1=int32(*_i8(a,uint32(s+((w+512)>>10<<3+24789408))))
x=x+32
r=a0*a1+r
s=s+1
continue
break
}
if K!=0{ak=1
al=(j+(ag+4))<<(uint(ak)%32)
aU= *_i32(a,uint32(l14)+4)
aV= *_i32(a,uint32(l14)+8)
am=al+(aU+aV*ai<<(uint(ak)%32))
y=(r+V)>>(uint(n)%32)
aW= *_i32(a,uint32(l14))
if aW!=0{an=int32(*_u16(a,uint32(am)))
aX= *_i32(a,uint32(l14)+28)
if aX!=0{aY= *_i32(a,uint32(l14)+36)
aZ= *_i32(a,uint32(l14)+32)
ao=(aY*y+aZ*an)>>4
}else{ao=(y+an)>>1
}
ap=(ao+(int32(int64(o<<(uint(R-b)%32))+int64(o<<(uint(R)%32)))+b<<(uint(S)%32)>>(uint(b)%32)))>>(uint(S)%32)
aq=0
if aq<ap{c=ap
}else{c=aq
}
switch l13-10{case 0:at=1023
if uint32(at)<=uint32(c){au=at
}else{au=c
}
z=au
default:ar=255
if uint32(ar)<=uint32(c){as=ar
}else{as=c
}
z=as
case 2:av=4095
if uint32(av)<=uint32(c){aw=av
}else{aw=c
}
z=aw
}
*_u16(a,uint32(al+(aj+l5)))=uint16(z)
}else{*_u16(a,uint32(am))=uint16(y)
}
}else{ax=int32(int64(o<<(uint(l13-b)%32))+int64(o<<(uint(l13)%32)))+(r+V)>>(uint(n)%32)
ay=0
if ay<ax{d=ax
}else{d=ay
}
switch l13-10{case 0:aB=1023
if uint32(aB)<=uint32(d){aC=aB
}else{aC=d
}
A=aC
default:az=255
if uint32(az)<=uint32(d){aA=az
}else{aA=d
}
A=aA
case 2:aD=4095
if uint32(aD)<=uint32(d){aE=aD
}else{aE=d
}
A=aE
}
*_u16(a,uint32(l5+ag<<1+aj+j<<1+8))=uint16(A)
}
v=v+4
j=j+1
w=w+I
continue
break
}
u=u+32
i=i+1
continue
break
}
ah=8
q=q-ah
h=h+ah
continue
break
}
ab=8
g=g+ab
p=p-ab
continue
}
break
break
}
m.G0=l+480
return
}
func Fn27049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,cM,b,k,l,cN,cO,cP,cQ,cR,cS,e,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,n,i,aP,j,aQ,aR int32
var aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn int32
var bo,g,cT,bp,h,bq,cU,br,cV,cW,cX,cY,cZ,c0,c1,c2 int32
var d,c,c3,c4,c5,c6,c7,c8,c9,da,o,bs,bt,p,bu,bv int64
var bw,q,bx,by,r,bz,bA,bB,s,bC,bD,t,bE,bF,bG,u int64
var bH,bI,v,bJ,bK,bL,w,bM,bN,x,bO,bP,bQ,y,bR,bS int64
var z,bT,bU,bV,A,bW,bX,B,bY,bZ,b0,C,b1,b2,D,b3 int64
var b4,b5,db,dc,dd,de,df,dg,E,b6,b7,F,b8,b9,ca,G int64
var cb,cc,H,cd,ce,cf,I,cg,ch,J,ci,cj,ck,K,cl,cm int64
var L,cn,co,cp,N,cq,cr,O,cs,ct,cu,P,cv,cw,Q,cx int64
var cy,cz,R,cA,cB,S,cC,cD,cE,T,cF,cG,U,cH,cI,cJ int64
var dh,di,cK,dj,dk,cL,dl,dm int64
f=0
cM=m.G0
b=cM-32
m.G0=b
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1))=k
l= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+4)=l
cN= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+8)=cN
cO= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+12)=cO
cP= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+16)=cP
cQ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1)+20)=cQ
cR= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+24)=cR
cS= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+28)=cS
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
e=l2<<8+25277216
V= *_i32(a,uint32(e-2320))
W= *_i32(a,uint32(e-2544))
c=base.I64_extend_i32_u(l2)
c3=(d+base.I64_extend_i32_s(V*k)+base.I64_extend_i32_s(f-W*l))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(c3)
c4=(base.I64_extend_i32_s(V*l)+(d+base.I64_extend_i32_s(k*W)))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(c4)
X= *_i32(a,uint32(e-2480))
Y= *_i32(a,uint32(l1)+12)
Z= *_i32(a,uint32(e-2384))
aa= *_i32(a,uint32(l1)+8)
c5=(base.I64_extend_i32_s(f-X*Y)+(d+base.I64_extend_i32_s(Z*aa)))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(c5)
c6=(base.I64_extend_i32_s(Z*Y)+(d+base.I64_extend_i32_s(aa*X)))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(c6)
ab= *_i32(a,uint32(e-2416))
ac= *_i32(a,uint32(l1)+20)
ad= *_i32(a,uint32(e-2448))
ae= *_i32(a,uint32(l1)+16)
c7=(base.I64_extend_i32_s(f-ab*ac)+(d+base.I64_extend_i32_s(ad*ae)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(c7)
c8=(base.I64_extend_i32_s(ad*ac)+(d+base.I64_extend_i32_s(ae*ab)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(c8)
af= *_i32(a,uint32(e-2352))
ag= *_i32(a,uint32(l1)+28)
ah= *_i32(a,uint32(e-2512))
ai= *_i32(a,uint32(l1)+24)
c9=(base.I64_extend_i32_s(f-af*ag)+(d+base.I64_extend_i32_s(ah*ai)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(c9)
da=(base.I64_extend_i32_s(ah*ag)+(d+base.I64_extend_i32_s(ai*af)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(da)
aj= *_i32(a,uint32(b)+16)
ak= *_i32(a,uint32(b))
al=aj+ak
am=int32(*_i8(a,uint32(l3)+3))
if f<am{o=1
bs=o<<(uint(base.I64_extend_i32_u(am)-o)%64)
bt=0-bs
p=base.I64_extend_i32_s(al)
bu=bs-o
if p<bu{bv=p
}else{bv=bu
}
if p<bt{bw=bt
}else{bw=bv
}
an=base.I32_wrap_i64(bw)
}else{an=al
}
*_i32(a,uint32(l1))=an
ao= *_i32(a,uint32(b)+20)
ap= *_i32(a,uint32(b)+4)
aq=ao+ap
ar=int32(*_i8(a,uint32(l3)+3))
if 0<ar{q=1
bx=q<<(uint(base.I64_extend_i32_u(ar)-q)%64)
by=0-bx
r=base.I64_extend_i32_s(aq)
bz=bx-q
if r<bz{bA=r
}else{bA=bz
}
if r<by{bB=by
}else{bB=bA
}
as=base.I32_wrap_i64(bB)
}else{as=aq
}
*_i32(a,uint32(l1)+4)=as
at= *_i32(a,uint32(b)+24)
au= *_i32(a,uint32(b)+8)
av=at+au
aw=int32(*_i8(a,uint32(l3)+3))
if 0<aw{s=1
bC=s<<(uint(base.I64_extend_i32_u(aw)-s)%64)
bD=0-bC
t=base.I64_extend_i32_s(av)
bE=bC-s
if t<bE{bF=t
}else{bF=bE
}
if t<bD{bG=bD
}else{bG=bF
}
ax=base.I32_wrap_i64(bG)
}else{ax=av
}
*_i32(a,uint32(l1)+8)=ax
ay= *_i32(a,uint32(b)+28)
az= *_i32(a,uint32(b)+12)
aA=ay+az
aB=int32(*_i8(a,uint32(l3)+3))
if 0<aB{u=1
bH=u<<(uint(base.I64_extend_i32_u(aB)-u)%64)
bI=0-bH
v=base.I64_extend_i32_s(aA)
bJ=bH-u
if v<bJ{bK=v
}else{bK=bJ
}
if v<bI{bL=bI
}else{bL=bK
}
aC=base.I32_wrap_i64(bL)
}else{aC=aA
}
*_i32(a,uint32(l1)+12)=aC
aD=ak-aj
aE=int32(*_i8(a,uint32(l3)+3))
if 0<aE{w=1
bM=w<<(uint(base.I64_extend_i32_u(aE)-w)%64)
bN=0-bM
x=base.I64_extend_i32_s(aD)
bO=bM-w
if x<bO{bP=x
}else{bP=bO
}
if x<bN{bQ=bN
}else{bQ=bP
}
aF=base.I32_wrap_i64(bQ)
}else{aF=aD
}
*_i32(a,uint32(l1)+16)=aF
aG=ap-ao
aH=int32(*_i8(a,uint32(l3)+3))
if 0<aH{y=1
bR=y<<(uint(base.I64_extend_i32_u(aH)-y)%64)
bS=0-bR
z=base.I64_extend_i32_s(aG)
bT=bR-y
if z<bT{bU=z
}else{bU=bT
}
if z<bS{bV=bS
}else{bV=bU
}
aI=base.I32_wrap_i64(bV)
}else{aI=aG
}
*_i32(a,uint32(l1)+20)=aI
aJ=au-at
aK=int32(*_i8(a,uint32(l3)+3))
if 0<aK{A=1
bW=A<<(uint(base.I64_extend_i32_u(aK)-A)%64)
bX=0-bW
B=base.I64_extend_i32_s(aJ)
bY=bW-A
if B<bY{bZ=B
}else{bZ=bY
}
if B<bX{b0=bX
}else{b0=bZ
}
aL=base.I32_wrap_i64(b0)
}else{aL=aJ
}
*_i32(a,uint32(l1)+24)=aL
aM=az-ay
aN=int32(*_i8(a,uint32(l3)+3))
if 0<aN{C=1
b1=C<<(uint(base.I64_extend_i32_u(aN)-C)%64)
b2=0-b1
D=base.I64_extend_i32_s(aM)
b3=b1-C
if D<b3{b4=D
}else{b4=b3
}
if D<b2{b5=b2
}else{b5=b4
}
aO=base.I32_wrap_i64(b5)
}else{aO=aM
}
*_i32(a,uint32(l1)+28)=aO
db= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=db
dc= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=dc
n=0
i= *_i32(a,uint32(e-2496))
aP= *_i32(a,uint32(l1)+20)
j= *_i32(a,uint32(e-2368))
aQ= *_i32(a,uint32(l1)+16)
dd=(base.I64_extend_i32_s(n-i*aP)+(d+base.I64_extend_i32_s(j*aQ)))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(dd)
de=(base.I64_extend_i32_s(j*aP)+(d+base.I64_extend_i32_s(i*aQ)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(de)
aR= *_i32(a,uint32(l1)+28)
aS= *_i32(a,uint32(l1)+24)
df=(base.I64_extend_i32_s(j*aR)+(d+base.I64_extend_i32_s(i*aS)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(df)
dg=(base.I64_extend_i32_s(i*aR)+(d+base.I64_extend_i32_s(n-j*aS)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(dg)
aT= *_i32(a,uint32(b)+8)
aU= *_i32(a,uint32(b))
aV=aT+aU
aW=int32(*_i8(a,uint32(l3)+5))
if n<aW{E=1
b6=E<<(uint(base.I64_extend_i32_u(aW)-E)%64)
b7=0-b6
F=base.I64_extend_i32_s(aV)
b8=b6-E
if F<b8{b9=F
}else{b9=b8
}
if F<b7{ca=b7
}else{ca=b9
}
aX=base.I32_wrap_i64(ca)
}else{aX=aV
}
*_i32(a,uint32(l1))=aX
aY= *_i32(a,uint32(b)+12)
aZ= *_i32(a,uint32(b)+4)
a0=aY+aZ
a1=int32(*_i8(a,uint32(l3)+5))
if 0<a1{G=1
cb=G<<(uint(base.I64_extend_i32_u(a1)-G)%64)
cc=0-cb
H=base.I64_extend_i32_s(a0)
cd=cb-G
if H<cd{ce=H
}else{ce=cd
}
if H<cc{cf=cc
}else{cf=ce
}
a2=base.I32_wrap_i64(cf)
}else{a2=a0
}
*_i32(a,uint32(l1)+4)=a2
a3=aU-aT
a4=int32(*_i8(a,uint32(l3)+5))
if 0<a4{I=1
cg=I<<(uint(base.I64_extend_i32_u(a4)-I)%64)
ch=0-cg
J=base.I64_extend_i32_s(a3)
ci=cg-I
if J<ci{cj=J
}else{cj=ci
}
if J<ch{ck=ch
}else{ck=cj
}
a5=base.I32_wrap_i64(ck)
}else{a5=a3
}
*_i32(a,uint32(l1)+8)=a5
a6=aZ-aY
a7=int32(*_i8(a,uint32(l3)+5))
if 0<a7{K=1
cl=K<<(uint(base.I64_extend_i32_u(a7)-K)%64)
cm=0-cl
L=base.I64_extend_i32_s(a6)
cn=cl-K
if L<cn{co=L
}else{co=cn
}
if L<cm{cp=cm
}else{cp=co
}
a8=base.I32_wrap_i64(cp)
}else{a8=a6
}
*_i32(a,uint32(l1)+12)=a8
a9= *_i32(a,uint32(b)+24)
ba= *_i32(a,uint32(b)+16)
bb=a9+ba
bc=int32(*_i8(a,uint32(l3)+5))
if 0<bc{N=1
cq=N<<(uint(base.I64_extend_i32_u(bc)-N)%64)
cr=0-cq
O=base.I64_extend_i32_s(bb)
cs=cq-N
if O<cs{ct=O
}else{ct=cs
}
if O<cr{cu=cr
}else{cu=ct
}
bd=base.I32_wrap_i64(cu)
}else{bd=bb
}
*_i32(a,uint32(l1)+16)=bd
be= *_i32(a,uint32(b)+28)
bf= *_i32(a,uint32(b)+20)
bg=be+bf
bh=int32(*_i8(a,uint32(l3)+5))
if 0<bh{P=1
cv=P<<(uint(base.I64_extend_i32_u(bh)-P)%64)
cw=0-cv
Q=base.I64_extend_i32_s(bg)
cx=cv-P
if Q<cx{cy=Q
}else{cy=cx
}
if Q<cw{cz=cw
}else{cz=cy
}
bi=base.I32_wrap_i64(cz)
}else{bi=bg
}
*_i32(a,uint32(l1)+20)=bi
bj=ba-a9
bk=int32(*_i8(a,uint32(l3)+5))
if 0<bk{R=1
cA=R<<(uint(base.I64_extend_i32_u(bk)-R)%64)
cB=0-cA
S=base.I64_extend_i32_s(bj)
cC=cA-R
if S<cC{cD=S
}else{cD=cC
}
if S<cB{cE=cB
}else{cE=cD
}
bl=base.I32_wrap_i64(cE)
}else{bl=bj
}
*_i32(a,uint32(l1)+24)=bl
bm=bf-be
bn=int32(*_i8(a,uint32(l3)+5))
if 0<bn{T=1
cF=T<<(uint(base.I64_extend_i32_u(bn)-T)%64)
cG=0-cF
U=base.I64_extend_i32_s(bm)
cH=cF-T
if U<cH{cI=U
}else{cI=cH
}
if U<cG{cJ=cG
}else{cJ=cI
}
bo=base.I32_wrap_i64(cJ)
}else{bo=bm
}
*_i32(a,uint32(l1)+28)=bo
dh= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=dh
di= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=di
g= *_i32(a,uint32(e-2432))
cT= *_i32(a,uint32(l1)+8)
cK=d+base.I64_extend_i32_s(g*cT)
bp= *_i32(a,uint32(l1)+12)
h=0
bq=h-g
dj=(cK+base.I64_extend_i32_s(bp*bq))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(dj)
dk=(cK+base.I64_extend_i32_s(bp*g))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(dk)
cU= *_i32(a,uint32(l1)+24)
cL=d+base.I64_extend_i32_s(g*cU)
br= *_i32(a,uint32(l1)+28)
dl=(cL+base.I64_extend_i32_s(br*bq))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(dl)
dm=(cL+base.I64_extend_i32_s(br*g))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(dm)
cV= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=cV
cW= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+8)=cW
cX= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+16)=cX
cY= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+24)=cY
cZ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+4)=h-cZ
c0= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+12)=h-c0
c1= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+20)=h-c1
c2= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+28)=h-c2
m.G0=b+32
return
}
func Fn29815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var z,a0,c,aq,ar,as,n,o,at,p,a1,b,A,B,C,D int32
var q,a2,au,E,F,G,H,r,a3,av,aw,d,f,I,e,ax int32
var ay,az,J,aA,aB,s,aC,aD,aE,K,aF,aG,t,aH,g,h int32
var L,aI,N,aJ,aK,a4,aL,a5,O,a6,P,Q,R,S,i,T int32
var aM,U,a7,a8,a9,V,aN,u,W,X,Y,Z,ba,j,k,aa int32
var aO,v,aP,bb,aQ,aR,bc,aS,bd,aT,ab,ac,ad,ae,l,af int32
var aU,ag,be,bf,bg,ah,aV,ai,aj,ak,bh,aW,al,am,w,x int32
var an,y,aX,aY,aZ int32
var ao,ap int64
z=0
a0=m.G0
c=a0-256
m.G0=c
if z<l3{aq=l3
}else{aq=z
}
ar=0
if ar<l4{as=l4
}else{as=ar
}
n=z
ao=0
for{if n!=aq{o=0
ap=ao
for{if o==as{break
}
at=l0+n*(l1<<3)+o<<3
p=0
a1=m.G0
b=a1-512
m.G0=b
if l2==p{A=at
B=p
C=c
for{if B==8{break
}
D=C
q=0
for{if q!=8{a2=int32(*_u8(a,uint32(A+q)))
*_i32(a,uint32(D))=a2<<2
D=D+4
q=q+1
continue
}
break
break
}
A=A+l1
B=B+1
C=C+32
continue
break
}
}else{au=1
E=at<<(uint(au)%32)
F=p
G=c
for{if F==8{break
}
H=G
r=0
for{if r!=16{a3=int32(*_u16(a,uint32(E+r)))
av=2
*_i32(a,uint32(H))=a3<<(uint(av)%32)
H=H+4
r=r+av
continue
}
break
break
}
E=E+l1<<(uint(au)%32)
F=F+1
G=G+32
continue
break
}
}
aw=8
d=aw
f=aw
I=p
for{if I!=3{e=1
ax=(d+e)>>(uint(e)%32)
ay=(f+e)>>(uint(e)%32)
az=2
J=ay<<(uint(az)%32)
aA=f<<(uint(az)%32)
aB=int32(uint32(f)>>(uint(e)%32))
s=0
for{if d==s{break
}
t=c+s<<5
if aA!=0{base.MemoryCopy(m,b,t,aA)
}else{}
aH=t+J
g=b
h=t
L=aB-e
for{aI=h+J
N= *_i32(a,uint32(g))
aJ=N<<1
if L!=0{*_i32(a,uint32(h))=aJ
aK=4
a4= *_i32(a,uint32(g+aK))
aL=g+8
a5= *_i32(a,uint32(aL))
O=1
*_i32(a,uint32(aI))=a4-(N+a5+O)>>(uint(O)%32)
g=aL
h=h+aK
L=L-O
continue
}
break
break
}
*_i32(a,uint32(h))=aJ
a6= *_i32(a,uint32(g+4))
*_i32(a,uint32(aI))=a6-N
Q=aB
S=aH
T=t
U=aH
P=Q
R=S
i=T
aM=U
for{if P!=0{a7= *_i32(a,uint32(i))
a8= *_i32(a,uint32(aM))
a9= *_i32(a,uint32(i+J))
V=1
*_i32(a,uint32(i))=a7+(a8+a9+V)>>(uint(V)%32)
aN=4
Q=P-V
S=R+aN
T=i+aN
U=R
P=Q
R=S
i=T
aM=U
continue
}
break
break
}
s=s+1
continue
break
}
aC=1
aD=int32(uint32(d)>>(uint(aC)%32))
aE=2
K=ax<<(uint(aE)%32)
aF=b+K
aG=b+d<<(uint(aE)%32)
u=c
W=0
for{if W==f{break
}
X=aG
Y=u
Z=d
for{if Z!=0{ba= *_i32(a,uint32(Y))
*_i32(a,uint32(X))=ba
X=X+4
Y=Y+32
Z=Z-1
continue
}
break
break
}
j=aG
k=b
aa=aD-aC
for{aO=k+K
v= *_i32(a,uint32(j))
if aa!=0{*_i32(a,uint32(k))=v
aP=4
bb= *_i32(a,uint32(j+aP))
aQ=1
aR=j+8
bc= *_i32(a,uint32(aR))
aS=2
*_i32(a,uint32(aO))=(bb<<(uint(aQ)%32)-(v+bc)+aS)>>(uint(aS)%32)
j=aR
k=k+aP
aa=aa-aQ
continue
}
break
break
}
*_i32(a,uint32(k))=v
bd= *_i32(a,uint32(j+4))
aT=1
*_i32(a,uint32(aO))=(bd-v+aT)>>(uint(aT)%32)
ac=aD
ae=aF
af=b
ag=aF
ab=ac
ad=ae
l=af
aU=ag
for{if ab!=0{be= *_i32(a,uint32(l))
bf= *_i32(a,uint32(aU))
bg= *_i32(a,uint32(l+K))
ah=1
*_i32(a,uint32(l))=be+(bf+bg+ah)>>(uint(ah)%32)
aV=4
ac=ab-ah
ae=ad+aV
af=l+aV
ag=ad
ab=ac
ad=ae
l=af
aU=ag
continue
}
break
break
}
ai=b
aj=u
ak=d
for{if ak==0{break
}
bh= *_i32(a,uint32(ai))
*_i32(a,uint32(aj))=bh
ai=ai+4
aj=aj+32
ak=ak-1
continue
break
}
u=u+4
W=W+1
continue
break
}
d=ax
f=ay
I=I+1
continue
}
break
break
}
m.G0=b+512
aW=0
al=c
am=aW
w=aW
for{if w!=8{x=0
an=al
y=am
for{if x==8{break
}
if base.B2i32(uint32(x)<4)&base.B2i32(uint32(w)<=3)==0{aX= *_i32(a,uint32(an))
aY=aX>>31
aZ=y+(aX^aY-aY)
}else{aZ=y
}
x=x+1
an=an+4
y=aZ
continue
break
}
al=al+32
am=y
w=w+1
continue
}
break
break
}
o=o+1
ap=ap+base.I64_extend_i32_u(am)
continue
break
}
n=n+1
ao=ap
continue
}
break
break
}
m.G0=c+256
return ao
}
func Fn29844(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aW,aX,aY,n,B,o,C,aZ,D,a0,E,a1,a2,a3,a4,a5 int32
var p,h,a6,F,Z,aa,ab,q,G,H,f,r,a7,I,a8,J int32
var a9,ba,bb,bc,bd,s,i,ac,K,ad,j,t,L,ae,af,be int32
var N,bf,O,bg,bh,bi,bj,bk,u,k,ag,P,ah,ai,bl,bm int32
var v,aj,ak,Q,bn,R,bo,bp,bq,br,bs,w,g,al,am,an int32
var x,ao,bt,bu,bv,S int32
var bw,ap,b,aq,ar,as,at,au,T,bx,by,bz,y,U,av,aw int64
var V,ax,c,ay,az,aA,aB,aC,W,aD,bA,bB,bC,bD,l,aE int64
var aF,z,aG,d,aH,aI,aJ,aK,aL,X,aM,bE,bF,bG,bH,A int64
var aN,bI,aO,e,aP,aQ,aR,aS,aT,Y,bJ,bK,bL,aU,aV int64
if l4<=15{goto j
}
k:S=16
a:return S
j:aW= *_i32(a,uint32(l1+l4<<2))
aX= *_i32(a,uint32(l0)+12)
aY= *_i32(a,uint32(l0)+8)
n=aX
B=aY
o=l4
C=aW+l2*11
l:aZ=int32(*_u8(a,uint32(C)))
if 0<=n{p=n
goto b
}
D= *_i32(a,uint32(l0)+16)
a0= *_i32(a,uint32(l0)+24)
if uint32(D)<uint32(a0){goto m
}
E= *_i32(a,uint32(l0)+16)
a1= *_i32(a,uint32(l0)+20)
if uint32(E)<uint32(a1){goto n
}
a3= *_i32(a,uint32(l0)+28)
if a3==0{goto o
}
*_i32(a,uint32(l0)+12)=0
c:a5= *_i32(a,uint32(l0)+12)
p=a5
b:h=int32(uint32(B*aZ)>>8)
y= *_i64(a,uint32(l0))
U=base.I64_extend_i32_u(p)
a6=base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(U)%64))))<=uint32(h))
if a6==0{goto p
}
aw=y
F=h+1
q:Z=base.I32_clz(F)^24
aa=p-Z
*_i32(a,uint32(l0)+12)=aa
ab=F<<(uint(Z)%32)-1
*_i32(a,uint32(l0)+8)=ab
if uint32(base.I32_wrap_i64(int64(uint64(y)>>(uint(U)%64))))<=uint32(h){S=o
goto a
}
q=aa
G=ab
V=aw
H=l1+4+o<<2
f=o
r=C
r:a7=int32(*_u8(a,uint32(r)+1))
if 0<=q{s=q
l=V
goto d
}
I= *_i32(a,uint32(l0)+16)
a8= *_i32(a,uint32(l0)+24)
if uint32(I)<uint32(a8){goto s
}
J= *_i32(a,uint32(l0)+16)
a9= *_i32(a,uint32(l0)+20)
if uint32(J)<uint32(a9){goto t
}
bb= *_i32(a,uint32(l0)+28)
if bb==0{goto u
}
*_i32(a,uint32(l0)+12)=0
e:bD= *_i64(a,uint32(l0))
bd= *_i32(a,uint32(l0)+12)
s=bd
l=bD
d:i=int32(uint32(G*a7)>>8)
aE=base.I64_extend_i32_u(s)
ac=base.I32_wrap_i64(int64(uint64(l)>>(uint(aE)%64)))
if uint32(i)<uint32(ac){goto v
}
z=l
K=i+1
w:ad=base.I32_clz(K)^24
j=s-ad
*_i32(a,uint32(l0)+12)=j
t=K<<(uint(ad)%32)-1
*_i32(a,uint32(l0)+8)=t
L= *_i32(a,uint32(H))
if uint32(ac)<=uint32(i){goto x
}
be=int32(*_u8(a,uint32(r)+2))
if 0<=j{u=j
A=z
goto f
}
N= *_i32(a,uint32(l0)+16)
bf= *_i32(a,uint32(l0)+24)
if uint32(N)<uint32(bf){goto y
}
O= *_i32(a,uint32(l0)+16)
bg= *_i32(a,uint32(l0)+20)
if uint32(O)<uint32(bg){goto z
}
bi= *_i32(a,uint32(l0)+28)
if bi==0{goto A
}
*_i32(a,uint32(l0)+12)=0
g:bH= *_i64(a,uint32(l0))
bk= *_i32(a,uint32(l0)+12)
u=bk
A=bH
f:k=int32(uint32(t*be)>>8)
aN=base.I64_extend_i32_u(u)
ag=base.I32_wrap_i64(int64(uint64(A)>>(uint(aN)%64)))
if uint32(k)<uint32(ag){goto B
}
P=k+1
C:ah=base.I32_clz(P)^24
ai=u-ah
*_i32(a,uint32(l0)+12)=ai
*_i32(a,uint32(l0)+8)=P<<(uint(ah)%32)-1
if uint32(ag)<=uint32(k){goto D
}
bl=Fn29847(m,l0,r)
a=m.M
bm= *_i32(a,uint32(l0)+12)
v=bm
aj=bl
ak=L+22
E:if 0<=v{w=v
goto h
}
Q= *_i32(a,uint32(l0)+16)
bn= *_i32(a,uint32(l0)+24)
if uint32(Q)<uint32(bn){goto F
}
R= *_i32(a,uint32(l0)+16)
bo= *_i32(a,uint32(l0)+20)
if uint32(R)<uint32(bo){goto G
}
bq= *_i32(a,uint32(l0)+28)
if bq==0{goto H
}
*_i32(a,uint32(l0)+12)=0
i:bs= *_i32(a,uint32(l0)+12)
w=bs
h:g=1
al=w-g
*_i32(a,uint32(l0)+12)=al
am= *_i32(a,uint32(l0)+8)
an=int32(uint32(am)>>(uint(g)%32))
aU= *_i64(a,uint32(l0))
aV=base.I64_extend_i32_u(w)
x=(an-base.I32_wrap_i64(int64(uint64(aU)>>(uint(aV)%64))))>>31
ao=x+am|g
*_i32(a,uint32(l0)+8)=ao
*_i64(a,uint32(l0))=aU-base.I64_extend_i32_u(x&(an+g))<<(uint(aV)%64)
bt=int32(*_u8(a,uint32(f)+uint32(_consts[135])))
bu= *_i32(a,uint32(l3+base.B2i32(0<f)<<2))
bv=bu*(x^aj-x)
*_u16(a,uint32(l5+bt<<(uint(g)%32)))=uint16(bv)
if f<15{n=al
B=ao
o=f+g
C=ak
goto l
}
goto k
m: *_i32(a,uint32(l0)+16)=D+7
bw= *_i64(a,uint32(l0))
ap=56
b= *_i64(a,uint32(D))
aq=65280
ar=40
as=16711680
at=24
au=4278190080
T=8
*_i64(a,uint32(l0))=bw<<(uint(ap)%64)|int64(uint64(b<<(uint(ap)%64)|b&aq<<(uint(ar)%64)|(b&as<<(uint(at)%64)|b&au<<(uint(T)%64))|(int64(uint64(b)>>(uint(ar)%64))&aq|(int64(uint64(b)>>(uint(T)%64))&au|int64(uint64(b)>>(uint(at)%64))&as)))>>(uint(T)%64))
p=n+56
goto b
n: *_i32(a,uint32(l0)+16)=E+1
a2= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=a2+8
bx=int64(*_u8(a,uint32(E)))
by= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bx|by<<8
goto c
o: *_i32(a,uint32(l0)+28)=1
bz= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bz<<8
a4= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=a4+8
goto c
p:av=y-base.I64_extend_i32_u(h+1)<<(uint(U)%64)
*_i64(a,uint32(l0))=av
aw=av
F=B-h
goto q
s: *_i32(a,uint32(l0)+16)=I+7
ax=56
c= *_i64(a,uint32(I))
ay=65280
az=40
aA=16711680
aB=24
aC=4278190080
W=8
aD=V<<(uint(ax)%64)|int64(uint64(c<<(uint(ax)%64)|c&ay<<(uint(az)%64)|(c&aA<<(uint(aB)%64)|c&aC<<(uint(W)%64))|(int64(uint64(c)>>(uint(az)%64))&ay|(int64(uint64(c)>>(uint(W)%64))&aC|int64(uint64(c)>>(uint(aB)%64))&aA)))>>(uint(W)%64))
*_i64(a,uint32(l0))=aD
s=q+56
l=aD
goto d
t: *_i32(a,uint32(l0)+16)=J+1
ba= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=ba+8
bA=int64(*_u8(a,uint32(J)))
bB= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bA|bB<<8
goto e
u: *_i32(a,uint32(l0)+28)=1
bC= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bC<<8
bc= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bc+8
goto e
v:aF=l-base.I64_extend_i32_u(i+1)<<(uint(aE)%64)
*_i64(a,uint32(l0))=aF
z=aF
K=G-i
goto w
x:ae=16
af=f+1
if af!=ae{q=j
G=t
V=z
H=H+4
f=af
r=L
goto r
}
S=ae
goto a
y: *_i32(a,uint32(l0)+16)=N+7
aG=56
d= *_i64(a,uint32(N))
aH=65280
aI=40
aJ=16711680
aK=24
aL=4278190080
X=8
aM=z<<(uint(aG)%64)|int64(uint64(d<<(uint(aG)%64)|d&aH<<(uint(aI)%64)|(d&aJ<<(uint(aK)%64)|d&aL<<(uint(X)%64))|(int64(uint64(d)>>(uint(aI)%64))&aH|(int64(uint64(d)>>(uint(X)%64))&aL|int64(uint64(d)>>(uint(aK)%64))&aJ)))>>(uint(X)%64))
*_i64(a,uint32(l0))=aM
u=j+56
A=aM
goto f
z: *_i32(a,uint32(l0)+16)=O+1
bh= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bh+8
bE=int64(*_u8(a,uint32(O)))
bF= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bE|bF<<8
goto g
A: *_i32(a,uint32(l0)+28)=1
bG= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bG<<8
bj= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bj+8
goto g
B: *_i64(a,uint32(l0))=A-base.I64_extend_i32_u(k+1)<<(uint(aN)%64)
P=t-k
goto C
D:v=ai
aj=1
ak=L+11
goto E
F: *_i32(a,uint32(l0)+16)=Q+7
bI= *_i64(a,uint32(l0))
aO=56
e= *_i64(a,uint32(Q))
aP=65280
aQ=40
aR=16711680
aS=24
aT=4278190080
Y=8
*_i64(a,uint32(l0))=bI<<(uint(aO)%64)|int64(uint64(e<<(uint(aO)%64)|e&aP<<(uint(aQ)%64)|(e&aR<<(uint(aS)%64)|e&aT<<(uint(Y)%64))|(int64(uint64(e)>>(uint(aQ)%64))&aP|(int64(uint64(e)>>(uint(Y)%64))&aT|int64(uint64(e)>>(uint(aS)%64))&aR)))>>(uint(Y)%64))
w=v+56
goto h
G: *_i32(a,uint32(l0)+16)=R+1
bp= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=bp+8
bJ=int64(*_u8(a,uint32(R)))
bK= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bJ|bK<<8
goto i
H: *_i32(a,uint32(l0)+28)=1
bL= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=bL<<8
br= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=br+8
goto i
}
func Fn30344(m*base.Module,l0 int32,l1 int32){a:=m.M
var ax,c,q,r,ay,az,s,aA,aB,aC,t,aD,aE,d,u,v int32
var aF,w,aG,aH,aI,x,aJ,aK,e,y,z,aL,A,B,aM,aN int32
var C,aO,aP,aQ,D,aR,aS,f,E,F,aT,G,aU,aV,aW,H int32
var aX,aY,aZ,a0,a1,a2,a3,a4,g,I,J,a5,a6,K,a7,a8 int32
var a9,L,ba,bb,h,N,O,P,bc,bd,Q,be,bf,bg,R,bh int32
var bi,i,S,T,bj,U,bk,bl,bm,V,bn,bo,j,W,X,Y int32
var bp,bq,Z,br,bs,bt,aa,bu,bv,k,ab,ac,bw,ad,bx,by int32
var bz,ae,bA,bB,l,af,ag,bC,bD,ah,bE,bF,bG,ai,bH,bI int32
var bJ,bK,b,aj,n,ak,al,bL,bM,am,bN,bO,bP,an,bQ,bR int32
var o,ao,ap,bS,bT,bU,bV,aq,bW,bX,bY,ar,bZ,b0,p,as int32
var at,b1,b2,au,b3,b4,b5,av,b6,b7,aw,b8 int32
ax=l1
c= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(c))
r=1
*_i32(a,uint32(c))=q+r
ay=255
*_u8(a,uint32(q))=uint8(ay)
az= *_i32(a,uint32(c)+4)
s=az-r
*_i32(a,uint32(c)+4)=s
if s!=0{goto b
}
aA= *_i32(a,uint32(c)+12)
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto b
}
t= *_i32(a,uint32(l0))
*_i32(a,uint32(t)+20)=24
aD= *_i32(a,uint32(t))
m.T0[aD].(func(*base.Module,int32))(m,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b:d= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(d))
v=1
*_i32(a,uint32(d))=u+v
*_u8(a,uint32(u))=uint8(ax)
aF= *_i32(a,uint32(d)+4)
w=aF-v
*_i32(a,uint32(d)+4)=w
if w!=0{goto c
}
aG= *_i32(a,uint32(d)+12)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto c
}
x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+20)=24
aJ= *_i32(a,uint32(x))
m.T0[aJ].(func(*base.Module,int32))(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c:e= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(e))
z=1
*_i32(a,uint32(e))=y+z
aL= *_i32(a,uint32(l0)+60)
A=8
B=aL*3+A
aM=int32(uint32(B)>>(uint(A)%32))
*_u8(a,uint32(y))=uint8(aM)
aN= *_i32(a,uint32(e)+4)
C=aN-z
*_i32(a,uint32(e)+4)=C
if C!=0{goto d
}
aO= *_i32(a,uint32(e)+12)
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto d
}
D= *_i32(a,uint32(l0))
*_i32(a,uint32(D)+20)=24
aR= *_i32(a,uint32(D))
m.T0[aR].(func(*base.Module,int32))(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
d:f= *_i32(a,uint32(l0)+24)
E= *_i32(a,uint32(f))
F=1
*_i32(a,uint32(f))=E+F
*_u8(a,uint32(E))=uint8(B)
aT= *_i32(a,uint32(f)+4)
G=aT-F
*_i32(a,uint32(f)+4)=G
if G!=0{goto e
}
aU= *_i32(a,uint32(f)+12)
aV=m.T0[aU].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto e
}
H= *_i32(a,uint32(l0))
*_i32(a,uint32(H)+20)=24
aX= *_i32(a,uint32(H))
m.T0[aX].(func(*base.Module,int32))(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
e:aZ= *_i32(a,uint32(l0)+32)
if aZ<=65535{goto p
}
q:a1= *_i32(a,uint32(l0))
*_i64(a,uint32(a1)+20)=281470681743401
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(a2))
m.T0[a3].(func(*base.Module,int32))(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
r:g= *_i32(a,uint32(l0)+24)
I= *_i32(a,uint32(g))
J=1
*_i32(a,uint32(g))=I+J
a5= *_i32(a,uint32(l0)+56)
*_u8(a,uint32(I))=uint8(a5)
a6= *_i32(a,uint32(g)+4)
K=a6-J
*_i32(a,uint32(g)+4)=K
if K!=0{goto f
}
a7= *_i32(a,uint32(g)+12)
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto f
}
L= *_i32(a,uint32(l0))
*_i32(a,uint32(L)+20)=24
ba= *_i32(a,uint32(L))
m.T0[ba].(func(*base.Module,int32))(m,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
f:h= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(h))
O=1
*_i32(a,uint32(h))=N+O
P= *_i32(a,uint32(l0)+32)
bc=int32(uint32(P)>>8)
*_u8(a,uint32(N))=uint8(bc)
bd= *_i32(a,uint32(h)+4)
Q=bd-O
*_i32(a,uint32(h)+4)=Q
if Q!=0{goto g
}
be= *_i32(a,uint32(h)+12)
bf=m.T0[be].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf!=0{goto g
}
R= *_i32(a,uint32(l0))
*_i32(a,uint32(R)+20)=24
bh= *_i32(a,uint32(R))
m.T0[bh].(func(*base.Module,int32))(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g:i= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(i))
T=1
*_i32(a,uint32(i))=S+T
*_u8(a,uint32(S))=uint8(P)
bj= *_i32(a,uint32(i)+4)
U=bj-T
*_i32(a,uint32(i)+4)=U
if U!=0{goto h
}
bk= *_i32(a,uint32(i)+12)
bl=m.T0[bk].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto h
}
V= *_i32(a,uint32(l0))
*_i32(a,uint32(V)+20)=24
bn= *_i32(a,uint32(V))
m.T0[bn].(func(*base.Module,int32))(m,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
h:j= *_i32(a,uint32(l0)+24)
W= *_i32(a,uint32(j))
X=1
*_i32(a,uint32(j))=W+X
Y= *_i32(a,uint32(l0)+28)
bp=int32(uint32(Y)>>8)
*_u8(a,uint32(W))=uint8(bp)
bq= *_i32(a,uint32(j)+4)
Z=bq-X
*_i32(a,uint32(j)+4)=Z
if Z!=0{goto i
}
br= *_i32(a,uint32(j)+12)
bs=m.T0[br].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs!=0{goto i
}
aa= *_i32(a,uint32(l0))
*_i32(a,uint32(aa)+20)=24
bu= *_i32(a,uint32(aa))
m.T0[bu].(func(*base.Module,int32))(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
i:k= *_i32(a,uint32(l0)+24)
ab= *_i32(a,uint32(k))
ac=1
*_i32(a,uint32(k))=ab+ac
*_u8(a,uint32(ab))=uint8(Y)
bw= *_i32(a,uint32(k)+4)
ad=bw-ac
*_i32(a,uint32(k)+4)=ad
if ad!=0{goto j
}
bx= *_i32(a,uint32(k)+12)
by=m.T0[bx].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{goto j
}
ae= *_i32(a,uint32(l0))
*_i32(a,uint32(ae)+20)=24
bA= *_i32(a,uint32(ae))
m.T0[bA].(func(*base.Module,int32))(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
j:l= *_i32(a,uint32(l0)+24)
af= *_i32(a,uint32(l))
ag=1
*_i32(a,uint32(l))=af+ag
bC= *_i32(a,uint32(l0)+60)
*_u8(a,uint32(af))=uint8(bC)
bD= *_i32(a,uint32(l)+4)
ah=bD-ag
*_i32(a,uint32(l)+4)=ah
if ah!=0{goto k
}
bE= *_i32(a,uint32(l)+12)
bF=m.T0[bE].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{goto k
}
ai= *_i32(a,uint32(l0))
*_i32(a,uint32(ai)+20)=24
bH= *_i32(a,uint32(ai))
m.T0[bH].(func(*base.Module,int32))(m,l0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
k:bJ= *_i32(a,uint32(l0)+60)
if 0<bJ{goto s
}
l:return
a:return
p:a0= *_i32(a,uint32(l0)+28)
if a0<65536{goto r
}
goto q
s:bK= *_i32(a,uint32(l0)+68)
b=bK
aj=0
t:n= *_i32(a,uint32(l0)+24)
ak= *_i32(a,uint32(n))
al=1
*_i32(a,uint32(n))=ak+al
bL= *_i32(a,uint32(b))
*_u8(a,uint32(ak))=uint8(bL)
bM= *_i32(a,uint32(n)+4)
am=bM-al
*_i32(a,uint32(n)+4)=am
if am!=0{goto m
}
bN= *_i32(a,uint32(n)+12)
bO=m.T0[bN].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto m
}
an= *_i32(a,uint32(l0))
*_i32(a,uint32(an)+20)=24
bQ= *_i32(a,uint32(an))
m.T0[bQ].(func(*base.Module,int32))(m,l0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
m:o= *_i32(a,uint32(l0)+24)
ao= *_i32(a,uint32(o))
ap=1
*_i32(a,uint32(o))=ao+ap
bS= *_i32(a,uint32(b+12))
bT= *_i32(a,uint32(b+8))
bU=bS+bT<<4
*_u8(a,uint32(ao))=uint8(bU)
bV= *_i32(a,uint32(o)+4)
aq=bV-ap
*_i32(a,uint32(o)+4)=aq
if aq!=0{goto n
}
bW= *_i32(a,uint32(o)+12)
bX=m.T0[bW].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX!=0{goto n
}
ar= *_i32(a,uint32(l0))
*_i32(a,uint32(ar)+20)=24
bZ= *_i32(a,uint32(ar))
m.T0[bZ].(func(*base.Module,int32))(m,l0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
n:p= *_i32(a,uint32(l0)+24)
as= *_i32(a,uint32(p))
at=1
*_i32(a,uint32(p))=as+at
b1= *_i32(a,uint32(b+16))
*_u8(a,uint32(as))=uint8(b1)
b2= *_i32(a,uint32(p)+4)
au=b2-at
*_i32(a,uint32(p)+4)=au
if au!=0{goto o
}
b3= *_i32(a,uint32(p)+12)
b4=m.T0[b3].(func(*base.Module,int32)int32)(m,l0)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4!=0{goto o
}
av= *_i32(a,uint32(l0))
*_i32(a,uint32(av)+20)=24
b6= *_i32(a,uint32(av))
m.T0[b6].(func(*base.Module,int32))(m,l0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
o:aw=aj+1
b8= *_i32(a,uint32(l0)+60)
if aw<b8{b=b+84
aj=aw
goto t
}
goto l
goto l
}
func Fn30621(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aL,o,aM,aN,aO,g,aP,b,p,C,f,c,D,E,q,aQ int32
var aR,aS,aT,aU,aV,n,aW,F,r,aX,G,s,aY,aZ,H,a0 int32
var I,J,a1,K,L,N,t,d,a2,h,O,i,j,a3,a4,a5 int32
var a6,a7,a8,a9,ba,P,Q int32
var R,e,bb,k,bc,l,S,bd,T,U,be,V,bf,W,u,X float32
var bg,Y,bh,Z,aa,bi,ab,bj,ac,ad,v,ae,af,ag,ah,ai float32
var aj,ak,w,al,x,am,an,ao,bk,ap,aq,ar,as,at,y,au float32
var av,aw,ax,ay,az,aA,z,aB,aC,aD,aE,aF,aG,aH,A,aI float32
var B,aJ,aK float32
aL=m.G0
o=aL-256
m.G0=o
aM= *_i32(a,uint32(l0)+420)
aN= *_i32(a,uint32(aM)+124)
if aN==8{goto b
}
e=float32(1)
c:g= *_i32(a,uint32(l0)+324)
aP= *_i32(a,uint32(l1)+80)
b=l2
p=0
C=9
d:f=p+aP
c=p+o
D=int32(*_u16(a,uint32(b+16)))
E=int32(*_u16(a,uint32(b+32)))
if D|E!=0{n=E
goto a
}
q=0
aQ=int32(*_u16(a,uint32(b+48)))
if aQ!=0{n=q
goto a
}
aR=int32(*_u16(a,uint32(b- -64)))
if aR!=0{n=q
goto a
}
aS=int32(*_u16(a,uint32(b+80)))
if aS!=0{n=q
goto a
}
aT=int32(*_u16(a,uint32(b+96)))
if aT!=0{n=q
goto a
}
aU=int32(*_u16(a,uint32(b+112)))
if aU!=0{n=q
goto a
}
bb= *_f32(a,uint32(f))
aV=int32(*_i16(a,uint32(b)))
k=base.F32_mul(e,base.F32_mul(base.F32_mul(bb,float32(0.125)),base.F32_convert_i32_s(aV)))
*_f32(a,uint32(c))=k
*_f32(a,uint32(c+192))=k
*_f32(a,uint32(c+160))=k
*_f32(a,uint32(c+128))=k
*_f32(a,uint32(c+96))=k
*_f32(a,uint32(c- -64))=k
*_f32(a,uint32(c+32))=k
ao=k
K=224
e: *_f32(a,uint32(o+(K+p)))=ao
L=1
N=C-L
if uint32(L)<uint32(N){b=b+2
p=p+4
C=N
goto d
}
t=0
d=o
f:a2= *_i32(a,uint32(t+l3))
h=a2+l4<<1
bk= *_f32(a,uint32(d))
ap=base.F32_add(bk,float32(2048.5))
aq= *_f32(a,uint32(d+16))
ar=base.F32_add(ap,aq)
as= *_f32(a,uint32(d+8))
at= *_f32(a,uint32(d+24))
y=base.F32_add(as,at)
au=base.F32_add(ar,y)
av= *_f32(a,uint32(d+20))
aw= *_f32(a,uint32(d+12))
ax=base.F32_add(av,aw)
O=4
ay= *_f32(a,uint32(d+O))
az= *_f32(a,uint32(d+28))
aA=base.F32_add(ay,az)
z=base.F32_add(ax,aA)
i=16383
j=1
a3=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(au,z))&i<<(uint(j)%32))))
*_u16(a,uint32(h))=uint16(a3)
a4=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(au,z))&i<<(uint(j)%32))))
*_u16(a,uint32(h)+14)=uint16(a4)
aB=base.F32_sub(ap,aq)
aC=float32(1.4142135)
aD=base.F32_sub(base.F32_mul(base.F32_sub(as,at),aC),y)
aE=base.F32_add(aB,aD)
aF=base.F32_sub(av,aw)
aG=base.F32_sub(ay,az)
aH=base.F32_mul(base.F32_add(aF,aG),float32(1.847759))
A=base.F32_sub(base.F32_add(aH,base.F32_mul(aF,float32(-2.613126))),z)
a5=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(aE,A))&i<<(uint(j)%32))))
*_u16(a,uint32(h)+2)=uint16(a5)
a6=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(aE,A))&i<<(uint(j)%32))))
*_u16(a,uint32(h)+12)=uint16(a6)
aI=base.F32_sub(aB,aD)
B=base.F32_sub(base.F32_mul(base.F32_sub(aA,ax),aC),A)
a7=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(aI,B))&i<<(uint(j)%32))))
*_u16(a,uint32(h)+4)=uint16(a7)
a8=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(aI,B))&i<<(uint(j)%32))))
*_u16(a,uint32(h)+10)=uint16(a8)
aJ=base.F32_sub(ar,y)
aK=base.F32_sub(base.F32_add(aH,base.F32_mul(aG,float32(-1.0823922))),B)
a9=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(aJ,aK))&i<<(uint(j)%32))))
*_u16(a,uint32(h)+6)=uint16(a9)
ba=int32(*_u16(a,uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(aJ,aK))&i<<(uint(j)%32))))
*_u16(a,uint32(h)+8)=uint16(ba)
P=32
Q=t+O
if Q!=P{t=Q
d=d+P
goto f
}
m.G0=o+256
return
b:aO= *_i32(a,uint32(l0)+212)
if aO==12{goto g
}
R=float32(1)
h:e=R
goto c
g:R=float32(16)
goto h
a:bc= *_f32(a,uint32(f))
l=float32(0.125)
aW=int32(*_i16(a,uint32(b)))
S=base.F32_mul(e,base.F32_mul(base.F32_mul(bc,l),base.F32_convert_i32_s(aW)))
F=128
bd= *_f32(a,uint32(f+F))
r= -64
aX=int32(*_i16(a,uint32(b-r)))
T=base.F32_mul(e,base.F32_mul(base.F32_mul(bd,l),base.F32_convert_i32_s(aX)))
U=base.F32_add(S,T)
be= *_f32(a,uint32(f-r))
V=base.F32_mul(e,base.F32_mul(base.F32_mul(be,l),base.F32_convert_i32_s(base.I32_extend16_s(n))))
G=192
bf= *_f32(a,uint32(f+G))
s=96
aY=int32(*_i16(a,uint32(b+s)))
W=base.F32_mul(e,base.F32_mul(base.F32_mul(bf,l),base.F32_convert_i32_s(aY)))
u=base.F32_add(V,W)
X=base.F32_add(U,u)
bg= *_f32(a,uint32(f+s))
aZ=int32(*_i16(a,uint32(b+48)))
Y=base.F32_mul(e,base.F32_mul(base.F32_mul(bg,l),base.F32_convert_i32_s(aZ)))
H=160
bh= *_f32(a,uint32(f+H))
a0=int32(*_i16(a,uint32(b+80)))
Z=base.F32_mul(e,base.F32_mul(base.F32_mul(bh,l),base.F32_convert_i32_s(a0)))
aa=base.F32_add(Y,Z)
I=32
bi= *_f32(a,uint32(f+I))
ab=base.F32_mul(e,base.F32_mul(base.F32_mul(bi,l),base.F32_convert_i32_s(base.I32_extend16_s(D))))
J=224
bj= *_f32(a,uint32(f+J))
a1=int32(*_i16(a,uint32(b+112)))
ac=base.F32_mul(e,base.F32_mul(base.F32_mul(bj,l),base.F32_convert_i32_s(a1)))
ad=base.F32_add(ab,ac)
v=base.F32_add(aa,ad)
*_f32(a,uint32(c))=base.F32_add(X,v)
*_f32(a,uint32(c+J))=base.F32_sub(X,v)
ae=base.F32_sub(S,T)
af=float32(1.4142135)
ag=base.F32_sub(base.F32_mul(base.F32_sub(V,W),af),u)
ah=base.F32_add(ae,ag)
ai=base.F32_sub(Z,Y)
aj=base.F32_sub(ab,ac)
ak=base.F32_mul(base.F32_add(ai,aj),float32(1.847759))
w=base.F32_sub(base.F32_add(ak,base.F32_mul(ai,float32(-2.613126))),v)
*_f32(a,uint32(c+G))=base.F32_sub(ah,w)
*_f32(a,uint32(c+I))=base.F32_add(ah,w)
al=base.F32_sub(ae,ag)
x=base.F32_sub(base.F32_mul(base.F32_sub(ad,aa),af),w)
*_f32(a,uint32(c+H))=base.F32_sub(al,x)
*_f32(a,uint32(c-r))=base.F32_add(al,x)
am=base.F32_sub(U,u)
an=base.F32_sub(base.F32_add(ak,base.F32_mul(aj,float32(-1.0823922))),x)
*_f32(a,uint32(c+s))=base.F32_add(am,an)
ao=base.F32_sub(am,an)
K=F
goto e
}
func Fn33806(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,b,c,f,d,g,h int32
var i,j int64
e=m.G0
b=e-32
m.G0=b
c=b+24
*_i32(a,uint32(c))=l1
if l1==0{*_i32(a,uint32(c)+4)=0
}else{f=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(c)+4)=f
}
d=b+16
*_i32(a,uint32(d))=l2
if l2==0{*_i32(a,uint32(d)+4)=0
}else{g=Fn37997(m,l2)
a=m.M
*_i32(a,uint32(d)+4)=g
}
i= *_i64(a,uint32(c))
*_i64(a,uint32(b)+8)=i
j= *_i64(a,uint32(d))
*_i64(a,uint32(b))=j
Fn34422(m,l0,b+8,b,l3)
a=m.M
h=m.ExcPending
if h!=0{return
}
m.G0=b+32
return
}
func Fn34121(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bu,bv,bw,b,R,bx,by,r,n,bz,bA,d,bB,S,bC,D int32
var ar,as,bD,at,au,T,U,V,av,f,c,g,aw,bE,bF,e int32
var bG,W,ax,bH,ay,az,aA,bI,X,Y,bJ,Z,o,aB,v,aC int32
var s,E,F,bK,bL,p,bM,aa,bN,ab,aD,aE,aF,bO,aG,aH int32
var ac,aI,aJ,bP,aK,aL,aM,t,bQ,ad,ae,bR,af,aN,h,aO int32
var aP,aQ,q,aR,ag,aS,aT,i,aU,aV,bS,bT,aW,bU,ah,aX int32
var bV,ai,bW,aj,aY,aZ,bX,ak,al,bY,a0,bZ,b0,b1,b2,b3 int32
var a1,a2,a3,b4,w,x,a4,a5,a6,a7,b5,a8,y,a9,ba,bb int32
var G,z,bc,b6,bd,H,b7,am,I,an,b8,J,be,b9,ao,K int32
var ap,bf,bg,bh,L,ca,bi,cb,cc,cd,ce,bj,bk,cf,cg,ch int32
var aq,bl,ci,cj,ck,cl,cm,cn,co,bm,bn,bo,A,B,cp,cq int32
var cr,cs,ct,bp,bq,j,k,l,br,u,C,N,O,P,Q,cu int32
var cv,bs,bt,cw,cx,cy,cz,cA,cB,cC int32
_,_,_,_,_,_,_=b1,cb,cj,cr,cx,cz,cB
bu=m.G0
bv=m.G4
if bu-bv<65536{goto p
}
bw=m.G0
b=bw-208
m.G0=b
R=Fn35385(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if R==0{goto q
}
r=R+1
n=Fn34278(m,r)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if n==0{goto r
}
*_i32(a,uint32(b)+140)=25892604
d=b+144
bB=8
*_u16(a,uint32(d)+4)=uint16(bB)
*_i32(a,uint32(d))=26254004
S= *_i32(a,uint32(b+140))
if S==0{goto s
}
D=Fn35766(m,S)
a=m.M
ar=int32(*_u16(a,uint32(d)+4))
if D<=1023{goto t
}
*_i32(a,uint32(d)+8)=D
as=ar| -32
u: *_i32(a,uint32(d)+16)=S
*_u16(a,uint32(d)+4)=uint16(as)
*_i32(a,uint32(d)+12)=D+1
v:bD= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+4)=bD
at=2
*_u16(a,uint32(b)+80)=uint16(at)
au=26254004
*_i32(a,uint32(b)+76)=au
*_u16(a,uint32(b)+16)=uint16(at)
*_i32(a,uint32(b)+12)=au
T= *_i32(a,uint32(l2)+8)
U= *_i32(a,uint32(l2)+12)
if U<=T{goto w
}
V=b+18
av=T
f=U
x:c=av
g= -1
aw=0
y:bE= *_i32(a,uint32(l1))
bF= *_i32(a,uint32(bE)+40)
e=m.T0[bF].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if aw==0{goto z
}
ai=0
if e<ai{aj=ai
goto g
}
if uint32(e)<=255{goto A
}
if 27<uint32(e-8206){aj=ai
goto g
}
aj=base.B2i32(uint32(e-8232)<4294967272)
g:aY=aj
B:if aY!=0{goto C
}
if e==125{goto D
}
cp=Fn35425(m,l0+76,e)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp!=0{goto E
}
j=g
k=c-1
l=0
b:if uint32(e)<65536{goto F
}
br=2
G:u=k+br
C=j
N=l
e:if u<f{c=u
g=C
aw=N
goto y
}
O=u
P=C
Q=f
h:cu= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=Q
cv= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=cv+(Q-cu)
if 0<=P{goto H
}
bs=O
I:if l3!=0{goto J
}
bt=O
K: *_i32(a,uint32(l2)+8)=bt
Fn34280(m,n)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn35521(m,b+12)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz=Fn35521(m,b+76)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=Fn35521(m,d)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
i:m.G0=b+208
return
p:base.Wasm_trap_unreachable()
for{}
a:return
q:by= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+8)=by
goto i
r:bA= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+8)=bA
goto i
s:bC=2
*_u16(a,uint32(d)+4)=uint16(bC)
goto v
t:as=ar&31|D<<5
goto u
w:O=T
P= -1
Q=U
goto h
z:W=0
if e!=92{j=g
k=c
l=W
goto b
}
ax=0
bH= *_i32(a,uint32(d)+8)
ay=int32(*_i16(a,uint32(d)+4))
if ay<ax{goto L
}
az=ay>>5
M:if az==0{i=c
goto f
}
aA=0
bI= *_i32(a,uint32(d)+8)
X=int32(*_i16(a,uint32(d)+4))
if X<aA{goto N
}
Y=X>>5
O:if uint32(Y)<=uint32(aA){v=65535
goto d
}
bJ= *_i32(a,uint32(d)+16)
if X&2!=0{goto P
}
Z=bJ
Q:o=int32(*_u16(a,uint32(Z+0)))
if o&63488!=55296{v=o
goto d
}
if o&1024==0{goto R
}
v=o
d:aC=v
S:if f<=c{goto j
}
s=c
E=aC
F=ax
T:bK= *_i32(a,uint32(l1))
bL= *_i32(a,uint32(bK)+40)
p=m.T0[bL].(func(*base.Module,int32,int32)int32)(m,l1,s)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if E==126{goto U
}
if E!=p{goto j
}
if uint32(E)<65536{goto V
}
ac=2
W:aI=ac+s
aJ=ac+F
bP= *_i32(a,uint32(d)+8)
aK=int32(*_i16(a,uint32(d)+4))
if aK<0{goto X
}
aL=aK>>5
Y:if aJ==aL{i=aI
goto f
}
aM=aI
t=aJ
Z:bQ= *_i32(a,uint32(d)+8)
ad=int32(*_i16(a,uint32(d)+4))
if ad<0{goto aa
}
ae=ad>>5
ab:if uint32(ae)<=uint32(t){q=65535
goto c
}
bR= *_i32(a,uint32(d)+16)
if ad&2!=0{goto ac
}
af=bR
ad:aN=af+t<<1
h=int32(*_u16(a,uint32(aN)))
if h&63488!=55296{q=h
goto c
}
if h&1024==0{goto ae
}
if t<=0{q=h
goto c
}
aQ=int32(*_u16(a,uint32(aN-2)))
if aQ&64512!=55296{q=h
goto c
}
q=h+aQ<<10-56613888
c:aR=q
af:ag=aM
aS=t
aT=aR
ag:if ag<f{s=ag
E=aT
F=aS
goto T
}
j:i= -1
f:if i<0{goto ah
}
if f<=i{goto ai
}
aU=int32(*_u16(a,uint32(b)+16))
if aU&1!=0{goto aj
}
aW=1
bU= *_i32(a,uint32(b)+20)
ah=base.I32_extend16_s(aU)
if ah<0{goto ak
}
aX=ah>>5
al:if aX==0{goto am
}
bV=ah&30
*_u16(a,uint32(b)+16)=uint16(bV)
u=i
C=c
N=aW
goto e
L:az=bH
goto M
N:Y=bI
goto O
P:Z=b+150
goto Q
R:if 1==Y{v=o
goto d
}
aB=int32(*_u16(a,uint32(Z+2)))
if aB&64512!=56320{v=o
goto d
}
aC=o<<10+aB-56613888
goto S
U:aa=0
if p<aa{ab=aa
goto k
}
if uint32(p)<=255{goto an
}
if 27<uint32(p-8206){ab=aa
goto k
}
ab=base.B2i32(uint32(p-8232)<4294967272)
k:aD=ab
ao:if aD!=0{goto ap
}
aF=F+1
bO= *_i32(a,uint32(d)+8)
aG=int32(*_i16(a,uint32(d)+4))
if aG<0{goto aq
}
aH=aG>>5
ar:if aF!=aH{aM=s
t=aF
goto Z
}
i=s
goto f
an:bN=int32(*_u8(a,uint32(p)+uint32(_consts[136])))
aD=int32(uint32(bN)>>2)&1
goto ao
ap:if uint32(p)<65536{goto as
}
aE=2
at:ag=aE+s
aS=F
aT=126
goto ag
as:aE=1
goto at
aq:aH=bO
goto ar
V:ac=1
goto W
X:aL=bP
goto Y
aa:ae=bQ
goto ab
ac:af=b+150
goto ad
ae:aO=t+1
if aO==ae{q=h
goto c
}
aP=int32(*_u16(a,uint32(af+aO<<1)))
if aP&64512!=56320{q=h
goto c
}
aR=h<<10+aP-56613888
goto af
ah:j=c
k=c
l=W
goto b
ai:j=c
k=c
l=W
goto b
aj:aV=b+12
bS=int32(*_u8(a,uint32(aV)+4))
if bS&1!=0{goto au
}
av:u=i
C=c
N=1
goto e
au:bT=2
*_u16(a,uint32(aV)+4)=uint16(bT)
goto av
ak:aX=bU
goto al
am:u=i
C=c
N=aW
goto e
A:bW=int32(*_u8(a,uint32(e)+uint32(_consts[136])))
aY=int32(uint32(bW)>>2)&1
goto B
C:aZ=1
bX= *_i32(a,uint32(b)+20)
ak=int32(*_i16(a,uint32(b)+16))
if ak<0{goto aw
}
al=ak>>5
ax:if al<=0{j=g
k=c
l=aZ
goto b
}
bY= *_i32(a,uint32(b)+28)
if ak&2!=0{goto ay
}
a0=bY
az:bZ=int32(*_u16(a,uint32(al<<1+a0-2)))
if bZ==32{j=g
k=c
l=aZ
goto b
}
b0=32
*_u16(a,uint32(b)+8)=uint16(b0)
b1=Fn35502(m,b+12,b+8,0,1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(b)+20)
a1=int32(*_i16(a,uint32(b)+16))
if a1<0{goto aA
}
a2=a1>>5
aB:j=g
k=c
l=base.B2i32(a2<=r)
goto b
aw:al=bX
goto ax
ay:a0=V
goto az
aA:a2=b3
goto aB
D:a3= *_i32(a,uint32(b)+28)
b4= *_i32(a,uint32(b)+20)
w=int32(*_i16(a,uint32(b)+16))
if w<0{goto aC
}
x=w>>5
aD:if x<=0{goto aE
}
a4=1
a5=x-a4
a6=w&2
if a6!=0{goto aF
}
a7=a3
aG:b5=int32(*_u16(a,uint32(a5<<(uint(a4)%32)+a7)))
if b5==32{goto aH
}
a8=x
aI:y=a8
a9=a6
aJ:if a9!=0{goto aK
}
ba=a3
aL:if w&17!=0{goto aM
}
bb=ba
aN:G=bb
z=y
aO:if z<0{goto aP
}
if z==0{goto aQ
}
b6=int32(*_u16(a,uint32(G)))
bd=z-1
H=b6
aR:if uint32(H)<=127{goto aS
}
aT:am=0
l:if am==0{goto aU
}
I=0
*_u8(a,uint32(n))=uint8(I)
an=b+12
b8=m.G0
J=b8-16
m.G0=J
if r<I{goto m
}
if r!=0{goto aV
}
be=1
aW:if be==0{goto m
}
b9= *_i32(a,uint32(an)+8)
ao=int32(*_i16(a,uint32(an)+4))
if ao<0{goto aX
}
K=ao>>5
aY:if I<K{goto aZ
}
ap=K
a0:bf=K-ap
if y<bf{goto a1
}
bg=bf
a2:bh=0
if bh<=y{goto a3
}
L=bh
a4:if L<=r{goto a5
}
a6: *_i32(a,uint32(J)+12)=0
cb=Fn35781(m,n,r,L,J+12)
a=m.M
m:m.G0=J+16
*_i32(a,uint32(b)+8)=0
cc=Fn35381(m,2,n,b+8)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(b)+8)
if 0<ce{goto a7
}
bj=int32(*_u16(a,uint32(b)+80))
if bj&1!=0{goto a8
}
ch= *_i32(a,uint32(b)+84)
aq=base.I32_extend16_s(bj)
if aq<0{goto a9
}
bl=aq>>5
ba:if bl==0{goto n
}
ci=aq&30
*_u16(a,uint32(b)+80)=uint16(ci)
n:cj=Fn35532(m,b+76,cc)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *_i32(a,uint32(l1))
cm= *_i32(a,uint32(cl)+16)
m.T0[cm].(func(*base.Module,int32,int32,int32,int32))(m,l1,g,c+1,b+76)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co= *_i32(a,uint32(b)+84)
bm=int32(*_i16(a,uint32(b)+80))
if bm<0{goto bb
}
bn=bm>>5
bc:bo=bn+g
A=bo
B=bo+(f+(c^ -1))
o:if A<B{av=A
f=B
goto x
}
O=A
P= -1
Q=B
goto h
aC:x=b4
goto aD
aE:y=x
a9=w&2
goto aJ
aF:a7=V
goto aG
aH:a8=a5
goto aI
aK:ba=V
goto aL
aM:bb=0
goto aN
aP:bc=int32(*_u16(a,uint32(G)))
if bc!=0{bd=z
H=bc
goto aR
}
am=1
goto l
aQ:am=1
goto l
aS:b7= *_i32(a,uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[137]))
if int32(uint32(b7)>>(uint(H)%32))&1!=0{G=G+2
z=bd
goto aO
}
goto aT
aU:A=c
B=f
goto o
aV:be=n
goto aW
aX:K=b9
goto aY
aZ:ap=I
goto a0
a1:bg=y
goto a2
a3:L=bg
goto a4
a5:ca= *_i32(a,uint32(an)+16)
if ao&2!=0{goto bd
}
bi=ca
be:Fn35272(m,ap<<1+bi,n,L)
a=m.M
goto a6
bd:bi=b+18
goto be
a7:A=c
B=f
goto o
a8:bk=b+76
cf=int32(*_u8(a,uint32(bk)+4))
if cf&1!=0{goto bf
}
bg:goto n
bf:cg=2
*_u16(a,uint32(bk)+4)=uint16(cg)
goto bg
a9:bl=ch
goto ba
bb:bn=co
goto bc
E:cr=Fn35532(m,b+12,e)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
ct= *_i32(a,uint32(b)+20)
bp=int32(*_i16(a,uint32(b)+16))
if bp<0{goto bh
}
bq=bp>>5
bi:j=g
k=c
l=base.B2i32(bq<=R)
goto b
bh:bq=ct
goto bi
F:br=1
goto G
H:bs=P
goto I
J:bt=bs
goto K
}
func Fn34460(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,ac,b,ad,C,ae,l,af,d,D,e,E,ag,ah,ai,aj int32
var F,n,ak,i,G,H,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,c,aC,I,aD,aE,aF,aG,aH,aI int32
var j,aJ,J,o,K,aK,s,L,t,p,N,aL,aM,O,P,aN int32
var aO,q,aP,r,aQ,aR,Q,aS,u,v,w,R,S,T,x,U int32
var y,V,W,aT,aU,X,Y,Z,aa,ab,aV,aW,aX,h,f,g int32
var aY,aZ,z,A,a0,B int32
_,_=ag,ai
k=0
ac=m.G0
b=ac-304
m.G0=b
ad= *_i32(a,uint32(l6))
if k<ad{B=k
goto f
}
*_i32(a,uint32(b)+300)=0
C=Fn35658(m,l0,l1,b+300)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
l= *_i32(a,uint32(b)+300)
if 0<l{goto m
}
switch l+128{case 0:goto n
case 1:goto g
default:}
h:d=C
D=k
o:e=b+188
base.MemoryFill(m,e,int32(0),int32(112))
E=b+76
base.MemoryFill(m,E,int32(0),int32(112))
ag=Fn35660(m,d,l2,e,b+300)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if l3!=0{goto p
}
q:F= *_i32(a,uint32(b)+300)
if 0<F{t=F
p=D
goto e
}
n=Fn35659(m,e,l4,l5,b+300)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
i=0
G= *_i32(a,uint32(b)+300)
if G<=i{h=i
f=d
g=n
goto c
}
*_i32(a,uint32(l6))=G
H=0
*_i32(a,uint32(b)+300)=H
al=Fn37990(m,l2,8594886)
a=m.M
if al==H{goto r
}
aD=Fn37990(m,l2,8596734)
a=m.M
if aD!=0{h=i
f=d
g=n
goto c
}
aE=Fn37990(m,l4,8750169)
a=m.M
if aE==0{j=26244880
goto d
}
aF=Fn37990(m,l4,8436078)
a=m.M
if aF==0{goto s
}
aG=Fn37990(m,l4,8817458)
a=m.M
if aG==0{goto t
}
aH=Fn37990(m,l4,8436075)
a=m.M
if aH==0{goto u
}
aI=Fn37990(m,l4,8699687)
a=m.M
if aI!=0{J=l4
goto v
}
j=26244896
d:aJ= *_i32(a,uint32((j-26244880)<<14>>16<<2)+uint32(_consts[138]))
J=aJ
v:o=J
w:if o==0{goto i
}
if l4==o{goto i
}
K=Fn35659(m,e,o,l5,b+300)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
s= *_i32(a,uint32(b)+300)
if 0<s{t=s
p=K
goto e
}
*_i32(a,uint32(l6))=s
h=i
f=d
g=K
c:Fn35641(m,E)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
Fn35641(m,e)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
if h!=0{d=f
D=g
goto o
}
z=f
A=g
x:if z==0{B=A
goto f
}
Fn35641(m,z)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
B=A
f:m.G0=b+304
return B
b:return 0
m: *_i32(a,uint32(l6))=l
z=C
A=k
goto x
g: *_i32(a,uint32(l6))=l
goto h
n:af= *_i32(a,uint32(l6))
if af== -127{goto h
}
goto g
p:ai=Fn35660(m,e,l3,e,b+300)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
goto q
e: *_i32(a,uint32(l6))=t
N=0
*_i32(a,uint32(b)+72)=N
*_i32(a,uint32(b)+300)=N
aL=Fn35659(m,e,8812718,b+72,b+300)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
O= *_i32(a,uint32(b)+300)
if 0<O{goto y
}
P=0
*_i32(a,uint32(b)+68)=P
*_i32(a,uint32(b)+20)=40
*_i32(a,uint32(b)+16)=b+25
*_u16(a,uint32(b)+24)=uint16(P)
aN= *_i32(a,uint32(b)+72)
Fn34277(m,b+16,aL,aN,b+300)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
q=b+8
*_i32(a,uint32(q))=l1
if l1==0{goto z
}
aP=Fn37997(m,l1)
a=m.M
*_i32(a,uint32(q)+4)=aP
A:r= *_i32(a,uint32(b)+12)
aQ= *_i32(a,uint32(b)+68)
if r!=aQ{goto B
}
if r!=0{goto C
}
D:Y=d
Z=5
E: *_i32(a,uint32(l6))=Z
aa=Y
ab=0
F:aV=int32(*_u8(a,uint32(b)+24))
if aV!=0{goto G
}
j:h=ab
f=aa
g=p
goto c
i:L= *_i32(a,uint32(b)+300)
if L<=0{h=i
f=d
g=n
goto c
}
t=L
p=n
goto e
r:am=Fn37990(m,l4,9252671)
a=m.M
if am==0{c=26244720
goto a
}
an=Fn37990(m,l4,9179661)
a=m.M
if an==0{goto H
}
ao=Fn37990(m,l4,9222110)
a=m.M
if ao==0{goto I
}
ap=Fn37990(m,l4,9319207)
a=m.M
if ap==0{goto J
}
aq=Fn37990(m,l4,9172722)
a=m.M
if aq==0{goto K
}
ar=Fn37990(m,l4,9174548)
a=m.M
if ar==0{goto L
}
as=Fn37990(m,l4,9179094)
a=m.M
if as==0{goto M
}
at=Fn37990(m,l4,9275271)
a=m.M
if at==0{goto N
}
au=Fn37990(m,l4,9275081)
a=m.M
if au==0{goto O
}
av=Fn37990(m,l4,9179380)
a=m.M
if av==0{goto P
}
aw=Fn37990(m,l4,9237454)
a=m.M
if aw==0{goto Q
}
ax=Fn37990(m,l4,9266120)
a=m.M
if ax==0{goto R
}
ay=Fn37990(m,l4,9310169)
a=m.M
if ay==0{goto S
}
az=Fn37990(m,l4,9309881)
a=m.M
if az==0{goto T
}
aA=Fn37990(m,l4,9179336)
a=m.M
if aA==0{goto U
}
aB=Fn37990(m,l4,9223258)
a=m.M
if aB!=0{I=l4
goto V
}
c=26244780
a:aC= *_i32(a,uint32((c-26244720)<<14>>16<<2)+uint32(_consts[139]))
I=aC
V:o=I
goto w
H:c=26244724
goto a
I:c=26244728
goto a
J:c=26244732
goto a
K:c=26244736
goto a
L:c=26244740
goto a
M:c=26244744
goto a
N:c=26244748
goto a
O:c=26244752
goto a
P:c=26244756
goto a
Q:c=26244760
goto a
R:c=26244764
goto a
S:c=26244768
goto a
T:c=26244772
goto a
U:c=26244776
goto a
s:j=26244884
goto d
t:j=26244888
goto d
u:j=26244892
goto d
y: *_i32(a,uint32(l6))=O
h=0
f=d
g=p
goto c
z: *_i32(a,uint32(q)+4)=0
goto A
k:W=Fn35658(m,l0,V,b+300)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if d!=0{goto W
}
X:X= *_i32(a,uint32(b)+300)
if X<=0{aa=W
ab=1
goto F
}
Y=W
Z=X
goto E
B:aR= *_i32(a,uint32(b)+16)
V=aR
goto k
C:Q= *_i32(a,uint32(b)+16)
aS= *_i32(a,uint32(q))
u=0
if r==u{y=u
goto l
}
v=Q
w=aS
R=r
Y:S=int32(*_u8(a,uint32(v)))
T=int32(*_u8(a,uint32(w)))
if S==T{goto Z
}
y=S-T
l:if y!=0{V=Q
goto k
}
goto D
Z:x=1
U=R-x
if U!=0{v=v+x
w=w+x
R=U
goto Y
}
y=u
goto l
W:Fn35641(m,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
goto X
G:aW= *_i32(a,uint32(b)+16)
Fn34280(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
goto j
goto j
}
func Fn34564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var a3,d,a4,A,W,o,B,an,b,e,i,ao,a5,ap,C,a6 int32
var aq,a7,a8,a9,ar,ba,as,D,bb,at,E,bc,X,au,p,bd int32
var be,av,Y,bf,bg,F,bh,aw,bi,ax,ay,Z,az,aA,bj,aa int32
var aB,aC,bk,aD,bl,aE,aF,bm,aG,bn,bo,bp,f,bq,br,q int32
var c,bs,bt,g,bu,t,bv,ab,ac,bw,bx,j,u,by,aH,G int32
var aI,r,aJ,bz,aK,aL,bA,bB,bC,bD,bE,aM,bF,bG,bH,bI int32
var h,bJ,aN,bK,aO,bL,bM,bN,bO,bP,n,bQ,bR,aP,H,bS int32
var bT,ad,ae,aQ,v,k,aR,aS,af,bU,aT,aU,I,J,K,L int32
var bV,bW,aV,bX,bY,ag,bZ,b0,N,O,aW,b1,b2,aX,b3,b4 int32
var b5,aY,P,ah,ai,aj,aZ,s,b6,Q,R,b7,a0,w,b8,x int32
var S,b9,ak,al,a1,T,a2,ca,y,U,am,z,V,cb,cc,l int32
var cd,ce int32
_,_,_,_,_=bv,bz,bL,cb,cd
a3=m.G0
d=a3-112
m.G0=d
a4=2
*_u16(a,uint32(d)+52)=uint16(a4)
*_i32(a,uint32(d)+48)=26254004
A=int32(*_u16(a,uint32(l0)+4))
if uint32(A)<=127{goto v
}
if 2047<uint32(A){W=224
goto l
}
W=int32(uint32(A)>>6)| -64
l:if l2==l3{goto w
}
o=l2
B=l2
an=0
x:b=o
y:e=b+1
i=int32(*_u8(a,uint32(b)))
if uint32(i)<uint32(W&255){t=e
goto m
}
if 0<=base.I32_extend8_s(i){q=i
c=e
goto d
}
if l3==e{f=e
goto a
}
if 224<=uint32(i){goto z
}
if uint32(i)<194{f=e
goto a
}
bm=int32(*_u8(a,uint32(e)))
aG=(bm^ -128)&255
if 63<uint32(aG){f=e
goto a
}
bn= *_i32(a,uint32(l0)+32)
bo= *_i32(a,uint32(bn))
bp=int32(*_u16(a,uint32(bo+i&31<<1)))
q=bp+aG
c=b+2
d:bs= *_i32(a,uint32(l0)+32)
bt= *_i32(a,uint32(bs)+4)
g=int32(*_u16(a,uint32(bt+q<<1)))
if g&65023==64512{t=c
goto m
}
bu=int32(*_u16(a,uint32(l0)+10))
if uint32(bu)<=uint32(g){goto A
}
t=c
m:if t!=l3{b=t
goto y
}
z=t
V=B
n:if l4==0{l=z
goto c
}
if l3==V{l=z
goto c
}
cb=Fn34222(m,V,l3,l4,l1,l5,l6)
a=m.M
cc=m.ExcPending
if cc!=0{goto b
}
l=z
c:cd=Fn35521(m,d+48)
a=m.M
ce=m.ExcPending
if ce!=0{goto b
}
m.G0=d+112
return l
v:W=A
goto l
w:z=l2
V=l2
goto n
B:z=y
V=U
goto n
A:bv=base.B2i32(o==b)
if o==b{goto C
}
ab=b
D:if o==b{goto E
}
ac=0
F:if o==b{j=ab
u=ac
goto f
}
if l4==0{j=ab
u=ac
goto f
}
bw=Fn34222(m,B,b,l4,l1,l5,l6)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
if bw!=0{j=b
u=0
goto f
}
l=c
goto c
a:bq= *_i32(a,uint32(l0)+32)
br= *_i32(a,uint32(bq)+12)
q=br-1
c=f
goto d
z:if uint32(i)<=239{goto G
}
if 244<uint32(i){f=e
goto a
}
ar=int32(*_u8(a,uint32(e)))
ba=int32(*_i8(a,uint32(int32(uint32(ar)>>4))+uint32(_consts[140])))
as=i-240
if int32(uint32(ba)>>(uint(as)%32))&1==0{f=e
goto a
}
D=b+2
if D==l3{f=D
goto a
}
bb=int32(*_u8(a,uint32(D)))
at=(bb^ -128)&255
if 63<uint32(at){f=D
goto a
}
E=b+3
if E==l3{f=E
goto a
}
bc=int32(*_u8(a,uint32(E)))
X=(bc^ -128)&255
if 63<uint32(X){f=E
goto a
}
au=ar&63|as<<6
p= *_i32(a,uint32(l0)+32)
bd=int32(*_u16(a,uint32(p)+20))
if uint32(bd)<=uint32(au){goto H
}
av=au<<12
Y=at<<6|X|av
bf= *_i32(a,uint32(p)+16)
if bf<=Y{goto I
}
F= *_i32(a,uint32(p))
bh=int32(*_u8(a,uint32(p)+22))
if bh!=0{goto J
}
aw=2040
K:bi=int32(*_u16(a,uint32(F+av>>14<<1+aw)))
ax=int32(*_i16(a,uint32(F+int32(uint32(Y)>>8)&62+bi<<1)))
ay=ax&65535
Z=int32(uint32(Y)>>4)
az=Z&31
if 0<=ax{goto L
}
aa=1
aB=2
aC=F+ay&32767<<(uint(aa)%32)+Z&24<<(uint(aa)%32)+int32(uint32(az)>>(uint(aB)%32))&6
bk=int32(*_u16(a,uint32(aC)))
aD=Z&7<<(uint(aa)%32)
bl=int32(*_u16(a,uint32(aC+aD)+2))
aE=bk<<(uint(aD+aB)%32)&196608|bl
M:aF=aE+X&15
N:q=aF
c=b+4
goto d
G:ao=i&15
a5=int32(*_u8(a,uint32(ao)+uint32(_consts[141])))
ap=int32(*_u8(a,uint32(e)))
if int32(uint32(a5)>>(uint(int32(uint32(ap)>>5))%32))&1==0{f=e
goto a
}
C=b+2
if C==l3{f=C
goto a
}
a6=int32(*_u8(a,uint32(C)))
aq=(a6^ -128)&255
if 63<uint32(aq){f=C
goto a
}
a7= *_i32(a,uint32(l0)+32)
a8= *_i32(a,uint32(a7))
a9=int32(*_u16(a,uint32(a8+ao<<7+ap&63<<1)))
q=a9+aq
c=b+3
goto d
H:be= *_i32(a,uint32(p)+12)
q=be-2
c=b+4
goto d
I:bg= *_i32(a,uint32(p)+12)
aF=bg-2
goto N
J:aw=128
goto K
L:aA=1
bj=int32(*_u16(a,uint32(F+az<<(uint(aA)%32)+ay<<(uint(aA)%32))))
aE=bj
goto M
C:ab=B
goto D
E:ac=an
goto F
f:by=int32(*_u16(a,uint32(l0)+30))
if uint32(g)<uint32(by){goto o
}
aH=int32(uint32(g)>>1)
if 64511<uint32(g){goto O
}
G=0
P:aI=255
r=G&aI
if uint32(r)<uint32(u&aI){goto Q
}
aJ=0
R:if aJ!=0{goto o
}
bz=base.B2i32(1<uint32(r))
if 1<uint32(r){goto S
}
aK=c
T:if 1<uint32(r){goto U
}
aL=G
V:if 1<uint32(r){goto p
}
if l4==0{goto p
}
bA=Fn34222(m,j,c,l4,l1,l5,l6)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
if bA!=0{y=c
U=c
am=G
goto g
}
l=c
goto c
b:return 0
g:if y!=l3{o=y
B=U
an=am
goto x
}
goto B
p:y=c
U=aK
am=aL
goto g
o:if l4==0{l=j
goto c
}
if j==b{goto h
}
bC=int32(*_u16(a,uint32(l0)+18))
if uint32(g)<uint32(bC){goto e
}
bD=int32(*_u16(a,uint32(l0)+22))
if uint32(g)<uint32(bD){goto W
}
if uint32(g)<64513{goto e
}
if g!=65024{goto h
}
e:bH=Fn34222(m,j,b,l4,l1,l5,l6)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if bH!=0{h=b
goto q
}
l=c
goto c
O:G=aH
goto P
Q:aJ=r
goto R
S:aK=j
goto T
U:aL=aH
goto V
q:Fn34543(m,d+12,l0,d+48,l6)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
aN=1
bK= *_i32(a,uint32(l6))
if 0<bK{goto X
}
aO=0
bL=Fn34565(m,l0,h,c,aO,aO,d+12,l6)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
bN=int32(*_u8(a,uint32(d)+36))
if uint32(bN)<2{goto Y
}
bO=Fn34565(m,l0,c,l3,1,0,d+12,l6)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
n=bO
Z:bQ= *_i32(a,uint32(l6))
if 0<bQ{goto i
}
bR=int32(*_u16(a,uint32(l0)+30))
if uint32(g)<uint32(bR){goto r
}
aP=d+12
H=n-h
bS=base.I32_div_s(H,int32(3))
bT= *_i32(a,uint32(aP)+16)
ad= *_i32(a,uint32(aP)+8)
ae=(bT-ad)>>1
if H<ae{goto j
}
if ae<bS{goto j
}
aQ=0
v=aQ
k=aQ
aa:if ae<=v{goto ab
}
if H<=k{goto j
}
aR=1
aS=v+aR
af=int32(*_u16(a,uint32(ad+v<<(uint(aR)%32))))
if af&64512!=55296{goto ac
}
bU=int32(*_u16(a,uint32(ad+aS<<1)))
aT=bU+af<<10-56613888
aU=v+2
ad:I=k+1
J=h+k
K=int32(*_i8(a,uint32(J)))
L=K&255
if 0<=K{N=L
O=I
goto k
}
if uint32(K)<=4294967263{goto ae
}
if uint32(K)<=4294967279{goto af
}
bY=int32(*_u8(a,uint32(J+3)))
ag=63
bZ=int32(*_u8(a,uint32(h+I)))
b0=int32(*_u8(a,uint32(J+2)))
N=bY&ag|(L<<18&1835008|bZ&ag<<12|b0&ag<<6)
O=k+4
k:if N==aT{v=aU
k=O
goto aa
}
j:aW=0
ag:if aW==0{goto r
}
b1=Fn34222(m,h,n,l4,l1,l5,l6)
a=m.M
b2=m.ExcPending
if b2!=0{goto b
}
if b1==0{goto i
}
ah:aY=0
P=n
ah=aY
ai=aY
aj=n
s:aZ= *_i32(a,uint32(d)+20)
if aZ!=0{goto ai
}
aj:if ah!=0{l=P
goto c
}
y=P
U=aj
am=ai
goto g
h:h=j
goto q
W:bE= *_i32(a,uint32(l0)+36)
aM=bE+g&65534
bF=int32(*_u8(a,uint32(aM)))
if bF&128==0{goto e
}
bG=int32(*_u16(a,uint32(aM-2)))
if 256<=uint32(bG){goto h
}
goto e
X:P=c
ah=aN
ai=u
aj=h
goto s
Y:n=c
goto Z
i:P=n
ah=aN
ai=u
aj=h
goto s
r:aX= *_i32(a,uint32(d)+20)
b3= *_i32(a,uint32(d)+28)
b4=Fn34220(m,h,n,aX,(b3-aX)>>1,l4,l5,l6)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
if b4==0{goto i
}
goto ah
ab:aW=base.B2i32(H<=k)
goto ag
ac:aT=af
aU=aS
goto ad
ae:bV=int32(*_u8(a,uint32(h+I)))
N=L<<6&1984|bV&63
O=k+2
goto k
af:bW=int32(*_u8(a,uint32(J+2)))
aV=63
bX=int32(*_u8(a,uint32(h+I)))
N=bW&aV|(L<<12&61440|bX&aV<<6)
O=k+3
goto k
ai:s= *_i32(a,uint32(d)+16)
b6= *_i32(a,uint32(d)+28)
Q=(b6-aZ)>>1
if Q< -1{goto t
}
R=int32(*_u16(a,uint32(s)+4))
if R&16==0{goto t
}
b7= *_i32(a,uint32(s)+12)
a0=R&2
if a0!=0{goto ak
}
w=b7
al:if Q== -1{goto am
}
if Q<w{goto an
}
a1=w
ao:T=a1
ap:if T<=1023{goto aq
}
*_i32(a,uint32(s)+8)=T
a2=R| -32
ar:ca=a2&65519
*_u16(a,uint32(s)+4)=uint16(ca)
t:goto aj
ak:w=29
goto al
am:b8= *_i32(a,uint32(s)+16)
if a0!=0{goto as
}
x=b8
at:if w<=0{al=x
goto u
}
S=x
au:b9=int32(*_u16(a,uint32(S)))
if b9==0{al=S
goto u
}
ak=S+2
if uint32(ak)<uint32(x+w<<1){S=ak
goto au
}
al=ak
u:T=(al-x)>>1
goto ap
as:x=s+6
goto at
an:a1=Q
goto ao
aq:a2=R&31|T<<5
goto ar
}
func Fn35120(m*base.Module,l0 int32,l1 int32){a:=m.M
var aw,C,ax,ay,V,al,bi,am,bj,Q,bk,az,an,r,ac,R int32
var ad,D,E,F,ao,aA,aB,ap,S,aC,T,W,X,aq,aD,aE int32
var aF,ar,as,aG,aH,aI,aJ,aK,Y,ae,Z,af,aL,at,aM,aN int32
var G,ag,b,f,d,c,e,U,s,g,aO,t,aP,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,ah,au,a4,ai,a5 int32
var bl,a6,av,a7,a8,a9,ba,bm,u,v,H,w,x,y,bb,h int32
var aa,z,i,A,B,ab,bn,aj,bo,bc,bd,bp,be,bf,bg,bh int32
var ak,j,k,l,n,o,p,q,I,J,K,L,N,O,P int32
aw=0
C= *_i32(a,uint32(l0)+4)
ax=int32(*_u8(a,uint32(C)+36))
if ax!=0{goto i
}
ay=aw
j:V=C+37
al= *_i32(a,uint32(C)+44)
bi= *_i32(a,uint32(l0)+24)
am= *_i32(a,uint32(l0)+20)
bj= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0)+12)
bk= *_i32(a,uint32(l0)+8)
if al&16777216!=0{goto k
}
az=1
l:an=az
r=bk
ac=ax
R=bi
ad=ay
D=int32(uint32(al)>>16)
E=bj
F=al
ao=aw
e:if an==0{goto m
}
if uint32(Q)<=uint32(r){h=r
aa=ac
z=R
i=D
A=E
B=F
goto f
}
G=r
ag=ac
b=R
f=ad
d=D
c=E
e=F
U=ao
n:if uint32(c)<uint32(am){goto o
}
*_i32(a,uint32(l1))=15
h=G
aa=ag
z=b
i=d
A=c
B=e
f:ab=0
bn= *_i32(a,uint32(l1))
if ab<bn{I=ab
J=h
K=aa
L=z
N=i
O=A
P=B
goto c
}
if aa&255!=0{I=ab
J=h
K=aa
L=z
N=i
O=A
P=B
goto c
}
aj=0
bo=int32(*_u8(a,uint32(l0)+2))
if bo==aj{goto p
}
if uint32(h)<uint32(Q){goto q
}
bc=11
bd=255
if i&bd!=bd{goto r
}
bp=38
*_u8(a,uint32(V))=uint8(bp)
j=h
k=1
l=z
n=bc
o=i
p=A
q=B
a: *_i32(a,uint32(l1))=n
I=16777216
J=j
K=k
L=l
N=o
O=p
P=q
c: *_u8(a,uint32(C)+36)=uint8(K)
*_i32(a,uint32(l0)+24)=L
*_i32(a,uint32(l0)+16)=O
*_i32(a,uint32(l0)+8)=J
*_i32(a,uint32(C)+44)=P&65535|(I|N&255<<16)
return
i:ay= -1
goto j
k:az=0
goto l
s:j=G+1
k=g
l=b
n=12
o=ak
p=c
q=e
goto a
m:aA=Q-r
aB=(am-E)>>1
if aA<aB{goto t
}
ap=aB
u:if 0<ap{goto v
}
aI=r
aJ=R
aK=E
w:Y=aI
ae=aJ
Z=aK
af=0
x:aL=16777216
if uint32(Q)<=uint32(Y){I=aL
J=Y
K=af
L=ae
N=D
O=Z
P=F
goto c
}
if uint32(Z)<uint32(am){I=aL
J=Y
K=af
L=ae
N=D
O=Z
P=F
goto c
}
j=Y
k=af
l=ae
n=15
o=D
p=Z
q=F
goto a
y:at=1
aM=0
aN=W+at
an=at
r=S+at
ac=aM
R=T
ad=aN
D=255
E=X
F=aM
ao=aN
goto e
t:ap=aA
goto u
v:S=r
aC=ap+1
T=R
W=ad
X=E
z:aq=int32(*_u8(a,uint32(S)))
if 95<=uint32((aq-32)&255){goto A
}
aE=aq&255
if aE==38{goto y
}
*_u16(a,uint32(X))=uint16(aE)
if T!=0{goto B
}
aF=W
ar=0
C:as=1
aG=X+2
aH=aC-as
if as<aH{S=S+as
aC=aH
T=ar
W=aF
X=aG
goto z
}
aI=S+1
aJ=ar
aK=aG
goto w
A: *_u8(a,uint32(V))=uint8(aq)
*_i32(a,uint32(l1))=12
aD=1
Y=S+aD
ae=T
Z=X
af=aD
goto x
B: *_i32(a,uint32(T))=W
aF=W+1
ar=T+4
goto C
d:goto s
g:an=0
r=ai
ac=g
R=be
ad=U+a4
D=bf
E=bg
F=bh
ao=U
goto e
D:h=Q
aa=u
z=v
i=w
A=x
B=y
goto f
b:bb=G+1
if bb!=Q{G=bb
ag=u
b=v
f=H
d=w
c=x
e=y
U=aP
goto n
}
goto D
E:u=g
v=b
H=f
w=d+1
x=c
y=t|e&65535<<6
goto b
o:s=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(V+ag&255))=uint8(s)
g=ag+1
if 126<uint32(s){ak=d
goto d
}
switch s-44{case 0:t=63
goto F
default:case 3:goto h
}
aO=int32(*_i8(a,uint32(s)+uint32(_consts[142])))
if aO<0{goto G
}
t=aO
F:aP=U+1
aQ=d&255
switch aQ{case 0:goto H
case 1,3,4,6:goto E
case 2:goto I
case 5:goto J
case 7:goto K
default:}
if aQ!=255{u=g
v=b
H=f
w=d
x=c
y=e
goto b
}
H:u=g
v=b
H=f
w=1
x=c
y=t
goto b
h:a8=G+1
a9=12
ba=255
if d&ba!=ba{j=a8
k=g
l=b
n=a9
o=d
p=c
q=e
goto a
}
*_u8(a,uint32(C)+38)=uint8(s)
bm=38
*_u8(a,uint32(C)+37)=uint8(bm)
j=a8
k=2
l=b
n=a9
o=d
p=c
q=e
goto a
G:if s!=45{goto h
}
a4=1
ai=G+a4
a5=255
if d&a5==a5{goto L
}
av=12
if e&65535!=0{j=ai
k=g
l=b
n=av
o=d
p=c
q=e
goto a
}
a7=d&255
if 6<uint32(a7){j=ai
k=g
l=b
n=av
o=d
p=c
q=e
goto a
}
if int32(1)<<(uint(a7)%32)&73==0{j=ai
k=g
l=b
n=av
o=d
p=c
q=e
goto a
}
be=b
bf=d
bg=c
bh=0
goto g
K:a1=65535
a2=t|e&a1<<6
if uint32(a2&a1-32)<95{goto M
}
*_u16(a,uint32(c))=uint16(a2)
a3=c+2
if b==0{goto N
}
*_i32(a,uint32(b))=f
au=0
u=au
v=b+4
H=aP
w=au
x=a3
y=au
goto b
J:aX=65535
aY=e&aX<<2|int32(uint32(t)>>4)
if uint32(aY&aX-32)<95{goto O
}
*_u16(a,uint32(c))=uint16(aY)
if b!=0{goto P
}
aZ=f
a0=0
Q: *_u8(a,uint32(V))=uint8(s)
u=1
v=a0
H=aZ
w=6
x=c+2
y=t&15
goto b
I:aR=2
aS=65535
aT=e&aS<<4|int32(uint32(t)>>(uint(aR)%32))
if uint32(aT&aS-32)<95{ak=aR
goto d
}
*_u16(a,uint32(c))=uint16(aT)
if b!=0{goto R
}
aU=f
aV=0
S: *_u8(a,uint32(V))=uint8(s)
aW=3
u=1
v=aV
H=aU
w=aW
x=c+2
y=t&aW
goto b
R: *_i32(a,uint32(b))=f
aU=U
aV=b+4
goto S
O:ak=5
goto d
P: *_i32(a,uint32(b))=f
aZ=U
a0=b+4
goto Q
M:ak=7
goto d
N:ah=0
u=ah
v=ah
H=f
w=ah
x=a3
y=ah
goto b
L:bl=38
*_u16(a,uint32(c))=uint16(bl)
if b!=0{goto T
}
a6=0
U:be=a6
bf=255
bg=c+2
bh=e
goto g
T: *_i32(a,uint32(b))=f-1
a6=b+4
goto U
p:I=ab
J=h
K=aj
L=z
N=i
O=A
P=B
goto c
q:I=ab
J=h
K=aj
L=z
N=i
O=A
P=B
goto c
r:j=h
k=aj
l=z
n=bc
o=i
p=A
q=B
goto a
}
func Fn35279(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,Z,n,t,x,L,h,b,o,N,aa,aP,ab,ac,aQ,ad int32
var y,aR,ae,O,af,ag,ah,ai,z,aj,aS,ak,i,f,al,A int32
var B,aT,aU,am,an,j,e,ao,P,C,Q,k,c,p,R,ap int32
var aV,aq,ar,aW,as,D,aX,at,au,av,aw,ax,E,ay,aY,az int32
var S,l,g,aA,F,G,aZ,H,a0,T,U,u,I,V,d,q int32
var W,aB,aC,a1,aD,X,aE,a2,aF,J,a3,aG,aH,aI,aJ,aK int32
var K,aL,a4,aM,aN,v,w,r,aO,Y int32
s=0
switch l1{case 0,3:H=s
goto e
case 1:goto o
case 2,4:goto p
default:}
H= -1
e:return H
g:u= *_i32(a,uint32(l0)+16)
if T<u{goto q
}
Y=U
r: *_i32(a,uint32(l0)+4)=Y
return Y
s:a0= *_i32(a,uint32(l0)+20)
T=j
U=ao+base.B2i32(a0!=0)
goto g
p:an= *_i32(a,uint32(l0)+4)
if 0<=an{H=an
goto e
}
j= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(l0)+12)
if 0<=ao{goto s
}
P=0
if j<=P{F=P
G=s
goto h
}
C=P
Q=s
t:k=1
c=C+k
p=int32(*_i8(a,uint32(C+e)))
if 0<=p{l=k
g=c
goto a
}
if c==j{l=k
g=c
goto a
}
R=p&255
if 4294967264<=uint32(p){goto u
}
if uint32(p)<4294967234{l=k
g=c
goto a
}
E=c
ay=R&31
v:aY=int32(*_i8(a,uint32(E+e)))
if aY<= -65{goto w
}
l=k
g=E
a:aA=Q+l
if g<j{C=g
Q=aA
goto t
}
F=g
G=aA
h: *_i32(a,uint32(l0)+8)=F
aZ= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=G-base.B2i32(aZ!=0)
T=F
U=G
goto g
o:Z= *_i32(a,uint32(l0)+12)
if 0<=Z{H=Z
goto e
}
n= *_i32(a,uint32(l0)+8)
if n<=0{goto x
}
t= *_i32(a,uint32(l0))
x=0
L=s
y:h=1
b=x+h
o=int32(*_i8(a,uint32(x+t)))
if 0<=o{i=h
f=b
goto b
}
if b==n{i=h
f=b
goto b
}
N=o&255
if 4294967264<=uint32(o){goto z
}
if uint32(o)<4294967234{i=h
f=b
goto b
}
z=b
aj=N&31
A:aS=int32(*_i8(a,uint32(z+t)))
if aS<= -65{goto B
}
i=h
f=z
b:al=i+L
if f<n{x=f
L=al
goto y
}
A=f
B=al
i: *_i32(a,uint32(l0)+8)=A
aT= *_i32(a,uint32(l0)+16)
if aT==A{goto C
}
D:aU= *_i32(a,uint32(l0)+20)
am=B-base.B2i32(aU!=0)
*_i32(a,uint32(l0)+12)=am
return am
x:A=0
B=s
goto i
B:if uint32(aj)<1024{goto E
}
ak=2
F:i=ak
f=z+1
goto b
j:A=n
B=L+1
goto i
z:if uint32(o)<=4294967279{goto G
}
if 4294967284<uint32(o){i=h
f=b
goto b
}
ac=int32(*_u8(a,uint32(b+t)))
aQ=int32(*_i8(a,uint32(int32(uint32(ac)>>4))+uint32(_consts[143])))
ad=N-240
if int32(uint32(aQ)>>(uint(ad)%32))&1==0{O=b
goto k
}
y=x+2
if y==n{goto j
}
aR=int32(*_u8(a,uint32(y+t)))
ae=aR^ -128
if uint32(ae&255)<=63{goto H
}
O=y
k:i=h
f=O
goto b
l:ai=af+1
if ai==n{goto j
}
z=ai
aj=ah&255|ag<<6
goto A
H:af=y
ag=ac&63|ad<<6
ah=ae
goto l
G:aa=N&15
aP=int32(*_u8(a,uint32(aa)+uint32(_consts[141])))
ab=int32(*_u8(a,uint32(b+t)))
if int32(uint32(aP)>>(uint(int32(uint32(ab)>>5))%32))&1==0{O=b
goto k
}
af=b
ag=aa
ah=ab&63
goto l
E:ak=1
goto F
C: *_i32(a,uint32(l0)+4)=B
goto D
f:l=k
g=S
goto a
w:if uint32(ay)<1024{goto I
}
az=2
J:l=az
g=E+1
goto a
m:F=j
G=Q+1
goto h
u:if uint32(p)<=4294967279{goto K
}
if 4294967284<uint32(p){l=k
g=c
goto a
}
ar=int32(*_u8(a,uint32(c+e)))
aW=int32(*_i8(a,uint32(int32(uint32(ar)>>4))+uint32(_consts[143])))
as=R-240
if int32(uint32(aW)>>(uint(as)%32))&1==0{S=c
goto f
}
D=C+2
if D==j{goto m
}
aX=int32(*_u8(a,uint32(D+e)))
at=aX^ -128
if 63<uint32(at&255){S=D
goto f
}
au=D
av=ar&63|as<<6
aw=at
L:ax=au+1
if ax==j{goto m
}
E=ax
ay=aw&255|av<<6
goto v
K:ap=R&15
aV=int32(*_u8(a,uint32(ap)+uint32(_consts[141])))
aq=int32(*_u8(a,uint32(c+e)))
if int32(uint32(aV)>>(uint(int32(uint32(aq)>>5))%32))&1==0{S=c
goto f
}
au=c
av=ap
aw=aq&63
goto L
I:az=1
goto J
q:I=T
V=U
M:d=I+1
q=int32(*_i8(a,uint32(I+e)))
if 0<=q{v=d
goto c
}
if d==u{v=d
goto c
}
W=q&255
if 4294967264<=uint32(q){goto N
}
if uint32(q)<4294967234{v=d
goto c
}
K=d
aL=W&31
O:a4=int32(*_i8(a,uint32(K+e)))
if-65<a4{v=K
goto c
}
if uint32(aL)<1024{goto P
}
aM=2
Q:w=aM
r=K+1
d:aO=w+V
if r<u{I=r
V=aO
goto M
}
Y=aO
goto r
c:w=1
r=v
goto d
n:aN=V+1
*_i32(a,uint32(l0)+4)=aN
return aN
N:if uint32(q)<=4294967279{goto R
}
if 4294967284<uint32(q){v=d
goto c
}
X=1
aE=int32(*_u8(a,uint32(d+e)))
a2=int32(*_i8(a,uint32(int32(uint32(aE)>>4))+uint32(_consts[143])))
aF=W-240
if int32(uint32(a2)>>(uint(aF)%32))&X==0{w=X
r=d
goto d
}
J=I+2
if J==u{goto n
}
a3=int32(*_u8(a,uint32(J+e)))
aG=a3^ -128
if 63<uint32(aG&255){w=X
r=J
goto d
}
aH=J
aI=aE&63|aF<<6
aJ=aG
S:aK=aH+1
if aK==u{goto n
}
K=aK
aL=aJ&255|aI<<6
goto O
R:aB=1
aC=W&15
a1=int32(*_u8(a,uint32(aC)+uint32(_consts[141])))
aD=int32(*_u8(a,uint32(d+e)))
if int32(uint32(a1)>>(uint(int32(uint32(aD)>>5))%32))&aB==0{w=aB
r=d
goto d
}
aH=d
aI=aC
aJ=aD&63
goto S
P:aM=1
goto Q
}
func Fn36709(m*base.Module,l0 int32)int32{a:=m.M
var h,ad,ae,i,q,af,r,s,t,ag,c,ah,b,u,j,ai int32
var d,aj,ak,k,v,al,w,am,an,x,y,ao,ap,aq,ar,as int32
var at,l,z,e,au,av,aw,ax,ay,f,n,az,aA,aB,A,B int32
var aC,aD,aE,C,D,aF,aG,E,F,aH,aI,o,G,aJ,aK,aL int32
var aM,aN,aO,aP,H,I,aQ,aR,aS,J,K,aT,aU,aV,aW,aX int32
var L,N,aY,aZ,a0,O,P,a1,a2,a3,a4,p,a5,Q,a6,a7 int32
var a8,R,S,a9,ba,bb,T,U,bc,bd,be,bf,V,bg,bh,W int32
var X,bi,bj,bk,bl,g,bm,Y,bn,bo int32
var Z,aa,ab,bp,ac,bq,br int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aj,am,ao,ar,au,ax,az,aC,aF,aH,aJ,aN,aQ,aT,aV,aY
_,_,_,_,_=a1,a3,a6,a9,bk
h= *_i32(a,uint32(l0)+824)
if 0<=h{goto f
}
g:af= *_i32(a,uint32(l0)+220)
if af==0{goto c
}
r= *_i32(a,uint32(l0)+812)
s= *_i32(a,uint32(l0)+820)
t= *_i32(a,uint32(l0)+824)
if s<t{goto h
}
c=r+t
ah=m.G0
b=ah-432
m.G0=b
u= *_i32(a,uint32(l0)+224)
if u&1==0{goto i
}
j:at= *_i32(a,uint32(l0)+220)
l= *_i32(a,uint32(c))
z=8
e=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(z)%32))^base.I32_rotr(l,z)
*_i32(a,uint32(b)+176)=e
au=Fn36870(m,at,9844099,b+176)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if e<=7{goto k
}
f= *_i32(a,uint32(l0)+220)
n= *_i32(a,uint32(c)+4)
if uint32(e)<16{goto d
}
if n!=773247492{goto d
}
az=Fn36870(m,f,9843629,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0)+220)
A=int32(*_u16(a,uint32(c)+4))
B=8
*_i32(a,uint32(b)+32)=(A<<(uint(B)%32)|int32(uint32(A)>>(uint(B)%32)))&65535
aC=Fn36870(m,aB,9106391,b+32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+220)
C=int32(*_u16(a,uint32(c)+6))
D=8
*_i32(a,uint32(b)+16)=(C<<(uint(D)%32)|int32(uint32(C)>>(uint(D)%32)))&65535
aF=Fn36870(m,aE,9106391,b+16)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+224)=12
E= *_i32(a,uint32(l0)+220)
F=u&2
if F!=0{goto l
}
o= *_i32(a,uint32(c)+8)
G=8
*_i32(a,uint32(b))=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(G)%32))^base.I32_rotr(o,G)
aJ=Fn36870(m,E,9106391,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
m:aL= *_i32(a,uint32(l0)+220)
Fn36735(m,aL,e-12,c,b+224,base.B2i32(F!=0))
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b:bj= *_i32(a,uint32(l0)+220)
bk=Fn37942(m,10,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
n:m.G0=b+432
c:g= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+820)=g
if g<8192{goto e
}
bm=int32(*_u16(a,uint32(l0)+480))
if bm==3{goto o
}
Y=g
p:bn=Fn36710(m,l0,Y)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if 0<=bn{goto e
}
return-1
f:ad= *_i32(a,uint32(l0)+812)
ae= *_i32(a,uint32(l0)+828)
i=ae-h
q=8
*_i32(a,uint32(ad+h))=int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(i,q)
goto g
h:Fn36734(m,l0,r+s,1)
a=m.M
ag=m.ExcPending
if ag==0{goto c
}
a:return 0
i:j=b+416
ai=m.G0
d=ai-16
m.G0=d
if j!=0{goto q
}
r:m.G0=d+16
bp= *_i64(a,uint32(b)+416)
*_i64(a,uint32(b)+408)=bp
k=b+360
ac= *_i64(a,uint32(b+408))
if 18310926899920143615<=uint64(ac-67908586878892801){goto s
}
t: *(*int32)(unsafe.Add(a,_consts[67]))=61
w=0
u:am=Fn37822(m,b+224,128,9222809,w)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
x=b+224
y=Fn37997(m,x)
a=m.M
br= *_i64(a,uint32(b)+424)
*_u32(a,uint32(b)+208)=uint32(br)
ao=Fn36868(m,y+x,128-y,8443168,b+208)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(b)+192)=b+224
ar=Fn36870(m,aq,9843688,b+192)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto j
q: *_i64(a,uint32(d)+8)=0
aj=Fn37745(m,0,1000,d+8)
a=m.M
Z= *_i64(a,uint32(d)+8)
aa=1000000000
ab=base.I64_div_u_s(Z,aa)
*_i64(a,uint32(j))=ab
ak=base.I32_div_u_s(base.I32_wrap_i64(Z-ab*aa),int32(1000))
*_i64(a,uint32(j)+8)=base.I64_extend_i32_u(ak)
goto r
s:v=0
Fn37816(m,b+392,b+396,v,b+400)
a=m.M
bq=int64(*_i32(a,uint32(k)+36))
al=Fn37813(m,ac+bq,k)
a=m.M
if v<=al{w=k
goto u
}
goto t
k:aw= *_i32(a,uint32(l0)+220)
ax=Fn36870(m,aw,9762223,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto n
d:if n!=806801924{goto v
}
aV=Fn36870(m,f,9843656,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(l0)+220)
L=int32(*_u16(a,uint32(c)+4))
N=8
*_i32(a,uint32(b)+160)=(L<<(uint(N)%32)|int32(uint32(L)>>(uint(N)%32)))&65535
aY=Fn36870(m,aX,9106391,b+160)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l0)+220)
O=int32(*_u16(a,uint32(c)+6))
P=8
*_i32(a,uint32(b)+144)=(O<<(uint(P)%32)|int32(uint32(O)>>(uint(P)%32)))&65535
a1=Fn36870(m,a0,9106391,b+144)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
l:aH=Fn36870(m,E,9248716,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto m
w:a3=Fn36870(m,f,9844043,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
p=8
a5= *_i32(a,uint32(l0)+220)
Q=int32(*_u16(a,uint32(c)+4))
*_i32(a,uint32(b)+96)=(Q<<(uint(p)%32)|int32(uint32(Q)>>(uint(p)%32)))&65535
a6=Fn36870(m,a5,9106391,b+96)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l0)+220)
R=int32(*_u16(a,uint32(c)+6))
S=8
*_i32(a,uint32(b)+80)=(R<<(uint(S)%32)|int32(uint32(R)>>(uint(S)%32)))&65535
a9=Fn36870(m,a8,9106391,b+80)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(c)+8))
if bb==0{goto b
}
T=c+8
U=p
x:bc= *_i32(a,uint32(l0)+220)
*_i32(a,uint32(b)+64)=T
bd=Fn36870(m,bc,9594494,b- -64)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+220)
V=bd+U-2
*_i32(a,uint32(b)+48)=c+V
bg=Fn36870(m,bf,9594494,b+48)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
W=bg+V-2
X=c+W
bi=int32(*_u8(a,uint32(X)))
if bi!=0{T=X
U=W
goto x
}
goto b
v:if n!=790024708{goto w
}
aN=Fn36870(m,f,9843644,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(l0)+220)
H=int32(*_u16(a,uint32(c)+4))
I=8
*_i32(a,uint32(b)+128)=(H<<(uint(I)%32)|int32(uint32(H)>>(uint(I)%32)))&65535
aQ=Fn36870(m,aP,9106391,b+128)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(l0)+220)
J=int32(*_u16(a,uint32(c)+6))
K=8
*_i32(a,uint32(b)+112)=(J<<(uint(K)%32)|int32(uint32(J)>>(uint(K)%32)))&65535
aT=Fn36870(m,aS,9106391,b+112)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
e:return 0
o:Y=g&2147475456
goto p
}
func Fn37805(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ab,be,b,bf,bg,bh,bi,bj,C,D,bk,bl,ac,bm,h,bn int32
var ad,E,ae,c,af,ag,o,bo,v,ah,bp,bq,ai,br,bs,bt int32
var F,aj,ak,al,bu,am,i,an,G,e,j,H,w,ao,ap,bv int32
var bw,bx,aq,ar,as,at,I,au,J,K,av,p,aw,by,ax,bz int32
var bA,bB,bC,bD,bE,bF,ay,L,az,aA,N,bG,x,aB,aC,O int32
var aD,aE,P,bH,y,f,bI,aF,aG,aH,k,aI,Q,aJ,R,aK int32
var d,aL,aM,q,bJ,z,aN,bK,bL,aO,bM,bN,bO,S,aP,bP int32
var bQ,aQ,bR,bS,bT,aR,bU,r,aS,T,g,aT,U,aU,s,aV int32
var aW,t,bV,A,aX,bW,bX,aY,bY,bZ,b0,V,aZ,a0,b1,b2 int32
var l,a1,W,a2,X,a3,a4,b3,a5,a6,u,a7,b4,n,a8,b5 int32
var a9,B,ba,bb,b6,b7,Y,Z,bc,b8,b9,aa int32
var bd int64
_,_,_=bs,bN,bZ
ab=0
be=m.G0
b=be-32
m.G0=b
*_i32(a,uint32(b)+24)=ab
bd=0
*_i64(a,uint32(b)+16)=bd
*_i64(a,uint32(b)+8)=bd
bf= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b))=bf
bg=int32(*_u8(a,uint32(l1)))
if bg&15==ab{goto g
}
bh= *_i32(a,uint32(l1)+4)
bi=28255056
bj= *(*int32)(unsafe.Add(a,_consts[144]))
if bj!=bi{goto t
}
u:bl= *(*int32)(unsafe.Add(a,_consts[145]))
if bh&2147483647==bl{goto g
}
aa=63
h:m.G0=b+32
return aa
g:ac= *_i32(a,uint32(l0))
if ac!=0{goto v
}
E= *_i32(a,uint32(l0)+32)
if E!=0{goto w
}
ae=1
x: *_i32(a,uint32(l0)+32)=ae
c=l0+32
if E!=0{goto y
}
z: *_i32(a,uint32(b)+20)=2
ak=0
*_i32(a,uint32(b)+16)=ak
al= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=b+8
*_i32(a,uint32(b)+12)=al
bu= *_i32(a,uint32(l0)+20)
if bu==ak{goto A
}
*_i32(a,uint32(al))=b+8
B:am=b+20
C:i= *_i32(a,uint32(c))
if i!=i{goto D
}
an=0
E: *_i32(a,uint32(c))=an
if i!=i{goto C
}
G=2
if i!=G{e=G
j=am
goto i
}
e=G
j=am
i:H=0
w= *_i32(a,uint32(l1))
ao=w&128
ap=w&15
if ap==H{J=H
K=H
goto b
}
bv=28255056
bw= *(*int32)(unsafe.Add(a,_consts[144]))
if bw!=bv{goto F
}
G:bx= *(*int32)(unsafe.Add(a,_consts[145]))
aq= *_i32(a,uint32(l1)+4)
if bx!=aq&1073741823{goto j
}
if w&3!=1{goto k
}
ar= *_i32(a,uint32(l1)+20)
if ar==0{goto k
}
*_i32(a,uint32(l1)+20)=ar-1
H:by=2
ax=b+4
bz=28255056
bA= *(*int32)(unsafe.Add(a,_consts[144]))
if bA!=bz{goto I
}
J:if ax!=0{goto K
}
L: *(*uint8)(unsafe.Add(a,_consts[146]))=uint8(by)
bC= *_i32(a,uint32(b)+4)
if bC==1{goto M
}
N:ay=0
L=Fn38010(m,j,e,2)
a=m.M
az=ay-L
if L&-17== -27{goto O
}
aA=ay
P:if L!= -73{goto Q
}
N=az
R:bG= *_i32(a,uint32(j))
if bG!=e{y=N
goto l
}
x=N
S:if x!=0{goto T
}
aB=0
U:if aB!=0{y=x
goto l
}
aC=0
O=Fn38010(m,j,e,2)
a=m.M
aD=aC-O
if O&-17== -27{goto V
}
aE=aC
W:if O!= -73{goto X
}
P=aD
Y:bH= *_i32(a,uint32(j))
if bH==e{x=P
goto S
}
y=P
l:if y!=27{goto Z
}
f=0
aa:if ac!=0{goto ab
}
Q= *_i32(a,uint32(b)+16)
if Q!=0{goto ac
}
aJ=2
ad: *_i32(a,uint32(b)+16)=aJ
if Q==0{goto ae
}
U= *_i32(a,uint32(b)+20)
if U!=0{goto af
}
aU=1
ag: *_i32(a,uint32(b)+20)=aU
if U!=0{goto ah
}
ai:a0=Fn37806(m,l1)
a=m.M
b1= *_i32(a,uint32(b)+12)
if b1!=0{goto m
}
b2=int32(*_u8(a,uint32(l1)))
if b2&8!=0{goto m
}
aj:l= *_i32(a,uint32(l1)+8)
if l==l{goto ak
}
a1=l
al: *_i32(a,uint32(l1)+8)=a1
if l!=l{goto aj
}
m:if a0!=0{goto am
}
W=f
an:a2= *_i32(a,uint32(b)+8)
if a2!=0{goto ao
}
b4=int32(*_u8(a,uint32(l1)))
if b4&8!=0{goto n
}
ap:n= *_i32(a,uint32(l1)+8)
if n==n{goto aq
}
a8=n
ar: *_i32(a,uint32(l1)+8)=a8
if n!=n{goto ap
}
n:b5= *_i32(a,uint32(b)+4)
if W!=11{goto as
}
a9=0
at:Z=b5
bc=a9
au:if uint32(Z)<=2{goto av
}
aw:aa=bc
goto h
t:C=28255056
*(*int32)(unsafe.Add(a,_consts[144]))=C
*(*int32)(unsafe.Add(a,_consts[147]))=0
D=8388608
*(*int32)(unsafe.Add(a,_consts[148]))=D
*(*int32)(unsafe.Add(a,_consts[149]))=D
bk= *(*int32)(unsafe.Add(a,_consts[150]))
*(*int32)(unsafe.Add(a,_consts[151]))=bk
*(*int32)(unsafe.Add(a,_consts[152]))=D
*(*int32)(unsafe.Add(a,_consts[153]))=C
*(*int32)(unsafe.Add(a,_consts[154]))=C
goto u
v:bm= *_i32(a,uint32(l0)+8)
ax:h= *_i32(a,uint32(l0)+12)
bn=base.B2i32(h==h)
if h==h{goto ay
}
ad=h
az: *_i32(a,uint32(l0)+12)=ad
if bn==0{goto ax
}
e=bm
j=l0+8
goto i
ay:ad=h+1
goto az
w:ae=E
goto x
y:af= *_i32(a,uint32(c))
if af==1{goto aA
}
ag=af
aB: *_i32(a,uint32(c))=ag
aC:o=2
bo=m.G0
v=bo-16
m.G0=v
ah= -100
aD:bp= *_i32(a,uint32(c))
if bp!=o{goto c
}
*_i32(a,uint32(v)+12)=0
bq= *_i32(a,uint32(c))
if bq!=o{goto c
}
*_i32(a,uint32(v)+12)=0
ai=ah+2
if ai!=0{ah=ai
goto aD
}
br= *_i32(a,uint32(c))
if o==br{goto o
}
c:m.G0=v+16
F= *_i32(a,uint32(c))
if F!=0{goto aE
}
aj=2
aF: *_i32(a,uint32(c))=aj
if F!=0{goto aC
}
goto z
aA:ag=2
goto aB
o:bs=Fn38010(m,c,o,0)
a=m.M
bt= *_i32(a,uint32(c))
if bt==o{goto o
}
goto c
aE:aj=F
goto aF
A: *_i32(a,uint32(l0)+20)=b+8
goto B
D:an=i
goto E
j:goto H
b:av=l1+4
aG:p= *_i32(a,uint32(av))
if p==p{goto aH
}
aw=p
aI: *_i32(a,uint32(av))=aw
if p!=p{goto aG
}
if ap==0{goto p
}
if ao==0{goto p
}
*_i32(a,uint32(K)+80)=0
p:goto j
F:Fn37797(m)
a=m.M
goto G
k:if ao!=0{goto aJ
}
aK:as=aq<<1&(w<<29)>>31&2147483647
at= *_i32(a,uint32(l1)+12)
I= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(at))=I
au=28255056
if I==28255128{J=as
K=au
goto b
}
*_i32(a,uint32(I-4))=at
J=as
K=au
goto b
aJ: *(*int32)(unsafe.Add(a,_consts[155]))=l1+16
goto aK
aH:aw=J
goto aI
I:Fn37797(m)
a=m.M
goto J
K:bB=int32(*(*uint8)(unsafe.Add(a,_consts[146])))
*_i32(a,uint32(ax))=bB
goto L
M:bD=1
bE=28255056
bF= *(*int32)(unsafe.Add(a,_consts[144]))
if bF!=bE{goto aL
}
aM: *(*uint8)(unsafe.Add(a,_consts[146]))=uint8(bD)
goto N
aL:Fn37797(m)
a=m.M
goto aM
O:aA=az
goto P
Q:N=aA
goto R
T:aB=base.B2i32(x!=27)
goto U
V:aE=aD
goto W
X:P=aE
goto Y
Z:f=y
goto aa
a:ba=Fn37806(m,l1)
a=m.M
bb= *_i32(a,uint32(b)+4)
if uint32(bb)<=2{goto aN
}
aO:if ba!=0{goto aP
}
Y=B
aQ:if Y!=11{aa=Y
goto h
}
Z=1
bc=11
goto au
ab:if f==11{goto aR
}
aG=f
aS:aH=l0+12
aT:k= *_i32(a,uint32(aH))
if k==k{goto aU
}
aI=k
aV: *_i32(a,uint32(aH))=aI
if k!=k{goto aT
}
B=aG
goto a
aR:bI= *_i32(a,uint32(l0)+8)
if bI==e{goto aW
}
aF=0
aX:aG=aF
goto aS
aW:aF=11
goto aX
aU:aI=k-1
goto aV
ac:aJ=Q
goto ad
ae:R= *_i32(a,uint32(l0)+32)
if R!=0{goto aY
}
aK=1
aZ: *_i32(a,uint32(l0)+32)=aK
d=l0+32
if R!=0{goto a0
}
a1:bP= *_i32(a,uint32(l0)+4)
if bP==b+8{goto a2
}
aQ= *_i32(a,uint32(b)+8)
if aQ==0{goto q
}
bR= *_i32(a,uint32(b)+12)
*_i32(a,uint32(aQ)+4)=bR
q:bS= *_i32(a,uint32(l0)+20)
if bS==b+8{goto a3
}
aR= *_i32(a,uint32(b)+12)
if aR==0{goto d
}
bU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aR))=bU
d:r= *_i32(a,uint32(d))
if r!=r{goto a4
}
aS=0
a5: *_i32(a,uint32(d))=aS
if r!=r{goto d
}
T= *_i32(a,uint32(b)+24)
if T==0{B=f
goto a
}
a6:g= *_i32(a,uint32(T))
if g==g{goto a7
}
aT=g
a8: *_i32(a,uint32(T))=aT
if g!=g{goto a6
}
if g!=1{B=f
goto a
}
B=f
goto a
aY:aK=R
goto aZ
a0:aL= *_i32(a,uint32(d))
if aL==1{goto a9
}
aM=aL
ba: *_i32(a,uint32(d))=aM
bb:q=2
bJ=m.G0
z=bJ-16
m.G0=z
aN= -100
bc:bK= *_i32(a,uint32(d))
if bK!=q{goto e
}
*_i32(a,uint32(z)+12)=0
bL= *_i32(a,uint32(d))
if bL!=q{goto e
}
*_i32(a,uint32(z)+12)=0
aO=aN+2
if aO!=0{aN=aO
goto bc
}
bM= *_i32(a,uint32(d))
if q==bM{goto r
}
e:m.G0=z+16
S= *_i32(a,uint32(d))
if S!=0{goto bd
}
aP=2
be: *_i32(a,uint32(d))=aP
if S!=0{goto bb
}
goto a1
a9:aM=2
goto ba
r:bN=Fn38010(m,d,q,0)
a=m.M
bO= *_i32(a,uint32(d))
if bO==q{goto r
}
goto e
bd:aP=S
goto be
a2:bQ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+4)=bQ
goto q
a3:bT= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+20)=bT
goto d
a4:aS=r
goto a5
a7:aT=g-1
goto a8
af:aU=U
goto ag
ah:s=b+20
aV= *_i32(a,uint32(b)+20)
if aV==1{goto bf
}
aW=aV
bg: *_i32(a,uint32(b)+20)=aW
bh:t=2
bV=m.G0
A=bV-16
m.G0=A
aX= -100
bi:bW= *_i32(a,uint32(s))
if bW!=t{goto f
}
*_i32(a,uint32(A)+12)=0
bX= *_i32(a,uint32(s))
if bX!=t{goto f
}
*_i32(a,uint32(A)+12)=0
aY=aX+2
if aY!=0{aX=aY
goto bi
}
bY= *_i32(a,uint32(s))
if t==bY{goto s
}
f:m.G0=A+16
V= *_i32(a,uint32(b)+20)
if V!=0{goto bj
}
aZ=2
bk: *_i32(a,uint32(b)+20)=aZ
if V!=0{goto bh
}
goto ai
bf:aW=2
goto bg
s:bZ=Fn38010(m,s,t,0)
a=m.M
b0= *_i32(a,uint32(s))
if b0==t{goto s
}
goto f
bj:aZ=V
goto bk
ak:a1=l+1
goto al
am:W=a0
goto an
ao:X= *_i32(a,uint32(l1)+4)
if 0<X{goto bl
}
a5=a2
bm:a6=a5+12
bn:u= *_i32(a,uint32(a6))
if u!=u{goto bo
}
a7=0
bp: *_i32(a,uint32(a6))=a7
if u!=u{goto bn
}
goto n
bl:a3= *_i32(a,uint32(l1)+4)
if a3==X{goto bq
}
a4=a3
br: *_i32(a,uint32(l1)+4)=a4
b3= *_i32(a,uint32(b)+8)
a5=b3
goto bm
bq:a4=X| -2147483648
goto br
bo:a7=u
goto bp
aq:a8=n-1
goto ar
as:a9=W
goto at
aN:b6=28255056
b7= *(*int32)(unsafe.Add(a,_consts[144]))
if b7!=b6{goto bs
}
bt: *(*uint8)(unsafe.Add(a,_consts[146]))=uint8(bb)
goto aO
bs:Fn37797(m)
a=m.M
goto bt
aP:Y=ba
goto aQ
av:b8=28255056
b9= *(*int32)(unsafe.Add(a,_consts[144]))
if b9!=b8{goto bu
}
bv: *(*uint8)(unsafe.Add(a,_consts[146]))=uint8(Z)
goto aw
bu:Fn37797(m)
a=m.M
goto bv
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
