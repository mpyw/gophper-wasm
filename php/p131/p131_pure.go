//go:build !arm64 && !amd64

package p131
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p130"
"math"
"unsafe"
)
func Fn700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64)int32{a:=m.M
var ak,b,l,t,C,al,am,an,ao,ap,D,u,E,F,aq,ar int32
var as,G,g,v,H,n,at,I,J,e,h,au,K,av,aw,ax int32
var ay,o,az,L,w,x,aA,aB,aC,aD,aE,aF,aG,N,aH,aI int32
var aJ,aK,O,y,P,Q,aL,aM,aN,aO,aP,R,p,S,aQ,aR int32
var aS,aT,T,U,aU,aV,aW,aX,z,aY,V,aZ,W,a0,X,A int32
var a1,a2,a3,a4,Y,q,Z,r,a5,aa,ab,f,i,a6,ac,a7 int32
var a8,a9,ba,s,bb,ad,B,bc,bd,be,ae,af,bf,bg,bh,ag int32
var j,k,bi,ah,bj,bk,bl,bm,ai,c int32
var d,aj int64
_,_,_,_,_,_,_,_=aB,aI,aL,aN,a2,bc,bf,bk
ak=m.G0
b=ak-48
m.G0=b
d=l7&512
aj=l7&256
if l3!=0{goto n
}
if aj!=0{goto o
}
if l5<=0{goto e
}
q=l2
Z=l5
p:r= *_i32(a,uint32(q))
if r== -1{goto q
}
aa=l1+r
ab= *_i32(a,uint32(q+4))
f=ab-r
if 2<=uint32(f){goto r
}
if r==ab{goto s
}
a9=int32(*_u8(a,uint32(aa)))
ba= *_i32(a,uint32(a9<<2)+uint32(_consts[0]))
s=ba
f: *_i32(a,uint32(b)+32)=s
bb=int32(*_u8(a,uint32(s)+4))
if bb&64!=0{goto t
}
ad=262
u:B=ad
g: *_i32(a,uint32(b)+40)=B
bc=Fn13302(m,l0,b+32)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *(*int32)(unsafe.Add(a,_consts[1]))
if be==0{goto v
}
c= -1
c:m.G0=b+48
return c
b:if l6!=0{goto w
}
x:bm= *(*int32)(unsafe.Add(a,_consts[1]))
if bm!=0{goto y
}
ai=0
z:c=ai
goto c
n:if aj!=0{goto A
}
if l5<=0{goto h
}
g=l2
v=l3
H=l5
B:n= *_i32(a,uint32(g))
if n== -1{goto C
}
I=l1+n
J= *_i32(a,uint32(g+4))
e=J-n
if 2<=uint32(e){goto D
}
if n==J{goto E
}
ax=int32(*_u8(a,uint32(I)))
ay= *_i32(a,uint32(ax<<2)+uint32(_consts[0]))
o=ay
i: *_i32(a,uint32(b)+32)=o
az=int32(*_u8(a,uint32(o)+4))
if az&64!=0{goto F
}
L=262
G:w=L
j: *_i32(a,uint32(b)+40)=w
x= *_i32(a,uint32(v))
if x==0{goto d
}
aA= *_i32(a,uint32(g))
if aA!= -1{goto H
}
aE=Fn13284(m,l0,x,b+32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto d
}
aG=int32(*_u8(a,uint32(b)+41))
if aG==0{goto d
}
I:N= *_i32(a,uint32(b)+32)
aH= *_i32(a,uint32(N))
*_i32(a,uint32(N))=aH+1
d:aI=Fn13302(m,l0,b+32)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[1]))
if aK==0{goto J
}
c= -1
goto c
h:if d==0{goto b
}
if uint32(l4)<=uint32(l5){goto b
}
y=l3+l5<<2
P=l4-l5
K: *_i32(a,uint32(b)+40)=1
Q= *_i32(a,uint32(y))
if Q!=0{goto L
}
M:aN=Fn13302(m,l0,b+32)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[1]))
if aP==0{goto N
}
c= -1
goto c
k:if d==0{goto b
}
if uint32(l4)<=uint32(l5){goto b
}
u=l3+l5<<2
E=l4-l5
O:F= -1
aq= *_i32(a,uint32(u))
Fn699(m,l0,0,F,F,aq,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[1]))
if as!=0{c= -1
goto c
}
G=E-1
if G!=0{u=u+4
E=G
goto O
}
goto b
P:l=l2
t=l3
C=l5
Q:al= *_i32(a,uint32(l))
am= *_i32(a,uint32(l+4))
an= *_i32(a,uint32(t))
Fn699(m,l0,l1,al,am,an,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[1]))
if ap!=0{c= -1
goto c
}
D=C-1
if D!=0{l=l+8
t=t+4
C=D
goto Q
}
goto k
A:if l5<=0{goto k
}
goto P
a:return 0
C:if d!=0{w=1
goto j
}
at= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+32)=at
w=6
goto j
D:h=Fn11465(m,e,1,24)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(h)+16)=e
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
K=h+20
if e!=0{goto R
}
S:av=0
*_u8(a,uint32(e+K))=uint8(av)
o=h
goto i
R:base.MemoryCopy(m,K,I,e)
goto S
E:aw= *(*int32)(unsafe.Add(a,_consts[2]))
o=aw
goto i
F:L=6
goto G
H:aB=Fn13286(m,l0,x,b+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u8(a,uint32(b)+41))
if aD!=0{goto I
}
goto d
J:O=H-1
if O==0{goto h
}
g=g+8
v=v+4
H=O
goto B
L:aL=Fn13284(m,l0,Q,b+32)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto M
N:R=P-1
if R==0{goto b
}
y=y+4
P=R
goto K
e:if d==0{goto b
}
*_i32(a,uint32(b)+40)=1
if uint32(l4)<=uint32(l5){goto b
}
af=l4-l5
T:bf=Fn13302(m,l0,b+32)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[1]))
if bh!=0{c= -1
goto c
}
ag=af-1
if ag!=0{af=ag
goto T
}
goto b
l:if d==0{goto b
}
if uint32(l4)<=uint32(l5){goto b
}
U=l4-l5
U:aU=int32(*(*uint8)(unsafe.Add(a,_consts[3])))
if aU==0{goto V
}
W= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+8)=W
a0= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+4)=a0
X= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b))=X
if W&65280==0{goto m
}
A=X
W:a1= *_i32(a,uint32(A))
*_i32(a,uint32(A))=a1+1
m:a2=Fn13302(m,l0,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *(*int32)(unsafe.Add(a,_consts[1]))
if a4==0{goto X
}
c= -1
goto c
Y:p=l2
S=l5
Z:aQ= *_i32(a,uint32(p))
aR= *_i32(a,uint32(p+4))
Fn699(m,l0,l1,aQ,aR,0,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[1]))
if aT!=0{c= -1
goto c
}
T=S-1
if T!=0{p=p+8
S=T
goto Z
}
goto l
o:if l5<=0{goto l
}
goto Y
V:aV=int32(*(*uint8)(unsafe.Add(a,_consts[6])))
if aV&1!=0{goto aa
}
*_i32(a,uint32(b)+40)=1
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)= -1
z=Fn13259(m,b+32,b+16)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
V=775
*(*int32)(unsafe.Add(a,_consts[3]))=V
*(*int32)(unsafe.Add(a,_consts[5]))=z
*_i32(a,uint32(b)+8)=V
*_i32(a,uint32(b))=z
aZ= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(b)+4)=aZ
A=z
goto W
aa: *_i32(a,uint32(b)+40)=1
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)= -1
aW=Fn13259(m,b+32,b+16)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aW
goto m
X:Y=U-1
if Y==0{goto b
}
U=Y
goto U
q:if d!=0{B=1
goto g
}
a5= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(b)+32)=a5
B=6
goto g
r:i=Fn11465(m,f,1,24)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(i)+16)=f
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
ac=i+20
if f!=0{goto ab
}
ac:a7=0
*_u8(a,uint32(f+ac))=uint8(a7)
s=i
goto f
ab:base.MemoryCopy(m,ac,aa,f)
goto ac
s:a8= *(*int32)(unsafe.Add(a,_consts[2]))
s=a8
goto f
t:ad=6
goto u
v:ae=Z-1
if ae==0{goto e
}
q=q+8
Z=ae
goto p
w:j=Fn37997(m,l6)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ah=k+20
if j!=0{goto ad
}
ae:bj=0
*_u8(a,uint32(j+ah))=uint8(bj)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=k
bk=Fn13293(m,l0,9266863,4,b+32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto x
ad:base.MemoryCopy(m,ah,l6,j)
goto ae
y:ai= -1
goto z
}
func Fn1590(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,z,X,b,Y,Z,A,aa,j,B,ab,l,u,v,C,ac int32
var ad,D,ae,e,E,t,F,af,ag,G,H,w,x,c,ah,ai int32
var aj,ak,I,J,n,o,al,K,L,y,p,q,am,N,O,P int32
var r,s,an,Q,R,f,ao,S,k,ap,T,g,aq,U,ar,d int32
var as,V,at,h,au,W,av,aw,ax int32
var ay,az,aA,aB,aC int64
i=0
if l0==i{b=i
goto d
}
z= *_i32(a,uint32(l0))
if z==0{b=i
goto d
}
X= *_i32(a,uint32(z))
b=X
d:if b==0{goto f
}
Z= *_i32(a,uint32(b)+4)
switch Z-2{case 0:t=i
goto c
case 1:goto g
case 2:goto h
case 3,5,10,15:goto i
case 4,13,14:goto j
case 6:goto k
case 7,11:goto l
case 8,12:goto m
case 9:goto n
case 16:goto o
default:}
A= *_i32(a,uint32(l0)+4)
if A==0{t=i
goto c
}
aa=int32(*_u8(a,uint32(A)+24))
if aa!=2{t=i
goto c
}
j=0
B= *_i32(a,uint32(b)+32)
if B==j{e=j
goto b
}
ab= *_i32(a,uint32(B)+4)
if ab!=13{e=j
goto b
}
l= *_i32(a,uint32(b)+36)
if l==0{e=j
goto b
}
u= *_i32(a,uint32(l)+16)
v= *(*int32)(unsafe.Add(a,_consts[7]))
if u==v{goto p
}
if u&1!=0{goto q
}
C=u
r:if C!=0{e=j
goto b
}
ac= *_i32(a,uint32(l)+8)
ad=Fn15581(m,ac,v)
a=m.M
if ad==0{e=j
goto b
}
D=1
ae= *_i32(a,uint32(l)+16)
if ae!=0{e=D
goto b
}
*_i32(a,uint32(l)+16)=v
e=D
b:E=e
s:t=E
c:F=Fn1589(m,b,t)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1))=F
ag= *_i32(a,uint32(F)+4)
if ag&64!=0{goto t
}
G=262
u: *_i32(a,uint32(l1)+8)=G
return 0
f:Fn1428(m,11,1)
a=m.M
Y=m.ExcPending
if Y==0{return-1
}
a:return 0
v: *_i32(a,uint32(l1)+8)=6
ax= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1))=ax
return 0
j:base.Wasm_trap_unreachable()
for{}
g:h=Fn11437(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(h)+16)=5
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
W=0
*_u8(a,uint32(h)+25)=uint8(W)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=h
av= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(h)+20)=av
aw=int32(*(*uint8)(unsafe.Add(a,_consts[9])))
*_u8(a,uint32(h)+24)=uint8(aw)
return W
n:d=Fn11438(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(d)+16)=18
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
V=0
*_u8(a,uint32(d)+38)=uint8(V)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
aB= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(d)+20)=aB
aC= *(*int64)(unsafe.Add(a,_consts[11]))
*_i64(a,uint32(d)+28)=aC
at=int32(*(*uint16)(unsafe.Add(a,_consts[12])))
*_u16(a,uint32(d)+36)=uint16(at)
return V
l:g=Fn11437(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(g)+16)=9
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
U=0
*_u8(a,uint32(g)+29)=uint8(U)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
aA= *(*int64)(unsafe.Add(a,_consts[13]))
*_i64(a,uint32(g)+20)=aA
ar=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
*_u8(a,uint32(g)+28)=uint8(ar)
return U
k:k=Fn11437(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
T=0
*_u8(a,uint32(k)+28)=uint8(T)
*_i64(a,uint32(k)+20)=8389754676499669795
*_i32(a,uint32(k)+16)=8
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=k
return T
h:f=Fn11438(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(f)+16)=14
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
S=0
*_u8(a,uint32(f)+34)=uint8(S)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
ay= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(f)+20)=ay
az= *(*int64)(unsafe.Add(a,_consts[16]))
*_i64(a,uint32(f)+26)=az
return S
i:P= *_i32(a,uint32(b)+8)
r=Fn37997(m,P)
a=m.M
s=Fn11462(m,(r+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(s)+16)=r
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
Q=s+20
if r!=0{goto w
}
x: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=s
R=0
*_u8(a,uint32(r+Q))=uint8(R)
return R
m:y= *_i32(a,uint32(b)+8)
if y==0{goto v
}
p=Fn37997(m,y)
a=m.M
q=Fn11462(m,(p+28)&-8)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(q)+16)=p
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
N=q+20
if p!=0{goto y
}
z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=q
O=0
*_u8(a,uint32(p+N))=uint8(O)
return O
o:H= *_i32(a,uint32(b)+36)
if H==0{goto e
}
w= *_i32(a,uint32(H)+12)
if w==0{goto e
}
x=Fn37997(m,w)
a=m.M
c=Fn11465(m,1,x,32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(c)+16)=x+6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
ai=58
*_u8(a,uint32(c)+25)=uint8(ai)
aj= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(c)+20)=aj
ak=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
*_u8(a,uint32(c)+24)=uint8(ak)
I=x+1
if I!=0{goto A
}
B: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
return 0
p:E=1
goto s
q:C=0
goto r
t:G=6
goto u
e:J= *_i32(a,uint32(b)+8)
n=Fn37997(m,J)
a=m.M
o=Fn11462(m,(n+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
K=o+20
if n!=0{goto C
}
D: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=o
L=0
*_u8(a,uint32(n+K))=uint8(L)
return L
A:base.MemoryCopy(m,c+26,w,I)
goto B
C:base.MemoryCopy(m,K,J,n)
goto D
y:base.MemoryCopy(m,N,y,p)
goto z
w:base.MemoryCopy(m,Q,P,r)
goto x
}
func Fn1708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var E,av,e,h,aw,F,ax,G,c,ay,H,az,I,aA,J,aB int32
var K,aC,n,aD,L,aE,N,aF,o,v,aG,j,aH,O,aI,k int32
var aJ,P,aK,aL,Q,aM,aN,aO,R,S,p,T,aP,aQ,aR,U int32
var aS,aT,aU,V,aV,W,X,w,aW,f,i,aX,Y,aY,Z,b int32
var aZ,a0,aa,a1,ab,a2,a3,ac,a4,ad,a5,a6,ae,a7,af,a8 int32
var x,ag,a9,ba,ah,bb,bc,ai,bd,be,q,aj,bf,bg,ak,bh int32
var bi,bj,bk,d,bl,bm,al,bn,bo,r,bp,l,bq,br,bs,s int32
var bt,bu,bv,g,t,bw,bx,by,am,bz,an,bA,bB,bC,bD,ao int32
var bE,bF,bG,ap,bH,bI,bJ,bK,bL,aq,bM,bN,y,z,bO,bP int32
var bQ,ar,bR,bS,as,u,at,bT,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var A,B,C,D,au,b2 int64
_,_=bi,bV
E=0
av=m.G0
e=av-16
m.G0=e
base.MemoryFill(m,l0,E,int32(168))
if l0==E{goto b
}
h=Fn4327(m,12288)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+24)=h
if h==0{goto b
}
*_i32(a,uint32(l0)+32)=h
*_i32(a,uint32(l0)+28)=h+12288
F=0
*_i32(a,uint32(h)+8)=F
*_i64(a,uint32(h))=0
*_u8(a,uint32(l0)+162)=uint8(F)
ax= *_i32(a,uint32(l0)+32)
G=1
*_u8(a,uint32(ax)+8)=uint8(G)
c=Fn4329(m,G,60)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if c==0{v=3
goto f
}
H=Fn3740(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(c))=H
I=Fn3758(m,H,128,72)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if I!=0{o=I
goto c
}
J=Fn3747(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(c)+8)=J
K=Fn3776(m,J,4096)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if K!=0{o=K
goto c
}
n=Fn4327(m,1024)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+32)=n
if n==0{v=2
goto f
}
*_i32(a,uint32(c)+36)=n
*_i32(a,uint32(c)+40)=n+1024
L=Fn3740(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(c)+4)=L
N=Fn3741(m,L,16,8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if N!=0{o=N
goto c
}
A=0
*_i64(a,uint32(c)+44)=A
*_i64(a,uint32(c)+12)=A
*_i64(a,uint32(c)+50)=A
o=0
c:v=o
f:if v!=0{goto b
}
aG=1
*_u8(a,uint32(l0)+162)=uint8(aG)
j=Fn4327(m,6656)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l0)+12)=j
if j==0{goto b
}
*_i32(a,uint32(l0)+20)=j
*_i32(a,uint32(j)+16)=0
*_i64(a,uint32(l0)+124)=17592186044416
*_i32(a,uint32(l0)+16)=j+6656
O=Fn4327(m,4096)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+120)=O
if O==0{goto b
}
k=Fn4329(m,1,24)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l0)+132)=k
if k!=0{goto n
}
S=3
o:if S!=0{goto b
}
p=0
*_i32(a,uint32(l0)+44)=p
*_i32(a,uint32(l0))=c
*_i32(a,uint32(l0)+164)=p
*_i32(a,uint32(l0)+136)=p
*_i64(a,uint32(l0)+36)=0
*_u8(a,uint32(l0)+161)=uint8(p)
*_i32(a,uint32(l0)+104)=28
b:B=0
*_i64(a,uint32(l1)+16)=B
*_i64(a,uint32(l1)+8)=B
*_i64(a,uint32(l1))=B
T=Fn3740(m)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l1)+4)=T
aQ=Fn3758(m,T,128,36)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto g
}
U=Fn3740(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+8)=U
aT=Fn3758(m,U,64,40)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto g
}
*_i32(a,uint32(l1)+16)=0
g:V= *_i32(a,uint32(l3)+4)
if V!=0{goto p
}
X=4
q: *_i32(a,uint32(l1)+16)=X
w=l2+20
aW= *_i32(a,uint32(l2)+16)
f= *_i32(a,uint32(l0)+4)
if f==0{goto r
}
D=0
*_i64(a,uint32(f))=D
aY=0
*_u16(a,uint32(f)+25)=uint16(aY)
*_i64(a,uint32(f)+8)=D
*_i64(a,uint32(f)+16)=D
s:Z= *_i32(a,uint32(l0)+8)
if Z!=0{goto h
}
b=Fn3740(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+8)=b
if b==0{q=5
goto i
}
a0= *_i32(a,uint32(b))
if a0==0{goto t
}
u:a3= *_i32(a,uint32(b)+8)
if a3==0{goto v
}
w:a6= *_i32(a,uint32(b)+4)
if a6==0{goto x
}
y: *_i32(a,uint32(b)+12)=1
q=0
i: *_i32(a,uint32(l0)+164)=q
if q==0{goto h
}
if f==0{goto z
}
A:bh= *_i32(a,uint32(l0)+8)
bi=Fn3804(m,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
u=0
j:if u!=0{goto d
}
at= *_i32(a,uint32(l0)+132)
bT= *_i32(a,uint32(at)+8)
if bT!=0{goto B
}
Fn1427(m,12,8639733,1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
d:m.G0=e+16
return u
a:return 0
n:P=Fn3741(m,k,64,12)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if P!=0{goto C
}
aL=1
*_u8(a,uint32(k)+20)=uint8(aL)
Q=Fn3747(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(k)+16)=Q
aN=Fn3776(m,Q,4096)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
R=aN
D:S=R
goto o
C:R=P
goto D
p:aV=int32(*_u16(a,uint32(V)+24))
if uint32(aV)<256{goto E
}
W=12
F:X=W
goto q
E:W=4
goto F
r:i=Fn4329(m,1,28)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(l0)+4)=i
if i==0{*_i32(a,uint32(l0)+164)=3
u=0
goto j
}
C=0
*_i64(a,uint32(i))=C
*_i64(a,uint32(i)+8)=C
*_i64(a,uint32(i)+16)=C
Y=0
*_u16(a,uint32(i)+25)=uint16(Y)
*_i32(a,uint32(l0)+164)=Y
goto s
h:bk= *_i32(a,uint32(l0)+136)
switch bk{case 0:goto G
case 1:goto H
default:}
d= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(d)+8)
Fn3777(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
al= *_i32(a,uint32(d)+4)
if al!=0{goto I
}
J:bn= *_i32(a,uint32(d))
Fn3759(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
r=0
*_i32(a,uint32(d)+28)=r
au=0
*_i64(a,uint32(d)+20)=au
*_i64(a,uint32(d)+12)=au
*_i32(a,uint32(d)+52)=r
*_i32(a,uint32(d)+44)=r
bp= *_i32(a,uint32(d)+32)
*_i32(a,uint32(d)+36)=bp
l= *_i32(a,uint32(l0)+132)
if l==r{goto k
}
if l!=0{goto K
}
L:bq=int32(*_u8(a,uint32(l)+20))
if bq!=1{goto k
}
br= *_i32(a,uint32(l)+16)
Fn3777(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
k:s=0
*_i32(a,uint32(l0)+164)=s
*_i32(a,uint32(l0)+136)=s
*_u8(a,uint32(l0)+161)=uint8(s)
*_i32(a,uint32(l0)+124)=s
bt= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+20)=bt
bu= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+32)=bu
bv= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+44)=bv
G:g=0
*_i32(a,uint32(l0)+164)=g
*_i32(a,uint32(l0)+136)=1
t= *_i32(a,uint32(l0))
*_u8(a,uint32(t)+56)=uint8(g)
*_i32(a,uint32(t)+28)=w
*_i32(a,uint32(t)+20)=w
*_i32(a,uint32(t)+24)=w+aW
bw=Fn3868(m,l0,21374436,g,g,g)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{y=g
goto l
}
by=1
*_u8(a,uint32(l0)+160)=uint8(by)
M:am= *_i32(a,uint32(l0)+20)
bz= *_i32(a,uint32(l0))
an=Fn3907(m,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if an==0{goto N
}
bD= *_i32(a,uint32(am))
ao=m.T0[bD].(func(*base.Module,int32,int32,int32)int32)(m,l0,an,am)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if ao!=0{goto m
}
O:bF=int32(*_u8(a,uint32(l0)+161))
if bF!=1{goto P
}
bG=0
*_u8(a,uint32(l0)+161)=uint8(bG)
Q:bL=int32(*_u8(a,uint32(l0)+160))
if bL!=0{goto M
}
P:aq= *_i32(a,uint32(l0)+164)
*_i32(a,uint32(l0)+164)=aq
if aq!=0{y=g
goto l
}
bM= *_i32(a,uint32(l0)+4)
bN= *_i32(a,uint32(bM))
y=bN
l: *_i32(a,uint32(l0)+136)=3
z=y
R:if z|Z==0{goto S
}
T:if f==0{goto U
}
V:u=z
goto j
e:ag= *_i32(a,uint32(b))
if ag!=0{goto W
}
X:ah= *_i32(a,uint32(b)+4)
if ah!=0{goto Y
}
Z:ai= *_i32(a,uint32(b)+8)
if ai!=0{goto aa
}
ab:q=x
goto i
t:aa=Fn3740(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b))=aa
ab=Fn3758(m,aa,256,52)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if ab!=0{x=ab
goto e
}
goto u
v:ac=Fn3747(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+8)=ac
ad=Fn3776(m,ac,24576)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if ad!=0{x=ad
goto e
}
goto w
x:ae=Fn3747(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+4)=ae
af=Fn3776(m,ae,4096)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if af!=0{x=af
goto e
}
goto y
W:a9=Fn3760(m,ag)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b))=a9
goto X
Y:bb=Fn3778(m,ah,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+4)=bb
goto Z
aa:bd=Fn3778(m,ai,1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b)+8)=bd
goto ab
z:aj= *_i32(a,uint32(l0)+4)
if aj!=0{goto ac
}
ak=0
ad: *_i32(a,uint32(l0)+4)=ak
goto A
ac:bf=Fn4330(m,aj)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ak=bf
goto ad
H: *_i32(a,uint32(l0)+164)=9
z=0
goto R
I: *_i32(a,uint32(al)+8)=0
goto J
K: *_i32(a,uint32(l)+8)=0
goto L
m:ap= *_i32(a,uint32(l0)+20)
bH= *_i32(a,uint32(ap)+16)
bI= *_i32(a,uint32(ap)+4)
bJ=m.T0[bI].(func(*base.Module,int32,int32,int32)int32)(m,l0,ao,bH)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ==0{goto m
}
goto Q
N:bB= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(bB)+52)
*_i32(a,uint32(l0)+164)=bC
goto O
S:bO= *_i32(a,uint32(l0)+8)
bP=Fn3804(m,bO)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(l0)+8)=bP
goto T
U:ar= *_i32(a,uint32(l0)+4)
if ar!=0{goto ae
}
as=0
af: *_i32(a,uint32(l0)+4)=as
goto V
ae:bR=Fn4330(m,ar)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
as=bR
goto af
B:bU= *_i32(a,uint32(at))
b2= *_i64(a,uint32(bU))
*_i64(a,uint32(e))=base.I64_rotl(b2,int64(32))
bV=Fn13850(m,e+12,0,9519164,e)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(e)+12)
Fn1427(m,12,bX,1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *_i32(a,uint32(e)+12)
Fn11415(m,bZ)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
goto d
goto d
}
func Fn2734(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var at,bu,au,S,bv,bw,av,bx,aw,r,by,bz,bA,bB,ax,bC int32
var ay,d,s,az,aA,aB,T,e,U,V,t,u,v,w,W,X int32
var Y,x,Z,aa,ab,y,aC,aD,aE,aF,ac,ad,ae,aG,z,af int32
var ag,aH,j,ah,A,B,C,k,ai,f,g,bD,l,bE,D,aI int32
var E,aJ,F,aK,G,aL,n,h,bF,aM,aN,aO,aP,aQ,aj,o int32
var aR,aS,ak,aT,al,aU,aV,aW,b,H,I,J,K,aX,aY,aZ int32
var a0,a1,a2,bG,L,p,am,i,a3,a4,a5,a6,N,O,P,a7 int32
var Q,a8,a9,ba,bb,bH,c,bc,bd,an,ao,ap,aq,be,R,ar int32
var bf,bg,bh,bi,bj,bk,bl,as,bm,bI,bn,bJ,bK,bo,bL,bM int32
var bp,bN,bO,bP,bq,q,br,bQ,bR,bS,bs,bT,bU,bt int32
_,_,_=bD,bE,bF
at=0
if l2<=at{goto a
}
if l3== -7{goto i
}
au=l3
j:S= *_i32(a,uint32(l0)+uint32(_consts[19]))
if S==0{goto k
}
if l2<=S{goto e
}
aw=S
l:r=aw<<1
if r<l2{aw=r
goto l
}
*_i32(a,uint32(l0)+uint32(_consts[19]))=r
by=Fn2686(m,4,r)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
if by!=0{goto a
}
bA= *_i32(a,uint32(l0)+uint32(_consts[20]))
bB= *_i32(a,uint32(l0)+uint32(_consts[19]))
ax=Fn2757(m,bA,bB<<2)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[20]))=ax
if ax==0{goto a
}
e:ay=1
d= *_i32(a,uint32(l1)+4)
if l2==ay{goto m
}
s=l2-1
az=3
aA=s&az
aB=l2-2
if uint32(aB)<uint32(az){goto n
}
T=d
e=l1+36
U=d
V=at
o:t= *_i32(a,uint32(e))
u= *_i32(a,uint32(e-8))
v= *_i32(a,uint32(e-16))
w= *_i32(a,uint32(e-24))
if U<w{goto p
}
W=U
q:if W<v{goto r
}
X=W
s:if X<u{goto t
}
Y=X
u:if Y<t{goto v
}
x=Y
w:if w<T{goto x
}
Z=T
y:if v<Z{goto z
}
aa=Z
A:if u<aa{goto B
}
ab=aa
C:if t<ab{goto D
}
y=ab
E:aC=V+4
if s&-4!=aC{T=y
e=e+32
U=x
V=aC
goto o
}
if aA==0{j=y
ah=x
goto F
}
aD=y
aE=V+5
aF=x
G:ac=aD
ad=aE<<3+l1+4
ae=aF
aG=aA
H:z= *_i32(a,uint32(ad))
if ae<z{goto I
}
af=ae
J:if z<ac{goto K
}
ag=ac
L:aH=aG-1
if aH!=0{ac=ag
ad=ad+8
ae=af
aG=aH
goto H
}
j=ag
ah=af
F:if j!=ah{aj=j
o=ah
goto f
}
A= *_i32(a,uint32(l1))
if aB==0{goto M
}
B=A
C=l1+16
k=A
ai=0
N:f= *_i32(a,uint32(C))
g= *_i32(a,uint32(C-8))
bD=base.B2i32(g<k)
if g<k{goto O
}
l=k
P:bE=base.B2i32(f<l)
if f<l{goto Q
}
D=l
R:if B<g{goto S
}
aI=B
T:if g<k{goto U
}
E=aI
V:if E<f{goto W
}
aJ=E
X:if f<l{goto Y
}
F=aJ
Z:aK=ai+2
if s&-2!=aK{B=F
C=C+16
k=D
ai=aK
goto N
}
if s&1==0{aP=F
aQ=D
goto aa
}
G=F
aL=ai+3
n=D
ab:h= *_i32(a,uint32(l1+aL<<3))
bF=base.B2i32(h<n)
if h<n{goto ac
}
aM=n
ad:if G<h{goto ae
}
aN=G
af:if h<n{goto ag
}
aO=aN
ah:aP=aO
aQ=aM
aa:Fn2726(m,l0,aQ,j,aP,j,l3)
a=m.M
return
a:return
i:bu= *_i32(a,uint32(l0)+uint32(_consts[21]))
au=bu
goto j
k:bv=Fn2686(m,4,l2)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if bv!=0{goto a
}
av=Fn11474(m,l2<<2)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[20]))=av
if av==0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[19]))=l2
goto e
b:return
f:aR=l1+4
aS= *_i32(a,uint32(l0)+uint32(_consts[22]))
if aS<aj{goto ai
}
ak=aS
aj:aT= *_i32(a,uint32(l0)+uint32(_consts[23]))
if o<aT{goto ak
}
al=aT
al:if ak<=al{goto am
}
an:if l3!= -7{goto a
}
bL= *_i32(a,uint32(l1))
bM= *_i32(a,uint32(l1)+4)
bp=l1+l2<<3
bN= *_i32(a,uint32(bp-8))
bO= *_i32(a,uint32(bp-4))
bP= *_i32(a,uint32(l0)+uint32(_consts[21]))
Fn2727(m,l0,bL,bM,bN,bO,bP)
a=m.M
if l2==1{goto a
}
bq=l2-1
q=aR
ao:br=4
bQ= *_i32(a,uint32(q-br))
bR= *_i32(a,uint32(q))
bS= *_i32(a,uint32(q+br))
bs=q+8
bT= *_i32(a,uint32(bs))
bU= *_i32(a,uint32(l0)+uint32(_consts[21]))
Fn2727(m,l0,bQ,bR,bS,bT,bU)
a=m.M
bt=bq-1
if bt!=0{bq=bt
q=bs
goto ao
}
goto a
m:aj=d
o=d
goto f
n:aD=d
aE=ay
aF=d
goto G
p:W=w
goto q
r:X=v
goto s
t:Y=u
goto u
v:x=t
goto w
x:Z=w
goto y
z:aa=v
goto A
B:ab=u
goto C
D:y=t
goto E
I:af=z
goto J
K:ag=z
goto L
M:G=A
aL=1
n=A
goto ab
O:l=g
goto P
Q:D=f
goto R
S:aI=g
goto T
U:E=B
goto V
W:aJ=f
goto X
Y:F=E
goto Z
ac:aM=h
goto ad
ae:aN=h
goto af
ag:aO=G
goto ah
ai:ak=aj
goto aj
ak:al=o
goto al
am:aU=1
aV=l1+l2<<3
aW=aV-8
b=ak
ap:H= *_i32(a,uint32(aV-4))
I= *_i32(a,uint32(aR))
if H<I{goto aq
}
if H<=I{L=0
goto c
}
J=H
K=I
aX=aW
aY=l1
ar:aZ= *_i32(a,uint32(aX))
if base.B2i32(K<=b)&base.B2i32(b<J)==0{goto as
}
a1= *_i32(a,uint32(aY))
a2=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_s((aZ-a1)*(b-K)),base.F32_convert_i32_s(J-K))),float64(0.5)),base.F64_convert_i32_s(a1)))
at:bG= *_i32(a,uint32(l0)+uint32(_consts[20]))
*_i32(a,uint32(bG))=a2
L=1
c:if l2==aU{goto g
}
p=l1+12
am=1
i=L
a3=l2-aU
au:a4=p-4
a5=8
a6=l1+am<<3-a5
N= *_i32(a,uint32(p-a5))
O= *_i32(a,uint32(p))
if N<O{goto av
}
if N<=O{c=i
goto d
}
P=N
a7=a6
Q=O
a8=a4
aw:a9= *_i32(a,uint32(a7))
if b<Q{goto h
}
if P<=b{goto h
}
ba= *_i32(a,uint32(a8))
bb=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_s((a9-ba)*(b-Q)),base.F32_convert_i32_s(P-Q))),float64(0.5)),base.F64_convert_i32_s(ba)))
ax:bH= *_i32(a,uint32(l0)+uint32(_consts[20]))
*_i32(a,uint32(bH+i<<2))=bb
c=i+1
d:bc=1
bd=a3-bc
if bd!=0{p=p+8
am=am+bc
i=c
a3=bd
goto au
}
if c<2{goto g
}
an= *_i32(a,uint32(l0)+uint32(_consts[20]))
ao=1
ap=2
aq=an
ay:be= *_i32(a,uint32(an+ao<<2))
R=aq
ar=ap
az:bf= *_i32(a,uint32(R))
if bf<=be{goto aA
}
bg=4
*_i32(a,uint32(R+bg))=bf
bh=1
bi=ar-bh
if bh<bi{R=R-bg
ar=bi
goto az
}
bj=0
aB: *_i32(a,uint32(an+bj<<2))=be
bk=1
bl=ao+bk
if bl!=c{ao=bl
ap=ap+bk
aq=aq+4
goto ay
}
as=4
bm=0
aC:bI= *_i32(a,uint32(l0)+uint32(_consts[20]))
bn=bI+as
bJ= *_i32(a,uint32(bn-4))
bK= *_i32(a,uint32(bn))
Fn2726(m,l0,bJ,b,bK,b,au)
a=m.M
bo=bm+2
if bo<c-1{as=as+8
bm=bo
goto aC
}
g:if b!=al{b=b+1
goto ap
}
goto an
aq:J=I
K=H
aX=l1
aY=aW
goto ar
as:a0=0
if b!=o{L=a0
goto c
}
if J==b{a2=aZ
goto at
}
L=a0
goto c
av:P=O
a7=a4
Q=N
a8=a6
goto aw
h:if b!=o{c=i
goto d
}
if P!=b{c=i
goto d
}
bb=a9
goto ax
aA:bj=ar-1
goto aB
}
func Fn2741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var aJ,bE,b,bF,bG,bH,bI,n,o,aK,aL,aM,aN,bJ,bK,w int32
var P,Q,aj,aO,aP,x,R,S,ak,T,bL,f,y,U,bM,g int32
var z,p,bN,A,bO,aQ,aR,V,W,aS,aT,bP,aU,bQ,al,X int32
var bR,bS,aV,aW,aX,Y,Z,aY,aZ,bT,a0,bU,am,aa,bV,bW int32
var a1,a2,a3,a4,an,d,a5,ao,a6,i,c,a7,B,bX,a8,bY int32
var a9,ap,bZ,b0,b1,b2,b3,b4,C,b5,b6,b7,b8,b9,j,D int32
var ba,ca,bb,aq,cb,cc,cd,ab,ce,cf,cg,ch,bc,ci,cj,q int32
var ck,ac,cl,cm,cn,co,cp,cq,bd,cr,cs,ct,cu,cv,h,cw int32
var cx,ar,as,at,au,av,be,cy,E,bf,k,r,ad,ae,F,cz int32
var cA,cB,bg,cC,bh,cD,bi,cE,bj,aw,s,G,af,bk,ax,H int32
var bl,ay,I,bm,bn,az,aA,aB,aC,bo,cF,J,bp,l,t,ag int32
var ah,K,cG,cH,cI,bq,cJ,br,cK,bs,cL,bt,aD,u,L,ai int32
var bu,aE,N,bv,aF,aG,O,aH,aI,cM,v,bw,bx,by,bz,bA int32
var bB,cN,bC,bD,cO,e int32
aJ=0
bE=m.G0
b=bE-1024
m.G0=b
bF=Fn2686(m,4,l8)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
if bF!=0{e=b
goto a
}
bH=Fn2686(m,4,l9)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if bH!=0{e=b
goto a
}
if l6<=0{e=b
goto a
}
if l7<=0{e=b
goto a
}
if l8<=0{e=b
goto a
}
if l9<=0{e=b
goto a
}
n= *_i32(a,uint32(l0)+4)
if n<=l2{e=b
goto a
}
o= *_i32(a,uint32(l0)+8)
if o<=l3{e=b
goto a
}
aK=l2+l6
if aK<=0{e=b
goto a
}
aL=l3+l7
if aL<=0{e=b
goto a
}
if 0<=l2{goto p
}
aM=0
aN=aM-l2*l8
bJ=base.I32_div_s(aN,l6)
bK=base.I32_div_u_s(aN,l6)
w=aM
P=bK+l4
Q=l8-bJ
aj=aK
q:if 0<=l3{goto r
}
aO=0
aP=base.I32_div_s(aO-l3*l9,l7)
x=aO
R=l5+aP
S=l9-aP
ak=aL
s:T=w+aj
if n<T{goto t
}
f=Q
y=aj
u:U=x+ak
if o<U{goto v
}
g=S
z=ak
w:if y<=0{e=b
goto a
}
if z<=0{e=b
goto a
}
p=Fn11474(m,f<<2)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
if p==0{e=b
goto a
}
A=Fn11474(m,g<<2)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
if A==0{goto x
}
if f<=0{goto j
}
if f!=1{goto y
}
X=aJ
z:bR=base.I32_div_u_s((X+1)*y,f)
bS=base.I32_div_u_s(y*X,f)
*_i32(a,uint32(p+X<<2))=bR-bS
j:if 0<g{goto A
}
B:Fn11415(m,p)
a=m.M
cN=m.ExcPending
if cN!=0{goto b
}
bC=A
bD=b
C:Fn11415(m,bC)
a=m.M
cO=m.ExcPending
if cO!=0{goto b
}
e=bD
a:m.G0=e+1024
return
b:return
p:w=l2
P=l4
Q=l8
aj=l6
goto q
r:x=l3
R=l5
S=l9
ak=l7
goto s
t:bL=base.I32_div_s((T-n)*Q,l6)
f=Q-bL
y=n-w
goto u
v:bM=base.I32_div_s((U-o)*S,l7)
g=S-bM
z=o-x
goto w
x:bC=p
bD=b
goto C
y:if n<T{goto D
}
aQ=T
E:aR=1
V=0
W=p
aS=aJ
F:aT=V+(aQ<<(uint(aR)%32)-w<<(uint(aR)%32))
bP=base.I32_div_u_s(aT,f)
aU=base.I32_div_u_s(V+y,f)
*_i32(a,uint32(W+4))=bP-aU
bQ=base.I32_div_u_s(V,f)
*_i32(a,uint32(W))=aU-bQ
al=aS+2
if f&2147483646!=al{V=aT
W=W+8
aS=al
goto F
}
if f&1==0{goto j
}
X=al
goto z
D:aQ=n
goto E
A:aV=0
if g!=1{goto G
}
aa=aV
H:bV=base.I32_div_u_s((aa+1)*z,g)
bW=base.I32_div_u_s(aa*z,g)
*_i32(a,uint32(A+aa<<2))=bV-bW
I:base.MemoryFill(m,b,int32(255),int32(1024))
a1=l1+2064
a2=l1+1040
a3=l1+16
a4=l1+6200
an=x
d=R
J:a5= *_i32(a,uint32(A+(d-R)<<2))
if 0<a5{goto K
}
bA=an
L:bB=d+1
if bB<R+g{an=bA
d=bB
goto J
}
goto B
G:if o<U{goto M
}
aW=U
N:aX=1
Y=0
Z=A
aY=aV
O:aZ=Y+(aW<<(uint(aX)%32)-x<<(uint(aX)%32))
bT=base.I32_div_u_s(aZ,g)
a0=base.I32_div_u_s(Y+z,g)
*_i32(a,uint32(Z+4))=bT-a0
bU=base.I32_div_u_s(Y,g)
*_i32(a,uint32(Z))=a0-bU
am=aY+2
if g&2147483646!=am{Y=aZ
Z=Z+8
aY=am
goto O
}
if g&1==0{goto I
}
aa=am
goto H
M:aW=o
goto N
K:ao=an
a6=0
P:if 0<f{goto Q
}
R:bx=1
by=ao+bx
bz=a6+bx
if bz<a5{ao=by
a6=bz
goto P
}
bA=by
goto L
Q:i=w
c=P
S:a7=p+(c-P)<<2
B= *_i32(a,uint32(a7))
if B==0{v=i
goto c
}
bX= *_i32(a,uint32(l0)+uint32(_consts[24]))
if bX!=0{goto T
}
ac=0
cl= *_i32(a,uint32(l1)+uint32(_consts[22]))
if d<cl{h=ac
goto d
}
cm= *_i32(a,uint32(l1)+uint32(_consts[23]))
if cm<d{h=ac
goto d
}
cn= *_i32(a,uint32(l1)+uint32(_consts[25]))
if c<cn{h=ac
goto d
}
co= *_i32(a,uint32(l1)+uint32(_consts[26]))
if co<c{h=ac
goto d
}
cp= *_i32(a,uint32(l1)+uint32(_consts[24]))
if cp!=0{goto U
}
ct= *_i32(a,uint32(l1))
cu= *_i32(a,uint32(ct+d<<2))
cv=int32(*_u8(a,uint32(cu+c)))
h=cv
d:cw= *_i32(a,uint32(l1)+uint32(_consts[27]))
if h==cw{goto V
}
cx= *_i32(a,uint32(l1)+uint32(_consts[24]))
if cx!=0{goto W
}
I=h<<2
bm=b+I
bn= *_i32(a,uint32(bm))
if bn!= -1{O=bn
goto e
}
if l0!=l1{goto X
}
aG=h
Y: *_i32(a,uint32(bm))=aG
O=aG
e:if B<=0{v=i
goto c
}
aH=0
Z:Fn2721(m,l0,i+aH,ao,O)
a=m.M
aI=aH+1
cM= *_i32(a,uint32(a7))
if aI<cM{aH=aI
goto Z
}
v=i+aI
c:bw=c+1
if bw<P+f{i=v
c=bw
goto S
}
goto R
T:a8= *_i32(a,uint32(l1)+uint32(_consts[22]))
bY= *_i32(a,uint32(l1)+uint32(_consts[24]))
if bY==0{goto aa
}
ab=0
if d<a8{q=ab
goto f
}
ce= *_i32(a,uint32(l1)+uint32(_consts[23]))
if ce<d{q=ab
goto f
}
cf= *_i32(a,uint32(l1)+uint32(_consts[25]))
if c<cf{q=ab
goto f
}
cg= *_i32(a,uint32(l1)+uint32(_consts[26]))
if cg<c{q=ab
goto f
}
ch= *_i32(a,uint32(l1)+uint32(_consts[28]))
bc=2
ci= *_i32(a,uint32(ch+d<<(uint(bc)%32)))
cj= *_i32(a,uint32(ci+c<<(uint(bc)%32)))
q=cj
f:ck= *_i32(a,uint32(l1)+uint32(_consts[27]))
if ck!=q{O=q
goto e
}
v=i+B
goto c
aa:a9=0
if d<a8{goto ab
}
ap=0
bZ= *_i32(a,uint32(l1)+uint32(_consts[23]))
if bZ<d{j=ap
D=a9
goto g
}
b0= *_i32(a,uint32(l1)+uint32(_consts[25]))
if c<b0{C=0
goto k
}
b1= *_i32(a,uint32(l1)+uint32(_consts[26]))
if b1<c{C=0
goto k
}
b2= *_i32(a,uint32(l1))
b3= *_i32(a,uint32(b2+d<<2))
b4=int32(*_u8(a,uint32(b3+c)))
C=b4
k:b5= *_i32(a,uint32(l1)+uint32(_consts[25]))
if c<b5{j=ap
D=C
goto g
}
b6= *_i32(a,uint32(l1)+uint32(_consts[26]))
if b6<c{j=ap
D=C
goto g
}
b7= *_i32(a,uint32(l1))
b8= *_i32(a,uint32(b7+d<<2))
b9=int32(*_u8(a,uint32(b8+c)))
j=b9
D=C
g:ba= *_i32(a,uint32(l1)+uint32(_consts[27]))
if j!=ba{goto ac
}
bb=2130706432
ad:if D!=ba{goto ae
}
v=i+B
goto c
ab:j=0
D=a9
goto g
ac:ca= *_i32(a,uint32(a4+j<<2))
bb=ca<<24
goto ad
ae:aq=j<<2
cb= *_i32(a,uint32(a3+aq))
cc= *_i32(a,uint32(aq+a2))
cd= *_i32(a,uint32(aq+a1))
O=cb<<16+bb+cc<<8+cd
goto e
U:cq= *_i32(a,uint32(l1)+uint32(_consts[28]))
bd=2
cr= *_i32(a,uint32(cq+d<<(uint(bd)%32)))
cs= *_i32(a,uint32(cr+c<<(uint(bd)%32)))
h=cs
goto d
V:v=i+B
goto c
W:ar=255
as=int32(uint32(h)>>16)&ar
at=int32(uint32(h)>>8)&ar
au=h&ar
av=int32(uint32(h)>>24)&127
be=0
cy= *_i32(a,uint32(l0)+uint32(_consts[24]))
if cy==be{goto af
}
ay=at<<8+as<<16+au+av<<24
l:O=ay
goto e
af:E= *_i32(a,uint32(l0)+12)
if 0<E{goto ag
}
ah: *_i32(a,uint32(l0)+12)=E+1
ax=E
ai:H=l0+ax<<2
*_i32(a,uint32(H+1040))=at
*_i32(a,uint32(H+16))=as
*_i32(a,uint32(H+2064))=au
*_i32(a,uint32(H)+uint32(_consts[29]))=av
*_i32(a,uint32(H+3088))=0
ay=ax
goto l
m:ay=bl
goto l
ag:bf= -1
k=l0+6200
r=be
ad=bf
ae=bf
F=260100
aj:cz= *_i32(a,uint32(k-3112))
if cz!=0{goto ak
}
cA= *_i32(a,uint32(l0)+uint32(_consts[27]))
if r==cA{s=ad
G=ae
af=F
goto h
}
cB= *_i32(a,uint32(k-5160))
bg=cB-at
cC= *_i32(a,uint32(k-6184))
bh=cC-as
cD= *_i32(a,uint32(k-4136))
bi=cD-au
cE= *_i32(a,uint32(k))
bj=cE-av
aw=bg*bg+bh*bh+bi*bi+bj*bj
if F<=aw{s=ad
G=ae
af=F
goto h
}
if aw!=0{s=ad
G=r
af=aw
goto h
}
bl=r
goto m
al:if s!= -1{ax=s
goto ai
}
if E==256{bl=G
goto m
}
goto ah
h:bk=r+1
if E!=bk{k=k+4
r=bk
ad=s
ae=G
F=af
goto aj
}
goto al
ak:s=r
G=ae
af=F
goto h
X:az= *_i32(a,uint32(I+a3))
aA= *_i32(a,uint32(I+a2))
aB= *_i32(a,uint32(I+a1))
aC= *_i32(a,uint32(I+a4))
bo=0
cF= *_i32(a,uint32(l0)+uint32(_consts[24]))
if cF==bo{goto am
}
aF=aA<<8+az<<16+aB+aC<<24
n:aG=aF
goto Y
am:J= *_i32(a,uint32(l0)+12)
if 0<J{goto an
}
ao: *_i32(a,uint32(l0)+12)=J+1
aE=J
ap:N=l0+aE<<2
*_i32(a,uint32(N+1040))=aA
*_i32(a,uint32(N+16))=az
*_i32(a,uint32(N+2064))=aB
*_i32(a,uint32(N)+uint32(_consts[29]))=aC
*_i32(a,uint32(N+3088))=0
aF=aE
goto n
o:aF=bv
goto n
an:bp= -1
l=l0+6200
t=bo
ag=bp
ah=bp
K=260100
aq:cG= *_i32(a,uint32(l-3112))
if cG!=0{goto ar
}
cH= *_i32(a,uint32(l0)+uint32(_consts[27]))
if t==cH{u=ag
L=ah
ai=K
goto i
}
cI= *_i32(a,uint32(l-5160))
bq=cI-aA
cJ= *_i32(a,uint32(l-6184))
br=cJ-az
cK= *_i32(a,uint32(l-4136))
bs=cK-aB
cL= *_i32(a,uint32(l))
bt=cL-aC
aD=bq*bq+br*br+bs*bs+bt*bt
if K<=aD{u=ag
L=ah
ai=K
goto i
}
if aD!=0{u=ag
L=t
ai=aD
goto i
}
bv=t
goto o
as:if u!= -1{aE=u
goto ap
}
if J==256{bv=L
goto o
}
goto ao
i:bu=t+1
if J!=bu{l=l+4
t=bu
ag=u
ah=L
K=ai
goto aq
}
goto as
ar:u=t
L=ah
ai=K
goto i
}
func Fn3252(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,aK,aL,aM,b,r,aN,s,aO,aP,H,I,aQ,t,u,c int32
var aR,J,aS,aT,v,K,L,N,aU,aV,w,x,aW,O,P,aX int32
var Q,y,aY,aZ,R,j,k,l,S,T,U,V,a0,a1,W,X int32
var e,a2,z,A,Y,Z,aa,a3,ab,n,ac,ad,ae,af,ag,ah int32
var o,ai,aj,ak,al,am,an,ao,a4,g,h,a5,ap,a6,B,a7 int32
var aq,a8,ar,a9,d,ba,bb,bc,bd,be,bf,bg,as,at,C,au int32
var bh,av,aw,bi,bj,bk,bl,f,bm,bn,ax,bo,ay,bp,bq,br int32
var bs,az,bt,bu,bv,bw,bx,aA,aB,by,bz,bA,bB,bC,bD,bE int32
var bF,p,bG,bH,bI,bJ,aC,bK,bL,bM,bN,bO int32
var aD,bP,bQ,D,q,bR,aE,aF,E,aG,aH,F,G,bS,aI,bT int64
var aJ,bU int64
_,_=bf,bw
i=0
aK=m.G0
aL=m.G4
if aK-aL<65536{goto n
}
aM=m.G0
b=aM-32
m.G0=b
aD=0
*_i64(a,uint32(b)+16)=aD
*_i64(a,uint32(b)+8)=aD
r= *_i32(a,uint32(l0)+28)
if uint32(r-5)<=4294967292{goto o
}
s=l0+48
aO=int32(*_u8(a,uint32(l0)+56))
if aO==6{goto p
}
H=1
I=Fn11520(m,s,H)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if I!=0{t=I
goto e
}
j=s
k=H
l=4
c:S=j
T=k
U=l
V=9
q:Fn11503(m,V,T,0,U,S)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b:m.G0=b+32
return
n:base.Wasm_trap_unreachable()
for{}
f:if uint64(aG-2147483648)<=18446744069414584319{goto r
}
z=t+20
if c!=0{goto s
}
t:F=base.I64_extend_i32_s(c)
g:if 0<=F{goto u
}
B=0
*_i32(a,uint32(b)+24)=B
*_i32(a,uint32(b)+28)=B
*_i32(a,uint32(b)+4)=B
Fn3088(m,b+28,b+24,z,c,b+4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
aq= *_i32(a,uint32(b)+4)
if 0<aq{goto v
}
d=Fn3266(m,b+4)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+4)
if 0<bb{goto w
}
bc= *_i32(a,uint32(b)+28)
bd= *_i32(a,uint32(b)+24)
Fn34894(m,d,bc,bd,b+4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if E<0{goto x
}
if E==0{goto y
}
as=2381
at= -1
z:C=e
A:au=m.T0[as].(func(*base.Module,int32)int32)(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if au!= -1{goto B
}
if 0<C{goto C
}
Fn34898(m,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
y:f=0
D:G= *_i64(a,uint32(b)+8)
if base.I64_extend_i32_s(c)<=G{goto E
}
if G==0{goto F
}
if 0<=G{goto G
}
bw=Fn34899(m,d)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
bS= *_i64(a,uint32(b)+8)
if bS==0{goto H
}
aI=1
aA=2380
h:aB=m.T0[aA].(func(*base.Module,int32)int32)(m,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if aB== -1{goto I
}
bT= *_i64(a,uint32(b)+8)
aJ=bT+aI
*_i64(a,uint32(b)+8)=aJ
if aJ!=0{goto h
}
Fn32794(m,d)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
p=aB
i:if p<f{goto J
}
*_i32(a,uint32(b)+4)=0
bJ= *_i32(a,uint32(b)+28)
aC=Fn3090(m,bJ+f<<1,p-f,b+4)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(b)+28)
Fn11415(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if aC==0{goto K
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=aC
goto b
j:aF=base.I64_extend_i32_u(c)
*_i64(a,uint32(b)+8)=aF
e=X
E=aE
aG=aF
goto f
L:W=base.I32_wrap_i64(q)
if w!=0{X=W
aE=q
goto j
}
bR= *_i64(a,uint32(b)+8)
e=W
E=q
aG=bR
goto f
k:Fn11511(m,2,8959646,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
d:q= *_i64(a,uint32(b)+16)
if 18446744069414584320<=uint64(q-2147483648){goto L
}
goto k
M:D= *_i64(a,uint32(b)+16)
if uint64(D-2147483648)<18446744069414584320{goto k
}
X=base.I32_wrap_i64(D)
aE=D
goto j
o:Fn11502(m,2,4)
a=m.M
aN=m.ExcPending
if aN==0{S=i
T=i
U=i
V=1
goto q
}
a:return
e:u=l0- -64
c= *_i32(a,uint32(t)+16)
aR=int32(*_u8(a,uint32(l0)+72))
if aR==4{goto N
}
J=2
aS=Fn11526(m,u,b+16,J)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto l
}
j=u
k=J
l=i
goto c
p:aP= *_i32(a,uint32(s))
t=aP
goto e
l:if r==2{goto M
}
v=l0+80
K=int32(*_u8(a,uint32(l0)+88))
if K!=4{goto O
}
bQ= *_i64(a,uint32(v))
*_i64(a,uint32(b)+8)=bQ
w=0
m:if r!=4{goto d
}
x=l0+96
aW=int32(*_u8(a,uint32(l0)+104))
if aW!=6{goto P
}
Q= *_i32(a,uint32(x))
if Q==0{goto d
}
y=Q
Q:aY= *_i32(a,uint32(y)+16)
aZ=Fn37997(m,y+20)
a=m.M
if aY==aZ{goto d
}
R=4
R:j=x
k=R
l=16
goto c
N:bP= *_i64(a,uint32(u))
*_i64(a,uint32(b)+16)=bP
goto l
S:N=3
aU=Fn11526(m,v,b+8,N)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{j=v
k=N
l=L
goto c
}
w=0
goto m
O:L=1
if K!=L{goto S
}
*_i64(a,uint32(b)+8)=0
w=1
goto m
P:O=4
P=Fn11520(m,x,O)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if P!=0{y=P
goto Q
}
R=O
goto R
r:Fn11511(m,3,8959646,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
s:A=z
Y=c
T:aH= -1
Z=int32(*_i8(a,uint32(A)))
if Z<0{F=aH
goto g
}
aa=A+1
if Z==13{goto U
}
V:ab=Y-1
if ab!=0{A=aa
Y=ab
goto T
}
goto t
U:a3=int32(*_u8(a,uint32(aa)))
if a3==10{F=aH
goto g
}
goto V
u:n= *_i32(a,uint32(b)+8)
ac=b+24
ad=0
*_i32(a,uint32(ac))=ad
if ad<=c{goto W
}
X:ao= *_i32(a,uint32(b)+24)
if ao==0{goto Y
}
g= *_i32(a,uint32(b)+28)
h=Fn11462(m,(g+28)&-8)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
ap=h+20
if g!=0{goto Z
}
aa: *_i32(a,uint32(l1))=h
a6=0
*_u8(a,uint32(g+ap))=uint8(a6)
*_i32(a,uint32(l1)+8)=262
goto b
W:if e<0{goto ab
}
if uint32(e)<uint32(c){goto ac
}
ah=c
ad:o=ah
ae:if n<0{goto af
}
al=c-o
if n<al{goto ag
}
am=al
ah:an=am
ai: *_i32(a,uint32(b+28))=an
*_i32(a,uint32(ac))=o+z
goto X
ab:ae=e+c
af=0
if af<ae{goto aj
}
ag=af
ak:o=ag
goto ae
aj:ag=ae
goto ak
ac:ah=e
goto ad
af:ai=c+n-o
aj=0
if aj<ai{goto al
}
ak=aj
am:an=ak
goto ai
al:ak=ai
goto am
ag:am=n
goto ah
Y:Fn3101(m,1,8552789)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
Z:base.MemoryCopy(m,ap,ao,g)
goto aa
v: *(*int32)(unsafe.Add(a,_consts[30]))=aq
Fn3097(m,0,9382815)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ar= *_i32(a,uint32(b)+28)
if ar!=0{goto an
}
ao: *_i32(a,uint32(l1)+8)=2
goto b
an:Fn11415(m,ar)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto ao
w: *_i32(a,uint32(l1)+8)=2
goto b
x:bf=Fn34899(m,d)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
as=2380
at=1
goto z
B:av=C+at
if av!=0{C=av
goto A
}
f=au
goto D
C:aw= *_i32(a,uint32(b)+28)
if aw!=0{goto ap
}
aq:Fn32794(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
bk= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1))=bk
goto b
ap:Fn11415(m,aw)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto aq
E: *_i32(a,uint32(b)+4)=0
bm= *_i32(a,uint32(b)+28)
bn= *_i32(a,uint32(b)+24)
ax=Fn3090(m,bm+f<<1,bn-f,b+4)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ay= *_i32(a,uint32(b)+28)
if ay!=0{goto ar
}
as:Fn32794(m,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ax==0{goto at
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=ax
goto b
ar:Fn11415(m,ay)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto as
at:br= *_i32(a,uint32(b)+4)
*(*int32)(unsafe.Add(a,_consts[30]))=br
Fn3097(m,0,9370540)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
F:az= *_i32(a,uint32(b)+28)
if az!=0{goto au
}
av:Fn32794(m,d)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
bv= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1))=bv
goto b
au:Fn11415(m,az)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto av
H:Fn32794(m,d)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
p=0
goto i
G:aI= -1
aA=2381
goto h
I:Fn32794(m,d)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bU= *_i64(a,uint32(b)+8)
if!(bU<0){bE= *_i32(a,uint32(b)+24)
p=bE
goto i
}
bB= *_i32(a,uint32(b)+28)
Fn11415(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
bD= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1))=bD
goto b
J:bG= *_i32(a,uint32(b)+28)
Fn11415(m,bG)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(l1)+8)=6
bI= *(*int32)(unsafe.Add(a,_consts[2]))
*_i32(a,uint32(l1))=bI
goto b
K:bN= *_i32(a,uint32(b)+4)
*(*int32)(unsafe.Add(a,_consts[30]))=bN
Fn3097(m,0,9370540)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn4037(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var H,ai,I,b,J,K,L,o,aj,N,f,p,O,ak,c,g int32
var j,k,P,al,Q,am,an,R,q,S,ao,r,ap,aq,ar,s int32
var as,T,at,au,h,av,aw,ax,ay,U,az,aA,V,aB,t,aC int32
var aD,aE,aF,aG,aH,u,aI,W,aJ,aK,X,aL,v,Y,Z,e int32
var w,l,n,aa,x,y,ab,aM,ac,ad,ae,aN,af,aO,aP,i int32
var d,aQ,z,ag,aR,A,aS,aT,aU,B,C,aV,D,aW,ah,aX int32
var E,F,aY,aZ,G int32
H= *_i32(a,uint32(l1))
if uint32(H)<uint32(l2){goto o
}
p:return 0
o:ai= *_i32(a,uint32(l0)+24)
I=H
q:b= *_i32(a,uint32(I))
J= *_i32(a,uint32(l0)+24)
switch J{case 0:goto r
case 1:goto s
case 2:goto t
default:}
d:N= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
if uint32(N)<uint32(f+2){i=f
goto c
}
if b==8722{goto u
}
p=b
v:O=p-65377
if uint32(O)<=62{goto w
}
c=p
x:g=0
if 65510<uint32(c){d=g
goto a
}
if 13262<=uint32(c){goto y
}
if uint32(c-167)<939{goto z
}
if uint32(c)<8208{d=g
goto a
}
j=27755376
k= -16416
e:P=int32(*_u16(a,uint32(k+(j+c<<1))))
if P==65535{d=g
goto a
}
if J==2{x=f
y=P
goto h
}
if uint32(N)<uint32(f+3){i=f
goto c
}
al= *_i32(a,uint32(l0)+4)
Q=al+f
am=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
*_u8(a,uint32(Q)+2)=uint8(am)
an=int32(*(*uint16)(unsafe.Add(a,_consts[32])))
*_u16(a,uint32(Q))=uint16(an)
*_i32(a,uint32(l0)+24)=2
R= *_i32(a,uint32(l0)+12)
q=R+3
*_i32(a,uint32(l0)+12)=q
S= -3
if c==8254{B=c
C=S
goto f
}
ao= *_i32(a,uint32(l0)+8)
if uint32(R+5)<=uint32(ao){goto A
}
E=S
F=q
i: *_i32(a,uint32(l0)+24)=ai
*_i32(a,uint32(l0)+12)=E+F
return 15
b:aZ= *_i32(a,uint32(l1))
G=aZ+4
*_i32(a,uint32(l1))=G
if uint32(G)<uint32(l2){I=G
goto q
}
goto p
B: *_i32(a,uint32(ah))=2118789147
aY= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aY+4
goto b
f:aV= *_i32(a,uint32(l0)+8)
D= *_i32(a,uint32(l0)+12)
if uint32(aV)<uint32(D+4){E=C
F=D
goto i
}
*_i32(a,uint32(l0)+24)=1
aW= *_i32(a,uint32(l0)+4)
ah=aW+D
if B!=165{goto B
}
*_i32(a,uint32(ah))=1548363803
aX= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aX+4
goto b
a:aQ= *_i32(a,uint32(l0)+12)
z=d+aQ
*_i32(a,uint32(l0)+12)=z
ag= *_i32(a,uint32(l0)+16)
if ag==0{goto C
}
aR= *_i32(a,uint32(l0)+8)
A= *_i32(a,uint32(l0)+20)
if uint32(aR)<uint32(A+z){goto D
}
if A!=0{goto E
}
F:aT= *_i32(a,uint32(l0)+12)
aU= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=aT+aU
goto b
c:E=0
F=i
goto i
h:ab=1
*_i32(a,uint32(l0)+12)=x+ab
aM= *_i32(a,uint32(l0)+4)
ac=94
ad=base.I32_div_u_s(y&65535,ac)
ae=33
aN=ad+ae
*_u8(a,uint32(aM+x))=uint8(aN)
af= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=af+ab
aO= *_i32(a,uint32(l0)+4)
aP=y-ad*ac+ae
*_u8(a,uint32(af+aO))=uint8(aP)
goto b
A:if c==8722{goto G
}
v=c
H:Y=v-65377
if 62<uint32(Y){e=v
goto j
}
Z= *_i32(a,uint32(Y<<2)+uint32(_consts[33]))
if uint32(Z)<=65510{e=Z
goto j
}
d= -3
goto a
I:aH= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+12)
if uint32(aH)<uint32(u+4){i=u
goto c
}
*_i32(a,uint32(l0)+24)=0
aI= *_i32(a,uint32(l0)+4)
W=aI+u
aJ=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
*_u8(a,uint32(W)+2)=uint8(aJ)
aK=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(W))=uint16(aK)
X= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=X+4
aL= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(X+aL+3))=uint8(b)
goto b
J: *_i32(a,uint32(l0)+12)=o+1
aF= *_i32(a,uint32(l0)+4)
aG=126
*_u8(a,uint32(aF+o))=uint8(aG)
goto b
K:t= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(l0)+8)
if t==aC{goto L
}
*_i32(a,uint32(l0)+12)=t+1
aD= *_i32(a,uint32(l0)+4)
aE=92
*_u8(a,uint32(aD+t))=uint8(aE)
goto b
M:h= *_i32(a,uint32(l0)+12)
if b==92{goto k
}
if b==126{goto k
}
av= *_i32(a,uint32(l0)+8)
if av==h{goto N
}
*_i32(a,uint32(l0)+12)=h+1
aw= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aw+h))=uint8(b)
goto b
l:ar= *_i32(a,uint32(l0)+8)
s= *_i32(a,uint32(l0)+12)
if uint32(ar)<uint32(s+4){i=s
goto c
}
*_i32(a,uint32(l0)+24)=1
as= *_i32(a,uint32(l0)+4)
T=as+s
if b==165{goto O
}
*_i32(a,uint32(T))=2118789147
au= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=au+4
goto b
P:r= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(l0)+8)
if r==ap{goto Q
}
*_i32(a,uint32(l0)+12)=r+1
aq= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aq+r))=uint8(b)
goto b
m:if uint32(b)<128{goto P
}
if b==165{goto l
}
if b==8254{goto l
}
goto d
n:d=0
goto a
r:if 27<uint32(b){goto m
}
if int32(1)<<(uint(b)%32)&134266880==0{goto m
}
goto n
s:if int32(1)<<(uint(b)%32)&134266880!=0{goto R
}
L=0
S:if L!=0{goto n
}
if uint32(b)<128{goto M
}
if b==165{goto K
}
if b!=8254{goto d
}
o= *_i32(a,uint32(l0)+12)
aj= *_i32(a,uint32(l0)+8)
if o!=aj{goto J
}
return 15
t:if uint32(b)<128{goto I
}
K=0
if b==165{B=b
C=K
goto f
}
if b!=8254{goto d
}
B=b
C=K
goto f
R:L=base.B2i32(uint32(b)<=27)
goto S
u:p=65293
goto v
w:ak= *_i32(a,uint32(O<<2)+uint32(_consts[33]))
c=ak
goto x
y:if uint32(c)<19968{d=g
goto a
}
if uint32(c)<40865{goto T
}
if uint32(c)<63785{d=g
goto a
}
if c==65510{d=g
goto a
}
j=27807296
k= -127570
goto e
T:j=27765488
k= -39936
goto e
z:j=27753488
k= -334
goto e
Q:return 15
O: *_i32(a,uint32(T))=1548363803
at= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=at+4
goto b
k:ax= *_i32(a,uint32(l0)+8)
if uint32(ax)<uint32(h+4){i=h
goto c
}
*_i32(a,uint32(l0)+24)=0
ay= *_i32(a,uint32(l0)+4)
U=ay+h
az=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
*_u8(a,uint32(U)+2)=uint8(az)
aA=int32(*(*uint16)(unsafe.Add(a,_consts[35])))
*_u16(a,uint32(U))=uint16(aA)
V= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=V+4
aB= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(V+aB+3))=uint8(b)
goto b
N:return 15
L:return 15
j:if uint32(e)<=13261{goto U
}
w= -3
if uint32(e)<19968{d=w
goto a
}
if uint32(e)<40865{goto V
}
if uint32(e)<63785{d=w
goto a
}
if e==65510{d=w
goto a
}
l=27807296
n= -127570
g:aa=int32(*_u16(a,uint32(n+(l+e<<1))))
if aa!=65535{x=q
y=aa
goto h
}
d= -3
goto a
G:v=65293
goto H
U:if uint32(e-167)<939{goto W
}
if uint32(e)<=8207{goto X
}
l=27755376
n= -16416
goto g
W:l=27753488
n= -334
goto g
X:d= -3
goto a
V:l=27765488
n= -39936
goto g
C:return 1
D:return 15
E:aS= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aS+z,ag,A)
goto F
}
func Fn4347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ai,aj,ak,C,al,am,D,c,E,f,l,F,an,G,H,ao int32
var ap,aq,s,g,ar,t,I,n,as,J,K,h,at,L,au,N int32
var av,aw,o,p,u,O,b,ax,ay,az,P,aA,aB,Q,d,R int32
var aC,aD,S,T,aE,v,w,U,V,W,x,y,X,q,aF,Y int32
var Z,i,aG,aa,aH,ab,aI,aJ,e,z,aK,ac,aL,aM,aN,A int32
var ad,r,aO,ae,af,j,aP,ag,aQ,ah,aR,aS,k,aT,B int32
if 1114110<uint32(l1){c=21712432
goto a
}
if uint32(l1)<=210041{goto i
}
if uint32(l1)<917505{goto c
}
if uint32(l1)<=983040{goto j
}
if uint32(l1)<1048573{goto c
}
D=21712656
if uint32(l1)<1048577{c=D
goto a
}
if uint32(l1)<1114109{goto c
}
if l1!=1114110{c=D
goto a
}
c:c=21712432
a:E=int32(*_u16(a,uint32(c)))
f=E<<3
if E==0{goto e
}
l=int32(*_u8(a,uint32(f)+uint32(_consts[38])))
if l==0{goto e
}
F=int32(*_u8(a,uint32(f)+uint32(_consts[39])))
if uint32(l4)<uint32(F&127){goto e
}
if l4==0{goto k
}
aq=int32(*_u16(a,uint32(f)+uint32(_consts[40])))
s=aq<<2+22354112
g=l
g:ar= *_i32(a,uint32(l3))
t= *_i32(a,uint32(l2))
if uint32(ar)<=uint32(t+g<<3){goto l
}
o=t
m:if o==0{goto n
}
if g==0{B=o
goto h
}
p=o
u=s
O=g
o:b= *_i32(a,uint32(u))
if 1114110<uint32(b){d=21712432
goto b
}
if uint32(b)<=210041{goto p
}
if uint32(b)<917505{goto d
}
if uint32(b)<=983040{goto q
}
if uint32(b)<1048573{goto d
}
Q=21712656
if uint32(b)<1048577{d=Q
goto b
}
if uint32(b)<1114109{goto d
}
if b!=1114110{d=Q
goto b
}
d:d=21712432
b: *_i32(a,uint32(p))=b
R=4
aC=int32(*_u16(a,uint32(d)))
aD=int32(*_u8(a,uint32(aC<<3)+uint32(_consts[41])))
*_u8(a,uint32(p+R))=uint8(aD)
S=p+8
T=O-1
if T!=0{p=S
u=u+R
O=T
goto o
}
B=S
h:return B
i:if uint32(l1)<=83526{goto r
}
if uint32(l1)<90368{goto c
}
if uint32(l1)<=101874{goto s
}
if uint32(l1)<110576{goto c
}
C=2
al= *_i32(a,uint32(l1<<(uint(C)%32))+uint32(_consts[42]))
c=al<<(uint(C)%32)+21712432
goto a
r:if uint32(l1)<=57344{goto t
}
if uint32(l1)<63743{goto c
}
aj=int32(*_u16(a,uint32(l1<<1)+uint32(_consts[37])))
c=aj<<2+21712432
goto a
t:ai=int32(*_u16(a,uint32(l1<<1)+uint32(_consts[36])))
c=ai<<2+21712432
goto a
s:ak=int32(*_u16(a,uint32(l1<<1)+uint32(_consts[43])))
c=ak<<2+21712432
goto a
j:if uint32(l1)<=917999{goto u
}
if l1!=983040{goto c
}
c=21712656
goto a
u:am=int32(*_u16(a,uint32(l1<<1)+uint32(_consts[44])))
c=am<<2+21712432
goto a
e:if uint32(l1-44032)<=11171{goto v
}
aN= *_i32(a,uint32(l3))
A= *_i32(a,uint32(l2))
if uint32(aN)<=uint32(A+8){goto w
}
k=A
x:if k==0{goto y
}
*_i32(a,uint32(k))=l1
aT=int32(*_u8(a,uint32(f)+uint32(_consts[41])))
*_u8(a,uint32(k)+4)=uint8(aT)
B=k+8
goto h
k:if!(base.I32_extend8_s(F)<0){ap=int32(*_u16(a,uint32(f)+uint32(_consts[40])))
s=ap<<2+22354112
g=l
goto g
}
an=int32(*_u16(a,uint32(f)+uint32(_consts[40])))
G=2
H=an<<(uint(G)%32)+l<<(uint(G)%32)
ao= *_i32(a,uint32(H)+uint32(_consts[45]))
s=H+22354116
g=ao
goto g
l:I= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(l0)+16)
J=3
K=g+(as-n)>>(uint(J)%32)+1024
h=Fn4328(m,n,K<<(uint(J)%32))
a=m.M
at=m.ExcPending
if at!=0{goto f
}
if h==0{goto z
}
au= *_i32(a,uint32(l0)+8)
if au!=0{goto A
}
B: *_i32(a,uint32(l0)+12)=h
*_i32(a,uint32(l0)+16)=h+K<<3
*_i32(a,uint32(l2))=t-n+h
av= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l3))=av
aw= *_i32(a,uint32(l2))
o=aw
goto m
f:return 0
z:L=0
*_i32(a,uint32(l2))=L
return L
A:if I!=0{goto C
}
N=0
D: *_i32(a,uint32(l0)+8)=h+N<<3
goto B
C:N=(I-n)>>3
goto D
n:return 0
p:if uint32(b)<=83526{goto E
}
if uint32(b)<90368{goto d
}
if uint32(b)<=101874{goto F
}
if uint32(b)<110576{goto d
}
P=2
aA= *_i32(a,uint32(b<<(uint(P)%32))+uint32(_consts[42]))
d=aA<<(uint(P)%32)+21712432
goto b
E:if uint32(b)<=57344{goto G
}
if uint32(b)<63743{goto d
}
ay=int32(*_u16(a,uint32(b<<1)+uint32(_consts[37])))
d=ay<<2+21712432
goto b
G:ax=int32(*_u16(a,uint32(b<<1)+uint32(_consts[36])))
d=ax<<2+21712432
goto b
F:az=int32(*_u16(a,uint32(b<<1)+uint32(_consts[43])))
d=az<<2+21712432
goto b
q:if uint32(b)<=917999{goto H
}
if b!=983040{goto d
}
d=21712656
goto b
H:aB=int32(*_u16(a,uint32(b<<1)+uint32(_consts[44])))
d=aB<<2+21712432
goto b
v:aE= *_i32(a,uint32(l3))
v= *_i32(a,uint32(l2))
w=l1+21504
U=65535
V=28
W=base.I32_div_u_s(w&U,V)
x=w-W*V
if x&U!=0{goto I
}
y=2
J:if uint32(aE)<=uint32(v+y<<3){goto K
}
e=v
L:if e==0{goto M
}
z=0
*_u8(a,uint32(e)+12)=uint8(z)
*_u8(a,uint32(e)+4)=uint8(z)
aK=base.I32_rem_u_s(W,int32(21))
*_i32(a,uint32(e)+8)=aK+4449
ac=65535
aL=base.I32_div_u_s(w&ac,int32(588))
*_i32(a,uint32(e))=aL|4352
if x&ac==z{goto N
}
aM=0
*_u8(a,uint32(e)+20)=uint8(aM)
*_i32(a,uint32(e)+16)=(x+4519)&65535
return e+24
I:y=3
goto J
K:X= *_i32(a,uint32(l0)+8)
q= *_i32(a,uint32(l0)+12)
aF= *_i32(a,uint32(l0)+16)
Y=3
Z=(aF-q)>>(uint(Y)%32)+y+1024
i=Fn4328(m,q,Z<<(uint(Y)%32))
a=m.M
aG=m.ExcPending
if aG!=0{goto f
}
if i==0{goto O
}
aH= *_i32(a,uint32(l0)+8)
if aH!=0{goto P
}
Q: *_i32(a,uint32(l0)+12)=i
*_i32(a,uint32(l0)+16)=i+Z<<3
*_i32(a,uint32(l2))=i+(v-q)
aI= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l3))=aI
aJ= *_i32(a,uint32(l2))
e=aJ
goto L
O:aa=0
*_i32(a,uint32(l2))=aa
return aa
P:if X!=0{goto R
}
ab=0
S: *_i32(a,uint32(l0)+8)=i+ab<<3
goto Q
R:ab=(X-q)>>3
goto S
M:return 0
N:return e+16
w:ad= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(l0)+12)
aO= *_i32(a,uint32(l0)+16)
ae=3
af=(aO-r)>>(uint(ae)%32)+1025
j=Fn4328(m,r,af<<(uint(ae)%32))
a=m.M
aP=m.ExcPending
if aP!=0{goto f
}
if j==0{goto T
}
aQ= *_i32(a,uint32(l0)+8)
if aQ!=0{goto U
}
V: *_i32(a,uint32(l0)+12)=j
*_i32(a,uint32(l0)+16)=j+af<<3
*_i32(a,uint32(l2))=j+(A-r)
aR= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l3))=aR
aS= *_i32(a,uint32(l2))
k=aS
goto x
T:ag=0
*_i32(a,uint32(l2))=ag
return ag
U:if ad!=0{goto W
}
ah=0
X: *_i32(a,uint32(l0)+8)=j+ah<<3
goto V
W:ah=(ad-r)>>3
goto X
y:return 0
}
func Fn4370(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bb,b,bc,L,bd,ae,N,af,ag,O,P,Q,ah,R,B,d int32
var n,o,be,bf,C,ai,S,aj,p,bg,ak,T,al,q,bh,am int32
var U,an,r,bi,ao,V,ap,s,t,D,E,h,k,u,aq,ar int32
var as,W,at,X,bj,F,l,v,bk,Y,au,w,i,Z,av,aw int32
var ax,bl,ay,bm,aa,ab,az,x,bn,bo,aA,aB,aC,G,y,z int32
var aD,aE,bp,aF,bq,aG,aH,H,br,aI,A,bs,ac,aJ,aK,ad int32
var aL,aM,aN,I,J,aO,aP,e,f,j,aQ,aR,aS,bt,bu,aT int32
var aU,bv,bw,aV,aW,bx,by,aX,aY,bz,bA,aZ,a0,bB,bC,a1 int32
var a2,bD,bE,a3,a4,bF,bG,g,bH,a5,a6,bI,a7,bJ,a8,a9 int32
var K,bK,c int32
var ba int64
bb=m.G0
b=bb-16
m.G0=b
ba=0
*_i64(a,uint32(l3)+8)=ba
*_i64(a,uint32(l3))=ba
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l1
if uint32(l1)<uint32(l2){goto n
}
aO=l3
o:if aO-l3!=16{goto p
}
c=0
a:m.G0=b+16
return c
b:bH= *_i32(a,uint32(b)+8)
a5= *_i32(a,uint32(l0)+8)
if a5!=0{a9=a5
goto j
}
a6=Fn4329(m,1,16)
a=m.M
bI=m.ExcPending
if bI!=0{goto c
}
*_i32(a,uint32(l0)+8)=a6
a7=Fn3783(m,a6)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto c
}
if a7!=0{c=a7
goto a
}
a8= *_i32(a,uint32(l0)+8)
if a8!=0{a9=a8
goto j
}
c=2
goto a
p:g=14
goto b
k:f=0
j=int32(uint32(aP-e)>>1)
aQ=j&65535
if aQ==f{c=f
goto a
}
aR=1
aS=e+aQ<<(uint(aR)%32)-2
bt=int32(*_u16(a,uint32(aS)))
bu=int32(*_u16(a,uint32(l3)+14))
*_u16(a,uint32(aS))=uint16(bu)
*_u16(a,uint32(l3)+14)=uint16(bt)
aT=(j-aR)&65535
if aT==0{c=f
goto a
}
aU=e+aT<<1-2
bv=int32(*_u16(a,uint32(aU)))
bw=int32(*_u16(a,uint32(l3)+12))
*_u16(a,uint32(aU))=uint16(bw)
*_u16(a,uint32(l3)+12)=uint16(bv)
aV=(j+65534)&65535
if aV==0{c=f
goto a
}
aW=e+aV<<1-2
bx=int32(*_u16(a,uint32(aW)))
by=int32(*_u16(a,uint32(l3)+10))
*_u16(a,uint32(aW))=uint16(by)
*_u16(a,uint32(l3)+10)=uint16(bx)
aX=(j+65533)&65535
if aX==0{c=f
goto a
}
aY=e+aX<<1-2
bz=int32(*_u16(a,uint32(aY)))
bA=int32(*_u16(a,uint32(l3)+8))
*_u16(a,uint32(aY))=uint16(bA)
*_u16(a,uint32(l3)+8)=uint16(bz)
aZ=(j+65532)&65535
if aZ==0{c=f
goto a
}
a0=e+aZ<<1-2
bB=int32(*_u16(a,uint32(a0)))
bC=int32(*_u16(a,uint32(l3)+6))
*_u16(a,uint32(a0))=uint16(bC)
*_u16(a,uint32(l3)+6)=uint16(bB)
a1=(j+65531)&65535
if a1==0{c=f
goto a
}
a2=e+a1<<1-2
bD=int32(*_u16(a,uint32(a2)))
bE=int32(*_u16(a,uint32(l3)+4))
*_u16(a,uint32(a2))=uint16(bE)
*_u16(a,uint32(l3)+4)=uint16(bD)
a3=(j+65530)&65535
if a3==0{c=f
goto a
}
a4=e+a3<<1-2
bF=int32(*_u16(a,uint32(a4)))
bG=int32(*_u16(a,uint32(l3)+2))
*_u16(a,uint32(a4))=uint16(bG)
*_u16(a,uint32(l3)+2)=uint16(bF)
c=f
goto a
n:bc=int32(*_u8(a,uint32(l1)))
if bc!=58{goto q
}
L=l1+1
if uint32(l2)<=uint32(L){goto r
}
bd=int32(*_u8(a,uint32(L)))
if bd==58{goto s
}
ae=L
t: *_i32(a,uint32(b)+8)=ae
g=10
goto b
q:O=l1
P=0
Q=0
u:if uint32(l2)<=uint32(O){goto v
}
ah=O
R=Q
B=P
w:if R==16{goto x
}
d=ah
n=R
y:o=l3+n
be=int32(*_u8(a,uint32(d)))
if be==58{goto z
}
bf=int32(*_u8(a,uint32(d)))
C=int32(*_u8(a,uint32(bf)+uint32(_consts[46])))
if C==255{goto A
}
S=0
aj=1
p=d+aj
if uint32(l2)<=uint32(p){s=p
t=C
D=S
E=aj
goto g
}
bg=int32(*_u8(a,uint32(p)))
ak=int32(*_u8(a,uint32(bg)+uint32(_consts[46])))
if ak==255{goto B
}
T=C<<4|ak
al=2
q=d+al
if uint32(l2)<=uint32(q){s=q
t=T
D=S
E=al
goto g
}
bh=int32(*_u8(a,uint32(q)))
am=int32(*_u8(a,uint32(bh)+uint32(_consts[46])))
if am==255{goto C
}
U=T<<4|am
an=3
r=d+an
if uint32(l2)<=uint32(r){s=r
t=U
D=S
E=an
goto g
}
bi=int32(*_u8(a,uint32(r)))
ao=int32(*_u8(a,uint32(bi)+uint32(_consts[46])))
if ao==255{goto D
}
V=4
ap=d+V
s=ap
t=U<<(uint(V)%32)|ao
D=base.B2i32(uint32(ap)<uint32(l2))
E=V
g: *_i32(a,uint32(b)+8)=s
if D==0{goto E
}
h=s
k=E
u=t
e:aq=13
ar=int32(*_u8(a,uint32(h)))
if ar!=58{goto F
}
ac=h+1
*_i32(a,uint32(b)+8)=ac
if uint32(l2)<=uint32(ac){g=aq
goto b
}
*_u16(a,uint32(o))=uint16(u)
aJ=2
*_i32(a,uint32(b)+12)=o+aJ
aK=n+aJ
if aK!=16{d=ac
n=aK
goto y
}
g=11
goto b
s:N=2
af=l3+N
*_i32(a,uint32(b)+12)=af
ag=l1+N
*_i32(a,uint32(b)+8)=ag
O=ag
P=af
Q=N
goto u
r:ae=l1
goto t
h:if J!=0{aP=I
e=J
goto k
}
aO=I
goto o
v:I=l3+Q
J=P
goto h
G:aN=o+2
aP=aN
e=aN
goto k
x:g=11
goto b
H:ad=d+1
*_i32(a,uint32(b)+8)=ad
aL=n+2
aM=aL+l3
*_i32(a,uint32(b)+12)=aM
if uint32(ad)<uint32(l2){ah=ad
R=aL
B=aM
goto w
}
goto G
E: *_u16(a,uint32(o))=uint16(t)
I=o+2
J=B
goto h
z:if B==0{goto H
}
g=12
goto b
A:ai=0
*_i32(a,uint32(b)+8)=d
h=d
k=ai
u=ai
goto e
B: *_i32(a,uint32(b)+8)=p
h=p
k=1
u=C
goto e
C: *_i32(a,uint32(b)+8)=q
h=q
k=2
u=T
goto e
D: *_i32(a,uint32(b)+8)=r
h=r
k=3
u=U
goto e
F:if ar!=46{g=aq
goto b
}
if k==0{goto I
}
*_i32(a,uint32(b)+8)=h-k
if 12<uint32(n){goto J
}
as=b+12
W=18
at=b+8
X= *_i32(a,uint32(at))
if uint32(l2)<=uint32(X){y=X
z=W
goto d
}
bj= *_i32(a,uint32(as))
F=bj
l=X
v=0
K:if v!=0{goto L
}
au=l
M:w=65535
i=au
N:Z=int32(*_u8(a,uint32(i)))
if uint32((Z-58)&255)<=245{goto O
}
aw=65535
ax=w&aw
if ax!=aw{goto P
}
bm=int32(*_u8(a,uint32(Z)+uint32(_consts[47])))
aa=bm
Q:ab=i+1
if uint32(ab)<uint32(l2){w=aa
i=ab
goto N
}
az=aa
x=ab
R:bn=int32(*_u16(a,uint32(F)))
bo=bn<<8+az
*_u16(a,uint32(F))=uint16(bo)
if v&-3==1{goto S
}
aA=0
T:aB=F+aA
aC=v+1
if uint32(x)<uint32(l2){F=aB
l=x
v=aC
goto K
}
if aC!=4{y=x
z=W
goto d
}
*_i32(a,uint32(at))=x
*_i32(a,uint32(as))=aB
A=0
i:if A!=0{c=A
goto a
}
bs= *_i32(a,uint32(b)+12)
I=bs
J=B
goto h
I:g=16
goto b
J:g=15
goto b
d:aD= *_i32(a,uint32(l0)+8)
if aD!=0{aH=aD
goto l
}
aE=Fn4329(m,1,16)
a=m.M
bp=m.ExcPending
if bp!=0{goto c
}
*_i32(a,uint32(l0)+8)=aE
aF=Fn3783(m,aE)
a=m.M
bq=m.ExcPending
if bq!=0{goto c
}
if aF!=0{aI=aF
goto m
}
aG= *_i32(a,uint32(l0)+8)
if aG!=0{aH=aG
goto l
}
A=2
goto i
f:y=G
z=16
goto d
L:if 3<uint32(v){G=l
goto f
}
bk=int32(*_u8(a,uint32(l)))
if bk!=46{G=l
goto f
}
Y=l+1
if uint32(l2)<=uint32(Y){y=Y
z=W
goto d
}
au=Y
goto M
O:av=65535
if w&av!=av{az=w
x=i
goto R
}
G=i
goto f
P:if ax==0{G=i
goto f
}
bl=int32(*_u8(a,uint32(Z)+uint32(_consts[47])))
ay=base.I32_extend16_s(bl+w*10)
if ay<=255{aa=ay
goto Q
}
y=i
z=17
goto d
S:aA=2
goto T
m:A=aI
goto i
l:H=Fn3744(m,aH)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if H==0{A=2
goto i
}
*_i32(a,uint32(H)+8)=z
*_i32(a,uint32(H)+4)=0
*_i32(a,uint32(H))=y
aI=12
goto m
c:return 0
j:K=Fn3744(m,a9)
a=m.M
bK=m.ExcPending
if bK!=0{goto c
}
if K!=0{*_i32(a,uint32(K)+8)=g
*_i32(a,uint32(K)+4)=0
*_i32(a,uint32(K))=bH
c=12
goto a
}
c=2
goto a
}
func Fn4536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,p,q,V,W,X,Y,Z,aa,C,bq,br,ab,ac,D,E int32
var F,ad,b,c,e,d,ae,bs,r,h,bt,G,s,t,af,ag int32
var ah,ai,aj,ak,H,bu,bv,al,am,bw,I,u,v,an,ao,ap int32
var aq,ar,as,J,bx,by,at,au,av,bz,aw,ax,ay,az,aA,aB int32
var K,bA,bB,aC,aD,w,aE,bC,bD,L,aF,i,bE,N,aG,aH int32
var aI,aJ,aK,aL,O,bF,bG,aM,aN,x,aO,bH,bI,aP,y,aQ int32
var aR,bJ,bK,bL,P,aS,aT,aU,aV,aW,aX,Q,bM,bN,aY,aZ int32
var R,a0,a1,z,a2,bO,bP,bQ,a3,a4,a5,a6,a7,a8,S,bR int32
var bS,a9,ba,A,bb,bT,bU,T,bc,bV,bd,be,j,k,bf,l int32
var n,bW,bg,bh,bi,bj,bk,bl,bm,U,bX,bY,bn,bo,B,bp int32
var bZ,b0,f,g int32
o=l1<<1
p= *_i32(a,uint32(l2)+4)
q= *_i32(a,uint32(l2))
if uint32(p-q)<uint32(o){goto i
}
D=q
E=p
j:if l1!=0{goto k
}
l=D
n=E
l:if l3==0{f=l
g=n
goto a
}
bW= *_i32(a,uint32(l2)+8)
if bW==0{f=l
g=n
goto a
}
if uint32(n-l)<=2{goto m
}
B=l
bp=n
n:bZ=66
*_u8(a,uint32(B)+2)=uint8(bZ)
b0=10267
*_u16(a,uint32(B))=uint16(b0)
f=B+3
g=bp
a: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=f
return
i:V= *_i32(a,uint32(l2)+24)
W=1
X=p-V-20
Y=int32(uint32(X)>>(uint(W)%32))
if uint32(o)<uint32(Y){goto o
}
Z=o
p:aa=Z+X
C=Fn11479(m,V,W,aa,21)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
if C==0{f=q
g=p
goto a
}
br= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=C
ab=20
ac=C+ab
D=ac+(q-br)-ab
E=ac+aa
goto j
o:Z=Y
goto p
b:return
k:F=l0
ad=l1
b=D
c=E
e=o+2
q:d= *_i32(a,uint32(F))
if uint32(d)<=1119{goto r
}
if uint32(d+-8192)<=4351{r=d<<1+22589024
goto e
}
if uint32(d-19968)<=20991{r=d<<1+22574176
goto e
}
ae= *(*int32)(unsafe.Add(a,_consts[48]))
if uint32(d)<uint32(ae){goto f
}
bs= *(*int32)(unsafe.Add(a,_consts[49]))
if uint32(bs)<=uint32(d){goto f
}
r=(d-ae)<<1+22656096
e:h=int32(*_u16(a,uint32(r)))
if h!=0{goto s
}
f:if d<=65292{goto t
}
switch d-65504{case 0:goto u
case 1:goto v
case 2:goto w
default:}
if d==65293{goto x
}
if d==65340{i=8512
goto c
}
y: *_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
Fn4757(m,d,3335,l2)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
G=e-4
s= *_i32(a,uint32(l2)+4)
t= *_i32(a,uint32(l2))
if uint32(G)<=uint32(s-t){j=t
k=s
goto d
}
af= *_i32(a,uint32(l2)+24)
ag=1
ah=s-af-20
ai=int32(uint32(ah)>>(uint(ag)%32))
if uint32(G)<uint32(ai){goto z
}
aj=G
A:ak=aj+ah
H=Fn11479(m,af,ag,ak,21)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
if H==0{f=t
g=s
goto a
}
bv= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=H
al=20
am=H+al
j=am+(t-bv)-al
k=am+ak
d:bf=ad-1
if bf!=0{F=F+4
ad=bf
b=j
c=k
e=e-2
goto q
}
l=j
n=k
goto l
g:j=bd+1
k=be
goto d
B:bQ= *_i32(a,uint32(l2)+8)
if bQ!=1{goto C
}
T=b
bc=c
D:bV=92
*_u8(a,uint32(T))=uint8(bV)
bd=T
be=bc
goto g
E:bL= *_i32(a,uint32(l2)+8)
if bL!=4{goto F
}
z=b
a2=c
G:bO=0
*_u8(a,uint32(z))=uint8(bO)
bP=h&127
*_u8(a,uint32(z)+1)=uint8(bP)
j=z+2
k=a2
goto d
c:bE= *_i32(a,uint32(l2)+8)
if bE!=3{goto H
}
y=b
aQ=c
I:aR=127
bJ=i&aR
*_u8(a,uint32(y)+1)=uint8(bJ)
bK=int32(uint32(i)>>8)&aR
*_u8(a,uint32(y))=uint8(bK)
j=y+2
k=aQ
goto d
J:if 32895<uint32(h){goto E
}
i=h
goto c
h:bz= *_i32(a,uint32(l2)+8)
if bz!=0{goto K
}
L=b
aF=c
L: *_u8(a,uint32(L))=uint8(av)
bd=L
be=aF
goto g
s:if uint32(h)<=32896{goto M
}
N: *_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
Fn4757(m,d,3335,l2)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
I=e-4
u= *_i32(a,uint32(l2)+4)
v= *_i32(a,uint32(l2))
if uint32(I)<=uint32(u-v){j=v
k=u
goto d
}
an= *_i32(a,uint32(l2)+24)
ao=1
ap=u-an-20
aq=int32(uint32(ap)>>(uint(ao)%32))
if uint32(I)<uint32(aq){goto O
}
ar=I
P:as=ar+ap
J=Fn11479(m,an,ao,as,21)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
if J==0{f=v
g=u
goto a
}
by= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
at=20
au=J+at
j=au+(v-by)-at
k=au+as
goto d
r:r=d<<1+22603168
goto e
w:i=8780
goto c
v:i=8562
goto c
u:i=8561
goto c
x:i=8541
goto c
t:if d==0{goto Q
}
if d==165{goto B
}
if d!=8741{goto y
}
i=8514
goto c
Q:av=0
goto h
z:aj=ai
goto A
R:if 127<uint32(h){goto J
}
av=h
goto h
M:if 8352<uint32((h-128)&65535){goto R
}
goto N
O:ar=aq
goto P
K:if uint32(c-b)<uint32(e){goto S
}
w=b
aE=c
T:bC=66
*_u8(a,uint32(w)+2)=uint8(bC)
bD=10267
*_u16(a,uint32(w))=uint16(bD)
*_i32(a,uint32(l2)+8)=0
L=w+3
aF=aE
goto L
S:aw= *_i32(a,uint32(l2)+24)
ax=1
ay=c-aw-20
az=int32(uint32(ay)>>(uint(ax)%32))
if uint32(e)<uint32(az){goto U
}
aA=e
V:aB=aA+ay
K=Fn11479(m,aw,ax,aB,21)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
if K==0{f=b
g=c
goto a
}
bB= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=K
aC=20
aD=K+aC
w=aD+(b-bB)-aC
aE=aD+aB
goto T
U:aA=az
goto V
H:N=e+1
if uint32(c-b)<uint32(N){goto W
}
x=b
aO=c
X:bH=66
*_u8(a,uint32(x)+2)=uint8(bH)
bI=9243
*_u16(a,uint32(x))=uint16(bI)
aP=3
*_i32(a,uint32(l2)+8)=aP
y=x+aP
aQ=aO
goto I
W:aG= *_i32(a,uint32(l2)+24)
aH=1
aI=c-aG-20
aJ=int32(uint32(aI)>>(uint(aH)%32))
if uint32(N)<uint32(aJ){goto Y
}
aK=N
Z:aL=aK+aI
O=Fn11479(m,aG,aH,aL,21)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if O==0{f=b
g=c
goto a
}
bG= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=O
aM=20
aN=O+aM
x=aN+(b-bG)-aM
aO=aN+aL
goto X
Y:aK=aJ
goto Z
F:P=e+2
if uint32(c-b)<uint32(P){goto aa
}
R=b
a0=c
ab: *_i32(a,uint32(R))=1143481371
a1=4
*_i32(a,uint32(l2)+8)=a1
z=R+a1
a2=a0
goto G
aa:aS= *_i32(a,uint32(l2)+24)
aT=1
aU=c-aS-20
aV=int32(uint32(aU)>>(uint(aT)%32))
if uint32(P)<uint32(aV){goto ac
}
aW=P
ad:aX=aW+aU
Q=Fn11479(m,aS,aT,aX,21)
a=m.M
bM=m.ExcPending
if bM!=0{goto b
}
if Q==0{f=b
g=c
goto a
}
bN= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Q
aY=20
aZ=Q+aY
R=aZ+(b-bN)-aY
a0=aZ+aX
goto ab
ac:aW=aV
goto ad
C:if uint32(c-b)<uint32(e){goto ae
}
A=b
bb=c
af:bT=74
*_u8(a,uint32(A)+2)=uint8(bT)
bU=10267
*_u16(a,uint32(A))=uint16(bU)
*_i32(a,uint32(l2)+8)=1
T=A+3
bc=bb
goto D
ae:a3= *_i32(a,uint32(l2)+24)
a4=1
a5=c-a3-20
a6=int32(uint32(a5)>>(uint(a4)%32))
if uint32(e)<uint32(a6){goto ag
}
a7=e
ah:a8=a7+a5
S=Fn11479(m,a3,a4,a8,21)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
if S==0{f=b
g=c
goto a
}
bS= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=S
a9=20
ba=S+a9
A=ba+(b-bS)-a9
bb=ba+a8
goto af
ag:a7=a6
goto ah
m:bg= *_i32(a,uint32(l2)+24)
bh=1
bi=3
bj=n-bg-20
bk=int32(uint32(bj)>>(uint(bh)%32))
if uint32(bk)<=uint32(bi){goto ai
}
bl=bk
aj:bm=bl+bj
U=Fn11479(m,bg,bh,bm,21)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
if U==0{f=l
g=n
goto a
}
bY= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=U
bn=20
bo=U+bn
B=bo+(l-bY)-bn
bp=bo+bm
goto n
ai:bl=bi
goto aj
}
func Fn4606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,af,ag,P,ah,j,Q,R,c,k,l,q,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,f,r,s,S int32
var t,T,u,v,ay,U,w,x,V,y,W,z,A,az,X,B int32
var C,Y,D,Z,E,F,G,H,aA,aB,d,e,aa,g,I,i int32
var J,n,o,aC,aD,ab,ac,K,L,aE,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,h,N,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,O,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,ad,bo,bp,bq,br,bs int32
var bt,bu,bv,b,p,bw int32
ae=m.G0
af=m.G4
if ae-af<65536{goto o
}
ag=m.G0
m.G0=ag-32
if uint32(l0)<=1119{j=l0<<1+22603168
goto g
}
if uint32(l0+-8192)<=4351{j=l0<<1+22589024
goto g
}
if uint32(l0-19968)<=20991{j=l0<<1+22574176
goto g
}
P= *(*int32)(unsafe.Add(a,_consts[48]))
if l0<P{goto j
}
ah= *(*int32)(unsafe.Add(a,_consts[49]))
if ah<=l0{goto j
}
j=(l0-P)<<1+22656096
g:Q=int32(*_u16(a,uint32(j)))
if Q!=0{c=Q
goto c
}
j:R=0
if l0<=65339{goto p
}
switch l0-65504{case 0:goto q
case 1:goto r
case 2:goto s
default:}
if l0!=65340{c=R
goto c
}
c=8512
c:k= *_i32(a,uint32(l1)+28)
if k&15!=1{goto t
}
l=k& -256
*_i32(a,uint32(l1)+28)=l
q= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=0
if l0==8419{goto u
}
if k&65280!=0{goto v
}
w:au= *_i32(a,uint32(l1)+24)
av= *_i32(a,uint32(l1)+16)
aw=m.T0[av].(func(*base.Module,int32,int32)int32)(m,q,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<0{goto d
}
*_i32(a,uint32(l1)+28)=0
f=0
x:if base.B2i32(l0!=35)&base.B2i32(9<uint32(l0-48))==0{goto y
}
switch l0-169{case 0:d=10204
e=f
goto e
default:case 5:goto z
}
if uint32(l0-8194)<=4759{goto A
}
if uint32(l0-126980)<=1724{goto B
}
if 1565<uint32(l0-1042477){goto d
}
X=l0-983040
B=13
C=0
C:Y=B+C
D=int32(uint32(Y)>>1)
Z=int32(*_u16(a,uint32(Y&-2)+uint32(_consts[50])))
if X<Z{goto D
}
if uint32(X)<=uint32(Z){goto E
}
E=B
F=D+1
F:if F<=E{B=E
C=F
goto C
}
d:G=1
H= *_i32(a,uint32(l1)+28)
if H&255!=G{g=c
I=G
i=H
goto h
}
aA= *_i32(a,uint32(l1)+32)
if aA==0{g=c
I=G
i=H
goto h
}
f:b=0
b:p=b
i:bw=m.G0
m.G0=bw+32
return p
o:base.Wasm_trap_unreachable()
for{}
s:c=8780
goto c
r:c=8562
goto c
q:c=8561
goto c
G:c=8514
goto c
H:c=8559
goto c
p:if l0==165{goto H
}
if l0==8741{goto G
}
if l0!=65293{c=R
goto c
}
c=8541
goto c
h:J=0
if base.B2i32(I&base.B2i32(41376<g)==J)&base.B2i32(J<g)==J{goto I
}
if 127<uint32(g){h=g
goto k
}
K=g
l:if i&65280!=0{goto J
}
K:aQ= *_i32(a,uint32(l1)+24)
aR= *_i32(a,uint32(l1)+16)
aS=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,K,aQ)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if 0<=aS{goto L
}
p= -1
goto i
e:aa=base.I32_div_s(d,int32(94))
g=aa<<8+8448|(d+aa*-94+33)-5632
I=0
i=e
goto h
E:aB=int32(*_u16(a,uint32(D<<1)+uint32(_consts[51])))
d=aB
e=f
goto e
t:f=k
goto x
u:switch q-35{case 0:d=9660
e=l
goto e
default:case 13:goto M
}
d=q+10101
e=l
goto e
M:d=10288
e=l
goto e
v:ai= *_i32(a,uint32(l1)+24)
aj= *_i32(a,uint32(l1)+16)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,27,ai)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak<0{goto d
}
am= *_i32(a,uint32(l1)+24)
an= *_i32(a,uint32(l1)+16)
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,40,am)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao<0{goto d
}
aq= *_i32(a,uint32(l1)+24)
ar= *_i32(a,uint32(l1)+16)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,66,aq)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as<0{goto d
}
goto w
a:return 0
y: *_i32(a,uint32(l1)+32)=l0
*_i32(a,uint32(l1)+28)=f|1
goto d
z:d=10205
e=f
goto e
A:r=111
s=0
N:S=r+s
t=int32(uint32(S)>>1)
T=int32(*_u16(a,uint32(S&-2)+uint32(_consts[52])))
if l0<T{goto O
}
if uint32(l0)<=uint32(T){goto P
}
u=r
v=t+1
Q:if v<=u{r=u
s=v
goto N
}
goto d
P:ay=int32(*_u16(a,uint32(t<<1)+uint32(_consts[53])))
d=ay
e=f
goto e
O:u=t-1
v=s
goto Q
B:U=l0-65536
w=507
x=0
R:V=w+x
y=int32(uint32(V)>>1)
W=int32(*_u16(a,uint32(V&-2)+uint32(_consts[54])))
if U<W{goto S
}
if uint32(U)<=uint32(W){goto T
}
z=w
A=y+1
U:if A<=z{w=z
x=A
goto R
}
goto d
T:az=int32(*_u16(a,uint32(y<<1)+uint32(_consts[55])))
d=az
e=f
goto e
S:z=y-1
A=x
goto U
D:E=D-1
F=C
goto F
k:if uint32(h-161)<=62{goto V
}
if 32382<uint32(h){goto f
}
if i&65280!=512{goto W
}
m: *_i32(a,uint32(l1)+28)=512
ad= -1
bo= *_i32(a,uint32(l1)+24)
bp= *_i32(a,uint32(l1)+16)
bq=m.T0[bp].(func(*base.Module,int32,int32)int32)(m,int32(uint32(h)>>8),bo)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq<0{b=ad
goto b
}
bs= *_i32(a,uint32(l1)+24)
bt= *_i32(a,uint32(l1)+16)
bu=m.T0[bt].(func(*base.Module,int32,int32)int32)(m,h&127,bs)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu<0{b=ad
goto b
}
goto f
L: *_i32(a,uint32(l1)+28)=0
goto f
X:aU=Fn4752(m,l0,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if 0<=aU{goto f
}
p= -1
goto i
I:n=1
o=22656560
Y:aC=int32(*_u16(a,uint32(o)))
if l0==aC{goto Z
}
aD=int32(*_u16(a,uint32(o+2)))
if l0==aD{ac=n
goto n
}
ab=n+2
if ab!=95{n=ab
o=o+4
goto Y
}
if l0!=0{goto X
}
K=0
goto l
n:if l0!=0{goto aa
}
K=0
goto l
Z:ac=n-1
goto n
aa:h=ac+11553
goto k
J:L= -1
aE= *_i32(a,uint32(l1)+24)
aF= *_i32(a,uint32(l1)+16)
aG=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,27,aE)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<0{b=L
goto b
}
aI= *_i32(a,uint32(l1)+24)
aJ= *_i32(a,uint32(l1)+16)
aK=m.T0[aJ].(func(*base.Module,int32,int32)int32)(m,40,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK<0{b=L
goto b
}
aM= *_i32(a,uint32(l1)+24)
aN= *_i32(a,uint32(l1)+16)
aO=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,66,aM)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<0{b=L
goto b
}
goto K
V:if i&65280!=256{goto ab
}
ac: *_i32(a,uint32(l1)+28)=256
a8= *_i32(a,uint32(l1)+24)
a9= *_i32(a,uint32(l1)+16)
ba=m.T0[a9].(func(*base.Module,int32,int32)int32)(m,h&127,a8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if 0<=ba{goto f
}
p= -1
goto i
ab:N= -1
aW= *_i32(a,uint32(l1)+24)
aX= *_i32(a,uint32(l1)+16)
aY=m.T0[aX].(func(*base.Module,int32,int32)int32)(m,27,aW)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY<0{b=N
goto b
}
a0= *_i32(a,uint32(l1)+24)
a1= *_i32(a,uint32(l1)+16)
a2=m.T0[a1].(func(*base.Module,int32,int32)int32)(m,40,a0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2<0{b=N
goto b
}
a4= *_i32(a,uint32(l1)+24)
a5= *_i32(a,uint32(l1)+16)
a6=m.T0[a5].(func(*base.Module,int32,int32)int32)(m,73,a4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6<0{b=N
goto b
}
goto ac
W:O= -1
bc= *_i32(a,uint32(l1)+24)
bd= *_i32(a,uint32(l1)+16)
be=m.T0[bd].(func(*base.Module,int32,int32)int32)(m,27,bc)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<0{b=O
goto b
}
bg= *_i32(a,uint32(l1)+24)
bh= *_i32(a,uint32(l1)+16)
bi=m.T0[bh].(func(*base.Module,int32,int32)int32)(m,36,bg)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi<0{b=O
goto b
}
bk= *_i32(a,uint32(l1)+24)
bl= *_i32(a,uint32(l1)+16)
bm=m.T0[bl].(func(*base.Module,int32,int32)int32)(m,66,bk)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm<0{b=O
goto b
}
goto m
goto m
}
func Fn5281(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc int32
var cd,ce,cf,cg int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=j,l,o,q,s,u,w,y,A,C,E,G,I,K,N,P
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=R,T,V,X,Z,ab,ad,af,ah,aj,al,an,ap,ar,at,av
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ax,az,aB,aD,aF,aH,aJ,aL,aN,aP,aR,aT,aV,aX,aZ,a1
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=a3,a5,a7,a9,bb,bd,bf,bh,bj,bl,bn,bp,br,bt,bv,bx
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bz,bB,bD,bF,bH,bJ,bL,bN,bP,bR,bT,bV,bX,bZ,b1,b3
_,_,_,_,_,_=b5,b7,b9,cb,cd,cf
c=0
b=Fn11955(m,8549137,c,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn11957(m,b,8875210,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn11957(m,b,9040170,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn11957(m,b,8497602,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn11957(m,b,8397147,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
Fn11957(m,b,9001813,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[56]))=b
j=Fn11936(m,9283043,7,1,1,l1)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn11936(m,9318866,9,2,1,l1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn11936(m,9314841,10,8,1,l1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn11936(m,9315336,7,4,1,l1)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn11936(m,9317080,8,2,1,l1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn11936(m,9193582,7,16777216,1,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn11936(m,9261448,5,0,1,l1)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn11936(m,9313283,5,1,1,l1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn11936(m,9313766,6,2,1,l1)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn11936(m,9314468,7,3,1,l1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn11936(m,9249854,7,1,1,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn11936(m,9263056,7,0,1,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn11936(m,9224476,7,-1,1,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn11936(m,9237292,6,1,1,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn11936(m,9188080,6,2,1,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn11936(m,9191909,7,3,1,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn11936(m,9261204,6,4,1,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn11936(m,9240411,7,5,1,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11936(m,9185684,7,6,1,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11936(m,9186983,6,6,1,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn11936(m,9205767,6,7,1,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn11936(m,9297250,6,8,1,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11936(m,9261196,7,9,1,l1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn11936(m,9419556,7,10,1,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn11936(m,9179097,7,11,1,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn11936(m,9405138,7,12,1,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn11936(m,9297229,7,13,1,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn11936(m,9253473,7,14,1,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn11936(m,9253532,7,15,1,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn11936(m,9191728,9,16,1,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn11936(m,9312505,7,17,1,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn11936(m,9187785,7,18,1,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn11936(m,9237885,7,19,1,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn11936(m,9237368,7,20,1,l1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn11936(m,9249117,7,21,1,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11936(m,9179449,7,22,1,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn11936(m,9277667,6,23,1,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn11936(m,9179441,7,24,1,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn11936(m,9166228,7,25,1,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn11936(m,9253463,9,26,1,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn11936(m,9284757,7,27,1,l1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn11936(m,9277165,8,28,1,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn11936(m,9261161,7,29,1,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn11936(m,9241434,5,29,1,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn11936(m,9223296,6,30,1,l1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn11936(m,9205084,6,31,1,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn11936(m,9172858,7,31,1,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn11936(m,9268388,9,0,1,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=Fn11936(m,9268409,11,1,1,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn11936(m,9266368,11,2,1,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn11936(m,9231715,7,0,1,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=Fn11936(m,9263203,9,128,1,l1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=Fn11936(m,9290519,8,-1,1,l1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=Fn11936(m,9232274,8,-2,1,l1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf=Fn11936(m,9235886,8,-3,1,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=Fn11936(m,9241482,10,-4,1,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn11936(m,9241431,8,-5,1,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn11936(m,9261187,8,-6,1,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn11936(m,9315325,10,1,1,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn11936(m,9317397,10,2,1,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn11936(m,9317171,10,3,1,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=Fn11936(m,9317114,11,4,1,l1)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv=Fn11936(m,9317068,11,5,1,l1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
bx=Fn11936(m,9314827,13,6,1,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=Fn11936(m,9223950,11,27,1,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn11936(m,9312492,12,12,1,l1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn11936(m,9263765,12,28,1,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn11936(m,9249764,12,6,1,l1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=Fn11936(m,9277116,11,71,1,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
bJ=Fn11936(m,9221443,12,2,1,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL=Fn11936(m,9253569,11,63,1,l1)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN=Fn11936(m,9254598,12,48,1,l1)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
bP=Fn11936(m,9283280,11,1,1,l1)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=Fn11936(m,9191115,12,21,1,l1)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn11936(m,9241451,9,29,1,l1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn11936(m,9229346,12,31,1,l1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn11936(m,9238295,11,32,1,l1)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ=Fn11936(m,9302841,12,33,1,l1)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
b1=Fn11936(m,9278800,18,37,1,l1)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3=Fn11936(m,9302814,12,41,1,l1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5=Fn11936(m,9188488,12,44,1,l1)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b7=Fn11936(m,9322949,13,45,1,l1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9=Fn11936(m,9229318,13,54,1,l1)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=Fn11936(m,9167256,13,74,1,l1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
cd=Fn11936(m,9321043,12,51,1,l1)
a=m.M
ce=m.ExcPending
if ce==0{cf=28100252
cg= *(*int32)(unsafe.Add(a,_consts[57]))
*(*int32)(unsafe.Add(a,_consts[58]))=cg
*(*int32)(unsafe.Add(a,_consts[57]))=3921
return 0
}
a:return 0
}
func Fn8609(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,aW,d,F,aa,aX,w,ab,aY,ac,ad,ae,af,ag,aZ,x int32
var n,a0,i,a1,a2,y,a3,f,ah,ai,z,a4,a5,j,aj,ak int32
var al,am,a6,an,ao,ap,a7,a8,a9,ba,bb,G,bc,bd,be,aq int32
var bf,c,ar,as,A,bg,bh,k,at,au,o,av,s,t,bi,bj int32
var H,bk,aw,I,J,K,ax,ay,az,L,aA,N,bl,bm,bn,bo int32
var bp,bq,O,br,bs,bt,aB,B,u,aC,bu,bv,g,bw,C,aD int32
var P,bx,by,bz,b,h,aE,aF,D,Q,aG,bA,aH,p,aI,E int32
var q,R,bB,bC,l,aJ,aK,bD,bE,bF,S,aL,T,aM,v,bG int32
var bH,U,V,W,X,bI int32
var bJ,aN,bK,aO,bL,bM,bN,bO,aP,aQ,e,Y,aR,Z,aS,aT int64
var aU,bP,aV int64
var bQ,bR,bS,bT float64
_,_=bd,bs
r=0
aW=m.G0
d=aW-16
m.G0=d
F= *_i32(a,uint32(l0)+28)
if uint32(F-4)<=4294967292{goto o
}
w=l0+48
ab=9
aY=int32(*_u8(a,uint32(l0)+56))
if aY!=7{goto p
}
if F!=1{goto q
}
B= *_i32(a,uint32(w))
u= *_i32(a,uint32(B)+24)
if u!=0{goto r
}
s: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
d:m.G0=d+16
return
f:Fn11503(m,X,V,0,W,U)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto d
o:aa=1
Fn11502(m,aa,3)
a=m.M
aX=m.ExcPending
if aX==0{U=0
V=r
W=r
X=aa
goto f
}
a:return
p:U=w
V=1
W=6
X=ab
goto f
r:aC=Fn13257(m,u)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aC
Fn13263(m,aC)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
g= *_i32(a,uint32(l1))
bw= *_i32(a,uint32(g)+16)
C= *_i32(a,uint32(g)+20)
aD=4
P=bw+C<<(uint(aD)%32)
bx=int32(*_u8(a,uint32(B)+8))
if bx&aD==0{goto i
}
by= *_i32(a,uint32(B)+20)
bz= *_i32(a,uint32(B)+24)
if by!=bz{goto i
}
aP=base.I64_extend_i32_u(u)
aQ=aP&7
if uint32(u)<8{goto t
}
b=P
e=0
u: *_i64(a,uint32(b))=e
h=4
*_i32(a,uint32(b+120))=h
*_i64(a,uint32(b+112))=e+7
*_i32(a,uint32(b+104))=h
*_i64(a,uint32(b+96))=e+6
*_i32(a,uint32(b+88))=h
*_i64(a,uint32(b+80))=e+5
*_i32(a,uint32(b+72))=h
*_i64(a,uint32(b- -64))=e+4
*_i32(a,uint32(b+56))=h
*_i64(a,uint32(b+48))=e+3
*_i32(a,uint32(b+40))=h
*_i64(a,uint32(b+32))=e+2
*_i32(a,uint32(b+24))=h
*_i64(a,uint32(b+16))=e+1
*_i32(a,uint32(b+8))=h
aE=b+128
Y=e+8
if Y!=aP&4294967288{b=aE
e=Y
goto u
}
if aQ==0{goto v
}
aF=aE
aR=Y
w:D=aF
Z=aR
aS=aQ
x: *_i64(a,uint32(D))=Z
*_i32(a,uint32(D+8))=4
aT=1
aU=aS-aT
if aU!=0{D=D+16
Z=Z+aT
aS=aU
goto x
}
v:v=u+C
j: *_i32(a,uint32(g)+32)=0
*_i64(a,uint32(g)+40)=base.I64_extend_i32_u(v)
bG= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=v
bH= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=bH+(v-bG)
goto d
q:if F!=3{x=0
goto g
}
ac=int32(*_u8(a,uint32(l0)+88))
if ac==3{x=1
goto g
}
ad=2
if ac!=ad{goto y
}
x=0
g:n= *_i32(a,uint32(w))
a0= *_i32(a,uint32(n)+24)
if a0==0{goto s
}
i=l0- -64
a1=Fn13254(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a1
y= *_i32(a,uint32(n)+20)
if x!=0{goto z
}
if y==0{goto d
}
bf= *_i32(a,uint32(n)+16)
c=bf
ar=0
as=y
A=r
A:bg=int32(*_u8(a,uint32(n)+8))
if bg&4!=0{goto B
}
bh= *_i32(a,uint32(c)+24)
bK= *_i64(a,uint32(c)+16)
aO=bK
k=bh
at=A
au=c+32
C:o=int32(*_u8(a,uint32(c)+8))
if o==0{goto b
}
av=int32(*_u8(a,uint32(l0)+72))
if av!=4{goto D
}
if o!=4{goto E
}
bL= *_i64(a,uint32(i))
bM= *_i64(a,uint32(c))
if bL==bM{goto c
}
b:aB=as-1
if aB!=0{c=au
ar=k
as=aB
A=at
goto A
}
goto d
y:ae=3
af=l0+80
ag=Fn11523(m,af,ae)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ag==2{U=af
V=ae
W=ad
X=ab
goto f
}
x=base.B2i32(ag!=0)
goto g
z:if y==0{goto d
}
a3= *_i32(a,uint32(n)+16)
f=a3
ah=0
ai=y
z=r
F:a4=int32(*_u8(a,uint32(n)+8))
if a4&4!=0{goto G
}
a5= *_i32(a,uint32(f)+24)
bJ= *_i64(a,uint32(f)+16)
aN=bJ
j=a5
aj=z
ak=f+32
H:al=int32(*_u8(a,uint32(f)+8))
switch al{case 0:goto h
default:an=f
ao=al
case 10:goto I
}
J:ap=ao&255
a7=int32(*_u8(a,uint32(l0)+72))
if ap!=a7{goto h
}
if 4<=uint32(ap){goto K
}
L:if j!=0{goto M
}
*_i64(a,uint32(d))=aN
G=4
k: *_i32(a,uint32(d)+8)=G
bc= *_i32(a,uint32(l1))
bd=Fn13302(m,bc,d)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
h:aq=ai-1
if aq!=0{f=ak
ah=j
ai=aq
z=aj
goto F
}
goto d
G:aN=base.I64_extend_i32_u(z)
j=ah
aj=z+1
ak=f+16
goto H
I:am= *_i32(a,uint32(f))
a6=int32(*_u8(a,uint32(am)+16))
an=am+8
ao=a6
goto J
K:a8=Fn13691(m,i,an)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto h
}
goto L
M: *_i32(a,uint32(d))=j
ba=int32(*_u8(a,uint32(j)+4))
if ba&64!=0{G=6
goto k
}
bb= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bb+1
G=262
goto k
B:aO=base.I64_extend_i32_u(A)
k=ar
at=A+1
au=c+16
goto C
c:if k!=0{goto N
}
*_i64(a,uint32(d))=aO
O=4
l: *_i32(a,uint32(d)+8)=O
br= *_i32(a,uint32(l1))
bs=Fn13302(m,br,d)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
e:bn=Fn13685(m,i,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!=0{goto b
}
goto c
O:bS= *_f64(a,uint32(i))
bT= *_f64(a,uint32(c))
if base.F64_eq(bS,bT)!=0{goto c
}
goto b
P:bR= *_f64(a,uint32(c))
bO= *_i64(a,uint32(i))
if base.F64_ne(bR,base.F64_convert_i64_s(bO))!=0{goto b
}
goto c
Q:if o!=6{goto e
}
s= *_i32(a,uint32(i))
t= *_i32(a,uint32(c))
if s==t{goto c
}
bi=int32(*_i8(a,uint32(s)+20))
if bi<=57{goto R
}
S:H= *_i32(a,uint32(s)+16)
bk= *_i32(a,uint32(t)+16)
if H!=bk{goto b
}
aw=20
I=0
if H==I{N=I
goto m
}
J=s+aw
K=t+aw
ax=H
T:ay=int32(*_u8(a,uint32(J)))
az=int32(*_u8(a,uint32(K)))
if ay==az{goto U
}
N=ay-az
m:if N==0{goto c
}
goto b
V:if o==5{goto O
}
if o!=4{goto e
}
bQ= *_f64(a,uint32(i))
bN= *_i64(a,uint32(c))
if base.F64_eq(bQ,base.F64_convert_i64_s(bN))!=0{goto c
}
goto b
D:switch av-5{case 0:goto V
case 1:goto Q
default:goto e
}
E:if o==5{goto P
}
goto e
W:bl=Fn13716(m,s,t)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{goto c
}
goto b
R:bj=int32(*_i8(a,uint32(t)+20))
if bj<58{goto W
}
goto S
U:L=1
aA=ax-L
if aA!=0{J=J+L
K=K+L
ax=aA
goto T
}
N=I
goto m
N: *_i32(a,uint32(d))=k
bp=int32(*_u8(a,uint32(k)+4))
if bp&64!=0{O=6
goto l
}
bq= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bq+1
O=262
goto l
i:Q= *_i32(a,uint32(w))
aG= *_i32(a,uint32(Q)+20)
if aG==0{v=C
goto j
}
bA= *_i32(a,uint32(Q)+16)
aH=0
p=P
aI=aG
E=r
q=bA
R=C
X:bB=int32(*_u8(a,uint32(Q)+8))
if bB&4!=0{goto Y
}
bC= *_i32(a,uint32(q)+24)
bP= *_i64(a,uint32(q)+16)
l=bC
aV=bP
aJ=E
aK=q+32
Z:bD=int32(*_u8(a,uint32(q)+8))
if bD!=0{goto aa
}
aL=p
T=R
ab:aM=aI-1
if aM!=0{aH=l
p=aL
aI=aM
E=aJ
q=aK
R=T
goto X
}
v=T
goto j
t:aF=P
aR=0
goto w
Y:l=aH
aV=base.I64_extend_i32_u(E)
aJ=E+1
aK=q+16
goto Z
aa:if l!=0{goto ac
}
*_i64(a,uint32(p))=aV
S=4
n: *_i32(a,uint32(p)+8)=S
aL=p+16
T=R+1
goto ab
ac: *_i32(a,uint32(p))=l
bE=int32(*_u8(a,uint32(l)+4))
if bE&64!=0{S=6
goto n
}
bF= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bF+1
S=262
goto n
}
func Fn9359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ah,ai,o,cJ,z,cK,N,cL,h,O,c,cM,cN,bi,aj,bj int32
var bk,cO,bl,cP,ak,P,cQ,al,am,an,bm,bn,bo,ao,bp,ap int32
var bq,aq,cR,j,br,p,ar,q,bs,bt,bu,A,as,Z,cS,B int32
var bv,cT,cU,bw,cV,bx,at,au,av,aw,by,cW,ax,bz,ay,v int32
var Q,cX,cY,bA,bB,cZ,c0,bC,C,aa,az,R,S,c1,bD,c2 int32
var aA,bE,T,e,c3,bF,g,c4,i,D,b,c5,c6,bG,aB,bH int32
var bI,c7,bJ,c8,aC,U,c9,aD,aE,aF,bK,bL,bM,aG,bN,aH int32
var bO,aI,da,k,bP,r,aJ,s,bQ,bR,bS,E,aK,ab,db,F int32
var bT,dc,dd,bU,de,bV,aL,aM,aN,aO,bW,df,aP,bX,aQ,w int32
var V,dg,dh,bY,bZ,di,dj,b0,G,ac,dk,b1,aR,l,dl,dm int32
var b2,b3,aS,aT,aU,b4,b5,b6,aV,b7,aW,dn,b8,do,b9,dp int32
var W,dq,ca,dr,ds,dt,cb,cc,du,cd,aX,ce,ad,dv,dw,cf int32
var aY,dx,cg,H,ch,ci,dy,x,dz,f,d,I,dA,dB,cj,aZ int32
var ck,cl,dC,cm,dD,a0,X,dE,a1,a2,a3,cn,co,cp,a4,cq int32
var a5,cr,a6,dF,n,cs,t,a7,u,ct,cu,cv,J,a8,ae,dG int32
var K,cw,dH,dI,cx,dJ,cy,a9,ba,bb,bc,cz,dK,bd,cA,be int32
var y,Y,dL,dM,cB,cC,dN,dO,cD,L,af,bf,bg,cE,cF,bh int32
var cG,dP,dQ,dR,cH,dS,dT,dU,cI,dV,dW,dX,ag int32
var dY,dZ,d0 int64
ah= *_i32(a,uint32(l2)+16)
ai= *_i32(a,uint32(l0)+16)
if uint32(ah)<uint32(ai){goto t
}
if uint32(ai)<uint32(ah){goto b
}
l=Fn13712(m,l2,0)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm= *_i32(a,uint32(l)+4)
b2=dm&64
b3= *_i32(a,uint32(l)+16)
aS=0
if b3==aS{aW=aS
goto j
}
aT=l1
aU=l+20
b4=b3
u:b5=int32(*_u8(a,uint32(aT)))
b6=int32(*_u8(a,uint32(aU)))
if b5==b6{goto v
}
aW=b5-b6
j:if aW!=0{goto w
}
if b2!=0{goto k
}
do= *_i32(a,uint32(l))
b9=do-1
*_i32(a,uint32(l))=b9
if b9!=0{goto k
}
Fn11415(m,l)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
k:W=Fn11462(m,(l4+28)&-8)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i32(a,uint32(W)+16)=l4
*_i64(a,uint32(W)+8)=0
*_i64(a,uint32(W))=94489280513
ca=W+20
if l4!=0{goto x
}
y:dr=0
*_u8(a,uint32(ca+l4))=uint8(dr)
dZ= *_i64(a,uint32(l5))
*_i64(a,uint32(l5))=dZ+1
ag=W
i:return ag
b:dW=int32(*_u8(a,uint32(l0)+4))
if dW&64!=0{goto z
}
dX= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=dX+1
return l0
c:dT=int32(*_u8(a,uint32(o)+4))
if dT&64!=0{goto l
}
dU= *_i32(a,uint32(o))
cI=dU-1
*_i32(a,uint32(o))=cI
if cI!=0{goto l
}
Fn11415(m,o)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
l:if O!=0{ag=O
goto i
}
goto b
A:cd= *_i32(a,uint32(e)+16)
aX=l4-cd
if uint32(cd)<uint32(l4){goto B
}
dw= *_i32(a,uint32(l0)+16)
cf=dw+aX*D
aY=Fn11462(m,(cf+28)&-8)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
*_i64(a,uint32(aY)+8)=0
*_i64(a,uint32(aY))=94489280513
cg=cf
H=aY
C: *_i32(a,uint32(H)+16)=cg
ch=20
ci=l0+ch
dy= *_i32(a,uint32(l0)+16)
x=l1+dy
dz= *_i32(a,uint32(e)+16)
f=l1
d=dz
I=H+ch
D:switch d{case 0:af=f
goto m
case 1:goto E
default:}
cj=x-f
if uint32(cj)<uint32(d){goto d
}
if base.B2i32(1023<uint32(cj))&base.B2i32(9<=uint32(d))==0{goto F
}
a6=0
dF=m.G0
n=dF-1024
m.G0=n
cs=d-1
if uint32(x-f)<=uint32(cs){goto G
}
t=d+1
a7= -1024
H:u=n+a7
*_i32(a,uint32(u+1052))=t
*_i32(a,uint32(u+1048))=t
*_i32(a,uint32(u+1044))=t
*_i32(a,uint32(u+1040))=t
*_i32(a,uint32(u+1036))=t
*_i32(a,uint32(u+1032))=t
*_i32(a,uint32(u+1028))=t
*_i32(a,uint32(u+1024))=t
ct=a7+32
if ct!=0{a7=ct
goto H
}
cu=3
cv=d&cu
if uint32(cu)<=uint32(cs){goto I
}
ba=a6
J:bb=d-ba
bc=g+ba
cz=cv
K:dK=int32(*_u8(a,uint32(bc)))
*_i32(a,uint32(n+dK<<2))=bb
bd=1
cA=cz-bd
if cA!=0{bb=bb-bd
bc=bc+bd
cz=cA
goto K
}
L:be=x-d
if uint32(be)<uint32(f){goto M
}
y=f
N:Y=0
O:dL=int32(*_u8(a,uint32(g+Y)))
dM=int32(*_u8(a,uint32(y+Y)))
if dL!=dM{goto P
}
cB=Y+1
if d!=cB{Y=cB
goto O
}
L=y
e:m.G0=n+1024
af=L
m:if af==0{goto d
}
bf=af
Q:bg=bf-f
if bg!=0{goto R
}
S:cE=bg+I
if l4!=0{goto T
}
U:d0= *_i64(a,uint32(l5))
*_i64(a,uint32(l5))=d0+1
cF= *_i32(a,uint32(e)+16)
f=bf+cF
d=cF
I=cE+l4
goto D
n:Fn11415(m,cc)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
goto b
f:if D!=0{goto A
}
ds=int32(*_u8(a,uint32(e)+4))
if ds&64!=0{goto b
}
dt= *_i32(a,uint32(e))
cb=dt-1
*_i32(a,uint32(e))=cb
if cb!=0{goto b
}
cc=e
goto n
t:if l4==ah{goto V
}
T=l1+ai
e=Fn13712(m,l2,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
bF=e+21
g=e+20
c4= *_i32(a,uint32(e)+16)
i=l1
D=0
b=c4
W:switch b{case 0:ac=i
goto o
case 1:goto X
default:}
bG=T-i
if uint32(bG)<uint32(b){goto f
}
if base.B2i32(1023<uint32(bG))&base.B2i32(9<=uint32(b))==0{goto Y
}
aI=0
da=m.G0
k=da-1024
m.G0=k
bP=b-1
if uint32(T-i)<=uint32(bP){goto Z
}
r=b+1
aJ= -1024
aa:s=k+aJ
*_i32(a,uint32(s+1052))=r
*_i32(a,uint32(s+1048))=r
*_i32(a,uint32(s+1044))=r
*_i32(a,uint32(s+1040))=r
*_i32(a,uint32(s+1036))=r
*_i32(a,uint32(s+1032))=r
*_i32(a,uint32(s+1028))=r
*_i32(a,uint32(s+1024))=r
bQ=aJ+32
if bQ!=0{aJ=bQ
goto aa
}
bR=3
bS=b&bR
if uint32(bR)<=uint32(bP){goto ab
}
aM=aI
ac:aN=b-aM
aO=g+aM
bW=bS
ad:df=int32(*_u8(a,uint32(aO)))
*_i32(a,uint32(k+df<<2))=aN
aP=1
bX=bW-aP
if bX!=0{aN=aN-aP
aO=aO+aP
bW=bX
goto ad
}
ae:aQ=T-b
if uint32(aQ)<uint32(i){goto af
}
w=i
ag:V=0
ah:dg=int32(*_u8(a,uint32(g+V)))
dh=int32(*_u8(a,uint32(w+V)))
if dg!=dh{goto ai
}
bY=V+1
if b!=bY{V=bY
goto ah
}
G=w
g:m.G0=k+1024
ac=G
o:if ac==0{goto f
}
dk= *_i32(a,uint32(e)+16)
b1=ac
aR=dk
aj:i=b1+aR
D=D+1
b=aR
goto W
V:o=Fn13712(m,l2,0)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
z=o+20
cK= *_i32(a,uint32(l0)+16)
N=l1+cK
cL= *_i32(a,uint32(o)+16)
h=l1
O=0
c=cL
ak:switch c{case 0:aa=h
goto p
case 1:goto al
default:}
bi=N-h
if uint32(bi)<uint32(c){goto c
}
if base.B2i32(8<uint32(c))&base.B2i32(1024<=uint32(bi))==0{goto am
}
aq=0
cR=m.G0
j=cR-1024
m.G0=j
br=c-1
if uint32(N-h)<=uint32(br){goto an
}
p=c+1
ar= -1024
ao:q=j+ar
*_i32(a,uint32(q+1052))=p
*_i32(a,uint32(q+1048))=p
*_i32(a,uint32(q+1044))=p
*_i32(a,uint32(q+1040))=p
*_i32(a,uint32(q+1036))=p
*_i32(a,uint32(q+1032))=p
*_i32(a,uint32(q+1028))=p
*_i32(a,uint32(q+1024))=p
bs=ar+32
if bs!=0{ar=bs
goto ao
}
bt=3
bu=c&bt
if uint32(bt)<=uint32(br){goto ap
}
au=aq
aq:av=c-au
aw=z+au
by=bu
ar:cW=int32(*_u8(a,uint32(aw)))
*_i32(a,uint32(j+cW<<2))=av
ax=1
bz=by-ax
if bz!=0{av=av-ax
aw=aw+ax
by=bz
goto ar
}
as:ay=N-c
if uint32(ay)<uint32(h){goto at
}
v=h
au:Q=0
av:cX=int32(*_u8(a,uint32(z+Q)))
cY=int32(*_u8(a,uint32(v+Q)))
if cX!=cY{goto aw
}
bA=Q+1
if c!=bA{Q=bA
goto av
}
C=v
h:m.G0=j+1024
aa=C
p:if aa==0{goto c
}
az=aa
ax:if O==0{goto ay
}
aA=O
az:if l4!=0{goto aA
}
aB:dY= *_i64(a,uint32(l5))
*_i64(a,uint32(l5))=dY+1
bE= *_i32(a,uint32(o)+16)
h=az+bE
O=aA
c=bE
goto ak
a:return 0
al:cM=int32(*_i8(a,uint32(z)))
cN=Fn37982(m,h,cM,N-h)
a=m.M
aa=cN
goto p
am:aj=N-c
if uint32(aj)<uint32(h){goto c
}
bj=c-2
bk=1
cO=int32(*_i8(a,uint32(z)))
bl=c-bk
cP=int32(*_u8(a,uint32(z+bl)))
ak=h
aC:P=Fn37982(m,ak,cO,aj+bk-ak)
a=m.M
if P==0{goto c
}
cQ=int32(*_u8(a,uint32(P+bl)))
if cQ==cP{goto aD
}
aE:bq=P+1
if uint32(bq)<=uint32(aj){ak=bq
goto aC
}
goto c
aD:al=0
if bj==al{ap=al
goto q
}
am=o+21
an=P+1
bm=bj
aF:bn=int32(*_u8(a,uint32(am)))
bo=int32(*_u8(a,uint32(an)))
if bn==bo{goto aG
}
ap=bn-bo
q:if ap==0{az=P
goto ax
}
goto aE
aG:ao=1
bp=bm-ao
if bp!=0{am=am+ao
an=an+ao
bm=bp
goto aF
}
ap=al
goto q
an:C=aq
goto h
ap:A=c
as=aq
aH:Z=z+as
cS=int32(*_u8(a,uint32(Z)))
B=2
*_i32(a,uint32(j+cS<<(uint(B)%32)))=A
bv=1
cT=int32(*_u8(a,uint32(Z+bv)))
*_i32(a,uint32(j+cT<<(uint(B)%32)))=A-bv
cU=int32(*_u8(a,uint32(Z+B)))
*_i32(a,uint32(j+cU<<(uint(B)%32)))=A-B
bw=3
cV=int32(*_u8(a,uint32(Z+bw)))
*_i32(a,uint32(j+cV<<(uint(B)%32)))=A-bw
bx=4
at=as+bx
if c&-4!=at{A=A-bx
as=at
goto aH
}
if bu==0{goto as
}
au=at
goto aq
at:C=0
goto h
aI:C=bB
goto h
aw:if c==Q{goto aJ
}
bB=0
if v==ay{C=bB
goto h
}
cZ=int32(*_u8(a,uint32(v+c)))
c0= *_i32(a,uint32(j+cZ<<2))
bC=v+c0
if uint32(bC)<=uint32(ay){v=bC
goto au
}
goto aI
aJ:C=v
goto h
ay:R= *_i32(a,uint32(l0)+16)
S=Fn11462(m,(R+28)&-8)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(S)+16)=R
*_i64(a,uint32(S)+8)=0
*_i64(a,uint32(S))=94489280513
bD=S+20
if R!=0{goto aK
}
aL:c2=0
*_u8(a,uint32(R+bD))=uint8(c2)
aA=S
goto az
aK:base.MemoryCopy(m,bD,l0+20,R)
goto aL
aA:base.MemoryCopy(m,aA+(az-l1)+20,l3,l4)
goto aB
X:c5=int32(*_i8(a,uint32(g)))
c6=Fn37982(m,i,c5,T-i)
a=m.M
ac=c6
goto o
Y:aB=T-b
if uint32(aB)<uint32(i){goto f
}
bH=b-2
bI=1
c7=int32(*_i8(a,uint32(g)))
bJ=b-bI
c8=int32(*_u8(a,uint32(g+bJ)))
aC=i
aM:U=Fn37982(m,aC,c7,aB+bI-aC)
a=m.M
if U==0{goto f
}
c9=int32(*_u8(a,uint32(U+bJ)))
if c9==c8{goto aN
}
aO:bO=U+1
if uint32(bO)<=uint32(aB){aC=bO
goto aM
}
goto f
aN:aD=0
if bH==aD{aH=aD
goto r
}
aE=bF
aF=U+1
bK=bH
aP:bL=int32(*_u8(a,uint32(aE)))
bM=int32(*_u8(a,uint32(aF)))
if bL==bM{goto aQ
}
aH=bL-bM
r:if aH==0{b1=U
aR=b
goto aj
}
goto aO
aQ:aG=1
bN=bK-aG
if bN!=0{aE=aE+aG
aF=aF+aG
bK=bN
goto aP
}
aH=aD
goto r
Z:G=aI
goto g
ab:E=b
aK=aI
aR:ab=g+aK
db=int32(*_u8(a,uint32(ab)))
F=2
*_i32(a,uint32(k+db<<(uint(F)%32)))=E
bT=1
dc=int32(*_u8(a,uint32(ab+bT)))
*_i32(a,uint32(k+dc<<(uint(F)%32)))=E-bT
dd=int32(*_u8(a,uint32(ab+F)))
*_i32(a,uint32(k+dd<<(uint(F)%32)))=E-F
bU=3
de=int32(*_u8(a,uint32(ab+bU)))
*_i32(a,uint32(k+de<<(uint(F)%32)))=E-bU
bV=4
aL=aK+bV
if b&-4!=aL{E=E-bV
aK=aL
goto aR
}
if bS==0{goto ae
}
aM=aL
goto ac
af:G=0
goto g
aS:G=bZ
goto g
ai:if b==V{goto aT
}
bZ=0
if w==aQ{G=bZ
goto g
}
di=int32(*_u8(a,uint32(w+b)))
dj= *_i32(a,uint32(k+di<<2))
b0=w+dj
if uint32(b0)<=uint32(aQ){w=b0
goto ag
}
goto aS
aT:G=w
goto g
v:aV=1
b7=b4-aV
if b7!=0{aT=aT+aV
aU=aU+aV
b4=b7
goto u
}
aW=aS
goto j
w:if b2!=0{goto b
}
dn= *_i32(a,uint32(l))
b8=dn-1
*_i32(a,uint32(l))=b8
if b8==0{cc=l
goto n
}
goto b
x:base.MemoryCopy(m,ca,l3,l4)
goto y
B:ce= *_i32(a,uint32(l0)+16)
ad=Fn11476(m,D,aX,(ce+28)&-8)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if ad!=0{*_i64(a,uint32(ad)+8)=0
*_i64(a,uint32(ad))=94489280513
cg=ce+aX*D
H=ad
goto C
}
return 0
aU:if uint32(f)<uint32(x){goto aV
}
cG=I
aW:dP=0
*_u8(a,uint32(cG))=uint8(dP)
dQ=int32(*_u8(a,uint32(e)+4))
if dQ&64!=0{ag=H
goto i
}
dR= *_i32(a,uint32(e))
cH=dR-1
*_i32(a,uint32(e))=cH
if cH!=0{ag=H
goto i
}
Fn11415(m,e)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
return H
d:goto aU
E:dA=int32(*_i8(a,uint32(g)))
dB=Fn37982(m,f,dA,x-f)
a=m.M
af=dB
goto m
F:aZ=x-d
if uint32(aZ)<uint32(f){goto d
}
ck=d-2
cl=1
dC=int32(*_i8(a,uint32(g)))
cm=d-cl
dD=int32(*_u8(a,uint32(g+cm)))
a0=f
aX:X=Fn37982(m,a0,dC,aZ+cl-a0)
a=m.M
if X==0{goto d
}
dE=int32(*_u8(a,uint32(X+cm)))
if dE==dD{goto aY
}
aZ:cr=X+1
if uint32(cr)<=uint32(aZ){a0=cr
goto aX
}
goto d
aY:a1=0
if ck==a1{a5=a1
goto s
}
a2=bF
a3=X+1
cn=ck
a0:co=int32(*_u8(a,uint32(a2)))
cp=int32(*_u8(a,uint32(a3)))
if co==cp{goto a1
}
a5=co-cp
s:if a5==0{bf=X
goto Q
}
goto aZ
a1:a4=1
cq=cn-a4
if cq!=0{a2=a2+a4
a3=a3+a4
cn=cq
goto a0
}
a5=a1
goto s
G:L=a6
goto e
I:J=d
a8=a6
a2:ae=g+a8
dG=int32(*_u8(a,uint32(ae)))
K=2
*_i32(a,uint32(n+dG<<(uint(K)%32)))=J
cw=1
dH=int32(*_u8(a,uint32(ae+cw)))
*_i32(a,uint32(n+dH<<(uint(K)%32)))=J-cw
dI=int32(*_u8(a,uint32(ae+K)))
*_i32(a,uint32(n+dI<<(uint(K)%32)))=J-K
cx=3
dJ=int32(*_u8(a,uint32(ae+cx)))
*_i32(a,uint32(n+dJ<<(uint(K)%32)))=J-cx
cy=4
a9=a8+cy
if d&-4!=a9{J=J-cy
a8=a9
goto a2
}
if cv==0{goto L
}
ba=a9
goto J
M:L=0
goto e
a3:L=cC
goto e
P:if d==Y{goto a4
}
cC=0
if y==be{L=cC
goto e
}
dN=int32(*_u8(a,uint32(y+d)))
dO= *_i32(a,uint32(n+dN<<2))
cD=y+dO
if uint32(cD)<=uint32(be){y=cD
goto N
}
goto a3
a4:L=y
goto e
R:base.MemoryCopy(m,I,ci+(f-l1),bg)
goto S
T:base.MemoryCopy(m,cE,l3,l4)
goto U
aV:bh=x-f
if bh!=0{goto a5
}
a6:cG=bh+I
goto aW
a5:base.MemoryCopy(m,I,ci+(f-l1),bh)
goto a6
z:return l0
}
func Fn13188(m*base.Module,l0 int32){a:=m.M
var o,am,b,E,F,G,H,I,j,p,s,an,t,ao,ap,aq int32
var ar,J,as,K,at,L,u,au,N,O,P,Q,c,R,e,h int32
var i,av,aw,ax,ay,az,aA,aB,f,S,T,aC,aD,aE,aF,aG int32
var aH,aI,v,aJ,aK,aL,U,aM,d,w,V,W,x,X,Y,aN int32
var aO,aP,Z,aQ,aa,aR,aS,aT,k,aU,y,l,ab,aV,ac,aW int32
var aX,aY,z,ad,aZ,a0,a1,q,ae,A,a2,a3,a4,a5,af,ag int32
var B,ah,ai,a6,C,a7,a8,a9,ba,bb,aj,bc,bd,be,bf int32
var r,ak,D,g,bg,bh,bi,bj,bk,n,al,bl,bm int64
_,_,_=aK,aN,aS
o=0
am=m.G0
b=am-208
m.G0=b
E=o
F=o
G= -1
H=o
I=o
j=o
r=0
f:if G==1{goto g
}
*_i32(a,uint32(b)+180)=j
*_i64(a,uint32(b)+184)=r
p= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(b)+204)=p
s=p+192
*_i32(a,uint32(b)+200)=s
an= *_i32(a,uint32(p)+192)
t=base.B2i32(an==0)
*_u8(a,uint32(b)+199)=uint8(t)
ak=Fn13411(m,8843586,15)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if ak!=0{D=ak
goto c
}
*_i32(a,uint32(b)+180)=j
*_i64(a,uint32(b)+184)=r
*_u8(a,uint32(b)+199)=uint8(t)
*_i32(a,uint32(b)+200)=s
*_i32(a,uint32(b)+204)=p
ap= *(*int32)(unsafe.Add(a,_consts[60]))
aq= *_i32(a,uint32(ap)+80)
ar= *(*int32)(unsafe.Add(a,_consts[61]))
J=Fn13325(m,ar,aq)
a=m.M
if J==0{goto h
}
as= *_i32(a,uint32(J))
K= *_i32(a,uint32(as)+20)
at= *(*int32)(unsafe.Add(a,_consts[2]))
if K!=0{goto i
}
L=at
j:u=L
k:if u!=0{goto l
}
m:D=30719
c:N=0
*(*int32)(unsafe.Add(a,_consts[62]))=N
*(*int32)(unsafe.Add(a,_consts[63]))=b+16
O=b+16
P=b+12
if P==0{goto n
}
*_i32(a,uint32(O)+4)=1
*_i32(a,uint32(O))=P
Q=t
c=p
R=N
g=D
e=s
o:if R!=0{goto p
}
h=Q&1
if h==0{goto q
}
v= *(*int32)(unsafe.Add(a,_consts[64]))
if v!=0{goto r
}
*_i64(a,uint32(b)+184)=g
*_i32(a,uint32(b)+180)=j
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=c
*_u8(a,uint32(b)+199)=uint8(h)
U=Fn11454(m,16384)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
d=U
w=U
s: *(*int32)(unsafe.Add(a,_consts[62]))=d
V=16384
*(*int32)(unsafe.Add(a,_consts[65]))=V
W=d+V
*(*int32)(unsafe.Add(a,_consts[66]))=W
*(*int32)(unsafe.Add(a,_consts[67]))=d- -64
x=d+16
*_i32(a,uint32(c)+188)=x
*_i32(a,uint32(e))=x
n=0
*_i64(a,uint32(d)+56)=n
*_i64(a,uint32(d)+48)=n
*_i64(a,uint32(d)+40)=n
*_i64(a,uint32(d)+32)=n
*_i64(a,uint32(d)+24)=n
*_i64(a,uint32(d)+16)=n
X=0
*_i32(a,uint32(d)+8)=X
*_i32(a,uint32(d)+4)=W
*_i32(a,uint32(d))=x
*(*int32)(unsafe.Add(a,_consts[68]))=X
*(*uint32)(unsafe.Add(a,_consts[69]))=uint32(g)
*_i32(a,uint32(c)+144)=c+200
Y= *_i32(a,uint32(c)+188)
*_i32(a,uint32(Y)+12)=27831104
aN=28089392
aO= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=Y
aP= *_i32(a,uint32(e))
*_i32(a,uint32(aP)+32)=aO
Z= *_i32(a,uint32(c)+68)
aQ= *_i32(a,uint32(Z)+4)
aa= *_i32(a,uint32(Z))
*(*int32)(unsafe.Add(a,_consts[71]))=aQ+aa
aR= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[73]))=aa+aR+98304
*_i64(a,uint32(b)+184)=g
*_i32(a,uint32(b)+180)=w
*_u8(a,uint32(b)+199)=uint8(h)
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=c
aS=Fn12021(m,c+120,c+168)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
k=w
t: *_i64(a,uint32(b)+184)=g
*_i32(a,uint32(b)+180)=k
*_i32(a,uint32(b)+200)=e
*_u8(a,uint32(b)+199)=uint8(h)
*_i32(a,uint32(b)+204)=c
Fn13803(m,c+128)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
al=0
*_i64(a,uint32(c)+168)=al
y=0
*_i32(a,uint32(c)+136)=y
*_i64(a,uint32(c)+176)=al
*_i32(a,uint32(c)+184)=y
l= *_i32(a,uint32(c)+152)
if l==y{goto b
}
ab=0
*_i32(a,uint32(c)+152)=ab
aV= *_i32(a,uint32(l))
ac=aV-1
*_i32(a,uint32(l))=ac
if ac==ab{goto u
}
aX= *_i32(a,uint32(l)+4)
if aX&-1008!=0{goto b
}
*_i64(a,uint32(b)+184)=g
*_i32(a,uint32(b)+180)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=c
*_u8(a,uint32(b)+199)=uint8(h)
Fn13207(m,l)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
b:z= *(*int32)(unsafe.Add(a,_consts[74]))
if z==0{goto d
}
ad=int32(*_u8(a,uint32(c)+48))
if ad&4!=0{goto v
}
q=z
ae=ad
w:A=1
a2=ae|A
*_u8(a,uint32(c)+48)=uint8(a2)
a3= *_i32(a,uint32(q))
*_i32(a,uint32(q))=a3+A
*_u8(a,uint32(l0)+24)=uint8(A)
*_i32(a,uint32(l0)+16)=776
*_i32(a,uint32(l0)+8)=q
x: *_i64(a,uint32(b)+184)=g
*_i32(a,uint32(b)+180)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=c
*_u8(a,uint32(b)+199)=uint8(h)
Fn11968(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[63]))=0
*_i32(a,uint32(c)+64)=9798
be= *(*int32)(unsafe.Add(a,_consts[62]))
*_i32(a,uint32(c)+196)=be
bf= *_i32(a,uint32(c)+108)
*_i32(a,uint32(l0))=bf
m.G0=b+208
return
p:aj=2
*_u8(a,uint32(l0)+24)=uint8(aj)
bc=int32(*_u8(a,uint32(c)+48))
bd=bc|aj
*_u8(a,uint32(c)+48)=uint8(bd)
goto d
a:a5=int32(m.ExcTag)
bl=int64(m.ExcVals[0])
m.ExcPending=0
if a5==0{goto y
}
m.ExcPending=1
z:return
g:Q=E
c=F
R=H
g=r
e=I
goto o
h:u=0
goto k
i:L=K
goto j
l:au= *_i32(a,uint32(u)+16)
if au!=0{D=0
goto c
}
goto m
n:base.Wasm_trap_unreachable()
for{}
q:i= *_i32(a,uint32(c)+80)
bg= *_i64(a,uint32(i)+12)
*(*int64)(unsafe.Add(a,_consts[65]))=bg
av= *_i32(a,uint32(i))
*(*int32)(unsafe.Add(a,_consts[62]))=av
bh= *_i64(a,uint32(i)+4)
*(*int64)(unsafe.Add(a,_consts[67]))=bh
aw= *_i32(a,uint32(i)+20)
*(*int32)(unsafe.Add(a,_consts[69]))=aw
ax= *_i32(a,uint32(i)+24)
*(*int32)(unsafe.Add(a,_consts[68]))=ax
ay= *_i32(a,uint32(i)+32)
*(*int32)(unsafe.Add(a,_consts[59]))=ay
az= *_i32(a,uint32(i)+36)
*(*int32)(unsafe.Add(a,_consts[71]))=az
aA= *_i32(a,uint32(i)+40)
*(*int32)(unsafe.Add(a,_consts[73]))=aA
*_i32(a,uint32(b)+180)=j
*_i64(a,uint32(b)+184)=g
*_u8(a,uint32(b)+199)=uint8(h)
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=c
aB=m.G0
f=aB-32
m.G0=f
S=1
*_i32(a,uint32(f)+24)=S
T= *_i32(a,uint32(l0)+8)
aC=int32(*_u8(a,uint32(l0)+24))
if aC&S!=0{goto A
}
*_i32(a,uint32(f)+16)=T
bi= *_i64(a,uint32(l0)+12)
*_i64(a,uint32(f)+20)=bi
B: *_i32(a,uint32(l0)+16)=1
aE=0
*_u8(a,uint32(l0)+24)=uint8(aE)
aF= *_i32(a,uint32(c)+192)
bj= *_i64(a,uint32(f)+16)
*_i64(a,uint32(f))=bj
bk= *_i64(a,uint32(f)+24)
*_i64(a,uint32(f)+8)=bk
Fn14360(m,f,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[74]))
if aH!=0{goto C
}
D:m.G0=f+32
k=j
goto t
A:Fn11965(m,T)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto B
C:Fn13803(m,c+200)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(c)+208)=0
goto D
r:aJ= *_i32(a,uint32(v)+8)
*(*int32)(unsafe.Add(a,_consts[64]))=aJ
aK=28090652
aL= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[75]))=aL-1
d=v
w=j
goto s
u: *_i64(a,uint32(b)+184)=g
*_i32(a,uint32(b)+180)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=c
*_u8(a,uint32(b)+199)=uint8(h)
Fn13596(m,l)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
v: *_i64(a,uint32(b)+184)=g
*_i32(a,uint32(b)+180)=k
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+204)=c
*_u8(a,uint32(b)+199)=uint8(h)
aZ= *_i32(a,uint32(z)+16)
if aZ==28091552{goto x
}
a0=int32(*_u8(a,uint32(c)+48))
a1= *(*int32)(unsafe.Add(a,_consts[74]))
q=a1
ae=a0
goto w
y:af=int32(bl)
m.G0=b
ag= *_i32(a,uint32(af+4))
B= *_i32(a,uint32(af))
ah=b+12
ai= *_i32(a,uint32(B)+4)
if ai==0{goto e
}
if ah==0{goto e
}
a6= *_i32(a,uint32(B))
if a6==ah{goto E
}
C=0
F:if C!=0{goto G
}
Fn14365(m,B,ag)
a=m.M
bb=m.ExcPending
if bb!=0{goto z
}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
E:C=ai
goto F
G:a7= *_i32(a,uint32(b)+204)
a8= *_i32(a,uint32(b)+200)
a9=int32(*_u8(a,uint32(b)+199))
bm= *_i64(a,uint32(b)+184)
ba= *_i32(a,uint32(b)+180)
E=a9
F=a7
G=C
H=ag
I=a8
j=ba
r=bm
goto f
}
func Fn14595(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,a9,ba,bb,b,p,U,bc,bd,be,bf,bg,d,bh,bi,B int32
var bj,V,W,bk,X,Y,bl,bm,q,bn,Z,bo,h,c,bp,aa int32
var ab,ac,bq,ad,br,ae,r,bs,af,bt,bu,s,e,bv,ag,C int32
var i,f,bw,ah,ai,aj,bx,ak,al,k,by,t,bz,am,an,ao int32
var l,D,bA,ap,bB,E,F,bC,aq,bD,G,bE,j,bF,bG,ar int32
var as,u,at,bH,au,av,aw,v,ax,bI,ay,az,H,aA,aB,bJ int32
var bK,aC,bL,I,bM,aD,aE,bN,bO,bP,bQ,bR,bS,bT,aF,aG int32
var aH,aI,bU,g,w,bV,bW,aJ,aK,bX,aL,bY,J,aM,bZ,b0 int32
var K,b1,aN,L,aO,aP,b2,b3,aQ,b4,b5,x,N,aR,b6,aS int32
var O,b7,b8,b9,ca,aT,cb,cc,cd,n,o,ce,cf,cg,ch,ci int32
var cj,y,ck,z,aU,P,aV,aW,Q,R,aX,aY,S,aZ,a0,a1 int32
var a2,a3,A,a4,a5,cl,cm,cn,a6,a7,co,a8 int32
T=0
a9=m.G0
ba=m.G4
if a9-ba<65536{goto q
}
bb=m.G0
b=bb-1024
m.G0=b
p= *_i32(a,uint32(l0)+uint32(_consts[76]))
*_i32(a,uint32(l0)+uint32(_consts[76]))=0
U=l0+72
if p!=0{goto r
}
d=T
s:bh= *_i32(a,uint32(l1))
Fn14596(m,l0,bh,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
B= *_i32(a,uint32(l0)+916)
if B== -1{goto t
}
if uint32(B)<=127{goto u
}
V=0
v:if V==0{goto i
}
w:W= *_i32(a,uint32(l0)+916)
if uint32(W)<=127{goto x
}
X=0
y:if X!=0{goto i
}
Y= *_i32(a,uint32(l0)+920)
if Y!=0{goto z
}
q= -1
A: *_i32(a,uint32(l0)+916)=q
if uint32(q)<=127{goto B
}
Z=0
C:if Z!=0{goto w
}
i:bo= *_i32(a,uint32(l0)+916)
h=bo
c=T
D:switch h-32{case 0,12:goto E
case 1,2,3,4,5,6,7,8,9,10,11:goto j
default:}
if h!=9{goto j
}
E:bp= *_i32(a,uint32(l0)+916)
if bp== -1{y=c
goto b
}
aa= *_i32(a,uint32(l0)+920)
if aa==0{goto F
}
ac=Fn14467(m,aa)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l0)+916)=ac
n=ac
o=c
c:if n!= -1{h=n
c=o
goto D
}
y=o
b:if p==0{goto d
}
ck= *_i32(a,uint32(l1))
z= *_i32(a,uint32(U+ck<<2))
if d==z{goto G
}
aU=1
if d==0{A=aU
goto e
}
if z==0{A=aU
goto e
}
P=int32(*_u8(a,uint32(z)))
aV=int32(*_u8(a,uint32(d)))
if P==aV{goto H
}
a0=P
a1=aV
I:if base.I32_extend8_s(a1)<base.I32_extend8_s(a0){goto J
}
a2= -1
K:a3=a2
L: *_i32(a,uint32(l0)+uint32(_consts[76]))=p
a4=base.B2i32(a3!=0)
M:a5= *_i32(a,uint32(l0)+uint32(_consts[77]))
cl= *_i32(a,uint32(a5))
cm= *_i32(a,uint32(cl)+8)
m.T0[cm].(func(*base.Module,int32,int32))(m,a5,d)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
a6=a4
N:if a6==0{goto d
}
a7= *_i32(a,uint32(l0)+uint32(_consts[76]))
if a7==0{goto d
}
m.T0[a7].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
d:a8=base.B2i32(y!=0)
O:m.G0=b+1024
return a8
q:base.Wasm_trap_unreachable()
for{}
r:bc= *_i32(a,uint32(l0)+uint32(_consts[77]))
bd= *_i32(a,uint32(l1))
be= *_i32(a,uint32(U+bd<<2))
bf=Fn14437(m,bc,be)
a=m.M
bg=m.ExcPending
if bg==0{d=bf
goto s
}
a:return 0
t:a8=1
goto O
u:bj= *_i32(a,uint32(B<<2)+uint32(_consts[78]))
V=int32(uint32(bj)>>3)&1
goto v
x:bk= *_i32(a,uint32(W<<2)+uint32(_consts[78]))
X=int32(uint32(bk)>>4)&1
goto y
z:bl=Fn14467(m,Y)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
q=bl
goto A
B:bn= *_i32(a,uint32(q<<2)+uint32(_consts[78]))
Z=int32(uint32(bn)>>3)&1
goto C
P:cj=0
*_u8(a,uint32(b))=uint8(cj)
y=c
goto b
Q:ce=0
*_u8(a,uint32(b))=uint8(ce)
cf= *_i32(a,uint32(l0)+920)
Fn14469(m,e,cf)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *_i32(a,uint32(l0)+920)
Fn14469(m,10,ch)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
y=c
goto b
j:switch h-10{case 0,3:goto R
default:C=h
}
S:if C== -1{goto P
}
i=0
f=C
T:if uint32(f)<=127{goto U
}
ah=0
V:if ah!=0{goto k
}
if f==44{goto k
}
ai=i+b
*_u8(a,uint32(ai))=uint8(f)
aj= -1
bx= *_i32(a,uint32(l0)+916)
if bx==aj{t=aj
goto f
}
ak= *_i32(a,uint32(l0)+920)
if ak==0{goto W
}
k=Fn14467(m,ak)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(l0)+916)=k
if 1020<uint32(i){t=k
goto f
}
if k!= -1{i=i+1
f=k
goto T
}
t=k
f:bz=0
*_u8(a,uint32(ai+1))=uint8(bz)
an=t
X:ao= *_i32(a,uint32(l1))
l= *_i32(a,uint32(l0+ao<<2)+72)
if l==0{goto Y
}
D=0
if b==D{E=D
goto l
}
bA=int32(*_u8(a,uint32(b)))
if bA==0{E=D
goto l
}
ap=1
bB=Fn37997(m,b+ap)
a=m.M
E=bB+ap
l:F=0
if l==F{G=F
goto m
}
bC=int32(*_u8(a,uint32(l)))
if bC==0{G=F
goto m
}
aq=1
bD=Fn37997(m,l+aq)
a=m.M
G=bD+aq
m:bE= *_i32(a,uint32(l0)+uint32(_consts[77]))
j=Fn14439(m,bE,l,E+G+3)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=Fn37997(m,j)
a=m.M
ar=bG+j
as=int32(*(*uint8)(unsafe.Add(a,_consts[79])))
*_u8(a,uint32(ar))=uint8(as)
if as==0{goto Z
}
u=0
aa:at=int32(*_u8(a,uint32(u)+uint32(_consts[80])))
*_u8(a,uint32(u+(ar+1)))=uint8(at)
if at!=0{u=u+1
goto aa
}
Z:bH=Fn37997(m,j)
a=m.M
au=bH+j
av=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(au))=uint8(av)
if av==0{goto ab
}
aw=1
v=0
ac:ax=int32(*_u8(a,uint32(v+(b+aw))))
*_u8(a,uint32(v+(au+aw)))=uint8(ax)
if ax!=0{v=v+1
goto ac
}
ab:bI= *_i32(a,uint32(l1))
ay=bI
az=j
H=j
ad:switch ay-5{case 0,6,16,34,60:goto ae
default:case 49:goto af
case 61:goto ag
}
g:b9= *_i32(a,uint32(l1))
Fn14596(m,l0,b9,az)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if H!=0{goto ah
}
ai:n=an
o=c+1
goto c
F:ab= -1
*_i32(a,uint32(l0)+916)=ab
n=ab
o=c
goto c
R:ad= -1
br= *_i32(a,uint32(l0)+916)
if br==ad{e=ad
goto h
}
ae= *_i32(a,uint32(l0)+920)
if ae==0{s= -1
goto n
}
r=Fn14467(m,ae)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(l0)+916)=r
if h!=13{e=r
goto h
}
if r!=10{e=r
goto h
}
af= *_i32(a,uint32(l0)+920)
if af==0{s= -1
goto n
}
bt=Fn14467(m,af)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
s=bt
n: *_i32(a,uint32(l0)+916)=s
e=s
h:if uint32(e)<=127{goto aj
}
ag=0
ak:if ag==0{goto Q
}
C=e
goto S
aj:bv= *_i32(a,uint32(e<<2)+uint32(_consts[78]))
ag=int32(uint32(bv)>>3)&1
goto ak
k:am=0
*_u8(a,uint32(i+b))=uint8(am)
if i==am{n=f
o=c
goto c
}
an=f
goto X
U:bw= *_i32(a,uint32(f<<2)+uint32(_consts[78]))
ah=int32(uint32(bw)>>3)&1
goto V
W:al= -1
*_i32(a,uint32(l0)+916)=al
t=al
goto f
Y:ay=ao
az=b
H=0
goto ad
ae:Fn14571(m,l0,l1,b)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto g
af:bU=m.G0
g=bU-32
m.G0=g
w= -2328
al:bV= *_i32(a,uint32(w)+uint32(_consts[81]))
bW=Fn37990(m,bV,b)
a=m.M
if bW!=0{goto am
}
aK= *_i32(a,uint32(w)+uint32(_consts[82]))
if 4294967181<uint32(aK-660){goto an
}
ao:bX= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(g)+4)=b
*_i32(a,uint32(g))=bX
aL=0
Fn14607(m,l0,aL,aL,631,g)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ap:m.G0=g+32
goto g
ag:aA= *_i32(a,uint32(l0)+uint32(_consts[83]))
if aA==0{goto aq
}
I= *_i32(a,uint32(l0)+uint32(_consts[84]))
bM= *_i32(a,uint32(l0)+uint32(_consts[85]))
if uint32(bM)<uint32(I){goto o
}
aD=1
*_i32(a,uint32(l0)+uint32(_consts[84]))=I<<(uint(aD)%32)
aE= *_i32(a,uint32(l0)+uint32(_consts[77]))
bN= *_i32(a,uint32(aE))
bO= *_i32(a,uint32(bN)+4)
bP=m.T0[bO].(func(*base.Module,int32,int32,int32)int32)(m,aE,aA,I<<3|aD)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[83]))=bP
o:bR= *_i32(a,uint32(l0)+uint32(_consts[77]))
bS=Fn14437(m,bR,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aF= *_i32(a,uint32(l0)+uint32(_consts[85]))
aG=aF+1
*_i32(a,uint32(l0)+uint32(_consts[85]))=aG
aH= *_i32(a,uint32(l0)+uint32(_consts[83]))
aI=2
*_i32(a,uint32(aH+aF<<(uint(aI)%32)))=bS
*_i32(a,uint32(aH+aG<<(uint(aI)%32)))=0
goto g
aq:aB= *_i32(a,uint32(l0)+uint32(_consts[77]))
bJ= *_i32(a,uint32(aB))
bK= *_i32(a,uint32(bJ))
aC=m.T0[bK].(func(*base.Module,int32,int32)int32)(m,aB,40)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(aC))=0
*_i32(a,uint32(l0)+uint32(_consts[83]))=aC
*_i64(a,uint32(l0)+uint32(_consts[85]))=42949672960
goto o
an:J= *_i32(a,uint32(l0)+uint32(_consts[86]))
if J==0{goto ar
}
aN= *_i32(a,uint32(l0)+uint32(_consts[87]))
L= *_i32(a,uint32(l0)+uint32(_consts[88]))
if uint32(aN)<uint32(L){x=J
N=aN
goto p
}
aO=1
*_i32(a,uint32(l0)+uint32(_consts[88]))=L<<(uint(aO)%32)
aP= *_i32(a,uint32(l0)+uint32(_consts[77]))
b2= *_i32(a,uint32(aP))
b3= *_i32(a,uint32(b2)+4)
aQ=m.T0[b3].(func(*base.Module,int32,int32,int32)int32)(m,aP,J,L<<3|aO)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[86]))=aQ
b5= *_i32(a,uint32(l0)+uint32(_consts[87]))
x=aQ
N=b5
p:aR=2
*_i32(a,uint32(x+N<<(uint(aR)%32)))=aK
b6= *_i32(a,uint32(l0)+uint32(_consts[87]))
aS=b6+1
*_i32(a,uint32(l0)+uint32(_consts[87]))=aS
O=0
*_i32(a,uint32(x+aS<<(uint(aR)%32)))=O
*_i32(a,uint32(g)+16)=b
Fn14607(m,l0,O,O,634,g+16)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto ap
am:aJ=w+8
if aJ!=0{w=aJ
goto al
}
goto ao
ar:aM= *_i32(a,uint32(l0)+uint32(_consts[77]))
bZ= *_i32(a,uint32(aM))
b0= *_i32(a,uint32(bZ))
K=m.T0[b0].(func(*base.Module,int32,int32)int32)(m,aM,40)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(K))=0
*_i32(a,uint32(l0)+uint32(_consts[86]))=K
*_i64(a,uint32(l0)+uint32(_consts[87]))=42949672960
x=K
N=0
goto p
ah:aT= *_i32(a,uint32(l0)+uint32(_consts[77]))
cb= *_i32(a,uint32(aT))
cc= *_i32(a,uint32(cb)+8)
m.T0[cc].(func(*base.Module,int32,int32))(m,aT,H)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto ai
e: *_i32(a,uint32(l0)+uint32(_consts[76]))=p
if d==0{a6=A
goto N
}
a4=A
goto M
G:A=0
goto e
H:aW=1
Q=z+aW
R=d+aW
aX=P
as:if aX==0{goto at
}
aY=int32(*_u8(a,uint32(R)))
S=int32(*_u8(a,uint32(Q)))
aZ=1
if S==aY{Q=Q+aZ
R=R+aZ
aX=S
goto as
}
a0=S
a1=aY
goto I
at:a3=0
goto L
J:a2=1
goto K
}
func Fn14864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,bi,s,d,b,bj,G,bk,ad,H,t,u,bl,v,k,w int32
var ae,af,ag,bm,bn,ah,I,ai,bo,aj,ak,J,al,am,bp,bq int32
var K,L,f,an,ao,ap,aq,ar,as,N,br,bs,x,at,bt,au int32
var av,y,O,P,bu,bv,l,aw,ax,bw,bx,ay,Q,az,by,aA int32
var aB,R,aC,aD,aE,bz,bA,bB,n,bC,aF,e,z,aG,aH,o int32
var A,bD,aI,c,B,aJ,aK,bE,aL,aM,bF,aN,bG,aO,aP,aQ int32
var aR,aS,aT,aU,aV,aW,S,p,aX,aY,aZ,T,C,q,a0,a1 int32
var a2,U,a3,a4,V,a5,g,W,X,Y,a6,bH,bI,a7,a8,D int32
var a9,Z,ba,bb,bc,h,r,bJ,bK,bd,i,aa,bL,bM,be,j int32
var E,bf,ab int32
var bg,F,bh int64
ac=0
bi=m.G0
s=bi-256
m.G0=s
d= *_i32(a,uint32(l0)+4)
b=l1-d
bj= *_i32(a,uint32(l0)+184)
G= *_i32(a,uint32(l0)+16)
bk= *_i32(a,uint32(l0)+24)
ad= *_i32(a,uint32(l0)+196)
bg= *_i64(a,uint32(l0)+80)
H= *_i32(a,uint32(l0)+36)
t= *_i32(a,uint32(l0)+40)
u= *_i32(a,uint32(l0)+92)
bl= *_i32(a,uint32(l0)+220)
if bl==ac{goto h
}
bB= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=b
n=int32(uint32(base.I32_wrap_i64(bg)^bB*-1640531535)>>(uint(24-H)%32))
i:bC= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=bC+n
aF=int32(uint32(n)>>4)&268435440
e=t+aF
z=int32(*_u8(a,uint32(e)))
aG=u+aF<<2
aH=0
o=16843009
A=n&255*o
bD= *_i32(a,uint32(e)+12)
aI=A^bD
c= -2139062144
B=2113665
aJ=24
aK=240
bE= *_i32(a,uint32(e)+8)
aL=bE^A
aM=28
bF= *_i32(a,uint32(e)+4)
aN=bF^A
bG= *_i32(a,uint32(e))
aO=bG^A
aP=(int32(uint32((aI|c-o|aI)&c*B)>>(uint(aJ)%32))&aK|int32(uint32((aL|c-o|aL)&c*B)>>(uint(aM)%32)))<<8|int32(uint32((aN|c-o|aN)&c*B)>>(uint(aJ)%32))&aK|int32(uint32((aO|c-o|aO)&c*B)>>(uint(aM)%32))
if aP==65535{q=aH
goto a
}
aQ=int32(1)<<(uint(bj)%32)
if uint32(aQ)<uint32(b-G){goto j
}
aR=G
k:if bk!=0{goto l
}
aS=aR
m:aT=4
if uint32(aT)<=uint32(ad){goto n
}
aU=ad
o:aV=aP^ -1
aW=15
S=int32(1)<<(uint(aU)%32)
p=aH
F=base.I64_extend_i32_u(int32(int64(int32(uint32(aV&65535)>>(uint(z&aW)%32)))|int64(aV<<(uint((0-z)&aW)%32))))&65535
p:aX=(base.I32_wrap_i64(base.I64_ctz(F))+z)&15
if aX!=0{goto q
}
T=S
C=p
r:bh=(F-1)&F
if bh==0{q=C
goto a
}
if T!=0{S=T
p=C
F=bh
goto p
}
q=C
a:a0=15
a1=(z-1)&a0
if a1!=0{goto s
}
a2=a0
t:U=a2+a1
*_u8(a,uint32(e))=uint8(U)
*_u8(a,uint32(U+e))=uint8(n)
a3= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a3+1
*_i32(a,uint32(aG+U<<2))=a3
if q==0{goto u
}
a4=4
V=3
a5=l2-V
g=V
W=0
v:X= *_i32(a,uint32(s+W<<2))
Y=d+X
a6=3
bH= *_i32(a,uint32(Y+g-a6))
bI= *_i32(a,uint32(l1+g-a6))
if bH!=bI{E=g
goto b
}
if uint32(a5)<=uint32(l1){goto w
}
a7= *_i32(a,uint32(Y))
a8= *_i32(a,uint32(l1))
if a7==a8{goto x
}
j=int32(uint32(base.I32_ctz(a8^a7))>>3)
c:if uint32(j)<=uint32(g){E=g
goto b
}
*_i32(a,uint32(l3))=b+V-X
if l1+j==l2{ab=j
goto d
}
E=j
b:bf=W+1
if bf!=q{g=E
W=bf
goto v
}
ab=E
d:m.G0=s+256
return ab
h:v=l0+44
k= *_i32(a,uint32(l0)+28)
if uint32(b-k)<385{goto y
}
if uint32(k)<=4294967199{goto z
}
K=u
L=t
A:f=b-32
an=8
ao=1
ap=l1+ao
aq=f+d
ar=ap-aq+ao
if uint32(an)<=uint32(ar){goto B
}
as=ar
C:if uint32(aq)<=uint32(ap){goto D
}
N=0
E:if uint32(f+N)<=uint32(f){y=f
O=K
P=L
goto e
}
br= *_i32(a,uint32(l0)+36)
bs= *_i32(a,uint32(l0)+80)
x=f
at=N
F:bt= *_i32(a,uint32(x+d))
*_i32(a,uint32(v+x&7<<2))=int32(uint32(bt*-1640531535^bs)>>(uint(24-br)%32))
au=1
av=at-au
if av!=0{x=x+au
at=av
goto F
}
y=f
O=K
P=L
e:if uint32(y)<uint32(b){goto G
}
H: *_i32(a,uint32(l0)+28)=b
aE=v+b&7<<2
bz= *_i32(a,uint32(aE))
bA= *_i32(a,uint32(b+d)+8)
*_i32(a,uint32(aE))=int32(uint32(base.I32_wrap_i64(bg)^bA*-1640531535)>>(uint(24-H)%32))
n=bz
goto i
y:y=k
O=u
P=t
goto e
z:w=ac
I:ae=k+w
af=v+ae&7<<2
ag= *_i32(a,uint32(af))
bm= *_i32(a,uint32(l0)+80)
bn= *_i32(a,uint32(w+(k+d+8)))
*_i32(a,uint32(af))=int32(uint32(bm^bn*-1640531535)>>(uint(24-H)%32))
ah=int32(uint32(ag)>>4)&268435440
I=t+ah
ai=15
bo=int32(*_u8(a,uint32(I)))
aj=(bo-1)&ai
if aj!=0{goto J
}
ak=ai
K:J=ak+aj
*_u8(a,uint32(I))=uint8(J)
*_u8(a,uint32(I+J))=uint8(ag)
al=2
*_i32(a,uint32(u+ah<<(uint(al)%32)+J<<(uint(al)%32)))=ae
am=w+1
if am!=96{w=am
goto I
}
bp= *_i32(a,uint32(l0)+40)
bq= *_i32(a,uint32(l0)+92)
K=bq
L=bp
goto A
J:ak=0
goto K
B:as=an
goto C
D:N=as
goto E
G:bu= *_i32(a,uint32(l0)+4)
bv= *_i32(a,uint32(l0)+36)
l=y
L:aw=v+l&7<<2
ax= *_i32(a,uint32(aw))
bw= *_i32(a,uint32(l0)+80)
bx= *_i32(a,uint32(l+(bu+8)))
*_i32(a,uint32(aw))=int32(uint32(bw^bx*-1640531535)>>(uint(24-bv)%32))
ay=int32(uint32(ax)>>4)&268435440
Q=P+ay
az=15
by=int32(*_u8(a,uint32(Q)))
aA=(by-1)&az
if aA!=0{goto M
}
aB=az
N:R=aB+aA
*_u8(a,uint32(Q))=uint8(R)
*_u8(a,uint32(R+Q))=uint8(ax)
aC=2
*_i32(a,uint32(O+ay<<(uint(aC)%32)+R<<(uint(aC)%32)))=l
aD=l+1
if uint32(aD)<uint32(b){l=aD
goto L
}
goto H
M:aB=0
goto N
j:aR=b-aQ
goto k
l:aS=G
goto m
n:aU=aT
goto o
q:aY= *_i32(a,uint32(aG+aX<<2))
if uint32(aY)<uint32(aS){q=p
goto a
}
*_i32(a,uint32(s+p<<2))=aY
aZ=1
T=S-aZ
C=p+aZ
goto r
s:a2=0
goto t
u:ab=3
goto d
f:if uint32(l2-1)<=uint32(h){i=h
aa=r
goto g
}
bJ=int32(*_u16(a,uint32(r)))
bK=int32(*_u16(a,uint32(h)))
if bJ!=bK{i=h
aa=r
goto g
}
bd=2
i=h+bd
aa=r+bd
g:if uint32(i)<uint32(l2){goto O
}
be=i
P:j=be-l1
goto c
w:h=l1
r=Y
goto f
x:D=0
Q:a9=D+(X+(d+a4))
Z=D+(l1+a4)
if uint32(a5)<=uint32(Z){h=Z
r=a9
goto f
}
ba=D+4
bb= *_i32(a,uint32(a9))
bc= *_i32(a,uint32(Z))
if bb==bc{D=ba
goto Q
}
j=int32(uint32(base.I32_ctz(bc^bb))>>3)+ba
goto c
O:bL=int32(*_u8(a,uint32(aa)))
bM=int32(*_u8(a,uint32(i)))
be=i+base.B2i32(bL==bM)
goto P
}
func Fn14920(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b0,C,d,b,b1,au,S,av,b2,T,aw,ax,ay,az,U,D int32
var E,b3,F,r,G,aA,aB,aC,aD,b4,b5,aE,V,aF,b6,aG int32
var aH,W,aI,aJ,b7,b8,X,Y,h,aK,aL,aM,aN,aO,aP,Z int32
var b9,ca,aQ,H,cb,aR,aS,I,aa,ab,cc,cd,s,aT,aU,aV int32
var ce,cf,aW,ac,aX,cg,aY,aZ,ad,a0,a1,a2,ch,ci,cj,t int32
var a3,a4,J,ck,a5,a6,K,ae,af,a7,cl,a8,L,a9,ba,cm int32
var bb,bc,bd,be,ag,u,bf,bg,bh,ah,N,v,bi,bj,bk,ai int32
var bl,bm,aj,c,bn,ak,e,w,al,bo,cn,co,bp,bq,O,br int32
var am,bs,bt,bu,an,cp,cq,x,bv,P,bw,bx,by,i,bz,bA int32
var bB,bC,bD,y,j,cr,cs,bE,ao,k,ct,cu,bF,f,Q,bG int32
var bH,bI,bJ,bK,l,bL,bM,bN,bO,bP,z,n,cv,cw,bQ,ap int32
var o,cx,cy,bR,aq,bS,p,A,cz,cA,bT,q,ar,cB,cC,bU int32
var g,B,bV,as,bW int32
var bX,bY,at,R,bZ int64
b0=m.G0
C=b0-256
m.G0=C
d= *_i32(a,uint32(l0)+4)
b=l1-d
b1= *_i32(a,uint32(l0)+184)
au=int32(1)<<(uint(b1)%32)
S= *_i32(a,uint32(l0)+16)
if uint32(au)<uint32(b-S){goto m
}
av=S
n:b2= *_i32(a,uint32(l0)+24)
T= *_i32(a,uint32(l0)+12)
aw= *_i32(a,uint32(l0)+8)
ax=6
ay= *_i32(a,uint32(l0)+196)
if uint32(ax)<=uint32(ay){goto o
}
az=ay
p:bX= *_i64(a,uint32(l0)+80)
U= *_i32(a,uint32(l0)+36)
D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l0)+92)
b3= *_i32(a,uint32(l0)+220)
if b3==0{goto q
}
cj= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=b
t=int32(uint32(base.I32_wrap_i64(bX)^cj*-1640531535)>>(uint(24-U)%32))
r:if b2!=0{goto s
}
a3=av
t:a4=T+aw
J=d+T
ck= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=ck+t
a5=t&255*16843009
a6=int32(uint32(t)>>2)&1073741760
K=D+a6
ae=int32(*_u8(a,uint32(K)))
af=72
bY=0
u:a7=af+K
cl= *_i32(a,uint32(a7-12))
a8=cl^a5
L= -2139062144
a9=16843009
ba=2113665
cm= *_i32(a,uint32(a7-16))
bb=cm^a5
at=base.I64_extend_i32_u(int32(uint32((a8|L-a9|a8)&L*ba)>>24)&240)|bY<<8|base.I64_extend_i32_u(int32(uint32((bb|L-a9|bb)&L*ba)>>28))
bc=af-8
if 11<bc{af=bc
bY=at
goto u
}
bd=E+a6<<2
be=0
if at== -1{v=be
goto a
}
ag=int32(1)<<(uint(az)%32)
u=be
R=base.I64_rotr(at^-1,base.I64_extend_i32_u(ae))
v:bf=(base.I32_wrap_i64(base.I64_ctz(R))+ae)&63
if bf!=0{goto w
}
ah=ag
N=u
x:bZ=(R-1)&R
if bZ==0{v=N
goto a
}
if ah!=0{ag=ah
u=N
R=bZ
goto v
}
v=N
a:bi=63
bj=(ae-1)&bi
if bj!=0{goto y
}
bk=bi
z:ai=bk+bj
*_u8(a,uint32(K))=uint8(ai)
*_u8(a,uint32(ai+K))=uint8(t)
bl= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bl+1
*_i32(a,uint32(bd+ai<<2))=bl
if v==0{goto A
}
bm=4
aj=3
c=l1+bm
bn=l2-aj
ak=0
e=aj
B:w= *_i32(a,uint32(C+ak<<2))
if uint32(T)<=uint32(w){goto C
}
an=w+aw
cp= *_i32(a,uint32(an))
cq= *_i32(a,uint32(l1))
if cp!=cq{B=e
goto b
}
x=an+4
bv=c+(a4-x)
if uint32(bv)<uint32(l2){goto D
}
P=l2
E:bw=P-3
if uint32(c)<uint32(bw){goto F
}
y=x
j=c
G:if uint32(P-1)<=uint32(j){ao=y
k=j
goto e
}
cr=int32(*_u16(a,uint32(y)))
cs=int32(*_u16(a,uint32(j)))
if cr!=cs{ao=y
k=j
goto e
}
bE=2
ao=y+bE
k=j+bE
e:if uint32(k)<uint32(P){goto H
}
bF=k
I:f=bF-c
f:if a4==f+x{goto J
}
bS=f
K:g=bS+4
c:if uint32(g)<=uint32(e){B=e
goto b
}
*_i32(a,uint32(l3))=b+aj-w
if l1+g==l2{as=g
goto g
}
B=g
b:bV=ak+1
if bV!=v{ak=bV
e=B
goto B
}
as=B
g:m.G0=C+256
return as
m:av=b-au
goto n
o:az=ax
goto p
q:F=l0+44
r= *_i32(a,uint32(l0)+28)
if uint32(b-r)<385{goto L
}
if uint32(r)<=4294967199{goto M
}
X=D
Y=E
N:h=b-32
aK=8
aL=1
aM=l1+aL
aN=h+d
aO=aM-aN+aL
if uint32(aK)<=uint32(aO){goto O
}
aP=aO
P:if uint32(aN)<=uint32(aM){goto Q
}
Z=0
R:if uint32(h+Z)<=uint32(h){I=h
aa=X
ab=Y
goto h
}
b9= *_i32(a,uint32(l0)+36)
ca= *_i32(a,uint32(l0)+80)
aQ=Z
H=h
S:cb= *_i32(a,uint32(H+d))
*_i32(a,uint32(F+H&7<<2))=int32(uint32(cb*-1640531535^ca)>>(uint(24-b9)%32))
aR=1
aS=aQ-aR
if aS!=0{aQ=aS
H=H+aR
goto S
}
I=h
aa=X
ab=Y
h:if uint32(I)<uint32(b){goto T
}
U: *_i32(a,uint32(l0)+28)=b
a2=F+b&7<<2
ch= *_i32(a,uint32(a2))
ci= *_i32(a,uint32(b+d)+8)
*_i32(a,uint32(a2))=int32(uint32(base.I32_wrap_i64(bX)^ci*-1640531535)>>(uint(24-U)%32))
t=ch
goto r
L:I=r
aa=D
ab=E
goto h
M:G=0
V:aA=r+G
aB=2
aC=F+aA&7<<(uint(aB)%32)
aD= *_i32(a,uint32(aC))
b4= *_i32(a,uint32(l0)+80)
b5= *_i32(a,uint32(G+(r+d+8)))
*_i32(a,uint32(aC))=int32(uint32(b4^b5*-1640531535)>>(uint(24-U)%32))
aE=int32(uint32(aD)>>(uint(aB)%32))&1073741760
V=D+aE
aF=63
b6=int32(*_u8(a,uint32(V)))
aG=(b6-1)&aF
if aG!=0{goto W
}
aH=aF
X:W=aH+aG
*_u8(a,uint32(V))=uint8(W)
*_u8(a,uint32(V+W))=uint8(aD)
aI=2
*_i32(a,uint32(E+aE<<(uint(aI)%32)+W<<(uint(aI)%32)))=aA
aJ=G+1
if aJ!=96{G=aJ
goto V
}
b7= *_i32(a,uint32(l0)+92)
b8= *_i32(a,uint32(l0)+40)
X=b8
Y=b7
goto N
W:aH=0
goto X
O:aP=aK
goto P
Q:Z=aP
goto R
T:cc= *_i32(a,uint32(l0)+4)
cd= *_i32(a,uint32(l0)+36)
s=I
Y:aT=2
aU=F+s&7<<(uint(aT)%32)
aV= *_i32(a,uint32(aU))
ce= *_i32(a,uint32(l0)+80)
cf= *_i32(a,uint32(s+(cc+8)))
*_i32(a,uint32(aU))=int32(uint32(ce^cf*-1640531535)>>(uint(24-cd)%32))
aW=int32(uint32(aV)>>(uint(aT)%32))&1073741760
ac=aa+aW
aX=63
cg=int32(*_u8(a,uint32(ac)))
aY=(cg-1)&aX
if aY!=0{goto Z
}
aZ=aX
aa:ad=aZ+aY
*_u8(a,uint32(ac))=uint8(ad)
*_u8(a,uint32(ac+ad))=uint8(aV)
a0=2
*_i32(a,uint32(ab+aW<<(uint(a0)%32)+ad<<(uint(a0)%32)))=s
a1=s+1
if uint32(a1)<uint32(b){s=a1
goto Y
}
goto U
Z:aZ=0
goto aa
s:a3=S
goto t
w:bg= *_i32(a,uint32(bd+bf<<2))
if uint32(bg)<uint32(a3){v=u
goto a
}
*_i32(a,uint32(C+u<<2))=bg
bh=1
ah=ag-bh
N=u+bh
goto x
y:bk=0
goto z
A:as=3
goto g
i:if uint32(l2-1)<=uint32(p){q=p
ar=A
goto j
}
cz=int32(*_u16(a,uint32(A)))
cA=int32(*_u16(a,uint32(p)))
if cz!=cA{q=p
ar=A
goto j
}
bT=2
q=p+bT
ar=A+bT
j:if uint32(q)<uint32(l2){goto ab
}
bU=q
ac:g=bU-l1
goto c
ad:g=int32(uint32(base.I32_ctz(bp^bq))>>3)
goto c
C:al=w+d
bo=3
cn= *_i32(a,uint32(al+e-bo))
co= *_i32(a,uint32(l1+e-bo))
if cn!=co{B=e
goto b
}
if uint32(bn)<=uint32(l1){goto ae
}
bp= *_i32(a,uint32(al))
bq= *_i32(a,uint32(l1))
if bp!=bq{goto ad
}
O=0
af:br=O+(w+(d+bm))
am=c+O
if uint32(bn)<=uint32(am){p=am
A=br
goto i
}
bs=O+4
bt= *_i32(a,uint32(br))
bu= *_i32(a,uint32(am))
if bt==bu{O=bs
goto af
}
g=int32(uint32(base.I32_ctz(bu^bt))>>3)+bs
goto c
ae:p=l1
A=al
goto i
ag:f=int32(uint32(base.I32_ctz(bx^by))>>3)
goto f
D:P=bv
goto E
F:bx= *_i32(a,uint32(x))
by= *_i32(a,uint32(c))
if bx!=by{goto ag
}
bW=8
i=0
ah:bz=i+(l1+bW)
if uint32(bw)<=uint32(bz){goto ai
}
bA=i+4
bB= *_i32(a,uint32(i+(an+bW)))
bC= *_i32(a,uint32(bz))
if bB==bC{i=bA
goto ah
}
f=int32(uint32(base.I32_ctz(bC^bB))>>3)+bA
goto f
ai:bD=4
y=x+i+bD
j=c+i+bD
goto G
H:ct=int32(*_u8(a,uint32(ao)))
cu=int32(*_u8(a,uint32(k)))
bF=k+base.B2i32(ct==cu)
goto I
J:Q=c+f
bG=l2-3
if uint32(bG)<=uint32(Q){goto aj
}
bH= *_i32(a,uint32(J))
bI= *_i32(a,uint32(Q))
if bH!=bI{goto ak
}
bJ=4
bK=c+f
l=0
al:bL=bK+bJ+l
if uint32(bG)<=uint32(bL){goto am
}
bM=l+4
bN= *_i32(a,uint32(l+(J+bJ)))
bO= *_i32(a,uint32(bL))
if bN==bO{l=bM
goto al
}
aq=int32(uint32(base.I32_ctz(bN^bO))>>3)+bM
k:bS=aq+f
goto K
ak:aq=int32(uint32(base.I32_ctz(bH^bI))>>3)
goto k
d:if uint32(o)<uint32(l2){goto an
}
bR=o
ao:aq=bR-Q
goto k
l:if uint32(l2-1)<=uint32(n){ap=z
o=n
goto d
}
cv=int32(*_u16(a,uint32(z)))
cw=int32(*_u16(a,uint32(n)))
if cv!=cw{ap=z
o=n
goto d
}
bQ=2
ap=z+bQ
o=n+bQ
goto d
aj:z=J
n=Q
goto l
am:bP=4
z=J+l+bP
n=bK+l+bP
goto l
an:cx=int32(*_u8(a,uint32(ap)))
cy=int32(*_u8(a,uint32(o)))
bR=o+base.B2i32(cx==cy)
goto ao
ab:cB=int32(*_u8(a,uint32(ar)))
cC=int32(*_u8(a,uint32(q)))
bU=q+base.B2i32(cB==cC)
goto ac
}
func Fn15449(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,bu,b,s,bv,bw,t,i,B,ad,ae,bx,by,af,bz,bA int32
var ag,e,ah,bB,ai,bC,bD,bE,aj,bF,bG,ak,bH,bI,al,u int32
var j,C,am,an,bJ,bK,c,D,ao,ap,aq,v,E,bL,F,ar int32
var as,at,au,av,aw,n,G,bM,H,ax,ay,az,k,bN,aA,aB int32
var w,I,bO,J,aC,aD,aE,aF,aG,aH,o,K,bP,L,aI,aJ int32
var aK,aL,bQ,bR,aM,aN,bS,bT,bU,bV,bW,N,aO,bX,bY,f int32
var aP,bZ,b0,aQ,b1,aR,O,b2,b3,b4,b5,aS,b6,p,b7,aT int32
var b8,aU,b9,aV,ca,aW,cb,aX,x,l,P,aY,aZ,cc,cd,d int32
var Q,a0,a1,a2,y,R,ce,S,a3,a4,a5,a6,a7,a8,q,T int32
var cf,U,a9,ba,bb,z,cg,bc,bd,A,V,ch,W,be,bf,bg int32
var bh,bi,bj,r,X,ci,Y,bk,bl,bm,bn,cj,ck,bo,cl,cm int32
var cn,co,cp,Z,bp,cq,cr,aa,bq,cs,ct,br,cu,bs,ab,cv int32
var cw,cx,cy,bt,cz,g,cA,h int32
ac=0
bu=m.G0
b=bu-16
m.G0=b
s= -1
if l1==ac{h=s
goto d
}
Fn15452(m,l0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=int32(*_u8(a,uint32(l1)))
if 25<uint32((bw&223-65)&255){goto h
}
t=ac
R:i=l1+t
B=int32(*_u8(a,uint32(i+1)))
if uint32((B-48)&255)<10{goto D
}
if uint32((B&223-65)&255)<26{goto D
}
ad=B-43
if 3<uint32(ad){goto E
}
if ad==1{goto E
}
D:t=t+1
goto R
d:m.G0=b+16
return h
a:return 0
h:Fn15452(m,l0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
*_i32(a,uint32(b)+8)=l1
aT=int32(*_u8(a,uint32(l1)))
if aT==47{goto S
}
aX=0
if l0==aX{goto T
}
x=1
l=int32(*_u8(a,uint32(l1)))
if uint32((l-48)&255)<10{d=x
goto b
}
if uint32((l&223-65)&255)<26{d=x
goto b
}
if uint32(l-45)<2{d=x
goto b
}
if l==95{d=x
goto b
}
if l==126{d=x
goto b
}
P=base.I32_extend8_s(l)
aY= *_i32(a,uint32(l0)+36)
if aY&1!=0{goto U
}
if aY&4==0{goto V
}
if P<33{d=1
goto b
}
if P==33{d=0
goto b
}
cd=int32(*_u8(a,uint32(l)+uint32(_consts[89])))
d=cd
b:if d&255!=0{goto i
}
Q=aT-33
if 31<uint32(Q){goto B
}
if int32(1)<<(uint(Q)%32)&-1778380823!=0{goto i
}
if Q!=4{goto B
}
a0=int32(*_u8(a,uint32(l1)+1))
if uint32((a0-48)&255)<10{goto F
}
switch a0&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto F
default:}
B:if l0==0{goto j
}
bp= *_i32(a,uint32(l0)+24)
if bp!=0{goto W
}
X: *_i32(a,uint32(l0)+24)=0
j:aa= *_i32(a,uint32(b)+8)
bq=int32(*_u8(a,uint32(aa)))
if bq==63{goto Y
}
bs=aa
ab=bq
Z:if ab&255==35{goto aa
}
bt=ab
ab:if bt&255==0{goto ac
}
Fn15452(m,l0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
ad:g=1
e:Fn15452(m,l0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
h=g
goto d
ae:if l0!=0{goto af
}
ag=B
ag:if ag&255!=58{goto h
}
e=i+2
*_i32(a,uint32(b)+8)=e
ah=int32(*_u8(a,uint32(e)))
if ah==47{goto ah
}
al=0
if l0==al{goto ai
}
u=1
j=int32(*_u8(a,uint32(e)))
if uint32((j-48)&255)<10{c=u
goto c
}
if uint32((j&223-65)&255)<26{c=u
goto c
}
if uint32(j-45)<2{c=u
goto c
}
if j==95{c=u
goto c
}
if j==126{c=u
goto c
}
C=base.I32_extend8_s(j)
am= *_i32(a,uint32(l0)+36)
if am&1!=0{goto aj
}
if am&4==0{goto ak
}
if C<33{c=1
goto c
}
if C==33{c=0
goto c
}
bK=int32(*_u8(a,uint32(j)+uint32(_consts[89])))
c=bK
c:if c&255!=0{goto k
}
D=ah-33
if 31<uint32(D){goto C
}
if int32(1)<<(uint(D)%32)&-1778380823!=0{goto k
}
if D!=4{goto C
}
ao=int32(*_u8(a,uint32(i+3)))
if uint32((ao-48)&255)<10{goto G
}
switch ao&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto G
default:}
C:if l0!=0{goto al
}
am:f=e
g:aP=int32(*_u8(a,uint32(f)))
if aP==63{goto an
}
aR=f
O=aP
ao:if O&255==35{goto ap
}
aS=O
aq:if aS&255!=0{goto ar
}
h=0
goto d
E:goto ae
af:ae= *_i32(a,uint32(l0))
if ae!=0{goto as
}
at:af=Fn15577(m,l1,t+1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(l0))=af
if af==0{h=s
goto d
}
bA=int32(*_u8(a,uint32(i+1)))
ag=bA
goto ag
as:bx= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[bx].(func(*base.Module,int32))(m,ae)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto at
f:if p<0{h=s
goto d
}
goto h
ah:bB=int32(*_u8(a,uint32(i+3)))
if bB==47{goto au
}
ak=Fn15455(m,l0,b+8)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if ak!=0{p=ak
goto f
}
bI= *_i32(a,uint32(b)+8)
f=bI
goto g
au: *_i32(a,uint32(b)+8)=i+4
ai=Fn15453(m,l0,b+8)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if ai!=0{p=ai
goto f
}
bD= *_i32(a,uint32(l0)+12)
if bD!=0{goto H
}
bE= *_i32(a,uint32(l0)+20)
if bE!=0{goto H
}
*_i32(a,uint32(l0)+20)= -1
H:aj=Fn15454(m,l0,b+8)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if aj!=0{p=aj
goto f
}
bG= *_i32(a,uint32(b)+8)
f=bG
goto g
k: *_i32(a,uint32(b)+12)=e
aq=b+12
v= *_i32(a,uint32(aq))
E=int32(*_u8(a,uint32(v)))
bL=Fn15456(m,l0,v)
a=m.M
if bL!=0{goto l
}
F=E-33
if 31<uint32(F){goto m
}
if int32(1)<<(uint(F)%32)&-1778380823!=0{goto l
}
if F!=4{goto m
}
ar=int32(*_u8(a,uint32(v)+1))
if uint32((ar-48)&255)<10{goto I
}
switch ar&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto I
default:}
m:az=1
av:if az!=0{goto aw
}
ax:k= *_i32(a,uint32(b)+12)
bN=int32(*_u8(a,uint32(k)))
if bN==47{goto ay
}
if l0==0{f=k
goto g
}
aL= *_i32(a,uint32(l0)+24)
if aL!=0{goto az
}
aA:if k!=e{goto aB
}
*_i32(a,uint32(l0)+24)=0
f=k
goto g
ai:c=al
goto c
aj:an=(C-91)&255
if 35<=uint32(an){c=0
goto c
}
bJ=int32(*_u8(a,uint32(an)+uint32(_consts[91])))
c=bJ
goto c
ak:c=0
goto c
G:ap=int32(*_u8(a,uint32(i+4)))
if uint32((ap-48)&255)<10{goto k
}
switch ap&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto k
default:goto C
}
l:at=0
if E==at{goto m
}
au=v
av=E
aC:if av==37{goto aD
}
aw=1
aE:n=au+aw
G=int32(*_u8(a,uint32(n)))
bM=Fn15456(m,l0,n)
a=m.M
if bM!=0{goto n
}
H=G-33
if 31<uint32(H){goto o
}
if int32(1)<<(uint(H)%32)&-1778380823!=0{goto n
}
if H!=4{goto o
}
ax=int32(*_u8(a,uint32(n)+1))
if uint32((ax-48)&255)<10{goto J
}
switch ax&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto J
default:}
o: *_i32(a,uint32(aq))=n
az=0
goto av
I:as=int32(*_u8(a,uint32(v)+2))
if uint32((as-48)&255)<10{goto l
}
switch as&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto l
default:goto m
}
aD:aw=3
goto aE
n:if at!=G{au=n
av=G
goto aC
}
goto o
J:ay=int32(*_u8(a,uint32(n)+2))
if uint32((ay-48)&255)<10{goto n
}
switch ay&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto n
default:goto o
}
aw:p=1
goto f
ay:aA=1
*_i32(a,uint32(b)+12)=k+aA
aB=b+12
w= *_i32(a,uint32(aB))
I=int32(*_u8(a,uint32(w)))
bO=Fn15456(m,l0,w)
a=m.M
if bO!=0{goto p
}
J=I-33
if 31<uint32(J){goto q
}
if int32(1)<<(uint(J)%32)&-1778380823!=0{goto p
}
if J!=4{goto q
}
aC=int32(*_u8(a,uint32(w)+1))
if uint32((aC-48)&255)<10{goto K
}
switch aC&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto K
default:}
q:aK=0
aF:if aK==0{goto ax
}
p=aA
goto f
p:aE=0
if I==aE{goto q
}
aF=w
aG=I
aG:if aG==37{goto aH
}
aH=1
aI:o=aF+aH
K=int32(*_u8(a,uint32(o)))
bP=Fn15456(m,l0,o)
a=m.M
if bP!=0{goto r
}
L=K-33
if 31<uint32(L){goto s
}
if int32(1)<<(uint(L)%32)&-1778380823!=0{goto r
}
if L!=4{goto s
}
aI=int32(*_u8(a,uint32(o)+1))
if uint32((aI-48)&255)<10{goto L
}
switch aI&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto L
default:}
s: *_i32(a,uint32(aB))=o
aK=0
goto aF
K:aD=int32(*_u8(a,uint32(w)+2))
if uint32((aD-48)&255)<10{goto p
}
switch aD&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto p
default:goto q
}
aH:aH=3
goto aI
r:if aE!=K{aF=o
aG=K
goto aG
}
goto s
L:aJ=int32(*_u8(a,uint32(o)+2))
if uint32((aJ-48)&255)<10{goto r
}
switch aJ&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto r
default:goto s
}
az:bQ= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[bQ].(func(*base.Module,int32))(m,aL)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto aA
aB:aM=2
aN=k-l1-t-aM
bS=int32(*_u8(a,uint32(l0)+36))
if bS&aM!=0{goto aJ
}
bV=Fn15458(m,e,aN)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
N=bV
aK: *_i32(a,uint32(l0)+24)=N
if N!=0{f=k
goto g
}
p= -1
goto f
aJ:bT=Fn15577(m,e,aN)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
N=bT
goto aK
al:aO= *_i32(a,uint32(l0)+24)
if aO!=0{goto aL
}
aM: *_i32(a,uint32(l0)+24)=0
goto am
aL:bX= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[bX].(func(*base.Module,int32))(m,aO)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
goto aM
an: *_i32(a,uint32(b)+4)=f+1
bZ=Fn15459(m,l0,b+4)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{h=s
goto d
}
aQ= *_i32(a,uint32(b)+4)
b1=int32(*_u8(a,uint32(aQ)))
aR=aQ
O=b1
goto ao
ap: *_i32(a,uint32(b)+4)=aR+1
b2=Fn15460(m,l0,b+4)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2!=0{h=s
goto d
}
b4= *_i32(a,uint32(b)+4)
b5=int32(*_u8(a,uint32(b4)))
aS=b5
goto aq
ar:Fn15452(m,l0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto h
S:b8=int32(*_u8(a,uint32(l1)+1))
if b8==47{goto aN
}
aW=Fn15455(m,l0,b+8)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if aW==0{goto j
}
g=aW
goto e
aN: *_i32(a,uint32(b)+8)=l1+2
aU=Fn15453(m,l0,b+8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if aU!=0{g=aU
goto e
}
aV=Fn15454(m,l0,b+8)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aV==0{goto j
}
g=aV
goto e
i: *_i32(a,uint32(b)+12)=l1
a2=b+12
y= *_i32(a,uint32(a2))
R=int32(*_u8(a,uint32(y)))
ce=Fn15456(m,l0,y)
a=m.M
if ce!=0{goto t
}
S=R-33
if 31<uint32(S){goto u
}
if int32(1)<<(uint(S)%32)&-1778380823!=0{goto t
}
if S!=4{goto u
}
a3=int32(*_u8(a,uint32(y)+1))
if uint32((a3-48)&255)<10{goto M
}
switch a3&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto M
default:}
u:bb=1
aO:if bb!=0{goto ad
}
aP:z= *_i32(a,uint32(b)+12)
cg=int32(*_u8(a,uint32(z)))
if cg==47{goto aQ
}
if l0==0{goto N
}
bn= *_i32(a,uint32(l0)+24)
if bn!=0{goto aR
}
aS:if l1!=z{goto aT
}
*_i32(a,uint32(l0)+24)=0
N: *_i32(a,uint32(b)+8)=z
goto j
T:d=aX
goto b
U:aZ=(P-91)&255
if 35<=uint32(aZ){d=0
goto b
}
cc=int32(*_u8(a,uint32(aZ)+uint32(_consts[91])))
d=cc
goto b
V:d=0
goto b
F:a1=int32(*_u8(a,uint32(l1)+2))
if uint32((a1-48)&255)<10{goto i
}
switch a1&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto i
default:goto B
}
t:a5=58
if R==a5{goto u
}
a6=y
a7=R
aU:if a7==37{goto aV
}
a8=1
aW:q=a6+a8
T=int32(*_u8(a,uint32(q)))
cf=Fn15456(m,l0,q)
a=m.M
if cf!=0{goto v
}
U=T-33
if 31<uint32(U){goto w
}
if int32(1)<<(uint(U)%32)&-1778380823!=0{goto v
}
if U!=4{goto w
}
a9=int32(*_u8(a,uint32(q)+1))
if uint32((a9-48)&255)<10{goto O
}
switch a9&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto O
default:}
w: *_i32(a,uint32(a2))=q
bb=0
goto aO
M:a4=int32(*_u8(a,uint32(y)+2))
if uint32((a4-48)&255)<10{goto t
}
switch a4&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto t
default:goto u
}
aV:a8=3
goto aW
v:if a5!=T{a6=q
a7=T
goto aU
}
goto w
O:ba=int32(*_u8(a,uint32(q)+2))
if uint32((ba-48)&255)<10{goto v
}
switch ba&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto v
default:goto w
}
aQ:bc=1
*_i32(a,uint32(b)+12)=z+bc
bd=b+12
A= *_i32(a,uint32(bd))
V=int32(*_u8(a,uint32(A)))
ch=Fn15456(m,l0,A)
a=m.M
if ch!=0{goto x
}
W=V-33
if 31<uint32(W){goto y
}
if int32(1)<<(uint(W)%32)&-1778380823!=0{goto x
}
if W!=4{goto y
}
be=int32(*_u8(a,uint32(A)+1))
if uint32((be-48)&255)<10{goto P
}
switch be&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto P
default:}
y:bm=0
aX:if bm==0{goto aP
}
g=bc
goto e
x:bg=0
if V==bg{goto y
}
bh=A
bi=V
aY:if bi==37{goto aZ
}
bj=1
a0:r=bh+bj
X=int32(*_u8(a,uint32(r)))
ci=Fn15456(m,l0,r)
a=m.M
if ci!=0{goto z
}
Y=X-33
if 31<uint32(Y){goto A
}
if int32(1)<<(uint(Y)%32)&-1778380823!=0{goto z
}
if Y!=4{goto A
}
bk=int32(*_u8(a,uint32(r)+1))
if uint32((bk-48)&255)<10{goto Q
}
switch bk&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto Q
default:}
A: *_i32(a,uint32(bd))=r
bm=0
goto aX
P:bf=int32(*_u8(a,uint32(A)+2))
if uint32((bf-48)&255)<10{goto x
}
switch bf&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto x
default:goto y
}
aZ:bj=3
goto a0
z:if bg!=X{bh=r
bi=X
goto aY
}
goto A
Q:bl=int32(*_u8(a,uint32(r)+2))
if uint32((bl-48)&255)<10{goto z
}
switch bl&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto z
default:goto A
}
aR:cj= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[cj].(func(*base.Module,int32))(m,bn)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
goto aS
aT:bo=z-l1
cl=int32(*_u8(a,uint32(l0)+36))
if cl&2!=0{goto a1
}
co=Fn15458(m,l1,bo)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Z=co
a2: *_i32(a,uint32(l0)+24)=Z
if Z!=0{goto N
}
g= -1
goto e
a1:cm=Fn15577(m,l1,bo)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Z=cm
goto a2
W:cq= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[cq].(func(*base.Module,int32))(m,bp)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
goto X
Y: *_i32(a,uint32(b)+8)=aa+1
cs=Fn15459(m,l0,b+8)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{br= *_i32(a,uint32(b)+8)
cu=int32(*_u8(a,uint32(br)))
bs=br
ab=cu
goto Z
}
g= -1
goto e
aa: *_i32(a,uint32(b)+8)=bs+1
cv=Fn15460(m,l0,b+8)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
if cv==0{cx= *_i32(a,uint32(b)+8)
cy=int32(*_u8(a,uint32(cx)))
bt=cy
goto ab
}
g= -1
goto e
ac:h=0
goto d
}
func Fn15786(m*base.Module,l0 int32){a:=m.M
var e,F,j,b,G,H,I,J,K,L,N,O,u,P,v,w int32
var x,h,Q,R,n,S,o,r,k,s,y,z,A,T,l,U int32
var B,C,D,i,V,W,p,X,d,c,t,Y,f,Z,q,aa int32
var ab,ac,ad,ae,E,af,ag,ah,ai int32
var g int64
e=0
F=m.G0
j=F-32
m.G0=j
b= *_i32(a,uint32(l0)+4)
G=int32(*_u8(a,uint32(b)))
switch G-67{case 0:goto g
default:case 6:goto h
case 9:goto i
case 10:goto j
case 11:goto k
case 13:goto l
case 16:goto m
case 23:goto n
}
B=1450
*_i32(a,uint32(l0)+12)=B
C= *_i32(a,uint32(l0))
D=8393082
*_i32(a,uint32(j))=D
i=0
V=Fn15158(m,i,i,i,i,i,14,B,3,i,D,C,i,b-C,9740734,j)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if 0<=V{goto c
}
*_i32(a,uint32(l0)+12)=2
p=0
Fn15147(m,p,p,p,14,p)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
c:m.G0=j+32
return
a:t= *_i32(a,uint32(l0)+32)
if t==0{goto o
}
ad= *_i32(a,uint32(t)+4)
if ad!=3{goto c
}
ae= *_i32(a,uint32(l0)+16)
E=0
af=Fn15785(m,l0,t,ae,d,E,E,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if af!=0{goto c
}
ah= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[ah].(func(*base.Module,int32))(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto c
p: *_i32(a,uint32(l0)+4)=b+2
d=101
c=e
goto a
h:u=b+1
*_i32(a,uint32(l0)+4)=u
P=int32(*_u8(a,uint32(b)+1))
if P!=115{goto q
}
o=b+2
*_i32(a,uint32(l0)+4)=o
r=int32(*_u8(a,uint32(b)+2))
if uint32((r&223-65)&255)<26{goto d
}
if r==45{goto d
}
if 9<uint32((r-48)&255){y=o
goto e
}
d:k=b+3
r: *_i32(a,uint32(l0)+4)=k
s=int32(*_u8(a,uint32(k)))
if uint32((s&223-65)&255)<26{goto f
}
if s==45{goto f
}
if 9<uint32((s-48)&255){y=k
goto e
}
f:k=k+1
goto r
g: *_i32(a,uint32(l0)+4)=b+1
O=int32(*_u8(a,uint32(b)+1))
switch O-99{case 0:goto s
default:d=131
c=e
goto a
case 3:goto t
case 11:goto u
case 12:goto v
}
m: *_i32(a,uint32(l0)+4)=b+1
N=int32(*_u8(a,uint32(b)+1))
switch N-99{case 0:goto w
default:d=126
c=e
goto a
case 8:goto x
case 10:goto y
case 12:goto z
}
n: *_i32(a,uint32(l0)+4)=b+1
L=int32(*_u8(a,uint32(b)+1))
switch L-108{case 0:goto A
default:d=122
c=e
goto a
case 4:goto B
case 7:goto C
}
l: *_i32(a,uint32(l0)+4)=b+1
K=int32(*_u8(a,uint32(b)+1))
switch K-99{case 0:goto D
case 1:goto E
case 2:goto F
case 3:goto G
default:d=114
c=e
goto a
case 6:goto H
case 12:goto I
case 16:goto J
}
k: *_i32(a,uint32(l0)+4)=b+1
J=int32(*_u8(a,uint32(b)+1))
switch J-100{case 0:goto K
default:d=110
c=e
goto a
case 8:goto L
case 11:goto M
}
j: *_i32(a,uint32(l0)+4)=b+1
I=int32(*_u8(a,uint32(b)+1))
switch I-99{case 0:goto N
default:d=106
c=e
goto a
case 2:goto O
case 11:goto P
}
i: *_i32(a,uint32(l0)+4)=b+1
H=int32(*_u8(a,uint32(b)+1))
switch H-108{case 0:goto Q
case 1:goto R
default:d=100
c=e
goto a
case 3:case 8:goto S
case 9:goto p
}
*_i32(a,uint32(l0)+4)=b+2
d=105
c=e
goto a
R: *_i32(a,uint32(l0)+4)=b+2
d=104
c=e
goto a
S: *_i32(a,uint32(l0)+4)=b+2
d=103
c=e
goto a
Q: *_i32(a,uint32(l0)+4)=b+2
d=102
c=e
goto a
O: *_i32(a,uint32(l0)+4)=b+2
d=109
c=e
goto a
N: *_i32(a,uint32(l0)+4)=b+2
d=108
c=e
goto a
P: *_i32(a,uint32(l0)+4)=b+2
d=107
c=e
goto a
M: *_i32(a,uint32(l0)+4)=b+2
d=113
c=e
goto a
L: *_i32(a,uint32(l0)+4)=b+2
d=112
c=e
goto a
K: *_i32(a,uint32(l0)+4)=b+2
d=111
c=e
goto a
I: *_i32(a,uint32(l0)+4)=b+2
d=121
c=e
goto a
G: *_i32(a,uint32(l0)+4)=b+2
d=120
c=e
goto a
H: *_i32(a,uint32(l0)+4)=b+2
d=119
c=e
goto a
F: *_i32(a,uint32(l0)+4)=b+2
d=118
c=e
goto a
J: *_i32(a,uint32(l0)+4)=b+2
d=117
c=e
goto a
E: *_i32(a,uint32(l0)+4)=b+2
d=116
c=e
goto a
D: *_i32(a,uint32(l0)+4)=b+2
d=115
c=e
goto a
B: *_i32(a,uint32(l0)+4)=b+2
d=125
c=e
goto a
A: *_i32(a,uint32(l0)+4)=b+2
d=124
c=e
goto a
C: *_i32(a,uint32(l0)+4)=b+2
d=123
c=e
goto a
z: *_i32(a,uint32(l0)+4)=b+2
d=130
c=e
goto a
x: *_i32(a,uint32(l0)+4)=b+2
d=129
c=e
goto a
w: *_i32(a,uint32(l0)+4)=b+2
d=128
c=e
goto a
y: *_i32(a,uint32(l0)+4)=b+2
d=127
c=e
goto a
u: *_i32(a,uint32(l0)+4)=b+2
d=135
c=e
goto a
v: *_i32(a,uint32(l0)+4)=b+2
d=134
c=e
goto a
t: *_i32(a,uint32(l0)+4)=b+2
d=133
c=e
goto a
s: *_i32(a,uint32(l0)+4)=b+2
d=132
c=e
goto a
q:v=1450
*_i32(a,uint32(l0)+12)=v
w= *_i32(a,uint32(l0))
x=9038609
*_i32(a,uint32(j)+16)=x
h=0
Q=Fn15158(m,h,h,h,h,h,14,v,3,h,x,w,h,u-w,9740734,j+16)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if 0<=Q{goto c
}
*_i32(a,uint32(l0)+12)=2
n=0
Fn15147(m,n,n,n,14,n)
a=m.M
S=m.ExcPending
if S==0{goto c
}
b:return
e:z=136
A=Fn15577(m,o,y-o)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if A!=0{d=z
c=A
goto a
}
*_i32(a,uint32(l0)+12)=2
l=0
Fn15147(m,l,l,l,14,l)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
d=z
c=l
goto a
o:Y= *(*int32)(unsafe.Add(a,_consts[92]))
f=m.T0[Y].(func(*base.Module,int32)int32)(m,64)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if f!=0{g=0
*_i64(a,uint32(f)+8)=g
*_i64(a,uint32(f))=g
*_i64(a,uint32(f)+56)=g
*_i64(a,uint32(f)+48)=g
*_i64(a,uint32(f)+40)=g
*_i64(a,uint32(f)+32)=g
*_i64(a,uint32(f)+24)=g
*_i64(a,uint32(f)+16)=g
*_i32(a,uint32(f)+8)=2
*_i32(a,uint32(f)+4)=d
*_i32(a,uint32(l0)+32)=f
*_i32(a,uint32(f)+20)=c
goto c
}
*_i32(a,uint32(l0)+12)=2
q=0
Fn15147(m,q,q,q,14,q)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
*_i32(a,uint32(l0)+32)=0
ab= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[ab].(func(*base.Module,int32))(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto c
goto c
}
func Fn16035(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var at,b,au,Q,av,R,aw,j,ax,ay,S,az,T,aA,d,aB int32
var U,aC,e,aD,f,c,g,V,aE,h,aF,W,aG,aH,w,aI int32
var x,X,aJ,aK,aL,y,Y,aM,aN,aO,aP,aQ,aR,z,aS,Z int32
var aT,A,aU,B,aV,aa,q,C,r,aW,D,ab,n,ac,i,ad int32
var k,s,ae,aX,aY,aZ,a0,a1,a2,a3,t,a4,a5,a6,a7,a8 int32
var af,ag,E,a9,ba,ah,bb,bc,bd,l,u,ai,aj,F,G,be int32
var o,H,bf,bg,bh,ak,bi,I,bj,bk,al,bl,J,bm,bn,am int32
var bo,K,bp,bq,an,br,L,bs,bt,ao,bu,N,bv,bw,ap,bx int32
var O,by,bz,aq,bA,P,bB,bC,ar,bD,v,bE,as,bF,p,bG int32
var bH,bI,bJ int32
_,_=aM,aO
at=m.G0
b=at-96
m.G0=b
*_i32(a,uint32(b)+92)=0
if l2!=0{goto i
}
Q= -1
av= *_i32(a,uint32(l0))
if av!=2{j=Q
goto e
}
R= *_i32(a,uint32(l0)+108)
if R==0{j=Q
goto e
}
aw= *_i32(a,uint32(R))
j=aw
e:Fn15903(m,b+92,l0,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if l1==1840{goto j
}
d= *_i32(a,uint32(l6))
aB= *_i32(a,uint32(b)+92)
U=Fn15592(m,aB,9165946)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+92)=U
e=Fn15592(m,U,9581381)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+92)=e
switch d-1000{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:goto p
case 6:f=8709646
c=d
g=e
goto c
case 7:goto q
case 8:goto r
case 9:goto s
case 10:goto t
case 11:goto u
default:}
f=8650182
c=d
g=e
c:V=Fn15592(m,g,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+92)=V
h=Fn15592(m,V,9607407)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+92)=h
if uint32(c-1009)<=2{goto v
}
switch c-1000{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
case 7:goto D
default:}
if j==2{goto E
}
as=Fn15592(m,h,9814332)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(b)+92)=as
p=0
Fn15894(m,l0,2,l1,l2,p,as,p,p,p,p)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
b:bH= *_i32(a,uint32(b)+92)
bI= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[bI].(func(*base.Module,int32))(m,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
m.G0=b+96
return
i:au= *_i32(a,uint32(l2)+4)
j=au
goto e
a:return
j:ay= *_i32(a,uint32(b)+92)
S=Fn15592(m,ay,9165946)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+92)=S
T=Fn15592(m,S,9581381)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+92)=T
f=8730891
c=1007
g=T
goto c
p:f=8541111
c=d
g=e
goto c
o:f=8541126
c=d
g=e
goto c
u:f=8826440
c=d
g=e
goto c
t:f=8826349
c=d
g=e
goto c
s:f=8826332
c=d
g=e
goto c
q:f=8730891
c=d
g=e
goto c
r:f=8995227
c=d
g=e
goto c
k:f=8877314
c=d
g=e
goto c
l:f=8877219
c=d
g=e
goto c
m:f=8877301
c=d
g=e
goto c
n:f=8877206
c=d
g=e
goto c
v:if j==2{goto F
}
W=9612129
G:aG=Fn15592(m,h,W)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+92)=aG
w=0
aI=m.G0
x=aI-16
m.G0=x
if l6==w{y=w
goto f
}
X= *_i32(a,uint32(l6)+32)
if X==0{y=w
goto f
}
aJ= *_i32(a,uint32(X)+8)
aK=Fn37980(m,aJ+1,x+12,10)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
y=aK
f:Y=16
m.G0=x+Y
*_i32(a,uint32(b)+16)=y
aM=Fn37958(m,b- -64,24,8442666,b+Y)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b))=l4
aO=Fn37958(m,b+32,24,8442666,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+92)
aR= *_i32(a,uint32(c<<2)+uint32(_consts[93]))
z=Fn15592(m,aQ,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(b)+92)=z
if j==2{goto H
}
A=0
Fn15894(m,l0,2,l1,l2,A,z,b+32,b- -64,A,A)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
F:W=9612162
goto G
H:Z=0
Fn15894(m,l0,2,l1,l2,Z,z,l3,b+32,b- -64,Z)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
B:aq=Fn15592(m,h,9820721)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(b)+92)=aq
P=0
bB= *_i32(a,uint32(l6)+8)
Fn15894(m,l0,2,l1,l2,P,aq,l3,bB,P,P)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto b
A:ap=Fn15592(m,h,9820789)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+92)=ap
O=0
by= *_i32(a,uint32(l6)+8)
Fn15894(m,l0,2,l1,l2,O,ap,l3,by,O,O)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto b
z:ao=Fn15592(m,h,9822273)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+92)=ao
N=0
bv= *_i32(a,uint32(l6)+8)
Fn15894(m,l0,2,l1,l2,N,ao,l3,bv,N,N)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
x:an=Fn15592(m,h,9822313)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+92)=an
L=0
bs= *_i32(a,uint32(l6)+8)
Fn15894(m,l0,2,l1,l2,L,an,l3,bs,L,L)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
y:am=Fn15592(m,h,9820592)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(b)+92)=am
K=0
bp= *_i32(a,uint32(l6)+8)
Fn15894(m,l0,2,l1,l2,K,am,l3,bp,K,K)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
w:al=Fn15592(m,h,9820658)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
*_i32(a,uint32(b)+92)=al
J=0
bm= *_i32(a,uint32(l6)+8)
Fn15894(m,l0,2,l1,l2,J,al,l3,bm,J,J)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
C:ak=Fn15592(m,h,9822104)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+92)=ak
I=0
bj= *_i32(a,uint32(l6)+8)
Fn15894(m,l0,2,l1,l2,I,ak,l3,bj,I,I)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
D:B=Fn15592(m,h,9793844)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+92)=B
aa=0
*_i32(a,uint32(b)+64)=aa
q=l5
C=aa
I:r= *_i32(a,uint32(q)+64)
aW= *_i32(a,uint32(r))
if aW==1{goto J
}
n= *_i32(a,uint32(r)+48)
if n&64!=0{goto K
}
if n&128!=0{goto L
}
if n&256==0{goto M
}
if n&16777216!=0{goto N
}
if n&33554432!=0{goto O
}
ac=3
P:i=ac
d:ad= *_i32(a,uint32(q)+68)
if ad==0{goto Q
}
k=C
s=ad
ae=0
R:aX= *_i32(a,uint32(s))
if aX!=1007{l=k
u=ae
goto g
}
aY= *_i32(a,uint32(s)+32)
aZ=Fn16036(m,aY,i,b- -64,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ== -1{goto S
}
if k==0{goto T
}
a7=Fn15592(m,k,9582278)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
af=a7
U:ag=1
E= *_i32(a,uint32(b)+64)
a9=Fn15592(m,af,E)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ah=Fn15592(m,a9,9582284)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if E==0{l=ah
u=ag
goto g
}
bc= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[bc].(func(*base.Module,int32))(m,E)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+64)=0
l=ah
u=ag
g:ai= *_i32(a,uint32(s)+4)
if ai!=0{k=l
s=ai
ae=u
goto R
}
if u!=0{o=l
goto h
}
aj= *_i32(a,uint32(q)+64)
if aj==0{o=l
goto h
}
F=aj
G=l
V:be= *_i32(a,uint32(F))
if be!=1{q=F
C=G
goto I
}
o=G
h:H=0
Fn15894(m,l0,2,l1,l2,H,B,l3,o,H,H)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if o==0{goto b
}
bg= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[bg].(func(*base.Module,int32))(m,o)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
J:D=1
ab= *_i32(a,uint32(r)+88)
switch ab-D{case 0:i=D
goto d
case 1:goto W
default:}
if ab==46{i=D
goto d
}
i=3
goto d
W:i=2
goto d
K:i=3
goto d
L:i=0
goto d
M:i= -1
goto d
N:i=1
goto d
O:ac=2
goto P
Q:F=r
G=C
goto V
S:Fn15891(m,l0,8516186,8727325)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if k!=0{goto X
}
Y:t=0
Fn15894(m,l0,2,l1,l2,t,B,l3,t,t,t)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
X:a2= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[a2].(func(*base.Module,int32))(m,k)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto Y
T:a5=Fn15578(m,9582284)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
af=a5
goto U
E:ar=Fn15592(m,h,9814363)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b)+92)=ar
v=0
Fn15894(m,l0,2,l1,l2,v,ar,l3,v,v,v)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
goto b
}
func Fn17363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ci,nv,q,cj,nw,nx,ny,fX,nz,nA,nB,nC,t,nD,r,nE int32
var fY,nF,fZ,nG,nH,nI,aG,nJ,nK,nL,f0,nM,nN,ai,nO,nP int32
var f1,nQ,nR,nS,nT,f2,nU,ck,nV,i,f3,f4,aH,aI,nW,nX int32
var S,T,u,cl,f5,cm,f6,aj,ak,f7,f8,cn,f9,ga,co,gb int32
var gc,gd,ge,gf,aJ,nY,gg,cp,gh,cq,gi,cr,gj,gk,gl,gm int32
var gn,aK,gp,nZ,aL,gq,gr,cs,ct,aM,gs,gt,n0,aN,gu,gv int32
var n1,aO,gw,gx,gy,gz,al,gA,n2,aP,gB,cu,cv,aQ,gC,gD int32
var n3,aR,gE,gF,n4,aS,gG,gH,gI,J,gJ,cw,aT,n5,n6,n7 int32
var n8,n9,am,cx,cy,cz,H,cA,cB,cC,an,cD,aU,cE,cF,aV int32
var oa,ob,oc,od,oe,of,og,oh,gK,oi,aW,gL,oj,ok,C,aX int32
var gM,ol,om,on,oo,cG,op,cH,oq,j,gN,gO,aY,aZ,or,os int32
var U,V,v,cI,gP,cJ,gQ,ao,ap,gR,gS,cK,gT,gU,cL,gV int32
var gW,gX,gY,gZ,a0,ot,g0,cM,g1,cN,g2,cO,g3,g4,g5,g6 int32
var g7,a1,g8,ou,a2,g9,ha,cP,cQ,a3,hb,hc,ov,a4,hd,he int32
var ow,a5,hf,hg,hh,hi,aq,hj,ox,a6,hk,cR,cS,a7,hl,hm int32
var oy,a8,hn,ho,oz,a9,hp,hq,hr,K,hs,oA,oB,oC,oD,ht int32
var oE,oF,f,oG,e,oH,w,oI,g,oJ,oK,oL,s,oM,D,oN int32
var hu,oO,b,oP,oQ,hv,oR,oS,oT,oU,hw,oV,cT,oW,k,hx int32
var hy,ba,bb,oX,oY,W,X,x,cU,hz,cV,hA,ar,as,hB,hC int32
var cW,hD,hE,cX,hF,hG,hH,hI,hJ,bc,oZ,hK,cY,hL,cZ,hM int32
var c0,hN,hO,hP,hQ,hR,bd,hS,o0,be,hT,hU,c1,c2,bf,hV int32
var hW,o1,bg,hX,hY,o2,bh,hZ,h0,h1,h2,at,h3,o3,bi,h4 int32
var c3,c4,bj,h5,h6,o4,bk,h7,h8,o5,bl,h9,ia,ib,L,ic int32
var o6,o7,o8,o9,pa,id,c5,c6,c7,pb,ie,pc,c8,bm,ig,ih int32
var ii,c9,ij,ik,da,db,il,im,dc,dd,in,de,df,io,dg,dh int32
var ip,iq,ir,is,it,iu,iv,iw,pd,di,ix,iy,dj,iz,dk,dl int32
var iA,dm,dn,iB,do,dp,iC,iD,dq,pe,I,dr,iE,pf,pg,ph int32
var ds,pi,pj,pk,iF,pl,pm,pn,po,pp,pq,N,dt,iG,pr,ps int32
var pt,du,pu,pv,pw,iH,px,py,pz,pA,pB,pC,dv,pD,l,iI int32
var iJ,bn,bo,pE,pF,Y,Z,y,dw,iK,dx,iL,au,av,iM,iN int32
var dy,iO,iP,dz,iQ,iR,iS,iT,iU,bp,pG,iV,dA,iW,dB,iX int32
var dC,iY,iZ,i0,i1,i2,bq,i3,pH,br,i4,i5,dD,dE,bs,i6 int32
var i7,pI,bt,i8,i9,pJ,bu,ja,jb,jc,jd,aw,je,pK,bv,jf int32
var dF,dG,bw,jg,jh,pL,bx,ji,jj,pM,by,jk,jl,jm,O,jn int32
var pN,pO,pP,pQ,pR,pS,pT,pU,jo,pV,pW,F,dH,bz,dI,h int32
var dJ,d,dK,G,dL,dM,dN,dO,dP,dQ,pX,jp,pY,dR,bA,jq int32
var jr,js,dS,jt,ju,dT,dU,jv,jw,dV,dW,jx,dX,dY,jy,dZ int32
var d0,jz,jA,jB,jC,jD,jE,jF,jG,pZ,d1,jH,jI,d2,jJ,d3 int32
var d4,jK,d5,d6,jL,d7,d8,jM,jN,d9,ea,eb,ec,p0,jO,p1 int32
var ed,bB,jP,jQ,jR,ee,jS,jT,ef,eg,jU,jV,eh,ei,jW,ej int32
var ek,jX,el,em,jY,jZ,j0,j1,j2,j3,j4,j5,p2,en,j6,j7 int32
var eo,j8,ep,eq,j9,er,es,ka,et,eu,kb,kc,ev,p3,p4,p5 int32
var p6,ew,ex,ey,p7,kd,p8,ez,bC,ke,kf,kg,eA,kh,ki,eB int32
var eC,kj,kk,eD,eE,kl,eF,eG,km,eH,eI,kn,ko,kp,kq,kr int32
var ks,kt,ku,p9,eJ,kv,kw,eK,kx,eL,eM,ky,eN,eO,kz,eP int32
var eQ,kA,kB,eR,eS,eT,eU,qa,kC,qb,eV,bD,kD,kE,kF,eW int32
var kG,kH,eX,eY,kI,kJ,eZ,e0,kK,e1,e2,kL,e3,e4,kM,kN int32
var kO,kP,kQ,kR,kS,kT,qc,e5,kU,kV,e6,kW,e7,e8,kX,e9 int32
var fa,kY,fb,fc,kZ,k0,fd,qd,qe,fe,qf,n,k1,k2,bE,bF int32
var qg,qh,aa,ab,z,ff,k3,fg,k4,ax,ay,k5,k6,fh,k7,k8 int32
var fi,k9,la,lb,lc,ld,bG,qi,le,fj,lf,fk,lg,fl,lh,li int32
var lj,lk,ll,bH,lm,qj,bI,ln,lo,fm,fn,bJ,lp,lq,qk,bK int32
var lr,ls,ql,bL,lt,lu,lv,lw,az,lx,qm,bM,ly,fo,fp,bN int32
var lz,lA,qn,bO,lB,lC,qo,bP,lD,lE,lF,P,lG,qp,qq,qr int32
var qs,qt,qu,qv,qw,fq,qx,o,lH,lI,bQ,bR,qy,qz,ac,ad int32
var A,fr,lJ,fs,lK,aA,aB,lL,lM,ft,lN,lO,fu,lP,lQ,lR int32
var lS,lT,bS,qA,lU,fv,lV,fw,lW,fx,lX,lY,lZ,l5,l6,bT int32
var l7,qB,bU,l8,l9,fy,fz,bV,ma,mb,qC,bW,mc,md,qD,bX int32
var me,mf,mg,mh,aC,mi,qE,bY,mj,fA,fB,bZ,mk,ml,qF,b0 int32
var mm,mn,qG,b1,mo,mp,mq,Q,mr,qH,qI,qJ,qK,qL,qM,qN int32
var qO,ms,qP,qQ,qR,qS,fC,qT,qU,mt,mu,qV,qW,qX,mv,qY int32
var qZ,mw,mx,q0,q1,q2,my,q3,q4,q5,q6,q7,q8,q9,ra,rb int32
var rc,rd,re,rf,mz,rg,mA,b2,rh,ri,b3,E,mB,rj,rk,rl int32
var rm,fD,rn,fE,ro,p,mC,mD,b4,b5,rp,rq,ae,af,B,fF int32
var mE,fG,mF,aD,aE,mG,mH,fH,mI,mJ,fI,mK,mL,mM,mN,mO int32
var b6,rr,mP,fJ,mQ,fK,mR,fL,mS,mT,mU,mV,mW,b7,mX,rs int32
var b8,mY,mZ,fM,fN,b9,m0,m1,rt,ca,m2,m3,ru,cb,m4,m5 int32
var m6,m7,aF,m8,rv,cc,m9,fO,fP,cd,na,nb,rw,ce,nc,nd int32
var rx,cf,ne,nf,ng,R,nh,ry,rz,rA,rB,c,ni,rC,ag,ah int32
var nj,rD,nk,fQ,rE,cg,nl,ch,fR,fS,nm,nn,rF,rG,fT,fU int32
var fV,no,rH,rI,fW,rJ,rK,np,nq,nr,ns int32
var nt,rL,rM,nu,rN,rO int64
ci=0
nv=m.G0
q=nv-32
m.G0=q
cj=1
nw= *_i32(a,uint32(l2)+4)
if nw==cj{goto P
}
Q:fX=0
R:if fX==0{goto S
}
T: *_i32(a,uint32(l4))=1
nr=ci
ns=q
U:m.G0=ns+32
return nr
V: *_i32(a,uint32(l4))=0
nA= *_i32(a,uint32(l1)+16)
if nA&4==0{goto W
}
X:Fn17286(m,l3)
a=m.M
nC=m.ExcPending
if nC!=0{goto a
}
t=Fn17288(m,l3)
a=m.M
nD=m.ExcPending
if nD!=0{goto a
}
r=Fn17288(m,l3)
a=m.M
nE=m.ExcPending
if nE!=0{goto a
}
fY=Fn17288(m,l3)
a=m.M
nF=m.ExcPending
if nF!=0{goto a
}
fZ=Fn17288(m,l3)
a=m.M
nG=m.ExcPending
if nG!=0{goto a
}
nH=Fn17288(m,l3)
a=m.M
nI=m.ExcPending
if nI!=0{goto a
}
aG=Fn17288(m,l3)
a=m.M
nJ=m.ExcPending
if nJ!=0{goto a
}
nK=Fn17288(m,l3)
a=m.M
nL=m.ExcPending
if nL!=0{goto a
}
if nK!=0{goto Y
}
ht=ci
Z:if l0!=0{ag=0
ah=q
goto k
}
Fn17307(m,ht)
a=m.M
oE=m.ExcPending
if oE!=0{goto a
}
n:ag=0
ah=q
k:if l3!=0{goto aa
}
o:nr=ag
ns=ah
goto U
P:nx= *_i32(a,uint32(l2))
ny= *_i32(a,uint32(nx))
if ny==cj{fX=cj
goto R
}
goto Q
S:nz= *_i32(a,uint32(l2)+4)
if base.B2i32(nz==0)==0{goto V
}
goto T
ab:Fn17286(m,l3)
a=m.M
oF=m.ExcPending
if oF!=0{goto a
}
f=Fn17288(m,l3)
a=m.M
oG=m.ExcPending
if oG!=0{goto a
}
e=Fn17288(m,l3)
a=m.M
oH=m.ExcPending
if oH!=0{goto a
}
w=Fn17288(m,l3)
a=m.M
oI=m.ExcPending
if oI!=0{goto a
}
g=Fn17288(m,l3)
a=m.M
oJ=m.ExcPending
if oJ!=0{goto a
}
oK=Fn17288(m,l3)
a=m.M
oL=m.ExcPending
if oL!=0{goto a
}
s=Fn17288(m,l3)
a=m.M
oM=m.ExcPending
if oM!=0{goto a
}
D=Fn17288(m,l3)
a=m.M
oN=m.ExcPending
if oN!=0{goto a
}
if D==0{c=ci
goto b
}
if l0!=0{b=l0
goto p
}
hu=Fn17308(m)
a=m.M
oO=m.ExcPending
if oO!=0{goto a
}
if hu!=0{b=hu
goto p
}
ni=0
ac:Fn17307(m,ni)
a=m.M
rC=m.ExcPending
if rC!=0{goto a
}
goto n
W:nB= *_i32(a,uint32(l2)+16)
if nB&4==0{goto ab
}
goto X
a:return 0
Y:if l0!=0{ai=l0
goto q
}
f0=Fn17308(m)
a=m.M
nM=m.ExcPending
if nM!=0{goto a
}
if f0!=0{ai=f0
goto q
}
Fn17307(m,0)
a=m.M
nN=m.ExcPending
if nN!=0{goto a
}
goto n
q:nO=Fn17316(m,fY,1)
a=m.M
nP=m.ExcPending
if nP!=0{goto a
}
if nO==0{goto c
}
f1=0
*_i32(a,uint32(aG)+4)=f1
*_i32(a,uint32(aG)+12)=f1
nQ=Fn17312(m,r,l1)
a=m.M
nR=m.ExcPending
if nR!=0{goto a
}
if nQ==0{goto c
}
nS=Fn17312(m,t,l2)
a=m.M
nT=m.ExcPending
if nT!=0{goto a
}
if nS==0{goto c
}
f2=0
*_i32(a,uint32(t)+12)=f2
nU= *_i32(a,uint32(r)+12)
if nU==f2{goto ad
}
ae:cw=q+12
*_i32(a,uint32(cw)+16)=0
nt=0
*_i64(a,uint32(cw)+8)=nt
*_i64(a,uint32(cw))=nt
aT=q+12
rL= *_i64(a,uint32(r))
*_i64(a,uint32(aT))=rL
rM= *_i64(a,uint32(r)+8)
*_i64(a,uint32(aT)+8)=rM
n5= *_i32(a,uint32(r)+16)
n6= *_i32(a,uint32(aT)+16)
*_i32(a,uint32(aT)+16)=n5&-4|(n6&1|4)|2
n7=Fn17352(m,r,q+12,t,l3)
a=m.M
n8=m.ExcPending
if n8!=0{goto a
}
if n7==0{goto c
}
af:n9= *_i32(a,uint32(r)+4)
if n9==0{goto ag
}
cx=fY
cz=aG
cA=t
cC= -1
cD=r
cE=nH
am=cx
cy=cz
H=cA
cB=cC
an=cD
aU=cE
ah:cF=q+12
*_i32(a,uint32(cF)+16)=0
nu=0
*_i64(a,uint32(cF)+8)=nu
*_i64(a,uint32(cF))=nu
aV=q+12
rN= *_i64(a,uint32(H))
*_i64(a,uint32(aV))=rN
rO= *_i64(a,uint32(H)+8)
*_i64(a,uint32(aV)+8)=rO
oa= *_i32(a,uint32(H)+16)
ob= *_i32(a,uint32(aV)+16)
*_i32(a,uint32(aV)+16)=oa&-4|(ob&1|4)|2
oc=Fn17297(m,fZ,aU,q+12,an,l3)
a=m.M
od=m.ExcPending
if od!=0{goto a
}
if oc==0{goto c
}
oe=Fn17381(m,H,fZ,am,l3)
a=m.M
of=m.ExcPending
if of!=0{goto a
}
if oe==0{goto c
}
og=Fn17348(m,H,H,cy)
a=m.M
oh=m.ExcPending
if oh!=0{goto a
}
if og==0{goto c
}
gK=0
oi= *_i32(a,uint32(aU)+4)
if base.B2i32(oi==gK)==0{cx=H
cz=am
cA=an
cC=gK-cB
cD=aU
cE=cy
am=cx
cy=cz
H=cA
cB=cC
an=cD
aU=cE
goto ah
}
if cB<=0{C=am
aX=an
goto ai
}
aW=am
gL=an
aj:oj=Fn17351(m,aW,l2,aW)
a=m.M
ok=m.ExcPending
if ok!=0{goto a
}
if oj==0{goto c
}
C=aW
aX=gL
ai:gM=0
ol= *_i32(a,uint32(aX)+4)
if ol!=1{cG=gM
goto r
}
om= *_i32(a,uint32(aX))
on= *_i32(a,uint32(om))
if on!=1{cG=gM
goto r
}
oo= *_i32(a,uint32(aX)+12)
cG=base.B2i32(oo==0)
r:if cG!=0{goto ak
}
*_i32(a,uint32(l4))=1
c:ht=ai
goto Z
ad:ck=0
nV=m.G0
i=nV-16
if t!=0{goto al
}
f3=ck
am:if f3==0{goto an
}
aH= *_i32(a,uint32(t))
aI= *_i32(a,uint32(r))
nW=int32(*_u8(a,uint32(r)+16))
if nW&4==0{goto ao
}
ap:S= *_i32(a,uint32(r)+4)
T= *_i32(a,uint32(t)+4)
if S<T{goto aq
}
u=T
ar:if u<=0{aK=ck
goto as
}
cl=aI
f5=ck
cm=aH
f6=u
at:aj= *_i32(a,uint32(cl))
ak= *_i32(a,uint32(cm))
f7=aj^ak
f8=31
cn=(aj-ak^ak|f7^aj)>>(uint(f8)%32)
*_i32(a,uint32(i)+12)=cn
f9= -1
ga=cn^f9
*_i32(a,uint32(i)+12)=ga
co=(ak^(aj^(ak-aj)|f7))>>(uint(f8)%32)
*_i32(a,uint32(i)+12)=co
gb=co^f9
*_i32(a,uint32(i)+12)=gb
gc=1
gd=gb&(cn|f5&ga)|co&gc
ge=4
gf=f6-gc
if gf!=0{cl=cl+ge
f5=gd
cm=cm+ge
f6=gf
goto at
}
aK=gd
as:if S<=T{al=aK
goto s
}
gp=S-u
if gp&1!=0{goto au
}
cs=aK
ct=u
av:if gp==1{al=cs
goto s
}
aM=aI+ct<<2
gs=S-ct
gt=cs
aw:n0= *_i32(a,uint32(aM))
if n0!=0{goto ax
}
aN= -1
ay: *_i32(a,uint32(i)+12)=aN
gu= -1
gv=aN^gu
*_i32(a,uint32(i)+12)=gv
n1= *_i32(a,uint32(aM+4))
if n1!=0{goto az
}
aO=gu
aA: *_i32(a,uint32(i)+12)=aO
gw=aO^ -1
*_i32(a,uint32(i)+12)=gw
gx=1
gy=gw&gx|aO&(gv&gx|gt&aN)
gz=gs-2
if gz!=0{aM=aM+8
gs=gz
gt=gy
goto aw
}
al=gy
s:if T<=S{J=al
goto d
}
gA=T-u
if gA&1!=0{goto aB
}
cu=al
cv=u
aC:if gA==1{J=cu
goto d
}
aQ=aH+cv<<2
gC=T-cv
gD=cu
aD:n3= *_i32(a,uint32(aQ))
if n3!=0{goto aE
}
aR= -1
aF: *_i32(a,uint32(i)+12)=aR
gE= -1
gF=aR^gE
*_i32(a,uint32(i)+12)=gF
n4= *_i32(a,uint32(aQ+4))
if n4!=0{goto aG
}
aS=gE
aH: *_i32(a,uint32(i)+12)=aS
gG=aS^ -1
*_i32(a,uint32(i)+12)=gG
gH=gG|aS&(gF|gD&aR)
gI=gC-2
if gI!=0{aQ=aQ+8
gC=gI
gD=gH
goto aD
}
J=gH
d:gJ=J
aI:if gJ<0{goto af
}
goto ae
al:f3=r
goto am
an:f4=0
gJ=base.B2i32(t==f4)-base.B2i32(r==f4)
goto aI
aJ:aJ= *_i32(a,uint32(r)+4)
nY= *_i32(a,uint32(t)+4)
gg=aJ-nY
if gg!=0{J=gg
goto d
}
cp=0
if aJ<=cp{J=cp
goto d
}
gh=aJ<<2-4
cq=gh+aH
gi=aJ+1
cr=aI+gh
aK:gj= *_i32(a,uint32(cr))
gk= *_i32(a,uint32(cq))
if gj==gk{goto aL
}
if uint32(gk)<uint32(gj){goto aM
}
gn= -1
aN:J=gn
goto d
ao:nX=int32(*_u8(a,uint32(t)+16))
if nX&4==0{goto aJ
}
goto ap
aq:u=S
goto ar
aL:gl=4
gm=gi-1
if 2<=gm{cq=cq-gl
gi=gm
cr=cr-gl
goto aK
}
J=cp
goto d
aM:gn=1
goto aN
au:nZ= *_i32(a,uint32(aI+u<<2))
if nZ!=0{goto aO
}
aL= -1
aP: *_i32(a,uint32(i)+12)=aL
gq=aL^ -1
*_i32(a,uint32(i)+12)=gq
gr=1
cs=gq&gr|aL&aK
ct=u+gr
goto av
aO:aL=0
goto aP
ax:aN=0
goto ay
az:aO=0
goto aA
aB:n2= *_i32(a,uint32(aH+u<<2))
if n2!=0{goto aQ
}
aP= -1
aR: *_i32(a,uint32(i)+12)=aP
gB=aP^ -1
*_i32(a,uint32(i)+12)=gB
cu=gB|aP&al
cv=u+1
goto aC
aQ:aP=0
goto aR
aE:aR=0
goto aF
aG:aS=0
goto aH
ag:aW=aG
gL=t
goto aj
ak:op= *_i32(a,uint32(C)+12)
if op!=0{goto t
}
cH=0
oq=m.G0
j=oq-16
if l2!=0{goto aS
}
gN=cH
aT:if gN==0{goto aU
}
aY= *_i32(a,uint32(l2))
aZ= *_i32(a,uint32(C))
or=int32(*_u8(a,uint32(C)+16))
if or&4==0{goto aV
}
aW:U= *_i32(a,uint32(C)+4)
V= *_i32(a,uint32(l2)+4)
if U<V{goto aX
}
v=V
aY:if v<=0{a1=cH
goto aZ
}
cI=aZ
gP=cH
cJ=aY
gQ=v
a0:ao= *_i32(a,uint32(cI))
ap= *_i32(a,uint32(cJ))
gR=ao^ap
gS=31
cK=(ao-ap^ap|gR^ao)>>(uint(gS)%32)
*_i32(a,uint32(j)+12)=cK
gT= -1
gU=cK^gT
*_i32(a,uint32(j)+12)=gU
cL=(ap^(ao^(ap-ao)|gR))>>(uint(gS)%32)
*_i32(a,uint32(j)+12)=cL
gV=cL^gT
*_i32(a,uint32(j)+12)=gV
gW=1
gX=gV&(cK|gP&gU)|cL&gW
gY=4
gZ=gQ-gW
if gZ!=0{cI=cI+gY
gP=gX
cJ=cJ+gY
gQ=gZ
goto a0
}
a1=gX
aZ:if U<=V{aq=a1
goto u
}
g8=U-v
if g8&1!=0{goto a1
}
cP=a1
cQ=v
a2:if g8==1{aq=cP
goto u
}
a3=aZ+cQ<<2
hb=U-cQ
hc=cP
a3:ov= *_i32(a,uint32(a3))
if ov!=0{goto a4
}
a4= -1
a5: *_i32(a,uint32(j)+12)=a4
hd= -1
he=a4^hd
*_i32(a,uint32(j)+12)=he
ow= *_i32(a,uint32(a3+4))
if ow!=0{goto a6
}
a5=hd
a7: *_i32(a,uint32(j)+12)=a5
hf=a5^ -1
*_i32(a,uint32(j)+12)=hf
hg=1
hh=hf&hg|a5&(he&hg|hc&a4)
hi=hb-2
if hi!=0{a3=a3+8
hb=hi
hc=hh
goto a3
}
aq=hh
u:if V<=U{K=aq
goto e
}
hj=V-v
if hj&1!=0{goto a8
}
cR=aq
cS=v
a9:if hj==1{K=cR
goto e
}
a7=aY+cS<<2
hl=V-cS
hm=cR
ba:oy= *_i32(a,uint32(a7))
if oy!=0{goto bb
}
a8= -1
bc: *_i32(a,uint32(j)+12)=a8
hn= -1
ho=a8^hn
*_i32(a,uint32(j)+12)=ho
oz= *_i32(a,uint32(a7+4))
if oz!=0{goto bd
}
a9=hn
be: *_i32(a,uint32(j)+12)=a9
hp=a9^ -1
*_i32(a,uint32(j)+12)=hp
hq=hp|a9&(ho|hm&a8)
hr=hl-2
if hr!=0{a7=a7+8
hl=hr
hm=hq
goto ba
}
K=hq
e:hs=K
bf:if 0<=hs{goto t
}
oA=Fn17312(m,ai,C)
a=m.M
oB=m.ExcPending
if oB!=0{goto a
}
if oA==0{goto c
}
bg: *_i32(a,uint32(l4))=0
ag=ai
ah=q
goto k
t:oC=Fn17352(m,ai,C,l2,l3)
a=m.M
oD=m.ExcPending
if oD!=0{goto a
}
if oC==0{goto c
}
goto bg
aS:gN=C
goto aT
aU:gO=0
hs=base.B2i32(l2==gO)-base.B2i32(C==gO)
goto bf
bh:a0= *_i32(a,uint32(C)+4)
ot= *_i32(a,uint32(l2)+4)
g0=a0-ot
if g0!=0{K=g0
goto e
}
cM=0
if a0<=cM{K=cM
goto e
}
g1=a0<<2-4
cN=g1+aY
g2=a0+1
cO=aZ+g1
bi:g3= *_i32(a,uint32(cO))
g4= *_i32(a,uint32(cN))
if g3==g4{goto bj
}
if uint32(g4)<uint32(g3){goto bk
}
g7= -1
bl:K=g7
goto e
aV:os=int32(*_u8(a,uint32(l2)+16))
if os&4==0{goto bh
}
goto aW
aX:v=U
goto aY
bj:g5=4
g6=g2-1
if 2<=g6{cN=cN-g5
g2=g6
cO=cO-g5
goto bi
}
K=cM
goto e
bk:g7=1
goto bl
a1:ou= *_i32(a,uint32(aZ+v<<2))
if ou!=0{goto bm
}
a2= -1
bn: *_i32(a,uint32(j)+12)=a2
g9=a2^ -1
*_i32(a,uint32(j)+12)=g9
ha=1
cP=g9&ha|a2&a1
cQ=v+ha
goto a2
bm:a2=0
goto bn
a4:a4=0
goto a5
a6:a5=0
goto a7
a8:ox= *_i32(a,uint32(aY+v<<2))
if ox!=0{goto bo
}
a6= -1
bp: *_i32(a,uint32(j)+12)=a6
hk=a6^ -1
*_i32(a,uint32(j)+12)=hk
cR=hk|a6&aq
cS=v+1
goto a9
bo:a6=0
goto bp
bb:a8=0
goto bc
bd:a9=0
goto be
b:if l0!=0{ag=0
ah=q
goto k
}
ni=c
goto ac
p:oP=Fn17316(m,w,1)
a=m.M
oQ=m.ExcPending
if oQ!=0{goto a
}
if oP==0{c=b
goto b
}
hv=0
*_i32(a,uint32(s)+4)=hv
*_i32(a,uint32(s)+12)=hv
oR=Fn17312(m,e,l1)
a=m.M
oS=m.ExcPending
if oS!=0{goto a
}
if oR==0{c=b
goto b
}
oT=Fn17312(m,f,l2)
a=m.M
oU=m.ExcPending
if oU!=0{goto a
}
if oT==0{c=b
goto b
}
hw=0
*_i32(a,uint32(f)+12)=hw
oV= *_i32(a,uint32(e)+12)
if oV==hw{goto bq
}
br:o6=Fn17352(m,e,e,f,l3)
a=m.M
o7=m.ExcPending
if o7!=0{goto a
}
if o6==0{c=b
goto b
}
bs:o8= *_i32(a,uint32(l2)+4)
if o8<=0{goto bt
}
o9= *_i32(a,uint32(l2))
pa= *_i32(a,uint32(o9))
id=pa&1
bu:if id==0{goto v
}
c5=0
c6= *_i32(a,uint32(l2)+4)
c7=c6-1
pb=int32(*_u8(a,uint32(l2)+16))
if pb&4!=0{goto bv
}
if c6==0{goto bw
}
pd= *_i32(a,uint32(l2))
di= *_i32(a,uint32(pd+c7<<2))
ix=0
iy=16
dj=int32(uint32(di)>>(uint(iy)%32))
if dj!=0{goto bx
}
iz=ix
by:if dj!=0{goto bz
}
dk=di
bA:dl=int32(uint32(dk)>>8)
if dl!=0{goto bB
}
iA=0
bC:if dl!=0{goto bD
}
dm=dk
bE:dn=int32(uint32(dm)>>4)
if dn!=0{goto bF
}
iB=0
bG:if dn!=0{goto bH
}
do=dm
bI:dp=int32(uint32(do)>>2)
if dp!=0{goto bJ
}
iC=0
bK:if dp!=0{goto bL
}
iD=do
bM:dq=c7<<5|base.B2i32(di!=ix)|iz|iA|iB|iC+base.B2i32(1<uint32(iD))
w:if 2048<dq{goto v
}
pe= *_i32(a,uint32(e)+4)
if pe==0{goto x
}
I=0
y:dr=0
if I<dr{ds=dr
goto z
}
iE=int32(uint32(I)>>5)
pf= *_i32(a,uint32(e)+4)
if pf<=iE{ds=dr
goto z
}
pg= *_i32(a,uint32(e))
ph= *_i32(a,uint32(pg+iE<<2))
ds=int32(uint32(ph)>>(uint(I)%32))&1
z:if ds==0{goto bN
}
if I!=0{goto bO
}
bP:N=0
bQ:dt=0
if N<dt{du=dt
goto A
}
iG=int32(uint32(N)>>5)
pr= *_i32(a,uint32(f)+4)
if pr<=iG{du=dt
goto A
}
ps= *_i32(a,uint32(f))
pt= *_i32(a,uint32(ps+iG<<2))
du=int32(uint32(pt)>>(uint(N)%32))&1
A:if du==0{goto bR
}
if N!=0{goto bS
}
bT:dv=0
pD=m.G0
l=pD-16
if f!=0{goto bU
}
iI=dv
bV:if iI==0{goto bW
}
bn= *_i32(a,uint32(f))
bo= *_i32(a,uint32(e))
pE=int32(*_u8(a,uint32(e)+16))
if pE&4==0{goto bX
}
bY:Y= *_i32(a,uint32(e)+4)
Z= *_i32(a,uint32(f)+4)
if Y<Z{goto bZ
}
y=Z
b0:if y<=0{bq=dv
goto b1
}
dw=bo
iK=dv
dx=bn
iL=y
b2:au= *_i32(a,uint32(dw))
av= *_i32(a,uint32(dx))
iM=au^av
iN=31
dy=(au-av^av|iM^au)>>(uint(iN)%32)
*_i32(a,uint32(l)+12)=dy
iO= -1
iP=dy^iO
*_i32(a,uint32(l)+12)=iP
dz=(av^(au^(av-au)|iM))>>(uint(iN)%32)
*_i32(a,uint32(l)+12)=dz
iQ=dz^iO
*_i32(a,uint32(l)+12)=iQ
iR=1
iS=iQ&(dy|iK&iP)|dz&iR
iT=4
iU=iL-iR
if iU!=0{dw=dw+iT
iK=iS
dx=dx+iT
iL=iU
goto b2
}
bq=iS
b1:if Y<=Z{aw=bq
goto B
}
i3=Y-y
if i3&1!=0{goto b3
}
dD=bq
dE=y
b4:if i3==1{aw=dD
goto B
}
bs=bo+dE<<2
i6=Y-dE
i7=dD
b5:pI= *_i32(a,uint32(bs))
if pI!=0{goto b6
}
bt= -1
b7: *_i32(a,uint32(l)+12)=bt
i8= -1
i9=bt^i8
*_i32(a,uint32(l)+12)=i9
pJ= *_i32(a,uint32(bs+4))
if pJ!=0{goto b8
}
bu=i8
b9: *_i32(a,uint32(l)+12)=bu
ja=bu^ -1
*_i32(a,uint32(l)+12)=ja
jb=1
jc=ja&jb|bu&(i9&jb|i7&bt)
jd=i6-2
if jd!=0{bs=bs+8
i6=jd
i7=jc
goto b5
}
aw=jc
B:if Z<=Y{O=aw
goto f
}
je=Z-y
if je&1!=0{goto ca
}
dF=aw
dG=y
cb:if je==1{O=dF
goto f
}
bw=bn+dG<<2
jg=Z-dG
jh=dF
cc:pL= *_i32(a,uint32(bw))
if pL!=0{goto cd
}
bx= -1
ce: *_i32(a,uint32(l)+12)=bx
ji= -1
jj=bx^ji
*_i32(a,uint32(l)+12)=jj
pM= *_i32(a,uint32(bw+4))
if pM!=0{goto cf
}
by=ji
cg: *_i32(a,uint32(l)+12)=by
jk=by^ -1
*_i32(a,uint32(l)+12)=jk
jl=jk|by&(jj|jh&bx)
jm=jg-2
if jm!=0{bw=bw+8
jg=jm
jh=jl
goto cc
}
O=jl
f:jn=O
ch:if 0<=jn{goto ci
}
pR=Fn17350(m,s,s,w)
a=m.M
pS=m.ExcPending
if pS!=0{goto a
}
if pR==0{c=b
goto b
}
pT=Fn17349(m,f,f,e)
a=m.M
pU=m.ExcPending
if pU!=0{goto a
}
if pT==0{c=b
goto b
}
cj:jo=0
pV= *_i32(a,uint32(e)+4)
if base.B2i32(pV==jo)==0{I=jo
goto y
}
x:mA=f
b2=s
ck:rh=Fn17351(m,b2,l2,b2)
a=m.M
ri=m.ExcPending
if ri!=0{goto a
}
if rh==0{c=b
goto b
}
b3=mA
E=b2
cl:mB=0
rj= *_i32(a,uint32(b3)+4)
if rj!=1{fD=mB
goto C
}
rk= *_i32(a,uint32(b3))
rl= *_i32(a,uint32(rk))
if rl!=1{fD=mB
goto C
}
rm= *_i32(a,uint32(b3)+12)
fD=base.B2i32(rm==0)
C:if fD!=0{goto cm
}
*_i32(a,uint32(l4))=1
c=b
goto b
bq:cT=0
oW=m.G0
k=oW-16
if f!=0{goto cn
}
hx=cT
co:if hx==0{goto cp
}
ba= *_i32(a,uint32(f))
bb= *_i32(a,uint32(e))
oX=int32(*_u8(a,uint32(e)+16))
if oX&4==0{goto cq
}
cr:W= *_i32(a,uint32(e)+4)
X= *_i32(a,uint32(f)+4)
if W<X{goto cs
}
x=X
ct:if x<=0{bd=cT
goto cu
}
cU=bb
hz=cT
cV=ba
hA=x
cv:ar= *_i32(a,uint32(cU))
as= *_i32(a,uint32(cV))
hB=ar^as
hC=31
cW=(ar-as^as|hB^ar)>>(uint(hC)%32)
*_i32(a,uint32(k)+12)=cW
hD= -1
hE=cW^hD
*_i32(a,uint32(k)+12)=hE
cX=(as^(ar^(as-ar)|hB))>>(uint(hC)%32)
*_i32(a,uint32(k)+12)=cX
hF=cX^hD
*_i32(a,uint32(k)+12)=hF
hG=1
hH=hF&(cW|hz&hE)|cX&hG
hI=4
hJ=hA-hG
if hJ!=0{cU=cU+hI
hz=hH
cV=cV+hI
hA=hJ
goto cv
}
bd=hH
cu:if W<=X{at=bd
goto D
}
hS=W-x
if hS&1!=0{goto cw
}
c1=bd
c2=x
cx:if hS==1{at=c1
goto D
}
bf=bb+c2<<2
hV=W-c2
hW=c1
cy:o1= *_i32(a,uint32(bf))
if o1!=0{goto cz
}
bg= -1
cA: *_i32(a,uint32(k)+12)=bg
hX= -1
hY=bg^hX
*_i32(a,uint32(k)+12)=hY
o2= *_i32(a,uint32(bf+4))
if o2!=0{goto cB
}
bh=hX
cC: *_i32(a,uint32(k)+12)=bh
hZ=bh^ -1
*_i32(a,uint32(k)+12)=hZ
h0=1
h1=hZ&h0|bh&(hY&h0|hW&bg)
h2=hV-2
if h2!=0{bf=bf+8
hV=h2
hW=h1
goto cy
}
at=h1
D:if X<=W{L=at
goto g
}
h3=X-x
if h3&1!=0{goto cD
}
c3=at
c4=x
cE:if h3==1{L=c3
goto g
}
bj=ba+c4<<2
h5=X-c4
h6=c3
cF:o4= *_i32(a,uint32(bj))
if o4!=0{goto cG
}
bk= -1
cH: *_i32(a,uint32(k)+12)=bk
h7= -1
h8=bk^h7
*_i32(a,uint32(k)+12)=h8
o5= *_i32(a,uint32(bj+4))
if o5!=0{goto cI
}
bl=h7
cJ: *_i32(a,uint32(k)+12)=bl
h9=bl^ -1
*_i32(a,uint32(k)+12)=h9
ia=h9|bl&(h8|h6&bk)
ib=h5-2
if ib!=0{bj=bj+8
h5=ib
h6=ia
goto cF
}
L=ia
g:ic=L
cK:if ic<0{goto bs
}
goto br
cn:hx=e
goto co
cp:hy=0
ic=base.B2i32(f==hy)-base.B2i32(e==hy)
goto cK
cL:bc= *_i32(a,uint32(e)+4)
oZ= *_i32(a,uint32(f)+4)
hK=bc-oZ
if hK!=0{L=hK
goto g
}
cY=0
if bc<=cY{L=cY
goto g
}
hL=bc<<2-4
cZ=hL+ba
hM=bc+1
c0=bb+hL
cM:hN= *_i32(a,uint32(c0))
hO= *_i32(a,uint32(cZ))
if hN==hO{goto cN
}
if uint32(hO)<uint32(hN){goto cO
}
hR= -1
cP:L=hR
goto g
cq:oY=int32(*_u8(a,uint32(f)+16))
if oY&4==0{goto cL
}
goto cr
cs:x=W
goto ct
cN:hP=4
hQ=hM-1
if 2<=hQ{cZ=cZ-hP
hM=hQ
c0=c0-hP
goto cM
}
L=cY
goto g
cO:hR=1
goto cP
cw:o0= *_i32(a,uint32(bb+x<<2))
if o0!=0{goto cQ
}
be= -1
cR: *_i32(a,uint32(k)+12)=be
hT=be^ -1
*_i32(a,uint32(k)+12)=hT
hU=1
c1=hT&hU|be&bd
c2=x+hU
goto cx
cQ:be=0
goto cR
cz:bg=0
goto cA
cB:bh=0
goto cC
cD:o3= *_i32(a,uint32(ba+x<<2))
if o3!=0{goto cS
}
bi= -1
cT: *_i32(a,uint32(k)+12)=bi
h4=bi^ -1
*_i32(a,uint32(k)+12)=h4
c3=h4|bi&at
c4=x+1
goto cE
cS:bi=0
goto cT
cG:bk=0
goto cH
cI:bl=0
goto cJ
v:pW= *_i32(a,uint32(e)+4)
if pW==0{goto x
}
dH=w
dI=s
dJ=e
dK=f
dL=oK
dN= -1
F=dH
bz=dI
h=dJ
d=dK
G=dL
dM=dN
cU:dO=0
dP= *_i32(a,uint32(d)+4)
dQ=dP-1
pX=int32(*_u8(a,uint32(d)+16))
if pX&4!=0{goto cV
}
if dP==0{goto cW
}
pZ= *_i32(a,uint32(d))
d1= *_i32(a,uint32(pZ+dQ<<2))
jH=0
jI=16
d2=int32(uint32(d1)>>(uint(jI)%32))
if d2!=0{goto cX
}
jJ=jH
cY:if d2!=0{goto cZ
}
d3=d1
c0:d4=int32(uint32(d3)>>8)
if d4!=0{goto c1
}
jK=0
c2:if d4!=0{goto c3
}
d5=d3
c4:d6=int32(uint32(d5)>>4)
if d6!=0{goto c5
}
jL=0
c6:if d6!=0{goto c7
}
d7=d5
c8:d8=int32(uint32(d7)>>2)
if d8!=0{goto c9
}
jM=0
da:if d8!=0{goto db
}
jN=d7
dc:d9=dQ<<5|base.B2i32(d1!=jH)|jJ|jK|jL|jM+base.B2i32(1<uint32(jN))
E:ea=0
eb= *_i32(a,uint32(h)+4)
ec=eb-1
p0=int32(*_u8(a,uint32(h)+16))
if p0&4!=0{goto dd
}
if eb==0{goto de
}
p2= *_i32(a,uint32(h))
en= *_i32(a,uint32(p2+ec<<2))
j6=0
j7=16
eo=int32(uint32(en)>>(uint(j7)%32))
if eo!=0{goto df
}
j8=j6
dg:if eo!=0{goto dh
}
ep=en
di:eq=int32(uint32(ep)>>8)
if eq!=0{goto dj
}
j9=0
dk:if eq!=0{goto dl
}
er=ep
dm:es=int32(uint32(er)>>4)
if es!=0{goto dn
}
ka=0
do:if es!=0{goto dp
}
et=er
dq:eu=int32(uint32(et)>>2)
if eu!=0{goto dr
}
kb=0
ds:if eu!=0{goto dt
}
kc=et
du:ev=ec<<5|base.B2i32(en!=j6)|j8|j9|ka|kb+base.B2i32(1<uint32(kc))
F:if d9==ev{goto dv
}
ew=0
ex= *_i32(a,uint32(d)+4)
ey=ex-1
p7=int32(*_u8(a,uint32(d)+16))
if p7&4!=0{goto dw
}
if ex==0{goto dx
}
p9= *_i32(a,uint32(d))
eJ= *_i32(a,uint32(p9+ey<<2))
kv=0
kw=16
eK=int32(uint32(eJ)>>(uint(kw)%32))
if eK!=0{goto dy
}
kx=kv
dz:if eK!=0{goto dA
}
eL=eJ
dB:eM=int32(uint32(eL)>>8)
if eM!=0{goto dC
}
ky=0
dD:if eM!=0{goto dE
}
eN=eL
dF:eO=int32(uint32(eN)>>4)
if eO!=0{goto dG
}
kz=0
dH:if eO!=0{goto dI
}
eP=eN
dJ:eQ=int32(uint32(eP)>>2)
if eQ!=0{goto dK
}
kA=0
dL:if eQ!=0{goto dM
}
kB=eP
dN:eR=ey<<5|base.B2i32(eJ!=kv)|kx|ky|kz|kA+base.B2i32(1<uint32(kB))
G:eS=0
eT= *_i32(a,uint32(h)+4)
eU=eT-1
qa=int32(*_u8(a,uint32(h)+16))
if qa&4!=0{goto dO
}
if eT==0{goto dP
}
qc= *_i32(a,uint32(h))
e5= *_i32(a,uint32(qc+eU<<2))
kU=0
kV=16
e6=int32(uint32(e5)>>(uint(kV)%32))
if e6!=0{goto dQ
}
kW=kU
dR:if e6!=0{goto dS
}
e7=e5
dT:e8=int32(uint32(e7)>>8)
if e8!=0{goto dU
}
kX=0
dV:if e8!=0{goto dW
}
e9=e7
dX:fa=int32(uint32(e9)>>4)
if fa!=0{goto dY
}
kY=0
dZ:if fa!=0{goto d0
}
fb=e9
d1:fc=int32(uint32(fb)>>2)
if fc!=0{goto d2
}
kZ=0
d3:if fc!=0{goto d4
}
k0=fb
d5:fd=eU<<5|base.B2i32(e5!=kU)|kW|kX|kY|kZ+base.B2i32(1<uint32(k0))
H:if eR==fd+1{goto d6
}
qN=Fn17297(m,g,G,d,h,l3)
a=m.M
qO=m.ExcPending
if qO!=0{goto a
}
if qN==0{c=b
goto b
}
l:ms=0
qP= *_i32(a,uint32(g)+4)
if qP!=1{fC=ms
goto I
}
qQ= *_i32(a,uint32(g))
qR= *_i32(a,uint32(qQ))
if qR!=1{fC=ms
goto I
}
qS= *_i32(a,uint32(g)+12)
fC=base.B2i32(qS==0)
I:if fC!=0{goto d7
}
mt=2
mu= *_i32(a,uint32(g)+4)
if mu==1{goto d8
}
d9:mv=base.B2i32(mt|mu==0)
ea:if mv!=0{goto eb
}
mw=4
mx= *_i32(a,uint32(g)+4)
if mx==1{goto ec
}
ed:my=base.B2i32(mw|mx==0)
ee:if my!=0{goto ef
}
q5= *_i32(a,uint32(g)+4)
if q5==1{goto eg
}
rc=Fn17381(m,d,g,F,l3)
a=m.M
rd=m.ExcPending
if rd!=0{goto a
}
if rc==0{c=b
goto b
}
m:re=Fn17348(m,d,d,bz)
a=m.M
rf=m.ExcPending
if rf!=0{goto a
}
if re==0{c=b
goto b
}
eh:mz=0
rg= *_i32(a,uint32(G)+4)
if base.B2i32(rg==mz)==0{dH=d
dI=F
dJ=G
dK=h
dL=bz
dN=mz-dM
F=dH
bz=dI
h=dJ
d=dK
G=dL
dM=dN
goto cU
}
if dM<=0{b3=h
E=F
goto cl
}
mA=h
b2=F
goto ck
bt:id=0
goto bu
bv:ie= *_i32(a,uint32(l2)+8)
if 0<ie{goto ei
}
iv=c5
ej:if c6!=0{goto ek
}
iw=0
el:dq=iw
goto w
ei:pc= *_i32(a,uint32(l2))
c8=pc
bm=c7
ig=c5
ih=ie
ii=c5
em:if bm!=0{goto en
}
c9= -1
eo:ij=0
ik=16
da= *_i32(a,uint32(c8))
db=int32(uint32(da)>>(uint(ik)%32))
if db!=0{goto ep
}
il=ij
eq:im=0
if db!=0{goto er
}
dc=da
es:dd=int32(uint32(dc)>>8)
if dd!=0{goto et
}
in=im
eu:if dd!=0{goto ev
}
de=dc
ew:df=int32(uint32(de)>>4)
if df!=0{goto ex
}
io=0
ey:if df!=0{goto ez
}
dg=de
eA:dh=int32(uint32(dg)>>2)
if dh!=0{goto eB
}
ip=0
eC:if dh!=0{goto eD
}
iq=dg
eE:if bm!=0{goto eF
}
ir=il|base.B2i32(da!=im)|in|io|ip+base.B2i32(1<uint32(iq))
eG:is=(c9^-1)&32+ig+ir
it=1
iu=ih-it
if iu!=0{c8=c8+4
bm=bm-it
ig=is
ih=iu
ii=c9
goto em
}
iv=is
goto ej
en:c9=ii
goto eo
ep:il=ik
goto eq
er:dc=db
goto es
et:in=8
goto eu
ev:de=dd
goto ew
ex:io=4
goto ey
ez:dg=df
goto eA
eB:ip=2
goto eC
eD:iq=dh
goto eE
eF:ir=ij
goto eG
ek:iw=iv
goto el
bw:dq=0
goto w
bx:iz=iy
goto by
bz:dk=dj
goto bA
bB:iA=8
goto bC
bD:dm=dl
goto bE
bF:iB=4
goto bG
bH:do=dn
goto bI
bJ:iC=2
goto bK
bL:iD=dp
goto bM
bN:pi= *_i32(a,uint32(w)+4)
if pi<=0{goto eH
}
pj= *_i32(a,uint32(w))
pk= *_i32(a,uint32(pj))
iF=pk&1
eI:if iF!=0{goto eJ
}
eK:pn=Fn17386(m,w,w)
a=m.M
po=m.ExcPending
if po!=0{goto a
}
if pn!=0{I=I+1
goto y
}
c=b
goto b
eH:iF=0
goto eI
eJ:pl=Fn17350(m,w,w,l2)
a=m.M
pm=m.ExcPending
if pm!=0{goto a
}
if pl==0{c=b
goto b
}
goto eK
bO:pp=Fn17389(m,e,e,I)
a=m.M
pq=m.ExcPending
if pq!=0{goto a
}
if pp==0{c=b
goto b
}
goto bP
bR:pu= *_i32(a,uint32(s)+4)
if pu<=0{goto eL
}
pv= *_i32(a,uint32(s))
pw= *_i32(a,uint32(pv))
iH=pw&1
eM:if iH!=0{goto eN
}
eO:pz=Fn17386(m,s,s)
a=m.M
pA=m.ExcPending
if pA!=0{goto a
}
if pz!=0{N=N+1
goto bQ
}
c=b
goto b
eL:iH=0
goto eM
eN:px=Fn17350(m,s,s,l2)
a=m.M
py=m.ExcPending
if py!=0{goto a
}
if px==0{c=b
goto b
}
goto eO
bS:pB=Fn17389(m,f,f,N)
a=m.M
pC=m.ExcPending
if pC!=0{goto a
}
if pB==0{c=b
goto b
}
goto bT
bU:iI=e
goto bV
bW:iJ=0
jn=base.B2i32(f==iJ)-base.B2i32(e==iJ)
goto ch
eP:bp= *_i32(a,uint32(e)+4)
pG= *_i32(a,uint32(f)+4)
iV=bp-pG
if iV!=0{O=iV
goto f
}
dA=0
if bp<=dA{O=dA
goto f
}
iW=bp<<2-4
dB=iW+bn
iX=bp+1
dC=bo+iW
eQ:iY= *_i32(a,uint32(dC))
iZ= *_i32(a,uint32(dB))
if iY==iZ{goto eR
}
if uint32(iZ)<uint32(iY){goto eS
}
i2= -1
eT:O=i2
goto f
bX:pF=int32(*_u8(a,uint32(f)+16))
if pF&4==0{goto eP
}
goto bY
bZ:y=Y
goto b0
eR:i0=4
i1=iX-1
if 2<=i1{dB=dB-i0
iX=i1
dC=dC-i0
goto eQ
}
O=dA
goto f
eS:i2=1
goto eT
b3:pH= *_i32(a,uint32(bo+y<<2))
if pH!=0{goto eU
}
br= -1
eV: *_i32(a,uint32(l)+12)=br
i4=br^ -1
*_i32(a,uint32(l)+12)=i4
i5=1
dD=i4&i5|br&bq
dE=y+i5
goto b4
eU:br=0
goto eV
b6:bt=0
goto b7
b8:bu=0
goto b9
ca:pK= *_i32(a,uint32(bn+y<<2))
if pK!=0{goto eW
}
bv= -1
eX: *_i32(a,uint32(l)+12)=bv
jf=bv^ -1
*_i32(a,uint32(l)+12)=jf
dF=jf|bv&aw
dG=y+1
goto cb
eW:bv=0
goto eX
cd:bx=0
goto ce
cf:by=0
goto cg
ci:pN=Fn17350(m,w,w,s)
a=m.M
pO=m.ExcPending
if pO!=0{goto a
}
if pN==0{c=b
goto b
}
pP=Fn17349(m,e,e,f)
a=m.M
pQ=m.ExcPending
if pQ!=0{goto a
}
if pP!=0{goto cj
}
c=b
goto b
cV:jp= *_i32(a,uint32(d)+8)
if 0<jp{goto eY
}
jF=dO
eZ:if dP!=0{goto e0
}
jG=0
e1:d9=jG
goto E
eY:pY= *_i32(a,uint32(d))
dR=pY
bA=dQ
jq=dO
jr=jp
js=dO
e2:if bA!=0{goto e3
}
dS= -1
e4:jt=0
ju=16
dT= *_i32(a,uint32(dR))
dU=int32(uint32(dT)>>(uint(ju)%32))
if dU!=0{goto e5
}
jv=jt
e6:jw=0
if dU!=0{goto e7
}
dV=dT
e8:dW=int32(uint32(dV)>>8)
if dW!=0{goto e9
}
jx=jw
fa:if dW!=0{goto fb
}
dX=dV
fc:dY=int32(uint32(dX)>>4)
if dY!=0{goto fd
}
jy=0
fe:if dY!=0{goto ff
}
dZ=dX
fg:d0=int32(uint32(dZ)>>2)
if d0!=0{goto fh
}
jz=0
fi:if d0!=0{goto fj
}
jA=dZ
fk:if bA!=0{goto fl
}
jB=jv|base.B2i32(dT!=jw)|jx|jy|jz+base.B2i32(1<uint32(jA))
fm:jC=(dS^-1)&32+jq+jB
jD=1
jE=jr-jD
if jE!=0{dR=dR+4
bA=bA-jD
jq=jC
jr=jE
js=dS
goto e2
}
jF=jC
goto eZ
e3:dS=js
goto e4
e5:jv=ju
goto e6
e7:dV=dU
goto e8
e9:jx=8
goto fa
fb:dX=dW
goto fc
fd:jy=4
goto fe
ff:dZ=dY
goto fg
fh:jz=2
goto fi
fj:jA=d0
goto fk
fl:jB=jt
goto fm
e0:jG=jF
goto e1
cW:d9=0
goto E
cX:jJ=jI
goto cY
cZ:d3=d2
goto c0
c1:jK=8
goto c2
c3:d5=d4
goto c4
c5:jL=4
goto c6
c7:d7=d6
goto c8
c9:jM=2
goto da
db:jN=d8
goto dc
dd:jO= *_i32(a,uint32(h)+8)
if 0<jO{goto fn
}
j4=ea
fo:if eb!=0{goto fp
}
j5=0
fq:ev=j5
goto F
fn:p1= *_i32(a,uint32(h))
ed=p1
bB=ec
jP=ea
jQ=jO
jR=ea
fr:if bB!=0{goto fs
}
ee= -1
ft:jS=0
jT=16
ef= *_i32(a,uint32(ed))
eg=int32(uint32(ef)>>(uint(jT)%32))
if eg!=0{goto fu
}
jU=jS
fv:jV=0
if eg!=0{goto fw
}
eh=ef
fx:ei=int32(uint32(eh)>>8)
if ei!=0{goto fy
}
jW=jV
fz:if ei!=0{goto fA
}
ej=eh
fB:ek=int32(uint32(ej)>>4)
if ek!=0{goto fC
}
jX=0
fD:if ek!=0{goto fE
}
el=ej
fF:em=int32(uint32(el)>>2)
if em!=0{goto fG
}
jY=0
fH:if em!=0{goto fI
}
jZ=el
fJ:if bB!=0{goto fK
}
j0=jU|base.B2i32(ef!=jV)|jW|jX|jY+base.B2i32(1<uint32(jZ))
fL:j1=(ee^-1)&32+jP+j0
j2=1
j3=jQ-j2
if j3!=0{ed=ed+4
bB=bB-j2
jP=j1
jQ=j3
jR=ee
goto fr
}
j4=j1
goto fo
fs:ee=jR
goto ft
fu:jU=jT
goto fv
fw:eh=eg
goto fx
fy:jW=8
goto fz
fA:ej=ei
goto fB
fC:jX=4
goto fD
fE:el=ek
goto fF
fG:jY=2
goto fH
fI:jZ=em
goto fJ
fK:j0=jS
goto fL
fp:j5=j4
goto fq
de:ev=0
goto F
df:j8=j7
goto dg
dh:ep=eo
goto di
dj:j9=8
goto dk
dl:er=eq
goto dm
dn:ka=4
goto do
dp:et=es
goto dq
dr:kb=2
goto ds
dt:kc=eu
goto du
dv:p3=Fn17316(m,g,1)
a=m.M
p4=m.ExcPending
if p4!=0{goto a
}
if p3==0{c=b
goto b
}
p5=Fn17351(m,G,d,h)
a=m.M
p6=m.ExcPending
if p6!=0{goto a
}
if p5!=0{goto l
}
c=b
goto b
dw:kd= *_i32(a,uint32(d)+8)
if 0<kd{goto fM
}
kt=ew
fN:if ex!=0{goto fO
}
ku=0
fP:eR=ku
goto G
fM:p8= *_i32(a,uint32(d))
ez=p8
bC=ey
ke=ew
kf=kd
kg=ew
fQ:if bC!=0{goto fR
}
eA= -1
fS:kh=0
ki=16
eB= *_i32(a,uint32(ez))
eC=int32(uint32(eB)>>(uint(ki)%32))
if eC!=0{goto fT
}
kj=kh
fU:kk=0
if eC!=0{goto fV
}
eD=eB
fW:eE=int32(uint32(eD)>>8)
if eE!=0{goto fX
}
kl=kk
fY:if eE!=0{goto fZ
}
eF=eD
f0:eG=int32(uint32(eF)>>4)
if eG!=0{goto f1
}
km=0
f2:if eG!=0{goto f3
}
eH=eF
f4:eI=int32(uint32(eH)>>2)
if eI!=0{goto f5
}
kn=0
f6:if eI!=0{goto f7
}
ko=eH
f8:if bC!=0{goto f9
}
kp=kj|base.B2i32(eB!=kk)|kl|km|kn+base.B2i32(1<uint32(ko))
ga:kq=(eA^-1)&32+ke+kp
kr=1
ks=kf-kr
if ks!=0{ez=ez+4
bC=bC-kr
ke=kq
kf=ks
kg=eA
goto fQ
}
kt=kq
goto fN
fR:eA=kg
goto fS
fT:kj=ki
goto fU
fV:eD=eC
goto fW
fX:kl=8
goto fY
fZ:eF=eE
goto f0
f1:km=4
goto f2
f3:eH=eG
goto f4
f5:kn=2
goto f6
f7:ko=eI
goto f8
f9:kp=kh
goto ga
fO:ku=kt
goto fP
dx:eR=0
goto G
dy:kx=kw
goto dz
dA:eL=eK
goto dB
dC:ky=8
goto dD
dE:eN=eM
goto dF
dG:kz=4
goto dH
dI:eP=eO
goto dJ
dK:kA=2
goto dL
dM:kB=eQ
goto dN
dO:kC= *_i32(a,uint32(h)+8)
if 0<kC{goto gb
}
kS=eS
gc:if eT!=0{goto gd
}
kT=0
ge:fd=kT
goto H
gb:qb= *_i32(a,uint32(h))
eV=qb
bD=eU
kD=eS
kE=kC
kF=eS
gf:if bD!=0{goto gg
}
eW= -1
gh:kG=0
kH=16
eX= *_i32(a,uint32(eV))
eY=int32(uint32(eX)>>(uint(kH)%32))
if eY!=0{goto gi
}
kI=kG
gj:kJ=0
if eY!=0{goto gk
}
eZ=eX
gl:e0=int32(uint32(eZ)>>8)
if e0!=0{goto gm
}
kK=kJ
gn:if e0!=0{goto gp
}
e1=eZ
gq:e2=int32(uint32(e1)>>4)
if e2!=0{goto gr
}
kL=0
gs:if e2!=0{goto gt
}
e3=e1
gu:e4=int32(uint32(e3)>>2)
if e4!=0{goto gv
}
kM=0
gw:if e4!=0{goto gx
}
kN=e3
gy:if bD!=0{goto gz
}
kO=kI|base.B2i32(eX!=kJ)|kK|kL|kM+base.B2i32(1<uint32(kN))
gA:kP=(eW^-1)&32+kD+kO
kQ=1
kR=kE-kQ
if kR!=0{eV=eV+4
bD=bD-kQ
kD=kP
kE=kR
kF=eW
goto gf
}
kS=kP
goto gc
gg:eW=kF
goto gh
gi:kI=kH
goto gj
gk:eZ=eY
goto gl
gm:kK=8
goto gn
gp:e1=e0
goto gq
gr:kL=4
goto gs
gt:e3=e2
goto gu
gv:kM=2
goto gw
gx:kN=e4
goto gy
gz:kO=kG
goto gA
gd:kT=kS
goto ge
dP:fd=0
goto H
dQ:kW=kV
goto dR
dS:e7=e6
goto dT
dU:kX=8
goto dV
dW:e9=e8
goto dX
dY:kY=4
goto dZ
d0:fb=fa
goto d1
d2:kZ=2
goto d3
d4:k0=fc
goto d5
d6:qd=Fn17385(m,D,h)
a=m.M
qe=m.ExcPending
if qe!=0{goto a
}
if qd==0{c=b
goto b
}
fe=0
qf=m.G0
n=qf-16
if D!=0{goto gB
}
k1=fe
gC:if k1==0{goto gD
}
bE= *_i32(a,uint32(D))
bF= *_i32(a,uint32(d))
qg=int32(*_u8(a,uint32(d)+16))
if qg&4==0{goto gE
}
gF:aa= *_i32(a,uint32(d)+4)
ab= *_i32(a,uint32(D)+4)
if aa<ab{goto gG
}
z=ab
gH:if z<=0{bH=fe
goto gI
}
ff=bF
k3=fe
fg=bE
k4=z
gJ:ax= *_i32(a,uint32(ff))
ay= *_i32(a,uint32(fg))
k5=ax^ay
k6=31
fh=(ax-ay^ay|k5^ax)>>(uint(k6)%32)
*_i32(a,uint32(n)+12)=fh
k7= -1
k8=fh^k7
*_i32(a,uint32(n)+12)=k8
fi=(ay^(ax^(ay-ax)|k5))>>(uint(k6)%32)
*_i32(a,uint32(n)+12)=fi
k9=fi^k7
*_i32(a,uint32(n)+12)=k9
la=1
lb=k9&(fh|k3&k8)|fi&la
lc=4
ld=k4-la
if ld!=0{ff=ff+lc
k3=lb
fg=fg+lc
k4=ld
goto gJ
}
bH=lb
gI:if aa<=ab{az=bH
goto J
}
lm=aa-z
if lm&1!=0{goto gK
}
fm=bH
fn=z
gL:if lm==1{az=fm
goto J
}
bJ=bF+fn<<2
lp=aa-fn
lq=fm
gM:qk= *_i32(a,uint32(bJ))
if qk!=0{goto gN
}
bK= -1
gO: *_i32(a,uint32(n)+12)=bK
lr= -1
ls=bK^lr
*_i32(a,uint32(n)+12)=ls
ql= *_i32(a,uint32(bJ+4))
if ql!=0{goto gP
}
bL=lr
gQ: *_i32(a,uint32(n)+12)=bL
lt=bL^ -1
*_i32(a,uint32(n)+12)=lt
lu=1
lv=lt&lu|bL&(ls&lu|lq&bK)
lw=lp-2
if lw!=0{bJ=bJ+8
lp=lw
lq=lv
goto gM
}
az=lv
J:if ab<=aa{P=az
goto h
}
lx=ab-z
if lx&1!=0{goto gR
}
fo=az
fp=z
gS:if lx==1{P=fo
goto h
}
bN=bE+fp<<2
lz=ab-fp
lA=fo
gT:qn= *_i32(a,uint32(bN))
if qn!=0{goto gU
}
bO= -1
gV: *_i32(a,uint32(n)+12)=bO
lB= -1
lC=bO^lB
*_i32(a,uint32(n)+12)=lC
qo= *_i32(a,uint32(bN+4))
if qo!=0{goto gW
}
bP=lB
gX: *_i32(a,uint32(n)+12)=bP
lD=bP^ -1
*_i32(a,uint32(n)+12)=lD
lE=lD|bP&(lC|lA&bO)
lF=lz-2
if lF!=0{bN=bN+8
lz=lF
lA=lE
goto gT
}
P=lE
h:lG=P
gY:if lG<0{goto gZ
}
qt=Fn17351(m,G,d,D)
a=m.M
qu=m.ExcPending
if qu!=0{goto a
}
if qt==0{c=b
goto b
}
qv=Fn17348(m,g,D,h)
a=m.M
qw=m.ExcPending
if qw!=0{goto a
}
if qv==0{c=b
goto b
}
fq=0
qx=m.G0
o=qx-16
if g!=0{goto g0
}
lH=fq
g1:if lH==0{goto g2
}
bQ= *_i32(a,uint32(g))
bR= *_i32(a,uint32(d))
qy=int32(*_u8(a,uint32(d)+16))
if qy&4==0{goto g3
}
g4:ac= *_i32(a,uint32(d)+4)
ad= *_i32(a,uint32(g)+4)
if ac<ad{goto g5
}
A=ad
g6:if A<=0{bT=fq
goto g7
}
fr=bR
lJ=fq
fs=bQ
lK=A
g8:aA= *_i32(a,uint32(fr))
aB= *_i32(a,uint32(fs))
lL=aA^aB
lM=31
ft=(aA-aB^aB|lL^aA)>>(uint(lM)%32)
*_i32(a,uint32(o)+12)=ft
lN= -1
lO=ft^lN
*_i32(a,uint32(o)+12)=lO
fu=(aB^(aA^(aB-aA)|lL))>>(uint(lM)%32)
*_i32(a,uint32(o)+12)=fu
lP=fu^lN
*_i32(a,uint32(o)+12)=lP
lQ=1
lR=lP&(ft|lJ&lO)|fu&lQ
lS=4
lT=lK-lQ
if lT!=0{fr=fr+lS
lJ=lR
fs=fs+lS
lK=lT
goto g8
}
bT=lR
g7:if ac<=ad{aC=bT
goto K
}
l7=ac-A
if l7&1!=0{goto g9
}
fy=bT
fz=A
ha:if l7==1{aC=fy
goto K
}
bV=bR+fz<<2
ma=ac-fz
mb=fy
hb:qC= *_i32(a,uint32(bV))
if qC!=0{goto hc
}
bW= -1
hd: *_i32(a,uint32(o)+12)=bW
mc= -1
md=bW^mc
*_i32(a,uint32(o)+12)=md
qD= *_i32(a,uint32(bV+4))
if qD!=0{goto he
}
bX=mc
hf: *_i32(a,uint32(o)+12)=bX
me=bX^ -1
*_i32(a,uint32(o)+12)=me
mf=1
mg=me&mf|bX&(md&mf|mb&bW)
mh=ma-2
if mh!=0{bV=bV+8
ma=mh
mb=mg
goto hb
}
aC=mg
K:if ad<=ac{Q=aC
goto i
}
mi=ad-A
if mi&1!=0{goto hg
}
fA=aC
fB=A
hh:if mi==1{Q=fA
goto i
}
bZ=bQ+fB<<2
mk=ad-fB
ml=fA
hi:qF= *_i32(a,uint32(bZ))
if qF!=0{goto hj
}
b0= -1
hk: *_i32(a,uint32(o)+12)=b0
mm= -1
mn=b0^mm
*_i32(a,uint32(o)+12)=mn
qG= *_i32(a,uint32(bZ+4))
if qG!=0{goto hl
}
b1=mm
hm: *_i32(a,uint32(o)+12)=b1
mo=b1^ -1
*_i32(a,uint32(o)+12)=mo
mp=mo|b1&(mn|ml&b0)
mq=mk-2
if mq!=0{bZ=bZ+8
mk=mq
ml=mp
goto hi
}
Q=mp
i:mr=Q
hn:if mr<0{goto ho
}
qJ=Fn17316(m,g,3)
a=m.M
qK=m.ExcPending
if qK!=0{goto a
}
if qJ==0{c=b
goto b
}
qL=Fn17351(m,G,G,h)
a=m.M
qM=m.ExcPending
if qM!=0{goto a
}
if qL!=0{goto l
}
c=b
goto b
gB:k1=d
goto gC
gD:k2=0
lG=base.B2i32(D==k2)-base.B2i32(d==k2)
goto gY
hp:bG= *_i32(a,uint32(d)+4)
qi= *_i32(a,uint32(D)+4)
le=bG-qi
if le!=0{P=le
goto h
}
fj=0
if bG<=fj{P=fj
goto h
}
lf=bG<<2-4
fk=lf+bE
lg=bG+1
fl=bF+lf
hq:lh= *_i32(a,uint32(fl))
li= *_i32(a,uint32(fk))
if lh==li{goto hr
}
if uint32(li)<uint32(lh){goto hs
}
ll= -1
ht:P=ll
goto h
gE:qh=int32(*_u8(a,uint32(D)+16))
if qh&4==0{goto hp
}
goto gF
gG:z=aa
goto gH
hr:lj=4
lk=lg-1
if 2<=lk{fk=fk-lj
lg=lk
fl=fl-lj
goto hq
}
P=fj
goto h
hs:ll=1
goto ht
gK:qj= *_i32(a,uint32(bF+z<<2))
if qj!=0{goto hu
}
bI= -1
hv: *_i32(a,uint32(n)+12)=bI
ln=bI^ -1
*_i32(a,uint32(n)+12)=ln
lo=1
fm=ln&lo|bI&bH
fn=z+lo
goto gL
hu:bI=0
goto hv
gN:bK=0
goto gO
gP:bL=0
goto gQ
gR:qm= *_i32(a,uint32(bE+z<<2))
if qm!=0{goto hw
}
bM= -1
hx: *_i32(a,uint32(n)+12)=bM
ly=bM^ -1
*_i32(a,uint32(n)+12)=ly
fo=ly|bM&az
fp=z+1
goto gS
hw:bM=0
goto hx
gU:bO=0
goto gV
gW:bP=0
goto gX
gZ:qp=Fn17316(m,g,1)
a=m.M
qq=m.ExcPending
if qq!=0{goto a
}
if qp==0{c=b
goto b
}
qr=Fn17351(m,G,d,h)
a=m.M
qs=m.ExcPending
if qs!=0{goto a
}
if qr!=0{goto l
}
c=b
goto b
g0:lH=d
goto g1
g2:lI=0
mr=base.B2i32(g==lI)-base.B2i32(d==lI)
goto hn
hy:bS= *_i32(a,uint32(d)+4)
qA= *_i32(a,uint32(g)+4)
lU=bS-qA
if lU!=0{Q=lU
goto i
}
fv=0
if bS<=fv{Q=fv
goto i
}
lV=bS<<2-4
fw=lV+bQ
lW=bS+1
fx=bR+lV
hz:lX= *_i32(a,uint32(fx))
lY= *_i32(a,uint32(fw))
if lX==lY{goto hA
}
if uint32(lY)<uint32(lX){goto hB
}
l6= -1
hC:Q=l6
goto i
g3:qz=int32(*_u8(a,uint32(g)+16))
if qz&4==0{goto hy
}
goto g4
g5:A=ac
goto g6
hA:lZ=4
l5=lW-1
if 2<=l5{fw=fw-lZ
lW=l5
fx=fx-lZ
goto hz
}
Q=fv
goto i
hB:l6=1
goto hC
g9:qB= *_i32(a,uint32(bR+A<<2))
if qB!=0{goto hD
}
bU= -1
hE: *_i32(a,uint32(o)+12)=bU
l8=bU^ -1
*_i32(a,uint32(o)+12)=l8
l9=1
fy=l8&l9|bU&bT
fz=A+l9
goto ha
hD:bU=0
goto hE
hc:bW=0
goto hd
he:bX=0
goto hf
hg:qE= *_i32(a,uint32(bQ+A<<2))
if qE!=0{goto hF
}
bY= -1
hG: *_i32(a,uint32(o)+12)=bY
mj=bY^ -1
*_i32(a,uint32(o)+12)=mj
fA=mj|bY&aC
fB=A+1
goto hh
hF:bY=0
goto hG
hj:b0=0
goto hk
hl:b1=0
goto hm
ho:qH=Fn17316(m,g,2)
a=m.M
qI=m.ExcPending
if qI!=0{goto a
}
if qH!=0{goto l
}
c=b
goto b
d7:qT=Fn17348(m,d,F,bz)
a=m.M
qU=m.ExcPending
if qU!=0{goto a
}
if qT!=0{goto eh
}
c=b
goto b
hH:qX= *_i32(a,uint32(g)+12)
mv=base.B2i32(qX==0)
goto ea
d8:qV= *_i32(a,uint32(g))
qW= *_i32(a,uint32(qV))
if qW==mt{goto hH
}
goto d9
eb:qY=Fn17385(m,d,F)
a=m.M
qZ=m.ExcPending
if qZ!=0{goto a
}
if qY!=0{goto m
}
c=b
goto b
hI:q2= *_i32(a,uint32(g)+12)
my=base.B2i32(q2==0)
goto ee
ec:q0= *_i32(a,uint32(g))
q1= *_i32(a,uint32(q0))
if q1==mw{goto hI
}
goto ed
ef:q3=Fn17387(m,d,F,2)
a=m.M
q4=m.ExcPending
if q4!=0{goto a
}
if q3!=0{goto m
}
c=b
goto b
eg:q6=Fn17312(m,d,F)
a=m.M
q7=m.ExcPending
if q7!=0{goto a
}
if q6==0{c=b
goto b
}
q8= *_i32(a,uint32(g))
q9= *_i32(a,uint32(q8))
ra=Fn17399(m,d,q9)
a=m.M
rb=m.ExcPending
if rb!=0{goto a
}
if ra!=0{goto m
}
c=b
goto b
cm:rn= *_i32(a,uint32(E)+12)
if rn!=0{goto L
}
fE=0
ro=m.G0
p=ro-16
if l2!=0{goto hJ
}
mC=fE
hK:if mC==0{goto hL
}
b4= *_i32(a,uint32(l2))
b5= *_i32(a,uint32(E))
rp=int32(*_u8(a,uint32(E)+16))
if rp&4==0{goto hM
}
hN:ae= *_i32(a,uint32(E)+4)
af= *_i32(a,uint32(l2)+4)
if ae<af{goto hO
}
B=af
hP:if B<=0{b7=fE
goto hQ
}
fF=b5
mE=fE
fG=b4
mF=B
hR:aD= *_i32(a,uint32(fF))
aE= *_i32(a,uint32(fG))
mG=aD^aE
mH=31
fH=(aD-aE^aE|mG^aD)>>(uint(mH)%32)
*_i32(a,uint32(p)+12)=fH
mI= -1
mJ=fH^mI
*_i32(a,uint32(p)+12)=mJ
fI=(aE^(aD^(aE-aD)|mG))>>(uint(mH)%32)
*_i32(a,uint32(p)+12)=fI
mK=fI^mI
*_i32(a,uint32(p)+12)=mK
mL=1
mM=mK&(fH|mE&mJ)|fI&mL
mN=4
mO=mF-mL
if mO!=0{fF=fF+mN
mE=mM
fG=fG+mN
mF=mO
goto hR
}
b7=mM
hQ:if ae<=af{aF=b7
goto M
}
mX=ae-B
if mX&1!=0{goto hS
}
fM=b7
fN=B
hT:if mX==1{aF=fM
goto M
}
b9=b5+fN<<2
m0=ae-fN
m1=fM
hU:rt= *_i32(a,uint32(b9))
if rt!=0{goto hV
}
ca= -1
hW: *_i32(a,uint32(p)+12)=ca
m2= -1
m3=ca^m2
*_i32(a,uint32(p)+12)=m3
ru= *_i32(a,uint32(b9+4))
if ru!=0{goto hX
}
cb=m2
hY: *_i32(a,uint32(p)+12)=cb
m4=cb^ -1
*_i32(a,uint32(p)+12)=m4
m5=1
m6=m4&m5|cb&(m3&m5|m1&ca)
m7=m0-2
if m7!=0{b9=b9+8
m0=m7
m1=m6
goto hU
}
aF=m6
M:if af<=ae{R=aF
goto j
}
m8=af-B
if m8&1!=0{goto hZ
}
fO=aF
fP=B
h0:if m8==1{R=fO
goto j
}
cd=b4+fP<<2
na=af-fP
nb=fO
h1:rw= *_i32(a,uint32(cd))
if rw!=0{goto h2
}
ce= -1
h3: *_i32(a,uint32(p)+12)=ce
nc= -1
nd=ce^nc
*_i32(a,uint32(p)+12)=nd
rx= *_i32(a,uint32(cd+4))
if rx!=0{goto h4
}
cf=nc
h5: *_i32(a,uint32(p)+12)=cf
ne=cf^ -1
*_i32(a,uint32(p)+12)=ne
nf=ne|cf&(nd|nb&ce)
ng=na-2
if ng!=0{cd=cd+8
na=ng
nb=nf
goto h1
}
R=nf
j:nh=R
h6:if 0<=nh{goto L
}
ry=Fn17312(m,b,E)
a=m.M
rz=m.ExcPending
if rz!=0{goto a
}
if ry==0{c=b
goto b
}
ag=b
ah=q
goto k
L:rA=Fn17352(m,b,E,l2,l3)
a=m.M
rB=m.ExcPending
if rB!=0{goto a
}
if rA==0{c=b
goto b
}
ag=b
ah=q
goto k
hJ:mC=E
goto hK
hL:mD=0
nh=base.B2i32(l2==mD)-base.B2i32(E==mD)
goto h6
h7:b6= *_i32(a,uint32(E)+4)
rr= *_i32(a,uint32(l2)+4)
mP=b6-rr
if mP!=0{R=mP
goto j
}
fJ=0
if b6<=fJ{R=fJ
goto j
}
mQ=b6<<2-4
fK=mQ+b4
mR=b6+1
fL=b5+mQ
h8:mS= *_i32(a,uint32(fL))
mT= *_i32(a,uint32(fK))
if mS==mT{goto h9
}
if uint32(mT)<uint32(mS){goto ia
}
mW= -1
ib:R=mW
goto j
hM:rq=int32(*_u8(a,uint32(l2)+16))
if rq&4==0{goto h7
}
goto hN
hO:B=ae
goto hP
h9:mU=4
mV=mR-1
if 2<=mV{fK=fK-mU
mR=mV
fL=fL-mU
goto h8
}
R=fJ
goto j
ia:mW=1
goto ib
hS:rs= *_i32(a,uint32(b5+B<<2))
if rs!=0{goto ic
}
b8= -1
id: *_i32(a,uint32(p)+12)=b8
mY=b8^ -1
*_i32(a,uint32(p)+12)=mY
mZ=1
fM=mY&mZ|b8&b7
fN=B+mZ
goto hT
ic:b8=0
goto id
hV:ca=0
goto hW
hX:cb=0
goto hY
hZ:rv= *_i32(a,uint32(b4+B<<2))
if rv!=0{goto ie
}
cc= -1
ig: *_i32(a,uint32(p)+12)=cc
m9=cc^ -1
*_i32(a,uint32(p)+12)=m9
fO=m9|cc&aF
fP=B+1
goto h0
ie:cc=0
goto ig
h2:ce=0
goto h3
h4:cf=0
goto h5
aa:nj= *_i32(a,uint32(l3)+36)
if nj!=0{goto ih
}
rD= *_i32(a,uint32(l3)+24)
nk=rD-1
*_i32(a,uint32(l3)+24)=nk
fQ= *_i32(a,uint32(l3)+32)
rE= *_i32(a,uint32(l3)+20)
cg= *_i32(a,uint32(rE+nk<<2))
if uint32(fQ)<=uint32(cg){goto N
}
nl= *_i32(a,uint32(l3)+12)
ch=fQ-cg
*_i32(a,uint32(l3)+12)=nl-ch
fR=1
fS=(nl-fR)&15
if ch&fR==0{fT=ch
fU=fS
goto O
}
nm=1
nn=ch-nm
if fS!=0{fT=nn
fU=fS-nm
goto O
}
rF= *_i32(a,uint32(l3)+4)
rG= *_i32(a,uint32(rF)+320)
*_i32(a,uint32(l3)+4)=rG
fT=nn
fU=15
O:if fQ==cg+fR{goto N
}
fV=fU
no=fT
ii:if fV==0{goto ij
}
fW=fV-1
ik:if fW!=0{goto il
}
rJ= *_i32(a,uint32(l3)+4)
rK= *_i32(a,uint32(rJ)+320)
*_i32(a,uint32(l3)+4)=rK
np=15
im:nq=no-2
if nq!=0{fV=np
no=nq
goto ii
}
N: *_i32(a,uint32(l3)+40)=0
*_i32(a,uint32(l3)+32)=cg
goto o
ih: *_i32(a,uint32(l3)+36)=nj-1
goto o
ij:rH= *_i32(a,uint32(l3)+4)
rI= *_i32(a,uint32(rH)+320)
*_i32(a,uint32(l3)+4)=rI
fW=15
goto ik
il:np=fW-1
goto im
}
func Fn17466(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var e,U,b,d,p,V,W,s,t,X,u,B,C,Y,v,D int32
var E,w,Z,aa,ab,F,G,o,f,H,ac,ad,q,ae,af,ag int32
var r,ah,i,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,g,I,J,K,aF,L int32
var N,j,aG,aH,aI,aJ,x,O,aK,aL,P,aM,aN,aO,aP,aQ int32
var aR,aS,aT,aU,y,Q,R,z,aV,aW,aX,aY,A,aZ,a0,a1 int32
var a2,S,a3,a4,a5,a6,n,a7,T,h,k,l,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,c int32
_=aX
e=0
U=m.G0
b=U-256
m.G0=b
if l3&2048!=0{goto j
}
d=9843598
k:if l3&1024!=0{goto l
}
p=9510356
m:if l2==0{goto g
}
if l3&64==0{goto g
}
V=Fn19282(m,l8,b+192,32,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<=0{c=e
goto b
}
s=e
n:t=b+192+s
X=int32(*_u8(a,uint32(t)))
u=X&15
if uint32(u)<10{goto o
}
B=u+55
p: *_u8(a,uint32(t))=uint8(B)
C=t+1
Y=int32(*_u8(a,uint32(C)))
v=Y&15
if uint32(v)<10{goto q
}
D=v+55
r: *_u8(a,uint32(C))=uint8(D)
E=s+2
if E!=32{s=E
goto n
}
*_i32(a,uint32(b)+96)=d
w=0
*_u8(a,uint32(b)+224)=uint8(w)
*_i32(a,uint32(b)+100)=p
Z=Fn17237(m,l0,9596623,b+96)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<0{c=w
goto b
}
if l6==0{goto s
}
ab= *_i32(a,uint32(l6))
F=ab
t:if 0<F{goto u
}
v: *_i32(a,uint32(b+88))=d
*_i32(a,uint32(b+80))=d
*_i32(a,uint32(b)+76)=d
*_i32(a,uint32(b)+72)=d
*_i32(a,uint32(b)+68)=d
N=b+192
*_i32(a,uint32(b+84))=N
*_i32(a,uint32(b)+64)=N
j=0
aG=Fn17237(m,l0,8606286,b- -64)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<0{c=j
goto b
}
*_i32(a,uint32(b)+252)=l1
if l3&32832!=64{goto w
}
x= *_i32(a,uint32(l7)+16)
if x!=0{goto x
}
y:Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9131723,378,9143176)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
P=0
Fn17930(m,13,202,P,P)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c=j
b:m.G0=b+256
return c
j:d=9836296
goto k
l:p=9510375
goto m
g:n=8783778
switch l4-22{case 0:goto z
case 1:h=n
k=9144649
l=e
goto d
default:}
if l4==786{goto A
}
if l4!=1059{goto B
}
h=n
k=9144664
l=e
d: *_i32(a,uint32(b)+184)=d
*_i32(a,uint32(b)+180)=h
*_i32(a,uint32(b)+176)=d
a8=Fn17237(m,l0,8611009,b+176)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8<0{c=e
goto b
}
*_i32(a,uint32(b)+160)=p
ba=Fn17237(m,l0,9359298,b+160)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba<0{c=e
goto b
}
if l==0{goto C
}
h: *_i32(a,uint32(b)+140)=d
*_i32(a,uint32(b)+136)=d
*_i32(a,uint32(b)+132)=d
*_i32(a,uint32(b)+128)=h
be=Fn17237(m,l0,8606197,b+128)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<0{c=e
goto b
}
bg=Fn17465(m,l0,l1,l2,l3,l7)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{c=e
goto b
}
*_i32(a,uint32(b)+112)=d
bi=Fn17237(m,l0,8635152,b+112)
a=m.M
bj=m.ExcPending
if bj==0{c=base.B2i32(0<=bi)
goto b
}
a:return 0
o:B=u|48
goto p
q:D=v|48
goto r
s:F= -1
goto t
u:G=0
o=G
f=G
H=w
D:if H!=0{goto E
}
F:q=0
if l6==q{r=q
goto e
}
if o<0{r=q
goto e
}
ae= *_i32(a,uint32(l6))
if ae<=o{r=q
goto e
}
af= *_i32(a,uint32(l6)+4)
ag= *_i32(a,uint32(af+o<<2))
r=ag
e:ah= *_i32(a,uint32(r))
i=Fn19065(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if i<=808{goto G
}
switch i-982{case 0:goto H
case 1:goto I
default:}
switch i-1100{case 0:goto J
case 1:goto K
default:}
if i==809{goto L
}
M:if f!=0{goto N
}
aB=Fn17213(m,l0,8707918)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB<0{c=0
goto b
}
g=1
c:I=g
J=1
O:K=o+1
if l6==0{goto P
}
aF= *_i32(a,uint32(l6))
L=aF
Q:if K<L{o=K
f=I
H=J
goto D
}
goto v
E:ac=Fn17213(m,l0,9510910)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<0{c=0
goto b
}
goto F
L:aD=Fn17213(m,l0,9390050)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD<0{c=0
goto b
}
g=f
goto c
I:az=Fn17213(m,l0,9409966)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<=az{g=f
goto c
}
c=0
goto b
H:ax=Fn17213(m,l0,9380818)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if 0<=ax{g=f
goto c
}
c=0
goto b
R:av=Fn17213(m,l0,9409746)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if 0<=av{g=f
goto c
}
c=0
goto b
S:at=Fn17213(m,l0,9392418)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if 0<=at{g=f
goto c
}
c=0
goto b
T:ar=Fn17213(m,l0,9380490)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if 0<=ar{g=f
goto c
}
c=0
goto b
U:ap=Fn17213(m,l0,9384801)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<=ap{g=f
goto c
}
c=0
goto b
G:switch i-672{case 0:goto T
case 1:goto S
case 2:goto R
default:}
if i==4{goto U
}
if i!=64{goto M
}
aj=Fn17213(m,l0,9419206)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 0<=aj{g=f
goto c
}
c=0
goto b
K:an=Fn17213(m,l0,9380474)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if 0<=an{g=f
goto c
}
c=0
goto b
J:al=Fn17213(m,l0,9369161)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<=al{g=f
goto c
}
c=0
goto b
N:I=1
J=0
goto O
P:L= -1
goto Q
f:if A==0{c=j
goto b
}
*_i32(a,uint32(b)+56)=d
*_i32(a,uint32(b)+48)=d
*_i32(a,uint32(b)+52)=b+192
aZ=Fn17237(m,l0,8606344,b+48)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ<0{c=j
goto b
}
*_i32(a,uint32(b+32))=d
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=p
a1=Fn17237(m,l0,8606414,b+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1<0{c=j
goto b
}
S=0
a3=Fn17465(m,l0,l1,S,S,l7)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{c=j
goto b
}
*_i32(a,uint32(b)+12)=d
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+4)=b+192
a5=Fn17237(m,l0,8606269,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=base.B2i32(0<=a5)
goto b
w:aI=Fn17464(m,l2,l0,l3)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
A=aI
goto f
V: *_i64(a,uint32(b)+244)=0
*_i32(a,uint32(b)+240)=l0
aN=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,12,b+252,l7,b+240)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN<=0{c=j
goto b
}
aP= *_i32(a,uint32(b)+244)
aQ=Fn17464(m,l2,aP,l3)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(x)+16)
aT=m.T0[aS].(func(*base.Module,int32,int32,int32,int32)int32)(m,13,b+252,l7,b+240)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if 0<aT{goto W
}
y=0
X:Q= *_i32(a,uint32(b)+244)
if Q==l0{A=y
goto f
}
R=Q
Y:z=Fn17221(m,R)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(b)+244)
aX=Fn17198(m,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+244)=z
if l0!=z{R=z
goto Y
}
A=y
goto f
x:O= *_i32(a,uint32(x)+16)
if O!=0{goto V
}
goto y
W:y=aQ
goto X
B:h=n
k=0
l=1
goto d
A:h=8391947
k=9144633
l=e
goto d
z:if l5==204{goto Z
}
if l6==0{goto i
}
if l6==0{goto aa
}
a7= *_i32(a,uint32(l6))
T=a7
ab:if T<=0{goto i
}
h=n
k=9144712
l=e
goto d
Z:h=n
k=8475400
l=e
goto d
i:h=n
k=8407844
l=e
goto d
aa:T= -1
goto ab
C: *_i32(a,uint32(b)+144)=k
bc=Fn17237(m,l0,9359094,b+144)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc<0{c=e
goto b
}
goto h
goto h
}
func Fn17467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,aP,c,b,aQ,aR,aS,aq,aT,O,aU,y,aV,aW,aX,h int32
var z,aY,aZ,a0,P,a1,a2,ar,a3,Q,a4,R,A,a5,a6,a7 int32
var p,B,a8,a9,ba,as,bb,q,at,r,i,bc,au,bd,av,S int32
var aw,T,g,C,U,s,be,bf,ax,ay,V,j,W,t,az,X int32
var aA,aB,D,E,aC,aD,bg,aE,bh,bi,aF,Y,bj,aG,bk,bl int32
var Z,bm,bn,u,aH,aa,ab,aI,aJ,F,aK,ac,G,bo,bp,ad int32
var bq,aL,br,bs,bt,bu,k,ae,bv,bw,v,H,I,J,aM,bx int32
var l,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,aN,bI,bJ,bK,af int32
var bL,K,d,ag,bM,bN,aO,bO,bP,ah,bQ,bR,ai,bS,bT,bU int32
var w,e,bV,bW,bX,aj,bY,bZ,b0,x,ak,b1,L,b2,b3,b4 int32
var n,al,b5,b6,b7,am,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch int32
var ci,an,cj,ck,cl,ao,cm,cn,N,co,cp,cq,ap,cr,cs,ct int32
var cu,f int32
_,_,_,_=bk,br,by,cr
o=0
aP=m.G0
c=aP-1056
m.G0=c
if l1!=0{goto r
}
s:b=Fn17468(m,l0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if b==0{goto t
}
*_i64(a,uint32(c)+36)=0
*_i32(a,uint32(c)+32)=8916628
O=Fn19446(m,b,c+32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
y=0
if b==y{h=y
goto f
}
if O<0{h=y
goto f
}
aV= *_i32(a,uint32(b))
if aV<=O{h=y
goto f
}
aW= *_i32(a,uint32(b)+4)
aX= *_i32(a,uint32(aW+O<<2))
h=aX
f:if h!=0{goto u
}
v:if b!=0{goto w
}
x:Fn19451(m,b,11071)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17928(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn17929(m,9131723,439,8430767)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
P=0
Fn17930(m,13,209,P,P)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
f=P
b:m.G0=c+1056
return f
r: *_i32(a,uint32(l1))=0
goto s
a:return 0
t:Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9131723,432,8430767)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aq=0
Fn17930(m,13,207,aq,aq)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=o
goto b
y:a2=Fn37990(m,z,9056839)
a=m.M
if a2==0{goto z
}
bA=Fn37990(m,z,8931297)
a=m.M
if bA==0{goto n
}
bB=Fn37990(m,z,8931274)
a=m.M
if bB==0{goto n
}
Fn17928(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
Fn17929(m,9131723,508,8430767)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(h)+4)
*_i32(a,uint32(c)+16)=bE
Fn17930(m,13,205,8627028,c+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if b!=0{goto A
}
B:Fn19451(m,b,11071)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
f=0
goto b
u:z= *_i32(a,uint32(h)+4)
if z!=0{goto y
}
goto v
w: *_i32(a,uint32(b)+24)=11070
goto x
g:if b!=0{goto C
}
D:Fn19451(m,b,11071)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if ag==0{goto E
}
F:Fn17928(m)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn17929(m,9131723,456,8430767)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
ah=0
Fn17930(m,13,210,ah,ah)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn19451(m,d,11073)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
f=ah
goto b
d:d=i
ag=K
goto g
z:ar=0
*_i32(a,uint32(c)+36)=ar
*_i32(a,uint32(c)+32)=8405706
a3= *_i32(a,uint32(h)+8)
Q=Fn19446(m,a3,c+32)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
R= *_i32(a,uint32(h)+8)
A=0
if R==A{p=A
goto h
}
if Q<0{p=A
goto h
}
a5= *_i32(a,uint32(R))
if a5<=Q{p=A
goto h
}
a6= *_i32(a,uint32(R)+4)
a7= *_i32(a,uint32(a6+Q<<2))
p=a7
h:if p!=0{goto G
}
H:if b!=0{goto I
}
J:Fn19451(m,b,11071)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9131723,450,8430767)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
as=0
Fn17930(m,13,211,as,as)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
f=ar
goto b
K:q=1
at=0
r=Fn37997(m,B)
a=m.M
if 1024<uint32(r){d=at
ag=q
goto g
}
i=Fn19435(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if i!=0{goto L
}
M:if i==0{d=at
ag=q
goto g
}
au=Fn17215(m,l0,c+32)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if au<=0{l=o
goto c
}
av=2
S=c+32|av
aw=S+r
T=au
g=o
C=o
U=1
s=o
N:if uint32(T)<uint32(r+av){goto e
}
be=int32(*_u8(a,uint32(c)+32))
if be!=45{goto e
}
bf=int32(*_u8(a,uint32(c)+33))
if bf!=45{goto e
}
if r==0{goto O
}
ax=int32(*_u8(a,uint32(S)))
if ax==0{goto P
}
ay=1
V=S+ay
j=B
W=r-ay
t=ax
Q:az=int32(*_u8(a,uint32(j)))
if t!=az{D=j
E=t
goto i
}
if az==0{D=j
E=t
goto i
}
if W==0{D=j
E=t
goto i
}
X=1
aA=j+X
aB=int32(*_u8(a,uint32(V)))
if aB!=0{V=V+X
j=aA
W=W-X
t=aB
goto Q
}
D=aA
E=0
i:aC=D
aD=E
R:bg=int32(*_u8(a,uint32(aC)))
aE=aD-bg
S:if aE!=0{goto e
}
bh=int32(*_u8(a,uint32(aw)))
if bh==45{goto T
}
U:aF=1
v=g
H=C
I=aF
J=s+aF
j:aM=Fn17215(m,l0,c+32)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if 0<aM{T=aM
g=v
C=H
U=I
s=J
goto N
}
l=v
c:by=Fn17198(m,l)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
K=q
goto d
G:B= *_i32(a,uint32(p)+4)
if B!=0{goto K
}
goto H
I: *_i32(a,uint32(b)+24)=11070
goto J
L: *_i32(a,uint32(i)+24)=11072
goto M
e:if s&255==0{goto V
}
u=T
aH=0
W:aa=1
ab=int32(*_u8(a,uint32(c+31+u)))
if ab==10{F=aa
goto k
}
if aH!=0{goto X
}
aI=0
if ab==13{F=aI
goto k
}
aJ=aI
Y:ac=aJ
G=u
Z:if U!=0{goto aa
}
if C==0{k=g
goto l
}
bt=Fn17213(m,g,9836296)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if 0<=bt{k=g
goto l
}
l=g
goto c
O:aE=0
goto S
P:aC=B
aD=0
goto R
ab:if g==0{goto ac
}
Z=g
ad:bm=Fn19448(m,i,Z)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{l=Z
goto c
}
K=0
goto d
T:bi=int32(*_u8(a,uint32(aw)+1))
if bi==45{goto ab
}
goto U
ac:Y=Fn17197(m,24127388)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if Y==0{K=q
goto d
}
aG=0
bk=Fn17205(m,Y,130,aG,aG)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Z=Y
goto ad
V:v=g
H=C
I=U
J=0
goto j
ae:ac=F
G=0
goto Z
k:aK=1
if aK<u{u=u-aK
aH=F
goto W
}
goto ae
X:if ab==13{F=aa
goto k
}
aJ=aa
goto Y
l:ae=0
if G==ae{goto af
}
bv=Fn17210(m,k,c+32,G)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=G{l=k
goto c
}
v=k
H=ac
I=ae
J=s
goto j
aa:if g!=0{goto ag
}
ah:ad=Fn17197(m,24127388)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if ad==0{K=q
goto d
}
aL=0
br=Fn17205(m,ad,130,aL,aL)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
k=ad
goto l
ag:bo=Fn19448(m,i,g)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{l=g
goto c
}
goto ah
af:v=k
H=ac
I=ae
J=s
goto j
n:if b!=0{goto ai
}
aj:Fn19451(m,b,11071)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aN=Fn17470(m,l0,l2,l3,l4,l5)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if aN!=0{f=aN
goto b
}
Fn17928(m)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
Fn17929(m,9131723,517,8430767)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
af=0
Fn17930(m,13,203,af,af)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
f=af
goto b
A: *_i32(a,uint32(b)+24)=11070
goto B
ai: *_i32(a,uint32(b)+24)=11070
goto aj
C: *_i32(a,uint32(b)+24)=11070
goto D
ak:ai=0
if d==ai{w=ai
goto o
}
bS= *_i32(a,uint32(d))
if bS<=1{w=ai
goto o
}
bT= *_i32(a,uint32(d)+4)
bU= *_i32(a,uint32(bT+4))
w=bU
o:e=Fn17468(m,w)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if e==0{goto al
}
b0=m.G0
x=b0-16
m.G0=x
*_i64(a,uint32(x)+8)=0
*_i32(a,uint32(x)+4)=8916628
ak=Fn19446(m,e,x+4)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
L=0
if e==L{n=L
goto m
}
if ak<0{n=L
goto m
}
b2= *_i32(a,uint32(e))
if b2<=ak{n=L
goto m
}
b3= *_i32(a,uint32(e)+4)
b4= *_i32(a,uint32(b3+ak<<2))
n=b4
m:m.G0=x+16
if n!=0{goto am
}
an:if e!=0{goto ao
}
ap:Fn19451(m,e,11071)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn17928(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn17929(m,9131723,475,8430767)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
am=0
Fn17930(m,13,212,am,am)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn19451(m,d,11073)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
f=am
goto b
E:if d==0{goto aq
}
bN= *_i32(a,uint32(d))
aO=bN
ar:if aO==2{goto ak
}
goto F
aq:aO= -1
goto ar
al:Fn17928(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17929(m,9131723,465,8430767)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
aj=0
Fn17930(m,13,208,aj,aj)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn19451(m,d,11073)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
f=aj
goto b
as:ca=Fn37990(m,al,8909222)
a=m.M
if ca==0{goto p
}
cb=Fn37990(m,al,8909194)
a=m.M
if cb==0{goto p
}
Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9131723,481,8430767)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce= *_i32(a,uint32(n)+4)
*_i32(a,uint32(c))=ce
Fn17930(m,13,213,8627028,c)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if e!=0{goto at
}
au:Fn19451(m,e,11071)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
Fn19451(m,d,11073)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
f=0
goto b
am:al= *_i32(a,uint32(n)+4)
if al!=0{goto as
}
goto an
ao: *_i32(a,uint32(e)+24)=11070
goto ap
p:if e!=0{goto av
}
aw:Fn19451(m,e,11071)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
an=Fn17470(m,w,l2,l3,l4,l5)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if an==0{goto ax
}
if l1!=0{goto ay
}
Fn19451(m,d,11073)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
f=an
goto b
at: *_i32(a,uint32(e)+24)=11070
goto au
av: *_i32(a,uint32(e)+24)=11070
goto aw
ax:Fn17928(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn17929(m,9131723,490,8430767)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
ao=0
Fn17930(m,13,204,ao,ao)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn19451(m,d,11073)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
f=ao
goto b
ay:N=0
if d==N{ap=N
goto q
}
co= *_i32(a,uint32(d))
if co<=N{ap=N
goto q
}
cp= *_i32(a,uint32(d)+4)
cq= *_i32(a,uint32(cp+0))
ap=cq
q: *_i32(a,uint32(l1))=ap
cr=Fn17198(m,w)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
Fn19439(m,d)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
f=an
goto b
}
func Fn19194(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,ao,b,ap,aq,K,ar,l,as,at,au,L,av,n,aw,ax int32
var ay,N,az,aA,aB,aC,aD,O,P,aE,Q,R,aF,aG,aH,v int32
var aI,aJ,aK,S,w,aL,aM,aN,T,aO,aP,aQ,U,o,aR,aS int32
var x,aT,y,aU,aV,aW,aX,aY,aZ,a0,z,a1,a2,h,a3,a4 int32
var a5,a6,a7,a8,a9,V,A,W,ba,bb,j,f,bc,X,p,s int32
var bd,be,bf,e,bg,k,bh,bi,bj,bk,bl,bm,bn,bo,bp,Y int32
var bq,Z,aa,ab,br,bs,bt,bu,bv,B,bw,bx,by,ac,bz,bA int32
var bB,bC,ad,ae,bD,bE,bF,bG,bH,C,D,bI,bJ,E,bK,bL int32
var bM,bN,F,bO,t,bP,bQ,bR,af,bS,ag,bT,bU,bV,bW,bX int32
var ah,bY,bZ,b0,b1,ai,b2,aj,b3,b4,ak,b5,b6,q,b7,b8 int32
var G,b9,ca,cb,cc,cd,ce,cf,cg,H,ch,ci,i,cj,ck,cl int32
var cm,cn,co,cp,al,cq,cr,I,cs,ct,cu,cv,cw,cx,cy,cz int32
var cA,cB,cC,cD,cE,cF,cG,g,cH,cI,cJ,cK,cL,am,cM,r int32
var cN,cO,cP,cQ,an,cR,cS,cT,cU,cV,cW,J,cX,c,cY,u int32
_=cR
d=0
ao=m.G0
b=ao-80
m.G0=b
if l0==d{goto p
}
if l0!=0{goto q
}
l=0
r:as= *_i32(a,uint32(l0)+20)
if as==0{goto s
}
n=Fn17984(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if n==0{goto t
}
aA= *_i32(a,uint32(l0)+16)
aB=Fn19065(m,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
switch aB-21{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
default:}
Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9122206,826,8803564)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ak=0
Fn17930(m,33,112,ak,ak)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
c=d
b:Fn17985(m,n)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
u=c
g:m.G0=b+80
return u
p:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9122206,747,8803564)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
K=0
Fn17930(m,33,143,K,K)
a=m.M
ar=m.ExcPending
if ar==0{u=d
goto g
}
a:return 0
q:l=l0+24
goto r
s:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9122206,754,8803564)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
L=0
Fn17930(m,33,122,L,L)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u=d
goto g
t:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9122206,760,8803564)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
N=0
Fn17930(m,33,524294,N,N)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
u=d
goto g
c:cH= *_i32(a,uint32(l0)+16)
cI=Fn19065(m,cH)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if cI!=22{goto i
}
cK=Fn19198(m,l0,2,0)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
if cK==0{goto i
}
c=1
goto b
y:b6= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(b6)+8)
if q==0{goto z
}
ca= *_i32(a,uint32(q)+16)
cb=Fn19065(m,ca)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==21{goto A
}
ce= *_i32(a,uint32(q)+16)
cf=Fn19065(m,ce)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if uint32(cf-21)<6{i=d
goto d
}
H= *_i32(a,uint32(q)+20)
if H==0{i=d
goto d
}
ch= *_i32(a,uint32(H))
if ch!=4{i=d
goto d
}
ci= *_i32(a,uint32(H)+4)
i=ci
d:cj= *_i32(a,uint32(l0)+20)
ck= *_i32(a,uint32(cj)+8)
cl= *_i32(a,uint32(ck)+16)
cm=Fn19065(m,cl)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm!=21{I=i
goto j
}
co= *_i32(a,uint32(l0)+12)
if co==0{I=i
goto j
}
Fn17052(m,i)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
al=0
cq= *_i32(a,uint32(l0)+20)
cr= *_i32(a,uint32(cq)+8)
*_i32(a,uint32(cr)+20)=al
I=al
j:cs= *_i32(a,uint32(l0)+20)
ct= *_i32(a,uint32(cs)+4)
cu= *_i32(a,uint32(ct))
cv=Fn19065(m,cu)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn19195(m,b+8,l1,cv)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==0{goto k
}
cz= *_i32(a,uint32(b)+8)
cA=Fn17994(m,cz,b+16,b+12)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if cA==0{goto k
}
cC= *_i32(a,uint32(l0)+20)
cD= *_i32(a,uint32(cC)+12)
cE= *_i32(a,uint32(b)+12)
cF=Fn17049(m,cD,b+16,cE)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF!=0{g=I
goto c
}
k:c=0
goto b
e:if f==0{g=j
goto c
}
if f==0{goto B
}
bc= *_i32(a,uint32(f))
X=bc
C:if X<=0{g=j
goto c
}
p=d
D:s=0
if f==s{e=s
goto h
}
if p<0{e=s
goto h
}
bd= *_i32(a,uint32(f))
if bd<=p{e=s
goto h
}
be= *_i32(a,uint32(f)+4)
bf= *_i32(a,uint32(be+p<<2))
e=bf
h:bg= *_i32(a,uint32(e)+28)
if bg==0{goto l
}
k=0
bh= *_i32(a,uint32(e)+8)
bi= *_i32(a,uint32(bh))
bj=Fn19065(m,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn19195(m,b+8,l1,bj)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{c=k
goto b
}
bn= *_i32(a,uint32(b)+8)
bo=Fn17999(m,n,bn)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{c=k
goto b
}
Y= *_i32(a,uint32(e)+12)
if Y==0{goto E
}
bq= *_i32(a,uint32(Y))
Z=bq
F:if 0<Z{goto G
}
bN= *_i32(a,uint32(e)+28)
F=Fn18600(m,bN)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(b)+16)=F
if F==0{c=k
goto b
}
t=Fn18826(m,F,9122206,864)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if t==0{c=k
goto b
}
bQ= *_i32(a,uint32(e)+28)
if l==0{goto H
}
bR= *_i32(a,uint32(l))
af=bR
I:if l==0{goto J
}
bS= *_i32(a,uint32(l)+4)
ag=bS
K:bT=Fn18604(m,n,t,b+16,bQ,af,ag)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{goto L
}
bZ= *_i32(a,uint32(e)+20)
b0= *_i32(a,uint32(b)+16)
Fn17053(m,bZ,t,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
l:ai=p+1
if f==0{goto M
}
b2= *_i32(a,uint32(f))
aj=b2
N:if ai<aj{p=ai
goto D
}
g=j
goto c
m:ba= *_i32(a,uint32(l0)+20)
bb= *_i32(a,uint32(ba)+20)
*_i32(a,uint32(bb+V))=A
j=A
f=W
goto e
v:U= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(U)+20)
if o==0{goto O
}
y= *_i32(a,uint32(U)+16)
aU= *_i32(a,uint32(o)+16)
aV=Fn19065(m,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==21{goto P
}
aY= *_i32(a,uint32(o)+16)
aZ=Fn19065(m,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if uint32(aZ-21)<6{h=d
goto f
}
z= *_i32(a,uint32(o)+20)
if z==0{h=d
goto f
}
a1= *_i32(a,uint32(z))
if a1!=4{h=d
goto f
}
a2= *_i32(a,uint32(z)+4)
h=a2
f:a3= *_i32(a,uint32(l0)+20)
a4= *_i32(a,uint32(a3)+20)
a5= *_i32(a,uint32(a4)+16)
a6=Fn19065(m,a5)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=21{j=h
f=y
goto e
}
a8= *_i32(a,uint32(l0)+12)
if a8==0{j=h
f=y
goto e
}
Fn17052(m,h)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
V=20
A=0
W=y
goto m
w:aJ= *_i32(a,uint32(l0)+20)
aK= *_i32(a,uint32(aJ)+8)
S= *_i32(a,uint32(aK)+8)
if S!=0{g=S
goto c
}
w=Fn17054(m,4)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if w==0{goto Q
}
aP= *_i32(a,uint32(l0)+20)
aQ= *_i32(a,uint32(aP)+8)
*_i32(a,uint32(aQ)+8)=w
g=w
goto c
x:O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(O)+16)
aE= *_i32(a,uint32(O)+20)
Q= *_i32(a,uint32(aE)+8)
if Q!=0{j=Q
f=P
goto e
}
R=Fn17054(m,4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if R!=0{V=8
A=R
W=P
goto m
}
Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9122206,778,8803564)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
v=0
Fn17930(m,33,524301,v,v)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c=v
goto b
u:aD= *_i32(a,uint32(l0)+20)
g=aD
goto c
Q:Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9122206,790,8803564)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
T=0
Fn17930(m,33,524301,T,T)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=d
goto b
O:Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9122206,799,8803564)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
x=0
Fn17930(m,33,122,x,x)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=x
goto b
P:aX= *_i32(a,uint32(o)+20)
h=aX
goto f
B:X= -1
goto C
E:Z= -1
goto F
G:aa= *_i32(a,uint32(e)+12)
ab=Fn19807(m,aa,52,-1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if 0<=ab{goto R
}
S:B=Fn19912(m,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if B==0{goto T
}
bA=Fn19197(m,e,52,23,B)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=0{goto U
}
Fn17489(m,B)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
ad=0
V:ae=ad
W:if ae!=0{goto n
}
C=712
D=524321
o:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9122206,C,9138433)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
E=0
Fn17930(m,33,D,E,E)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
c=E
goto b
X:bL=Fn19196(m,e)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL!=0{goto l
}
c=k
goto b
n:bD=Fn17994(m,n,b+16,b+12)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD==0{goto Y
}
bF= *_i32(a,uint32(b)+12)
bG=Fn19190(m,e,b+16,bF)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG!=0{goto X
}
C=723
D=524321
goto o
R:bs=Fn19808(m,aa,ab)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn19816(m,bs,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{goto n
}
goto S
T:Fn17928(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17929(m,9123816,114,8930294)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ac=0
Fn17930(m,33,524299,ac,ac)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ae=0
goto W
U:ad=1
goto V
Y:C=719
D=524294
goto o
H:af=0
goto I
J:ag=0
goto K
L:Fn18829(m,t,9122206,870)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
Fn17928(m)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17929(m,9122206,871,8803564)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
ah=0
Fn17930(m,33,524294,ah,ah)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
c=k
goto b
M:aj= -1
goto N
z:Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9122206,813,8803564)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
G=0
Fn17930(m,33,122,G,G)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
c=G
goto b
A:cd= *_i32(a,uint32(q)+20)
i=cd
goto d
i:if g==0{goto Z
}
am=1
cM=int32(*_u8(a,uint32(g)+12))
if cM&16!=0{c=am
goto b
}
r=Fn17222(m,l1,1025)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if r!=0{goto aa
}
Fn17928(m)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn17929(m,9122206,901,8803564)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
J=0
Fn17930(m,33,107,J,J)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
c=J
goto b
Z:c=0
goto b
aa:cO=Fn17205(m,r,3,0,b+16)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ= *_i32(a,uint32(r)+28)
*_i32(a,uint32(r)+28)=cQ|512
an=0
cR=Fn17205(m,r,130,an,an)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(b)+16)
Fn17053(m,g,cT,cO)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
c=am
goto b
}
func Fn21606(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var W,a3,a4,a5,a6,a7,a8,a9,ba,X,s,Y,Z,aa,ab,ac int64
var ad,ae,af,ag,bb,bc,bd,be,bf,bg,bh,bi,ah int64
var bj,b,d,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw int32
var bx,by,bz,c,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL int32
var bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,F,t,G,H int32
var ay,az,aA,aB,u,I,v,w,aC,aD,aE,aF,aG,e,x,f int32
var J,g,aH,y,K,aI,h,L,z,j,A,N,k,B,O,P int32
var aJ,Q,l,n,C,R,aK,S,o,p,D,T,U,q,r,E int32
var V,aL,aM,bY,aN,bZ,aO,b0,aP,b1,aQ,b2,aR,b3,aS,b4 int32
var aT,b5,aU,b6,aV,b7,aW,b8,aX,b9,aY,ca,aZ,cb,a0,cc int32
var a1,cd,a2,ce,i,cf int32
W=0
bj=m.G0
b=bj-128
m.G0=b
d=l1+base.I32_wrap_i64(l2)<<7+ -64
a3= *_i64(a,uint32(d)+56)
*_i64(a,uint32(b)+56)=a3
a4= *_i64(a,uint32(d)+48)
*_i64(a,uint32(b)+48)=a4
a5= *_i64(a,uint32(d)+40)
*_i64(a,uint32(b)+40)=a5
a6= *_i64(a,uint32(d)+32)
*_i64(a,uint32(b)+32)=a6
a7= *_i64(a,uint32(d)+24)
*_i64(a,uint32(b)+24)=a7
a8= *_i64(a,uint32(d)+16)
*_i64(a,uint32(b)+16)=a8
a9= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+8)=a9
ba= *_i64(a,uint32(d))
*_i64(a,uint32(b))=ba
X=l2<<1
if X!=W{goto b
}
c:Fn18832(m,b,64)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
m.G0=b+128
return
b:bk= *_i32(a,uint32(b)+60)
bl= *_i32(a,uint32(b)+56)
bm= *_i32(a,uint32(b)+52)
bn= *_i32(a,uint32(b)+48)
bo= *_i32(a,uint32(b)+44)
bp= *_i32(a,uint32(b)+40)
bq= *_i32(a,uint32(b)+36)
br= *_i32(a,uint32(b)+32)
bs= *_i32(a,uint32(b)+28)
bt= *_i32(a,uint32(b)+24)
bu= *_i32(a,uint32(b)+20)
bv= *_i32(a,uint32(b)+16)
bw= *_i32(a,uint32(b)+12)
bx= *_i32(a,uint32(b)+8)
by= *_i32(a,uint32(b)+4)
bz= *_i32(a,uint32(b))
c=l1
ai=bm
aj=bn
ak=bo
al=bs
am=bq
an=br
ao=bt
ap=bk
aq=bl
ar=bp
as=by
at=bu
au=bv
av=bw
aw=bx
ax=bz
s=W
d:bA= *_i32(a,uint32(c))
*_i32(a,uint32(b))=ax^bA
bB= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=as^bB
bC= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=aw^bC
bD= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+12)=av^bD
bE= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+16)=au^bE
bF= *_i32(a,uint32(c)+20)
*_i32(a,uint32(b)+20)=at^bF
bG= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+24)=ao^bG
bH= *_i32(a,uint32(c)+28)
*_i32(a,uint32(b)+28)=al^bH
bI= *_i32(a,uint32(c)+32)
*_i32(a,uint32(b)+32)=an^bI
bJ= *_i32(a,uint32(c)+36)
*_i32(a,uint32(b)+36)=am^bJ
bK= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+40)=ar^bK
bL= *_i32(a,uint32(c)+44)
*_i32(a,uint32(b)+44)=ak^bL
bM= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+48)=aj^bM
bN= *_i32(a,uint32(c)+52)
*_i32(a,uint32(b)+52)=ai^bN
bO= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+56)=aq^bO
bP= *_i32(a,uint32(c)+60)
*_i32(a,uint32(b)+60)=ap^bP
Y= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+88)=Y
Z= *_i64(a,uint32(b)+40)
*_i64(a,uint32(b)+104)=Z
aa= *_i64(a,uint32(b)+56)
*_i64(a,uint32(b)+120)=aa
ab= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+112)=ab
ac= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+96)=ac
ad= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=ad
ae= *_i64(a,uint32(b))
*_i64(a,uint32(b)+64)=ae
af= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+80)=af
bQ= *_i32(a,uint32(b)+92)
bR= *_i32(a,uint32(b)+108)
bS= *_i32(a,uint32(b)+124)
bT= *_i32(a,uint32(b)+116)
bU= *_i32(a,uint32(b)+100)
bV= *_i32(a,uint32(b)+76)
bW= *_i32(a,uint32(b)+68)
bX= *_i32(a,uint32(b)+84)
F=base.I32_wrap_i64(Y)
t=base.I32_wrap_i64(ae)
G=bR
H=bW
ay=bQ
az=bV
aA=base.I32_wrap_i64(af)
aB=base.I32_wrap_i64(ad)
u=base.I32_wrap_i64(Z)
I=base.I32_wrap_i64(ab)
v=bX
w=bS
aC=10
aD=base.I32_wrap_i64(ac)
aE=bT
aF=base.I32_wrap_i64(aa)
aG=bU
e:e=7
x=base.I32_rotl(t+I,e)^aA
f=9
J=base.I32_rotl(x+t,f)^aD
g=13
aH=base.I32_rotl(J+x,g)^I
y=base.I32_rotl(G+w,e)^az
K=base.I32_rotl(y+w,f)^ay
aI=base.I32_rotl(K+y,g)^G
h=18
L=base.I32_rotl(aI+K,h)^w
z=base.I32_rotl(F+u,e)^aF
j=aH^base.I32_rotl(L+z,e)
A=base.I32_rotl(H+v,e)^aG
N=base.I32_rotl(A+v,f)^aE
k=base.I32_rotl(j+L,f)^N
B=base.I32_rotl(k+j,g)^z
O=base.I32_rotl(B+k,h)^L
P=base.I32_rotl(z+u,f)^aB
aJ=base.I32_rotl(z+P,g)^F
Q=base.I32_rotl(aJ+P,h)^u
l=aI^base.I32_rotl(Q+A,e)
n=base.I32_rotl(l+Q,f)^J
C=base.I32_rotl(n+l,g)^A
R=base.I32_rotl(C+n,h)^Q
aK=base.I32_rotl(A+N,g)^H
S=base.I32_rotl(N+aK,h)^v
o=aJ^base.I32_rotl(S+x,e)
p=base.I32_rotl(o+S,f)^K
D=base.I32_rotl(p+o,g)^x
T=base.I32_rotl(D+p,h)^S
U=base.I32_rotl(J+aH,h)^t
q=base.I32_rotl(y+U,e)^aK
r=base.I32_rotl(q+U,f)^P
E=base.I32_rotl(r+q,g)^y
V=base.I32_rotl(E+r,h)^U
aL=2
aM=aC-aL
if uint32(aL)<uint32(aM){F=o
t=V
G=l
H=q
ay=p
az=E
aA=D
aB=r
u=R
I=j
v=T
w=O
aC=aM
aD=n
aE=k
aF=B
aG=C
goto e
}
*_i32(a,uint32(b)+64)=V
bY= *_i32(a,uint32(b))
aN=bY+V
*_i32(a,uint32(b))=aN
*_i32(a,uint32(b)+68)=q
bZ= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+124)=O
*_i32(a,uint32(b)+120)=B
*_i32(a,uint32(b)+116)=k
*_i32(a,uint32(b)+112)=j
*_i32(a,uint32(b)+108)=l
*_i32(a,uint32(b)+104)=R
*_i32(a,uint32(b)+100)=C
*_i32(a,uint32(b)+96)=n
*_i32(a,uint32(b)+92)=p
*_i32(a,uint32(b)+88)=o
*_i32(a,uint32(b)+84)=T
*_i32(a,uint32(b)+80)=D
*_i32(a,uint32(b)+76)=E
*_i32(a,uint32(b)+72)=r
aO=bZ+q
*_i32(a,uint32(b)+4)=aO
b0= *_i32(a,uint32(b)+8)
aP=b0+r
*_i32(a,uint32(b)+8)=aP
b1= *_i32(a,uint32(b)+12)
aQ=b1+E
*_i32(a,uint32(b)+12)=aQ
b2= *_i32(a,uint32(b)+16)
aR=b2+D
*_i32(a,uint32(b)+16)=aR
b3= *_i32(a,uint32(b)+20)
aS=b3+T
*_i32(a,uint32(b)+20)=aS
b4= *_i32(a,uint32(b)+24)
aT=b4+o
*_i32(a,uint32(b)+24)=aT
b5= *_i32(a,uint32(b)+28)
aU=b5+p
*_i32(a,uint32(b)+28)=aU
b6= *_i32(a,uint32(b)+32)
aV=b6+n
*_i32(a,uint32(b)+32)=aV
b7= *_i32(a,uint32(b)+36)
aW=b7+C
*_i32(a,uint32(b)+36)=aW
b8= *_i32(a,uint32(b)+40)
aX=b8+R
*_i32(a,uint32(b)+40)=aX
b9= *_i32(a,uint32(b)+44)
aY=b9+l
*_i32(a,uint32(b)+44)=aY
ca= *_i32(a,uint32(b)+48)
aZ=ca+j
*_i32(a,uint32(b)+48)=aZ
cb= *_i32(a,uint32(b)+52)
a0=cb+k
*_i32(a,uint32(b)+52)=a0
cc= *_i32(a,uint32(b)+56)
a1=cc+B
*_i32(a,uint32(b)+56)=a1
cd= *_i32(a,uint32(b)+60)
a2=cd+O
*_i32(a,uint32(b)+60)=a2
Fn18832(m,b- -64,64)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if base.I32_wrap_i64(s)&1!=0{goto f
}
ag=0
g:i=l0+base.I32_wrap_i64(int64(uint64(s)>>1)+ag)<<6
bb= *_i64(a,uint32(b)+56)
*_i64(a,uint32(i)+56)=bb
bc= *_i64(a,uint32(b)+48)
*_i64(a,uint32(i)+48)=bc
bd= *_i64(a,uint32(b)+40)
*_i64(a,uint32(i)+40)=bd
be= *_i64(a,uint32(b)+32)
*_i64(a,uint32(i)+32)=be
bf= *_i64(a,uint32(b)+24)
*_i64(a,uint32(i)+24)=bf
bg= *_i64(a,uint32(b)+16)
*_i64(a,uint32(i)+16)=bg
bh= *_i64(a,uint32(b)+8)
*_i64(a,uint32(i)+8)=bh
bi= *_i64(a,uint32(b))
*_i64(a,uint32(i))=bi
ah=s+1
if ah!=X{c=c- -64
ai=a0
aj=aZ
ak=aY
al=aU
am=aW
an=aV
ao=aT
ap=a2
aq=a1
ar=aX
as=aO
at=aS
au=aR
av=aQ
aw=aP
ax=aN
s=ah
goto d
}
goto c
a:return
f:ag=l2
goto g
}
func Fn25587(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,ay,f,c,d,i,az,o,u,j,V,v,aA,aB,w,x int32
var W,X,y,z,Y,A,Z,aa,aC,ab,ac,aD,aE,aF,aG,B int32
var C,p,g,k,aH,aI,ad,aJ,ae,af,D,ag,aK,ah,ai,aj int32
var q,ak,al,aL,am,E,aM,aN,an,F,ao,G,aO,aP,H,I int32
var aQ,J,h,aR,r,e,K,L,aS,aT,N,O,ap,l,P,aU int32
var aV,s,aq,Q,aW,R,n,aX,ar,aY,aZ,S,as,at,au,t int32
var T,a0,a1,a2,a3,a4,a5,a6,a7,av,aw,a8,ax,b int32
var a9,ba,bb int64
U=0
ay=m.G0
f=ay-32
m.G0=f
c= -1
d= *_i32(a,uint32(l0))
i=int32(*_u8(a,uint32(d)))
az=int32(*_u8(a,uint32(i)+uint32(_consts[94])))
switch az{case 0:b=c
goto a
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
default:}
Fn37790(m,9436744,9131271,929,8778548)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:m.G0=f+32
return b
u:if l1!=0{goto v
}
ax=K
w: *_i32(a,uint32(l0))=ax+1
b=0
goto a
o:a5=Fn25588(m,l0,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
b=a5
goto a
x:Fn37790(m,8560308,9131271,391,8847116)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
y:Fn37790(m,8560240,9131271,322,8896896)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
z:Fn37790(m,8560274,9131271,619,8685809)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
A:Fn37790(m,8560257,9131271,692,8767112)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
t:if i==37{goto B
}
Fn37790(m,8560291,9131271,844,8846642)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
s:F=d+1
*_i32(a,uint32(l0))=F
ao= *_i32(a,uint32(l0)+4)
if F==ao{goto c
}
G=F
C:aO=int32(*_u8(a,uint32(G)))
aP=int32(*_u8(a,uint32(aO)+uint32(_consts[95])))
if aP==0{goto c
}
H=G+1
*_i32(a,uint32(l0))=H
if H!=ao{G=H
goto C
}
c:I=0
if l1==I{b=I
goto a
}
*_i32(a,uint32(l1)+8)=d
*_i64(a,uint32(l1))=4
aQ= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+12)=aQ-d
b=I
goto a
r:if i!=63{goto A
}
E=d+1
*_i32(a,uint32(l0))=E
aM= *_i32(a,uint32(l0)+4)
if E==aM{b=c
goto a
}
aN=int32(*_u8(a,uint32(E)))
switch aN-48{case 0:an=U
goto d
case 1:goto D
default:b=c
goto a
}
q:if i!=58{goto z
}
C=d+1
*_i32(a,uint32(l0))=C
p= *_i32(a,uint32(l0)+4)
if C==p{b=c
goto a
}
g=2
E:k=g+d
aH=int32(*_u8(a,uint32(k-1)))
aI=int32(*_u8(a,uint32(aH)+uint32(_consts[96])))
switch aI{case 0:b=c
goto a
default:case 2:goto F
case 3:goto G
}
*_i32(a,uint32(l0))=k
ah=1
ai=g+ah
if d-p+ai!=ah{g=ai
goto E
}
b=c
goto a
p:if i!=64{goto y
}
ac=d+1
*_i32(a,uint32(l0))=ac
aD= *_i32(a,uint32(l0)+4)
if ac==aD{b=c
goto a
}
aE=Fn25588(m,l0,f+8)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE!=0{b=c
goto a
}
aG= *_i32(a,uint32(f)+8)
if aG!=1{b=c
goto a
}
B=0
if l1==B{b=B
goto a
}
a9= *_i64(a,uint32(f)+8)
*_i64(a,uint32(l1))=a9
ba= *_i64(a,uint32(f)+24)
*_i64(a,uint32(l1)+16)=ba
bb= *_i64(a,uint32(f)+16)
*_i64(a,uint32(l1)+8)=bb
*_i32(a,uint32(l1))=7
b=B
goto a
n:if i!=34{goto x
}
o=d+1
*_i32(a,uint32(l0))=o
u= *_i32(a,uint32(l0)+4)
if o==u{b=c
goto a
}
j=1
V=o
v=U
H:aA=int32(*_u8(a,uint32(j+d)))
aB=int32(*_u8(a,uint32(aA)+uint32(_consts[97])))
switch aB{case 0:b=c
goto a
default:y=j
z=v
case 2:goto I
case 3:goto J
}
e:Y=y+1
A=d+Y
*_i32(a,uint32(l0))=A
if A!=u{j=Y
V=A
v=z
goto H
}
b=c
goto a
J:if l1!=0{goto K
}
ab=V
L: *_i32(a,uint32(l0))=ab+1
b=0
goto a
I:w=j+1
x=d+w
*_i32(a,uint32(l0))=x
if x==u{b=c
goto a
}
W=1
X=int32(*_u8(a,uint32(x)))
if X==92{y=w
z=W
goto e
}
if X!=34{b=c
goto a
}
y=w
z=W
goto e
K:Z=1
*_i32(a,uint32(l1)+12)=j-Z
if j!=Z{goto M
}
aa=0
N: *_i32(a,uint32(l1)+8)=aa
*_i32(a,uint32(l1)+4)=v
*_i32(a,uint32(l1))=3
aC= *_i32(a,uint32(l0))
ab=aC
goto L
M:aa=o
goto N
b:return 0
f:if l1!=0{goto O
}
am=q+d
P: *_i32(a,uint32(l0))=am+1
b=0
goto a
G:aj=g-1
if aj&3==2{b=c
goto a
}
q=aj
goto f
F:ad=2
switch(g+ad)&3-ad{case 0:goto Q
case 1:ae=1
goto g
default:b=c
goto a
}
h:ag=D+d
if ag==p{b=c
goto a
}
aK=int32(*_u8(a,uint32(ag)))
if aK==58{q=D
goto f
}
b=c
goto a
g:af=g+ae-1
*_i32(a,uint32(l0))=af+d
D=af
goto h
Q: *_i32(a,uint32(l0))=k
if k==p{b=c
goto a
}
aJ=int32(*_u8(a,uint32(k)))
if aJ!=61{D=g
goto h
}
ae=2
goto g
O:ak=1
*_i32(a,uint32(l1)+12)=q-ak
if q!=ak{goto R
}
al=0
S: *_i32(a,uint32(l1)+8)=al
*_i64(a,uint32(l1))=5
aL= *_i32(a,uint32(l0))
am=aL
goto P
R:al=C
goto S
d: *_i32(a,uint32(l0))=d+2
if l1==0{goto T
}
*_i32(a,uint32(l1)+8)=an
*_i64(a,uint32(l1))=0
b=0
goto a
D:an=1
goto d
T:b=0
goto a
B:J=d+1
*_i32(a,uint32(l0))=J
h= *_i32(a,uint32(l0)+4)
if J==h{b=c
goto a
}
aR=int32(*_u8(a,uint32(J)))
if aR!=34{b=c
goto a
}
r=d+2
*_i32(a,uint32(l0))=r
if h==r{b=c
goto a
}
e=2
K=r
U:L=d+e
aS=int32(*_u8(a,uint32(L)))
aT=int32(*_u8(a,uint32(aS)+uint32(_consts[98])))
switch aT{case 0:b=c
goto a
case 1:goto V
case 2:goto W
case 3:goto u
default:t=e
T=K
}
i:if d+t!=h{e=t
K=T
goto U
}
b=c
goto a
V:at=e+1
au=d+at
*_i32(a,uint32(l0))=au
t=at
T=au
goto i
W: *_i32(a,uint32(l0))=L+1
if uint32(h)<uint32(L+3){b=c
goto a
}
N=d
O= -3
ap=0
X:l=e+N
P=int32(*_u8(a,uint32(l+1)))
aU=int32(*_u8(a,uint32(P)+uint32(_consts[99])))
switch aU{case 0:b=c
goto a
case 1:goto Y
case 2:goto Z
default:}
Fn37790(m,9436744,9131271,744,8983224)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
aa:b=c
goto a
j:aq=l+2
*_i32(a,uint32(l0))=aq
Q=int32(*_u8(a,uint32(aq)))
aW=int32(*_u8(a,uint32(Q)+uint32(_consts[99])))
switch aW{case 0:b=c
goto a
case 1:goto ab
case 2:goto ac
default:R=s
}
k:n=l+3
*_i32(a,uint32(l0))=n
aX=int32(*_u8(a,uint32(R&255)+uint32(_consts[100])))
ar=int32(*_u8(a,uint32(ap+aX)+uint32(_consts[101])))
switch ar{case 0:goto ad
default:case 12:b=c
goto a
}
if uint32(h)<uint32(l+4){b=c
goto a
}
aZ=int32(*_u8(a,uint32(n)))
if aZ==37{goto l
}
b=c
goto a
Y:s=P<<4
goto j
Z:s=P<<4-112
goto j
ac:R=Q-87|s
goto k
ab:R=Q-48|s
goto k
l: *_i32(a,uint32(l0))=l+4
S=3
as=N+S
if uint32(as+e+S)<=uint32(h){N=as
O=O-S
ap=ar
goto X
}
goto aa
m:t=e-O
T=n
goto i
ad:if h==n{goto m
}
aY=int32(*_u8(a,uint32(n)))
if aY!=37{goto m
}
goto l
v:av=2
*_i32(a,uint32(l1)+12)=e-av
if e!=av{goto ae
}
aw=0
af: *_i32(a,uint32(l1)+8)=aw
*_i64(a,uint32(l1))=8
a8= *_i32(a,uint32(l0))
ax=a8
goto w
ae:aw=r
goto af
}
func Fn26922(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aV,aW,aX,b,W,aY,C,s,D,E,aZ,X,j,a0,Y,a1 int32
var a2,a3,a4,a5,q,F,a6,a7,a8,a9,ba,Z,aa,bb,ab,ac int32
var bc,ad,G,t,ae,bd,af,H,I,u,be,bf,d,bg,bh,ag int32
var J,ah,g,bi,bj,bk,bl,c,bm,bn,bo,bp,bq,br,bs,bt int32
var bu,bv,bw,bx,by,bz,bA,bB,bC,k,l,ai,bD,bE,bF,aj int32
var ak,bG,e,al,v,K,am,bH,bI,bJ,an,bK,ao,L,N,ap int32
var bL,O,aq,n,bM,ar,P,as,at,Q,au,av,bN,aw,w,ax int32
var ay,az,o,f,bO,aA,aB,R,aC,aD,S,aE,aF,bP,aG,x int32
var bQ,aH,T,aI,bR,bS,aJ,bT,bU,bV,y,h,z,bW,bX,bY int32
var bZ,b0,r,b1,b2,aK,b3,aL,b4,b5,b6,p,b7,i int32
var b8,aM,aN,A,aO,b9,U,aP,aQ,B,aR,ca,V,aS,aT,aU int64
var cb,cc int64
_,_=a4,a9
aV=m.G0
aW=m.G4
if aV-aW<65536{goto r
}
aX=m.G0
b=aX-16
m.G0=b
W= *_i32(a,uint32(l0)+uint32(_consts[102]))
if W!=0{goto s
}
t:if l1!=0{goto i
}
if l2!=0{goto i
}
*_i32(a,uint32(l0)+364)=1
u:i=0
b:m.G0=b+16
return i
r:base.Wasm_trap_unreachable()
for{}
s:aY= *_i32(a,uint32(W)+16)
C= *_i32(a,uint32(aY))
s= *_i32(a,uint32(l0)+uint32(_consts[103]))
D=0
E=C+313344
v:aZ= *_i32(a,uint32(C)+uint32(_consts[104]))
if uint32(aZ)<=uint32(D){goto w
}
j= *_i32(a,uint32(E))
if j==0{goto f
}
a0= *_i32(a,uint32(j))
Y=a0-1
*_i32(a,uint32(j))=Y
if Y!=0{goto f
}
a1= *_i32(a,uint32(j)+1216)
if a1==0{goto f
}
a2= *_i32(a,uint32(s))
a3= *_i32(a,uint32(s)+8)
a4=m.T0[a3].(func(*base.Module,int32,int32)int32)(m,a2,j+1216)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(j)+1224)=0
*_i64(a,uint32(j)+1216)=0
f:D=D+1
E=E+4
goto v
x:q=l0+19504
F=X
y:a6= *_i32(a,uint32(l0)+uint32(_consts[105]))
if uint32(F)<uint32(a6){goto z
}
*_i32(a,uint32(l0)+uint32(_consts[105]))=0
goto t
w:X=0
*_i32(a,uint32(C)+uint32(_consts[104]))=X
goto x
a:return 0
z:a7= *_i32(a,uint32(s))
a8= *_i32(a,uint32(s)+8)
a9=m.T0[a8].(func(*base.Module,int32,int32)int32)(m,a7,q)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(q+8))=0
*_i64(a,uint32(q))=0
q=q+12
F=F+1
goto y
i:Z=8
if l1==0{i=Z
goto b
}
if l2==0{i=Z
goto b
}
aa=0
*_i32(a,uint32(l0)+364)=aa
bb= *_i32(a,uint32(l0)+uint32(_consts[102]))
if bb==aa{goto A
}
B:bM= *_i32(a,uint32(l0)+uint32(_consts[106]))
if bM!=0{goto C
}
az=l1
o=l1+l2
D:f=az
j:if uint32(o)<=uint32(f){goto u
}
bO= *_i32(a,uint32(l0)+uint32(_consts[106]))
if bO!=0{goto E
}
aT=base.I64_extend_i32_s(o-f)
*_i64(a,uint32(b))=aT
T=f
aU=aT
F:aI=base.I32_wrap_i64(aU)
bR= *_i32(a,uint32(l0)+212)
if bR!=0{goto k
}
bS= *_i32(a,uint32(l0)+uint32(_consts[106]))
*_i32(a,uint32(l0)+228)=bS
*_i32(a,uint32(b)+12)=0
aJ=Fn26920(m,T,aI,l0+208,b+12)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if aJ!=0{i=aJ
goto b
}
bU= *_i32(a,uint32(l0)+216)
bV= *_i32(a,uint32(b)+12)
if bU|bV!=0{goto k
}
i=1
goto b
A:ab=1
*_i32(a,uint32(l0)+uint32(_consts[107]))=ab
ac=0
*_i32(a,uint32(l0)+372)=ac
*_i32(a,uint32(l0)+364)=ac
bc=base.I32_div_u_s(int32(2147418101),ab)
if uint32(bc)<28{goto l
}
ad=28
G=Fn26112(m,ad)
a=m.M
if G==0{goto l
}
base.MemoryFill(m,G,int32(0),ad)
t=G
G: *_i32(a,uint32(l0)+uint32(_consts[103]))=t
if t!=0{goto H
}
aq=2
I:n=aq
c:if n!=0{i=n
goto b
}
goto B
l:t=0
goto G
H:ae=16
*_u8(a,uint32(t)+16)=uint8(ae)
bd=base.I32_div_u_s(int32(2147418101),ae)
if uint32(bd)<22668{goto m
}
af=362688
H=Fn26112(m,af)
a=m.M
if H==0{goto m
}
base.MemoryFill(m,H,int32(0),af)
I=H
J:u= *_i32(a,uint32(l0)+uint32(_consts[103]))
*_i32(a,uint32(u)+12)=I
if I==0{goto K
}
d=Fn26111(m,8,28)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[102]))=d
if d==0{goto L
}
bg= *(*int32)(unsafe.Add(a,_consts[108]))
m.T0[bg].(func(*base.Module,int32))(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(d)+8)=8664257
ag=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(32))){g=ag
goto n
}
J=Fn38022(m,67)
a=m.M
if J==0{g=ag
goto n
}
ah=(J+35)& -32
*_i32(a,uint32(ah-4))=J
g=ah
n: *_i32(a,uint32(d)+16)=g
if g==0{goto M
}
bl= *_i32(a,uint32(l0)+uint32(_consts[103]))
c=Fn27189(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(g))=c
if c==0{goto N
}
b8= *_i64(a,uint32(l0)+388)
*_i64(a,uint32(c)+uint32(_consts[109]))=b8
aM=0
*_i64(a,uint32(g)+20)=aM
br= *_i32(a,uint32(l0)+204)
*_i32(a,uint32(c)+uint32(_consts[110]))=br
bs= *_i32(a,uint32(l0)+192)
*_i32(a,uint32(c)+uint32(_consts[111]))=bs
bt= *_i32(a,uint32(l0)+368)
*_i32(a,uint32(c)+uint32(_consts[112]))=bt
bu= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(c)+uint32(_consts[113]))=bu
bv= *_i32(a,uint32(l0)+uint32(_consts[106]))
*_i32(a,uint32(c)+uint32(_consts[114]))=bv
bw= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(c)+uint32(_consts[116]))=bw
bx= *_i32(a,uint32(l0)+uint32(_consts[117]))
*_i32(a,uint32(c)+uint32(_consts[118]))=bx
by= *_i32(a,uint32(l0)+uint32(_consts[119]))
*_i32(a,uint32(c)+uint32(_consts[120]))=by
bz= *_i32(a,uint32(l0)+400)
*_i32(a,uint32(c)+uint32(_consts[121]))=bz
bA= *_i32(a,uint32(l0)+404)
*_i64(a,uint32(c)+uint32(_consts[122]))=aM
*_i32(a,uint32(c)+uint32(_consts[123]))=bA
*_i32(a,uint32(d)+12)=17242
bB= *_i32(a,uint32(l0)+uint32(_consts[102]))
bC= *_i32(a,uint32(bB)+16)
k= *_i32(a,uint32(bC))
l= *_i32(a,uint32(k)+uint32(_consts[124]))
ai=0
*_i32(a,uint32(k)+uint32(_consts[125]))=ai
bD= *_i32(a,uint32(l0)+376)
*_i32(a,uint32(k)+uint32(_consts[126]))=bD
bE= *_i32(a,uint32(l0)+380)
*_i32(a,uint32(k)+uint32(_consts[127]))=bE
bF= *_i32(a,uint32(l0)+384)
*_i32(a,uint32(k)+uint32(_consts[128]))=bF
aj= *_i32(a,uint32(l0)+uint32(_consts[129]))
if aj==ai{goto o
}
ak= *_i32(a,uint32(l0)+uint32(_consts[130]))
if ak==0{goto o
}
*_i32(a,uint32(l)+8)=ak
*_i32(a,uint32(l)+4)=aj
bG= *_i32(a,uint32(l0)+uint32(_consts[131]))
O=bG
p: *_i32(a,uint32(l))=O
aq=0
goto I
m:I=0
goto J
K:be=0
*_u8(a,uint32(u)+16)=uint8(be)
if u!=0{goto O
}
P: *_i32(a,uint32(l0)+uint32(_consts[103]))=0
n=2
goto c
O:bf= *_i32(a,uint32(u-4))
Fn38023(m,bf)
a=m.M
goto P
L: *_i32(a,uint32(l0))=8664305
n=2
goto c
M:bi= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bi].(func(*base.Module,int32))(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if d!=0{goto Q
}
R: *_i32(a,uint32(l0))=9143381
*_i32(a,uint32(l0)+uint32(_consts[102]))=0
n=2
goto c
Q:bk= *_i32(a,uint32(d-4))
Fn38023(m,bk)
a=m.M
goto R
N:bn= *(*int32)(unsafe.Add(a,_consts[132]))
m.T0[bn].(func(*base.Module,int32))(m,d)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if g!=0{goto S
}
T:if d!=0{goto U
}
V: *_i32(a,uint32(l0))=8821173
*_i32(a,uint32(l0)+uint32(_consts[102]))=0
n=2
goto c
S:bp= *_i32(a,uint32(g-4))
Fn38023(m,bp)
a=m.M
goto T
U:bq= *_i32(a,uint32(d-4))
Fn38023(m,bq)
a=m.M
goto V
o: *_i32(a,uint32(l)+8)=17243
*_i32(a,uint32(l)+4)=17244
e=l+20
al=0
v=al
K=al
W:am= *_i32(a,uint32(e)+4)
bH= *_i32(a,uint32(e))
if bH<=K{goto X
}
bI= *_i32(a,uint32(v+am))
Fn26114(m,bI)
a=m.M
bJ= *_i32(a,uint32(e)+4)
*_i32(a,uint32(bJ+v))=0
v=v+12
K=K+1
goto W
Y:an=16
*_i32(a,uint32(e))=an
bK=base.I32_div_u_s(int32(2147418101),an)
if uint32(bK)<12{goto q
}
ao=192
L=Fn26112(m,ao)
a=m.M
if L==0{goto q
}
base.MemoryFill(m,L,int32(0),ao)
N=L
Z: *_i32(a,uint32(e)+4)=N
if N!=0{goto aa
}
*_i32(a,uint32(e))=0
ap=1
ab:if ap==0{O=e
goto p
}
Fn26098(m,k+334644,2,8556566,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
O=e
goto p
X:Fn26114(m,am)
a=m.M
*_i64(a,uint32(e))=0
goto Y
q:N=0
goto Z
aa:ap=0
goto ab
d:i=7
goto b
C:ar=b+12
aN=0
P= -1
if l1==0{w=P
goto g
}
if b==0{w=P
goto g
}
*_i64(a,uint32(b))=0
as=8
if uint32(as)<=uint32(l2){goto ac
}
at=l2
ad:Q=0
A=aN
aO=aN
ae:if A==base.I64_extend_i32_u(at)*7{w=P
goto g
}
au=l1+Q
b9=int64(*_u8(a,uint32(au)))
U=b9&127<<(uint(A)%64)|aO
*_i64(a,uint32(b))=U
av=Q+1
bN=int32(*_i8(a,uint32(au)))
if bN<0{Q=av
A=A+7
aO=U
goto ae
}
if ar!=0{goto af
}
ag:if 4294967295<uint64(U){goto ah
}
aw=0
ai:w=aw
g:if w!=0{goto d
}
aP= *_i64(a,uint32(b))
ax= *_i32(a,uint32(b)+12)
if uint64(base.I64_extend_i32_u(l2-ax))<uint64(aP){goto d
}
ay=l1+ax
az=ay
o=ay+base.I32_wrap_i64(aP)
goto D
ac:at=as
goto ad
af: *_i32(a,uint32(ar))=av
goto ag
ah:aw= -1
goto ai
E:aA=o-f
aB=b+12
aQ=0
R= -1
if f==0{x=R
goto h
}
if b==0{x=R
goto h
}
*_i64(a,uint32(b))=0
aC=8
if uint32(aC)<=uint32(aA){goto aj
}
aD=aA
ak:S=0
B=aQ
aR=aQ
al:if B==base.I64_extend_i32_u(aD)*7{x=R
goto h
}
aE=f+S
ca=int64(*_u8(a,uint32(aE)))
V=ca&127<<(uint(B)%64)|aR
*_i64(a,uint32(b))=V
aF=S+1
bP=int32(*_i8(a,uint32(aE)))
if bP<0{S=aF
B=B+7
aR=V
goto al
}
if aB!=0{goto am
}
an:if 4294967295<uint64(V){goto ao
}
aG=0
ap:x=aG
h:if x!=0{goto d
}
aS= *_i64(a,uint32(b))
bQ= *_i32(a,uint32(b)+12)
aH=f+bQ
if uint64(aS)<=uint64(base.I64_extend_i32_u(o-aH)){T=aH
aU=aS
goto F
}
goto d
aj:aD=aC
goto ak
am: *_i32(a,uint32(aB))=aF
goto an
ao:aG= -1
goto ap
k:y= *_i32(a,uint32(l0)+uint32(_consts[102]))
h= *_i32(a,uint32(y)+16)
*_i32(a,uint32(h)+20)=1
*_i32(a,uint32(h)+16)=l3
*_i32(a,uint32(h)+12)=aI
*_i32(a,uint32(h)+4)=T
z= *_i32(a,uint32(h))
bW= *_i32(a,uint32(l0)+396)
*_i32(a,uint32(z)+uint32(_consts[113]))=bW
cb= *_i64(a,uint32(l0)+388)
*_i64(a,uint32(z)+uint32(_consts[109]))=cb
cc= *_i64(a,uint32(l0)+400)
*_i64(a,uint32(z)+uint32(_consts[121]))=cc
base.MemoryCopy(m,z+313472,l0+408,int32(18948))
*_i32(a,uint32(y)+24)=0
bX= *_i32(a,uint32(h))
bY= *_i32(a,uint32(l0)+uint32(_consts[106]))
*_i32(a,uint32(bX)+uint32(_consts[114]))=bY
bZ= *(*int32)(unsafe.Add(a,_consts[133]))
m.T0[bZ].(func(*base.Module,int32))(m,y)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
r= *_i32(a,uint32(h))
b1= *_i32(a,uint32(h)+8)
b2= *_i32(a,uint32(y)+24)
if b2!=0{goto aq
}
b4= *_i32(a,uint32(l0)+uint32(_consts[107]))
if b4!=1{goto e
}
b5= *_i32(a,uint32(r)+uint32(_consts[134]))
if b5!=0{goto e
}
b6=int32(*_u8(a,uint32(r)+uint32(_consts[135])))
if b6&253!=0{goto e
}
*_i32(a,uint32(l0)+uint32(_consts[107]))=0
e:p=b1
ar:if uint32(o)<=uint32(p){f=p
goto j
}
b7=int32(*_u8(a,uint32(p)))
if b7!=0{f=p
goto j
}
p=p+1
goto ar
aq:aK= *_i32(a,uint32(r)+uint32(_consts[136]))
if aK==0{goto e
}
b3= *_i32(a,uint32(r)+uint32(_consts[137]))
if b3!=0{goto as
}
aL=0
at: *_i32(a,uint32(l0))=aL
i=aK
goto b
as:aL=r+334652
goto at
}
func Fn27494(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cp,gt,b,gu,T,cq,cr,cs,c,ct,U,V,gv,W,cu,gw int32
var gx,cv,gy,gz,cw,gA,gB,cx,d,cy,X,Y,gC,Z,cz,gD int32
var gE,cA,gF,gG,cB,gH,gI,gJ,gK,cC,e,cD,aa,ab,gL,ac int32
var cE,gM,gN,cF,gO,gP,cG,gQ,gR,gS,gT,ad,cH,cI,gU,ae int32
var cJ,cK,cL,f,cM,af,ag,gV,ah,cN,gW,gX,cO,gY,gZ,cP int32
var g0,g1,g2,cQ,cR,cS,ai,cT,cU,aj,cV,cW,cX,g,cY,ak int32
var al,g3,am,cZ,g4,g5,c0,g6,g7,c1,g8,g9,ha,hb,an,c2 int32
var c3,hc,ao,c4,c5,hd,ap,c6,c7,he,aq,c8,c9,da,h,db int32
var ar,as,hf,at,dc,hg,hh,dd,hi,hj,de,hk,hl,hm,au,df int32
var dg,i,j,av,hn,ho,aw,dh,di,dj,dk,hp,hq,dl,k,dm int32
var ax,ay,hr,az,dn,hs,ht,do,hu,hv,dp,hw,hx,hy,dq,l int32
var n,dr,ds,aA,aB,hz,aC,dt,hA,hB,du,hC,hD,dv,hE,hF int32
var hG,hH,dw,aD,dx,dy,hI,aE,dz,dA,dB,o,dC,aF,aG,hJ int32
var aH,dD,hK,hL,dE,hM,hN,dF,hO,hP,hQ,dG,p,dH,dI,dJ int32
var aI,aJ,hR,aK,dK,hS,hT,dL,hU,hV,dM,hW,hX,hY,hZ,aL int32
var dN,dO,h0,aM,dP,dQ,h1,aN,dR,dS,h2,h3,aO,dT,dU,h4 int32
var h5,aP,dV,dW,h6,dX,q,dY,aQ,aR,h7,aS,dZ,h8,h9,d0 int32
var ia,ib,d1,ic,id,ie,ig,aT,d2,d3,ih,ii,aU,d4,d5,d6 int32
var r,ij,d7,aV,aW,ik,aX,d8,il,im,d9,in,io,ea,ip,iq int32
var eb,s,ec,aY,aZ,ir,a0,ed,is,it,ee,iu,iv,ef,iw,ix int32
var eg,t,eh,a1,a2,iy,a3,ei,iz,iA,ej,iB,iC,ek,iD,iE int32
var iF,el,u,em,a4,a5,iG,a6,en,iH,iI,eo,iJ,iK,ep,iL int32
var iM,eq,v,er,a7,a8,iN,a9,es,iO,iP,et,iQ,iR,eu,iS int32
var iT,ev,w,ew,ba,bb,iU,bc,ex,iV,iW,ey,iX,iY,ez,iZ int32
var i0,eA,x,eB,bd,be,i1,bf,eC,i2,i3,eD,i4,i5,eE,i6 int32
var i7,eF,y,eG,bg,bh,i8,bi,eH,i9,ja,eI,jb,jc,eJ,jd int32
var je,jf,eK,z,eL,bj,bk,jg,bl,eM,jh,ji,eN,jj,jk,eO int32
var jl,jm,eP,A,eQ,bm,bn,jn,bo,eR,jo,jp,eS,jq,jr,eT int32
var js,jt,B,ju,eU,C,eV,bp,bq,jv,br,eW,jw,jx,eX,jy int32
var jz,eY,jA,jB,jC,bs,bt,bu,jD,bv,eZ,jE,jF,e0,jG,jH int32
var e1,jI,jJ,jK,D,jL,e2,E,e3,bw,bx,jM,by,e4,jN,jO int32
var e5,jP,jQ,e6,jR,jS,jT,bz,bA,bB,jU,bC,e7,jV,jW,e8 int32
var jX,jY,e9,jZ,j0,j1,j2,bD,fa,fb,fc,F,fd,bE,bF,j3 int32
var bG,fe,j4,j5,ff,j6,j7,fg,j8,j9,fh,G,fi,bH,bI,ka int32
var bJ,fj,kb,kc,fk,kd,ke,fl,kf,kg,fm,H,fn,bK,bL,kh int32
var bM,fo,ki,kj,fp,kk,kl,fq,km,kn,bN,I,ko,fr,bO,bP int32
var kp,bQ,fs,kq,kr,ft,ks,kt,fu,ku,kv,fv,fw,kw,fx,J int32
var fy,bR,bS,kx,bT,fz,ky,kz,fA,kA,kB,fB,kC,kD,kE,fC int32
var fD,bU,fE,K,fF,bV,bW,kF,bX,fG,kG,kH,fH,kI,kJ,fI int32
var kK,kL,fJ,kM,kN,kO,fK,L,fL,bY,bZ,kP,b0,fM,kQ,kR int32
var fN,kS,kT,fO,kU,kV,fP,N,b1,b2,kW,b3,fQ,kX,kY,fR int32
var kZ,k0,fS,k1,k2,fT,k3,b4,fU,fV,fW,k4,b5,fX,fY,fZ int32
var k5,b6,f0,f1,O,k6,k7,k8,k9,f2,P,f3,b7,b8,la,b9 int32
var f4,lb,lc,f5,ld,le,f6,lf,lg,lh,li,f7,Q,f8,ca,cb int32
var lj,cc,f9,lk,ll,ga,lm,ln,gb,lo,lp,lq,gc,R,gd,cd int32
var ce,lr,cf,ge,ls,lt,gf,lu,lv,gg,lw,lx,ly,lz,lA,cg int32
var gh,gi,lB,ch,ci,cj,lC,ck,gj,lD,lE,gk,lF,lG,gl,lH int32
var lI,gm,S,gn,cl,cm,lJ,cn,gp,lK,lL,gq,lM,lN,gr,lO int32
var lP,co,lQ,gs int32
cp=0
gt=m.G0
b=gt-16
m.G0=b
*_i32(a,uint32(b)+12)=cp
*_i32(a,uint32(b)+8)=l1
gu=int32(*_i8(a,uint32(l0)+69))
T=3
k:if 0<T{goto l
}
cs=8
c=b+cs
ct=int32(*_u8(a,uint32(l0)+57))
U= *_i32(a,uint32(c)+4)
V=base.I32_div_s(U,cs)
gv= *_i32(a,uint32(c))
W=V+gv
cu=U-V<<3
if cu==0{goto m
}
gx=int32(*_u8(a,uint32(W)))
cv=7-cu
gy=gx&base.I32_rotl(int32(-2),cv)
*_u8(a,uint32(W))=uint8(gy)
gz= *_i32(a,uint32(c))
cw=gz+V
gA=int32(*_u8(a,uint32(cw)))
gB=int32(int64(gA)|int64(ct<<(uint(cv)%32)))
*_u8(a,uint32(cw))=uint8(gB)
n: *_i32(a,uint32(c)+4)=U+1
cx=8
d=b+cx
cy=int32(*_u8(a,uint32(l0)+58))
X= *_i32(a,uint32(d)+4)
Y=base.I32_div_s(X,cx)
gC= *_i32(a,uint32(d))
Z=Y+gC
cz=X-Y<<3
if cz==0{goto o
}
gE=int32(*_u8(a,uint32(Z)))
cA=7-cz
gF=gE&base.I32_rotl(int32(-2),cA)
*_u8(a,uint32(Z))=uint8(gF)
gG= *_i32(a,uint32(d))
cB=gG+Y
gH=int32(*_u8(a,uint32(cB)))
gI=int32(int64(gH)|int64(cy<<(uint(cA)%32)))
*_u8(a,uint32(cB))=uint8(gI)
p: *_i32(a,uint32(d)+4)=X+1
gJ=int32(*_u8(a,uint32(l0)+58))
if gJ!=0{goto q
}
cC=8
e=b+cC
cD= *_i32(a,uint32(l0)+248)
aa= *_i32(a,uint32(e)+4)
ab=base.I32_div_s(aa,cC)
gL= *_i32(a,uint32(e))
ac=ab+gL
cE=aa-ab<<3
if cE==0{goto r
}
gN=int32(*_u8(a,uint32(ac)))
cF=7-cE
gO=gN&base.I32_rotl(int32(-2),cF)
*_u8(a,uint32(ac))=uint8(gO)
gP= *_i32(a,uint32(e))
cG=gP+ab
gQ=int32(*_u8(a,uint32(cG)))
gR=int32(int64(gQ)|int64(cD<<(uint(cF)%32)))
*_u8(a,uint32(cG))=uint8(gR)
s: *_i32(a,uint32(e)+4)=aa+1
gS= *_i32(a,uint32(l0)+248)
if gS==0{goto d
}
gT= *_i32(a,uint32(l0)+252)
ad=32
t:if 0<ad{goto u
}
gU= *_i32(a,uint32(l0)+256)
ae=32
v:if 0<ae{goto w
}
cL=8
f=b+cL
cM= *_i32(a,uint32(l0)+260)
af= *_i32(a,uint32(f)+4)
ag=base.I32_div_s(af,cL)
gV= *_i32(a,uint32(f))
ah=ag+gV
cN=af-ag<<3
if cN==0{goto x
}
gX=int32(*_u8(a,uint32(ah)))
cO=7-cN
gY=gX&base.I32_rotl(int32(-2),cO)
*_u8(a,uint32(ah))=uint8(gY)
gZ= *_i32(a,uint32(f))
cP=gZ+ag
g0=int32(*_u8(a,uint32(cP)))
g1=int32(int64(g0)|int64(cM<<(uint(cO)%32)))
*_u8(a,uint32(cP))=uint8(g1)
y: *_i32(a,uint32(f)+4)=af+1
g2= *_i32(a,uint32(l0)+260)
if g2!=0{goto z
}
A:cX=8
g=b+cX
cY=int32(*_u8(a,uint32(l0)+268))
ak= *_i32(a,uint32(g)+4)
al=base.I32_div_s(ak,cX)
g3= *_i32(a,uint32(g))
am=al+g3
cZ=ak-al<<3
if cZ==0{goto B
}
g5=int32(*_u8(a,uint32(am)))
c0=7-cZ
g6=g5&base.I32_rotl(int32(-2),c0)
*_u8(a,uint32(am))=uint8(g6)
g7= *_i32(a,uint32(g))
c1=g7+al
g8=int32(*_u8(a,uint32(c1)))
g9=int32(int64(g8)|int64(cY<<(uint(c0)%32)))
*_u8(a,uint32(c1))=uint8(g9)
C: *_i32(a,uint32(g)+4)=ak+1
ha=int32(*_u8(a,uint32(l0)+268))
if ha==0{goto d
}
hb= *_i32(a,uint32(l0)+276)
an=5
D:if 0<an{goto E
}
hc= *_i32(a,uint32(l0)+272)
ao=32
F:if 0<ao{goto G
}
hd= *_i32(a,uint32(l0)+280)
ap=5
H:if 0<ap{goto I
}
he= *_i32(a,uint32(l0)+284)
aq=5
J:if 0<aq{goto K
}
d:da=8
h=b+da
db=int32(*_u8(a,uint32(l0)+288))
ar= *_i32(a,uint32(h)+4)
as=base.I32_div_s(ar,da)
hf= *_i32(a,uint32(h))
at=as+hf
dc=ar-as<<3
if dc==0{goto L
}
hh=int32(*_u8(a,uint32(at)))
dd=7-dc
hi=hh&base.I32_rotl(int32(-2),dd)
*_u8(a,uint32(at))=uint8(hi)
hj= *_i32(a,uint32(h))
de=hj+as
hk=int32(*_u8(a,uint32(de)))
hl=int32(int64(hk)|int64(db<<(uint(dd)%32)))
*_u8(a,uint32(de))=uint8(hl)
M: *_i32(a,uint32(h)+4)=ar+1
hm= *_i32(a,uint32(l0)+112)
au=5
N:if 0<au{goto O
}
i=0
j=cp
av=116
P:hn= *_i32(a,uint32(l0)+112)
if hn<i{goto e
}
ho= *_i32(a,uint32(l0+av))
aw=12
Q:if 0<aw{goto R
}
dj=l0+i
dk=dj+289
hp=int32(*_u8(a,uint32(dk)))
Fn27476(m,b+8,hp,5)
a=m.M
hq=int32(*_u8(a,uint32(dk)))
if 8<=uint32(hq){goto S
}
T:hy=int32(*_u8(a,uint32(l0)+268))
if hy==0{goto f
}
dq=8
l=b+dq
n=l0+j
dr=n+360
ds= *_i32(a,uint32(dr))
aA= *_i32(a,uint32(l)+4)
aB=base.I32_div_s(aA,dq)
hz= *_i32(a,uint32(l))
aC=aB+hz
dt=aA-aB<<3
if dt==0{goto U
}
hB=int32(*_u8(a,uint32(aC)))
du=7-dt
hC=hB&base.I32_rotl(int32(-2),du)
*_u8(a,uint32(aC))=uint8(hC)
hD= *_i32(a,uint32(l))
dv=hD+aB
hE=int32(*_u8(a,uint32(dv)))
hF=int32(int64(hE)|int64(ds<<(uint(du)%32)))
*_u8(a,uint32(dv))=uint8(hF)
V: *_i32(a,uint32(l)+4)=aA+1
hG= *_i32(a,uint32(dr))
if hG==0{goto f
}
hH= *_i32(a,uint32(n+384))
dw= *_i32(a,uint32(l0)+276)
aD=dw
W:if 0<aD{goto X
}
hI= *_i32(a,uint32(n+388))
aE=dw
Y:if 0<aE{goto Z
}
dB=8
o=b+dB
dC= *_i32(a,uint32(n+392))
aF= *_i32(a,uint32(o)+4)
aG=base.I32_div_s(aF,dB)
hJ= *_i32(a,uint32(o))
aH=aG+hJ
dD=aF-aG<<3
if dD==0{goto aa
}
hL=int32(*_u8(a,uint32(aH)))
dE=7-dD
hM=hL&base.I32_rotl(int32(-2),dE)
*_u8(a,uint32(aH))=uint8(hM)
hN= *_i32(a,uint32(o))
dF=hN+aG
hO=int32(*_u8(a,uint32(dF)))
hP=int32(int64(hO)|int64(dC<<(uint(dE)%32)))
*_u8(a,uint32(dF))=uint8(hP)
ab: *_i32(a,uint32(o)+4)=aF+1
f:hQ=int32(*_u8(a,uint32(l0)+288))
if hQ==0{goto g
}
dG=8
p=b+dG
dH=l0+j
dI=dH+396
dJ= *_i32(a,uint32(dI))
aI= *_i32(a,uint32(p)+4)
aJ=base.I32_div_s(aI,dG)
hR= *_i32(a,uint32(p))
aK=aJ+hR
dK=aI-aJ<<3
if dK==0{goto ac
}
hT=int32(*_u8(a,uint32(aK)))
dL=7-dK
hU=hT&base.I32_rotl(int32(-2),dL)
*_u8(a,uint32(aK))=uint8(hU)
hV= *_i32(a,uint32(p))
dM=hV+aJ
hW=int32(*_u8(a,uint32(dM)))
hX=int32(int64(hW)|int64(dJ<<(uint(dL)%32)))
*_u8(a,uint32(dM))=uint8(hX)
ad: *_i32(a,uint32(p)+4)=aI+1
hY= *_i32(a,uint32(dI))
if hY==0{goto g
}
hZ= *_i32(a,uint32(dH+400))
aL=4
ae:if 0<aL{goto af
}
g:i=i+1
j=j+48
av=av+4
goto P
l:cq=1
cr=T-cq
Fn27475(m,b+8,int32(uint32(gu)>>(uint(cr)%32))&cq)
a=m.M
T=cr
goto k
m:gw=ct<<7
*_u8(a,uint32(W))=uint8(gw)
goto n
o:gD=cy<<7
*_u8(a,uint32(Z))=uint8(gD)
goto p
e:h0= *_i32(a,uint32(l0))
aM=4
ag:if 0<aM{goto ah
}
h1= *_i32(a,uint32(l0)+4)
aN=4
ai:if 0<aN{goto aj
}
h2= *_i32(a,uint32(l0)+8)
h3= *_i32(a,uint32(l0))
aO=h3
ak:if 0<aO{goto al
}
h4= *_i32(a,uint32(l0)+12)
h5= *_i32(a,uint32(l0)+4)
aP=h5
am:if 0<aP{goto an
}
h6=int32(*_u8(a,uint32(l0)+58))
if h6!=0{goto h
}
dX=8
q=b+dX
dY=int32(*_u8(a,uint32(l0)+16))
aQ= *_i32(a,uint32(q)+4)
aR=base.I32_div_s(aQ,dX)
h7= *_i32(a,uint32(q))
aS=aR+h7
dZ=aQ-aR<<3
if dZ==0{goto ao
}
h9=int32(*_u8(a,uint32(aS)))
d0=7-dZ
ia=h9&base.I32_rotl(int32(-2),d0)
*_u8(a,uint32(aS))=uint8(ia)
ib= *_i32(a,uint32(q))
d1=ib+aR
ic=int32(*_u8(a,uint32(d1)))
id=int32(int64(ic)|int64(dY<<(uint(d0)%32)))
*_u8(a,uint32(d1))=uint8(id)
ap: *_i32(a,uint32(q)+4)=aQ+1
ie=int32(*_u8(a,uint32(l0)+16))
if ie==0{goto h
}
ig= *_i32(a,uint32(l0)+24)
aT=4
aq:if 0<aT{goto ar
}
ih= *_i32(a,uint32(l0)+20)
ii= *_i32(a,uint32(l0)+24)
aU=3
as:if 0<aU{goto at
}
h:d6=8
r=b+d6
ij=int32(*_u8(a,uint32(l0)+28))
d7=base.B2i32(ij==15)
aV= *_i32(a,uint32(r)+4)
aW=base.I32_div_s(aV,d6)
ik= *_i32(a,uint32(r))
aX=aW+ik
d8=aV-aW<<3
if d8==0{goto au
}
im=int32(*_u8(a,uint32(aX)))
d9=7-d8
in=im&base.I32_rotl(int32(-2),d9)
*_u8(a,uint32(aX))=uint8(in)
io= *_i32(a,uint32(r))
ea=io+aW
ip=int32(*_u8(a,uint32(ea)))
iq=int32(int64(ip)|int64(d7<<(uint(d9)%32)))
*_u8(a,uint32(ea))=uint8(iq)
av: *_i32(a,uint32(r)+4)=aV+1
eb=8
s=b+eb
ec=int32(*_u8(a,uint32(l0)+60))
aY= *_i32(a,uint32(s)+4)
aZ=base.I32_div_s(aY,eb)
ir= *_i32(a,uint32(s))
a0=aZ+ir
ed=aY-aZ<<3
if ed==0{goto aw
}
it=int32(*_u8(a,uint32(a0)))
ee=7-ed
iu=it&base.I32_rotl(int32(-2),ee)
*_u8(a,uint32(a0))=uint8(iu)
iv= *_i32(a,uint32(s))
ef=iv+aZ
iw=int32(*_u8(a,uint32(ef)))
ix=int32(int64(iw)|int64(ec<<(uint(ee)%32)))
*_u8(a,uint32(ef))=uint8(ix)
ax: *_i32(a,uint32(s)+4)=aY+1
eg=8
t=b+eg
eh=int32(*_u8(a,uint32(l0)+61))
a1= *_i32(a,uint32(t)+4)
a2=base.I32_div_s(a1,eg)
iy= *_i32(a,uint32(t))
a3=a2+iy
ei=a1-a2<<3
if ei==0{goto ay
}
iA=int32(*_u8(a,uint32(a3)))
ej=7-ei
iB=iA&base.I32_rotl(int32(-2),ej)
*_u8(a,uint32(a3))=uint8(iB)
iC= *_i32(a,uint32(t))
ek=iC+a2
iD=int32(*_u8(a,uint32(ek)))
iE=int32(int64(iD)|int64(eh<<(uint(ej)%32)))
*_u8(a,uint32(ek))=uint8(iE)
az: *_i32(a,uint32(t)+4)=a1+1
iF=int32(*_u8(a,uint32(l0)+58))
if iF!=0{goto i
}
el=8
u=b+el
em=int32(*_u8(a,uint32(l0)+62))
a4= *_i32(a,uint32(u)+4)
a5=base.I32_div_s(a4,el)
iG= *_i32(a,uint32(u))
a6=a5+iG
en=a4-a5<<3
if en==0{goto aA
}
iI=int32(*_u8(a,uint32(a6)))
eo=7-en
iJ=iI&base.I32_rotl(int32(-2),eo)
*_u8(a,uint32(a6))=uint8(iJ)
iK= *_i32(a,uint32(u))
ep=iK+a5
iL=int32(*_u8(a,uint32(ep)))
iM=int32(int64(iL)|int64(em<<(uint(eo)%32)))
*_u8(a,uint32(ep))=uint8(iM)
aB: *_i32(a,uint32(u)+4)=a4+1
eq=8
v=b+eq
er=int32(*_u8(a,uint32(l0)+63))
a7= *_i32(a,uint32(v)+4)
a8=base.I32_div_s(a7,eq)
iN= *_i32(a,uint32(v))
a9=a8+iN
es=a7-a8<<3
if es==0{goto aC
}
iP=int32(*_u8(a,uint32(a9)))
et=7-es
iQ=iP&base.I32_rotl(int32(-2),et)
*_u8(a,uint32(a9))=uint8(iQ)
iR= *_i32(a,uint32(v))
eu=iR+a8
iS=int32(*_u8(a,uint32(eu)))
iT=int32(int64(iS)|int64(er<<(uint(et)%32)))
*_u8(a,uint32(eu))=uint8(iT)
aD: *_i32(a,uint32(v)+4)=a7+1
ev=8
w=b+ev
ew=int32(*_u8(a,uint32(l0)+65))
ba= *_i32(a,uint32(w)+4)
bb=base.I32_div_s(ba,ev)
iU= *_i32(a,uint32(w))
bc=bb+iU
ex=ba-bb<<3
if ex==0{goto aE
}
iW=int32(*_u8(a,uint32(bc)))
ey=7-ex
iX=iW&base.I32_rotl(int32(-2),ey)
*_u8(a,uint32(bc))=uint8(iX)
iY= *_i32(a,uint32(w))
ez=iY+bb
iZ=int32(*_u8(a,uint32(ez)))
i0=int32(int64(iZ)|int64(ew<<(uint(ey)%32)))
*_u8(a,uint32(ez))=uint8(i0)
aF: *_i32(a,uint32(w)+4)=ba+1
eA=8
x=b+eA
eB=int32(*_u8(a,uint32(l0)+64))
bd= *_i32(a,uint32(x)+4)
be=base.I32_div_s(bd,eA)
i1= *_i32(a,uint32(x))
bf=be+i1
eC=bd-be<<3
if eC==0{goto aG
}
i3=int32(*_u8(a,uint32(bf)))
eD=7-eC
i4=i3&base.I32_rotl(int32(-2),eD)
*_u8(a,uint32(bf))=uint8(i4)
i5= *_i32(a,uint32(x))
eE=i5+be
i6=int32(*_u8(a,uint32(eE)))
i7=int32(int64(i6)|int64(eB<<(uint(eD)%32)))
*_u8(a,uint32(eE))=uint8(i7)
aH: *_i32(a,uint32(x)+4)=bd+1
eF=8
y=b+eF
eG= *_i32(a,uint32(l0)+40)
bg= *_i32(a,uint32(y)+4)
bh=base.I32_div_s(bg,eF)
i8= *_i32(a,uint32(y))
bi=bh+i8
eH=bg-bh<<3
if eH==0{goto aI
}
ja=int32(*_u8(a,uint32(bi)))
eI=7-eH
jb=ja&base.I32_rotl(int32(-2),eI)
*_u8(a,uint32(bi))=uint8(jb)
jc= *_i32(a,uint32(y))
eJ=jc+bh
jd=int32(*_u8(a,uint32(eJ)))
je=int32(int64(jd)|int64(eG<<(uint(eI)%32)))
*_u8(a,uint32(eJ))=uint8(je)
aJ: *_i32(a,uint32(y)+4)=bg+1
jf= *_i32(a,uint32(l0)+40)
if jf!=0{goto aK
}
aL:B=b+8
ju=int32(*_u8(a,uint32(l0)+56))
if ju!=2{goto aM
}
bs=1
aN:bt= *_i32(a,uint32(B)+4)
bu=base.I32_div_s(bt,int32(8))
jD= *_i32(a,uint32(B))
bv=bu+jD
eZ=bt-bu<<3
if eZ==0{goto aO
}
jF=int32(*_u8(a,uint32(bv)))
e0=7-eZ
jG=jF&base.I32_rotl(int32(-2),e0)
*_u8(a,uint32(bv))=uint8(jG)
jH= *_i32(a,uint32(B))
e1=jH+bu
jI=int32(*_u8(a,uint32(e1)))
jJ=int32(int64(jI)|int64(bs<<(uint(e0)%32)))
*_u8(a,uint32(e1))=uint8(jJ)
aP: *_i32(a,uint32(B)+4)=bt+1
jK=int32(*_u8(a,uint32(l0)+56))
if jK!=0{goto aQ
}
aR:j1= *_i32(a,uint32(l0)+40)
if j1==0{goto i
}
j2= *_i32(a,uint32(l0)+44)
bD=3
aS:if 0<bD{goto aT
}
i:fc=8
F=b+fc
fd=int32(*_u8(a,uint32(l0)+66))
bE= *_i32(a,uint32(F)+4)
bF=base.I32_div_s(bE,fc)
j3= *_i32(a,uint32(F))
bG=bF+j3
fe=bE-bF<<3
if fe==0{goto aU
}
j5=int32(*_u8(a,uint32(bG)))
ff=7-fe
j6=j5&base.I32_rotl(int32(-2),ff)
*_u8(a,uint32(bG))=uint8(j6)
j7= *_i32(a,uint32(F))
fg=j7+bF
j8=int32(*_u8(a,uint32(fg)))
j9=int32(int64(j8)|int64(fd<<(uint(ff)%32)))
*_u8(a,uint32(fg))=uint8(j9)
aV: *_i32(a,uint32(F)+4)=bE+1
fh=8
G=b+fh
fi=int32(*_u8(a,uint32(l0)+67))
bH= *_i32(a,uint32(G)+4)
bI=base.I32_div_s(bH,fh)
ka= *_i32(a,uint32(G))
bJ=bI+ka
fj=bH-bI<<3
if fj==0{goto aW
}
kc=int32(*_u8(a,uint32(bJ)))
fk=7-fj
kd=kc&base.I32_rotl(int32(-2),fk)
*_u8(a,uint32(bJ))=uint8(kd)
ke= *_i32(a,uint32(G))
fl=ke+bI
kf=int32(*_u8(a,uint32(fl)))
kg=int32(int64(kf)|int64(fi<<(uint(fk)%32)))
*_u8(a,uint32(fl))=uint8(kg)
aX: *_i32(a,uint32(G)+4)=bH+1
fm=8
H=b+fm
fn=int32(*_u8(a,uint32(l0)+68))
bK= *_i32(a,uint32(H)+4)
bL=base.I32_div_s(bK,fm)
kh= *_i32(a,uint32(H))
bM=bL+kh
fo=bK-bL<<3
if fo==0{goto aY
}
kj=int32(*_u8(a,uint32(bM)))
fp=7-fo
kk=kj&base.I32_rotl(int32(-2),fp)
*_u8(a,uint32(bM))=uint8(kk)
kl= *_i32(a,uint32(H))
fq=kl+bL
km=int32(*_u8(a,uint32(fq)))
kn=int32(int64(km)|int64(fn<<(uint(fp)%32)))
*_u8(a,uint32(fq))=uint8(kn)
aZ: *_i32(a,uint32(H)+4)=bK+1
bN=8
I=b+bN
ko= *_i32(a,uint32(l0)+72)
fr=base.B2i32(ko!=bN)
bO= *_i32(a,uint32(I)+4)
bP=base.I32_div_s(bO,bN)
kp= *_i32(a,uint32(I))
bQ=bP+kp
fs=bO-bP<<3
if fs==0{goto a0
}
kr=int32(*_u8(a,uint32(bQ)))
ft=7-fs
ks=kr&base.I32_rotl(int32(-2),ft)
*_u8(a,uint32(bQ))=uint8(ks)
kt= *_i32(a,uint32(I))
fu=kt+bP
ku=int32(*_u8(a,uint32(fu)))
kv=int32(int64(ku)|int64(fr<<(uint(ft)%32)))
*_u8(a,uint32(fu))=uint8(kv)
a1: *_i32(a,uint32(I)+4)=bO+1
fv=int32(*_u8(a,uint32(l0)+69))
if fv==2{goto a2
}
fC=fv
a3:fD=int32(*_u8(a,uint32(l0)+77))
if fC&255==1{fJ=fD
goto a4
}
bU=fD
a5:fE=8
K=b+fE
fF=bU&255
bV= *_i32(a,uint32(K)+4)
bW=base.I32_div_s(bV,fE)
kF= *_i32(a,uint32(K))
bX=bW+kF
fG=bV-bW<<3
if fG==0{goto a6
}
kH=int32(*_u8(a,uint32(bX)))
fH=7-fG
kI=kH&base.I32_rotl(int32(-2),fH)
*_u8(a,uint32(bX))=uint8(kI)
kJ= *_i32(a,uint32(K))
fI=kJ+bW
kK=int32(*_u8(a,uint32(fI)))
kL=int32(int64(kK)|int64(fF<<(uint(fH)%32)))
*_u8(a,uint32(fI))=uint8(kL)
a7: *_i32(a,uint32(K)+4)=bV+1
fJ=bU
a4:kM= *_i32(a,uint32(l0)+80)
if kM!=2{goto a
}
kN= *_i32(a,uint32(l0)+84)
if kN!=2{goto a
}
kO= *_i32(a,uint32(l0)+88)
if kO!=2{goto a
}
fK=8
L=b+fK
fL=0
bY= *_i32(a,uint32(L)+4)
bZ=base.I32_div_s(bY,fK)
kP= *_i32(a,uint32(L))
b0=bZ+kP
fM=bY-bZ<<3
if fM==fL{goto a8
}
kR=int32(*_u8(a,uint32(b0)))
fN=7-fM
kS=kR&base.I32_rotl(int32(-2),fN)
*_u8(a,uint32(b0))=uint8(kS)
kT= *_i32(a,uint32(L))
fO=kT+bZ
kU=int32(*_u8(a,uint32(fO)))
kV=int32(int64(kU)|int64(fL<<(uint(fN)%32)))
*_u8(a,uint32(fO))=uint8(kV)
a9: *_i32(a,uint32(L)+4)=bY+1
ba:O=b+8
if fJ&255!=0{goto bb
}
k7= *_i32(a,uint32(l0)+80)
if k7!=1{goto j
}
k8= *_i32(a,uint32(l0)+84)
if k8!=13{goto j
}
k9= *_i32(a,uint32(l0)+88)
if k9==0{goto b
}
j:f2=8
P=b+f2
f3= *_i32(a,uint32(l0)+92)
b7= *_i32(a,uint32(P)+4)
b8=base.I32_div_s(b7,f2)
la= *_i32(a,uint32(P))
b9=b8+la
f4=b7-b8<<3
if f4==0{goto bc
}
lc=int32(*_u8(a,uint32(b9)))
f5=7-f4
ld=lc&base.I32_rotl(int32(-2),f5)
*_u8(a,uint32(b9))=uint8(ld)
le= *_i32(a,uint32(P))
f6=le+b8
lf=int32(*_u8(a,uint32(f6)))
lg=int32(int64(lf)|int64(f3<<(uint(f5)%32)))
*_u8(a,uint32(f6))=uint8(lg)
bd: *_i32(a,uint32(P)+4)=b7+1
lh=int32(*_u8(a,uint32(l0)+69))
if lh!=2{goto c
}
li= *_i32(a,uint32(l0)+72)
if li!=12{goto c
}
f7=8
Q=b+f7
f8= *_i32(a,uint32(l0)+96)
ca= *_i32(a,uint32(Q)+4)
cb=base.I32_div_s(ca,f7)
lj= *_i32(a,uint32(Q))
cc=cb+lj
f9=ca-cb<<3
if f9==0{goto be
}
ll=int32(*_u8(a,uint32(cc)))
ga=7-f9
lm=ll&base.I32_rotl(int32(-2),ga)
*_u8(a,uint32(cc))=uint8(lm)
ln= *_i32(a,uint32(Q))
gb=ln+cb
lo=int32(*_u8(a,uint32(gb)))
lp=int32(int64(lo)|int64(f8<<(uint(ga)%32)))
*_u8(a,uint32(gb))=uint8(lp)
bf: *_i32(a,uint32(Q)+4)=ca+1
lq= *_i32(a,uint32(l0)+96)
if lq==0{goto c
}
gc=8
R=b+gc
gd= *_i32(a,uint32(l0)+100)
cd= *_i32(a,uint32(R)+4)
ce=base.I32_div_s(cd,gc)
lr= *_i32(a,uint32(R))
cf=ce+lr
ge=cd-ce<<3
if ge==0{goto bg
}
lt=int32(*_u8(a,uint32(cf)))
gf=7-ge
lu=lt&base.I32_rotl(int32(-2),gf)
*_u8(a,uint32(cf))=uint8(lu)
lv= *_i32(a,uint32(R))
gg=lv+ce
lw=int32(*_u8(a,uint32(gg)))
lx=int32(int64(lw)|int64(gd<<(uint(gf)%32)))
*_u8(a,uint32(gg))=uint8(lx)
bh: *_i32(a,uint32(R)+4)=cd+1
c:ly= *_i32(a,uint32(l0)+96)
if ly!=1{goto b
}
lz= *_i32(a,uint32(l0)+100)
if lz!=1{goto b
}
lA= *_i32(a,uint32(l0)+104)
cg=2
bi:if 0<cg{goto bj
}
b:lB=int32(*_u8(a,uint32(l0)+108))
ch=lB
bk:ci= *_i32(a,uint32(O)+4)
cj=base.I32_div_s(ci,int32(8))
lC= *_i32(a,uint32(O))
ck=cj+lC
gj=ci-cj<<3
if gj==0{goto bl
}
lE=int32(*_u8(a,uint32(ck)))
gk=7-gj
lF=lE&base.I32_rotl(int32(-2),gk)
*_u8(a,uint32(ck))=uint8(lF)
lG= *_i32(a,uint32(O))
gl=lG+cj
lH=int32(*_u8(a,uint32(gl)))
lI=int32(int64(lH)|int64(ch<<(uint(gk)%32)))
*_u8(a,uint32(gl))=uint8(lI)
bm: *_i32(a,uint32(O)+4)=ci+1
gm=8
S=b+gm
gn=int32(*_u8(a,uint32(l0)+109))
cl= *_i32(a,uint32(S)+4)
cm=base.I32_div_s(cl,gm)
lJ= *_i32(a,uint32(S))
cn=cm+lJ
gp=cl-cm<<3
if gp==0{goto bn
}
lL=int32(*_u8(a,uint32(cn)))
gq=7-gp
lM=lL&base.I32_rotl(int32(-2),gq)
*_u8(a,uint32(cn))=uint8(lM)
lN= *_i32(a,uint32(S))
gr=lN+cm
lO=int32(*_u8(a,uint32(gr)))
lP=int32(int64(lO)|int64(gn<<(uint(gq)%32)))
*_u8(a,uint32(gr))=uint8(lP)
bo: *_i32(a,uint32(S)+4)=cl+1
co=b+8
lQ=int32(*_u8(a,uint32(co)+4))
if lQ&7==0{goto bp
}
Fn27475(m,co,1)
a=m.M
bq:gs= *_i32(a,uint32(b+8)+4)
m.G0=b+16
return int32(uint32(gs)>>3)+base.B2i32(gs&7!=0)
q:gK=int32(*_u8(a,uint32(l0)+289))
Fn27476(m,b+8,gK,5)
a=m.M
goto e
r:gM=cD<<7
*_u8(a,uint32(ac))=uint8(gM)
goto s
u:cH=1
cI=ad-cH
Fn27475(m,b+8,int32(uint32(gT)>>(uint(cI)%32))&cH)
a=m.M
ad=cI
goto t
w:cJ=1
cK=ae-cJ
Fn27475(m,b+8,int32(uint32(gU)>>(uint(cK)%32))&cJ)
a=m.M
ae=cK
goto v
x:gW=cM<<7
*_u8(a,uint32(ah))=uint8(gW)
goto y
z:cQ=b+8
cR= *_i32(a,uint32(l0)+264)
cS=base.I32_clz(cR)^31
ai=cS
br:if 0<ai{goto bs
}
aj=cS+1
bt:if 0<aj{goto bu
}
goto A
bs:cT=1
cU=ai-cT
Fn27475(m,cQ,int32(base.Ui32(int32(0))>>(uint(cU)%32))&cT)
a=m.M
ai=cU
goto br
bu:cV=1
cW=aj-cV
Fn27475(m,cQ,int32(uint32(cR)>>(uint(cW)%32))&cV)
a=m.M
aj=cW
goto bt
B:g4=cY<<7
*_u8(a,uint32(am))=uint8(g4)
goto C
E:c2=1
c3=an-c2
Fn27475(m,b+8,int32(uint32(hb-1)>>(uint(c3)%32))&c2)
a=m.M
an=c3
goto D
G:c4=1
c5=ao-c4
Fn27475(m,b+8,int32(uint32(hc)>>(uint(c5)%32))&c4)
a=m.M
ao=c5
goto F
I:c6=1
c7=ap-c6
Fn27475(m,b+8,int32(uint32(hd-1)>>(uint(c7)%32))&c6)
a=m.M
ap=c7
goto H
K:c8=1
c9=aq-c8
Fn27475(m,b+8,int32(uint32(he-1)>>(uint(c9)%32))&c8)
a=m.M
aq=c9
goto J
L:hg=db<<7
*_u8(a,uint32(at))=uint8(hg)
goto M
O:df=1
dg=au-df
Fn27475(m,b+8,int32(uint32(hm)>>(uint(dg)%32))&df)
a=m.M
au=dg
goto N
R:dh=1
di=aw-dh
Fn27475(m,b+8,int32(uint32(ho)>>(uint(di)%32))&dh)
a=m.M
aw=di
goto Q
S:dl=8
k=b+dl
dm=int32(*_u8(a,uint32(dj+321)))
ax= *_i32(a,uint32(k)+4)
ay=base.I32_div_s(ax,dl)
hr= *_i32(a,uint32(k))
az=ay+hr
dn=ax-ay<<3
if dn==0{goto bv
}
ht=int32(*_u8(a,uint32(az)))
do=7-dn
hu=ht&base.I32_rotl(int32(-2),do)
*_u8(a,uint32(az))=uint8(hu)
hv= *_i32(a,uint32(k))
dp=hv+ay
hw=int32(*_u8(a,uint32(dp)))
hx=int32(int64(hw)|int64(dm<<(uint(do)%32)))
*_u8(a,uint32(dp))=uint8(hx)
bw: *_i32(a,uint32(k)+4)=ax+1
goto T
bv:hs=dm<<7
*_u8(a,uint32(az))=uint8(hs)
goto bw
U:hA=ds<<7
*_u8(a,uint32(aC))=uint8(hA)
goto V
X:dx=1
dy=aD-dx
Fn27475(m,b+8,int32(uint32(hH)>>(uint(dy)%32))&dx)
a=m.M
aD=dy
goto W
Z:dz=1
dA=aE-dz
Fn27475(m,b+8,int32(uint32(hI)>>(uint(dA)%32))&dz)
a=m.M
aE=dA
goto Y
aa:hK=dC<<7
*_u8(a,uint32(aH))=uint8(hK)
goto ab
ac:hS=dJ<<7
*_u8(a,uint32(aK))=uint8(hS)
goto ad
af:dN=1
dO=aL-dN
Fn27475(m,b+8,int32(uint32(hZ-1)>>(uint(dO)%32))&dN)
a=m.M
aL=dO
goto ae
ah:dP=1
dQ=aM-dP
Fn27475(m,b+8,int32(uint32(h0-1)>>(uint(dQ)%32))&dP)
a=m.M
aM=dQ
goto ag
aj:dR=1
dS=aN-dR
Fn27475(m,b+8,int32(uint32(h1-1)>>(uint(dS)%32))&dR)
a=m.M
aN=dS
goto ai
al:dT=1
dU=aO-dT
Fn27475(m,b+8,int32(uint32(h2-1)>>(uint(dU)%32))&dT)
a=m.M
aO=dU
goto ak
an:dV=1
dW=aP-dV
Fn27475(m,b+8,int32(uint32(h4-1)>>(uint(dW)%32))&dV)
a=m.M
aP=dW
goto am
ao:h8=dY<<7
*_u8(a,uint32(aS))=uint8(h8)
goto ap
ar:d2=1
d3=aT-d2
Fn27475(m,b+8,int32(uint32(ig-2)>>(uint(d3)%32))&d2)
a=m.M
aT=d3
goto aq
at:d4=1
d5=aU-d4
Fn27475(m,b+8,int32(uint32(ih+(ii^-1))>>(uint(d5)%32))&d4)
a=m.M
aU=d5
goto as
au:il=d7<<7
*_u8(a,uint32(aX))=uint8(il)
goto av
aw:is=ec<<7
*_u8(a,uint32(a0))=uint8(is)
goto ax
ay:iz=eh<<7
*_u8(a,uint32(a3))=uint8(iz)
goto az
aA:iH=em<<7
*_u8(a,uint32(a6))=uint8(iH)
goto aB
aC:iO=er<<7
*_u8(a,uint32(a9))=uint8(iO)
goto aD
aE:iV=ew<<7
*_u8(a,uint32(bc))=uint8(iV)
goto aF
aG:i2=eB<<7
*_u8(a,uint32(bf))=uint8(i2)
goto aH
aI:i9=eG<<7
*_u8(a,uint32(bi))=uint8(i9)
goto aJ
aK:eK=8
z=b+eK
eL= *_i32(a,uint32(l0)+48)
bj= *_i32(a,uint32(z)+4)
bk=base.I32_div_s(bj,eK)
jg= *_i32(a,uint32(z))
bl=bk+jg
eM=bj-bk<<3
if eM==0{goto bx
}
ji=int32(*_u8(a,uint32(bl)))
eN=7-eM
jj=ji&base.I32_rotl(int32(-2),eN)
*_u8(a,uint32(bl))=uint8(jj)
jk= *_i32(a,uint32(z))
eO=jk+bk
jl=int32(*_u8(a,uint32(eO)))
jm=int32(int64(jl)|int64(eL<<(uint(eN)%32)))
*_u8(a,uint32(eO))=uint8(jm)
by: *_i32(a,uint32(z)+4)=bj+1
eP=8
A=b+eP
eQ= *_i32(a,uint32(l0)+52)
bm= *_i32(a,uint32(A)+4)
bn=base.I32_div_s(bm,eP)
jn= *_i32(a,uint32(A))
bo=bn+jn
eR=bm-bn<<3
if eR==0{goto bz
}
jp=int32(*_u8(a,uint32(bo)))
eS=7-eR
jq=jp&base.I32_rotl(int32(-2),eS)
*_u8(a,uint32(bo))=uint8(jq)
jr= *_i32(a,uint32(A))
eT=jr+bn
js=int32(*_u8(a,uint32(eT)))
jt=int32(int64(js)|int64(eQ<<(uint(eS)%32)))
*_u8(a,uint32(eT))=uint8(jt)
bA: *_i32(a,uint32(A)+4)=bm+1
goto aL
bx:jh=eL<<7
*_u8(a,uint32(bl))=uint8(jh)
goto by
bz:jo=eQ<<7
*_u8(a,uint32(bo))=uint8(jo)
goto bA
aM:eU=8
C=b+eU
eV=0
bp= *_i32(a,uint32(C)+4)
bq=base.I32_div_s(bp,eU)
jv= *_i32(a,uint32(C))
br=bq+jv
eW=bp-bq<<3
if eW==eV{goto bB
}
jx=int32(*_u8(a,uint32(br)))
eX=7-eW
jy=jx&base.I32_rotl(int32(-2),eX)
*_u8(a,uint32(br))=uint8(jy)
jz= *_i32(a,uint32(C))
eY=jz+bq
jA=int32(*_u8(a,uint32(eY)))
jB=int32(int64(jA)|int64(eV<<(uint(eX)%32)))
*_u8(a,uint32(eY))=uint8(jB)
bC: *_i32(a,uint32(C)+4)=bp+1
jC=int32(*_u8(a,uint32(l0)+56))
bs=jC
goto aN
bB:jw=0
*_u8(a,uint32(br))=uint8(jw)
goto bC
aO:jE=bs<<7
*_u8(a,uint32(bv))=uint8(jE)
goto aP
aQ:D=b+8
jL=int32(*_u8(a,uint32(l0)+59))
if jL!=2{goto bD
}
bz=1
bE:bA= *_i32(a,uint32(D)+4)
bB=base.I32_div_s(bA,int32(8))
jU= *_i32(a,uint32(D))
bC=bB+jU
e7=bA-bB<<3
if e7==0{goto bF
}
jW=int32(*_u8(a,uint32(bC)))
e8=7-e7
jX=jW&base.I32_rotl(int32(-2),e8)
*_u8(a,uint32(bC))=uint8(jX)
jY= *_i32(a,uint32(D))
e9=jY+bB
jZ=int32(*_u8(a,uint32(e9)))
j0=int32(int64(jZ)|int64(bz<<(uint(e8)%32)))
*_u8(a,uint32(e9))=uint8(j0)
bG: *_i32(a,uint32(D)+4)=bA+1
goto aR
bD:e2=8
E=b+e2
e3=0
bw= *_i32(a,uint32(E)+4)
bx=base.I32_div_s(bw,e2)
jM= *_i32(a,uint32(E))
by=bx+jM
e4=bw-bx<<3
if e4==e3{goto bH
}
jO=int32(*_u8(a,uint32(by)))
e5=7-e4
jP=jO&base.I32_rotl(int32(-2),e5)
*_u8(a,uint32(by))=uint8(jP)
jQ= *_i32(a,uint32(E))
e6=jQ+bx
jR=int32(*_u8(a,uint32(e6)))
jS=int32(int64(jR)|int64(e3<<(uint(e5)%32)))
*_u8(a,uint32(e6))=uint8(jS)
bI: *_i32(a,uint32(E)+4)=bw+1
jT=int32(*_u8(a,uint32(l0)+59))
bz=jT
goto bE
bH:jN=0
*_u8(a,uint32(by))=uint8(jN)
goto bI
bF:jV=bz<<7
*_u8(a,uint32(bC))=uint8(jV)
goto bG
aT:fa=1
fb=bD-fa
Fn27475(m,b+8,int32(uint32(j2)>>(uint(fb)%32))&fa)
a=m.M
bD=fb
goto aS
aU:j4=fd<<7
*_u8(a,uint32(bG))=uint8(j4)
goto aV
aW:kb=fi<<7
*_u8(a,uint32(bJ))=uint8(kb)
goto aX
aY:ki=fn<<7
*_u8(a,uint32(bM))=uint8(ki)
goto aZ
a0:kq=fr<<7
*_u8(a,uint32(bQ))=uint8(kq)
goto a1
a2:fw= *_i32(a,uint32(l0)+72)
if fw==8{goto bJ
}
fx=8
J=b+fx
fy=base.B2i32(fw!=10)
bR= *_i32(a,uint32(J)+4)
bS=base.I32_div_s(bR,fx)
kx= *_i32(a,uint32(J))
bT=bS+kx
fz=bR-bS<<3
if fz==0{goto bK
}
kz=int32(*_u8(a,uint32(bT)))
fA=7-fz
kA=kz&base.I32_rotl(int32(-2),fA)
*_u8(a,uint32(bT))=uint8(kA)
kB= *_i32(a,uint32(J))
fB=kB+bS
kC=int32(*_u8(a,uint32(fB)))
kD=int32(int64(kC)|int64(fy<<(uint(fA)%32)))
*_u8(a,uint32(fB))=uint8(kD)
bL: *_i32(a,uint32(J)+4)=bR+1
kE=int32(*_u8(a,uint32(l0)+69))
fC=kE
goto a3
bJ:kw=int32(*_u8(a,uint32(l0)+77))
bU=kw
goto a5
bK:ky=fy<<7
*_u8(a,uint32(bT))=uint8(ky)
goto bL
a6:kG=fF<<7
*_u8(a,uint32(bX))=uint8(kG)
goto a7
a:fP=8
N=b+fP
b1= *_i32(a,uint32(N)+4)
b2=base.I32_div_s(b1,fP)
kW= *_i32(a,uint32(N))
b3=b2+kW
fQ=b1-b2<<3
if fQ==0{goto bM
}
kY=int32(*_u8(a,uint32(b3)))
fR=7-fQ
kZ=kY&base.I32_rotl(int32(-2),fR)
*_u8(a,uint32(b3))=uint8(kZ)
k0= *_i32(a,uint32(N))
fS=k0+b2
k1=int32(*_u8(a,uint32(fS)))
k2=int32(int64(k1)|int64(int32(1)<<(uint(fR)%32)))
*_u8(a,uint32(fS))=uint8(k2)
bN: *_i32(a,uint32(N)+4)=b1+1
fT=8
k3= *_i32(a,uint32(l0)+80)
b4=fT
bO:if 0<b4{goto bP
}
fW=8
k4= *_i32(a,uint32(l0)+84)
b5=fW
bQ:if 0<b5{goto bR
}
fZ=8
k5= *_i32(a,uint32(l0)+88)
b6=fZ
bS:if 0<b6{goto bT
}
goto ba
a8:kQ=0
*_u8(a,uint32(b0))=uint8(kQ)
goto a9
bM:kX=128
*_u8(a,uint32(b3))=uint8(kX)
goto bN
bP:fU=1
fV=b4-fU
Fn27475(m,b+fT,int32(uint32(k3)>>(uint(fV)%32))&fU)
a=m.M
b4=fV
goto bO
bR:fX=1
fY=b5-fX
Fn27475(m,b+fW,int32(uint32(k4)>>(uint(fY)%32))&fX)
a=m.M
b5=fY
goto bQ
bT:f0=1
f1=b6-f0
Fn27475(m,b+fZ,int32(uint32(k5)>>(uint(f1)%32))&f0)
a=m.M
b6=f1
goto bS
bb:k6= *_i32(a,uint32(l0)+92)
ch=k6
goto bk
bc:lb=f3<<7
*_u8(a,uint32(b9))=uint8(lb)
goto bd
be:lk=f8<<7
*_u8(a,uint32(cc))=uint8(lk)
goto bf
bg:ls=gd<<7
*_u8(a,uint32(cf))=uint8(ls)
goto bh
bj:gh=1
gi=cg-gh
Fn27475(m,b+8,int32(uint32(lA)>>(uint(gi)%32))&gh)
a=m.M
cg=gi
goto bi
bl:lD=ch<<7
*_u8(a,uint32(ck))=uint8(lD)
goto bm
bn:lK=gn<<7
*_u8(a,uint32(cn))=uint8(lK)
goto bo
bp:Fn27476(m,co,128,8)
a=m.M
goto bq
}
func Fn29279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,bJ,b,p,bK,bL,bM,D,f,bN,E,F,aF,aG,q,bO int32
var bP,aH,bQ,c,G,aI,H,I,J,K,L,N,aJ,O,P,Q int32
var j,bR,bS,aK,aL,aM,aN,R,aO,aP,aQ,aR,S,T,U,r int32
var V,aS,W,X,Y,h,bT,bU,Z,aT,aa,g,ab,aU,ac,ad int32
var ae,af,ag,ah,ai,aj,aV,ak,al,aW,am,an,ao,ap,aq,ar int32
var bV,as,bW,aX,bX,aY,bY,bZ,s,t,at,aZ,au,b0,u,v int32
var w,b1,x,av,b2,y,k,b3,b4,b5,b6,b7,b8,b9,a0,ca int32
var a1,a2,cb,a3,a4,a5,a6,cc,a7,a8,cd,ce,a9,cf,l,z int32
var cg,ch,ci,aw,ax,ba,cj,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var bk,bl,ay,d,ck,az,cl,cm,bm,bn,bo,cn,bp,co,bq,br int32
var bs,bt,bu,bv,cp,bw,bx,by,bz,cq,cr,cs,ct,aA,bA,aB int32
var bB,bC,bD,bE,cu,bF,aC,bG,cv,cw,bH,cx,cy,A,bI,cz int32
var cA,e,aD,cB,cC,i int32
var B,cD,aE,C,cE,cF,n int64
o=0
bJ=m.G0
b=bJ-48
m.G0=b
p=2147483647
bK=int32(*_u8(a,uint32(l0)+uint32(_consts[138])))
if bK!=1{i=p
goto b
}
bL=int32(*_u8(a,uint32(l0)+uint32(_consts[139])))
if bL!=1{i=p
goto b
}
bM=int32(*_u8(a,uint32(l0)+uint32(_consts[140])))
if bM&253!=0{i=p
goto b
}
D=int32(*_u8(a,uint32(l2)))
f=int32(*_u8(a,uint32(D)+uint32(_consts[141])))
bN=int32(*_u8(a,uint32(D)+uint32(_consts[142])))
if f!=bN{i=p
goto b
}
E= *_i32(a,uint32(l1)+4)
F= *_i32(a,uint32(l1))
aF= *_i32(a,uint32(l2)+12)
aG= *_i32(a,uint32(aF))
q= *_i32(a,uint32(aF)+16)
bO= *_i32(a,uint32(l1)+uint32(_consts[143]))
bP= *_i32(a,uint32(bO)+140)
aH=1
bQ=m.G0
c=bQ-16
m.G0=c
G=f>>(uint(aH)%32)
if int32(uint32(bP)>>3)&aH!=0{goto h
}
S=aG
T=o
U=o
i:if f<=T{goto e
}
r=0
V=U
j:if f<=r{goto k
}
aS=0
W=r+S
X=aS
Y=aS
l:if Y!=2{goto m
}
bU= *_i32(a,uint32(l3))
Z= *_i32(a,uint32(c))
aT=8
*_i32(a,uint32(bU+V))=int32(uint32((Z^base.I32_rotr(Z,int32(16)))&-16711936)>>(uint(aT)%32))^base.I32_rotr(Z,aT)
r=r+2
V=V+4
goto j
b:m.G0=b+48
return i
e:aa=l3+12
ab=f>>2
ac=1
ae=G
ag=4
ai=o
g=ab
aU=ac
ad=ae
af=ag
ah=ai
n:if af<=f{goto o
}
a1=2
a2= *_i32(a,uint32(l3+aU<<(uint(a1)%32)))
cb=int32(*_u16(a,uint32(a2)))
a3= -65536
a4=base.I32_ctz(f)-a1
if 6<=uint32(a4){goto p
}
a5=a4<<16
q:if base.I32_popcnt(f)!=1{goto r
}
a6=a5
s: *_i32(a,uint32(b+44))=cb|a6
cc= *_i32(a,uint32(a2))
*_i32(a,uint32(b+40))=cc
m.G0=c+16
a8=l3+8
cd= *_i32(a,uint32(a8))
ce= *_i32(a,uint32(b)+44)
a9= *_i32(a,uint32(cd+ce<<2))
if a9!=0{goto t
}
l=0
u:if l<2{i=2147483647
goto b
}
z=l2+48
cg= *_i32(a,uint32(l0)+uint32(_consts[144]))
ch= *_i32(a,uint32(a8))
ci= *_i32(a,uint32(b)+44)
aw= *_i32(a,uint32(ch+ci<<2))
ax=b+32
*_i64(a,uint32(ax))=0
if aw==0{goto f
}
ba= *_i32(a,uint32(aw)+8)
if ba==0{goto f
}
*_i32(a,uint32(ax)+4)=ba
cj= *_i32(a,uint32(aw)+12)
*_i32(a,uint32(ax))=cj
f:bb=5
bc=E<<(uint(bb)%32)
bd=f<<3
be=F<<(uint(bb)%32)
bf=64
if uint32(bf)<=uint32(l){goto v
}
bg=l
w:if cg!=0{goto x
}
bh=l
y:bi=2
bj=4
bk=E>>(uint(bj)%32)-bj
bl=int32(1)<<(uint(D)%32)
ay=bh
d=2147483647
z:if ay==0{i=d
goto b
}
ck= *_i32(a,uint32(b)+40)
az= *_i32(a,uint32(b+32))
cl= *_i32(a,uint32(az)+4)
if ck!=cl{e=d
goto a
}
cm=int32(*_u16(a,uint32(az)+2))
bm=cm-F<<(uint(bi)%32)
bn=base.I32_extend16_s(bm<<3)
bo=be+bn
cn= *_i32(a,uint32(l1)+4024)
bp=cn<<5
if bo<bp{e=d
goto a
}
co=int32(*_u16(a,uint32(az)))
bq=co-E<<(uint(bi)%32)
br=base.I32_extend16_s(bq<<3)
bs=bc+br
bt= *_i32(a,uint32(l1)+4032)
bu=bt<<5
if bs<bu{e=d
goto a
}
bv=bn+(be+bd)
cp= *_i32(a,uint32(l1)+4028)
if cp<<5<bv{e=d
goto a
}
bw=br+(bc+bd)
bx= *_i32(a,uint32(l1)+4036)
if bx<<5<bw{e=d
goto a
}
by= *_i32(a,uint32(l0)+uint32(_consts[145]))
bz= *_i32(a,uint32(by)+36)
cq=int32(*_u8(a,uint32(l1)+12))
if cq!=1{goto c
}
cr=int32(*_u8(a,uint32(by)+77))
if cr!=0{goto c
}
if bl&65539==0{goto g
}
cs= *_i32(a,uint32(l1)+1356)
if cs==0{goto g
}
if bs<bu+32{e=d
goto a
}
g:if bl&131077==0{goto c
}
ct= *_i32(a,uint32(l1)+1360)
if ct==0{goto c
}
if bo<bp+32{e=d
goto a
}
c:aA=F>>(uint(bz)%32)
bA=int32(4)<<(uint(bz)%32)
aB=base.I32_div_s(bv>>3-1,bA)
if aA<aB{e=d
goto a
}
bB=1
bC=(bx+(bt^-1))>>4+bB
bD=(bw>>3-bB)>>6
if bC*aA+bk<=aB*bC+bD{e=d
goto a
}
if 64<bA{goto A
}
bE=5
B:if(aA-aB)*bE+bk<=bD{e=d
goto a
}
*_u16(a,uint32(b)+28)=uint16(bm)
*_u16(a,uint32(b)+30)=uint16(bq)
cu= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+12)=cu
bF=b+12
aC=0
bG=int32(*_i16(a,uint32(bF)+2))
cv= *_i32(a,uint32(z))
if bG<cv{A=aC
goto d
}
cw= *_i32(a,uint32(z)+4)
if cw<bG{A=aC
goto d
}
bH=int32(*_i16(a,uint32(bF)))
cx= *_i32(a,uint32(z)+8)
if bH<cx{A=aC
goto d
}
cy= *_i32(a,uint32(z)+12)
A=base.B2i32(bH<=cy)
d:if A==0{e=d
goto a
}
bI=Fn29278(m,l2,b+28,b+16)
a=m.M
cz=m.ExcPending
if cz!=0{goto C
}
if d<=bI{e=d
goto a
}
cA= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l4))=cA
e=bI
a:aD=b+32
cB= *_i32(a,uint32(aD))
cC= *_i32(a,uint32(aD)+4)
*_i32(a,uint32(aD))=cB+cC
ay=ay-1
d=e
goto z
h:aI=2
H=0
I=aG<<1
J=o
D:if f<=H{goto e
}
K=0
L=I
N=J
E:if f<=K{goto F
}
aJ=0
O=L
P=aJ
Q=aJ
G:if Q!=2{goto H
}
bS= *_i32(a,uint32(l3))
aK=int32(*_u16(a,uint32(c)))
aL=int32(*_u16(a,uint32(c)+2))
aM=int32(*_u16(a,uint32(c)+4))
aN=int32(*_u16(a,uint32(c)+6))
R=8
aO=65280
aP=16
aQ=16711680
*_i32(a,uint32(bS+N))=aN&255|(aM<<(uint(R)%32)&aO|(aL<<(uint(aP)%32)&aQ|aK<<24))^(aM&aO|(aL<<(uint(R)%32)&aQ|aK<<(uint(aP)%32)&-16777216)|int32(uint32(aN)>>(uint(R)%32)))
aR=4
K=K+2
L=L+aR
N=N+aR
goto E
F:H=H+2
I=q<<(uint(aI)%32)+I
J=G<<(uint(aI)%32)+J
goto D
H:j=0
I:if j!=4{bR=int32(*_u16(a,uint32(O+j)))
*_u16(a,uint32(j+(c+P<<1)))=uint16(bR)
j=j+2
goto I
}
O=O+q<<1
P=P+2
Q=Q+1
goto G
k:S=S+q<<1
T=T+2
U=G<<2+U
goto i
m:h=0
J:if h!=2{bT=int32(*_u8(a,uint32(W+h)))
*_u8(a,uint32(h+(c+X)))=uint8(bT)
h=h+1
goto J
}
W=W+q
X=h+X
Y=Y+1
goto l
K:a7=1
ab=g>>(uint(a7)%32)
ac=al
ae=g
ag=af<<(uint(a7)%32)
ai=al
g=ab
aU=ac
ad=ae
af=ag
ah=ai
goto n
o:aj=0
if aj<g{goto L
}
aV=aj
M:ak=2
al=ah^1
aW=0
am=aW
an=aW
ao=aj
N:if an==aV{goto K
}
ap=g
aq=am<<2
ar=ao
O:if ap==0{goto P
}
bV= *_i32(a,uint32(l3+ah<<(uint(ak)%32)))
as=bV+ar
bW= *_i32(a,uint32(as))
*_i32(a,uint32(c))=bW
aX=4
bX= *_i32(a,uint32(as+aX))
*_i32(a,uint32(c)+4)=bX
aY=as+ad<<(uint(ak)%32)
bY= *_i32(a,uint32(aY))
*_i32(a,uint32(c)+8)=bY
bZ= *_i32(a,uint32(aY+aX))
*_i32(a,uint32(c)+12)=bZ
s=c
t=16
B=4294967295
at=c
Q:if at&7!=0{goto R
}
aZ=0
S:if aZ!=0{goto T
}
u=s
v=t
aE=B
U:if uint32(v)<=7{goto V
}
cF= *_i64(a,uint32(u))
n=cF^aE
x=base.I32_wrap_i64(n)
av=1020
b2= *_i32(a,uint32(l3+6156+int32(uint32(x)>>6)&av))
y=255
k=2
b3= *_i32(a,uint32(l3+7180+x&y<<(uint(k)%32)))
b4= *_i32(a,uint32(l3+5132+int32(uint32(x)>>14)&av))
b5= *_i32(a,uint32(l3+4108+int32(uint32(x)>>22)&av))
b6= *_i32(a,uint32(l3+3084+base.I32_wrap_i64(int64(uint64(n)>>32))&y<<(uint(k)%32)))
b7= *_i32(a,uint32(l3+2060+base.I32_wrap_i64(int64(uint64(n)>>40))&y<<(uint(k)%32)))
b8= *_i32(a,uint32(l3+1036+base.I32_wrap_i64(int64(uint64(n)>>48))&y<<(uint(k)%32)))
b9= *_i32(a,uint32(aa+base.I32_wrap_i64(int64(uint64(n)>>56))<<(uint(k)%32)))
a0=8
u=u+a0
v=v-a0
aE=base.I64_extend_i32_u(b2^b3^b4^b5^b6^b7^b8^b9)
goto U
L:aV=g
goto M
P:am=am+g
an=an+1
ao=ao+ad<<3
goto N
W:ca= *_i32(a,uint32(l3+al<<(uint(ak)%32)))
*_i32(a,uint32(ca+aq))=base.I32_wrap_i64(C)^ -1
ap=ap-1
aq=aq+4
ar=ar+8
goto O
R:aZ=t
goto S
T:au=1
b0=int32(*_u8(a,uint32(s)))
cD=int64(*_u32(a,uint32(aa+(b0^base.I32_wrap_i64(B)&255)<<2)))
s=s+au
t=t-au
B=cD^int64(uint64(B)>>8)
at=at+au
goto Q
V:C=aE
w=0
X:if base.B2i32(v==w)!=0{goto W
}
b1=int32(*_u8(a,uint32(u+w)))
cE=int64(*_u32(a,uint32(aa+(b1^base.I32_wrap_i64(C)&255)<<2)))
C=cE^int64(uint64(C)>>8)
w=w+1
goto X
p:a5=a3
goto q
r:a6=a3
goto s
t:cf= *_i32(a,uint32(a9))
l=cf
goto u
v:bg=bf
goto w
x:bh=bg
goto y
A:bE=6
goto B
C:return 0
}
func Fn29406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var cJ,g,cK,a3,s,t,a4,cL,cM,a5,a6,i,cN,al,u,am int32
var v,cO,an,a7,cP,cQ,a8,j,cR,ao,H,ap,a9,k,cS,aq int32
var I,ar,ba,cT,bb,cU,w,cV,x,J,K,L,N,as,bc,cW int32
var y,O,cX,z,P,Q,A,cY,B,R,bd,be,bf,cZ,c0,bg int32
var c1,c2,bh,bi,c3,bj,bk,c4,c5,bl,S,T,c6,c7,l,bm int32
var at,bn,C,U,au,av,c8,bo,aw,c9,da,db,dc,dd,ax,bp int32
var bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,bL,bM,bN,V,W,bO,de,bP,bQ,bR,df int32
var bS,bT,X,Y,D,ay,bU,bV,Z,E,az,aA,aB,aC,aD,dg int32
var dh,bW,F,bX,bY,bZ,b0,h,di,dj,aE,b1,b2,aF,b3,dk int32
var b4,dl,b5,G,aa,aG,aH,dm,b6,dn,aI,do,dp,b7,dq,dr int32
var b,aJ,ab,b8,b9,ca,n,cb,cc,aK,cd,aL,aM,ce,ac,c float32
var aN,ad,cf,cg,ch,o,ci,cj,aO,ck,aP,aQ,cl,ae,d,aR float32
var af,cm,cn,co,p,cp,cq,aS,cr,aT,aU,cs,ag,e,aV,ah float32
var ct,cu,cv,q,cw,cx,aW,cy,aX,aY,cz,ai,f,aZ,aj,cA float32
var cB,cC,r,cD,cE,a0,cF,a1,a2,cG,ak,cH,cI float32
cJ=m.G0
g=cJ-16
m.G0=g
cK= *_i32(a,uint32(l0)+uint32(_consts[146]))
if cK!=0{goto H
}
a3=1
I: *_i32(a,uint32(g)+12)=a3
s=int32(*_u8(a,uint32(l5)+uint32(_consts[147])))
t=int32(*_u8(a,uint32(l5)+uint32(_consts[148])))
a4=l7&1
if a4==0{goto l
}
cL= *_i32(a,uint32(l2)+92)
if cL!=0{goto l
}
Fn29408(m,l0,l1,l2,l3,l4,l5,g+12,1,l2+52,l2+56)
a=m.M
cM=m.ExcPending
if cM!=0{goto d
}
*_i32(a,uint32(l2)+92)=1
l:a5=l7&2
if a5==0{goto m
}
a6=255
switch l5{case 0:i=l5
goto a
case 1,2,4,5,7,8:al=a6
goto n
case 3:goto J
case 6:goto K
case 9:goto L
default:}
switch l5-12{case 0:goto M
default:al=a6
case 3:goto N
}
n:u=0
am=l2+4
O:if u==4{goto m
}
v= *_i32(a,uint32(am))
cO= *_i32(a,uint32(v)+92)
if cO==0{goto P
}
Q:u=u+1
am=am+4
goto O
H:a3=7
goto I
d:return
m:cQ= *_i32(a,uint32(l2)+96)
if cQ!=0{goto e
}
if uint32(l7)<4{goto e
}
a8=255
switch l5{case 0:j=l5
goto b
case 1,2,4,5,7,8:ao=a8
goto o
case 3:goto R
case 6:goto S
case 9:goto T
default:}
switch l5-12{case 0:goto U
default:ao=a8
case 3:goto V
}
o:H= -16
ap=0
W:if H==0{goto X
}
bb=l2+H
Fn29408(m,l0,l1,l2,int32(uint32(ap)>>1)+l3,l4,ao,g+12,0,bb+76,bb+80)
a=m.M
cU=m.ExcPending
if cU!=0{goto d
}
H=H+8
ap=ap+s
goto W
a:cN=int32(*_u8(a,uint32(i)+uint32(_consts[149])))
al=cN
goto n
N:i=5
goto a
M:i=4
goto a
L:i=3
goto a
K:i=2
goto a
J:i=1
goto a
P:an=1
if u&an!=0{goto Y
}
a7=0
Z:Fn29408(m,l0,l1,v,int32(uint32(int32(uint32(u)>>(uint(an)%32))*s)>>(uint(an)%32))+l3,a7+l4,al,g+12,1,v+52,v+56)
a=m.M
cP=m.ExcPending
if cP!=0{goto d
}
*_i32(a,uint32(v)+92)=1
goto Q
Y:a7=int32(uint32(t)>>1)
goto Z
e:if l6!=0{goto aa
}
ab:m.G0=g+16
return
b:cR=int32(*_u8(a,uint32(j)+uint32(_consts[150])))
ao=cR
goto o
V:j=5
goto b
U:j=4
goto b
T:j=3
goto b
S:j=2
goto b
R:j=1
goto b
X:a9=255
switch l5{case 0:k=l5
goto c
case 1,2,4,5,7,8:aq=a9
goto p
case 3:goto ac
case 6:goto ad
case 9:goto ae
default:}
switch l5-12{case 0:goto af
default:aq=a9
case 3:goto ag
}
p:I= -16
ar=0
ah:if I==0{goto ai
}
ba=l2+I
Fn29408(m,l0,l1,l2,l3,int32(uint32(ar)>>1)+l4,aq,g+12,0,ba+92,ba+96)
a=m.M
cT=m.ExcPending
if cT!=0{goto d
}
I=I+8
ar=ar+t
goto ah
c:cS=int32(*_u8(a,uint32(k)+uint32(_consts[151])))
aq=cS
goto p
ag:k=5
goto c
af:k=4
goto c
ae:k=3
goto c
ad:k=2
goto c
ac:k=1
goto c
ai: *_i32(a,uint32(l2)+96)=1
goto e
aa:if a4==0{goto aj
}
w=0
ak:if w==8{goto al
}
cV= *_i32(a,uint32(w+(l2+52)))
b=base.F32_convert_i32_u(cV)
aJ=float32(0)
x=base.I32_reinterpret_f32(b)
if x<=1054086095{goto am
}
if uint32(x)<=2139095039{goto q
}
ac=b
f: *_f32(a,uint32(l6+w))=ac
w=w+4
goto ak
r:if a5!=0{goto an
}
Q=K
ao:if uint32(l7)<4{bd=Q
goto s
}
A=0
ap:if A==32{goto aq
}
cY= *_i32(a,uint32(A+(l2+60)))
e=base.F32_convert_i32_u(cY)
aV=float32(0)
B=base.I32_reinterpret_f32(e)
if B<=1054086095{goto ar
}
if uint32(B)<=2139095039{goto t
}
ai=e
g: *_f32(a,uint32(A+(l6+Q<<2)))=ai
A=A+4
goto ap
aj:K=0
goto r
al:K=2
goto r
u:ac=ce
goto f
v:aK=base.F32_div(n,base.F32_add(n,float32(2)))
cd=base.F32_mul(n,base.F32_mul(n,float32(0.5)))
aL=base.F32_mul(aK,aK)
aM=base.F32_mul(aL,aL)
ce=base.F32_add(base.F32_mul(cb,float32(0.6931381)),base.F32_add(n,base.F32_sub(base.F32_add(base.F32_mul(aK,base.F32_add(cd,base.F32_add(base.F32_mul(aL,base.F32_add(base.F32_mul(aM,float32(0.28498787)),float32(0.6666666))),base.F32_mul(aM,base.F32_add(base.F32_mul(aM,float32(0.24279079)),float32(0.40000972)))))),cc),cd)))
goto u
q:ab=base.F32_add(b,float32(1))
J=base.I32_reinterpret_f32(ab)+4913933
if uint32(J)<=1275068415{goto as
}
b9=aJ
at:ca=base.F32_convert_i32_s(int32(uint32(J)>>23)-127)
n=base.F32_add(base.F32_reinterpret_i32(J&8388607+1060439283),float32(-1))
cb=ca
cc=base.F32_add(base.F32_mul(ca,float32(9.058001e-06)),b9)
goto v
am:if 3212836864<=uint32(x){goto au
}
if uint32(x<<1)<1728053248{goto av
}
if 3197498906<=uint32(x){goto q
}
n=b
cb=aJ
cc=aJ
goto v
au:if base.F32_eq(b,float32(-1))!=0{ce=math.Float32frombits(uint32(0xff800000))
goto u
}
ac=base.F32_div(base.F32_sub(b,b),float32(0))
goto f
av:ac=b
goto f
as:if 1082130431<uint32(J){goto aw
}
b8=base.F32_sub(b,base.F32_add(ab,float32(-1)))
ax:b9=base.F32_div(b8,ab)
goto at
aw:b8=base.F32_add(base.F32_sub(b,ab),float32(1))
goto ax
an:L=l6+K<<2
N=0
as=l2+4
ay:if N== -8{Q=K-N
goto ao
}
bc= *_i32(a,uint32(as))
cW= *_i32(a,uint32(bc)+52)
c=base.F32_convert_i32_u(cW)
aN=float32(0)
y=base.I32_reinterpret_f32(c)
if y<=1054086095{goto az
}
if uint32(y)<=2139095039{goto w
}
ae=c
h: *_f32(a,uint32(L))=ae
cX= *_i32(a,uint32(bc)+56)
d=base.F32_convert_i32_u(cX)
aR=float32(0)
z=base.I32_reinterpret_f32(d)
if z<=1054086095{goto aA
}
if uint32(z)<=2139095039{goto x
}
ag=d
i: *_f32(a,uint32(L+4))=ag
L=L+8
N=N-2
as=as+4
goto ay
y:ae=cl
goto h
z:aO=base.F32_div(o,base.F32_add(o,float32(2)))
ck=base.F32_mul(o,base.F32_mul(o,float32(0.5)))
aP=base.F32_mul(aO,aO)
aQ=base.F32_mul(aP,aP)
cl=base.F32_add(base.F32_mul(ci,float32(0.6931381)),base.F32_add(o,base.F32_sub(base.F32_add(base.F32_mul(aO,base.F32_add(ck,base.F32_add(base.F32_mul(aP,base.F32_add(base.F32_mul(aQ,float32(0.28498787)),float32(0.6666666))),base.F32_mul(aQ,base.F32_add(base.F32_mul(aQ,float32(0.24279079)),float32(0.40000972)))))),cj),ck)))
goto y
w:ad=base.F32_add(c,float32(1))
O=base.I32_reinterpret_f32(ad)+4913933
if uint32(O)<=1275068415{goto aB
}
cg=aN
aC:ch=base.F32_convert_i32_s(int32(uint32(O)>>23)-127)
o=base.F32_add(base.F32_reinterpret_i32(O&8388607+1060439283),float32(-1))
ci=ch
cj=base.F32_add(base.F32_mul(ch,float32(9.058001e-06)),cg)
goto z
az:if 3212836864<=uint32(y){goto aD
}
if uint32(y<<1)<1728053248{goto aE
}
if 3197498906<=uint32(y){goto w
}
o=c
ci=aN
cj=aN
goto z
aD:if base.F32_eq(c,float32(-1))!=0{cl=math.Float32frombits(uint32(0xff800000))
goto y
}
ae=base.F32_div(base.F32_sub(c,c),float32(0))
goto h
aE:ae=c
goto h
aB:if 1082130431<uint32(O){goto aF
}
cf=base.F32_sub(c,base.F32_add(ad,float32(-1)))
aG:cg=base.F32_div(cf,ad)
goto aC
aF:cf=base.F32_add(base.F32_sub(c,ad),float32(1))
goto aG
A:ag=cs
goto i
B:aS=base.F32_div(p,base.F32_add(p,float32(2)))
cr=base.F32_mul(p,base.F32_mul(p,float32(0.5)))
aT=base.F32_mul(aS,aS)
aU=base.F32_mul(aT,aT)
cs=base.F32_add(base.F32_mul(cp,float32(0.6931381)),base.F32_add(p,base.F32_sub(base.F32_add(base.F32_mul(aS,base.F32_add(cr,base.F32_add(base.F32_mul(aT,base.F32_add(base.F32_mul(aU,float32(0.28498787)),float32(0.6666666))),base.F32_mul(aU,base.F32_add(base.F32_mul(aU,float32(0.24279079)),float32(0.40000972)))))),cq),cr)))
goto A
x:af=base.F32_add(d,float32(1))
P=base.I32_reinterpret_f32(af)+4913933
if uint32(P)<=1275068415{goto aH
}
cn=aR
aI:co=base.F32_convert_i32_s(int32(uint32(P)>>23)-127)
p=base.F32_add(base.F32_reinterpret_i32(P&8388607+1060439283),float32(-1))
cp=co
cq=base.F32_add(base.F32_mul(co,float32(9.058001e-06)),cn)
goto B
aA:if 3212836864<=uint32(z){goto aJ
}
if uint32(z<<1)<1728053248{goto aK
}
if 3197498906<=uint32(z){goto x
}
p=d
cp=aR
cq=aR
goto B
aJ:if base.F32_eq(d,float32(-1))!=0{cs=math.Float32frombits(uint32(0xff800000))
goto A
}
ag=base.F32_div(base.F32_sub(d,d),float32(0))
goto i
aK:ag=d
goto i
aH:if 1082130431<uint32(P){goto aL
}
cm=base.F32_sub(d,base.F32_add(af,float32(-1)))
aM:cn=base.F32_div(cm,af)
goto aI
aL:cm=base.F32_add(base.F32_sub(d,af),float32(1))
goto aM
s:be= *_i32(a,uint32(l0)+uint32(_consts[152]))
*_i32(a,uint32(l1)+uint32(_consts[153]))=be
bf=be*l3+l4
cZ= *_i32(a,uint32(l0)+uint32(_consts[154]))
*_i32(a,uint32(l1)+uint32(_consts[155]))=bf+cZ
c0= *_i32(a,uint32(l0)+uint32(_consts[156]))
bg=c0+bf<<2
*_i32(a,uint32(l1)+uint32(_consts[157]))=bg
c1= *_i32(a,uint32(l0)+uint32(_consts[158]))
c2=int32(*_u8(a,uint32(l0)+uint32(_consts[159])))
bh=int32(*_u8(a,uint32(c2)+uint32(_consts[148])))
bi=base.I32_div_s(l3,bh)
c3= *_i32(a,uint32(l0)+uint32(_consts[160]))
bj=160
bk=base.I32_div_s(l4,bh)
*_i32(a,uint32(bg))=c1+bi*c3*bj+bk*bj
c4= *_i32(a,uint32(l0)+uint32(_consts[161]))
c5= *_i32(a,uint32(l0)+uint32(_consts[162]))
bl=84
*_i32(a,uint32(l1)+uint32(_consts[163]))=c4+c5*bi*bl+bk*bl
S=0
T= *_i32(a,uint32(l0)+uint32(_consts[164]))
c6= *_i32(a,uint32(l0)+uint32(_consts[145]))
c7=int32(*_u8(a,uint32(c6)+77))
if c7!=0{goto aN
}
l=3
aO:bm=3
if bm<=l{goto aP
}
at=l
aQ:if at<S{goto aR
}
bn=at
aS:C=l1+248
U=S
au=T+1268
aT:if U==bn{goto aU
}
av=4
c8= *_i32(a,uint32(au))
bo=0
aw=base.B2i32(bo<U)<<2
c9= *_i32(a,uint32(T+1244+aw))
da= *_i32(a,uint32(aw+(T+1252)))
db= *_i32(a,uint32(aw+(T+1260)))
dc= *_i32(a,uint32(C-av))
dd= *_i32(a,uint32(C))
Fn26793(m,C+av,l5,c8,c9,da,db,l3,l4,bo,dc,dd)
a=m.M
C=C+1336
U=U+1
au=au+av
goto aT
aq:bd=Q+8
goto s
C:ai=cz
goto g
D:aW=base.F32_div(q,base.F32_add(q,float32(2)))
cy=base.F32_mul(q,base.F32_mul(q,float32(0.5)))
aX=base.F32_mul(aW,aW)
aY=base.F32_mul(aX,aX)
cz=base.F32_add(base.F32_mul(cw,float32(0.6931381)),base.F32_add(q,base.F32_sub(base.F32_add(base.F32_mul(aW,base.F32_add(cy,base.F32_add(base.F32_mul(aX,base.F32_add(base.F32_mul(aY,float32(0.28498787)),float32(0.6666666))),base.F32_mul(aY,base.F32_add(base.F32_mul(aY,float32(0.24279079)),float32(0.40000972)))))),cx),cy)))
goto C
t:ah=base.F32_add(e,float32(1))
R=base.I32_reinterpret_f32(ah)+4913933
if uint32(R)<=1275068415{goto aV
}
cu=aV
aW:cv=base.F32_convert_i32_s(int32(uint32(R)>>23)-127)
q=base.F32_add(base.F32_reinterpret_i32(R&8388607+1060439283),float32(-1))
cw=cv
cx=base.F32_add(base.F32_mul(cv,float32(9.058001e-06)),cu)
goto D
ar:if 3212836864<=uint32(B){goto aX
}
if uint32(B<<1)<1728053248{goto aY
}
if 3197498906<=uint32(B){goto t
}
q=e
cw=aV
cx=aV
goto D
aX:if base.F32_eq(e,float32(-1))!=0{cz=math.Float32frombits(uint32(0xff800000))
goto C
}
ai=base.F32_div(base.F32_sub(e,e),float32(0))
goto g
aY:ai=e
goto g
aV:if 1082130431<uint32(R){goto aZ
}
ct=base.F32_sub(e,base.F32_add(ah,float32(-1)))
a0:cu=base.F32_div(ct,ah)
goto aW
aZ:ct=base.F32_add(base.F32_sub(e,ah),float32(1))
goto a0
aN:l=1
goto aO
aU:ax= *_i32(a,uint32(l0)+uint32(_consts[165]))
bp=2
bq=8-(ax+l3<<(uint(bp)%32))
br=l3+s
bs= -8-br<<(uint(bp)%32)
if bs<bq{goto a1
}
bt=bs
a2: *_i32(a,uint32(l1)+uint32(_consts[166]))=bt
bu=2
bv=8-(ax+l4<<(uint(bu)%32))
bw=l4+t
bx= -8-bw<<(uint(bu)%32)
if bx<bv{goto a3
}
by=bx
a4: *_i32(a,uint32(l1)+uint32(_consts[167]))=by
bz=8
bA=ax-bz
bB= *_i32(a,uint32(l0)+uint32(_consts[168]))
bC=bB-l3
bD=2
bE=bA+(bC-s)<<(uint(bD)%32)
bF=bC<<(uint(bD)%32)+bz
if bE<bF{goto a5
}
bG=bF
a6: *_i32(a,uint32(l1)+uint32(_consts[169]))=bG
bH= *_i32(a,uint32(l0)+uint32(_consts[170]))
bI=bH-l4
bJ=2
bK=(bI-t)<<(uint(bJ)%32)+bA
bL=bI<<(uint(bJ)%32)+8
if bK<bL{goto a7
}
bM=bL
a8: *_i32(a,uint32(l1)+uint32(_consts[171]))=bM
bN=2
V=S
a9:if base.B2i32(V==l*1336)==0{goto ba
}
*_i32(a,uint32(l1)+228)=l4
*_i32(a,uint32(l1)+224)=l3
X=5
*_i32(a,uint32(l1)+uint32(_consts[172]))=(bB-br)<<(uint(X)%32)
Y=0
*_i32(a,uint32(l1)+uint32(_consts[173]))=Y-l3<<(uint(X)%32)
*_i32(a,uint32(l1)+uint32(_consts[174]))=(bH-bw)<<(uint(X)%32)
*_i32(a,uint32(l1)+uint32(_consts[175]))=Y-l4<<(uint(X)%32)
D= *_i32(a,uint32(l0)+uint32(_consts[176]))
*_i32(a,uint32(l1)+uint32(_consts[177]))=D
if Y<l{goto bb
}
ay=Y
bc:if 3<=ay{goto bd
}
bU=ay
be:bV=int32(1)<<(uint(l5)%32)
Z=0
E=Z
az=Z
aA=D+40
bf:if E!=bU*72{goto bg
}
h=l6+bd<<2
di= *_i32(a,uint32(l1)+uint32(_consts[178]))
dj= *_i32(a,uint32(l1)+uint32(_consts[179]))
switch dj-8{case 0:aE=25073424
goto j
default:b4=65535
case 2:goto bh
case 4:goto bi
}
bj:dl= *_i32(a,uint32(l1)+uint32(_consts[179]))
b5=base.I32_extend16_s(b4)>>(uint(dl-8)%32)
f=base.F32_mul(base.F32_convert_i32_u(b5*b5),float32(0.00390625))
aZ=float32(0)
G=base.I32_reinterpret_f32(f)
if G<=1054086095{goto bk
}
if uint32(G)<=2139095039{goto E
}
ak=f
k: *_f32(a,uint32(h))=ak
aG= *_i32(a,uint32(l1)+uint32(_consts[180]))
aH= *_i32(a,uint32(l1)+uint32(_consts[181]))
if aH!=0{goto bl
}
b6=l5
bm:if aG!=0{goto bn
}
aI=l5
bo:if aG!=0{goto bp
}
cH=float32(0)
bq: *_f32(a,uint32(h+16))=cH
if aH!=0{goto br
}
cI=float32(0)
bs: *_f32(a,uint32(h+4))=cI
do=int32(*_u8(a,uint32(aI)+uint32(_consts[182])))
*_f32(a,uint32(h+24))=base.F32_convert_i32_u(do)
dp=int32(*_u8(a,uint32(aI)+uint32(_consts[183])))
*_f32(a,uint32(h+20))=base.F32_convert_i32_u(dp)
b7=b6&255
dq=int32(*_u8(a,uint32(b7)+uint32(_consts[182])))
*_f32(a,uint32(h+12))=base.F32_convert_i32_u(dq)
dr=int32(*_u8(a,uint32(b7)+uint32(_consts[183])))
*_f32(a,uint32(h+8))=base.F32_convert_i32_u(dr)
goto ab
aP:at=bm
goto aQ
aR:bn=S
goto aS
a1:bt=bq
goto a2
a3:by=bv
goto a4
a5:bG=bE
goto a6
a7:bM=bK
goto a8
ba:W=l1+V
bO=4
de= *_i32(a,uint32(W+248))
bP=int32(uint32(s<<(uint(bN)%32))>>(uint(de)%32))&255
if uint32(bP)<=uint32(bO){goto bt
}
bQ=bP
bu: *_u8(a,uint32(W+357))=uint8(bQ)
bR=4
df= *_i32(a,uint32(W+244))
bS=int32(uint32(t<<(uint(bN)%32))>>(uint(df)%32))&255
if uint32(bS)<=uint32(bR){goto bv
}
bT=bS
bw: *_u8(a,uint32(W+356))=uint8(bT)
V=V+1336
goto a9
bt:bQ=bO
goto bu
bv:bT=bR
goto bw
bb:ay=l
goto bc
bd:bU=3
goto be
bg:aB=0
aC=2
aD=base.B2i32(E!=aB)<<(uint(aC)%32)
dg= *_i32(a,uint32(D+16+aD))
dh= *_i32(a,uint32(aD+(D+24)))
bW= *_i32(a,uint32(aA))
F=l1+E
bX= *_i32(a,uint32(aD+(D+32)))
*_i32(a,uint32(F+40))=bX
*_i32(a,uint32(F+36))=dh
*_i32(a,uint32(F+32))=dg
*_i32(a,uint32(F+28))=bW
bY=l1+az
bZ= *_i32(a,uint32(bY+248))
b0= *_i32(a,uint32(bY+244))
*_i32(a,uint32(F+24))=bW+bX*((l3-base.B2i32(bZ!=aB)&l3&base.B2i32(bV&131077!=Z))<<(uint(aC)%32)>>(uint(bZ)%32))+(l4-base.B2i32(b0!=aB)&l4&base.B2i32(bV&65539!=Z))<<(uint(aC)%32)>>(uint(b0)%32)
E=E+72
az=az+1336
aA=aA+4
goto bf
j:b1=di+0
b2=0
if b2<b1{goto bx
}
aF=b2
by:if 255<=aF{goto bz
}
b3=aF
bA:dk=int32(*_u16(a,uint32(aE+b3<<1)))
b4=dk
goto bj
bi:aE=25074448
goto j
bh:aE=25073936
goto j
bx:aF=b1
goto by
bz:b3=255
goto bA
F:ak=cG
goto k
G:a0=base.F32_div(r,base.F32_add(r,float32(2)))
cF=base.F32_mul(r,base.F32_mul(r,float32(0.5)))
a1=base.F32_mul(a0,a0)
a2=base.F32_mul(a1,a1)
cG=base.F32_add(base.F32_mul(cD,float32(0.6931381)),base.F32_add(r,base.F32_sub(base.F32_add(base.F32_mul(a0,base.F32_add(cF,base.F32_add(base.F32_mul(a1,base.F32_add(base.F32_mul(a2,float32(0.28498787)),float32(0.6666666))),base.F32_mul(a2,base.F32_add(base.F32_mul(a2,float32(0.24279079)),float32(0.40000972)))))),cE),cF)))
goto F
E:aj=base.F32_add(f,float32(1))
aa=base.I32_reinterpret_f32(aj)+4913933
if uint32(aa)<=1275068415{goto bB
}
cB=aZ
bC:cC=base.F32_convert_i32_s(int32(uint32(aa)>>23)-127)
r=base.F32_add(base.F32_reinterpret_i32(aa&8388607+1060439283),float32(-1))
cD=cC
cE=base.F32_add(base.F32_mul(cC,float32(9.058001e-06)),cB)
goto G
bk:if 3212836864<=uint32(G){goto bD
}
if uint32(G<<1)<1728053248{goto bE
}
if 3197498906<=uint32(G){goto E
}
r=f
cD=aZ
cE=aZ
goto G
bD:if base.F32_eq(f,float32(-1))!=0{cG=math.Float32frombits(uint32(0xff800000))
goto F
}
ak=base.F32_div(base.F32_sub(f,f),float32(0))
goto k
bE:ak=f
goto k
bB:if 1082130431<uint32(aa){goto bF
}
cA=base.F32_sub(f,base.F32_add(aj,float32(-1)))
bG:cB=base.F32_div(cA,aj)
goto bC
bF:cA=base.F32_add(base.F32_sub(f,aj),float32(1))
goto bG
bl:dm=int32(*_u8(a,uint32(aH)))
b6=dm
goto bm
bn:dn=int32(*_u8(a,uint32(aG)))
aI=dn
goto bo
bp:cH=float32(1)
goto bq
br:cI=float32(1)
goto bs
}
func Fn29825(m*base.Module,l0 int32)int32{a:=m.M
var v,c,dG,u,au,dH,a9,av,V,W,q,X,dI,B,F,G int32
var ba,bb,P,Y,Z,bc,dJ,Q,bd,R,aa,S,ab,T,be,aw int32
var dK,dL,dM,dN,dO,dP,bf,bg,bh,bi,dQ,dR,dS,dT,dU,bj int32
var bk,bl,C,bm,dV,bn,bo,bp,bq,dW,x,br,bs,y,ax,b int32
var ay,dX,dY,n,az,bt,dZ,r,d,bu,H,aA,ac,aB,ad,bv int32
var bw,ae,aC,aD,bx,by,bz,d0,bA,f,E,s,I,aE,af,bB int32
var bC,ag,aF,aG,bD,bE,bF,d1,bG,g,aH,aI,ah,bH,bI,ai int32
var aJ,aK,bJ,bK,bL,d2,bM,bN,d3,bO,bP,bQ,bR,bS,h,J int32
var aL,aM,aN,aj,bT,bU,ak,aO,aP,bV,bW,bX,d4,bY,bZ,d5 int32
var b0,b1,b2,l,b3,b4,b5,b6,b7,d6,d7,z,aQ,b8,d8,A int32
var b9,e,ca,K,aR,d9,ea,aS,al,cb,cc,am,aT,aU,cd,ce int32
var cf,eb,cg,i,w,t,L,ec,o,D,ed,U,an,ch,ci,ao int32
var aV,aW,cj,ck,cl,ee,cm,ap,j,ef,eg,aX,aq,cn,co,ar int32
var aY,aZ,cp,cq,cr,eh,cs,k,N,a0,ei,ej,a1,a2,as,ct int32
var cu,at,a3,a4,cv,cw,cx,ek,cy,cz,el,cA,cB,cC,cD,em int32
var cE,cF,cG,cH,en,O,eo,cI,cJ,ep,cK,cL,cM,cN,cO,eq int32
var cP,cQ,er,p int32
var cR,cS,a5,cT,cU,a6,es,cV,cW,cX,et,cY,cZ,c0,eu,c1 int64
var c2,ev,c3,c4,c5,ew,c6,c7,ex,c8,c9,da,ey,db,dc,ez int64
var dd,de,df,eA,dg,dh,di,dj,a7,eB,dk,dl,dm,eC,dn,do int64
var dp,eD,dq,dr,eE,ds,dt,du,eF,dv,dw,eG,dx,dy,dz,eH int64
var dA,dB,eI,dC,dD,dE,eJ,a8,eK,dF int64
_,_=dJ,eq
v=0
c= *_i32(a,uint32(l0)+40)
dG= *_i32(a,uint32(c))
u= *_i32(a,uint32(dG))
if 12<uint32(u){goto e
}
if int32(1)<<(uint(u)%32)&4154==0{goto e
}
cR=0
*_i64(a,uint32(c)+48)=cR
*_i64(a,uint32(c)+40)=cR
av=v
V=c+40
W=11
k:q= *_i32(a,uint32(c)+20)
X=0
dI=m.G0
B=dI-16
m.G0=B
F= *_i32(a,uint32(l0)+4)
G= *_i32(a,uint32(l0))
if q!=0{goto l
}
*_i32(a,uint32(l0)+72)=0
aa=X
S=F
ab=X
T=G
f: *_i32(a,uint32(l0)+84)=aa
*_i32(a,uint32(l0)+76)=ab
*_i32(a,uint32(l0)+16)=S
*_i32(a,uint32(l0)+12)=T
*_i32(a,uint32(l0)+88)=aa+S
*_i32(a,uint32(l0)+80)=ab+T
if q==0{goto m
}
be= *_i32(a,uint32(q)+28)
*_i32(a,uint32(l0)+92)=base.B2i32(be!=0)
aw=1
if be!=0{goto n
}
bf=aw
o:bg= *_i32(a,uint32(q))
bh=0
bi=base.B2i32(bg!=bh)
*_i32(a,uint32(l0)+68)=bi
dQ= *_i32(a,uint32(q)+4)
*_i32(a,uint32(l0)+56)=base.B2i32(dQ==bh)
if bf!=0{C=aw
goto b
}
dR= *_i32(a,uint32(l0)+96)
dS=base.I32_div_s(G*3,int32(4))
if dR<dS{goto p
}
bj=bi
q: *_i32(a,uint32(l0)+56)=0
*_i32(a,uint32(l0)+68)=bj
C=aw
b:m.G0=B+16
if C==0{p=v
goto a
}
if base.B2i32(uint32(u-11)<4294967292)|av==0{goto r
}
s:dW= *_i32(a,uint32(l0)+92)
if dW!=0{goto t
}
if uint32(u)<=10{goto u
}
*_i32(a,uint32(c)+44)=18821
g:cO=1
if av!=0{p=cO
goto a
}
switch u-5{case 0,5:goto v
default:}
eq=base.B2i32(10<uint32(u))
if 10<uint32(u){goto w
}
cP=18824
x: *_i32(a,uint32(c)+48)=cP
if 10<uint32(u){p=cO
goto a
}
d:cQ= *(*int32)(unsafe.Add(a,_consts[184]))
er= *(*int32)(unsafe.Add(a,_consts[185]))
if cQ!=er{goto y
}
z:p=1
a:return p
e:cS=0
*_i64(a,uint32(c)+48)=cS
*_i64(a,uint32(c)+40)=cS
au=11
dH=base.B2i32(uint32(u-au)<4294967292)
if uint32(u-au)<4294967292{goto A
}
a9=au
B:av=dH
V=c+40
W=a9
goto k
A:a9=12
goto B
m:bk=0
*_i32(a,uint32(l0)+68)=bk
*_i32(a,uint32(l0)+92)=bk
bl=1
*_i32(a,uint32(l0)+56)=bl
C=bl
goto b
c:C=0
goto b
l:ba= *_i32(a,uint32(q)+8)
bb=0
*_i32(a,uint32(l0)+72)=base.B2i32(ba!=bb)
if ba==bb{aa=X
S=F
ab=X
T=G
goto f
}
P=0
Y= *_i32(a,uint32(q)+24)
if Y<=P{C=P
goto b
}
Z= *_i32(a,uint32(q)+20)
if Z<=0{C=P
goto b
}
bc= *_i32(a,uint32(q)+16)
dJ=base.B2i32(10<uint32(W))
if 10<uint32(W){goto C
}
Q=bc
D:bd= *_i32(a,uint32(q)+12)
if 10<uint32(W){goto E
}
R=bd
F:if Q|R<0{C=P
goto b
}
if F<Y{goto c
}
if F<=Q{goto c
}
if G<Z{goto c
}
if G<=R{goto c
}
if G-R<Z{goto c
}
if Y<=F-Q{aa=Q
S=Y
ab=R
T=Z
goto f
}
C=P
goto b
C:Q=bc& -2
goto D
E:R=bd& -2
goto F
n:dK= *_i32(a,uint32(q)+32)
*_i32(a,uint32(B)+12)=dK
dL= *_i32(a,uint32(q)+36)
*_i32(a,uint32(B)+8)=dL
dM=Fn30185(m,T,S,B+12,B+8)
a=m.M
if dM==0{goto c
}
dN= *_i32(a,uint32(B)+12)
*_i32(a,uint32(l0)+96)=dN
dO= *_i32(a,uint32(B)+8)
*_i32(a,uint32(l0)+100)=dO
dP= *_i32(a,uint32(l0)+92)
bf=base.B2i32(dP==0)
goto o
p:dT= *_i32(a,uint32(l0)+100)
dU=base.I32_div_s(F*3,int32(4))
bj=base.B2i32(bg!=0)|base.B2i32(dT<dU)
goto q
r:bm= *(*int32)(unsafe.Add(a,_consts[184]))
dV= *(*int32)(unsafe.Add(a,_consts[186]))
if bm!=dV{goto G
}
H:goto s
G:bn=18931
*(*int32)(unsafe.Add(a,_consts[187]))=bn
bo=18932
*(*int32)(unsafe.Add(a,_consts[188]))=bo
*(*int32)(unsafe.Add(a,_consts[189]))=bn
*(*int32)(unsafe.Add(a,_consts[190]))=bo
bp=18933
*(*int32)(unsafe.Add(a,_consts[191]))=bp
bq=18934
*(*int32)(unsafe.Add(a,_consts[192]))=bq
*(*int32)(unsafe.Add(a,_consts[193]))=18935
*(*int32)(unsafe.Add(a,_consts[194]))=bp
*(*int32)(unsafe.Add(a,_consts[195]))=bq
*(*int32)(unsafe.Add(a,_consts[196]))=18936
*(*int32)(unsafe.Add(a,_consts[197]))=18937
*(*int32)(unsafe.Add(a,_consts[186]))=bm
goto H
t:x= *_i32(a,uint32(c))
br= *_i32(a,uint32(x))
bs=br-1
y=base.B2i32(uint32(bs)<12)&int32(base.Ui32(int32(2077))>>(uint(bs)%32))|base.B2i32(uint32(br-7)<4)
if uint32(u)<=10{goto I
}
l= *_i32(a,uint32(l0)+96)
b3=l<<1
dg=base.I64_extend_i32_u(b3)
if y!=0{goto J
}
dh=0
K:b4=1
b5=l+b4
b6=b5& -2
b7=b6<<(uint(b4)%32)
if y!=0{goto L
}
di=283
M:dj=(dh+dg+base.I64_extend_i32_u(b7))<<2+di
if 4294967295<uint64(dj){p=v
goto a
}
d6= *_i32(a,uint32(l0)+16)
d7= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(l0)+100)
a7=1
aQ=base.I32_wrap_i64(dj)
b8=0
eB=base.I64_div_u_s(int64(2147418112),a7)
dk=base.I64_extend_i32_u(aQ)
if 4294967295<uint64(a7*dk){A=b8
goto h
}
if uint64(eB)<uint64(dk){A=b8
goto h
}
d8=Fn38022(m,aQ*base.I32_wrap_i64(a7))
a=m.M
A=d8
h: *_i32(a,uint32(V))=A
if A==0{p=v
goto a
}
if y!=0{goto N
}
b9= -283
O:e=(A+aQ+b9+31)& -32
*_i32(a,uint32(c)+24)=e
*_i32(a,uint32(c)+32)=e+168
*_i32(a,uint32(c)+28)=e+84
if y!=0{goto P
}
ca=0
Q: *_i32(a,uint32(c)+36)=ca
K= *_i32(a,uint32(l0)+12)
aR= *_i32(a,uint32(l0)+16)
d9= *_i32(a,uint32(x)+16)
ea= *_i32(a,uint32(x)+32)
aS=1
dl=base.I64_extend_i32_s(l)
dm=dl*base.I64_extend_i32_s(aS)<<3
if uint64(dm)<=4294967295{goto R
}
cg=0
S:if cg==0{goto T
}
i= *_i32(a,uint32(c)+28)
w=1
t=(d7+w)>>(uint(w)%32)
L=(d6+w)>>(uint(w)%32)
ec= *_i32(a,uint32(x)+20)
o=b5>>(uint(w)%32)
D=(z+w)>>(uint(w)%32)
ed= *_i32(a,uint32(x)+36)
U=A+b3<<2
dq=base.I64_extend_i32_s(o)
dr=dq*base.I64_extend_i32_s(w)<<3
if uint64(dr)<=4294967295{goto U
}
cm=0
V:if cm==0{goto W
}
ap=1
j= *_i32(a,uint32(c)+32)
ef= *_i32(a,uint32(x)+24)
eg= *_i32(a,uint32(x)+40)
aX=U+b6<<2
dv=base.I64_extend_i32_s(o)
dw=dv*base.I64_extend_i32_s(ap)<<3
if uint64(dw)<=4294967295{goto X
}
cs=0
Y:if cs==0{goto Z
}
*_i32(a,uint32(c)+44)=18817
if y==0{p=ap
goto a
}
k= *_i32(a,uint32(c)+36)
N= *_i32(a,uint32(l0)+12)
a0= *_i32(a,uint32(l0)+16)
ei= *_i32(a,uint32(x)+28)
ej= *_i32(a,uint32(x)+44)
a1=1
a2=U+b7<<2
dA=base.I64_extend_i32_s(l)
dB=dA*base.I64_extend_i32_s(a1)<<3
if uint64(dB)<=4294967295{goto aa
}
cy=0
ab:if cy==0{p=0
goto a
}
*_i32(a,uint32(c)+48)=18818
goto d
I:if y!=0{goto ac
}
ax=252
ad:if y!=0{goto ae
}
a5=3
af:b= *_i32(a,uint32(l0)+96)
ay=b<<1
cT=base.I64_extend_i32_u(ay)*a5
cU=base.I64_extend_i32_u(ax+31)+a5*base.I64_extend_i32_s(b)+cT<<2
if 4294967295<uint64(cU){p=v
goto a
}
dX= *_i32(a,uint32(l0)+16)
dY= *_i32(a,uint32(l0)+12)
n= *_i32(a,uint32(l0)+100)
a6=1
az=base.I32_wrap_i64(cU)
bt=0
es=base.I64_div_u_s(int64(2147418112),a6)
cV=base.I64_extend_i32_u(az)
if 4294967295<uint64(a6*cV){r=bt
goto i
}
if uint64(es)<uint64(cV){r=bt
goto i
}
dZ=Fn38022(m,az*base.I32_wrap_i64(a6))
a=m.M
r=dZ
i: *_i32(a,uint32(V))=r
if r==0{p=v
goto a
}
d=(r+az-ax)& -32
*_i32(a,uint32(c)+24)=d
*_i32(a,uint32(c)+32)=d+168
*_i32(a,uint32(c)+28)=d+84
if y!=0{goto ag
}
bu=0
ah: *_i32(a,uint32(c)+36)=bu
H= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(l0)+16)
ac=r+base.I32_wrap_i64(cT)<<2
aB=1
cW=base.I64_extend_i32_s(b)
cX=cW*base.I64_extend_i32_s(aB)<<3
if uint64(cX)<=4294967295{goto ai
}
bA=0
aj:if bA==0{p=v
goto a
}
f= *_i32(a,uint32(c)+28)
E=1
s=(dY+E)>>(uint(E)%32)
I=(dX+E)>>(uint(E)%32)
aE=r+ay<<2
c1=base.I64_extend_i32_s(b)
c2=c1*base.I64_extend_i32_s(E)<<3
if uint64(c2)<=4294967295{goto ak
}
bG=0
al:if bG==0{p=v
goto a
}
g= *_i32(a,uint32(c)+32)
aH=1
aI=r+b<<4
c6=base.I64_extend_i32_s(b)
c7=c6*base.I64_extend_i32_s(aH)<<3
if uint64(c7)<=4294967295{goto am
}
bM=0
an:if bM==0{p=v
goto a
}
*_i32(a,uint32(c)+44)=18813
bN= *(*int32)(unsafe.Add(a,_consts[184]))
d3= *(*int32)(unsafe.Add(a,_consts[198]))
if bN!=d3{goto ao
}
ap:if y==0{p=1
goto a
}
bS=0
h= *_i32(a,uint32(c)+36)
J= *_i32(a,uint32(l0)+12)
aL= *_i32(a,uint32(l0)+16)
aM=1
aN=r+b*24
db=base.I64_extend_i32_s(b)
dc=db*base.I64_extend_i32_s(aM)<<3
if uint64(dc)<=4294967295{goto aq
}
bY=0
ar:if bY==0{p=bS
goto a
}
*_i32(a,uint32(c)+48)=18814
bZ=18815
d5= *_i32(a,uint32(c))
b0= *_i32(a,uint32(d5))
if b0==10{goto as
}
b1=18816
at:if b0==5{goto au
}
b2=b1
av: *_i32(a,uint32(c)+52)=b2
goto d
ac:ax=336
goto ad
ae:a5=4
goto af
ag:bu=d+252
goto ah
ai: *_i32(a,uint32(d)+72)=0
*_i32(a,uint32(d)+68)=ac
*_i64(a,uint32(d)+60)=0
*_i32(a,uint32(d)+56)=n
*_i32(a,uint32(d)+52)=b
*_i32(a,uint32(d)+48)=aA
*_i32(a,uint32(d)+44)=H
*_i32(a,uint32(d)+8)=aB
ad=base.B2i32(aA<n)
*_i32(a,uint32(d)+4)=ad
bv=base.B2i32(H<b)
*_i32(a,uint32(d))=bv
if H<b{goto aw
}
bw=b
ax: *_i32(a,uint32(d)+40)=bw
if H<b{goto ay
}
ae=H
az: *_i32(a,uint32(d)+36)=ae
if bv==0{goto aA
}
aB:aC=n-ad
*_i32(a,uint32(d)+32)=aC
aD=aA-ad
*_i32(a,uint32(d)+28)=aD
if ad==0{goto aC
}
*_i32(a,uint32(d)+24)=aC
bx=ae
aD: *_i32(a,uint32(d)+76)=r
eu=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(bx))
*_u32(a,uint32(d)+16)=uint32(eu)
*_i32(a,uint32(d)+80)=r+b*aB<<2
by=base.I32_wrap_i64(cX)
if by!=0{goto aE
}
aF:bz= *(*int32)(unsafe.Add(a,_consts[184]))
d0= *(*int32)(unsafe.Add(a,_consts[199]))
if bz!=d0{goto aG
}
aH:bA=1
goto aj
aw:bw=H-1
goto ax
ay:ae=b-1
goto az
aA:et=base.I64_div_u_s(int64(4294967296),cW)
*_u32(a,uint32(d)+12)=uint32(et)
goto aB
aC: *_i32(a,uint32(d)+24)=aD
cY=4294967296
cZ=base.I64_div_u_s(base.I64_extend_i32_u(n)<<32,base.I64_extend_i32_s(aD)*base.I64_extend_i32_s(ae))
if uint64(cY)<=uint64(cZ){goto aI
}
c0=cZ
aJ: *_u32(a,uint32(d)+20)=uint32(c0)
bx=aC
goto aD
aI:c0=cY
goto aJ
aE:base.MemoryFill(m,r,int32(0),by)
goto aF
aG: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=bz
goto aH
ak: *_i32(a,uint32(f)+72)=0
*_i32(a,uint32(f)+68)=b+ac
*_i64(a,uint32(f)+60)=0
*_i32(a,uint32(f)+56)=n
*_i32(a,uint32(f)+52)=b
*_i32(a,uint32(f)+48)=I
*_i32(a,uint32(f)+44)=s
*_i32(a,uint32(f)+8)=E
af=base.B2i32(I<n)
*_i32(a,uint32(f)+4)=af
bB=base.B2i32(s<b)
*_i32(a,uint32(f))=bB
if s<b{goto aK
}
bC=b
aL: *_i32(a,uint32(f)+40)=bC
if s<b{goto aM
}
ag=s
aN: *_i32(a,uint32(f)+36)=ag
if bB==0{goto aO
}
aP:aF=n-af
*_i32(a,uint32(f)+32)=aF
aG=I-af
*_i32(a,uint32(f)+28)=aG
if af==0{goto aQ
}
*_i32(a,uint32(f)+24)=aF
bD=ag
aR: *_i32(a,uint32(f)+76)=aE
ew=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(bD))
*_u32(a,uint32(f)+16)=uint32(ew)
*_i32(a,uint32(f)+80)=aE+b*E<<2
bE=base.I32_wrap_i64(c2)
if bE!=0{goto aS
}
aT:bF= *(*int32)(unsafe.Add(a,_consts[184]))
d1= *(*int32)(unsafe.Add(a,_consts[199]))
if bF!=d1{goto aU
}
aV:bG=1
goto al
aK:bC=s-1
goto aL
aM:ag=b-1
goto aN
aO:ev=base.I64_div_u_s(int64(4294967296),c1)
*_u32(a,uint32(f)+12)=uint32(ev)
goto aP
aQ: *_i32(a,uint32(f)+24)=aG
c3=4294967296
c4=base.I64_div_u_s(base.I64_extend_i32_u(n)<<32,base.I64_extend_i32_s(aG)*base.I64_extend_i32_s(ag))
if uint64(c3)<=uint64(c4){goto aW
}
c5=c4
aX: *_u32(a,uint32(f)+20)=uint32(c5)
bD=aF
goto aR
aW:c5=c3
goto aX
aS:base.MemoryFill(m,aE,int32(0),bE)
goto aT
aU: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=bF
goto aV
am: *_i32(a,uint32(g)+72)=0
*_i32(a,uint32(g)+68)=ay+ac
*_i64(a,uint32(g)+60)=0
*_i32(a,uint32(g)+56)=n
*_i32(a,uint32(g)+52)=b
*_i32(a,uint32(g)+48)=I
*_i32(a,uint32(g)+44)=s
*_i32(a,uint32(g)+8)=aH
ah=base.B2i32(I<n)
*_i32(a,uint32(g)+4)=ah
bH=base.B2i32(s<b)
*_i32(a,uint32(g))=bH
if s<b{goto aY
}
bI=b
aZ: *_i32(a,uint32(g)+40)=bI
if s<b{goto a0
}
ai=s
a1: *_i32(a,uint32(g)+36)=ai
if bH==0{goto a2
}
a3:aJ=n-ah
*_i32(a,uint32(g)+32)=aJ
aK=I-ah
*_i32(a,uint32(g)+28)=aK
if ah==0{goto a4
}
*_i32(a,uint32(g)+24)=aJ
bJ=ai
a5: *_i32(a,uint32(g)+76)=aI
ey=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(bJ))
*_u32(a,uint32(g)+16)=uint32(ey)
*_i32(a,uint32(g)+80)=aI+b*aH<<2
bK=base.I32_wrap_i64(c7)
if bK!=0{goto a6
}
a7:bL= *(*int32)(unsafe.Add(a,_consts[184]))
d2= *(*int32)(unsafe.Add(a,_consts[199]))
if bL!=d2{goto a8
}
a9:bM=1
goto an
aY:bI=s-1
goto aZ
a0:ai=b-1
goto a1
a2:ex=base.I64_div_u_s(int64(4294967296),c6)
*_u32(a,uint32(g)+12)=uint32(ex)
goto a3
a4: *_i32(a,uint32(g)+24)=aK
c8=4294967296
c9=base.I64_div_u_s(base.I64_extend_i32_u(n)<<32,base.I64_extend_i32_s(aK)*base.I64_extend_i32_s(ai))
if uint64(c8)<=uint64(c9){goto ba
}
da=c9
bb: *_u32(a,uint32(g)+20)=uint32(da)
bJ=aJ
goto a5
ba:da=c8
goto bb
a6:base.MemoryFill(m,aI,int32(0),bK)
goto a7
a8: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=bL
goto a9
ao:bO=18938
*(*int32)(unsafe.Add(a,_consts[204]))=bO
bP=18939
*(*int32)(unsafe.Add(a,_consts[205]))=bP
bQ=18940
*(*int32)(unsafe.Add(a,_consts[206]))=bQ
bR=18941
*(*int32)(unsafe.Add(a,_consts[207]))=bR
*(*int32)(unsafe.Add(a,_consts[208]))=bO
*(*int32)(unsafe.Add(a,_consts[209]))=bP
*(*int32)(unsafe.Add(a,_consts[210]))=18942
*(*int32)(unsafe.Add(a,_consts[211]))=bQ
*(*int32)(unsafe.Add(a,_consts[212]))=bR
*(*int32)(unsafe.Add(a,_consts[213]))=18943
*(*int32)(unsafe.Add(a,_consts[214]))=18944
*(*int32)(unsafe.Add(a,_consts[198]))=bN
goto ap
aq: *_i32(a,uint32(h)+72)=bS
*_i32(a,uint32(h)+68)=ac+b*3
*_i64(a,uint32(h)+60)=0
*_i32(a,uint32(h)+56)=n
*_i32(a,uint32(h)+52)=b
*_i32(a,uint32(h)+48)=aL
*_i32(a,uint32(h)+44)=J
*_i32(a,uint32(h)+8)=aM
aj=base.B2i32(aL<n)
*_i32(a,uint32(h)+4)=aj
bT=base.B2i32(J<b)
*_i32(a,uint32(h))=bT
if J<b{goto bc
}
bU=b
bd: *_i32(a,uint32(h)+40)=bU
if J<b{goto be
}
ak=J
bf: *_i32(a,uint32(h)+36)=ak
if bT==0{goto bg
}
bh:aO=n-aj
*_i32(a,uint32(h)+32)=aO
aP=aL-aj
*_i32(a,uint32(h)+28)=aP
if aj==0{goto bi
}
*_i32(a,uint32(h)+24)=aO
bV=ak
bj: *_i32(a,uint32(h)+76)=aN
eA=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(bV))
*_u32(a,uint32(h)+16)=uint32(eA)
*_i32(a,uint32(h)+80)=aN+b*aM<<2
bW=base.I32_wrap_i64(dc)
if bW!=0{goto bk
}
bl:bX= *(*int32)(unsafe.Add(a,_consts[184]))
d4= *(*int32)(unsafe.Add(a,_consts[199]))
if bX!=d4{goto bm
}
bn:bY=1
goto ar
bc:bU=J-1
goto bd
be:ak=b-1
goto bf
bg:ez=base.I64_div_u_s(int64(4294967296),db)
*_u32(a,uint32(h)+12)=uint32(ez)
goto bh
bi: *_i32(a,uint32(h)+24)=aP
dd=4294967296
de=base.I64_div_u_s(base.I64_extend_i32_u(n)<<32,base.I64_extend_i32_s(aP)*base.I64_extend_i32_s(ak))
if uint64(dd)<=uint64(de){goto bo
}
df=de
bp: *_u32(a,uint32(h)+20)=uint32(df)
bV=aO
goto bj
bo:df=dd
goto bp
bk:base.MemoryFill(m,aN,int32(0),bW)
goto bl
bm: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=bX
goto bn
as:b1=bZ
goto at
au:b2=bZ
goto av
J:dh=dg
goto K
L:di=367
goto M
N:b9= -367
goto O
P:ca=e+252
goto Q
R: *_i32(a,uint32(e)+72)=ea
*_i32(a,uint32(e)+68)=d9
*_i64(a,uint32(e)+60)=0
*_i32(a,uint32(e)+56)=z
*_i32(a,uint32(e)+52)=l
*_i32(a,uint32(e)+48)=aR
*_i32(a,uint32(e)+44)=K
*_i32(a,uint32(e)+8)=aS
al=base.B2i32(aR<z)
*_i32(a,uint32(e)+4)=al
cb=base.B2i32(K<l)
*_i32(a,uint32(e))=cb
if K<l{goto bq
}
cc=l
br: *_i32(a,uint32(e)+40)=cc
if K<l{goto bs
}
am=K
bt: *_i32(a,uint32(e)+36)=am
if cb==0{goto bu
}
bv:aT=z-al
*_i32(a,uint32(e)+32)=aT
aU=aR-al
*_i32(a,uint32(e)+28)=aU
if al==0{goto bw
}
*_i32(a,uint32(e)+24)=aT
cd=am
bx: *_i32(a,uint32(e)+76)=A
eD=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(cd))
*_u32(a,uint32(e)+16)=uint32(eD)
*_i32(a,uint32(e)+80)=A+l*aS<<2
ce=base.I32_wrap_i64(dm)
if ce!=0{goto by
}
bz:cf= *(*int32)(unsafe.Add(a,_consts[184]))
eb= *(*int32)(unsafe.Add(a,_consts[199]))
if cf!=eb{goto bA
}
bB:cg=1
goto S
bq:cc=K-1
goto br
bs:am=l-1
goto bt
bu:eC=base.I64_div_u_s(int64(4294967296),dl)
*_u32(a,uint32(e)+12)=uint32(eC)
goto bv
bw: *_i32(a,uint32(e)+24)=aU
dn=4294967296
do=base.I64_div_u_s(base.I64_extend_i32_u(z)<<32,base.I64_extend_i32_s(aU)*base.I64_extend_i32_s(am))
if uint64(dn)<=uint64(do){goto bC
}
dp=do
bD: *_u32(a,uint32(e)+20)=uint32(dp)
cd=aT
goto bx
bC:dp=dn
goto bD
by:base.MemoryFill(m,A,int32(0),ce)
goto bz
bA: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=cf
goto bB
T:return 0
U: *_i32(a,uint32(i)+72)=ed
*_i32(a,uint32(i)+68)=ec
*_i64(a,uint32(i)+60)=0
*_i32(a,uint32(i)+56)=D
*_i32(a,uint32(i)+52)=o
*_i32(a,uint32(i)+48)=L
*_i32(a,uint32(i)+44)=t
*_i32(a,uint32(i)+8)=w
an=base.B2i32(L<D)
*_i32(a,uint32(i)+4)=an
ch=base.B2i32(t<o)
*_i32(a,uint32(i))=ch
if t<o{goto bE
}
ci=o
bF: *_i32(a,uint32(i)+40)=ci
if t<o{goto bG
}
ao=t
bH: *_i32(a,uint32(i)+36)=ao
if ch==0{goto bI
}
bJ:aV=D-an
*_i32(a,uint32(i)+32)=aV
aW=L-an
*_i32(a,uint32(i)+28)=aW
if an==0{goto bK
}
*_i32(a,uint32(i)+24)=aV
cj=ao
bL: *_i32(a,uint32(i)+76)=U
eF=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(cj))
*_u32(a,uint32(i)+16)=uint32(eF)
*_i32(a,uint32(i)+80)=U+o*w<<2
ck=base.I32_wrap_i64(dr)
if ck!=0{goto bM
}
bN:cl= *(*int32)(unsafe.Add(a,_consts[184]))
ee= *(*int32)(unsafe.Add(a,_consts[199]))
if cl!=ee{goto bO
}
bP:cm=1
goto V
bE:ci=t-1
goto bF
bG:ao=o-1
goto bH
bI:eE=base.I64_div_u_s(int64(4294967296),dq)
*_u32(a,uint32(i)+12)=uint32(eE)
goto bJ
bK: *_i32(a,uint32(i)+24)=aW
ds=4294967296
dt=base.I64_div_u_s(base.I64_extend_i32_u(D)<<32,base.I64_extend_i32_s(aW)*base.I64_extend_i32_s(ao))
if uint64(ds)<=uint64(dt){goto bQ
}
du=dt
bR: *_u32(a,uint32(i)+20)=uint32(du)
cj=aV
goto bL
bQ:du=ds
goto bR
bM:base.MemoryFill(m,U,int32(0),ck)
goto bN
bO: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=cl
goto bP
W:return 0
X: *_i32(a,uint32(j)+72)=eg
*_i32(a,uint32(j)+68)=ef
*_i64(a,uint32(j)+60)=0
*_i32(a,uint32(j)+56)=D
*_i32(a,uint32(j)+52)=o
*_i32(a,uint32(j)+48)=L
*_i32(a,uint32(j)+44)=t
*_i32(a,uint32(j)+8)=ap
aq=base.B2i32(L<D)
*_i32(a,uint32(j)+4)=aq
cn=base.B2i32(t<o)
*_i32(a,uint32(j))=cn
if t<o{goto bS
}
co=o
bT: *_i32(a,uint32(j)+40)=co
if t<o{goto bU
}
ar=t
bV: *_i32(a,uint32(j)+36)=ar
if cn==0{goto bW
}
bX:aY=D-aq
*_i32(a,uint32(j)+32)=aY
aZ=L-aq
*_i32(a,uint32(j)+28)=aZ
if aq==0{goto bY
}
*_i32(a,uint32(j)+24)=aY
cp=ar
bZ: *_i32(a,uint32(j)+76)=aX
eH=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(cp))
*_u32(a,uint32(j)+16)=uint32(eH)
*_i32(a,uint32(j)+80)=aX+o*ap<<2
cq=base.I32_wrap_i64(dw)
if cq!=0{goto b0
}
b1:cr= *(*int32)(unsafe.Add(a,_consts[184]))
eh= *(*int32)(unsafe.Add(a,_consts[199]))
if cr!=eh{goto b2
}
b3:cs=1
goto Y
bS:co=t-1
goto bT
bU:ar=o-1
goto bV
bW:eG=base.I64_div_u_s(int64(4294967296),dv)
*_u32(a,uint32(j)+12)=uint32(eG)
goto bX
bY: *_i32(a,uint32(j)+24)=aZ
dx=4294967296
dy=base.I64_div_u_s(base.I64_extend_i32_u(D)<<32,base.I64_extend_i32_s(aZ)*base.I64_extend_i32_s(ar))
if uint64(dx)<=uint64(dy){goto b4
}
dz=dy
b5: *_u32(a,uint32(j)+20)=uint32(dz)
cp=aY
goto bZ
b4:dz=dx
goto b5
b0:base.MemoryFill(m,aX,int32(0),cq)
goto b1
b2: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=cr
goto b3
Z:return 0
aa: *_i32(a,uint32(k)+72)=ej
*_i32(a,uint32(k)+68)=ei
*_i64(a,uint32(k)+60)=0
*_i32(a,uint32(k)+56)=z
*_i32(a,uint32(k)+52)=l
*_i32(a,uint32(k)+48)=a0
*_i32(a,uint32(k)+44)=N
*_i32(a,uint32(k)+8)=a1
as=base.B2i32(a0<z)
*_i32(a,uint32(k)+4)=as
ct=base.B2i32(N<l)
*_i32(a,uint32(k))=ct
if N<l{goto b6
}
cu=l
b7: *_i32(a,uint32(k)+40)=cu
if N<l{goto b8
}
at=N
b9: *_i32(a,uint32(k)+36)=at
if ct==0{goto ca
}
cb:a3=z-as
*_i32(a,uint32(k)+32)=a3
a4=a0-as
*_i32(a,uint32(k)+28)=a4
if as==0{goto cc
}
*_i32(a,uint32(k)+24)=a3
cv=at
cd: *_i32(a,uint32(k)+76)=a2
eJ=base.I64_div_u_s(int64(4294967296),base.I64_extend_i32_s(cv))
*_u32(a,uint32(k)+16)=uint32(eJ)
*_i32(a,uint32(k)+80)=a2+l*a1<<2
cw=base.I32_wrap_i64(dB)
if cw!=0{goto ce
}
cf:cx= *(*int32)(unsafe.Add(a,_consts[184]))
ek= *(*int32)(unsafe.Add(a,_consts[199]))
if cx!=ek{goto cg
}
ch:cy=1
goto ab
b6:cu=N-1
goto b7
b8:at=l-1
goto b9
ca:eI=base.I64_div_u_s(int64(4294967296),dA)
*_u32(a,uint32(k)+12)=uint32(eI)
goto cb
cc: *_i32(a,uint32(k)+24)=a4
dC=4294967296
dD=base.I64_div_u_s(base.I64_extend_i32_u(z)<<32,base.I64_extend_i32_s(a4)*base.I64_extend_i32_s(at))
if uint64(dC)<=uint64(dD){goto ci
}
dE=dD
cj: *_u32(a,uint32(k)+20)=uint32(dE)
cv=a3
goto cd
ci:dE=dC
goto cj
ce:base.MemoryFill(m,a2,int32(0),cw)
goto cf
cg: *(*int32)(unsafe.Add(a,_consts[200]))=18927
*(*int32)(unsafe.Add(a,_consts[201]))=18928
*(*int32)(unsafe.Add(a,_consts[202]))=18929
*(*int32)(unsafe.Add(a,_consts[203]))=18930
*(*int32)(unsafe.Add(a,_consts[199]))=cx
goto ch
u:cz= *(*int32)(unsafe.Add(a,_consts[184]))
el= *(*int32)(unsafe.Add(a,_consts[215]))
if cz!=el{goto ck
}
cl: *_i32(a,uint32(c)+44)=18819
em= *_i32(a,uint32(l0)+56)
if em==0{goto g
}
a8=1
cE= *_i32(a,uint32(l0)+12)
cF=cE+1
cG=cF&-2+cE
cH=0
eK=base.I64_div_u_s(int64(2147418112),a8)
dF=base.I64_extend_i32_u(cG)
if 4294967295<uint64(a8*dF){O=cH
goto j
}
if uint64(eK)<uint64(dF){O=cH
goto j
}
en=Fn38022(m,cG*base.I32_wrap_i64(a8))
a=m.M
O=en
j: *_i32(a,uint32(V))=O
if O==0{p=v
goto a
}
*_i32(a,uint32(c)+4)=O
*_i32(a,uint32(c)+44)=18820
eo= *_i32(a,uint32(l0)+12)
cI=O+eo
*_i32(a,uint32(c)+8)=cI
*_i32(a,uint32(c)+12)=cI+cF>>1
cJ= *(*int32)(unsafe.Add(a,_consts[184]))
ep= *(*int32)(unsafe.Add(a,_consts[186]))
if cJ!=ep{goto cm
}
cn:goto g
ck:cA=18945
*(*int32)(unsafe.Add(a,_consts[216]))=cA
cB=18946
*(*int32)(unsafe.Add(a,_consts[217]))=cB
cC=18947
*(*int32)(unsafe.Add(a,_consts[218]))=cC
cD=18948
*(*int32)(unsafe.Add(a,_consts[219]))=cD
*(*int32)(unsafe.Add(a,_consts[220]))=18949
*(*int32)(unsafe.Add(a,_consts[221]))=cA
*(*int32)(unsafe.Add(a,_consts[222]))=cB
*(*int32)(unsafe.Add(a,_consts[223]))=cC
*(*int32)(unsafe.Add(a,_consts[224]))=18950
*(*int32)(unsafe.Add(a,_consts[225]))=cD
*(*int32)(unsafe.Add(a,_consts[226]))=18951
*(*int32)(unsafe.Add(a,_consts[215]))=cz
goto cl
cm:cK=18931
*(*int32)(unsafe.Add(a,_consts[187]))=cK
cL=18932
*(*int32)(unsafe.Add(a,_consts[188]))=cL
*(*int32)(unsafe.Add(a,_consts[189]))=cK
*(*int32)(unsafe.Add(a,_consts[190]))=cL
cM=18933
*(*int32)(unsafe.Add(a,_consts[191]))=cM
cN=18934
*(*int32)(unsafe.Add(a,_consts[192]))=cN
*(*int32)(unsafe.Add(a,_consts[193]))=18935
*(*int32)(unsafe.Add(a,_consts[194]))=cM
*(*int32)(unsafe.Add(a,_consts[195]))=cN
*(*int32)(unsafe.Add(a,_consts[196]))=18936
*(*int32)(unsafe.Add(a,_consts[197]))=18937
*(*int32)(unsafe.Add(a,_consts[186]))=cJ
goto cn
v: *_i32(a,uint32(c)+48)=18822
goto d
w:cP=18823
goto x
y: *(*int32)(unsafe.Add(a,_consts[227]))=18828
*(*int32)(unsafe.Add(a,_consts[228]))=18829
*(*int32)(unsafe.Add(a,_consts[229]))=18830
*(*int32)(unsafe.Add(a,_consts[230]))=18831
*(*int32)(unsafe.Add(a,_consts[231]))=18832
*(*int32)(unsafe.Add(a,_consts[232]))=18833
*(*int32)(unsafe.Add(a,_consts[233]))=18834
*(*int32)(unsafe.Add(a,_consts[234]))=18835
*(*int32)(unsafe.Add(a,_consts[235]))=18836
*(*int32)(unsafe.Add(a,_consts[236]))=18837
*(*int32)(unsafe.Add(a,_consts[237]))=18838
*(*int32)(unsafe.Add(a,_consts[238]))=18839
*(*int32)(unsafe.Add(a,_consts[185]))=cQ
goto z
}
func Fn30005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var t,H,I,J,K,b,L,u,bh,N,O,k,P,l,Q,n int32
var o,p,R,S,g,bi,c,bj,bk,bl,T,bm,bn,bo,bp,U int32
var V,W,X,Y,Z,bq,br,aa,ab,bs,bt,ac,bu,bv,bw,bx int32
var ad,ae,af,by,bz,ag,bA,bB,bC,bD,ah,bE,bF,bG,bH,ai int32
var v,aj,h,bI,d,bJ,bK,bL,ak,bM,bN,bO,bP,al,w,am int32
var an,ao,ap,aq,bQ,bR,ar,as,bS,bT,at,bU,bV,bW,bX,au int32
var av,aw,bY,bZ,ax,b0,b1,b2,b3,ay,b4,b5,b6,b7,az,aA int32
var aB,aC,aD,q,aE,x,b8,b9,aF,aG,ca,cb,cc,y,aH,i int32
var f,aI,r,s,z,aJ,aK,A,cd,aL,aM,aN,ce,e,cf,cg int32
var ch,aO,B,aP,aQ,aR,aS,ci,cj,aT,aU,ck,cl,aV,aW,aX int32
var cm,cn,aY,co,cp,cq,cr,aZ,cs,j,ct,C,a0,D,E,a1 int32
var a2,a3,a4,cu,cv,a5,a6,a7,cw,cx,cy,cz,a8,a9,ba,cA int32
var cB,bb,cC,cD,cE,cF,bc,bd,F,be,bf,G,cG,cH,bg,cI int32
var cJ,cK int32
t=0
H=l6>>1
if H<=t{i=l5
f=t
}else{I=l0+l4
J=l2+l4
K=l1+l4
b=t
L=H
for{u=l0+b
bh=int32(*_u8(a,uint32(u)))
N=int32(*_u16(a,uint32(bh<<1)+uint32(_consts[239])))
O=b+(l3+l4)
k=int32(*_u8(a,uint32(O)))
P=l3+b
l=int32(*_u8(a,uint32(P)))
Q=4
n=int32(*_u8(a,uint32(P+Q)))
o=int32(*_u8(a,uint32(O+Q)))
p=k+l+n+o
if p!=0{R=base.B2i32(p!=1020)
}else{R=0
}
if R==0{S=l1+b
g=4
bi=int32(*_u8(a,uint32(S+g)))
c=1
bj=int32(*_u16(a,uint32(bi<<(uint(c)%32))+uint32(_consts[239])))
bk=int32(*_u8(a,uint32(S)))
bl=int32(*_u16(a,uint32(bk<<(uint(c)%32))+uint32(_consts[239])))
T=b+K
bm=int32(*_u8(a,uint32(T)))
bn=int32(*_u16(a,uint32(bm<<(uint(c)%32))+uint32(_consts[239])))
bo=int32(*_u8(a,uint32(T+g)))
bp=int32(*_u16(a,uint32(bo<<(uint(c)%32))+uint32(_consts[239])))
U=bj+bl+bn+bp
V=511
W=U&V
X=7
Y=4092
Z=int32(uint32(U)>>(uint(X)%32))&Y
bq= *_i32(a,uint32(Z)+uint32(_consts[240]))
br= *_i32(a,uint32(Z)+uint32(_consts[241]))
aa=512
ab= -64
bs=int32(*_u8(a,uint32(u+g)))
bt=int32(*_u16(a,uint32(bs<<(uint(c)%32))+uint32(_consts[239])))
ac=b+I
bu=int32(*_u8(a,uint32(ac)))
bv=int32(*_u16(a,uint32(bu<<(uint(c)%32))+uint32(_consts[239])))
bw=int32(*_u8(a,uint32(ac+g)))
bx=int32(*_u16(a,uint32(bw<<(uint(c)%32))+uint32(_consts[239])))
ad=bt+N+bv+bx
ae=ad&V
af=int32(uint32(ad)>>(uint(X)%32))&Y
by= *_i32(a,uint32(af)+uint32(_consts[240]))
bz= *_i32(a,uint32(af)+uint32(_consts[241]))
ag=l2+b
bA=int32(*_u8(a,uint32(ag+g)))
bB=int32(*_u16(a,uint32(bA<<(uint(c)%32))+uint32(_consts[239])))
bC=int32(*_u8(a,uint32(ag)))
bD=int32(*_u16(a,uint32(bC<<(uint(c)%32))+uint32(_consts[239])))
ah=b+J
bE=int32(*_u8(a,uint32(ah)))
bF=int32(*_u16(a,uint32(bE<<(uint(c)%32))+uint32(_consts[239])))
bG=int32(*_u8(a,uint32(ah+g)))
bH=int32(*_u16(a,uint32(bG<<(uint(c)%32))+uint32(_consts[239])))
ai=bB+bD+bF+bH
aA=ai
aB=int32(uint32(ai)>>9)
aC=ae*by+bz*(aa-ae)-ab
aD=W*bq+br*(aa-W)-ab
}else{v= *_i32(a,uint32(p<<2)+uint32(_consts[242]))
aj=l1+b
h=4
bI=int32(*_u8(a,uint32(aj+h)))
d=1
bJ=int32(*_u16(a,uint32(bI<<(uint(d)%32))+uint32(_consts[239])))
bK=int32(*_u8(a,uint32(aj)))
bL=int32(*_u16(a,uint32(bK<<(uint(d)%32))+uint32(_consts[239])))
ak=b+K
bM=int32(*_u8(a,uint32(ak)))
bN=int32(*_u16(a,uint32(bM<<(uint(d)%32))+uint32(_consts[239])))
bO=int32(*_u8(a,uint32(ak+h)))
bP=int32(*_u16(a,uint32(bO<<(uint(d)%32))+uint32(_consts[239])))
al=v*(bJ*n+bL*l+bN*k+bP*o)
w=17
am=511
an=int32(uint32(al)>>(uint(w)%32))&am
ao=24
ap=252
aq=int32(uint32(al)>>(uint(ao)%32))&ap
bQ= *_i32(a,uint32(aq)+uint32(_consts[240]))
bR= *_i32(a,uint32(aq)+uint32(_consts[241]))
ar=512
as= -64
bS=int32(*_u8(a,uint32(u+h)))
bT=int32(*_u16(a,uint32(bS<<(uint(d)%32))+uint32(_consts[239])))
at=b+I
bU=int32(*_u8(a,uint32(at)))
bV=int32(*_u16(a,uint32(bU<<(uint(d)%32))+uint32(_consts[239])))
bW=int32(*_u8(a,uint32(at+h)))
bX=int32(*_u16(a,uint32(bW<<(uint(d)%32))+uint32(_consts[239])))
au=(bT*n+N*l+bV*k+bX*o)*v
av=int32(uint32(au)>>(uint(w)%32))&am
aw=int32(uint32(au)>>(uint(ao)%32))&ap
bY= *_i32(a,uint32(aw)+uint32(_consts[240]))
bZ= *_i32(a,uint32(aw)+uint32(_consts[241]))
ax=l2+b
b0=int32(*_u8(a,uint32(ax+h)))
b1=int32(*_u16(a,uint32(b0<<(uint(d)%32))+uint32(_consts[239])))
b2=int32(*_u8(a,uint32(ax)))
b3=int32(*_u16(a,uint32(b2<<(uint(d)%32))+uint32(_consts[239])))
ay=b+J
b4=int32(*_u8(a,uint32(ay)))
b5=int32(*_u16(a,uint32(b4<<(uint(d)%32))+uint32(_consts[239])))
b6=int32(*_u8(a,uint32(ay+h)))
b7=int32(*_u16(a,uint32(b6<<(uint(d)%32))+uint32(_consts[239])))
az=(b1*n+b3*l+b5*k+b7*o)*v
aA=int32(uint32(az)>>(uint(w)%32))
aB=int32(uint32(az)>>26)
aC=av*bY+bZ*(ar-av)-as
aD=an*bQ+bR*(ar-an)-as
}
q=l5+b
*_u16(a,uint32(q+6))=uint16(p)
aE=2
x=7
b8=int32(uint32(aD)>>(uint(x)%32))
*_u16(a,uint32(q+aE))=uint16(b8)
b9=int32(uint32(aC)>>(uint(x)%32))
*_u16(a,uint32(q))=uint16(b9)
aF=aA&511
aG=aB<<(uint(aE)%32)
ca= *_i32(a,uint32(aG)+uint32(_consts[240]))
cb= *_i32(a,uint32(aG)+uint32(_consts[241]))
cc=int32(uint32(aF*ca+cb*(512-aF)- -64)>>(uint(x)%32))
*_u16(a,uint32(q+4))=uint16(cc)
y=b+8
aH=L-1
if aH!=0{b=y
L=aH
continue
}
break
break
}
i=l5+y
f=y
}
if l6&1!=0{aI=l3+f
r=int32(*_u8(a,uint32(aI+l4)))
s=int32(*_u8(a,uint32(aI)))
z=r+s
aJ=1
aK=z<<(uint(aJ)%32)
A=l0+f
cd=int32(*_u8(a,uint32(A)))
aL=int32(*_u16(a,uint32(cd<<(uint(aJ)%32))+uint32(_consts[239])))
if z!=0{aM=base.B2i32(z!=510)
}else{aM=0
}
if aM==0{aN=l1+f
ce=int32(*_u8(a,uint32(aN+l4)))
e=1
cf=int32(*_u16(a,uint32(ce<<(uint(e)%32))+uint32(_consts[239])))
cg=int32(*_u8(a,uint32(aN)))
ch=int32(*_u16(a,uint32(cg<<(uint(e)%32))+uint32(_consts[239])))
aO=cf+ch
B=510
aP=aO<<(uint(e)%32)&B
aQ=6
aR=2044
aS=int32(uint32(aO)>>(uint(aQ)%32))&aR
ci= *_i32(a,uint32(aS)+uint32(_consts[240]))
cj= *_i32(a,uint32(aS)+uint32(_consts[241]))
aT=512
aU= -64
ck=int32(*_u8(a,uint32(l4+A)))
cl=int32(*_u16(a,uint32(ck<<(uint(e)%32))+uint32(_consts[239])))
aV=cl+aL
aW=aV<<(uint(e)%32)&B
aX=int32(uint32(aV)>>(uint(aQ)%32))&aR
cm= *_i32(a,uint32(aX)+uint32(_consts[240]))
cn= *_i32(a,uint32(aX)+uint32(_consts[241]))
aY=l2+f
co=int32(*_u8(a,uint32(aY+l4)))
cp=int32(*_u16(a,uint32(co<<(uint(e)%32))+uint32(_consts[239])))
cq=int32(*_u8(a,uint32(aY)))
cr=int32(*_u16(a,uint32(cq<<(uint(e)%32))+uint32(_consts[239])))
aZ=cp+cr
bd=aP*ci+cj*(aT-aP)-aU
F=aZ<<(uint(e)%32)&B
be=aW*cm+cn*(aT-aW)-aU
bf=int32(uint32(aZ)>>8)
}else{cs=int32(*_u8(a,uint32(l4+A)))
j=1
ct=int32(*_u16(a,uint32(cs<<(uint(j)%32))+uint32(_consts[239])))
C= *_i32(a,uint32(aK<<2)+uint32(_consts[242]))
a0=(ct*r+aL*s)*C
D=16
E=511
a1=int32(uint32(a0)>>(uint(D)%32))&E
a2=23
a3=252
a4=int32(uint32(a0)>>(uint(a2)%32))&a3
cu= *_i32(a,uint32(a4)+uint32(_consts[240]))
cv= *_i32(a,uint32(a4)+uint32(_consts[241]))
a5=512
a6= -64
a7=l1+f
cw=int32(*_u8(a,uint32(a7+l4)))
cx=int32(*_u16(a,uint32(cw<<(uint(j)%32))+uint32(_consts[239])))
cy=int32(*_u8(a,uint32(a7)))
cz=int32(*_u16(a,uint32(cy<<(uint(j)%32))+uint32(_consts[239])))
a8=(cx*r+cz*s)*C
a9=int32(uint32(a8)>>(uint(D)%32))&E
ba=int32(uint32(a8)>>(uint(a2)%32))&a3
cA= *_i32(a,uint32(ba)+uint32(_consts[240]))
cB= *_i32(a,uint32(ba)+uint32(_consts[241]))
bb=l2+f
cC=int32(*_u8(a,uint32(bb+l4)))
cD=int32(*_u16(a,uint32(cC<<(uint(j)%32))+uint32(_consts[239])))
cE=int32(*_u8(a,uint32(bb)))
cF=int32(*_u16(a,uint32(cE<<(uint(j)%32))+uint32(_consts[239])))
bc=(cD*r+cF*s)*C
bd=a9*cA+cB*(a5-a9)-a6
F=int32(uint32(bc)>>(uint(D)%32))&E
be=a1*cu+cv*(a5-a1)-a6
bf=int32(uint32(bc)>>25)&63
}
*_u16(a,uint32(i)+6)=uint16(aK)
G=7
cG=int32(uint32(bd)>>(uint(G)%32))
*_u16(a,uint32(i)+2)=uint16(cG)
cH=int32(uint32(be)>>(uint(G)%32))
*_u16(a,uint32(i))=uint16(cH)
bg=bf<<2
cI= *_i32(a,uint32(bg)+uint32(_consts[240]))
cJ= *_i32(a,uint32(bg)+uint32(_consts[241]))
cK=int32(uint32(F*cI+cJ*(512-F)- -64)>>(uint(G)%32))
*_u16(a,uint32(i)+4)=uint16(cK)
}else{}
return
}
func Fn30635(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a7,r,a8,a9,h,s,b,j,u,ba,t,bb,v,O,bc,bd int32
var P,n,Q,w,R,be,bf,x,S,bg,y,bh,z,A,T,U int32
var bi,bj,o,bk,bl,B,V,bm,bn,k,W,X,bo,bp,Y,Z int32
var C,aa,ab,c,D,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,d,i,E,bq int32
var e,p,F,az,aA,aB,G,aC,l,aD,aE,aF,br,H,I,J int32
var K,aG,q,aH,L,aI,aJ,f,g,bs,bt,aK,aL,aM,N,aN int32
var aO,aP,bu,bv,aQ,aR,aS,bw,bx,aT,aU,aV,aW,aX,by,bz int32
var aY,aZ,bA,bB,a0,a1,a2,a3,bC,bD,a4,a5,bE,bF,bG,a6 int32
a7=m.G0
r=a7-480
m.G0=r
a8= *_i32(a,uint32(l0)+324)
a9= *_i32(a,uint32(l1)+80)
h=l2
s=0
for{b=s+r
j=s+a9
u= -64
ba= *_i32(a,uint32(j-u))
t=32
bb=int32(*_i16(a,uint32(h+t)))
v=ba*bb
O=128
bc= *_i32(a,uint32(j+O))
bd=int32(*_i16(a,uint32(h-u)))
P=bc*bd
n=v-P
Q=n*374
w=P+v
R=w*10958
be=int32(*_i16(a,uint32(h)))
bf= *_i32(a,uint32(j))
x=be*bf<<13|1024
S=192
bg= *_i32(a,uint32(j+S))
y=96
bh=int32(*_i16(a,uint32(h+y)))
z=bg*bh
A=x+z*9373
T=Q+R+A
U=224
bi= *_i32(a,uint32(j+U))
bj=int32(*_i16(a,uint32(h+112)))
o=bi*bj
bk= *_i32(a,uint32(j+y))
bl=int32(*_i16(a,uint32(h+48)))
B=bk*bl
V=B* -11018
bm= *_i32(a,uint32(j+t))
bn=int32(*_i16(a,uint32(h+16)))
k=bm*bn
W=k-o
X=160
bo= *_i32(a,uint32(j+X))
bp=int32(*_i16(a,uint32(h+80)))
Y=bo*bp
Z=10033
C=Y*Z
aa=W*11522+C
ab=o*20131-V+aa
c=11
*_i32(a,uint32(b+448))=(T-ab)>>(uint(c)%32)
*_i32(a,uint32(b))=(T+ab)>>(uint(c)%32)
D=z*-3580+x
ac=n*2896
ad=w*6476
ae=D+(ac+ad)
af=B-o
ag=(af+k)*6810
ah=ag+k*4209
*_i32(a,uint32(b+416))=(ae-ah)>>(uint(c)%32)
*_i32(a,uint32(b+t))=(ae+ah)>>(uint(c)%32)
ai=(W-Y)*Z
aj=z*-11586+x
ak=aj+n*5792
*_i32(a,uint32(b-u))=(ai+ak)>>(uint(c)%32)
*_i32(a,uint32(b+384))=(ak-ai)>>(uint(c)%32)
al=B* -6810
am=(k+o)*4712
an=al+k*3897-C+am
ao=v*11795
ap=ao-R+Q+D
*_i32(a,uint32(b+y))=(an+ap)>>(uint(c)%32)
*_i32(a,uint32(b+352))=(ap-an)>>(uint(c)%32)
aq=ag+af*-17828
ar=A-ad+ac
*_i32(a,uint32(b+O))=(aq+ar)>>(uint(c)%32)
*_i32(a,uint32(b+320))=(ar-aq)>>(uint(c)%32)
as=C+V+o*-7121+am
at=n* -3271
au=w*4482
av=at-au+A
*_i32(a,uint32(b+X))=(as+av)>>(uint(c)%32)
*_i32(a,uint32(b+288))=(av-as)>>(uint(c)%32)
aw=al+k*-9113+aa
ax=au-ao+at+D
*_i32(a,uint32(b+S))=(aw+ax)>>(uint(c)%32)
*_i32(a,uint32(b+256))=(ax-aw)>>(uint(c)%32)
*_i32(a,uint32(b+U))=(aj+n*-11584)>>(uint(c)%32)
ay=s+4
if ay!=t{h=h+2
s=ay
continue
}
break
break
}
d=a8+128
i=r
E=0
for{bq= *_i32(a,uint32(l3+E))
e=bq+l4
p= *_i32(a,uint32(i+28))
F= *_i32(a,uint32(i+12))
az=F* -11018
aA= *_i32(a,uint32(i+20))
aB=10033
G=aA*aB
aC=4
l= *_i32(a,uint32(i+aC))
aD=l-p
aE=G+aD*11522
aF=p*20131-az+aE
br= *_i32(a,uint32(i))
H=br<<13+131072
I= *_i32(a,uint32(i+24))
J=H+I*9373
K= *_i32(a,uint32(i+8))
aG= *_i32(a,uint32(i+16))
q=K-aG
aH=q*374
L=aG+K
aI=L*10958
aJ=J+(aH+aI)
f=18
g=1023
bs=int32(*_u8(a,uint32(d+int32(uint32(aF+aJ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e))=uint8(bs)
bt=int32(*_u8(a,uint32(d+int32(uint32(aJ-aF)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+14)=uint8(bt)
aK=F-p
aL=(l+aK)*6810
aM=aL+l*4209
N=I*-3580+H
aN=q*2896
aO=L*6476
aP=N+(aN+aO)
bu=int32(*_u8(a,uint32(d+int32(uint32(aM+aP)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+1)=uint8(bu)
bv=int32(*_u8(a,uint32(d+int32(uint32(aP-aM)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+13)=uint8(bv)
aQ=(aD-aA)*aB
aR=I*-11586+H
aS=aR+q*5792
bw=int32(*_u8(a,uint32(d+int32(uint32(aQ+aS)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+2)=uint8(bw)
bx=int32(*_u8(a,uint32(d+int32(uint32(aS-aQ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+12)=uint8(bx)
aT=(l+p)*4712
aU=F* -6810
aV=aT+(aU+l*3897-G)
aW=K*11795
aX=aW-aI+aH+N
by=int32(*_u8(a,uint32(d+int32(uint32(aV+aX)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+3)=uint8(by)
bz=int32(*_u8(a,uint32(d+int32(uint32(aX-aV)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+11)=uint8(bz)
aY=aL+aK*-17828
aZ=J-aO+aN
bA=int32(*_u8(a,uint32(d+int32(uint32(aY+aZ)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+4)=uint8(bA)
bB=int32(*_u8(a,uint32(d+int32(uint32(aZ-aY)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+10)=uint8(bB)
a0=G+az+p*-7121+aT
a1=q* -3271
a2=L*4482
a3=a1-a2+J
bC=int32(*_u8(a,uint32(d+int32(uint32(a0+a3)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+5)=uint8(bC)
bD=int32(*_u8(a,uint32(d+int32(uint32(a3-a0)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+9)=uint8(bD)
a4=aU+l*-9113+aE
a5=a2-aW+a1+N
bE=int32(*_u8(a,uint32(d+int32(uint32(a4+a5)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+6)=uint8(bE)
bF=int32(*_u8(a,uint32(d+int32(uint32(a5-a4)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+8)=uint8(bF)
bG=int32(*_u8(a,uint32(d+int32(uint32(aR+q*268423872)>>(uint(f)%32))&g)))
*_u8(a,uint32(e)+7)=uint8(bG)
a6=E+aC
if a6!=60{i=i+32
E=a6
continue
}
break
break
}
m.G0=r+480
return
}
func Fn30924(m*base.Module,l0 int32)int32{a:=m.M
var w,aV,b,x,c,j,aW,W,aX,y,aY,aZ,a0,X,a1,a2 int32
var z,Y,Z,a3,A,aa,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,ab,bi,ac,bj,bk,d,f,ad,bl,bm,B,bn int32
var C,bo,ae,af,bp,ag,bq,ah,ai,br,D,bs,bt,aj,bu,k int32
var bv,bw,ak,l,bx,E,F,G,al,H,am,an,n,ao,ap,aq int32
var o,I,J,ar,as,by,bz,at,p,au,av,bA,bB,bC,bD,aw int32
var bE,bF,bG,ax,bH,bI,ay,bJ,bK,K,bL,bM,L,g,N,O int32
var P,q,r,az,aA,i,s,aB,aC,Q,R,S,aD,t,aE,aF int32
var aG,aH,aI,bN,bO,bP,aJ,aK,aL,bQ,T,u,aM,aN,aO,h int32
var aP,aQ,U,aR,aS,V,aT,bR,bS,bT,aU,e,bU,bV,bW int32
var v int64
w=0
aV=m.G0
b=aV-32
m.G0=b
x= *_i32(a,uint32(l0)+784)
c= *_i32(a,uint32(l0)+104)
j= *_i32(a,uint32(c)+28)
aW=int32(*_u8(a,uint32(l0)+304))
if aW!=0{goto h
}
W=1735811442
i:aX= *_i32(a,uint32(l0)+556)
y=m.T0[aX].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,W,c,b+24)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+28)=y
if y&255==142{goto j
}
if y!=0{goto b
}
a2=int32(*_u8(a,uint32(l0)+304))
if a2!=0{goto f
}
z=20
Y=w
Z=1
k:a3= *_i32(a,uint32(b)+24)
if uint32(a3)<uint32(z){goto l
}
A= *_i32(a,uint32(c)+8)
aa=Fn30831(m,c,25724528,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+28)=aa
if aa!=0{goto b
}
if Z==0{goto m
}
a8=Fn30802(m,c,b+28)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(b)+28)
if ba!=0{goto b
}
*_i32(a,uint32(b)+12)=a8
n:bb=Fn30802(m,c,b+28)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_u16(a,uint32(b)+16)=uint16(bb)
bd= *_i32(a,uint32(b)+28)
if bd!=0{goto b
}
be=Fn30806(m,c,b+28)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+20)=be
bg= *_i32(a,uint32(b)+28)
if bg!=0{goto b
}
bh= *_i32(a,uint32(b))
if bh!=65536{goto o
}
ab=0
if x==ab{goto p
}
d=x
f=ab
q: *_u8(a,uint32(d)+76)=uint8(Y)
ad=int32(*_u16(a,uint32(b)+4))
bl=int32(*_u16(a,uint32(d)))
if ad!=bl{goto r
}
bm=int32(*_u16(a,uint32(b)+6))
B= *_i32(a,uint32(b)+24)
if uint32(int32(uint32(B)>>1))<uint32(bm*ad){goto s
}
bn= *_i32(a,uint32(b)+12)
C=1
bo=int32(*_u8(a,uint32(b)+16))
if bo&C!=0{goto t
}
ae=C
u:af=(bn+C)<<(uint(ae)%32)
if uint32(B-z)<uint32(af){goto v
}
*_i32(a,uint32(d)+84)=B
bp= *_i32(a,uint32(b)+20)
ag=Fn30819(m,c,af)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(b)+28)=ag
if ag!=0{e=f
goto c
}
ah= *_i32(a,uint32(c)+32)
ai=0
br= *_i32(a,uint32(b)+12)
D=Fn30786(m,j,4,ai,br+1,ai,b+28)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(d)+80)=D
bt= *_i32(a,uint32(b)+28)
if bt!=0{goto e
}
aj=bp+A
bu= *_i32(a,uint32(b)+24)
k=bu+A
bv= *_i32(a,uint32(c)+36)
bw= *_i32(a,uint32(c)+32)
ak=bv-bw
l= *_i32(a,uint32(b)+12)
bx=int32(*_u8(a,uint32(b)+16))
if bx&1!=0{goto w
}
if uint32(ak)<uint32(l<<1){goto x
}
o=ah
I=D
J=0
ar=w
y:as=1
by=int32(*_u8(a,uint32(o+as)))
bz=int32(*_u8(a,uint32(o)))
at=by<<(uint(as)%32)|bz<<9+aj
if uint32(at)<uint32(J){goto z
}
p=at
A:if uint32(k)<uint32(p){goto B
}
au=p
C: *_i32(a,uint32(I))=au
av=ar+1
if uint32(av)<=uint32(l){o=o+2
I=I+4
J=p
ar=av
goto y
}
D:bA= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d)+72)=bA
Fn30821(m,c)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=int32(*_u16(a,uint32(b)+6))
if bC!=0{goto E
}
F:if x!=0{goto b
}
T=1
u= *_i32(a,uint32(d)+60)
if u==0{e=T
goto c
}
aM=u&7
aN= *_i32(a,uint32(d)+68)
aO=0
if 8<=uint32(u){goto G
}
aR=aO
H:aS=aM
V=aN+aR<<2
I: *_i32(a,uint32(V))= -131072
aT=aS-1
if aT!=0{aS=aT
V=V+4
goto I
}
e=T
c:if e==0{goto b
}
bU= *_i32(a,uint32(b)+28)
if bU==0{goto b
}
Fn30878(m,l0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
b:bW= *_i32(a,uint32(b)+28)
m.G0=b+32
return bW
h:W=1196835154
goto i
a:return 0
f:z=21
Y=1
Z=0
goto k
j:aZ=int32(*_u8(a,uint32(l0)+304))
if aZ!=0{goto b
}
a0= *_i32(a,uint32(l0)+556)
X=m.T0[a0].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1196835154,c,b+24)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+28)=X
if X!=0{goto b
}
goto f
l: *_i32(a,uint32(b)+28)=8
goto b
m:a5=Fn30829(m,c,b+28)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b)+12)=a5
a7= *_i32(a,uint32(b)+28)
if a7==0{goto n
}
goto b
o: *_i32(a,uint32(b)+28)=8
goto b
p:bi=int32(*_u16(a,uint32(b)+4))
ac=Fn30926(m,l0,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+28)=ac
if ac!=0{goto b
}
bk= *_i32(a,uint32(l0)+784)
d=bk
f=1
goto q
r: *_i32(a,uint32(b)+28)=8
e=f
goto c
s: *_i32(a,uint32(b)+28)=8
e=f
goto c
t:ae=2
goto u
v: *_i32(a,uint32(b)+28)=8
e=f
goto c
d:bS= *_i32(a,uint32(d)+80)
Fn30730(m,j,bS)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
aU=0
*_i32(a,uint32(d)+72)=aU
*_i32(a,uint32(d)+80)=aU
e=f
goto c
x: *_i32(a,uint32(b)+28)=8
goto d
e:Fn30821(m,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto d
w:if!(uint32(l<<2)<=uint32(ak)){*_i32(a,uint32(b)+28)=8
goto d
}
E=ah
F=D
G=0
al=w
J:H= *_i32(a,uint32(E))
am=8
an=int32(uint32((H^base.I32_rotr(H,int32(16)))&-16711936)>>(uint(am)%32))^base.I32_rotr(H,am)+aj
if uint32(an)<uint32(G){goto K
}
n=an
L:if uint32(k)<uint32(n){goto M
}
ao=n
N: *_i32(a,uint32(F))=ao
ap=4
aq=al+1
if uint32(aq)<=uint32(l){E=E+ap
F=F+ap
G=n
al=aq
goto J
}
goto D
K:n=G
goto L
M:ao=k
goto N
z:p=J
goto A
B:au=k
goto C
E:bD= *_i32(a,uint32(b)+8)
aw=Fn30803(m,c,bD+A)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(b)+28)=aw
if aw!=0{goto d
}
bF=int32(*_u16(a,uint32(b)+6))
bG=int32(*_u16(a,uint32(b)+4))
ax=Fn30819(m,c,bF*bG<<1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(b)+28)=ax
if ax!=0{goto d
}
bI= *_i32(a,uint32(c)+32)
ay=0
bJ=int32(*_u16(a,uint32(b)+6))
bK=int32(*_u16(a,uint32(b)+4))
K=Fn30786(m,j,4,ay,bJ*bK,ay,b+28)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
*_i32(a,uint32(d)+64)=K
bM= *_i32(a,uint32(b)+28)
if bM!=0{goto e
}
L=int32(*_u16(a,uint32(b)+6))
if L==0{goto g
}
g=int32(*_u16(a,uint32(b)+4))
if g==0{goto g
}
N=bI
O=0
P=K
O:if g==1{goto P
}
q=N
r=P
az=0
Q:aA=int32(*_u16(a,uint32(q)))
i=8
s=2
*_i32(a,uint32(r))=base.I32_extend16_s(aA<<(uint(i)%32)|int32(uint32(aA)>>(uint(i)%32)))<<(uint(s)%32)
aB=4
aC=int32(*_u16(a,uint32(q+s)))
*_i32(a,uint32(r+aB))=base.I32_extend16_s(aC<<(uint(i)%32)|int32(uint32(aC)>>(uint(i)%32)))<<(uint(s)%32)
Q=q+aB
R=az+s
if g&65534!=R{q=Q
r=r+i
az=R
goto Q
}
if g&1==0{aG=Q
goto R
}
S=Q
aD=R
S:t=2
aE=int32(*_u16(a,uint32(S)))
aF=8
*_i32(a,uint32(K+O*g<<(uint(t)%32)+aD<<(uint(t)%32)))=base.I32_extend16_s(aE<<(uint(aF)%32)|int32(uint32(aE)>>(uint(aF)%32)))<<(uint(t)%32)
aG=S+t
R:aH=O+1
if aH!=L{N=aG
O=aH
P=P+g<<2
goto O
}
g:aI=0
bN=Fn30732(m,j,4,aI,L,aI,b+28)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(d)+68)=bN
bP= *_i32(a,uint32(b)+28)
if bP!=0{goto e
}
aJ=4096
aK=int32(*_u16(a,uint32(b)+6))
if uint32(aJ)<=uint32(aK){goto T
}
aL=aK
U: *_i32(a,uint32(d)+60)=aL
Fn30821(m,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto F
P:S=N
aD=0
goto S
T:aL=aJ
goto U
G:h=aN
aP=aO
V:v= -562945658585088
*_i64(a,uint32(h))=v
*_i64(a,uint32(h+24))=v
*_i64(a,uint32(h+16))=v
aQ=8
*_i64(a,uint32(h+aQ))=v
U=aP+aQ
if u&-8!=U{h=h+32
aP=U
goto V
}
if aM==0{e=T
goto c
}
aR=U
goto H
}
func Fn32373(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,ag,F,s,d,h,t,i,ah,ai,aj,G,ak,al,am,an int32
var H,ao,e,j,u,ap,v,w,aq,I,x,f,k,y,l,ar int32
var as,at,J,au,av,aw,ax,K,ay,g,n,z,az,L,b,aA int32
var A,o,aB,aC,aD,N,aE,aF,O,aG,aH,P,aI,p,c,aJ int32
var bn,bo,B,aK,C,Q,aL,D,q,aM,aN,aO,aP,aQ,aR,R int32
var S,aS,aT,aU,aV,T,bp int32
var U,aW,aX,aY,aZ,a0,a1,E,a2,a3,V,W,a4,a5,a6,X int64
var Y,a7,a8,bq,a9,ba,br,bb,bc,Z,bd,bs,be,aa,ab,bf int64
var ac,bg,bt,bh,bu,bi,bj,ad,bk,bv,bl,ae,af,bm int64
if l1==0{goto a
}
r=int32(*_u16(a,uint32(l0)))
if r==0{goto a
}
if l1<27{goto h
}
ag=l0+4
F=l1
s=r
d=r
i:h=d&65535
if h==0{goto j
}
t=base.I32_extend16_s(d)
if t<=0{j=s
u=d
goto b
}
if h==1{goto k
}
i=l0+8
U=0
ah=0
l:ai=i-4
aW=int64(*_u32(a,uint32(ai)))
aX=4195354525
aY=268435455
aZ=aW*aX+U&aY
aj=268435455
*_i32(a,uint32(ai))=base.I32_wrap_i64(aZ)&aj
a0=int64(*_u32(a,uint32(i)))
a1=27755575600
E=28
a2=aW*a1+int64(uint64(U)>>(uint(E)%64))+int64(uint64(aZ)>>(uint(E)%64))
a3=a0*aX+a2&aY
*_i32(a,uint32(i))=base.I32_wrap_i64(a3)&aj
V=a0*a1+int64(uint64(a2)>>(uint(E)%64))+int64(uint64(a3)>>(uint(E)%64))
G=ah+2
if t&32766!=G{i=i+8
U=V
ah=G
goto l
}
if d&1==0{X=V
goto m
}
W=V
ak=G
n:al=ag+ak<<2
a4=int64(*_u32(a,uint32(al)))
a5=a4*4195354525+W&268435455
*_i32(a,uint32(al))=base.I32_wrap_i64(a5)&268435455
a6=28
X=a4*27755575600+int64(uint64(W)>>(uint(a6)%64))+int64(uint64(a5)>>(uint(a6)%64))
m:if X==0{j=s
u=d
goto b
}
if 127<uint32(h){goto c
}
am=128
if uint32(h)<=uint32(am){goto o
}
an=h
p:H=ag+t<<2
Y=X
ao=t
q: *_i32(a,uint32(H))=base.I32_wrap_i64(Y)&268435455
e=ao+1
a7=int64(uint64(Y)>>28)
if a7==0{goto r
}
if e!=an{H=H+4
Y=a7
ao=e
goto q
}
*_u16(a,uint32(l0))=uint16(e)
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
a:return
f:if 13<=v{goto s
}
L=v
b=w
t:if L<=0{goto g
}
aA= *_i32(a,uint32(L<<2)+uint32(_consts[243]))
switch aA{case 0:goto u
case 1:goto g
default:}
if b&65535==0{goto a
}
A=base.I32_extend16_s(b)
if A<=0{c=b
goto d
}
ac=base.I64_extend_i32_u(aA)
if b&65535==1{goto v
}
o=l0+8
bg=0
aB=0
w:aC=o-4
bt=int64(*_u32(a,uint32(aC)))
bh=bt*ac+bg
aD=268435455
*_i32(a,uint32(aC))=base.I32_wrap_i64(bh)&aD
bu=int64(*_u32(a,uint32(o)))
bi=28
bj=bu*ac+int64(uint64(bh)>>(uint(bi)%64))
*_i32(a,uint32(o))=base.I32_wrap_i64(bj)&aD
ad=int64(uint64(bj)>>(uint(bi)%64))
N=aB+2
if A&32766!=N{o=o+8
bg=ad
aB=N
goto w
}
if b&1==0{ae=ad
goto x
}
bk=ad
aE=N
y:aF=l0+4+aE<<2
bv=int64(*_u32(a,uint32(aF)))
bl=bv*ac+bk
*_i32(a,uint32(aF))=base.I32_wrap_i64(bl)&268435455
ae=int64(uint64(bl)>>28)
x:if ae==0{c=b
goto d
}
O=b&65535
if 127<uint32(O){goto c
}
aG=128
if uint32(O)<=uint32(aG){goto z
}
aH=O
A:P=A<<2+l0+4
af=ae
aI=A
B: *_i32(a,uint32(P))=base.I32_wrap_i64(af)&268435455
p=aI+1
bm=int64(uint64(af)>>28)
if bm==0{goto C
}
if p!=aH{P=P+4
af=bm
aI=p
goto B
}
*_u16(a,uint32(l0))=uint16(p)
base.Wasm_trap_unreachable()
for{}
h:v=l1
w=r
goto f
D:v=ap
w=j
goto f
b:ap=F-27
if 53<F{F=ap
s=j
d=u
goto i
}
goto D
j:j=s
u=0
goto b
k:W=0
ak=0
goto n
o:an=am
goto p
r: *_u16(a,uint32(l0))=uint16(e)
j=e
u=e
goto b
s:aq=l0+4
I=v
x=w
f=w
E:k=f&65535
if k==0{goto F
}
y=base.I32_extend16_s(f)
if y<=0{n=x
z=f
goto e
}
if k==1{goto G
}
l=l0+8
a8=0
ar=0
H:as=l-4
bq=int64(*_u32(a,uint32(as)))
a9=1220703125
ba=bq*a9+a8
at=268435455
*_i32(a,uint32(as))=base.I32_wrap_i64(ba)&at
br=int64(*_u32(a,uint32(l)))
bb=28
bc=br*a9+int64(uint64(ba)>>(uint(bb)%64))
*_i32(a,uint32(l))=base.I32_wrap_i64(bc)&at
Z=int64(uint64(bc)>>(uint(bb)%64))
J=ar+2
if y&32766!=J{l=l+8
a8=Z
ar=J
goto H
}
if f&1==0{aa=Z
goto I
}
bd=Z
au=J
J:av=aq+au<<2
bs=int64(*_u32(a,uint32(av)))
be=bs*1220703125+bd
*_i32(a,uint32(av))=base.I32_wrap_i64(be)&268435455
aa=int64(uint64(be)>>28)
I:if aa==0{n=x
z=f
goto e
}
if 127<uint32(k){goto c
}
aw=128
if uint32(k)<=uint32(aw){goto K
}
ax=k
L:K=aq+y<<2
ab=aa
ay=y
M: *_i32(a,uint32(K))=base.I32_wrap_i64(ab)&268435455
g=ay+1
bf=int64(uint64(ab)>>28)
if bf==0{goto N
}
if g!=ax{K=K+4
ab=bf
ay=g
goto M
}
*_u16(a,uint32(l0))=uint16(g)
base.Wasm_trap_unreachable()
for{}
O:L=az
b=n
goto t
e:az=I-13
if 25<I{I=az
x=n
f=z
goto E
}
goto O
F:n=x
z=0
goto e
G:bd=0
au=0
goto J
K:ax=aw
goto L
N: *_u16(a,uint32(l0))=uint16(g)
n=g
z=g
goto e
d:aJ=base.I32_div_s(l1,int32(28))
bn=int32(*_u16(a,uint32(l0)+2))
bo=aJ+bn
*_u16(a,uint32(l0)+2)=uint16(bo)
B=base.I32_extend16_s(c)
if 128<=B{goto c
}
if B<=0{goto a
}
aK=28
C=l1-aJ*aK
Q=aK-C
aL=l0+4
D=0
if c&65535!=1{goto P
}
aS=D
aT=D
Q:aU=aL+aT<<2
aV= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=int32(int64(aV<<(uint(C)%32))+int64(aS))&268435455
T=int32(uint32(aV)>>(uint(Q)%32))
R:if T==0{goto a
}
bp=c+1
*_u16(a,uint32(l0))=uint16(bp)
*_i32(a,uint32(aL+B<<2))=T
goto a
g:if b&65535==0{goto a
}
c=b
goto d
u: *_i32(a,uint32(l0))=0
return
v:bk=0
aE=0
goto y
z:aH=aG
goto A
C: *_u16(a,uint32(l0))=uint16(p)
c=p
goto d
P:q=l0+8
aM=D
aN=D
S:aO=q-4
aP= *_i32(a,uint32(aO))
aQ=268435455
*_i32(a,uint32(aO))=int32(int64(aP<<(uint(C)%32))+int64(aM))&aQ
aR= *_i32(a,uint32(q))
*_i32(a,uint32(q))=int32(int64(aR<<(uint(C)%32))+int64(int32(uint32(aP)>>(uint(Q)%32))))&aQ
R=int32(uint32(aR)>>(uint(Q)%32))
S=aN+2
if B&32766!=S{q=q+8
aM=R
aN=S
goto S
}
if c&1==0{T=R
goto R
}
aS=R
aT=S
goto Q
}
func Fn32384(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bo,c,ai,aj,h,b,A,B,ak,C,al,D,am,an,E,ao int32
var ap,F,k,i,bp,j,aq,ar,as,G,at,au,l,av,aw,bq int32
var H,br,bs,ax,n,bt,ay,bu,I,az,aA,J,aB,aC,d,aD int32
var aE,o,aF,aG,p,aH,aI,aJ,aK,f,K,L,aL,q,N,aM int32
var aN,aO,bv,O,aP,bw,P,aQ,bx,Q,aR,by,r,s,t,aS int64
var R,aT,u,aU,S,v,T,bz,aV,aW,U,aX,aY,V,W,aZ int64
var a0,w,a1,g,a2,a3,a4,a5,a6,X,Y,a7,x,a8,Z,aa int64
var a9,ba,ab,ac,bb,bc,bd,be,ad,ae,bf,y,bg,af,ag,bh int64
var ah,bi,bj,bk int64
var bl,bA,bm,bB,bn,bC,bD,z,e float64
bo=m.G0
c=bo-32
m.G0=c
ai= *_i32(a,uint32(l0)+4)
if ai==0{e=float64(0)
goto a
}
aj=l1+ai
if 309<aj{e=math.Float64frombits(uint64(0x7ff0000000000000))
goto a
}
if aj< -323{goto h
}
aN= *_i64(a,uint32(l0))
h=base.I32_wrap_i64(aN)
b=base.I32_wrap_i64(int64(uint64(aN)>>32))
if 15<b{goto c
}
if 4294967274<=uint32(l1){goto i
}
if uint32(l1)<=22{goto j
}
D=0
if l1<D{goto d
}
am=15-b
an=l1-am
if 22<an{goto d
}
if b<=0{goto k
}
E=D
aQ=0
l:bx=int64(*_i8(a,uint32(E+h)))
Q=bx+aQ*10-48
ao=E+1
if b<=ao{goto m
}
if uint64(Q)<1844674407370955161{E=ao
aQ=Q
goto l
}
m:bn=base.F64_convert_i64_u(Q)
n:ap=3
bC= *_f64(a,uint32(am<<(uint(ap)%32))+uint32(_consts[244]))
bD= *_f64(a,uint32(an<<(uint(ap)%32))+uint32(_consts[244]))
e=base.F64_mul(base.F64_mul(bn,bC),bD)
a: *_f64(a,uint32(l2))=e
aM=1
o:m.G0=c+32
return aM
h:e=float64(0)
goto a
b:if i!=b{goto p
}
j=l1
t=s
aS=0
q:aq=0
if uint64(t)<=18014398509481983{goto r
}
G=aq
u=t
s:if 0<=u{goto t
}
l=G
v=u
u:if j< -348{e=float64(0)
goto a
}
av=0
T=aS<<(uint(base.I64_extend_i32_u(av-l))%64)
*_i32(a,uint32(c)+24)=av
*_i64(a,uint32(c)+16)=0
aw=c+16
bq=base.I32_div_s(j+348,int32(8))
H=bq<<4
br=int32(*_i16(a,uint32(H)+uint32(_consts[245])))
*_i32(a,uint32(aw)+8)=br
bz= *_i64(a,uint32(H)+uint32(_consts[246]))
*_i64(a,uint32(aw))=bz
bs=int32(*_i16(a,uint32(H)+uint32(_consts[247])))
*_i32(a,uint32(c+12))=bs
ax= *_i32(a,uint32(c)+12)
if ax!=j{goto v
}
ay=l
V=v
W=T
w:if W==0{goto x
}
aZ=9
y:bu= *_i32(a,uint32(c)+24)
I=ay+bu- -64
a0= *_i64(a,uint32(c)+16)
w=4294967295
a1=a0&w
g=32
a2=int64(uint64(V)>>(uint(g)%64))
a3=a1*a2
a4=int64(uint64(a0)>>(uint(g)%64))
a5=V&w
a6=a4*a5
X=int64(uint64(a3)>>(uint(g)%64))+a4*a2+int64(uint64(a6)>>(uint(g)%64))+int64(uint64(a3&w+int64(uint64(a5*a1)>>(uint(g)%64))+a6&w+2147483648)>>(uint(g)%64))
if 18014398509481983<uint64(X){goto z
}
az=I
Y=X
A:aA=az-10
a7=Y<<10
if uint64(Y)<17592186044416{az=aA
Y=a7
goto A
}
J=aA
x=a7
B:if 0<=x{goto C
}
d=J
aa=x
D:a9=(W+aZ)<<(uint(base.I64_extend_i32_u(I-d))%64)
aD=d+1138
if uint32(aD)<=uint32(d- -64){goto E
}
aE=0
F:if-1086<d{goto G
}
o=aE
H:if 3<uint32(o){goto I
}
aF=4-o
ba=base.I64_extend_i32_u(aF)
aG=aF+d
ab=int64(uint64(aa)>>(uint(ba)%64))
ac=int64(uint64(a9)>>(uint(ba)%64))+9
p=60
J:aH=aG+p
bb=base.I64_extend_i32_u(p)
bc= -1
bd=ab&(bc<<(uint(bb)%64)^bc)<<3
be=int64(8)<<(uint(base.I64_extend_i32_u(p-1))%64)
aI=base.B2i32(uint64(be+ac)<=uint64(bd))
ad=int64(uint64(ab)>>(uint(bb)%64))+base.I64_extend_i32_u(aI)
if 9007199254740992<=uint64(ad){goto K
}
f=aH
y=ad
L:if 971<f{z=math.Float64frombits(uint64(0x7ff0000000000000))
goto e
}
if f< -1074{z=float64(0)
goto e
}
bg=y&4503599627370496
if f== -1074{goto f
}
if bg!=0{goto f
}
K=f
af=y
M:L=K-1
ag=af<<1
bh=af&2251799813685248
aL=base.B2i32(bh==0)
if K< -1072{q=L
ah=ag
N=aL
goto g
}
if bh==0{K=L
af=ag
goto M
}
q=L
ah=ag
N=aL
g:bi=base.I64_extend_i32_u(q+1075)<<52
if N&1!=0{goto N
}
bj=bi
O:if q== -1074{goto P
}
bk=bi
Q:z=base.F64_reinterpret_i64(ah&4503599627370495|bk)
e: *_f64(a,uint32(l2))=z
aM=base.B2i32(uint64(bd)<=uint64(be-ac))|aI|base.F64_eq(z,math.Float64frombits(uint64(0x7ff0000000000000)))
goto o
c:F=0
aR=0
R:by=int64(*_i8(a,uint32(F+h)))
r=by+aR*10-48
k=F+1
if b<=k{i=k
s=r
goto b
}
if uint64(r)<1844674407370955161{F=k
aR=r
goto R
}
i=k
s=r
goto b
i:A=0
if b<=A{goto S
}
B=A
aO=0
T:bv=int64(*_i8(a,uint32(B+h)))
O=bv+aO*10-48
ak=B+1
if b<=ak{goto U
}
if uint64(O)<1844674407370955161{B=ak
aO=O
goto T
}
U:bl=base.F64_convert_i64_u(O)
V:bA= *_f64(a,uint32((A-l1)<<3)+uint32(_consts[244]))
e=base.F64_div(bl,bA)
goto a
S:bl=float64(0)
goto V
j:if b<=0{goto W
}
C=0
aP=0
X:bw=int64(*_i8(a,uint32(C+h)))
P=bw+aP*10-48
al=C+1
if b<=al{goto Y
}
if uint64(P)<1844674407370955161{C=al
aP=P
goto X
}
Y:bm=base.F64_convert_i64_u(P)
Z:bB= *_f64(a,uint32(l1<<3)+uint32(_consts[244]))
e=base.F64_mul(bm,bB)
goto a
W:bm=float64(0)
goto Z
d:if 0<b{goto c
}
i=D
s=0
goto b
k:bn=float64(0)
goto n
p:bp=int32(*_i8(a,uint32(i+h)))
j=l1+b-i
t=s+base.I64_extend_i32_u(base.B2i32(52<bp))
aS=4
goto q
r:ar=aq
R=t
aa:as=ar-10
aT=R<<10
if uint64(R)<17592186044416{ar=as
R=aT
goto aa
}
G=as
u=aT
goto s
t:at=G
aU=u
ab:au=at-1
S=aU<<1
if 0<=S{at=au
aU=S
goto ab
}
l=au
v=S
goto u
ac:base.Wasm_trap_unreachable()
for{}
v:n=j-ax
if 8<=uint32(n){goto ac
}
aV=int64(*_u32(a,uint32(n<<2)+uint32(_consts[248])))
aW=aV*(v&4294967295)
U=32
aX=2147483648
if 19-b<n{goto ad
}
aY=T
ae:bt=int32(*_u8(a,uint32(n)+uint32(_consts[249])))
ay=l+bt
V=int64(uint64(aW)>>(uint(U)%64))+int64(uint64(v)>>(uint(U)%64))*aV+int64(uint64(aW&aX+aX)>>(uint(U)%64))
W=aY
goto w
ad:aY=T+4
goto ae
x:aZ=8
goto y
z:J=I
x=X
goto B
C:aB=J
a8=x
af:aC=aB-1
Z=a8<<1
if 0<=Z{aB=aC
a8=Z
goto af
}
d=aC
aa=Z
goto D
E:aE=aD
goto F
G:o=53
goto H
I:aG=d
ab=aa
ac=a9
p=64-o
goto J
K:aJ=aH
ae=ad
ag:aK=aJ+1
bf=int64(uint64(ae)>>1)
if 18014398509481983<uint64(ae){aJ=aK
ae=bf
goto ag
}
f=aK
y=bf
goto L
f:q=f
ah=y
N=base.B2i32(bg==0)
goto g
N:bj=0
goto O
P:bk=bj
goto Q
}
func Fn33239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,a8,a9,ba,l,aa,ab,bb,bc,bd,be,bf,bg,bh,bi,E int32
var q,ac,F,g,e,ad,ae,bj,bk,bl,af,G,H,ag,n,ah int32
var ai,aj,ak,al,am,bm,bn,bo,bp,bq,br,bs,bt,bu,r,s int32
var an,f,I,J,ao,ap,bv,bw,aq,t,ar,u,as,v,at,au int32
var K,av,aw,ax,L,N,ay,az,aA,aB,aC,aD,aE,aF,bx,by int32
var bz,bA,bB,bC,bD,bE,aG,O,P,bF,bG,bH,o,c,aH,bI int32
var bJ,bK,aI,bL,aJ,h,bM,aK,bN,bO,bP,bQ,bR,aL,w,aM int32
var aN,x,y,bS,aO,Q,bT,bU,bV,b,z,bW,aP,R,bX,bY int32
var bZ,S,aQ,b0,b1,b2,b3,aR,i,b4,b5,b6,b7,b8,b9,aS int32
var A,ca,T,aT,cb,aU,cc,B,cd,aV,ce,j,cf,aW,U,C int32
var aX,aY,V,aZ,W,a0,X,Y,cg,ch,ci,cj,ck,a1,d int32
var a2,D,a3,a4,Z,k,a5,a6,cl,cm,cn,co,cp,a7 int64
_,_,_,_=bN,b5,cg,cj
p=0
a8=m.G0
a9=m.G4
if a8-a9<65536{goto p
}
ba=m.G0
l=ba+ -64
m.G0=l
aa=192
if l1&aa!=aa{goto q
}
switch l1&15-5{case 0:goto r
case 1:goto s
case 2:goto t
default:d=l1
}
b:m.G0=l- -64
return d
p:base.Wasm_trap_unreachable()
for{}
q:ab= *_i32(a,uint32(l0)+8)
bb= *_i32(a,uint32(ab))
bc= *_i32(a,uint32(bb)+12)
a2=m.T0[bc].(func(*base.Module,int32,int32)int64)(m,ab,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if a2==4311744768{d=l1
goto b
}
be= *_i32(a,uint32(l0)+4)
bf=Fn33233(m,be,a2,l0+264)
a=m.M
bg=m.ExcPending
if bg==0{d=bf
goto b
}
a:return 0
t:bE= *_i32(a,uint32(l0))
aG=bE+60
O=int32(uint32(l1)>>13)
P=0
if O<P{o=P
goto e
}
bF= *_i32(a,uint32(aG)+4)
if bF<=O{o=P
goto e
}
bG= *_i32(a,uint32(aG)+12)
bH= *_i32(a,uint32(bG+O<<2))
o=bH
e:c=l0+264
aH= *_i32(a,uint32(l0)+4)
bI= *_i32(a,uint32(o)+68)
bJ=Fn33239(m,l0,bI)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
aI= -1
bL= *_i32(a,uint32(l0)+264)
if 0<bL{w=aI
goto f
}
aJ= *_i32(a,uint32(aH)+64)
if 524288<=aJ{goto u
}
h=Fn34278(m,88)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if h!=0{goto v
}
bP= *_i32(a,uint32(c))
if 0<bP{goto g
}
*_i32(a,uint32(c))=7
g:Fn35879(m,aH+60,h,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(c))
if 0<bR{goto w
}
aL=aJ
x:w=aL
f:aM=w<<13|199
aN= *_i32(a,uint32(o)+84)
if aN<0{d=aM
goto b
}
x=aN
y=w
y:bS= *_i32(a,uint32(l0))
aO=bS+60
Q=0
if x<Q{b=Q
goto h
}
bT= *_i32(a,uint32(aO)+4)
if bT<=x{b=Q
goto h
}
bU= *_i32(a,uint32(aO)+12)
bV= *_i32(a,uint32(bU+x<<2))
b=bV
h:z=b+4
bW= *_i32(a,uint32(l0)+4)
aP=bW+60
R=0
if y<R{S=R
goto i
}
bX= *_i32(a,uint32(aP)+4)
if bX<=y{S=R
goto i
}
bY= *_i32(a,uint32(aP)+12)
bZ= *_i32(a,uint32(bY+y<<2))
S=bZ
i:aQ= *_i32(a,uint32(l0)+4)
b0= *_i32(a,uint32(b)+68)
b1=Fn33239(m,l0,b0)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(l0)+264)
if 0<b3{A= -1
goto j
}
aR= *_i32(a,uint32(aQ)+64)
if 524288<=aR{goto z
}
i=Fn34278(m,88)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if i!=0{goto A
}
b7= *_i32(a,uint32(c))
if 0<b7{goto k
}
*_i32(a,uint32(c))=7
k:Fn35879(m,aQ+60,i,c)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(c))
if 0<b9{goto B
}
aS=aR
C:A=aS
j:ca= *_i32(a,uint32(b)+12)
T=int32(*_i16(a,uint32(b)+8))
if T<0{goto D
}
aT=T>>5
E:if aT!=0{goto F
}
B=65536
G:cd= *_i32(a,uint32(l0)+4)
aV=2147483647
ce=m.G0
j=ce-16
m.G0=j
cf= *_i32(a,uint32(z)+8)
aW=int32(*_u16(a,uint32(z)+4))
U=base.I32_extend16_s(aW)
if U<0{goto H
}
C=U>>5
I:if B<C{goto J
}
aX=C
K:aY=0
if aY<=B{goto L
}
V=aY
M:if aW&17==0{goto N
}
O:X= -2
Y=b+10
l: *_i32(a,uint32(j)+12)=Y+V<<1
cg=Fn35510(m,l,0,j+12,X)
a=m.M
ch= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+8)=ch
m.G0=j+16
Fn35441(m,cd+304,l)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=Fn35521(m,l)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(S)+84)=A
a1= *_i32(a,uint32(b)+84)
if 0<=a1{x=a1
y=A
goto y
}
d=aM
goto b
s:bt= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(bt)+56)
r=bu+int32(uint32(l1)>>13)<<3
s=int32(uint32(l1)>>8)&31
if s==0{goto m
}
an=l0+16
f=0
I=p
J=p
P:ao= *_i32(a,uint32(l0)+8)
ap=f<<3
a5= *_i64(a,uint32(r+ap))
bv= *_i32(a,uint32(ao))
bw= *_i32(a,uint32(bv)+16)
a6=m.T0[bw].(func(*base.Module,int32,int64)int64)(m,ao,a5)
a=m.M
if a6==4311744768{goto Q
}
if I&255!=0{goto d
}
if f==0{goto d
}
aq=0
if 4<=uint32(f){goto R
}
av=aq
S:aw=3
ax=av<<(uint(aw)%32)
L=r+ax
N=ax+an
ay=J&aw
T:cp= *_i64(a,uint32(L))
*_i64(a,uint32(N))=cp
az=8
aA=ay-1
if aA!=0{L=L+az
N=N+az
ay=aA
goto T
}
d:a7=a6
U: *_i64(a,uint32(ap+an))=a7
aB=0
aC=1
V:aD=1
aE=f+aD
if aE!=s{f=aE
I=aC
J=J+aD
goto P
}
if aB!=0{goto m
}
aF= *_i32(a,uint32(l0)+4)
bx= *_i32(a,uint32(aF))
by= *_i32(a,uint32(bx)+16)
bz=m.T0[by].(func(*base.Module,int32,int32,int32,int32)int32)(m,aF,l0+16,s,l0+264)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
d=bz
goto b
r:bh= *_i32(a,uint32(l0))
bi= *_i32(a,uint32(bh)+36)
E=bi+int32(uint32(l1)>>11)&2097148
q=int32(uint32(l1)>>8)&31
if q==0{goto n
}
ac=l0+16
F=p
g=p
W:e= *_i32(a,uint32(E+g<<2))
ad=192
if e&ad!=ad{goto X
}
Y:if F&255==0{goto Z
}
af=e&255
if uint32(af)<=191{goto aa
}
a3=base.I64_extend_i32_u(e& -256)
if e&15!=1{k=a3
goto c
}
k=a3<<32|83887360
c: *_i64(a,uint32(ac+g<<3))=k
aj=1
ak=0
ab:al=g+1
if al!=q{F=aj
g=al
goto W
}
if ak!=0{goto n
}
am= *_i32(a,uint32(l0)+4)
bm= *_i32(a,uint32(am))
bn= *_i32(a,uint32(bm)+16)
bo=m.T0[bn].(func(*base.Module,int32,int32,int32,int32)int32)(m,am,l0+16,q,l0+264)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
d=bo
goto b
n:bq= *_i32(a,uint32(l0)+4)
br=Fn33236(m,bq,E,q,l0+264)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
d=br
goto b
ac:if F&255!=0{k=D
goto c
}
if g==0{k=D
goto c
}
G=ac
H=E
ag=g
ad:n= *_i32(a,uint32(H))
ah=n&255
if uint32(ah)<=191{goto ae
}
a4=base.I64_extend_i32_u(n& -256)
if n&15!=1{Z=a4
goto o
}
Z=a4<<32|83887360
o: *_i64(a,uint32(G))=Z
ai=ag-1
if ai!=0{G=G+8
H=H+4
ag=ai
goto ad
}
k=D
goto c
X:ae= *_i32(a,uint32(l0)+8)
bj= *_i32(a,uint32(ae))
bk= *_i32(a,uint32(bj)+12)
D=m.T0[bk].(func(*base.Module,int32,int32)int64)(m,ae,e)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if D!=4311744768{goto ac
}
goto Y
Z:aj=0
ak=1
goto ab
aa:k=base.I64_extend_i32_u(af<<8)|(base.I64_extend_i32_u(e<<16&-16777216)|base.I64_extend_i32_u(e&-65536)<<32)
goto c
ae:Z=base.I64_extend_i32_u(ah<<8)|(base.I64_extend_i32_u(n<<16&-16777216)|base.I64_extend_i32_u(n&-65536)<<32)
goto o
m:bB= *_i32(a,uint32(l0)+4)
bC=Fn33235(m,bB,r,s,l0+264)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
d=bC
goto b
Q:if I&255!=0{a7=a5
goto U
}
aB=1
aC=0
goto V
R:t=0
ar=aq
af:u=l0+t
as=16
v=t+r
cl= *_i64(a,uint32(v))
*_i64(a,uint32(u+as))=cl
at=24
cm= *_i64(a,uint32(v+8))
*_i64(a,uint32(u+at))=cm
au=32
cn= *_i64(a,uint32(v+as))
*_i64(a,uint32(u+au))=cn
co= *_i64(a,uint32(v+at))
*_i64(a,uint32(u+40))=co
K=ar+4
if f&-4!=K{t=t+au
ar=K
goto af
}
if f&3==0{goto d
}
av=K
goto S
u: *_i32(a,uint32(c))=15
w=aI
goto f
v:aK=4
bN=Fn35514(m,h+aK,o+aK)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i64(a,uint32(h)+80)= -1
*_i64(a,uint32(h)+72)=4294967297
*_i32(a,uint32(h)+68)=bJ
goto g
w:aL= -1
goto x
z: *_i32(a,uint32(c))=15
A= -1
goto j
A:b5=Fn35514(m,i+4,z)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i64(a,uint32(i)+80)= -1
*_i64(a,uint32(i)+72)=4294967297
*_i32(a,uint32(i)+68)=b1
goto k
B:aS= -1
goto C
D:aT=ca
goto E
F:cb= *_i32(a,uint32(b)+20)
if T&2!=0{goto ag
}
aU=cb
ah:cc=int32(*_u16(a,uint32(aU)))
B=cc+1
goto G
ag:aU=b+10
goto ah
H:C=cf
goto I
J:aX=B
goto K
L:V=aX
goto M
N:aZ=C-V
if aV<aZ{goto ai
}
W=aZ
aj:if U&2!=0{goto ak
}
a0= *_i32(a,uint32(z)+16)
if a0!=0{X=W
Y=a0
goto l
}
goto O
ai:W=aV
goto aj
ak:X=W
Y=b+10
goto l
}
func Fn35006(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var ac,aW,aX,aY,b,ad,aZ,ae,p,q,N,af,a0,u,a1,O int32
var P,Q,R,j,k,S,v,a2,T,a3,U,V,W,ag,a4,ah int32
var a5,X,a6,a7,Y,a8,c,a9,ai,aj,ak,ba,Z,al,bb,am int32
var an,ao,bc,bd,ap,aq,ar,as,at,au,av,aw,ax,ay,be,w int32
var x,y,z,A,B,C,D,E,bf,bg,bh,bi,bj,bk,r,az int32
var aA,e,d,aa,aB,aC,aD,aE,aF,aG,bl,aH,s,F,aI,aJ int32
var aK,G,aL,aM,aN,bm,aO,t,H,ab,bn,bo,bp,aP,aQ,aR int32
var aS,l,I,f,g,h,J,i,n,bq,br,aT,bs,bt,K,aU int32
var bu,bv,o,aV,bw,bx,L,by,bz,bA,bB,bC int32
ac=l5
aW=m.G0
aX=m.G4
if aW-aX<65536{goto k
}
aY=m.G0
b=aY-32
m.G0=b
ad=0
*_i32(a,uint32(b)+28)=ad
if l6==ad{goto a
}
aZ= *_i32(a,uint32(l6))
if 0<aZ{goto a
}
if l0==0{goto h
}
if l1==0{goto h
}
if l3!=0{goto l
}
h: *_i32(a,uint32(l6))=1
a:m.G0=b+32
return
k:base.Wasm_trap_unreachable()
for{}
l:if 2147483649<=uint32(l4){goto m
}
ae=l4+2147483647
n:p=l4-base.B2i32(ae==l4)
q= *_i32(a,uint32(l3))
if uint32(p)<uint32(q){goto b
}
N= *_i32(a,uint32(l1))
if uint32(l2)<uint32(N){goto b
}
af=p-q
if base.B2i32(uint32(q)<uint32(p))&base.B2i32(2147483646<uint32(af))!=0{goto b
}
if af&1!=0{goto b
}
if base.B2i32(uint32(l2)<=uint32(N))|base.B2i32(0<=l2-N)!=0{goto o
}
b: *_i32(a,uint32(l6))=1
goto a
o:a0=int32(*_i8(a,uint32(l0)+63))
if 0<a0{goto p
}
q:if ac!=0{goto i
}
if q!=p{goto i
}
a5=int32(*_i8(a,uint32(l0)+253))
if 0<=a5{goto a
}
i: *_u8(a,uint32(b)+2)=uint8(ac)
*_i32(a,uint32(b)+4)=l0
X= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+24)=X
*_i32(a,uint32(b)+12)=p
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+20)=l2
a6=28
*_u16(a,uint32(b))=uint16(a6)
a7= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+16)=a7
Y=0
a8=m.G0
c=a8-48
m.G0=c
a9= *_i32(a,uint32(l0)+24)
ai= *_i32(a,uint32(a9)+20)
if X!=0{goto r
}
ak=0
s:ba= *_i32(a,uint32(ai)+32)
Z=ak
al=ba
t:bb= *_i32(a,uint32(b)+16)
am= *_i32(a,uint32(b)+8)
an=int32(*_i8(a,uint32(l0)+253))
if 0<=an{goto u
}
bc=int32(*_u8(a,uint32(b)+2))
bd= *_i32(a,uint32(b)+12)
ap=an<<1
aq=0-ap
if aq!=0{goto v
}
w: *_i32(a,uint32(b)+12)=c-ap
ar=0
*_u8(a,uint32(b)+2)=uint8(ar)
*_u8(a,uint32(l0)+253)=uint8(ar)
*_i32(a,uint32(b)+8)=c
as=Z
at= -1
au=bc
av=bd
aw=am
x:ax=l0+112
ay=l0+184
be= *_i32(a,uint32(l6))
w=as
x=at
y=be
z=X
A=aw
B=am
C=au
D=av
E=bb
e:if 0<y{r=1
goto c
}
m.T0[al].(func(*base.Module,int32,int32))(m,b,l6)
a=m.M
bf=m.ExcPending
if bf!=0{goto f
}
bg= *_i32(a,uint32(l6))
if 0<bg{r=1
goto c
}
bh=int32(*_u8(a,uint32(b)+2))
if bh==0{r=1
goto c
}
bi= *_i32(a,uint32(b)+8)
bj= *_i32(a,uint32(b)+12)
if bi!=bj{r=1
goto c
}
bk= *_i32(a,uint32(l0)+56)
r=base.B2i32(bk!=0)
c:az=0
aA=w
e=x
d=z
aa=A
aB=B
aC=C
aD=az
aE=D
aF=E
aG=az
y:if d==0{goto z
}
bl= *_i32(a,uint32(b)+16)
aH=bl-aF
if aH<=0{goto A
}
s=d+aH<<2
if e<0{goto B
}
F=e-aD
C:if F==0{goto g
}
if F<=0{goto D
}
G=d
E:aL= *_i32(a,uint32(G))
if 0<=aL{goto F
}
G:aM=G+4
if uint32(aM)<uint32(s){G=aM
goto E
}
g: *_i32(a,uint32(b)+24)=s
aN=s
H:if e<0{goto I
}
bm= *_i32(a,uint32(b)+8)
aO=(bm-aB)>>1+e
J:t=aN
H=aO
K:ab=int32(*_i8(a,uint32(l0)+253))
if ab<0{goto L
}
M:l=aA
I=H
f=aa
g=aC
h=aE
N:J= *_i32(a,uint32(b)+16)
i= *_i32(a,uint32(b)+8)
n= *_i32(a,uint32(l6))
if n<=0{goto O
}
if aG|base.B2i32(uint32(n-13)<4294967293)!=0{goto P
}
bv= *_i32(a,uint32(l0)+56)
o=bv
aV=base.B2i32(n!=10)
Q:if uint32(o)<=65535{goto R
}
bw=o&1023|56320
*_u16(a,uint32(l0)+114)=uint16(bw)
bx=int32(uint32(o)>>10)-10304
*_u16(a,uint32(l0)+112)=uint16(bx)
L=2
S: *_i32(a,uint32(l0)+56)=0
*_u8(a,uint32(l0)+64)=uint8(L)
by= *_i32(a,uint32(l0)+12)
bz= *_i32(a,uint32(l0))
m.T0[bz].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,by,b,ax,L,o,aV,l6)
a=m.M
bA=m.ExcPending
if bA!=0{goto f
}
aA=l
e=I
d=t
aa=f
aB=i
aC=g
aD=L
aE=h
aF=J
aG=1
goto y
m:ae= -1
goto n
p:u=b+28
if u!=0{goto T
}
O=0
U:P= *_i32(a,uint32(l1))
Q=int32(*_i8(a,uint32(l0)+63))
if 0<Q{goto V
}
W=O
ag=P
W: *_i32(a,uint32(l1))=ag
a4=0
*_u8(a,uint32(l0)+63)=uint8(a4)
if W!=0{goto X
}
Y:ah=0
Z:if ah!=0{goto a
}
goto q
T:a1= *_i32(a,uint32(u))
O=a1
goto U
V:R=l0+76
j=O
k=0
aa:S=P+k
if l2==S{goto ab
}
a3=int32(*_u8(a,uint32(k+R)))
*_u8(a,uint32(S))=uint8(a3)
if j!=0{goto ac
}
U=0
ad:V=k+1
if Q!=V{j=U
k=V
goto aa
}
W=U
ag=P+V
goto W
ab:v=0
ae:a2=int32(*_u8(a,uint32(v+(k+R))))
*_u8(a,uint32(v+R))=uint8(a2)
T=v+1
if T+k<Q{v=T
goto ae
}
*_i32(a,uint32(l1))=S
*_u8(a,uint32(l0)+63)=uint8(T)
if j!=0{goto af
}
ag: *_i32(a,uint32(l6))=15
ah=1
goto Z
af: *_i32(a,uint32(u))=j
goto ag
ac: *_i32(a,uint32(j))= -1
U=j+4
goto ad
X: *_i32(a,uint32(u))=W
goto Y
r:aj= *_i32(a,uint32(ai)+36)
if aj!=0{Z=Y
al=aj
goto t
}
ak= -1
goto s
u:ao=0
as=ao
at=Z
au=Y
av=Y
aw=ao
goto x
v:base.MemoryCopy(m,c,l0+184,aq)
goto w
ah:m.G0=c+48
bB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l3))=bB
bC= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1))=bC
goto a
f:return
z:t=0
H=e
goto K
A:aN=d
goto H
B:F= -1
goto C
D:aI=d+4
if uint32(aI)<uint32(s){goto ai
}
aJ=aI
aj:aK=(d^-1+aJ)&-4+4
if aK==0{goto g
}
base.MemoryFill(m,d,int32(255),aK)
goto g
ai:aJ=s
goto aj
F: *_i32(a,uint32(G))=F+aL
goto G
I:aO=e
goto J
L:if aa!=0{*_i32(a,uint32(l6))=5
goto M
}
bn=int32(*_u8(a,uint32(b)+2))
bo= *_i32(a,uint32(b)+12)
bp= *_i32(a,uint32(b)+8)
aP=ab<<1
aQ=0-aP
if aQ!=0{goto ak
}
al: *_i32(a,uint32(b)+12)=c-aP
aR=0
*_u8(a,uint32(b)+2)=uint8(aR)
*_u8(a,uint32(l0)+253)=uint8(aR)
*_i32(a,uint32(b)+8)=c
aS=H+ab
l=H
I=aS|aS>>31
f=bp
g=bn
h=bo
goto N
ak:base.MemoryCopy(m,c,ay,aQ)
goto al
d:goto ah
O:bq= *_i32(a,uint32(b)+12)
if uint32(i)<uint32(bq){goto am
}
if f!=0{goto an
}
br=int32(*_u8(a,uint32(b)+2))
if br==0{goto d
}
aT= *_i32(a,uint32(l0)+56)
if aT!=0{goto ao
}
if r!=0{w=l
x=I
y=n
z=t
A=0
B=i
C=g
D=h
E=J
goto e
}
Fn35007(m,l0,2,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto f
}
goto d
am:w=l
x=I
y=n
z=t
A=f
B=i
C=g
D=h
E=J
goto e
an: *_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=f
*_u8(a,uint32(b)+2)=uint8(g)
w=l
x=l
y=n
z=t
A=0
B=i
C=g
D=h
E=J
goto e
ao: *_i32(a,uint32(l6))=11
o=aT
aV=1
goto Q
P:if f==0{goto d
}
bt= *_i32(a,uint32(b)+12)
K=(bt-i)>>1
if 0<K{goto ap
}
aq: *_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=f
*_u8(a,uint32(b)+2)=uint8(g)
goto d
ap:if K<=0{goto j
}
aU=K<<1
if aU==0{goto j
}
base.MemoryCopy(m,ay,i,aU)
j:bu=0-K
*_u8(a,uint32(l0)+253)=uint8(bu)
goto aq
R: *_u16(a,uint32(ax))=uint16(o)
L=1
goto S
}
func Fn36130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var aJ,t,c,l,u,X,n,Y,o,Z,p,aa,aK,aL,aM,d int32
var v,ab,ac,H,aN,aO,aP,aQ,aR,I,aS,J,h,ad,w,ae int32
var K,i,x,y,j,k,L,aT,aU,aV,N,af,ag,e,ah,s int32
var ai,aj,O,aW,z,ak,P,f,al,Q,R,aX,aY,am,an,A int32
var ao,aZ,ap,aq,B,g,S,a0,a1,ar,as,at,C,D,E,a2 int32
var a3,a4,a5,au,av,aw,T,U,ax,a6,ay,az,aA,aB,aC,aD int32
var aE,V,q,a7,W,aF,aG,a8,F,G,r,aH,a9,ba,aI,b int32
var bb int64
_,_=aQ,aU
aJ=m.G0
t=aJ-16
m.G0=t
c= -232
if 4<uint32(l5){b=c
goto a
}
if uint32(l5)<uint32(l7){b=c
goto a
}
if l3&3==0{b=c
goto a
}
if l4==0{b=c
goto a
}
if l5==0{goto c
}
l= *_i32(a,uint32(l6))
if l==0{b=c
goto a
}
u=l5-l7
if u<=0{goto k
}
if 17<uint32(l){b=c
goto a
}
if int32(1)<<(uint(l)%32)&196670==0{b=c
goto a
}
l:if l5==1{goto c
}
n= *_i32(a,uint32(l6)+4)
if n==0{b=c
goto a
}
if u<=1{goto m
}
if 17<uint32(n){b=c
goto a
}
if int32(1)<<(uint(n)%32)&196670==0{b=c
goto a
}
n:if l5==2{goto c
}
o= *_i32(a,uint32(l6)+8)
if o==0{b=c
goto a
}
if u<=2{goto o
}
if 17<uint32(o){b=c
goto a
}
if int32(1)<<(uint(o)%32)&196670==0{b=c
goto a
}
p:if l5==3{goto c
}
p= *_i32(a,uint32(l6)+12)
if p==0{b=c
goto a
}
if u<=3{goto q
}
if 17<uint32(p){b=c
goto a
}
if int32(1)<<(uint(p)%32)&196670==0{b=c
goto a
}
c:aK=Fn36131(m,l0,l1,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto d
}
if aK==0{goto r
}
aM=m.G0
d=aM-32
m.G0=d
v= *(*int32)(unsafe.Add(a,_consts[250]))
ab=t+12
ac=0
*_i32(a,uint32(ab))=ac
H=l2-l1
if H<=ac{goto s
}
*_i32(a,uint32(d)+12)=0
if v!=0{goto t
}
J=Fn36269(m,5)
a=m.M
if J<=0{goto h
}
h=Fn38022(m,16)
a=m.M
if h==0{goto h
}
*_i32(a,uint32(h)+8)=0
*_i32(a,uint32(h))=27933768
*_i32(a,uint32(h)+4)=J
ad=Fn38024(m,J,4)
a=m.M
*_i32(a,uint32(h)+12)=ad
if ad!=0{goto u
}
Fn38023(m,h)
a=m.M
h:w=0
v:if w==0{goto w
}
*(*int32)(unsafe.Add(a,_consts[250]))=w
ae=w
x:K= -5
i=Fn38022(m,12)
a=m.M
if i==0{e=K
goto b
}
x= *_i32(a,uint32(l0)+12)
y=l2-l1
j=Fn38022(m,x+y)
a=m.M
if j==0{goto e
}
if y!=0{goto y
}
z:if x<=0{goto e
}
if x==0{goto e
}
base.MemoryFill(m,j+y,int32(0),x)
e: *_i32(a,uint32(i))=j
if j==0{goto A
}
k=Fn38022(m,16)
a=m.M
if k==0{e=K
goto b
}
*_i32(a,uint32(k)+8)=j
*_i32(a,uint32(k)+4)=0
*_i32(a,uint32(k))=l0
*_i32(a,uint32(k)+12)=j+H
L=Fn36272(m,ae,k,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto d
}
if L!=0{goto B
}
C: *_i32(a,uint32(i)+4)=H
aU=28253028
aV= *(*int32)(unsafe.Add(a,_consts[251]))
N=aV+1
*_i32(a,uint32(i)+8)=N
*(*int32)(unsafe.Add(a,_consts[251]))=N
af=i
ag=N
D: *_i32(a,uint32(ab))=af
e=ag
b:m.G0=d+32
if e<0{goto i
}
ah= *(*int32)(unsafe.Add(a,_consts[252]))
if ah==0{goto E
}
z=ah
F:ak= *_i32(a,uint32(z))
if e<ak{goto G
}
P=ak
f=z
H:al= *_i32(a,uint32(f)+8)
Q= *_i32(a,uint32(f)+4)
if P<Q{goto I
}
R=Fn38025(m,al,Q*152)
a=m.M
if R==0{goto J
}
*_i32(a,uint32(f)+8)=R
*_i32(a,uint32(f)+4)=Q<<1
aX= *_i32(a,uint32(f))
aY= *(*int32)(unsafe.Add(a,_consts[252]))
am=R
an=aX
A=aY
K:ao=76
base.MemoryFill(m,am+an*ao,int32(0),ao)
aZ= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aZ+1
ap= *_i32(a,uint32(A))
if ap<=e{P=ap
f=A
goto H
}
aq=A
L:B= *_i32(a,uint32(aq)+8)
g=B+e*76
*_i32(a,uint32(g)+20)=l7
*_i32(a,uint32(g)+16)=l5
S=0
*_i32(a,uint32(g)+12)=S
*_i32(a,uint32(g)+8)=l4
*_i32(a,uint32(g)+4)=l3
*_i32(a,uint32(g))=S
a0= *_i32(a,uint32(t)+12)
a1= *_i32(a,uint32(a0))
*_i32(a,uint32(g)+72)=a1
if l5==S{goto j
}
ar=l5&3
if 4<=uint32(l5){goto M
}
av=0
N:aw=av<<2
T=l6+aw
U=aw+e*76+B+24
ax=ar
O:a6= *_i32(a,uint32(T))
*_i32(a,uint32(U))=a6
ay=4
az=ax-1
if az!=0{T=T+ay
U=U+ay
ax=az
goto O
}
j:if l7<=0{goto i
}
if l8==0{b= -30
goto a
}
aA=e*76
aB=3
aC=B+(aA+l5<<(uint(aB)%32)-l7<<(uint(aB)%32))
aD=2
aE=l5-l7
V=aA+l5<<(uint(aD)%32)-l7<<(uint(aD)%32)+B+24
q=0
P:a7= *_i32(a,uint32(V))
if a7==4{goto Q
}
bb= *_i64(a,uint32(l8+q))
*_i64(a,uint32(q+aC+40))=bb
R:aI=aE+1
if aI<l5{aE=aI
V=V+4
q=q+8
goto P
}
i:b=e
a:m.G0=t+16
return b
k:if l&(l-1)!=0{b=c
goto a
}
X=base.I32_ctz(l)
if 4<uint32(X){b=c
goto a
}
if X!=3{goto l
}
b=c
goto a
m:if n&(n-1)!=0{b=c
goto a
}
Y=base.I32_ctz(n)
if 4<uint32(Y){b=c
goto a
}
if Y!=3{goto n
}
b=c
goto a
o:if o&(o-1)!=0{b=c
goto a
}
Z=base.I32_ctz(o)
if 4<uint32(Z){b=c
goto a
}
if Z!=3{goto p
}
b=c
goto a
q:if p&(p-1)!=0{b=c
goto a
}
aa=base.I32_ctz(p)
if 4<uint32(aa){b=c
goto a
}
if aa!=3{goto c
}
b=c
goto a
d:return 0
r:b= -228
goto a
s:e= -228
goto b
t: *_i32(a,uint32(d)+28)=l2
*_i32(a,uint32(d)+24)=l1
*_i32(a,uint32(d)+20)=0
*_i32(a,uint32(d)+16)=l0
aN=Fn36271(m,v,d+16,d+12)
a=m.M
aO=m.ExcPending
if aO!=0{goto d
}
if l0==27952672{goto f
}
if aN!=0{goto f
}
aP=int32(*_u8(a,uint32(l0)+76))
if aP&1==0{goto f
}
*_i32(a,uint32(d)+28)=l2
*_i32(a,uint32(d)+24)=l1
*_i32(a,uint32(d)+20)=0
*_i32(a,uint32(d)+16)=27952672
aQ=Fn36271(m,v,d+16,d+12)
a=m.M
aR=m.ExcPending
if aR!=0{goto d
}
f:I= *_i32(a,uint32(d)+12)
if I==0{ae=v
goto x
}
aS= *_i32(a,uint32(I)+8)
af=I
ag=aS
goto D
u:w=h
goto v
w:e= -5
goto b
y:base.MemoryCopy(m,j,l1,y)
goto z
A:Fn38023(m,i)
a=m.M
e=K
goto b
B:Fn38023(m,k)
a=m.M
if L<0{e=L
goto b
}
goto C
E: *(*int32)(unsafe.Add(a,_consts[252]))=0
s=Fn38022(m,12)
a=m.M
if s!=0{goto S
}
aj= -5
T:O=aj
U:if O!=0{b=O
goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[252]))
z=aW
goto F
S:ai=Fn38022(m,760)
a=m.M
if ai!=0{*_i32(a,uint32(s)+8)=ai
*_i64(a,uint32(s))=42949672960
*(*int32)(unsafe.Add(a,_consts[252]))=s
aj=0
goto T
}
Fn38023(m,s)
a=m.M
O= -5
goto U
G:aq=z
goto L
I:am=al
an=P
A=f
goto K
J:b= -5
goto a
M:as=2
at=int32(uint32(l5)>>(uint(as)%32))&1
C=0
V:D=g+C
E=l6+C
a2= *_i32(a,uint32(E))
*_i32(a,uint32(D+24))=a2
a3= *_i32(a,uint32(E+4))
*_i32(a,uint32(D+28))=a3
a4= *_i32(a,uint32(E+8))
*_i32(a,uint32(D+32))=a4
a5= *_i32(a,uint32(E+12))
*_i32(a,uint32(D+36))=a5
au=C+16
if at<<4!=au{C=au
goto V
}
if ar==0{goto j
}
av=at<<(uint(as)%32)
goto N
Q:W=l8+q
aF= *_i32(a,uint32(W))
aG=W+4
a8= *_i32(a,uint32(aG))
F= *_i32(a,uint32(l0)+12)
G=a8-aF
r=Fn38022(m,F+G)
a=m.M
if r==0{goto g
}
if G!=0{goto W
}
X:if F<=0{goto g
}
if F==0{goto g
}
base.MemoryFill(m,r+G,int32(0),F)
g:if r==0{goto Y
}
aH=q+aC
*_i32(a,uint32(aH+40))=r
a9= *_i32(a,uint32(aG))
ba= *_i32(a,uint32(W))
*_i32(a,uint32(aH+44))=r+(a9-ba)
goto R
W:base.MemoryCopy(m,r,aF,G)
goto X
Y:b= -5
goto a
}
func Fn36175(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bc,b,al,am,an,ao,v,ap,r,aq,bd,g,be,bf,bg,bh int32
var bi,bj,bk,c,ar,h,as,bl,bm,bn,bo,bp,bq,br,i,at int32
var k,f,bs,au,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,j,bP,bQ,bR,bS,bT int32
var bU,bV,bW,av,w,n,aw,I,J,o,ax,K,ay,L,N,O int32
var x,y,az,bX,P,Q,aA,aB,R,S,aC,T,aD,aE,aF,z int32
var l,aG,p,U,A,V,aH,s,t,W,X,aI,B,C,aJ,aK int32
var aL,aM,bY,Y,aN,Z,aa,D,aO,ab,ac,aP,aQ,aR,aS,aT int32
var E,F,ad,ae,af,bZ,b0,d,q,aU,aV,aW,b1,aX,G,ag int32
var aY,aZ,b2,a0,ah,ai,a1,a2,a3,a4,a5,a6,aj,a7,H,b3 int32
var a8,b4,u,a9,ba,b5,ak,bb,e int32
bc=m.G0
b=bc-96
m.G0=b
al=16
am=l1+al
an= *_i32(a,uint32(l1)+12)
ao=1
v=an&ao
ap=l0+al
r= *_i32(a,uint32(l0)+12)
aq=r&ao
if aq!=0{goto n
}
c=ap
o:ar= *_i32(a,uint32(am))
if v!=0{goto p
}
i=am
at=ar
q:k= *_i32(a,uint32(l1)+48)
f= *_i32(a,uint32(l0)+48)
bs= *_i32(a,uint32(c))
au=bs&at
*_i32(a,uint32(c))=au
bt= *_i32(a,uint32(c)+4)
bu= *_i32(a,uint32(i)+4)
*_i32(a,uint32(c)+4)=bt&bu
bv= *_i32(a,uint32(c)+8)
bw= *_i32(a,uint32(i)+8)
*_i32(a,uint32(c)+8)=bv&bw
bx= *_i32(a,uint32(c)+12)
by= *_i32(a,uint32(i)+12)
*_i32(a,uint32(c)+12)=bx&by
bz= *_i32(a,uint32(c)+16)
bA= *_i32(a,uint32(i)+16)
*_i32(a,uint32(c)+16)=bz&bA
bB= *_i32(a,uint32(c)+20)
bC= *_i32(a,uint32(i)+20)
*_i32(a,uint32(c)+20)=bB&bC
bD= *_i32(a,uint32(c)+24)
bE= *_i32(a,uint32(i)+24)
*_i32(a,uint32(c)+24)=bD&bE
bF= *_i32(a,uint32(c)+28)
bG= *_i32(a,uint32(i)+28)
*_i32(a,uint32(c)+28)=bF&bG
if c!=ap{goto r
}
s:if r&1!=0{goto t
}
u:bW= *_i32(a,uint32(l2)+8)
if bW==1{goto f
}
av=1
if r&av&(an&av)==0{goto v
}
aL=0
aM=Fn36173(m,l2,f,aL,k,aL,b+92)
a=m.M
if aM!=0{e=aM
goto a
}
bY= *_i32(a,uint32(b)+92)
ak=bY
g: *_i32(a,uint32(l0)+48)=ak
if f==0{goto f
}
bb= *_i32(a,uint32(f))
if bb!=0{goto w
}
x:Fn38023(m,f)
a=m.M
f:e=0
a:m.G0=b+96
return e
n:bd= *_i32(a,uint32(l0)+16)
g= -1
*_i32(a,uint32(b)+48)=bd^g
be= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b)+52)=be^g
bf= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+56)=bf^g
bg= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+60)=bg^g
bh= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+64)=bh^g
bi= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(b)+68)=bi^g
bj= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+72)=bj^g
bk= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+76)=bk^g
c=b+48
goto o
p:h= -1
as=ar^h
*_i32(a,uint32(b)+16)=as
bl= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+20)=bl^h
bm= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=bm^h
bn= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+28)=bn^h
bo= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+32)=bo^h
bp= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+36)=bp^h
bq= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+40)=bq^h
br= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(b)+44)=br^h
i=b+16
at=as
goto q
r: *_i32(a,uint32(l0)+16)=au
bH= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l0)+20)=bH
bI= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+24)=bI
bJ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+28)=bJ
bK= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+32)=bK
bL= *_i32(a,uint32(c)+20)
*_i32(a,uint32(l0)+36)=bL
bM= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l0)+40)=bM
bN= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+44)=bN
goto s
t:bO= *_i32(a,uint32(l0)+16)
j= -1
*_i32(a,uint32(l0)+16)=bO^j
bP= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=bP^j
bQ= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=bQ^j
bR= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bR^j
bS= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=bS^j
bT= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=bT^j
bU= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=bU^j
bV= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=bV^j
goto u
d:if r&1==0{ak=d
goto g
}
q=b+12
aU=0
*_i32(a,uint32(q))=aU
if d==aU{goto h
}
aV= *_i32(a,uint32(d))
aW= *_i32(a,uint32(aV))
if aW<=0{goto h
}
b1= *_i32(a,uint32(l2)+12)
if b1<=1{goto y
}
aX=0
z:G=aV+4
ag=aX
aY=aW
A:aZ= *_i32(a,uint32(G+4))
b2= *_i32(a,uint32(G))
a0=b2-1
if uint32(a0)<uint32(ag){goto i
}
ah=Fn36144(m,q,ag,a0)
a=m.M
if ah==0{goto i
}
ai= *_i32(a,uint32(q))
if ai==0{H=ah
goto c
}
a1= *_i32(a,uint32(ai))
if a1!=0{goto B
}
C:Fn38023(m,ai)
a=m.M
u=ah
j:if u!=0{goto D
}
if d!=0{goto E
}
F:b5= *_i32(a,uint32(b)+12)
ak=b5
goto g
b:b0= *_i32(a,uint32(b)+92)
d=b0
goto d
e: *_i32(a,uint32(F)+8)=ae
af= *_i32(a,uint32(E)+4)
*_i32(a,uint32(F)+4)=af
if af==0{goto b
}
bZ= *_i32(a,uint32(E))
base.MemoryCopy(m,ad,bZ,af)
goto b
G:if Q==0{goto b
}
if y==0{goto b
}
Y=0
H:aN=P+4+Y<<3
Z= *_i32(a,uint32(aN)+4)
aa= *_i32(a,uint32(aN))
D=x+8
aO=y
I:ab= *_i32(a,uint32(D-4))
if uint32(ab)<=uint32(Z){goto J
}
K:aT=Y+1
if aT!=Q{Y=aT
goto H
}
goto b
v:w=0
*_i32(a,uint32(b)+92)=w
if f==w{goto L
}
if k!=0{goto M
}
if v==0{goto b
}
o=Fn38022(m,12)
a=m.M
*_i32(a,uint32(b)+92)=o
ax= -5
if o==0{e=ax
goto a
}
K= *_i32(a,uint32(f)+8)
if 0<K{goto N
}
ay=f
L=o
O:N=0
*_i32(a,uint32(L))=N
E=ay
F=L
ad=N
ae=N
goto e
M:x= *_i32(a,uint32(k))
y= *_i32(a,uint32(x))
if aq!=0{goto P
}
P= *_i32(a,uint32(f))
Q= *_i32(a,uint32(P))
if v==0{goto G
}
aA=x
aB=P
R=Q
S=y
Q:if R==0{goto b
}
aC=0
T=aC
R:aD=aB+4+T<<3
aE= *_i32(a,uint32(aD)+4)
aF= *_i32(a,uint32(aD))
if S<=aC{B=aF
C=aE
goto k
}
z=aA+8
l=aF
aG=S
p=aE
S:U= *_i32(a,uint32(z))
A= *_i32(a,uint32(z-4))
if uint32(A)<uint32(l){goto T
}
if uint32(p)<uint32(A){goto U
}
V=A-1
if uint32(p)<=uint32(U){goto V
}
if uint32(V)<uint32(l){goto l
}
aH=Fn36144(m,b+92,l,V)
a=m.M
if aH!=0{e=aH
goto a
}
l:s=U+1
t=p
m:if uint32(t)<uint32(s){B=s
C=t
goto k
}
W=s
X=t
W:aI=aG-1
if aI!=0{z=z+8
l=W
aG=aI
p=X
goto S
}
B=W
C=X
k:if uint32(B)<=uint32(C){goto X
}
Y:aK=T+1
if aK!=R{T=aK
goto R
}
goto b
N:O=Fn38022(m,K)
a=m.M
*_i32(a,uint32(o))=O
if O!=0{goto Z
}
Fn38023(m,o)
a=m.M
e=ax
goto a
L:if k==0{d=w
goto d
}
if r&1==0{d=w
goto d
}
n=Fn38022(m,12)
a=m.M
*_i32(a,uint32(b)+92)=n
aw= -5
if n==0{e=aw
goto a
}
I= *_i32(a,uint32(k)+8)
if I<=0{ay=k
L=n
goto O
}
J=Fn38022(m,I)
a=m.M
*_i32(a,uint32(n))=J
if J!=0{E=k
F=n
ad=J
ae=I
goto e
}
Fn38023(m,n)
a=m.M
e=aw
goto a
Z:E=f
F=o
ad=O
ae=K
goto e
P:if v!=0{goto b
}
az= *_i32(a,uint32(f))
bX= *_i32(a,uint32(az))
aA=az
aB=x
R=y
S=bX
goto Q
T:if uint32(l)<=uint32(U){goto l
}
W=l
X=p
goto W
U:s=A
t=p
goto m
V:s=l
t=V
goto m
X:aJ=Fn36144(m,b+92,B,C)
a=m.M
if aJ!=0{e=aJ
goto a
}
goto Y
J:ac= *_i32(a,uint32(D))
if uint32(aa)<=uint32(ac){goto aa
}
ab:aS=aO-1
if aS!=0{D=D+8
aO=aS
goto I
}
goto K
aa:if uint32(ab)<uint32(aa){goto ac
}
aP=ab
ad:if uint32(Z)<uint32(ac){goto ae
}
aQ=ac
af:aR=Fn36144(m,b+92,aP,aQ)
a=m.M
if aR!=0{e=aR
goto a
}
goto ab
ac:aP=aa
goto ad
ae:aQ=Z
goto af
h:b3= *_i32(a,uint32(l2)+12)
if b3<=1{goto ag
}
a8=0
ah:b4=Fn36144(m,q,a8,-1)
a=m.M
u=b4
goto j
y:aX=128
goto z
c:u=H
goto j
ai:a6=Fn36144(m,q,a4,-1)
a=m.M
if a6==0{H=a2
goto c
}
aj= *_i32(a,uint32(q))
if aj!=0{goto aj
}
ak:H=a6
goto c
i:a2=0
if aZ== -1{H=a2
goto c
}
a3=1
a4=aZ+a3
a5=aY-a3
if a5!=0{G=G+8
ag=a4
aY=a5
goto A
}
goto ai
B:Fn38023(m,a1)
a=m.M
goto C
aj:a7= *_i32(a,uint32(aj))
if a7!=0{goto al
}
am:Fn38023(m,aj)
a=m.M
goto ak
al:Fn38023(m,a7)
a=m.M
goto am
ag:a8=128
goto ah
D:if d==0{e=u
goto a
}
a9= *_i32(a,uint32(d))
if a9!=0{goto an
}
ao:Fn38023(m,d)
a=m.M
e=u
goto a
an:Fn38023(m,a9)
a=m.M
goto ao
E:ba= *_i32(a,uint32(d))
if ba!=0{goto ap
}
aq:Fn38023(m,d)
a=m.M
goto F
ap:Fn38023(m,ba)
a=m.M
goto aq
w:Fn38023(m,bb)
a=m.M
goto x
}
func Fn37574(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,y,ah,a9,dj,dk,ba,bb,ai,bc,aj,dl,dm,bd,be,bf int32
var ak,w,bg,bh,al,bi,dn,bj,bk,bl,z,am,an,A,bm,ao int32
var bn,ap,bo,bp,bq,br,bs,B,C,bt,aq,bu,bv,ar,bw,bx int32
var as,by,bz,at,bA,bB,au,bC,bD,do,D,dp,av,s,bE,bF int32
var aw,bG,bH,bI,t,ax,j,dq,bJ,bK,bL,bM,dr,bN,ds,h int32
var dt,l,bO,d,du,bP,E,F,bQ,dv,ay,dw,bR,bS,bT,bU int32
var b,n,G,bV,dx,az,dy,bW,bX,aA,H,bY,dz,aB,dA,bZ int32
var b0,b1,aC,I,b2,dB,aD,dC,b3,b4,aE,J,b5,dD,aF,dE int32
var b6,b7,aG,K,b8,dF,aH,dG,b9,ca,aI,L,cb,dH,aJ,dI int32
var cc,cd,aK,N,ce,dJ,aL,dK,cf,cg,aM,O,ch,dL,aN,dM int32
var ci,cj,f,P,Q,ck,dN,aO,dO,cl,cm,cn,co,dP,dQ,aP int32
var cp,R,u,cq,cr,aQ,cs,ct,v,aR,k,dR,cu,cv,cw,cx int32
var dS,cy,dT,i,dU,o,cz,e,dV,cA,S,T,cB,dW,aS,dX int32
var cC,cD,cE,cF,c,p,U,cG,dY,aT,dZ,cH,cI,aU,V,cJ int32
var d0,aV,d1,cK,cL,cM,aW,W,cN,d2,aX,d3,cO,cP,aY,X int32
var cQ,d4,aZ,d5,cR,cS,a0,Y,cT,d6,a1,d7,cU,cV,a2,Z int32
var cW,d8,a3,d9,cX,cY,a4,aa,cZ,ea,a5,eb,c0,c1,a6,ab int32
var c2,ec,a7,ed,c3,c4,g,ac,ad,c5,ee,a8,ef,c6,c7,c8 int32
var c9,da,q int32
var x,db,dc,dd,de,df,dg,ae,af,dh,ag,di int64
r=8
y= *_i32(a,uint32(l1)+12)
if 4<uint32(y){q=r
goto c
}
ah= *_i32(a,uint32(l1)+16)
if 4<uint32(ah){q=r
goto c
}
if 4<uint32(y+ah){q=r
goto c
}
a9= *_i32(a,uint32(l1)+20)
if 4<uint32(a9){q=r
goto c
}
dj= *_i32(a,uint32(l1)+28)
if 271<uint32(dj-2){q=r
goto c
}
dk= *_i32(a,uint32(l1)+24)
ba=1
if uint32(ba)<uint32(dk-ba){q=r
goto c
}
x=0
*_i64(a,uint32(l0)+24)=x
*_i64(a,uint32(l0)+32)=x
*_i64(a,uint32(l0)+484)=x
*_i64(a,uint32(l0)+492)=x
bb=0
*_i32(a,uint32(l0)+500)=bb
*_i32(a,uint32(l0)+2712)=y
*_u8(a,uint32(l0)+20)=uint8(bb)
ai= -1
*_i32(a,uint32(l0)+16)=ai
*_i64(a,uint32(l0)+8)=1
*_i64(a,uint32(l0))=x
bc=256
*_i32(a,uint32(l0)+2716)=bc<<(uint(ah)%32)-int32(uint32(bc)>>(uint(y)%32))
aj=ai<<(uint(a9)%32)
*_i32(a,uint32(l0)+2708)=int32(int64(aj)^int64(ai))
dl= *_i32(a,uint32(l1)+16)
dm= *_i32(a,uint32(l1)+12)
bd=dl+dm
if 23<uint32(bd){goto d
}
be=1
bf=int32(768)<<(uint(bd)%32)
if uint32(bf)<=uint32(be){goto f
}
ak=bf
g:w=l0
bg=ak& -256
h:db=288234774265332736
*_i64(a,uint32(w+2728))=db
*_i64(a,uint32(w+2720))=db
bh=bg-8
if bh!=0{w=w+16
bg=bh
goto h
}
if ak&1==0{goto d
}
al=w+2736
bi=1
i:dn=1024
*_u16(a,uint32(al))=uint16(dn)
bj=bi-1
if bj!=0{al=al+2
bi=bj
goto i
}
d:bk=0-aj
bl=bk&3
z=l0
am=0
j:an=0
if base.B2i32(4294967292<uint32(aj))==an{goto k
}
bn=an
l:ap=bn<<1
bo=bl
m:bp=ap+z
bq=1024
*_u16(a,uint32(bp)+uint32(_consts[254]))=uint16(bq)
*_u16(a,uint32(bp)+uint32(_consts[253]))=uint16(bq)
br=bo-1
if br!=0{ap=ap+2
bo=br
goto m
}
n:bs=1
B=am<<(uint(bs)%32)
C=1024
*_u16(a,uint32(l0+27704+B))=uint16(C)
*_u16(a,uint32(B+(l0+27680)))=uint16(C)
*_u16(a,uint32(B+(l0+27728)))=uint16(C)
*_u16(a,uint32(B+(l0+27752)))=uint16(C)
bt=am+bs
if bt!=12{z=z+32
am=bt
goto j
}
aq= -228
o:bu=l0+aq
*_i32(a,uint32(bu)+uint32(_consts[255]))=67109888
*_i64(a,uint32(bu)+uint32(_consts[256]))=288234774265332736
bv=aq+12
if bv!=0{aq=bv
goto o
}
ar= -128
p:bw=l0+ar
dd=288234774265332736
*_i64(a,uint32(bw)+uint32(_consts[257]))=dd
*_i64(a,uint32(bw)+uint32(_consts[258]))=dd
bx=ar+16
if bx!=0{ar=bx
goto p
}
as= -128
q:by=l0+as
de=288234774265332736
*_i64(a,uint32(by)+uint32(_consts[259]))=de
*_i64(a,uint32(by)+uint32(_consts[260]))=de
bz=as+16
if bz!=0{as=bz
goto q
}
at= -128
r:bA=l0+at
df=288234774265332736
*_i64(a,uint32(bA)+uint32(_consts[261]))=df
*_i64(a,uint32(bA)+uint32(_consts[262]))=df
bB=at+16
if bB!=0{at=bB
goto r
}
au= -128
s:bC=l0+au
dg=288234774265332736
*_i64(a,uint32(bC)+uint32(_consts[263]))=dg
*_i64(a,uint32(bC)+uint32(_consts[264]))=dg
bD=au+16
if bD!=0{au=bD
goto s
}
ae=288234774265332736
*_i64(a,uint32(l0)+uint32(_consts[265]))=ae
*_i64(a,uint32(l0)+uint32(_consts[266]))=ae
*_i64(a,uint32(l0)+uint32(_consts[255]))=ae
*_i64(a,uint32(l0)+uint32(_consts[256]))=ae
do= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+uint32(_consts[267]))=67109888
D=l0+28932
dp=int32(*_u8(a,uint32(l0)+2704))
av=int32(1)<<(uint(do)%32)
s=l0
bE=av
t:af=288234774265332736
*_i64(a,uint32(s)+uint32(_consts[268]))=af
*_i64(a,uint32(s)+uint32(_consts[269]))=af
*_i64(a,uint32(s)+uint32(_consts[270]))=af
*_i64(a,uint32(s)+uint32(_consts[271]))=af
bF=bE-1
if bF!=0{s=s+16
bE=bF
goto t
}
aw= -512
u:bG=l0+aw
dh=288234774265332736
*_i64(a,uint32(bG)+uint32(_consts[272]))=dh
*_i64(a,uint32(bG)+uint32(_consts[273]))=dh
bH=aw+16
if bH!=0{aw=bH
goto u
}
bI=1
if dp&bI==0{goto v
}
aP=av
cp=bI
w: *_i32(a,uint32(l0)+uint32(_consts[274]))=67109888
R=l0+47436
u=l0
cq=aP
x:ag=288234774265332736
*_i64(a,uint32(u)+uint32(_consts[275]))=ag
*_i64(a,uint32(u)+uint32(_consts[276]))=ag
*_i64(a,uint32(u)+uint32(_consts[277]))=ag
*_i64(a,uint32(u)+uint32(_consts[278]))=ag
cr=cq-1
if cr!=0{u=u+16
cq=cr
goto x
}
aQ= -512
y:cs=l0+aQ
di=288234774265332736
*_i64(a,uint32(cs)+uint32(_consts[279]))=di
*_i64(a,uint32(cs)+uint32(_consts[280]))=di
ct=aQ+16
if ct!=0{aQ=ct
goto y
}
if cp&1==0{goto z
}
A:da=0
*_i32(a,uint32(l0)+uint32(_consts[281]))=da
*_i64(a,uint32(l0)+uint32(_consts[282]))=2147483647
*_i32(a,uint32(l0)+uint32(_consts[283]))=2147483647
q=da
c:return q
f:ak=be
goto g
k:A=z
bm=an
B:dc=288234774265332736
*_i64(a,uint32(A)+uint32(_consts[253]))=dc
*_i64(a,uint32(A)+uint32(_consts[254]))=dc
ao=bm+4
if bk&252!=ao{A=A+8
bm=ao
goto B
}
if bl==0{goto n
}
bn=ao
goto l
v:t=0
C:ax=0
j= *_i32(a,uint32(l0)+uint32(_consts[284]))
*_i32(a,uint32(D+t<<2)+uint32(_consts[285]))=j
dq=int32(*_u16(a,uint32(l0)+uint32(_consts[267])))
bJ=4
bK=int32(uint32(dq)>>(uint(bJ)%32))
bL=127
bM=int32(*_u8(a,uint32(bK^bL)+uint32(_consts[286])))
dr=int32(*_u16(a,uint32(l0)+uint32(_consts[287])))
bN=int32(uint32(dr)>>(uint(bJ)%32))
ds=int32(*_u8(a,uint32(bN^bL)+uint32(_consts[286])))
h=D+t*1088+1028
if j==ax{goto D
}
dt=int32(*_u8(a,uint32(bN)+uint32(_consts[286])))
l=dt+bM
bO=8
if uint32(bO)<=uint32(j){goto E
}
d=j
F:du=int32(*_u8(a,uint32(bK)+uint32(_consts[286])))
bP=4
E=ax
G:F=E|8
bQ=0
H:dv=int32(*_u16(a,uint32(D+t<<(uint(bP)%32)+bP+F&-2)))
ay=1
dw=int32(*_u8(a,uint32(int32(uint32(dv^(0-F&ay)&2032)>>4))+uint32(_consts[286])))
bR=bQ+dw
bS=int32(uint32(F)>>(uint(ay)%32))
if bS!=ay{F=bS
bQ=bR
goto H
}
*_i32(a,uint32(h+E<<2))=bR+du
bT=E+1
if bT!=d{E=bT
goto G
}
if uint32(j)<9{goto I
}
bU=16
if uint32(bU)<=uint32(j){goto J
}
b=j
K:n=D+t<<4+260
G=d
bV=0
L:dx=int32(*_u16(a,uint32(n+G&-2)))
az=1
dy=int32(*_u8(a,uint32(int32(uint32(dx^(0-G&az)&2032)>>4))+uint32(_consts[286])))
bW=bV+dy
bX=int32(uint32(G)>>(uint(az)%32))
if bX!=az{G=bX
bV=bW
goto L
}
*_i32(a,uint32(h+d<<2))=bW+l
aA=d+1
if aA==b{f=b
goto a
}
H=aA
bY=0
M:dz=int32(*_u16(a,uint32(n+H&-2)))
aB=1
dA=int32(*_u8(a,uint32(int32(uint32(dz^(0-H&aB)&2032)>>4))+uint32(_consts[286])))
bZ=bY+dA
b0=int32(uint32(H)>>(uint(aB)%32))
if b0!=aB{H=b0
bY=bZ
goto M
}
b1=2
*_i32(a,uint32(h+aA<<(uint(b1)%32)))=bZ+l
aC=d+b1
if aC==b{f=b
goto a
}
I=aC
b2=0
N:dB=int32(*_u16(a,uint32(n+I&-2)))
aD=1
dC=int32(*_u8(a,uint32(int32(uint32(dB^(0-I&aD)&2032)>>4))+uint32(_consts[286])))
b3=b2+dC
b4=int32(uint32(I)>>(uint(aD)%32))
if b4!=aD{I=b4
b2=b3
goto N
}
*_i32(a,uint32(h+aC<<2))=b3+l
aE=d+3
if aE==b{f=b
goto a
}
J=aE
b5=0
O:dD=int32(*_u16(a,uint32(n+J&-2)))
aF=1
dE=int32(*_u8(a,uint32(int32(uint32(dD^(0-J&aF)&2032)>>4))+uint32(_consts[286])))
b6=b5+dE
b7=int32(uint32(J)>>(uint(aF)%32))
if b7!=aF{J=b7
b5=b6
goto O
}
*_i32(a,uint32(h+aE<<2))=b6+l
aG=d+4
if aG==b{f=b
goto a
}
K=aG
b8=0
P:dF=int32(*_u16(a,uint32(n+K&-2)))
aH=1
dG=int32(*_u8(a,uint32(int32(uint32(dF^(0-K&aH)&2032)>>4))+uint32(_consts[286])))
b9=b8+dG
ca=int32(uint32(K)>>(uint(aH)%32))
if ca!=aH{K=ca
b8=b9
goto P
}
*_i32(a,uint32(h+aG<<2))=b9+l
aI=d+5
if aI==b{f=b
goto a
}
L=aI
cb=0
Q:dH=int32(*_u16(a,uint32(n+L&-2)))
aJ=1
dI=int32(*_u8(a,uint32(int32(uint32(dH^(0-L&aJ)&2032)>>4))+uint32(_consts[286])))
cc=cb+dI
cd=int32(uint32(L)>>(uint(aJ)%32))
if cd!=aJ{L=cd
cb=cc
goto Q
}
*_i32(a,uint32(h+aI<<2))=cc+l
aK=d+6
if aK==b{f=b
goto a
}
N=aK
ce=0
R:dJ=int32(*_u16(a,uint32(n+N&-2)))
aL=1
dK=int32(*_u8(a,uint32(int32(uint32(dJ^(0-N&aL)&2032)>>4))+uint32(_consts[286])))
cf=ce+dK
cg=int32(uint32(N)>>(uint(aL)%32))
if cg!=aL{N=cg
ce=cf
goto R
}
*_i32(a,uint32(h+aK<<2))=cf+l
aM=d+7
if aM==b{f=b
goto a
}
O=aM
ch=0
S:dL=int32(*_u16(a,uint32(n+O&-2)))
aN=1
dM=int32(*_u8(a,uint32(int32(uint32(dL^(0-O&aN)&2032)>>4))+uint32(_consts[286])))
ci=ch+dM
cj=int32(uint32(O)>>(uint(aN)%32))
if cj!=aN{O=cj
ch=ci
goto S
}
*_i32(a,uint32(h+aM<<2))=ci+l
f=b
a:if uint32(f)<uint32(j){goto T
}
U:co=t+1
if av!=co{t=co
goto C
}
dP=int32(*_u8(a,uint32(l0)+2704))
dQ= *_i32(a,uint32(l1)+20)
aP=int32(1)<<(uint(dQ)%32)
cp=dP
goto w
D:f=ax
goto a
E:d=bO
goto F
I:f=d
goto a
J:b=bU
goto K
T:P=f
V:Q=P+240
ck=0
W:dN=int32(*_u16(a,uint32(l0+29448+Q&-2)))
aO=1
dO=int32(*_u8(a,uint32(int32(uint32(dN^(0-Q&aO)&2032)>>4))+uint32(_consts[286])))
cl=ck+dO
cm=int32(uint32(Q)>>(uint(aO)%32))
if cm!=aO{Q=cm
ck=cl
goto W
}
*_i32(a,uint32(h+P<<2))=cl+(bM+ds)
cn=P+1
if cn!=j{P=cn
goto V
}
goto U
z:v=0
X:aR=0
k= *_i32(a,uint32(l0)+uint32(_consts[288]))
*_i32(a,uint32(R+v<<2)+uint32(_consts[285]))=k
dR=int32(*_u16(a,uint32(l0)+uint32(_consts[274])))
cu=4
cv=int32(uint32(dR)>>(uint(cu)%32))
cw=127
cx=int32(*_u8(a,uint32(cv^cw)+uint32(_consts[286])))
dS=int32(*_u16(a,uint32(l0)+uint32(_consts[289])))
cy=int32(uint32(dS)>>(uint(cu)%32))
dT=int32(*_u8(a,uint32(cy^cw)+uint32(_consts[286])))
i=R+v*1088+1028
if k==aR{goto Y
}
dU=int32(*_u8(a,uint32(cy)+uint32(_consts[286])))
o=dU+cx
cz=8
if uint32(cz)<=uint32(k){goto Z
}
e=k
aa:dV=int32(*_u8(a,uint32(cv)+uint32(_consts[286])))
cA=4
S=aR
ab:T=S|8
cB=0
ac:dW=int32(*_u16(a,uint32(R+v<<(uint(cA)%32)+cA+T&-2)))
aS=1
dX=int32(*_u8(a,uint32(int32(uint32(dW^(0-T&aS)&2032)>>4))+uint32(_consts[286])))
cC=cB+dX
cD=int32(uint32(T)>>(uint(aS)%32))
if cD!=aS{T=cD
cB=cC
goto ac
}
*_i32(a,uint32(i+S<<2))=cC+dV
cE=S+1
if cE!=e{S=cE
goto ab
}
if uint32(k)<9{goto ad
}
cF=16
if uint32(cF)<=uint32(k){goto ae
}
c=k
af:p=R+v<<4+260
U=e
cG=0
ag:dY=int32(*_u16(a,uint32(p+U&-2)))
aT=1
dZ=int32(*_u8(a,uint32(int32(uint32(dY^(0-U&aT)&2032)>>4))+uint32(_consts[286])))
cH=cG+dZ
cI=int32(uint32(U)>>(uint(aT)%32))
if cI!=aT{U=cI
cG=cH
goto ag
}
*_i32(a,uint32(i+e<<2))=cH+o
aU=e+1
if aU==c{g=c
goto b
}
V=aU
cJ=0
ah:d0=int32(*_u16(a,uint32(p+V&-2)))
aV=1
d1=int32(*_u8(a,uint32(int32(uint32(d0^(0-V&aV)&2032)>>4))+uint32(_consts[286])))
cK=cJ+d1
cL=int32(uint32(V)>>(uint(aV)%32))
if cL!=aV{V=cL
cJ=cK
goto ah
}
cM=2
*_i32(a,uint32(i+aU<<(uint(cM)%32)))=cK+o
aW=e+cM
if aW==c{g=c
goto b
}
W=aW
cN=0
ai:d2=int32(*_u16(a,uint32(p+W&-2)))
aX=1
d3=int32(*_u8(a,uint32(int32(uint32(d2^(0-W&aX)&2032)>>4))+uint32(_consts[286])))
cO=cN+d3
cP=int32(uint32(W)>>(uint(aX)%32))
if cP!=aX{W=cP
cN=cO
goto ai
}
*_i32(a,uint32(i+aW<<2))=cO+o
aY=e+3
if aY==c{g=c
goto b
}
X=aY
cQ=0
aj:d4=int32(*_u16(a,uint32(p+X&-2)))
aZ=1
d5=int32(*_u8(a,uint32(int32(uint32(d4^(0-X&aZ)&2032)>>4))+uint32(_consts[286])))
cR=cQ+d5
cS=int32(uint32(X)>>(uint(aZ)%32))
if cS!=aZ{X=cS
cQ=cR
goto aj
}
*_i32(a,uint32(i+aY<<2))=cR+o
a0=e+4
if a0==c{g=c
goto b
}
Y=a0
cT=0
ak:d6=int32(*_u16(a,uint32(p+Y&-2)))
a1=1
d7=int32(*_u8(a,uint32(int32(uint32(d6^(0-Y&a1)&2032)>>4))+uint32(_consts[286])))
cU=cT+d7
cV=int32(uint32(Y)>>(uint(a1)%32))
if cV!=a1{Y=cV
cT=cU
goto ak
}
*_i32(a,uint32(i+a0<<2))=cU+o
a2=e+5
if a2==c{g=c
goto b
}
Z=a2
cW=0
al:d8=int32(*_u16(a,uint32(p+Z&-2)))
a3=1
d9=int32(*_u8(a,uint32(int32(uint32(d8^(0-Z&a3)&2032)>>4))+uint32(_consts[286])))
cX=cW+d9
cY=int32(uint32(Z)>>(uint(a3)%32))
if cY!=a3{Z=cY
cW=cX
goto al
}
*_i32(a,uint32(i+a2<<2))=cX+o
a4=e+6
if a4==c{g=c
goto b
}
aa=a4
cZ=0
am:ea=int32(*_u16(a,uint32(p+aa&-2)))
a5=1
eb=int32(*_u8(a,uint32(int32(uint32(ea^(0-aa&a5)&2032)>>4))+uint32(_consts[286])))
c0=cZ+eb
c1=int32(uint32(aa)>>(uint(a5)%32))
if c1!=a5{aa=c1
cZ=c0
goto am
}
*_i32(a,uint32(i+a4<<2))=c0+o
a6=e+7
if a6==c{g=c
goto b
}
ab=a6
c2=0
an:ec=int32(*_u16(a,uint32(p+ab&-2)))
a7=1
ed=int32(*_u8(a,uint32(int32(uint32(ec^(0-ab&a7)&2032)>>4))+uint32(_consts[286])))
c3=c2+ed
c4=int32(uint32(ab)>>(uint(a7)%32))
if c4!=a7{ab=c4
c2=c3
goto an
}
*_i32(a,uint32(i+a6<<2))=c3+o
g=c
b:if uint32(g)<uint32(k){goto ao
}
e:c9=v+1
if aP!=c9{v=c9
goto X
}
goto A
Y:g=aR
goto b
Z:e=cz
goto aa
ad:g=e
goto b
ae:c=cF
goto af
ao:ac=g
ap:ad=ac+240
c5=0
aq:ee=int32(*_u16(a,uint32(l0+47952+ad&-2)))
a8=1
ef=int32(*_u8(a,uint32(int32(uint32(ee^(0-ad&a8)&2032)>>4))+uint32(_consts[286])))
c6=c5+ef
c7=int32(uint32(ad)>>(uint(a8)%32))
if c7!=a8{ad=c7
c5=c6
goto aq
}
*_i32(a,uint32(i+ac<<2))=c6+(cx+dT)
c8=ac+1
if c8!=k{ac=c8
goto ap
}
goto e
goto e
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
