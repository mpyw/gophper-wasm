//go:build !arm64 && !amd64

package p161
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p160"
"unsafe"
)
func Fn1405(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,ae,f,b,af,ag,ah,ai,r,G,aj,ak,al,n,H,am int32
var an,ao,s,I,J,K,ap,aq,ar,o,as,L,N,O,at,au int32
var c,av,P,aw,t,j,ax,d,ay,Q,az,aA,R,u,aB,aC int32
var S,aD,aE,aF,aG,aH,v,aI,g,k,aJ,T,aK,U,V,aL int32
var w,aM,aN,aO,x,y,p,aP,h,aQ,z,W,X,aR,aS,aT int32
var e,aU,aV,aW,aX,aY,aZ,a0,Y,a1,q,Z,A,a2,a3,B int32
var C,D,a4,a5,E,a6,a7,a8,a9,ba,i,F,aa,l,bb,ab int32
var bc,bd,ac,be,bf int32
_,_,_,_=aF,aM,aY,a9
ad=m.G0
ae=m.G4
if ad-ae<65536{goto i
}
f=m.G0
b=f+ -64
m.G0=b
af= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+60)=0
ag= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+36)=ag
*_i32(a,uint32(b)+32)=f+ -4
ah=Fn11538(m,af,9602952,f+-32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{goto b
}
r= *_i32(a,uint32(l0)+16)
G= *_i32(a,uint32(r-16))
if G==0{goto j
}
n= *_i32(a,uint32(G))
H=r-12
am= *_i32(a,uint32(H))
an=Fn1725(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=int32(*_u8(a,uint32(an)+4))
I= *_i32(a,uint32(b)+60)
if I!=0{goto k
}
x=0
*_i32(a,uint32(b)+56)=x
*_i32(a,uint32(b)+52)=x
y=f+ -8
p=f+ -12
aP=m.G0
h=aP-16
m.G0=h
*_i32(a,uint32(h)+12)=x
Fn15344(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if y==0{goto c
}
if p==0{goto c
}
z=0
*_i32(a,uint32(p))=z
*_i32(a,uint32(y))=z
if n==z{goto c
}
W= *_i32(a,uint32(n)+60)
if W!=0{goto l
}
X=9259183
m:aR=Fn15123(m,X,1,h+12)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto c
}
aT= *_i32(a,uint32(h)+12)
e=Fn15549(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if e==0{goto n
}
Fn15660(m,e,n,0,s)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=Fn15551(m,e)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(e)+28)
if a0==0{goto o
}
p:a9=Fn15550(m,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c:m.G0=h+16
i= *_i32(a,uint32(b)+52)
F= *_i32(a,uint32(b)+56)
if F!=0{goto q
}
aa=0
r:if aa==0{goto s
}
l=Fn11462(m,(i+28)&-8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l)+16)=i
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
ab=l+20
if i!=0{goto t
}
u: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
bc=0
*_u8(a,uint32(i+ab))=uint8(bc)
bd= *_i32(a,uint32(b)+56)
ac=bd
v:be= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[be].(func(*base.Module,int32))(m,ac)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b:m.G0=b- -64
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:aj= *_i32(a,uint32(r)+16)
ak= *_i32(a,uint32(aj)+4)
*_i32(a,uint32(b))=ak
Fn13876(m,0,9202913,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
k:J= *_i32(a,uint32(I))
K= *_i32(a,uint32(J-16))
if K==0{goto w
}
o= *_i32(a,uint32(K))
as= *_i32(a,uint32(o)+32)
if n!=as{goto x
}
c=Fn15087(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if c==0{goto y
}
t=0
if c==t{d=t
goto e
}
j=Fn15549(m,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if j==0{d=t
goto e
}
*_i32(a,uint32(j)+8)=0
*_i32(a,uint32(j)+4)=10379
*_i32(a,uint32(j))=c
d=j
e:if d==0{goto z
}
aA= *_i32(a,uint32(o)+4)
if aA==11{goto A
}
Fn15662(m,d,o,s)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d:aE= *_i32(a,uint32(d)+28)
if aE==0{goto B
}
U=2
V=0
Fn10898(m,V,U,8968937,V)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
w=U
f: *_i32(a,uint32(l1)+8)=w
aM=Fn15550(m,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn15092(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
w:ap= *_i32(a,uint32(J)+16)
aq= *_i32(a,uint32(ap)+4)
*_i32(a,uint32(b)+16)=aq
Fn13876(m,0,9202913,f+-48)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
x:L= *_i32(a,uint32(H))
if L!=0{goto C
}
D:O=10401464
E:at=int32(*_u8(a,uint32(O)+9))
Fn1428(m,4,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
C:N= *_i32(a,uint32(L)+4)
if N!=0{O=N
goto E
}
goto D
y:P=0
Fn10898(m,P,2,8670658,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
z:Fn15092(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Q=0
Fn10898(m,Q,2,8669889,Q)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
A:R= *_i32(a,uint32(o)+12)
if R==0{goto d
}
u=R
F:Fn15662(m,d,u,s)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(d)+28)
if aC!=0{goto d
}
S= *_i32(a,uint32(u)+24)
if S!=0{u=S
goto F
}
goto d
B:aF=Fn15551(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if c==0{goto G
}
aH= *_i32(a,uint32(c))
v=aH
H:if v==0{goto I
}
if c==0{goto J
}
aI= *_i32(a,uint32(c)+4)
g=aI
K:k=Fn11462(m,(g+28)&-8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(k)+16)=g
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
T=k+20
if g!=0{goto L
}
M: *_i32(a,uint32(l1))=k
aK=0
*_u8(a,uint32(g+T))=uint8(aK)
w=262
goto f
G:v=0
goto H
I:w=2
goto f
J:g=0
goto K
L:base.MemoryCopy(m,T,v,g)
goto M
l:X=W
goto m
n:aV= *_i32(a,uint32(h)+12)
Fn15129(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto c
o:Y= *_i32(a,uint32(e)+20)
if Y!=0{goto N
}
a1= *_i32(a,uint32(e)+16)
q=a1
Z=e+16
O:A=0
if q==A{B=A
goto g
}
a2=int32(*_u8(a,uint32(q)+20))
if a2&3!=0{B=A
goto g
}
a3= *_i32(a,uint32(q)+8)
B=a3
g: *_i32(a,uint32(p))=B
C= *_i32(a,uint32(Z))
D=0
if C==D{E=D
goto h
}
a4=int32(*_u8(a,uint32(C)+20))
if a4&3!=0{E=D
goto h
}
a5= *_i32(a,uint32(C))
E=a5
h:a6= *_i32(a,uint32(p))
a7=Fn15577(m,E,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(y))=a7
goto p
N:q=Y
Z=e+20
goto O
q:aa=i
goto r
s: *_i32(a,uint32(l1)+8)=2
ac=F
goto v
t:base.MemoryCopy(m,ab,F,i)
goto u
}
func Fn2522(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aE,b,J,aF,q,aG,r,d,aH,aI,s,aJ,K,aK,z,A int32
var L,N,O,t,P,u,Q,aL,B,aM,aN,aO,j,aP,aQ,C int32
var aR,R,aS,aT,D,S,T,U,aU,aV,V,W,X,aW,aX,Y int32
var aY,Z,aZ,a0,a1,E,c,a2,a3,a4,a5,aa,e,ab,f,a6 int32
var v,k,ac,a7,a8,ad,a9,ae,ba,af,ag,w,bb,ah,F,h int32
var bc,bd,l,ai,be,bf,aj,bg,ak,bh,al,am,x,bi,an,G int32
var i,ao,bj,bk,bl,n,ap,o,aq,bm,bn,bo,ar,bp,as,bq int32
var br,at,bs,bt,p,au,av,bu,bv,bw,aw,bx,ax,by,bz int32
var bA,ay,H,az,bB,bC,bD,I,aA,g,bE,bF,bG,bH,aB,y int64
var bI,bJ,bK,bL,aC,aD int64
aE=m.G0
b=aE-32
m.G0=b
J= *_i32(a,uint32(l0)+28)
if uint32(J-5)<=4294967293{goto q
}
r=l0+48
d= *(*int32)(unsafe.Add(a,_consts[2]))
aH=int32(*_u8(a,uint32(l0)+56))
if aH==8{goto r
}
B=d
s:if B==0{goto t
}
aN= *_i32(a,uint32(B)+4)
Fn11503(m,3,1,aN+20,0,r)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
b:m.G0=b+32
return
q:Fn11502(m,3,4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
q=0
Fn11503(m,1,q,q,q,q)
a=m.M
aG=m.ExcPending
if aG==0{goto b
}
a:return
d:j=l0- -64
aP=int32(*_u8(a,uint32(l0)+72))
if aP!=7{goto u
}
C=l0+80
aR=int32(*_u8(a,uint32(l0)+88))
if aR==4{goto v
}
R=3
aS=Fn11526(m,C,b+24,R)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto h
}
V=C
W=R
X=0
w:Fn11503(m,9,W,0,X,V)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
r:if d==0{goto d
}
aI= *_i32(a,uint32(r))
s= *_i32(a,uint32(aI)+16)
if s==d{goto d
}
aJ=int32(*_u8(a,uint32(d)+16))
if aJ&1!=0{goto x
}
O=s
y:t= *_i32(a,uint32(O)+8)
P=base.B2i32(t==d)
if t==d{u=P
goto e
}
if t!=0{O=t
goto y
}
u=P
e:Q=u
z:if Q!=0{goto d
}
aL= *(*int32)(unsafe.Add(a,_consts[2]))
B=aL
goto s
x:K= *_i32(a,uint32(s)+312)
if K==0{goto A
}
aK= *_i32(a,uint32(s)+328)
z=aK
A=K-1
B:L= *_i32(a,uint32(z))
N=base.B2i32(L==d)
if L==d{u=N
goto e
}
if A!=0{z=z+4
A=A-1
goto B
}
u=N
goto e
A:Q=0
goto z
t:Fn11503(m,9,1,0,18,r)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
u:Fn11503(m,9,2,0,6,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
i:c=base.I32_wrap_i64(I)
if c<=2{goto C
}
if E<c<<1{goto D
}
a5= *_i32(a,uint32(r))
aa=8
e= *_i32(a,uint32(a5-aa))
ab=base.I32_wrap_i64(aA)
f=Fn11465(m,c,aa,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
v=f
g=0
E:k= *_i32(a,uint32(j))
ac=0
a7=int32(*_u8(a,uint32(k)+8))
if a7&4!=0{goto F
}
ae= *_i32(a,uint32(k)+16)
ba= *_i32(a,uint32(k)+12)
af= *_i32(a,uint32(ae+(ba|base.I32_wrap_i64(g))<<2))
if af== -1{F=ac
goto f
}
ag=af
G:w=ag+ae
bF= *_i64(a,uint32(w)+16)
if bF!=g{goto j
}
bb= *_i32(a,uint32(w)+24)
if bb!=0{goto j
}
h=w
k:if h!=0{goto H
}
I:l= *_i32(a,uint32(j))
y=g+1
ai=0
be=int32(*_u8(a,uint32(l)+8))
if be&4!=0{goto J
}
ak= *_i32(a,uint32(l)+16)
bh= *_i32(a,uint32(l)+12)
al= *_i32(a,uint32(ak+(bh|base.I32_wrap_i64(y))<<2))
if al== -1{G=ai
goto g
}
am=al
K:x=am+ak
bJ= *_i64(a,uint32(x)+16)
if bJ!=y{goto l
}
bi= *_i32(a,uint32(x)+24)
if bi!=0{goto l
}
i=x
m:if i!=0{goto L
}
M:aD=g+2
if I&2147483647<<1!=aD{v=v+8
g=aD
goto E
}
bl= *_i32(a,uint32(e)+uint32(_consts[3]))
if bl!=0{goto N
}
n=ab
O:switch l2{case 0:goto P
case 1:goto Q
default:}
if 2<=c{goto R
}
c:Fn11415(m,f)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
n:Z=0
Fn10898(m,Z,8192,9042744,Z)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(j))
a1= *_i32(a,uint32(a0)+24)
bC= *_i64(a,uint32(b)+16)
bD= *_i64(a,uint32(b)+24)
E=a1
I=bD
aA=bC
goto i
S:bB= *_i64(a,uint32(D))
*_i64(a,uint32(b)+16)=bB
goto n
o:ay= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+16)=ay
aX= *_i32(a,uint32(j))
Y= *_i32(a,uint32(aX)+24)
H=base.I64_extend_i32_u(Y)
*_i64(a,uint32(b)+24)=H
if base.I32_wrap_i64(H&1)!=0{goto T
}
az=int64(uint64(H)>>1)
*_i64(a,uint32(b)+24)=az
E=Y
I=az
aA=ay
goto i
h:if J==3{goto o
}
D=l0+96
S=int32(*_u8(a,uint32(l0)+104))
if S==4{goto S
}
T=1
if S==T{goto o
}
U=4
aU=Fn11526(m,D,b+16,U)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto n
}
V=D
W=U
X=T
goto w
v:bA= *_i64(a,uint32(C))
*_i64(a,uint32(b)+24)=bA
goto h
T:Fn11511(m,2,8538247,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
C:Fn11511(m,3,9402770,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
D: *_i32(a,uint32(b))=c
a3=base.I32_div_s(E,int32(2))
*_i32(a,uint32(b)+4)=a3
Fn13880(m,8535048,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
f:h=F
goto k
F:bE=int64(*_u32(a,uint32(k)+20))
if uint64(g)<uint64(bE){goto U
}
V:h=0
goto k
U:a8= *_i32(a,uint32(k)+16)
ad=a8+base.I32_wrap_i64(g)<<4
a9=int32(*_u8(a,uint32(ad)+8))
if a9!=0{F=ad
goto f
}
goto V
W:F=ac
goto f
j:ah= *_i32(a,uint32(w)+12)
if ah!= -1{ag=ah
goto G
}
goto W
H:bc=int32(*_u8(a,uint32(h)+8))
if bc==4{goto X
}
bH=Fn13641(m,h,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
aB=bH
Y: *_u32(a,uint32(v))=uint32(aB)
goto I
X:bG= *_i64(a,uint32(h))
aB=bG
goto Y
g:i=G
goto m
J:bI=int64(*_u32(a,uint32(l)+20))
if uint64(y)<uint64(bI){goto Z
}
aa:i=0
goto m
Z:bf= *_i32(a,uint32(l)+16)
aj=bf+base.I32_wrap_i64(y)<<4
bg=int32(*_u8(a,uint32(aj)+8))
if bg!=0{G=aj
goto g
}
goto aa
ab:G=ai
goto g
l:an= *_i32(a,uint32(x)+12)
if an!= -1{am=an
goto K
}
goto ab
L:ao=4
bj=int32(*_u8(a,uint32(i)+8))
if bj==ao{goto ac
}
bL=Fn13641(m,i,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
aC=bL
ad: *_u32(a,uint32(v+ao))=uint32(aC)
goto M
ac:bK= *_i64(a,uint32(i))
aC=bK
goto ad
N: *_i32(a,uint32(e)+uint32(_consts[4]))= -1
*_i32(a,uint32(e)+uint32(_consts[5]))=ab
*_i32(a,uint32(e)+uint32(_consts[3]))=1
n= -7
goto O
Q:Fn2734(m,e,f,c,n)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto c
P:if c<=0{goto p
}
bq= *_i32(a,uint32(f))
br= *_i32(a,uint32(f)+4)
at=f+c<<3
bs= *_i32(a,uint32(at-8))
bt= *_i32(a,uint32(at-4))
Fn2726(m,e,bq,br,bs,bt,n)
a=m.M
if c==1{goto p
}
p=f+4
au=c-1
ae:av=4
bu= *_i32(a,uint32(p-av))
bv= *_i32(a,uint32(p))
bw= *_i32(a,uint32(p+av))
aw=p+8
bx= *_i32(a,uint32(aw))
Fn2726(m,e,bu,bv,bw,bx,n)
a=m.M
ax=au-1
if ax!=0{p=aw
au=ax
goto ae
}
p:goto c
R:ap=c-1
o=f+4
af:aq=4
bm= *_i32(a,uint32(o-aq))
bn= *_i32(a,uint32(o))
bo= *_i32(a,uint32(o+aq))
ar=o+8
bp= *_i32(a,uint32(ar))
Fn2726(m,e,bm,bn,bo,bp,n)
a=m.M
as=ap-1
if as!=0{ap=as
o=ar
goto af
}
goto c
goto c
}
func Fn2594(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,e,ae,af,h,ag,ah,F,G,q,i,r,H,ai,b,aj int32
var I,J,K,f,d,s,t,u,j,L,N,O,v,k,w,ak int32
var P,al,Q,x,am,an,ao,ap,aq,y,ar,as,at,R,l,n int32
var au,av,S,aw,ax,z,T,o,p,A,U,ay,B,C,az,g int32
var D,V,W,X,Y,aA,aB,aC,Z,E,aa,aD,aE,ab,aF,c int32
var ac int64
ad=m.G0
e=ad-272
m.G0=e
ae= *_i32(a,uint32(l1))
if ae!=0{goto f
}
F=l1+65572
G= *_i32(a,uint32(l1)+uint32(_consts[6]))
q=l1+32804
if uint32(G)<=uint32(q){goto g
}
ab=G-4
*_i32(a,uint32(l1)+uint32(_consts[6]))=ab
aF= *_i32(a,uint32(ab))
c=aF
a:m.G0=e+272
return c
f: *_i32(a,uint32(l1))=0
h:af= *_i32(a,uint32(l1)+4)
h=Fn2597(m,l0,l1+65576,af,l2)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l1)+20)=h
*_i32(a,uint32(l1)+24)=h
ah= *_i32(a,uint32(l1)+28)
if h==ah{goto h
}
c=h
goto a
b:return 0
g:i=l1+16420
r=l1+36
H=l1+65576
i:ai= *_i32(a,uint32(l1)+4)
b=Fn2597(m,l0,H,ai,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if b<0{goto j
}
I= *_i32(a,uint32(l1)+28)
if I==b{goto k
}
an= *_i32(a,uint32(l1)+32)
if an==b{goto l
}
l= -1
n= *_i32(a,uint32(l1)+uint32(_consts[6]))
if n==F{c=l
goto a
}
au= *_i32(a,uint32(l1)+12)
if b<au{goto m
}
av= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(n))=av
S=n+4
*_i32(a,uint32(l1)+uint32(_consts[6]))=S
aw= *_i32(a,uint32(l1)+28)
ax= *_i32(a,uint32(l1)+24)
z=S
T=aw
o=ax
n:if T<=o{goto o
}
g=z
D=o
p:if 4095<D{c=l
goto a
}
V= *_i32(a,uint32(i+D<<2))
*_i32(a,uint32(l1)+20)=V
*_i32(a,uint32(g))=V
W=g+4
*_i32(a,uint32(l1)+uint32(_consts[6]))=W
X= *_i32(a,uint32(l1)+12)
if 4095<X{goto d
}
Y=X<<2
aA= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(r+Y))=aA
aB= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(Y+i))=aB
aC= *_i32(a,uint32(l1)+12)
Z=aC+1
*_i32(a,uint32(l1)+12)=Z
E= *_i32(a,uint32(l1)+16)
if Z<E{goto d
}
if 4095<E{goto d
}
aa=1
*_i32(a,uint32(l1)+16)=E<<(uint(aa)%32)
aD= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=aD+aa
d: *_i32(a,uint32(l1)+24)=b
if uint32(W)<=uint32(q){goto i
}
*_i32(a,uint32(l1)+uint32(_consts[6]))=g
aE= *_i32(a,uint32(g))
c=aE
goto a
j:c=b
goto a
k:if b!=0{goto q
}
r:v=b<<2
k=16384-v
w=0
ak=base.B2i32(k==w)
if ak==w{goto s
}
t:if k==w{goto e
}
base.MemoryFill(m,v+r,int32(0),k)
e: *_i32(a,uint32(l1)+uint32(_consts[6]))=q
P=1
*_i32(a,uint32(l1)+16)=b<<(uint(P)%32)
*_i32(a,uint32(l1)+12)=b+2
al= *_i32(a,uint32(l1)+8)
Q=al+P
*_i32(a,uint32(l1)+4)=Q
x=Fn2597(m,l0,H,Q,l2)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(l1)+20)=x
*_i32(a,uint32(l1)+24)=x
c=x
goto a
q:J=b&3
K=0
if 4<=uint32(b){goto u
}
t=K
v:u=t
j=t<<2+l1+16420
L=J
w: *_i32(a,uint32(j))=u
*_i32(a,uint32(j-16384))=0
N=1
O=L-N
if O!=0{u=u+N
j=j+4
L=O
goto w
}
x:if 4095<uint32(b){goto e
}
goto r
u:f=K
d=l1
y: *_i32(a,uint32(d)+uint32(_consts[7]))=f
ac=0
*_i64(a,uint32(d+36))=ac
*_i32(a,uint32(d)+uint32(_consts[8]))=f+1
*_i32(a,uint32(d)+uint32(_consts[9]))=f+2
*_i32(a,uint32(d)+uint32(_consts[10]))=f+3
*_i64(a,uint32(d+44))=ac
s=f+4
if s!=b&2147483644{f=s
d=d+16
goto y
}
if J==0{goto x
}
t=s
goto v
s:base.MemoryFill(m,v+i,int32(0),k)
goto t
l:ao= *_i32(a,uint32(l2))
if ao!=0{goto c
}
z:ap=Fn2655(m,e+271,1,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap!=1{goto c
}
y=int32(*_u8(a,uint32(e)+271))
ar=base.B2i32(y==0)
*_i32(a,uint32(l2))=ar
if y==0{goto c
}
as=Fn2655(m,e,y,l0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
R=int32(*_u8(a,uint32(e)+271))
if as!=R{goto c
}
if R!=0{goto z
}
c:c= -2
goto a
m:z=n
T=I
o=b
goto n
o:p=z
A=o
A:if p==F{c=l
goto a
}
if 4095<A{c=l
goto a
}
U=A<<2
ay= *_i32(a,uint32(i+U))
*_i32(a,uint32(p))=ay
B=p+4
*_i32(a,uint32(l1)+uint32(_consts[6]))=B
C= *_i32(a,uint32(U+r))
az= *_i32(a,uint32(l1)+28)
if az<=C{p=B
A=C
goto A
}
g=B
D=C
goto p
}
func Fn2700(m*base.Module,l0 int32)int32{a:=m.M
var g,aS,ag,f,b,aT,ah,aU,ai,aV,aj,y,aW,z,ak,A int32
var aX,B,aY,aZ,a0,a1,a2,a3,a4,a5,a6,al,a7,am,a8,C int32
var D,an,ao,n,d,e,a9,ap,ba,aq,bb,o,E,bc,ar,bd int32
var p,F,be,as,bf,q,G,bg,at,bh,r,H,bi,au,bj,s int32
var I,bk,av,aw,bl,t,J,bm,K,bn,u,L,bo,ax,bp,N int32
var O,ay,bq,az,aA,P,aB,aC,br,bs,Q,aD,bt,bu,c,bv int32
var bw,R,aE,bx,h,S,T,by,aF,U,i,aG,aH,aI,j,bz int32
var k,V,W,bA,aJ,X,l,aK,aL,aM,Y,bB,v,w,Z,bC int32
var aa,ab,aN,bD,bE,aO,ac,ad,bF,x,aP,aQ,bG,ae,af,bH int32
var aR int32
g=0
aS=m.G0
ag=16
f=aS-ag
m.G0=f
b=Fn11474(m,ag)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if b!=0{goto f
}
aC= -1
g:Q=aC
c:if Q==0{goto h
}
aR=g
i:m.G0=f+16
return aR
b:Fn11415(m,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Q= -1
goto c
d:Fn11415(m,b)
a=m.M
br=m.ExcPending
if br==0{Q= -1
goto c
}
a:return 0
f:ah=Fn2701(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b))=ah
if ah!=0{goto d
}
j:ai=Fn2701(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if ai<0{goto d
}
if ai&128!=0{goto j
}
aj=g
k:y=Fn2701(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if y<0{goto l
}
z=y&127|aj<<7
if y&128!=0{aj=z
goto k
}
*_i32(a,uint32(b)+4)=z
if z== -1{goto b
}
ak=0
m:A=Fn2701(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if A<0{goto n
}
B=A&127|ak<<7
if A&128!=0{ak=B
goto m
}
*_i32(a,uint32(b)+8)=B
if B== -1{goto b
}
aY= *_i32(a,uint32(b)+4)
aZ=Fn2686(m,4,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ!=0{goto b
}
a1= *_i32(a,uint32(b)+4)
a2= *_i32(a,uint32(b)+8)
a3=Fn2686(m,a1<<2,a2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto b
}
a5= *_i32(a,uint32(b)+4)
a6= *_i32(a,uint32(b)+8)
al=Fn11474(m,a5*a6<<2)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+12)=al
if al==0{goto b
}
am= *_i32(a,uint32(b)+8)
if 0<am{goto o
}
p: *_i32(a,uint32(f+12))=b
aC=0
goto g
l: *_i32(a,uint32(b)+4)= -1
goto b
n: *_i32(a,uint32(b)+8)= -1
goto b
o:a8= *_i32(a,uint32(b)+4)
C=0
D=a8
an=am
ao=g
q:if 0<D{goto r
}
az=C
aA=D
P=an
s:aB=ao+1
if aB<P{C=az
D=aA
an=P
ao=aB
goto q
}
goto p
r:n=C
d=0
t:e=Fn2701(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ap= *_i32(a,uint32(b)+4)
if d<ap{goto u
}
o=n
E=ap
v:if d+1<E{goto w
}
p=o
F=E
x:if d+2<F{goto y
}
q=p
G=F
z:if d+3<G{goto A
}
r=q
H=G
B:if d+4<H{goto C
}
s=r
I=H
D:if d+5<I{goto E
}
t=s
J=I
F:if d+6<J{goto G
}
u=t
L=J
H:if d+7<L{goto I
}
N=u
O=L
J:ay=d+8
if ay<O{n=N
d=ay
goto t
}
bq= *_i32(a,uint32(b)+8)
az=N
aA=O
P=bq
goto s
u:ba= *_i32(a,uint32(b)+12)
aq=1
*_i32(a,uint32(ba+n<<2))=int32(uint32(e)>>7)&aq
bb= *_i32(a,uint32(b)+4)
o=n+aq
E=bb
goto v
w:bc= *_i32(a,uint32(b)+12)
ar=1
*_i32(a,uint32(bc+o<<2))=int32(uint32(e)>>6)&ar
bd= *_i32(a,uint32(b)+4)
p=o+ar
F=bd
goto x
y:be= *_i32(a,uint32(b)+12)
as=1
*_i32(a,uint32(be+p<<2))=int32(uint32(e)>>5)&as
bf= *_i32(a,uint32(b)+4)
q=p+as
G=bf
goto z
A:bg= *_i32(a,uint32(b)+12)
at=1
*_i32(a,uint32(bg+q<<2))=int32(uint32(e)>>4)&at
bh= *_i32(a,uint32(b)+4)
r=q+at
H=bh
goto B
C:bi= *_i32(a,uint32(b)+12)
au=1
*_i32(a,uint32(bi+r<<2))=int32(uint32(e)>>3)&au
bj= *_i32(a,uint32(b)+4)
s=r+au
I=bj
goto D
E:bk= *_i32(a,uint32(b)+12)
av=2
aw=1
*_i32(a,uint32(bk+s<<(uint(av)%32)))=int32(uint32(e)>>(uint(av)%32))&aw
bl= *_i32(a,uint32(b)+4)
t=s+aw
J=bl
goto F
G:bm= *_i32(a,uint32(b)+12)
K=1
*_i32(a,uint32(bm+t<<2))=int32(uint32(e)>>(uint(K)%32))&K
bn= *_i32(a,uint32(b)+4)
u=t+K
L=bn
goto H
I:bo= *_i32(a,uint32(b)+12)
ax=1
*_i32(a,uint32(bo+u<<2))=e&ax
bp= *_i32(a,uint32(b)+4)
N=u+ax
O=bp
goto J
h:aD= *_i32(a,uint32(f)+12)
bt= *_i32(a,uint32(aD)+4)
bu= *_i32(a,uint32(aD)+8)
c=Fn2711(m,bt,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if c==0{goto K
}
R=255
aE=0
bx= *_i32(a,uint32(c)+uint32(_consts[11]))
if bx==aE{goto L
}
aI=16777215
M:j=0
bz= *_i32(a,uint32(c)+uint32(_consts[11]))
if bz==j{goto N
}
aM=0
O:Y= *_i32(a,uint32(f)+12)
bB= *_i32(a,uint32(Y)+8)
if bB<=0{ae=Y
af=c
goto e
}
v=Y
w=g
Z=g
P:bC= *_i32(a,uint32(v)+4)
if 0<bC{goto Q
}
x=v
aP=w
R:aQ=Z+1
bG= *_i32(a,uint32(x)+8)
if aQ<bG{v=x
w=aP
Z=aQ
goto P
}
ae=x
af=c
e:Fn2759(m,ae)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aR=af
goto i
K:bw= *_i32(a,uint32(f)+12)
ae=bw
af=0
goto e
L:h= *_i32(a,uint32(c)+12)
if 0<h{goto S
}
T: *_i32(a,uint32(c)+12)=h+1
U=h
U:i=c+U<<2
*_i32(a,uint32(i+1040))=R
*_i32(a,uint32(i+16))=R
*_i32(a,uint32(i+2064))=R
aG=0
*_i32(a,uint32(i)+uint32(_consts[12]))=aG
*_i32(a,uint32(i+3088))=aG
aH=U
V:aI=aH
goto M
S:S=c+3088
T=aE
W:by= *_i32(a,uint32(S))
if by!=0{goto X
}
aF=T+1
if h!=aF{S=S+4
T=aF
goto W
}
if h==256{aH= -1
goto V
}
goto T
X:U=T
goto U
N:k= *_i32(a,uint32(c)+12)
if 0<k{goto Y
}
Z: *_i32(a,uint32(c)+12)=k+1
X=k
aa:l=c+X<<2
*_i32(a,uint32(l+1040))=j
*_i32(a,uint32(l+16))=j
*_i32(a,uint32(l+2064))=j
aK=0
*_i32(a,uint32(l)+uint32(_consts[12]))=aK
*_i32(a,uint32(l+3088))=aK
aL=X
ab:aM=aL
goto O
Y:V=c+3088
W=j
ac:bA= *_i32(a,uint32(V))
if bA!=0{goto ad
}
aJ=W+1
if k!=aJ{V=V+4
W=aJ
goto ac
}
if k==256{aL= -1
goto ab
}
goto Z
ad:X=W
goto aa
Q:aa=0
ab=w<<2
aN=v
ae:bD= *_i32(a,uint32(aN)+12)
bE= *_i32(a,uint32(bD+ab))
if bE==1{goto af
}
aO=aM
ag:Fn2721(m,c,aa,Z,aO)
a=m.M
ac=aa+1
ad= *_i32(a,uint32(f)+12)
bF= *_i32(a,uint32(ad)+4)
if ac<bF{aa=ac
ab=ab+4
aN=ad
goto ae
}
x=ad
aP=ac+w
goto R
af:aO=aI
goto ag
}
func Fn3524(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,aF,b,aG,e,G,H,aH,n,I,aI,o,J,p,aJ,q int32
var aK,aL,K,aM,L,f,N,aN,O,P,r,s,aO,aP,aQ,Q int32
var aR,R,S,T,aS,t,U,aT,aU,c,g,V,W,X,aV,Y int32
var Z,aW,u,aa,v,aX,w,aY,aZ,ab,a0,h,ac,ad,a1,ae int32
var af,x,y,a2,a3,a4,ag,a5,ah,ai,aj,a6,ak,al,a7,am int32
var a8,an,a9,z,A,i,ba,bb,ao,bc,j,ap,aq,bd,ar,as int32
var be,B,at,C,bf,D,bg,bh,au,bi,k,av,aw,bj,ax,ay int32
var E,F,bk,bl,bm,az,bn,aA,aB,aC,bo,aD,aE,d int32
_,_,_,_,_,_,_=aK,aP,aY,a3,ba,bg,bl
l=0
aF=m.G0
b=aF-48
m.G0=b
aG=Fn37997(m,l2)
a=m.M
e=Fn13251(m,l1,l2,aG)
a=m.M
if e!=0{goto d
}
a7=Fn37990(m,l2,8495110)
a=m.M
if a7!=0{goto e
}
am=15
f:a8=Fn37990(m,l2,8859673)
a=m.M
if a8!=0{goto g
}
an=3
h:a9=Fn37990(m,l2,8891405)
a=m.M
if a9!=0{goto i
}
z=15
j:if z==0{d=l
goto b
}
A=l
i=l
k: *_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=l2
ba=Fn11088(m,b+16,30,9091731,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ao=b+16
bc=Fn37997(m,ao)
a=m.M
j=Fn13251(m,l1,ao,bc)
a=m.M
if j!=0{goto l
}
aD=i
m:aE=A+1
if z!=aE{A=aE
i=aD
goto k
}
c:d=0
b:m.G0=b+48
return d
d:G=int32(*_u8(a,uint32(e)+8))
if G==10{goto n
}
n=e
I=G
o:switch I&255-6{case 0:goto p
case 1:goto q
default:d= -1
goto b
}
n:H= *_i32(a,uint32(e))
aH=int32(*_u8(a,uint32(H)+16))
n=H+8
I=aH
goto o
q:t= *_i32(a,uint32(n))
U= *_i32(a,uint32(t)+20)
if U==0{goto c
}
aT= *_i32(a,uint32(t)+8)
aU= *_i32(a,uint32(t)+16)
c=aU
g=0
V=U
r:W=int32(*_u8(a,uint32(c+8)))
switch W{case 0:ak=g
goto s
default:Y=c
Z=W
case 10:goto t
}
u:if Z&255!=6{goto v
}
if g==0{goto w
}
x:u= *_i32(a,uint32(l0))
if u==0{goto y
}
aa= *_i32(a,uint32(u)+16)
v=aa+1
aX= *_i32(a,uint32(l0)+4)
if uint32(v)<uint32(aX){h=v
ac=u
ad=aa
goto z
}
w=v
A:aY=Fn13743(m,l0,w,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
ab= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(ab)+16)
h=w
ac=ab
ad=a0
z:a1=95
*_u8(a,uint32(ac+ad)+20)=uint8(a1)
ae= *_i32(a,uint32(l0))
*_i32(a,uint32(ae)+16)=h
af= *_i32(a,uint32(Y))
x= *_i32(a,uint32(af)+16)
y=x+h
a2= *_i32(a,uint32(l0)+4)
if uint32(a2)<=uint32(y){goto B
}
ah=h
ai=ae
C:if x!=0{goto D
}
E:a6= *_i32(a,uint32(l0))
*_i32(a,uint32(a6)+16)=y
ak=g+1
s:al=V-1
if al!=0{c=c+(32-aT<<2&16)
g=ak
V=al
goto r
}
goto c
p:Fn3535(m,l0,l2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
o= *_i32(a,uint32(l0))
if o==0{goto F
}
J= *_i32(a,uint32(o)+16)
p=J+1
aJ= *_i32(a,uint32(l0)+4)
if uint32(p)<uint32(aJ){L=J
f=p
N=o
goto G
}
q=p
H:aK=Fn13743(m,l0,q,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
K= *_i32(a,uint32(l0))
aM= *_i32(a,uint32(K)+16)
L=aM
f=q
N=K
G:aN=95
*_u8(a,uint32(L+N)+20)=uint8(aN)
O= *_i32(a,uint32(l0))
*_i32(a,uint32(O)+16)=f
P= *_i32(a,uint32(n))
r= *_i32(a,uint32(P)+16)
s=r+f
aO= *_i32(a,uint32(l0)+4)
if uint32(aO)<=uint32(s){goto I
}
R=O
S=f
J:if r!=0{goto K
}
L:aS= *_i32(a,uint32(l0))
*_i32(a,uint32(aS)+16)=s
goto c
a:return 0
F:q=1
goto H
I:aP=Fn13743(m,l0,s,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Q= *_i32(a,uint32(l0))
aR= *_i32(a,uint32(Q)+16)
R=Q
S=aR
goto J
K:T=20
base.MemoryCopy(m,R+S+T,P+T,r)
goto L
t:X= *_i32(a,uint32(c))
aV=int32(*_u8(a,uint32(X)+16))
Y=X+8
Z=aV
goto u
v:d= -1
goto b
w:Fn3535(m,l0,l2)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto x
y:w=1
goto A
B:a3=Fn13743(m,l0,y,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ag= *_i32(a,uint32(l0))
a5= *_i32(a,uint32(ag)+16)
ah=a5
ai=ag
goto C
D:aj=20
base.MemoryCopy(m,ah+ai+aj,af+aj,x)
goto E
e:am=0
goto f
g:an=am
goto h
i:z=an
goto j
l:ap=int32(*_u8(a,uint32(j)+8))
if ap==10{goto M
}
ar=j
as=ap
N:if as&255!=6{goto O
}
if i==0{goto P
}
Q:B= *_i32(a,uint32(l0))
if B==0{goto R
}
at= *_i32(a,uint32(B)+16)
C=at+1
bf= *_i32(a,uint32(l0)+4)
if uint32(C)<uint32(bf){k=C
av=at
aw=B
goto S
}
D=C
T:bg=Fn13743(m,l0,D,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
au= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(au)+16)
k=D
av=bi
aw=au
S:bj=95
*_u8(a,uint32(av+aw)+20)=uint8(bj)
ax= *_i32(a,uint32(l0))
*_i32(a,uint32(ax)+16)=k
ay= *_i32(a,uint32(ar))
E= *_i32(a,uint32(ay)+16)
F=E+k
bk= *_i32(a,uint32(l0)+4)
if uint32(bk)<=uint32(F){goto U
}
aA=k
aB=ax
V:if E!=0{goto W
}
X:bo= *_i32(a,uint32(l0))
*_i32(a,uint32(bo)+16)=F
aD=i+1
goto m
M:aq= *_i32(a,uint32(j))
bd=int32(*_u8(a,uint32(aq)+16))
ar=aq+8
as=bd
goto N
O:d= -1
goto b
P:Fn3535(m,l0,b+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto Q
R:D=1
goto T
U:bl=Fn13743(m,l0,F,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
az= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(az)+16)
aA=bn
aB=az
goto V
W:aC=20
base.MemoryCopy(m,aA+aB+aC,ay+aC,E)
goto X
}
func Fn3632(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,U,b,V,t,W,u,X,j,v,w,x,Y,Z,y,z int32
var A,B,aa,C,ab,n,ac,ad,c,ae,D,af,ag,ah,g,h int32
var o,E,k,e,F,G,ai,H,aj,ak,p,I,J,K,L,al int32
var N,am,an,q,d,ao,ap,O,aq,P,Q,R,ar,r,as,f int32
var at,i,au,S,av int32
var T,aw,s int64
l=0
U=m.G0
b=U-32
m.G0=b
Fn3096(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i64(a,uint32(b)+16)= -1
t=1
W= *_i32(a,uint32(l0)+28)
if W!=t{goto h
}
j=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==6{goto i
}
if v==4{goto j
}
x=1
Y=Fn11533(m,j,b+24,b+16,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto k
}
y=j
z=x
A=9
B=28
l:Fn11503(m,A,z,0,B,y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:m.G0=b+32
return
a:return
d:ac=Fn3575(m,b+28,n,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto m
}
c= *_i32(a,uint32(b)+28)
if uint32(c)<=55295{goto n
}
if uint32(c)<=65535{goto o
}
if 1114111<uint32(c){g=3596
goto b
}
if 919551<uint32(c){g=13540
goto b
}
ag=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[13])))
ah=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+ag<<1)+uint32(_consts[14])))
g=c&31+ah<<2
b:h=int32(*_u16(a,uint32(g<<1)+uint32(_consts[14])))
if h&8==0{goto p
}
o=3
E=int32(uint32(h)>>(uint(o)%32))&8190
k=E+26021906
e=int32(*_u16(a,uint32(E)+uint32(_consts[15])))
if h&o!=1{goto g
}
if e&16==0{goto g
}
F=int32(*_u8(a,uint32(e&15)+uint32(_consts[16])))
G=0
if e&256==G{goto q
}
H=k+F<<2
aj=int32(*_u16(a,uint32(H)))
ak=int32(*_u16(a,uint32(H)+2))
p=aj<<16|ak
r:if e&1024!=0{goto s
}
I=p
t:d=I+c
e:ao= *_i32(a,uint32(b)+24)
if ao!=0{goto u
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
goto c
k:aw= *_i64(a,uint32(b)+16)
ab= *_i32(a,uint32(b)+24)
n=ab
s=aw
goto d
i:C= *_i32(a,uint32(j))
*_i32(a,uint32(b)+24)=C
n=C
s= -1
goto d
h:u=1
Fn11502(m,u,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
y=l
z=l
A=t
B=0
goto l
j:w=0
*_i32(a,uint32(b)+24)=w
T= *_i64(a,uint32(j))
*_i64(a,uint32(b)+16)=T
n=w
s=T
goto d
m: *_i32(a,uint32(l1)+8)=1
goto c
f:d=q
goto e
n:ae=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[14])))
g=c&31+ae<<2
goto b
o:if uint32(c)<56320{goto v
}
D=0
w:af=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+D)+uint32(_consts[14])))
g=c&31+af<<2
goto b
v:D=640
goto w
p:if h&3!=1{q=c
goto f
}
d=c+base.I32_extend16_s(h)>>7
goto e
g:if e&8==0{goto x
}
J=o
y:K= -1
L=int32(*_u8(a,uint32(int32(int64(K<<(uint(J)%32))^int64(K))&e)+uint32(_consts[16])))
if e&256==0{goto z
}
N=k+L<<2
am=int32(*_u16(a,uint32(N)))
an=int32(*_u16(a,uint32(N)+2))
q=am<<16|an
goto f
q:ai=int32(*_u16(a,uint32(k+F<<1)))
p=ai
goto r
s:I=G-p
goto t
x:if e&4==0{q=c
goto f
}
J=2
goto y
z:al=int32(*_u16(a,uint32(k+L<<1)))
d=al
goto e
u:if uint32(d)<=127{goto A
}
if uint32(d)<=2047{goto B
}
if uint32(d)<=65535{goto C
}
aq=int32(uint32(d)>>12)&63|128
*_u8(a,uint32(b)+12)=uint8(aq)
P=b+13
Q=int32(uint32(d)>>18)| -16
R=3
D:ar=int32(uint32(d)>>6)&63|128
*_u8(a,uint32(P))=uint8(ar)
*_u8(a,uint32(b)+11)=uint8(Q)
r=R
E:as=d&63|128
*_u8(a,uint32(b+11+r))=uint8(as)
f=r+1
F:at=0
*_u8(a,uint32(f+(b+11)))=uint8(at)
i=Fn11462(m,(f+28)&56)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(i)+16)=f
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
S=i+20
if f!=0{goto G
}
H: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
av=0
*_u8(a,uint32(f+S))=uint8(av)
goto c
A: *_u8(a,uint32(b)+11)=uint8(d)
f=1
goto F
B:ap=int32(uint32(d)>>6)|192
*_u8(a,uint32(b)+11)=uint8(ap)
r=1
goto E
C:O=12
P=b+O
Q=int32(uint32(d)>>(uint(O)%32))| -32
R=2
goto D
G:base.MemoryCopy(m,S,b+11,f)
goto H
}
func Fn3644(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,s,t,X,Y,Z,aa,i,ab,ac,ad,ae,af,e,ag,ah int32
var ai,aj,ak,al,am,j,an,ao,u,ap,v,aq,d,ar,as,w int32
var at,x,y,z,n,A,au,B,av,C,D,o,aw,E,ax,ay int32
var az,F,G,H,h,aA,I,aB,aC,aD,aE,k,J,l,p,q int32
var K,L,r,N,O,P,Q,R,aF,aG,f,S int32
var T,c,U,g,aH,aI,V,W,aJ,aK int64
b= *_i32(a,uint32(l1))
T= *_i64(a,uint32(b)+40)
if T!=int64(-9223372036854775807-1){goto j
}
c=0
k:s= *_i32(a,uint32(b)+8)
if s&4!=0{goto l
}
if s&8!=0{goto m
}
au= *_i32(a,uint32(b)+28)
B= *_i32(a,uint32(b)+16)
av= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(B+(av|base.I32_wrap_i64(c))<<2))
if C!= -1{goto n
}
o:ax= *_i32(a,uint32(b)+20)
if uint32(ax)<uint32(au){goto c
}
ay=Fn13288(m,b,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay== -1{k= -1
goto d
}
c:F= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=F+1
G= *_i32(a,uint32(b)+16)
H=F<<5
h=G+H
aA= *_i32(a,uint32(b)+12)
I=(aA|base.I32_wrap_i64(c))<<2
aB= *_i32(a,uint32(G+I))
*_i32(a,uint32(h)+12)=aB
aC= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aC+I))=H
aI= *_i64(a,uint32(b)+40)
if aI<=c{goto p
}
q: *_i32(a,uint32(h)+24)=0
*_i64(a,uint32(h)+16)=c
aD= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aD+1
aJ= *_i64(a,uint32(l2))
aE= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(h)+8)=aE
*_i64(a,uint32(h))=aJ
k=h
d:f=k
b:if f== -1{goto r
}
S=0
s:return S
j:c=T
goto k
e:J= *_i32(a,uint32(b)+16)
l=base.I32_wrap_i64(c)
p=J+l<<4
q= *_i32(a,uint32(b)+20)
if uint64(c)<=uint64(base.I64_extend_i32_u(q)){goto f
}
if q==l{goto f
}
K=4
L=q<<(uint(K)%32)
r=L+J+8
N=l<<(uint(K)%32)-L
t: *_i32(a,uint32(r))=0
O=16
P=N-O
if P!=0{r=r+O
N=P
goto t
}
f:Q=1
R=l+Q
*_i32(a,uint32(b)+20)=R
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(R)
aF= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aF+Q
aK= *_i64(a,uint32(l2))
aG= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(p)+8)=aG
*_i64(a,uint32(p))=aK
f=p
goto b
l:t= *_i32(a,uint32(b)+20)
if uint64(c)<uint64(base.I64_extend_i32_u(t)){goto u
}
i= *_i32(a,uint32(b)+28)
U=base.I64_extend_i32_u(i)
if uint64(c)<uint64(U){goto e
}
if uint64(U)<=uint64(int64(uint64(c)>>1)){goto g
}
ab= *_i32(a,uint32(b)+24)
if uint32(ab)<=uint32(int32(uint32(i)>>1)){goto g
}
ac=Fn13260(m,b,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!= -1{goto e
}
k= -1
goto d
u:X= *_i32(a,uint32(b)+16)
Y=int32(*_u8(a,uint32(X+base.I32_wrap_i64(c)<<4)+8))
if Y!=0{f=0
goto b
}
Z=Fn13267(m,b,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!= -1{goto c
}
k= -1
goto d
a:return 0
g:if uint32(i)<=uint32(t){goto v
}
w:ae=Fn13267(m,b,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!= -1{goto c
}
*_i32(a,uint32(b)+28)=i
f= -1
goto b
v: *_i32(a,uint32(b)+28)=i<<1
goto w
m:e= *_i32(a,uint32(b)+28)
if uint64(c)<uint64(base.I64_extend_i32_u(e)){goto x
}
ap=int32(*_u8(a,uint32(b)+4))
if ap&128!=0{goto y
}
if e==8{goto z
}
w=Fn11474(m,e*40)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if w!=0{x=w
goto h
}
f= -1
goto b
x:ag=int32(*_u8(a,uint32(b)+4))
if ag&128!=0{goto A
}
if e==8{goto B
}
al=Fn11474(m,e<<4|8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
j=al
i:if j==0{f= -1
goto b
}
an=20
*_u8(a,uint32(b)+8)=uint8(an)
ao= *_i32(a,uint32(b)+12)
u=j-ao<<2
*_i32(a,uint32(b)+16)=u
*_i64(a,uint32(u-8))= -1
goto e
A:ah=Fn11413(m,e<<4|8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
j=ah
goto i
B:aj=Fn11474(m,136)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j=aj
goto i
h:y=0
z=y-e<<1
*_i32(a,uint32(b)+12)=z
*_i32(a,uint32(b)+8)=16
n=e<<3
A=x+n
*_i32(a,uint32(b)+16)=A
if n==y{goto c
}
base.MemoryFill(m,A+z<<2,int32(255),n)
goto c
y:v=Fn11413(m,e*40)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if v!=0{x=v
goto h
}
f= -1
goto b
z:d=Fn11474(m,320)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if d==0{f= -1
goto b
}
*_i32(a,uint32(b)+12)= -16
as=16
*_u8(a,uint32(b)+8)=uint8(as)
g= -1
*_i64(a,uint32(d))=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+48)=g
*_i64(a,uint32(d)+56)=g
*_i32(a,uint32(b)+16)=d- -64
goto c
n:D=C
C:o=D+B
aH= *_i64(a,uint32(o)+16)
if aH!=c{goto D
}
aw= *_i32(a,uint32(o)+24)
if aw==0{f=0
goto b
}
D:E= *_i32(a,uint32(o)+12)
if E!= -1{D=E
goto C
}
goto o
p:V=c+1
if V<c{goto E
}
W=V
F: *_i64(a,uint32(b)+40)=W
goto q
E:W=9223372036854775807
goto F
r:S= -1
goto s
}
func Fn4441(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,E,F,af,r,ag,ah,G,H,ai,e,s,I,J,K,aj int32
var t,u,v,w,ak,al,p,f,am,i,j,an,ao,x,ap,g int32
var k,aq,L,ar,as,at,au,av,b,N,aw,ax,ay,c,az,y int32
var aA,z,A,B,O,P,Q,C,R,D,aB,aC,S,aD,aE,aF int32
var T,aG,aH,aI,aJ,U,q,aK,aL,l,aM,V,W,X,h,n int32
var aN,Y,aO,aP,aQ,aR,aS,d,Z,aT,aU,aa,aV,aW,aX,ab int32
var aY,aZ,a0,ac,a1,a2,a3,ad,a4,a5,ae int32
o=0
E= *_i32(a,uint32(l0)+28)
if uint32(E-3)<=4294967293{goto p
}
r=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto q
}
G=1
H=Fn11520(m,r,G)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if H!=0{e=H
goto e
}
t=9
u=r
v=G
w=4
f:Fn11503(m,t,v,0,w,u)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
b:f=Fn4414(m,p,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if f!=0{goto r
}
s:return
t:al= *_i32(a,uint32(s))
p=al
goto b
p:F=1
Fn11502(m,F,2)
a=m.M
af=m.ExcPending
if af==0{t=F
u=o
v=o
w=0
goto f
}
a:return
e:if E==1{p=o
goto b
}
s=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==6{goto t
}
if I==1{p=o
goto b
}
J=2
K=Fn11520(m,s,J)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if K!=0{p=K
goto b
}
t=9
u=s
v=J
w=5
goto f
q:ah= *_i32(a,uint32(r))
e=ah
goto e
r:i=e+20
j= *_i32(a,uint32(e)+16)
if f==22922128{goto g
}
if j!=0{goto g
}
an= *(*int32)(unsafe.Add(a,_consts[17]))
b=an
c:N=b+20
aw= *_i32(a,uint32(b)+16)
ax= *(*int32)(unsafe.Add(a,_consts[18]))
ay= *(*int32)(unsafe.Add(a,_consts[19]))
c=Fn4490(m,l2,N,aw,f,f,ax,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if c!=b{goto u
}
v:aB=int32(*_u8(a,uint32(b)+4))
if aB&64!=0{goto h
}
aC= *_i32(a,uint32(b))
S=aC-1
*_i32(a,uint32(b))=S
if S!=0{goto h
}
Fn11415(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
h:aE=int32(*_u8(a,uint32(c)+4))
if aE&64!=0{goto i
}
aF= *_i32(a,uint32(c))
T=aF-1
*_i32(a,uint32(c))=T
if T!=0{goto i
}
Fn11415(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
i:aH=int32(*_u8(a,uint32(e)+4))
if aH&64==0{goto w
}
x: *_i32(a,uint32(l1))=e
aJ= *_i32(a,uint32(e)+4)
if aJ&64!=0{goto y
}
U=262
z: *_i32(a,uint32(l1)+8)=U
return
g:ao= *_i32(a,uint32(f)+20)
x=ao&7
if x!=0{goto A
}
au=Fn4424(m,i,j,0,1,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b=au
goto c
A:if j==0{goto B
}
if uint32(x)<uint32(j){goto C
}
g=j
D:if 2<=uint32(g){goto E
}
as=int32(*_u8(a,uint32(i)))
at= *_i32(a,uint32(as<<2)+uint32(_consts[20]))
b=at
goto c
B:ap= *(*int32)(unsafe.Add(a,_consts[17]))
b=ap
goto c
C:g=x
goto D
E:k=Fn11465(m,g,1,24)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(k)+16)=g
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
L=k+20
if g!=0{goto F
}
G:ar=0
*_u8(a,uint32(g+L))=uint8(ar)
b=k
goto c
F:base.MemoryCopy(m,L,i,g)
goto G
j:q= *_i32(a,uint32(e)+16)
if f==22922128{goto k
}
if 1<uint32(q){goto k
}
aK= *(*int32)(unsafe.Add(a,_consts[17]))
d=aK
d:Z=20
aT= *_i32(a,uint32(c)+16)
aU= *_i32(a,uint32(d)+16)
aa=Fn13785(m,c+Z,aT,d+Z,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=int32(*_u8(a,uint32(b)+4))
if aW&64!=0{goto l
}
aX= *_i32(a,uint32(b))
ab=aX-1
*_i32(a,uint32(b))=ab
if ab!=0{goto l
}
Fn11415(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
l:aZ=int32(*_u8(a,uint32(c)+4))
if aZ&64!=0{goto m
}
a0= *_i32(a,uint32(c))
ac=a0-1
*_i32(a,uint32(c))=ac
if ac!=0{goto m
}
Fn11415(m,c)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
m:a2=int32(*_u8(a,uint32(d)+4))
if a2&64!=0{goto n
}
a3= *_i32(a,uint32(d))
ad=a3-1
*_i32(a,uint32(d))=ad
if ad!=0{goto n
}
Fn11415(m,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
n: *_i32(a,uint32(l1))=aa
a5= *_i32(a,uint32(aa)+4)
if a5&64!=0{goto H
}
ae=262
I: *_i32(a,uint32(l1)+8)=ae
goto s
u:y= *_i32(a,uint32(b)+16)
aA= *_i32(a,uint32(c)+16)
if y!=aA{goto j
}
z=0
if y==z{D=z
goto o
}
A=N
B=c+20
O=y
J:P=int32(*_u8(a,uint32(A)))
Q=int32(*_u8(a,uint32(B)))
if P==Q{goto K
}
D=P-Q
o:if D!=0{goto j
}
goto v
K:C=1
R=O-C
if R!=0{A=A+C
B=B+C
O=R
goto J
}
D=z
goto o
w:aI= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aI+1
goto x
y:U=6
goto z
k:aL= *_i32(a,uint32(f)+20)
l=aL&7
if l!=0{goto L
}
aR=Fn4424(m,i,q,1,-1,f)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
d=aR
goto d
L:if uint32(q)<=uint32(l){goto M
}
V=l+i
W=0-l
X=q-l
if uint32(W)<uint32(X){goto N
}
h=X
O:if 2<=uint32(h){goto P
}
aP=int32(*_u8(a,uint32(V)))
aQ= *_i32(a,uint32(aP<<2)+uint32(_consts[20]))
d=aQ
goto d
M:aM= *(*int32)(unsafe.Add(a,_consts[17]))
d=aM
goto d
N:h=W
goto O
P:n=Fn11465(m,h,1,24)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(n)+16)=h
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
Y=n+20
if h!=0{goto Q
}
R:aO=0
*_u8(a,uint32(Y+h))=uint8(aO)
d=n
goto d
Q:base.MemoryCopy(m,Y,V,h)
goto R
H:ae=6
goto I
}
func Fn4457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ak,al,am,g,an,ao,z,A,ap,b,B,C,aq,ar,as,D int32
var at,au,av,aw,ax,ay,E,az,aA,aB,aC,aD,F,aE,aF,aG int32
var aH,c,s,aI,aJ,k,aK,G,aL,aM,aN,aO,t,i,H,e int32
var I,aP,aQ,o,J,aR,d,aS,aT,aU,l,aV,j,u,K,aW int32
var aX,L,N,v,aY,aZ,O,a0,p,P,a1,a2,Q,R,a3,q int32
var a4,a5,S,T,U,a6,r,V,a7,W,a8,X,Y,Z,w,x int32
var a9,ba,bb,n,bc,bd,aa,y,ab,ac,ad,ae,af,be,ag,ah int32
var bf,bg,bh,ai,f,bi,bj,aj,h int32
var bk int64
_=au
ak=m.G0
al=m.G4
if ak-al<65536{goto q
}
am=m.G0
g=am-32
m.G0=g
an= *(*int32)(unsafe.Add(a,_consts[21]))
if uint32(g)<=uint32(an){goto r
}
z=int32(*_u8(a,uint32(l1)+8))
if z==10{goto s
}
b=l1
B=z
t:switch B&255{case 0:goto b
default:case 6:goto u
case 7:goto h
case 8:goto v
}
ae=int32(*_u8(a,uint32(b)+8))
if ae==10{goto w
}
ag=b
ah=ae
x:switch ah&255-2{case 0,1,16:goto y
case 2:goto z
case 3:goto A
case 4:goto B
case 5:goto C
case 6:goto D
case 7:goto E
case 8,9,13,15:goto F
case 10:goto G
case 11:goto H
case 12:goto I
case 14:goto J
case 17:goto K
default:ai=8793884
}
L:f=ai
a: *_i32(a,uint32(g)+4)=f
*_i32(a,uint32(g))=l0
Fn10898(m,0,2,8753568,g)
a=m.M
bi=m.ExcPending
if bi!=0{goto c
}
bj= *(*int32)(unsafe.Add(a,_consts[22]))
if bj==0{goto b
}
h=1
d:m.G0=g+32
return h
q:base.Wasm_trap_unreachable()
for{}
r:Fn12081(m)
a=m.M
ao=m.ExcPending
if ao==0{h=1
goto d
}
c:return 0
b:h=0
goto d
i:aj= *_i32(a,uint32(c)+4)
if aj&64!=0{goto b
}
*_i32(a,uint32(c)+4)=aj& -97
goto b
M:if c==0{goto b
}
goto i
f:I= *_i32(a,uint32(e)+20)
if I!=0{goto N
}
O:if e==c{goto j
}
ad= *_i32(a,uint32(e)+4)
if ad&64!=0{goto j
}
*_i32(a,uint32(e)+4)=ad& -97
j:if c==0{goto b
}
goto i
k:k= *_i32(a,uint32(b))
aK= *_i32(a,uint32(k))
if uint32(aK)<2{goto P
}
G=Fn13279(m,k)
a=m.M
aL=m.ExcPending
if aL!=0{goto c
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=G
aM=int32(*_u8(a,uint32(k)+4))
if aM&64==0{goto Q
}
t=G
R:if t==0{goto M
}
i=t
S:if i==c{e=i
goto f
}
H= *_i32(a,uint32(i)+4)
if H&96!=0{e=i
goto f
}
*_i32(a,uint32(i)+4)=H|32
e=i
goto f
l:if c!=0{goto T
}
aJ=int32(*_u8(a,uint32(b)+8))
if aJ!=7{goto b
}
goto k
U:F= *_i32(a,uint32(b))
aE= *_i32(a,uint32(F)+20)
aF= *_i32(a,uint32(aE)+56)
aG=m.T0[aF].(func(*base.Module,int32)int32)(m,F)
a=m.M
aH=m.ExcPending
if aH!=0{goto c
}
c=aG
goto l
h:aD= *_i32(a,uint32(b))
c=aD
goto l
v: *_i32(a,uint32(g)+16)=l0
Fn10898(m,0,8192,9079095,g+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
aB= *(*int32)(unsafe.Add(a,_consts[22]))
if aB!=0{goto V
}
aC=int32(*_u8(a,uint32(b)+8))
switch aC-7{case 0:goto h
case 1:goto U
default:goto b
}
u:C= *_i32(a,uint32(b))
aq= *_i32(a,uint32(C)+16)
*_i32(a,uint32(g)+28)=0
ar= *(*int32)(unsafe.Add(a,_consts[19]))
as= *(*int32)(unsafe.Add(a,_consts[18]))
D=Fn4756(m,C+20,aq,l2,l3,ar,as,g+28)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
au=27983540
av= *(*int32)(unsafe.Add(a,_consts[23]))
aw= *_i32(a,uint32(g)+28)
*(*int32)(unsafe.Add(a,_consts[23]))=av+aw
Fn13803(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
*_i32(a,uint32(l1))=D
ay= *_i32(a,uint32(D)+4)
if ay&64!=0{goto W
}
E=262
X: *_i32(a,uint32(l1)+8)=E
az= *(*int32)(unsafe.Add(a,_consts[24]))
if az==0{goto b
}
h=1
goto d
s:A= *_i32(a,uint32(l1))
ap=int32(*_u8(a,uint32(A)+16))
b=A+8
B=ap
goto t
W:E=6
goto X
V:h=1
goto d
T:s= *_i32(a,uint32(c)+4)
if s&32!=0{goto Y
}
if s&64==0{goto Z
}
aa:aI=int32(*_u8(a,uint32(b)+8))
if aI==7{goto k
}
e=c
goto f
Y:h=1
goto d
Z: *_i32(a,uint32(c)+4)=s|32
goto aa
P:i=k
goto S
Q:aN= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aN-1
aO= *_i32(a,uint32(b))
t=aO
goto R
N:aP= *_i32(a,uint32(e)+8)
aQ= *_i32(a,uint32(e)+16)
o=aQ
J=I
ab:aR=int32(*_u8(a,uint32(o+8)))
switch aR{case 0:goto m
default:case 12:goto ac
}
n=o
e:bc=Fn4457(m,l0,n,l2,l3)
a=m.M
bd=m.ExcPending
if bd!=0{goto c
}
if bc==0{goto m
}
if e==c{goto n
}
aa= *_i32(a,uint32(e)+4)
if aa&64!=0{goto n
}
*_i32(a,uint32(e)+4)=aa& -97
n:y=1
if c==0{h=y
goto d
}
ab= *_i32(a,uint32(c)+4)
if ab&64!=0{h=y
goto d
}
*_i32(a,uint32(c)+4)=ab& -97
h=y
goto d
m:ac=J-1
if ac!=0{o=o+(32-aP<<2&16)
J=ac
goto ab
}
goto O
ac:d= *_i32(a,uint32(o))
aS=int32(*_u8(a,uint32(d)+8))
if aS!=10{n=d
goto e
}
aT= *_i32(a,uint32(d))
aU=int32(*_u8(a,uint32(aT)+16))
if aU!=6{n=d
goto e
}
l= *_i32(a,uint32(b))
aV=int32(*_u8(a,uint32(l)+15))
if aV&64!=0{goto ad
}
a4= *_i32(a,uint32(l)+16)
a5= *_i32(a,uint32(a4)+224)
S= *_i32(a,uint32(a5+(d-l-32)>>2))
if S!=0{x=S
goto ae
}
T= *_i32(a,uint32(l)+16)
U= *_i32(a,uint32(T)+124)
if U!=0{goto af
}
ag:Z=0
ah:w=Z
ai:if w==0{n=d
goto e
}
x=w
ae:a9= *_i32(a,uint32(x)+28)
if a9&33554431==0{n=d
goto e
}
ba= *_i32(a,uint32(d))
Fn12097(m,ba+24,x)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
n=d
goto e
ad:j=l
aj:u=(d-j-32)>>4
if u<0{goto o
}
K= *_i32(a,uint32(j)+16)
aW= *_i32(a,uint32(K)+24)
if aW<=u{goto o
}
aX= *_i32(a,uint32(K)+224)
L= *_i32(a,uint32(aX+u<<2))
if L==0{R=j
goto p
}
q=L
g:w=q
goto ai
p:a3=Fn13597(m,R,d)
a=m.M
q=a3
goto g
ak:a1= *_i32(a,uint32(p)+16)
a2= *_i32(a,uint32(a1)+224)
Q= *_i32(a,uint32(a2+(d-p-32)>>2))
if Q!=0{q=Q
goto g
}
R=p
goto p
o:N=0
v= *_i32(a,uint32(j)+12)
if v<N{q=N
goto g
}
if 1073741824<=uint32(v){goto al
}
p=j
P=v
am:if P&1073741824!=0{j=p
goto aj
}
goto ak
al:bk=int64(*_u32(a,uint32(j)+8))
aY=Fn13327(m,28089768,bk)
a=m.M
aZ= *_i32(a,uint32(aY))
O= *_i32(a,uint32(aZ))
a0= *_i32(a,uint32(O)+12)
p=O
P=a0
goto am
af:a6= *_i32(a,uint32(T)+120)
r=a6
V=U<<5
an:a7=int32(*_u8(a,uint32(r+8)))
if a7!=0{goto ao
}
ap:X=32
Y=V-X
if Y!=0{r=r+X
V=Y
goto an
}
goto ag
ao:W= *_i32(a,uint32(r))
a8= *_i32(a,uint32(W))
if a8==d-l{Z=W
goto ah
}
goto ap
y:ai=8787396
goto L
F:base.Wasm_trap_unreachable()
for{}
K:f=8524527
goto a
J:f=9023364
goto a
I:f=9017202
goto a
C:f=8423666
goto a
H:f=8952703
goto a
G:f=8952984
goto a
E:f=8987399
goto a
B:f=8850815
goto a
A:f=8524692
goto a
z:f=8482294
goto a
D:bf= *_i32(a,uint32(ag))
bg= *_i32(a,uint32(bf)+16)
bh= *_i32(a,uint32(bg)+4)
f=bh+20
goto a
w:af= *_i32(a,uint32(b))
be=int32(*_u8(a,uint32(af)+16))
ag=af+8
ah=be
goto x
}
func Fn4510(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,h,c,V,W,X,v,w,p,d,i,x,y,e,f,z int32
var A,B,Y,Z,q,r,aa,ab,ac,ad,ae,af,ag,ah,j,ai int32
var b,C,aj,ak,al,am,an,D,ao,ap,aq,ar,as,k,at,E int32
var F,g,G,s,t,H,au,I,J,av,aw,n,K,L,N,O int32
var o,ax,ay,az,P,aA,Q,u,R,S,aB int32
var T,U,aC int64
l=0
h=m.G0
c=h+ -64
m.G0=c
*_i32(a,uint32(c)+44)=l
*_i32(a,uint32(c)+40)=l
V= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(h+-32))=h+ -20
*_i32(a,uint32(h+-28))=h+ -24
*_i32(a,uint32(c)+16)=h+ -4
*_i32(a,uint32(c)+20)=h+ -8
*_i32(a,uint32(c)+24)=h+ -12
*_i32(a,uint32(c)+28)=h+ -16
W=Fn11538(m,V,9599862,h+-48)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if W== -1{goto c
}
v= *_i32(a,uint32(c)+44)
if v!=0{goto g
}
B= *(*int32)(unsafe.Add(a,_consts[25]))
Y= *_i32(a,uint32(B)+108)
Z= *_i32(a,uint32(B)+104)
q=Y
r=Z
e:aa= *_i32(a,uint32(c)+52)
ab= *_i32(a,uint32(c)+48)
ac= *(*int32)(unsafe.Add(a,_consts[25]))
ad= *_i32(a,uint32(ac)+8)
ae=Fn4448(m,aa,ab,ad)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae==0{goto h
}
ag= *_i32(a,uint32(c)+60)
ah= *_i32(a,uint32(c)+56)
j=Fn4502(m,ag,ah,r,q)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if j==0{goto i
}
b=Fn38022(m,36)
a=m.M
if b!=0{goto j
}
k:D=0
*_i32(a,uint32(b)+12)=D
*_i32(a,uint32(b)+32)=D
*_i64(a,uint32(b)+24)=0
ao= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b))=ao
ap= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+4)=ap
aq= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+8)=aq
ar= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+16)=ar
as= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+20)=as
T= *(*int64)(unsafe.Add(a,_consts[31]))
if uint64(T-1)<=4294967293{goto l
}
m:U= *(*int64)(unsafe.Add(a,_consts[32]))
if uint64(U-1)<=4294967293{goto n
}
o:k= *_i32(a,uint32(c)+52)
at= *_i32(a,uint32(c)+48)
E=k+at
F=m.G0
g=F+ -64
m.G0=g
G=0
*_i32(a,uint32(b)+24)=G
s= *_i32(a,uint32(j)+388)
if s==G{goto d
}
t= *_i32(a,uint32(s)+12)
if t==0{goto d
}
H= *_i32(a,uint32(b)+32)
if t<=H{goto p
}
I=t<<6
J= *_i32(a,uint32(b)+28)
if J!=0{goto q
}
aw=Fn38022(m,I)
a=m.M
n=aw
r:if n==0{goto s
}
*_i32(a,uint32(b)+28)=n
K= *_i32(a,uint32(s)+12)
*_i32(a,uint32(b)+32)=K
L=n
N=K
t:O=N<<6
if O==0{goto d
}
base.MemoryFill(m,L,int32(0),O)
d:o=0
*_i32(a,uint32(g)+4)=o
*_i32(a,uint32(g)+24)=k
*_i32(a,uint32(g)+16)=o
*_i32(a,uint32(g)+56)=o
*_i32(a,uint32(g)+40)=o
*_i32(a,uint32(g)+48)= -1
*_i32(a,uint32(g)+60)=k
ax= *_i32(a,uint32(j)+72)
*_i32(a,uint32(g)+12)=ax
*_i32(a,uint32(g)+44)=b
ay= *_i32(a,uint32(b))
*_i32(a,uint32(g)+28)=ay
aC= *_i64(a,uint32(b)+4)
*_i64(a,uint32(g)+32)=aC
az= *_i32(a,uint32(j)+28)
*_i32(a,uint32(g)+20)=az<<1+2
P=Fn36227(m,j,k,E,E,k,F+-60)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
Q= *_i32(a,uint32(g)+4)
if Q==0{u=P
goto f
}
Fn38023(m,Q)
a=m.M
u=P
f:m.G0=g- -64
if b!=0{goto u
}
v:if 0<=u{goto w
}
S=2
x: *_i32(a,uint32(l1)+8)=S
c:m.G0=c- -64
return
b:return
y: *_i32(a,uint32(c))=base.I32_extend8_s(y)
Fn13880(m,9030429,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto c
g:w= *_i32(a,uint32(c)+40)
if w==0{goto z
}
p=v
d=l
i=27933704
x=w
A:y=int32(*_u8(a,uint32(p)))
switch y-98{case 0:goto B
case 1:goto C
case 2:goto D
default:goto y
case 5:goto E
case 7:goto F
case 8:e=27934020
f=d
goto a
case 10:goto G
case 11:goto H
case 12:goto I
case 14:goto J
case 16:goto K
case 17:goto L
case 19:goto M
case 22:goto N
case 24:goto O
}
z:q=27933704
r=l
goto e
P:q=e
r=f
goto e
a:z=1
A=x-z
if A!=0{p=p+z
d=f
i=e
x=A
goto A
}
goto P
D:e=27933860
f=d
goto a
B:e=27933820
f=d
goto a
O:e=27934060
f=d
goto a
K:e=27933704
f=d
goto a
C:e=27933900
f=d
goto a
E:e=27933940
f=d
goto a
M:e=27933980
f=d
goto a
I:e=i
f=d|32
goto a
G:e=i
f=d|16
goto a
J:e=i
f=d|12
goto a
L:e=i
f=d|8
goto a
H:e=i
f=d|4
goto a
N:e=i
f=d|2
goto a
F:e=i
f=d|1
goto a
h: *_i32(a,uint32(l1)+8)=2
goto c
i: *_i32(a,uint32(l1)+8)=2
goto c
j:C=0
*_i32(a,uint32(b)+12)=C
*_i32(a,uint32(b)+32)=C
*_i64(a,uint32(b)+24)=0
aj= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(b))=aj
ak= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+4)=ak
al= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+8)=al
am= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+16)=am
an= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(b)+20)=an
goto k
l: *_u32(a,uint32(b))=uint32(T)
goto m
n: *_u32(a,uint32(b)+4)=uint32(U)
goto o
p:au= *_i32(a,uint32(b)+28)
L=au
N=H
goto t
q:av=Fn38025(m,J,I)
a=m.M
n=av
goto r
s:u= -5
goto f
u:R= *_i32(a,uint32(b)+28)
if R!=0{goto Q
}
R:Fn38023(m,b)
a=m.M
goto v
Q:Fn38023(m,R)
a=m.M
goto R
w:S=3
goto x
}
func Fn5324(m*base.Module,l0 int32,l1 int32){a:=m.M
var a7,a8,a9,b,ba,y,bb,ao,z,ap,h,i,aq,bc,bd,ar int32
var A,as,B,e,j,C,be,bf,bg,bh,at,bi,bj,bk,bl,D int32
var bm,au,E,av,k,l,aw,bn,bo,ax,F,ay,G,n,bp,bq int32
var br,f,bs,az,bt,H,aA,bu,I,bv,o,aB,bw,c,bx,aC int32
var by,bz,p,aD,bA,J,bB,q,K,bC,L,N,O,aE,aF,aG int32
var P,aH,Q,bD,aI,bE,aJ,bF,r,aK,bG,aL,d,s,bH,t int32
var R,bI,S,T,U,aM,aN,aO,V,aP,W,bJ,bK,g,u,bL int32
var v,X,bM,Y,Z,aa,aQ,aR,aS,ab,aT,ac,bN,aU,aV,aW int32
var ad,aX,bO,bP,w,aY,bQ,ae,bR,x,af,bS,ag,ah,ai,aZ int32
var a0,a1,aj,a2,ak,bT,a3,bU,bV,bW,al,a4,bX,bY int32
var a5,bZ,b0,am,b1,a6,b2,b3,an,b4 int64
_,_,_,_,_,_=ba,bj,bl,bU,bZ,b2
a7=m.G0
a8=m.G4
if a7-a8<65536{goto r
}
a9=m.G0
b=a9-32
m.G0=b
ba=27990776
a5= *_i64(a,uint32(l0)+8)
if a5==0{goto s
}
am=a5
t:y= *(*int32)(unsafe.Add(a,_consts[33]))
bb= *(*int32)(unsafe.Add(a,_consts[34]))
ao= *_i32(a,uint32(y+(bb|base.I32_wrap_i64(am))<<2))
if ao== -1{goto u
}
z=ao+y
ap= *_i32(a,uint32(z)+24)
if ap==l0{B=z
goto i
}
h=z
i=ap
v:b1= *_i64(a,uint32(h)+16)
if b1!=am{goto g
}
if i==0{goto g
}
aq= *_i32(a,uint32(i)+16)
bc= *_i32(a,uint32(l0)+16)
if aq!=bc{goto g
}
bd=Fn37983(m,i+20,l0+20,aq)
a=m.M
if bd==0{B=h
goto i
}
g:ar= *_i32(a,uint32(h)+12)
if ar== -1{goto w
}
A=ar+y
as= *_i32(a,uint32(A)+24)
if as!=l0{h=A
i=as
goto v
}
B=A
i:e=B
j:if e!=0{goto x
}
bl=27990608
a6= *_i64(a,uint32(l0)+8)
if a6==0{goto y
}
an=a6
z:D= *(*int32)(unsafe.Add(a,_consts[35]))
bm= *(*int32)(unsafe.Add(a,_consts[36]))
au= *_i32(a,uint32(D+(bm|base.I32_wrap_i64(an))<<2))
if au== -1{goto A
}
E=au+D
av= *_i32(a,uint32(E)+24)
if av==l0{G=E
goto k
}
k=E
l=av
B:b4= *_i64(a,uint32(k)+16)
if b4!=an{goto h
}
if l==0{goto h
}
aw= *_i32(a,uint32(l)+16)
bn= *_i32(a,uint32(l0)+16)
if aw!=bn{goto h
}
bo=Fn37983(m,l+20,l0+20,aw)
a=m.M
if bo==0{G=k
goto k
}
h:ax= *_i32(a,uint32(k)+12)
if ax== -1{goto C
}
F=ax+D
ay= *_i32(a,uint32(F)+24)
if ay!=l0{k=F
l=ay
goto B
}
G=F
k:n=G
l:if n==0{goto m
}
bp= *_i32(a,uint32(n))
bq=Fn13254(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=bq
f=Fn11454(m,1048576)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=f- -1048576
az=16
*_i32(a,uint32(f))=f+az
*_i32(a,uint32(b)+12)=f
Fn5325(m,b+12,bp,b+az)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[37]))
aA= *_i32(a,uint32(H)+20)
if aA!=0{goto D
}
E:ad= *(*int32)(unsafe.Add(a,_consts[38]))
aX= *_i32(a,uint32(ad)+20)
if aX!=0{goto F
}
G:bU=Fn13286(m,27990776,l0,b+16)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+12)
al=bW
H:a4= *_i32(a,uint32(al)+8)
Fn11415(m,al)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if a4!=0{al=a4
goto H
}
Fn5324(m,l0,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
m:m.G0=b+32
return
r:base.Wasm_trap_unreachable()
for{}
s:bZ=Fn13772(m,l0)
a=m.M
b0= *_i64(a,uint32(l0)+8)
am=b0
goto t
u:e=0
goto j
w:e=0
goto j
x:j= *_i32(a,uint32(e))
C= *_i32(a,uint32(e)+8)
if C&255==7{goto I
}
if C&65280!=0{goto J
}
K: *_i32(a,uint32(b)+16)=j
bh= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+20)=bh
at=C
L: *_i32(a,uint32(b)+24)=at
bi= *_i32(a,uint32(l1))
bj=Fn13286(m,bi,l0,b+16)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto m
I:be=Fn13279(m,j)
a=m.M
bf=m.ExcPending
if bf==0{*_i32(a,uint32(b)+16)=be
at=775
goto L
}
a:return
J:bg= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bg+1
goto K
y:b2=Fn13772(m,l0)
a=m.M
b3= *_i64(a,uint32(l0)+8)
an=b3
goto z
A:n=0
goto l
C:n=0
goto l
D:bu= *_i32(a,uint32(H)+8)
I=l0+20
bv= *_i32(a,uint32(H)+16)
o=bv
aB=aA
M:bw=int32(*_u8(a,uint32(o)+8))
if bw==0{goto f
}
c= *_i32(a,uint32(o))
bx=int32(*_u8(a,uint32(c)))
if bx!=2{goto f
}
aC= *_i32(a,uint32(c)+68)
if aC!=0{goto N
}
O:bE= *_i32(a,uint32(c)+320)
if bE==0{goto f
}
aJ= *_i32(a,uint32(c)+124)
if aJ==0{goto f
}
bF= *_i32(a,uint32(c)+120)
r=bF
aK=aJ<<5
P:bG=int32(*_u8(a,uint32(r+8)))
if bG==0{goto b
}
aL= *_i32(a,uint32(r))
d= *_i32(a,uint32(aL)+36)
if d==0{goto b
}
s= *_i32(a,uint32(d))
if s==0{g=d
goto c
}
bH=int32(*_u8(a,uint32(s)))
if bH!=2{g=d
goto c
}
t= *_i32(a,uint32(s)+104)
if t==0{g=d
goto c
}
if l0!=t{goto Q
}
R:Fn5325(m,b+12,s,b+16)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(aL)+36)
g=bK
c:u= *_i32(a,uint32(g)+4)
if u==0{goto b
}
bL=int32(*_u8(a,uint32(u)))
if bL!=2{goto b
}
v= *_i32(a,uint32(u)+104)
if v==0{goto b
}
if l0!=v{goto S
}
T:Fn5325(m,b+12,u,b+16)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
b:aU=32
aV=aK-aU
if aV!=0{r=r+aU
aK=aV
goto P
}
f:aW=aB-1
if aW!=0{o=o+(32-bu<<2&16)
aB=aW
goto M
}
goto E
N:by= *_i32(a,uint32(c)+56)
bz= *_i32(a,uint32(c)+64)
p=bz
aD=aC
U:bA=int32(*_u8(a,uint32(p+8)))
if bA==0{goto d
}
J= *_i32(a,uint32(p))
bB=int32(*_u8(a,uint32(J)))
if bB!=2{goto d
}
q= *_i32(a,uint32(J)+104)
if q==0{goto d
}
if l0!=q{goto V
}
W:Fn5325(m,b+12,J,b+16)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
d:aI=aD-1
if aI!=0{p=p+(32-by<<2&16)
aD=aI
goto U
}
goto O
V:K= *_i32(a,uint32(l0)+16)
bC= *_i32(a,uint32(q)+16)
if K!=bC{goto d
}
L=0
if K==L{Q=L
goto n
}
N=I
O=q+20
aE=K
X:aF=int32(*_u8(a,uint32(N)))
aG=int32(*_u8(a,uint32(O)))
if aF==aG{goto Y
}
Q=aF-aG
n:if Q!=0{goto d
}
goto W
Y:P=1
aH=aE-P
if aH!=0{N=N+P
O=O+P
aE=aH
goto X
}
Q=L
goto n
Q:R= *_i32(a,uint32(l0)+16)
bI= *_i32(a,uint32(t)+16)
if R!=bI{g=d
goto c
}
S=0
if R==S{W=S
goto o
}
T=I
U=t+20
aM=R
Z:aN=int32(*_u8(a,uint32(T)))
aO=int32(*_u8(a,uint32(U)))
if aN==aO{goto aa
}
W=aN-aO
o:if W!=0{g=d
goto c
}
goto R
aa:V=1
aP=aM-V
if aP!=0{T=T+V
U=U+V
aM=aP
goto Z
}
W=S
goto o
S:X= *_i32(a,uint32(l0)+16)
bM= *_i32(a,uint32(v)+16)
if X!=bM{goto b
}
Y=0
if X==Y{ac=Y
goto p
}
Z=I
aa=v+20
aQ=X
ab:aR=int32(*_u8(a,uint32(Z)))
aS=int32(*_u8(a,uint32(aa)))
if aR==aS{goto ac
}
ac=aR-aS
p:if ac!=0{goto b
}
goto T
ac:ab=1
aT=aQ-ab
if aT!=0{Z=Z+ab
aa=aa+ab
aQ=aT
goto ab
}
ac=Y
goto p
F:bO= *_i32(a,uint32(ad)+8)
bP= *_i32(a,uint32(ad)+16)
w=bP
aY=aX
ad:bQ=int32(*_u8(a,uint32(w+8)))
if bQ==0{goto e
}
ae= *_i32(a,uint32(w))
bR=int32(*_u8(a,uint32(ae)))
if bR!=2{goto e
}
x= *_i32(a,uint32(ae)+104)
if x==0{goto e
}
if l0!=x{goto ae
}
af:Fn5325(m,b+12,ae,b+16)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
e:a3=aY-1
if a3!=0{w=w+(32-bO<<2&16)
aY=a3
goto ad
}
goto G
ae:af= *_i32(a,uint32(l0)+16)
bS= *_i32(a,uint32(x)+16)
if af!=bS{goto e
}
ag=0
if af==ag{ak=ag
goto q
}
ah=l0+20
ai=x+20
aZ=af
ag:a0=int32(*_u8(a,uint32(ah)))
a1=int32(*_u8(a,uint32(ai)))
if a0==a1{goto ah
}
ak=a0-a1
q:if ak!=0{goto e
}
goto af
ah:aj=1
a2=aZ-aj
if a2!=0{ah=ah+aj
ai=ai+aj
aZ=a2
goto ag
}
ak=ag
goto q
}
func Fn5671(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,h,aq,G,ar,i,as,j,d,at,au,k,av,H,aw,r int32
var s,I,J,K,l,L,n,N,ax,t,ay,az,aA,u,aB,aC int32
var O,aD,aE,P,Q,aF,aG,aH,b,R,aI,v,aJ,aK,g,aL int32
var aM,S,aN,T,aO,aP,U,aQ,aR,c,aS,V,e,w,aT,aU int32
var W,x,y,X,o,aV,Y,aW,Z,aX,aY,aZ,aa,z,A,ab int32
var p,a0,ac,a1,ad,a2,a3,a4,ae,a5,B,a6,a7,af,C,D int32
var ag,q,a8,ah,a9,ai,ba,E,bb,aj,bc,f,ak,al,am,an int32
var bd,be,bf,ao,bg,F int32
ap=m.G0
h=ap-16
m.G0=h
aq= *_i32(a,uint32(l0)+28)
if aq!=3{goto o
}
j=l0+48
d= *(*int32)(unsafe.Add(a,_consts[39]))
at=int32(*_u8(a,uint32(l0)+56))
if at==8{goto p
}
t=d
q:if t==0{goto r
}
az= *_i32(a,uint32(t)+4)
Fn11503(m,3,1,az+20,0,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=h+16
return
o:G=3
Fn11502(m,G,G)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
as=m.ExcPending
if as==0{goto b
}
a:return
f:u=l0- -64
aB=int32(*_u8(a,uint32(l0)+72))
if aB==6{goto s
}
O=Fn11520(m,u,2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if O!=0{P=O
goto j
}
Fn11503(m,9,2,0,4,u)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
p:if d==0{goto f
}
au= *_i32(a,uint32(j))
k= *_i32(a,uint32(au)+16)
if k==d{goto f
}
av=int32(*_u8(a,uint32(d)+16))
if av&1!=0{goto t
}
K=k
u:l= *_i32(a,uint32(K)+8)
L=base.B2i32(l==d)
if l==d{n=L
goto g
}
if l!=0{K=l
goto u
}
n=L
g:N=n
v:if N!=0{goto f
}
ax= *(*int32)(unsafe.Add(a,_consts[39]))
t=ax
goto q
t:H= *_i32(a,uint32(k)+312)
if H==0{goto w
}
aw= *_i32(a,uint32(k)+328)
r=aw
s=H-1
x:I= *_i32(a,uint32(r))
J=base.B2i32(I==d)
if I==d{n=J
goto g
}
if s!=0{r=r+4
s=s-1
goto x
}
n=J
goto g
w:N=0
goto v
r:Fn11503(m,9,1,0,18,j)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
j:Q=l0+80
aF=int32(*_u8(a,uint32(l0)+88))
if aF!=7{goto y
}
aH= *_i32(a,uint32(j))
b= *_i32(a,uint32(aH-16))
if b==0{goto z
}
v=0
if b==v{g=v
goto k
}
aJ= *_i32(a,uint32(b)+256)
if aJ==1{g=v
goto k
}
aK=int32(*_u8(a,uint32(b)+275))
g=aK
k:if g!=0{goto l
}
aL=Fn36676(m,b,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!= -1{goto l
}
S=0
Fn10898(m,S,8,8971395,S)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
s:aC= *_i32(a,uint32(u))
P=aC
goto j
y:Fn11503(m,9,3,0,6,Q)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
z:R=0
Fn13876(m,R,9048978,R)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
l:T=Fn36648(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if T!=0{goto A
}
B:aR= *_i32(a,uint32(Q))
c=Fn5600(m,aR,h+12)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if c==0{goto b
}
V=P+20
e= *_i32(a,uint32(h)+12)
w=0
aT=Fn36640(m,b,V,e,w,c,w,w)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto C
}
if g!=0{goto D
}
a3=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if a3&2==0{goto m
}
if b==0{goto E
}
a4= *_i32(a,uint32(b)+256)
ae=a4
F:if ae==0{goto m
}
Fn36614(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
m:B=0
a6=Fn36640(m,b,V,e,B,c,B,B)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=0{goto h
}
if e!=0{goto G
}
H:Fn11415(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
A:Fn36628(m,T)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
U=0
Fn10898(m,U,8,9293986,U)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto B
i:switch F+1{case 0:goto I
case 1:goto J
default:}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
h:E=Fn36678(m,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
switch E+1{case 0:goto K
case 1:goto n
default:}
aj=10000
bc=m.G0
f=bc-16
m.G0=f
*_i32(a,uint32(f)+12)=0
ak=1000000
al=base.I32_div_u_s(aj,ak)
*_i64(a,uint32(f))=base.I64_extend_i32_u(al)
*_i32(a,uint32(f)+8)=(aj-al*ak)*1000
am=Fn37735(m,f)
a=m.M
if am!=0{goto L
}
M:m.G0=f+16
goto h
C:if e!=0{goto N
}
O:Fn11415(m,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if g==0{goto h
}
aY=Fn36678(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
F=aY
goto i
N:W=e
x=c
P:y= *_i32(a,uint32(x))
if y==0{goto c
}
X= *_i32(a,uint32(y-16))
if X&64!=0{goto c
}
o=y-20
aV= *_i32(a,uint32(o))
Y=aV-1
*_i32(a,uint32(o))=Y
if Y!=0{goto c
}
if X&128!=0{goto Q
}
Fn11415(m,o)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:Z=W-1
if Z!=0{W=Z
x=x+4
goto P
}
goto O
Q:Fn38023(m,o)
a=m.M
goto c
D:if e!=0{goto R
}
S:Fn11415(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
R:aa=e
z=c
T:A= *_i32(a,uint32(z))
if A==0{goto d
}
ab= *_i32(a,uint32(A-16))
if ab&64!=0{goto d
}
p=A-20
a0= *_i32(a,uint32(p))
ac=a0-1
*_i32(a,uint32(p))=ac
if ac!=0{goto d
}
if ab&128!=0{goto U
}
Fn11415(m,p)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d:ad=aa-1
if ad!=0{aa=ad
z=z+4
goto T
}
goto S
U:Fn38023(m,p)
a=m.M
goto d
E:ae=1
goto F
G:af=e
C=c
V:D= *_i32(a,uint32(C))
if D==0{goto e
}
ag= *_i32(a,uint32(D-16))
if ag&64!=0{goto e
}
q=D-20
a8= *_i32(a,uint32(q))
ah=a8-1
*_i32(a,uint32(q))=ah
if ah!=0{goto e
}
if ag&128!=0{goto W
}
Fn11415(m,q)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
e:ai=af-1
if ai!=0{af=ai
C=C+4
goto V
}
goto H
W:Fn38023(m,q)
a=m.M
goto e
n:be=Fn36676(m,b,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{F=E
goto i
}
ao=0
Fn10898(m,ao,8,8971465,ao)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
F=E
goto i
K:an=0
Fn10898(m,an,8,8671022,an)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto n
L: *(*int32)(unsafe.Add(a,_consts[41]))=am
goto M
I: *_i32(a,uint32(l1)+8)=2
goto b
J: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn7921(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,H,I,J,K,L,N,O,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,p,d,ah,g int32
var q,ai,r,n,s,h,aj,c,ak,al,t,u,i,am,an,ao int32
var ap,aq,ar int32
var as,at,au,av,aw,v,w,o,x,j,y,e,z,A,f,B int64
var k,C,D,E,l int64
_=ao
F=m.G0
b=F-112
m.G0=b
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+56))=b+88
*_i32(a,uint32(b+52))=b+80
*_i32(a,uint32(b+48))=b+72
*_i32(a,uint32(b)+44)=b+108
*_i32(a,uint32(b)+40)=b+76
*_i32(a,uint32(b)+36)=b+104
*_i32(a,uint32(b)+32)=b+96
H=Fn11538(m,G,8794240,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H== -1{goto f
}
as= *_i64(a,uint32(b)+96)
if uint64(as-4294967271)<=18446744069414584345{goto g
}
at= *_i64(a,uint32(b)+80)
if at<=0{goto h
}
au= *_i64(a,uint32(b)+88)
if uint64(au-4294967296)<=18446744069414584320{goto i
}
V= *_i32(a,uint32(b)+76)
if V==0{goto j
}
k:X= *_i32(a,uint32(b)+72)
if X!=32{goto l
}
av= *_i64(a,uint32(b)+80)
if av<=524287{goto m
}
aw= *_i64(a,uint32(b)+88)
if aw<=16777215{goto n
}
p= *_i32(a,uint32(b)+96)
d=Fn11462(m,(p+28)&-8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(d)+16)=p
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
g=d+20
q= *_i32(a,uint32(b)+104)
v=int64(*_u32(a,uint32(b)+76))
ai= *_i32(a,uint32(b)+108)
w= *_i64(a,uint32(b)+80)
r= *_i32(a,uint32(b)+88)
o= *_i64(a,uint32(b)+96)
n=base.I32_wrap_i64(o)
if n!=0{goto o
}
p:if 4294967296<=uint64(o|v){goto q
}
if 16<=uint64(o){goto r
}
*(*int32)(unsafe.Add(a,_consts[41]))=28
i= -1
c:if i!=0{goto s
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
aq= *_i32(a,uint32(b)+96)
ar=0
*_u8(a,uint32(g+aq))=uint8(ar)
b:m.G0=b+112
return
a:return
f:J= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:Fn11511(m,1,9435437,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
h:Fn11511(m,4,9435437,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
i:Fn11511(m,5,9435437,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
j:Fn13870(m,2,8998563,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto k
l:Fn11511(m,3,8839343,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
m: *_i32(a,uint32(b))=524288
Fn11511(m,4,9098386,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
n: *_i32(a,uint32(b)+16)=16777216
Fn11511(m,5,9098386,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *(*int32)(unsafe.Add(a,_consts[22]))
Fn7880(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
o:base.MemoryFill(m,g,int32(0),n)
goto p
q: *(*int32)(unsafe.Add(a,_consts[41]))=22
i= -1
goto c
r:x=32768
if uint64(w)<=uint64(x){goto t
}
j=w
u:if uint64(base.I64_extend_i32_u(int32(uint32(r)>>5)))<=uint64(j){goto v
}
A=int64(uint64(j)>>6)
f=2
w:if int64(uint64(A)>>(uint(f-1)%64))==0{goto x
}
s=1
if int64(uint64(A)>>(uint(f)%64))==0{l=f
h=s
goto d
}
B=f+2
if B!=64{f=B
goto w
}
l=63
h=s
d:if g==q{goto y
}
aj=m.G0
c=aj-16
m.G0=c
*_i64(a,uint32(c+4))=0
*_i32(a,uint32(c+12))=0
ak=Fn37055(m,c+4,q,base.I32_wrap_i64(v),ai,32,int64(1)<<(uint(l)%64),8,h,g,n)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
t=c+4
u= *_i32(a,uint32(t))
if u!=0{goto z
}
A: *_i64(a,uint32(t))=0
*_i32(a,uint32(c+12))=0
m.G0=c+16
i=ak
goto c
x:l=f-1
h=1
goto d
e:C=1073741823
D=int64(uint64(int64(uint64(j)>>2))>>(uint(k)%64))
if uint64(C)<=uint64(D){goto B
}
E=D
C:l=k
h=int32(uint32(base.I32_wrap_i64(E))>>3)
goto d
D:k=e-1
goto e
t:j=x
goto u
v:y=base.I64_extend_i32_u(int32(uint32(r)>>11))
e=2
E:if int64(uint64(y)>>(uint(e-1)%64))==0{goto D
}
if int64(uint64(y)>>(uint(e)%64))==0{k=e
goto e
}
z=e+2
if z!=64{e=z
goto E
}
k=63
goto e
B:E=C
goto C
y: *(*int32)(unsafe.Add(a,_consts[41]))=28
i= -1
goto c
z:Fn38023(m,u)
a=m.M
goto A
s:Fn11415(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[42]))
ao=Fn11970(m,an,8647430,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
goto b
}
func Fn8025(m*base.Module,l0 int32,l1 int32){a:=m.M
var at,au,av,b,aw,ax,ay,K,t,u,az,L,N,v,aA,O int32
var h,aB,P,Q,R,S,aC,w,x,y,aD,aE,T,U,aF,aG int32
var aH,d,i,z,aI,aJ,aK,V,W,aL,j,A,c,aM,X,Y int32
var Z,p,aN,aa,g,aO,aP,ab,aQ,k,e,B,l,aR,q,aS int32
var ac,aT,aU,aV,aW,ad,C,aX,ae,aY,f,af,aZ,a0,a1,a2 int32
var a3,a4,n,a5,a6,ag,a7,ah,a8,a9,ba,bb,bc,ai,D,bd int32
var aj,E,ak,r,s,al,be,bf,am,F,an,G,H,I,bg,ao int32
var bh,ap,bi,aq,bj,ar,bk int32
var o,as,bl,bm,J,bn int64
_,_=aV,bl
at=m.G0
au=m.G4
if at-au<65536{goto k
}
av=m.G0
b=av-96
m.G0=b
*_i32(a,uint32(b)+16)=0
aw= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+20
*_i32(a,uint32(b)+4)=b+16
ax=Fn11538(m,aw,9602879,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax== -1{goto b
}
K= *_i32(a,uint32(b)+16)
if K!=0{u=K
goto f
}
t= *(*int32)(unsafe.Add(a,_consts[43]))
*_i32(a,uint32(b)+16)=t
if t!=0{u=t
goto f
}
L=9
N=8693462
l:v= *_i32(a,uint32(b)+20)
aA=int32(*_u8(a,uint32(v)+20))
if aA==92{goto m
}
aG=Fn13712(m,v,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d=aG
n:i=N
z=L
o:aI=int32(*_u8(a,uint32(i)))
if aI==0{goto c
}
aJ= *(*int32)(unsafe.Add(a,_consts[22]))
if aJ!=0{goto c
}
aK= *_i32(a,uint32(d)+16)
V=44
W=Fn37989(m,i,V)
a=m.M
aL=int32(*_u8(a,uint32(W)))
if aL==V{goto p
}
j=0
q:if j!=0{goto r
}
A=z
s:c=Fn13785(m,d+20,aK,i,A)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
X=c+20
Y= *_i32(a,uint32(c)+16)
Z=Fn37982(m,X,92,Y)
a=m.M
if Z!=0{goto t
}
u:g=b+40
o=0
*_i64(a,uint32(g)+32)=o
*_i64(a,uint32(g)+24)=o
*_i64(a,uint32(g)+16)=o
*_i64(a,uint32(g)+8)=o
*_i64(a,uint32(g))=o
aO=int32(*_u8(a,uint32(c)+4))
if aO&64==0{goto v
}
w: *_i32(a,uint32(g)+20)=c
ab=0
aQ=m.G0
k=aQ-16
m.G0=k
e=b+40
B= *_i32(a,uint32(e)+20)
*_i32(a,uint32(k)+12)=B
l=Fn11241(m,B+20,9137603,65665,k+12,ab)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if l==0{goto x
}
*_i64(a,uint32(e)+28)=0
q=0
*_i32(a,uint32(e)+36)=q
*_i32(a,uint32(e)+20)=B
aS= *_i32(a,uint32(k)+12)
*_i32(a,uint32(e)+24)=aS
*_i32(a,uint32(e)+12)=8447
*_i32(a,uint32(e)+8)=8448
*_i32(a,uint32(e))=l
*_i32(a,uint32(e)+16)=8449
*_i32(a,uint32(e)+4)=q
ac=2
*_u8(a,uint32(e)+28)=uint8(ac)
aT=int32(*_u16(a,uint32(l)+80))
aU=aT|16
*_u16(a,uint32(l)+80)=uint16(aU)
aV=Fn11214(m,l,ac,q,q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ad=ab
y:m.G0=k+16
if ad!=0{I=0
goto g
}
C= *_i32(a,uint32(b)+64)
if C!=0{goto z
}
ae= *_i32(a,uint32(c)+4)
if ae&64==0{goto A
}
B: *_i32(a,uint32(b)+64)=c
f=c
af=ae
C:if af&64==0{goto D
}
E: *_i32(a,uint32(b)+88)=1
a0=Fn13284(m,28089272,f,b+80)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{goto F
}
n=0
G:a5=int32(*_u8(a,uint32(f)+4))
if a5&64!=0{goto h
}
a6= *_i32(a,uint32(f))
ag=a6-1
*_i32(a,uint32(f))=ag
if ag!=0{goto h
}
Fn11415(m,f)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
h:ah=0
if n==ah{I=ah
goto g
}
*_i32(a,uint32(b)+32)=0
a8= *(*int32)(unsafe.Add(a,_consts[44]))
Fn12113(m,n,b+24)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[44]))=a8
Fn13619(m,n)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn11415(m,n)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn13803(m,b+24)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
ai= *(*int32)(unsafe.Add(a,_consts[37]))
as= *_i64(a,uint32(d)+8)
if as==0{goto H
}
J=as
I:D= *_i32(a,uint32(ai)+16)
bd= *_i32(a,uint32(ai)+12)
aj= *_i32(a,uint32(D+(bd|base.I32_wrap_i64(J))<<2))
if aj== -1{goto J
}
E=aj+D
ak= *_i32(a,uint32(E)+24)
if ak==d{G=E
goto i
}
r=E
s=ak
K:bn= *_i64(a,uint32(r)+16)
if bn!=J{goto d
}
if s==0{goto d
}
al= *_i32(a,uint32(s)+16)
be= *_i32(a,uint32(d)+16)
if al!=be{goto d
}
bf=Fn37983(m,s+20,d+20,al)
a=m.M
if bf==0{G=r
goto i
}
d:am= *_i32(a,uint32(r)+12)
if am== -1{goto L
}
F=am+D
an= *_i32(a,uint32(F)+24)
if an!=d{r=F
s=an
goto K
}
G=F
i:H=G
j:I=base.B2i32(H!=0)
g:Fn13768(m,b+40)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ao= *_i32(a,uint32(c)+4)
if ao&64!=0{goto e
}
bh= *_i32(a,uint32(c))
ap=bh-1
*_i32(a,uint32(c))=ap
if ap!=0{goto e
}
if ao&128!=0{goto M
}
Fn11415(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e:if I!=0{goto c
}
if j!=0{i=j+1
z=z+(A^ -1)
goto o
}
c:aq= *_i32(a,uint32(d)+4)
if aq&64!=0{goto b
}
bj= *_i32(a,uint32(d))
ar=bj-1
*_i32(a,uint32(d))=ar
if ar!=0{goto b
}
if aq&128!=0{goto N
}
Fn11415(m,d)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
b:m.G0=b+96
return
k:base.Wasm_trap_unreachable()
for{}
a:return
f:az= *_i32(a,uint32(u)+16)
L=az
N=u+20
goto l
m:O= *_i32(a,uint32(v)+16)
h=Fn11462(m,(O+27)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
P=1
*_i32(a,uint32(h)+16)=O-P
*_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
Q=h+20
R= *_i32(a,uint32(b)+20)
S=R+21
aC= *_i32(a,uint32(R)+16)
w=aC-P
if w!=0{goto O
}
P:aF=0
*_u8(a,uint32(Q+w))=uint8(aF)
d=h
goto n
O:x=S
y=Q
Q:aD=int32(*_u8(a,uint32(x)))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[45])))
*_u8(a,uint32(y))=uint8(aE)
T=1
U=x+T
if uint32(U)<uint32(S+w){x=U
y=y+T
goto Q
}
goto P
p:j=W
goto q
r:A=j-i
goto s
t:p=Z
R:aN=47
*_u8(a,uint32(p))=uint8(aN)
aa=Fn37982(m,p,92,X+Y-p)
a=m.M
if aa!=0{p=aa
goto R
}
goto u
v:aP= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aP+1
goto w
x:ad= -1
goto y
z:aX= *_i32(a,uint32(C)+4)
f=C
af=aX
goto C
A:aY= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aY+1
goto B
D:aZ= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aZ+1
goto E
F:a2= *(*int32)(unsafe.Add(a,_consts[46]))
a3=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,b+40,8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
n=a3
goto G
H:bl=Fn13772(m,d)
a=m.M
bm= *_i64(a,uint32(d)+8)
J=bm
goto I
J:H=0
goto j
L:H=0
goto j
M:Fn38023(m,c)
a=m.M
goto e
N:Fn38023(m,d)
a=m.M
goto b
}
func Fn8392(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,e,O,P,c,Q,p,R,k,q,f,l,S,r,T,g int32
var U,V,W,X,h,Y,Z,aa,ab,b,ac,s,ad,ae,t,n int32
var af,ag,u,ah,ai,aj,v,ak,al,am,an,ao,w,ap,aq,ar int32
var x,as,y,z,at,au,o,av,aw,i,ax,ay,az,aA,d,aB int32
var aC,j,aD,A,aE,B,aF,aG,aH,C,aI,aJ,D,aK,aL,E int32
var aM,aN,F,G,aO,H,aP,aQ,I,aR,J,aS,K,aT,aU,L int32
var aV int32
var aW,aX,aY int64
N=m.G0
e=N-32
m.G0=e
*_i32(a,uint32(e)+28)=0
O= *_i32(a,uint32(l0)+28)
if O!=0{goto i
}
c= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(c-56))
if Q== -1{goto j
}
k=c-88
q=int32(*_u8(a,uint32(k)))
if q==0{goto k
}
f=c-96
l=c-48
S=int32(*_u8(a,uint32(l)))
if S&1!=0{goto l
}
switch q-6{case 0:goto m
case 1:goto n
default:}
aa=Fn13655(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b=aa
c:ac= *(*int32)(unsafe.Add(a,_consts[22]))
if ac!=0{goto b
}
s=c-24
ad= *_i32(a,uint32(s))
switch ad{case 0,5:goto o
case 1,2:goto p
case 3:goto q
case 4:goto r
default:}
d:aR=int32(*_u8(a,uint32(l)))
if aR&2!=0{goto s
}
t:aT=int32(*_u8(a,uint32(b)+4))
if aT&64!=0{goto b
}
aU= *_i32(a,uint32(b))
L=aU-1
*_i32(a,uint32(b))=L
if L!=0{goto b
}
Fn11415(m,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
b:m.G0=e+32
return
i:Fn11501(m)
a=m.M
P=m.ExcPending
if P==0{goto b
}
a:return
j:p=0
Fn13876(m,p,9057933,p)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
k: *_i32(a,uint32(l1)+8)=2
goto b
l:r=c-80
T=int32(*_u8(a,uint32(c-72)))
if T==6{goto u
}
W=Fn13655(m,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b=W
goto c
u:g= *_i32(a,uint32(r))
U=int32(*_u8(a,uint32(g)+4))
if U&64!=0{b=g
goto c
}
V= *_i32(a,uint32(g))
*_i32(a,uint32(g))=V+1
b=g
goto c
m:h= *_i32(a,uint32(f))
Y=int32(*_u8(a,uint32(h)+4))
if Y&64!=0{b=h
goto c
}
Z= *_i32(a,uint32(h))
*_i32(a,uint32(h))=Z+1
b=h
goto c
n: *_i32(a,uint32(l1)+8)=2
goto b
r:at= *_i32(a,uint32(c)+16)
au= *_i32(a,uint32(l0)+16)
o=Fn11640(m,at,au,8493277,11,1,e+8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=int32(*_u8(a,uint32(o)+8))
if aw==6{goto v
}
az=Fn13649(m,o)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d=az
g:aB= *_i32(a,uint32(c-32))
aC= *_i32(a,uint32(b)+16)
j=Fn705(m,aB,b,b+20,aC,d,-1,e+28)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if j==0{goto w
}
aJ=int32(*_u8(a,uint32(l)))
if aJ&1!=0{goto x
}
Fn13803(m,f)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(f))=j
aN= *_i32(a,uint32(j)+4)
if aN&64!=0{goto y
}
F=262
z: *_i32(a,uint32(k))=F
A:G= *_i32(a,uint32(d)+4)
if G&64!=0{goto e
}
aO= *_i32(a,uint32(d))
H=aO-1
*_i32(a,uint32(d))=H
if H!=0{goto e
}
if G&128!=0{goto B
}
Fn11415(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
e:aQ= *_i32(a,uint32(e)+28)
if aQ!=0{goto C
}
I=2
D: *_i32(a,uint32(l1)+8)=I
goto d
q:Fn13803(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(k))=0
aq= *_i32(a,uint32(c-32))
aY= *_i64(a,uint32(c-40))
Fn717(m,aq,b,f,-1,aY)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
x=2
as= *_i32(a,uint32(f))
y= *_i32(a,uint32(as)+24)
if uint32(y)<uint32(x){goto E
}
z=3
F: *_i32(a,uint32(l1)+8)=z
*_i32(a,uint32(e)+28)=y
goto d
p:Fn13803(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(k))=0
am= *_i32(a,uint32(c-32))
an= *_i32(a,uint32(s))
aW= *_i64(a,uint32(c-40))
Fn697(m,am,b,e+8,f,base.B2i32(an==2),aW,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
aX= *_i64(a,uint32(e)+8)
if 0<aX{goto G
}
w=2
H: *_i32(a,uint32(l1)+8)=w
goto d
o:ae= *_i32(a,uint32(c-32))
t= *_i32(a,uint32(ae))
n=Fn695(m,0,t)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if n==0{goto I
}
ag= *_i32(a,uint32(b)+16)
u=0
ah= *(*int32)(unsafe.Add(a,_consts[47]))
ai=Fn675(m,t,b+20,ag,u,u,n,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if 0<=ai{goto J
}
v=2
K: *_i32(a,uint32(l1)+8)=v
Fn696(m,n)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto d
I: *_i32(a,uint32(l1)+8)=2
goto b
J:v=3
goto K
G:w=3
goto H
E:z=x
goto F
v:i= *_i32(a,uint32(o))
ax=int32(*_u8(a,uint32(i)+4))
if ax&64!=0{d=i
goto g
}
ay= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ay+1
d=i
goto g
w:A= *_i32(a,uint32(d)+4)
if A&64!=0{goto f
}
aE= *_i32(a,uint32(d))
B=aE-1
*_i32(a,uint32(d))=B
if B!=0{goto f
}
if A&128!=0{goto L
}
Fn11415(m,d)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
f:aG=int32(*_u8(a,uint32(b)+4))
if aG&64!=0{goto h
}
aH= *_i32(a,uint32(b))
C=aH-1
*_i32(a,uint32(b))=C
if C!=0{goto h
}
Fn11415(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
goto b
L:Fn38023(m,d)
a=m.M
goto f
x:D=c-80
Fn13803(m,D)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(D))=j
aL= *_i32(a,uint32(j)+4)
if aL&64!=0{goto M
}
E=262
N: *_i32(a,uint32(c-72))=E
goto A
M:E=6
goto N
y:F=6
goto z
B:Fn38023(m,d)
a=m.M
goto e
C:I=3
goto D
s:J=3
aS=int32(*_u8(a,uint32(l1)+8))
if aS==J{goto O
}
K=J
P: *_i32(a,uint32(l1)+8)=K
goto t
O:K=2
goto P
}
func Fn9082(m*base.Module,l0 float64,l1 int32,l2 int32)float64{e:=m.M
var k,f,n,h,o,i,T,U,p,V int32
var l,q int64
var W,X,b,r,s,t,u,v,j,w,a,d,x,y,z,A float64
var B,C,D,E,F,G,H,I,J,K,L,N,O,P,Q,c float64
var R,S,g float64
_=T
k=m.G0
f=k+ -64
m.G0=f
l=base.I64_reinterpret_f64(l0)&9223372036854775807
q=9218868437227405312
if base.B2i32(l==0)|base.B2i32(l==q)|base.B2i32(uint64(q)<uint64(l))!=0{g=l0
goto b
}
if base.B2i32(l1==0)&base.F64_eq(l0,base.F64_trunc(l0))!=0{g=l0
goto b
}
n= -2147483647
if l1<=n{goto d
}
h=l1
e:o=h>>31
i=h^o-o
if 23<=uint32(i){goto f
}
X= *(*float64)(unsafe.Add(e,uint32(i<<3)+uint32(_consts[48])))
b=X
g:if base.F64_ge(l0,float64(0))!=0{goto h
}
if 0<l1{goto i
}
t=base.F64_div(l0,b)
j:u=base.F64_ceil(t)
v=u
j=base.F64_add(u,float64(-1))
k:if 0<l1{goto l
}
w=base.F64_mul(b,j)
m:if base.F64_eq(w,l0)!=0{goto n
}
a=v
o:if base.F64_ge(base.F64_abs(a),float64(1e+16))!=0{g=l0
goto b
}
d=base.F64_abs(l0)
switch l2-2{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:c=a
goto a
case 6:goto u
default:}
x=base.F64_add(a,base.F64_copysign(float64(0.5),a))
if 0<l1{goto v
}
y=base.F64_mul(b,x)
w:if base.F64_ge(d,base.F64_abs(y))==0{c=a
goto a
}
c=base.F64_add(a,base.F64_copysign(float64(1),a))
a:if uint32(i)<=22{goto x
}
*(*float64)(unsafe.Add(e,uint32(f)))=c
*(*int32)(unsafe.Add(e,uint32(f)+8))=0-h
T=Fn11088(m,k+-48,39,9091791,f)
e=m.M
U=m.ExcPending
if U!=0{goto c
}
p=0
*(*uint8)(unsafe.Add(e,uint32(f)+55))=uint8(p)
R=Fn13787(m,k+-48,p)
e=m.M
V=m.ExcPending
if V!=0{goto c
}
if uint64(base.I64_reinterpret_f64(R)<<1)<18437736874454810624{goto y
}
S=l0
z:g=S
b:m.G0=f- -64
return g
d:h=n
goto e
f:W=Fn37887(m,float64(10),base.F64_convert_i32_u(i))
e=m.M
b=W
goto g
h:if 0<l1{goto A
}
r=base.F64_div(l0,b)
B:s=base.F64_floor(r)
v=s
j=base.F64_add(s,float64(1))
goto k
A:r=base.F64_mul(l0,b)
goto B
i:t=base.F64_mul(l0,b)
goto j
l:w=base.F64_div(j,b)
goto m
n:a=j
goto o
r:N=base.F64_add(a,base.F64_copysign(float64(0.5),a))
if 0<l1{goto C
}
O=base.F64_mul(b,N)
D:P=base.F64_abs(O)
if base.F64_lt(P,d)!=0{goto E
}
if base.F64_ne(d,P)!=0{c=a
goto a
}
Q=base.F64_trunc(base.F64_mul(a,float64(0.5)))
if base.F64_ne(base.F64_sub(a,base.F64_add(Q,Q)),float64(0))!=0{c=a
goto a
}
c=base.F64_add(a,base.F64_copysign(float64(1),a))
goto a
q:I=base.F64_add(a,base.F64_copysign(float64(0.5),a))
if 0<l1{goto F
}
J=base.F64_mul(b,I)
G:K=base.F64_abs(J)
if base.F64_lt(K,d)!=0{goto H
}
if base.F64_ne(d,K)!=0{c=a
goto a
}
L=base.F64_trunc(base.F64_mul(a,float64(0.5)))
if base.F64_eq(base.F64_sub(a,base.F64_add(L,L)),float64(0))!=0{c=a
goto a
}
c=base.F64_add(a,base.F64_copysign(float64(1),a))
goto a
u:if 0<l1{goto I
}
H=base.F64_mul(b,a)
J:if base.F64_gt(d,base.F64_abs(H))==0{c=a
goto a
}
c=base.F64_add(a,base.F64_copysign(float64(1),a))
goto a
t:if 0<l1{goto K
}
E=base.F64_mul(b,a)
L:if base.F64_gt(d,base.F64_abs(E))!=0{goto M
}
F=a
N:if base.F64_lt(l0,float64(0))!=0{goto O
}
G=a
P:c=G
goto a
s:if 0<l1{goto Q
}
B=base.F64_mul(b,a)
R:if base.F64_gt(d,base.F64_abs(B))!=0{goto S
}
C=a
T:if base.F64_gt(l0,float64(0))!=0{goto U
}
D=a
V:c=D
goto a
p:z=base.F64_add(a,base.F64_copysign(float64(0.5),a))
if 0<l1{goto W
}
A=base.F64_mul(b,z)
X:if base.F64_gt(d,base.F64_abs(A))==0{c=a
goto a
}
c=base.F64_add(a,base.F64_copysign(float64(1),a))
goto a
v:y=base.F64_div(x,b)
goto w
W:A=base.F64_div(z,b)
goto X
Q:B=base.F64_div(a,b)
goto R
S:C=base.F64_add(a,float64(1))
goto T
U:D=C
goto V
K:E=base.F64_div(a,b)
goto L
M:F=base.F64_add(a,float64(-1))
goto N
O:G=F
goto P
I:H=base.F64_div(a,b)
goto J
F:J=base.F64_div(I,b)
goto G
H:c=base.F64_add(a,base.F64_copysign(float64(1),a))
goto a
C:O=base.F64_div(N,b)
goto D
E:c=base.F64_add(a,base.F64_copysign(float64(1),a))
goto a
x:if!(0<l1){g=base.F64_mul(b,c)
goto b
}
g=base.F64_div(c,b)
goto b
c:return float64(0)
y:S=R
goto z
}
func Fn9349(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,ar,d,y,as,z,at,au,L,N,av,g,A,aw,O,ax int32
var ay,B,az,aA,P,Q,aB,C,D,E,F,aC,R,aD,aE,S int32
var T,e,h,G,aF,aG,aH,aI,n,b,aJ,t,U,f,H,i int32
var aK,o,V,p,W,X,u,Y,aL,I,q,c,J,K,j,k int32
var aM,r,Z,s,aa,ab,v,ac,aN,w,ad,ae,aO,af,ag,ah int32
var ai,aj,ak,al,am,an,aP int32
var aQ,aR,x,aS,ao,ap,aq int64
l=0
ar=m.G0
d=ar-16
m.G0=d
*_i64(a,uint32(d))=1
y= *_i32(a,uint32(l0)+28)
if uint32(y-5)<=4294967292{goto h
}
z=l0+48
at=int32(*_u8(a,uint32(l0)+56))
if at==6{goto i
}
L=1
N=Fn11520(m,z,L)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if N==0{af=z
ag=L
goto f
}
g=N
j:A=l0- -64
aw=int32(*_u8(a,uint32(l0)+72))
if aw==4{goto k
}
O=2
ax=Fn11526(m,A,d+8,O)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{S=A
T=O
goto l
}
m:if y==2{goto n
}
B=l0+80
az=int32(*_u8(a,uint32(l0)+88))
if az==6{goto o
}
P=3
Q=Fn11520(m,B,P)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if Q==0{af=B
ag=P
goto f
}
C=Q
p:D=C+20
E= *_i32(a,uint32(C)+16)
if y!=4{e=E
h=D
goto c
}
F=l0+96
aC=int32(*_u8(a,uint32(l0)+104))
if aC==4{goto q
}
R=4
aD=Fn11526(m,F,d,R)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{e=E
h=D
goto c
}
S=F
T=R
l:ah=S
ai=T
aj=0
r:ak=ah
al=ai
am=aj
an=9
s:Fn11503(m,an,al,0,am,ak)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b:m.G0=d+16
return
h:Fn11502(m,2,4)
a=m.M
as=m.ExcPending
if as==0{ak=l
al=l
am=l
an=1
goto s
}
a:return
f:ah=af
ai=ag
aj=4
goto r
i:au= *_i32(a,uint32(z))
g=au
goto j
c:x= *_i64(a,uint32(d)+8)
if 0<=x{goto t
}
u: *_i32(a,uint32(l1))=g
aF=int32(*_u8(a,uint32(g)+4))
if aF&64!=0{goto v
}
aG= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aG+1
*_i32(a,uint32(l1)+8)=262
goto b
k:aQ= *_i64(a,uint32(A))
*_i64(a,uint32(d)+8)=aQ
goto m
n:e=1
h=9718121
goto c
o:aA= *_i32(a,uint32(B))
C=aA
goto p
q:aR= *_i64(a,uint32(F))
*_i64(a,uint32(d))=aR
e=E
h=D
goto c
w:if e==0{goto x
}
aS= *_i64(a,uint32(d))
if 3<=uint64(aS){goto y
}
ao=4026531840
if uint64(ao)<=uint64(x){goto z
}
ap=x
A:n=base.I32_wrap_i64(ap)-G
b=Fn11476(m,1,G,(n+28)&-8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if b==0{goto b
}
t=0
*_i32(a,uint32(b)+16)=t
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
aq= *_i64(a,uint32(d))
if 2<uint64(aq){goto B
}
switch base.I32_wrap_i64(aq)-1{case 0:goto C
case 1:goto D
default:f=n
H=l
}
E:if f==0{q=t
c=H
goto d
}
i=b+20
if e==1{goto F
}
if uint32(e)<uint32(f){goto G
}
o=f
H:if o!=0{goto I
}
J:if f<=o{I=0
goto g
}
V=f+i
p=o+i
K:W=p-i
X=V-p
if W<X{goto L
}
u=X
M:if u!=0{goto N
}
O:Y=p+u
if uint32(Y)<uint32(V){p=Y
goto K
}
aL= *_i32(a,uint32(b)+16)
I=aL
g:q=I+f
c=H
d:J=b+20
K= *_i32(a,uint32(g)+16)
if K!=0{goto P
}
Q:j=q+K
*_i32(a,uint32(b)+16)=j
if c!=0{goto R
}
ae=j
S: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=b
aO=0
*_u8(a,uint32(ae+J))=uint8(aO)
goto b
t:G= *_i32(a,uint32(g)+16)
if uint64(base.I64_extend_i32_u(G))<uint64(x){goto w
}
goto u
v: *_i32(a,uint32(l1)+8)=6
goto b
x:Fn11516(m,3)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
y:Fn11511(m,4,9273173,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
z:ap=ao
goto A
B:q=t
c=l
goto d
D:U=int32(uint32(n)>>1)
f=U
H=n-U
goto E
C:q=t
c=n
goto d
F:if f!=0{goto T
}
U:I=0
goto g
T:aK=int32(*_u8(a,uint32(h)))
base.MemoryFill(m,i,aK,f)
goto U
G:o=e
goto H
I:base.MemoryCopy(m,i,h,o)
goto J
L:u=W
goto M
N:base.MemoryCopy(m,p,i,u)
goto O
P:base.MemoryCopy(m,q+J,g+20,K)
goto Q
R:k=j+J
if e==1{goto V
}
if uint32(e)<uint32(c){goto W
}
r=c
X:if r!=0{goto Y
}
Z:if c<=r{w=j
goto e
}
Z=k+c
s=r+k
aa:aa=s-k
ab=Z-s
if aa<ab{goto ab
}
v=ab
ac:if v!=0{goto ad
}
ae:ac=s+v
if uint32(ac)<uint32(Z){s=ac
goto aa
}
aN= *_i32(a,uint32(b)+16)
w=aN
e:ad=w+c
*_i32(a,uint32(b)+16)=ad
ae=ad
goto S
V:if c==0{w=j
goto e
}
aM=int32(*_u8(a,uint32(h)))
base.MemoryFill(m,k,aM,c)
w=j
goto e
W:r=e
goto X
Y:base.MemoryCopy(m,k,h,r)
goto Z
ab:v=aa
goto ac
ad:base.MemoryCopy(m,s,k,v)
goto ae
}
func Fn9652(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,ad,k,ae,f,z,e,af,l,ag,A,ah,q,r,B,C int32
var D,n,E,o,F,ai,G,H,aj,ak,al,g,c,I,am,an int32
var s,J,ao,ap,K,L,aq,ar,t,N,as,at,O,P,au,av int32
var u,Q,aw,ax,R,S,ay,az,T,aA,aB,v,U,aC,h,b int32
var aD,V,w,W,aE,i,X,aF,aG,aH,j,aI,aJ,aK,aL,aM int32
var d,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,Y int32
var Z,aa,a1,a2,a3,a4,a5,a6,a7,a8,a9,ab,x,ba,bb,bc int32
var bd,be,p,bf,bg,bh,ac int32
_,_,_,_,_,_=aG,aL,a5,a8,ba,bg
y= *_i32(a,uint32(l0)+28)
if 2<=uint32(y){goto i
}
if y==0{goto j
}
f=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==8{goto k
}
G=z
l:if G&255==1{g=0
goto c
}
H= *(*int32)(unsafe.Add(a,_consts[49]))
if H==0{goto m
}
ak= *_i32(a,uint32(H)+4)
Fn11503(m,4,1,ak+20,0,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return
i:Fn11502(m,0,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
ae=m.ExcPending
if ae==0{return
}
a:return
c:c= *_i32(a,uint32(l0)+16)
I=c+32
am=int32(*_u8(a,uint32(c)+40))
if am==10{goto n
}
s=I
o:J=c+48
ao=int32(*_u8(a,uint32(c)+56))
if ao==10{goto p
}
K=J
q:L=c- -64
aq=int32(*_u8(a,uint32(c)+72))
if aq==10{goto r
}
t=L
s:N=c+80
as=int32(*_u8(a,uint32(c)+88))
if as==10{goto t
}
O=N
u:P=c+96
au=int32(*_u8(a,uint32(c)+104))
if au==10{goto v
}
u=P
w:Q=c+112
aw=int32(*_u8(a,uint32(c)+120))
if aw==10{goto x
}
R=Q
y:S=c+128
ay=int32(*_u8(a,uint32(c)+136))
if ay==10{goto z
}
T=S
A:if g!=0{goto B
}
v=0
C:U=0
aC=m.G0
h=aC-96
m.G0=h
b=Fn11470(m,1,176)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
V=0
*_u8(a,uint32(b)+172)=uint8(V)
w= *_i32(a,uint32(u))
W= *_i32(a,uint32(w)+16)
if W==V{d=U
goto d
}
aE=int32(*_u8(a,uint32(s)+8))
if aE!=1{j=U
goto e
}
i=w+20
D:X=int32(*_u8(a,uint32(i)))
switch X-47{case 0:j=i
goto e
case 1,2,3,4,5,6,7,8,9,10:goto E
case 11:goto F
default:}
if X==0{j=i
goto e
}
E:i=i+1
goto D
j:g=0
goto c
k:e= *(*int32)(unsafe.Add(a,_consts[49]))
if e==0{goto G
}
af= *_i32(a,uint32(f))
l= *_i32(a,uint32(af)+16)
if e==l{goto H
}
ag=int32(*_u8(a,uint32(e)+16))
if ag&1!=0{goto I
}
D=l
J:n= *_i32(a,uint32(D)+8)
E=base.B2i32(n==e)
if n==e{o=E
goto f
}
if n!=0{D=n
goto J
}
o=E
f:F=o
K:if F!=0{goto L
}
ai=int32(*_u8(a,uint32(l0)+56))
G=ai
goto l
G:g=f
goto c
H:g=f
goto c
I:A= *_i32(a,uint32(l)+312)
if A==0{goto M
}
ah= *_i32(a,uint32(l)+328)
q=ah
r=A-1
N:B= *_i32(a,uint32(q))
C=base.B2i32(B==e)
if B==e{o=C
goto f
}
if r!=0{q=q+4
r=r-1
goto N
}
o=C
goto f
M:F=0
goto K
L:g=f
goto c
m:Fn11503(m,9,1,0,19,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
n:an= *_i32(a,uint32(I))
s=an+8
goto o
p:ap= *_i32(a,uint32(J))
K=ap+8
goto q
r:ar= *_i32(a,uint32(L))
t=ar+8
goto s
t:at= *_i32(a,uint32(N))
O=at+8
goto u
v:av= *_i32(a,uint32(P))
u=av+8
goto w
x:ax= *_i32(a,uint32(Q))
R=ax+8
goto y
z:az= *_i32(a,uint32(S))
T=az+8
goto A
B:aA= *_i32(a,uint32(g))
aB= *_i32(a,uint32(aA-4))
v=aB
goto C
g:m.G0=h+96
if p!=0{goto O
}
P:return
b:Fn9780(m,b,23633176)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn11415(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
p=0
goto g
d:aN=Fn9679(m,b,s,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN== -1{goto b
}
aP=Fn9680(m,b,t,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP== -1{goto b
}
aR=Fn9678(m,b,K)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR== -1{goto b
}
aT=Fn9681(m,b,O,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT== -1{goto b
}
aV=Fn9682(m,b,u,d)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV== -1{goto b
}
aX=Fn9683(m,b,R,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX== -1{goto b
}
aZ=Fn9684(m,b,T,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ== -1{goto b
}
if v==0{p=b
goto g
}
Y=h+12
Z=0
base.MemoryFill(m,Y,Z,int32(84))
aa=Fn9791(m,Y,b,v)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if aa!=0{goto Q
}
ab=Z
R:x=ab
h:if x== -1{goto b
}
ba=Fn9771(m,h+12,23633176)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn9780(m,b,23633176)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
base.MemoryCopy(m,b,h+12,int32(84))
p=b
goto g
e:aI=int32(*_u8(a,uint32(t)+8))
if aI!=1{d=j
goto d
}
if W==1{d=j
goto d
}
aJ=int32(*_u16(a,uint32(w)+20))
if aJ!=12079{d=j
goto d
}
aK= *(*int32)(unsafe.Add(a,_consts[50]))
aL=Fn11970(m,aK,8455420,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
F:aF= *(*int32)(unsafe.Add(a,_consts[50]))
aG=Fn11970(m,aF,8932382,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
Q:a2= *(*int32)(unsafe.Add(a,_consts[24]))
if a2!=0{goto S
}
if aa==5{goto T
}
a7= *(*int32)(unsafe.Add(a,_consts[51]))
a8=Fn11970(m,a7,9270893,0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ab= -1
goto R
S:Fn11491(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
x= -1
goto h
T:a4= *(*int32)(unsafe.Add(a,_consts[50]))
a5=Fn11970(m,a4,8886338,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
x= -1
goto h
O:bf= *(*int32)(unsafe.Add(a,_consts[49]))
bg=Fn11547(m,l1,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ac= *_i32(a,uint32(l1))
*_i32(a,uint32(ac-4))=p
*_i32(a,uint32(ac-8))=23633200
goto P
}
func Fn9847(m*base.Module,l0 int32){a:=m.M
var aj,ak,al,j,k,w,am,x,F,an,G,ao,H,ap,aq,I int32
var y,ar,e,J,as,at,au,av,aw,ax,l,b,ay,K,L,az int32
var aA,N,n,aB,O,aC,aD,P,aE,g,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,Q,aP,d,aQ,R,aR,o,f,aS,S,aT,z int32
var A,T,U,V,p,W,q,X,aU,r,aV,Y,aW,B,C,Z int32
var aa,ab,s,ac,t,ad,aX,aY,aZ,a0,a1,a2,c,D,a3,a4 int32
var a5,a6,a7,ae,af,ag,u,ah,v,a8,a9,h,i,ba,ai,bb int32
var bc,bd,be int32
var E,bf,bg,bh,bi,bj int64
_,_=av,aX
aj=m.G0
ak=m.G4
if aj-ak<65536{goto k
}
al=m.G0
j=al-16
m.G0=j
k= *(*int32)(unsafe.Add(a,_consts[52]))
if k==0{goto c
}
w= *_i32(a,uint32(l0)+12)
am=int32(*_u8(a,uint32(w)))
if am!=1{goto l
}
e=w
J=k
m:if e==0{goto c
}
as=int32(*_u8(a,uint32(e)))
if as!=1{goto c
}
at=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if at&1==0{l=e
goto f
}
E= *(*int64)(unsafe.Add(a,_consts[54]))
bf=int64(*_i32(a,uint32(J)+4))
if bf<E{l=e
goto f
}
if E== -1{l=e
goto f
}
*_i64(a,uint32(j))=E
au= *(*int32)(unsafe.Add(a,_consts[55]))
av=Fn11991(m,au,0,8590612,j)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l0)+12)
l=ax
f:b=Fn9836(m,l0,l,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
K=1
*_i32(a,uint32(b)+20)=K
L= *(*int32)(unsafe.Add(a,_consts[53]))
if L&K!=0{goto n
}
N=L
o:if N&32!=0{goto p
}
q:aF= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+48)=aF
aG=int32(*_u8(a,uint32(l0)+26))
if aG&16!=0{goto r
}
s:aI=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if aI&4!=0{goto t
}
u:aK= *_i32(a,uint32(b))
if aK==0{goto b
}
aL= *_i32(a,uint32(l0)+16)
if aL==0{goto b
}
aM=int32(*_u8(a,uint32(l0)+24))
if aM!=8{goto b
}
aN=Fn13251(m,28088176,8694709,4)
a=m.M
if aN==0{goto b
}
aO= *(*int32)(unsafe.Add(a,_consts[56]))
Q=Fn13251(m,aO,8653774,10)
a=m.M
if Q!=0{goto v
}
d=0
w:aQ= *(*int32)(unsafe.Add(a,_consts[56]))
R=Fn13251(m,aQ,8493523,10)
a=m.M
if R==0{goto b
}
if d==0{goto b
}
aR= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(aR)+16)
if o==d{goto g
}
f= *_i32(a,uint32(R))
aS=int32(*_u8(a,uint32(d)+16))
if aS&1!=0{goto x
}
V=o
y:p= *_i32(a,uint32(V)+8)
W=base.B2i32(p==d)
if p==d{q=W
goto h
}
if p!=0{V=p
goto y
}
q=W
h:X=q
z:if X!=0{goto g
}
aU= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(aU)+16)
if r==f{goto g
}
aV=int32(*_u8(a,uint32(f)+16))
if aV&1!=0{goto A
}
ab=r
B:s= *_i32(a,uint32(ab)+8)
ac=base.B2i32(s==f)
if s==f{t=ac
goto i
}
if s!=0{ab=s
goto B
}
t=ac
i:ad=t
C:if ad==0{goto b
}
g:aX=28100212
aY= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+152)=aY
aZ= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[57]))=aZ
b:a0=int32(*(*uint8)(unsafe.Add(a,_consts[53])))
if a0&16==0{goto c
}
a1=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if a1==1{goto D
}
c:m.G0=j+16
return
k:base.Wasm_trap_unreachable()
for{}
l:x= *_i32(a,uint32(l0)+32)
F= *_i32(a,uint32(w)+104)
if F!=0{goto E
}
F:if x==0{goto d
}
G= *_i32(a,uint32(x)+12)
if G==0{goto d
}
ao=int32(*_u8(a,uint32(G)))
if ao==1{goto d
}
H= *_i32(a,uint32(x))
if H==0{goto d
}
ap=int32(*_u8(a,uint32(H)+24))
if ap==101{y=k
goto j
}
d:Fn9848(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[52]))
if I==0{goto c
}
y=I
j:ar= *_i32(a,uint32(l0)+12)
e=ar
J=y
goto m
E:an=Fn37990(m,8800854,F+20)
a=m.M
if an==0{y=k
goto j
}
goto F
a:return
n:Fn10134(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[53]))
N=aA
goto o
p:n=0
aB=int32(*_u8(a,uint32(b)+58))
if aB!=0{g=n
goto e
}
O= *(*int32)(unsafe.Add(a,_consts[60]))
if O==0{g=n
goto e
}
aC= *_i32(a,uint32(b)+16)
if aC==32{g=n
goto e
}
aD= *(*int32)(unsafe.Add(a,_consts[61]))
P= *_i32(a,uint32(aD)+20)
if P==0{g=n
goto e
}
m.T0[P].(func(*base.Module,int32,int32))(m,O,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
g=1
e: *_u8(a,uint32(b)+96)=uint8(g)
goto q
r:aH= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+44)=aH
goto s
t:Fn10057(m,b,4,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto u
v:aP= *_i32(a,uint32(Q))
d=aP
goto w
x:S= *_i32(a,uint32(o)+312)
if S==0{goto G
}
aT= *_i32(a,uint32(o)+328)
z=aT
A=S-1
H:T= *_i32(a,uint32(z))
U=base.B2i32(T==d)
if T==d{q=U
goto h
}
if A!=0{z=z+4
A=A-1
goto H
}
q=U
goto h
G:X=0
goto z
A:Y= *_i32(a,uint32(r)+312)
if Y==0{goto I
}
aW= *_i32(a,uint32(r)+328)
B=aW
C=Y-1
J:Z= *_i32(a,uint32(B))
aa=base.B2i32(Z==f)
if Z==f{t=aa
goto i
}
if C!=0{B=B+4
C=C-1
goto J
}
t=aa
goto i
I:ad=0
goto C
D:a2=m.G0
c=a2-32
m.G0=c
bg= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+24)=bg
bh= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+16)=bh
bi= *_i64(a,uint32(b))
*_i64(a,uint32(c)+8)=bi
D=Fn9973(m,c+8,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+16)
if uint32(a4-17)<=3{goto K
}
ae=1
af= *_i32(a,uint32(b)+68)
if uint32(af)<=uint32(ae){goto L
}
ag=af
M:u=D
ah=ag
N: *_i32(a,uint32(b)+136)=ah
v= *_i32(a,uint32(b)+72)
a8=int32(*_u8(a,uint32(v)+4))
if a8&64==0{goto O
}
P: *_i32(a,uint32(b)+140)=v
h=Fn37997(m,u)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
ai=i+20
if h!=0{goto Q
}
R: *_i32(a,uint32(b)+144)=i
bb=0
*_u8(a,uint32(h+ai))=uint8(bb)
Fn38023(m,u)
a=m.M
m.G0=c+32
*_i64(a,uint32(b)+104)=0
bj=Fn9959(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+120)=0
*_i64(a,uint32(b)+112)=bj
bd= *(*int32)(unsafe.Add(a,_consts[62]))
be= *_i32(a,uint32(bd+8))
*_i32(a,uint32(b)+124)=be
goto c
K:a5= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+4)=a5
*_i32(a,uint32(c))=D
a6=Fn9949(m,8609520,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn38023(m,D)
a=m.M
u=a6
ah=1
goto N
L:ag=ae
goto M
O:a9= *_i32(a,uint32(v))
*_i32(a,uint32(v))=a9+1
goto P
Q:base.MemoryCopy(m,ai,u,h)
goto R
}
func Fn11133(m*base.Module,l0 int32)int32{a:=m.M
var ag,ah,ai,f,B,i,b,g,aj,ak,al,am,C,j,q,k int32
var r,l,s,D,an,ao,ap,aq,E,h,t,u,F,ar,n,G int32
var H,I,as,J,K,at,au,av,aw,ax,L,N,c,O,ay,az int32
var aA,v,P,w,Q,o,R,S,aB,T,aC,U,aD,aE,aF,aG int32
var V,d,aH,aI,aJ,aK,W,aL,x,X,y,Y,p,Z,aa,aM int32
var ab,aN,ac,aO,aP,aQ,aR,ad,e int32
var ae,z,aS,aT,aU,aV,af,A,aW,aX,aY,aZ int64
ag=m.G0
ah=m.G4
if ag-ah<65536{goto j
}
ai=m.G0
f=ai-16
m.G0=f
ae=0
*_i64(a,uint32(f)+8)=ae
*_i64(a,uint32(f))=ae
B= -1
i= *_i32(a,uint32(l0)+44)
if i==0{e=B
goto a
}
b= *_i32(a,uint32(i)+16)
if b==0{e=B
goto a
}
g=0
aj= *_i32(a,uint32(l0))
ak= *_i32(a,uint32(aj))
al=m.T0[ak].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,l0,f+8,f,g,2)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
switch al{case 0:goto c
case 1:e=g
goto a
default:}
*_i64(a,uint32(f)+8)=0
C= *_i32(a,uint32(l0)+24)
if C==0{goto k
}
q=C
r=f
s=f+8
j=q
k=r
l=s
l:D=0
an= *_i32(a,uint32(j))
ao= *_i32(a,uint32(an))
ap=m.T0[ao].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,b,j,k,l,D,D)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
switch ap{case 0:goto c
case 1:e=g
goto a
default:}
*_i64(a,uint32(k))=0
E= *_i32(a,uint32(j)+24)
if E!=0{q=E
r=l
s=k
j=q
k=r
l=s
goto l
}
h=l
m:t= *_i32(a,uint32(h))
if t==0{e=g
goto a
}
u=t
F=0
n:ar= *_i32(a,uint32(u)+16)
n=ar+F
G= *_i32(a,uint32(u))
if G!=0{u=G
F=n
goto n
}
if n==0{e=g
goto a
}
if b+8==i{goto o
}
if i!=b+32{e=g
goto a
}
d=t
p:aH= *_i32(a,uint32(d)+12)
aI= *_i32(a,uint32(d)+16)
aJ= *_i32(a,uint32(b))
aK= *_i32(a,uint32(aJ))
W=m.T0[aK].(func(*base.Module,int32,int32,int32)int32)(m,b,aH,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if 0<W{goto q
}
r:x= *_i32(a,uint32(d)+4)
if x!=0{goto s
}
y= *_i32(a,uint32(d))
Y= *_i32(a,uint32(d)+8)
if Y==0{p=y
goto d
}
*_i32(a,uint32(Y))=y
p=y
d:if p==0{goto t
}
aa=p
u: *_i32(a,uint32(aa)+4)=x
v: *_i32(a,uint32(d)+8)=0
*_i64(a,uint32(d))=0
aM= *_i32(a,uint32(d)+24)
ab=aM-1
*_i32(a,uint32(d)+24)=ab
if ab!=0{goto e
}
aN=int32(*_u8(a,uint32(d)+20))
if aN!=1{goto f
}
ac= *_i32(a,uint32(d)+12)
aO=int32(*_u8(a,uint32(d)+21))
if aO==1{goto w
}
Fn11415(m,ac)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
f:aQ=int32(*_u8(a,uint32(d)+21))
if aQ==1{goto x
}
Fn11415(m,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
e:ad= *_i32(a,uint32(h))
if ad!=0{d=ad
goto p
}
e=0
a:m.G0=f+16
return e
j:base.Wasm_trap_unreachable()
for{}
c:e= -1
goto a
b:return 0
k:h=f
goto m
o:z= *_i64(a,uint32(b)+136)
if z<=0{goto y
}
aT= *_i64(a,uint32(b)+144)
H=base.I32_wrap_i64(aT-z)
if H!=0{goto z
}
A:aU= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+136)=0
aV= *_i64(a,uint32(b)+144)
af=aV-aU
*_i64(a,uint32(b)+144)=af
A=af
B:aW=int64(*_u32(a,uint32(b)+132))
if aW-A<base.I64_extend_i32_u(n){goto C
}
D:N= *_i32(a,uint32(h))
if N==0{e=g
goto a
}
c=N
E:O= *_i32(a,uint32(c)+16)
if O!=0{goto F
}
G:aX= *_i64(a,uint32(b)+144)
aY=int64(*_u32(a,uint32(c)+16))
*_i64(a,uint32(b)+144)=aX+aY
v= *_i32(a,uint32(c)+4)
if v!=0{goto H
}
w= *_i32(a,uint32(c))
Q= *_i32(a,uint32(c)+8)
if Q==0{o=w
goto g
}
*_i32(a,uint32(Q))=w
o=w
g:if o==0{goto I
}
S=o
J: *_i32(a,uint32(S)+4)=v
K: *_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
aB= *_i32(a,uint32(c)+24)
T=aB-1
*_i32(a,uint32(c)+24)=T
if T!=0{goto h
}
aC=int32(*_u8(a,uint32(c)+20))
if aC!=1{goto i
}
U= *_i32(a,uint32(c)+12)
aD=int32(*_u8(a,uint32(c)+21))
if aD==1{goto L
}
Fn11415(m,U)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
i:aF=int32(*_u8(a,uint32(c)+21))
if aF==1{goto M
}
Fn11415(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
h:V= *_i32(a,uint32(h))
if V!=0{c=V
goto E
}
e=0
goto a
y:aS= *_i64(a,uint32(b)+144)
A=aS
goto B
z:I= *_i32(a,uint32(b)+128)
base.MemoryCopy(m,I,I+base.I32_wrap_i64(z),H)
goto A
C:as= *_i32(a,uint32(b)+152)
J=as+(n+base.I32_wrap_i64(A))
K= *_i32(a,uint32(b)+128)
at=int32(*_u8(a,uint32(b)+80))
if at&1!=0{goto N
}
aw=Fn11463(m,K,J)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
L=aw
O: *_i32(a,uint32(b)+128)=L
goto D
N:au=Fn11469(m,K,J)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
L=au
goto O
F:ay= *_i32(a,uint32(b)+128)
az= *_i32(a,uint32(b)+144)
aA= *_i32(a,uint32(c)+12)
base.MemoryCopy(m,ay+az,aA,O)
goto G
H:P= *_i32(a,uint32(c))
*_i32(a,uint32(v))=P
o=P
goto g
I:R= *_i32(a,uint32(c)+8)
if R==0{goto K
}
S=R
goto J
L:Fn38023(m,U)
a=m.M
goto i
M:Fn38023(m,c)
a=m.M
goto h
q:aZ= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+120)=aZ+base.I64_extend_i32_u(W)
goto r
s:X= *_i32(a,uint32(d))
*_i32(a,uint32(x))=X
p=X
goto d
t:Z= *_i32(a,uint32(d)+8)
if Z==0{goto v
}
aa=Z
goto u
w:Fn38023(m,ac)
a=m.M
goto f
x:Fn38023(m,d)
a=m.M
goto e
}
func Fn11273(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var B,b,k,r,C,s,D,t,E,F,G,c,H,u,I,o int32
var J,K,e,f,L,v,N,g,h,O,w,P,i,Q,R,d int32
var S,T,U,V,W,X,Y,Z,x,aa,y,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,j,ak,al,z,am,l,an,ao,p,ap,A,aq int32
var ar,as,at,au,n,av,aw,ax,ay,az,aA,aB,aC,q int32
var aD,aE int64
B=m.G0
b=B-112
m.G0=b
k= *_i32(a,uint32(l0)+4)
r= *(*int32)(unsafe.Add(a,_consts[63]))
if r==0{goto d
}
C=Fn37990(m,l1,r)
a=m.M
if C!=0{goto d
}
s=0
Fn11194(m,l0,l5,l3,38,9034971,s)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
q=s
e:m.G0=b+112
return q
d: *(*int32)(unsafe.Add(a,_consts[63]))=l1
t=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
E= *_i32(a,uint32(k)+8)
if E!=0{goto b
}
if l3&128==0{goto b
}
F=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if F&1!=0{goto b
}
G=1
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(G)
b:c=Fn11436(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c))=k
u= *_i32(a,uint32(k)+16)
I= *_i32(a,uint32(u))
*_i32(a,uint32(u))=I+1
o=c+8
Fn11274(m,k,l5,o)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(c)+16))
if K!=0{goto i
}
j: *(*uint8)(unsafe.Add(a,_consts[64]))=uint8(t)
*(*int32)(unsafe.Add(a,_consts[63]))=0
k:Fn13803(m,o)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(c))
aA= *_i32(a,uint32(az)+16)
Fn13499(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn11415(m,c)
a=m.M
aC=m.ExcPending
if aC==0{q=0
goto e
}
a:return 0
i:e=Fn37997(m,l1)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
v=f+20
if e!=0{goto l
}
m:N=0
*_u8(a,uint32(e+v))=uint8(N)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=f
g=Fn37997(m,l2)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
w=h+20
if g!=0{goto n
}
o:P=0
*_u8(a,uint32(g+w))=uint8(P)
*_i32(a,uint32(b)+72)=4
*_i64(a,uint32(b)+64)=base.I64_extend_i32_s(l3)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=h
i=Fn11437(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i64(a,uint32(i))=111669149697
*_i32(a,uint32(i)+24)=0
R= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(i)+16)=R
aD= *(*int64)(unsafe.Add(a,_consts[67]))
*_i64(a,uint32(i)+8)=aD
*_i32(a,uint32(b)+88)=778
*_i32(a,uint32(b)+80)=i
d=Fn11437(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(d)+16)=11
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
T=0
*_u8(a,uint32(d)+31)=uint8(T)
aE= *(*int64)(unsafe.Add(a,_consts[68]))
*_i64(a,uint32(d)+20)=aE
U= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(d)+27)=U
V= *_i32(a,uint32(o))
W=Fn12025(m,V,d,b+96,4,b+32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=int32(*_u8(a,uint32(d)+4))
if Y&64!=0{goto f
}
Z= *_i32(a,uint32(d))
x=Z-1
*_i32(a,uint32(d))=x
if x!=0{goto f
}
Fn11415(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f:y=b+80
Fn13803(m,b+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn13803(m,b+32)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if W== -1{goto p
}
ah=int32(*_u8(a,uint32(b)+104))
if ah==0{goto g
}
ai=Fn13668(m,b+96)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto q
}
ar= *_i32(a,uint32(c))
as= *_i32(a,uint32(ar)+12)
at= *_i32(a,uint32(as)+4)
*_i32(a,uint32(b)+16)=at+20
Fn11194(m,l0,l5,l3,78,9061528,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
n=0
h:Fn13803(m,b+96)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn13803(m,y)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(t)
*(*int32)(unsafe.Add(a,_consts[63]))=0
if n!=0{q=n
goto e
}
goto k
l:base.MemoryCopy(m,v,l1,e)
goto m
n:base.MemoryCopy(m,w,l2,g)
goto o
g:Fn13803(m,y)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto j
p:ad= *_i32(a,uint32(c))
ae= *_i32(a,uint32(ad)+12)
af= *_i32(a,uint32(ae)+4)
*_i32(a,uint32(b))=af+20
Fn11194(m,l0,l5,l3,39,9035255,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto g
q:j=Fn11205(m,23673548,c,0,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*_u8(a,uint32(b)+88))
if al!=10{goto c
}
if l4==0{goto c
}
z= *_i32(a,uint32(b)+80)
am=int32(*_u8(a,uint32(z)+16))
if am!=6{goto c
}
l= *_i32(a,uint32(z)+8)
an=int32(*_u8(a,uint32(l)+4))
if an&64==0{goto r
}
s: *_i32(a,uint32(l4))=l
c:p= *_i32(a,uint32(c)+8)
ap= *_i32(a,uint32(c)+12)
A= *_i32(a,uint32(c)+16)
*_i32(a,uint32(j)+72)=A
*_i32(a,uint32(j)+68)=ap
*_i32(a,uint32(j)+64)=p
if A&65280==0{n=j
goto h
}
aq= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aq+1
n=j
goto h
r:ao= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ao+1
goto s
}
func Fn12305(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,f,T,k,o,z,A,B,b,p,U,V,W,g,X,Y int32
var C,Z,aa,D,E,r,ab,ac,ad,s,ae,af,F,ag,G,ah int32
var ai,aj,H,ak,al,am,an,h,ao,ap,aq,ar,as,I,at,au int32
var J,av,aw,c,i,ax,K,ay,az,aA,aB,t,aC,d,aD,L int32
var N,aE,aF,l,aG,aH,u,aI,aJ,aK,aL,aM,O,aN,v,aO int32
var e,aP,aQ,q,w,aR,P,aS,n,aT,x,aU,aV,y,Q,aW int32
var j,aX,R,aY,aZ,a0,a1,a2,a3 int32
S=m.G0
f=S-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
T= *_i32(a,uint32(l1)+4)
k=l0+T
o=int32(*_u8(a,uint32(k)+8))
if o==7{goto k
}
if o==10{goto l
}
b=k
p=o
m:if p!=8{goto n
}
g= *_i32(a,uint32(b))
X= *_i32(a,uint32(g))
*_i32(a,uint32(g))=X+1
Y= *_i32(a,uint32(l1)+8)
C=l0+Y
Z=int32(*_u8(a,uint32(C)+8))
if Z==0{goto o
}
D=C
p:E= *_i32(a,uint32(l1)+32)
r=l0+E
ab=int32(*_u8(a,uint32(r)+8))
switch ab{case 0:goto q
default:s=r
case 10:goto r
}
f:Fn12278(m,g,D,s,l1,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(g))
F=af-1
*_i32(a,uint32(g))=F
if F!=0{goto b
}
Fn13596(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b:a3= *_i32(a,uint32(l0))
m.G0=f+16
return a3+56
c:a1=int32(*_u8(a,uint32(l1)+27))
if a1==0{goto b
}
a2= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a2)+8)=1
goto b
d:i= *_i32(a,uint32(c))
ax= *_i32(a,uint32(i))
if uint32(ax)<2{goto s
}
K=Fn13279(m,i)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=K
az=int32(*_u8(a,uint32(i)+4))
if az&64!=0{t=K
goto g
}
aA= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aA-1
aB= *_i32(a,uint32(c))
t=aB
g:aC= *_i32(a,uint32(l1)+8)
d=Fn12284(m,t,l0+aC,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if d==0{goto c
}
L= *_i32(a,uint32(l1)+32)
N=l0+L
aE=int32(*_u8(a,uint32(N)+8))
if aE==0{goto t
}
l=N
u:aG=int32(*_u8(a,uint32(d)+9))
if aG==0{e=d
goto h
}
aH=int32(*_u8(a,uint32(d)+8))
if aH==10{goto v
}
v=d
w:aO= *_i32(a,uint32(v))
*_i32(a,uint32(f)+12)=aO
e=v
h:aP=int32(*_u8(a,uint32(l)+8))
if aP==10{goto x
}
q=l
y:w= *_i32(a,uint32(q))
aR= *_i32(a,uint32(q)+4)
P= *_i32(a,uint32(q)+8)
*_i32(a,uint32(e)+8)=P
*_i32(a,uint32(e)+4)=aR
*_i32(a,uint32(e))=w
if P&65280==0{n=e
goto i
}
aS= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aS+1
n=e
i:aT=int32(*_u8(a,uint32(l1)+27))
if aT==0{goto j
}
x= *_i32(a,uint32(n))
aU= *_i32(a,uint32(n)+4)
aV= *_i32(a,uint32(l1)+12)
y=l0+aV
Q= *_i32(a,uint32(n)+8)
*_i32(a,uint32(y)+8)=Q
*_i32(a,uint32(y)+4)=aU
*_i32(a,uint32(y))=x
if Q&65280==0{goto j
}
aW= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aW+1
j:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aX= *_i32(a,uint32(j))
R=aX-1
*_i32(a,uint32(j))=R
if R==0{goto z
}
aZ= *_i32(a,uint32(j)+4)
if aZ&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
k:c=k
goto d
l:z= *_i32(a,uint32(k))
A=z+8
B=int32(*_u8(a,uint32(z)+16))
if B==7{c=A
goto d
}
b=A
p=B
goto m
A:if uint32(p)<=2{goto B
}
Fn12279(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
J= *_i32(a,uint32(l1)+8)
av=int32(*_u8(a,uint32(l0+J)+8))
if av!=0{goto c
}
Fn12090(m,J,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
n:if p!=6{goto A
}
U= *_i32(a,uint32(l1)+8)
V= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+U,l0+V,l1,l0)
a=m.M
W=m.ExcPending
if W==0{goto b
}
a:return 0
o:Fn12086(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
D=28089048
goto p
r:ad= *_i32(a,uint32(r))
s=ad+8
goto f
q:Fn12090(m,E,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
s=28089048
goto f
B:if o!=10{goto e
}
G= *_i32(a,uint32(k))
ah= *_i32(a,uint32(G)+24)
if ah==0{goto e
}
ai=Fn12087(m,G)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto e
}
H= *_i32(a,uint32(l1)+8)
ak=int32(*_u8(a,uint32(l0+H)+8))
if ak==0{goto C
}
D:am=int32(*_u8(a,uint32(l1)+27))
if am&6==0{goto b
}
an= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+an)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b))=h
ap=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if ap!=2{c=b
goto d
}
aq= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aq+1
Fn13870(m,8192,9041323,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(h))
I=as-1
*_i32(a,uint32(h))=I
if I!=0{c=b
goto d
}
Fn13315(m,h)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto c
C:Fn12090(m,H,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto D
s:t=i
goto g
t:Fn12090(m,L,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
l=28089048
goto u
v:u= *_i32(a,uint32(d))
aI= *_i32(a,uint32(u)+24)
if aI!=0{goto E
}
O=u+8
aN=int32(*_u8(a,uint32(u)+17))
if aN==0{e=O
goto h
}
v=O
goto w
E:aJ= *_i32(a,uint32(l0)+12)
aK= *_i32(a,uint32(aJ)+4)
aL=Fn12092(m,d,l,8,int32(uint32(aK)>>31),f+12)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
n=aL
goto i
x:aQ= *_i32(a,uint32(l))
q=aQ+8
goto y
z:Fn13802(m,j)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
goto b
}
func Fn12317(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var al,am,an,e,b,c,O,ao,ap,o,aq,p,ar,as,h,at int32
var u,au,av,d,v,aw,ax,ay,az,i,P,aA,Q,aB,w,x int32
var aC,R,y,S,q,r,T,aD,aE,U,z,V,A,s,W,aF int32
var aG,aH,X,aI,aJ,aK,aL,aM,B,aN,aO,C,Y,aP,D,aQ int32
var Z,aR,aS,E,aa,F,aT,aU,aV,f,aW,aX,G,aY,aZ,a0 int32
var a1,a2,ab,a3,H,a4,g,I,a5,ac,a6,l,a7,J,a8,a9 int32
var K,ad,ba,j,bb,bc,bd,be,bf,bg,bh,bi,L,bj,n,ae int32
var af,ag,bk,N,ah,bl,t,bm,ai,bn,k,bo,aj,bp,bq,br int32
var bs int32
var ak,bt,bu int64
_,_=ay,aK
al=m.G0
am=m.G4
if al-am<65536{goto m
}
an=m.G0
e=an-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
b= *_i32(a,uint32(l1)+32)
c= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(l0)+40)
ap= *_i32(a,uint32(l1)+16)
o=ao+ap
aq= *_i32(a,uint32(o))
if O!=aq{j=c
goto c
}
p= *_i32(a,uint32(o)+4)
if 16<=p{goto n
}
if p<0{goto o
}
if p&4==0{j=c
goto c
}
D= *_i32(a,uint32(o)+8)
aQ= *_i32(a,uint32(D)+28)
if aQ&33554431!=0{goto p
}
Z=0
q:aR= *_i32(a,uint32(D))
E=Z
aa=aR
r:F=c+aa
aT=int32(*_u8(a,uint32(F)+8))
if aT==0{j=c
goto c
}
if E==0{f=F
goto f
}
aU=Fn12308(m,E,F,b,e+12,0,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
L=aU
s:bj=int32(*_u8(a,uint32(l1)+27))
if bj==0{goto b
}
if L==0{goto b
}
n=L
t:ae= *_i32(a,uint32(n)+8)
if ae&65280==0{t=n
goto g
}
if ae&255==10{goto u
}
N=n
v:ah= *_i32(a,uint32(N))
bl= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=bl+1
t=N
g:bu= *_i64(a,uint32(t))
bm= *_i32(a,uint32(l1)+12)
ai=l0+bm
bn= *_i32(a,uint32(t)+8)
*_i32(a,uint32(ai)+8)=bn
*_i64(a,uint32(ai))=bu
b:k= *_i32(a,uint32(e)+12)
if k==0{goto d
}
bo= *_i32(a,uint32(k))
aj=bo-1
*_i32(a,uint32(k))=aj
if aj==0{goto w
}
bq= *_i32(a,uint32(k)+4)
if bq&-1008!=0{goto d
}
Fn13207(m,k)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
d:bs= *_i32(a,uint32(l0))
m.G0=e+16
return bs+56
m:base.Wasm_trap_unreachable()
for{}
c:bb= *_i32(a,uint32(l1)+8)
bc= *_i32(a,uint32(bb))
bd= *_i32(a,uint32(l0)+40)
be= *_i32(a,uint32(l1)+16)
bf= *_i32(a,uint32(j)+20)
bg= *_i32(a,uint32(bf)+24)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,bc,b,bd+be)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
L=bh
goto s
f:aW=int32(*_u8(a,uint32(f)+9))
if aW==0{g=f
goto h
}
aX=int32(*_u8(a,uint32(f)+8))
if aX==10{goto x
}
H=f
y:a4= *_i32(a,uint32(H))
*_i32(a,uint32(e)+12)=a4
g=H
h:I= *_i32(a,uint32(b))
a5= *_i32(a,uint32(b)+4)
ac= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+8)=ac
*_i32(a,uint32(g)+4)=a5
*_i32(a,uint32(g))=I
if ac&65280==0{l=g
goto i
}
a6= *_i32(a,uint32(I))
*_i32(a,uint32(I))=a6+1
l=g
i:a7=int32(*_u8(a,uint32(l1)+27))
if a7==0{goto b
}
J= *_i32(a,uint32(l))
a8= *_i32(a,uint32(l)+4)
a9= *_i32(a,uint32(l1)+12)
K=l0+a9
ad= *_i32(a,uint32(l)+8)
*_i32(a,uint32(K)+8)=ad
*_i32(a,uint32(K)+4)=a8
*_i32(a,uint32(K))=J
if ad&65280==0{goto b
}
ba= *_i32(a,uint32(J))
*_i32(a,uint32(J))=ba+1
goto b
n:ar= *_i32(a,uint32(o)+8)
E=ar
aa=p
goto r
z:aS=int32(*_u8(a,uint32(l1)+27))
if aS==0{goto b
}
n=28089048
goto t
o:as= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(as))
at= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(at){goto A
}
d=c
v=O
B:aw= *_i32(a,uint32(v)+244)
if aw!=0{goto j
}
ax=int32(*_u8(a,uint32(v)+17))
if ax&128==0{goto j
}
ay=Fn13538(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
j:i= *_i32(a,uint32(d)+24)
if i!=0{goto C
}
D:W= *_i32(a,uint32(d)+16)
aF= *_i32(a,uint32(W)+244)
if aF!=0{j=d
goto c
}
aG=int32(*_u8(a,uint32(W)+17))
if aG&128==0{j=d
goto c
}
aH=int32(*_u8(a,uint32(b)+9))
if aH!=0{goto E
}
F:aJ= *_i32(a,uint32(d)+24)
aK=Fn13285(m,aJ,h,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(l1)+27))
if aM==0{goto b
}
B= *_i32(a,uint32(b))
aN= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(l1)+12)
C=l0+aO
Y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(C)+8)=Y
*_i32(a,uint32(C)+4)=aN
*_i32(a,uint32(C))=B
if Y&65280==0{goto b
}
aP= *_i32(a,uint32(B))
*_i32(a,uint32(B))=aP+1
goto b
A:u=Fn13494(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if u==0{goto z
}
av= *_i32(a,uint32(u)+16)
d=u
v=av
goto B
a:return 0
C:P= *_i32(a,uint32(i))
if 2<=uint32(P){goto G
}
w=i
H:x= *_i32(a,uint32(w)+16)
aC= *_i32(a,uint32(w)+12)
ak= *_i64(a,uint32(h)+8)
R= *_i32(a,uint32(x+(aC|base.I32_wrap_i64(ak))<<2))
if R== -1{goto I
}
y=R+x
S= *_i32(a,uint32(y)+24)
if S==h{A=y
goto k
}
q=y
r=S
J:bt= *_i64(a,uint32(q)+16)
if bt!=ak{goto e
}
if r==0{goto e
}
T= *_i32(a,uint32(r)+16)
aD= *_i32(a,uint32(h)+16)
if T!=aD{goto e
}
aE=Fn37983(m,r+20,h+20,T)
a=m.M
if aE==0{A=q
goto k
}
e:U= *_i32(a,uint32(q)+12)
if U== -1{goto K
}
z=U+x
V= *_i32(a,uint32(z)+24)
if V!=h{q=z
r=V
goto J
}
A=z
k:s=A
l:if s!=0{f=s
goto f
}
goto D
G:aA=int32(*_u8(a,uint32(i)+4))
if aA&64==0{goto L
}
M:Q=Fn13279(m,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(d)+24)=Q
w=Q
goto H
L: *_i32(a,uint32(i))=P-1
goto M
I:s=0
goto l
K:s=0
goto l
E:X= *_i32(a,uint32(b))
aI= *_i32(a,uint32(X))
*_i32(a,uint32(X))=aI+1
goto F
p:Z=D
goto q
x:G= *_i32(a,uint32(f))
aY= *_i32(a,uint32(G)+24)
if aY!=0{goto N
}
ab=G+8
a3=int32(*_u8(a,uint32(G)+17))
if a3==0{g=ab
goto h
}
H=ab
goto y
N:aZ= *_i32(a,uint32(l0)+12)
a0= *_i32(a,uint32(aZ)+4)
a1=Fn12092(m,f,b,1,int32(uint32(a0)>>31),e+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
l=a1
goto i
u:af= *_i32(a,uint32(n))
ag=af+8
bk=int32(*_u8(a,uint32(af)+17))
if bk==0{t=ag
goto g
}
N=ag
goto v
w:Fn13802(m,k)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto d
goto d
}
func Fn12456(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,i,W,j,X,Y,d,e,r,Z,s,aa,t,u,ab,v int32
var ac,ad,w,ae,af,x,ag,ah,ai,y,g,aj,z,n,ak,A int32
var al,B,am,an,C,ao,D,ap,aq,ar,k,as,at,b,au,l int32
var av,aw,ax,ay,c,E,az,F,aA,G,aB,aC,H,I,aD,J int32
var aE,K,aF,aG,L,N,h,aH,O,o,aI,P,aJ,aK,aL,Q int32
var aM,aN,R,aO,aP,aQ,S,p,aR,aS,q,aT,T,aU,U,aV int32
var aW,aX,f int32
V= *_i32(a,uint32(l1)+8)
i=l0+V
W= *_i32(a,uint32(l1)+4)
j=l0+W
X=int32(*_u8(a,uint32(j)+8))
if X!=6{goto d
}
Y=int32(*_u8(a,uint32(i)+8))
if Y!=6{goto d
}
d= *_i32(a,uint32(i))
e= *_i32(a,uint32(j))
r= *_i32(a,uint32(e)+16)
if r==0{goto j
}
u= *_i32(a,uint32(d)+16)
if u==0{goto k
}
ah= *_i32(a,uint32(e)+4)
ai= *_i32(a,uint32(d)+4)
y=r+u
g=Fn11462(m,(y+28)&-8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(g)+16)=y
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g))=1
z=g+20
n= *_i32(a,uint32(e)+16)
if n!=0{goto l
}
m:ak= *_i32(a,uint32(d)+16)
A=ak+1
if A!=0{goto n
}
o: *_i32(a,uint32(g)+4)=ah&ai&512|22
al= *_i32(a,uint32(l1)+12)
B=l0+al
*_i32(a,uint32(B))=g
*_i32(a,uint32(B)+8)=262
am=int32(*_u8(a,uint32(d)+4))
if am&64!=0{f=l1
goto b
}
an= *_i32(a,uint32(d))
C=an-1
*_i32(a,uint32(d))=C
if C!=0{f=l1
goto b
}
Fn11415(m,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f=l1
b:return f+28
d: *_i32(a,uint32(l0))=l1
D=int32(*_u8(a,uint32(j)+8))
if D!=6{goto p
}
k= *_i32(a,uint32(j))
as=int32(*_u8(a,uint32(k)+4))
if as&64!=0{b=k
goto e
}
at= *_i32(a,uint32(k))
*_i32(a,uint32(k))=at+1
b=k
e:au=int32(*_u8(a,uint32(i)+8))
if au==6{goto q
}
ax=Fn13655(m,i)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=ax
f:E= *_i32(a,uint32(b)+16)
if E==0{goto r
}
I= *_i32(a,uint32(c)+16)
if I==0{goto s
}
N=E+I
h=Fn11462(m,(N+28)&-8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(h)+16)=N
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h))=1
O=h+20
o= *_i32(a,uint32(b)+16)
if o!=0{goto t
}
u:aI= *_i32(a,uint32(c)+16)
P=aI+1
if P!=0{goto v
}
w:aJ= *_i32(a,uint32(c)+4)
aK= *_i32(a,uint32(b)+4)
aL= *_i32(a,uint32(l1)+12)
Q=l0+aL
*_i32(a,uint32(Q))=h
*_i32(a,uint32(Q)+8)=262
*_i32(a,uint32(h)+4)=aJ&aK&512|22
aM=int32(*_u8(a,uint32(b)+4))
if aM&64!=0{goto g
}
aN= *_i32(a,uint32(b))
R=aN-1
*_i32(a,uint32(b))=R
if R!=0{goto g
}
Fn11415(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
g:aP=int32(*_u8(a,uint32(c)+4))
if aP&64!=0{goto c
}
aQ= *_i32(a,uint32(c))
S=aQ-1
*_i32(a,uint32(c))=S
if S!=0{goto c
}
p=c
h:Fn11415(m,p)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c:aS= *_i32(a,uint32(l1)+8)
q=l0+aS
aT=int32(*_u8(a,uint32(q)+9))
if aT==0{goto i
}
T= *_i32(a,uint32(q))
aU= *_i32(a,uint32(T))
U=aU-1
*_i32(a,uint32(T))=U
if U!=0{goto i
}
aV= *_i32(a,uint32(q))
Fn13802(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
i:aX= *_i32(a,uint32(l0))
f=aX
goto b
j:Z= *_i32(a,uint32(l1)+12)
s=l0+Z
*_i32(a,uint32(s))=d
aa= *_i32(a,uint32(d)+4)
if aa&64!=0{goto x
}
t=262
y: *_i32(a,uint32(s)+8)=t
f=l1
goto b
x:t=6
goto y
k:ab= *_i32(a,uint32(l1)+12)
v=l0+ab
*_i32(a,uint32(v))=e
ac=int32(*_u8(a,uint32(e)+4))
if ac&64!=0{goto z
}
ad= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ad+1
w=262
A: *_i32(a,uint32(v)+8)=w
ae=int32(*_u8(a,uint32(d)+4))
if ae&64!=0{f=l1
goto b
}
af= *_i32(a,uint32(d))
x=af-1
*_i32(a,uint32(d))=x
if x!=0{f=l1
goto b
}
Fn11415(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f=l1
goto b
z:w=6
goto A
a:return 0
l:base.MemoryCopy(m,z,e+20,n)
goto m
n:base.MemoryCopy(m,z+n,d+20,A)
goto o
p:if D==0{goto B
}
C:aq=Fn13655(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b=aq
goto e
B:Fn12084(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto C
q:l= *_i32(a,uint32(i))
av=int32(*_u8(a,uint32(l)+4))
if av&64!=0{c=l
goto f
}
aw= *_i32(a,uint32(l))
*_i32(a,uint32(l))=aw+1
c=l
goto f
r:az= *_i32(a,uint32(l1)+12)
F=l0+az
*_i32(a,uint32(F))=c
aA= *_i32(a,uint32(c)+4)
if aA&64!=0{goto D
}
G=262
E: *_i32(a,uint32(F)+8)=G
aB=int32(*_u8(a,uint32(b)+4))
if aB&64!=0{goto c
}
aC= *_i32(a,uint32(b))
H=aC-1
*_i32(a,uint32(b))=H
if H==0{p=b
goto h
}
goto c
D:G=6
goto E
s:aD= *_i32(a,uint32(l1)+12)
J=l0+aD
*_i32(a,uint32(J))=b
aE= *_i32(a,uint32(b)+4)
if aE&64!=0{goto F
}
K=262
G: *_i32(a,uint32(J)+8)=K
aF=int32(*_u8(a,uint32(c)+4))
if aF&64!=0{goto c
}
aG= *_i32(a,uint32(c))
L=aG-1
*_i32(a,uint32(c))=L
if L==0{p=c
goto h
}
goto c
F:K=6
goto G
t:base.MemoryCopy(m,O,b+20,o)
goto u
v:base.MemoryCopy(m,O+o,c+20,P)
goto w
}
func Fn13311(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aB,aC,aD,k,c,G,H,I,J,p,e,K,q,r,s,t int32
var u,L,N,O,aE,P,v,w,b,g,aF,x,y,z,Q,R int32
var S,A,T,B,U,aG,V,aH,W,aI,aJ,aK,aL,X,Y,l int32
var aM,C,D,aN,n,d,Z,aa,aO,ab,i,E,ac,ad,aP,aQ int32
var ae,af,ag,j,aR,ah,ai,aj,aS,ak,al,am,an,aT,aU,ao int32
var aV,aW,ap,aq,ar,o int32
var as,at,aX,aY,aZ,a0,a1,a2,a3,a4,h,au,f,a5,av,a6 int64
var aw,a7,ax,a8,ay,a9,az,ba,aA,bb,F,bc,bd int64
aB=m.G0
aC=m.G4
if aB-aC<65536{goto n
}
aD=m.G0
k=aD-16
m.G0=k
as=5381
if 8<=uint32(l2){goto o
}
e=l1
K=l2
f=as
p:switch K-1{case 0:L=e
aA=f
goto e
case 1:u=e
az=f
goto f
case 2:t=e
ay=f
goto g
case 3:s=e
ax=f
goto h
case 4:r=e
aw=f
goto i
case 5:q=e
av=f
goto j
case 6:goto q
default:F=f
}
r:N= -1
O= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(O+(aE|base.I32_wrap_i64(F))<<2))
if P==N{o=N
goto c
}
v=0
w=P
s:b=w+O
bc= *_i64(a,uint32(b)+16)
if bc!=F|int64(-9223372036854775807-1){goto a
}
g= *_i32(a,uint32(b)+24)
if g==0{goto a
}
aF= *_i32(a,uint32(g)+16)
if aF!=l2{goto a
}
x=0
if l2==x{B=x
goto k
}
y=g+20
z=l1
Q=l2
t:R=int32(*_u8(a,uint32(y)))
S=int32(*_u8(a,uint32(z)))
if R==S{goto u
}
B=R-S
k:if B!=0{goto a
}
U= *_i32(a,uint32(g)+4)
if U&64!=0{goto d
}
aG= *_i32(a,uint32(g))
V=aG-1
*_i32(a,uint32(g))=V
if V!=0{goto d
}
if U&128!=0{goto v
}
Fn11415(m,g)
a=m.M
aH=m.ExcPending
if aH!=0{goto l
}
d: *_i32(a,uint32(b)+24)=0
W= *_i32(a,uint32(b)+12)
if v!=0{goto w
}
aI= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(l0)+12)
aK= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aI+(aJ|aK)<<2))=W
x:aL= *_i32(a,uint32(l0)+24)
X=1
*_i32(a,uint32(l0)+24)=aL-X
Y= *_i32(a,uint32(l0)+20)
l=Y-X
if l!=int32(uint32(w)>>5){goto b
}
*_i32(a,uint32(l0)+20)=l
if l==0{d=l
goto m
}
aM= *_i32(a,uint32(l0)+16)
C=aM+Y<<5-56
D=l
y:aN=int32(*_u8(a,uint32(C)))
if aN!=0{d=D
goto m
}
n=D-1
*_i32(a,uint32(l0)+20)=n
if n!=0{C=C-32
D=n
goto y
}
d=n
m:Z= *_i32(a,uint32(l0)+32)
if uint32(Z)<uint32(d){goto z
}
aa=d
A: *_i32(a,uint32(l0)+32)=aa
aO=int32(*_u8(a,uint32(l0)+10))
if aO==0{goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[70]))
if ab==0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[71]))
E=12
ac=ab*E
ad=ac-E
aP=base.I32_div_u_s(ad,E)
if aP&1==0{goto B
}
ag=i
C:if uint32(ad)<12{goto b
}
j=ag
D:aR= *_i32(a,uint32(j))
if l0==aR{goto E
}
F:aS= *_i32(a,uint32(j+12))
if l0==aS{goto G
}
H:an=j+24
if an!=ac+i{j=an
goto D
}
b:aT= *_i32(a,uint32(l0)+48)
if aT!=0{goto I
}
ap=0
*_i32(a,uint32(b)+8)=ap
o=ap
c:m.G0=k+16
return o
n:base.Wasm_trap_unreachable()
for{}
o:c=l1
G=l2
at=as
J:H=7
aX=int64(*_i8(a,uint32(c+H)))
aY=int64(*_i8(a,uint32(c+6)))
aZ=int64(*_i8(a,uint32(c+5)))
a0=int64(*_i8(a,uint32(c+4)))
a1=int64(*_i8(a,uint32(c+3)))
a2=int64(*_i8(a,uint32(c+2)))
a3=int64(*_i8(a,uint32(c+1)))
a4=int64(*_i8(a,uint32(c)))
h=33
au=aX+(aY+(aZ+(a0+(a1+(a2+(a3+(a4+at*h)*h)*h)*h)*h)*h)*h)*h
I=8
J=c+I
p=G-I
if uint32(H)<uint32(p){c=J
G=p
at=au
goto J
}
e=J
K=p
f=au
goto p
e:bb=int64(*_i8(a,uint32(L)))
F=bb+aA*33
goto r
f:ba=int64(*_i8(a,uint32(u)))
L=u+1
aA=ba+az*33
goto e
g:a9=int64(*_i8(a,uint32(t)))
u=t+1
az=a9+ay*33
goto f
h:a8=int64(*_i8(a,uint32(s)))
t=s+1
ay=a8+ax*33
goto g
i:a7=int64(*_i8(a,uint32(r)))
s=r+1
ax=a7+aw*33
goto h
j:a6=int64(*_i8(a,uint32(q)))
r=q+1
aw=a6+av*33
goto i
q:a5=int64(*_i8(a,uint32(e)))
q=e+1
av=a5+f*33
goto j
K:o=aq
goto c
a:aq= -1
ar= *_i32(a,uint32(b)+12)
if ar!=aq{v=b
w=ar
goto s
}
goto K
u:A=1
T=Q-A
if T!=0{y=y+A
z=z+A
Q=T
goto t
}
B=x
goto k
v:Fn38023(m,g)
a=m.M
goto d
l:return 0
w: *_i32(a,uint32(v)+12)=W
goto x
z:aa=Z
goto A
B:aQ= *_i32(a,uint32(i))
if l0==aQ{goto L
}
M:ag=i+12
goto C
L:ae= *_i32(a,uint32(i)+4)
if uint32(ae)<uint32(d){goto N
}
af=d
O: *_i32(a,uint32(i)+4)=af
goto M
N:af=ae
goto O
E:ah=j+4
ai= *_i32(a,uint32(ah))
if uint32(ai)<uint32(d){goto P
}
aj=d
Q: *_i32(a,uint32(ah))=aj
goto F
P:aj=ai
goto Q
G:ak=j+16
al= *_i32(a,uint32(ak))
if uint32(al)<uint32(d){goto R
}
am=d
S: *_i32(a,uint32(ak))=am
goto H
R:am=al
goto S
I:bd= *_i64(a,uint32(b))
aU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(k)+8)=aU
*_i64(a,uint32(k))=bd
ao=0
*_i32(a,uint32(b)+8)=ao
aV= *_i32(a,uint32(l0)+48)
m.T0[aV].(func(*base.Module,int32))(m,k)
a=m.M
aW=m.ExcPending
if aW!=0{goto l
}
o=ao
goto c
}
func Fn13312(m*base.Module,l0 int32,l1 int64)int32{a:=m.M
var av,aw,ax,e,A,B,q,C,D,k,ay,az,E,l,r,s int32
var aA,o,b,F,G,H,g,t,I,J,aB,aC,K,L,N,h int32
var aD,O,P,Q,aE,R,S,T,U,aF,aG,V,aH,aI,W,u int32
var X,aJ,Y,Z,v,w,d,aK,aa,aL,ab,ac,n,aM,x,y int32
var aN,p,c,ad,ae,aO,af,i,z,ag,ah,aP,aQ,ai,aj,ak int32
var j,aR,al,am,an,aS,ao,ap,aq,ar,aT,aU,as,aV,aW,at int32
var au,f int32
var aX,aY,aZ int64
av=m.G0
aw=m.G4
if av-aw<65536{goto g
}
ax=m.G0
e=ax-16
m.G0=e
A= *_i32(a,uint32(l0)+8)
if A&4!=0{goto h
}
u= -1
X= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(l0)+12)
Y=X+(aJ|base.I32_wrap_i64(l1))<<2
Z= *_i32(a,uint32(Y))
if Z==u{f=u
goto a
}
v=Z
w=0
i:d=v+X
aY= *_i64(a,uint32(d)+16)
if aY!=l1{goto d
}
aK= *_i32(a,uint32(d)+24)
if aK!=0{goto d
}
aa= *_i32(a,uint32(d)+12)
if w!=0{goto j
}
*_i32(a,uint32(Y))=aa
k:aL= *_i32(a,uint32(l0)+24)
ab=1
*_i32(a,uint32(l0)+24)=aL-ab
ac= *_i32(a,uint32(l0)+20)
n=ac-ab
if n!=int32(uint32(v)>>5){goto b
}
*_i32(a,uint32(l0)+20)=n
if n==0{c=n
goto e
}
aM= *_i32(a,uint32(l0)+16)
x=aM+ac<<5-56
y=n
l:aN=int32(*_u8(a,uint32(x)))
if aN!=0{c=y
goto e
}
p=y-1
*_i32(a,uint32(l0)+20)=p
if p!=0{x=x-32
y=p
goto l
}
c=p
e:ad= *_i32(a,uint32(l0)+32)
if uint32(ad)<uint32(c){goto m
}
ae=c
n: *_i32(a,uint32(l0)+32)=ae
aO=int32(*_u8(a,uint32(l0)+10))
if aO==0{goto b
}
af= *(*int32)(unsafe.Add(a,_consts[70]))
if af==0{goto b
}
i= *(*int32)(unsafe.Add(a,_consts[71]))
z=12
ag=af*z
ah=ag-z
aP=base.I32_div_u_s(ah,z)
if aP&1==0{goto o
}
ak=i
p:if uint32(ah)<12{goto b
}
j=ak
q:aR= *_i32(a,uint32(j))
if l0==aR{goto r
}
s:aS= *_i32(a,uint32(j+12))
if l0==aS{goto t
}
u:ar=j+24
if ar!=i+ag{j=ar
goto q
}
b:aT= *_i32(a,uint32(l0)+48)
if aT!=0{goto v
}
at=0
*_i32(a,uint32(d)+8)=at
f=at
a:m.G0=e+16
return f
g:base.Wasm_trap_unreachable()
for{}
h:B= -1
q= *_i32(a,uint32(l0)+20)
if uint64(base.I64_extend_i32_u(q))<=uint64(l1){f=B
goto a
}
C= *_i32(a,uint32(l0)+16)
D=base.I32_wrap_i64(l1)
k=C+D<<4
ay=int32(*_u8(a,uint32(k)+8))
if ay==0{f=B
goto a
}
az= *_i32(a,uint32(l0)+24)
E=1
*_i32(a,uint32(l0)+24)=az-E
l=q-E
if l!=D&134217727{goto c
}
*_i32(a,uint32(l0)+20)=l
if l==0{b=l
goto f
}
r=q<<4+C-24
s=l
w:aA=int32(*_u8(a,uint32(r)))
if aA!=0{b=s
goto f
}
o=s-1
*_i32(a,uint32(l0)+20)=o
if o!=0{r=r-16
s=o
goto w
}
b=o
f:F= *_i32(a,uint32(l0)+32)
if uint32(F)<uint32(b){goto x
}
G=b
y: *_i32(a,uint32(l0)+32)=G
if A&16711680==0{goto c
}
H= *(*int32)(unsafe.Add(a,_consts[70]))
if H==0{goto c
}
g= *(*int32)(unsafe.Add(a,_consts[71]))
t=12
I=H*t
J=I-t
aB=base.I32_div_u_s(J,t)
if aB&1==0{goto z
}
N=g
A:if uint32(J)<12{goto c
}
h=N
B:aD= *_i32(a,uint32(h))
if l0==aD{goto C
}
D:aE= *_i32(a,uint32(h+12))
if l0==aE{goto E
}
F:U=h+24
if U!=g+I{h=U
goto B
}
c:aF= *_i32(a,uint32(l0)+48)
if aF!=0{goto G
}
W=0
*_i32(a,uint32(k)+8)=W
f=W
goto a
x:G=F
goto y
z:aC= *_i32(a,uint32(g))
if l0==aC{goto H
}
I:N=g+12
goto A
H:K= *_i32(a,uint32(g)+4)
if uint32(K)<uint32(b){goto J
}
L=b
K: *_i32(a,uint32(g)+4)=L
goto I
J:L=K
goto K
C:O=h+4
P= *_i32(a,uint32(O))
if uint32(P)<uint32(b){goto L
}
Q=b
M: *_i32(a,uint32(O))=Q
goto D
L:Q=P
goto M
E:R=h+16
S= *_i32(a,uint32(R))
if uint32(S)<uint32(b){goto N
}
T=b
O: *_i32(a,uint32(R))=T
goto F
N:T=S
goto O
G:aX= *_i64(a,uint32(k))
aG= *_i32(a,uint32(k)+8)
*_i32(a,uint32(e)+8)=aG
*_i64(a,uint32(e))=aX
V=0
*_i32(a,uint32(k)+8)=V
aH= *_i32(a,uint32(l0)+48)
m.T0[aH].(func(*base.Module,int32))(m,e)
a=m.M
aI=m.ExcPending
if aI==0{f=V
goto a
}
P:return 0
Q:f=u
goto a
d:au= *_i32(a,uint32(d)+12)
if au!= -1{v=au
w=d
goto i
}
goto Q
j: *_i32(a,uint32(w)+12)=aa
goto k
m:ae=ad
goto n
o:aQ= *_i32(a,uint32(i))
if l0==aQ{goto R
}
S:ak=i+12
goto p
R:ai= *_i32(a,uint32(i)+4)
if uint32(ai)<uint32(c){goto T
}
aj=c
U: *_i32(a,uint32(i)+4)=aj
goto S
T:aj=ai
goto U
r:al=j+4
am= *_i32(a,uint32(al))
if uint32(am)<uint32(c){goto V
}
an=c
W: *_i32(a,uint32(al))=an
goto s
V:an=am
goto W
t:ao=j+16
ap= *_i32(a,uint32(ao))
if uint32(ap)<uint32(c){goto X
}
aq=c
Y: *_i32(a,uint32(ao))=aq
goto u
X:aq=ap
goto Y
v:aZ= *_i64(a,uint32(d))
aU= *_i32(a,uint32(d)+8)
*_i32(a,uint32(e)+8)=aU
*_i64(a,uint32(e))=aZ
as=0
*_i32(a,uint32(d)+8)=as
aV= *_i32(a,uint32(l0)+48)
m.T0[aV].(func(*base.Module,int32))(m,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto P
}
f=as
goto a
}
func Fn14060(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,c,Q,R,ay,b,az,aA,d,S,aB,aC,T,aD,aE,U int32
var aF,aG,V,aH,aI,W,aJ,X,aK,Y,Z,aL,aM,aN,aa,aO int32
var aP,aQ,aR,aS,aT,aU,aV,ab,j,aW,aX,e,u,aY,v,w int32
var ac,aZ,ad,ae,af,x,y,a0,z,ag,A,B,ah,a1,n,C int32
var ai,aj,k,f,g,l,a2,a3,h,D,a4,E,F,ak,a5,al int32
var am,an,G,H,a6,I,ao,J,K,ap,a7,i,a8,aq,ar,L int32
var N,as,at,o,O,au,P,a9,av,ba,bb,bc,bd,be,bf,bg int32
var bh,p,bi,bj,aw,bk,ax,q int32
var bl,bm,bn,bo,r,s int64
_,_,_,_,_,_=aO,aT,aW,a2,a8,bb
t=m.G0
c=t+ -64
m.G0=c
if l0!=2{goto e
}
bl= *_i64(a,uint32(l1))
bm=int64(*_u32(a,uint32(l1+8)))
if bl|bm!=0{goto e
}
Q=int32(*_u8(a,uint32(l1)+12))
R=int32(*_u8(a,uint32(l1)+13))
if Q|R!=0{goto k
}
e:ay=m.G0
b=ay-208
m.G0=b
switch l0-1{case 0:goto l
case 1:goto m
default:}
*(*int32)(unsafe.Add(a,_consts[41]))=5
p=0
a:m.G0=b+208
q=p
b:m.G0=c- -64
return q
k:bi=int32(*_u8(a,uint32(l1)+14))
bj=int32(*_u8(a,uint32(l1)+15))
*_i32(a,uint32(c)+12)=bj
*_i32(a,uint32(c)+8)=bi
*_i32(a,uint32(c)+4)=R
*_i32(a,uint32(c))=Q
aw=Fn37958(m,t+-48,46,9095144,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto c
}
if uint32(l3)<=uint32(aw){goto n
}
ax=aw+1
if ax==0{q=l2
goto b
}
base.MemoryCopy(m,l2,t+-48,ax)
q=l2
goto b
f: *(*int32)(unsafe.Add(a,_consts[41]))=51
p=0
goto a
l:bc=int32(*_u8(a,uint32(l1)))
bd=int32(*_u8(a,uint32(l1)+1))
be=int32(*_u8(a,uint32(l1)+2))
bf=int32(*_u8(a,uint32(l1)+3))
*_i32(a,uint32(b)+12)=bf
*_i32(a,uint32(b)+8)=be
*_i32(a,uint32(b)+4)=bd
*_i32(a,uint32(b))=bc
bg=Fn37958(m,l2,l3,9095146,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto c
}
if uint32(bg)<uint32(l3){p=l2
goto a
}
goto f
m:az=int32(*_u8(a,uint32(l1)+11))
aA=int32(*_u8(a,uint32(l1)+10))
d=8
S=az|aA<<(uint(d)%32)
aB=int32(*_u8(a,uint32(l1)+7))
aC=int32(*_u8(a,uint32(l1)+6))
T=aB|aC<<(uint(d)%32)
aD=int32(*_u8(a,uint32(l1)+5))
aE=int32(*_u8(a,uint32(l1)+4))
U=aD|aE<<(uint(d)%32)
aF=int32(*_u8(a,uint32(l1)+3))
aG=int32(*_u8(a,uint32(l1)+2))
V=aF|aG<<(uint(d)%32)
aH=int32(*_u8(a,uint32(l1)+1))
aI=int32(*_u8(a,uint32(l1)))
W=aH|aI<<(uint(d)%32)
aJ=int32(*_u8(a,uint32(l1)+9))
X=l1+d
aK=int32(*_u8(a,uint32(X)))
Y=aJ|aK<<(uint(d)%32)
Z=int32(*_u8(a,uint32(l1)+12))
bn= *_i64(a,uint32(l1))
bo=int64(*_u32(a,uint32(X)))
if bn|(bo^4294901760)!=0{goto o
}
aQ=int32(*_u8(a,uint32(l1)+13))
aR=int32(*_u8(a,uint32(l1)+14))
aS=int32(*_u8(a,uint32(l1)+15))
*_i32(a,uint32(b+52))=aS
*_i32(a,uint32(b+48))=aR
*_i32(a,uint32(b+44))=aQ
*_i32(a,uint32(b+40))=Z
*_i32(a,uint32(b+36))=S
*_i32(a,uint32(b+32))=Y
*_i32(a,uint32(b)+28)=T
*_i32(a,uint32(b)+24)=U
*_i32(a,uint32(b)+20)=V
*_i32(a,uint32(b)+16)=W
aT=Fn37958(m,b+96,100,9095114,b+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto c
}
p:aV=int32(*_u8(a,uint32(b)+96))
if aV==0{goto d
}
ab=2
j=b+96
aW=9428225
aX=m.G0
e=aX-32
r=0
*_i64(a,uint32(e)+24)=r
*_i64(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=r
*_i64(a,uint32(e))=r
u=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if u==0{goto q
}
aY=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if aY!=0{goto r
}
B=0
s:ah=B+1
a1=int32(*_u8(a,uint32(j+B)))
if a1==u{B=ah
goto s
}
n=ah-1
g:if n<=3{goto t
}
C=n
u:ai=int32(*_u8(a,uint32(b)+97))
if ai==0{goto v
}
aj=ai
k=2
f=C
g=0
w:if aj&255==58{goto x
}
L=f
N=g
y:as=k+1
at=int32(*_u8(a,uint32(b+96+k)))
if at!=0{aj=at
k=as
f=L
g=N
goto w
}
o=L
O=N
au=as
z:if o<4{goto d
}
P=b+96+O
a9=14906
*_u16(a,uint32(P))=uint16(a9)
av=au-(o+O)
if av==0{goto d
}
base.MemoryCopy(m,P+2,P+o,av)
d:ba=Fn37997(m,b+96)
a=m.M
if uint32(l3)<=uint32(ba){goto f
}
bb=Fn37985(m,l2,b+96)
a=m.M
p=l2
goto a
o:aL=int32(*_u8(a,uint32(l1)+15))
aM=int32(*_u8(a,uint32(l1)+14))
aN=int32(*_u8(a,uint32(l1)+13))
*_i32(a,uint32(b+84))=S
*_i32(a,uint32(b+80))=Y
aa=8
*_i32(a,uint32(b+88))=aN|Z<<(uint(aa)%32)
*_i32(a,uint32(b+92))=aL|aM<<(uint(aa)%32)
*_i32(a,uint32(b)+76)=T
*_i32(a,uint32(b)+72)=U
*_i32(a,uint32(b)+68)=V
*_i32(a,uint32(b)+64)=W
aO=Fn37958(m,b+96,100,8432932,b- -64)
a=m.M
aP=m.ExcPending
if aP==0{goto p
}
c:return 0
q:n=0
goto g
r:v=9428226
w=u
A:ac=e+int32(uint32(w)>>3)&28
aZ= *_i32(a,uint32(ac))
ad=1
*_i32(a,uint32(ac))=int32(int64(aZ)|int64(ad<<(uint(w)%32)))
ae=int32(*_u8(a,uint32(v)))
if ae!=0{v=v+ad
w=ae
goto A
}
af=int32(*_u8(a,uint32(j)))
if af==0{A=j
goto h
}
x=j
y=af
B:a0= *_i32(a,uint32(e+int32(uint32(y)>>3)&28))
if int32(uint32(a0)>>(uint(y)%32))&1==0{A=x
goto h
}
z=x+1
ag=int32(*_u8(a,uint32(z)))
if ag!=0{x=z
y=ag
goto B
}
A=z
h:n=A-j
goto g
t:C=ab
goto u
v:o=C
O=0
au=ab
goto z
x:l=k+b+95
a2=9428225
a3=m.G0
h=a3-32
s=0
*_i64(a,uint32(h)+24)=s
*_i64(a,uint32(h)+16)=s
*_i64(a,uint32(h)+8)=s
*_i64(a,uint32(h))=s
D=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if D==0{goto C
}
a4=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if a4!=0{goto D
}
K=0
E:ap=K+1
a7=int32(*_u8(a,uint32(l+K)))
if a7==D{K=ap
goto E
}
i=ap-1
i:a8=base.B2i32(f+base.B2i32(g==0)<i)
if f+base.B2i32(g==0)<i{goto F
}
aq=g
G:if f+base.B2i32(g==0)<i{goto H
}
ar=f
I:L=ar
N=aq
goto y
C:i=0
goto i
D:E=9428226
F=D
J:ak=h+int32(uint32(F)>>3)&28
a5= *_i32(a,uint32(ak))
al=1
*_i32(a,uint32(ak))=int32(int64(a5)|int64(al<<(uint(F)%32)))
am=int32(*_u8(a,uint32(E)))
if am!=0{E=E+al
F=am
goto J
}
an=int32(*_u8(a,uint32(l)))
if an==0{J=l
goto j
}
G=l
H=an
K:a6= *_i32(a,uint32(h+int32(uint32(H)>>3)&28))
if int32(uint32(a6)>>(uint(H)%32))&1==0{J=G
goto j
}
I=G+1
ao=int32(*_u8(a,uint32(I)))
if ao!=0{G=I
H=ao
goto K
}
J=I
j:i=J-l
goto i
F:aq=k-1
goto G
H:ar=i
goto I
n: *(*int32)(unsafe.Add(a,_consts[41]))=51
q=0
goto b
}
func Fn14354(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ah,c,q,b,ai,aj,ak,r,D,E,al,h,am,an,F,ao int32
var G,s,t,ap,H,u,aq,I,i,e,j,J,ar,K,as,at int32
var au,L,av,N,O,aw,ax,P,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,k,aK,aL,v,Q,R,aM,l,aN,aO,S,aP int32
var T,n,aQ,aR,U,aS,w,x,aT,V,y,aU,W,o,f,X int32
var Y,aV,aW,Z,aa,ab,aX,ac,aY,aZ,a0,z,A,a1,ad,B int32
var a2,ae,p,g,d int32
var C,a3,a4,af,ag,a5 int64
ah=m.G0
c=ah-144
m.G0=c
q=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(68)))
b=Fn38022(m,q)
a=m.M
if b==0{goto f
}
ai=int32(*_u8(a,uint32(b-4)))
if ai&3==0{goto f
}
if q==0{goto f
}
base.MemoryFill(m,b,int32(0),q)
f:if b!=0{goto n
}
o:d= -1
a:m.G0=c+144
return d
g:aZ= *_i32(a,uint32(b))
if aZ== -1{d=b
goto a
}
a0= *_i32(a,uint32(b)+4)
if k|base.B2i32(a0== -1)!=0{d=b
goto a
}
if J==0{d=b
goto a
}
if base.B2i32(af!=ag)==0{d=b
goto a
}
if C==13567081076318823{d=b
goto a
}
z=Fn37846(m,c+32)
a=m.M
if z== -1{goto i
}
A=Fn37846(m,c)
a=m.M
if A== -1{goto i
}
a1=int32(*_u8(a,uint32(z)+uint32(_consts[74])))
if uint32(a1)<216{goto p
}
i: *(*int32)(unsafe.Add(a,_consts[41]))=28
g= -1
b: *_i32(a,uint32(b)+8)=g
d=b
goto a
q: *_i32(a,uint32(b)+28)=1
*_i32(a,uint32(b)+16)=Q+23790852
goto g
n: *_i32(a,uint32(b)+8)= -1
*_i64(a,uint32(b))= -1
aj=Fn14355(m,c+32,l0,b)
a=m.M
if aj==0{goto j
}
ak=Fn14355(m,c,l1,c+76)
a=m.M
if ak==0{goto j
}
r=0
r:D=r*260
E= *_i32(a,uint32(D)+uint32(_consts[75]))
al=int32(*_u8(a,uint32(E)))
if al!=0{goto s
}
t:G=r+1
if G!=23{r=G
goto r
}
*_i32(a,uint32(b)+12)=0
s=Fn37846(m,9304314)
a=m.M
if s== -1{goto k
}
t=Fn37846(m,c)
a=m.M
if t== -1{goto k
}
ap=int32(*_u8(a,uint32(s)+uint32(_consts[74])))
if uint32(ap)<216{goto u
}
k: *(*int32)(unsafe.Add(a,_consts[41]))=28
e= -1
c: *_i32(a,uint32(b))=e
if e== -1{goto d
}
v:j=23790640
w:J=Fn37990(m,c,j)
a=m.M
if J!=0{goto x
}
y:C= *_i64(a,uint32(c))
at=base.B2i32(C==13567081076318823)
*_u8(a,uint32(b)+34)=uint8(at)
au= *_i32(a,uint32(c))
L=1784903013
av=int32(*_u16(a,uint32(c)+4))
N=112
O=0
*_u8(a,uint32(b)+35)=uint8(base.B2i32(au^L|(av^N)==O))
aw= *_i32(a,uint32(c)+32)
ax=int32(*_u16(a,uint32(c)+36))
*_u8(a,uint32(b)+36)=uint8(base.B2i32(aw^L|(ax^N)==O))
if C==13567081076318823{goto z
}
A:az= *_i32(a,uint32(c)+32)
aA=int32(*_u16(a,uint32(c)+36))
if az^828798069|(aA^54)==0{goto B
}
aD= *_i32(a,uint32(c)+32)
aE=int32(*_u16(a,uint32(c)+36))
if aD^862352501|(aE^50)==0{goto C
}
aG=int32(*_u8(a,uint32(c)+36))
aH= *_i32(a,uint32(c)+32)
if aG|(aH^846422901)!=0{k=0
goto h
}
aI= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(c)+35)=aI
aJ= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(c)+32)=aJ
k=0
h:aK=int32(*(*uint16)(unsafe.Add(a,_consts[78])))
*_u16(a,uint32(b)+62)=uint16(aK)
aL=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
*_u8(a,uint32(b)+64)=uint8(aL)
a3= *_i64(a,uint32(c)+32)
a4=int64(*_u16(a,uint32(c)+40))
af=a3^7652233899441877865|(a4^112)
ag=0
*_u8(a,uint32(b)+61)=uint8(base.B2i32(af==ag))
v=0
D:Q=v*260
R= *_i32(a,uint32(Q)+uint32(_consts[75]))
aM=int32(*_u8(a,uint32(R)))
if aM!=0{goto E
}
F:T=v+1
if T!=23{v=T
goto D
}
*_i32(a,uint32(b)+16)=0
n=23790668
G:aQ=Fn37990(m,c+32,n)
a=m.M
if aQ==0{goto H
}
aR=Fn37997(m,n)
a=m.M
U=aR+n+1
aS=int32(*_u8(a,uint32(U)))
if aS!=0{n=U
goto G
}
w=Fn37846(m,c+32)
a=m.M
if w== -1{goto l
}
x=Fn37846(m,9304314)
a=m.M
if x== -1{goto l
}
aT=int32(*_u8(a,uint32(w)+uint32(_consts[74])))
if uint32(aT)<216{goto I
}
l: *(*int32)(unsafe.Add(a,_consts[41]))=28
f= -1
e: *_i32(a,uint32(b)+4)=f
if f!= -1{goto g
}
d:aW= *(*int32)(unsafe.Add(a,_consts[41]))
Z= *_i32(a,uint32(b))
if Z!= -1{goto J
}
K:aa= *_i32(a,uint32(b)+4)
if aa!= -1{goto L
}
M:ab= *_i32(a,uint32(b)+8)
if ab!= -1{goto N
}
O:aX= *_i32(a,uint32(b)+20)
Fn38023(m,aX)
a=m.M
ac= *_i32(a,uint32(b)+24)
aY= *_i32(a,uint32(b)+20)
if ac!=aY{goto P
}
Q:Fn38023(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[41]))=aW
goto o
R: *_i32(a,uint32(b)+12)=D+23790852
goto v
j: *(*int32)(unsafe.Add(a,_consts[41]))=28
goto d
s:h=E
S:am=Fn37990(m,c,h)
a=m.M
if am==0{goto R
}
an=Fn37997(m,h)
a=m.M
F=an+h+1
ao=int32(*_u8(a,uint32(F)))
if ao!=0{h=F
goto S
}
goto t
u:H=1
u=s<<(uint(H)%32)|t<<16|H
aq=int32(*_u8(a,uint32(t)+uint32(_consts[74])))
I=aq-202
if 8<uint32(I){goto T
}
if int32(1)<<(uint(I)%32)&263==0{goto U
}
i=Fn38022(m,8)
a=m.M
if i==0{goto V
}
*_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i))=u
e=i
goto c
T:e=u
goto c
U:e=u
goto c
V:e= -1
goto c
x:ar=Fn37997(m,j)
a=m.M
K=ar+j+1
as=int32(*_u8(a,uint32(K)))
if as!=0{j=K
goto w
}
goto y
z:P=Fn14356(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto m
}
*_i32(a,uint32(b)+24)=P
if P==0{goto d
}
goto A
m:return 0
B:aB=2
*_u8(a,uint32(b)+60)=uint8(aB)
aC=65279
*_u16(a,uint32(b)+56)=uint16(aC)
*_i64(a,uint32(c)+32)=28547952660608117
k=1
goto h
C:aF=4
*_u8(a,uint32(b)+60)=uint8(aF)
*_i32(a,uint32(b)+56)=65279
*_i64(a,uint32(c)+32)=28547935514293365
k=1
goto h
E:l=R
W:aN=Fn37990(m,c+32,l)
a=m.M
if aN==0{goto q
}
aO=Fn37997(m,l)
a=m.M
S=aO+l+1
aP=int32(*_u8(a,uint32(S)))
if aP!=0{l=S
goto W
}
goto F
H:a5= *_i64(a,uint32(c)+32)
if a5==13567081076318823{goto X
}
X=2
Y: *_i32(a,uint32(b)+28)=X
Y=Fn14356(m,c+32)
a=m.M
aV=m.ExcPending
if aV!=0{goto m
}
if Y==0{goto d
}
*_i32(a,uint32(b)+20)=Y
goto g
I:V=1
y=w<<(uint(V)%32)|x<<16|V
aU=int32(*_u8(a,uint32(x)+uint32(_consts[74])))
W=aU-202
if 8<uint32(W){goto Z
}
if int32(1)<<(uint(W)%32)&263==0{goto aa
}
o=Fn38022(m,8)
a=m.M
if o==0{goto ab
}
*_i32(a,uint32(o)+4)=0
*_i32(a,uint32(o))=y
f=o
goto e
Z:f=y
goto e
aa:f=y
goto e
ab:f= -1
goto e
X:X=3
goto Y
J:Fn37849(m,Z)
a=m.M
goto K
L:Fn37849(m,aa)
a=m.M
goto M
N:Fn37849(m,ab)
a=m.M
goto O
P:Fn38023(m,ac)
a=m.M
goto Q
p:ad=1
B=z<<(uint(ad)%32)|A<<16|ad
a2=int32(*_u8(a,uint32(A)+uint32(_consts[74])))
ae=a2-202
if 8<uint32(ae){goto ac
}
if int32(1)<<(uint(ae)%32)&263==0{goto ad
}
p=Fn38022(m,8)
a=m.M
if p==0{goto ae
}
*_i32(a,uint32(p)+4)=0
*_i32(a,uint32(p))=B
g=p
goto b
ac:g=B
goto b
ad:g=B
goto b
ae:g= -1
goto b
}
func Fn14548(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var X,Y,Z,aa,ab,o,G,H,ac,b,d,ad,ae,af,ag,s int32
var g,I,p,ah,t,k,ai,aj,ak,u,al,am,v,l,an,J int32
var ao,K,ap,aq,c,h,w,ar,as,L,x,y,at,au,av,aw int32
var i,ax,ay,z,az,N,aA,A,O,aB,P,aC,aD,j,aE,q int32
var aF,B,aG,aH,Q,aI,aJ,C,aK,aL,aM,e,D,E,r,F int32
var R,S,aN,T,aO,n,aP,aQ,f,U,aR,V,W,aS,aT int32
X=m.G0
Y=m.G4
if X-Y<65536{goto s
}
Z=m.G0
m.G0=Z-32
aa= *_i32(a,uint32(l1)+28)
ab=int32(*_u8(a,uint32(aa)+16))
if ab&1!=0{goto c
}
o= *_i32(a,uint32(l0)+68)
G=0
*_i32(a,uint32(o)+100)=G
H=Fn14735(m,l0,G)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if H!=0{goto t
}
V=l1
u:W=0
Fn14607(m,l0,V,W,602,W)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c:aT=m.G0
m.G0=aT+32
return
s:base.Wasm_trap_unreachable()
for{}
a:return
t:b=l1
d=H
v:ad= *_i32(a,uint32(d)+28)
ae= *_i32(a,uint32(b)+28)
if ad!=ae{goto i
}
af= *_i32(a,uint32(d)+44)
if af!=6{goto i
}
Fn14716(m,l0,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+56)=1
goto c
w:V=f
goto u
i:s= *_i32(a,uint32(d)+44)
if 13<uint32(s){goto e
}
if int32(1)<<(uint(s)%32)&7948==0{goto x
}
*_i32(a,uint32(d))=b
t= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d)+4)=t
if t==0{goto j
}
*_i32(a,uint32(t)+8)=d
k: *_i32(a,uint32(b)+16)=d
y:l=1
d:if l!=0{f=b
goto b
}
if d==0{goto z
}
an= *_i32(a,uint32(d)+44)
J=base.B2i32(an==4)
A:if J!=0{goto B
}
c=d
C:h= *_i32(a,uint32(c)+28)
if h==0{n=c
goto f
}
w= *_i32(a,uint32(c)+44)
if w==6{goto D
}
E:aw= *_i32(a,uint32(h))
switch aw-20{case 0:goto F
default:case 6,12:e=c
D=w
goto G
}
H:aG= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(aG)+12)=1
aH= *_i32(a,uint32(c)+28)
Q= *_i32(a,uint32(aH)+16)
if Q&24==0{goto I
}
if Q&16==0{goto J
}
K:C=Fn14731(m,l0,26)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn14607(m,l0,b,C,609,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(C)+44)
e=C
D=aM
G:if D==6{n=e
goto f
}
*_i32(a,uint32(e))=b
E= *_i32(a,uint32(b)+16)
*_i32(a,uint32(e)+4)=E
if E!=0{goto L
}
*_i32(a,uint32(b)+12)=e
M: *_i32(a,uint32(b)+16)=e
r= *_i32(a,uint32(e)+28)
if r==0{f=b
goto b
}
F= *_i32(a,uint32(l0)+68)
R= *_i32(a,uint32(r)+16)
if R&1!=0{goto N
}
if R&16!=0{goto g
}
*_i32(a,uint32(F)+16)=0
g:if D==7{f=b
goto b
}
T= *_i32(a,uint32(r)+20)
if T==0{f=b
goto b
}
*_i32(a,uint32(F)+72)=e
m.T0[T].(func(*base.Module,int32,int32,int32))(m,l0,e,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f=b
b:U=Fn14735(m,l0,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if U!=0{b=f
d=U
goto v
}
goto w
l: *_i32(a,uint32(d))=g
*_i32(a,uint32(d)+4)=0
*_i32(a,uint32(d)+8)=p
*_i32(a,uint32(g)+12)=d
goto y
O: *_i32(a,uint32(g)+16)=d
goto l
j: *_i32(a,uint32(b)+12)=d
goto k
e:k=0
ai= *_i32(a,uint32(d)+28)
if ai==k{l=k
goto d
}
aj=Fn14580(m,d)
a=m.M
if aj==0{l=k
goto d
}
ak=Fn14583(m,d)
a=m.M
if ak==0{l=k
goto d
}
u= *_i32(a,uint32(d)+28)
if u!=0{goto P
}
Q:am=int32(*_u8(a,uint32(u)+9))
if am&224==0{l=k
goto d
}
*_i32(a,uint32(d))=b
v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d)+4)=v
if v==0{goto j
}
*_i32(a,uint32(v)+8)=d
goto k
x:if s!=13{goto e
}
g=b
R:if g==0{goto e
}
I= *_i32(a,uint32(g))
if I!=0{g=I
goto R
}
p= *_i32(a,uint32(g)+12)
if p==0{goto O
}
ah= *_i32(a,uint32(p)+44)
if ah==13{goto e
}
*_i32(a,uint32(p)+4)=d
goto l
P:al= *_i32(a,uint32(u))
if al!=0{l=k
goto d
}
goto Q
z:J=0
goto A
B:ao= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ao)+12)=1
K=Fn14731(m,l0,32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn14607(m,l0,b,K,609,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=K
goto C
f:Fn14607(m,l0,b,n,565,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn14716(m,l0,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
f=b
goto b
D:ar= *_i32(a,uint32(h))
if ar==37{goto S
}
L=b
T:x= *_i32(a,uint32(L))
if x==0{goto U
}
y= *_i32(a,uint32(x)+28)
if y!=0{goto V
}
W:if y!=h{L=x
goto T
}
Fn14607(m,l0,b,c,601,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(av)+12)=1
goto c
S:as= *_i32(a,uint32(l0)+uint32(_consts[80]))
*_i32(a,uint32(l0)+uint32(_consts[80]))=as|1
n=c
goto f
U:if c==0{goto H
}
goto E
V:at= *_i32(a,uint32(y))
if at==16{n=c
goto f
}
goto W
F:i= *_i32(a,uint32(b))
*_i32(a,uint32(c))=i
ax= *_i32(a,uint32(b)+12)
if ax!=0{goto X
}
az= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=az
*_i32(a,uint32(b)+4)=c
*_i32(a,uint32(c)+8)=b
N= *_i32(a,uint32(c)+4)
if N!=0{goto Y
}
Z:aA= *_i32(a,uint32(i)+12)
if aA!=b{goto m
}
*_i32(a,uint32(i)+12)=c
m: *_i32(a,uint32(o)+20)=0
A= *_i32(a,uint32(l0)+68)
O= *_i32(a,uint32(h)+16)
if O&1!=0{goto aa
}
if O&16!=0{goto n
}
*_i32(a,uint32(A)+16)=0
n:P= *_i32(a,uint32(h)+20)
if P==0{goto h
}
if w==7{goto h
}
*_i32(a,uint32(A)+72)=c
m.T0[P].(func(*base.Module,int32,int32,int32))(m,l0,c,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
h: *_i32(a,uint32(o)+20)=1
aD= *_i32(a,uint32(i)+16)
if aD!=c{f=b
goto b
}
j=Fn14731(m,l0,31)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
q= *_i32(a,uint32(c))
*_i32(a,uint32(j))=q
if q==0{goto o
}
aF= *_i32(a,uint32(q)+16)
if aF!=c{goto o
}
*_i32(a,uint32(q)+16)=j
p: *_i32(a,uint32(j)+4)=c
*_i32(a,uint32(c)+8)=j
f=j
goto b
X:if i==0{goto q
}
ay= *_i32(a,uint32(i)+16)
if ay!=b{goto q
}
*_i32(a,uint32(i)+16)=c
r: *_i32(a,uint32(c)+4)=b
*_i32(a,uint32(b)+8)=c
goto m
q:z= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=z
if z==0{goto r
}
*_i32(a,uint32(z)+4)=c
goto r
Y: *_i32(a,uint32(N)+8)=c
goto Z
aa: *_i32(a,uint32(A)+8)=0
aB= *_i32(a,uint32(h)+20)
if aB!=0{goto n
}
goto h
o:B= *_i32(a,uint32(c)+8)
*_i32(a,uint32(j)+8)=B
if B==0{goto p
}
*_i32(a,uint32(B)+4)=j
goto p
I:Fn14607(m,l0,b,c,638,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto c
J:aJ= *_i32(a,uint32(o)+20)
if aJ!=0{goto c
}
goto K
L: *_i32(a,uint32(E)+8)=e
goto M
N:S=0
*_i32(a,uint32(F)+8)=S
aN= *_i32(a,uint32(r)+20)
if aN==S{f=b
goto b
}
goto g
goto g
}
func Fn14786(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var H,at,j,k,l,n,o,au,f,y,p,I,q,r,s,J int32
var av,b,t,c,K,aw,u,L,ax,v,N,ay,w,O,az,P int32
var aA,Q,aB,R,aC,x,S,aD,T,aE,U,aF,V,aG,W,aH int32
var X,aI,Y,aJ,Z,aK,aa,aL,ab,ac,d,ad,ae,z,af,aM int32
var ag,aN,A,ah,ai,aj,e,aO,g,ak,aP,h,aQ,al,aR,aS int32
var am,aT,aU,an,aV,ao,ap,B,C,i,aW,aX,aY,aZ,D,E int32
var aq,F,ar,G,a0,a1,as int32
H=0
at= *_i32(a,uint32(l1))
j=at<<2+4
if l3==H{goto c
}
k=l2+l3
base.MemoryFill(m,l5,int32(0),int32(4096))
if l3<20{goto d
}
l=l5+3072
n=l5+2048
o=l5+1024
au= *_i32(a,uint32(l2))
f=au
y=H
e:p=l2+y
I=4
q= *_i32(a,uint32(p+I))
r=255
s=2
J=l5+f&r<<(uint(s)%32)
av= *_i32(a,uint32(J))
b=1
*_i32(a,uint32(J))=av+b
t=6
c=1020
K=o+int32(uint32(f)>>(uint(t)%32))&c
aw= *_i32(a,uint32(K))
*_i32(a,uint32(K))=aw+b
u=14
L=n+int32(uint32(f)>>(uint(u)%32))&c
ax= *_i32(a,uint32(L))
*_i32(a,uint32(L))=ax+b
v=22
N=l+int32(uint32(f)>>(uint(v)%32))&c
ay= *_i32(a,uint32(N))
*_i32(a,uint32(N))=ay+b
w= *_i32(a,uint32(p+8))
O=l5+q&r<<(uint(s)%32)
az= *_i32(a,uint32(O))
*_i32(a,uint32(O))=az+b
P=o+int32(uint32(q)>>(uint(t)%32))&c
aA= *_i32(a,uint32(P))
*_i32(a,uint32(P))=aA+b
Q=n+int32(uint32(q)>>(uint(u)%32))&c
aB= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=aB+b
R=l+int32(uint32(q)>>(uint(v)%32))&c
aC= *_i32(a,uint32(R))
*_i32(a,uint32(R))=aC+b
x= *_i32(a,uint32(p+12))
S=l5+w&r<<(uint(s)%32)
aD= *_i32(a,uint32(S))
*_i32(a,uint32(S))=aD+b
T=o+int32(uint32(w)>>(uint(t)%32))&c
aE= *_i32(a,uint32(T))
*_i32(a,uint32(T))=aE+b
U=n+int32(uint32(w)>>(uint(u)%32))&c
aF= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aF+b
V=l+int32(uint32(w)>>(uint(v)%32))&c
aG= *_i32(a,uint32(V))
*_i32(a,uint32(V))=aG+b
W=16
aH= *_i32(a,uint32(p+W))
X=l5+x&r<<(uint(s)%32)
aI= *_i32(a,uint32(X))
*_i32(a,uint32(X))=aI+b
Y=o+int32(uint32(x)>>(uint(t)%32))&c
aJ= *_i32(a,uint32(Y))
*_i32(a,uint32(Y))=aJ+b
Z=n+int32(uint32(x)>>(uint(u)%32))&c
aK= *_i32(a,uint32(Z))
*_i32(a,uint32(Z))=aK+b
aa=l+int32(uint32(x)>>(uint(v)%32))&c
aL= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=aL+b
ab=y+W
ac=l2+ab
if uint32(ac+I)<uint32(k-15){f=aH
y=ab
goto e
}
d=ac
f:if uint32(k)<=uint32(d){goto a
}
ad=k-d
ae=ad&3
if ae!=0{goto g
}
aj=d
h:if 4294967292<uint32(d-k){goto a
}
e=aj
i:aO=int32(*_u8(a,uint32(e)))
g=2
ak=l5+aO<<(uint(g)%32)
aP= *_i32(a,uint32(ak))
h=1
*_i32(a,uint32(ak))=aP+h
aQ=int32(*_u8(a,uint32(e+h)))
al=l5+aQ<<(uint(g)%32)
aR= *_i32(a,uint32(al))
*_i32(a,uint32(al))=aR+h
aS=int32(*_u8(a,uint32(e+g)))
am=l5+aS<<(uint(g)%32)
aT= *_i32(a,uint32(am))
*_i32(a,uint32(am))=aT+h
aU=int32(*_u8(a,uint32(e+3)))
an=l5+aU<<(uint(g)%32)
aV= *_i32(a,uint32(an))
*_i32(a,uint32(an))=aV+h
ao=e+4
if ao!=d+ad{e=ao
goto i
}
a:ap=0
B=ap
C=ap
j:i=l5+C
aW= *_i32(a,uint32(i))
aX= *_i32(a,uint32(i+3072))
aY= *_i32(a,uint32(i+2048))
aZ= *_i32(a,uint32(i+1024))
D=aW+(aX+(aY+aZ))
*_i32(a,uint32(i))=D
if uint32(B)<uint32(D){goto k
}
E=B
l:aq=C+4
if aq!=1024{B=E
C=aq
goto j
}
F=l5+1020
ar=256
m:G=ar-1
a0= *_i32(a,uint32(F))
if a0==0{F=F-4
ar=G
goto m
}
if l4!=0{goto n
}
o: *_i32(a,uint32(l1))=G
if j!=0{goto p
}
q:return E
b:return as
c:if j!=0{goto r
}
s: *_i32(a,uint32(l1))=0
as=0
goto b
r:base.MemoryFill(m,l0,int32(0),j)
goto s
d:d=l2
goto f
g:z=d
af=ae
t:aM=int32(*_u8(a,uint32(z)))
ag=l5+aM<<2
aN= *_i32(a,uint32(ag))
A=1
*_i32(a,uint32(ag))=aN+A
ah=z+A
ai=af-A
if ai!=0{z=ah
af=ai
goto t
}
aj=ah
goto h
k:E=D
goto l
n:a1= *_i32(a,uint32(l1))
if uint32(a1)<uint32(G){as= -48
goto b
}
goto o
p:base.MemoryCopy(m,l0,l5,j)
goto q
}
func Fn15236(m*base.Module,l0 int32){a:=m.M
var G,ae,e,f,H,I,J,af,ag,K,b,h,u,L,ah,ai int32
var N,aj,i,v,g,j,O,ak,al,am,an,ao,k,ap,w,aq int32
var l,ar,P,c,Q,n,x,o,p,R,as,at,au,av,aw,y int32
var ax,z,S,d,T,q,A,r,s,U,ay,az,aA,aB,aC,V int32
var W,aD,aE,aF,aG,aH,X,aI,aJ,Y,B,Z,C,aK,aL,aM int32
var aN,aa,D,ab,E,aO,aP,aQ,aR,ac,F,ad,t,aS int32
_,_,_,_,_,_=ah,an,av,aB,aL,aP
G=0
ae=m.G0
e=ae-32
m.G0=e
f= *_i32(a,uint32(l0)+36)
H= *_i32(a,uint32(f)+16)
I=9
J=H+I
*_i32(a,uint32(f)+16)=J
af= *_i32(a,uint32(f)+32)
*_i32(a,uint32(f)+32)=af+I
*_i32(a,uint32(e)+28)=G
ag=int32(*_u8(a,uint32(H)+9))
if ag!=0{goto k
}
K=0
l:b=f
h=J
u=K
L=G
i:if u==0{goto m
}
i=h
v=h
g=L
n:j=int32(*_u8(a,uint32(i)))
if j==32{goto c
}
if 2<=uint32((j-9)&255){goto o
}
if j!=10{goto c
}
O=1
*_i32(a,uint32(b)+32)=O
ak= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=ak+O
p:ac=g+1
if ac<g{goto q
}
F=ac
r:ad=1
t=i+ad
aS=int32(*_u8(a,uint32(t)))
if aS!=0{i=t
v=v+ad
g=F
goto n
}
*_i32(a,uint32(b)+16)=t
h=t
u=0
L=F
goto i
k:K=1
goto l
m:ah=Fn15280(m,l0)
a=m.M
ai=m.ExcPending
if ai==0{N= *_i32(a,uint32(l0)+36)
aj= *_i32(a,uint32(N)+16)
b=N
h=aj
u=1
goto i
}
a:return
c:aR= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aR+1
goto p
s: *_i32(a,uint32(b)+16)=i
if 5<=g{goto t
}
if g!=0{goto b
}
*_i32(a,uint32(e)+16)=9828439
k=0
Fn15275(m,l0,1,65,3,k,k,k,k,8635152,e+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:w=Fn15199(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if w==0{goto u
}
v: *_i32(a,uint32(l0)+220)=w
P=0
w:c= *_i32(a,uint32(l0)+36)
Q= *_i32(a,uint32(c)+16)
n=Q
x=Q
o=P
x:p=int32(*_u8(a,uint32(n)))
if p==32{goto d
}
if 2<=uint32((p-9)&255){goto y
}
if p!=10{goto d
}
R=1
*_i32(a,uint32(c)+32)=R
as= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=as+R
z:aa=o+1
if aa<o{goto A
}
D=aa
B:ab=1
E=n+ab
aO=int32(*_u8(a,uint32(E)))
if aO!=0{n=E
x=x+ab
o=D
goto x
}
*_i32(a,uint32(c)+16)=E
aP=Fn15280(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
P=D
goto w
o:if j!=13{goto s
}
goto c
t:al=int32(*_u8(a,uint32(b)+52))
if al&64!=0{goto b
}
am= *_i32(a,uint32(b)+20)
if 249<am-v{goto b
}
an=Fn15280(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
u: *_i32(a,uint32(e))=9833770
l=0
Fn15275(m,l0,1,68,3,l,l,l,l,8635152,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto v
d:aN= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=aN+1
goto z
C: *_i32(a,uint32(c)+16)=n
if o<5{goto e
}
at=int32(*_u8(a,uint32(c)+52))
if at&64!=0{goto e
}
au= *_i32(a,uint32(c)+20)
if 249<au-x{goto e
}
av=Fn15280(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e:y=Fn15219(m,l0,e+28,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
z= *_i32(a,uint32(e)+28)
if y|z!=0{goto D
}
E: *_i32(a,uint32(l0)+228)=z
*_i32(a,uint32(l0)+224)=y
S=0
F:d= *_i32(a,uint32(l0)+36)
T= *_i32(a,uint32(d)+16)
q=T
A=T
r=S
G:s=int32(*_u8(a,uint32(q)))
if s==32{goto f
}
if 2<=uint32((s-9)&255){goto H
}
if s!=10{goto f
}
U=1
*_i32(a,uint32(d)+32)=U
ay= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=ay+U
I:Y=r+1
if Y<r{goto J
}
B=Y
K:Z=1
C=q+Z
aK=int32(*_u8(a,uint32(C)))
if aK!=0{q=C
A=A+Z
r=B
goto G
}
*_i32(a,uint32(d)+16)=C
aL=Fn15280(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
S=B
goto F
y:if p!=13{goto C
}
goto d
D: *_i32(a,uint32(l0)+88)=1
goto E
f:aJ= *_i32(a,uint32(d)+32)
*_i32(a,uint32(d)+32)=aJ+1
goto I
L: *_i32(a,uint32(d)+16)=q
if r<5{goto g
}
az=int32(*_u8(a,uint32(d)+52))
if az&64!=0{goto g
}
aA= *_i32(a,uint32(d)+20)
if 249<aA-A{goto g
}
aB=Fn15280(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g:V= *_i32(a,uint32(l0))
if V==0{goto h
}
W= *_i32(a,uint32(V))
if W==0{goto h
}
aD= *_i32(a,uint32(l0)+212)
if aD!=0{goto h
}
aE= *_i32(a,uint32(l0)+4)
m.T0[W].(func(*base.Module,int32,int32,int32,int32))(m,aE,w,z,y)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
h:aG= *_i32(a,uint32(l0)+36)
aH= *_i32(a,uint32(aG)+16)
X=int32(*_u8(a,uint32(aH)))
if X==62{goto j
}
if X==91{goto j
}
Fn15278(m,l0,61,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
j:m.G0=e+32
return
H:if s!=13{goto L
}
goto f
J:B=2147483647
goto K
A:D=2147483647
goto B
q:F=2147483647
goto r
}
func Fn15716(m*base.Module,l0 int32){a:=m.M
var X,Y,Z,k,aa,l,ab,ac,n,ad,o,ae,af,p,ag,q int32
var ah,r,s,f,t,u,ai,v,aj,ak,g,w,al,x,am,an int32
var ao,y,z,ap,d,A,aq,ar,B,as,at,h,au,av,C,aw int32
var ax,D,c,ay,E,F,b,az,aA,aB,aC,aD,G,aE,H,aF int32
var I,i,e,aG,aH,aI,aJ,aK,J,aL,K,aM,aN,L,aO,aP int32
var N,aQ,aR,O,aS,P,aT,aU,Q,aV,aW,aX,aY,R,S,aZ int32
var a0,a1,j,a2,a3,a4,a5,T,a6,a7,U,a8,V,a9,ba,W int32
var bb,bc,bd,be int32
_=as
X=m.G0
Y=m.G4
if X-Y<65536{goto j
}
Z=m.G0
m.G0=Z-32
if l0!=0{goto k
}
l:be=m.G0
m.G0=be+32
return
j:base.Wasm_trap_unreachable()
for{}
k:k= *_i32(a,uint32(l0)+116)
if k!=0{goto m
}
n:l= *_i32(a,uint32(l0)+120)
if l!=0{goto o
}
p:n= *_i32(a,uint32(l0)+152)
if n!=0{goto q
}
r:o= *_i32(a,uint32(l0)+140)
if o!=0{goto s
}
t:p= *_i32(a,uint32(l0)+136)
if p!=0{goto u
}
v:q= *_i32(a,uint32(l0)+160)
if q!=0{goto w
}
x:r= *_i32(a,uint32(l0)+176)
if r!=0{goto y
}
z:ao= *_i32(a,uint32(l0))
if l0!=0{goto A
}
y=0
B:if y!=0{goto C
}
D:j= *_i32(a,uint32(l0)+20)
if j==0{goto b
}
a2= *_i32(a,uint32(l0)+88)
a3= *_i32(a,uint32(j)+296)
if a2==a3{goto E
}
F:a4=int32(*_u8(a,uint32(l0)+12))
if a4&2==0{goto b
}
Fn15304(m,j)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
b:T= *_i32(a,uint32(l0)+24)
if T!=0{goto G
}
H:U= *_i32(a,uint32(l0)+84)
if U!=0{goto I
}
J:V= *_i32(a,uint32(l0)+104)
if V!=0{goto K
}
L:W= *_i32(a,uint32(l0)+88)
if W!=0{goto M
}
c:bc= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[bc].(func(*base.Module,int32))(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto l
m:Fn15790(m,k)
a=m.M
aa=m.ExcPending
if aa==0{*_i32(a,uint32(l0)+116)=0
goto n
}
a:return
o:ab= *_i32(a,uint32(l0)+124)
if ab==0{goto N
}
O: *_i32(a,uint32(l0)+120)=0
goto p
N:Fn15847(m,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto O
q:Fn15992(m,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+152)=0
goto r
s:ae= *_i32(a,uint32(l0)+144)
if ae==0{goto P
}
Q: *_i32(a,uint32(l0)+140)=0
goto t
P:Fn15886(m,o)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto Q
u:Fn15880(m,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+136)=0
goto v
w:Fn16111(m,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto x
y:s= *_i32(a,uint32(l0)+168)
if 0<s{goto R
}
x=r
S:am= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[am].(func(*base.Module,int32))(m,x)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto z
R:f=0
t=s
u=0
T:ai= *_i32(a,uint32(l0)+176)
v= *_i32(a,uint32(ai+f))
if v!=0{goto U
}
g=t
V:w=u+1
if w<g{f=f+4
t=g
u=w
goto T
}
al= *_i32(a,uint32(l0)+176)
x=al
goto S
U:Fn15686(m,v)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0)+168)
g=ak
goto V
A:y=base.B2i32(ao!=4)
goto B
C: *_i32(a,uint32(l0))=4
*_i64(a,uint32(l0)+64)=0
z= *_i32(a,uint32(l0)+76)
if z!=0{goto W
}
X:d= *_i32(a,uint32(l0)+20)
if d==0{goto d
}
A= *_i32(a,uint32(d)+160)
if A==0{c=d
goto e
}
aq= *_i32(a,uint32(d)+156)
if aq<=0{c=d
goto e
}
ar= *_i32(a,uint32(d)+152)
if 0<ar{goto Y
}
C=A
Z:aw= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[aw].(func(*base.Module,int32))(m,C)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
D= *_i32(a,uint32(l0)+20)
*_i64(a,uint32(D)+156)=0
c=D
e:if c==0{goto f
}
*_i32(a,uint32(c)+212)=2
ay= *_i32(a,uint32(c)+84)
if ay!=0{goto f
}
E=111
*_i32(a,uint32(c)+388)=E
*_i32(a,uint32(c)+84)=E
*_i32(a,uint32(c)+12)=0
f:F= *_i32(a,uint32(l0)+20)
b= *_i32(a,uint32(F)+8)
if b==0{goto d
}
az= *_i32(a,uint32(l0)+80)
if az!=0{goto aa
}
aA= *(*int32)(unsafe.Add(a,_consts[81]))
if aA==0{goto g
}
aB= *(*int32)(unsafe.Add(a,_consts[82]))
if aB==0{goto g
}
aC= *(*int32)(unsafe.Add(a,_consts[82]))
m.T0[aC].(func(*base.Module,int32))(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g:G= *_i32(a,uint32(b)+64)
if G!=0{goto ab
}
ac: *_i32(a,uint32(b)+64)=0
H= *_i32(a,uint32(b)+68)
if H!=0{goto ad
}
ae:I=0
*_i32(a,uint32(b)+68)=I
i= *_i32(a,uint32(b)+44)
e= *_i32(a,uint32(b)+48)
if e==I{goto h
}
if i==e{goto h
}
Fn15401(m,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+48)=0
Fn15358(m,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
h:if i!=0{goto af
}
ag:J= *_i32(a,uint32(b)+12)
if J!=0{goto ah
}
ai:K= *_i32(a,uint32(b)+56)
if K!=0{goto aj
}
ak:L= *_i32(a,uint32(b)+8)
if L!=0{goto al
}
am:N= *_i32(a,uint32(b)+60)
if N!=0{goto an
}
ao:O= *_i32(a,uint32(b)+52)
if O!=0{goto ap
}
aq:P= *_i32(a,uint32(b)+72)
if P!=0{goto ar
}
as:Q= *_i32(a,uint32(b)+80)
if Q!=0{goto at
}
au:aW= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[aW].(func(*base.Module,int32))(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(l0)+20)
R=aY
av: *_i32(a,uint32(R)+8)=0
d:S= *_i32(a,uint32(l0)+28)
if S==0{goto i
}
aZ=int32(*_u8(a,uint32(l0)+12))
if aZ&1==0{goto i
}
Fn15548(m,S)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=a1-1
i:goto D
W:Fn15359(m,z)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+76)=0
goto X
Y:B=d
aw:as=Fn15527(m,B+108)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
au= *_i32(a,uint32(h)+152)
if 0<au{B=h
goto aw
}
av= *_i32(a,uint32(h)+160)
C=av
goto Z
aa:R=F
goto av
ab:Fn15506(m,G)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto ac
ad:Fn15513(m,H)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto ae
af:aI= *_i32(a,uint32(b)+44)
Fn15401(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(b)+44)=0
Fn15358(m,i)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto ag
ah:Fn15704(m,l0,J)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto ai
aj:aM= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[aM].(func(*base.Module,int32))(m,K)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto ak
al:aO= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[aO].(func(*base.Module,int32))(m,L)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto am
an:aQ= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[aQ].(func(*base.Module,int32))(m,N)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto ao
ap:Fn15356(m,O)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto aq
ar:aT= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[aT].(func(*base.Module,int32))(m,P)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto as
at:Fn15097(m,Q)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto au
E: *_i32(a,uint32(l0)+88)=0
goto F
G:a6= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[a6].(func(*base.Module,int32))(m,T)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto H
I:Fn15073(m,U)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto J
K:a9= *(*int32)(unsafe.Add(a,_consts[1]))
m.T0[a9].(func(*base.Module,int32))(m,V)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto L
M:Fn15097(m,W)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto c
goto c
}
func Fn16599(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,ap,v,aq,h,B,ar,as,at,F,G,H,w,au,I,av int32
var aw,J,ax,ay,az,o,p,aA,aB,q,r,K,aC,aD,L,aE int32
var aF,aG,f,g,i,j,b,C,s,N,D,e,aH,O,P,Q int32
var aI,R,x,aJ,S,T,aK,aL,U,c,aM,aN,aO,aP,aQ,V int32
var t,aR,E,aS,aT,W,aU,X,y,aV,Y,aW,aX,aY,Z,k int32
var u,z,aZ,a0,a1,aa,ab,ac,ad,ae,af,A,a2,a3,a4,ag int32
var ah,ai,aj,ak,al,d,am,an,ao,l int32
n=0
ap=m.G0
v=ap-16
m.G0=v
aq= *_i32(a,uint32(l0)+60)
if aq==n{goto i
}
h= *_i32(a,uint32(l0)+4)
if l1!= -2{w=l1
goto f
}
B=0
if l2==B{w=B
goto f
}
ar= *_i32(a,uint32(l0)+1784)
as=int32(*_u8(a,uint32(ar)+18))
if as&3==0{w=B
goto f
}
at= *_i32(a,uint32(l0)+608)
F= *_i32(a,uint32(at)+12)
if F==50380844{goto j
}
G=0
k:if F==50380843{goto l
}
H=G
m:l=H
b:m.G0=v+16
return l&65535
i:l=n
goto b
f:au=int32(*_u8(a,uint32(l0)+2010))
if au&64!=0{goto n
}
q= *_i32(a,uint32(l0)+2164)
r= *_i32(a,uint32(l0)+2168)
K=24119624
aC= *_i32(a,uint32(l0)+1784)
aD=int32(*_u16(a,uint32(aC)+18))
switch aD&3-1{case 0:goto o
case 1:goto p
case 2:f=q
g=2
i=r
j=K
goto c
default:}
L= *_i32(a,uint32(l0)+2160)
if L==0{goto q
}
aG= *_i32(a,uint32(l0)+2156)
f=q
g=aG
i=r
j=L
c:if f!=0{goto r
}
an=n
s:if w== -1{goto t
}
ao=0
u:l=ao
goto b
j:G=24
goto k
l:H=23
goto m
n:I=24119624
av= *_i32(a,uint32(l0)+1784)
aw=int32(*_u16(a,uint32(av)+18))
switch aw&3-1{case 0:goto v
case 1:goto w
case 2:o=2
p=I
goto e
default:}
J= *_i32(a,uint32(l0)+2160)
if J==0{goto x
}
az= *_i32(a,uint32(l0)+2156)
o=az
p=J
e:aA= *_i32(a,uint32(l0)+2164)
aB= *_i32(a,uint32(l0)+2168)
f=o
g=aA
i=p
j=aB
goto c
w:o=1
p=24119626
goto e
v:o=1
p=I
goto e
x:ax= *_i32(a,uint32(h)+396)
ay= *_i32(a,uint32(h)+400)
o=ax
p=ay
goto e
p:f=q
g=1
i=r
j=24119626
goto c
o:f=q
g=1
i=r
j=K
goto c
q:aE= *_i32(a,uint32(h)+396)
aF= *_i32(a,uint32(h)+400)
f=q
g=aE
i=r
j=aF
goto c
r:b=n
C=n
y:if g==0{d=b
goto a
}
s=int32(*_u16(a,uint32(i+C<<1)))
N=g
D=j
z:e=s&65535
aH=int32(*_u16(a,uint32(D)))
if e!=aH{goto A
}
switch l2{case 0:goto B
case 1:goto C
default:}
g:P= *_i32(a,uint32(l0)+4)
Q= *_i32(a,uint32(P)+980)
if Q==0{d=b
goto a
}
aI= *_i32(a,uint32(P)+976)
R=Q
x=aI+12
D:aJ=int32(*_u16(a,uint32(x+4)))
if e!=aJ{goto E
}
T=8
aK=s<<(uint(T)%32)|int32(uint32(e)>>(uint(T)%32))
*_u16(a,uint32(v)+14)=uint16(aK)
aL= *_i32(a,uint32(x))
U=0
if e==U{E=U
goto h
}
c=0
F:aM=int32(*_u16(a,uint32(c)+uint32(_consts[83])))
if aM==e{goto G
}
aN=int32(*_u16(a,uint32(c)+uint32(_consts[84])))
if aN==e{goto H
}
aO=int32(*_u16(a,uint32(c)+uint32(_consts[85])))
if aO==e{goto I
}
aP=int32(*_u16(a,uint32(c)+uint32(_consts[86])))
if aP==e{goto J
}
aQ=int32(*_u16(a,uint32(c)+uint32(_consts[87])))
if aQ==e{goto K
}
V=c+40
if V!=360{c=V
goto F
}
E=0
h:aS=Fn16383(m,l0,131077,aL,E,v+14)
a=m.M
aT=m.ExcPending
if aT!=0{goto L
}
if aS==0{d=b
goto a
}
W= *_i32(a,uint32(h)+980)
if W==0{goto M
}
aU= *_i32(a,uint32(h)+976)
X=W
y=aU+24
N:aV=int32(*_u16(a,uint32(y-8)))
if aV==e{goto O
}
Y=X-1
if Y!=0{X=Y
y=y+40
goto N
}
l=0
goto b
P:an=d
goto s
a:am=C+1
if am!=f{b=d
C=am
goto y
}
goto P
A:O=N-1
if O!=0{N=O
D=D+2
goto z
}
d=b
goto a
B:if s&65280!=256{d=b
goto a
}
goto g
C:if s&65280!=256{goto g
}
d=b
goto a
E:S=R-1
if S!=0{R=S
x=x+40
goto D
}
d=b
goto a
d:aR= *_i32(a,uint32(t))
E=aR
goto h
H:t=c+24119720
goto d
I:t=c+24119728
goto d
J:t=c+24119736
goto d
K:t=c+24119744
goto d
G:t=c+24119712
goto d
L:return 0
M:l=0
goto b
O:aW= *_i32(a,uint32(l0)+12)
aX= *_i32(a,uint32(aW)+116)
aY= *_i32(a,uint32(aX)+40)
Z=y+aY&8
k= *_i32(a,uint32(Z))
if k== -1{d=b
goto a
}
u= *_i32(a,uint32(Z-4))
if u!=0{goto Q
}
R:if k!=0{goto S
}
T:if w==b{l=s
goto b
}
d=b+1
goto a
Q:z= *_i32(a,uint32(l0)+36)
if z!=u{goto U
}
ae=0
V:af=ae
W:if af<0{d=b
goto a
}
goto R
U:aZ= *_i32(a,uint32(l0)+12)
a0= *_i32(a,uint32(aZ)+116)
a1=int32(*_u8(a,uint32(a0)+40))
if a1&8==0{goto X
}
if z==256{goto Y
}
ab=z
Z:if u==256{goto aa
}
ac=u
ab:if ac<ab{goto ac
}
ad=1
ad:ae=ad
goto V
X:if z<u{goto ae
}
aa=1
af:af=aa
goto W
ae:aa= -1
goto af
Y:ab=65280
goto Z
aa:ac=65280
goto ab
ac:ad= -1
goto ad
S:A= *_i32(a,uint32(l0)+36)
if A!=k{goto ag
}
ak=0
ah:al=ak
ai:if 0<al{d=b
goto a
}
goto T
ag:a2= *_i32(a,uint32(l0)+12)
a3= *_i32(a,uint32(a2)+116)
a4=int32(*_u8(a,uint32(a3)+40))
if a4&8==0{goto aj
}
if A==256{goto ak
}
ah=A
al:if k==256{goto am
}
ai=k
an:if ai<ah{goto ao
}
aj=1
ap:ak=aj
goto ah
aj:if A<k{goto aq
}
ag=1
ar:al=ag
goto ai
aq:ag= -1
goto ar
ak:ah=65280
goto al
am:ai=65280
goto an
ao:aj= -1
goto ap
t:ao=an
goto u
}
func Fn16619(m*base.Module,l0 int32)int32{a:=m.M
var D,E,k,as,at,au,t,F,G,av,H,aw,I,l,ax,J int32
var ay,K,az,L,aA,aB,b,c,N,aC,p,q,n,O,u,v int32
var r,P,f,Q,R,aD,aE,o,S,aF,T,aG,aH,aI,aJ,w int32
var U,aK,V,d,W,x,aL,X,Y,g,s,e,Z,aa,aM,aN int32
var j,ab,aO,ac,aP,aQ,aR,aS,y,ad,aT,ae,h,i,af,z int32
var ag,ah,ai,aj,A,ak,aU,al,B,am,aV,aW,an,aX,ao,aY int32
var ap,aq,aZ,a0,C,ar,a1 int32
D=0
E= *_i32(a,uint32(l0)+744)
k= *_i32(a,uint32(l0)+1784)
as= *_i32(a,uint32(k)+16)
at= *_i32(a,uint32(l0)+uint32(_consts[88]))
Fn18829(m,at,9134275,3635)
a=m.M
au=m.ExcPending
if au!=0{goto d
}
*_i64(a,uint32(l0)+uint32(_consts[88]))=0
t=as&196608
F= *_i32(a,uint32(l0)+60)
if F!=0{goto e
}
G= *_i32(a,uint32(k)+44)
if G==0{goto e
}
if t!=0{goto e
}
av= *_i32(a,uint32(k)+48)
b=G
c=av
a:N= *_i32(a,uint32(l0)+732)
aC=int32(*_u8(a,uint32(l0)+2010))
p=aC&64|t
if p!=0{goto l
}
q=N
m:if q==0{goto h
}
if p!=0{goto n
}
n=c
o:O= *_i32(a,uint32(l0)+724)
if p!=0{goto p
}
u=b
q:if p!=0{goto r
}
v=O
s:r=v
P=0
f=D
t:Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(Q)+960)
if R==0{d=f
goto b
}
aD= *_i32(a,uint32(Q)+968)
aE=int32(*_u16(a,uint32(r)))
o=aD
S=R
u:aF=int32(*_u16(a,uint32(o+8)))
if aE!=aF{goto v
}
aG= *_i32(a,uint32(o+36))
if aG==0{d=f
goto b
}
aH=Fn16609(m,l0,327692,o)
a=m.M
aI=m.ExcPending
if aI!=0{goto d
}
if n==0{d=f
goto b
}
if aH==0{d=f
goto b
}
aJ=int32(*_u16(a,uint32(r)))
w=u
U=n
w:aK=int32(*_u16(a,uint32(w)))
if aK==aJ{goto x
}
V=U-1
if V!=0{w=w+2
U=V
goto w
}
d=f
b:W=P+1
if W!=q{r=r+2
P=W
f=d
goto t
}
if d==0{goto h
}
x=Fn18720(m,d,4,9134275,3660)
a=m.M
aL=m.ExcPending
if aL!=0{goto d
}
if x==0{goto y
}
X=0
Y=X
g=X
s=v
e=x
z:Z= *_i32(a,uint32(l0)+4)
aa= *_i32(a,uint32(Z)+960)
if aa==0{h=g
i=e
goto c
}
aM= *_i32(a,uint32(Z)+968)
aN=int32(*_u16(a,uint32(s)))
j=aM
ab=aa
A:aO=int32(*_u16(a,uint32(j+8)))
if aN!=aO{goto B
}
aP= *_i32(a,uint32(j+36))
if aP==0{h=g
i=e
goto c
}
aQ=Fn16609(m,l0,327692,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto d
}
if n==0{h=g
i=e
goto c
}
if aQ==0{h=g
i=e
goto c
}
aS=int32(*_u16(a,uint32(s)))
y=u
ad=n
C:aT=int32(*_u16(a,uint32(y)))
if aT==aS{goto D
}
ae=ad-1
if ae!=0{y=y+2
ad=ae
goto C
}
h=g
i=e
c:af=Y+1
if af!=q{Y=af
g=h
s=s+2
e=i
goto z
}
z=h
ag=x
E: *_i32(a,uint32(l0)+uint32(_consts[89]))=z
*_i32(a,uint32(l0)+uint32(_consts[88]))=ag
ah= *_i32(a,uint32(l0)+188)
if ah==0{goto i
}
ai=ah<<2
if ai==0{goto i
}
base.MemoryFill(m,E,int32(0),ai)
i:if z==0{goto F
}
aj=0
A=aj
ak=aj
G:aU= *_i32(a,uint32(l0)+uint32(_consts[88]))
al= *_i32(a,uint32(aU+A))
B= *_i32(a,uint32(al)+24)
am= *_i32(a,uint32(l0)+12)
aV= *_i32(a,uint32(am)+116)
aW=int32(*_u8(a,uint32(aV)+40))
if aW&8!=0{goto f
}
an= *_i32(a,uint32(am))
if an<772{goto f
}
if an==65536{goto f
}
aX= *_i32(a,uint32(al)+20)
if aX==6{goto g
}
f:ao=E+B<<2
aY= *_i32(a,uint32(ao))
if aY!=0{goto g
}
ap= *_i32(a,uint32(l0)+4)
if 8<uint32(B){goto H
}
aq=Fn16386(m,B,ap)
a=m.M
if aq==0{goto I
}
aZ= *_i32(a,uint32(ap)+1012)
a0= *_i32(a,uint32(aq)+4)
C=base.B2i32(aZ&a0!=0)
j:if C!=0{goto g
}
*_i32(a,uint32(ao))=258
g:ar=ak+1
a1= *_i32(a,uint32(l0)+uint32(_consts[89]))
if uint32(ar)<uint32(a1){A=A+4
ak=ar
goto G
}
return 1
d:return 0
e:H= *_i32(a,uint32(k)+36)
if H==0{goto J
}
if t==0{aw= *_i32(a,uint32(k)+40)
b=H
c=aw
goto a
}
J:I=24119700
l= *_i32(a,uint32(l0)+1784)
ax=int32(*_u16(a,uint32(l)+18))
switch ax&3-1{case 0:goto K
case 1:goto L
case 2:b=I
c=2
goto a
default:}
if F!=0{goto k
}
J= *_i32(a,uint32(l)+44)
if J==0{goto k
}
ay= *_i32(a,uint32(l)+48)
b=J
c=ay
goto a
L:b=24119702
c=1
goto a
K:b=I
c=1
goto a
k:K= *_i32(a,uint32(l)+36)
if K==0{L= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(L)+964)
aB= *_i32(a,uint32(L)+972)
b=aB
c=aA
goto a
}
az= *_i32(a,uint32(l)+40)
b=K
c=az
goto a
h:z=0
ag=D
goto E
l:q=c
goto m
n:n=N
goto o
p:u=O
goto q
r:v=b
goto s
v:T=S-1
if T!=0{o=o+60
S=T
goto u
}
d=f
goto b
x:d=f+1
goto b
y:return 0
B:ac=ab-1
if ac!=0{j=j+60
ab=ac
goto A
}
h=g
i=e
goto c
D: *_i32(a,uint32(e))=j
h=g+1
i=e+4
goto c
F:return 1
H:C=0
goto j
I:C=1
goto j
}
func Fn16938(m*base.Module,l0 int32)int32{a:=m.M
var u,v,ao,ap,aq,E,F,w,G,k,f,x,g,l,y,H int32
var z,ar,I,as,J,at,K,L,N,O,P,d,n,h,o,Q int32
var au,av,R,aw,b,i,ax,ay,az,aA,S,T,U,aB,aC,aD int32
var A,B,aE,aF,aG,aH,V,aI,aJ,aK,W,X,Y,c,aL,Z int32
var C,j,p,aM,aN,aO,q,aP,aQ,aR,D,aa,e,r,ab,ac int32
var ad,aS,ae,aT,aU,aV,aW,aX,af,aY,ag,aZ,ah,a0,a1,ai int32
var aj,a2,ak,a3,al,a4,a5,a6,am,an int32
var s,t int64
u=0
v= *_i32(a,uint32(l0)+4)
ao=Fn16314(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto m
}
s=0
*_i64(a,uint32(l0)+2075)=s
*_i64(a,uint32(l0)+2068)=s
*_i64(a,uint32(l0)+2060)=s
*_i64(a,uint32(l0)+2052)=s
aq= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(aq))
if E==65536{goto n
}
if E!=131071{goto o
}
w=24124560
p:G= *_i32(a,uint32(w))
if G!=0{goto q
}
r:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9133899,156,8956948)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
R=0
Fn16899(m,l0,70,191,R,R)
a=m.M
aw=m.ExcPending
if aw==0{return 0
}
a:return 0
m:return 0
j:ax= *_i32(a,uint32(v)+876)
if ax!=0{goto b
}
ay= *_i32(a,uint32(l0)+12)
az= *_i32(a,uint32(ay)+116)
aA= *_i32(a,uint32(az)+40)
S=aA&8
if S!=0{goto s
}
T=770
t:if b==T{goto e
}
if S==0{goto u
}
if b==256{goto e
}
if b<65280{goto v
}
e:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9133899,169,8956948)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn16899(m,l0,40,297,8556736,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return 0
n:w=24124496
goto p
o:F= *_i32(a,uint32(l0)+36)
b=F
i=F
goto j
q:k=w+12
f=u
x=G
g=u
l=u
y=1
w:H= *_i32(a,uint32(k-8))
if H==0{goto x
}
z=m.T0[H].(func(*base.Module)int32)(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
I=Fn16939(m,l0,z)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
J=0
if base.B2i32(g==J)&base.B2i32(y==1)==J{goto y
}
if I!=0{d=f
n=x
h=l
o=1
goto f
}
K=x
z:L= *_i32(a,uint32(z))
N=L
O=K
P=L
A:d=N
n=O
h=P
o=0
f:Q= *_i32(a,uint32(k))
if Q!=0{k=k+12
f=d
x=Q
g=n
l=h
y=o
goto w
}
if d!=0{b=d
i=h
goto j
}
goto r
x:d=f
n=0
h=l
o=1
goto f
y:if I!=0{d=f
n=g
h=l
o=1
goto f
}
if y==0{at= *_i32(a,uint32(z))
N=f
O=g
P=at
goto A
}
K=g
goto z
b:aJ= *_i32(a,uint32(l0)+60)
if aJ!=0{goto B
}
a0= *_i32(a,uint32(l0)+464)
if a0!=0{goto C
}
aj=68
D:a2= *_i32(a,uint32(l0)+2596)
ak=aj+a2
a3= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=a3+1
t=0
*_i64(a,uint32(l0)+284)=t
*_i64(a,uint32(l0)+276)=t
*_i64(a,uint32(l0)+268)=t
*_i64(a,uint32(l0)+260)=t
al=0
*_i32(a,uint32(l0)+952)=al
*_i32(a,uint32(l0)+644)=al
a4= *_i32(a,uint32(l0)+12)
a5= *_i32(a,uint32(a4)+116)
a6=int32(*_u8(a,uint32(a5)+40))
if a6&8!=0{goto E
}
an=1
F:return an
g:aE=Fn16434(m,l0,123,B,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto b
}
Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9133899,186,8956948)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
V=0
Fn16899(m,l0,40,786691,V,V)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
return 0
v:A=65277
if i==A{goto b
}
if i==256{B=A
goto g
}
if i<65278{goto b
}
B=A
goto g
s:T=65279
goto t
u:if b<770{goto e
}
U=771
if i<U{B=U
goto g
}
goto b
B:if l0==0{goto h
}
aK= *_i32(a,uint32(l0))
if aK!=0{goto h
}
W= *_i32(a,uint32(l0)+1000)
if W!=0{c=W
goto k
}
X= *_i32(a,uint32(l0)+4)
if X==0{goto h
}
Y= *_i32(a,uint32(X)+8)
if Y!=0{c=Y
goto k
}
h:c=0
k:if c==0{goto G
}
aL= *_i32(a,uint32(c))
Z=aL
H:if 0<Z{goto I
}
J:Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9133899,217,8956948)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn16899(m,l0,40,181,8742308,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
return 0
c:aW= *_i32(a,uint32(l0)+464)
if aW!=0{goto K
}
L:af= *_i32(a,uint32(l0)+2596)
aY= *_i32(a,uint32(af)+80)
ag=1
*_i32(a,uint32(af)+80)=aY+ag
return ag
G:Z= -1
goto H
I:if b==256{goto M
}
C=b
N:j=0
O:p=0
if c==p{q=p
goto i
}
if j<0{q=p
goto i
}
aM= *_i32(a,uint32(c))
if aM<=j{q=p
goto i
}
aN= *_i32(a,uint32(c)+4)
aO= *_i32(a,uint32(aN+j<<2))
q=aO
i:aP= *_i32(a,uint32(l0)+12)
aQ= *_i32(a,uint32(aP)+116)
aR= *_i32(a,uint32(aQ)+40)
D=aR&8
aa=q+D
e= *_i32(a,uint32(aa)+36)
r= *_i32(a,uint32(aa)+32)
if r!=b{goto P
}
if e==b{goto c
}
if D!=0{goto l
}
if b<e{goto c
}
d:ad=j+1
if c==0{goto Q
}
aS= *_i32(a,uint32(c))
ae=aS
R:if ad<ae{j=ad
goto O
}
goto J
M:C=65280
goto N
l:if e==256{goto S
}
ac=e
T:if ac<C{goto c
}
goto d
P:if D==0{goto U
}
if r==256{goto V
}
ab=r
W:if ab<C{goto d
}
if e==b{goto c
}
goto l
U:if b<r{goto d
}
if e<b{goto d
}
goto c
V:ab=65280
goto W
S:ac=65280
goto T
Q:ae= -1
goto R
X:aZ= *_i32(a,uint32(v)+84)
ah=1
*_i32(a,uint32(v)+84)=aZ+ah
*_i32(a,uint32(l0)+688)=0
return ah
K:aX= *_i32(a,uint32(l0)+596)
if aX!=0{goto X
}
goto L
C:a1= *_i32(a,uint32(l0)+596)
if a1!=0{goto Y
}
ai=68
Z:aj=ai
goto D
Y:ai=72
goto Z
E:am=1
*_i32(a,uint32(l0)+148)=am
an=am
goto F
}
func Fn16983(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,i,y,U,V,z,W,X,Y,A,n,Z,B,aa,ab,C int32
var ac,o,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,D,ao,ap int32
var aq,ar,as,at,au,p,av,aw,ax,ay,d,E,F,az,aA,aB int32
var aC,aD,G,q,g,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var r,H,aP,aQ,aR,aS,I,aT,aU,aV,J,aW,aX,aY,aZ,a0 int32
var a1,b,a2,a3,a4,a5,s,a6,a7,a8,a9,e,h,ba,bb,K int32
var bc,L,bd,N,be,bf,f,bg,bh,O,P,bi,bj,bk,bl,bm int32
var bn,bo,t,bp,u,bq,br,bs,bt,Q,bu,bv,j,k,bw,v int32
var bx,R,by,bz,l,S,bA,bB,w,bC,bD,x,bE,c int32
T=m.G0
i=T-16
m.G0=i
y= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(y)+116)
V=int32(*_u8(a,uint32(U)+40))
if V&8!=0{goto e
}
z= *_i32(a,uint32(y))
if z<772{goto e
}
if z==65536{goto e
}
W= *_i32(a,uint32(l0)+2616)
if W==3{goto s
}
ar=Fn18870(m,l1,0,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto j
}
Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9123781,3201,8461713)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
p=0
Fn16899(m,l0,80,786691,p,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c=p
c:m.G0=i+16
return c
k:x=1
*_i32(a,uint32(l0)+688)=x
bE= *_i32(a,uint32(l0)+2632)
*_i32(a,uint32(l0)+2632)=bE+x
c=x
goto c
j:w=0
bC=Fn16753(m,l0,l1,16384,w,w)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{c=w
goto c
}
goto k
e:aw=Fn18859(m,l1,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto l
}
ay=m.G0
d=ay-16
m.G0=d
*_i32(a,uint32(d)+12)=0
E= *_i32(a,uint32(l0)+1784)
F= *_i32(a,uint32(E)+28)
if F!=0{goto t
}
Fn16616(m,d+12,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l0)+608)
G= *_i32(a,uint32(aD)+16)
q= *_i32(a,uint32(l0)+36)
if q<769{r=q
goto m
}
if G&16==0{r=q
goto m
}
g=0
aE=Fn18870(m,l1,22,1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{b=g
goto b
}
aG=Fn18870(m,l1,67,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{b=g
goto b
}
aI=Fn18870(m,l1,68,1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{b=g
goto b
}
aK=Fn18870(m,l1,238,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{b=g
goto b
}
aM=Fn18870(m,l1,239,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{b=g
goto b
}
aO= *_i32(a,uint32(l0)+36)
r=aO
m:if r<771{goto n
}
if G&512==0{goto n
}
H=0
aP=Fn18870(m,l1,67,1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{b=H
goto b
}
aR=Fn18870(m,l1,68,1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{b=H
goto b
}
n:I= *_i32(a,uint32(d)+12)
if I&1!=0{goto u
}
aT=Fn18870(m,l1,1,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto v
}
aV= *_i32(a,uint32(d)+12)
J=aV
w:if J&2!=0{goto o
}
aW=Fn18870(m,l1,2,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto o
}
b=0
b:m.G0=d+16
if b==0{goto l
}
a2=Fn18860(m,l1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto x
}
l:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9123781,3218,8461713)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
s=0
Fn16899(m,l0,80,786691,s,s)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=s
goto c
s:X= *_i32(a,uint32(l0)+2624)
Fn18829(m,X,9123781,3179)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
A=32
*_i32(a,uint32(l0)+2628)=A
n=Fn18826(m,A,9123781,3181)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+2624)=n
if n==0{goto y
}
o=0
ad= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(ad))
af= *_i32(a,uint32(l0)+2628)
ag=Fn19282(m,ae,n,af,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if 0<ag{goto z
}
A:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9123781,3191,8461713)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
D=0
Fn16899(m,l0,80,786691,D,D)
a=m.M
ao=m.ExcPending
if ao==0{c=o
goto c
}
a:return 0
y:B=0
*_i32(a,uint32(l0)+2628)=B
Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9123781,3183,8461713)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
C=0
Fn16899(m,l0,80,786691,C,C)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=B
goto c
B:ap=Fn16971(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto j
}
c=o
goto c
z:ai= *_i32(a,uint32(l0)+2624)
aj= *_i32(a,uint32(l0)+2628)
ak=Fn18873(m,l1,ai,aj,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{goto B
}
goto A
x:a7= *_i32(a,uint32(l0)+12)
a8= *_i32(a,uint32(a7)+116)
a9=int32(*_u8(a,uint32(a8)+40))
if a9&2==0{goto p
}
e=i+12
h= *_i32(a,uint32(l0)+1784)
ba=int32(*_u16(a,uint32(h)+18))
switch ba&3-1{case 0:goto C
case 1:goto D
case 2:goto E
default:}
bb= *_i32(a,uint32(l0)+60)
if bb!=1{goto q
}
K= *_i32(a,uint32(h)+44)
if K==0{goto q
}
*_i32(a,uint32(e))=K
bc= *_i32(a,uint32(h)+48)
f=bc
d:bg=Fn18859(m,l1,2)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto f
}
O= *_i32(a,uint32(l1)+20)
if O==0{goto F
}
*_i32(a,uint32(O)+16)=1
P=1
G:if P==0{goto f
}
bi= *_i32(a,uint32(i)+12)
bj=Fn16626(m,l0,l1,bi,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj==0{goto f
}
bl=Fn18860(m,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto p
}
f:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9123781,3230,8461713)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
t=0
Fn16899(m,l0,80,786691,t,t)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c=t
goto c
t:az= *_i32(a,uint32(E)+32)
aA=Fn18872(m,l1,F,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b=aA
goto b
o:aY= *_i32(a,uint32(l0)+36)
if aY<769{goto g
}
aZ=int32(*_u8(a,uint32(d)+12))
if aZ&8!=0{goto g
}
a0=Fn18870(m,l1,64,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{goto g
}
b=0
goto b
u:J=I
goto w
v:b=0
goto b
g:b=1
goto b
p:u=0
bq= *_i32(a,uint32(l0)+60)
if bq==u{goto r
}
if l0==0{j=u
goto h
}
br= *_i32(a,uint32(l0))
if br!=0{j=u
goto h
}
bs= *_i32(a,uint32(l0)+60)
if bs==0{goto H
}
Q= *_i32(a,uint32(l0)+2000)
if Q!=0{j=Q
goto h
}
bu= *_i32(a,uint32(l0)+4)
bv= *_i32(a,uint32(bu)+184)
j=bv
h:k=j
I:if k==0{goto r
}
bw=Fn19452(m,k)
a=m.M
if bw!=0{S=k
goto J
}
r:v=0
if l0==v{l=v
goto i
}
bx= *_i32(a,uint32(l0))
if bx!=0{l=v
goto i
}
R= *_i32(a,uint32(l0)+1996)
if R!=0{l=R
goto i
}
by= *_i32(a,uint32(l0)+4)
bz= *_i32(a,uint32(by)+180)
l=bz
i:S=l
J:bA=Fn16969(m,l0,S,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=0{goto k
}
c=0
goto c
D: *_i32(a,uint32(e))=24119702
f=1
goto d
C: *_i32(a,uint32(e))=24119700
f=1
goto d
E: *_i32(a,uint32(e))=24119700
f=2
goto d
q:L= *_i32(a,uint32(h)+36)
if L==0{N= *_i32(a,uint32(l0)+4)
be= *_i32(a,uint32(N)+972)
*_i32(a,uint32(e))=be
bf= *_i32(a,uint32(N)+964)
f=bf
goto d
}
*_i32(a,uint32(e))=L
bd= *_i32(a,uint32(h)+40)
f=bd
goto d
F:P=0
goto G
H:bt= *_i32(a,uint32(l0)+656)
k=bt
goto I
}
func Fn17551(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,L,b,N,e,O,P,o,Q,R,S,T,U,p,V,W int32
var X,Y,Z,aa,ab,ac,q,ad,ae,af,ag,ah,r,s,ai,aj int32
var g,ak,t,h,al,am,an,u,ao,v,ap,aq,ar,as,at,au int32
var i,av,w,aw,ax,ay,az,x,aA,y,z,aB,aC,aD,aE,aF int32
var aG,j,aH,A,B,aI,aJ,C,aK,aL,aM,aN,aO,D,aP,aQ int32
var aR,aS,k,aT,E,l,aU,aV,aW,F,aX,G,aY,aZ,H,a0 int32
var a1,a2,I,a3,a4,a5,J,a6,K,c,d,a7,a8,n int32
f=0
L=m.G0
b=L-16
m.G0=b
*_i32(a,uint32(b)+12)=f
N= *_i32(a,uint32(l4)+12)
e= *_i32(a,uint32(N)+64)
if e==f{goto j
}
R= *_i32(a,uint32(l2)+4)
if R!=3{goto d
}
S=int32(*_u8(a,uint32(l2)+12))
if S&7==0{goto d
}
Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9118559,130,8425377)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=0
Fn17930(m,13,220,p,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n= -1
e:m.G0=b+16
return n
j:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9118559,125,8425377)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o=0
Fn17930(m,13,786690,o,o)
a=m.M
Q=m.ExcPending
if Q==0{n= -1
goto e
}
a:return 0
d:W= *_i32(a,uint32(l1))
X=Fn19065(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn19074(m,X,b+8,b+4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto k
}
ae= *_i32(a,uint32(b)+8)
if ae!=0{goto l
}
ag= *_i32(a,uint32(e))
if ag==0{goto f
}
ah= *_i32(a,uint32(e)+48)
if ah!=0{goto f
}
r= *_i32(a,uint32(e)+8)
if r!=0{goto m
}
n:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9118559,142,8425377)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
g=0
Fn17930(m,13,199,g,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c= -1
d=g
b:a7= *_i32(a,uint32(b)+12)
Fn18831(m,a7,d,9118559,225)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
n=c
goto e
k:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9118559,136,8425377)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
q=0
Fn17930(m,13,199,q,q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c= -1
d=f
goto b
c:E=0
l=Fn17089(m,l3,b+12,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if l<=0{goto o
}
G= *_i32(a,uint32(b)+12)
if G==0{goto p
}
a1= *_i32(a,uint32(l2)+8)
a2= *_i32(a,uint32(l2))
I=Fn18457(m,l4,a1,a2,G,l)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if 0<I{goto q
}
Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9118559,220,8425377)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
J=0
Fn17930(m,13,524294,J,J)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
K=I
r:c=K
d=l
goto b
g:aB=Fn19057(m,z)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn18588(m,e,aB)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto s
}
A=0
B= *_i32(a,uint32(b)+8)
if B==A{D=A
goto h
}
aI=Fn19057(m,B)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
C=Fn18477(m,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if C!=0{D=C
goto h
}
Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9118559,185,8425377)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=aN
Fn17930(m,13,161,8432751,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c= -1
d=0
goto b
l:af= *_i32(a,uint32(b)+4)
z=af
goto g
t:y=1
if h==y{c=y
d=t
goto b
}
goto c
f:v= *_i32(a,uint32(b)+4)
if v!=912{z=v
goto g
}
ap=Fn18588(m,e,9328761)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto i
}
ar=Fn18588(m,e,9207618)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto i
}
Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9118559,167,8425377)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
i=0
Fn17930(m,13,200,i,i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c= -1
d=i
goto b
u:t=0
h=m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l4,l0,l3,l1,l2,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if 0<h{goto t
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9118559,153,8425377)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
u=0
Fn17930(m,13,524294,u,u)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=h
d=t
goto b
m:s= *_i32(a,uint32(r)+104)
if s!=0{goto u
}
goto n
i:w=0
aw=Fn19308(m,l4,w,l1,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if 0<aw{goto c
}
Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9118559,172,8425377)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
x=0
Fn17930(m,13,786691,x,x)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c= -1
d=w
goto b
s:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9118559,178,8425377)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
j=0
Fn17930(m,13,200,j,j)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c= -1
d=j
goto b
h:aP=Fn18451(m,l4,0,D,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto c
}
Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9118559,197,8425377)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
k=0
Fn17930(m,13,524294,k,k)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=k
d=0
goto b
o:Fn17928(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn17929(m,9118559,206,8425377)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
F=0
Fn17930(m,13,786691,F,F)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c= -1
d=E
goto b
p:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9118559,211,8425377)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
H=0
Fn17930(m,13,524301,H,H)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c= -1
d=E
goto b
q:K=1
goto r
}
func Fn17717(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var az,aA,aB,h,u,aC,aD,aE,aF,aG,v,aH,aI,aJ,aK,aL int32
var aM,aN,e,w,aO,aP,x,y,i,z,aQ,A,B,C,D,j int32
var E,aR,F,G,H,I,k,J,aS,K,L,N,O,aT,P,aU int32
var l,aV,aW,aX,n,o,aY,aZ,a0,a1,a2,a3,Q,p,R,a4 int32
var S,T,U,V,a5,a6,W,q,X,a7,Y,Z,aa,a8,a9,ab int32
var r,ac,ba,ad,ae,af,ag,bb,ah,ai,bc,bd,be,bf,aj,s int32
var ak,bg,al,am,an,ao,bh,bi,ap,t,aq,bj,ar,as,at,au int32
var av,bk,bl,b,c,bm,bn,aw,d,bo,bp,ax,bq,br,f,bs int32
var bt,bu,bv,g,ay,bw int32
if l0==0{goto x
}
aB= *_i32(a,uint32(l0)+28)
switch aB-2{case 0:goto y
default:case 2:h=24168144
goto e
case 4:goto z
}
i:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9132419,309,9141656)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=104
c:ay=0
Fn17930(m,16,g,ay,ay)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
return 0
x:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9132419,299,9141656)
a=m.M
aA=m.ExcPending
if aA==0{g=134
goto c
}
a:return 0
A:aG= *_i32(a,uint32(l0)+20)
if aG&1!=0{goto B
}
v=8501600
C:aH=Fn18889(m,l1,l2,8857443,v)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto D
}
aL= *_i32(a,uint32(l0)+24)
aM=Fn18888(m,l1,l2,8501587,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto E
}
e= *_i32(a,uint32(l0)+16)
if e!=0{goto F
}
w=0
G:if w!=0{goto j
}
aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO)+4)
switch aP-406{case 0:x=9013553
goto k
case 1:goto H
default:b=103
c=181
}
b:Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9132419,c,9141631)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
g=b
goto c
e:u= *_i32(a,uint32(h)+4)
if u==0{goto i
}
aC=Fn18889(m,l1,l2,8525067,u)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto A
}
goto i
z:h=24168160
goto e
y:h=24168152
goto e
B:v=8873764
goto C
D:Fn17928(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn17929(m,9132419,318,9141656)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
g=102
goto c
E:return 0
j:aw=0
if e<=aw{goto I
}
d=aw
J:bo= *_i32(a,uint32(d)+uint32(_consts[90]))
if bo==e{goto K
}
bp= *_i32(a,uint32(d)+uint32(_consts[91]))
if bp==e{goto L
}
ax=d+16
if ax!=656{d=ax
goto J
}
f=0
f:if f==0{goto l
}
bs=Fn18889(m,l1,l2,8687675,f)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto l
}
return 1
F:w=l1
goto G
d:if e!=0{goto j
}
return 1
k:if l2==0{goto m
}
y= *_i32(a,uint32(l2))
if y==0{goto m
}
i=l2
z=y
M:aQ=Fn37990(m,8696614,z)
a=m.M
if aQ==0{goto N
}
A=i+20
B= *_i32(a,uint32(A))
if B!=0{i=A
z=B
goto M
}
m:C=0
O:if l2==0{goto n
}
D= *_i32(a,uint32(l2))
if D==0{goto n
}
j=l2
E=D
P:aR=Fn37990(m,9154951,E)
a=m.M
if aR==0{goto Q
}
F=j+20
G= *_i32(a,uint32(F))
if G!=0{j=F
E=G
goto P
}
n:H=0
R:if l2==0{goto o
}
I= *_i32(a,uint32(l2))
if I==0{goto o
}
k=l2
J=I
S:aS=Fn37990(m,9140555,J)
a=m.M
if aS==0{goto T
}
K=k+20
L= *_i32(a,uint32(K))
if L!=0{k=K
J=L
goto S
}
o:N=0
U:if l1!=0{goto g
}
if C!=0{goto g
}
if H!=0{goto g
}
if N==0{goto V
}
g:O=Fn17288(m,l3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
P=Fn17288(m,l3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
l=Fn17288(m,l3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if l==0{goto W
}
aW=Fn17769(m,l0,O,P,l,l3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto X
}
n=524303
o=205
aY=Fn18891(m,l1,l2,8696614,O)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{b=n
c=o
goto b
}
a0=Fn18891(m,l1,l2,9154951,P)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{b=n
c=o
goto b
}
a2=Fn18891(m,l1,l2,9140555,l)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{b=n
c=o
goto b
}
V:if l2==0{goto p
}
Q= *_i32(a,uint32(l2))
if Q==0{goto p
}
p=l2
R=Q
Y:a4=Fn37990(m,8671881,R)
a=m.M
if a4==0{goto Z
}
S=p+20
T= *_i32(a,uint32(S))
if T!=0{p=S
R=T
goto Y
}
p:U=0
aa:if U|l1==0{goto q
}
V= *_i32(a,uint32(l0)+8)
if V==0{goto ab
}
a5=Fn18891(m,l1,l2,8671881,V)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto q
}
b=524303
c=220
goto b
H:x=9013528
goto k
N:C=i
goto O
Q:H=j
goto R
T:N=k
goto U
W:b=524291
c=194
goto b
X:b=141
c=199
goto b
q:if l2==0{goto r
}
W= *_i32(a,uint32(l2))
if W==0{goto r
}
q=l2
X=W
ac:a7=Fn37990(m,8916760,X)
a=m.M
if a7==0{goto ad
}
Y=q+20
Z= *_i32(a,uint32(Y))
if Z!=0{q=Y
X=Z
goto ac
}
r:aa=0
ae:if aa|l1==0{goto s
}
a8=Fn18889(m,l1,l2,8916760,x)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto s
}
b=524303
c=230
goto b
Z:U=p
goto aa
ab:b=122
c=215
goto b
s:if l2==0{goto t
}
ab= *_i32(a,uint32(l2))
if ab==0{goto t
}
r=l2
ac=ab
af:ba=Fn37990(m,8642778,ac)
a=m.M
if ba==0{goto ag
}
ad=r+20
ae= *_i32(a,uint32(ad))
if ae!=0{r=ad
ac=ae
goto af
}
t:af=0
ah:if af|l1==0{goto u
}
ag=173
bb= *_i32(a,uint32(l0)+28)
ah= *_i32(a,uint32(l0)+4)
if ah==0{goto ai
}
ai=Fn17795(m,l0,ah,bb,l4,l3)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if ai==0{goto aj
}
bd= *_i32(a,uint32(l4))
be=Fn18890(m,l1,l2,8642778,bd,ai)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto u
}
b=524303
c=253
goto b
ad:aa=q
goto ae
u:if l2==0{goto v
}
aj= *_i32(a,uint32(l2))
if aj==0{goto v
}
s=l2
ak=aj
ak:bg=Fn37990(m,8640207,ak)
a=m.M
if bg==0{goto al
}
al=s+20
am= *_i32(a,uint32(al))
if am!=0{s=al
ak=am
goto ak
}
v:an=0
am:if an|l1==0{goto h
}
ao= *_i32(a,uint32(l0)+12)
if ao==0{goto h
}
bh=Fn18891(m,l1,l2,8640207,ao)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{goto h
}
b=524303
c=265
goto b
ag:af=r
goto ah
ai:b=ag
c=242
goto b
aj:b=ag
c=247
goto b
h:if l2==0{goto w
}
ap= *_i32(a,uint32(l2))
if ap==0{goto w
}
t=l2
aq=ap
an:bj=Fn37990(m,9072615,aq)
a=m.M
if bj==0{goto ao
}
ar=t+20
as= *_i32(a,uint32(ar))
if as!=0{t=ar
aq=as
goto an
}
w:at=0
ap:if at|l1==0{goto d
}
au= *_i32(a,uint32(l0)+32)
av= *_i32(a,uint32(l0)+36)
if au==0{goto d
}
if av==0{goto d
}
bk=Fn18890(m,l1,l2,9072615,au,av)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{goto d
}
b=524303
c=280
goto b
al:an=s
goto am
ao:at=t
goto ap
l:Fn17928(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn17929(m,9132419,346,9141656)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
g=141
goto c
I:f=0
goto f
L:br= *_i32(a,uint32(d)+uint32(_consts[92]))
f=br
goto f
K:bq= *_i32(a,uint32(d)+uint32(_consts[93]))
f=bq
goto f
}
func Fn17947(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var U,b,V,W,v,X,Y,Z,w,aa,ab,ac,ad,ae,j,af int32
var ag,x,y,k,c,f,ah,ai,aj,d,ak,l,al,am,an,ao int32
var ap,z,aq,ar,as,n,o,p,A,B,C,q,D,r,g,E int32
var at,F,s,h,au,av,aw,i,ax,ay,az,aA,aB,G,H,aC int32
var I,t,aD,J,K,L,N,O,aE,aF,P,aG,Q,aH,R,aI int32
var aJ,u,aK,aL,aM,S,aN,e,aO,T int32
_=ad
U=m.G0
b=U-144
m.G0=b
if l0|l1==0{goto h
}
if l0!=0{goto i
}
w= *_i32(a,uint32(l1))
if w==0{goto j
}
ac= *_i32(a,uint32(w))
ad=Fn19064(m,b+80,50,ac,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:j=Fn18003(m,l4,b+80,l5)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if j!=0{goto k
}
Fn17928(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn17929(m,9133577,291,9006111)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
S=0
Fn17930(m,54,106,S,S)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e= -1
c:Fn17981(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
T=e
l:m.G0=b+144
return T
h:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9133577,278,9006111)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v=0
Fn17930(m,54,524550,v,v)
a=m.M
X=m.ExcPending
if X==0{T= -1
goto l
}
a:return 0
i:Y=int32(*(*uint8)(unsafe.Add(a,_consts[94])))
*_u8(a,uint32(b)+84)=uint8(Y)
Z= *(*int32)(unsafe.Add(a,_consts[95]))
*_i32(a,uint32(b)+80)=Z
goto e
j:aa= *(*int32)(unsafe.Add(a,_consts[96]))
*_i32(a,uint32(b)+83)=aa
ab= *(*int32)(unsafe.Add(a,_consts[97]))
*_i32(a,uint32(b)+80)=ab
goto e
k:if l3==0{goto m
}
ag= *_i32(a,uint32(l3))
x=ag
n:if 0<x{goto o
}
p:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9133577,322,9006111)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
u=0
Fn17930(m,54,104,u,u)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
e=u
goto c
m:x= -1
goto n
o:if l0!=0{goto q
}
y=l1+8
r:if l0!=0{goto s
}
k=l1+4
t:c=0
u:f=0
if l3==f{d=f
goto d
}
if c<0{d=f
goto d
}
ah= *_i32(a,uint32(l3))
if ah<=c{d=f
goto d
}
ai= *_i32(a,uint32(l3)+4)
aj= *_i32(a,uint32(ai+c<<2))
d=aj
d:ak= *_i32(a,uint32(k))
l= *_i32(a,uint32(ak))
al=Fn19956(m,d,j,b+16,b+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto v
}
w:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9133577,301,9006111)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
z=0
Fn17930(m,54,103,z,z)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e= -1
goto c
q:y=l0+4
goto r
s:k=l0
goto t
x:ar= *_i32(a,uint32(k))
as= *_i32(a,uint32(ar)+8)
n=0
if l==n{r=n
goto f
}
o=as
p=b+16
A=l
y:B=int32(*_u8(a,uint32(o)))
C=int32(*_u8(a,uint32(p)))
if B==C{goto z
}
r=B-C
f:if r!=0{goto b
}
g= *_i32(a,uint32(y))
if g!=0{goto A
}
B:O=0
if base.B2i32(c==O)!=base.B2i32(l2!=O){goto C
}
Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9133577,315,9006111)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
P=0
Fn17930(m,54,105,P,P)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e= -1
goto c
v:an= *_i32(a,uint32(b)+12)
if l==an{goto x
}
goto w
b:Q=c+1
if l3==0{goto D
}
aH= *_i32(a,uint32(l3))
R=aH
E:if Q<R{c=Q
goto u
}
goto p
z:q=1
D=A-q
if D!=0{o=o+q
p=p+q
A=D
goto y
}
r=n
goto f
A:if d==0{goto b
}
E= *_i32(a,uint32(g))
if E==0{goto F
}
at= *_i32(a,uint32(E))
F=at
G:if F!=1{goto b
}
s= *_i32(a,uint32(g))
h=0
if s==h{i=h
goto g
}
au= *_i32(a,uint32(s))
if au<=h{i=h
goto g
}
av= *_i32(a,uint32(s)+4)
aw= *_i32(a,uint32(av+0))
i=aw
g:ax= *_i32(a,uint32(i))
if ax!=4{goto b
}
ay= *_i32(a,uint32(i)+4)
az= *_i32(a,uint32(d)+28)
aA=Fn19817(m,ay,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto b
}
G= *_i32(a,uint32(g)+4)
H=d+4
aC= *_i32(a,uint32(G)+4)
I=256
t=aC&I
aD= *_i32(a,uint32(H)+4)
if t!=aD&I{goto H
}
K=Fn17056(m,G,H)
a=m.M
if t!=0{goto I
}
L=K
J:N=L
K:if N!=0{goto b
}
goto B
F:F= -1
goto G
H:if t!=0{goto L
}
J=1
M:N=J
goto K
L:J= -1
goto M
I:L=0-K
goto J
C:e=c+1
goto c
D:R= -1
goto E
}
func Fn18398(m*base.Module,l0 int32)int32{a:=m.M
var Q,R,S,c,p,T,U,q,V,W,X,Y,r,s,e,Z int32
var aa,ab,ac,ad,t,ae,af,u,i,v,ag,ah,ai,aj,w,ak int32
var j,al,d,h,x,y,am,an,ao,ap,aq,ar,as,at,au,k int32
var av,z,aw,ax,A,ay,B,az,l,C,aA,aB,aC,n,aD,aE int32
var aF,aG,D,aH,aI,E,aJ,b,f,aK,aL,F,G,aM,aN,aO int32
var aP,aQ,aR,aS,H,aT,aU,I,aV,J,o,aW,aX,aY,K,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,L,ba,bb,bc,bd,be int32
var N,bf,bg,bh,bi,bj,O,bk,bl,P,bm,bn,g int32
_,_,_,_,_,_=X,ag,aK,a5,bb,bg
Q=m.G0
R=m.G4
if Q-R<65536{goto i
}
S=m.G0
c=S-16
m.G0=c
p=0
*_i32(a,uint32(c)+12)=p
if l0==p{goto j
}
Fn18624(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0))=2048
X=Fn17932(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
r= *_i32(a,uint32(l0)+16)
if r==0{goto b
}
s= *_i32(a,uint32(l0)+64)
if s==0{goto k
}
u=s
i=r
l:v= *_i32(a,uint32(u)+48)
if v==0{goto e
}
if v==i{goto e
}
ag=Fn17935(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9132003,261,8429553)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
w=0
Fn17930(m,6,786691,w,w)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:Fn18624(m,l0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
P=0
*_i32(a,uint32(l0))=P
bm= *_i32(a,uint32(c)+12)
Fn18433(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
g=P
c:m.G0=c+16
return g
i:base.Wasm_trap_unreachable()
for{}
j:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9132003,225,8429553)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
q=0
Fn17930(m,6,786690,q,q)
a=m.M
V=m.ExcPending
if V==0{g= -2
goto c
}
a:return 0
m:bg=Fn17933(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9132003,314,8429553)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
O=0
Fn17930(m,6,150,O,O)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
g= -2
goto c
n:bb=Fn17935(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
Fn17928(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17929(m,9132003,268,8429553)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
N=0
Fn17930(m,6,134,N,N)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
d:a5=Fn17935(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn18570(m,e)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17928(m)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17929(m,9132003,249,8429553)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
L=0
Fn17930(m,6,134,L,L)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
k:e=Fn18566(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if e==0{goto d
}
aa= *_i32(a,uint32(l0)+16)
ab=Fn18562(m,e,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto d
}
ad= *_i32(a,uint32(l0)+16)
t=Fn18438(m,ad,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(e)+52)=t
if t==0{goto d
}
*_i32(a,uint32(l0)+64)=e
af= *_i32(a,uint32(l0)+16)
u=e
i=af
goto l
e:j=Fn18429(m,i,11)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if j==0{goto n
}
d=0
h=1
o:if d==0{goto f
}
x= *_i32(a,uint32(d)+16)
y=1
*_i32(a,uint32(d)+16)=x-y
if y<x{goto f
}
am= *_i32(a,uint32(d)+4)
Fn18829(m,am,9132003,170)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(d)+12)
Fn18963(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn18829(m,d,9132003,173)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f:ar= *_i32(a,uint32(c)+12)
Fn18433(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(c)+12)=0
if h==1{goto p
}
ax= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(ax)+20)
ay= *_i32(a,uint32(l0)+8)
B=Fn18053(m,A,11,j,ay,11507,11508,11509)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if B==0{goto m
}
l=B
C=A
q:aA= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(aA)+12)
aC= *_i32(a,uint32(l0)+8)
n=Fn18430(m,C,aB,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+12)=n
if n==0{goto r
}
aE= *_i32(a,uint32(l0)+64)
aF= *_i32(a,uint32(l0)+4)
aG= *_i32(a,uint32(l0)+8)
D=Fn18564(m,aE,aF,c+12,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(c)+12)
if aI!=0{b=l
f=D
goto g
}
E=D
s:Fn18433(m,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b=l
f=E
g:if uint32(h)<=1{goto t
}
u:aK=Fn17933(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if f==0{goto v
}
*_i32(a,uint32(l0)+20)=b
aU= *_i32(a,uint32(b)+20)
I= *_i32(a,uint32(b)+12)
if I==0{goto w
}
aV= *_i32(a,uint32(I)+108)
J=aV
x:o=m.T0[aU].(func(*base.Module,int32)int32)(m,J)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+24)=o
if o==0{goto y
}
a0= *_i32(a,uint32(b)+24)
a1=m.T0[a0].(func(*base.Module,int32,int32,int32)int32)(m,o,f,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(c)+12)
Fn18433(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
g=base.B2i32(a1!=0)
goto c
p:at= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(l0)+8)
k=Fn18051(m,at,11,j,au,11507,11508,11509)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if k!=0{aw= *_i32(a,uint32(k)+12)
l=k
C=aw
goto q
}
z=0
b=z
f=z
goto g
r:E=0
goto s
t:if f==0{d=b
h=h+1
goto o
}
goto u
v:if b==0{goto h
}
F= *_i32(a,uint32(b)+16)
G=1
*_i32(a,uint32(b)+16)=F-G
if G<F{goto h
}
aM= *_i32(a,uint32(b)+4)
Fn18829(m,aM,9132003,170)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+12)
Fn18963(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn18829(m,b,9132003,173)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
h:Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9132003,344,8429553)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
H=0
Fn17930(m,6,150,H,H)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g= -2
goto c
w:J=0
goto x
y:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9132003,358,8429553)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
K=0
Fn17930(m,6,134,K,K)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
goto b
}
func Fn20297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var B,an,ao,ap,aq,C,D,ar,as,l,at,n,o,au,p,E int64
var F,G,H,I,J,av,aw,K,L,ax,ay,az,aA,aB,aC,aD int64
var N,O,P,aE,Q,R,aF,aG,S,aH,T,aI,aJ,U,V,aK int64
var aL,aM,aN,aO,aP,aQ,aR int64
var aS,b,W,aT,aU,aV,X,h,i,j,q,aW,aX,aY,r,Y int32
var Z,s,d,e,c,aa,f,ab,aZ,ac,t,a0,u,a1,ad,a2 int32
var v,k,a3,ae,a4,a5,a6,a7,w,a8,a9,ba,bb,g,af,ag int32
var bc,ah,x,bd,ai,be,aj,bf,y,z,ak,bg,al,bh,bi,bj int32
var bk,A,am int32
B=0
aS=m.G0
b=aS-32
m.G0=b
if uint32(l4)<16{goto b
}
an= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+24)=an
ao= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+16)=ao
W=b+16
aT= *_i32(a,uint32(l0)+4)
aU= *_i32(a,uint32(l0)+12)
m.T0[aU].(func(*base.Module,int32,int32,int32))(m,W,W,aT)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if l4&15!=0{goto c
}
X=l4
d:if l5!=0{goto e
}
h=X
f:if 16<=uint32(h){goto g
}
d=l2
e=l3
c=h
I=B
J=B
h:if l5!=0{goto i
}
aD= *_i64(a,uint32(b)+24)
N=1
O= *_i64(a,uint32(b)+16)
P=aD<<(uint(N)%64)|int64(uint64(O)>>63)
aE= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+8)=P^aE
w=0
a8= *_i32(a,uint32(b)+28)
if a8<w{goto j
}
Q=0
k:R=O<<(uint(N)%64)^Q
aF= *_i64(a,uint32(d))
*_i64(a,uint32(b))=R^aF
a9= *_i32(a,uint32(l0))
ba= *_i32(a,uint32(l0)+8)
m.T0[ba].(func(*base.Module,int32,int32,int32))(m,b,b,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
aG= *_i64(a,uint32(b))
S=aG^R
*_i64(a,uint32(b))=S
aH= *_i64(a,uint32(b)+8)
T=aH^P
*_i64(a,uint32(b)+8)=T
if c!=0{goto l
}
U=S
V=T
m:aK= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=U^aK
aL= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=V^aL
bi= *_i32(a,uint32(l0))
bj= *_i32(a,uint32(l0)+8)
m.T0[bj].(func(*base.Module,int32,int32,int32))(m,b,b,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
aM= *_i64(a,uint32(b))
aN= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=aM^aN
aO= *_i64(a,uint32(b)+8)
aP= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=aO^aP
A=e
n:aQ= *_i64(a,uint32(b)+8)
*_i64(a,uint32(A)+8)=aQ
aR= *_i64(a,uint32(b))
*_i64(a,uint32(A))=aR
o:am=0
p:m.G0=b+32
return am
b:am= -1
goto p
a:return 0
c:X=l4-16
goto d
e:h=l4
goto f
g:ap= *_i64(a,uint32(b)+24)
aq= *_i64(a,uint32(b)+16)
i=l2
j=l3
q=h
C=aq
D=ap
q:ar= *_i64(a,uint32(i))
*_i64(a,uint32(b))=ar^C
as= *_i64(a,uint32(i)+8)
*_i64(a,uint32(b)+8)=as^D
aW= *_i32(a,uint32(l0))
aX= *_i32(a,uint32(l0)+8)
m.T0[aX].(func(*base.Module,int32,int32,int32))(m,b,b,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
l= *_i64(a,uint32(b)+16)
at= *_i64(a,uint32(b))
n=l^at
*_i64(a,uint32(j))=n
o= *_i64(a,uint32(b)+24)
au= *_i64(a,uint32(b)+8)
p=o^au
*_i64(a,uint32(j)+8)=p
*_i64(a,uint32(b))=n
*_i64(a,uint32(b)+8)=p
if q==16{goto o
}
E=1
F=63
G=o<<(uint(E)%64)|int64(uint64(l)>>(uint(F)%64))
*_i64(a,uint32(b)+24)=G
H=o>>(uint(F)%64)&135^l<<(uint(E)%64)
*_i64(a,uint32(b)+16)=H
r=16
Y=i+r
Z=j+r
s=q-r
if 15<uint32(s){i=Y
j=Z
q=s
C=H
D=G
goto q
}
d=Y
e=Z
c=s
I=n
J=p
goto h
i:if c!=0{goto r
}
K=I
L=J
s:ax= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=K^ax
ay= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=L^ay
a5= *_i32(a,uint32(l0))
a6= *_i32(a,uint32(l0)+8)
m.T0[a6].(func(*base.Module,int32,int32,int32))(m,b,b,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
az= *_i64(a,uint32(b))
aA= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b))=az^aA
aB= *_i64(a,uint32(b)+8)
aC= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+8)=aB^aC
A=e-16
goto n
r:aa=0
if c!=1{goto t
}
k=aa
u:a3=int32(*_u8(a,uint32(k+d)))
ae=k+b
a4=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(k+e))=uint8(a4)
*_u8(a,uint32(ae))=uint8(a3)
v:av= *_i64(a,uint32(b)+8)
aw= *_i64(a,uint32(b))
K=aw
L=av
goto s
t:f=aa
w:ab=f+d
aZ=int32(*_u8(a,uint32(ab)))
ac=f+e
t=f+b
a0=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(ac))=uint8(a0)
*_u8(a,uint32(t))=uint8(aZ)
u=1
a1=int32(*_u8(a,uint32(ab+u)))
ad=t+u
a2=int32(*_u8(a,uint32(ad)))
*_u8(a,uint32(ac+u))=uint8(a2)
*_u8(a,uint32(ad))=uint8(a1)
v=f+2
if c&14!=v{f=v
goto w
}
if c&1==0{goto v
}
k=v
goto u
j:Q=135
goto k
l:if c!=1{goto x
}
z=w
y:ak=z+16
bg=int32(*_u8(a,uint32(d+ak)))
al=z+b
bh=int32(*_u8(a,uint32(al)))
*_u8(a,uint32(e+ak))=uint8(bh)
*_u8(a,uint32(al))=uint8(bg)
z:aI= *_i64(a,uint32(b)+8)
aJ= *_i64(a,uint32(b))
U=aJ
V=aI
goto m
x:g=w
A:af=g+d
ag=16
bc=int32(*_u8(a,uint32(af+ag)))
ah=g+e
x=g+b
bd=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(ah+ag))=uint8(bd)
*_u8(a,uint32(x))=uint8(bc)
ai=17
be=int32(*_u8(a,uint32(af+ai)))
aj=x+1
bf=int32(*_u8(a,uint32(aj)))
*_u8(a,uint32(ah+ai))=uint8(bf)
*_u8(a,uint32(aj))=uint8(be)
y=g+2
if c&14!=y{g=y
goto A
}
if c&1==0{goto z
}
z=y
goto y
}
func Fn20605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,ad,b,L,N,d,j,k,l,n,o,p,q,r,w,ae int32
var af,ag,ah,ai,aj,x,ak,al,am,s,t,u,v,e,f,g int32
var i,O,P,an,ao,ap,y,B,aq,ar,as,at,au,av,aw,ax int32
var C,ay,az,D,E,Q,z,F,A,G,aA,H,aB,R,S,aC int32
var T,aD,aE,aF,U,V,I,aG,aH,W,J,X,aI,aJ,Y,aK int32
var Z,aL,aM,aa,ab,aN,aO,aP,K,aQ,c int32
var ac,aR,aS int64
h=0
ad=m.G0
b=ad-80
m.G0=b
if l0==h{c=h
goto b
}
L=1
if l1==0{c=L
goto b
}
N= *_i32(a,uint32(l1))
if N==0{c=L
goto b
}
d=l1
j=0
k=N
l=h
n=h
o=h
p=h
q=h
r=h
w=h
k:ae=int32(*_u8(a,uint32(k)))
switch ae-99{case 0:goto l
default:s=j
t=l
u=n
v=o
e=p
f=q
g=r
i=w
case 3:goto m
case 13:goto n
case 16:goto o
case 21:goto p
}
c:O=d+20
P= *_i32(a,uint32(O))
if P!=0{d=O
j=s
k=P
l=t
n=u
o=v
p=e
q=f
r=g
w=i
goto k
}
if i==0{goto f
}
an=Fn18900(m,i,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto q
}
r:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9119859,309,8568232)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
C=0
Fn17930(m,57,103,C,C)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=C
b:m.G0=b+80
return c
d:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9109003,x,8673611)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b))=k
Fn17930(m,57,252,9040380,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=0
goto b
s:if o==0{s=j
t=l
u=n
v=d
e=p
f=q
g=r
i=d
goto c
}
x=92
goto d
e:s=j
t=l
u=n
v=o
e=p
f=q
g=r
i=w
goto c
p:aj=Fn37990(m,8762883,k+1)
a=m.M
if aj==0{goto s
}
goto e
o:ai=Fn37990(m,8873217,k+1)
a=m.M
if ai!=0{goto e
}
if o==0{s=j
t=l
u=n
v=d
e=p
f=q
g=r
i=d
goto c
}
x=81
goto d
n:ah=Fn37990(m,8594314,k+1)
a=m.M
if ah!=0{goto e
}
if n==0{s=j
t=l
u=d
v=o
e=p
f=q
g=d
i=w
goto c
}
x=70
goto d
m:ag=Fn37990(m,8936401,k+1)
a=m.M
if ag!=0{goto e
}
if l==0{s=j
t=d
u=n
v=o
e=p
f=d
g=r
i=w
goto c
}
x=59
goto d
l:af=Fn37990(m,8725960,k+1)
a=m.M
if af!=0{goto e
}
if j==0{s=d
t=l
u=n
v=o
e=d
f=q
g=r
i=w
goto c
}
x=48
goto d
a:return 0
f:if f==0{goto g
}
az= *_i32(a,uint32(f)+4)
if az!=4{goto t
}
D=0
*_i32(a,uint32(l0)+536)=D
*_i32(a,uint32(l0)+16)=D
E= *_i32(a,uint32(f)+8)
if E==D{goto g
}
Q=int32(*_u8(a,uint32(E)))
switch Q-75{case 0:z=24438492
F=9323998
goto h
case 1,2,3,4,6,7,8:goto i
case 5:goto u
case 9:goto v
default:}
if Q!=0{goto i
}
g:if e==0{goto j
}
aF= *_i32(a,uint32(e)+4)
if aF!=4{goto w
}
U=l0+540
V=l0+20
I= *_i32(a,uint32(e)+8)
aG= *_i32(a,uint32(l0)+540)
if aG!=0{goto x
}
y:W=0
*_i32(a,uint32(U))=W
if I==W{goto j
}
J=Fn37997(m,I)
a=m.M
if J==0{goto j
}
X=0
if 511<uint32(J){c=X
goto b
}
aI=Fn20601(m,V,U,I,J)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{c=X
goto b
}
j:Y=1
if g==0{c=Y
goto b
}
aK= *_i32(a,uint32(g)+4)
if aK!=4{goto z
}
Z= *_i32(a,uint32(g)+8)
aL= *_i32(a,uint32(l0)+4)
Fn18829(m,aL,9119859,286)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aa=0
*_i32(a,uint32(l0)+4)=aa
if Z==aa{c=Y
goto b
}
ab=Fn18840(m,Z,9119859,289)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(l0)+4)=ab
c=base.B2i32(ab!=0)
goto b
q:ap= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+76)=ap
y=b+32
*_i64(a,uint32(y)+12)= -4294967292
*_i32(a,uint32(y)+8)=b+76
*_i32(a,uint32(y)+4)=2
*_i32(a,uint32(y))=8762882
B=b+12
*_i32(a,uint32(B)+16)=0
ac=0
*_i64(a,uint32(B)+8)=ac
*_i64(a,uint32(B))=ac
aq= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=aq
aR= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=aR
aS= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=aS
ar= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l0)+548)=ar
as= *_i32(a,uint32(l0)+12)
if as==0{goto f
}
at= *_i32(a,uint32(l0)+8)
au=Fn17996(m,at,b+32)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto f
}
goto r
i:Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9119859,317,8568232)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
K=0
Fn17930(m,57,258,K,K)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c=K
goto b
t:c=0
goto b
h:A=F
G=E
A:aA=int32(*_i8(a,uint32(A)))
H=Fn18778(m,aA)
a=m.M
aB=int32(*_i8(a,uint32(G)))
R=Fn18778(m,aB)
a=m.M
if H!=R{T=R
goto B
}
S=1
aC=int32(*_u8(a,uint32(A)))
if aC!=0{A=A+S
G=G+S
goto A
}
T=H
B:if H-T!=0{goto i
}
aD= *_i32(a,uint32(z)+8)
*_i32(a,uint32(l0)+536)=aD
aE= *_i32(a,uint32(z)+4)
*_i32(a,uint32(l0)+16)=aE
goto g
u:z=24438516
F=8830352
goto h
v:z=24438504
F=8830380
goto h
w:c=0
goto b
x:Fn18832(m,V,516)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto y
z:c=0
goto b
}
func Fn22564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var j,bJ,d,aw,bK,bL,bM,ax,bN,bO,bP,bQ,bR,ay,bS,bT int32
var bU,bV,bW,S,T,U,az,aA,aB,V,aC,W,bX,bY,aD,bZ int32
var X,b0,b1,b2,aE,b3,aF,y,b4,c,z,e,b5,b,b6,b7 int32
var b8,aG,b9,ca,f,cb,Y,cc,cd,ce,aH,cf,g,cg,ch,ci int32
var Z,cj,aI,aJ,ck,cl,k,l,cm,aK,aa,A,cn,n,aL,aM int32
var aN,co,cp,ab,ac,aO,aP,aQ,aR,aS,B,C,o,cq,aT,ad int32
var D,cr,p,aU,aV,aW,cs,ct,ae,af,aX,aY,aZ,a0,a1,E int32
var F,q,a2,a3,ag,G,cu,r,a4,a5,a6,cv,cw,ah,ai,a7 int32
var a8,a9,ba,bb,H,I,s,bc,bd,aj,J,cx,t,be,bf,bg int32
var cy,cz,ak,al,bh,bi,bj,bk,bl,K,L,cA,cB,bm,cC,cD int32
var cE,cF,cG,cH,cI,bn,cJ,cK,cL,cM,bo,cN,cO,cP,cQ,cR int32
var cS,cT,cU,cV,bp,cW,cX,cY,cZ,c0,bq,c1,u,br,bs,am int32
var N,c2,v,bt,bu,bv,c3,c4,an,ao,bw,bx,by,bz,bA,O int32
var P,h,i,c5,bB,c6,bC,ap,c7,Q,bD,R,aq,ar,bE,bF int32
var c8,c9,as,at,au,bG,da,db,av,dc,dd,bH,bI,de,w,x int32
var df,dg,dh,di,dj int32
_,_=cm,cq
j=0
bJ=m.G0
d=bJ-16
m.G0=d
*_i32(a,uint32(d)+8)=l2
*_i32(a,uint32(d)+4)=j
aw=Fn17704(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(d)+12)=aw
if aw==0{goto x
}
bO=Fn17706(m,d+12,d+8,l3)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{goto y
}
bT= *_i32(a,uint32(d)+12)
bU=Fn17707(m,bT,d+4)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU==l3{goto z
}
A:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9125991,589,8410747)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aD=0
Fn17930(m,53,104,aD,aD)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
w= -1
x=j
c:df= *_i32(a,uint32(d)+4)
Fn18829(m,df,9125991,602)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
Fn17307(m,x)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *_i32(a,uint32(d)+12)
Fn17705(m,di)
a=m.M
dj=m.ExcPending
if dj==0{m.G0=d+16
return w
}
a:return 0
x:Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9125991,579,8410747)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
ax=0
Fn17930(m,53,524330,ax,ax)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
w= -1
x=j
goto c
y:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9125991,583,8410747)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ay=0
Fn17930(m,53,104,ay,ay)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
w= -1
x=j
goto c
B:X=Fn17317(m,l0,l1,0)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if X==0{goto C
}
aF= *_i32(a,uint32(d)+12)
y=0
b4=m.G0
c=b4-16
m.G0=c
z= *_i32(a,uint32(l4)+8)
e= *_i32(a,uint32(z)+8)
*_i32(a,uint32(c)+12)=y
*_i32(a,uint32(c)+8)=y
b5= *_i32(a,uint32(l4)+44)
b=Fn17281(m,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b==0{goto D
}
Fn17286(m,b)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
f=Fn17288(m,b)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
Y=Fn17288(m,b)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if Y==0{goto E
}
g=Fn17759(m,z)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if g==0{goto F
}
aI=c+12
aJ=c+8
if aI!=0{goto G
}
H:if aJ!=0{goto I
}
J:k=0
l= *_i32(a,uint32(c)+12)
cm=24142280
if l==0{goto K
}
aa= *_i32(a,uint32(l)+12)
if aa!=0{goto L
}
A=1
M:cn= *(*int32)(unsafe.Add(a,_consts[98]))
if aa!=cn{B=A
goto d
}
n= *_i32(a,uint32(l)+4)
aL= *(*int32)(unsafe.Add(a,_consts[99]))
if aL<n{B=A
goto d
}
if aa!=0{goto N
}
aM= -1
O:if n<aL{goto o
}
if n<=0{goto P
}
aN=n<<2-4
co= *_i32(a,uint32(l))
cp= *(*int32)(unsafe.Add(a,_consts[100]))
ab=aN+co
ac=cp+aN
aO=n+1
Q:aP= *_i32(a,uint32(ab))
aQ= *_i32(a,uint32(ac))
if uint32(aQ)<uint32(aP){B=A
goto d
}
if uint32(aP)<uint32(aQ){goto o
}
aR=4
aS=aO-1
if 2<=aS{ab=ab-aR
ac=ac-aR
aO=aS
goto Q
}
C=0
i:if C<0{goto j
}
o= *_i32(a,uint32(c)+8)
cq=24142280
if o==0{goto R
}
ad= *_i32(a,uint32(o)+12)
if ad!=0{goto S
}
D=1
T:cr= *(*int32)(unsafe.Add(a,_consts[98]))
if ad!=cr{E=D
goto e
}
p= *_i32(a,uint32(o)+4)
aU= *(*int32)(unsafe.Add(a,_consts[99]))
if aU<p{E=D
goto e
}
if ad!=0{goto U
}
aV= -1
V:if p<aU{goto p
}
if p<=0{goto W
}
aW=p<<2-4
cs= *_i32(a,uint32(o))
ct= *(*int32)(unsafe.Add(a,_consts[100]))
ae=aW+cs
af=ct+aW
aX=p+1
X:aY= *_i32(a,uint32(ae))
aZ= *_i32(a,uint32(af))
if uint32(aZ)<uint32(aY){E=D
goto e
}
if uint32(aY)<uint32(aZ){goto p
}
a0=4
a1=aX-1
if 2<=a1{ae=ae-a0
af=af-a0
aX=a1
goto X
}
F=0
k:if F<0{goto j
}
q= *_i32(a,uint32(c)+12)
if q!=0{goto Y
}
a2=0
Z:if a2==0{goto aa
}
ag= *_i32(a,uint32(e)+12)
if ag!=0{goto ab
}
G=1
ac:cu= *_i32(a,uint32(q)+12)
if ag!=cu{H=G
goto f
}
r= *_i32(a,uint32(e)+4)
a4= *_i32(a,uint32(q)+4)
if a4<r{H=G
goto f
}
if ag!=0{goto ad
}
a5= -1
ae:if r<a4{goto q
}
if r<=0{goto af
}
a6=r<<2-4
cv= *_i32(a,uint32(e))
cw= *_i32(a,uint32(q))
ah=a6+cv
ai=cw+a6
a7=r+1
ag:a8= *_i32(a,uint32(ah))
a9= *_i32(a,uint32(ai))
if uint32(a9)<uint32(a8){H=G
goto f
}
if uint32(a8)<uint32(a9){goto q
}
ba=4
bb=a7-1
if 2<=bb{ah=ah-ba
ai=ai-ba
a7=bb
goto ag
}
I=0
l:if I<=0{goto j
}
s= *_i32(a,uint32(c)+8)
if s!=0{goto ah
}
bc=0
ai:if bc==0{goto aj
}
aj= *_i32(a,uint32(e)+12)
if aj!=0{goto ak
}
J=1
al:cx= *_i32(a,uint32(s)+12)
if aj!=cx{K=J
goto g
}
t= *_i32(a,uint32(e)+4)
be= *_i32(a,uint32(s)+4)
if be<t{K=J
goto g
}
if aj!=0{goto am
}
bf= -1
an:if t<be{goto r
}
if t<=0{goto ao
}
bg=t<<2-4
cy= *_i32(a,uint32(e))
cz= *_i32(a,uint32(s))
ak=bg+cy
al=cz+bg
bh=t+1
ap:bi= *_i32(a,uint32(ak))
bj= *_i32(a,uint32(al))
if uint32(bj)<uint32(bi){K=J
goto g
}
if uint32(bi)<uint32(bj){goto r
}
bk=4
bl=bh-1
if 2<=bl{ak=ak-bk
al=al-bk
bh=bl
goto ap
}
L=0
m:if 0<L{goto aq
}
j:Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9125991,445,8410818)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
bm=0
Fn17930(m,53,101,bm,bm)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
h=k
i=g
b:Fn17756(m,i)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
if b!=0{goto ar
}
s:Fn17285(m,b)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
m.G0=c+16
w=h
x=X
goto c
z:bW= *_i32(a,uint32(d)+4)
S=0
if l3==S{W=S
goto t
}
T=l2
U=bW
az=l3
as:aA=int32(*_u8(a,uint32(T)))
aB=int32(*_u8(a,uint32(U)))
if aA==aB{goto at
}
W=aA-aB
t:if W==0{goto B
}
goto A
at:V=1
aC=az-V
if aC!=0{T=T+V
U=U+V
az=aC
goto as
}
W=S
goto t
C:Fn17928(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
Fn17929(m,9125991,595,8410747)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aE=0
Fn17930(m,53,524291,aE,aE)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
w= -1
x=j
goto c
D:Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9125991,412,8410818)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aG=0
Fn17930(m,53,524291,aG,aG)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
h=0
i=y
goto b
E:Fn17928(m)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
Fn17929(m,9125991,419,8410818)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aH=0
Fn17930(m,53,524291,aH,aH)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
h=0
i=y
goto b
F:Fn17928(m)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
Fn17929(m,9125991,425,8410818)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
Z=0
Fn17930(m,53,524304,Z,Z)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
h=Z
i=0
goto b
G:ck= *_i32(a,uint32(aF))
*_i32(a,uint32(aI))=ck
goto H
I:cl= *_i32(a,uint32(aF)+4)
*_i32(a,uint32(aJ))=cl
goto J
aq:cD= *_i32(a,uint32(c)+12)
cE= *_i32(a,uint32(c)+8)
cF=Fn17353(m,f,cD,cE,e,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{goto au
}
cK= *_i32(a,uint32(f)+4)
if cK==0{goto av
}
cO= *_i32(a,uint32(c)+8)
cP= *_i32(a,uint32(l4)+12)
cQ=Fn17781(m,z,g,cO,cP,f,b)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if cQ!=0{goto aw
}
ax:Fn17928(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn17929(m,9125991,461,8410818)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
bp=0
Fn17930(m,53,524304,bp,bp)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
h=k
i=g
goto b
K:if l!=0{goto ay
}
aK=1
az:C=aK
goto i
ay:aK= -1
goto az
L:A= -1
goto M
d:C=B
goto i
N:aM=1
goto O
o:B=aM
goto d
P:C=0
goto i
R:if o!=0{goto aA
}
aT=1
aB:F=aT
goto k
aA:aT= -1
goto aB
S:D= -1
goto T
e:F=E
goto k
U:aV=1
goto V
p:E=aV
goto e
W:F=0
goto k
Y:a2=e
goto Z
aa:if e!=0{goto aC
}
a3=base.B2i32(q!=0)
aD:I=a3
goto l
aC:a3= -1
goto aD
ab:G= -1
goto ac
f:I=H
goto l
ad:a5=1
goto ae
q:H=a5
goto f
af:I=0
goto l
ah:bc=e
goto ai
aj:if e!=0{goto aE
}
bd=base.B2i32(s!=0)
aF:L=bd
goto m
aE:bd= -1
goto aF
ak:J= -1
goto al
g:L=K
goto m
am:bf=1
goto an
r:K=bf
goto g
ao:L=0
goto m
au:Fn17928(m)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
Fn17929(m,9125991,450,8410818)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
bn=0
Fn17930(m,53,524291,bn,bn)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
h=k
i=g
goto b
av:Fn17928(m)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
Fn17929(m,9125991,455,8410818)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
bo=0
Fn17930(m,53,101,bo,bo)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
h=k
i=g
goto b
aG:cX=Fn17353(m,f,X,Y,e,b)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX==0{goto aH
}
u= *_i32(a,uint32(c)+12)
if f!=0{goto aI
}
br=0
aJ:if br==0{goto aK
}
am= *_i32(a,uint32(u)+12)
if am!=0{goto aL
}
N=1
aM:c2= *_i32(a,uint32(f)+12)
if am!=c2{O=N
goto h
}
v= *_i32(a,uint32(u)+4)
bt= *_i32(a,uint32(f)+4)
if bt<v{O=N
goto h
}
if am!=0{goto aN
}
bu= -1
aO:if v<bt{goto u
}
if v<=0{goto aP
}
bv=v<<2-4
c3= *_i32(a,uint32(u))
c4= *_i32(a,uint32(f))
an=bv+c3
ao=c4+bv
bw=v+1
aQ:bx= *_i32(a,uint32(an))
by= *_i32(a,uint32(ao))
if uint32(by)<uint32(bx){O=N
goto h
}
if uint32(bx)<uint32(by){goto u
}
bz=4
bA=bw-1
if 2<=bA{an=an-bz
ao=ao-bz
bw=bA
goto aQ
}
P=0
n:h=base.B2i32(P==0)
i=g
goto b
aw:cS=Fn17776(m,z,g,Y,0,b)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
if cS!=0{goto aG
}
goto ax
aH:Fn17928(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17929(m,9125991,466,8410818)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
bq=0
Fn17930(m,53,524291,bq,bq)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
h=k
i=g
goto b
aI:br=u
goto aJ
aK:if u!=0{goto aR
}
bs=base.B2i32(f!=0)
aS:P=bs
goto n
aR:bs= -1
goto aS
aL:N= -1
goto aM
h:P=O
goto n
aN:bu=1
goto aO
u:O=bu
goto h
aP:P=0
goto n
ar:bB= *_i32(a,uint32(b)+36)
if bB!=0{goto aT
}
c6= *_i32(a,uint32(b)+24)
bC=c6-1
*_i32(a,uint32(b)+24)=bC
ap= *_i32(a,uint32(b)+32)
c7= *_i32(a,uint32(b)+20)
Q= *_i32(a,uint32(c7+bC<<2))
if uint32(ap)<=uint32(Q){goto v
}
bD= *_i32(a,uint32(b)+12)
R=ap-Q
*_i32(a,uint32(b)+12)=bD-R
aq=1
ar=(bD-aq)&15
if R&aq==0{as=R
at=ar
goto w
}
bE=1
bF=R-bE
if ar!=0{as=bF
at=ar-bE
goto w
}
c8= *_i32(a,uint32(b)+4)
c9= *_i32(a,uint32(c8)+320)
*_i32(a,uint32(b)+4)=c9
as=bF
at=15
w:if ap==Q+aq{goto v
}
au=at
bG=as
aU:if au==0{goto aV
}
av=au-1
aW:if av!=0{goto aX
}
dc= *_i32(a,uint32(b)+4)
dd= *_i32(a,uint32(dc)+320)
*_i32(a,uint32(b)+4)=dd
bH=15
aY:bI=bG-2
if bI!=0{au=bH
bG=bI
goto aU
}
v: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=Q
goto s
aT: *_i32(a,uint32(b)+36)=bB-1
goto s
aV:da= *_i32(a,uint32(b)+4)
db= *_i32(a,uint32(da)+320)
*_i32(a,uint32(b)+4)=db
av=15
goto aW
aX:bH=av-1
goto aY
}
func Fn22948(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,e,ar,b,h,as,at,B,k,au,av,C,aw,d,D,E int32
var ax,ay,F,az,G,aA,aB,aC,H,I,J,K,aD,L,aE,aF int32
var aG,q,N,f,O,P,r,s,t,aH,Q,u,aI,aJ,R,aK int32
var v,aL,w,i,aM,l,aN,aO,S,aP,T,U,V,W,aQ,X int32
var Y,x,Z,aa,aR,ab,y,c,ac,ad,aS,ae,af,ag,ah,ai int32
var aT,aj,z,ak,aU,A,n,aV,al,am,o,g,aW,aX,aY,aZ int32
var a0,a1,an,a2,a3,a4,a5,ao,a6,p,a7,ap,a8,a9,ba,bb int32
var j int32
aq=m.G0
e=aq-32
m.G0=e
ar=int32(*_u8(a,uint32(l0)+8))
if ar!=2{j=0
goto b
}
b= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=h
as=int32(*_u8(a,uint32(b)+17))
if as==0{goto c
}
at= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+8)
if B!=0{goto h
}
i:aw=int32(*_u8(a,uint32(b)+18))
if aw!=0{goto c
}
d= *_i32(a,uint32(b)+48)
if 2<=uint32(d){goto j
}
I=0
k:if I!=d{goto l
}
m: *_i32(a,uint32(e)+8)=9116851
*_i32(a,uint32(e)+4)=77455
*_i32(a,uint32(e))=8713303
L=11
Fn22847(m,L,9158234,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
j=L
b:m.G0=e+32
return j
c:ap= *_i32(a,uint32(b))
a8=int32(*_u8(a,uint32(b)+19))
if a8!=0{goto n
}
o:ba=Fn22945(m,ap,l1,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
j=ba
goto b
h:k=B
p:au=int32(*_u8(a,uint32(k)+1))
av=au&251
*_u8(a,uint32(k)+1)=uint8(av)
C= *_i32(a,uint32(k)+24)
if C!=0{k=C
goto p
}
goto i
q:aF= *_i32(a,uint32(b)+12)
aG= *_i32(a,uint32(aF)+56)
q= *_i32(a,uint32(aG)+36)
N=8
f=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(N)%32))^base.I32_rotr(q,N)
O= *_i32(a,uint32(h)+264)
if O!=0{goto r
}
w=J
i=f
s:aM= *_i32(a,uint32(b)+40)
l=base.I32_div_u_s(aM,int32(5))
if uint32(d)<=1{goto t
}
S=2
aP= *_i32(a,uint32(b)+36)
T=base.I32_div_u_s(w,aP)
U=d-S
V=1
W=l+V
aQ=base.I32_rem_u_s(U,W)
X=U-aQ
if T==X+V{goto u
}
Y=S
v:x=T
Z=W
aa=Y+X
w:aR=base.I32_div_u_s(aa+(l+(i-d)),l)
ab=d-(i+aR)
y=x+1
c=ab-base.B2i32(uint32(y)<uint32(d))&base.B2i32(uint32(ab)<uint32(y))
e:if 2<=uint32(c){goto x
}
ag=0
y:ah=c-1
if ag==c{c=ah
goto e
}
if c==y{c=ah
goto e
}
if uint32(d)<uint32(c){goto z
}
if uint32(d)<=uint32(c){o=1
g=0
goto d
}
aj= *_i32(a,uint32(b)+8)
if aj!=0{goto A
}
B:A=d
C:n=Fn22965(m,b,c,A,base.B2i32(i==f))
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
al=base.B2i32(n==0)
am=A-1
if uint32(am)<=uint32(c){o=al
g=n
goto d
}
if n==0{A=am
goto C
}
o=al
g=n
d:if(o^1)&base.B2i32(g!=101)!=0{p=g
goto f
}
if f==0{p=g
goto f
}
aW= *_i32(a,uint32(b)+12)
aX= *_i32(a,uint32(aW)+72)
aY=Fn22952(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if i==f{goto D
}
E:a4= *_i32(a,uint32(b)+12)
a5= *_i32(a,uint32(a4)+56)
ao=8
*_i32(a,uint32(a5)+28)=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(c,ao)
*_i32(a,uint32(b)+48)=c
a6=1
*_u8(a,uint32(b)+19)=uint8(a6)
p=aY
f:if p==0{goto c
}
Fn22966(m,at)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
j=p
goto b
j:D=2
E=d-D
ax= *_i32(a,uint32(b)+40)
ay=base.I32_div_u_s(ax,int32(5))
F=1
az=base.I32_rem_u_s(E,ay+F)
G=E-az
aA= *(*int32)(unsafe.Add(a,_consts[101]))
aB= *_i32(a,uint32(b)+36)
aC=base.I32_div_u_s(aA,aB)
if G+F==aC{goto F
}
H=D
G:I=H+G
goto k
F:H=3
goto G
l:J= *(*int32)(unsafe.Add(a,_consts[101]))
K= *_i32(a,uint32(b)+36)
aD=base.I32_div_u_s(J,K)
if d!=aD+1{goto q
}
goto m
a:return 0
r:P= *_i32(a,uint32(h)+16)
r= *_i32(a,uint32(h)+20)
if r<=0{goto H
}
s=P+4
t=0
I:aH= *_i32(a,uint32(s))
if aH==l0{u=t
goto g
}
Q=t+1
if r!=Q{s=s+16
t=Q
goto I
}
u=r
g:aI= *_i32(a,uint32(h)+256)
aJ= *_i32(a,uint32(P+u<<4))
R=m.T0[O].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aI,aJ,d,f,K)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if uint32(R)<uint32(f){goto J
}
v=f
K:if v==0{goto c
}
aL= *(*int32)(unsafe.Add(a,_consts[101]))
w=aL
i=v
goto s
H:u=0
goto g
J:v=R
goto K
t:aN= *_i32(a,uint32(b)+36)
aO=base.I32_div_u_s(w,aN)
x=aO
Z=l+1
aa=0
goto w
u:Y=3
goto v
x:ac=2
ad=c-ac
aS=base.I32_rem_u_s(ad,Z)
ae=ad-aS
if ae+1==x{goto L
}
af=ac
M:ag=af+ae
goto y
L:af=3
goto M
z: *_i32(a,uint32(e)+24)=9116851
*_i32(a,uint32(e)+20)=77482
*_i32(a,uint32(e)+16)=8713303
ai=11
Fn22847(m,ai,9158234,e+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
j=ai
goto b
A:z=0
ak=Fn22964(m,aj,z,z)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if ak!=0{o=z
g=ak
goto d
}
goto B
D:a0= *_i32(a,uint32(b)+12)
a1= *_i32(a,uint32(a0)+56)
an=0
*_i32(a,uint32(a1)+32)=an
a2= *_i32(a,uint32(b)+12)
a3= *_i32(a,uint32(a2)+56)
*_i32(a,uint32(a3)+36)=an
goto E
n:a9= *_i32(a,uint32(b)+48)
*_i32(a,uint32(ap)+28)=a9
goto o
}
func Fn23232(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,j,d,b,v,w,x,y,z,A,B,C,D,E int32
var F,G,H,I,J,K,L,k,g,l,N,O,P,Q,R,S int32
var T,U,V,W,e,n,X,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,f,o,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,p,ax,ay,q,h,r,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,i,c,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_=G,I,R,T,Y,ae,ag,al,ar,at,aD,aF,aU,aW
s= *_i32(a,uint32(l1)+20)
Fn23233(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l1)+20)=0
u=int32(*_u8(a,uint32(l1)+67))
if u!=0{goto h
}
i:ay= *_i32(a,uint32(l1)+44)
if ay!=0{goto c
}
q= *_i32(a,uint32(l1)+40)
if q==0{goto c
}
h=q
j:r= *_i32(a,uint32(h)+4)
az= *(*int32)(unsafe.Add(a,_consts[102]))
if az!=0{goto k
}
l:aH= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[aH].(func(*base.Module,int32))(m,h)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if r!=0{h=r
goto j
}
c:i=0
*_u8(a,uint32(l1)+64)=uint8(i)
*_i64(a,uint32(l1)+48)=0
*_i32(a,uint32(l1)+40)=i
*_i32(a,uint32(l1)+56)=i
*_i32(a,uint32(l1)+8)=i
c= *_i32(a,uint32(l1)+32)
if c!=0{goto m
}
n: *_i32(a,uint32(l1)+32)=0
return
a:return
h:j=0
o:d=l1+72+j*88
b= *_i32(a,uint32(d)+16)
if b==0{goto b
}
if l0==0{goto d
}
v= *_i32(a,uint32(l0)+356)
if uint32(v)<=uint32(b){goto e
}
w= *_i32(a,uint32(l0)+348)
if uint32(w)<=uint32(b){goto p
}
y= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(y){goto e
}
z= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=z
*_i32(a,uint32(l0)+336)=b
b:k= *_i32(a,uint32(d)+24)
if k!=0{goto q
}
r:e= *_i32(a,uint32(d)+48)
if e!=0{goto s
}
t:f= *_i32(a,uint32(d)+64)
if f!=0{goto u
}
v:base.MemoryFill(m,d,int32(0),int32(88))
*_i32(a,uint32(d)+12)=l1
p=j+1
ax=int32(*_u8(a,uint32(l1)+67))
if uint32(p)<uint32(ax){j=p
goto o
}
goto i
d:C= *(*int32)(unsafe.Add(a,_consts[102]))
if C!=0{goto w
}
x:K= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[K].(func(*base.Module,int32))(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
e:A= *_i32(a,uint32(l0)+528)
if A==0{goto d
}
Fn22852(m,l0,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
p:x= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=x
*_i32(a,uint32(l0)+344)=b
goto b
w:D= *(*int32)(unsafe.Add(a,_consts[104]))
E=m.T0[D].(func(*base.Module,int32)int32)(m,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=28166848
H= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=H-E
I=28166884
J= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=J-1
goto x
q:g=k
y:l= *_i32(a,uint32(g)+4)
N= *(*int32)(unsafe.Add(a,_consts[102]))
if N!=0{goto z
}
A:V= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[V].(func(*base.Module,int32))(m,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if l!=0{g=l
goto y
}
goto r
z:O= *(*int32)(unsafe.Add(a,_consts[104]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=28166848
S= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=S-P
T=28166884
U= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=U-1
goto A
s:n= *_i32(a,uint32(e))
if n!=0{goto B
}
C:aa= *(*int32)(unsafe.Add(a,_consts[102]))
if aa!=0{goto D
}
E:ai= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[ai].(func(*base.Module,int32))(m,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto t
B:X= *_i32(a,uint32(n)+4)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(e))=0
goto C
D:ab= *(*int32)(unsafe.Add(a,_consts[104]))
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=28166848
af= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=af-ac
ag=28166884
ah= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=ah-1
goto E
u:o= *_i32(a,uint32(f))
if o!=0{goto F
}
G:an= *(*int32)(unsafe.Add(a,_consts[102]))
if an!=0{goto H
}
I:av= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[av].(func(*base.Module,int32))(m,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto v
F:ak= *_i32(a,uint32(o)+4)
al=m.T0[ak].(func(*base.Module,int32)int32)(m,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f))=0
goto G
H:ao= *(*int32)(unsafe.Add(a,_consts[104]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=28166848
as= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=as-ap
at=28166884
au= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=au-1
goto I
k:aA= *(*int32)(unsafe.Add(a,_consts[104]))
aB=m.T0[aA].(func(*base.Module,int32)int32)(m,h)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=28166848
aE= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=aE-aB
aF=28166884
aG= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=aG-1
goto l
m:if l0==0{goto f
}
aJ= *_i32(a,uint32(l0)+356)
if uint32(aJ)<=uint32(c){goto g
}
aK= *_i32(a,uint32(l0)+348)
if uint32(aK)<=uint32(c){goto J
}
aM= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(aM){goto g
}
aN= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=aN
*_i32(a,uint32(l0)+336)=c
*_i32(a,uint32(l1)+32)=0
return
f:aQ= *(*int32)(unsafe.Add(a,_consts[102]))
if aQ!=0{goto K
}
L:aY= *(*int32)(unsafe.Add(a,_consts[103]))
m.T0[aY].(func(*base.Module,int32))(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto n
g:aO= *_i32(a,uint32(l0)+528)
if aO==0{goto f
}
Fn22852(m,l0,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l1)+32)=0
return
J:aL= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=aL
*_i32(a,uint32(l0)+344)=c
*_i32(a,uint32(l1)+32)=0
return
K:aR= *(*int32)(unsafe.Add(a,_consts[104]))
aS=m.T0[aR].(func(*base.Module,int32)int32)(m,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=28166848
aV= *(*int32)(unsafe.Add(a,_consts[105]))
*(*int32)(unsafe.Add(a,_consts[105]))=aV-aS
aW=28166884
aX= *(*int32)(unsafe.Add(a,_consts[106]))
*(*int32)(unsafe.Add(a,_consts[106]))=aX-1
goto L
}
func Fn23823(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,d,b,N,y,O,c,e,P,Q,R,S,T,z,h,U int32
var V,W,X,Y,Z,aa,k,ab,ac,A,ad,ae,af,f,ag,ah int32
var ai,p,l,n,B,q,aj,ak,al,am,C,D,an,ao,ap,aq int32
var E,ar,as,at,au,r,F,av,aw,G,ax,H,ay,az,aA,aB int32
var aC,I,aD,aE,s,t,aF,aG,aH,u,J,aI,aJ,i,K,aK int32
var j,aL int32
var v,aM,aN,aO,g,L int64
var aP,aQ,o,w float64
_,_=X,ag
x=0
v=0
d=m.G0
b=d+ -64
m.G0=b
*_u16(a,uint32(b)+60)=uint16(x)
*_i32(a,uint32(b)+56)=x
*_i64(a,uint32(b)+44)=v
N= *_i32(a,uint32(l0))
y= *_i32(a,uint32(N)+20)
*_i32(a,uint32(b)+40)=y
O= *_i32(a,uint32(y)+120)
*_i32(a,uint32(b)+52)=O
c= *_i32(a,uint32(l2))
e=int32(*_u16(a,uint32(c)+16))
P=int32(*_u8(a,uint32(e&63)+uint32(_consts[107])))
switch P-1{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
default:}
Fn22863(m,d+-24,9260975,4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:G= *_i32(a,uint32(b)+44)
if G==0{goto f
}
ax= *_i32(a,uint32(b)+56)
H=0
*_u8(a,uint32(G+ax))=uint8(H)
ay= *_i32(a,uint32(b)+52)
if ay==H{goto f
}
az=int32(*_u8(a,uint32(b)+61))
if az&4!=0{goto f
}
aA=Fn22875(m,d+-24)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
I=aA
p:aD= *_i32(a,uint32(b)+56)
Fn22991(m,l0,I,aD,1,15567)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
s=int32(*_u8(a,uint32(b)+60))
if s==0{goto h
}
t= *_i32(a,uint32(l0))
aF=int32(*_u8(a,uint32(t)+17))
if aF&144==0{goto q
}
Fn22918(m,t)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
u=int32(*_u8(a,uint32(b)+60))
if u!=0{goto r
}
J= -1
s: *_i32(a,uint32(l0)+20)=J
aI= *_i32(a,uint32(l0))
aJ=int32(*_u16(a,uint32(aI)+16))
if aJ&1==0{goto h
}
i=u
t:switch i-100{case 0:j=8953370
goto d
case 1:goto u
default:}
K=8646069
if 28<uint32(i){j=K
goto d
}
if int32(1)<<(uint(i)%32)&21037060!=0{j=K
goto d
}
aK= *_i32(a,uint32(i<<2)+uint32(_consts[108]))
j=aK
d:Fn22991(m,l0,j,-1,1,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
h:m.G0=b- -64
return
n:ap= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(ap)+8)
E=514
if e&E!=E{goto i
}
ar=int32(*_u8(a,uint32(c)+18))
if ar!=1{goto i
}
as= *_i32(a,uint32(c)+8)
r=as
j: *_i32(a,uint32(b)+32)=r
if aq!=0{goto v
}
F=9236506
w:Fn22868(m,d+-24,F,d+-32)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
o:Z=Fn22979(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
k=int32(*_u16(a,uint32(c)+16))
if k&2==0{goto k
}
ab=int32(*_u8(a,uint32(c)+18))
if ab!=1{goto k
}
ac= *_i32(a,uint32(c)+12)
f=ac
e:L=base.I64_extend_i32_s(f)<<1
ag=Fn22867(m,d+-24,L+4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(b)+60))
if ai!=0{goto c
}
p= *_i32(a,uint32(b)+44)
if 0<f{goto x
}
y:D=base.I32_wrap_i64(L)
an=39
*_u16(a,uint32(p+D+2))=uint16(an)
ao=10072
*_u16(a,uint32(p))=uint16(ao)
*_i32(a,uint32(b)+56)=D+3
goto c
l:if e&36!=0{goto z
}
if e&8!=0{goto A
}
if e&18==0{g=v
goto b
}
S= *_i32(a,uint32(c)+8)
if S==0{g=v
goto b
}
T=m.G0
z=16
h=T-z
m.G0=h
*_i64(a,uint32(h)+8)=0
U= *_i32(a,uint32(c)+8)
V= *_i32(a,uint32(c)+12)
W=int32(*_u8(a,uint32(c)+18))
X=Fn23037(m,U,h+8,V,W)
a=m.M
aO= *_i64(a,uint32(h)+8)
m.G0=h+z
g=aO
b: *_i64(a,uint32(b)+16)=g
Fn22868(m,d+-24,9012999,d+-48)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto c
m:if e&8!=0{goto B
}
if e&36!=0{goto C
}
if e&18==0{o=float64(0)
goto g
}
aQ=Fn22865(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
o=aQ
g: *_f64(a,uint32(b))=o
Fn22868(m,d+-24,8863001,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto c
B:aP= *_f64(a,uint32(c))
o=aP
goto g
C:aM= *_i64(a,uint32(c))
o=base.F64_convert_i64_s(aM)
goto g
a:return
z:aN= *_i64(a,uint32(c))
g=aN
goto b
A:w= *_f64(a,uint32(c))
if base.F64_lt(w,float64(-9.223372036854775e+18))!=0{goto D
}
if base.F64_gt(w,float64(9.223372036854775e+18))!=0{goto E
}
g=base.I64_trunc_sat_f64_s(w)
goto b
D:g=int64(-9223372036854775807-1)
goto b
E:g=9223372036854775807
goto b
k:if k&16!=0{goto F
}
if k&1!=0{f=0
goto e
}
ae=Fn22983(m,c,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=ae
goto e
F:A= *_i32(a,uint32(c)+12)
if k&1024==0{f=A
goto e
}
ad= *_i32(a,uint32(c))
f=ad+A
goto e
x:l=p+3
n=Z
B=f
G:q=1
aj=int32(*_u8(a,uint32(n)))
ak=int32(*_u8(a,uint32(int32(uint32(aj)>>4))+uint32(_consts[109])))
*_u8(a,uint32(l-q))=uint8(ak)
al=int32(*_u8(a,uint32(n)))
am=int32(*_u8(a,uint32(al&15)+uint32(_consts[109])))
*_u8(a,uint32(l))=uint8(am)
C=B-q
if C!=0{l=l+2
n=n+q
B=C
goto G
}
goto y
i:if e&1!=0{r=0
goto j
}
at=Fn22866(m,c,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
r=at
goto j
v:F=9236509
goto w
f:aC= *_i32(a,uint32(b)+44)
I=aC
goto p
q: *_i32(a,uint32(l0)+20)=s
aG=1
*_u16(a,uint32(t)+16)=uint16(aG)
i=s
goto t
r:J=u
goto s
u:j=8953956
goto d
}
func Fn23854(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,K,b,L,N,O,l,n,o,p,q,r,s,f,g,P int32
var d,e,Q,R,C,S,D,t,T,i,u,E,v,w,x,F int32
var U,V,G,k,y,H,W,X,h,Y,Z,aa,ab,ac,z,A int32
var ad,ae,af,I,ag,j,ah,B int32
var J int64
c=0
K=m.G0
b=K-32
m.G0=b
base.MemoryFill(m,l0+4,c,int32(132))
base.MemoryFill(m,l0+208,c,int32(76))
*_i32(a,uint32(l0))=l2
L= *_i32(a,uint32(l2)+268)
*_i32(a,uint32(l0)+168)=L
*_i32(a,uint32(l2)+268)=l0
N=int32(*_u8(a,uint32(l2)+87))
if N!=0{goto j
}
k:if l3==0{goto l
}
l=int32(*_u8(a,uint32(l3)))
if l==0{goto m
}
if l&223!=67{goto n
}
n=int32(*_u8(a,uint32(l3)+1))
if n==0{goto o
}
if n&223!=82{goto p
}
o=int32(*_u8(a,uint32(l3)+2))
if o==0{goto q
}
if o&223!=69{goto r
}
p=int32(*_u8(a,uint32(l3)+3))
if p==0{goto s
}
if p&223!=65{goto t
}
q=int32(*_u8(a,uint32(l3)+4))
if q==0{goto u
}
if q&223!=84{goto v
}
r=int32(*_u8(a,uint32(l3)+5))
if r==0{goto w
}
if r&223!=69{goto x
}
s=int32(*_u8(a,uint32(l3)+6))
if s==0{goto y
}
if s==32{goto f
}
f=s+24560192
g=9608876
b:P=int32(*_u8(a,uint32(f)))
d=P
e=g
a:Q=int32(*_u8(a,uint32(e)))
R=int32(*_u8(a,uint32(Q)+uint32(_consts[110])))
if d==R{goto f
}
*_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=121725
*_i32(a,uint32(b)+16)=8713303
C=11
Fn22847(m,C,9158234,b+16)
a=m.M
S=m.ExcPending
if S!=0{goto e
}
B=C
g:m.G0=b+32
return B
j:Fn22913(m,l0,8402340,0)
a=m.M
O=m.ExcPending
if O==0{goto k
}
e:return 0
l:B=7
goto g
f:if l4!=0{h=1
goto c
}
if l1==0{goto z
}
D= *_i32(a,uint32(l2)+20)
t=D-1
if D<=0{goto A
}
T= *_i32(a,uint32(l2)+16)
i=t
u=T+t<<4
B:E= *_i32(a,uint32(u))
if E==0{goto h
}
v=l1
w=E
C:x=int32(*_u8(a,uint32(w)))
F=int32(*_u8(a,uint32(v)))
if x==F{goto D
}
U=int32(*_u8(a,uint32(x)+uint32(_consts[110])))
V=int32(*_u8(a,uint32(F)+uint32(_consts[110])))
if U!=V{goto h
}
E:G=1
v=v+G
w=w+G
goto C
m:d=c
e=9608870
goto a
n:f=l+24560192
g=9608870
goto b
o:d=c
e=9608871
goto a
p:f=n+24560192
g=9608871
goto b
q:d=c
e=9608872
goto a
r:f=o+24560192
g=9608872
goto b
s:d=c
e=9608873
goto a
t:f=p+24560192
g=9608873
goto b
u:d=c
e=9608874
goto a
v:f=q+24560192
g=9608874
goto b
w:d=c
e=9608875
goto a
x:f=r+24560192
g=9608875
goto b
y:d=c
e=9608876
goto a
c:Y=2
*_u8(a,uint32(l0)+220)=uint8(Y)
*_u8(a,uint32(l2)+180)=uint8(h)
Z=1
*_u16(a,uint32(l0)+16)=uint16(Z)
*_i32(a,uint32(l0))=l2
J= *_i64(a,uint32(l2)+32)
*_i64(a,uint32(l2)+32)=J|274877906944
aa=Fn23076(m,l0,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto e
}
*_i64(a,uint32(l2)+32)=J
ac=int32(*_u8(a,uint32(l2)+87))
if ac!=0{goto F
}
z=aa
G:if z!=0{j=z
goto d
}
A=0
ad= *_i32(a,uint32(l0)+248)
if ad!=0{j=A
goto d
}
ae= *_i32(a,uint32(l0)+252)
if ae!=0{j=A
goto d
}
af= *_i32(a,uint32(l0)+256)
if af!=0{j=A
goto d
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=121746
*_i32(a,uint32(b))=8713303
I=11
Fn22847(m,I,9158234,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto e
}
j=I
d:ah=0
*_u8(a,uint32(l2)+180)=uint8(ah)
B=j
goto g
z:h= -1
goto c
A:h=t
goto c
H:h= -1
goto c
h:if i!=0{goto i
}
k=0
I:y=int32(*_u8(a,uint32(k)+uint32(_consts[111])))
H=int32(*_u8(a,uint32(l1+k)))
if y==H{goto J
}
W=int32(*_u8(a,uint32(y)+uint32(_consts[110])))
X=int32(*_u8(a,uint32(H)+uint32(_consts[110])))
if W!=X{goto i
}
K:k=k+1
goto I
D:if x!=0{goto E
}
h=i
goto c
i:if 0<i{i=i-1
u=u-16
goto B
}
goto H
J:if y!=0{goto K
}
h=0
goto c
F:z=7
goto G
}
func Fn24220(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,aq,c,j,G,H,i,I,J,o,ar,K,as,L,at,N int32
var au,p,u,O,P,v,Q,R,av,w,S,T,aw,x,f,g int32
var k,l,y,U,V,ax,z,W,d,X,h,Y,A,Z,aa,q int32
var ab,ac,ad,r,ae,B,s,ay,az,af,ag,aA,ah,C,ai,aj int32
var aB,aC,ak,al,am,aD,b,an,aE,aF,D,E,aG,t,aH,F int32
var n,ao,aI,aJ,aK,ap int64
e=0
n=0
aq=m.G0
c=aq-48
m.G0=c
*_i64(a,uint32(c)+32)=n
*_i64(a,uint32(c)+24)=n
*_i64(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=n
*_i64(a,uint32(c))=n
*_u8(a,uint32(c)+40)=uint8(e)
j= *_i32(a,uint32(l1))
if j<=e{goto g
}
G=j&3
H= *_i32(a,uint32(l1)+4)
if 4<=uint32(j){goto h
}
O=e
P=e
i:v=P*12+H+4
Q=O
R=G
j:av=int32(*_u8(a,uint32(v)))
if av==64{goto k
}
w=Q
l:S=R-1
if S!=0{v=v+12
Q=w
R=S
goto j
}
T=w
m:aw= *_i32(a,uint32(l1)+4)
x=0
f=aw
g=e
k=x
l=x
y=x
n:U=int32(*_u8(a,uint32(f+5)))
if T==0{goto o
}
if U&255==0{b=g
goto a
}
p:B= *_i32(a,uint32(f))
if B<=0{af=B
goto c
}
s=B
q:ay=int32(*_u8(a,uint32(l0)+21))
if uint32(ay)<uint32(s){af=s
goto c
}
az=int32(*_u8(a,uint32(f+4)))
ah=s
C=az
r:if base.I32_popcnt(C)!=1{b=g
goto a
}
ai=base.I32_ctz(C)-1
if 5<uint32(ai){b=g
goto a
}
aj=g+c
aB=ah+47
*_u8(a,uint32(aj+1))=uint8(aB)
aC= *_i32(a,uint32(l1)+16)
ak=aC+l
al=2
am=g+al
aD=base.I32_div_s(am,al)
*_i32(a,uint32(ak))=aD
ao=base.I64_extend_i32_u(ai<<3)
aI=int64(base.Ui64(int64(77259000137025))>>(uint(ao)%64))
*_u8(a,uint32(aj))=uint8(aI)
aJ=int64(base.Ui64(int64(1103806660608))>>(uint(ao)%64))
*_u8(a,uint32(ak+4))=uint8(aJ)
b=am
a:an=k+1
if an<j{goto s
}
t: *_i32(a,uint32(l1)+28)=1
*_i32(a,uint32(l1)+20)=2
if b<=0{t=b
goto b
}
aE=Fn22857(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto d
}
if aE!=0{goto u
}
D=b+1
E=Fn22859(m,base.I64_extend_i32_u(D))
a=m.M
aG=m.ExcPending
if aG!=0{goto d
}
*_i32(a,uint32(l1)+24)=E
if E==0{F=7
goto e
}
if D==0{t=b
goto b
}
base.MemoryCopy(m,E,c,D)
t=b
b:aK= *_i64(a,uint32(l0)+48)
aH=base.I32_div_s(t,int32(2))
ap=aK>>(uint(base.I64_extend_i32_u(aH))%64)
*_i64(a,uint32(l1)+48)=ap
*_f64(a,uint32(l1)+40)=base.F64_mul(base.F64_convert_i64_s(ap),float64(6))
v:F=0
e:m.G0=c+48
return F
g: *_i32(a,uint32(l1)+28)=1
*_i32(a,uint32(l1)+20)=2
t=e
goto b
h:i=H+40
I=e
J=e
w:o=1
ar=int32(*_u8(a,uint32(i-36)))
if ar==64{goto x
}
K=I
y:as=int32(*_u8(a,uint32(i-24)))
if as==64{goto z
}
L=K
A:at=int32(*_u8(a,uint32(i-12)))
if at==64{goto B
}
N=L
C:au=int32(*_u8(a,uint32(i)))
if au==64{goto D
}
p=N
E:u=J+4
if j&2147483644!=u{i=i+48
I=p
J=u
goto w
}
if G==0{T=p
goto m
}
O=p
P=u
goto i
x:K=o
goto y
z:L=o
goto A
B:N=o
goto C
D:p=o
goto E
k:w=1
goto l
c:ag=64
aA=int32(*_u8(a,uint32(f+4)))
if aA!=ag{b=g
goto a
}
ah=af
C=ag
goto r
o:if U&255==0{b=g
goto a
}
V= *_i32(a,uint32(f))
if 0<V{s=V
goto q
}
ax=int32(*_u8(a,uint32(f+4)))
if ax!=2{goto p
}
z= *_i32(a,uint32(l1)+16)
if l==0{goto f
}
W=0
if 4<=uint32(k){goto F
}
Z=W
G:aa=3
q=z+Z<<(uint(aa)%32)
ab=y&aa
H:ac=0
*_i32(a,uint32(q))=ac
*_u8(a,uint32(q+4))=uint8(ac)
ad=ab-1
if ad!=0{q=q+8
ab=ad
goto H
}
f:r=1
*_i32(a,uint32(l1)+20)=r
*_i32(a,uint32(l1)+56)=r
*_i64(a,uint32(l1)+48)=1
*_i64(a,uint32(l1)+40)=4629137466983448576
ae=z+l
*_i32(a,uint32(ae))=r
*_u8(a,uint32(ae+4))=uint8(r)
goto v
F:d=z
X=W
I:h=0
*_i32(a,uint32(d))=h
*_u8(a,uint32(d+28))=uint8(h)
*_i32(a,uint32(d+24))=h
*_u8(a,uint32(d+20))=uint8(h)
*_i32(a,uint32(d+16))=h
*_u8(a,uint32(d+12))=uint8(h)
*_i32(a,uint32(d+8))=h
Y=4
*_u8(a,uint32(d+Y))=uint8(h)
A=X+Y
if k&-4!=A{d=d+32
X=A
goto I
}
if k&3==0{goto f
}
Z=A
goto G
s:if b<40{f=f+12
g=b
k=an
l=l+8
y=y+1
goto n
}
goto t
d:return 0
u: *_i32(a,uint32(l1)+24)=0
F=7
goto e
}
func Fn24259(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,aE,aF,aG,d,i,j,aH,aI,k,E,l,n,F,G,t int32
var H,I,e,u,J,K,L,v,aJ,w,o,p,N,O,x,P int32
var Q,f,y,R,g,q,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,h,r,ad,ae,af,ag,ah,ai,aj,z,aK,aL,ak,b,al int32
var am,aM,A,an,B,C,ao,ap,aq,aN,aO,s int32
var ar,as,at,au,av,aw float32
var c,aP,aQ,aR,aS,aT,aU,aV,aW,ax,ay,az,aA,aB,aC,aD int64
D=0
aE=m.G0
aF=m.G4
if aE-aF<65536{goto c
}
aG=m.G0
d=aG-96
m.G0=d
i= *_i32(a,uint32(l1))
if i==0{goto d
}
j= *_i32(a,uint32(l1)+24)
aH=int32(*_u8(a,uint32(j)+3))
aI=int32(*_u8(a,uint32(j)+2))
k=int32(*_u8(a,uint32(l0)+21))
E=int32(*_u8(a,uint32(l0)+23))
l=j+12
n=d+60
F=D
e:G=4
t= *_i32(a,uint32(l))
H=16
I= -16711936
e=8
*_i32(a,uint32(n-G))=int32(uint32((t^base.I32_rotr(t,H))&I)>>(uint(e)%32))^base.I32_rotr(t,e)
u= *_i32(a,uint32(l+G))
*_i32(a,uint32(n))=int32(uint32((u^base.I32_rotr(u,H))&I)>>(uint(e)%32))^base.I32_rotr(u,e)
J=F+2
if uint32(J)<uint32(k){l=l+e
n=n+e
F=J
goto e
}
K=aI<<8|aH
if 2<=uint32(K){goto f
}
g:aj=267
z= *_i32(a,uint32(i)+24)
aK=int32(*_u8(a,uint32(z)+2))
aL=int32(*_u8(a,uint32(z)+3))
ak=aK<<8|aL
if ak==0{s=aj
goto a
}
c= *_i64(a,uint32(l1)+8)
b=z
al=ak
h:aP=int64(*_u8(a,uint32(b+11)))
aQ=int64(*_u8(a,uint32(b+5)))
aR=int64(*_u8(a,uint32(b+4)))
aS=int64(*_u8(a,uint32(b+6)))
aT=int64(*_u8(a,uint32(b+7)))
aU=int64(*_u8(a,uint32(b+8)))
aV=int64(*_u8(a,uint32(b+9)))
aW=int64(*_u8(a,uint32(b+10)))
if c!=aP+(aQ<<48|aR<<56|aS<<40|aT<<32|aU<<24|aV<<16|aW<<8){goto i
}
ax=56
ay=65280
az=40
aA=16711680
aB=24
aC=4278190080
aD=8
*_i64(a,uint32(b+4))=c<<(uint(ax)%64)|c&ay<<(uint(az)%64)|(c&aA<<(uint(aB)%64)|c&aC<<(uint(aD)%64))|(int64(uint64(c)>>(uint(aD)%64))&aC|int64(uint64(c)>>(uint(aB)%64))&aA|(int64(uint64(c)>>(uint(az)%64))&ay|int64(uint64(c)>>(uint(ax)%64))))
aM=int32(*_u8(a,uint32(l0)+21))
if aM!=0{goto j
}
b: *_i32(a,uint32(i)+20)=1
aO=Fn24259(m,l0,i)
a=m.M
s=aO
a:m.G0=d+96
return s
c:base.Wasm_trap_unreachable()
for{}
d:s=D
goto a
f:L=d+60
v=d+12
aJ=int32(*_u8(a,uint32(l0)+22))
w=1
k:o=j+w*E+12
p=v
N=0
l:O=4
x= *_i32(a,uint32(o))
P=16
Q= -16711936
f=8
*_i32(a,uint32(p-O))=int32(uint32((x^base.I32_rotr(x,P))&Q)>>(uint(f)%32))^base.I32_rotr(x,f)
y= *_i32(a,uint32(o+O))
*_i32(a,uint32(p))=int32(uint32((y^base.I32_rotr(y,P))&Q)>>(uint(f)%32))^base.I32_rotr(y,f)
R=N+2
if uint32(R)<uint32(k){o=o+f
p=p+f
N=R
goto l
}
if aJ!=0{goto m
}
h=L
r=v
ad=0
n:ar= *_f32(a,uint32(h))
as= *_f32(a,uint32(r))
if base.F32_gt(ar,as)!=0{goto o
}
at=as
p: *_f32(a,uint32(h))=at
ae=4
af=h-ae
au= *_f32(a,uint32(af))
av= *_f32(a,uint32(r-ae))
if base.F32_lt(au,av)!=0{goto q
}
aw=av
r: *_f32(a,uint32(af))=aw
ag=8
ah=ad+2
if uint32(ah)<uint32(k){h=h+ag
r=r+ag
ad=ah
goto n
}
s:ai=w+1
if ai!=K{w=ai
goto k
}
goto g
m:g=L
q=v
S=0
t:T= *_i32(a,uint32(g))
U= *_i32(a,uint32(q))
if U<T{goto u
}
V=U
v: *_i32(a,uint32(g))=V
W=4
X=g-W
Y= *_i32(a,uint32(X))
Z= *_i32(a,uint32(q-W))
if Y<Z{goto w
}
aa=Z
x: *_i32(a,uint32(X))=aa
ab=8
ac=S+2
if uint32(ac)<uint32(k){g=g+ab
q=q+ab
S=ac
goto t
}
goto s
u:V=T
goto v
w:aa=Y
goto x
o:at=ar
goto p
q:aw=au
goto r
i:am=al-1
if am!=0{b=b+E
al=am
goto h
}
s=aj
goto a
j:A=b+12
an=0
B=d+56
y:C= *_i32(a,uint32(B))
ao=8
*_i32(a,uint32(A))=int32(uint32((C^base.I32_rotr(C,int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(C,ao)
ap=4
aq=an+1
aN=int32(*_u8(a,uint32(l0)+21))
if uint32(aq)<uint32(aN){A=A+ap
an=aq
B=B+ap
goto y
}
goto b
goto b
}
func Fn24739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var an,b,ao,n,ap,aq,o,ar,d,as,at,au,av,aw,J,ax int32
var h,r,ay,e,az,aA,aB,aC,aD,K,A,aE,aF,aG,L,N int32
var O,i,P,c,Q,f,s,t,u,g,R,B,S,aH,T,aI int32
var j,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,C,D,U int32
var p,V,E,v,aV,w,F,aW,W,aX,x,G,aY,X,Y,H int32
var aZ,Z,y,a0,a1,aa,a2,k,ab,a3,a4,z,a5,a6,a7,a8 int32
var a9,l,ba,bb,bc,ac,bd,be,bf,ad,bg,bh,ae,af,bi,ag int32
var bj,bk,bl,bm,ah,bn,bo,bp,bq,br,bs,bt,bu,bv,ai,bw int32
var bx,by,bz,bA,bB,bC,bD,bE,aj,bF,ak,bG,bH,bI int32
var bJ,bK,al,bL,bM,bN,bO,am,bP,bQ,q,I,bR int64
_,_,_,_,_,_,_=av,aC,bd,bg,bm,bF,bG
an= *(*int32)(unsafe.Add(a,_consts[112]))
b=m.T0[an].(func(*base.Module,int32,int32)int32)(m,1,496)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if b!=0{goto f
}
g:return 0
a:return 0
f: *_i32(a,uint32(b))=764702
n=Fn24520(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+144)=n
if n!=0{goto h
}
i:bH= *(*int32)(unsafe.Add(a,_consts[113]))
m.T0[bH].(func(*base.Module,int32))(m,b)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto g
h: *_i32(a,uint32(n)+20)=b
aq= *_i32(a,uint32(n)+2164)
*_i32(a,uint32(n)+2164)=aq|131072
o=b+192
ar=m.G0
d=ar-32
m.G0=d
as=Fn37733(m,26781864,d+16)
a=m.M
if as==0{goto j
}
av=Fn37732(m,d)
a=m.M
bK= *_i64(a,uint32(d))
aw= *_i32(a,uint32(d)+8)
al=bK
J=aw
k: *_i32(a,uint32(o)+8)=J
*_i64(a,uint32(o))=al
m.G0=d+32
ax=m.G0
h=ax-16
m.G0=h
*_i32(a,uint32(b+208))=0
r=b+216
if o!=0{goto l
}
ay=m.G0
e=ay-32
m.G0=e
az=Fn37733(m,26781864,e+16)
a=m.M
if az==0{goto m
}
aC=Fn37732(m,e)
a=m.M
bO= *_i64(a,uint32(e))
aD= *_i32(a,uint32(e)+8)
am=bO
K=aD
n: *_i32(a,uint32(h)+8)=K
*_i64(a,uint32(h))=am
m.G0=e+32
bP= *_i64(a,uint32(h)+8)
*_i64(a,uint32(r)+8)=bP
bQ= *_i64(a,uint32(h))
*_i64(a,uint32(r))=bQ
o:m.G0=h+16
A= *_i32(a,uint32(b)+144)
aE=12
*_u8(a,uint32(A)+1908)=uint8(aE)
aF=int32(*_u8(a,uint32(A)+1796))
aG=aF&254
*_u8(a,uint32(A)+1796)=uint8(aG)
L=b+164
Fn24531(m,L,l3,16148,16149,16479)
a=m.M
N=0
*_i32(a,uint32(b)+312)=N
q=0
*_i64(a,uint32(b)+304)=q
*_i64(a,uint32(b)+296)=q
*_i64(a,uint32(b)+288)=q
*_i64(a,uint32(b)+280)=q
O=b+288
*_i32(a,uint32(O)+8)=N
*_i64(a,uint32(O))=q
i=b+256
P=0
*_i32(a,uint32(i)+20)=P
*_i32(a,uint32(i)+12)=16295
*_i32(a,uint32(i)+8)=16294
*_i32(a,uint32(i)+4)=16293
*_i32(a,uint32(i))=P
*_i32(a,uint32(i)+16)=l1
c=b+16
I=0
*_i64(a,uint32(c))=I
*_i64(a,uint32(c)+8)=I
*_i32(a,uint32(c)+16)= -1
Q=0
*_i32(a,uint32(c)+4)=Q
f=b+36
*_i32(a,uint32(f)+8)=Q
*_i64(a,uint32(f))=I
s=b+48
*_i32(a,uint32(s)+8)=0
*_i64(a,uint32(s))=0
t=b+60
*_i32(a,uint32(t)+8)=0
*_i64(a,uint32(t))=0
u=b+72
*_i32(a,uint32(u)+8)=0
*_i64(a,uint32(u))=0
g=b+316
R=0
*_i32(a,uint32(g)+20)=R
*_i32(a,uint32(g)+12)=16286
*_i32(a,uint32(g)+8)=16149
*_i32(a,uint32(g)+4)=16148
*_i32(a,uint32(g))=R
*_i32(a,uint32(g)+16)=23
B=b+116
S=0
*_i32(a,uint32(B)+8)=S
*_i32(a,uint32(B)+12)=S
*_i64(a,uint32(B))=0
*_i32(a,uint32(b)+472)= -1
*_i64(a,uint32(b)+464)= -1
*_i32(a,uint32(b)+12)=100
aH=int32(*_u16(a,uint32(b)+488))
T=2
aI=aH|T
*_u16(a,uint32(b)+488)=uint16(aI)
j=b+468
aJ=Fn25152(m,b+288,T)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto b
}
aL=Fn25152(m,f,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto b
}
aN=Fn25152(m,t,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN!=0{goto b
}
aP=Fn25152(m,s,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto b
}
aR=Fn25152(m,u,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto b
}
aT=Fn25173(m,c,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto b
}
C= *_i32(a,uint32(b)+144)
D=C+4
if C==0{goto c
}
if D==0{goto c
}
*_i32(a,uint32(D))= -1
U= *_i32(a,uint32(c)+12)
p= *_i32(a,uint32(c)+8)
if U==p{goto c
}
V= *_i32(a,uint32(c)+16)
if uint32(V)<uint32(p){goto p
}
E=p
q:v=E+1
if uint32(v)<uint32(p){goto r
}
s:if v==0{goto c
}
aX= *_i32(a,uint32(c))
x=aX
G=0
t:aY= *_i32(a,uint32(x))
if aY==0{Y=x
H=G
goto d
}
X=G+1
if v!=X{x=x+4
G=X
goto t
}
u:aZ= *_i32(a,uint32(b)+144)
Z= *_i32(a,uint32(aZ)+4)
y=int32(uint32(Z)>>6)
a0= *_i32(a,uint32(f)+4)
if uint32(a0)<=uint32(y){goto e
}
a1= *_i32(a,uint32(f))
aa=a1+y<<3
bR= *_i64(a,uint32(aa))
*_i64(a,uint32(aa))=bR|int64(1)<<(uint(base.I64_extend_i32_u(Z))%64)
a2= *_i32(a,uint32(f)+8)
if uint32(a2)<=uint32(y){goto e
}
*_i32(a,uint32(f)+8)=y
e:k=b+340
*_i32(a,uint32(k)+16)=b
ab=0
*_i32(a,uint32(k)+8)=ab
*_i32(a,uint32(k)+12)=ab
*_i64(a,uint32(k))=0
a3=int32(*_u8(a,uint32(k)+20))
a4=a3|1
*_u8(a,uint32(k)+20)=uint8(a4)
z=b+368
Fn24531(m,z,l2,16148,16149,16150)
a=m.M
*_i32(a,uint32(z)+64)=0
a5=int32(*_u8(a,uint32(z)+68))
a6=a5|2
*_u8(a,uint32(z)+68)=uint8(a6)
a7=Fn25350(m,l4,b+188)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{goto b
}
a9=m.G0
l=a9-32
m.G0=l
ba=Fn14073(m,j)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto v
}
ae= -1
w:m.G0=l+32
if ae!=0{goto b
}
af=Fn14016(m,2,5,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
ag=int32(*_u16(a,uint32(b)+488))
bj=ag&65534
*_u16(a,uint32(b)+488)=uint16(bj)
if af== -1{goto x
}
bl=ag|1
*_u16(a,uint32(b)+488)=uint16(bl)
bm=Fn14042(m,af)
a=m.M
y:ah=0
z:if ah!=0{goto b
}
return b
j:bJ= *_i64(a,uint32(d)+16)
at= *_i32(a,uint32(d)+24)
au=base.I32_div_s(at,int32(1000))
al=bJ
J=au
goto k
l:bL= *_i64(a,uint32(o)+8)
*_i64(a,uint32(r)+8)=bL
bM= *_i64(a,uint32(o))
*_i64(a,uint32(r))=bM
goto o
m:bN= *_i64(a,uint32(e)+16)
aA= *_i32(a,uint32(e)+24)
aB=base.I32_div_s(aA,int32(1000))
am=bN
K=aB
goto n
b:Fn24783(m,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn24536(m,g)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn24536(m,L)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(b)+144)
Fn24418(m,b+368,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(b)+144)
Fn24412(m,b+340,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(b)+188)
Fn25351(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ai= *_i32(a,uint32(b)+144)
if ai!=0{goto A
}
B:Fn24784(m,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn25153(m,f)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn25153(m,s)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn25153(m,t)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn25153(m,u)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn25174(m,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
aj= *_i32(a,uint32(j)+4)
if aj!= -1{goto C
}
D:ak= *_i32(a,uint32(j))
if ak!= -1{goto E
}
F: *_i64(a,uint32(j))= -1
goto i
c:goto u
d: *_i32(a,uint32(c)+16)=H
*_i32(a,uint32(c)+12)=U+1
*_i32(a,uint32(Y))=C
*_i32(a,uint32(D))=H
goto c
p:E=V
goto q
r:aV= *_i32(a,uint32(c))
w=aV+E<<2+4
F=v
G:aW= *_i32(a,uint32(w))
if aW==0{Y=w
H=F
goto d
}
W=F+1
if p!=W{w=w+4
F=W
goto G
}
goto s
v:bc= *_i32(a,uint32(j))
ac=4
*_i32(a,uint32(l)+16)=ac
bd=Fn14043(m,bc,ac,l+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(j)+4)
ad=4
*_i32(a,uint32(l))=ad
bg=Fn14043(m,bf,ad,l)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
ae=0
goto w
x:bk= *(*int32)(unsafe.Add(a,_consts[41]))
if bk!=48{goto y
}
ah=27
goto z
A:Fn24779(m,b,ai)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx= *_i32(a,uint32(b)+144)
*_i32(a,uint32(bx)+20)=0
Fn25180(m,b+144)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto B
C:bF=Fn14042(m,aj)
a=m.M
goto D
E:bG=Fn14042(m,ak)
a=m.M
goto F
}
func Fn25551(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,f,p,B,al,am,an,ao,k,C,D,E,F,ap,aq,ar int32
var c,as,at,G,au,av,H,q,r,s,I,aw,ax,ay,az,aA int32
var t,J,K,l,b,aB,L,aC,N,aD,aE,aF,aG,O,P,Q int32
var R,aH,S,u,T,g,h,aI,d,n,U,i,V,e,v,o int32
var j,aJ,W,aK,aL,aM,w,x,y,z,X,aN,Y,Z,aO,aa int32
var ab,aP,aQ,aR,aS,aT,aU,aV,ac,aW,ad,ae,af,ag,ah,ai int32
var aj,aX int32
var aY,aZ,ak int64
A=0
f= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l0)+24)
B= *_i32(a,uint32(l0)+20)
al= *_i32(a,uint32(l1))
am= *_i32(a,uint32(al)+12)
an= *_i32(a,uint32(l1)+4)
ao= *_i32(a,uint32(an)+12)
k=am+ao+32
if uint32(B+k)<=uint32(p){l=p
goto b
}
C= *_i32(a,uint32(l0)+12)
if C==0{l=p
goto b
}
D=C
E=B
e:F=D-1
*_i32(a,uint32(l0)+12)=F
ap= *_i32(a,uint32(l0))
aq= *_i32(a,uint32(l0)+4)
ar= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(ap+aq&(ar+F)<<2))
as= *_i32(a,uint32(c))
at= *_i32(a,uint32(as)+12)
G= *_i32(a,uint32(c)+4)
au= *_i32(a,uint32(G)+12)
*_i32(a,uint32(l0)+20)=E-(at+au)-32
if l2==0{goto c
}
av= *_i32(a,uint32(c)+44)
H=l2+av&127<<2
q= *_i32(a,uint32(H))
if q==0{goto c
}
if c!=q{goto f
}
I=H
g:aw= *_i32(a,uint32(c)+36)
*_i32(a,uint32(I))=aw
*_i32(a,uint32(c)+36)=0
c:Fn25577(m,G)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(c))
Fn25577(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn25566(m,f,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
t= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(l0)+20)
if uint32(J+k)<=uint32(t){l=t
goto b
}
K= *_i32(a,uint32(l0)+12)
if K!=0{D=K
E=J
goto e
}
l=t
b:if uint32(k)<=uint32(l){goto h
}
i:return 0
f:r=q
j:s= *_i32(a,uint32(r)+36)
if s==0{goto c
}
if c!=s{r=s
goto j
}
I=r+36
goto g
a:return 0
h:b=Fn25565(m,f,48)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if b==0{goto k
}
aY= *_i64(a,uint32(l1))
aZ= *_i64(a,uint32(l1)+8)
L= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(L)+12)
N= *_i32(a,uint32(l1)+4)
aD= *_i32(a,uint32(N)+12)
*_i32(a,uint32(b)+28)=aD
*_i32(a,uint32(b)+24)=aC
aE= *_i32(a,uint32(L)+8)
aF= *_i32(a,uint32(N)+8)
*_i32(a,uint32(b)+20)=aF
*_i32(a,uint32(b)+16)=aE
aG=int32(*_u8(a,uint32(l1)+12))
*_i64(a,uint32(b)+8)=aZ
*_i64(a,uint32(b))=aY
ak=0
*_i64(a,uint32(b)+33)=ak
*_u8(a,uint32(b)+32)=uint8(aG)
*_i64(a,uint32(b)+40)=ak
O= *_i32(a,uint32(b))
P= *_i32(a,uint32(O)+16)
if P!= -1{goto l
}
m:Q= *_i32(a,uint32(b)+4)
R= *_i32(a,uint32(Q)+16)
if R!= -1{goto n
}
o:aH= *_i32(a,uint32(l0)+12)
S=1
u=aH+S
T= *_i32(a,uint32(l0)+4)
if uint32(T+S)<uint32(u){goto p
}
aV= *_i32(a,uint32(l0)+8)
ac=aV-1
aW= *_i32(a,uint32(l0))
ad=ac
ae=ac&T
af=u
ag=aW
q: *_i32(a,uint32(l0)+8)=ad
*_i32(a,uint32(l0)+12)=af
*_i32(a,uint32(b)+44)=l3
ah= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=ah
*_i32(a,uint32(ag+ae<<2))=b
*_i32(a,uint32(l0)+28)=ah+1
if l2!=0{goto r
}
s:aX= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aX+k
goto i
k:return-901
l: *_i32(a,uint32(O)+16)=P+1
goto m
n: *_i32(a,uint32(Q)+16)=R+1
goto o
p:g=1
t:if uint32(g)<uint32(u){g=g<<1
goto t
}
h=Fn25565(m,f,g<<2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if h!=0{goto u
}
aQ= *_i32(a,uint32(b)+4)
Fn25577(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b))
Fn25577(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn25566(m,f,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
return-901
u:d= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+12)
if n==0{goto d
}
U=n&3
i= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(l0)+8)
if 4<=uint32(n){goto v
}
x=A
w:y=h+x<<2
z=x+V
X=U
x:aN= *_i32(a,uint32(d+z&i<<2))
*_i32(a,uint32(y))=aN
Y=1
Z=X-Y
if Z!=0{y=y+4
z=z+Y
X=Z
goto x
}
d:Fn25566(m,f,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aa=1
ab=g-aa
*_i32(a,uint32(l0)+4)=ab
*_i32(a,uint32(l0))=h
aP= *_i32(a,uint32(l0)+12)
ad= -1
ae=ab
af=aP+aa
ag=h
goto q
v:e=h
v=A
y:o=v+V
j=2
aJ= *_i32(a,uint32(d+o&i<<(uint(j)%32)))
*_i32(a,uint32(e))=aJ
W=4
aK= *_i32(a,uint32(d+(o+1)&i<<(uint(j)%32)))
*_i32(a,uint32(e+W))=aK
aL= *_i32(a,uint32(d+(o+j)&i<<(uint(j)%32)))
*_i32(a,uint32(e+8))=aL
aM= *_i32(a,uint32(d+(o+3)&i<<(uint(j)%32)))
*_i32(a,uint32(e+12))=aM
w=v+W
if n&-4!=w{e=e+16
v=w
goto y
}
if U==0{goto d
}
x=w
goto w
r:ai=l2+l3&127<<2
aj= *_i32(a,uint32(ai))
if aj!=0{goto z
}
A: *_i32(a,uint32(ai))=b
goto s
z: *_i32(a,uint32(b)+36)=aj
goto A
}
func Fn25742(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,ad,ae,k,v,w,af,ag,ah,G,H,x,y,z,d int32
var c,q,h,g,r,ai,aH,aj,aI,ak,aJ,A,i,aK,al,I int32
var J,am,aL,K,l,an,ao,aM,ap,aN,B,L,N,aq,ar,as int32
var aO,at,aP,n,C,j,aQ,au,D,O,P,s,o,aR,E,av int32
var Q,p,aS,aw,ax,R,S,T,U,V,W,X,t,aT,ay,F int32
var az,aU,Y,Z,aA,aV,aa,ab,ac,aB,aW,aX,aC,aD,aE,aF int32
var aG,f,aY,e int32
u=0
b=l1+l2
ad=int32(*_u8(a,uint32(l0)))
if ad==u{f=l1
goto b
}
if l2<2{f=l1
goto b
}
ae=1
k=b-ae
v=l0
w=l1
af=ae
ag=ad
ah=u
G=u
H=u
p:switch ag&255-33{case 0:goto q
default:case 6:goto r
}
x=G
y=H
z=2
d:d=v
c=w
q=z
h=ah
g=x
r=y
c:switch q{case 0:goto s
case 1:goto t
case 2:goto u
default:}
Q=0
p=r+1
if uint32(b)<=uint32(p){e=Q
goto a
}
aS=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(r))=uint8(aS)
aw=int32(*_u8(a,uint32(g)+1))
if aw==0{goto h
}
if uint32(k)<=uint32(p){goto h
}
ax=g+1
R=2
switch aw-33{case 0:S=ax
T=p
U=R
goto e
default:V=ax
W=p
X=R
case 6:goto v
}
i:d=V
c=W
q=2
h=X
goto c
a:return e
b:if uint32(b)<=uint32(f+1){goto w
}
aY=0
*_u8(a,uint32(f))=uint8(aY)
e=f-l1
goto a
x:x=v
y=w
z=1
goto d
q:x=G
y=H
z=0
goto d
r:if af&1!=0{goto x
}
x=v
y=w
z=3
goto d
j:d=aC
c=aD
q=3
h=aE
g=aG
r=aF
goto c
k:aB=ac+3
if uint32(b)<=uint32(aB){e=C
goto a
}
aW=39
*_u8(a,uint32(ab))=uint8(aW)
aX=34
*_u8(a,uint32(ac)+2)=uint8(aX)
aC=aa
aD=ab
aE=D
aF=aB
aG=aa
goto j
y:aa=E
ab=o
ac=o-1
goto k
f:aA=Z+2
if uint32(b)<=uint32(aA){e=C
goto a
}
aV=39
*_u8(a,uint32(Y))=uint8(aV)
f=aA
goto b
l:Y=s+1
Z=s
goto f
g:az=F+1
if uint32(b)<=uint32(az){e=Q
goto a
}
aU=34
*_u8(a,uint32(F))=uint8(aU)
f=az
goto b
h:F=p
goto g
v:t=r+2
if uint32(b)<=uint32(t){e=Q
goto a
}
aT=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(p))=uint8(aT)
ay=int32(*_u8(a,uint32(g)+2))
if ay==0{F=t
goto g
}
if uint32(t)<uint32(k){v=g+2
w=t
af=0
ag=ay
ah=R
G=g
H=r
goto p
}
F=t
goto g
e:d=S
c=T
q=0
h=U
goto c
u:if h!=0{goto z
}
at=c+1
if uint32(b)<=uint32(at){goto A
}
aP=39
*_u8(a,uint32(c))=uint8(aP)
n=at
B:C=0
j=n+1
if uint32(b)<=uint32(j){e=C
goto a
}
aQ=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(n))=uint8(aQ)
au=int32(*_u8(a,uint32(d)+1))
if au==0{Y=j
Z=n
goto f
}
if uint32(k)<=uint32(j){Y=j
Z=n
goto f
}
D=1
O=d+D
switch au-33{case 0:S=O
T=j
U=D
goto e
default:case 6:aa=O
ab=j
ac=n
goto k
}
P=O
s=j
C:o=s+1
if uint32(b)<=uint32(o){e=C
goto a
}
aR=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(s))=uint8(aR)
E=P+1
av=int32(*_u8(a,uint32(E)))
if av==0{goto l
}
if uint32(k)<=uint32(o){goto l
}
switch av-33{case 0:S=E
T=o
U=D
goto e
default:P=E
s=o
goto C
case 6:goto y
}
D:V=B
W=N
X=J
goto i
m:f=l+2
goto b
n:d=aq
c=ar
q=1
h=J
goto c
E:K=I
l=i
F:an=0
ao=l+1
if uint32(b)<=uint32(ao){e=an
goto a
}
aM=92
*_u8(a,uint32(l))=uint8(aM)
ap=l+2
if uint32(b)<=uint32(ap){e=an
goto a
}
aN=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(ao))=uint8(aN)
B=K+1
L=int32(*_u8(a,uint32(B)))
if L==0{goto m
}
if uint32(k)<=uint32(ap){goto m
}
N=l+2
if L==33{K=B
l=N
goto F
}
if L!=39{goto D
}
aq=B
ar=N
goto n
t:am=c+1
if uint32(b)<=uint32(am){goto G
}
aL=34
*_u8(a,uint32(c))=uint8(aL)
aC=d
aD=c
aE=h
aF=am
aG=d
goto j
s:switch h-1{case 0:goto H
case 1:goto I
default:}
ak=c+1
if uint32(b)<=uint32(ak){goto J
}
aJ=92
*_u8(a,uint32(c))=uint8(aJ)
A=ak
o:i=A+1
if uint32(b)<=uint32(i){goto K
}
aK=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(A))=uint8(aK)
al=int32(*_u8(a,uint32(d)+1))
if al==0{goto L
}
if uint32(k)<=uint32(i){goto M
}
I=d+1
J=0
switch al-33{case 0:goto E
default:V=I
W=i
X=J
goto i
case 6:aq=I
ar=i
goto n
}
I:aj=c+2
if uint32(b)<=uint32(aj){goto N
}
aI=23586
*_u16(a,uint32(c))=uint16(aI)
A=aj
goto o
H:ai=c+2
if!(uint32(b)<=uint32(ai)){aH=23591
*_u16(a,uint32(c))=uint16(aH)
A=ai
goto o
}
return 0
N:return 0
J:return 0
K:return 0
L:f=i
goto b
M:f=i
goto b
G:return 0
z:as=c+2
if!(uint32(b)<=uint32(as)){aO=10018
*_u16(a,uint32(c))=uint16(aO)
n=as
goto B
}
return 0
A:return 0
w:return 0
}
func Fn25755(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ad,ae,af,b,c,x,e,y,o,ag,ah,f,z,A,p,B int32
var g,C,D,ai,E,F,q,G,H,r,I,h,aj,J,K,L int32
var s,ak,N,al,am,an,ao,t,ap,aq,ar,u,as,O,at,P int32
var Q,au,k,av,R,aw,S,i,ax,T,ay,U,az,aA,V,aB int32
var aC,aD,aE,aF,aG,aH,n,aI,aJ,aK,aL,aM,aN,aO,aP,aQ int32
var j,aR,v,W,X,aS,aT,Y,aU,aV,Z,w,aa,ab,aW,aX int32
var ac,aY,aZ,a0,d int32
var l int64
ad=m.G0
ae=m.G4
if ad-ae<65536{goto e
}
af=m.G0
b=af-48
m.G0=b
c= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(c))
e= *_i32(a,uint32(x)+76)
*_i32(a,uint32(b)+44)=0
y= *_i32(a,uint32(l0)+uint32(_consts[114]))
o=y+13
ag= *_i32(a,uint32(c)+124)
switch ag{case 0:goto f
default:case 2:goto c
}
g:aH= *_i32(a,uint32(c)+132)
n=Fn25753(m,c,24646224,aH,b+40,b+44,9)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
switch n+38{case 0:goto h
case 1:d=n
goto a
default:}
if n!=0{goto i
}
j= *_i32(a,uint32(b)+40)
aR=int32(*_u8(a,uint32(j)))
if aR==101{goto j
}
Z=0
*_i32(a,uint32(c)+124)=Z
w= *_i32(a,uint32(j+5))
aa=8
ab=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(aa)%32))^base.I32_rotr(w,aa)
if ab==0{goto k
}
*_i32(a,uint32(l0)+uint32(_consts[118]))=j
*_i32(a,uint32(l0)+uint32(_consts[115]))=ab
ac=9
*_i32(a,uint32(l0)+uint32(_consts[117]))=j+ac
aY= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l0)+uint32(_consts[116]))=aY-ac
aZ=Fn25755(m,l0,l1,l2,l3,l4,l5)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
d=aZ
a:m.G0=b+48
return d
e:base.Wasm_trap_unreachable()
for{}
c:aA= *_i32(a,uint32(c)+128)
V=Fn25601(m,x,aA,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if V== -37{d= -37
goto a
}
aC= *_i32(a,uint32(c)+128)
aD= *_i32(a,uint32(e)+12)
m.T0[aD].(func(*base.Module,int32,int32))(m,aC,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
*_i32(a,uint32(c)+128)=0
if o!=V{goto l
}
*_i32(a,uint32(c)+124)=3
goto g
f: *_i32(a,uint32(c)+40)=0
ah= *_i32(a,uint32(l0)+uint32(_consts[115]))
if ah!=0{goto m
}
ao= *_i32(a,uint32(e)+4)
t=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,o,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(c)+128)=t
*_i32(a,uint32(b))=t
if t==0{goto n
}
u=y+9
as= *_i32(a,uint32(b))
O=8
*_i32(a,uint32(as))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(u,O)
at= *_i32(a,uint32(b))
*_i32(a,uint32(b))=at+4
P= *_i32(a,uint32(b))
Q=1
*_i32(a,uint32(b))=P+Q
au=12
*_u8(a,uint32(P))=uint8(au)
k= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+132)=k
*_i32(a,uint32(c)+4)=k+Q
av= *_i32(a,uint32(b))
R=8
*_i32(a,uint32(av))=int32(uint32((k^base.I32_rotr(k,int32(16)))&-16711936)>>(uint(R)%32))^base.I32_rotr(k,R)
aw= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aw+4
S=16
i= *_i32(a,uint32(l0)+uint32(_consts[114]))
ax= *_i32(a,uint32(b))
T=8
*_i32(a,uint32(ax))=int32(uint32((i^base.I32_rotr(i,S))&-16711936)>>(uint(T)%32))^base.I32_rotr(i,T)
ay= *_i32(a,uint32(b))
U=ay+4
*_i32(a,uint32(b))=U
if i!=0{goto o
}
p: *_i32(a,uint32(c)+124)=2
goto c
m:f= -38
z= *_i32(a,uint32(l0)+uint32(_consts[116]))
if uint32(z)<4{d=f
goto a
}
A= *_i32(a,uint32(l0)+uint32(_consts[117]))
p= *_i32(a,uint32(A))
B=8
g=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(p,B)
if uint32(l2)<=uint32(g){d=f
goto a
}
C=z-4
if uint32(C)<uint32(g){d=f
goto a
}
D=A+4
if g!=0{goto q
}
r:ai=0
*_u8(a,uint32(l1+g))=uint8(ai)
E=C-g
if uint32(E)<4{d=f
goto a
}
F=4
q=E-F
G=g+D
H=G+F
r= *_i32(a,uint32(G))
I=8
h=int32(uint32((r^base.I32_rotr(r,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(r,I)
if l3==0{goto d
}
if uint32(l4)<2{goto d
}
if uint32(l4)<=uint32(h){d=f
goto a
}
if uint32(q)<uint32(h){d=f
goto a
}
if h!=0{goto s
}
t:aj=0
*_u8(a,uint32(l3+h))=uint8(aj)
d:if uint32(q)<uint32(h){d=f
goto a
}
J=q-h
K=h+H
if l5==0{goto u
}
l=0
*_i64(a,uint32(l5)+32)=l
*_i64(a,uint32(l5)+24)=l
*_i64(a,uint32(l5)+16)=l
*_i64(a,uint32(l5)+8)=l
*_i64(a,uint32(l5))=l
L=l5
v:s=Fn25756(m,L,K,J)
a=m.M
if s<0{d=f
goto a
}
*_i32(a,uint32(l0)+uint32(_consts[116]))=J-s
*_i32(a,uint32(l0)+uint32(_consts[117]))=K+s
ak= *_i32(a,uint32(l0)+uint32(_consts[115]))
N=ak-1
*_i32(a,uint32(l0)+uint32(_consts[115]))=N
if N==0{goto w
}
x:d=g
goto a
q:base.MemoryCopy(m,l1,D,g)
goto r
s:base.MemoryCopy(m,l3,H,h)
goto t
u:L=b
goto v
w:al= *_i32(a,uint32(l0)+uint32(_consts[118]))
am= *_i32(a,uint32(e)+12)
m.T0[am].(func(*base.Module,int32,int32))(m,al,e)
a=m.M
an=m.ExcPending
if an==0{goto x
}
b:return 0
n:aq=Fn25714(m,e,-6,8514296)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
d=aq
goto a
o:if i!=0{goto y
}
z:az= *_i32(a,uint32(b))
*_i32(a,uint32(b))=az+i
goto p
y:base.MemoryCopy(m,U,l0+S,i)
goto z
l: *_i32(a,uint32(c)+124)=0
aF=Fn25714(m,e,-7,9064433)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
d=aF
goto a
h:aJ= *_i32(a,uint32(b)+44)
if aJ!=0{goto A
}
B:aN=Fn25714(m,e,-31,8469378)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
d=aN
goto a
A:aK= *_i32(a,uint32(b)+40)
aL= *_i32(a,uint32(e)+12)
m.T0[aL].(func(*base.Module,int32,int32))(m,aK,e)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto B
i: *_i32(a,uint32(c)+124)=0
aP=Fn25714(m,e,n,8964841)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
d=aP
goto a
j:v= *_i32(a,uint32(j+5))
W=8
X=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(W)%32))^base.I32_rotr(v,W)
aS= *_i32(a,uint32(e)+12)
m.T0[aS].(func(*base.Module,int32,int32))(m,j,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if X==1{goto C
}
*_i32(a,uint32(c)+124)=0
*_i32(a,uint32(c)+40)=X
aU=Fn25714(m,e,-31,8650140)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
d=aU
goto a
C:Y=0
*_i32(a,uint32(c)+124)=Y
d=Y
goto a
k:aW= *_i32(a,uint32(e)+12)
m.T0[aW].(func(*base.Module,int32,int32))(m,j,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
d=Z
goto a
}
func Fn30638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ap,l,aq,ar,as,at,D,d,f,au,b,n,g,h,av,E int32
var aw,o,ax,F,ay,q,G,az,H,aA,r,I,aB,aC,s,J int32
var K,aD,aE,t,aF,aG,u,L,aH,aI,v,N,O,P,i,Q int32
var R,S,T,U,V,W,X,c,w,aJ,j,x,Y,y,Z,aa int32
var z,ab,ac,e,p,A,ad,B,ae,aK,C,af,ag,k,aL,aM int32
var ah,ai,aj,ak,aN,aO,al,am,aP,aQ,aR,an,ao int32
ap=m.G0
l=ap-208
m.G0=l
aq= *_i32(a,uint32(l0)+324)
ar= *_i32(a,uint32(l0)+420)
as= *_i32(a,uint32(ar)+124)
if as==8{at= *_i32(a,uint32(l0)+212)
if at==12{D=16
}else{D=1
}
d=D
}else{d=1
}
f=aq+4096
au= *_i32(a,uint32(l1)+80)
b=l2
n=0
for{g=n+l
h=n+au
av= *_i32(a,uint32(h+128))
E= -64
aw=int32(*_i16(a,uint32(b-E)))
o=av*(d*aw)
ax= *_i32(a,uint32(h+192))
F=96
ay=int32(*_i16(a,uint32(b+F)))
q=ax*(d*ay)
G=(o-q)*7223
az= *_i32(a,uint32(h-E))
H=32
aA=int32(*_i16(a,uint32(b+H)))
r=az*(d*aA)
I=q+r
aB= *_i32(a,uint32(h))
aC=int32(*_i16(a,uint32(b)))
s=aB*(d<<13*aC)|2048
J=I*10438+s
K=G+q*-637+J
aD= *_i32(a,uint32(h+160))
aE=int32(*_i16(a,uint32(b+80)))
t=aD*(d*aE)
aF= *_i32(a,uint32(h+H))
aG=int32(*_i16(a,uint32(b+16)))
u=aF*(d*aG)
L=(t+u)*5027
aH= *_i32(a,uint32(h+F))
aI=int32(*_i16(a,uint32(b+48)))
v=aH*(d*aI)
N=(v+u)*7663
O=(u-v)*1395
P=L+(N-O)
i=12
*_i32(a,uint32(g+168))=(K-P)>>(uint(i)%32)
*_i32(a,uint32(g))=(K+P)>>(uint(i)%32)
Q=(r-o)*2578
R=Q+(o*-15083+s)+G
S=(v+t)* -11295
T=S+(O+N)
*_i32(a,uint32(g+140))=(R-T)>>(uint(i)%32)
U=28
*_i32(a,uint32(g+U))=(T+R)>>(uint(i)%32)
V=Q+r*-20239+J
W=L+t*15326+S
*_i32(a,uint32(g+112))=(V-W)>>(uint(i)%32)
*_i32(a,uint32(g+56))=(W+V)>>(uint(i)%32)
*_i32(a,uint32(g+84))=((o-I)*11585+s)>>(uint(i)%32)
X=n+4
if X!=U{b=b+2
n=X
continue
}
break
break
}
c=l
w=0
for{aJ= *_i32(a,uint32(l3+w))
j=aJ+l4<<1
x= *_i32(a,uint32(c+12))
Y=4
y= *_i32(a,uint32(c+Y))
Z=(x+y)*7663
aa=(y-x)*1395
z= *_i32(a,uint32(c+20))
ab=(z+y)*5027
ac=Z-aa+ab
e=16
p= *_i32(a,uint32(c+e))
A= *_i32(a,uint32(c+24))
ad=(p-A)*7223
B= *_i32(a,uint32(c+8))
ae=A+B
aK= *_i32(a,uint32(c))
C=aK<<13+65536
af=ae*10438+C
ag=ad+A*-637+af
k=32766
aL=int32(*_u16(a,uint32(f+int32(uint32(ac+ag)>>(uint(e)%32))&k)))
*_u16(a,uint32(j))=uint16(aL)
aM=int32(*_u16(a,uint32(f+int32(uint32(ag-ac)>>(uint(e)%32))&k)))
*_u16(a,uint32(j)+12)=uint16(aM)
ah=(x+z)* -11295
ai=ah+(aa+Z)
aj=(B-p)*2578
ak=aj+(p*-15083+C)+ad
aN=int32(*_u16(a,uint32(f+int32(uint32(ai+ak)>>(uint(e)%32))&k)))
*_u16(a,uint32(j)+2)=uint16(aN)
aO=int32(*_u16(a,uint32(f+int32(uint32(ak-ai)>>(uint(e)%32))&k)))
*_u16(a,uint32(j)+10)=uint16(aO)
al=ab+z*15326+ah
am=aj+B*-20239+af
aP=int32(*_u16(a,uint32(f+int32(uint32(al+am)>>(uint(e)%32))&k)))
*_u16(a,uint32(j)+4)=uint16(aP)
aQ=int32(*_u16(a,uint32(f+int32(uint32(am-al)>>(uint(e)%32))&k)))
*_u16(a,uint32(j)+8)=uint16(aQ)
aR=int32(*_u16(a,uint32(f+int32(uint32((p-ae)*11585+C)>>(uint(e)%32))&k)))
*_u16(a,uint32(j)+6)=uint16(aR)
an=28
ao=w+Y
if ao!=an{c=c+an
w=ao
continue
}
break
break
}
m.G0=l+208
return
}
func Fn30998(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,aA,c,d,aB,e,p,w,Q,x,h,y,R,aC,S,aD int32
var q,T,aE,U,aF,aG,z,V,aH,aI,aJ,A,B,W,C,X int32
var aK,Y,Z,aL,aM,aN,aO,D,E,aa,f,aP,ab,ac,ad,j int32
var k,ae,af,g,aQ,ag,ah,aR,aS,aT,aU,aV,aW,l,ai,b int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int32
var bJ,bK,n,F,G,o,aj,bL,H,r,ak,al,bM,am,an,ao int32
var ap,I,bN,J,s,t,bO,K,L,aq,N,ar,as,bP,at,bQ int32
var bR,bS,bT,O,u,au,bU,P int32
var av,v,aw,ax,ay,az,bV int64
_=bO
i=0
aA=m.G0
c=aA-80
m.G0=c
d= *_i32(a,uint32(l0)+532)
if d==i{goto g
}
aB= *_i32(a,uint32(l0)+100)
e= *_i32(a,uint32(d)+4)
if e==0{goto c
}
if e!=1{goto h
}
B=i
i:W=B*12
C=W+(c+32)
X=2
aK= *_i32(a,uint32(d+8+B<<(uint(X)%32)))
*_i32(a,uint32(C))=aK
Y=d+88+W
Z= *_i32(a,uint32(Y)+4)
aL= *_i32(a,uint32(Z))
*_i32(a,uint32(C)+4)=aL
aM=int32(*_u8(a,uint32(Y)))
aN= *_i32(a,uint32(Z+aM<<(uint(X)%32)-4))
*_i32(a,uint32(C)+8)=aN
c:aO= *_i32(a,uint32(d))
*_i32(a,uint32(c)+20)=0
D=e<<1
E=(D+2)& -4
aa=20
f=Fn30775(m,aB,E+e*24+aa,c+aa)
a=m.M
aP=m.ExcPending
if aP!=0{goto j
}
ab= *_i32(a,uint32(c)+20)
if ab!=0{P=ab
goto d
}
*_i32(a,uint32(f)+8)=0
*_i32(a,uint32(f)+4)=aO
*_i32(a,uint32(f))=e
ac=f+20
if D!=0{goto k
}
l: *_i32(a,uint32(f)+16)=0
ad=ac+E
*_i32(a,uint32(f)+12)=ad
if e!=0{goto m
}
n: *_i32(a,uint32(l1))=f
bU= *_i32(a,uint32(c)+20)
P=bU
d:m.G0=c+80
return P
g:P=6
goto d
h:p=i
w=i
Q=i
o:x=24
h=c+x+p
y=8
R=w+d
aC= *_i32(a,uint32(R+y))
*_i32(a,uint32(h+y))=aC
S=12
aD= *_i32(a,uint32(R+S))
*_i32(a,uint32(h+20))=aD
q=p+d
T= *_i32(a,uint32(q+92))
aE= *_i32(a,uint32(T))
*_i32(a,uint32(h+S))=aE
U= *_i32(a,uint32(q+104))
aF= *_i32(a,uint32(U))
*_i32(a,uint32(h+x))=aF
aG=int32(*_u8(a,uint32(q+88)))
z=2
V=4
aH= *_i32(a,uint32(T+aG<<(uint(z)%32)-V))
*_i32(a,uint32(h+16))=aH
aI=int32(*_u8(a,uint32(q+100)))
aJ= *_i32(a,uint32(U+aI<<(uint(z)%32)-V))
*_i32(a,uint32(h+28))=aJ
A=Q+z
if e&-2!=A{p=p+x
w=w+y
Q=A
goto o
}
if e&1==0{goto c
}
B=A
goto i
j:return 0
k:base.MemoryFill(m,ac,int32(0),D)
goto l
m:j=E+f
k=c+40
ae=e
p:af=j+36
*_i64(a,uint32(af))= -1
g= *_i32(a,uint32(k-8))
*_i32(a,uint32(j+20))=g
aQ= *_i32(a,uint32(k))
ag=16
*_i32(a,uint32(j+32))=aQ<<(uint(ag)%32)
ah=j+24
aR= *_i32(a,uint32(k-4))
*_i32(a,uint32(ah))=aR<<(uint(ag)%32)
if g==0{goto e
}
aS=Fn37990(m,g,8504559)
a=m.M
if aS==0{l=2003265652
goto a
}
aT=Fn37990(m,g,8826982)
a=m.M
if aT==0{l=2003072104
goto a
}
aU=Fn37990(m,g,8873051)
a=m.M
if aU==0{l=1869640570
goto a
}
aV=Fn37990(m,g,8495085)
a=m.M
if aV==0{l=1936486004
goto a
}
aW=Fn37990(m,g,9114464)
a=m.M
if aW!=0{goto e
}
l=1769234796
a: *_i32(a,uint32(af))=l
e:ai=ae-1
if ai!=0{j=ah
k=k+12
ae=ai
goto p
}
b= *_i32(a,uint32(d)+140)
aX= *_i32(a,uint32(d)+4)
switch aX-1{case 0:goto q
case 1:goto r
case 2:goto s
default:}
bf= *_i32(a,uint32(b)+4)
bg= *_i32(a,uint32(b)+12)
bh= *_i32(a,uint32(b)+20)
bi= *_i32(a,uint32(b)+28)
bj= *_i32(a,uint32(b)+36)
bk= *_i32(a,uint32(b)+44)
bl= *_i32(a,uint32(b)+52)
bm= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c))=bf+(bg+(bh+(bi+(bj+(bk+(bl+bm))))))
bn= *_i32(a,uint32(b)+8)
bo= *_i32(a,uint32(b)+12)
bp= *_i32(a,uint32(b)+24)
bq= *_i32(a,uint32(b)+28)
br= *_i32(a,uint32(b)+40)
bs= *_i32(a,uint32(b)+44)
bt= *_i32(a,uint32(b)+56)
bu= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+4)=bn+(bo+(bp+(bq+(br+(bs+(bt+bu))))))
bv= *_i32(a,uint32(b)+16)
bw= *_i32(a,uint32(b)+20)
bx= *_i32(a,uint32(b)+24)
by= *_i32(a,uint32(b)+28)
bz= *_i32(a,uint32(b)+48)
bA= *_i32(a,uint32(b)+52)
bB= *_i32(a,uint32(b)+56)
bC= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+8)=bv+(bw+(bx+(by+(bz+(bA+(bB+bC))))))
bD= *_i32(a,uint32(b)+32)
bE= *_i32(a,uint32(b)+36)
bF= *_i32(a,uint32(b)+40)
bG= *_i32(a,uint32(b)+44)
bH= *_i32(a,uint32(b)+48)
bI= *_i32(a,uint32(b)+52)
bJ= *_i32(a,uint32(b)+56)
bK= *_i32(a,uint32(b)+60)
*_i32(a,uint32(c)+12)=bD+(bE+(bF+(bG+(bH+(bI+(bJ+bK))))))
b:n=0
F=ad
t:G= *_i32(a,uint32(c+n<<2))
o=d+88+n*12
aj= *_i32(a,uint32(o)+8)
bL= *_i32(a,uint32(aj))
if bL<G{goto u
}
bS= *_i32(a,uint32(o)+4)
bT= *_i32(a,uint32(bS))
O=bT
u=F
f: *_i32(a,uint32(u+n*24)+8)=O<<16
au=n+1
if au!=e{n=au
F=u
goto t
}
goto n
s:a3= *_i32(a,uint32(b)+4)
a4= *_i32(a,uint32(b)+12)
a5= *_i32(a,uint32(b)+20)
a6= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c))=a3+(a4+(a5+a6))
a7= *_i32(a,uint32(b)+8)
a8= *_i32(a,uint32(b)+12)
a9= *_i32(a,uint32(b)+24)
ba= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+4)=a7+(a8+(a9+ba))
bb= *_i32(a,uint32(b)+16)
bc= *_i32(a,uint32(b)+20)
bd= *_i32(a,uint32(b)+24)
be= *_i32(a,uint32(b)+28)
*_i32(a,uint32(c)+8)=bb+(bc+(bd+be))
goto b
r:aZ= *_i32(a,uint32(b)+4)
a0= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=aZ+a0
a1= *_i32(a,uint32(b)+8)
a2= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+4)=a1+a2
goto b
q:aY= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c))=aY
goto b
u:H=int32(*_u8(a,uint32(o)))
if 2<=uint32(H){goto v
}
w:bQ= *_i32(a,uint32(o)+4)
bR= *_i32(a,uint32(bQ+H<<2-4))
O=bR
u=F
goto f
v:r=4
x:ak=r+aj
al= *_i32(a,uint32(ak))
if G<=al{goto y
}
at=r+4
if H<<2!=at{r=at
goto x
}
goto w
y:bM= *_i32(a,uint32(o)+4)
am=bM+r
an=4
ao= *_i32(a,uint32(am-an))
ap= *_i32(a,uint32(ak-an))
I=G-ap
bN= *_i32(a,uint32(am))
J=bN-ao
s=al-ap
t=0
av=base.I64_extend_i32_s(s)
bO=base.B2i32(s<t)
if s<t{goto z
}
v=av
A:if v==0{goto B
}
aw=base.I64_extend_i32_s(J)
if J<0{goto C
}
ax=aw
D:ay=base.I64_extend_i32_s(I)
if I<0{goto E
}
az=ay
F:bV=base.I64_div_u_s(ax*az+int64(uint64(v)>>1),v)
K=base.I32_wrap_i64(bV)
G:L=0
aq=I>>31|1
if J<L{goto H
}
N=aq
I:if s<t{goto J
}
ar=N
K:if ar<0{goto L
}
as=K
M:bP= *_i32(a,uint32(f)+12)
O=as+ao
u=bP
goto f
z:v=0-av
goto A
B:K=2147483647
goto G
C:ax=0-aw
goto D
E:az=0-ay
goto F
H:N=L-aq
goto I
J:ar=L-N
goto K
L:as=t-K
goto M
}
func Fn32602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aD,b,e,cs,f,aE,aF,aG,U,ct,o,p,cu,cv,aH,cw int32
var aI,V,W,cx,aJ,aK,q,cy,aL,X,Y,cz,aM,aN,Z,C int32
var r,cA,aa,ab,aO,cB,cC,cD,aP,s,cE,ac,t,cF,cG,cH int32
var j,g,c,k,H,u,ad,aQ,ae,af,aR,cI,ag,aS,aT,aU int32
var aV,aW,aX,h,i,aY,cJ,aZ,cK,a0,cL,a1,cM,a2,cN,a3 int32
var cO,a4,cP,a5,cQ,I,a6,cR,cS,cT,cU,a7,J,K,a8,a9 int32
var ba,ah,bb,cV,ai,bc,cW,cX,v,bd,be,cY,bf,bg,cZ,bh int32
var bi,c0,bj,bk,c1,bl,L,bm,bn,bo,bp,bq,br,aj,bs,c2 int32
var bt,ak,bu,bv,bw,bx,D,al,by,E,F,am,bz,bA,bB,w int32
var bC,bD,bE,an,bF,ao,ap,c3,bG,bH,bI,bJ,bK,bL,N,l int32
var n,bM,c4,bN,c5,bO,c6,bP,c7,bQ,c8,bR,c9,bS,da,O int32
var db,bT,bU,dc,aq,dd,bV,ar,de,P,bW,bX,bY,df,bZ,dg int32
var dh,as,at,au,b0,b1,av,di,aw,b2,b3,dj,dk,dl,dm,b4 int32
var dn,b5,x,y,b6,do,G,b7,b8,Q,dp,dq,dr,ax,b9,d int32
var ds,z,dt,ca,cb,cc,A,R,S,du,cd,ce,cf,cg,dv,ch int32
var ay,ci,dw,dx,az,T,cj,ck,cl,aA,dy,cm,cn,co,dz,dA int32
var B,dB,aB,dC,cp,cq,dD,dE,dF,dG,dH,aC,cr,dI,dJ,dK int32
var dL int32
aD=0
*_i32(a,uint32(l0)+8)=aD
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
if l2==aD{goto d
}
b= *_i32(a,uint32(l2))
e=l2+60
cs=m.G0
f=cs-16
m.G0=f
aE=0
*_i32(a,uint32(f)+12)=aE
*_i32(a,uint32(f)+8)=aE
aF=int32(*_u8(a,uint32(b)+8))
if aF&48!=0{goto q
}
*_u8(a,uint32(b)+8)=uint8(aF)
cH= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=cH
j=b+9
g= *_i32(a,uint32(b))
c=f+8
k=f+12
H= *_i32(a,uint32(e))
u=g-H
if u<=0{goto r
}
cT= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=cT+u
cU= *_i32(a,uint32(k))
*_i32(a,uint32(k))=cU|2048
a7=1
J= *_i32(a,uint32(c))
if J<=a7{goto s
}
*_i32(a,uint32(c))=1
if H<0{goto e
}
K=a7
t:if u==1{D=j
al=K
by=0
goto u
}
a8=g+(H^ -1)
a9=3
ba=a8&a9
if uint32(a9)<=uint32(u-2){goto v
}
bp=j
bq=K
w:br=ba
aj=bp
bs=bq
x:c2=int32(*_u8(a,uint32(aj)))
if c2!=0{goto y
}
ak=bs
z:bu=1
bv=br-bu
if bv!=0{br=bv
aj=aj+bu
bs=ak
goto x
}
bw=ak
A:bx=u-1
D=j+bx
al=bw
by=bx
u:E=int32(*_u8(a,uint32(D)))
F=u-by
am=F-1
if am==0{goto B
}
bU=am<<2
dc= *_i32(a,uint32(bU)+uint32(_consts[119]))
aq=int32(uint32(dc*int32(uint32(E)>>(uint(am)%32)))>>17)
dd= *_i32(a,uint32(bU)+uint32(_consts[120]))
if aq*dd!=E{goto C
}
bV=al
D:ar=int32(uint32(aq*6554)>>16)
de=int32(*_u8(a,uint32(ar*-10+aq)+uint32(_consts[121])))
*_i32(a,uint32(c))=bV+de
P= *_i32(a,uint32(e))
if P<=0{goto j
}
*_u8(a,uint32(b)+9)=uint8(ar)
*_i32(a,uint32(b))=P
bW=1-F
if P-bW<=0{goto b
}
bX=1
bY=2
df= *_i32(a,uint32(bW<<(uint(bY)%32))+uint32(_consts[120]))
bZ=F<<(uint(bY)%32)
dg= *_i32(a,uint32(bZ)+uint32(_consts[120]))
dh= *_i32(a,uint32(bZ)+uint32(_consts[119]))
as=D+bX
at=b+9
au=P-bX
b0=ar
E:b1=int32(*_u8(a,uint32(as)))
av=int32(uint32(int32(uint32(b1)>>(uint(F)%32))*dh)>>17)
di=(b1-av*dg)*df+b0
*_u8(a,uint32(at))=uint8(di)
if au<=0{goto b
}
aw=1
b2=at+aw
*_u8(a,uint32(b2))=uint8(av)
b3=au-aw
if 0<F+b3{as=as+aw
at=b2
au=b3
b0=av
goto E
}
b:dk= *_i32(a,uint32(c))
if dk==0{goto f
}
dl= *_i32(a,uint32(k))
*_i32(a,uint32(k))=dl|32
f:Fn32740(m,b,e,f+8,f+12)
a=m.M
dm=m.ExcPending
if dm!=0{goto h
}
b4=f+4
*_i32(a,uint32(b4))=0
dn=int32(*_u8(a,uint32(b)+8))
if dn&112!=0{goto a
}
b5=int32(*_u8(a,uint32(b)+9))
if b5&1!=0{goto a
}
x= *_i32(a,uint32(b))
if b5!=0{goto k
}
if x!=1{goto k
}
*_i32(a,uint32(b)+4)=0
a:B= *_i32(a,uint32(f)+12)
if B!=0{goto F
}
G:m.G0=f+16
cp= *_i32(a,uint32(l0)+4)
cq= *_i32(a,uint32(cp))
dD= *_i32(a,uint32(cq))
if dD!=1{goto d
}
dE=int32(*_u8(a,uint32(cq)+9))
if dE!=1{goto d
}
dF= *_i32(a,uint32(cp))
dG=int32(*_u8(a,uint32(dF)+8))
if int32(uint32(dG)>>7)!=0{goto d
}
dH= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(l0)+4)
cr= *_i32(a,uint32(aC))
dI= *_i32(a,uint32(cr)+4)
*_i32(a,uint32(l0))=dH+dI
dJ=int32(*_u8(a,uint32(aC)+8))
if dJ!=0{goto H
}
l:Fn33742(m,aC)
a=m.M
dL=m.ExcPending
if dL!=0{goto h
}
*_i32(a,uint32(l0)+4)=0
d:return l0
q:aG=f+12
U=int32(*_u8(a,uint32(b)+8))
if U&16!=0{goto I
}
J:o= *_i32(a,uint32(b))
p= *_i32(a,uint32(e))
if o<=p{goto K
}
*_u8(a,uint32(b)+8)=uint8(U)
q=b+9
if p<=49{goto L
}
aL=p
M:X=q
Y=b+9
N:cz=int32(*_u8(a,uint32(Y)))
*_u8(a,uint32(X))=uint8(cz)
aM=1
aN=X+aM
if uint32(aN)<uint32(q+aL){X=aN
Y=Y+aM
goto N
}
Z= *_i32(a,uint32(e))
if 49<Z{t=Z
goto c
}
C=Z
O:r=int32(*_u8(a,uint32(C)+uint32(_consts[122])))
*_i32(a,uint32(b))=r
if r<=C{goto g
}
if C<=0{goto P
}
aa=1
ab=r+q-aa
aO=C-r+aa
if aO!=aa{goto Q
}
R:if uint32(ab)<uint32(q){goto S
}
aP=b+8
s=r
T:cE=int32(*_u8(a,uint32(s+aP)))
if cE!=0{t=s
goto c
}
if s==1{t=s
goto c
}
ac=s-1
if uint32(q)<=uint32(aP+ac){s=ac
goto T
}
t=ac
c: *_i32(a,uint32(b))=t
g: *_i32(a,uint32(b)+4)=0
cF=int32(*_u8(a,uint32(b)+8))
cG=cF&207|32
*_u8(a,uint32(b)+8)=uint8(cG)
goto a
I:ct= *_i32(a,uint32(aG))
*_i32(a,uint32(aG))=ct|1073741952
goto J
K:if b==b{goto g
}
*_u8(a,uint32(b)+8)=uint8(U)
*_i32(a,uint32(b))=o
cu= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=cu
cv=int32(*_u8(a,uint32(b)+9))
*_u8(a,uint32(b)+9)=uint8(cv)
if o<2{goto g
}
aH=b+10
if uint32(o)<=49{goto U
}
aI=o
V:V=aH
W=aH
W:cx=int32(*_u8(a,uint32(V)))
*_u8(a,uint32(W))=uint8(cx)
aJ=1
aK=V+aJ
if uint32(aK)<uint32(aI+(b+9)){V=aK
W=W+aJ
goto W
}
goto g
U:cw=int32(*_u8(a,uint32(o)+uint32(_consts[122])))
aI=cw
goto V
L:if p==0{C=p
goto O
}
cy=int32(*_u8(a,uint32(p)+uint32(_consts[122])))
aL=cy
goto M
P:cA=0
*_u8(a,uint32(q))=uint8(cA)
t=1
goto c
Q:cB=int32(*_u8(a,uint32(ab)))
cC= *_i32(a,uint32(aO<<2)+uint32(_consts[120]))
cD=base.I32_rem_u_s(cB,cC)
*_u8(a,uint32(ab))=uint8(cD)
goto R
S:t=r
goto c
r:ad=b+9
if j!=ad{goto X
}
Y:cR= *_i32(a,uint32(c))
if cR==0{goto f
}
cS= *_i32(a,uint32(k))
*_i32(a,uint32(k))=cS|2080
goto f
X:if g<=0{goto m
}
aQ=g&7
if aQ==0{goto Z
}
ae=j
af=ad
aR=aQ
aa:cI=int32(*_u8(a,uint32(ae)))
*_u8(a,uint32(af))=uint8(cI)
ag=1
aS=ae+ag
aT=af+ag
aU=aR-ag
if aU!=0{ae=aS
af=aT
aR=aU
goto aa
}
aV=aS
aW=aT
aX=g& -8
ab:if uint32(g)<8{goto m
}
h=aV
i=aW
aY=aX+8
ac:cJ=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(i))=uint8(cJ)
aZ=1
cK=int32(*_u8(a,uint32(h+aZ)))
*_u8(a,uint32(i+aZ))=uint8(cK)
a0=2
cL=int32(*_u8(a,uint32(h+a0)))
*_u8(a,uint32(i+a0))=uint8(cL)
a1=3
cM=int32(*_u8(a,uint32(h+a1)))
*_u8(a,uint32(i+a1))=uint8(cM)
a2=4
cN=int32(*_u8(a,uint32(h+a2)))
*_u8(a,uint32(i+a2))=uint8(cN)
a3=5
cO=int32(*_u8(a,uint32(h+a3)))
*_u8(a,uint32(i+a3))=uint8(cO)
a4=6
cP=int32(*_u8(a,uint32(h+a4)))
*_u8(a,uint32(i+a4))=uint8(cP)
a5=7
cQ=int32(*_u8(a,uint32(h+a5)))
*_u8(a,uint32(i+a5))=uint8(cQ)
I=8
a6=aY-I
if I<a6{h=h+I
i=i+I
aY=a6
goto ac
}
m: *_i32(a,uint32(b))=g
goto Y
Z:aV=j
aW=ad
aX=g
goto ab
v:v=j
bd=K
be=a8& -4
ad:cY=int32(*_u8(a,uint32(v)))
if cY!=0{goto ae
}
bg=bd
af:cZ=int32(*_u8(a,uint32(v+1)))
if cZ!=0{goto ag
}
bi=bg
ah:c0=int32(*_u8(a,uint32(v+2)))
if c0!=0{goto ai
}
bk=bi
aj:c1=int32(*_u8(a,uint32(v+3)))
if c1!=0{goto ak
}
L=bk
al:bm=4
bn=v+bm
bo=be-bm
if bo!=0{v=bn
bd=L
be=bo
goto ad
}
if ba==0{bw=L
goto A
}
bp=bn
bq=L
goto w
n: *_i32(a,uint32(b))=1
cX=0
*_u8(a,uint32(b)+9)=uint8(cX)
goto f
e:cW= *_i32(a,uint32(k))
*_i32(a,uint32(k))=cW|32
goto n
am:if J==1{goto e
}
if 0<g{goto an
}
ao:if J==0{goto n
}
goto e
s:if H<0{goto am
}
K=J
goto t
an:ah=j
bb=g+1
ap:cV=int32(*_u8(a,uint32(ah)))
if cV!=0{goto aq
}
ai=1
bc=bb-ai
if ai<bc{ah=ah+ai
bb=bc
goto ap
}
goto ao
aq: *_i32(a,uint32(c))=1
goto e
ae:bf=1
*_i32(a,uint32(c))=bf
bg=bf
goto af
ag:bh=1
*_i32(a,uint32(c))=bh
bi=bh
goto ah
ai:bj=1
*_i32(a,uint32(c))=bj
bk=bj
goto aj
ak:bl=1
*_i32(a,uint32(c))=bl
L=bl
goto al
y:bt=1
*_i32(a,uint32(c))=bt
ak=bt
goto z
j: *_i32(a,uint32(b))=1
dj=0
*_u8(a,uint32(b)+9)=uint8(dj)
goto b
B:if 5<=uint32(E){goto ar
}
if E==0{goto as
}
bB=3
at: *_i32(a,uint32(c))=bB
as:w= *_i32(a,uint32(e))
if w<=0{goto j
}
*_i32(a,uint32(b))=w
bC=b+9
bD=w&7
if bD==0{goto au
}
bE=D
an=bC
bF=bD
av:ao=1
ap=bE+ao
c3=int32(*_u8(a,uint32(ap)))
*_u8(a,uint32(an))=uint8(c3)
bG=an+ao
bH=bF-ao
if bH!=0{bE=ap
an=bG
bF=bH
goto av
}
bI=ap
bJ=bG
bK=w& -8
aw:if uint32(w)<8{goto b
}
bL=bK+8
N=0
ax:l=bJ+N
n=bI+N
bM=1
c4=int32(*_u8(a,uint32(n+bM)))
*_u8(a,uint32(l))=uint8(c4)
bN=2
c5=int32(*_u8(a,uint32(n+bN)))
*_u8(a,uint32(l+bM))=uint8(c5)
bO=3
c6=int32(*_u8(a,uint32(n+bO)))
*_u8(a,uint32(l+bN))=uint8(c6)
bP=4
c7=int32(*_u8(a,uint32(n+bP)))
*_u8(a,uint32(l+bO))=uint8(c7)
bQ=5
c8=int32(*_u8(a,uint32(n+bQ)))
*_u8(a,uint32(l+bP))=uint8(c8)
bR=6
c9=int32(*_u8(a,uint32(n+bR)))
*_u8(a,uint32(l+bQ))=uint8(c9)
bS=7
da=int32(*_u8(a,uint32(n+bS)))
*_u8(a,uint32(l+bR))=uint8(da)
O=8
db=int32(*_u8(a,uint32(n+O)))
*_u8(a,uint32(l+bS))=uint8(db)
bT=bL-O
if O<bT{bL=bT
N=N+O
goto ax
}
goto b
ar:bz=5
if E!=bz{goto ay
}
bA=al+bz
az:bB=bA
goto at
ay:bA=7
goto az
au:bI=D
bJ=bC
bK=w
goto aw
C:bV=1
goto D
h:return 0
k:if x<2{goto a
}
y=b+9
b6=x-1
do= *_i32(a,uint32(b)+4)
G=0
aA:b7=int32(*_u8(a,uint32(G+b+9)))
if int32(uint32(int32(uint32(b7)>>1)*26215)>>17)*-10!=0-b7{goto aB
}
b8=G+1
if b6!=b8{G=b8
goto aA
}
Q=b6
aC:dp=int32(*_u8(a,uint32(e)+24))
if dp!=0{goto aD
}
d=Q
aE:if x<=49{goto aF
}
z=x
aG:if d!=0{goto aH
}
i:dz= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=dz+d
dA= *_i32(a,uint32(b))
*_i32(a,uint32(b))=dA-d
*_i32(a,uint32(b4))=d
goto a
aB:if G==0{goto a
}
Q=G
goto aC
aD:dq= *_i32(a,uint32(e)+4)
dr= *_i32(a,uint32(e))
ax=dq-(do+dr)+1
if ax<=0{goto a
}
if Q<ax{goto aI
}
b9=ax
aJ:d=b9
goto aE
aI:b9=Q
goto aJ
aF:ds=int32(*_u8(a,uint32(x)+uint32(_consts[122])))
z=ds
goto aG
aH:if d==z{goto aK
}
if 49<d{goto aL
}
ca=int32(*_u8(a,uint32(d)+uint32(_consts[122])))
cb=1
cc=ca-cb
A=d-cc
if A!=cb{goto aM
}
R=ca
aN:if R<z{goto aO
}
aP:goto i
aK:dt=0
*_u8(a,uint32(y))=uint8(dt)
goto i
aM:ce=A<<2
cf= *_i32(a,uint32(ce)+uint32(_consts[119]))
cg=int32(*_u8(a,uint32(cc)+uint32(_consts[122])))
dv=int32(*_u8(a,uint32(y+cg)))
ch=int32(uint32(cf*int32(uint32(dv)>>(uint(A)%32)))>>17)
*_u8(a,uint32(y))=uint8(ch)
ay=1-A
ci=z-(d+ay)
if ci<=0{goto o
}
dw= *_i32(a,uint32(ay<<2)+uint32(_consts[120]))
dx= *_i32(a,uint32(ce)+uint32(_consts[120]))
az=d^ -1+z
T=y
cj=ch
ck=ci
aQ:cl=int32(*_u8(a,uint32(T+(cg+1))))
aA=int32(uint32(int32(uint32(cl)>>(uint(A)%32))*cf)>>17)
dy=(cl-aA*dx)*dw+cj
*_u8(a,uint32(T))=uint8(dy)
if az<=0{goto o
}
cm=1
cn=T+cm
*_u8(a,uint32(cn))=uint8(aA)
co=ck-A-ay
if 0<co{az=az-cm
T=cn
cj=aA
ck=co
goto aQ
}
o:goto i
aL:R=d
goto aN
aO:S=y
aR:du=int32(*_u8(a,uint32(S+R)))
*_u8(a,uint32(S))=uint8(du)
cd=S+1
if uint32(cd+R)<uint32(y+z){S=cd
goto aR
}
goto aP
F:if B&221==0{aB=B
goto p
}
if B&1073741824!=0{goto aS
}
*_i64(a,uint32(b))=1
dB=32
*_u16(a,uint32(b)+8)=uint16(dB)
aB=B
p:dC= *_i32(a,uint32(e)+20)
*_i32(a,uint32(e)+20)=dC|aB
goto G
aS:aB=B& -1073741825
goto p
H:Fn34280(m,cr)
a=m.M
dK=m.ExcPending
if dK!=0{goto h
}
goto l
goto l
}
func Fn33303(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,aa,ab,d,e,ac,ad,ae,s,af,ag,ah,ai,t,aj,ak int32
var al,am,an,ao,f,u,ap,b,v,w,c,aq,g,x,ar,as int32
var at,y,au,h,av,aw,z,i,A,ax,ay,j,az,aA,aB,aC int32
var aD,k,B,aE,C,aF,D,aG,aH,aI,E,aJ,aK,aL,F,l int32
var G,aM,aN,n,aO,aP,aQ,aR,aS,o,H,aT,I,aU,J,aV int32
var aW,aX,K,aY,aZ,a0,L,p,N,a1,a2,q,a3,a4,a5,a6 int32
var a7,r,O,a8,P,a9,Q,ba,bb,bc,R,bd,S,be,T,bf int32
var U,bg,V,bh,W,bi,X,bj,Y,bk int32
var bl,bm,bn,bo,bp,bq int64
_,_,_=aH,aW,bb
Z=m.G0
aa=m.G4
if Z-aa<65536{goto j
}
ab=m.G0
d=ab-16
m.G0=d
if l1==0{goto b
}
e= *_i32(a,uint32(l0)+168)
if e!=0{goto k
}
l: *_i32(a,uint32(l0)+168)=l1
*_i32(a,uint32(d)+12)=0
s= *_i32(a,uint32(l0)+172)
if s!=0{goto m
}
n: *_i32(a,uint32(l0)+172)=0
Fn33271(m,l0,d+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
t= *_i32(a,uint32(l0)+176)
if t!=0{goto o
}
p: *_i32(a,uint32(l0)+176)=0
Fn33272(m,l0,d+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+112)
if an==0{goto b
}
ao= *_i32(a,uint32(l0)+120)
if ao<=0{goto b
}
f=0
u=0
q:ap= *_i32(a,uint32(l0)+112)
b= *_i32(a,uint32(ap+f))
v=0
w=m.G0
c=w+ -64
m.G0=c
aq= *_i32(a,uint32(b)+72)
if aq!=0{goto r
}
s:h=w+ -58
av= *_i32(a,uint32(b)+84)
if av==0{goto c
}
aw= *_i32(a,uint32(b)+112)
if aw==0{goto c
}
z=0
i=z
A=z
t:ax= *_i32(a,uint32(b)+84)
bl= *_i64(a,uint32(ax))
ay= *_i32(a,uint32(b)+108)
j= *_i32(a,uint32(ay+i))
bm= *_i64(a,uint32(j))
if bl!=bm{goto d
}
az= *_i32(a,uint32(b)+104)
aA= *_i32(a,uint32(az)+168)
aB=Fn35514(m,c,aA+4)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(c)+8)
k=int32(*_i16(a,uint32(c)+4))
if k<0{goto u
}
B=k>>5
v:if B!=0{goto w
}
D=65535
x:aG=int32(*_u16(a,uint32(j)+14))
aH=Fn35521(m,aB)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aG!=D&65535{goto d
}
*_i32(a,uint32(b)+84)=j
d:E=A+1
aJ= *_i32(a,uint32(b)+112)
if uint32(E)<uint32(aJ){i=i+4
A=E
goto t
}
c:aK= *_i32(a,uint32(b)+88)
if aK==0{goto e
}
aL= *_i32(a,uint32(b)+112)
if aL==0{goto e
}
F=0
l=F
G=F
y:aM= *_i32(a,uint32(b)+88)
bn= *_i64(a,uint32(aM))
aN= *_i32(a,uint32(b)+108)
n= *_i32(a,uint32(aN+l))
bo= *_i64(a,uint32(n))
if bn!=bo{goto f
}
aO= *_i32(a,uint32(b)+104)
aP= *_i32(a,uint32(aO)+168)
aQ=Fn35514(m,c,aP+4)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(c)+8)
o=int32(*_i16(a,uint32(c)+4))
if o<0{goto z
}
H=o>>5
A:if H!=0{goto B
}
J=65535
C:aV=int32(*_u16(a,uint32(n)+14))
aW=Fn35521(m,aQ)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aV!=J&65535{goto f
}
*_i32(a,uint32(b)+88)=n
f:K=G+1
aY= *_i32(a,uint32(b)+112)
if uint32(K)<uint32(aY){l=l+4
G=K
goto y
}
e:aZ= *_i32(a,uint32(b)+92)
if aZ==0{goto g
}
a0= *_i32(a,uint32(b)+112)
if a0==0{goto g
}
L=0
p=L
N=L
D:a1= *_i32(a,uint32(b)+92)
bp= *_i64(a,uint32(a1))
a2= *_i32(a,uint32(b)+108)
q= *_i32(a,uint32(a2+p))
bq= *_i64(a,uint32(q))
if bp!=bq{goto h
}
a3= *_i32(a,uint32(b)+104)
a4= *_i32(a,uint32(a3)+168)
a5=Fn35514(m,c,a4+4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(c)+8)
r=int32(*_i16(a,uint32(c)+4))
if r<0{goto E
}
O=r>>5
F:if O!=0{goto G
}
Q=65535
H:ba=int32(*_u16(a,uint32(q)+14))
bb=Fn35521(m,a5)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if ba!=Q&65535{goto h
}
*_i32(a,uint32(b)+92)=q
h:R=N+1
bd= *_i32(a,uint32(b)+112)
if uint32(R)<uint32(bd){p=p+4
N=R
goto D
}
g:S= *_i32(a,uint32(b)+80)
if S!=0{goto I
}
J:T= *_i32(a,uint32(b)+84)
if T!=0{goto K
}
L:U= *_i32(a,uint32(b)+88)
if U!=0{goto M
}
N:V= *_i32(a,uint32(b)+92)
if V!=0{goto O
}
P:W= *_i32(a,uint32(b)+96)
if W!=0{goto Q
}
R:X= *_i32(a,uint32(b)+100)
if X!=0{goto S
}
i:m.G0=c- -64
Y=u+1
bk= *_i32(a,uint32(l0)+120)
if Y<bk{f=f+4
u=Y
goto q
}
b:m.G0=d+16
return
j:base.Wasm_trap_unreachable()
for{}
k:ac= *_i32(a,uint32(e))
ad= *_i32(a,uint32(ac)+4)
m.T0[ad].(func(*base.Module,int32))(m,e)
a=m.M
ae=m.ExcPending
if ae==0{goto l
}
a:return
m:af=Fn33070(m,s)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn33742(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto n
o:aj=Fn33070(m,t)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn33742(m,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto p
r:g=v
x=v
T:ar= *_i32(a,uint32(b)+68)
as= *_i32(a,uint32(ar+g))
Fn33086(m,as,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
y=x+1
au= *_i32(a,uint32(b)+72)
if uint32(y)<uint32(au){g=g+4
x=y
goto T
}
goto s
u:B=aD
goto v
w:aE= *_i32(a,uint32(c)+16)
if k&2!=0{goto U
}
C=aE
V:aF=int32(*_u16(a,uint32(C)))
D=aF
goto x
U:C=h
goto V
z:H=aS
goto A
B:aT= *_i32(a,uint32(c)+16)
if o&2!=0{goto W
}
I=aT
X:aU=int32(*_u16(a,uint32(I)))
J=aU
goto C
W:I=h
goto X
E:O=a7
goto F
G:a8= *_i32(a,uint32(c)+16)
if r&2!=0{goto Y
}
P=a8
Z:a9=int32(*_u16(a,uint32(P)))
Q=a9
goto H
Y:P=h
goto Z
I:Fn33086(m,S,l1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto J
K:Fn33086(m,T,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto L
M:Fn33086(m,U,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto N
O:Fn33086(m,V,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto P
Q:Fn33086(m,W,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto R
S:Fn33086(m,X,l1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto i
goto i
}
func Fn33741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var T,U,V,c,W,X,Y,Z,aa,d,ab,A,ac,p,ad,b int32
var ae,af,ag,B,ah,ai,aj,ak,C,al,j,am,k,an,ao,q int32
var D,ap,aq,g,h,ar,r,s,t,u,E,v,F,as,at,G int32
var H,au,w,x,e,av,aw,ax,I,J,ay,f,az,aA,aB,aC int32
var aD,K,aE,aF,aG,aH,aI,L,y,aJ,aK,aL,aM,aN,aO,N int32
var O,aP,P,l,aQ,n,aR,aS,aT,aU,Q,aV,o,aW,z,aX int32
var aY,aZ,i int32
var R,S,a0 int64
T=m.G0
U=m.G4
if T-U<65536{goto j
}
V=m.G0
c=V-32
m.G0=c
W= *_i32(a,uint32(l4))
if 0<W{i=0
goto c
}
X= *(*int32)(unsafe.Add(a,_consts[123]))
if X==2{goto g
}
Y=Fn35370(m,28249196)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto g
}
aa= *_i32(a,uint32(l4))
if 0<aa{goto e
}
d=Fn34278(m,32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if d==0{goto k
}
R=0
*_i64(a,uint32(d)+8)=R
A=1
*_u8(a,uint32(d)+4)=uint8(A)
*_i64(a,uint32(d)+16)=R
*_i32(a,uint32(d)+28)=21819
*_u8(a,uint32(d)+24)=uint8(A)
*_i32(a,uint32(d))=25886556
*(*int32)(unsafe.Add(a,_consts[124]))=d
ac= *_i32(a,uint32(l4))
if ac<=0{goto l
}
y=d
m:aJ= *_i32(a,uint32(y))
aK= *_i32(a,uint32(aJ)+4)
m.T0[aK].(func(*base.Module,int32))(m,y)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
n: *(*int32)(unsafe.Add(a,_consts[124]))=0
e:aN= *_i32(a,uint32(l4))
*(*int32)(unsafe.Add(a,_consts[125]))=aN
Fn35371(m,28249196)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
o:O=0
aP= *_i32(a,uint32(l4))
if O<aP{i=O
goto c
}
P= *_i32(a,uint32(l0)+40)
if P!=0{goto p
}
l=9844351
q: *_i32(a,uint32(c))=l
if l==0{goto r
}
aQ=Fn37997(m,l)
a=m.M
*_i32(a,uint32(c)+4)=aQ
s: *_i64(a,uint32(c)+16)=0
*_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c)+8)=25886824
a0= *_i64(a,uint32(c))
*_i64(a,uint32(c)+24)=a0
n= *(*int32)(unsafe.Add(a,_consts[124]))
Fn35368(m,28249088)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(n)+20)
if aS!=0{goto t
}
u:aU= *(*int32)(unsafe.Add(a,_consts[126]))
Fn37808(m,aU)
a=m.M
Q= *_i32(a,uint32(n)+8)
if Q!=0{goto v
}
w:o= *_i32(a,uint32(c)+20)
aW= *_i32(a,uint32(l4))
if aW<=0{goto x
}
*_i32(a,uint32(c)+8)=25886824
z=0
if o==z{i=z
goto c
}
aX= *_i32(a,uint32(o))
aY= *_i32(a,uint32(aX)+4)
m.T0[aY].(func(*base.Module,int32))(m,o)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
i=z
c:m.G0=c+32
return i
j:base.Wasm_trap_unreachable()
for{}
g:N= *(*int32)(unsafe.Add(a,_consts[125]))
if N<=0{goto o
}
*_i32(a,uint32(l4))=N
i=0
goto c
a:return 0
k: *_i32(a,uint32(l4))=7
*(*int32)(unsafe.Add(a,_consts[124]))=0
goto e
y:Fn33793(m,16,21818)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto e
l:p=Fn34201(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b=Fn34278(m,124)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if p==0{goto z
}
if b==0{goto f
}
*_i32(a,uint32(b)+104)=32
ag=2
*_u16(a,uint32(b)+8)=uint16(ag)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
B=0
*_i32(a,uint32(b)+120)=B
*_i32(a,uint32(b)+116)=p
*_i32(a,uint32(b)+112)=B
*_i32(a,uint32(b))=25886576
ah= *_i32(a,uint32(p)+4)
*_i32(a,uint32(b)+108)=ah
f:ai= *_i32(a,uint32(l4))
if ai<=0{goto A
}
if b!=0{goto b
}
B:L= *(*int32)(unsafe.Add(a,_consts[124]))
if L==0{goto n
}
y=L
goto m
z:if b==0{goto f
}
*_i32(a,uint32(b)+104)=32
af=2
*_u16(a,uint32(b)+8)=uint16(af)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
S=0
*_i64(a,uint32(b)+108)=S
*_i32(a,uint32(b))=25886576
*_i64(a,uint32(b)+116)=S
goto f
b:aF= *_i32(a,uint32(b))
aG= *_i32(a,uint32(aF)+4)
m.T0[aG].(func(*base.Module,int32))(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l4))
if aI<=0{goto y
}
goto B
h: *_i32(a,uint32(l4))=7
goto b
A:aj= *_i32(a,uint32(b))
ak= *_i32(a,uint32(aj)+28)
C=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,b,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if C==0{goto b
}
j=C
C:am= *_i32(a,uint32(l4))
if 0<am{goto b
}
k=Fn33737(m,j,l4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l4))
if 0<ao{goto b
}
if k==0{goto d
}
q= *_i32(a,uint32(k)+4)
if q==0{goto D
}
ap= *_i32(a,uint32(q)+4)
aq= *_i32(a,uint32(q))
g=ap
h=aq
E:if h|g==0{goto d
}
ar= *_i32(a,uint32(k)+12)
r= *_i32(a,uint32(k)+8)
if r!=0{goto F
}
s=0
G:if h==0{goto i
}
if g==0{goto i
}
t=h
u=g
H:E=int32(*_u16(a,uint32(u)))
v=int32(*_u16(a,uint32(t)))
if v==0{goto I
}
F=2
if E==v{t=t+F
u=u+F
goto H
}
I:as=Fn34203(m,j)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
w=as
x=base.B2i32(v-E==0)
J:e=Fn34278(m,20)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if e==0{goto h
}
*_i32(a,uint32(e)+16)=s
*_i32(a,uint32(e)+12)=r
*_u8(a,uint32(e)+8)=uint8(x)
*_i32(a,uint32(e)+4)=16
*_i32(a,uint32(e))=w
aw= *(*int32)(unsafe.Add(a,_consts[124]))
Fn33687(m,aw,h,e,l4)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
I=w
J=x
K:if g==0{goto d
}
ay= *_i32(a,uint32(l4))
if 0<ay{goto d
}
f=Fn34278(m,20)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if f==0{goto h
}
*_i32(a,uint32(f)+16)=s
*_i32(a,uint32(f)+12)=r
*_u8(a,uint32(f)+8)=uint8(J)
*_i32(a,uint32(f)+4)=32
*_i32(a,uint32(f))=I
aA= *(*int32)(unsafe.Add(a,_consts[124]))
Fn33687(m,aA,g,f,l4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d:aC= *_i32(a,uint32(b))
aD= *_i32(a,uint32(aC)+28)
K=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,b,l4)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if K!=0{j=K
goto C
}
goto b
D:D=0
g=D
h=D
goto E
F:s=ar
goto G
i:G=0
H=Fn34203(m,j)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if h==0{I=H
J=G
goto K
}
w=H
x=G
goto J
p:l=P
goto q
r: *_i32(a,uint32(c)+4)=0
goto s
t:Fn33689(m,n,l4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto u
v:Fn33691(m,n,Q,l1,l2,l2,c+8,l4)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto w
x:i=o
goto c
}
func Fn35136(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,k,y,o,p,z,e,c,b,d,Z,f,A,h,g,aa int32
var B,ab,C,ac,ad,ae,af,ag,ah,D,ai,aj,ak,al,am,q int32
var E,an,ao,r,s,ap,aq,l,ar,F,G,H,I,J,K,as int32
var at,au,av,t,n,L,N,O,aw,ax,ay,P,Q,R,S,u int32
var az,aA,aB,aC,v,w,x,aD,aE,T,U,V,W,X,i,j int32
Y=m.G0
k=Y-16
m.G0=k
y= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(l0)+8)
p= *_i32(a,uint32(l0)+12)
if uint32(p)<=uint32(o){i=o
j=y
goto a
}
z= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(z)+8)
c=o
b=z
d=y
g:Z= *_i32(a,uint32(l0)+20)
f=0
h:if base.B2i32(uint32(Z)<=uint32(d))==0{goto i
}
*_i32(a,uint32(l1))=15
i=c
j=d
a: *_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+16)=j
m.G0=k+16
return
j:i=W+1
j=V
goto a
d:V=d+2
W=c+f
X=W+1
if uint32(X)<uint32(p){c=X
b=U
d=V
goto g
}
goto j
k:i=c+f+1
j=d
goto a
b:T=f+1
if uint32(c+T)<uint32(p){f=T
goto h
}
goto k
i:A=f+c
h=int32(*_u8(a,uint32(A)))
g=base.I32_extend8_s(h)
aa= *_i32(a,uint32(b)+48)
if aa==126{goto l
}
aq=int32(*_u8(a,uint32(e)+13))
if aq!=0{goto m
}
if g==126{goto n
}
J=0
*_u8(a,uint32(e)+15)=uint8(J)
if g<J{goto o
}
L=h
N=b
p:O= *_i32(a,uint32(l0)+24)
if O!=0{goto q
}
r: *_u16(a,uint32(d))=uint16(L)
U=N
goto d
l: *_i32(a,uint32(b)+48)=0
switch h-123{case 0,2:goto s
case 1:goto t
case 3:goto u
default:}
if h==10{goto b
}
t: *_i32(a,uint32(l1))=18
al=0
*_u8(a,uint32(e)+15)=uint8(al)
am=126
*_u8(a,uint32(b)+37)=uint8(am)
q=c+f
E=1
an=int32(*_u8(a,uint32(e)+13))
if an!=0{goto v
}
if 0<=g{r=q
s=E
goto e
}
w:ao= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ao)+38)=uint8(g)
r=q+1
s=2
e:ap= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ap)+36)=uint8(s)
i=r
j=d
goto a
s: *_u8(a,uint32(e)+13)=uint8(base.B2i32(g==123))
af=int32(*_u8(a,uint32(e)+15))
if af!=0{goto x
}
ak=1
*_u8(a,uint32(e)+15)=uint8(ak)
goto b
u:B= *_i32(a,uint32(l0)+24)
if B!=0{goto y
}
z:ad=0
*_u8(a,uint32(e)+15)=uint8(ad)
ae=126
*_u16(a,uint32(d))=uint16(ae)
U=b
goto d
y:ab= *_i32(a,uint32(l0)+16)
C=1
ac= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(B+(d-ab)<<(uint(C)%32)))=c-ac+f-C
goto z
x: *_i32(a,uint32(l1))=18
ag=0
*_u8(a,uint32(e)+15)=uint8(ag)
ah=126
*_u8(a,uint32(b)+37)=uint8(ah)
D=2
*_i32(a,uint32(b)+256)=D
ai= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ai)+38)=uint8(g)
aj= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aj)+36)=uint8(D)
i=c+f+1
j=d
goto a
v:if 94<=uint32((g-33)&255){goto w
}
r=q
s=E
goto e
c: *_u8(a,uint32(v)+37)=uint8(w)
aD= *_i32(a,uint32(l0)+4)
aE=1
*_u8(a,uint32(aD)+36)=uint8(aE)
i=x
j=d
goto a
o: *_i32(a,uint32(l1))=12
v=b
w=h
x=c+f+1
goto c
f:az=int32(uint32(u)>>8)
*_u8(a,uint32(S)+37)=uint8(az)
aA= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aA)+38)=uint8(u)
aB= *_i32(a,uint32(l0)+4)
aC=2
*_u8(a,uint32(aB)+36)=uint8(aC)
i=c+f+1
j=d
goto a
A:S=b
u=I<<8|h|65536
goto f
B:if t==65534{goto C
}
P=12
D: *_i32(a,uint32(l1))=P
Q=l<<8&65280
R=Q|h
if Q!=0{S=n
u=R
goto f
}
v=n
w=R
x=c+f+1
goto c
E:K=128
as=g|K
*_u8(a,uint32(k)+15)=uint8(as)
at=l^K
*_u8(a,uint32(k)+14)=uint8(at)
au= *_i32(a,uint32(e))
av= *_i32(a,uint32(au)+24)
t=Fn35162(m,av,k+14,2)
a=m.M
n= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(n)+44)=0
if 65533<t{goto B
}
L=t
N=n
goto p
m:l= *_i32(a,uint32(b)+44)
if l==0{goto F
}
F=g-33
G=255
if base.B2i32(uint32(F&G)<94)&base.B2i32(uint32((l+223)&G)<=92)!=0{goto E
}
*_i32(a,uint32(l1))=12
*_i32(a,uint32(b)+44)=0
H=255
I=l&H
if 94<=uint32(F&H){goto A
}
v=b
w=I
x=A
goto c
F:if g!=126{ar=0
*_u8(a,uint32(e)+15)=uint8(ar)
*_i32(a,uint32(b)+44)=h|256
goto b
}
*_i32(a,uint32(b)+48)=126
goto b
n: *_i32(a,uint32(b)+48)=126
goto b
q:aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l0)+8)
ay=int32(*_i8(a,uint32(e)+13))
*_i32(a,uint32(O+(d-aw)<<1))=c-(ax+ay)+f
goto r
C:P=10
goto D
}
func Fn35406(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,as,at,au,av,aw,ax,ay,g,az,L,c,h,b,i,d int32
var j,o,k,e,p,f,q,l,r,n,s,N,u,O,P,Q int32
var aA,R,v,S,T,U,aB,V,W,X,w,Y,Z,aa,aC,ab int32
var ac,ad,aD,ae,aE,x,af,aF,aG,aH,ag,aI,aJ,ah,ai,aK int32
var aL,aM,aj,aN,y,z,A,B,aO,ak,aP,aQ,C,D,E,F int32
var G,H,I,J,K,al,am,an,ao,ap,aq,aR,aS,ar,aT int32
t=0
as= *_i32(a,uint32(l0)+24)
at= *_i32(a,uint32(l0)+48)
if as|at!=0{goto a
}
if l1==0{goto a
}
au=int32(*_u8(a,uint32(l0)+20))
if au&1!=0{goto a
}
av= *_i32(a,uint32(l0)+16)
aw=Fn35439(m,l0,av+l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto f
}
if aw==0{goto a
}
ay= *_i32(a,uint32(l1))
g= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(g))
L=1
h=az
i=t
j=ay
k=t
p=L
q=L
r=t
s=t
c=h
b=i
d=j
o=k
e=p
f=q
l=r
n=s
c:switch o{case 0:goto l
case 1:goto m
case 2:goto n
default:}
if c<=d{goto o
}
aM= *_i32(a,uint32(l0)+28)
aj=2
*_i32(a,uint32(aM+b<<(uint(aj)%32)))=d
aN= *_i32(a,uint32(l1+l<<(uint(aj)%32)))
y=c
z=aN
A=l+1
B=f
g:h=y
i=b+1
j=z
k=0
p=A
q=B
c=h
b=i
d=j
o=k
e=p
f=q
goto c
a:return
f:return
p:aq= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(aq+b<<2))=1114112
*_i32(a,uint32(l0)+28)=g
*_i32(a,uint32(l0)+8)=aq
*_i32(a,uint32(l0)+16)=b+1
aR= *_i32(a,uint32(l0)+32)
aS= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+32)=aS
*_i32(a,uint32(l0)+12)=aR
ar= *_i32(a,uint32(l0)+36)
if ar==0{goto a
}
Fn34280(m,ar)
a=m.M
aT=m.ExcPending
if aT!=0{goto f
}
*_i64(a,uint32(l0)+36)=0
goto a
b:goto p
h:h=al
i=am
j=an
k=3
q=ao
r=ap
c=h
b=i
d=j
o=k
f=q
l=r
goto c
q:h=F
i=C
j=D
k=2
p=E
s=f+1
c=h
b=i
d=j
o=k
e=p
n=s
goto c
d:h=G
i=H
j=I
k=1
r=J
s=K
c=h
b=i
d=j
o=k
l=r
n=s
goto c
e:goto q
o:if c<d{goto r
}
if c==1114112{goto b
}
ak=2
aP= *_i32(a,uint32(l1+l<<(uint(ak)%32)))
aQ= *_i32(a,uint32(g+f<<(uint(ak)%32)))
C=b
D=aP
E=l+1
F=aQ
goto e
n:if c<d{goto s
}
if d<c{goto t
}
if c==1114112{goto b
}
ah=1
ai=2
aK= *_i32(a,uint32(l1+e<<(uint(ai)%32)))
aL= *_i32(a,uint32(g+n<<(uint(ai)%32)))
al=aL
am=b
an=aK
ao=n+ah
ap=e+ah
goto h
m:if d<=c{goto u
}
if d==1114112{goto b
}
ae=d
v:aE= *_i32(a,uint32(l0)+28)
x=2
*_i32(a,uint32(aE+b<<(uint(x)%32)))=ae
af=1
aF= *_i32(a,uint32(l1+l<<(uint(x)%32)))
aG= *_i32(a,uint32(g+n<<(uint(x)%32)))
y=aG
z=aF
A=l+af
B=n+af
goto g
l:if c<d{goto w
}
if d<c{goto x
}
if c==1114112{goto b
}
X= *_i32(a,uint32(l0)+28)
if b<=0{goto i
}
w= *_i32(a,uint32(X+b<<2-4))
if w<c{goto i
}
Y= *_i32(a,uint32(g+f<<2))
if w<Y{goto y
}
Z=w
z:ab=b-1
ac=Z
A:ad=1
aD= *_i32(a,uint32(l1+e<<2))
G=ac
H=ab
I=aD
J=e+ad
K=f+ad
goto d
w:N= *_i32(a,uint32(l0)+28)
if b<=0{goto j
}
u= *_i32(a,uint32(N+b<<2-4))
if u<c{goto j
}
O= *_i32(a,uint32(g+f<<2))
if u<O{goto B
}
P=u
C:C=b-1
D=d
E=e
F=P
goto e
j:Q=2
*_i32(a,uint32(N+b<<(uint(Q)%32)))=c
aA= *_i32(a,uint32(g+f<<(uint(Q)%32)))
C=b+1
D=d
E=e
F=aA
goto e
B:P=O
goto C
x:R= *_i32(a,uint32(l0)+28)
if b<=0{goto k
}
v= *_i32(a,uint32(R+b<<2-4))
if v<d{goto k
}
S= *_i32(a,uint32(l1+e<<2))
if v<S{goto D
}
T=v
E:V=T
W=b-1
F:al=c
am=W
an=V
ao=f
ap=e+1
goto h
k:U=2
*_i32(a,uint32(R+b<<(uint(U)%32)))=d
aB= *_i32(a,uint32(l1+e<<(uint(U)%32)))
V=aB
W=b+1
goto F
D:T=S
goto E
i:aa=2
*_i32(a,uint32(X+b<<(uint(aa)%32)))=c
aC= *_i32(a,uint32(g+f<<(uint(aa)%32)))
ab=b+1
ac=aC
goto A
y:Z=Y
goto z
u:if c!=1114112{ae=c
goto v
}
goto b
s:aH= *_i32(a,uint32(l0)+28)
ag=2
*_i32(a,uint32(aH+b<<(uint(ag)%32)))=c
aI= *_i32(a,uint32(g+n<<(uint(ag)%32)))
y=aI
z=d
A=e
B=n+1
goto g
t:aJ= *_i32(a,uint32(l1+e<<2))
G=c
H=b
I=aJ
J=e+1
K=n
goto d
r:aO= *_i32(a,uint32(g+f<<2))
G=aO
H=b
I=d
J=l
K=f+1
goto d
}
func Fn36454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var ae,af,ag,b,r,ah,ai,aj,s,ak,i,al,am,t,an,ao int32
var c,u,j,k,f,ap,aq,ar,as,at,g,v,au,w,av,aw int32
var ax,ay,x,az,y,aA,z,aB,A,B,C,aC,aD,D,aE,E int32
var l,F,aF,G,H,aG,I,aH,J,K,L,aI,N,aJ,aK,O int32
var P,n,aL,Q,R,S,o,aM,h,aN,aO,T,U,V,aP,W int32
var X,aQ,Y,aR,Z,aa,aS,aT,e,ab,p,ac,aU,ad,aV,aW int32
var aX,aY,d int32
var q int64
_=aX
ae=m.G0
af=m.G4
if ae-af<65536{goto h
}
ag=m.G0
b=ag-384
m.G0=b
*_i32(a,uint32(b)+352)=l4
*_i32(a,uint32(b)+356)=l3
r=Fn36487(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
switch r{case 0,9,11,12,14,15,16,21,22,23,24,25,32,37,42,48:goto i
default:d=r
}
b:m.G0=b+384
return d
h:base.Wasm_trap_unreachable()
for{}
i:ai=Fn36506(m,l0,b+356,b+352,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
switch ai{case 0,9,11,12,14,15,16,21,22,23,24,25,32,37,42,48:goto j
default:}
if l0==0{goto k
}
s= *_i32(a,uint32(l0)+540)
if s==0{goto l
}
ak= *_i32(a,uint32(s)+20)
i=ak
c:d=i
goto b
a:return 0
j:if l5!=0{goto m
}
t=Fn36478(m,l0,l1,l2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if l0==0{goto n
}
ao= *_i32(a,uint32(l0)+40)
c=ao+t*16800
o:u= *_i32(a,uint32(c)+128)
j=int32(*_u16(a,uint32(u)+1))
k=j&32
f=j&4
ap= *_i32(a,uint32(l0)+524)
if ap==0{goto d
}
if f!=0{goto p
}
if k!=0{goto d
}
as=Fn36456(m,l0,38,9373197,8509635,67)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=as
goto b
k:i=38
goto c
l:i=0
goto c
m:al=Fn36456(m,l0,38,9388311,8566980,67)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=al
goto b
n:c=0
goto o
d:g= *_i32(a,uint32(b)+352)
v= *_i32(a,uint32(b)+356)
au=int32(*_u8(a,uint32(l0)+1))
if au&2!=0{goto q
}
*_i32(a,uint32(b)+12)=7
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+8)=9606358
W= *_i32(a,uint32(u)+544)
if W!=0{goto r
}
X=0
s: *_i32(a,uint32(b)+16)=X
aQ= *_i32(a,uint32(c)+128)
Y= *_i32(a,uint32(aQ)+544)
if Y==0{goto t
}
aR= *_i32(a,uint32(Y)+4)
Z=aR
u: *_i32(a,uint32(b)+44)=2
*_i32(a,uint32(b)+40)=9836296
if k!=0{goto v
}
aa=8
w: *_i32(a,uint32(b)+36)=aa
*_i32(a,uint32(b)+32)=8406822
*_i32(a,uint32(b)+28)=g
*_i32(a,uint32(b)+24)=v
*_i32(a,uint32(b)+20)=Z
aS=Fn36455(m,c,b,6,base.B2i32(f==0))
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e=aS
e:if f!=0{goto x
}
ab=0
y:if e!=0{goto z
}
p=ab
A:if e!=0{d=p
goto b
}
if j&36!=32{d=p
goto b
}
ac=Fn36535(m,c,b,350,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if ac!=22{d=ac
goto b
}
ad= *_i32(a,uint32(l0)+524)
if ad!=0{goto B
}
f:d=0
goto b
p:aq=Fn36456(m,l0,38,9422893,9066833,54)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=aq
goto b
q:q=0
*_i64(a,uint32(b)+376)=q
*_i64(a,uint32(b)+368)=q
*_i64(a,uint32(b)+360)=q
w=b+360
av= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=av+1
aw=128
*_u8(a,uint32(w))=uint8(aw)
ax=int32(*_u16(a,uint32(c)+28))
ay=Fn2321(m,ax)
a=m.M
*_i32(a,uint32(w)+12)=ay
if k!=0{goto C
}
x=20
D: *_u8(a,uint32(b)+361)=uint8(x)
az= *_i32(a,uint32(c)+128)
y= *_i32(a,uint32(az)+544)
if y==0{goto E
}
aA= *_i32(a,uint32(y)+4)
z=aA
F:aB=0
*_u8(a,uint32(b)+365)=uint8(aB)
A=65535
B=(g+z)&A
C=8
aC=(B<<(uint(C)%32)|int32(uint32(B)>>(uint(C)%32)))&A
*_u16(a,uint32(b)+362)=uint16(aC)
aD= *_i32(a,uint32(c)+128)
D= *_i32(a,uint32(aD)+544)
if D==0{goto G
}
aE= *_i32(a,uint32(D)+4)
E=aE
H:l=E+g
F=8
*_i32(a,uint32(b)+368)=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(F)%32))^base.I32_rotr(l,F)
*_i32(a,uint32(b)+12)=24
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+8)=b+360
aF= *_i32(a,uint32(c)+128)
G= *_i32(a,uint32(aF)+544)
if G!=0{goto I
}
H=0
J: *_i32(a,uint32(b)+16)=H
aG= *_i32(a,uint32(c)+128)
I= *_i32(a,uint32(aG)+544)
if I==0{goto K
}
aH= *_i32(a,uint32(I)+4)
J=aH
L: *_i32(a,uint32(b)+28)=g
*_i32(a,uint32(b)+24)=v
*_i32(a,uint32(b)+20)=J
K=base.B2i32(f==0)
L=Fn36455(m,c,b,4,K)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
N= *_i32(a,uint32(c)+128)
aJ= *_i32(a,uint32(N)+120)
if aJ==0{e=L
goto e
}
aK=20
*_u8(a,uint32(b)+361)=uint8(aK)
O=0
P=t
n=N
M:if n==0{goto N
}
aL= *_i32(a,uint32(n)+36)
Q=aL
O:R= *_i32(a,uint32(c)+128)
S=P+1
if S!=Q{goto P
}
o=0
Q:if R==0{goto R
}
aM= *_i32(a,uint32(R)+40)
h=aM+o*16800
S:aN=Fn36455(m,h,b,4,K)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
switch aN{case 0,15,21,22,23,24,25,32:goto T
default:}
g:U=O+1
V= *_i32(a,uint32(c)+128)
aP= *_i32(a,uint32(V)+120)
if uint32(U)<uint32(aP){O=U
P=o
n=V
goto M
}
e=L
goto e
C:x=4
goto D
E:z=0
goto F
G:E=0
goto H
I:H=G+8
goto J
K:J=0
goto L
N:Q=0
goto O
T:T= *_i32(a,uint32(h)+12)
if T==0{goto g
}
*_i32(a,uint32(h)+12)=T-1
goto g
P:o=S
goto Q
R:h=0
goto S
r:X=W+8
goto s
t:Z=0
goto u
v:aa=0
goto w
x:ab=32
goto y
z:p=e
goto A
B:aV= *_i32(a,uint32(b)+356)
aW= *_i32(a,uint32(b)+352)
aX=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,l0,aV,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto f
goto f
}
func Fn36457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var C,D,E,b,k,F,d,l,G,H,f,n,p,j,g,h int32
var i,I,J,c,K,e,q,L,N,O,P,r,o,s,Q,t int32
var R,S,u,T,v,U,V,W,w,X,x,Y,Z,y,aa,z int32
var ab,ac,ad,ae,A,af,ag,ah,B,ai,aj,ak int32
var al,am,an,ao,ap int64
_=G
C=m.G0
D=m.G4
if C-D<65536{goto o
}
E=m.G0
b=E-2176
m.G0=b
k= *_i32(a,uint32(l0)+540)
if k==0{goto e
}
al= *_i64(a,uint32(k)+8)
am= *_i64(a,uint32(l0)+112)
if al==am{goto e
}
Fn36459(m,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+540)=0
e:d= *_i32(a,uint32(l2))
switch d{case 0,11,12,14,15,16,21,22,23,24,25,32,37,42,48:goto f
default:case 9:goto p
}
l=48
if l4!=l{goto g
}
if d!=26{goto g
}
g=l
h=17
c: *_i32(a,uint32(l2))=h
i=g
h:I= *_i32(a,uint32(l0)+508)
J= *_i32(a,uint32(l0)+500)
c=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,l0,2080,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c==0{goto f
}
*_i32(a,uint32(c))=l0
*_i32(a,uint32(c)+24)=i
an= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(c)+8)=an
e= *_i32(a,uint32(l2))
*_i32(a,uint32(c)+20)=e
if e==9{goto q
}
if i!=0{goto r
}
if l1==0{goto i
}
if e!=43{goto i
}
y= *_i32(a,uint32(l1)+4)
if y==0{goto d
}
aa= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+44)=l3
*_i32(a,uint32(b)+40)=aa
*_i32(a,uint32(b)+36)=y
*_i32(a,uint32(b)+32)=l0
z=32
ab=Fn37958(m,c+z,2048,8620616,b+z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(c)+28)=ab
b:ak= *_i32(a,uint32(l0)+540)
*_i32(a,uint32(c)+16)=ak
*_i32(a,uint32(l0)+540)=c
f:m.G0=b+2176
return
o:base.Wasm_trap_unreachable()
for{}
a:return
s:g=15
h=n
goto c
j:switch j-14{case 0,14:g=j
h=p
goto c
default:i=j
goto h
}
k:if f==28{goto t
}
n=3
u:if base.B2i32(d==26)&base.B2i32(f==15)!=0{goto s
}
p=n
j=f
goto j
p:if l4!=28{p=3
j=l4
goto j
}
g=28
h=38
goto c
g:if d==17{i=l
goto h
}
G=base.B2i32(d!=26)
if d!=26{f=l4
goto l
}
if l4!=0{f=l4
goto l
}
*_i32(a,uint32(l2))=26
H= *(*int32)(unsafe.Add(a,_consts[41]))
f=H
l:if d!=26{goto k
}
if f!=53{goto k
}
g=53
h=3
goto c
t:n=38
goto u
q:if l1==0{goto b
}
q= *_i32(a,uint32(l1)+4)
if q==0{goto b
}
*_i32(a,uint32(c)+24)=0
L= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+8)=L
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=l0
N=Fn37958(m,c+32,2048,8605218,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+28)=N
goto b
r:P=0
*_u8(a,uint32(b)+128)=uint8(P)
r=b+128
o=Fn37789(m,i)
a=m.M
s=Fn37997(m,o)
a=m.M
if 2048<=uint32(s){goto v
}
t=s+1
if t!=0{goto w
}
m:if l1==0{goto n
}
R= *_i32(a,uint32(l1)+4)
if R==0{goto n
}
S= *_i32(a,uint32(c))
u= *_i32(a,uint32(l2))
if 48<uint32(u){goto x
}
T= *_i32(a,uint32(u<<2)+uint32(_consts[127]))
v=T
y:ao= *_i64(a,uint32(l1))
*_i32(a,uint32(b+116))=l3
*_i32(a,uint32(b)+100)=v
*_i32(a,uint32(b)+96)=S
*_i64(a,uint32(b)+108)=base.I64_rotl(ao,int64(32))
*_i32(a,uint32(b)+104)=b+128
U=Fn37958(m,c+32,2048,8620592,b+96)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+28)=U
goto b
v:base.MemoryCopy(m,r,o,int32(2047))
Q=0
*_u8(a,uint32(b+2175))=uint8(Q)
goto m
w:base.MemoryCopy(m,r,o,t)
goto m
n:W= *_i32(a,uint32(c))
w= *_i32(a,uint32(l2))
if 48<uint32(w){goto z
}
X= *_i32(a,uint32(w<<2)+uint32(_consts[127]))
x=X
A: *_i32(a,uint32(b)+92)=l3
*_i32(a,uint32(b)+84)=x
*_i32(a,uint32(b)+80)=W
*_i32(a,uint32(b)+88)=b+128
Y=Fn37958(m,c+32,2048,8620657,b+80)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+28)=Y
goto b
x:v=8527166
goto y
z:x=8527166
goto A
d:if 48<uint32(e){goto B
}
ah= *_i32(a,uint32(e<<2)+uint32(_consts[127]))
B=ah
C: *_i32(a,uint32(b)+24)=l3
*_i32(a,uint32(b)+20)=B
*_i32(a,uint32(b)+16)=l0
ai=Fn37958(m,c+32,2048,8620632,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+28)=ai
goto b
i:if l1==0{goto d
}
ad= *_i32(a,uint32(l1)+4)
if ad==0{goto d
}
if 48<uint32(e){goto D
}
ae= *_i32(a,uint32(e<<2)+uint32(_consts[127]))
A=ae
E:ap= *_i64(a,uint32(l1))
*_i32(a,uint32(b- -64))=l3
*_i32(a,uint32(b)+52)=A
*_i32(a,uint32(b)+48)=l0
*_i64(a,uint32(b)+56)=base.I64_rotl(ap,int64(32))
af=Fn37958(m,c+32,2048,8620572,b+48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(c)+28)=af
goto b
D:A=8527166
goto E
B:B=8527166
goto C
}
func Fn36600(m*base.Module,l0 int32){a:=m.M
var y,z,A,c,B,d,j,C,k,l,D,E,F,G,H,I int32
var n,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,e int32
var o,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,f,p,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,q,aM,b,r,aN int32
var aO,aP,aQ,aR,aS,aT,g,s,aU,aV,t,aW,aX,u,aY,v int32
var aZ,a0,a1,a2,a3,a4,h,w,i,x int32
_=F
y=m.G0
z=m.G4
if y-z<65536{goto a
}
A=m.G0
c=A-16
m.G0=c
B= *_i32(a,uint32(l0)+248)
if 0<B{goto b
}
c:K= *_i32(a,uint32(l0))
Fn38023(m,K)
a=m.M
L= *_i32(a,uint32(l0)+4)
Fn38023(m,L)
a=m.M
N= *_i32(a,uint32(l0)+8)
Fn38023(m,N)
a=m.M
O= *_i32(a,uint32(l0)+12)
Fn38023(m,O)
a=m.M
P= *_i32(a,uint32(l0)+16)
Fn38023(m,P)
a=m.M
Q= *_i32(a,uint32(l0)+20)
Fn38023(m,Q)
a=m.M
R= *_i32(a,uint32(l0)+24)
Fn38023(m,R)
a=m.M
S= *_i32(a,uint32(l0)+28)
Fn38023(m,S)
a=m.M
T= *_i32(a,uint32(l0)+32)
Fn38023(m,T)
a=m.M
U= *_i32(a,uint32(l0)+36)
Fn38023(m,U)
a=m.M
V= *_i32(a,uint32(l0)+40)
Fn38023(m,V)
a=m.M
W= *_i32(a,uint32(l0)+44)
Fn38023(m,W)
a=m.M
X= *_i32(a,uint32(l0)+48)
Fn38023(m,X)
a=m.M
e= *_i32(a,uint32(l0)+52)
if e!=0{goto d
}
e:Z= *_i32(a,uint32(l0)+56)
Fn38023(m,Z)
a=m.M
aa= *_i32(a,uint32(l0)+60)
Fn38023(m,aa)
a=m.M
ab= *_i32(a,uint32(l0)+64)
Fn38023(m,ab)
a=m.M
ac= *_i32(a,uint32(l0)+68)
Fn38023(m,ac)
a=m.M
ad= *_i32(a,uint32(l0)+72)
Fn38023(m,ad)
a=m.M
ae= *_i32(a,uint32(l0)+76)
Fn38023(m,ae)
a=m.M
af= *_i32(a,uint32(l0)+80)
Fn38023(m,af)
a=m.M
ag= *_i32(a,uint32(l0)+84)
Fn38023(m,ag)
a=m.M
ah= *_i32(a,uint32(l0)+88)
Fn38023(m,ah)
a=m.M
ai= *_i32(a,uint32(l0)+92)
Fn38023(m,ai)
a=m.M
aj= *_i32(a,uint32(l0)+96)
Fn38023(m,aj)
a=m.M
f= *_i32(a,uint32(l0)+100)
if f!=0{goto f
}
g:al= *_i32(a,uint32(l0)+104)
Fn38023(m,al)
a=m.M
am= *_i32(a,uint32(l0)+108)
Fn38023(m,am)
a=m.M
an= *_i32(a,uint32(l0)+112)
Fn38023(m,an)
a=m.M
ao= *_i32(a,uint32(l0)+116)
Fn38023(m,ao)
a=m.M
ap= *_i32(a,uint32(l0)+120)
Fn38023(m,ap)
a=m.M
aq= *_i32(a,uint32(l0)+124)
Fn38023(m,aq)
a=m.M
ar= *_i32(a,uint32(l0)+128)
Fn38023(m,ar)
a=m.M
as= *_i32(a,uint32(l0)+132)
Fn38023(m,as)
a=m.M
at= *_i32(a,uint32(l0)+136)
Fn38023(m,at)
a=m.M
au= *_i32(a,uint32(l0)+140)
Fn38023(m,au)
a=m.M
av= *_i32(a,uint32(l0)+144)
Fn38023(m,av)
a=m.M
aw= *_i32(a,uint32(l0)+148)
Fn38023(m,aw)
a=m.M
ax= *_i32(a,uint32(l0)+152)
Fn38023(m,ax)
a=m.M
ay= *_i32(a,uint32(l0)+156)
Fn38023(m,ay)
a=m.M
az= *_i32(a,uint32(l0)+160)
Fn38023(m,az)
a=m.M
aA= *_i32(a,uint32(l0)+164)
Fn38023(m,aA)
a=m.M
aB= *_i32(a,uint32(l0)+168)
Fn38023(m,aB)
a=m.M
aC= *_i32(a,uint32(l0)+172)
Fn38023(m,aC)
a=m.M
aD= *_i32(a,uint32(l0)+176)
Fn38023(m,aD)
a=m.M
aE= *_i32(a,uint32(l0)+180)
Fn38023(m,aE)
a=m.M
aF= *_i32(a,uint32(l0)+188)
Fn38023(m,aF)
a=m.M
aG= *_i32(a,uint32(l0)+192)
Fn38023(m,aG)
a=m.M
aH= *_i32(a,uint32(l0)+196)
Fn38023(m,aH)
a=m.M
aI= *_i32(a,uint32(l0)+200)
Fn38023(m,aI)
a=m.M
aJ= *_i32(a,uint32(l0)+204)
Fn38023(m,aJ)
a=m.M
aK= *_i32(a,uint32(l0)+208)
Fn38023(m,aK)
a=m.M
aL= *_i32(a,uint32(l0)+244)
Fn38023(m,aL)
a=m.M
q= *_i32(a,uint32(l0)+312)
if q!=0{goto h
}
i:aY= *_i32(a,uint32(l0)+316)
Fn38023(m,aY)
a=m.M
v= *_i32(a,uint32(l0)+696)
if v!=0{goto j
}
k:aZ= *_i32(a,uint32(l0)+708)
Fn38023(m,aZ)
a=m.M
a0= *_i32(a,uint32(l0)+716)
Fn38023(m,a0)
a=m.M
a1= *_i32(a,uint32(l0)+736)
Fn38023(m,a1)
a=m.M
a2= *_i32(a,uint32(l0)+792)
Fn38023(m,a2)
a=m.M
a3= *_i32(a,uint32(l0)+812)
Fn38023(m,a3)
a=m.M
a4= *_i32(a,uint32(l0)+832)
Fn38023(m,a4)
a=m.M
h=l0+884
w= *_i32(a,uint32(h))
if w!=26626304{goto l
}
m: *_i64(a,uint32(h)+4)=0
*_i32(a,uint32(h))=26626304
i=l0+900
x= *_i32(a,uint32(i))
if x!=26626304{goto n
}
o: *_i64(a,uint32(i)+4)=0
*_i32(a,uint32(i))=26626304
Fn38023(m,l0)
a=m.M
m.G0=c+16
return
a:base.Wasm_trap_unreachable()
for{}
b:d=4
j=0
p: *_i32(a,uint32(c)+12)=l0
C= *_i32(a,uint32(l0)+244)
k=C+d
l=4
D= *_i32(a,uint32(k+l))
E= *_i32(a,uint32(k-l))
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,2,c+12,D)
a=m.M
G=m.ExcPending
if G!=0{goto q
}
H= *_i32(a,uint32(l0)+244)
I= *_i32(a,uint32(H+d))
Fn38023(m,I)
a=m.M
n=j+1
J= *_i32(a,uint32(l0)+248)
if n<J{d=d+20
j=n
goto p
}
goto c
q:return
d:o=Fn37997(m,e)
a=m.M
if o!=0{goto r
}
s:Y= *_i32(a,uint32(l0)+52)
Fn38023(m,Y)
a=m.M
goto e
r:base.MemoryFill(m,e,int32(0),o)
goto s
f:p=Fn37997(m,f)
a=m.M
if p!=0{goto t
}
u:ak= *_i32(a,uint32(l0)+100)
Fn38023(m,ak)
a=m.M
goto g
t:base.MemoryFill(m,f,int32(0),p)
goto u
h:aM= *_i32(a,uint32(l0)+304)
if 0<aM{goto v
}
u=q
w:Fn38023(m,u)
a=m.M
*_i32(a,uint32(l0)+312)=0
goto i
v:b=16
r=0
x:aN= *_i32(a,uint32(l0)+312)
aO= *_i32(a,uint32(aN+b-12))
Fn38023(m,aO)
a=m.M
aP= *_i32(a,uint32(l0)+312)
aQ= *_i32(a,uint32(aP+b-8))
Fn38023(m,aQ)
a=m.M
aR= *_i32(a,uint32(l0)+312)
aS= *_i32(a,uint32(aR+b-4))
Fn38023(m,aS)
a=m.M
aT= *_i32(a,uint32(l0)+312)
g= *_i32(a,uint32(aT+b))
if g!=0{goto y
}
z:t=r+1
aW= *_i32(a,uint32(l0)+304)
if t<aW{b=b+20
r=t
goto x
}
aX= *_i32(a,uint32(l0)+312)
u=aX
goto w
y:s=Fn37997(m,g)
a=m.M
if s!=0{goto A
}
B:aU= *_i32(a,uint32(l0)+312)
aV= *_i32(a,uint32(aU+b))
Fn38023(m,aV)
a=m.M
goto z
A:base.MemoryFill(m,g,int32(0),s)
goto B
j:Fn38023(m,v)
a=m.M
*_i32(a,uint32(l0)+696)=0
goto k
l:Fn38023(m,w)
a=m.M
goto m
n:Fn38023(m,x)
a=m.M
goto o
}
func Fn36883(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aU,b,i,aV,j,aW,k,aX,l,aY,n,aZ,aN,aO,a0,a1 int32
var a2,a3,a4,aP,aQ,o,a5,p,a6,q,a7,r,a8,s,a9,aR int32
var aS,aT,ba,bb,bc,bd,be,t,u,v,bf,w,x,c,bg,y int32
var z,bh,A,B,bi,C,D,E,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,F,G,H,bz,I,J,d,bA int32
var K,L,bB,N,O,bC,P,Q,R,bD,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,S,T,U,bT,V,W,e int32
var bU,X,Y,bV,Z,aa,bW,ab,ac,ad,bX,bY,bZ,b0,b1,b2 int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,ae,af,ag,cd,ah,ai int32
var f,ce,aj,ak,cf,al,am,cg,an,ao,ap,ch,ci,cj,ck,cl int32
var cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,aq,ar,as,cx,at int32
var au,g,cy,av,aw,cz,ax,ay,cA,az,aA,aB,cB,cC,cD,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,aC,aD,cR,aE int32
var aF,h,cS,aG,aH,cT,aI,aJ,cU,aK,aL,aM,cV,cW,cX,cY int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int64
var dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK int64
var dL,dM,dN,dO int64
aU=m.G0
b=aU-224
m.G0=b
i=l2+16
aV= *_i32(a,uint32(i))
j=l2- -64
aW= *_i32(a,uint32(j))
k=l2+80
aX= *_i32(a,uint32(k))
l=l2+32
aY= *_i32(a,uint32(l))
n=l2+48
aZ= *_i32(a,uint32(n))
aN=4
aO= *_i32(a,uint32(l1+aN))
a0= *_i32(a,uint32(l2+20))
a1= *_i32(a,uint32(l2+68))
a2= *_i32(a,uint32(l2+84))
a3= *_i32(a,uint32(l2+36))
a4= *_i32(a,uint32(l2+52))
aP=8
aQ= *_i32(a,uint32(l1+aP))
o=l2+24
a5= *_i32(a,uint32(o))
p=l2+72
a6= *_i32(a,uint32(p))
q=l2+88
a7= *_i32(a,uint32(q))
r=l2+40
a8= *_i32(a,uint32(r))
s=l2+56
a9= *_i32(a,uint32(s))
aR= *_i32(a,uint32(l1))
aS=12
aT= *_i32(a,uint32(l1+aS))
ba= *_i32(a,uint32(l2+44))
bb= *_i32(a,uint32(l2+60))
bc= *_i32(a,uint32(l2+28))
bd= *_i32(a,uint32(l2+92))
be= *_i32(a,uint32(l2+76))
*_i32(a,uint32(l0+aS))=aT^(ba&bb^(bc^(bd^be)))
*_i32(a,uint32(l0+aP))=aQ^(a8&a9^(a5^(a6^a7)))
*_i32(a,uint32(l0+aN))=aO^(a3&a4^(a0^(a1^a2)))
*_i32(a,uint32(l0))=aR^(aY&aZ^(aV^(aW^aX)))
df= *_i64(a,uint32(q))
*_i64(a,uint32(b)+216)=df
dg= *_i64(a,uint32(k))
*_i64(a,uint32(b)+208)=dg
dh= *_i64(a,uint32(j))
*_i64(a,uint32(b)+176)=dh
di= *_i64(a,uint32(p))
*_i64(a,uint32(b)+184)=di
dj= *_i64(a,uint32(k))
*_i64(a,uint32(b)+160)=dj
dk= *_i64(a,uint32(q))
*_i64(a,uint32(b)+168)=dk
t=b+192
u=b+176
v=b+160
bf= *_i32(a,uint32(v))
w= *_i32(a,uint32(u)+12)
x=22
c=1020
bg= *_i32(a,uint32(int32(uint32(w)>>(uint(x)%32))&c)+uint32(_consts[128]))
y= *_i32(a,uint32(u)+8)
z=14
bh= *_i32(a,uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[129]))
A= *_i32(a,uint32(u)+4)
B=6
bi= *_i32(a,uint32(int32(uint32(A)>>(uint(B)%32))&c)+uint32(_consts[130]))
C= *_i32(a,uint32(u))
D=255
E=2
bj= *_i32(a,uint32(C&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t))=bf^(bg^(bh^(bi^bj)))
bk= *_i32(a,uint32(v)+4)
bl= *_i32(a,uint32(int32(uint32(C)>>(uint(x)%32))&c)+uint32(_consts[128]))
bm= *_i32(a,uint32(int32(uint32(w)>>(uint(z)%32))&c)+uint32(_consts[129]))
bn= *_i32(a,uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[130]))
bo= *_i32(a,uint32(A&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t)+4)=bk^(bl^(bm^(bn^bo)))
bp= *_i32(a,uint32(v)+8)
bq= *_i32(a,uint32(int32(uint32(A)>>(uint(x)%32))&c)+uint32(_consts[128]))
br= *_i32(a,uint32(int32(uint32(C)>>(uint(z)%32))&c)+uint32(_consts[129]))
bs= *_i32(a,uint32(int32(uint32(w)>>(uint(B)%32))&c)+uint32(_consts[130]))
bt= *_i32(a,uint32(y&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t)+8)=bp^(bq^(br^(bs^bt)))
bu= *_i32(a,uint32(v)+12)
bv= *_i32(a,uint32(int32(uint32(y)>>(uint(x)%32))&c)+uint32(_consts[128]))
bw= *_i32(a,uint32(int32(uint32(A)>>(uint(z)%32))&c)+uint32(_consts[129]))
bx= *_i32(a,uint32(int32(uint32(C)>>(uint(B)%32))&c)+uint32(_consts[130]))
by= *_i32(a,uint32(w&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t)+12)=bu^(bv^(bw^(bx^by)))
dl= *_i64(a,uint32(b)+200)
*_i64(a,uint32(q))=dl
dm= *_i64(a,uint32(b)+192)
*_i64(a,uint32(k))=dm
dn= *_i64(a,uint32(n))
*_i64(a,uint32(b)+144)=dn
do= *_i64(a,uint32(s))
*_i64(a,uint32(b)+152)=do
dp= *_i64(a,uint32(j))
*_i64(a,uint32(b)+128)=dp
dq= *_i64(a,uint32(p))
*_i64(a,uint32(b)+136)=dq
F=b+192
G=b+144
H=b+128
bz= *_i32(a,uint32(H))
I= *_i32(a,uint32(G)+12)
J=22
d=1020
bA= *_i32(a,uint32(int32(uint32(I)>>(uint(J)%32))&d)+uint32(_consts[128]))
K= *_i32(a,uint32(G)+8)
L=14
bB= *_i32(a,uint32(int32(uint32(K)>>(uint(L)%32))&d)+uint32(_consts[129]))
N= *_i32(a,uint32(G)+4)
O=6
bC= *_i32(a,uint32(int32(uint32(N)>>(uint(O)%32))&d)+uint32(_consts[130]))
P= *_i32(a,uint32(G))
Q=255
R=2
bD= *_i32(a,uint32(P&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F))=bz^(bA^(bB^(bC^bD)))
bE= *_i32(a,uint32(H)+4)
bF= *_i32(a,uint32(int32(uint32(P)>>(uint(J)%32))&d)+uint32(_consts[128]))
bG= *_i32(a,uint32(int32(uint32(I)>>(uint(L)%32))&d)+uint32(_consts[129]))
bH= *_i32(a,uint32(int32(uint32(K)>>(uint(O)%32))&d)+uint32(_consts[130]))
bI= *_i32(a,uint32(N&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F)+4)=bE^(bF^(bG^(bH^bI)))
bJ= *_i32(a,uint32(H)+8)
bK= *_i32(a,uint32(int32(uint32(N)>>(uint(J)%32))&d)+uint32(_consts[128]))
bL= *_i32(a,uint32(int32(uint32(P)>>(uint(L)%32))&d)+uint32(_consts[129]))
bM= *_i32(a,uint32(int32(uint32(I)>>(uint(O)%32))&d)+uint32(_consts[130]))
bN= *_i32(a,uint32(K&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F)+8)=bJ^(bK^(bL^(bM^bN)))
bO= *_i32(a,uint32(H)+12)
bP= *_i32(a,uint32(int32(uint32(K)>>(uint(J)%32))&d)+uint32(_consts[128]))
bQ= *_i32(a,uint32(int32(uint32(N)>>(uint(L)%32))&d)+uint32(_consts[129]))
bR= *_i32(a,uint32(int32(uint32(P)>>(uint(O)%32))&d)+uint32(_consts[130]))
bS= *_i32(a,uint32(I&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F)+12)=bO^(bP^(bQ^(bR^bS)))
dr= *_i64(a,uint32(b)+200)
*_i64(a,uint32(p))=dr
ds= *_i64(a,uint32(b)+192)
*_i64(a,uint32(j))=ds
dt= *_i64(a,uint32(l))
*_i64(a,uint32(b)+112)=dt
du= *_i64(a,uint32(r))
*_i64(a,uint32(b)+120)=du
dv= *_i64(a,uint32(n))
*_i64(a,uint32(b)+96)=dv
dw= *_i64(a,uint32(s))
*_i64(a,uint32(b)+104)=dw
S=b+192
T=b+112
U=b+96
bT= *_i32(a,uint32(U))
V= *_i32(a,uint32(T)+12)
W=22
e=1020
bU= *_i32(a,uint32(int32(uint32(V)>>(uint(W)%32))&e)+uint32(_consts[128]))
X= *_i32(a,uint32(T)+8)
Y=14
bV= *_i32(a,uint32(int32(uint32(X)>>(uint(Y)%32))&e)+uint32(_consts[129]))
Z= *_i32(a,uint32(T)+4)
aa=6
bW= *_i32(a,uint32(int32(uint32(Z)>>(uint(aa)%32))&e)+uint32(_consts[130]))
ab= *_i32(a,uint32(T))
ac=255
ad=2
bX= *_i32(a,uint32(ab&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S))=bT^(bU^(bV^(bW^bX)))
bY= *_i32(a,uint32(U)+4)
bZ= *_i32(a,uint32(int32(uint32(ab)>>(uint(W)%32))&e)+uint32(_consts[128]))
b0= *_i32(a,uint32(int32(uint32(V)>>(uint(Y)%32))&e)+uint32(_consts[129]))
b1= *_i32(a,uint32(int32(uint32(X)>>(uint(aa)%32))&e)+uint32(_consts[130]))
b2= *_i32(a,uint32(Z&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S)+4)=bY^(bZ^(b0^(b1^b2)))
b3= *_i32(a,uint32(U)+8)
b4= *_i32(a,uint32(int32(uint32(Z)>>(uint(W)%32))&e)+uint32(_consts[128]))
b5= *_i32(a,uint32(int32(uint32(ab)>>(uint(Y)%32))&e)+uint32(_consts[129]))
b6= *_i32(a,uint32(int32(uint32(V)>>(uint(aa)%32))&e)+uint32(_consts[130]))
b7= *_i32(a,uint32(X&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S)+8)=b3^(b4^(b5^(b6^b7)))
b8= *_i32(a,uint32(U)+12)
b9= *_i32(a,uint32(int32(uint32(X)>>(uint(W)%32))&e)+uint32(_consts[128]))
ca= *_i32(a,uint32(int32(uint32(Z)>>(uint(Y)%32))&e)+uint32(_consts[129]))
cb= *_i32(a,uint32(int32(uint32(ab)>>(uint(aa)%32))&e)+uint32(_consts[130]))
cc= *_i32(a,uint32(V&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S)+12)=b8^(b9^(ca^(cb^cc)))
dx= *_i64(a,uint32(b)+200)
*_i64(a,uint32(s))=dx
dy= *_i64(a,uint32(b)+192)
*_i64(a,uint32(n))=dy
dz= *_i64(a,uint32(i))
*_i64(a,uint32(b)+80)=dz
dA= *_i64(a,uint32(o))
*_i64(a,uint32(b)+88)=dA
dB= *_i64(a,uint32(l))
*_i64(a,uint32(b)+64)=dB
dC= *_i64(a,uint32(r))
*_i64(a,uint32(b)+72)=dC
ae=b+192
af=b+80
ag=b- -64
cd= *_i32(a,uint32(ag))
ah= *_i32(a,uint32(af)+12)
ai=22
f=1020
ce= *_i32(a,uint32(int32(uint32(ah)>>(uint(ai)%32))&f)+uint32(_consts[128]))
aj= *_i32(a,uint32(af)+8)
ak=14
cf= *_i32(a,uint32(int32(uint32(aj)>>(uint(ak)%32))&f)+uint32(_consts[129]))
al= *_i32(a,uint32(af)+4)
am=6
cg= *_i32(a,uint32(int32(uint32(al)>>(uint(am)%32))&f)+uint32(_consts[130]))
an= *_i32(a,uint32(af))
ao=255
ap=2
ch= *_i32(a,uint32(an&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae))=cd^(ce^(cf^(cg^ch)))
ci= *_i32(a,uint32(ag)+4)
cj= *_i32(a,uint32(int32(uint32(an)>>(uint(ai)%32))&f)+uint32(_consts[128]))
ck= *_i32(a,uint32(int32(uint32(ah)>>(uint(ak)%32))&f)+uint32(_consts[129]))
cl= *_i32(a,uint32(int32(uint32(aj)>>(uint(am)%32))&f)+uint32(_consts[130]))
cm= *_i32(a,uint32(al&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae)+4)=ci^(cj^(ck^(cl^cm)))
cn= *_i32(a,uint32(ag)+8)
co= *_i32(a,uint32(int32(uint32(al)>>(uint(ai)%32))&f)+uint32(_consts[128]))
cp= *_i32(a,uint32(int32(uint32(an)>>(uint(ak)%32))&f)+uint32(_consts[129]))
cq= *_i32(a,uint32(int32(uint32(ah)>>(uint(am)%32))&f)+uint32(_consts[130]))
cr= *_i32(a,uint32(aj&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae)+8)=cn^(co^(cp^(cq^cr)))
cs= *_i32(a,uint32(ag)+12)
ct= *_i32(a,uint32(int32(uint32(aj)>>(uint(ai)%32))&f)+uint32(_consts[128]))
cu= *_i32(a,uint32(int32(uint32(al)>>(uint(ak)%32))&f)+uint32(_consts[129]))
cv= *_i32(a,uint32(int32(uint32(an)>>(uint(am)%32))&f)+uint32(_consts[130]))
cw= *_i32(a,uint32(ah&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae)+12)=cs^(ct^(cu^(cv^cw)))
dD= *_i64(a,uint32(b)+200)
*_i64(a,uint32(r))=dD
dE= *_i64(a,uint32(b)+192)
*_i64(a,uint32(l))=dE
dF= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+48)=dF
dG= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+56)=dG
dH= *_i64(a,uint32(i))
*_i64(a,uint32(b)+32)=dH
dI= *_i64(a,uint32(o))
*_i64(a,uint32(b)+40)=dI
aq=b+192
ar=b+48
as=b+32
cx= *_i32(a,uint32(as))
at= *_i32(a,uint32(ar)+12)
au=22
g=1020
cy= *_i32(a,uint32(int32(uint32(at)>>(uint(au)%32))&g)+uint32(_consts[128]))
av= *_i32(a,uint32(ar)+8)
aw=14
cz= *_i32(a,uint32(int32(uint32(av)>>(uint(aw)%32))&g)+uint32(_consts[129]))
ax= *_i32(a,uint32(ar)+4)
ay=6
cA= *_i32(a,uint32(int32(uint32(ax)>>(uint(ay)%32))&g)+uint32(_consts[130]))
az= *_i32(a,uint32(ar))
aA=255
aB=2
cB= *_i32(a,uint32(az&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq))=cx^(cy^(cz^(cA^cB)))
cC= *_i32(a,uint32(as)+4)
cD= *_i32(a,uint32(int32(uint32(az)>>(uint(au)%32))&g)+uint32(_consts[128]))
cE= *_i32(a,uint32(int32(uint32(at)>>(uint(aw)%32))&g)+uint32(_consts[129]))
cF= *_i32(a,uint32(int32(uint32(av)>>(uint(ay)%32))&g)+uint32(_consts[130]))
cG= *_i32(a,uint32(ax&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq)+4)=cC^(cD^(cE^(cF^cG)))
cH= *_i32(a,uint32(as)+8)
cI= *_i32(a,uint32(int32(uint32(ax)>>(uint(au)%32))&g)+uint32(_consts[128]))
cJ= *_i32(a,uint32(int32(uint32(az)>>(uint(aw)%32))&g)+uint32(_consts[129]))
cK= *_i32(a,uint32(int32(uint32(at)>>(uint(ay)%32))&g)+uint32(_consts[130]))
cL= *_i32(a,uint32(av&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq)+8)=cH^(cI^(cJ^(cK^cL)))
cM= *_i32(a,uint32(as)+12)
cN= *_i32(a,uint32(int32(uint32(av)>>(uint(au)%32))&g)+uint32(_consts[128]))
cO= *_i32(a,uint32(int32(uint32(ax)>>(uint(aw)%32))&g)+uint32(_consts[129]))
cP= *_i32(a,uint32(int32(uint32(az)>>(uint(ay)%32))&g)+uint32(_consts[130]))
cQ= *_i32(a,uint32(at&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq)+12)=cM^(cN^(cO^(cP^cQ)))
dJ= *_i64(a,uint32(b)+200)
*_i64(a,uint32(o))=dJ
dK= *_i64(a,uint32(b)+192)
*_i64(a,uint32(i))=dK
dL= *_i64(a,uint32(b)+208)
*_i64(a,uint32(b)+16)=dL
dM= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+24)=dM
dN= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=dN
dO= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=dO
aC=b+192
aD=b+16
cR= *_i32(a,uint32(b))
aE= *_i32(a,uint32(aD)+12)
aF=22
h=1020
cS= *_i32(a,uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[128]))
aG= *_i32(a,uint32(aD)+8)
aH=14
cT= *_i32(a,uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[129]))
aI= *_i32(a,uint32(aD)+4)
aJ=6
cU= *_i32(a,uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
aK= *_i32(a,uint32(aD))
aL=255
aM=2
cV= *_i32(a,uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC))=cR^(cS^(cT^(cU^cV)))
cW= *_i32(a,uint32(b)+4)
cX= *_i32(a,uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[128]))
cY= *_i32(a,uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[129]))
cZ= *_i32(a,uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
c0= *_i32(a,uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC)+4)=cW^(cX^(cY^(cZ^c0)))
c1= *_i32(a,uint32(b)+8)
c2= *_i32(a,uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[128]))
c3= *_i32(a,uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[129]))
c4= *_i32(a,uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
c5= *_i32(a,uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC)+8)=c1^(c2^(c3^(c4^c5)))
c6= *_i32(a,uint32(b)+12)
c7= *_i32(a,uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[128]))
c8= *_i32(a,uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[129]))
c9= *_i32(a,uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
da= *_i32(a,uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC)+12)=c6^(c7^(c8^(c9^da)))
db= *_i32(a,uint32(b)+204)
*_i32(a,uint32(l2)+12)=aT^db
dc= *_i32(a,uint32(b)+200)
*_i32(a,uint32(l2)+8)=aQ^dc
dd= *_i32(a,uint32(b)+196)
*_i32(a,uint32(l2)+4)=aO^dd
de= *_i32(a,uint32(b)+192)
*_i32(a,uint32(l2))=aR^de
m.G0=b+224
return
}
func Fn36886(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aU,b,i,aV,j,aW,k,aX,l,aY,n,aZ,a0,a1,a2,aN int32
var a3,a4,a5,o,a6,p,a7,q,a8,aO,a9,r,ba,s,bb,bc int32
var aP,bd,be,bf,bg,bh,bi,aQ,aR,aS,aT,t,u,v,bj,w int32
var x,c,bk,y,z,bl,A,B,bm,C,D,E,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,F,G,H,bD int32
var I,J,d,bE,K,L,bF,N,O,bG,P,Q,R,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,S,T,U int32
var bX,V,W,e,bY,X,Y,bZ,Z,aa,b0,ab,ac,ad,b1,b2 int32
var b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ae,af int32
var ag,ch,ah,ai,f,ci,aj,ak,cj,al,am,ck,an,ao,ap,cl int32
var cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,aq int32
var ar,as,cB,at,au,g,cC,av,aw,cD,ax,ay,cE,az,aA,aB int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU int32
var aC,aD,cV,aE,aF,h,cW,aG,aH,cX,aI,aJ,cY,aK,aL,aM int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,dh,di int32
var dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,dv,dw,dx,dy int64
var dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,dM,dN,dO int64
var dP,dQ,dR,dS int64
aU=m.G0
b=aU-224
m.G0=b
i=l2+16
aV= *_i32(a,uint32(i))
j=l2- -64
aW= *_i32(a,uint32(j))
k=l2+80
aX= *_i32(a,uint32(k))
l=l2+32
aY= *_i32(a,uint32(l))
n=l2+48
aZ= *_i32(a,uint32(n))
a0= *_i32(a,uint32(l2+20))
a1= *_i32(a,uint32(l2+68))
a2= *_i32(a,uint32(l2+84))
aN=4
a3= *_i32(a,uint32(l1+aN))
a4= *_i32(a,uint32(l2+36))
a5= *_i32(a,uint32(l2+52))
o=l2+24
a6= *_i32(a,uint32(o))
p=l2+72
a7= *_i32(a,uint32(p))
q=l2+88
a8= *_i32(a,uint32(q))
aO=8
a9= *_i32(a,uint32(l1+aO))
r=l2+40
ba= *_i32(a,uint32(r))
s=l2+56
bb= *_i32(a,uint32(s))
bc= *_i32(a,uint32(l1))
aP=12
bd= *_i32(a,uint32(l2+44))
be= *_i32(a,uint32(l2+60))
bf= *_i32(a,uint32(l2+28))
bg= *_i32(a,uint32(l2+76))
bh= *_i32(a,uint32(l2+92))
bi= *_i32(a,uint32(l1+aP))
aQ=bd&be^(bf^(bg^(bh^bi)))
*_i32(a,uint32(l0+aP))=aQ
aR=ba&bb^(a6^(a7^(a8^a9)))
*_i32(a,uint32(l0+aO))=aR
aS=a4&a5^(a0^(a1^(a2^a3)))
*_i32(a,uint32(l0+aN))=aS
aT=aY&aZ^(aV^(aW^(aX^bc)))
*_i32(a,uint32(l0))=aT
dj= *_i64(a,uint32(q))
*_i64(a,uint32(b)+216)=dj
dk= *_i64(a,uint32(k))
*_i64(a,uint32(b)+208)=dk
dl= *_i64(a,uint32(j))
*_i64(a,uint32(b)+176)=dl
dm= *_i64(a,uint32(p))
*_i64(a,uint32(b)+184)=dm
dn= *_i64(a,uint32(k))
*_i64(a,uint32(b)+160)=dn
do= *_i64(a,uint32(q))
*_i64(a,uint32(b)+168)=do
t=b+192
u=b+176
v=b+160
bj= *_i32(a,uint32(v))
w= *_i32(a,uint32(u)+12)
x=22
c=1020
bk= *_i32(a,uint32(int32(uint32(w)>>(uint(x)%32))&c)+uint32(_consts[128]))
y= *_i32(a,uint32(u)+8)
z=14
bl= *_i32(a,uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[129]))
A= *_i32(a,uint32(u)+4)
B=6
bm= *_i32(a,uint32(int32(uint32(A)>>(uint(B)%32))&c)+uint32(_consts[130]))
C= *_i32(a,uint32(u))
D=255
E=2
bn= *_i32(a,uint32(C&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t))=bj^(bk^(bl^(bm^bn)))
bo= *_i32(a,uint32(v)+4)
bp= *_i32(a,uint32(int32(uint32(C)>>(uint(x)%32))&c)+uint32(_consts[128]))
bq= *_i32(a,uint32(int32(uint32(w)>>(uint(z)%32))&c)+uint32(_consts[129]))
br= *_i32(a,uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[130]))
bs= *_i32(a,uint32(A&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t)+4)=bo^(bp^(bq^(br^bs)))
bt= *_i32(a,uint32(v)+8)
bu= *_i32(a,uint32(int32(uint32(A)>>(uint(x)%32))&c)+uint32(_consts[128]))
bv= *_i32(a,uint32(int32(uint32(C)>>(uint(z)%32))&c)+uint32(_consts[129]))
bw= *_i32(a,uint32(int32(uint32(w)>>(uint(B)%32))&c)+uint32(_consts[130]))
bx= *_i32(a,uint32(y&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t)+8)=bt^(bu^(bv^(bw^bx)))
by= *_i32(a,uint32(v)+12)
bz= *_i32(a,uint32(int32(uint32(y)>>(uint(x)%32))&c)+uint32(_consts[128]))
bA= *_i32(a,uint32(int32(uint32(A)>>(uint(z)%32))&c)+uint32(_consts[129]))
bB= *_i32(a,uint32(int32(uint32(C)>>(uint(B)%32))&c)+uint32(_consts[130]))
bC= *_i32(a,uint32(w&D<<(uint(E)%32))+uint32(_consts[131]))
*_i32(a,uint32(t)+12)=by^(bz^(bA^(bB^bC)))
dp= *_i64(a,uint32(b)+200)
*_i64(a,uint32(q))=dp
dq= *_i64(a,uint32(b)+192)
*_i64(a,uint32(k))=dq
dr= *_i64(a,uint32(n))
*_i64(a,uint32(b)+144)=dr
ds= *_i64(a,uint32(s))
*_i64(a,uint32(b)+152)=ds
dt= *_i64(a,uint32(j))
*_i64(a,uint32(b)+128)=dt
du= *_i64(a,uint32(p))
*_i64(a,uint32(b)+136)=du
F=b+192
G=b+144
H=b+128
bD= *_i32(a,uint32(H))
I= *_i32(a,uint32(G)+12)
J=22
d=1020
bE= *_i32(a,uint32(int32(uint32(I)>>(uint(J)%32))&d)+uint32(_consts[128]))
K= *_i32(a,uint32(G)+8)
L=14
bF= *_i32(a,uint32(int32(uint32(K)>>(uint(L)%32))&d)+uint32(_consts[129]))
N= *_i32(a,uint32(G)+4)
O=6
bG= *_i32(a,uint32(int32(uint32(N)>>(uint(O)%32))&d)+uint32(_consts[130]))
P= *_i32(a,uint32(G))
Q=255
R=2
bH= *_i32(a,uint32(P&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F))=bD^(bE^(bF^(bG^bH)))
bI= *_i32(a,uint32(H)+4)
bJ= *_i32(a,uint32(int32(uint32(P)>>(uint(J)%32))&d)+uint32(_consts[128]))
bK= *_i32(a,uint32(int32(uint32(I)>>(uint(L)%32))&d)+uint32(_consts[129]))
bL= *_i32(a,uint32(int32(uint32(K)>>(uint(O)%32))&d)+uint32(_consts[130]))
bM= *_i32(a,uint32(N&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F)+4)=bI^(bJ^(bK^(bL^bM)))
bN= *_i32(a,uint32(H)+8)
bO= *_i32(a,uint32(int32(uint32(N)>>(uint(J)%32))&d)+uint32(_consts[128]))
bP= *_i32(a,uint32(int32(uint32(P)>>(uint(L)%32))&d)+uint32(_consts[129]))
bQ= *_i32(a,uint32(int32(uint32(I)>>(uint(O)%32))&d)+uint32(_consts[130]))
bR= *_i32(a,uint32(K&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F)+8)=bN^(bO^(bP^(bQ^bR)))
bS= *_i32(a,uint32(H)+12)
bT= *_i32(a,uint32(int32(uint32(K)>>(uint(J)%32))&d)+uint32(_consts[128]))
bU= *_i32(a,uint32(int32(uint32(N)>>(uint(L)%32))&d)+uint32(_consts[129]))
bV= *_i32(a,uint32(int32(uint32(P)>>(uint(O)%32))&d)+uint32(_consts[130]))
bW= *_i32(a,uint32(I&Q<<(uint(R)%32))+uint32(_consts[131]))
*_i32(a,uint32(F)+12)=bS^(bT^(bU^(bV^bW)))
dv= *_i64(a,uint32(b)+200)
*_i64(a,uint32(p))=dv
dw= *_i64(a,uint32(b)+192)
*_i64(a,uint32(j))=dw
dx= *_i64(a,uint32(l))
*_i64(a,uint32(b)+112)=dx
dy= *_i64(a,uint32(r))
*_i64(a,uint32(b)+120)=dy
dz= *_i64(a,uint32(n))
*_i64(a,uint32(b)+96)=dz
dA= *_i64(a,uint32(s))
*_i64(a,uint32(b)+104)=dA
S=b+192
T=b+112
U=b+96
bX= *_i32(a,uint32(U))
V= *_i32(a,uint32(T)+12)
W=22
e=1020
bY= *_i32(a,uint32(int32(uint32(V)>>(uint(W)%32))&e)+uint32(_consts[128]))
X= *_i32(a,uint32(T)+8)
Y=14
bZ= *_i32(a,uint32(int32(uint32(X)>>(uint(Y)%32))&e)+uint32(_consts[129]))
Z= *_i32(a,uint32(T)+4)
aa=6
b0= *_i32(a,uint32(int32(uint32(Z)>>(uint(aa)%32))&e)+uint32(_consts[130]))
ab= *_i32(a,uint32(T))
ac=255
ad=2
b1= *_i32(a,uint32(ab&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S))=bX^(bY^(bZ^(b0^b1)))
b2= *_i32(a,uint32(U)+4)
b3= *_i32(a,uint32(int32(uint32(ab)>>(uint(W)%32))&e)+uint32(_consts[128]))
b4= *_i32(a,uint32(int32(uint32(V)>>(uint(Y)%32))&e)+uint32(_consts[129]))
b5= *_i32(a,uint32(int32(uint32(X)>>(uint(aa)%32))&e)+uint32(_consts[130]))
b6= *_i32(a,uint32(Z&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S)+4)=b2^(b3^(b4^(b5^b6)))
b7= *_i32(a,uint32(U)+8)
b8= *_i32(a,uint32(int32(uint32(Z)>>(uint(W)%32))&e)+uint32(_consts[128]))
b9= *_i32(a,uint32(int32(uint32(ab)>>(uint(Y)%32))&e)+uint32(_consts[129]))
ca= *_i32(a,uint32(int32(uint32(V)>>(uint(aa)%32))&e)+uint32(_consts[130]))
cb= *_i32(a,uint32(X&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S)+8)=b7^(b8^(b9^(ca^cb)))
cc= *_i32(a,uint32(U)+12)
cd= *_i32(a,uint32(int32(uint32(X)>>(uint(W)%32))&e)+uint32(_consts[128]))
ce= *_i32(a,uint32(int32(uint32(Z)>>(uint(Y)%32))&e)+uint32(_consts[129]))
cf= *_i32(a,uint32(int32(uint32(ab)>>(uint(aa)%32))&e)+uint32(_consts[130]))
cg= *_i32(a,uint32(V&ac<<(uint(ad)%32))+uint32(_consts[131]))
*_i32(a,uint32(S)+12)=cc^(cd^(ce^(cf^cg)))
dB= *_i64(a,uint32(b)+200)
*_i64(a,uint32(s))=dB
dC= *_i64(a,uint32(b)+192)
*_i64(a,uint32(n))=dC
dD= *_i64(a,uint32(i))
*_i64(a,uint32(b)+80)=dD
dE= *_i64(a,uint32(o))
*_i64(a,uint32(b)+88)=dE
dF= *_i64(a,uint32(l))
*_i64(a,uint32(b)+64)=dF
dG= *_i64(a,uint32(r))
*_i64(a,uint32(b)+72)=dG
ae=b+192
af=b+80
ag=b- -64
ch= *_i32(a,uint32(ag))
ah= *_i32(a,uint32(af)+12)
ai=22
f=1020
ci= *_i32(a,uint32(int32(uint32(ah)>>(uint(ai)%32))&f)+uint32(_consts[128]))
aj= *_i32(a,uint32(af)+8)
ak=14
cj= *_i32(a,uint32(int32(uint32(aj)>>(uint(ak)%32))&f)+uint32(_consts[129]))
al= *_i32(a,uint32(af)+4)
am=6
ck= *_i32(a,uint32(int32(uint32(al)>>(uint(am)%32))&f)+uint32(_consts[130]))
an= *_i32(a,uint32(af))
ao=255
ap=2
cl= *_i32(a,uint32(an&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae))=ch^(ci^(cj^(ck^cl)))
cm= *_i32(a,uint32(ag)+4)
cn= *_i32(a,uint32(int32(uint32(an)>>(uint(ai)%32))&f)+uint32(_consts[128]))
co= *_i32(a,uint32(int32(uint32(ah)>>(uint(ak)%32))&f)+uint32(_consts[129]))
cp= *_i32(a,uint32(int32(uint32(aj)>>(uint(am)%32))&f)+uint32(_consts[130]))
cq= *_i32(a,uint32(al&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae)+4)=cm^(cn^(co^(cp^cq)))
cr= *_i32(a,uint32(ag)+8)
cs= *_i32(a,uint32(int32(uint32(al)>>(uint(ai)%32))&f)+uint32(_consts[128]))
ct= *_i32(a,uint32(int32(uint32(an)>>(uint(ak)%32))&f)+uint32(_consts[129]))
cu= *_i32(a,uint32(int32(uint32(ah)>>(uint(am)%32))&f)+uint32(_consts[130]))
cv= *_i32(a,uint32(aj&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae)+8)=cr^(cs^(ct^(cu^cv)))
cw= *_i32(a,uint32(ag)+12)
cx= *_i32(a,uint32(int32(uint32(aj)>>(uint(ai)%32))&f)+uint32(_consts[128]))
cy= *_i32(a,uint32(int32(uint32(al)>>(uint(ak)%32))&f)+uint32(_consts[129]))
cz= *_i32(a,uint32(int32(uint32(an)>>(uint(am)%32))&f)+uint32(_consts[130]))
cA= *_i32(a,uint32(ah&ao<<(uint(ap)%32))+uint32(_consts[131]))
*_i32(a,uint32(ae)+12)=cw^(cx^(cy^(cz^cA)))
dH= *_i64(a,uint32(b)+200)
*_i64(a,uint32(r))=dH
dI= *_i64(a,uint32(b)+192)
*_i64(a,uint32(l))=dI
dJ= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+48)=dJ
dK= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+56)=dK
dL= *_i64(a,uint32(i))
*_i64(a,uint32(b)+32)=dL
dM= *_i64(a,uint32(o))
*_i64(a,uint32(b)+40)=dM
aq=b+192
ar=b+48
as=b+32
cB= *_i32(a,uint32(as))
at= *_i32(a,uint32(ar)+12)
au=22
g=1020
cC= *_i32(a,uint32(int32(uint32(at)>>(uint(au)%32))&g)+uint32(_consts[128]))
av= *_i32(a,uint32(ar)+8)
aw=14
cD= *_i32(a,uint32(int32(uint32(av)>>(uint(aw)%32))&g)+uint32(_consts[129]))
ax= *_i32(a,uint32(ar)+4)
ay=6
cE= *_i32(a,uint32(int32(uint32(ax)>>(uint(ay)%32))&g)+uint32(_consts[130]))
az= *_i32(a,uint32(ar))
aA=255
aB=2
cF= *_i32(a,uint32(az&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq))=cB^(cC^(cD^(cE^cF)))
cG= *_i32(a,uint32(as)+4)
cH= *_i32(a,uint32(int32(uint32(az)>>(uint(au)%32))&g)+uint32(_consts[128]))
cI= *_i32(a,uint32(int32(uint32(at)>>(uint(aw)%32))&g)+uint32(_consts[129]))
cJ= *_i32(a,uint32(int32(uint32(av)>>(uint(ay)%32))&g)+uint32(_consts[130]))
cK= *_i32(a,uint32(ax&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq)+4)=cG^(cH^(cI^(cJ^cK)))
cL= *_i32(a,uint32(as)+8)
cM= *_i32(a,uint32(int32(uint32(ax)>>(uint(au)%32))&g)+uint32(_consts[128]))
cN= *_i32(a,uint32(int32(uint32(az)>>(uint(aw)%32))&g)+uint32(_consts[129]))
cO= *_i32(a,uint32(int32(uint32(at)>>(uint(ay)%32))&g)+uint32(_consts[130]))
cP= *_i32(a,uint32(av&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq)+8)=cL^(cM^(cN^(cO^cP)))
cQ= *_i32(a,uint32(as)+12)
cR= *_i32(a,uint32(int32(uint32(av)>>(uint(au)%32))&g)+uint32(_consts[128]))
cS= *_i32(a,uint32(int32(uint32(ax)>>(uint(aw)%32))&g)+uint32(_consts[129]))
cT= *_i32(a,uint32(int32(uint32(az)>>(uint(ay)%32))&g)+uint32(_consts[130]))
cU= *_i32(a,uint32(at&aA<<(uint(aB)%32))+uint32(_consts[131]))
*_i32(a,uint32(aq)+12)=cQ^(cR^(cS^(cT^cU)))
dN= *_i64(a,uint32(b)+200)
*_i64(a,uint32(o))=dN
dO= *_i64(a,uint32(b)+192)
*_i64(a,uint32(i))=dO
dP= *_i64(a,uint32(b)+208)
*_i64(a,uint32(b)+16)=dP
dQ= *_i64(a,uint32(b)+216)
*_i64(a,uint32(b)+24)=dQ
dR= *_i64(a,uint32(l2))
*_i64(a,uint32(b))=dR
dS= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(b)+8)=dS
aC=b+192
aD=b+16
cV= *_i32(a,uint32(b))
aE= *_i32(a,uint32(aD)+12)
aF=22
h=1020
cW= *_i32(a,uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[128]))
aG= *_i32(a,uint32(aD)+8)
aH=14
cX= *_i32(a,uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[129]))
aI= *_i32(a,uint32(aD)+4)
aJ=6
cY= *_i32(a,uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
aK= *_i32(a,uint32(aD))
aL=255
aM=2
cZ= *_i32(a,uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC))=cV^(cW^(cX^(cY^cZ)))
c0= *_i32(a,uint32(b)+4)
c1= *_i32(a,uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[128]))
c2= *_i32(a,uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[129]))
c3= *_i32(a,uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
c4= *_i32(a,uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC)+4)=c0^(c1^(c2^(c3^c4)))
c5= *_i32(a,uint32(b)+8)
c6= *_i32(a,uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[128]))
c7= *_i32(a,uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[129]))
c8= *_i32(a,uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
c9= *_i32(a,uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC)+8)=c5^(c6^(c7^(c8^c9)))
da= *_i32(a,uint32(b)+12)
db= *_i32(a,uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[128]))
dc= *_i32(a,uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[129]))
dd= *_i32(a,uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[130]))
de= *_i32(a,uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[131]))
*_i32(a,uint32(aC)+12)=da^(db^(dc^(dd^de)))
df= *_i32(a,uint32(b)+204)
*_i32(a,uint32(l2)+12)=df^aQ
dg= *_i32(a,uint32(b)+200)
*_i32(a,uint32(l2)+8)=dg^aR
dh= *_i32(a,uint32(b)+196)
*_i32(a,uint32(l2)+4)=dh^aS
di= *_i32(a,uint32(b)+192)
*_i32(a,uint32(l2))=di^aT
m.G0=b+224
return
}
func Fn36973(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var gO,b,by,n,cG,cH,cI,bz,cJ,bA,cK,cL,cM,cN,bB,bC int32
var cO,gP,e,bD,gQ,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var c0,bE,c1,bF,c2,c3,c4,c5,bG,bH,bI,c6,A,c7,c8,bJ int32
var c9,bK,da,db,dc,dd,bL,bM,de,df,B,dg,dh,bN,di,bO int32
var dj,dk,dl,dm,bP,bQ,dn,do,dp,dq,dr,ds,dt,du,dv,dw int32
var dx,dy,dz,bR,dA,dB,dC,bS,dD,dE,dF,bT,dG,bU,dH,dI int32
var bV,be,c,d,ak,bf,gR,bW,gS,bg,al,dJ,gT,bh,gU,am int32
var gV,an,bX,gW,dK,gX,dL,gY,dM,ao,gZ,bY,g0,bZ,g1,dN int32
var ap,b0,g2,g3,g4,aq,g5,g6,g7,ar,g8,g9,ha,as,hb,dO int32
var hc,hd,at,he,hf,hg,bi,hh,hi,hj,hk,dP,hl,f,b1,bj int32
var hm,hn,ho,hp,hq,hr,hs,ht,hu,hv,hw,hx,dQ,hy,b2,dR int32
var dS,b3,dT,dU,dV,b4,dW,dX,dY,b5,dZ,b6,d0,b7,b8,g int32
var h,au,b9,hz,d1,hA,ca,av,hB,cb,hC,bk,hD,aw,d2,hE int32
var hF,hG,ax,hH,d3,hI,d4,hJ,ay,d5,hK,hL,hM,az,hN,hO int32
var hP,aA,hQ,hR,hS,aB,hT,hU,hV,aC,hW,hX,hY,bl,hZ,h0 int32
var h1,h2,d6,h3,i,cc,bm,h4,h5,h6,h7,h8,h9,ia,ib,ic int32
var id,ie,ig,d7,ih,d8,d9,cd,ea,eb,ec,ce,ed,ee,ef,cf int32
var eg,cg,eh,ei,ch,ci,j,k,aD,cj,ii,ej,ij,ck,aE,ik int32
var cl,il,bn,im,aF,ek,in,io,ip,aG,iq,el,ir,em,is,aH int32
var en,it,iu,iv,aI,iw,ix,iy,aJ,iz,iA,iB,aK,iC,iD,iE int32
var aL,iF,iG,iH,bo,iI,iJ,iK,iL,iM,iN,l,iO,eo,iP,ep int32
var iQ,eq,iR,er,iS,es,iT,et,iU,eu,iV,ev,iW,ew,iX,ex int32
var iY,iZ,i0,i1,i2,i3,i4,i5,i6,i7,i8,i9,ja,jb,jc,jd int64
var je,jf,jg,jh,ji,jj,jk,jl,jm,ey,aM,ez,aN,eA,ab,eB int64
var aO,jn,eC,eD,eE,eF,aP,eG,jo,eH,eI,jp,eJ,eK,eL,eM int64
var eN,eO,eP,eQ,jq,jr,eR,eS,eT,eU,js,eV,eW,jt,ju,eX int64
var eY,jv,jw,bp,C,cm,D,ac,ad,o,K,p,L,bq,q,cn int64
var br,aQ,aR,co,eZ,N,e0,O,e1,aS,e2,aT,e3,e4,aU,jx int64
var e5,cp,cq,e6,e7,e8,e9,fa,fb,fc,jy,fd,fe,aV,jz,ff int64
var fg,jA,fh,fi,fj,jB,fk,fl,fm,jC,jD,fn,fo,jE,fp,fq int64
var jF,jG,E,cr,F,ae,af,r,P,s,Q,bs,t,cs,bt,aW int64
var aX,ct,fr,R,fs,S,ft,aY,fu,aZ,fv,fw,a0,jH,fx,cu int64
var cv,fy,fz,fA,fB,fC,fD,fE,jI,fF,fG,a1,jJ,fH,fI,jK int64
var fJ,fK,fL,jL,fM,fN,fO,jM,jN,fP,fQ,jO,fR,fS,jP,jQ int64
var G,cw,H,ag,ah,u,T,v,U,bu,w,cx,bv,a2,a3,cy int64
var fT,V,fU,W,fV,a4,fW,a5,fX,fY,a6,jR,fZ,cz,cA,f0 int64
var f1,f2,f3,f4,f5,f6,jS,f7,f8,a7,jT,f9,ga,jU,gb,gc int64
var gd,jV,ge,gf,gg,jW,jX,gh,gi,jY,gj,gk,jZ,j0,I,cB int64
var J,ai,aj,x,X,y,Y,bw,z,cC,bx,a8,a9,cD,gl,Z int64
var gm,aa,gn,ba,gp,bb,gq,gr,bc,j1,gs,cE,cF,gt,gu,gv int64
var gw,gx,gy,gz,j2,gA,gB,bd,j3,gC,gD,j4,gE,gF,gG,j5 int64
var gH,gI,gJ,j6,j7,gK,gL,j8,gM,gN,j9,ka int64
gO=m.G0
b=gO-320
m.G0=b
by=l0+40
iY=int64(*_u8(a,uint32(l1+31)))
iZ=int64(*_u8(a,uint32(l1+30)))
i0=int64(*_u8(a,uint32(l1+29)))
i1=int64(*_u8(a,uint32(l1+6)))
i2=int64(*_u8(a,uint32(l1+5)))
i3=int64(*_u8(a,uint32(l1+4)))
i4=int64(*_u8(a,uint32(l1+9)))
i5=int64(*_u8(a,uint32(l1+8)))
i6=int64(*_u8(a,uint32(l1+7)))
i7=int64(*_u8(a,uint32(l1+12)))
i8=int64(*_u8(a,uint32(l1+11)))
i9=int64(*_u8(a,uint32(l1+10)))
ja=int64(*_u8(a,uint32(l1+15)))
jb=int64(*_u8(a,uint32(l1+14)))
jc=int64(*_u8(a,uint32(l1+13)))
jd=int64(*_u8(a,uint32(l1+28)))
je=int64(*_u8(a,uint32(l1+27)))
jf=int64(*_u8(a,uint32(l1+26)))
jg=int64(*_u8(a,uint32(l1+25)))
jh=int64(*_u8(a,uint32(l1+24)))
ji=int64(*_u8(a,uint32(l1+23)))
jj=int64(*_u32(a,uint32(l1)))
jk=int64(*_u8(a,uint32(l1+21)))
jl=int64(*_u8(a,uint32(l1+20)))
jm=int64(*_u8(a,uint32(l1+22)))
ey=int64(*_u32(a,uint32(l1+16)))
aM=16777216
ez=ey+aM
aN=25
eA=jk<<15|jl<<7|jm<<23+int64(uint64(ez)>>(uint(aN)%64))
ab=33554432
eB=eA+ab
aO=4227858432
jn=eA-eB&aO
*_u32(a,uint32(l0+64))=uint32(jn)
eC=13
eD=5
eE=21
eF=jh<<(uint(eC)%64)|ji<<(uint(eD)%64)|jg<<(uint(eE)%64)
aP=26
eG=eF+aM
jo=eF+int64(uint64(eB)>>(uint(aP)%64))-eG&1040187392
*_u32(a,uint32(l0+68))=uint32(jo)
eH=je<<12|jf<<4|jd<<20+int64(uint64(eG)>>(uint(aN)%64))
eI=eH+ab
jp=eH-eI&aO
*_u32(a,uint32(l0+72))=uint32(jp)
eJ=10
eK=2
eL=18
eM=19
eN=i8<<11|i9<<3|i7<<(uint(eM)%64)
eO=eN+aM
eP=jb<<(uint(eJ)%64)|jc<<(uint(eK)%64)|ja<<(uint(eL)%64)+int64(uint64(eO)>>(uint(aN)%64))
eQ=eP+ab
jq=ey-ez&4261412864+int64(uint64(eQ)>>(uint(aP)%64))
*_u32(a,uint32(l0+60))=uint32(jq)
jr=eP-eQ&aO
*_u32(a,uint32(l0+56))=uint32(jr)
eR=i2<<14|i3<<6|i1<<22
eS=eR+aM
eT=i5<<(uint(eC)%64)|i6<<(uint(eD)%64)|i4<<(uint(eE)%64)+int64(uint64(eS)>>(uint(aN)%64))
eU=eT+ab
js=eT-eU&aO
*_u32(a,uint32(l0+48))=uint32(js)
eV=iY<<(uint(eL)%64)&33292288|(iZ<<(uint(eJ)%64)|i0<<(uint(eK)%64))
eW=eV+aM
jt=eV+int64(uint64(eI)>>(uint(aP)%64))-eW&ab
*_u32(a,uint32(l0+76))=uint32(jt)
ju=int64(uint64(eU)>>(uint(aP)%64))+eN-eO&234881024
*_u32(a,uint32(l0+52))=uint32(ju)
eX=jj+int64(uint64(eW)>>(uint(aN)%64))*eM
eY=eX+ab
jv=eR-eS&2113929216+int64(uint64(eY)>>(uint(aP)%64))
*_u32(a,uint32(l0+44))=uint32(jv)
jw=eX-eY&aO
*_u32(a,uint32(by))=uint32(jw)
bp=0
*_i64(a,uint32(l0+84))=bp
n=1
*_i32(a,uint32(l0+80))=n
*_i64(a,uint32(l0+92))=bp
*_i64(a,uint32(l0+100))=bp
*_i64(a,uint32(l0+108))=bp
*_i32(a,uint32(l0+116))=0
cG= *_i32(a,uint32(l0+52))
C=base.I64_extend_i32_s(cG<<(uint(n)%32))
cm=base.I64_extend_i32_s(cG)
cH= *_i32(a,uint32(l0+56))
D=base.I64_extend_i32_s(cH)
cI= *_i32(a,uint32(l0+48))
ac=base.I64_extend_i32_s(cI<<(uint(n)%32))
bz= *_i32(a,uint32(l0+60))
ad=base.I64_extend_i32_s(bz<<(uint(n)%32))
cJ= *_i32(a,uint32(l0+44))
o=base.I64_extend_i32_s(cJ<<(uint(n)%32))
bA= *_i32(a,uint32(l0+64))
K=base.I64_extend_i32_s(bA)
cK= *_i32(a,uint32(by))
p=base.I64_extend_i32_s(cK<<(uint(n)%32))
cL= *_i32(a,uint32(l0+72))
cM=19
L=base.I64_extend_i32_s(cL*cM)
bq=base.I64_extend_i32_s(cL)
cN= *_i32(a,uint32(l0+76))
bB=38
q=base.I64_extend_i32_s(cN*bB)
bC= *_i32(a,uint32(l0+68))
cn=base.I64_extend_i32_s(bC<<(uint(n)%32))
br=base.I64_extend_i32_s(bz)
aQ=base.I64_extend_i32_s(cI)
aR=base.I64_extend_i32_s(bC*bB)
co=base.I64_extend_i32_s(bC)
eZ=o*C+aQ*aQ+p*D+aR*co+L*base.I64_extend_i32_s(bA<<(uint(n)%32))+q*ad
N=33554432
e0=eZ+N
O=26
e1=o*D+ac*cm+br*p+L*cn+q*K+e0>>(uint(O)%64)
aS=16777216
e2=e1+aS
aT=25
e3=C*cm+D*ac+ad*o+K*p+L*bq+q*cn+e2>>(uint(aT)%64)
e4=e3+N
aU=4227858432
jx=e3-e4&aU
*_u32(a,uint32(b+264))=uint32(jx)
e5=base.I64_extend_i32_s(cJ)
cp=base.I64_extend_i32_s(bA*cM)
cq=base.I64_extend_i32_s(cH<<(uint(n)%32))
e6=base.I64_extend_i32_s(cK)
e7=base.I64_extend_i32_s(bz*bB)*br+e6*e6+cp*cq+C*aR+L*ac+o*q
e8=e7+N
e9=ad*cp+p*e5+D*aR+L*C+q*aQ+e8>>(uint(O)%64)
fa=e9+aS
fb=p*aQ+o*e5+cp*K+ad*aR+L*cq+q*C+fa>>(uint(aT)%64)
fc=fb+N
jy=fb-fc&aU
*_u32(a,uint32(b+248))=uint32(jy)
fd=ac*br+D*C+o*K+p*co+q*bq+e4>>(uint(O)%64)
fe=fd+aS
aV=4261412864
jz=fd-fe&aV
*_u32(a,uint32(b+268))=uint32(jz)
ff=p*cm+o*aQ+K*aR+L*ad+q*D+fc>>(uint(O)%64)
fg=ff+aS
jA=ff-fg&aV
*_u32(a,uint32(b+252))=uint32(jA)
fh=base.I64_extend_i32_s(cN)
fi=K*ac+D*D+C*ad+o*cn+p*bq+q*fh+fe>>(uint(aT)%64)
fj=fi+N
jB=fi-fj&aU
*_u32(a,uint32(b+272))=uint32(jB)
fk= -67108864
fl=eZ-e0&fk+fg>>(uint(aT)%64)
fm=fl+N
jC=e1-e2&aV+int64(uint64(fm)>>(uint(O)%64))
*_u32(a,uint32(b+260))=uint32(jC)
jD=fl-fm&aU
*_u32(a,uint32(b+256))=uint32(jD)
fn=C*K+br*cq+ac*co+o*bq+p*fh+fj>>(uint(O)%64)
fo=fn+aS
jE=fn-fo&aV
*_u32(a,uint32(b+276))=uint32(jE)
fp=e7-e8&fk+fo>>(uint(aT)%64)*19
fq=fp+N
jF=e9-fa&aV+int64(uint64(fq)>>(uint(O)%64))
*_u32(a,uint32(b+244))=uint32(jF)
jG=fp-fq&aU
*_u32(a,uint32(b+240))=uint32(jG)
cO=b+192
Fn36970(m,cO,b+240,26719008)
a=m.M
gP= *_i32(a,uint32(b)+240)
e=1
bD=gP-e
*_i32(a,uint32(b)+240)=bD
gQ= *_i32(a,uint32(b)+192)
*_i32(a,uint32(b)+192)=gQ+e
cP= *_i32(a,uint32(b)+244)
cQ= *_i32(a,uint32(b)+248)
cR= *_i32(a,uint32(b)+252)
cS= *_i32(a,uint32(b)+256)
cT= *_i32(a,uint32(b)+260)
cU= *_i32(a,uint32(b)+264)
cV= *_i32(a,uint32(b)+268)
cW= *_i32(a,uint32(b)+272)
cX= *_i32(a,uint32(b)+276)
cY= *_i32(a,uint32(b+204))
E=base.I64_extend_i32_s(cY<<(uint(e)%32))
cr=base.I64_extend_i32_s(cY)
cZ= *_i32(a,uint32(b+208))
F=base.I64_extend_i32_s(cZ)
c0= *_i32(a,uint32(b+200))
ae=base.I64_extend_i32_s(c0<<(uint(e)%32))
bE= *_i32(a,uint32(b+212))
af=base.I64_extend_i32_s(bE<<(uint(e)%32))
c1= *_i32(a,uint32(b+196))
r=base.I64_extend_i32_s(c1<<(uint(e)%32))
bF= *_i32(a,uint32(b+216))
P=base.I64_extend_i32_s(bF)
c2= *_i32(a,uint32(cO))
s=base.I64_extend_i32_s(c2<<(uint(e)%32))
c3= *_i32(a,uint32(b+224))
c4=19
Q=base.I64_extend_i32_s(c3*c4)
bs=base.I64_extend_i32_s(c3)
c5= *_i32(a,uint32(b+228))
bG=38
t=base.I64_extend_i32_s(c5*bG)
bH= *_i32(a,uint32(b+220))
cs=base.I64_extend_i32_s(bH<<(uint(e)%32))
bt=base.I64_extend_i32_s(bE)
aW=base.I64_extend_i32_s(c0)
aX=base.I64_extend_i32_s(bH*bG)
ct=base.I64_extend_i32_s(bH)
fr=r*E+aW*aW+s*F+aX*ct+Q*base.I64_extend_i32_s(bF<<(uint(e)%32))+t*af
R=33554432
fs=fr+R
S=26
ft=r*F+ae*cr+bt*s+Q*cs+t*P+fs>>(uint(S)%64)
aY=16777216
fu=ft+aY
aZ=25
fv=E*cr+F*ae+af*r+P*s+Q*bs+t*cs+fu>>(uint(aZ)%64)
fw=fv+R
a0=4227858432
jH=fv-fw&a0
*_u32(a,uint32(b+168))=uint32(jH)
fx=base.I64_extend_i32_s(c1)
cu=base.I64_extend_i32_s(bF*c4)
cv=base.I64_extend_i32_s(cZ<<(uint(e)%32))
fy=base.I64_extend_i32_s(c2)
fz=base.I64_extend_i32_s(bE*bG)*bt+fy*fy+cu*cv+E*aX+Q*ae+r*t
fA=fz+R
fB=af*cu+s*fx+F*aX+Q*E+t*aW+fA>>(uint(S)%64)
fC=fB+aY
fD=s*aW+r*fx+cu*P+af*aX+Q*cv+t*E+fC>>(uint(aZ)%64)
fE=fD+R
jI=fD-fE&a0
*_u32(a,uint32(b+152))=uint32(jI)
fF=ae*bt+F*E+r*P+s*ct+t*bs+fw>>(uint(S)%64)
fG=fF+aY
a1=4261412864
jJ=fF-fG&a1
*_u32(a,uint32(b+172))=uint32(jJ)
fH=s*cr+r*aW+P*aX+Q*af+t*F+fE>>(uint(S)%64)
fI=fH+aY
jK=fH-fI&a1
*_u32(a,uint32(b+156))=uint32(jK)
fJ=base.I64_extend_i32_s(c5)
fK=P*ae+F*F+E*af+r*cs+s*bs+t*fJ+fG>>(uint(aZ)%64)
fL=fK+R
jL=fK-fL&a0
*_u32(a,uint32(b+176))=uint32(jL)
fM= -67108864
fN=fr-fs&fM+fI>>(uint(aZ)%64)
fO=fN+R
jM=ft-fu&a1+int64(uint64(fO)>>(uint(S)%64))
*_u32(a,uint32(b+164))=uint32(jM)
jN=fN-fO&a0
*_u32(a,uint32(b+160))=uint32(jN)
fP=E*P+bt*cv+ae*ct+r*bs+s*fJ+fL>>(uint(S)%64)
fQ=fP+aY
jO=fP-fQ&a1
*_u32(a,uint32(b+180))=uint32(jO)
fR=fz-fA&fM+fQ>>(uint(aZ)%64)*19
fS=fR+R
jP=fB-fC&a1+int64(uint64(fS)>>(uint(S)%64))
*_u32(a,uint32(b+148))=uint32(jP)
jQ=fR-fS&a0
*_u32(a,uint32(b+144))=uint32(jQ)
bI=b+144
Fn36970(m,bI,bI,b+192)
a=m.M
c6= *_i32(a,uint32(b+156))
A=1
G=base.I64_extend_i32_s(c6<<(uint(A)%32))
cw=base.I64_extend_i32_s(c6)
c7= *_i32(a,uint32(b+160))
H=base.I64_extend_i32_s(c7)
c8= *_i32(a,uint32(b+152))
ag=base.I64_extend_i32_s(c8<<(uint(A)%32))
bJ= *_i32(a,uint32(b+164))
ah=base.I64_extend_i32_s(bJ<<(uint(A)%32))
c9= *_i32(a,uint32(b+148))
u=base.I64_extend_i32_s(c9<<(uint(A)%32))
bK= *_i32(a,uint32(b+168))
T=base.I64_extend_i32_s(bK)
da= *_i32(a,uint32(bI))
v=base.I64_extend_i32_s(da<<(uint(A)%32))
db= *_i32(a,uint32(b+176))
dc=19
U=base.I64_extend_i32_s(db*dc)
bu=base.I64_extend_i32_s(db)
dd= *_i32(a,uint32(b+180))
bL=38
w=base.I64_extend_i32_s(dd*bL)
bM= *_i32(a,uint32(b+172))
cx=base.I64_extend_i32_s(bM<<(uint(A)%32))
bv=base.I64_extend_i32_s(bJ)
a2=base.I64_extend_i32_s(c8)
a3=base.I64_extend_i32_s(bM*bL)
cy=base.I64_extend_i32_s(bM)
fT=u*G+a2*a2+v*H+a3*cy+U*base.I64_extend_i32_s(bK<<(uint(A)%32))+w*ah
V=33554432
fU=fT+V
W=26
fV=u*H+ag*cw+bv*v+U*cx+w*T+fU>>(uint(W)%64)
a4=16777216
fW=fV+a4
a5=25
fX=G*cw+H*ag+ah*u+T*v+U*bu+w*cx+fW>>(uint(a5)%64)
fY=fX+V
a6=4227858432
jR=fX-fY&a6
*_u32(a,uint32(l0+24))=uint32(jR)
fZ=base.I64_extend_i32_s(c9)
cz=base.I64_extend_i32_s(bK*dc)
cA=base.I64_extend_i32_s(c7<<(uint(A)%32))
f0=base.I64_extend_i32_s(da)
f1=base.I64_extend_i32_s(bJ*bL)*bv+f0*f0+cz*cA+G*a3+U*ag+u*w
f2=f1+V
f3=ah*cz+v*fZ+H*a3+U*G+w*a2+f2>>(uint(W)%64)
f4=f3+a4
f5=v*a2+u*fZ+cz*T+ah*a3+U*cA+w*G+f4>>(uint(a5)%64)
f6=f5+V
jS=f5-f6&a6
*_u32(a,uint32(l0+8))=uint32(jS)
f7=ag*bv+H*G+u*T+v*cy+w*bu+fY>>(uint(W)%64)
f8=f7+a4
a7=4261412864
jT=f7-f8&a7
*_u32(a,uint32(l0+28))=uint32(jT)
f9=v*cw+u*a2+T*a3+U*ah+w*H+f6>>(uint(W)%64)
ga=f9+a4
jU=f9-ga&a7
*_u32(a,uint32(l0+12))=uint32(jU)
gb=base.I64_extend_i32_s(dd)
gc=T*ag+H*H+G*ah+u*cx+v*bu+w*gb+f8>>(uint(a5)%64)
gd=gc+V
jV=gc-gd&a6
*_u32(a,uint32(l0+32))=uint32(jV)
ge= -67108864
gf=fT-fU&ge+ga>>(uint(a5)%64)
gg=gf+V
jW=fV-fW&a7+int64(uint64(gg)>>(uint(W)%64))
*_u32(a,uint32(l0+20))=uint32(jW)
jX=gf-gg&a6
*_u32(a,uint32(l0+16))=uint32(jX)
gh=G*T+bv*cA+ag*cy+u*bu+v*gb+gd>>(uint(W)%64)
gi=gh+a4
jY=gh-gi&a7
*_u32(a,uint32(l0+36))=uint32(jY)
gj=f1-f2&ge+gi>>(uint(a5)%64)*19
gk=gj+V
jZ=f3-f4&a7+int64(uint64(gk)>>(uint(W)%64))
*_u32(a,uint32(l0+4))=uint32(jZ)
j0=gj-gk&a6
*_u32(a,uint32(l0))=uint32(j0)
Fn36970(m,l0,l0,b+192)
a=m.M
de=b+240
Fn36970(m,l0,l0,de)
a=m.M
Fn36972(m,l0,l0)
a=m.M
Fn36970(m,l0,l0,b+144)
a=m.M
Fn36970(m,l0,l0,de)
a=m.M
df= *_i32(a,uint32(l0+12))
B=1
I=base.I64_extend_i32_s(df<<(uint(B)%32))
cB=base.I64_extend_i32_s(df)
dg= *_i32(a,uint32(l0+16))
J=base.I64_extend_i32_s(dg)
dh= *_i32(a,uint32(l0+8))
ai=base.I64_extend_i32_s(dh<<(uint(B)%32))
bN= *_i32(a,uint32(l0+20))
aj=base.I64_extend_i32_s(bN<<(uint(B)%32))
di= *_i32(a,uint32(l0+4))
x=base.I64_extend_i32_s(di<<(uint(B)%32))
bO= *_i32(a,uint32(l0+24))
X=base.I64_extend_i32_s(bO)
dj= *_i32(a,uint32(l0))
y=base.I64_extend_i32_s(dj<<(uint(B)%32))
dk= *_i32(a,uint32(l0+32))
dl=19
Y=base.I64_extend_i32_s(dk*dl)
bw=base.I64_extend_i32_s(dk)
dm= *_i32(a,uint32(l0+36))
bP=38
z=base.I64_extend_i32_s(dm*bP)
bQ= *_i32(a,uint32(l0+28))
cC=base.I64_extend_i32_s(bQ<<(uint(B)%32))
bx=base.I64_extend_i32_s(bN)
a8=base.I64_extend_i32_s(dh)
a9=base.I64_extend_i32_s(bQ*bP)
cD=base.I64_extend_i32_s(bQ)
gl=x*I+a8*a8+y*J+a9*cD+Y*base.I64_extend_i32_s(bO<<(uint(B)%32))+z*aj
Z=33554432
gm=gl+Z
aa=26
gn=x*J+ai*cB+bx*y+Y*cC+z*X+gm>>(uint(aa)%64)
ba=16777216
gp=gn+ba
bb=25
gq=I*cB+J*ai+aj*x+X*y+Y*bw+z*cC+gp>>(uint(bb)%64)
gr=gq+Z
bc=4227858432
j1=gq-gr&bc
*_u32(a,uint32(b+120))=uint32(j1)
gs=base.I64_extend_i32_s(di)
cE=base.I64_extend_i32_s(bO*dl)
cF=base.I64_extend_i32_s(dg<<(uint(B)%32))
gt=base.I64_extend_i32_s(dj)
gu=base.I64_extend_i32_s(bN*bP)*bx+gt*gt+cE*cF+I*a9+Y*ai+x*z
gv=gu+Z
gw=aj*cE+y*gs+J*a9+Y*I+z*a8+gv>>(uint(aa)%64)
gx=gw+ba
gy=y*a8+x*gs+cE*X+aj*a9+Y*cF+z*I+gx>>(uint(bb)%64)
gz=gy+Z
j2=gy-gz&bc
*_u32(a,uint32(b+104))=uint32(j2)
gA=ai*bx+J*I+x*X+y*cD+z*bw+gr>>(uint(aa)%64)
gB=gA+ba
bd=4261412864
j3=gA-gB&bd
*_u32(a,uint32(b+124))=uint32(j3)
gC=y*cB+x*a8+X*a9+Y*aj+z*J+gz>>(uint(aa)%64)
gD=gC+ba
j4=gC-gD&bd
*_u32(a,uint32(b+108))=uint32(j4)
gE=base.I64_extend_i32_s(dm)
gF=X*ai+J*J+I*aj+x*cC+y*bw+z*gE+gB>>(uint(bb)%64)
gG=gF+Z
j5=gF-gG&bc
*_u32(a,uint32(b+128))=uint32(j5)
gH= -67108864
gI=gl-gm&gH+gD>>(uint(bb)%64)
gJ=gI+Z
j6=gn-gp&bd+int64(uint64(gJ)>>(uint(aa)%64))
*_u32(a,uint32(b+116))=uint32(j6)
j7=gI-gJ&bc
*_u32(a,uint32(b+112))=uint32(j7)
gK=I*X+bx*cF+ai*cD+x*bw+y*gE+gG>>(uint(aa)%64)
gL=gK+ba
j8=gK-gL&bd
*_u32(a,uint32(b+132))=uint32(j8)
gM=gu-gv&gH+gL>>(uint(bb)%64)*19
gN=gM+Z
j9=gw-gx&bd+int64(uint64(gN)>>(uint(aa)%64))
*_u32(a,uint32(b+100))=uint32(j9)
ka=gM-gN&bc
*_u32(a,uint32(b+96))=uint32(ka)
dn=b+96
Fn36970(m,dn,dn,b+192)
a=m.M
do= *_i32(a,uint32(b)+132)
*_i32(a,uint32(b)+84)=do-cX
dp= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b)+80)=dp-cW
dq= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+76)=dq-cV
dr= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+72)=dr-cU
ds= *_i32(a,uint32(b)+116)
*_i32(a,uint32(b)+68)=ds-cT
dt= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+64)=dt-cS
du= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+60)=du-cR
dv= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+56)=dv-cQ
dw= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+52)=dw-cP
dx= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+48)=dx-bD
dy= *_i32(a,uint32(b+80))
dz= *_i32(a,uint32(b+76))
bR=24
dA= *_i32(a,uint32(b+72))
dB=20
dC= *_i32(a,uint32(b+68))
bS=16
dD= *_i32(a,uint32(b+64))
dE=12
dF= *_i32(a,uint32(b+60))
bT=8
dG= *_i32(a,uint32(b+56))
bU=4
dH= *_i32(a,uint32(b+52))
dI= *_i32(a,uint32(b+48))
bV= *_i32(a,uint32(b+84))
be=19
c=25
d=26
ak=((dy+(dz+(dA+(dC+(dD+(dF+(dG+(dH+(dI+int32(uint32(bV*be+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+bV)>>(uint(c)%32)*be+dI
*_u8(a,uint32(b))=uint8(ak)
bf=2
gR=int32(uint32(ak)>>(uint(bS)%32))
*_u8(a,uint32(b+bf))=uint8(gR)
bW=1
gS=int32(uint32(ak)>>(uint(bT)%32))
*_u8(a,uint32(b+bW))=uint8(gS)
bg=5
al=dH+ak>>(uint(d)%32)
dJ=14
gT=int32(uint32(al)>>(uint(dJ)%32))
*_u8(a,uint32(b+bg))=uint8(gT)
bh=6
gU=int32(uint32(al)>>(uint(bh)%32))
*_u8(a,uint32(b+bU))=uint8(gU)
am=3
gV=int32(uint32(ak)>>(uint(bR)%32))&am|al<<(uint(bf)%32)
*_u8(a,uint32(b+am))=uint8(gV)
an=dG+al>>(uint(c)%32)
bX=13
gW=int32(uint32(an)>>(uint(bX)%32))
*_u8(a,uint32(b+bT))=uint8(gW)
dK=7
gX=int32(uint32(an)>>(uint(bg)%32))
*_u8(a,uint32(b+dK))=uint8(gX)
dL=22
gY=an<<(uint(am)%32)|int32(uint32(al&29360128)>>(uint(dL)%32))
*_u8(a,uint32(b+bh))=uint8(gY)
dM=11
ao=dF+an>>(uint(d)%32)
gZ=int32(uint32(ao)>>(uint(dM)%32))
*_u8(a,uint32(b+dM))=uint8(gZ)
bY=10
g0=int32(uint32(ao)>>(uint(am)%32))
*_u8(a,uint32(b+bY))=uint8(g0)
bZ=21
g1=ao<<(uint(bg)%32)|int32(uint32(an&65011712)>>(uint(bZ)%32))
*_u8(a,uint32(b+9))=uint8(g1)
dN=15
ap=dD+ao>>(uint(c)%32)
b0=18
g2=int32(uint32(ap)>>(uint(b0)%32))
*_u8(a,uint32(b+dN))=uint8(g2)
g3=int32(uint32(ap)>>(uint(bY)%32))
*_u8(a,uint32(b+dJ))=uint8(g3)
g4=int32(uint32(ap)>>(uint(bf)%32))
*_u8(a,uint32(b+bX))=uint8(g4)
aq=dC+ap>>(uint(d)%32)
*_u8(a,uint32(b+bS))=uint8(aq)
g5=ap<<(uint(bh)%32)|int32(uint32(ao&33030144)>>(uint(be)%32))
*_u8(a,uint32(b+dE))=uint8(g5)
g6=int32(uint32(aq)>>(uint(bS)%32))
*_u8(a,uint32(b+b0))=uint8(g6)
g7=int32(uint32(aq)>>(uint(bT)%32))
*_u8(a,uint32(b+17))=uint8(g7)
ar=dA+aq>>(uint(c)%32)
g8=int32(uint32(ar)>>(uint(dN)%32))
*_u8(a,uint32(b+bZ))=uint8(g8)
g9=int32(uint32(ar)>>(uint(dK)%32))
*_u8(a,uint32(b+dB))=uint8(g9)
ha=int32(uint32(aq)>>(uint(bR)%32))&bW|ar<<(uint(bW)%32)
*_u8(a,uint32(b+be))=uint8(ha)
as=dz+ar>>(uint(d)%32)
hb=int32(uint32(as)>>(uint(bX)%32))
*_u8(a,uint32(b+bR))=uint8(hb)
dO=23
hc=int32(uint32(as)>>(uint(bg)%32))
*_u8(a,uint32(b+dO))=uint8(hc)
hd=as<<(uint(am)%32)|int32(uint32(ar&58720256)>>(uint(dO)%32))
*_u8(a,uint32(b+dL))=uint8(hd)
at=dy+as>>(uint(c)%32)
he=int32(uint32(at)>>(uint(dE)%32))
*_u8(a,uint32(b+27))=uint8(he)
hf=int32(uint32(at)>>(uint(bU)%32))
*_u8(a,uint32(b+d))=uint8(hf)
hg=at<<(uint(bU)%32)|int32(uint32(as&31457280)>>(uint(bZ)%32))
*_u8(a,uint32(b+c))=uint8(hg)
bi=bV+at>>(uint(d)%32)
hh=int32(uint32(bi)>>(uint(bY)%32))
*_u8(a,uint32(b+30))=uint8(hh)
hi=int32(uint32(bi)>>(uint(bf)%32))
*_u8(a,uint32(b+29))=uint8(hi)
hj=int32(uint32(bi&33292288)>>(uint(b0)%32))
*_u8(a,uint32(b+31))=uint8(hj)
hk=bi<<(uint(bh)%32)|int32(uint32(at&66060288)>>(uint(dB)%32))
*_u8(a,uint32(b+28))=uint8(hk)
dP=0
hl=m.G0
f=hl-16
*_u8(a,uint32(f)+15)=uint8(dP)
b1=dP
a:bj=b+b1
hm=int32(*_u8(a,uint32(bj)))
hn=int32(*_u8(a,uint32(f)+15))
ho=hm|hn
*_u8(a,uint32(f)+15)=uint8(ho)
hp=int32(*_u8(a,uint32(bj+1)))
hq=int32(*_u8(a,uint32(f)+15))
hr=hp|hq
*_u8(a,uint32(f)+15)=uint8(hr)
hs=int32(*_u8(a,uint32(bj+2)))
ht=int32(*_u8(a,uint32(f)+15))
hu=hs|ht
*_u8(a,uint32(f)+15)=uint8(hu)
hv=int32(*_u8(a,uint32(bj+3)))
hw=int32(*_u8(a,uint32(f)+15))
hx=hv|hw
*_u8(a,uint32(f)+15)=uint8(hx)
dQ=b1+4
if 32!=dQ{b1=dQ
goto a
}
hy=int32(*_u8(a,uint32(f)+15))
if int32(uint32(hy-1)>>31)==0{goto b
}
c:d8= *_i32(a,uint32(l0+32))
d9= *_i32(a,uint32(l0+28))
cd=24
ea= *_i32(a,uint32(l0+cd))
eb=20
ec= *_i32(a,uint32(l0+eb))
ce=16
ed= *_i32(a,uint32(l0+ce))
ee=12
ef= *_i32(a,uint32(l0+ee))
cf=8
eg= *_i32(a,uint32(l0+cf))
cg=4
eh= *_i32(a,uint32(l0+cg))
ei= *_i32(a,uint32(l0))
ch= *_i32(a,uint32(l0+36))
ci=19
j=25
k=26
aD=((d8+(d9+(ea+(ec+(ed+(ef+(eg+(eh+(ei+int32(uint32(ch*ci+16777216)>>(uint(j)%32)))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32)+ch)>>(uint(j)%32)*ci+ei
*_u8(a,uint32(b+288))=uint8(aD)
cj=2
ii=int32(uint32(aD)>>(uint(ce)%32))
*_u8(a,uint32(b+290))=uint8(ii)
ej=1
ij=int32(uint32(aD)>>(uint(cf)%32))
*_u8(a,uint32(b+289))=uint8(ij)
ck=5
aE=eh+aD>>(uint(k)%32)
ik=int32(uint32(aE)>>14)
*_u8(a,uint32(b+293))=uint8(ik)
cl=6
il=int32(uint32(aE)>>(uint(cl)%32))
*_u8(a,uint32(b+292))=uint8(il)
bn=3
im=int32(uint32(aD)>>(uint(cd)%32))&bn|aE<<(uint(cj)%32)
*_u8(a,uint32(b+291))=uint8(im)
aF=eg+aE>>(uint(j)%32)
ek=13
in=int32(uint32(aF)>>(uint(ek)%32))
*_u8(a,uint32(b+296))=uint8(in)
io=int32(uint32(aF)>>(uint(ck)%32))
*_u8(a,uint32(b+295))=uint8(io)
ip=aF<<(uint(bn)%32)|int32(uint32(aE&29360128)>>22)
*_u8(a,uint32(b+294))=uint8(ip)
aG=ef+aF>>(uint(k)%32)
iq=int32(uint32(aG)>>11)
*_u8(a,uint32(b+299))=uint8(iq)
el=10
ir=int32(uint32(aG)>>(uint(bn)%32))
*_u8(a,uint32(b+298))=uint8(ir)
em=21
is=aG<<(uint(ck)%32)|int32(uint32(aF&65011712)>>(uint(em)%32))
*_u8(a,uint32(b+297))=uint8(is)
aH=ed+aG>>(uint(j)%32)
en=18
it=int32(uint32(aH)>>(uint(en)%32))
*_u8(a,uint32(b+303))=uint8(it)
iu=int32(uint32(aH)>>(uint(el)%32))
*_u8(a,uint32(b+302))=uint8(iu)
iv=int32(uint32(aH)>>(uint(cj)%32))
*_u8(a,uint32(b+301))=uint8(iv)
aI=ec+aH>>(uint(k)%32)
*_u8(a,uint32(b+304))=uint8(aI)
iw=aH<<(uint(cl)%32)|int32(uint32(aG&33030144)>>(uint(ci)%32))
*_u8(a,uint32(b+300))=uint8(iw)
ix=int32(uint32(aI)>>(uint(ce)%32))
*_u8(a,uint32(b+306))=uint8(ix)
iy=int32(uint32(aI)>>(uint(cf)%32))
*_u8(a,uint32(b+305))=uint8(iy)
aJ=ea+aI>>(uint(j)%32)
iz=int32(uint32(aJ)>>15)
*_u8(a,uint32(b+309))=uint8(iz)
iA=int32(uint32(aJ)>>7)
*_u8(a,uint32(b+308))=uint8(iA)
iB=int32(uint32(aI)>>(uint(cd)%32))&ej|aJ<<(uint(ej)%32)
*_u8(a,uint32(b+307))=uint8(iB)
aK=d9+aJ>>(uint(k)%32)
iC=int32(uint32(aK)>>(uint(ek)%32))
*_u8(a,uint32(b+312))=uint8(iC)
iD=int32(uint32(aK)>>(uint(ck)%32))
*_u8(a,uint32(b+311))=uint8(iD)
iE=aK<<(uint(bn)%32)|int32(uint32(aJ&58720256)>>23)
*_u8(a,uint32(b+310))=uint8(iE)
aL=d8+aK>>(uint(j)%32)
iF=int32(uint32(aL)>>(uint(ee)%32))
*_u8(a,uint32(b+315))=uint8(iF)
iG=int32(uint32(aL)>>(uint(cg)%32))
*_u8(a,uint32(b+314))=uint8(iG)
iH=aL<<(uint(cg)%32)|int32(uint32(aK&31457280)>>(uint(em)%32))
*_u8(a,uint32(b+313))=uint8(iH)
bo=ch+aL>>(uint(k)%32)
iI=int32(uint32(bo)>>(uint(el)%32))
*_u8(a,uint32(b+318))=uint8(iI)
iJ=int32(uint32(bo)>>(uint(cj)%32))
*_u8(a,uint32(b+317))=uint8(iJ)
iK=int32(uint32(bo&33292288)>>(uint(en)%32))
*_u8(a,uint32(b+319))=uint8(iK)
iL=bo<<(uint(cl)%32)|int32(uint32(aL&66060288)>>(uint(eb)%32))
*_u8(a,uint32(b+316))=uint8(iL)
iM=int32(*_u8(a,uint32(b)+288))
iN=int32(*_u8(a,uint32(l1+31)))
if iM&1==int32(uint32(iN)>>7){goto d
}
e:Fn36970(m,l0+120,l0,by)
a=m.M
ex=0
f:m.G0=b+320
return ex
b: *_i32(a,uint32(b)+36)=cX+do
*_i32(a,uint32(b)+32)=cW+dp
*_i32(a,uint32(b)+28)=cV+dq
*_i32(a,uint32(b)+24)=cU+dr
*_i32(a,uint32(b)+20)=cT+ds
*_i32(a,uint32(b)+16)=cS+dt
*_i32(a,uint32(b)+12)=cR+du
*_i32(a,uint32(b)+8)=cQ+dv
*_i32(a,uint32(b)+4)=cP+dw
b2=bD+dx
*_i32(a,uint32(b))=b2
dR= *_i32(a,uint32(b+32))
dS= *_i32(a,uint32(b+28))
b3=24
dT= *_i32(a,uint32(b+b3))
dU=20
dV= *_i32(a,uint32(b+dU))
b4=16
dW= *_i32(a,uint32(b+b4))
dX=12
dY= *_i32(a,uint32(b+dX))
b5=8
dZ= *_i32(a,uint32(b+b5))
b6=4
d0= *_i32(a,uint32(b+b6))
b7= *_i32(a,uint32(b+36))
b8=19
g=25
h=26
au=((dR+(dS+(dT+(dV+(dW+(dY+(dZ+(d0+(b2+int32(uint32(b7*b8+16777216)>>(uint(g)%32)))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+b7)>>(uint(g)%32)*b8+b2
*_u8(a,uint32(b+288))=uint8(au)
b9=2
hz=int32(uint32(au)>>(uint(b4)%32))
*_u8(a,uint32(b+290))=uint8(hz)
d1=1
hA=int32(uint32(au)>>(uint(b5)%32))
*_u8(a,uint32(b+289))=uint8(hA)
ca=5
av=d0+au>>(uint(h)%32)
hB=int32(uint32(av)>>14)
*_u8(a,uint32(b+293))=uint8(hB)
cb=6
hC=int32(uint32(av)>>(uint(cb)%32))
*_u8(a,uint32(b+292))=uint8(hC)
bk=3
hD=int32(uint32(au)>>(uint(b3)%32))&bk|av<<(uint(b9)%32)
*_u8(a,uint32(b+291))=uint8(hD)
aw=dZ+av>>(uint(g)%32)
d2=13
hE=int32(uint32(aw)>>(uint(d2)%32))
*_u8(a,uint32(b+296))=uint8(hE)
hF=int32(uint32(aw)>>(uint(ca)%32))
*_u8(a,uint32(b+295))=uint8(hF)
hG=aw<<(uint(bk)%32)|int32(uint32(av&29360128)>>22)
*_u8(a,uint32(b+294))=uint8(hG)
ax=dY+aw>>(uint(h)%32)
hH=int32(uint32(ax)>>11)
*_u8(a,uint32(b+299))=uint8(hH)
d3=10
hI=int32(uint32(ax)>>(uint(bk)%32))
*_u8(a,uint32(b+298))=uint8(hI)
d4=21
hJ=ax<<(uint(ca)%32)|int32(uint32(aw&65011712)>>(uint(d4)%32))
*_u8(a,uint32(b+297))=uint8(hJ)
ay=dW+ax>>(uint(g)%32)
d5=18
hK=int32(uint32(ay)>>(uint(d5)%32))
*_u8(a,uint32(b+303))=uint8(hK)
hL=int32(uint32(ay)>>(uint(d3)%32))
*_u8(a,uint32(b+302))=uint8(hL)
hM=int32(uint32(ay)>>(uint(b9)%32))
*_u8(a,uint32(b+301))=uint8(hM)
az=dV+ay>>(uint(h)%32)
*_u8(a,uint32(b+304))=uint8(az)
hN=ay<<(uint(cb)%32)|int32(uint32(ax&33030144)>>(uint(b8)%32))
*_u8(a,uint32(b+300))=uint8(hN)
hO=int32(uint32(az)>>(uint(b4)%32))
*_u8(a,uint32(b+306))=uint8(hO)
hP=int32(uint32(az)>>(uint(b5)%32))
*_u8(a,uint32(b+305))=uint8(hP)
aA=dT+az>>(uint(g)%32)
hQ=int32(uint32(aA)>>15)
*_u8(a,uint32(b+309))=uint8(hQ)
hR=int32(uint32(aA)>>7)
*_u8(a,uint32(b+308))=uint8(hR)
hS=int32(uint32(az)>>(uint(b3)%32))&d1|aA<<(uint(d1)%32)
*_u8(a,uint32(b+307))=uint8(hS)
aB=dS+aA>>(uint(h)%32)
hT=int32(uint32(aB)>>(uint(d2)%32))
*_u8(a,uint32(b+312))=uint8(hT)
hU=int32(uint32(aB)>>(uint(ca)%32))
*_u8(a,uint32(b+311))=uint8(hU)
hV=aB<<(uint(bk)%32)|int32(uint32(aA&58720256)>>23)
*_u8(a,uint32(b+310))=uint8(hV)
aC=dR+aB>>(uint(g)%32)
hW=int32(uint32(aC)>>(uint(dX)%32))
*_u8(a,uint32(b+315))=uint8(hW)
hX=int32(uint32(aC)>>(uint(b6)%32))
*_u8(a,uint32(b+314))=uint8(hX)
hY=aC<<(uint(b6)%32)|int32(uint32(aB&31457280)>>(uint(d4)%32))
*_u8(a,uint32(b+313))=uint8(hY)
bl=b7+aC>>(uint(h)%32)
hZ=int32(uint32(bl)>>(uint(d3)%32))
*_u8(a,uint32(b+318))=uint8(hZ)
h0=int32(uint32(bl)>>(uint(b9)%32))
*_u8(a,uint32(b+317))=uint8(h0)
h1=int32(uint32(bl&33292288)>>(uint(d5)%32))
*_u8(a,uint32(b+319))=uint8(h1)
h2=bl<<(uint(cb)%32)|int32(uint32(aC&66060288)>>(uint(dU)%32))
*_u8(a,uint32(b+316))=uint8(h2)
d6=0
h3=m.G0
i=h3-16
*_u8(a,uint32(i)+15)=uint8(d6)
cc=d6
g:bm=b+288+cc
h4=int32(*_u8(a,uint32(bm)))
h5=int32(*_u8(a,uint32(i)+15))
h6=h4|h5
*_u8(a,uint32(i)+15)=uint8(h6)
h7=int32(*_u8(a,uint32(bm+1)))
h8=int32(*_u8(a,uint32(i)+15))
h9=h7|h8
*_u8(a,uint32(i)+15)=uint8(h9)
ia=int32(*_u8(a,uint32(bm+2)))
ib=int32(*_u8(a,uint32(i)+15))
ic=ia|ib
*_u8(a,uint32(i)+15)=uint8(ic)
id=int32(*_u8(a,uint32(bm+3)))
ie=int32(*_u8(a,uint32(i)+15))
ig=id|ie
*_u8(a,uint32(i)+15)=uint8(ig)
d7=cc+4
if 32!=d7{cc=d7
goto g
}
ih=int32(*_u8(a,uint32(i)+15))
if int32(uint32(ih-1)>>31)==0{ex= -1
goto f
}
Fn36970(m,l0,l0,26719056)
a=m.M
goto c
d:l=0
iO= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=l-iO
eo=l0+36
iP= *_i32(a,uint32(eo))
*_i32(a,uint32(eo))=l-iP
ep=l0+32
iQ= *_i32(a,uint32(ep))
*_i32(a,uint32(ep))=l-iQ
eq=l0+28
iR= *_i32(a,uint32(eq))
*_i32(a,uint32(eq))=l-iR
er=l0+24
iS= *_i32(a,uint32(er))
*_i32(a,uint32(er))=l-iS
es=l0+20
iT= *_i32(a,uint32(es))
*_i32(a,uint32(es))=l-iT
et=l0+16
iU= *_i32(a,uint32(et))
*_i32(a,uint32(et))=l-iU
eu=l0+12
iV= *_i32(a,uint32(eu))
*_i32(a,uint32(eu))=l-iV
ev=l0+8
iW= *_i32(a,uint32(ev))
*_i32(a,uint32(ev))=l-iW
ew=l0+4
iX= *_i32(a,uint32(ew))
*_i32(a,uint32(ew))=l-iX
goto e
}
func Fn37472(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int64,l4 int32,l5 int32)int32{a:=m.M
var T,U,V,c,p,W,X,Y,Z,q,aa,ab,ac,ad,ae,af int32
var r,ag,ah,s,t,u,b,v,j,ai,w,aj,x,g,e,y int32
var ak,al,z,k,A,am,h,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,B,ay,az,aA,aB,C,aC,aD,d int32
var D,E,F,i,G,aE,H,l,I,J,K,aF,aG,aH,aI,aJ int64
var aK,n,aL,L,N,aM,O,P,Q,o,R,S,f int64
_=an
T=m.G0
U=m.G4
if T-U<65536{goto l
}
V=m.G0
c=V-48
m.G0=c
if l4==0{goto m
}
W= *_i32(a,uint32(l4))
if W==0{goto e
}
X= *_i32(a,uint32(l4)+20)
if X==0{goto e
}
Y= *_i32(a,uint32(l4)+32)
if Y==0{goto e
}
Z= *_i32(a,uint32(l4)+36)
if Z!=0{goto n
}
e:q=0
if l5!=0{goto o
}
p:d=q
a:m.G0=c+48
return d
l:base.Wasm_trap_unreachable()
for{}
m:p=0
if l5!=0{goto q
}
r:d=p
goto a
q: *_i32(a,uint32(l5)+4)=p
*_i32(a,uint32(l5))=18
goto r
n:aa= *_i32(a,uint32(l4)+48)
if aa==0{goto g
}
ab= *_i32(a,uint32(l4)+4)
if ab==0{goto c
}
ac= *_i32(a,uint32(l4)+8)
if ac==0{goto c
}
ad= *_i32(a,uint32(l4)+24)
if ad==0{goto c
}
ae= *_i32(a,uint32(l4)+28)
if ae==0{goto c
}
af= *_i32(a,uint32(l4)+44)
if af!=0{goto g
}
c:r=0
if l5!=0{goto s
}
t:d=r
goto a
o: *_i32(a,uint32(l5)+4)=q
*_i32(a,uint32(l5))=20
goto p
g:if l0!=0{goto u
}
if l1!=0{goto h
}
t=0
if l5!=0{goto v
}
w:d=t
goto a
s: *_i32(a,uint32(l5)+4)=r
*_i32(a,uint32(l5))=20
goto t
h:if l2<0{goto x
}
b=Fn38022(m,176)
a=m.M
if b==0{goto y
}
j=0
*_i32(a,uint32(b)+172)=j
*_i32(a,uint32(b)+168)=l4
*_i32(a,uint32(b)+24)=j
if l0==j{goto i
}
ai= *_i32(a,uint32(l4)+40)
w=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,b,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto f
}
*_i32(a,uint32(b)+24)=w
if w!=0{goto i
}
x=0
if l5!=0{goto z
}
A:Fn38023(m,b)
a=m.M
d=x
goto a
u:ag= *_i32(a,uint32(l4)+16)
if ag!=0{goto B
}
C:s=0
if l5!=0{goto D
}
E:d=s
goto a
B:ah= *_i32(a,uint32(l4)+40)
if ah!=0{goto h
}
goto C
D: *_i32(a,uint32(l5)+4)=s
*_i32(a,uint32(l5))=20
goto E
v: *_i32(a,uint32(l5)+4)=t
*_i32(a,uint32(l5))=18
goto w
x:u=0
if l5!=0{goto F
}
G:d=u
goto a
F: *_i32(a,uint32(l5)+4)=u
*_i32(a,uint32(l5))=18
goto G
y:v=0
if l5!=0{goto H
}
I:d=v
goto a
H: *_i32(a,uint32(l5)+4)=v
*_i32(a,uint32(l5))=14
goto I
i:D=0
if D<l3{goto J
}
E=D
K: *_i64(a,uint32(b)+144)=E
*_i64(a,uint32(b)+136)=l2
*_i32(a,uint32(b)+28)=l1
g=b+32
F= -1
*_i64(a,uint32(g)+16)=F
*_i32(a,uint32(g)+8)=0
i=0
*_i64(a,uint32(g))=i
*_i64(a,uint32(g)+48)=i
*_i64(a,uint32(g)+40)=F
*_i64(a,uint32(g)+24)=i
*_i64(a,uint32(g)+32)=i
G= *_i64(a,uint32(b)+144)
if G!=0{goto L
}
M:e=b+120
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
H=0
*_i64(a,uint32(b)+160)=H
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=H
y=b+96
ak=1
*_u8(a,uint32(y)+8)=uint8(ak)
*_i64(a,uint32(y))=0
*_i32(a,uint32(c)+8)= -1
*_i64(a,uint32(c))=85899345927
al=m.G0
z=al-16
*_i32(a,uint32(z)+12)=c
k=c
l=int64(1)<<(uint(base.I64_extend_i32_u(int32(14)))%64)
N:A=k+4
*_i32(a,uint32(z)+12)=A
I=int64(*_i32(a,uint32(k)))
if 0<=I{k=A
l=l|int64(1)<<(uint(I)%64)
goto N
}
*_i64(a,uint32(b)+16)=l|63
J=0
*_i64(a,uint32(c)+24)=J
am=m.G0
h=am-16
m.G0=h
*_i64(a,uint32(h)+8)=J
K=1000000000
an=Fn37745(m,0,K,h+8)
a=m.M
aF= *_i64(a,uint32(h)+8)
aG=base.I64_div_u_s(aF,K)
m.G0=h+16
ao=0
*_u16(a,uint32(c)+40)=uint16(ao)
*_i64(a,uint32(c)+32)=aG
ap= *_i32(a,uint32(l4)+36)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,b,c+24)
a=m.M
ar=m.ExcPending
if ar!=0{goto f
}
if aq==0{goto O
}
at=int32(*_u8(a,uint32(c)+40))
if at==0{goto P
}
n= *_i64(a,uint32(b)+32)
if n&16==0{goto Q
}
N=n
R:ax=int32(*_u8(a,uint32(c)+41))
if ax==0{goto S
}
*_i64(a,uint32(b)+16)=16639
O= *_i64(a,uint32(c)+24)
P= *_i64(a,uint32(b)+144)
Q= *_i64(a,uint32(b)+136)
if uint64(O)<uint64(P+Q){goto T
}
o=540927
if P!=0{f=o
goto b
}
if l3!= -2{goto U
}
V:if l2!=0{f=o
goto b
}
az= *_i32(a,uint32(b)+24)
if az==0{f=o
goto b
}
aA= *_i32(a,uint32(l4)+48)
if aA!=0{goto W
}
S=540927
X:f=S
b: *_i64(a,uint32(b)+16)=f|262144
aB= *_i32(a,uint32(l4)+12)
if aB==0{goto j
}
if f&256==0{goto j
}
*_i64(a,uint32(b)+16)=f|393216
j:C=Fn37480(m,23638,b,l5)
a=m.M
aC=m.ExcPending
if aC!=0{goto f
}
if C!=0{d=C
goto a
}
aD= *_i32(a,uint32(b)+24)
Fn38023(m,aD)
a=m.M
k:Fn38023(m,b)
a=m.M
d=0
goto a
f:return 0
z: *_i32(a,uint32(l5)+4)=x
*_i32(a,uint32(l5))=14
goto A
J:E=l3
goto K
L: *_i64(a,uint32(b)+56)=G
aE= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=aE|4
goto M
O:if l5!=0{goto Y
}
Z:as= *_i32(a,uint32(b)+24)
Fn38023(m,as)
a=m.M
goto k
Y:aH= *_i64(a,uint32(b))
*_i64(a,uint32(l5))=aH
goto Z
P:au= *_i32(a,uint32(b)+24)
if au==0{goto d
}
aI= *_i64(a,uint32(b)+136)
if aI!=0{goto d
}
aJ= *_i64(a,uint32(b)+144)
if aJ!=0{goto d
}
av= *_i32(a,uint32(l4)+48)
if av==0{goto d
}
*_i64(a,uint32(b)+16)=65535
if e!=0{goto aa
}
ab:aK= *_i64(a,uint32(b)+16)
f=aK
goto b
d:if e!=0{goto ac
}
ad:aw= *_i32(a,uint32(b)+24)
Fn38023(m,aw)
a=m.M
goto k
aa: *_i32(a,uint32(e)+4)=44
*_i32(a,uint32(e))=5
goto ab
ac: *_i32(a,uint32(e)+4)=44
*_i32(a,uint32(e))=5
goto ad
Q:aL= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+72)=aL
L=n|16
*_i64(a,uint32(b)+32)=L
N=L
goto R
S:aM= *_i64(a,uint32(b)+16)
f=aM|524288
goto b
T:B=0
if l5!=0{goto ae
}
af:ay= *_i32(a,uint32(b)+24)
Fn38023(m,ay)
a=m.M
Fn38023(m,b)
a=m.M
d=B
goto a
ae: *_i32(a,uint32(l5)+4)=B
*_i32(a,uint32(l5))=18
goto af
U:R=O-Q
*_i64(a,uint32(b)+56)=R
*_i64(a,uint32(b)+144)=R
*_i64(a,uint32(b)+32)=N|4
goto V
W:S=589823
goto X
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
