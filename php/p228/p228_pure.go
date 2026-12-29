//go:build !arm64 && !amd64

package p228
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p227"
"math"
"unsafe"
)
func Fn1996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var p,b,c,q,r,s,f,g,t,u,v,w,x,h,y,z int32
var d,A,i,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var j int32
var k,P,Q,e,l,n,o int64
p=m.G0
b=p-16
m.G0=b
c=Fn1921(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+8)=l2
r=Fn9432(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(b)+12)=r
if l3!=0{goto c
}
d:h= *(*int32)(unsafe.Add(a,_consts[0]))
y= *_i32(a,uint32(h)+24)
z= *_i32(a,uint32(h)+16)
d=Fn11462(m,(y-int32(uint32(z^-1)>>30)&1)<<4+56)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i64(a,uint32(d))=0
i=d+8
B= *(*int32)(unsafe.Add(a,_consts[0]))
Fn13598(m,i,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(d))=c
*_i32(a,uint32(d)+28)=27974632
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=i
D= *_i32(a,uint32(b)+12)
Fn9433(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=0
e:m.G0=b+16
return j
a:return 0
f:k= *_i64(a,uint32(c)+32)
if 0<k{goto g
}
b:H= *_i32(a,uint32(c))
Fn11415(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn11415(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+12)
Fn9433(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[1]))
Fn1920(m,N,9146344,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j= -1
goto e
c:f=l2+l3
h:g=Fn9439(m,b+12)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn9440(m,g,b+8,f,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto f
}
Fn1929(m,c,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(b)+8)
if x!=f{goto h
}
goto d
g:P= *_i64(a,uint32(c)+8)
Q= *_i64(a,uint32(c)+16)
e=Q
l=k
i:F= *_i32(a,uint32(c))
Fn13803(m,F+base.I32_wrap_i64(e&(P+4294967295))<<4)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n=1
o=l-n
if o!=0{e=e+n
l=o
goto i
}
goto b
goto b
}
func Fn2088(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,A,b,B,C,D,E,F,G,c,k,H,I,J,l,f int32
var n,o,p,q,r,s,K,d,t,L,g,N,h,u,O int32
var i,P,v,Q,R,w,x,S,e,T,U,y,z int64
j=0
A=m.G0
b=A-16
m.G0=b
*_i32(a,uint32(b)+12)=j
*_i32(a,uint32(b)+8)=j
B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
C=Fn11538(m,B,9511338,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
E= *_i32(a,uint32(l0)+16)
Fn1922(m,E-8)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(G-8))
k= *_i32(a,uint32(b)+8)
if k==1{goto c
}
J= *_i32(a,uint32(b)+12)
i=base.I64_extend_i32_s(k)
P= *_i64(a,uint32(c)+32)
l=base.I32_wrap_i64(i+P)
if 8<=uint32(l){goto d
}
s=8
e:v=base.I64_extend_i32_u(s)
Q= *_i64(a,uint32(c)+8)
if Q<v{goto f
}
g:if i!=0{goto h
}
b:m.G0=b+16
return
a:return
c:H= *_i32(a,uint32(b)+12)
Fn1929(m,c,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
d:f=1
n=l-f
o=int32(uint32(n)>>(uint(f)%32))|n
p=int32(uint32(o)>>2)|o
q=int32(uint32(p)>>4)|p
r=int32(uint32(q)>>8)|q
s=int32(uint32(r)>>16)|r+f
goto e
f:Fn1925(m,c,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
h:R= *_i64(a,uint32(c)+24)
d=J
w=R
x=i
i:t=4
L= *_i32(a,uint32(d+t))
g= *_i32(a,uint32(d))
N= *_i32(a,uint32(c))
h=N+base.I32_wrap_i64(w)<<(uint(t)%32)
u= *_i32(a,uint32(d+8))
*_i32(a,uint32(h)+8)=u
*_i32(a,uint32(h)+4)=L
*_i32(a,uint32(h))=g
if u&65280!=0{goto j
}
k:S= *_i64(a,uint32(c)+32)
e=1
*_i64(a,uint32(c)+32)=S+e
T= *_i64(a,uint32(c)+8)
U= *_i64(a,uint32(c)+24)
y=(T-e)&(U+e)
*_i64(a,uint32(c)+24)=y
z=x-e
if z!=0{d=d+16
w=y
x=z
goto i
}
goto b
j:O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O+1
goto k
}
func Fn2305(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,U,c,g,V,W,X,Y,Z,x,aa,ab,ac,ad,ae,y int32
var af,ag,ah,k,p,z,A,e,q,r,s,f,i,B,ai,C int32
var D,l,t,E,F,G,j,u,H,I,aj,J,h,K,L,N int32
var O,P,v,Q,w,n,R,d,S,ak,al,T,b int32
o=0
U=m.G0
c=U-1072
m.G0=c
g= *_i32(a,uint32(l0)+40)
if g&2048==o{goto d
}
V=int32(*_u8(a,uint32(l1)+304))
if V==0{goto d
}
if g&32|l2==0{goto f
}
if l2==0{goto g
}
h: *_i32(a,uint32(c)+32)=l1+304
Y=Fn2271(m,l0,8604144,c+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
if Y== -1{goto i
}
x=1
j:b=x
a:m.G0=c+1072
return b
d:if g&16777216==0{goto e
}
aa=int32(*_u8(a,uint32(l1)+312))
if aa==0{goto e
}
if g&32|l2==0{goto k
}
if l2==0{goto l
}
m: *_i32(a,uint32(c)+16)=l1+312
ad=Fn2271(m,l0,8635152,c+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if ad== -1{goto n
}
y=1
o:b=y
goto a
f:b=1
goto a
g:W=Fn2274(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
if W== -1{b= -1
goto a
}
goto h
c:return 0
i:x= -1
goto j
e:if g&16==0{b=o
goto a
}
af=int32(*_u8(a,uint32(l1)+224))
if af==0{b=o
goto a
}
if l2==0{goto p
}
q:k=l1+224
p=c+48
z=1024
A=Fn38006(m,k,8390877)
a=m.M
if A!=0{goto r
}
v=p
Q=z
w=k
s:n=Fn37997(m,w)
a=m.M
if uint32(Q)<=uint32(n){d= -1
goto b
}
if n!=0{goto t
}
u:R=0
*_u8(a,uint32(v+n))=uint8(R)
d=R
b:if d== -1{goto v
}
S=p
w: *_i32(a,uint32(c))=S
ak=Fn2271(m,l0,8635152,c)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
if ak== -1{goto x
}
T=1
y:b=T
goto a
k:b=1
goto a
l:ab=Fn2274(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
if ab== -1{b= -1
goto a
}
goto m
n:y= -1
goto o
p:if g&32==0{b=1
goto a
}
ag=Fn2274(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto c
}
if ag== -1{b= -1
goto a
}
goto q
r:e= -1
q=p
r=z
s=k
f=A
z:i=f-s
if uint32(r)<=uint32(i){d=e
goto b
}
if i!=0{goto A
}
B:B=int32(*_u8(a,uint32(f)+2))
if B==0{d=e
goto b
}
ai=int32(*_u8(a,uint32(f)+3))
if ai!=63{d=e
goto b
}
C=r-i
D=q+i
l=5
t=f
C:E=l+f
F=int32(*_u8(a,uint32(E-1)))
if F==0{d=e
goto b
}
if F!=58{goto D
}
j=t
u=0
E:H=int32(*_u8(a,uint32(j+5)))
if H==0{d=e
goto b
}
if H!=125{goto F
}
if B!=120{d=e
goto b
}
aj= *_i32(a,uint32(l0)+56)
J=aj&73
if J!=0{goto G
}
h=u
H:if uint32(C)<=uint32(h){d=e
goto b
}
if h!=0{goto I
}
J:L=C-h
N=h+D
O=j+6
P=Fn38006(m,O,8390877)
a=m.M
if P!=0{q=N
r=L
s=O
f=P
goto z
}
v=N
Q=L
w=j+6
goto s
A:base.MemoryCopy(m,q,s,i)
goto B
D:G=1
l=l+G
t=t+G
goto C
F:I=1
j=j+I
u=u+I
goto E
G:h=l-5
goto H
I:if J!=0{goto K
}
K=E
L:base.MemoryCopy(m,D,K,h)
goto J
K:K=f+4
goto L
t:base.MemoryCopy(m,v,w,n)
goto u
v:S=k
goto w
x:T= -1
goto y
}
func Fn2559(m*base.Module,l0 int32,l1 int32){a:=m.M
var bc,d,bd,Z,be,g,bf,h,c,bg,bh,i,bi,aa,bj,B int32
var C,ab,ac,ad,j,ae,k,af,bk,D,bl,bm,bn,E,bo,bp int32
var bq,ag,br,bs,b,ah,l,bt,bu,bv,ai,n,F,aj,ak,o int32
var p,al,bw,bx,am,an,ao,ap,by,G,aq,ar,bz,as,q,H int32
var bA,at,r,I,au,bB,bC,J,av,aw,bD,K,ax,ay,az,s int32
var bE,bF,bG,aA,t,L,aB,aC,u,v,aD,bH,bI,aE,aF,aG int32
var aH,bJ,N,aI,aJ,bK,aK,w,O,bL,aL,x,P,aM,bM,bN int32
var Q,aN,aO,bO,R,aP,aQ,bP,aR,y,bQ,bR,aS,S,T,z int32
var U,aT,bS,bT,aU,e,aV,aW,bU,bV,bW,bX,aX,aY,bY,V int32
var aZ,a0,bZ,b0,a1,W,A,a2,f,a3,X,b1,a4,b2,b3,b4 int32
var b5,b6,b7,b8,a5,a6,b9,Y,a7,a8,ca int32
var a9,cb,ba,bb int64
bc=m.G0
d=bc-16
m.G0=d
bd= *_i32(a,uint32(l0)+28)
if bd!=2{goto i
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[2]))
bg=int32(*_u8(a,uint32(l0)+56))
if bg==8{goto j
}
D=c
k:if D==0{goto l
}
bm= *_i32(a,uint32(D)+4)
Fn11503(m,3,1,bm+20,0,h)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
b:m.G0=d+16
return
i:Z=2
Fn11502(m,Z,Z)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
bf=m.ExcPending
if bf==0{goto b
}
a:return
c:E=l0- -64
bo=int32(*_u8(a,uint32(l0)+72))
if bo==4{goto m
}
bp=Fn11526(m,E,d+8,2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{goto n
}
cb= *_i64(a,uint32(d)+8)
ba=cb
o:bb=ba-1
if uint64(bb)<=2{goto p
}
Fn11511(m,2,9272865,0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
j:if c==0{goto c
}
bh= *_i32(a,uint32(h))
i= *_i32(a,uint32(bh)+16)
if i==c{goto c
}
bi=int32(*_u8(a,uint32(c)+16))
if bi&1!=0{goto q
}
ad=i
r:j= *_i32(a,uint32(ad)+8)
ae=base.B2i32(j==c)
if j==c{k=ae
goto d
}
if j!=0{ad=j
goto r
}
k=ae
d:af=k
s:if af!=0{goto c
}
bk= *(*int32)(unsafe.Add(a,_consts[2]))
D=bk
goto k
q:aa= *_i32(a,uint32(i)+312)
if aa==0{goto t
}
bj= *_i32(a,uint32(i)+328)
B=bj
C=aa-1
u:ab= *_i32(a,uint32(B))
ac=base.B2i32(ab==c)
if ab==c{k=ac
goto d
}
if C!=0{B=B+4
C=C-1
goto u
}
k=ac
goto d
t:af=0
goto s
l:Fn11503(m,9,1,0,18,h)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
m:a9= *_i64(a,uint32(E))
*_i64(a,uint32(d)+8)=a9
ba=a9
goto o
n:ag=0
Fn11503(m,9,2,ag,ag,E)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
e: *_i32(a,uint32(l1)+8)=3
goto b
v:aR=0
y= *_i32(a,uint32(b)+8)
bQ= *_i32(a,uint32(b)+uint32(_consts[3]))
if bQ!=0{goto w
}
if y<2{goto f
}
b0= *_i32(a,uint32(b)+4)
a1=y
W=b0
A=aR
x:if 0<W{goto y
}
Y=a1
a7=W
z:a8=A+1
ca=base.I32_div_s(Y,int32(2))
if a8<ca{a1=Y
W=a7
A=a8
goto x
}
f:goto e
p:bs= *_i32(a,uint32(h))
b= *_i32(a,uint32(bs-8))
switch base.I32_wrap_i64(bb)-1{case 0:goto v
case 1:goto A
default:}
ah=0
l= *_i32(a,uint32(b)+8)
bt= *_i32(a,uint32(b)+uint32(_consts[3]))
if bt!=0{goto B
}
if l<=0{goto g
}
bz= *_i32(a,uint32(b)+4)
as=l
q=bz
H=ah
C:if 2<=q{goto D
}
K=as
ax=q
E:ay=H+1
if ay<K{as=K
q=ax
H=ay
goto C
}
g:goto e
A:az=0
Fn2696(m,b)
a=m.M
s= *_i32(a,uint32(b)+8)
bE= *_i32(a,uint32(b)+uint32(_consts[3]))
if bE!=0{goto F
}
if s<=0{goto h
}
bK= *_i32(a,uint32(b)+4)
aK=s
w=bK
O=az
G:if 2<=w{goto H
}
R=aK
aP=w
I:aQ=O+1
if aQ<R{aK=R
w=aP
O=aQ
goto G
}
h:goto e
B:if l<=0{goto g
}
bu= *_i32(a,uint32(b)+4)
bv= *_i32(a,uint32(b)+uint32(_consts[4]))
ai=l
n=bu
F=ah
J:if 2<=n{goto K
}
G=ai
aq=n
L:ar=F+1
if ar<G{ai=G
n=aq
F=ar
goto J
}
goto g
K:aj=2
ak= *_i32(a,uint32(bv+F<<(uint(aj)%32)))
o=ak
p=ak+n<<(uint(aj)%32)-4
al=0
M:bw= *_i32(a,uint32(o))
bx= *_i32(a,uint32(p))
*_i32(a,uint32(o))=bx
*_i32(a,uint32(p))=bw
am=4
an=1
ao=al+an
ap= *_i32(a,uint32(b)+4)
if ao<ap>>(uint(an)%32){o=o+am
p=p-am
al=ao
goto M
}
by= *_i32(a,uint32(b)+8)
G=by
aq=ap
goto L
D:bA= *_i32(a,uint32(b))
at= *_i32(a,uint32(bA+H<<2))
r=at+q-1
I=0
N:au=I+at
bB=int32(*_u8(a,uint32(au)))
bC=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(au))=uint8(bC)
*_u8(a,uint32(r))=uint8(bB)
J=1
av=I+J
aw= *_i32(a,uint32(b)+4)
if av<aw>>(uint(J)%32){r=r-J
I=av
goto N
}
bD= *_i32(a,uint32(b)+8)
K=bD
ax=aw
goto E
F:if s<=0{goto h
}
bF= *_i32(a,uint32(b)+4)
bG= *_i32(a,uint32(b)+uint32(_consts[4]))
aA=s
t=bF
L=az
O:if 2<=t{goto P
}
N=aA
aI=t
Q:aJ=L+1
if aJ<N{aA=N
t=aI
L=aJ
goto O
}
goto h
P:aB=2
aC= *_i32(a,uint32(bG+L<<(uint(aB)%32)))
u=aC
v=aC+t<<(uint(aB)%32)-4
aD=0
R:bH= *_i32(a,uint32(u))
bI= *_i32(a,uint32(v))
*_i32(a,uint32(u))=bI
*_i32(a,uint32(v))=bH
aE=4
aF=1
aG=aD+aF
aH= *_i32(a,uint32(b)+4)
if aG<aH>>(uint(aF)%32){u=u+aE
v=v-aE
aD=aG
goto R
}
bJ= *_i32(a,uint32(b)+8)
N=bJ
aI=aH
goto Q
H:bL= *_i32(a,uint32(b))
aL= *_i32(a,uint32(bL+O<<2))
x=aL+w-1
P=0
S:aM=P+aL
bM=int32(*_u8(a,uint32(aM)))
bN=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(aM))=uint8(bN)
*_u8(a,uint32(x))=uint8(bM)
Q=1
aN=P+Q
aO= *_i32(a,uint32(b)+4)
if aN<aO>>(uint(Q)%32){x=x-Q
P=aN
goto S
}
bO= *_i32(a,uint32(b)+8)
R=bO
aP=aO
goto I
w:if y<2{goto f
}
bR= *_i32(a,uint32(b)+4)
aS= *_i32(a,uint32(b)+uint32(_consts[4]))
S=y
T=bR
z=aR
T:if 0<T{goto U
}
V=S
aZ=T
V:a0=z+1
bZ=base.I32_div_s(V,int32(2))
if a0<bZ{S=V
T=aZ
z=a0
goto T
}
goto f
U:U=2
aT=aS+(z^-1)<<(uint(U)%32)
bS= *_i32(a,uint32(aT+S<<(uint(U)%32)))
bT= *_i32(a,uint32(aS+z<<(uint(U)%32)))
aU=0
e=aU
aV=aU
W:aW=e+bT
bU= *_i32(a,uint32(aW))
bV= *_i32(a,uint32(b)+8)
bW= *_i32(a,uint32(aT+bV<<2))
bX= *_i32(a,uint32(bW+e))
*_i32(a,uint32(aW))=bX
*_i32(a,uint32(e+bS))=bU
aX=aV+1
aY= *_i32(a,uint32(b)+4)
if aX<aY{e=e+4
aV=aX
goto W
}
bY= *_i32(a,uint32(b)+8)
V=bY
aZ=aY
goto V
y:a2=(A^ -1)<<2
f=0
X:a3= *_i32(a,uint32(b))
X=2
b1= *_i32(a,uint32(a3+A<<(uint(X)%32)))
a4=b1+f
b2=int32(*_u8(a,uint32(a4)))
b3= *_i32(a,uint32(b)+8)
b4= *_i32(a,uint32(a3+b3<<(uint(X)%32)+a2))
b5=int32(*_u8(a,uint32(b4+f)))
*_u8(a,uint32(a4))=uint8(b5)
b6= *_i32(a,uint32(b))
b7= *_i32(a,uint32(b)+8)
b8= *_i32(a,uint32(b6+b7<<(uint(X)%32)+a2))
*_u8(a,uint32(b8+f))=uint8(b2)
a5=f+1
a6= *_i32(a,uint32(b)+4)
if a5<a6{f=a5
goto X
}
b9= *_i32(a,uint32(b)+8)
Y=b9
a7=a6
goto z
}
func Fn2728(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,f,g,q,h,r,c,i,s,j,t,k,u,l,v,n int32
var d,e int32
var o,p float64
b= *_i32(a,uint32(l0))
if b<l4{goto c
}
c= *_i32(a,uint32(l2))
if l5<b{goto d
}
if l5<c{goto e
}
if l4<=c{goto a
}
l= *_i32(a,uint32(l3))
v= *_i32(a,uint32(l1))
n=l-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(l-v),base.F64_convert_i32_s(c-b)),base.F64_convert_i32_s(c-l4)))
f:d=l4
e=n
b: *_i32(a,uint32(l3))=e
*_i32(a,uint32(l2))=d
a:return 1
c:f= *_i32(a,uint32(l2))
if f<l4{goto g
}
g= *_i32(a,uint32(l1))
q= *_i32(a,uint32(l3))
o=base.F64_div(base.F64_convert_i32_s(q-g),base.F64_convert_i32_s(f-b))
*_i32(a,uint32(l1))=g-base.I32_trunc_sat_f64_s(base.F64_mul(o,base.F64_convert_i32_s(b-l4)))
*_i32(a,uint32(l0))=l4
h= *_i32(a,uint32(l2))
if h<=l5{goto a
}
r= *_i32(a,uint32(l3))
d=l5
e=r+base.I32_trunc_sat_f64_s(base.F64_mul(o,base.F64_convert_i32_s(l5-h)))
goto b
g:return 0
d:if l5<c{goto h
}
i= *_i32(a,uint32(l1))
s= *_i32(a,uint32(l3))
p=base.F64_div(base.F64_convert_i32_s(s-i),base.F64_convert_i32_s(c-b))
*_i32(a,uint32(l1))=i+base.I32_trunc_sat_f64_s(base.F64_mul(p,base.F64_convert_i32_s(l5-b)))
*_i32(a,uint32(l0))=l5
j= *_i32(a,uint32(l2))
if l4<=j{goto a
}
t= *_i32(a,uint32(l3))
n=t-base.I32_trunc_sat_f64_s(base.F64_mul(p,base.F64_convert_i32_s(j-l4)))
goto f
h:return 0
e:k= *_i32(a,uint32(l3))
u= *_i32(a,uint32(l1))
d=l5
e=k+base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(k-u),base.F64_convert_i32_s(c-b)),base.F64_convert_i32_s(l5-c)))
goto b
}
func Fn2842(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,q,Q,r,R,s,t,S,u,v,w,x,T,b,y,U int32
var V,z,W,A,X,B,C,f,Y,D,k,c,Z,aa,E,F int32
var G,ab,d,l,n,H,ac,I,o,ad,ae,af,ag,ah,J,ai int32
var aj,K,ak,L,al,N,O,g,am,P,p,e,an,ao,ap,aq int32
var ar,as int32
var h,at,au,i,av,aw int64
_,_=ag,ao
j=0
q=1
Q= *_i32(a,uint32(l0)+28)
if Q!=q{goto j
}
t=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S==7{goto k
}
u=t
v=1
w=9
x=6
l:Fn11503(m,w,v,0,x,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
k:b= *_i32(a,uint32(t))
h=0
y=0
U=int32(*_u8(a,uint32(b)+8))
if U&4!=0{goto m
}
A= *_i32(a,uint32(b)+16)
X= *_i32(a,uint32(b)+12)
B= *_i32(a,uint32(A+(X|base.I32_wrap_i64(h))<<2))
if B== -1{k=y
goto b
}
C=B
n:f=C+A
au= *_i64(a,uint32(f)+16)
if au!=h{goto d
}
Y= *_i32(a,uint32(f)+24)
if Y!=0{goto d
}
c=f
e:if c==0{goto f
}
Z=int32(*_u8(a,uint32(c)+8))
if Z!=6{goto f
}
aa= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(c))
F= *_i32(a,uint32(E)+16)
G=E+20
ab=Fn37997(m,G)
a=m.M
if F==ab{goto o
}
p:Fn13880(m,8848287,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f:ag=Fn11970(m,0,8679734,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return
j:r=1
Fn11502(m,r,r)
a=m.M
R=m.ExcPending
if R==0{s=0
u=s
v=j
w=q
x=s
goto l
}
a:return
q:i=1
J=0
ai=int32(*_u8(a,uint32(b)+8))
if ai&4!=0{goto r
}
L= *_i32(a,uint32(b)+16)
al= *_i32(a,uint32(b)+12)
N= *_i32(a,uint32(L+(al|base.I32_wrap_i64(i))<<2))
if N== -1{p=J
goto c
}
O=N
s:g=O+L
aw= *_i64(a,uint32(g)+16)
if aw!=i{goto g
}
am= *_i32(a,uint32(g)+24)
if am!=0{goto g
}
e=g
h:if e!=0{goto t
}
u:return
b:c=k
goto e
m:at=int64(*_u32(a,uint32(b)+20))
if uint64(h)<uint64(at){goto v
}
w:c=0
goto e
v:V= *_i32(a,uint32(b)+16)
z=V+base.I32_wrap_i64(h)<<4
W=int32(*_u8(a,uint32(z)+8))
if W!=0{k=z
goto b
}
goto w
x:k=y
goto b
d:D= *_i32(a,uint32(f)+12)
if D!= -1{C=D
goto n
}
goto x
o:d=G
l=F
y:n=int32(*_u8(a,uint32(d)))
if base.B2i32(5<=uint32(n-9))&base.B2i32(n!=32)==0{goto z
}
if uint32(l)<2{o=j
goto i
}
if n!=48{o=j
goto i
}
ac=int32(*_u8(a,uint32(d+1)))
if(ac-88)&223!=0{goto A
}
I=2
B:o=I
i:ad=Fn14173(m,aa-16,d+o,16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!= -1{goto q
}
goto p
z:H=1
d=d+H
l=l-H
goto y
A:I=0
goto B
c:e=p
goto h
r:av=int64(*_u32(a,uint32(b)+20))
if uint64(i)<uint64(av){goto C
}
D:e=0
goto h
C:aj= *_i32(a,uint32(b)+16)
K=aj+base.I32_wrap_i64(i)<<4
ak=int32(*_u8(a,uint32(K)+8))
if ak!=0{p=K
goto c
}
goto D
E:p=J
goto c
g:P= *_i32(a,uint32(g)+12)
if P!= -1{O=P
goto s
}
goto E
t:an=int32(*_u8(a,uint32(e)+8))
if an!=7{goto F
}
aq= *_i32(a,uint32(l0)+16)
ar= *_i32(a,uint32(e))
Fn11546(m,aq,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto u
F:ao=Fn11970(m,0,8593864,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return
}
func Fn3135(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,v,b,w,x,y,z,o,A,B,C,g,i,D,c,E int32
var F,p,G,H,d,j,I,J,K,L,N,h,O,q,P,r int32
var k,s,t,l,Q,R,S,e,f,T,u,U int32
n=0
v=m.G0
b=v-32
m.G0=b
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=n
Fn3096(m,n)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+28)
y=int32(*_u8(a,uint32(l0)+24))
z= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+4)=z
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+8)=b+24
if y==8{goto e
}
o=0
f:A=Fn11539(m,x,o,8805101,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto b
}
C= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(C))
i=g-16
Fn3096(m,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c= *_i32(a,uint32(g-8))
if c==0{goto g
}
H= *_i32(a,uint32(b)+24)
d=g-12
j=0
I= *_i32(a,uint32(d))
if I<=j{goto h
}
t=0
i:l=t
j:Q= *_i32(a,uint32(d))
*(*int32)(unsafe.Add(a,_consts[6]))=Q
R= *_i32(a,uint32(d))
if 0<R{goto k
}
e=Fn37997(m,l)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
u=f+20
if e!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
U=0
*_u8(a,uint32(e+u))=uint8(U)
b:m.G0=b+32
return
a:return
e:o=l0+16
goto f
g:E= *_i32(a,uint32(g-12))
*(*int32)(unsafe.Add(a,_consts[6]))=E
Fn3104(m,i,9022530)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
p=0
Fn13876(m,p,9022530,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
h:J= *_i32(a,uint32(c))
if J!=25880872{goto n
}
K= *_i32(a,uint32(d))
if 0<K{k=j
goto c
}
switch H{case 0:goto o
case 1:goto p
default:}
*_i32(a,uint32(d))=1
s=0
q:t=s
goto i
n: *_i32(a,uint32(d))=16
l=0
goto j
c:s=k
goto q
d:O=int32(*_u8(a,uint32(h)+4))
if O==0{k=j
goto c
}
q=Fn34391(m,h)
a=m.M
P=int32(*_u8(a,uint32(q)))
if P!=0{goto r
}
r=8476035
s:k=r
goto c
t:N= *_i32(a,uint32(c)+12)
h=N+88
goto d
p:h=c+20
goto d
o:L=int32(*_u8(a,uint32(c)+60))
if L==0{goto t
}
h=c+20
goto d
r:r=q
goto s
k:Fn3104(m,i,8917304)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:base.MemoryCopy(m,u,l,e)
goto m
}
func Fn3187(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,j,D,f,E,k,g,l,n,o,F,p,q,b,h,r int32
var s,t,u,G,v,w,d,e,H,I,J,K,i,L,N,O int32
var P,x,y,z,A,B,C,Q int32
var R int64
_,_,_=H,K,O
c=0
j= *_i32(a,uint32(l0)+16)
Fn3096(m,c)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f= *_i32(a,uint32(l0)+28)
if 3<=uint32(f){goto g
}
k=9370286
if f==0{goto h
}
g=l0+48
l=int32(*_u8(a,uint32(l0)+56))
if l!=6{goto i
}
p= *_i32(a,uint32(g))
if p==0{b=c
goto c
}
q=p
j:b=q+20
c:if f!=2{d=k
e=b
goto b
}
h=l0- -64
r=0
s=int32(*_u8(a,uint32(l0)+72))
if s!=6{goto k
}
v= *_i32(a,uint32(h))
if v==0{d=r
e=b
goto b
}
w=v
l:d=w+20
e=b
b:H=27981296
I=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
J=1
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(J)
K=27981288
R= *(*int64)(unsafe.Add(a,_consts[8]))
*(*int64)(unsafe.Add(a,_consts[8]))=0
i=j-56
L=Fn3180(m,i,i,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto m
}
d: *(*int64)(unsafe.Add(a,_consts[8]))=R
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(I)
return
a:return
e:Fn11503(m,C,B,0,A,z)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
g:Fn11502(m,0,2)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
z=0
A=c
B=c
C=1
goto e
f:z=x
A=5
B=y
C=9
goto e
h:d=k
e=9370286
goto b
i:n=1
if l==n{b=c
goto c
}
o=Fn11520(m,g,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o!=0{q=o
goto j
}
x=g
y=n
goto f
k:if s==1{d=r
e=b
goto b
}
t=2
u=Fn11520(m,h,t)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if u==0{x=h
y=t
goto f
}
w=u
goto l
m:O=Fn3180(m,i,j-52,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto d
goto d
}
func Fn3206(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var p,q,r,b,s,t,e,h,u,v,f,i,c,w,g,j int32
var x,y,d,k,z,A,l,B int32
var C,n,o int64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-32
m.G0=b
s=int32(*_u8(a,uint32(l0)+8))
switch s-1{case 0:goto a
default:case 3:goto e
case 5:goto f
case 6:goto g
}
Fn3176(m,l2,1,8660505,0)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
a:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
g:g= *_i32(a,uint32(l0))
j= *_i32(a,uint32(g)+20)
if j==0{goto a
}
x= *_i32(a,uint32(g)+8)
y= *_i32(a,uint32(g)+16)
d=y
k=j
h:z=int32(*_u8(a,uint32(d+8)))
if z!=0{goto i
}
c:l=k-1
if l!=0{d=d+(32-x<<2&16)
k=l
goto h
}
goto a
f:v= *_i32(a,uint32(l1)+20)
f= *_i32(a,uint32(l1)+16)
n=base.I64_extend_i32_s(v-f)
i= *_i32(a,uint32(l0))
c= *_i32(a,uint32(i)+16)
o=base.I64_extend_i32_u(c)
if n<o{goto j
}
if c!=0{goto k
}
l: *_i32(a,uint32(l1)+16)=c+f
goto a
e:t= *_i32(a,uint32(l1)+20)
e= *_i32(a,uint32(l1)+16)
h=t-e
if!(h<=0){C= *_i64(a,uint32(l0))
*_i32(a,uint32(l1)+16)=e+1
*_u8(a,uint32(e))=uint8(C)
goto a
}
*_i64(a,uint32(b))=1
*_i64(a,uint32(b)+8)=base.I64_extend_i32_s(h)
Fn3176(m,l2,15,8954271,b)
a=m.M
u=m.ExcPending
if u==0{goto a
}
b:return
j: *_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=o
Fn3176(m,l2,15,8954271,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
goto a
k:base.MemoryCopy(m,f,i+20,c)
goto l
i:Fn3206(m,d,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
goto c
goto c
}
func Fn3262(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var n,o,f,p,q,x,a,g,d,e,r,s,y,h,z,t int32
var u,A,i,B,j,C,v,b,w,k,l int32
n=0
o=l1
f=n
p=n
b:q=Fn34897(m,l0)
c=m.M
x=m.ExcPending
if x!=0{goto c
}
if q== -1{goto d
}
a=f
g=p
e:if q<=a{k=o
l=g
goto f
}
d=a+1
e=int32(*(*uint8)(unsafe.Add(c,uint32(l2+a))))
if uint32((e+11)&255)<205{b=d
goto a
}
if l3==d{b=d
goto a
}
r=int32(*(*uint8)(unsafe.Add(c,uint32(l2+d))))
s=base.I32_extend8_s(r)
if e&240==224{goto g
}
if uint32(e)<=223{goto h
}
A=int32(*(*uint8)(unsafe.Add(c,uint32(int32(uint32(r)>>4))+uint32(_consts[9]))))
if int32(uint32(A)>>(uint(e&7)%32))&1==0{b=d
goto a
}
i=a+2
if i==l3{b=l3
goto a
}
B=int32(*(*int8)(unsafe.Add(c,uint32(l2+i))))
if-65<B{b=i
goto a
}
j=a+3
if j==l3{b=l3
goto a
}
C=int32(*(*int8)(unsafe.Add(c,uint32(l2+j))))
if C< -64{goto i
}
v=j
j:b=v
a:w=g+1
if b!=a{a=b
g=w
goto e
}
k=0
l=w
f:if l<=k{o=k
f=a
p=l
goto b
}
d:return f
c:return 0
g:y=int32(*(*uint8)(unsafe.Add(c,uint32(e&15)+uint32(_consts[10]))))
if int32(uint32(y)>>(uint(int32(uint32(s&224)>>5))%32))&1==0{b=d
goto a
}
h=a+2
if h==l3{b=l3
goto a
}
z=int32(*(*int8)(unsafe.Add(c,uint32(l2+h))))
if z< -64{goto k
}
t=h
l:b=t
goto a
k:t=a+3
goto l
h:if s< -64{goto m
}
u=d
n:b=u
goto a
m:u=a+2
goto n
i:v=a+4
goto j
}
func Fn3493(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var d,n,b,o,p,q,r,s,e,t,c,u,f,v,w,x int32
var y,z,g,A,h,B,C,i,D,E,F,G,H,j,k,I int32
var J,l int32
_,_=r,B
d=0
n=m.G0
b=n-96
m.G0=b
*_i32(a,uint32(b)+92)=d
*_i32(a,uint32(b)+88)=d
Fn3096(m,d)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if 2<=uint64(l2){goto c
}
q= *(*int32)(unsafe.Add(a,_consts[11]))
r=Fn11547(m,l3,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e= *_i32(a,uint32(l3))
Fn3096(m,e-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
c=e-12
Fn3088(m,b+92,b+88,l0,l1,c)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f= *_i32(a,uint32(c))
if 0<f{goto d
}
w= *_i32(a,uint32(b)+92)
x= *_i32(a,uint32(b)+88)
y=Fn34190(m,w,x,base.I32_wrap_i64(l2),0,-1,b+16,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g= *_i32(a,uint32(b)+92)
if g!=0{goto e
}
f:h= *_i32(a,uint32(c))
if 0<h{goto g
}
Fn3489(m,l3,y,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j=0
k= *_i32(a,uint32(c))
if k<=j{l=j
goto h
}
*(*int32)(unsafe.Add(a,_consts[6]))=k
Fn3097(m,0,9061439)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:Fn13803(m,l3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
i:l= -1
h:m.G0=b+96
return l
a:return 0
c:Fn11511(m,2,9293367,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto i
d: *(*int32)(unsafe.Add(a,_consts[6]))=f
Fn3097(m,0,9063842)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
e:Fn11415(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto f
g: *_i32(a,uint32(b)+12)=0
*(*int32)(unsafe.Add(a,_consts[6]))=h
*_i32(a,uint32(b))=l0
B=Fn13850(m,b+12,0,9593560,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
i= *_i32(a,uint32(b)+12)
if i==0{goto j
}
Fn3097(m,0,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(b)+12)
Fn11415(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
j:Fn3097(m,0,8640342)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
goto b
}
func Fn3523(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var J,b,q,r,K,d,s,L,N,e,t,f,O,g,P,Q int32
var u,R,v,h,w,S,x,y,T,z,A,i,j,U,c,k int32
var B,l,n,V,o,C,D,W,X,E,Y,F,p,G,H,I int32
var Z int32
_,_=P,W
J=Fn37997(m,l2)
a=m.M
b=Fn13251(m,l1,l2,J)
a=m.M
if b==0{goto c
}
q=int32(*_u8(a,uint32(b)+8))
if q==10{goto d
}
d=b
s=q
e:if s&255!=6{goto f
}
L=Fn37990(m,l2,8963489)
a=m.M
if L==0{goto a
}
N=Fn37990(m,l2,9052750)
a=m.M
if N==0{goto a
}
e= *_i32(a,uint32(l0))
if e==0{goto g
}
t= *_i32(a,uint32(e)+16)
f=t+1
O= *_i32(a,uint32(l0)+4)
if uint32(f)<uint32(O){v=e
h=f
w=t
goto h
}
g=f
i:P=Fn13743(m,l0,g,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
u= *_i32(a,uint32(l0))
R= *_i32(a,uint32(u)+16)
v=u
h=g
w=R
h:S=95
*_u8(a,uint32(v+w)+20)=uint8(S)
x= *_i32(a,uint32(l0))
*_i32(a,uint32(x)+16)=h
y= *_i32(a,uint32(d))
T= *_i32(a,uint32(y)+16)
c=T
k=h
B=x
l=y+20
j:n=c+k
V= *_i32(a,uint32(l0)+4)
if uint32(n)<uint32(V){F=n
p=c
G=k
H=B
I=l
goto k
}
o=n
C=c
D=l
l:W=Fn13743(m,l0,o,0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
E= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(E)+16)
F=o
p=C
G=Y
H=E
I=D
k:if p!=0{goto m
}
n:Z= *_i32(a,uint32(l0))
*_i32(a,uint32(Z)+16)=F
return 0
c:return 1
d:r= *_i32(a,uint32(b))
K=int32(*_u8(a,uint32(r)+16))
d=r+8
s=K
goto e
f:return-1
a:z= *_i32(a,uint32(d))
A=z+20
i= *_i32(a,uint32(z)+16)
j= *_i32(a,uint32(l0))
if j==0{goto o
}
U= *_i32(a,uint32(j)+16)
c=i
k=U
B=j
l=A
goto j
g:g=1
goto i
b:return 0
o:o=i
C=i
D=A
goto l
m:base.MemoryCopy(m,G+H+20,I,p)
goto n
}
func Fn4267(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var P,d,v,w,x,Q,R,b,S,T,U,y,l,z,n,V int32
var o,p,h,W,X,A,B,i,C,D,E,q,r,F,s,Y int32
var t,u,j,Z,aa,G,H,k,I,J,K,f,ab,ac,ad,L int32
var ae,af,ag,ah,ai,N,O,aj,ak,al,e,c,am,an,ao,g int32
P=m.G0
d=P-16
m.G0=d
*_i32(a,uint32(l2))=0
if l1!=0{b=l1
goto d
}
v=0
w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(w)+8)
if x==v{b=v
goto d
}
Q= *_i32(a,uint32(w))
R= *_i32(a,uint32(Q+x<<2-4))
b=R
d:S=int32(*_u8(a,uint32(l0)+40))
if S!=1{e=b
goto a
}
T= *_i32(a,uint32(b)+12)
if T!=2{c=b
goto b
}
U= *_i32(a,uint32(b)+4)
y=U-178
if 11<uint32(y){c=b
goto b
}
if int32(1)<<(uint(y)%32)&2371==0{c=b
goto b
}
l=d+12
z= *_i32(a,uint32(l0)+16)
n= *_i32(a,uint32(z)+8)
if n!=0{goto h
}
i:i=0
if l==i{q=i
goto j
}
C=i
D=i
k: *_i32(a,uint32(l))=C
E=D
l:q=E
j:r=d+8
F= *_i32(a,uint32(l0)+16)
s= *_i32(a,uint32(F)+8)
if s!=0{goto m
}
n:k=0
if r==k{f=k
goto o
}
I=k
J=k
p: *_i32(a,uint32(r))=I
K=J
q:f=K
o:if q!=0{goto r
}
if f!=0{goto e
}
L= *_i32(a,uint32(l0)+16)
ae= *_i32(a,uint32(L)+8)
if ae==0{goto s
}
af= *_i32(a,uint32(L))
ag= *_i32(a,uint32(af))
e=ag
a:if e!=0{c=e
goto b
}
g=0
c:m.G0=d+16
return g
b:am= *_i32(a,uint32(c)+4)
if am!=181{g=c
goto c
}
an= *_i32(a,uint32(c)+12)
if an!=2{g=c
goto c
}
ao= *_i32(a,uint32(c)+92)
g=ao
goto c
h:V= *_i32(a,uint32(z))
o=V+n<<2-4
p=1-n
t:h= *_i32(a,uint32(o))
W= *_i32(a,uint32(h)+4)
if W!=181{goto f
}
X= *_i32(a,uint32(h)+12)
if X!=2{goto f
}
if l==0{E=h
goto l
}
C=0-p
D=h
goto k
f:A=1
B=p+A
if B!=A{o=o-4
p=B
goto t
}
goto i
m:Y= *_i32(a,uint32(F))
t=Y+s<<2-4
u=1-s
u:j= *_i32(a,uint32(t))
Z= *_i32(a,uint32(j)+4)
if Z!=178{goto g
}
aa= *_i32(a,uint32(j)+12)
if aa!=2{goto g
}
if r==0{K=j
goto q
}
I=0-u
J=j
goto p
g:G=1
H=u+G
if H!=G{t=t-4
u=H
goto u
}
goto n
e:ah= *_i32(a,uint32(f)+28)
if ah!=0{goto v
}
ai= *_i32(a,uint32(d)+8)
N=ai-1
O= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(O)+8)
if uint32(aj)<=uint32(N){goto w
}
ak= *_i32(a,uint32(O))
al= *_i32(a,uint32(ak+N<<2))
e=al
goto a
r:if f!=0{goto x
}
y:ad= *_i32(a,uint32(q)+92)
g=ad
goto c
x:ab= *_i32(a,uint32(d)+12)
ac= *_i32(a,uint32(d)+8)
if uint32(ab)<=uint32(ac){goto e
}
goto y
s:e=0
goto a
v: *_i32(a,uint32(l2))=1
e=f
goto a
w:e=0
goto a
}
func Fn4517(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,i,v,w,x,y,f,j,k,z,l,c,A int32
var n,B,d,C,g,D,E,F,o,G,p,H,q,h,I,J int32
var K,L int32
var e,r int64
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=0{goto e
}
i= *(*int32)(unsafe.Add(a,_consts[12]))
v= *_i32(a,uint32(i)+100)
if v==0{goto d
}
w=int32(*_u8(a,uint32(i)+80))
if w!=6{goto d
}
x=Fn13254(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=x
f= *(*int32)(unsafe.Add(a,_consts[12]))
j= *_i32(a,uint32(f)+72)
k= *_i32(a,uint32(j)+16)
z= *_i32(a,uint32(f)+100)
l= *_i32(a,uint32(z)+4)
if l!=0{goto f
}
o=f
g:G= *_i32(a,uint32(o)+96)
p= *_i32(a,uint32(G)+84)
if p==0{goto h
}
H= *_i32(a,uint32(p)+8)
q=H
i:if q<=0{goto b
}
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+8)=k
h= *(*int32)(unsafe.Add(a,_consts[12]))
I= *_i32(a,uint32(h)+100)
*_i32(a,uint32(b)+12)=I
J= *_i32(a,uint32(h)+72)
*_i32(a,uint32(b)+4)=J+20
K= *_i32(a,uint32(h)+96)
Fn36124(m,K,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+16
return
e:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{goto b
}
a:return
d: *_i32(a,uint32(l1)+8)=2
goto b
f:c=0
e=0
j:A= *(*int32)(unsafe.Add(a,_consts[12]))
n= *_i32(a,uint32(A)+100)
B= *_i32(a,uint32(n)+8)
d= *_i32(a,uint32(B+c))
if d<0{goto c
}
C= *_i32(a,uint32(n)+12)
g= *_i32(a,uint32(C+c))
if g<d{goto c
}
if uint32(k)<uint32(g){goto c
}
Fn11564(m,l1,e,d+(j+20),g-d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k:r=e+1
if base.I64_extend_i32_u(l)!=r{c=c+4
e=r
goto j
}
F= *(*int32)(unsafe.Add(a,_consts[12]))
o=F
goto g
c:Fn11560(m,l1,e,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto k
h:q=0
goto i
}
func Fn4582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var j,o,g,k,f,d,a,p,l,q,r,y,s,t,u,v int32
var w,x,b,e,h,n,i int32
_=y
j= *(*int32)(unsafe.Add(c,uint32(l0)))
o= *(*int32)(unsafe.Add(c,uint32(l1)))
g=j+o
if o==0{goto b
}
if l3==0{goto b
}
k=l2
f=j
e:d=f+1
a=int32(*(*int8)(unsafe.Add(c,uint32(f))))
p=a&255
if 0<=a{goto f
}
if 12<=uint32((a+95)&255){goto g
}
if uint32(d)<uint32(g){goto c
}
b=d
e= -1
a: *(*int32)(unsafe.Add(c,uint32(k)))=e
h=k+4
if uint32(g)<=uint32(b){n=h
i=b
goto d
}
if uint32(h)<uint32(l2+l3<<2){k=h
f=b
goto e
}
n=h
i=b
d: *(*int32)(unsafe.Add(c,uint32(l0)))=i
*(*int32)(unsafe.Add(c,uint32(l1)))=g-i
return(n-l2)>>2
b:n=l2
i=j
goto d
f:b=d
e=p
goto a
c:q=f+2
r=int32(*(*uint8)(unsafe.Add(c,uint32(f)+1)))
if 93<uint32((r+95)&255){goto h
}
y=base.B2i32(uint32(a)<4294967239)
if uint32(a)<4294967239{goto i
}
s=22832304
j:if uint32(a)<4294967239{goto k
}
t=94
l:if uint32(a)<4294967239{goto m
}
u= -18706
n:if uint32(a)<4294967239{goto o
}
v= -322
p:w=int32(*(*uint16)(unsafe.Add(c,uint32(s+(t*p+u+r)<<1+v))))
if w!=0{goto q
}
x= -1
r:b=q
e=x
goto a
g:l= -1
if a== -55{b=d
e=l
goto a
}
if 77<uint32((a+80)&255){b=d
e=l
goto a
}
if uint32(g)<=uint32(d){b=d
e=l
goto a
}
goto c
h:b=q
e= -1
goto a
i:s=22805696
goto j
k:t=190
goto l
m:u= -24510
goto n
o:v= -130
goto p
q:x=w
goto r
}
func Fn4692(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,u,v,w,x,y,z,n,N,O,A,B,o,p int32
var q,C,r,f,b,s,P,g,h,D,E,F,G,H,I,t int32
var Q,R,J,K,i,j,L,k,l int32
c=l1<<1
d= *_i32(a,uint32(l2)+4)
e= *_i32(a,uint32(l2))
if uint32(d-e)<uint32(c){goto d
}
o=d
p=e
e:if l1==0{k=o
l=p
goto a
}
q=l0
C=l1
r=o
f=p
b=c-2
f:s= *_i32(a,uint32(q))
if uint32(s)<=65535{goto g
}
*_i32(a,uint32(l2)+4)=r
*_i32(a,uint32(l2))=f
Fn4757(m,s,3490,l2)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
g= *_i32(a,uint32(l2)+4)
h= *_i32(a,uint32(l2))
if uint32(b)<=uint32(g-h){i=g
j=h
goto c
}
D= *_i32(a,uint32(l2)+24)
E=1
F=g-D-20
G=int32(uint32(F)>>(uint(E)%32))
if uint32(b)<uint32(G){goto h
}
H=b
i:I=H+F
t=Fn11479(m,D,E,I,21)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if t==0{k=g
l=h
goto a
}
R= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
J=20
K=t+J
i=K+I
j=K+(h-R)-J
c:L=C-1
if L!=0{q=q+4
C=L
r=i
f=j
b=b-2
goto f
}
k=i
l=j
a: *_i32(a,uint32(l2)+4)=k
*_i32(a,uint32(l2))=l
return
d:u= *_i32(a,uint32(l2)+24)
v=1
w=d-u-20
x=int32(uint32(w)>>(uint(v)%32))
if uint32(c)<uint32(x){goto j
}
y=c
k:z=y+w
n=Fn11479(m,u,v,z,21)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if n==0{k=d
l=e
goto a
}
O= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=n
A=20
B=n+A
o=B+z
p=B+(e-O)-A
goto e
j:y=x
goto k
b:return
g: *_u16(a,uint32(f))=uint16(s)
i=r
j=f+2
goto c
h:H=G
goto i
}
func Fn4697(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,t,u,v,w,x,y,n,O,P,z,A,o,p int32
var q,B,r,f,b,C,Q,g,h,D,E,F,G,H,I,s int32
var R,S,J,K,i,j,L,N,k,l int32
c=l1<<2
d= *_i32(a,uint32(l2)+4)
e= *_i32(a,uint32(l2))
if uint32(d-e)<uint32(c){goto d
}
o=d
p=e
e:if l1==0{k=o
l=p
goto a
}
q=l0
B=l1
r=o
f=p
b=c-4
f:C= *_i32(a,uint32(q))
if C!= -1{goto g
}
*_i32(a,uint32(l2)+4)=r
*_i32(a,uint32(l2))=f
Fn4757(m,-1,3495,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
g= *_i32(a,uint32(l2)+4)
h= *_i32(a,uint32(l2))
if uint32(b)<=uint32(g-h){i=g
j=h
goto c
}
D= *_i32(a,uint32(l2)+24)
E=1
F=g-D-20
G=int32(uint32(F)>>(uint(E)%32))
if uint32(b)<uint32(G){goto h
}
H=b
i:I=H+F
s=Fn11479(m,D,E,I,21)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if s==0{k=g
l=h
goto a
}
S= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=s
J=20
K=s+J
i=K+I
j=K+(h-S)-J
c:L=4
N=B-1
if N!=0{q=q+L
B=N
r=i
f=j
b=b-L
goto f
}
k=i
l=j
a: *_i32(a,uint32(l2)+4)=k
*_i32(a,uint32(l2))=l
return
d:t= *_i32(a,uint32(l2)+24)
u=1
v=d-t-20
w=int32(uint32(v)>>(uint(u)%32))
if uint32(c)<uint32(w){goto j
}
x=c
k:y=x+v
n=Fn11479(m,t,u,y,21)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if n==0{k=d
l=e
goto a
}
P= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=n
z=20
A=n+z
o=A+y
p=A+(e-P)-z
goto e
j:x=w
goto k
b:return
g: *_i32(a,uint32(f))=C
i=r
j=f+4
goto c
h:H=G
goto i
}
func Fn4753(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,z,A,d,B,e,f,C,D,g,E,h,i,F,G,j int32
var H,k,l,I,J,n,K,o,p,L,N,q,O,r,s,P int32
var Q,t,R,u,v,S,T,w,U,V,x,W,y,X,Y,b int32
c=int32(uint32(l0)>>28)
if c!=0{goto c
}
d:e=int32(uint32(l0)>>24)&15
f=e|c
if f!=0{goto e
}
f:h=int32(uint32(l0)>>20)&15
i=h|f
if i!=0{goto g
}
h:k=int32(uint32(l0)>>16)&15
l=k|i
if l!=0{goto i
}
j:o=int32(uint32(l0)>>12)&15
p=o|l
if p!=0{goto k
}
l:r=int32(uint32(l0)>>8)&15
s=r|p
if s!=0{goto m
}
n:u=int32(uint32(l0)>>4)&15
v=u|s
if v!=0{goto o
}
p:V= *_i32(a,uint32(l1)+8)
x=l0&15
if x|v!=0{goto q
}
y=48
r:X=m.T0[V].(func(*base.Module,int32,int32)int32)(m,y,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b=X
b:return b
c:z=int32(*_i8(a,uint32(c)+uint32(_consts[13])))
A= *_i32(a,uint32(l1)+8)
d=m.T0[A].(func(*base.Module,int32,int32)int32)(m,z,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d<0{b=d
goto b
}
goto d
a:return 0
e:C=int32(*_i8(a,uint32(e)+uint32(_consts[13])))
D= *_i32(a,uint32(l1)+8)
g=m.T0[D].(func(*base.Module,int32,int32)int32)(m,C,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if g<0{b=g
goto b
}
goto f
g:F=int32(*_i8(a,uint32(h)+uint32(_consts[13])))
G= *_i32(a,uint32(l1)+8)
j=m.T0[G].(func(*base.Module,int32,int32)int32)(m,F,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if j<0{b=j
goto b
}
goto h
i:I=int32(*_i8(a,uint32(k)+uint32(_consts[13])))
J= *_i32(a,uint32(l1)+8)
n=m.T0[J].(func(*base.Module,int32,int32)int32)(m,I,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if n<0{b=n
goto b
}
goto j
k:L=int32(*_i8(a,uint32(o)+uint32(_consts[13])))
N= *_i32(a,uint32(l1)+8)
q=m.T0[N].(func(*base.Module,int32,int32)int32)(m,L,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if q<0{b=q
goto b
}
goto l
m:P=int32(*_i8(a,uint32(r)+uint32(_consts[13])))
Q= *_i32(a,uint32(l1)+8)
t=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,P,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if t<0{b=t
goto b
}
goto n
o:S=int32(*_i8(a,uint32(u)+uint32(_consts[13])))
T= *_i32(a,uint32(l1)+8)
w=m.T0[T].(func(*base.Module,int32,int32)int32)(m,S,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if w<0{b=w
goto b
}
goto p
q:W=int32(*_i8(a,uint32(x)+uint32(_consts[13])))
y=W
goto r
}
func Fn4946(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,l,n,o,g,p,q,r,h,s,t,e,f,u,v int32
var w,x,y,z,A,d,B,C,i,D,j,E,F,G,H,I int32
var J int32
var k,K,L int64
_=I
c=m.G0
b=c+ -64
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+36)=o
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+40)=c+ -16
if n==8{goto c
}
g=0
d:p=Fn11539(m,l,g,8805101,c+-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
k= *_i64(a,uint32(b)+48)
if k<0{goto e
}
t= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(t))
f= *_i32(a,uint32(e-8))
if f==0{goto f
}
x= *_i32(a,uint32(f)+8)
if uint32(x)<=1{goto g
}
d= *_i32(a,uint32(f))
B= *_i32(a,uint32(d)+28)
if B!=0{goto h
}
F= *_i32(a,uint32(d)+56)
K=m.T0[F].(func(*base.Module,int32)int64)(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if uint64(K)<=uint64(k){goto i
}
L= *_i64(a,uint32(b)+48)
H= *_i32(a,uint32(d)+68)
I=m.T0[H].(func(*base.Module,int32,int64)int32)(m,d,L)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
b:m.G0=b- -64
return
c:g=l0+16
goto d
a:return
e:r=int32(*_u8(a,uint32(l0)+24))
if r==8{goto j
}
h=2
k:Fn11511(m,h,9434711,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
j:h=1
goto k
f:u= *_i32(a,uint32(e)+16)
v= *_i32(a,uint32(u)+4)
*_i32(a,uint32(b))=v
Fn13876(m,0,9048228,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
g:y= *_i32(a,uint32(e)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b)+16)=z
Fn13876(m,0,9022407,c+-48)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:C=int32(*_u8(a,uint32(l0)+24))
if C==8{goto l
}
j=0
Fn13876(m,j,8972153,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
l:i=0
Fn13876(m,i,8972213,i)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
i: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4958(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,c,b,o,p,q,g,r,s,t,h,u,v,e,f int32
var w,x,y,z,A,B,C,d,D,E,F,G,i,H,I,J int32
var j,K,L,N int32
var k int64
l=m.G0
n=m.G4
if l-n<65536{goto c
}
c=m.G0
b=c+ -64
m.G0=b
o= *_i32(a,uint32(l0)+28)
p=int32(*_u8(a,uint32(l0)+24))
q= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+36)=q
*_i32(a,uint32(b)+32)=c+ -4
*_i32(a,uint32(b)+40)=c+ -16
if p==8{goto d
}
g=0
e:r=Fn11539(m,o,g,8805101,c+-32)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto b
}
k= *_i64(a,uint32(b)+48)
if k<0{goto f
}
v= *_i32(a,uint32(b)+60)
e= *_i32(a,uint32(v))
f= *_i32(a,uint32(e-8))
if f==0{goto g
}
z= *_i32(a,uint32(f)+8)
if uint32(z)<=1{goto h
}
d= *_i32(a,uint32(f))
D= *_i32(a,uint32(d)+60)
E=m.T0[D].(func(*base.Module,int32)int32)(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if uint64(base.I64_extend_i32_u(E))<=uint64(k){goto i
}
I= *_i32(a,uint32(b)+48)
J= *_i32(a,uint32(d)+84)
j=m.T0[J].(func(*base.Module,int32,int32)int32)(m,d,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if j==0{goto j
}
Fn11549(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn4956(m,l1,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
d:g=l0+16
goto e
a:return
f:t=int32(*_u8(a,uint32(l0)+24))
if t==8{goto k
}
h=2
l:Fn11511(m,h,9434711,0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
k:h=1
goto l
g:w= *_i32(a,uint32(e)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b))=x
Fn13876(m,0,9048228,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
h:A= *_i32(a,uint32(e)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+16)=B
Fn13876(m,0,9022407,c+-48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
i:G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto m
}
i=2
n:Fn11511(m,i,8508940,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
m:i=1
goto n
j: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4974(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,n,o,f,p,q,r,c,d,s,t,u,v,w int32
var x,y,z,g,A,B,C,h,D,E,F,i,G,H,j int32
var e int64
k=m.G0
b=k-80
m.G0=b
l= *_i32(a,uint32(l0)+28)
n=int32(*_u8(a,uint32(l0)+24))
o= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(b)+68)=o
*_i32(a,uint32(b)+64)=b+76
if n==8{goto c
}
f=0
d:p=Fn11539(m,l,f,9242667,b- -64)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
r= *_i32(a,uint32(b)+76)
c= *_i32(a,uint32(r))
d= *_i32(a,uint32(c-8))
if d==0{goto e
}
v= *_i32(a,uint32(d)+8)
if uint32(v)<=1{goto f
}
z= *_i32(a,uint32(d))
g= *_i32(a,uint32(z))
if g==0{goto g
}
h= *_i32(a,uint32(g))
D= *_i32(a,uint32(h)+864)
E= *_i32(a,uint32(D)+120)
e=m.T0[E].(func(*base.Module,int32)int64)(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if uint64(e)<=9223372036854775806{goto h
}
*_i64(a,uint32(b)+48)=e
i=Fn13852(m,0,8442292,b+48)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l1))=i
H= *_i32(a,uint32(i)+4)
if H&64!=0{goto i
}
j=262
j: *_i32(a,uint32(l1)+8)=j
b:m.G0=b+80
return
c:f=l0+16
goto d
a:return
e:s= *_i32(a,uint32(c)+16)
t= *_i32(a,uint32(s)+4)
*_i32(a,uint32(b))=t
Fn13876(m,0,9048228,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
f:w= *_i32(a,uint32(c)+16)
x= *_i32(a,uint32(w)+4)
*_i32(a,uint32(b)+16)=x
Fn13876(m,0,9022407,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
g:A= *_i32(a,uint32(c)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b)+32)=B
Fn13876(m,0,9022407,b+32)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
goto b
i:j=6
goto j
}
func Fn4979(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,o,b,p,q,r,f,s,t,u,d,e,v,w,x int32
var y,z,A,B,c,g,C,D,E,F,G,h,H,I,J,K int32
var i,L,N,O,P,j,Q,R,S,T,k,U,V,W,X,Y int32
l=m.G0
n=m.G4
if l-n<65536{goto d
}
o=m.G0
b=o-48
m.G0=b
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(l0)+24))
r= *(*int32)(unsafe.Add(a,_consts[16]))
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
D= *_i32(a,uint32(C)+28)
E=m.T0[D].(func(*base.Module,int32)int32)(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto i
}
*_i32(a,uint32(l1)+8)=3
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
i:G=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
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
}
func Fn5044(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,L,c,N,O,P,Q,l,s,R,S,d,f,n,t,u int32
var v,w,g,e,T,x,U,o,p,y,z,A,h,B,i,C int32
var V,j,q,W,X,Y,Z,aa,ab,ac,ad,ae,af,D,E,F int32
var G,H,ag,I,J,ah,ai,aj,K,b,ak,k int32
r=0
L=m.G0
c=L-48
m.G0=c
N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+24)
P=Fn11470(m,O+1,4)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
*_i32(a,uint32(l1))=P
l= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l)+20)
if s!=0{goto f
}
g:k=0
c:m.G0=c+48
return k
b:return 0
e:G=int32(*_u8(a,uint32(d)+8))
if G==10{goto h
}
I=d
J=G
i:switch J&255-2{case 0:goto j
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
default:K=8793884
}
y:b=K
a: *_i32(a,uint32(c)+32)=b
Fn11510(m,v,8756147,c+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
k= -1
goto c
f:R= *_i32(a,uint32(l)+8)
S= *_i32(a,uint32(l)+16)
d=S
f=r
n=r
t=s
z:u=int32(*_u8(a,uint32(d+8)))
if u!=0{goto A
}
D=f
E=n
B:F=t-1
if F!=0{d=d+(32-R<<2&16)
f=D
n=E
t=F
goto z
}
goto g
A:v=n+1
if u!=8{goto e
}
w= *_i32(a,uint32(d))
g= *_i32(a,uint32(w)+16)
e= *(*int32)(unsafe.Add(a,_consts[15]))
if g!=e{goto C
}
j=w
D:q= *_i32(a,uint32(j-8))
if q==0{goto E
}
Z= *_i32(a,uint32(q)+8)
if uint32(Z)<=1{goto F
}
ad= *_i32(a,uint32(l1))
ae= *_i32(a,uint32(q))
af= *_i32(a,uint32(ae))
*_i32(a,uint32(ad+f<<2))=af
D=f+1
E=v
goto B
C:T=int32(*_u8(a,uint32(e)+16))
if T&1!=0{goto G
}
A=g
H:h= *_i32(a,uint32(A)+8)
B=base.B2i32(h==e)
if h==e{i=B
goto d
}
if h!=0{A=h
goto H
}
i=B
d:C=i
I:if C==0{goto e
}
V= *_i32(a,uint32(d))
j=V
goto D
G:x= *_i32(a,uint32(g)+312)
if x==0{goto J
}
U= *_i32(a,uint32(g)+328)
o=U
p=x-1
K:y= *_i32(a,uint32(o))
z=base.B2i32(y==e)
if y==e{i=z
goto d
}
if p!=0{o=o+4
p=p-1
goto K
}
i=z
goto d
J:C=0
goto I
E:W= *_i32(a,uint32(j)+16)
X= *_i32(a,uint32(W)+4)
*_i32(a,uint32(c))=X
Fn13876(m,0,9048228,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
k= -1
goto c
F:aa= *_i32(a,uint32(j)+16)
ab= *_i32(a,uint32(aa)+4)
*_i32(a,uint32(c)+16)=ab
Fn13876(m,0,9022407,c+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
k= -1
goto c
w:K=8787396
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
p:ah= *_i32(a,uint32(I))
ai= *_i32(a,uint32(ah)+16)
aj= *_i32(a,uint32(ai)+4)
b=aj+20
goto a
h:H= *_i32(a,uint32(d))
ag=int32(*_u8(a,uint32(H)+16))
I=H+8
J=ag
goto i
}
func Fn5173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,u,v,i,b,w,e,j,k,g,f,x,y,l,n,o int32
var h,c,z,p,d,q,A,B,C,D,E,r,F,s,G int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
i= *_i32(a,uint32(l0)+8)
if i&8!=0{goto e
}
b= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l1)+320)
if uint32(b)<=uint32(w){goto a
}
e= *_i32(a,uint32(l1)+316)
if i&4!=0{goto f
}
n=b-e
*_i32(a,uint32(l0)+16)=n
o= *_i32(a,uint32(l0)+20)
if o==0{goto a
}
if b!=e{goto g
}
h=0
h:c=h
i:z=int32(*_u8(a,uint32(c+8)))
if z!=0{goto j
}
k:s=c+32
if uint32(s)<uint32(h+o<<5){c=s
goto i
}
a:G=m.G0
m.G0=G+32
return
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(l0)+16)=0
goto a
f:j=b-e
*_i32(a,uint32(l0)+16)=j
k= *_i32(a,uint32(l0)+20)
if k==0{goto a
}
if b!=e{goto l
}
g=0
m:f=g
n:x=int32(*_u8(a,uint32(f+8)))
if x!=0{goto o
}
p:l=f+16
if uint32(l)<uint32(g+k<<4){f=l
goto n
}
goto a
l:g=l3+j
goto m
o:m.T0[l4].(func(*base.Module,int32,int32,int32,int32))(m,f,l1,l2,l3)
a=m.M
y=m.ExcPending
if y==0{goto p
}
b:return
g:h=l3+n
goto h
j:p=c+24
d= *_i32(a,uint32(p))
if d!=0{goto q
}
r:m.T0[l4].(func(*base.Module,int32,int32,int32,int32))(m,c,l1,l2,l3)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto k
q:q= *(*int32)(unsafe.Add(a,_consts[18]))
A= *_i32(a,uint32(q)+152)
if uint32(d)<uint32(A){goto c
}
B= *_i32(a,uint32(q)+156)
if uint32(B)<=uint32(d){goto c
}
C=Fn5171(m,d,l2)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
r=C
s: *_i32(a,uint32(p))=r
goto r
c:E= *_i32(a,uint32(l1)+316)
r=d-E
goto s
}
func Fn5244(m*base.Module,l0 int32)int32{a:=m.M
var w,b,x,y,z,f,e,o,g,p,q,h,c,A,r,s int32
var B,d,C,D,i,j,t,E,F,k,u,G,l,n,v,H int32
var I int32
w=m.G0
b=w-16
m.G0=b
Fn5225(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn5201(m,l0,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=(y+7)& -8
e= *(*int32)(unsafe.Add(a,_consts[19]))
o= *_i32(a,uint32(e)+4)
g= *_i32(a,uint32(e))
if uint32(f)<=uint32(o-g){goto c
}
p=f+16
q=o-e
if uint32(q)<uint32(p){goto d
}
h=q
e:c=Fn11462(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(c)+8)=e
*(*int32)(unsafe.Add(a,_consts[19]))=c
*_i32(a,uint32(c)+4)=c+h
r=c+16
*_i32(a,uint32(c))=r+f
s=r
f: *(*int32)(unsafe.Add(a,_consts[20]))=s
Fn13316(m,27990280)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d=Fn5216(m,l0,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn13313(m,27990280)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
j= *_i32(a,uint32(d))
if j==i{k=i
goto b
}
t=j+20
E=Fn38006(m,t,8683154)
a=m.M
if E==0{k=i
goto b
}
F=Fn38006(m,t,9439340)
a=m.M
k=base.B2i32(F==0)
b: *_u8(a,uint32(d)+297)=uint8(k)
u= *_i32(a,uint32(d)+316)
G= *_i32(a,uint32(d)+320)
l=u+G
n= *(*int32)(unsafe.Add(a,_consts[20]))
if l!=n{goto g
}
h:Fn5169(m,d,0)
a=m.M
I=m.ExcPending
if I==0{m.G0=b+16
return d
}
a:return 0
c: *_i32(a,uint32(e))=g+f
s=g
goto f
d:h=p
goto e
g: *_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=j+20
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+12)=n
if uint32(l)<uint32(n){goto i
}
v=2
j:Fn5134(m,v,9723131,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto h
i:v=1
goto j
}
func Fn5396(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,s,b,t,h,u,e,v,i,w,x,c,j,k,y,z int32
var A,d,l,B,C,D,f,E,F,n,G,H,I,J,K,L int32
var o,p,q,r,N int32
var O,P int64
g=0
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=2{goto e
}
e=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==4{goto f
}
i=1
w=Fn11526(m,e,b+8,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{o=e
p=i
q=9
goto c
}
g:c= *_i32(a,uint32(l0)+16)
j=c-32
k= *_i32(a,uint32(j))
if k==0{goto h
}
d=c-96
l= *_i32(a,uint32(d))
B= *_i32(a,uint32(l)+24)
if B==0{goto i
}
D=int32(*_u8(a,uint32(l0)+72))
f=c-88
E=int32(*(*uint16)(unsafe.Add(a,_consts[21])))
*_u16(a,uint32(f)+4)=uint16(E)
F= *(*int32)(unsafe.Add(a,_consts[22]))
*_i32(a,uint32(f))=F
P= *_i64(a,uint32(b)+8)
if D!=1{goto j
}
n=0
k:G= *_i32(a,uint32(l)+24)
H=m.T0[G].(func(*base.Module,int32,int64,int32)int32)(m,d,P,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto l
}
J=Fn37990(m,f,9432357)
a=m.M
if J!=0{goto m
}
d: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+16
return
c:r=0
Fn11503(m,q,p,r,r,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
e:h=2
Fn11502(m,h,h)
a=m.M
u=m.ExcPending
if u==0{o=g
p=g
q=1
goto c
}
a:return
f:O= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=O
goto g
h:y= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b))=z+20
Fn13876(m,0,9022203,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
i:Fn5342(m,k,d,9424061,8584480)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
j:n=l0- -64
goto k
l: *_i32(a,uint32(l1)+8)=3
goto b
m:K= *_i32(a,uint32(j))
Fn5343(m,K,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
goto d
}
func Fn5508(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,t,u,v,w,d,h,x,i,y,j,z,k,A int32
var l,B,n,C,o,D,c,p,E,q,F,g,G,H,I,J int32
var K,L,N,r,O,s,P,Q int32
e=0
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+68)
if f==e{d=e
goto c
}
t= *(*int32)(unsafe.Add(a,_consts[23]))
u= *_i32(a,uint32(f)+8)
v=int32(*_u8(a,uint32(t+u<<2)))
if v&1!=0{d=e
goto c
}
w=int32(*_u8(a,uint32(f)+5))
d=base.B2i32(w&2==0)
c:if d!=0{goto e
}
h=1
f:Fn5509(m,b,h)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{goto d
}
i= *_i32(a,uint32(b))
y= *_i32(a,uint32(i)+64)
if y!=b{goto d
}
*_i32(a,uint32(i)+64)=0
d:j= *_i32(a,uint32(b)+16)
if j!=0{goto g
}
h:k= *_i32(a,uint32(b)+28)
if k!=0{goto i
}
j:l= *_i32(a,uint32(b)+24)
if l!=0{goto k
}
l:n= *_i32(a,uint32(b)+32)
if n!=0{goto m
}
n:o= *_i32(a,uint32(b)+36)
if o!=0{goto o
}
p:c= *_i32(a,uint32(b)+20)
if c!=0{goto q
}
r:g= *_i32(a,uint32(b)+12)
if g!=0{goto s
}
t:s= *_i32(a,uint32(b)+8)
if s!=0{goto u
}
v:Fn11415(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
return 1
e:h=7
goto f
a:return 0
g:Fn11415(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+16)=0
goto h
i:Fn11415(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+28)=0
goto j
k:Fn11415(m,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+24)=0
goto l
m:Fn11415(m,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+32)=0
goto n
o:Fn11415(m,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(b)+36)=0
goto p
q:p= *_i32(a,uint32(c)+4)
if p&64!=0{goto b
}
E= *_i32(a,uint32(c))
q=E-1
*_i32(a,uint32(c))=q
if q!=0{goto b
}
if p&128!=0{goto w
}
Fn11415(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b: *_i32(a,uint32(b)+20)=0
goto r
w:Fn38023(m,c)
a=m.M
goto b
s:G=int32(*_u8(a,uint32(b)+57))
if d&G==1{goto x
}
r=g
y:Fn11415(m,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+12)=0
goto t
x:H= *_i32(a,uint32(b))
I= *_i32(a,uint32(H))
J=Fn36657(m,I,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn36628(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+12)
r=N
goto y
u:Fn11415(m,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+8)=0
goto v
}
func Fn5597(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,E,d,F,e,o,i,b,f,G,p,H,j,k,q,r int32
var s,g,t,h,u,I,l,v,w,J,K,x,y,L,N,O int32
var z,A,P,Q,c,R,S,T,U,B,V,W,C,D,X int32
n= *_i32(a,uint32(l0)+28)
if 2<=uint32(n){goto f
}
if n==0{goto c
}
e=l0+48
o=int32(*_u8(a,uint32(l0)+56))
if o==8{goto g
}
x=o
h:if x&255==1{goto c
}
y= *(*int32)(unsafe.Add(a,_consts[24]))
if y==0{goto i
}
N= *_i32(a,uint32(y)+4)
Fn11503(m,4,1,N+20,0,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
f:Fn11502(m,0,1)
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
j:D=0
Fn13876(m,D,8505735,D)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return
d:R=Fn36649(m,c,9359380)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn36628(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if c==0{goto k
}
U= *_i32(a,uint32(c)+256)
B=U
l:if B==0{goto m
}
Fn36614(m,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c==0{goto n
}
W= *_i32(a,uint32(c)+256)
C=W
o:if C==0{goto p
}
*_i32(a,uint32(l1)+8)=2
return
c:z= *(*int32)(unsafe.Add(a,_consts[25]))
A=0
Fn10898(m,A,8192,9042920,A)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if z==0{goto j
}
Q= *_i32(a,uint32(z-16))
c=Q
goto d
g:i= *_i32(a,uint32(e))
b= *(*int32)(unsafe.Add(a,_consts[24]))
if b==0{l=i
goto e
}
f= *_i32(a,uint32(i)+16)
if f==b{l=i
goto e
}
G=int32(*_u8(a,uint32(b)+16))
if G&1!=0{goto q
}
s=f
r:g= *_i32(a,uint32(s)+8)
t=base.B2i32(g==b)
if g==b{h=t
goto b
}
if g!=0{s=g
goto r
}
h=t
b:u=h
s:if u==0{goto t
}
I= *_i32(a,uint32(e))
l=I
e:v= *_i32(a,uint32(l-16))
if v!=0{c=v
goto d
}
w=0
Fn13876(m,w,9048978,w)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return
t:K=int32(*_u8(a,uint32(l0)+56))
x=K
goto h
q:p= *_i32(a,uint32(f)+312)
if p==0{goto u
}
H= *_i32(a,uint32(f)+328)
j=H
k=p-1
v:q= *_i32(a,uint32(j))
r=base.B2i32(q==b)
if q==b{h=r
goto b
}
if k!=0{j=j+4
k=k-1
goto v
}
h=r
goto b
u:u=0
goto s
i:Fn11503(m,9,1,0,19,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return
k:B=1
goto l
m: *_i32(a,uint32(l1)+8)=3
return
n:C=1
goto o
p: *_i32(a,uint32(l1)+8)=3
return
}
func Fn5786(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,b,aj,ak,al,G,am,an,q,H,ao,ap,aq,I,c,r int32
var ar,J,s,K,g,h,L,as,at,N,t,O,u,i,au,av int32
var j,v,P,aw,Q,R,w,ax,ay,S,f,k,e,az,T,aA int32
var x,y,U,V,W,l,X,n,Y,aB,Z,d,z,aC,aa,A int32
var ab,o,p,ac,aD,aE,ad,B,ae,C,D,af int32
var ag,aF,aG,E,aH,ah,aI,aJ,F,aK int64
_,_,_=ap,aF,aI
ai=m.G0
b=ai-16
m.G0=b
aj= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
ak=Fn11538(m,aj,9240643,b)
a=m.M
al=m.ExcPending
if al!=0{goto f
}
if ak== -1{goto a
}
G= *_i32(a,uint32(l0)+16)
am= *_i32(a,uint32(G)+20)
an= *_i32(a,uint32(am))
q=G-an
H= *_i32(a,uint32(q))
if H==0{goto l
}
I=H+40
c= *_i32(a,uint32(b)+12)
ag= *_i64(a,uint32(c)+8)
if ag==0{goto m
}
E=ag
n:r= *_i32(a,uint32(I)+16)
ar= *_i32(a,uint32(I)+12)
J= *_i32(a,uint32(r+(ar|base.I32_wrap_i64(E))<<2))
if J== -1{goto o
}
s=J+r
K= *_i32(a,uint32(s)+24)
if K==c{u=s
goto g
}
g=s
h=K
p:aH= *_i64(a,uint32(g)+16)
if aH!=E{goto c
}
if h==0{goto c
}
L= *_i32(a,uint32(h)+16)
as= *_i32(a,uint32(c)+16)
if L!=as{goto c
}
at=Fn37983(m,h+20,c+20,L)
a=m.M
if at==0{u=g
goto g
}
c:N= *_i32(a,uint32(g)+12)
if N== -1{goto q
}
t=N+r
O= *_i32(a,uint32(t)+24)
if O!=c{g=t
h=O
goto p
}
u=t
g:i=u
h:if i!=0{goto r
}
k= *_i32(a,uint32(q)+36)
e= *(*int32)(unsafe.Add(a,_consts[26]))
if k==e{goto i
}
az=int32(*_u8(a,uint32(e)+16))
if az&1!=0{goto s
}
W=k
t:l= *_i32(a,uint32(W)+8)
X=base.B2i32(l==e)
if l==e{n=X
goto d
}
if l!=0{W=l
goto t
}
n=X
d:Y=n
u:if Y!=0{goto i
}
*_i32(a,uint32(l1)+8)=2
a:m.G0=b+16
return
f:return
l:ao= *(*int32)(unsafe.Add(a,_consts[27]))
ap=Fn11991(m,ao,0,8520894,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto f
}
goto a
m:aF=Fn13772(m,c)
a=m.M
aG= *_i64(a,uint32(c)+8)
E=aG
goto n
o:i=0
goto h
q:i=0
goto h
r:au= *_i32(a,uint32(i))
av=int32(*_u8(a,uint32(au)+122))
if av&4!=0{goto v
}
j=3
v= *_i32(a,uint32(b)+12)
P= *_i32(a,uint32(v)+16)
if P==0{f=j
goto b
}
aw=int32(*_u8(a,uint32(v)+20))
Q=base.B2i32(aw==47)
R=P-Q
if uint32(R)<5{f=j
goto b
}
w=v+20+Q
ax= *_i32(a,uint32(w))
ay=int32(*_u8(a,uint32(w+4)))
if ax^1634234414|(ay^114)!=0{f=j
goto b
}
if R!=5{goto w
}
x:f=2
b: *_i32(a,uint32(l1)+8)=f
goto a
v: *_i32(a,uint32(l1)+8)=2
goto a
w:S=int32(*_u8(a,uint32(w)+5))
if base.B2i32(S==47)|base.B2i32(S==92)==0{f=j
goto b
}
goto x
i:aB= *_i32(a,uint32(q))
Z=aB+96
d= *_i32(a,uint32(b)+12)
ah= *_i64(a,uint32(d)+8)
if ah==0{goto y
}
F=ah
z:z= *_i32(a,uint32(Z)+16)
aC= *_i32(a,uint32(Z)+12)
aa= *_i32(a,uint32(z+(aC|base.I32_wrap_i64(F))<<2))
if aa== -1{goto A
}
A=aa+z
ab= *_i32(a,uint32(A)+24)
if ab==d{C=A
goto j
}
o=A
p=ab
B:aK= *_i64(a,uint32(o)+16)
if aK!=F{goto e
}
if p==0{goto e
}
ac= *_i32(a,uint32(p)+16)
aD= *_i32(a,uint32(d)+16)
if ac!=aD{goto e
}
aE=Fn37983(m,p+20,d+20,ac)
a=m.M
if aE==0{C=o
goto j
}
e:ad= *_i32(a,uint32(o)+12)
if ad== -1{goto C
}
B=ad+z
ae= *_i32(a,uint32(B)+24)
if ae!=d{o=B
p=ae
goto B
}
C=B
j:D=C
k:if D!=0{goto D
}
af=2
E: *_i32(a,uint32(l1)+8)=af
goto a
s:T= *_i32(a,uint32(k)+312)
if T==0{goto F
}
aA= *_i32(a,uint32(k)+328)
x=aA
y=T-1
G:U= *_i32(a,uint32(x))
V=base.B2i32(U==e)
if U==e{n=V
goto d
}
if y!=0{x=x+4
y=y-1
goto G
}
n=V
goto d
F:Y=0
goto u
y:aI=Fn13772(m,d)
a=m.M
aJ= *_i64(a,uint32(d)+8)
F=aJ
goto z
A:D=0
goto k
C:D=0
goto k
D:af=3
goto E
}
func Fn6021(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,p,q,b,r,s,t,u,v,w,x,y,z,d,A,B int32
var f,e,C,h,c,i int32
var D,E,F,G,j,g,k,l,n int64
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-192
m.G0=b
r=int32(*_u8(a,uint32(l0)))
if r==0{goto e
}
f:if l2!=0{goto g
}
h:m.G0=b+192
return
d:base.Wasm_trap_unreachable()
for{}
e:s=0
*_u8(a,uint32(b)+139)=uint8(s)
i:t=int32(*_u8(a,uint32(b)+139))
if t!=0{goto c
}
u=Fn5950(m,b+160,32,b,128)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u== -1{goto c
}
D= *_i64(a,uint32(b)+184)
g=D
j:k= *_i64(a,uint32(b)+176)
l= *_i64(a,uint32(b)+168)
n= *_i64(a,uint32(b)+160)
if n!=0{goto b
}
if l!=0{goto b
}
if k!=0{goto b
}
if g==0{goto i
}
b:d=l0+8
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=k
*_i64(a,uint32(d)+8)=l
*_i64(a,uint32(d))=n
A=1
*_u8(a,uint32(l0))=uint8(A)
goto f
c:E=Fn5991(m,b+139)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i64(a,uint32(b)+160)=E
F=Fn5991(m,b+139)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i64(a,uint32(b)+168)=F
G=Fn5991(m,b+139)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(b)+176)=G
j=Fn5991(m,b+139)
a=m.M
z=m.ExcPending
if z==0{*_i64(a,uint32(b)+184)=j
g=j
goto j
}
a:return
g:B= *(*int32)(unsafe.Add(a,_consts[28]))
f=l1
e=l2
k:m.T0[B].(func(*base.Module,int32,int32))(m,b,l0+8)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h=8
if uint32(h)<=uint32(e){goto l
}
c=e
m:if c!=0{goto n
}
o:i=e-c
if i!=0{f=c+f
e=i
goto k
}
goto h
l:c=h
goto m
n:base.MemoryCopy(m,f,b,c)
goto o
}
func Fn6053(m*base.Module,l0 int32){a:=m.M
var g,b,h,i,j,k,l,n,o,p,e,q,d,r,s,c int32
var t,u,f,v,w,x int32
_=o
g=m.G0
b=g-96
m.G0=b
*_i64(a,uint32(b)+88)=0
Fn9005(m)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(b)+84)=9066992
*_i32(a,uint32(b)+80)=8467288
Fn9006(m,2,b+80)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(b)+68)=9433041
*_i32(a,uint32(b)+64)=8743225
Fn9007(m,2,b- -64)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(b)+52)=9433393
*_i32(a,uint32(b)+48)=8743371
Fn9007(m,2,b+48)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(b)+36)=9582699
*_i32(a,uint32(b)+32)=8745206
Fn9007(m,2,b+32)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(b)+20)=8811204
*_i32(a,uint32(b)+16)=8551461
Fn9007(m,2,b+16)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn13743(m,b+88,4,0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e= *_i32(a,uint32(b)+88)
q= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e+q)+20)=1685353338
d= *_i32(a,uint32(b)+88)
r=0
*_u8(a,uint32(d)+24)=uint8(r)
*_i32(a,uint32(d)+16)=4
*_i32(a,uint32(b))=8739359
*_i32(a,uint32(b)+4)=d+20
Fn9007(m,2,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c= *_i32(a,uint32(b)+88)
if c!=0{goto c
}
d: *_i32(a,uint32(b)+92)=0
Fn9008(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
Fn11006(m,l0)
a=m.M
x=m.ExcPending
if x==0{m.G0=b+96
return
}
a:return
c:t=int32(*_u8(a,uint32(c)+4))
if t&64!=0{goto b
}
u= *_i32(a,uint32(c))
f=u-1
*_i32(a,uint32(c))=f
if f!=0{goto b
}
Fn11415(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b: *_i32(a,uint32(b)+88)=0
goto d
}
func Fn6474(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,b,j,k,l,n,o,c,d,p,g,q,r,s,t,u int32
var v,w,e,x,f,y,h,z,A int32
var B int64
_=v
i=m.G0
b=i-32
m.G0=b
j= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+28
k=Fn11538(m,j,8635180,b)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if k== -1{goto c
}
n= *_i32(a,uint32(l2)+112)
if n==0{goto d
}
r= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(b)+24)
t=Fn6593(m,l2,r,s,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto e
}
e= *_i32(a,uint32(b)+8)
x=int32(*_u8(a,uint32(b)+16))
if x!=10{goto f
}
f= *_i32(a,uint32(e)+8)
y= *_i32(a,uint32(e)+12)
h= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=h
*_i32(a,uint32(l1)+4)=y
*_i32(a,uint32(l1))=f
if h&65280!=0{goto g
}
h:Fn13803(m,b+8)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+32
return
a:return
c: *_i32(a,uint32(l1)+8)=2
goto b
d:o= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(b)+24)
d=Fn11462(m,(c+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
if c!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
q=0
*_u8(a,uint32(c+g))=uint8(q)
goto b
i:base.MemoryCopy(m,g,o,c)
goto j
e:v=Fn11970(m,l3,8646259,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:B= *_i64(a,uint32(b)+12)
*_i64(a,uint32(l1)+4)=B
*_i32(a,uint32(l1))=e
goto b
g:z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=z+1
goto h
}
func Fn6556(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,b,o,p,c,d,i,q,j,r,e,s,k,t,u,f int32
var g,v,l,w,h int32
n=m.G0
b=n-4112
m.G0=b
o=Fn6487(m,l0,b+16,4096,b+12)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if 0<=o{goto d
}
e:m.G0=b+4112
return
a:return
d:if l1==45{goto f
}
if l2==0{h=3
goto c
}
f= *_i32(a,uint32(b)+12)
g=Fn11462(m,(f+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
l=g+20
if f!=0{goto g
}
h: *_i32(a,uint32(l3))=g
w=0
*_u8(a,uint32(f+l))=uint8(w)
h=262
c: *_i32(a,uint32(l3)+8)=h
goto e
f:c= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(l0)+176)
if d!=0{goto i
}
j:if 0<c{goto k
}
l:Fn6512(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=2
goto c
i:i= *_i32(a,uint32(d)+4)
if i&64!=0{goto b
}
q= *_i32(a,uint32(d))
j=q-1
*_i32(a,uint32(d))=j
if j!=0{goto b
}
if i&128!=0{goto m
}
Fn11415(m,d)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b: *_i32(a,uint32(l0)+176)=0
goto j
m:Fn38023(m,d)
a=m.M
goto b
k:e=Fn11462(m,(c+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
k=e+20
if c!=0{goto n
}
o: *_i32(a,uint32(l0)+176)=e
t=0
*_u8(a,uint32(c+k))=uint8(t)
goto l
n:base.MemoryCopy(m,k,b+16,c)
goto o
g:base.MemoryCopy(m,l,b+16,f)
goto h
}
func Fn6578(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,c,f,l,n,o,b,p,q,i,r,d,s,e,t,g int32
var u,j,v,w,x,y,z,A,h int32
var B int64
_=z
k=m.G0
c=k-32
m.G0=c
f=Fn6501(m,l2,c+12)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if f==0{goto d
}
b= *_i32(a,uint32(c)+12)
if b!=0{goto e
}
j=2
f: *_i32(a,uint32(c)+24)=j
g:Fn11415(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=int32(*_u16(a,uint32(l2)+148))
if w==0{goto h
}
y= *_i32(a,uint32(l3))
z=Fn13302(m,y,c+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i:h=0
c:m.G0=c+32
return h
a:return 0
d:n=int32(*_u16(a,uint32(l2)+148))
if n==0{goto j
}
Fn11567(m,l3,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
h= -1
goto c
j: *_i32(a,uint32(l1)+8)=2
h= -1
goto c
e:if l4== -559038242{goto k
}
e=Fn11462(m,(b+28)&-8)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(e)+16)=b
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
if b==0{g=e
goto b
}
base.MemoryCopy(m,e+20,f,b)
g=e
b: *_i32(a,uint32(c)+16)=g
u=0
*_u8(a,uint32(b+g)+20)=uint8(u)
j=262
goto f
k:p=Fn3655(m,c+16,f,b,1,512)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!= -1{goto g
}
i=0
Fn10898(m,i,2,8584657,i)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
d=Fn11462(m,(b+28)&-8)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(d)+16)=b
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
if b==0{g=d
goto b
}
base.MemoryCopy(m,d+20,f,b)
g=d
goto b
h:x= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+8)=x
B= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l1))=B
goto i
}
func Fn7150(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,h,f,i,t,u,j,v,c,w,x,y,z int32
var A,B,C,D,E,F,g,k,d,l,G,H,n,o,I,e int32
var J,K,p int32
_,_=A,E
q=m.G0
b=q-16
m.G0=b
r= *_i32(a,uint32(l0)+28)
if r!=0{goto c
}
h= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(h-16))
if f==0{goto d
}
c= *_i32(a,uint32(f)+16)
if c==0{goto e
}
C= *_i32(a,uint32(c)+12)
D= *(*int32)(unsafe.Add(a,_consts[31]))
E=Fn11547(m,l1,D)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
g= *_i32(a,uint32(l1))
*_i32(a,uint32(g-8))=1
*_i32(a,uint32(g-16))=c
*_i32(a,uint32(g-12))=C
k= *_i32(a,uint32(l1))
d= *_i32(a,uint32(c)+8)
*_i32(a,uint32(k)+32)=d
l=6
G=int32(*_u8(a,uint32(d)+4))
if G&64!=0{goto f
}
H= *_i32(a,uint32(d))
*_i32(a,uint32(d))=H+1
n=262
g: *_i32(a,uint32(k)+40)=n
o= *_i32(a,uint32(l1))
I= *_i32(a,uint32(c)+12)
e= *_i32(a,uint32(I)+4)
*_i32(a,uint32(o)+48)=e
J=int32(*_u8(a,uint32(e)+4))
if J&64!=0{goto h
}
K= *_i32(a,uint32(e))
*_i32(a,uint32(e))=K+1
p=262
i: *_i32(a,uint32(o)+56)=p
a:m.G0=b+16
return
c:Fn11501(m)
a=m.M
s=m.ExcPending
if s==0{goto a
}
b:return
d:i= *(*int32)(unsafe.Add(a,_consts[29]))
if i!=0{goto j
}
k:j=0
Fn13876(m,j,8521472,j)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
goto a
j:t= *_i32(a,uint32(i)+16)
u= *(*int32)(unsafe.Add(a,_consts[30]))
if t==u{goto a
}
goto k
e:w= *_i32(a,uint32(f)+8)
x= *_i32(a,uint32(h-12))
y= *_i32(a,uint32(x)+4)
*_i32(a,uint32(b))=y
*_i32(a,uint32(b)+4)=w
z= *(*int32)(unsafe.Add(a,_consts[30]))
A=Fn11991(m,z,0,8914531,b)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
goto a
f:n=l
goto g
h:p=l
goto i
}
func Fn7441(m*base.Module,l0 int32)int32{a:=m.M
var q,b,i,j,r,s,t,d,k,e,u,c,v,w,f,x int32
var y,z,A,B,C,D,E,F,G,l,H,g,n,o,I,h int32
var J,p int32
var K int64
_=s
q=m.G0
b=q-208
m.G0=b
i= -1
j=0
d:if i!=1{goto e
}
e=j
f:u=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if u==1{goto g
}
w=1
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(w)
f=0
x=Fn12020(m,f,27997064,b+192,f,f)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto h
}
A=int32(*_u8(a,uint32(b)+200))
if A!=0{goto b
}
*_i32(a,uint32(b)+200)=1
b:B=0
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(B)
i: *(*int32)(unsafe.Add(a,_consts[33]))=e
C=0
*(*uint8)(unsafe.Add(a,_consts[34]))=uint8(C)
D=Fn7440(m,b+192)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn13803(m,b+192)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
p=D
j:m.G0=b+208
return p
e:r=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if r!=1{goto k
}
s=28089328
t= *(*int32)(unsafe.Add(a,_consts[33]))
d=b+16
*(*int32)(unsafe.Add(a,_consts[33]))=d
k=b+12
if k==0{goto l
}
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=k
e=t
goto f
k:p=0
goto j
l:base.Wasm_trap_unreachable()
for{}
a:G=int32(m.ExcTag)
K=int64(m.ExcVals[0])
m.ExcPending=0
if G==0{goto m
}
m.ExcPending=1
n:return 0
g:c=0
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(c)
*_i32(a,uint32(b)+200)=c
Fn10898(m,c,2,8662288,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto i
h:Fn13803(m,b+192)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+200)=0
goto b
m:l=int32(K)
m.G0=b
H= *_i32(a,uint32(l+4))
g= *_i32(a,uint32(l))
n=b+12
o= *_i32(a,uint32(g)+4)
if o==0{goto c
}
if n==0{goto c
}
I= *_i32(a,uint32(g))
if I==n{goto o
}
h=0
p:if h==0{goto q
}
i=h
j=e
goto d
c:base.Wasm_trap_unreachable()
for{}
o:h=o
goto p
q:Fn14365(m,g,H)
a=m.M
J=m.ExcPending
if J!=0{goto n
}
base.Wasm_trap_unreachable()
for{}
}
func Fn7581(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,b,f,p,h,q,r,s,t,u,i,j,v,g,w,k int32
var x,y,z,e,A,B,C,l,D,E,c,F,G,H,I,J int32
var K,L,N,O,P,d,Q,R,n,S int32
_,_=F,O
o=m.G0
b=o-32
m.G0=b
if l0==0{goto b
}
f= *_i32(a,uint32(l0)+20)
if f==0{goto b
}
p=int32(*_u8(a,uint32(f)+8))
if p==0{goto b
}
h=1
*_i32(a,uint32(b)+16)=h
q=Fn12020(m,0,f,b+8,h,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto e
}
f:t=int32(*_u8(a,uint32(b)+16))
if t!=6{goto g
}
i=0
j= *_i32(a,uint32(b)+8)
v= *_i32(a,uint32(j)+16)
g=Fn7684(m,j+20,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if g==0{e=i
goto d
}
k= *_i32(a,uint32(g)+12)
if k==0{e=i
goto d
}
x= *_i32(a,uint32(l3)+32)
y=Fn15415(m,k,x,1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
e=y
d:Fn15366(m,g)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn13803(m,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if e!=0{c=e
goto h
}
b:C= *_i32(a,uint32(l3)+32)
l=0
D=Fn15378(m,C,l,9205761,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=D
h:F=Fn15399(m,l3,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if l2!=1{goto c
}
H= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+24)=0
Fn7537(m,c,I,H,b+24)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+24)
L=Fn7534(m,c,8991167)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn15420(m,c,L,8922776,K+20)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d= *_i32(a,uint32(b)+24)
if d==0{goto c
}
Q=int32(*_u8(a,uint32(d)+4))
if Q&64!=0{goto c
}
R= *_i32(a,uint32(d))
n=R-1
*_i32(a,uint32(d))=n
if n!=0{goto c
}
Fn11415(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:m.G0=b+32
return c
a:return 0
e:Fn13870(m,1,8812090,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto f
g:Fn13803(m,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto b
goto b
}
func Fn7947(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,b,p,q,r,s,t,u,v,w,d,x,h,y,z,A int32
var c,B,C,j,f,k,D,g,e,E,i,F,G,H,l,I int32
var J,n int32
var K,L,N,O,P int64
o=m.G0
b=o-32
m.G0=b
p= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+16
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+24
q=Fn11538(m,p,8549570,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto c
}
u= *_i32(a,uint32(b)+16)
if u!=32{goto d
}
d=Fn11440(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(d)+16)=32
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
h=d+20
y= *_i32(a,uint32(b)+24)
K=int64(*_u32(a,uint32(b)+20))
z= *_i32(a,uint32(b)+28)
A=m.G0
c=A-480
m.G0=c
Fn36887(m,c,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn36909(m,c,y,K)
a=m.M
C=m.G0
j= -64
f=C+j
m.G0=f
Fn36911(m,c,f)
a=m.M
k=c+208
Fn36909(m,k,f,64)
a=m.M
Fn36911(m,k,c+416)
a=m.M
Fn37037(m,f,64)
a=m.M
m.G0=f-j
L= *_i64(a,uint32(c)+440)
*_i64(a,uint32(h)+24)=L
N= *_i64(a,uint32(c)+432)
*_i64(a,uint32(h)+16)=N
O= *_i64(a,uint32(c)+424)
*_i64(a,uint32(h)+8)=O
P= *_i64(a,uint32(c)+416)
*_i64(a,uint32(h))=P
D=m.G0
g=D-16
*_i32(a,uint32(g)+12)=c+416
e=0
e:E= *_i32(a,uint32(g)+12)
i=0
*_u8(a,uint32(E+e))=uint8(i)
F= *_i32(a,uint32(g)+12)
*_u8(a,uint32(F+e+1))=uint8(i)
G= *_i32(a,uint32(g)+12)
*_u8(a,uint32(G+e+2))=uint8(i)
H= *_i32(a,uint32(g)+12)
*_u8(a,uint32(H+e+3))=uint8(i)
l=e+4
if 64!=l{e=l
goto e
}
m.G0=c+480
*_i32(a,uint32(l1))=d
I=0
*_u8(a,uint32(d)+52)=uint8(I)
J= *_i32(a,uint32(d)+4)
if J&64!=0{goto f
}
n=262
g: *_i32(a,uint32(l1)+8)=n
b:m.G0=b+32
return
a:return
c:s= *(*int32)(unsafe.Add(a,_consts[29]))
Fn7880(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto b
d:v= *(*int32)(unsafe.Add(a,_consts[35]))
Fn11514(m,v,2,8838052,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
f:n=6
goto g
}
func Fn7972(m*base.Module,l0 int32,l1 int32){a:=m.M
var bQ,q,bR,bS,bT,bU,bV,bW,bX,bY,u,bZ,V,r,c,g int32
var b0,ap,aq,ae,s,ar,af,as,t,at,ag,au,ah,av,aw,ax int32
var ay,az,ai,aA,aB,aC,aD,aE,aF,aG,aH,aj,ak,aI,aJ,b1 int32
var N,v,b2,W,b3,b4,b5,aK,b6 int32
var b7,b8,b9,ca,cb,cc,cd,ce,w,h,cf,cg,o,al,aL,d int64
var aM,b,x,ch,y,e,z,i,ci,p,cj,A,B,j,ck,cl int64
var C,k,cm,X,D,l,cn,co,O,E,n,aN,aO,f,cp,cq int64
var aP,aQ,aR,aS,aT,aU,cr,cs,P,aV,aW,aX,aY,F,ct,cu int64
var aZ,a0,a1,a2,G,a3,a4,a5,a6,cv,cw,a7,a8,a9,ba,H int64
var I,bb,bc,bd,be,cx,cy,cz,bf,bg,J,bh,bi,bj,bk,bl int64
var bm,K,cA,cB,cC,bn,bo,bp,bq,cD,cE,br,bs,bt,bu,bv int64
var bw,bx,by,bz,bA,bB,bC,bD,bE,bF,am,L,Y,cF,Q,bG int64
var cG,cH,bH,an,cI,Z,cJ,bI,bJ,cK,R,bK,cL,cM,bL,bM int64
var cN,S,cO,bN,cP,bO,cQ,aa,cR,cS,T,cT,cU,cV,ab,cW int64
var cX,ac,cY,cZ,U,c0,c1,c2,ad,c3,c4,bP,ao,c5,c6,c7 int64
var c8,c9,da,db,dc int64
bQ=m.G0
q=bQ-16
m.G0=q
bR= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(q)+4)=q+8
*_i32(a,uint32(q))=q+12
bS=Fn11538(m,bR,8635180,q)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS== -1{goto c
}
bW= *_i32(a,uint32(q)+8)
if bW!=64{goto d
}
u=Fn11440(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
*_i32(a,uint32(u)+16)=32
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
V=u+20
r= *_i32(a,uint32(q)+12)
c=m.G0
g=c+ -64
m.G0=g
b7= *_i64(a,uint32(r)+56)
*_i64(a,uint32(g)+56)=b7
b8= *_i64(a,uint32(r)+48)
*_i64(a,uint32(g)+48)=b8
b9= *_i64(a,uint32(r)+40)
*_i64(a,uint32(g)+40)=b9
ca= *_i64(a,uint32(r)+32)
*_i64(a,uint32(g)+32)=ca
cb= *_i64(a,uint32(r)+24)
*_i64(a,uint32(g)+24)=cb
cc= *_i64(a,uint32(r)+16)
*_i64(a,uint32(g)+16)=cc
cd= *_i64(a,uint32(r)+8)
*_i64(a,uint32(g)+8)=cd
ce= *_i64(a,uint32(r))
*_i64(a,uint32(g))=ce
b0= *_i32(a,uint32(c+-4))
w=base.I64_extend_i32_u(int32(uint32(b0)>>3))
h= -683901
cf=int64(*_u16(a,uint32(c+-22)))
ap=c+ -20
cg=int64(*_u8(a,uint32(ap)))
o=16
al=2031616
aL=w*h+(cf|cg<<(uint(o)%64)&al)
d= -1048576
aM=aL-d
b=21
aq= *_i32(a,uint32(ap))
ae=5
s=2097151
x=aM>>(uint(b)%64)+base.I64_extend_i32_u(int32(uint32(aq)>>(uint(ae)%32))&s)
ar=c+ -15
ch=int64(*_u32(a,uint32(ar)))
y=7
e=2097151
z=int64(uint64(ch)>>(uint(y)%64))&e
i= -997805
af=c+ -41
as= *_i32(a,uint32(af))
t=24
at=c+ -37
ci=int64(*_u8(a,uint32(at)))
p=8
ag=c+ -36
cj=int64(*_u8(a,uint32(ag)))
A=2
au= *_i32(a,uint32(c+-12))
ah=4
B=base.I64_extend_i32_u(int32(uint32(au)>>(uint(ah)%32))&s)
j=654183
ck=int64(*_u8(a,uint32(c+-16)))
cl=int64(*_u8(a,uint32(ar)))
C=int64(uint64(base.I64_extend_i32_u(int32(uint32(aq)>>(uint(t)%32)))|ck<<(uint(p)%64)|cl<<(uint(o)%64))>>(uint(A)%64))&e
k=136657
av=c+ -7
cm=int64(*_u32(a,uint32(av)))
X=6
D=int64(uint64(cm)>>(uint(X)%64))&e
l=666643
cn=int64(*_u8(a,uint32(c+-8)))
co=int64(*_u8(a,uint32(av)))
O=1
E=int64(uint64(base.I64_extend_i32_u(int32(uint32(au)>>(uint(t)%32)))|cn<<(uint(p)%64)|co<<(uint(o)%64))>>(uint(O)%64))&e
n=470296
aN=z*i+int64(uint64(base.I64_extend_i32_u(int32(uint32(as)>>(uint(t)%32)))|ci<<(uint(p)%64)|cj<<(uint(o)%64))>>(uint(A)%64))&e+B*j+C*k+D*l+E*n
aO=aN-d
f= -2097152
aw=c+ -43
cp=int64(*_u16(a,uint32(aw)))
cq=int64(*_u8(a,uint32(af)))
aP=z*n+(cp|cq<<(uint(o)%64)&al)+B*l+C*j
aQ=aP-d
aR=base.I64_extend_i32_u(int32(uint32(as)>>(uint(ae)%32))&s)+z*j+B*n+C*i+E*l+int64(uint64(aQ)>>(uint(b)%64))
aS=aR-d
aT=x*h+aN-aO&f+aS>>(uint(b)%64)
aU=aT-d
ax=c+ -28
ay= *_i32(a,uint32(ax))
cr=int64(*_u8(a,uint32(c+-24)))
cs=int64(*_u8(a,uint32(c+-23)))
P=3
az=6
aV=base.I64_extend_i32_u(int32(uint32(ay)>>(uint(az)%32))&s)+w*i+D*k+E*h
aW=aV-d
aX=w*k+int64(uint64(base.I64_extend_i32_u(int32(uint32(ay)>>(uint(t)%32)))|cr<<(uint(p)%64)|cs<<(uint(o)%64))>>(uint(P)%64))+D*h+aW>>(uint(b)%64)
aY=aX-d
F=aL-aM&f+aY>>(uint(b)%64)
ai=c+ -49
aA= *_i32(a,uint32(ai))
aB=c+ -45
ct=int64(*_u8(a,uint32(aB)))
aC=c+ -44
cu=int64(*_u8(a,uint32(aC)))
aZ=base.I64_extend_i32_u(int32(uint32(aA)>>(uint(az)%32))&s)+C*l
a0=aZ-d
a1=z*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aA)>>(uint(t)%32)))|ct<<(uint(p)%64)|cu<<(uint(o)%64))>>(uint(P)%64))+C*n+int64(uint64(a0)>>(uint(b)%64))
a2=a1-d
G=aX-aY&f
a3=aP-aQ&17592183947264+int64(uint64(a2)>>(uint(b)%64))+x*i+F*k+G*h
a4=a3-d
a5=aR+x*k-aS&f+F*h+a4>>(uint(b)%64)
a6=a5-d
aD=c+ -33
aE= *_i32(a,uint32(aD))
cv=int64(*_u8(a,uint32(c+-29)))
cw=int64(*_u8(a,uint32(ax)))
a7=base.I64_extend_i32_u(int32(uint32(aE)>>(uint(ah)%32))&s)+z*h+B*k+w*n+D*j+E*i
a8=a7-d
a9=B*h+int64(uint64(base.I64_extend_i32_u(int32(uint32(aE)>>(uint(t)%32)))|cv<<(uint(p)%64)|cw<<(uint(o)%64))>>(uint(O)%64))&e+w*j+D*i+E*k+a8>>(uint(b)%64)
ba=a9-d
H=aV-aW&f+ba>>(uint(b)%64)
I=a9-ba&f
bb=aZ-a0&8796090925056+x*n+F*j+G*i+H*k+I*h
bc=bb-d
bd=a1-a2&9223372036852678656+x*j+F*i+G*k+H*h+bc>>(uint(b)%64)
be=bd-d
aF=c+ -54
aG= *_i32(a,uint32(aF))
aH=c+ -50
cx=int64(*_u8(a,uint32(aH)))
cy=int64(*_u8(a,uint32(ai)))
cz=int64(*_u32(a,uint32(ag)))
bf=z*k+int64(uint64(cz)>>(uint(y)%64))&e+B*i+C*h+w*l+D*n+E*j+aO>>(uint(b)%64)
bg=bf-d
J=a7-a8&f+bg>>(uint(b)%64)
bh=base.I64_extend_i32_u(int32(uint32(aG)>>(uint(ah)%32))&s)+F*l+G*n+H*j+I*i+J*k
bi=bh-d
bj=x*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aG)>>(uint(t)%32)))|cx<<(uint(p)%64)|cy<<(uint(o)%64))>>(uint(O)%64))&e+F*n+G*j+H*i+I*k+J*h+bi>>(uint(b)%64)
bk=bj-d
bl=bf-bg&f+aU>>(uint(b)%64)
bm=bl-d
K=bm>>(uint(b)%64)
aj=c+ -57
cA=int64(*_u32(a,uint32(aj)))
ak=c+ -62
aI= *_i32(a,uint32(ak))
aJ=c+ -58
cB=int64(*_u8(a,uint32(aJ)))
cC=int64(*_u8(a,uint32(aj)))
bn=H*l+int64(uint64(base.I64_extend_i32_u(int32(uint32(aI)>>(uint(t)%32)))|cB<<(uint(p)%64)|cC<<(uint(o)%64))>>(uint(A)%64))&e+I*n+J*j
bo=bn-d
bp=G*l+int64(uint64(cA)>>(uint(y)%64))&e+H*n+I*j+J*i+bo>>(uint(b)%64)
bq=bp-d
cD=int64(*_u16(a,uint32(g)))
cE=int64(*_u8(a,uint32(ak)))
br=J*l+(cD|cE<<(uint(o)%64)&al)
bs=br-d
bt=base.I64_extend_i32_u(int32(uint32(aI)>>(uint(ae)%32))&s)+I*l+J*n+bs>>(uint(b)%64)
bu=bt-d
bv=br-bs&f+K*l
bw=K*n+bt-bu&f+bv>>(uint(b)%64)
bx=K*j+bn-bo&f+bu>>(uint(b)%64)+bw>>(uint(b)%64)
by=bp+K*i-bq&f+bx>>(uint(b)%64)
bz=K*k+bh-bi&f+bq>>(uint(b)%64)+by>>(uint(b)%64)
bA=bj+K*h-bk&f+bz>>(uint(b)%64)
bB=bb-bc&f+bk>>(uint(b)%64)+bA>>(uint(b)%64)
bC=bd-be&f+bB>>(uint(b)%64)
bD=a3-a4&f+be>>(uint(b)%64)+bC>>(uint(b)%64)
bE=a5-a6&f+bD>>(uint(b)%64)
bF=aT-aU&f+a6>>(uint(b)%64)+bE>>(uint(b)%64)
am=bF>>(uint(b)%64)+(bl-bm&f)
L=am>>(uint(b)%64)
Y=L*l+bv&e
*_u8(a,uint32(g))=uint8(Y)
cF=int64(uint64(Y)>>(uint(p)%64))
*_u8(a,uint32(c+-63))=uint8(cF)
Q=L*n+bw&e+Y>>(uint(b)%64)
bG=11
cG=int64(uint64(Q)>>(uint(bG)%64))
*_u8(a,uint32(c+-60))=uint8(cG)
cH=int64(uint64(Q)>>(uint(P)%64))
*_u8(a,uint32(c+-61))=uint8(cH)
bH=31
an=5
cI=int64(uint64(Y)>>(uint(o)%64))&bH|Q<<(uint(an)%64)
*_u8(a,uint32(ak))=uint8(cI)
Z=L*j+bx&e+Q>>(uint(b)%64)
cJ=int64(uint64(Z)>>(uint(X)%64))
*_u8(a,uint32(aJ))=uint8(cJ)
bI=1572864
bJ=19
cK=Z<<(uint(A)%64)|int64(uint64(Q&bI)>>(uint(bJ)%64))
*_u8(a,uint32(c+-59))=uint8(cK)
R=L*i+by&e+Z>>(uint(b)%64)
bK=9
cL=int64(uint64(R)>>(uint(bK)%64))
*_u8(a,uint32(c+-55))=uint8(cL)
cM=int64(uint64(R)>>(uint(O)%64))
*_u8(a,uint32(c+-56))=uint8(cM)
bL=2080768
bM=14
cN=R<<(uint(y)%64)|int64(uint64(Z&bL)>>(uint(bM)%64))
*_u8(a,uint32(aj))=uint8(cN)
S=L*k+bz&e+R>>(uint(b)%64)
cO=int64(uint64(S)>>12)
*_u8(a,uint32(c+-52))=uint8(cO)
bN=4
cP=int64(uint64(S)>>(uint(bN)%64))
*_u8(a,uint32(c+-53))=uint8(cP)
bO=17
cQ=S<<(uint(bN)%64)|int64(uint64(R&1966080)>>(uint(bO)%64))
*_u8(a,uint32(aF))=uint8(cQ)
aa=L*h+bA&e+S>>(uint(b)%64)
cR=int64(uint64(aa)>>(uint(y)%64))
*_u8(a,uint32(aH))=uint8(cR)
cS=aa<<(uint(O)%64)|int64(uint64(S&1048576)>>20)
*_u8(a,uint32(c+-51))=uint8(cS)
T=bB&e+aa>>(uint(b)%64)
cT=int64(uint64(T)>>10)
*_u8(a,uint32(c+-47))=uint8(cT)
cU=int64(uint64(T)>>(uint(A)%64))
*_u8(a,uint32(c+-48))=uint8(cU)
cV=T<<(uint(X)%64)|int64(uint64(aa&2064384)>>15)
*_u8(a,uint32(ai))=uint8(cV)
ab=bC&e+T>>(uint(b)%64)
cW=int64(uint64(ab)>>13)
*_u8(a,uint32(aC))=uint8(cW)
cX=int64(uint64(ab)>>(uint(an)%64))
*_u8(a,uint32(aB))=uint8(cX)
ac=bD&e+ab>>(uint(b)%64)
*_u8(a,uint32(aw))=uint8(ac)
cY=ab<<(uint(P)%64)|int64(uint64(T&1835008)>>18)
*_u8(a,uint32(c+-46))=uint8(cY)
cZ=int64(uint64(ac)>>(uint(p)%64))
*_u8(a,uint32(c+-42))=uint8(cZ)
U=bE&e+ac>>(uint(b)%64)
c0=int64(uint64(U)>>(uint(bG)%64))
*_u8(a,uint32(c+-39))=uint8(c0)
c1=int64(uint64(U)>>(uint(P)%64))
*_u8(a,uint32(c+-40))=uint8(c1)
c2=int64(uint64(ac)>>(uint(o)%64))&bH|U<<(uint(an)%64)
*_u8(a,uint32(af))=uint8(c2)
ad=bF&e+U>>(uint(b)%64)
c3=int64(uint64(ad)>>(uint(X)%64))
*_u8(a,uint32(at))=uint8(c3)
c4=ad<<(uint(A)%64)|int64(uint64(U&bI)>>(uint(bJ)%64))
*_u8(a,uint32(c+-38))=uint8(c4)
bP=ad>>(uint(b)%64)
ao=bP+am&e
c5=int64(uint64(ao)>>(uint(bO)%64))
*_u8(a,uint32(aD))=uint8(c5)
c6=int64(uint64(ao)>>(uint(bK)%64))
*_u8(a,uint32(c+-34))=uint8(c6)
c7=ao<<(uint(y)%64)|int64(uint64(ad&bL)>>(uint(bM)%64))
*_u8(a,uint32(ag))=uint8(c7)
c8=base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bP)+base.I32_wrap_i64(am))>>1))
*_u8(a,uint32(c+-35))=uint8(c8)
c9= *_i64(a,uint32(g)+24)
*_i64(a,uint32(V)+24)=c9
da= *_i64(a,uint32(g)+16)
*_i64(a,uint32(V)+16)=da
db= *_i64(a,uint32(g)+8)
*_i64(a,uint32(V)+8)=db
dc= *_i64(a,uint32(g))
*_i64(a,uint32(V))=dc
b1=m.G0
N=b1-16
*_i32(a,uint32(N)+12)=g
v=0
e:b2= *_i32(a,uint32(N)+12)
W=0
*_u8(a,uint32(b2+v))=uint8(W)
b3= *_i32(a,uint32(N)+12)
*_u8(a,uint32(b3+v+1))=uint8(W)
b4= *_i32(a,uint32(N)+12)
*_u8(a,uint32(b4+v+2))=uint8(W)
b5= *_i32(a,uint32(N)+12)
*_u8(a,uint32(b5+v+3))=uint8(W)
aK=v+4
if 64!=aK{v=aK
goto e
}
m.G0=g- -64
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=u
b6=0
*_u8(a,uint32(u)+52)=uint8(b6)
b:m.G0=q+16
return
a:return
c:bU= *(*int32)(unsafe.Add(a,_consts[29]))
Fn7880(m,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto b
d:bX= *(*int32)(unsafe.Add(a,_consts[35]))
Fn11514(m,bX,1,8839937,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto b
goto b
}
func Fn8029(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,r,H,g,I,s,J,K,i,t,u,L,N,h int32
var O,P,v,Q,R,w,S,c,j,k,x,T,e,y,U,d int32
var z,V,W,X,Y,Z,aa,ab,ac,l,n,ad,ae,af,ag,ah int32
var ai,o,p,A,aj,B,ak,al,am,an,ao,ap,C,D,f,aq int32
var ar,q,E,as int32
var at,au,av int64
F=m.G0
b=F-80
m.G0=b
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=0
if G!=1{goto h
}
s=l0+48
J=Fn11608(m,s,b+32,b+12,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=0{goto i
}
N= *_i32(a,uint32(b)+12)
h= *_i32(a,uint32(N)+8)
O= *_i32(a,uint32(h)+16)
if O!=17{goto e
}
at= *_i64(a,uint32(h)+20)
au= *_i64(a,uint32(h+28))
av=int64(*_u8(a,uint32(h+36)))
if at^8031173096581656691|(au^7809632490194300780)|(av^108)!=0{goto e
}
Fn11603(m,b+12)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
v=0
Fn10898(m,v,8192,9552667,v)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
R= *(*int32)(unsafe.Add(a,_consts[29]))
if R!=0{goto d
}
w= *(*int32)(unsafe.Add(a,_consts[36]))
if w!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=3
d:m.G0=b+80
return
h:r=1
Fn11502(m,r,r)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
I=m.ExcPending
if I==0{goto d
}
b:return
i:i= *_i32(a,uint32(b)+8)
if i!=0{goto l
}
t=9
m:if i!=0{goto n
}
u=12
o:Fn11503(m,t,1,i,u,s)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
goto d
l:t=2
goto m
n:u=0
goto o
e:c=b+12
j=0
k= *(*int32)(unsafe.Add(a,_consts[36]))
if k==j{q=j
goto f
}
x= *_i32(a,uint32(k)+20)
if x!=0{goto p
}
q:f=0
c:if f==0{q=j
goto f
}
aq= *(*int32)(unsafe.Add(a,_consts[36]))
Fn13308(m,aq,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
q=1
f:if q!=0{goto r
}
E=2
s: *_i32(a,uint32(l1)+8)=E
Fn11603(m,b+12)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto d
j:Fn13316(m,w)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto k
p:T= *_i32(a,uint32(k)+16)
e=T
y=x<<5
t:U=int32(*_u8(a,uint32(e+8)))
if U==0{goto a
}
d= *_i32(a,uint32(e))
z= *_i32(a,uint32(d)+16)
if z==0{goto u
}
v:W= *_i32(a,uint32(d)+12)
X= *_i32(a,uint32(c)+12)
if W!=X{goto a
}
Y= *_i32(a,uint32(d)+4)
Z= *_i32(a,uint32(c)+4)
if Y!=Z{goto a
}
aa= *_i32(a,uint32(d)+8)
ab= *_i32(a,uint32(c)+8)
if aa!=ab{goto a
}
ac= *_i32(a,uint32(c)+16)
if z!=ac{goto w
}
f=e
goto c
a:C=32
D=y-C
if D!=0{e=e+C
y=D
goto t
}
goto q
w:ap=Fn11605(m,d,c)
a=m.M
if ap==0{goto a
}
f=e
goto c
x:l= *_i32(a,uint32(c))
n= *_i32(a,uint32(d))
ad=int32(*_u8(a,uint32(n)+6))
if ad&4==0{goto g
}
ae=int32(*_u8(a,uint32(l)+6))
if ae&4==0{goto g
}
af= *_i32(a,uint32(d)+12)
ag= *_i32(a,uint32(c)+12)
if af!=ag{goto a
}
ah= *_i32(a,uint32(d)+4)
ai= *_i32(a,uint32(c)+4)
if ah!=ai{goto a
}
o= *_i32(a,uint32(n)+8)
p= *_i32(a,uint32(l)+8)
if o==p{goto y
}
A= *_i32(a,uint32(o)+16)
aj= *_i32(a,uint32(p)+16)
if A!=aj{goto a
}
B=20
ak=Fn37983(m,o+B,p+B,A)
a=m.M
if ak!=0{goto a
}
f=e
goto c
u:V= *_i32(a,uint32(c)+16)
if V==0{goto x
}
goto v
g:if l!=n{goto a
}
al= *_i32(a,uint32(d)+12)
am= *_i32(a,uint32(c)+12)
if al!=am{goto a
}
an= *_i32(a,uint32(d)+4)
ao= *_i32(a,uint32(c)+4)
if an!=ao{goto a
}
f=e
goto c
y:f=e
goto c
r:E=3
goto s
}
func Fn8115(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,c,r,s,t,u,h,v,f,i,w,d,x,y,j int32
var z,g,A,B,C,D,E,F,G,H,k,I,e,J,K int32
var l,n,L,N,o,p,O,P,Q int64
_,_,_,_=x,A,G,J
q=m.G0
b=q-48
m.G0=b
c= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
s=Fn11538(m,r,8805266,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s== -1{goto b
}
u= *_i32(a,uint32(c-4128))
if u==0{goto c
}
f=c-4120
l= *_i64(a,uint32(f))
n= *_i64(a,uint32(b)+24)
if n<l{goto d
}
o=n
p=l
e:if o<=p{goto b
}
f:j= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(j)+16)
g=0
A=Fn13433(m,j,z,c-4104,9019611,5,b+32,g,g,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn13668(m,b+32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn13803(m,b+32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if C==0{goto g
}
k= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(k)+16)
e=0
J=Fn13433(m,k,I,c-4108,8451282,4,e,e,e,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
P= *_i64(a,uint32(f))
Q= *_i64(a,uint32(b)+24)
if P<Q{goto f
}
b:m.G0=b+48
return
a:return
c:h=0
Fn13876(m,h,9022530,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
d:i= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(i)+16)
d=0
x=Fn13433(m,i,w,c-4112,9006018,6,d,d,d,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
L= *_i64(a,uint32(b)+24)
N= *_i64(a,uint32(f))
o=L
p=N
goto e
g:O= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b))=O
F= *(*int32)(unsafe.Add(a,_consts[37]))
G=Fn11991(m,F,0,8961224,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
goto b
}
func Fn8521(m*base.Module,l0 int32)int64{a:=m.M
var y,z,A,c,B,C,d,i,D,E,j,k,l,F,G,b int32
var n,o,p,H,q,r,I,J,s,K,g,L int32
var t,u,e,v,f,w,x,h int64
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
m.G0=A-32
c=m.G0
B= *(*int32)(unsafe.Add(a,_consts[38]))
if uint32(c)<=uint32(B){goto e
}
d= *_i32(a,uint32(l0)+4)
if d&64==0{goto f
}
k=d
g:u=int64(*_u32(a,uint32(l0)+24))
l= *_i32(a,uint32(l0)+20)
if l!=0{goto h
}
g=k
x=u
i:if g&64==0{goto j
}
k:m.G0=c
h=x
a:L=m.G0
m.G0=L+32
return h
d:base.Wasm_trap_unreachable()
for{}
e:Fn12081(m)
a=m.M
C=m.ExcPending
if C==0{m.G0=c
h= -1
goto a
}
b:return 0
f:if d&32==0{j=d|32
*_i32(a,uint32(l0)+4)=j
k=j
goto g
}
i=0
Fn10898(m,i,2,9037408,i)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[29]))
m.G0=c
if E!=0{goto l
}
t=0
m:h=t
goto a
l:t= -1
goto m
h:F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(l0)+16)
b=G
e=u
n=l
n:o=int32(*_u8(a,uint32(b+8)))
switch o{case 0:f=e
goto c
default:q=o
r=b
case 10:goto o
}
p:if q&255!=7{f=e
goto c
}
I= *_i32(a,uint32(r))
v=Fn8521(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if v<0{goto q
}
f=e+v
c:s=n-1
if s!=0{b=b+(32-F<<2&16)
e=f
n=s
goto n
}
w=f
r:K= *_i32(a,uint32(l0)+4)
g=K
x=w
goto i
q:w= -1
goto r
o:p= *_i32(a,uint32(b))
H=int32(*_u8(a,uint32(p)+16))
q=H
r=p+8
goto p
j: *_i32(a,uint32(l0)+4)=g& -97
goto k
}
func Fn8939(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,e,n,C,o,f,D,E,p,q,F,g,G,r,s int32
var t,u,v,H,c,h,I,w,J,K,x,y,z,i,j,k int32
var l,L,d,N,O int32
var A,P int64
_=N
B=m.G0
b=B-16
m.G0=b
A=0
*_i64(a,uint32(b)+8)=A
*_i64(a,uint32(b))=A
e= *_i32(a,uint32(l0)+28)
if uint32(e-4)<=4294967292{goto f
}
f=l0+48
D=int32(*_u8(a,uint32(l0)+56))
if D==6{goto g
}
p=1
q=Fn11520(m,f,p)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{g=q
goto c
}
x=f
y=p
z=4
h:i=9
j=x
k=z
l=y
d:Fn11503(m,i,l,0,k,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i:m.G0=b+16
return
b: *_i32(a,uint32(b)+4)=G
*_i32(a,uint32(b))=g+20
N=Fn11073(m,d^1,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto i
f:n=1
Fn11502(m,n,3)
a=m.M
C=m.ExcPending
if C==0{o=0
i=n
j=o
k=o
l=0
goto d
}
a:return
c:G= *_i32(a,uint32(g)+16)
r=1
if e==r{d=r
goto b
}
s=int32(*_u8(a,uint32(l0)+72))
if s==3{c=1
goto e
}
t=2
if s!=t{goto j
}
c=0
e:if e!=3{d=c
goto b
}
h=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I==4{goto k
}
w=3
J=Fn11526(m,h,b+8,w)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{d=c
goto b
}
x=h
y=w
z=0
goto h
g:E= *_i32(a,uint32(f))
g=E
goto c
j:u=l0- -64
v=Fn11523(m,u,2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if v!=2{c=base.B2i32(v!=0)
goto e
}
i=9
j=u
k=2
l=t
goto d
k:P= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=P
d=c
goto b
}
func Fn9014(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,h,q,r,i,s,j,c,d,t,e,u,v int32
var f,w,x,y,z,A,B,g,k,l,C,D,E,F,G,H int32
var I int32
_,_,_,_=u,A,D,F
n=m.G0
b=n-192
m.G0=b
if l1!=0{goto f
}
*_i32(a,uint32(b)+4)=9065878
*_i32(a,uint32(b))=l0
Fn9007(m,2,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b:m.G0=b+192
return
f:o= *_i32(a,uint32(l1)+24)
if o!=0{goto g
}
*_i32(a,uint32(b)+32)=l0
F=Fn11088(m,b- -64,128,8619068,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+20)=9052426
*_i32(a,uint32(b)+16)=b- -64
Fn9007(m,2,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
g: *_i32(a,uint32(b)+48)=l0
p= *(*int32)(unsafe.Add(a,_consts[39]))
if p!=0{goto h
}
h=9358037
i:Fn9004(m,h,b+48)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=int32(*_u8(a,uint32(l1)+8))
if r&4!=0{goto c
}
i= *_i32(a,uint32(l1)+20)
if i==0{goto c
}
s= *_i32(a,uint32(l1)+16)
j=i<<5
c=s+24
d=1
j:t=int32(*_u8(a,uint32(c-16)))
if t==0{g=d
goto d
}
e= *_i32(a,uint32(c))
if e==0{g=d
goto d
}
if d==0{goto k
}
l:f=e+20
w= *(*int32)(unsafe.Add(a,_consts[39]))
if w==0{goto m
}
z=Fn37997(m,f)
a=m.M
A=Fn10962(m,f,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e:g=0
d:k=32
l=j-k
if l!=0{j=l
c=c+k
d=g
goto j
}
c:C= *(*int32)(unsafe.Add(a,_consts[39]))
if C!=0{goto b
}
D=Fn10962(m,9782698,11)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
h:h=9610975
goto i
a:return
k:u=Fn10962(m,9716809,2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto l
m:x= *_i32(a,uint32(e)+16)
Fn9018(m,f,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto e
goto e
}
func Fn9219(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,c,k,d,l,r,s,f,b,t,u,v,w,n,x,o int32
var g,y,h,z,e,A,p,i,B,C,D,E,F,G,H,I int32
var J,K,j int32
q=m.G0
c=q-16
m.G0=c
k=Fn13251(m,l1,8735694,12)
a=m.M
if k!=0{goto c
}
d:p=0
i=Fn13251(m,l1,8561775,7)
a=m.M
if i==p{j=p
goto b
}
B=int32(*_u8(a,uint32(i)+8))
if B==7{goto e
}
Fn13878(m,8659211,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f:j= -1
b:m.G0=c+16
return j
g:G= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c))=G
Fn11510(m,1,8633722,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn11415(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(c)+12)
Fn11415(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto f
c:d= *_i32(a,uint32(l0))
if d!=0{goto h
}
i:f=0
b=Fn11436(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn11607(m,k,f,f,f,b,c+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==0{goto g
}
w= *_i32(a,uint32(b))
if w==28090144{goto j
}
k:g= *_i32(a,uint32(b)+12)
if g!=0{goto l
}
m:h= *_i32(a,uint32(b)+16)
if h!=0{goto n
}
o:e=Fn376(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(e)+8)=b
*_i32(a,uint32(e))=7327
*_i32(a,uint32(l0))=e
*_i32(a,uint32(e)+4)=7328
goto d
h:l= *_i32(a,uint32(d)+4)
if l!=0{goto p
}
q:Fn11415(m,d)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l0))=0
goto i
p:m.T0[l].(func(*base.Module,int32))(m,d)
a=m.M
r=m.ExcPending
if r==0{goto q
}
a:return 0
j:n=Fn11446(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
o= *_i32(a,uint32(b))
base.MemoryCopy(m,n,o,int32(156))
*_i32(a,uint32(o)+8)=0
*_i32(a,uint32(b))=n
goto k
l:y= *_i32(a,uint32(g))
*_i32(a,uint32(g))=y+1
goto m
n:z= *_i32(a,uint32(h))
*_i32(a,uint32(h))=z+1
goto o
e:C= *_i32(a,uint32(i))
D=Fn9216(m,l0,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=D
goto b
}
func Fn9220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var r,b,k,c,d,s,l,t,n,e,u,f,o,v,g,w int32
var x,h,y,z,i,A,B,j,C,D,p,E,q,F,G int32
r=m.G0
b=r-96
m.G0=b
k=4
*_i32(a,uint32(b)+24)=k
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b)+16)=base.I64_extend_i32_s(l2)
*_i64(a,uint32(b))=base.I64_extend_i32_s(l1)
if l3!=0{goto d
}
n=1
e:e=4
*_i32(a,uint32(b)+88)=e
*_i32(a,uint32(b)+72)=e
*_i32(a,uint32(b)+56)=e
*_i32(a,uint32(b)+40)=n
*_i64(a,uint32(b)+80)=base.I64_extend_i32_u(l6)
*_i64(a,uint32(b)+64)=base.I64_extend_i32_u(l5)
*_i64(a,uint32(b)+48)=base.I64_extend_i32_s(l4)
u= *_i32(a,uint32(l0))
f= *_i32(a,uint32(u)+8)
o= *_i32(a,uint32(f))
v=int32(*_u8(a,uint32(o)+6))
if v&e==0{i=o
goto b
}
g=Fn11446(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(f))
base.MemoryCopy(m,g,x,int32(156))
h= *_i32(a,uint32(g)+8)
y=int32(*_u8(a,uint32(h)+4))
if y&64!=0{i=g
goto b
}
z= *_i32(a,uint32(h))
*_i32(a,uint32(h))=z+1
i=g
b:A= *_i32(a,uint32(f)+12)
B= *_i32(a,uint32(f)+8)
j=0
Fn12023(m,i,A,B,j,6,b,j,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*_u8(a,uint32(b)+41))
if D==0{goto c
}
p= *_i32(a,uint32(b)+32)
E= *_i32(a,uint32(p))
q=E-1
*_i32(a,uint32(p))=q
if q!=0{goto c
}
F= *_i32(a,uint32(b)+32)
Fn11415(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:m.G0=b+96
return
d:c=Fn37997(m,l3)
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
if c!=0{goto f
}
g:t=0
*_u8(a,uint32(c+l))=uint8(t)
*_i32(a,uint32(b)+32)=d
n=262
goto e
a:return
f:base.MemoryCopy(m,l,l3,c)
goto g
}
func Fn9361(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,C,b,D,k,E,c,F,l,n,G,o,H,d,p,I int32
var q,r,e,J,s,K,L,f,N,t,O,P,u,v,g,h int32
var i,w,x,y,z,Q,A,B,R,S,T int32
var U,V int64
j=0
C=m.G0
b=C-16
m.G0=b
D= *_i32(a,uint32(l0)+28)
if D!=3{goto e
}
c=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F!=6{goto f
}
o= *_i32(a,uint32(c))
if o!=0{d=o
goto b
}
H= *_i32(a,16)
q=0
r=H
g:e=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J==4{goto h
}
s=2
K=Fn11526(m,e,b+8,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{u=e
v=s
goto i
}
j:f=l0+80
N=int32(*_u8(a,uint32(l0)+88))
if N==4{goto k
}
t=3
O=Fn11526(m,f,b,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto c
}
u=f
v=t
i:g=u
h=v
i=0
d:w=i
x=g
y=h
z=9
l:Fn11503(m,z,y,0,w,x)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
m:m.G0=b+16
return
c:A= *(*int32)(unsafe.Add(a,_consts[40]))
if A!=0{goto n
}
o:B=Fn11473(m,q+20,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=B
S= *_i32(a,uint32(b)+8)
Fn14009(m,B,S)
a=m.M
T=1
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(T)
*_i32(a,uint32(l1)+8)=3
goto m
e:k=3
Fn11502(m,k,k)
a=m.M
E=m.ExcPending
if E==0{w=0
x=j
y=j
z=1
goto l
}
a:return
b:p= *_i32(a,uint32(d)+16)
I=Fn37997(m,d+20)
a=m.M
if p==I{q=d
r=p
goto g
}
g=c
h=1
i=16
goto d
f:l=1
n=Fn11520(m,c,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if n!=0{d=n
goto b
}
g=c
h=l
i=16
goto d
h:U= *_i64(a,uint32(e))
*_i64(a,uint32(b)+8)=U
goto j
k:V= *_i64(a,uint32(f))
*_i64(a,uint32(b))=V
goto c
n:Fn38023(m,A)
a=m.M
goto o
}
func Fn9418(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,d,v,e,w,f,g,h,x,i,j,k,l,y,z int32
var A,n,B,o,c,C,D,E,F,G,H,I,p,J,K,q int32
var L,r,N,O,P,Q,s,R,S,t,T,U int32
var V,W int64
_=H
u=m.G0
b=u-16
m.G0=b
d=1
v= *_i32(a,uint32(l0)+28)
if v!=d{goto d
}
g=l0+48
h=9
x=int32(*_u8(a,uint32(l0)+56))
if x==h{goto e
}
i=14
j=h
k=g
l=1
f:Fn11503(m,j,l,0,i,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:m.G0=b+16
return
e:z= *_i32(a,uint32(g))
A= *(*int32)(unsafe.Add(a,_consts[42]))
n=Fn13504(m,z,8986755,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if n==0{goto b
}
o= *_i32(a,uint32(n))
if o==0{goto c
}
c=Fn11122(m,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{goto c
}
D= *(*int32)(unsafe.Add(a,_consts[43]))
E=Fn13502(m,c,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(b)+8)=265
*_i32(a,uint32(b))=E
G= *(*int32)(unsafe.Add(a,_consts[44]))
H=Fn11547(m,l1,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p= *_i32(a,uint32(l1))
J= *_i32(a,uint32(p)+16)
Fn11631(m,J,p,8511186,6,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
q= *_i32(a,uint32(b))
L= *_i32(a,uint32(q))
*_i32(a,uint32(q))=L-1
r= *_i32(a,uint32(l1))
N= *_i32(a,uint32(r)+16)
O= *_i32(a,uint32(c)+12)
P= *_i32(a,uint32(c)+16)
Fn11638(m,N,r,9147760,4,O,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
s= *_i32(a,uint32(l1))
R= *_i32(a,uint32(s)+16)
V=int64(*_u32(a,uint32(c)+16))
Fn11635(m,R,s,8762956,7,V)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
t= *_i32(a,uint32(l1))
T= *_i32(a,uint32(t)+16)
W=int64(*_u32(a,uint32(c)+16))
Fn11635(m,T,t,8826530,10,W)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
d:e=1
Fn11502(m,e,e)
a=m.M
w=m.ExcPending
if w==0{f=0
i=f
j=d
k=0
l=f
goto f
}
a:return
c: *_i32(a,uint32(l1)+8)=1
goto b
}
func Fn9519(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,b,g,h,i,s,t,j,u,e,k,v,w,x,y,z int32
var l,c,A,d,n,B,C,o,p,D,f int32
var q int64
r=m.G0
b=r-32
m.G0=b
g= -1
switch l2-4{case 0,15:goto e
case 1:goto f
case 2:goto g
default:f=g
case 14:goto h
}
c:m.G0=b+32
return f
a:f=0
goto c
g:h=l0-4
i= *_i32(a,uint32(h))
if i!=0{goto i
}
j=9022647
j:Fn13876(m,0,j,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
f=g
goto c
h: *_i32(a,uint32(l1)+8)=3
goto a
f: *_i32(a,uint32(l1)+8)=5
*_i64(a,uint32(l1))=0
goto a
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto a
k:e=b+12
q=0
*_i64(a,uint32(e)+12)=q
*_i64(a,uint32(e)+4)=q
*_i32(a,uint32(e))=27832196
k= *_i32(a,uint32(h))
if k==0{goto d
}
v= *_i32(a,uint32(k))
w= *_i32(a,uint32(l0-16))
x=Fn14764(m,v,w,b+12)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x==0{goto d
}
z= *_i32(a,uint32(b)+16)
l= *_i32(a,uint32(b)+20)
c=Fn11462(m,(l+27)&-8)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
d=l-1
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
n=c+20
if d!=0{goto l
}
m:B=0
*_u8(a,uint32(n+d))=uint8(B)
o=c
p=262
n: *_i32(a,uint32(l1)+8)=p
*_i32(a,uint32(l1))=o
Fn14434(m,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
i:s= *_i32(a,uint32(l0-8))
t= *_i32(a,uint32(i)+12)
if s==t{goto k
}
j=9047372
goto j
b:return 0
d:C= *(*int32)(unsafe.Add(a,_consts[45]))
o=C
p=6
goto n
l:base.MemoryCopy(m,n,z,d)
goto m
}
func Fn9626(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,T,d,U,e,b,V,n,f,W,y,X,o,p,z,A int32
var B,g,C,h,D,Y,q,Z,r,E,aa,i,c,ab,s,j int32
var ac,F,ad,t,u,G,H,I,k,J,l,K,ae,v,af,L int32
var ag,ah,w,N,ai,O,P,Q,aj,R,S,ak int32
x= *_i32(a,uint32(l0)+28)
if uint32(x-3)<=4294967293{goto i
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[46]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto j
}
r=b
k:E=1
if r==0{R=E
S=e
goto d
}
aa= *_i32(a,uint32(r)+4)
O=E
P=e
Q=aa+20
l:Fn11503(m,3,O,Q,0,P)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
i:Fn11502(m,1,2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
U=m.ExcPending
if U==0{return
}
a:return
d:Fn11503(m,9,R,0,18,S)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
e:N=2
if w==0{R=N
S=i
goto d
}
ai= *_i32(a,uint32(w)+4)
O=N
P=i
Q=ai+20
goto l
m:ah= *(*int32)(unsafe.Add(a,_consts[47]))
w=ah
goto e
f:Fn9627(m,l0,l1,q-8,L)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return
n:i=l0- -64
c= *(*int32)(unsafe.Add(a,_consts[47]))
ab=int32(*_u8(a,uint32(l0)+72))
if ab!=8{w=c
goto e
}
s= *_i32(a,uint32(i))
if c==0{v=s
goto g
}
j= *_i32(a,uint32(s)+16)
if j==c{v=s
goto g
}
ac=int32(*_u8(a,uint32(c)+16))
if ac&1!=0{goto o
}
I=j
p:k= *_i32(a,uint32(I)+8)
J=base.B2i32(k==c)
if k==c{l=J
goto b
}
if k!=0{I=k
goto p
}
l=J
b:K=l
q:if K==0{goto m
}
ae= *_i32(a,uint32(i))
v=ae
g:af= *_i32(a,uint32(v-8))
L=af
goto f
j:n= *_i32(a,uint32(e))
if b==0{q=n
goto h
}
f= *_i32(a,uint32(n)+16)
if f==b{q=n
goto h
}
W=int32(*_u8(a,uint32(b)+16))
if W&1!=0{goto r
}
B=f
s:g= *_i32(a,uint32(B)+8)
C=base.B2i32(g==b)
if g==b{h=C
goto c
}
if g!=0{B=g
goto s
}
h=C
c:D=h
t:if D==0{goto u
}
Y= *_i32(a,uint32(e))
q=Y
h:if x!=1{goto n
}
L=2
goto f
u:Z= *(*int32)(unsafe.Add(a,_consts[46]))
r=Z
goto k
r:y= *_i32(a,uint32(f)+312)
if y==0{goto v
}
X= *_i32(a,uint32(f)+328)
o=X
p=y-1
w:z= *_i32(a,uint32(o))
A=base.B2i32(z==b)
if z==b{h=A
goto c
}
if p!=0{o=o+4
p=p-1
goto w
}
h=A
goto c
v:D=0
goto t
o:F= *_i32(a,uint32(j)+312)
if F==0{goto x
}
ad= *_i32(a,uint32(j)+328)
t=ad
u=F-1
y:G= *_i32(a,uint32(t))
H=base.B2i32(G==c)
if G==c{l=H
goto b
}
if u!=0{t=t+4
u=u-1
goto y
}
l=H
goto b
x:K=0
goto q
}
func Fn9640(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,T,d,U,e,b,V,n,f,W,y,X,o,p,z,A int32
var B,g,C,h,D,Y,q,Z,r,E,aa,i,c,ab,s,j int32
var ac,F,ad,t,u,G,H,I,k,J,l,K,ae,v,af,L int32
var ag,ah,w,N,ai,O,P,Q,aj,R,S,ak int32
x= *_i32(a,uint32(l0)+28)
if uint32(x-3)<=4294967293{goto i
}
e=l0+48
b= *(*int32)(unsafe.Add(a,_consts[48]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto j
}
r=b
k:E=1
if r==0{R=E
S=e
goto d
}
aa= *_i32(a,uint32(r)+4)
O=E
P=e
Q=aa+20
l:Fn11503(m,3,O,Q,0,P)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
i:Fn11502(m,1,2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
U=m.ExcPending
if U==0{return
}
a:return
d:Fn11503(m,9,R,0,18,S)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
e:N=2
if w==0{R=N
S=i
goto d
}
ai= *_i32(a,uint32(w)+4)
O=N
P=i
Q=ai+20
goto l
m:ah= *(*int32)(unsafe.Add(a,_consts[47]))
w=ah
goto e
f:Fn9627(m,l0,l1,q-8,L)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return
n:i=l0- -64
c= *(*int32)(unsafe.Add(a,_consts[47]))
ab=int32(*_u8(a,uint32(l0)+72))
if ab!=8{w=c
goto e
}
s= *_i32(a,uint32(i))
if c==0{v=s
goto g
}
j= *_i32(a,uint32(s)+16)
if j==c{v=s
goto g
}
ac=int32(*_u8(a,uint32(c)+16))
if ac&1!=0{goto o
}
I=j
p:k= *_i32(a,uint32(I)+8)
J=base.B2i32(k==c)
if k==c{l=J
goto b
}
if k!=0{I=k
goto p
}
l=J
b:K=l
q:if K==0{goto m
}
ae= *_i32(a,uint32(i))
v=ae
g:af= *_i32(a,uint32(v-8))
L=af
goto f
j:n= *_i32(a,uint32(e))
if b==0{q=n
goto h
}
f= *_i32(a,uint32(n)+16)
if f==b{q=n
goto h
}
W=int32(*_u8(a,uint32(b)+16))
if W&1!=0{goto r
}
B=f
s:g= *_i32(a,uint32(B)+8)
C=base.B2i32(g==b)
if g==b{h=C
goto c
}
if g!=0{B=g
goto s
}
h=C
c:D=h
t:if D==0{goto u
}
Y= *_i32(a,uint32(e))
q=Y
h:if x!=1{goto n
}
L=2
goto f
u:Z= *(*int32)(unsafe.Add(a,_consts[48]))
r=Z
goto k
r:y= *_i32(a,uint32(f)+312)
if y==0{goto v
}
X= *_i32(a,uint32(f)+328)
o=X
p=y-1
w:z= *_i32(a,uint32(o))
A=base.B2i32(z==b)
if z==b{h=A
goto c
}
if p!=0{o=o+4
p=p-1
goto w
}
h=A
goto c
v:D=0
goto t
o:F= *_i32(a,uint32(j)+312)
if F==0{goto x
}
ad= *_i32(a,uint32(j)+328)
t=ad
u=F-1
y:G= *_i32(a,uint32(t))
H=base.B2i32(G==c)
if G==c{l=H
goto b
}
if u!=0{t=t+4
u=u-1
goto y
}
l=H
goto b
x:K=0
goto q
}
func Fn9962(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,b,g,n,c,h,d,o,i,p,q,r,s,e,t,u int32
var j,v,w,x,y,z,f,A,B,C,D,E,F,G,H,I int32
var J,K,k int32
var L,N int64
_,_=y,B
l=m.G0
b=l-32
m.G0=b
g= *_i32(a,uint32(l0))
L= *_i64(a,uint32(g))
*_i64(a,uint32(b)+16)=L
N= *_i64(a,uint32(g)+8)
*_i64(a,uint32(b)+24)=N
n=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if n!=0{goto a
}
c= *_i32(a,uint32(b)+16)
h= *_i32(a,uint32(c)+16)
d=h
e:o=int32(*_u8(a,uint32(d)))
if o==1{goto f
}
i= *_i32(a,uint32(d)+8)
if i!=0{d=i
goto e
}
if l1&1==0{goto a
}
f:p=int32(*_u8(a,uint32(b)+24))
if p!=8{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[50]))
if h!=q{goto b
}
r=int32(*_u8(a,uint32(c)+48))
if r!=2{goto b
}
s= *_i32(a,uint32(c)+124)
if s==0{goto b
}
e= *_i32(a,uint32(c)+120)
if e&1!=0{goto g
}
j=e
h:if j==0{goto a
}
b:v= *_i32(a,uint32(c)+20)
w= *_i32(a,uint32(v)+80)
if w==0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[29]))
if x!=0{goto a
}
y=28084684
z= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(b+12))=z
f=0
*(*int32)(unsafe.Add(a,_consts[51]))=f
A=1
*(*uint8)(unsafe.Add(a,_consts[49]))=uint8(A)
B=28089824
C= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[29]))=f
D=Fn13592(m,b+16,f)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
F= *(*int32)(unsafe.Add(a,_consts[29]))
if F!=0{goto i
}
d:H=0
*(*uint8)(unsafe.Add(a,_consts[49]))=uint8(H)
I= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[51]))=I
*(*int32)(unsafe.Add(a,_consts[29]))=C
k=D
j:m.G0=b+32
return k
a:J=Fn13592(m,b+16,3)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
k=J
goto j
g:t= *(*int32)(unsafe.Add(a,_consts[52]))
u= *_i32(a,uint32(t+e))
j=u
goto h
c:return 0
i:Fn11968(m)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
goto d
goto d
}
func Fn10028(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,b,l,e,n,o,p,q,r,s,t,u,c,g,v,h int32
var w,d,i,x,j,y,z,A,B,C,D,f int32
k=m.G0
b=k-16
m.G0=b
l=1
*_u8(a,uint32(b)+15)=uint8(l)
e=2
n=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if n&e==0{f=e
goto d
}
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+15
p=Fn11538(m,o,9136266,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto e
}
r=int32(*(*uint8)(unsafe.Add(a,_consts[54])))
if r!=1{f=e
goto d
}
s=int32(*_u8(a,uint32(b)+15))
if s==1{goto f
}
g:D=0
*(*uint8)(unsafe.Add(a,_consts[54]))=uint8(D)
f=3
d: *_i32(a,uint32(l1)+8)=f
e:m.G0=b+16
return
a:return
f:t= *(*int32)(unsafe.Add(a,_consts[55]))
Fn9890(m,t,0,7689)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[56]))
if c==0{goto b
}
g= *_i32(a,uint32(c)+4)
if g&64!=0{goto b
}
v= *_i32(a,uint32(c))
h=v-1
*_i32(a,uint32(c))=h
if h!=0{goto b
}
if g&128!=0{goto h
}
Fn11415(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
b: *(*int64)(unsafe.Add(a,_consts[56]))=0
d= *(*int32)(unsafe.Add(a,_consts[57]))
if d==0{goto c
}
i= *_i32(a,uint32(d)+4)
if i&64!=0{goto c
}
x= *_i32(a,uint32(d))
j=x-1
*_i32(a,uint32(d))=j
if j!=0{goto c
}
if i&128!=0{goto i
}
Fn11415(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c: *(*int64)(unsafe.Add(a,_consts[57]))=0
z= *(*int32)(unsafe.Add(a,_consts[58]))
Fn9892(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[59]))
Fn9890(m,B,0,7690)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto g
h:Fn38023(m,c)
a=m.M
goto b
i:Fn38023(m,d)
a=m.M
goto c
}
func Fn10059(m*base.Module,l0 int32,l1 int32){a:=m.M
var ah,ai,aj,d,A,j,B,f,b,ak,C,k,D,E,al,F int32
var am,g,h,an,l,G,H,I,J,n,K,i,ao,L,ap,aq int32
var ar,o,N,O,p,as,q,at,P,au,r,Q,av,R,s,S int32
var aw,c,ax,ay,az,e,T,t,U,V,u,W,X,aA,Y,aB int32
var aC,aD,v,Z,aa,w,aE,x,aF,ab,aG,y,ac,aH,ad,z int32
var ae,aI,aJ,af,aK,aL,ag,aM,aN int32
ah=m.G0
ai=m.G4
if ah-ai<65536{goto e
}
aj=m.G0
m.G0=aj-32
d=Fn38022(m,16)
a=m.M
A= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(d))=A
j= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(d)+4)=j
*_i32(a,uint32(d)+8)=j-A
B=1
f=j+B
b=Fn38024(m,B,12)
a=m.M
if f!=0{goto f
}
g: *_i32(a,uint32(b))=f
C= *_i32(a,uint32(l1)+64)
if C!=0{goto h
}
i: *_i32(a,uint32(d)+12)=b
O= *_i32(a,uint32(l0))
p= *_i32(a,uint32(l0)+4)
if uint32(O)<uint32(p){goto j
}
if p!=0{goto k
}
q=16
l: *_i32(a,uint32(l0)+4)=q
at= *_i32(a,uint32(l0)+8)
P=Fn38025(m,at,q<<2)
a=m.M
*_i32(a,uint32(l0)+8)=P
au= *_i32(a,uint32(l0))
r=au
Q=P
m: *_i32(a,uint32(l0))=r+1
*_i32(a,uint32(Q+r<<2))=d
av= *_i32(a,uint32(l1)+120)
if av!=0{goto n
}
o:aN=m.G0
m.G0=aN+32
return
e:base.Wasm_trap_unreachable()
for{}
f:ak=Fn38024(m,1,int32(uint32(f)>>3)+base.B2i32(f&7!=0))
a=m.M
*_i32(a,uint32(b)+4)=ak
goto g
h:k=20
D=0
E=C
p:al= *_i32(a,uint32(l1)+68)
F=al+k
am=int32(*_u8(a,uint32(F+4)))
if am==101{goto q
}
o=E
r:N=D+1
if uint32(N)<uint32(o){k=k+28
D=N
E=o
goto p
}
goto i
q:g= *_i32(a,uint32(F))
h= *_i32(a,uint32(b))
if uint32(g)<uint32(h){goto a
}
an=int32(*_u8(a,uint32(b)+8))
if an==0{goto a
}
l=g+1
G=3
H=7
I=0
J=int32(uint32(l)>>(uint(G)%32))+base.B2i32(l&H!=I)
n=int32(uint32(h)>>(uint(G)%32))+base.B2i32(h&H!=I)
if J!=n{goto s
}
t: *_i32(a,uint32(b))=l
a:ao= *_i32(a,uint32(b)+4)
L=ao+int32(uint32(g)>>3)
ap=int32(*_u8(a,uint32(L)))
aq=int32(int64(ap)|int64(int32(1)<<(uint(g&7)%32)))
*_u8(a,uint32(L))=uint8(aq)
ar= *_i32(a,uint32(l1)+64)
o=ar
goto r
s:K=Fn38024(m,1,J)
a=m.M
i= *_i32(a,uint32(b)+4)
if h!=0{goto u
}
if i==0{goto b
}
c:Fn38023(m,i)
a=m.M
b: *_i32(a,uint32(b)+4)=K
goto t
u:if i==0{goto b
}
if n==0{goto c
}
base.MemoryCopy(m,K,i,n)
goto c
j:as= *_i32(a,uint32(l0)+8)
r=O
Q=as
goto m
k:q=p<<1
goto l
n:R=0
s=R
S=R
v:aw= *_i32(a,uint32(l1)+128)
c= *_i32(a,uint32(aw+s))
ax=m.G0
ay=m.G4
if ax-ay<65536{goto w
}
az=m.G0
m.G0=az-32
e=Fn38022(m,16)
a=m.M
T= *_i32(a,uint32(c)+108)
*_i32(a,uint32(e))=T
t= *_i32(a,uint32(c)+112)
*_i32(a,uint32(e)+4)=t
*_i32(a,uint32(e)+8)=t-T
U=Fn9934(m,t+1)
a=m.M
V= *_i32(a,uint32(c)+64)
if V!=0{goto x
}
y: *_i32(a,uint32(e)+12)=U
aa= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l0)+4)
if uint32(aa)<uint32(w){goto z
}
if w!=0{goto A
}
x=16
B: *_i32(a,uint32(l0)+4)=x
aF= *_i32(a,uint32(l0)+8)
ab=Fn38025(m,aF,x<<2)
a=m.M
*_i32(a,uint32(l0)+8)=ab
aG= *_i32(a,uint32(l0))
y=aG
ac=ab
C: *_i32(a,uint32(l0))=y+1
*_i32(a,uint32(ac+y<<2))=e
aH= *_i32(a,uint32(c)+120)
if aH!=0{goto D
}
d:aL=m.G0
m.G0=aL+32
ag=S+1
aM= *_i32(a,uint32(l1)+120)
if uint32(ag)<uint32(aM){s=s+4
S=ag
goto v
}
goto o
w:base.Wasm_trap_unreachable()
for{}
x:u=20
W=0
X=V
E:aA= *_i32(a,uint32(c)+68)
Y=aA+u
aB=int32(*_u8(a,uint32(Y+4)))
if aB==101{goto F
}
v=X
G:Z=W+1
if uint32(Z)<uint32(v){u=u+28
W=Z
X=v
goto E
}
goto y
F:aC= *_i32(a,uint32(Y))
Fn9936(m,U,aC)
a=m.M
aD= *_i32(a,uint32(c)+64)
v=aD
goto G
z:aE= *_i32(a,uint32(l0)+8)
y=aa
ac=aE
goto C
A:x=w<<1
goto B
D:ad=0
z=ad
ae=ad
H:aI= *_i32(a,uint32(c)+128)
aJ= *_i32(a,uint32(aI+z))
Fn10059(m,l0,aJ)
a=m.M
af=ae+1
aK= *_i32(a,uint32(c)+120)
if uint32(af)<uint32(aK){z=z+4
ae=af
goto H
}
goto d
goto d
}
func Fn10192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var aW,b,aX,aY,aZ,c,p,D,E,a0,a1,ao,q,a2,ap,aq int32
var F,G,a3,a4,a5,a6,d,r,H,I,a7,a8,ar,s,a9,as int32
var at,J,K,ba,bb,bc,bd,e,t,L,N,be,bf,au,u,bg int32
var av,aw,O,P,bh,bi,bj,bk,bl,bm,bn,f,bo,Q,R,ax int32
var bp,bq,ay,v,br,az,aA,S,T,bs,bt,aB,bu,bv,g,n int32
var U,V,bw,bx,aC,w,by,aD,aE,W,X,bz,bA,bB,bC,h int32
var bD,Y,Z,aF,bE,bF,aG,x,bG,aH,aI,aa,ab,bH,bI,aJ int32
var bJ,bK,aK,l,bL,i,o,bM,ac,ad,bN,bO,aL,y,bP,aM int32
var aN,ae,af,bQ,bR,bS,bT,bU,aO,aP,j,z,ag,ah,bV,bW int32
var aQ,A,bX,aR,aS,ai,aj,bY,bZ,b0,b1,k,B,ak,al,b2 int32
var b3,aT,C,b4,aU,aV,am,an,b5,b6,b7,b8,b9,ca,cb,cc int32
var cd,ce int32
var cf,cg int64
aW=m.G0
b=aW-80
m.G0=b
aX= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+72)=aX
cf= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(b)+64)=cf
cg= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(b)+56)=cg
aY=int32(*_u16(a,uint32(l1)+28))
*_i32(a,uint32(b)+48)=int32(uint32(aY)>>1)
Fn9948(m,b+56,9844101,b+48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=b+56
p=1
D= *_i32(a,uint32(c)+4)
if D==0{goto b
}
E= *_i32(a,uint32(c))
if E==0{goto b
}
if uint32(D-1)<uint32(p+E){goto b
}
a0= *_i32(a,uint32(c)+8)
F=a0
G=E
k:base.MemoryCopy(m,F+G,int32(9844189),p)
a3= *_i32(a,uint32(c)+8)
a4= *_i32(a,uint32(c))
a5=0
*_u8(a,uint32(a3+a4+p))=uint8(a5)
a6= *_i32(a,uint32(c))
*_i32(a,uint32(c))=a6+p
d=b+56
r=2
H= *_i32(a,uint32(d)+4)
if H==0{goto c
}
I= *_i32(a,uint32(d))
if I==0{goto c
}
if uint32(H-1)<uint32(r+I){goto c
}
a7= *_i32(a,uint32(d)+8)
J=a7
K=I
l:base.MemoryCopy(m,J+K,int32(9844165),r)
ba= *_i32(a,uint32(d)+8)
bb= *_i32(a,uint32(d))
bc=0
*_u8(a,uint32(ba+bb+r))=uint8(bc)
bd= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bd+r
e=b+56
t=4
L= *_i32(a,uint32(e)+4)
if L==0{goto d
}
N= *_i32(a,uint32(e))
if N==0{goto d
}
if uint32(L-1)<uint32(t+N){goto d
}
be= *_i32(a,uint32(e)+8)
O=be
P=N
m:base.MemoryCopy(m,O+P,int32(9844186),t)
bh= *_i32(a,uint32(e)+8)
bi= *_i32(a,uint32(e))
bj=0
*_u8(a,uint32(bh+bi+t))=uint8(bj)
bk= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bk+t
*_i32(a,uint32(b)+36)=l7
*_i32(a,uint32(b)+32)=l6
Fn9948(m,b+56,9106395,b+32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+16)=l2
Fn9948(m,b+56,8635151,b+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=int32(*_u8(a,uint32(l5)))
if bn==0{goto n
}
f=b+56
bo=32
Q= *_i32(a,uint32(f)+4)
if Q==0{goto e
}
R= *_i32(a,uint32(f))
if R==0{goto e
}
ax=1
if uint32(Q-ax)<uint32(R+ax){goto e
}
bp= *_i32(a,uint32(f)+8)
S=bp
T=R
o: *_u8(a,uint32(S+T))=uint8(bo)
bs= *_i32(a,uint32(f)+8)
bt= *_i32(a,uint32(f))
aB=1
bu=0
*_u8(a,uint32(bs+bt+aB))=uint8(bu)
bv= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bv+aB
g=b+56
n=Fn37997(m,l5)
a=m.M
U= *_i32(a,uint32(g)+4)
if U==0{goto f
}
V= *_i32(a,uint32(g))
if V==0{goto f
}
if uint32(U-1)<uint32(n+V){goto f
}
bw= *_i32(a,uint32(g)+8)
W=bw
X=V
p:if n!=0{goto u
}
v:bz= *_i32(a,uint32(g)+8)
bA= *_i32(a,uint32(g))
bB=0
*_u8(a,uint32(bz+bA+n))=uint8(bB)
bC= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bC+n
h=b+56
bD=32
Y= *_i32(a,uint32(h)+4)
if Y==0{goto g
}
Z= *_i32(a,uint32(h))
if Z==0{goto g
}
aF=1
if uint32(Y-aF)<uint32(Z+aF){goto g
}
bE= *_i32(a,uint32(h)+8)
aa=bE
ab=Z
q: *_u8(a,uint32(aa+ab))=uint8(bD)
bH= *_i32(a,uint32(h)+8)
bI= *_i32(a,uint32(h))
aJ=1
bJ=0
*_u8(a,uint32(bH+bI+aJ))=uint8(bJ)
bK= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bK+aJ
aK=0
l=Fn9978(m,l3,aK,aK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if l!=0{goto w
}
j=b+56
z=4
ag= *_i32(a,uint32(j)+4)
if ag==0{goto h
}
ah= *_i32(a,uint32(j))
if ah==0{goto h
}
if uint32(ag-1)<uint32(z+ah){goto h
}
bV= *_i32(a,uint32(j)+8)
ai=bV
aj=ah
r:base.MemoryCopy(m,ai+aj,int32(9260975),z)
bY= *_i32(a,uint32(j)+8)
bZ= *_i32(a,uint32(j))
b0=0
*_u8(a,uint32(bY+bZ+z))=uint8(b0)
b1= *_i32(a,uint32(j))
*_i32(a,uint32(j))=b1+z
n:k=b+56
B=1
ak= *_i32(a,uint32(k)+4)
if ak==0{goto i
}
al= *_i32(a,uint32(k))
if al==0{goto i
}
if uint32(ak-1)<uint32(B+al){goto i
}
b2= *_i32(a,uint32(k)+8)
am=b2
an=al
s:base.MemoryCopy(m,am+an,int32(9843598),B)
b5= *_i32(a,uint32(k)+8)
b6= *_i32(a,uint32(k))
b7=0
*_u8(a,uint32(b5+b6+B))=uint8(b7)
b8= *_i32(a,uint32(k))
*_i32(a,uint32(k))=b8+B
b9= *_i32(a,uint32(l0))
ca= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b))=ca
Fn9881(m,b9,8635152,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(l0))
Fn9882(m,cc)
a=m.M
cd=m.ExcPending
if cd==0{ce= *_i32(a,uint32(b)+64)
Fn38023(m,ce)
a=m.M
m.G0=b+80
return
}
a:return
b:a1= *_i32(a,uint32(c)+8)
ao=1025
q=Fn38025(m,a1,D+ao)
a=m.M
*_i32(a,uint32(c)+8)=q
a2= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a2+ao
ap= *_i32(a,uint32(c))
if ap!=0{F=q
G=ap
goto k
}
aq=0
*_u8(a,uint32(q))=uint8(aq)
F=q
G=aq
goto k
c:a8= *_i32(a,uint32(d)+8)
ar=1026
s=Fn38025(m,a8,H+ar)
a=m.M
*_i32(a,uint32(d)+8)=s
a9= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=a9+ar
as= *_i32(a,uint32(d))
if as!=0{J=s
K=as
goto l
}
at=0
*_u8(a,uint32(s))=uint8(at)
J=s
K=at
goto l
d:bf= *_i32(a,uint32(e)+8)
au=1028
u=Fn38025(m,bf,L+au)
a=m.M
*_i32(a,uint32(e)+8)=u
bg= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bg+au
av= *_i32(a,uint32(e))
if av!=0{O=u
P=av
goto m
}
aw=0
*_u8(a,uint32(u))=uint8(aw)
O=u
P=aw
goto m
e:bq= *_i32(a,uint32(f)+8)
ay=1025
v=Fn38025(m,bq,Q+ay)
a=m.M
*_i32(a,uint32(f)+8)=v
br= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=br+ay
az= *_i32(a,uint32(f))
if az!=0{S=v
T=az
goto o
}
aA=0
*_u8(a,uint32(v))=uint8(aA)
S=v
T=aA
goto o
f:bx= *_i32(a,uint32(g)+8)
aC=n+1024
w=Fn38025(m,bx,U+aC)
a=m.M
*_i32(a,uint32(g)+8)=w
by= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=by+aC
aD= *_i32(a,uint32(g))
if aD!=0{W=w
X=aD
goto p
}
aE=0
*_u8(a,uint32(w))=uint8(aE)
W=w
X=aE
goto p
u:base.MemoryCopy(m,W+X,l5,n)
goto v
g:bF= *_i32(a,uint32(h)+8)
aG=1025
x=Fn38025(m,bF,Y+aG)
a=m.M
*_i32(a,uint32(h)+8)=x
bG= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=bG+aG
aH= *_i32(a,uint32(h))
if aH!=0{aa=x
ab=aH
goto q
}
aI=0
*_u8(a,uint32(x))=uint8(aI)
aa=x
ab=aI
goto q
w:i=b+56
o= *_i32(a,uint32(l))
bM= *_i32(a,uint32(l)+8)
ac= *_i32(a,uint32(i)+4)
if ac==0{goto j
}
ad= *_i32(a,uint32(i))
if ad==0{goto j
}
if uint32(ac-1)<uint32(ad+o){goto j
}
bN= *_i32(a,uint32(i)+8)
ae=ad
af=bN
t:if o!=0{goto x
}
y:bQ= *_i32(a,uint32(i)+8)
bR= *_i32(a,uint32(i))
bS=0
*_u8(a,uint32(bQ+bR+o))=uint8(bS)
bT= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bT+o
bU= *_i32(a,uint32(l)+12)
aO=bU-1
*_i32(a,uint32(l)+12)=aO
if aO==0{goto z
}
A:goto n
j:bO= *_i32(a,uint32(i)+8)
aL=o+1024
y=Fn38025(m,bO,ac+aL)
a=m.M
*_i32(a,uint32(i)+8)=y
bP= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=bP+aL
aM= *_i32(a,uint32(i))
if aM!=0{ae=aM
af=y
goto t
}
aN=0
*_u8(a,uint32(y))=uint8(aN)
ae=aN
af=y
goto t
x:base.MemoryCopy(m,ae+af,bM,o)
goto y
z:aP= *_i32(a,uint32(l)+8)
if aP!=0{goto B
}
C:Fn38023(m,l)
a=m.M
goto A
B:Fn38023(m,aP)
a=m.M
goto C
h:bW= *_i32(a,uint32(j)+8)
aQ=1028
A=Fn38025(m,bW,ag+aQ)
a=m.M
*_i32(a,uint32(j)+8)=A
bX= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=bX+aQ
aR= *_i32(a,uint32(j))
if aR!=0{ai=A
aj=aR
goto r
}
aS=0
*_u8(a,uint32(A))=uint8(aS)
ai=A
aj=aS
goto r
i:b3= *_i32(a,uint32(k)+8)
aT=1025
C=Fn38025(m,b3,ak+aT)
a=m.M
*_i32(a,uint32(k)+8)=C
b4= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=b4+aT
aU= *_i32(a,uint32(k))
if aU!=0{am=C
an=aU
goto s
}
aV=0
*_u8(a,uint32(C))=uint8(aV)
am=C
an=aV
goto s
}
func Fn10238(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,b,u,g,v,w,h,x,y,i,j,z,A,k,B,C int32
var l,n,o,D,c,E,F,d,G,H,e,I,J,f,K,L int32
var p,N,q,O,P,Q,r,R,s,S,T int32
t=m.G0
b=t-48
m.G0=b
if l0==0{goto b
}
u= *_i32(a,uint32(l0)+172)
if u==0{goto b
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l0+288
g=2
if l1!=0{goto e
}
j=g
f: *_i32(a,uint32(b)+24)=j
if l2!=0{goto g
}
n=g
h: *_i32(a,uint32(b)+40)=n
o= *_i32(a,uint32(l0)+172)
D=int32(*_u8(a,uint32(o)+6))
if D&4==0{e=o
goto c
}
c=Fn11446(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(l0)+172)
base.MemoryCopy(m,c,F,int32(156))
d= *_i32(a,uint32(c)+8)
G=int32(*_u8(a,uint32(d)+4))
if G&64!=0{e=c
goto c
}
H= *_i32(a,uint32(d))
*_i32(a,uint32(d))=H+1
e=c
c:I= *_i32(a,uint32(l0)+184)
J= *_i32(a,uint32(l0)+180)
f=0
Fn12023(m,e,I,J,f,3,b,f,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+25))
if L==0{goto d
}
p= *_i32(a,uint32(b)+16)
N= *_i32(a,uint32(p))
q=N-1
*_i32(a,uint32(p))=q
if q!=0{goto d
}
O= *_i32(a,uint32(b)+16)
Fn11415(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d:Q=int32(*_u8(a,uint32(b)+41))
if Q==0{goto b
}
r= *_i32(a,uint32(b)+32)
R= *_i32(a,uint32(r))
s=R-1
*_i32(a,uint32(r))=s
if s!=0{goto b
}
S= *_i32(a,uint32(b)+32)
Fn11415(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+48
return
e:v=Fn37997(m,l1)
a=m.M
w= *_i32(a,uint32(l0)+4)
h=Fn10228(m,l1,v,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(b)+16)=h
y=int32(*_u8(a,uint32(h)+4))
if y&64!=0{goto i
}
i=262
j:j=i
goto f
a:return
i:i=6
goto j
g:z=Fn37997(m,l2)
a=m.M
A= *_i32(a,uint32(l0)+4)
k=Fn10228(m,l2,z,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+32)=k
C=int32(*_u8(a,uint32(k)+4))
if C&64!=0{goto k
}
l=262
l:n=l
goto h
k:l=6
goto l
}
func Fn10264(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,b,n,o,p,q,r,c,s,f,t,g,u,h,i,d int32
var e,v,j,w,x int32
var y,k,z int64
l=m.G0
b=l-32
m.G0=b
n= *_i32(a,uint32(l0)+28)
o= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+16
p=Fn11538(m,n,8805101,b)
a=m.M
q=m.ExcPending
if q!=0{goto b
}
if p== -1{goto a
}
y= *_i64(a,uint32(b)+16)
k=y-1
if uint64(k)<=4{goto c
}
Fn11511(m,2,8494657,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
a:m.G0=b+32
return
b:return
c:r= *_i32(a,uint32(b)+28)
c= *_i32(a,uint32(r))
switch base.I32_wrap_i64(k)-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:goto g
default:}
s=int32(*_u8(a,uint32(c-8)))
if s!=0{goto h
}
f=2
i: *_i32(a,uint32(l1)+8)=f
goto a
d:i= *_i32(a,uint32(c-284))
d=Fn37997(m,i)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
j=e+20
if d!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
w=0
*_u8(a,uint32(d+j))=uint8(w)
goto a
g:u=int32(*_u8(a,uint32(c-9)))
if u!=0{goto l
}
h=2
m: *_i32(a,uint32(l1)+8)=h
goto a
f:t=int32(*_u8(a,uint32(c-11)))
if t!=0{goto n
}
g=2
o: *_i32(a,uint32(l1)+8)=g
goto a
e:z=int64(*_i32(a,uint32(c-36)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=z
goto a
h:f=3
goto i
n:g=3
goto o
l:h=3
goto m
j:base.MemoryCopy(m,j,i,d)
goto k
}
func Fn10654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,l,n,o,b,p,q,e,r,s,t,f,h,g,i,j int32
var u,v,w,x,y,z,A,B,C,D,E,k,F,G,H,I int32
var J,K,L,N,c int32
_,_,_,_,_=u,x,z,C,L
d=0
l=m.G0
n=m.G4
if l-n<65536{goto e
}
o=m.G0
b=o-32
m.G0=b
*_i32(a,uint32(b)+28)=l3
p=int32(*_u8(a,uint32(l0)+4))
if p&2==0{c=d
goto a
}
q= *_i32(a,uint32(l0)+16)
if q==0{c=d
goto a
}
e=l0+20
r= *_i32(a,uint32(e)+4)
s= *_i32(a,uint32(l0)+8)
if uint32(s)<=uint32(r){c=d
goto a
}
t=int32(*_u8(a,uint32(l0)+5))
if t&1!=0{goto c
}
f= *_i32(a,uint32(l0)+172)
if f==0{goto c
}
h= *_i32(a,uint32(f))
if h==0{goto c
}
g=f+4
i=h
f:if l3!=i{goto g
}
u=Fn13753(m,e,23663468)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
w=int32(*_u8(a,uint32(l0)+5))
if w&2==0{c=d
goto a
}
*_i64(a,uint32(b)+16)=0
x=Fn13753(m,l0+36,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
c=d
a:m.G0=b+32
return c
e:base.Wasm_trap_unreachable()
for{}
c:z=Fn13753(m,e,b+28)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B=int32(*_u8(a,uint32(l0)+5))
if B&2!=0{goto h
}
i:E= *_i32(a,uint32(l0)+80)
if E!=0{goto j
}
d:H= *_i32(a,uint32(l0)+168)
I= *_i32(a,uint32(H)+12)
J= *_i32(a,uint32(e)+4)
K= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b))=K
L=m.T0[I].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,J-1,0,8607286,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
c=1
goto a
g:j= *_i32(a,uint32(g))
if j!=0{g=g+4
i=j
goto f
}
goto c
b:return 0
h: *_i64(a,uint32(b)+16)=0
C=Fn13753(m,l0+36,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto i
j:k= *_i32(a,uint32(b)+28)
F=Fn37997(m,k)
a=m.M
G=Fn13251(m,l0+56,k,F)
a=m.M
if G==0{c=d
goto a
}
goto d
goto d
}
func Fn10778(m*base.Module,l0 int32)int32{a:=m.M
var c,z,A,B,b,C,o,f,g,p,D,h,E,q,F,r int32
var G,H,I,d,s,J,K,L,N,O,i,P,t,Q,R,j int32
var u,k,e,l,S,T,U,v,V,w,x,y,W,n int32
c=0
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
b=B-16
m.G0=b
C=int32(*_u8(a,uint32(l0)+16))
if C==1{goto f
}
g:K= *_i32(a,uint32(l0)+36)
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+8,0,b+15)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{n=c
goto b
}
O=int32(*_u8(a,uint32(b)+15))
if O&1==0{n=c
goto b
}
i= *_i32(a,uint32(l0)+8)
P= *(*int32)(unsafe.Add(a,_consts[64]))
t=m.T0[P].(func(*base.Module,int32)int32)(m,i<<2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if i!=0{goto h
}
c:W=1
*_u8(a,uint32(l0)+16)=uint8(W)
n=t
b:m.G0=b+16
return n
e:base.Wasm_trap_unreachable()
for{}
f:o= *_i32(a,uint32(l0)+8)
if o!=0{goto i
}
j:J=0
*_u8(a,uint32(l0)+16)=uint8(J)
goto g
i:f=c
g=o
p=c
k:D= *_i32(a,uint32(l0)+12)
h=D+f
E=int32(*_u8(a,uint32(h+9)))
if E==0{d=g
goto d
}
q= *_i32(a,uint32(h))
F= *_i32(a,uint32(q))
r=F-1
*_i32(a,uint32(q))=r
if r!=0{d=g
goto d
}
G= *_i32(a,uint32(h))
Fn13802(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+8)
d=I
d:s=p+1
if uint32(s)<uint32(d){f=f+16
g=d
p=s
goto k
}
goto j
a:return 0
h:R= *_i32(a,uint32(b)+8)
j=0
u=i
k=t
e=R
l:l=j+e
S=int32(*_u8(a,uint32(l+8)))
switch S-1{case 0:w=0
x=e
goto m
default:case 5:v=e
goto n
}
Fn13646(m,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+8)
v=U
n:V= *_i32(a,uint32(l))
w=V+20
x=v
m: *_i32(a,uint32(k))=w
y=u-1
if y!=0{j=j+16
u=y
k=k+4
e=x
goto l
}
goto c
goto c
}
func Fn11204(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,f,r,h,c,i,p,j,s,t,b,k,u,v,g,l int32
var d,q,n,w,x,e,y int32
o=0
f=Fn11465(m,l1,2,24)
a=m.M
r=m.ExcPending
if r!=0{goto d
}
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
h=f+20
if l1==0{e=h
goto a
}
if l1!=1{goto e
}
d=h
q=o
f:n=int32(*_u8(a,uint32(l0+q)))
if n!=0{goto g
}
x=12380
*_u16(a,uint32(d))=uint16(x)
e=d+2
a:y=0
*_u8(a,uint32(e))=uint8(y)
*_i32(a,uint32(f)+16)=e-h
return f
d:return 0
e:c=h
i=o
h:p=l0+i
j=int32(*_u8(a,uint32(p)))
if j!=92{goto i
}
t=23644
*_u16(a,uint32(c))=uint16(t)
b=c+2
b:k=int32(*_u8(a,uint32(p+1)))
if k!=0{goto j
}
v=12380
*_u16(a,uint32(b))=uint16(v)
g=b+2
c:l=i+2
if l1&-2!=l{c=g
i=l
goto h
}
if l1&1==0{e=g
goto a
}
d=g
q=l
goto f
k: *_u8(a,uint32(c))=uint8(j)
b=c+1
goto b
i:if j!=0{goto k
}
s=12380
*_u16(a,uint32(c))=uint16(s)
b=c+2
goto b
l: *_u8(a,uint32(b))=uint8(k)
g=b+1
goto c
j:if k!=92{goto l
}
u=23644
*_u16(a,uint32(b))=uint16(u)
g=b+2
goto c
m: *_u8(a,uint32(d))=uint8(n)
e=d+1
goto a
g:if n!=92{goto m
}
w=23644
*_u16(a,uint32(d))=uint16(w)
e=d+2
goto a
}
func Fn11460(m*base.Module,l0 int32){a:=m.M
var b,e,f,g,h,i,c,j,d,k,l int32
b= *(*int32)(unsafe.Add(a,_consts[65]))
e= *_i32(a,uint32(b))
if e!=0{goto b
}
h= *_i32(a,uint32(l0&-2097152))
if b==h{goto c
}
Fn11412(m,9034478)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:f= *_i32(a,uint32(b)+220)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
d:Fn11412(m,9530259)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=i-160
c= *_i32(a,uint32(b)+68)
if l0==c{goto d
}
*_i32(a,uint32(l0))=c
j= *_i32(a,uint32(b)+16)
d=8
*_i32(a,uint32(l0)+156)=j^(l0+156^(int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(d)%32))^base.I32_rotr(c,d)))
*_i32(a,uint32(b)+68)=l0
return
}
func Fn11580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var J,d,r,b,k,s,K,t,l,u,g,n,L,h,N,v int32
var w,o,x,p,e,f,q,O,P,y,z,A,i,j,Q,R int32
var S,c,B,T,C,D,E int32
var F,U,G,V,H,W,I,X int64
J=m.G0
d=J-32
m.G0=d
if l1!=0{goto e
}
f:m.G0=d+32
return
e:r=l0+l1<<5
b=l0
k=l0+32
g:s= *_i32(a,uint32(b))
K= *_i32(a,uint32(s)+72)
if K!=0{goto a
}
t=s
h:l= *_i32(a,uint32(t)+16)
if l==0{goto a
}
u= *_i32(a,uint32(l))
if u==0{goto a
}
g=l
n=u
i:L=int32(*_u8(a,uint32(g)+12))
switch L-1{case 0,2:goto j
default:}
k:C= *_i32(a,uint32(g)+16)
if C!=0{g=g+16
n=C
goto i
}
a:D=32
E=b+D
if uint32(E)<uint32(r){b=E
k=k+D
goto g
}
goto f
j:h=k
l:if uint32(r)<=uint32(h){goto k
}
N= *_i32(a,uint32(h))
v=h+32
w= *_i32(a,uint32(N)+20)
o=0
x=int32(*_u8(a,uint32(n)))
if x==o{i=w
j=o
goto b
}
p=n+1
e=w
f=x
m:q=int32(*_u8(a,uint32(e)))
if q==0{goto n
}
if f==q{goto c
}
O=Fn37838(m,f)
a=m.M
P=Fn37838(m,q)
a=m.M
if O==P{goto c
}
i=e
j=f
b:Q=Fn37838(m,j)
a=m.M
R=int32(*_u8(a,uint32(i)))
S=Fn37838(m,R)
a=m.M
if Q-S!=0{h=v
goto l
}
F= *_i64(a,uint32(b)+24)
c=v-32
U= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=U
G= *_i64(a,uint32(b)+16)
V= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+16)=V
H= *_i64(a,uint32(b)+8)
W= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+8)=W
I= *_i64(a,uint32(b))
X= *_i64(a,uint32(c))
*_i64(a,uint32(b))=X
*_i64(a,uint32(c)+24)=F
*_i64(a,uint32(c)+16)=G
*_i64(a,uint32(c)+8)=H
*_i64(a,uint32(c))=I
*_i64(a,uint32(d)+24)=F
*_i64(a,uint32(d)+16)=G
*_i64(a,uint32(d)+8)=H
*_i64(a,uint32(d))=I
B= *_i32(a,uint32(b))
T= *_i32(a,uint32(B)+72)
if T==0{t=B
goto h
}
goto a
d:i=z
j=o
goto b
n:i=e
j=f
goto b
c:y=1
z=e+y
A=int32(*_u8(a,uint32(p)))
if A!=0{p=p+y
e=z
f=A
goto m
}
goto d
goto d
}
func Fn12273(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,u,b,v,w,f,c,x,y,h,z,A,B,i,C,D int32
var E,F,o,G,j,H,e,p,q,r,g,k,s,I,l,J int32
var d,K,t,L,N,O,P int32
n=0
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(l0))=l1
v= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+12)=n
f=l0+w
c=l0+v
x=int32(*_u8(a,uint32(c)+9))
if x==n{e=c
goto b
}
y=int32(*_u8(a,uint32(c)+8))
if y==10{goto d
}
j=c
e:H= *_i32(a,uint32(j))
*_i32(a,uint32(b)+12)=H
e=j
b:p= *_i32(a,uint32(f))
q= *_i32(a,uint32(f)+4)
r= *_i32(a,uint32(f)+8)
*_i32(a,uint32(e)+8)=r
*_i32(a,uint32(e)+4)=q
*_i32(a,uint32(e))=p
g=p
k=r
s=q
f:I= *_i32(a,uint32(l1)+12)
l=l0+I
*_i32(a,uint32(l)+8)=k
*_i32(a,uint32(l)+4)=s
*_i32(a,uint32(l))=g
if k&65280!=0{goto g
}
h:d= *_i32(a,uint32(b)+12)
if d==0{goto a
}
K= *_i32(a,uint32(d))
t=K-1
*_i32(a,uint32(d))=t
if t==0{goto i
}
N= *_i32(a,uint32(d)+4)
if N&-1008!=0{goto a
}
Fn13207(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
a:P= *_i32(a,uint32(l0))
m.G0=b+16
return P+28
d:h= *_i32(a,uint32(c))
z= *_i32(a,uint32(h)+24)
if z!=0{goto j
}
o=h+8
G=int32(*_u8(a,uint32(h)+17))
if G==0{e=o
goto b
}
j=o
goto e
j:A= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(A)+4)
i=Fn12092(m,c,f,2,int32(uint32(B)>>31),b+12)
a=m.M
C=m.ExcPending
if C==0{D= *_i32(a,uint32(i)+4)
E= *_i32(a,uint32(i)+8)
F= *_i32(a,uint32(i))
g=F
k=E
s=D
goto f
}
c:return 0
g:J= *_i32(a,uint32(g))
*_i32(a,uint32(g))=J+1
goto h
i:Fn13802(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
goto a
goto a
}
func Fn12436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,q,e,r,s,b,c,t,u,v,f,w,g,x,y,z int32
var A,h,B,i,C,D,j,k,E,F,G,l,n,H,o,I int32
var J,d int32
_,_=C,F
*_i32(a,uint32(l0))=l1
p= *_i32(a,uint32(l2)+8)
if p!=0{goto e
}
Fn12084(m,l0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=28089048
f:r= *_i32(a,uint32(l3)+8)
if r==0{goto g
}
b=l3
h:c=Fn13685(m,e,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=int32(*_u8(a,uint32(l1)+26))
if u&6==0{goto b
}
v=int32(*_u8(a,uint32(b)+9))
if v==0{goto b
}
f= *_i32(a,uint32(b))
w= *_i32(a,uint32(f))
g=w-1
*_i32(a,uint32(f))=g
if g!=0{goto b
}
x= *_i32(a,uint32(b))
Fn13802(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
b:z= *(*int32)(unsafe.Add(a,_consts[29]))
if z!=0{goto i
}
h=int32(*_u8(a,uint32(l1)+27))
if h!=18{goto j
}
if c==0{goto k
}
C=27830836
D= *(*int32)(unsafe.Add(a,_consts[66]))
j=D-1
*(*int32)(unsafe.Add(a,_consts[66]))=j
k= *_i32(a,uint32(l1)+36)
if j==0{goto l
}
m:E=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if E==1{o=k
goto c
}
d=k
d:return d
e:e=l2
goto f
a:return 0
g:Fn12086(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
b=28089048
goto h
i:A= *_i32(a,uint32(l0))
return A
c:I=Fn12112(m,l0,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=I
goto d
n:if c!=0{goto o
}
F=27830836
G= *(*int32)(unsafe.Add(a,_consts[66]))
l=G-1
*(*int32)(unsafe.Add(a,_consts[66]))=l
n= *_i32(a,uint32(l1)+36)
if l==0{goto p
}
q:H=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if H!=1{d=n
goto d
}
o=n
goto c
j:if h==34{goto n
}
B= *_i32(a,uint32(l1)+12)
if c!=0{goto r
}
i=3
s: *_i32(a,uint32(l0+B)+8)=i
return l1+28
r:i=2
goto s
k:return l1+56
l: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto m
o:return l1+56
p: *(*int32)(unsafe.Add(a,_consts[66]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
}
func Fn12492(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,i,q,d,r,s,t,u,j,v,w,c,x,y,k int32
var f,z,A,l,n,B,g,o,C,e,D,h int32
var E,F int64
p= *_i32(a,uint32(l1)+4)
b=l0+p
i= *_i32(a,uint32(l0)+4)
q= *_i32(a,uint32(l1)+12)
d=i+q
r= *_i32(a,uint32(i)+12)
s= *_i32(a,uint32(r))
t= *_i32(a,uint32(l1)+8)
if int32(uint32(s)>>(uint(t<<1+6)%32))&3!=0{goto d
}
f= *_i32(a,uint32(b)+8)
if f==0{goto e
}
if f&65280==0{e=b
goto a
}
if f&255==10{goto f
}
g=b
g:o= *_i32(a,uint32(g))
C= *_i32(a,uint32(o))
*_i32(a,uint32(o))=C+1
e=g
a:F= *_i64(a,uint32(e))
D= *_i32(a,uint32(e)+8)
*_i32(a,uint32(d)+8)=D
*_i64(a,uint32(d))=F
h=l1
b:return h+28
d:u=int32(*_u8(a,uint32(b)+8))
switch u{case 0:goto h
default:case 10:goto i
}
j:c=Fn11437(m)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
*_i64(a,uint32(c))=111669149698
*_i32(a,uint32(c)+24)=0
y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=778
E= *_i64(a,uint32(b))
*_i32(a,uint32(b))=c
*_i32(a,uint32(c)+16)=y
*_i64(a,uint32(c)+8)=E
k=c
k: *_i32(a,uint32(d)+8)=778
*_i32(a,uint32(d))=k
h=l1
goto b
h: *_i32(a,uint32(b)+8)=1
goto j
i:j= *_i32(a,uint32(b))
v= *_i32(a,uint32(j))
*_i32(a,uint32(j))=v+1
w= *_i32(a,uint32(b))
k=w
goto k
c:return 0
e: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
*_i32(a,uint32(d)+8)=1
A= *_i32(a,uint32(l0))
h=A
goto b
f:l= *_i32(a,uint32(b))
n=l+8
B=int32(*_u8(a,uint32(l)+17))
if B==0{e=n
goto a
}
g=n
goto g
}
func Fn12810(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,f,q,r,s,b,i,t,c,j,k,e,l,u,n,v int32
var w,x,y,o,z,d,A,B,g,C,p,D,E int32
var F int64
*_i32(a,uint32(l0))=l1
h= *_i32(a,uint32(l1)+4)
f=l0+h
q=int32(*_u8(a,uint32(f)+8))
switch q{case 0:goto e
default:b=f
case 10:goto f
}
a:i= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l1)+12)
c=i+t
j= *_i32(a,uint32(l1)+8)
k=j-1
e= *_i32(a,uint32(i)+12)
l= *_i32(a,uint32(e)+20)
if uint32(l)<=uint32(k){goto g
}
n=k
h:v= *_i32(a,uint32(e)+28)
w=int32(*_u8(a,uint32(v+n*20)+11))
if w&2==0{goto b
}
Fn12078(m,e,j)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
y=int32(*_u8(a,uint32(b)+9))
if y!=0{goto i
}
j:d=Fn11437(m)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
*_i64(a,uint32(d))=111669149697
F= *_i64(a,uint32(b))
B= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=B
*_i64(a,uint32(d)+8)=F
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
d:E= *_i32(a,uint32(l0))
return E+28
f:s= *_i32(a,uint32(f))
b=s+8
goto a
e:Fn12090(m,h,l0)
a=m.M
r=m.ExcPending
if r==0{b=28089048
goto a
}
c:return 0
b:g= *_i32(a,uint32(b))
C= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=p
*_i32(a,uint32(c)+4)=C
*_i32(a,uint32(c))=g
if p&65280==0{goto d
}
D= *_i32(a,uint32(g))
*_i32(a,uint32(g))=D+1
goto d
g:u=int32(*_u8(a,uint32(e)+5))
if u&64==0{goto b
}
n=l
goto h
i:o= *_i32(a,uint32(b))
z= *_i32(a,uint32(o))
*_i32(a,uint32(o))=z+1
goto j
}
func Fn12854(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,i,x,d,j,k,y,b,l,n,o,z,p,e int32
var q,A,B,f,C,D,c,E,F,G,g,H,I,r,J,K int32
var L,N,h,O,s,P,t,Q,R,S,T int32
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
*_i32(a,uint32(l0))=l1
i= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(l1)+4)
d=l0+x
j=int32(*_u8(a,uint32(d)+8))
if j==12{goto f
}
b=d
l=j
g:n=l&255
if n!=8{goto h
}
p=b
i:e= *_i32(a,uint32(p))
q= *_i32(a,uint32(i))
A= *_i32(a,uint32(l0)+40)
B= *_i32(a,uint32(l1)+16)
f=A+B
C= *_i32(a,uint32(e)+20)
D= *_i32(a,uint32(C)+36)
c=m.T0[D].(func(*base.Module,int32,int32,int32,int32)int32)(m,e,q,2,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if c!=0{goto j
}
Fn12855(m,e,q,f,l1,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:N= *_i32(a,uint32(l1)+4)
h=l0+N
O=int32(*_u8(a,uint32(h)+9))
if O==0{goto c
}
s= *_i32(a,uint32(h))
P= *_i32(a,uint32(s))
t=P-1
*_i32(a,uint32(s))=t
if t!=0{goto c
}
Q= *_i32(a,uint32(h))
Fn13802(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:S= *_i32(a,uint32(l0))
T=m.G0
m.G0=T+32
return S+28
e:base.Wasm_trap_unreachable()
for{}
d:Fn12307(m,b,i,l1,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
f:k= *_i32(a,uint32(d))
y=int32(*_u8(a,uint32(k)+8))
b=k
l=y
goto g
h:if n!=10{goto d
}
o= *_i32(a,uint32(b))
z=int32(*_u8(a,uint32(o)+16))
if z!=8{goto d
}
p=o+8
goto i
a:return 0
j:F=int32(*_u8(a,uint32(c)+8))
if F==15{goto k
}
g= *_i32(a,uint32(f)+8)
if g==0{goto l
}
I= *_i32(a,uint32(g)+28)
if I&33554431!=0{goto m
}
r=0
n:Fn12421(m,c,r,l1,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
k:G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=1
goto b
l:Fn12421(m,c,0,l1,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
m:r=g
goto n
}
func Fn12860(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,s,t,b,j,k,l,n,u,v,o,e,f,w,g,x int32
var y,c,h,z,A,d,B,C,D,i,E,F,p,G,H,I int32
var J,q,K,L int32
r=m.G0
s=m.G4
if r-s<65536{goto e
}
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(l0))=l1
j=0
*_i32(a,uint32(b)+8)=j
*_i64(a,uint32(b))=0
k= *_i32(a,uint32(l1)+8)
l=l0+k
n=int32(*_u8(a,uint32(l)+8))
if n==j{goto f
}
o=n
e=l
g:f= *_i32(a,uint32(l0)+16)
if o&255==6{goto h
}
g=Fn13649(m,e)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if g!=0{c=g
h=g
goto d
}
y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+y)+8)=0
b:L= *_i32(a,uint32(l0))
m.G0=b+16
return L+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,k,l0)
a=m.M
u=m.ExcPending
if u==0{v=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
o=v
e=28089048
goto g
}
a:return 0
d:z= *_i32(a,uint32(f)+20)
A= *_i32(a,uint32(z)+36)
d=m.T0[A].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,h,2,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if d!=0{goto i
}
Fn12855(m,f,h,b,l1,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c:if c==0{goto b
}
I=int32(*_u8(a,uint32(c)+4))
if I&64!=0{goto b
}
J= *_i32(a,uint32(c))
q=J-1
*_i32(a,uint32(c))=q
if q!=0{goto b
}
Fn11415(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
h:w= *_i32(a,uint32(e))
c=0
h=w
goto d
i:C=int32(*_u8(a,uint32(d)+8))
if C==15{goto j
}
i= *_i32(a,uint32(b)+8)
if i==0{goto k
}
F= *_i32(a,uint32(i)+28)
if F&33554431!=0{goto l
}
p=0
m:Fn12421(m,d,p,l1,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
j:D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+D)+8)=1
goto c
k:Fn12421(m,d,0,l1,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
l:p=i
goto m
}
func Fn12877(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,t,k,b,c,h,l,u,n,i,v,o,w,d,x,y int32
var p,j,z,A,q,B,C,D,e,E,F,G,H,r,s,I int32
var J,f,K,L,N int32
_=L
g=0
t=m.G0
k=16
b=t-k
m.G0=b
c= *_i32(a,uint32(l1)+16)
h=l0+k
l=int32(*_u8(a,uint32(l0)+24))
if l==8{goto d
}
n=h
e:i= *_i32(a,uint32(n))
if c== -1{goto a
}
v= *_i32(a,uint32(l0)+40)
o=v+c
w= *_i32(a,uint32(o))
if w!=i{goto a
}
d= *_i32(a,uint32(o)+4)
if d==0{goto a
}
x= *_i32(a,uint32(l1)+12)
y= *_i32(a,uint32(d))
*_i32(a,uint32(d))=y+1
p=l0+x
*_i32(a,uint32(p)+8)=776
*_i32(a,uint32(p))=d
b:m.G0=b+16
return l1+28
d:u= *_i32(a,uint32(h))
n=u+16
goto e
a:j= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(j)+128)
A= *_i32(a,uint32(l1)+8)
q= *_i32(a,uint32(z+A<<2))
if l!=8{e=g
goto c
}
B=int32(*_u8(a,uint32(q)+4))
if B&16!=0{e=g
goto c
}
C=int32(*_u8(a,uint32(j)+4))
if C&16!=0{e=g
goto c
}
D= *_i32(a,uint32(h))
e=D
c: *_i32(a,uint32(l0))=l1
E= *_i32(a,uint32(l1)+12)
F= *_i32(a,uint32(j)+12)
Fn11812(m,l0+E,q,F,i,e)
a=m.M
G=m.ExcPending
if G!=0{goto f
}
if c== -1{goto b
}
H= *_i32(a,uint32(l0)+40)
r=H+c
s=r+4
I= *_i32(a,uint32(s))
if I!=0{goto b
}
J= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l0+J))
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(s))=f
*_i32(a,uint32(r))=i
K= *_i32(a,uint32(f))
*_i32(a,uint32(f))=K+1
L=Fn13753(m,28090624,b+12)
a=m.M
N=m.ExcPending
if N==0{goto b
}
f:return 0
}
func Fn12898(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,d,l,n,c,o,e,p,g,h,q,r,s,t,i int32
var f,u,v,b int32
if l0&65536!=0{j=int32(*_u8(a,uint32(l1)+25))
k= *_i32(a,uint32(j<<2)+uint32(_consts[69]))
d=k
}else{d=0
}
if l0&131072!=0{l=int32(*_u8(a,uint32(l1)+26))
n= *_i32(a,uint32(l<<2)+uint32(_consts[69]))
c=n+d*5
}else{c=d
}
if uint32(l0)<262144{b=c
}else{if l0&524288!=0{o=int32(*_u8(a,uint32(l1)+27))
e=c<<1|base.B2i32(o!=0)
p= *(*int32)(unsafe.Add(a,_consts[70]))
if p!= -1{g=e+2
}else{g=e
}
if int32(uint32(l0&33554432)>>25)!=0{h=g
}else{h=e
}
b=h
}else{if l0&1048576!=0{q= *_i32(a,uint32(l1)+8)
b=c<<1|base.B2i32(uint32(q)<13)
}else{if l0&262144!=0{r=int32(*_u8(a,uint32(l1)+53))
s= *_i32(a,uint32(r<<2)+uint32(_consts[69]))
b=s+c*5
}else{if l0&16777216!=0{t= *_i32(a,uint32(l1)+16)
i=1
b=t&i|c<<(uint(i)%32)
}else{if l0&2097152!=0{f=c*3
u=int32(*_u8(a,uint32(l1)+27))
switch u-18{case 0:b=f+1
default:b=f
case 16:b=f+2
}
}else{if l0&33554432==0{b=c
}else{v= *(*int32)(unsafe.Add(a,_consts[70]))
b=c<<1|base.B2i32(v!= -1)
}
}
}
}
}
}
}
return b+l0&65535
}
func Fn12924(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,q,r,s,t,u,v,w,x,g,y,h,i,j,z int32
var A,d,k,B,c,e,C,f,D,E,l,F,G,n int32
var H,o,I int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
p=int32(*_u8(a,uint32(b)+204))
if p&2!=0{goto c
}
Fn13803(m,b+56)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn13803(m,b+72)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(l0)+12)
v=int32(*_u8(a,uint32(u)+5))
if v&16!=0{goto d
}
e:x= *_i32(a,uint32(l1)+4)
g=l0+x
H= *_i64(a,uint32(g))
y= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+64)=y
*_i64(a,uint32(b)+56)=H
h= *_i32(a,uint32(l1)+8)
i=l0+h
j=int32(*_u8(a,uint32(i)+8))
if j==0{goto f
}
d=i
k=j
g:if k&255==10{goto h
}
c=d
i:e= *_i32(a,uint32(c))
C= *_i32(a,uint32(c)+4)
f= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=f
*_i32(a,uint32(b)+76)=C
*_i32(a,uint32(b)+72)=e
if f&65280!=0{goto j
}
l=f
k:if l&255!=4{goto b
}
o= *_i64(a,uint32(b)+72)
I= *_i64(a,uint32(b)+112)
if o<=I{goto b
}
*_i64(a,uint32(b)+112)=o
b:F=int32(*_u8(a,uint32(l1)+27))
if F!=0{goto l
}
*_i32(a,uint32(b)+104)=0
m: *_i32(a,uint32(l0))=l1
return 1
c:q=Fn12917(m,l0,l1)
a=m.M
r=m.ExcPending
if r==0{return q
}
a:return 0
d:Fn13870(m,8,8990232,0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:Fn12090(m,h,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
d=28089048
k=A
goto g
h:B= *_i32(a,uint32(d))
c=B+8
goto i
j:D= *_i32(a,uint32(e))
*_i32(a,uint32(e))=D+1
E=int32(*_u8(a,uint32(b)+80))
l=E
goto k
l:G= *_i32(a,uint32(l1)+12)
n=l0+G
*_i32(a,uint32(b)+104)=n
*_i32(a,uint32(n)+8)=1
goto m
}
func Fn13331(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,y,r,g,z,h,i,A,s,j,B,k,l,C,t int32
var c,u,v,D,E,n,o,F,w,p,q,G,x,e,f int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+20))
d= *(*int32)(unsafe.Add(b,uint32(l1)))
y= *(*int32)(unsafe.Add(b,uint32(l0)+8))
r=y&4
if r!=0{goto d
}
j= -1
if uint32(a)<=uint32(d){f=j
goto a
}
B= *(*int32)(unsafe.Add(b,uint32(l0)+16))
k=d
l=B+d<<5+8
e:C=int32(*(*uint8)(unsafe.Add(b,uint32(l))))
if C!=0{c=k
u=j
goto c
}
t=k+1
if a!=t{k=t
l=l+32
goto e
}
f=j
a:return f
c:if uint32(a)<=uint32(c){f=u
goto a
}
v=a-1
if r!=0{goto f
}
if c==v{e=a
goto b
}
E= *(*int32)(unsafe.Add(b,uint32(l0)+16))
p=E+c<<5+40
q=c+1
g:G=int32(*(*uint8)(unsafe.Add(b,uint32(p))))
if G==0{goto h
}
e=q
b: *(*int32)(unsafe.Add(b,uint32(l1)))=e
f=0
goto a
d:g= -1
if uint32(a)<=uint32(d){f=g
goto a
}
z= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h=d
i=z+d<<4+8
i:A=int32(*(*uint8)(unsafe.Add(b,uint32(i))))
if A!=0{c=h
u=g
goto c
}
s=h+1
if a!=s{h=s
i=i+16
goto i
}
f=g
goto a
j:n=D+c<<4+24
o=c+1
k:F=int32(*(*uint8)(unsafe.Add(b,uint32(n))))
if F==0{goto l
}
e=o
goto b
f:if c==v{e=a
goto b
}
D= *(*int32)(unsafe.Add(b,uint32(l0)+16))
goto j
l:w=o+1
if w!=a{n=n+16
o=w
goto k
}
e=a
goto b
h:x=q+1
if x!=a{p=p+32
q=x
goto g
}
e=a
goto b
}
func Fn13610(m*base.Module){a:=m.M
var A,B,C,D,g,E,b,c,d,F,G,h,i,j,H,k int32
var l,n,o,p,I,q,r,e,s,J,t,u,v,K,f,w int32
var x,L,y,N,z,O int32
_=D
A=m.G0
B=m.G4
if A-B<65536{goto c
}
C=m.G0
m.G0=C-32
D=28089404
g= *(*int32)(unsafe.Add(a,_consts[71]))
*(*int32)(unsafe.Add(a,_consts[71]))=0
E= *(*int32)(unsafe.Add(a,_consts[72]))
if g!=0{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[72]))=E
O=m.G0
m.G0=O+32
return
c:base.Wasm_trap_unreachable()
for{}
d:b=g
f: *(*int32)(unsafe.Add(a,_consts[72]))=b
c= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(c)+36)
if d&1!=0{goto g
}
h=d
h:i=int32(*_u8(a,uint32(c)))
if i==1{goto i
}
j=28094504
j:H= *_i32(a,uint32(j))
k=2
l= *(*int32)(unsafe.Add(a,_consts[73]))
n=l<<(uint(k)%32)
o=h+H<<(uint(k)%32)+n
p= *_i32(a,uint32(o))
switch p{case 0,2:f=c
w=i
goto k
default:}
m.T0[p].(func(*base.Module,int32,int32))(m,b,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if l==1{goto b
}
q=4
r=n-q
e=o+q
l:s= *_i32(a,uint32(e))
if s==0{goto b
}
m.T0[s].(func(*base.Module,int32,int32))(m,b,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
t=4
u=r-t
if u!=0{r=u
e=e+t
goto l
}
b:v= *_i32(a,uint32(b)+12)
K=int32(*_u8(a,uint32(v)))
f=v
w=K
k:if w&255==1{goto m
}
x=f+60
n:L= *_i32(a,uint32(x))
y=4
N= *_i32(a,uint32(f)+44)
z= *_i32(a,uint32(b+L<<(uint(y)%32)+N<<(uint(y)%32)+32))
if z!=0{b=z
goto f
}
goto e
g:F= *(*int32)(unsafe.Add(a,_consts[52]))
G= *_i32(a,uint32(F+d))
h=G
goto h
i:j=28094508
goto j
a:return
m:x=b+28
goto n
}
func Fn13705(m*base.Module){a:=m.M
var d,e,f,g,b,h,i,c,j,k,l,n,o,p,q,r int32
var s,t,u int32
d= *(*int32)(unsafe.Add(a,_consts[74]))
if d!=0{goto f
}
e=28255024
*(*int32)(unsafe.Add(a,_consts[74]))=e
f=e
g:g= *_i32(a,uint32(f))
if g!=0{goto h
}
t=0
*(*uint8)(unsafe.Add(a,_consts[75]))=uint8(t)
b:u=1
*(*uint8)(unsafe.Add(a,_consts[76]))=uint8(u)
a:return
f:f=d
goto g
h:b=Fn14221(m,14)
a=m.M
h=m.ExcPending
if h!=0{goto i
}
i=1
*(*uint16)(unsafe.Add(a,_consts[75]))=uint16(i)
if b==0{goto a
}
c=Fn37997(m,b)
a=m.M
if b==9370286{goto b
}
if c==0{goto c
}
j=int32(*_u8(a,uint32(b)))
if j&223!=85{goto d
}
if c==1{goto c
}
k=int32(*_u8(a,uint32(b)+1))
if k&223!=84{goto d
}
if c==2{goto c
}
l=int32(*_u8(a,uint32(b)+2))
if l&223!=70{goto d
}
if c==3{goto c
}
n=int32(*_u8(a,uint32(b)+3))
if n!=45{goto d
}
if c==4{goto c
}
o=int32(*_u8(a,uint32(b)+4))
if o!=56{goto d
}
c:if c==5{goto b
}
if b!=9366198{goto e
}
goto b
i:return
e:if c==0{goto a
}
p=int32(*_u8(a,uint32(b)))
if p&223!=85{goto a
}
if c==1{goto a
}
q=int32(*_u8(a,uint32(b)+1))
if q&223!=84{goto a
}
if c==2{goto a
}
r=int32(*_u8(a,uint32(b)+2))
if r&223!=70{goto a
}
if c==3{goto a
}
s=int32(*_u8(a,uint32(b)+3))
if s!=56{goto a
}
if c==4{goto b
}
goto a
d:if b==9366198{goto b
}
goto e
goto e
}
func Fn13711(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,b,e,j,f,n,A,g,B,k,o,h,C,D,p,l int32
var q,r,s,c,d,E,F,t,G,H,u,I,J,v,K,L int32
var w,x,N,y,z int32
if l1!=0{goto c
}
d:return 0
c:i=l0+l1
b=0
e=l1
j=l1
e:f=l0+b
n=int32(*_u8(a,uint32(f)))
A=int32(*_u8(a,uint32(n)+uint32(_consts[77])))
if n!=A{goto f
}
y=1
z=b+y
if uint32(l0+z)<uint32(i){b=z
e=e-y
j=j+3
goto e
}
goto d
f:g=Fn11462(m,l1+1)
a=m.M
B=m.ExcPending
if B!=0{goto g
}
if b==0{goto a
}
if b==0{goto a
}
base.MemoryCopy(m,g,l0,b)
a:if uint32(i)<=uint32(f){goto b
}
k=g-l0
if e&3!=0{goto h
}
r=f
s=l0+k+b
i:if 4294967292<uint32(0-e){goto b
}
c=s
d=r
j:E=int32(*_u8(a,uint32(d)))
F=int32(*_u8(a,uint32(E)+uint32(_consts[77])))
*_u8(a,uint32(c))=uint8(F)
t=1
G=int32(*_u8(a,uint32(d+t)))
H=int32(*_u8(a,uint32(G)+uint32(_consts[77])))
*_u8(a,uint32(c+t))=uint8(H)
u=2
I=int32(*_u8(a,uint32(d+u)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[77])))
*_u8(a,uint32(c+u))=uint8(J)
v=3
K=int32(*_u8(a,uint32(d+v)))
L=int32(*_u8(a,uint32(K)+uint32(_consts[77])))
*_u8(a,uint32(c+v))=uint8(L)
w=4
x=d+w
if x!=i{c=c+w
d=x
goto j
}
b:N=0
*_u8(a,uint32(l1+g))=uint8(N)
return g
g:return 0
h:o=j&3
h=f
k:C=int32(*_u8(a,uint32(h)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[77])))
*_u8(a,uint32(h+k))=uint8(D)
p=1
l=h+p
q=o-p
if q!=0{o=q
h=l
goto k
}
r=l
s=l+k
goto i
}
func Fn13946(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,o,e,p,i,q,b,j,f,r,s,g,t,u,c,v int32
var w,k,l,x,y,h,n,z int32
d= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(d)+56)
switch o-1{case 0:goto e
case 1:goto f
default:}
b: *_i32(a,uint32(d)+56)=2
return 0
f:b= *_i32(a,uint32(d)+52)
j= *_i32(a,uint32(b)+16)
f=j+l2
r=int32(*_u8(a,uint32(b)+4))
if r&64!=0{goto c
}
s= *_i32(a,uint32(b))
if s!=1{goto c
}
g=Fn11468(m,b,1,f,24)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=f
u= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=u& -513
h=g
d:n=h+20
if l2!=0{goto g
}
h:z=0
*_u8(a,uint32(n+f))=uint8(z)
*_i32(a,uint32(d)+52)=h
goto b
e:e=Fn11413(m,(l2+28)&-8)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(e)+16)=l2
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
i=e+20
if l2!=0{goto i
}
j:q=0
*_u8(a,uint32(l2+i))=uint8(q)
*_i32(a,uint32(d)+52)=e
goto b
a:return 0
i:base.MemoryCopy(m,i,l1,l2)
goto j
c:c=Fn11413(m,(f+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c))=644245094401
*_i64(a,uint32(c)+8)=0
w= *_i32(a,uint32(b)+16)
k=w+1
if k!=0{goto k
}
l:x=int32(*_u8(a,uint32(b)+4))
if x&64!=0{h=c
goto d
}
y= *_i32(a,uint32(b))
*_i32(a,uint32(b))=y-1
h=c
goto d
k:l=20
base.MemoryCopy(m,c+l,b+l,k)
goto l
g:base.MemoryCopy(m,n+j,l1,l2)
goto h
}
func Fn14210(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var n,o,b,c,f,p,q,r,g,h,i,j,k,s,t,u int32
var v,w,x,d,y,z,A,B,C int32
var e,l,D,E int64
n=m.G0
o=m.G4
if n-o<65536{goto c
}
b=m.G0
c=b+ -64
m.G0=c
if l2==1{goto d
}
Fn14153(m,b+-44,b+-60)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=int64(uint64(l2)>>1)
Fn14210(m,b+-44,l1,e)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i64(a,uint32(c)+40)=3
g=268435455
h=base.I32_wrap_i64(e)&g
*_i32(a,uint32(c)+52)=h
i=base.I32_wrap_i64(int64(uint64(l2)>>29))&g
*_i32(a,uint32(c)+56)=i
l=int64(uint64(l2)>>57)
*_u32(a,uint32(c)+60)=uint32(l)
if i!=0{goto e
}
j=base.B2i32(h!=0)
f:if l==0{goto g
}
k=3
h: *_i32(a,uint32(c)+36)=k
*_i32(a,uint32(c)+48)=b+ -12
Fn14156(m,b+-60,l1,b+-28)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn14210(m,l0,b+-60,l2-e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
D=int64(*_i32(a,uint32(c)+20))
E=int64(*_i32(a,uint32(l0)))
if 76695843<=D+E{goto b
}
if b+-44==l0{goto i
}
w=Fn31618(m,l0,b+-44,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
d=w
j:if d!=0{goto k
}
Fn31597(m,b+-44)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn31597(m,b+-60)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
l:m.G0=c- -64
return
c:base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:Fn14149(m,9722699)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:f=Fn31601(m,l1,l0)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if f==0{goto l
}
if f== -2{goto m
}
goto b
a:return
e:j=2
goto f
g:k=j
goto h
i:u=Fn31622(m,l0,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
goto j
k:if d!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14239(m*base.Module){a:=m.M
var n,o,h,e,C,p,c,D,d,b,q,r,i,s,j,f int32
var E,F,k,g,t,u,v,G,l,w,x,y,z,A,B,H int32
var I,J int32
_,_,_=F,G,I
n=0
o= *(*int32)(unsafe.Add(a,_consts[78]))
if n<o{goto d
}
h=n
e:e= *(*int32)(unsafe.Add(a,_consts[79]))
if e==0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[80]))
if C<=h{goto a
}
d=e
b:b= *(*int32)(unsafe.Add(a,_consts[78]))
q= *(*int32)(unsafe.Add(a,_consts[82]))
if b==q{f=b
goto c
}
if b==q+1{f=b
goto c
}
r=0
if r<b{goto f
}
i=r
g:s=Fn37982(m,d,0,i)
a=m.M
if s!=0{goto h
}
j=i
i: *(*int32)(unsafe.Add(a,_consts[78]))=j
f=j
c: *(*int32)(unsafe.Add(a,_consts[82]))=f
E=0
*_u8(a,uint32(f+d))=uint8(E)
F=28158648
k= *(*int32)(unsafe.Add(a,_consts[83]))
g= *(*int32)(unsafe.Add(a,_consts[78]))
if k<g{goto j
}
t=g
k:u=0
if u<=k{goto l
}
v=u
m: *(*int32)(unsafe.Add(a,_consts[83]))=v
G=28158656
l= *(*int32)(unsafe.Add(a,_consts[84]))
if l<g{goto n
}
w=g
o:x=0
if x<=l{goto p
}
y=x
q: *(*int32)(unsafe.Add(a,_consts[84]))=y
z= *(*int32)(unsafe.Add(a,_consts[85]))
A=0
B= *(*int32)(unsafe.Add(a,_consts[86]))
if base.B2i32(A<=z)&base.B2i32(z<=B)==A{goto r
}
s:return
d:h=o
goto e
t:H= *(*int32)(unsafe.Add(a,_consts[81]))
I=Fn37951(m,9722571,24,1,H)
a=m.M
J=m.ExcPending
if J!=0{goto u
}
base.Wasm_trap_unreachable()
for{}
a:p=h<<1- -64
*(*int32)(unsafe.Add(a,_consts[80]))=p
c=Fn38025(m,e,p)
a=m.M
if c==0{goto t
}
*(*int32)(unsafe.Add(a,_consts[79]))=c
if e!=0{d=c
goto b
}
D=0
*_u8(a,uint32(c))=uint8(D)
d=c
goto b
f:i=b
goto g
h:j=s-d
goto i
j:t=k
goto k
l:v=t
goto m
n:w=l
goto o
p:y=w
goto q
r: *(*int32)(unsafe.Add(a,_consts[85]))=B
goto s
u:return
}
func Fn14476(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,r,f,s,j,g,t,k,u,c,h,v,w,l,x int32
var y,z,A,B,n,C,D,o,p,E,d,i,F,G,q,H int32
var I,J,K,L,N,O int32
b= *_i32(a,uint32(l0)+68)
if l1==0{goto c
}
e= *_i32(a,uint32(l1)+28)
if e==0{goto a
}
r= *_i32(a,uint32(e)+16)
if r&2064!=16{goto a
}
f= *_i32(a,uint32(e))
if f==54{goto a
}
if f==27{goto a
}
if f!=1{goto c
}
s= *_i32(a,uint32(b)+112)
j=s
e:if j==0{goto a
}
g= *_i32(a,uint32(l0)+68)
t= *_i32(a,uint32(g)+112)
k=t-1
*_i32(a,uint32(g)+112)=k
u= *_i32(a,uint32(g)+104)
c=u+k<<4
f:h= *_i32(a,uint32(c)+12)
if h!=0{goto g
}
l= *_i32(a,uint32(l0)+uint32(_consts[87]))
x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(l))
z= *_i32(a,uint32(y)+8)
m.T0[z].(func(*base.Module,int32,int32))(m,l,x)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(c)+8)=0
B= *_i32(a,uint32(b)+104)
n= *_i32(a,uint32(b)+112)
C= *_i32(a,uint32(B+n<<4)+4)
D= *_i32(a,uint32(C))
if D!=1{j=n
goto e
}
a:return
c:o= *_i32(a,uint32(b)+112)
if o==0{goto a
}
p=o-1
*_i32(a,uint32(b)+112)=p
E= *_i32(a,uint32(b)+104)
d=E+p<<4
d:i= *_i32(a,uint32(d)+12)
if i!=0{goto h
}
q= *_i32(a,uint32(l0)+uint32(_consts[87]))
H= *_i32(a,uint32(d)+8)
I= *_i32(a,uint32(q))
J= *_i32(a,uint32(I)+8)
m.T0[J].(func(*base.Module,int32,int32))(m,q,H)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(d)+8)=0
L= *_i32(a,uint32(b)+100)
N= *_i32(a,uint32(b)+104)
O= *_i32(a,uint32(b)+112)
if uint32(L)<uint32(N+O<<4){goto a
}
*_i32(a,uint32(b)+100)=0
goto a
g:v= *_i32(a,uint32(h))
*_i32(a,uint32(c)+12)=v
Fn14721(m,l0,h)
a=m.M
w=m.ExcPending
if w==0{goto f
}
b:return
h:F= *_i32(a,uint32(i))
*_i32(a,uint32(d)+12)=F
Fn14721(m,l0,i)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto d
goto d
}
func Fn14483(m*base.Module,l0 int32){a:=m.M
var i,d,S,j,B,k,T,l,U,f,C,V,D,W,X,E int32
var Y,F,G,n,Z,aa,ab,ac,H,I,J,o,ad,ae,af,ag int32
var ah,p,b,q,K,r,s,t,g,u,ai,v,w,e,h,x int32
var y,aj,L,N,ak,al,z,O,c,P,am,an,A,Q,ao,R int32
var ap int64
i= *_i32(a,uint32(l0)+uint32(_consts[88]))
if i!=0{goto h
}
i:return
h:d= *_i32(a,uint32(l0)+uint32(_consts[89]))
if d<=0{goto a
}
S= *_i32(a,uint32(l0)+212)
j= *_i32(a,uint32(l0)+uint32(_consts[90]))
if j!=0{goto j
}
B=0
k:if B!=0{goto f
}
if S==0{goto a
}
f:k= *_i32(a,uint32(l0)+uint32(_consts[91]))
if k==0{goto a
}
if base.B2i32(k<i)&base.B2i32(0<k)!=0{goto a
}
T=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if T==0{f=d
goto c
}
l= *_i32(a,uint32(l0)+404)
if l==0{f=d
goto c
}
if uint32(d)<uint32(l){f=1
goto c
}
U=base.I32_div_u_s(d,l)
f=U
c:C=f
l:V=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
if V!=0{goto m
}
D=32
n:W= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn14471(m,D,W)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
E=C-1
if E!=0{C=E
goto l
}
Y= *_i32(a,uint32(l0)+uint32(_consts[88]))
if Y!=0{goto a
}
J=0
o:o= *_i32(a,uint32(l0)+uint32(_consts[91]))
if o!=0{goto p
}
q:ad= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn14471(m,92,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
g:af= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn14471(m,10,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
ah= *_i32(a,uint32(l0)+uint32(_consts[94]))
*_i32(a,uint32(l0)+uint32(_consts[94]))=ah+1
p= *_i32(a,uint32(l0)+uint32(_consts[95]))
b= *_i32(a,uint32(l0)+uint32(_consts[88]))
if uint32(b)<uint32(p){goto r
}
c=b
P=0
s: *_i32(a,uint32(l0)+uint32(_consts[95]))=P
am= *_i32(a,uint32(l0)+uint32(_consts[96]))
if am!=0{goto t
}
u:A= *_i32(a,uint32(l0)+uint32(_consts[91]))
if c!=0{goto v
}
if 0<A{goto w
}
x:ao= *_i32(a,uint32(l0)+uint32(_consts[90]))
if ao<=0{goto d
}
*_i32(a,uint32(l0)+uint32(_consts[90]))=0
d:R=0
*_i32(a,uint32(l0)+uint32(_consts[88]))=R
*_i32(a,uint32(l0)+uint32(_consts[96]))=R
goto i
a:F=0
G=F
n=F
y:Z= *_i32(a,uint32(l0)+uint32(_consts[97]))
aa= *_i32(a,uint32(Z+n))
ab= *_i32(a,uint32(l0)+uint32(_consts[93]))
Fn14471(m,aa,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
H=G+1
I= *_i32(a,uint32(l0)+uint32(_consts[88]))
if uint32(H)<uint32(I){G=H
n=n+4
goto y
}
J=I
goto o
j:if j<=0{goto f
}
B=base.B2i32(i<=j)
goto k
m:D=9
goto n
b:return
p:if o<=0{goto g
}
if J<=o{goto g
}
goto q
r:q= *_i32(a,uint32(l0)+uint32(_consts[97]))
K=2
r=q+p<<(uint(K)%32)
s=q+b<<(uint(K)%32)
t= *_i32(a,uint32(l0)+uint32(_consts[90]))
if t==0{e=s
h=b
goto e
}
if base.B2i32(0<t)&base.B2i32(t<b)!=0{e=s
h=b
goto e
}
g=s
u=b
z:ai= *_i32(a,uint32(g))
if ai!=32{e=g
h=u
goto e
}
v=u+1
*_i32(a,uint32(l0)+uint32(_consts[88]))=v
w=g+4
if uint32(w)<uint32(r){g=w
u=v
goto z
}
e=w
h=v
e:if uint32(e)<uint32(r){goto A
}
z=h
O=p
B:c=z
P=O-z
goto s
A:x=e
y=q
C:aj= *_i32(a,uint32(x))
*_i32(a,uint32(y))=aj
L=4
N=x+L
if uint32(N)<uint32(r){x=N
y=y+L
goto C
}
ak= *_i32(a,uint32(l0)+uint32(_consts[95]))
al= *_i32(a,uint32(l0)+uint32(_consts[88]))
z=al
O=ak
goto B
t:an= *_i32(a,uint32(l0)+uint32(_consts[98]))
*_i32(a,uint32(l0)+uint32(_consts[91]))=an
ap= *_i64(a,uint32(l0)+uint32(_consts[99]))
*_i64(a,uint32(l0)+uint32(_consts[89]))=ap
*_i32(a,uint32(l0)+uint32(_consts[98]))= -1
*_i64(a,uint32(l0)+uint32(_consts[99]))= -1
goto u
v:if c<A{goto D
}
E:Q= *_i32(a,uint32(l0)+uint32(_consts[90]))
if Q<=c{goto d
}
*_i32(a,uint32(l0)+uint32(_consts[90]))=Q-c
goto d
D: *_i32(a,uint32(l0)+uint32(_consts[91]))=A-c
goto E
w: *_i32(a,uint32(l0)+uint32(_consts[91]))=0
goto x
}
func Fn14604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,c,e,v,w,x,g,h,y,i,j,z,A,d int32
var B,k,C,l,D,E,n,F,o,p,G,H,I,f,q,J int32
var r,K,L,N,b int32
_=D
s=m.G0
t=m.G4
if s-t<65536{goto e
}
u=m.G0
c=u-16
m.G0=c
e= *_i32(a,uint32(l0)+916)
if e== -1{goto f
}
if uint32(e)<=127{goto g
}
g=0
h:if g==0{goto c
}
i:h= *_i32(a,uint32(l0)+916)
if uint32(h)<=127{goto j
}
i=0
k:if i!=0{goto c
}
j= *_i32(a,uint32(l0)+920)
if j!=0{goto l
}
d= -1
m: *_i32(a,uint32(l0)+916)=d
if uint32(d)<=127{goto n
}
k=0
o:if k!=0{goto i
}
c:C= *_i32(a,uint32(l0)+916)
l=C-34
if 11<uint32(l){goto d
}
if int32(1)<<(uint(l)%32)&2593==0{goto d
}
D=Fn14601(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
n= *_i32(a,uint32(l0)+uint32(_consts[100]))
if n!=0{goto p
}
*_i32(a,uint32(l0)+128)=5
b=1
a:m.G0=c+16
return b
e:base.Wasm_trap_unreachable()
for{}
f:v= *_i32(a,uint32(l1))
Fn14596(m,l0,v,0)
a=m.M
w=m.ExcPending
if w==0{b=1
goto a
}
b:return 0
g:x= *_i32(a,uint32(e<<2)+uint32(_consts[101]))
g=int32(uint32(x)>>3)&1
goto h
j:y= *_i32(a,uint32(h<<2)+uint32(_consts[101]))
i=int32(uint32(y)>>4)&1
goto k
l:z=Fn14467(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
d=z
goto m
n:B= *_i32(a,uint32(d<<2)+uint32(_consts[101]))
k=int32(uint32(B)>>3)&1
goto o
d:H=Fn14600(m,l0,l1,c+12)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H!=0{goto q
}
L= *_i32(a,uint32(l1)+8)
Fn14612(m,l0,L)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
b=0
goto a
p:F= *_i32(a,uint32(l0)+128)
o=5
*_i32(a,uint32(l0)+128)=o
p=1
if F==o{b=p
goto a
}
m.T0[n].(func(*base.Module,int32,int32))(m,l0,24002752)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
b=p
goto a
q:f= *_i32(a,uint32(c)+12)
q= *_i32(a,uint32(l0)+uint32(_consts[100]))
if q==0{*_i32(a,uint32(l0)+128)=f
b=1
goto a
}
J= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=f
r=1
if f==J{b=r
goto a
}
m.T0[q].(func(*base.Module,int32,int32))(m,l0,24002752)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
b=r
goto a
}
func Fn14717(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,t,b,u,v,w,x,y,e,z,f,j,g,k,c,l int32
var A,B,C,D,h,n,E,F,G,i,H,o,p,q,r,I int32
var J,K,L,s,N int32
d=0
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_u16(a,uint32(b)+8)=uint16(d)
*_i64(a,uint32(b))=0
u=Fn14452(m,l1,b,d,b+12)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto c
}
y= *_i32(a,uint32(b)+12)
if y<=0{goto d
}
e:e=d
f:z=int32(*_u8(a,uint32(b+e)))
f= *_i32(a,uint32(l0)+88)
j= *_i32(a,uint32(l0)+92)
if uint32(j+2)<uint32(f){goto b
}
g=f
k=j
g:if g!=0{goto h
}
c=8192
i:if uint32(c)<uint32(f){goto j
}
h=k
k:if uint32(c)<=uint32(h+2){g=c
k=h
goto g
}
n= *_i32(a,uint32(l0)+124)
E= *_i32(a,uint32(l0)+84)
F= *_i32(a,uint32(n))
G= *_i32(a,uint32(F)+4)
i=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,n,E,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if i==0{goto b
}
o= *_i32(a,uint32(l0)+88)
p=c-o
if p!=0{goto l
}
m: *_i32(a,uint32(l0)+88)=c
*_i32(a,uint32(l0)+84)=i
b:q= *_i32(a,uint32(l0)+92)
r=1
*_i32(a,uint32(l0)+92)=q+r
I= *_i32(a,uint32(l0)+84)
*_u8(a,uint32(q+I))=uint8(z)
J= *_i32(a,uint32(l0)+84)
K= *_i32(a,uint32(l0)+92)
L=0
*_u8(a,uint32(J+K))=uint8(L)
s=e+r
N= *_i32(a,uint32(b)+12)
if s<N{e=s
goto f
}
d:m.G0=b+16
return
a:return
c:w=189
*_u8(a,uint32(b)+2)=uint8(w)
x=49135
*_u16(a,uint32(b))=uint16(x)
*_i32(a,uint32(b)+12)=3
goto e
h:c=g<<1
goto i
j:l= *_i32(a,uint32(l0)+124)
A= *_i32(a,uint32(l))
B= *_i32(a,uint32(A)+12)
m.T0[B].(func(*base.Module,int32,int32))(m,l,9832655)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+92)
h=D
goto k
l:base.MemoryFill(m,i+o,int32(0),p)
goto m
}
func Fn14985(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32)int32{a:=m.M
var a3,b,G,a4,ad,a5,H,ae,af,ag,ah,ai,aj,ak,k,l int32
var al,f,q,g,e,I,r,s,t,u,J,K,am,an,v,ao int32
var L,N,ap,O,w,aq,x,ar,as,P,y,z,Q,R,at,au int32
var av,aw,ax,n,ay,az,aA,A,o,S,aB,aC,aD,T,aE,h int32
var aF,aG,aH,U,aI,aJ,aK,aL,aM,aN,B,V,aO,aP,a6,a7 int32
var aQ,aR,W,aS,C,i,D,X,aT,aU,E,aV,p,aW,Y,aX int32
var Z,aa,j,aY,ab,F,aZ,ac,a8,a0,a9,a1,ba,bb,a2,d int32
var c int64
a3=m.G0
b=a3-128
m.G0=b
*_i32(a,uint32(b)+124)=l3
switch l2-1{case 0:goto d
case 1:goto e
case 2:goto f
default:}
*_i32(a,uint32(l1))=l9
d=0
a:m.G0=b+128
return d
e:aj= -20
ak=Fn14794(m,b,b+124,b+120,l5,l6)
a=m.M
if 4294967176<uint32(ak){d=aj
goto a
}
k= *_i32(a,uint32(b)+120)
if uint32(l4)<uint32(k){d=aj
goto a
}
l= *_i32(a,uint32(b)+124)
al=0
f=l0+8
q=1
g=q<<(uint(k)%32)
e=g-q
if l== -1{goto g
}
I=int32(65536)<<(uint(k-1)%32)>>16
if l==0{goto h
}
r=l13
s=e
t=b
u=al
J=q
i:K=int32(*_u16(a,uint32(t)))
if K==65535{goto j
}
if base.I32_extend16_s(K)<I{goto k
}
an=0
l:v=s
ao=K
L=an
m: *_u16(a,uint32(r))=uint16(ao)
N=int32(*_u16(a,uint32(t+2)))
if N!=65535{goto n
}
O=1
*_i32(a,uint32(f+v<<3)+4)=u+O
w=v-O
aq=O
x=L
o:ar=2
*_u16(a,uint32(r+ar))=uint16(aq)
as=4
P=u+ar
if(l+1)&-2!=P{r=r+as
s=w
t=t+as
u=P
J=x
goto i
}
if l&1!=0{n=w
ay=x
goto p
}
y=w
z=P
Q=x
q:R=int32(*_u16(a,uint32(b+z<<1)))
if R!=65535{goto r
}
*_i32(a,uint32(f+y<<3)+4)=z
au=1
av=au
aw=y-au
ax=Q
s: *_u16(a,uint32(l13+z<<1))=uint16(av)
n=aw
ay=ax
p: *_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(l0))=ay
if n!=e{goto t
}
az=l13+106
aA=0
A=aA
o=aA
c=0
u: *_i64(a,uint32(o+az))=c
S=int32(*_i16(a,uint32(b+A<<1)))
if S<9{goto b
}
aB=S-9
aC=int32(uint32(aB)>>3)+1
aD=aC&7
if 56<=uint32(aB){goto v
}
aH=8
w:U=az+(aH+o)
aI=aD
x: *_i64(a,uint32(U))=c
aJ=aI-1
if aJ!=0{U=U+8
aI=aJ
goto x
}
b:if l!=A{A=A+1
o=o+S
c=c+72340172838076673
goto u
}
y:aK=3
aL=1
aM=int32(uint32(g)>>(uint(aK)%32))+int32(uint32(g)>>(uint(aL)%32))+aK
aN=0
B=aN
V=aN
z:aO=3
aP=l13+V
a6=int32(*_u8(a,uint32(aP+106)))
*_i32(a,uint32(f+B&e<<(uint(aO)%32))+4)=a6
a7=int32(*_u8(a,uint32(aP+107)))
*_i32(a,uint32(f+(B+aM)&e<<(uint(aO)%32))+4)=a7
aQ=V+2
if uint32(aQ)<uint32(g){B=(B+aM<<(uint(aL)%32))&e
V=aQ
goto z
}
A:j=l0+12
aY=g
B:ab= *_i32(a,uint32(j))
F=1
aZ=l13+ab<<(uint(F)%32)
ac=int32(*_u16(a,uint32(aZ)))
a8=ac+F
*_u16(a,uint32(aZ))=uint16(a8)
a0=k-31+base.I32_clz(ac)
*_u8(a,uint32(j-F))=uint8(a0)
a9=ac<<(uint(a0)%32)-g
*_u16(a,uint32(j-4))=uint16(a9)
a1=2
ba=int32(*_u8(a,uint32(l8+ab)))
*_u8(a,uint32(j-a1))=uint8(ba)
bb= *_i32(a,uint32(l7+ab<<(uint(a1)%32)))
*_i32(a,uint32(j))=bb
a2=aY-F
if a2!=0{j=j+8
aY=a2
goto B
}
*_i32(a,uint32(l1))=l0
d=ak
goto a
f:if l10==0{goto C
}
H=0
if l11==H{d=H
goto a
}
if uint32(l12)<25{d=H
goto a
}
ae=int32(uint32(int32(8)<<(uint(l4)%32))>>6)
D:af=ae-8
if af!=0{ae=af
goto D
}
ag=0
ah=ag
E:ai=ah- -64
if ai!=64{ah=ai
goto E
}
d=ag
goto a
d:if l6==0{goto F
}
G=int32(*_u8(a,uint32(l5)))
if uint32(l3)<uint32(G){goto G
}
a4=int32(*_u8(a,uint32(G+l8)))
ad=0
*_u8(a,uint32(l0)+11)=uint8(ad)
*_u8(a,uint32(l0)+10)=uint8(a4)
*_u16(a,uint32(l0)+8)=uint16(ad)
*_i32(a,uint32(l1))=l0
a5= *_i32(a,uint32(l7+G<<2))
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+12)=a5
d=1
goto a
F:d= -72
goto a
G:d= -20
goto a
C:d= -20
goto a
t:aR=3
W=int32(uint32(g)>>(uint(aR)%32))+int32(uint32(g)>>1)+aR
aS=0
C=aS
i=aS
H:D=int32(*_i16(a,uint32(b+i<<1)))
if D<=0{aa=C
goto c
}
if D!=1{goto I
}
Y=C
J: *_i32(a,uint32(f+Y<<3)+4)=i
aX=Y
K:Z=(aX+W)&e
if uint32(n)<uint32(Z){aX=Z
goto K
}
aa=Z
c:if l!=i{C=aa
i=i+1
goto H
}
goto A
g: *_i32(a,uint32(l0)+4)=k
*_i32(a,uint32(l0))=1
goto y
h:y=e
z=al
Q=q
goto q
j: *_i32(a,uint32(f+s<<3)+4)=u
am=1
v=s-am
ao=am
L=J
goto m
k:an=J
goto l
n:if base.I32_extend16_s(N)<I{goto L
}
ap=0
M:w=v
aq=N
x=ap
goto o
L:ap=L
goto M
r:if base.I32_extend16_s(R)<I{goto N
}
at=0
O:av=R
aw=y
ax=at
goto s
N:at=Q
goto O
v:T=0
aE=aC&1073741816
P:h=T+(l13+o)
*_i64(a,uint32(h+170))=c
*_i64(a,uint32(h+162))=c
*_i64(a,uint32(h+154))=c
*_i64(a,uint32(h+146))=c
*_i64(a,uint32(h+138))=c
*_i64(a,uint32(h+130))=c
*_i64(a,uint32(h+122))=c
*_i64(a,uint32(h+114))=c
aF=T- -64
aG=aE-8
if aG!=0{T=aF
aE=aG
goto P
}
if aD==0{goto b
}
aH=aF+8
goto w
I:X=C
aT=0
Q: *_i32(a,uint32(f+X<<3)+4)=i
aU=X
R:E=(aU+W)&e
if uint32(n)<uint32(E){aU=E
goto R
}
*_i32(a,uint32(f+E<<3)+4)=i
aV=E
S:p=(aV+W)&e
if uint32(n)<uint32(p){aV=p
goto S
}
aW=aT+2
if aW!=D&32766{X=p
aT=aW
goto Q
}
if D&1==0{aa=p
goto c
}
Y=p
goto J
}
func Fn15403(m*base.Module,l0 int32)int32{a:=m.M
var f,c,e,g,v,j,k,w,b,x,l,y,n,z,o,A int32
var B,p,C,D,E,F,d,q,r,G,H,s,I,J,K,L int32
var h,t,u int32
var i int64
f=0
if l0==f{goto e
}
c=l0
e=f
g=f
f:v= *_i32(a,uint32(c)+4)
if v!=18{goto b
}
j= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(c)+8)
w= *(*int32)(unsafe.Add(a,_consts[102]))
b=m.T0[w].(func(*base.Module,int32)int32)(m,24)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{goto b
}
i=0
*_i64(a,uint32(b))=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=18
if k!=0{goto g
}
h:if j==0{goto c
}
n=Fn15578(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(b)+12)=n
if n!=0{goto c
}
o= *_i32(a,uint32(b)+8)
if o==0{goto d
}
A= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[A].(func(*base.Module,int32))(m,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:p= *_i32(a,uint32(b)+12)
if p!=0{goto i
}
j:E= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[E].(func(*base.Module,int32))(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:if e==0{goto k
}
d=e
l:q= *_i32(a,uint32(d))
r= *_i32(a,uint32(d)+8)
if r!=0{goto m
}
n:s= *_i32(a,uint32(d)+12)
if s!=0{goto o
}
p:K= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[K].(func(*base.Module,int32))(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if q!=0{d=q
goto l
}
u=0
q:return u
e:return 0
c:if g!=0{goto r
}
h=b
s:t= *_i32(a,uint32(c))
if t!=0{c=t
e=h
g=b
goto f
}
u=h
goto q
a:return 0
g:l=Fn15578(m,k)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+8)=l
if l==0{goto d
}
goto h
i:C= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[C].(func(*base.Module,int32))(m,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto j
k:return 0
m:G= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[G].(func(*base.Module,int32))(m,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto n
o:I= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[I].(func(*base.Module,int32))(m,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto p
r: *_i32(a,uint32(g))=b
h=e
goto s
}
func Fn15595(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,k,l,n,g,o,e,p,h,q,r,i,s,j int32
var t,f int32
if l0==0{goto c
}
if l1==0{goto c
}
b=int32(*_i8(a,uint32(l0)))
c=b&255
d= *_i32(a,uint32(l1))
if 0<=b{goto e
}
if d<2{goto a
}
k=int32(*_i8(a,uint32(l0)+1))
if-65<k{goto a
}
if uint32(b)<=4294967263{goto f
}
if d==2{goto a
}
n=int32(*_i8(a,uint32(l0)+2))
if-65<n{goto a
}
if uint32(b)<=4294967279{goto g
}
if uint32(d)<4{goto a
}
q=int32(*_i8(a,uint32(l0)+3))
if-65<q{goto a
}
*_i32(a,uint32(l1))=4
r=int32(*_u8(a,uint32(l0)+1))
i=c<<18&1835008|r&63<<12
if uint32(i-1114112)<4293918720{goto a
}
s=int32(*_u8(a,uint32(l0)+3))
j=63
t=int32(*_u8(a,uint32(l0)+2))
return s&j|t&j<<6|i
b:return f
d:f= -1
goto b
a: *_i32(a,uint32(l1))=0
goto d
c:if l1==0{goto d
}
goto a
e:if d<=0{goto a
}
*_i32(a,uint32(l1))=1
return c
f:if uint32(b)<4294967234{goto a
}
*_i32(a,uint32(l1))=2
l=int32(*_u8(a,uint32(l0)+1))
return c<<6&1984|l&63
g: *_i32(a,uint32(l1))=3
g=c<<12&61440
o=int32(*_u8(a,uint32(l0)+1))
e=g|o&63<<6
if uint32(e)<2048{goto a
}
p=int32(*_u8(a,uint32(l0)+2))
h=e|p&63
if uint32(e)<55296{f=h
goto b
}
if uint32(g)<57344{goto a
}
f=h
goto b
}
func Fn15751(m*base.Module,l0 int32){a:=m.M
var v,w,x,f,y,z,g,h,c,i,j,A,b,k,B,C int32
var l,D,E,F,G,H,d,n,I,o,J,K,p,L,q,e int32
var r,N,O,P,s,Q,R,t,S,T,u,U,V,W,X,Y int32
v=m.G0
w=m.G4
if v-w<65536{goto c
}
x=m.G0
m.G0=x-32
f= *_i32(a,uint32(l0))
if f!=0{goto d
}
e:g= *_i32(a,uint32(l0)+56)
if g!=0{goto f
}
g:p= *_i32(a,uint32(l0)+44)
if p!=0{goto h
}
i:u= *_i32(a,uint32(l0)+68)
if u!=0{goto j
}
b:W= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[W].(func(*base.Module,int32))(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=m.G0
m.G0=Y+32
return
c:base.Wasm_trap_unreachable()
for{}
d:y= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[y].(func(*base.Module,int32))(m,f)
a=m.M
z=m.ExcPending
if z==0{goto e
}
a:return
f:h= *_i32(a,uint32(l0)+52)
if 0<h{goto k
}
o=g
l:J= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[J].(func(*base.Module,int32))(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto g
k:c=0
i=h
j=0
m:A= *_i32(a,uint32(l0)+56)
b= *_i32(a,uint32(A+c))
if b!=0{goto n
}
d=i
o:n=j+1
if n<d{c=c+4
i=d
j=n
goto m
}
I= *_i32(a,uint32(l0)+56)
o=I
goto l
n:k= *_i32(a,uint32(b)+28)
if k!=0{goto p
}
q:l= *_i32(a,uint32(b)+40)
if l!=0{goto r
}
s:F= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[F].(func(*base.Module,int32))(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+52)
d=H
goto o
p:B= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[B].(func(*base.Module,int32))(m,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto q
r:D= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[D].(func(*base.Module,int32))(m,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto s
h:L= *_i32(a,uint32(l0)+40)
if 0<L{goto t
}
t=p
u:S= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[S].(func(*base.Module,int32))(m,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto i
t:q=0
e=q
r=q
v:N= *_i32(a,uint32(l0)+44)
O= *_i32(a,uint32(N+e))
Fn15757(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
s=r+1
Q= *_i32(a,uint32(l0)+40)
if s<Q{e=e+4
r=s
goto v
}
R= *_i32(a,uint32(l0)+44)
t=R
goto u
j:U= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[U].(func(*base.Module,int32))(m,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
goto b
}
func Fn15759(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,e,f,s,g,h,o,t,c,u,v,w,x,y,i int32
var p,d,q,z,j,A,r,B,k,b,C int32
l=0
if l1<=255{goto f
}
if uint32(l1)<55296{goto b
}
if uint32(l1-57344)<8190{goto b
}
if uint32(l1-65536)<=1048575{goto b
}
return-1
g:C= *_i32(a,uint32(l0)+32)
return base.B2i32(l1==C)
a:return b
b:e= *_i32(a,uint32(l0)+4)
if uint32(e-100)<37{goto d
}
switch e-1{case 0,3,4:b= -1
goto a
case 1:goto g
case 2:goto h
case 5,6,7,8,9,10,11,12,13,14,15:goto d
default:k=l
}
e:b=k
goto a
f:if 31<l1{goto b
}
n= -1
if 13<uint32(l1){b=n
goto a
}
if int32(1)<<(uint(l1)%32)&9728==0{b=n
goto a
}
goto b
d:j=0
A= *_i32(a,uint32(l0)+20)
r=Fn15789(m,e,l1,j,j,A)
a=m.M
B= *_i32(a,uint32(l0)+28)
if B==j{k=r
goto e
}
k=base.B2i32(r==0)
goto e
h:f=0
s= *_i32(a,uint32(l0)+52)
if s<=f{b=f
goto a
}
g=f
h=0
o=l
i:t= *_i32(a,uint32(l0)+56)
c= *_i32(a,uint32(t+h))
u= *_i32(a,uint32(c))
v= *_i32(a,uint32(c)+4)
w= *_i32(a,uint32(c)+8)
x= *_i32(a,uint32(c)+12)
y= *_i32(a,uint32(c)+16)
i=Fn15789(m,v,l1,w,x,y)
a=m.M
switch u{case 0:goto j
default:case 2:goto k
}
if i==0{d=1
goto c
}
return 0
l:b=d
goto a
c:q=o+1
z= *_i32(a,uint32(l0)+52)
if q<z{g=d
h=h+4
o=q
goto i
}
goto l
j:if i!=0{goto m
}
p=g
n:d=p
goto c
k:if i==0{d=g
goto c
}
return 0
m:p=1
goto n
}
func Fn15839(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,p,c,q,d,r,f,s,g,t,u,v,h,w,x int32
var y,z,A,B,C,e,D,i,j,E,k,F,G,H,I,J int32
var K,L,N,b,l,O int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
if l1!=0{goto e
}
c:O=m.G0
m.G0=O+32
return
d:base.Wasm_trap_unreachable()
for{}
e:if l0!=0{goto f
}
g:w= *_i32(a,uint32(l1)+8)
x= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[x].(func(*base.Module,int32))(m,w)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[z].(func(*base.Module,int32))(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
b:l= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=l+1
*_i32(a,uint32(b+l<<2))=l1
goto c
h:B= *_i32(a,uint32(l0)+72)
C= *_i32(a,uint32(l0)+76)
if B<C{b=c
goto b
}
e=Fn15576(m,c,4,l0+76,40)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e==0{goto i
}
*_i32(a,uint32(l0)+80)=e
b=e
goto b
f:c= *_i32(a,uint32(l0)+80)
if c!=0{goto h
}
*_i64(a,uint32(l0)+72)=171798691840
q= *(*int32)(unsafe.Add(a,_consts[102]))
d=m.T0[q].(func(*base.Module,int32)int32)(m,160)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+80)=d
if d!=0{b=d
goto b
}
f= *_i32(a,uint32(l0)+12)
if f==0{goto j
}
g=0
k:t= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=t+1
u= *_i32(a,uint32(l0))
Fn15147(m,f,g,u,19,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h= *_i32(a,uint32(l0)+80)
if h!=0{b=h
goto b
}
goto g
a:return
j:s= *_i32(a,uint32(l0)+4)
g=s
goto k
i:i=0
j= *_i32(a,uint32(l0)+12)
if j==i{goto l
}
k=i
m:F= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=F+1
G= *_i32(a,uint32(l0))
Fn15147(m,j,k,G,19,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1)+8)
J= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[J].(func(*base.Module,int32))(m,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[L].(func(*base.Module,int32))(m,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto c
l:E= *_i32(a,uint32(l0)+4)
k=E
goto m
}
func Fn15925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,f,g,h,i,j,k,c,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L int32
d= *(*int32)(unsafe.Add(a,_consts[102]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,76)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if b==0{goto d
}
base.MemoryFill(m,b+4,int32(0),int32(72))
*_i32(a,uint32(b)+52)=l3
*_i32(a,uint32(b))=15
*_i32(a,uint32(b)+56)=l2
*_i32(a,uint32(b)+8)=l1
k= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(k)+16)
if l4!=0{goto e
}
v=Fn15932(m,c+48,10,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if 0<=v{goto b
}
*_i32(a,uint32(l0)+16)=2
x= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=x+1
y= *_i32(a,uint32(l0)+24)
z= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(l0)+4)
Fn15147(m,y,z,A,16,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[C].(func(*base.Module,int32))(m,b)
a=m.M
D=m.ExcPending
if D==0{return 0
}
a:return 0
d: *_i32(a,uint32(l0)+16)=2
f= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=f+1
g= *_i32(a,uint32(l0)+24)
h= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+4)
Fn15147(m,g,h,i,16,0)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return 0
b:E= *_i32(a,uint32(l0)+28)
F=Fn15932(m,E+20,10,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<0{goto f
}
c:return b
e:l=Fn15932(m,c+44,5,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if 0<=l{goto b
}
*_i32(a,uint32(l0)+16)=2
o= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=o+1
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+4)
Fn15147(m,p,q,r,16,0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[t].(func(*base.Module,int32))(m,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
f: *_i32(a,uint32(l0)+16)=2
H= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=H+1
I= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+8)
K= *_i32(a,uint32(l0)+4)
Fn15147(m,I,J,K,16,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
goto c
}
func Fn16010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,L,b,l,n,o,w,N,x,d,y,p,q,z,O,A int32
var h,P,Q,B,i,R,r,s,t,C,S,D,e,E,f,T int32
var U,F,V,G,W,u,g,X,H,Y,Z,aa,ab,I,ac,J int32
var ad,v,j,ae,K,af,ag,c int32
k=0
L=m.G0
b=L-16
m.G0=b
l= *_i32(a,uint32(l0)+112)
if l==l3{goto f
}
if l==0{goto g
}
if l3==0{goto h
}
n=l
o=l3
i:w=int32(*_u8(a,uint32(n)))
N=int32(*_u8(a,uint32(o)))
if w!=N{goto j
}
x=1
if w!=0{n=n+x
o=o+x
goto i
}
d=1
c:if d!=0{c=k
goto b
}
y=9151943
if y==l3{goto k
}
if l3==0{goto l
}
p=y
q=l3
m:z=int32(*_u8(a,uint32(p)))
O=int32(*_u8(a,uint32(q)))
if z!=O{goto n
}
A=1
if z!=0{p=p+A
q=q+A
goto m
}
h=1
e:if h!=0{c=k
goto b
}
P= *_i32(a,uint32(l0)+28)
Q= *_i32(a,uint32(P)+16)
B= *_i32(a,uint32(Q)+24)
if B!=0{goto o
}
p:if l2!=0{goto q
}
f=l1
r:if l3==0{goto s
}
*_i32(a,uint32(b)+12)=0
Fn15903(m,b+12,l0,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+12)
I=Fn15592(m,ab,8490692)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+12)=I
J=Fn15592(m,I,9822789)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+12)=J
v=3004
j=0
Fn15894(m,l0,2,v,f,j,J,l3,j,j,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
K= *_i32(a,uint32(b)+12)
if K==0{c=v
goto b
}
af= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[af].(func(*base.Module,int32))(m,K)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=v
b:m.G0=b+16
return c
f:d=1
goto c
g:d=0
goto c
h:d=0
goto c
j:d=0
goto c
k:h=1
goto e
l:h=0
goto e
n:h=0
goto e
o:i=B
t:R= *_i32(a,uint32(i)+4)
if uint32(R)<=1{goto u
}
v:E= *_i32(a,uint32(i))
if E!=0{i=E
goto t
}
goto p
u:r= *_i32(a,uint32(i)+8)
if l3==r{goto w
}
if l3==0{goto x
}
if r==0{goto y
}
s=l3
t=r
z:C=int32(*_u8(a,uint32(s)))
S=int32(*_u8(a,uint32(t)))
if C!=S{goto A
}
D=1
if C!=0{s=s+D
t=t+D
goto z
}
e=1
d:if e!=0{c=k
goto b
}
goto v
w:e=1
goto d
x:e=0
goto d
y:e=0
goto d
A:e=0
goto d
q:f=l2
goto r
s: *_i32(a,uint32(b)+8)=0
Fn15903(m,b+8,l0,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+8)
F=Fn15592(m,U,8490574)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+8)=F
G=Fn15592(m,F,9822789)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+8)=G
u=3004
g=0
Fn15894(m,l0,2,u,f,g,G,g,g,g,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
H= *_i32(a,uint32(b)+8)
if H==0{c=u
goto b
}
Y= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[Y].(func(*base.Module,int32))(m,H)
a=m.M
Z=m.ExcPending
if Z==0{c=u
goto b
}
a:return 0
}
func Fn16141(m*base.Module,l0 int32){a:=m.M
var i,v,w,x,c,j,d,e,k,y,l,n,z,A,B,b int32
var o,C,p,D,f,q,E,g,h,F,G,H,I,r,J,K int32
var s,L,t,N,O,u,P,Q,R,S,T int32
i=0
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
m.G0=x-32
if l0!=0{goto g
}
h:T=m.G0
m.G0=T+32
return
f:base.Wasm_trap_unreachable()
for{}
g:c= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+20)
if j!=0{goto i
}
if c<=0{goto b
}
f=28
q=i
j:E= *_i32(a,uint32(l0)+8)
g=E+f
h= *_i32(a,uint32(g-4))
if h==0{goto c
}
F= *_i32(a,uint32(g-28))
if F==11{goto k
}
H= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[H].(func(*base.Module,int32))(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:r= *_i32(a,uint32(g))
if r!=0{goto l
}
m:s=q+1
L= *_i32(a,uint32(l0))
if s<L{f=f+40
q=s
goto j
}
b:t= *_i32(a,uint32(l0)+8)
if t!=0{goto n
}
o:u= *_i32(a,uint32(l0)+16)
if u!=0{goto p
}
d:R= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[R].(func(*base.Module,int32))(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto h
i:if 0<c{goto q
}
p=j
r:Fn15097(m,p)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
q:d=24
e=c
k=i
s:y= *_i32(a,uint32(l0)+8)
l=y+d
n= *_i32(a,uint32(l))
if n==0{b=e
goto e
}
z= *_i32(a,uint32(l-24))
if z!=11{b=e
goto e
}
Fn16142(m,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0))
b=B
e:o=k+1
if o<b{d=d+40
e=b
k=o
goto s
}
C= *_i32(a,uint32(l0)+20)
p=C
goto r
a:return
k:Fn16142(m,h)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto c
l:J= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[J].(func(*base.Module,int32))(m,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto m
n:N= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[N].(func(*base.Module,int32))(m,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto o
p:P= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[P].(func(*base.Module,int32))(m,u)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto d
goto d
}
func Fn16199(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,d,f,o,B,g,C,D,h,E,v,p,q,w,F int32
var x,i,G,H,I,J,r,K,j,s,L,k,N,l,O,y int32
var t,u,z,P,A,n,Q,b int32
c=0
if l0==c{b=c
goto a
}
e= *_i32(a,uint32(l0)+12)
if e==0{b=c
goto a
}
if l1==0{goto f
}
r= *_i32(a,uint32(e))
K= *_i32(a,uint32(r)+12)
if K==l1{goto g
}
if r==l1{b=c
goto a
}
j= *_i32(a,uint32(l1)+4)
if 20<uint32(j){b=c
goto a
}
if int32(1)<<(uint(j)%32)&1823226!=0{goto h
}
if j==2{goto e
}
if j!=18{b=c
goto a
}
s= *_i32(a,uint32(l1))
if s==0{goto b
}
L= *_i32(a,uint32(s)+4)
if L!=18{b=s
goto a
}
b:return 0
a:return b
e:Q= *_i32(a,uint32(l1)+20)
b=Q
goto a
h:k= *_i32(a,uint32(l1)+20)
if k==0{b=c
goto a
}
N= *_i32(a,uint32(k)+4)
if N!=1{goto i
}
l= *_i32(a,uint32(k)+8)
O=int32(*_u8(a,uint32(l)))
if O==32{b=c
goto a
}
y=8497660
if l==y{goto j
}
if l==0{goto k
}
t=l
u=y
l:z=int32(*_u8(a,uint32(t)))
P=int32(*_u8(a,uint32(u)))
if z!=P{goto m
}
A=1
if z!=0{t=t+A
u=u+A
goto l
}
n=1
c:if n!=0{b=c
goto a
}
goto e
f:d= *_i32(a,uint32(e)+4)
if d==0{b=c
goto a
}
f= *_i32(a,uint32(d)+4)
if 20<uint32(f){b=c
goto a
}
if int32(1)<<(uint(f)%32)&1823226==0{goto n
}
g= *_i32(a,uint32(d)+20)
if g==0{goto o
}
D= *_i32(a,uint32(g)+4)
if D!=1{goto p
}
h= *_i32(a,uint32(g)+8)
E=int32(*_u8(a,uint32(h)))
if E==32{b=c
goto a
}
v=8497660
if h==v{goto q
}
if h==0{goto r
}
p=h
q=v
s:w=int32(*_u8(a,uint32(p)))
F=int32(*_u8(a,uint32(q)))
if w!=F{goto t
}
x=1
if w!=0{p=p+x
q=q+x
goto s
}
i=1
d:if i!=0{b=c
goto a
}
G= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(G)+4)
I= *_i32(a,uint32(H)+20)
return I
u:J= *_i32(a,uint32(d)+20)
return J
n:if f==2{goto u
}
if f!=18{b=c
goto a
}
o= *_i32(a,uint32(d))
if o==0{goto b
}
B= *_i32(a,uint32(o)+4)
if B==18{goto b
}
b=o
goto a
o:C= *_i32(a,uint32(e))
return C
p:return g
q:i=1
goto d
r:i=0
goto d
t:i=0
goto d
g:return r
i:return k
j:n=1
goto c
k:n=0
goto c
m:n=0
goto c
}
func Fn16416(m*base.Module,l0 int32)int32{a:=m.M
var b,r,s,d,e,t,f,g,h,u,i,v,j,w,x,k int32
var l,y,c,n,z,A,o,p,q,B,C int32
var D int64
if l0==0{goto c
}
b=Fn18827(m,56,9127954,82)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if b==0{goto c
}
s=int32(*_u16(a,uint32(l0)))
*_u16(a,uint32(b))=uint16(s)
d= *_i32(a,uint32(l0)+4)
if d!=0{goto d
}
e:f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=f
g= *_i32(a,uint32(l0)+12)
if g!=0{goto f
}
g:i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=i
v= *_i32(a,uint32(l0)+20)
j=Fn18843(m,v,i*6,9127954,98)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(b)+20)=j
if j==0{goto b
}
x=int32(*_u16(a,uint32(l0)+24))
*_u16(a,uint32(b)+24)=uint16(x)
k= *_i32(a,uint32(l0)+28)
if k!=0{goto h
}
i:D= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=D
c= *_i32(a,uint32(l0)+40)
if c!=0{goto j
}
k:A= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+44)=A
o= *_i32(a,uint32(l0)+52)
if o==0{goto l
}
p= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+48)=p
q=Fn18843(m,o,p,9127954,118)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+52)=q
if q==0{goto b
}
return b
c:return 0
a:return 0
b:Fn16413(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
d:e=Fn18840(m,d,9127954,87)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(b)+4)=e
if e==0{goto b
}
goto e
f:h=Fn18843(m,g,f,9127954,93)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+12)=h
if h==0{goto b
}
goto g
h:l=Fn19433(m,k,10589,10586)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(b)+28)=l
if l==0{goto b
}
goto i
j:n= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=n+1
if base.B2i32(0<n)==0{goto b
}
z= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+40)=z
goto k
l:return b
}
func Fn16626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,e,d,h,i,j,v,w,c,k,x,l,y,z,A,B int32
var C,f,n,D,E,o,F,p,b,q,r,s,t,G,H,u int32
var I int32
var J int64
g=0
if l3==g{goto c
}
e=l2
d=g
h=g
e:i= *_i32(a,uint32(l0)+4)
j= *_i32(a,uint32(i)+960)
if j==0{goto f
}
v= *_i32(a,uint32(i)+968)
w=int32(*_u16(a,uint32(e)))
c=v
k=j
g:x=int32(*_u16(a,uint32(c+8)))
if x==w{goto h
}
l=k-1
if l!=0{c=c+60
k=l
goto g
}
b=d
a:q=h+1
if l3!=q{goto i
}
if b!=0{return 1
}
c:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
Fn17929(m,9134275,3594,8576773)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
u=0
Fn17930(m,20,118,u,u)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
return 0
d:e=e+2
d=s
h=t
goto e
j:r=h+1
if r==l3{goto c
}
s=0
t=r
goto d
f:b=d
goto a
h:y= *_i32(a,uint32(c+36))
if y==0{goto k
}
z=Fn16612(m,l0,c)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{goto l
}
J=int64(*_u16(a,uint32(e)))
B=Fn18870(m,l1,J,2)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{goto m
}
f=1
if d!=0{b=f
goto a
}
n= *_i32(a,uint32(l0)+12)
D= *_i32(a,uint32(n)+116)
E=int32(*_u8(a,uint32(D)+40))
if E&8!=0{b=f
goto a
}
o= *_i32(a,uint32(n))
if o<772{b=f
goto a
}
if o==65536{b=f
goto a
}
F= *_i32(a,uint32(c+20))
if F==6{goto j
}
p= *_i32(a,uint32(c+12))
b=base.B2i32(p!=64)&base.B2i32(p!=675)
goto a
k:b=d
goto a
b:return 0
l:b=d
goto a
m:return 0
i:s=b
t=q
goto d
}
func Fn16913(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,g,b,h,i,j,k,c,d int32
e= *_i32(a,uint32(l0)+116)
switch e-13{case 0:goto b
case 1:goto c
default:case 3:goto d
case 4:goto e
case 5:goto f
case 6:goto g
case 7:goto h
case 34:goto i
case 38:goto j
case 39:goto k
}
Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9121391,953,8964025)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=0
Fn16899(m,l0,80,236,b,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
i: *_i32(a,uint32(l2))=24
*_i32(a,uint32(l1))=10890
return 1
h: *_i32(a,uint32(l2))=20
*_i32(a,uint32(l1))=10889
return 1
g: *_i32(a,uint32(l2))=67
*_i32(a,uint32(l1))=10888
return 1
e: *_i32(a,uint32(l2))=15
*_i32(a,uint32(l1))=10887
return 1
d: *_i32(a,uint32(l2))=16
*_i32(a,uint32(l1))=10886
return 1
c: *_i32(a,uint32(l2))=11
*_i32(a,uint32(l1))=10885
return 1
j: *_i32(a,uint32(l2))= -1
*_i32(a,uint32(l1))=0
return 1
k: *_i32(a,uint32(l2))=5
*_i32(a,uint32(l1))=10884
return 1
b:d=1
*_i32(a,uint32(l2))=d
*_i32(a,uint32(l1))=10883
return d
f:i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(i)+116)
k= *_i32(a,uint32(j)+40)
*_i32(a,uint32(l2))=257
if k&8!=0{goto l
}
c=10882
m: *_i32(a,uint32(l1))=c
return 1
a:return 0
l:c=10881
goto m
}
func Fn16963(m*base.Module,l0 int32)int32{a:=m.M
var o,E,F,p,q,G,i,r,s,d,f,j,e,k,t,u int32
var H,v,I,w,x,J,y,z,b,g,h,A,K,c,B,L int32
var N,O,P,C,D,l,n int32
o=0
E= *_i32(a,uint32(l0)+464)
if E!=0{goto h
}
i:p= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(p))
if q==65536{goto j
}
if q!=131071{goto k
}
i=24124560
l:r=191
s= *_i32(a,uint32(i))
if s==0{n=r
goto c
}
d=o
f=i+12
j=1
e=o
k=s
m:t= *_i32(a,uint32(f-8))
if t==0{goto n
}
u=m.T0[t].(func(*base.Module)int32)(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
v=Fn16939(m,l0,u)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
w=0
if base.B2i32(e==w)&j==w{goto o
}
if v==0{x=k
goto d
}
b=d
g=1
h=k
b:A= *_i32(a,uint32(f))
if A!=0{d=b
f=f+12
j=g
e=h
k=A
goto m
}
if b==0{n=r
goto c
}
K= *_i32(a,uint32(l0)+12)
c=b
B=K
p: *_i32(a,uint32(l0)+36)=c
L= *_i32(a,uint32(B)+116)
N=int32(*_u8(a,uint32(L)+40))
if N&8!=0{goto q
}
C=771
if C<=c{goto r
}
D=c
s:l=D
e: *_i32(a,uint32(l0)+2036)=l
f:n=0
c:return n
h:F= *_i32(a,uint32(l0)+596)
if F!=0{goto f
}
goto i
j:i=24124496
goto l
k:G= *_i32(a,uint32(l0)+36)
c=G
B=p
goto p
n:b=d
g=1
h=0
goto b
a:return 0
g:b=y
g=0
h=z
goto b
d:J= *_i32(a,uint32(u))
y=J
z=x
goto g
t:if j==0{y=d
z=e
goto g
}
x=e
goto d
o:if v==0{goto t
}
b=d
g=1
h=e
goto b
q:if c!=256{l=c
goto e
}
O=Fn16676(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{l=256
goto e
}
goto f
r:D=C
goto s
}
func Fn17219(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var s,t,u,b,j,k,l,v,w,n,x,d,o,e,y,z int32
var A,B,f,C,D,E,p,q,g,F,h,r,i,G,H,I int32
var J,c int32
s=m.G0
t=m.G4
if s-t<65536{goto d
}
u=m.G0
b=u-16
m.G0=b
*_i32(a,uint32(b)+12)=l2
j= -2
if l0==0{c=j
goto b
}
k= *_i32(a,uint32(l0)+4)
if k==0{goto c
}
if l1!=14{goto c
}
l= *_i32(a,uint32(k)+44)
if l!=0{goto e
}
c:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9133859,715,8785637)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n=0
Fn17930(m,32,121,n,n)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=j
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:d= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(l0)+8)
if o==0{goto f
}
if d==0{goto g
}
h:e=0
y=m.T0[d].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,6,b+12,e,14,e,1,e)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
f=y
i:if f<=0{c=f
goto b
}
C= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(C)+44)
E= *_i32(a,uint32(b)+12)
p=D
q=E
j:g=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,l0,14,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
h= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+8)
if r==0{goto k
}
if h==0{goto l
}
m:i=0
G=m.T0[h].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,134,b+12,i,14,i,g,i)
a=m.M
H=m.ExcPending
if H==0{c=G
goto b
}
a:return 0
g:A=m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,6,b+12,14,0,1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=A
goto i
f:if d!=0{goto h
}
p=l
q=l2
goto j
l:I=m.T0[r].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,134,b+12,14,0,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
goto b
k:if h!=0{goto m
}
c=g
goto b
}
func Fn17518(m*base.Module,l0 int32){a:=m.M
var H,b,q,I,r,d,n,h,J,K,L,i,s,N,t,u int32
var O,v,w,P,x,e,o,j,Q,R,S,k,T,y,z,U int32
var A,V,B,W,C,f,p,l,X,Y,Z,g,aa,ab,ac,D int32
var E,ad,F,G,ae,af,ag,c int32
H= *_i32(a,uint32(l0))
if 3<H{goto b
}
b= *_i32(a,uint32(l0)+4)
if b==0{goto c
}
q= *_i32(a,uint32(b))
if q==0{goto h
}
I= *_i32(a,uint32(q))
r=I
i:if 0<r{goto j
}
k:w= *_i32(a,uint32(b)+4)
if w==0{goto l
}
P= *_i32(a,uint32(w))
x=P
m:if x<=0{goto c
}
e=0
n:o= *_i32(a,uint32(b)+4)
j=0
if o==j{k=j
goto d
}
if e<0{k=j
goto d
}
Q= *_i32(a,uint32(o))
if Q<=e{k=j
goto d
}
R= *_i32(a,uint32(o)+4)
S= *_i32(a,uint32(R+e<<2))
k=S
d:T= *_i32(a,uint32(k))
if T!=1{goto o
}
c=4
a: *_i32(a,uint32(l0))=c
b:return
c:V= *_i32(a,uint32(l0))
if 2<V{goto b
}
B= *_i32(a,uint32(l0)+8)
if B==0{goto p
}
W= *_i32(a,uint32(B))
C=W
q:if 0<C{goto r
}
s:G=2
ae= *_i32(a,uint32(l0)+4)
if ae!=0{c=G
goto a
}
af= *_i32(a,uint32(l0)+16)
if af!=0{c=G
goto a
}
ag= *_i32(a,uint32(l0))
if ag==2{goto b
}
c=0
goto a
h:r= -1
goto i
j:d=0
t:n= *_i32(a,uint32(b))
h=0
if n==h{i=h
goto e
}
if d<0{i=h
goto e
}
J= *_i32(a,uint32(n))
if J<=d{i=h
goto e
}
K= *_i32(a,uint32(n)+4)
L= *_i32(a,uint32(K+d<<2))
i=L
e:s= *_i32(a,uint32(i))
switch s-3{case 0:goto u
case 1:c=s
goto a
default:}
g:t=d+1
u= *_i32(a,uint32(b))
if u==0{goto v
}
O= *_i32(a,uint32(u))
v=O
w:if t<v{d=t
goto t
}
goto k
u:N= *_i32(a,uint32(l0))
if 2<N{goto g
}
*_i32(a,uint32(l0))=3
goto g
v:v= -1
goto w
l:x= -1
goto m
o:y=e+1
z= *_i32(a,uint32(b)+4)
if z==0{goto x
}
U= *_i32(a,uint32(z))
A=U
y:if y<A{e=y
goto n
}
goto c
x:A= -1
goto y
z:c=3
goto a
p:C= -1
goto q
r:f=0
A:p= *_i32(a,uint32(l0)+8)
l=0
if p==l{g=l
goto f
}
if f<0{g=l
goto f
}
X= *_i32(a,uint32(p))
if X<=f{g=l
goto f
}
Y= *_i32(a,uint32(p)+4)
Z= *_i32(a,uint32(Y+f<<2))
g=Z
f:aa= *_i32(a,uint32(g)+8)
switch aa{case 0:goto B
default:case 3,4,5:goto z
}
C: *_i32(a,uint32(l0))=2
D:D=f+1
E= *_i32(a,uint32(l0)+8)
if E==0{goto E
}
ad= *_i32(a,uint32(E))
F=ad
F:if D<F{f=D
goto A
}
goto s
B:ab= *_i32(a,uint32(g)+4)
ac= *_i32(a,uint32(ab))
if ac==0{goto D
}
goto C
E:F= -1
goto F
}
func Fn17828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,aV,aW,aX,o,p,q,aY,X,aZ,r,h,Y,Z,aa,s int32
var ab,ac,t,u,ad,ae,v,w,af,x,y,ag,z,A,ah,ai int32
var aj,ak,al,am,an,ao,a0,B,ap,aq,C,ar,D,E,as,F int32
var G,at,H,I,au,av,J,a1,a2,a3,aw,a4,a5,ax,a6,a7 int32
var K,a8,b,ay,a9,c,ba,bb,bc,bd,be,bf,bg,az,bh,aA int32
var bi,bj,bk,bl,bm,bn,bo,bp,aB,aC,bq,br,bs,bt,f,aD int32
var aE,L,i,bu,g,aF,aG,aH,bv,bw,N,O,aI,aJ,aK,aL int32
var aM,j,k,e,aN,bx,aO,P,by,l,aP,n,Q,R,aQ,aR int32
var bz,bA,S,T,U,aS,bB,bC,V,bD,bE,aT,aU,bF,W,bG int32
d=0
aV=m.G0
aW=m.G4
if aV-aW<65536{goto l
}
aX=m.G0
m.G0=aX-32
o=0
p= *_i32(a,uint32(l1)+4)
q=p-1
aY=int32(*_u8(a,uint32(l1)+16))
if aY&4!=0{goto m
}
if p==0{goto n
}
a0= *_i32(a,uint32(l1))
B= *_i32(a,uint32(a0+q<<2))
ap=0
aq=16
C=int32(uint32(B)>>(uint(aq)%32))
if C!=0{goto o
}
ar=ap
p:if C!=0{goto q
}
D=B
r:E=int32(uint32(D)>>8)
if E!=0{goto s
}
as=0
t:if E!=0{goto u
}
F=D
v:G=int32(uint32(F)>>4)
if G!=0{goto w
}
at=0
x:if G!=0{goto y
}
H=F
z:I=int32(uint32(H)>>2)
if I!=0{goto A
}
au=0
B:if I!=0{goto C
}
av=H
D:J=q<<5|base.B2i32(B!=ap)|ar|as|at|au+base.B2i32(1<uint32(av))
e:if 3<=J{goto E
}
F:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9127565,151,8873553)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ax=0
Fn17930(m,16,103,ax,ax)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
W=0
f:bG=m.G0
m.G0=bG+32
return W
l:base.Wasm_trap_unreachable()
for{}
G:if l4!=0{b=l4
ay=d
goto g
}
a7= *_i32(a,uint32(l0)+104)
K=Fn17281(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if K!=0{b=K
ay=K
goto g
}
W=0
goto f
m:X= *_i32(a,uint32(l1)+8)
if 0<X{goto H
}
an=o
I:if p!=0{goto J
}
ao=0
K:J=ao
goto e
H:aZ= *_i32(a,uint32(l1))
r=aZ
h=q
Y=o
Z=X
aa=o
L:if h!=0{goto M
}
s= -1
N:ab=0
ac=16
t= *_i32(a,uint32(r))
u=int32(uint32(t)>>(uint(ac)%32))
if u!=0{goto O
}
ad=ab
P:ae=0
if u!=0{goto Q
}
v=t
R:w=int32(uint32(v)>>8)
if w!=0{goto S
}
af=ae
T:if w!=0{goto U
}
x=v
V:y=int32(uint32(x)>>4)
if y!=0{goto W
}
ag=0
X:if y!=0{goto Y
}
z=x
Z:A=int32(uint32(z)>>2)
if A!=0{goto aa
}
ah=0
ab:if A!=0{goto ac
}
ai=z
ad:if h!=0{goto ae
}
aj=ad|base.B2i32(t!=ae)|af|ag|ah+base.B2i32(1<uint32(ai))
af:ak=(s^-1)&32+Y+aj
al=1
am=Z-al
if am!=0{r=r+4
h=h-al
Y=ak
Z=am
aa=s
goto L
}
an=ak
goto I
M:s=aa
goto N
O:ad=ac
goto P
Q:v=u
goto R
S:af=8
goto T
U:x=w
goto V
W:ag=4
goto X
Y:z=y
goto Z
aa:ah=2
goto ab
ac:ai=A
goto ad
ae:aj=ab
goto af
J:ao=an
goto K
n:J=0
goto e
o:ar=aq
goto p
q:D=C
goto r
s:as=8
goto t
u:F=E
goto v
w:at=4
goto x
y:H=G
goto z
A:au=2
goto B
C:av=I
goto D
E:a1= *_i32(a,uint32(l1)+4)
if a1<=0{goto ag
}
a2= *_i32(a,uint32(l1))
a3= *_i32(a,uint32(a2))
aw=a3&1
ah:if aw!=0{goto G
}
goto F
ag:aw=0
goto ah
a:return 0
g:Fn17286(m,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c=Fn17288(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if c==0{e=d
goto b
}
bb= *_i32(a,uint32(l0)+40)
bc=Fn17312(m,bb,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{e=d
goto b
}
be= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(be)+12)=0
bf=Fn17352(m,c,l2,l1,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{e=d
goto b
}
az= *_i32(a,uint32(l0)+68)
bh= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(bh)+144)
if aA!=0{goto ai
}
bk=Fn17312(m,az,c)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{e=d
goto b
}
aj:bm= *_i32(a,uint32(l0)+72)
bn=Fn17352(m,bm,l3,l1,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{e=d
goto b
}
bp= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(bp)+144)
if aB!=0{goto ak
}
al:bs=Fn17397(m,c,3)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{e=d
goto b
}
f= *_i32(a,uint32(l0)+40)
if f!=0{goto am
}
aD=0
an:if aD==0{goto ao
}
L= *_i32(a,uint32(c)+12)
if L!=0{goto ap
}
i=1
aq:bu= *_i32(a,uint32(f)+12)
if L!=bu{j=i
goto c
}
g= *_i32(a,uint32(c)+4)
aF= *_i32(a,uint32(f)+4)
if aF<g{j=i
goto c
}
if L!=0{goto ar
}
aG= -1
as:if g<aF{goto h
}
if g<=0{goto at
}
aH=g<<2-4
bv= *_i32(a,uint32(c))
bw= *_i32(a,uint32(f))
N=aH+bv
O=bw+aH
aI=g+1
au:aJ= *_i32(a,uint32(N))
aK= *_i32(a,uint32(O))
if uint32(aK)<uint32(aJ){j=i
goto c
}
if uint32(aJ)<uint32(aK){goto h
}
aL=4
aM=aI-1
if 2<=aM{N=N-aL
O=O-aL
aI=aM
goto au
}
k=0
d: *_i32(a,uint32(l0)+76)=base.B2i32(k==0)
e=1
b:if b!=0{goto av
}
i:Fn17285(m,ay)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
W=e
goto f
ai:bi=m.T0[aA].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,az,c,b)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto aj
}
e=d
goto b
ak:aC= *_i32(a,uint32(l0)+72)
bq=m.T0[aB].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,aC,aC,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{e=d
goto b
}
goto al
am:aD=c
goto an
ao:if c!=0{goto aw
}
aE=base.B2i32(f!=0)
ax:k=aE
goto d
aw:aE= -1
goto ax
ap:i= -1
goto aq
c:k=j
goto d
ar:aG=1
goto as
h:j=aG
goto c
at:k=0
goto d
av:aN= *_i32(a,uint32(b)+36)
if aN!=0{goto ay
}
bx= *_i32(a,uint32(b)+24)
aO=bx-1
*_i32(a,uint32(b)+24)=aO
P= *_i32(a,uint32(b)+32)
by= *_i32(a,uint32(b)+20)
l= *_i32(a,uint32(by+aO<<2))
if uint32(P)<=uint32(l){goto j
}
aP= *_i32(a,uint32(b)+12)
n=P-l
*_i32(a,uint32(b)+12)=aP-n
Q=1
R=(aP-Q)&15
if n&Q==0{S=n
T=R
goto k
}
aQ=1
aR=n-aQ
if R!=0{S=aR
T=R-aQ
goto k
}
bz= *_i32(a,uint32(b)+4)
bA= *_i32(a,uint32(bz)+320)
*_i32(a,uint32(b)+4)=bA
S=aR
T=15
k:if P==l+Q{goto j
}
U=T
aS=S
az:if U==0{goto aA
}
V=U-1
aB:if V!=0{goto aC
}
bD= *_i32(a,uint32(b)+4)
bE= *_i32(a,uint32(bD)+320)
*_i32(a,uint32(b)+4)=bE
aT=15
aD:aU=aS-2
if aU!=0{U=aT
aS=aU
goto az
}
j: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=l
goto i
ay: *_i32(a,uint32(b)+36)=aN-1
goto i
aA:bB= *_i32(a,uint32(b)+4)
bC= *_i32(a,uint32(bB)+320)
*_i32(a,uint32(b)+4)=bC
V=15
goto aB
aC:aT=V-1
goto aD
}
func Fn18163(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,b,bm,bn,bo,bp,bq,br,i,n,o,p,bs,aj,bt,q int32
var j,ak,al,am,r,an,ao,s,t,ap,aq,u,v,ar,w,x int32
var as,y,z,at,au,av,aw,ax,ay,az,aA,bu,A,aB,aC,B int32
var aD,C,D,aE,E,F,aF,G,H,aG,aH,I,bv,aI,bw,bx int32
var c,J,K,by,aJ,bz,L,k,aK,aL,aM,N,aN,aO,O,P int32
var aP,aQ,Q,R,aR,S,T,aS,U,V,aT,aU,aV,aW,aX,aY int32
var aZ,a0,bA,W,a1,a2,X,a3,Y,Z,a4,aa,ab,a5,ac,ad int32
var a6,a7,ae,a8,d,bB,bC,a9,bD,bE,ba,af,e,bb,bc,bd int32
var bF,be,ag,f,ah,bf,bg,bG,bH,bh,bi,bj,bk,bl,l,bI int32
var bJ,ai,bK,g int32
h=m.G0
b=h+ -64
m.G0=b
if l2==0{goto g
}
bm= *_i32(a,uint32(l2)+12)
bn=Fn17217(m,l0,l3,128)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto h
}
bp= *_i32(a,uint32(l2)+4)
if bp==0{goto i
}
if bm!=0{goto j
}
i=9844351
k:n=0
o= *_i32(a,uint32(l2)+4)
p=o-1
bs=int32(*_u8(a,uint32(l2)+16))
if bs&4!=0{goto l
}
if o==0{goto m
}
bu= *_i32(a,uint32(l2))
A= *_i32(a,uint32(bu+p<<2))
aB=0
aC=16
B=int32(uint32(A)>>(uint(aC)%32))
if B!=0{goto n
}
aD=aB
o:if B!=0{goto p
}
C=A
q:D=int32(uint32(C)>>8)
if D!=0{goto r
}
aE=0
s:if D!=0{goto t
}
E=C
u:F=int32(uint32(E)>>4)
if F!=0{goto v
}
aF=0
w:if F!=0{goto x
}
G=E
y:H=int32(uint32(G)>>2)
if H!=0{goto z
}
aG=0
A:if H!=0{goto B
}
aH=G
C:I=p<<5|base.B2i32(A!=aB)|aD|aE|aF|aG+base.B2i32(1<uint32(aH))
d:if I<=32{goto D
}
c=0
J= *_i32(a,uint32(l2)+4)
K=J-1
by=int32(*_u8(a,uint32(l2)+16))
if by&4!=0{goto E
}
if J==0{goto F
}
bA= *_i32(a,uint32(l2))
W= *_i32(a,uint32(bA+K<<2))
a1=0
a2=16
X=int32(uint32(W)>>(uint(a2)%32))
if X!=0{goto G
}
a3=a1
H:if X!=0{goto I
}
Y=W
J:Z=int32(uint32(Y)>>8)
if Z!=0{goto K
}
a4=0
L:if Z!=0{goto M
}
aa=Y
N:ab=int32(uint32(aa)>>4)
if ab!=0{goto O
}
a5=0
P:if ab!=0{goto Q
}
ac=aa
R:ad=int32(uint32(ac)>>2)
if ad!=0{goto S
}
a6=0
T:if ad!=0{goto U
}
a7=ac
V:ae=K<<5|base.B2i32(W!=a1)|a3|a4|a5|a6+base.B2i32(1<uint32(a7))
e:a8=base.I32_div_s(ae+7,int32(8))
d=Fn18826(m,a8,9118603,75)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if d==0{ai=c
goto f
}
*_i32(a,uint32(b)+32)=l1
bC=int32(*_u8(a,uint32(i)))
if bC==45{goto W
}
a9=9844351
X: *_i32(a,uint32(b)+36)=a9
bD=Fn17237(m,l0,9732810,h+-32)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD<=0{ai=c
goto f
}
ba=0
af=Fn17304(m,l2)
a=m.M
e=base.I32_div_s(af+7,int32(8))
bb= *_i32(a,uint32(l2)+8)
if bb==ba{goto Y
}
if uint32(af+14)<15{goto Z
}
bc=1
bd=0
bF= *_i32(a,uint32(l2)+4)
be=2
ag=bd-bF<<(uint(be)%32)
f=bd
ah=e
bf=ba
aa:bg=31
bG= *_i32(a,uint32(l2))
bH= *_i32(a,uint32(bG+f&-4))
bh=255
bi=ag>>(uint(bg)%32)&int32(uint32(bH)>>(uint(f<<3)%32))&bh
bj=bi+bf
*_u8(a,uint32(ah+(d-bc)))=uint8(bj)
bk=1
bl=ah-bk
if bl!=0{ag=ag+bk
f=int32(uint32(f+(bc-bb<<(uint(be)%32)))>>(uint(bg)%32))+f
ah=bl
bf=base.B2i32(uint32(bj&bh)<uint32(bi))
goto aa
}
ab:l=e
c:bI=Fn18162(m,l0,d,l,l3+4)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ai=bI
f:Fn18831(m,d,a8,9118603,88)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
g=ai
b:m.G0=b- -64
return g
g:g=1
goto b
a:return 0
h:g=0
goto b
i: *_i32(a,uint32(b)+48)=l1
bq=Fn17237(m,l0,9793723,h+-16)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
g=base.B2i32(0<bq)
goto b
j:i=9510599
goto k
l:aj= *_i32(a,uint32(l2)+8)
if 0<aj{goto ac
}
az=n
ad:if o!=0{goto ae
}
aA=0
af:I=aA
goto d
ac:bt= *_i32(a,uint32(l2))
q=bt
j=p
ak=n
al=aj
am=n
ag:if j!=0{goto ah
}
r= -1
ai:an=0
ao=16
s= *_i32(a,uint32(q))
t=int32(uint32(s)>>(uint(ao)%32))
if t!=0{goto aj
}
ap=an
ak:aq=0
if t!=0{goto al
}
u=s
am:v=int32(uint32(u)>>8)
if v!=0{goto an
}
ar=aq
ao:if v!=0{goto ap
}
w=u
aq:x=int32(uint32(w)>>4)
if x!=0{goto ar
}
as=0
as:if x!=0{goto at
}
y=w
au:z=int32(uint32(y)>>2)
if z!=0{goto av
}
at=0
aw:if z!=0{goto ax
}
au=y
ay:if j!=0{goto az
}
av=ap|base.B2i32(s!=aq)|ar|as|at+base.B2i32(1<uint32(au))
aA:aw=(r^-1)&32+ak+av
ax=1
ay=al-ax
if ay!=0{q=q+4
j=j-ax
ak=aw
al=ay
am=r
goto ag
}
az=aw
goto ad
ah:r=am
goto ai
aj:ap=ao
goto ak
al:u=t
goto am
an:ar=8
goto ao
ap:w=v
goto aq
ar:as=4
goto as
at:y=x
goto au
av:at=2
goto aw
ax:au=z
goto ay
az:av=an
goto aA
ae:aA=az
goto af
m:I=0
goto d
n:aD=aC
goto o
p:C=B
goto q
r:aE=8
goto s
t:E=D
goto u
v:aF=4
goto w
x:G=F
goto y
z:aG=2
goto A
B:aH=H
goto C
D:bv= *_i32(a,uint32(l2))
aI= *_i32(a,uint32(bv))
*_i32(a,uint32(h+-48))=aI
*_i32(a,uint32(b)+12)=i
*_i32(a,uint32(b)+8)=aI
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=l1
bw=Fn17237(m,l0,9823312,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
g=base.B2i32(0<bw)
goto b
E:aJ= *_i32(a,uint32(l2)+8)
if 0<aJ{goto aB
}
aZ=c
aC:if J!=0{goto aD
}
a0=0
aE:ae=a0
goto e
aB:bz= *_i32(a,uint32(l2))
L=bz
k=K
aK=c
aL=aJ
aM=c
aF:if k!=0{goto aG
}
N= -1
aH:aN=0
aO=16
O= *_i32(a,uint32(L))
P=int32(uint32(O)>>(uint(aO)%32))
if P!=0{goto aI
}
aP=aN
aJ:aQ=0
if P!=0{goto aK
}
Q=O
aL:R=int32(uint32(Q)>>8)
if R!=0{goto aM
}
aR=aQ
aN:if R!=0{goto aO
}
S=Q
aP:T=int32(uint32(S)>>4)
if T!=0{goto aQ
}
aS=0
aR:if T!=0{goto aS
}
U=S
aT:V=int32(uint32(U)>>2)
if V!=0{goto aU
}
aT=0
aV:if V!=0{goto aW
}
aU=U
aX:if k!=0{goto aY
}
aV=aP|base.B2i32(O!=aQ)|aR|aS|aT+base.B2i32(1<uint32(aU))
aZ:aW=(N^-1)&32+aK+aV
aX=1
aY=aL-aX
if aY!=0{L=L+4
k=k-aX
aK=aW
aL=aY
aM=N
goto aF
}
aZ=aW
goto aC
aG:N=aM
goto aH
aI:aP=aO
goto aJ
aK:Q=P
goto aL
aM:aR=8
goto aN
aO:S=R
goto aP
aQ:aS=4
goto aR
aS:U=T
goto aT
aU:aT=2
goto aV
aW:aU=V
goto aX
aY:aV=aN
goto aZ
aD:a0=aZ
goto aE
F:ae=0
goto e
G:a3=a2
goto H
I:Y=X
goto J
K:a4=8
goto L
M:aa=Z
goto N
O:a5=4
goto P
Q:ac=ab
goto R
S:a6=2
goto T
U:a7=ad
goto V
W:a9=9527996
goto X
Y:if uint32(af+14)<15{goto a0
}
if e==0{goto ab
}
base.MemoryFill(m,d,int32(0),e)
l=e
goto c
a0:l=0
goto c
Z:l=0
goto c
}
func Fn18186(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,t,c,u,l,v,g,h,n,i,w,d,x,y,o,z int32
var p,q,r,A,B,e,C,D,E,F,G,H,s,I,J,K int32
var L,N,O,b,P,Q,j,R,k int32
f=0
t=m.G0
c=t-32
m.G0=c
if l3==2{goto e
}
if l3!=0{l=f
goto c
}
g=f
h=f
n=0
f:i=786690
w= *_i32(a,uint32(l1)+8)
if w==0{b=i
goto b
}
if base.B2i32(g==0)&base.B2i32(l3==2)!=0{b=i
goto b
}
if n&base.B2i32(h==0)!=0{b=i
goto b
}
d=524295
x=Fn17217(m,l0,l2,128)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{b=d
goto b
}
o= *_i32(a,uint32(l1)+8)
if o==0{goto g
}
z=Fn17304(m,o)
a=m.M
p=z
h: *_i32(a,uint32(c)+20)=p
if l3==1{goto i
}
q=8553228
j:if l3==2{goto k
}
r=q
l: *_i32(a,uint32(c)+16)=r
A=Fn17237(m,l0,9823661,c+16)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{b=d
goto b
}
e=l2+4
C=Fn18163(m,l0,9360537,g,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{b=d
goto b
}
E=Fn18163(m,l0,9360550,h,e)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{b=d
goto b
}
G=Fn18680(m,l0,l1+8,e)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{b=d
goto b
}
s=1
I= *_i32(a,uint32(l1)+64)
if I==0{k=s
goto d
}
J=Fn17217(m,l0,e,128)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{b=d
goto b
}
L= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(c))=L
N=Fn17237(m,l0,9729825,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if 0<N{k=s
goto d
}
b=d
b:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9128737,297,8479311)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=0
Fn17930(m,5,b,j,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
k=j
d:m.G0=c+32
return k
c:v= *_i32(a,uint32(l1)+68)
g=l
h=v
n=1
goto f
e:u= *_i32(a,uint32(l1)+72)
l=u
goto c
a:return 0
g:p= -1
goto h
i:q=8419137
goto j
k:r=8419122
goto l
}
func Fn18418(m*base.Module,l0 int32){a:=m.M
var j,b,k,g,c,d,l,e,n,f,o,h,p,q,r,s int32
var t,u,v,w,x int32
var y,z,A,B,C,D,i,E,F int64
j=m.G0
b=j-160
m.G0=b
k= *_i32(a,uint32(l0)+52)
if k==0{goto a
}
g=0
*_i32(a,uint32(b)+156)=g
*_i32(a,uint32(b)+152)=g
*_i32(a,uint32(b)+148)= -1
*_i32(a,uint32(b)+144)=g
c=b+32
*_i64(a,uint32(c)+12)= -4294967292
*_i32(a,uint32(c)+8)=b+156
*_i32(a,uint32(c)+4)=1
*_i32(a,uint32(c))=8541551
d=b+12
*_i64(a,uint32(d)+12)= -4294967292
*_i32(a,uint32(d)+8)=b+152
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=8541416
l= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=l
y= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=y
z= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=z
e=b+12
*_i64(a,uint32(e)+12)= -4294967292
*_i32(a,uint32(e)+8)=b+148
*_i32(a,uint32(e)+4)=1
*_i32(a,uint32(e))=8402745
n= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=n
A= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=A
B= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=B
f=b+12
*_i64(a,uint32(f)+12)= -4294967292
*_i32(a,uint32(f)+8)=b+144
*_i32(a,uint32(f)+4)=1
*_i32(a,uint32(f))=8870585
o= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=o
C= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=C
D= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=D
h=b+12
*_i32(a,uint32(h)+16)=0
i=0
*_i64(a,uint32(h)+8)=i
*_i64(a,uint32(h))=i
p= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+128)=p
E= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+120)=E
F= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+112)=F
q= *_i32(a,uint32(l0)+48)
r= *_i32(a,uint32(l0)+52)
s=Fn18442(m,q,r,b+32)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if s==0{goto a
}
u= *_i32(a,uint32(b)+144)
*_i32(a,uint32(l0)+80)=u
v= *_i32(a,uint32(b)+156)
*_i32(a,uint32(l0)+68)=v
w= *_i32(a,uint32(b)+152)
*_i32(a,uint32(l0)+72)=w
x= *_i32(a,uint32(b)+148)
*_i32(a,uint32(l0)+76)=x
a:m.G0=b+160
return
b:return
}
func Fn18561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,p,h,q,r,s,t,u,v,w,x,d,e,f,y,i int32
var z,A,j,k,l,B,C,b,D,E,n,F,g,G,H,c int32
if l1==0{goto d
}
if l4==0{goto d
}
Fn17928(m)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
Fn17929(m,9133819,1495,8915876)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
h=0
Fn17930(m,6,786691,h,h)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
return 0
d:if l0==0{goto b
}
r= *_i32(a,uint32(l0)+12)
if r==0{goto g
}
h:Fn18565(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
i:u= *_i32(a,uint32(l0))
if u==0{goto b
}
v= *_i32(a,uint32(l0)+4)
if l1!=v{goto b
}
w= *_i32(a,uint32(l0)+8)
if w!=0{c=1
goto c
}
b:if l2!=0{goto j
}
l=0
if l1==l{b=l
goto e
}
B=Fn18383(m,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=B
e:if l4|b==0{goto k
}
g=1
if l0==0{c=g
goto c
}
if l4!=0{goto l
}
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0)+48)=0
*_i32(a,uint32(l0)+8)=b
m: *_i32(a,uint32(l0))=l1
if b!=0{goto n
}
*_i32(a,uint32(l0))= -1
c=g
c:return c
a:return 0
g:s= *_i32(a,uint32(l0)+52)
if s==0{goto i
}
goto h
j:if l3== -1{goto o
}
d=l3
p:e=56
q:f= *_i32(a,uint32(e)+uint32(_consts[104]))
y=int32(*_u8(a,uint32(f)+8))
if y&1!=0{goto f
}
i= *_i32(a,uint32(f)+12)
z=Fn37997(m,i)
a=m.M
if z!=d{goto f
}
A=Fn18853(m,i,l2,d)
a=m.M
if A==0{k=f
goto r
}
f:j=e-4
if j!= -4{e=j
goto q
}
k=0
r:b=k
goto e
o:x=Fn37997(m,l2)
a=m.M
d=x
goto p
k:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9133819,1534,8915876)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=0
Fn17930(m,6,156,n,n)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
l:G= *_i32(a,uint32(l4)+24)
*_i32(a,uint32(l4)+24)=G+1
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0)+48)=l4
goto m
n:if l1!=0{c=g
goto c
}
H= *_i32(a,uint32(b))
*_i32(a,uint32(l0))=H
return 1
}
func Fn18870(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var b,g,h,i,j,k,l,n,c int64
var o,x,e,y,z,A,B,p,d,q,r,s,t,u,v,w int32
var f int32
b=l1
o=0
x=m.G0
e=x-16
m.G0=e
if 8<uint32(l2){f=o
goto b
}
y=Fn18856(m,l0,l2,e+12)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
if y==0{f=o
goto b
}
A= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=A+l2
B= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=B+l2
p= *_i32(a,uint32(e)+12)
if p==0{goto d
}
if l2==0{c=b
goto a
}
d=p+l2
q=1
*_u8(a,uint32(d-q))=uint8(b)
g=int64(uint64(b)>>8)
if l2==q{goto e
}
r=2
*_u8(a,uint32(d-r))=uint8(g)
h=int64(uint64(b)>>16)
if l2==r{goto f
}
s=3
*_u8(a,uint32(d-s))=uint8(h)
i=int64(uint64(b)>>24)
if l2==s{goto g
}
t=4
*_u8(a,uint32(d-t))=uint8(i)
j=int64(uint64(b)>>32)
if l2==t{goto h
}
u=5
*_u8(a,uint32(d-u))=uint8(j)
k=int64(uint64(b)>>40)
if l2==u{goto i
}
v=6
*_u8(a,uint32(d-v))=uint8(k)
l=int64(uint64(b)>>48)
if l2==v{goto j
}
w=7
*_u8(a,uint32(d-w))=uint8(l)
n=int64(uint64(b)>>56)
if l2==w{c=n
goto a
}
*_u8(a,uint32(d-8))=uint8(n)
c=0
a:f=base.B2i32(c==0)
b:m.G0=e+16
return f
c:return 0
d:f=1
goto b
e:c=g
goto a
f:c=h
goto a
g:c=i
goto a
h:c=j
goto a
i:c=k
goto a
j:c=l
goto a
}
func Fn19910(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,i,l,I,j,J,s,K,k,L,N,t,c,d,O,n int32
var P,Q,R,p,S,T,U,u,v,V,w,W,X,Y,Z,e int32
var x,aa,ab,ac,y,ad,ae,af,ag,f,g,ah,o,ai,aj,ak int32
var q,al,am,an,z,A,ao,B,ap,aq,ar,as,h,C,at,au int32
var av,aw,D,ax,ay,az,b int32
var E,aA,aB,aC,F,aD,aE,G,r,aF,aG int64
_,_=J,L
H=m.G0
i=H-16
m.G0=i
l= *_i32(a,uint32(l0)+20)
if l==0{goto i
}
s= *_i32(a,uint32(l)+20)
if s&2!=0{goto j
}
K=m.G0
k=K-16
m.G0=k
*_i64(a,uint32(k)+8)=0
F=1000000000
L=Fn37745(m,0,F,k+8)
a=m.M
aD= *_i64(a,uint32(k)+8)
aE=base.I64_div_u_s(aD,F)
m.G0=k+16
N= *_i32(a,uint32(l)+20)
G=aE
t=N
k:if t&2097152!=0{goto d
}
r=G
l:c= *_i32(a,uint32(l1)+16)
d=0
O=m.G0
n=O-48
m.G0=n
P= *_i32(a,uint32(c)+4)
switch P-23{case 0:goto m
case 1:goto n
default:e=d
}
b:m.G0=n+48
if e==0{goto o
}
aF= *_i64(a,uint32(i)+8)
if aF<=r{goto f
}
if l2==0{goto p
}
*_i32(a,uint32(l0)+100)=11
y=0
ad= *_i32(a,uint32(l0)+32)
ae=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,y,l0)
a=m.M
af=m.ExcPending
if af!=0{goto e
}
if ae==0{b=y
goto a
}
f:ag= *_i32(a,uint32(l1)+20)
if ag==0{goto d
}
f= *_i32(a,uint32(l1)+20)
g=0
ah=m.G0
o=ah-48
m.G0=o
ai= *_i32(a,uint32(f)+4)
switch ai-23{case 0:goto q
case 1:goto r
default:h=g
}
c:m.G0=o+48
if h==0{goto s
}
aG= *_i64(a,uint32(i))
if r<=aG{goto d
}
aw=int32(*_u8(a,uint32(l0)+116))
if aw&2!=0{goto d
}
if l2==0{goto t
}
*_i32(a,uint32(l0)+100)=12
D=0
ax= *_i32(a,uint32(l0)+32)
ay=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,D,l0)
a=m.M
az=m.ExcPending
if az!=0{goto e
}
if ay==0{b=D
goto a
}
d:b=1
a:m.G0=i+16
return b
i:I=m.G0
j=I-16
m.G0=j
*_i64(a,uint32(j)+8)=0
E=1000000000
J=Fn37745(m,0,E,j+8)
a=m.M
aA= *_i64(a,uint32(j)+8)
aB=base.I64_div_u_s(aA,E)
m.G0=j+16
r=aB
goto l
j:aC= *_i64(a,uint32(l)+8)
G=aC
t=s
goto k
g:p=d
u:S= *_i32(a,uint32(c)+8)
T=int32(*_u8(a,uint32(S+p)))
U=Fn18776(m,T)
a=m.M
if U==0{e=d
goto b
}
u=1
v=p+u
V= *_i32(a,uint32(c))
w=V-u
if v<w{p=v
goto u
}
W= *_i32(a,uint32(c)+8)
X=int32(*_u8(a,uint32(W+w)))
if X!=90{e=d
goto b
}
Y=Fn17492(m,c,n)
a=m.M
if Y==0{e=d
goto b
}
Z=Fn17481(m,n,i+8)
a=m.M
e=base.B2i32(Z!=0)
goto b
n:R= *_i32(a,uint32(c))
if R!=15{e=d
goto b
}
goto g
m:Q= *_i32(a,uint32(c))
if Q==13{goto g
}
e=d
goto b
o:if l2==0{goto v
}
*_i32(a,uint32(l0)+100)=15
x=0
aa= *_i32(a,uint32(l0)+32)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,x,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto e
}
if ab!=0{goto f
}
b=x
goto a
v:b=0
goto a
e:return 0
p:b=0
goto a
h:q=g
w:al= *_i32(a,uint32(f)+8)
am=int32(*_u8(a,uint32(al+q)))
an=Fn18776(m,am)
a=m.M
if an==0{h=g
goto c
}
z=1
A=q+z
ao= *_i32(a,uint32(f))
B=ao-z
if A<B{q=A
goto w
}
ap= *_i32(a,uint32(f)+8)
aq=int32(*_u8(a,uint32(ap+B)))
if aq!=90{h=g
goto c
}
ar=Fn17492(m,f,o)
a=m.M
if ar==0{h=g
goto c
}
as=Fn17481(m,o,i)
a=m.M
h=base.B2i32(as!=0)
goto c
r:ak= *_i32(a,uint32(f))
if ak!=15{h=g
goto c
}
goto h
q:aj= *_i32(a,uint32(f))
if aj==13{goto h
}
h=g
goto c
s:if l2==0{goto x
}
*_i32(a,uint32(l0)+100)=16
C=0
at= *_i32(a,uint32(l0)+32)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,C,l0)
a=m.M
av=m.ExcPending
if av!=0{goto e
}
if au!=0{goto d
}
b=C
goto a
x:b=0
goto a
t:b=0
goto a
}
func Fn20199(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,j,c,w,x,y,k,d,z,A,l,e,n,o,B,p int32
var C,q,D,E,r,s,F,G,H,t,I,J,h,i,K,L int32
var N,f,u,v,O,P,Q,R,S,T,b int32
if l2==0{goto c
}
if l1==0{goto d
}
P=int32(*_u8(a,uint32(l0)+408))
if P&1!=0{goto e
}
S=Fn20201(m,l0,l2,l1,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=S
b:return b
c:g=int32(*_u8(a,uint32(l0)+408))
j=g&4
if g&1!=0{goto f
}
if j==0{goto g
}
h:l=0
e=l
n=l
i:o=l0+108+e
B=int32(*_u8(a,uint32(o)))
p=l0+124+e
C=int32(*_u8(a,uint32(p)))
q=1
D=int32(*_u8(a,uint32(o+q)))
E=int32(*_u8(a,uint32(p+q)))
r=n|(B^C)|(D^E)
s=e+2
if 16!=s{e=s
n=r
goto i
}
F=int32(*_u8(a,uint32(l0)+408))
return base.B2i32(r==0)&int32(uint32(F)>>1)
f:if j!=0{goto j
}
c=0
w=Fn20200(m,l0,c,c,c)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{b=c
goto b
}
y=int32(*_u8(a,uint32(l0)+408))
k=y
k:return int32(uint32(k)>>2)&1
j:k=g
goto k
a:return 0
g:d=0
z=Fn20201(m,l0,d,d,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{b=d
goto b
}
goto h
d:if l3==0{goto l
}
I= *_i32(a,uint32(l0)+8)
J= *_i32(a,uint32(l0)+20)
h=(l3+J+15)& -16
i=Fn18828(m,I,h,9119381,129)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if i==0{goto m
}
*_i32(a,uint32(l0)+8)=i
if l3!=0{goto n
}
o:N= *_i32(a,uint32(l0)+20)
f=N+l3
*_i32(a,uint32(l0)+20)=f
u=1
if uint32(h)<=uint32(f){b=u
goto b
}
v=h-f
if v==0{b=u
goto b
}
O= *_i32(a,uint32(l0)+8)
base.MemoryFill(m,O+f,int32(0),v)
return 1
l:G= *_i32(a,uint32(l0)+8)
Fn18829(m,G,9119381,119)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=0
*_i32(a,uint32(l0)+20)=t
*_i32(a,uint32(l0)+8)=t
return 1
m:return 0
n:L= *_i32(a,uint32(l0)+20)
base.MemoryCopy(m,i+L,l2,l3)
goto o
e:Q=Fn20200(m,l0,l2,l1,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return Q
}
func Fn20210(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,s,d,b,t,e,u,f,v,g,w,h,x,i,y,j int32
var z,k,A,l,B,n,C,o,D,p,E,q,F,r,G,H int32
var I int32
c=int32(*_u8(a,uint32(l0)+15))
s=c<<(uint(l1)%32)
*_u8(a,uint32(l2)+15)=uint8(s)
d=int32(*_u8(a,uint32(l0)+14))
b=8-l1
t=int32(int64(d<<(uint(l1)%32))|int64(int32(uint32(c)>>(uint(b)%32))))
*_u8(a,uint32(l2)+14)=uint8(t)
e=int32(*_u8(a,uint32(l0)+13))
u=int32(int64(e<<(uint(l1)%32))|int64(int32(uint32(d)>>(uint(b)%32))))
*_u8(a,uint32(l2)+13)=uint8(u)
f=int32(*_u8(a,uint32(l0)+12))
v=int32(int64(f<<(uint(l1)%32))|int64(int32(uint32(e)>>(uint(b)%32))))
*_u8(a,uint32(l2)+12)=uint8(v)
g=int32(*_u8(a,uint32(l0)+11))
w=int32(int64(g<<(uint(l1)%32))|int64(int32(uint32(f)>>(uint(b)%32))))
*_u8(a,uint32(l2)+11)=uint8(w)
h=int32(*_u8(a,uint32(l0)+10))
x=int32(int64(h<<(uint(l1)%32))|int64(int32(uint32(g)>>(uint(b)%32))))
*_u8(a,uint32(l2)+10)=uint8(x)
i=int32(*_u8(a,uint32(l0)+9))
y=int32(int64(i<<(uint(l1)%32))|int64(int32(uint32(h)>>(uint(b)%32))))
*_u8(a,uint32(l2)+9)=uint8(y)
j=int32(*_u8(a,uint32(l0)+8))
z=int32(int64(j<<(uint(l1)%32))|int64(int32(uint32(i)>>(uint(b)%32))))
*_u8(a,uint32(l2)+8)=uint8(z)
k=int32(*_u8(a,uint32(l0)+7))
A=int32(int64(k<<(uint(l1)%32))|int64(int32(uint32(j)>>(uint(b)%32))))
*_u8(a,uint32(l2)+7)=uint8(A)
l=int32(*_u8(a,uint32(l0)+6))
B=int32(int64(l<<(uint(l1)%32))|int64(int32(uint32(k)>>(uint(b)%32))))
*_u8(a,uint32(l2)+6)=uint8(B)
n=int32(*_u8(a,uint32(l0)+5))
C=int32(int64(n<<(uint(l1)%32))|int64(int32(uint32(l)>>(uint(b)%32))))
*_u8(a,uint32(l2)+5)=uint8(C)
o=int32(*_u8(a,uint32(l0)+4))
D=int32(int64(o<<(uint(l1)%32))|int64(int32(uint32(n)>>(uint(b)%32))))
*_u8(a,uint32(l2)+4)=uint8(D)
p=int32(*_u8(a,uint32(l0)+3))
E=int32(int64(p<<(uint(l1)%32))|int64(int32(uint32(o)>>(uint(b)%32))))
*_u8(a,uint32(l2)+3)=uint8(E)
q=int32(*_u8(a,uint32(l0)+2))
F=int32(int64(q<<(uint(l1)%32))|int64(int32(uint32(p)>>(uint(b)%32))))
*_u8(a,uint32(l2)+2)=uint8(F)
r=int32(*_u8(a,uint32(l0)+1))
G=int32(int64(r<<(uint(l1)%32))|int64(int32(uint32(q)>>(uint(b)%32))))
*_u8(a,uint32(l2)+1)=uint8(G)
H=int32(*_u8(a,uint32(l0)))
I=int32(int64(H<<(uint(l1)%32))|int64(int32(uint32(r)>>(uint(b)%32))))
*_u8(a,uint32(l2))=uint8(I)
return
}
func Fn20261(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var y,z,A,b,c,g,h,e,d,i,B,C,D,E,F,G int32
var H,I,j,J,k,l,n,o,p,q,f,r,s,K,t,L int32
var u,N,O,v,w,P,x int32
var Q,R,S,T int64
y=m.G0
z=m.G4
if y-z<65536{goto c
}
A=m.G0
b=A-32
m.G0=b
if l4&7!=0{goto a
}
if uint32(l4+2147483639)<=2147483662{goto a
}
Q= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+16)=Q
c=l4-8
if c!=0{goto d
}
e:if c==0{goto a
}
g=int32(uint32(c)>>3)*6
h=0
f:e=l2+l4-16
d=g
i=0
g:B=int32(*_u8(a,uint32(b)+23))
C=B^d
*_u8(a,uint32(b)+23)=uint8(C)
if 256<=uint32(d){goto h
}
i:R= *_i64(a,uint32(e))
*_i64(a,uint32(b)+24)=R
j=b+16
m.T0[l5].(func(*base.Module,int32,int32,int32))(m,j,j,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
S= *_i64(a,uint32(b)+24)
*_i64(a,uint32(e))=S
k=8
l=d-1
n=i+k
if uint32(n)<uint32(c){e=e-k
d=l
i=n
goto g
}
o=h+1
if o!=6{g=l
h=o
goto f
}
T= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=T
if l1!=0{goto j
}
p=24405880
k:q=0
f=q
r=q
l:s=b+8+f
K=int32(*_u8(a,uint32(s)))
t=p+f
L=int32(*_u8(a,uint32(t)))
u=1
N=int32(*_u8(a,uint32(s+u)))
O=int32(*_u8(a,uint32(t+u)))
v=r|(K^L)|(N^O)
w=f+2
if 8!=w{f=w
r=v
goto l
}
if v==0{x=c
goto m
}
Fn18832(m,l2,c)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
a:x=0
m:m.G0=b+32
return x
c:base.Wasm_trap_unreachable()
for{}
d:base.MemoryCopy(m,l2,l3+8,c)
goto e
h:D=int32(*_u8(a,uint32(b)+22))
E=D^int32(uint32(d)>>8)
*_u8(a,uint32(b)+22)=uint8(E)
F=int32(*_u8(a,uint32(b)+21))
G=F^int32(uint32(d)>>16)
*_u8(a,uint32(b)+21)=uint8(G)
H=int32(*_u8(a,uint32(b)+20))
I=H^int32(uint32(d)>>24)
*_u8(a,uint32(b)+20)=uint8(I)
goto i
b:return 0
j:p=l1
goto k
}
func Fn20736(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,f,d,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,c int32
var H int64
b=0
if l0==b{c=b
}else{if l1==0{c=b
}else{if l2!=120{c=b
}else{H= *_i64(a,uint32(l1))
if H!=3564095757214632019{c=b
}else{e= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l0)+108)
if e!=f{c=b
}else{d= *_i32(a,uint32(l1)+12)
if 63<uint32(d){c=b
}else{*_i32(a,uint32(l0)+104)=d
g= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0))=g
h= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+4)=h
i= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+8)=i
j= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+12)=j
k= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+16)=k
l= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+20)=l
n= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+24)=n
o= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+28)=o
p= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+32)=p
q= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l0)+36)=q
r= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+40)=r
s= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(l0)+44)=s
t= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+48)=t
u= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l0)+52)=u
v= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+56)=v
w= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+60)=w
x= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l0)+64)=x
y= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l0)+68)=y
z= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(l0)+72)=z
A= *_i32(a,uint32(l1)+92)
*_i32(a,uint32(l0)+76)=A
B= *_i32(a,uint32(l1)+96)
*_i32(a,uint32(l0)+80)=B
C= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0)+84)=C
D= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l0)+88)=D
E= *_i32(a,uint32(l1)+108)
*_i32(a,uint32(l0)+92)=E
F= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(l0)+96)=F
G= *_i32(a,uint32(l1)+116)
*_i32(a,uint32(l0)+100)=G
c=1
}
}
}
}
}
}
return c
}
func Fn20878(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,p,e,d,j,q,b,c,k,f,r,l,s,t,u,v int32
var w,x,g,h,y,z,A,B,C,D,E,F,i,G,H,I int32
var J,K,L,N,n,O int32
_,_,_,_,_,_=z,B,D,H,J,L
o=m.G0
p=m.G4
if o-p<65536{goto b
}
e=m.G0
d=e+ -64
m.G0=d
j= *_i32(a,uint32(l0))
q= *_i32(a,uint32(j)+144)
b= *_i32(a,uint32(q)+12)
c= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(j)+148)
r= *_i32(a,uint32(f)+28)
l= *_i32(a,uint32(f)+20)
s= *_i32(a,uint32(f)+40)
m.T0[s].(func(*base.Module,int32,int32))(m,d,l3)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(f)+8)
m.T0[u].(func(*base.Module,int32,int32))(m,d,5)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(f)+16)
m.T0[w].(func(*base.Module,int32,int32))(m,d,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g=0
h=l4
c:m.T0[l].(func(*base.Module,int32,int32))(m,d,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
base.MemoryCopy(m,c,k,int32(400))
z=Fn20783(m,c,d,32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn20783(m,c,l1,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn20784(m,c,e+-32,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
m.T0[l].(func(*base.Module,int32,int32))(m,l3,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
i=0
d:m.T0[r].(func(*base.Module,int32,int32))(m,l3,i)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.MemoryCopy(m,c,k,int32(400))
H=Fn20783(m,c,l3,32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn20783(m,c,e+-32,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn20784(m,c,e+-32,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n=i+1
if n!=15{i=n
goto d
}
if b!=0{goto e
}
f:if g!=b<<1+2{g=g+1
h=h+b
goto c
}
Fn18832(m,e+-32,32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
m.G0=d- -64
return 1
b:base.Wasm_trap_unreachable()
for{}
a:return 0
e:base.MemoryCopy(m,h,e+-32,b)
goto f
}
func Fn21091(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,r,b,g,s,l,t,u,n,e,v,w,x,y,z,A int32
var B,o,C,p,c,D,E,F,G,H,I,J,K,L,q,N int32
var h,i,O,P,Q,d,R,j,S,f int32
var T,U,V,W int64
k=0
r=m.G0
b=r-32
m.G0=b
g=l0+48
*_i32(a,uint32(l3))=0
s= *_i32(a,uint32(l0)+88)
l=s&61440
if l!=4096{goto e
}
if g==0{goto f
}
t= *_i32(a,uint32(l0+64))
u= *(*int32)(unsafe.Add(a,_consts[105]))
T= *_i64(a,uint32(g))
U= *(*int64)(unsafe.Add(a,_consts[106]))
V= *_i64(a,uint32(l0+56))
W= *(*int64)(unsafe.Add(a,_consts[107]))
n=base.B2i32(base.I64_extend_i32_u(t^u)|(T^U|(V^W))==0)
g:if n!=0{goto h
}
e=0
*_i32(a,uint32(b))=e
v=Fn18866(m,b+4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{j=e
goto d
}
x=Fn22814(m,b+4,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{d=e
goto b
}
z=Fn18868(m,b+4)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{d=e
goto b
}
if b==0{goto i
}
B= *_i32(a,uint32(b+4)+12)
*_i32(a,uint32(b))=B
o=1
j:if o==0{d=e
goto b
}
Fn18876(m,b+4)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p= *_i32(a,uint32(b))
if p==0{goto k
}
c=Fn18826(m,p,9118415,951)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if c==0{d=c
goto b
}
E= *_i32(a,uint32(b))
F=Fn18863(m,b+4,c,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{d=c
goto b
}
H=Fn22814(m,b+4,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{d=c
goto b
}
J=Fn18868(m,b+4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{d=c
goto b
}
if b==0{goto l
}
L= *_i32(a,uint32(b+4)+12)
*_i32(a,uint32(b))=L
q=1
m:if q==0{d=c
goto b
}
Fn18876(m,b+4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=c
n:i=Fn17051(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if i==0{j=h
goto d
}
*_i32(a,uint32(l4))=16
P= *_i32(a,uint32(b))
Fn17053(m,i,h,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l3))=i
f=1
c:m.G0=b+32
return f
e:if l!=0{f=k
goto c
}
*_i32(a,uint32(l4))=5
f=1
goto c
f:n=1
goto g
h: *_i32(a,uint32(l4))= -1
f=1
goto c
d:Fn18829(m,j,9118415,984)
a=m.M
S=m.ExcPending
if S==0{f=k
goto c
}
a:return 0
b:Fn18876(m,b+4)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j=d
goto d
i:o=0
goto j
k:h=0
goto n
l:q=0
goto m
}
func Fn21129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var o,p,q,b,h,r,s,t,u,v,w,i,j,d,x,y int32
var z,A,B,C,D,E,F,G,k,l,f,H,I,J,g,n int32
var K,L,N,e,O,c int32
o=m.G0
p=m.G4
if o-p<65536{goto d
}
q=m.G0
b=q-16
m.G0=b
*_i32(a,uint32(b)+4)=0
h= -1
*_i32(a,uint32(b))=h
r= *_i32(a,uint32(l6)+8)
if r!=0{goto e
}
if l4==0{goto f
}
C= *_i32(a,uint32(l6)+4)
D=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,C,b+4,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto g
}
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b)+4)
k=F
l=G
h:f=Fn21387(m,l1,l2,l,k,l5,l6)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if f!=0{goto i
}
g=0
n= *_i32(a,uint32(b)+4)
K= *_i32(a,uint32(b))
switch K-6{case 0:goto j
default:e=g
case 10:goto k
}
c:Fn17071(m,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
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
i=h
j=0
m:d=Fn21386(m,l1,l2,j,i,l5,l6)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d==0{goto n
}
z=Fn19958(m,l0,d)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn19131(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
c=z
goto b
l:s= *_i32(a,uint32(l6)+4)
t=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,s,b+12,b+8)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t==0{goto o
}
v= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(b)+12)
i=v
j=w
goto m
a:return 0
o:c=0
goto b
n:Fn19131(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=0
goto b
f:k= -1
l=0
goto h
g:c=0
goto b
i:I=Fn17449(m,11781,l0,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=I
goto c
k:Fn17052(m,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=g
goto c
j:Fn17014(m,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=g
goto c
}
func Fn21416(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,l,c,i,n,o,d,p,j,q,e,r,s,t,f,u int32
var k,v,w,x,y,z,A,B,C,D,g,E,F,G,H,I int32
var J,b int32
h=0
l=m.G0
c=l-32
m.G0=c
if l1!=0{goto d
}
i=h
e:if i==0{goto f
}
j= *_i32(a,uint32(l1)+76)
if uint32(j)<=3{goto g
}
e=h
h:if l2&1!=0{goto i
}
if l2&2==0{goto c
}
B=int32(*_u8(a,uint32(l1)+8))
if B&1==0{goto j
}
*_i32(a,uint32(c))=e
F=Fn17237(m,l0,9791334,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<F{goto c
}
b=0
b:m.G0=c+32
return b
d:i=l0
goto e
f:Fn17928(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn17929(m,9120825,395,8450525)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
d=0
Fn17930(m,57,786690,d,d)
a=m.M
p=m.ExcPending
if p==0{b=d
goto b
}
a:return 0
g:q= *_i32(a,uint32(j<<2)+uint32(_consts[108]))
e=q
goto h
c:H= *_i32(a,uint32(l1)+72)
I=Fn18104(m,l0,9362091,l1+9,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b=base.B2i32(I!=0)
goto b
i:r= *_i32(a,uint32(l1)+68)
if r==0{goto k
}
*_i32(a,uint32(c)+16)=e
k=0
v=Fn17237(m,l0,9791314,c+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{b=k
goto b
}
x= *_i32(a,uint32(l1)+68)
y= *_i32(a,uint32(l1)+72)
z=Fn18104(m,l0,9360579,x,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{b=k
goto b
}
goto c
k:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9120825,416,8450525)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn17930(m,57,221,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=f
goto b
j:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9120825,427,8450525)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g=0
Fn17930(m,57,220,g,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=g
goto b
}
func Fn21836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,T,b,U,s,V,W,t,X,Y,u,v,w,x,Z,d int32
var y,z,A,aa,ab,ac,ad,B,h,e,i,C,D,ae,E,af int32
var F,ag,ah,l,n,o,G,ai,aj,H,I,J,ak,al,K,j int32
var f,k,L,N,am,O,an,P,ao,ap,p,q,r,Q,aq,ar int32
var R,S,c int32
g=0
T=m.G0
b=T+ -64
m.G0=b
U= *_i32(a,uint32(l0)+72)
s=l1&3
if s==g{goto d
}
if l3!=U{goto e
}
if l1&2!=0{goto f
}
x=1
if l1&x==0{d=x
goto c
}
g:Z= *_i32(a,uint32(l0)+68)
d=base.B2i32(Z!=0)
c:if s!=3{goto h
}
if 2<=uint32(l2){goto i
}
if d==0{c=g
goto a
}
J= *_i32(a,uint32(l0)+68)
if l2&1==0{goto j
}
Fn18338(m,b,J)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
k:K=l0+9
j= *_i32(a,uint32(l0)+72)
f=0
if j==f{goto l
}
if j!=1{goto m
}
r=f
Q=f
n:aq=int32(*_u8(a,uint32(K+r)))
ar=int32(*_u8(a,uint32(b+r)))
R=Q|(aq^ar)
o:S=R
p:c=base.B2i32(S==0)
a:m.G0=b- -64
return c
d:c=1
goto a
e:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
Fn17929(m,9121762,966,8896641)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
t=0
Fn17930(m,57,173,t,t)
a=m.M
X=m.ExcPending
if X==0{c=g
goto a
}
b:return 0
f:Y=int32(*_u8(a,uint32(l0)+8))
u=1
v=Y&u
if l1&u==0{d=v
goto c
}
w=0
if v==w{d=w
goto c
}
goto g
h:c=d
goto a
i:if d==0{c=g
goto a
}
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0)+68)
A= *_i32(a,uint32(l0))
if l2==2{goto q
}
ac=Fn18341(m,A,b,z,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac==0{c=0
goto a
}
r:B=l0+9
h= *_i32(a,uint32(l0)+72)
e=0
if h==e{goto s
}
if h!=1{goto t
}
o=e
G=e
u:ai=int32(*_u8(a,uint32(B+o)))
aj=int32(*_u8(a,uint32(b+o)))
H=G|(ai^aj)
v:I=H
w:c=base.B2i32(I==0)
goto a
q:aa=Fn18310(m,A,b,z,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa!=0{goto r
}
c=0
goto a
s:I=0
goto w
t:i=e
C=e
x:D=B+i
ae=int32(*_u8(a,uint32(D)))
E=b+i
af=int32(*_u8(a,uint32(E)))
F=1
ag=int32(*_u8(a,uint32(D+F)))
ah=int32(*_u8(a,uint32(E+F)))
l=C|(ae^af)|(ag^ah)
n=i+2
if h&-2!=n{i=n
C=l
goto x
}
if h&1==0{H=l
goto v
}
o=n
G=l
goto u
j:Fn18311(m,b,J)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
goto k
l:S=0
goto p
m:k=f
L=f
y:N=K+k
am=int32(*_u8(a,uint32(N)))
O=b+k
an=int32(*_u8(a,uint32(O)))
P=1
ao=int32(*_u8(a,uint32(N+P)))
ap=int32(*_u8(a,uint32(O+P)))
p=L|(am^an)|(ao^ap)
q=k+2
if j&-2!=q{k=q
L=p
goto y
}
if j&1==0{R=p
goto o
}
r=q
Q=p
goto n
}
func Fn21837(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,A,i,s,d,c,e,f,j,k,B,C,t,u,D,p int32
var v,E,w,x,F,G,H,l,n,g,h,y,z,q,r,I int32
var J,o int32
b=0
A=m.G0
i=A-16
m.G0=i
if l0==b{o=b
goto b
}
if l2==0{q=b
r=b
goto e
}
s= *_i32(a,uint32(l2))
if s==0{q=b
r=b
goto e
}
d=l2
c=s
e=b
f=b
j=b
k=b
h:B=int32(*_u8(a,uint32(c)))
if B!=112{goto c
}
C=int32(*_u8(a,uint32(c)+1))
switch C-114{case 0:goto i
default:l=e
n=f
g=j
h=k
case 3:goto j
}
d:y=d+20
z= *_i32(a,uint32(y))
if z!=0{d=y
c=z
e=l
f=n
j=g
k=h
goto h
}
q=g
r=h
e:if l1&3==0{o=b
goto b
}
I=Fn18347(m,l0,r,q,l1&1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o=base.B2i32(I!=0)
b:m.G0=i+16
return o
c:l=e
n=f
g=j
h=k
goto d
f:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9109731,x,8676417)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(i))=c
Fn17930(m,57,252,9040380,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=b
goto b
j:v=int32(*_u8(a,uint32(c)+2))
if v!=98{goto k
}
E=int32(*_u8(a,uint32(c)+3))
w=E
l:if w!=0{goto c
}
if f==0{l=e
n=d
g=j
h=d
goto d
}
x=59
goto f
i:t=int32(*_u8(a,uint32(c)+2))
if t!=105{goto m
}
u=int32(*_u8(a,uint32(c)+3))
if u!=118{goto n
}
D=int32(*_u8(a,uint32(c)+4))
p=D
g:if p!=0{goto c
}
if e==0{l=d
n=f
g=d
h=k
goto d
}
x=48
goto f
m:p=105-t
goto g
n:p=118-u
goto g
k:w=98-v
goto l
a:return 0
}
func Fn21884(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,z,i,r,c,d,j,e,f,k,A,B,C,s,D,E int32
var F,g,l,n,h,t,u,p,q,v,w,G,H,I,x,y int32
var J,K,L,N,o int32
b=0
z=m.G0
i=z-16
m.G0=i
if l0==b{goto d
}
if l1==0{goto i
}
r= *_i32(a,uint32(l1))
if r==0{p=b
q=b
goto e
}
c=l1
d=r
j=b
e=b
f=b
k=b
j:A=int32(*_u8(a,uint32(d)))
switch A-99{case 0:goto k
default:g=j
l=e
n=f
h=k
case 13:goto l
}
b:t=c+20
u= *_i32(a,uint32(t))
if u!=0{c=t
d=u
j=g
e=l
f=n
k=h
goto j
}
p=g
q=h
e:v= *_i32(a,uint32(l0)+8)
if v!=0{goto m
}
n:x= *_i32(a,uint32(l0)+16)
if x!=0{goto o
}
f:o=1
c:m.G0=i+16
return o
d:o=0
goto c
i:p=b
q=b
goto e
g:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9109628,s,8676250)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(i))=d
Fn17930(m,57,252,9040380,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto d
p:if f==0{g=c
l=e
n=c
h=k
goto b
}
s=235
goto g
h:g=j
l=e
n=f
h=k
goto b
l:C=Fn37990(m,8438168,d+1)
a=m.M
if C==0{goto p
}
goto h
k:B=Fn37990(m,8667469,d+1)
a=m.M
if B!=0{goto h
}
if e==0{g=j
l=c
n=f
h=c
goto b
}
s=224
goto g
a:return 0
m:w=0
G= *_i32(a,uint32(l0)+12)
H=Fn18890(m,w,p,8438167,v,G)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{o=w
goto c
}
goto n
o:y=0
J=Fn18079(m,x)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn18889(m,y,q,8667458,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{o=y
goto c
}
goto f
goto f
}
func Fn21919(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,s,b,e,l,f,h,n,i,t,g,o,p,q,u,v int32
var j,w,x,y,z,k,A,B,C,D,r,E,F,G,H,I int32
var J,K,c int32
d=0
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
if l0==d{c=d
goto b
}
e=1
if l1==0{c=e
goto b
}
l= *_i32(a,uint32(l1))
if l==0{c=e
goto b
}
f=l1
h=l
n=d
i=d
c:t=Fn37990(m,8414207,h)
a=m.M
if t!=0{goto d
}
if i!=0{goto e
}
g=f
o=f
f:p=f+20
q= *_i32(a,uint32(p))
if q!=0{f=p
h=q
n=g
i=o
goto c
}
if g==0{c=e
goto b
}
u=Fn18931(m,g,b+12,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u==1{goto g
}
h:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9121808,670,8569348)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
k=0
Fn17930(m,57,158,k,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=k
b:m.G0=b+16
return c
e:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9109779,320,8675939)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b))=h
Fn17930(m,57,252,9040380,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=0
goto b
d:g=n
o=i
goto f
i:if j==0{goto j
}
B= *_i32(a,uint32(l0)+32)
if B!=0{goto k
}
F= *_i32(a,uint32(b)+12)
G=Fn20912(m,F,j,l0)
a=m.M
H=m.ExcPending
if H==0{c=G
goto b
}
a:return 0
g:j= *_i32(a,uint32(b)+8)
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w)+12)
if j==x{goto i
}
goto h
j:c=e
goto b
k:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9121808,679,8569348)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
r=0
Fn17930(m,57,178,9039462,r)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=r
goto b
}
func Fn22135(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,o,p,b,q,r,s,e,t,u,h,i,v,w,x,y int32
var f,z,A,B,j,C,D,E,F,k,l,G,H,I,g,J int32
var d int32
var c int64
n=m.G0
o=m.G4
if n-o<65536{goto e
}
p=m.G0
b=p-48
m.G0=b
c=0
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
q= *_i32(a,uint32(l0)+40)
if q==0{goto f
}
u= *_i32(a,uint32(l0)+24)
*_i64(a,uint32(b)+12)= -4294967292
*_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(b)+4)=2
*_i32(a,uint32(b))=8823485
h= *_i32(a,uint32(l0)+24)
if h==0{goto b
}
i= *_i32(a,uint32(l0)+32)
if i==0{goto b
}
v=m.T0[i].(func(*base.Module,int32)int32)(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto b
}
Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9130260,70,8485764)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=0
Fn17930(m,57,182,f,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9130260,97,8823263)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
j=0
Fn17930(m,57,201,j,j)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d=f
c:m.G0=b+48
return d
e:base.Wasm_trap_unreachable()
for{}
f:Fn17928(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn17929(m,9130260,91,8823263)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
e=0
Fn17930(m,57,199,e,e)
a=m.M
t=m.ExcPending
if t==0{d=e
goto c
}
a:return 0
b:D= *_i32(a,uint32(l0)+40)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,u,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k= *_i32(a,uint32(l0)+24)
if k==0{goto d
}
l= *_i32(a,uint32(l0)+36)
if l==0{goto d
}
m.T0[l].(func(*base.Module,int32))(m,k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:if E!=0{d=1
goto c
}
Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9130260,103,8823263)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=0
Fn17930(m,57,199,g,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=g
goto c
}
func Fn22608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var n,c,o,d,p,e,b,q,r,s,t,u,h,v,w,x int32
var y,z,A,i,B,C,D,E,j,F,G,H,I,J,K,L int32
var N,O,k,P,f,g,Q,R,S,T,U,l int32
_,_=G,Q
n=m.G0
c=n-16
m.G0=c
o= *_i32(a,uint32(l0))
d=Fn20062(m,o,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
*_i32(a,uint32(c)+12)=e
if d==e{f=e
g=e
goto b
}
b=Fn17400(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b!=0{goto c
}
d:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9128357,327,8983470)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,9,524295,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=b
g=d
b:Q=Fn17198(m,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17401(m,f)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
l=0
e:m.G0=c+16
return l
a:return 0
f:T=Fn22603(m,l0,5,8436996,9170560,b,l3,l4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l=T
goto e
g:w= *_i32(a,uint32(b)+4)
x=Fn17209(m,d,w,2048,c+12)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto h
}
C= *_i32(a,uint32(c)+12)
if C==0{goto i
}
G=Fn17198(m,d)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(c)+12)
J=Fn17402(m,b,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c)+12)
if J==L{goto f
}
Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9128357,346,8983470)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=0
Fn17930(m,9,524295,k,k)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
f=b
g=e
goto b
c:r=Fn17402(m,b,2048)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{goto g
}
goto d
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9128357,333,8983470)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=0
Fn17930(m,32,524320,i,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=b
g=d
goto b
i:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9128357,338,8983470)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=0
Fn17930(m,9,524556,j,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
f=b
g=d
goto b
}
func Fn22716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ao,r,b,ap,D,E,F,G,H,I,J,K,L,N,O,P int32
var Q,s,t,R,i,u,S,T,U,V,W,c,g,v,j,d int32
var X,w,aq,ar,k,l,Y,Z,e,as,at,aa,f,ab,h,ac int32
var n,ad,ae,x,af,o,p,au,ag,av,ah,aw,ai,ax,aj,ak int32
var al,am,y,z,A,ay,az,aA,q,B,an,C int32
ao=m.G0
r=16
b=ao-r
m.G0=b
ap= *_i32(a,uint32(l5))
D=int32(*_u8(a,uint32(l4)+7))
*_u8(a,uint32(b)+15)=uint8(D)
E=int32(*_u8(a,uint32(l4)+6))
*_u8(a,uint32(b)+14)=uint8(E)
F=int32(*_u8(a,uint32(l4)+5))
*_u8(a,uint32(b)+13)=uint8(F)
G=int32(*_u8(a,uint32(l4)+4))
*_u8(a,uint32(b)+12)=uint8(G)
H=int32(*_u8(a,uint32(l4)+3))
*_u8(a,uint32(b)+11)=uint8(H)
I=int32(*_u8(a,uint32(l4)+2))
*_u8(a,uint32(b)+10)=uint8(I)
J=int32(*_u8(a,uint32(l4)+1))
*_u8(a,uint32(b)+9)=uint8(J)
K=int32(*_u8(a,uint32(l4)))
*_u8(a,uint32(b)+8)=uint8(K)
L=8
N=24
O=G|F<<(uint(L)%32)|E<<(uint(r)%32)|D<<(uint(N)%32)
*_i32(a,uint32(b)+4)=O
P=K|J<<(uint(L)%32)|I<<(uint(r)%32)|H<<(uint(N)%32)
*_i32(a,uint32(b))=P
Q=ap&7
if l2==0{C=Q
}else{s=l0
t=l1
R=l2
i=Q
u=0
S=O
T=P
for{if i==0{U= *_i32(a,uint32(b)+4)
V=16
W= *_i32(a,uint32(b))
c=int32(uint32(U)>>(uint(V)%32))
g=U
v=W
j=int32(uint32(W)>>(uint(V)%32))
d=l3
X=3
w=5
for{aq= *_i32(a,uint32(d+12))
ar= *_i32(a,uint32(d))
k= -1
l=65535
Y=(ar+(j&(c^k)+v+c&g))&l
Z=1
e=Y<<(uint(Z)%32)|int32(uint32(Y)>>15)
as= *_i32(a,uint32(d+8))
at= *_i32(a,uint32(d+4))
aa=(at+j+g&(e^k)+c&e)&l
f=aa<<2|int32(uint32(aa)>>14)
ab=(as+g+c&(f^k)+e&f)&l
h=ab<<3|int32(uint32(ab)>>13)
ac=(aq+c+e&(h^k)+h&f)&l
n=ac<<5|int32(uint32(ac)>>11)
ad=d+16
ae=w-Z
if ae!=0{c=n
g=h
v=e
j=f
d=ad
w=ae
continue
}
x=X-1
if x!=0{if x==2{af=6
}else{af=5
}
o=63
p=2
au= *_i32(a,uint32(l3+n&o<<(uint(p)%32)))
ag=au+e
av= *_i32(a,uint32(l3+ag&o<<(uint(p)%32)))
ah=av+f
aw= *_i32(a,uint32(l3+ah&o<<(uint(p)%32)))
ai=aw+h
ax= *_i32(a,uint32(l3+ai&o<<(uint(p)%32)))
c=ax+n
g=ai
v=ag
j=ah
d=ad
X=x
w=af
continue
}
break
break
}
aj=65535
ak=16
*_i32(a,uint32(b)+4)=h&aj|n<<(uint(ak)%32)
*_i32(a,uint32(b))=e&aj|f<<(uint(ak)%32)
al= *_i32(a,uint32(b))
*_i32(a,uint32(b)+8)=al
am= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+12)=am
y=u+1
z=am
A=al
}else{y=u
z=S
A=T
}
ay=int32(*_u8(a,uint32(b+8+i)))
az=int32(*_u8(a,uint32(s)))
aA=ay^az
*_u8(a,uint32(t))=uint8(aA)
q=1
B=(i+q)&7
an=R-q
if an!=0{s=s+q
t=t+q
R=an
i=B
u=y
S=z
T=A
continue
}
break
break
}
if y==0{C=B
}else{*_i32(a,uint32(l4)+4)=z
*_i32(a,uint32(l4))=A
C=B
}
}
*_i32(a,uint32(l5))=C
m.G0=b+16
return
}
func Fn22743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var cs,gL,ct,t,j,l,gM,i,k,cu,cv,cw,cx,ad,aw,cy int32
var ae,af,T,cz,gN,cA,U,N,gO,gP,O,cB,cC,cD,cE,ag int32
var ax,cF,ah,ai,V,cG,gQ,cH,W,gR,gS,b,cI,cJ,cK,n int32
var o,cL,cM,u,aj,f,cN,ay,cO,cP,cQ,gT,gU,gV,az,cR int32
var aA,cS,cT,cU,gW,gX,gY,aB,cV,aC,cW,cX,cY,gZ,g0,g1 int32
var aD,cZ,aE,c0,c1,c2,g2,g3,g4,aF,c3,aG,c4,c5,c6,g5 int32
var g6,g7,aH,c7,aI,c8,c9,da,g8,g9,ha,aJ,db,aK,dc,dd int32
var de,hb,hc,hd,aL,aM,df,aN,aO,dg,dh,he,hf,hg,di,dj int32
var dk,A,B,aP,v,P,dl,dm,aQ,dn,aR,aS,do,dp,hh,hi int32
var hj,dq,dr,aT,ds,aU,aV,dt,du,hk,hl,hm,dv,dw,aW,dx int32
var aX,aY,dy,dz,hn,ho,hp,dA,dB,aZ,dC,a0,a1,dD,dE,hq int32
var hr,hs,dF,dG,a2,dH,a3,a4,dI,dJ,ht,hu,hv,dK,dL,a5 int32
var dM,a6,a7,dN,dO,hw,hx,hy,dP,a8,dQ,a9,dR,dS,dT,hz int32
var hA,hB,C,D,c,dU,dV,dW,p,q,dX,dY,w,ak,g,dZ int32
var ba,d0,d1,d2,hC,hD,hE,bb,d3,bc,d4,d5,d6,hF,hG,hH int32
var bd,d7,be,d8,d9,ea,hI,hJ,hK,bf,eb,bg,ec,ed,ee,hL int32
var hM,hN,bh,ef,bi,eg,eh,ei,hO,hP,hQ,bj,ej,bk,ek,el int32
var em,hR,hS,hT,bl,en,bm,eo,ep,eq,hU,hV,hW,bn,bo,er int32
var bp,bq,es,et,hX,hY,hZ,eu,ev,ew,E,F,br,x,Q,ex int32
var ey,bs,ez,bt,bu,eA,eB,h0,h1,h2,eC,eD,bv,eE,bw,bx int32
var eF,eG,h3,h4,h5,eH,eI,by,eJ,bz,bA,eK,eL,h6,h7,h8 int32
var eM,eN,bB,eO,bC,bD,eP,eQ,h9,ia,ib,eR,eS,bE,eT,bF int32
var bG,eU,eV,ic,id,ie,eW,eX,bH,eY,bI,bJ,eZ,e0,ig,ih int32
var ii,e1,bK,e2,bL,e3,e4,e5,ij,ik,il,G,H,e,e6,e7 int32
var e8,e9,al,bM,fa,am,an,X,fb,im,fc,Y,in,io,R,fd int32
var fe,ff,fg,ao,bN,fh,ap,aq,Z,fi,ip,fj,aa,iq,ir,fk int32
var ar,fl,fm,is,fn,it,fo,iu,iv,fp,fq,fr,fs,ft,fu,as int32
var bO,fv,at,au,ab,fw,iw,fx,ac,d,fy,fz,fA,r,s,fB int32
var fC,y,av,h,fD,bP,fE,fF,fG,ix,iy,iz,bQ,fH,bR,fI int32
var fJ,fK,iA,iB,iC,bS,fL,bT,fM,fN,fO,iD,iE,iF,bU,fP int32
var bV,fQ,fR,fS,iG,iH,iI,bW,fT,bX,fU,fV,fW,iJ,iK,iL int32
var bY,fX,bZ,fY,fZ,f0,iM,iN,iO,b0,f1,b1,f2,f3,f4,iP int32
var iQ,iR,b2,b3,f5,b4,b5,f6,f7,iS,iT,iU,f8,f9,ga,I int32
var J,b6,z,S,gb,gc,b7,gd,b8,b9,ge,gf,iV,iW,iX,gg int32
var gh,ca,gi,cb,cc,gj,gk,iY,iZ,i0,gl,gm,cd,gn,ce,cf int32
var gp,gq,i1,i2,i3,gr,gs,cg,gt,ch,ci,gu,gv,i4,i5,i6 int32
var gw,gx,cj,gy,ck,cl,gz,gA,i7,i8,i9,gB,gC,cm,gD,cn int32
var co,gE,gF,ja,jb,jc,gG,cp,gH,cq,gI,gJ,gK,jd,je,jf int32
var K,L,cr int32
_,_,_,_=gO,gR,in,iq
cs=0
gL=m.G0
ct=16
t=gL-ct
m.G0=t
j= *_i32(a,uint32(l0)+668)
if base.B2i32(j!= -1)&base.B2i32(l3!=j+ct)!=0{cr=cs
goto j
}
l=l0+128
gM=int32(*_u8(a,uint32(l0)+80))
if gM&2!=0{goto l
}
c=l0+130
dU=int32(*_u8(a,uint32(l)+1))
dV=int32(*_u8(a,uint32(l)))
dW=int32(uint32(l3)>>3)
if dW!=0{goto m
}
E=l2
F=l1
br=dU
x=dV
n:Q=l3&7
if Q==0{G=br
H=x
goto a
}
ex=1
ey=x+ex
bs=255
ez=c+ey&bs
bt=int32(*_u8(a,uint32(ez)))
bu=bt+br
eA=c+bu&bs
eB=int32(*_u8(a,uint32(eA)))
*_u8(a,uint32(ez))=uint8(eB)
*_u8(a,uint32(eA))=uint8(bt)
h0=int32(*_u8(a,uint32(E)))
h1=int32(*_u8(a,uint32(c+(bt+eB)&bs)))
h2=h0^h1
*_u8(a,uint32(F))=uint8(h2)
if Q==ex{goto o
}
eC=2
eD=x+eC
bv=255
eE=c+eD&bv
bw=int32(*_u8(a,uint32(eE)))
bx=bw+bu
eF=c+bx&bv
eG=int32(*_u8(a,uint32(eF)))
*_u8(a,uint32(eE))=uint8(eG)
*_u8(a,uint32(eF))=uint8(bw)
h3=int32(*_u8(a,uint32(E)+1))
h4=int32(*_u8(a,uint32(c+(bw+eG)&bv)))
h5=h3^h4
*_u8(a,uint32(F)+1)=uint8(h5)
if Q==eC{goto p
}
eH=3
eI=x+eH
by=255
eJ=c+eI&by
bz=int32(*_u8(a,uint32(eJ)))
bA=bz+bx
eK=c+bA&by
eL=int32(*_u8(a,uint32(eK)))
*_u8(a,uint32(eJ))=uint8(eL)
*_u8(a,uint32(eK))=uint8(bz)
h6=int32(*_u8(a,uint32(E)+2))
h7=int32(*_u8(a,uint32(c+(bz+eL)&by)))
h8=h6^h7
*_u8(a,uint32(F)+2)=uint8(h8)
if Q==eH{goto q
}
eM=4
eN=x+eM
bB=255
eO=c+eN&bB
bC=int32(*_u8(a,uint32(eO)))
bD=bC+bA
eP=c+bD&bB
eQ=int32(*_u8(a,uint32(eP)))
*_u8(a,uint32(eO))=uint8(eQ)
*_u8(a,uint32(eP))=uint8(bC)
h9=int32(*_u8(a,uint32(E)+3))
ia=int32(*_u8(a,uint32(c+(bC+eQ)&bB)))
ib=h9^ia
*_u8(a,uint32(F)+3)=uint8(ib)
if Q==eM{goto r
}
eR=5
eS=x+eR
bE=255
eT=c+eS&bE
bF=int32(*_u8(a,uint32(eT)))
bG=bF+bD
eU=c+bG&bE
eV=int32(*_u8(a,uint32(eU)))
*_u8(a,uint32(eT))=uint8(eV)
*_u8(a,uint32(eU))=uint8(bF)
ic=int32(*_u8(a,uint32(E)+4))
id=int32(*_u8(a,uint32(c+(bF+eV)&bE)))
ie=ic^id
*_u8(a,uint32(F)+4)=uint8(ie)
eW=Q-eR
if eW==0{goto s
}
eX=x+6
bH=255
eY=c+eX&bH
bI=int32(*_u8(a,uint32(eY)))
bJ=bI+bG
eZ=c+bJ&bH
e0=int32(*_u8(a,uint32(eZ)))
*_u8(a,uint32(eY))=uint8(e0)
*_u8(a,uint32(eZ))=uint8(bI)
ig=int32(*_u8(a,uint32(E)+5))
ih=int32(*_u8(a,uint32(c+(bI+e0)&bH)))
ii=ig^ih
*_u8(a,uint32(F)+5)=uint8(ii)
if eW==1{goto t
}
e1=x+7
bK=255
e2=c+e1&bK
bL=int32(*_u8(a,uint32(e2)))
e3=bL+bJ
e4=c+e3&bK
e5=int32(*_u8(a,uint32(e4)))
*_u8(a,uint32(e2))=uint8(e5)
*_u8(a,uint32(e4))=uint8(bL)
ij=int32(*_u8(a,uint32(E)+6))
ik=int32(*_u8(a,uint32(c+(bL+e5)&bK)))
il=ij^ik
*_u8(a,uint32(F)+6)=uint8(il)
G=e3
H=e1
a: *_u8(a,uint32(l)+1)=uint8(G)
*_u8(a,uint32(l))=uint8(H)
e=l0+576
if j!= -1{goto u
}
if l3==0{goto b
}
fr= *_i32(a,uint32(e)+20)
fs= *_i32(a,uint32(e)+16)
ft=fs+l3<<3
if uint32(ft)<uint32(fs){goto v
}
fu=fr
w: *_i32(a,uint32(e)+16)=ft
*_i32(a,uint32(e)+20)=fu+int32(uint32(l3)>>29)
as= *_i32(a,uint32(e)+88)
if as!=0{goto x
}
au=l1
ab=l3
y:fw=int32(uint32(ab)>>6)
if fw!=0{goto z
}
fx=au
ac=ab
A:if ac==0{goto b
}
*_i32(a,uint32(e)+88)=ac
if ac==0{goto b
}
base.MemoryCopy(m,l0+600,fx,ac)
b: *_i32(a,uint32(l0)+668)= -1
cr=1
j:m.G0=t+16
return cr
B:d=l0+130
fy=int32(*_u8(a,uint32(l)+1))
fz=int32(*_u8(a,uint32(l)))
fA=int32(uint32(l3)>>3)
if fA!=0{goto C
}
I=l2
J=l1
b6=fy
z=fz
D:S=l3&7
if S==0{K=b6
L=z
goto c
}
gb=1
gc=z+gb
b7=255
gd=d+gc&b7
b8=int32(*_u8(a,uint32(gd)))
b9=b8+b6
ge=d+b9&b7
gf=int32(*_u8(a,uint32(ge)))
*_u8(a,uint32(gd))=uint8(gf)
*_u8(a,uint32(ge))=uint8(b8)
iV=int32(*_u8(a,uint32(I)))
iW=int32(*_u8(a,uint32(d+(b8+gf)&b7)))
iX=iV^iW
*_u8(a,uint32(J))=uint8(iX)
if S==gb{goto E
}
gg=2
gh=z+gg
ca=255
gi=d+gh&ca
cb=int32(*_u8(a,uint32(gi)))
cc=cb+b9
gj=d+cc&ca
gk=int32(*_u8(a,uint32(gj)))
*_u8(a,uint32(gi))=uint8(gk)
*_u8(a,uint32(gj))=uint8(cb)
iY=int32(*_u8(a,uint32(I)+1))
iZ=int32(*_u8(a,uint32(d+(cb+gk)&ca)))
i0=iY^iZ
*_u8(a,uint32(J)+1)=uint8(i0)
if S==gg{goto F
}
gl=3
gm=z+gl
cd=255
gn=d+gm&cd
ce=int32(*_u8(a,uint32(gn)))
cf=ce+cc
gp=d+cf&cd
gq=int32(*_u8(a,uint32(gp)))
*_u8(a,uint32(gn))=uint8(gq)
*_u8(a,uint32(gp))=uint8(ce)
i1=int32(*_u8(a,uint32(I)+2))
i2=int32(*_u8(a,uint32(d+(ce+gq)&cd)))
i3=i1^i2
*_u8(a,uint32(J)+2)=uint8(i3)
if S==gl{goto G
}
gr=4
gs=z+gr
cg=255
gt=d+gs&cg
ch=int32(*_u8(a,uint32(gt)))
ci=ch+cf
gu=d+ci&cg
gv=int32(*_u8(a,uint32(gu)))
*_u8(a,uint32(gt))=uint8(gv)
*_u8(a,uint32(gu))=uint8(ch)
i4=int32(*_u8(a,uint32(I)+3))
i5=int32(*_u8(a,uint32(d+(ch+gv)&cg)))
i6=i4^i5
*_u8(a,uint32(J)+3)=uint8(i6)
if S==gr{goto H
}
gw=5
gx=z+gw
cj=255
gy=d+gx&cj
ck=int32(*_u8(a,uint32(gy)))
cl=ck+ci
gz=d+cl&cj
gA=int32(*_u8(a,uint32(gz)))
*_u8(a,uint32(gy))=uint8(gA)
*_u8(a,uint32(gz))=uint8(ck)
i7=int32(*_u8(a,uint32(I)+4))
i8=int32(*_u8(a,uint32(d+(ck+gA)&cj)))
i9=i7^i8
*_u8(a,uint32(J)+4)=uint8(i9)
gB=S-gw
if gB==0{goto I
}
gC=z+6
cm=255
gD=d+gC&cm
cn=int32(*_u8(a,uint32(gD)))
co=cn+cl
gE=d+co&cm
gF=int32(*_u8(a,uint32(gE)))
*_u8(a,uint32(gD))=uint8(gF)
*_u8(a,uint32(gE))=uint8(cn)
ja=int32(*_u8(a,uint32(I)+5))
jb=int32(*_u8(a,uint32(d+(cn+gF)&cm)))
jc=ja^jb
*_u8(a,uint32(J)+5)=uint8(jc)
if gB==1{goto J
}
gG=z+7
cp=255
gH=d+gG&cp
cq=int32(*_u8(a,uint32(gH)))
gI=cq+co
gJ=d+gI&cp
gK=int32(*_u8(a,uint32(gJ)))
*_u8(a,uint32(gH))=uint8(gK)
*_u8(a,uint32(gJ))=uint8(cq)
jd=int32(*_u8(a,uint32(I)+6))
je=int32(*_u8(a,uint32(d+(cq+gK)&cp)))
jf=jd^je
*_u8(a,uint32(J)+6)=uint8(jf)
K=gI
L=gG
c: *_u8(a,uint32(l)+1)=uint8(K)
*_u8(a,uint32(l))=uint8(L)
goto b
l:i=l0+576
if j== -1{goto K
}
k=j
L:if k==0{goto e
}
cu= *_i32(a,uint32(i)+20)
cv= *_i32(a,uint32(i)+16)
cw=cv+k<<3
if uint32(cw)<uint32(cv){goto M
}
cx=cu
N: *_i32(a,uint32(i)+16)=cw
*_i32(a,uint32(i)+20)=cx+int32(uint32(k)>>29)
ad= *_i32(a,uint32(i)+88)
if ad!=0{goto O
}
af=l2
T=k
P:cz=int32(uint32(T)>>6)
if cz!=0{goto Q
}
cA=af
U=T
R:if U==0{goto e
}
*_i32(a,uint32(i)+88)=U
if U==0{goto e
}
base.MemoryCopy(m,l0+600,cA,U)
e:if l3==k{goto B
}
if l1==l2{goto k
}
if k==0{goto k
}
base.MemoryCopy(m,l1,l2,k)
k:N=l1+k
gO=Fn20624(m,N,i)
a=m.M
gP=m.ExcPending
if gP!=0{goto f
}
base.MemoryCopy(m,i,l0+484,int32(92))
O=16
cB= *_i32(a,uint32(i)+20)
cC= *_i32(a,uint32(i)+16)
cD=cC+128
if uint32(cD)<uint32(cC){goto S
}
cE=cB
T: *_i32(a,uint32(i)+16)=cD
*_i32(a,uint32(i)+20)=cE+0
ag= *_i32(a,uint32(i)+88)
if ag!=0{goto U
}
ai=N
V=O
V:cG=int32(uint32(V)>>6)
if cG!=0{goto W
}
cH=ai
W=V
X:if W==0{goto h
}
*_i32(a,uint32(i)+88)=W
if W==0{goto h
}
base.MemoryCopy(m,l0+600,cH,W)
h:gR=Fn20624(m,N,i)
a=m.M
gS=m.ExcPending
if gS!=0{goto f
}
b=l0+130
cI=int32(*_u8(a,uint32(l)+1))
cJ=int32(*_u8(a,uint32(l)))
cK=int32(uint32(l3)>>3)
if cK!=0{goto Y
}
A=l1
B=l1
aP=cI
v=cJ
Z:P=l3&7
if P==0{C=aP
D=v
goto d
}
dl=1
dm=v+dl
aQ=255
dn=b+dm&aQ
aR=int32(*_u8(a,uint32(dn)))
aS=aR+aP
do=b+aS&aQ
dp=int32(*_u8(a,uint32(do)))
*_u8(a,uint32(dn))=uint8(dp)
*_u8(a,uint32(do))=uint8(aR)
hh=int32(*_u8(a,uint32(A)))
hi=int32(*_u8(a,uint32(b+(aR+dp)&aQ)))
hj=hh^hi
*_u8(a,uint32(B))=uint8(hj)
if P==dl{goto aa
}
dq=2
dr=v+dq
aT=255
ds=b+dr&aT
aU=int32(*_u8(a,uint32(ds)))
aV=aU+aS
dt=b+aV&aT
du=int32(*_u8(a,uint32(dt)))
*_u8(a,uint32(ds))=uint8(du)
*_u8(a,uint32(dt))=uint8(aU)
hk=int32(*_u8(a,uint32(A)+1))
hl=int32(*_u8(a,uint32(b+(aU+du)&aT)))
hm=hk^hl
*_u8(a,uint32(B)+1)=uint8(hm)
if P==dq{goto ab
}
dv=3
dw=v+dv
aW=255
dx=b+dw&aW
aX=int32(*_u8(a,uint32(dx)))
aY=aX+aV
dy=b+aY&aW
dz=int32(*_u8(a,uint32(dy)))
*_u8(a,uint32(dx))=uint8(dz)
*_u8(a,uint32(dy))=uint8(aX)
hn=int32(*_u8(a,uint32(A)+2))
ho=int32(*_u8(a,uint32(b+(aX+dz)&aW)))
hp=hn^ho
*_u8(a,uint32(B)+2)=uint8(hp)
if P==dv{goto ac
}
dA=4
dB=v+dA
aZ=255
dC=b+dB&aZ
a0=int32(*_u8(a,uint32(dC)))
a1=a0+aY
dD=b+a1&aZ
dE=int32(*_u8(a,uint32(dD)))
*_u8(a,uint32(dC))=uint8(dE)
*_u8(a,uint32(dD))=uint8(a0)
hq=int32(*_u8(a,uint32(A)+3))
hr=int32(*_u8(a,uint32(b+(a0+dE)&aZ)))
hs=hq^hr
*_u8(a,uint32(B)+3)=uint8(hs)
if P==dA{goto ad
}
dF=5
dG=v+dF
a2=255
dH=b+dG&a2
a3=int32(*_u8(a,uint32(dH)))
a4=a3+a1
dI=b+a4&a2
dJ=int32(*_u8(a,uint32(dI)))
*_u8(a,uint32(dH))=uint8(dJ)
*_u8(a,uint32(dI))=uint8(a3)
ht=int32(*_u8(a,uint32(A)+4))
hu=int32(*_u8(a,uint32(b+(a3+dJ)&a2)))
hv=ht^hu
*_u8(a,uint32(B)+4)=uint8(hv)
dK=P-dF
if dK==0{goto ae
}
dL=v+6
a5=255
dM=b+dL&a5
a6=int32(*_u8(a,uint32(dM)))
a7=a6+a4
dN=b+a7&a5
dO=int32(*_u8(a,uint32(dN)))
*_u8(a,uint32(dM))=uint8(dO)
*_u8(a,uint32(dN))=uint8(a6)
hw=int32(*_u8(a,uint32(A)+5))
hx=int32(*_u8(a,uint32(b+(a6+dO)&a5)))
hy=hw^hx
*_u8(a,uint32(B)+5)=uint8(hy)
if dK==1{goto af
}
dP=v+7
a8=255
dQ=b+dP&a8
a9=int32(*_u8(a,uint32(dQ)))
dR=a9+a7
dS=b+dR&a8
dT=int32(*_u8(a,uint32(dS)))
*_u8(a,uint32(dQ))=uint8(dT)
*_u8(a,uint32(dS))=uint8(a9)
hz=int32(*_u8(a,uint32(A)+6))
hA=int32(*_u8(a,uint32(b+(a9+dT)&a8)))
hB=hz^hA
*_u8(a,uint32(B)+6)=uint8(hB)
C=dR
D=dP
d: *_u8(a,uint32(l)+1)=uint8(C)
*_u8(a,uint32(l))=uint8(D)
goto b
K:k=l3
goto L
M:cx=cu+1
goto N
Q:Fn20622(m,i,af,cz)
a=m.M
cA=af+T&-64
U=T&63
goto R
ag:if k!=0{goto ah
}
ai:gN= *_i32(a,uint32(i)+88)
*_i32(a,uint32(i)+88)=gN+k
goto e
O:aw=l0+600
cy=aw+ad
if uint32(k+ad|k)<64{goto ag
}
ae=64-ad
if ae!=0{goto aj
}
ak:Fn20622(m,i,aw,1)
a=m.M
base.MemoryFill(m,aw,int32(0),int32(68))
af=l2+ae
T=k-ae
goto P
aj:base.MemoryCopy(m,cy,l2,ae)
goto ak
ah:base.MemoryCopy(m,cy,l2,k)
goto ai
f:return 0
S:cE=cB+1
goto T
W:Fn20622(m,i,ai,cG)
a=m.M
cH=ai+V&-64
W=V&63
goto X
al:base.MemoryCopy(m,cF,N,O)
gQ= *_i32(a,uint32(i)+88)
*_i32(a,uint32(i)+88)=gQ+O
goto h
U:ax=l0+600
cF=ax+ag
if uint32(O+ag|O)<64{goto al
}
ah=64-ag
if ah!=0{goto am
}
an:Fn20622(m,i,ax,1)
a=m.M
base.MemoryFill(m,ax,int32(0),int32(68))
ai=N+ah
V=O-ah
goto V
am:base.MemoryCopy(m,cF,N,ah)
goto an
Y:n=l1
o=l1
cL=cI
cM=cK
u=cJ
ao:aj=1
f=255
cN=b+(u+aj)&f
ay=int32(*_u8(a,uint32(cN)))
cO=ay+cL
cP=b+cO&f
cQ=int32(*_u8(a,uint32(cP)))
*_u8(a,uint32(cN))=uint8(cQ)
*_u8(a,uint32(cP))=uint8(ay)
gT=int32(*_u8(a,uint32(n)))
gU=int32(*_u8(a,uint32(b+(ay+cQ)&f)))
gV=gT^gU
*_u8(a,uint32(o))=uint8(gV)
az=2
cR=b+(u+az)&f
aA=int32(*_u8(a,uint32(cR)))
cS=aA+cO
cT=b+cS&f
cU=int32(*_u8(a,uint32(cT)))
*_u8(a,uint32(cR))=uint8(cU)
*_u8(a,uint32(cT))=uint8(aA)
gW=int32(*_u8(a,uint32(n+aj)))
gX=int32(*_u8(a,uint32(b+(aA+cU)&f)))
gY=gW^gX
*_u8(a,uint32(o+aj))=uint8(gY)
aB=3
cV=b+(u+aB)&f
aC=int32(*_u8(a,uint32(cV)))
cW=aC+cS
cX=b+cW&f
cY=int32(*_u8(a,uint32(cX)))
*_u8(a,uint32(cV))=uint8(cY)
*_u8(a,uint32(cX))=uint8(aC)
gZ=int32(*_u8(a,uint32(n+az)))
g0=int32(*_u8(a,uint32(b+(aC+cY)&f)))
g1=gZ^g0
*_u8(a,uint32(o+az))=uint8(g1)
aD=4
cZ=b+(u+aD)&f
aE=int32(*_u8(a,uint32(cZ)))
c0=aE+cW
c1=b+c0&f
c2=int32(*_u8(a,uint32(c1)))
*_u8(a,uint32(cZ))=uint8(c2)
*_u8(a,uint32(c1))=uint8(aE)
g2=int32(*_u8(a,uint32(n+aB)))
g3=int32(*_u8(a,uint32(b+(aE+c2)&f)))
g4=g2^g3
*_u8(a,uint32(o+aB))=uint8(g4)
aF=5
c3=b+(u+aF)&f
aG=int32(*_u8(a,uint32(c3)))
c4=aG+c0
c5=b+c4&f
c6=int32(*_u8(a,uint32(c5)))
*_u8(a,uint32(c3))=uint8(c6)
*_u8(a,uint32(c5))=uint8(aG)
g5=int32(*_u8(a,uint32(n+aD)))
g6=int32(*_u8(a,uint32(b+(aG+c6)&f)))
g7=g5^g6
*_u8(a,uint32(o+aD))=uint8(g7)
aH=6
c7=b+(u+aH)&f
aI=int32(*_u8(a,uint32(c7)))
c8=aI+c4
c9=b+c8&f
da=int32(*_u8(a,uint32(c9)))
*_u8(a,uint32(c7))=uint8(da)
*_u8(a,uint32(c9))=uint8(aI)
g8=int32(*_u8(a,uint32(n+aF)))
g9=int32(*_u8(a,uint32(b+(aI+da)&f)))
ha=g8^g9
*_u8(a,uint32(o+aF))=uint8(ha)
aJ=7
db=b+(u+aJ)&f
aK=int32(*_u8(a,uint32(db)))
dc=aK+c8
dd=b+dc&f
de=int32(*_u8(a,uint32(dd)))
*_u8(a,uint32(db))=uint8(de)
*_u8(a,uint32(dd))=uint8(aK)
hb=int32(*_u8(a,uint32(n+aH)))
hc=int32(*_u8(a,uint32(b+(aK+de)&f)))
hd=hb^hc
*_u8(a,uint32(o+aH))=uint8(hd)
aL=8
aM=u+aL
df=b+aM&f
aN=int32(*_u8(a,uint32(df)))
aO=aN+dc
dg=b+aO&f
dh=int32(*_u8(a,uint32(dg)))
*_u8(a,uint32(df))=uint8(dh)
*_u8(a,uint32(dg))=uint8(aN)
he=int32(*_u8(a,uint32(n+aJ)))
hf=int32(*_u8(a,uint32(b+(aN+dh)&f)))
hg=he^hf
*_u8(a,uint32(o+aJ))=uint8(hg)
di=o+aL
dj=n+aL
dk=cM-aj
if dk!=0{n=dj
o=di
cL=aO
cM=dk
u=aM
goto ao
}
A=dj
B=di
aP=aO
v=aM
goto Z
aa:C=aS
D=dm
goto d
ab:C=aV
D=dr
goto d
ac:C=aY
D=dw
goto d
ad:C=a1
D=dB
goto d
ae:C=a4
D=dG
goto d
af:C=a7
D=dL
goto d
m:p=l2
q=l1
dX=dU
dY=dW
w=dV
ap:ak=1
g=255
dZ=c+(w+ak)&g
ba=int32(*_u8(a,uint32(dZ)))
d0=ba+dX
d1=c+d0&g
d2=int32(*_u8(a,uint32(d1)))
*_u8(a,uint32(dZ))=uint8(d2)
*_u8(a,uint32(d1))=uint8(ba)
hC=int32(*_u8(a,uint32(p)))
hD=int32(*_u8(a,uint32(c+(ba+d2)&g)))
hE=hC^hD
*_u8(a,uint32(q))=uint8(hE)
bb=2
d3=c+(w+bb)&g
bc=int32(*_u8(a,uint32(d3)))
d4=bc+d0
d5=c+d4&g
d6=int32(*_u8(a,uint32(d5)))
*_u8(a,uint32(d3))=uint8(d6)
*_u8(a,uint32(d5))=uint8(bc)
hF=int32(*_u8(a,uint32(p+ak)))
hG=int32(*_u8(a,uint32(c+(bc+d6)&g)))
hH=hF^hG
*_u8(a,uint32(q+ak))=uint8(hH)
bd=3
d7=c+(w+bd)&g
be=int32(*_u8(a,uint32(d7)))
d8=be+d4
d9=c+d8&g
ea=int32(*_u8(a,uint32(d9)))
*_u8(a,uint32(d7))=uint8(ea)
*_u8(a,uint32(d9))=uint8(be)
hI=int32(*_u8(a,uint32(p+bb)))
hJ=int32(*_u8(a,uint32(c+(be+ea)&g)))
hK=hI^hJ
*_u8(a,uint32(q+bb))=uint8(hK)
bf=4
eb=c+(w+bf)&g
bg=int32(*_u8(a,uint32(eb)))
ec=bg+d8
ed=c+ec&g
ee=int32(*_u8(a,uint32(ed)))
*_u8(a,uint32(eb))=uint8(ee)
*_u8(a,uint32(ed))=uint8(bg)
hL=int32(*_u8(a,uint32(p+bd)))
hM=int32(*_u8(a,uint32(c+(bg+ee)&g)))
hN=hL^hM
*_u8(a,uint32(q+bd))=uint8(hN)
bh=5
ef=c+(w+bh)&g
bi=int32(*_u8(a,uint32(ef)))
eg=bi+ec
eh=c+eg&g
ei=int32(*_u8(a,uint32(eh)))
*_u8(a,uint32(ef))=uint8(ei)
*_u8(a,uint32(eh))=uint8(bi)
hO=int32(*_u8(a,uint32(p+bf)))
hP=int32(*_u8(a,uint32(c+(bi+ei)&g)))
hQ=hO^hP
*_u8(a,uint32(q+bf))=uint8(hQ)
bj=6
ej=c+(w+bj)&g
bk=int32(*_u8(a,uint32(ej)))
ek=bk+eg
el=c+ek&g
em=int32(*_u8(a,uint32(el)))
*_u8(a,uint32(ej))=uint8(em)
*_u8(a,uint32(el))=uint8(bk)
hR=int32(*_u8(a,uint32(p+bh)))
hS=int32(*_u8(a,uint32(c+(bk+em)&g)))
hT=hR^hS
*_u8(a,uint32(q+bh))=uint8(hT)
bl=7
en=c+(w+bl)&g
bm=int32(*_u8(a,uint32(en)))
eo=bm+ek
ep=c+eo&g
eq=int32(*_u8(a,uint32(ep)))
*_u8(a,uint32(en))=uint8(eq)
*_u8(a,uint32(ep))=uint8(bm)
hU=int32(*_u8(a,uint32(p+bj)))
hV=int32(*_u8(a,uint32(c+(bm+eq)&g)))
hW=hU^hV
*_u8(a,uint32(q+bj))=uint8(hW)
bn=8
bo=w+bn
er=c+bo&g
bp=int32(*_u8(a,uint32(er)))
bq=bp+eo
es=c+bq&g
et=int32(*_u8(a,uint32(es)))
*_u8(a,uint32(er))=uint8(et)
*_u8(a,uint32(es))=uint8(bp)
hX=int32(*_u8(a,uint32(p+bl)))
hY=int32(*_u8(a,uint32(c+(bp+et)&g)))
hZ=hX^hY
*_u8(a,uint32(q+bl))=uint8(hZ)
eu=q+bn
ev=p+bn
ew=dY-ak
if ew!=0{p=ev
q=eu
dX=bq
dY=ew
w=bo
goto ap
}
E=ev
F=eu
br=bq
x=bo
goto n
o:G=bu
H=ey
goto a
p:G=bx
H=eD
goto a
q:G=bA
H=eI
goto a
r:G=bD
H=eN
goto a
s:G=bG
H=eS
goto a
t:G=bJ
H=eX
goto a
u:if j==0{goto g
}
e6= *_i32(a,uint32(e)+20)
e7= *_i32(a,uint32(e)+16)
e8=e7+j<<3
if uint32(e8)<uint32(e7){goto aq
}
e9=e6
ar: *_i32(a,uint32(e)+16)=e8
*_i32(a,uint32(e)+20)=e9+int32(uint32(j)>>29)
al= *_i32(a,uint32(e)+88)
if al!=0{goto as
}
an=l1
X=j
at:fb=int32(uint32(X)>>6)
if fb!=0{goto au
}
fc=an
Y=X
av:if Y==0{goto g
}
*_i32(a,uint32(e)+88)=Y
if Y==0{goto g
}
base.MemoryCopy(m,l0+600,fc,Y)
g:in=Fn20624(m,t,e)
a=m.M
io=m.ExcPending
if io!=0{goto f
}
base.MemoryCopy(m,e,l0+484,int32(92))
R=16
fd= *_i32(a,uint32(e)+20)
fe= *_i32(a,uint32(e)+16)
ff=fe+128
if uint32(ff)<uint32(fe){goto aw
}
fg=fd
ax: *_i32(a,uint32(e)+16)=ff
*_i32(a,uint32(e)+20)=fg+0
ao= *_i32(a,uint32(e)+88)
if ao!=0{goto ay
}
aq=t
Z=R
az:fi=int32(uint32(Z)>>6)
if fi!=0{goto aA
}
fj=aq
aa=Z
aB:if aa==0{goto i
}
*_i32(a,uint32(e)+88)=aa
if aa==0{goto i
}
base.MemoryCopy(m,l0+600,fj,aa)
i:iq=Fn20624(m,t,e)
a=m.M
ir=m.ExcPending
if ir!=0{goto f
}
fk=0
ar=fk
fl=fk
aC:fm=l1+j+ar
is=int32(*_u8(a,uint32(fm)))
fn=t+ar
it=int32(*_u8(a,uint32(fn)))
fo=1
iu=int32(*_u8(a,uint32(fm+fo)))
iv=int32(*_u8(a,uint32(fn+fo)))
fp=fl|(is^it)|(iu^iv)
fq=ar+2
if 16!=fq{ar=fq
fl=fp
goto aC
}
if fp==0{goto b
}
cr=cs
goto j
aq:e9=e6+1
goto ar
au:Fn20622(m,e,an,fb)
a=m.M
fc=an+X&-64
Y=X&63
goto av
aD:if j!=0{goto aE
}
aF:im= *_i32(a,uint32(e)+88)
*_i32(a,uint32(e)+88)=im+j
goto g
as:bM=l0+600
fa=bM+al
if uint32(j+al|j)<64{goto aD
}
am=64-al
if am!=0{goto aG
}
aH:Fn20622(m,e,bM,1)
a=m.M
base.MemoryFill(m,bM,int32(0),int32(68))
an=l1+am
X=j-am
goto at
aG:base.MemoryCopy(m,fa,l1,am)
goto aH
aE:base.MemoryCopy(m,fa,l1,j)
goto aF
aw:fg=fd+1
goto ax
aA:Fn20622(m,e,aq,fi)
a=m.M
fj=aq+Z&-64
aa=Z&63
goto aB
aI:base.MemoryCopy(m,fh,t,R)
ip= *_i32(a,uint32(e)+88)
*_i32(a,uint32(e)+88)=ip+R
goto i
ay:bN=l0+600
fh=bN+ao
if uint32(R+ao|R)<64{goto aI
}
ap=64-ao
if ap!=0{goto aJ
}
aK:Fn20622(m,e,bN,1)
a=m.M
base.MemoryFill(m,bN,int32(0),int32(68))
aq=t+ap
Z=R-ap
goto az
aJ:base.MemoryCopy(m,fh,t,ap)
goto aK
v:fu=fr+1
goto w
z:Fn20622(m,e,au,fw)
a=m.M
fx=au+ab&-64
ac=ab&63
goto A
aL:if l3!=0{goto aM
}
aN:iw= *_i32(a,uint32(e)+88)
*_i32(a,uint32(e)+88)=iw+l3
goto b
x:bO=l0+600
fv=bO+as
if uint32(l3+as|l3)<64{goto aL
}
at=64-as
if at!=0{goto aO
}
aP:Fn20622(m,e,bO,1)
a=m.M
base.MemoryFill(m,bO,int32(0),int32(68))
au=l1+at
ab=l3-at
goto y
aO:base.MemoryCopy(m,fv,l1,at)
goto aP
aM:base.MemoryCopy(m,fv,l1,l3)
goto aN
C:r=l2
s=l1
fB=fy
fC=fA
y=fz
aQ:av=1
h=255
fD=d+(y+av)&h
bP=int32(*_u8(a,uint32(fD)))
fE=bP+fB
fF=d+fE&h
fG=int32(*_u8(a,uint32(fF)))
*_u8(a,uint32(fD))=uint8(fG)
*_u8(a,uint32(fF))=uint8(bP)
ix=int32(*_u8(a,uint32(r)))
iy=int32(*_u8(a,uint32(d+(bP+fG)&h)))
iz=ix^iy
*_u8(a,uint32(s))=uint8(iz)
bQ=2
fH=d+(y+bQ)&h
bR=int32(*_u8(a,uint32(fH)))
fI=bR+fE
fJ=d+fI&h
fK=int32(*_u8(a,uint32(fJ)))
*_u8(a,uint32(fH))=uint8(fK)
*_u8(a,uint32(fJ))=uint8(bR)
iA=int32(*_u8(a,uint32(r+av)))
iB=int32(*_u8(a,uint32(d+(bR+fK)&h)))
iC=iA^iB
*_u8(a,uint32(s+av))=uint8(iC)
bS=3
fL=d+(y+bS)&h
bT=int32(*_u8(a,uint32(fL)))
fM=bT+fI
fN=d+fM&h
fO=int32(*_u8(a,uint32(fN)))
*_u8(a,uint32(fL))=uint8(fO)
*_u8(a,uint32(fN))=uint8(bT)
iD=int32(*_u8(a,uint32(r+bQ)))
iE=int32(*_u8(a,uint32(d+(bT+fO)&h)))
iF=iD^iE
*_u8(a,uint32(s+bQ))=uint8(iF)
bU=4
fP=d+(y+bU)&h
bV=int32(*_u8(a,uint32(fP)))
fQ=bV+fM
fR=d+fQ&h
fS=int32(*_u8(a,uint32(fR)))
*_u8(a,uint32(fP))=uint8(fS)
*_u8(a,uint32(fR))=uint8(bV)
iG=int32(*_u8(a,uint32(r+bS)))
iH=int32(*_u8(a,uint32(d+(bV+fS)&h)))
iI=iG^iH
*_u8(a,uint32(s+bS))=uint8(iI)
bW=5
fT=d+(y+bW)&h
bX=int32(*_u8(a,uint32(fT)))
fU=bX+fQ
fV=d+fU&h
fW=int32(*_u8(a,uint32(fV)))
*_u8(a,uint32(fT))=uint8(fW)
*_u8(a,uint32(fV))=uint8(bX)
iJ=int32(*_u8(a,uint32(r+bU)))
iK=int32(*_u8(a,uint32(d+(bX+fW)&h)))
iL=iJ^iK
*_u8(a,uint32(s+bU))=uint8(iL)
bY=6
fX=d+(y+bY)&h
bZ=int32(*_u8(a,uint32(fX)))
fY=bZ+fU
fZ=d+fY&h
f0=int32(*_u8(a,uint32(fZ)))
*_u8(a,uint32(fX))=uint8(f0)
*_u8(a,uint32(fZ))=uint8(bZ)
iM=int32(*_u8(a,uint32(r+bW)))
iN=int32(*_u8(a,uint32(d+(bZ+f0)&h)))
iO=iM^iN
*_u8(a,uint32(s+bW))=uint8(iO)
b0=7
f1=d+(y+b0)&h
b1=int32(*_u8(a,uint32(f1)))
f2=b1+fY
f3=d+f2&h
f4=int32(*_u8(a,uint32(f3)))
*_u8(a,uint32(f1))=uint8(f4)
*_u8(a,uint32(f3))=uint8(b1)
iP=int32(*_u8(a,uint32(r+bY)))
iQ=int32(*_u8(a,uint32(d+(b1+f4)&h)))
iR=iP^iQ
*_u8(a,uint32(s+bY))=uint8(iR)
b2=8
b3=y+b2
f5=d+b3&h
b4=int32(*_u8(a,uint32(f5)))
b5=b4+f2
f6=d+b5&h
f7=int32(*_u8(a,uint32(f6)))
*_u8(a,uint32(f5))=uint8(f7)
*_u8(a,uint32(f6))=uint8(b4)
iS=int32(*_u8(a,uint32(r+b0)))
iT=int32(*_u8(a,uint32(d+(b4+f7)&h)))
iU=iS^iT
*_u8(a,uint32(s+b0))=uint8(iU)
f8=s+b2
f9=r+b2
ga=fC-av
if ga!=0{r=f9
s=f8
fB=b5
fC=ga
y=b3
goto aQ
}
I=f9
J=f8
b6=b5
z=b3
goto D
E:K=b9
L=gc
goto c
F:K=cc
L=gh
goto c
G:K=cf
L=gm
goto c
H:K=ci
L=gs
goto c
I:K=cl
L=gx
goto c
J:K=co
L=gC
goto c
}
func Fn22911(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,c,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J int32
_,_,_,_=h,n,B,D
d=m.G0
e=m.G4
if d-e<65536{goto f
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l0))
g=int32(*_u8(a,uint32(l0)+151))
if g==2{goto g
}
h:j= *_i32(a,uint32(l0)+32)
if j<0{goto c
}
k= *_i32(a,uint32(b)+292)
if k==0{goto i
}
j:n=Fn22909(m,l0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
c:c= *_i32(a,uint32(l0)+124)
if c!=0{goto k
}
l: *_i32(a,uint32(l0)+120)=0
H= *_i32(a,uint32(b)+72)
I= *_i32(a,uint32(l0)+36)
J=m.G0
m.G0=J+32
return H&I
f:base.Wasm_trap_unreachable()
for{}
g:h=Fn22977(m,l0)
a=m.M
i=m.ExcPending
if i==0{goto h
}
a:return 0
m:p= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+64)=p
goto c
i:l= *_i32(a,uint32(l0)+124)
if l==0{goto m
}
goto j
k:if b==0{goto d
}
q= *_i32(a,uint32(b)+356)
if uint32(q)<=uint32(c){goto e
}
r= *_i32(a,uint32(b)+348)
if uint32(r)<=uint32(c){goto n
}
t= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(t){goto e
}
u= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=u
*_i32(a,uint32(b)+336)=c
b: *_i32(a,uint32(l0)+124)=0
goto l
d:x= *(*int32)(unsafe.Add(a,_consts[109]))
if x!=0{goto o
}
p:F= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[F].(func(*base.Module,int32))(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
e:v= *_i32(a,uint32(b)+528)
if v==0{goto d
}
Fn22852(m,b,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
n:s= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=s
*_i32(a,uint32(b)+344)=c
goto b
o:y= *(*int32)(unsafe.Add(a,_consts[110]))
z=m.T0[y].(func(*base.Module,int32)int32)(m,c)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=28166848
C= *(*int32)(unsafe.Add(a,_consts[112]))
*(*int32)(unsafe.Add(a,_consts[112]))=C-z
D=28166884
E= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=E-1
goto p
}
func Fn23303(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var p,b,q,r,s,t,c,u,v,e,w,f,g,h,x,y int32
var i,j,d,k,z,A,l,B,C,D,E,F,G,H,n,o int32
var I,J,K int32
p=m.G0
b=p-16
m.G0=b
q= *_i32(a,uint32(l3))
if q!=0{goto a
}
r= *_i32(a,uint32(l0)+52)
s= *_i32(a,uint32(r)+40)
t= *_i32(a,uint32(l0)+64)
c=t+l1<<1
u=int32(*_u8(a,uint32(c)))
v=int32(*_u8(a,uint32(c)+1))
e=u<<8|v
if uint32(s)<uint32(e+l2){goto b
}
f=int32(*_u8(a,uint32(l0)+9))
g= *_i32(a,uint32(l0)+56)
h=Fn23327(m,l0,e,l2)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if h!=0{goto d
}
y=int32(*_u16(a,uint32(l0)+24))
i=y-1
*_u16(a,uint32(l0)+24)=uint16(i)
j=i&65535
if j==0{goto e
}
n=(j-l1)<<1
if n!=0{goto f
}
g:o=f+g
I=int32(*_u8(a,uint32(l0)+25))
*_u8(a,uint32(o)+3)=uint8(I)
J=int32(*_u8(a,uint32(l0)+24))
*_u8(a,uint32(o)+4)=uint8(J)
K= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=K+2
a:m.G0=b+16
return
b: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=80514
*_i32(a,uint32(b))=8713303
Fn22847(m,11,9158234,b)
a=m.M
w=m.ExcPending
if w==0{*_i32(a,uint32(l3))=11
goto a
}
c:return
d: *_i32(a,uint32(l3))=h
goto a
e:d=f+g
k=0
*_u8(a,uint32(d)+7)=uint8(k)
*_i32(a,uint32(d)+1)=k
z= *_i32(a,uint32(l0)+52)
A= *_i32(a,uint32(z)+40)
l=8
B=int32(uint32(A)>>(uint(l)%32))
*_u8(a,uint32(d)+5)=uint8(B)
C= *_i32(a,uint32(l0)+52)
D= *_i32(a,uint32(C)+40)
*_u8(a,uint32(d)+6)=uint8(D)
E= *_i32(a,uint32(l0)+52)
F= *_i32(a,uint32(E)+40)
G=int32(*_u8(a,uint32(l0)+9))
H=int32(*_u8(a,uint32(l0)+10))
*_i32(a,uint32(l0)+20)=F-(G+H)-l
goto a
f:base.MemoryCopy(m,c,c+2,n)
goto g
}
func Fn23667(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,p,i,q,r,s,c,j,d,t,k,u,v,w,e,l int32
var g,x,y,z,A,b,n,h,B,C,D,E,F,o int32
_,_=q,y
f= *_i32(a,uint32(l0)+108)
p= *_i32(a,uint32(l0)+112)
if p<=f{goto b
}
*_i32(a,uint32(l0)+108)=f+1
s= *_i32(a,uint32(l0)+104)
c=s+f*20
j=0
*_i32(a,uint32(c)+16)=j
*_i32(a,uint32(c)+12)=j
*_i32(a,uint32(c)+8)=l2
*_i64(a,uint32(c))=73
c:d= *_i32(a,uint32(l0)+108)
t= *_i32(a,uint32(l0)+112)
if t<=d{goto d
}
*_i32(a,uint32(l0)+108)=d+1
w= *_i32(a,uint32(l0)+104)
e=w+d*20
*_i32(a,uint32(e)+16)=0
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=l1
*_i32(a,uint32(e))=36
l=d
e:g= *_i32(a,uint32(l0)+108)
x= *_i32(a,uint32(l0)+112)
if x<=g{goto f
}
*_i32(a,uint32(l0)+108)=g+1
A= *_i32(a,uint32(l0)+104)
b=A+g*20
n=0
*_i32(a,uint32(b)+16)=n
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+8)=n
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=96
g:h= *_i32(a,uint32(l0)+108)
if 0<h{goto h
}
i:D= *_i32(a,uint32(l0))
E=int32(*_u8(a,uint32(D)+87))
if E!=0{goto j
}
F= *_i32(a,uint32(l0)+104)
o=F+l*20
k: *_i32(a,uint32(o)+8)=h
return
b:i=0
q=Fn23055(m,l0,73,i,l2,i)
a=m.M
r=m.ExcPending
if r==0{goto c
}
a:return
d:k=0
u=Fn23055(m,l0,36,l1,k,k)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
l=u
goto e
f:y=Fn23055(m,l0,96,l1,0,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto g
h:B= *_i32(a,uint32(l0)+104)
C=128
*_u16(a,uint32(B+h*20-18))=uint16(C)
goto i
j:o=28167352
goto k
}
func Fn23783(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,i,t,u,v,w,x,b,j,y,k,z,A,l,n,B int32
var C,D,E,F,G,H,I,J,K,o,L,e,N,p,f,g int32
var h,q,O,P,r,s,Q,R,S,T,U,c int32
d=0
i=int32(*_u16(a,uint32(l0)+50))
t=int32(*_u16(a,uint32(l1)+50))
if i!=t{c=d
goto a
}
u=int32(*_u16(a,uint32(l0)+52))
v=int32(*_u16(a,uint32(l1)+52))
if u!=v{c=d
goto a
}
w=int32(*_u8(a,uint32(l0)+54))
x=int32(*_u8(a,uint32(l1)+54))
if w!=x{c=d
goto a
}
if i!=0{goto e
}
f:R= *_i32(a,uint32(l1)+36)
S= *_i32(a,uint32(l0)+36)
T=Fn23652(m,0,R,S,-1)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
c=base.B2i32(T==0)
a:return c
e:b=d
g:j=b<<1
y= *_i32(a,uint32(l1)+4)
k=int32(*_u16(a,uint32(j+y)))
z= *_i32(a,uint32(l0)+4)
A=int32(*_u16(a,uint32(z+j)))
if k!=A{goto h
}
if k==65534{goto i
}
j:H= *_i32(a,uint32(l1)+28)
I=int32(*_u8(a,uint32(H+b)))
J= *_i32(a,uint32(l0)+28)
K=int32(*_u8(a,uint32(J+b)))
if I!=K{goto k
}
o=b<<2
L= *_i32(a,uint32(l0)+32)
e= *_i32(a,uint32(o+L))
N= *_i32(a,uint32(l1)+32)
p= *_i32(a,uint32(N+o))
if p==0{goto l
}
if e==0{goto m
}
f=e
g=p
n:h=int32(*_u8(a,uint32(g)))
q=int32(*_u8(a,uint32(f)))
if h==q{goto o
}
O=int32(*_u8(a,uint32(h)+uint32(_consts[114])))
P=int32(*_u8(a,uint32(q)+uint32(_consts[114])))
if O==P{goto b
}
return 0
h:return 0
i:l=0
n=b<<4
B= *_i32(a,uint32(l1)+40)
C= *_i32(a,uint32(n+B)+8)
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(D+n)+8)
F=Fn23652(m,l,C,E,-1)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
if F!=0{c=l
goto a
}
goto j
c:return 0
k:return 0
d:s=b+1
Q=int32(*_u16(a,uint32(l1)+50))
if uint32(s)<uint32(Q){b=s
goto g
}
goto f
l:if e==0{goto d
}
return 0
m:return 0
b:r=1
f=f+r
g=g+r
goto n
o:if h==0{goto d
}
goto b
goto b
}
func Fn23846(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var J,K,L,v,h,l,N,O,P,Q,w,i,n,R,S,T int32
var x,o,p,y,g,U,V,W,X int32
var Y,Z,b,z,aa,ab,j,ac,A,B,d,q,r,C,D,E float64
var s,t,e,F,G,k,ad,ae,f float64
var af,ag,c,H,I,u int64
J= *_i32(a,uint32(l2))
K=Fn23035(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
v=1
if uint32(v)<uint32(K-v){goto a
}
h= *_i32(a,uint32(l2))
l=int32(*_u16(a,uint32(h)+16))
if l&8!=0{goto j
}
if l&36!=0{goto k
}
if l&18==0{goto a
}
Z=Fn22865(m,h)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
b=Z
f:if base.F64_le(b,float64(0))!=0{goto a
}
if l1==2{goto l
}
S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(S)+8)
switch T-1{case 0:goto m
case 1:goto n
default:}
ae=Fn37880(m,b)
a=m.M
f=ae
c:g= *_i32(a,uint32(l0))
U=int32(*_u8(a,uint32(g)+17))
if U&144!=0{goto o
}
W=1
*_u16(a,uint32(g)+16)=uint16(W)
g:if base.F64_ne(f,f)!=0{goto a
}
X=8
*_u16(a,uint32(g)+16)=uint16(X)
*_f64(a,uint32(g))=f
a:return
b:return
j:Y= *_f64(a,uint32(h))
b=Y
goto f
k:af= *_i64(a,uint32(h))
b=base.F64_convert_i64_s(af)
goto f
l:O= *_i32(a,uint32(l2))
P=Fn23035(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
w=1
if uint32(w)<uint32(P-w){goto a
}
z=Fn37880(m,b)
a=m.M
if base.F64_le(z,float64(0))!=0{goto a
}
i= *_i32(a,uint32(l2)+4)
n=int32(*_u16(a,uint32(i)+16))
if n&8!=0{goto p
}
if n&36!=0{goto q
}
if n&18==0{goto a
}
ab=Fn22865(m,i)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
j=ab
h:if base.F64_le(j,float64(0))!=0{goto a
}
ac=Fn37880(m,j)
a=m.M
f=base.F64_div(ac,z)
goto c
p:aa= *_f64(a,uint32(i))
j=aa
goto h
q:ag= *_i64(a,uint32(i))
j=base.F64_convert_i64_s(ag)
goto h
n:ad=Fn37884(m,b)
a=m.M
f=ad
goto c
m:c=base.I64_reinterpret_f64(b)
if c<=4503599627370495{goto r
}
if 9218868437227405311<uint64(c){G=b
goto i
}
x= -1023
H=int64(uint64(c)>>32)
if H!=1072693248{goto s
}
if base.I32_wrap_i64(c)!=0{u=c
o=x
p=1072693248
goto d
}
k=float64(0)
e:f=k
goto c
i:k=G
goto e
d:y=p+614242
A=base.F64_convert_i32_s(int32(uint32(y)>>20)+o)
B=base.F64_mul(A,float64(0.30102999566361177))
d=base.F64_add(base.F64_reinterpret_i64(u&4294967295|base.I64_extend_i32_u(y&1048575+1072079006)<<32),float64(-1))
q=base.F64_mul(d,base.F64_mul(d,float64(0.5)))
r=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(d,q))& -4294967296)
C=float64(0.4342944818781689)
D=base.F64_mul(r,C)
E=base.F64_add(B,D)
s=base.F64_div(d,base.F64_add(d,float64(2)))
t=base.F64_mul(s,s)
e=base.F64_mul(t,t)
F=base.F64_add(base.F64_mul(s,base.F64_add(q,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(t,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,base.F64_add(base.F64_mul(e,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(d,r),q))
G=base.F64_add(E,base.F64_add(base.F64_add(D,base.F64_sub(B,E)),base.F64_add(base.F64_mul(F,C),base.F64_add(base.F64_mul(A,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(F,r),float64(2.5082946711645275e-11))))))
goto i
t:I=base.I64_reinterpret_f64(base.F64_mul(b,float64(1.8014398509481984e+16)))
u=I
o= -1077
p=base.I32_wrap_i64(int64(uint64(I)>>32))
goto d
r:if base.F64_eq(b,float64(0))!=0{goto u
}
if 0<=c{goto t
}
k=base.F64_div(base.F64_sub(b,b),float64(0))
goto e
u:k=math.Float64frombits(uint64(0xfff0000000000000))
goto e
s:u=c
o=x
p=base.I32_wrap_i64(H)
goto d
o:Fn22918(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto g
goto g
}
func Fn23949(m*base.Module,l0 int32){a:=m.M
var g,h,i,d,j,t,u int64
var k,v,b,w,l,x,n,y,e,o,f,p,c,q,r,z int32
var s,A,B,C,D,E,F,G,H,I,J int32
_,_=E,G
g=256
h=int64(*_u32(a,uint32(l0)+52))
i=h<<1
if uint64(i)<=uint64(g){goto e
}
d=i
f:if h==0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[115]))
if k==0{goto b
}
m.T0[k].(func(*base.Module))(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:j=d<<2
b=Fn22859(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{goto c
}
l=base.I32_wrap_i64(j)
if l==0{goto c
}
base.MemoryFill(m,b,int32(0),l)
c:x= *_i32(a,uint32(l0)+52)
if x==0{goto d
}
n= *(*int32)(unsafe.Add(a,_consts[116]))
if n==0{goto d
}
m.T0[n].(func(*base.Module))(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
d:if b!=0{goto g
}
h:return
e:d=g
goto f
a:return
g:e= *_i32(a,uint32(l0)+56)
o= *_i32(a,uint32(l0)+52)
if o!=0{goto i
}
if e==0{goto j
}
k:A= *(*int32)(unsafe.Add(a,_consts[109]))
if A!=0{goto l
}
m:I= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[I].(func(*base.Module,int32))(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j: *_u32(a,uint32(l0)+52)=uint32(d)
*_i32(a,uint32(l0)+56)=b
goto h
i:f=0
n:p= *_i32(a,uint32(e+f<<2))
if p!=0{goto o
}
p:s=f+1
if s!=o{f=s
goto n
}
goto k
o:c=p
q:q= *_i32(a,uint32(c)+16)
t=int64(*_u32(a,uint32(c)+8))
u=base.I64_rem_u_s(t,d)
r=b+base.I32_wrap_i64(u)<<2
z= *_i32(a,uint32(r))
*_i32(a,uint32(c)+16)=z
*_i32(a,uint32(r))=c
if q!=0{c=q
goto q
}
goto p
l:B= *(*int32)(unsafe.Add(a,_consts[110]))
C=m.T0[B].(func(*base.Module,int32)int32)(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=28166848
F= *(*int32)(unsafe.Add(a,_consts[112]))
*(*int32)(unsafe.Add(a,_consts[112]))=F-C
G=28166884
H= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=H-1
goto m
}
func Fn23984(m*base.Module,l0 int32)int32{a:=m.M
var k,l,d,b,c,n,f,g,h,o,p,q,i,r,s,t int32
var j,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,e int32
var L,N int64
_,_=F,H
k=m.G0
l=m.G4
if k-l<65536{goto c
}
d=m.G0
b=d+ -64
m.G0=b
c= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(c))
f= *_i32(a,uint32(c)+8)
g= *_i32(a,uint32(c)+12)
*_i32(a,uint32(d+-12))=g
*_i32(a,uint32(d+-16))=f
*_i32(a,uint32(b)+44)=g
*_i32(a,uint32(b)+40)=f
*_i32(a,uint32(b)+36)=g
*_i32(a,uint32(b)+32)=f
h=Fn23985(m,n,0,9360150,d+-32)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
if h!=0{e=h
goto b
}
p= *_i32(a,uint32(c)+56)
if p!=0{goto d
}
e:s= *_i32(a,uint32(c)+36)
if s==0{goto f
}
g:v= *_i32(a,uint32(l0)+16)
Fn23981(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+20)
Fn23982(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z= *_i32(a,uint32(l0)+12)
Fn23983(m,z)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[109]))
if B!=0{goto h
}
i:J= *(*int32)(unsafe.Add(a,_consts[111]))
m.T0[J].(func(*base.Module,int32))(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=0
b:m.G0=b- -64
return e
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:q= *_i32(a,uint32(c))
L= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+16)=L
i=Fn23985(m,q,0,9360254,d+-48)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if i!=0{e=i
goto b
}
goto e
f:t= *_i32(a,uint32(c))
N= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b))=N
j=Fn23985(m,t,0,9359959,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if j!=0{e=j
goto b
}
goto g
h:C= *(*int32)(unsafe.Add(a,_consts[110]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[112]))
*(*int32)(unsafe.Add(a,_consts[112]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[113]))
*(*int32)(unsafe.Add(a,_consts[113]))=I-1
goto i
}
func Fn24175(m*base.Module,l0 int32)int32{a:=m.M
var f,g,r,s,t,u,j,v,w,x,b,y,z,A,B,C int32
var h,D,E,F,i,G,H,k,I,c,l,d,e int32
var n,o,p,q int64
_=E
f=0
g=7
r=Fn22857(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r!=0{d=f
e=g
goto b
}
t= *(*int32)(unsafe.Add(a,_consts[109]))
if t!=0{goto e
}
H= *(*int32)(unsafe.Add(a,_consts[118]))
k=m.T0[H].(func(*base.Module,int32)int32)(m,2048)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k==0{d=f
e=g
goto b
}
c=k
d:l=0
base.MemoryFill(m,c,l,int32(2048))
d=c
e=l
b: *_i32(a,uint32(l0))=d
return e
a:return 0
e:u= *(*int32)(unsafe.Add(a,_consts[117]))
j=m.T0[u].(func(*base.Module,int32)int32)(m,2048)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[119]))
if uint32(w)<=2047{goto f
}
g:n= *(*int64)(unsafe.Add(a,_consts[120]))
if n<=0{goto c
}
o=base.I64_extend_i32_s(j)
p=int64(*(*uint32)(unsafe.Add(a,_consts[112])))
if n-o<=p{goto h
}
*(*int32)(unsafe.Add(a,_consts[121]))=0
c:x= *(*int32)(unsafe.Add(a,_consts[118]))
b=m.T0[x].(func(*base.Module,int32)int32)(m,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{d=f
e=g
goto b
}
z= *(*int32)(unsafe.Add(a,_consts[110]))
A=m.T0[z].(func(*base.Module,int32)int32)(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *(*int32)(unsafe.Add(a,_consts[112]))
h=A+C
*(*int32)(unsafe.Add(a,_consts[112]))=h
D= *(*int32)(unsafe.Add(a,_consts[122]))
if uint32(D)<uint32(h){goto i
}
j:E=28166884
F= *(*int32)(unsafe.Add(a,_consts[113]))
i=F+1
*(*int32)(unsafe.Add(a,_consts[113]))=i
G= *(*int32)(unsafe.Add(a,_consts[123]))
if uint32(i)<=uint32(G){c=b
goto d
}
*(*int32)(unsafe.Add(a,_consts[123]))=i
c=b
goto d
f: *(*int32)(unsafe.Add(a,_consts[119]))=2048
goto g
h: *(*int32)(unsafe.Add(a,_consts[121]))=1
q= *(*int64)(unsafe.Add(a,_consts[124]))
if q==0{goto c
}
if p<q-o{goto c
}
*_i32(a,uint32(l0))=0
return 7
i: *(*int32)(unsafe.Add(a,_consts[122]))=h
goto j
}
func Fn24625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var k,c,f,l,g,n,o,p,q,r,s,t,d,u,h,v int32
var w,x,y,i,z,A,B,C,e,D,E,j,F,G,H,I int32
var b int32
k=m.G0
c=k-32
m.G0=c
*_i32(a,uint32(l6))=0
f=int32(*_u8(a,uint32(l2)+144))
if f&2!=0{goto f
}
y= *_i32(a,uint32(l0)+8)
i=Fn24281(m,l2,l3,l4,l6)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if i!=0{b=i
goto a
}
if l5!=0{goto g
}
e= *_i32(a,uint32(l2))
if e==0{goto h
}
D= *_i32(a,uint32(e)+8)
E= *_i32(a,uint32(e)+12)
j=base.B2i32(uint32(E)<=uint32(D))
i:if j!=0{goto d
}
e:F= *_i32(a,uint32(y))
G= *_i32(a,uint32(l2)+140)
H=Fn25521(m,F,G)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H< -900{b=55
goto a
}
d:b=0
a:m.G0=c+32
return b
f:if f&1!=0{goto j
}
d=55
if l1==0{b=d
goto a
}
u=int32(*_u8(a,uint32(l1)+1075))
if u&64==0{b=d
goto a
}
h= *_i32(a,uint32(l1)+2064)
if h!=0{goto k
}
l:w= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(c))=w
Fn24489(m,l1,9049343,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
b=d
goto a
j:if l1==0{goto c
}
l=int32(*_u8(a,uint32(l1)+1075))
if l&64==0{goto c
}
g= *_i32(a,uint32(l1)+2064)
if g!=0{goto m
}
n:o= *_i32(a,uint32(l0))
p= *_i32(a,uint32(o)+8)
if p<=0{goto c
}
q= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(c)+16)=q
Fn24491(m,l1,l0,8903987,c+16)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
c:if l5!=0{goto o
}
p: *_i32(a,uint32(l6))=l4
goto d
m:n= *_i32(a,uint32(g)+4)
if n<=0{goto c
}
goto n
b:return 0
o:s=int32(*_u8(a,uint32(l2)+144))
t=s|64
*_u8(a,uint32(l2)+144)=uint8(t)
goto p
k:v= *_i32(a,uint32(h)+4)
if v<=0{b=d
goto a
}
goto l
g:A= *_i32(a,uint32(l6))
if l4!=A{goto e
}
B=int32(*_u8(a,uint32(l2)+144))
C=B|64
*_u8(a,uint32(l2)+144)=uint8(C)
goto e
h:j=1
goto i
}
func Fn25240(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,n,o,g,c,p,b,q,h,r,s,i,t,u,j,v int32
var w,x,y,k,z,A,B,C,e,D,E,l,F,G,H,I int32
var f int32
d=l3
n=l4
o=m.G0
g=32
c=o-g
m.G0=c
*_i32(a,uint32(c)+28)=0
p= *(*int32)(unsafe.Add(a,_consts[125]))
b=m.T0[p].(func(*base.Module,int32,int32)int32)(m,1,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if b==0{goto d
}
h=b+4
Fn24797(m,h,l2)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_u8(a,uint32(b)+29)=uint8(n)
*_u8(a,uint32(b)+28)=uint8(d)
*_i64(a,uint32(b)+16)=25
s=int32(*_u8(a,uint32(b)+30))
if l5!=0{goto e
}
i=0
f:t=s&251|i
*_u8(a,uint32(b)+30)=uint8(t)
if l1==0{goto b
}
u=int32(*_u8(a,uint32(l1)+1075))
if u&64==0{goto b
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto g
}
x= *(*int32)(unsafe.Add(a,_consts[126]))
if x<=0{goto b
}
h:if uint32(d)<=7{goto i
}
k=9335120
j:z= *_i32(a,uint32(l2)+4)
A=int32(*_u16(a,uint32(l2)+20))
B=int32(*_u8(a,uint32(b)+29))
*_i32(a,uint32(c)+12)=B
*_i32(a,uint32(c)+8)=A
*_i32(a,uint32(c)+4)=z
*_i32(a,uint32(c))=k
Fn24497(m,l1,8432866,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b:e=Fn24308(m,c+28,27921624,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(c)+28)
if e!=0{goto k
}
l=E
l: *_i32(a,uint32(l0))=l
if e==0{f=0
goto c
}
Fn24796(m,h)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn25249(m,l1,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[H].(func(*base.Module,int32))(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f=e
c:m.G0=c+32
return f
a:return 0
d: *_i32(a,uint32(l0))=0
f=27
goto c
e:i=4
goto f
g:v= *_i32(a,uint32(j)+4)
if v<=0{goto b
}
w= *(*int32)(unsafe.Add(a,_consts[126]))
if 0<w{goto h
}
goto b
i:y= *_i32(a,uint32(d<<2)+uint32(_consts[128]))
k=y
goto j
k:l=0
goto l
}
func Fn25823(m*base.Module,l0 int32){a:=m.M
var j,y,z,A,b,k,l,B,C,d,c,n,o,p,q,e int32
var D,r,s,f,t,E,F,u,v,g,w,x,G,h,H,i int32
var I int64
j=0
y=m.G0
z=m.G4
if y-z<65536{goto d
}
A=m.G0
b=A-864
m.G0=b
if l0!=0{goto e
}
f:m.G0=b+864
return
d:base.Wasm_trap_unreachable()
for{}
e:k=856
base.MemoryCopy(m,b+8,l0,k)
base.MemoryFill(m,l0,int32(0),k)
l= *_i32(a,uint32(b)+768)
if l!=0{goto g
}
Fn38023(m,l0)
a=m.M
h:C=m.G0
d=C-192
m.G0=d
c=b+8
n=b+176
o= -1
p=j
q=j
i:if o!=1{goto j
}
f=p
t=q
k:if t!=0{goto a
}
*_i32(a,uint32(b+180))=0
*_i32(a,uint32(c)+164)=16655
*_i32(a,uint32(n))=d+16
Fn25824(m,c,f)
a=m.M
E=m.ExcPending
if E!=0{goto l
}
a:i=0
*_i32(a,uint32(n))=i
*_i32(a,uint32(c)+172)=i
*_i32(a,uint32(c)+164)=i
m:m.G0=d+192
goto f
g:m.T0[l].(func(*base.Module,int32,int32))(m,b+8,l0)
a=m.M
B=m.ExcPending
if B==0{goto h
}
b:return
j:if c==0{goto m
}
e= *_i32(a,uint32(c)+168)
if e==0{goto a
}
if c==e{goto a
}
D= *_i32(a,uint32(c)+172)
if D==0{goto a
}
r=d+16
s=d+12
if s!=0{*_i32(a,uint32(r)+4)=1
*_i32(a,uint32(r))=s
f=e
t=0
goto k
}
base.Wasm_trap_unreachable()
for{}
l:F=int32(m.ExcTag)
I=int64(m.ExcVals[0])
m.ExcPending=0
if F!=0{m.ExcPending=1
goto b
}
u=int32(I)
m.G0=d
v= *_i32(a,uint32(u+4))
g= *_i32(a,uint32(u))
w=d+12
x= *_i32(a,uint32(g)+4)
if x==0{goto c
}
if w==0{goto c
}
G= *_i32(a,uint32(g))
if G==w{goto n
}
h=0
o:if h==0{goto p
}
o=h
p=f
q=v
goto i
c:base.Wasm_trap_unreachable()
for{}
n:h=x
goto o
p:Fn14365(m,g,v)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
}
func Fn25962(m*base.Module,l0 int32){a:=m.M
var C,h,D,e,c,o,p,i,q,r,E,j,F,G,H,k int32
var s,t,f,I,J,K,b,L,N,O,g,u,P,Q,R,S int32
var T,U,V,v,W,l,w,X,x,Y,Z,aa,y,ab,z,ac int32
var A,ad int32
var B,n,d int64
C= *_i32(a,uint32(l0)+28)
if C!=0{goto c
}
d:d=0
*_i64(a,uint32(l0)+232)=d
*_i64(a,uint32(l0)+204)=d
*_i64(a,uint32(l0)+176)=d
*_i64(a,uint32(l0)+148)=d
*_i64(a,uint32(l0)+120)=d
*_i64(a,uint32(l0)+92)=d
*_i64(a,uint32(l0)+64)=d
*_i64(a,uint32(l0)+36)=d
*_i32(a,uint32(l0)+28)=0
z= *_i32(a,uint32(l0)+264)
if z!=0{goto e
}
f:A= *_i32(a,uint32(l0)+268)
if A!=0{goto g
}
h:return
c:h=0
i:D= *_i32(a,uint32(l0)+20)
e=D+h*28
c= *_i32(a,uint32(e))
if c!=0{goto j
}
k:f= *_i32(a,uint32(e)+8)
if f!=0{goto l
}
m:b= *_i32(a,uint32(e)+12)
if b!=0{goto n
}
o:y=h+1
ab= *_i32(a,uint32(l0)+28)
if uint32(y)<uint32(ab){h=y
goto i
}
goto d
j:o= *_i32(a,uint32(c)+8)
if o!=0{goto p
}
q:t= *_i32(a,uint32(c))
if t!=0{goto r
}
s:B=0
*_i64(a,uint32(c)+8)=B
*_i64(a,uint32(c))=B
Fn38023(m,c)
a=m.M
*_i32(a,uint32(e))=0
goto k
p:p=0
i=p
q=o
r=p
t:E= *_i32(a,uint32(c))
j=E+i
F= *_i32(a,uint32(j+8))
if F!=0{goto u
}
k=q
v:s=r+1
if uint32(s)<uint32(k){i=i+48
q=k
r=s
goto t
}
goto q
u:G= *_i32(a,uint32(j))
Fn38023(m,G)
a=m.M
*_i64(a,uint32(j))=0
H= *_i32(a,uint32(c)+8)
k=H
goto v
r:Fn38023(m,t)
a=m.M
goto s
l:I= *_i32(a,uint32(l0)+264)
if f==I{goto b
}
J= *_i32(a,uint32(l0)+268)
if f==J{goto b
}
Fn25941(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b: *_i32(a,uint32(e)+8)=0
goto m
a:return
n:L=m.G0
N=m.G4
if L-N<65536{goto w
}
O=m.G0
m.G0=O-32
g= *_i32(a,uint32(b)+160)
if g!=0{goto x
}
y:P= *_i32(a,uint32(b)+12)
if P!=0{goto z
}
A:U= *_i32(a,uint32(b)+60)
if U!=0{goto B
}
C:v=0
*_i32(a,uint32(b)+60)=v
*_i64(a,uint32(b)+52)=0
Fn25955(m,b+68)
a=m.M
Fn25955(m,b+136)
a=m.M
Fn25955(m,b+144)
a=m.M
W= *_i32(a,uint32(b)+156)
if W!=0{goto D
}
E:Z= *_i32(a,uint32(b)+152)
Fn38023(m,Z)
a=m.M
*_i64(a,uint32(b)+152)=0
Fn38023(m,b)
a=m.M
aa=m.G0
m.G0=aa+32
*_i32(a,uint32(e)+12)=0
goto o
w:base.Wasm_trap_unreachable()
for{}
x:u= *_i32(a,uint32(g))
if u!=0{goto F
}
G:Fn25955(m,g+144)
a=m.M
Fn38023(m,g)
a=m.M
goto y
F:Fn25935(m,u)
a=m.M
goto G
z:Q= *_i32(a,uint32(b)+48)
if Q!=0{goto H
}
I: *_i32(a,uint32(b)+48)=0
n=0
*_i64(a,uint32(b)+40)=n
*_i64(a,uint32(b)+32)=n
*_i64(a,uint32(b)+24)=n
goto A
H:R= *_i32(a,uint32(b)+24)
Fn38023(m,R)
a=m.M
S= *_i32(a,uint32(b)+28)
Fn38023(m,S)
a=m.M
T= *_i32(a,uint32(b)+32)
Fn38023(m,T)
a=m.M
goto I
B:V= *_i32(a,uint32(b)+52)
Fn38023(m,V)
a=m.M
goto C
D:l=20
w=v
J:X= *_i32(a,uint32(b)+152)
Fn25955(m,X+l)
a=m.M
x=w+1
Y= *_i32(a,uint32(b)+156)
if uint32(x)<uint32(Y){l=l+28
w=x
goto J
}
goto E
e:Fn25941(m,z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+264)=0
goto f
g:Fn25941(m,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+268)=0
goto h
}
func Fn26977(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,k,l,n,o,p,q,r,v,w,x,f,s,g,h,b int32
var i,t,y,c,d,j,z,u,A,B,C int32
e=0
k=1
l=(l5+k)>>(uint(k)%32)
if e<l{n=l
}else{n=e
}
o=1
p=(l4+o)>>(uint(o)%32)
q=0
if q<p{r=p
}else{r=q
}
v= *_i32(a,uint32(l0)+216)
w= *_i32(a,uint32(v)+76)
x= *_i32(a,uint32(l0)+484)
f=1
s=(x+f)>>(uint(f)%32)
g=e
h=w+s*int32(uint32(l2)>>(uint(f)%32))<<3+l3<<2&-8
for{if base.B2i32(g==n)==0{b=h
i=0
for{if i!=r{t=0
*_i32(a,uint32(b))=t
y=255
*_u8(a,uint32(b)+4)=uint8(y)
c=t
d=l1+10
for{if c==2{break
}
j=int32(*_i8(a,uint32(c+(l1+8)+8)))
if j<=0{}else{z=int32(*_u8(a,uint32(l0+16016+j)))
if z!=0{}else{u=d-2
A=int32(*_u16(a,uint32(u)))
if uint32((A-4096)&65535)<57345{}else{B=int32(*_u16(a,uint32(d)))
if uint32((B-4096)&65535)<57345{}else{*_u8(a,uint32(b)+4)=uint8(j)
C= *_i32(a,uint32(u))
*_i32(a,uint32(b))=C
}
}
}
}
c=c+1
d=d+4
continue
break
}
b=b+8
i=i+1
continue
}
break
break
}
g=g+1
h=h+s<<3
continue
}
break
break
}
return
}
func Fn27043(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,aj,b,p,q,ak,al,e,r,s,t,u,v,w,x,y int32
var z,A,B,C,D,E,F,G,H,I,J,K,L,N int32
var f,O,c,am,an,ao,ap,g,P,Q,h,R,S,T,i,U int64
var V,j,W,X,Y,k,Z,aa,l,ab,ac,ad,n,ae,af,o int64
var ag,ah,ai int64
d=0
aj=m.G0
b=aj-16
m.G0=b
p= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=p
q= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+4)=q
ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+8)=ak
al= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=al
f=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
e=l2<<8+25277216
r= *_i32(a,uint32(e-2432))
O=f+base.I64_extend_i32_s(r*p)
s=q*r
c=base.I64_extend_i32_u(l2)
am=(O+base.I64_extend_i32_s(d-s))>>(uint(c)%64)
*_u32(a,uint32(b)+4)=uint32(am)
an=(O+base.I64_extend_i32_s(s))>>(uint(c)%64)
*_u32(a,uint32(b))=uint32(an)
t= *_i32(a,uint32(e-2496))
u= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(l1)+12)
w= *_i32(a,uint32(e-2368))
ao=(f+base.I64_extend_i32_s(t*u)+base.I64_extend_i32_s(v*w))>>(uint(c)%64)
*_u32(a,uint32(b)+12)=uint32(ao)
ap=(base.I64_extend_i32_s(d-v*t)+(f+base.I64_extend_i32_s(u*w)))>>(uint(c)%64)
*_u32(a,uint32(b)+8)=uint32(ap)
x= *_i32(a,uint32(b)+12)
y= *_i32(a,uint32(b))
z=x+y
A=int32(*_i8(a,uint32(l3)+3))
if d<A{g=1
P=g<<(uint(base.I64_extend_i32_u(A)-g)%64)
Q=0-P
h=base.I64_extend_i32_s(z)
R=P-g
if h<R{S=h
}else{S=R
}
if h<Q{T=Q
}else{T=S
}
B=base.I32_wrap_i64(T)
}else{B=z
}
*_i32(a,uint32(l1))=B
C= *_i32(a,uint32(b)+8)
D= *_i32(a,uint32(b)+4)
E=C+D
F=int32(*_i8(a,uint32(l3)+3))
if 0<F{i=1
U=i<<(uint(base.I64_extend_i32_u(F)-i)%64)
V=0-U
j=base.I64_extend_i32_s(E)
W=U-i
if j<W{X=j
}else{X=W
}
if j<V{Y=V
}else{Y=X
}
G=base.I32_wrap_i64(Y)
}else{G=E
}
*_i32(a,uint32(l1)+4)=G
H=D-C
I=int32(*_i8(a,uint32(l3)+3))
if 0<I{k=1
Z=k<<(uint(base.I64_extend_i32_u(I)-k)%64)
aa=0-Z
l=base.I64_extend_i32_s(H)
ab=Z-k
if l<ab{ac=l
}else{ac=ab
}
if l<aa{ad=aa
}else{ad=ac
}
J=base.I32_wrap_i64(ad)
}else{J=H
}
*_i32(a,uint32(l1)+8)=J
K=y-x
L=int32(*_i8(a,uint32(l3)+3))
if 0<L{n=1
ae=n<<(uint(base.I64_extend_i32_u(L)-n)%64)
af=0-ae
o=base.I64_extend_i32_s(K)
ag=ae-n
if o<ag{ah=o
}else{ah=ag
}
if o<af{ai=af
}else{ai=ah
}
N=base.I32_wrap_i64(ai)
}else{N=K
}
*_i32(a,uint32(l1)+12)=N
m.G0=b+16
return
}
func Fn27105(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,l,j,f,g,h,d,c,n,b,i,o,p,q,e int32
var r,s,t,u,v,w,x,y,z,A,B,C,D int64
k= *_i32(a,uint32(l0)+uint32(_consts[129]))
l=int32(*_u8(a,uint32(k)+77))
if l!=0{j=1336
}else{j=4008
}
f=l0+560
g=l0+592
h=l0+624
d=0
for{if base.B2i32(d==j)==0{c=l1+d
n=int32(*_u8(a,uint32(c+16)))
if n==0{r= *_i64(a,uint32(f)+24)
*_i64(a,uint32(c+120))=r
s= *_i64(a,uint32(f)+16)
*_i64(a,uint32(c+112))=s
t= *_i64(a,uint32(f)+8)
*_i64(a,uint32(c+104))=t
u= *_i64(a,uint32(f))
*_i64(a,uint32(c+96))=u
i=l0+7952
}else{b=c+96
if d==1336{v= *_i64(a,uint32(g)+24)
*_i64(a,uint32(b)+24)=v
w= *_i64(a,uint32(g)+16)
*_i64(a,uint32(b)+16)=w
x= *_i64(a,uint32(g)+8)
*_i64(a,uint32(b)+8)=x
y= *_i64(a,uint32(g))
*_i64(a,uint32(b))=y
i=l0+8560
}else{z= *_i64(a,uint32(h)+24)
*_i64(a,uint32(b)+24)=z
A= *_i64(a,uint32(h)+16)
*_i64(a,uint32(b)+16)=A
B= *_i64(a,uint32(h)+8)
*_i64(a,uint32(b)+8)=B
C= *_i64(a,uint32(h))
*_i64(a,uint32(b))=C
i=l0+9168
}
}
base.MemoryCopy(m,c+136,i,int32(608))
d=d+1336
continue
}
break
break
}
o= *_i32(a,uint32(l0)+512)
*_i32(a,uint32(l1)+8)=o
p= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l1)+uint32(_consts[93]))=p
q= *_i32(a,uint32(l0)+uint32(_consts[129]))
e=0
base.MemoryFill(m,l1+6876,e,int32(4096))
*_i32(a,uint32(l1)+uint32(_consts[130]))=e
*_i32(a,uint32(l1)+uint32(_consts[131]))=e
*_u8(a,uint32(l1)+uint32(_consts[132]))=uint8(e)
*_u16(a,uint32(l1)+uint32(_consts[133]))=uint16(e)
D= *_i64(a,uint32(q)+96)
*_i64(a,uint32(l1)+uint32(_consts[134]))=D
return
}
func Fn27579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var j,k,l,b,c,e,d,f,g,h,i,n,o,w,p,q int32
var r,s,x,t,u,v,y,z int32
j=0
if j<l5{k=l5
}else{k=j
}
l=l2&31
b=int32(*_u8(a,uint32(l4)+uint32(_consts[135])))
c=int32(*_u8(a,uint32(l4)+uint32(_consts[136])))
e=l1
d=l0+248
f=k
g=l1+96
h=l0+4344
i=l0+4332
for{if f!=0{n= *_i32(a,uint32(d-4))
o=int32(uint32(c)>>(uint(n)%32))
if o!=0{w= *_i32(a,uint32(i))
base.MemoryCopy(m,w+l3>>(uint(n)%32),e,o)
}else{}
p= *_i32(a,uint32(d))
q=int32(uint32(b)>>(uint(p)%32))
if q!=0{base.MemoryCopy(m,h+int32(uint32(l)>>(uint(p)%32)),g,q)
}else{}
e=e+c
d=d+1336
f=f-1
g=b+g
h=h+32
i=i+4
continue
}
break
break
}
r=0
s=base.B2i32(c==r)
if s==r{x= *_i32(a,uint32(l0)+uint32(_consts[137]))
base.MemoryCopy(m,x+l3,l1+192,c)
}else{}
t=0
u=base.B2i32(b==t)
if u==t{base.MemoryCopy(m,l0+l+4444,l1+224,b)
}else{}
v= *_i32(a,uint32(l1)+256)
*_i32(a,uint32(l0)+uint32(_consts[138]))=v
y= *_i32(a,uint32(l1)+260)
*_i32(a,uint32(l0)+uint32(_consts[139]))=y
if s==0{base.MemoryCopy(m,v,l1+264,c)
}else{}
if u==0{z= *_i32(a,uint32(l0)+uint32(_consts[139]))
base.MemoryCopy(m,z,l1+296,b)
}else{}
return
}
func Fn29214(m*base.Module,l0 int32){d:=m.M
var a,e,f,b,H,c,g,I,p,q,r,h,s,t,i,u int32
var v,j,w,x,k,y,z,l,A,B,n,C,D,o,E,F int32
var G int32
a=0
e=l0
for{if a==256{break
}
q=1
r=int32(uint32(a)>>(uint(q)%32))
if a&q!=0{h=r^ -2097792136
}else{h=r
}
s=1
t=int32(uint32(h)>>(uint(s)%32))
if h&s!=0{i=t^ -2097792136
}else{i=t
}
u=1
v=int32(uint32(i)>>(uint(u)%32))
if i&u!=0{j=v^ -2097792136
}else{j=v
}
w=1
x=int32(uint32(j)>>(uint(w)%32))
if j&w!=0{k=x^ -2097792136
}else{k=x
}
y=1
z=int32(uint32(k)>>(uint(y)%32))
if k&y!=0{l=z^ -2097792136
}else{l=z
}
A=1
B=int32(uint32(l)>>(uint(A)%32))
if l&A!=0{n=B^ -2097792136
}else{n=B
}
C=1
D=int32(uint32(n)>>(uint(C)%32))
if n&C!=0{o=D^ -2097792136
}else{o=D
}
E=1
F=int32(uint32(o)>>(uint(E)%32))
if o&E!=0{G=F^ -2097792136
}else{G=F
}
*(*int32)(unsafe.Add(d,uint32(e)))=G
a=a+1
e=e+4
continue
break
}
f=l0
b=0
for{if b==256{break
}
H= *(*int32)(unsafe.Add(d,uint32(l0+b<<2)))
c=1024
g=H
for{if c==8192{break
}
I= *(*int32)(unsafe.Add(d,uint32(l0+g&255<<2)))
p=I^int32(uint32(g)>>8)
*(*int32)(unsafe.Add(d,uint32(f+c)))=p
c=c+1024
g=p
continue
break
}
f=f+4
b=b+1
continue
break
}
return
}
func Fn29319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,z,b,t,u,h,i,j,A,v,k,c,e,l,d,n int32
var o,B,C,w,p,q,r,D,E,s,x,y int32
var f int64
g=0
z=m.G0
b=z-32
if l1<=g{goto b
}
if l1!=0{goto c
}
d:f=0
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
v=0
if v<l3{goto e
}
k=v
f:c=g
e=g
g:if base.B2i32(c<l1)&base.B2i32(e<l3)==0{goto h
}
p=k
q=b
r=l2
i:if p!=0{goto j
}
x=e
k:c=c+1
e=x
goto g
a:return y
b:t=0
if t<l3{goto l
}
u=t
m:h=l2
i=l5
j=u
n:if j==0{y=l3
goto a
}
A=int32(*_u16(a,uint32(h)))
*_i32(a,uint32(i))=A
h=h+2
i=i+4
j=j-1
goto n
l:u=l3
goto m
c:base.MemoryFill(m,l4,int32(0),l1)
goto d
e:k=l3
goto f
h:l=l2
d=0
n=b
o=k
o:if o==0{y=d
goto a
}
B= *_i32(a,uint32(n))
if B==0{goto p
}
w=d
q:l=l+2
d=w
n=n+4
o=o-1
goto o
p:C=int32(*_u16(a,uint32(l)))
*_i32(a,uint32(l5+d<<2))=C
w=d+1
goto q
r:p=p-1
q=q+4
r=r+2
goto i
j:D=int32(*_u16(a,uint32(r)))
E=int32(*_u16(a,uint32(l0+c<<1)))
if D!=E{goto r
}
s=1
*_i32(a,uint32(q))=s
*_u8(a,uint32(l4+c))=uint8(s)
x=e+s
goto k
}
func Fn29555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int64{a:=m.M
var X,b,Y,Z,aa,j,x,ab,ac,ad,k,y,f,l,ae,af int32
var z,A,n,o,p,q,B,ag,ah,ai,C,r,s,D,E,g int32
var aj,d,ak,al,am,F,an,ao,G,e,ap,H,I,aq,ar,J int32
var as int32
var h,t,c,i,u,K,L,at,au,N,O,av,aw int64
var v,w,P,Q,ax,R,ay,S,T,U,az,V,W float64
_=ap
X=m.G0
b=X-16
m.G0=b
Y= *_i32(a,uint32(l1<<4)+uint32(_consts[140]))
Z=int32(*_u8(a,uint32(l1)+uint32(_consts[141])))
aa=int32(*_u8(a,uint32(l1)+uint32(_consts[142])))
j=Z*aa
x=l0+l1<<6+29392
ab= *_i32(a,uint32(l0)+uint32(_consts[143]))
ac=int32(*_u8(a,uint32(ab)+140))
if ac&8!=0{ad= *_i32(a,uint32(l0)+uint32(_consts[144]))
k=ad<<1-16
}else{k=0
}
y=1
f=0
h=9223372036854775807
for{l=base.I32_extend8_s(f)
if l<base.I32_extend8_s(Y){ae= *_i32(a,uint32(l1<<4)+uint32(_consts[145]))
af= *_i32(a,uint32(ae+l4<<6+l<<2))
z=0
if z<j{A=j
}else{A=z
}
n=l2
o=l3
p=af+24798208
q=A
t=0
for{if q!=0{B= -32768
ag=int32(*_i16(a,uint32(o)))
ah=int32(*_u8(a,uint32(p)))
ai=int32(*_i16(a,uint32(n)))
C=ag*ah+ai<<6
if C<=B{r=B
}else{r=C
}
if 32767<=r{s=32767
}else{s=r
}
D=1
E=2
n=n+E
o=o+E
p=p+D
q=q-D
t=t+base.I64_extend_i32_u(s*s)
continue
}
break
break
}
c=int64(uint64(int64(uint64(t+2048)>>12)+base.I64_extend_i32_s(y<<(uint(k)%32)>>(uint(y)%32)))>>(uint(base.I64_extend_i32_u(k))%64))
g=b+12
aj=m.G0
d=aj-16
m.G0=d
ak= *_i32(a,uint32(l0)+uint32(_consts[143]))
al=int32(*_u8(a,uint32(ak)+140))
if al&8!=0{am= *_i32(a,uint32(l0)+uint32(_consts[144]))
F=am-5
}else{F=3
}
if c==0{if g!=0{*_i32(a,uint32(g))=0
}else{}
if b==0{}else{*_i64(a,uint32(b))=0
}
}else{v=base.F64_convert_i32_s(j)
w=base.F64_div(base.F64_convert_i64_s(c),v)
an= *_i32(a,uint32(l0+0)+68)
ao=int32(*_i16(a,uint32(an)+2))
G=ao>>(uint(F)%32)
P=base.F64_convert_i32_u(G)
if 1<G{Q=base.F64_mul(P,P)
}else{Q=float64(1)
}
ax=Fn37884(m,base.F64_div(w,Q))
a=m.M
Fn29535(m,l1,w,ax,d)
a=m.M
R=float64(0)
ay= *_f64(a,uint32(d))
S=base.F64_mul(ay,v)
if base.F64_lt(S,R)!=0{T=R
}else{T=S
}
e=base.I32_trunc_sat_f64_s(base.F64_add(T,float64(0.5)))
if e==0{L=c<<4
I=0
}else{U=float64(0)
az= *_f64(a,uint32(d)+8)
V=base.F64_mul(base.F64_mul(w,az),v)
if base.F64_lt(V,U)!=0{W=U
}else{W=V
}
i=base.I64_trunc_sat_f64_s(base.F64_add(W,float64(0.5)))
u=int64(*_i32(a,uint32(l0)+uint32(_consts[146])))
ap=base.B2i32(i<<7+(u*base.I64_extend_i32_s(e)+256)>>9<c<<11)
if i<<7+(u*base.I64_extend_i32_s(e)+256)>>9<c<<11{K=i
}else{K=c<<4
}
if i<<7+(u*base.I64_extend_i32_s(e)+256)>>9<c<<11{H=e
}else{H=0
}
L=K
I=H
}
if g!=0{*_i32(a,uint32(g))=I
}else{}
if b==0{}else{*_i64(a,uint32(b))=L
}
}
m.G0=d+16
at= *_i64(a,uint32(b))
aq= *_i32(a,uint32(b)+12)
ar= *_i32(a,uint32(x+l<<2))
J=aq+ar
*_i32(a,uint32(b)+12)=J
au=int64(*_i32(a,uint32(l0)+uint32(_consts[146])))
N=at<<7+(au*base.I64_extend_i32_s(J)+256)>>9
if N<h{*_u8(a,uint32(l5))=uint8(f)
*_i64(a,uint32(l6))=c
O=N
}else{O=h
}
f=f+1
h=O
continue
}
break
break
}
as=int32(*_i8(a,uint32(l5)))
av=int64(*_i32(a,uint32(x+as<<2)))
aw=int64(*_i32(a,uint32(l0)+uint32(_consts[146])))
m.G0=b+16
return h-(av*aw+256)>>9
}
func Fn29794(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,e,i,j,k,f,l,n,o,g,p,q,r,s,t int32
var h,u,v,w,x,d int32
c=int32(*_u8(a,uint32(l2)+132))
b=int32(*_u8(a,uint32(l2)+2))
e= *_i32(a,uint32(l0)+uint32(_consts[147]))
switch e-1{case 0:goto f
case 1:goto a
case 2:goto g
default:}
if e<4{goto a
}
n= *_i32(a,uint32(l0)+uint32(_consts[154]))
if 5<=n{goto h
}
if c!=0{goto c
}
a:g=int32(*_u16(a,uint32(l2)+155))
if g&128==0{goto i
}
j:if uint32((b-25)&255)<244{goto b
}
q= *_i32(a,uint32(l0)+uint32(_consts[155]))
if q==2147483647{goto b
}
r=int32(*_u8(a,uint32(l0)+uint32(_consts[156])))
if r!=0{goto b
}
return 1
c:return 0
g:if int32(1)<<(uint(b)%32)&20512768!=0{goto k
}
f=0
l:if f!=0{goto a
}
if b==22{goto a
}
if c==0{goto a
}
l= *_i32(a,uint32(l1)+uint32(_consts[149]))
if l<128{goto c
}
goto a
f:i= *_i32(a,uint32(l1)+uint32(_consts[148]))
j= *_i32(a,uint32(l1)+uint32(_consts[149]))
k=base.I32_div_s(j*48,int32(-256))
if uint32(k- -64)<=uint32(i){goto a
}
goto c
k:f=base.B2i32(uint32(b)<=24)
goto l
h:o= *_i32(a,uint32(l1)+uint32(_consts[149]))
if o<71{goto a
}
if c!=0{goto c
}
goto a
d:return d
b:v= *_i32(a,uint32(l0)+uint32(_consts[151]))
if v==0{goto e
}
w=int32(*_u8(a,uint32(l0+g&7)+uint32(_consts[153])))
switch w{case 0,2:goto e
default:d=1
goto d
}
m:s= *_i32(a,uint32(l0)+uint32(_consts[150]))
if s==0{goto b
}
t=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if t!=0{goto b
}
h=1
u=int32(*_u8(a,uint32(l0)+uint32(_consts[158])))
if u!=h{d=h
goto d
}
goto b
i:p=int32(*_i8(a,uint32(l2)+16))
if p<=0{goto m
}
goto j
e:x= *_i32(a,uint32(l0)+uint32(_consts[152]))
d=base.B2i32(x!=0)
goto d
}
func Fn29796(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,v,w,c,k,l,x,y,z,A,n,d,B,C,o,e int32
var f,D,E,F,G,g,H,I,p,h,J,K,L,N,i,q int32
var r,s,t,u,O,j int32
b=0
if l1==b{j=b
goto a
}
v=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
if v!=2{j=b
goto a
}
w=int32(*_u8(a,uint32(l1)+uint32(_consts[160])))
c=w*60+l0+31764
k=l1+25620512
d:l=int32(*_u8(a,uint32(k)))
if base.B2i32(l2==l)==0{goto e
}
x= *_i32(a,uint32(l0)+uint32(_consts[161]))
y= *_i32(a,uint32(x))
z=int32(*_u8(a,uint32(y)))
A=int32(*_u8(a,uint32(z)+uint32(_consts[162])))
n=A<<2
d=int32(*_u8(a,uint32(l0)+uint32(_consts[163])))
B= *_i32(a,uint32(l0)+uint32(_consts[139]))
C= *_i32(a,uint32(l0)+uint32(_consts[138]))
o=int32(*_u8(a,uint32(C)))
e=int32(*_u8(a,uint32(l0)+uint32(_consts[164])))
if e!=1{g=o
goto b
}
f= *_i32(a,uint32(l0)+uint32(_consts[165]))
D=int32(*_u8(a,uint32(f)+155))
if D&128==0{goto f
}
g:F=int32(*_u8(a,uint32(f)))
G=int32(*_u8(a,uint32(F)+uint32(_consts[166])))
g=G
b:H= *_i32(a,uint32(n)+uint32(_consts[167]))
I= *_i32(a,uint32(n)+uint32(_consts[168]))
p=int32(*_u8(a,uint32(B)))
if d&1==0{i=p
goto c
}
h= *_i32(a,uint32(l0)+uint32(_consts[169]))
J=int32(*_u8(a,uint32(h)+155))
if J&128==0{goto h
}
i:L=int32(*_u8(a,uint32(h)))
N=int32(*_u8(a,uint32(L)+uint32(_consts[170])))
i=N
c:q=base.B2i32(H<=i&255)
r=base.B2i32(I<=g)
if d&1!=0{goto j
}
s=0
k:if e!=0{goto l
}
t=s
m:if d&e!=0{goto n
}
u=t
o:O= *_i32(a,uint32(c+u*20))
j=O
a:return j
e:c=c+4
k=l+25622432
goto d
f:E=int32(*_i8(a,uint32(f)+16))
if E<=0{g=o
goto b
}
goto g
h:K=int32(*_i8(a,uint32(h)+16))
if K<=0{i=p
goto c
}
goto i
j:s=q
goto k
l:t=r
goto m
n:u=q+r
goto o
}
func Fn29831(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,l,b,E,d,n,o,F,G,H,I,J,p,e,q,K int32
var f,g,r,s,L,N,O,t,u,v,w,x,P,h,i,y int32
var Q,R,S,z,A,B,T,j,k,C,U,V,W,D int32
_,_=R,V
c=0
l= *_i32(a,uint32(l1)+24)
b= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l1))
d= *_i32(a,uint32(E))
if int32(1)<<(uint(d)%32)&4154!=0{goto d
}
n=c
e:if base.B2i32(n==0)&base.B2i32(uint32(d-11)<4294967292)!=0{goto b
}
o= *_i32(a,uint32(l0)+104)
if o==0{goto b
}
F= *_i32(a,uint32(l0)+20)
G= *_i32(a,uint32(l0)+32)
H= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l0)+12)
Fn29859(m,F,G,o,H,I,b,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b:p=1
e=(b+p)>>(uint(p)%32)
if b<=0{goto f
}
q= *_i32(a,uint32(l0)+32)
K= *_i32(a,uint32(l0)+20)
f=b
g=K
r=c
g:s=Fn30187(m,l,f,g,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn30188(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
t=N+r
u=f-s
if 0<u{f=u
g=g+s*q
r=t
goto g
}
v=t
h:if 0<e{goto i
}
c:return v
d:n=base.B2i32(uint32(d)<=12)
goto e
a:return 0
f:v=c
goto h
i:w= *_i32(a,uint32(l1)+28)
x= *_i32(a,uint32(l0)+36)
P= *_i32(a,uint32(l0)+24)
h=P
i=e
j:y=Fn30187(m,w,i,h,x)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn30188(m,w)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
z=i-y
if 0<z{h=h+y*x
i=z
goto j
}
A= *_i32(a,uint32(l1)+32)
B= *_i32(a,uint32(l0)+36)
T= *_i32(a,uint32(l0)+28)
j=T
k=e
k:C=Fn30187(m,A,k,j,B)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn30188(m,A)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
D=k-C
if 0<D{j=j+C*B
k=D
goto k
}
goto c
goto c
}
func Fn30000(m*base.Module,l0 int32)int32{c:=m.M
var a,g,h,i,j,k,l,n,o,p,d,e,q,r,s,t int32
var u,v,w,x,y,z,A,B,C,D,E,b int32
var f,F float32
a=0
if l0==a{b=a
}else{f= *(*float32)(unsafe.Add(c,uint32(l0)+4))
if base.F32_lt(f,float32(0))!=0{b=a
}else{if base.F32_gt(f,float32(100))!=0{b=a
}else{g= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if g<0{b=a
}else{F= *(*float32)(unsafe.Add(c,uint32(l0)+20))
if base.F32_lt(F,float32(0))!=0{b=a
}else{h= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if 6<uint32(h){b=a
}else{i= *(*int32)(unsafe.Add(c,uint32(l0)+24))
if uint32(i-5)<4294967292{b=a
}else{j= *(*int32)(unsafe.Add(c,uint32(l0)+28))
if 100<uint32(j){b=a
}else{k= *(*int32)(unsafe.Add(c,uint32(l0)+32))
if 100<uint32(k){b=a
}else{l= *(*int32)(unsafe.Add(c,uint32(l0)+36))
if 7<uint32(l){b=a
}else{n= *(*int32)(unsafe.Add(c,uint32(l0)+40))
if 1<uint32(n){b=a
}else{o= *(*int32)(unsafe.Add(c,uint32(l0)+44))
if 1<uint32(o){b=a
}else{p= *(*int32)(unsafe.Add(c,uint32(l0)+60))
if uint32(p-11)<4294967286{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+108))
if d<0{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+112))
if 100<e{b=a
}else{if e<d{b=a
}else{q= *(*int32)(unsafe.Add(c,uint32(l0)+64))
if 1<uint32(q){b=a
}else{r= *(*int32)(unsafe.Add(c,uint32(l0)+68))
if 7<uint32(r){b=a
}else{s= *(*int32)(unsafe.Add(c,uint32(l0)+72))
if 3<uint32(s){b=a
}else{t= *(*int32)(unsafe.Add(c,uint32(l0)+76))
if 100<uint32(t){b=a
}else{u= *(*int32)(unsafe.Add(c,uint32(l0)+48))
if u<0{b=a
}else{v= *(*int32)(unsafe.Add(c,uint32(l0)+52))
if v<0{b=a
}else{w= *(*int32)(unsafe.Add(c,uint32(l0)+56))
if 100<uint32(w){b=a
}else{x= *(*int32)(unsafe.Add(c,uint32(l0)))
if 1<uint32(x){b=a
}else{y= *(*int32)(unsafe.Add(c,uint32(l0)+92))
if 100<uint32(y){b=a
}else{z= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if 3<uint32(z){b=a
}else{A= *(*int32)(unsafe.Add(c,uint32(l0)+80))
if 1<uint32(A){b=a
}else{B= *(*int32)(unsafe.Add(c,uint32(l0)+84))
if 1<uint32(B){b=a
}else{C= *(*int32)(unsafe.Add(c,uint32(l0)+88))
if 1<uint32(C){b=a
}else{D= *(*int32)(unsafe.Add(c,uint32(l0)+96))
if 1<uint32(D){b=a
}else{E= *(*int32)(unsafe.Add(c,uint32(l0)+104))
b=base.B2i32(uint32(E)<2)
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
}
return b
}
func Fn30252(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,d,w,x,y,e,f,g,h,z,A,B,C,i,j int32
var c,k,s,D,l,b,n,E,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(v)+20)
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{h=f<<2
z= *_i32(a,uint32(w+h))
A= *_i32(a,uint32(h+x))
B= *_i32(a,uint32(h+y))
C= *_i32(a,uint32(e))
i=A
j=z
c=C
k=B
s=r
for{D=int32(*_u16(a,uint32(c+4)))
l=4095
b=2
n=d+D&l<<(uint(b)%32)
E= *_i32(a,uint32(n)+uint32(_consts[171]))
F=int32(*_u16(a,uint32(c+b)))
o=d+F&l<<(uint(b)%32)
G= *_i32(a,uint32(o)+uint32(_consts[172]))
H=int32(*_u16(a,uint32(c)))
p=d+H&l<<(uint(b)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u16(a,uint32(k))=uint16(J)
K= *_i32(a,uint32(n)+uint32(_consts[173]))
L= *_i32(a,uint32(o)+uint32(_consts[174]))
N= *_i32(a,uint32(p)+uint32(_consts[175]))
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u16(a,uint32(i))=uint16(O)
P= *_i32(a,uint32(n)+uint32(_consts[176]))
Q= *_i32(a,uint32(o)+uint32(_consts[177]))
R= *_i32(a,uint32(p)+uint32(_consts[173]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u16(a,uint32(j))=uint16(S)
t=s-1
if t!=0{i=i+b
j=j+b
c=c+6
k=k+b
s=t
continue
}
break
break
}
u=1
if 2<=g{e=e+4
f=f+u
g=g-u
continue
}
break
break
}
}
}
return
}
func Fn30253(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,d,w,x,y,e,f,g,h,z,A,B,C,i,j int32
var c,k,s,D,l,b,n,E,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(v)+20)
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{h=f<<2
z= *_i32(a,uint32(w+h))
A= *_i32(a,uint32(h+x))
B= *_i32(a,uint32(h+y))
C= *_i32(a,uint32(e))
i=A
j=z
c=C
k=B
s=r
for{D=int32(*_u16(a,uint32(c+4)))
l=4095
b=2
n=d+D&l<<(uint(b)%32)
E= *_i32(a,uint32(n)+uint32(_consts[171]))
F=int32(*_u16(a,uint32(c+b)))
o=d+F&l<<(uint(b)%32)
G= *_i32(a,uint32(o)+uint32(_consts[172]))
H=int32(*_u16(a,uint32(c)))
p=d+H&l<<(uint(b)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u16(a,uint32(k))=uint16(J)
K= *_i32(a,uint32(n)+uint32(_consts[173]))
L= *_i32(a,uint32(o)+uint32(_consts[174]))
N= *_i32(a,uint32(p)+uint32(_consts[175]))
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u16(a,uint32(i))=uint16(O)
P= *_i32(a,uint32(n)+uint32(_consts[176]))
Q= *_i32(a,uint32(o)+uint32(_consts[177]))
R= *_i32(a,uint32(p)+uint32(_consts[173]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u16(a,uint32(j))=uint16(S)
t=s-1
if t!=0{i=i+b
j=j+b
c=c+8
k=k+b
s=t
continue
}
break
break
}
u=1
if 2<=g{e=e+4
f=f+u
g=g-u
continue
}
break
break
}
}
}
return
}
func Fn30254(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,d,w,x,y,e,f,g,h,z,A,B,C,i,j int32
var c,k,s,D,l,b,n,E,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(v)+20)
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{h=f<<2
z= *_i32(a,uint32(w+h))
A= *_i32(a,uint32(h+x))
B= *_i32(a,uint32(h+y))
C= *_i32(a,uint32(e))
i=A
j=z
c=C
k=B
s=r
for{D=int32(*_u16(a,uint32(c)))
l=4095
b=2
n=d+D&l<<(uint(b)%32)
E= *_i32(a,uint32(n)+uint32(_consts[171]))
F=int32(*_u16(a,uint32(c+b)))
o=d+F&l<<(uint(b)%32)
G= *_i32(a,uint32(o)+uint32(_consts[172]))
H=int32(*_u16(a,uint32(c+4)))
p=d+H&l<<(uint(b)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u16(a,uint32(k))=uint16(J)
K= *_i32(a,uint32(n)+uint32(_consts[173]))
L= *_i32(a,uint32(o)+uint32(_consts[174]))
N= *_i32(a,uint32(p)+uint32(_consts[175]))
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u16(a,uint32(i))=uint16(O)
P= *_i32(a,uint32(n)+uint32(_consts[176]))
Q= *_i32(a,uint32(o)+uint32(_consts[177]))
R= *_i32(a,uint32(p)+uint32(_consts[173]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u16(a,uint32(j))=uint16(S)
t=s-1
if t!=0{i=i+b
j=j+b
c=c+6
k=k+b
s=t
continue
}
break
break
}
u=1
if 2<=g{e=e+4
f=f+u
g=g-u
continue
}
break
break
}
}
}
return
}
func Fn30255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,d,w,x,y,e,f,g,h,z,A,B,C,i,j int32
var c,k,s,D,l,b,n,E,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(v)+20)
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{h=f<<2
z= *_i32(a,uint32(w+h))
A= *_i32(a,uint32(h+x))
B= *_i32(a,uint32(h+y))
C= *_i32(a,uint32(e))
i=A
j=z
c=C
k=B
s=r
for{D=int32(*_u16(a,uint32(c)))
l=4095
b=2
n=d+D&l<<(uint(b)%32)
E= *_i32(a,uint32(n)+uint32(_consts[171]))
F=int32(*_u16(a,uint32(c+b)))
o=d+F&l<<(uint(b)%32)
G= *_i32(a,uint32(o)+uint32(_consts[172]))
H=int32(*_u16(a,uint32(c+4)))
p=d+H&l<<(uint(b)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u16(a,uint32(k))=uint16(J)
K= *_i32(a,uint32(n)+uint32(_consts[173]))
L= *_i32(a,uint32(o)+uint32(_consts[174]))
N= *_i32(a,uint32(p)+uint32(_consts[175]))
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u16(a,uint32(i))=uint16(O)
P= *_i32(a,uint32(n)+uint32(_consts[176]))
Q= *_i32(a,uint32(o)+uint32(_consts[177]))
R= *_i32(a,uint32(p)+uint32(_consts[173]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u16(a,uint32(j))=uint16(S)
t=s-1
if t!=0{i=i+b
j=j+b
c=c+8
k=k+b
s=t
continue
}
break
break
}
u=1
if 2<=g{e=e+4
f=f+u
g=g-u
continue
}
break
break
}
}
}
return
}
func Fn30256(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,d,w,x,y,e,f,g,z,h,A,B,C,i,j int32
var c,k,s,D,l,b,n,E,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(v)+20)
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{z= *_i32(a,uint32(e))
h=f<<2
A= *_i32(a,uint32(w+h))
B= *_i32(a,uint32(h+x))
C= *_i32(a,uint32(h+y))
i=B
j=A
c=z+6
k=C
s=r
for{D=int32(*_u16(a,uint32(c-4)))
l=4095
b=2
n=d+D&l<<(uint(b)%32)
E= *_i32(a,uint32(n)+uint32(_consts[171]))
F=int32(*_u16(a,uint32(c-b)))
o=d+F&l<<(uint(b)%32)
G= *_i32(a,uint32(o)+uint32(_consts[172]))
H=int32(*_u16(a,uint32(c)))
p=d+H&l<<(uint(b)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u16(a,uint32(k))=uint16(J)
K= *_i32(a,uint32(n)+uint32(_consts[173]))
L= *_i32(a,uint32(o)+uint32(_consts[174]))
N= *_i32(a,uint32(p)+uint32(_consts[175]))
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u16(a,uint32(i))=uint16(O)
P= *_i32(a,uint32(n)+uint32(_consts[176]))
Q= *_i32(a,uint32(o)+uint32(_consts[177]))
R= *_i32(a,uint32(p)+uint32(_consts[173]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u16(a,uint32(j))=uint16(S)
t=s-1
if t!=0{i=i+b
j=j+b
c=c+8
k=k+b
s=t
continue
}
break
break
}
u=1
if 2<=g{e=e+4
f=f+u
g=g-u
continue
}
break
break
}
}
}
return
}
func Fn30257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,v,d,w,x,y,e,f,g,z,h,A,B,C,i,j int32
var c,k,s,D,l,b,n,E,F,o,G,H,p,I,q,J int32
var K,L,N,O,P,Q,R,S,t,u int32
if l4<=0{}else{r= *_i32(a,uint32(l0)+28)
if r==0{}else{v= *_i32(a,uint32(l0)+352)
d= *_i32(a,uint32(v)+20)
w= *_i32(a,uint32(l2)+8)
x= *_i32(a,uint32(l2)+4)
y= *_i32(a,uint32(l2))
e=l1
f=l3
g=l4
for{z= *_i32(a,uint32(e))
h=f<<2
A= *_i32(a,uint32(w+h))
B= *_i32(a,uint32(h+x))
C= *_i32(a,uint32(h+y))
i=B
j=A
c=z+6
k=C
s=r
for{D=int32(*_u16(a,uint32(c)))
l=4095
b=2
n=d+D&l<<(uint(b)%32)
E= *_i32(a,uint32(n)+uint32(_consts[171]))
F=int32(*_u16(a,uint32(c-b)))
o=d+F&l<<(uint(b)%32)
G= *_i32(a,uint32(o)+uint32(_consts[172]))
H=int32(*_u16(a,uint32(c-4)))
p=d+H&l<<(uint(b)%32)
I= *_i32(a,uint32(p))
q=16
J=int32(uint32(E+(G+I))>>(uint(q)%32))
*_u16(a,uint32(k))=uint16(J)
K= *_i32(a,uint32(n)+uint32(_consts[173]))
L= *_i32(a,uint32(o)+uint32(_consts[174]))
N= *_i32(a,uint32(p)+uint32(_consts[175]))
O=int32(uint32(K+(L+N))>>(uint(q)%32))
*_u16(a,uint32(i))=uint16(O)
P= *_i32(a,uint32(n)+uint32(_consts[176]))
Q= *_i32(a,uint32(o)+uint32(_consts[177]))
R= *_i32(a,uint32(p)+uint32(_consts[173]))
S=int32(uint32(P+(Q+R))>>(uint(q)%32))
*_u16(a,uint32(j))=uint16(S)
t=s-1
if t!=0{i=i+b
j=j+b
c=c+8
k=k+b
s=t
continue
}
break
break
}
u=1
if 2<=g{e=e+4
f=f+u
g=g-u
continue
}
break
break
}
}
}
return
}
func Fn30294(m*base.Module,l0 int32){a:=m.M
var H,I,J,p,q,r,s,f,g,b,t,u,K,v,w,x int32
var h,L,N,O,P,Q,c,i,y,R,z,A,B,j,S,T int32
var U,V,W,d,e,C,D,E,F,X,Y,k,l,G,Z int32
var n,o int64
H=m.G0
I=m.G4
if H-I<65536{goto e
}
J=m.G0
m.G0=J-32
p= *_i32(a,uint32(l0)+24)
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(p))
s= *_i32(a,uint32(l0)+364)
n= *_i64(a,uint32(s)+20)
f=base.I32_wrap_i64(int64(uint64(n)>>32))
if f<=0{goto f
}
g=r
b=int32(int64(base.I32_wrap_i64(n))|int64(int32(127)<<(uint(17-f)%32)))
t=q
u=f+15
g:K=int32(uint32(b)>>16)
*_u8(a,uint32(g))=uint8(K)
v=1
w=g+v
x=t-v
if x==0{goto h
}
c=w
i=x
i:y=16711680
if b&y!=y{d=i
e=c
goto b
}
R=0
*_u8(a,uint32(c))=uint8(R)
z=1
A=c+z
B=i-z
if B!=0{d=B
e=A
goto b
}
j= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(j)+12)
T=m.T0[S].(func(*base.Module,int32)int32)(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{E=A
goto c
}
V= *_i32(a,uint32(j)+4)
W= *_i32(a,uint32(j))
d=V
e=W
b:C=8
D=u-C
if 15<D{g=e
b=b<<(uint(C)%32)
t=d
u=D
goto g
}
k=e
l=d
o=0
d:G= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(G)+4)=l
*_i32(a,uint32(G))=k
*_i64(a,uint32(s)+20)=o
Z=m.G0
m.G0=Z+32
return
e:base.Wasm_trap_unreachable()
for{}
f:k=r
l=q
o=0
goto d
c:F= *_i32(a,uint32(l0))
*_i32(a,uint32(F)+20)=24
X= *_i32(a,uint32(F))
m.T0[X].(func(*base.Module,int32))(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
k=E
l=0
o=n
goto d
h:h= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(h)+12)
N=m.T0[L].(func(*base.Module,int32)int32)(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{E=w
goto c
}
P= *_i32(a,uint32(h)+4)
Q= *_i32(a,uint32(h))
c=Q
i=P
goto i
a:return
}
func Fn30367(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,f,g,x,y,h,z,i,b,A,B,C,j,k int32
var D,E,F,G,c,l,H,I,n,o,p,J,K,L,q,r int32
var N,O,d,P,Q,e,s,t,R int32
var S int64
Fn30369(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *_i32(a,uint32(l0)+28)
if v!=0{goto c
}
Fn30368(m,l0,127,7)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i64(a,uint32(l0)+40)=0
f= *_i32(a,uint32(l0)+32)
g=1
*_i32(a,uint32(l0)+32)=f+g
x=255
*_u8(a,uint32(f))=uint8(x)
y= *_i32(a,uint32(l0)+36)
h=y-g
*_i32(a,uint32(l0)+36)=h
if h!=0{goto d
}
i= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(i)+24)
A= *_i32(a,uint32(b)+12)
B=m.T0[A].(func(*base.Module,int32)int32)(m,i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto e
}
f:F= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+36)=F
G= *_i32(a,uint32(b))
c=G
g:l=1
*_i32(a,uint32(l0)+32)=c+l
H=l1-48
*_u8(a,uint32(c))=uint8(H)
I= *_i32(a,uint32(l0)+36)
n=I-l
*_i32(a,uint32(l0)+36)=n
if n!=0{goto c
}
o= *_i32(a,uint32(l0)+48)
p= *_i32(a,uint32(o)+24)
J= *_i32(a,uint32(p)+12)
K=m.T0[J].(func(*base.Module,int32)int32)(m,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto h
}
i:S= *_i64(a,uint32(p))
*_i64(a,uint32(l0)+32)=S
c:d= *_i32(a,uint32(l0)+48)
P= *_i32(a,uint32(d)+316)
if P==0{goto j
}
*_i64(a,uint32(l0)+72)=0
b:return
a:return
d:z= *_i32(a,uint32(l0)+32)
c=z
goto g
e:j= *_i32(a,uint32(l0)+48)
k= *_i32(a,uint32(j))
*_i32(a,uint32(k)+20)=24
D= *_i32(a,uint32(k))
m.T0[D].(func(*base.Module,int32))(m,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto f
h:q= *_i32(a,uint32(l0)+48)
r= *_i32(a,uint32(q))
*_i32(a,uint32(r)+20)=24
N= *_i32(a,uint32(r))
m.T0[N].(func(*base.Module,int32))(m,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto i
j:Q= *_i32(a,uint32(d)+244)
if Q<=0{goto b
}
e=l0+52
s=0
k: *_i32(a,uint32(e))=0
t=s+1
R= *_i32(a,uint32(d)+244)
if t<R{e=e+4
s=t
goto k
}
goto b
goto b
}
func Fn30395(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,b,d,r,s,e,t,u,v,f,g,w,x,y,h,i int32
var j,z,A,c,B,C,D,k,l,E,F,G,H,I,J,n int32
var K,o,L,p int32
q=m.G0
b=q-16
m.G0=b
d= *_i32(a,uint32(l0)+212)
r= *_i32(a,uint32(l0)+420)
s= *_i32(a,uint32(r)+12)
if s!=0{goto c
}
if d==8{goto b
}
d:e= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+24)=d
*_i32(a,uint32(e)+20)=15
t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t))
m.T0[u].(func(*base.Module,int32))(m,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b:f= *_i32(a,uint32(l0)+20)
if f!=205{goto e
}
f:h= *_i32(a,uint32(l0)+140)
i= *_i32(a,uint32(l0)+116)
if uint32(i)<=uint32(h){goto g
}
c= *_i32(a,uint32(l0)+8)
if c!=0{goto h
}
i: *_i32(a,uint32(b)+12)=0
D= *_i32(a,uint32(l0)+424)
k= *_i32(a,uint32(D)+4)
if k!=0{goto j
}
l= *_i32(a,uint32(l0))
E= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(l)+24)=E
*_i32(a,uint32(l)+20)=15
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F))
m.T0[G].(func(*base.Module,int32))(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+424)
J= *_i32(a,uint32(I)+4)
n=J
k:m.T0[n].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,b+12,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o= *_i32(a,uint32(b)+12)
L= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+140)=o+L
p=o
l:m.G0=b+16
return p
c:if uint32(d-9)<4294967289{goto d
}
goto b
a:return 0
e:g= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+24)=f
*_i32(a,uint32(g)+20)=20
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(w))
m.T0[x].(func(*base.Module,int32))(m,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto f
g:j= *_i32(a,uint32(l0))
*_i32(a,uint32(j)+20)=123
z= *_i32(a,uint32(j)+4)
m.T0[z].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=0
goto l
h: *_i32(a,uint32(c)+8)=i
*_i32(a,uint32(c)+4)=h
B= *_i32(a,uint32(c))
m.T0[B].(func(*base.Module,int32))(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto i
j:n=k
goto k
}
func Fn30434(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,e,d,v,w,x,y,f,g,h,i,z,A,B,C,D int32
var E,F,j,b,k,l,q,G,n,H,o,r,I,J,c,K int32
var s,L,N,O,P,Q,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{e= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(d)+32)
w= *_i32(a,uint32(d)+28)
x= *_i32(a,uint32(d)+24)
y= *_i32(a,uint32(d)+20)
f=l2
g=l3
h=l4
for{i=f<<2
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(i+z))
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(B+i))
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(D+i))
F= *_i32(a,uint32(g))
j=A
b=F
k=C
l=E
q=p
for{G=int32(*_u8(a,uint32(k)))
n=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(j)))
o=2
r=H<<(uint(o)%32)
I= *_i32(a,uint32(y+r))
J=int32(*_u8(a,uint32(n+(e+I))))
*_u8(a,uint32(b))=uint8(J)
c=1
K= *_i32(a,uint32(w+r))
s=G<<(uint(o)%32)
L= *_i32(a,uint32(v+s))
N=int32(*_u8(a,uint32(n+(e+(K+L)>>16))))
*_u8(a,uint32(b+c))=uint8(N)
O= *_i32(a,uint32(s+x))
P=int32(*_u8(a,uint32(n+(e+O))))
Q=255
*_u8(a,uint32(b+3))=uint8(Q)
*_u8(a,uint32(b+o))=uint8(P)
t=q-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
q=t
continue
}
break
break
}
u=1
if 2<=h{f=f+u
g=g+4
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
func Fn30436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,e,d,v,w,x,y,f,g,h,i,z,A,B,C,D int32
var E,F,j,b,k,l,q,G,n,o,H,r,I,J,c,K int32
var s,L,N,O,P,Q,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{e= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(d)+32)
w= *_i32(a,uint32(d)+28)
x= *_i32(a,uint32(d)+24)
y= *_i32(a,uint32(d)+20)
f=l2
g=l3
h=l4
for{i=f<<2
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(i+z))
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(B+i))
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(D+i))
F= *_i32(a,uint32(g))
j=A
b=F
k=C
l=E
q=p
for{G=int32(*_u8(a,uint32(k)))
n=2
o=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(j)))
r=H<<(uint(n)%32)
I= *_i32(a,uint32(y+r))
J=int32(*_u8(a,uint32(o+(e+I))))
*_u8(a,uint32(b+n))=uint8(J)
c=1
K= *_i32(a,uint32(w+r))
s=G<<(uint(n)%32)
L= *_i32(a,uint32(v+s))
N=int32(*_u8(a,uint32(o+(e+(K+L)>>16))))
*_u8(a,uint32(b+c))=uint8(N)
O= *_i32(a,uint32(s+x))
P=int32(*_u8(a,uint32(o+(e+O))))
Q=255
*_u8(a,uint32(b+3))=uint8(Q)
*_u8(a,uint32(b))=uint8(P)
t=q-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
q=t
continue
}
break
break
}
u=1
if 2<=h{f=f+u
g=g+4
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
func Fn30437(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,e,d,v,w,x,y,f,g,h,i,z,A,B,C,D int32
var E,F,j,b,k,l,q,G,n,H,o,r,I,J,K,s int32
var L,N,O,P,Q,c,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{e= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(d)+32)
w= *_i32(a,uint32(d)+28)
x= *_i32(a,uint32(d)+24)
y= *_i32(a,uint32(d)+20)
f=l2
g=l3
h=l4
for{i=f<<2
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(i+z))
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(B+i))
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(D+i))
F= *_i32(a,uint32(g))
j=A
b=F
k=C
l=E
q=p
for{G=int32(*_u8(a,uint32(k)))
n=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(j)))
o=2
r=H<<(uint(o)%32)
I= *_i32(a,uint32(y+r))
J=int32(*_u8(a,uint32(n+(e+I))))
*_u8(a,uint32(b+3))=uint8(J)
K= *_i32(a,uint32(w+r))
s=G<<(uint(o)%32)
L= *_i32(a,uint32(v+s))
N=int32(*_u8(a,uint32(n+(e+(K+L)>>16))))
*_u8(a,uint32(b+o))=uint8(N)
O= *_i32(a,uint32(s+x))
P=int32(*_u8(a,uint32(n+(e+O))))
Q=255
*_u8(a,uint32(b))=uint8(Q)
c=1
*_u8(a,uint32(b+c))=uint8(P)
t=q-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
q=t
continue
}
break
break
}
u=1
if 2<=h{f=f+u
g=g+4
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
func Fn30438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var p,e,d,v,w,x,y,f,g,h,i,z,A,B,C,D int32
var E,F,j,b,k,l,q,G,c,n,H,o,r,I,J,K int32
var s,L,N,O,P,Q,t,u int32
if l4<=0{}else{p= *_i32(a,uint32(l0)+112)
if p==0{}else{e= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l0)+456)
v= *_i32(a,uint32(d)+32)
w= *_i32(a,uint32(d)+28)
x= *_i32(a,uint32(d)+24)
y= *_i32(a,uint32(d)+20)
f=l2
g=l3
h=l4
for{i=f<<2
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(i+z))
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(B+i))
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(D+i))
F= *_i32(a,uint32(g))
j=A
b=F
k=C
l=E
q=p
for{G=int32(*_u8(a,uint32(k)))
c=1
n=int32(*_u8(a,uint32(l)))
H=int32(*_u8(a,uint32(j)))
o=2
r=H<<(uint(o)%32)
I= *_i32(a,uint32(y+r))
J=int32(*_u8(a,uint32(n+(e+I))))
*_u8(a,uint32(b+c))=uint8(J)
K= *_i32(a,uint32(w+r))
s=G<<(uint(o)%32)
L= *_i32(a,uint32(v+s))
N=int32(*_u8(a,uint32(n+(e+(K+L)>>16))))
*_u8(a,uint32(b+o))=uint8(N)
O= *_i32(a,uint32(s+x))
P=int32(*_u8(a,uint32(n+(e+O))))
Q=255
*_u8(a,uint32(b))=uint8(Q)
*_u8(a,uint32(b+3))=uint8(P)
t=q-c
if t!=0{j=j+c
b=b+4
k=k+c
l=l+c
q=t
continue
}
break
break
}
u=1
if 2<=h{f=f+u
g=g+4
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
func Fn30601(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,b,i,c,p,j,d,q,r,G,e,k,s,t,u,v int32
var w,H,f,l,x,y,z,n,A,B,C,I,g,o,D,E int32
var F int32
h=0
b= *_i32(a,uint32(l0)+312)
if b<=h{goto a
}
i= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+112)
p=1
j=c<<(uint(p)%32)
if b!=p{goto c
}
A=h
d:if c==0{goto a
}
B=A<<2
C= *_i32(a,uint32(i+B))
I= *_i32(a,uint32(B+l2))
g=C
o=I
e:D=2
E=int32(*_u16(a,uint32(o)))
*_u16(a,uint32(g+D))=uint16(E)
*_u16(a,uint32(g))=uint16(E)
F=g+4
if uint32(F)<uint32(C+j){g=F
o=o+D
goto e
}
a:return
c:d=h
f:if c==0{goto b
}
q=d<<2
r= *_i32(a,uint32(i+q))
G= *_i32(a,uint32(q+l2))
e=r
k=G
g:s=2
t=int32(*_u16(a,uint32(k)))
*_u16(a,uint32(e+s))=uint16(t)
*_u16(a,uint32(e))=uint16(t)
u=e+4
if uint32(u)<uint32(r+j){e=u
k=k+s
goto g
}
if c==0{goto b
}
v=(d|1)<<2
w= *_i32(a,uint32(i+v))
H= *_i32(a,uint32(v+l2))
f=w
l=H
h:x=2
y=int32(*_u16(a,uint32(l)))
*_u16(a,uint32(f+x))=uint16(y)
*_u16(a,uint32(f))=uint16(y)
z=f+4
if uint32(z)<uint32(w+j){f=z
l=l+x
goto h
}
b:n=d+2
if n!=b&2147483646{d=n
goto f
}
if b&1==0{goto a
}
A=n
goto d
}
func Fn30864(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,b,g,n,o,p,i,c,N,O int32
var P,Q,R,S,q,r,s,d,e,f,t,u,v,w,x,y int64
var z,A,B,C,D,E,F,T,U,V,W,X,Y,G,H,j int64
var k,l,I,J,K,L int64
h=m.G0
b=h+ -64
m.G0=b
if l1==0{*_i64(a,uint32(b)+56)=281474976710656
*_i64(a,uint32(b)+48)=65536
g=h+ -16
}else{g=l1
}
if l2!=0{o=l2
p=l2+4
}else{n=0
*_i32(a,uint32(b)+40)=n
*_i32(a,uint32(b)+44)=n
o=h+ -20
p=h+ -24
}
P= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(b)+32)=P
Q= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(b)+24)=Q
R= *_i64(a,uint32(g))
*_i64(a,uint32(b)+8)=R
S= *_i64(a,uint32(g)+8)
*_i64(a,uint32(b)+16)=S
i=h+ -56
c=h+ -40
if i==0{}else{if c==0{}else{q=int64(*_i32(a,uint32(i)+12))
r=int64(*_i32(a,uint32(c)+12))
s=q*r
d=63
e=32768
f=16
t=int64(*_i32(a,uint32(i)+8))
u=int64(*_i32(a,uint32(c)+4))
v=t*u
*_i32(a,uint32(c)+12)=base.I32_wrap_i64(int64(uint64(s+s>>(uint(d)%64)+e)>>(uint(f)%64)))+base.I32_wrap_i64(int64(uint64(v+v>>(uint(d)%64)+e)>>(uint(f)%64)))
w=int64(*_i32(a,uint32(c)+8))
x=q*w
y=int64(*_i32(a,uint32(c)))
z=t*y
*_i32(a,uint32(c)+8)=base.I32_wrap_i64(int64(uint64(x+x>>(uint(d)%64)+e)>>(uint(f)%64)))+base.I32_wrap_i64(int64(uint64(z+z>>(uint(d)%64)+e)>>(uint(f)%64)))
A=int64(*_i32(a,uint32(i)+4))
B=r*A
C=int64(*_i32(a,uint32(i)))
D=u*C
*_i32(a,uint32(c)+4)=base.I32_wrap_i64(int64(uint64(B+B>>(uint(d)%64)+e)>>(uint(f)%64)))+base.I32_wrap_i64(int64(uint64(D+D>>(uint(d)%64)+e)>>(uint(f)%64)))
E=A*w
F=y*C
*_i32(a,uint32(c))=base.I32_wrap_i64(int64(uint64(E+E>>(uint(d)%64)+e)>>(uint(f)%64)))+base.I32_wrap_i64(int64(uint64(F+F>>(uint(d)%64)+e)>>(uint(f)%64)))
}
}
T=int64(*_i32(a,uint32(g)+4))
N= *_i32(a,uint32(o))
U=int64(*_i32(a,uint32(g)))
V=int64(*_i32(a,uint32(g)+12))
O= *_i32(a,uint32(p))
W=int64(*_i32(a,uint32(g)+8))
X= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+68)=X
Y= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+76)=Y
G=int64(*_i32(a,uint32(l0)+84))
H=W*G
j=63
k=32768
l=16
I=int64(*_i32(a,uint32(l0)+88))
J=V*I
*_i32(a,uint32(l0)+88)=O+base.I32_wrap_i64(int64(uint64(H+H>>(uint(j)%64)+k)>>(uint(l)%64)))+base.I32_wrap_i64(int64(uint64(J+J>>(uint(j)%64)+k)>>(uint(l)%64)))
K=I*T
L=U*G
*_i32(a,uint32(l0)+84)=base.I32_wrap_i64(int64(uint64(K+K>>(uint(j)%64)+k)>>(uint(l)%64)))+(N+base.I32_wrap_i64(int64(uint64(L+L>>(uint(j)%64)+k)>>(uint(l)%64))))
m.G0=b- -64
return
}
func Fn31000(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Q,c,d,b,f,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,v,aO,l,g,w,n,e,x,aP,o int32
var h,y,z,aQ,A,B,C,D,p,aR,q,i,j,aS,r,s int32
var E,t,F,G,H,aT,aU,aV,aW,u,I,J int32
var K,k,L,N,O,P,aX int64
_=aS
Q=m.G0
c=Q-16
m.G0=c
d= *_i32(a,uint32(l0)+532)
if d!=0{goto c
}
J=6
d:m.G0=c+16
return J
c:b= *_i32(a,uint32(d)+136)
f= *_i32(a,uint32(d)+4)
switch f-1{case 0:goto e
case 1:goto f
case 2:goto g
default:}
ai= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(b)+20)
al= *_i32(a,uint32(b)+28)
am= *_i32(a,uint32(b)+36)
an= *_i32(a,uint32(b)+44)
ao= *_i32(a,uint32(b)+52)
ap= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c))=ai+(aj+(ak+(al+(am+(an+(ao+ap))))))
aq= *_i32(a,uint32(b)+8)
ar= *_i32(a,uint32(b)+12)
as= *_i32(a,uint32(b)+24)
at= *_i32(a,uint32(b)+28)
au= *_i32(a,uint32(b)+40)
av= *_i32(a,uint32(b)+44)
aw= *_i32(a,uint32(b)+56)
ax= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+4)=aq+(ar+(as+(at+(au+(av+(aw+ax))))))
ay= *_i32(a,uint32(b)+16)
az= *_i32(a,uint32(b)+20)
aA= *_i32(a,uint32(b)+24)
aB= *_i32(a,uint32(b)+28)
aC= *_i32(a,uint32(b)+48)
aD= *_i32(a,uint32(b)+52)
aE= *_i32(a,uint32(b)+56)
aF= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+8)=ay+(az+(aA+(aB+(aC+(aD+(aE+aF))))))
aG= *_i32(a,uint32(b)+32)
aH= *_i32(a,uint32(b)+36)
aI= *_i32(a,uint32(b)+40)
aJ= *_i32(a,uint32(b)+44)
aK= *_i32(a,uint32(b)+48)
aL= *_i32(a,uint32(b)+52)
aM= *_i32(a,uint32(b)+56)
aN= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+12)=aG+(aH+(aI+(aJ+(aK+(aL+(aM+aN))))))
a:if uint32(f)<uint32(l1){goto h
}
l=l1
i:if l!=0{goto j
}
k:J=0
goto d
g:W= *_i32(a,uint32(b)+4)
X= *_i32(a,uint32(b)+12)
Y= *_i32(a,uint32(b)+20)
Z= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c))=W+(X+(Y+Z))
aa= *_i32(a,uint32(b)+8)
ab= *_i32(a,uint32(b)+12)
ac= *_i32(a,uint32(b)+24)
ad= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+4)=aa+(ab+(ac+ad))
ae= *_i32(a,uint32(b)+16)
af= *_i32(a,uint32(b)+20)
ag= *_i32(a,uint32(b)+24)
ah= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+8)=ae+(af+(ag+ah))
goto a
f:S= *_i32(a,uint32(b)+4)
T= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=S+T
U= *_i32(a,uint32(b)+8)
V= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+4)=U+V
goto a
e:R= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c))=R
goto a
h:v=(l1-f)<<2
if v!=0{goto l
}
m:aO= *_i32(a,uint32(d)+4)
l=aO
goto i
l:base.MemoryFill(m,l2+f<<2,int32(0),v)
goto m
j:g=0
n:w=g<<2
n= *_i32(a,uint32(c+w))
e=d+88+g*12
x= *_i32(a,uint32(e)+8)
aP= *_i32(a,uint32(x))
if aP<n{goto o
}
aV= *_i32(a,uint32(e)+4)
aW= *_i32(a,uint32(aV))
u=aW
b: *_i32(a,uint32(l2+w))=u<<16
I=g+1
if I!=l{g=I
goto n
}
goto k
o:o=int32(*_u8(a,uint32(e)))
if 2<=uint32(o){goto p
}
q:aT= *_i32(a,uint32(e)+4)
aU= *_i32(a,uint32(aT+o<<2-4))
u=aU
goto b
p:h=4
r:y=h+x
z= *_i32(a,uint32(y))
if n<=z{goto s
}
H=h+4
if o<<2!=H{h=H
goto r
}
goto q
s:aQ= *_i32(a,uint32(e)+4)
A=aQ+h
B=4
C= *_i32(a,uint32(A-B))
D= *_i32(a,uint32(y-B))
p=n-D
aR= *_i32(a,uint32(A))
q=aR-C
i=z-D
j=0
K=base.I64_extend_i32_s(i)
aS=base.B2i32(i<j)
if i<j{goto t
}
k=K
u:if k==0{goto v
}
L=base.I64_extend_i32_s(q)
if q<0{goto w
}
N=L
x:O=base.I64_extend_i32_s(p)
if p<0{goto y
}
P=O
z:aX=base.I64_div_u_s(N*P+int64(uint64(k)>>1),k)
r=base.I32_wrap_i64(aX)
A:s=0
E=p>>31|1
if q<s{goto B
}
t=E
C:if i<j{goto D
}
F=t
E:if F<0{goto F
}
G=r
G:u=G+C
goto b
t:k=0-K
goto u
v:r=2147483647
goto A
w:N=0-L
goto x
y:P=0-O
goto z
B:t=s-E
goto C
D:F=s-t
goto E
F:G=j-r
goto G
}
func Fn31114(m*base.Module,l0 int32,l1 int32){a:=m.M
var aB,aC,aD,b,T,aE,aF,aG,aH,aI,f,d,e,U,c,x int32
var aJ,y,V,z,A,aK,B,W,C,D,aL,E,X,F,G,aM int32
var H,Y,I,J,aN,K,Z,L,N,aO,O,aa,aP,P,ab,aQ int32
var aR,aS,Q,g,h,ac,i,ad,j,ae,k,af,R,l,n,o int32
var p,q,ag,ah,ai,aj,ak,S,aT,aU int32
var al,r,aV,am,s,an,ao,aW,ap,t,aq,ar,aX,as,u,at int64
var au,aY,av,v,aw,ax,aZ,ay,w,az,aA,a0 int64
aB=m.G0
aC=m.G4
if aB-aC<65536{goto c
}
aD=m.G0
b=aD-32
m.G0=b
T= *_i32(a,uint32(l1)+96)
aE= *_i32(a,uint32(l0)+300)
if uint32(aE)<=uint32(T){goto a
}
aF= *_i32(a,uint32(l0)+304)
aG= *_i32(a,uint32(l1)+52)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32,int32)int32)(m,l1,6,b,3)
a=m.M
aI=m.ExcPending
if aI!=0{goto d
}
if aH<6{goto a
}
f= *_i32(a,uint32(b)+12)
if f==0{goto a
}
d=aF+T*252
e=d+216
U=f>>31
c=f^U-U
if c!=65536{goto e
}
ab=f
f:aQ= *_i32(a,uint32(b))
*_i32(a,uint32(d)+216)=aQ
aR= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+224)=aR
aS= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d)+228)=ab
*_i32(a,uint32(d)+220)=aS
Q=0
if e==Q{S=Q
goto b
}
g= *_i32(a,uint32(e)+4)
h=31
ac=g>>(uint(h)%32)
i= *_i32(a,uint32(e))
ad=i>>(uint(h)%32)
j= *_i32(a,uint32(e)+8)
ae=j>>(uint(h)%32)
k= *_i32(a,uint32(e)+12)
af=k>>(uint(h)%32)
R=g^ac-ac|(i^ad-ad)|(j^ae-ae)|(k^af-af)
if R<=0{S=Q
goto b
}
if 32768<=uint32(R){goto g
}
n=k
o=i
p=j
q=g
h:ag=0
ah=p*q
ai=n*o
aj=ai-ah
if aj<ag{goto i
}
ak=aj
j:S=base.B2i32(uint32(int32(uint32(p*p+n*n+q*q+o*o)>>5))<uint32(ak))
b:if S==0{goto k
}
aT=int32(*_i16(a,uint32(b)+18))
*_i32(a,uint32(d)+232)=aT
aU=int32(*_i16(a,uint32(b)+22))
*_i32(a,uint32(d)+236)=aU
a:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:return
e:x=0
al=base.I64_extend_i32_s(c)
aJ=base.B2i32(c<x)
if c<x{goto l
}
r=al
m:if r==0{goto n
}
aV=base.I64_div_u_s(base.I64_extend_i32_s(int32(1000))<<16+int64(uint64(r)>>1),r)
y=base.I32_wrap_i64(aV)
o:if 0^aJ!=0{goto p
}
V=y
q: *_u16(a,uint32(l0)+68)=uint16(V)
z= *_i32(a,uint32(b))
A=0
am=base.I64_extend_i32_s(c)
aK=base.B2i32(c<A)
if c<A{goto r
}
s=am
s:if s==0{goto t
}
an=base.I64_extend_i32_s(z)
if z<0{goto u
}
ao=an
v:aW=base.I64_div_u_s(ao<<16+int64(uint64(s)>>1),s)
B=base.I32_wrap_i64(aW)
w:if base.B2i32(z<0)^aK!=0{goto x
}
W=B
y: *_i32(a,uint32(b))=W
C= *_i32(a,uint32(b)+4)
D=0
ap=base.I64_extend_i32_s(c)
aL=base.B2i32(c<D)
if c<D{goto z
}
t=ap
A:if t==0{goto B
}
aq=base.I64_extend_i32_s(C)
if C<0{goto C
}
ar=aq
D:aX=base.I64_div_u_s(ar<<16+int64(uint64(t)>>1),t)
E=base.I32_wrap_i64(aX)
E:if base.B2i32(C<0)^aL!=0{goto F
}
X=E
G: *_i32(a,uint32(b)+4)=X
F= *_i32(a,uint32(b)+8)
G=0
as=base.I64_extend_i32_s(c)
aM=base.B2i32(c<G)
if c<G{goto H
}
u=as
I:if u==0{goto J
}
at=base.I64_extend_i32_s(F)
if F<0{goto K
}
au=at
L:aY=base.I64_div_u_s(au<<16+int64(uint64(u)>>1),u)
H=base.I32_wrap_i64(aY)
M:if base.B2i32(F<0)^aM!=0{goto N
}
Y=H
O: *_i32(a,uint32(b)+8)=Y
I= *_i32(a,uint32(b)+16)
J=0
av=base.I64_extend_i32_s(c)
aN=base.B2i32(c<J)
if c<J{goto P
}
v=av
Q:if v==0{goto R
}
aw=base.I64_extend_i32_s(I)
if I<0{goto S
}
ax=aw
T:aZ=base.I64_div_u_s(ax<<16+int64(uint64(v)>>1),v)
K=base.I32_wrap_i64(aZ)
U:if base.B2i32(I<0)^aN!=0{goto V
}
Z=K
W: *_i32(a,uint32(b)+16)=Z
L= *_i32(a,uint32(b)+20)
N=0
ay=base.I64_extend_i32_s(c)
aO=base.B2i32(c<N)
if c<N{goto X
}
w=ay
Y:if w==0{goto Z
}
az=base.I64_extend_i32_s(L)
if L<0{goto aa
}
aA=az
ab:a0=base.I64_div_u_s(aA<<16+int64(uint64(w)>>1),w)
O=base.I32_wrap_i64(a0)
ac:if base.B2i32(L<0)^aO!=0{goto ad
}
aa=O
ae: *_i32(a,uint32(b)+20)=aa
aP= *_i32(a,uint32(b)+12)
if aP<0{goto af
}
P=65536
ag: *_i32(a,uint32(b)+12)=P
ab=P
goto f
l:r=0-al
goto m
n:y=2147483647
goto o
p:V=x-y
goto q
r:s=0-am
goto s
t:B=2147483647
goto w
u:ao=0-an
goto v
x:W=A-B
goto y
z:t=0-ap
goto A
B:E=2147483647
goto E
C:ar=0-aq
goto D
F:X=D-E
goto G
H:u=0-as
goto I
J:H=2147483647
goto M
K:au=0-at
goto L
N:Y=G-H
goto O
P:v=0-av
goto Q
R:K=2147483647
goto U
S:ax=0-aw
goto T
V:Z=J-K
goto W
X:w=0-ay
goto Y
Z:O=2147483647
goto ac
aa:aA=0-az
goto ab
ad:aa=N-O
goto ae
af:P= -65536
goto ag
g:l=17-base.I32_clz(R)
n=k>>(uint(l)%32)
o=i>>(uint(l)%32)
p=j>>(uint(l)%32)
q=g>>(uint(l)%32)
goto h
i:ak=ag-(ah+ai)
goto j
k: *_i32(a,uint32(l1)+12)=3
goto a
}
func Fn31140(m*base.Module,l0 int32){a:=m.M
var b,c,e,f,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J int32
var d int64
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+100)
c= *_i32(a,uint32(l0)+504)
if c!=0{goto d
}
e:f= *_i32(a,uint32(l0)+132)
Fn30730(m,b,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+132)=0
h= *_i32(a,uint32(l0)+136)
Fn30730(m,b,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
j= *_i32(a,uint32(l0)+140)
Fn30730(m,b,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+140)=0
l= *_i32(a,uint32(l0)+144)
Fn30730(m,b,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
o= *_i32(a,uint32(l0)+148)
Fn30730(m,b,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l0)+148)=0
q= *_i32(a,uint32(l0)+432)
Fn30730(m,b,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+432)=0
s= *_i32(a,uint32(l0)+428)
Fn30730(m,b,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+428)=0
u= *_i32(a,uint32(l0)+424)
Fn30730(m,b,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l0)+424)=0
w= *_i32(a,uint32(l0)+396)
Fn30730(m,b,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+396)=0
y= *_i32(a,uint32(l0)+400)
Fn30730(m,b,y)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+400)=0
A= *_i32(a,uint32(l0)+384)
Fn30730(m,b,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+384)=0
C= *_i32(a,uint32(l0)+388)
Fn30730(m,b,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+388)=0
E= *_i32(a,uint32(l0)+364)
Fn30730(m,b,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+364)=0
G= *_i32(a,uint32(l0)+496)
Fn30730(m,b,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+496)=0
I= *_i32(a,uint32(l0)+560)
Fn30730(m,b,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=0
*_i64(a,uint32(l0)+556)=d
*_i64(a,uint32(l0)+20)=d
goto c
d:Fn30772(m,c)
a=m.M
e=m.ExcPending
if e==0{goto e
}
a:return
}
func Fn31353(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,u,f,b,v,w,d,l,n,h,x,o,y,p,q int32
var i,z,A,e,j,r,B,C,s,k,t int32
c= *_i32(a,uint32(l0)+40)
if uint32(l1)<uint32(c){goto c
}
d:return-1
c:g=1
u= *_i32(a,uint32(l0)+16)
f=l1
b=u+l1<<(uint(g)%32)
e:v=int32(*_u8(a,uint32(b+15)))
w=int32(*_u8(a,uint32(b+14)))
d=8
l=v|w<<(uint(d)%32)
*_i32(a,uint32(l0)+52)=l
n=b+c<<(uint(g)%32)
h=16
x=int32(*_u8(a,uint32(n+h)))
o=17
y=int32(*_u8(a,uint32(n+o)))
p=x<<(uint(d)%32)|y
*_i32(a,uint32(l0)+48)=p
q=int32(*_u16(a,uint32(b+c<<2+h)))
*_i32(a,uint32(l0)+56)=base.I32_extend16_s(q<<(uint(d)%32)|int32(uint32(q)>>(uint(d)%32)))
i=b+c*6
z=int32(*_u8(a,uint32(i+h)))
A=int32(*_u8(a,uint32(i+o)))
e=z<<(uint(d)%32)|A
if uint32(f)<uint32(c-g){goto a
}
if p!=65535{goto a
}
if l!=65535{goto a
}
j=0
if e==j{k=j
goto b
}
r= *_i32(a,uint32(l0))
B= *_i32(a,uint32(r)+524)
C= *_i32(a,uint32(r)+528)
if uint32(e+i+18)<=uint32(B+C){goto a
}
*_i32(a,uint32(l0)+56)=1
k=j
b: *_i32(a,uint32(l0)+44)=f
*_i32(a,uint32(l0)+60)=k
return 0
f:t=f+1
if c!=t{f=t
b=b+2
goto e
}
goto d
a:if e==65535{goto f
}
if e!=0{goto g
}
s=0
h:k=s
goto b
g:s=b+c*6+e+16
goto h
}
func Fn31485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,z,A,B,C,c,D,E,b,F,G,e,o,j,f,p int32
var k,g,q,H,r,h,I,s,J,K,l,i,t,L,u,v int32
var d,N,O,w,x,P,Q int32
var y int64
n= *_i32(a,uint32(l0)+uint32(_consts[178]))
if uint32(l1)<uint32(n){goto e
}
k=n
f:if uint32(k)<uint32(l1){goto g
}
if l3!=0{goto c
}
return 0
e:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+68)
B=Fn30803(m,z,A)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B!=0{goto h
}
c=l0+12
if c==0{goto a
}
D= *_i32(a,uint32(c)+32)
if D==0{goto a
}
E= *_i32(a,uint32(c)+36)
if E==0{goto a
}
b= *_i32(a,uint32(c)+28)
if b==0{goto a
}
F= *_i32(a,uint32(b))
if F!=c{goto a
}
G= *_i32(a,uint32(b)+4)
if 31<uint32(G-16180){goto a
}
e=0
*_i32(a,uint32(b)+52)=e
y=0
*_i64(a,uint32(b)+44)=y
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(c)+44)=e
*_i64(a,uint32(c)+20)=y
*_i32(a,uint32(c)+8)=e
o= *_i32(a,uint32(b)+12)
if o!=0{goto i
}
j: *_i64(a,uint32(b)+60)=0
*_i32(a,uint32(b)+36)=0
*_i32(a,uint32(b)+24)=32768
*_i64(a,uint32(b)+16)= -4294967296
*_i64(a,uint32(b)+4)=16180
*_i64(a,uint32(b)+uint32(_consts[179]))= -4294967295
j=b+1332
*_i32(a,uint32(b)+112)=j
*_i32(a,uint32(b)+84)=j
*_i32(a,uint32(b)+80)=j
a:f=0
*_i32(a,uint32(l0)+28)=f
*_i32(a,uint32(l0)+12)=l0+72
*_i32(a,uint32(l0)+16)=f
p=l0+8264
*_i32(a,uint32(l0)+uint32(_consts[180]))=p
*_i32(a,uint32(l0)+24)=l0+4168
*_i32(a,uint32(l0)+uint32(_consts[181]))=p
*_i32(a,uint32(l0)+uint32(_consts[178]))=f
k=f
goto f
b:return 0
h:return 0
i: *_i32(a,uint32(c)+48)=o&1
goto j
c:l=l2
i=l3
t=0
k:L= *_i32(a,uint32(l0)+uint32(_consts[180]))
u= *_i32(a,uint32(l0)+uint32(_consts[181]))
v=L-u
if uint32(v)<uint32(i){goto l
}
d=i
m:if d!=0{goto n
}
o:N= *_i32(a,uint32(l0)+uint32(_consts[181]))
*_i32(a,uint32(l0)+uint32(_consts[181]))=N+d
O= *_i32(a,uint32(l0)+uint32(_consts[178]))
*_i32(a,uint32(l0)+uint32(_consts[178]))=O+d
w=d+t
x=i-d
if x!=0{goto p
}
d:return w
g:g=l1-k
q:q= *_i32(a,uint32(l0)+uint32(_consts[181]))
H= *_i32(a,uint32(l0)+uint32(_consts[180]))
r=H-q
if uint32(r)<uint32(g){goto r
}
h=g
s: *_i32(a,uint32(l0)+uint32(_consts[181]))=q+h
I= *_i32(a,uint32(l0)+uint32(_consts[178]))
*_i32(a,uint32(l0)+uint32(_consts[178]))=h+I
s=g-h
if s==0{goto t
}
J=Fn31488(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J==0{g=s
goto q
}
return 0
t:if l3!=0{goto c
}
return 0
r:h=r
goto s
l:d=v
goto m
n:base.MemoryCopy(m,l,u,d)
goto o
p:P=Fn31488(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P==0{l=d+l
i=x
t=w
goto k
}
goto d
goto d
}
func Fn31547(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var d,c,k,l,n,b,e,o,p,i,q,r,s,f,t,u int32
var j,g int32
var v,w,x,y,h,z,A,B,C int64
d=0
c= *_i32(a,uint32(l1)+760)
base.MemoryFill(m,l0,d,int32(780))
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l1
k=1
*_u8(a,uint32(l0)+65)=uint8(k)
l= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0))=l
if l3==d{}else{n= *_i32(a,uint32(l3)+156)
b= *_i32(a,uint32(n))
*_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+20)=b+56
*_i32(a,uint32(l0)+16)=b+20
e=0
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+48)=e
v= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+64)=v
o= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+88)=o
w= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+56)=w
x= *_i64(a,uint32(b)+36)
*_i64(a,uint32(b)+72)=x
y= *_i64(a,uint32(b)+44)
*_i64(a,uint32(b)+80)=y
*_i64(a,uint32(l0)+68)=0
if l2==0{}else{if l4==0{}else{p= *_i32(a,uint32(l2)+40)
i= *_i32(a,uint32(p))
if i==0{}else{q= *_i32(a,uint32(i))
*_i32(a,uint32(l0)+72)=q
r= *_i32(a,uint32(l3)+156)
s= *_i32(a,uint32(r)+36)
*_i32(a,uint32(l0)+68)=s
}
}
}
}
h=0
*_i64(a,uint32(l0)+40)=h
*_i64(a,uint32(l0)+32)=h
*_i64(a,uint32(l0)+24)=h
z= *(*int64)(unsafe.Add(a,_consts[182]))
*_i64(a,uint32(l0)+76)=z
A= *(*int64)(unsafe.Add(a,_consts[183]))
*_i64(a,uint32(l0)+84)=A
B= *(*int64)(unsafe.Add(a,_consts[184]))
*_i64(a,uint32(l0)+92)=B
C= *(*int64)(unsafe.Add(a,_consts[185]))
*_i64(a,uint32(l0)+100)=C
*_i32(a,uint32(l0)+108)=c
f= *_i32(a,uint32(c)+120)
*_i32(a,uint32(l0)+732)=f
t= *_i32(a,uint32(c)+1352)
*_i32(a,uint32(l0)+748)=t
u= *_i32(a,uint32(c)+1412)
if u==1{g=d
}else{if uint32(f)<1240{g=107
}else{if uint32(f)<33900{j=1131
}else{j=32768
}
g=j
}
}
*_i32(a,uint32(l0)+776)=l7
*_i32(a,uint32(l0)+772)=l6
*_i32(a,uint32(l0)+760)=l5
*_i32(a,uint32(l0)+740)=g
return
}
func Fn31771(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var g,o,b,p,c,q,r,s,t,u,v,k,w,d,x,y int32
var z,A,B,C,D,E,h int32
var i,l,e,F,j,f float64
var n int64
g=0
o=m.G0
b=o-80
m.G0=b
p= *_i32(a,uint32(l3))
if g<p{h=g
goto c
}
i=base.F64_mul(l1,float64(8.64e+07))
c=b+8
if l0!=0{goto d
}
l=base.F64_add(i,float64(-2.88e+07))
e:n=0
*_i64(a,uint32(c)+40)=n
*_f64(a,uint32(c))=l
*_i64(a,uint32(c)+48)=n
k=0
*_u8(a,uint32(c)+56)=uint8(k)
*_u8(a,uint32(c)+56)=uint8(k)
e=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(c)+32)=e
*_f64(a,uint32(c)+24)=e
*_f64(a,uint32(c)+16)=e
*_f64(a,uint32(c)+8)=e
*_f64(a,uint32(b))=float64(0)
w=m.G0
d=w-16
m.G0=d
*_i32(a,uint32(d)+12)=25833660
F= *_f64(a,uint32(b))
j=Fn31753(m,c,d+12,F,float64(29.530588853),l2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
m.G0=d+16
y= *_i32(a,uint32(l3))
if 0<y{f=float64(0)
goto b
}
if l0!=0{goto f
}
f=base.F64_floor(base.F64_div(base.F64_add(j,float64(2.88e+07)),float64(8.64e+07)))
b:h=base.I32_trunc_sat_f64_s(f)
c:m.G0=b+80
return h
d:q= *_i32(a,uint32(l0))
r= *_i32(a,uint32(q)+24)
m.T0[r].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,i,0,b+8,b,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
t= *_i32(a,uint32(l3))
if 0<t{h=g
goto c
}
u= *_i32(a,uint32(b))
v= *_i32(a,uint32(b)+8)
l=base.F64_sub(i,base.F64_convert_i32_s(u+v))
goto e
a:return 0
f:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+24)
m.T0[A].(func(*base.Module,int32,float64,int32,int32,int32,int32))(m,l0,j,0,b+76,b+72,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l3))
if 0<C{f=float64(0)
goto b
}
D= *_i32(a,uint32(b)+72)
E= *_i32(a,uint32(b)+76)
f=base.F64_floor(base.F64_div(base.F64_add(j,base.F64_convert_i32_s(D+E)),float64(8.64e+07)))
goto b
}
func Fn31931(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var s,b,l,t,u,v,w,i,n,c,x,d,k,j,y,o int32
var z,A,B,C,p,D,E,F,e,f,q,g,G,r,H,I int32
var J,K,L int32
var h int64
_,_,_=x,I,K
s=m.G0
b=s-400
m.G0=b
l= *_i32(a,uint32(l0)+112)
if l==0{goto e
}
u= *_i32(a,uint32(l3)+4)
if u!= -1{goto c
}
if 4294967294<uint64(l1+2147483647){goto c
}
v=int32(*_u8(a,uint32(l)+uint32(_consts[186])))
if v&1==0{goto c
}
Fn31925(m,l0,base.I32_wrap_i64(l1),base.I32_wrap_i64(int64(uint64(l1)>>63)),l2)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
d:m.G0=b+400
return l2
e:Fn35503(m,l2)
a=m.M
t=m.ExcPending
if t==0{goto d
}
a:return 0
c:i=0
*_i32(a,uint32(b)+380)=i
n=8
c=b+n
*_i32(a,uint32(c))=25842336
x=Fn32068(m,b+12)
a=m.M
*_i32(a,uint32(c)+280)=i
*_u8(a,uint32(c)+148)=uint8(i)
*_i32(a,uint32(c)+144)=n
*_i32(a,uint32(c)+140)=b+160
*_u8(a,uint32(c)+136)=uint8(i)
*_i32(a,uint32(c))=25858020
d=b+296
h=0
*_i64(a,uint32(d)+8)=h
k=0
*_u8(a,uint32(d)+4)=uint8(k)
*_u16(a,uint32(d)+16)=uint16(k)
*_i64(a,uint32(d)+24)=h
*_i64(a,uint32(d)+32)=h
*_i64(a,uint32(d)+40)=h
*_i64(a,uint32(d)+48)=h
*_u16(a,uint32(d)+56)=uint16(k)
*_i32(a,uint32(d))=25855028
j=b+360
y=17
*_u8(a,uint32(j)+10)=uint8(y)
o=0
*_u16(a,uint32(j)+8)=uint16(o)
*_i32(a,uint32(j)+4)=o
*_i32(a,uint32(j))=25849780
*_i32(a,uint32(c)+364)=9844351
Fn32409(m,d,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+112)
Fn32450(m,A+752,c,b+380)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+380)
if 0<C{goto b
}
p=int32(*_i16(a,uint32(l2)+4))
D= *_i32(a,uint32(l2)+8)
*_i64(a,uint32(l3)+8)=0
E=Fn32094(m,c,l3,b+380)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if p<0{goto f
}
e=p>>5
g:if e==0{goto b
}
if E==0{goto b
}
f=b+384
q=0
*_u16(a,uint32(f)+12)=uint16(q)
*_i32(a,uint32(f)+8)=l3
*_i32(a,uint32(f))=25842484
*_i32(a,uint32(f)+4)=q
if e==0{goto b
}
g= *_i32(a,uint32(f)+8)
G= *_i32(a,uint32(g)+4)
if G== -1{goto b
}
r= *_i32(a,uint32(g)+8)
if r== -1{goto b
}
*_i32(a,uint32(g)+8)=e+r
H= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+12)=H+e
b: *_i32(a,uint32(b)+388)=l2
*_i32(a,uint32(b)+384)=26254056
I=Fn32091(m,c,b+384,b+380)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn32623(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto d
f:e=D
goto g
}
func Fn32094(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,A,b,c,B,g,C,D,E,F,G,H,I,d,p,h int32
var q,r,J,K,s,t,f,i,u,v,j,w,k,x,y,z int32
var l,n int32
var o int64
e=0
A=m.G0
b=A-32
m.G0=b
c= *_i32(a,uint32(l1)+4)
if c== -1{n=e
goto a
}
if 14<=uint32(c){goto e
}
B=0
*_u8(a,uint32(b)+24)=uint8(B)
o=0
*_i64(a,uint32(b)+16)=o
*_i64(a,uint32(b)+8)=o
*_i64(a,uint32(b))=o
g=2
*_i32(a,uint32(b)+20)=g
*_u8(a,uint32(b)+24)=uint8(g)
*_i32(a,uint32(b)+8)=c
C= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+16)=D
*_i32(a,uint32(b)+12)=C
*_i32(a,uint32(b)+8)=c
*_i32(a,uint32(b)+20)=g
E=Fn32093(m,l0,b,0)
a=m.M
F=m.ExcPending
if F!=0{goto f
}
if E!=0{goto g
}
if c!=1{l=e
goto b
}
I= *_i32(a,uint32(l1)+12)
if I!=0{l=e
goto b
}
d= *_i32(a,uint32(l0)+128)
p= *_i32(a,uint32(l0)+132)
if p<=0{k=d
goto c
}
h=p+d
q=d+1
if q<h{goto h
}
r=q
i:J= *_i32(a,uint32(l0)+88)
K=int32(*_u8(a,uint32(l0)+4))
if K!=0{goto j
}
s=l0+88
k:t=0
f=d
l:i=int32(*_u8(a,uint32(f+s)))
switch i-32{case 0,6:j=1
goto d
default:}
u=base.B2i32(i==34)
if i==34{j=u
goto d
}
v=1
if(t^v)&v==0{k=f
goto c
}
j=u
d:w=f+1
if w<h{t=j
f=w
goto l
}
k=r
c:x=k-d
*_i32(a,uint32(l1)+8)=x
y=x
z=0
m: *_i32(a,uint32(l1)+12)=y
l=z
b:n=l
a:m.G0=b+32
return n
e: *_i32(a,uint32(l2))=1
n=e
goto a
f:return 0
g:G= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+8)=G
H= *_i32(a,uint32(b)+16)
y=H
z=1
goto m
h:r=h
goto i
j:s=J
goto k
}
func Fn32355(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,y,b,z,A,n,o,f,g,B,j,k,C,l,p,c int32
var q,r,s,e,d,D,E,F,G,H,I,J,K,t,L,N int32
var O,P,Q,R,S,T,h,u,v,U,w,x,V,W,X int32
_,_,_,_,_,_,_,_=E,G,I,L,O,Q,S,W
i=0
y=m.G0
b=y-16
m.G0=b
z=2
*_u16(a,uint32(l0)+4)=uint16(z)
*_i32(a,uint32(l0))=26254004
A= *_i32(a,uint32(l1)+8)
n=int32(*_i16(a,uint32(l1)+4))
if n<i{goto g
}
o=n>>5
h:if o<=0{goto d
}
f=i
g=i
i:B= *_i32(a,uint32(l1)+8)
j=int32(*_i16(a,uint32(l1)+4))
if j<0{goto j
}
k=j>>5
k:if uint32(k)<=uint32(g){e=65535
goto b
}
C= *_i32(a,uint32(l1)+16)
if j&2!=0{goto l
}
l=C
m:p=l+g<<1
c=int32(*_u16(a,uint32(p)))
if c&63488!=55296{e=c
goto b
}
if c&1024==0{goto n
}
if g<=0{e=c
goto b
}
s=int32(*_u16(a,uint32(p-2)))
if s&64512!=55296{e=c
goto b
}
e=c+s<<10-56613888
b:d=e
o:switch d-37{case 0,6,8:goto e
case 1,3,4,5,7:goto f
case 2:goto p
default:}
if d==164{goto e
}
if d!=8240{goto f
}
e:if f==0{goto q
}
I=Fn35532(m,l0,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=f
c:if uint32(d)<65536{goto r
}
u=2
s:v=u+g
U= *_i32(a,uint32(l1)+8)
w=int32(*_i16(a,uint32(l1)+4))
if w<0{goto t
}
x=w>>5
u:if v<x{f=h
g=v
goto i
}
if h==0{goto d
}
V=39
*_u16(a,uint32(b)+14)=uint16(V)
W=Fn35502(m,l0,b+14,0,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d:m.G0=b+16
return
g:o=A
goto h
p:S=Fn35502(m,l0,25853086,0,-1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+4)=25853086
h=f
goto c
f:if f==2{goto v
}
Q=Fn35532(m,l0,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=f
goto c
j:k=B
goto k
l:l=l1+6
goto m
n:q=g+1
if q==k{e=c
goto b
}
r=int32(*_u16(a,uint32(l+q<<1)))
if r&64512!=56320{e=c
goto b
}
d=c<<10+r-56613888
goto o
q:D=39
*_u16(a,uint32(b)+10)=uint16(D)
E=Fn35502(m,l0,b+10,0,1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn35532(m,l0,d)
a=m.M
H=m.ExcPending
if H==0{h=2
goto c
}
a:return
v:K=39
*_u16(a,uint32(b)+12)=uint16(K)
t=0
L=Fn35502(m,l0,b+12,t,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn35532(m,l0,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
h=t
goto c
r:u=1
goto s
t:x=U
goto u
}
func Fn32462(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var b,A,h,B,C,c,n,o,p,i,d,D,e,E,F,G int32
var j,k,q,r,l,s,t,H,u,v,w,f,x,I,y,g int32
var z,J,K,L,N,O,P int32
_=N
b=0
A=m.G0
h=A-16
m.G0=h
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+4)=40
*_u16(a,uint32(l0)+8)=uint16(b)
*_i32(a,uint32(l0))=l0+9
Fn34274(m,l0,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if uint64(l1)<1001{goto a
}
C= *_i32(a,uint32(l2))
if 0<C{goto a
}
c= *_i32(a,uint32(l0)+52)
if c<=0{goto d
}
n=c&3
o= *_i32(a,uint32(l0))
if 4<=uint32(c){goto e
}
q=b
r=b
f:l=r+o
s=q
t=n
g:H=int32(*_u8(a,uint32(l)))
u=s+base.B2i32(H==48)
v=1
w=t-v
if w!=0{l=l+v
s=u
t=w
goto g
}
f=u
c:if f!=c-1{goto a
}
x= *_i32(a,uint32(l0))
I=int32(*_u8(a,uint32(x)))
if I!=49{goto a
}
y=0
*_i32(a,uint32(l0)+52)=y
*_u8(a,uint32(x))=uint8(y)
g=h+8
z=8996425
*_i32(a,uint32(g))=z
J=Fn37997(m,z)
a=m.M
*_i32(a,uint32(g)+4)=J
K= *_i32(a,uint32(g))
L= *_i32(a,uint32(g)+4)
N=Fn34270(m,l0,K,L,l2)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
Fn34274(m,l0,base.I64_extend_i32_s(f),l2)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
a:m.G0=h+16
return
b:return
d:f=b
goto c
e:p=b
i=b
h:d=i+o
D=int32(*_u8(a,uint32(d)))
e=48
E=int32(*_u8(a,uint32(d+1)))
F=int32(*_u8(a,uint32(d+2)))
G=int32(*_u8(a,uint32(d+3)))
j=p+base.B2i32(D==e)+base.B2i32(E==e)+base.B2i32(F==e)+base.B2i32(G==e)
k=i+4
if c&2147483644!=k{p=j
i=k
goto h
}
if n==0{f=j
goto c
}
q=j
r=k
goto f
}
func Fn32953(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,g,k,A,l,B,b,n,o,p,q,r int64
var e,s,t,u,C,D,v,E,F,G,H,I,c,J,K,L int32
var N,O,h,w,P,Q,x,i,f,d,y,z,R int32
j=base.I64_extend_i32_s(l1)
g=j*33-64294557
k=12053
if 0<=g{goto c
}
l=1
B=base.I64_div_s(g+l,k)
b=B-l
d:if uint64(b-2147483647)<=18446744069414584319{goto e
}
n=b+1
e=base.I32_wrap_i64(n)
s=e<<3
t=s+21
u=33
if 0<=t{goto f
}
D=base.I32_div_s(s+22,u)
v=D-1
g:o=base.I64_extend_i32_u(v)+b*365
E=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if E!=0{goto h
}
p=0
i:if p<=b{goto j
}
q=o
k:c=base.I32_wrap_i64(j-1948320-q)
if c==365{goto l
}
if 215<c{goto a
}
h=c
w=e
m:P=base.I32_div_s(h,int32(31))
x=h
i=w
f=P
n:d=1
*_u8(a,uint32(l0)+100)=uint8(d)
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+8)=i
*_u8(a,uint32(l0)+119)=uint8(d)
*_i32(a,uint32(l0)+80)=i
y=257
*_u16(a,uint32(l0)+101)=uint16(y)
*_i32(a,uint32(l0)+12)=f
*_u8(a,uint32(l0)+123)=uint8(d)
*_i32(a,uint32(l0)+96)=f
*_u16(a,uint32(l0)+105)=uint16(y)
z=x+d
*_i32(a,uint32(l0)+28)=z
R=int32(*_i16(a,uint32(f<<(uint(d)%32))+uint32(_consts[188])))
*_i32(a,uint32(l0)+24)=z-R
return
c:A=base.I64_div_s(g,k)
b=A
goto d
e: *_i32(a,uint32(l2))=1
return
f:C=base.I32_div_s(t,u)
v=C
goto g
a:Q=base.I32_div_u_s(c-6,int32(30))
x=c
i=e
f=Q
goto n
h:p=1502
goto i
j:F=Fn32948(m)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H=Fn35425(m,F,base.I32_wrap_i64(b))
a=m.M
I=m.ExcPending
if I==0{q=o-base.I64_extend_i32_u(base.B2i32(H!=0))
goto k
}
b:return
l:J=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if J!=0{goto o
}
r=0
p:if n<r{goto a
}
K=Fn32948(m)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
N=Fn35425(m,K,e)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N==0{goto a
}
h=0
w=base.I32_wrap_i64(b)+2
goto m
o:r=1502
goto p
}
func Fn33583(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,X,b,Y,Z,l,C,aa,D,n,o,c,ab,ac,ad,ae int32
var af,ag,p,E,q,ah,j,ai,r,s,aj,e,F,t,G,ak int32
var u,k,v,H,I,J,d,al,K,w,am,f,an,x,y,L int32
var N,z,O,A,P,Q,R,S,T,g,U,h,ao,V,W,i int32
var ap,aq int32
_,_=ao,ap
B=0
X=m.G0
b=X-80
m.G0=b
Y=2
*_u16(a,uint32(b)+20)=uint16(Y)
*_i32(a,uint32(b)+16)=26254004
if l0==B{goto d
}
Z= *_i32(a,uint32(l0)+108)
l=Z
e:C= -1
aa= *_i32(a,uint32(l2))
if 0<aa{i=C
goto a
}
if l<=0{i=C
goto a
}
D=2147483647
n=l
o=B
f:c=int32(uint32(n+o)>>1)
if c==D{goto g
}
ab=Fn35656(m,l0,c,b+12,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
ad= *_i32(a,uint32(l2))
if 0<ad{goto h
}
*_i32(a,uint32(b)+8)=ab
ae= *_i32(a,uint32(b)+12)
Fn35513(m,b+16,1,b+8,ae)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
ag= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=ag
p=int32(*_i16(a,uint32(l1)+4))
E=int32(*_u16(a,uint32(b)+20))
if E&1!=0{goto i
}
q=0
ah= *_i32(a,uint32(l1)+8)
if p<q{goto j
}
j=p>>5
k:ai= *_i32(a,uint32(b)+32)
r=base.I32_extend16_s(E)
if r&2!=0{goto l
}
s=ai
m:aj= *_i32(a,uint32(b)+24)
if r<0{goto n
}
e=r>>5
o:F=0
if F<e{goto p
}
t=F
q:G=int32(*_u16(a,uint32(l1)+4))
if G&1!=0{g=255
goto b
}
ak= *_i32(a,uint32(l1)+8)
u=base.I32_extend16_s(G)
if u<0{goto r
}
k=u>>5
s:if q<k{goto t
}
v=k
u:H=k-v
if j<H{goto v
}
I=H
w:J=0
if J<=j{goto x
}
d=J
y:if s==0{goto z
}
al= *_i32(a,uint32(l1)+16)
K=e&(e>>31)<<1
w=s+K
if t<0{goto A
}
f=t
B:an=base.B2i32(d<f)
x=base.B2i32(f<d)-an
if d<f{goto C
}
y=f
D:if y<=0{g=x
goto b
}
if u&2!=0{goto E
}
L=al
F:N=v<<1+L
if N==w{g=x
goto b
}
z=N
O=y+1
A=w
G:P=int32(*_u16(a,uint32(z)))
Q=int32(*_u16(a,uint32(A)))
if P==Q{goto H
}
g=int32(uint32(P-Q)>>15)|1
b:U=base.I32_extend8_s(g)
I:h=U
J:ao=base.B2i32(h<0)
if h<0{goto K
}
V=c
L:if h<0{goto M
}
W=n
N:if h!=0{D=c
n=W
o=V
goto f
}
i=c
a:ap=Fn35521(m,b+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
m.G0=b+80
return i
d:l=0
goto e
g:i= -1
goto a
c:return 0
h:i= -1
goto a
i:h=(p^ -1)&1
goto J
j:j=ah
goto k
l:s=b+22
goto m
n:e=aj
goto o
p:t=e
goto q
r:k=ak
goto s
t:v=q
goto u
v:I=j
goto w
x:d=I
goto y
z:U=base.I32_extend8_s(base.B2i32(d!=0))
goto I
A:am=Fn35766(m,w+K)
a=m.M
f=am
goto B
C:y=d
goto D
E:L=l1+6
goto F
H:R=2
S=1
T=O-S
if S<T{z=z+R
O=T
A=A+R
goto G
}
g=x
goto b
K:V=o
goto L
M:W=c
goto N
}
func Fn33861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,aw,b,ax,ay,az,aA,aB,aC,h,aD,c,aE,aF,aG,i int32
var aH,aI,aJ,aK,aL,aM,E,aN,F,G,aO,j,aP,d,aQ,aR int32
var aS,k,aT,aU,aV,aW,aX,aY,H,aZ,I,J,a0,K,a1,L int32
var l,N,x,a2,a3,y,z,A,O,P,Q,R,S,T,U,B int32
var n,V,W,X,Y,Z,g,o,C,p,aa,ab,q,r,D,s int32
var ac,ad,ae,af,e int32
var a4,a5,a6,a7,ag int64
var a8,a9,t,u,ba,ah,ai,aj,ak,al,am,an,bb,bc,v,w float64
var bd,ao,ap,aq,ar,as,at,au,be,bf,bg,bh,av float64
_,_=aO,a0
f=0
aw=m.G0
b=aw-208
m.G0=b
ax= *_i32(a,uint32(l3))
if f<ax{e=f
goto a
}
ay= *_i32(a,uint32(l0))
if ay!=2{goto h
}
i: *_i32(a,uint32(l3))=65804
e=f
a:m.G0=b+208
return e
j:aA=Fn33857(m,l0,l1,l2,l3)
a=m.M
aB=m.ExcPending
if aB!=0{goto k
}
aC= *_i32(a,uint32(l3))
if 0<aC{e=f
goto a
}
if aA&1==0{goto l
}
h=b+200
aD=m.G0
c=aD-32
m.G0=c
aE= *_i32(a,uint32(l3))
if 0<aE{goto b
}
aF= *_i32(a,uint32(l0))
if aF!=0{goto b
}
aG= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(aG))
aH= *_i32(a,uint32(l0)+4)
if aH==0{goto f
}
aI= *_i32(a,uint32(i)+8)
if aI!=1{goto b
}
aJ= *_i32(a,uint32(i)+4)
if aJ==30{goto f
}
b: *_i64(a,uint32(h))=0
c:m.G0=c+32
j=b+192
aP=m.G0
d=aP-32
m.G0=d
aQ= *_i32(a,uint32(l3))
if 0<aQ{goto d
}
aR= *_i32(a,uint32(l1))
if aR!=0{goto d
}
aS= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(aS))
aT= *_i32(a,uint32(l1)+4)
if aT==0{goto g
}
aU= *_i32(a,uint32(k)+8)
if aU!=1{goto d
}
aV= *_i32(a,uint32(k)+4)
if aV==30{goto g
}
d: *_i64(a,uint32(j))=0
e:m.G0=d+32
K= *_i32(a,uint32(b)+196)
a1= *_i32(a,uint32(b)+204)
if a1==0{goto m
}
if K==0{goto n
}
ag= *_i64(a,uint32(b)+192)
*_i64(a,uint32(b)+184)=ag
*_i64(a,uint32(b))=ag
L=b+200
l=0
N= *_i32(a,uint32(b)+4)
x= *_i32(a,uint32(L)+4)
if l<x{goto o
}
W=l
p:if W<N{goto q
}
X=l
r:Y=X
s:Z=Y
t:e=Z
goto a
h:az= *_i32(a,uint32(l1))
if az!=2{goto j
}
goto i
k:return 0
l: *_i32(a,uint32(l3))=65804
e=f
goto a
f:aK= *_i32(a,uint32(i)+8)
*_i32(a,uint32(c)+24)=aK
a4= *_i64(a,uint32(i))
*_i64(a,uint32(c)+16)=a4
aL=Fn32470(m,c+16)
a=m.M
aM=Fn34841(m,c+8,aL)
a=m.M
a5= *_i64(a,uint32(aM))
*_i64(a,uint32(c))=a5
E=Fn33845(m,l2,c,l3)
a=m.M
aN= *_i32(a,uint32(l3))
if 0<aN{goto u
}
if E==0{goto v
}
F= *_i32(a,uint32(E)+20)
if F!=0{goto w
}
G=9844351
x:aO=Fn34841(m,h,G)
a=m.M
goto c
u: *_i64(a,uint32(h))=0
goto c
v: *_i64(a,uint32(h))=0
*_i32(a,uint32(l3))=5
goto c
w:G=F
goto x
g:aW= *_i32(a,uint32(k)+8)
*_i32(a,uint32(d)+24)=aW
a6= *_i64(a,uint32(k))
*_i64(a,uint32(d)+16)=a6
aX=Fn32470(m,d+16)
a=m.M
aY=Fn34841(m,d+8,aX)
a=m.M
a7= *_i64(a,uint32(aY))
*_i64(a,uint32(d))=a7
H=Fn33845(m,l2,d,l3)
a=m.M
aZ= *_i32(a,uint32(l3))
if 0<aZ{goto y
}
if H==0{goto z
}
I= *_i32(a,uint32(H)+20)
if I!=0{goto A
}
J=9844351
B:a0=Fn34841(m,j,J)
a=m.M
goto e
y: *_i64(a,uint32(j))=0
goto e
z: *_i64(a,uint32(j))=0
*_i32(a,uint32(l3))=5
goto e
A:J=I
goto B
C:g=b+96
Fn33860(m,g,l0,l2,l3)
a=m.M
Fn33860(m,b+8,l1,l2,l3)
a=m.M
a8= *_f64(a,uint32(g)+8)
a9= *_f64(a,uint32(g))
o=b+124
C= -120
t=a8
u=a9
D:p= *_i32(a,uint32(o))
if p!=0{goto E
}
am=t
an=u
F:ab=C+8
if ab!=0{o=o+4
C=ab
t=am
u=an
goto D
}
q=b+8
bb= *_f64(a,uint32(q)+8)
bc= *_f64(a,uint32(q))
r=b+36
D= -120
v=bb
w=bc
G:s= *_i32(a,uint32(r))
if s!=0{goto H
}
at=v
au=w
I:ad=D+8
if ad!=0{r=r+4
D=ad
v=at
w=au
goto G
}
be= *_f64(a,uint32(b)+96)
bf= *_f64(a,uint32(b)+104)
bg= *_f64(a,uint32(b)+8)
bh= *_f64(a,uint32(b)+16)
av=base.F64_sub(base.F64_div(be,bf),base.F64_div(bg,bh))
if base.F64_lt(av,float64(0))!=0{goto J
}
ae=0
K:if base.F64_gt(av,float64(0))!=0{goto L
}
af=ae
M:e=af
goto a
m:if K==0{goto C
}
e= -1
goto a
n:e=1
goto a
o:a2= *_i32(a,uint32(b))
a3= *_i32(a,uint32(L))
y=N
z=a2
A=a3
O=l
P=x
N:if y==0{goto O
}
Q=int32(*_u8(a,uint32(A)))
R=base.I32_extend8_s(Q)
S=int32(*_u8(a,uint32(z)))
T=base.I32_extend8_s(S)
if T<R{goto P
}
U=O
Q:if R<T{goto R
}
B=U
S:if Q!=S{Y=B
goto s
}
n=1
V=P-n
if V!=0{y=y-n
z=z+n
A=A+n
O=B
P=V
goto N
}
W=x
goto p
O:Z=1
goto t
P:U=1
goto Q
R:B= -1
goto S
q:X= -1
goto r
E:ba= *_f64(a,uint32(C)+uint32(_consts[189]))
aa=p>>31
ah=Fn37887(m,ba,base.F64_convert_i32_u(p^aa-aa))
a=m.M
if p<0{goto T
}
aj=base.F64_mul(ah,u)
*_f64(a,uint32(g))=aj
ak=t
al=aj
U: *_i32(a,uint32(o))=0
am=ak
an=al
goto F
T:ai=base.F64_mul(ah,t)
*_f64(a,uint32(g)+8)=ai
ak=ai
al=u
goto U
H:bd= *_f64(a,uint32(D)+uint32(_consts[189]))
ac=s>>31
ao=Fn37887(m,bd,base.F64_convert_i32_u(s^ac-ac))
a=m.M
if s<0{goto V
}
aq=base.F64_mul(ao,w)
*_f64(a,uint32(q))=aq
ar=v
as=aq
W: *_i32(a,uint32(r))=0
at=ar
au=as
goto I
V:ap=base.F64_mul(ao,v)
*_f64(a,uint32(q)+8)=ap
ar=ap
as=w
goto W
J:ae= -1
goto K
L:af=1
goto M
}
func Fn33903(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,b,r,s,c,z,A,t,l,B,n,C,u,D,E,F int32
var G,g,h,H,I,d,v,J,K,L,N,i,O,w,e,P int32
var f,j,Q,o,p,x,k,y,R,S,T,U,V,W,X int32
_,_,_=L,U,W
q=m.G0
b=q+ -64
m.G0=b
r=int32(*_u16(a,uint32(l3)+4))
if r&1!=0{goto h
}
s=r&30
i: *_u16(a,uint32(l3)+4)=uint16(s)
if 2<=uint32(l1){goto j
}
c=Fn34278(m,360)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c!=0{goto k
}
l:t=int32(*_u16(a,uint32(l2)+4))
l=base.I32_extend16_s(t)
if t&17!=0{n=0
goto c
}
if l&2!=0{n=l2+6
goto c
}
B= *_i32(a,uint32(l2)+16)
n=B
c:C= *_i32(a,uint32(l2)+8)
if l<0{goto m
}
u=l>>5
n:Fn34873(m,c,n,u,l1,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l4))
if 0<E{goto o
}
G=2
*_u16(a,uint32(b)+4)=uint16(G)
*_i32(a,uint32(b))=26254004
g=0
if c==g{d=g
goto b
}
h= *_i32(a,uint32(c))
if c!=h{goto p
}
q:I= *_i32(a,uint32(c)+12)
d=I
b:v=Fn35525(m,b,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if v==0{goto r
}
L=Fn34891(m,c,v,d,3,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if d< -1{goto d
}
i=int32(*_u16(a,uint32(b)+4))
if i&16==0{goto d
}
O= *_i32(a,uint32(b)+12)
w=i&2
if w!=0{goto s
}
e=O
t:if d== -1{goto u
}
if d<e{goto v
}
x=e
w:k=x
x:if k<=1023{goto y
}
*_i32(a,uint32(b)+8)=k
y=i| -32
z:R=y&65519
*_u16(a,uint32(b)+4)=uint16(R)
d:Fn34871(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l4))
if 0<T{goto e
}
U=Fn33902(m,l0,b,l3,l4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e:W=Fn35521(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f:m.G0=b- -64
return l3
h:s=2
goto i
j: *_i32(a,uint32(l4))=1
goto f
a:return 0
k:base.MemoryFill(m,c,int32(0),int32(360))
A=257
*_u16(a,uint32(c)+68)=uint16(A)
goto l
m:u=C
goto n
o:Fn34871(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto f
p:if h==0{d=g
goto b
}
H= *_i32(a,uint32(h))
if H!=h{d=g
goto b
}
goto q
r: *_i32(a,uint32(l4))=7
Fn34871(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto e
s:e=29
goto t
u:P= *_i32(a,uint32(b)+16)
if w!=0{goto A
}
f=P
B:if e<=0{p=f
goto g
}
j=f
C:Q=int32(*_u16(a,uint32(j)))
if Q==0{p=j
goto g
}
o=j+2
if uint32(o)<uint32(f+e<<1){j=o
goto C
}
p=o
g:k=(p-f)>>1
goto x
A:f=q+ -58
goto B
v:x=d
goto w
y:y=i&31|k<<5
goto z
}
func Fn34237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,t,b,u,v,c,j,d,w,k,l,x,n,y,z,A int32
var g,o,p,e,q,f,r,B,C,s,D,E,F,G int32
var h int64
_,_,_=B,D,F
i= *_i32(a,uint32(l3))
if 0<i{goto b
}
t= *_i32(a,uint32(l0)+32)
if 0<t{goto d
}
b= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+16)
if b!=u{goto e
}
if b!=0{goto f
}
c=1024
g:if 536870911<uint32(c){goto h
}
j=c<<3
i:d=Fn34278(m,j)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto j
}
k= *_i32(a,uint32(l0)+20)
if k<=0{goto c
}
l=k<<3
if l==0{goto c
}
x= *_i32(a,uint32(l0)+12)
base.MemoryCopy(m,d,x,l)
c:n= *_i32(a,uint32(l0)+12)
if n!=0{goto k
}
l: *_i32(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+12)=d
z= *_i32(a,uint32(l3))
A= *_i32(a,uint32(l0)+20)
g=A
o=z
p=d
m: *_i32(a,uint32(l0)+20)=g+1
if 0<o{goto b
}
h= *_i64(a,uint32(l1))
e=base.I32_wrap_i64(int64(uint64(h)>>32))
if 65536<=e{goto n
}
q=p+g<<3
f= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(f)+52)
if 256<=e{goto o
}
s=r
p:D=Fn34273(m,f,base.I32_extend8_s(e),l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(q)+4)=l2
*_i32(a,uint32(q))=s
F=Fn34270(m,f,base.I32_wrap_i64(h),e,l3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:return
j: *_i32(a,uint32(l3))=7
return
d: *_i32(a,uint32(l3))=30
return
e:v= *_i32(a,uint32(l0)+12)
g=b
o=i
p=v
goto m
f:c=b<<2
goto g
h:j= -1
goto i
a:return
k:Fn33742(m,n)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto l
n: *_i32(a,uint32(l3))=8
return
o:B=Fn34273(m,f,base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(h)>>40))),l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
s=r^ -1
goto p
}
func Fn34376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var r,b,s,c,t,u,v,f,w,g,h,i,j,d,x,k int32
var e,l,y,z,A,B,C,D,E,F,G,H,n,I,o,p int32
var J,K,L,N,O,P,Q,R,S,T,U,q,V,W,X,Y int32
var Z int32
_,_,_,_,_,_,_=B,D,J,L,O,T,Y
r=m.G0
b=r-80
m.G0=b
s=Fn37990(m,l1,8420285)
a=m.M
if s==0{goto g
}
Q= *_i32(a,uint32(l0)+592)
if Q!=513{goto d
}
Fn34369(m,l0+44,8468688,l1,l2,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(l3)+4))
if S&1!=0{goto d
}
if l4!=0{goto b
}
T=Fn34373(m,l0,5,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:m.G0=b+80
return l3
g: *_i32(a,uint32(b)+76)=0
c=Fn35512(m,b+12,l2,-1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35554(m,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
f=l0+4
w=int32(*_u8(a,uint32(f)+4))
switch w{case 0:e=9844351
goto c
case 1:goto h
case 2:goto i
default:}
base.Wasm_trap_unreachable()
for{}
a:return 0
e:y=Fn35199(m,u,l,1,b+8,b+76)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+76)
if 0<A{goto j
}
F= *_i32(a,uint32(b)+8)
G=int32(*_u8(a,uint32(l3)+4))
if G&1!=0{goto k
}
l:n=0
I= *_i32(a,uint32(l3)+8)
o=int32(*_i16(a,uint32(l3)+4))
if o<n{goto m
}
p=o>>5
n:J=Fn35518(m,l3,n,p,y,0,F)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l4==0{goto o
}
p:O=Fn35521(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
c:l=e
goto e
h:e=l0+23
goto c
i:g= *_i32(a,uint32(f)+28)
h= *_i32(a,uint32(g)+8)
if h!=0{e=h
goto c
}
i=9844351
j= *_i32(a,uint32(g)+4)
if j!=0{goto q
}
d=i
r:x=int32(*_u8(a,uint32(d)))
if x==64{goto s
}
k=d
t:l=k
goto e
q:d=j
goto r
s:k=i
goto t
j:B=Fn35527(m,l3,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn35521(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
k:H=2
*_u16(a,uint32(l3)+4)=uint16(H)
goto l
m:p=I
goto n
o:L=Fn34373(m,l0,5,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto p
d:q=l0+44
V= *_i32(a,uint32(l0)+596)
if V==768{goto u
}
Fn34369(m,q,8588662,l1,l2,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f:if l4!=0{goto b
}
Y=Fn34373(m,l0,5,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
u:Fn34368(m,q,8588662,l1,l2,l3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
goto f
}
func Fn34731(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,q,D,E,F,r,s,t,u,G,H,I,J,K,L,g int32
var v,w,x,h,i,j,d,b,y,k,N,O,P,l,n,z int32
var e,Q,R,c,f,S,T,o,A,B,p int32
C= *_i32(a,uint32(l0)+12)
q= *_i32(a,uint32(C)+4)
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+112)
F= *_i32(a,uint32(E)+24)
r=F+3
s= *_i32(a,uint32(l1))
t=r-1
if s<t{goto f
}
g:return 0
f:u=s
h:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+112)
I= *_i32(a,uint32(H)+28)
if u<I{goto i
}
g=r
j:v= *_i32(a,uint32(l1))
w=v
x=v
k:h=x+1
if g<=h{B=h
goto a
}
i=h
l:if q<=0{goto m
}
*_i32(a,uint32(l1)+4)=i
d=1
n:b=0
y= *_i32(a,uint32(l0)+12)
k=d-1
if k<b{l=b
goto b
}
N= *_i32(a,uint32(y)+4)
if N<=k{l=b
goto b
}
O= *_i32(a,uint32(y)+12)
P= *_i32(a,uint32(O+k<<2))
l=P
b:n= *_i32(a,uint32(l)+24)
z= *_i32(a,uint32(n)+4)
e= *_i32(a,uint32(l1))
if e<0{c=b
goto c
}
if z<=e{c=b
goto c
}
Q= *_i32(a,uint32(n)+16)
R= *_i32(a,uint32(Q+e<<2))
c=R
c:f= *_i32(a,uint32(l1)+4)
if f<0{o=c
goto d
}
if z<=f{o=c
goto d
}
S= *_i32(a,uint32(n)+16)
T= *_i32(a,uint32(S+f<<2))
o=T^c
d:A=o&65535
if A==0{goto o
}
e:if A!=0{w=e
x=f
goto k
}
return 1
i:J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+112)
L= *_i32(a,uint32(K)+28)
g=L
goto j
a: *_i32(a,uint32(l1)+4)=B
p=w+1
*_i32(a,uint32(l1))=p
if p<t{u=p
goto h
}
goto g
m:j=i+1
if j<g{i=j
goto l
}
B=j
goto a
o:if d<q{d=d+1
goto n
}
goto e
goto e
}
func Fn35002(m*base.Module,l0 int32){a:=m.M
var k,l,n,b,e,f,d,o,p,q,g,c,r,s,t,u int32
var v,h,w,i,x,j,y,z,A,B int32
var C,D,E,F,G,H int64
k=m.G0
l=m.G4
if k-l<65536{goto d
}
n=m.G0
b=n-32
m.G0=b
e=0
*_i32(a,uint32(b)+28)=e
if l0==e{goto b
}
f= *_i32(a,uint32(l0)+4)
if f!=22692{goto e
}
f:g= *_i32(a,uint32(l0))
if g!=22693{goto g
}
h:u= *_i32(a,uint32(l0)+24)
v= *_i32(a,uint32(u)+20)
h= *_i32(a,uint32(v)+16)
if h!=0{goto i
}
j:i= *_i32(a,uint32(l0)+20)
if i!=l0+108{goto k
}
l:j= *_i32(a,uint32(l0)+24)
y=int32(*_u8(a,uint32(j)+17))
if y!=0{goto m
}
c:A=int32(*_u8(a,uint32(l0)+33))
if A!=0{goto b
}
Fn34280(m,l0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+32
return
d:base.Wasm_trap_unreachable()
for{}
e:C= *(*int64)(unsafe.Add(a,_consts[190]))
*_i64(a,uint32(b))=C
d=0
*_i32(a,uint32(b)+28)=d
o= *(*int32)(unsafe.Add(a,_consts[191]))
*_i32(a,uint32(b)+24)=o
D= *(*int64)(unsafe.Add(a,_consts[192]))
*_i64(a,uint32(b)+16)=D
E= *(*int64)(unsafe.Add(a,_consts[193]))
*_i64(a,uint32(b)+8)=E
*_i32(a,uint32(b)+4)=l0
p= *_i32(a,uint32(l0)+16)
m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,p,b,d,d,4,b+28)
a=m.M
q=m.ExcPending
if q==0{goto f
}
a:return
g:F= *(*int64)(unsafe.Add(a,_consts[194]))
*_i64(a,uint32(b))=F
c=0
*_i32(a,uint32(b)+28)=c
r= *(*int32)(unsafe.Add(a,_consts[195]))
*_i32(a,uint32(b)+24)=r
G= *(*int64)(unsafe.Add(a,_consts[196]))
*_i64(a,uint32(b)+16)=G
H= *(*int64)(unsafe.Add(a,_consts[197]))
*_i64(a,uint32(b)+8)=H
*_i32(a,uint32(b)+4)=l0
s= *_i32(a,uint32(l0)+12)
m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,s,b,c,c,c,4,b+28)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
goto h
i:m.T0[h].(func(*base.Module,int32))(m,l0)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto j
k:Fn34280(m,i)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto l
m:Fn35031(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto c
goto c
}
func Fn35027(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,s,g,t,u,v,h,i,w,e,x,c,y,z int32
var A,B,b,j,k,C,D,l,E,n,F,G,H,I,J,o int32
var K,L,N,O,f,d,P int32
p=m.G0
q=m.G4
if p-q<65536{goto e
}
r=m.G0
m.G0=r-32
if l1==0{goto f
}
s= *_i32(a,uint32(l1))
if 0<s{f=0
goto b
}
g= *_i32(a,uint32(l0)+16)
if g==0{goto d
}
t=int32(*_u8(a,uint32(g)))
if t==0{goto d
}
u=Fn35028(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
d=u
c:P=m.G0
m.G0=P+32
return d
e:base.Wasm_trap_unreachable()
for{}
f:d=0
goto c
b:d=f
goto c
d:h=0
i= *(*int32)(unsafe.Add(a,_consts[198]))
if i!=0{goto g
}
h:c=Fn35028(m,l0,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c==0{f=h
goto b
}
z= *_i32(a,uint32(l1))
if 0<z{f=h
goto b
}
A=int32(*_u8(a,uint32(l0)+8))
if A!=0{goto i
}
B=m.G0
b=B-16
m.G0=b
j=0
*_i32(a,uint32(b)+12)=j
k= *(*int32)(unsafe.Add(a,_consts[198]))
if k==j{goto j
}
o=k
k:K=1
*_u8(a,uint32(c)+16)=uint8(K)
L= *_i32(a,uint32(c)+12)
Fn35252(m,o,L+4,c,b+12)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l:m.G0=b+16
d=c
goto c
a:return 0
m:O= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=O+1
f=e
goto b
g:w= *_i32(a,uint32(l0)+20)
e=Fn35250(m,i,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if e!=0{goto m
}
goto h
i:d=c
goto c
j:C=Fn35060(m,b+12)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
l=0
E=int32(*(*uint16)(unsafe.Add(a,_consts[199])))
if C!=0{goto n
}
n=l
o:F=Fn35242(m,20633,20634,l,n&65535<<1,b+12)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[198]))=F
Fn34999(m,21,22707)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+12)
if 0<I{goto l
}
J= *(*int32)(unsafe.Add(a,_consts[198]))
o=J
goto k
n:n=E
goto o
}
func Fn35347(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,c,b,f,g,h,l,e,n,q,i,j,r,s,o,t int32
var u,v,w,d,p int32
k= *_i32(a,uint32(l0))
if k==0{*_i32(a,uint32(l1)+8)=0
*_i32(a,uint32(l0))=l1
return 1
}
c= *_i32(a,uint32(l1))
f=k
h=0
b=f
g=h
e:if l2!=0{goto f
}
v= *_i32(a,uint32(b))
w=Fn37990(m,c,v)
a=m.M
d=w
a:if 0<=d{goto g
}
c:if g==0{goto h
}
*_i32(a,uint32(g)+8)=l1
*_i32(a,uint32(l1)+8)=b
return 1
i: *_i32(a,uint32(b)+8)=l1
*_i32(a,uint32(l1)+8)=0
return 1
b:p= *_i32(a,uint32(b)+8)
if p!=0{f=p
h=b
b=f
g=h
goto e
}
goto i
g:if d!=0{goto b
}
return 0
f:l=Fn37997(m,c)
a=m.M
e= *_i32(a,uint32(b))
n=Fn37997(m,e)
a=m.M
q=base.B2i32(l!=1)
if l!=1{goto d
}
if n!=1{goto d
}
i=int32(*_u8(a,uint32(c)))
j=int32(*_u8(a,uint32(e)))
if i==j{goto j
}
if i==120{goto b
}
if j==120{goto c
}
d=base.I32_extend8_s(i)-base.I32_extend8_s(j)
goto a
d:if q==0{goto k
}
if n==1{goto l
}
o=Fn37990(m,c,e)
a=m.M
if o==0{goto m
}
t=Fn37990(m,e,26252794)
a=m.M
if t==0{goto b
}
u=Fn37990(m,c,26252794)
a=m.M
if u!=0{d=o
goto a
}
goto c
j:return 0
k:r=int32(*_i8(a,uint32(c)))
d=r-117
goto a
l:s=int32(*_i8(a,uint32(e)))
d=117-s
goto a
m:return 0
h: *_i32(a,uint32(l0))=l1
*_i32(a,uint32(l1)+8)=b
return 1
}
func Fn35513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,r,f,g,h,s,t,u,v,w,i,j,k,x,y int32
var z,A,l,n,o,B,C,e,p,D,b,q int32
c=int32(*_u16(a,uint32(l0)+4))
if c&16==0{goto g
}
h:return
g:d= *_i32(a,uint32(l2))
if d==0{goto i
}
if l3< -1{goto c
}
if base.B2i32(l1==0)&base.B2i32(l3== -1)!=0{goto c
}
if l1==0{goto a
}
if l3== -1{goto a
}
v=int32(*_u16(a,uint32(d+l3<<1)))
if v==0{goto a
}
c:if c&4==0{goto d
}
w= *_i32(a,uint32(l0)+16)
i=w-4
j= *_i32(a,uint32(i))
k=1
*_i32(a,uint32(i))=j-k
if j!=k{goto d
}
x= *_i32(a,uint32(l0)+16)
Fn34280(m,x-4)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
d:z=1
*_u16(a,uint32(l0)+4)=uint16(z)
*_i64(a,uint32(l0)+12)=0
return
i:if c&4==0{goto e
}
r= *_i32(a,uint32(l0)+16)
f=r-4
g= *_i32(a,uint32(f))
h=1
*_i32(a,uint32(f))=g-h
if g!=h{goto e
}
s= *_i32(a,uint32(l0)+16)
Fn34280(m,s-4)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
e:u=2
*_u16(a,uint32(l0)+4)=uint16(u)
return
b:return
a:if c&4==0{goto f
}
A= *_i32(a,uint32(l0)+16)
l=A-4
n= *_i32(a,uint32(l))
o=1
*_i32(a,uint32(l))=n-o
if n!=o{goto f
}
B= *_i32(a,uint32(l0)+16)
Fn34280(m,B-4)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
f:if l3== -1{goto j
}
b=l3
k:if b<=1023{goto l
}
*_i32(a,uint32(l0)+8)=b
q=65512
m: *_i32(a,uint32(l0)+16)=d
*_u16(a,uint32(l0)+4)=uint16(q)
*_i32(a,uint32(l0)+12)=b+base.B2i32(l1!=0)
goto h
j:e=0
n:p=e+2
D=int32(*_u16(a,uint32(d+e)))
if D!=0{e=p
goto n
}
b=(p-2)>>1
goto k
l:q=b<<5|8
goto m
}
func Fn35771(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,g,t,u,v,w,x,y,z,h,A,B,i,C,I,c int32
var j,D,J,d,K,k,l,n,E,o,F,G,p,H,q,r int32
var f,s,e int32
b=0
if l0==b{e=b
goto a
}
if l1< -1{e=b
goto a
}
if l2==0{e=b
goto a
}
if l3< -1{e=b
goto a
}
if l3&l1<0{goto e
}
if l1<0{goto f
}
c=l1
g:if l3<0{goto h
}
d=l3
i:K=base.B2i32(c<d)
k=base.B2i32(d<c)-K
if l0==l2{f=k
goto b
}
if c<d{goto j
}
l=d
k:if l==0{f=k
goto b
}
n=l2
E=l<<1
o=l0
l:F=int32(*_u16(a,uint32(o)))
G=int32(*_u16(a,uint32(n)))
if F==G{goto m
}
q=G
r=F
c:f=r&65535-q
b:s=f
d:e=s
a:return e
e:if l0==l2{s=0
goto d
}
g=int32(*_u16(a,uint32(l0)))
t=int32(*_u16(a,uint32(l2)))
if g!=t{q=t
r=g
goto c
}
u=l2
v=l0
w=g
n:x=0
if w&65535==x{s=x
goto d
}
y=2
z=v+y
h=int32(*_u16(a,uint32(z)))
A=u+y
B=int32(*_u16(a,uint32(A)))
if h==B{u=A
v=z
w=h
goto n
}
q=B
r=h
goto c
f:i=b
o:C=i+2
I=int32(*_u16(a,uint32(l0+i)))
if I!=0{i=C
goto o
}
c=(C-2)>>1
goto g
h:j=0
p:D=j+2
J=int32(*_u16(a,uint32(l2+j)))
if J!=0{j=D
goto p
}
d=(D-2)>>1
goto i
j:l=c
goto k
m:p=2
H=E-p
if H!=0{n=n+p
E=H
o=o+p
goto l
}
f=k
goto b
}
func Fn36099(m*base.Module,l0 int32){a:=m.M
var n,o,p,q,g,h,c,r,s,t,d,b,e,i,f,u int32
var j,k,v,w,x,l,y,z,A,B,C,D,E int32
n=m.G0
o=m.G4
if n-o<65536{goto d
}
p=m.G0
m.G0=p-32
if l0!=0{goto e
}
Fn37790(m,9260885,9130324,399,8406167)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
f:E=m.G0
m.G0=E+32
return
g:Fn37790(m,9560313,9130324,219,8700958)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn37790(m,9560313,9130324,400,8406167)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
e:q=int32(*_u16(a,uint32(l0)))
if q!=3{goto h
}
g= *_i32(a,uint32(l0)+8)
if g!=0{goto i
}
j: *_i32(a,uint32(l0))=3
*_i64(a,uint32(l0)+8)= -4294967296
y= *(*int32)(unsafe.Add(a,_consts[200]))
*_i32(a,uint32(l0)+4)=y
z=int32(*_u8(a,uint32(l0)+20))
A=z&252
*_u8(a,uint32(l0)+20)=uint8(A)
goto f
i:h=l0+8
c=g
k:r=int32(*_u16(a,uint32(l0)))
if r!=3{goto g
}
s= *_i32(a,uint32(c))
t= *_i32(a,uint32(c)+8)
d= *_i32(a,uint32(c)+16)
e=c
f=h
b=e
i=f
l:u= *_i32(a,uint32(b))
if s!=u{goto c
}
j= *_i32(a,uint32(b)+8)
if j!=t{goto c
}
k= *_i32(a,uint32(j)+4)
if k!=0{goto m
}
n:x= *_i32(a,uint32(b)+16)
*_i32(a,uint32(i))=x
if b!=0{goto o
}
b: *_i32(a,uint32(h))=d
if d!=0{c=d
goto k
}
goto j
c:l= *_i32(a,uint32(b)+16)
if l!=0{e=l
f=b+16
b=e
i=f
goto l
}
goto b
m:v=m.T0[k].(func(*base.Module,int32)int32)(m,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<0{goto b
}
goto n
a:return
o:Fn38023(m,b)
a=m.M
goto b
}
func Fn36521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,n,c,b,o,p,q,d,r,s,t,f,u,i,v,e int32
var w,g,x,y,j,k,l int32
_,_=p,s
h=0
n=m.G0
c=n-32
m.G0=c
b=Fn38022(m,48)
a=m.M
if b==h{goto b
}
c: *_i32(a,uint32(b)+12)=16384
d=Fn38022(m,16386)
a=m.M
*_i32(a,uint32(b)+4)=d
if d==0{goto d
}
e: *_i64(a,uint32(b)+16)=4294967296
f=0
*_u16(a,uint32(d))=uint16(f)
*_i32(a,uint32(b)+44)=f
*_i32(a,uint32(b)+28)=1
*_i32(a,uint32(b)+8)=d
u= *(*int32)(unsafe.Add(a,_consts[201]))
i= *_i32(a,uint32(l1)+20)
if i==f{goto a
}
v= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(i+v<<2))
if b!=e{goto a
}
w= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+28)=w
g= *_i32(a,uint32(e)+8)
*_i32(a,uint32(l1)+80)=g
*_i32(a,uint32(l1)+36)=g
x= *_i32(a,uint32(e))
*_i32(a,uint32(l1)+4)=x
*_i32(a,uint32(b))=l0
y=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(l1)+24)=uint8(y)
k=1
l=40
f: *_i32(a,uint32(b)+24)=0
*(*int32)(unsafe.Add(a,_consts[201]))=u
*_i32(a,uint32(b+l))=k
m.G0=c+32
return b
b: *_i32(a,uint32(c)+16)=9554739
o= *(*int32)(unsafe.Add(a,_consts[81]))
p=Fn37939(m,o,9742251,c+16)
a=m.M
q=m.ExcPending
if q==0{goto c
}
g:return 0
d: *_i32(a,uint32(c))=9554739
r= *(*int32)(unsafe.Add(a,_consts[81]))
s=Fn37939(m,r,9742251,c)
a=m.M
t=m.ExcPending
if t!=0{goto g
}
goto e
a:j=1
*_i32(a,uint32(b)+40)=j
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+32)=j
k=h
l=36
goto f
}
func Fn36625(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,p,l,X,A,Y,B,q,c,h,C,D,Z,E,f,aa int32
var F,r,ab,G,n,ac,ad,i,d,ae,s,t,H,I,j,J int32
var o,k,K,u,g,v,af,w,L,ag,N,O,ah,P,x,Q int32
var ai,R,S,aj,ak,T,U,V,al,y,z,am,an int32
var e,ao,ap,W int64
_=ae
b=Fn38022(m,160)
a=m.M
if b==0{goto e
}
p=0
*_i32(a,uint32(b)+24)=p
e=0
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i64(a,uint32(b)+144)=e
*_i64(a,uint32(b)+116)=e
*_i32(a,uint32(b)+96)=p
*_u8(a,uint32(b)+32)=uint8(p)
*_i32(a,uint32(b)+28)=l1
*_i64(a,uint32(b)+128)=e
*_i64(a,uint32(b)+133)=e
*_i64(a,uint32(b)+152)=687194767360
l=b+100
if l0!=0{goto f
}
W=0
*_i64(a,uint32(l))=W
*_i32(a,uint32(b)+124)=0
*_i64(a,uint32(l)+8)=W
g:return b
e:return 0
f:ao= *_i64(a,uint32(l0)+236)
*_i64(a,uint32(l)+8)=ao
ap= *_i64(a,uint32(l0)+228)
*_i64(a,uint32(l))=ap
X= *_i32(a,uint32(l0)+744)
*_i32(a,uint32(b)+124)=X
if int32(1)<<(uint(l1)%32)&4895!=0{goto h
}
A=0
i:if A==0{goto j
}
k:t= *_i32(a,uint32(l0)+248)
if t<=0{goto g
}
H= *_i32(a,uint32(l0)+244)
I=b+156
j=0
if H==j{y=j
goto c
}
J=t*20
o=Fn38022(m,J)
a=m.M
if o==0{y=j
goto c
}
k=j
K=J
u=j
l:g=k+o
v=H+k
af= *_i32(a,uint32(v))
*_i32(a,uint32(g))=af
w=0
*_u8(a,uint32(g+16))=uint8(w)
*_i32(a,uint32(g+12))=w
L=8
ag= *_i32(a,uint32(v+L))
*_i32(a,uint32(g+L))=ag
N=4
O=v+N
ah= *_i32(a,uint32(O))
P=Fn37993(m,ah)
a=m.M
*_i32(a,uint32(g+N))=P
if P==w{goto m
}
aj= *_i32(a,uint32(O))
ak=Fn37997(m,aj)
a=m.M
T=1
U=ak+K+T
V=u+T
if t!=V{k=k+20
K=U
u=V
goto l
}
al= *_i32(a,uint32(I))
*_i32(a,uint32(I))=al+U
y=o
c:z=y
n: *_i32(a,uint32(b)+116)=z
if z==0{goto o
}
an= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(b)+120)=an
return b
h:A=base.B2i32(uint32(l1)<=12)
goto i
j:Y= *_i32(a,uint32(l0)+892)
if Y==0{s=9722635
goto d
}
B= *_i32(a,uint32(l0)+884)
q=Fn37997(m,B)
a=m.M
c=q+1
h=0
if b==h{i=h
goto a
}
if c==0{goto p
}
C= *_i32(a,uint32(b)+152)
if uint32(c)<=uint32(C){goto q
}
if 1024<=uint32(c){goto r
}
n=Fn38022(m,2048)
a=m.M
if n==0{i=h
goto a
}
ac= *_i32(a,uint32(b)+144)
*_i32(a,uint32(b)+144)=n
*_i32(a,uint32(n))=ac
ad= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=ad+2048
*_i32(a,uint32(b)+152)=2044-c
*_i32(a,uint32(b)+148)=q+5
i=4+n
a:d=i
b:if d==0{s=9722635
goto d
}
ae=Fn37985(m,d,B)
a=m.M
s=d
d: *_i32(a,uint32(b+128))=s
goto k
p:d=b+140
goto b
q: *_i32(a,uint32(b)+152)=C-c
D= *_i32(a,uint32(b)+148)
*_i32(a,uint32(b)+148)=D+c
Z= *_i32(a,uint32(b)+144)
d=D+Z
goto b
r:if 4294967287<uint32(c){i=h
goto a
}
E=q+9
f=Fn38022(m,E)
a=m.M
if f==0{i=h
goto a
}
aa= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=aa+E
F=f+8
r= *_i32(a,uint32(b)+144)
if r==0{G=0
*_i32(a,uint32(b)+152)=G
*_i32(a,uint32(b)+144)=f
*_i32(a,uint32(f))=G
d=F
goto b
}
ab= *_i32(a,uint32(r))
*_i32(a,uint32(f))=ab
*_i32(a,uint32(r))=f
d=F
goto b
m:if k!=0{goto s
}
t:Fn38023(m,o)
a=m.M
z=0
goto n
s:x=g-16
Q=u+1
u:ai= *_i32(a,uint32(x))
Fn38023(m,ai)
a=m.M
R=1
S=Q-R
if R<S{x=x-20
Q=S
goto u
}
goto t
o:Fn36628(m,b)
a=m.M
am=m.ExcPending
if am==0{return 0
}
return 0
}
func Fn36626(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,h,i,j,r,k,l,s,n,b,t,o,f,u,p,e int32
var v,w,q,g,d int32
c=0
if l0==c{d=c
goto a
}
if l1==0{goto c
}
if l2==0{goto b
}
h= *_i32(a,uint32(l0)+148)
i=base.I32_rem_s(h,int32(8))
if i==0{goto b
}
j=8-i
*_i32(a,uint32(l0)+148)=j+h
r= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=r-j
b:k= *_i32(a,uint32(l0)+152)
if uint32(l1)<=uint32(k){goto d
}
if 1024<=uint32(l1){goto e
}
e=Fn38022(m,2048)
a=m.M
if e==0{d=c
goto a
}
v= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=e
*_i32(a,uint32(e))=v
w= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+156)=w+2048
if l2!=0{goto f
}
q=2044
g: *_i32(a,uint32(l0)+152)=q-l1
if l2!=0{goto h
}
g=4
i: *_i32(a,uint32(l0)+148)=g+l1
d=g+e
a:return d
c:return l0+140
d: *_i32(a,uint32(l0)+152)=k-l1
l= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(l0)+148)=l+l1
s= *_i32(a,uint32(l0)+144)
return l+s
e:if 4294967287<uint32(l1){d=c
goto a
}
n=l1+8
b=Fn38022(m,n)
a=m.M
if b==0{d=c
goto a
}
t= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l0)+156)=t+n
o=b+8
f= *_i32(a,uint32(l0)+144)
if f==0{p=0
*_i32(a,uint32(l0)+152)=p
*_i32(a,uint32(l0)+144)=b
*_i32(a,uint32(b))=p
return o
}
u= *_i32(a,uint32(f))
*_i32(a,uint32(b))=u
*_i32(a,uint32(f))=b
return o
f:q=2040
goto g
h:g=8
goto i
}
func Fn36706(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,h,e,f,k,l,n,v,o,w,p,b,x,q,y,r int32
var c,z,s,d,t,g,A,B,C,D,u,E,F,i int32
j=0
h= *_i32(a,uint32(l1)+796)
if uint32(l0)<=uint32(h){i=j
goto a
}
e= *_i32(a,uint32(l1)+800)
f=l0-e
k= *_i32(a,uint32(l1)+808)
if e<k{goto d
}
*_i64(a,uint32(l1)+804)=0
e: *_i32(a,uint32(l1)+800)=0
f:if uint32(f)<=uint32(h){i=j
goto a
}
p=h
g:b=p<<1
if 0<b{goto h
}
i:if uint32(b)<uint32(f){goto b
}
if b<=0{goto b
}
x= *_i32(a,uint32(l1)+792)
q=Fn38025(m,x,b)
a=m.M
if q==0{goto b
}
*_i32(a,uint32(l1)+796)=b
*_i32(a,uint32(l1)+792)=q
return 0
a:return i
d:if e<=0{goto f
}
l=k-e
if l!=0{goto j
}
k:v= *_i32(a,uint32(l1)+808)
o= *_i32(a,uint32(l1)+800)
*_i32(a,uint32(l1)+808)=v-o
w= *_i32(a,uint32(l1)+804)
*_i32(a,uint32(l1)+804)=w-o
goto e
j:n= *_i32(a,uint32(l1)+792)
base.MemoryCopy(m,n,e+n,l)
goto k
h:if uint32(b)<uint32(f){p=b
goto g
}
goto i
b:y= *_i32(a,uint32(l1)+796)
r=y
l:c=r- -8192
if 0<c{goto m
}
n:if uint32(c)<uint32(f){goto c
}
if c<=0{goto c
}
z= *_i32(a,uint32(l1)+792)
s=Fn38025(m,z,c)
a=m.M
if s==0{goto c
}
*_i32(a,uint32(l1)+796)=c
*_i32(a,uint32(l1)+792)=s
return 0
m:if uint32(c)<uint32(f){r=c
goto l
}
goto n
c:d=l1+884
t=9743031
g=Fn37997(m,t)
a=m.M
A=Fn36743(m,d,g)
a=m.M
if A!=0{goto o
}
p:i= -1
goto a
o:if g!=0{goto q
}
r:D= *_i32(a,uint32(d)+4)
u=D+g
*_i32(a,uint32(d)+4)=u
E= *_i32(a,uint32(d))
F=0
*_u8(a,uint32(E+u))=uint8(F)
goto p
q:B= *_i32(a,uint32(d))
C= *_i32(a,uint32(d)+4)
base.MemoryCopy(m,B+C,t,g)
goto r
}
func Fn36900(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,f,c,b,k,g,l,h,d,n,i,e,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
j= *_i32(a,uint32(l2))
f= *_i32(a,uint32(l1)+4)
c=8
b=255
k=int32(*_u8(a,uint32(int32(uint32(f)>>(uint(c)%32))&b)+uint32(_consts[202])))
g= *_i32(a,uint32(l1))
l=int32(*_u8(a,uint32(g&b)+uint32(_consts[202])))
h= *_i32(a,uint32(l1)+8)
d=16
n=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(d)%32))&b)+uint32(_consts[202])))
i= *_i32(a,uint32(l1)+12)
e=24
o=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(e)%32)))+uint32(_consts[202])))
*_i32(a,uint32(l0))=j^(k<<(uint(c)%32)|l|n<<(uint(d)%32)|o<<(uint(e)%32))
p= *_i32(a,uint32(l2)+4)
q=int32(*_u8(a,uint32(f&b)+uint32(_consts[202])))
r=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(c)%32))&b)+uint32(_consts[202])))
s=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[202])))
t=int32(*_u8(a,uint32(int32(uint32(g)>>(uint(e)%32)))+uint32(_consts[202])))
*_i32(a,uint32(l0)+4)=p^(q|r<<(uint(c)%32)|s<<(uint(d)%32)|t<<(uint(e)%32))
u= *_i32(a,uint32(l2)+8)
v=int32(*_u8(a,uint32(h&b)+uint32(_consts[202])))
w=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(c)%32))&b)+uint32(_consts[202])))
x=int32(*_u8(a,uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[202])))
y=int32(*_u8(a,uint32(int32(uint32(f)>>(uint(e)%32)))+uint32(_consts[202])))
*_i32(a,uint32(l0)+8)=u^(v|w<<(uint(c)%32)|x<<(uint(d)%32)|y<<(uint(e)%32))
z= *_i32(a,uint32(l2)+12)
A=int32(*_u8(a,uint32(i&b)+uint32(_consts[202])))
B=int32(*_u8(a,uint32(int32(uint32(g)>>(uint(c)%32))&b)+uint32(_consts[202])))
C=int32(*_u8(a,uint32(int32(uint32(f)>>(uint(d)%32))&b)+uint32(_consts[202])))
D=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(e)%32)))+uint32(_consts[202])))
*_i32(a,uint32(l0)+12)=z^(A|B<<(uint(c)%32)|C<<(uint(d)%32)|D<<(uint(e)%32))
return
}
func Fn36901(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,f,c,b,k,g,l,h,d,n,i,e,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D int32
j= *_i32(a,uint32(l2))
f= *_i32(a,uint32(l1)+12)
c=8
b=255
k=int32(*_u8(a,uint32(int32(uint32(f)>>(uint(c)%32))&b)+uint32(_consts[203])))
g= *_i32(a,uint32(l1))
l=int32(*_u8(a,uint32(g&b)+uint32(_consts[203])))
h= *_i32(a,uint32(l1)+8)
d=16
n=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(d)%32))&b)+uint32(_consts[203])))
i= *_i32(a,uint32(l1)+4)
e=24
o=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(e)%32)))+uint32(_consts[203])))
*_i32(a,uint32(l0))=j^(k<<(uint(c)%32)|l|n<<(uint(d)%32)|o<<(uint(e)%32))
p= *_i32(a,uint32(l2)+4)
q=int32(*_u8(a,uint32(i&b)+uint32(_consts[203])))
r=int32(*_u8(a,uint32(int32(uint32(g)>>(uint(c)%32))&b)+uint32(_consts[203])))
s=int32(*_u8(a,uint32(int32(uint32(f)>>(uint(d)%32))&b)+uint32(_consts[203])))
t=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(e)%32)))+uint32(_consts[203])))
*_i32(a,uint32(l0)+4)=p^(q|r<<(uint(c)%32)|s<<(uint(d)%32)|t<<(uint(e)%32))
u= *_i32(a,uint32(l2)+8)
v=int32(*_u8(a,uint32(h&b)+uint32(_consts[203])))
w=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(c)%32))&b)+uint32(_consts[203])))
x=int32(*_u8(a,uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[203])))
y=int32(*_u8(a,uint32(int32(uint32(f)>>(uint(e)%32)))+uint32(_consts[203])))
*_i32(a,uint32(l0)+8)=u^(v|w<<(uint(c)%32)|x<<(uint(d)%32)|y<<(uint(e)%32))
z= *_i32(a,uint32(l2)+12)
A=int32(*_u8(a,uint32(f&b)+uint32(_consts[203])))
B=int32(*_u8(a,uint32(int32(uint32(h)>>(uint(c)%32))&b)+uint32(_consts[203])))
C=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[203])))
D=int32(*_u8(a,uint32(int32(uint32(g)>>(uint(e)%32)))+uint32(_consts[203])))
*_i32(a,uint32(l0)+12)=z^(A|B<<(uint(c)%32)|C<<(uint(d)%32)|D<<(uint(e)%32))
return
}
func Fn37310(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,u,v,w,j,b,x,y,z,k,A,c,B,C,d,l int32
var n,e,o,D,f,p,E,F,q,G,H,I,g,J,K,L int32
var N,O,P int32
var r,s,h,i float64
t=m.G0
u=m.G4
if t-u<65536{goto h
}
v=m.G0
m.G0=v-32
if 2<=uint32(l1){goto i
}
j=1
if l1==j{goto j
}
k:k=Fn37335(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{goto l
}
i=math.Float64frombits(uint64(0x7ff8000000000000))
d:L=Fn16173(m,i)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn16145(m,l0,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:P=m.G0
m.G0=P+32
return
h:base.Wasm_trap_unreachable()
for{}
i:Fn16139(m,l0,12)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
c:J= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[J].(func(*base.Module,int32))(m,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
i=h
goto d
m:H= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[H].(func(*base.Module,int32))(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
g=b
h=r
goto c
e:e= *_i32(a,uint32(d)+4)
if e&3==0{goto n
}
f:f=26754208
g:p= *_i32(a,uint32(d)+8)
E= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[E].(func(*base.Module,int32))(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=4
G= *_i32(a,uint32(f+p&15<<2-q))
s=base.F64_convert_i32_s(G+int32(uint32(p)>>(uint(q)%32))&31)
if n!=0{i=s
goto d
}
g=l
h=s
goto c
o:r=math.Float64frombits(uint64(0x7ff8000000000000))
c=Fn37328(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{g=b
h=r
goto c
}
C= *_i32(a,uint32(c))
if C&-2!=14{goto m
}
d=c
l=b
n=0
goto e
j:b=Fn16150(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(l0)+8)
if y!=0{goto p
}
if b!=0{goto o
}
goto k
p:Fn16139(m,l0,11)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto b
l:d=k
l=0
n=j
goto e
n:o=26754160
D=base.I32_rem_s(e,int32(25))
if D!=0{f=o
goto g
}
if e&12==0{f=o
goto g
}
goto f
goto f
}
func Fn37386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aq,l,I,J,h,j,ar,as,r,K,L,N,at,e,O,au int32
var s,t,P,Q,f,R,av,n,b,aw,ax,ay,az,S,T,aA int32
var u,v,U,aB,aC,aD,V,aE,aF,W,X,w,i,x,Y,Z int32
var aa,ab,ac,d,ad,o,ae,aG,aH,aI,c,af,ag,ah,aJ,aK int32
var aL,aM,ai,aj,y,aN,ak,aO,z,A,al,am,an,ao,p,q int32
var g,aP,aQ,B,aR,aS,k int32
var C,aT,D,aU,E,ap,aV,aW,aX,F,G,H,aY int64
aq=m.G0
l=aq-16
m.G0=l
I= *_i32(a,uint32(l0)+52)
J=l+14
if I!=0{goto p
}
q:L=0
Fn37398(m,0,9,L)
a=m.M
e=L
f:if e==0{goto r
}
O=int32(*_u16(a,uint32(l)+14))
if uint32(O)<5{goto s
}
au=int32(*_u8(a,uint32(e)))
if au!=1{goto t
}
C=base.I64_extend_i32_u(O)&65535
s=0
if 4294967295<uint64(C){n=s
goto c
}
if e==0{goto u
}
Q=Fn38022(m,24)
a=m.M
if Q==0{n=s
goto c
}
f=Q
R=e
v: *_i64(a,uint32(f)+16)=0
*_i64(a,uint32(f)+8)=C
*_i32(a,uint32(f)+4)=R
av=1
*_u8(a,uint32(f))=uint8(av)
*_u8(a,uint32(f)+1)=uint8(base.B2i32(e==0))
n=f
c:b=n
w:if b==0{goto x
}
aw=int32(*_u8(a,uint32(b)))
if aw!=1{goto g
}
aT= *_i64(a,uint32(b)+16)
D=aT+1
if D==0{goto g
}
aU= *_i64(a,uint32(b)+8)
if uint64(D)<=uint64(aU){goto y
}
g:ax=0
*_u8(a,uint32(b))=uint8(ax)
h:az=int32(*_u8(a,uint32(b)))
if az!=1{goto i
}
E= *_i64(a,uint32(b)+16)
if 18446744073709551611<uint64(E){goto i
}
ap=E+4
aV= *_i64(a,uint32(b)+8)
if uint64(ap)<=uint64(aV){goto z
}
i:S=0
*_u8(a,uint32(b))=uint8(S)
u=S
j:v=0
U=Fn14991(m,v,v,v)
a=m.M
if l2!=0{goto A
}
V=U
B:if u!=V{goto C
}
aE=int32(*_u8(a,uint32(b)))
if aE==1{goto D
}
F=0
E:aF=int32(*_u8(a,uint32(b)))
if aF!=1{goto k
}
G= *_i64(a,uint32(b)+16)
H=G+F&65535
if uint64(H)<uint64(G){goto k
}
aY= *_i64(a,uint32(b)+8)
if uint64(H)<=uint64(aY){goto F
}
k:W=0
*_u8(a,uint32(b))=uint8(W)
w=W
l:i=base.I32_wrap_i64(F)&65535
x=0
if i!=0{goto G
}
H:c=0
a:if c==0{goto I
}
if l3==0{q=c
g=l2
goto d
}
af=0
if c!=0{goto J
}
ag=af
K:if ag==0{goto L
}
ah=int32(*_u16(a,uint32(l2)+4))
aJ=int32(*_u16(a,uint32(c)+4))
if ah==aJ{goto M
}
ai=af
N:aj=ai
O:if aj!=0{q=c
g=l2
goto d
}
y=1
aN= *_i32(a,uint32(c)+8)
if aN==y{p=y
goto e
}
ak=int32(*_u16(a,uint32(c)+4))
if ak==0{p=y
goto e
}
aO= *_i32(a,uint32(c))
z=aO
A=ak-1
P:al=int32(*_i8(a,uint32(z)))
am=0
an=base.B2i32(am<=al)
if al<am{p=an
goto e
}
ao=1
if A!=0{z=z+ao
A=A-ao
goto P
}
p=an
e:if p==0{q=c
g=l2
goto d
}
q=0
g=c
d:if g!=0{goto Q
}
R:B=q
m:if b!=0{goto S
}
T:k=B
b:m.G0=l+16
return k
U:N=int32(*_u16(a,uint32(h)+10))
if J!=0{goto V
}
W:if N&65535==0{goto X
}
at= *_i32(a,uint32(h)+12)
e=at
goto f
p:h=I
j=0
Y:ar=int32(*_u16(a,uint32(h)+8))
if ar!=l1{r=j
goto n
}
as= *_i32(a,uint32(h)+4)
if 768&as==0{r=j
goto n
}
if 0<=j{goto U
}
r=j+1
n:K= *_i32(a,uint32(h))
if K!=0{h=K
j=r
goto Y
}
goto q
V: *_u16(a,uint32(J))=uint16(N)
goto W
X:e=26754530
goto f
r:k=l2
goto b
s:k=l2
goto b
t:k=l2
goto b
u:t=Fn38022(m,base.I32_wrap_i64(C))
a=m.M
if t==0{n=s
goto c
}
P=Fn38022(m,24)
a=m.M
if P!=0{f=P
R=t
goto v
}
Fn38023(m,t)
a=m.M
b=0
goto w
x:k=l2
goto b
y:ay= *_i32(a,uint32(b)+4)
if ay==0{goto h
}
*_i64(a,uint32(b)+16)=D
goto h
z:T= *_i32(a,uint32(b)+4)
if T!=0{*_i64(a,uint32(b)+16)=ap
aA= *_i32(a,uint32(T+base.I32_wrap_i64(E)))
u=aA
goto j
}
u=0
goto j
A:aB= *_i32(a,uint32(l2))
aC=int32(*_u16(a,uint32(l2)+4))
aD=Fn14991(m,U,aB,aC)
a=m.M
V=aD
goto B
C:B=l2
goto m
D:aW= *_i64(a,uint32(b)+8)
aX= *_i64(a,uint32(b)+16)
F=aW-aX
goto E
F:X= *_i32(a,uint32(b)+4)
if X!=0{*_i64(a,uint32(b)+16)=H
w=X+base.I32_wrap_i64(G)
goto l
}
w=0
goto l
G:Y=1
switch int32(0){case 0:goto Z
case 1:goto aa
case 2:goto ab
default:ab=Y
ac=Y
}
ac:d=Fn38022(m,20)
a=m.M
if d==0{goto ad
}
o=Fn38022(m,i+1)
a=m.M
*_i32(a,uint32(d))=o
if o==0{goto ae
}
if i!=0{goto af
}
ag:ae=0
*_i32(a,uint32(d)+16)=ae
*_i64(a,uint32(d)+8)=0
*_u16(a,uint32(d)+4)=uint16(i)
*_u8(a,uint32(i+o))=uint8(ae)
if ab!=0{goto ah
}
aG=Fn37525(m,d,ac)
a=m.M
if aG!=5{goto ai
}
aH= *_i32(a,uint32(d))
Fn38023(m,aH)
a=m.M
aI= *_i32(a,uint32(d)+12)
Fn38023(m,aI)
a=m.M
Fn38023(m,d)
a=m.M
Fn37398(m,x,18,0)
a=m.M
goto H
o:ab=0
ac=aa
goto ac
Z:aa=2
goto o
ab:Z=0
Fn37398(m,x,18,Z)
a=m.M
c=Z
goto a
aa:aa=4
goto o
ad:ad=0
Fn37398(m,x,14,ad)
a=m.M
c=ad
goto a
ae:Fn38023(m,d)
a=m.M
c=0
goto a
af:base.MemoryCopy(m,o,w,i)
goto ag
ah:c=d
goto a
ai:c=d
goto a
I:B=l2
goto m
J:ag=l2
goto K
L:aj=base.B2i32(l2==c)
goto O
M:aK= *_i32(a,uint32(l2))
aL= *_i32(a,uint32(c))
aM=Fn37983(m,aK,aL,ah)
a=m.M
ai=base.B2i32(aM==0)
goto N
Q:aP= *_i32(a,uint32(g))
Fn38023(m,aP)
a=m.M
aQ= *_i32(a,uint32(g)+12)
Fn38023(m,aQ)
a=m.M
Fn38023(m,g)
a=m.M
goto R
S:aR=int32(*_u8(a,uint32(b)+1))
if aR==1{goto aj
}
ak:Fn38023(m,b)
a=m.M
goto T
aj:aS= *_i32(a,uint32(b)+4)
Fn38023(m,aS)
a=m.M
goto ak
}
func Fn37522(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var aO,Q,aP,aQ,aR,R,aS,aT,aU,aV,S,aW int64
var p,aX,T,q,U,aY,aZ,V,W,a0,r,h,X,a1,a2,i int32
var Y,a3,f,s,Z,aa,a4,a5,t,g,a6,a7,b,u,ab,ac int32
var ad,ae,v,af,ag,ah,w,a8,a9,ba,ai,aj,d,x,y,z int32
var bb,bc,bd,ak,A,l,B,C,al,am,D,an,j,ao,be,bf int32
var ap,bg,aq,ar,as,E,c,n,at,au,av,F,aw,ax,ay,G int32
var bh,bi,bj,az,aA,e,H,I,J,bk,bl,bm,aB,K,o,L int32
var N,aC,aD,O,aE,k,aF,bn,bo,aG,bp,aH,aI,aJ,aK,bq int32
var P,aL,br,aM,bs,aN int32
aO= *_i64(a,uint32(l0)+48)
if uint64(aO)<=uint64(l1){goto r
}
aX= *_i32(a,uint32(l0)+64)
T=base.I32_wrap_i64(l1)
q=aX+T<<4
U= *_i32(a,uint32(q)+4)
if U!=0{goto s
}
if l2!=0{goto a
}
t:aZ=int32(*_u8(a,uint32(q)+12))
if aZ!=1{goto a
}
V=0
u:W=0
a0= *_i32(a,uint32(q))
if a0==W{f=W
goto c
}
r=8
h=l0+r
X=Fn37387(m,l0,l1,r,h)
a=m.M
if X==0{goto v
}
a1= *_i32(a,uint32(X)+48)
a2=Fn37517(m,a1,0,r,h)
a=m.M
i=a2
w:if i==0{aN= -1
goto g
}
Y=0
Q=Fn37440(m,l0,i,Y,Y)
a=m.M
a3=m.ExcPending
if a3!=0{goto h
}
if Q<0{f=i
goto c
}
if l1==Q{f=i
goto c
}
if h!=0{goto x
}
y:return-1
r:p=l0+8
if p!=0{goto z
}
A:return-1
z: *_i32(a,uint32(p)+4)=0
*_i32(a,uint32(p))=18
goto A
g:return aN
a:aK=T<<4
bq= *_i32(a,uint32(l0)+64)
P= *_i32(a,uint32(aK+bq)+4)
if P!=0{goto B
}
C:aL=0
br= *_i32(a,uint32(l0)+64)
aM=br+aK
*_i32(a,uint32(aM)+4)=aL
Fn37524(m,aM)
a=m.M
bs=m.ExcPending
if bs!=0{goto h
}
aN=aL
goto g
s:if l2!=0{goto a
}
aY=int32(*_u8(a,uint32(U)))
if aY&2==0{goto t
}
V=1
goto u
c:if V==0{g=0
goto i
}
s=0
Z=l0+8
aa=Fn37387(m,l0,l1,s,Z)
a=m.M
if aa==s{goto D
}
a4= *_i32(a,uint32(aa)+48)
a5=Fn37517(m,a4,0,s,Z)
a=m.M
t=a5
E:if t!=0{g=t
goto i
}
return-1
v:i=0
goto w
h:return 0
x: *_i32(a,uint32(h)+4)=0
*_i32(a,uint32(h))=10
goto y
i:if f==0{goto j
}
a6= *_i32(a,uint32(l0)+92)
a7=Fn37432(m,a6,f,l1,0,l0+8)
a=m.M
if a7!=0{goto j
}
return-1
D:t=0
goto E
j:if g==0{goto a
}
b= *_i32(a,uint32(l0)+92)
u=l0+8
if g!=0{goto F
}
ab=0
G:if ab==0{goto H
}
aP= *_i64(a,uint32(b)+8)
if aP==0{goto d
}
ad=int32(*_u8(a,uint32(g)))
if ad==0{goto I
}
ae=ad
v=g+1
af=5381
J:ag=af*33+ae&255
ah=int32(*_u8(a,uint32(v)))
if ah!=0{ae=ah
v=v+1
af=ag
goto J
}
w=ag
K:a8= *_i32(a,uint32(b)+16)
a9= *_i32(a,uint32(b))
ba=base.I32_rem_u_s(w,a9)
ai=a8+ba<<2
aj= *_i32(a,uint32(ai))
if aj==0{goto d
}
x=aj
z=0
d=x
y=z
L:bb= *_i32(a,uint32(d)+28)
if bb!=w{goto k
}
bc= *_i32(a,uint32(d))
bd=Fn37990(m,g,bc)
a=m.M
if bd!=0{goto k
}
aQ= *_i64(a,uint32(d)+8)
if aQ== -1{goto M
}
*_i64(a,uint32(d)+16)= -1
e:E=1
l:if E!=0{goto a
}
c= *_i32(a,uint32(l0)+92)
n=0
if f!=0{goto N
}
at=n
O:if at==0{goto P
}
aT= *_i64(a,uint32(c)+8)
if aT==0{goto f
}
au=int32(*_u8(a,uint32(f)))
if au==0{goto Q
}
av=au
F=f+1
aw=5381
R:ax=aw*33+av&255
ay=int32(*_u8(a,uint32(F)))
if ay!=0{av=ay
F=F+1
aw=ax
goto R
}
G=ax
S:bh= *_i32(a,uint32(c)+16)
bi= *_i32(a,uint32(c))
bj=base.I32_rem_u_s(G,bi)
az=bh+bj<<2
aA= *_i32(a,uint32(az))
if aA==0{goto f
}
H=aA
J=0
e=H
I=J
T:bk= *_i32(a,uint32(e)+28)
if bk!=G{goto m
}
bl= *_i32(a,uint32(e))
bm=Fn37990(m,f,bl)
a=m.M
if bm!=0{goto m
}
aU= *_i64(a,uint32(e)+8)
if aU== -1{goto U
}
*_i64(a,uint32(e)+16)= -1
b:return-1
F:ab=b
goto G
H:ac=0
Fn37398(m,u,18,ac)
a=m.M
E=ac
goto l
n:E=0
goto l
d:Fn37398(m,u,9,0)
a=m.M
goto n
I:w=5381
goto K
k:as= *_i32(a,uint32(d)+24)
if as!=0{x=as
z=d
d=x
y=z
goto L
}
goto d
M:ak= *_i32(a,uint32(d)+24)
if y!=0{goto V
}
*_i32(a,uint32(ai))=ak
W:Fn38023(m,d)
a=m.M
aR= *_i64(a,uint32(b)+8)
R=aR-1
*_i64(a,uint32(b)+8)=R
A= *_i32(a,uint32(b))
if uint32(A)<257{goto e
}
if base.F64_ge(base.F64_convert_i64_u(R),base.F64_mul(base.F64_convert_i32_u(A),float64(0.01)))!=0{goto e
}
l=int32(uint32(A)>>1)
B= *_i32(a,uint32(b))
if l!=B{goto X
}
Y:ar=1
Z:if ar!=0{goto e
}
goto n
V: *_i32(a,uint32(y)+24)=ak
goto W
X:C=Fn38024(m,l,4)
a=m.M
if C==0{goto aa
}
am= *_i32(a,uint32(b)+16)
aS= *_i64(a,uint32(b)+8)
if aS==0{goto o
}
if B==0{goto o
}
D=0
ab:an= *_i32(a,uint32(am+D<<2))
if an!=0{goto ac
}
ad:aq=D+1
if aq!=B{D=aq
goto ab
}
o:Fn38023(m,am)
a=m.M
*_i32(a,uint32(b))=l
*_i32(a,uint32(b)+16)=C
goto Y
aa:al=0
Fn37398(m,u,14,al)
a=m.M
ar=al
goto Z
ac:j=an
ae:ao= *_i32(a,uint32(j)+24)
be= *_i32(a,uint32(j)+28)
bf=base.I32_rem_u_s(be,l)
ap=C+bf<<2
bg= *_i32(a,uint32(ap))
*_i32(a,uint32(j)+24)=bg
*_i32(a,uint32(ap))=j
if ao!=0{j=ao
goto ae
}
goto ad
N:at=c
goto O
P:Fn37398(m,n,18,0)
a=m.M
goto b
p:goto b
f:Fn37398(m,n,9,0)
a=m.M
goto p
Q:G=5381
goto S
m:aJ= *_i32(a,uint32(e)+24)
if aJ!=0{H=aJ
J=e
e=H
I=J
goto T
}
goto f
U:aB= *_i32(a,uint32(e)+24)
if I!=0{goto af
}
*_i32(a,uint32(az))=aB
ag:Fn38023(m,e)
a=m.M
aV= *_i64(a,uint32(c)+8)
S=aV-1
*_i64(a,uint32(c)+8)=S
K= *_i32(a,uint32(c))
if uint32(K)<257{goto b
}
if base.F64_ge(base.F64_convert_i64_u(S),base.F64_mul(base.F64_convert_i32_u(K),float64(0.01)))!=0{goto b
}
o=int32(uint32(K)>>1)
L= *_i32(a,uint32(c))
if o!=L{goto ah
}
ai:aI=1
aj:if aI!=0{goto b
}
goto p
af: *_i32(a,uint32(I)+24)=aB
goto ag
ah:N=Fn38024(m,o,4)
a=m.M
if N==0{goto ak
}
aD= *_i32(a,uint32(c)+16)
aW= *_i64(a,uint32(c)+8)
if aW==0{goto q
}
if L==0{goto q
}
O=0
al:aE= *_i32(a,uint32(aD+O<<2))
if aE!=0{goto am
}
an:aH=O+1
if aH!=L{O=aH
goto al
}
q:Fn38023(m,aD)
a=m.M
*_i32(a,uint32(c))=o
*_i32(a,uint32(c)+16)=N
goto ai
ak:aC=0
Fn37398(m,n,14,aC)
a=m.M
aI=aC
goto aj
am:k=aE
ao:aF= *_i32(a,uint32(k)+24)
bn= *_i32(a,uint32(k)+28)
bo=base.I32_rem_u_s(bn,o)
aG=N+bo<<2
bp= *_i32(a,uint32(aG))
*_i32(a,uint32(k)+24)=bp
*_i32(a,uint32(aG))=k
if aF!=0{k=aF
goto ao
}
goto an
B:Fn37382(m,P)
a=m.M
Fn38023(m,P)
a=m.M
goto C
}
func Fn37926(m*base.Module,l0 int32)int32{a:=m.M
var ao,ap,aq,ar,as,at,au,t,av,aw,ax,ay,u,G,d,v int32
var az,aA,aB,aC,w,b,x,H,I,n,J,K,g,L,y,N int32
var e,aD,h,O,aE,aF,aG,aH,P,aI,aJ,aK,o,Q,p,R int32
var aL,aM,aN,aO,z,S,k,T,U,V,aP,aQ,aR,aS,A,c int32
var B,W,X,q,Y,Z,i,aa,C,ab,f,aT,j,ac,aU,aV int32
var aW,aX,ad,aY,aZ,a0,r,ae,s,D,a1,a2,a3,af,a4,a5 int32
var a6,a7,ag,ah,ai,a8,a9,E,aj,ak,l,al,F,am,ba int32
var bb,an int64
_,_,_,_=aJ,aZ,a5,bb
ao=m.G0
ap=m.G4
if ao-ap<65536{goto i
}
aq=m.G0
m.G0=aq-32
if l0==0{goto j
}
aP= *_i32(a,uint32(l0)+68)
if aP<0{goto k
}
aQ= *_i32(a,uint32(l0)+68)
aR=28255056
aS= *(*int32)(unsafe.Add(a,_consts[204]))
if aS!=aR{goto l
}
m:A= *(*int32)(unsafe.Add(a,_consts[205]))
if aQ&-1073741825==A{s=0
goto d
}
c=l0+68
B= *_i32(a,uint32(c))
if B!=0{goto n
}
W=A
o: *_i32(a,uint32(c))=W
X=1
if B==0{s=X
goto d
}
q= *_i32(a,uint32(c))
Y=A|1073741824
if q!=0{goto p
}
Z=Y
q: *_i32(a,uint32(c))=Z
if q==0{s=X
goto d
}
i=q
r:if i&1073741824==0{goto s
}
f=i
t:aT=m.G0
j=aT-16
m.G0=j
ac= -100
u:aU= *_i32(a,uint32(c))
if aU!=f{goto a
}
*_i32(a,uint32(j)+12)=0
aV= *_i32(a,uint32(c))
if aV!=f{goto a
}
*_i32(a,uint32(j)+12)=0
aW= *_i32(a,uint32(c))
if aW!=f{goto a
}
*_i32(a,uint32(j)+12)=0
aX= *_i32(a,uint32(c))
if aX!=f{goto a
}
*_i32(a,uint32(j)+12)=0
ad=ac+4
if ad!=0{ac=ad
goto u
}
aY= *_i32(a,uint32(c))
if aY!=f{goto a
}
v:aZ=Fn38010(m,c,f,0)
a=m.M
a0= *_i32(a,uint32(c))
if a0==f{goto v
}
a:m.G0=j+16
w:r= *_i32(a,uint32(c))
if r!=0{goto x
}
ae=Y
y: *_i32(a,uint32(c))=ae
if r!=0{i=r
goto r
}
s=1
d:D=s
z:a1=base.B2i32(D==0)
a2= *_i32(a,uint32(l0)+20)
a3= *_i32(a,uint32(l0)+24)
if a2==a3{goto f
}
af=0
a4= *_i32(a,uint32(l0)+32)
a5=m.T0[a4].(func(*base.Module,int32,int32,int32)int32)(m,l0,af,af)
a=m.M
a6=m.ExcPending
if a6!=0{goto c
}
a7= *_i32(a,uint32(l0)+20)
if a7!=0{goto f
}
ag= -1
if a1==0{aj=ag
goto g
}
F=ag
h:am=F
A:ba=m.G0
m.G0=ba+32
return am
i:base.Wasm_trap_unreachable()
for{}
j:ar= *(*int32)(unsafe.Add(a,_consts[206]))
if ar!=0{goto B
}
t=0
C:av= *(*int32)(unsafe.Add(a,_consts[207]))
if av!=0{goto D
}
u=t
E:G= *(*int32)(unsafe.Add(a,_consts[208]))
if G!=0{goto F
}
V=u
G:am=V
goto A
B:as= *(*int32)(unsafe.Add(a,_consts[206]))
at=Fn37926(m,as)
a=m.M
au=m.ExcPending
if au==0{t=at
goto C
}
c:return 0
D:aw= *(*int32)(unsafe.Add(a,_consts[207]))
ax=Fn37926(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
u=ax|t
goto E
F:d=G
v=u
H:az= *_i32(a,uint32(d)+68)
if az<0{goto I
}
aA= *_i32(a,uint32(d)+68)
aB=28255056
aC= *(*int32)(unsafe.Add(a,_consts[204]))
if aC!=aB{goto J
}
K:w= *(*int32)(unsafe.Add(a,_consts[205]))
if aA&-1073741825==w{p=0
goto e
}
b=d+68
x= *_i32(a,uint32(b))
if x!=0{goto L
}
H=w
M: *_i32(a,uint32(b))=H
I=1
if x==0{p=I
goto e
}
n= *_i32(a,uint32(b))
J=w|1073741824
if n!=0{goto N
}
K=J
O: *_i32(a,uint32(b))=K
if n==0{p=I
goto e
}
g=n
P:if g&1073741824==0{goto Q
}
e=g
R:aD=m.G0
h=aD-16
m.G0=h
O= -100
S:aE= *_i32(a,uint32(b))
if aE!=e{goto b
}
*_i32(a,uint32(h)+12)=0
aF= *_i32(a,uint32(b))
if aF!=e{goto b
}
*_i32(a,uint32(h)+12)=0
aG= *_i32(a,uint32(b))
if aG!=e{goto b
}
*_i32(a,uint32(h)+12)=0
aH= *_i32(a,uint32(b))
if aH!=e{goto b
}
*_i32(a,uint32(h)+12)=0
P=O+4
if P!=0{O=P
goto S
}
aI= *_i32(a,uint32(b))
if aI!=e{goto b
}
T:aJ=Fn38010(m,b,e,0)
a=m.M
aK= *_i32(a,uint32(b))
if aK==e{goto T
}
b:m.G0=h+16
U:o= *_i32(a,uint32(b))
if o!=0{goto V
}
Q=J
W: *_i32(a,uint32(b))=Q
if o!=0{g=o
goto P
}
p=1
e:R=p
X:aL= *_i32(a,uint32(d)+20)
aM= *_i32(a,uint32(d)+24)
if aL!=aM{goto Y
}
z=v
Z:if base.B2i32(R==0)==0{goto aa
}
ab:U= *_i32(a,uint32(d)+52)
if U!=0{d=U
v=z
goto H
}
V=z
goto G
I:R=0
goto X
J:Fn37797(m)
a=m.M
goto K
L:H=x
goto M
N:K=n
goto O
Q:L=g|1073741824
y= *_i32(a,uint32(b))
if g==y{goto ac
}
N=y
ad: *_i32(a,uint32(b))=N
if g!=y{goto U
}
e=L
goto R
ac:N=L
goto ad
V:Q=o
goto W
Y:aN=Fn37926(m,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
z=aN|v
goto Z
aa:S=d+68
ae:k= *_i32(a,uint32(S))
if k!=k{goto af
}
T=0
ag: *_i32(a,uint32(S))=T
if k!=k{goto ae
}
goto ab
af:T=k
goto ag
k:D=0
goto z
l:Fn37797(m)
a=m.M
goto m
n:W=B
goto o
p:Z=q
goto q
s:aa=i|1073741824
C= *_i32(a,uint32(c))
if i==C{goto ah
}
ab=C
ai: *_i32(a,uint32(c))=ab
if i!=C{goto w
}
f=aa
goto t
ah:ab=aa
goto ai
x:ae=r
goto y
g:ak=l0+68
aj:l= *_i32(a,uint32(ak))
if l!=l{goto ak
}
al=0
al: *_i32(a,uint32(ak))=al
if l!=l{goto aj
}
F=aj
goto h
f:ah= *_i32(a,uint32(l0)+4)
ai= *_i32(a,uint32(l0)+8)
if ah!=ai{goto am
}
an:E=0
*_i32(a,uint32(l0)+24)=E
an=0
*_i64(a,uint32(l0)+16)=an
*_i64(a,uint32(l0)+4)=an
if D==0{F=E
goto h
}
aj=E
goto g
am:a8= *_i32(a,uint32(l0)+36)
bb=m.T0[a8].(func(*base.Module,int32,int64,int32)int64)(m,l0,base.I64_extend_i32_s(ah-ai),1)
a=m.M
a9=m.ExcPending
if a9!=0{goto c
}
goto an
ak:al=l
goto al
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
