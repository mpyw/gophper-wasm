//go:build !arm64 && !amd64

package p121
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p120"
"math"
"unsafe"
)
func Fn671(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,a,c,n,o,p,q,r,s,t,g,u,h,v,i,j int32
var w,k,x,e,y,z,d,l,A int32
f=0
a=l0
a:c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
switch c-112{case 0:goto e
case 1,2,3,4,5,6:goto f
case 7:goto g
default:}
if c==0{g=f
goto c
}
f:if uint32((c-125)&255)<=1{goto h
}
switch c-85{case 0,1,2,3,4,5,9,10,11:goto i
case 6,7,8,12:goto j
default:case 52,53,57,58:goto k
case 69,71,73,75,77:goto l
}
z=int32(*(*uint8)(unsafe.Add(b,uint32(c)+uint32(_consts[0]))))
d=a+z
if l1==0{a=d
goto a
}
if 55<uint32((c-29)&255){a=d
goto a
}
l=int32(*(*uint8)(unsafe.Add(b,uint32(d-1))))
if uint32(l)<192{a=d
goto a
}
A=int32(*(*uint8)(unsafe.Add(b,uint32(l&63)+uint32(_consts[1]))))
a=d+A
goto a
b:y=int32(*(*uint8)(unsafe.Add(b,uint32(c)+uint32(_consts[0]))))
a=y+(a+e)
goto a
l:x=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
e=x
goto b
j:j=2
w=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
if uint32((w-15)&255)<uint32(j){goto m
}
k=0
n:e=k
goto b
i:h=2
v=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if uint32((v-15)&255)<uint32(h){goto o
}
i=0
p:e=i
goto b
q:u=int32(*(*uint8)(unsafe.Add(b,uint32(c)+uint32(_consts[0]))))
a=a+u
goto a
c:return g
g:p=int32(*(*uint8)(unsafe.Add(b,uint32(a)+6)))
q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+5)))
a=p+(a+q<<8)
goto a
e:n=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
o=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
a=n+(a+o<<8)
goto a
d:g=a
goto c
h:if l2<f{goto d
}
r=int32(*(*uint8)(unsafe.Add(b,uint32(c)+uint32(_consts[0]))))
a=a+r
goto a
k:s=int32(*(*uint8)(unsafe.Add(b,uint32(a)+4)))
t=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
if s|t<<8!=l2{goto q
}
goto d
o:i=h
goto p
m:k=j
goto n
}
func Fn2893(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,ap,b,k,w,x,n,l,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,K,aC,aD,aE,L,N,O,c,y,z,o,P int32
var d,aF,aG,aH,aI,aJ,aK,t,aL,Q,aM,R,aN,S,aO,T int32
var U,aP,aQ,aR,V,W,X,e,A,B,p,f,aS,aT,aU,aV int32
var Y,aW,aX,aY,Z,aZ,C,a0,a1,a2,a3,a4,aa,a5,a6,ab int32
var ac,g,D,E,q,h,a7,a8,a9,ba,bb,bc,s,bd,ad,be int32
var F,bf,u,bg,ae,af,bh,v,ag,bi,ah,ai,aj,i,G,H int32
var r,j,bj,bk,bl,bm,bn,bo,ak,bp,bq,br,al,bs,am,bt int32
var an,bu,bv,bw,I,ao,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM int32
var bN,bO,bP,bQ int64
J=0
ap=m.G0
b=ap-160
m.G0=b
base.MemoryCopy(m,b,l1,int32(128))
bN= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+152)=bN
bO= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+144)=bO
bP= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+136)=bP
bQ= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+128)=bQ
k=J
w=J
x=b
for{n=b+128
l=2
aq= *_i32(a,uint32(x))
ar=int32(*_i16(a,uint32(k)+uint32(_consts[2])))
as= *_i32(a,uint32(n+ar<<(uint(l)%32)))
at=int32(*_i16(a,uint32(k)+uint32(_consts[3])))
au= *_i32(a,uint32(n+at<<(uint(l)%32)))
av=int32(*_i16(a,uint32(k)+uint32(_consts[4])))
aw= *_i32(a,uint32(n+av<<(uint(l)%32)))
ax=int32(*_i16(a,uint32(k)+uint32(_consts[5])))
ay= *_i32(a,uint32(n+ax<<(uint(l)%32)))
az=int32(*_i16(a,uint32(k)+uint32(_consts[6])))
aA= *_i32(a,uint32(n+az<<(uint(l)%32)))
aB=int32(*_i16(a,uint32(k)+uint32(_consts[7])))
K= *_i32(a,uint32(n+aB<<(uint(l)%32)))
aC=int32(*_i16(a,uint32(k)+uint32(_consts[8])))
aD= *_i32(a,uint32(n+aC<<(uint(l)%32)))
aE=int32(*_i16(a,uint32(k)+uint32(_consts[9])))
L= *_i32(a,uint32(n+aE<<(uint(l)%32)))
*_i32(a,uint32(n+(w^-1)&7<<(uint(l)%32)))=aq+base.I32_rotl(as,int32(21))+base.I32_rotl(au&aw^(ay&aA^K&aD)^L&K^L,int32(25))
N=k+l
if N!=64{k=N
w=w+1
x=x+4
continue
}
break
break
}
O=0
c=O
y=21274736
z=O
for{o=b+128
P= -1
d=2
aF= *_i32(a,uint32(y))
aG=int32(*_i16(a,uint32(c)+uint32(_consts[10])))
aH= *_i32(a,uint32(b+aG<<(uint(d)%32)))
aI=int32(*_i16(a,uint32(c)+uint32(_consts[2])))
aJ= *_i32(a,uint32(o+aI<<(uint(d)%32)))
aK=int32(*_i16(a,uint32(c)+uint32(_consts[3])))
t= *_i32(a,uint32(o+aK<<(uint(d)%32)))
aL=int32(*_i16(a,uint32(c)+uint32(_consts[5])))
Q= *_i32(a,uint32(o+aL<<(uint(d)%32)))
aM=int32(*_i16(a,uint32(c)+uint32(_consts[4])))
R= *_i32(a,uint32(o+aM<<(uint(d)%32)))
aN=int32(*_i16(a,uint32(c)+uint32(_consts[8])))
S= *_i32(a,uint32(o+aN<<(uint(d)%32)))
aO=int32(*_i16(a,uint32(c)+uint32(_consts[7])))
T= *_i32(a,uint32(o+aO<<(uint(d)%32)))
U=T&S
aP=int32(*_i16(a,uint32(c)+uint32(_consts[9])))
aQ= *_i32(a,uint32(o+aP<<(uint(d)%32)))
aR=int32(*_i16(a,uint32(c)+uint32(_consts[6])))
V= *_i32(a,uint32(o+aR<<(uint(d)%32)))
*_i32(a,uint32(o+(z^P)&7<<(uint(d)%32)))=aF+(aH+base.I32_rotl(aJ,int32(21)))+base.I32_rotl(t&(Q&(R^P))^S&Q^U&t^T&R^aQ&t^V&t^U^V,int32(25))
W=c+d
if W!=64{c=W
y=y+4
z=z+1
continue
}
break
break
}
X=0
e=X
A=X
B=21274928
for{p=b+128
f=2
aS= *_i32(a,uint32(B))
aT=int32(*_i16(a,uint32(e)+uint32(_consts[11])))
aU= *_i32(a,uint32(b+aT<<(uint(f)%32)))
aV=int32(*_i16(a,uint32(e)+uint32(_consts[8])))
Y= *_i32(a,uint32(p+aV<<(uint(f)%32)))
aW=int32(*_i16(a,uint32(e)+uint32(_consts[4])))
aX= *_i32(a,uint32(p+aW<<(uint(f)%32)))
aY=int32(*_i16(a,uint32(e)+uint32(_consts[3])))
Z= *_i32(a,uint32(p+aY<<(uint(f)%32)))
aZ=int32(*_i16(a,uint32(e)+uint32(_consts[5])))
C= *_i32(a,uint32(p+aZ<<(uint(f)%32)))
a0=int32(*_i16(a,uint32(e)+uint32(_consts[9])))
a1= *_i32(a,uint32(p+a0<<(uint(f)%32)))
a2=int32(*_i16(a,uint32(e)+uint32(_consts[7])))
a3= *_i32(a,uint32(p+a2<<(uint(f)%32)))
a4=int32(*_i16(a,uint32(e)+uint32(_consts[6])))
aa= *_i32(a,uint32(p+a4<<(uint(f)%32)))
a5=int32(*_i16(a,uint32(e)+uint32(_consts[2])))
a6= *_i32(a,uint32(p+a5<<(uint(f)%32)))
*_i32(a,uint32(p+(A^-1)&7<<(uint(f)%32)))=aS+(aU+(base.I32_rotl(Y&aX^Z&Y&C^a1&Z^a3&C^aa&C^aa,int32(25))+base.I32_rotl(a6,int32(21))))
ab=e+f
if ab!=64{e=ab
A=A+1
B=B+4
continue
}
break
break
}
ac=0
g=ac
D=21275120
E=ac
for{q=b+128
h=2
a7= *_i32(a,uint32(D))
a8=int32(*_i16(a,uint32(g)+uint32(_consts[12])))
a9= *_i32(a,uint32(b+a8<<(uint(h)%32)))
ba=int32(*_i16(a,uint32(g)+uint32(_consts[2])))
bb= *_i32(a,uint32(q+ba<<(uint(h)%32)))
bc=int32(*_i16(a,uint32(g)+uint32(_consts[3])))
s= *_i32(a,uint32(q+bc<<(uint(h)%32)))
bd=int32(*_i16(a,uint32(g)+uint32(_consts[5])))
ad= *_i32(a,uint32(q+bd<<(uint(h)%32)))
be=int32(*_i16(a,uint32(g)+uint32(_consts[4])))
F= *_i32(a,uint32(q+be<<(uint(h)%32)))
bf=int32(*_i16(a,uint32(g)+uint32(_consts[7])))
u= *_i32(a,uint32(q+bf<<(uint(h)%32)))
bg=int32(*_i16(a,uint32(g)+uint32(_consts[6])))
ae= *_i32(a,uint32(q+bg<<(uint(h)%32)))
af=ae&s
bh=int32(*_i16(a,uint32(g)+uint32(_consts[8])))
v= *_i32(a,uint32(q+bh<<(uint(h)%32)))
ag=u&s
bi=int32(*_i16(a,uint32(g)+uint32(_consts[9])))
ah= *_i32(a,uint32(q+bi<<(uint(h)%32)))
*_i32(a,uint32(q+(E^-1)&7<<(uint(h)%32)))=a7+(a9+base.I32_rotl(bb,int32(21)))+base.I32_rotl(s&ad^F&ad&u^af&F^u&ae^v&ag^v&F^u&v^s&v^ah&s^af^ag^ah,int32(25))
ai=g+h
if ai!=64{g=ai
D=D+4
E=E+1
continue
}
break
break
}
aj=0
i=aj
G=aj
H=21275312
for{r=b+128
j=2
bj= *_i32(a,uint32(H))
bk=int32(*_i16(a,uint32(i)+uint32(_consts[13])))
bl= *_i32(a,uint32(b+bk<<(uint(j)%32)))
bm=int32(*_i16(a,uint32(i)+uint32(_consts[2])))
bn= *_i32(a,uint32(r+bm<<(uint(j)%32)))
bo=int32(*_i16(a,uint32(i)+uint32(_consts[9])))
ak= *_i32(a,uint32(r+bo<<(uint(j)%32)))
bp=int32(*_i16(a,uint32(i)+uint32(_consts[7])))
bq= *_i32(a,uint32(r+bp<<(uint(j)%32)))
br=int32(*_i16(a,uint32(i)+uint32(_consts[6])))
al= *_i32(a,uint32(r+br<<(uint(j)%32)))
bs=int32(*_i16(a,uint32(i)+uint32(_consts[5])))
am= *_i32(a,uint32(r+bs<<(uint(j)%32)))
bt=int32(*_i16(a,uint32(i)+uint32(_consts[3])))
an= *_i32(a,uint32(r+bt<<(uint(j)%32)))
bu=int32(*_i16(a,uint32(i)+uint32(_consts[4])))
bv= *_i32(a,uint32(r+bu<<(uint(j)%32)))
bw=int32(*_i16(a,uint32(i)+uint32(_consts[8])))
I= *_i32(a,uint32(r+bw<<(uint(j)%32)))
*_i32(a,uint32(r+(G^-1)&7<<(uint(j)%32)))=bj+(bl+base.I32_rotl(bn,int32(21)))+base.I32_rotl(ak&bq^(al&am^an&bv)^I&al^an&am&ak&I^I,int32(25))
ao=i+j
if ao!=64{i=ao
G=G+1
H=H+4
continue
}
break
break
}
bx= *_i32(a,uint32(l0))
by= *_i32(a,uint32(b)+128)
*_i32(a,uint32(l0))=bx+by
bz= *_i32(a,uint32(l0)+4)
bA= *_i32(a,uint32(b)+132)
*_i32(a,uint32(l0)+4)=bz+bA
bB= *_i32(a,uint32(l0)+8)
bC= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+8)=bB+bC
bD= *_i32(a,uint32(l0)+12)
bE= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+12)=bD+bE
bF= *_i32(a,uint32(l0)+16)
bG= *_i32(a,uint32(b)+144)
*_i32(a,uint32(l0)+16)=bF+bG
bH= *_i32(a,uint32(l0)+20)
bI= *_i32(a,uint32(b)+148)
*_i32(a,uint32(l0)+20)=bH+bI
bJ= *_i32(a,uint32(l0)+24)
bK= *_i32(a,uint32(b)+152)
*_i32(a,uint32(l0)+24)=bJ+bK
bL= *_i32(a,uint32(l0)+28)
bM= *_i32(a,uint32(b)+156)
*_i32(a,uint32(l0)+28)=bL+bM
base.MemoryFill(m,b,int32(0),int32(128))
m.G0=b+160
return
}
func Fn4197(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aQ,aR,aS,b,l,T,U,z,A,B,V,q,aT,W,aU,X int32
var r,aV,Y,Z,aa,aW,ab,ac,aX,ad,C,D,E,ae,s,aY int32
var af,aZ,ag,t,a0,ah,ai,aj,a1,ak,al,a2,g,am,an,ao int32
var ap,a3,a4,a5,F,a6,a7,a8,aq,a9,ba,G,bb,bc,ar,u int32
var H,I,as,v,bd,at,be,w,au,bf,av,aw,ax,bg,h,ay int32
var bh,az,aA,aB,bi,bj,bk,J,bl,bm,bn,aC,bo,bp,K,bq int32
var br,e,n,bs,bt,bu,bv,bw,bx,aD,by,bz,bA,aE,bB,bC int32
var d,bD,bE,bF,bG,aF,L,N,O,aG,x,bH,aH,bI,aI,P int32
var aJ,aK,aL,aM,Q,o,R,aN,y,bJ,aO,bK,aP,S,f,bL int32
var p,bM,bN,bO,c,bP int32
var i,j,k int64
aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto g
}
aS=m.G0
m.G0=aS-32
*_i32(a,uint32(l0)+76)=l1
if l1!=l2{goto h
}
aK=l1
aL=l1
i:aM= *_i32(a,uint32(l0)+72)
Q= *_i32(a,uint32(l0)+68)
o=aK-l1
if uint32(aM)<uint32(Q+o){goto j
}
aP=l1
S=Q
k:if o!=0{goto l
}
m: *_i32(a,uint32(l0)+68)=o+S
c=aL
a:bP=m.G0
m.G0=bP+32
return c
g:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
d:k=0
*_i64(a,uint32(f)+40)=k
*_i64(a,uint32(f)+32)=k
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
bL= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bL
p= *_i32(a,uint32(l0)+32)
bM= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(p)+40)=bM
*_i32(a,uint32(p)+4)=l-4096
bN= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(p))=bN
bO= *_i32(a,uint32(p)+44)
*_i32(a,uint32(p)+44)=bO|1
c=l-4095
goto a
r: *_i32(a,uint32(l0)+124)=1
c=l2
goto a
h:b=4096
s:l=l1+b
T=int32(*_u8(a,uint32(l-4096)))
switch T-9{case 0,1,3,4,23:goto t
default:case 38:goto u
case 53:goto v
}
bG= *_i32(a,uint32(T<<2)+uint32(_consts[14]))
if bG!=255{goto w
}
aF= *_i32(a,uint32(l0)+72)
L=b-4096
N= *_i32(a,uint32(l0)+68)
if uint32(aF)<uint32(L+N){goto x
}
aI=l1
P=N
y:if L!=0{goto z
}
A: *_i32(a,uint32(l0)+68)=b+P-4096
c: *_i32(a,uint32(l0))=3119
c=l-4096
goto a
B:aK=l2
aL=l2
goto i
w:aJ=b+1
if l1+aJ-4096!=l2{b=aJ
goto s
}
goto B
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
v:ar= *_i32(a,uint32(l0)+72)
u=b-4096
H= *_i32(a,uint32(l0)+68)
if uint32(u+H)<=uint32(ar){goto D
}
I= *_i32(a,uint32(l0)+64)
as=ar-I
v=Fn4328(m,I,as+b)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto o
}
at=v+(H-I)
*_i32(a,uint32(l0)+68)=at
*_i32(a,uint32(l0)+72)=v+as+b
be= *_i32(a,uint32(l0)+76)
w=at
au=be
E:if u!=0{goto F
}
G: *_i32(a,uint32(l0)+68)=b+w-4096
bf= *_i32(a,uint32(l0)+16)
av= *_i32(a,uint32(l0)+64)
aw= *_i32(a,uint32(l0)+100)
ax=Fn4333(m,bf,av+aw+2,w-aw-av+b-4098)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if ax==0{goto H
}
h= *_i32(a,uint32(l0)+32)
ay= *_i32(a,uint32(ax)+28)
*_i32(a,uint32(h)+40)=ay
bh= *_i32(a,uint32(l0)+60)
if ay!=bh{goto c
}
*_i32(a,uint32(h)+40)=2
*_i32(a,uint32(l0))=3087
az= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(h)+16)=az
aA= *_i32(a,uint32(l0)+100)
aB=az+aA
*_i32(a,uint32(l0)+68)=aB
*_i32(a,uint32(h)+20)=aB
if aA==0{e=h
goto e
}
bi=int32(*_u8(a,uint32(l0)+120))
if bi&16==0{goto I
}
J=h
J:bl=int32(*_u8(a,uint32(J)+44))
if bl&1!=0{goto K
}
aC=J
L:bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(l0)+8)
K=m.T0[bp].(func(*base.Module,int32,int32,int32)int32)(m,l0,aC,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
*_i32(a,uint32(l0)+32)=K
if K!=0{e=K
goto e
}
br= *_i32(a,uint32(l0)+124)
if br!=0{goto M
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
f: *_i32(a,uint32(g)+40)=2
*_i32(a,uint32(l0))=am
an= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(g)+16)=an
ao= *_i32(a,uint32(l0)+100)
ap=an+ao
*_i32(a,uint32(l0)+68)=ap
*_i32(a,uint32(g)+20)=ap
if ao==0{f=g
goto d
}
a3=int32(*_u8(a,uint32(l0)+120))
if a3&16==0{goto N
}
F=g
O:a6=int32(*_u8(a,uint32(F)+44))
if a6&1!=0{goto P
}
aq=F
Q:a9= *_i32(a,uint32(l0)+12)
ba= *_i32(a,uint32(l0)+8)
G=m.T0[ba].(func(*base.Module,int32,int32,int32)int32)(m,l0,aq,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
*_i32(a,uint32(l0)+32)=G
if G!=0{f=G
goto d
}
bc= *_i32(a,uint32(l0)+124)
if bc==0{goto r
}
c=l2
goto a
u:ad= *_i32(a,uint32(l0)+72)
C=b-4096
D= *_i32(a,uint32(l0)+68)
if uint32(ad)<uint32(C+D){goto R
}
ag=l1
t=D
S:if C!=0{goto T
}
U: *_i32(a,uint32(l0)+68)=b+t-4096
a0= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(l0)+64)
ai= *_i32(a,uint32(l0)+100)
aj=Fn4333(m,a0,ah+ai+2,t-ai-ah+b-4098)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if aj==0{goto V
}
ak= *_i32(a,uint32(l0)+32)
al= *_i32(a,uint32(aj)+28)
*_i32(a,uint32(ak)+40)=al
a2= *_i32(a,uint32(l0)+60)
if al!=a2{goto c
}
g=ak
am=3124
goto f
t:U= *_i32(a,uint32(l0)+72)
z=b-4096
A= *_i32(a,uint32(l0)+68)
if uint32(U)<uint32(z+A){goto W
}
X=l1
r=A
X:if z!=0{goto Y
}
Z: *_i32(a,uint32(l0)+68)=b+r-4096
aV= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(l0)+64)
Z= *_i32(a,uint32(l0)+100)
aa=Fn4333(m,aV,Y+Z+2,r-Z-Y+b-4098)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aa==0{goto aa
}
ab= *_i32(a,uint32(l0)+32)
ac= *_i32(a,uint32(aa)+28)
*_i32(a,uint32(ab)+40)=ac
aX= *_i32(a,uint32(l0)+60)
if ac!=aX{goto c
}
g=ab
am=3123
goto f
W:B= *_i32(a,uint32(l0)+64)
V=U-B
q=Fn4328(m,B,V+b)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto q
}
W=q+(A-B)
*_i32(a,uint32(l0)+68)=W
*_i32(a,uint32(l0)+72)=q+V+b
aU= *_i32(a,uint32(l0)+76)
X=aU
r=W
goto X
b:return 0
Y:base.MemoryCopy(m,r,X,z)
goto Z
aa: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
R:E= *_i32(a,uint32(l0)+64)
ae=ad-E
s=Fn4328(m,E,ae+b)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto p
}
af=s+(D-E)
*_i32(a,uint32(l0)+68)=af
*_i32(a,uint32(l0)+72)=s+ae+b
aZ= *_i32(a,uint32(l0)+76)
ag=aZ
t=af
goto S
T:base.MemoryCopy(m,t,ag,C)
goto U
V: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
N:Fn4163(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(l0)+32)
F=a5
goto O
P:Fn4164(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8= *_i32(a,uint32(l0)+32)
aq=a8
goto Q
D:w=H
au=l1
goto E
F:base.MemoryCopy(m,w,au,u)
goto G
H: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
e:i=0
*_i64(a,uint32(e)+40)=i
*_i64(a,uint32(e)+32)=i
*_i64(a,uint32(e)+24)=i
*_i64(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(n)+4)=l1+u
bs= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(n))=bs
bt= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(n)+40)=bt
bu= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=bu|1
bv= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bv
bw=int32(*_u8(a,uint32(l0)+120))
if bw&16==0{goto ab
}
ac:Fn4164(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
bA= *_i32(a,uint32(l0)+32)
aE=bA
ad:bB= *_i32(a,uint32(l0)+12)
bC= *_i32(a,uint32(l0)+8)
d=m.T0[bC].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto ae
}
j=0
*_i64(a,uint32(d)+40)=j
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
bF= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bF
c=l-4095
goto a
I:Fn4163(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(l0)+32)
J=bk
goto J
K:Fn4164(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
bn= *_i32(a,uint32(l0)+32)
aC=bn
goto L
M:c=l2
goto a
ab:Fn4163(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
aD= *_i32(a,uint32(l0)+32)
by=int32(*_u8(a,uint32(aD)+44))
if by&1==0{aE=aD
goto ad
}
goto ac
ae:bE= *_i32(a,uint32(l0)+124)
if bE==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto a
}
c=l2
goto a
x:O= *_i32(a,uint32(l0)+64)
aG=aF-O
x=Fn4328(m,O,aG+b)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto C
}
aH=x+(N-O)
*_i32(a,uint32(l0)+68)=aH
*_i32(a,uint32(l0)+72)=x+aG+b
bI= *_i32(a,uint32(l0)+76)
aI=bI
P=aH
goto y
z:base.MemoryCopy(m,P,aI,L)
goto A
j:R= *_i32(a,uint32(l0)+64)
aN=o+aM-R+4096
y=Fn4328(m,R,aN)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto n
}
*_i32(a,uint32(l0)+72)=y+aN
aO=y+(Q-R)
*_i32(a,uint32(l0)+68)=aO
bK= *_i32(a,uint32(l0)+76)
aP=bK
S=aO
goto k
l:base.MemoryCopy(m,S,aP,o)
goto m
}
func Fn4202(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aQ,aR,aS,b,l,T,U,z,A,B,V,p,aT,W,aU,X int32
var q,aV,Y,Z,aa,aW,ab,ac,aX,ad,C,D,E,ae,r,aY int32
var af,aZ,ag,s,a0,ah,ai,aj,a1,ak,al,a2,g,am,an,ao int32
var ap,a3,a4,a5,F,a6,a7,a8,aq,a9,ba,G,bb,bc,ar,t int32
var H,I,as,u,bd,at,be,v,au,bf,av,aw,ax,bg,h,ay int32
var bh,az,aA,aB,bi,bj,bk,J,bl,bm,bn,aC,bo,bp,K,bq int32
var br,e,n,bs,bt,bu,bv,bw,bx,aD,by,bz,bA,aE,bB,bC int32
var d,bD,bE,bF,bG,aF,L,N,O,aG,w,bH,aH,bI,aI,P int32
var aJ,aK,aL,aM,Q,o,R,aN,x,bJ,aO,bK,aP,S,f,bL int32
var y,bM,bN,c,bO int32
var i,j,k int64
aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto g
}
aS=m.G0
m.G0=aS-32
*_i32(a,uint32(l0)+76)=l1
if l1!=l2{goto h
}
aK=l1
aL=l1
i:aM= *_i32(a,uint32(l0)+72)
Q= *_i32(a,uint32(l0)+68)
o=aK-l1
if uint32(aM)<uint32(Q+o){goto j
}
aP=l1
S=Q
k:if o!=0{goto l
}
m: *_i32(a,uint32(l0)+68)=o+S
c=aL
a:bO=m.G0
m.G0=bO+32
return c
g:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
d:k=0
*_i64(a,uint32(f)+40)=k
*_i64(a,uint32(f)+32)=k
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
bL= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bL
y= *_i32(a,uint32(l0)+32)
bM= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(y)+40)=bM
*_i32(a,uint32(y)+4)=l-4096
bN= *_i32(a,uint32(y)+44)
*_i32(a,uint32(y)+44)=bN|1
c=l-4095
goto a
r: *_i32(a,uint32(l0)+124)=1
c=l2
goto a
h:b=4096
s:l=l1+b
T=int32(*_u8(a,uint32(l-4096)))
switch T-9{case 0,1,3,4,23:goto t
default:case 38:goto u
case 53:goto v
}
bG= *_i32(a,uint32(T<<2)+uint32(_consts[14]))
if bG!=255{goto w
}
aF= *_i32(a,uint32(l0)+72)
L=b-4096
N= *_i32(a,uint32(l0)+68)
if uint32(aF)<uint32(L+N){goto x
}
aI=l1
P=N
y:if L!=0{goto z
}
A: *_i32(a,uint32(l0)+68)=b+P-4096
c: *_i32(a,uint32(l0))=3125
c=l-4096
goto a
B:aK=l2
aL=l2
goto i
w:aJ=b+1
if l1+aJ-4096!=l2{b=aJ
goto s
}
goto B
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
v:ar= *_i32(a,uint32(l0)+72)
t=b-4096
H= *_i32(a,uint32(l0)+68)
if uint32(t+H)<=uint32(ar){goto D
}
I= *_i32(a,uint32(l0)+64)
as=ar-I
u=Fn4328(m,I,as+b)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto o
}
at=u+(H-I)
*_i32(a,uint32(l0)+68)=at
*_i32(a,uint32(l0)+72)=u+as+b
be= *_i32(a,uint32(l0)+76)
v=at
au=be
E:if t!=0{goto F
}
G: *_i32(a,uint32(l0)+68)=b+v-4096
bf= *_i32(a,uint32(l0)+16)
av= *_i32(a,uint32(l0)+64)
aw= *_i32(a,uint32(l0)+100)
ax=Fn4333(m,bf,av+aw+2,v-aw-av+b-4098)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if ax==0{goto H
}
h= *_i32(a,uint32(l0)+32)
ay= *_i32(a,uint32(ax)+28)
*_i32(a,uint32(h)+40)=ay
bh= *_i32(a,uint32(l0)+60)
if ay!=bh{goto c
}
*_i32(a,uint32(h)+40)=2
*_i32(a,uint32(l0))=3087
az= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(h)+16)=az
aA= *_i32(a,uint32(l0)+100)
aB=az+aA
*_i32(a,uint32(l0)+68)=aB
*_i32(a,uint32(h)+20)=aB
if aA==0{e=h
goto e
}
bi=int32(*_u8(a,uint32(l0)+120))
if bi&16==0{goto I
}
J=h
J:bl=int32(*_u8(a,uint32(J)+44))
if bl&1!=0{goto K
}
aC=J
L:bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(l0)+8)
K=m.T0[bp].(func(*base.Module,int32,int32,int32)int32)(m,l0,aC,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
*_i32(a,uint32(l0)+32)=K
if K!=0{e=K
goto e
}
br= *_i32(a,uint32(l0)+124)
if br!=0{goto M
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
f: *_i32(a,uint32(g)+40)=2
*_i32(a,uint32(l0))=am
an= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(g)+16)=an
ao= *_i32(a,uint32(l0)+100)
ap=an+ao
*_i32(a,uint32(l0)+68)=ap
*_i32(a,uint32(g)+20)=ap
if ao==0{f=g
goto d
}
a3=int32(*_u8(a,uint32(l0)+120))
if a3&16==0{goto N
}
F=g
O:a6=int32(*_u8(a,uint32(F)+44))
if a6&1!=0{goto P
}
aq=F
Q:a9= *_i32(a,uint32(l0)+12)
ba= *_i32(a,uint32(l0)+8)
G=m.T0[ba].(func(*base.Module,int32,int32,int32)int32)(m,l0,aq,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
*_i32(a,uint32(l0)+32)=G
if G!=0{f=G
goto d
}
bc= *_i32(a,uint32(l0)+124)
if bc==0{goto r
}
c=l2
goto a
u:ad= *_i32(a,uint32(l0)+72)
C=b-4096
D= *_i32(a,uint32(l0)+68)
if uint32(ad)<uint32(C+D){goto R
}
ag=l1
s=D
S:if C!=0{goto T
}
U: *_i32(a,uint32(l0)+68)=b+s-4096
a0= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(l0)+64)
ai= *_i32(a,uint32(l0)+100)
aj=Fn4333(m,a0,ah+ai+2,s-ai-ah+b-4098)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if aj==0{goto V
}
ak= *_i32(a,uint32(l0)+32)
al= *_i32(a,uint32(aj)+28)
*_i32(a,uint32(ak)+40)=al
a2= *_i32(a,uint32(l0)+60)
if al!=a2{goto c
}
g=ak
am=3124
goto f
t:U= *_i32(a,uint32(l0)+72)
z=b-4096
A= *_i32(a,uint32(l0)+68)
if uint32(U)<uint32(z+A){goto W
}
X=l1
q=A
X:if z!=0{goto Y
}
Z: *_i32(a,uint32(l0)+68)=b+q-4096
aV= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(l0)+64)
Z= *_i32(a,uint32(l0)+100)
aa=Fn4333(m,aV,Y+Z+2,q-Z-Y+b-4098)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aa==0{goto aa
}
ab= *_i32(a,uint32(l0)+32)
ac= *_i32(a,uint32(aa)+28)
*_i32(a,uint32(ab)+40)=ac
aX= *_i32(a,uint32(l0)+60)
if ac!=aX{goto c
}
g=ab
am=3123
goto f
W:B= *_i32(a,uint32(l0)+64)
V=U-B
p=Fn4328(m,B,V+b)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+64)=p
if p==0{goto q
}
W=p+(A-B)
*_i32(a,uint32(l0)+68)=W
*_i32(a,uint32(l0)+72)=p+V+b
aU= *_i32(a,uint32(l0)+76)
X=aU
q=W
goto X
b:return 0
Y:base.MemoryCopy(m,q,X,z)
goto Z
aa: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
R:E= *_i32(a,uint32(l0)+64)
ae=ad-E
r=Fn4328(m,E,ae+b)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i32(a,uint32(l0)+64)=r
if r==0{goto p
}
af=r+(D-E)
*_i32(a,uint32(l0)+68)=af
*_i32(a,uint32(l0)+72)=r+ae+b
aZ= *_i32(a,uint32(l0)+76)
ag=aZ
s=af
goto S
T:base.MemoryCopy(m,s,ag,C)
goto U
V: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
N:Fn4163(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(l0)+32)
F=a5
goto O
P:Fn4164(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8= *_i32(a,uint32(l0)+32)
aq=a8
goto Q
D:v=H
au=l1
goto E
F:base.MemoryCopy(m,v,au,t)
goto G
H: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
e:i=0
*_i64(a,uint32(e)+40)=i
*_i64(a,uint32(e)+32)=i
*_i64(a,uint32(e)+24)=i
*_i64(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(n)+4)=l1+t
bs= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(n))=bs
bt= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(n)+40)=bt
bu= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=bu|1
bv= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bv
bw=int32(*_u8(a,uint32(l0)+120))
if bw&16==0{goto ab
}
ac:Fn4164(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
bA= *_i32(a,uint32(l0)+32)
aE=bA
ad:bB= *_i32(a,uint32(l0)+12)
bC= *_i32(a,uint32(l0)+8)
d=m.T0[bC].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto ae
}
j=0
*_i64(a,uint32(d)+40)=j
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
bF= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bF
c=l-4095
goto a
I:Fn4163(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(l0)+32)
J=bk
goto J
K:Fn4164(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
bn= *_i32(a,uint32(l0)+32)
aC=bn
goto L
M:c=l2
goto a
ab:Fn4163(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
aD= *_i32(a,uint32(l0)+32)
by=int32(*_u8(a,uint32(aD)+44))
if by&1==0{aE=aD
goto ad
}
goto ac
ae:bE= *_i32(a,uint32(l0)+124)
if bE==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto a
}
c=l2
goto a
x:O= *_i32(a,uint32(l0)+64)
aG=aF-O
w=Fn4328(m,O,aG+b)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
*_i32(a,uint32(l0)+64)=w
if w==0{goto C
}
aH=w+(N-O)
*_i32(a,uint32(l0)+68)=aH
*_i32(a,uint32(l0)+72)=w+aG+b
bI= *_i32(a,uint32(l0)+76)
aI=bI
P=aH
goto y
z:base.MemoryCopy(m,P,aI,L)
goto A
j:R= *_i32(a,uint32(l0)+64)
aN=o+aM-R+4096
x=Fn4328(m,R,aN)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto n
}
*_i32(a,uint32(l0)+72)=x+aN
aO=x+(Q-R)
*_i32(a,uint32(l0)+68)=aO
bK= *_i32(a,uint32(l0)+76)
aP=bK
S=aO
goto k
l:base.MemoryCopy(m,S,aP,o)
goto m
}
func Fn4208(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aQ,aR,aS,b,l,T,U,z,A,B,V,q,aT,W,aU,X int32
var r,aV,Y,Z,aa,aW,ab,ac,aX,ad,C,D,E,ae,s,aY int32
var af,aZ,ag,t,a0,ah,ai,aj,a1,ak,al,a2,g,am,an,ao int32
var ap,a3,a4,a5,F,a6,a7,a8,aq,a9,ba,G,bb,bc,ar,u int32
var H,I,as,v,bd,at,be,w,au,bf,av,aw,ax,bg,h,ay int32
var bh,az,aA,aB,bi,bj,bk,J,bl,bm,bn,aC,bo,bp,K,bq int32
var br,e,n,bs,bt,bu,bv,bw,bx,aD,by,bz,bA,aE,bB,bC int32
var d,bD,bE,bF,bG,aF,L,N,O,aG,x,bH,aH,bI,aI,P int32
var aJ,aK,aL,aM,Q,o,R,aN,y,bJ,aO,bK,aP,S,f,bL int32
var p,bM,bN,bO,c,bP int32
var i,j,k int64
aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto g
}
aS=m.G0
m.G0=aS-32
*_i32(a,uint32(l0)+76)=l1
if l1!=l2{goto h
}
aK=l1
aL=l1
i:aM= *_i32(a,uint32(l0)+72)
Q= *_i32(a,uint32(l0)+68)
o=aK-l1
if uint32(aM)<uint32(Q+o){goto j
}
aP=l1
S=Q
k:if o!=0{goto l
}
m: *_i32(a,uint32(l0)+68)=o+S
c=aL
a:bP=m.G0
m.G0=bP+32
return c
g:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
d:k=0
*_i64(a,uint32(f)+40)=k
*_i64(a,uint32(f)+32)=k
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
bL= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bL
p= *_i32(a,uint32(l0)+32)
bM= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(p)+40)=bM
*_i32(a,uint32(p)+4)=l-4096
bN= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(p))=bN
bO= *_i32(a,uint32(p)+44)
*_i32(a,uint32(p)+44)=bO|1
c=l-4095
goto a
r: *_i32(a,uint32(l0)+124)=1
c=l2
goto a
h:b=4096
s:l=l1+b
T=int32(*_u8(a,uint32(l-4096)))
switch T-9{case 0,1,3,4,23:goto t
default:case 38:goto u
case 53:goto v
}
bG= *_i32(a,uint32(T<<2)+uint32(_consts[14]))
if bG!=255{goto w
}
aF= *_i32(a,uint32(l0)+72)
L=b-4096
N= *_i32(a,uint32(l0)+68)
if uint32(aF)<uint32(L+N){goto x
}
aI=l1
P=N
y:if L!=0{goto z
}
A: *_i32(a,uint32(l0)+68)=b+P-4096
c: *_i32(a,uint32(l0))=3130
c=l-4096
goto a
B:aK=l2
aL=l2
goto i
w:aJ=b+1
if l1+aJ-4096!=l2{b=aJ
goto s
}
goto B
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
v:ar= *_i32(a,uint32(l0)+72)
u=b-4096
H= *_i32(a,uint32(l0)+68)
if uint32(u+H)<=uint32(ar){goto D
}
I= *_i32(a,uint32(l0)+64)
as=ar-I
v=Fn4328(m,I,as+b)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto o
}
at=v+(H-I)
*_i32(a,uint32(l0)+68)=at
*_i32(a,uint32(l0)+72)=v+as+b
be= *_i32(a,uint32(l0)+76)
w=at
au=be
E:if u!=0{goto F
}
G: *_i32(a,uint32(l0)+68)=b+w-4096
bf= *_i32(a,uint32(l0)+16)
av= *_i32(a,uint32(l0)+64)
aw= *_i32(a,uint32(l0)+100)
ax=Fn4333(m,bf,av+aw+2,w-aw-av+b-4098)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if ax==0{goto H
}
h= *_i32(a,uint32(l0)+32)
ay= *_i32(a,uint32(ax)+28)
*_i32(a,uint32(h)+40)=ay
bh= *_i32(a,uint32(l0)+60)
if ay!=bh{goto c
}
*_i32(a,uint32(h)+40)=2
*_i32(a,uint32(l0))=3087
az= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(h)+16)=az
aA= *_i32(a,uint32(l0)+100)
aB=az+aA
*_i32(a,uint32(l0)+68)=aB
*_i32(a,uint32(h)+20)=aB
if aA==0{e=h
goto e
}
bi=int32(*_u8(a,uint32(l0)+120))
if bi&16==0{goto I
}
J=h
J:bl=int32(*_u8(a,uint32(J)+44))
if bl&1!=0{goto K
}
aC=J
L:bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(l0)+8)
K=m.T0[bp].(func(*base.Module,int32,int32,int32)int32)(m,l0,aC,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
*_i32(a,uint32(l0)+32)=K
if K!=0{e=K
goto e
}
br= *_i32(a,uint32(l0)+124)
if br!=0{goto M
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
f: *_i32(a,uint32(g)+40)=2
*_i32(a,uint32(l0))=am
an= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(g)+16)=an
ao= *_i32(a,uint32(l0)+100)
ap=an+ao
*_i32(a,uint32(l0)+68)=ap
*_i32(a,uint32(g)+20)=ap
if ao==0{f=g
goto d
}
a3=int32(*_u8(a,uint32(l0)+120))
if a3&16==0{goto N
}
F=g
O:a6=int32(*_u8(a,uint32(F)+44))
if a6&1!=0{goto P
}
aq=F
Q:a9= *_i32(a,uint32(l0)+12)
ba= *_i32(a,uint32(l0)+8)
G=m.T0[ba].(func(*base.Module,int32,int32,int32)int32)(m,l0,aq,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
*_i32(a,uint32(l0)+32)=G
if G!=0{f=G
goto d
}
bc= *_i32(a,uint32(l0)+124)
if bc==0{goto r
}
c=l2
goto a
u:ad= *_i32(a,uint32(l0)+72)
C=b-4096
D= *_i32(a,uint32(l0)+68)
if uint32(ad)<uint32(C+D){goto R
}
ag=l1
t=D
S:if C!=0{goto T
}
U: *_i32(a,uint32(l0)+68)=b+t-4096
a0= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(l0)+64)
ai= *_i32(a,uint32(l0)+100)
aj=Fn4333(m,a0,ah+ai+2,t-ai-ah+b-4098)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if aj==0{goto V
}
ak= *_i32(a,uint32(l0)+32)
al= *_i32(a,uint32(aj)+28)
*_i32(a,uint32(ak)+40)=al
a2= *_i32(a,uint32(l0)+60)
if al!=a2{goto c
}
g=ak
am=3124
goto f
t:U= *_i32(a,uint32(l0)+72)
z=b-4096
A= *_i32(a,uint32(l0)+68)
if uint32(U)<uint32(z+A){goto W
}
X=l1
r=A
X:if z!=0{goto Y
}
Z: *_i32(a,uint32(l0)+68)=b+r-4096
aV= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(l0)+64)
Z= *_i32(a,uint32(l0)+100)
aa=Fn4333(m,aV,Y+Z+2,r-Z-Y+b-4098)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aa==0{goto aa
}
ab= *_i32(a,uint32(l0)+32)
ac= *_i32(a,uint32(aa)+28)
*_i32(a,uint32(ab)+40)=ac
aX= *_i32(a,uint32(l0)+60)
if ac!=aX{goto c
}
g=ab
am=3123
goto f
W:B= *_i32(a,uint32(l0)+64)
V=U-B
q=Fn4328(m,B,V+b)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto q
}
W=q+(A-B)
*_i32(a,uint32(l0)+68)=W
*_i32(a,uint32(l0)+72)=q+V+b
aU= *_i32(a,uint32(l0)+76)
X=aU
r=W
goto X
b:return 0
Y:base.MemoryCopy(m,r,X,z)
goto Z
aa: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
R:E= *_i32(a,uint32(l0)+64)
ae=ad-E
s=Fn4328(m,E,ae+b)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto p
}
af=s+(D-E)
*_i32(a,uint32(l0)+68)=af
*_i32(a,uint32(l0)+72)=s+ae+b
aZ= *_i32(a,uint32(l0)+76)
ag=aZ
t=af
goto S
T:base.MemoryCopy(m,t,ag,C)
goto U
V: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
N:Fn4163(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(l0)+32)
F=a5
goto O
P:Fn4164(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8= *_i32(a,uint32(l0)+32)
aq=a8
goto Q
D:w=H
au=l1
goto E
F:base.MemoryCopy(m,w,au,u)
goto G
H: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
e:i=0
*_i64(a,uint32(e)+40)=i
*_i64(a,uint32(e)+32)=i
*_i64(a,uint32(e)+24)=i
*_i64(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(n)+4)=l1+u
bs= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(n))=bs
bt= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(n)+40)=bt
bu= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=bu|1
bv= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bv
bw=int32(*_u8(a,uint32(l0)+120))
if bw&16==0{goto ab
}
ac:Fn4164(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
bA= *_i32(a,uint32(l0)+32)
aE=bA
ad:bB= *_i32(a,uint32(l0)+12)
bC= *_i32(a,uint32(l0)+8)
d=m.T0[bC].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto ae
}
j=0
*_i64(a,uint32(d)+40)=j
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
bF= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bF
c=l-4095
goto a
I:Fn4163(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(l0)+32)
J=bk
goto J
K:Fn4164(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
bn= *_i32(a,uint32(l0)+32)
aC=bn
goto L
M:c=l2
goto a
ab:Fn4163(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
aD= *_i32(a,uint32(l0)+32)
by=int32(*_u8(a,uint32(aD)+44))
if by&1==0{aE=aD
goto ad
}
goto ac
ae:bE= *_i32(a,uint32(l0)+124)
if bE==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto a
}
c=l2
goto a
x:O= *_i32(a,uint32(l0)+64)
aG=aF-O
x=Fn4328(m,O,aG+b)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto C
}
aH=x+(N-O)
*_i32(a,uint32(l0)+68)=aH
*_i32(a,uint32(l0)+72)=x+aG+b
bI= *_i32(a,uint32(l0)+76)
aI=bI
P=aH
goto y
z:base.MemoryCopy(m,P,aI,L)
goto A
j:R= *_i32(a,uint32(l0)+64)
aN=o+aM-R+4096
y=Fn4328(m,R,aN)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto n
}
*_i32(a,uint32(l0)+72)=y+aN
aO=y+(Q-R)
*_i32(a,uint32(l0)+68)=aO
bK= *_i32(a,uint32(l0)+76)
aP=bK
S=aO
goto k
l:base.MemoryCopy(m,S,aP,o)
goto m
}
func Fn4216(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aQ,aR,aS,b,l,T,U,z,A,B,V,q,aT,W,aU,X int32
var r,aV,Y,Z,aa,aW,ab,ac,aX,ad,C,D,E,ae,s,aY int32
var af,aZ,ag,t,a0,ah,ai,aj,a1,ak,al,a2,g,am,an,ao int32
var ap,a3,a4,a5,F,a6,a7,a8,aq,a9,ba,G,bb,bc,ar,u int32
var H,I,as,v,bd,at,be,w,au,bf,av,aw,ax,bg,h,ay int32
var bh,az,aA,aB,bi,bj,bk,J,bl,bm,bn,aC,bo,bp,K,bq int32
var br,e,n,bs,bt,bu,bv,bw,bx,aD,by,bz,bA,aE,bB,bC int32
var d,bD,bE,bF,bG,aF,L,N,O,aG,x,bH,aH,bI,aI,P int32
var aJ,aK,aL,aM,Q,o,R,aN,y,bJ,aO,bK,aP,S,f,bL int32
var p,bM,bN,bO,c,bP int32
var i,j,k int64
aQ=m.G0
aR=m.G4
if aQ-aR<65536{goto g
}
aS=m.G0
m.G0=aS-32
*_i32(a,uint32(l0)+76)=l1
if l1!=l2{goto h
}
aK=l1
aL=l1
i:aM= *_i32(a,uint32(l0)+72)
Q= *_i32(a,uint32(l0)+68)
o=aK-l1
if uint32(aM)<uint32(Q+o){goto j
}
aP=l1
S=Q
k:if o!=0{goto l
}
m: *_i32(a,uint32(l0)+68)=o+S
c=aL
a:bP=m.G0
m.G0=bP+32
return c
g:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
p: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
q: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
d:k=0
*_i64(a,uint32(f)+40)=k
*_i64(a,uint32(f)+32)=k
*_i64(a,uint32(f)+24)=k
*_i64(a,uint32(f)+16)=k
*_i64(a,uint32(f)+8)=k
*_i64(a,uint32(f))=k
bL= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bL
p= *_i32(a,uint32(l0)+32)
bM= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(p)+40)=bM
*_i32(a,uint32(p)+4)=l-4096
bN= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(p))=bN
bO= *_i32(a,uint32(p)+44)
*_i32(a,uint32(p)+44)=bO|1
c=l-4095
goto a
r: *_i32(a,uint32(l0)+124)=1
c=l2
goto a
h:b=4096
s:l=l1+b
T=int32(*_u8(a,uint32(l-4096)))
switch T-9{case 0,1,3,4,23:goto t
default:case 38:goto u
case 53:goto v
}
bG= *_i32(a,uint32(T<<2)+uint32(_consts[14]))
if bG!=255{goto w
}
aF= *_i32(a,uint32(l0)+72)
L=b-4096
N= *_i32(a,uint32(l0)+68)
if uint32(aF)<uint32(L+N){goto x
}
aI=l1
P=N
y:if L!=0{goto z
}
A: *_i32(a,uint32(l0)+68)=b+P-4096
c: *_i32(a,uint32(l0))=3138
c=l-4096
goto a
B:aK=l2
aL=l2
goto i
w:aJ=b+1
if l1+aJ-4096!=l2{b=aJ
goto s
}
goto B
C: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
v:ar= *_i32(a,uint32(l0)+72)
u=b-4096
H= *_i32(a,uint32(l0)+68)
if uint32(u+H)<=uint32(ar){goto D
}
I= *_i32(a,uint32(l0)+64)
as=ar-I
v=Fn4328(m,I,as+b)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto o
}
at=v+(H-I)
*_i32(a,uint32(l0)+68)=at
*_i32(a,uint32(l0)+72)=v+as+b
be= *_i32(a,uint32(l0)+76)
w=at
au=be
E:if u!=0{goto F
}
G: *_i32(a,uint32(l0)+68)=b+w-4096
bf= *_i32(a,uint32(l0)+16)
av= *_i32(a,uint32(l0)+64)
aw= *_i32(a,uint32(l0)+100)
ax=Fn4333(m,bf,av+aw+2,w-aw-av+b-4098)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if ax==0{goto H
}
h= *_i32(a,uint32(l0)+32)
ay= *_i32(a,uint32(ax)+28)
*_i32(a,uint32(h)+40)=ay
bh= *_i32(a,uint32(l0)+60)
if ay!=bh{goto c
}
*_i32(a,uint32(h)+40)=2
*_i32(a,uint32(l0))=3087
az= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(h)+16)=az
aA= *_i32(a,uint32(l0)+100)
aB=az+aA
*_i32(a,uint32(l0)+68)=aB
*_i32(a,uint32(h)+20)=aB
if aA==0{e=h
goto e
}
bi=int32(*_u8(a,uint32(l0)+120))
if bi&16==0{goto I
}
J=h
J:bl=int32(*_u8(a,uint32(J)+44))
if bl&1!=0{goto K
}
aC=J
L:bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(l0)+8)
K=m.T0[bp].(func(*base.Module,int32,int32,int32)int32)(m,l0,aC,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto b
}
*_i32(a,uint32(l0)+32)=K
if K!=0{e=K
goto e
}
br= *_i32(a,uint32(l0)+124)
if br!=0{goto M
}
*_i32(a,uint32(l0)+124)=1
c=l2
goto a
f: *_i32(a,uint32(g)+40)=2
*_i32(a,uint32(l0))=am
an= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(g)+16)=an
ao= *_i32(a,uint32(l0)+100)
ap=an+ao
*_i32(a,uint32(l0)+68)=ap
*_i32(a,uint32(g)+20)=ap
if ao==0{f=g
goto d
}
a3=int32(*_u8(a,uint32(l0)+120))
if a3&16==0{goto N
}
F=g
O:a6=int32(*_u8(a,uint32(F)+44))
if a6&1!=0{goto P
}
aq=F
Q:a9= *_i32(a,uint32(l0)+12)
ba= *_i32(a,uint32(l0)+8)
G=m.T0[ba].(func(*base.Module,int32,int32,int32)int32)(m,l0,aq,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
*_i32(a,uint32(l0)+32)=G
if G!=0{f=G
goto d
}
bc= *_i32(a,uint32(l0)+124)
if bc==0{goto r
}
c=l2
goto a
u:ad= *_i32(a,uint32(l0)+72)
C=b-4096
D= *_i32(a,uint32(l0)+68)
if uint32(ad)<uint32(C+D){goto R
}
ag=l1
t=D
S:if C!=0{goto T
}
U: *_i32(a,uint32(l0)+68)=b+t-4096
a0= *_i32(a,uint32(l0)+16)
ah= *_i32(a,uint32(l0)+64)
ai= *_i32(a,uint32(l0)+100)
aj=Fn4333(m,a0,ah+ai+2,t-ai-ah+b-4098)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if aj==0{goto V
}
ak= *_i32(a,uint32(l0)+32)
al= *_i32(a,uint32(aj)+28)
*_i32(a,uint32(ak)+40)=al
a2= *_i32(a,uint32(l0)+60)
if al!=a2{goto c
}
g=ak
am=3124
goto f
t:U= *_i32(a,uint32(l0)+72)
z=b-4096
A= *_i32(a,uint32(l0)+68)
if uint32(U)<uint32(z+A){goto W
}
X=l1
r=A
X:if z!=0{goto Y
}
Z: *_i32(a,uint32(l0)+68)=b+r-4096
aV= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(l0)+64)
Z= *_i32(a,uint32(l0)+100)
aa=Fn4333(m,aV,Y+Z+2,r-Z-Y+b-4098)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aa==0{goto aa
}
ab= *_i32(a,uint32(l0)+32)
ac= *_i32(a,uint32(aa)+28)
*_i32(a,uint32(ab)+40)=ac
aX= *_i32(a,uint32(l0)+60)
if ac!=aX{goto c
}
g=ab
am=3123
goto f
W:B= *_i32(a,uint32(l0)+64)
V=U-B
q=Fn4328(m,B,V+b)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto q
}
W=q+(A-B)
*_i32(a,uint32(l0)+68)=W
*_i32(a,uint32(l0)+72)=q+V+b
aU= *_i32(a,uint32(l0)+76)
X=aU
r=W
goto X
b:return 0
Y:base.MemoryCopy(m,r,X,z)
goto Z
aa: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
R:E= *_i32(a,uint32(l0)+64)
ae=ad-E
s=Fn4328(m,E,ae+b)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
*_i32(a,uint32(l0)+64)=s
if s==0{goto p
}
af=s+(D-E)
*_i32(a,uint32(l0)+68)=af
*_i32(a,uint32(l0)+72)=s+ae+b
aZ= *_i32(a,uint32(l0)+76)
ag=aZ
t=af
goto S
T:base.MemoryCopy(m,t,ag,C)
goto U
V: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
N:Fn4163(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
a5= *_i32(a,uint32(l0)+32)
F=a5
goto O
P:Fn4164(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8= *_i32(a,uint32(l0)+32)
aq=a8
goto Q
D:w=H
au=l1
goto E
F:base.MemoryCopy(m,w,au,u)
goto G
H: *_i32(a,uint32(l0)+124)=2
c=l2
goto a
e:i=0
*_i64(a,uint32(e)+40)=i
*_i64(a,uint32(e)+32)=i
*_i64(a,uint32(e)+24)=i
*_i64(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=i
*_i64(a,uint32(e))=i
n= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(n)+4)=l1+u
bs= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(n))=bs
bt= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(n)+40)=bt
bu= *_i32(a,uint32(n)+44)
*_i32(a,uint32(n)+44)=bu|1
bv= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bv
bw=int32(*_u8(a,uint32(l0)+120))
if bw&16==0{goto ab
}
ac:Fn4164(m,l0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
bA= *_i32(a,uint32(l0)+32)
aE=bA
ad:bB= *_i32(a,uint32(l0)+12)
bC= *_i32(a,uint32(l0)+8)
d=m.T0[bC].(func(*base.Module,int32,int32,int32)int32)(m,l0,aE,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto b
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto ae
}
j=0
*_i64(a,uint32(d)+40)=j
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
bF= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=bF
c=l-4095
goto a
I:Fn4163(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
bk= *_i32(a,uint32(l0)+32)
J=bk
goto J
K:Fn4164(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
bn= *_i32(a,uint32(l0)+32)
aC=bn
goto L
M:c=l2
goto a
ab:Fn4163(m,l0)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
aD= *_i32(a,uint32(l0)+32)
by=int32(*_u8(a,uint32(aD)+44))
if by&1==0{aE=aD
goto ad
}
goto ac
ae:bE= *_i32(a,uint32(l0)+124)
if bE==0{*_i32(a,uint32(l0)+124)=1
c=l2
goto a
}
c=l2
goto a
x:O= *_i32(a,uint32(l0)+64)
aG=aF-O
x=Fn4328(m,O,aG+b)
a=m.M
bH=m.ExcPending
if bH!=0{goto b
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto C
}
aH=x+(N-O)
*_i32(a,uint32(l0)+68)=aH
*_i32(a,uint32(l0)+72)=x+aG+b
bI= *_i32(a,uint32(l0)+76)
aI=bI
P=aH
goto y
z:base.MemoryCopy(m,P,aI,L)
goto A
j:R= *_i32(a,uint32(l0)+64)
aN=o+aM-R+4096
y=Fn4328(m,R,aN)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
*_i32(a,uint32(l0)+64)=y
if y==0{goto n
}
*_i32(a,uint32(l0)+72)=y+aN
aO=y+(Q-R)
*_i32(a,uint32(l0)+68)=aO
bK= *_i32(a,uint32(l0)+76)
aP=bK
S=aO
goto k
l:base.MemoryCopy(m,S,aP,o)
goto m
}
func Fn4738(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var A,B,aA,aB,aC,aD,aE,aF,Q,bY,bZ,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,o,C,e,g,f,c,b,b0,aR,aS int32
var b1,aT,h,i,aU,b2,b3,H,I,aV,aW,aX,aY,aZ,a0,R int32
var b4,b5,a1,a2,S,T,a3,U,a4,V,W,X,b6,a5,Y,Z int32
var a6,aa,a7,ab,ac,ad,b7,a8,ae,af,a9,ag,ba,ah,ai,aj int32
var b8,D,E,F,p,q,d,bb,b9,bc,ca,bd,cb,be,cc,bf int32
var cd,bg,ce,bh,cf,bi,cg,r,s,ch,x,t,j,bj,bk,bl int32
var ak,al,am,an,bm,bn,bo,bp,bq,br,ao,ci,cj,bs,bt,J int32
var bu,ck,cl,cm,K,L,bv,bw,bx,by,bz,bA,ap,cn,co,bB int32
var bC,aq,ar,N,bD,as,O,at,bE,bF,bG,bH,bI,bJ,au,cp int32
var cq,bK,bL,G,bM,bN,bO,cr,cs,ct,av,P,y,aw,bP,bQ int32
var bR,bS,bT,bU,ax,cu,cv,bV,bW,z,bX,ay,az,cw,cx,cy int32
var cz,u,k,l,n,v,w int32
A= *_i32(a,uint32(l2)+4)
B= *_i32(a,uint32(l2))
if uint32(A-B)<uint32(l1){goto o
}
if l1==0{v=B
w=A
goto d
}
aI=B
aJ=A
p:aK=l3+42
aL=l3+36
aM=l3+30
aN=l3+24
aO=l3+18
aP=l3+12
aQ=l3+6
o=l0
C=l1
e=aI
g=aJ
q:f=o+4
c=C-1
b= *_i32(a,uint32(o))
if uint32(b)<=1114111{goto r
}
*_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=e
Fn4757(m,b,l5,l2)
a=m.M
cm=m.ExcPending
if cm!=0{goto c
}
K= *_i32(a,uint32(l2)+4)
L= *_i32(a,uint32(l2))
if uint32(c)<=uint32(K-L){u=f
k=c
l=L
n=K
goto e
}
bv= *_i32(a,uint32(l2)+24)
bw=1
bx=K-bv-20
by=int32(uint32(bx)>>(uint(bw)%32))
if uint32(c)<uint32(by){goto s
}
bz=c
t:bA=bz+bx
ap=Fn11479(m,bv,bw,bA,21)
a=m.M
cn=m.ExcPending
if cn!=0{goto c
}
if ap==0{v=L
w=K
goto d
}
co= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ap
bB=20
bC=ap+bB
u=f
k=c
l=bC+(L-co)-bB
n=bC+bA
e:if k!=0{o=u
C=k
e=l
g=n
goto q
}
v=l
w=n
d: *_i32(a,uint32(l2)+4)=w
*_i32(a,uint32(l2))=v
return
o:aA= *_i32(a,uint32(l2)+24)
aB=1
aC=A-aA-20
aD=int32(uint32(aC)>>(uint(aB)%32))
if uint32(l1)<uint32(aD){goto u
}
aE=l1
v:aF=aE+aC
Q=Fn11479(m,aA,aB,aF,21)
a=m.M
bY=m.ExcPending
if bY!=0{goto c
}
if Q==0{v=B
w=A
goto d
}
bZ= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=Q
aG=20
aH=Q+aG
aI=aH+(B-bZ)-aG
aJ=aH+aF
goto p
u:aE=aD
goto v
c:return
i:aw=P+4
if uint32(g-e)<uint32(aw){goto w
}
z=e
bX=g
x:ay=63
az=128
cw=y&ay|az
*_u8(a,uint32(z)+3)=uint8(cw)
cx=int32(uint32(y)>>6)&ay|az
*_u8(a,uint32(z)+2)=uint8(cx)
cy=int32(uint32(y)>>12)&ay|az
*_u8(a,uint32(z)+1)=uint8(cy)
cz=int32(uint32(y)>>18)&7|240
*_u8(a,uint32(z))=uint8(cz)
u=av
k=P
l=z+4
n=bX
goto e
k:at=as+3
if uint32(g-e)<uint32(at){goto y
}
G=e
bM=g
z:bN=63
bO=128
cr=O&bN|bO
*_u8(a,uint32(G)+2)=uint8(cr)
cs=int32(uint32(O)>>12)|224
*_u8(a,uint32(G))=uint8(cs)
ct=int32(uint32(O)>>6)&bN|bO
*_u8(a,uint32(G)+1)=uint8(ct)
u=bD
k=as
l=G+3
n=bM
goto e
l:if 65535<uint32(N){av=aq
P=ar
y=N
goto i
}
bD=aq
as=ar
O=N
goto k
r:if b!=35{goto A
}
aS=35
if c==0{goto B
}
b1= *_i32(a,uint32(o)+4)
if b1!=8419{ak=f
al=c
am=aS
goto m
}
p=o+8
q=C-2
d=9660
g:bb=int32(*_u16(a,uint32(l3)))
if bb<=d{goto C
}
D:bc=int32(*_u16(a,uint32(aQ)))
if bc<=d{goto E
}
F:bd=int32(*_u16(a,uint32(aP)))
if bd<=d{goto G
}
H:be=int32(*_u16(a,uint32(aO)))
if be<=d{goto I
}
J:bf=int32(*_u16(a,uint32(aN)))
if bf<=d{goto K
}
L:bg=int32(*_u16(a,uint32(aM)))
if bg<=d{goto M
}
N:bh=int32(*_u16(a,uint32(aL)))
if bh<=d{goto O
}
P:if l4==7{x=p
t=q
j=b
goto h
}
bi=int32(*_u16(a,uint32(aK)))
if d<bi{x=p
t=q
j=b
goto h
}
cg=int32(*_u16(a,uint32(l3)+44))
if uint32(cg)<uint32(d){x=p
t=q
j=b
goto h
}
r=bi
s=aK
f:ch=int32(*_u16(a,uint32(s)+4))
x=p
t=q
j=ch+(d-r)
h:if 127<uint32(j){goto Q
}
bj=x
bk=t
bl=j
R:ak=bj
al=bk
am=bl
m: *_u8(a,uint32(e))=uint8(am)
u=ak
k=al
l=e+1
n=g
goto e
Q:if 2047<uint32(j){aq=x
ar=t
N=j
goto l
}
an=t+2
if uint32(g-e)<uint32(an){goto S
}
J=e
bu=g
T:ck=j&63|128
*_u8(a,uint32(J)+1)=uint8(ck)
cl=int32(uint32(j)>>6)|192
*_u8(a,uint32(J))=uint8(cl)
u=x
k=t
l=J+2
n=bu
goto e
n:aT=b-127464
if uint32(aT)<=18{goto U
}
switch b-169{case 0:p=f
q=c
d=10204
goto g
default:case 5:goto V
}
if uint32(b-8194)<=4759{goto W
}
if uint32(b-126980)<=1724{goto X
}
if 1565<uint32(b-1042477){x=f
t=c
j=b
goto h
}
a8=b-983040
ae=13
af=0
Y:a9=ae+af
ag=int32(uint32(a9)>>1)
ba=int32(*_u16(a,uint32(a9&-2)+uint32(_consts[15])))
if a8<ba{goto Z
}
if uint32(a8)<=uint32(ba){aj=ag
goto aa
}
ah=ae
ai=ag+1
ab:if ai<=ah{ae=ah
af=ai
goto Y
}
aj= -1
aa:if aj<0{av=f
P=c
y=b
goto i
}
b8=int32(*_u16(a,uint32(aj<<1)+uint32(_consts[16])))
D=f
E=c
F=b8
j:if F!=0{p=D
q=E
d=F
goto g
}
aq=D
ar=E
N=b
goto l
A:if c==0{goto n
}
if 10<=uint32(b-48){goto n
}
b0= *_i32(a,uint32(f))
if b0!=8419{bj=f
bk=c
bl=b
goto R
}
if b==48{goto ac
}
aR=b+10101
ad:p=o+8
q=C-2
d=aR
goto g
ac:aR=10288
goto ad
B:ak=f
al=0
am=aS
goto m
V:p=f
q=c
d=10205
goto g
U:if c==0{goto a
}
h= *_i32(a,uint32(o)+4)
if 19<uint32(h-127463){goto a
}
switch aT{case 0:goto ae
case 1:goto af
case 2:goto ag
case 3:goto ah
case 4:goto ai
default:case 6:goto aj
case 7:goto ak
case 8:goto al
case 15:goto am
case 18:goto an
}
a: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=e
Fn4757(m,b,l5,l2)
a=m.M
b3=m.ExcPending
if b3!=0{goto c
}
H= *_i32(a,uint32(l2)+4)
I= *_i32(a,uint32(l2))
if uint32(c)<=uint32(H-I){u=f
k=c
l=I
n=H
goto e
}
aV= *_i32(a,uint32(l2)+24)
aW=1
aX=H-aV-20
aY=int32(uint32(aX)>>(uint(aW)%32))
if uint32(c)<uint32(aY){goto ao
}
aZ=c
ap:a0=aZ+aX
R=Fn11479(m,aV,aW,a0,21)
a=m.M
b4=m.ExcPending
if b4!=0{goto c
}
if R==0{v=I
w=H
goto d
}
b5= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=R
a1=20
a2=R+a1
u=f
k=c
l=a2+(I-b5)-a1
n=a2+a0
goto e
b:aU=2
b2= *_i32(a,uint32(i<<(uint(aU)%32))+uint32(_consts[17]))
D=o+8
E=C-aU
F=b2
goto j
an:if h!=127480{goto a
}
i=9
goto b
am:if h!=127482{goto a
}
i=8
goto b
al:if h!=127479{goto a
}
i=7
goto b
ak:if h!=127477{goto a
}
i=6
goto b
aj:if h!=127481{goto a
}
i=5
goto b
ai:if h!=127463{goto a
}
i=4
goto b
ah:if h!=127479{goto a
}
i=3
goto b
ag:if h!=127480{goto a
}
i=2
goto b
af:if h!=127466{goto a
}
i=1
goto b
ae:if h!=127475{goto a
}
i=0
goto b
ao:aZ=aY
goto ap
W:S=111
T=0
aq:a3=S+T
U=int32(uint32(a3)>>1)
a4=int32(*_u16(a,uint32(a3&-2)+uint32(_consts[18])))
if b<a4{goto ar
}
if uint32(b)<=uint32(a4){X=U
goto as
}
V=S
W=U+1
at:if W<=V{S=V
T=W
goto aq
}
X= -1
as:if X<0{bD=f
as=c
O=b
goto k
}
b6=int32(*_u16(a,uint32(X<<1)+uint32(_consts[19])))
D=f
E=c
F=b6
goto j
ar:V=U-1
W=T
goto at
X:a5=b-65536
Y=507
Z=0
au:a6=Y+Z
aa=int32(uint32(a6)>>1)
a7=int32(*_u16(a,uint32(a6&-2)+uint32(_consts[20])))
if a5<a7{goto av
}
if uint32(a5)<=uint32(a7){ad=aa
goto aw
}
ab=Y
ac=aa+1
ax:if ac<=ab{Y=ab
Z=ac
goto au
}
ad= -1
aw:if ad<0{av=f
P=c
y=b
goto i
}
b7=int32(*_u16(a,uint32(ad<<1)+uint32(_consts[21])))
D=f
E=c
F=b7
goto j
av:ab=aa-1
ac=Z
goto ax
Z:ah=ag-1
ai=af
goto ab
C:b9=int32(*_u16(a,uint32(l3)+2))
if uint32(d)<=uint32(b9){r=bb
s=l3
goto f
}
goto D
E:ca=int32(*_u16(a,uint32(l3)+8))
if uint32(d)<=uint32(ca){r=bc
s=aQ
goto f
}
goto F
G:cb=int32(*_u16(a,uint32(l3)+14))
if uint32(d)<=uint32(cb){r=bd
s=aP
goto f
}
goto H
I:cc=int32(*_u16(a,uint32(l3)+20))
if uint32(d)<=uint32(cc){r=be
s=aO
goto f
}
goto J
K:cd=int32(*_u16(a,uint32(l3)+26))
if uint32(d)<=uint32(cd){r=bf
s=aN
goto f
}
goto L
M:ce=int32(*_u16(a,uint32(l3)+32))
if uint32(d)<=uint32(ce){r=bg
s=aM
goto f
}
goto N
O:cf=int32(*_u16(a,uint32(l3)+38))
if uint32(d)<=uint32(cf){r=bh
s=aL
goto f
}
goto P
S:bm= *_i32(a,uint32(l2)+24)
bn=1
bo=g-bm-20
bp=int32(uint32(bo)>>(uint(bn)%32))
if uint32(an)<uint32(bp){goto ay
}
bq=an
az:br=bq+bo
ao=Fn11479(m,bm,bn,br,21)
a=m.M
ci=m.ExcPending
if ci!=0{goto c
}
if ao==0{v=e
w=g
goto d
}
cj= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ao
bs=20
bt=ao+bs
J=bt+(e-cj)-bs
bu=bt+br
goto T
ay:bq=bp
goto az
s:bz=by
goto t
y:bE= *_i32(a,uint32(l2)+24)
bF=1
bG=g-bE-20
bH=int32(uint32(bG)>>(uint(bF)%32))
if uint32(at)<uint32(bH){goto aA
}
bI=at
aB:bJ=bI+bG
au=Fn11479(m,bE,bF,bJ,21)
a=m.M
cp=m.ExcPending
if cp!=0{goto c
}
if au==0{v=e
w=g
goto d
}
cq= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=au
bK=20
bL=au+bK
G=bL+(e-cq)-bK
bM=bL+bJ
goto z
aA:bI=bH
goto aB
w:bP= *_i32(a,uint32(l2)+24)
bQ=1
bR=g-bP-20
bS=int32(uint32(bR)>>(uint(bQ)%32))
if uint32(aw)<uint32(bS){goto aC
}
bT=aw
aD:bU=bT+bR
ax=Fn11479(m,bP,bQ,bU,21)
a=m.M
cu=m.ExcPending
if cu!=0{goto c
}
if ax==0{v=e
w=g
goto d
}
cv= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=ax
bV=20
bW=ax+bV
z=bW+(e-cv)-bV
bX=bW+bU
goto x
aC:bT=bS
goto aD
}
func Fn5883(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,bb,b,ad,bc,bd,be,ae,bf,bg,l,v,af,ag,bh,bi int32
var ah,bj,bk,w,ai,aj,N,ak,al,bl,bm,am,bn,bo,bp,an int32
var O,d,c,bq,f,br,ao,bs,g,bt,P,bu,Q,bv,bw,bx int32
var ap,by,aq,bz,ar,bA,as,bB,at,bC,au,bD,av,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,p,q,r,R,aw,S,ax int32
var D,ay,T,az,E,aA,U,aB,F,aC,j,i,k,x,bQ,G int32
var H,V,W,aD,X,aE,aF,Y,y,z,A,s,t,u,I,J int32
var aG,aH,Z,aI,aJ,aK,B,K,bR,bS,aL,aM,bT,bU,bV,aN int32
var bW,bX,bY,aO,bZ,b0,aP,aa,aQ,L,b1,b2,b3,b4,h,aR int32
var n,o,b5,b6,b7,b8,b9,ca,cb,aS,aT,aU,cc,cd,ce,aV int32
var cf,cg,ch,ci,cj,ck,aW,aX,cl,cm,cn,aY,co,cp,cq,cr int32
var C,cs,ct,cu,aZ,cv,cw,a0,cx,cy,cz,a1,cA,cB,cC,cD int32
var cE,cF,cG,cH,a2,cI,cJ,cK,a3,cL,cM,a4,cN,a5,cO,cP int32
var a6,a7,cQ,cR,cS,cT,cU,cV,ab,a8,cW,cX,cY,cZ,a9,e int32
var c0,c1,ba int64
_,_,_,_,_,_,_,_,_=bj,bn,bW,cf,co,cA,cL,cO,cY
ac=0
bb=m.G0
b=bb-1136
m.G0=b
ad=int32(*_u16(a,uint32(l0)+122))
if ad&16!=0{e=ac
goto a
}
if ad&4!=0{goto l
}
be= *_i32(a,uint32(l0)+104)
ae= *_i32(a,uint32(l0)+48)
bf= *_i32(a,uint32(ae)+16)
Fn5902(m,be,ae+20,bf)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
base.MemoryFill(m,b+624,int32(0),int32(512))
l= *_i32(a,uint32(l0)+48)
v= *_i32(a,uint32(l)+16)
if 101<=uint32(v){goto m
}
if v==0{goto f
}
base.MemoryCopy(m,b+624,l+20,v)
f: *_i32(a,uint32(b)+724)=808464432
O= *_i32(a,uint32(l0)+16)
d=7
c=48
bq=O&d|c
*_u8(a,uint32(b)+730)=uint8(bq)
f= *_i32(a,uint32(l0))
br=f&d|c
*_u8(a,uint32(b)+758)=uint8(br)
ao=30
bs=int32(uint32(f)>>(uint(ao)%32))|c
*_u8(a,uint32(b)+748)=uint8(bs)
g= *_i32(a,uint32(l0)+4)
bt=g&d|c
*_u8(a,uint32(b)+770)=uint8(bt)
P=3
bu=int32(uint32(O)>>(uint(P)%32))&d|c
*_u8(a,uint32(b)+729)=uint8(bu)
Q=6
bv=int32(uint32(O)>>(uint(Q)%32))&d|c
*_u8(a,uint32(b)+728)=uint8(bv)
bw=int32(uint32(f)>>(uint(P)%32))&d|c
*_u8(a,uint32(b)+757)=uint8(bw)
bx=int32(uint32(f)>>(uint(Q)%32))&d|c
*_u8(a,uint32(b)+756)=uint8(bx)
ap=9
by=int32(uint32(f)>>(uint(ap)%32))&d|c
*_u8(a,uint32(b)+755)=uint8(by)
aq=12
bz=int32(uint32(f)>>(uint(aq)%32))&d|c
*_u8(a,uint32(b)+754)=uint8(bz)
ar=15
bA=int32(uint32(f)>>(uint(ar)%32))&d|c
*_u8(a,uint32(b)+753)=uint8(bA)
as=18
bB=int32(uint32(f)>>(uint(as)%32))&d|c
*_u8(a,uint32(b)+752)=uint8(bB)
at=21
bC=int32(uint32(f)>>(uint(at)%32))&d|c
*_u8(a,uint32(b)+751)=uint8(bC)
au=24
bD=int32(uint32(f)>>(uint(au)%32))&d|c
*_u8(a,uint32(b)+750)=uint8(bD)
av=27
bE=int32(uint32(f)>>(uint(av)%32))&d|c
*_u8(a,uint32(b)+749)=uint8(bE)
bF=int32(uint32(g)>>(uint(Q)%32))&d|c
*_u8(a,uint32(b)+768)=uint8(bF)
bG=int32(uint32(g)>>(uint(P)%32))&d|c
*_u8(a,uint32(b)+769)=uint8(bG)
bH=int32(uint32(g)>>(uint(ap)%32))&d|c
*_u8(a,uint32(b)+767)=uint8(bH)
bI=int32(uint32(g)>>(uint(aq)%32))&d|c
*_u8(a,uint32(b)+766)=uint8(bI)
bJ=int32(uint32(g)>>(uint(ar)%32))&d|c
*_u8(a,uint32(b)+765)=uint8(bJ)
bK=int32(uint32(g)>>(uint(as)%32))&d|c
*_u8(a,uint32(b)+764)=uint8(bK)
bL=int32(uint32(g)>>(uint(at)%32))&d|c
*_u8(a,uint32(b)+763)=uint8(bL)
bM=int32(uint32(g)>>(uint(au)%32))&d|c
*_u8(a,uint32(b)+762)=uint8(bM)
bN=int32(uint32(g)>>(uint(av)%32))&d|c
*_u8(a,uint32(b)+761)=uint8(bN)
bO=int32(uint32(g)>>(uint(ao)%32))|c
*_u8(a,uint32(b)+760)=uint8(bO)
bP=int32(*_u8(a,uint32(l0)+112))
*_u8(a,uint32(b)+780)=uint8(bP)
p= *_i32(a,uint32(l0)+108)
if p==0{goto i
}
q=b+781
r=p+20
R=99
if(q^r)&3!=0{goto n
}
if r&3==0{goto o
}
aw=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(q))=uint8(aw)
if aw==0{goto p
}
S=b+782
ax=98
D=p+21
if D&3==0{j=S
i=D
k=ax
x=1
goto d
}
ay=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(S))=uint8(ay)
if ay==0{s=S
t=D
u=ax
goto c
}
T=b+783
az=97
E=p+22
if E&3==0{j=T
i=E
k=az
x=1
goto d
}
aA=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(T))=uint8(aA)
if aA==0{s=T
t=E
u=az
goto c
}
U=b+784
aB=96
F=p+23
if F&3==0{j=U
i=F
k=aB
x=1
goto d
}
aC=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(U))=uint8(aC)
if aC==0{s=U
t=F
u=aB
goto c
}
j=b+785
i=p+24
k=95
x=1
d:if x==0{B=j
K=i
goto g
}
bQ=int32(*_u8(a,uint32(i)))
if bQ==0{y=j
z=i
A=k
goto h
}
if uint32(k)<4{y=j
z=i
A=k
goto h
}
G=j
H=i
V=k
q:W= *_i32(a,uint32(H))
aD= -2139062144
if(16843008-W|W)&aD!=aD{s=G
t=H
u=V
goto c
}
*_i32(a,uint32(G))=W
X=4
aE=G+X
aF=H+X
Y=V-X
if 3<uint32(Y){G=aE
H=aF
V=Y
goto q
}
y=aE
z=aF
A=Y
h:if A==0{B=y
K=z
goto g
}
s=y
t=z
u=A
c:I=s
J=t
aG=u
r:aH=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(I))=uint8(aH)
if aH==0{B=I
K=J
goto g
}
Z=1
aI=I+Z
aJ=J+Z
aK=aG-Z
if aK!=0{I=aI
J=aJ
aG=aK
goto r
}
B=aI
K=aJ
g:bR=0
*_u8(a,uint32(B))=uint8(bR)
bS=Fn37997(m,K)
a=m.M
if uint32(bS+(B-q))<100{goto i
}
aL=2
aM= *_i32(a,uint32(l1)+12)
if aM==0{e=aL
goto a
}
bT= *_i32(a,uint32(l0)+104)
bU= *_i32(a,uint32(bT))
bV= *_i32(a,uint32(l0)+108)
aN=20
*_i32(a,uint32(b)+100)=bV+aN
*_i32(a,uint32(b)+96)=bU+aN
bW=Fn13850(m,aM,4096,8525366,b+96)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
e=aL
a:m.G0=b+1136
return e
l:bc= *_i32(a,uint32(l0)+92)
if bc!=0{e=ac
goto a
}
bd= *_i32(a,uint32(l0)+96)
e=base.B2i32(bd==0)
goto a
b:return 0
m:if 257<=uint32(v){goto s
}
w=v
t:ai=w+l
aj=int32(*_u8(a,uint32(ai-81)))
if aj==0{goto u
}
if aj!=47{goto v
}
N=w-101
if N<156{goto w
}
u:ak=2
al= *_i32(a,uint32(l1)+12)
if al==0{e=ak
goto a
}
bl= *_i32(a,uint32(l0)+104)
bm= *_i32(a,uint32(bl))
am=20
*_i32(a,uint32(b)+20)=l+am
*_i32(a,uint32(b)+16)=bm+am
bn=Fn13850(m,al,4096,8526109,b+16)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
e=ak
goto a
s:af=2
ag= *_i32(a,uint32(l1)+12)
if ag==0{e=af
goto a
}
bh= *_i32(a,uint32(l0)+104)
bi= *_i32(a,uint32(bh))
ah=20
*_i32(a,uint32(b)+4)=l+ah
*_i32(a,uint32(b))=bi+ah
bj=Fn13850(m,ag,4096,8526109,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
e=af
goto a
w:if N!=0{goto x
}
y:bp= *_i32(a,uint32(l)+16)
an=bp-w+100
if an==0{goto f
}
base.MemoryCopy(m,b+624,ai-80,an)
goto f
v:w=w+1
goto t
x:base.MemoryCopy(m,b+969,l+20,N)
goto y
i:bY=12336
*_u16(a,uint32(b)+887)=uint16(bY)
*_i64(a,uint32(b)+772)=2314885530818453536
aO=0
bZ=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
*_u8(a,uint32(b)+885)=uint8(bZ)
b0= *(*int32)(unsafe.Add(a,_consts[23]))
*_i32(a,uint32(b)+881)=b0
aP=b+772
aa=aO
aQ=aO
z:L=b+624+aa
b1=int32(*_u8(a,uint32(L)))
b2=int32(*_u8(a,uint32(L+1)))
b3=int32(*_u8(a,uint32(L+2)))
b4=int32(*_u8(a,uint32(L+3)))
h=aQ+b1+b2+b3+b4
aR=aa+4
if aR!=512{aa=aR
aQ=h
goto z
}
*_i32(a,uint32(l0)+12)=h
n=7
o=48
b5=h&n|o
*_u8(a,uint32(b)+778)=uint8(b5)
b6=int32(uint32(h)>>3)&n|o
*_u8(a,uint32(b)+777)=uint8(b6)
b7=int32(uint32(h)>>6)&n|o
*_u8(a,uint32(b)+776)=uint8(b7)
b8=int32(uint32(h)>>9)&n|o
*_u8(a,uint32(b)+775)=uint8(b8)
b9=int32(uint32(h)>>12)&n|o
*_u8(a,uint32(b)+774)=uint8(b9)
ca=int32(uint32(h)>>15)&n|o
*_u8(a,uint32(b)+773)=uint8(ca)
cb=int32(uint32(h)>>18)&n|o
*_u8(a,uint32(b)+772)=uint8(cb)
if 2097152<=uint32(h){goto A
}
ch= *_i32(a,uint32(l1)+4)
c0= *_i64(a,uint32(ch)+120)
*_i64(a,uint32(l0)+72)=c0
ci= *_i32(a,uint32(l1)+4)
cj=Fn11217(m,ci,b+624,512)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
if cj!=512{goto B
}
cq= *_i32(a,uint32(l1)+4)
c1= *_i64(a,uint32(cq)+120)
cr= *_i32(a,uint32(l0))
if cr!=0{goto C
}
D:a6= *_i32(a,uint32(l0)+88)
a7= *_i32(a,uint32(l0)+92)
if a7==0{goto E
}
switch a6{case 0:goto F
case 1:goto G
default:}
E:cU=int32(*_u16(a,uint32(l0)+122))
cV=cU&65533
*_u16(a,uint32(l0)+122)=uint16(cV)
if a6!=2{goto e
}
ab= *_i32(a,uint32(l0)+80)
a8= *_i32(a,uint32(l0)+104)
cW= *_i32(a,uint32(a8)+220)
if ab==cW{goto e
}
cX= *_i32(a,uint32(a8)+224)
if ab==cX{goto e
}
if a7==0{goto H
}
j: *_i32(a,uint32(l0)+80)=0
e:a9=0
*_i32(a,uint32(l0)+88)=a9
ba=c1&4294967295
*_i64(a,uint32(l0)+64)=ba
*_i64(a,uint32(l0)+56)=ba
e=a9
goto a
n:y=q
z=r
A=R
goto h
o:j=q
i=r
k=R
x=1
goto d
p:s=q
t=r
u=R
goto c
A:aS=926365495
*_i32(a,uint32(aP)+3)=aS
*_i32(a,uint32(aP))=aS
aT=2
aU= *_i32(a,uint32(l1)+12)
if aU==0{e=aT
goto a
}
cc= *_i32(a,uint32(l0)+104)
cd= *_i32(a,uint32(cc))
ce= *_i32(a,uint32(l0)+48)
aV=20
*_i32(a,uint32(b)+84)=ce+aV
*_i32(a,uint32(b)+80)=cd+aV
cf=Fn13850(m,aU,4096,8526194,b+80)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
e=aT
goto a
B:aW=2
aX= *_i32(a,uint32(l1)+12)
if aX==0{e=aW
goto a
}
cl= *_i32(a,uint32(l0)+104)
cm= *_i32(a,uint32(cl))
cn= *_i32(a,uint32(l0)+48)
aY=20
*_i32(a,uint32(b)+68)=cn+aY
*_i32(a,uint32(b)+64)=cm+aY
co=Fn13850(m,aX,4096,8760670,b- -64)
a=m.M
cp=m.ExcPending
if cp!=0{goto b
}
e=aW
goto a
C:C=2
cs= *_i32(a,uint32(l1)+12)
ct=Fn5897(m,l0,cs,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto b
}
if ct== -1{e=C
goto a
}
aZ=0
cv=Fn5888(m,l0,aZ,aZ)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
if cv== -1{goto I
}
cC=Fn5886(m,l0,0)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
cE= *_i32(a,uint32(l1)+4)
cF= *_i32(a,uint32(l0))
cG=Fn11230(m,cC,cE,cF,0)
a=m.M
cH=m.ExcPending
if cH!=0{goto b
}
if cG!=0{goto J
}
a4=b+112
base.MemoryFill(m,a4,int32(0),int32(512))
cN= *_i32(a,uint32(l1)+4)
a5= *_i32(a,uint32(l0))
cO=Fn11217(m,cN,a4,(a5+511)&-512-a5)
a=m.M
cP=m.ExcPending
if cP!=0{goto b
}
goto D
I:a0= *_i32(a,uint32(l1)+12)
if a0==0{e=C
goto a
}
cx= *_i32(a,uint32(l0)+104)
cy= *_i32(a,uint32(cx))
cz= *_i32(a,uint32(l0)+48)
a1=20
*_i32(a,uint32(b)+36)=cz+a1
*_i32(a,uint32(b)+32)=cy+a1
cA=Fn13850(m,a0,4096,9061624,b+32)
a=m.M
cB=m.ExcPending
if cB!=0{goto b
}
e=C
goto a
J:a2= *_i32(a,uint32(l1)+12)
if a2==0{e=C
goto a
}
cI= *_i32(a,uint32(l0)+104)
cJ= *_i32(a,uint32(cI))
cK= *_i32(a,uint32(l0)+48)
a3=20
*_i32(a,uint32(b)+52)=cK+a3
*_i32(a,uint32(b)+48)=cJ+a3
cL=Fn13850(m,a2,4096,8760751,b+48)
a=m.M
cM=m.ExcPending
if cM!=0{goto b
}
e=C
goto a
k:cS=int32(*_u16(a,uint32(l0)+122))
cT=cS&65533
*_u16(a,uint32(l0)+122)=uint16(cT)
goto e
G:cR=0
*_u8(a,uint32(l1)+9)=uint8(cR)
goto k
F:cQ=0
*_u8(a,uint32(l1)+8)=uint8(cQ)
goto k
H:cY=Fn11207(m,ab,3)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto b
}
goto j
goto j
}
func Fn6463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,cL,b,aW,cM,E,cN,cO,aX,aY,cP,aZ,a0,cQ,t,a1 int32
var a2,a3,z,A,B,C,cR,cS,u,cT,a4,cU,a5,cV,a6,a7 int32
var p,n,o,cW,cX,q,a8,a9,ba,F,bb,G,H,bc,cY,bd int32
var cZ,be,I,bf,J,c0,c1,c2,K,L,bg,N,O,bh,c3,bi int32
var c4,bj,P,bk,Q,c5,R,S,bl,T,U,bm,c6,bn,c7,bo int32
var V,bp,W,c8,c9,da,db,dc,X,bq,br,Y,Z,bs,dd,bt int32
var de,bu,aa,bv,ab,df,ac,bw,bx,ad,ae,by,dg,bz,dh,bA int32
var af,bB,ag,di,dj,dk,bC,bD,bE,ah,ai,bF,dl,bG,dm,bH int32
var aj,bI,ak,dn,v,do,dp,dq,dr,al,ds,am,bJ,bK,bL,an int32
var ao,bM,dt,bN,du,bO,ap,bP,aq,bQ,dv,ar,as,bR,bS,at int32
var au,bT,dw,bU,dx,bV,av,bW,aw,bX,dy,ax,ay,bY,bZ,az int32
var aA,b0,dz,b1,dA,b2,aB,b3,aC,b4,dB,aD,aE,b5,b6,aF int32
var aG,b7,dC,b8,dD,b9,aH,ca,aI,cb,dE,cc,cd,ce,cf,cg int32
var aJ,aK,ch,dF,ci,dG,cj,aL,ck,aM,cl,dH,dI,e,f,cm int32
var cn,co,aN,cp,dJ,cq,cr,aO,aP,aQ,aR,r,D,cs,ct,cu int32
var cv,cw,dK,dL,dM,dN,dO,dP,cx,dQ,dR,w,cy,cz,dS,dT int32
var cA,dU,dV,dW,dX,dY,dZ,d0,d1,d2,d3,d4,d5,d6,cB,d7 int32
var cC,d8,d9,ea,aS int32
var aT,cD,cE,i,j,k,l,cF,cG,cH,cI,d,g,h,c,cJ int64
var aU,x,y,aV,eb int64
var ec,ed,cK float64
s=0
aT=0
cL=m.G0
b=cL-80
m.G0=b
*_i32(a,uint32(b)+64)=s
*_i64(a,uint32(b)+56)=aT
aW= *_i32(a,uint32(l0)+28)
if uint32(aW-5)<=4294967293{goto z
}
E=l0+48
cN=int32(*_u8(a,uint32(l0)+56))
if cN==6{goto A
}
aX=1
aY=Fn11520(m,E,aX)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if aY!=0{aZ=aY
goto g
}
z=E
A=9
B=4
C=aX
d:Fn11503(m,A,C,0,B,z)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
aS= -1
h:m.G0=b+80
return aS
e:cT= *_i32(a,uint32(t)+24)
if cT==0{goto B
}
cD= -1
if u==0{goto i
}
a5= *_i32(a,uint32(u)+20)
if a5==0{goto i
}
cV= *_i32(a,uint32(u)+16)
cE= -1
a6=0
a7=a5
p=s
i=aT
j=cE
k=cE
n=s
o=cV
l=cD
C:cW=int32(*_u8(a,uint32(u)+8))
if cW&4!=0{goto D
}
cX= *_i32(a,uint32(o)+24)
q=cX
a8=o+32
E:a9=int32(*_u8(a,uint32(o)+8))
if a9==0{e=p
d=i
g=j
h=k
f=n
c=l
goto b
}
if q!=0{goto F
}
if a9!=6{e=p
d=i
g=j
h=k
f=n
c=l
goto b
}
am= *_i32(a,uint32(o))
bJ= *_i32(a,uint32(am)+16)
if bJ==6{goto G
}
ar=bJ
as=am
H:if ar==4{goto I
}
ax=ar
ay=as
J:if ax==7{goto K
}
aD=ax
aE=ay
L:if aD==2{goto M
}
cc=aE
cd=aD
N:if cd!=3{e=p
d=i
g=j
h=k
f=n
c=l
goto b
}
ce=3
cf=cc+20
cg=9249507
if cf==cg{goto O
}
aJ=cf
aK=cg
ch=ce
P:dF=int32(*_u8(a,uint32(aJ)))
ci=int32(*_u8(a,uint32(dF)+uint32(_consts[24])))
dG=int32(*_u8(a,uint32(aK)))
cj=int32(*_u8(a,uint32(dG)+uint32(_consts[24])))
if ci==cj{goto Q
}
aM=ci-cj
j:if aM!=0{goto R
}
cl=ce
S:e=p
d=i
g=j
h=k
f=cl
c=l
b:cm=a7-1
if cm!=0{a6=q
a7=cm
p=e
i=d
j=g
k=h
n=f
o=a8
l=c
goto C
}
cn=2
co=base.B2i32(0<=c)
if 0<=c{goto T
}
aN=cn
U:cp=1
if base.I32_wrap_i64(d)&cp==0{goto V
}
dJ= *_i32(a,uint32(t)+24)
aO=cp
aP=aN
aQ=dJ+2
aR=co
r=e
aU=d
x=g
y=h
D=f
aV=c
k:cs=base.I32_wrap_i64(int64(uint64(aU)>>8))
ct=0
if r!=0{goto W
}
cu=ct
X:if 0<y{goto Y
}
cv=0
Z:if 0<x{goto aa
}
cw=0
ab:Fn6483(m,b+56,cs&255+(aP|base.B2i32(D!=ct))+aQ+cu+cv+cw,9319187,4)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn6526(m,b+56,aZ,l1,l4)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
if aR!=0{goto ac
}
ad:if aO!=0{goto ae
}
Fn6484(m,b+56,9407779,4)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn6464(m,b+56,t)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
l:Fn6523(m,b+56,l0+80,l1)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if cs&1!=0{goto af
}
ag:switch D{case 0:goto f
default:case 2:goto ah
case 3:goto ai
}
Fn6484(m,b+56,9190283,7)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
f:if 0<=y{goto aj
}
ak:if r!=0{goto al
}
am:if 0<=x{goto an
}
ao:if r==0{goto c
}
cB= *_i32(a,uint32(r)+4)
if cB&64!=0{goto c
}
d7= *_i32(a,uint32(r))
cC=d7-1
*_i32(a,uint32(r))=cC
if cC!=0{goto c
}
if cB&128!=0{goto ap
}
Fn11415(m,r)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
c:d9= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l2))=d9
ea= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l3))=ea
aS=0
goto h
aq:cS= *_i32(a,uint32(a1))
u=cS
goto e
z:Fn11502(m,3,4)
a=m.M
cM=m.ExcPending
if cM==0{z=s
A=1
B=0
C=s
goto d
}
a:return 0
g:a0=9
cQ=int32(*_u8(a,uint32(l0)+72))
if cQ!=7{goto ar
}
t= *_i32(a,uint32(l0)+64)
if aW==3{u=s
goto e
}
a1=l0+96
a2=7
a3=int32(*_u8(a,uint32(l0)+104))
if a3==a2{goto aq
}
if a3==1{u=s
goto e
}
z=a1
A=a0
B=a2
C=4
goto d
A:cO= *_i32(a,uint32(E))
aZ=cO
goto g
ar:z=l0- -64
A=a0
B=6
C=2
goto d
B:a4=0
Fn10898(m,a4,2,9050752,a4)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
aS= -1
goto h
i:cq=0
cr=2
cJ= -1
aO=cq
aP=cr
aQ=cr
aR=cq
r=s
aU=aT
x=cJ
y=cJ
D=s
aV=cD
goto k
D:q=a6
a8=o+16
goto E
as:e=p
d=i& -256
g=j
h=k
f=n
c=l
goto b
at:e=p
d=i|1
g=j
h=k
f=n
c=l
goto b
au:dH=Fn13668(m,o)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH!=0{goto av
}
cI=0
aw:e=p
d=i&-65281|cI
g=j
h=k
f=n
c=l
goto b
F:ba= *_i32(a,uint32(q)+16)
if ba==6{goto ax
}
K=ba
ay:if K==1{goto az
}
R=K
aA:if R!=2{X=R
goto m
}
S=q+20
bl=9286535
if S==bl{goto aB
}
T=S
U=bl
bm=2
aC:c6=int32(*_u8(a,uint32(T)))
bn=int32(*_u8(a,uint32(c6)+uint32(_consts[24])))
c7=int32(*_u8(a,uint32(U)))
bo=int32(*_u8(a,uint32(c7)+uint32(_consts[24])))
if bn==bo{goto aD
}
W=bn-bo
n:if W!=0{goto aE
}
c8=int32(*_u8(a,uint32(o)+8))
if c8!=4{goto o
}
cG= *_i64(a,uint32(o))
if cG<=0{goto o
}
e=p
d=i
g=j
h=cG
f=n
c=l
goto b
ax:F=q+20
bb=9307640
if F==bb{goto aF
}
G=F
H=bb
bc=6
aG:cY=int32(*_u8(a,uint32(G)))
bd=int32(*_u8(a,uint32(cY)+uint32(_consts[24])))
cZ=int32(*_u8(a,uint32(H)))
be=int32(*_u8(a,uint32(cZ)+uint32(_consts[24])))
if bd==be{goto aH
}
J=bd-be
p:if J==0{goto aI
}
c2= *_i32(a,uint32(q)+16)
K=c2
goto ay
aF:J=0
goto p
aJ:J=0
goto p
aH:I=1
bf=bc-I
if bf!=0{G=G+I
H=H+I
bc=bf
goto aG
}
goto aJ
aI:c0=int32(*_u8(a,uint32(o)+8))
if c0!=4{goto aK
}
cF= *_i64(a,uint32(o))
if!(cF<=0){e=p
d=i
g=j
h=k
f=n
c=cF
goto b
}
aK: *_i64(a,uint32(b)+8)=1
*_i32(a,uint32(b))=F
Fn10898(m,0,2,9012640,b)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
e=p
d=i
g=j
h=k
f=n
c=l
goto b
m:if X==3{goto aL
}
ac=X
aM:if ac==6{goto aN
}
bC=ac
aO:if bC!=7{e=p
d=i
g=j
h=k
f=n
c=l
goto b
}
bD=q+20
bE=9223652
if bD==bE{goto aP
}
ah=bD
ai=bE
bF=7
aQ:dl=int32(*_u8(a,uint32(ah)))
bG=int32(*_u8(a,uint32(dl)+uint32(_consts[24])))
dm=int32(*_u8(a,uint32(ai)))
bH=int32(*_u8(a,uint32(dm)+uint32(_consts[24])))
if bG==bH{goto aR
}
ak=bG-bH
q:if ak!=0{e=p
d=i
g=j
h=k
f=n
c=l
goto b
}
dn=int32(*_u8(a,uint32(o)+8))
switch dn-6{case 0:goto aS
case 1:goto aT
default:}
al=0
Fn10898(m,al,2,8422507,al)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
e=al
d=i
g=j
h=k
f=n
c=l
goto b
aE:dc= *_i32(a,uint32(q)+16)
X=dc
goto m
o: *_i64(a,uint32(b)+40)=1
*_i32(a,uint32(b)+32)=S
Fn10898(m,0,2,9012640,b+32)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
e=p
d=i
g=j
h=k
f=n
c=l
goto b
aU:c9=int32(*_u8(a,uint32(o)+8))
if c9!=4{goto r
}
cH= *_i64(a,uint32(o))
if cH<=0{goto r
}
e=p
d=i
g=cH
h=k
f=n
c=l
goto b
az:L=q+20
bg=9255886
if L==bg{goto aV
}
N=L
O=bg
bh=1
aW:c3=int32(*_u8(a,uint32(N)))
bi=int32(*_u8(a,uint32(c3)+uint32(_consts[24])))
c4=int32(*_u8(a,uint32(O)))
bj=int32(*_u8(a,uint32(c4)+uint32(_consts[24])))
if bi==bj{goto aX
}
Q=bi-bj
s:if Q==0{goto aU
}
c5= *_i32(a,uint32(q)+16)
R=c5
goto aA
aV:Q=0
goto s
aY:Q=0
goto s
aX:P=1
bk=bh-P
if bk!=0{N=N+P
O=O+P
bh=bk
goto aW
}
goto aY
aB:W=0
goto n
aZ:W=0
goto n
aD:V=1
bp=bm-V
if bp!=0{T=T+V
U=U+V
bm=bp
goto aC
}
goto aZ
r: *_i64(a,uint32(b)+24)=1
*_i32(a,uint32(b)+16)=L
Fn10898(m,0,2,9012640,b+16)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
e=p
d=i
g=j
h=k
f=n
c=l
goto b
aL:bq=q+20
br=9222771
if bq==br{goto a0
}
Y=bq
Z=br
bs=3
a1:dd=int32(*_u8(a,uint32(Y)))
bt=int32(*_u8(a,uint32(dd)+uint32(_consts[24])))
de=int32(*_u8(a,uint32(Z)))
bu=int32(*_u8(a,uint32(de)+uint32(_consts[24])))
if bt==bu{goto a2
}
ab=bt-bu
t:if ab==0{goto au
}
df= *_i32(a,uint32(q)+16)
ac=df
goto aM
a0:ab=0
goto t
a3:ab=0
goto t
a2:aa=1
bv=bs-aa
if bv!=0{Y=Y+aa
Z=Z+aa
bs=bv
goto a1
}
goto a3
aN:bw=q+20
bx=9216005
if bw==bx{goto a4
}
ad=bw
ae=bx
by=6
a5:dg=int32(*_u8(a,uint32(ad)))
bz=int32(*_u8(a,uint32(dg)+uint32(_consts[24])))
dh=int32(*_u8(a,uint32(ae)))
bA=int32(*_u8(a,uint32(dh)+uint32(_consts[24])))
if bz==bA{goto a6
}
ag=bz-bA
u:if ag==0{goto a7
}
dk= *_i32(a,uint32(q)+16)
bC=dk
goto aO
a4:ag=0
goto u
a8:ag=0
goto u
a6:af=1
bB=by-af
if bB!=0{ad=ad+af
ae=ae+af
by=bB
goto a5
}
goto a8
a7:di=Fn13668(m,o)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
e=p
d=base.I64_extend_i32_u(di)|i&-256
g=j
h=k
f=n
c=l
goto b
aP:ak=0
goto q
a9:ak=0
goto q
aR:aj=1
bI=bF-aj
if bI!=0{ah=ah+aj
ai=ai+aj
bF=bI
goto aQ
}
goto a9
aT: *_i64(a,uint32(b)+72)=0
Fn3654(m,b+72,o,1)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
dr= *_i32(a,uint32(b)+72)
e=dr
d=i
g=j
h=k
f=n
c=l
goto b
aS:v= *_i32(a,uint32(o))
do=int32(*_u8(a,uint32(v)+4))
if do&64!=0{e=v
d=i
g=j
h=k
f=n
c=l
goto b
}
dp= *_i32(a,uint32(v))
*_i32(a,uint32(v))=dp+1
e=v
d=i
g=j
h=k
f=n
c=l
goto b
G:bK=am+20
bL=9216005
if bK==bL{goto ba
}
an=bK
ao=bL
bM=6
bb:dt=int32(*_u8(a,uint32(an)))
bN=int32(*_u8(a,uint32(dt)+uint32(_consts[24])))
du=int32(*_u8(a,uint32(ao)))
bO=int32(*_u8(a,uint32(du)+uint32(_consts[24])))
if bN==bO{goto bc
}
aq=bN-bO
v:if aq==0{goto at
}
bQ= *_i32(a,uint32(o))
dv= *_i32(a,uint32(bQ)+16)
ar=dv
as=bQ
goto H
ba:aq=0
goto v
bd:aq=0
goto v
bc:ap=1
bP=bM-ap
if bP!=0{an=an+ap
ao=ao+ap
bM=bP
goto bb
}
goto bd
I:bR=as+20
bS=9407779
if bR==bS{goto be
}
at=bR
au=bS
bT=4
bf:dw=int32(*_u8(a,uint32(at)))
bU=int32(*_u8(a,uint32(dw)+uint32(_consts[24])))
dx=int32(*_u8(a,uint32(au)))
bV=int32(*_u8(a,uint32(dx)+uint32(_consts[24])))
if bU==bV{goto bg
}
aw=bU-bV
w:if aw==0{goto as
}
bX= *_i32(a,uint32(o))
dy= *_i32(a,uint32(bX)+16)
ax=dy
ay=bX
goto J
be:aw=0
goto w
bh:aw=0
goto w
bg:av=1
bW=bT-av
if bW!=0{at=at+av
au=au+av
bT=bW
goto bf
}
goto bh
K:bY=ay+20
bZ=9190283
if bY==bZ{goto bi
}
az=bY
aA=bZ
b0=7
bj:dz=int32(*_u8(a,uint32(az)))
b1=int32(*_u8(a,uint32(dz)+uint32(_consts[24])))
dA=int32(*_u8(a,uint32(aA)))
b2=int32(*_u8(a,uint32(dA)+uint32(_consts[24])))
if b1==b2{goto bk
}
aC=b1-b2
x:if aC==0{goto bl
}
b4= *_i32(a,uint32(o))
dB= *_i32(a,uint32(b4)+16)
aD=dB
aE=b4
goto L
bi:aC=0
goto x
bm:aC=0
goto x
bk:aB=1
b3=b0-aB
if b3!=0{az=az+aB
aA=aA+aB
b0=b3
goto bj
}
goto bm
bl:e=p
d=i
g=j
h=k
f=1
c=l
goto b
M:b5=aE+20
b6=9366963
if b5==b6{goto bn
}
aF=b5
aG=b6
b7=2
bo:dC=int32(*_u8(a,uint32(aF)))
b8=int32(*_u8(a,uint32(dC)+uint32(_consts[24])))
dD=int32(*_u8(a,uint32(aG)))
b9=int32(*_u8(a,uint32(dD)+uint32(_consts[24])))
if b8==b9{goto bp
}
aI=b8-b9
y:if aI==0{goto bq
}
cb= *_i32(a,uint32(o))
dE= *_i32(a,uint32(cb)+16)
cc=cb
cd=dE
goto N
bn:aI=0
goto y
br:aI=0
goto y
bp:aH=1
ca=b7-aH
if ca!=0{aF=aF+aH
aG=aG+aH
b7=ca
goto bo
}
goto br
bq:e=p
d=i
g=j
h=k
f=2
c=l
goto b
O:aM=0
goto j
bs:aM=0
goto j
Q:aL=1
ck=ch-aL
if ck!=0{aJ=aJ+aL
aK=aK+aL
ch=ck
goto P
}
goto bs
R:cl=n
goto S
av:cI=256
goto aw
T:aN=4
goto U
V:aO=0
aP=aN
aQ=cn
aR=co
r=e
aU=d
x=g
y=h
D=f
aV=c
goto k
W:cu=2
goto X
Y:cv=2
goto Z
aa:cw=2
goto ab
ac:Fn6484(m,b+56,9307640,6)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
Fn6521(m,b+56,aV)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
goto ad
ae:Fn6484(m,b+56,9216005,6)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
eb=int64(*_u32(a,uint32(t)+24))
Fn6521(m,b+56,eb)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
cx= *_i32(a,uint32(t)+20)
if cx==0{goto l
}
dQ= *_i32(a,uint32(t)+8)
dR= *_i32(a,uint32(t)+16)
w=dR
cy=cx
bt:cz=int32(*_u8(a,uint32(w+8)))
if cz!=5{goto bu
}
ed= *_f64(a,uint32(w))
cK=ed
bv:Fn6519(m,b+56,cK)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bw:cA=cy-1
if cA!=0{w=w+(32-dQ<<2&16)
cy=cA
goto bt
}
goto l
bu:if cz==0{goto bw
}
ec=Fn13654(m,w)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
cK=ec
goto bv
af:Fn6484(m,b+56,9222771,3)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto ag
ai:Fn6484(m,b+56,9249507,3)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
goto f
ah:Fn6484(m,b+56,9366963,2)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
goto f
aj:Fn6484(m,b+56,9286535,2)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Fn6521(m,b+56,y)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto ak
al:Fn6484(m,b+56,9223652,7)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn6524(m,b+56,r)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
goto am
an:Fn6484(m,b+56,9255886,1)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
Fn6521(m,b+56,x)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
goto ao
ap:Fn38023(m,r)
a=m.M
goto c
}
func Fn10584(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var A,al,am,d,b,B,C,D,an,ao,ap,E,aq,ar,as,s int32
var l,at,au,av,aw,ax,ay,az,aA,aB,aC,F,aD,G,n,aE int32
var o,aF,aG,aH,aI,aJ,aK,aL,aM,p,t,aN,H,aO,aP,aQ int32
var aR,aS,aT,u,v,aU,I,J,aV,aW,K,aX,L,aY,aZ,a0 int32
var g,w,a1,a2,N,a3,a4,a5,a6,a7,a8,a9,ba,O,bb,P int32
var bc,Q,R,bd,be,j,bf,bg,bh,bi,S,T,bj,bk,U,bl int32
var bm,bn,bo,bp,bq,V,br,bs,bt,bu,bv,bw,bx,by,bz,bA int32
var W,bB,bC,bD,bE,bF,bG,X,bH,bI,bJ,Y,bK,bL,bM,Z int32
var bN,bO,bP,aa,bQ,bR,bS,bT,bU,bV,bW,ab,c,ac,x,ad int32
var e,ae,y,af,bX,z,bY,ag,bZ,h,i,b0,b1,b2,ah,b3 int32
var b4,ai,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,k,aj,q,cf int32
var r,cg,ak,f int32
var ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu int64
_,_,_,_,_,_=av,aI,aS,bj,bz,b3
A=0
al=m.G0
am=m.G4
if al-am<65536{goto r
}
d=m.G0
b=d+ -64
m.G0=b
B=0
*_u8(a,uint32(b)+63)=uint8(B)
*_u8(a,uint32(b)+62)=uint8(B)
C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(l0)+136)
an= *_i32(a,uint32(D)+556)
ao= *_i32(a,uint32(an))
m.T0[ao].(func(*base.Module,int32))(m,D)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
E= *_i32(a,uint32(l0)+88)
aq= *_i32(a,uint32(E)+24)
ar= *_i32(a,uint32(aq)+4)
m.T0[ar].(func(*base.Module,int32))(m,E)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
s= *_i32(a,uint32(l1))
l=l0+700
at= *_i32(a,uint32(l0)+704)
au= *_i32(a,uint32(at))
av=m.T0[au].(func(*base.Module,int32)int32)(m,l)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l0)+704)
ay= *_i32(a,uint32(ax))
az=m.T0[ay].(func(*base.Module,int32)int32)(m,l)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto s
}
*_i32(a,uint32(b)+52)= -1073741824
aQ= *_i32(a,uint32(l0)+864)
aR= *_i32(a,uint32(aQ)+144)
aS=m.T0[aR].(func(*base.Module,int32,int32,int32)int32)(m,l0,210,d+-12)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
u=A
v=A
g:if s!=0{goto t
}
u: *_i32(a,uint32(l1)+4)=9
I=8454998
*_i32(a,uint32(l1))=I
J=I
v:aV= *_i32(a,uint32(l2))
if aV==0{goto w
}
x:aW= *_i32(a,uint32(l3))
if aW==0{goto y
}
z:K= *_i32(a,uint32(l4))
if K!=0{goto A
}
B: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=9844351
L=l7
C:aY= *_i32(a,uint32(l0)+864)
aZ= *_i32(a,uint32(aY)+252)
cj= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+40)=cj
m.T0[aZ].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,d+-12,l0,d+-24,l6,l5,d+-1,d+-2)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
g= *_i32(a,uint32(b)+52)
w= *_i32(a,uint32(b)+56)
a1= *_i32(a,uint32(l0)+864)
a2= *_i32(a,uint32(a1)+228)
N=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,l0,L)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+56)=w
*_i32(a,uint32(b)+52)=g
a4= *_i32(a,uint32(l0)+864)
a5= *_i32(a,uint32(a4)+232)
a6=m.T0[a5].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,d+-12,l2,l3,l4,N)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=1{goto D
}
h=g
i=base.B2i32(g==0)
c:b0= *_i32(a,uint32(l0)+136)
b1= *_i32(a,uint32(b0)+520)
if b1==0{goto E
}
F:if i==0{goto G
}
H:cc= *_i32(a,uint32(l0)+864)
cd= *_i32(a,uint32(cc)+148)
m.T0[cd].(func(*base.Module,int32))(m,l0)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
k=1
aj=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if aj!=k{goto d
}
q= *(*int32)(unsafe.Add(a,_consts[26]))
if q==0{goto d
}
cf= *_i32(a,uint32(q))
if cf==51{goto d
}
cr= *_i64(a,uint32(q)+416)
*_i64(a,uint32(q)+416)=cr+1
d:if aj==0{f=k
goto b
}
r= *_i32(a,uint32(l0)+788)
if r==0{f=k
goto b
}
cg= *_i32(a,uint32(r))
if cg==51{f=k
goto b
}
cs= *_i64(a,uint32(r)+416)
*_i64(a,uint32(r)+416)=cs+1
f=k
b:m.G0=b- -64
return f
r:base.Wasm_trap_unreachable()
for{}
a:return 0
s:aB= *_i32(a,uint32(l0)+704)
aC= *_i32(a,uint32(aB))
F=m.T0[aC].(func(*base.Module,int32)int32)(m,l)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if uint32(F)<=5{goto I
}
J:aK= *_i32(a,uint32(l0)+864)
aL= *_i32(a,uint32(aK)+148)
m.T0[aL].(func(*base.Module,int32))(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
p= *_i32(a,uint32(C)+8)
t=int32(*_u8(a,uint32(p)+4))
if t==1{goto K
}
L:H=base.B2i32(uint32(F)<6)
aO=int32(*_u8(a,uint32(p)+5))
if aO!=1{u=t
v=H
goto g
}
aP=0
*_u8(a,uint32(p)+5)=uint8(aP)
u=t
v=H
goto g
I:G=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if G!=1{goto e
}
n= *(*int32)(unsafe.Add(a,_consts[26]))
if n==0{goto e
}
aE= *_i32(a,uint32(n))
if aE==58{goto e
}
ch= *_i64(a,uint32(n)+472)
*_i64(a,uint32(n)+472)=ch+1
e:if G==0{goto f
}
o= *_i32(a,uint32(l0)+788)
if o==0{goto f
}
aF= *_i32(a,uint32(o))
if aF==58{goto f
}
ci= *_i64(a,uint32(o)+472)
*_i64(a,uint32(o)+472)=ci+1
f:aG= *_i32(a,uint32(l0)+864)
aH= *_i32(a,uint32(aG)+180)
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto J
K:aN=0
*_u8(a,uint32(p)+4)=uint8(aN)
goto L
t:aU=int32(*_u8(a,uint32(s)))
if aU!=0{J=s
goto v
}
goto u
w: *_i32(a,uint32(l2)+4)=0
*_i32(a,uint32(l2))=9844351
goto x
y: *_i32(a,uint32(l3)+4)=0
*_i32(a,uint32(l3))=9844351
goto z
M:L=l7|8
goto C
A:aX=int32(*_u8(a,uint32(K)))
if aX!=0{goto M
}
goto B
h:ak= *_i32(a,uint32(e))
if ak==54{goto i
}
ct= *_i64(a,uint32(e)+440)
*_i64(a,uint32(e)+440)=ct+1
if ak!=56{goto i
}
f=0
goto b
j:aa= *_i32(a,uint32(l0)+136)
bQ= *_i32(a,uint32(aa)+556)
bR= *_i32(a,uint32(bQ))
m.T0[bR].(func(*base.Module,int32))(m,aa)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l0)+68)=8265
*_i32(a,uint32(l0)+64)=8266
*_i32(a,uint32(l0)+60)=8267
*_i32(a,uint32(l0)+56)=8268
bT= *_i32(a,uint32(l0)+864)
bU= *_i32(a,uint32(bT)+224)
bV=m.T0[bU].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==1{h=j
i=1
goto c
}
ab=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
c= *(*int32)(unsafe.Add(a,_consts[26]))
ac=0
x=ab&base.B2i32(c!=ac)
if x==ac{goto k
}
ad= *_i32(a,uint32(c))
if ad!=50{goto N
}
O:cl= *_i64(a,uint32(c)+448)
*_i64(a,uint32(c)+448)=cl+1
k:e= *_i32(a,uint32(l0)+788)
ae=0
y=ab&base.B2i32(e!=ae)
if y==ae{goto l
}
af= *_i32(a,uint32(e))
if af!=50{goto P
}
Q:cn= *_i64(a,uint32(e)+448)
*_i64(a,uint32(e)+448)=cn+1
l:if v==0{goto m
}
if x==0{goto R
}
bX= *_i32(a,uint32(c))
if bX==53{goto m
}
co= *_i64(a,uint32(c)+432)
*_i64(a,uint32(c)+432)=co+1
m:z=0
bY=int32(*_u8(a,uint32(l0)+868))
if bY==z{f=z
goto b
}
if x==0{goto n
}
ag= *_i32(a,uint32(c))
if ag!=54{goto S
}
T:cq= *_i64(a,uint32(c)+456)
*_i64(a,uint32(c)+456)=cq+1
n:if y==0{f=z
goto b
}
goto h
o:h=j
i=1
goto c
D:a8= *_i32(a,uint32(l0)+704)
a9= *_i32(a,uint32(a8)+4)
m.T0[a9].(func(*base.Module,int32,int32))(m,l,1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
O= *_i32(a,uint32(C)+8)
if u!=0{goto U
}
V:P=1
bc=int32(uint32(N)>>5)&P
*_u8(a,uint32(O)+4)=uint8(bc)
Q=int32(*_u8(a,uint32(l0)+868))
R= *_i32(a,uint32(l0)+12)
if R!=0{goto W
}
X:j=0
if g==j{h=j
i=P
goto c
}
bf= *(*int32)(unsafe.Add(a,_consts[27]))
bg=m.T0[bf].(func(*base.Module,int32,int32,int32)int32)(m,g,w,Q&1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(l0)+16)=w
*_i32(a,uint32(l0)+12)=bg
Fn11415(m,g)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l0)+76)=l5
S=int32(*_u8(a,uint32(b)+62))
T=int32(*_u8(a,uint32(b)+63))
if T!=0{goto p
}
if S&1!=0{goto p
}
*_i32(a,uint32(b)+32)=J
bj=Fn13850(m,d+-12,0,9239324,d+-32)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
U= *_i32(a,uint32(b)+52)
if U!=0{goto Y
}
V= *_i32(a,uint32(l0)+136)
br= *_i32(a,uint32(V)+556)
bs= *_i32(a,uint32(br)+4)
m.T0[bs].(func(*base.Module,int32,int32,int32,int32))(m,V,2008,9431854,8402354)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto o
U:bb=1
*_u8(a,uint32(O)+4)=uint8(bb)
goto V
W:bd= *(*int32)(unsafe.Add(a,_consts[28]))
m.T0[bd].(func(*base.Module,int32,int32))(m,R,Q&1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
goto X
p:if T!=0{goto Z
}
if S&1!=0{goto aa
}
Y=0
Fn10898(m,Y,2,9600812,Y)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
q:bL= *_i32(a,uint32(l6))
if bL!=0{goto ab
}
ac:Z= *_i32(a,uint32(l0)+136)
bN= *_i32(a,uint32(Z)+556)
bO= *_i32(a,uint32(bN)+4)
m.T0[bO].(func(*base.Module,int32,int32,int32,int32))(m,Z,2008,9431854,8402354)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
h=j
i=1
goto c
Y:bl=int32(*_u8(a,uint32(l0)+868))
bm= *(*int32)(unsafe.Add(a,_consts[29]))
bn=m.T0[bm].(func(*base.Module,int32,int32)int32)(m,U,bl)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l0)+36)=bn
bp= *_i32(a,uint32(b)+52)
Fn11415(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto j
Z:bu=int32(*_u8(a,uint32(l0)+868))
bv= *(*int32)(unsafe.Add(a,_consts[29]))
bw=m.T0[bv].(func(*base.Module,int32,int32)int32)(m,8512446,bu)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(l0)+36)=bw
goto q
aa:by= *_i32(a,uint32(l6))
*_i32(a,uint32(b)+16)=by
bz=Fn13850(m,d+-12,0,8925448,d+-48)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
W= *_i32(a,uint32(b)+52)
if W!=0{goto ad
}
X= *_i32(a,uint32(l0)+136)
bH= *_i32(a,uint32(X)+556)
bI= *_i32(a,uint32(bH)+4)
m.T0[bI].(func(*base.Module,int32,int32,int32,int32))(m,X,2008,9431854,8402354)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto o
ad:bB=int32(*_u8(a,uint32(l0)+868))
bC= *(*int32)(unsafe.Add(a,_consts[29]))
bD=m.T0[bC].(func(*base.Module,int32,int32)int32)(m,W,bB)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(l0)+36)=bD
bF= *_i32(a,uint32(b)+52)
Fn11415(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto q
ab:bM= *_i32(a,uint32(l0)+36)
if bM!=0{goto j
}
goto ac
N:ck= *_i64(a,uint32(c)+408)
*_i64(a,uint32(c)+408)=ck+1
if ad==55{goto k
}
goto O
P:cm= *_i64(a,uint32(e)+408)
*_i64(a,uint32(e)+408)=cm+1
if af==55{goto l
}
goto Q
R:bZ=int32(*_u8(a,uint32(l0)+868))
if y&bZ!=0{goto h
}
f=0
goto b
S:cp= *_i64(a,uint32(c)+440)
*_i64(a,uint32(c)+440)=cp+1
if ag==56{goto n
}
goto T
E:if i!=0{goto ae
}
ah=h
af: *_i32(a,uint32(b))=ah
b3=Fn13850(m,d+-12,0,8619892,b)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ai= *_i32(a,uint32(l0)+136)
b5= *_i32(a,uint32(b)+52)
b6= *_i32(a,uint32(ai)+556)
b7= *_i32(a,uint32(b6)+4)
m.T0[b7].(func(*base.Module,int32,int32,int32,int32))(m,ai,2002,9431854,b5)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
b9= *_i32(a,uint32(b)+52)
Fn11415(m,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
goto F
ae:b2= *_i32(a,uint32(l0)+12)
ah=b2
goto af
G:Fn11415(m,h)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto H
i:cu= *_i64(a,uint32(e)+456)
*_i64(a,uint32(e)+456)=cu+1
f=0
goto b
}
func Fn11308(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,c,q,r,R,f,am,an,ao,S,k,bt,ap,aq,ar,x int32
var G,b,H,T,g,as,at,au,U,l,bu,av,aw,ax,I,V int32
var J,W,ay,az,X,s,bv,aA,t,Y,bw,aB,aC,y,bx,aD int32
var by,aE,z,bz,aF,aG,aH,aI,A,Z,d,aa,e,ab,bA,ac int32
var bB,aJ,aK,K,bC,aL,aM,u,B,L,aN,aO,ad,N,aP,aQ int32
var aR,aS,bD,aT,ae,aU,aV,af,C,aW,n,aX,aY,O,aZ,ag int32
var a0,a1,a2,o,bE,a3,bF,a4,a5,ah,D,a6,h,a7,a8,a9 int32
var ba,E,bG,bb,bH,bc,ai,bd,aj,F,be,i,bf,bg,bh,v int32
var bI,bi,ak,bj,bk,bJ,bl,al,bm,bn,bo,bp,p,bq,br,P int32
var bK,Q,w,bL,bM,bs,bN int32
var bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ int64
j= *_i32(a,uint32(l0)+60)
c= *_i32(a,uint32(l0)+44)
q=int32(uint32(c+63)>>3)&536870904
r= *_i32(a,uint32(l1))
R= *_i32(a,uint32(r)+4)
f= *_i32(a,uint32(r))
if uint32(q)<=uint32(R-f){goto l
}
an=q+16
ao=R-r
if uint32(ao)<uint32(an){goto m
}
S=ao
n:k=Fn11462(m,S)
a=m.M
bt=m.ExcPending
if bt!=0{goto c
}
*_i32(a,uint32(k)+8)=r
*_i32(a,uint32(l1))=k
ap=k+S
*_i32(a,uint32(k)+4)=ap
aq=k+16
ar=aq+q
*_i32(a,uint32(k))=ar
x=k
G=ap
b=aq
H=ar
o:T=c<<2
g=(T+4)& -8
if uint32(g)<=uint32(G-H){goto p
}
at=g+16
au=G-x
if uint32(au)<uint32(at){goto q
}
U=au
r:l=Fn11462(m,U)
a=m.M
bu=m.ExcPending
if bu!=0{goto c
}
*_i32(a,uint32(l)+8)=x
*_i32(a,uint32(l1))=l
av=U+l
*_i32(a,uint32(l)+4)=av
aw=l+16
ax=aw+g
*_i32(a,uint32(l))=ax
I=l
V=av
J=ax
W=aw
s:if uint32(g)<=uint32(V-J){goto t
}
ay=g+16
az=V-I
if uint32(az)<uint32(ay){goto u
}
X=az
v:s=Fn11462(m,X)
a=m.M
bv=m.ExcPending
if bv!=0{goto c
}
*_i32(a,uint32(s)+8)=I
*_i32(a,uint32(l1))=s
*_i32(a,uint32(s)+4)=s+X
aA=s+16
*_i32(a,uint32(s))=aA+g
t=aA
w:if T!=0{goto x
}
y:Y= *_i32(a,uint32(l0)+68)
bw= *_i32(a,uint32(l0)+64)
aB=28
aC=Y+bw*aB-aB
if uint32(Y)<=uint32(aC){goto z
}
A:if q!=0{goto B
}
C:z= *_i32(a,uint32(l0)+68)
bz= *_i32(a,uint32(l0)+64)
aF=28
aG=z+bz*aF
aH=aG-aF
if uint32(z)<=uint32(aH){goto D
}
br=0
E:P= *_i32(a,uint32(l1))
if uint32(P)<uint32(f){goto F
}
e:Q=P
f:w= *_i32(a,uint32(Q)+8)
Fn11415(m,Q)
a=m.M
bL=m.ExcPending
if bL!=0{goto c
}
*_i32(a,uint32(l1))=w
bM= *_i32(a,uint32(w)+4)
if uint32(f)<=uint32(w){Q=w
goto f
}
if uint32(bM)<uint32(f){Q=w
goto f
}
bs=w
G: *_i32(a,uint32(bs))=f
bN= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(l0)+44)=br+base.B2i32(bN!= -1)
return
l:am=q+f
*_i32(a,uint32(r))=am
x=r
G=R
b=f
H=am
goto o
m:S=an
goto n
c:return
p:as=g+H
*_i32(a,uint32(x))=as
I=x
V=G
J=as
W=H
goto s
q:U=at
goto r
t: *_i32(a,uint32(I))=g+J
t=J
goto w
u:X=ay
goto v
x:base.MemoryFill(m,t,int32(255),T)
goto y
z:y=aC
H:bx=int32(*_u8(a,uint32(y+27)))
if bx&6!=0{goto I
}
J:aE=y-28
if uint32(Y)<=uint32(aE){y=aE
goto H
}
goto A
I:aD=12
by= *_i32(a,uint32(y+aD))
*_i32(a,uint32(W+(int32(uint32(by)>>4)-j)<<2-aD))=y
goto J
B:base.MemoryFill(m,b,int32(0),q)
goto C
D:aI= -3-j
Z=aH
aa=aG
ab= -1
A=Z
d=aa
e=ab
K:bA=int32(*_u8(a,uint32(d-3)))
if bA&6==0{o=e
goto d
}
ac=d-24
bB= *_i32(a,uint32(ac))
aJ=4
aK=int32(uint32(bB)>>(uint(aJ)%32))+aI
K=int32(*_u8(a,uint32(d-aJ)))
if K==56{goto L
}
aR=t+aK<<2
aS= *_i32(a,uint32(aR))
if aS== -1{goto M
}
a1=aS
a2=e
N: *_i32(a,uint32(ac))=(a1+j)<<4+48
o=a2
d:bE=int32(*_u8(a,uint32(d-2)))
if bE&6!=0{goto O
}
E=o
P:bG=int32(*_u8(a,uint32(d-1)))
if bG&6==0{p=E
goto b
}
bb=d-16
bH= *_i32(a,uint32(bb))
bc=(int32(uint32(bH)>>4)+aI)<<2
ai=t+bc
bd= *_i32(a,uint32(ai))
if bd== -1{goto Q
}
bh=bd
v=E
R: *_i32(a,uint32(bb))=(bh+j)<<4+48
bI= *_i32(a,uint32(bc+W))
if bI!=A{p=v
goto b
}
bi=int32(*_u8(a,uint32(d-4)))
if bi==162{p=v
goto b
}
ak= *_i32(a,uint32(ai))
bj=b+int32(uint32(ak)>>3)&536870904
bY= *_i64(a,uint32(bj))
*_i64(a,uint32(bj))=bY&base.I64_rotl(int64(-2),base.I64_extend_i32_u(ak))
if bi!=54{p=v
goto b
}
bk=12
bJ= *_i32(a,uint32(d-bk))
bl=bJ<<2+bk
if uint32(bl)<32{p=v
goto b
}
al=int32(uint32(bl)>>4)
S:bm=al+(ak-1)
bn=b+int32(uint32(bm)>>3)&536870904
bZ= *_i64(a,uint32(bn))
*_i64(a,uint32(bn))=bZ&base.I64_rotl(int64(-2),base.I64_extend_i32_u(bm))
bo=1
bp=al-bo
if uint32(bo)<uint32(bp){al=bp
goto S
}
p=v
b:bq=A-28
if uint32(z)<=uint32(bq){Z=bq
aa=A
ab=p
A=Z
d=aa
e=ab
goto K
}
br=p+1
goto E
L:bC= *_i32(a,uint32(d-12))
aL=bC<<2+16
aM=int32(uint32(aL)>>4)
if e<0{B=e
goto g
}
u=e
T:bO= *_i64(a,uint32(b+int32(uint32(u)>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(bO)>>(uint(base.I64_extend_i32_u(u))%64)))&1!=0{goto U
}
if 0<u{u=u-1
goto T
}
B= -1
g:L=B+1
*_i32(a,uint32(t+aK<<2))=L
aN=b+int32(uint32(L)>>3)&536870904
bP= *_i64(a,uint32(aN))
*_i64(a,uint32(aN))=bP|int64(1)<<(uint(base.I64_extend_i32_u(L))%64)
*_i32(a,uint32(ac))=(L+j)<<4+48
aO=aM+B
if aO<e{goto V
}
ad=aO
W:if uint32(aL)<32{o=ad
goto d
}
N=aM
X:aP=N+B
aQ=b+int32(uint32(aP)>>3)&536870904
bQ= *_i64(a,uint32(aQ))
*_i64(a,uint32(aQ))=bQ|int64(1)<<(uint(base.I64_extend_i32_u(aP))%64)
if 2<N{N=N-1
goto X
}
o=ad
goto d
U:B=u
goto g
V:ad=e
goto W
M:bD=int32(*_u8(a,uint32(l0)+5))
if bD&128==0{goto a
}
switch K-62{case 0,8:goto h
case 1,2,3,4,5,6,7:goto a
default:}
switch K-111{case 0,16:goto h
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15:goto a
default:}
if K!=161{goto a
}
h:aT=A-28
if uint32(aT)<uint32(z){goto a
}
ae=aT
Y:aU=int32(*_u8(a,uint32(ae+24)))
switch aU-124{case 0,3,35:goto Z
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,36,37:goto a
case 38:goto aa
default:}
if aU!=70{goto a
}
Z:aV=ae-28
if uint32(z)<=uint32(aV){ae=aV
goto Y
}
a:af=0
if c==af{n=af
goto i
}
C=af
ab:bR= *_i64(a,uint32(b+int32(uint32(C)>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(bR)>>(uint(base.I64_extend_i32_u(C))%64)))&1==0{n=C
goto i
}
aW=C+1
if c!=aW{C=aW
goto ab
}
n=c
i:aX=b+int32(uint32(n)>>3)&536870904
bS= *_i64(a,uint32(aX))
*_i64(a,uint32(aX))=bS|int64(1)<<(uint(base.I64_extend_i32_u(n))%64)
if e<n{goto ac
}
aY=e
ad:ag=n
a0=aY
ae: *_i32(a,uint32(aR))=ag
a1=ag
a2=a0
goto N
aa:O=e+1
aZ=b+int32(uint32(O)>>3)&536870904
bT= *_i64(a,uint32(aZ))
*_i64(a,uint32(aZ))=bT|int64(1)<<(uint(base.I64_extend_i32_u(O))%64)
ag=O
a0=O
goto ae
ac:aY=n
goto ad
O:a3=d-20
bF= *_i32(a,uint32(a3))
a4=t+(int32(uint32(bF)>>4)-j)<<2-12
a5= *_i32(a,uint32(a4))
if a5== -1{goto af
}
a9=a5
ba=o
ag: *_i32(a,uint32(a3))=(a9+j)<<4+48
E=ba
goto P
af:ah=0
if c==ah{h=ah
goto j
}
D=ah
ah:bU= *_i64(a,uint32(b+int32(uint32(D)>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(bU)>>(uint(base.I64_extend_i32_u(D))%64)))&1==0{h=D
goto j
}
a6=D+1
if c!=a6{D=a6
goto ah
}
h=c
j: *_i32(a,uint32(a4))=h
a7=b+int32(uint32(h)>>3)&536870904
bV= *_i64(a,uint32(a7))
*_i64(a,uint32(a7))=bV|int64(1)<<(uint(base.I64_extend_i32_u(h))%64)
if o<h{goto ai
}
a8=o
aj:a9=h
ba=a8
goto ag
ai:a8=h
goto aj
Q:aj=0
if c==aj{i=aj
goto k
}
F=aj
ak:bW= *_i64(a,uint32(b+int32(uint32(F)>>3)&536870904))
if base.I32_wrap_i64(int64(uint64(bW)>>(uint(base.I64_extend_i32_u(F))%64)))&1==0{i=F
goto k
}
be=F+1
if c!=be{F=be
goto ak
}
i=c
k: *_i32(a,uint32(ai))=i
bf=b+int32(uint32(i)>>3)&536870904
bX= *_i64(a,uint32(bf))
*_i64(a,uint32(bf))=bX|int64(1)<<(uint(base.I64_extend_i32_u(i))%64)
if E<i{goto al
}
bg=E
am:bh=i
v=bg
goto R
al:bg=i
goto am
F:bK= *_i32(a,uint32(P)+4)
if uint32(f)<=uint32(bK){bs=P
goto G
}
goto e
goto e
}
func Fn11884(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var N,aA,b,aB,aC,d,t,O,c,aD,P,Q,u,R,p,i int32
var e,S,T,U,aE,aF,aG,q,V,v,w,W,aH,X,aI,Y int32
var x,Z,j,aJ,aa,y,z,ab,aK,ac,aL,ad,A,ae,B,C int32
var aM,af,aN,aO,aP,aQ,aR,aS,aT,aU,f,aV,aW,aX,aY,aZ int32
var ag,l,n,a0,ah,a1,D,a2,a3,a4,a5,a6,a7,ai,a8,a9 int32
var r,ba,bb,bc,g,aj,bd,E,be,bf,bg,bh,bi,bj,bk,bl int32
var bm,bn,bo,s,ak,bp,bq,br,al,am,bs,bt,F,G,bu,bv int32
var bw,H,bx,an,o,ao,I,ap,aq,J,h,by,K,bz,ar,as int32
var bA,bB,k,at,bC,au,bD,av,bE,bF,L,bG,bH,aw,bI,ax int32
var bJ,ay,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX int32
var bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd int32
var ce,cf int32
var az,cg,ch int64
_=aY
N=0
aA=m.G0
b=aA-176
m.G0=b
aB=int32(*_u8(a,uint32(l0)+4))
if aB&128==N{goto m
}
Fn13872(m,64,8407389,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:Fn13872(m,64,8395111,0)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(b))=e
Fn13872(m,64,9596385,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:ca= *_i32(a,uint32(g)+12)
cb= *_i32(a,uint32(ca)+8)
cc= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+92)=l1
*_i32(a,uint32(b)+88)=cc
*_i32(a,uint32(b)+84)=e
*_i32(a,uint32(b)+80)=cb
Fn13872(m,64,8881420,b+80)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:b6= *_i32(a,uint32(g)+12)
b7= *_i32(a,uint32(b6)+8)
b8= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+108)=l1
*_i32(a,uint32(b)+104)=b8
*_i32(a,uint32(b)+100)=e
*_i32(a,uint32(b)+96)=b7
Fn13872(m,64,9115374,b+96)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r:b2= *_i32(a,uint32(g)+12)
b3= *_i32(a,uint32(b2)+8)
b4= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+124)=l1
*_i32(a,uint32(b)+120)=b4
*_i32(a,uint32(b)+116)=e
*_i32(a,uint32(b)+112)=b3
Fn13872(m,64,8989297,b+112)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:b0= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+136)=l1
*_i32(a,uint32(b)+132)=b0
*_i32(a,uint32(b)+128)=e
Fn13872(m,64,8552723,b+128)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
t:bY= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+36)=l1
*_i32(a,uint32(b)+32)=bY
Fn13872(m,64,8460023,b+32)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:bW= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+152)=l1
*_i32(a,uint32(b)+148)=bW
*_i32(a,uint32(b)+144)=e
Fn13872(m,64,9583595,b+144)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
u:Fn13872(m,64,8419863,0)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
v:Fn13872(m,64,8891224,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
w:Fn13872(m,64,8419775,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:Fn13872(m,64,8891316,0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:Fn13872(m,64,8393715,0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:aC= *_i32(a,uint32(l3)+8)
if aC==0{goto n
}
d= *(*int32)(unsafe.Add(a,_consts[31]))
t=l3+12
O=N
z:c= *_i32(a,uint32(t))
aD= *_i32(a,uint32(c)+4)
*(*int32)(unsafe.Add(a,_consts[32]))=aD
P= *_i32(a,uint32(c)+12)
Q=4
u= *_i32(a,uint32(l0)+4)
if u&7==Q{goto A
}
R=1
B:p=P|R
*_i32(a,uint32(c)+12)=p
if u&16!=0{goto y
}
i= *_i32(a,uint32(c)+32)
e= *_i32(a,uint32(c)+20)
S=P&32
T=p&4
if T!=0{goto C
}
U=0
D:if U!=0{goto x
}
aE=int32(*_u8(a,uint32(d)+16))
if aE&1==0{goto E
}
*_i32(a,uint32(c)+12)=p|64
if i!=0{goto w
}
F:if T!=0{goto v
}
if S==0{goto d
}
Fn13872(m,64,8803457,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
G:bL= *_i32(a,uint32(d)+320)
*_i32(a,uint32(d)+320)=bL+1
bM= *_i32(a,uint32(d)+296)
if bM==0{goto H
}
I:bN= *_i32(a,uint32(l0)+20)
bO= *_i32(a,uint32(bN)+8)
if bO==0{goto J
}
e:m.G0=b+176
return
A:R=Q
goto B
C:U=S
goto D
d:aG= *_i32(a,uint32(e)+16)
if aG!=3{goto b
}
q=e+20
V=8515688
if q==V{goto K
}
v=q
w=V
W=3
L:aH=int32(*_u8(a,uint32(v)))
X=int32(*_u8(a,uint32(aH)+uint32(_consts[24])))
aI=int32(*_u8(a,uint32(w)))
Y=int32(*_u8(a,uint32(aI)+uint32(_consts[24])))
if X==Y{goto M
}
j=X-Y
f:if j!=0{goto N
}
C=0
O:if i==0{goto g
}
aM=int32(*_u16(a,uint32(i)))
if aM!=287{goto g
}
af= *_i32(a,uint32(i)+8)
if j==0{goto P
}
aP= *(*int32)(unsafe.Add(a,_consts[33]))
aQ= *_i32(a,uint32(aP)+88)
aR=Fn11649(m,aQ)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn11652(m,256,aR)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
aV=int32(*_u8(a,uint32(f)+20))
if aV!=0{goto Q
}
aY=Fn11837(m,f,b+172,b+168,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
ag= *_i32(a,uint32(b)+168)
l=Fn37997(m,ag)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
ah=n+20
if l!=0{goto R
}
S:a1=0
*_u8(a,uint32(l+ah))=uint8(a1)
D=n
h:a2=Fn11649(m,D)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn11653(m,513,aT,a2)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn11653(m,518,a4,af)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ai=a6
T:a8=Fn11661(m,132,ai)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(c)+32)=a8
g:r= *_i32(a,uint32(c)+24)
if j==0{goto U
}
if r!=0{goto V
}
bk= *(*int32)(unsafe.Add(a,_consts[33]))
bl= *_i32(a,uint32(bk)+92)
bm=Fn11649(m,bl)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
az=0
*_i64(a,uint32(b- -64))=az
*_i64(a,uint32(b)+56)=az
*_i32(a,uint32(b)+52)=bm
*_i32(a,uint32(b)+48)=l2
bo=m.G0
s=bo-16
m.G0=s
*_i32(a,uint32(s)+12)=b+48
ak=Fn11658(m,0,s+12)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
m.G0=s+16
bq=Fn11661(m,136,ak)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(c)+24)=bq
al=ak+8
W:am=Fn11655(m,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(c)+36)=am
bt=14
*_u16(a,uint32(am)+2)=uint16(bt)
F=al
G=0
X: *_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=l1
bu=Fn13852(m,0,9198732,b+16)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(c)+20)=bu
bw= *_i32(a,uint32(l0)+8)
H=Fn11864(m,0,c,1,bw,C)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(H)+52)=l0
an= *_i32(a,uint32(l0)+36)
if an!=0{goto Y
}
o= *(*int32)(unsafe.Add(a,_consts[34]))
ao= *_i32(a,uint32(o)+4)
I= *_i32(a,uint32(o))
if 8<=uint32(ao-I){goto Z
}
ap=24
aq=ao-o
if uint32(aq)<=uint32(ap){goto aa
}
J=aq
ab:h=Fn11462(m,J)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(h)+8)=o
*(*int32)(unsafe.Add(a,_consts[34]))=h
*_i32(a,uint32(h)+4)=h+J
*_i32(a,uint32(h))=h+24
K=h+16
ac: *_i32(a,uint32(l0)+36)=K
*_i64(a,uint32(K))=0
bz= *_i32(a,uint32(l0)+36)
ar=bz
ad:as=ar+C<<2
bA= *_i32(a,uint32(as))
if bA!=0{goto o
}
*_i32(a,uint32(as))=H
if j==0{goto i
}
bB=m.G0
k=bB-16
m.G0=k
at= *_i32(a,uint32(H)+28)
bC= *_i32(a,uint32(at)+8)
if bC&33554431==0{L=2
goto j
}
au=0
bD= *_i32(a,uint32(l0)+28)
if bD&33554431==au{L=au
goto j
}
av= *_i32(a,uint32(l0)+20)
cg= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(k)+8)=cg
ch= *_i64(a,uint32(at+4))
*_i64(a,uint32(k))=ch
bE=Fn13354(m,av,k+8,av,k)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
L=bE
j:m.G0=k+16
switch L+1{case 0:goto ae
case 1:goto af
default:}
i:aw= *_i32(a,uint32(e)+4)
if aw&64!=0{goto c
}
bI= *_i32(a,uint32(e))
ax=bI-1
*_i32(a,uint32(e))=ax
if ax!=0{goto c
}
if aw&128!=0{goto ag
}
Fn11415(m,e)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
c:if G!=0{goto ah
}
ai:if F!=0{goto aj
}
ak:ay=O+1
bK= *_i32(a,uint32(l3)+8)
if uint32(ay)<uint32(bK){t=t+4
O=ay
goto z
}
goto G
k:if i==0{goto u
}
goto d
E:if u&64==0{goto k
}
if i!=0{goto k
}
*_i32(a,uint32(c)+12)=p|64
goto F
a:return
K:j=0
goto f
al:j=0
goto f
M:x=1
Z=W-x
if Z!=0{v=v+x
w=w+x
W=Z
goto L
}
goto al
N:aJ= *_i32(a,uint32(e)+16)
if aJ!=3{goto b
}
aa=8510381
if q==aa{goto am
}
y=q
z=aa
ab=3
an:aK=int32(*_u8(a,uint32(y)))
ac=int32(*_u8(a,uint32(aK)+uint32(_consts[24])))
aL=int32(*_u8(a,uint32(z)))
ad=int32(*_u8(a,uint32(aL)+uint32(_consts[24])))
if ac==ad{goto ao
}
B=ac-ad
l:if B!=0{goto b
}
C=1
goto O
am:B=0
goto l
ap:B=0
goto l
ao:A=1
ae=ab-A
if ae!=0{y=y+A
z=z+A
ab=ae
goto an
}
goto ap
P:aN=Fn11652(m,278,af)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
ai=aN
goto T
Q:aW=int32(*_u8(a,uint32(f)+4))
if aW&64!=0{D=f
goto h
}
aX= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aX+1
D=f
goto h
R:base.MemoryCopy(m,ah,ag,l)
goto S
U:if r!=0{goto t
}
ba=Fn11660(m,136)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(c)+36)=l2
*_i32(a,uint32(c)+24)=ba
F=0
G=c+36
goto X
V:bc= *_i32(a,uint32(r)+8)
if bc!=1{goto s
}
g= *_i32(a,uint32(r)+12)
aj=int32(*_u16(a,uint32(g)+2))
if aj&8!=0{goto r
}
if aj&16!=0{goto q
}
bd= *_i32(a,uint32(g)+16)
if bd!=0{goto p
}
E=0
be= *_i32(a,uint32(g)+8)
if base.B2i32(be==E)^base.B2i32(l2!=E)!=0{al=E
goto W
}
bf= *_i32(a,uint32(g)+12)
bg= *_i32(a,uint32(bf)+8)
bh= *_i32(a,uint32(d)+4)
bi= *_i32(a,uint32(l0)+8)
Fn13352(m,bg,bh,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
Y:ar=an
goto ad
Z: *_i32(a,uint32(o))=I+8
K=I
goto ac
aa:J=ap
goto ab
ae:bH= *_i32(a,uint32(d)+324)
*_i32(a,uint32(d)+324)=bH+1
goto i
af:Fn13353(m,l0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ag:Fn38023(m,e)
a=m.M
goto c
ah: *_i32(a,uint32(G))=0
goto ai
aj: *_i32(a,uint32(F))=0
goto ak
H: *_i32(a,uint32(d)+296)=3895
goto I
J:Fn13351(m,d,l0,l1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto e
goto e
}
func Fn11988(m*base.Module,l0 int32,l1 int32){a:=m.M
var cj,b,ck,cl,aH,A,cm,B,j,cn,aI,co,ae,af,aJ,aK int32
var aL,C,aM,D,aN,aO,cp,E,aP,cq,aQ,F,cr,c,f,aR int32
var v,s,cs,aS,ct,ag,ah,aT,aU,aV,G,aW,H,aX,aY,cu int32
var w,aZ,k,cv,a0,cw,ai,aj,a1,a2,a3,I,a4,J,a5,a6 int32
var cx,cy,a7,a8,cz,cA,ak,cB,cC,x,cD,cE,cF,cG,d,a9 int32
var K,l,cH,ba,cI,al,am,bb,bc,bd,L,be,N,bf,bg,cJ int32
var cK,bh,bi,cL,cM,an,cN,cO,y,cP,cQ,cR,cS,g,bj,O int32
var n,cT,bk,cU,ao,ap,bl,bm,bn,P,bo,Q,bp,bq,cV,cW int32
var br,bs,cX,cY,aq,cZ,c0,c1,c2,c3,c4,c5,c6,c7,bt,c8 int32
var c9,da,ar,db,dc,dd,bu,de,e,df,t,dg,dh,di,o,dj int32
var dk,dl,h,dm,as,dn,do,bv,dp,dq,dr,ds,dt,R,du,dv int32
var bw,dw,dx,dy,bx,dz,dA,dB,by,dC,dD,dE,bz,dF,dG,bA int32
var dH,bB,S,p,dI,bC,dJ,at,au,bD,bE,bF,T,bG,U,bH int32
var bI,dK,dL,bJ,bK,dM,dN,av,dO,bL,bM,dP,aw,bN,dQ,dR int32
var ax,dS,u,dT,V,q,dU,bO,dV,ay,az,bP,bQ,bR,W,bS int32
var X,bT,bU,dW,i,bV,Y,dX,bW,dY,aA,aB,bX,bY,bZ,Z int32
var b0,aa,b1,dZ,aC,b2,b3,ab,r,d0,b4,d1,aD,aE,b5,b6 int32
var b7,ac,b8,ad,b9,ca,d2,d3,cb,cc,d4,d5,aF,d6,cd,ce int32
var d7,cf,cg,z,d8,ch,d9,ea,eb,ec,ed,ci int32
var ee,ef,aG,eg int64
_=c3
cj=m.G0
b=cj-208
m.G0=b
ck= *_i32(a,uint32(l0)+28)
if ck!=0{goto w
}
aH= *(*int32)(unsafe.Add(a,_consts[35]))
A=l0+16
cm= *_i32(a,uint32(A))
B= *_i32(a,uint32(cm)+16)
j= *(*int32)(unsafe.Add(a,_consts[36]))
if B!=j{goto x
}
E=j
y:aP=Fn13251(m,E+48,8846625,16)
a=m.M
if aP!=0{goto z
}
aQ=0
A:F=0
*_i32(a,uint32(b)+148)=F
*_i32(a,uint32(b)+112)=48
*_i32(a,uint32(b)+156)=F
*_i32(a,uint32(b)+140)=F
*_i32(a,uint32(b)+136)=b+192
*_i32(a,uint32(b)+108)=F
*_i32(a,uint32(b)+100)=E
*_i32(a,uint32(b)+92)=aQ
cr=int32(*_u8(a,uint32(l0)+24))
if cr==8{goto B
}
z=aH
C: *_i32(a,uint32(b)+160)=z
d8= *_i32(a,uint32(z)+4)
if d8&64!=0{goto D
}
ch=262
E: *_i32(a,uint32(b)+168)=ch
d9= *_i32(a,uint32(A))
ea= *(*int32)(unsafe.Add(a,_consts[33]))
eb= *_i32(a,uint32(ea)+120)
Fn11630(m,E,d9,eb,b+160)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
*_i32(a,uint32(l1))=z
ed= *_i32(a,uint32(z)+4)
if ed&64!=0{goto F
}
ci=262
G: *_i32(a,uint32(l1)+8)=ci
H:m.G0=b+208
return
w:Fn11501(m)
a=m.M
cl=m.ExcPending
if cl==0{goto H
}
a:return
x:cn=int32(*_u8(a,uint32(j)+16))
if cn&1!=0{goto I
}
aL=B
J:C= *_i32(a,uint32(aL)+8)
aM=base.B2i32(C==j)
if C==j{D=aM
goto d
}
if C!=0{aL=C
goto J
}
D=aM
d:aN=D
K:if aN&1!=0{goto L
}
aO=28091152
M:cp= *_i32(a,uint32(aO))
E=cp
goto y
I:aI= *_i32(a,uint32(B)+312)
if aI==0{goto N
}
co= *_i32(a,uint32(B)+328)
ae=co
af=aI-1
O:aJ= *_i32(a,uint32(ae))
aK=base.B2i32(aJ==j)
if aJ==j{D=aK
goto d
}
if af!=0{ae=ae+4
af=af-1
goto O
}
D=aK
goto d
N:aN=0
goto K
L:aO=28091028
goto M
z:cq= *_i32(a,uint32(aP))
aQ=cq
goto A
B:c=A
f=aH
P:aR= *_i32(a,uint32(c))
v= *_i32(a,uint32(aR)+16)
s= *(*int32)(unsafe.Add(a,_consts[37]))
if v!=s{goto Q
}
w=v
aZ=aR
R:k= *(*int32)(unsafe.Add(a,_consts[36]))
if k!=w{goto S
}
a7=aZ
a8=k
T:cz= *(*int32)(unsafe.Add(a,_consts[33]))
cA= *_i32(a,uint32(cz)+112)
ak=Fn11639(m,a8,a7,cA,0,b+176)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=int32(*_u8(a,uint32(ak)+8))
if cC==6{goto U
}
cF=Fn13655(m,ak)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
d=cF
m:a9= *_i32(a,uint32(c))
K= *_i32(a,uint32(a9)+16)
l= *(*int32)(unsafe.Add(a,_consts[36]))
if K!=l{goto V
}
bh=l
bi=a9
W:cL= *(*int32)(unsafe.Add(a,_consts[33]))
cM= *_i32(a,uint32(cL))
an=Fn11639(m,bh,bi,cM,0,b+176)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO=int32(*_u8(a,uint32(an)+8))
if cO==6{goto X
}
cR=Fn13655(m,an)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
g=cR
n:bj= *_i32(a,uint32(c))
O= *_i32(a,uint32(bj)+16)
n= *(*int32)(unsafe.Add(a,_consts[36]))
if O!=n{goto Y
}
br=n
bs=bj
Z:cX= *(*int32)(unsafe.Add(a,_consts[33]))
cY= *_i32(a,uint32(cX)+4)
aq=Fn11639(m,br,bs,cY,0,b+176)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=int32(*_u8(a,uint32(aq)+8))
if c0==4{goto aa
}
ef=Fn13641(m,aq,0)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
aG=ef
ab:c2= *_i32(a,uint32(c))
*_i32(a,uint32(b)+104)=c2
c3=Fn12021(m,b+112,b+92)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5=int32(*_u8(a,uint32(b)+200))
if c5!=6{goto ac
}
ad:c7= *_i32(a,uint32(c))
bt= *_i32(a,uint32(c7)+16)
c8= *(*int32)(unsafe.Add(a,_consts[38]))
if bt==c8{goto o
}
c9= *(*int32)(unsafe.Add(a,_consts[39]))
if bt==c9{goto o
}
e=d
b:df=int32(*_u8(a,uint32(b)+200))
if df!=6{goto p
}
t= *_i32(a,uint32(b)+192)
dg= *_i32(a,uint32(t)+16)
if dg==0{goto p
}
dh=int32(*_u8(a,uint32(t)+4))
if dh&64!=0{h=t
goto q
}
di= *_i32(a,uint32(t))
*_i32(a,uint32(t))=di+1
h=t
q:dm= *_i32(a,uint32(f)+16)
if dm!=0{goto ae
}
as=9844351
af:dn= *_i32(a,uint32(c))
do= *_i32(a,uint32(dn)+16)
bv= *_i32(a,uint32(do)+4)
dp= *_i32(a,uint32(e)+16)
if dp!=0{goto ag
}
*_i32(a,uint32(b+24))=f
*_i32(a,uint32(b+20))=as
*_i32(a,uint32(b+16))=h
*_i64(a,uint32(b)+8)=aG
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=bv
ds=Fn13852(m,0,9198506,b)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
R=ds
ah:du=int32(*_u8(a,uint32(h)+4))
if du&64!=0{goto r
}
dv= *_i32(a,uint32(h))
bw=dv-1
*_i32(a,uint32(h))=bw
if bw!=0{goto r
}
Fn11415(m,h)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
r:dx=int32(*_u8(a,uint32(f)+4))
if dx&64!=0{goto s
}
dy= *_i32(a,uint32(f))
bx=dy-1
*_i32(a,uint32(f))=bx
if bx!=0{goto s
}
Fn11415(m,f)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
s:dA=int32(*_u8(a,uint32(e)+4))
if dA&64!=0{goto t
}
dB= *_i32(a,uint32(e))
by=dB-1
*_i32(a,uint32(e))=by
if by!=0{goto t
}
Fn11415(m,e)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
t:dD=int32(*_u8(a,uint32(g)+4))
if dD&64!=0{goto u
}
dE= *_i32(a,uint32(g))
bz=dE-1
*_i32(a,uint32(g))=bz
if bz!=0{goto u
}
Fn11415(m,g)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
u:Fn13803(m,b+192)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
bA= *_i32(a,uint32(c))
dH= *_i32(a,uint32(bA)+4)
*_i32(a,uint32(bA)+4)=dH|32
bB= *_i32(a,uint32(c))
S= *_i32(a,uint32(bB)+16)
p= *(*int32)(unsafe.Add(a,_consts[36]))
if S!=p{goto ai
}
bJ=p
bK=bB
aj:dM= *(*int32)(unsafe.Add(a,_consts[33]))
dN= *_i32(a,uint32(dM)+104)
av=Fn11639(m,bJ,bK,dN,0,b+176)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
bL=int32(*_u8(a,uint32(av)+8))
if bL==10{goto ak
}
aw=av
bN=bL
al:if bN&255!=8{ax=R
goto v
}
dQ= *_i32(a,uint32(aw))
dR=int32(*_u8(a,uint32(dQ)+4))
if dR&32==0{c=aw
f=R
goto P
}
ax=R
v:dS=int32(*_u8(a,uint32(l0)+24))
if dS!=8{goto c
}
u=A
am:dT= *_i32(a,uint32(u))
V= *_i32(a,uint32(dT)+16)
q= *(*int32)(unsafe.Add(a,_consts[36]))
if V!=q{goto an
}
i=q
ao:if i==0{goto c
}
bV= *_i32(a,uint32(u))
Y= *_i32(a,uint32(bV)+16)
if i!=Y{goto ap
}
aC=bV
aq:b2= *_i32(a,uint32(aC)+4)
if b2&32==0{goto c
}
*_i32(a,uint32(aC)+4)=b2& -33
b3= *_i32(a,uint32(u))
ab= *_i32(a,uint32(b3)+16)
r= *(*int32)(unsafe.Add(a,_consts[36]))
if ab!=r{goto ar
}
cb=r
cc=b3
as:d4= *(*int32)(unsafe.Add(a,_consts[33]))
d5= *_i32(a,uint32(d4)+104)
aF=Fn11639(m,cb,cc,d5,0,b+176)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
cd=int32(*_u8(a,uint32(aF)+8))
if cd==10{goto at
}
cf=aF
cg=cd
au:if cg&255==8{u=cf
goto am
}
c:z=ax
goto C
Q:cs=int32(*_u8(a,uint32(s)+16))
if cs&1!=0{goto av
}
aV=v
aw:G= *_i32(a,uint32(aV)+8)
aW=base.B2i32(G==s)
if G==s{H=aW
goto e
}
if G!=0{aV=G
goto aw
}
H=aW
e:aX=H
ax:if aX==0{goto ay
}
aY= *_i32(a,uint32(c))
cu= *_i32(a,uint32(aY)+16)
w=cu
aZ=aY
goto R
av:aS= *_i32(a,uint32(v)+312)
if aS==0{goto az
}
ct= *_i32(a,uint32(v)+328)
ag=ct
ah=aS-1
aA:aT= *_i32(a,uint32(ag))
aU=base.B2i32(aT==s)
if aT==s{H=aU
goto e
}
if ah!=0{ag=ag+4
ah=ah-1
goto aA
}
H=aU
goto e
az:aX=0
goto ax
ay:ax=f
goto v
S:cv=int32(*_u8(a,uint32(k)+16))
if cv&1!=0{goto aB
}
a3=w
aC:I= *_i32(a,uint32(a3)+8)
a4=base.B2i32(I==k)
if I==k{J=a4
goto f
}
if I!=0{a3=I
goto aC
}
J=a4
f:a5=J
aD:if a5&1!=0{goto aE
}
a6=28091152
aF:cx= *_i32(a,uint32(a6))
cy= *_i32(a,uint32(c))
a7=cy
a8=cx
goto T
aB:a0= *_i32(a,uint32(w)+312)
if a0==0{goto aG
}
cw= *_i32(a,uint32(w)+328)
ai=cw
aj=a0-1
aH:a1= *_i32(a,uint32(ai))
a2=base.B2i32(a1==k)
if a1==k{J=a2
goto f
}
if aj!=0{ai=ai+4
aj=aj-1
goto aH
}
J=a2
goto f
aG:a5=0
goto aD
aE:a6=28091028
goto aF
U:x= *_i32(a,uint32(ak))
cD=int32(*_u8(a,uint32(x)+4))
if cD&64!=0{d=x
goto m
}
cE= *_i32(a,uint32(x))
*_i32(a,uint32(x))=cE+1
d=x
goto m
V:cH=int32(*_u8(a,uint32(l)+16))
if cH&1!=0{goto aI
}
bd=K
aJ:L= *_i32(a,uint32(bd)+8)
be=base.B2i32(L==l)
if L==l{N=be
goto g
}
if L!=0{bd=L
goto aJ
}
N=be
g:bf=N
aK:if bf&1!=0{goto aL
}
bg=28091152
aM:cJ= *_i32(a,uint32(bg))
cK= *_i32(a,uint32(c))
bh=cJ
bi=cK
goto W
aI:ba= *_i32(a,uint32(K)+312)
if ba==0{goto aN
}
cI= *_i32(a,uint32(K)+328)
al=cI
am=ba-1
aO:bb= *_i32(a,uint32(al))
bc=base.B2i32(bb==l)
if bb==l{N=bc
goto g
}
if am!=0{al=al+4
am=am-1
goto aO
}
N=bc
goto g
aN:bf=0
goto aK
aL:bg=28091028
goto aM
X:y= *_i32(a,uint32(an))
cP=int32(*_u8(a,uint32(y)+4))
if cP&64!=0{g=y
goto n
}
cQ= *_i32(a,uint32(y))
*_i32(a,uint32(y))=cQ+1
g=y
goto n
Y:cT=int32(*_u8(a,uint32(n)+16))
if cT&1!=0{goto aP
}
bn=O
aQ:P= *_i32(a,uint32(bn)+8)
bo=base.B2i32(P==n)
if P==n{Q=bo
goto h
}
if P!=0{bn=P
goto aQ
}
Q=bo
h:bp=Q
aR:if bp&1!=0{goto aS
}
bq=28091152
aT:cV= *_i32(a,uint32(bq))
cW= *_i32(a,uint32(c))
br=cV
bs=cW
goto Z
aP:bk= *_i32(a,uint32(O)+312)
if bk==0{goto aU
}
cU= *_i32(a,uint32(O)+328)
ao=cU
ap=bk-1
aV:bl= *_i32(a,uint32(ao))
bm=base.B2i32(bl==n)
if bl==n{Q=bm
goto h
}
if ap!=0{ao=ao+4
ap=ap-1
goto aV
}
Q=bm
goto h
aU:bp=0
goto aR
aS:bq=28091028
goto aT
aa:ee= *_i64(a,uint32(aq))
aG=ee
goto ab
ac:Fn13803(m,b+192)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*_i32(a,uint32(b)+200)=0
goto ad
o:da=Fn38006(m,d+20,9605489)
a=m.M
if da==0{goto aW
}
*_i32(a,uint32(b)+80)=d
ar=Fn13852(m,0,9056317,b+80)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc=int32(*_u8(a,uint32(d)+4))
if dc&64!=0{e=ar
goto b
}
dd= *_i32(a,uint32(d))
bu=dd-1
*_i32(a,uint32(d))=bu
if bu!=0{e=ar
goto b
}
Fn11415(m,d)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
e=ar
goto b
aW:e=d
goto b
p:o=Fn11437(m)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
*_i32(a,uint32(o)+16)=10
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
dk=0
*_u8(a,uint32(o)+30)=uint8(dk)
eg= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(o)+20)=eg
dl=int32(*(*uint16)(unsafe.Add(a,_consts[41])))
*_u16(a,uint32(o)+28)=uint16(dl)
h=o
goto q
ae:as=9604089
goto af
ag: *_i32(a,uint32(b- -64))=f
*_i32(a,uint32(b+60))=as
*_i32(a,uint32(b+56))=h
*_i64(a,uint32(b+48))=aG
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=bv
dq=Fn13852(m,0,9198501,b+32)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
R=dq
goto ah
ai:dI=int32(*_u8(a,uint32(p)+16))
if dI&1!=0{goto aX
}
bF=S
aY:T= *_i32(a,uint32(bF)+8)
bG=base.B2i32(T==p)
if T==p{U=bG
goto i
}
if T!=0{bF=T
goto aY
}
U=bG
i:bH=U
aZ:if bH&1!=0{goto a0
}
bI=28091152
a1:dK= *_i32(a,uint32(bI))
dL= *_i32(a,uint32(c))
bJ=dK
bK=dL
goto aj
aX:bC= *_i32(a,uint32(S)+312)
if bC==0{goto a2
}
dJ= *_i32(a,uint32(S)+328)
at=dJ
au=bC-1
a3:bD= *_i32(a,uint32(at))
bE=base.B2i32(bD==p)
if bD==p{U=bE
goto i
}
if au!=0{at=at+4
au=au-1
goto a3
}
U=bE
goto i
a2:bH=0
goto aZ
a0:bI=28091028
goto a1
ak:bM= *_i32(a,uint32(av))
dP=int32(*_u8(a,uint32(bM)+16))
aw=bM+8
bN=dP
goto al
an:dU=int32(*_u8(a,uint32(q)+16))
if dU&1!=0{goto a4
}
bR=V
a5:W= *_i32(a,uint32(bR)+8)
bS=base.B2i32(W==q)
if W==q{X=bS
goto j
}
if W!=0{bR=W
goto a5
}
X=bS
j:bT=X
a6:if bT&1!=0{goto a7
}
bU=28091152
a8:dW= *_i32(a,uint32(bU))
i=dW
goto ao
a4:bO= *_i32(a,uint32(V)+312)
if bO==0{goto a9
}
dV= *_i32(a,uint32(V)+328)
ay=dV
az=bO-1
ba:bP= *_i32(a,uint32(ay))
bQ=base.B2i32(bP==q)
if bP==q{X=bQ
goto j
}
if az!=0{ay=ay+4
az=az-1
goto ba
}
X=bQ
goto j
a9:bT=0
goto a6
a7:bU=28091028
goto a8
ap:dX=int32(*_u8(a,uint32(i)+16))
if dX&1!=0{goto bb
}
bZ=Y
bc:Z= *_i32(a,uint32(bZ)+8)
b0=base.B2i32(Z==i)
if Z==i{aa=b0
goto k
}
if Z!=0{bZ=Z
goto bc
}
aa=b0
k:b1=aa
bd:if b1==0{goto c
}
dZ= *_i32(a,uint32(u))
aC=dZ
goto aq
bb:bW= *_i32(a,uint32(Y)+312)
if bW==0{goto be
}
dY= *_i32(a,uint32(Y)+328)
aA=dY
aB=bW-1
bf:bX= *_i32(a,uint32(aA))
bY=base.B2i32(bX==i)
if bX==i{aa=bY
goto k
}
if aB!=0{aA=aA+4
aB=aB-1
goto bf
}
aa=bY
goto k
be:b1=0
goto bd
ar:d0=int32(*_u8(a,uint32(r)+16))
if d0&1!=0{goto bg
}
b7=ab
bh:ac= *_i32(a,uint32(b7)+8)
b8=base.B2i32(ac==r)
if ac==r{ad=b8
goto l
}
if ac!=0{b7=ac
goto bh
}
ad=b8
l:b9=ad
bi:if b9&1!=0{goto bj
}
ca=28091152
bk:d2= *_i32(a,uint32(ca))
d3= *_i32(a,uint32(u))
cb=d2
cc=d3
goto as
bg:b4= *_i32(a,uint32(ab)+312)
if b4==0{goto bl
}
d1= *_i32(a,uint32(ab)+328)
aD=d1
aE=b4-1
bm:b5= *_i32(a,uint32(aD))
b6=base.B2i32(b5==r)
if b5==r{ad=b6
goto l
}
if aE!=0{aD=aD+4
aE=aE-1
goto bm
}
ad=b6
goto l
bl:b9=0
goto bi
bj:ca=28091028
goto bk
at:ce= *_i32(a,uint32(aF))
d7=int32(*_u8(a,uint32(ce)+16))
cf=ce+8
cg=d7
goto au
D:ch=6
goto E
F:ci=6
goto G
}
func Fn13268(m*base.Module,l0 int32){a:=m.M
var P,bE,bF,aq,bG,ar,as,bH,at,bI,au,Q,R,av,aw,bJ int32
var ax,G,ay,bK,az,aA,aB,aC,c,bL,bM,bN,bO,aD,bP,aE int32
var aF,bQ,t,u,bR,aG,H,aH,aI,bS,bT,aJ,bU,bV,bW,aK int32
var bX,bY,I,aL,S,bZ,b0,aM,b1,b2,b3,T,U,aN,b4,b int32
var d,v,b5,aO,j,V,aP,k,h,aQ,b6,b7,aR,b8,b9,ca int32
var aS,cb,W,X,aT,aU,aV,w,Y,aW,aX,cc,cd,Z,aY,aZ int32
var a0,a1,aa,l,x,ce,ab,a2,a3,y,cf,ac,a4,a5,ad,a6 int32
var ae,a7,i,z,a8,A,e,n,a9,cg,ch,ba,ci,cj,ck,bb int32
var cl,f,J,B,af,bc,bd,ag,cm,be,C,cn,co,cp,K,o int32
var cq,bf,cr,cs,bg,ct,bh,g,ah,cu,ai,bi,bj,aj,L,D int32
var p,cv,ak,bk,bl,E,cw,al,bm,bn,am,bo,bp,N,q,bq int32
var br,bs,an,bt,ao,bu,F,O,cx,bv,r,ap,bw,bx,cy,cz int32
var cA,by,s,cB,bz,cC,cD,bA,cE,bB int32
var cF,bC,cG,bD int64
P=0
bE= *_i32(a,uint32(l0)+24)
if bE==P{goto o
}
bP= *_i32(a,uint32(l0)+12)
aE=bP<<2
aF=0-aE
if aF!=0{goto p
}
q:t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+20)
bR= *_i32(a,uint32(l0)+24)
if u==bR{goto r
}
bY=int32(*_u8(a,uint32(t)+8))
if bY==0{goto s
}
I=0
aL=P
t:S=I+t
bZ= *_i32(a,uint32(l0)+12)
b0= *_i32(a,uint32(S+16))
aM=(bZ|b0)<<2
b1= *_i32(a,uint32(l0)+16)
b2= *_i32(a,uint32(aM+b1))
*_i32(a,uint32(S+12))=b2
b3= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b3+aM))=I
T=aL+1
U= *_i32(a,uint32(l0)+20)
if uint32(U)<=uint32(T){goto u
}
aN=I+32
b4=int32(*_u8(a,uint32(S+40)))
if b4!=0{I=aN
aL=T
goto t
}
b=U
d=T
v=aN+t
v:b5=int32(*_u8(a,uint32(l0)+10))
if b5==0{goto w
}
aV= *(*int32)(unsafe.Add(a,_consts[42]))
if aV==0{ae=b
goto e
}
w= *(*int32)(unsafe.Add(a,_consts[43]))
Y=12
aW=aV*Y
aX=aW-Y
cc=base.I32_div_u_s(aX,Y)
if cc&1==0{goto x
}
a1=w
aa=b
y:if uint32(aX)<12{ae=aa
goto e
}
l=a1
x=aa
z:ce= *_i32(a,uint32(l))
if l0==ce{goto A
}
y=x
B:cf= *_i32(a,uint32(l+12))
if l0==cf{goto C
}
ad=y
D:a6=l+24
if a6!=w+aW{l=a6
x=ad
goto z
}
ae=ad
e:a7=d+1
if uint32(b)<=uint32(a7){F=d
goto b
}
i=v
z=a7
a8=b
A=ae
e=d
n=v
E:a9= *_i32(a,uint32(n)+40)
if a9!=0{goto F
}
bs=i
an=a8
bt=A
ao=e
G:bu=z+1
if uint32(bu)<uint32(an){i=bs
z=bu
a8=an
A=bt
e=ao
n=n+32
goto E
}
F=ao
b: *_i32(a,uint32(l0)+20)=F
O=F
H:cx=int32(*_u8(a,uint32(l0)+10))
if cx==0{goto a
}
bv= *(*int32)(unsafe.Add(a,_consts[42]))
if bv==0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[43]))
ap=12
bw=bv*ap
bx=bw-ap
cy=base.I32_div_u_s(bx,ap)
if cy&1==0{goto I
}
by=r
J:if uint32(bx)<12{goto a
}
s=by
K:cB= *_i32(a,uint32(s))
if cB!=l0{goto f
}
bz=s+4
cC= *_i32(a,uint32(bz))
if cC!=u{goto f
}
*_i32(a,uint32(bz))=O
f:cD= *_i32(a,uint32(s+12))
if cD!=l0{goto g
}
bA=s+16
cE= *_i32(a,uint32(bA))
if cE!=u{goto g
}
*_i32(a,uint32(bA))=O
g:bB=s+24
if bB!=r+bw{s=bB
goto K
}
a:return
o:bF=int32(*_u8(a,uint32(l0)+8))
if bF&8!=0{goto a
}
aq=0
*_i32(a,uint32(l0)+20)=aq
bG= *_i32(a,uint32(l0)+12)
ar=bG<<2
as=aq-ar
if as!=0{goto L
}
M:at=0
*_i32(a,uint32(l0)+32)=at
bI=int32(*_u8(a,uint32(l0)+10))
if bI==at{goto a
}
au= *(*int32)(unsafe.Add(a,_consts[42]))
if au==0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[43]))
R=12
av=au*R
aw=av-R
bJ=base.I32_div_u_s(aw,R)
ax=(bJ+1)&3
if ax!=0{goto N
}
aC=Q
O:if uint32(aw)<36{goto a
}
c=aC
P:bL= *_i32(a,uint32(c))
if l0==bL{goto Q
}
R:bM= *_i32(a,uint32(c+12))
if l0==bM{goto S
}
T:bN= *_i32(a,uint32(c+24))
if l0==bN{goto U
}
V:bO= *_i32(a,uint32(c+36))
if l0==bO{goto W
}
X:aD=c+48
if aD!=av+Q{c=aD
goto P
}
goto a
L:bH= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,bH+ar,int32(255),as)
goto M
N:G=Q
ay=ax*12
Y:bK= *_i32(a,uint32(G))
if l0==bK{goto Z
}
aa:az=12
aA=G+az
aB=ay-az
if aB!=0{G=aA
ay=aB
goto Y
}
aC=aA
goto O
Z: *_i32(a,uint32(G+4))=0
goto aa
Q: *_i32(a,uint32(c+4))=0
goto R
S: *_i32(a,uint32(c+16))=0
goto T
U: *_i32(a,uint32(c+28))=0
goto V
W: *_i32(a,uint32(c+40))=0
goto X
p:bQ= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,bQ+aE,int32(255),aF)
goto q
r:aG=0
H=aG
aH=aG
ab:aI=H+t
bS= *_i32(a,uint32(l0)+12)
bT= *_i32(a,uint32(aI+16))
aJ=(bS|bT)<<2
bU= *_i32(a,uint32(l0)+16)
bV= *_i32(a,uint32(aJ+bU))
*_i32(a,uint32(aI+12))=bV
bW= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(bW+aJ))=H
aK=aH+1
bX= *_i32(a,uint32(l0)+20)
if uint32(aK)<uint32(bX){H=H+32
aH=aK
goto ab
}
goto a
u:O=U
goto H
s:b=u
d=P
v=t
goto v
w:aO=d+1
if uint32(b)<=uint32(aO){F=d
goto b
}
j=v+32
V=aO
aP=b
k=d
h=v
ac:aQ= *_i32(a,uint32(j+8))
if aQ!=0{goto ad
}
W=aP
X=k
aT=h
ae:aU=V+1
if uint32(aU)<uint32(W){j=j+32
V=aU
aP=W
k=X
h=aT
goto ac
}
F=X
goto b
ad:cF= *_i64(a,uint32(j))
*_i32(a,uint32(h)+8)=aQ
*_i64(a,uint32(h))=cF
bC= *_i64(a,uint32(j+16))
*_i64(a,uint32(h)+16)=bC
b6= *_i32(a,uint32(j+24))
*_i32(a,uint32(h)+24)=b6
b7= *_i32(a,uint32(l0)+12)
aR=(b7|base.I32_wrap_i64(bC))<<2
b8= *_i32(a,uint32(l0)+16)
b9= *_i32(a,uint32(aR+b8))
*_i32(a,uint32(h)+12)=b9
ca= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ca+aR))=k<<5
aS= *_i32(a,uint32(l0)+32)
if uint32(aS)<=uint32(k){goto h
}
if uint32(V)<uint32(aS){goto h
}
*_i32(a,uint32(l0)+32)=k
h:cb= *_i32(a,uint32(l0)+20)
W=cb
X=k+1
aT=h+32
goto ae
x:cd= *_i32(a,uint32(w))
if l0==cd{goto af
}
a0=b
ag:a1=w+12
aa=a0
goto y
af:Z= *_i32(a,uint32(w)+4)
if uint32(Z)<uint32(b){goto ah
}
aY=b
ai:if uint32(d)<uint32(Z){goto aj
}
aZ=b
ak:a0=aZ
goto ag
ah:aY=Z
goto ai
aj:aZ=aY
goto ak
A:ab= *_i32(a,uint32(l+4))
if uint32(ab)<uint32(x){goto al
}
a2=x
am:if uint32(d)<uint32(ab){goto an
}
a3=x
ao:y=a3
goto B
al:a2=ab
goto am
an:a3=a2
goto ao
C:ac= *_i32(a,uint32(l+16))
if uint32(ac)<uint32(y){goto ap
}
a4=y
aq:if uint32(d)<uint32(ac){goto ar
}
a5=y
as:ad=a5
goto D
ap:a4=ac
goto aq
ar:a5=a4
goto as
F:cG= *_i64(a,uint32(n)+32)
*_i32(a,uint32(i)+8)=a9
*_i64(a,uint32(i))=cG
bD= *_i64(a,uint32(n)+48)
*_i64(a,uint32(i)+16)=bD
cg= *_i32(a,uint32(n)+56)
*_i32(a,uint32(i)+24)=cg
ch= *_i32(a,uint32(l0)+12)
ba=(ch|base.I32_wrap_i64(bD))<<2
ci= *_i32(a,uint32(l0)+16)
cj= *_i32(a,uint32(ba+ci))
*_i32(a,uint32(i)+12)=cj
ck= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ck+ba))=e<<5
bb= *_i32(a,uint32(l0)+32)
if uint32(bb)<=uint32(e){goto i
}
if uint32(z)<uint32(bb){goto i
}
*_i32(a,uint32(l0)+32)=e
i:if uint32(z)<uint32(A){goto at
}
f= *(*int32)(unsafe.Add(a,_consts[43]))
J=12
B=f+J
af= *(*int32)(unsafe.Add(a,_consts[42]))
bc=af*J
bd=f+bc
ag=bc-J
cm=base.I32_div_u_s(ag,J)
be=cm&1
C=A
au:cn=int32(*_u8(a,uint32(l0)+10))
if cn==0{goto j
}
if af==0{goto av
}
if be!=0{K=f
goto c
}
co= *_i32(a,uint32(f))
if co!=l0{K=B
goto c
}
cp= *_i32(a,uint32(f)+4)
if cp!=C{K=B
goto c
}
*_i32(a,uint32(f)+4)=e
K=B
c:if uint32(ag)<12{goto j
}
o=K
aw:cq= *_i32(a,uint32(o))
if cq!=l0{goto k
}
bf=o+4
cr= *_i32(a,uint32(bf))
if cr!=C{goto k
}
*_i32(a,uint32(bf))=e
k:cs= *_i32(a,uint32(o+12))
if cs!=l0{goto l
}
bg=o+16
ct= *_i32(a,uint32(bg))
if ct!=C{goto l
}
*_i32(a,uint32(bg))=e
l:bh=o+24
if bh!=bd{o=bh
goto aw
}
j:g= *_i32(a,uint32(l0)+20)
if af==0{goto ax
}
ah=C+1
if be!=0{aj=f
L=g
goto m
}
cu= *_i32(a,uint32(f))
if cu!=l0{aj=B
L=g
goto m
}
ai= *_i32(a,uint32(f)+4)
if uint32(ai)<uint32(g){goto ay
}
bi=g
az:if uint32(ai)<uint32(ah){goto aA
}
bj=bi
aB:aj=B
L=bj
m:if uint32(ag)<12{N=g
q=L
goto d
}
D=L
p=aj
aC:cv= *_i32(a,uint32(p))
if l0==cv{goto aD
}
E=D
aE:cw= *_i32(a,uint32(p+12))
if l0==cw{goto aF
}
am=E
aG:bo=p+24
if bo!=bd{D=am
p=bo
goto aC
}
N=g
q=am
d:if uint32(q)<=uint32(z){C=q
goto au
}
bq=N
br=q
aH:bs=i+32
an=bq
bt=br
ao=e+1
goto G
at:cl= *_i32(a,uint32(l0)+20)
bq=cl
br=A
goto aH
av:bp= *_i32(a,uint32(l0)+20)
N=bp
q=bp
goto d
ax:N=g
q=g
goto d
ay:bi=ai
goto az
aA:bj=g
goto aB
aD:ak= *_i32(a,uint32(p+4))
if uint32(ak)<uint32(D){goto aI
}
bk=D
aJ:if uint32(ak)<uint32(ah){goto aK
}
bl=bk
aL:E=bl
goto aE
aI:bk=ak
goto aJ
aK:bl=D
goto aL
aF:al= *_i32(a,uint32(p+16))
if uint32(al)<uint32(E){goto aM
}
bm=E
aN:if uint32(al)<uint32(ah){goto aO
}
bn=bm
aP:am=bn
goto aG
aM:bm=al
goto aN
aO:bn=E
goto aP
I:cz= *_i32(a,uint32(r))
if cz!=l0{goto n
}
cA= *_i32(a,uint32(r)+4)
if cA!=u{goto n
}
*_i32(a,uint32(r)+4)=O
n:by=r+12
goto J
}
func Fn14840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var I,J,n,aL,aM,o,p,aN,b6,aO,b7,aP,K,q,aQ,aR int32
var L,b8,aS,b9,aT,N,O,r,aU,aV,aW,aX,P,aY,ca,aZ int32
var s,cb,k,cc,a0,b,a1,Q,cd,a2,ce,cf,a3,a4,R,a5 int32
var e,t,f,S,a6,T,U,g,a7,a8,a9,ba,bb,V,bc,u int32
var W,cg,ch,bd,X,be,bf,v,Y,w,Z,aa,ci,cj,bg,ck int32
var cl,ab,ac,x,bh,ad,bi,bj,c,y,bk,l,ae,af,z,A int32
var d,B,bl,cm,bm,bn,cn,bo,co,bp,ag,bq,cp,cq,ah,cr int32
var br,bs,bt,cs,ai,bu,aj,ct,ak,cu,bv,bw,al,bx,C,am int32
var cv,cw,by,an,D,h,bz,bA,bB,ao,bC,bD,ap,bE,aq,cx int32
var cy,bF,ar,bG,i,E,j,bH,as,at,cz,cA,bI,au,bJ,bK int32
var F,av,aw,G,ax,cB,cC,cD,cE,ay,az,H,bL,aA,bM,bN int32
var bO,bP,bQ,aB,aC,bR,bS,cF,bT,aD,bU,aE,cG,bV,bW,aF int32
var bX,aG,cH,bY,bZ,aH,b0,aI,b1,b2,b3,b4,aJ,b5,aK int32
if uint32(l1)<5{aK= -70
goto a
}
I=l2+4
J=1
n=int32(*_u16(a,uint32(l2)))
if n!=0{goto e
}
aL=J
f:aM=I+aL<<2
o=1
p=l9-o
aN=l3+p
b6=int32(*_u8(a,uint32(aN)))
aO=aM+b6<<3
b7= *_i32(a,uint32(aO))
aP= *_i32(a,uint32(aO)+4)
K=l4+4
q=int32(*_u16(a,uint32(l4)))
if q!=0{goto g
}
aQ=o
h:aR=K+aQ<<2
L=l5+p
b8=int32(*_u8(a,uint32(L)))
aS=aR+b8<<3
b9= *_i32(a,uint32(aS))
aT= *_i32(a,uint32(aS)+4)
N=l6+4
O=1
r=int32(*_u16(a,uint32(l6)))
if r!=0{goto i
}
aU=O
j:aV=2
aW=N+aU<<(uint(aV)%32)
aX=int32(*_u8(a,uint32(l7+p)))
P=3
aY=aW+aX<<(uint(P)%32)
ca= *_i32(a,uint32(aY))
aZ= *_i32(a,uint32(aY)+4)
s=int32(*_u8(a,uint32(aX)+uint32(_consts[44])))
cb= *_i32(a,uint32(s<<(uint(aV)%32))+uint32(_consts[45]))
k=l8+p<<(uint(P)%32)
cc=int32(*_u16(a,uint32(k)+4))
a0=cb&cc
*_i32(a,uint32(l0))=a0
b=l0+l1-4
a1=l0+int32(uint32(s)>>(uint(P)%32))
if uint32(b)<uint32(a1){goto k
}
Q=a1
l:cd=int32(*_u8(a,uint32(aN)))
a2=int32(*_u8(a,uint32(cd)+uint32(_consts[46])))
ce= *_i32(a,uint32(a2<<2)+uint32(_consts[45]))
cf=int32(*_u16(a,uint32(k)+6))
a3=s&7
a4=int32(int64(ce&cf<<(uint(a3)%32))|int64(int32(uint32(a0)>>(uint(s&248)%32))))
*_i32(a,uint32(Q))=a4
R=a2+a3
a5=Q+int32(uint32(R)>>3)
if uint32(b)<uint32(a5){goto m
}
e=a5
n:t=int32(uint32(a4)>>(uint(R&504)%32))
f=R&7
S=32768
a6=aZ+S
T= -65536
U=16
g=1
a7=int32(*_u16(a,uint32(N+(a6&T-aZ)>>(uint(int32(uint32(a6)>>(uint(U)%32)))%32)<<(uint(g)%32)+ca<<(uint(g)%32))))
a8=aT+S
a9=int32(*_u16(a,uint32(K+(a8&T-aT)>>(uint(int32(uint32(a8)>>(uint(U)%32)))%32)<<(uint(g)%32)+b9<<(uint(g)%32))))
ba=aP+S
bb=int32(*_u16(a,uint32(I+(ba&T-aP)>>(uint(int32(uint32(ba)>>(uint(U)%32)))%32)<<(uint(g)%32)+b7<<(uint(g)%32))))
if l10!=0{goto o
}
bg=int32(*_u8(a,uint32(L)))
ck= *_i32(a,uint32(bg<<2)+uint32(_consts[45]))
cl= *_i32(a,uint32(k))
ab=int32(int64(ck&cl<<(uint(f)%32))|int64(t))
ac=e
x=f+bg
p: *_i32(a,uint32(ac))=ab
bh=ac+int32(uint32(x)>>3)
if uint32(b)<uint32(bh){goto q
}
ad=bh
r:bi=x&7
bj=int32(uint32(ab)>>(uint(x&504)%32))
if 2<=uint32(l9){goto s
}
bP=a7
bQ=bj
aB=ad
aC=bi
bR=bb
bS=a9
t:cF= *_i32(a,uint32(n<<2)+uint32(_consts[45]))
bT=int32(int64(cF&bR<<(uint(aC)%32))|int64(bQ))
*_i32(a,uint32(aB))=bT
aD=aC+n
bU=aB+int32(uint32(aD)>>3)
if uint32(b)<uint32(bU){goto u
}
aE=bU
v:cG= *_i32(a,uint32(q<<2)+uint32(_consts[45]))
bV=aD&7
bW=int32(int64(int32(uint32(bT)>>(uint(aD&131064)%32)))|int64(cG&bS<<(uint(bV)%32)))
*_i32(a,uint32(aE))=bW
aF=bV+q
bX=aE+int32(uint32(aF)>>3)
if uint32(b)<uint32(bX){goto w
}
aG=bX
x:cH= *_i32(a,uint32(r<<2)+uint32(_consts[45]))
bY=aF&7
bZ=int32(int64(cH&bP<<(uint(bY)%32))|int64(int32(uint32(bW)>>(uint(aF&131064)%32))))
*_i32(a,uint32(aG))=bZ
aH=bY+r
b0=aG+int32(uint32(aH)>>3)
if uint32(b)<uint32(b0){goto y
}
aI=b0
z:b1=1
b2=aH&7
*_i32(a,uint32(aI))=int32(int64(int32(uint32(bZ)>>(uint(aH&131064)%32)))|int64(b1<<(uint(b2)%32)))
b3=b2+b1
b4=aI+int32(uint32(b3)>>3)
if uint32(b)<uint32(b4){goto A
}
aJ=b4
B:if uint32(aJ)<uint32(b){goto C
}
b:aK= -70
a:return aK
e:aL=J<<(uint(n-J)%32)
goto f
g:aQ=o<<(uint(q-o)%32)
goto h
i:aU=O<<(uint(r-O)%32)
goto j
k:Q=b
goto l
m:e=b
goto n
o:V=24
bc=0
u=int32(*_u8(a,uint32(L)))
if uint32(u)<uint32(V){goto D
}
if u==24{v=f
Y=e
w=V
Z=bc
aa=t
goto c
}
W=u-24
cg= *_i32(a,uint32(W<<2)+uint32(_consts[45]))
ch= *_i32(a,uint32(k))
bd=int32(int64(cg&ch<<(uint(f)%32))|int64(t))
*_i32(a,uint32(e))=bd
X=f+W
be=e+int32(uint32(X)>>3)
if uint32(b)<uint32(be){goto E
}
bf=be
F:v=X&7
Y=bf
w=V
Z=W
aa=int32(uint32(bd)>>(uint(X&-8)%32))
c:ci= *_i32(a,uint32(w<<2)+uint32(_consts[45]))
cj= *_i32(a,uint32(k))
ab=int32(int64(ci&int32(uint32(cj)>>(uint(Z)%32))<<(uint(v)%32))|int64(aa))
ac=Y
x=v+w
goto p
D:v=f
Y=e
w=u
Z=bc
aa=t
goto c
E:bf=b
goto F
q:ad=b
goto r
s:c=l9<<3+l8-16
y=a7
bk=bj
l=l9-2
ae=ad
af=bi
z=bb
A=a9
G:d=int32(*_u8(a,uint32(l5+l)))
B=3
bl=aR+d<<(uint(B)%32)
cm= *_i32(a,uint32(bl))
bm=int32(*_u8(a,uint32(l3+l)))
bn=aM+bm<<(uint(B)%32)
cn= *_i32(a,uint32(bn))
bo=int32(*_u8(a,uint32(l+l7)))
co= *_i32(a,uint32(bl)+4)
bp=16
ag=int32(uint32(co+A)>>(uint(bp)%32))
bq=2
cp= *_i32(a,uint32(ag<<(uint(bq)%32))+uint32(_consts[45]))
cq= *_i32(a,uint32(bn)+4)
ah=int32(uint32(cq+z)>>(uint(bp)%32))
cr= *_i32(a,uint32(ah<<(uint(bq)%32))+uint32(_consts[45]))
br=af+ag
bs=int32(int64(int32(int64(cp&A<<(uint(af)%32))|int64(bk)))|int64(cr&z<<(uint(br)%32)))
*_i32(a,uint32(ae))=bs
bt=aW+bo<<(uint(B)%32)
cs= *_i32(a,uint32(bt))
ai=br+ah
bu=ae+int32(uint32(ai)>>(uint(B)%32))
if uint32(b)<uint32(bu){goto H
}
aj=bu
I:ct= *_i32(a,uint32(bt)+4)
ak=int32(uint32(ct+y)>>16)
cu= *_i32(a,uint32(ak<<2)+uint32(_consts[45]))
bv=ai&7
bw=int32(int64(cu&y<<(uint(bv)%32))|int64(int32(uint32(bs)>>(uint(ai&262136)%32))))
*_i32(a,uint32(aj))=bw
al=ak+bv
bx=aj+int32(uint32(al)>>3)
if uint32(b)<uint32(bx){goto J
}
C=bx
K:am=int32(*_u8(a,uint32(bo)+uint32(_consts[44])))
cv= *_i32(a,uint32(am<<2)+uint32(_consts[45]))
cw=int32(*_u16(a,uint32(c+4)))
by=al&7
an=int32(int64(cv&cw<<(uint(by)%32))|int64(int32(uint32(bw)>>(uint(al&131064)%32))))
D=am+by
h=1
bz=int32(*_u16(a,uint32(I+int32(uint32(z)>>(uint(ah)%32))<<(uint(h)%32)+cn<<(uint(h)%32))))
bA=int32(*_u16(a,uint32(K+int32(uint32(A)>>(uint(ag)%32))<<(uint(h)%32)+cm<<(uint(h)%32))))
bB=int32(*_u16(a,uint32(N+int32(uint32(y)>>(uint(ak)%32))<<(uint(h)%32)+cs<<(uint(h)%32))))
ao=int32(*_u8(a,uint32(bm)+uint32(_consts[46])))
if uint32(ao+am)<25{goto L
}
*_i32(a,uint32(C))=an
bC=C+int32(uint32(D)>>3)
if uint32(b)<uint32(bC){goto M
}
bD=bC
N:ap=bD
bE=int32(uint32(an)>>(uint(D&504)%32))
aq=D&7
O:cx= *_i32(a,uint32(ao<<2)+uint32(_consts[45]))
cy=int32(*_u16(a,uint32(c+6)))
bF=int32(int64(cx&cy<<(uint(aq)%32))|int64(bE))
*_i32(a,uint32(ap))=bF
ar=ao+aq
bG=ap+int32(uint32(ar)>>3)
if uint32(b)<uint32(bG){goto P
}
i=bG
Q:E=int32(uint32(bF)>>(uint(ar&1016)%32))
j=ar&7
if l10!=0{goto R
}
cD= *_i32(a,uint32(d<<2)+uint32(_consts[45]))
cE= *_i32(a,uint32(c))
ay=i
az=int32(int64(cD&cE<<(uint(j)%32))|int64(E))
H=j+d
S: *_i32(a,uint32(ay))=az
bL=ay+int32(uint32(H)>>3)
if uint32(b)<uint32(bL){goto T
}
aA=bL
U:bM=H&7
bN=int32(uint32(az)>>(uint(H&504)%32))
bO=l-1
if uint32(bO)<uint32(l9){c=c-8
y=bB
bk=bN
l=bO
ae=aA
af=bM
z=bz
A=bA
goto G
}
bP=bB
bQ=bN
aB=aA
aC=bM
bR=bz
bS=bA
goto t
H:aj=b
goto I
J:C=b
goto K
L:ap=C
bE=an
aq=D
goto O
M:bD=b
goto N
P:i=b
goto Q
R:bH=0
if uint32(d)<24{goto V
}
as=24
if d==as{F=j
av=i
aw=E
G=as
ax=bH
goto d
}
at=d-24
cz= *_i32(a,uint32(at<<2)+uint32(_consts[45]))
cA= *_i32(a,uint32(c))
bI=int32(int64(cz&cA<<(uint(j)%32))|int64(E))
*_i32(a,uint32(i))=bI
au=j+at
bJ=i+int32(uint32(au)>>3)
if uint32(b)<uint32(bJ){goto W
}
bK=bJ
X:F=au&7
av=bK
aw=int32(uint32(bI)>>(uint(au&-8)%32))
G=as
ax=at
d:cB= *_i32(a,uint32(G<<2)+uint32(_consts[45]))
cC= *_i32(a,uint32(c))
ay=av
az=int32(int64(cB&int32(uint32(cC)>>(uint(ax)%32))<<(uint(F)%32))|int64(aw))
H=F+G
goto S
V:F=j
av=i
aw=E
G=d
ax=bH
goto d
W:bK=b
goto X
T:aA=b
goto U
u:aE=b
goto v
w:aG=b
goto x
y:aI=b
goto z
A:aJ=b
goto B
C:b5=aJ+base.B2i32(b3&7!=0)-l0
if b5!=0{aK=b5
goto a
}
goto b
goto b
}
func Fn15325(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var P,dy,dz,dA,E,bG,dB,Q,bH,dC,bI,k,f,v,dD,e int32
var i,dE,bJ,bK,dF,bL,aw,dG,B,bM,bN,R,S,T,dH,U int32
var dI,bO,bP,bQ,bR,ax,bS,bT,bU,ay,bV,bW,bX,bY,V,az int32
var bZ,aA,b0,b1,b2,aB,b3,b4,aC,aD,aE,b5,b6,aF,aG,aH int32
var b7,dJ,dK,dL,o,dM,dN,dO,dP,dQ,dR,dS,dT,F,W,X int32
var dU,Y,dV,b8,b9,ca,cb,aI,cc,cd,ce,aJ,cf,cg,ch,ci int32
var Z,aK,cj,aL,ck,cl,cm,aM,cn,co,aN,aO,aP,cp,cq,aQ int32
var aR,aS,cr,dW,dX,dY,s,dZ,d0,aT,d1,d2,cs,d3,d4,d5 int32
var d,d6,ct,d7,d8,d9,cu,ea,eb,ec,g,ed,ee,cv,ef,eg int32
var aU,eh,ei,ej,cw,ek,el,em,aa,en,ab,cx,eo,ep,c,eq int32
var er,w,es,j,aV,et,b,eu,ev,aW,ew,cy,p,C,ex,aX int32
var ey,cz,h,x,y,ez,aY,aZ,a0,cA,eA,cB,G,a1,eB,a2 int32
var a3,a4,cC,eC,cD,H,ac,eD,a5,ad,eE,eF,cE,eG,eH,a6 int32
var eI,a7,a8,a9,cF,eJ,cG,I,eK,ba,eL,bb,bc,bd,cH,eM int32
var cI,J,ae,eN,be,af,eO,eP,cJ,eQ,eR,K,cK,l,cL,q int32
var eS,r,eT,eU,eV,eW,bf,eX,eY,eZ,L,e0,cM,ag,ah,ai int32
var e1,aj,e2,cN,cO,cP,cQ,bg,cR,cS,cT,bh,cU,cV,cW,cX int32
var ak,bi,cY,bj,cZ,c0,c1,bk,c2,c3,bl,bm,bn,c4,c5,bo int32
var bp,bq,c6,e3,e4,e5,t,al,am,br,bs,c7,e6,c8,N,e7 int32
var c9,an,e8,e9,n,da,ao,ap,aq,fa,ar,fb,db,dc,dd,de int32
var bt,df,dg,dh,bu,di,dj,dk,dl,as,bv,dm,bw,dn,do,dp int32
var bx,dq,dr,by,bz,bA,ds,dt,bB,bC,bD,du,fc,fd,fe,u int32
var at,au,bE,bF,dv,ff,dw,O,fg,dx,av,fh,fi,D,fj,fk int32
var fl,z,fm int32
var A int64
_,_,_,_,_,_,_=d1,eE,eG,eO,eQ,e8,fh
P=0
dy=m.G0
dz=m.G4
if dy-dz<65536{goto G
}
dA=m.G0
E=dA-16
m.G0=E
if l0==0{goto c
}
bG= *_i32(a,uint32(l0)+8)
if bG==0{goto c
}
dB= *_i32(a,uint32(l0)+216)
switch dB-1{case 0:bI=44
goto w
case 1:goto H
default:}
Q=0
*_i32(a,uint32(E)+4)=Q
*_i32(a,uint32(E))=l1
bH=1
Fn15275(m,l0,bH,bH,3,l1,Q,Q,Q,9727677,E)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
c:m.G0=E+16
return
G:base.Wasm_trap_unreachable()
for{}
w:k=l0+108
f= *_i32(a,uint32(bI+bG))
v=0
dD=m.G0
e=dD-16
m.G0=e
*_i32(a,uint32(e)+12)=v
if f==v{c=v
goto d
}
if l1==0{c=v
goto d
}
switch l2-1{case 0,1:goto I
case 2,3:goto J
default:c=v
}
d:m.G0=e+16
if c==0{goto K
}
L:eq= *_i32(a,uint32(l0)+104)
if eq==0{goto c
}
er= *_i32(a,uint32(l0)+12)
if er==0{goto c
}
w= *_i32(a,uint32(l0)+8)
if w==0{goto c
}
es= *_i32(a,uint32(w)+44)
if es==0{goto c
}
j=l0+108
aV=0
et=m.G0
b=et-96
m.G0=b
if w==aV{z=aV
goto e
}
eu= *_i32(a,uint32(w)+44)
if eu==0{goto M
}
N:if c==0{goto O
}
aW=1
ew= *_i32(a,uint32(c)+36)
if ew!=3{q=aW
goto j
}
cy= *_i32(a,uint32(c)+40)
if cy==0{q=aW
goto j
}
p=cy
C=aW
P:ex= *_i32(a,uint32(p))
if ex!=4{q=C
goto j
}
aX= *_i32(a,uint32(p)+12)
if aX==0{q=C
goto j
}
ey= *_i32(a,uint32(aX))
if ey!=2{l=C
goto b
}
cz= *_i32(a,uint32(p)+16)
if cz==0{l=C
goto b
}
h= *_i32(a,uint32(aX)+8)
x=cz
y=C
Q:ez= *_i32(a,uint32(x))
if ez==2{goto R
}
a6= *_i32(a,uint32(x)+12)
if a6==0{l=y
goto b
}
eI= *_i32(a,uint32(a6))
if eI!=2{l=y
goto b
}
a7= *_i32(a,uint32(a6)+8)
if a7==h{goto S
}
if a7==0{goto T
}
if h==0{goto U
}
a8=a7
a9=h
V:cF=int32(*_u8(a,uint32(a8)))
eJ=int32(*_u8(a,uint32(a9)))
if cF!=eJ{goto W
}
cG=1
if cF!=0{a8=a8+cG
a9=a9+cG
goto V
}
I=1
k:if I==0{K=y
goto v
}
eK= *_i32(a,uint32(x)+12)
ba= *_i32(a,uint32(eK)+24)
eL= *_i32(a,uint32(p)+12)
bb= *_i32(a,uint32(eL)+24)
if ba==bb{goto X
}
if ba==0{goto Y
}
if bb==0{goto Z
}
bc=ba
bd=bb
aa:cH=int32(*_u8(a,uint32(bc)))
eM=int32(*_u8(a,uint32(bd)))
if cH!=eM{goto ab
}
cI=1
if cH!=0{bc=bc+cI
bd=bd+cI
goto aa
}
J=1
l:if J==0{K=y
goto v
}
ae= *_i32(a,uint32(c)+8)
eN= *_i32(a,uint32(p)+12)
be= *_i32(a,uint32(eN)+24)
if be==0{goto ac
}
*_i32(a,uint32(b)+88)=h
*_i32(a,uint32(b)+84)=be
*_i32(a,uint32(b)+80)=ae
cJ=0
eQ=Fn15486(m,j,c,503,2,ae,be,h,cJ,9733210,b+80)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
K=cJ
v:cK= *_i32(a,uint32(x)+16)
if cK!=0{x=cK
y=K
goto Q
}
l=K
b:cL= *_i32(a,uint32(p)+16)
if cL!=0{p=cL
C=l
goto P
}
q=l
j:eS= *_i32(a,uint32(c)+8)
r=Fn15349(m,eS,b+92)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
if r==0{goto ad
}
cM= *_i32(a,uint32(w)+44)
if cM==0{n=q
goto h
}
ag= *_i32(a,uint32(cM)+40)
ah= *_i32(a,uint32(b)+92)
ai=0
e1=m.G0
aj=e1-16
m.G0=aj
if ag==ai{t=ai
goto m
}
if r==0{t=ai
goto m
}
e2= *_i32(a,uint32(ag)+4)
if e2==0{t=ai
goto m
}
cN= *_i32(a,uint32(ag)+16)
cO=base.I32_rotl(cN,int32(15))
cP=cN^15104
cQ=int32(*_u8(a,uint32(r)))
if cQ!=0{goto ae
}
cW=cO
cX=cP
af:ak=cX*9
bi=base.I32_rotl(cW+ak,int32(7))*5
if ah==0{bl=bi
bm=ak
goto x
}
cY=int32(*_u8(a,uint32(ah)))
if cY==0{bl=bi
bm=ak
goto x
}
bj=ah+1
cZ=cY
c0=bi
c1=ak
ag:bk=(c1+cZ&255)*9
c2=base.I32_rotl(bk+c0,int32(7))*5
c3=int32(*_u8(a,uint32(bj)))
if c3!=0{bj=bj+1
cZ=c3
c0=c2
c1=bk
goto ag
}
bl=c2
bm=bk
x:bn=0
c4=bm*9
c5=5
bo=base.I32_rotl(bl+c4,int32(7))*c5
bp=bo^c4+base.I32_rotl(bo,int32(14))
bq=bp^bo+base.I32_rotl(bp,int32(26))
c6=bq^bp+base.I32_rotl(bq,c5)
e3=Fn15170(m,ag,r,ah,bn,c6^bq+base.I32_rotl(c6,int32(24)),aj+12)
a=m.M
e4= *_i32(a,uint32(aj)+12)
if e4==bn{t=bn
goto m
}
e5= *_i32(a,uint32(e3)+16)
t=e5
m:m.G0=aj+16
if t==0{n=q
goto h
}
if c==t{n=q
goto h
}
al= *_i32(a,uint32(t)+48)
am= *_i32(a,uint32(c)+48)
if al!=am{goto ah
}
ai:e7= *_i32(a,uint32(t)+36)
if e7==0{n=q
goto h
}
c9= *_i32(a,uint32(c)+8)
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=c9
an=0
e8=Fn15486(m,j,c,509,2,c9,an,an,an,9735256,b+16)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
n=an
h:da= *_i32(a,uint32(w)+48)
if da==0{D=n
goto i
}
ao= *_i32(a,uint32(da)+40)
ap= *_i32(a,uint32(b)+92)
aq=0
fa=m.G0
ar=fa-16
m.G0=ar
if ao==aq{u=aq
goto n
}
if r==0{u=aq
goto n
}
fb= *_i32(a,uint32(ao)+4)
if fb==0{u=aq
goto n
}
db= *_i32(a,uint32(ao)+16)
dc=base.I32_rotl(db,int32(15))
dd=db^15104
de=int32(*_u8(a,uint32(r)))
if de!=0{goto aj
}
dk=dc
dl=dd
ak:as=dl*9
bv=base.I32_rotl(dk+as,int32(7))*5
if ap==0{by=bv
bz=as
goto y
}
dm=int32(*_u8(a,uint32(ap)))
if dm==0{by=bv
bz=as
goto y
}
bw=ap+1
dn=dm
do=bv
dp=as
al:bx=(dp+dn&255)*9
dq=base.I32_rotl(bx+do,int32(7))*5
dr=int32(*_u8(a,uint32(bw)))
if dr!=0{bw=bw+1
dn=dr
do=dq
dp=bx
goto al
}
by=dq
bz=bx
y:bA=0
ds=bz*9
dt=5
bB=base.I32_rotl(by+ds,int32(7))*dt
bC=bB^ds+base.I32_rotl(bB,int32(14))
bD=bC^bB+base.I32_rotl(bC,int32(26))
du=bD^bC+base.I32_rotl(bD,dt)
fc=Fn15170(m,ao,r,ap,bA,du^bD+base.I32_rotl(du,int32(24)),ar+12)
a=m.M
fd= *_i32(a,uint32(ar)+12)
if fd==bA{u=bA
goto n
}
fe= *_i32(a,uint32(fc)+16)
u=fe
n:m.G0=ar+16
if u==0{D=n
goto i
}
if c==u{D=n
goto i
}
at= *_i32(a,uint32(u)+48)
au= *_i32(a,uint32(c)+48)
if at!=au{goto am
}
an:fg= *_i32(a,uint32(u)+36)
if fg==0{D=n
goto i
}
dx= *_i32(a,uint32(c)+8)
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=dx
av=0
fh=Fn15486(m,j,c,509,2,dx,av,av,av,9735256,b)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
D=av
i:fj= *_i32(a,uint32(b)+92)
fk= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[fk].(func(*base.Module,int32))(m,fj)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
z=D
e:m.G0=b+96
fm= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=fm&z
goto c
H:bI=48
goto w
a:return
z:i=Fn15349(m,l1,e+12)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if i==0{goto f
}
bJ= *_i32(a,uint32(f)+40)
if bJ==0{goto ao
}
B=bJ
ap:bM= *_i32(a,uint32(f)+32)
if bM==0{F=P
goto o
}
bN= *_i32(a,uint32(bM)+44)
if bN==0{F=P
goto o
}
R= *_i32(a,uint32(bN)+40)
S= *_i32(a,uint32(e)+12)
T=0
dH=m.G0
U=dH-16
m.G0=U
if R==T{o=T
goto p
}
if i==0{o=T
goto p
}
dI= *_i32(a,uint32(R)+4)
if dI==0{o=T
goto p
}
bO= *_i32(a,uint32(R)+16)
bP=base.I32_rotl(bO,int32(15))
bQ=bO^15104
bR=int32(*_u8(a,uint32(i)))
if bR!=0{goto aq
}
bX=bP
bY=bQ
ar:V=bY*9
az=base.I32_rotl(bX+V,int32(7))*5
if S==0{aC=az
aD=V
goto A
}
bZ=int32(*_u8(a,uint32(S)))
if bZ==0{aC=az
aD=V
goto A
}
aA=S+1
b0=bZ
b1=az
b2=V
as:aB=(b2+b0&255)*9
b3=base.I32_rotl(aB+b1,int32(7))*5
b4=int32(*_u8(a,uint32(aA)))
if b4!=0{aA=aA+1
b0=b4
b1=b3
b2=aB
goto as
}
aC=b3
aD=aB
A:aE=0
b5=aD*9
b6=5
aF=base.I32_rotl(aC+b5,int32(7))*b6
aG=aF^b5+base.I32_rotl(aF,int32(14))
aH=aG^aF+base.I32_rotl(aG,int32(26))
b7=aH^aG+base.I32_rotl(aH,b6)
dJ=Fn15170(m,R,i,S,aE,b7^aH+base.I32_rotl(b7,int32(24)),U+12)
a=m.M
dK= *_i32(a,uint32(U)+12)
if dK==aE{o=aE
goto p
}
dL= *_i32(a,uint32(dJ)+16)
o=dL
p:m.G0=U+16
if o==0{F=P
goto o
}
dM= *_i32(a,uint32(o)+36)
if dM!=0{F=P
goto o
}
dN= *_i32(a,uint32(o)+44)
*_i32(a,uint32(o)+44)=0
dO= *_i32(a,uint32(f)+32)
dP= *_i32(a,uint32(dO)+44)
dQ= *_i32(a,uint32(dP)+40)
dR= *_i32(a,uint32(e)+12)
Fn15187(m,dQ,i,dR)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn15490(m,o)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
F=dN
o:W= *_i32(a,uint32(e)+12)
X=0
dU=m.G0
Y=dU-16
m.G0=Y
if B==X{s=X
goto q
}
if i==0{s=X
goto q
}
dV= *_i32(a,uint32(B)+4)
if dV==0{s=X
goto q
}
b8= *_i32(a,uint32(B)+16)
b9=base.I32_rotl(b8,int32(15))
ca=b8^15104
cb=int32(*_u8(a,uint32(i)))
if cb!=0{goto at
}
ch=b9
ci=ca
au:Z=ci*9
aK=base.I32_rotl(ch+Z,int32(7))*5
if W==0{aN=aK
aO=Z
goto B
}
cj=int32(*_u8(a,uint32(W)))
if cj==0{aN=aK
aO=Z
goto B
}
aL=W+1
ck=cj
cl=aK
cm=Z
av:aM=(cm+ck&255)*9
cn=base.I32_rotl(aM+cl,int32(7))*5
co=int32(*_u8(a,uint32(aL)))
if co!=0{aL=aL+1
ck=co
cl=cn
cm=aM
goto av
}
aN=cn
aO=aM
B:aP=0
cp=aO*9
cq=5
aQ=base.I32_rotl(aN+cp,int32(7))*cq
aR=aQ^cp+base.I32_rotl(aQ,int32(14))
aS=aR^aQ+base.I32_rotl(aR,int32(26))
cr=aS^aR+base.I32_rotl(aS,cq)
dW=Fn15170(m,B,i,W,aP,cr^aS+base.I32_rotl(cr,int32(24)),Y+12)
a=m.M
dX= *_i32(a,uint32(Y)+12)
if dX==aP{s=aP
goto q
}
dY= *_i32(a,uint32(dW)+16)
s=dY
q:m.G0=Y+16
if s!=0{goto aw
}
d5= *(*int32)(unsafe.Add(a,_consts[48]))
d=m.T0[d5].(func(*base.Module,int32)int32)(m,56)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if d==0{goto f
}
A=0
*_i64(a,uint32(d))=A
*_i64(a,uint32(d)+48)=A
*_i64(a,uint32(d)+40)=A
*_i64(a,uint32(d)+32)=A
*_i64(a,uint32(d)+24)=A
*_i64(a,uint32(d)+16)=A
*_i64(a,uint32(d)+8)=A
*_i32(a,uint32(d)+4)=15
ct=Fn15578(m,i)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
*_i32(a,uint32(d)+8)=ct
if ct==0{goto ax
}
cu= *_i32(a,uint32(e)+12)
*_i32(a,uint32(d)+48)=cu
*_i32(a,uint32(e)+12)=0
ea=Fn15171(m,B,i,cu,d)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea<=0{goto ay
}
*_i32(a,uint32(d)+44)=F
g=d
C: *_i32(a,uint32(g)+36)=l2
if l3==0{goto D
}
if k==0{goto E
}
ed=int32(*_u8(a,uint32(k)+28))
if ed&2==0{goto E
}
*_i32(a,uint32(l3)+20)=1
*_i32(a,uint32(g)+40)=l3
D: *_i32(a,uint32(g)+20)=f
eg= *_i32(a,uint32(f)+32)
*_i32(a,uint32(g)+32)=eg
aU= *_i32(a,uint32(f)+16)
if aU==0{goto az
}
*_i32(a,uint32(g)+28)=aU
*_i32(a,uint32(aU)+24)=g
*_i32(a,uint32(f)+16)=g
ab=g
F:cx= *_i32(a,uint32(e)+12)
if cx==0{c=ab
goto d
}
eo= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[eo].(func(*base.Module,int32))(m,cx)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
c=ab
goto d
J:if l3==0{c=v
goto d
}
goto z
I:if l3==0{goto z
}
c=v
goto d
g:ab=0
goto F
f:if k!=0{goto aA
}
aa=0
Fn15147(m,aa,aa,aa,23,aa)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto g
ao:bK= *_i32(a,uint32(f)+32)
if bK!=0{goto aB
}
bL=0
aC:aw=Fn15164(m,0,bL)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if aw==0{goto f
}
*_i32(a,uint32(f)+40)=aw
B=aw
goto ap
aB:dF= *_i32(a,uint32(bK)+80)
bL=dF
goto aC
aq:ax=i+1
bS=bR
bT=bP
bU=bQ
aD:ay=(bU+bS&255)*9
bV=base.I32_rotl(ay+bT,int32(7))*5
bW=int32(*_u8(a,uint32(ax)))
if bW!=0{ax=ax+1
bS=bW
bT=bV
bU=ay
goto aD
}
bX=bV
bY=ay
goto ar
at:aI=i+1
cc=cb
cd=b9
ce=ca
aE:aJ=(ce+cc&255)*9
cf=base.I32_rotl(aJ+cd,int32(7))*5
cg=int32(*_u8(a,uint32(aI)))
if cg!=0{aI=aI+1
cc=cg
cd=cf
ce=aJ
goto aE
}
ch=cf
ci=aJ
goto au
aw:dZ= *_i32(a,uint32(s)+36)
if dZ!=0{goto aF
}
cs= *_i32(a,uint32(e)+12)
if cs==0{g=s
goto C
}
d3= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[d3].(func(*base.Module,int32))(m,cs)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
*_i32(a,uint32(e)+12)=0
g=s
goto C
aF:if k==0{goto g
}
d0=int32(*_u8(a,uint32(k)+28))
if d0&4==0{goto g
}
*_i64(a,uint32(e)+4)=0
*_i32(a,uint32(e))=l1
aT=0
d1=Fn15486(m,k,f,509,2,l1,aT,aT,aT,9735256,e)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
goto g
ax:d8= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[d8].(func(*base.Module,int32))(m,d)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto f
ay:Fn15490(m,d)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
goto f
E:ee= *_i32(a,uint32(f)+32)
cv=Fn15489(m,ee,l3)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
*_i32(a,uint32(g)+40)=cv
if cv==0{goto f
}
goto D
az: *_i32(a,uint32(f)+12)=g
*_i32(a,uint32(f)+16)=g
ab=g
goto F
aA:eh=int32(*_u8(a,uint32(k)+28))
if eh&2!=0{goto aG
}
cw=0
ek= *_i32(a,uint32(k)+4)
el= *_i32(a,uint32(k))
Fn15147(m,cw,ek,el,23,cw)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto g
aG:ei= *_i32(a,uint32(k))
Fn15273(m,ei)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
goto g
K: *_i32(a,uint32(l0)+100)=0
goto L
M:ev= *_i32(a,uint32(w)+48)
if ev==0{z=aV
goto e
}
goto N
O:z=1
goto e
R:aY= *_i32(a,uint32(x)+8)
if aY==h{goto aH
}
if aY==0{goto aI
}
if h==0{goto aJ
}
aZ=aY
a0=h
aK:cA=int32(*_u8(a,uint32(aZ)))
eA=int32(*_u8(a,uint32(a0)))
if cA!=eA{goto aL
}
cB=1
if cA!=0{aZ=aZ+cB
a0=a0+cB
goto aK
}
G=1
r:if G==0{l=y
goto b
}
a1= *_i32(a,uint32(x)+24)
eB= *_i32(a,uint32(p)+12)
a2= *_i32(a,uint32(eB)+24)
if a1==a2{goto aM
}
if a1==0{goto aN
}
if a2==0{goto aO
}
a3=a1
a4=a2
aP:cC=int32(*_u8(a,uint32(a3)))
eC=int32(*_u8(a,uint32(a4)))
if cC!=eC{goto aQ
}
cD=1
if cC!=0{a3=a3+cD
a4=a4+cD
goto aP
}
H=1
s:if H==0{l=y
goto b
}
ac= *_i32(a,uint32(c)+8)
eD= *_i32(a,uint32(p)+12)
a5= *_i32(a,uint32(eD)+24)
if a5==0{goto aR
}
*_i32(a,uint32(b)+56)=h
*_i32(a,uint32(b)+52)=a5
*_i32(a,uint32(b)+48)=ac
cE=0
eG=Fn15486(m,j,c,503,2,ac,a5,h,cE,9733298,b+48)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
l=cE
goto b
aH:G=1
goto r
aI:G=0
goto r
aJ:G=0
goto r
aL:G=0
goto r
aM:H=1
goto s
aN:H=0
goto s
aO:H=0
goto s
aQ:H=0
goto s
aR:ad=0
*_i32(a,uint32(b)+40)=ad
*_i32(a,uint32(b)+36)=h
*_i32(a,uint32(b)+32)=ac
eE=Fn15486(m,j,c,503,2,ac,h,ad,ad,9737502,b+32)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
l=ad
goto b
S:I=1
goto k
T:I=0
goto k
U:I=0
goto k
W:I=0
goto k
X:J=1
goto l
Y:J=0
goto l
Z:J=0
goto l
ab:J=0
goto l
ac:af=0
*_i32(a,uint32(b)+72)=af
*_i32(a,uint32(b)+68)=h
*_i32(a,uint32(b)+64)=ae
eO=Fn15486(m,j,c,503,2,ae,h,af,af,9736482,b- -64)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
K=af
goto v
ad:if j!=0{goto aS
}
L=0
Fn15147(m,L,L,L,23,L)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
z=L
goto e
aS:eU=int32(*_u8(a,uint32(j)+28))
if eU&2!=0{goto aT
}
bf=0
eX= *_i32(a,uint32(j)+4)
eY= *_i32(a,uint32(j))
Fn15147(m,bf,eX,eY,23,bf)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
z=bf
goto e
aT:eV= *_i32(a,uint32(j))
Fn15273(m,eV)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
z=0
goto e
ae:bg=r+1
cR=cQ
cS=cO
cT=cP
aU:bh=(cT+cR&255)*9
cU=base.I32_rotl(bh+cS,int32(7))*5
cV=int32(*_u8(a,uint32(bg)))
if cV!=0{bg=bg+1
cR=cV
cS=cU
cT=bh
goto aU
}
cW=cU
cX=bh
goto af
ah:if al==am{goto aV
}
if al==0{goto aW
}
if am==0{goto aX
}
br=al
bs=am
aY:c7=int32(*_u8(a,uint32(br)))
e6=int32(*_u8(a,uint32(bs)))
if c7!=e6{goto aZ
}
c8=1
if c7!=0{br=br+c8
bs=bs+c8
goto aY
}
N=1
t:if N==0{n=q
goto h
}
goto ai
aV:N=1
goto t
aW:N=0
goto t
aX:N=0
goto t
aZ:N=0
goto t
aj:bt=r+1
df=de
dg=dc
dh=dd
a0:bu=(dh+df&255)*9
di=base.I32_rotl(bu+dg,int32(7))*5
dj=int32(*_u8(a,uint32(bt)))
if dj!=0{bt=bt+1
df=dj
dg=di
dh=bu
goto a0
}
dk=di
dl=bu
goto ak
am:if at==au{goto a1
}
if at==0{goto a2
}
if au==0{goto a3
}
bE=at
bF=au
a4:dv=int32(*_u8(a,uint32(bE)))
ff=int32(*_u8(a,uint32(bF)))
if dv!=ff{goto a5
}
dw=1
if dv!=0{bE=bE+dw
bF=bF+dw
goto a4
}
O=1
u:if O==0{D=n
goto i
}
goto an
a1:O=1
goto u
a2:O=0
goto u
a3:O=0
goto u
a5:O=0
goto u
}
func Fn16912(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,ds,dt,du,O,dv,dw,dx,dy,dz,dA,dB,dC,bu,bv,dD int32
var bw,dE,dF,dG,dH,dI,bx,dJ,by,bz,dK,bA,dL,dM,dN,dO int32
var dP,dQ,dR,dS,dT,dU,bB,dV,dW,bC,P,dX,dY,dZ,d0,d1 int32
var d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,Q,R,ef int32
var bD,x,eg,eh,ei,ej,ek,el,em,en,eo,u,ep,bE,S,eq int32
var er,bF,es,et,eu,y,ev,ew,ex,bG,ey,g,T,ez,eA,eB int32
var z,i,eC,U,V,W,eD,bH,eE,X,G,bI,bJ,bK,Y,bL int32
var bM,Z,aa,bN,bO,ab,ac,bP,ad,ae,bQ,af,ag,bR,bS,bT int32
var bU,bV,bW,bX,bY,eF,ah,bZ,b0,ai,b1,aj,ak,b2,al,am int32
var b3,an,ao,b4,b5,ap,eG,B,eH,H,eI,eJ,eK,eL,eM,eN int32
var eO,eP,eQ,eR,eS,eT,eU,eV,eW,b6,aq,C,b7,b8,b9,eX int32
var ca,ar,D,as,cb,cc,eY,eZ,cd,ce,cf,cg,ch,I,at,au int32
var av,e0,ci,e1,aw,J,cj,ck,cl,ax,cm,cn,ay,az,co,cp int32
var aA,aB,cq,aC,aD,cr,aE,aF,cs,ct,cu,cv,cw,cx,cy,cz int32
var e2,aG,cA,cB,aH,cC,aI,aJ,cD,aK,aL,cE,aM,aN,cF,cG int32
var aO,e3,e4,e5,e6,e7,e8,e9,fa,fb,j,aP,aQ,fc,fd,fe int32
var k,v,cH,aR,cI,ff,c,cJ,w,fg,s,fh,e,fi,h,fj int32
var f,fk,fl,fm,fn,fo,fp,r,fq,fr,fs,ft,fu,fv,fw,fx int32
var fy,K,fz,fA,fB,fC,aS,aT,cK,l,n,o,p,q,fD,fE int32
var fF,fG,fH,fI,d,fJ,fK,aU,fL,aV,aW,aX,fM,cL,fN,aY int32
var L,cM,cN,cO,aZ,cP,cQ,a0,a1,cR,cS,a2,a3,cT,a4,a5 int32
var cU,a6,a7,cV,cW,cX,cY,cZ,c0,c1,c2,fO,a8,c3,c4,a9 int32
var c5,ba,bb,c6,bc,bd,c7,be,bf,c8,c9,bg,da,N,fP,fQ int32
var fR,bh,fS,db,bi,bj,dc,dd,de,fT,df,bk,E,bl,dg,dh int32
var fU,fV,di,dj,dk,dl,dm,fW,fX,dn,do,dp,bm,bn,bo,bp int32
var F,fY,fZ,f0,f1,f2,f3,f4,bq,f5,dq,f6,f7,dr,br,bs int32
var f8,bt,f9,ga,gb,t,A,gc int32
var gd,ge int64
b=0
ds=m.G0
dt=m.G4
if ds-dt<65536{goto z
}
du=m.G0
m.G0=du-32
O=0
*_i32(a,uint32(l0)+180)=O
dv= *_i32(a,uint32(l0)+116)
switch dv-13{case 0:goto A
default:case 3:goto B
case 5:goto C
case 7:goto D
case 34:goto E
}
b:t=2
e:A=t
g:gc=m.G0
m.G0=gc+32
return A
z:base.Wasm_trap_unreachable()
for{}
j:f9= *_i32(a,uint32(l0)+12)
ga= *_i32(a,uint32(f9)+116)
gb=int32(*_u8(a,uint32(ga)+40))
if gb&8==0{goto b
}
*_i32(a,uint32(l0)+2032)=1
goto b
B:Q= *_i32(a,uint32(l0)+704)
R= *_i32(a,uint32(l0)+700)
ef= *_i32(a,uint32(l0)+608)
bD= *_i32(a,uint32(ef)+16)
if bD&32!=0{goto F
}
if R!=0{goto m
}
if bD&8!=0{goto m
}
Fn17928(m)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
Fn17929(m,9121391,4076,8806184)
a=m.M
f4=m.ExcPending
if f4!=0{goto a
}
bq=0
Fn16899(m,l0,80,524550,bq,bq)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
br=bq
bs=Q
n:Fn18831(m,br,bs,9121391,4123)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
*_i64(a,uint32(l0)+700)=0
bt=0
o:if bt==0{t=O
goto e
}
goto b
E:eb=Fn16907(m,l0)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if eb!=1{goto G
}
ed=Fn16653(m,l0,1)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if ed!=0{goto b
}
A=0
goto g
D:dT=Fn16907(m,l0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if dT!=1{goto H
}
bB= *_i32(a,uint32(l0)+12)
dV= *_i32(a,uint32(bB)+116)
dW=int32(*_u8(a,uint32(dV)+40))
if dW&8!=0{goto b
}
bC= *_i32(a,uint32(bB))
if bC<772{goto b
}
if bC==65536{goto b
}
P=0
dX=Fn16951(m,l0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if dX==0{t=P
goto e
}
dZ= *_i32(a,uint32(l0)+2616)
if dZ==4{goto b
}
d0= *_i32(a,uint32(l0)+12)
d1= *_i32(a,uint32(d0)+116)
d2= *_i32(a,uint32(d1)+8)
d3=m.T0[d2].(func(*base.Module,int32,int32)int32)(m,l0,274)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3==0{t=P
goto e
}
d5=int32(*_u8(a,uint32(l0)+225))
if d5&32==0{goto b
}
d6= *_i32(a,uint32(l0)+12)
d7= *_i32(a,uint32(d6)+116)
d8= *_i32(a,uint32(d7)+8)
d9=m.T0[d8].(func(*base.Module,int32,int32)int32)(m,l0,273)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9!=0{goto b
}
t=P
goto e
C:bu= *_i32(a,uint32(l0)+12)
bv= *_i32(a,uint32(bu)+116)
dD=int32(*_u8(a,uint32(bv)+40))
if dD&8!=0{goto p
}
bw= *_i32(a,uint32(bu))
if bw<772{goto p
}
if bw!=65536{goto b
}
p:dE= *_i32(a,uint32(l0)+1856)
if dE==1{goto b
}
dF= *_i32(a,uint32(l0)+168)
if dF!=2{goto q
}
dG= *_i32(a,uint32(l0)+uint32(_consts[49]))
if dG==0{goto q
}
dH=Fn16651(m,l0,82)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
if dH!=0{goto b
}
A=0
goto g
A:dw= *_i32(a,uint32(l0)+168)
if dw!=2{goto r
}
dx= *_i32(a,uint32(l0)+uint32(_consts[49]))
if dx==0{goto r
}
dy=int32(*_u8(a,uint32(l0)+2010))
if dy&16!=0{goto j
}
dz=Fn16651(m,l0,82)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz==0{t=O
goto e
}
goto j
r:dB=Fn16907(m,l0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
if dB!=0{goto j
}
A=4
goto g
a:return 0
q:bx= *_i32(a,uint32(l0)+1896)
dJ= *_i32(a,uint32(l0)+608)
*_i32(a,uint32(bx)+716)=dJ
by=0
bz= *_i32(a,uint32(l0)+684)
if bz!=0{goto I
}
bA=0
J: *_i32(a,uint32(bx)+712)=bA
dL= *_i32(a,uint32(bv))
dM=m.T0[dL].(func(*base.Module,int32)int32)(m,l0)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if dM==0{t=by
goto e
}
dO= *_i32(a,uint32(l0)+12)
dP= *_i32(a,uint32(dO)+116)
dQ= *_i32(a,uint32(dP)+8)
dR=m.T0[dQ].(func(*base.Module,int32,int32)int32)(m,l0,18)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR!=0{goto b
}
t=by
goto e
I:dK= *_i32(a,uint32(bz))
bA=dK
goto J
H:A=5
goto g
G:A=4
goto g
F:x= *_i32(a,uint32(l0)+4)
eg= *_i32(a,uint32(l0)+2672)
eh= *_i32(a,uint32(l0)+2660)
ei=Fn19431(m,eg,eh)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei==0{S=b
goto s
}
ek= *_i32(a,uint32(l0)+2676)
el= *_i32(a,uint32(l0)+2672)
em= *_i32(a,uint32(l0)+2660)
en= *_i32(a,uint32(x))
eo= *_i32(a,uint32(x)+672)
u=Fn19430(m,ek,el,em,en,eo)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if u==0{S=b
goto s
}
bE= *_i32(a,uint32(l0)+2652)
if bE!=0{goto K
}
S=u
s:Fn17928(m)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
Fn17929(m,9124791,353,8510423)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
bF=0
Fn16899(m,l0,80,786691,bF,bF)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
do=S
L:dp=0
bm=do
bn=dp
bo=b
bp=b
F=dp
t:Fn17305(m,bp)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
Fn17305(m,bo)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if F!=0{goto M
}
N:Fn17305(m,bm)
a=m.M
f2=m.ExcPending
if f2!=0{goto a
}
if bn==0{br=R
bs=Q
goto n
}
bt=1
goto o
K:et= *_i32(a,uint32(l0)+32)
eu= *_i32(a,uint32(l0)+2640)
y=m.T0[bE].(func(*base.Module,int32,int32)int32)(m,et,eu)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if y==0{goto O
}
g= *_i32(a,uint32(l0)+2668)
T= *_i32(a,uint32(l0)+2656)
ez= *_i32(a,uint32(x))
eA= *_i32(a,uint32(x)+672)
eB=m.G0
z=eB-32
m.G0=z
if g==0{k=b
goto h
}
if T==0{k=b
goto h
}
if y==0{k=b
goto h
}
i=Fn17984(m)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
if i==0{k=b
goto h
}
U=0
V= *_i32(a,uint32(g)+4)
W=V-1
eD=int32(*_u8(a,uint32(g)+16))
if eD&4!=0{goto P
}
if V==0{goto Q
}
eF= *_i32(a,uint32(g))
ah= *_i32(a,uint32(eF+W<<2))
bZ=0
b0=16
ai=int32(uint32(ah)>>(uint(b0)%32))
if ai!=0{goto R
}
b1=bZ
S:if ai!=0{goto T
}
aj=ah
U:ak=int32(uint32(aj)>>8)
if ak!=0{goto V
}
b2=0
W:if ak!=0{goto X
}
al=aj
Y:am=int32(uint32(al)>>4)
if am!=0{goto Z
}
b3=0
aa:if am!=0{goto ab
}
an=al
ac:ao=int32(uint32(an)>>2)
if ao!=0{goto ad
}
b4=0
ae:if ao!=0{goto af
}
b5=an
ag:ap=W<<5|base.B2i32(ah!=bZ)|b1|b2|b3|b4+base.B2i32(1<uint32(b5))
u:eG=base.I32_div_s(ap+7,int32(8))
B=Fn18826(m,eG,9133775,157)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
if B==0{aP=b
aQ=b
goto v
}
H=Fn18003(m,ez,9420218,eA)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
if H==0{aP=b
aQ=b
goto v
}
eJ=Fn17991(m,i,H)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if eJ==0{j=b
goto c
}
eL=Fn37997(m,T)
a=m.M
eM=Fn17992(m,i,T,eL)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
if eM==0{j=b
goto c
}
eO=Fn17992(m,i,9362624,1)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if eO==0{j=b
goto c
}
eQ=Fn37997(m,y)
a=m.M
eR=Fn17992(m,i,y,eQ)
a=m.M
eS=m.ExcPending
if eS!=0{goto a
}
if eR==0{j=b
goto c
}
eT=Fn17994(m,i,z,0)
a=m.M
eU=m.ExcPending
if eU!=0{goto a
}
if eT==0{j=b
goto c
}
eV=Fn17991(m,i,H)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
if eV==0{j=b
goto c
}
b6=0
aq=Fn17304(m,g)
a=m.M
C=base.I32_div_s(aq+7,int32(8))
b7= *_i32(a,uint32(g)+8)
if b7==b6{goto ah
}
if uint32(aq+14)<15{goto ai
}
b8=1
b9=0
eX= *_i32(a,uint32(g)+4)
ca=2
ar=b9-eX<<(uint(ca)%32)
D=b9
as=C
cb=b6
aj:cc=31
eY= *_i32(a,uint32(g))
eZ= *_i32(a,uint32(eY+D&-4))
cd=255
ce=ar>>(uint(cc)%32)&int32(uint32(eZ)>>(uint(D<<3)%32))&cd
cf=ce+cb
*_u8(a,uint32(as+(B-b8)))=uint8(cf)
cg=1
ch=as-cg
if ch!=0{ar=ar+cg
D=int32(uint32(D+(b8-b7<<(uint(ca)%32)))>>(uint(cc)%32))+D
as=ch
cb=base.B2i32(uint32(cf&cd)<uint32(ce))
goto aj
}
ak:I=C
k:if I<0{j=b
goto c
}
at=0
au= *_i32(a,uint32(g)+4)
av=au-1
e0=int32(*_u8(a,uint32(g)+16))
if e0&4!=0{goto al
}
if au==0{goto am
}
e2= *_i32(a,uint32(g))
aG= *_i32(a,uint32(e2+av<<2))
cA=0
cB=16
aH=int32(uint32(aG)>>(uint(cB)%32))
if aH!=0{goto an
}
cC=cA
ao:if aH!=0{goto ap
}
aI=aG
aq:aJ=int32(uint32(aI)>>8)
if aJ!=0{goto ar
}
cD=0
as:if aJ!=0{goto at
}
aK=aI
au:aL=int32(uint32(aK)>>4)
if aL!=0{goto av
}
cE=0
aw:if aL!=0{goto ax
}
aM=aK
ay:aN=int32(uint32(aM)>>2)
if aN!=0{goto az
}
cF=0
aA:if aN!=0{goto aB
}
cG=aM
aC:aO=av<<5|base.B2i32(aG!=cA)|cC|cD|cE|cF+base.B2i32(1<uint32(cG))
w:e3=base.I32_div_s(aO+7,int32(8))
e4=Fn17992(m,i,B,e3)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if e4==0{j=b
goto c
}
e6=Fn17992(m,i,z,20)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if e6==0{j=b
goto c
}
e8=Fn17994(m,i,z,0)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if e8==0{j=b
goto c
}
fa=Fn17317(m,z,20,0)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
j=fa
c:aP=H
aQ=j
v:Fn17981(m,aP)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
Fn18829(m,B,9133775,184)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
Fn17985(m,i)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
k=aQ
h:m.G0=z+32
if k!=0{goto aD
}
aE:Fn17928(m)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
Fn17929(m,9124791,371,8510423)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
aU=0
Fn16899(m,l0,80,786691,aU,aU)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
bm=u
bn=0
bo=k
bp=aU
F=y
goto t
O:Fn17928(m)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
Fn17929(m,9124791,359,8510423)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
bG=0
Fn16899(m,l0,80,234,bG,bG)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
do=u
goto L
P:bH= *_i32(a,uint32(g)+8)
if 0<bH{goto aF
}
bX=U
aG:if V!=0{goto aH
}
bY=0
aI:ap=bY
goto u
aF:eE= *_i32(a,uint32(g))
X=eE
G=W
bI=U
bJ=bH
bK=U
aJ:if G!=0{goto aK
}
Y= -1
aL:bL=0
bM=16
Z= *_i32(a,uint32(X))
aa=int32(uint32(Z)>>(uint(bM)%32))
if aa!=0{goto aM
}
bN=bL
aN:bO=0
if aa!=0{goto aO
}
ab=Z
aP:ac=int32(uint32(ab)>>8)
if ac!=0{goto aQ
}
bP=bO
aR:if ac!=0{goto aS
}
ad=ab
aT:ae=int32(uint32(ad)>>4)
if ae!=0{goto aU
}
bQ=0
aV:if ae!=0{goto aW
}
af=ad
aX:ag=int32(uint32(af)>>2)
if ag!=0{goto aY
}
bR=0
aZ:if ag!=0{goto a0
}
bS=af
a1:if G!=0{goto a2
}
bT=bN|base.B2i32(Z!=bO)|bP|bQ|bR+base.B2i32(1<uint32(bS))
a3:bU=(Y^-1)&32+bI+bT
bV=1
bW=bJ-bV
if bW!=0{X=X+4
G=G-bV
bI=bU
bJ=bW
bK=Y
goto aJ
}
bX=bU
goto aG
aK:Y=bK
goto aL
aM:bN=bM
goto aN
aO:ab=aa
goto aP
aQ:bP=8
goto aR
aS:ad=ac
goto aT
aU:bQ=4
goto aV
aW:af=ae
goto aX
aY:bR=2
goto aZ
a0:bS=ag
goto a1
a2:bT=bL
goto a3
aH:bY=bX
goto aI
Q:ap=0
goto u
R:b1=b0
goto S
T:aj=ai
goto U
V:b2=8
goto W
X:al=ak
goto Y
Z:b3=4
goto aa
ab:an=am
goto ac
ad:b4=2
goto ae
af:b5=ao
goto ag
ah:if uint32(aq+14)<15{goto a4
}
if C==0{goto ak
}
base.MemoryFill(m,B,int32(0),C)
I=C
goto k
a4:I=0
goto k
ai:I=0
goto k
al:ci= *_i32(a,uint32(g)+8)
if 0<ci{goto a5
}
cy=at
a6:if au!=0{goto a7
}
cz=0
a8:aO=cz
goto w
a5:e1= *_i32(a,uint32(g))
aw=e1
J=av
cj=at
ck=ci
cl=at
a9:if J!=0{goto ba
}
ax= -1
bb:cm=0
cn=16
ay= *_i32(a,uint32(aw))
az=int32(uint32(ay)>>(uint(cn)%32))
if az!=0{goto bc
}
co=cm
bd:cp=0
if az!=0{goto be
}
aA=ay
bf:aB=int32(uint32(aA)>>8)
if aB!=0{goto bg
}
cq=cp
bh:if aB!=0{goto bi
}
aC=aA
bj:aD=int32(uint32(aC)>>4)
if aD!=0{goto bk
}
cr=0
bl:if aD!=0{goto bm
}
aE=aC
bn:aF=int32(uint32(aE)>>2)
if aF!=0{goto bo
}
cs=0
bp:if aF!=0{goto bq
}
ct=aE
br:if J!=0{goto bs
}
cu=co|base.B2i32(ay!=cp)|cq|cr|cs+base.B2i32(1<uint32(ct))
bt:cv=(ax^-1)&32+cj+cu
cw=1
cx=ck-cw
if cx!=0{aw=aw+4
J=J-cw
cj=cv
ck=cx
cl=ax
goto a9
}
cy=cv
goto a6
ba:ax=cl
goto bb
bc:co=cn
goto bd
be:aA=az
goto bf
bg:cq=8
goto bh
bi:aC=aB
goto bj
bk:cr=4
goto bl
bm:aE=aD
goto bn
bo:cs=2
goto bp
bq:ct=aF
goto br
bs:cu=cm
goto bt
a7:cz=cy
goto a8
am:aO=0
goto w
an:cC=cB
goto ao
ap:aI=aH
goto aq
ar:cD=8
goto as
at:aK=aJ
goto au
av:cE=4
goto aw
ax:aM=aL
goto ay
az:cF=2
goto aA
aB:cG=aN
goto aC
bu:aV=0
aW= *_i32(a,uint32(d)+4)
aX=aW-1
fM=int32(*_u8(a,uint32(d)+16))
if fM&4!=0{goto bv
}
if aW==0{goto bw
}
fO= *_i32(a,uint32(d))
a8= *_i32(a,uint32(fO+aX<<2))
c3=0
c4=16
a9=int32(uint32(a8)>>(uint(c4)%32))
if a9!=0{goto bx
}
c5=c3
by:if a9!=0{goto bz
}
ba=a8
bA:bb=int32(uint32(ba)>>8)
if bb!=0{goto bB
}
c6=0
bC:if bb!=0{goto bD
}
bc=ba
bE:bd=int32(uint32(bc)>>4)
if bd!=0{goto bF
}
c7=0
bG:if bd!=0{goto bH
}
be=bc
bI:bf=int32(uint32(be)>>2)
if bf!=0{goto bJ
}
c8=0
bK:if bf!=0{goto bL
}
c9=be
bM:bg=aX<<5|base.B2i32(a8!=c3)|c5|c6|c7|c8+base.B2i32(1<uint32(c9))
x:da=base.I32_div_s(bg+7,int32(8))
N=Fn18826(m,da,9124791,376)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
if N==0{goto bN
}
db=0
bi=Fn17304(m,d)
a=m.M
bj=base.I32_div_s(bi+7,int32(8))
dc= *_i32(a,uint32(d)+8)
if dc==db{goto bO
}
if uint32(bi+14)<15{goto i
}
dd=1
de=0
fT= *_i32(a,uint32(d)+4)
df=2
bk=de-fT<<(uint(df)%32)
E=de
bl=bj
dg=db
bP:dh=31
fU= *_i32(a,uint32(d))
fV= *_i32(a,uint32(fU+E&-4))
di=255
dj=bk>>(uint(dh)%32)&int32(uint32(fV)>>(uint(E<<3)%32))&di
dk=dj+dg
*_u8(a,uint32(bl+(N-dd)))=uint8(dk)
dl=1
dm=bl-dl
if dm!=0{bk=bk+dl
E=int32(uint32(E+(dd-dc<<(uint(df)%32)))>>(uint(dh)%32))+E
bl=dm
dg=base.B2i32(uint32(dk&di)<uint32(dj))
goto bP
}
i:fW=Fn16342(m,l0,N,da,1)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
dn=fW
bQ:bm=u
bn=dn
bo=k
bp=d
F=y
goto t
aD:v= *_i32(a,uint32(l0)+2660)
cH= *_i32(a,uint32(l0)+2672)
aR= *_i32(a,uint32(l0)+2664)
cI= *_i32(a,uint32(x))
ff= *_i32(a,uint32(x)+672)
c=0
cJ= *_i32(a,uint32(l0)+2680)
if cJ==c{d=c
goto f
}
if k==0{d=c
goto f
}
if aR==0{d=c
goto f
}
if v==0{d=c
goto f
}
if cH==0{d=c
goto f
}
if u==0{d=c
goto f
}
w=Fn17281(m,cI)
a=m.M
fg=m.ExcPending
if fg!=0{goto a
}
if w==0{d=c
goto f
}
s=Fn17308(m)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if s==0{goto y
}
e=Fn17308(m)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
if e==0{goto y
}
h=Fn17308(m)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
if h==0{goto bR
}
f=Fn17308(m)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if f==0{aS=e
aT=h
goto l
}
gd= *_i64(a,uint32(k))
*_i64(a,uint32(f))=gd
ge= *_i64(a,uint32(k)+8)
*_i64(a,uint32(f)+8)=ge
fl= *_i32(a,uint32(k)+16)
fm= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f)+16)=fl&-4|(fm&1|4)|2
fn= *_i32(a,uint32(s)+16)
*_i32(a,uint32(s)+16)=fn|4
fo=Fn17298(m,s,aR,f,v,w)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
if fo==0{goto bS
}
r=Fn19430(m,v,aR,v,cI,ff)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
if r==0{goto bT
}
fr=Fn17359(m,e,s,r,v,w)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if fr==0{l=r
n=c
o=e
p=f
q=h
goto d
}
ft=Fn17356(m,s,cH,e,v,w)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if ft==0{l=r
n=c
o=e
p=f
q=h
goto d
}
fv=Fn17381(m,h,u,f,w)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
if fv==0{l=r
n=c
o=e
p=f
q=h
goto d
}
fx=Fn17348(m,e,cJ,h)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
if fx==0{l=r
n=c
o=e
p=f
q=h
goto d
}
K=Fn17308(m)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
if K==0{l=r
n=c
o=e
p=f
q=h
goto d
}
fA=Fn17298(m,K,s,e,v,w)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if fA!=0{goto bU
}
Fn17307(m,K)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
l=r
n=c
o=e
p=f
q=h
d:Fn17285(m,w)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
Fn17307(m,p)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
Fn17305(m,s)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
Fn17305(m,o)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
Fn17305(m,q)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
Fn17307(m,l)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
d=n
f:if d!=0{goto bu
}
goto aE
l:cK=0
l=cK
n=c
o=aS
p=cK
q=aT
goto d
y:aS=0
aT=c
goto l
bR:aS=e
aT=0
goto l
bS:l=0
n=c
o=e
p=f
q=h
goto d
bT:l=0
n=c
o=e
p=f
q=h
goto d
bU:l=r
n=K
o=e
p=f
q=h
goto d
bv:cL= *_i32(a,uint32(d)+8)
if 0<cL{goto bV
}
c1=aV
bW:if aW!=0{goto bX
}
c2=0
bY:bg=c2
goto x
bV:fN= *_i32(a,uint32(d))
aY=fN
L=aX
cM=aV
cN=cL
cO=aV
bZ:if L!=0{goto b0
}
aZ= -1
b1:cP=0
cQ=16
a0= *_i32(a,uint32(aY))
a1=int32(uint32(a0)>>(uint(cQ)%32))
if a1!=0{goto b2
}
cR=cP
b3:cS=0
if a1!=0{goto b4
}
a2=a0
b5:a3=int32(uint32(a2)>>8)
if a3!=0{goto b6
}
cT=cS
b7:if a3!=0{goto b8
}
a4=a2
b9:a5=int32(uint32(a4)>>4)
if a5!=0{goto ca
}
cU=0
cb:if a5!=0{goto cc
}
a6=a4
cd:a7=int32(uint32(a6)>>2)
if a7!=0{goto ce
}
cV=0
cf:if a7!=0{goto cg
}
cW=a6
ch:if L!=0{goto ci
}
cX=cR|base.B2i32(a0!=cS)|cT|cU|cV+base.B2i32(1<uint32(cW))
cj:cY=(aZ^-1)&32+cM+cX
cZ=1
c0=cN-cZ
if c0!=0{aY=aY+4
L=L-cZ
cM=cY
cN=c0
cO=aZ
goto bZ
}
c1=cY
goto bW
b0:aZ=cO
goto b1
b2:cR=cQ
goto b3
b4:a2=a1
goto b5
b6:cT=8
goto b7
b8:a4=a3
goto b9
ca:cU=4
goto cb
cc:a6=a5
goto cd
ce:cV=2
goto cf
cg:cW=a7
goto ch
ci:cX=cP
goto cj
bX:c2=c1
goto bY
bw:bg=0
goto x
bx:c5=c4
goto by
bz:ba=a9
goto bA
bB:c6=8
goto bC
bD:bc=bb
goto bE
bF:c7=4
goto bG
bH:be=bd
goto bI
bJ:c8=2
goto bK
bL:c9=bf
goto bM
bN:Fn17928(m)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
Fn17929(m,9124791,377,8510423)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
bh=0
Fn16899(m,l0,80,524303,bh,bh)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
dn=bh
goto bQ
bO:if uint32(bi+14)<15{goto i
}
if bj==0{goto i
}
base.MemoryFill(m,N,int32(0),bj)
goto i
M:f0=Fn37997(m,F)
a=m.M
Fn18831(m,F,f0,9124791,387)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
goto N
m:dq=1
f6=Fn16342(m,l0,R,Q,dq)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
if f6!=0{bt=dq
goto o
}
dr=0
br=dr
bs=dr
goto n
}
func Fn17298(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,db,dc,dd,bl,de,df,dg,dh,di,dj,bm,dk,dl,dm,dn int32
var bn,do,dp,dq,dr,bo,ds,dt,bp,du,dv,dw,dx,dy,k,X int32
var Y,Z,dz,bq,dA,aa,H,br,bs,bt,ab,bu,bv,ac,ad,bw int32
var bx,ae,af,by,ag,ah,bz,ai,aj,bA,bB,bC,bD,bE,bF,bG int32
var bH,dB,ak,bI,bJ,al,bK,am,an,bL,ao,ap,bM,aq,ar,bN int32
var bO,v,as,dC,dD,dE,bP,bQ,dF,dG,bR,dH,bS,dI,bT,dJ int32
var b,dK,dL,dM,bU,i,w,I,at,bV,dN,dO,dP,dQ,dR,dS int32
var dT,dU,bW,bX,x,bY,bZ,dV,dW,j,y,z,b0,b1,A,au int32
var b2,dX,dY,dZ,av,b3,d0,d1,d2,d3,d4,d5,b4,d6,d7,o int32
var B,r,C,d8,d9,ea,eb,D,b5,ec,ed,ee,ef,aw,eg,eh int32
var ei,ej,d,e,ek,b6,el,b7,ax,em,J,b8,K,ay,az,b9 int32
var ca,en,eo,aA,aB,aC,cb,ep,eq,aD,er,es,cc,cd,s,et int32
var eu,p,ev,g,ew,ex,ey,ez,eA,ce,eB,aE,aF,aG,eC,cf int32
var eD,aH,L,cg,ch,ci,aI,cj,ck,aJ,aK,cl,cm,aL,aM,cn int32
var aN,aO,co,aP,aQ,cp,cq,cr,cs,ct,cu,cv,cw,eE,aR,cx int32
var cy,aS,cz,aT,aU,cA,aV,aW,cB,aX,aY,cC,cD,l,N,eF int32
var eG,eH,cE,cF,eI,eJ,h,cG,aZ,eK,E,eL,t,eM,eN,eO int32
var eP,eQ,eR,eS,eT,eU,eV,eW,cH,F,eX,eY,a0,a1,cI,a2 int32
var eZ,e0,e1,e2,a3,a4,e3,e4,e5,G,cJ,e6,e7,a5,cK,cL int32
var cM,a6,q,a7,cN,e8,e9,fa,a8,O,cO,u,P,Q,R,a9 int32
var cP,fb,fc,fd,S,ba,bb,cQ,cR,cS,cT,bc,cU,fe,ff,bd int32
var cV,fg,fh,cW,fi,fj,fk,cX,cY,f,cZ,fl,c0,be,fm,T int32
var c1,U,bf,bg,c2,c3,fn,fo,bh,bi,bj,c4,fp,fq,bk,fr int32
var fs,c5,c6,V,ft,fu,fv,fw,W int32
var c7,c8,c9,n,da int64
c=0
db= *_i32(a,uint32(l3)+4)
if db<=c{goto C
}
dc= *_i32(a,uint32(l3))
dd= *_i32(a,uint32(dc))
bl=dd&1
D:if bl!=0{goto E
}
p=0
ev=m.G0
g=ev-192
m.G0=g
ew= *_i32(a,uint32(l2)+16)
if ew&4!=0{goto h
}
ex= *_i32(a,uint32(l1)+16)
if ex&4!=0{goto h
}
ey= *_i32(a,uint32(l3)+16)
if ey&4==0{goto F
}
h:Fn17928(m)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
Fn17929(m,9124600,183,8694169)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
ce=0
Fn17930(m,3,786689,ce,ce)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
W=p
f:m.G0=g+192
return W
C:bl=0
goto D
E:de= *_i32(a,uint32(l1)+4)
if de!=1{goto d
}
df= *_i32(a,uint32(l1)+12)
if df!=0{goto d
}
dg= *_i32(a,uint32(l2)+16)
if dg&4!=0{goto d
}
dh= *_i32(a,uint32(l1)+16)
if dh&4!=0{goto d
}
di= *_i32(a,uint32(l3)+16)
if di&4!=0{goto d
}
dj= *_i32(a,uint32(l1))
bm= *_i32(a,uint32(dj))
dk= *_i32(a,uint32(l2)+16)
if dk&4==0{goto G
}
H:Fn17928(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn17929(m,9124600,1188,8999151)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bn=0
Fn17930(m,3,786689,bn,bn)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
s=0
e:return s
d:et=Fn17299(m,l0,l1,l2,l3,l4,0)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
return et
I:dp= *_i32(a,uint32(l3)+4)
if dp<=0{goto J
}
dq= *_i32(a,uint32(l3))
dr= *_i32(a,uint32(dq))
bo=dr&1
K:if bo==0{goto L
}
dv= *_i32(a,uint32(l3)+4)
if dv==1{goto M
}
k=bm
N:X=0
Y= *_i32(a,uint32(l2)+4)
Z=Y-1
dz=int32(*_u8(a,uint32(l2)+16))
if dz&4!=0{goto O
}
if Y==0{goto P
}
dB= *_i32(a,uint32(l2))
ak= *_i32(a,uint32(dB+Z<<2))
bI=0
bJ=16
al=int32(uint32(ak)>>(uint(bJ)%32))
if al!=0{goto Q
}
bK=bI
R:if al!=0{goto S
}
am=ak
T:an=int32(uint32(am)>>8)
if an!=0{goto U
}
bL=0
V:if an!=0{goto W
}
ao=am
X:ap=int32(uint32(ao)>>4)
if ap!=0{goto Y
}
bM=0
Z:if ap!=0{goto aa
}
aq=ao
ab:ar=int32(uint32(aq)>>2)
if ar!=0{goto ac
}
bN=0
ad:if ar!=0{goto ae
}
bO=aq
af:v=Z<<5|base.B2i32(ak!=bI)|bK|bL|bM|bN+base.B2i32(1<uint32(bO))
i:if v==0{goto ag
}
if k==0{goto ah
}
Fn17286(m,l4)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bS=Fn17288(m,l4)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
bT=Fn17288(m,l4)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if bT==0{d=c
e=c
goto b
}
b=Fn17372(m)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if b==0{goto ai
}
dL=Fn17374(m,b,l3,l4)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if dL==0{d=b
e=c
goto b
}
if 2<=v{goto aj
}
if k==1{goto j
}
D=bS
b5=k
ak:ec=Fn17316(m,D,b5)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
if ec==0{d=b
e=c
goto b
}
ee=Fn17342(m,D,D,b,l4)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
if ee==0{d=b
e=c
goto b
}
aw=D
k:eg=Fn17369(m,l0,aw,b,l4)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg!=0{goto l
}
d=b
e=c
b:Fn17373(m,d)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if l4!=0{goto al
}
m:s=e
goto e
G:dl= *_i32(a,uint32(l3)+16)
if dl&4==0{goto I
}
goto H
a:return 0
J:bo=0
goto K
L:Fn17928(m)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn17929(m,9124600,1196,8999151)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
bp=0
Fn17930(m,3,102,bp,bp)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
s=0
goto e
M:dw= *_i32(a,uint32(l3))
dx= *_i32(a,uint32(dw))
dy=base.I32_rem_u_s(bm,dx)
k=dy
goto N
O:bq= *_i32(a,uint32(l2)+8)
if 0<bq{goto am
}
bG=X
an:if Y!=0{goto ao
}
bH=0
ap:v=bH
goto i
am:dA= *_i32(a,uint32(l2))
aa=dA
H=Z
br=X
bs=bq
bt=X
aq:if H!=0{goto ar
}
ab= -1
as:bu=0
bv=16
ac= *_i32(a,uint32(aa))
ad=int32(uint32(ac)>>(uint(bv)%32))
if ad!=0{goto at
}
bw=bu
au:bx=0
if ad!=0{goto av
}
ae=ac
aw:af=int32(uint32(ae)>>8)
if af!=0{goto ax
}
by=bx
ay:if af!=0{goto az
}
ag=ae
aA:ah=int32(uint32(ag)>>4)
if ah!=0{goto aB
}
bz=0
aC:if ah!=0{goto aD
}
ai=ag
aE:aj=int32(uint32(ai)>>2)
if aj!=0{goto aF
}
bA=0
aG:if aj!=0{goto aH
}
bB=ai
aI:if H!=0{goto aJ
}
bC=bw|base.B2i32(ac!=bx)|by|bz|bA+base.B2i32(1<uint32(bB))
aK:bD=(ab^-1)&32+br+bC
bE=1
bF=bs-bE
if bF!=0{aa=aa+4
H=H-bE
br=bD
bs=bF
bt=ab
goto aq
}
bG=bD
goto an
ar:ab=bt
goto as
at:bw=bv
goto au
av:ae=ad
goto aw
ax:by=8
goto ay
az:ag=af
goto aA
aB:bz=4
goto aC
aD:ai=ah
goto aE
aF:bA=2
goto aG
aH:bB=aj
goto aI
aJ:bC=bu
goto aK
ao:bH=bG
goto ap
P:v=0
goto i
Q:bK=bJ
goto R
S:am=al
goto T
U:bL=8
goto V
W:ao=an
goto X
Y:bM=4
goto Z
aa:aq=ap
goto ab
ac:bN=2
goto ad
ae:bO=ar
goto af
ag:as=1
dC= *_i32(a,uint32(l3)+4)
if dC==as{goto aL
}
aM:bP=0
aN:if bP!=0{goto aO
}
dF=Fn17316(m,l0,1)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
s=dF
goto e
aL:dD= *_i32(a,uint32(l3))
dE= *_i32(a,uint32(dD))
if dE==as{bP=as
goto aN
}
goto aM
aO:bQ=0
*_i32(a,uint32(l0)+4)=bQ
*_i32(a,uint32(l0)+12)=bQ
s=1
goto e
ah:bR=0
*_i32(a,uint32(l0)+4)=bR
*_i32(a,uint32(l0)+12)=bR
s=1
goto e
ai:d=0
e=c
goto b
l:d=b
e=1
goto b
j:ei=Fn17316(m,l0,1)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei==0{d=b
e=c
goto b
}
goto l
aj:bU=1
i=bS
w=bT
I=k
at=bU
bV=v-bU
aP:c7=base.I64_extend_i32_u(I)
c8=c7*c7
if int64(uint64(c8)>>32)!=0{goto aQ
}
bW=base.I32_wrap_i64(c8)
if at==0{bX=bW
goto n
}
j=i
y=w
z=bW
b0=1
b1=0
aR:A=bV-1
au=0
if A<au{av=au
goto o
}
b2=int32(uint32(A)>>5)
dX= *_i32(a,uint32(l2)+4)
if dX<=b2{av=au
goto o
}
dY= *_i32(a,uint32(l2))
dZ= *_i32(a,uint32(dY+b2<<2))
av=int32(uint32(dZ)>>(uint(A)%32))&1
o:if av!=0{goto aS
}
b3=z
aT:o=j
B=y
r=b3
C=b0
p:if 0<A{i=o
w=B
I=r
at=C
bV=A
goto aP
}
if r!=1{goto aU
}
if C==0{aw=o
goto k
}
goto j
q:dV=Fn17366(m,x,x,x,b,l4)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if dV==0{d=b
e=c
goto b
}
j=x
y=bY
z=bZ
b0=0
b1=1
goto aR
n:x=i
bY=w
bZ=bX
goto q
aV:bX=1
goto n
aQ:if at!=0{goto aW
}
dR=Fn17399(m,i,I)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if dR==0{d=b
e=c
goto b
}
dT=Fn17297(m,0,w,i,l3,l4)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
if dT==0{d=b
e=c
goto b
}
x=w
bY=i
bZ=1
goto q
aW:dN=Fn17316(m,i,I)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
if dN==0{d=b
e=c
goto b
}
dP=Fn17342(m,i,i,b,l4)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
if dP!=0{goto aV
}
d=b
e=c
goto b
aX:if b1==0{goto aY
}
d4=Fn17399(m,j,z)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
if d4==0{d=b
e=c
goto b
}
b4=0
d6=Fn17297(m,b4,y,j,l3,l4)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6!=0{o=y
B=j
r=k
C=b4
goto p
}
d=b
e=c
goto b
aS:c9=base.I64_extend_i32_u(k)*base.I64_extend_i32_u(z)
if base.I32_wrap_i64(int64(uint64(c9)>>32))!=0{goto aX
}
b3=base.I32_wrap_i64(c9)
goto aT
aY:d0=Fn17316(m,j,z)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if d0==0{d=b
e=c
goto b
}
d2=Fn17342(m,j,j,b,l4)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2!=0{o=j
B=y
r=k
C=0
goto p
}
d=b
e=c
goto b
aU:if C!=0{goto aZ
}
d8=Fn17399(m,o,r)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
if d8==0{d=b
e=c
goto b
}
ea=Fn17297(m,0,B,o,l3,l4)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
if ea!=0{aw=B
goto k
}
d=b
e=c
goto b
aZ:D=o
b5=r
goto ak
al:b6= *_i32(a,uint32(l4)+36)
if b6!=0{goto a0
}
el= *_i32(a,uint32(l4)+24)
b7=el-1
*_i32(a,uint32(l4)+24)=b7
ax= *_i32(a,uint32(l4)+32)
em= *_i32(a,uint32(l4)+20)
J= *_i32(a,uint32(em+b7<<2))
if uint32(ax)<=uint32(J){goto r
}
b8= *_i32(a,uint32(l4)+12)
K=ax-J
*_i32(a,uint32(l4)+12)=b8-K
ay=1
az=(b8-ay)&15
if K&ay==0{aA=K
aB=az
goto s
}
b9=1
ca=K-b9
if az!=0{aA=ca
aB=az-b9
goto s
}
en= *_i32(a,uint32(l4)+4)
eo= *_i32(a,uint32(en)+320)
*_i32(a,uint32(l4)+4)=eo
aA=ca
aB=15
s:if ax==J+ay{goto r
}
aC=aB
cb=aA
a1:if aC==0{goto a2
}
aD=aC-1
a3:if aD!=0{goto a4
}
er= *_i32(a,uint32(l4)+4)
es= *_i32(a,uint32(er)+320)
*_i32(a,uint32(l4)+4)=es
cc=15
a5:cd=cb-2
if cd!=0{aC=cc
cb=cd
goto a1
}
r: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=J
goto m
a0: *_i32(a,uint32(l4)+36)=b6-1
goto m
a2:ep= *_i32(a,uint32(l4)+4)
eq= *_i32(a,uint32(ep)+320)
*_i32(a,uint32(l4)+4)=eq
aD=15
goto a3
a4:cc=aD-1
goto a5
F:aE=0
aF= *_i32(a,uint32(l2)+4)
aG=aF-1
eC=int32(*_u8(a,uint32(l2)+16))
if eC&4!=0{goto a6
}
if aF==0{goto a7
}
eE= *_i32(a,uint32(l2))
aR= *_i32(a,uint32(eE+aG<<2))
cx=0
cy=16
aS=int32(uint32(aR)>>(uint(cy)%32))
if aS!=0{goto a8
}
cz=cx
a9:if aS!=0{goto ba
}
aT=aR
bb:aU=int32(uint32(aT)>>8)
if aU!=0{goto bc
}
cA=0
bd:if aU!=0{goto be
}
aV=aT
bf:aW=int32(uint32(aV)>>4)
if aW!=0{goto bg
}
cB=0
bh:if aW!=0{goto bi
}
aX=aV
bj:aY=int32(uint32(aX)>>2)
if aY!=0{goto bk
}
cC=0
bl:if aY!=0{goto bm
}
cD=aX
bn:l=aG<<5|base.B2i32(aR!=cx)|cz|cA|cB|cC+base.B2i32(1<uint32(cD))
t:if l==0{goto bo
}
h=g+12
cG=0
*_i32(a,uint32(h)+48)=cG
n=0
*_i64(a,uint32(h)+40)=n
*_i64(a,uint32(h)+32)=n
*_i64(a,uint32(h)+24)=n
*_i64(a,uint32(h)+16)=n
*_i64(a,uint32(h)+8)=n
*_i64(a,uint32(h))=n
*_i32(a,uint32(h)+16)=cG
*_i64(a,uint32(h)+8)=n
*_i64(a,uint32(h))=n
aZ=g+32
*_i32(a,uint32(aZ)+16)=0
da=0
*_i64(a,uint32(aZ)+8)=da
*_i64(a,uint32(aZ))=da
Fn17286(m,l4)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
E=Fn17288(m,l4)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
t=Fn17288(m,l4)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
*_i32(a,uint32(g)+64)=t
if t==0{f=p
goto c
}
eN= *_i32(a,uint32(l3)+12)
if eN!=0{goto bp
}
eQ=Fn17383(m,g+12,l3)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
if 0<eQ{goto u
}
f=p
c:if l4!=0{goto bq
}
v:V=g+12
if V==0{goto w
}
Fn17307(m,V)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
Fn17307(m,g+32)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
fv=int32(*_u8(a,uint32(V)+48))
if fv&1==0{goto w
}
Fn18829(m,V,9124997,40)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
w:W=f
goto f
a6:cf= *_i32(a,uint32(l2)+8)
if 0<cf{goto br
}
cv=aE
bs:if aF!=0{goto bt
}
cw=0
bu:l=cw
goto t
br:eD= *_i32(a,uint32(l2))
aH=eD
L=aG
cg=aE
ch=cf
ci=aE
bv:if L!=0{goto bw
}
aI= -1
bx:cj=0
ck=16
aJ= *_i32(a,uint32(aH))
aK=int32(uint32(aJ)>>(uint(ck)%32))
if aK!=0{goto by
}
cl=cj
bz:cm=0
if aK!=0{goto bA
}
aL=aJ
bB:aM=int32(uint32(aL)>>8)
if aM!=0{goto bC
}
cn=cm
bD:if aM!=0{goto bE
}
aN=aL
bF:aO=int32(uint32(aN)>>4)
if aO!=0{goto bG
}
co=0
bH:if aO!=0{goto bI
}
aP=aN
bJ:aQ=int32(uint32(aP)>>2)
if aQ!=0{goto bK
}
cp=0
bL:if aQ!=0{goto bM
}
cq=aP
bN:if L!=0{goto bO
}
cr=cl|base.B2i32(aJ!=cm)|cn|co|cp+base.B2i32(1<uint32(cq))
bP:cs=(aI^-1)&32+cg+cr
ct=1
cu=ch-ct
if cu!=0{aH=aH+4
L=L-ct
cg=cs
ch=cu
ci=aI
goto bv
}
cv=cs
goto bs
bw:aI=ci
goto bx
by:cl=ck
goto bz
bA:aL=aK
goto bB
bC:cn=8
goto bD
bE:aN=aM
goto bF
bG:co=4
goto bH
bI:aP=aO
goto bJ
bK:cp=2
goto bL
bM:cq=aQ
goto bN
bO:cr=cj
goto bP
bt:cw=cv
goto bu
a7:l=0
goto t
a8:cz=cy
goto a9
ba:aT=aS
goto bb
bc:cA=8
goto bd
be:aV=aU
goto bf
bg:cB=4
goto bh
bi:aX=aW
goto bj
bk:cC=2
goto bl
bm:cD=aY
goto bn
bo:N=1
eF= *_i32(a,uint32(l3)+4)
if eF==N{goto bQ
}
bR:cE=0
bS:if cE!=0{goto bT
}
eI=Fn17316(m,l0,1)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
W=eI
goto f
bQ:eG= *_i32(a,uint32(l3))
eH= *_i32(a,uint32(eG))
if eH==N{cE=N
goto bS
}
goto bR
bT:cF=0
*_i32(a,uint32(l0)+4)=cF
*_i32(a,uint32(l0)+12)=cF
W=N
goto f
u:eU=Fn17352(m,t,l1,l3,l4)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
if eU==0{f=p
goto c
}
eW= *_i32(a,uint32(t)+4)
if eW==0{goto bU
}
if 671<l{F=6
goto g
}
if 239<l{F=5
goto g
}
if 79<l{F=4
goto g
}
if l<24{a3=1
goto bV
}
F=3
g:eX=Fn17384(m,E,t,t,g+12,l4)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
if eX==0{f=p
goto c
}
a0=2
a1=g- -64
bW:cI=a1+4
a2=Fn17288(m,l4)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
*_i32(a,uint32(cI))=a2
if a2==0{goto bX
}
e0= *_i32(a,uint32(a1))
e1=Fn17384(m,a2,e0,E,g+12,l4)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1==0{goto bY
}
if int32(uint32(a0)>>(uint(F-1)%32))==0{a0=a0+1
a1=cI
goto bW
}
a3=F
bV:if l2==l0{goto bZ
}
G=l2
b0:cJ=0
e6=Fn17316(m,l0,1)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if e6==0{f=cJ
goto c
}
a5=l-1
cK=cJ
b1:cL=1
cM=cK&cL
a6=a5-cL
q=a5
b2:a7=0
if q<a7{a8=a7
goto x
}
cN=int32(uint32(q)>>5)
e8= *_i32(a,uint32(G)+4)
if e8<=cN{a8=a7
goto x
}
e9= *_i32(a,uint32(G))
fa= *_i32(a,uint32(e9+cN<<2))
a8=int32(uint32(fa)>>(uint(q)%32))&1
x:if a8!=0{goto b3
}
if cM!=0{goto b4
}
b5:bd=1
if q==0{f=bd
goto c
}
a6=a6-bd
q=q-bd
goto b2
b6: *_i32(a,uint32(E)+12)=0
eS=Fn17383(m,g+12,E)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
if eS<=0{f=p
goto c
}
goto u
bp:eO=Fn17312(m,E,l3)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
if eO!=0{goto b6
}
f=p
goto c
bU:cH=0
*_i32(a,uint32(l0)+4)=cH
*_i32(a,uint32(l0)+12)=cH
f=1
goto c
bZ:a4=Fn17288(m,l4)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
if a4==0{goto b7
}
e4=Fn17312(m,a4,l2)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if e4!=0{G=a4
goto b0
}
f=0
goto c
bY:f=0
goto c
bX:f=0
goto c
b7:f=0
goto c
b8:f=cX
goto c
y:fi= *_i32(a,uint32(g- -64+cU<<2))
fj=Fn17384(m,l0,l0,fi,g+12,l4)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
if fj==0{goto b9
}
cX=1
cY=q+(bc^ -1)
if 0<=cY{a5=cY
cK=cX
goto b1
}
goto b8
ca:cV=bc+1
cb:fg=Fn17384(m,l0,l0,l0,g+12,l4)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if fg!=0{goto cc
}
f=0
goto c
cd:f=0
goto c
b3:O=0
if base.B2i32(uint32(a3)<2)==O{goto ce
}
bc=O
cU=O
cf:if cM==0{goto y
}
goto ca
ce:cO=1
u=a6
P=O
Q=cO
R=cO
cg:if 0<=u{goto ch
}
cS=P
cT=R
ci:bc=cS
cU=cT>>1
goto cf
ch:a9=0
if u<a9{S=a9
goto z
}
cP=int32(uint32(u)>>5)
fb= *_i32(a,uint32(G)+4)
if fb<=cP{S=a9
goto z
}
fc= *_i32(a,uint32(G))
fd= *_i32(a,uint32(fc+cP<<2))
S=int32(uint32(fd)>>(uint(u)%32))&1
z:if S!=0{goto cj
}
ba=R
ck:if S!=0{goto cl
}
bb=P
cm:cQ=1
cR=Q+cQ
if a3!=cR{u=u-cQ
P=bb
Q=cR
R=ba
goto cg
}
cS=bb
cT=ba
goto ci
cj:ba=int32(int64(R<<(uint(Q-P)%32))|int64(int32(1)))
goto ck
cl:bb=Q
goto cm
b4:fe=Fn17384(m,l0,l0,l0,g+12,l4)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe==0{goto cd
}
goto b5
cc:cW=cV-1
if cW!=0{cV=cW
goto cb
}
goto y
b9:f=0
goto c
bq:cZ= *_i32(a,uint32(l4)+36)
if cZ!=0{goto cn
}
fl= *_i32(a,uint32(l4)+24)
c0=fl-1
*_i32(a,uint32(l4)+24)=c0
be= *_i32(a,uint32(l4)+32)
fm= *_i32(a,uint32(l4)+20)
T= *_i32(a,uint32(fm+c0<<2))
if uint32(be)<=uint32(T){goto A
}
c1= *_i32(a,uint32(l4)+12)
U=be-T
*_i32(a,uint32(l4)+12)=c1-U
bf=1
bg=(c1-bf)&15
if U&bf==0{bh=U
bi=bg
goto B
}
c2=1
c3=U-c2
if bg!=0{bh=c3
bi=bg-c2
goto B
}
fn= *_i32(a,uint32(l4)+4)
fo= *_i32(a,uint32(fn)+320)
*_i32(a,uint32(l4)+4)=fo
bh=c3
bi=15
B:if be==T+bf{goto A
}
bj=bi
c4=bh
co:if bj==0{goto cp
}
bk=bj-1
cq:if bk!=0{goto cr
}
fr= *_i32(a,uint32(l4)+4)
fs= *_i32(a,uint32(fr)+320)
*_i32(a,uint32(l4)+4)=fs
c5=15
cs:c6=c4-2
if c6!=0{bj=c5
c4=c6
goto co
}
A: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=T
goto v
cn: *_i32(a,uint32(l4)+36)=cZ-1
goto v
cp:fp= *_i32(a,uint32(l4)+4)
fq= *_i32(a,uint32(fp)+320)
*_i32(a,uint32(l4)+4)=fq
bk=15
goto cq
cr:c5=bk-1
goto cs
}
func Fn18315(m*base.Module,l0 int32,l1 int32){a:=m.M
var bG,c,n,q,bH,bI,ab,bJ,bK,bL,bM,bN,d,e,bO,o int64
var p,r,bP,bQ,ac,bR,bS,bT,bU,bV,bW,s,bX,bY,ad,bZ int64
var b0,b1,b2,b3,g,b4,h,t,b5,b6,ae,b7,b8,b9,ca,cb int64
var i,k,cc,j,l,u,cd,ce,af,cf,cg,ch,ci,cj,ck,v int64
var cl,cm,ag,cn,co,cp,cq,cr,aw,cs,w,ct,cu,ah,cv,cw int64
var cx,cy,cz,ax,cA,x,cB,cC,ai,cD,cE,cF,cG,cH,cI,O int64
var ay,az,aA,cJ,cK,cL,cM,cN,P,aB,aC,aD,cO,cP,cQ,cR int64
var cS,Q,aE,aF,aG,cT,cU,cV,cW,aH,cX,y,cY,cZ,aj,c0 int64
var c1,c2,c3,c4,c5,R,aI,aJ,aK,c6,c7,c8,c9,da,S,aL int64
var aM,aN,db,dc,dd,de,df,T,aO,aP,aQ,dg,dh,di,dj,aR int64
var dk,z,dl,dm,ak,dn,do,dp,dq,dr,aS,ds,A,dt,du,al int64
var dv,dw,dx,dy,dz,aT,dA,B,dB,dC,am,dD,dE,dF,dG,dH int64
var dI,C,D,dJ,dK,an,dL,dM,dN,dO,dP,dQ,E,F,dR,dS int64
var ao,dT,dU,dV,dW,dX,dY,G,H,dZ,d0,ap,d1,d2,d3,d4 int64
var d5,aq,d6,d7,d8,aU,f8,aV,d9,aW,aX,ea,f9,aY,eb,ec int64
var ga,aZ,ed,ee,gb,U,ef,gc,a0,ar,gd,ge,gf,gg,eg,eh int64
var ei,a1,a2,ej,gh,gi,ek,el,gj,gk,gl,em,en,a3,eo,ep int64
var eq,a4,gm,a5,er,es,gn,a6,gp,a7,a8,gq,a9,gr,ba,gs int64
var gt,et,bb,gu,gv,gw,eu,bc,ev,V,bd,be,bf,ew,ex,ey int64
var ez,eA,W,bg,bh,bi,eB,eC,eD,eE,eF,X,bj,bk,bl,eG int64
var eH,eI,eJ,eK,I,eL,eM,as,eN,eO,eP,eQ,eR,eS,J,eT int64
var eU,at,eV,eW,eX,eY,eZ,e0,K,e1,e2,au,e3,e4,e5,e6 int64
var e7,e8,Y,bm,bn,bo,e9,fa,fb,fc,fd,Z,bp,bq,br,fe int64
var ff,fg,fh,fi,aa,bs,bt,bu,fj,fk,fl,fm,bv,fn,fo,fp int64
var gx,av,bw,gy,bx,gz,by,gA,fq,fr,gB,f,fs,L,bz,N int64
var ft,bA,gC,bB,fu,gD,bC,gE,gF,fv,bD,gG,gH,gI,gJ,fw int64
var fx,gK,fy,fz,fA,fB,bE,gL,gM,gN,fC,fD,bF,fE int64
var gO,b,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS int32
var fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4,f5,f6,f7 int32
bG=0
gO=m.G0
b=gO-480
m.G0=b
fF=b+176
c= *_i64(a,uint32(l1)+24)
n= *_i64(a,uint32(l1))
q=32
bH=int64(uint64(n)>>(uint(q)%64))
bI=int64(uint64(c)>>(uint(q)%64))
ab=4294967295
bJ=n&ab
bK=c&ab
bL=bJ*bK
bM=int64(uint64(bL)>>(uint(q)%64))+bJ*bI
bN=bK*bH+bM&ab
*_i64(a,uint32(fF)+8)=c*bG+bG*n+bH*bI+int64(uint64(bM)>>(uint(q)%64))+int64(uint64(bN)>>(uint(q)%64))
*_i64(a,uint32(fF))=bL&ab|bN<<(uint(q)%64)
fG=b+112
d= *_i64(a,uint32(l1)+56)
e=c+d
bO=0
o= *_i64(a,uint32(l1)+32)
p=n+o
r=32
bP=int64(uint64(p)>>(uint(r)%64))
bQ=int64(uint64(e)>>(uint(r)%64))
ac=4294967295
bR=p&ac
bS=e&ac
bT=bR*bS
bU=int64(uint64(bT)>>(uint(r)%64))+bR*bQ
bV=bS*bP+bU&ac
*_i64(a,uint32(fG)+8)=e*bO+bO*p+bP*bQ+int64(uint64(bU)>>(uint(r)%64))+int64(uint64(bV)>>(uint(r)%64))
*_i64(a,uint32(fG))=bT&ac|bV<<(uint(r)%64)
fH=b+48
bW=0
s=32
bX=int64(uint64(o)>>(uint(s)%64))
bY=int64(uint64(d)>>(uint(s)%64))
ad=4294967295
bZ=o&ad
b0=d&ad
b1=bZ*b0
b2=int64(uint64(b1)>>(uint(s)%64))+bZ*bY
b3=b0*bX+b2&ad
*_i64(a,uint32(fH)+8)=d*bW+bW*o+bX*bY+int64(uint64(b2)>>(uint(s)%64))+int64(uint64(b3)>>(uint(s)%64))
*_i64(a,uint32(fH))=b1&ad|b3<<(uint(s)%64)
fI=b+320
g= *_i64(a,uint32(l1)+16)
b4=0
h= *_i64(a,uint32(l1)+8)
t=32
b5=int64(uint64(h)>>(uint(t)%64))
b6=int64(uint64(g)>>(uint(t)%64))
ae=4294967295
b7=h&ae
b8=g&ae
b9=b7*b8
ca=int64(uint64(b9)>>(uint(t)%64))+b7*b6
cb=b8*b5+ca&ae
*_i64(a,uint32(fI)+8)=g*b4+b4*h+b5*b6+int64(uint64(ca)>>(uint(t)%64))+int64(uint64(cb)>>(uint(t)%64))
*_i64(a,uint32(fI))=b9&ae|cb<<(uint(t)%64)
fJ=b+272
i= *_i64(a,uint32(l1)+48)
k=g+i
cc=0
j= *_i64(a,uint32(l1)+40)
l=h+j
u=32
cd=int64(uint64(l)>>(uint(u)%64))
ce=int64(uint64(k)>>(uint(u)%64))
af=4294967295
cf=l&af
cg=k&af
ch=cf*cg
ci=int64(uint64(ch)>>(uint(u)%64))+cf*ce
cj=cg*cd+ci&af
*_i64(a,uint32(fJ)+8)=k*cc+cc*l+cd*ce+int64(uint64(ci)>>(uint(u)%64))+int64(uint64(cj)>>(uint(u)%64))
*_i64(a,uint32(fJ))=ch&af|cj<<(uint(u)%64)
fK=b+224
ck=0
v=32
cl=int64(uint64(j)>>(uint(v)%64))
cm=int64(uint64(i)>>(uint(v)%64))
ag=4294967295
cn=j&ag
co=i&ag
cp=cn*co
cq=int64(uint64(cp)>>(uint(v)%64))+cn*cm
cr=co*cl+cq&ag
*_i64(a,uint32(fK)+8)=i*ck+ck*j+cl*cm+int64(uint64(cq)>>(uint(v)%64))+int64(uint64(cr)>>(uint(v)%64))
*_i64(a,uint32(fK))=cp&ag|cr<<(uint(v)%64)
fL=b+96
aw=l<<1
cs=0
w=32
ct=int64(uint64(e)>>(uint(w)%64))
cu=int64(uint64(aw)>>(uint(w)%64))
ah=4294967295
cv=e&ah
cw=aw&ah
cx=cv*cw
cy=int64(uint64(cx)>>(uint(w)%64))+cv*cu
cz=cw*ct+cy&ah
*_i64(a,uint32(fL)+8)=aw*cs+cs*e+ct*cu+int64(uint64(cy)>>(uint(w)%64))+int64(uint64(cz)>>(uint(w)%64))
*_i64(a,uint32(fL))=cx&ah|cz<<(uint(w)%64)
fM=b+32
ax=j<<1
cA=0
x=32
cB=int64(uint64(d)>>(uint(x)%64))
cC=int64(uint64(ax)>>(uint(x)%64))
ai=4294967295
cD=d&ai
cE=ax&ai
cF=cD*cE
cG=int64(uint64(cF)>>(uint(x)%64))+cD*cC
cH=cE*cB+cG&ai
*_i64(a,uint32(fM)+8)=ax*cA+cA*d+cB*cC+int64(uint64(cG)>>(uint(x)%64))+int64(uint64(cH)>>(uint(x)%64))
*_i64(a,uint32(fM))=cF&ai|cH<<(uint(x)%64)
fN=b+256
cI=k*0
O=32
ay=int64(uint64(k)>>(uint(O)%64))
az=4294967295
aA=k&az
cJ=aA*aA
cK=aA*ay
cL=int64(uint64(cJ)>>(uint(O)%64))+cK
cM=cK+cL&az
*_i64(a,uint32(fN)+8)=cI+cI+ay*ay+int64(uint64(cL)>>(uint(O)%64))+int64(uint64(cM)>>(uint(O)%64))
*_i64(a,uint32(fN))=cJ&az|cM<<(uint(O)%64)
fO=b+208
cN=i*0
P=32
aB=int64(uint64(i)>>(uint(P)%64))
aC=4294967295
aD=i&aC
cO=aD*aD
cP=aD*aB
cQ=int64(uint64(cO)>>(uint(P)%64))+cP
cR=cP+cQ&aC
*_i64(a,uint32(fO)+8)=cN+cN+aB*aB+int64(uint64(cQ)>>(uint(P)%64))+int64(uint64(cR)>>(uint(P)%64))
*_i64(a,uint32(fO))=cO&aC|cR<<(uint(P)%64)
fP=b+464
cS=n*0
Q=32
aE=int64(uint64(n)>>(uint(Q)%64))
aF=4294967295
aG=n&aF
cT=aG*aG
cU=aG*aE
cV=int64(uint64(cT)>>(uint(Q)%64))+cU
cW=cU+cV&aF
*_i64(a,uint32(fP)+8)=cS+cS+aE*aE+int64(uint64(cV)>>(uint(Q)%64))+int64(uint64(cW)>>(uint(Q)%64))
*_i64(a,uint32(fP))=cT&aF|cW<<(uint(Q)%64)
fQ=b+160
aH=h<<1
cX=0
y=32
cY=int64(uint64(c)>>(uint(y)%64))
cZ=int64(uint64(aH)>>(uint(y)%64))
aj=4294967295
c0=c&aj
c1=aH&aj
c2=c0*c1
c3=int64(uint64(c2)>>(uint(y)%64))+c0*cZ
c4=c1*cY+c3&aj
*_i64(a,uint32(fQ)+8)=aH*cX+cX*c+cY*cZ+int64(uint64(c3)>>(uint(y)%64))+int64(uint64(c4)>>(uint(y)%64))
*_i64(a,uint32(fQ))=c2&aj|c4<<(uint(y)%64)
fR=b+304
c5=g*0
R=32
aI=int64(uint64(g)>>(uint(R)%64))
aJ=4294967295
aK=g&aJ
c6=aK*aK
c7=aK*aI
c8=int64(uint64(c6)>>(uint(R)%64))+c7
c9=c7+c8&aJ
*_i64(a,uint32(fR)+8)=c5+c5+aI*aI+int64(uint64(c8)>>(uint(R)%64))+int64(uint64(c9)>>(uint(R)%64))
*_i64(a,uint32(fR))=c6&aJ|c9<<(uint(R)%64)
fS=b+448
da=p*0
S=32
aL=int64(uint64(p)>>(uint(S)%64))
aM=4294967295
aN=p&aM
db=aN*aN
dc=aN*aL
dd=int64(uint64(db)>>(uint(S)%64))+dc
de=dc+dd&aM
*_i64(a,uint32(fS)+8)=da+da+aL*aL+int64(uint64(dd)>>(uint(S)%64))+int64(uint64(de)>>(uint(S)%64))
*_i64(a,uint32(fS))=db&aM|de<<(uint(S)%64)
fT=b+432
df=o*0
T=32
aO=int64(uint64(o)>>(uint(T)%64))
aP=4294967295
aQ=o&aP
dg=aQ*aQ
dh=aQ*aO
di=int64(uint64(dg)>>(uint(T)%64))+dh
dj=dh+di&aP
*_i64(a,uint32(fT)+8)=df+df+aO*aO+int64(uint64(di)>>(uint(T)%64))+int64(uint64(dj)>>(uint(T)%64))
*_i64(a,uint32(fT))=dg&aP|dj<<(uint(T)%64)
fU=b+80
aR=k<<1
dk=0
z=32
dl=int64(uint64(e)>>(uint(z)%64))
dm=int64(uint64(aR)>>(uint(z)%64))
ak=4294967295
dn=e&ak
do=aR&ak
dp=dn*do
dq=int64(uint64(dp)>>(uint(z)%64))+dn*dm
dr=do*dl+dq&ak
*_i64(a,uint32(fU)+8)=aR*dk+dk*e+dl*dm+int64(uint64(dq)>>(uint(z)%64))+int64(uint64(dr)>>(uint(z)%64))
*_i64(a,uint32(fU))=dp&ak|dr<<(uint(z)%64)
fV=b+144
aS=g<<1
ds=0
A=32
dt=int64(uint64(c)>>(uint(A)%64))
du=int64(uint64(aS)>>(uint(A)%64))
al=4294967295
dv=c&al
dw=aS&al
dx=dv*dw
dy=int64(uint64(dx)>>(uint(A)%64))+dv*du
dz=dw*dt+dy&al
*_i64(a,uint32(fV)+8)=aS*ds+ds*c+dt*du+int64(uint64(dy)>>(uint(A)%64))+int64(uint64(dz)>>(uint(A)%64))
*_i64(a,uint32(fV))=dx&al|dz<<(uint(A)%64)
fW=b+16
aT=i<<1
dA=0
B=32
dB=int64(uint64(d)>>(uint(B)%64))
dC=int64(uint64(aT)>>(uint(B)%64))
am=4294967295
dD=d&am
dE=aT&am
dF=dD*dE
dG=int64(uint64(dF)>>(uint(B)%64))+dD*dC
dH=dE*dB+dG&am
*_i64(a,uint32(fW)+8)=aT*dA+dA*d+dB*dC+int64(uint64(dG)>>(uint(B)%64))+int64(uint64(dH)>>(uint(B)%64))
*_i64(a,uint32(fW))=dF&am|dH<<(uint(B)%64)
fX=b+416
dI=0
C=n<<1
D=32
dJ=int64(uint64(C)>>(uint(D)%64))
dK=int64(uint64(h)>>(uint(D)%64))
an=4294967295
dL=C&an
dM=h&an
dN=dL*dM
dO=int64(uint64(dN)>>(uint(D)%64))+dL*dK
dP=dM*dJ+dO&an
*_i64(a,uint32(fX)+8)=h*dI+dI*C+dJ*dK+int64(uint64(dO)>>(uint(D)%64))+int64(uint64(dP)>>(uint(D)%64))
*_i64(a,uint32(fX))=dN&an|dP<<(uint(D)%64)
fY=b+384
dQ=0
E=p<<1
F=32
dR=int64(uint64(E)>>(uint(F)%64))
dS=int64(uint64(l)>>(uint(F)%64))
ao=4294967295
dT=E&ao
dU=l&ao
dV=dT*dU
dW=int64(uint64(dV)>>(uint(F)%64))+dT*dS
dX=dU*dR+dW&ao
*_i64(a,uint32(fY)+8)=l*dQ+dQ*E+dR*dS+int64(uint64(dW)>>(uint(F)%64))+int64(uint64(dX)>>(uint(F)%64))
*_i64(a,uint32(fY))=dV&ao|dX<<(uint(F)%64)
fZ=b+352
dY=0
G=o<<1
H=32
dZ=int64(uint64(G)>>(uint(H)%64))
d0=int64(uint64(j)>>(uint(H)%64))
ap=4294967295
d1=G&ap
d2=j&ap
d3=d1*d2
d4=int64(uint64(d3)>>(uint(H)%64))+d1*d0
d5=d2*dZ+d4&ap
*_i64(a,uint32(fZ)+8)=j*dY+dY*G+dZ*d0+int64(uint64(d4)>>(uint(H)%64))+int64(uint64(d5)>>(uint(H)%64))
*_i64(a,uint32(fZ))=d3&ap|d5<<(uint(H)%64)
aq= *_i64(a,uint32(b)+416)
d6= *_i64(a,uint32(b)+144)
d7=aq-d6
d8= *_i64(a,uint32(b)+80)
aU=d7+d8
f8= *_i64(a,uint32(b)+352)
aV=aU+f8
d9= *_i64(a,uint32(b)+432)
aW= *_i64(a,uint32(b)+464)
aX=d9+aW
ea= *_i64(a,uint32(b)+160)
f9= *_i64(a,uint32(b)+304)
aY=ea+f9
eb=aX-aY
ec= *_i64(a,uint32(b)+256)
ga= *_i64(a,uint32(b)+96)
aZ=ec+ga
ed= *_i64(a,uint32(b)+112)
ee= *_i64(a,uint32(b)+320)
gb= *_i64(a,uint32(b)+176)
U=ee+gb
ef=ed-U
gc= *_i64(a,uint32(b)+272)
a0=ef+gc
ar=55
gd= *_i64(a,uint32(b)+280)
ge= *_i64(a,uint32(b)+120)
gf= *_i64(a,uint32(b)+328)
gg= *_i64(a,uint32(b)+184)
eg=base.I64_extend_i32_u(base.B2i32(uint64(U)<uint64(ee)))+(gf+gg)
eh=base.I64_extend_i32_u(base.B2i32(uint64(a0)<uint64(ef)))+(gd+(ge-eg-base.I64_extend_i32_u(base.B2i32(uint64(ed)<uint64(U)))))
ei=9
a1=aZ+(int64(uint64(a0)>>(uint(ar)%64))|eh<<(uint(ei)%64))
a2=eb+a1
ej=56
gh= *_i64(a,uint32(b)+264)
gi= *_i64(a,uint32(b)+104)
ek=base.I64_extend_i32_u(base.B2i32(uint64(a1)<uint64(aZ)))+(base.I64_extend_i32_u(base.B2i32(uint64(aZ)<uint64(ec)))+(gh+gi)+int64(uint64(eh)>>(uint(ar)%64)))
el= *_i64(a,uint32(b)+472)
gj= *_i64(a,uint32(b)+440)
gk= *_i64(a,uint32(b)+168)
gl= *_i64(a,uint32(b)+312)
em=base.I64_extend_i32_u(base.B2i32(uint64(a2)<uint64(eb)))+(ek+(base.I64_extend_i32_u(base.B2i32(uint64(aX)<uint64(d9)))+(el+gj)-(base.I64_extend_i32_u(base.B2i32(uint64(aY)<uint64(ea)))+(gk+gl))-base.I64_extend_i32_u(base.B2i32(uint64(aX)<uint64(aY)))))
en=8
a3=aV+(int64(uint64(a2)>>(uint(ej)%64))|em<<(uint(en)%64))
eo=72057594037927935
*_i64(a,uint32(l0)+8)=a3&eo
ep= *_i64(a,uint32(b)+384)
eq=ep-aq
a4=d8+eq
gm= *_i64(a,uint32(b)+16)
a5=a4+gm
er= *_i64(a,uint32(b)+448)
es=er-aW
gn= *_i64(a,uint32(b)+32)
a6=es+gn
gp= *_i64(a,uint32(b)+208)
a7=a6+gp
a8=a7+a1
gq= *_i64(a,uint32(b)+48)
a9=U+gq
gr= *_i64(a,uint32(b)+224)
ba=a9+gr
gs= *_i64(a,uint32(b)+232)
gt= *_i64(a,uint32(b)+56)
et=base.I64_extend_i32_u(base.B2i32(uint64(ba)<uint64(a9)))+(gs+(base.I64_extend_i32_u(base.B2i32(uint64(a9)<uint64(U)))+(eg+gt)))
bb=a8+(int64(uint64(ba)>>(uint(ar)%64))|et<<(uint(ei)%64))
gu= *_i64(a,uint32(b)+216)
gv= *_i64(a,uint32(b)+40)
gw= *_i64(a,uint32(b)+456)
eu=base.I64_extend_i32_u(base.B2i32(uint64(bb)<uint64(a8)))+(base.I64_extend_i32_u(base.B2i32(uint64(a8)<uint64(a7)))+(base.I64_extend_i32_u(base.B2i32(uint64(a7)<uint64(a6)))+(gu+(base.I64_extend_i32_u(base.B2i32(uint64(a6)<uint64(es)))+(gv+(gw-el-base.I64_extend_i32_u(base.B2i32(uint64(er)<uint64(aW)))))))+ek)+int64(uint64(et)>>(uint(ar)%64)))
bc=a5+(int64(uint64(bb)>>(uint(ej)%64))|eu<<(uint(en)%64))
*_i64(a,uint32(l0)+40)=bc&eo
f0=b- -64
ev=e*0
V=32
bd=int64(uint64(e)>>(uint(V)%64))
be=4294967295
bf=e&be
ew=bf*bf
ex=bf*bd
ey=int64(uint64(ew)>>(uint(V)%64))+ex
ez=ex+ey&be
*_i64(a,uint32(f0)+8)=ev+ev+bd*bd+int64(uint64(ey)>>(uint(V)%64))+int64(uint64(ez)>>(uint(V)%64))
*_i64(a,uint32(f0))=ew&be|ez<<(uint(V)%64)
f1=b+128
eA=c*0
W=32
bg=int64(uint64(c)>>(uint(W)%64))
bh=4294967295
bi=c&bh
eB=bi*bi
eC=bi*bg
eD=int64(uint64(eB)>>(uint(W)%64))+eC
eE=eC+eD&bh
*_i64(a,uint32(f1)+8)=eA+eA+bg*bg+int64(uint64(eD)>>(uint(W)%64))+int64(uint64(eE)>>(uint(W)%64))
*_i64(a,uint32(f1))=eB&bh|eE<<(uint(W)%64)
eF=d*0
X=32
bj=int64(uint64(d)>>(uint(X)%64))
bk=4294967295
bl=d&bk
eG=bl*bl
eH=bl*bj
eI=int64(uint64(eG)>>(uint(X)%64))+eH
eJ=eH+eI&bk
*_i64(a,uint32(b)+8)=eF+eF+bj*bj+int64(uint64(eI)>>(uint(X)%64))+int64(uint64(eJ)>>(uint(X)%64))
*_i64(a,uint32(b))=eG&bk|eJ<<(uint(X)%64)
f2=b+288
eK=0
I=32
eL=int64(uint64(C)>>(uint(I)%64))
eM=int64(uint64(g)>>(uint(I)%64))
as=4294967295
eN=C&as
eO=g&as
eP=eN*eO
eQ=int64(uint64(eP)>>(uint(I)%64))+eN*eM
eR=eO*eL+eQ&as
*_i64(a,uint32(f2)+8)=g*eK+eK*C+eL*eM+int64(uint64(eQ)>>(uint(I)%64))+int64(uint64(eR)>>(uint(I)%64))
*_i64(a,uint32(f2))=eP&as|eR<<(uint(I)%64)
f3=b+240
eS=0
J=32
eT=int64(uint64(E)>>(uint(J)%64))
eU=int64(uint64(k)>>(uint(J)%64))
at=4294967295
eV=E&at
eW=k&at
eX=eV*eW
eY=int64(uint64(eX)>>(uint(J)%64))+eV*eU
eZ=eW*eT+eY&at
*_i64(a,uint32(f3)+8)=k*eS+eS*E+eT*eU+int64(uint64(eY)>>(uint(J)%64))+int64(uint64(eZ)>>(uint(J)%64))
*_i64(a,uint32(f3))=eX&at|eZ<<(uint(J)%64)
f4=b+192
e0=0
K=32
e1=int64(uint64(G)>>(uint(K)%64))
e2=int64(uint64(i)>>(uint(K)%64))
au=4294967295
e3=G&au
e4=i&au
e5=e3*e4
e6=int64(uint64(e5)>>(uint(K)%64))+e3*e2
e7=e4*e1+e6&au
*_i64(a,uint32(f4)+8)=i*e0+e0*G+e1*e2+int64(uint64(e6)>>(uint(K)%64))+int64(uint64(e7)>>(uint(K)%64))
*_i64(a,uint32(f4))=e5&au|e7<<(uint(K)%64)
f5=b+400
e8=h*0
Y=32
bm=int64(uint64(h)>>(uint(Y)%64))
bn=4294967295
bo=h&bn
e9=bo*bo
fa=bo*bm
fb=int64(uint64(e9)>>(uint(Y)%64))+fa
fc=fa+fb&bn
*_i64(a,uint32(f5)+8)=e8+e8+bm*bm+int64(uint64(fb)>>(uint(Y)%64))+int64(uint64(fc)>>(uint(Y)%64))
*_i64(a,uint32(f5))=e9&bn|fc<<(uint(Y)%64)
f6=b+368
fd=l*0
Z=32
bp=int64(uint64(l)>>(uint(Z)%64))
bq=4294967295
br=l&bq
fe=br*br
ff=br*bp
fg=int64(uint64(fe)>>(uint(Z)%64))+ff
fh=ff+fg&bq
*_i64(a,uint32(f6)+8)=fd+fd+bp*bp+int64(uint64(fg)>>(uint(Z)%64))+int64(uint64(fh)>>(uint(Z)%64))
*_i64(a,uint32(f6))=fe&bq|fh<<(uint(Z)%64)
f7=b+336
fi=j*0
aa=32
bs=int64(uint64(j)>>(uint(aa)%64))
bt=4294967295
bu=j&bt
fj=bu*bu
fk=bu*bs
fl=int64(uint64(fj)>>(uint(aa)%64))+fk
fm=fk+fl&bt
*_i64(a,uint32(f7)+8)=fi+fi+bs*bs+int64(uint64(fl)>>(uint(aa)%64))+int64(uint64(fm)>>(uint(aa)%64))
*_i64(a,uint32(f7))=fj&bt|fm<<(uint(aa)%64)
bv= *_i64(a,uint32(b)+64)
fn= *_i64(a,uint32(b)+128)
fo=bv-fn
fp= *_i64(a,uint32(b)+288)
gx= *_i64(a,uint32(b)+400)
av=fp+gx
bw=fo+av
gy= *_i64(a,uint32(b)+336)
bx=bw+gy
gz= *_i64(a,uint32(b)+192)
by=bx+gz
gA= *_i64(a,uint32(b)+360)
fq= *_i64(a,uint32(b)+88)
fr= *_i64(a,uint32(b)+424)
gB= *_i64(a,uint32(b)+152)
f=56
fs=base.I64_extend_i32_u(base.B2i32(uint64(a3)<uint64(aV)))+(base.I64_extend_i32_u(base.B2i32(uint64(aV)<uint64(aU)))+(gA+(base.I64_extend_i32_u(base.B2i32(uint64(aU)<uint64(d7)))+(fq+(fr-gB-base.I64_extend_i32_u(base.B2i32(uint64(aq)<uint64(d6)))))))+int64(uint64(em)>>(uint(f)%64)))
L=8
bz=by+(fs<<(uint(L)%64)|int64(uint64(a3)>>(uint(f)%64)))
N=72057594037927935
*_i64(a,uint32(l0)+16)=bz&N
ft= *_i64(a,uint32(b))
bA=bv+ft
gC= *_i64(a,uint32(b)+368)
bB=bA+gC
fu=bB-av
gD= *_i64(a,uint32(b)+240)
bC=fu+gD
gE= *_i64(a,uint32(b)+24)
gF= *_i64(a,uint32(b)+392)
fv=base.I64_extend_i32_u(base.B2i32(uint64(bc)<uint64(a5)))+(base.I64_extend_i32_u(base.B2i32(uint64(a5)<uint64(a4)))+(gE+(base.I64_extend_i32_u(base.B2i32(uint64(a4)<uint64(eq)))+(fq+(gF-fr-base.I64_extend_i32_u(base.B2i32(uint64(ep)<uint64(aq)))))))+int64(uint64(eu)>>(uint(f)%64)))
bD=bC+(int64(uint64(bc)>>(uint(f)%64))|fv<<(uint(L)%64))
*_i64(a,uint32(l0)+48)=bD&N
gG= *_i64(a,uint32(b)+200)
gH= *_i64(a,uint32(b)+344)
gI= *_i64(a,uint32(b)+296)
gJ= *_i64(a,uint32(b)+408)
fw=base.I64_extend_i32_u(base.B2i32(uint64(av)<uint64(fp)))+(gI+gJ)
fx= *_i64(a,uint32(b)+72)
gK= *_i64(a,uint32(b)+136)
fy=base.I64_extend_i32_u(base.B2i32(uint64(bz)<uint64(by)))+(base.I64_extend_i32_u(base.B2i32(uint64(by)<uint64(bx)))+(gG+(base.I64_extend_i32_u(base.B2i32(uint64(bx)<uint64(bw)))+(gH+(base.I64_extend_i32_u(base.B2i32(uint64(bw)<uint64(fo)))+(fw+(fx-gK-base.I64_extend_i32_u(base.B2i32(uint64(bv)<uint64(fn)))))))))+int64(uint64(fs)>>(uint(f)%64)))
fz=fy<<(uint(L)%64)|int64(uint64(bz)>>(uint(f)%64))
fA=1
fB=72057594037927934
bE=fz+ba<<(uint(fA)%64)&fB
*_i64(a,uint32(l0)+24)=bE&N
gL= *_i64(a,uint32(b)+248)
gM= *_i64(a,uint32(b)+376)
gN= *_i64(a,uint32(b)+8)
fC=base.I64_extend_i32_u(base.B2i32(uint64(bD)<uint64(bC)))+(base.I64_extend_i32_u(base.B2i32(uint64(bC)<uint64(fu)))+(gL+(base.I64_extend_i32_u(base.B2i32(uint64(bB)<uint64(bA)))+(gM+(base.I64_extend_i32_u(base.B2i32(uint64(bA)<uint64(ft)))+(fx+gN)))-fw-base.I64_extend_i32_u(base.B2i32(uint64(bB)<uint64(av)))))+int64(uint64(fv)>>(uint(f)%64)))
fD=fC<<(uint(L)%64)|int64(uint64(bD)>>(uint(f)%64))
bF=fD+a0<<(uint(fA)%64)&fB
*_i64(a,uint32(l0)+56)=bF&N
fE=(base.I64_extend_i32_u(base.B2i32(uint64(bF)<uint64(fD)))+int64(uint64(fC)>>(uint(f)%64)))<<(uint(L)%64)|int64(uint64(bF)>>(uint(f)%64))
*_i64(a,uint32(l0)+32)=fE+(bb&N+((base.I64_extend_i32_u(base.B2i32(uint64(bE)<uint64(fz)))+int64(uint64(fy)>>(uint(f)%64)))<<(uint(L)%64)|int64(uint64(bE)>>(uint(f)%64))))
*_i64(a,uint32(l0))=a2&N+fE
m.G0=b+480
return
}
func Fn20540(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var a1,a2,a3,c,y,a4,a5,z,a6,b,ac,a7,a8,A,a9,ba int32
var i,j,bb,bc,B,bd,be,bf,C,bg,e,ad,D,ae,af,ag int32
var ah,ai,E,g,aj,k,bh,bi,bj,F,bk,bl,bm,bn,bo,bp int32
var bq,G,br,bs,bt,bu,ak,bv,al,am,an,u,ao,H,bw,l int32
var ap,aq,ar,as,at,I,au,av,bx,by,aw,bz,ax,ay,J,az int32
var f,v,h,K,L,aA,N,aB,r,O,aC,aD,bA,aE,aF,bB int32
var aG,P,aH,Q,R,aI,S,bC,aJ,s,p,bD,aK,aL,aM,bE int32
var bF,aN,T,aO,bG,bH,aP,bI,t,bJ,U,w,aQ,aR,aS,q int32
var bK,bL,bM,bN,bO,bP,aT,n,aU,aV,bQ,bR,bS,bT,V,bU int32
var bV,bW,bX,bY,bZ,b0,W,b1,X,x,b2,b3,b4,b5,Y,b6 int32
var o,Z,b7,b8,aa,b9,ca,cb,cc,cd,ce,cf,cg,ab,ch,ci int32
var cj,aW,aX,ck,aY,aZ,cl,cm,cn,a0,d int32
_=bD
a1=m.G0
a2=m.G4
if a1-a2<65536{goto l
}
a3=m.G0
c=a3-16
m.G0=c
*_i32(a,uint32(c)+8)=l5
*_i32(a,uint32(c)+12)=l4
y=int32(*_u8(a,uint32(l0)+80))
if y&8==0{goto m
}
b= *_i32(a,uint32(l0)+68)
ac= *_i32(a,uint32(l0)+84)
if ac!=0{goto n
}
t=l0+72
bJ= *_i32(a,uint32(l0)+72)
if bJ!=0{goto o
}
aT=0
n=l5&(aT-b)
aU=aT
p:aV=0
if b!=aU{X=l1
x=aV
goto e
}
bQ=int32(*_u8(a,uint32(l0)+80))
if bQ&3==1{goto q
}
r:if uint32(l3)<uint32(b){goto s
}
bV= *_i32(a,uint32(l0)+112)
bW= *_i32(a,uint32(bV)+4)
bX=m.T0[bW].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l0+16,b)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{goto t
}
*_i32(a,uint32(t))=0
X=l1+b
x=b
e:if n==0{aX=x
goto f
}
b2=int32(*_u8(a,uint32(l0)+80))
if b2&3!=1{o=n
goto g
}
b3= *_i32(a,uint32(c)+8)
if n!=b3{o=n
goto g
}
if uint32(n)<uint32(b){goto u
}
o=n-b
g:Z=x+o
if uint32(l3)<uint32(Z){goto v
}
if o==0{aX=Z
goto f
}
ca= *_i32(a,uint32(c)+12)
cb= *_i32(a,uint32(l0)+112)
cc= *_i32(a,uint32(cb)+4)
cd=m.T0[cc].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,X,ca,o)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto w
}
ci= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=ci+o
cj= *_i32(a,uint32(c)+8)
aW=cj-o
*_i32(a,uint32(c)+8)=aW
aY=Z
aZ=aW
x:if aZ!=0{goto y
}
a0=1
z: *_i32(a,uint32(l2))=aY
d=a0
b:m.G0=c+16
return d
l:base.Wasm_trap_unreachable()
for{}
m:Fn17928(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn17929(m,9125473,242,8895869)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
z=0
Fn17930(m,57,114,z,z)
a=m.M
a6=m.ExcPending
if a6==0{d=z
goto b
}
a:return 0
n:if l4==0{goto d
}
if l1!=l4{goto d
}
if uint32(l3)<uint32(l5){goto d
}
if y&1!=0{goto A
}
d:Fn17928(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn17929(m,9125473,257,8895869)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
A=0
Fn17930(m,57,102,A,A)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
d=A
goto b
A:if y&2==0{goto B
}
ba=base.I32_rem_u_s(l5,b)
i=b-ba
j=i+l5
if uint32(l3)<uint32(j){goto C
}
if 257<=uint32(i){goto D
}
e=i-1
if ac!=768{goto E
}
if uint32(i)<2{goto h
}
if e==0{goto h
}
base.MemoryFill(m,l1+l5,int32(0),e)
h: *_u8(a,uint32(l1+l5+i-1))=uint8(e)
k=j
c:bh=base.I32_rem_u_s(k,b)
if bh!=0{goto F
}
bl= *_i32(a,uint32(l0)+112)
bm= *_i32(a,uint32(bl)+4)
bn=m.T0[bm].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l4,k)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto G
}
bs= *_i32(a,uint32(l0)+92)
if bs!=0{goto H
}
I: *_i32(a,uint32(l2))=k
ak=1
bv=int32(*_u8(a,uint32(l0)+80))
if bv&2!=0{d=ak
goto b
}
al= *_i32(a,uint32(l0)+120)
am=l0+88
an=l0+92
u= *_i32(a,uint32(l0)+96)
ao=0
H= *_i32(a,uint32(l0)+84)
switch H-768{case 0:goto J
case 1:goto K
case 2,3:goto i
default:}
switch H-65277{case 0,2:goto i
case 1:T=ao
goto j
default:}
if H!=256{T=ao
goto j
}
i:bz= *_i32(a,uint32(l2))
ax=bz-b
*_i32(a,uint32(l2))=ax
ay=ax
J=l1+b
L:az=u+base.B2i32(b!=1)
f= *_i32(a,uint32(l2))
if uint32(az)<=uint32(f){goto M
}
aN=0
N:T=aN
j:aO=T
O:if aO!=0{d=ak
goto b
}
Fn17928(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn17929(m,9125473,315,8895869)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
aP=0
Fn17930(m,57,102,aP,aP)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
d=0
goto b
B:k=l5
goto c
C:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9125473,270,8895869)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
B=0
Fn17930(m,57,102,B,B)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
d=B
goto b
D:Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9125473,275,8895869)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
C=0
Fn17930(m,57,102,C,C)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d=C
goto b
E:if uint32(j)<=uint32(l5){k=j
goto c
}
ad=i&7
if ad!=0{goto P
}
ai=l5
Q:if uint32(i-1)<7{k=j
goto c
}
E=ai
R:g=l1+E
*_u8(a,uint32(g))=uint8(e)
*_u8(a,uint32(g+7))=uint8(e)
*_u8(a,uint32(g+6))=uint8(e)
*_u8(a,uint32(g+5))=uint8(e)
*_u8(a,uint32(g+4))=uint8(e)
*_u8(a,uint32(g+3))=uint8(e)
*_u8(a,uint32(g+2))=uint8(e)
*_u8(a,uint32(g+1))=uint8(e)
aj=E+8
if uint32(aj)<uint32(j){E=aj
goto R
}
k=j
goto c
P:D=l5
ae=ad
S: *_u8(a,uint32(l1+D))=uint8(e)
af=1
ag=D+af
ah=ae-af
if ah!=0{D=ag
ae=ah
goto S
}
ai=ag
goto Q
F:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9125473,292,8895869)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
F=0
Fn17930(m,57,102,F,F)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
d=F
goto b
G:Fn17928(m)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Fn17929(m,9125473,298,8895869)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
G=0
Fn17930(m,57,102,G,G)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
d=G
goto b
H:bt= *_i32(a,uint32(l0)+88)
Fn18829(m,bt,9125473,303)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i64(a,uint32(l0)+88)=0
goto I
J:l= *_i32(a,uint32(l2))
ap=u+1
if uint32(ap)<=uint32(l){goto T
}
aw=0
U:aO=aw
goto O
K:bw= *_i32(a,uint32(l2))
ay=bw
J=l1
goto L
T:aq=1
ar=int32(*_u8(a,uint32(l1+l-aq)))
as=ar+aq
at=0
I=ar+ap
au=(b-as)&(b^-1)|(l-I^I|(I^l)^l)
if at<=au{goto V
}
av=at
W: *_i32(a,uint32(l2))=l-av
bx=Fn22846(m,l2,l,l1,am,an,b,u,au>>31^-1,al)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
aw=bx
goto U
V:av=as
goto W
M:if b!=1{goto X
}
aM= -1
Y:bE=Fn22846(m,l2,ay,J,am,an,b,u,aM,al)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aN=bE
goto N
X:v=J+f
h=int32(*_u8(a,uint32(v-1)))
K=az+h
L=(f-K^K|(K^f)^f^ -1)>>31
if f==0{s=L
goto k
}
if f!=1{goto Z
}
R=0
aI=L
aa:S= -1
bC=int32(*_u8(a,uint32(v+(R^S))))
if uint32(h)<uint32(R){goto ab
}
aJ=bC^h^S
ac:s=aJ&aI
k:p=255
bD=base.B2i32(s&p==p)
if s&p==p{goto ad
}
aK=0
ae: *_i32(a,uint32(l2))=aK+f
if s&p==p{goto af
}
aL=0
ag:aM=aL
goto Y
Z:aA=256
if uint32(aA)<=uint32(f){goto ah
}
N=f
ai:aB=1
r=0
O=v-aB
aC=L
aj:aD= -1
bA=int32(*_u8(a,uint32(O)))
if uint32(h)<uint32(r){goto ak
}
aE=bA^h^aD| -256
al:aF= -1
bB=int32(*_u8(a,uint32(v+(r^-2))))
if uint32(h)<=uint32(r){goto am
}
aG=bB^h^aF| -256
an:P=aE&aC&aG
aH=2
Q=r+aH
if N&510!=Q{r=Q
O=O-aH
aC=P
goto aj
}
if N&aB==0{s=P
goto k
}
R=Q
aI=P
goto aa
ah:N=aA
goto ai
ak:aE=aD
goto al
am:aG=aF
goto an
ab:aJ=S
goto ac
ad:aK=h^ -1
goto ae
af:aL= -1
goto ag
o:U=c+12
w=c+8
aQ= *_i32(a,uint32(w))
aR= *_i32(a,uint32(t))
aS=b-aR
if uint32(aQ)<uint32(aS){goto ao
}
q=aS
ap:if q!=0{goto aq
}
ar:bL= *_i32(a,uint32(w))
*_i32(a,uint32(w))=bL-q
bM= *_i32(a,uint32(t))
*_i32(a,uint32(t))=bM+q
bN= *_i32(a,uint32(U))
*_i32(a,uint32(U))=bN+q
bO= *_i32(a,uint32(w))
bP= *_i32(a,uint32(l0)+72)
n=bO&(0-b)
aU=bP
goto p
ao:q=aQ
goto ap
aq:bK= *_i32(a,uint32(U))
base.MemoryCopy(m,l0+16+aR,bK,q)
goto ar
q:bR= *_i32(a,uint32(c)+8)
if bR==0{X=l1
x=aV
goto e
}
goto r
s:Fn17928(m)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Fn17929(m,9125473,334,8895869)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
V=0
Fn17930(m,57,106,V,V)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
d=V
goto b
t:Fn17928(m)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn17929(m,9125473,338,8895869)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
W=0
Fn17930(m,57,102,W,W)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
d=W
goto b
f:ck= *_i32(a,uint32(c)+8)
aY=aX
aZ=ck
goto x
u:Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9125473,348,8895869)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Y=0
Fn17930(m,57,106,Y,Y)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
d=Y
goto b
v:Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9125473,355,8895869)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aa=0
Fn17930(m,57,106,aa,aa)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
d=aa
goto b
w:Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9125473,361,8895869)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ab=0
Fn17930(m,57,102,ab,ab)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
d=ab
goto b
y:cl=Fn22824(m,l0+16,t,b,c+12,c+8)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl!=0{cn= *_i32(a,uint32(c)+8)
a0=base.B2i32(cn==0)
goto z
}
d=0
goto b
}
func Fn21675(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,aB,W,ao,c,b,p,q,r,S,T,z,A,B,C,D int32
var s,t,u,v,w,x,y,E,F,G,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,ap,a1,aq,a2,V,a3,a4,a5,H,I,J,e,f int32
var g,h,i,j,k,K,L,N,O,P,Q,R,l,n,o,ar int32
var as,at,a6,Z,au,a7,a8,av,a9,aw,ax,ba,bb,aa,bc,bd int32
var be,ab,bf,bg,ac,bh,bi,bj,bk,ad,bl,bm,ae,bn,bo,bp int32
var bq,af,br,bs,ag,bt,bu,bv,bw,ah,bx,by,ai,bz,bA,bB int32
var bC,bD,bE,aj,bF,bG,ak,bH,bI,bJ,bK,al,bL,bM,am,bN int32
var bO,an,bP,bQ,bR,bS,bT,bU,X,bV,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,ay,b6,b7,Y,b8,az,b9,aA,ca,cb,U int32
var cc int64
d=0
aB=m.G0
W=aB-16
m.G0=W
*_i32(a,uint32(W)+8)=d
if l0==d{U=d
goto d
}
if l1==0{goto l
}
ao= *_i32(a,uint32(l1))
if ao==0{goto l
}
c=l1
b=ao
p=d
q=d
r=d
S=d
T=d
z=d
A=d
B=d
C=d
D=d
s=d
t=d
u=d
v=d
w=d
x=d
y=d
E=d
F=d
G=d
r:aC=int32(*_u8(a,uint32(b)))
switch aC-97{case 0:goto s
default:H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
case 2:goto t
case 3:goto u
case 10:goto v
case 15:goto w
case 18:goto x
case 20:goto y
}
c:ar=c+20
as= *_i32(a,uint32(ar))
if as!=0{c=ar
b=as
p=H
q=I
r=J
S=e
T=f
z=g
A=h
B=i
C=j
D=k
s=K
t=L
u=N
v=O
w=P
x=Q
y=R
E=l
F=n
G=o
goto r
}
at= *_i32(a,uint32(l0))
if at==0{goto z
}
a6= *_i32(a,uint32(at)+4)
Z=a6
A:if n==0{goto m
}
au=l0+4
a7=Fn20070(m,au,n,k,Z)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto B
}
av= *_i32(a,uint32(au))
if av==0{goto C
}
a9= *_i32(a,uint32(av)+12)
aw=1
ax=int32(uint32(a9)>>(uint(aw)%32))&aw
D:if ax==0{goto m
}
Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9131015,560,8568189)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
aa=0
Fn17930(m,57,183,aa,aa)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
U=aa
d:m.G0=W+16
return U
n:U=1
goto d
l:cb= *_i32(a,uint32(l0))
if cb!=0{}
E:goto n
e:Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9112137,V,8673396)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(W))=b
Fn17930(m,57,252,9040380,W)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
U=0
goto d
F:if s==0{H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=c
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=c
goto c
}
V=273
goto e
b:H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
y:a0=int32(*_u8(a,uint32(b)+1))
switch a0-107{case 0:goto G
default:H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
case 8:goto H
}
x:aR=int32(*_u8(a,uint32(b)+1))
switch aR-101{case 0:goto I
default:H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
case 16:goto J
}
w:aJ=int32(*_u8(a,uint32(b)+1))
switch aJ-97{case 0:goto K
default:H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
case 17:goto L
}
v:aG=int32(*_u8(a,uint32(b)+1))
if aG!=101{goto b
}
aH=int32(*_u8(a,uint32(b)+2))
if aH!=121{goto b
}
aI=int32(*_u8(a,uint32(b)+3))
if aI!=0{goto b
}
if r==0{H=p
I=q
J=c
e=c
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=124
goto e
u:aF=Fn37990(m,8464904,b+1)
a=m.M
if aF!=0{goto b
}
if x==0{H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=c
R=y
l=E
n=c
o=G
goto c
}
V=90
goto e
t:aE=Fn37990(m,8859825,b+1)
a=m.M
if aE!=0{goto b
}
if y==0{H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=c
l=c
n=F
o=G
goto c
}
V=79
goto e
s:aD=Fn37990(m,8702584,b+1)
a=m.M
if aD!=0{goto b
}
if p==0{H=c
I=q
J=r
e=S
f=T
g=c
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=68
goto e
L:aQ=Fn37990(m,8594315,b+2)
a=m.M
if aQ!=0{goto b
}
if v==0{H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=c
K=s
L=t
N=u
O=c
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=183
goto e
K:aK=int32(*_u8(a,uint32(b)+2))
if aK!=114{goto b
}
aL=int32(*_u8(a,uint32(b)+3))
if aL!=116{goto b
}
aM=int32(*_u8(a,uint32(b)+4))
if aM!=121{goto b
}
aN=int32(*_u8(a,uint32(b)+5))
switch aN-117{case 0:goto M
case 1:default:H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
aP=Fn37990(m,8702635,b+6)
a=m.M
if aP!=0{goto b
}
if w==0{H=p
I=q
J=r
e=S
f=T
g=z
h=c
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=c
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=168
goto e
M:aO=Fn37990(m,8702635,b+6)
a=m.M
if aO!=0{goto b
}
if q==0{H=p
I=c
J=r
e=S
f=c
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=157
goto e
J:aT=int32(*_u8(a,uint32(b)+2))
if aT!=112{goto b
}
aU=int32(*_u8(a,uint32(b)+3))
if aU!=112{goto b
}
aV=int32(*_u8(a,uint32(b)+4))
if aV!=45{goto b
}
aW=int32(*_u8(a,uint32(b)+5))
if aW!=112{goto b
}
aX=int32(*_u8(a,uint32(b)+6))
switch aX-114{case 0:goto N
default:H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
case 3:goto O
}
I:aS=Fn37990(m,8510783,b+2)
a=m.M
if aS!=0{goto b
}
if r==0{H=p
I=q
J=c
e=c
f=T
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=199
goto e
O:aZ=Fn37990(m,8701727,b+7)
a=m.M
if aZ!=0{goto b
}
if t==0{H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=B
j=c
k=D
K=s
L=c
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=241
goto e
N:aY=Fn37990(m,8701420,b+7)
a=m.M
if aY!=0{goto b
}
if u==0{H=p
I=q
J=r
e=S
f=T
g=z
h=A
i=c
j=C
k=D
K=s
L=t
N=c
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=230
goto e
H:a2=Fn37990(m,8541220,b+2)
a=m.M
if a2==0{goto F
}
goto b
G:ap=int32(*_u8(a,uint32(b)+2))
if ap!=109{goto P
}
a1=int32(*_u8(a,uint32(b)+3))
aq=a1
Q:if aq!=0{goto b
}
if q==0{H=p
I=c
J=r
e=S
f=c
g=z
h=A
i=B
j=C
k=D
K=s
L=t
N=u
O=v
P=w
Q=x
R=y
l=E
n=F
o=G
goto c
}
V=262
goto e
P:aq=109-ap
goto Q
a:return 0
z:Z=0
goto A
m:if e==0{goto f
}
bd= *_i32(a,uint32(e)+12)
if bd==0{goto f
}
be= *_i32(a,uint32(e)+8)
if be==0{goto f
}
ab=l0+12
bf= *_i32(a,uint32(ab))
Fn18829(m,bf,9131015,430)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ac=0
*_i32(a,uint32(ab))=ac
bh=Fn18914(m,e,ab,ac,l0+16)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{U=ac
goto d
}
f:if g==0{goto g
}
bj= *_i32(a,uint32(g)+12)
if bj==0{goto g
}
bk= *_i32(a,uint32(g)+8)
if bk==0{goto g
}
ad=l0+20
bl= *_i32(a,uint32(ad))
Fn18829(m,bl,9131015,430)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ae=0
*_i32(a,uint32(ad))=ae
bn=Fn18914(m,g,ad,ae,l0+24)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{U=ae
goto d
}
g:if f==0{goto h
}
bp= *_i32(a,uint32(f)+12)
if bp==0{goto h
}
bq= *_i32(a,uint32(f)+8)
if bq==0{goto h
}
af=l0+28
br= *_i32(a,uint32(af))
Fn18829(m,br,9131015,430)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
ag=0
*_i32(a,uint32(af))=ag
bt=Fn18914(m,f,af,ag,l0+44)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{U=ag
goto d
}
h:if h==0{goto i
}
bv= *_i32(a,uint32(h)+12)
if bv==0{goto i
}
bw= *_i32(a,uint32(h)+8)
if bw==0{goto i
}
ah=l0+32
bx= *_i32(a,uint32(ah))
Fn18829(m,bx,9131015,430)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ai=0
*_i32(a,uint32(ah))=ai
bz=Fn18914(m,h,ah,ai,l0+48)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{U=ai
goto d
}
i:if o==0{goto o
}
bB=Fn18895(m,o,l0+72)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto o
}
U=0
goto d
B:U=0
goto d
C:ax=0
goto D
o:if j!=0{goto R
}
S:if i==0{goto j
}
bJ= *_i32(a,uint32(i)+12)
if bJ==0{goto j
}
bK= *_i32(a,uint32(i)+8)
if bK==0{goto j
}
al=l0+40
bL= *_i32(a,uint32(al))
Fn18829(m,bL,9131015,430)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
am=0
*_i32(a,uint32(al))=am
bN=Fn18914(m,i,al,am,l0+56)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{U=am
goto d
}
j:if l==0{U=1
goto d
}
an=0
bP=Fn18929(m,l,W+12)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{U=an
goto d
}
if k!=0{goto T
}
U:bT= *_i32(a,uint32(W)+12)
bU= *_i32(a,uint32(W)+8)
X=Fn18049(m,Z,bT,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if X==0{goto p
}
bW=Fn18072(m,X,9240362)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW!=0{goto V
}
bY=Fn18072(m,X,9240398)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto W
}
b0=Fn18072(m,X,9240375)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0!=0{goto X
}
b2=Fn18072(m,X,9240388)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{goto p
}
Y=3
k: *_i32(a,uint32(W+4))=Y
Fn18028(m,X)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
az=1
Y:if az==0{U=an
goto d
}
b9= *_i32(a,uint32(W)+4)
aA=b9<<4
cc= *_i64(a,uint32(aA)+uint32(_consts[50]))
*_i64(a,uint32(l0)+64)=cc
ca= *_i32(a,uint32(aA)+uint32(_consts[51]))
*_i32(a,uint32(l0)+60)=ca
goto n
R:bD= *_i32(a,uint32(j)+12)
if bD==0{goto q
}
bE= *_i32(a,uint32(j)+8)
if bE==0{goto q
}
aj=l0+36
bF= *_i32(a,uint32(aj))
Fn18829(m,bF,9131015,430)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
ak=0
*_i32(a,uint32(aj))=ak
bH=Fn18914(m,j,aj,ak,l0+52)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{U=ak
goto d
}
q: *_i32(a,uint32(l0)+72)=0
goto S
T:bR=Fn18929(m,k,W+8)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{U=an
goto d
}
goto U
p:Fn17928(m)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn17929(m,9131015,100,9020651)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
ay=0
Fn17930(m,57,145,ay,ay)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
Fn18028(m,X)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
az=0
goto Y
V:Y=0
goto k
W:Y=1
goto k
X:Y=2
goto k
goto E
}
func Fn22443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,bQ,h,aD,bR,aE,z,bS,aF,bT,bU,aG,bV,bW,aH,bX int32
var bY,A,bZ,aI,b0,b1,b2,b3,B,b4,aJ,b5,b6,b7,aK,b8 int32
var aL,C,b9,ca,cb,aM,cc,cd,ce,cf,D,cg,aN,ch,ci,cj int32
var ck,cl,aO,cm,cn,aP,E,aQ,F,co,j,aR,G,k,cp,f int32
var cq,cr,cs,H,ct,r,n,I,J,K,cu,aS,cv,L,s,aT int32
var aU,aV,N,aW,aX,O,P,aY,aZ,Q,R,a0,S,T,a1,U int32
var V,a2,a3,a4,a5,a6,a7,a8,a9,cw,W,ba,bb,X,bc,Y int32
var Z,bd,aa,ab,be,ac,ad,bf,bg,ae,cx,cy,bh,cz,o,cA int32
var cB,af,cC,bi,ag,t,cD,cE,bj,cF,ah,cG,cH,ai,cI,u int32
var aj,cJ,cK,cL,ak,cM,i,b,cN,bk,bl,cO,cP,bm,bn,bo int32
var v,p,cQ,w,cR,cS,bp,bq,cT,cU,cV,br,bs,cW,cX,cY int32
var bt,bu,cZ,c0,c1,al,am,an,x,bv,c2,c3,c4,ao,bw,c5 int32
var c6,bx,y,q,by,c7,c8,ap,c9,bz,aq,da,db,dc,l,dd int32
var de,df,dg,dh,di,dj,dk,dl,dm,ar,as,at,bA,bB,bC,au int32
var bD,av,dn,do,bE,dp,bF,bG,c,d,dq,dr,ds,dt,aw,du int32
var dv,dw,dx,bH,dy,dz,dA,dB,ax,dC,bI,dD,dE,bJ,dF,dG int32
var dH,bK,dI,bL,dJ,ay,az,aA,bM,bN,bO,aB,bP,aC,e int32
g=0
bQ=m.G0
h=bQ-16
m.G0=h
aD= *_i32(a,uint32(l0)+20)
if aD!=0{goto m
}
bH= *_i32(a,uint32(l0)+164)
if bH==0{goto n
}
bI=bH
o:dD= *_i32(a,uint32(l0)+8)
dE= *_i32(a,uint32(l0)+84)
bJ=Fn19365(m,l2,l1,bI,dD,dE)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
if 0<bJ{bL=bJ
goto e
}
Fn17928(m)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn17929(m,9129927,1136,8406535)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
bK=0
Fn17930(m,57,524292,bK,bK)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
e=g
c:m.G0=h+16
return e
e:if bL!=l4{e=g
goto c
}
dJ= *_i32(a,uint32(l0)+164)
ay=0
if l4==ay{aC=ay
goto f
}
az=l3
aA=dJ
bM=l4
p:bN=int32(*_u8(a,uint32(az)))
bO=int32(*_u8(a,uint32(aA)))
if bN==bO{goto q
}
aC=bN-bO
f:e=base.B2i32(aC==0)
goto c
m:bR= *_i32(a,uint32(l0)+84)
switch bR-1{case 0:goto r
default:case 4:goto s
case 5:goto t
}
Fn17928(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn17929(m,9129927,1124,8406535)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
Fn17930(m,57,168,9025251,0)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
e=g
goto c
t:aK=Fn18082(m,aD)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
aL=0
if aL<aK{goto u
}
C=aL
v:if C!=l4{goto w
}
aM= *_i32(a,uint32(l0)+164)
if aM==0{goto x
}
aN=aM
y:ch= *_i32(a,uint32(l0)+8)
ci=Fn19365(m,l2,l1,aN,ch,3)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci<=0{goto z
}
cn= *_i32(a,uint32(l0)+148)
*_i32(a,uint32(h)+12)=cn
aP= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(l0)+20)
aQ= *_i32(a,uint32(l0)+88)
F= *_i32(a,uint32(l0)+164)
co=m.G0
j=co-80
m.G0=j
aR=h+12
G= *_i32(a,uint32(aR))
k=Fn17984(m)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if k==0{goto d
}
f=Fn18082(m,E)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if f<=0{goto d
}
if G== -1{r=f
goto g
}
if-5<G{r=G
goto g
}
Fn17928(m)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
Fn17929(m,9122738,78,9418208)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
H=0
Fn17930(m,4,136,H,H)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
c=0
d=H
b:Fn18829(m,c,9122738,152)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
Fn17985(m,k)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
m.G0=j+80
if 0<d{e=1
goto c
}
Fn17928(m)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn17929(m,9129927,1114,8406535)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
aw=0
Fn17930(m,57,524292,aw,aw)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
e=aw
goto c
s:aI= *_i32(a,uint32(l0)+164)
if aI==0{goto A
}
aJ=aI
B:b5=Fn22445(m,l0,aJ,h+12,0,l1,l2)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if b5==0{e=g
goto c
}
b7= *_i32(a,uint32(h)+12)
bL=b7
goto e
r:aE= *_i32(a,uint32(l0)+28)
z= *_i32(a,uint32(l0)+8)
bS= *_i32(a,uint32(z)+12)
aF= *_i32(a,uint32(bS)+48)
if aF!=0{goto C
}
aG=0
bV=Fn22430(m,aE,l3,l4,aG,aG,l1,l2,z)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
aH=bV
D:if aH!=0{e=1
goto c
}
Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9129927,1071,8406535)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
A=0
Fn17930(m,57,524292,A,A)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
e=A
goto c
C:bT=m.T0[aF].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aE,l3,l4,l1,l2,z)
a=m.M
bU=m.ExcPending
if bU==0{aH=bT
goto D
}
a:return 0
A:b0= *_i32(a,uint32(l0)+8)
b1= *_i32(a,uint32(b0)+16)
b2=Fn17304(m,b1)
a=m.M
b3=base.I32_div_s(b2+7,int32(8))
B=Fn18826(m,b3,9129927,625)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
*_i32(a,uint32(l0)+164)=B
if B==0{e=g
goto c
}
aJ=B
goto B
u:C=aK
goto v
w:Fn17928(m)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
Fn17929(m,9129927,1094,8406535)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
*_i32(a,uint32(h)+4)=l4
*_i32(a,uint32(h))=C
Fn17930(m,57,166,9096574,h)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
e=g
goto c
x:cc= *_i32(a,uint32(l0)+8)
cd= *_i32(a,uint32(cc)+16)
ce=Fn17304(m,cd)
a=m.M
cf=base.I32_div_s(ce+7,int32(8))
D=Fn18826(m,cf,9129927,625)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
*_i32(a,uint32(l0)+164)=D
if D==0{e=g
goto c
}
aN=D
goto y
z:Fn17928(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn17929(m,9129927,1105,8406535)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
aO=0
Fn17930(m,57,524292,aO,aO)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
e=g
goto c
d:bG=0
c=bG
d=bG
goto b
g:n= *_i32(a,uint32(aP)+16)
I=0
J= *_i32(a,uint32(n)+4)
K=J-1
cu=int32(*_u8(a,uint32(n)+16))
if cu&4!=0{goto E
}
if J==0{goto F
}
cw= *_i32(a,uint32(n))
W= *_i32(a,uint32(cw+K<<2))
ba=0
bb=16
X=int32(uint32(W)>>(uint(bb)%32))
if X!=0{goto G
}
bc=ba
H:if X!=0{goto I
}
Y=W
J:Z=int32(uint32(Y)>>8)
if Z!=0{goto K
}
bd=0
L:if Z!=0{goto M
}
aa=Y
N:ab=int32(uint32(aa)>>4)
if ab!=0{goto O
}
be=0
P:if ab!=0{goto Q
}
ac=aa
R:ad=int32(uint32(ac)>>2)
if ad!=0{goto S
}
bf=0
T:if ad!=0{goto U
}
bg=ac
V:ae=K<<5|base.B2i32(W!=ba)|bc|bd|be|bf+base.B2i32(1<uint32(bg))
h:cx= *_i32(a,uint32(aP)+16)
cy=Fn17304(m,cx)
a=m.M
bh=base.I32_div_s(cy+7,int32(8))
cz=int32(*_u8(a,uint32(F)))
o=(ae-1)&7
if int32(uint32(cz)>>(uint(o)%32))!=0{goto W
}
bi=0
ag=base.B2i32(o==bi)
t=bh-ag
if t<f+2{goto X
}
ah=t-f-2
if r== -3{u=ah
goto i
}
if r<=ah{u=r
goto i
}
Fn17928(m)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
Fn17929(m,9122738,99,9418208)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
ai=0
Fn17930(m,4,109,ai,ai)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
c=0
d=ai
goto b
E:aS= *_i32(a,uint32(n)+8)
if 0<aS{goto Y
}
a8=I
Z:if J!=0{goto aa
}
a9=0
ab:ae=a9
goto h
Y:cv= *_i32(a,uint32(n))
L=cv
s=K
aT=I
aU=aS
aV=I
ac:if s!=0{goto ad
}
N= -1
ae:aW=0
aX=16
O= *_i32(a,uint32(L))
P=int32(uint32(O)>>(uint(aX)%32))
if P!=0{goto af
}
aY=aW
ag:aZ=0
if P!=0{goto ah
}
Q=O
ai:R=int32(uint32(Q)>>8)
if R!=0{goto aj
}
a0=aZ
ak:if R!=0{goto al
}
S=Q
am:T=int32(uint32(S)>>4)
if T!=0{goto an
}
a1=0
ao:if T!=0{goto ap
}
U=S
aq:V=int32(uint32(U)>>2)
if V!=0{goto ar
}
a2=0
as:if V!=0{goto at
}
a3=U
au:if s!=0{goto av
}
a4=aY|base.B2i32(O!=aZ)|a0|a1|a2+base.B2i32(1<uint32(a3))
aw:a5=(N^-1)&32+aT+a4
a6=1
a7=aU-a6
if a7!=0{L=L+4
s=s-a6
aT=a5
aU=a7
aV=N
goto ac
}
a8=a5
goto Z
ad:N=aV
goto ae
af:aY=aX
goto ag
ah:Q=P
goto ai
aj:a0=8
goto ak
al:S=R
goto am
an:a1=4
goto ao
ap:U=T
goto aq
ar:a2=2
goto as
at:a3=V
goto au
av:a4=aW
goto aw
aa:a9=a8
goto ab
F:ae=0
goto h
G:bc=bb
goto H
I:Y=X
goto J
K:bd=8
goto L
M:aa=Z
goto N
O:be=4
goto P
Q:ac=ab
goto R
S:bf=2
goto T
U:bg=ad
goto V
W:Fn17928(m)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn17929(m,9122738,85,9418208)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
af=0
Fn17930(m,4,133,af,af)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
c=0
d=af
goto b
X:Fn17928(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17929(m,9122738,93,9418208)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
bj=0
Fn17930(m,4,109,bj,bj)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
c=0
d=bi
goto b
i:aj=F+ag
cJ=int32(*_u8(a,uint32(aj+t-1)))
if cJ!=188{goto ax
}
i=t+(f^ -1)
b=Fn18826(m,i,9122738,108)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
if b==0{goto d
}
bk=i+aj
if aQ!=0{goto ay
}
bl=E
az:cO=Fn19397(m,b,i,bk,f,bl)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
if cO<0{goto aA
}
if i<=0{goto j
}
bm=3
bn=i&bm
bo=0
if uint32(bm)<=uint32(ah){goto aB
}
am=bo
aC:an=F+(am+ag)
x=b+am
bv=bn
aD:c2=int32(*_u8(a,uint32(x)))
c3=int32(*_u8(a,uint32(an)))
c4=c2^c3
*_u8(a,uint32(x))=uint8(c4)
ao=1
bw=bv-ao
if bw!=0{an=an+ao
x=x+ao
bv=bw
goto aD
}
j:if o!=0{goto aE
}
aF:if o!=0{goto aG
}
bx= -1
aH:y=0
aI:q=y+1
by=int32(*_u8(a,uint32(b+y)))
if by!=0{goto aJ
}
if y<i-1{y=q
goto aI
}
aJ:if by!=1{goto aK
}
bz=f-bh-bx
aq=i-q
if u&-3== -4{goto k
}
if u+bz+q== -1{goto k
}
Fn17928(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn17929(m,9122738,126,9418208)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
*_i32(a,uint32(j)+4)=aq
*_i32(a,uint32(j))=u
Fn17930(m,4,136,9105736,j)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
c=b
d=0
goto b
ax:Fn17928(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
Fn17929(m,9122738,103,9418208)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
ak=0
Fn17930(m,4,134,ak,ak)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
c=0
d=ak
goto b
ay:bl=aQ
goto az
aA:c=b
d=0
goto b
aB:v=bo
aL:p=b+v
cQ=int32(*_u8(a,uint32(p)))
w=v+aj
cR=int32(*_u8(a,uint32(w)))
cS=cQ^cR
*_u8(a,uint32(p))=uint8(cS)
bp=1
bq=p+bp
cT=int32(*_u8(a,uint32(bq)))
cU=int32(*_u8(a,uint32(w+bp)))
cV=cT^cU
*_u8(a,uint32(bq))=uint8(cV)
br=2
bs=p+br
cW=int32(*_u8(a,uint32(bs)))
cX=int32(*_u8(a,uint32(w+br)))
cY=cW^cX
*_u8(a,uint32(bs))=uint8(cY)
bt=3
bu=p+bt
cZ=int32(*_u8(a,uint32(bu)))
c0=int32(*_u8(a,uint32(w+bt)))
c1=cZ^c0
*_u8(a,uint32(bu))=uint8(c1)
al=v+4
if i&2147483644!=al{v=al
goto aL
}
if bn==0{goto j
}
am=al
goto aC
aE:c5=int32(*_u8(a,uint32(b)))
c6=c5&int32(base.Ui32(int32(255))>>(uint(8-o)%32))
*_u8(a,uint32(b))=uint8(c6)
goto aF
aG:bx=0
goto aH
aK:Fn17928(m)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
Fn17929(m,9122738,120,9418208)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
ap=0
Fn17930(m,4,135,ap,ap)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
c=b
d=ap
goto b
k:l=0
dd=Fn17991(m,k,E)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
if dd==0{c=b
d=l
goto b
}
df=Fn17992(m,k,24343652,8)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
if df==0{c=b
d=l
goto b
}
dh=Fn17992(m,k,l3,f)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{c=b
d=l
goto b
}
if q+bz!= -1{goto aM
}
aN:dl=Fn17994(m,k,j+16,0)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if dl==0{c=b
d=l
goto b
}
ar=0
if f==ar{av=ar
goto l
}
as=j+16
at=bk
bA=f
aO:bB=int32(*_u8(a,uint32(as)))
bC=int32(*_u8(a,uint32(at)))
if bB==bC{goto aP
}
av=bB-bC
l:if av==0{goto aQ
}
Fn17928(m)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
Fn17929(m,9122738,144,9418208)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
bE=0
Fn17930(m,4,104,bE,bE)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
bF=l
aR: *_i32(a,uint32(aR))=aq
c=b
d=bF
goto b
aM:dj=Fn17992(m,k,q+b,aq)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
if dj==0{c=b
d=l
goto b
}
goto aN
aP:au=1
bD=bA-au
if bD!=0{as=as+au
at=at+au
bA=bD
goto aO
}
av=ar
goto l
aQ:bF=1
goto aR
n:dy= *_i32(a,uint32(l0)+8)
dz= *_i32(a,uint32(dy)+16)
dA=Fn17304(m,dz)
a=m.M
dB=base.I32_div_s(dA+7,int32(8))
ax=Fn18826(m,dB,9129927,625)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i32(a,uint32(l0)+164)=ax
if ax==0{e=g
goto c
}
bI=ax
goto o
q:aB=1
bP=bM-aB
if bP!=0{az=az+aB
aA=aA+aB
bM=bP
goto p
}
aC=ay
goto f
}
func Fn22829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var s,bT,bU,bV,l,b,an,bW,d,n,t,C,bX,D,e,ao int32
var ap,E,aq,ar,as,F,u,bY,at,bZ,au,b0,G,av,aw,ax int32
var ay,v,az,aA,b1,b2,aB,aC,aD,H,b3,b4,f,b5,aE,b6 int32
var aF,aG,aH,aI,b7,aJ,aK,aL,b8,aM,aN,aO,b9,aP,aQ,ca int32
var aR,aS,cb,aT,aU,cc,aV,aW,cd,ce,aX,w,I,J,cf,K int32
var aY,g,aZ,a0,cg,a1,ch,a2,a3,a4,ci,cj,L,ck,cl,a5 int32
var a6,cm,cn,N,o,co,cp,a7,a8,cq,cr,cs,a9,ct,ba,cu int32
var c,h,i,O,cv,P,j,bb,bc,Q,bd,be,bf,R,x,cw int32
var bg,cx,bh,cy,S,bi,bj,bk,bl,y,bm,bn,cz,cA,bo,bp int32
var bq,T,cB,cC,br,z,bs,A,cD,cE,U,cF,V,cG,W,cH int32
var X,cI,Y,cJ,Z,cK,aa,cL,cM,cN,ab,bt,bu,ac,ad,p int32
var ae,cO,af,bv,k,bw,bx,cP,by,cQ,bz,bA,bB,cR,cS,ag int32
var cT,cU,bC,bD,cV,cW,ah,q,cX,cY,bE,bF,cZ,c0,c1,bG int32
var c2,bH,bI,c3,bJ,bK,r,B,bL,bM,c4,bN,c5,bO,c6,c7 int32
var ai,aj,ak,bP,c8,c9,bQ,bR,da,bS int32
var db,dc,dd,de,df,dg,dh,al,di,dj,am,dk,dl,dm,dn,do int64
s=0
bT=m.G0
bU=m.G4
if bT-bU<65536{goto h
}
bV=m.G0
l=bV-16
m.G0=l
b=l0+56
an= *_i32(a,uint32(l0)+104)
if an!=0{goto i
}
cu=m.G0
c=cu-16
m.G0=c
h= *_i32(a,uint32(b)+44)
i= *_i32(a,uint32(b)+40)
O=int32(*_u8(a,uint32(b)))
if O&64==0{goto j
}
k:P=O&7
*_u8(a,uint32(b))=uint8(P)
j=P^15
if P==0{T=s
goto e
}
bb=14
bc=bb-j
if uint32(bc)<=uint32(bb){goto l
}
Q=0
m:bd=Q+1
be=3
bf=bd&be
if uint32(be)<=uint32(Q){goto n
}
bk=s
bl=j
o:y=bl+b
bm=bk
bn=bf
p:cz=int32(*_u8(a,uint32(y)))
cA=0
*_u8(a,uint32(y))=uint8(cA)
bo=1
bp=(cz|bm)<<8
bq=bn-bo
if bq!=0{y=y+bo
bm=bp
bn=bq
goto p
}
T=bp
e:cB=int32(*_u8(a,uint32(b)+15))
cC=1
*_u8(a,uint32(b)+15)=uint8(cC)
if l3==T|cB{goto q
}
bH= -1
r:m.G0=c+16
bI=bH
s:if bI!=0{goto d
}
c3=int32(*_u8(a,uint32(l0+56)))
bJ=2
if int32(uint32(c3)>>(uint(bJ)%32))&14+bJ==l5{goto t
}
bK=0
u:if bK==0{goto d
}
r=0
if l5==r{goto v
}
if l5!=1{goto w
}
ak=r
bP=r
x:c8=int32(*_u8(a,uint32(l+ak)))
c9=int32(*_u8(a,uint32(l4+ak)))
bQ=bP|(c8^c9)
y:bR=bQ
z:if bR!=0{goto d
}
bS=1
A:m.G0=l+16
return bS
h:base.Wasm_trap_unreachable()
for{}
d:Fn18832(m,l2,l3)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
bS=0
goto A
i:bW=m.G0
d=bW-16
m.G0=d
n= *_i32(a,uint32(b)+44)
t= *_i32(a,uint32(b)+40)
C=int32(*_u8(a,uint32(b)))
if C&64==0{goto B
}
C:D=C&7
*_u8(a,uint32(b))=uint8(D)
e=D^15
if D==0{H=s
goto f
}
ao=14
ap=ao-e
if uint32(ap)<=uint32(ao){goto D
}
E=0
E:aq=E+1
ar=3
as=aq&ar
if uint32(ar)<=uint32(E){goto F
}
ax=s
ay=e
G:v=ay+b
az=ax
aA=as
H:b1=int32(*_u8(a,uint32(v)))
b2=0
*_u8(a,uint32(v))=uint8(b2)
aB=1
aC=(az|b1)<<8
aD=aA-aB
if aD!=0{v=v+aB
az=aC
aA=aD
goto H
}
H=aC
f:b3=int32(*_u8(a,uint32(b)+15))
b4=1
*_u8(a,uint32(b)+15)=uint8(b4)
if l3==H|b3{goto I
}
ba= -1
J:m.G0=d+16
bI=ba
goto s
B:m.T0[t].(func(*base.Module,int32,int32,int32))(m,b,l0+72,n)
a=m.M
bX=m.ExcPending
if bX==0{goto C
}
a:return 0
D:E=ap
goto E
F:F=0
K:u=e+b+F
bY=int32(*_u8(a,uint32(u+1)))
at=0
*_u16(a,uint32(u))=uint16(at)
bZ=int32(*_u8(a,uint32(u+3)))
au=u+2
b0=int32(*_u8(a,uint32(au)))
*_u16(a,uint32(au))=uint16(at)
G=F+4
if aq&-4!=G{F=G
goto K
}
av=8
aw=(bY<<16|b0<<(uint(av)%32)|bZ)<<(uint(av)%32)
if as==0{H=aw
goto f
}
ax=aw
ay=G+e
goto G
I:f=int32(uint32(l3)>>4)
if f!=0{goto L
}
if l3==0{goto g
}
w=l3
I=l2
J=l1
M:m.T0[t].(func(*base.Module,int32,int32,int32))(m,b,d,n)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
K=l0+72
aY=0
if w!=1{goto N
}
o=aY
O:co=int32(*_u8(a,uint32(o+J)))
cp=int32(*_u8(a,uint32(o+d)))
a7=co^cp
*_u8(a,uint32(o+I))=uint8(a7)
a8=o+K
cq=int32(*_u8(a,uint32(a8)))
cr=cq^a7
*_u8(a,uint32(a8))=uint8(cr)
P:m.T0[t].(func(*base.Module,int32,int32,int32))(m,K,K,n)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
g:a9=16-e
if a9!=0{goto Q
}
R:m.T0[t].(func(*base.Module,int32,int32,int32))(m,b,d,n)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_u8(a,uint32(b))=uint8(C)
db= *_i64(a,uint32(b)+16)
dc= *_i64(a,uint32(d))
*_i64(a,uint32(b)+16)=db^dc
dd= *_i64(a,uint32(b)+24)
de= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+24)=dd^de
ba=0
goto J
L:m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,l1,l2,f,n,b,l0+72)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aE=l3&15
if aE==0{goto g
}
b6=int32(*_u8(a,uint32(b)+15))
aF=b6+f&255
*_u8(a,uint32(b)+15)=uint8(aF)
aG=8
aH=int32(uint32(f)>>(uint(aG)%32))
aI=int32(uint32(aF)>>(uint(aG)%32))
if aH|aI==0{goto b
}
b7=int32(*_u8(a,uint32(b)+14))
aJ=b7+(aI+aH&255)
*_u8(a,uint32(b)+14)=uint8(aJ)
aK=int32(uint32(f)>>16)
aL=int32(uint32(aJ)>>8)
if aK|aL==0{goto b
}
b8=int32(*_u8(a,uint32(b)+13))
aM=b8+(aL+aK&255)
*_u8(a,uint32(b)+13)=uint8(aM)
aN=int32(uint32(f)>>24)
aO=int32(uint32(aM)>>8)
if aN|aO==0{goto b
}
b9=int32(*_u8(a,uint32(b)+12))
aP=b9+(aN+aO)
*_u8(a,uint32(b)+12)=uint8(aP)
aQ=int32(uint32(aP)>>8)
if aQ==0{goto b
}
ca=int32(*_u8(a,uint32(b)+11))
aR=aQ+ca
*_u8(a,uint32(b)+11)=uint8(aR)
aS=int32(uint32(aR)>>8)
if aS==0{goto b
}
cb=int32(*_u8(a,uint32(b)+10))
aT=aS+cb
*_u8(a,uint32(b)+10)=uint8(aT)
aU=int32(uint32(aT)>>8)
if aU==0{goto b
}
cc=int32(*_u8(a,uint32(b)+9))
aV=aU+cc
*_u8(a,uint32(b)+9)=uint8(aV)
aW=int32(uint32(aV)>>8)
if aW==0{goto b
}
cd=int32(*_u8(a,uint32(b)+8))
ce=cd+aW
*_u8(a,uint32(b)+8)=uint8(ce)
b:aX=l3& -16
w=aE
I=aX+l2
J=l1+aX
goto M
N:g=aY
S:aZ=g+I
a0=g+J
cg=int32(*_u8(a,uint32(a0)))
a1=g+d
ch=int32(*_u8(a,uint32(a1)))
a2=cg^ch
*_u8(a,uint32(aZ))=uint8(a2)
a3=g+b
a4=a3+16
ci=int32(*_u8(a,uint32(a4)))
cj=ci^a2
*_u8(a,uint32(a4))=uint8(cj)
L=1
ck=int32(*_u8(a,uint32(a0+L)))
cl=int32(*_u8(a,uint32(a1+L)))
a5=ck^cl
*_u8(a,uint32(aZ+L))=uint8(a5)
a6=a3+17
cm=int32(*_u8(a,uint32(a6)))
cn=cm^a5
*_u8(a,uint32(a6))=uint8(cn)
N=g+2
if w&14!=N{g=N
goto S
}
if w&1==0{goto P
}
o=N
goto O
Q:base.MemoryFill(m,b+e,int32(0),a9)
goto R
j:m.T0[i].(func(*base.Module,int32,int32,int32))(m,b,l0+72,h)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
goto k
l:Q=bc
goto m
n:R=0
T:x=R+(j+b)
cw=int32(*_u8(a,uint32(x+1)))
bg=0
*_u16(a,uint32(x))=uint16(bg)
cx=int32(*_u8(a,uint32(x+3)))
bh=x+2
cy=int32(*_u8(a,uint32(bh)))
*_u16(a,uint32(bh))=uint16(bg)
S=R+4
if bd&-4!=S{R=S
goto T
}
bi=8
bj=(cw<<16|cy<<(uint(bi)%32)|cx)<<(uint(bi)%32)
if bf==0{T=bj
goto e
}
bk=bj
bl=S+j
goto o
q:if 16<=uint32(l3){goto U
}
ad=l2
p=l3
ae=l1
V:if p!=0{goto W
}
X:bG=16-j
if bG!=0{goto Y
}
Z:m.T0[i].(func(*base.Module,int32,int32,int32))(m,b,c,h)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_u8(a,uint32(b))=uint8(O)
dl= *_i64(a,uint32(b)+16)
dm= *_i64(a,uint32(c))
*_i64(a,uint32(b)+16)=dl^dm
dn= *_i64(a,uint32(b)+24)
do= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+24)=dn^do
bH=0
goto r
U:br=l0+72
z=l2
bs=l3
A=l1
aa:m.T0[i].(func(*base.Module,int32,int32,int32))(m,b,c,h)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=int32(*_u8(a,uint32(b)+15))
U=cE+1
*_u8(a,uint32(b)+15)=uint8(U)
if U&255==U{goto c
}
cF=int32(*_u8(a,uint32(b)+14))
V=cF+1
*_u8(a,uint32(b)+14)=uint8(V)
if V&255==V{goto c
}
cG=int32(*_u8(a,uint32(b)+13))
W=cG+1
*_u8(a,uint32(b)+13)=uint8(W)
if W&255==W{goto c
}
cH=int32(*_u8(a,uint32(b)+12))
X=cH+1
*_u8(a,uint32(b)+12)=uint8(X)
if X&255==X{goto c
}
cI=int32(*_u8(a,uint32(b)+11))
Y=cI+1
*_u8(a,uint32(b)+11)=uint8(Y)
if Y&255==Y{goto c
}
cJ=int32(*_u8(a,uint32(b)+10))
Z=cJ+1
*_u8(a,uint32(b)+10)=uint8(Z)
if Z&255==Z{goto c
}
cK=int32(*_u8(a,uint32(b)+9))
aa=cK+1
*_u8(a,uint32(b)+9)=uint8(aa)
if aa&255==aa{goto c
}
cL=int32(*_u8(a,uint32(b)+8))
cM=cL+1
*_u8(a,uint32(b)+8)=uint8(cM)
c:df= *_i64(a,uint32(A+8))
dg= *_i64(a,uint32(c))
dh= *_i64(a,uint32(A))
al=dg^dh
di= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=al^di
dj= *_i64(a,uint32(c)+8)
am=df^dj
dk= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=am^dk
*_i64(a,uint32(z))=al
*_i64(a,uint32(z)+8)=am
*_i64(a,uint32(c))=al
*_i64(a,uint32(c)+8)=am
m.T0[i].(func(*base.Module,int32,int32,int32))(m,br,br,h)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
ab=16
bt=z+ab
bu=A+ab
ac=bs-ab
if 15<uint32(ac){z=bt
bs=ac
A=bu
goto aa
}
ad=bt
p=ac
ae=bu
goto V
W:m.T0[i].(func(*base.Module,int32,int32,int32))(m,b,c,h)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
af=l0+72
bv=0
if p!=1{goto ab
}
q=bv
ac:cX=int32(*_u8(a,uint32(q+ae)))
cY=int32(*_u8(a,uint32(q+c)))
bE=cX^cY
*_u8(a,uint32(q+ad))=uint8(bE)
bF=q+af
cZ=int32(*_u8(a,uint32(bF)))
c0=cZ^bE
*_u8(a,uint32(bF))=uint8(c0)
ad:m.T0[i].(func(*base.Module,int32,int32,int32))(m,af,af,h)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto X
ab:k=bv
ae:bw=k+ad
bx=k+ae
cP=int32(*_u8(a,uint32(bx)))
by=k+c
cQ=int32(*_u8(a,uint32(by)))
bz=cP^cQ
*_u8(a,uint32(bw))=uint8(bz)
bA=k+b
bB=bA+16
cR=int32(*_u8(a,uint32(bB)))
cS=cR^bz
*_u8(a,uint32(bB))=uint8(cS)
ag=1
cT=int32(*_u8(a,uint32(bx+ag)))
cU=int32(*_u8(a,uint32(by+ag)))
bC=cT^cU
*_u8(a,uint32(bw+ag))=uint8(bC)
bD=bA+17
cV=int32(*_u8(a,uint32(bD)))
cW=cV^bC
*_u8(a,uint32(bD))=uint8(cW)
ah=k+2
if p&14!=ah{k=ah
goto ae
}
if p&1==0{goto ad
}
q=ah
goto ac
Y:base.MemoryFill(m,b+j,int32(0),bG)
goto Z
t:if l5!=0{goto af
}
ag:bK=l5
goto u
af:base.MemoryCopy(m,l,l0+72,l5)
goto ag
v:bR=0
goto z
w:B=r
bL=r
ah:bM=l+B
c4=int32(*_u8(a,uint32(bM)))
bN=l4+B
c5=int32(*_u8(a,uint32(bN)))
bO=1
c6=int32(*_u8(a,uint32(bM+bO)))
c7=int32(*_u8(a,uint32(bN+bO)))
ai=bL|(c4^c5)|(c6^c7)
aj=B+2
if l5&-2!=aj{B=aj
bL=ai
goto ah
}
if l5&1==0{bQ=ai
goto y
}
ak=aj
bP=ai
goto x
}
func Fn23104(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var F,f,j,W,bm,bn,bo,s,bp,G,bq,br,bs,X,bt,ax int32
var bu,bv,Y,bw,Z,ay,g,bx,by,H,az,bz,bA,aA,k,aa int32
var bB,b,c,l,aB,aC,ab,bC,ac,bD,aD,aE,aF,aG,ad,d int32
var bE,I,J,v,bF,aH,aI,aJ,aK,w,x,y,aL,aM,aN,bG int32
var aO,aP,bH,aQ,bI,t,n,h,aR,u,K,bJ,bK,bL,bM,bN int32
var ae,aS,aT,af,aU,L,ag,bO,ah,ai,aj,aV,aW,aX,ak,aY int32
var al,aZ,am,bP,bQ,bR,bS,q,r,a0,bT,a1,bU,bV,an,bW int32
var a2,ao,z,A,B,bX,bY,ap,N,O,bZ,b0,a3,b1,b2,P int32
var Q,R,S,o,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce int32
var cf,cg,aq,ar,as,C int32
var T,a4,a5,a6,a7,at,au,a8,a9,ba,bb,bc,bd,be,bf,U int64
var bg,ch,ci,V,av,i,e,aw,bh,p,D,bi,bj,E,bk,bl int64
_,_=cb,cd
F=m.G0
f=F+ -64
m.G0=f
j=Fn37997(m,l1)
a=m.M
T=base.I64_extend_i32_u(j)
W= *_i32(a,uint32(l2))
if W&64==0{goto x
}
if uint32(j)<5{goto f
}
y:bn= *_i32(a,uint32(l1))
bo=int32(*_u8(a,uint32(l1+4)))
if bn^1701603686|(bo^58)!=0{goto f
}
a4=T&3
a5=T+8
if uint32(j-1)<3{goto z
}
s=l1
a6=a5
a7=0
A:bp=int32(*_u8(a,uint32(s+3)))
G=38
bq=int32(*_u8(a,uint32(s+2)))
br=int32(*_u8(a,uint32(s+1)))
bs=int32(*_u8(a,uint32(s)))
at=base.I64_extend_i32_u(base.B2i32(bp==G))+(base.I64_extend_i32_u(base.B2i32(bq==G))+(base.I64_extend_i32_u(base.B2i32(br==G))+(a6+base.I64_extend_i32_u(base.B2i32(bs==G)))))
au=a7+4
if T&4294967292!=au{s=s+4
a6=at
a7=au
goto A
}
if a4==0{be=at
goto B
}
a8=at
a9=au
C:X=l1+base.I32_wrap_i64(a9)
ba=a8
bb=a4
D:bt=int32(*_u8(a,uint32(X)))
bc=ba+base.I64_extend_i32_u(base.B2i32(bt==38))
bd=bb-1
if bd!=0{X=X+1
ba=bc
bb=bd
goto D
}
be=bc
B:ax=7
bu=Fn22857(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{C=ax
goto c
}
Y=Fn22859(m,be)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if Y==0{C=ax
goto c
}
Z=W|64
ay=0
*_i32(a,uint32(Y))=ay
g=Y+4
bf=5
bx=int32(*_u8(a,uint32(l1)+5))
if bx!=47{V=bf
goto g
}
by=int32(*_u8(a,uint32(l1)+6))
if by!=47{V=bf
goto g
}
H=0
U=7
E:az=int32(*_u8(a,uint32(H+(l1+7))))
if az==0{goto o
}
if az==47{goto o
}
H=H+1
U=U+1
goto E
c:m.G0=f- -64
return C
i: *_i32(a,uint32(l4))=ar
*_i32(a,uint32(l2))=as
C=aq
goto c
h: *_i32(a,uint32(l5))=S
o=Q-4
F:b3=int32(*_u8(a,uint32(o+3)))
if b3!=0{goto j
}
b4=int32(*_u8(a,uint32(o+2)))
if b4!=0{goto j
}
b5=int32(*_u8(a,uint32(o+1)))
if b5!=0{goto j
}
b6=int32(*_u8(a,uint32(o)))
if b6==0{goto G
}
j:o=o-1
goto F
k:bX=Fn22857(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if bX==0{goto H
}
I: *_i32(a,uint32(l3))=0
J: *_i32(a,uint32(f)+16)=z
b1=Fn22877(m,8622756,F+-48)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
P=1
Q=A
R=B
S=b1
goto h
f:a1=7
bU=Fn22857(m)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU!=0{C=a1
goto c
}
an=Fn22859(m,T+8)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if an==0{C=a1
goto c
}
a2=0
*_i32(a,uint32(an))=a2
ao=an+4
if j==a2{goto p
}
if j==0{goto p
}
base.MemoryCopy(m,ao,l1,j)
p: *_i32(a,uint32(j+ao))=0
z=l0
A=ao
B=W& -65
goto k
x:bm=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if bm==0{goto f
}
if 4<uint32(j){goto y
}
goto f
z:a8=a5
a9=0
goto C
a:return 0
g:av=V
aA=ay
i=0
K:k=base.I32_wrap_i64(i)
aa=g+k
bB=int32(*_u8(a,uint32(l1+base.I32_wrap_i64(av))))
b=bB
e=av
c=aA
b:l=b&255
if l==0{goto q
}
if l==35{goto q
}
aB=base.I32_wrap_i64(e)
aC=l1+aB
aw=e+1
if l!=37{goto l
}
ab=int32(*_u8(a,uint32(l1+base.I32_wrap_i64(aw))))
bC=int32(*_u8(a,uint32(ab)+uint32(_consts[53])))
if bC&8==0{goto l
}
ac=int32(*_u8(a,uint32(aC+2)))
bD=int32(*_u8(a,uint32(ac)+uint32(_consts[53])))
if bD&8==0{goto l
}
bh=e+3
aD=1
aE=7
aF=9
aG=(int32(uint32(base.I32_extend8_s(ac<<(uint(aD)%32)))>>(uint(aE)%32))&aF+ac)&15|(int32(uint32(base.I32_extend8_s(ab<<(uint(aD)%32)))>>(uint(aE)%32))&aF+ab)<<4
if aG&255!=0{aL=k
aM=aG
aN=c
bk=i
bl=bh
goto r
}
ad=l1+3+aB
p=bh
L:d=int32(*_u8(a,uint32(ad)))
if d==0{b=d
e=p
goto b
}
if d==35{b=d
e=p
goto b
}
if base.B2i32(c==0)&base.B2i32(d==63)!=0{b=d
e=p
goto b
}
if c==1{goto M
}
if c!=2{goto s
}
if d==38{b=d
e=p
goto b
}
s:ad=ad+1
p=p+1
goto L
N:bg=U-7
if 9<uint64(bg){goto m
}
switch base.I32_wrap_i64(bg)-1{case 0,1,2,3,4,5,6,7:goto m
case 8:goto O
default:V=U
goto g
}
o:goto N
m: *_i32(a,uint32(f))=H
*_i32(a,uint32(f)+4)=l1+7
bz=Fn22877(m,8604835,f)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
P=1
Q=g
R=Z
S=bz
goto h
O:ch= *_i64(a,uint32(l1)+7)
ci=int64(*_u8(a,uint32(l1+15)))
if ch^8317981851476258668|(ci^116)!=0{goto m
}
V=16
goto g
P:if c==1{goto Q
}
aO=k
R:aP=0
*_i32(a,uint32(aO+g))=aP
bH=Fn37997(m,g)
a=m.M
aQ=bH+g+1
bI=int32(*_u8(a,uint32(aQ)))
if bI==aP{z=l0
A=g
B=Z
goto k
}
t=l0
n=aQ
h=Z
S:aR=Fn37997(m,n)
a=m.M
u=n+aR+1
K=Fn37997(m,u)
a=m.M
switch aR-3{case 0:goto T
case 1:goto U
case 2:goto V
default:q=t
r=h
}
d:a0=u+K+1
bT=int32(*_u8(a,uint32(a0)))
if bT!=0{t=q
n=a0
h=r
goto S
}
z=q
A=g
B=r
goto k
q:goto P
r: *_u8(a,uint32(aL+g))=uint8(aM)
av=bl
aA=aN
i=bk+1
goto K
e:aL=w
aM=x
aN=y
bk=E
bl=aw
goto r
t:w=aJ
x=aK
y=1
E=bj
goto e
W:aI=0
*_u8(a,uint32(aa))=uint8(aI)
bi=i+1
aJ=base.I32_wrap_i64(bi)
aK=aI
bj=bi
goto t
X:aH=0
if base.B2i32(c==aH)&base.B2i32(l==63)==aH{goto Y
}
Z:w=k
x=0
y=1
E=i
goto e
aa:if l==38{goto W
}
w=k
x=0
y=2
E=i
goto e
l:if c!=1{goto X
}
if base.B2i32(l!=61)&base.B2i32(l!=38)!=0{aJ=k
aK=b
bj=i
goto t
}
bE=int32(*_u8(a,uint32(aa-1)))
if bE==0{goto ab
}
goto aa
M:if d==38{b=d
e=p
goto b
}
if d==61{b=d
e=p
goto b
}
goto s
ab:I=aC
D=aw
ac:J=1
v=int32(*_u8(a,uint32(I+J)))
if v==0{goto ad
}
if v==35{goto ae
}
bF=int32(*_u8(a,uint32(I)))
if bF==38{goto af
}
I=I+1
D=D+1
goto ac
ad:b=v
e=D
c=J
goto b
ae:b=v
e=D
c=J
goto b
af:b=v
e=D
c=J
goto b
Y:if c!=2{w=k
x=b
y=c
E=i
goto e
}
if l!=38{w=k
x=b
y=c
E=i
goto e
}
goto Z
Q:bG=0
*_u8(a,uint32(aa))=uint8(bG)
aO=base.I32_wrap_i64(i)+1
goto R
ag:if aS<am&-129{goto ah
}
q=t
r=am|h&aT
goto d
n: *_i32(a,uint32(f)+36)=u
*_i32(a,uint32(f)+32)=ae
bP=Fn22877(m,8628088,F+-32)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
P=1
Q=g
R=h
S=bP
goto h
u:aU= *_i32(a,uint32(af))
if aU==0{goto n
}
L=af+4
ag=aU
ai:bO=Fn37997(m,ag)
a=m.M
if bO==K{goto aj
}
ak:aZ= *_i32(a,uint32(L+4))
if aZ!=0{L=L+8
ag=aZ
goto ai
}
goto n
U:bN= *_i32(a,uint32(n))
if bN!=1701080941{q=t
r=h
goto d
}
ae=8546873
aS=h&135
aT= -136
af=24583024
goto u
V:bL= *_i32(a,uint32(n))
bM=int32(*_u8(a,uint32(n+4)))
if bL^1751343459|(bM^101)!=0{q=t
r=h
goto d
}
ae=8958742
aS=393216
aT= -393217
af=24582992
goto u
T:bJ=int32(*_u16(a,uint32(n)))
bK=int32(*_u8(a,uint32(n+2)))
if bJ^26230|(bK^115)!=0{q=t
r=h
goto d
}
q=u
r=h
goto d
al:am= *_i32(a,uint32(L))
if am!=0{goto ag
}
goto n
aj:ah=0
if K==ah{al=ah
goto v
}
ai=u
aj=ag
aV=K
am:aW=int32(*_u8(a,uint32(ai)))
aX=int32(*_u8(a,uint32(aj)))
if aW==aX{goto an
}
al=aW-aX
v:if al==0{goto al
}
goto ak
an:ak=1
aY=aV-ak
if aY!=0{ai=ai+ak
aj=aj+ak
aV=aY
goto am
}
al=ah
goto v
ah: *_i32(a,uint32(f)+52)=u
*_i32(a,uint32(f)+48)=ae
bR=Fn22877(m,8628581,F+-16)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
P=3
Q=g
R=h
S=bR
goto h
w: *_i32(a,uint32(l3))=N
if N!=0{aq=ap
ar=A
as=B
goto i
}
goto J
H:ap=0
N= *(*int32)(unsafe.Add(a,_consts[54]))
if z==ap{goto w
}
if N==0{goto w
}
O=N
ao:bZ= *_i32(a,uint32(O)+16)
b0=Fn37990(m,z,bZ)
a=m.M
if b0==0{goto ap
}
a3= *_i32(a,uint32(O)+12)
if a3!=0{O=a3
goto ao
}
goto I
ap: *_i32(a,uint32(l3))=O
aq=ap
ar=A
as=B
goto i
G:b7= *(*int32)(unsafe.Add(a,_consts[55]))
if b7!=0{goto aq
}
ar:cf= *(*int32)(unsafe.Add(a,_consts[56]))
m.T0[cf].(func(*base.Module,int32))(m,o)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
aq=P
ar=0
as=R
goto i
aq:b8= *(*int32)(unsafe.Add(a,_consts[57]))
b9=m.T0[b8].(func(*base.Module,int32)int32)(m,o)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
cb=28166848
cc= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=cc-b9
cd=28166884
ce= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=ce-1
goto ar
}
func Fn24103(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bx,et,eu,ev,c,ew,ex,i,N,by,aH,ey,e,bz,aI,bA int32
var bB,bC,k,aJ,bD,bE,bF,aK,bG,O,bH,af,bI,aL,bJ,bK int32
var aM,ag,bL,bM,bN,bO,bP,ez,bQ,eA,ah,f,bR,aN,ai,bS int32
var bT,bU,l,aO,bV,bW,bX,aP,bY,P,bZ,aj,b0,aQ,b1,b2 int32
var aR,ak,b3,b4,b5,b6,b7,b8,eB,b9,n,eC,o,p,aS,ca int32
var cb,cc,aT,cd,Q,ce,al,cf,aU,cg,ch,aV,am,ci,cj,ck int32
var cl,cm,cn,eD,co,q,H,I,J,eE,r,cp,R,eF,D,K int32
var aW,cq,cr,S,s,aX,cs,ct,cu,aY,cv,T,cw,an,cx,aZ int32
var cy,cz,a0,ao,cA,cB,cC,cD,cE,cF,eG,cG,t,a1,ap,eH int32
var eI,g,cH,a2,cI,cJ,cK,u,a3,cL,cM,cN,a4,cO,U,cP int32
var aq,cQ,a5,cR,cS,a6,ar,cT,cU,cV,cW,cX,cY,eJ,cZ,v int32
var eK,as,eL,eM,h,c0,a7,c1,c2,c3,w,a8,c4,c5,c6,a9 int32
var c7,V,c8,at,c9,ba,da,db,bb,au,dc,dd,de,df,dg,dh int32
var eN,di,x,eO,L,av,W,aw,ax,eP,eQ,eR,dj,eS,eT,dk int32
var dl,ay,dm,dn,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3,e4,e5 int32
var e6,az,e7,y,e8,e9,fa,do,dp,dq,bc,dr,fb,ds,bd,fc int32
var fd,fe,aA,dt,be,du,dv,dw,ff,fg,bf,bg,bh,dx,dy,fh int32
var X,fi,bi,fj,b,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,E int32
var Y,G,fu,fv,dz,dA,fw,fx,fy,Z,F,dB,bj,dC,fz,fA int32
var dD,fB,dE,fC,fD,dF,aa,dG,dH,bk,dI,dJ,j,fE,dK,dL int32
var bl,fF,dM,fG,fH,fI,bm,fJ,fK,dN,dO,fL,z,bn,dP,dQ int32
var dR,bo,dS,ab,dT,aB,dU,bp,dV,dW,bq,aC,dX,dY,dZ,d0 int32
var d1,d2,fM,d3,A,d4,d5,fN,d,d6,d7,br,d8,d9,ea,B int32
var bs,eb,ec,ed,bt,ee,ac,ef,aD,eg,bu,eh,ei,bv,aE,ej int32
var ek,el,em,en,eo,fO,ep,C,fP,aF,bw,eq,fQ int32
var fR,fS,fT,ad,er,ae,es,aG int64
_,_,_,_,_=eZ,e1,fo,fq,fA
bx=0
et=m.G0
eu=m.G4
if et-eu<65536{goto z
}
ev=m.G0
c=ev-32
m.G0=c
ew= *_i32(a,uint32(l1)+96)
ex= *_i32(a,uint32(l1)+24)
i=ew+ex
N= *_i32(a,uint32(l1)+12)
by= *_i32(a,uint32(N)+8)
if i<by{goto A
}
eE= *_i32(a,uint32(l1))
if eE==0{goto B
}
r=l1+88
cp=0
R=bx
C:if cp!=0{goto D
}
Fn24085(m,l0,l1)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
D= *_i32(a,uint32(l1)+12)
if D==0{goto b
}
K= *_i32(a,uint32(D)+8)
aW= *_i32(a,uint32(D))
cq=int32(*_u16(a,uint32(aW)))
cr=8
S=(cq<<(uint(cr)%32)|int32(uint32(cq)>>(uint(cr)%32)))&65535
if S==0{goto s
}
if K<=S{goto s
}
s=S+aW
aX=int32(*_i8(a,uint32(s)))
if 0<=aX{goto E
}
cs=255
ct=aX&cs
cu=int32(*_i8(a,uint32(s)+1))
aY=cu&cs
if 0<=cu{goto F
}
cv=int32(*_i8(a,uint32(s)+2))
T=(cv&127|ct<<14)&2080895
if 0<=cv{goto G
}
cw=int32(*_i8(a,uint32(s)+3))
an=(aY<<14|cw&127)&2080895
if 0<=cw{goto H
}
cx=int32(*_u8(a,uint32(s)+4))
aZ=cx|T<<14
cy=base.I32_extend8_s(cx)
if 0<=cy{goto I
}
cz=int32(*_i8(a,uint32(s)+5))
a0=cz&255|an<<14
ao=an|T<<7
if 0<=cz{goto J
}
cA=int32(*_i8(a,uint32(s)+6))
cB=cA&255|aZ<<14
if 0<=cA{goto K
}
cD=int32(*_i8(a,uint32(s)+7))
cE=cD&255|a0<<14
cF=cB&2080895
if 0<=cD{goto L
}
eG=int32(*_u8(a,uint32(s)+8))
cG=15
*_i64(a,uint32(r))=base.I64_extend_i32_u(cE<<8&532709120|(eG|cF<<(uint(cG)%32)))|base.I64_extend_i32_u(int32(uint32(cy)>>3)&cG|ao<<4)<<32
t=9
c:a1=t+S
*_i64(a,uint32(l1)+24)=base.I64_extend_i32_u(a1)
ap= *_i32(a,uint32(D)+8)
eH= *_i32(a,uint32(D)+4)
if eH<=ap{W=a1
aw=ap
ax=R
goto n
}
eI= *_i32(a,uint32(D))
g=eI+ap
cH=int32(*_i8(a,uint32(g)))
a2=cH&255
if 0<=cH{goto M
}
cI=int32(*_i8(a,uint32(g)+1))
cJ=cI&255
if 0<=cI{goto N
}
cK=int32(*_i8(a,uint32(g)+2))
if 0<=cK{goto O
}
u=c+24
a3=int32(*_i8(a,uint32(g)))
if 0<=a3{goto P
}
cL=255
cM=a3&cL
cN=int32(*_i8(a,uint32(g)+1))
a4=cN&cL
if 0<=cN{goto Q
}
cO=int32(*_i8(a,uint32(g)+2))
U=(cO&127|cM<<14)&2080895
if 0<=cO{goto R
}
cP=int32(*_i8(a,uint32(g)+3))
aq=(a4<<14|cP&127)&2080895
if 0<=cP{goto S
}
cQ=int32(*_u8(a,uint32(g)+4))
a5=cQ|U<<14
cR=base.I32_extend8_s(cQ)
if 0<=cR{goto T
}
cS=int32(*_i8(a,uint32(g)+5))
a6=cS&255|aq<<14
ar=aq|U<<7
if 0<=cS{goto U
}
cT=int32(*_i8(a,uint32(g)+6))
cU=cT&255|a5<<14
if 0<=cT{goto V
}
cW=int32(*_i8(a,uint32(g)+7))
cX=cW&255|a6<<14
cY=cU&2080895
if 0<=cW{goto W
}
eJ=int32(*_u8(a,uint32(g)+8))
cZ=15
*_i64(a,uint32(u))=base.I64_extend_i32_u(cX<<8&532709120|(eJ|cY<<(uint(cZ)%32)))|base.I64_extend_i32_u(int32(uint32(cR)>>3)&cZ|ar<<4)<<32
v=9
d:eK= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l1)+52)=eK&2147483647
as=v
o: *_i32(a,uint32(l1)+48)=ap+as
eL= *_i32(a,uint32(D)+8)
W=a1
aw=eL
ax=R
n:if W<=aw{cp=W
R=ax
goto C
}
*_i32(a,uint32(l0)+44)=267
eP= *_i32(a,uint32(l1)+8)
eQ= *_i32(a,uint32(l1))
eR= *_i32(a,uint32(eQ))
dj= *_i32(a,uint32(l0))
eS= *_i32(a,uint32(dj)+12)
*_i32(a,uint32(c)+8)=eS
*_i32(a,uint32(c)+4)=eR
*_i32(a,uint32(c))=eP
Fn24032(m,dj,9593278,c)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
b:m.G0=c+32
return
z:base.Wasm_trap_unreachable()
for{}
t:es=1
*_i64(a,uint32(l1)+24)=ae+es
fN= *_i32(a,uint32(d5))
d=fN+base.I32_wrap_i64(ae)
d6=int32(*_i8(a,uint32(d)))
if d6<0{goto X
}
bw=d6
Y:eq=1
*_i32(a,uint32(l1)+96)=int32(uint32(bw)>>(uint(eq)%32))
fQ=bw&eq
*_u8(a,uint32(l1)+100)=uint8(fQ)
goto b
B:fi=int32(*_u8(a,uint32(l1)+4))
if fi&1==0{goto Z
}
aa:fk= *(*int32)(unsafe.Add(a,_consts[55]))
if fk!=0{goto ab
}
ac:fs= *(*int32)(unsafe.Add(a,_consts[56]))
m.T0[fs].(func(*base.Module,int32))(m,N)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
*_i32(a,uint32(l1)+12)=0
goto b
u:if dn==0{goto ad
}
eU=int32(*_u8(a,uint32(l1)+4))
if eU&1!=0{goto ae
}
Fn24104(m,l0,l1,dm)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6=m.G0
az=e6-16
m.G0=az
e7= *_i32(a,uint32(l0)+44)
if e7==0{goto af
}
ag:m.G0=az+16
if l2==0{goto b
}
*_i32(a,uint32(l2))=1
goto b
A:aH= *_i32(a,uint32(N))
ey= *_i32(a,uint32(l1)+52)
if ey<=i{goto ah
}
o=i+aH
p=c+24
aS=int32(*_i8(a,uint32(o)))
if 0<=aS{goto ai
}
ca=255
cb=aS&ca
cc=int32(*_i8(a,uint32(o)+1))
aT=cc&ca
if 0<=cc{goto aj
}
cd=int32(*_i8(a,uint32(o)+2))
Q=(cd&127|cb<<14)&2080895
if 0<=cd{goto ak
}
ce=int32(*_i8(a,uint32(o)+3))
al=(aT<<14|ce&127)&2080895
if 0<=ce{goto al
}
cf=int32(*_u8(a,uint32(o)+4))
aU=cf|Q<<14
cg=base.I32_extend8_s(cf)
if 0<=cg{goto am
}
ch=int32(*_i8(a,uint32(o)+5))
aV=ch&255|al<<14
am=al|Q<<7
if 0<=ch{goto an
}
ci=int32(*_i8(a,uint32(o)+6))
cj=ci&255|aU<<14
if 0<=ci{goto ao
}
cl=int32(*_i8(a,uint32(o)+7))
cm=cl&255|aV<<14
cn=cj&2080895
if 0<=cl{goto ap
}
eD=int32(*_u8(a,uint32(o)+8))
co=15
*_i64(a,uint32(p))=base.I64_extend_i32_u(cm<<8&532709120|(eD|cn<<(uint(co)%32)))|base.I64_extend_i32_u(int32(uint32(cg)>>3)&co|am<<4)<<32
q=9
e:fR= *_i64(a,uint32(l1)+88)
fS= *_i64(a,uint32(c)+24)
*_i64(a,uint32(l1)+88)=fR+fS
H=i+q
I=0
J=bx
k: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(H)
ay=N
dm=I
dn=J
goto u
ah:e=by+aH
bz=int32(*_i8(a,uint32(e)))
aI=bz&255
if 0<=bz{ah=aI
goto p
}
bA=int32(*_i8(a,uint32(e)+1))
bB=bA&255
if 0<=bA{goto aq
}
bC=int32(*_i8(a,uint32(e)+2))
if 0<=bC{goto ar
}
k=c+24
aJ=int32(*_i8(a,uint32(e)))
if 0<=aJ{goto as
}
bD=255
bE=aJ&bD
bF=int32(*_i8(a,uint32(e)+1))
aK=bF&bD
if 0<=bF{goto at
}
bG=int32(*_i8(a,uint32(e)+2))
O=(bG&127|bE<<14)&2080895
if 0<=bG{goto au
}
bH=int32(*_i8(a,uint32(e)+3))
af=(aK<<14|bH&127)&2080895
if 0<=bH{goto av
}
bI=int32(*_u8(a,uint32(e)+4))
aL=bI|O<<14
bJ=base.I32_extend8_s(bI)
if 0<=bJ{goto aw
}
bK=int32(*_i8(a,uint32(e)+5))
aM=bK&255|af<<14
ag=af|O<<7
if 0<=bK{goto ax
}
bL=int32(*_i8(a,uint32(e)+6))
bM=bL&255|aL<<14
if 0<=bL{goto ay
}
bN=int32(*_i8(a,uint32(e)+7))
bO=bN&255|aM<<14
bP=bM&2080895
if 0<=bN{goto az
}
ez=int32(*_u8(a,uint32(e)+8))
bQ=15
*_i64(a,uint32(k))=base.I64_extend_i32_u(bO<<8&532709120|(ez|bP<<(uint(bQ)%32)))|base.I64_extend_i32_u(int32(uint32(bJ)>>3)&bQ|ag<<4)<<32
f:eA= *_i32(a,uint32(c)+24)
ah=eA&2147483647
p:if i==ah{goto aA
}
f=i+aH
bR=int32(*_i8(a,uint32(f)))
aN=bR&255
ai=1
if 0<=bR{goto aB
}
bS=int32(*_i8(a,uint32(f)+1))
bT=bS&255
if 0<=bS{goto aC
}
bU=int32(*_i8(a,uint32(f)+2))
if 0<=bU{goto aD
}
l=c+24
aO=int32(*_i8(a,uint32(f)))
if 0<=aO{goto aE
}
bV=255
bW=aO&bV
bX=int32(*_i8(a,uint32(f)+1))
aP=bX&bV
if 0<=bX{goto aF
}
bY=int32(*_i8(a,uint32(f)+2))
P=(bY&127|bW<<14)&2080895
if 0<=bY{goto aG
}
bZ=int32(*_i8(a,uint32(f)+3))
aj=(aP<<14|bZ&127)&2080895
if 0<=bZ{goto aH
}
b0=int32(*_u8(a,uint32(f)+4))
aQ=b0|P<<14
b1=base.I32_extend8_s(b0)
if 0<=b1{goto aI
}
b2=int32(*_i8(a,uint32(f)+5))
aR=b2&255|aj<<14
ak=aj|P<<7
if 0<=b2{goto aJ
}
b3=int32(*_i8(a,uint32(f)+6))
b4=b3&255|aQ<<14
if 0<=b3{goto aK
}
b6=int32(*_i8(a,uint32(f)+7))
b7=b6&255|aR<<14
b8=b4&2080895
if 0<=b6{goto aL
}
eB=int32(*_u8(a,uint32(f)+8))
b9=15
*_i64(a,uint32(l))=base.I64_extend_i32_u(b7<<8&532709120|(eB|b8<<(uint(b9)%32)))|base.I64_extend_i32_u(int32(uint32(b1)>>3)&b9|ak<<4)<<32
n=9
g:eC= *_i32(a,uint32(c)+24)
H=i+n
I=eC&2147483647
J=ai
goto k
aq:ah=aI<<7&16256|bB
goto p
ar:ah=bB<<7&16256|aI<<14&2080768|bC
goto p
as: *_i64(a,uint32(k))=base.I64_extend_i32_u(aJ)&255
goto f
at: *_i64(a,uint32(k))=base.I64_extend_i32_u(bE<<7&16256|aK)
goto f
au: *_i64(a,uint32(k))=base.I64_extend_i32_u(O|aK<<7&16256)
goto f
av: *_i64(a,uint32(k))=base.I64_extend_i32_u(af|O<<7)
goto f
aw: *_i64(a,uint32(k))=base.I64_extend_i32_u(aL|af<<7)|base.I64_extend_i32_u(int32(uint32(O)>>18))<<32
goto f
ax: *_i64(a,uint32(k))=base.I64_extend_i32_u(aM|aL<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ag)>>18))<<32
goto f
ay: *_i64(a,uint32(k))=base.I64_extend_i32_u(bM&-266354561|aM<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ag)>>11))<<32
goto f
az: *_i64(a,uint32(k))=base.I64_extend_i32_u(bO&-266354561|bP<<7)|base.I64_extend_i32_u(int32(uint32(ag)>>4))<<32
goto f
aA:H=i
I=0
J=1
goto k
aB:H=i+1
I=aN
J=ai
goto k
aC:H=i+2
I=aN<<7&16256|bT
J=ai
goto k
aD:H=i+3
I=bT<<7&16256|aN<<14&2080768|bU
J=ai
goto k
aE: *_i64(a,uint32(l))=base.I64_extend_i32_u(aO)&255
n=1
goto g
aF: *_i64(a,uint32(l))=base.I64_extend_i32_u(bW<<7&16256|aP)
n=2
goto g
aG: *_i64(a,uint32(l))=base.I64_extend_i32_u(P|aP<<7&16256)
n=3
goto g
aH: *_i64(a,uint32(l))=base.I64_extend_i32_u(aj|P<<7)
n=4
goto g
aI: *_i64(a,uint32(l))=base.I64_extend_i32_u(aQ|aj<<7)|base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
n=5
goto g
aJ: *_i64(a,uint32(l))=base.I64_extend_i32_u(aR|aQ<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ak)>>18))<<32
n=6
goto g
aK:b5=7
*_i64(a,uint32(l))=base.I64_extend_i32_u(b4&-266354561|aR<<(uint(b5)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ak)>>11))<<32
n=b5
goto g
aL: *_i64(a,uint32(l))=base.I64_extend_i32_u(b7&-266354561|b8<<7)|base.I64_extend_i32_u(int32(uint32(ak)>>4))<<32
n=8
goto g
ai: *_i64(a,uint32(p))=base.I64_extend_i32_u(aS)&255
q=1
goto e
aj: *_i64(a,uint32(p))=base.I64_extend_i32_u(cb<<7&16256|aT)
q=2
goto e
ak: *_i64(a,uint32(p))=base.I64_extend_i32_u(Q|aT<<7&16256)
q=3
goto e
al: *_i64(a,uint32(p))=base.I64_extend_i32_u(al|Q<<7)
q=4
goto e
am: *_i64(a,uint32(p))=base.I64_extend_i32_u(aU|al<<7)|base.I64_extend_i32_u(int32(uint32(Q)>>18))<<32
q=5
goto e
an: *_i64(a,uint32(p))=base.I64_extend_i32_u(aV|aU<<7&266354560)|base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
q=6
goto e
ao:ck=7
*_i64(a,uint32(p))=base.I64_extend_i32_u(cj&-266354561|aV<<(uint(ck)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
q=ck
goto e
ap: *_i64(a,uint32(p))=base.I64_extend_i32_u(cm&-266354561|cn<<7)|base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
q=8
goto e
D:dk=0
dl= *_i32(a,uint32(l1)+12)
if dl==dk{goto b
}
ay=dl
dm=dk
dn=R
goto u
a:return
s:eM= *_i32(a,uint32(D)+4)
if eM<=K{W=S
aw=K
ax=R
goto n
}
h=K+aW
c0=int32(*_i8(a,uint32(h)))
a7=c0&255
if 0<=c0{goto aM
}
c1=int32(*_i8(a,uint32(h)+1))
c2=c1&255
if 0<=c1{goto aN
}
c3=int32(*_i8(a,uint32(h)+2))
if 0<=c3{goto aO
}
w=c+24
a8=int32(*_i8(a,uint32(h)))
if 0<=a8{goto aP
}
c4=255
c5=a8&c4
c6=int32(*_i8(a,uint32(h)+1))
a9=c6&c4
if 0<=c6{goto aQ
}
c7=int32(*_i8(a,uint32(h)+2))
V=(c7&127|c5<<14)&2080895
if 0<=c7{goto aR
}
c8=int32(*_i8(a,uint32(h)+3))
at=(a9<<14|c8&127)&2080895
if 0<=c8{goto aS
}
c9=int32(*_u8(a,uint32(h)+4))
ba=c9|V<<14
da=base.I32_extend8_s(c9)
if 0<=da{goto aT
}
db=int32(*_i8(a,uint32(h)+5))
bb=db&255|at<<14
au=at|V<<7
if 0<=db{goto aU
}
dc=int32(*_i8(a,uint32(h)+6))
dd=dc&255|ba<<14
if 0<=dc{goto aV
}
df=int32(*_i8(a,uint32(h)+7))
dg=df&255|bb<<14
dh=dd&2080895
if 0<=df{goto aW
}
eN=int32(*_u8(a,uint32(h)+8))
di=15
*_i64(a,uint32(w))=base.I64_extend_i32_u(dg<<8&532709120|(eN|dh<<(uint(di)%32)))|base.I64_extend_i32_u(int32(uint32(da)>>3)&di|au<<4)<<32
x=9
h:eO= *_i32(a,uint32(c)+24)
L=eO&2147483647
av=x
q: *_i32(a,uint32(l1)+52)=L
*_i64(a,uint32(l1)+24)=base.I64_extend_i32_u(L)
*_i32(a,uint32(l1)+48)=av+K
W=L
aw=K
ax=1
goto n
E: *_i64(a,uint32(r))=base.I64_extend_i32_u(aX)&255
t=1
goto c
F: *_i64(a,uint32(r))=base.I64_extend_i32_u(ct<<7&16256|aY)
t=2
goto c
G: *_i64(a,uint32(r))=base.I64_extend_i32_u(T|aY<<7&16256)
t=3
goto c
H: *_i64(a,uint32(r))=base.I64_extend_i32_u(an|T<<7)
t=4
goto c
I: *_i64(a,uint32(r))=base.I64_extend_i32_u(aZ|an<<7)|base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
t=5
goto c
J: *_i64(a,uint32(r))=base.I64_extend_i32_u(a0|aZ<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ao)>>18))<<32
t=6
goto c
K:cC=7
*_i64(a,uint32(r))=base.I64_extend_i32_u(cB&-266354561|a0<<(uint(cC)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ao)>>11))<<32
t=cC
goto c
L: *_i64(a,uint32(r))=base.I64_extend_i32_u(cE&-266354561|cF<<7)|base.I64_extend_i32_u(int32(uint32(ao)>>4))<<32
t=8
goto c
M: *_i32(a,uint32(l1)+52)=a2
as=1
goto o
N: *_i32(a,uint32(l1)+52)=a2<<7&16256|cJ
as=2
goto o
O: *_i32(a,uint32(l1)+52)=cJ<<7&16256|a2<<14&2080768|cK
as=3
goto o
P: *_i64(a,uint32(u))=base.I64_extend_i32_u(a3)&255
v=1
goto d
Q: *_i64(a,uint32(u))=base.I64_extend_i32_u(cM<<7&16256|a4)
v=2
goto d
R: *_i64(a,uint32(u))=base.I64_extend_i32_u(U|a4<<7&16256)
v=3
goto d
S: *_i64(a,uint32(u))=base.I64_extend_i32_u(aq|U<<7)
v=4
goto d
T: *_i64(a,uint32(u))=base.I64_extend_i32_u(a5|aq<<7)|base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
v=5
goto d
U: *_i64(a,uint32(u))=base.I64_extend_i32_u(a6|a5<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
v=6
goto d
V:cV=7
*_i64(a,uint32(u))=base.I64_extend_i32_u(cU&-266354561|a6<<(uint(cV)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ar)>>11))<<32
v=cV
goto d
W: *_i64(a,uint32(u))=base.I64_extend_i32_u(cX&-266354561|cY<<7)|base.I64_extend_i32_u(int32(uint32(ar)>>4))<<32
v=8
goto d
aM:L=a7
av=1
goto q
aN:L=a7<<7&16256|c2
av=2
goto q
aO:L=c2<<7&16256|a7<<14&2080768|c3
av=3
goto q
aP: *_i64(a,uint32(w))=base.I64_extend_i32_u(a8)&255
x=1
goto h
aQ: *_i64(a,uint32(w))=base.I64_extend_i32_u(c5<<7&16256|a9)
x=2
goto h
aR: *_i64(a,uint32(w))=base.I64_extend_i32_u(V|a9<<7&16256)
x=3
goto h
aS: *_i64(a,uint32(w))=base.I64_extend_i32_u(at|V<<7)
x=4
goto h
aT: *_i64(a,uint32(w))=base.I64_extend_i32_u(ba|at<<7)|base.I64_extend_i32_u(int32(uint32(V)>>18))<<32
x=5
goto h
aU: *_i64(a,uint32(w))=base.I64_extend_i32_u(bb|ba<<7&266354560)|base.I64_extend_i32_u(int32(uint32(au)>>18))<<32
x=6
goto h
aV:de=7
*_i64(a,uint32(w))=base.I64_extend_i32_u(dd&-266354561|bb<<(uint(de)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(au)>>11))<<32
x=de
goto h
aW: *_i64(a,uint32(w))=base.I64_extend_i32_u(dg&-266354561|dh<<7)|base.I64_extend_i32_u(int32(uint32(au)>>4))<<32
x=8
goto h
ad:fT= *_i64(a,uint32(l1)+24)
d5=ay
ae=fT
goto t
ae:eV= *(*int32)(unsafe.Add(a,_consts[55]))
if eV!=0{goto aX
}
aY:e3= *(*int32)(unsafe.Add(a,_consts[56]))
m.T0[e3].(func(*base.Module,int32))(m,ay)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
*_i32(a,uint32(l1)+12)=0
goto b
aX:eW= *(*int32)(unsafe.Add(a,_consts[57]))
eX=m.T0[eW].(func(*base.Module,int32)int32)(m,ay)
a=m.M
eY=m.ExcPending
if eY!=0{goto a
}
eZ=28166848
e0= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=e0-eX
e1=28166884
e2= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=e2-1
goto aY
af:y= *_i32(a,uint32(l1)+24)
e8= *_i32(a,uint32(l0))
e9= *_i32(a,uint32(e8)+68)
if e9==1{goto aZ
}
fd= *_i32(a,uint32(l1)+12)
fe= *_i32(a,uint32(fd))
aA=fe+y
dt=int32(*_i8(a,uint32(aA)))
be=dt&255
if 0<=dt{goto a0
}
du=int32(*_i8(a,uint32(aA)+1))
dv=du&255
if 0<=du{goto a1
}
dw=int32(*_i8(a,uint32(aA)+2))
if 0<=dw{goto a2
}
ff=Fn24086(m,aA,az+8)
a=m.M
fg= *_i32(a,uint32(az)+8)
bf=ff
bg=fg&2147483647
v:bh=bg
dx=bf+y
a3:dy=1
*_i32(a,uint32(l1)+96)=int32(uint32(bh)>>(uint(dy)%32))
fh=bh&dy
*_u8(a,uint32(l1)+100)=uint8(fh)
X=dx
l: *_i64(a,uint32(l1)+24)=base.I64_extend_i32_s(X)
goto ag
aZ:fa=0
*_u8(a,uint32(l1)+100)=uint8(fa)
*_i32(a,uint32(l1)+96)=1
do= *_i32(a,uint32(l1)+52)
dp= *_i32(a,uint32(l1)+12)
dq= *_i32(a,uint32(dp)+8)
if do<dq{goto a4
}
bc=dq
a5:if bc<=y{goto a6
}
dr= *_i32(a,uint32(dp))
fb=int32(*_u8(a,uint32(dr+y)))
if fb!=0{goto a7
}
ds=1
*_u8(a,uint32(l1)+100)=uint8(ds)
bd=y+ds
if bc<=bd{goto w
}
fc=int32(*_u8(a,uint32(bd+dr)))
if fc!=0{goto w
}
*_i32(a,uint32(l1)+96)=1
X=y+2
goto l
a4:bc=do
goto a5
a6:X=y
goto l
a7:X=y
goto l
w: *_i32(a,uint32(l1)+96)=0
X=bd
goto l
a0:bh=be
dx=y+1
goto a3
a1:bf=2
bg=be<<7&16256|dv
goto v
a2:bf=3
bg=dv<<7&16256|be<<14&2080768|dw
goto v
a8:E= *_i32(a,uint32(b)+20)
Y= *_i32(a,uint32(b)+12)
if Y==0{goto a9
}
G= *_i32(a,uint32(b)+16)
fu= *_i32(a,uint32(bi))
if fu==1{goto ba
}
fy=int32(*_u8(a,uint32(b)+24))
Z=G+(Y^ -1)
F=fy+Z<<1
if F<=127{goto bb
}
if 16384<=uint32(F){goto bc
}
if Z!=0{goto bd
}
be:fB= *_i32(a,uint32(b)+12)
dE=b+fB
fC=F&127
*_u8(a,uint32(dE)+1)=uint8(fC)
fD=int32(uint32(F)>>7)|128
*_u8(a,uint32(dE))=uint8(fD)
dF=2
bf:aa=G+dF-1
m:dG=0
*_u16(a,uint32(b)+24)=uint16(dG)
*_i32(a,uint32(b)+12)=dG
*_i32(a,uint32(b)+16)=aa
a9:dH=0
*_i32(a,uint32(l1)+76)=dH
bk= *_i32(a,uint32(l1)+12)
dI=40
dJ=b+dI
j=E+dJ
*_i32(a,uint32(bk))=j
fE= *_i32(a,uint32(b)+16)
dK=fE-E
dL=dK-dI
*_i32(a,uint32(bk)+8)=dL
*_i32(a,uint32(bk)+4)=dL
*_i32(a,uint32(l1)+52)=dK-39
if E==dH{goto x
}
bl= *_i32(a,uint32(l1)+80)
if uint32(E)<=uint32(bl){goto bg
}
if bl!=0{goto bh
}
dM=64
bi:ad=base.I64_extend_i32_s(dM)
bj:if uint64(ad)<uint64(base.I64_extend_i32_u(E)){ad=ad<<1
goto bj
}
fG= *_i32(a,uint32(l1)+72)
fH=Fn22857(m)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
if fH!=0{goto y
}
bm=Fn22861(m,fG,ad)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if bm==0{goto y
}
*_i32(a,uint32(l1)+72)=bm
*_u32(a,uint32(l1)+80)=uint32(ad)
fK= *_i32(a,uint32(l1)+76)
dN=bm
dO=fK
bk:if E!=0{goto bl
}
bm:fL= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l1)+76)=fL+E
x:z=l1+88
bn=int32(*_i8(a,uint32(j)))
if 0<=bn{goto bn
}
dP=255
dQ=bn&dP
dR=int32(*_i8(a,uint32(j)+1))
bo=dR&dP
if 0<=dR{goto bo
}
dS=int32(*_i8(a,uint32(j)+2))
ab=(dS&127|dQ<<14)&2080895
if 0<=dS{goto bp
}
dT=int32(*_i8(a,uint32(j)+3))
aB=(bo<<14|dT&127)&2080895
if 0<=dT{goto bq
}
dU=int32(*_u8(a,uint32(j)+4))
bp=dU|ab<<14
dV=base.I32_extend8_s(dU)
if 0<=dV{goto br
}
dW=int32(*_i8(a,uint32(j)+5))
bq=dW&255|aB<<14
aC=aB|ab<<7
if 0<=dW{goto bs
}
dX=int32(*_i8(a,uint32(j)+6))
dY=dX&255|bp<<14
if 0<=dX{goto bt
}
d0=int32(*_i8(a,uint32(j)+7))
d1=d0&255|bq<<14
d2=dY&2080895
if 0<=d0{goto bu
}
fM=int32(*_u8(a,uint32(j)+8))
d3=15
*_i64(a,uint32(z))=base.I64_extend_i32_u(d1<<8&532709120|(fM|d2<<(uint(d3)%32)))|base.I64_extend_i32_u(int32(uint32(dV)>>3)&d3|aC<<4)<<32
A=9
i: *_i32(a,uint32(l2))=1
er=base.I64_extend_i32_u(A)
*_i64(a,uint32(l1)+24)=er
d4= *_i32(a,uint32(l1)+12)
if d4==0{goto b
}
d5=d4
ae=er
goto t
Z:bi= *_i32(a,uint32(l0)+12)
fj= *_i32(a,uint32(bi)+16)
b= *_i32(a,uint32(fj)+4)
*_i32(a,uint32(bi)+16)=b
if b!=0{goto a8
}
goto aa
ab:fl= *(*int32)(unsafe.Add(a,_consts[57]))
fm=m.T0[fl].(func(*base.Module,int32)int32)(m,N)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo=28166848
fp= *(*int32)(unsafe.Add(a,_consts[58]))
*(*int32)(unsafe.Add(a,_consts[58]))=fp-fm
fq=28166884
fr= *(*int32)(unsafe.Add(a,_consts[59]))
*(*int32)(unsafe.Add(a,_consts[59]))=fr-1
goto ac
ba:fv=int32(*_u8(a,uint32(b)+24))
if fv==0{aa=G
goto m
}
dz=0
*_u8(a,uint32(G+b))=uint8(dz)
dA=G+1
fw=int32(*_u8(a,uint32(b)+25))
if fw!=dz{fx=0
*_u8(a,uint32(dA+b))=uint8(fx)
aa=G+2
goto m
}
aa=dA
goto m
bb: *_u8(a,uint32(Y+b))=uint8(F)
aa=G
goto m
bc:if uint32(F)<268435456{goto bv
}
dB=5
bw:if uint32(F)<2097152{goto bx
}
bj=dB
by:if Z!=0{goto bz
}
bA:fz= *_i32(a,uint32(b)+12)
fA=Fn23282(m,b+fz,base.I64_extend_i32_u(F))
a=m.M
dF=bj
goto bf
bv:dB=4
goto bw
bx:bj=3
goto by
bz:dC=Y+b
base.MemoryCopy(m,dC+bj,dC+1,Z)
goto bA
bd:dD=Y+b
base.MemoryCopy(m,dD+2,dD+1,Z)
goto be
y: *_i32(a,uint32(l0)+44)=7
goto x
bg:fF= *_i32(a,uint32(l1)+72)
dN=fF
dO=0
goto bk
bh:dM=bl
goto bi
bl:base.MemoryCopy(m,dN+dO,dJ,E)
goto bm
bn: *_i64(a,uint32(z))=base.I64_extend_i32_u(bn)&255
A=1
goto i
bo: *_i64(a,uint32(z))=base.I64_extend_i32_u(dQ<<7&16256|bo)
A=2
goto i
bp: *_i64(a,uint32(z))=base.I64_extend_i32_u(ab|bo<<7&16256)
A=3
goto i
bq: *_i64(a,uint32(z))=base.I64_extend_i32_u(aB|ab<<7)
A=4
goto i
br: *_i64(a,uint32(z))=base.I64_extend_i32_u(bp|aB<<7)|base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
A=5
goto i
bs: *_i64(a,uint32(z))=base.I64_extend_i32_u(bq|bp<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aC)>>18))<<32
A=6
goto i
bt:dZ=7
*_i64(a,uint32(z))=base.I64_extend_i32_u(dY&-266354561|bq<<(uint(dZ)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aC)>>11))<<32
A=dZ
goto i
bu: *_i64(a,uint32(z))=base.I64_extend_i32_u(d1&-266354561|d2<<7)|base.I64_extend_i32_u(int32(uint32(aC)>>4))<<32
A=8
goto i
X: *_i64(a,uint32(l1)+24)=ae
d7=int32(*_i8(a,uint32(d)))
br=d7&255
if 0<=d7{aF=br
aG=es
goto r
}
d8=int32(*_i8(a,uint32(d)+1))
d9=d8&255
if 0<=d8{goto bB
}
ea=int32(*_i8(a,uint32(d)+2))
if 0<=ea{goto bC
}
B=c+24
bs=int32(*_i8(a,uint32(d)))
if 0<=bs{goto bD
}
eb=255
ec=bs&eb
ed=int32(*_i8(a,uint32(d)+1))
bt=ed&eb
if 0<=ed{goto bE
}
ee=int32(*_i8(a,uint32(d)+2))
ac=(ee&127|ec<<14)&2080895
if 0<=ee{goto bF
}
ef=int32(*_i8(a,uint32(d)+3))
aD=(bt<<14|ef&127)&2080895
if 0<=ef{goto bG
}
eg=int32(*_u8(a,uint32(d)+4))
bu=eg|ac<<14
eh=base.I32_extend8_s(eg)
if 0<=eh{goto bH
}
ei=int32(*_i8(a,uint32(d)+5))
bv=ei&255|aD<<14
aE=aD|ac<<7
if 0<=ei{goto bI
}
ej=int32(*_i8(a,uint32(d)+6))
ek=ej&255|bu<<14
if 0<=ej{goto bJ
}
em=int32(*_i8(a,uint32(d)+7))
en=em&255|bv<<14
eo=ek&2080895
if 0<=em{goto bK
}
fO=int32(*_u8(a,uint32(d)+8))
ep=15
*_i64(a,uint32(B))=base.I64_extend_i32_u(en<<8&532709120|(fO|eo<<(uint(ep)%32)))|base.I64_extend_i32_u(int32(uint32(eh)>>3)&ep|aE<<4)<<32
C=9
j:fP= *_i32(a,uint32(c)+24)
aF=fP&2147483647
aG=base.I64_extend_i32_u(C)
r: *_i64(a,uint32(l1)+24)=ae+aG
bw=aF
goto Y
bB:aF=br<<7&16256|d9
aG=2
goto r
bC:aF=d9<<7&16256|br<<14&2080768|ea
aG=3
goto r
bD: *_i64(a,uint32(B))=base.I64_extend_i32_u(bs)&255
C=1
goto j
bE: *_i64(a,uint32(B))=base.I64_extend_i32_u(ec<<7&16256|bt)
C=2
goto j
bF: *_i64(a,uint32(B))=base.I64_extend_i32_u(ac|bt<<7&16256)
C=3
goto j
bG: *_i64(a,uint32(B))=base.I64_extend_i32_u(aD|ac<<7)
C=4
goto j
bH: *_i64(a,uint32(B))=base.I64_extend_i32_u(bu|aD<<7)|base.I64_extend_i32_u(int32(uint32(ac)>>18))<<32
C=5
goto j
bI: *_i64(a,uint32(B))=base.I64_extend_i32_u(bv|bu<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aE)>>18))<<32
C=6
goto j
bJ:el=7
*_i64(a,uint32(B))=base.I64_extend_i32_u(ek&-266354561|bv<<(uint(el)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aE)>>11))<<32
C=el
goto j
bK: *_i64(a,uint32(B))=base.I64_extend_i32_u(en&-266354561|eo<<7)|base.I64_extend_i32_u(int32(uint32(aE)>>4))<<32
C=8
goto j
}
func Fn24107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var f,aK,cn,aL,co,aM,aN,s,cp,cq,b,cr,aO,aP,aa,e int32
var cs,ct,cu,aQ,ab,v,aR,cv,cw,aS,c,J,K,aT,w,q int32
var cx,cy,aU,aV,cz,cA,cB,x,n,aW,ac,aX,cC,cD,aY,cE int32
var aZ,cF,cG,a0,y,a1,a2,ad,cH,a3,cI,cJ,cK,cL,cM,a4 int32
var cN,cO,cP,L,cQ,cR,cS,cT,cU,ae,cV,cW,cX,af,cY,cZ int32
var a5,c0,c1,a6,a7,ag,ah,a8,N,z,c2,a9,c3,ba,c4,bb int32
var c5,ai,bc,bd,be,bf,bg,aj,bh,ak,c6,bi,bj,bk,al,O int32
var c7,c8,bl,d,c9,am,an,ao,bm,bn,bo,ap,bp,aq,bq,da int32
var br,db,dc,bs,P,A,dd,Q,bt,ar,B,o,r,de,df,bu int32
var bv,dg,dh,di,C,p,bw,as,bx,dj,dk,by,dl,bz,dm,dn int32
var bA,t,do,bB,bC,bD,bE,dp,bF,at,bG,au,dq,dr,bH,D int32
var R,g,E,h,bI,av,ds,bJ,dt,du,dv,aw,dw,dx,bK,bL int32
var dy,i,j,ax,bM,bN,bO,ay,bP,F,bQ,S,bR,az,bS,bT int32
var aA,T,bU,bV,bW,bX,bY,bZ,dz,b0,k,dA,dB,dC,dD,U int32
var dE,l,dF,dG,dH,b1,b2,b3,aB,b4,dI,b5,aC,dJ,dK,dL int32
var V,b6,aD,b7,b8,b9,dM,dN,aE,aF,aG,ca,cb,dO,G,dP int32
var aH,dQ,dR,H,cc,W,X,Y,cd,ce,Z,aI,dS,cf,dT,dU int32
var cg,ch,ci,dV,dW,dX int32
var u,aJ,cj,ck,cl,cm,I int64
_,_,_=cD,cW,dk
f=l0+44
aK= *_i32(a,uint32(l0)+44)
if aK!=0{s=0
goto m
}
if l6<0{goto x
}
aM= *_i32(a,uint32(l1+l6*12)+36)
if aM<l7{goto y
}
aN=l7
z:s=aN
m:u=2
A:if u<base.I64_extend_i32_s(s){u=u<<1
goto A
}
if aK!=0{goto n
}
aJ=u*104+u<<2+80
cp=Fn22857(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if cp==0{goto B
}
C:if aJ<=0{goto n
}
*_i32(a,uint32(f))=7
n: *_i32(a,uint32(l8))=0
return
x:cn= *_i32(a,uint32(l1)+24)
aL=0
co= *_i32(a,uint32(l0)+12)
s=cn+base.B2i32(l2&64==aL)&base.B2i32(co!=aL)
goto m
y:aN=aM
goto z
D:aO=base.I32_wrap_i64(aJ)
if aO!=0{goto E
}
F: *_i32(a,uint32(b)+48)=15705
*_i32(a,uint32(l8))=b
aP=base.I32_wrap_i64(u)
*_i32(a,uint32(b)+52)=aP
*_i32(a,uint32(b)+28)=l0
aa=1
*_i32(a,uint32(b)+56)=int32(uint32(l2)>>(uint(aa)%32))&aa
*_i32(a,uint32(b)+44)=l3
e=b+80
*_i32(a,uint32(b)+72)=e+aP*104
cs=int32(uint32(l2)>>4)&aa
*_u8(a,uint32(b)+60)=uint8(cs)
if l2&32==0{goto G
}
H:cu= *_i32(a,uint32(f))
if cu!=0{goto o
}
if l6<0{goto I
}
if s<=0{goto h
}
bF=56
at=s*bF-bF
bG=s
au=e
J:dq= *_i32(a,uint32(l1+l6*12)+40)
Fn24118(m,l0,dq+at,au)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bH=bG-1
if bH!=0{at=at-56
bG=bH
au=au+104
goto J
}
h:dV= *_i32(a,uint32(f))
if dV!=0{goto o
}
Fn24115(m,l0,b)
a=m.M
dW=m.ExcPending
if dW==0{return
}
a:return
B:b=Fn22859(m,aJ)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if b!=0{goto D
}
goto C
E:base.MemoryFill(m,b,int32(0),aO)
goto F
G:Fn24106(m,f,b)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
goto H
o:Fn24061(m,b)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(l8))=0
return
c:if aQ<=0{goto h
}
cc=l1+32
W=cc
X=H
K:Y= *_i32(a,uint32(W)+4)
if 0<Y{goto L
}
ch=X
M:ci=W+12
if uint32(ci)<uint32(cc+aQ*12){W=ci
X=ch
goto K
}
goto h
d:if g==0{goto p
}
bI=0
*_i32(a,uint32(b)+156)=bI
if h==bI{goto q
}
av= *_i32(a,uint32(b)+160)
if uint32(h)<=uint32(av){goto N
}
if av!=0{goto O
}
bJ=64
P:I=base.I64_extend_i32_s(bJ)
Q:if uint64(I)<uint64(base.I64_extend_i32_u(h)){I=I<<1
goto Q
}
dt= *_i32(a,uint32(b)+152)
du=Fn22857(m)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du!=0{goto r
}
aw=Fn22861(m,dt,I)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if aw==0{goto r
}
*_i32(a,uint32(b)+152)=aw
*_u32(a,uint32(b)+160)=uint32(I)
dx= *_i32(a,uint32(b)+156)
bK=aw
bL=dx
R:if h!=0{goto S
}
T:dy= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+156)=dy+h
q: *_i32(a,uint32(g)+4)=E
*_i32(a,uint32(g)+8)=E
*_i32(a,uint32(b)+92)=g
i= *_i32(a,uint32(g))
j=b+168
ax=int32(*_i8(a,uint32(i)))
if 0<=ax{goto U
}
bM=255
bN=ax&bM
bO=int32(*_i8(a,uint32(i)+1))
ay=bO&bM
if 0<=bO{goto V
}
bP=int32(*_i8(a,uint32(i)+2))
F=(bP&127|bN<<14)&2080895
if 0<=bP{goto W
}
bQ=int32(*_i8(a,uint32(i)+3))
S=(ay<<14|bQ&127)&2080895
if 0<=bQ{goto X
}
bR=int32(*_u8(a,uint32(i)+4))
az=bR|F<<14
bS=base.I32_extend8_s(bR)
if 0<=bS{goto Y
}
bT=int32(*_i8(a,uint32(i)+5))
aA=bT&255|S<<14
T=S|F<<7
if 0<=bT{goto Z
}
bU=int32(*_i8(a,uint32(i)+6))
bV=bU&255|az<<14
if 0<=bU{goto aa
}
bX=int32(*_i8(a,uint32(i)+7))
bY=bX&255|aA<<14
bZ=bV&2080895
if 0<=bX{goto ab
}
dz=int32(*_u8(a,uint32(i)+8))
b0=15
*_i64(a,uint32(j))=base.I64_extend_i32_u(bY<<8&532709120|(dz|bZ<<(uint(b0)%32)))|base.I64_extend_i32_u(int32(uint32(bS)>>3)&b0|T<<4)<<32
k=9
b: *_i64(a,uint32(b)+104)=base.I64_extend_i32_u(k)
dA= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+132)=dA
if l2&2!=0{goto ac
}
dD=m.G0
U=dD-16
m.G0=U
dE= *_i32(a,uint32(l0)+44)
if dE==0{goto ad
}
ae:m.G0=U+16
p:dP=int32(*_u8(a,uint32(b)+84))
if dP&2!=0{goto af
}
aH=1
dQ= *_i32(a,uint32(l0))
dR= *_i32(a,uint32(dQ)+68)
if dR==aH{goto ag
}
*_i32(a,uint32(b)+116)=15708
H=aH
goto c
i: *_i32(a,uint32(D))=ad+K
*_i64(a,uint32(D)+4)=0
*_i32(a,uint32(l0)+32)=0
R=ad
g=D
E=a3
h=K
goto d
I:aQ= *_i32(a,uint32(l1)+28)
ab=0
if l2&64!=0{H=ab
goto c
}
v= *_i32(a,uint32(l0)+12)
if v==0{H=ab
goto c
}
if l4!=0{goto ah
}
aR=1
ai:if aR!=0{goto aj
}
c1= *_i32(a,uint32(v)+12)
if l5<=0{goto ak
}
a6=l5&3
a7=13
if 4<=uint32(l5){goto al
}
bf=l5
bg=a7
am:aj=bf+l4-1
bh=a6
ak=bg
an:c6=int32(*_u8(a,uint32(aj)))
bi=c6^ak<<3^ak
bj=1
bk=bh-bj
if bk!=0{aj=aj-bj
bh=bk
ak=bi
goto an
}
al=bi
s:O=0
c7= *_i32(a,uint32(v)+20)
c8=base.I32_rem_u_s(al,c1)
bl= *_i32(a,uint32(c7+c8<<2))
if bl==O{Q=O
goto j
}
d=bl
ao:c9= *_i32(a,uint32(d)+20)
if c9==l5{goto ap
}
aq:bq= *_i32(a,uint32(d))
if bq!=0{d=bq
goto ao
}
Q=O
j: *_i32(a,uint32(f))=Q
bD=0
bE=O
ar:dp= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=dp|1
R=l4
g=bD
E=bE
h=l5
goto d
ah:aR=l2&8
goto ai
aj:cv=Fn24116(m,v,l4,l5)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
*_i32(a,uint32(l0)+44)=cv
aS= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(aS)+16)
if c==0{goto as
}
K= *_i32(a,uint32(c)+20)
aT=0
w= *_i32(a,uint32(c)+12)
if w==aT{goto at
}
q= *_i32(a,uint32(c)+16)
cx= *_i32(a,uint32(aS))
if cx==1{goto au
}
cB=int32(*_u8(a,uint32(c)+24))
x=q+(w^ -1)
n=cB+x<<1
if n<=127{goto av
}
if 16384<=uint32(n){goto aw
}
if x!=0{goto ax
}
ay:cE= *_i32(a,uint32(c)+12)
aZ=c+cE
cF=n&127
*_u8(a,uint32(aZ)+1)=uint8(cF)
cG=int32(uint32(n)>>7)|128
*_u8(a,uint32(aZ))=uint8(cG)
a0=2
az:y=q+a0-1
e:a1=0
*_u16(a,uint32(c)+24)=uint16(a1)
*_i32(a,uint32(c)+12)=a1
*_i32(a,uint32(c)+16)=y
at:a2=40
ad=c+a2
cH= *_i32(a,uint32(c)+16)
a3=cH-K-a2
cI= *_i32(a,uint32(f))
if cI==0{goto aA
}
aB: *_i32(a,uint32(l0)+32)=0
R=ad
g=aT
E=a3
h=K
goto d
as:J=0
*_i32(a,uint32(l0)+32)=J
R=J
g=J
E=J
h=ab
goto d
au:cy=int32(*_u8(a,uint32(c)+24))
if cy==0{y=q
goto e
}
aU=0
*_u8(a,uint32(q+c))=uint8(aU)
aV=q+1
cz=int32(*_u8(a,uint32(c)+25))
if cz!=aU{cA=0
*_u8(a,uint32(aV+c))=uint8(cA)
y=q+2
goto e
}
y=aV
goto e
av: *_u8(a,uint32(w+c))=uint8(n)
y=q
goto e
aw:if uint32(n)<268435456{goto aC
}
aW=5
aD:if uint32(n)<2097152{goto aE
}
ac=aW
aF:if x!=0{goto aG
}
aH:cC= *_i32(a,uint32(c)+12)
cD=Fn23282(m,c+cC,base.I64_extend_i32_u(n))
a=m.M
a0=ac
goto az
aC:aW=4
goto aD
aE:ac=3
goto aF
aG:aX=w+c
base.MemoryCopy(m,aX+ac,aX+1,x)
goto aH
ax:aY=w+c
base.MemoryCopy(m,aY+2,aY+1,x)
goto ay
aA:cJ=Fn22857(m)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ!=0{goto k
}
cL= *(*int32)(unsafe.Add(a,_consts[55]))
if cL!=0{goto aI
}
cZ= *(*int32)(unsafe.Add(a,_consts[60]))
a5=m.T0[cZ].(func(*base.Module,int32)int32)(m,12)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if a5!=0{D=a5
goto i
}
k: *_i32(a,uint32(f))=7
goto aB
aI:cM= *(*int32)(unsafe.Add(a,_consts[61]))
a4=m.T0[cM].(func(*base.Module,int32)int32)(m,12)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO= *(*int32)(unsafe.Add(a,_consts[62]))
if uint32(cO)<=11{goto aJ
}
aK:cj= *(*int64)(unsafe.Add(a,_consts[63]))
if cj<=0{goto l
}
ck=base.I64_extend_i32_s(a4)
cl=int64(*(*uint32)(unsafe.Add(a,_consts[58])))
if cj-ck<=cl{goto aL
}
*(*int32)(unsafe.Add(a,_consts[64]))=0
l:cP= *(*int32)(unsafe.Add(a,_consts[60]))
L=m.T0[cP].(func(*base.Module,int32)int32)(m,a4)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if L==0{goto k
}
cR= *(*int32)(unsafe.Add(a,_consts[57]))
cS=m.T0[cR].(func(*base.Module,int32)int32)(m,L)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU= *(*int32)(unsafe.Add(a,_consts[58]))
ae=cS+cU
*(*int32)(unsafe.Add(a,_consts[58]))=ae
cV= *(*int32)(unsafe.Add(a,_consts[65]))
if uint32(cV)<uint32(ae){goto aM
}
aN:cW=28166884
cX= *(*int32)(unsafe.Add(a,_consts[59]))
af=cX+1
*(*int32)(unsafe.Add(a,_consts[59]))=af
cY= *(*int32)(unsafe.Add(a,_consts[66]))
if uint32(af)<=uint32(cY){D=L
goto i
}
*(*int32)(unsafe.Add(a,_consts[66]))=af
D=L
goto i
aJ: *(*int32)(unsafe.Add(a,_consts[62]))=12
goto aK
aL: *(*int32)(unsafe.Add(a,_consts[64]))=1
cm= *(*int64)(unsafe.Add(a,_consts[67]))
if cm==0{goto l
}
if cl<cm-ck{goto l
}
goto k
aM: *(*int32)(unsafe.Add(a,_consts[65]))=ae
goto aN
ak:al=13
goto s
al:ag=l5
ah=a7
a8=l5&2147483644
aO:N=ag+(l4-4)
z=3
c2=int32(*_u8(a,uint32(N+z)))
a9=c2^ah<<(uint(z)%32)^ah
c3=int32(*_u8(a,uint32(N+2)))
ba=a9<<(uint(z)%32)^c3^a9
c4=int32(*_u8(a,uint32(N+1)))
bb=ba<<(uint(z)%32)^c4^ba
c5=int32(*_u8(a,uint32(N)))
ai=bb<<(uint(z)%32)^c5^bb
bc=4
bd=ag-bc
be=a8-bc
if be!=0{ag=bd
ah=ai
a8=be
goto aO
}
if a6==0{al=ai
goto s
}
bf=bd
bg=ai
goto am
aP:bt=A+12
if P!=0{goto aQ
}
aR:ar=A-l5-28
B= *_i32(a,uint32(d)+12)
if B==0{goto aS
}
if ar!=0{goto aT
}
o=d
aU:r= *_i32(a,uint32(d)+16)
de= *_i32(a,uint32(v))
if de==1{goto aV
}
di=int32(*_u8(a,uint32(d)+24))
C=r+(B^ -1)
p=di+C<<1
if p<=127{goto aW
}
if 16384<=uint32(p){goto aX
}
if C!=0{goto aY
}
aZ:dl= *_i32(a,uint32(d)+12)
bz=o+dl
dm=p&127
*_u8(a,uint32(bz)+1)=uint8(dm)
dn=int32(uint32(p)>>7)|128
*_u8(a,uint32(bz))=uint8(dn)
bA=2
a0:t=r+bA-1
f:do= *_i32(a,uint32(d)+16)
if ar==0{goto a1
}
a2:bC=t-do
a3: *_i32(a,uint32(A))=bt
*_i32(a,uint32(f))=0
bD=A
bE=bC+P
goto ar
a4:da= *_i32(a,uint32(d)+16)
br=7
db=Fn22857(m)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db!=0{Q=br
goto j
}
bs=l5+40
P=da-bs
A=Fn22859(m,base.I64_extend_i32_s(P+22))
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
if A!=0{goto aP
}
Q=br
goto j
ap:am=0
if l5==am{aq=am
goto t
}
an=d+40
ao=l4
bm=l5
a5:bn=int32(*_u8(a,uint32(an)))
bo=int32(*_u8(a,uint32(ao)))
if bn==bo{goto a6
}
aq=bn-bo
t:if aq==0{goto a4
}
goto aq
a6:ap=1
bp=bm-ap
if bp!=0{an=an+ap
ao=ao+ap
bm=bp
goto a5
}
aq=am
goto t
aQ:base.MemoryCopy(m,bt,d+bs,P)
goto aR
aS:bC=0
goto a3
aT:o=ar
goto aU
aV:df=int32(*_u8(a,uint32(d)+24))
if df==0{t=r
goto f
}
bu=0
*_u8(a,uint32(r+o))=uint8(bu)
bv=r+1
dg=int32(*_u8(a,uint32(d)+25))
if dg!=bu{dh=0
*_u8(a,uint32(bv+o))=uint8(dh)
t=r+2
goto f
}
t=bv
goto f
aW: *_u8(a,uint32(B+o))=uint8(p)
t=r
goto f
aX:if uint32(p)<268435456{goto a7
}
bw=5
a8:if uint32(p)<2097152{goto a9
}
as=bw
ba:if C!=0{goto bb
}
bc:dj= *_i32(a,uint32(d)+12)
dk=Fn23282(m,o+dj,base.I64_extend_i32_u(p))
a=m.M
bA=as
goto a0
a7:bw=4
goto a8
a9:as=3
goto ba
bb:bx=B+o
base.MemoryCopy(m,bx+as,bx+1,C)
goto bc
aY:by=B+o
base.MemoryCopy(m,by+2,by+1,C)
goto aZ
a1:bB=0
*_u16(a,uint32(d)+24)=uint16(bB)
*_i32(a,uint32(d)+12)=bB
*_i32(a,uint32(d)+16)=t
goto a2
r: *_i32(a,uint32(f))=7
goto q
N:ds= *_i32(a,uint32(b)+152)
bK=ds
bL=0
goto R
O:bJ=av
goto P
S:base.MemoryCopy(m,bK+bL,R,h)
goto T
U: *_i64(a,uint32(j))=base.I64_extend_i32_u(ax)&255
k=1
goto b
V: *_i64(a,uint32(j))=base.I64_extend_i32_u(bN<<7&16256|ay)
k=2
goto b
W: *_i64(a,uint32(j))=base.I64_extend_i32_u(F|ay<<7&16256)
k=3
goto b
X: *_i64(a,uint32(j))=base.I64_extend_i32_u(S|F<<7)
k=4
goto b
Y: *_i64(a,uint32(j))=base.I64_extend_i32_u(az|S<<7)|base.I64_extend_i32_u(int32(uint32(F)>>18))<<32
k=5
goto b
Z: *_i64(a,uint32(j))=base.I64_extend_i32_u(aA|az<<7&266354560)|base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
k=6
goto b
aa:bW=7
*_i64(a,uint32(j))=base.I64_extend_i32_u(bV&-266354561|aA<<(uint(bW)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
k=bW
goto b
ab: *_i64(a,uint32(j))=base.I64_extend_i32_u(bY&-266354561|bZ<<7)|base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
k=8
goto b
ac:dB= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=dB|2
Fn24095(m,l0,e)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto p
ad:l= *_i32(a,uint32(e)+24)
dF= *_i32(a,uint32(l0))
dG= *_i32(a,uint32(dF)+68)
if dG==1{goto bd
}
dK= *_i32(a,uint32(e)+12)
dL= *_i32(a,uint32(dK))
V=dL+l
b6=int32(*_i8(a,uint32(V)))
aD=b6&255
if 0<=b6{goto be
}
b7=int32(*_i8(a,uint32(V)+1))
b8=b7&255
if 0<=b7{goto bf
}
b9=int32(*_i8(a,uint32(V)+2))
if 0<=b9{goto bg
}
dM=Fn24086(m,V,U+8)
a=m.M
dN= *_i32(a,uint32(U)+8)
aE=dM
aF=dN&2147483647
u:aG=aF
ca=aE+l
bh:cb=1
*_i32(a,uint32(e)+96)=int32(uint32(aG)>>(uint(cb)%32))
dO=aG&cb
*_u8(a,uint32(e)+100)=uint8(dO)
G=ca
g: *_i64(a,uint32(e)+24)=base.I64_extend_i32_s(G)
goto ae
bd:dH=0
*_u8(a,uint32(e)+100)=uint8(dH)
*_i32(a,uint32(e)+96)=1
b1= *_i32(a,uint32(e)+52)
b2= *_i32(a,uint32(e)+12)
b3= *_i32(a,uint32(b2)+8)
if b1<b3{goto bi
}
aB=b3
bj:if aB<=l{goto bk
}
b4= *_i32(a,uint32(b2))
dI=int32(*_u8(a,uint32(b4+l)))
if dI!=0{goto bl
}
b5=1
*_u8(a,uint32(e)+100)=uint8(b5)
aC=l+b5
if aB<=aC{goto v
}
dJ=int32(*_u8(a,uint32(aC+b4)))
if dJ!=0{goto v
}
*_i32(a,uint32(e)+96)=1
G=l+2
goto g
bi:aB=b1
goto bj
bk:G=l
goto g
bl:G=l
goto g
v: *_i32(a,uint32(e)+96)=0
G=aC
goto g
be:aG=aD
ca=l+1
goto bh
bf:aE=2
aF=aD<<7&16256|b8
goto u
bg:aE=3
aF=b8<<7&16256|aD<<14&2080768|b9
goto u
af: *_i32(a,uint32(b)+116)=15706
H=1
goto c
ag: *_i32(a,uint32(b)+116)=15707
H=aH
goto c
L:cd=56
ce=Y
Z=b+80+X*104
aI=Y*cd-cd
bm:dS= *_i32(a,uint32(W)+8)
cf=dS+aI
if l4==0{goto bn
}
Fn24100(m,l0,l4,l5,l2,cf,Z)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
w:cg=ce-1
if cg!=0{ce=cg
Z=Z+104
aI=aI-56
goto bm
}
ch=Y+X
goto M
bn:Fn24118(m,l0,cf,Z)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto w
goto w
}
func Fn25842(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,V,bu,g,z,s,W,X,Y,Z,l,t,A,aa,ab,bv int32
var ac,ad,bw,ae,bx,n,af,by,B,ag,ah,ai,aj,C,ak,al int32
var am,an,o,u,D,ao,bz,bA,bB,ap,bC,p,bD,bE,E,aq int32
var ar,as,at,F,au,av,aw,ax,v,G,h,ay,bF,az,aA,bG int32
var aB,aC,bH,aD,aE,aF,bI,H,aG,aH,aI,aJ,aK,aL,aM,bJ int32
var aN,bK,bL,bM,bN,I,bO,bP,f,i,aO,bQ,bR,bS,aP,aQ int32
var bT,J,bU,bV,aR,aS,w,aT,aU,bW,d,c,aV,bX,bY,bZ int32
var b0,b1,b2,K,aW,b3,aX,b4,aY,b5,aZ,b6,L,b7,b8,a0 int32
var b9,ca,cb,a1,N,a2,a3,a4,cc,cd,a5,a6,a7,a8,ce,a9 int32
var e,O,ba,q,bb,bc,bd,be,bf,r,P,bg,bh,cf,bi,bj int32
var cg,x,ch,bk,Q,ci,bl,R,bm,bn,bo,cj,bp,ck,bq,j int32
var k,br,cl,cm,S,T,cn,co,bs,cp,cq,cr,bt,U,y int32
b= *_i32(a,uint32(l0))
V=int32(*_u8(a,uint32(l0)+8))
if V==0{goto k
}
if l2==0{goto e
}
if V!=2{goto e
}
bL=int32(*_u8(a,uint32(l0)+9))
switch bL-8{case 0:goto l
default:case 8:goto m
}
d:b9=4
*_u8(a,uint32(l0)+10)=uint8(b9)
ca=6
*_u8(a,uint32(l0)+8)=uint8(ca)
cb=int32(*_u8(a,uint32(l0)+9))
a1=cb<<2
*_u8(a,uint32(l0)+11)=uint8(a1)
N=a1&252
if 8<=uint32(N){goto n
}
y=int32(uint32(N*b+4)>>3)
f: *_i32(a,uint32(l0)+4)=y
e:return
g:if l2==0{goto e
}
switch ba-8{case 0:goto o
default:case 8:goto p
}
b:cp=2
*_u8(a,uint32(l0)+10)=uint8(cp)
cq=4
*_u8(a,uint32(l0)+8)=uint8(cq)
cr=int32(*_u8(a,uint32(l0)+9))
bt=cr<<1
*_u8(a,uint32(l0)+11)=uint8(bt)
U=bt&254
if 8<=uint32(U){goto q
}
y=int32(uint32(U*b+6)>>3)
goto f
a:O=8
*_u8(a,uint32(l0)+11)=uint8(O)
*_u8(a,uint32(l0)+9)=uint8(O)
*_i32(a,uint32(l0)+4)=b
ba=O
q=e
goto g
h:a8=1
ce=int32(*_u8(a,uint32(a7)))
if int32(uint32(ce)>>(uint(a5)%32))&a8!=0{goto r
}
a9=0
s: *_u8(a,uint32(a6-a8))=uint8(a9)
e=s
goto a
i:cc=int32(*_u8(a,uint32(a4)))
cd=int32(uint32(cc)>>(uint(a2)%32))&3*85
*_u8(a,uint32(a3-1))=uint8(cd)
e=C
goto a
k:if l2!=0{goto t
}
g=0
u:z=int32(*_u8(a,uint32(l0)+9))
if 7<uint32(z){ba=z
q=g
goto g
}
switch z-1{case 0:goto v
case 1:goto w
default:e=g
goto a
case 3:goto x
}
t:bu=int32(*_u16(a,uint32(l2)+8))
g=bu
goto u
x:F=g&15*17
if b==0{e=F
goto a
}
au=b<<2&4
av=1
aw=b-av
ax=l1+int32(uint32(aw)>>(uint(av)%32))
if aw!=0{goto y
}
aK=ax
aL=au
aM=l1+b
z:bJ=int32(*_u8(a,uint32(aK)))
aN=int32(uint32(bJ)>>(uint(aL)%32))
bK=aN&15|aN<<4
*_u8(a,uint32(aM-1))=uint8(bK)
e=F
goto a
w:C=g&3*85
if b==0{e=C
goto a
}
ak=6
al=b*ak&ak
am=b-1
an=l1+int32(uint32(am)>>2)
if am==0{goto A
}
o=al
u=l1+b-2
D=an
ao=b& -2
B:bz=int32(*_u8(a,uint32(D)))
bA=int32(uint32(bz)>>(uint(o)%32))&3*85
*_u8(a,uint32(u+1))=uint8(bA)
bB=base.B2i32(o==6)
ap=D-bB
bC=int32(*_u8(a,uint32(ap)))
if o==6{goto C
}
p=o+2
D:bD=int32(uint32(bC)>>(uint(p)%32))&3*85
*_u8(a,uint32(u))=uint8(bD)
bE=base.B2i32(p==6)
if p==6{goto E
}
E=p+2
F:aq=ap-bE
ar=2
as=u-ar
at=ao-ar
if at!=0{o=E
u=as
D=aq
ao=at
goto B
}
if b&1==0{e=C
goto a
}
a2=E
a3=as+2
a4=aq
goto i
v:if g&1!=0{goto G
}
s=0
H:if b==0{e=s
goto a
}
W=0
X=(W-b)&7
Y=b-1
Z=l1+int32(uint32(Y)>>3)
if Y==W{goto I
}
l=X
t=l1+b-2
A=Z
aa=b& -2
J:ab=1
bv=int32(*_u8(a,uint32(A)))
if int32(uint32(bv)>>(uint(l)%32))&ab!=0{goto K
}
ac=0
L: *_u8(a,uint32(t+ab))=uint8(ac)
ad=0
bw=base.B2i32(l==7)
ae=A-bw
bx=int32(*_u8(a,uint32(ae)))
if l==7{goto M
}
n=l+1
N:if int32(uint32(bx)>>(uint(n)%32))&1!=0{goto O
}
af=ad
P: *_u8(a,uint32(t))=uint8(af)
by=base.B2i32(n==7)
if n==7{goto Q
}
B=n+1
R:ag=ae-by
ah=2
ai=t-ah
aj=aa-ah
if aj!=0{l=B
t=ai
A=ag
aa=aj
goto J
}
if b&1==0{e=s
goto a
}
a5=B
a6=ai+2
a7=ag
goto h
G:s=255
goto H
I:a5=X
a6=l1+b
a7=Z
goto h
K:ac= -1
goto L
M:n=ad
goto N
O:af= -1
goto P
Q:B=0
goto R
A:a2=al
a3=l1+b
a4=an
goto i
C:p=0
goto D
E:E=0
goto F
y:v=l1+b-2
G=ax
h=au
ay=b& -2
S:bF=int32(*_u8(a,uint32(G)))
az=int32(uint32(bF)>>(uint(h)%32))
aA=4
bG=az&15|az<<(uint(aA)%32)
*_u8(a,uint32(v+1))=uint8(bG)
aB=0
aC=G-base.B2i32(h!=aB)
bH=int32(*_u8(a,uint32(aC)))
if h!=0{goto T
}
aD=aA
U:aE=int32(uint32(bH)>>(uint(aD)%32))
aF=4
bI=aE&15|aE<<(uint(aF)%32)
*_u8(a,uint32(v))=uint8(bI)
if h!=0{goto V
}
H=0
W:aG=2
aH=v-aG
aI=aC-base.B2i32(h==0)
aJ=ay-aG
if aJ!=0{v=aH
G=aI
h=H
ay=aJ
goto S
}
if b&1==0{e=F
goto a
}
aK=aI
aL=H
aM=aH+2
goto z
T:aD=aB
goto U
V:H=aF
goto W
m:if b==0{goto d
}
aS=int32(*_u16(a,uint32(l2)+6))
w=8
aT=int32(*_u16(a,uint32(l2)+4))
aU=int32(*_u16(a,uint32(l2)+2))
bW= *_i32(a,uint32(l0)+4)
d=b<<3+l1-w
c=bW+l1-6
aV=b
X:bX=int32(*_u8(a,uint32(c)))
if int32(uint32(aU)>>(uint(w)%32))!=bX{goto c
}
bY=int32(*_u8(a,uint32(c+1)))
if bY!=aU&255{goto c
}
bZ=int32(*_u8(a,uint32(c+2)))
if int32(uint32(aT)>>(uint(w)%32))!=bZ{goto c
}
b0=int32(*_u8(a,uint32(c+3)))
if b0!=aT&255{goto c
}
b1=int32(*_u8(a,uint32(c+4)))
if int32(uint32(aS)>>(uint(w)%32))!=b1{goto c
}
b2=int32(*_u8(a,uint32(c+5)))
if b2==aS&255{K=0
goto Y
}
c:K=255
Y: *_u8(a,uint32(d+6))=uint8(K)
*_u8(a,uint32(d+7))=uint8(K)
aW=5
b3=int32(*_u8(a,uint32(c+aW)))
*_u8(a,uint32(d+aW))=uint8(b3)
aX=4
b4=int32(*_u8(a,uint32(c+aX)))
*_u8(a,uint32(d+aX))=uint8(b4)
aY=3
b5=int32(*_u8(a,uint32(c+aY)))
*_u8(a,uint32(d+aY))=uint8(b5)
aZ=2
b6=int32(*_u8(a,uint32(c+aZ)))
*_u8(a,uint32(d+aZ))=uint8(b6)
L=1
b7=int32(*_u8(a,uint32(c+L)))
*_u8(a,uint32(d+L))=uint8(b7)
b8=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(b8)
a0=aV-L
if a0!=0{d=d-8
c=c-6
aV=a0
goto X
}
goto d
l:if b==0{goto d
}
bM= *_i32(a,uint32(l0)+4)
bN=int32(*_u16(a,uint32(l2)+2))
I=255
bO=int32(*_u16(a,uint32(l2)+4))
bP=int32(*_u16(a,uint32(l2)+6))
f=bM+l1-3
i=b<<2+l1-4
aO=b
Z:bQ=int32(*_u8(a,uint32(f)))
if bQ!=bN&I{goto j
}
bR=int32(*_u8(a,uint32(f+1)))
if bR!=bO&I{goto j
}
bS=int32(*_u8(a,uint32(f+2)))
if bS==bP&I{aP=0
goto aa
}
j:aP=255
aa: *_u8(a,uint32(i+3))=uint8(aP)
aQ=2
bT=int32(*_u8(a,uint32(f+aQ)))
*_u8(a,uint32(i+aQ))=uint8(bT)
J=1
bU=int32(*_u8(a,uint32(f+J)))
*_u8(a,uint32(i+J))=uint8(bU)
bV=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(i))=uint8(bV)
aR=aO-J
if aR!=0{f=f-3
i=i-4
aO=aR
goto Z
}
goto d
n:y=int32(uint32(N)>>3)*b
goto f
r:a9= -1
goto s
p:if b==0{goto b
}
bq= *_i32(a,uint32(l0)+4)
j=bq<<1+l1-4
k=bq+l1-2
br=b
ab:cl=int32(*_u8(a,uint32(k)))
if cl==int32(uint32(q)>>8){goto ac
}
ad:S=255
ae: *_u8(a,uint32(j+2))=uint8(S)
*_u8(a,uint32(j+3))=uint8(S)
T=1
cn=int32(*_u8(a,uint32(k+T)))
*_u8(a,uint32(j+T))=uint8(cn)
co=int32(*_u8(a,uint32(k)))
*_u8(a,uint32(j))=uint8(co)
bs=br-T
if bs!=0{j=j-4
k=k-2
br=bs
goto ab
}
goto b
o:if b==0{goto b
}
bb=l1+b
bc=1
bd=l1+b<<(uint(bc)%32)
if b!=bc{goto af
}
R=bd
bm=bb
ag:bn=1
bo=bm-bn
cj=int32(*_u8(a,uint32(bo)))
if cj!=q&255{goto ah
}
bp=0
ai: *_u8(a,uint32(R-bn))=uint8(bp)
ck=int32(*_u8(a,uint32(bo)))
*_u8(a,uint32(R-2))=uint8(ck)
goto b
af:be=q&255
bf=b& -2
r=bd
P=bb
aj:bg=1
bh=P-bg
cf=int32(*_u8(a,uint32(bh)))
if cf!=be{goto ak
}
bi=0
al: *_u8(a,uint32(r-bg))=uint8(bi)
bj=2
cg=int32(*_u8(a,uint32(bh)))
*_u8(a,uint32(r-bj))=uint8(cg)
x=P-bj
ch=int32(*_u8(a,uint32(x)))
if ch!=be{goto am
}
bk=0
an: *_u8(a,uint32(r-3))=uint8(bk)
Q=r-4
ci=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(Q))=uint8(ci)
bl=bf-2
if bl!=0{bf=bl
r=Q
P=x
goto aj
}
if b&1==0{goto b
}
R=Q
bm=x
goto ag
ak:bi= -1
goto al
am:bk= -1
goto an
ah:bp= -1
goto ai
ac:cm=int32(*_u8(a,uint32(k+1)))
if cm==q&255{S=0
goto ae
}
goto ad
q:y=int32(uint32(U)>>3)*b
goto f
}
func Fn30280(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,bN,bO,bP,b,L,N,i,l,n,O,P,d,g,Q,R int32
var S,T,U,e,v,h,j,o,f,bQ,V,W,X,Y,Z,k int32
var w,aa,ab,x,ac,ad,ae,bR,bS,af,bT,ag,bU,ah,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,ai int32
var y,aj,cc,z,ak,cd,al,ce,am,an,ao,ap,aq,cf,ar,as int32
var at,au,cg,A,B,C,av,aw,ax,ay,ch,az,aA,aB,aC,aD int32
var D,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
var a9,ci,ba,cj,bb,ck,bc,cl,bd,cm,be,cn,bf,co,bg,cp int32
var bh,cq,bi,cr,bj,cs,bk,ct,bl,cu,bm,cv,E,p,q,bn int32
var bo,bp,F,r,cw,bq,cx,cy,G,cz,cA,cB,br,cC,cD,bs int32
var bt,bu,H,bv,cE,cF,I,bw,bx,by,s,t,bz,bA,cG,J int32
var bB,bC,bD,cH,bE,cI,bF,bG,cJ,bH,K,bI,bJ,bK,cK,bL int32
var bM,cL int32
var u,cM,cN int64
_=bQ
c=0
bN=m.G0
bO=m.G4
if bN-bO<65536{goto d
}
bP=m.G0
b=bP-3312
m.G0=b
u=0
*_i64(a,uint32(b)+3264)=u
*_i64(a,uint32(b)+3272)=u
*_i64(a,uint32(b)+3280)=u
*_i64(a,uint32(b)+3288)=u
L=0
*_u16(a,uint32(b)+3296)=uint16(L)
N=1028
base.MemoryFill(m,b+2080,L,N)
base.MemoryFill(m,b,int32(255),N)
*_i32(a,uint32(l2)+1024)=1
i=c
l=l2
n=c
e:O= *_i32(a,uint32(l))
if O!=0{goto f
}
d=n
g:if i==256{goto h
}
aA= *_i32(a,uint32(l+4))
if aA!=0{goto i
}
aD=d
j:i=i+2
l=l+8
n=aD
goto e
d:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(b)+3124)=0
*_i32(a,uint32(b)+3128)=D
aU=D+aT
*_i32(a,uint32(b)+3132)=aU
aV=aU+aS
*_i32(a,uint32(b)+3136)=aV
aW=aV+aR
*_i32(a,uint32(b)+3140)=aW
aX=aW+aQ
*_i32(a,uint32(b)+3144)=aX
aY=aX+aP
*_i32(a,uint32(b)+3148)=aY
aZ=aY+aO
*_i32(a,uint32(b)+3152)=aZ
a0=aZ+aN
*_i32(a,uint32(b)+3156)=a0
a1=a0+aM
*_i32(a,uint32(b)+3160)=a1
a2=a1+aL
*_i32(a,uint32(b)+3164)=a2
a3=a2+aK
*_i32(a,uint32(b)+3168)=a3
a4=a3+aJ
*_i32(a,uint32(b)+3172)=a4
a5=a4+aI
*_i32(a,uint32(b)+3176)=a5
a6=a5+aH
*_i32(a,uint32(b)+3180)=a6
a7=a6+aG
*_i32(a,uint32(b)+3184)=a7
a8=a7+aF
*_i32(a,uint32(b)+3188)=a8
a9=a8+aE
*_i32(a,uint32(b)+3192)=a9
ci=int32(*_u8(a,uint32(b)+3282))
ba=a9+ci
*_i32(a,uint32(b)+3196)=ba
cj=int32(*_u8(a,uint32(b)+3283))
bb=ba+cj
*_i32(a,uint32(b)+3200)=bb
ck=int32(*_u8(a,uint32(b)+3284))
bc=bb+ck
*_i32(a,uint32(b)+3204)=bc
cl=int32(*_u8(a,uint32(b)+3285))
bd=bc+cl
*_i32(a,uint32(b)+3208)=bd
cm=int32(*_u8(a,uint32(b)+3286))
be=bd+cm
*_i32(a,uint32(b)+3212)=be
cn=int32(*_u8(a,uint32(b)+3287))
bf=be+cn
*_i32(a,uint32(b)+3216)=bf
co=int32(*_u8(a,uint32(b)+3288))
bg=bf+co
*_i32(a,uint32(b)+3220)=bg
cp=int32(*_u8(a,uint32(b)+3289))
bh=bg+cp
*_i32(a,uint32(b)+3224)=bh
cq=int32(*_u8(a,uint32(b)+3290))
bi=bh+cq
*_i32(a,uint32(b)+3228)=bi
cr=int32(*_u8(a,uint32(b)+3291))
bj=bi+cr
*_i32(a,uint32(b)+3232)=bj
cs=int32(*_u8(a,uint32(b)+3292))
bk=bj+cs
*_i32(a,uint32(b)+3236)=bk
ct=int32(*_u8(a,uint32(b)+3293))
bl=bk+ct
*_i32(a,uint32(b)+3240)=bl
cu=int32(*_u8(a,uint32(b)+3294))
bm=bl+cu
*_i32(a,uint32(b)+3244)=bm
cv=int32(*_u8(a,uint32(b)+3295))
*_i32(a,uint32(b)+3248)=bm+cv
E=b+3296
p=32
l:q=b+3264+p
bn=int32(*_u8(a,uint32(q)))
if bn!=0{goto m
}
n:bt=1
if 17<uint32(p){E=E-bt
p=p-bt
goto l
}
bu=b+3281
o:H=bu-1
bv=int32(*_u8(a,uint32(H)))
if bv==0{bu=H
goto o
}
cE=bv-1
*_u8(a,uint32(H))=uint8(cE)
cM= *_i64(a,uint32(b)+3264)
*_i64(a,uint32(l1))=cM
cN= *_i64(a,uint32(b)+3272)
*_i64(a,uint32(l1)+8)=cN
cF=int32(*_u8(a,uint32(b)+3280))
*_u8(a,uint32(l1)+16)=uint8(cF)
if d<2{goto a
}
I=l1+17
bw=0
if d!=2{goto p
}
bI=bw
q:bJ=2
bK=bI<<(uint(bJ)%32)
cK= *_i32(a,uint32(bK+(b+2080)))
bL=b+3120+cK<<(uint(bJ)%32)
bM= *_i32(a,uint32(bL))
cL= *_i32(a,uint32(b+1040+bK))
*_u8(a,uint32(I+bM))=uint8(cL)
*_i32(a,uint32(bL))=bM+1
a: *_i32(a,uint32(l1)+276)=0
m.G0=b+3312
return
f:P=n<<2
*_i32(a,uint32(l2+P))=O
*_i32(a,uint32(b+1040+P))=i
d=n+1
goto g
b:goto k
h:g=0
if d<=g{D=g
aE=g
aF=g
aG=g
aH=c
aI=c
aJ=c
aK=c
aL=c
aM=c
aN=c
aO=c
aP=c
aQ=c
aR=c
aS=c
aT=c
goto b
}
Q=1000000000
R=Q
S= -1
T=g
U=Q
r:e=R
v=S
h=T
j= -1
o=U
c:f= *_i32(a,uint32(l2+h<<2))
if f<=o{goto s
}
Z=e
k=v
w=j
aa=o
t:ab=h+1
if ab!=d{e=Z
v=k
h=ab
j=w
o=aa
goto c
}
if k<0{goto u
}
ai=2
y=w<<(uint(ai)%32)
aj=l2+y
cc= *_i32(a,uint32(aj))
z=k<<(uint(ai)%32)
ak=l2+z
cd= *_i32(a,uint32(ak))
*_i32(a,uint32(aj))=cc+cd
al=b+2080+y
ce= *_i32(a,uint32(al))
*_i32(a,uint32(al))=ce+1
*_i32(a,uint32(ak))=1000000001
am=y+b
an= *_i32(a,uint32(am))
if 0<=an{goto v
}
at=am
w: *_i32(a,uint32(at))=k
au=b+2080+z
cg= *_i32(a,uint32(au))
*_i32(a,uint32(au))=cg+1
A=0
B=1000000000
C= -1
av= *_i32(a,uint32(b+z))
if av<A{e=B
v=C
h=A
j=C
o=B
goto c
}
aw=av
x:ax=aw<<2
ay=ax+(b+2080)
ch= *_i32(a,uint32(ay))
*_i32(a,uint32(ay))=ch+1
az= *_i32(a,uint32(ax+b))
if 0<=az{aw=az
goto x
}
R=1000000000
S=C
T=A
U=B
goto r
s:bQ=base.B2i32(e<f)
if e<f{goto y
}
V=e
z:if e<f{goto A
}
W=j
B:if e<f{goto C
}
X=h
D:if f<e{goto E
}
Y=e
F:Z=Y
k=W
w=X
aa=V
goto t
y:V=f
goto z
A:W=h
goto B
C:X=j
goto D
E:Y=f
goto F
u:x=b+2080
ac=d
G:ad= *_i32(a,uint32(x))
if 33<=ad{goto H
}
I:af=b+3264+ad
bT=int32(*_u8(a,uint32(af)))
ag=1
bU=bT+ag
*_u8(a,uint32(af))=uint8(bU)
ah=ac-ag
if ah!=0{x=x+4
ac=ah
goto G
}
bV=int32(*_u8(a,uint32(b)+3281))
bW=int32(*_u8(a,uint32(b)+3280))
bX=int32(*_u8(a,uint32(b)+3279))
bY=int32(*_u8(a,uint32(b)+3278))
bZ=int32(*_u8(a,uint32(b)+3277))
b0=int32(*_u8(a,uint32(b)+3276))
b1=int32(*_u8(a,uint32(b)+3275))
b2=int32(*_u8(a,uint32(b)+3274))
b3=int32(*_u8(a,uint32(b)+3273))
b4=int32(*_u8(a,uint32(b)+3272))
b5=int32(*_u8(a,uint32(b)+3271))
b6=int32(*_u8(a,uint32(b)+3270))
b7=int32(*_u8(a,uint32(b)+3269))
b8=int32(*_u8(a,uint32(b)+3268))
b9=int32(*_u8(a,uint32(b)+3267))
ca=int32(*_u8(a,uint32(b)+3266))
cb=int32(*_u8(a,uint32(b)+3265))
D=cb
aE=bV
aF=bW
aG=bX
aH=bY
aI=bZ
aJ=b0
aK=b1
aL=b2
aM=b3
aN=b4
aO=b5
aP=b6
aQ=b7
aR=b8
aS=b9
aT=ca
goto b
H:ae= *_i32(a,uint32(l0))
*_i32(a,uint32(ae)+20)=39
bR= *_i32(a,uint32(ae))
m.T0[bR].(func(*base.Module,int32))(m,l0)
a=m.M
bS=m.ExcPending
if bS==0{goto I
}
return
v:ao=an
J:ap=ao<<2
aq=ap+(b+2080)
cf= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=cf+1
ar=ap+b
as= *_i32(a,uint32(ar))
if 0<=as{ao=as
goto J
}
at=ar
goto w
i:aB=d<<2
*_i32(a,uint32(l2+aB))=aA
aC=1
*_i32(a,uint32(b+1040+aB))=i+aC
aD=d+aC
goto j
m:bo=q-1
bp=bn
K:F=E
L:r=F-1
cw=int32(*_u8(a,uint32(F-2)))
if cw==0{F=r
goto L
}
bq=2
cx=bp-bq
*_u8(a,uint32(q))=uint8(cx)
cy=int32(*_u8(a,uint32(bo)))
G=1
cz=cy+G
*_u8(a,uint32(bo))=uint8(cz)
cA=int32(*_u8(a,uint32(r)))
cB=cA+bq
*_u8(a,uint32(r))=uint8(cB)
br=r-G
cC=int32(*_u8(a,uint32(br)))
cD=cC-G
*_u8(a,uint32(br))=uint8(cD)
bs=int32(*_u8(a,uint32(q)))
if bs!=0{bp=bs
goto K
}
goto n
p:bx=1
by=d-bx
s=b+1040
t=b+2080
bz=bw
M:bA=b+3120
cG= *_i32(a,uint32(t))
J=2
bB=bA+cG<<(uint(J)%32)
bC= *_i32(a,uint32(bB))
bD=1
*_i32(a,uint32(bB))=bC+bD
cH= *_i32(a,uint32(s))
*_u8(a,uint32(bC+I))=uint8(cH)
bE=4
cI= *_i32(a,uint32(t+bE))
bF=bA+cI<<(uint(J)%32)
bG= *_i32(a,uint32(bF))
*_i32(a,uint32(bF))=bG+bD
cJ= *_i32(a,uint32(s+bE))
*_u8(a,uint32(bG+I))=uint8(cJ)
bH=8
K=bz+J
if by&-2!=K{s=s+bH
t=t+bH
bz=K
goto M
}
if by&bx==0{goto a
}
bI=K
goto q
}
func Fn31515(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dh,b,e,di,f,dj,k,r,aB,dk,dl,aC,ac,E,dm,dn int32
var bR,aD,do,aE,aF,dp,bS,bT,dq,dr,ds,aG,bU,bV,dt,aH int32
var aI,ad,aJ,du,aK,dv,dw,g,dx,l,s,aL,dy,dz,aM,ae int32
var F,dA,dB,bW,aN,dC,aO,aP,dD,bX,bY,dE,dF,dG,aQ,bZ int32
var b0,dH,b1,dI,b2,b3,b4,aR,aS,c,aT,aU,b5,aV,b6,aW int32
var dJ,dK,b7,aX,G,dL,H,b8,dM,aY,aZ,a0,h,b9,d,a1 int32
var dN,dO,dP,dQ,dR,dS,dT,dU,dV,ca,t,dW,dX,cb,af,ag int32
var ah,cc,a2,dY,ai,cd,aj,u,o,I,a3,a4,ce,ak,al,cf int32
var am,an,ao,cg,ch,a5,ci,i,cj,v,dZ,ck,J,ap,cl,a6 int32
var d0,aq,cm,ar,w,p,K,a7,a8,cn,as,at,co,au,av,aw int32
var cp,cq,a9,cr,L,cs,ba,bb,n,d1,ax,ct,cu,cv,cw,cx int32
var cy,N,cz,d2,bc,d3,cA,d4,ay,cB,cC,cD,cE,cF,x,cG int32
var cH,bd,O,d5,P,cI,d6,be,bf,bg,bh,d7,cJ,cK,bi,Q int32
var d8,R,cL,d9,bj,bk,bl,bm,ea,cM,cN,bn,S,eb,T,cO int32
var ec,bo,bp,bq,br,ed,cP,cQ,bs,U,ee,V,cR,ef,bt,bu int32
var bv,bw,eg,cS,bx,by,W,eh,X,cT,ei,bz,bA,bB,az,ej int32
var bC,bD,cU,y,ek,cV,bE,cW,z,cX,cY,cZ,c0,c1,c2,bF int32
var q,bG,bH,Y,el,Z,c3,em,bI,bJ,bK,A,en,eo,bL,c4 int32
var B,C,ep,eq,c5,bM,aa,er,ab,c6,es,bN,bO,bP,c7,D int32
var bQ,c8,aA,c9,da,db,dc,dd,de,et,df,dg,j int32
dh=m.G0
b=dh-32
m.G0=b
e=b+20
di=m.G0
f=di-16
m.G0=f
*_i64(a,uint32(e))=0
*_i32(a,uint32(e)+8)=0
dj= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,dj)
a=m.M
k= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=k
r= *_i32(a,uint32(l0)+8)
if uint32(k)<uint32(r){goto X
}
Y:m.G0=f+16
aH= *_i32(a,uint32(b)+28)
if aH==0{goto Z
}
aI= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=aI
ad= *_i32(a,uint32(b)+24)
aJ= *_i32(a,uint32(l1)+12)
if aJ==7{goto aa
}
b2=3
if aH!=b2{goto ab
}
if l3!=0{b3=aJ
b4=l3
goto x
}
j=b2
b:m.G0=b+32
return j
X:aB=int32(*_u8(a,uint32(k)))
if aB!=123{goto ac
}
*_i32(a,uint32(e))=k
*_i32(a,uint32(e)+8)=3
dl=Fn31502(m,f+12,r)
a=m.M
if dl==0{goto y
}
j:dr= *_i32(a,uint32(e)+4)
bU=dr
ad:if bU!=0{goto z
}
bV=0
*_i32(a,uint32(e)+8)=bV
*_i32(a,uint32(e))=bV
z:dt= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l0))=dt
goto Y
A: *_i32(a,uint32(e)+4)=aG
bU=aG
goto ad
y:ds= *_i32(a,uint32(f)+12)
aG=ds
goto A
ae: *_i32(a,uint32(e))=k
dp=int32(*_u8(a,uint32(k)))
if dp==47{goto af
}
bS=1
ag: *_i32(a,uint32(e)+8)=bS
Fn31501(m,l0)
a=m.M
bT= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+12)=bT
dq= *_i32(a,uint32(l0)+12)
if dq==0{aG=bT
goto A
}
goto j
ah: *_i32(a,uint32(e))=k
*_i32(a,uint32(e)+8)=3
*_i32(a,uint32(l0))=k+1
Fn31500(m,l0,r)
a=m.M
aC= *_i32(a,uint32(l0))
if uint32(r)<=uint32(aC){aF=aC
goto B
}
ac=aC
E=1
ai:dm= *_i32(a,uint32(l0)+12)
if dm!=0{aF=ac
goto B
}
dn=int32(*_u8(a,uint32(ac)))
switch dn-91{case 0:goto aj
default:aD=E
case 2:goto ak
}
C:Fn31501(m,l0)
a=m.M
do= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,do)
a=m.M
aE= *_i32(a,uint32(l0))
if uint32(aE)<uint32(r){ac=aE
E=aD
goto ai
}
aF=aE
B: *_i32(a,uint32(f)+12)=aF
goto j
ac:if aB==91{goto ah
}
if aB!=40{goto ae
}
*_i32(a,uint32(e))=k
*_i32(a,uint32(e)+8)=2
dk=Fn31503(m,f+12,r)
a=m.M
if dk!=0{goto j
}
goto y
aj:aD=E+1
goto C
ak:if!(1<E){bR=ac+1
*_i32(a,uint32(e)+4)=bR
*_i32(a,uint32(f)+12)=bR
goto z
}
aD=E-1
goto C
af:bS=4
goto ag
Z:j=3
goto b
k:b5=2
aV=l3<<(uint(b5)%32)
b6=aT
aW=aU
al:dJ= *_i32(a,uint32(l2+aW<<2))
dK= *_i32(a,uint32(l1)+20)
b7=b+16
aX= *_i32(a,uint32(b7))
if uint32(c)<=uint32(aX){a0=aX
goto D
}
G=aX
am:dL=int32(*_u8(a,uint32(G)))
switch dL{case 0,9,10,12,13,32:aY=G
goto l
default:a0=G
case 37:goto an
}
D: *_i32(a,uint32(b7))=a0
h=dJ+dK
b9=3
switch aS-1{case 0:goto ao
case 1:goto ap
case 2:goto aq
case 3:goto ar
case 4,5:goto as
case 6:goto at
case 7:goto au
default:j=b9
goto b
}
x:aR=1
*_i32(a,uint32(b)+16)=aI+aR
aS=b3
c=ad-aR
aT=b4
aU=aR
goto k
av:if l3==0{j=b1
goto b
}
b3=8
b4=1
goto x
aa:du= *_i32(a,uint32(l0)+8)
aK=1
*_i32(a,uint32(l0)+8)=ad-aK
dv= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aI+aK
dw=m.G0
g=dw-16
m.G0=g
*_i64(a,uint32(b))=0
*_i32(a,uint32(b)+8)=0
dx= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,dx)
a=m.M
l= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+12)=l
s= *_i32(a,uint32(l0)+8)
if uint32(l)<uint32(s){goto aw
}
ax:m.G0=g+16
*_i32(a,uint32(l0)+8)=du
*_i32(a,uint32(l0))=dv
b1=3
dI= *_i32(a,uint32(b)+8)
if dI==b1{goto av
}
aS=7
c=ad
aT=aK
aU=0
goto k
aw:aL=int32(*_u8(a,uint32(l)))
if aL!=123{goto ay
}
*_i32(a,uint32(b))=l
*_i32(a,uint32(b)+8)=3
dz=Fn31502(m,g+12,s)
a=m.M
if dz==0{goto E
}
m:dF= *_i32(a,uint32(b)+4)
bZ=dF
az:if bZ!=0{goto F
}
b0=0
*_i32(a,uint32(b)+8)=b0
*_i32(a,uint32(b))=b0
F:dH= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l0))=dH
goto ax
G: *_i32(a,uint32(b)+4)=aQ
bZ=aQ
goto az
E:dG= *_i32(a,uint32(g)+12)
aQ=dG
goto G
aA: *_i32(a,uint32(b))=l
dD=int32(*_u8(a,uint32(l)))
if dD==47{goto aB
}
bX=1
aC: *_i32(a,uint32(b)+8)=bX
Fn31501(m,l0)
a=m.M
bY= *_i32(a,uint32(l0))
*_i32(a,uint32(g)+12)=bY
dE= *_i32(a,uint32(l0)+12)
if dE==0{aQ=bY
goto G
}
goto m
aD: *_i32(a,uint32(b))=l
*_i32(a,uint32(b)+8)=3
*_i32(a,uint32(l0))=l+1
Fn31500(m,l0,s)
a=m.M
aM= *_i32(a,uint32(l0))
if uint32(s)<=uint32(aM){aP=aM
goto H
}
ae=aM
F=1
aE:dA= *_i32(a,uint32(l0)+12)
if dA!=0{aP=ae
goto H
}
dB=int32(*_u8(a,uint32(ae)))
switch dB-91{case 0:goto aF
default:aN=F
case 2:goto aG
}
I:Fn31501(m,l0)
a=m.M
dC= *_i32(a,uint32(l0)+8)
Fn31500(m,l0,dC)
a=m.M
aO= *_i32(a,uint32(l0))
if uint32(aO)<uint32(s){ae=aO
F=aN
goto aE
}
aP=aO
H: *_i32(a,uint32(g)+12)=aP
goto m
ay:if aL==91{goto aD
}
if aL!=40{goto aA
}
*_i32(a,uint32(b))=l
*_i32(a,uint32(b)+8)=2
dy=Fn31503(m,g+12,s)
a=m.M
if dy!=0{goto m
}
goto E
aF:aN=F+1
goto I
aG:if!(1<F){bW=ae+1
*_i32(a,uint32(b)+4)=bW
*_i32(a,uint32(g)+12)=bW
goto F
}
aN=F-1
goto I
aB:bX=4
goto aC
ab:aS=aJ
c=ad
aT=1
aU=0
goto k
aH:j=0
goto b
aI:a0=aZ
goto D
l:aZ=aY+1
if uint32(aZ)<uint32(c){G=aZ
goto am
}
goto aI
an:H=G+1
b8=37
aJ:switch b8-10{case 0,3:goto aK
default:}
if c!=H{goto aL
}
aY=c
goto l
aK:aY=H-1
goto l
aL:dM=int32(*_u8(a,uint32(H)))
H=H+1
b8=dM
goto aJ
c:df=1
dg=b6-df
if dg!=0{b6=dg
aW=aW+df
goto al
}
goto aH
au:bD= *_i32(a,uint32(l0)+16)
cU=0
y=Fn30786(m,bD,4,cU,aV,cU,b+12)
a=m.M
ek=m.ExcPending
if ek!=0{goto g
}
cV= *_i32(a,uint32(b)+12)
if cV!=0{j=cV
goto b
}
bE=y
cW=0
aM:z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b))=z
if uint32(c)<=uint32(z){goto aN
}
cX=int32(*_u8(a,uint32(z)))
if cX==91{goto aO
}
if cX!=123{goto aP
}
cY=125
aQ:cZ=z+1
*_i32(a,uint32(b))=cZ
c0=cZ
c1=cY
c2=0
aR:bF=c0
q=0
bG=bE
aS:if uint32(c)<=uint32(bF){B=bF
C=q
goto e
}
bH= *_i32(a,uint32(b))
if uint32(c)<=uint32(bH){bK=bH
goto J
}
Y=bH
aT:el=int32(*_u8(a,uint32(Y)))
switch el{case 0,9,10,12,13,32:bI=Y
goto n
default:bK=Y
case 37:goto aU
}
J: *_i32(a,uint32(b))=bK
A= *_i32(a,uint32(b))
if uint32(c)<=uint32(A){goto aV
}
en=int32(*_u8(a,uint32(A)))
if en==c1{goto aW
}
if y==0{goto K
}
if q<l3{goto K
}
B=A
C=q
e: *_i32(a,uint32(b)+16)=B
if uint32(l3)<=uint32(C){goto aX
}
aY: *_i32(a,uint32(b)+12)=3
Fn30730(m,bD,y)
a=m.M
ep=m.ExcPending
if ep!=0{goto g
}
eq= *_i32(a,uint32(b)+12)
j=eq
goto b
at:ay= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b))=ay
if uint32(c)<=uint32(ay){goto a
}
cB=int32(*_u8(a,uint32(ay)))
if cB==91{goto aZ
}
if cB!=123{goto a0
}
cD=125
a1:cE=1
cF=ay+cE
*_i32(a,uint32(b))=cF
x=cD
cG=base.B2i32(uint32(cF)<uint32(c))
cH=cE
a2:if cG==0{goto a
}
bd= *_i32(a,uint32(b))
if uint32(c)<=uint32(bd){bg=bd
goto L
}
O=bd
a3:d5=int32(*_u8(a,uint32(O)))
switch d5{case 0,9,10,12,13,32:be=O
goto o
default:bg=O
case 37:goto a4
}
L: *_i32(a,uint32(b))=bg
bh= *_i32(a,uint32(b))
if uint32(c)<=uint32(bh){goto a
}
d7=int32(*_u8(a,uint32(bh)))
if x==d7{goto a
}
cJ=Fn31508(m,b,c,0)
a=m.M
cK= *_i32(a,uint32(b))
if bh==cK{goto a
}
if cH&base.B2i32(uint32(cK)<uint32(c))==0{goto a
}
bi= *_i32(a,uint32(b))
if uint32(c)<=uint32(bi){bl=bi
goto M
}
Q=bi
a5:d8=int32(*_u8(a,uint32(Q)))
switch d8{case 0,9,10,12,13,32:bj=Q
goto p
default:bl=Q
case 37:goto a6
}
M: *_i32(a,uint32(b))=bl
bm= *_i32(a,uint32(b))
if uint32(c)<=uint32(bm){goto a
}
ea=int32(*_u8(a,uint32(bm)))
if x==ea{goto a
}
cM=Fn31508(m,b,c,0)
a=m.M
cN= *_i32(a,uint32(b))
if bm==cN{goto a
}
if uint32(c)<=uint32(cN){goto a
}
bn= *_i32(a,uint32(b))
if uint32(c)<=uint32(bn){bq=bn
goto N
}
S=bn
a7:eb=int32(*_u8(a,uint32(S)))
switch eb{case 0,9,10,12,13,32:bo=S
goto q
default:bq=S
case 37:goto a8
}
N: *_i32(a,uint32(b))=bq
br= *_i32(a,uint32(b))
if uint32(c)<=uint32(br){goto a
}
ed=int32(*_u8(a,uint32(br)))
if x==ed{goto a
}
cP=Fn31508(m,b,c,0)
a=m.M
cQ= *_i32(a,uint32(b))
if br==cQ{goto a
}
if uint32(c)<=uint32(cQ){goto a
}
bs= *_i32(a,uint32(b))
if uint32(c)<=uint32(bs){bv=bs
goto O
}
U=bs
a9:ee=int32(*_u8(a,uint32(U)))
switch ee{case 0,9,10,12,13,32:bt=U
goto r
default:bv=U
case 37:goto ba
}
O: *_i32(a,uint32(b))=bv
bw= *_i32(a,uint32(b))
if uint32(c)<=uint32(bw){goto a
}
eg=int32(*_u8(a,uint32(bw)))
if x==eg{goto a
}
cS=Fn31508(m,b,c,0)
a=m.M
bx= *_i32(a,uint32(b))
if bw==bx{goto a
}
if uint32(c)<=uint32(bx){bC=bx
goto P
}
by= *_i32(a,uint32(b))
if uint32(c)<=uint32(by){bB=by
goto Q
}
W=by
bb:eh=int32(*_u8(a,uint32(W)))
switch eh{case 0,9,10,12,13,32:bz=W
goto s
default:bB=W
case 37:goto bc
}
Q: *_i32(a,uint32(b))=bB
az= *_i32(a,uint32(b))
if uint32(c)<=uint32(az){bC=az
goto P
}
ej=int32(*_u8(a,uint32(az)))
bC=az+base.B2i32(x==ej)
P: *_i32(a,uint32(b)+16)=bC
*_i32(a,uint32(h))=(cJ+cJ>>31+32768)& -65536
*_i32(a,uint32(h)+4)=(cM+cM>>31+32768)& -65536
*_i32(a,uint32(h)+8)=(cP+cP>>31+32768)& -65536
*_i32(a,uint32(h)+12)=(cS+cS>>31+32768)& -65536
goto c
as:ax= *_i32(a,uint32(b)+16)
if uint32(c)<=uint32(ax){goto c
}
ct=c-ax
cu= *_i32(a,uint32(l0)+16)
switch aH-b5{case 0:goto bd
default:j=b9
goto b
case 2:goto be
}
d:d1=int32(*_u8(a,uint32(l1)+24))
switch d1-1{case 0:goto bf
case 1:goto bg
default:}
*_i32(a,uint32(h))=n
goto c
ap:cb= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b))=cb
af=10
ag=0
ah= *_i32(a,uint32(b))
if uint32(c)<=uint32(ah){i=ag
goto t
}
cc=int32(*_u8(a,uint32(ah)))
switch cc-43{case 0,2:goto bh
default:ai=ah
cd=1
}
bi:aj=base.I32_div_u_s(int32(2147483647),af)
if uint32(c)<=uint32(ai){goto bj
}
u=ai
o=ag
I=0
bk:a3=int32(*_u8(a,uint32(u)))
switch a3{case 0,9,10,12,13,32:am=u
an=o
ao=I
goto u
default:}
if base.I32_extend8_s(a3)<0{am=u
an=o
ao=I
goto u
}
a4=int32(*_i8(a,uint32(a3)+uint32(_consts[68])))
if uint32(af)<=uint32(a4){am=u
an=o
ao=I
goto u
}
ce=1
if aj<o{ak=ce
al=o
goto R
}
if o==aj{goto bl
}
bm:ak=I
al=af*o+a4
R:cf=u+1
if cf!=c{u=cf
o=al
I=ak
goto bk
}
am=c
an=al
ao=ak
u:if ao&255!=0{goto bn
}
cg=an
bo:ch=am
a5=cg
bp: *_i32(a,uint32(b))=ch
if cd!=0{goto bq
}
ci=0-a5
br:i=ci
t:cj=0
v= *_i32(a,uint32(b))
if cb==v{n=cj
goto d
}
if uint32(c)<=uint32(v){ba=v
bb=i
goto S
}
dZ=int32(*_u8(a,uint32(v)))
if dZ!=35{ba=v
bb=i
goto S
}
ck=v+1
*_i32(a,uint32(b))=ck
J=0
if uint32(i-37)<4294967261{L=J
goto h
}
ap= *_i32(a,uint32(b))
if uint32(c)<=uint32(ap){L=J
goto h
}
cl=int32(*_u8(a,uint32(ap)))
switch cl-43{case 0,2:goto bs
default:aq=ap
cm=1
}
bt:ar=base.I32_div_u_s(int32(2147483647),i)
if uint32(c)<=uint32(aq){goto bu
}
w=aq
p=J
K=0
bv:a7=int32(*_u8(a,uint32(w)))
switch a7{case 0,9,10,12,13,32:au=w
av=p
aw=K
goto v
default:}
if base.I32_extend8_s(a7)<0{au=w
av=p
aw=K
goto v
}
a8=int32(*_i8(a,uint32(a7)+uint32(_consts[68])))
if uint32(i)<=uint32(a8){au=w
av=p
aw=K
goto v
}
cn=1
if ar<p{as=cn
at=p
goto T
}
if p==ar{goto bw
}
bx:as=K
at=i*p+a8
T:co=w+1
if co!=c{w=co
p=at
K=as
goto bv
}
au=c
av=at
aw=as
v:if aw&255!=0{goto by
}
cp=av
bz:cq=au
a9=cp
bA: *_i32(a,uint32(b))=cq
if cm!=0{goto bB
}
cr=0-a9
bC:L=cr
h:cs= *_i32(a,uint32(b))
if ck==cs{n=cj
goto d
}
ba=cs
bb=L
S: *_i32(a,uint32(b)+16)=ba
n=bb
goto d
ar:dX=Fn31508(m,b+16,c,3)
a=m.M
n=dX
goto d
aq:dW=Fn31508(m,b+16,c,0)
a=m.M
n=dW
goto d
ao:d= *_i32(a,uint32(b)+16)
a1=d+3
if uint32(c)<=uint32(a1){goto i
}
dN=int32(*_u8(a,uint32(d)))
if dN!=116{goto i
}
dO=int32(*_u8(a,uint32(d)+1))
if dO!=114{goto i
}
dP=int32(*_u8(a,uint32(d)+2))
if dP!=117{goto i
}
dQ=int32(*_u8(a,uint32(a1)))
if dQ==101{*_i32(a,uint32(b)+16)=d+5
n=1
goto d
}
i:if uint32(c)<=uint32(d+4){t=d
goto f
}
dR=int32(*_u8(a,uint32(d)))
if dR!=102{t=d
goto f
}
dS=int32(*_u8(a,uint32(d)+1))
if dS!=97{t=d
goto f
}
dT=int32(*_u8(a,uint32(d)+2))
if dT!=108{t=d
goto f
}
dU=int32(*_u8(a,uint32(a1)))
if dU!=115{t=d
goto f
}
dV=int32(*_u8(a,uint32(d)+4))
if dV==101{goto bD
}
ca=0
bE:t=d+ca
f: *_i32(a,uint32(b)+16)=t
n=0
goto d
bD:ca=6
goto bE
bh:a2=ah+1
if a2==c{i=ag
goto t
}
dY=int32(*_u8(a,uint32(a2)))
switch dY-43{case 0,2:i=ag
goto t
default:ai=a2
cd=base.B2i32(cc!=45)
goto bi
}
bj:ch=ai
a5=0
goto bp
bl:if af*aj^2147483647<a4{ak=ce
al=aj
goto R
}
goto bm
bn:cg=2147483647
goto bo
bq:ci=a5
goto br
bs:a6=ap+1
if a6==c{L=J
goto h
}
d0=int32(*_u8(a,uint32(a6)))
switch d0-43{case 0,2:L=J
goto h
default:aq=a6
cm=base.B2i32(cl!=45)
goto bt
}
bu:cq=aq
a9=0
goto bA
bw:if i*ar^2147483647<a8{as=cn
at=ar
goto T
}
goto bx
by:cp=2147483647
goto bz
bB:cr=a9
goto bC
bg: *_u16(a,uint32(h))=uint16(n)
goto c
bf: *_u8(a,uint32(h))=uint8(n)
goto c
U:cz= *_i32(a,uint32(h))
if cz!=0{goto bF
}
bG:bc=Fn30775(m,cu,N+1,b+12)
a=m.M
d3=m.ExcPending
if d3!=0{goto g
}
cA= *_i32(a,uint32(b)+12)
if cA!=0{j=cA
goto b
}
if N!=0{goto bH
}
bI:d4=0
*_u8(a,uint32(N+bc))=uint8(d4)
*_i32(a,uint32(h))=bc
goto c
bd:cx=ax+1
*_i32(a,uint32(b)+16)=cx
cy=cx
N=ct-2
goto U
be:cv=1
cw=ax+cv
*_i32(a,uint32(b)+16)=cw
cy=cw
N=ct-cv
goto U
bF:Fn30730(m,cu,cz)
a=m.M
d2=m.ExcPending
if d2==0{*_i32(a,uint32(h))=0
goto bG
}
g:return 0
bH:base.MemoryCopy(m,bc,cy,N)
goto bI
a:j=3
goto b
aZ:cD=93
goto a1
a0:cC=0
x=cC
cG=1
cH=cC
goto a2
bJ:bg=bf
goto L
o:bf=be+1
if uint32(bf)<uint32(c){O=bf
goto a3
}
goto bJ
a4:P=O+1
cI=37
bK:switch cI-10{case 0,3:goto bL
default:}
if c!=P{goto bM
}
be=c
goto o
bL:be=P-1
goto o
bM:d6=int32(*_u8(a,uint32(P)))
P=P+1
cI=d6
goto bK
bN:bl=bk
goto M
p:bk=bj+1
if uint32(bk)<uint32(c){Q=bk
goto a5
}
goto bN
a6:R=Q+1
cL=37
bO:switch cL-10{case 0,3:goto bP
default:}
if c!=R{goto bQ
}
bj=c
goto p
bP:bj=R-1
goto p
bQ:d9=int32(*_u8(a,uint32(R)))
R=R+1
cL=d9
goto bO
bR:bq=bp
goto N
q:bp=bo+1
if uint32(bp)<uint32(c){S=bp
goto a7
}
goto bR
a8:T=S+1
cO=37
bS:switch cO-10{case 0,3:goto bT
default:}
if c!=T{goto bU
}
bo=c
goto q
bT:bo=T-1
goto q
bU:ec=int32(*_u8(a,uint32(T)))
T=T+1
cO=ec
goto bS
bV:bv=bu
goto O
r:bu=bt+1
if uint32(bu)<uint32(c){U=bu
goto a9
}
goto bV
ba:V=U+1
cR=37
bW:switch cR-10{case 0,3:goto bX
default:}
if c!=V{goto bY
}
bt=c
goto r
bX:bt=V-1
goto r
bY:ef=int32(*_u8(a,uint32(V)))
V=V+1
cR=ef
goto bW
bZ:bB=bA
goto Q
s:bA=bz+1
if uint32(bA)<uint32(c){W=bA
goto bb
}
goto bZ
bc:X=W+1
cT=37
b0:switch cT-10{case 0,3:goto b1
default:}
if c!=X{goto b2
}
bz=c
goto s
b1:bz=X-1
goto s
b2:ei=int32(*_u8(a,uint32(X)))
X=X+1
cT=ei
goto b0
b3:if l3!=0{goto b4
}
V:Fn30730(m,bD,y)
a=m.M
et=m.ExcPending
if et!=0{goto g
}
goto c
aX:c5=b+16
bM= *_i32(a,uint32(c5))
if uint32(c)<=uint32(bM){bP=bM
goto W
}
aa=bM
b5:er=int32(*_u8(a,uint32(aa)))
switch er{case 0,9,10,12,13,32:bN=aa
goto w
default:bP=aa
case 37:goto b6
}
W: *_i32(a,uint32(c5))=bP
c7=cW+1
if c7!=4{bE=bE+aV
cW=c7
goto aM
}
goto b3
aN:B=z
C=0
goto e
aO:cY=93
goto aQ
aP:c0=z
c1=0
c2=1
goto aR
b7:B=bL
C=c4
goto e
b8:bK=bJ
goto J
n:bJ=bI+1
if uint32(bJ)<uint32(c){Y=bJ
goto aT
}
goto b8
aU:Z=Y+1
c3=37
b9:switch c3-10{case 0,3:goto ca
default:}
if c!=Z{goto cb
}
bI=c
goto n
ca:bI=Z-1
goto n
cb:em=int32(*_u8(a,uint32(Z)))
Z=Z+1
c3=em
goto b9
aV:B=A
C=q
goto e
aW:B=A+1
C=q
goto e
K:eo=Fn31508(m,b,c,0)
a=m.M
if y!=0{goto cc
}
cd:bL= *_i32(a,uint32(b))
if A==bL{goto aY
}
c4=q+1
if c2==0{bF=bL
q=c4
bG=bG+4
goto aS
}
goto b7
cc: *_i32(a,uint32(bG))=eo
goto cd
ce:bP=bO
goto W
w:bO=bN+1
if uint32(bO)<uint32(c){aa=bO
goto b5
}
goto ce
b6:ab=aa+1
c6=37
cf:switch c6-10{case 0,3:goto cg
default:}
if c!=ab{goto ch
}
bN=c
goto w
cg:bN=ab-1
goto w
ch:es=int32(*_u8(a,uint32(ab)))
ab=ab+1
c6=es
goto cf
b4:D=y
bQ=l2
c8=l3
ci:aA= *_i32(a,uint32(bQ))
c9= *_i32(a,uint32(D))
*_i32(a,uint32(aA))=(c9+c9>>31+32768)& -65536
da= *_i32(a,uint32(D+aV))
*_i32(a,uint32(aA)+4)=(da+da>>31+32768)& -65536
db= *_i32(a,uint32(D+l3<<3))
*_i32(a,uint32(aA)+8)=(db+db>>31+32768)& -65536
dc= *_i32(a,uint32(D+l3*12))
*_i32(a,uint32(aA)+12)=(dc+dc>>31+32768)& -65536
dd=4
de=c8-1
if de!=0{D=D+dd
bQ=bQ+dd
c8=de
goto ci
}
goto V
goto V
}
func Fn33848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bu,bv,bw,b,bx,by,bz,bA,bB,z,aH,bC,aI,A,aJ,ai int32
var bD,bE,O,bF,aK,aj,bG,bH,B,P,aL,ak,aM,bI,aN,bJ int32
var bK,aO,aP,aQ,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX,C,aR,bY,aS,D,aT,al,bZ,b0,Q,b1,aU,am,b2,b3 int32
var E,R,aV,an,aW,b4,aX,b5,b6,aY,aZ,j,F,b7,b8,b9 int32
var ca,cb,d,k,cc,S,cd,ce,cf,cg,ch,r,T,a0,ci,cj int32
var ck,cl,cm,cn,co,cp,cq,cr,e,l,cs,U,ct,cu,cv,cw int32
var cx,s,V,a1,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,f,n int32
var cI,W,cJ,cK,cL,cM,cN,t,X,a2,cO,cP,cQ,cR,cS,cT int32
var cU,cV,cW,cX,g,o,cY,Y,cZ,c0,c1,c2,c3,u,Z,a3 int32
var c4,c5,c6,c7,c8,c9,da,db,dc,dd,h,p,de,aa,df,dg int32
var dh,di,dj,v,ab,a4,dk,dl,dm,dn,do,G,ao,dp,a5,H int32
var a6,ap,dq,dr,ac,ds,aq,dt,du,I,ad,a7,ar,a8,dv,a9 int32
var dw,dx,ba,as,ae,dy,dz,dA,dB,bb,i,w,dC,x,at,dD int32
var bc,au,bd,be,dE,dF,dG,dH,dI,y,dJ,bf,dK,c,bg,J int32
var dL,dM,dN,dO,av,dP,dQ,dR,dS,aw,dT,dU,dV,dW,dX,dY int32
var bh,dZ,d0,ax,bi,d1,ay,bj,az,bk,d2,d3,d4,d5,aA,bl int32
var bm,d6,d7,d8,d9,ea,eb,ec,ed,ee,bn,ef,eg,eh,ei,ej int32
var ek,el,em,en,af,eo,ep,eq,er,es,et,eu,ev,ew,ex,K int32
var q,aB,ey,bo,L,bp,aC,ez,eA,ag,eB,aD,eC,eD,N,ah int32
var bq,aE,br,eE,bs,eF,eG,bt,aF int32
var aG,eH int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cj,cl,cz,cB,cP,cR,c5,c7,dl,dn,dZ,d2,eo,eq,es,eu
_=ew
bu=m.G0
bv=m.G4
if bu-bv<65536{goto G
}
bw=m.G0
b=bw-544
m.G0=b
bx= *_i32(a,uint32(l4))
if 0<bx{goto c
}
by=Fn37990(m,l1,8540675)
a=m.M
if by!=0{goto H
}
bz= *_i32(a,uint32(l2))
bA= *_i32(a,uint32(bz)+44)
m.T0[bA].(func(*base.Module,int32,int32,int32))(m,b+516,l2,l4)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
z=b+516
aH=0
bC= *_i32(a,uint32(z)+16)
if bC<=aH{aP=aH
goto I
}
aI= *_i32(a,uint32(z))
if aI!=0{goto J
}
O= *_i32(a,uint32(l2)+4)
bF= *_i32(a,uint32(z)+4)
aK=0
aj= *_i32(a,uint32(bF+aK))
if aK<=aj{goto K
}
bH= *_i32(a,uint32(O)+12)
B=O
P=bH+aj&2147483647
d: *_i32(a,uint32(b+512))=P
aL= *_i32(a,uint32(z)+8)
if aL!=0{goto L
}
bJ= *_i32(a,uint32(z)+12)
bK= *_i32(a,uint32(bJ+0))
aO=bK
M: *_i32(a,uint32(l2)+12)=aO
aP=1
I:if aP==0{goto c
}
aQ=0
N:bL= *_i32(a,uint32(l2))
bM= *_i32(a,uint32(bL)+44)
m.T0[bM].(func(*base.Module,int32,int32,int32))(m,b+488,l2,l4)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=2
*_u16(a,uint32(b)+424)=uint16(bO)
*_i32(a,uint32(b)+420)=26254004
Fn35503(m,b+420)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=2
*_u16(a,uint32(b)+360)=uint16(bQ)
*_i32(a,uint32(b)+356)=26254004
Fn35503(m,b+356)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=2
*_u16(a,uint32(b)+296)=uint16(bS)
*_i32(a,uint32(b)+292)=26254004
Fn35503(m,b+292)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=2
*_u16(a,uint32(b)+232)=uint16(bU)
*_i32(a,uint32(b)+228)=26254004
Fn35503(m,b+228)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=2
*_u16(a,uint32(b)+168)=uint16(bW)
*_i32(a,uint32(b)+164)=26254004
Fn35503(m,b+164)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
C=b+488
aR=0
bY= *_i32(a,uint32(C)+16)
if bY<=aR{aZ=aR
goto O
}
aS= *_i32(a,uint32(C))
if aS!=0{goto P
}
Q= *_i32(a,uint32(l2)+4)
b1= *_i32(a,uint32(C)+4)
aU=0
am= *_i32(a,uint32(b1+aU))
if aU<=am{goto Q
}
b3= *_i32(a,uint32(Q)+12)
E=Q
R=b3+am&2147483647
e: *_i32(a,uint32(b+484))=R
aV= *_i32(a,uint32(C)+8)
if aV!=0{goto R
}
b5= *_i32(a,uint32(C)+12)
b6= *_i32(a,uint32(b5+0))
aY=b6
S: *_i32(a,uint32(l2)+12)=aY
aZ=1
O:if aZ!=0{goto T
}
U:ae=0
dy= *_i32(a,uint32(l4))
if ae<dy{af=ae
goto f
}
dz=int32(*_u8(a,uint32(b)+424))
if dz&1==0{goto V
}
W: *_i32(a,uint32(l4))=2
af=ae
f:eo=Fn35521(m,b+164)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=Fn35521(m,b+228)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es=Fn35521(m,b+292)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu=Fn35521(m,b+356)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=Fn35521(m,b+420)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
if af==0{goto c
}
K=b+516
q=aQ+1
aB=0
if q<aB{aF=aB
goto o
}
ey= *_i32(a,uint32(K)+16)
if ey<=q{aF=aB
goto o
}
bo= *_i32(a,uint32(K))
if bo!=0{goto X
}
ag= *_i32(a,uint32(l2)+4)
eB= *_i32(a,uint32(K)+4)
aD= *_i32(a,uint32(eB+q<<2))
if 0<=aD{goto Y
}
eD= *_i32(a,uint32(ag)+12)
N=ag
ah=eD+aD&2147483647
g: *_i32(a,uint32(b+512))=ah
bq= *_i32(a,uint32(K)+8)
if bq!=0{goto Z
}
eF= *_i32(a,uint32(K)+12)
eG= *_i32(a,uint32(eF+q<<2))
bt=eG
aa: *_i32(a,uint32(l2)+12)=bt
aF=1
o:if aF!=0{aQ=q
goto N
}
c:m.G0=b+544
return
G:base.Wasm_trap_unreachable()
for{}
H: *_i32(a,uint32(l4))=1
goto c
a:return
J:A= *_i32(a,uint32(l2)+4)
aJ= *_i32(a,uint32(A)+20)
ai=int32(*_u16(a,uint32(aI+0)))
if!(ai<aJ){bE= *_i32(a,uint32(A)+12)
B=A
P=bE+ai-aJ
goto d
}
bD= *_i32(a,uint32(A)+4)
B=A
P=bD+ai
goto d
K:bG= *_i32(a,uint32(O)+4)
B=O
P=bG+aj
goto d
L:ak=int32(*_u16(a,uint32(aL+0)))
aM= *_i32(a,uint32(B)+32)
if aM<=ak{goto ab
}
aN=ak
ac:aO=aN|1610612736
goto M
ab:bI= *_i32(a,uint32(B)+28)
aN=bI+(ak-aM)
goto ac
P:D= *_i32(a,uint32(l2)+4)
aT= *_i32(a,uint32(D)+20)
al=int32(*_u16(a,uint32(aS+0)))
if!(al<aT){b0= *_i32(a,uint32(D)+12)
E=D
R=b0+al-aT
goto e
}
bZ= *_i32(a,uint32(D)+4)
E=D
R=bZ+al
goto e
Q:b2= *_i32(a,uint32(Q)+4)
E=Q
R=b2+am
goto e
R:an=int32(*_u16(a,uint32(aV+0)))
aW= *_i32(a,uint32(E)+32)
if aW<=an{goto ad
}
aX=an
ae:aY=aX|1610612736
goto S
ad:b4= *_i32(a,uint32(E)+28)
aX=b4+(an-aW)
goto ae
T:j=1
af:F= *_i32(a,uint32(b)+484)
b7=Fn37990(m,F,8514944)
a=m.M
if b7==0{goto ag
}
cn=Fn37990(m,F,8640250)
a=m.M
if cn==0{goto ah
}
cD=Fn37990(m,F,8507242)
a=m.M
if cD==0{goto ai
}
cT=Fn37990(m,F,8804365)
a=m.M
if cT==0{goto aj
}
c9=Fn37990(m,F,8566949)
a=m.M
if c9!=0{goto b
}
*_i32(a,uint32(b)+44)=0
da= *_i32(a,uint32(l2))
db= *_i32(a,uint32(da)+16)
dc=m.T0[db].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+44,l4)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(b)+540)=dc
h=b+100
p= *_i32(a,uint32(b)+44)
de=8
*_u16(a,uint32(h)+4)=uint16(de)
*_i32(a,uint32(h))=26254004
aa= *_i32(a,uint32(b+540))
if aa==0{goto ak
}
if p< -1{goto h
}
if 0&base.B2i32(p== -1)!=0{goto h
}
if p== -1{goto al
}
dg=int32(*_u16(a,uint32(aa+p<<1)))
if dg!=0{goto h
}
v=p
ab=8
p:if v<=1023{goto am
}
*_i32(a,uint32(h)+8)=v
a4=ab| -32
an: *_i32(a,uint32(h)+16)=aa
*_u16(a,uint32(h)+4)=uint16(a4)
*_i32(a,uint32(h)+12)=v+1
q:dk= *_i32(a,uint32(b)+540)
*_i32(a,uint32(b)+32)=dk
dl=Fn35529(m,b+164,h)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=Fn35521(m,h)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
b:G=b+488
ao=0
if j<ao{as=ao
goto r
}
dp= *_i32(a,uint32(G)+16)
if dp<=j{as=ao
goto r
}
a5= *_i32(a,uint32(G))
if a5!=0{goto ao
}
ac= *_i32(a,uint32(l2)+4)
ds= *_i32(a,uint32(G)+4)
aq= *_i32(a,uint32(ds+j<<2))
if 0<=aq{goto ap
}
du= *_i32(a,uint32(ac)+12)
I=ac
ad=du+aq&2147483647
i: *_i32(a,uint32(b+484))=ad
a7= *_i32(a,uint32(G)+8)
if a7!=0{goto aq
}
dw= *_i32(a,uint32(G)+12)
dx= *_i32(a,uint32(dw+j<<2))
ba=dx
ar: *_i32(a,uint32(l2)+12)=ba
as=1
r:if as!=0{j=j+1
goto af
}
goto U
ag: *_i32(a,uint32(b)+44)=0
b8= *_i32(a,uint32(l2))
b9= *_i32(a,uint32(b8)+16)
ca=m.T0[b9].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+44,l4)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
*_i32(a,uint32(b)+540)=ca
d=b+100
k= *_i32(a,uint32(b)+44)
cc=8
*_u16(a,uint32(d)+4)=uint16(cc)
*_i32(a,uint32(d))=26254004
S= *_i32(a,uint32(b+540))
if S==0{goto as
}
if k< -1{goto j
}
if 0&base.B2i32(k== -1)!=0{goto j
}
if k== -1{goto at
}
ce=int32(*_u16(a,uint32(S+k<<1)))
if ce!=0{goto j
}
r=k
T=8
s:if r<=1023{goto au
}
*_i32(a,uint32(d)+8)=r
a0=T| -32
av: *_i32(a,uint32(d)+16)=S
*_u16(a,uint32(d)+4)=uint16(a0)
*_i32(a,uint32(d)+12)=r+1
t:ci= *_i32(a,uint32(b)+540)
*_i32(a,uint32(b)+16)=ci
cj=Fn35529(m,b+420,d)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl=Fn35521(m,d)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
as:cd=2
*_u16(a,uint32(d)+4)=uint16(cd)
goto t
at:if k!= -1{r=k
T=8
goto s
}
cg=Fn35766(m,S)
a=m.M
ch=int32(*_u16(a,uint32(d)+4))
r=cg
T=ch
goto s
j:cf=1
*_u16(a,uint32(d)+4)=uint16(cf)
*_i64(a,uint32(d)+12)=0
goto t
au:a0=T&31|r<<5
goto av
ah: *_i32(a,uint32(b)+44)=0
co= *_i32(a,uint32(l2))
cp= *_i32(a,uint32(co)+16)
cq=m.T0[cp].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+44,l4)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*_i32(a,uint32(b)+540)=cq
e=b+100
l= *_i32(a,uint32(b)+44)
cs=8
*_u16(a,uint32(e)+4)=uint16(cs)
*_i32(a,uint32(e))=26254004
U= *_i32(a,uint32(b+540))
if U==0{goto aw
}
if l< -1{goto k
}
if 0&base.B2i32(l== -1)!=0{goto k
}
if l== -1{goto ax
}
cu=int32(*_u16(a,uint32(U+l<<1)))
if cu!=0{goto k
}
s=l
V=8
u:if s<=1023{goto ay
}
*_i32(a,uint32(e)+8)=s
a1=V| -32
az: *_i32(a,uint32(e)+16)=U
*_u16(a,uint32(e)+4)=uint16(a1)
*_i32(a,uint32(e)+12)=s+1
v:cy= *_i32(a,uint32(b)+540)
*_i32(a,uint32(b)+20)=cy
cz=Fn35529(m,b+356,e)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
cB=Fn35521(m,e)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
goto b
aw:ct=2
*_u16(a,uint32(e)+4)=uint16(ct)
goto v
ax:if l!= -1{s=l
V=8
goto u
}
cw=Fn35766(m,U)
a=m.M
cx=int32(*_u16(a,uint32(e)+4))
s=cw
V=cx
goto u
k:cv=1
*_u16(a,uint32(e)+4)=uint16(cv)
*_i64(a,uint32(e)+12)=0
goto v
ay:a1=V&31|s<<5
goto az
ai: *_i32(a,uint32(b)+44)=0
cE= *_i32(a,uint32(l2))
cF= *_i32(a,uint32(cE)+16)
cG=m.T0[cF].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+44,l4)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
*_i32(a,uint32(b)+540)=cG
f=b+100
n= *_i32(a,uint32(b)+44)
cI=8
*_u16(a,uint32(f)+4)=uint16(cI)
*_i32(a,uint32(f))=26254004
W= *_i32(a,uint32(b+540))
if W==0{goto aA
}
if n< -1{goto l
}
if 0&base.B2i32(n== -1)!=0{goto l
}
if n== -1{goto aB
}
cK=int32(*_u16(a,uint32(W+n<<1)))
if cK!=0{goto l
}
t=n
X=8
w:if t<=1023{goto aC
}
*_i32(a,uint32(f)+8)=t
a2=X| -32
aD: *_i32(a,uint32(f)+16)=W
*_u16(a,uint32(f)+4)=uint16(a2)
*_i32(a,uint32(f)+12)=t+1
x:cO= *_i32(a,uint32(b)+540)
*_i32(a,uint32(b)+24)=cO
cP=Fn35529(m,b+292,f)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn35521(m,f)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto b
aA:cJ=2
*_u16(a,uint32(f)+4)=uint16(cJ)
goto x
aB:if n!= -1{t=n
X=8
goto w
}
cM=Fn35766(m,W)
a=m.M
cN=int32(*_u16(a,uint32(f)+4))
t=cM
X=cN
goto w
l:cL=1
*_u16(a,uint32(f)+4)=uint16(cL)
*_i64(a,uint32(f)+12)=0
goto x
aC:a2=X&31|t<<5
goto aD
aj: *_i32(a,uint32(b)+44)=0
cU= *_i32(a,uint32(l2))
cV= *_i32(a,uint32(cU)+16)
cW=m.T0[cV].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+44,l4)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
*_i32(a,uint32(b)+540)=cW
g=b+100
o= *_i32(a,uint32(b)+44)
cY=8
*_u16(a,uint32(g)+4)=uint16(cY)
*_i32(a,uint32(g))=26254004
Y= *_i32(a,uint32(b+540))
if Y==0{goto aE
}
if o< -1{goto m
}
if 0&base.B2i32(o== -1)!=0{goto m
}
if o== -1{goto aF
}
c0=int32(*_u16(a,uint32(Y+o<<1)))
if c0!=0{goto m
}
u=o
Z=8
y:if u<=1023{goto aG
}
*_i32(a,uint32(g)+8)=u
a3=Z| -32
aH: *_i32(a,uint32(g)+16)=Y
*_u16(a,uint32(g)+4)=uint16(a3)
*_i32(a,uint32(g)+12)=u+1
z:c4= *_i32(a,uint32(b)+540)
*_i32(a,uint32(b)+28)=c4
c5=Fn35529(m,b+228,g)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7=Fn35521(m,g)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
goto b
aE:cZ=2
*_u16(a,uint32(g)+4)=uint16(cZ)
goto z
aF:if o!= -1{u=o
Z=8
goto y
}
c2=Fn35766(m,Y)
a=m.M
c3=int32(*_u16(a,uint32(g)+4))
u=c2
Z=c3
goto y
m:c1=1
*_u16(a,uint32(g)+4)=uint16(c1)
*_i64(a,uint32(g)+12)=0
goto z
aG:a3=Z&31|u<<5
goto aH
ak:df=2
*_u16(a,uint32(h)+4)=uint16(df)
goto q
al:if p!= -1{v=p
ab=8
goto p
}
di=Fn35766(m,aa)
a=m.M
dj=int32(*_u16(a,uint32(h)+4))
v=di
ab=dj
goto p
h:dh=1
*_u16(a,uint32(h)+4)=uint16(dh)
*_i64(a,uint32(h)+12)=0
goto q
am:a4=ab&31|v<<5
goto an
ao:H= *_i32(a,uint32(l2)+4)
a6= *_i32(a,uint32(H)+20)
ap=int32(*_u16(a,uint32(a5+j<<1)))
if!(ap<a6){dr= *_i32(a,uint32(H)+12)
I=H
ad=dr+ap-a6
goto i
}
dq= *_i32(a,uint32(H)+4)
I=H
ad=dq+ap
goto i
ap:dt= *_i32(a,uint32(ac)+4)
I=ac
ad=dt+aq
goto i
aq:ar=int32(*_u16(a,uint32(a7+j<<1)))
a8= *_i32(a,uint32(I)+32)
if a8<=ar{goto aI
}
a9=ar
aJ:ba=a9|1610612736
goto ar
aI:dv= *_i32(a,uint32(I)+28)
a9=dv+(ar-a8)
goto aJ
A:bb=0
i= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(i)+8)
dC= *_i32(a,uint32(i))
if w==dC{goto aK
}
aL:y=Fn34278(m,28)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if y!=0{goto aM
}
aN:bf= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bf+1
dK= *_i32(a,uint32(i)+4)
*_i32(a,uint32(dK+bf<<2))=y
c=y
B:if c==0{goto aO
}
bg= *_i32(a,uint32(b)+512)
J=Fn37997(m,bg)
a=m.M
if J==0{goto aP
}
dN= *_i32(a,uint32(c)+4)
Fn33742(m,dN)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
av=Fn34278(m,J+1)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
*_i32(a,uint32(c)+4)=av
if av!=0{goto aQ
}
aR:dQ= *_i32(a,uint32(b)+512)
dR=int32(*_u8(a,uint32(dQ)))
if dR!=0{goto C
}
D:Fn34328(m,b+420,c+8,l4)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
dX= *_i32(a,uint32(l4))
if 0<dX{goto n
}
dY=int32(*_u8(a,uint32(b)+360))
if dY&1!=0{goto n
}
bh=0
*_i32(a,uint32(b)+96)=bh
*_i32(a,uint32(b)+48)=40
*_i32(a,uint32(b)+44)=b+53
*_u16(a,uint32(b)+52)=uint16(bh)
dZ=Fn34276(m,b+44,b+356,l4)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
ax=0
*_i32(a,uint32(b)+152)=ax
*_i32(a,uint32(b)+104)=40
*_i32(a,uint32(b)+100)=b+109
*_u16(a,uint32(b)+108)=uint16(ax)
bi= *_i32(a,uint32(b)+96)
if ax<bi{goto aS
}
aT:Fn34265(m,b+44,b+100)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
d7=int32(*_u8(a,uint32(b)+108))
if d7!=0{goto aU
}
aV:ea= *_i32(a,uint32(l4))
if 0<ea{goto E
}
eb= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+40)=eb
ec= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+36)=ec
eH= *_i64(a,uint32(b)+36)
*_i64(a,uint32(b)+8)=eH
Fn33637(m,c+12,b+8)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee= *_i32(a,uint32(c)+12)
bn=0
ef= *_i32(a,uint32(b)+96)
if base.B2i32(ee==bn)^base.B2i32(ef!=bn)!=0{goto E
}
*_i32(a,uint32(l4))=7
E:eg=int32(*_u8(a,uint32(b)+52))
if eg==0{goto n
}
eh= *_i32(a,uint32(b)+44)
Fn34280(m,eh)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
n:ej=int32(*_u8(a,uint32(b)+296))
if ej&1==0{goto aW
}
aX:el=int32(*_u8(a,uint32(b)+232))
if el&1==0{goto aY
}
aZ:Fn34328(m,b+164,c+24,l4)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
af=1
goto f
V:dA=int32(*_u8(a,uint32(b)+360))
if dA&1==0{goto A
}
dB=int32(*_u8(a,uint32(b)+232))
if dB&1==0{goto A
}
goto W
aK:if w==8{goto a0
}
x=w<<1
a1:if x<=0{c=bb
goto B
}
at=Fn34278(m,x<<2)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if at==0{c=bb
goto B
}
if w<=0{goto F
}
bc= *_i32(a,uint32(i)+8)
if w<bc{goto a2
}
au=bc
a3:if au<x{goto a4
}
bd=x
a5:be=bd<<2
if be==0{goto F
}
dE= *_i32(a,uint32(i)+4)
base.MemoryCopy(m,at,dE,be)
F:dF=int32(*_u8(a,uint32(i)+12))
if dF!=0{goto a6
}
a7:dI=1
*_u8(a,uint32(i)+12)=uint8(dI)
*_i32(a,uint32(i)+8)=x
*_i32(a,uint32(i)+4)=at
goto aL
a0:x=32
goto a1
a2:au=w
goto a3
a4:bd=au
goto a5
a6:dG= *_i32(a,uint32(i)+4)
Fn34280(m,dG)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
goto a7
aM:aG=0
*_i64(a,uint32(y)+20)=aG
*_i64(a,uint32(y)+12)=aG
*_i64(a,uint32(y)+4)=aG
goto aN
aO: *_i32(a,uint32(l4))=7
af=ae
goto f
C: *_i32(a,uint32(l4))=7
goto D
aQ:if J!=0{goto a8
}
a9:dS= *_i32(a,uint32(c)+4)
aw=0
*_u8(a,uint32(dS+J))=uint8(aw)
dT= *_i32(a,uint32(c)+4)
dU= *_i32(a,uint32(b)+512)
dV=int32(*_u8(a,uint32(dU)))
if base.B2i32(dT==aw)^base.B2i32(dV!=aw)!=0{goto D
}
goto C
aP:dL= *_i32(a,uint32(c)+4)
Fn33742(m,dL)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
*_i32(a,uint32(c)+4)=0
goto aR
a8:base.MemoryCopy(m,av,bg,J)
goto a9
aS:d1= *_i32(a,uint32(b)+44)
ay=0
bj=bi
az=d1
ba:bk=int32(*_i8(a,uint32(ay+az)))
if bk!=32{goto bb
}
aA=bj
bl=az
bc:bm=ay+1
if bm<aA{ay=bm
bj=aA
az=bl
goto ba
}
goto aT
bb:d2=Fn34273(m,b+100,bk,l4)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(b)+44)
d5= *_i32(a,uint32(b)+96)
aA=d5
bl=d4
goto bc
aU:d8= *_i32(a,uint32(b)+100)
Fn34280(m,d8)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto aV
aW:Fn34328(m,b+292,c+16,l4)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto aX
aY:Fn34328(m,b+228,c+20,l4)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
goto aZ
X:L= *_i32(a,uint32(l2)+4)
bp= *_i32(a,uint32(L)+20)
aC=int32(*_u16(a,uint32(bo+q<<1)))
if!(aC<bp){eA= *_i32(a,uint32(L)+12)
N=L
ah=eA+aC-bp
goto g
}
ez= *_i32(a,uint32(L)+4)
N=L
ah=ez+aC
goto g
Y:eC= *_i32(a,uint32(ag)+4)
N=ag
ah=eC+aD
goto g
Z:aE=int32(*_u16(a,uint32(bq+q<<1)))
br= *_i32(a,uint32(N)+32)
if br<=aE{goto bd
}
bs=aE
be:bt=bs|1610612736
goto aa
bd:eE= *_i32(a,uint32(N)+28)
bs=eE+(aE-br)
goto be
}
func Fn33849(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c3,c4,c5,k,c6,c7,c8,c9,da,C,bu,db,bv,D,bw,aD int32
var dc,dd,ae,de,bx,aE,df,dg,E,af,by,aF,bz,dh,bA,di int32
var dj,bB,bC,ag,c,e,b,dk,bD,dl,dm,dn,F,bE,do,bF int32
var G,bG,aG,dp,dq,ah,dr,bH,aH,ds,dt,H,ai,bI,aI,bJ int32
var du,bK,dv,dw,bL,bM,bN,dx,dy,dz,I,bO,dA,bP,J,bQ int32
var aJ,dB,dC,aj,dD,bR,aK,dE,dF,K,ak,bS,aL,bT,dG,bU int32
var dH,dI,bV,bW,bX,dJ,dK,dL,dM,dN,f,dO,dP,bY,dQ,L int32
var v,dR,w,aM,dS,bZ,aN,b0,b1,dT,dU,dV,dW,dX,d,dY int32
var al,aO,dZ,am,aP,d0,an,aQ,d1,n,d2,d3,aR,d4,d5,d6 int32
var d7,d8,d9,b2,ea,aS,eb,b3,b4,ec,b5,aT,ed,aU,ee,b6 int32
var ef,eg,b7,eh,ei,ej,aV,aW,b8,ek,b9,aX,ca,cb,el,cc int32
var em,en,cd,ce,cf,cg,g,x,eo,y,aY,ep,ch,aZ,ci,cj int32
var eq,er,es,et,eu,p,ev,ew,ck,ex,z,ey,ez,eA,eB,N int32
var cl,eC,cm,O,cn,a0,eD,eE,ao,eF,co,a1,eG,eH,P,ap int32
var cp,a2,cq,eI,cr,eJ,eK,cs,ct,o,a3,eL,eM,eN,eO,eP int32
var h,q,eQ,aq,eR,eS,eT,eU,eV,A,ar,cu,eW,eX,eY,eZ int32
var e0,e1,e2,e3,e4,cv,e5,e6,i,a4,as,a5,e7,e8,e9,fa int32
var fb,fc,fd,fe,ff,fg,fh,fi,fj,j,r,fk,at,fl,fm,fn int32
var fo,fp,B,au,cw,fq,fr,fs,ft,fu,Q,a6,fv,cx,R,cy int32
var a7,fw,fx,av,fy,a8,fz,fA,S,aw,cz,a9,cA,fB,cB,fC int32
var fD,cC,ba,bb,T,bc,fE,cD,bd,cE,cF,fF,cG,fG,fH,cH int32
var be,U,s,bf,fI,cI,V,cJ,bg,fJ,fK,ax,fL,bh,fM,fN int32
var W,ay,cK,bi,cL,fO,cM,fP,fQ,cN,bj,X,t,bk,fR,cO int32
var Y,cP,bl,fS,fT,az,fU,bm,fV,fW,Z,aA,cQ,bn,cR,fX int32
var cS,fY,fZ,cT,bo,aa,u,bp,f0,cU,ab,cV,bq,f1,f2,aB int32
var f3,br,f4,f5,ac,aC,cW,bs,cX,f6,cY,f7,f8,cZ,bt,l int32
var c0,c1,c2,ad,f9 int64
var ga float64
_,_,_,_,_,_,_=d4,d6,d8,eY,fa,fr,ft
c3=m.G0
c4=m.G4
if c3-c4<65536{goto C
}
c5=m.G0
k=c5-288
m.G0=k
*_i32(a,uint32(k)+280)=l1
c6= *_i32(a,uint32(l4))
if 0<c6{l=k
goto b
}
c7=Fn37990(m,l1,9148483)
a=m.M
if c7!=0{goto D
}
c8= *_i32(a,uint32(l2))
c9= *_i32(a,uint32(c8)+44)
m.T0[c9].(func(*base.Module,int32,int32,int32))(m,k+256,l2,l4)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
C=k+256
bu=0
db= *_i32(a,uint32(C)+16)
if db<=bu{bC=bu
goto E
}
bv= *_i32(a,uint32(C))
if bv!=0{goto F
}
ae= *_i32(a,uint32(l2)+4)
de= *_i32(a,uint32(C)+4)
bx=0
aE= *_i32(a,uint32(de+bx))
if bx<=aE{goto G
}
dg= *_i32(a,uint32(ae)+12)
E=ae
af=dg+aE&2147483647
d: *_i32(a,uint32(k+252))=af
by= *_i32(a,uint32(C)+8)
if by!=0{goto H
}
di= *_i32(a,uint32(C)+12)
dj= *_i32(a,uint32(di+0))
bB=dj
I: *_i32(a,uint32(l2)+12)=bB
bC=1
E:if bC==0{l=k
goto b
}
ag=l0
c=l2
e=l4
b=k
dk=k+41
bD=0
J:dl= *_i32(a,uint32(c))
dm= *_i32(a,uint32(dl)+44)
m.T0[dm].(func(*base.Module,int32,int32,int32))(m,b+228,c,e)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
F=b+228
bE=0
do= *_i32(a,uint32(F)+16)
if do<=bE{bM=bE
goto K
}
bF= *_i32(a,uint32(F))
if bF!=0{goto L
}
ah= *_i32(a,uint32(c)+4)
dr= *_i32(a,uint32(F)+4)
bH=0
aH= *_i32(a,uint32(dr+bH))
if bH<=aH{goto M
}
dt= *_i32(a,uint32(ah)+12)
H=ah
ai=dt+aH&2147483647
e: *_i32(a,uint32(b+224))=ai
bI= *_i32(a,uint32(F)+8)
if bI!=0{goto N
}
dv= *_i32(a,uint32(F)+12)
dw= *_i32(a,uint32(dv+0))
bL=dw
O: *_i32(a,uint32(c)+12)=bL
bM=1
K:if bM!=0{goto P
}
Q:aa=b+256
u=bD+1
bp=0
if u<bp{bt=bp
goto n
}
f0= *_i32(a,uint32(aa)+16)
if f0<=u{bt=bp
goto n
}
cU= *_i32(a,uint32(aa))
if cU!=0{goto R
}
aB= *_i32(a,uint32(c)+4)
f3= *_i32(a,uint32(aa)+4)
br= *_i32(a,uint32(f3+u<<2))
if 0<=br{goto S
}
f5= *_i32(a,uint32(aB)+12)
ac=aB
aC=f5+br&2147483647
f: *_i32(a,uint32(b+252))=aC
cW= *_i32(a,uint32(aa)+8)
if cW!=0{goto T
}
f7= *_i32(a,uint32(aa)+12)
f8= *_i32(a,uint32(f7+u<<2))
cZ=f8
U: *_i32(a,uint32(c)+12)=cZ
bt=1
n:if bt!=0{bD=u
goto J
}
l=b
b:m.G0=l+288
return
C:base.Wasm_trap_unreachable()
for{}
D: *_i32(a,uint32(l4))=1
l=k
goto b
a:return
F:D= *_i32(a,uint32(l2)+4)
bw= *_i32(a,uint32(D)+20)
aD=int32(*_u16(a,uint32(bv+0)))
if!(aD<bw){dd= *_i32(a,uint32(D)+12)
E=D
af=dd+aD-bw
goto d
}
dc= *_i32(a,uint32(D)+4)
E=D
af=dc+aD
goto d
G:df= *_i32(a,uint32(ae)+4)
E=ae
af=df+aE
goto d
H:aF=int32(*_u16(a,uint32(by+0)))
bz= *_i32(a,uint32(E)+32)
if bz<=aF{goto V
}
bA=aF
W:bB=bA|1610612736
goto I
V:dh= *_i32(a,uint32(E)+28)
bA=dh+(aF-bz)
goto W
L:G= *_i32(a,uint32(c)+4)
bG= *_i32(a,uint32(G)+20)
aG=int32(*_u16(a,uint32(bF+0)))
if!(aG<bG){dq= *_i32(a,uint32(G)+12)
H=G
ai=dq+aG-bG
goto e
}
dp= *_i32(a,uint32(G)+4)
H=G
ai=dp+aG
goto e
M:ds= *_i32(a,uint32(ah)+4)
H=ah
ai=ds+aH
goto e
N:aI=int32(*_u16(a,uint32(bI+0)))
bJ= *_i32(a,uint32(H)+32)
if bJ<=aI{goto X
}
bK=aI
Y:bL=bK|1610612736
goto O
X:du= *_i32(a,uint32(H)+28)
bK=du+(aI-bJ)
goto Y
P:bN=0
Z:dx= *_i32(a,uint32(c))
dy= *_i32(a,uint32(dx)+44)
m.T0[dy].(func(*base.Module,int32,int32,int32))(m,b+200,c,e)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
I=b+200
bO=0
dA= *_i32(a,uint32(I)+16)
if dA<=bO{bW=bO
goto aa
}
bP= *_i32(a,uint32(I))
if bP!=0{goto ab
}
aj= *_i32(a,uint32(c)+4)
dD= *_i32(a,uint32(I)+4)
bR=0
aK= *_i32(a,uint32(dD+bR))
if bR<=aK{goto ac
}
dF= *_i32(a,uint32(aj)+12)
K=aj
ak=dF+aK&2147483647
g: *_i32(a,uint32(b+196))=ak
bS= *_i32(a,uint32(I)+8)
if bS!=0{goto ad
}
dH= *_i32(a,uint32(I)+12)
dI= *_i32(a,uint32(dH+0))
bV=dI
ae: *_i32(a,uint32(c)+12)=bV
bW=1
aa:if bW!=0{goto af
}
ag:X=b+228
t=bN+1
bk=0
if t<bk{bo=bk
goto o
}
fR= *_i32(a,uint32(X)+16)
if fR<=t{bo=bk
goto o
}
cO= *_i32(a,uint32(X))
if cO!=0{goto ah
}
az= *_i32(a,uint32(c)+4)
fU= *_i32(a,uint32(X)+4)
bm= *_i32(a,uint32(fU+t<<2))
if 0<=bm{goto ai
}
fW= *_i32(a,uint32(az)+12)
Z=az
aA=fW+bm&2147483647
h: *_i32(a,uint32(b+224))=aA
cQ= *_i32(a,uint32(X)+8)
if cQ!=0{goto aj
}
fY= *_i32(a,uint32(X)+12)
fZ= *_i32(a,uint32(fY+t<<2))
cT=fZ
ak: *_i32(a,uint32(c)+12)=cT
bo=1
o:if bo!=0{bN=t
goto Z
}
goto Q
ab:J= *_i32(a,uint32(c)+4)
bQ= *_i32(a,uint32(J)+20)
aJ=int32(*_u16(a,uint32(bP+0)))
if!(aJ<bQ){dC= *_i32(a,uint32(J)+12)
K=J
ak=dC+aJ-bQ
goto g
}
dB= *_i32(a,uint32(J)+4)
K=J
ak=dB+aJ
goto g
ac:dE= *_i32(a,uint32(aj)+4)
K=aj
ak=dE+aK
goto g
ad:aL=int32(*_u16(a,uint32(bS+0)))
bT= *_i32(a,uint32(K)+32)
if bT<=aL{goto al
}
bU=aL
am:bV=bU|1610612736
goto ae
al:dG= *_i32(a,uint32(K)+28)
bU=dG+(aL-bT)
goto am
af:bX=0
an:dJ= *_i32(a,uint32(c))
dK= *_i32(a,uint32(dJ)+40)
m.T0[dK].(func(*base.Module,int32,int32,int32))(m,b+180,c,e)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM= *_i32(a,uint32(e))
if 0<dM{l=b
goto b
}
dN= *_i32(a,uint32(b)+188)
*_i32(a,uint32(b)+176)=dN
f= *_i32(a,uint32(ag)+8)
dO= *_i32(a,uint32(ag)+4)
dP= *_i32(a,uint32(dO))
*_i32(a,uint32(b)+88)=dP
bY=0
dQ=m.G0
L=dQ-32
m.G0=L
v= *_i32(a,uint32(f)+8)
dR= *_i32(a,uint32(f))
if v==dR{goto ao
}
ap:d=Fn34278(m,180)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
if d!=0{goto aq
}
ar:b2= *_i32(a,uint32(f))
*_i32(a,uint32(f))=b2+1
ea= *_i32(a,uint32(f)+4)
*_i32(a,uint32(ea+b2<<2))=d
aS=d
p:m.G0=L+32
if aS==0{goto as
}
eb= *_i32(a,uint32(e))
if 0<eb{l=b
goto b
}
b3= *_i32(a,uint32(ag)+8)
b4= *_i32(a,uint32(b3))
if b4<2{goto q
}
ec= *_i32(a,uint32(b3)+4)
b5=ec+b4<<2
aT= *_i32(a,uint32(b5-8))
ed= *_i32(a,uint32(aT)+4)
aU= *_i32(a,uint32(b5-4))
ee= *_i32(a,uint32(aU)+4)
b6=Fn37990(m,ed,ee)
a=m.M
if b6!=0{aV=b6
goto r
}
ef= *_i32(a,uint32(aT)+60)
eg= *_i32(a,uint32(aU)+60)
b7=Fn37990(m,ef,eg)
a=m.M
if b7!=0{aV=b7
goto r
}
eh= *_i32(a,uint32(aT)+116)
ei= *_i32(a,uint32(aU)+116)
ej=Fn37990(m,eh,ei)
a=m.M
aV=ej
r:if aV<0{goto q
}
*_i32(a,uint32(e))=3
l=b
goto b
ao:if v==8{goto at
}
w=v<<1
au:if w<=0{aS=bY
goto p
}
aM=Fn34278(m,w<<2)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
if aM==0{aS=bY
goto p
}
if v<=0{goto s
}
bZ= *_i32(a,uint32(f)+8)
if v<bZ{goto av
}
aN=bZ
aw:if aN<w{goto ax
}
b0=w
ay:b1=b0<<2
if b1==0{goto s
}
dT= *_i32(a,uint32(f)+4)
base.MemoryCopy(m,aM,dT,b1)
s:dU=int32(*_u8(a,uint32(f)+12))
if dU!=0{goto az
}
aA:dX=1
*_u8(a,uint32(f)+12)=uint8(dX)
*_i32(a,uint32(f)+8)=w
*_i32(a,uint32(f)+4)=aM
goto ap
at:w=32
goto au
av:aN=v
goto aw
ax:b0=aN
goto ay
az:dV= *_i32(a,uint32(f)+4)
Fn34280(m,dV)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
goto aA
aq:al=L+24
aO= *_i32(a,uint32(b+252))
*_i32(a,uint32(al))=aO
if aO==0{goto aB
}
dZ=Fn37997(m,aO)
a=m.M
*_i32(a,uint32(al)+4)=dZ
aC:am=L+16
aP= *_i32(a,uint32(b+224))
*_i32(a,uint32(am))=aP
if aP==0{goto aD
}
d0=Fn37997(m,aP)
a=m.M
*_i32(a,uint32(am)+4)=d0
aE:an=L+8
aQ= *_i32(a,uint32(b+196))
*_i32(a,uint32(an))=aQ
if aQ==0{goto aF
}
d1=Fn37997(m,aQ)
a=m.M
*_i32(a,uint32(an)+4)=d1
aG:n=0
*_u8(a,uint32(d)+12)=uint8(n)
*_u8(a,uint32(d)+68)=uint8(n)
*_i32(a,uint32(d)+60)=d+69
*_u8(a,uint32(d)+124)=uint8(n)
*_i32(a,uint32(d)+116)=d+125
d2= *_i32(a,uint32(b+88))
d3= *_i32(a,uint32(b+176))
*_i32(a,uint32(d)+56)=n
aR=40
*_i32(a,uint32(d)+8)=aR
c0= *_i64(a,uint32(an))
c1= *_i64(a,uint32(am))
c2= *_i64(a,uint32(al))
*_i32(a,uint32(d)+4)=d+13
*_i32(a,uint32(d)+112)=n
*_i32(a,uint32(d)+64)=aR
*_u8(a,uint32(d)+13)=uint8(n)
*_i32(a,uint32(d)+168)=n
*_i32(a,uint32(d)+120)=aR
*_u8(a,uint32(d)+69)=uint8(n)
*_u8(a,uint32(d)+125)=uint8(n)
d4=Fn34270(m,d+4,base.I32_wrap_i64(c2),base.I32_wrap_i64(int64(uint64(c2)>>32)),e)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6=Fn34270(m,d+60,base.I32_wrap_i64(c1),base.I32_wrap_i64(int64(uint64(c1)>>32)),e)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8=Fn34270(m,d+116,base.I32_wrap_i64(c0),base.I32_wrap_i64(int64(uint64(c0)>>32)),e)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(d)+176)=d3
*_i32(a,uint32(d)+172)=d2
goto ar
aB: *_i32(a,uint32(al)+4)=0
goto aC
aD: *_i32(a,uint32(am)+4)=0
goto aE
aF: *_i32(a,uint32(an)+4)=0
goto aG
as: *_i32(a,uint32(e))=7
l=b
goto b
q:aW=b+180
b8=0
ek= *_i32(a,uint32(aW)+8)
if ek<=b8{ce=b8
goto aH
}
b9= *_i32(a,uint32(aW))
if b9!=0{goto aI
}
em= *_i32(a,uint32(aW)+4)
en= *_i32(a,uint32(em+0))
cd=en
aJ: *_i32(a,uint32(c)+12)=cd
ce=1
aH:if ce!=0{goto aK
}
aL:U=b+200
s=bX+1
bf=0
if s<bf{bj=bf
goto t
}
fI= *_i32(a,uint32(U)+16)
if fI<=s{bj=bf
goto t
}
cI= *_i32(a,uint32(U))
if cI!=0{goto aM
}
ax= *_i32(a,uint32(c)+4)
fL= *_i32(a,uint32(U)+4)
bh= *_i32(a,uint32(fL+s<<2))
if 0<=bh{goto aN
}
fN= *_i32(a,uint32(ax)+12)
W=ax
ay=fN+bh&2147483647
i: *_i32(a,uint32(b+196))=ay
cK= *_i32(a,uint32(U)+8)
if cK!=0{goto aO
}
fP= *_i32(a,uint32(U)+12)
fQ= *_i32(a,uint32(fP+s<<2))
cN=fQ
aP: *_i32(a,uint32(c)+12)=cN
bj=1
t:if bj!=0{bX=s
goto an
}
goto ag
aI:aX=int32(*_u16(a,uint32(b9+0)))
ca= *_i32(a,uint32(c)+4)
cb= *_i32(a,uint32(ca)+32)
if cb<=aX{goto aQ
}
cc=aX
aR:cd=cc|1610612736
goto aJ
aQ:el= *_i32(a,uint32(ca)+28)
cc=el+(aX-cb)
goto aR
aK:cf=0
aS:cg=0
g= *_i32(a,uint32(ag)+4)
x= *_i32(a,uint32(g)+8)
eo= *_i32(a,uint32(g))
if x==eo{goto aT
}
aU:p=Fn34278(m,80)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
if p!=0{goto aV
}
aW:ck= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ck+1
ex= *_i32(a,uint32(g)+4)
*_i32(a,uint32(ex+ck<<2))=p
z=p
u:if z==0{goto aX
}
ey= *_i32(a,uint32(c))
ez= *_i32(a,uint32(ey)+44)
m.T0[ez].(func(*base.Module,int32,int32,int32))(m,b+152,c,e)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
eB= *_i32(a,uint32(e))
if 0<eB{l=b
goto b
}
N=b+152
cl=0
eC= *_i32(a,uint32(N)+16)
if eC<=cl{ct=cl
goto aY
}
cm= *_i32(a,uint32(N))
if cm!=0{goto aZ
}
ao= *_i32(a,uint32(c)+4)
eF= *_i32(a,uint32(N)+4)
co=0
a1= *_i32(a,uint32(eF+co))
if co<=a1{goto a0
}
eH= *_i32(a,uint32(ao)+12)
P=ao
ap=eH+a1&2147483647
j: *_i32(a,uint32(b+280))=ap
cp= *_i32(a,uint32(N)+8)
if cp!=0{goto a1
}
eJ= *_i32(a,uint32(N)+12)
eK= *_i32(a,uint32(eJ+0))
cs=eK
a2: *_i32(a,uint32(c)+12)=cs
ct=1
aY:if ct!=0{goto a3
}
a4:bb=b+180
T=cf+1
bc=0
if T<bc{be=bc
goto v
}
fE= *_i32(a,uint32(bb)+8)
if fE<=T{be=bc
goto v
}
cD= *_i32(a,uint32(bb))
if cD!=0{goto a5
}
fG= *_i32(a,uint32(bb)+4)
fH= *_i32(a,uint32(fG+T<<2))
cH=fH
a6: *_i32(a,uint32(c)+12)=cH
be=1
v:if be!=0{cf=T
goto aS
}
goto aL
aT:if x==8{goto a7
}
y=x<<1
a8:if y<=0{z=cg
goto u
}
aY=Fn34278(m,y<<2)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
if aY==0{z=cg
goto u
}
if x<=0{goto w
}
ch= *_i32(a,uint32(g)+8)
if x<ch{goto a9
}
aZ=ch
ba:if aZ<y{goto bb
}
ci=y
bc:cj=ci<<2
if cj==0{goto w
}
eq= *_i32(a,uint32(g)+4)
base.MemoryCopy(m,aY,eq,cj)
w:er=int32(*_u8(a,uint32(g)+12))
if er!=0{goto bd
}
be:eu=1
*_u8(a,uint32(g)+12)=uint8(eu)
*_i32(a,uint32(g)+8)=y
*_i32(a,uint32(g)+4)=aY
goto aU
a7:y=32
goto a8
a9:aZ=x
goto ba
bb:ci=aZ
goto bc
bd:es= *_i32(a,uint32(g)+4)
Fn34280(m,es)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto be
aV:ew=2
*_u16(a,uint32(p)+20)=uint16(ew)
*_i64(a,uint32(p)+8)=4607182418800017408
*_i32(a,uint32(p)+4)=0
*_i32(a,uint32(p)+16)=26254004
goto aW
aX: *_i32(a,uint32(e))=7
l=b
goto b
aZ:O= *_i32(a,uint32(c)+4)
cn= *_i32(a,uint32(O)+20)
a0=int32(*_u16(a,uint32(cm+0)))
if!(a0<cn){eE= *_i32(a,uint32(O)+12)
P=O
ap=eE+a0-cn
goto j
}
eD= *_i32(a,uint32(O)+4)
P=O
ap=eD+a0
goto j
a0:eG= *_i32(a,uint32(ao)+4)
P=ao
ap=eG+a1
goto j
a1:a2=int32(*_u16(a,uint32(cp+0)))
cq= *_i32(a,uint32(P)+32)
if cq<=a2{goto bf
}
cr=a2
bg:cs=cr|1610612736
goto a2
bf:eI= *_i32(a,uint32(P)+28)
cr=eI+(a2-cq)
goto bg
a3:o=1
bh:a3= *_i32(a,uint32(b)+280)
eL=Fn37990(m,a3,8498535)
a=m.M
if eL==0{goto bi
}
e0=Fn37990(m,a3,8686227)
a=m.M
if e0==0{goto bj
}
ff=Fn37990(m,a3,8710521)
a=m.M
if ff!=0{goto c
}
*_i32(a,uint32(b)+32)=0
fg= *_i32(a,uint32(c))
fh= *_i32(a,uint32(fg)+16)
fi=m.T0[fh].(func(*base.Module,int32,int32,int32)int32)(m,c,b+32,e)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
*_i32(a,uint32(b)+284)=fi
j=b+88
r= *_i32(a,uint32(b)+32)
fk=8
*_u16(a,uint32(j)+4)=uint16(fk)
*_i32(a,uint32(j))=26254004
at= *_i32(a,uint32(b+284))
if at==0{goto bk
}
if r< -1{goto k
}
if 0&base.B2i32(r== -1)!=0{goto k
}
if r== -1{goto bl
}
fm=int32(*_u16(a,uint32(at+r<<1)))
if fm!=0{goto k
}
B=r
au=8
x:if B<=1023{goto bm
}
*_i32(a,uint32(j)+8)=B
cw=au| -32
bn: *_i32(a,uint32(j)+16)=at
*_u16(a,uint32(j)+4)=uint16(cw)
*_i32(a,uint32(j)+12)=B+1
y:fq= *_i32(a,uint32(b)+284)
*_i32(a,uint32(b)+20)=fq
fr=Fn35529(m,z+16,j)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft=Fn35521(m,j)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
c:Q=b+152
a6=0
if o<a6{ba=a6
goto z
}
fv= *_i32(a,uint32(Q)+16)
if fv<=o{ba=a6
goto z
}
cx= *_i32(a,uint32(Q))
if cx!=0{goto bo
}
av= *_i32(a,uint32(c)+4)
fy= *_i32(a,uint32(Q)+4)
a8= *_i32(a,uint32(fy+o<<2))
if 0<=a8{goto bp
}
fA= *_i32(a,uint32(av)+12)
S=av
aw=fA+a8&2147483647
l: *_i32(a,uint32(b+280))=aw
cz= *_i32(a,uint32(Q)+8)
if cz!=0{goto bq
}
fC= *_i32(a,uint32(Q)+12)
fD= *_i32(a,uint32(fC+o<<2))
cC=fD
br: *_i32(a,uint32(c)+12)=cC
ba=1
z:if ba!=0{o=o+1
goto bh
}
goto a4
bi: *_i32(a,uint32(b)+32)=0
eM= *_i32(a,uint32(c))
eN= *_i32(a,uint32(eM)+16)
eO=m.T0[eN].(func(*base.Module,int32,int32,int32)int32)(m,c,b+32,e)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
*_i32(a,uint32(b)+284)=eO
h=b+88
q= *_i32(a,uint32(b)+32)
eQ=8
*_u16(a,uint32(h)+4)=uint16(eQ)
*_i32(a,uint32(h))=26254004
aq= *_i32(a,uint32(b+284))
if aq==0{goto bs
}
if q< -1{goto m
}
if 0&base.B2i32(q== -1)!=0{goto m
}
if q== -1{goto bt
}
eS=int32(*_u16(a,uint32(aq+q<<1)))
if eS!=0{goto m
}
A=q
ar=8
A:if A<=1023{goto bu
}
*_i32(a,uint32(h)+8)=A
cu=ar| -32
bv: *_i32(a,uint32(h)+16)=aq
*_u16(a,uint32(h)+4)=uint16(cu)
*_i32(a,uint32(h)+12)=A+1
B:eW= *_i32(a,uint32(b)+284)
*_i32(a,uint32(b)+4)=eW
Fn34328(m,h,z+4,e)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY=Fn35521(m,h)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
goto c
bs:eR=2
*_u16(a,uint32(h)+4)=uint16(eR)
goto B
bt:if q!= -1{A=q
ar=8
goto A
}
eU=Fn35766(m,aq)
a=m.M
eV=int32(*_u16(a,uint32(h)+4))
A=eU
ar=eV
goto A
m:eT=1
*_u16(a,uint32(h)+4)=uint16(eT)
*_i64(a,uint32(h)+12)=0
goto B
bu:cu=ar&31|A<<5
goto bv
bj:e1= *_i32(a,uint32(c))
e2= *_i32(a,uint32(e1)+16)
e3=m.T0[e2].(func(*base.Module,int32,int32,int32)int32)(m,c,b+284,e)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
cv=0
*_i32(a,uint32(b)+84)=cv
*_i32(a,uint32(b)+36)=40
*_i32(a,uint32(b)+32)=dk
*_u16(a,uint32(b)+40)=uint16(cv)
e5= *_i32(a,uint32(b)+284)
Fn34277(m,b+32,e3,e5,e)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
i=b+88
ad=0
*_i64(a,uint32(i)+8)=ad
a4=0
*_u8(a,uint32(i)+4)=uint8(a4)
*_u16(a,uint32(i)+16)=uint16(a4)
*_i64(a,uint32(i)+24)=ad
*_i64(a,uint32(i)+32)=ad
*_i64(a,uint32(i)+40)=ad
*_i64(a,uint32(i)+48)=ad
*_u16(a,uint32(i)+56)=uint16(a4)
*_i32(a,uint32(i))=25855028
as=b+24
a5= *_i32(a,uint32(b)+32)
*_i32(a,uint32(as))=a5
if a5==0{goto bw
}
e7=Fn37997(m,a5)
a=m.M
*_i32(a,uint32(as)+4)=e7
bx:f9= *_i64(a,uint32(as))
*_i64(a,uint32(b)+8)=f9
Fn32431(m,i,b+8,e)
a=m.M
e8=m.ExcPending
if e8!=0{goto a
}
ga=Fn32416(m,i)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
*_f64(a,uint32(z)+8)=ga
fa=Fn32393(m,i)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc=int32(*_u8(a,uint32(b)+40))
if fc==0{goto c
}
fd= *_i32(a,uint32(b)+32)
Fn34280(m,fd)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
goto c
bw: *_i32(a,uint32(as)+4)=0
goto bx
bk:fl=2
*_u16(a,uint32(j)+4)=uint16(fl)
goto y
bl:if r!= -1{B=r
au=8
goto x
}
fo=Fn35766(m,at)
a=m.M
fp=int32(*_u16(a,uint32(j)+4))
B=fo
au=fp
goto x
k:fn=1
*_u16(a,uint32(j)+4)=uint16(fn)
*_i64(a,uint32(j)+12)=0
goto y
bm:cw=au&31|B<<5
goto bn
bo:R= *_i32(a,uint32(c)+4)
cy= *_i32(a,uint32(R)+20)
a7=int32(*_u16(a,uint32(cx+o<<1)))
if!(a7<cy){fx= *_i32(a,uint32(R)+12)
S=R
aw=fx+a7-cy
goto l
}
fw= *_i32(a,uint32(R)+4)
S=R
aw=fw+a7
goto l
bp:fz= *_i32(a,uint32(av)+4)
S=av
aw=fz+a8
goto l
bq:a9=int32(*_u16(a,uint32(cz+o<<1)))
cA= *_i32(a,uint32(S)+32)
if cA<=a9{goto by
}
cB=a9
bz:cC=cB|1610612736
goto br
by:fB= *_i32(a,uint32(S)+28)
cB=fB+(a9-cA)
goto bz
a5:bd=int32(*_u16(a,uint32(cD+T<<1)))
cE= *_i32(a,uint32(c)+4)
cF= *_i32(a,uint32(cE)+32)
if cF<=bd{goto bA
}
cG=bd
bB:cH=cG|1610612736
goto a6
bA:fF= *_i32(a,uint32(cE)+28)
cG=fF+(bd-cF)
goto bB
aM:V= *_i32(a,uint32(c)+4)
cJ= *_i32(a,uint32(V)+20)
bg=int32(*_u16(a,uint32(cI+s<<1)))
if!(bg<cJ){fK= *_i32(a,uint32(V)+12)
W=V
ay=fK+bg-cJ
goto i
}
fJ= *_i32(a,uint32(V)+4)
W=V
ay=fJ+bg
goto i
aN:fM= *_i32(a,uint32(ax)+4)
W=ax
ay=fM+bh
goto i
aO:bi=int32(*_u16(a,uint32(cK+s<<1)))
cL= *_i32(a,uint32(W)+32)
if cL<=bi{goto bC
}
cM=bi
bD:cN=cM|1610612736
goto aP
bC:fO= *_i32(a,uint32(W)+28)
cM=fO+(bi-cL)
goto bD
ah:Y= *_i32(a,uint32(c)+4)
cP= *_i32(a,uint32(Y)+20)
bl=int32(*_u16(a,uint32(cO+t<<1)))
if!(bl<cP){fT= *_i32(a,uint32(Y)+12)
Z=Y
aA=fT+bl-cP
goto h
}
fS= *_i32(a,uint32(Y)+4)
Z=Y
aA=fS+bl
goto h
ai:fV= *_i32(a,uint32(az)+4)
Z=az
aA=fV+bm
goto h
aj:bn=int32(*_u16(a,uint32(cQ+t<<1)))
cR= *_i32(a,uint32(Z)+32)
if cR<=bn{goto bE
}
cS=bn
bF:cT=cS|1610612736
goto ak
bE:fX= *_i32(a,uint32(Z)+28)
cS=fX+(bn-cR)
goto bF
R:ab= *_i32(a,uint32(c)+4)
cV= *_i32(a,uint32(ab)+20)
bq=int32(*_u16(a,uint32(cU+u<<1)))
if!(bq<cV){f2= *_i32(a,uint32(ab)+12)
ac=ab
aC=f2+bq-cV
goto f
}
f1= *_i32(a,uint32(ab)+4)
ac=ab
aC=f1+bq
goto f
S:f4= *_i32(a,uint32(aB)+4)
ac=aB
aC=f4+br
goto f
T:bs=int32(*_u16(a,uint32(cW+u<<1)))
cX= *_i32(a,uint32(ac)+32)
if cX<=bs{goto bG
}
cY=bs
bH:cZ=cY|1610612736
goto U
bG:f6= *_i32(a,uint32(ac)+28)
cY=f6+(bs-cX)
goto bH
}
func Fn33853(m*base.Module,l0 int32,l1 int32,l2 float64,l3 int32,l4 int32){a:=m.M
var B,cz,b,ab,a3,C,cA,cB,a4,a5,cC,cD,cE,cF,cG,cH int32
var cI,a6,cJ,ac,a7,ad,ae,af,cK,d,a8,a9,cL,cM,ba,bb int32
var cN,ag,ah,D,bc,ai,aj,cO,cP,bd,be,cQ,c,u,ak,cR int32
var cS,cT,cU,z,bf,bg,cV,g,al,am,cW,bh,cX,an,ao,E int32
var bi,ap,aq,cY,cZ,e,bj,bk,c0,c1,bl,bm,c2,ar,as,F int32
var bn,at,au,c3,bo,bp,c4,bq,av,br,G,c5,h,aw,ax,c6 int32
var bs,c7,ay,az,H,bt,aA,aB,c8,c9,f,bu,bv,da,db,bw int32
var bx,dc,aC,aD,I,by,aE,aF,dd,bz,de,bA,bB,bC,bD,bE int32
var df,dg,dh,aG,di,bF,dj,dk,dl,dm,dn,do,aH,j,dp,bG int32
var dq,aI,dr,ds,dt,du,dv,dw,dx,bH,bI,aJ,bJ,bK,dy,bL int32
var dz,dA,aK,bM,dB,dC,dD,aL,dE,dF,dG,dH,bN,dI,dJ,dK int32
var dL,bO,dM,aM,dN,dO,dP,dQ,dR,dS,dT,bP,bQ,aN,bR,bS int32
var dU,bT,dV,dW,aO,bU,dX,dY,dZ,aP,d0,d1,d2,d3,bV,d4 int32
var d5,d6,d7,bW,bX,J,bY,d8,d9,ea,bZ,v,eb,w,aQ,ec int32
var b0,aR,b1,b2,ed,ee,ef,eg,eh,K,ei,ej,ek,b3,el,aS int32
var em,en,aT,eo,ep,eq,b4,er,es,et,eu,ev,ew int32
var b5,L,l,ex,ey,b6,b7,b8,ez,eA,n,N,eB,eC,eD,eE float64
var eF,eG,eH,eI,aU,O,o,b9,ca,cb,aV,cc,eJ,eK,eL,i float64
var cd,ce,cf,eM,eN,eO,eP,p,P,eQ,eR,eS,eT,cg,eU,eV float64
var eW,eX,aW,Q,x,eY,eZ,ch,ci,cj,e0,e1,q,R,e2,e3 float64
var e4,e5,e6,e7,e8,e9,aX,S,T,fa,k,ck,cl,cm,fb,fc float64
var fd,fe,r,U,ff,fg,fh,fi,cn,fj,fk,fl,fm,aY,V,y float64
var fn,fo,co,cp,cq,fp,fq,s,W,fr,fs,ft,fu,fv,fw,fx float64
var fy,aZ,X,t,Y,Z,cr,aa,cs,ct,cu,fz float64
var a0,A,a1,fA,cv,cw,a2,cx,fB,fC,cy,fD int64
_,_,_,_=df,dK,d6,ej
B=0
cz=m.G0
b=cz-256
m.G0=b
*_u8(a,uint32(l0)+12)=uint8(B)
*_i32(a,uint32(l0)+8)=8
*_i32(a,uint32(l0))=B
*_i32(a,uint32(l0)+4)=l0+16
ab= *_i32(a,uint32(l1)+4)
a3=1
if base.F64_lt(l2,float64(0))==B{L=l2
C=a3
goto p
}
if ab<2{L=l2
C=a3
goto p
}
b5=base.F64_neg(l2)
*_f64(a,uint32(b)+248)=b5
L=b5
C= -1
p:cA=0
*_u8(a,uint32(b)+200)=uint8(cA)
*_i32(a,uint32(b)+196)=5
*_i32(a,uint32(b)+192)=b+208
if ab<7{goto f
}
cB= *_i32(a,uint32(l4))
if 0<cB{goto f
}
a4=ab-1
a5=Fn34278(m,a4<<3)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if a5==0{goto f
}
cD=int32(*_u8(a,uint32(b)+200))
if cD!=0{goto E
}
F:cG=1
*_u8(a,uint32(b)+200)=uint8(cG)
*_i32(a,uint32(b)+196)=a4
*_i32(a,uint32(b)+192)=a5
f:cH= *_i32(a,uint32(l4))
if 0<cH{goto q
}
cI= *_i32(a,uint32(l1)+4)
a6=cI<<3-8
if a6!=0{goto G
}
H:ac= *_i32(a,uint32(l1)+4)
if 0<ac{goto I
}
cc=L
J: *_f64(a,uint32(b)+248)=cc
be=b+192
cQ=m.G0
c=cQ+ -64
m.G0=c
u=b+248
eJ= *_f64(a,uint32(u))
if base.F64_eq(base.F64_abs(eJ),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto g
}
eK= *_f64(a,uint32(u))
if l3==0{goto g
}
if 9218868437227405312<uint64(base.I64_reinterpret_f64(eK)&9223372036854775807){goto g
}
A=0
*_i64(a,uint32(c)+8)=A
ak=0
*_u8(a,uint32(c)+4)=uint8(ak)
*_u16(a,uint32(c)+16)=uint16(ak)
*_i64(a,uint32(c)+24)=A
*_i64(a,uint32(c)+32)=A
*_i64(a,uint32(c)+40)=A
*_i64(a,uint32(c)+48)=A
*_u16(a,uint32(c)+56)=uint16(ak)
*_i32(a,uint32(c))=25855028
eL= *_f64(a,uint32(u))
Fn32429(m,c,eL)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
Fn32696(m,l3,c,l4)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(l4))
if 0<cT{goto b
}
i=Fn32416(m,c)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_f64(a,uint32(u))=i
z= *_i32(a,uint32(l1)+4)
bf=z-1
if bf==0{goto b
}
bg=bf<<2
cV= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(bg+cV))
al= *_i32(a,uint32(g)+144)
am= *_i32(a,uint32(g)+148)
if al|am!=0{goto K
}
cY=int32(*_u8(a,uint32(g)+184))
if cY==1{goto L
}
cg=i
M:eU= *_f64(a,uint32(g)+176)
eV= *_f64(a,uint32(g)+160)
eW= *_f64(a,uint32(g)+152)
eX= *_f64(a,uint32(g)+168)
aW=base.F64_sub(base.F64_mul(base.F64_add(cg,eU),base.F64_div(eV,eW)),eX)
r:Q=aW
h:a1=base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(Q,float64(1.0000000000000002))))
if a1<=0{goto b
}
cZ= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(cZ+bg))
x=base.F64_convert_i64_u(a1)
bj=0
bk= *_i32(a,uint32(e)+144)
if bk==bj{goto N
}
c1=Fn37990(m,bk,8469608)
a=m.M
if c1!=0{q=x
goto s
}
if base.F64_lt(x,float64(0))!=0{goto O
}
ch=x
P:ci=base.F64_add(ch,float64(0.5))
if base.F64_gt(ci,float64(17))!=0{goto Q
}
cj=ci
R:bl=base.I32_trunc_sat_f64_s(cj)<<3
e0= *_f64(a,uint32(bl)+uint32(_consts[69]))
e1= *_f64(a,uint32(bl)+uint32(_consts[70]))
q=base.F64_mul(base.F64_add(e0,e1),float64(0.5))
s:bm= *_i32(a,uint32(e)+148)
if bm!=0{goto S
}
e4= *_f64(a,uint32(e)+160)
e5= *_f64(a,uint32(e)+152)
T=base.F64_div(base.F64_mul(q,e4),e5)
i:fa= *_f64(a,uint32(u))
*_f64(a,uint32(u))=base.F64_sub(fa,T)
bo=3
bp=z<<(uint(bo)%32)
c4= *_i32(a,uint32(be))
bq=bp+c4-16
fA= *_i64(a,uint32(bq))
cv=fA+a1
*_i64(a,uint32(bq))=cv
if z<bo{goto b
}
av=bp
br=z-1
G=z<<2-8
cw=cv
T:c5= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(c5+G))
k=base.F64_convert_i64_s(cw)
aw= *_i32(a,uint32(h)+144)
ax= *_i32(a,uint32(h)+148)
if aw|ax!=0{goto U
}
c8=int32(*_u8(a,uint32(h)+184))
if c8==1{goto V
}
cn=k
W:fj= *_f64(a,uint32(h)+176)
fk= *_f64(a,uint32(h)+160)
fl= *_f64(a,uint32(h)+152)
fm= *_f64(a,uint32(h)+168)
aY=base.F64_sub(base.F64_mul(base.F64_add(cn,fj),base.F64_div(fk,fl)),fm)
t:V=aY
j:a2=base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(V,float64(1.0000000000000002))))
if a2<=0{goto b
}
c9= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(c9+G))
y=base.F64_convert_i64_u(a2)
bu=0
bv= *_i32(a,uint32(f)+144)
if bv==bu{goto X
}
db=Fn37990(m,bv,8469608)
a=m.M
if db!=0{s=y
goto u
}
if base.F64_lt(y,float64(0))!=0{goto Y
}
co=y
Z:cp=base.F64_add(co,float64(0.5))
if base.F64_gt(cp,float64(17))!=0{goto aa
}
cq=cp
ab:bw=base.I32_trunc_sat_f64_s(cq)<<3
fp= *_f64(a,uint32(bw)+uint32(_consts[69]))
fq= *_f64(a,uint32(bw)+uint32(_consts[70]))
s=base.F64_mul(base.F64_add(fp,fq),float64(0.5))
u:bx= *_i32(a,uint32(f)+148)
if bx!=0{goto ac
}
ft= *_f64(a,uint32(f)+160)
fu= *_f64(a,uint32(f)+152)
t=base.F64_div(base.F64_mul(s,ft),fu)
k:cx=base.I64_reinterpret_f64(t)
bz=base.I32_wrap_i64(int64(uint64(cx)>>52))&2047
if uint32(bz)<=1074{goto ad
}
ct=t
ae:cu=ct
af:de= *_i32(a,uint32(be))
bA=de+av
bB=bA-16
fB= *_i64(a,uint32(bB))
*_i64(a,uint32(bB))=fB-base.I64_trunc_sat_f64_s(cu)
bC=bA-24
fC= *_i64(a,uint32(bC))
cy=fC+a2
*_i64(a,uint32(bC))=cy
bD=1
bE=br-bD
if bD<bE{av=av-8
br=bE
G=G-4
cw=cy
goto T
}
b:df=Fn32393(m,c)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
g:m.G0=c- -64
dh=0
*_u8(a,uint32(b)+172)=uint8(dh)
*_i32(a,uint32(b)+168)=4
*_i32(a,uint32(b)+164)=b+176
aG= *_i32(a,uint32(l1)+4)
if aG<5{goto l
}
di= *_i32(a,uint32(l4))
if 0<di{goto l
}
bF=Fn34278(m,aG<<2)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
if bF==0{goto l
}
dk=int32(*_u8(a,uint32(b)+172))
if dk!=0{goto ag
}
ah:dn=1
*_u8(a,uint32(b)+172)=uint8(dn)
*_i32(a,uint32(b)+168)=aG
*_i32(a,uint32(b)+164)=bF
l:do= *_i32(a,uint32(l4))
if 0<do{goto m
}
aH= *_i32(a,uint32(l1)+4)
if aH<=0{goto m
}
fz= *_f64(a,uint32(b)+248)
j=0
ai:if j<aH-1{goto aj
}
bO=Fn32038(m,b- -64,base.F64_mul(fz,base.F64_convert_i32_s(C)))
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
aM=Fn34278(m,12)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
if aM==0{goto v
}
dO= *_i32(a,uint32(l1)+56)
dP= *_i32(a,uint32(dO+j<<2))
Fn32291(m,b,dP+8,l4)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
Fn32469(m,aM,b,l4)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS= *_i32(a,uint32(b)+52)
Fn33742(m,dS)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
bP= *_i32(a,uint32(b)+4)
if 0<bP{goto ak
}
al:dX=int32(*_u8(a,uint32(b)+16))
if dX==0{goto v
}
dY= *_i32(a,uint32(b)+8)
Fn34280(m,dY)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
v:aP=Fn34278(m,112)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
if aP!=0{goto am
}
an:d2= *_i32(a,uint32(b)+164)
d3= *_i32(a,uint32(l1)+56)
bV=2
d4= *_i32(a,uint32(d3+j<<(uint(bV)%32)))
d5= *_i32(a,uint32(d4))
*_i32(a,uint32(d2+d5<<(uint(bV)%32)))=aP
d6=Fn32044(m,bO)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
ao:bW=j+1
if bW!=aH{j=bW
goto ai
}
bX= *_i32(a,uint32(l1)+4)
if bX<=0{goto m
}
J=0
bY=bX
ap:d8= *_i32(a,uint32(l4))
if 0<d8{goto n
}
d9= *_i32(a,uint32(b)+164)
ea= *_i32(a,uint32(d9+J))
bZ=0
v= *_i32(a,uint32(l0)+8)
eb= *_i32(a,uint32(l0))
if v==eb{goto aq
}
ar:K=Fn34278(m,112)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if K!=0{goto as
}
at:b3= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=b3+1
el= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(el+b3<<2))=K
aS=K
w:if aS!=0{goto n
}
em= *_i32(a,uint32(l4))
if 0<em{goto n
}
*_i32(a,uint32(l4))=7
n:en= *_i32(a,uint32(b)+164)
aT= *_i32(a,uint32(en+J))
if aT!=0{goto au
}
av:b4=bY-1
if b4!=0{J=J+4
bY=b4
goto ap
}
m:er=int32(*_u8(a,uint32(b)+172))
if er==0{goto q
}
es= *_i32(a,uint32(b)+164)
Fn34280(m,es)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
q:eu=int32(*_u8(a,uint32(b)+200))
if eu!=0{goto aw
}
x:m.G0=b+256
return
a:return
E:cE= *_i32(a,uint32(b)+192)
Fn34280(m,cE)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto F
G:cJ= *_i32(a,uint32(b)+192)
base.MemoryFill(m,cJ,int32(0),a6)
goto H
I:a7=0
l=L
ad=a7
ae=a7
af=B
ax:cK= *_i32(a,uint32(l1)+8)
d= *_i32(a,uint32(cK+ad))
a8=0
a9= *_i32(a,uint32(d)+144)
if a9==a8{goto ay
}
cM=Fn37990(m,a9,8469608)
a=m.M
if cM!=0{n=l
goto y
}
if base.F64_lt(l,float64(0))!=0{goto az
}
b6=l
aA:b7=base.F64_add(b6,float64(0.5))
if base.F64_gt(b7,float64(17))!=0{goto aB
}
b8=b7
aC:ba=base.I32_trunc_sat_f64_s(b8)<<3
ez= *_f64(a,uint32(ba)+uint32(_consts[69]))
eA= *_f64(a,uint32(ba)+uint32(_consts[70]))
n=base.F64_mul(base.F64_add(ez,eA),float64(0.5))
y:bb= *_i32(a,uint32(d)+148)
if bb!=0{goto aD
}
eD= *_f64(a,uint32(d)+160)
eE= *_f64(a,uint32(d)+152)
o=base.F64_div(base.F64_mul(n,eD),eE)
o:if ae<ac-1{goto aE
}
aV=o
aF:bd=ae+1
if ac!=bd{l=aV
ad=ad+4
ae=bd
af=af+8
goto ax
}
cc=aV
goto J
c:o=O
goto o
aG:eF= *_f64(a,uint32(d)+168)
eG= *_f64(a,uint32(d)+152)
eH= *_f64(a,uint32(d)+160)
eI= *_f64(a,uint32(d)+176)
aU=base.F64_sub(base.F64_mul(base.F64_add(l,eF),base.F64_div(eG,eH)),eI)
cO=int32(*_u8(a,uint32(d)+184))
if cO!=1{O=aU
goto c
}
if base.F64_eq(aU,float64(0))!=0{goto aH
}
O=base.F64_div(float64(1),aU)
goto c
ay:cL= *_i32(a,uint32(d)+148)
if cL==0{goto aG
}
ex= *_f64(a,uint32(d)+152)
ey= *_f64(a,uint32(d)+160)
n=base.F64_div(base.F64_mul(l,ex),ey)
goto y
az:b6=base.F64_neg(l)
goto aA
aB:b8=float64(17)
goto aC
aD:cN=Fn37990(m,bb,8469608)
a=m.M
if cN!=0{O=n
goto c
}
if base.F64_lt(n,float64(0))!=0{goto aI
}
N=n
aJ:if base.F64_ge(N,float64(55.8))!=0{O=float64(17)
goto c
}
ag=18
ah=a8
aK:D=int32(uint32(ag+ah)>>1)
eB= *_f64(a,uint32(D<<3)+uint32(_consts[69]))
if base.F64_lt(N,eB)==0{goto aL
}
ai=D
aj=ah
aM:if aj<ai{ag=ai
ah=aj
goto aK
}
aN:o=base.F64_convert_i32_u(D)
goto o
aI:N=base.F64_neg(n)
goto aJ
aL:bc=D+1
eC= *_f64(a,uint32(bc<<3)+uint32(_consts[69]))
if base.F64_gt(N,eC)==0{goto aN
}
ai=ag
aj=bc
goto aM
aH:o=math.Float64frombits(uint64(0x7ff0000000000000))
goto o
aE:cP= *_i32(a,uint32(b)+192)
if 9218868437227405312<uint64(base.I64_reinterpret_f64(o)&9223372036854775807){goto aO
}
a0=base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(o,float64(1.0000000000000002))))
aP: *_i64(a,uint32(cP+af))=a0
b9=float64(0)
ca=base.F64_sub(o,base.F64_convert_i64_s(a0))
if base.F64_lt(ca,b9)!=0{goto aQ
}
cb=ca
aR:aV=cb
goto aF
aO:a0=0
goto aP
aQ:cb=b9
goto aR
K:if am!=0{goto aS
}
eO= *_f64(a,uint32(g)+152)
eP= *_f64(a,uint32(g)+160)
p=base.F64_div(base.F64_mul(i,eO),eP)
z:if al!=0{goto aT
}
eS= *_f64(a,uint32(g)+160)
eT= *_f64(a,uint32(g)+152)
Q=base.F64_div(base.F64_mul(p,eS),eT)
goto h
aS:cW=Fn37990(m,am,8469608)
a=m.M
if cW!=0{p=i
goto z
}
if base.F64_lt(i,float64(0))!=0{goto aU
}
cd=i
aV:ce=base.F64_add(cd,float64(0.5))
if base.F64_gt(ce,float64(17))!=0{goto aW
}
cf=ce
aX:bh=base.I32_trunc_sat_f64_s(cf)<<3
eM= *_f64(a,uint32(bh)+uint32(_consts[69]))
eN= *_f64(a,uint32(bh)+uint32(_consts[70]))
p=base.F64_mul(base.F64_add(eM,eN),float64(0.5))
goto z
aU:cd=base.F64_neg(i)
goto aV
aW:cf=float64(17)
goto aX
aT:cX=Fn37990(m,al,8469608)
a=m.M
if cX!=0{aW=p
goto r
}
if base.F64_lt(p,float64(0))!=0{goto aY
}
P=p
aZ:if base.F64_ge(P,float64(55.8))!=0{aW=float64(17)
goto r
}
an=0
ao=18
a0:E=int32(uint32(an+ao)>>1)
eQ= *_f64(a,uint32(E<<3)+uint32(_consts[69]))
if base.F64_lt(P,eQ)==0{goto a1
}
ap=E
aq=an
a2:if aq<ap{an=aq
ao=ap
goto a0
}
a3:Q=base.F64_convert_i32_u(E)
goto h
aY:P=base.F64_neg(p)
goto aZ
a1:bi=E+1
eR= *_f64(a,uint32(bi<<3)+uint32(_consts[69]))
if base.F64_gt(P,eR)==0{goto a3
}
ap=ao
aq=bi
goto a2
L:if base.F64_eq(i,float64(0))==0{cg=base.F64_div(float64(1),i)
goto M
}
Q=math.Float64frombits(uint64(0x7ff0000000000000))
goto h
d:T=S
goto i
a4:e6= *_f64(a,uint32(e)+168)
e7= *_f64(a,uint32(e)+152)
e8= *_f64(a,uint32(e)+160)
e9= *_f64(a,uint32(e)+176)
aX=base.F64_sub(base.F64_mul(base.F64_add(x,e6),base.F64_div(e7,e8)),e9)
c3=int32(*_u8(a,uint32(e)+184))
if c3!=1{S=aX
goto d
}
if base.F64_eq(aX,float64(0))!=0{goto a5
}
S=base.F64_div(float64(1),aX)
goto d
N:c0= *_i32(a,uint32(e)+148)
if c0==0{goto a4
}
eY= *_f64(a,uint32(e)+152)
eZ= *_f64(a,uint32(e)+160)
q=base.F64_div(base.F64_mul(x,eY),eZ)
goto s
O:ch=base.F64_neg(x)
goto P
Q:cj=float64(17)
goto R
S:c2=Fn37990(m,bm,8469608)
a=m.M
if c2!=0{S=q
goto d
}
if base.F64_lt(q,float64(0))!=0{goto a6
}
R=q
a7:if base.F64_ge(R,float64(55.8))!=0{S=float64(17)
goto d
}
ar=18
as=bj
a8:F=int32(uint32(ar+as)>>1)
e2= *_f64(a,uint32(F<<3)+uint32(_consts[69]))
if base.F64_lt(R,e2)==0{goto a9
}
at=F
au=as
ba:if au<at{ar=at
as=au
goto a8
}
bb:T=base.F64_convert_i32_u(F)
goto i
a6:R=base.F64_neg(q)
goto a7
a9:bn=F+1
e3= *_f64(a,uint32(bn<<3)+uint32(_consts[69]))
if base.F64_gt(R,e3)==0{goto bb
}
at=ar
au=bn
goto ba
a5:T=math.Float64frombits(uint64(0x7ff0000000000000))
goto i
U:if ax!=0{goto bc
}
fd= *_f64(a,uint32(h)+152)
fe= *_f64(a,uint32(h)+160)
r=base.F64_div(base.F64_mul(k,fd),fe)
A:if aw!=0{goto bd
}
fh= *_f64(a,uint32(h)+160)
fi= *_f64(a,uint32(h)+152)
V=base.F64_div(base.F64_mul(r,fh),fi)
goto j
bc:c6=Fn37990(m,ax,8469608)
a=m.M
if c6!=0{r=k
goto A
}
if base.F64_lt(k,float64(0))!=0{goto be
}
ck=k
bf:cl=base.F64_add(ck,float64(0.5))
if base.F64_gt(cl,float64(17))!=0{goto bg
}
cm=cl
bh:bs=base.I32_trunc_sat_f64_s(cm)<<3
fb= *_f64(a,uint32(bs)+uint32(_consts[69]))
fc= *_f64(a,uint32(bs)+uint32(_consts[70]))
r=base.F64_mul(base.F64_add(fb,fc),float64(0.5))
goto A
be:ck=base.F64_neg(k)
goto bf
bg:cm=float64(17)
goto bh
bd:c7=Fn37990(m,aw,8469608)
a=m.M
if c7!=0{aY=r
goto t
}
if base.F64_lt(r,float64(0))!=0{goto bi
}
U=r
bj:if base.F64_ge(U,float64(55.8))!=0{aY=float64(17)
goto t
}
ay=0
az=18
bk:H=int32(uint32(ay+az)>>1)
ff= *_f64(a,uint32(H<<3)+uint32(_consts[69]))
if base.F64_lt(U,ff)==0{goto bl
}
aA=H
aB=ay
bm:if aB<aA{ay=aB
az=aA
goto bk
}
bn:V=base.F64_convert_i32_u(H)
goto j
bi:U=base.F64_neg(r)
goto bj
bl:bt=H+1
fg= *_f64(a,uint32(bt<<3)+uint32(_consts[69]))
if base.F64_gt(U,fg)==0{goto bn
}
aA=az
aB=bt
goto bm
V:if base.F64_eq(k,float64(0))==0{cn=base.F64_div(float64(1),k)
goto W
}
V=math.Float64frombits(uint64(0x7ff0000000000000))
goto j
e:t=X
goto k
bo:fv= *_f64(a,uint32(f)+168)
fw= *_f64(a,uint32(f)+152)
fx= *_f64(a,uint32(f)+160)
fy= *_f64(a,uint32(f)+176)
aZ=base.F64_sub(base.F64_mul(base.F64_add(y,fv),base.F64_div(fw,fx)),fy)
dd=int32(*_u8(a,uint32(f)+184))
if dd!=1{X=aZ
goto e
}
if base.F64_eq(aZ,float64(0))!=0{goto bp
}
X=base.F64_div(float64(1),aZ)
goto e
X:da= *_i32(a,uint32(f)+148)
if da==0{goto bo
}
fn= *_f64(a,uint32(f)+152)
fo= *_f64(a,uint32(f)+160)
s=base.F64_div(base.F64_mul(y,fn),fo)
goto u
Y:co=base.F64_neg(y)
goto Z
aa:cq=float64(17)
goto ab
ac:dc=Fn37990(m,bx,8469608)
a=m.M
if dc!=0{X=s
goto e
}
if base.F64_lt(s,float64(0))!=0{goto bq
}
W=s
br:if base.F64_ge(W,float64(55.8))!=0{X=float64(17)
goto e
}
aC=18
aD=bu
bs:I=int32(uint32(aC+aD)>>1)
fr= *_f64(a,uint32(I<<3)+uint32(_consts[69]))
if base.F64_lt(W,fr)==0{goto bt
}
aE=I
aF=aD
bu:if aF<aE{aC=aE
aD=aF
goto bs
}
bv:t=base.F64_convert_i32_u(I)
goto k
bq:W=base.F64_neg(s)
goto br
bt:by=I+1
fs= *_f64(a,uint32(by<<3)+uint32(_consts[69]))
if base.F64_gt(W,fs)==0{goto bv
}
aE=aC
aF=by
goto bu
bp:t=math.Float64frombits(uint64(0x7ff0000000000000))
goto k
ad:if uint32(bz)<=1021{goto bw
}
Y=base.F64_abs(t)
Z=base.F64_sub(base.F64_add(base.F64_add(Y,float64(4.503599627370496e+15)),float64(-4.503599627370496e+15)),Y)
if base.F64_gt(Z,float64(0.5))!=0{goto bx
}
cr=base.F64_add(Y,Z)
if base.F64_le(Z,float64(-0.5))==0{aa=cr
goto B
}
aa=base.F64_add(cr,float64(1))
B:if cx<0{goto by
}
cs=aa
bz:ct=cs
goto ae
bw:cu=base.F64_mul(t,float64(0))
goto af
bx:aa=base.F64_add(base.F64_add(Y,Z),float64(-1))
goto B
by:cs=base.F64_neg(aa)
goto bz
ag:dl= *_i32(a,uint32(b)+164)
Fn34280(m,dl)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
goto ah
aj:dp= *_i32(a,uint32(b)+192)
fD= *_i64(a,uint32(dp+j<<3))
bG=Fn32039(m,b- -64,fD*base.I64_extend_i32_s(C))
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
aI=Fn34278(m,12)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if aI==0{goto C
}
ds= *_i32(a,uint32(l1)+56)
dt= *_i32(a,uint32(ds+j<<2))
Fn32291(m,b,dt+8,l4)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
Fn32469(m,aI,b,l4)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *_i32(a,uint32(b)+52)
Fn33742(m,dw)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
bH= *_i32(a,uint32(b)+4)
if 0<bH{goto bA
}
bB:dB=int32(*_u8(a,uint32(b)+16))
if dB==0{goto C
}
dC= *_i32(a,uint32(b)+8)
Fn34280(m,dC)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
C:aL=Fn34278(m,112)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if aL!=0{goto bC
}
bD:dG= *_i32(a,uint32(b)+164)
dH= *_i32(a,uint32(l1)+56)
bN=2
dI= *_i32(a,uint32(dH+j<<(uint(bN)%32)))
dJ= *_i32(a,uint32(dI))
*_i32(a,uint32(dG+dJ<<(uint(bN)%32)))=aL
dK=Fn32044(m,bG)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
goto ao
bA:bI=0
aJ=bI
bJ=bI
bK=bH
bE:dy= *_i32(a,uint32(b)+8)
bL= *_i32(a,uint32(dy+aJ))
if bL!=0{goto bF
}
aK=bK
bG:bM=bJ+1
if bM<aK{aJ=aJ+4
bJ=bM
bK=aK
goto bE
}
goto bB
bF:Fn33742(m,bL)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA= *_i32(a,uint32(b)+4)
aK=dA
goto bG
bC:Fn32305(m,aL,bG,aI,l4)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
goto bD
ak:bQ=0
aN=bQ
bR=bQ
bS=bP
bH:dU= *_i32(a,uint32(b)+8)
bT= *_i32(a,uint32(dU+aN))
if bT!=0{goto bI
}
aO=bS
bJ:bU=bR+1
if bU<aO{aN=aN+4
bR=bU
bS=aO
goto bH
}
goto al
bI:Fn33742(m,bT)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW= *_i32(a,uint32(b)+4)
aO=dW
goto bJ
am:Fn32305(m,aP,bO,aM,l4)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
goto an
aq:if v==8{goto bK
}
w=v<<1
bL:if w<=0{aS=bZ
goto w
}
aQ=Fn34278(m,w<<2)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
if aQ==0{aS=bZ
goto w
}
if v<=0{goto D
}
b0= *_i32(a,uint32(l0)+8)
if v<b0{goto bM
}
aR=b0
bN:if aR<w{goto bO
}
b1=w
bP:b2=b1<<2
if b2==0{goto D
}
ed= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aQ,ed,b2)
D:ee=int32(*_u8(a,uint32(l0)+12))
if ee!=0{goto bQ
}
bR:eh=1
*_u8(a,uint32(l0)+12)=uint8(eh)
*_i32(a,uint32(l0)+8)=w
*_i32(a,uint32(l0)+4)=aQ
goto ar
bK:w=32
goto bL
bM:aR=v
goto bN
bO:b1=aR
goto bP
bQ:ef= *_i32(a,uint32(l0)+4)
Fn34280(m,ef)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
goto bR
as:ej=Fn32306(m,K,ea)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto at
au:eo= *_i32(a,uint32(aT))
ep= *_i32(a,uint32(eo)+4)
m.T0[ep].(func(*base.Module,int32))(m,aT)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
goto av
aw:ev= *_i32(a,uint32(b)+192)
Fn34280(m,ev)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
goto x
goto x
}
func Fn34565(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var Y,aS,j,aT,b,e,o,s,Z,aU,aa,t,aV,ab,aW,aX int32
var aY,ac,aZ,ad,u,a0,ae,v,a1,I,af,p,a2,a3,ag,J int32
var a4,a5,w,a6,ah,a7,ai,aj,K,ak,al,a8,L,am,an,a9 int32
var ao,ba,ap,aq,bb,ar,bc,bd,be,f,bf,bg,q,c,k,as int32
var g,bh,bi,N,bj,x,y,bk,bl,at,bm,bn,O,bo,bp,au int32
var av,z,bq,br,bs,bt,aw,bu,bv,A,bw,ax,bx,by,P,bz int32
var bA,bB,B,bC,h,bD,bE,bF,bG,C,bH,ay,bI,az,aA,Q int32
var aB,aC,bJ,R,aD,aE,bK,aF,bL,aG,bM,D,bN,aH,bO,i int32
var l,n,aI,E,bP,bQ,bR,bS,aJ,bT,bU,bV,bW,S,bX,bY int32
var F,aK,bZ,b0,b1,b2,G,b3,H,b4,aL,b5,b6,T,b7,b8 int32
var b9,r,U,ca,cb,aM,aN,cc,cd,aO,ce,aP,cf,cg,ch,ci int32
var aQ,aR,V,W,cj,X,ck,cl,cm,cn,co,cp,cq,d int32
Y=0
aS=m.G0
j=aS-16
m.G0=j
aT= *_i32(a,uint32(l6))
if Y<aT{d=Y
goto a
}
if uint32(l2)<=uint32(l1){goto q
}
b=l1
f:e=b+1
o=int32(*_i8(a,uint32(b)))
s=o&255
if 0<=o{goto r
}
if e==l2{f=e
goto b
}
if 4294967264<=uint32(o){goto s
}
if uint32(o)<4294967234{f=e
goto b
}
bb=int32(*_u8(a,uint32(e)))
ar=(bb^ -128)&255
if 63<uint32(ar){f=e
goto b
}
bc= *_i32(a,uint32(l0)+32)
bd= *_i32(a,uint32(bc))
be=int32(*_u16(a,uint32(bd+s&31<<1)))
q=be+ar
c=b+2
d:k= *_i32(a,uint32(l0)+32)
as= *_i32(a,uint32(k)+4)
g=int32(*_u16(a,uint32(as+q<<1)))
bh=int32(*_u16(a,uint32(l0)+22))
if uint32(bh)<=uint32(g){goto t
}
aH= -1
if l3==0{i=g
l=aH
goto j
}
bO=int32(*_u16(a,uint32(l0)+18))
if uint32(g)<uint32(bO){d=b
goto a
}
i=g
l=aH
j:n=i&65535
aI=int32(*_u16(a,uint32(l0)+10))
if uint32(n)<uint32(aI){goto u
}
if n!=aI{goto v
}
w:if 0<=l{r=l
goto e
}
H=int32(*_u8(a,uint32(b)))
switch b^ -1+c{case 0:r=H
goto e
case 1:goto x
case 2:goto y
case 3:goto z
default:}
k:base.Wasm_trap_unreachable()
for{}
a:m.G0=j+16
return d
q:d=l1
goto a
A:d=c
goto a
r:q=s
c=e
goto d
b:bf= *_i32(a,uint32(l0)+32)
bg= *_i32(a,uint32(bf)+12)
q=bg-1
c=f
goto d
s:if uint32(o)<=4294967279{goto B
}
if 4294967284<uint32(o){f=e
goto b
}
ac=int32(*_u8(a,uint32(e)))
aZ=int32(*_i8(a,uint32(int32(uint32(ac)>>4))+uint32(_consts[71])))
ad=s-240
if int32(uint32(aZ)>>(uint(ad)%32))&1==0{f=e
goto b
}
u=b+2
if u==l2{f=u
goto b
}
a0=int32(*_u8(a,uint32(u)))
ae=(a0^ -128)&255
if 63<uint32(ae){f=u
goto b
}
v=b+3
if v==l2{f=v
goto b
}
a1=int32(*_u8(a,uint32(v)))
I=(a1^ -128)&255
if 63<uint32(I){f=v
goto b
}
af=ac&63|ad<<6
p= *_i32(a,uint32(l0)+32)
a2=int32(*_u16(a,uint32(p)+20))
if uint32(a2)<=uint32(af){goto C
}
ag=af<<12
J=ae<<6|I|ag
a4= *_i32(a,uint32(p)+16)
if a4<=J{goto D
}
w= *_i32(a,uint32(p))
a6=int32(*_u8(a,uint32(p)+22))
if a6!=0{goto E
}
ah=2040
F:a7=int32(*_u16(a,uint32(w+ag>>14<<1+ah)))
ai=int32(*_i16(a,uint32(w+int32(uint32(J)>>8)&62+a7<<1)))
aj=ai&65535
K=int32(uint32(J)>>4)
ak=K&31
if 0<=ai{goto G
}
L=1
am=2
an=w+aj&32767<<(uint(L)%32)+K&24<<(uint(L)%32)+int32(uint32(ak)>>(uint(am)%32))&6
a9=int32(*_u16(a,uint32(an)))
ao=K&7<<(uint(L)%32)
ba=int32(*_u16(a,uint32(an+ao)+2))
ap=a9<<(uint(ao+am)%32)&196608|ba
H:aq=ap+I&15
I:q=aq
c=b+4
goto d
B:Z=s&15
aU=int32(*_u8(a,uint32(Z)+uint32(_consts[72])))
aa=int32(*_u8(a,uint32(e)))
if int32(uint32(aU)>>(uint(int32(uint32(aa)>>5))%32))&1==0{f=e
goto b
}
t=b+2
if t==l2{f=t
goto b
}
aV=int32(*_u8(a,uint32(t)))
ab=(aV^ -128)&255
if 63<uint32(ab){f=t
goto b
}
aW= *_i32(a,uint32(l0)+32)
aX= *_i32(a,uint32(aW))
aY=int32(*_u16(a,uint32(aX+Z<<7+aa&63<<1)))
q=aY+ab
c=b+3
goto d
C:a3= *_i32(a,uint32(p)+12)
q=a3-2
c=b+4
goto d
D:a5= *_i32(a,uint32(p)+12)
aq=a5-2
goto I
E:ah=128
goto F
G:al=1
a8=int32(*_u16(a,uint32(w+ak<<(uint(al)%32)+aj<<(uint(al)%32))))
ap=a8
goto H
g:if uint32(c)<uint32(l2){b=c
goto f
}
goto A
l:switch l3-1{case 0:goto J
case 1:goto K
default:goto g
}
L:ch= *_i32(a,uint32(l0)+36)
ci=int32(*_u16(a,uint32(l0)+22))
aQ=int32(*_u16(a,uint32(l0)+26))
if uint32(n)<uint32(aQ){goto M
}
aR=ci+(i-aQ)
N:V=ch+aR&65534
W=int32(*_u16(a,uint32(V)))
if W&128!=0{goto O
}
X=0
P:if base.B2i32(X&255==0)&base.B2i32(l3==1)!=0{d=b
goto a
}
ck=Fn34548(m,l5,V+2,W&31,1,X&255,int32(uint32(W)>>8),l6)
a=m.M
cl=m.ExcPending
if cl!=0{goto c
}
if ck!=0{goto l
}
d=0
goto a
e:U=r-44032
ca=base.I32_div_s(U,int32(588))
cb=ca+4352
*_u16(a,uint32(j)+10)=uint16(cb)
aM=28
aN=base.I32_div_s(U,aM)
cc=base.I32_rem_s(aN,int32(21))
cd=cc+4449
*_u16(a,uint32(j)+12)=uint16(cd)
aO=U-aN*aM
if aO!=0{goto Q
}
aP=j+14
R:cf=Fn34550(m,l5,j+10,aP,l6)
a=m.M
cg=m.ExcPending
if cg!=0{goto c
}
if cf!=0{goto l
}
d=0
goto a
x:b9=int32(*_u8(a,uint32(e)))
r=b9&63|H&31<<6
goto e
t:bi=int32(*_u16(a,uint32(l0)+30))
if uint32(bi)<=uint32(g){goto S
}
bv=int32(*_u16(a,uint32(l0)+26))
if uint32(bv)<=uint32(g){i=g
l= -1
goto j
}
if l3!=0{d=b
goto a
}
A=int32(*_u8(a,uint32(b)))
switch b^ -1+c{case 0:B=A
goto h
case 1:goto T
case 2:goto U
case 3:goto V
default:goto k
}
S:N=1
bj=base.B2i32(l3!=N)
if 64511<uint32(g){goto W
}
x=0
X:if bj|x&255==0{d=b
goto a
}
y=int32(*_u8(a,uint32(b)))
switch b^ -1+c{case 0:z=y
goto i
case 1:goto Y
case 2:goto Z
case 3:goto aa
default:goto k
}
W:x=int32(uint32(g)>>(uint(N)%32))
goto X
o:if aw==0{goto ab
}
if l3!=N{goto g
}
bu=int32(*_u8(a,uint32(l5)+24))
if 2<=uint32(bu){goto g
}
d=c
goto a
ac:bs=Fn34547(m,l5,av,x&255,l6)
a=m.M
bt=m.ExcPending
if bt!=0{goto c
}
aw=bs
goto o
i:bq=Fn34549(m,l5,z,x&255,l6)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
aw=bq
goto o
aa:bn=int32(*_u8(a,uint32(b)+3))
O=63
bo=int32(*_u8(a,uint32(b)+2))
bp=int32(*_u8(a,uint32(b)+1))
au=bp&O<<12|y&7<<18
av=bn&O|bo&O<<6|au
if 65535<uint32(au){goto ac
}
z=av
goto i
Z:bl=int32(*_u8(a,uint32(b)+2))
at=63
bm=int32(*_u8(a,uint32(b)+1))
z=bl&at|(y<<12&61440|bm&at<<6)
goto i
Y:bk=int32(*_u8(a,uint32(e)))
z=bk&63|y&31<<6
goto i
c:return 0
ab:d=0
goto a
h:bC=int32(*_u16(a,uint32(l0)+24))
h=B+int32(uint32(g)>>3)-bC
if uint32(h)<=65535{goto ad
}
if uint32(h)<=1114111{goto ae
}
bM= *_i32(a,uint32(k)+12)
D=bM-1
m:bN=int32(*_u16(a,uint32(as+D<<1)))
i=bN
l=h
goto j
T:bB=int32(*_u8(a,uint32(e)))
B=bB&63|A&31<<6
goto h
V:by=int32(*_u8(a,uint32(b)+3))
P=63
bz=int32(*_u8(a,uint32(b)+1))
bA=int32(*_u8(a,uint32(b)+2))
B=by&P|(bz&P<<12|A&7<<18|bA&P<<6)
goto h
U:bw=int32(*_u8(a,uint32(b)+2))
ax=63
bx=int32(*_u8(a,uint32(b)+1))
B=bw&ax|(A<<12&61440|bx&ax<<6)
goto h
ad:bD= *_i32(a,uint32(k))
bE=int32(*_u16(a,uint32(bD+int32(uint32(h)>>5)&134217726)))
D=bE+h&63
goto m
ae:bF= *_i32(a,uint32(k)+16)
if bF<=h{goto af
}
C= *_i32(a,uint32(k))
bH=int32(*_u8(a,uint32(k)+22))
if bH!=0{goto ag
}
ay=2040
ah:bI=int32(*_u16(a,uint32(C+h>>14<<1+ay)))
az=int32(*_i16(a,uint32(C+int32(uint32(h)>>8)&62+bI<<1)))
aA=az&65535
Q=int32(uint32(h)>>4)
aB=Q&31
if 0<=az{goto ai
}
R=1
aD=2
aE=C+aA&32767<<(uint(R)%32)+Q&24<<(uint(R)%32)+int32(uint32(aB)>>(uint(aD)%32))&6
bK=int32(*_u16(a,uint32(aE)))
aF=Q&7<<(uint(R)%32)
bL=int32(*_u16(a,uint32(aE+aF)+2))
aG=bK<<(uint(aF+aD)%32)&196608|bL
aj:D=aG+h&15
goto m
af:bG= *_i32(a,uint32(k)+12)
D=bG-2
goto m
ag:ay=128
goto ah
ai:aC=1
bJ=int32(*_u16(a,uint32(C+aB<<(uint(aC)%32)+aA<<(uint(aC)%32))))
aG=bJ
goto aj
u:if l<0{goto ak
}
F=l
al:if 65535<uint32(F){goto am
}
aK=F
an:bZ=Fn34549(m,l5,aK,0,l6)
a=m.M
b0=m.ExcPending
if b0!=0{goto c
}
G=bZ
n:if G!=0{goto l
}
d=0
goto a
am:b1=Fn34547(m,l5,F,0,l6)
a=m.M
b2=m.ExcPending
if b2!=0{goto c
}
G=b1
goto n
ak:E=int32(*_u8(a,uint32(b)))
switch b^ -1+c{case 0:aK=E
goto an
case 1:goto ao
case 2:goto ap
case 3:default:goto k
}
bW=int32(*_u8(a,uint32(b)+3))
S=63
bX=int32(*_u8(a,uint32(b)+1))
bY=int32(*_u8(a,uint32(b)+2))
F=bW&S|(bX&S<<12|E&7<<18|bY&S<<6)
goto al
ap:bS=int32(*_u8(a,uint32(b)+2))
aJ=63
bT=int32(*_u8(a,uint32(b)+1))
bU=Fn34549(m,l5,bS&aJ|(E<<12&61440|bT&aJ<<6),0,l6)
a=m.M
bV=m.ExcPending
if bV!=0{goto c
}
G=bU
goto n
ao:bP=int32(*_u8(a,uint32(e)))
bQ=Fn34549(m,l5,bP&63|E&31<<6,0,l6)
a=m.M
bR=m.ExcPending
if bR!=0{goto c
}
G=bQ
goto n
v:b3=int32(*_u16(a,uint32(l0)+12))
if n!=b3|1{goto L
}
goto w
z:b6=int32(*_u8(a,uint32(b)+3))
T=63
b7=int32(*_u8(a,uint32(b)+1))
b8=int32(*_u8(a,uint32(b)+2))
r=b6&T|(b7&T<<12|H&7<<18|b8&T<<6)
goto e
y:b4=int32(*_u8(a,uint32(b)+2))
aL=63
b5=int32(*_u8(a,uint32(b)+1))
r=b4&aL|(H<<12&61440|b5&aL<<6)
goto e
Q:ce=aO+4519
*_u16(a,uint32(j)+14)=uint16(ce)
aP=j+16
goto R
M:aR=i
goto N
O:cj=int32(*_u8(a,uint32(V-1)))
X=cj
goto P
J:cq=int32(*_u8(a,uint32(l5)+24))
if uint32(cq)<2{goto aq
}
if uint32(c)<uint32(l2){b=c
goto f
}
d=c
goto a
K:if i&1==0{goto g
}
if l4==0{goto ar
}
if n==1{goto as
}
cm=int32(*_u16(a,uint32(l0)+22))
if uint32(n)<uint32(cm){goto p
}
cn=int32(*_u16(a,uint32(l0)+26))
if uint32(cn)<=uint32(n){goto p
}
if uint32(i&6)<3{goto at
}
if uint32(c)<uint32(l2){b=c
goto f
}
d=c
goto a
ar:d=c
goto a
as:d=c
goto a
p:co= *_i32(a,uint32(l0)+36)
cp=int32(*_u16(a,uint32(co+i&65534)))
if uint32(cp)<512{goto au
}
if uint32(c)<uint32(l2){b=c
goto f
}
d=c
goto a
at:d=c
goto a
au:d=c
goto a
aq:d=c
goto a
}
func Fn35203(m*base.Module)int32{a:=m.M
var bD,e,bE,bF,bG,bH,f,bI,at,N,bJ,bK,bL,au,bM,bN int32
var bO,bP,c,n,z,A,B,bQ,d,v,bR,bS,av,aw,ax,C int32
var bT,b,ay,bU,bV,bW,az,bX,bY,aA,bZ,b0,b1,aB,D,b2 int32
var aC,b3,aD,O,b4,b5,b6,b7,P,Q,b8,b9,ca,cb,R,aE int32
var cc,cd,g,ce,aF,cf,aG,cg,aH,S,ch,T,aI,ci,aJ,cj int32
var ck,aK,cl,cm,aL,cn,aM,co,aN,U,cp,V,aO,cq,aP,cr int32
var cs,aQ,ct,t,cu,o,cv,aR,cw,aS,cx,aT,W,cy,X,aU int32
var cz,aV,cA,cB,aW,cC,E,h,cD,i,cE,aX,cF,aY,cG,aZ int32
var Y,cH,Z,a0,cI,a1,cJ,cK,a2,cL,j,p,r,a3,cM,a4 int32
var cN,a5,aa,cO,ab,a6,cP,a7,cQ,cR,a8,cS,a9,cT,ba,cU int32
var bb,ac,cV,ad,bc,cW,bd,cX,cY,be,cZ,ae,c0,q,c1,bf int32
var c2,bg,c3,bh,af,c4,ag,bi,c5,bj,c6,c7,bk,c8,k,u int32
var c9,l,da,bl,db,bm,dc,bn,ah,dd,ai,bo,de,bp,df,dg int32
var bq,dh,s,F,di,dj,dk,br,dl,dm,dn,G,do,dp,dq,bs int32
var dr,ds,dt,bt,H,du,dv,dw,bu,dx,dy,dz,I,dA,dB,dC int32
var bv,dD,dE,dF,w,x,dG,aj,dH,dI,dJ,dK,dL,ak,dM,dN int32
var dO,dP,dQ,y,al,dR,dS,dT,dU,dV,dW,dX,dY,dZ,J,d0 int32
var bw,d1,bx,am,d2,d3,d4,d5,an,ao,d6,d7,d8,d9,ap,by int32
var ea,eb,ec,ed,bz,ee,ef,K,aq,eg,bA,ar,bB,eh,ei,L int32
var ej,as,ek int32
var bC int64
_,_,_,_,_,_,_,_,_,_,_,_=dj,dp,dv,dB,dI,dN,dU,dW,dY,ea,ec,ee
bD=m.G0
e=bD-192
m.G0=e
bE= *(*int32)(unsafe.Add(a,_consts[73]))
if bE==2{as=e
goto s
}
bF=Fn35370(m,28251260)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF==0{as=e
goto s
}
*_i32(a,uint32(e)+12)=0
Fn34999(m,13,22834)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
f=Fn34278(m,56)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if f==0{L=e
goto e
}
at=0
*_i32(a,uint32(f))=at
N=f+4
Fn35243(m,N,20637,20638,at,e+12)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK= *_i32(a,uint32(e)+12)
if bK<=0{goto D
}
E:au= *_i32(a,uint32(f))
if au!=0{goto F
}
G:Fn33742(m,f)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
L=e
e:Fn35371(m,28251260)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
as=L
s:ek= *(*int32)(unsafe.Add(a,_consts[74]))
m.G0=as+192
return ek
a:return 0
H:bO= *_i32(a,uint32(f))
*_i32(a,uint32(bO)+20)=22836
bP= *_i32(a,uint32(e)+12)
if bP<=0{goto I
}
bA=e
ar=f
J:bB= *_i32(a,uint32(ar))
if bB!=0{goto K
}
t:Fn33742(m,ar)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
L=bA
goto e
D: *_i32(a,uint32(f))=N
*_i32(a,uint32(N)+16)=20621
bL= *_i32(a,uint32(e)+12)
if bL<=0{goto H
}
goto E
F:Fn35245(m,au)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto G
L: *(*int32)(unsafe.Add(a,_consts[74]))=aq
L=K
goto e
I:c=e
n=f
z=e+22
A=e+134
B=0
M:bQ= *_i32(a,uint32(B)+uint32(_consts[75]))
d=c+128
v= *_i32(a,uint32(B)+uint32(_consts[76]))
bR=2
*_u16(a,uint32(d)+4)=uint16(bR)
*_i32(a,uint32(d))=26254004
if uint32(v)<=65535{goto N
}
if 1114111<uint32(v){goto O
}
bS=int32(uint32(v)>>10)-10304
*_u16(a,uint32(d)+6)=uint16(bS)
av=v&1023| -9216
aw=8
ax=66
P: *_u16(a,uint32(d+aw))=uint16(av)
*_u16(a,uint32(d)+4)=uint16(ax)
O:C=Fn34834(m,bQ)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if C==0{goto u
}
b=c+80
ay=0
*_i32(a,uint32(b)+44)=ay
*_i32(a,uint32(b)+16)=C
*_i32(a,uint32(b))=26273368
if C==ay{goto Q
}
bU=Fn35421(m,C)
a=m.M
*_i32(a,uint32(b)+20)=bU-1
bV= *_i32(a,uint32(b)+16)
bW=Fn35401(m,bV)
a=m.M
*_i32(a,uint32(b)+40)=bW
az=0
*_i32(a,uint32(b)+32)=az
*_i64(a,uint32(b)+24)= -4294967296
bX= *_i32(a,uint32(b)+20)
if bX<az{goto v
}
bY= *_i32(a,uint32(b)+16)
aA=0
bZ=Fn35423(m,bY,aA)
a=m.M
*_i32(a,uint32(b)+32)=bZ
b0= *_i32(a,uint32(b)+16)
b1=Fn35422(m,b0,aA)
a=m.M
*_i32(a,uint32(b)+28)=b1
v:aB=0
*_i32(a,uint32(b)+12)=aB
*_i32(a,uint32(b)+36)=aB
D= *_i32(a,uint32(b)+32)
b2= *_i32(a,uint32(b)+28)
if D<=b2{goto R
}
aC= *_i32(a,uint32(b)+24)
b3= *_i32(a,uint32(b)+20)
if aC<b3{goto S
}
Q= *_i32(a,uint32(b)+36)
b8= *_i32(a,uint32(b)+40)
if b8<=Q{aE=0
goto T
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=Q+1
b9= *_i32(a,uint32(b)+16)
ca= *_i32(a,uint32(b9)+44)
cb=Fn35883(m,ca,Q)
a=m.M
R=cb
w: *_i32(a,uint32(b)+12)=R
aE=1
T:if aE!=0{goto x
}
U:ea=Fn35724(m,b)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=Fn35521(m,d)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
bz=B+8
if bz!=40{B=bz
goto M
}
K=c
aq=n
V:eg= *_i32(a,uint32(K)+12)
if eg<=0{goto L
}
bA=K
ar=aq
goto J
W:ee=Fn35521(m,d)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
K=c
aq=n
goto V
u:goto W
N:av=v
aw=6
ax=34
goto P
Q: *_i32(a,uint32(b)+40)=0
bC=4294967295
*_i64(a,uint32(b)+20)=bC
*_i64(a,uint32(b)+28)=bC
goto v
R: *_i32(a,uint32(b)+8)=D
*_i32(a,uint32(b)+4)=D
*_i32(a,uint32(b)+32)=D+1
R=0
goto w
S:aD=1
O=aC+aD
*_i32(a,uint32(b)+24)=O
b4= *_i32(a,uint32(b)+16)
b5=Fn35423(m,b4,O)
a=m.M
*_i32(a,uint32(b)+32)=b5
b6= *_i32(a,uint32(b)+16)
b7=Fn35422(m,b6,O)
a=m.M
*_i32(a,uint32(b)+28)=b7
P= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=P
*_i32(a,uint32(b)+4)=P
*_i32(a,uint32(b)+32)=P+aD
R=0
goto w
x:cc=Fn35727(m,b)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
g=Fn35514(m,c+16,cc)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
aF=int32(*_u16(a,uint32(c)+20))
if aF&1!=0{goto X
}
aG=int32(*_u16(a,uint32(c)+132))
if aG&1!=0{goto f
}
cg= *_i32(a,uint32(c)+24)
aH=base.I32_extend16_s(aF)
if aH<0{goto Y
}
S=aH>>5
Z:ch= *_i32(a,uint32(c)+136)
T=base.I32_extend16_s(aG)
if T<0{goto aa
}
aI=T>>5
ab:if S!=aI{goto f
}
ci= *_i32(a,uint32(c)+144)
if T&2!=0{goto ac
}
aJ=ci
ad:cj= *_i32(a,uint32(g)+16)
ck=int32(*_u16(a,uint32(g)+4))
if ck&2!=0{goto ae
}
aK=cj
af:cl=Fn37983(m,aK,aJ,S<<1)
a=m.M
if cl==0{goto g
}
f:cm= *_i32(a,uint32(c)+12)
if 0<cm{goto y
}
aL=int32(*_u16(a,uint32(c)+132))
if aL&1!=0{goto ag
}
aM=int32(*_u16(a,uint32(c)+20))
if aM&1!=0{goto h
}
co= *_i32(a,uint32(c)+136)
aN=base.I32_extend16_s(aL)
if aN<0{goto ah
}
U=aN>>5
ai:cp= *_i32(a,uint32(c)+24)
V=base.I32_extend16_s(aM)
if V<0{goto aj
}
aO=V>>5
ak:if U!=aO{goto h
}
cq= *_i32(a,uint32(c)+32)
if V&2!=0{goto al
}
aP=cq
am:cr= *_i32(a,uint32(d)+16)
cs=int32(*_u16(a,uint32(d)+4))
if cs&2!=0{goto an
}
aQ=cr
ao:ct=Fn37983(m,aQ,aP,U<<1)
a=m.M
if ct==0{goto b
}
h:t=0
cu= *_i32(a,uint32(n))
o=Fn35250(m,cu,d)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if o==0{E=d
h=t
goto i
}
aR=int32(*_u16(a,uint32(o)+4))
if aR&1!=0{goto ap
}
aS=int32(*_u16(a,uint32(c)+132))
if aS&1!=0{goto j
}
cx= *_i32(a,uint32(o)+8)
aT=base.I32_extend16_s(aR)
if aT<0{goto aq
}
W=aT>>5
ar:cy= *_i32(a,uint32(c)+136)
X=base.I32_extend16_s(aS)
if X<0{goto as
}
aU=X>>5
at:if W!=aU{goto j
}
cz= *_i32(a,uint32(c)+144)
if X&2!=0{goto au
}
aV=cz
av:cA= *_i32(a,uint32(o)+16)
cB=int32(*_u16(a,uint32(o)+4))
if cB&2!=0{goto aw
}
aW=cA
ax:cC=Fn37983(m,aW,aV,W<<1)
a=m.M
if cC==0{E=d
h=t
goto i
}
j:E=o
h=o
i:cD= *_i32(a,uint32(n))
i=Fn35250(m,cD,g)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if i==0{s=t
goto k
}
aX=int32(*_u16(a,uint32(i)+4))
if aX&1!=0{goto ay
}
aY=int32(*_u16(a,uint32(c)+20))
if aY&1!=0{goto l
}
cG= *_i32(a,uint32(i)+8)
aZ=base.I32_extend16_s(aX)
if aZ<0{goto az
}
Y=aZ>>5
aA:cH= *_i32(a,uint32(c)+24)
Z=base.I32_extend16_s(aY)
if Z<0{goto aB
}
a0=Z>>5
aC:if Y!=a0{goto l
}
cI= *_i32(a,uint32(c)+32)
if Z&2!=0{goto aD
}
a1=cI
aE:cJ= *_i32(a,uint32(i)+16)
cK=int32(*_u16(a,uint32(i)+4))
if cK&2!=0{goto aF
}
a2=cJ
aG:cL=Fn37983(m,a2,a1,Y<<1)
a=m.M
if cL==0{s=t
goto k
}
l:if h==0{bt=i
goto aH
}
j=i
p=h
r=E
m:a3=int32(*_u16(a,uint32(p)+4))
if a3&1!=0{goto aI
}
a4=int32(*_u16(a,uint32(c)+20))
if a4&1!=0{goto n
}
cN= *_i32(a,uint32(p)+8)
a5=base.I32_extend16_s(a3)
if a5<0{goto aJ
}
aa=a5>>5
aK:cO= *_i32(a,uint32(c)+24)
ab=base.I32_extend16_s(a4)
if ab<0{goto aL
}
a6=ab>>5
aM:if aa!=a6{goto n
}
cP= *_i32(a,uint32(c)+32)
if ab&2!=0{goto aN
}
a7=cP
aO:cQ= *_i32(a,uint32(p)+16)
cR=int32(*_u16(a,uint32(p)+4))
if cR&2!=0{goto aP
}
a8=cQ
aQ:cS=Fn37983(m,a8,a7,aa<<1)
a=m.M
if cS==0{goto b
}
n:a9=int32(*_u16(a,uint32(j)+4))
if a9&1!=0{goto aR
}
ba=int32(*_u16(a,uint32(c)+132))
if ba&1!=0{goto o
}
cU= *_i32(a,uint32(j)+8)
bb=base.I32_extend16_s(a9)
if bb<0{goto aS
}
ac=bb>>5
aT:cV= *_i32(a,uint32(c)+136)
ad=base.I32_extend16_s(ba)
if ad<0{goto aU
}
bc=ad>>5
aV:if ac!=bc{goto o
}
cW= *_i32(a,uint32(c)+144)
if ad&2!=0{goto aW
}
bd=cW
aX:cX= *_i32(a,uint32(j)+16)
cY=int32(*_u16(a,uint32(j)+4))
if cY&2!=0{goto aY
}
be=cX
aZ:cZ=Fn37983(m,be,bd,ac<<1)
a=m.M
if cZ==0{goto b
}
o:ae=0
c0= *_i32(a,uint32(n))
q=Fn35250(m,c0,r)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if q==0{k=ae
u=r
goto p
}
bf=int32(*_u16(a,uint32(q)+4))
if bf&1!=0{goto a0
}
bg=int32(*_u16(a,uint32(c)+132))
if bg&1!=0{goto q
}
c3= *_i32(a,uint32(q)+8)
bh=base.I32_extend16_s(bf)
if bh<0{goto a1
}
af=bh>>5
a2:c4= *_i32(a,uint32(c)+136)
ag=base.I32_extend16_s(bg)
if ag<0{goto a3
}
bi=ag>>5
a4:if af!=bi{goto q
}
c5= *_i32(a,uint32(c)+144)
if ag&2!=0{goto a5
}
bj=c5
a6:c6= *_i32(a,uint32(q)+16)
c7=int32(*_u16(a,uint32(q)+4))
if c7&2!=0{goto a7
}
bk=c6
a8:c8=Fn37983(m,bk,bj,af<<1)
a=m.M
if c8==0{k=ae
u=r
goto p
}
q:k=q
u=q
p:c9= *_i32(a,uint32(n))
l=Fn35250(m,c9,j)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if l==0{goto c
}
bl=int32(*_u16(a,uint32(l)+4))
if bl&1!=0{goto a9
}
bm=int32(*_u16(a,uint32(c)+20))
if bm&1!=0{goto z
}
dc= *_i32(a,uint32(l)+8)
bn=base.I32_extend16_s(bl)
if bn<0{goto ba
}
ah=bn>>5
bb:dd= *_i32(a,uint32(c)+24)
ai=base.I32_extend16_s(bm)
if ai<0{goto bc
}
bo=ai>>5
bd:if ah!=bo{goto z
}
de= *_i32(a,uint32(c)+32)
if ai&2!=0{goto be
}
bp=de
bf:df= *_i32(a,uint32(l)+16)
dg=int32(*_u16(a,uint32(l)+4))
if dg&2!=0{goto bg
}
bq=df
bh:dh=Fn37983(m,bq,bp,ah<<1)
a=m.M
if k==0{goto c
}
if base.B2i32(dh==0)==0{j=l
p=k
r=u
goto m
}
c:s=i
k:if s|h==0{goto bi
}
if s==0{goto bj
}
if h!=0{goto bk
}
bt=s
aH:H=Fn34278(m,64)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
if H!=0{goto bl
}
bm:bu=Fn34278(m,64)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if bu==0{y=H
goto d
}
dy=Fn35514(m,bu,d)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
w=H
x=dy
r:if w==0{goto bn
}
dG= *_i32(a,uint32(n))
aj=Fn34278(m,64)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
if aj!=0{goto bo
}
bp:Fn35252(m,dG,aj,w,c+12)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
dL= *_i32(a,uint32(n))
ak=Fn34278(m,64)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
if ak!=0{goto bq
}
br:Fn35252(m,dL,ak,x,c+12)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
b:dQ= *_i32(a,uint32(c)+12)
if dQ<=0{goto g
}
y:dU=Fn35521(m,g)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW=Fn35724(m,b)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
goto u
g:dY=Fn35521(m,g)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
J= *_i32(a,uint32(b)+32)
d0= *_i32(a,uint32(b)+28)
if J<=d0{goto bs
}
bw= *_i32(a,uint32(b)+24)
d1= *_i32(a,uint32(b)+20)
if bw<d1{goto bt
}
ao= *_i32(a,uint32(b)+36)
d6= *_i32(a,uint32(b)+40)
if d6<=ao{by=0
goto bu
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=ao+1
d7= *_i32(a,uint32(b)+16)
d8= *_i32(a,uint32(d7)+44)
d9=Fn35883(m,d8,ao)
a=m.M
ap=d9
A: *_i32(a,uint32(b)+12)=ap
by=1
bu:if by!=0{goto x
}
goto U
X:cf=int32(*_u16(a,uint32(c)+132))
if cf&1==0{goto f
}
goto g
Y:S=cg
goto Z
aa:aI=ch
goto ab
ac:aJ=A
goto ad
ae:aK=g+6
goto af
B: *_i32(a,uint32(c)+12)=7
goto y
C:dR= *_i32(a,uint32(al))
dS= *_i32(a,uint32(dR)+4)
m.T0[dS].(func(*base.Module,int32))(m,al)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
goto B
d:if y==0{goto B
}
al=y
goto C
ag:cn=int32(*_u16(a,uint32(c)+20))
if cn&1==0{goto h
}
goto b
ah:U=co
goto ai
aj:aO=cp
goto ak
al:aP=z
goto am
an:aQ=c+134
goto ao
ap:cw=int32(*_u16(a,uint32(c)+132))
if cw&1==0{goto j
}
E=d
h=t
goto i
aq:W=cx
goto ar
as:aU=cy
goto at
au:aV=A
goto av
aw:aW=o+6
goto ax
bk:I=Fn34278(m,64)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if I!=0{goto bv
}
bw:bv=Fn34278(m,64)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
if bv==0{y=I
goto d
}
dE=Fn35514(m,bv,h)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
w=I
x=dE
goto r
ay:cF=int32(*_u16(a,uint32(c)+20))
if cF&1==0{goto l
}
s=t
goto k
az:Y=cG
goto aA
aB:a0=cH
goto aC
aD:a1=z
goto aE
aF:a2=i+6
goto aG
aI:cM=int32(*_u16(a,uint32(c)+20))
if cM&1==0{goto n
}
goto b
aJ:aa=cN
goto aK
aL:a6=cO
goto aM
aN:a7=z
goto aO
aP:a8=p+6
goto aQ
aR:cT=int32(*_u16(a,uint32(c)+132))
if cT&1==0{goto o
}
goto b
aS:ac=cU
goto aT
aU:bc=cV
goto aV
aW:bd=A
goto aX
aY:be=j+6
goto aZ
a0:c2=int32(*_u16(a,uint32(c)+132))
if c2&1==0{goto q
}
k=ae
u=r
goto p
a1:af=c3
goto a2
a3:bi=c4
goto a4
a5:bj=A
goto a6
a7:bk=q+6
goto a8
a9:if k==0{goto c
}
db=int32(*_u16(a,uint32(c)+20))
if db&1==0{j=l
p=k
r=u
goto m
}
goto c
z:if k!=0{j=l
p=k
r=u
goto m
}
goto c
ba:ah=dc
goto bb
bc:bo=dd
goto bd
be:bp=z
goto bf
bg:bq=l+6
goto bh
bi:F=Fn34278(m,64)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if F!=0{goto bx
}
by:br=Fn34278(m,64)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
if br==0{y=F
goto d
}
dm=Fn35514(m,br,d)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
w=F
x=dm
goto r
bx:dj=Fn35514(m,F,g)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
goto by
bj:G=Fn34278(m,64)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if G!=0{goto bz
}
bA:bs=Fn34278(m,64)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
if bs==0{y=G
goto d
}
ds=Fn35514(m,bs,h)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
w=G
x=ds
goto r
bz:dp=Fn35514(m,G,g)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
goto bA
bl:dv=Fn35514(m,H,bt)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
goto bm
bv:dB=Fn35514(m,I,s)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
goto bw
bn:al=x
goto C
bo:dI=Fn35514(m,aj,d)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
goto bp
bq:dN=Fn35514(m,ak,g)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto br
bs: *_i32(a,uint32(b)+8)=J
*_i32(a,uint32(b)+4)=J
*_i32(a,uint32(b)+32)=J+1
ap=0
goto A
bt:bx=1
am=bw+bx
*_i32(a,uint32(b)+24)=am
d2= *_i32(a,uint32(b)+16)
d3=Fn35423(m,d2,am)
a=m.M
*_i32(a,uint32(b)+32)=d3
d4= *_i32(a,uint32(b)+16)
d5=Fn35422(m,d4,am)
a=m.M
*_i32(a,uint32(b)+28)=d5
an= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=an
*_i32(a,uint32(b)+4)=an
*_i32(a,uint32(b)+32)=an+bx
ap=0
goto A
K:Fn35245(m,bB)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto t
goto t
}
func Fn37210(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,cb,cc,cd,o,af,aS,ce,ag,aT,cf,ah,ai,aU,cg,aj int32
var ak,ch,ci,al,aV,cj,am,an,ck,D,E,aW,aX,aY,cl,aZ int32
var a0,cm,F,a1,a2,s,cn,G,H,a3,a4,a5,co,a6,a7,cp int32
var k,I,cq,ao,cr,a8,a9,J,cs,ct,cu,cv,cw,cx,cy,cz int32
var cA,cB,cC,cD,cE,ba,cF,cG,cH,K,L,bb,bc,bd,cI,be int32
var bf,cJ,t,cK,cL,cM,cN,cO,bg,bh,cP,cQ,cR,cS,p,cT int32
var bi,cU,ap,bj,cV,aq,ar,cW,N,O,bk,bl,bm,cX,bn,bo int32
var cY,u,cZ,bp,c0,c1,c2,as,bq,c3,i,at,v,c4,br,c5 int32
var c6,c7,c8,l,bs,c9,au,P,da,av,db,dc,Q,bt,bu,dd int32
var aw,de,df,dg,ax,dh,di,dj,bv,ay,dk,dl,w,bw,dm,dn int32
var do,dp,dq,d,bx,by,dr,bz,ds,dt,du,dv,dw,dx,dy,dz int32
var R,dA,S,bA,dB,b,T,dC,dD,U,bB,bC,dE,bD,dF,bE int32
var V,bF,W,az,aA,bG,dG,bH,x,bI,dH,dI,dJ,e,dK,dL int32
var dM,dN,dO,X,aB,dP,aC,bJ,aD,bK,bL,aE,dQ,Y,bM,Z int32
var dR,bN,bO,dS,dT,bP,bQ,q,y,dU,bR,bS,bT,aF,bU,aG int32
var dV,f,dW,bV,dX,dY,bW,dZ,d0,g,d1,aH,d2,bX,aI,aJ int32
var aK,bY,d3,bZ,z,d4,d5,n,d6,aa,d7,c,aL,b0,d8,d9 int32
var ea,eb,b1,aM,b2,aN,ab,b3,b4,A,ec,b5,b6,aO,b7,b8 int32
var ed,ee,ac,ef,eg,eh,aP,r,ei,ad,ej,b9,ek,ae,el,em int32
var en,eo,ep,aQ,eq,er,j,es,et,ca,eu,ev,ew,B,C,ex int32
var ey,ez,eA,eB,eC int32
var aR,eD int64
_=dN
h=0
cb=m.G0
cc=m.G4
if cb-cc<65536{goto M
}
cd=m.G0
o=cd-32
m.G0=o
if uint32(l1-3)<=4294967293{goto N
}
ah= *_i32(a,uint32(l0)+16)
if ah==0{goto O
}
if l1==2{goto P
}
a2=ah
s=h
Q:cn= *_i32(a,uint32(a2))
if cn!=1{p=s
goto o
}
G=0
if l0==G{k=G
goto p
}
H= *_i32(a,uint32(l0)+20)
if H<=0{k=G
goto p
}
a3=1
a4=H-a3
*_i32(a,uint32(l0)+20)=a4
a5= *_i32(a,uint32(l0)+28)
if H!=a3{goto R
}
a6=G
S: *_i32(a,uint32(l0)+16)=a6
a7=a5+a4<<2
cp= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=0
k=cp
p:I=Fn16163(m,0)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if k!=0{goto T
}
U:if s!=0{goto V
}
W:Fn16145(m,l0,I)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
d:m.G0=o+32
return
M:base.Wasm_trap_unreachable()
for{}
N:af=0
if l0==af{ag=af
goto q
}
aS= *_i32(a,uint32(l0)+12)
if aS==0{ag=af
goto q
}
ce= *_i32(a,uint32(aS)+100)
ag=ce
q: *_i32(a,uint32(o))=l1
aT=0
Fn37099(m,ag,aT,aT,9770631,o)
a=m.M
cf=m.ExcPending
if cf==0{*_i32(a,uint32(l0)+8)=12
goto d
}
a:return
O:ai=0
if l0==ai{aj=ai
goto r
}
aU= *_i32(a,uint32(l0)+12)
if aU==0{aj=ai
goto r
}
cg= *_i32(a,uint32(aU)+100)
aj=cg
r:ak=0
Fn37099(m,aj,ak,ak,9757955,ak)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto d
o:Fn16215(m,l0,1)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
bi= *_i32(a,uint32(l0)+16)
if bi!=0{goto X
}
Y:ap=0
if l0==ap{aq=ap
goto s
}
bj= *_i32(a,uint32(l0)+12)
if bj==0{aq=ap
goto s
}
cV= *_i32(a,uint32(bj)+100)
aq=cV
s:ar=0
Fn37099(m,aq,ar,ar,9756423,ar)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
if p!=0{goto t
}
goto d
P:ci= *_i32(a,uint32(ah))
if ci!=1{goto Z
}
D=0
if l0==D{F=D
goto u
}
E= *_i32(a,uint32(l0)+20)
if E<=0{F=D
goto u
}
aW=1
aX=E-aW
*_i32(a,uint32(l0)+20)=aX
aY= *_i32(a,uint32(l0)+28)
if E!=aW{goto aa
}
aZ=D
ab: *_i32(a,uint32(l0)+16)=aZ
a0=aY+aX<<2
cm= *_i32(a,uint32(a0))
*_i32(a,uint32(a0))=0
F=cm
u:a1= *_i32(a,uint32(l0)+16)
if a1==0{p=F
goto o
}
a2=a1
s=F
goto Q
Z:al=0
if l0==al{am=al
goto v
}
aV= *_i32(a,uint32(l0)+12)
if aV==0{am=al
goto v
}
cj= *_i32(a,uint32(aV)+100)
am=cj
v:an=0
Fn37099(m,am,an,an,9727631,an)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(l0)+8)=11
goto d
aa:cl= *_i32(a,uint32(aY+E<<2-8))
aZ=cl
goto ab
R:co= *_i32(a,uint32(a5+H<<2-8))
a6=co
goto S
T:ao= *_i32(a,uint32(k)+4)
if ao==0{goto f
}
if I==0{goto f
}
cr= *_i32(a,uint32(ao))
if cr<=0{goto f
}
a8=h
a9=ao
J=0
ac:cs= *_i32(a,uint32(a9)+8)
ct= *_i32(a,uint32(cs+J))
cu=Fn16163(m,ct)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn16145(m,l0,cu)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn16215(m,l0,1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if base.B2i32(l1!=2)==0{goto ad
}
cA= *_i32(a,uint32(k)+4)
cB= *_i32(a,uint32(cA)+8)
cC= *_i32(a,uint32(cB+J))
cD=Fn16163(m,cC)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
ba=cD
ae:Fn16145(m,l0,ba)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(l0)+8)
if cG!=0{goto f
}
Fn37210(m,l0,2)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
K=0
if l0==K{t=K
goto w
}
L= *_i32(a,uint32(l0)+20)
if L<=0{t=K
goto w
}
bb=1
bc=L-bb
*_i32(a,uint32(l0)+20)=bc
bd= *_i32(a,uint32(l0)+28)
if L!=bb{goto af
}
be=K
ag: *_i32(a,uint32(l0)+16)=be
bf=bd+bc<<2
cJ= *_i32(a,uint32(bf))
*_i32(a,uint32(bf))=0
t=cJ
w:if t!=0{goto ah
}
ai:bg=a8+1
bh= *_i32(a,uint32(k)+4)
cP= *_i32(a,uint32(bh))
if bg<cP{a8=bg
a9=bh
J=J+4
goto ac
}
f:Fn16142(m,k)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
goto U
ad:cy=Fn16170(m,s)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
ba=cy
goto ae
af:cI= *_i32(a,uint32(bd+L<<2-8))
be=cI
goto ag
ah:cK= *_i32(a,uint32(I)+4)
cL= *_i32(a,uint32(t)+4)
cM=Fn16162(m,cK,cL)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
*_i32(a,uint32(I)+4)=cM
Fn16142(m,t)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto ai
V:Fn16142(m,s)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto W
t:Fn16142(m,p)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
goto d
aj:N=0
if l0==N{u=N
goto x
}
O= *_i32(a,uint32(l0)+20)
if O<=0{u=N
goto x
}
bk=1
bl=O-bk
*_i32(a,uint32(l0)+20)=bl
bm= *_i32(a,uint32(l0)+28)
if O!=bk{goto ak
}
bn=N
al: *_i32(a,uint32(l0)+16)=bn
bo=bm+bl<<2
cY= *_i32(a,uint32(bo))
*_i32(a,uint32(bo))=0
u=cY
x:cZ= *_i32(a,uint32(u)+24)
if cZ==0{goto am
}
as=0
if l0==as{i=as
goto y
}
bq= *_i32(a,uint32(l0)+12)
if bq==0{i=as
goto y
}
c3= *_i32(a,uint32(bq)+100)
i=c3
y:at= *_i32(a,uint32(u)+24)
v=Fn15461(m,at)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if v==0{goto an
}
l= *_i32(a,uint32(v)+32)
if l!=0{goto ao
}
au=at
P=h
ap:Fn15450(m,v)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if p==0{goto e
}
av= *_i32(a,uint32(p)+4)
if av==0{goto e
}
db= *_i32(a,uint32(av))
if db<=0{goto e
}
dc= *_i32(a,uint32(av)+8)
Q= *_i32(a,uint32(dc))
if Q==0{goto e
}
bt= *_i32(a,uint32(Q)+4)
if 13<uint32(bt){goto e
}
bu=int32(1)<<(uint(bt)%32)
if bu&8986==0{goto aq
}
aw=Q
ar:de= *_i32(a,uint32(aw)+32)
df=Fn15426(m,de,aw)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
w=df
z:bw=Fn15468(m,au,w)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
if w==0{d=bw
goto A
}
dn= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[dn].(func(*base.Module,int32))(m,w)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
d=bw
A:if d==0{goto as
}
R=0
dA=m.G0
S=dA-16
m.G0=S
if l0==R{b=R
goto B
}
bA= *_i32(a,uint32(l0)+12)
if bA==0{b=R
goto B
}
dB= *_i32(a,uint32(bA)+100)
b=dB
B:if b==0{goto at
}
dD=m.G0
U=dD-16
m.G0=U
if b==0{g=h
goto b
}
if d==0{g=h
goto b
}
bB= *_i32(a,uint32(b)+152)
if bB==0{goto C
}
bC=Fn37256(m,bB,b,d)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if 0<bC{goto C
}
if bC!=0{g=h
goto b
}
*_i32(a,uint32(U))=d
bD=0
Fn37099(m,b,bD,bD,9768986,U)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
g=h
b:m.G0=U+16
if g==0{goto au
}
eh= *_i32(a,uint32(g)+8)
aP=eh
av:if l==0{goto aw
}
r=Fn16179(m,aP)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
if r==0{goto ax
}
b9= *_i32(a,uint32(l0)+12)
ek= *_i32(a,uint32(b9)+204)
*_i32(a,uint32(r)+204)=ek
eD= *_i64(a,uint32(b9)+208)
*_i64(a,uint32(r)+208)=eD
ae=Fn16273(m,l,r)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em= *_i32(a,uint32(l0)+12)
en= *_i32(a,uint32(r)+208)
*_i32(a,uint32(em)+208)=en
Fn16180(m,r)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if ae==0{goto ay
}
ep= *_i32(a,uint32(ae))
if ep==1{ca=ae
goto az
}
*_i32(a,uint32(S))=l
aQ=0
Fn37099(m,b,aQ,aQ,9733714,S)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
Fn16142(m,ae)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
j=aQ
c:es=Fn16163(m,j)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
ca=es
az:Fn16145(m,l0,ca)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
m.G0=S+16
ev= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[ev].(func(*base.Module,int32))(m,d)
a=m.M
ew=m.ExcPending
if ew!=0{goto a
}
B=l
C=P
g:ex= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[ex].(func(*base.Module,int32))(m,C)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
ez= *(*int32)(unsafe.Add(a,_consts[47]))
m.T0[ez].(func(*base.Module,int32))(m,B)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
Fn16142(m,u)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
if p==0{goto d
}
goto t
X:cU= *_i32(a,uint32(bi))
if cU==4{goto aj
}
goto Y
ak:cX= *_i32(a,uint32(bm+O<<2-8))
bn=cX
goto al
am:bp=0
c0=Fn16163(m,bp)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
Fn16145(m,l0,c0)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
B=bp
C=h
goto g
an: *_i32(a,uint32(o)+16)=at
br=0
Fn37099(m,i,br,br,9827588,o+16)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=Fn16163(m,0)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
Fn16145(m,l0,c6)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
B=0
C=h
goto g
ao: *_i32(a,uint32(v)+32)=0
bs=Fn15463(m,v)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
au=bs
P=bs
goto ap
l:dp=Fn15468(m,au,0)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
d=dp
goto A
e:if i==0{goto l
}
ax= *_i32(a,uint32(i)+100)
if ax!=0{goto aA
}
bv= *_i32(a,uint32(i))
if bv==0{goto l
}
ay= *_i32(a,uint32(bv)+16)
if ay==0{goto l
}
dk=Fn15426(m,ay,ay)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
w=dk
goto z
aq:if bu&132==0{goto e
}
dd= *_i32(a,uint32(Q)+20)
aw=dd
goto ar
aA:dh= *_i32(a,uint32(ax)+32)
di=Fn15426(m,dh,ax)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
w=di
goto z
as:if i==0{goto h
}
bx= *_i32(a,uint32(i))
if bx==0{goto h
}
by= *_i32(a,uint32(bx)+16)
if by==0{goto h
}
dr= *_i32(a,uint32(by)+72)
if 0==dr{goto aB
}
bz=0
aC:if bz==0{goto h
}
ds= *_i32(a,uint32(i))
dt= *_i32(a,uint32(ds)+16)
du=Fn16163(m,dt)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
Fn16145(m,l0,du)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
B=l
C=P
goto g
h:dx=Fn16163(m,0)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
Fn16145(m,l0,dx)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
B=l
C=P
goto g
aB:bz=1
goto aC
at:T=0
Fn37099(m,T,T,T,9775808,T)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
j=R
goto c
C:bE= *_i32(a,uint32(b)+64)
if bE!=0{goto aD
}
aE:dH= *_i32(a,uint32(b)+204)
dI= *_i32(a,uint32(b)+200)
dJ= *(*int32)(unsafe.Add(a,_consts[77]))
e=m.T0[dJ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,dH,dI,b,2)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if e==0{g=0
goto b
}
dL= *_i32(a,uint32(b)+104)
if dL!=0{goto aF
}
aG:X=0
if b==X{Y=X
goto m
}
aB= *_i32(a,uint32(b))
if aB==0{Y=X
goto m
}
dP= *_i32(a,uint32(aB)+20)
if dP==0{goto aH
}
aI:Y=1
m:if Y!=0{goto aJ
}
aK:dT= *_i32(a,uint32(b)+192)
if dT==0{goto aL
}
aM:dV= *(*int32)(unsafe.Add(a,_consts[48]))
f=m.T0[dV].(func(*base.Module,int32)int32)(m,28)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
if f==0{goto aN
}
aR=0
*_i64(a,uint32(f)+8)=aR
*_i32(a,uint32(f)+24)=0
*_i64(a,uint32(f)+16)=aR
*_i64(a,uint32(f))=aR
*_i32(a,uint32(f)+8)=e
dY= *_i32(a,uint32(e)+4)
if dY!=9{goto D
}
bW= *_i32(a,uint32(e)+8)
if bW==0{goto D
}
dZ=int32(*_u8(a,uint32(bW)))
if dZ==32{g=f
goto b
}
D:d0= *_i32(a,uint32(b)+64)
*_i32(a,uint32(f))=d0
*_i32(a,uint32(b)+64)=f
g=f
goto b
aD:V=bE
aO:bF= *_i32(a,uint32(V)+8)
if bF==0{goto E
}
W= *_i32(a,uint32(bF)+72)
if W==0{goto E
}
if W==d{goto aP
}
if W==0{goto aQ
}
if d==0{goto aR
}
az=W
aA=d
aS:bG=int32(*_u8(a,uint32(az)))
dG=int32(*_u8(a,uint32(aA)))
if bG!=dG{goto aT
}
bH=1
if bG!=0{az=az+bH
aA=aA+bH
goto aS
}
x=1
i:if x!=0{g=V
goto b
}
E:bI= *_i32(a,uint32(V))
if bI!=0{V=bI
goto aO
}
goto aE
aP:x=1
goto i
aQ:x=0
goto i
aR:x=0
goto i
aT:x=0
goto i
aF:dM= *_i32(a,uint32(b)+200)
dN=Fn16113(m,e,dM)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
goto aG
aH:aC=aB
aU:bJ= *_i32(a,uint32(aC)+8)
if bJ!=0{aE=bJ
goto F
}
aD=aC
aV:bK= *_i32(a,uint32(aD)+4)
if bK!=0{aE=bK
goto F
}
bL= *_i32(a,uint32(aD))
if bL!=0{aD=bL
goto aV
}
Y=X
goto m
F:dQ= *_i32(a,uint32(aE)+20)
if dQ==0{aC=aE
goto aU
}
goto aI
aJ:if e==0{goto G
}
bM= *_i32(a,uint32(e)+12)
if bM==0{goto G
}
Z=bM
aW:dR= *_i32(a,uint32(Z)+4)
if dR==1{goto aX
}
bN= *_i32(a,uint32(Z)+24)
if bN!=0{Z=bN
goto aW
}
G:bO=0
aY:Fn37253(m,b,bO)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
goto aK
aX:bO=Z
goto aY
aL:bP=0
if e==bP{goto n
}
bQ= *_i32(a,uint32(e)+12)
if bQ==0{goto n
}
q=bQ
y=bP
H:dU= *_i32(a,uint32(q)+4)
if dU==1{goto aZ
}
bT=y
a0:aF=q
a1:bU= *_i32(a,uint32(aF)+24)
if bU!=0{q=bU
y=bT
goto H
}
aG= *_i32(a,uint32(aF)+20)
if aG==0{goto n
}
if e!=aG{aF=aG
goto a1
}
n:goto aM
aZ: *_i32(a,uint32(q)+40)=y^ -1
bR=y+1
bS= *_i32(a,uint32(q)+12)
if bS!=0{q=bS
y=bR
goto H
}
bT=bR
goto a0
aN:bV=0
Fn37099(m,b,bV,e,9768116,bV)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
g=0
goto b
au:d1=int32(*_u8(a,uint32(d)))
if d1!=35{goto a2
}
a3:d4= *_i32(a,uint32(b))
d5= *_i32(a,uint32(d4)+16)
n=Fn15411(m,d5,1)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
if n==0{goto a4
}
c=n
I:aL= *_i32(a,uint32(c)+4)
if 13<uint32(aL){goto j
}
b0=int32(1)<<(uint(aL)%32)
if b0&410==0{goto a5
}
d9=int32(*_u16(a,uint32(c)+58))
ea=d9& -61441
*_u16(a,uint32(c)+58)=uint16(ea)
j:b1=0
aM= *_i32(a,uint32(c)+4)
if 13<uint32(aM){aN=b1
goto J
}
b2=int32(1)<<(uint(aM)%32)
if b2&410==0{goto a6
}
aN=c+52
J:ab=aN
K:if ab!=0{goto a7
}
a8:b3= *_i32(a,uint32(c)+4)
if b3!=1{goto L
}
b4= *_i32(a,uint32(c)+44)
if b4==0{goto L
}
A=b4
a9: *_i32(a,uint32(A)+44)=0
ec= *_i32(a,uint32(A)+40)
*_i32(a,uint32(A)+40)=ec& -2013265921
b5= *_i32(a,uint32(A)+24)
if b5!=0{A=b5
goto a9
}
L:if b3!=5{goto ba
}
bb:if n!=c{goto bc
}
bd:ed=Fn37195(m,b,n)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
if ed!=0{aP=n
goto av
}
ac=0
Fn37099(m,b,ac,ac,9726400,ac)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn15366(m,n)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
j=ac
goto c
a2:aH=0
d2= *_i32(a,uint32(b))
bX= *_i32(a,uint32(d2)+16)
if bX==aH{j=aH
goto c
}
aI= *_i32(a,uint32(bX)+72)
if aI==d{goto be
}
if aI==0{goto bf
}
if d==0{goto bg
}
aJ=aI
aK=d
bh:bY=int32(*_u8(a,uint32(aJ)))
d3=int32(*_u8(a,uint32(aK)))
if bY!=d3{goto bi
}
bZ=1
if bY!=0{aJ=aJ+bZ
aK=aK+bZ
goto bh
}
z=1
k:if z==0{j=aH
goto c
}
goto a3
be:z=1
goto k
bf:z=0
goto k
bg:z=0
goto k
bi:z=0
goto k
a4:aa=0
Fn37099(m,b,aa,aa,9773490,aa)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
j=aa
goto c
bj:eb= *_i32(a,uint32(c)+92)
*_i32(a,uint32(c)+92)=eb& -2013265921
goto j
a5:if b0&8704!=0{goto bj
}
if aL!=2{goto j
}
d8= *_i32(a,uint32(c)+40)
*_i32(a,uint32(c)+40)=d8& -2013265921
goto j
bk:ab=c+84
goto K
a6:if b2&8704!=0{goto bk
}
if aM!=2{aN=b1
goto J
}
ab=c+44
goto K
a7: *_i32(a,uint32(ab))=0
goto a8
ba:b6= *_i32(a,uint32(c)+12)
if b6!=0{c=b6
goto I
}
goto bb
bc:aO=c
bl:b7= *_i32(a,uint32(aO)+24)
if b7!=0{c=b7
goto I
}
b8= *_i32(a,uint32(aO)+20)
if b8!=n{aO=b8
goto bl
}
goto bd
aw:j=aP
goto c
ax:ad=0
Fn37099(m,b,ad,ad,9775903,ad)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
j=ad
goto c
ay:j=0
goto c
}
func Fn37241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a8,a9,ba,l,aa,bb,bc,ab,ac,bd,be,bf,ad,bg,bh,bi int32
var bj,bk,bl,f,bm,bn,ae,bo,af,bp,bq,br,bs,bt,bu,bv int32
var bw,g,n,bx,x,by,bz,bA,bB,bC,bD,bE,bF,y,bG,bH int32
var bI,bJ,z,ag,ah,ai,o,bK,bL,bM,bN,bO,aj,bP,bQ,ak int32
var bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,al,b2,b3,am,b4 int32
var b5,b6,p,an,ao,q,A,b7,b8,ap,b9,ca,aq,ar,B,cb int32
var as,at,au,cc,av,cd,h,aw,C,ce,cf,D,cg,E,ch,ci int32
var F,ax,cj,ck,cl,b,c,cm,r,cn,co,ay,G,H,az,cp int32
var aA,s,cq,aB,I,aC,J,K,aD,cr,aE,t,L,N,aF,cs int32
var e,ct,cu,cv,aG,O,cw,cx,P,cy,Q,cz,cA,R,aH,aI int32
var cB,S,cC,aJ,cD,cE,cF,cG,cH,cI,i,u,aK,d,cJ,aL int32
var aM,aN,T,cK,aO,cL,cM,cN,cO,U,V,v,cP,cQ,aP,aQ int32
var W,aR,cR,w,aS,aT,aU,cS,aV,cT,cU,cV,cW,j,cX,cY int32
var aW,cZ,aX,c0,c1,c2,c3,c4,c5,c6,c7,aY,k,aZ,X,a0 int32
var c8,a1,a2,c9,a3,a4,a5,Y,da,db,dc,Z,a6,dd,de,a7 int32
var df int32
var dg,dh,di,dj int64
_,_,_,_,_,_,_,_,_=bn,bo,br,bs,cY,cZ,c2,c3,da
a8=m.G0
a9=m.G4
if a8-a9<65536{goto n
}
ba=m.G0
l=ba-16
m.G0=l
if l0==0{goto b
}
if l3==0{goto o
}
if l2==0{goto b
}
bc= *_i32(a,uint32(l0)+92)
if bc==2{goto b
}
ab= *_i32(a,uint32(l0)+28)
ac= *_i32(a,uint32(l0)+264)
if ac<=ab{goto p
}
*_i32(a,uint32(l0)+72)=l1
bf= *_i32(a,uint32(l0)+168)
ad=0
*_i32(a,uint32(l0)+168)=ad
bg= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=ab
bh= *_i32(a,uint32(l0)+112)
if bh==ad{h=0
goto d
}
bi= *_i32(a,uint32(l3)+48)
*_i32(a,uint32(l3)+48)=bi+1
bj=m.G0
bk=m.G4
if bj-bk<65536{goto q
}
bl=m.G0
f=bl-16
m.G0=f
bm= *(*int32)(unsafe.Add(a,_consts[78]))
if bm<0{goto r
}
bs=Fn37733(m,26781864,f)
a=m.M
dg= *_i64(a,uint32(f))
dh= *(*int64)(unsafe.Add(a,_consts[79]))
bt= *(*int32)(unsafe.Add(a,_consts[78]))
bu= *_i32(a,uint32(f)+8)
bv= *(*int32)(unsafe.Add(a,_consts[80]))
bw=base.I32_div_s(bu-bv,int32(10000))
g=base.I32_wrap_i64(dg-dh)*100000-bt+bw
s:m.G0=f+16
n= *_i32(a,uint32(l0)+124)
if n==0{goto t
}
bC= *_i32(a,uint32(l0)+120)
if bC<n{goto u
}
*_i32(a,uint32(l0)+124)=n<<1
bE= *_i32(a,uint32(l0)+128)
bF= *(*int32)(unsafe.Add(a,_consts[81]))
y=m.T0[bF].(func(*base.Module,int32,int32)int32)(m,bE,n<<3)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l0)+128)=y
if y!=0{z=y
goto g
}
bH= *(*int32)(unsafe.Add(a,_consts[82]))
bI= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[bI].(func(*base.Module,int32,int32,int32))(m,bH,9833828,0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
k:ai= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l3)+64)
if o==0{goto v
}
bU= *_i32(a,uint32(l3)+60)
if bU<o{goto h
}
*_i32(a,uint32(l3)+64)=o<<1
bV= *_i32(a,uint32(l3)+68)
bW= *(*int32)(unsafe.Add(a,_consts[81]))
bX=m.T0[bW].(func(*base.Module,int32,int32)int32)(m,bV,o<<3)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(l3)+68)=bX
bZ= *_i32(a,uint32(l3)+72)
b0= *_i32(a,uint32(l3)+64)
b1= *(*int32)(unsafe.Add(a,_consts[81]))
al=m.T0[b1].(func(*base.Module,int32,int32)int32)(m,bZ,b0<<2)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
*_i32(a,uint32(l3)+72)=al
b3= *_i32(a,uint32(l3)+68)
if al!=0{goto w
}
am=0
x:if am!=0{goto h
}
b4= *(*int32)(unsafe.Add(a,_consts[82]))
b5= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[b5].(func(*base.Module,int32,int32,int32))(m,b4,9833828,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
h=g
d:aw= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l0)+16)
if aw<C{goto y
}
cf= *_i32(a,uint32(l0)+20)
if C!=0{goto z
}
D=4
A:cg= *(*int32)(unsafe.Add(a,_consts[81]))
E=m.T0[cg].(func(*base.Module,int32,int32)int32)(m,cf,D<<2)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if E==0{goto B
}
*_i32(a,uint32(l0)+16)=D
*_i32(a,uint32(l0)+20)=E
ci= *_i32(a,uint32(l0)+12)
F=ci
ax=E
C: *_i32(a,uint32(ax+F<<2))=l3
*_i32(a,uint32(l0)+12)=F+1
*_i32(a,uint32(l0)+8)=l3
D:b=l2
c=l2
E:cm= *_i32(a,uint32(b)+4)
switch cm-1{case 0:goto F
default:d=c
case 2:goto G
}
c:Fn37243(m,l0,l1,d,l3)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
aL= *_i32(a,uint32(l0)+28)
aM= *_i32(a,uint32(l0)+40)
if aM<aL{goto H
}
I: *_i32(a,uint32(l0)+40)=bg
aQ= *_i32(a,uint32(l0)+168)
if aQ!=0{goto J
}
K: *_i32(a,uint32(l0)+168)=bf
w= *_i32(a,uint32(l0)+12)
if 0<w{goto L
}
M:cT= *_i32(a,uint32(l0)+112)
if cT==0{goto b
}
cU=m.G0
cV=m.G4
if cU-cV<65536{goto N
}
cW=m.G0
j=cW-16
m.G0=j
cX= *(*int32)(unsafe.Add(a,_consts[78]))
if cX<0{goto O
}
c3=Fn37733(m,26781864,j)
a=m.M
di= *_i64(a,uint32(j))
dj= *(*int64)(unsafe.Add(a,_consts[79]))
c4= *(*int32)(unsafe.Add(a,_consts[78]))
c5= *_i32(a,uint32(j)+8)
c6= *(*int32)(unsafe.Add(a,_consts[80]))
c7=base.I32_div_s(c5-c6,int32(10000))
aY=base.I32_wrap_i64(di-dj)*100000-c4+c7
P:m.G0=j+16
k= *_i32(a,uint32(l0)+120)
if k<=0{goto Q
}
aZ=1
X=k-aZ
*_i32(a,uint32(l0)+120)=X
a0= *_i32(a,uint32(l0)+128)
if k!=aZ{goto R
}
a1=0
S: *_i32(a,uint32(l0)+116)=a1
a2=a0+X<<2
c9= *_i32(a,uint32(a2))
*_i32(a,uint32(a2))=0
a3=c9
a4=X
T:a5=aY-h
Y=a5-a3
if Y<=0{goto U
}
Z=a4
a6=Y
V:dd= *_i32(a,uint32(l3)+52)
*_i32(a,uint32(l3)+52)=a6+dd
if Z<=0{goto b
}
de= *_i32(a,uint32(l0)+128)
a7=de+Z<<2-4
df= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=df+a5
b:m.G0=l+16
return
n:base.Wasm_trap_unreachable()
for{}
o:aa=0
Fn37099(m,l0,aa,l2,9793951,aa)
a=m.M
bb=m.ExcPending
if bb==0{goto b
}
a:return
p: *_i32(a,uint32(l))=ac
Fn37099(m,l0,0,l2,9819794,l)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn37181(m,l0,l1,l2,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
goto b
q:base.Wasm_trap_unreachable()
for{}
r:bn=Fn37733(m,26781864,28253600)
a=m.M
*(*int32)(unsafe.Add(a,_consts[78]))=0
ae=999
W:bo=Fn37115(m)
a=m.M
af=ae-1
if af!=0{ae=af
goto W
}
bp=Fn37115(m)
a=m.M
bq=base.I32_div_s(bp,int32(1000))
*(*int32)(unsafe.Add(a,_consts[78]))=bq
br=Fn37733(m,26781864,28253600)
a=m.M
g=0
goto s
g:ag= *_i32(a,uint32(l0)+120)
ah=0
*_i32(a,uint32(z+ag<<2))=ah
*_i32(a,uint32(l0)+120)=ag+1
*_i32(a,uint32(l0)+116)=ah
goto k
t: *_i32(a,uint32(l0)+124)=4
bx= *(*int32)(unsafe.Add(a,_consts[48]))
x=m.T0[bx].(func(*base.Module,int32)int32)(m,16)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(l0)+128)=x
if x!=0{z=x
goto g
}
bz= *(*int32)(unsafe.Add(a,_consts[82]))
bA= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[bA].(func(*base.Module,int32,int32,int32))(m,bz,9833811,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto k
u:bD= *_i32(a,uint32(l0)+128)
z=bD
goto g
h:p= *_i32(a,uint32(l3)+60)
if p<=0{goto X
}
an= *_i32(a,uint32(l3)+68)
ao=0
q=ao
A=ao
Y:b7= *_i32(a,uint32(q+an))
if ai==b7{goto Z
}
aq=A+1
if p!=aq{q=q+4
A=aq
goto Y
}
as=p
at=an
aa:au=as<<2
cc= *_i32(a,uint32(l3)+72)
av=1
*_i32(a,uint32(au+cc))=av
*_i32(a,uint32(au+at))=ai
cd= *_i32(a,uint32(l3)+60)
*_i32(a,uint32(l3)+60)=cd+av
h=g
goto d
v: *_i32(a,uint32(l3)+64)=4
bK= *(*int32)(unsafe.Add(a,_consts[48]))
bL=m.T0[bK].(func(*base.Module,int32)int32)(m,16)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(l3)+68)=bL
bN= *_i32(a,uint32(l3)+64)
bO= *(*int32)(unsafe.Add(a,_consts[48]))
aj=m.T0[bO].(func(*base.Module,int32)int32)(m,bN<<2)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(l3)+72)=aj
bQ= *_i32(a,uint32(l3)+68)
if aj!=0{goto ab
}
ak=0
ac:if ak!=0{goto h
}
bR= *(*int32)(unsafe.Add(a,_consts[82]))
bS= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[bS].(func(*base.Module,int32,int32,int32))(m,bR,9833811,0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
h=g
goto d
ab:ak=bQ
goto ac
w:am=b3
goto x
l:if ar!=B{h=g
goto d
}
cb= *_i32(a,uint32(l3)+68)
as=B
at=cb
goto aa
X:ar=0
B=p
goto l
Z:b8= *_i32(a,uint32(l3)+72)
ap=b8+q
b9= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=b9+1
ca= *_i32(a,uint32(l3)+60)
ar=A
B=ca
goto l
B:cj= *(*int32)(unsafe.Add(a,_consts[82]))
ck= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[ck].(func(*base.Module,int32,int32,int32))(m,cj,9833828,0)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto D
y:ce= *_i32(a,uint32(l0)+20)
F=aw
ax=ce
goto C
z:D=C<<1
goto A
e:aK= *_i32(a,uint32(u))
if aK!=0{b=aK
c=i
goto E
}
d=i
goto c
F:r= *_i32(a,uint32(b)+8)
cn=int32(*_u8(a,uint32(r)))
if cn!=112{d=c
goto c
}
co= *_i32(a,uint32(b)+52)
if co==0{d=c
goto c
}
ay=8781093
if r==ay{goto ad
}
if r==0{goto ae
}
G=r
H=ay
af:az=int32(*_u8(a,uint32(G)))
cp=int32(*_u8(a,uint32(H)))
if az!=cp{goto ag
}
aA=1
if az!=0{G=G+aA
H=H+aA
goto af
}
s=1
i:if s==0{d=c
goto c
}
cq= *_i32(a,uint32(b)+4)
if cq!=1{d=c
goto c
}
aB= *_i32(a,uint32(b)+36)
if aB==0{d=c
goto c
}
I= *_i32(a,uint32(aB)+8)
aC=8772801
if I==aC{goto ah
}
if I==0{goto ai
}
J=I
K=aC
aj:aD=int32(*_u8(a,uint32(J)))
cr=int32(*_u8(a,uint32(K)))
if aD!=cr{goto ak
}
aE=1
if aD!=0{J=J+aE
K=K+aE
goto aj
}
t=1
j:if t==0{d=c
goto c
}
L=b+24
N= *_i32(a,uint32(b)+24)
if l4!=0{goto al
}
am:if l0==0{goto f
}
if b==0{goto f
}
cB= *_i32(a,uint32(b)+4)
if cB!=1{goto f
}
S= *_i32(a,uint32(b)+52)
if S!=0{goto an
}
ao:aJ=0
Fn37099(m,l0,aJ,b,9794133,aJ)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
f:i=N
u=L
goto e
G:i=c
u=b+24
goto e
ad:s=1
goto i
ae:s=0
goto i
ag:s=0
goto i
ah:t=1
goto j
ai:t=0
goto j
ak:t=0
goto j
ap:cG= *(*int32)(unsafe.Add(a,_consts[82]))
cH= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[cH].(func(*base.Module,int32,int32,int32))(m,cG,9833828,0)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
i=N
u=L
goto e
al:aF= *_i32(a,uint32(b)+52)
cs= *_i32(a,uint32(aF)+68)
e=l4
aq:ct= *_i32(a,uint32(e)+12)
if ct!=cs{goto m
}
cu= *_i32(a,uint32(e)+16)
cv= *_i32(a,uint32(aF)+76)
if cu!=cv{goto m
}
aG= *_i32(a,uint32(l0)+28)
O= *_i32(a,uint32(l0)+32)
if aG<O{goto ar
}
cx= *_i32(a,uint32(l0)+36)
if O!=0{goto as
}
P=10
at:cy= *(*int32)(unsafe.Add(a,_consts[81]))
Q=m.T0[cy].(func(*base.Module,int32,int32)int32)(m,cx,P<<2)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if Q==0{goto ap
}
*_i32(a,uint32(l0)+32)=P
*_i32(a,uint32(l0)+36)=Q
cA= *_i32(a,uint32(l0)+28)
R=cA
aH=Q
au: *_i32(a,uint32(aH+R<<2))=e
*_i32(a,uint32(e)+36)= -1
*_i32(a,uint32(l0)+28)=R+1
*_i32(a,uint32(l0)+24)=e
i=N
u=L
goto e
m:aI= *_i32(a,uint32(e))
if aI!=0{e=aI
goto aq
}
goto am
ar:cw= *_i32(a,uint32(l0)+36)
R=aG
aH=cw
goto au
as:P=O<<1
goto at
av:cE= *_i32(a,uint32(b)+12)
Fn37151(m,l0,S,cE,1)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto f
an:cC= *_i32(a,uint32(S)+68)
if cC!=0{goto av
}
goto ao
H:aN=aM
T=aL
aw:cK= *_i32(a,uint32(l0)+36)
aO= *_i32(a,uint32(cK+T<<2-4))
cL= *_i32(a,uint32(aO)+36)
if 0<=cL{goto ax
}
U=aN
V=T
ay:v=V-1
*_i32(a,uint32(l0)+28)=v
if U<v{aN=U
T=v
goto aw
}
if 2<=V{goto az
}
aP=0
aA: *_i32(a,uint32(l0)+24)=aP
goto I
ax:Fn37144(m,aO)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(l0)+28)
cO= *_i32(a,uint32(l0)+40)
U=cO
V=cN
goto ay
az:cP= *_i32(a,uint32(l0)+36)
cQ= *_i32(a,uint32(cP+v<<2-4))
aP=cQ
goto aA
J:W=aQ
aB:aR= *_i32(a,uint32(W)+24)
Fn37143(m,l0,W)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
if aR!=0{W=aR
goto aB
}
goto K
L:aS=1
aT=w-aS
*_i32(a,uint32(l0)+12)=aT
aU= *_i32(a,uint32(l0)+20)
if w!=aS{goto aC
}
aV=0
aD: *_i32(a,uint32(l0)+8)=aV
*_i32(a,uint32(aU+aT<<2))=0
goto M
aC:cS= *_i32(a,uint32(aU+w<<2-8))
aV=cS
goto aD
N:base.Wasm_trap_unreachable()
for{}
O:cY=Fn37733(m,26781864,28253600)
a=m.M
*(*int32)(unsafe.Add(a,_consts[78]))=0
aW=999
aE:cZ=Fn37115(m)
a=m.M
aX=aW-1
if aX!=0{aW=aX
goto aE
}
c0=Fn37115(m)
a=m.M
c1=base.I32_div_s(c0,int32(1000))
*(*int32)(unsafe.Add(a,_consts[78]))=c1
c2=Fn37733(m,26781864,28253600)
a=m.M
aY=0
goto P
Q:a3=0
a4=k
goto T
R:c8= *_i32(a,uint32(a0+k<<2-8))
a1=c8
goto S
U:da=27962484
db= *(*int32)(unsafe.Add(a,_consts[78]))
*(*int32)(unsafe.Add(a,_consts[78]))=db+Y
dc= *_i32(a,uint32(l0)+120)
Z=dc
a6=0
goto V
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
