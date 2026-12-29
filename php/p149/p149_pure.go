//go:build !arm64 && !amd64

package p149
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p148"
"unsafe"
)
func Fn509(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,av,b,H,aw,k,ax,d,I,A,c,l,ay,J,az,B int32
var C,K,L,N,n,O,o,P,aA,aB,Q,aC,R,aD,S,aE int32
var aF,aG,T,p,h,q,aH,U,aI,aJ,V,aK,r,W,aL,aM int32
var X,D,E,aN,aO,Y,aP,Z,aQ,aa,ab,aR,aS,s,t,aT int32
var ac,aU,ad,u,aV,aW,ae,aX,aY,aZ,af,a0,ag,ah,a1,e int32
var ai,a2,v,a3,a4,aj,a5,ak,a6,a7,al,a8,a9,ba,am,an int32
var bb,bc,bd,f,be,F,bf,bg,w,bh,ao,ap,bi,G,x,i int32
var bj,y,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int32
var aq,by,ar,as,bz,g,at,bA,z,bB,bC,au,bD,bE,bF,bG int32
_,_=bp,bs
j=0
av=m.G0
b=av-4144
m.G0=b
H= *_i32(a,uint32(l0)+28)
if uint32(H-6)<=4294967293{goto n
}
d=l0+48
I=int32(*_u8(a,uint32(l0)+56))
if I==8{goto o
}
Q=I
p:if Q&255==6{goto q
}
R=Fn11520(m,d,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if R!=0{T=R
goto g
}
S= *(*int32)(unsafe.Add(a,_consts[0]))
if S==0{goto r
}
aF= *_i32(a,uint32(S)+4)
Fn11503(m,5,1,aF+20,0,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b:m.G0=b+4144
return
n:Fn11502(m,4,5)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
ax=m.ExcPending
if ax==0{goto b
}
a:return
d:q=l0- -64
aH=int32(*_u8(a,uint32(l0)+72))
if aH!=6{goto s
}
V= *_i32(a,uint32(q))
if V!=0{r=V
goto h
}
aK= *_i32(a,16)
X=0
D=aK
t:E=l0+96
aN=int32(*_u8(a,uint32(l0)+104))
if aN==6{goto u
}
Y=Fn11520(m,E,4)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if Y!=0{aa=Y
goto i
}
Z=4
Fn11503(m,9,Z,0,Z,E)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
g:p=0
h=T
goto d
o:A= *_i32(a,uint32(d))
c= *(*int32)(unsafe.Add(a,_consts[0]))
if c==0{p=A
h=j
goto d
}
l= *_i32(a,uint32(A)+16)
if l==c{p=A
h=j
goto d
}
ay=int32(*_u8(a,uint32(c)+16))
if ay&1!=0{goto v
}
N=l
w:n= *_i32(a,uint32(N)+8)
O=base.B2i32(n==c)
if n==c{o=O
goto f
}
if n!=0{N=n
goto w
}
o=O
f:P=o
x:if P!=0{goto y
}
aB=int32(*_u8(a,uint32(l0)+56))
Q=aB
goto p
v:J= *_i32(a,uint32(l)+312)
if J==0{goto z
}
az= *_i32(a,uint32(l)+328)
B=az
C=J-1
A:K= *_i32(a,uint32(B))
L=base.B2i32(K==c)
if K==c{o=L
goto f
}
if C!=0{B=B+4
C=C-1
goto A
}
o=L
goto f
z:P=0
goto x
y:aA= *_i32(a,uint32(d))
p=aA
h=j
goto d
q:aC= *_i32(a,uint32(d))
T=aC
goto g
r:Fn11503(m,9,1,0,34,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
h:W= *_i32(a,uint32(r)+16)
aL=Fn37997(m,r+20)
a=m.M
if W==aL{X=r
D=W
goto t
}
Fn11503(m,9,2,0,16,q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
s:U=Fn11520(m,q,2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if U!=0{r=U
goto h
}
Fn11503(m,9,2,0,16,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
i:if H==4{s=j
goto j
}
ab=l0+112
aR=int32(*_u8(a,uint32(l0)+120))
if aR==7{s=ab
goto j
}
Fn11503(m,9,5,0,6,ab)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
u:aO= *_i32(a,uint32(E))
aa=aO
goto i
j: *_i32(a,uint32(l1)+8)=2
t=Fn567(m,p,h,1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if t==0{goto B
}
ad=0
u=Fn577(m,l0+80,ad,9844351,ad,3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if u==0{goto C
}
aY=Fn19830(m,t,u)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto D
}
if D==0{goto E
}
al=X+20
a8=Fn37997(m,al)
a=m.M
if a8!=D{goto F
}
a9=Fn10879(m,al,b+48)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=0{goto G
}
am=2
an=8827720
H: *_i32(a,uint32(b)+32)=an
Fn494(m,2,am,8635152,b+32)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
c:Fn18570(m,u)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if h==0{goto b
}
Fn20024(m,t)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
B:ac=0
Fn10898(m,ac,2,9027122,ac)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
C:aW= *(*int32)(unsafe.Add(a,_consts[1]))
if aW!=0{goto c
}
ae=0
Fn10898(m,ae,2,9402730,ae)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
D:af=Fn17917(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if af!=0{goto I
}
J:ak=0
Fn10898(m,ak,2,8470708,ak)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto c
I:ag= *(*int32)(unsafe.Add(a,_consts[2]))
if ag==0{goto K
}
e=ag
L:ai=af
M:a2= *_i32(a,uint32(e)+64)
v=base.I32_rem_s(a2+1,int32(16))
*_i32(a,uint32(e)+64)=v
a3= *_i32(a,uint32(e)+68)
if a3==v{goto N
}
O: *_i32(a,uint32(e+v<<2))=ai
aj=Fn17917(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if aj!=0{ai=aj
goto M
}
goto J
K:ah=Fn11492(m,1,72)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=ah
e=ah
goto L
N:a4=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(e)+68)=a4
goto O
k:f=0
if s==f{G=f
x=f
goto l
}
be= *_i32(a,uint32(s))
F=Fn13251(m,be,8935187,13)
a=m.M
if F==0{w=f
goto m
}
bf=int32(*_u8(a,uint32(F)+8))
if bf!=6{w=f
goto m
}
bg= *_i32(a,uint32(F))
w=bg+20
m:bh= *_i32(a,uint32(s))
ao=Fn13251(m,bh,8533887,10)
a=m.M
if ao==0{G=w
x=f
goto l
}
ap=Fn574(m,ao)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if ap==0{goto c
}
G=w
x=ap
l:i=Fn19154(m,aa+20,G,u,t,x)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if i!=0{goto P
}
aq=Fn17917(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if aq==0{goto e
}
ar= *(*int32)(unsafe.Add(a,_consts[2]))
if ar==0{goto Q
}
g=ar
R:at=aq
S:bA= *_i32(a,uint32(g)+64)
z=base.I32_rem_s(bA+1,int32(16))
*_i32(a,uint32(g)+64)=z
bB= *_i32(a,uint32(g)+68)
if bB==z{goto T
}
U: *_i32(a,uint32(g+z<<2))=at
au=Fn17917(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if au!=0{at=au
goto S
}
e:Fn573(m,x)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto c
E:a7=0
*_u8(a,uint32(b)+48)=uint8(a7)
goto k
G:bc=Fn10881(m,b+48)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto c
}
goto k
F:am=1
an=8582139
goto H
P:y=Fn17250(m,b+48,8437053)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if y!=0{goto V
}
Fn492(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b))=b+48
Fn10898(m,0,2,8618121,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn19143(m,i)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto e
V:bl=Fn19169(m,y,i)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto W
}
*_i32(a,uint32(l1)+8)=3
bs=Fn17198(m,y)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn19143(m,i)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto e
W:Fn492(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(b)+16)=b+48
Fn10898(m,0,2,8618044,b+16)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn17198(m,y)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn19143(m,i)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto e
Q:as=Fn11492(m,1,72)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=as
g=as
goto R
T:bC=base.I32_rem_s(base.I32_extend8_s(z+1),int32(16))
*_i32(a,uint32(g)+68)=bC
goto U
}
func Fn2593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var o,aj,b,ak,al,c,p,h,B,q,am,an,ao,U,V,r int32
var i,C,d,e,W,s,D,X,Y,Z,t,E,ap,F,G,j int32
var k,H,aq,I,aa,ar,ab,J,u,f,v,w,x,K,as,L int32
var ac,at,N,y,O,au,P,ad,av,z,ae,Q,aw,R,af,ax int32
var A,S,ag,ah,l,g,n,ay,az,T int32
var ai int64
_=ay
o=0
aj=m.G0
b=aj-65888
m.G0=b
base.MemoryFill(m,b+32,o,int32(65836))
ak=Fn2655(m,b+65887,1,l1)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak!=1{T=o
goto f
}
c=int32(*_u8(a,uint32(b)+uint32(_consts[3])))
if 12<uint32(c){T=o
goto f
}
p=l0+3088
h=l4
B=o
i:q=l0+B
am=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(q+16))=am
an=int32(*_u8(a,uint32(h+256)))
*_i32(a,uint32(q+1040))=an
ao=int32(*_u8(a,uint32(h+512)))
U=1
*_i32(a,uint32(q+3088))=U
*_i32(a,uint32(q+2064))=ao
V=B+4
if V!=1024{h=h+U
B=V
goto i
}
*_i32(a,uint32(l0)+12)=256
*_i64(a,uint32(b)+uint32(_consts[4]))=0
*_i64(a,uint32(b)+uint32(_consts[5]))=8589934592
r=1
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+20)=c
i=r<<(uint(c)%32)
*_i32(a,uint32(b)+40)=i
*_i32(a,uint32(b)+16)=c+r
C=2
*_i32(a,uint32(b)+28)=C<<(uint(c)%32)
*_i32(a,uint32(b)+44)=int32(int64(i)+int64(r))
*_i32(a,uint32(b)+24)=int32(int64(i)+int64(C))
if uint32(C)<=uint32(c){goto j
}
s=b+16432
D=0
k: *_i32(a,uint32(s))=D
*_i32(a,uint32(s-16384))=0
X=D+1
if i!=X{s=s+4
D=X
goto k
}
l:if 11<uint32(c){goto g
}
Y=int32(4)<<(uint(c)%32)
Z=int32(int64(Y)+int64(b+12))
t=16384-Y
E=0
ap=base.B2i32(t==E)
if ap==E{goto m
}
n:if t==E{goto g
}
base.MemoryFill(m,Z+36,int32(0),t)
g: *_i32(a,uint32(b)+uint32(_consts[6]))=b+32816
F=0
G=F
j=F
k=F
o:H=Fn2594(m,l1,b+12,l6)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if H<0{goto a
}
if uint32(H)<=255{goto p
}
I=0
q:aa=p+I<<2
ar= *_i32(a,uint32(aa))
if ar!=0{goto r
}
s:Fn2721(m,l0,G,j,I)
a=m.M
ab=G+1
if ab!=l2{l=ab
g=j
n=k
goto c
}
if l5!=0{goto t
}
ag=j+1
ah=k
u:l=0
g=ag
n=ah
c:if g<l3{G=l
j=g
k=n
goto o
}
a:ay=Fn2594(m,l1,b+12,l6)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
T=1
f:m.G0=b+65888
return T
b:return 0
j:d=b+12
e=0
v: *_i32(a,uint32(d)+uint32(_consts[7]))=e
ai=0
*_i64(a,uint32(d+36))=ai
*_i32(a,uint32(d)+uint32(_consts[8]))=e+1
*_i32(a,uint32(d)+uint32(_consts[9]))=e+2
*_i32(a,uint32(d)+uint32(_consts[10]))=e+3
*_i64(a,uint32(d+44))=ai
W=e+4
if W!=i&65532{d=d+16
e=W
goto v
}
goto l
m:base.MemoryFill(m,Z+16420,int32(0),t)
goto n
p:I=H
goto q
r: *_i32(a,uint32(aa))=0
goto s
d:u=k
f=j
v=J
e:switch v{case 0:goto w
case 1:goto x
default:}
w=f+4
x=2
h:if w<l3{ag=w
ah=x
goto u
}
switch x{case 0:goto y
case 1:goto z
case 2:goto A
default:goto a
}
B:J=1
goto d
C:J=2
goto d
D:J=0
goto d
t:switch k-2{case 0:goto C
case 1:goto B
default:goto D
}
x:w=f+2
x=3
goto h
w:w=f+8
x=u
goto h
z:if uint32(l3)<=2{goto a
}
Q=Fn2594(m,l1,b+12,l6)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if Q<0{goto a
}
if uint32(Q)<=255{goto E
}
R=0
F:af=p+R<<2
ax= *_i32(a,uint32(af))
if ax!=0{goto G
}
H:A=2
Fn2721(m,l0,0,A,R)
a=m.M
S=1
if l2!=S{l=S
g=A
n=A
goto c
}
u=S
f=A
v=2
goto e
A:if uint32(l3)<=1{goto a
}
O=Fn2594(m,l1,b+12,l6)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if O<0{goto a
}
if uint32(O)<=255{goto I
}
P=0
J:ad=p+P<<2
av= *_i32(a,uint32(ad))
if av!=0{goto K
}
L:z=1
Fn2721(m,l0,0,z,P)
a=m.M
if l2==z{goto M
}
l=z
g=1
n=3
goto c
y:if base.B2i32(4<uint32(l3))==0{goto a
}
K=Fn2594(m,l1,b+12,l6)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if K<0{goto a
}
if uint32(K)<=255{goto N
}
L=0
O:ac=p+L<<2
at= *_i32(a,uint32(ac))
if at!=0{goto P
}
Q:N=4
Fn2721(m,l0,0,N,L)
a=m.M
y=1
if l2!=y{l=y
g=N
n=y
goto c
}
u=y
f=N
v=0
goto e
N:L=K
goto O
P: *_i32(a,uint32(ac))=0
goto Q
I:P=O
goto J
K: *_i32(a,uint32(ad))=0
goto L
M:ae=1
u=z
f=ae
v=ae
goto e
E:R=Q
goto F
G: *_i32(a,uint32(af))=0
goto H
}
func Fn2596(m*base.Module,l0 int32)int32{a:=m.M
var c,T,b,s,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var t,j,A,ag,ah,ai,aj,ak,B,C,al,am,k,f,an,ao int32
var ap,aq,ar,as,at,au,D,av,aw,u,ax,ay,l,az,aA,E int32
var aB,aC,F,aD,aE,G,aF,aG,H,aH,aI,I,aJ,aK,o,aL int32
var p,aM,J,d,aN,aO,K,v,aP,i,L,n,aQ,aR,aS,aT int32
var aU,N,O,P,aV,aW,aX,w,aY,aZ,a0,Q,q,r,x,a1 int32
var R,y,z,a2,a3,S,g,h,a4,a5,e int32
_=av
c=0
T=m.G0
b=T-1840
m.G0=b
s=768
base.MemoryFill(m,b+s,c,s)
base.MemoryFill(m,b,c,s)
U=Fn2655(m,b+1552,6,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=6{e=c
goto b
}
W=int32(*_u16(a,uint32(b)+1552))
X=int32(*_u8(a,uint32(b)+1554))
if W^18759|(X^70)!=0{e=c
goto b
}
Y=int32(*_u16(a,uint32(b)+1555))
Z=int32(*_u8(a,uint32(b)+1557))
if Y^14136|(Z^97)!=0{goto l
}
m:ac=Fn2655(m,b+1552,7,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=7{e=c
goto b
}
ae=int32(*_u16(a,uint32(b)+1554))
af=int32(*_u16(a,uint32(b)+1552))
t=int32(*_i8(a,uint32(b)+1556))
if t<0{goto n
}
o:al=Fn2655(m,b+1551,1,l0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=1{e=c
goto b
}
k=0
f= -1
p:an=int32(*_u8(a,uint32(b)+1551))
switch an-33{case 0:goto q
default:g=k
h=f
case 11:goto r
case 26:e=c
goto b
}
c:a4=Fn2655(m,b+1551,1,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==1{k=g
f=h
goto p
}
e=c
b:m.G0=b+1840
return e
a:return 0
l:aa=int32(*_u16(a,uint32(b)+1555))
ab=int32(*_u8(a,uint32(b)+1557))
if aa^14648|(ab^97)!=0{e=c
goto b
}
goto m
n:j=b+768
A=int32(2)<<(uint(t&7)%32)
s:ag=Fn2655(m,b+1568,3,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=3{e=c
goto b
}
ai=int32(*_u8(a,uint32(b)+1568))
*_u8(a,uint32(j))=uint8(ai)
aj=int32(*_u8(a,uint32(b)+1569))
*_u8(a,uint32(j+256))=uint8(aj)
ak=int32(*_u8(a,uint32(b)+1570))
*_u8(a,uint32(j+512))=uint8(ak)
B=1
C=A-B
if C!=0{j=j+B
A=C
goto s
}
goto o
e:g=1
h=S
goto c
r: *_i32(a,uint32(b)+1568)=k
aJ=Fn2655(m,b+1552,9,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=9{e=c
goto b
}
o=int32(*_u16(a,uint32(b)+1556))
aL=int32(*_u16(a,uint32(b)+1552))
if uint32(af)<uint32(o+aL){e=c
goto b
}
p=int32(*_u16(a,uint32(b)+1558))
aM=int32(*_u16(a,uint32(b)+1554))
if uint32(ae)<uint32(p+aM){e=c
goto b
}
J=int32(*_u8(a,uint32(b)+1560))
d=Fn2711(m,o,p)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if d==0{e=c
goto b
}
aO=int32(*_u8(a,uint32(b)+1560))
K=int32(uint32(aO)>>6)&1
*_i32(a,uint32(d)+uint32(_consts[11]))=K
if base.I32_extend8_s(J)<0{goto t
}
if 0<=t{goto u
}
v:aY=Fn2593(m,d,l0,o,p,b+768,K,b+1568)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto f
}
w:if f!= -1{goto x
}
y:q= *_i32(a,uint32(d)+12)
if q<=0{goto z
}
r=q
x=q<<2+d+3084
A:a1= *_i32(a,uint32(x))
if a1==0{goto B
}
R=1
y=r-R
*_i32(a,uint32(d)+12)=y
if uint32(R)<uint32(r){r=y
x=x-4
goto A
}
z=y
g:if z==0{goto h
}
e=d
goto b
q:ao=Fn2655(m,b+1551,1,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=1{e=c
goto b
}
aq=int32(*_u8(a,uint32(b)+1551))
if aq!=249{goto C
}
*_i32(a,uint32(b)+1568)=0
at=Fn2655(m,b+1839,1,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=1{u=k
goto i
}
D=int32(*_u8(a,uint32(b)+1839))
if D==0{goto D
}
av=Fn2655(m,b+1568,D,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
u=0
i:ax=int32(*_u8(a,uint32(b)+1571))
ay=int32(*_u8(a,uint32(b)+1568))
if ay&1!=0{goto E
}
l=f
F:az=Fn2655(m,b+1839,1,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=1{g=u
h=l
goto c
}
G:E=int32(*_u8(a,uint32(b)+1839))
if E==0{S=l
goto e
}
aB=Fn2655(m,b+1568,E,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
F=int32(*_u8(a,uint32(b)+1839))
if aB==F{goto H
}
I:g=0
h=l
goto c
j:g=0
h=I
goto c
k:G=int32(*_u8(a,uint32(b)+1839))
if G==0{S=f
goto e
}
aF=Fn2655(m,b+1568,G,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
H=int32(*_u8(a,uint32(b)+1839))
if aF==H{goto J
}
K:g=0
h=f
goto c
C:ar=Fn2655(m,b+1839,1,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==1{goto k
}
g=k
h=f
goto c
D:u=1
goto i
E:l=ax
goto F
H:if F==0{I=l
goto j
}
aD=Fn2655(m,b+1839,1,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==1{goto G
}
goto I
J:if H==0{I=f
goto j
}
aH=Fn2655(m,b+1839,1,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==1{goto k
}
goto K
f:Fn2713(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e=c
goto b
h:Fn2713(m,d)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
e=c
goto b
t:v=1
aP=m.G0
i=aP-16
m.G0=i
L=v<<(uint(J&7+v)%32)
n=b
L:aQ=Fn2655(m,i+13,3,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=3{P=v
goto M
}
aS=int32(*_u8(a,uint32(i)+13))
*_u8(a,uint32(n))=uint8(aS)
aT=int32(*_u8(a,uint32(i)+14))
*_u8(a,uint32(n+256))=uint8(aT)
aU=int32(*_u8(a,uint32(i)+15))
*_u8(a,uint32(n+512))=uint8(aU)
N=1
O=L-N
if O!=0{L=O
n=n+N
goto L
}
P=0
M:m.G0=i+16
if P!=0{goto h
}
aV=int32(*_u8(a,uint32(b)+1560))
aW=Fn2593(m,d,l0,o,p,b,int32(uint32(aV)>>6)&1,b+1568)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto w
}
goto f
u:w=255
*_u8(a,uint32(b)+1281)=uint8(w)
*_u8(a,uint32(b)+1025)=uint8(w)
*_u8(a,uint32(b)+769)=uint8(w)
goto v
x:if f== -1{goto N
}
if f< -1{goto d
}
a0= *_i32(a,uint32(d)+uint32(_consts[12]))
if a0!=0{goto O
}
if 255<uint32(f){goto d
}
Q= *_i32(a,uint32(d)+uint32(_consts[13]))
if Q!= -1{goto P
}
Q: *_i32(a,uint32(d)+uint32(_consts[13]))=f
*_i32(a,uint32(d+f<<2)+uint32(_consts[14]))=127
d:goto y
N: *_i32(a,uint32(d)+uint32(_consts[13]))= -1
goto d
O: *_i32(a,uint32(d)+uint32(_consts[13]))=f
goto d
P: *_i32(a,uint32(d+Q<<2)+uint32(_consts[14]))=0
goto Q
z:z=q
goto g
B:z=r
goto g
}
func Fn2875(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,N,b,g,n,o,i,h,O,P,Q,R,S,T,U,V int32
var W,X,Y,Z,v,aa,ab,ac,w,x,y,c,p,q,j,z int32
var d,ad,ae,af,ag,ah,ai,l,aj,A,ak,B,al,C,am,D int32
var E,an,ao,ap,F,G,H,e,r,s,k,f,aq,ar,as,at int32
var I,au,av,aw,J,ax,t,ay,az,aA,aB,aC,K,aD,aE,L int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY int64
u=0
N=m.G0
b=N-160
m.G0=b
base.MemoryCopy(m,b,l1,int32(128))
aV= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+152)=aV
aW= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+144)=aW
aX= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+136)=aX
aY= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+128)=aY
g=u
n=b
o=u
for{i=b+128
h=2
O= *_i32(a,uint32(n))
P=int32(*_i16(a,uint32(g)+uint32(_consts[15])))
Q= *_i32(a,uint32(i+P<<(uint(h)%32)))
R=int32(*_i16(a,uint32(g)+uint32(_consts[16])))
S= *_i32(a,uint32(i+R<<(uint(h)%32)))
T=int32(*_i16(a,uint32(g)+uint32(_consts[17])))
U= *_i32(a,uint32(i+T<<(uint(h)%32)))
V=int32(*_i16(a,uint32(g)+uint32(_consts[18])))
W= *_i32(a,uint32(i+V<<(uint(h)%32)))
X=int32(*_i16(a,uint32(g)+uint32(_consts[19])))
Y= *_i32(a,uint32(i+X<<(uint(h)%32)))
Z=int32(*_i16(a,uint32(g)+uint32(_consts[20])))
v= *_i32(a,uint32(i+Z<<(uint(h)%32)))
aa=int32(*_i16(a,uint32(g)+uint32(_consts[21])))
ab= *_i32(a,uint32(i+aa<<(uint(h)%32)))
ac=int32(*_i16(a,uint32(g)+uint32(_consts[22])))
w= *_i32(a,uint32(i+ac<<(uint(h)%32)))
*_i32(a,uint32(i+(o^-1)&7<<(uint(h)%32)))=O+base.I32_rotl(Q,int32(21))+base.I32_rotl(S&U^(W&Y^v&ab)^w&v^w,int32(25))
x=g+h
if x!=64{g=x
n=n+4
o=o+1
continue
}
break
break
}
y=0
c=y
p=21274736
q=y
for{j=b+128
z= -1
d=2
ad= *_i32(a,uint32(p))
ae=int32(*_i16(a,uint32(c)+uint32(_consts[23])))
af= *_i32(a,uint32(b+ae<<(uint(d)%32)))
ag=int32(*_i16(a,uint32(c)+uint32(_consts[15])))
ah= *_i32(a,uint32(j+ag<<(uint(d)%32)))
ai=int32(*_i16(a,uint32(c)+uint32(_consts[17])))
l= *_i32(a,uint32(j+ai<<(uint(d)%32)))
aj=int32(*_i16(a,uint32(c)+uint32(_consts[21])))
A= *_i32(a,uint32(j+aj<<(uint(d)%32)))
ak=int32(*_i16(a,uint32(c)+uint32(_consts[18])))
B= *_i32(a,uint32(j+ak<<(uint(d)%32)))
al=int32(*_i16(a,uint32(c)+uint32(_consts[16])))
C= *_i32(a,uint32(j+al<<(uint(d)%32)))
am=int32(*_i16(a,uint32(c)+uint32(_consts[20])))
D= *_i32(a,uint32(j+am<<(uint(d)%32)))
E=D&C
an=int32(*_i16(a,uint32(c)+uint32(_consts[22])))
ao= *_i32(a,uint32(j+an<<(uint(d)%32)))
ap=int32(*_i16(a,uint32(c)+uint32(_consts[19])))
F= *_i32(a,uint32(j+ap<<(uint(d)%32)))
*_i32(a,uint32(j+(q^z)&7<<(uint(d)%32)))=ad+(af+base.I32_rotl(ah,int32(21)))+base.I32_rotl(l&(A&(B^z))^C&A^E&l^D&B^ao&l^F&l^E^F,int32(25))
G=c+d
if G!=64{c=G
p=p+4
q=q+1
continue
}
break
break
}
H=0
e=H
r=21274928
s=H
for{k=b+128
f=2
aq= *_i32(a,uint32(r))
ar=int32(*_i16(a,uint32(e)+uint32(_consts[24])))
as= *_i32(a,uint32(b+ar<<(uint(f)%32)))
at=int32(*_i16(a,uint32(e)+uint32(_consts[17])))
I= *_i32(a,uint32(k+at<<(uint(f)%32)))
au=int32(*_i16(a,uint32(e)+uint32(_consts[20])))
av= *_i32(a,uint32(k+au<<(uint(f)%32)))
aw=int32(*_i16(a,uint32(e)+uint32(_consts[22])))
J= *_i32(a,uint32(k+aw<<(uint(f)%32)))
ax=int32(*_i16(a,uint32(e)+uint32(_consts[21])))
t= *_i32(a,uint32(k+ax<<(uint(f)%32)))
ay=int32(*_i16(a,uint32(e)+uint32(_consts[16])))
az= *_i32(a,uint32(k+ay<<(uint(f)%32)))
aA=int32(*_i16(a,uint32(e)+uint32(_consts[19])))
aB= *_i32(a,uint32(k+aA<<(uint(f)%32)))
aC=int32(*_i16(a,uint32(e)+uint32(_consts[18])))
K= *_i32(a,uint32(k+aC<<(uint(f)%32)))
aD=int32(*_i16(a,uint32(e)+uint32(_consts[15])))
aE= *_i32(a,uint32(k+aD<<(uint(f)%32)))
*_i32(a,uint32(k+(s^-1)&7<<(uint(f)%32)))=aq+(as+(base.I32_rotl(I&av^J&I&t^az&J^aB&t^K&t^K,int32(25))+base.I32_rotl(aE,int32(21))))
L=e+f
if L!=64{e=L
r=r+4
s=s+1
continue
}
break
break
}
aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(b)+128)
*_i32(a,uint32(l0))=aF+aG
aH= *_i32(a,uint32(l0)+4)
aI= *_i32(a,uint32(b)+132)
*_i32(a,uint32(l0)+4)=aH+aI
aJ= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+8)=aJ+aK
aL= *_i32(a,uint32(l0)+12)
aM= *_i32(a,uint32(b)+140)
*_i32(a,uint32(l0)+12)=aL+aM
aN= *_i32(a,uint32(l0)+16)
aO= *_i32(a,uint32(b)+144)
*_i32(a,uint32(l0)+16)=aN+aO
aP= *_i32(a,uint32(l0)+20)
aQ= *_i32(a,uint32(b)+148)
*_i32(a,uint32(l0)+20)=aP+aQ
aR= *_i32(a,uint32(l0)+24)
aS= *_i32(a,uint32(b)+152)
*_i32(a,uint32(l0)+24)=aR+aS
aT= *_i32(a,uint32(l0)+28)
aU= *_i32(a,uint32(b)+156)
*_i32(a,uint32(l0)+28)=aT+aU
base.MemoryFill(m,b,int32(0),int32(128))
m.G0=b+160
return
}
func Fn3008(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var an,ao,ap,g,b,aq,ar,as,at,au,av,E,aw,l,F,n int32
var G,ax,H,I,J,ay,az,c,aA,d,aB,K,e,aC,h,aD int32
var aE,aF,aG,aH,aI,aJ,f,L,N,w,i,aK,o,aL,O,aM int32
var aN,P,aO,aP,Q,aQ,aR,x,R,p,S,aS,aT,T,U,aU int32
var aV,aW,aX,aY,y,aZ,V,a0,a1,z,a2,W,a3,a4,a5,a6 int32
var X,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,q int32
var Y,Z,A,j,bl,r,bm,aa,bn,bo,ab,bp,bq,ac,br,bs int32
var B,ad,s,ae,bt,bu,af,ag,bv,bw,bx,by,bz,bA,t,bB int32
var bC,bD,bE,ah,bF,bG,bH,ai,bI,C,bJ,k,bK,aj,ak,u int32
var v,al,bL,bM,D,bN,bO,am,bP,bQ,bR int32
_=a3
an=m.G0
ao=m.G4
if an-ao<65536{goto h
}
ap=m.G0
g=ap-1024
m.G0=g
b=Fn13252(m,27981064,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if b!=0{goto i
}
j:Fn11511(m,1,8776617,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:m.G0=g+1024
return
h:base.Wasm_trap_unreachable()
for{}
k:if l7==0{l=0
goto c
}
at=Fn37997(m,l2)
a=m.M
if at!=l3{goto l
}
av= *(*int32)(unsafe.Add(a,_consts[25]))
E=Fn11241(m,l2,9137603,8,0,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if E!=0{l=E
goto c
}
*_i32(a,uint32(l0)+8)=2
goto b
a:return
i:ar=int32(*_u8(a,uint32(b)+44))
if ar&1!=0{goto k
}
goto j
c:F= *_i32(a,uint32(b)+40)
n= *_i32(a,uint32(b)+48)
if n!=0{goto m
}
ay=Fn11470(m,1,F)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=ay
n:aA= *_i32(a,uint32(b)+36)
d=Fn11462(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
K= *_i32(a,uint32(b)+32)
e=Fn11462(m,(K+28)&-8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i64(a,uint32(e))=94489280513
*_i32(a,uint32(e)+16)=K
*_i64(a,uint32(e)+8)=0
h= *_i32(a,uint32(b)+36)
if h!=0{goto o
}
p:if uint32(h)<uint32(l5){goto q
}
if l5==0{f=h
goto d
}
base.MemoryCopy(m,d,l4,l5)
f=h
d:if f==0{goto e
}
L=f&3
N=0
if 4<=uint32(f){goto r
}
R=N
s:p=R+d
S=L
t:aS=int32(*_u8(a,uint32(p)))
aT=aS^54
*_u8(a,uint32(p))=uint8(aT)
T=1
U=S-T
if U!=0{p=p+T
S=U
goto t
}
e:if l7!=0{goto u
}
ba= *_i32(a,uint32(b)+4)
m.T0[ba].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+36)
bd= *_i32(a,uint32(b)+8)
m.T0[bd].(func(*base.Module,int32,int32,int32))(m,c,d,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+8)
m.T0[bf].(func(*base.Module,int32,int32,int32))(m,c,l2,l3)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(b)+12)
m.T0[bh].(func(*base.Module,int32,int32))(m,e+20,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
v:q= *_i32(a,uint32(b)+36)
if q==0{goto f
}
Y=q&3
Z=0
if 4<=uint32(q){goto w
}
ad=Z
x:s=ad+d
ae=Y
y:bt=int32(*_u8(a,uint32(s)))
bu=bt^106
*_u8(a,uint32(s))=uint8(bu)
af=1
ag=ae-af
if ag!=0{s=s+af
ae=ag
goto y
}
f:bv= *_i32(a,uint32(b)+32)
bw= *_i32(a,uint32(b)+4)
m.T0[bw].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(b)+36)
bz= *_i32(a,uint32(b)+8)
m.T0[bz].(func(*base.Module,int32,int32,int32))(m,c,d,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
t=e+20
bB= *_i32(a,uint32(b)+8)
m.T0[bB].(func(*base.Module,int32,int32,int32))(m,c,t,bv)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *_i32(a,uint32(b)+12)
m.T0[bD].(func(*base.Module,int32,int32))(m,t,c)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ah= *_i32(a,uint32(b)+36)
if ah!=0{goto z
}
A:Fn11415(m,d)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(b)+48)
if bG!=0{goto B
}
ai=c
C:Fn11415(m,ai)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
C= *_i32(a,uint32(b)+32)
if l6!=0{goto D
}
k=Fn11465(m,C,2,24)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i64(a,uint32(k))=94489280513
*_i32(a,uint32(k)+16)=C<<1
*_i64(a,uint32(k)+8)=0
aj=k+20
ak= *_i32(a,uint32(b)+32)
if ak!=0{goto E
}
g:bP= *_i32(a,uint32(b)+32)
bQ=0
*_u8(a,uint32(aj+bP<<1))=uint8(bQ)
Fn11415(m,e)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
*_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=k
goto b
l:Fn11511(m,2,8582139,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
m:G=Fn11470(m,1,n+F)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
H=1
I=n-G&(n-H)
J=G+I
*_u8(a,uint32(J-H))=uint8(I)
c=J
goto n
o:base.MemoryFill(m,d,int32(0),h)
goto p
q:aD= *_i32(a,uint32(b)+4)
m.T0[aD].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+8)
m.T0[aF].(func(*base.Module,int32,int32,int32))(m,c,l4,l5)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+12)
m.T0[aH].(func(*base.Module,int32,int32))(m,d,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+36)
f=aJ
goto d
r:w=N
F:i=w+d
aK=int32(*_u8(a,uint32(i)))
o=54
aL=aK^o
*_u8(a,uint32(i))=uint8(aL)
O=i+1
aM=int32(*_u8(a,uint32(O)))
aN=aM^o
*_u8(a,uint32(O))=uint8(aN)
P=i+2
aO=int32(*_u8(a,uint32(P)))
aP=aO^o
*_u8(a,uint32(P))=uint8(aP)
Q=i+3
aQ=int32(*_u8(a,uint32(Q)))
aR=aQ^o
*_u8(a,uint32(Q))=uint8(aR)
x=w+4
if f&-4!=x{w=x
goto F
}
if L==0{goto e
}
R=x
goto s
G:bj= *_i32(a,uint32(b)+12)
m.T0[bj].(func(*base.Module,int32,int32))(m,e+20,c)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto v
u:aU= *_i32(a,uint32(b)+4)
m.T0[aU].(func(*base.Module,int32,int32))(m,c,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(b)+36)
aX= *_i32(a,uint32(b)+8)
m.T0[aX].(func(*base.Module,int32,int32,int32))(m,c,d,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
y=Fn11211(m,l,g,1024)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if 0<y{goto H
}
W=y
I:a3=Fn11207(m,l,3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 0<=W{goto G
}
a5= *_i32(a,uint32(b)+48)
if a5!=0{goto J
}
X=c
K:Fn11415(m,X)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn11415(m,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn11415(m,e)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
goto b
H:V=y
L:a0= *_i32(a,uint32(b)+8)
m.T0[a0].(func(*base.Module,int32,int32,int32))(m,c,g,V)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
z=Fn11211(m,l,g,1024)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if 0<z{V=z
goto L
}
W=z
goto I
J:a6=int32(*_u8(a,uint32(c-1)))
X=c-a6
goto K
w:A=Z
M:j=A+d
bl=int32(*_u8(a,uint32(j)))
r=106
bm=bl^r
*_u8(a,uint32(j))=uint8(bm)
aa=j+1
bn=int32(*_u8(a,uint32(aa)))
bo=bn^r
*_u8(a,uint32(aa))=uint8(bo)
ab=j+2
bp=int32(*_u8(a,uint32(ab)))
bq=bp^r
*_u8(a,uint32(ab))=uint8(bq)
ac=j+3
br=int32(*_u8(a,uint32(ac)))
bs=br^r
*_u8(a,uint32(ac))=uint8(bs)
B=A+4
if q&-4!=B{A=B
goto M
}
if Y==0{goto f
}
ad=B
goto x
z:base.MemoryFill(m,d,int32(0),ah)
goto A
B:bH=int32(*_u8(a,uint32(c-1)))
ai=c-bH
goto C
D: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=e
bJ=0
*_u8(a,uint32(t+C))=uint8(bJ)
goto b
E:u=aj
v=t
al=ak
N:bL=int32(*_u8(a,uint32(v)))
bM=int32(*_u8(a,uint32(int32(uint32(bL)>>4))+uint32(_consts[26])))
*_u8(a,uint32(u))=uint8(bM)
D=1
bN=int32(*_u8(a,uint32(v)))
bO=int32(*_u8(a,uint32(bN&15)+uint32(_consts[26])))
*_u8(a,uint32(u+D))=uint8(bO)
am=al-D
if am!=0{u=u+2
v=v+D
al=am
goto N
}
goto g
goto g
}
func Fn3713(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,aj,b,ak,al,am,an,x,ao,y,z,ap,h,aq,ar,as int32
var at,au,n,A,B,av,C,D,aw,ax,ay,E,c,az,aA,aB int32
var aC,aD,aE,aF,o,F,G,aG,H,I,aH,aI,aJ,J,d,aK int32
var aL,aM,aN,j,aO,K,L,aP,N,O,aQ,aR,aS,P,e,aT int32
var aU,p,aV,aW,aX,aY,q,l,Q,r,R,aZ,S,a0,T,a1 int32
var s,a2,k,a3,a4,U,a5,g,a6,a7,t,V,a8,W,a9,ba int32
var X,bb,bc,bd,be,bf,Y,bg,bh,bi,bj,bk,bl,u,Z,aa int32
var bm,ab,ac,bn,bo,bp,ad,f,bq,br,bs,bt,bu,bv int32
var i,ae,af,ag,ah,bw,bx,by,v,ai int64
w=0
aj=m.G0
b=aj-128
m.G0=b
*_i32(a,uint32(b)+124)=w
ak= *_i32(a,uint32(l0)+28)
al= *(*int32)(unsafe.Add(a,_consts[27]))
*_i32(a,uint32(b)+68)=al
*_i32(a,uint32(b)+64)=b+124
*_i32(a,uint32(b)+72)=b+112
*_i32(a,uint32(b)+76)=b+120
am=Fn11538(m,ak,8391717,b- -64)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto b
}
x= *_i32(a,uint32(b)+124)
if x==0{h=w
goto k
}
ao= *_i32(a,uint32(x))
y= *_i32(a,uint32(ao-24))
if y!=0{h=y
goto k
}
z=0
Fn13876(m,z,9048938,z)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:m.G0=b+128
return
a:return
k:i= *_i64(a,uint32(b)+112)
if i<=24577{goto p
}
ag=i-24578
if 25<uint64(ag){goto l
}
ah=int64(1)<<(uint(ag)%64)
if ah&20687!=0{goto q
}
if ah&33554992==0{goto l
}
aq=1
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(aq)
i:bi=0
*_u8(a,uint32(b)+111)=uint8(bi)
bj= *_i32(a,uint32(b)+120)
ai=Fn13638(m,bj,b+111)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=int32(*_u8(a,uint32(b)+111))
if bl==1{goto r
}
if uint64(ai-2147483648)<=18446744069414584319{goto s
}
*_u32(a,uint32(b)+88)=uint32(ai)
bs= *_i32(a,uint32(b)+112)
bt=Fn35999(m,h,bs,b+88)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{goto g
}
*_i32(a,uint32(l1)+8)=2
goto b
h:Fn11511(m,2,8714433,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=3
goto b
m:bc= *_i32(a,uint32(b)+120)
bd=Fn13668(m,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+112)
if bd!=0{goto t
}
Y=0
u:bg=Fn35999(m,h,bf,Y)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto g
}
*_i32(a,uint32(l1)+8)=2
goto b
l:if uint64(i-25344)<3{goto i
}
if i!=24843{goto h
}
goto m
n:s= *_i32(a,uint32(b)+120)
a2=int32(*_u8(a,uint32(s)+8))
if a2==6{goto v
}
U=Fn13649(m,s)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if U==0{goto b
}
by= *_i64(a,uint32(b)+112)
g=U
v=by
o:a6=Fn35999(m,h,base.I32_wrap_i64(v),g+20)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
t= *_i32(a,uint32(g)+4)
V=t&64
if a6!=0{goto w
}
if V!=0{goto g
}
ba= *_i32(a,uint32(g))
X=ba-1
*_i32(a,uint32(g))=X
if X!=0{goto g
}
if t&128!=0{goto x
}
Fn11415(m,g)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto g
y:switch base.I32_wrap_i64(ae)-3{case 0,1,2,5,6,7,8,9,10,11,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42:goto h
case 3,4:goto m
default:goto i
case 13,14:goto z
case 43,45,46:goto n
}
q:aN=1
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(aN)
goto n
A:aC=0
*_u8(a,uint32(b)+111)=uint8(aC)
aD= *_i32(a,uint32(b)+120)
bx=Fn13638(m,aD,b+111)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=int32(*_u8(a,uint32(b)+111))
if aF==1{goto B
}
*_i64(a,uint32(b)+96)=0
*_i64(a,uint32(b)+88)=bx
aL=Fn35999(m,h,20482,b+88)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto g
}
*_i32(a,uint32(l1)+8)=2
goto b
C:ar=0
*_u8(a,uint32(b)+111)=uint8(ar)
as= *_i32(a,uint32(b)+120)
bw=Fn13638(m,as,b+111)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u8(a,uint32(b)+111))
if au==1{goto D
}
*_i64(a,uint32(b)+96)=0
*_i64(a,uint32(b)+88)=bw
aA=Fn35999(m,h,20485,b+88)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto g
}
*_i32(a,uint32(l1)+8)=2
goto b
p:ae=i-2
if uint64(ae)<=49{goto y
}
af=i-20481
if 4<uint64(af){goto h
}
switch base.I32_wrap_i64(af)-1{case 0:goto A
case 1,2:goto h
case 3:goto C
default:goto i
}
D:n= *_i32(a,uint32(b)+120)
A=int32(*_u8(a,uint32(n)+8))
if A==10{goto E
}
C=n
D=A
F:switch D&255-2{case 0:goto G
case 1:goto H
case 2:goto I
case 3:goto J
case 4:goto K
case 5:goto L
case 6:goto M
case 7:goto N
case 8,9,13,15:goto O
case 10:goto P
case 11:goto Q
case 12:goto R
case 14:goto S
case 16:goto T
case 17:goto U
default:E=8793884
}
V:c=E
c: *_i32(a,uint32(b)+16)=c
Fn11510(m,3,8754794,b+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
T:E=8787396
goto V
H:c=8879606
goto c
G:c=8905609
goto c
O:base.Wasm_trap_unreachable()
for{}
U:c=8524527
goto c
S:c=9023364
goto c
R:c=9017202
goto c
L:c=8423666
goto c
Q:c=8952703
goto c
P:c=8952984
goto c
N:c=8987399
goto c
K:c=8850815
goto c
J:c=8524692
goto c
I:c=8482294
goto c
M:aw= *_i32(a,uint32(C))
ax= *_i32(a,uint32(aw)+16)
ay= *_i32(a,uint32(ax)+4)
c=ay+20
goto c
E:B= *_i32(a,uint32(n))
av=int32(*_u8(a,uint32(B)+16))
C=B+8
D=av
goto F
B:o= *_i32(a,uint32(b)+120)
F=int32(*_u8(a,uint32(o)+8))
if F==10{goto W
}
H=o
I=F
X:switch I&255-2{case 0:goto Y
case 1:goto Z
case 2:goto aa
case 3:goto ab
case 4:goto ac
case 5:goto ad
case 6:goto ae
case 7:goto af
case 8,9,13,15:goto ag
case 10:goto ah
case 11:goto ai
case 12:goto aj
case 14:goto ak
case 16:goto al
case 17:goto am
default:J=8793884
}
an:d=J
d: *_i32(a,uint32(b)+32)=d
Fn11510(m,3,8754732,b+32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
al:J=8787396
goto an
Z:d=8879606
goto d
Y:d=8905609
goto d
ag:base.Wasm_trap_unreachable()
for{}
am:d=8524527
goto d
ak:d=9023364
goto d
aj:d=9017202
goto d
ad:d=8423666
goto d
ai:d=8952703
goto d
ah:d=8952984
goto d
af:d=8987399
goto d
ac:d=8850815
goto d
ab:d=8524692
goto d
aa:d=8482294
goto d
ae:aH= *_i32(a,uint32(H))
aI= *_i32(a,uint32(aH)+16)
aJ= *_i32(a,uint32(aI)+4)
d=aJ+20
goto d
W:G= *_i32(a,uint32(o))
aG=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aG
goto X
z:j= *_i32(a,uint32(b)+120)
aO=int32(*_u8(a,uint32(j)+8))
if aO!=7{goto ao
}
aU= *_i32(a,uint32(j))
p=Fn3674(m,h,aU,3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+88)=p
if p==0{goto ap
}
aW= *_i32(a,uint32(b)+112)
aX=Fn35999(m,h,aW,p)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
q=b+88
l= *_i32(a,uint32(q))
if l!=0{goto aq
}
ar:if aX==0{goto g
}
*_i32(a,uint32(l1)+8)=2
goto b
ao:K=int32(*_u8(a,uint32(j)+8))
if K==10{goto as
}
N=j
O=K
at:switch O&255-2{case 0:goto au
case 1:goto av
case 2:goto aw
case 3:goto ax
case 4:goto ay
case 5:goto az
case 6:goto aA
case 7:goto aB
case 8,9,13,15:goto aC
case 10:goto aD
case 11:goto aE
case 12:goto aF
case 14:goto aG
case 16:goto aH
case 17:goto aI
default:P=8793884
}
aJ:e=P
e: *_i32(a,uint32(b)+48)=e
Fn11510(m,3,8754929,b+48)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
aH:P=8787396
goto aJ
av:e=8879606
goto e
au:e=8905609
goto e
aC:base.Wasm_trap_unreachable()
for{}
aI:e=8524527
goto e
aG:e=9023364
goto e
aF:e=9017202
goto e
az:e=8423666
goto e
aE:e=8952703
goto e
aD:e=8952984
goto e
aB:e=8987399
goto e
ay:e=8850815
goto e
ax:e=8524692
goto e
aw:e=8482294
goto e
aA:aQ= *_i32(a,uint32(N))
aR= *_i32(a,uint32(aQ)+16)
aS= *_i32(a,uint32(aR)+4)
e=aS+20
goto e
as:L= *_i32(a,uint32(j))
aP=int32(*_u8(a,uint32(L)+16))
N=L+8
O=aP
goto at
ap: *_i32(a,uint32(l1)+8)=2
goto b
aq:Q= *_i32(a,uint32(l))
if Q!=0{goto aK
}
T=l
aL:Fn11415(m,T)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(q))=0
goto ar
aK:r=l+4
R=Q
aM:Fn35919(m,R)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
S= *_i32(a,uint32(r))
if S!=0{r=r+4
R=S
goto aM
}
a0= *_i32(a,uint32(q))
T=a0
goto aL
v:k= *_i32(a,uint32(s))
a3=int32(*_u8(a,uint32(k)+4))
if a3&64!=0{g=k
v=i
goto o
}
a4= *_i32(a,uint32(k))
*_i32(a,uint32(k))=a4+1
g=k
v=i
goto o
w:if V!=0{goto j
}
a8= *_i32(a,uint32(g))
W=a8-1
*_i32(a,uint32(g))=W
if W!=0{goto j
}
if t&128!=0{goto aN
}
Fn11415(m,g)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
j: *_i32(a,uint32(l1)+8)=2
goto b
aN:Fn38023(m,g)
a=m.M
goto j
x:Fn38023(m,g)
a=m.M
goto g
t:Y=28253016
goto u
r:u= *_i32(a,uint32(b)+120)
Z=int32(*_u8(a,uint32(u)+8))
if Z==10{goto aO
}
ab=u
ac=Z
aP:switch ac&255-2{case 0:goto aQ
case 1:goto aR
case 2:goto aS
case 3:goto aT
case 4:goto aU
case 5:goto aV
case 6:goto aW
case 7:goto aX
case 8,9,13,15:goto aY
case 10:goto aZ
case 11:goto a0
case 12:goto a1
case 14:goto a2
case 16:goto a3
case 17:goto a4
default:ad=8793884
}
a5:f=ad
f: *_i32(a,uint32(b))=f
Fn11510(m,3,8754681,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
a3:ad=8787396
goto a5
aR:f=8879606
goto f
aQ:f=8905609
goto f
aY:base.Wasm_trap_unreachable()
for{}
a4:f=8524527
goto f
a2:f=9023364
goto f
a1:f=9017202
goto f
aV:f=8423666
goto f
a0:f=8952703
goto f
aZ:f=8952984
goto f
aX:f=8987399
goto f
aU:f=8850815
goto f
aT:f=8524692
goto f
aS:f=8482294
goto f
aW:bn= *_i32(a,uint32(ab))
bo= *_i32(a,uint32(bn)+16)
bp= *_i32(a,uint32(bo)+4)
f=bp+20
goto f
aO:aa= *_i32(a,uint32(u))
bm=int32(*_u8(a,uint32(aa)+16))
ab=aa+8
ac=bm
goto aP
s:Fn11511(m,3,8959646,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
goto b
}
func Fn4773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var k,ab,c,w,ac,x,d,ad,y,ae,z,l,A,af,B,ag int32
var b,ah,n,ai,aj,ak,al,am,an,ao,C,ap,aq,ar,as,at int32
var o,au,av,aw,ax,ay,az,aA,p,aB,aC,aD,aE,aF,aG,aH int32
var q,aI,aJ,aK,aL,aM,aN,aO,r,aP,aQ,aR,aS,aT,aU,e int32
var D,h,E,F,s,j,aV,G,aW,aX,aY,aZ,a0,a1,a2,a3 int32
var a4,a5,H,a6,a7,a8,a9,ba,bb,I,J,K,bc,bd,be,bf int32
var bg,L,N,O,bh,bi,bj,bk,bl,P,Q,R,bm,bn,bo,bp int32
var f,S,i,T,bq,U,V,br,W,bs,X,Y,t,Z,bt,u int32
var g int32
var bu,aa,bv,v int64
k=0
ab=m.G0
c=ab-16
m.G0=c
*_i32(a,uint32(c)+12)=k
w= *_i32(a,uint32(l0))
if w==k{goto m
}
ac= *_i32(a,uint32(w)+104)
x=ac
n:bu= *_i64(a,uint32(x)+32)
if l4==0{b=k
goto h
}
d=Fn4807(m,l0,l4,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if d==0{goto o
}
y= *_i32(a,uint32(l0))
if y==0{goto p
}
ae= *_i32(a,uint32(y)+104)
z=ae
q:aa= *_i64(a,uint32(z)+48)
if aa==0{b=d
goto h
}
bv=int64(*_u32(a,uint32(d)+16))
if bv<=aa{b=d
goto h
}
*_i64(a,uint32(l0)+8)=37
l=0
A= *_i32(a,uint32(d)+4)
if A&64!=0{g=l
goto b
}
af= *_i32(a,uint32(d))
B=af-1
*_i32(a,uint32(d))=B
if B!=0{g=l
goto b
}
if A&128!=0{goto r
}
Fn11415(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
g=l
b:m.G0=c+16
return g
m:x=0
goto n
h:if l2!=0{goto s
}
E=k
F=0
t:s=F
j=E
v=bu
i:if s==0{goto u
}
T= *_i32(a,uint32(l0))
if T==0{goto v
}
bq= *_i32(a,uint32(T)+36)
U=bq
w:if U==0{goto j
}
switch j{case 0,15,22,24,32:goto j
default:}
if 0<v{goto x
}
j:if b==0{goto g
}
V= *_i32(a,uint32(b)+4)
if V&64!=0{goto g
}
br= *_i32(a,uint32(b))
W=br-1
*_i32(a,uint32(b))=W
if W!=0{goto g
}
if V&128!=0{goto y
}
Fn11415(m,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
g: *_i32(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+8)=j
if 33<=uint32(j){goto k
}
X=1
if base.I32_wrap_i64(int64(base.Ui64(int64(4318068737))>>(uint(base.I64_extend_i32_u(j))%64)))&X==0{goto k
}
g=X
goto b
a:return 0
o: *_i64(a,uint32(l0)+8)=4294966295
g=0
goto b
p:z=0
goto q
r:Fn38023(m,d)
a=m.M
g=l
goto b
c:E=h
F=1
goto t
s:switch l1-1{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
default:}
if b==0{goto E
}
ah= *_i32(a,uint32(l0))
n=20
ai= *_i32(a,uint32(l2)+16)
aj= *_i32(a,uint32(l3)+16)
ak= *_i32(a,uint32(b)+16)
al= *_i32(a,uint32(c)+12)
am=Fn36552(m,ah,l2+n,ai,l3+n,aj,b+n,ak,l5,al,0,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e=am
d:if e!=21{goto F
}
D=0
G:h=D
goto c
D:if b==0{goto H
}
aO= *_i32(a,uint32(l0))
r=20
aP= *_i32(a,uint32(l2)+16)
aQ= *_i32(a,uint32(l3)+16)
aR= *_i32(a,uint32(b)+16)
aS= *_i32(a,uint32(c)+12)
aT=Fn36552(m,aO,l2+r,aP,l3+r,aQ,b+r,aR,l5,aS,0,3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
e=aT
goto d
C:if b==0{goto I
}
aH= *_i32(a,uint32(l0))
q=20
aI= *_i32(a,uint32(l2)+16)
aJ= *_i32(a,uint32(l3)+16)
aK= *_i32(a,uint32(b)+16)
aL= *_i32(a,uint32(c)+12)
aM=Fn36552(m,aH,l2+q,aI,l3+q,aJ,b+q,aK,l5,aL,0,4)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e=aM
goto d
B:if b==0{goto J
}
aA= *_i32(a,uint32(l0))
p=20
aB= *_i32(a,uint32(l2)+16)
aC= *_i32(a,uint32(l3)+16)
aD= *_i32(a,uint32(b)+16)
aE= *_i32(a,uint32(c)+12)
aF=Fn36552(m,aA,l2+p,aB,l3+p,aC,b+p,aD,l5,aE,0,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e=aF
goto d
A:if b==0{goto K
}
at= *_i32(a,uint32(l0))
o=20
au= *_i32(a,uint32(l2)+16)
av= *_i32(a,uint32(l3)+16)
aw= *_i32(a,uint32(b)+16)
ax= *_i32(a,uint32(c)+12)
ay=Fn36552(m,at,l2+o,au,l3+o,av,b+o,aw,l5,ax,0,2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e=ay
goto d
z:ao= *_i32(a,uint32(l0))
C=20
ap= *_i32(a,uint32(l2)+16)
aq= *_i32(a,uint32(l3)+16)
ar=Fn36564(m,ao,l2+C,ap,l3+C,aq,l5)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e=ar
goto d
E:h= -1001
goto c
K:h= -1001
goto c
J:h= -1001
goto c
I:h= -1001
goto c
H:h= -1001
goto c
F:D=e
goto G
L:Y= *_i32(a,uint32(l0))
t=0
if Y==t{u=t
goto l
}
Z= *_i32(a,uint32(Y)+540)
if Z==0{u=t
goto l
}
bt= *_i32(a,uint32(Z)+24)
u=bt
l: *_i32(a,uint32(l0)+12)=u
g=0
goto b
u:switch l1-1{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
default:}
if b==0{i= -1001
goto e
}
aV= *_i32(a,uint32(l0))
G=20
aW= *_i32(a,uint32(l3)+16)
aX= *_i32(a,uint32(b)+16)
aY= *_i32(a,uint32(c)+12)
aZ=Fn36551(m,aV,l3+G,aW,b+G,aX,l5,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
f=aZ
f:if f!=21{goto R
}
S=0
S:i=S
e:s=1
j=i
goto i
Q:if b==0{i= -1001
goto e
}
bl= *_i32(a,uint32(l0))
P=20
Q=l3+P
R= *_i32(a,uint32(l3)+16)
bm= *_i32(a,uint32(b)+16)
bn= *_i32(a,uint32(c)+12)
bo=Fn36552(m,bl,Q,R,Q,R,b+P,bm,l5,bn,0,3)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
f=bo
goto f
P:if b==0{i= -1001
goto e
}
bg= *_i32(a,uint32(l0))
L=20
N=l3+L
O= *_i32(a,uint32(l3)+16)
bh= *_i32(a,uint32(b)+16)
bi= *_i32(a,uint32(c)+12)
bj=Fn36552(m,bg,N,O,N,O,b+L,bh,l5,bi,0,4)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
f=bj
goto f
O:if b==0{i= -1001
goto e
}
bb= *_i32(a,uint32(l0))
I=20
J=l3+I
K= *_i32(a,uint32(l3)+16)
bc= *_i32(a,uint32(b)+16)
bd= *_i32(a,uint32(c)+12)
be=Fn36552(m,bb,J,K,J,K,b+I,bc,l5,bd,0,1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
f=be
goto f
N:if b==0{i= -1001
goto e
}
a5= *_i32(a,uint32(l0))
H=20
a6= *_i32(a,uint32(l3)+16)
a7= *_i32(a,uint32(b)+16)
a8= *_i32(a,uint32(c)+12)
a9=Fn36553(m,a5,l3+H,a6,b+H,a7,l5,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
f=a9
goto f
M:a1= *_i32(a,uint32(l0))
a2= *_i32(a,uint32(l3)+16)
a3=Fn36563(m,a1,l3+20,a2,l5)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
f=a3
goto f
R:S=f
goto S
k:goto L
x:s=0
v=v-1
goto i
v:U=0
goto w
y:Fn38023(m,b)
a=m.M
goto g
}
func Fn4812(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,aK,c,u,aL,D,aM,aN,W,X,aO,Y,aP,Z,aa,ab int32
var E,aQ,aR,d,aS,i,aT,aU,aV,aW,aX,aY,F,G,aZ,ac int32
var a0,a1,v,w,x,y,a2,z,ad,H,ae,a3,a4,e,a5,j int32
var a6,a7,a8,a9,ba,bb,I,bc,af,bd,be,k,l,n,o,bf int32
var ag,ah,ai,p,f,J,K,aj,ak,bg,al,bh,bi,L,am,an int32
var bj,bk,q,ao,ap,bl,bm,r,bn,bo,b,A,aq,bp,ar,as int32
var bq,br,bs,at,bt,bu,s,au,N,av,bv,O,aw,ax,P,B int32
var bw,Q,R,t,ay,S,az,aA,aB,T,bx,aC,aD,aE,by,g int32
var bz,bA,bB,bC,aF,bD,aG,bE,aH int32
var bF,bG,bH,aI,U,aJ,V,C,bI int64
_,_=bz,bB
h=0
aK=m.G0
c=aK-32
m.G0=c
*_i64(a,uint32(c))=0
u= *_i32(a,uint32(l0)+28)
if l2!=0{goto p
}
if uint32(u-3)<=4294967293{goto q
}
Z=l0+48
aa=1
ab=6
E=9
aQ=int32(*_u8(a,uint32(l0)+56))
if aQ==10{goto r
}
d=Z
s:aS=int32(*_u8(a,uint32(d)+8))
if aS!=7{goto t
}
i= *_i32(a,uint32(d))
aT= *_i32(a,uint32(i))
if uint32(aT)<2{goto h
}
aU=Fn13279(m,i)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=aU
aW=int32(*_u8(a,uint32(i)+4))
if aW&64!=0{goto h
}
aX= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aX-1
aY=int32(*_u8(a,uint32(d)+8))
if aY==7{goto h
}
v=d
w=E
x=aa
y=ab
i:Fn11503(m,w,x,0,y,v)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
f:m.G0=c+32
return
c:J= *_i32(a,uint32(l0)+16)
K=J-16
aj= *_i32(a,uint32(K))
if aj==0{goto u
}
if aj!=0{}
al=J-8
*_i64(a,uint32(al))=0
bh=Fn13254(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bh
L= *_i32(a,uint32(p))
am= *_i32(a,uint32(L)+20)
if am==0{goto f
}
an=J-4
bj= *_i32(a,uint32(L)+8)
bk= *_i32(a,uint32(L)+16)
q=bk
ao=am
v:ap=int32(*_u8(a,uint32(q+8)))
if ap!=6{goto w
}
r= *_i32(a,uint32(q))
bn=int32(*_u8(a,uint32(r)+4))
if bn&64!=0{b=r
goto k
}
bo= *_i32(a,uint32(r))
*_i32(a,uint32(r))=bo+1
b=r
k:A= *_i32(a,uint32(b)+16)
if A==0{goto x
}
as= *_i32(a,uint32(K))
if l2!=0{goto y
}
at=b+20
bH= *_i64(a,uint32(c))
bt=Fn36454(m,as,at,A,at,A,bH)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
s=bt
z: *_i32(a,uint32(an))=0
*_i32(a,uint32(al))=s
if uint32(s)<33{goto A
}
B:au= *_i32(a,uint32(K))
N=0
if au==N{O=N
goto l
}
av= *_i32(a,uint32(au)+540)
if av==0{O=N
goto l
}
bv= *_i32(a,uint32(av)+24)
O=bv
l: *_i32(a,uint32(an))=O
*_i64(a,uint32(c)+8)=base.I64_extend_i32_u(s)
aw=4
C: *_i32(a,uint32(c)+16)=aw
ax= *_i32(a,uint32(l1))
P=int32(*_i8(a,uint32(b)+20))
if 57<P{goto g
}
B= *_i32(a,uint32(b)+16)
if P<=47{goto D
}
E:Q=b+20
R=c+24
t=0
ay=int32(*_u8(a,uint32(Q)))
S=base.B2i32(ay==45)
az=Q+S
aI=int64(*_i8(a,uint32(az)))
if base.B2i32(1<uint32(B))&base.B2i32(aI==48)!=0{g=t
goto d
}
if 19<B-S{g=t
goto d
}
U=aI-48
*_i64(a,uint32(R))=U
if ay==45{goto F
}
aA=1
G:if B!=aA{goto H
}
C=U
I:by=int32(*_u8(a,uint32(Q)))
if by==45{goto J
}
if C<0{g=t
goto d
}
K:g=1
d:if g==0{goto g
}
bI= *_i64(a,uint32(c)+24)
bz=Fn13303(m,ax,bI,c+8)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
L:aF= *_i32(a,uint32(b)+4)
if aF&64!=0{goto b
}
bD= *_i32(a,uint32(b))
aG=bD-1
*_i32(a,uint32(b))=aG
if aG!=0{goto b
}
if aF&128==0{goto m
}
Fn38023(m,b)
a=m.M
b:aH=ao-1
if aH!=0{q=q+(32-bj<<2&16)
ao=aH
goto v
}
goto f
n:bF= *_i64(a,uint32(ag))
*_i64(a,uint32(c))=bF
p=ah
f=ai
goto c
e:Fn11503(m,n,l,0,o,k)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto f
o:ad=l0- -64
H=9
ae=6
a3=int32(*_u8(a,uint32(l0)+72))
if a3==10{goto M
}
e=ad
N:a5=int32(*_u8(a,uint32(e)+8))
if a5!=7{goto O
}
j= *_i32(a,uint32(e))
a6= *_i32(a,uint32(j))
if uint32(a6)<2{goto j
}
a7=Fn13279(m,j)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(e)+8)=775
*_i32(a,uint32(e))=a7
a9=int32(*_u8(a,uint32(j)+4))
if a9&64!=0{goto j
}
ba= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ba-1
bb=int32(*_u8(a,uint32(e)+8))
if bb==7{goto j
}
k=e
l=2
n=H
o=ae
goto e
p:if u&-2!=2{goto P
}
D=l0+48
aM=int32(*_u8(a,uint32(l0)+56))
if aM==6{goto Q
}
W=1
X=Fn11520(m,D,W)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if X!=0{z=X
goto o
}
k=D
l=W
n=9
o=4
goto e
P:Fn11502(m,2,3)
a=m.M
aL=m.ExcPending
if aL==0{k=h
l=h
n=1
o=h
goto e
}
a:return
Q:aN= *_i32(a,uint32(D))
z=aN
goto o
q:Y=1
Fn11502(m,Y,2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
v=0
w=Y
x=h
y=h
goto i
r:aR= *_i32(a,uint32(Z))
d=aR+8
goto s
t:v=d
w=E
x=aa
y=ab
goto i
h:if u==1{goto R
}
F=l0- -64
G=0
aZ=int32(*_u8(a,uint32(l0)+72))
if aZ==4{ag=F
ah=d
ai=G
goto n
}
ac=2
a0=Fn11526(m,F,c,ac)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{p=d
f=G
goto c
}
v=F
w=E
x=ac
y=G
goto i
R:p=d
f=0
goto c
M:a4= *_i32(a,uint32(ad))
e=a4+8
goto N
O:k=e
l=2
n=H
o=ae
goto e
j:if u==2{p=e
f=z
goto c
}
I=l0+80
bc=int32(*_u8(a,uint32(l0)+88))
if bc==4{ag=I
ah=e
ai=z
goto n
}
af=3
bd=Fn11526(m,I,c,af)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{p=e
f=z
goto c
}
k=I
l=af
n=H
o=0
goto e
u:ak=0
Fn13876(m,ak,9058008,ak)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto f
w:if ap==0{goto b
}
bl=Fn13655(m,q)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
b=bl
goto k
m:Fn11415(m,b)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
x:aq= *_i32(a,uint32(b)+4)
if aq&64!=0{goto b
}
bp= *_i32(a,uint32(b))
ar=bp-1
*_i32(a,uint32(b))=ar
if ar!=0{goto b
}
if aq&128==0{goto m
}
Fn38023(m,b)
a=m.M
goto b
y:bq= *_i32(a,uint32(f)+16)
bG= *_i64(a,uint32(c))
br=Fn36454(m,as,f+20,bq,b+20,A,bG)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
s=br
goto z
A:if base.I32_wrap_i64(int64(base.Ui64(int64(4318068737))>>(uint(base.I64_extend_i32_u(s))%64)))&1!=0{aw=3
goto C
}
goto B
g:bB=Fn13286(m,ax,b,c+8)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto L
D:if P!=45{goto g
}
bw=int32(*_u8(a,uint32(b)+21))
if uint32((bw-58)&255)<246{goto g
}
goto E
F:aA=2
goto G
H:aB=S^ -1+B
aJ=U
T=az+1
S:bx=int32(*_u8(a,uint32(T)))
aC=bx-48
if 9<uint32(aC&255){g=t
goto d
}
V=aJ*10+base.I64_extend_i32_u(aC)&255
*_i64(a,uint32(R))=V
aD=1
aE=aB-aD
if aE!=0{aB=aE
aJ=V
T=T+aD
goto S
}
C=V
goto I
J:if C-1<0{g=t
goto d
}
*_i64(a,uint32(R))=0-C
goto K
}
func Fn4850(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,ap,f,E,F,G,aq,n,ar,H,as,at,I,J,K,L int32
var au,o,p,N,O,av,P,c,aw,b,Q,ax,R,q,h,r int32
var s,S,ay,T,U,V,t,W,az,d,X,aA,aB,aC,aD,Y int32
var aE,aF,aG,aH,aI,aJ,i,Z,aK,aa,ab,ac,aL,ad,aM,ae int32
var af,u,ag,aN,g,v,aO,aP,aQ,j,aR,aS,aT,aU,aV,k int32
var ah,aW,ai,aX,aY,w,aZ,aj,x,a0,y,a1,z,a2,a3,ak int32
var a4,al,e,am,an,A,ao,a5,B int32
var a6,C,l int64
_,_,_=aI,aU,a2
D=0
ap=m.G0
f=ap-16
m.G0=f
*_i64(a,uint32(f)+8)=0
E= *_i32(a,uint32(l0)+28)
if 2<=uint32(E){goto j
}
if E==0{goto c
}
n=l0+48
ar=int32(*_u8(a,uint32(l0)+56))
if ar==4{goto k
}
H=1
as=Fn11526(m,n,f+8,H)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=0{goto c
}
I=9
J=n
K=H
l:L=0
Fn11503(m,I,K,L,L,J)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d:m.G0=f+16
return
c:o= *_i32(a,uint32(l0)+16)
p=o-16
N= *_i32(a,uint32(p))
if N==0{goto m
}
if N!=0{}
P=o-8
*_i64(a,uint32(P))=0
c= *_i32(a,uint32(p))
C= *_i64(a,uint32(f)+8)
aw=m.G0
b=aw-448
m.G0=b
Q=Fn36487(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
switch Q{case 0,15,21,22,23,24,25,32,42:goto n
default:e=Q
}
b:m.G0=b+448
am=o-4
*_i32(a,uint32(am))=0
*_i32(a,uint32(P))=e
switch e{case 0,15,21,22,24,32:goto o
default:}
an= *_i32(a,uint32(p))
A=0
if an==A{B=A
goto e
}
ao= *_i32(a,uint32(an)+540)
if ao==0{B=A
goto e
}
a5= *_i32(a,uint32(ao)+24)
B=a5
e: *_i32(a,uint32(am))=B
*_i32(a,uint32(l1)+8)=2
goto d
j:F=1
G=0
Fn11502(m,G,F)
a=m.M
aq=m.ExcPending
if aq==0{I=F
J=G
K=D
goto l
}
a:return
k:a6= *_i64(a,uint32(n))
*_i64(a,uint32(f)+8)=a6
goto c
m:O=0
Fn13876(m,O,9058008,O)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto d
n:R=int32(*_u16(a,uint32(c)+1))
q=R&32
if R&2!=0{goto p
}
ab=0
if C!=0{goto q
}
ad=D
r:if c==0{goto s
}
aM= *_i32(a,uint32(c)+36)
ae=aM
t:if ae==0{e=ab
goto b
}
if q!=0{goto u
}
af=8
v:u=0
ag=ab
w:if c==0{goto x
}
aN= *_i32(a,uint32(c)+40)
g=aN+u*16800
y: *_i32(a,uint32(b)+404)=2
*_i32(a,uint32(b)+400)=9836296
*_i32(a,uint32(b)+396)=af
*_i32(a,uint32(b)+392)=8406822
*_i32(a,uint32(b)+388)=ad
*_i32(a,uint32(b)+380)=10
*_i32(a,uint32(b)+376)=9605768
*_i64(a,uint32(b)+368)=0
*_i32(a,uint32(b)+384)=b+416
v=Fn36455(m,g,b+368,5,1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
switch v{case 0,15,21,22,23,24,25,32:goto z
default:j=v
}
f:switch j{case 0,15,21,22,23,24,25,32,42:k=ag
goto g
default:}
aR= *_i32(a,uint32(g)+144)
if aR!=0{goto A
}
B:aU=Fn36461(m,g,j,9385479)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
k=19
g:ah=u+1
if c==0{goto C
}
aW= *_i32(a,uint32(c)+36)
ai=aW
D:if uint32(ah)<uint32(ai){u=ah
ag=k
goto w
}
e=k
goto b
h:if c==0{goto E
}
aZ= *_i32(a,uint32(c)+36)
aj=aZ
F:if aj==0{e=w
goto b
}
x=0
G:if c==0{goto H
}
a0= *_i32(a,uint32(c)+40)
y=a0+x*16800
I:a1= *_i32(a,uint32(y)+12)
if a1!=0{goto J
}
K:ak=x+1
if c==0{goto L
}
a4= *_i32(a,uint32(c)+36)
al=a4
M:if uint32(ak)<uint32(al){x=ak
goto G
}
e=w
goto b
p:l=0
*_i64(a,uint32(b)+16)=l
*_i64(a,uint32(b)+40)=l
*_i64(a,uint32(b)+32)=l
*_i64(a,uint32(b)+24)=l
h=4
*_u8(a,uint32(b)+20)=uint8(h)
r=8
*_u8(a,uint32(b)+17)=uint8(r)
*_i32(a,uint32(b)+24)=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(r)%32))^base.I32_rotr(h,r)
s=base.I32_wrap_i64(C)
S=8
*_i32(a,uint32(b)+40)=int32(uint32((s^base.I32_rotr(s,int32(16)))&-16711936)>>(uint(S)%32))^base.I32_rotr(s,S)
if c==0{goto N
}
ay= *_i32(a,uint32(c)+36)
T=ay
O:if T==0{goto P
}
if q!=0{goto Q
}
U=24
R:V=0
t=V
W=V
S:if c==0{goto T
}
az= *_i32(a,uint32(c)+40)
d=az+t*16800
U:X=b+16
aA= *_i32(a,uint32(d)+28)
*_i32(a,uint32(d)+28)=aA+1
aB=128
*_u8(a,uint32(X))=uint8(aB)
aC=int32(*_u16(a,uint32(d)+28))
aD=Fn2321(m,aC)
a=m.M
*_i32(a,uint32(X)+12)=aD
*_u8(a,uint32(b)+17)=uint8(U)
*_i32(a,uint32(b)+380)=28
*_i64(a,uint32(b)+368)=0
*_i32(a,uint32(b)+376)=b+16
Y=Fn36455(m,d,b+368,2,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
switch Y{case 0,15,21,22,23,24,25,32,42:i=W
goto i
default:}
aF= *_i32(a,uint32(d)+144)
if aF!=0{goto V
}
W:aI=Fn36461(m,d,Y,9386656)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
i=19
i:Z=t+1
if c==0{goto X
}
aK= *_i32(a,uint32(c)+36)
aa=aK
Y:if uint32(Z)<uint32(aa){t=Z
W=i
goto S
}
w=i
goto h
N:T=0
goto O
P:w=0
goto h
Q:U=8
goto R
T:d=0
goto U
V:aG= *_i32(a,uint32(d)+128)
aH= *_i32(a,uint32(aG)+540)
if aH!=0{i=19
goto i
}
goto W
X:aa=0
goto Y
Z:aX=Fn36456(m,c,17,9421653,9542504,40)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
e=aX
goto b
q: *_i64(a,uint32(b))=C
ac=Fn37958(m,b+416,22,9012999,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if 21<uint32(ac){goto Z
}
ad=ac
goto r
s:ae=0
goto t
u:af=0
goto v
x:g=0
goto y
z:if q==0{j=v
goto f
}
aP=Fn36535(m,g,b+16,350,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
j=aP
goto f
A:aS= *_i32(a,uint32(g)+128)
aT= *_i32(a,uint32(aS)+540)
if aT!=0{k=19
goto g
}
goto B
C:ai=0
goto D
E:aj=0
goto F
H:y=0
goto I
J:z=0
a2=Fn36535(m,y,z,z,z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto K
L:al=0
goto M
o: *_i32(a,uint32(l1)+8)=3
goto d
}
func Fn5473(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,ad,b,ae,af,ag,y,c,ah,ai,aj,ak,al,am,an,z int32
var i,ao,A,ap,aq,ar,j,as,B,at,f,au,C,av,aw,ax int32
var D,E,F,ay,az,G,aA,aB,H,aC,aD,aE,aF,I,aG,aH int32
var J,aI,aJ,d,aK,K,aL,L,aM,aN,N,aO,aP,aQ,e,aR int32
var aS,aT,aU,aV,O,aW,P,Q,aX,q,aY,aZ,a0,a1,a2,r int32
var a3,a4,a5,R,a6,S,T,a7,U,a8,a9,ba,bb,bc,bd,V int32
var be,g,W,bf,X,k,Y,l,bg,s,bh,t,bi,bj,Z,bk int32
var aa,u,bl,v,bm,ab,bn,w,bo,n,bp,bq,o,ac,p,br int32
var x,bs,bt,bu,bv int32
_,_,_,_,_=aC,aI,a4,a8,bp
h=0
ad=m.G0
b=ad-144
m.G0=b
*_i32(a,uint32(b)+132)=h
*_i32(a,uint32(b)+128)=h
*_i32(a,uint32(b)+124)=h
*_i32(a,uint32(b)+112)=h
*_i32(a,uint32(b)+108)=h
ae= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+84))=b+104
*_i32(a,uint32(b+80))=b+124
*_i32(a,uint32(b+76))=b+108
*_i32(a,uint32(b+72))=b+128
*_i32(a,uint32(b+68))=b+112
*_i32(a,uint32(b- -64))=b+132
*_i32(a,uint32(b)+60)=b+116
*_i32(a,uint32(b)+56)=b+136
*_i32(a,uint32(b)+52)=b+120
*_i32(a,uint32(b)+48)=b+140
af=Fn11538(m,ae,9600030,b+48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af== -1{goto b
}
y= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(y-8))
ah= *_i32(a,uint32(c)+60)
if ah==0{goto j
}
al=int32(*(*uint16)(unsafe.Add(a,_consts[29])))
*_u16(a,uint32(c)+36)=uint16(al)
am= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(c)+32)=am
an= *_i32(a,uint32(c)+88)
if an!=0{goto k
}
l:j=c+32
as= *_i32(a,uint32(b)+136)
B=0
at= *(*int32)(unsafe.Add(a,_consts[25]))
f=Fn11241(m,as,9137603,B,B,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if f==0{goto m
}
D= *_i32(a,uint32(b)+112)
E= *_i32(a,uint32(b)+140)
F= *_i32(a,uint32(b)+124)
if F!=0{goto n
}
if D!=0{goto o
}
I=9
p: *_i32(a,uint32(b)+16)=E
*_i32(a,uint32(b)+20)=I
aG= *_i32(a,uint32(b)+128)
aH= *_i32(a,uint32(b)+108)
if aH!=0{goto q
}
J=9242758
r: *_i32(a,uint32(b)+24)=J
aI=Fn13850(m,b+100,0,9563071,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
s:d= *_i32(a,uint32(c)+4)
aK= *_i32(a,uint32(d))
K=Fn36648(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if K!=0{goto t
}
u:aP= *_i32(a,uint32(d))
aQ= *_i32(a,uint32(b)+100)
e=Fn36649(m,aP,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+100)
Fn11415(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if e==0{goto v
}
if e==0{goto w
}
aV= *_i32(a,uint32(e)+28)
O=aV
x:if O!=4{goto d
}
*_i32(a,uint32(b)+96)=0
Fn36628(m,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
P=0
Q=Fn11221(m,f,P,P,b+96)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if Q!=0{goto y
}
z:U=3
a8=Fn11207(m,f,U)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(d))
bb=Fn36651(m,ba,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==1{goto A
}
v=0
Fn5482(m,c,v,7,v,v,9124182,912)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ab=2
bn=Fn37990(m,j,9432357)
a=m.M
if bn==0{n=ab
goto c
}
w=ab
e:Fn5343(m,c,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
n=w
c: *_i32(a,uint32(l1)+8)=n
b:m.G0=b+144
return
a:return
j:ai= *_i32(a,uint32(y)+16)
aj= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(b))=aj+20
Fn13876(m,0,9022203,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
k:z=0
*_i32(a,uint32(c)+88)=z
i= *_i32(a,uint32(c)+92)
ao= *_i32(a,uint32(i))
A=ao-1
*_i32(a,uint32(i))=A
if A==z{goto B
}
aq= *_i32(a,uint32(i)+4)
if aq&-1008!=0{goto f
}
Fn13207(m,i)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f: *_i32(a,uint32(c)+92)=0
goto l
B:Fn13596(m,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto f
m:C=0
Fn5482(m,c,C,7,C,8946740,9124182,866)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn37990(m,j,9432357)
a=m.M
if aw!=0{goto C
}
D: *_i32(a,uint32(l1)+8)=2
goto b
C:Fn5343(m,c,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto D
n:if D!=0{goto E
}
G=9
F: *_i32(a,uint32(b)+32)=E
*_i32(a,uint32(b)+36)=F
*_i32(a,uint32(b)+40)=G
aA= *_i32(a,uint32(b)+128)
aB= *_i32(a,uint32(b)+108)
if aB!=0{goto G
}
H=9242758
H: *_i32(a,uint32(b)+44)=H
aC=Fn13850(m,b+100,0,9563125,b+32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto s
E:ay= *_i32(a,uint32(b)+132)
az=int32(*_i8(a,uint32(ay)))
G=az
goto F
G:H=aA
goto H
o:aE= *_i32(a,uint32(b)+132)
aF=int32(*_i8(a,uint32(aE)))
I=aF
goto p
q:J=aG
goto r
t:L=K
I:Fn36628(m,L)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(d))
N=Fn36648(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if N!=0{L=N
goto I
}
goto u
d:bp=Fn11207(m,f,3)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
o=0
if e==o{x=o
goto g
}
ac=e+132
J:p= *_i32(a,uint32(ac))
if p==0{x=o
goto g
}
br=int32(*_i8(a,uint32(p)+4))
if 67!=br{ac=p
goto J
}
x=p+5
g:Fn5482(m,c,o,7,x,0,9124182,929)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn36628(m,e)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn37990(m,j,9432357)
a=m.M
if bu!=0{goto K
}
h: *_i32(a,uint32(l1)+8)=2
goto b
v:aU= *_i32(a,uint32(d))
if aU!=0{}
goto d
w:O=7
goto x
y:q=Q
L:aY= *_i32(a,uint32(d))
aZ= *_i32(a,uint32(b)+96)
a0=Fn36659(m,aY,q,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn11415(m,q)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a0!=1{goto M
}
S=0
T=Fn11221(m,f,S,S,b+96)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if T!=0{q=T
goto L
}
goto z
M:r=0
Fn5482(m,c,r,7,r,r,9124182,902)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn11207(m,f,3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
R=2
a6=Fn37990(m,j,9432357)
a=m.M
if a6!=0{w=R
goto e
}
n=R
goto c
A:bd= *_i32(a,uint32(d))
V=Fn36648(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if V!=0{goto N
}
u=U
O:bl=Fn37990(m,j,9432357)
a=m.M
if bl==0{n=u
goto c
}
w=u
goto e
N:g=V
W=0
P:if g==0{goto Q
}
bf= *_i32(a,uint32(g)+28)
X=bf
R:if X!=1{goto S
}
t=W
T:Fn36628(m,g)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(d))
Z=Fn36648(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if Z!=0{g=Z
W=t
goto P
}
if t!=0{goto U
}
aa=3
V:u=aa
goto O
Q:X=7
goto R
S:k=0
if g==k{s=k
goto i
}
Y=g+132
W:l= *_i32(a,uint32(Y))
if l==0{s=k
goto i
}
bg=int32(*_i8(a,uint32(l)+4))
if 67!=bg{Y=l
goto W
}
s=l+5
i:Fn5482(m,c,k,7,s,0,9124182,919)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
t=1
goto T
U:aa=2
goto V
K:Fn5343(m,c,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto h
goto h
}
func Fn5693(m*base.Module,l0 int32,l1 int32){a:=m.M
var ak,c,G,al,k,am,l,e,an,ao,n,ap,H,aq,v,w int32
var I,J,K,o,L,p,N,ar,x,as,at,au,q,av,O,aw int32
var ax,P,r,ay,az,aA,s,t,aB,aC,y,aD,aE,aF,Q,aG int32
var aH,aI,aJ,aK,g,R,aL,aM,aN,S,aO,aP,b,aQ,aR,aS int32
var aT,aU,aV,T,aW,aX,z,aY,U,aZ,V,a0,a1,A,W,B int32
var a2,C,a3,a4,X,a5,Y,Z,aa,ab,a6,a7,a8,ac,a9,ba int32
var bb,D,bc,E,bd,F,be,bf,bg,u,ad,bh,ae,af,bi,bj int32
var bk,ag,j,d,bl,h,bm,bn,ah,bo,i,bp,ai,bq,aj int32
var br,bs,f,bt int64
_,_,_=aW,a3,be
ak=m.G0
c=ak-16
m.G0=c
*_i64(a,uint32(c)+8)=512
G= *_i32(a,uint32(l0)+28)
if uint32(G-5)<=4294967293{goto k
}
l=l0+48
e= *(*int32)(unsafe.Add(a,_consts[31]))
an=int32(*_u8(a,uint32(l0)+56))
if an==8{goto l
}
x=e
m:if x==0{goto n
}
at= *_i32(a,uint32(x)+4)
Fn11503(m,3,1,at+20,0,l)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=c+16
return
k:Fn11502(m,3,4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
am=m.ExcPending
if am==0{goto b
}
a:return
e:q=l0- -64
av=int32(*_u8(a,uint32(l0)+72))
if av!=6{goto o
}
P= *_i32(a,uint32(q))
if P!=0{r=P
goto h
}
s=0
p:t=l0+80
aB=int32(*_u8(a,uint32(l0)+88))
if aB!=7{goto q
}
if G==3{goto f
}
y=l0+96
aD=int32(*_u8(a,uint32(l0)+104))
if aD==4{goto r
}
aE=Fn11526(m,y,c+8,4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto f
}
Q=0
Fn11503(m,9,4,Q,Q,y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
l:if e==0{goto e
}
ao= *_i32(a,uint32(l))
n= *_i32(a,uint32(ao)+16)
if n==e{goto e
}
ap=int32(*_u8(a,uint32(e)+16))
if ap&1!=0{goto s
}
K=n
t:o= *_i32(a,uint32(K)+8)
L=base.B2i32(o==e)
if o==e{p=L
goto g
}
if o!=0{K=o
goto t
}
p=L
g:N=p
u:if N!=0{goto e
}
ar= *(*int32)(unsafe.Add(a,_consts[31]))
x=ar
goto m
s:H= *_i32(a,uint32(n)+312)
if H==0{goto v
}
aq= *_i32(a,uint32(n)+328)
v=aq
w=H-1
w:I= *_i32(a,uint32(v))
J=base.B2i32(I==e)
if I==e{p=J
goto g
}
if w!=0{v=v+4
w=w-1
goto w
}
p=J
goto g
v:N=0
goto u
n:Fn11503(m,9,1,0,18,l)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
h:ay= *_i32(a,uint32(r)+16)
az=Fn37997(m,r+20)
a=m.M
if ay==az{s=r
goto p
}
Fn11503(m,9,2,0,16,q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
o:O=Fn11520(m,q,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if O!=0{r=O
goto h
}
Fn11503(m,9,2,0,16,q)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
q:Fn11503(m,9,3,0,6,t)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
f:aH= *_i32(a,uint32(s)+16)
if aH==0{goto x
}
bs= *_i64(a,uint32(c)+8)
if bs&-6917!=0{goto y
}
aK= *_i32(a,uint32(l))
g= *_i32(a,uint32(aK-16))
if g==0{goto z
}
aM=Fn5686(m,g)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto A
}
B:f= *_i64(a,uint32(c)+8)
aP=m.G0
b=aP-32
m.G0=b
*_i64(a,uint32(b)+8)=0
aQ= *_i32(a,uint32(t))
aR= *_i32(a,uint32(aQ)+24)
if aR==0{goto C
}
*_i32(a,uint32(b)+24)=0
if f&4352!=0{T=t
goto i
}
aS=Fn13254(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=aS
aU=Fn5683(m,g,s,t,b+16,f&4)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!= -1{T=b+16
goto i
}
j=1
d= -1
d:Fn13803(m,b+16)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
h= *_i32(a,uint32(b)+8)
if f&2048==0{goto j
}
if j!=0{goto j
}
*_i32(a,uint32(c+4))=h
i=d
c:m.G0=b+32
if i== -1{goto D
}
bp=int32(*_u8(a,uint32(c)+9))
if bp&8!=0{goto E
}
*_i32(a,uint32(l1)+8)=3
goto b
r:br= *_i64(a,uint32(y))
*_i64(a,uint32(c)+8)=br
goto f
x:Fn11516(m,2)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
y:Fn11511(m,4,9280105,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
z:R=0
Fn13876(m,R,9048978,R)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
A:S=0
Fn10898(m,S,8,8723608,S)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto B
C:i= -1
goto c
i:aW=Fn13743(m,b+8,12,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
z= *_i32(a,uint32(b)+8)
aY= *_i32(a,uint32(z)+16)
*_i32(a,uint32(z)+16)=12
U=z+aY
bt= *(*int64)(unsafe.Add(a,_consts[32]))
*_i64(a,uint32(U)+20)=bt
aZ= *(*int32)(unsafe.Add(a,_consts[33]))
*_i32(a,uint32(U)+28)=aZ
V= -1
a0=Fn5688(m,b+8,g,s)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0== -1{goto F
}
A= *_i32(a,uint32(b)+8)
if A==0{goto G
}
W= *_i32(a,uint32(A)+16)
B=W+7
a2= *_i32(a,uint32(b)+12)
if uint32(B)<uint32(a2){Y=A
Z=W
aa=B
goto H
}
C=B
I:a3=Fn13743(m,b+8,C,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
X= *_i32(a,uint32(b)+8)
a5= *_i32(a,uint32(X)+16)
Y=X
Z=a5
aa=C
H:ab=Y+Z
a6= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(ab)+23)=a6
a7= *(*int32)(unsafe.Add(a,_consts[35]))
*_i32(a,uint32(ab)+20)=a7
a8= *_i32(a,uint32(b)+8)
*_i32(a,uint32(a8)+16)=aa
ac=1
a9= *_i32(a,uint32(T))
ba=Fn5691(m,g,b+8,a9,ac,9609263,5,f)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{j=ac
d=V
goto d
}
D= *_i32(a,uint32(b)+8)
if D==0{goto J
}
bc= *_i32(a,uint32(D)+16)
E=bc+1
bd= *_i32(a,uint32(b)+12)
if uint32(E)<uint32(bd){u=E
ad=D
goto K
}
F=E
L:be=Fn13743(m,b+8,F,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(b)+8)
u=F
ad=bg
K:bh=59
*_u8(a,uint32(u+ad+19))=uint8(bh)
ae= *_i32(a,uint32(b)+8)
*_i32(a,uint32(ae)+16)=u
af=0
*_u8(a,uint32(u+ae)+20)=uint8(af)
if f&512!=0{goto M
}
N:bk=base.B2i32(f&2048==0)
if f&2048==0{goto O
}
ag=0
P:j=bk
d=ag
goto d
F:j=1
d=V
goto d
G:C=7
goto I
J:F=1
goto L
M:bi=Fn5689(m,b+8,g,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{j=af
d=0
goto d
}
goto N
O:ag= -1
goto P
j:if h==0{i=d
goto c
}
bm=int32(*_u8(a,uint32(h)+4))
if bm&64!=0{i=d
goto c
}
bn= *_i32(a,uint32(h))
ah=bn-1
*_i32(a,uint32(h))=ah
if ah!=0{i=d
goto c
}
Fn11415(m,h)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
i=d
goto c
D: *_i32(a,uint32(l1)+8)=2
goto b
E:ai= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l1))=ai
bq= *_i32(a,uint32(ai)+4)
if bq&64!=0{goto Q
}
aj=262
R: *_i32(a,uint32(l1)+8)=aj
goto b
Q:aj=6
goto R
}
func Fn5800(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,Y,b,s,v,Z,t,aa,w,x,ab,y,l,ac,ad,e int32
var n,z,ae,A,B,af,ag,g,h,C,D,E,F,G,H,ah int32
var j,d,i,I,ai,aj,f,J,ak,al,am,an,K,L,ao,ap int32
var aq,ar,as,at,au,av,N,aw,ax,ay,az,aA,aB,O,P,aC int32
var aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,Q,aO,aP,k,R int32
var S,T,aQ,u,U,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,V,bc,W,bd,be,bf int32
var bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,X,o,p,q,r int32
var br int32
_,_,_,_,_,_,_,_,_,_,_,_=al,as,au,ax,aA,aH,aL,aS,a2,ba,bi,bp
c=0
Y=m.G0
b=Y-272
m.G0=b
*_i32(a,uint32(b)+124)=c
s= *_i32(a,uint32(l0)+28)
if uint32(s-4)<=4294967292{goto j
}
t=l0+48
aa=int32(*_u8(a,uint32(l0)+56))
if aa!=6{goto k
}
y= *_i32(a,uint32(t))
if y!=0{l=y
goto f
}
e=0
l:if s==1{goto m
}
n=l0- -64
z=int32(*_u8(a,uint32(l0)+72))
if z!=6{goto n
}
ag= *_i32(a,uint32(n))
g=c
h=ag
e:C=0
if s!=3{j=C
d=g
i=h
goto c
}
D=int32(*_u8(a,uint32(l0)+88))
if D==3{goto o
}
E=2
if D==E{j=C
d=g
i=h
goto c
}
F=3
G=l0+80
H=Fn11523(m,G,F)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if H==2{goto p
}
j=base.B2i32(H!=0)
d=g
i=h
c:I= *_i32(a,uint32(l0)+16)
ai= *_i32(a,uint32(I)+20)
aj= *_i32(a,uint32(ai))
f=I-aj
J= *_i32(a,uint32(f))
if J==0{goto q
}
an= *_i32(a,uint32(J))
K=0
L=Fn11241(m,an+20,9137603,18,K,K)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if L==0{goto r
}
au=Fn11207(m,L,3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
N= *_i32(a,uint32(e)+16)
if N==0{goto s
}
if 4096<=uint32(N){goto t
}
O=e+20
P=0
aC=Fn11238(m,O,P,b+128,P)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC<0{goto u
}
aJ=int32(*_u8(a,uint32(b)+153))
if aJ&64!=0{goto g
}
*_i32(a,uint32(b)+112)=e
aK= *(*int32)(unsafe.Add(a,_consts[36]))
aL=Fn11991(m,aK,0,8401177,b+112)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b:m.G0=b+272
return
d:Fn11503(m,o,q,0,r,p)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
j:v=1
Fn11502(m,v,3)
a=m.M
Z=m.ExcPending
if Z==0{o=v
p=c
q=c
r=c
goto d
}
a:return
h:o=9
p=t
q=X
r=16
goto d
f:ac= *_i32(a,uint32(l)+16)
ad=Fn37997(m,l+20)
a=m.M
if ac==ad{e=l
goto l
}
X=1
goto h
k:w=1
x=Fn11520(m,t,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if x!=0{l=x
goto f
}
X=w
goto h
m:j=0
d=c
i=c
goto c
n:switch z-1{case 0:g=c
h=c
goto e
default:case 6:goto v
}
A=2
B=Fn11520(m,n,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if B!=0{g=c
h=B
goto e
}
o=9
p=n
q=A
r=27
goto d
v:ae= *_i32(a,uint32(n))
g=ae
h=c
goto e
o:j=1
d=g
i=h
goto c
p:o=9
p=G
q=F
r=E
goto d
q:ak= *(*int32)(unsafe.Add(a,_consts[37]))
al=Fn11991(m,ak,0,8520894,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
r:ap= *_i32(a,uint32(f))
aq= *_i32(a,uint32(ap))
*_i32(a,uint32(b))=aq
ar= *(*int32)(unsafe.Add(a,_consts[38]))
as=Fn11991(m,ar,0,9004001,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
s:aw= *(*int32)(unsafe.Add(a,_consts[38]))
ax=Fn11991(m,aw,0,8825170,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
t: *_i32(a,uint32(b)+16)=e+20
az= *(*int32)(unsafe.Add(a,_consts[38]))
aA=Fn11991(m,az,0,8777640,b+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
g:if d!=0{goto w
}
bc= *_i32(a,uint32(f))
W=Fn5801(m,bc,i,e,j,b+124)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if W== -1{goto x
}
if W!=0{goto i
}
if i==0{goto i
}
bm= *_i32(a,uint32(f))
bn= *_i32(a,uint32(bm))
*_i32(a,uint32(b)+64)=i
*_i32(a,uint32(b)+68)=bn
bo= *(*int32)(unsafe.Add(a,_consts[39]))
bp=Fn11991(m,bo,0,9596269,b- -64)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto b
u:aE=Fn11237(m,O,511,1,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto g
}
*_i32(a,uint32(b)+32)=e
aG= *(*int32)(unsafe.Add(a,_consts[36]))
aH=Fn11991(m,aG,0,8725492,b+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
w:aN= *_i32(a,uint32(d)+24)
if aN==0{goto y
}
Q= *_i32(a,uint32(d)+20)
if Q!=0{goto z
}
A: *_i32(a,uint32(l1)+8)=3
goto b
y: *_i32(a,uint32(l1)+8)=2
goto b
z:aO= *_i32(a,uint32(d)+8)
aP= *_i32(a,uint32(d)+16)
k=aP
R=Q
B:S=int32(*_u8(a,uint32(k+8)))
switch S{case 0:goto C
default:u=k
U=S
case 10:goto D
}
E:if U&255!=6{goto F
}
aU= *_i32(a,uint32(f))
aV= *_i32(a,uint32(u))
aW=Fn5801(m,aU,aV,e,j,b+124)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
switch aW+1{case 0:goto G
case 1:goto H
default:}
C:V=R-1
if V!=0{k=k+(32-aO<<2&16)
R=V
goto B
}
goto A
D:T= *_i32(a,uint32(k))
aQ=int32(*_u8(a,uint32(T)+16))
u=T+8
U=aQ
goto E
F:aR= *(*int32)(unsafe.Add(a,_consts[38]))
aS=Fn11991(m,aR,0,8883461,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
H:a6= *_i32(a,uint32(f))
a7= *_i32(a,uint32(a6))
a8= *_i32(a,uint32(u))
*_i32(a,uint32(b)+96)=a8
*_i32(a,uint32(b)+100)=a7
a9= *(*int32)(unsafe.Add(a,_consts[39]))
ba=Fn11991(m,a9,0,9596269,b+96)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
G:aY= *_i32(a,uint32(f))
aZ= *_i32(a,uint32(aY))
*_i32(a,uint32(b)+80)=aZ
a0= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+84)=a0
a1= *(*int32)(unsafe.Add(a,_consts[39]))
a2=Fn11991(m,a1,0,8630217,b+80)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+124)
Fn11415(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
x:be= *_i32(a,uint32(f))
bf= *_i32(a,uint32(be))
*_i32(a,uint32(b)+48)=bf
bg= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+52)=bg
bh= *(*int32)(unsafe.Add(a,_consts[39]))
bi=Fn11991(m,bh,0,8630217,b+48)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(b)+124)
Fn11415(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
i: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn7386(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,av,f,b,aw,ax,ay,az,aA,aB,aC,aD,D,p,E,aE int32
var F,h,G,c,aF,aG,e,H,k,aH,aI,aJ,aK,aL,aM,q int32
var r,s,I,J,aN,aO,aP,K,aQ,t,L,N,O,P,aR,u int32
var Q,aS,aT,aU,R,aV,i,S,aW,aX,T,aY,U,aZ,a0,V int32
var a1,a2,a3,a4,W,a5,v,X,w,o,a6,a7,a8,Y,a9,Z int32
var aa,ab,ac,ba,bb,bc,bd,l,be,bf,ad,bg,bh,bi,bj,ae int32
var bk,g,af,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv,bw,bx int32
var n,by,j,bz,ag,bA,bB,bC,bD,x,bE,y,z,A,ah,ai int32
var bF,bG,bH,aj,bI,B,ak,al,am,an,bJ,C,ao,ap,aq,bK int32
var ar,as,bL,bM,bN,at,d,bO int32
var bP,bQ,bR,bS,bT int64
_,_,_,_=aW,a2,a7,br
au=m.G0
av=m.G4
if au-av<65536{goto p
}
f=m.G0
b=f+ -64
m.G0=b
*_i32(a,uint32(b)+52)=0
aw= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=f+ -12
ax=Fn11538(m,aw,9140610,f+-16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax== -1{goto c
}
az= *(*int32)(unsafe.Add(a,_consts[40]))
if az==2{goto q
}
aB=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if aB!=1{goto g
}
aC=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if aC&1==0{goto g
}
Fn7365(m,8484977)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b- -64
return
p:base.Wasm_trap_unreachable()
for{}
a:return
q:Fn7367(m,8,8875275)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto c
g:D= *_i32(a,uint32(b)+52)
if D!=0{goto r
}
Fn7366(m)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *(*int32)(unsafe.Add(a,_consts[40]))
if bw==2{goto e
}
h:bx=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if bx!=10{goto i
}
n= *(*int32)(unsafe.Add(a,_consts[44]))
by=int32(*_u8(a,uint32(n)+16))
if by!=7{goto i
}
j= *_i32(a,uint32(n)+8)
bz= *_i32(a,uint32(j))
if uint32(bz)<2{goto s
}
ag=Fn13279(m,j)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
*_i32(a,uint32(n)+16)=775
*_i32(a,uint32(n)+8)=ag
bB=int32(*_u8(a,uint32(j)+4))
if bB&64!=0{x=ag
goto j
}
bC= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bC-1
bD= *_i32(a,uint32(n)+8)
x=bD
j:Fn13316(m,x)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
goto c
e: *_i32(a,uint32(l1)+8)=3
goto c
t:y=0
z= *(*int32)(unsafe.Add(a,_consts[45]))
if z==y{C=y
goto k
}
A= *_i32(a,uint32(z)+12)
ah=int32(*_u8(a,uint32(A)))
if ah==1{an=A
goto l
}
ai= *_i32(a,uint32(z))
bF=int32(*_u8(a,uint32(ai)+24))
if bF&252==204{goto u
}
B=A
ak=ah
v:switch ak-1{case 0:an=B
goto l
case 1:goto w
default:C=y
}
k:ao=C
x:ap=int32(*_u8(a,uint32(c)+8))
if ap==10{goto y
}
ar=c
as=ap
z:switch as&255-2{case 0:goto A
case 1:goto B
case 2:goto C
case 3:goto D
case 4:goto E
case 5:goto F
case 6:goto G
case 7:goto H
case 8,9,13,15:goto I
case 10:goto J
case 11:goto K
case 12:goto L
case 14:goto M
case 16:goto N
case 17:goto O
default:at=8793884
}
P:d=at
b: *_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=ao
Fn13878(m,8755335,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
goto c
r:p= *_i32(a,uint32(D))
E= *_i32(a,uint32(p)+20)
if E!=0{goto Q
}
Fn7366(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *(*int32)(unsafe.Add(a,_consts[40]))
if bu==2{goto e
}
goto h
Q:aE= *_i32(a,uint32(p)+16)
F=0
h=0
G=E
c=aE
R:aF=int32(*_u8(a,uint32(p)+8))
if aF&4!=0{goto S
}
aG= *_i32(a,uint32(c)+24)
e=aG
H=c+32
T:k=int32(*_u8(a,uint32(c)+8))
if k==0{g=h
goto d
}
if e==0{goto U
}
if base.B2i32(k!=6)&base.B2i32(3<=uint32(k-2))!=0{goto t
}
aI= *_i32(a,uint32(e)+16)
if aI!=14{goto m
}
bP= *_i64(a,uint32(e)+20)
bQ= *_i64(a,uint32(e+26))
if bP^7236828713564857714|(bQ^7310309131466794094)!=0{goto m
}
switch k-4{case 0:goto V
default:case 2:goto W
}
bR=Fn13641(m,c,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=base.B2i32(0<bR)
d:af=G-1
if af!=0{F=e
h=g
G=af
c=H
goto R
}
Fn7366(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *(*int32)(unsafe.Add(a,_consts[40]))
if bm!=2{goto h
}
if g==0{goto e
}
bn= *(*int32)(unsafe.Add(a,_consts[46]))
if bn==0{goto X
}
Y:bp= *(*int32)(unsafe.Add(a,_consts[47]))
bq= *_i32(a,uint32(bp)+8)
br=m.T0[bq].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Z: *(*int32)(unsafe.Add(a,_consts[40]))=1
goto e
S:e=F
H=c+16
goto T
U:Fn11511(m,1,8848175,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto c
m:if k==6{goto aa
}
R=Fn13655(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
i=R
S=R
ab: *_i64(a,uint32(b)+56)=0
aW=Fn13743(m,f+-8,7,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
T= *_i32(a,uint32(b)+56)
aY= *_i32(a,uint32(T)+16)
U=T+aY
aZ= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(U)+20)=aZ
a0= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(U)+23)=a0
V= *_i32(a,uint32(b)+56)
*_i32(a,uint32(V)+16)=7
a1= *_i32(a,uint32(b)+60)
if uint32(a1)<=8{goto ac
}
W=V
ad:a5=46
*_u8(a,uint32(W+27))=uint8(a5)
v=8
X= *_i32(a,uint32(b)+56)
*_i32(a,uint32(X)+16)=v
w= *_i32(a,uint32(e)+16)
o=w+v
a6= *_i32(a,uint32(b)+60)
if uint32(a6)<=uint32(o){goto ae
}
Z=v
aa=X
af:if w!=0{goto ag
}
ah:ac= *_i32(a,uint32(b)+56)
*_i32(a,uint32(ac)+16)=o
ba=0
*_u8(a,uint32(o+ac)+20)=uint8(ba)
bb= *_i32(a,uint32(b)+56)
bc=Fn13409(m,bb,S,1,16)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
l= *_i32(a,uint32(b)+56)
if l==0{goto f
}
be=int32(*_u8(a,uint32(l)+4))
if be&64!=0{goto f
}
bf= *_i32(a,uint32(l))
ad=bf-1
*_i32(a,uint32(l))=ad
if ad!=0{goto f
}
Fn11415(m,l)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
f:if bc== -1{goto ai
}
aj:if i==0{g=h
goto d
}
bi=int32(*_u8(a,uint32(i)+4))
if bi&64!=0{g=h
goto d
}
bj= *_i32(a,uint32(i))
ae=bj-1
*_i32(a,uint32(i))=ae
if ae!=0{g=h
goto d
}
Fn11415(m,i)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
g=h
goto d
V:bT= *_i64(a,uint32(c))
g=base.B2i32(0<bT)
goto d
W:aK= *_i32(a,uint32(c))
aL=Fn13703(m,aK,f+-8,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==4{goto ak
}
q=0
r= *(*int32)(unsafe.Add(a,_consts[45]))
if r==q{u=q
goto n
}
s= *_i32(a,uint32(r)+12)
I=int32(*_u8(a,uint32(s)))
if I==1{P=s
goto o
}
J= *_i32(a,uint32(r))
aN=int32(*_u8(a,uint32(J)+24))
if aN&252==204{goto al
}
t=s
L=I
am:switch L-1{case 0:P=t
goto o
case 1:goto an
default:u=q
}
n:Q=u
ao:aS= *_i32(a,uint32(c))
*_i32(a,uint32(b)+24)=aS
*_i32(a,uint32(b)+20)=e
*_i32(a,uint32(b)+16)=Q
Fn13878(m,8760282,f+-48)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
ak:bS= *_i64(a,uint32(b)+56)
g=base.B2i32(0<bS)
goto d
o:aR= *_i32(a,uint32(P)+8)
u=aR+20
goto n
an:N= *_i32(a,uint32(t)+8)
if N!=0{goto ap
}
O=8749315
aq:Q=O
goto ao
al:aO= *(*int32)(unsafe.Add(a,_consts[50]))
aP= *_i32(a,uint32(J)+16)
K= *_i32(a,uint32(aO+aP<<2))
aQ=int32(*_u8(a,uint32(K)))
t=K
L=aQ
goto am
ap:O=N+20
goto aq
aa:aU= *_i32(a,uint32(c))
i=0
S=aU
goto ab
ac:a2=Fn13743(m,f+-8,8,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+56)
W=a4
goto ad
ae:a7=Fn13743(m,f+-8,o,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Y= *_i32(a,uint32(b)+56)
a9= *_i32(a,uint32(Y)+16)
Z=a9
aa=Y
goto af
ag:ab=20
base.MemoryCopy(m,Z+aa+ab,e+ab,w)
goto ah
ai: *_i32(a,uint32(b)+32)=e
Fn10898(m,0,2,9064659,f+-32)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto aj
X:bo=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if bo&1==0{goto Z
}
goto Y
s:x=j
goto j
l:bJ= *_i32(a,uint32(an)+8)
C=bJ+20
goto k
w:al= *_i32(a,uint32(B)+8)
if al!=0{goto ar
}
am=8749315
as:ao=am
goto x
u:bG= *(*int32)(unsafe.Add(a,_consts[50]))
bH= *_i32(a,uint32(ai)+16)
aj= *_i32(a,uint32(bG+bH<<2))
bI=int32(*_u8(a,uint32(aj)))
B=aj
ak=bI
goto v
ar:am=al+20
goto as
N:at=8787396
goto P
B:d=8879606
goto b
A:d=8905609
goto b
I:base.Wasm_trap_unreachable()
for{}
O:d=8524527
goto b
M:d=9023364
goto b
L:d=9017202
goto b
F:d=8423666
goto b
K:d=8952703
goto b
J:d=8952984
goto b
H:d=8987399
goto b
E:d=8850815
goto b
D:d=8524692
goto b
C:d=8482294
goto b
G:bL= *_i32(a,uint32(ar))
bM= *_i32(a,uint32(bL)+16)
bN= *_i32(a,uint32(bM)+4)
d=bN+20
goto b
y:aq= *_i32(a,uint32(c))
bK=int32(*_u8(a,uint32(aq)+16))
ar=aq+8
as=bK
goto z
}
func Fn8128(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var bj,d,b,bk,bl,bm,bn,bo,bp,e,bq,br,g,bs,bt,bu int32
var ab,bv,ac,y,J,bw,ad,bx,by,ae,z,af,bz,l,n,ag int32
var bA,K,ah,ai,bB,aj,bC,ak,al,am,A,an,B,ao,ap,aq int32
var ar,as,at,h,i,au,av,aw,ax,ay,az,aA,aB,bD,bE,o int32
var aC,bF,bG,bH,aD,bI,L,bJ,bK,bL,bM,N,bN,O,P,Q int32
var R,bO,C,aE,aF,aG,aH,p,v,bP,aI,bQ,q,bR,bS,S int32
var bT,c,bU,bV,bW,bX,bY,f,bZ,b0,b1,aJ,b2,aK,D,T int32
var b3,aL,b4,b5,aM,E,aN,b6,r,s,aO,b7,U,aP,aQ,b8 int32
var aR,b9,aS,aT,aU,F,aV,G,aW,aX,aY,aZ,a0,a1,j,k int32
var a2,a3,a4,a5,a6,a7,a8,a9,ca,cb,V,cc,cd,ce,cf,ba int32
var bb,cg,bc,ch,ci,cj,ck,W,cl,X,Y,Z,aa,cm,H,bd int32
var be,bf,bg,t,w,cn,bh,co,u,cp,cq,x,I,cr,cs,ct int32
var cu,bi,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP,cQ,cR int64
var cS,cT,cU,cV,cW,cX int64
_,_,_=bn,ci,cA
bj=0
d=m.G0
b=d+ -64
m.G0=b
*_u8(a,uint32(b)+63)=uint8(bj)
bk= *_i32(a,uint32(l1)+20)
if bk!=1{goto i
}
bl=int32(*_u8(a,uint32(l1)+68))
if bl!=0{goto i
}
bm= *(*int32)(unsafe.Add(a,_consts[36]))
bn=Fn11991(m,bm,0,8945368,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b:m.G0=b- -64
return
i:switch l2-1{case 0:goto n
case 1:goto o
default:}
if l3==0{goto p
}
e=l3
q:bq= *_i32(a,uint32(e)+24)
br= *_i32(a,uint32(e)+16)
g=Fn11462(m,(bq-int32(uint32(br^-1)>>30)&1)<<4+4216)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
base.MemoryFill(m,g,int32(0),int32(116))
bt= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(g)+32)=bt
bu= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(g)+36)=bu
ab=g+4168
Fn13598(m,ab,e)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ac=0
*_i32(a,uint32(g)+uint32(_consts[55]))=ac
y= *_i32(a,uint32(e)+24)
if y==ac{goto d
}
J=g+4200
bw=int32(*_u8(a,uint32(e)+19))
if bw&2==0{goto j
}
ad= *_i32(a,uint32(e)+216)
if ad==0{goto j
}
bx= *(*int32)(unsafe.Add(a,_consts[56]))
by= *_i32(a,uint32(bx+ad))
ae=by
r:z= *_i32(a,uint32(ae))
af=z+y<<4
bz=int32(*_u8(a,uint32(e)))
if bz!=1{goto s
}
am=y&3
if am!=0{goto t
}
as=J
at=z
u:if uint32((y-1)&268435455)<3{goto d
}
h=as
i=at
v:cE= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=cE
cF= *_i64(a,uint32(i))
*_i64(a,uint32(h))=cF
au=24
cG= *_i64(a,uint32(i+au))
*_i64(a,uint32(h+au))=cG
av=16
cH= *_i64(a,uint32(i+av))
*_i64(a,uint32(h+av))=cH
aw=40
cI= *_i64(a,uint32(i+aw))
*_i64(a,uint32(h+aw))=cI
ax=32
cJ= *_i64(a,uint32(i+ax))
*_i64(a,uint32(h+ax))=cJ
ay=48
cK= *_i64(a,uint32(i+ay))
*_i64(a,uint32(h+ay))=cK
az=56
cL= *_i64(a,uint32(i+az))
*_i64(a,uint32(h+az))=cL
aA= -64
aB=i-aA
if aB!=af{h=h-aA
i=aB
goto v
}
d: *_i32(a,uint32(l4)+8)=776
*_i32(a,uint32(l4))=ab
bD=Fn8125(m,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD== -1{goto b
}
o= *_i32(a,uint32(l1)+16)
aC= *_i32(a,uint32(e)+228)
bF= *_i32(a,uint32(aC)+12)
bG= *(*int32)(unsafe.Add(a,_consts[54]))
if bF!=bG{goto w
}
bK=int32(*_u8(a,uint32(o)+4))
if bK&64==0{goto x
}
y: *_i32(a,uint32(g)+16)=o
bM= *_i32(a,uint32(l1)+20)
if bM!=1{goto e
}
N= *_i32(a,uint32(l1)+40)
if N==0{goto e
}
bN= *_i32(a,uint32(N))
if bN!=23672768{goto e
}
O=0
*_i32(a,uint32(b)+40)=O
P=d+ -24
Q= *_i32(a,uint32(N)+4)
if Q==O{goto k
}
R= *_i32(a,uint32(Q)+56)
if R==0{goto k
}
if P==0{aG=R
goto z
}
bO= *_i32(a,uint32(Q)+60)
aE=bO
aF=R
A: *_i32(a,uint32(P))=aE
aG=aF
z:aH=aG
B:p= *_i32(a,uint32(b)+40)
if p==0{S=O
goto f
}
v=Fn11462(m,(p+28)&-8)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(v)+16)=p
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
aI=v+20
if p!=0{goto C
}
D:bQ=0
*_u8(a,uint32(p+aI))=uint8(bQ)
*_i32(a,uint32(g)+8)=v
goto b
a:return
n:cz= *(*int32)(unsafe.Add(a,_consts[36]))
cA=Fn11991(m,cz,0,9030858,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto b
o:if l3==0{goto E
}
c=l3
F:bU= *(*int32)(unsafe.Add(a,_consts[52]))
*_i32(a,uint32(b)+20)=bU
*_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b))=d+ -44
*_i32(a,uint32(b)+4)=d+ -1
*_i32(a,uint32(b)+8)=d+ -48
bV=Fn11538(m,l0,9600463,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV== -1{goto b
}
bX= *_i32(a,uint32(c)+24)
bY= *_i32(a,uint32(c)+16)
f=Fn11462(m,(bX-int32(uint32(bY^-1)>>30)&1)<<4+4216)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
base.MemoryFill(m,f,int32(0),int32(116))
b0= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(f)+32)=b0
b1= *(*int32)(unsafe.Add(a,_consts[54]))
*_i32(a,uint32(f)+36)=b1
aJ=f+4168
Fn13598(m,aJ,c)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
aK=0
*_i32(a,uint32(f)+uint32(_consts[55]))=aK
D= *_i32(a,uint32(c)+24)
if D==aK{goto g
}
T=f+4200
b3=int32(*_u8(a,uint32(c)+19))
if b3&2==0{goto l
}
aL= *_i32(a,uint32(c)+216)
if aL==0{goto l
}
b4= *(*int32)(unsafe.Add(a,_consts[56]))
b5= *_i32(a,uint32(b4+aL))
aM=b5
G:E= *_i32(a,uint32(aM))
aN=E+D<<4
b6=int32(*_u8(a,uint32(c)))
if b6!=1{goto H
}
aU=D&3
if aU!=0{goto I
}
a0=T
a1=E
J:if uint32((D-1)&268435455)<3{goto g
}
j=a0
k=a1
K:cO= *_i64(a,uint32(k)+8)
*_i64(a,uint32(j)+8)=cO
cP= *_i64(a,uint32(k))
*_i64(a,uint32(j))=cP
a2=24
cQ= *_i64(a,uint32(k+a2))
*_i64(a,uint32(j+a2))=cQ
a3=16
cR= *_i64(a,uint32(k+a3))
*_i64(a,uint32(j+a3))=cR
a4=40
cS= *_i64(a,uint32(k+a4))
*_i64(a,uint32(j+a4))=cS
a5=32
cT= *_i64(a,uint32(k+a5))
*_i64(a,uint32(j+a5))=cT
a6=48
cU= *_i64(a,uint32(k+a6))
*_i64(a,uint32(j+a6))=cU
a7=56
cV= *_i64(a,uint32(k+a7))
*_i64(a,uint32(j+a7))=cV
a8= -64
a9=k-a8
if a9!=aN{j=j-a8
k=a9
goto K
}
g: *_i32(a,uint32(l4)+8)=776
*_i32(a,uint32(l4))=aJ
ca=Fn8125(m,l1)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca== -1{goto b
}
V= *_i32(a,uint32(l1)+16)
cc= *_i32(a,uint32(c)+228)
cd= *_i32(a,uint32(cc)+12)
ce= *(*int32)(unsafe.Add(a,_consts[53]))
if cd!=ce{goto L
}
*_i32(a,uint32(f)+16)=V
ck= *_i32(a,uint32(l1)+20)
if ck!=1{goto h
}
W= *_i32(a,uint32(l1)+40)
if W==0{goto h
}
cl= *_i32(a,uint32(W))
if cl!=23672768{goto h
}
X=0
*_i32(a,uint32(b)+40)=X
Y=d+ -24
Z= *_i32(a,uint32(W)+4)
if Z==X{goto m
}
aa= *_i32(a,uint32(Z)+56)
if aa==0{goto m
}
if Y==0{bf=aa
goto M
}
cm= *_i32(a,uint32(Z)+60)
bd=cm
be=aa
N: *_i32(a,uint32(Y))=bd
bf=be
M:bg=bf
O:t= *_i32(a,uint32(b)+40)
if t==0{x=X
goto c
}
w=Fn11462(m,(t+28)&-8)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
*_i32(a,uint32(w)+16)=t
*_i64(a,uint32(w)+8)=0
*_i64(a,uint32(w))=94489280513
bh=w+20
if t!=0{goto P
}
Q:co=0
*_u8(a,uint32(bh+t))=uint8(co)
x=w
c: *_i32(a,uint32(f)+8)=x
I= *_i32(a,uint32(b)+20)
cr=int32(*_u8(a,uint32(I)+4))
if cr&64==0{goto R
}
S: *_i32(a,uint32(f)+52)=I
ct= *_i32(a,uint32(b)+16)
*_i32(a,uint32(f)+48)=ct
cu= *(*int32)(unsafe.Add(a,_consts[36]))
bi=d+ -24
if bi!=0{goto T
}
U: *(*int32)(unsafe.Add(a,_consts[57]))=cu
*(*int32)(unsafe.Add(a,_consts[58]))=1
cv=int32(*_u8(a,uint32(b)+63))
cw=Fn8129(m,f,cv)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cX= *_i64(a,uint32(d+-24))
*(*int64)(unsafe.Add(a,_consts[57]))=base.I64_rotl(cX,int64(32))
if cw!= -1{goto b
}
Fn13803(m,l4)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
*_i32(a,uint32(l4)+8)=1
goto b
p:bp= *_i32(a,uint32(l1)+36)
e=bp
goto q
j:ae=e+32
goto r
s:l=J
n=z
V:ag=4
bA= *_i32(a,uint32(n+ag))
K= *_i32(a,uint32(n))
ah=8
ai= *_i32(a,uint32(n+ah))
*_i32(a,uint32(l+ah))=ai
*_i32(a,uint32(l+ag))=bA
*_i32(a,uint32(l))=K
if ai&65280!=0{goto W
}
X:aj=12
bC= *_i32(a,uint32(n+aj))
*_i32(a,uint32(l+aj))=bC
ak=16
al=n+ak
if al!=af{l=l+ak
n=al
goto V
}
goto d
W:bB= *_i32(a,uint32(K))
*_i32(a,uint32(K))=bB+1
goto X
t:A=J
an=am
B=z
Y:cC= *_i64(a,uint32(B)+8)
*_i64(a,uint32(A)+8)=cC
cD= *_i64(a,uint32(B))
*_i64(a,uint32(A))=cD
ao=16
ap=A+ao
aq=B+ao
ar=an-1
if ar!=0{A=ap
an=ar
B=aq
goto Y
}
as=ap
at=aq
goto u
w: *_i32(a,uint32(b)+40)=o
bH= *_i32(a,uint32(o)+4)
if bH&64!=0{goto Z
}
aD=262
aa: *_i32(a,uint32(b)+48)=aD
bI= *_i32(a,uint32(l4))
L=0
Fn12023(m,aC,bI,e,L,1,d+-24,L,L)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto b
Z:aD=6
goto aa
x:bL= *_i32(a,uint32(o))
*_i32(a,uint32(o))=bL+1
goto y
f: *_i32(a,uint32(g)+8)=S
goto b
e:q= *_i32(a,uint32(l1)+8)
if q==0{goto ab
}
bR=int32(*_u8(a,uint32(q)+4))
if bR&64!=0{S=q
goto f
}
bS= *_i32(a,uint32(q))
*_i32(a,uint32(q))=bS+1
S=q
goto f
k:C=0
if P==C{aH=C
goto B
}
aE=C
aF=C
goto A
C:base.MemoryCopy(m,aI,aH,p)
goto D
ab: *_i32(a,uint32(g)+8)=0
goto b
E:bT= *_i32(a,uint32(l1)+32)
c=bT
goto F
l:aM=c+32
goto G
H:r=T
s=E
ac:aO=4
b7= *_i32(a,uint32(s+aO))
U= *_i32(a,uint32(s))
aP=8
aQ= *_i32(a,uint32(s+aP))
*_i32(a,uint32(r+aP))=aQ
*_i32(a,uint32(r+aO))=b7
*_i32(a,uint32(r))=U
if aQ&65280!=0{goto ad
}
ae:aR=12
b9= *_i32(a,uint32(s+aR))
*_i32(a,uint32(r+aR))=b9
aS=16
aT=s+aS
if aT!=aN{r=r+aS
s=aT
goto ac
}
goto g
ad:b8= *_i32(a,uint32(U))
*_i32(a,uint32(U))=b8+1
goto ae
I:F=T
aV=aU
G=E
af:cM= *_i64(a,uint32(G)+8)
*_i64(a,uint32(F)+8)=cM
cN= *_i64(a,uint32(G))
*_i64(a,uint32(F))=cN
aW=16
aX=F+aW
aY=G+aW
aZ=aV-1
if aZ!=0{F=aX
aV=aZ
G=aY
goto af
}
a0=aX
a1=aY
goto J
L: *_i32(a,uint32(b)+40)=V
cf= *_i32(a,uint32(V)+4)
if cf&64!=0{goto ag
}
ba=262
ah: *_i32(a,uint32(b)+48)=ba
bb= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+24)=bb
cg= *_i32(a,uint32(bb)+4)
if cg&64!=0{goto ai
}
bc=262
aj: *_i32(a,uint32(b)+32)=bc
ch= *_i32(a,uint32(l4))
ci=Fn13433(m,ch,c,c+228,8517445,11,0,2,d+-24,d+-40)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
goto b
ag:ba=6
goto ah
ai:bc=6
goto aj
h:u= *_i32(a,uint32(l1)+8)
if u==0{goto ak
}
cp=int32(*_u8(a,uint32(u)+4))
if cp&64!=0{x=u
goto c
}
cq= *_i32(a,uint32(u))
*_i32(a,uint32(u))=cq+1
x=u
goto c
m:H=0
if Y==H{bg=H
goto O
}
bd=H
be=H
goto N
P:base.MemoryCopy(m,bh,bg,t)
goto Q
ak:x=0
goto c
R:cs= *_i32(a,uint32(I))
*_i32(a,uint32(I))=cs+1
goto S
T:cW= *(*int64)(unsafe.Add(a,_consts[57]))
*_i64(a,uint32(bi))=base.I64_rotl(cW,int64(32))
goto U
}
func Fn8599(m*base.Module,l0 int32,l1 int32){a:=m.M
var bN,bO,d3,bP,d4,bQ,d5,d6,c,bR,bS,bT,d7,K,d8,bU int32
var d9,ea,eb,ec,ed,p,ee,aq,ef,eg,eh,bV,q,ei,bW,bX int32
var ej,L,ek,el,j,em,en,aH,aI,ar,N,bY,O,eo,ep,bZ int32
var aJ,eq,er,es,b0,as,aK,b1,et,at,r,b2,P,aL,b3,b4 int32
var eu,ev,aM,b5,b6,b7,aN,b8,Q,s,ew,aO,b9,ca,R,ex int32
var aP,cb,cc,aQ,cd,aR,aS,ey,o,aT,au,k,S,ce,T,ez int32
var U,eA,cf,aU,eB,eC,t,eD,cg,u,aV,ch,ci,eE,eF,eG int32
var cj,v,eH,ck,eI,eJ,cl,eK,cm,eL,V,w,cn,W,aW,co int32
var cp,eM,eN,aX,cq,cr,cs,aY,ct,X,x,eO,aZ,cu,cv,Y int32
var eP,a0,cw,cx,a1,cy,a2,eQ,a3,a4,av,a5,cz,eR,aw,Z int32
var eS,cA,y,eT,cB,cC,eU,cD,eV,eW,a6,eX,ax,a7,cE,cF int32
var eY,z,a8,A,eZ,e0,ay,cG,e1,cH,cI,cJ,a9,e2,b,ba int32
var e3,e4,cK,e5,cL,cM,e6,cN,e7,cO,bb,bc,cP,cQ,e8,cR int32
var az,cS,e9,cT,cU,cV,cW,e,fa,fb,fc,fd,cX,fe,cY,cZ int32
var ff,aa,ab,fg,c0,aA,c1,c2,fh,fi,c3,fj,fk,fl,c4,fm int32
var fn,aB,c5,bd,fo,fp,c6,fq,fr,fs,be,bf,c7,ft,d,f int32
var ac,fu,c8,B,bg,c9,C,l,da,fv,fw,db,fx,fy,fz,dc int32
var fA,bh,bi,dd,de,df,ad,bj,dg,dh,fB,fC,bk,di,dj,dk int32
var dl,bl,D,ae,fD,bm,dm,dn,af,fE,bn,do,dp,bo,dq,bp int32
var dr,n,ag,ds,ah,g,E,dt,fF,fG,du,fH,fI,fJ,dv,fK int32
var h,aC,ai,bq,dw,dx,br,fL,dy,aj,fM,fN,fO,aD,F,fP int32
var dz,fQ,fR,dA,fS,dB,i,bs,fT,bt,dC,dD,bu,aE,ak,G int32
var fU,bv,dE,dF,al,fV,bw,dG,dH,bx,dI,dJ,aF,H,dK,dL int32
var dM,by,dN,bz,dO,am,aG,fW,dP,I,bA,dQ,dR,fX,fY,fZ int32
var dS,J,f0,dT,f1,f2,dU,f3,dV,an,bB,ao,f4,f5,bC,bD int32
var f6,dW,f7,bE,bF,f8,dX,bG,f9,ap,dY,ga,gb,bH,bI,gc int32
var dZ,gd,bJ,bK,bL,bM,ge int32
var gf,gg,d0,gh,gi,d1,gj,d2,gk int64
bN=0
bO=1
d3= *_i32(a,uint32(l0)+28)
if d3!=bO{goto E
}
bQ=l0+48
d5=int32(*_u8(a,uint32(l0)+56))
if d5==10{goto F
}
c=bQ
G:bR=1
bS=6
bT=9
d7=int32(*_u8(a,uint32(c)+8))
if d7!=7{bJ=bS
bK=bT
bL=c
bM=bR
goto d
}
K= *_i32(a,uint32(c))
d8= *_i32(a,uint32(K))
if 2<=uint32(d8){goto H
}
I:ed= *_i32(a,uint32(c))
p=ed
J:ee= *_i32(a,uint32(p)+24)
if ee==0{goto b
}
aq= *_i32(a,uint32(p)+20)
ef=int32(*_u8(a,uint32(p)+8))
if ef&4!=0{goto K
}
if aq==0{goto b
}
eh= *_i32(a,uint32(p)+16)
cA=aq
y=eh
L:eT=int32(*_u8(a,uint32(y+8)))
if eT==0{goto M
}
gg= *_i64(a,uint32(y))
cC=y+8
eU= *_i32(a,uint32(cC))
*_i32(a,uint32(l1)+8)=eU
*_i64(a,uint32(l1))=gg
cD=0
*_i32(a,uint32(cC))=cD
eV= *_i32(a,uint32(c))
Fn13308(m,eV,y)
a=m.M
eW=m.ExcPending
if eW!=0{goto c
}
a6= *_i32(a,uint32(c))
eX= *_i32(a,uint32(a6)+20)
if eX!=0{goto N
}
*_i64(a,uint32(a6)+40)=0
e:an= *_i32(a,uint32(c))
bB=an+32
ao= *_i32(a,uint32(an)+20)
f4=int32(*_u8(a,uint32(an)+8))
if f4&4!=0{goto O
}
if ao!=0{goto P
}
*_i32(a,uint32(bB))=0
k:f9=int32(*_u8(a,uint32(l1)+8))
if f9!=10{goto b
}
ap= *_i32(a,uint32(l1))
dY= *_i32(a,uint32(ap))
if dY==1{goto Q
}
*_i32(a,uint32(ap))=dY-1
bH= *_i32(a,uint32(l1))
bI= *_i32(a,uint32(bH)+8)
gc= *_i32(a,uint32(bH)+12)
dZ= *_i32(a,uint32(bH)+16)
*_i32(a,uint32(l1)+8)=dZ
*_i32(a,uint32(l1)+4)=gc
*_i32(a,uint32(l1))=bI
if dZ&65280==0{goto b
}
gd= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=gd+1
b:return
d:Fn11503(m,bK,bM,0,bJ,bL)
a=m.M
ge=m.ExcPending
if ge!=0{goto c
}
return
E:bP=1
Fn11502(m,bP,bP)
a=m.M
d4=m.ExcPending
if d4==0{bJ=0
bK=bO
bL=bN
bM=bN
goto d
}
c:return
F:d6= *_i32(a,uint32(bQ))
c=d6+8
goto G
H:bU=Fn13279(m,K)
a=m.M
d9=m.ExcPending
if d9!=0{goto c
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=bU
ea=int32(*_u8(a,uint32(K)+4))
if ea&64!=0{p=bU
goto J
}
eb= *_i32(a,uint32(K))
*_i32(a,uint32(K))=eb-1
ec=int32(*_u8(a,uint32(c)+8))
if ec!=7{bJ=bS
bK=bT
bL=c
bM=bR
goto d
}
goto I
R:bV=aq
q=eg
S:ei=int32(*_u8(a,uint32(q+8)))
if ei==0{goto T
}
gf= *_i64(a,uint32(q))
bX=q+8
ej= *_i32(a,uint32(bX))
*_i32(a,uint32(l1)+8)=ej
*_i64(a,uint32(l1))=gf
L=0
*_i32(a,uint32(bX))=L
ek= *_i32(a,uint32(c))
Fn13307(m,ek,q)
a=m.M
el=m.ExcPending
if el!=0{goto c
}
j= *_i32(a,uint32(c))
em=int32(*_u8(a,uint32(j)+10))
if em==0{goto U
}
at=0
r= *_i32(a,uint32(j)+20)
b2= *(*int32)(unsafe.Add(a,_consts[59]))
if b2==at{aR=r
goto l
}
P= *(*int32)(unsafe.Add(a,_consts[60]))
aL=12
b3=b2*aL
b4=b3-aL
eu=base.I32_div_u_s(b4,aL)
if eu&1!=0{goto V
}
ev= *_i32(a,uint32(P))
if j==ev{goto W
}
b7=r
X:aN=b7
b8=P+12
Y:if uint32(b4)<12{aR=aN
goto l
}
Q=aN
s=b8
Z:ew= *_i32(a,uint32(s))
if j==ew{goto aa
}
R=Q
ab:ex= *_i32(a,uint32(s+12))
if j==ex{goto ac
}
aQ=R
ad:cd=s+24
if cd!=P+b3{Q=aQ
s=cd
goto Z
}
aR=aQ
l:aS= *_i32(a,uint32(c))
ey= *_i32(a,uint32(aS)+20)
if ey==0{aw=aS
Z=L
goto f
}
o=1
aT=8
au=aS
k=L
S=aR
ae:ce= *_i32(a,uint32(au)+16)
T=ce+aT
ez=int32(*_u8(a,uint32(T)))
if ez!=0{goto af
}
av=au
a5=k
cz=S
ag:eR= *_i32(a,uint32(av)+20)
if uint32(o)<uint32(eR){o=o+1
aT=aT+16
au=av
k=a5
S=cz
goto ae
}
aw=av
Z=a5
f: *_i32(a,uint32(aw)+20)=Z
eS= *_i32(a,uint32(c))
*_i64(a,uint32(eS)+40)=base.I64_extend_i32_u(Z)
goto e
K:if aq==0{goto b
}
eg= *_i32(a,uint32(p)+16)
goto R
T:bW=bV-1
if bW!=0{bV=bW
q=q+16
goto S
}
goto b
U:en= *_i32(a,uint32(j)+20)
if en==0{aw=j
Z=L
goto f
}
aH=8
aI=0
ar=j
N=L
ah:bY= *_i32(a,uint32(ar)+16)
O=bY+aH
eo=int32(*_u8(a,uint32(O)))
if eo!=0{goto ai
}
as=ar
aK=N
aj:b1=aI+1
et= *_i32(a,uint32(as)+20)
if uint32(b1)<uint32(et){aH=aH+16
aI=b1
ar=as
N=aK
goto ah
}
aw=as
Z=aK
goto f
ai:if aI!=N{goto ak
}
b0=ar
al:as=b0
aK=N+1
goto aj
ak:ep= *_i32(a,uint32(O-8))
bZ=4
aJ=bY+N<<(uint(bZ)%32)
eq= *_i32(a,uint32(O))
*_i32(a,uint32(aJ)+8)=eq
*_i32(a,uint32(aJ))=ep
er= *_i32(a,uint32(O-bZ))
*_i32(a,uint32(aJ)+4)=er
*_i32(a,uint32(O))=0
es= *_i32(a,uint32(c))
b0=es
goto al
V:aN=r
b8=P
goto Y
W:aM= *_i32(a,uint32(P)+4)
if uint32(aM)<uint32(r){goto am
}
b5=r
an:if uint32(aM)<uint32(at){goto ao
}
b6=b5
ap:b7=b6
goto X
am:b5=aM
goto an
ao:b6=r
goto ap
aa:aO= *_i32(a,uint32(s+4))
if uint32(aO)<uint32(Q){goto aq
}
b9=Q
ar:if uint32(aO)<uint32(at){goto as
}
ca=b9
at:R=ca
goto ab
aq:b9=aO
goto ar
as:ca=Q
goto at
ac:aP= *_i32(a,uint32(s+16))
if uint32(aP)<uint32(R){goto au
}
cb=R
av:if uint32(aP)<uint32(at){goto aw
}
cc=cb
ax:aQ=cc
goto ad
au:cb=aP
goto av
aw:cc=R
goto ax
af:U=o-1
if U==k{a3=au
a4=S
goto m
}
eA= *_i32(a,uint32(T-8))
cf=4
aU=ce+k<<(uint(cf)%32)
eB= *_i32(a,uint32(T))
*_i32(a,uint32(aU)+8)=eB
*_i32(a,uint32(aU))=eA
eC= *_i32(a,uint32(T-cf))
*_i32(a,uint32(aU)+4)=eC
*_i32(a,uint32(T))=0
t= *_i32(a,uint32(c))
if U!=S{a3=t
a4=S
goto m
}
eD=int32(*_u8(a,uint32(t)+10))
if eD!=0{goto ay
}
V=t
az:w= *_i32(a,uint32(V)+20)
cn= *(*int32)(unsafe.Add(a,_consts[59]))
if cn==0{a2=w
goto n
}
W= *(*int32)(unsafe.Add(a,_consts[60]))
aW=12
co=cn*aW
cp=co-aW
eM=base.I32_div_u_s(cp,aW)
if eM&1!=0{goto aA
}
eN= *_i32(a,uint32(W))
if V==eN{goto aB
}
cs=w
aC:aY=cs
ct=W+12
aD:if uint32(cp)<12{a2=aY
goto n
}
X=aY
x=ct
aE:eO= *_i32(a,uint32(x))
if V==eO{goto aF
}
Y=X
aG:eP= *_i32(a,uint32(x+12))
if V==eP{goto aH
}
a1=Y
aI:cy=x+24
if cy!=W+co{X=a1
x=cy
goto aE
}
a2=a1
n:eQ= *_i32(a,uint32(c))
a3=eQ
a4=a2
m:av=a3
a5=k+1
cz=a4
goto ag
ay:cg= *(*int32)(unsafe.Add(a,_consts[59]))
if cg==0{goto o
}
u= *(*int32)(unsafe.Add(a,_consts[60]))
aV=12
ch=cg*aV
ci=ch-aV
eE=base.I32_div_u_s(ci,aV)
if eE&1==0{goto aJ
}
cj=u
aK:if uint32(ci)<12{goto o
}
v=cj
aL:eH= *_i32(a,uint32(v))
if eH!=t{goto p
}
ck=v+4
eI= *_i32(a,uint32(ck))
if eI!=U{goto p
}
*_i32(a,uint32(ck))=k
p:eJ= *_i32(a,uint32(v+12))
if eJ!=t{goto q
}
cl=v+16
eK= *_i32(a,uint32(cl))
if eK!=U{goto q
}
*_i32(a,uint32(cl))=k
q:cm=v+24
if cm!=u+ch{v=cm
goto aL
}
o:eL= *_i32(a,uint32(c))
V=eL
goto az
aJ:eF= *_i32(a,uint32(u))
if eF!=t{goto r
}
eG= *_i32(a,uint32(u)+4)
if eG!=U{goto r
}
*_i32(a,uint32(u)+4)=k
r:cj=u+12
goto aK
aA:aY=w
ct=W
goto aD
aB:aX= *_i32(a,uint32(W)+4)
if uint32(aX)<uint32(w){goto aM
}
cq=w
aN:if uint32(aX)<uint32(o){goto aO
}
cr=cq
aP:cs=cr
goto aC
aM:cq=aX
goto aN
aO:cr=w
goto aP
aF:aZ= *_i32(a,uint32(x+4))
if uint32(aZ)<uint32(X){goto aQ
}
cu=X
aR:if uint32(aZ)<uint32(o){goto aS
}
cv=cu
aT:Y=cv
goto aG
aQ:cu=aZ
goto aR
aS:cv=X
goto aT
aH:a0= *_i32(a,uint32(x+16))
if uint32(a0)<uint32(Y){goto aU
}
cw=Y
aV:if uint32(a0)<uint32(o){goto aW
}
cx=cw
aX:a1=cx
goto aI
aU:cw=a0
goto aV
aW:cx=Y
goto aX
M:cB=cA-1
if cB!=0{cA=cB
y=y+32
goto L
}
goto b
N:ax=a6
a7=cD
cE=0
cF=1
aY:eY= *_i32(a,uint32(ax)+16)
z=eY+a7<<5+16
a8=a7
A=cE
aZ:eZ=int32(*_u8(a,uint32(z-8)))
if eZ==0{ay=A
goto s
}
e0= *_i32(a,uint32(z+8))
if e0!=0{ay=A
goto s
}
d0=base.I64_extend_i32_u(A)
gh= *_i64(a,uint32(z))
if d0!=gh{goto a0
}
ay=A+1
s:cG=a8+1
e1= *_i32(a,uint32(ax)+20)
if uint32(cG)<uint32(e1){z=z+32
a8=cG
A=ay
goto aZ
}
*_i64(a,uint32(ax)+40)=base.I64_extend_i32_u(ay)
if cF&1!=0{goto e
}
a1:b= *_i32(a,uint32(c))
ba=0
e3= *_i32(a,uint32(b)+24)
if e3==ba{goto a2
}
fe= *_i32(a,uint32(b)+12)
cY=fe<<2
cZ=0-cY
if cZ!=0{goto a3
}
a4:aa= *_i32(a,uint32(b)+16)
ab= *_i32(a,uint32(b)+20)
fg= *_i32(a,uint32(b)+24)
if ab==fg{goto a5
}
fn=int32(*_u8(a,uint32(aa)+8))
if fn==0{goto a6
}
aB=0
c5=ba
a7:bd=aB+aa
fo= *_i32(a,uint32(b)+12)
fp= *_i32(a,uint32(bd+16))
c6=(fo|fp)<<2
fq= *_i32(a,uint32(b)+16)
fr= *_i32(a,uint32(c6+fq))
*_i32(a,uint32(bd+12))=fr
fs= *_i32(a,uint32(b)+16)
*_i32(a,uint32(fs+c6))=aB
be=c5+1
bf= *_i32(a,uint32(b)+20)
if uint32(bf)<=uint32(be){goto a8
}
c7=aB+32
ft=int32(*_u8(a,uint32(bd+40)))
if ft!=0{aB=c7
c5=be
goto a7
}
d=bf
f=be
ac=c7+aa
a9:fu=int32(*_u8(a,uint32(b)+10))
if fu==0{goto ba
}
df= *(*int32)(unsafe.Add(a,_consts[59]))
if df==0{bp=d
goto t
}
ad= *(*int32)(unsafe.Add(a,_consts[60]))
bj=12
dg=df*bj
dh=dg-bj
fB=base.I32_div_u_s(dh,bj)
if fB&1==0{goto bb
}
dl=ad
bl=d
bc:if uint32(dh)<12{bp=bl
goto t
}
D=dl
ae=bl
bd:fD= *_i32(a,uint32(D))
if b==fD{goto be
}
af=ae
bf:fE= *_i32(a,uint32(D+12))
if b==fE{goto bg
}
bo=af
bh:dq=D+24
if dq!=ad+dg{D=dq
ae=bo
goto bd
}
bp=bo
t:dr=f+1
if uint32(d)<=uint32(dr){am=f
goto g
}
n=ac
ag=dr
ds=d
ah=bp
g=f
E=ac
bi:dt= *_i32(a,uint32(E)+40)
if dt!=0{goto bj
}
dM=n
by=ds
dN=ah
bz=g
bk:dO=ag+1
if uint32(dO)<uint32(by){n=dM
ag=dO
ds=by
ah=dN
g=bz
E=E+32
goto bi
}
am=bz
g: *_i32(a,uint32(b)+20)=am
aG=am
bl:fW=int32(*_u8(a,uint32(b)+10))
if fW==0{goto a
}
dP= *(*int32)(unsafe.Add(a,_consts[59]))
if dP==0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[60]))
bA=12
dQ=dP*bA
dR=dQ-bA
fX=base.I32_div_u_s(dR,bA)
if fX&1==0{goto bm
}
dS=I
bn:if uint32(dR)<12{goto a
}
J=dS
bo:f0= *_i32(a,uint32(J))
if f0!=b{goto u
}
dT=J+4
f1= *_i32(a,uint32(dT))
if f1!=ab{goto u
}
*_i32(a,uint32(dT))=aG
u:f2= *_i32(a,uint32(J+12))
if f2!=b{goto v
}
dU=J+16
f3= *_i32(a,uint32(dU))
if f3!=ab{goto v
}
*_i32(a,uint32(dU))=aG
v:dV=J+24
if dV!=I+dQ{J=dV
goto bo
}
a:goto e
bp: *_i64(a,uint32(a9)+40)=base.I64_extend_i32_u(cI)
goto a1
a0: *_i64(a,uint32(z))=d0
cH=1
cI=A+cH
cJ=a8+cH
a9= *_i32(a,uint32(c))
e2= *_i32(a,uint32(a9)+20)
if uint32(cJ)<uint32(e2){ax=a9
a7=cJ
cE=cI
cF=0
goto aY
}
goto bp
a2:e4=int32(*_u8(a,uint32(b)+8))
if e4&8!=0{goto a
}
cK=0
*_i32(a,uint32(b)+20)=cK
e5= *_i32(a,uint32(b)+12)
cL=e5<<2
cM=cK-cL
if cM!=0{goto bq
}
br:cN=0
*_i32(a,uint32(b)+32)=cN
e7=int32(*_u8(a,uint32(b)+10))
if e7==cN{goto a
}
cO= *(*int32)(unsafe.Add(a,_consts[59]))
if cO==0{goto a
}
bb= *(*int32)(unsafe.Add(a,_consts[60]))
bc=12
cP=cO*bc
cQ=cP-bc
e8=base.I32_div_u_s(cQ,bc)
cR=(e8+1)&3
if cR!=0{goto bs
}
cW=bb
bt:if uint32(cQ)<36{goto a
}
e=cW
bu:fa= *_i32(a,uint32(e))
if b==fa{goto bv
}
bw:fb= *_i32(a,uint32(e+12))
if b==fb{goto bx
}
by:fc= *_i32(a,uint32(e+24))
if b==fc{goto bz
}
bA:fd= *_i32(a,uint32(e+36))
if b==fd{goto bB
}
bC:cX=e+48
if cX!=cP+bb{e=cX
goto bu
}
goto a
bq:e6= *_i32(a,uint32(b)+16)
base.MemoryFill(m,e6+cL,int32(255),cM)
goto br
bs:az=bb
cS=cR*12
bD:e9= *_i32(a,uint32(az))
if b==e9{goto bE
}
bF:cT=12
cU=az+cT
cV=cS-cT
if cV!=0{az=cU
cS=cV
goto bD
}
cW=cU
goto bt
bE: *_i32(a,uint32(az+4))=0
goto bF
bv: *_i32(a,uint32(e+4))=0
goto bw
bx: *_i32(a,uint32(e+16))=0
goto by
bz: *_i32(a,uint32(e+28))=0
goto bA
bB: *_i32(a,uint32(e+40))=0
goto bC
a3:ff= *_i32(a,uint32(b)+16)
base.MemoryFill(m,ff+cY,int32(255),cZ)
goto a4
a5:c0=0
aA=c0
c1=c0
bG:c2=aA+aa
fh= *_i32(a,uint32(b)+12)
fi= *_i32(a,uint32(c2+16))
c3=(fh|fi)<<2
fj= *_i32(a,uint32(b)+16)
fk= *_i32(a,uint32(c3+fj))
*_i32(a,uint32(c2+12))=fk
fl= *_i32(a,uint32(b)+16)
*_i32(a,uint32(fl+c3))=aA
c4=c1+1
fm= *_i32(a,uint32(b)+20)
if uint32(c4)<uint32(fm){aA=aA+32
c1=c4
goto bG
}
goto a
a8:aG=bf
goto bl
a6:d=ab
f=ba
ac=aa
goto a9
ba:c8=f+1
if uint32(d)<=uint32(c8){am=f
goto g
}
B=ac+32
bg=c8
c9=d
C=f
l=ac
bH:da= *_i32(a,uint32(B+8))
if da!=0{goto bI
}
bh=c9
bi=C
dd=l
bJ:de=bg+1
if uint32(de)<uint32(bh){B=B+32
bg=de
c9=bh
C=bi
l=dd
goto bH
}
am=bi
goto g
bI:gi= *_i64(a,uint32(B))
*_i32(a,uint32(l)+8)=da
*_i64(a,uint32(l))=gi
d1= *_i64(a,uint32(B+16))
*_i64(a,uint32(l)+16)=d1
fv= *_i32(a,uint32(B+24))
*_i32(a,uint32(l)+24)=fv
fw= *_i32(a,uint32(b)+12)
db=(fw|base.I32_wrap_i64(d1))<<2
fx= *_i32(a,uint32(b)+16)
fy= *_i32(a,uint32(db+fx))
*_i32(a,uint32(l)+12)=fy
fz= *_i32(a,uint32(b)+16)
*_i32(a,uint32(fz+db))=C<<5
dc= *_i32(a,uint32(b)+32)
if uint32(dc)<=uint32(C){goto w
}
if uint32(bg)<uint32(dc){goto w
}
*_i32(a,uint32(b)+32)=C
w:fA= *_i32(a,uint32(b)+20)
bh=fA
bi=C+1
dd=l+32
goto bJ
bb:fC= *_i32(a,uint32(ad))
if b==fC{goto bK
}
dk=d
bL:dl=ad+12
bl=dk
goto bc
bK:bk= *_i32(a,uint32(ad)+4)
if uint32(bk)<uint32(d){goto bM
}
di=d
bN:if uint32(f)<uint32(bk){goto bO
}
dj=d
bP:dk=dj
goto bL
bM:di=bk
goto bN
bO:dj=di
goto bP
be:bm= *_i32(a,uint32(D+4))
if uint32(bm)<uint32(ae){goto bQ
}
dm=ae
bR:if uint32(f)<uint32(bm){goto bS
}
dn=ae
bT:af=dn
goto bf
bQ:dm=bm
goto bR
bS:dn=dm
goto bT
bg:bn= *_i32(a,uint32(D+16))
if uint32(bn)<uint32(af){goto bU
}
do=af
bV:if uint32(f)<uint32(bn){goto bW
}
dp=af
bX:bo=dp
goto bh
bU:do=bn
goto bV
bW:dp=do
goto bX
bj:gj= *_i64(a,uint32(E)+32)
*_i32(a,uint32(n)+8)=dt
*_i64(a,uint32(n))=gj
d2= *_i64(a,uint32(E)+48)
*_i64(a,uint32(n)+16)=d2
fF= *_i32(a,uint32(E)+56)
*_i32(a,uint32(n)+24)=fF
fG= *_i32(a,uint32(b)+12)
du=(fG|base.I32_wrap_i64(d2))<<2
fH= *_i32(a,uint32(b)+16)
fI= *_i32(a,uint32(du+fH))
*_i32(a,uint32(n)+12)=fI
fJ= *_i32(a,uint32(b)+16)
*_i32(a,uint32(fJ+du))=g<<5
dv= *_i32(a,uint32(b)+32)
if uint32(dv)<=uint32(g){goto x
}
if uint32(ag)<uint32(dv){goto x
}
*_i32(a,uint32(b)+32)=g
x:if uint32(ag)<uint32(ah){goto bY
}
h= *(*int32)(unsafe.Add(a,_consts[60]))
aC=12
ai=h+aC
bq= *(*int32)(unsafe.Add(a,_consts[59]))
dw=bq*aC
dx=h+dw
br=dw-aC
fL=base.I32_div_u_s(br,aC)
dy=fL&1
aj=ah
bZ:fM=int32(*_u8(a,uint32(b)+10))
if fM==0{goto y
}
if bq==0{goto b0
}
if dy!=0{aD=h
goto h
}
fN= *_i32(a,uint32(h))
if fN!=b{aD=ai
goto h
}
fO= *_i32(a,uint32(h)+4)
if fO!=aj{aD=ai
goto h
}
*_i32(a,uint32(h)+4)=g
aD=ai
h:if uint32(br)<12{goto y
}
F=aD
b1:fP= *_i32(a,uint32(F))
if fP!=b{goto z
}
dz=F+4
fQ= *_i32(a,uint32(dz))
if fQ!=aj{goto z
}
*_i32(a,uint32(dz))=g
z:fR= *_i32(a,uint32(F+12))
if fR!=b{goto A
}
dA=F+16
fS= *_i32(a,uint32(dA))
if fS!=aj{goto A
}
*_i32(a,uint32(dA))=g
A:dB=F+24
if dB!=dx{F=dB
goto b1
}
y:i= *_i32(a,uint32(b)+20)
if bq==0{goto b2
}
bs=aj+1
if dy!=0{bu=h
aE=i
goto B
}
fT= *_i32(a,uint32(h))
if fT!=b{bu=ai
aE=i
goto B
}
bt= *_i32(a,uint32(h)+4)
if uint32(bt)<uint32(i){goto b3
}
dC=i
b4:if uint32(bt)<uint32(bs){goto b5
}
dD=dC
b6:bu=ai
aE=dD
B:if uint32(br)<12{aF=i
H=aE
goto i
}
ak=aE
G=bu
b7:fU= *_i32(a,uint32(G))
if b==fU{goto b8
}
al=ak
b9:fV= *_i32(a,uint32(G+12))
if b==fV{goto ca
}
bx=al
cb:dI=G+24
if dI!=dx{ak=bx
G=dI
goto b7
}
aF=i
H=bx
i:if uint32(H)<=uint32(ag){aj=H
goto bZ
}
dK=aF
dL=H
cc:dM=n+32
by=dK
dN=dL
bz=g+1
goto bk
bY:fK= *_i32(a,uint32(b)+20)
dK=fK
dL=ah
goto cc
b0:dJ= *_i32(a,uint32(b)+20)
aF=dJ
H=dJ
goto i
b2:aF=i
H=i
goto i
b3:dC=bt
goto b4
b5:dD=i
goto b6
b8:bv= *_i32(a,uint32(G+4))
if uint32(bv)<uint32(ak){goto cd
}
dE=ak
ce:if uint32(bv)<uint32(bs){goto cf
}
dF=dE
cg:al=dF
goto b9
cd:dE=bv
goto ce
cf:dF=ak
goto cg
ca:bw= *_i32(a,uint32(G+16))
if uint32(bw)<uint32(al){goto ch
}
dG=al
ci:if uint32(bw)<uint32(bs){goto cj
}
dH=dG
ck:bx=dH
goto cb
ch:dG=bw
goto ci
cj:dH=al
goto ck
bm:fY= *_i32(a,uint32(I))
if fY!=b{goto C
}
fZ= *_i32(a,uint32(I)+4)
if fZ!=ab{goto C
}
*_i32(a,uint32(I)+4)=aG
C:dS=I+12
goto bn
j: *_i32(a,uint32(bB))=bG
goto k
D:bG=ao
goto j
P:f7= *_i32(a,uint32(an)+16)
bE=0
bF=f7+8
cl:f8=int32(*_u8(a,uint32(bF)))
if f8!=0{bG=bE
goto j
}
dX=bE+1
if ao!=dX{bE=dX
bF=bF+32
goto cl
}
goto D
cm:f5= *_i32(a,uint32(an)+16)
bC=0
bD=f5+8
cn:f6=int32(*_u8(a,uint32(bD)))
if f6!=0{bG=bC
goto j
}
dW=bC+1
if ao!=dW{bC=dW
bD=bD+16
goto cn
}
goto D
O:if ao!=0{goto cm
}
*_i32(a,uint32(bB))=0
goto k
Q:gk= *_i64(a,uint32(ap)+8)
ga= *_i32(a,uint32(ap)+16)
*_i32(a,uint32(l1)+8)=ga
*_i64(a,uint32(l1))=gk
Fn11458(m,ap)
a=m.M
gb=m.ExcPending
if gb!=0{goto c
}
return
}
func Fn9654(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,l,I,n,J,h,K,L,o,p,N,q,r,s,t,O int32
var e,P,b,u,v,i,j,d,w,x,y,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var z,al,am,an,ao,f,A,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,B,aK,aL,aM int32
var aN,c,C,D,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,E,a9,ba,bb,bc,F,G int32
var bd,be,k,bf,H,bg int32
_,_,_,_,_,_=S,ai,ar,aH,aQ,a6
g=0
l=1
I= *_i32(a,uint32(l0)+28)
if I!=l{goto f
}
h=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto g
}
o=1
p=Fn11520(m,h,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if p!=0{e=p
goto e
}
q=o
r=h
s=9
t=4
h:Fn11503(m,s,q,0,t,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:return
e:P=m.G0
b=P-96
m.G0=b
u= *_i32(a,uint32(e)+16)
if u!=0{goto i
}
j:D=Fn13254(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=D
aP= *(*int32)(unsafe.Add(a,_consts[61]))
aQ=Fn11547(m,b+80,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[61]))
aT= *_i32(a,uint32(b)+80)
Fn11637(m,aS,aT,8450068,7,9844351)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[62]))
aW=Fn11959(m,aV,8786088)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+72)=776
*_i32(a,uint32(b)+64)=aW
aY= *(*int32)(unsafe.Add(a,_consts[61]))
aZ= *_i32(a,uint32(b)+80)
a0= *(*int32)(unsafe.Add(a,_consts[63]))
a1= *_i32(a,uint32(a0)+20)
Fn11630(m,aY,aZ,a1,b- -64)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *(*int32)(unsafe.Add(a,_consts[61]))
a4= *_i32(a,uint32(b)+80)
Fn11634(m,a3,a4,8911993,7,1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn13301(m,D,b+80)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b))=8932470
*_i32(a,uint32(b)+4)=9560758
*_i32(a,uint32(b)+8)=8786088
*_i32(a,uint32(b)+12)=9560404
a8= *(*int32)(unsafe.Add(a,_consts[64]))
E=Fn11991(m,a8,0,8605818,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(E)+16)
Fn11631(m,ba,E,8551057,6,b+48)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn13803(m,b+48)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
d:F= -1
k:m.G0=b+96
if F== -1{goto c
}
G= *_i32(a,uint32(l0)+16)
bd= *_i32(a,uint32(G)+16)
Fn11636(m,bd,G,8932470,6,e)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
k= *_i32(a,uint32(l0)+16)
bf= *_i32(a,uint32(l0)+20)
H= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=H
*_i32(a,uint32(l1)+4)=bf
*_i32(a,uint32(l1))=k
if H&65280==0{goto c
}
bg= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bg+1
goto c
f:n=1
Fn11502(m,n,n)
a=m.M
J=m.ExcPending
if J==0{q=g
r=g
s=l
t=0
goto h
}
a:return
g:L= *_i32(a,uint32(h))
e=L
goto e
i:v=e+20
i=v
j=g
l:d=int32(*_u8(a,uint32(i)))
if int32(1)<<(uint(d)%32)&9728!=0{goto m
}
w=0
n:if w!=0{c=j
goto b
}
x=d&223
if j==0{goto o
}
f=1
if 245<uint32((d-58)&255){c=f
goto b
}
if 229<uint32((x-91)&255){c=f
goto b
}
if uint32(d-45)<2{c=f
goto b
}
if d==43{c=f
goto b
}
A=Fn13254(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=A
aq= *(*int32)(unsafe.Add(a,_consts[61]))
ar=Fn11547(m,b+80,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[61]))
au= *_i32(a,uint32(b)+80)
Fn11637(m,at,au,8450068,7,9844351)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[62]))
ax=Fn11959(m,aw,8786088)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+72)=776
*_i32(a,uint32(b)+64)=ax
az= *(*int32)(unsafe.Add(a,_consts[61]))
aA= *_i32(a,uint32(b)+80)
aB= *(*int32)(unsafe.Add(a,_consts[63]))
aC= *_i32(a,uint32(aB)+20)
Fn11630(m,az,aA,aC,b- -64)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[61]))
aF= *_i32(a,uint32(b)+80)
Fn11634(m,aE,aF,8911993,7,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn13301(m,A,b+80)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+16)=8932470
*_i32(a,uint32(b)+20)=9560758
*_i32(a,uint32(b)+24)=8786088
*_i32(a,uint32(b)+28)=9560404
aJ= *(*int32)(unsafe.Add(a,_consts[64]))
B=Fn11991(m,aJ,0,8605818,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(B)+16)
Fn11631(m,aL,B,8551057,6,b+48)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn13803(m,b+48)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto d
p:if c!=0{F=0
goto k
}
goto j
b:C=i+1
if uint32(C)<uint32(v+u){i=C
j=c
goto l
}
goto p
m:w=base.B2i32(uint32(d)<=13)
goto n
o:if uint32((x-65)&255)<26{c=1
goto b
}
y=Fn13254(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+56)=775
*_i32(a,uint32(b)+48)=y
R= *(*int32)(unsafe.Add(a,_consts[61]))
S=Fn11547(m,b+80,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[61]))
V= *_i32(a,uint32(b)+80)
Fn11637(m,U,V,8450068,7,9844351)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[62]))
Y=Fn11959(m,X,8786088)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+72)=776
*_i32(a,uint32(b)+64)=Y
aa= *(*int32)(unsafe.Add(a,_consts[61]))
ab= *_i32(a,uint32(b)+80)
ac= *(*int32)(unsafe.Add(a,_consts[63]))
ad= *_i32(a,uint32(ac)+20)
Fn11630(m,aa,ab,ad,b- -64)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *(*int32)(unsafe.Add(a,_consts[61]))
ag= *_i32(a,uint32(b)+80)
Fn11634(m,af,ag,8911993,7,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn13301(m,y,b+80)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+32)=8932470
*_i32(a,uint32(b)+36)=9560758
*_i32(a,uint32(b)+40)=8786088
*_i32(a,uint32(b)+44)=9560404
ak= *(*int32)(unsafe.Add(a,_consts[64]))
z=Fn11991(m,ak,0,8605818,b+32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(z)+16)
Fn11631(m,am,z,8551057,6,b+48)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn13803(m,b+48)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto d
goto d
}
func Fn9742(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,K,L,s,l,b,g,c,N,e,i,O,n,o,P,Q int32
var R,p,S,t,T,U,V,W,X,Y,Z,aa,ab,u,ac,ad int32
var v,ae,af,f,d,ag,q,ah,ai,j,k,w,aj,h,ak,x int32
var al,am,an,ao,ap,y,aq,z,ar,as,at,au,A,B,av,aw int32
var ax,ay,az,C,aA,D,aB,aC,aD,aE,E,aF,aG,aH,aI,aJ int32
var aK,F,G,aL,aM,aN,aO,aP,aQ,aR,aS,H,aT,aU,aV,aW int32
var r,I,aX int32
J=m.G0
K=m.G4
if J-K<65536{goto t
}
L=m.G0
m.G0=L-32
s=1
if l0==0{r=s
goto h
}
l= *_i32(a,uint32(l0)+48)
if l==0{r=s
goto h
}
*_i32(a,uint32(l)+12)=0
b=l
e:g= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(b))
switch g+(c^ -1){case 0:goto u
case 1:goto v
default:}
b:j= *_i32(a,uint32(b)+8)
if j==0{goto w
}
*_i32(a,uint32(j)+12)=b
if j!=0{b=j
goto e
}
c:r=1
h:I=r
x:aX=m.G0
m.G0=aX+32
return I
t:base.Wasm_trap_unreachable()
for{}
f:if f!=0{b=f
goto e
}
goto c
i:if l2==0{goto j
}
if c==g{goto j
}
aT= *_i32(a,uint32(l3)+16)
m.T0[aT].(func(*base.Module,int32,int32))(m,l3,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
j:aV= *_i32(a,uint32(l3)+16)
m.T0[aV].(func(*base.Module,int32,int32))(m,l3,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto f
w: *_i32(a,uint32(l0)+52)=b
goto c
y:if f!=0{goto z
}
aQ= *_i32(a,uint32(l0)+72)
if aQ!=0{goto A
}
if l2==0{goto k
}
if c==g{goto k
}
aR= *_i32(a,uint32(l3)+16)
m.T0[aR].(func(*base.Module,int32,int32))(m,l3,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
k:H=9176619
*_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b))=H
goto c
d:k= *_i32(a,uint32(d)+12)
if k!=0{goto B
}
if f!=0{goto C
}
if l2==0{goto l
}
if c==g{goto l
}
aJ= *_i32(a,uint32(l3)+16)
m.T0[aJ].(func(*base.Module,int32,int32))(m,l3,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
l:F=9176619
*_i32(a,uint32(b)+4)=F
*_i32(a,uint32(b))=F
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+48)=b
D:if l2==0{goto m
}
G= *_i32(a,uint32(d))
aL= *_i32(a,uint32(d)+4)
if G==aL{goto m
}
aM= *_i32(a,uint32(l3)+16)
m.T0[aM].(func(*base.Module,int32,int32))(m,l3,G)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
m:aO= *_i32(a,uint32(l3)+16)
m.T0[aO].(func(*base.Module,int32,int32))(m,l3,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto f
E:if d==0{goto y
}
goto d
v:ae=int32(*_u8(a,uint32(c)))
if ae!=46{goto b
}
af=int32(*_u8(a,uint32(c)+1))
if af!=46{goto b
}
f= *_i32(a,uint32(b)+8)
d= *_i32(a,uint32(b)+12)
if l1==0{goto E
}
if d==0{goto b
}
ag= *_i32(a,uint32(d)+4)
q= *_i32(a,uint32(d))
if ag-q!=2{goto d
}
ah=int32(*_u8(a,uint32(q)))
if ah!=46{goto d
}
ai=int32(*_u8(a,uint32(q)+1))
if ai!=46{goto d
}
goto b
u:N=int32(*_u8(a,uint32(c)))
if N!=46{goto b
}
e= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(b)+12)
O= *_i32(a,uint32(l0)+48)
if b!=O{goto n
}
if e==0{goto n
}
n= *_i32(a,uint32(e))
o= *_i32(a,uint32(e)+4)
if n!=o{goto g
}
P= *_i32(a,uint32(l0)+16)
if P!=0{goto g
}
Q= *_i32(a,uint32(l0)+24)
if Q!=0{goto g
}
R= *_i32(a,uint32(l0)+28)
if R==0{goto b
}
g:if l1==0{goto o
}
if uint32(o)<=uint32(n){goto o
}
p=n
F:S=int32(*_u8(a,uint32(p)))
if S==58{goto b
}
t=p+1
if t!=o{p=t
goto F
}
n:if e==0{goto G
}
o: *_i32(a,uint32(e)+12)=i
if i==0{goto H
}
*_i32(a,uint32(i)+8)=e
I:if l2==0{goto p
}
if c==g{goto p
}
T= *_i32(a,uint32(l3)+16)
m.T0[T].(func(*base.Module,int32,int32))(m,l3,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p:V= *_i32(a,uint32(l3)+16)
m.T0[V].(func(*base.Module,int32,int32))(m,l3,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if e!=0{b=e
goto e
}
goto c
G:if l2==0{goto q
}
if c==g{goto q
}
X= *_i32(a,uint32(l3)+16)
m.T0[X].(func(*base.Module,int32,int32))(m,l3,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q:if i==0{goto J
}
v=9176619
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b))=v
goto c
H: *_i32(a,uint32(l0)+48)=e
goto I
a:return 0
J:Z= *_i32(a,uint32(l0)+16)
if Z!=0{goto r
}
aa= *_i32(a,uint32(l0)+24)
if aa!=0{goto r
}
ab= *_i32(a,uint32(l0)+28)
if ab==0{goto K
}
r:u=9176619
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=u
goto c
K:ac= *_i32(a,uint32(l3)+16)
m.T0[ac].(func(*base.Module,int32,int32))(m,l3,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i64(a,uint32(l0)+48)=0
goto c
B: *_i32(a,uint32(k)+8)=f
w= *_i32(a,uint32(b)+8)
if w!=0{goto L
}
aj= *_i32(a,uint32(l3)+4)
h=m.T0[aj].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if h==0{goto M
}
A=9176619
*_i32(a,uint32(h)+4)=A
*_i32(a,uint32(h))=A
*_i32(a,uint32(k)+8)=h
*_i32(a,uint32(l0)+52)=h
N:if l2!=0{goto O
}
D=b
P:aB= *_i32(a,uint32(l3)+16)
m.T0[aB].(func(*base.Module,int32,int32))(m,l3,D)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Q:aD= *_i32(a,uint32(l3)+16)
m.T0[aD].(func(*base.Module,int32,int32))(m,l3,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto f
L: *_i32(a,uint32(w)+12)=k
goto N
M:if l2!=0{goto R
}
z=b
S:ar= *_i32(a,uint32(l3)+16)
m.T0[ar].(func(*base.Module,int32,int32))(m,l3,z)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
T:at= *_i32(a,uint32(l3)+16)
m.T0[at].(func(*base.Module,int32,int32))(m,l3,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
I=0
goto x
R:x= *_i32(a,uint32(b))
al= *_i32(a,uint32(b)+4)
if x!=al{goto U
}
V:ao= *_i32(a,uint32(l3)+16)
m.T0[ao].(func(*base.Module,int32,int32))(m,l3,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
y= *_i32(a,uint32(d))
aq= *_i32(a,uint32(d)+4)
if y==aq{goto T
}
z=y
goto S
U:am= *_i32(a,uint32(l3)+16)
m.T0[am].(func(*base.Module,int32,int32))(m,l3,x)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto V
O:B= *_i32(a,uint32(b))
av= *_i32(a,uint32(b)+4)
if B!=av{goto W
}
X:ay= *_i32(a,uint32(l3)+16)
m.T0[ay].(func(*base.Module,int32,int32))(m,l3,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
C= *_i32(a,uint32(d))
aA= *_i32(a,uint32(d)+4)
if C==aA{goto Q
}
D=C
goto P
W:aw= *_i32(a,uint32(l3)+16)
m.T0[aw].(func(*base.Module,int32,int32))(m,l3,B)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto X
C:E=0
*_i32(a,uint32(f)+12)=E
*_i32(a,uint32(l0)+48)=f
if l2==E{goto s
}
if c==g{goto s
}
aF= *_i32(a,uint32(l3)+16)
m.T0[aF].(func(*base.Module,int32,int32))(m,l3,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
s:aH= *_i32(a,uint32(l3)+16)
m.T0[aH].(func(*base.Module,int32,int32))(m,l3,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto D
z: *_i32(a,uint32(f)+12)=0
*_i32(a,uint32(l0)+48)=f
goto i
A: *_i64(a,uint32(l0)+48)=0
goto i
}
func Fn10220(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,z,A,c,B,C,D,i,g,E,j,F,G,H,I,J int32
var K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,k,aM,aN,l,aO,n,d,aP,o,p,aQ int32
var q,aR,e,aS,r,h,aT,aU,aV,aW,aX,s,aY,aZ,t,a0 int32
var f,a1,u,v,a2,w,a3,b,a4,x,a5,a6,a7 int32
var a8,a9,ba,bb int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=F,H,J,L,O,Q,S,U,W,Y,aa,ac,ae,ag,ai,ak
_,_,_,_,_,_,_,_,_,_,_,_,_=am,ao,aq,as,au,aw,ay,aA,aC,aE,aG,aI,aT
y=m.G0
z=m.G4
if y-z<65536{goto b
}
A=m.G0
c=A-384
m.G0=c
base.MemoryFill(m,c+8,int32(0),int32(376))
B= *(*int32)(unsafe.Add(a,_consts[65]))
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,8661608,9,1)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i=0
*_i32(a,uint32(c)+368)=i
*_i32(a,uint32(c)+288)=23768808
*_i32(a,uint32(c)+12)=C
g=Fn11597(m,c+8,i,536879136)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[66]))=g
*_i32(a,uint32(g)+292)=7816
j=28084988
*_i32(a,uint32(g)+280)=j
base.MemoryCopy(m,j,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[67]))=7817
*(*int32)(unsafe.Add(a,_consts[68]))=7818
*(*int32)(unsafe.Add(a,_consts[69]))=288
*(*int32)(unsafe.Add(a,_consts[70]))=7819
*(*int32)(unsafe.Add(a,_consts[71]))=207
*(*int32)(unsafe.Add(a,_consts[72]))=0
F=Fn11936(m,9297630,14,0,1,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9167896,19,1,1,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9175296,16,2,1,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn11936(m,9206705,21,3,1,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn11936(m,9250573,23,4,1,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn11936(m,9250616,24,5,1,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn11936(m,9235540,22,6,1,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn11936(m,9276885,22,7,1,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn11936(m,9290983,29,8,1,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn11936(m,9189629,32,9,1,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn11936(m,9285962,26,10,1,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn11936(m,9167005,26,11,1,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn11936(m,9286029,30,12,1,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn11936(m,9167032,22,13,1,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn11936(m,9286140,22,14,1,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn11936(m,9285934,27,15,1,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn11936(m,9285989,39,16,1,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn11936(m,9271301,26,17,1,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn11936(m,9282111,26,18,1,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn11936(m,9282056,28,19,1,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn11936(m,9245675,32,20,1,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn11936(m,9281700,34,21,1,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn11936(m,9282468,23,1,1,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=Fn11936(m,9282029,26,2,1,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn11936(m,9186197,24,3,1,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn11936(m,9291730,21,4,1,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn11936(m,9304731,21,5,1,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn11939(m,9257356,12,8788611,1,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[73]))
aL=Fn13251(m,aK,8520061,14)
a=m.M
k= *_i32(a,uint32(aL))
aM= *(*int32)(unsafe.Add(a,_consts[63]))
aN= *_i32(a,uint32(aM)+336)
l=2
aO=int32(*_u8(a,uint32(k)))
n=0
d=Fn11708(m,k+32,aN,l,base.B2i32(aO!=l),n,n)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
o= *(*int32)(unsafe.Add(a,_consts[63]))
p= *_i32(a,uint32(o)+372)
*_i32(a,uint32(d)+40)=p
aQ= *_i32(a,uint32(p)+4)
if aQ&64!=0{goto c
}
q=262
d: *_i32(a,uint32(d)+48)=q
aR= *_i32(a,uint32(o)+340)
*_i32(a,uint32(d)+32)=aR
e=Fn11413(m,88)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
r=65
*_i32(a,uint32(e)+16)=r
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
base.MemoryCopy(m,e+20,int32(8562727),r)
h=0
*_u8(a,uint32(e)+85)=uint8(h)
*_i32(a,uint32(d)+72)=262
*_i32(a,uint32(d)+64)=e
aT=28094520
aU= *(*int32)(unsafe.Add(a,_consts[63]))
aV= *_i32(a,uint32(aU)+112)
*_i32(a,uint32(d)+56)=aV
aW= *(*int32)(unsafe.Add(a,_consts[73]))
aX=Fn13251(m,aW,8967659,15)
a=m.M
s= *_i32(a,uint32(aX))
aY= *(*int32)(unsafe.Add(a,_consts[63]))
aZ= *_i32(a,uint32(aY)+336)
t=2
a0=int32(*_u8(a,uint32(s)))
f=Fn11708(m,s+32,aZ,t,base.B2i32(a0!=t),h,h)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[63]))
v= *_i32(a,uint32(u)+376)
*_i32(a,uint32(f)+40)=v
a2= *_i32(a,uint32(v)+4)
if a2&64!=0{goto e
}
w=262
f: *_i32(a,uint32(f)+48)=w
a3= *_i32(a,uint32(u)+340)
*_i32(a,uint32(f)+32)=a3
b=Fn11413(m,56)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+16)=33
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=644245094401
x=0
*_u8(a,uint32(b)+53)=uint8(x)
a8= *(*int64)(unsafe.Add(a,_consts[74]))
*_i64(a,uint32(b)+20)=a8
a9= *(*int64)(unsafe.Add(a,_consts[75]))
*_i64(a,uint32(b)+28)=a9
ba= *(*int64)(unsafe.Add(a,_consts[76]))
*_i64(a,uint32(b)+36)=ba
bb= *(*int64)(unsafe.Add(a,_consts[77]))
*_i64(a,uint32(b)+44)=bb
a5=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
*_u8(a,uint32(b)+52)=uint8(a5)
*_i32(a,uint32(f)+64)=b
*_i32(a,uint32(f)+72)=262
a6= *(*int32)(unsafe.Add(a,_consts[63]))
a7= *_i32(a,uint32(a6)+112)
*_i32(a,uint32(f)+56)=a7
*(*int32)(unsafe.Add(a,_consts[79]))=7820
*(*int32)(unsafe.Add(a,_consts[80]))=7821
*(*int32)(unsafe.Add(a,_consts[81]))=7822
m.G0=c+384
return x
b:base.Wasm_trap_unreachable()
for{}
a:return 0
c:q=6
goto d
e:w=6
goto f
}
func Fn10849(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,Z,aa,q,E,u,ab,ac,ad,b,ae,af,ag,g,F,G int32
var j,h,v,ah,ai,H,aj,ak,I,al,am,w,J,x,K,k int32
var l,L,N,y,O,an,ao,ap,aq,P,z,r,ar,Q,as,R int32
var A,d,s,t,B,c,at,au,S,T,C,D,n,U,av,V int32
var W,aw,ax,ay,e,az,X,aA,f int32
var aB,aC,aD,aE,o,aF,aG,aH,aI,p,aJ,aK,aL,aM,i int64
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
q=aa-16
m.G0=q
E=1
u= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(l0)+788)
ad= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(u))
ae= *_i32(a,uint32(u)+4)
af=Fn10846(m,l1,u,ab,ac,ad,l0+700,b,ae,4)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
if af!=0{f=E
goto b
}
g= *_i32(a,uint32(l1))
if g==0{goto k
}
F=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1)+12)=uint8(F)
if g==1{goto l
}
G=1
j=b+G
h=g-G
switch F-254{case 0:goto m
case 1:goto n
default:}
A=int32(*_u8(a,uint32(j)))
if uint32(A)<=250{goto o
}
switch A-251{case 0:goto p
case 1:goto q
case 2:goto r
default:}
if uint32(h)<9{goto s
}
aE= *_i64(a,uint32(b)+2)
o=aE
d=b+10
d: *_i64(a,uint32(l1)+16)=o
s=783
t=b-d+g
if t==0{e=s
goto a
}
B=int32(*_u8(a,uint32(d)))
if uint32(B)<=250{goto t
}
switch B-251{case 0:goto u
case 1:goto v
case 2:goto w
default:}
if uint32(t)<9{e=s
goto a
}
aI= *_i64(a,uint32(d)+1)
p=aI
c=d+9
e: *_i64(a,uint32(l1)+24)=p
if uint32(g)<uint32(c-b+4){goto x
}
at=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(l1)+32)=uint16(at)
au=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(l1)+34)=uint16(au)
S=c+4
T=S-b
if uint32(g)<=uint32(T){goto i
}
C=int32(*_u8(a,uint32(S)))
if uint32(C)<=250{goto y
}
D=g-T
switch C-251{case 0:goto f
case 1:goto z
case 2:goto A
default:}
if uint32(D)<9{goto f
}
aM=int64(*_u32(a,uint32(c)+5))
i=aM
n=c+13
h:if i==0{goto i
}
if uint64(i)<=uint64(base.I64_extend_i32_u(g+(b-n))){goto B
}
f:U=0
Fn10898(m,U,2,8871231,U)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
f=1
b:m.G0=q+16
return f
j:base.Wasm_trap_unreachable()
for{}
c:return 0
a: *_i32(a,uint32(q))=e
Fn10898(m,0,2,9514357,q)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
X=0
Fn10898(m,X,2,9038246,X)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
f=E
goto b
k:e=736
goto a
l:e=741
goto a
m:N=0
y=Fn37982(m,j,N,h)
a=m.M
if y==N{goto C
}
O=y-j
*_i32(a,uint32(l1)+572)=O
an= *(*int32)(unsafe.Add(a,_consts[82]))
ao=m.T0[an].(func(*base.Module,int32,int32,int32)int32)(m,j,O,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto c
}
*_i32(a,uint32(l1)+568)=ao
aq= *_i32(a,uint32(l1))
P=y+1
z=aq+(b-P)
*_i32(a,uint32(l1)+580)=z
r=0
if z==r{f=r
goto b
}
ar= *(*int32)(unsafe.Add(a,_consts[83]))
Q=m.T0[ar].(func(*base.Module,int32)int32)(m,z)
a=m.M
as=m.ExcPending
if as!=0{goto c
}
*_i32(a,uint32(l1)+576)=Q
R= *_i32(a,uint32(l1)+580)
if R==0{f=r
goto b
}
base.MemoryCopy(m,Q,P,R)
f=r
goto b
n: *_i32(a,uint32(l1)+564)=2000
v=0
ah= *(*int32)(unsafe.Add(a,_consts[84]))
*_i32(a,uint32(l1)+557)=ah
ai=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
*_u8(a,uint32(l1)+561)=uint8(ai)
H=l1+44
if uint32(h)<3{l=v
goto g
}
aj=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+564)=aj
ak=int32(*_u8(a,uint32(b)+3))
if ak!=35{goto D
}
if uint32(h)<8{l=v
goto g
}
I=l1+557
al=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(I)+4)=uint8(al)
am= *_i32(a,uint32(b)+4)
*_i32(a,uint32(I))=am
w=b+9
E:J=0
x=j-w+h
if x==J{l=J
goto g
}
K=512
if K<=x{goto F
}
k=x
G:if k==0{l=k
goto g
}
base.MemoryCopy(m,H,w,k)
l=k
g:L=0
*_u8(a,uint32(l1)+562)=uint8(L)
*_u8(a,uint32(l+H))=uint8(L)
f=v
goto b
D:w=b+3
goto E
F:k=K
goto G
C:e=756
goto a
o:o=base.I64_extend_i32_u(A)
d=b+2
goto d
r:if uint32(h)<4{goto H
}
aC=int64(*_u16(a,uint32(b)+2))
aD=int64(*_u8(a,uint32(b)+4))
o=aC|aD<<16
d=b+5
goto d
q:if uint32(h)<3{goto I
}
aB=int64(*_u16(a,uint32(b)+2))
o=aB
d=b+4
goto d
p:o= -1
d=b+2
goto d
I:e=777
goto a
H:e=777
goto a
s:e=777
goto a
t:p=base.I64_extend_i32_u(B)
c=d+1
goto e
w:if uint32(t)<4{e=s
goto a
}
aG=int64(*_u16(a,uint32(d)+1))
aH=int64(*_u8(a,uint32(d)+3))
p=aG|aH<<16
c=d+4
goto e
v:if uint32(t)<3{e=s
goto a
}
aF=int64(*_u16(a,uint32(d)+1))
p=aF
c=d+3
goto e
u:p= -1
c=d+1
goto e
x:e=787
goto a
i: *_i64(a,uint32(l1)+36)=0
f=0
goto b
B:V=base.I32_wrap_i64(i)
*_i32(a,uint32(l1)+40)=V
W=0
aw= *(*int32)(unsafe.Add(a,_consts[82]))
ax=m.T0[aw].(func(*base.Module,int32,int32,int32)int32)(m,n,V,W)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
*_i32(a,uint32(l1)+36)=ax
f=W
goto b
y:i=base.I64_extend_i32_u(C)
n=c+5
goto h
A:if uint32(D)<4{goto f
}
aK=int64(*_u16(a,uint32(c)+5))
aL=int64(*_u8(a,uint32(c)+7))
i=aK|aL<<16
n=c+8
goto h
z:if uint32(D)<3{goto f
}
aJ=int64(*_u16(a,uint32(c)+5))
i=aJ
n=c+7
goto h
}
func Fn12105(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,P,Q,k,s,o,b,t,h,d,u,R,S,T,v,U int32
var f,e,w,p,x,y,z,i,A,V,B,W,C,X,Y,D int32
var Z,j,aa,E,ab,ac,ad,ae,af,ag,g,F,l,ah,G,ai int32
var aj,ak,n,al,am,H,an,ao,q,ap,aq,ar,as,c,I,at int32
var J,K,au,av,aw,L,ax,ay,az,aA,N,O int32
var aB int64
_,_,_=as,au,ay
r= *_i32(a,uint32(l0)+4)
if r==0{goto f
}
P= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(P)+68)
k=Q+l1*28
s=int32(*_u8(a,uint32(k)+24))
switch s-59{case 0,2,9,10,53,54,59,69:goto s
case 1,3,4,5,6,7,8,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,55,56,57,58,60,61,62,63,64,65,66,67,68:o=k
goto g
default:}
if s!=209{o=k
goto g
}
s:o=k-28
g:b=r
t=o
t:h=0
d=t
h:u=d+24
R=int32(*_u8(a,uint32(u)))
switch R-50{case 0,15,16,17,56,66,67,70,135:goto u
default:case 9,11,18,19,62,63,68,78,159:goto v
case 10,79,80,81,152,162:goto w
case 69,115,149:goto x
}
i:d=d-28
goto h
f:return
j:h=h+O
d=d-28
goto h
d:U= *_i32(a,uint32(b)+32)
if U!=0{goto y
}
x=d
z:y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(y)+28)
if z!=0{goto A
}
B:Z=int32(*_u8(a,uint32(b)+26))
if Z&32==0{goto e
}
j= *_i32(a,uint32(b)+16)
aa= *_i32(a,uint32(j))
E=aa-1
*_i32(a,uint32(j))=E
if E==0{goto C
}
ac= *_i32(a,uint32(j)+4)
if ac&-1008!=0{goto e
}
Fn13207(m,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e:ae=int32(*_u8(a,uint32(b)+27))
if ae&8!=0{goto D
}
E:g= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(g)+4)
if F&4194304!=0{goto F
}
if F&262144==0{goto c
}
n= *_i32(a,uint32(g)+8)
al=int32(*_u8(a,uint32(n)+4))
if al&64!=0{q=g
goto k
}
am= *_i32(a,uint32(n))
H=am-1
*_i32(a,uint32(n))=H
if H!=0{q=g
goto k
}
Fn11415(m,n)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+12)
q=ao
k:Fn13573(m,q)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:aq= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=aq
ar=int32(*_u8(a,uint32(b)+26))
if ar&4!=0{goto G
}
*(*int32)(unsafe.Add(a,_consts[86]))=b
b:N= *_i32(a,uint32(l0)+4)
if N!=0{b=N
t=x
goto t
}
goto f
x:if h==0{goto d
}
goto i
l: *_i32(a,uint32(b)+28)=v
goto d
u:if h!=0{goto i
}
S=int32(*_u8(a,uint32(d+26)))
if S==1{goto d
}
T= *_i32(a,uint32(d+8))
v=T
goto l
v:if h!=0{O= -1
goto j
}
v=0
goto l
w:O=1
goto j
y:f=u
e=0
m:w=int32(*_u8(a,uint32(f)))
switch w-59{case 0,2,9,10,53,54,59,69:goto n
case 1,70,71,72:goto o
case 3,4,5,6,7,8,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,55,56,57,58,60,61,62,63,64,65,66,67,68:p=e
goto p
default:}
switch w-202{case 0,10:goto o
default:p=e
case 7:goto n
}
p:f=f-28
e=p
goto m
H:x=f-52
goto z
o:p=e+1
goto p
n:if e==0{goto H
}
f=f-28
e=e-1
goto m
A:i=y+48
A=z
I:V=int32(*_u8(a,uint32(i+9)))
if V==0{goto q
}
B= *_i32(a,uint32(i))
W= *_i32(a,uint32(B))
C=W-1
*_i32(a,uint32(B))=C
if C!=0{goto q
}
X= *_i32(a,uint32(i))
Fn13802(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q:D=A-1
if D!=0{i=i+16
A=D
goto I
}
goto B
a:return
C:Fn13596(m,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
D:af= *_i32(a,uint32(b)+44)
Fn12107(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto E
F:l=g-48
ah= *_i32(a,uint32(l))
G=ah-1
*_i32(a,uint32(l))=G
if G==0{goto J
}
aj= *_i32(a,uint32(g-44))
if aj&-1008!=0{goto c
}
Fn13207(m,l)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
J:Fn13596(m,l)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
G:as=28089384
c= *(*int32)(unsafe.Add(a,_consts[87]))
I= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[87]))=I
aB= *_i64(a,uint32(I))
*(*int64)(unsafe.Add(a,_consts[86]))=aB
at= *_i32(a,uint32(c)+4)
J=at-c
if J==16384{goto K
}
L= *(*int32)(unsafe.Add(a,_consts[88]))
if 31<uint32(L){goto r
}
ax= *(*int32)(unsafe.Add(a,_consts[89]))
if J!=ax{goto r
}
ay=28090640
az= *(*int32)(unsafe.Add(a,_consts[90]))
*_i32(a,uint32(c)+8)=az
*(*int32)(unsafe.Add(a,_consts[88]))=L+1
*(*int32)(unsafe.Add(a,_consts[90]))=c
goto b
K:K= *(*int32)(unsafe.Add(a,_consts[91]))
if uint32(K)<=31{goto L
}
Fn11415(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
L:au=28090648
av= *(*int32)(unsafe.Add(a,_consts[92]))
*_i32(a,uint32(c)+8)=av
*(*int32)(unsafe.Add(a,_consts[91]))=K+1
*(*int32)(unsafe.Add(a,_consts[92]))=c
goto b
r:Fn11415(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
goto b
}
func Fn13321(m*base.Module,l0 int32,l1 int32){a:=m.M
var aw,ax,ay,e,q,az,t,aA,f,g,aB,D,aC,aD,E,F int32
var o,aE,u,v,aF,r,c,G,H,aG,I,h,w,J,K,aH int32
var aI,L,N,O,i,aJ,P,Q,R,aK,S,T,U,V,aL,aM int32
var aN,aO,x,j,y,aP,b,aQ,W,aR,X,aS,aT,Y,Z,aa int32
var ab,z,k,ac,aU,ad,aV,ae,aW,aX,aY,aZ,af,ag,p,a0 int32
var A,B,a1,s,d,ah,ai,a2,aj,l,C,ak,al,a3,a4,am int32
var an,ao,n,a5,ap,aq,ar,a6,as,at,au,av,a7,a8,a9,ba int32
var bb,bc int64
aw=m.G0
ax=m.G4
if aw-ax<65536{goto l
}
ay=m.G0
e=ay-16
m.G0=e
q= *_i32(a,uint32(l0)+20)
az=int32(*_u8(a,uint32(l0)+8))
if az&4!=0{goto m
}
if q==0{goto a
}
x=q
g:j=x-1
y=j<<5
aP= *_i32(a,uint32(l0)+16)
b=y+aP
aQ=int32(*_u8(a,uint32(b)+8))
if aQ==0{goto n
}
W=m.T0[l1].(func(*base.Module,int32)int32)(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if W&1==0{goto e
}
X= *_i32(a,uint32(l0)+16)
aS= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(b)+16)
Y= *_i32(a,uint32(X+(aS|aT)<<2))
if y!=Y{goto o
}
z=0
p:k= *_i32(a,uint32(b)+24)
if k!=0{goto q
}
r:ae= *_i32(a,uint32(b)+12)
if z!=0{goto s
}
aW= *_i32(a,uint32(l0)+16)
aX= *_i32(a,uint32(l0)+12)
aY= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aW+(aX|aY)<<2))=ae
t:aZ= *_i32(a,uint32(l0)+24)
af=1
*_i32(a,uint32(l0)+24)=aZ-af
ag= *_i32(a,uint32(l0)+20)
p=ag-af
if p!=j&134217727{goto c
}
*_i32(a,uint32(l0)+20)=p
if p==0{d=p
goto h
}
a0= *_i32(a,uint32(l0)+16)
A=a0+ag<<5-56
B=p
u:a1=int32(*_u8(a,uint32(A)))
if a1!=0{d=B
goto h
}
s=B-1
*_i32(a,uint32(l0)+20)=s
if s!=0{A=A-32
B=s
goto u
}
d=s
h:ah= *_i32(a,uint32(l0)+32)
if uint32(ah)<uint32(d){goto v
}
ai=d
w: *_i32(a,uint32(l0)+32)=ai
a2=int32(*_u8(a,uint32(l0)+10))
if a2==0{goto c
}
aj= *(*int32)(unsafe.Add(a,_consts[59]))
if aj==0{goto c
}
l= *(*int32)(unsafe.Add(a,_consts[60]))
C=12
ak=aj*C
al=ak-C
a3=base.I32_div_u_s(al,C)
if a3&1==0{goto x
}
ao=l
y:if uint32(al)<12{goto c
}
n=ao
z:a5= *_i32(a,uint32(n))
if l0==a5{goto A
}
B:a6= *_i32(a,uint32(n+12))
if l0==a6{goto C
}
D:av=n+24
if av!=l+ak{n=av
goto z
}
c:a7= *_i32(a,uint32(l0)+48)
if a7!=0{goto E
}
*_i32(a,uint32(b)+8)=0
e:if j==0{goto a
}
if W&2==0{x=j
goto g
}
a:m.G0=e+16
return
l:base.Wasm_trap_unreachable()
for{}
F:t=q
i:aA= *_i32(a,uint32(l0)+16)
f=t-1
g=aA+f<<4
aB=int32(*_u8(a,uint32(g)+8))
if aB==0{goto G
}
D=m.T0[l1].(func(*base.Module,int32)int32)(m,g)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if D&1==0{goto j
}
aD= *_i32(a,uint32(l0)+24)
E=1
*_i32(a,uint32(l0)+24)=aD-E
F= *_i32(a,uint32(l0)+20)
o=F-E
if o!=f&134217727{goto d
}
*_i32(a,uint32(l0)+20)=o
if o==0{c=o
goto k
}
aE= *_i32(a,uint32(l0)+16)
u=aE+F<<4-24
v=o
H:aF=int32(*_u8(a,uint32(u)))
if aF!=0{c=v
goto k
}
r=v-1
*_i32(a,uint32(l0)+20)=r
if r!=0{u=u-16
v=r
goto H
}
c=r
k:G= *_i32(a,uint32(l0)+32)
if uint32(G)<uint32(c){goto I
}
H=c
J: *_i32(a,uint32(l0)+32)=H
aG=int32(*_u8(a,uint32(l0)+10))
if aG==0{goto d
}
I= *(*int32)(unsafe.Add(a,_consts[59]))
if I==0{goto d
}
h= *(*int32)(unsafe.Add(a,_consts[60]))
w=12
J=I*w
K=J-w
aH=base.I32_div_u_s(K,w)
if aH&1==0{goto K
}
O=h
L:if uint32(K)<12{goto d
}
i=O
M:aJ= *_i32(a,uint32(i))
if l0==aJ{goto N
}
O:aK= *_i32(a,uint32(i+12))
if l0==aK{goto P
}
Q:V=i+24
if V!=h+J{i=V
goto M
}
d:aL= *_i32(a,uint32(l0)+48)
if aL!=0{goto R
}
*_i32(a,uint32(g)+8)=0
j:if f==0{goto a
}
if D&2==0{t=f
goto i
}
goto a
m:if q==0{goto a
}
goto F
G:if f==0{goto a
}
t=f
goto i
b:return
I:H=G
goto J
K:aI= *_i32(a,uint32(h))
if l0==aI{goto S
}
T:O=h+12
goto L
S:L= *_i32(a,uint32(h)+4)
if uint32(L)<uint32(c){goto U
}
N=c
V: *_i32(a,uint32(h)+4)=N
goto T
U:N=L
goto V
N:P=i+4
Q= *_i32(a,uint32(P))
if uint32(Q)<uint32(c){goto W
}
R=c
X: *_i32(a,uint32(P))=R
goto O
W:R=Q
goto X
P:S=i+16
T= *_i32(a,uint32(S))
if uint32(T)<uint32(c){goto Y
}
U=c
Z: *_i32(a,uint32(S))=U
goto Q
Y:U=T
goto Z
R:bb= *_i64(a,uint32(g))
aM= *_i32(a,uint32(g)+8)
*_i32(a,uint32(e)+8)=aM
*_i64(a,uint32(e))=bb
*_i32(a,uint32(g)+8)=0
aN= *_i32(a,uint32(l0)+48)
m.T0[aN].(func(*base.Module,int32))(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
goto j
n:if j==0{goto a
}
x=j
goto g
o:Z=Y
aa:aa=Z+X
ab= *_i32(a,uint32(aa)+12)
if ab!=y{Z=ab
goto aa
}
z=aa
goto p
q:ac= *_i32(a,uint32(k)+4)
if ac&64!=0{goto f
}
aU= *_i32(a,uint32(k))
ad=aU-1
*_i32(a,uint32(k))=ad
if ad!=0{goto f
}
if ac&128!=0{goto ab
}
Fn11415(m,k)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
f: *_i32(a,uint32(b)+24)=0
goto r
ab:Fn38023(m,k)
a=m.M
goto f
s: *_i32(a,uint32(z)+12)=ae
goto t
v:ai=ah
goto w
x:a4= *_i32(a,uint32(l))
if l0==a4{goto ac
}
ad:ao=l+12
goto y
ac:am= *_i32(a,uint32(l)+4)
if uint32(am)<uint32(d){goto ae
}
an=d
af: *_i32(a,uint32(l)+4)=an
goto ad
ae:an=am
goto af
A:ap=n+4
aq= *_i32(a,uint32(ap))
if uint32(aq)<uint32(d){goto ag
}
ar=d
ah: *_i32(a,uint32(ap))=ar
goto B
ag:ar=aq
goto ah
C:as=n+16
at= *_i32(a,uint32(as))
if uint32(at)<uint32(d){goto ai
}
au=d
aj: *_i32(a,uint32(as))=au
goto D
ai:au=at
goto aj
E:bc= *_i64(a,uint32(b))
a8= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e)+8)=a8
*_i64(a,uint32(e))=bc
*_i32(a,uint32(b)+8)=0
a9= *_i32(a,uint32(l0)+48)
m.T0[a9].(func(*base.Module,int32))(m,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
goto e
goto e
}
func Fn14619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,x,b,k,g,y,z,d,l,n,A,B,C,D,E,F int32
var o,G,H,p,q,I,J,r,K,L,s,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,t,u,aa,h,i,j,ab,ac int32
var f,ad,ae,v,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,w,aF int32
var aG,aH,aI,aJ,aK,c int32
var aL,aM,aN int64
e=0
x=m.G0
b=x-832
m.G0=b
k=b+576
g=256
base.MemoryFill(m,k,e,g)
base.MemoryFill(m,b+320,e,g)
Fn14620(m,l2,k,g)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if l1!=0{goto d
}
e:if l1!=0{goto f
}
d=l2
g:switch l3-546{case 0,11,66,78,79,105,106:goto h
default:c=e
case 3,61,62,96,107:goto i
case 10,17,20,21,45,46,47,48,49,54,64,67,91,111,113:goto j
case 12,13,14:goto k
case 15,69,108:goto l
case 16,70:goto m
case 18:goto n
case 22,31,33,65,95,98:goto o
case 23,24:goto p
case 27,28,29,84,86,87,88:goto q
case 37,63,94,99,101:goto r
case 53:goto s
case 55:goto t
case 56,57,75:goto u
case 71,81,82:goto v
case 72,90:goto w
case 73:goto x
case 74,85:goto y
case 83:goto z
case 89:goto A
case 92:goto B
case 93:goto C
case 100:goto D
}
b:m.G0=b+832
return c
a:return 0
d:Fn14620(m,l1,b+320,256)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto e
f:d=l1
goto g
C:aH= *_i32(a,uint32(l2)+32)
aI= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+308)=aI
*_i32(a,uint32(b)+304)=aH
aJ=Fn14780(m,l0,d,639,l4,b+304)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=aJ
goto b
m:w= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(b)+292)=w
*_i32(a,uint32(b)+288)=w
aF=Fn14780(m,l0,d,l3,l4,b+288)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
c=aF
goto b
t:aC= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+272)=aC
*_i32(a,uint32(b)+276)=b+576
aD=Fn14780(m,l0,d,601,l4,b+272)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c=aD
goto b
u:az= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+256)=az
aA=Fn14780(m,l0,d,l3,l4,b+256)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=aA
goto b
h: *_i32(a,uint32(b)+240)=b+576
ax=Fn14780(m,l0,d,l3,l4,b+240)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=ax
goto b
v: *_i32(a,uint32(b)+228)=b+576
*_i32(a,uint32(b)+224)=b+320
av=Fn14780(m,l0,d,l3,l4,b+224)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=av
goto b
o: *_i32(a,uint32(b)+208)=b+320
at=Fn14780(m,l0,d,l3,l4,b+208)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=at
goto b
j:ar=Fn14780(m,l0,d,l3,l4,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=ar
goto b
D:an= *_i32(a,uint32(l2)+32)
ao= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+196)=ao
*_i32(a,uint32(b)+192)=an
ap=Fn14780(m,l0,l2,646,l4,b+192)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=ap
goto b
r:ak= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(b)+176)=ak
al=Fn14780(m,l0,l2,l3,l4,b+176)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=al
goto b
B:ah= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+164)=ah
*_i32(a,uint32(b)+160)=b+576
ai=Fn14780(m,l0,l2,638,l4,b+160)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=ai
goto b
p:t= *_i32(a,uint32(l0)+68)
u= *_i32(a,uint32(t)+40)
aa= *_i32(a,uint32(t)+36)
if u!=0{goto E
}
h=aa
F:i=0
if base.I32_popcnt(h)!=1{f=i
goto c
}
j=base.I32_ctz(h)
if 18<uint32(j){f=i
goto c
}
if int32(base.Ui32(int32(401407))>>(uint(j)%32))&1==0{f=i
goto c
}
ab= *_i32(a,uint32(j<<2)+uint32(_consts[93]))
ac= *_i32(a,uint32(ab)+16)
f=ac
c:if f!=0{goto G
}
ad=Fn14774(m,507)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
v=ad
H: *_i32(a,uint32(b)+148)=v
*_i32(a,uint32(b)+144)=b+576
af=Fn14780(m,l0,l2,l3,l4,b+144)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=af
goto b
l: *_i32(a,uint32(b)+128)=b+576
Y=Fn14780(m,l0,l2,l3,l4,b+128)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
goto b
z:W=Fn14780(m,l0,l2,629,l4,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=W
goto b
k:aN= *_i64(a,uint32(l5))
*_i64(a,uint32(b)+112)=aN
U=Fn14781(m,l0,l3,l4,b+112)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=U
goto b
x:aM= *_i64(a,uint32(l5))
R= *_i32(a,uint32(l5)+8)
*_i32(a,uint32(b)+104)=R
*_i64(a,uint32(b)+96)=aM
S=Fn14781(m,l0,619,l4,b+96)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c=S
goto b
y:aL= *_i64(a,uint32(l5))
*_i64(a,uint32(b)+80)=aL
P=Fn14781(m,l0,l3,l4,b+80)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=P
goto b
w:s= *_i32(a,uint32(l5))
if s==0{c=e
goto b
}
*_i32(a,uint32(b)+64)=s
N=Fn14781(m,l0,l3,l4,b- -64)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=N
goto b
s:r= *_i32(a,uint32(l5))
if r==0{c=e
goto b
}
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+48)=b+576
K=Fn14780(m,l0,l2,599,l4,b+48)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c=K
goto b
i:p= *_i32(a,uint32(l5))
if p!=0{goto I
}
q=9260975
J: *_i32(a,uint32(b)+32)=q
I=Fn14781(m,l0,l3,l4,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c=I
goto b
q:o= *_i32(a,uint32(l5))
if o==0{c=e
goto b
}
*_i32(a,uint32(b)+16)=o
G=Fn14778(m,l0,l3,l4,b+16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=G
goto b
A:E=Fn14778(m,l0,635,l4,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=E
goto b
n:l= *_i32(a,uint32(l0)+416)
if 3<=uint32(l-1){goto K
}
n=l+512
L:A=Fn14774(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=b+320
C=Fn14780(m,l0,l1,564,l4,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
c=C
goto b
K:n=516
goto L
I:q=p
goto J
E:h=u
goto F
G:v=f
goto H
}
func Fn14648(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var hm,hn,ho,b,hp,hq,i,hr,hs,ht,hu,hv,aR,hw,hx,hy int32
var hz,aS,hA,hB,hC,hD,aT,hE,hF,hG,hH,aU,hI,hJ,hK,hL int32
var aV,hM,hN,hO,hP,aW,g,aX,hQ,hR,t,hS,aY,hT,u,n int32
var hU,hV,o,aZ,a0,hW,a1,hX,hY,hZ,h0,h1,f,j,h2,h3 int32
var h4,h5,h6,a2,h7,h8,h9,ia,a3,ib,ic,id,ie,a4,ig,ih int32
var ii,ij,a5,ik,il,im,in,a6,io,ip,iq,ir,a7,h,c,is int32
var it,iu,iv,a8,a9,iw,ix,iy,ba,bb,bc,bd,v,be,iz,w int32
var iA,iB,bf,bg,iC,iD,bh,bi,bj,bk,iE,iF,iG,bl,bm,bn int32
var bo,x,bp,iH,y,iI,iJ,bq,br,iK,iL,bs,bt,bu,bv,iM int32
var iN,iO,bw,bx,by,bz,z,bA,iP,A,iQ,iR,bB,bC,iS,iT int32
var bD,bE,bF,bG,iU,iV,iW,bH,bI,bJ,bK,B,bL,iX,C,iY int32
var iZ,bM,bN,i0,i1,bO,bP,bQ,bR,i2,i3,i4,bS,bT,bU,bV int32
var D,bW,i5,E,i6,i7,bX,bY,i8,i9,bZ,b0,b1,b2,ja,jb int32
var jc,b3,b4,b5,b6,F,b7,jd,G,je,jf,b8,b9,jg,jh,ca int32
var cb,cc,cd,ji,jj,jk,ce,cf,cg,ch,H,ci,jl,I,jm,jn int32
var cj,ck,jo,jp,cl,cm,cn,co,jq,jr,js,cp,cq,cr,cs,J int32
var ct,jt,K,ju,jv,cu,cv,jw,jx,cw,cx,cy,cz,jy,jz,jA int32
var cA,cB,cC,cD,L,cE,jB,N,jC,jD,cF,cG,jE,jF,cH,cI int32
var cJ,cK,jG,jH,jI,cL,cM,cN,cO,O,cP,jJ,P,jK,jL,cQ int32
var cR,jM,jN,cS,cT,cU,cV,jO,jP,jQ,cW,cX,cY,cZ,Q,c0 int32
var jR,R,jS,jT,c1,c2,jU,jV,c3,c4,c5,c6,jW,jX,jY,c7 int32
var c8,c9,da,S,db,jZ,T,j0,j1,dc,dd,j2,j3,de,df,dg int32
var dh,j4,j5,j6,di,dj,dk,dl,U,dm,j7,V,j8,j9,dn,do int32
var ka,kb,dp,dq,dr,ds,kc,kd,ke,dt,du,dv,dw,W,dx,kf int32
var X,kg,kh,dy,dz,ki,kj,dA,dB,dC,dD,kk,kl,km,dE,dF int32
var dG,dH,Y,dI,kn,Z,ko,kp,dJ,dK,kq,kr,dL,dM,dN,dO int32
var ks,kt,ku,dP,dQ,dR,dS,aa,dT,kv,ab,kw,kx,dU,dV,ky int32
var kz,dW,dX,p,ac,dY,kA,kB,kC,dZ,d0,d1,d2,ad,d3,kD int32
var ae,kE,kF,d4,d5,kG,kH,d6,d7,d8,d,d9,ea,kI,kJ,kK int32
var kL,kM,eb,kN,kO,ec,ed,kP,kQ,kR,ee,ef,eg,eh,af,ei int32
var kS,ag,kT,kU,ej,ek,kV,kW,el,em,en,eo,kX,kY,kZ,ep int32
var eq,er,es,ah,et,k0,ai,k1,k2,eu,ev,k3,k4,ew,ex,ey int32
var ez,k5,k6,k7,eA,eB,eC,eD,aj,eE,k8,ak,k9,la,eF,eG int32
var lb,lc,eH,eI,eJ,eK,ld,le,lf,eL,eM,eN,eO,al,eP,lg int32
var am,lh,li,eQ,eR,lj,lk,eS,eT,eU,eV,ll,lm,ln,eW,eX int32
var eY,eZ,an,e0,lo,ao,lp,lq,e1,e2,lr,ls,e3,e4,e5,e6 int32
var lt,lu,lv,e7,e8,e9,fa,ap,fb,lw,aq,lx,ly,fc,fd,lz int32
var lA,fe,ff,fg,fh,lB,lC,lD,fi,fj,fk,fl,ar,fm,lE,as int32
var lF,lG,fn,fo,lH,lI,fp,fq,fr,fs,lJ,lK,lL,ft,fu,fv int32
var fw,at,fx,lM,au,lN,lO,fy,fz,lP,lQ,fA,fB,fC,fD,lR int32
var lS,lT,fE,fF,fG,fH,av,fI,lU,aw,lV,lW,fJ,fK,lX,lY int32
var fL,fM,fN,fO,lZ,l3,l4,fP,fQ,fR,fS,ax,fT,l5,ay,l6 int32
var l7,fU,fV,l8,l9,fW,fX,fY,fZ,ma,mb,mc,f0,f1,f2,f3 int32
var az,f4,md,aA,me,mf,f5,f6,mg,mh,f7,f8,f9,ga,mi,mj int32
var mk,gb,gc,gd,ge,aB,gf,ml,aC,mm,mn,gg,gh,mo,mp,gi int32
var gj,gk,gl,mq,mr,ms,gm,gn,gp,gq,aD,gr,mt,aE,mu,mv int32
var gs,gt,mw,mx,gu,gv,gw,gx,my,mz,mA,gy,gz,gA,gB,aF int32
var gC,mB,aG,mC,mD,gD,gE,mE,mF,gF,gG,gH,gI,mG,mH,mI int32
var gJ,gK,gL,gM,aH,gN,mJ,aI,mK,mL,gO,gP,mM,mN,gQ,gR int32
var gS,gT,mO,mP,mQ,gU,gV,gW,gX,aJ,gY,mR,aK,mS,mT,gZ int32
var g0,mU,mV,g1,g2,q,aL,g3,mW,mX,mY,g4,g5,g6,g7,aM int32
var g8,mZ,aN,m0,m1,g9,ha,m2,m3,hb,hc,hd,e,m4,k,r int32
var m5,he,hf,aO,l,m6,aP,hg,hh,m7,s,hi,aQ,hj,m8,hk int32
var hl,m9 int32
hm=m.G0
hn=m.G4
if hm-hn<65536{goto z
}
ho=m.G0
m.G0=ho-32
if l2!=0{goto A
}
B:Fn14611(m,l0,l1,l2,598)
a=m.M
hp=m.ExcPending
if hp!=0{goto c
}
g:m9=m.G0
m.G0=m9+32
return
z:base.Wasm_trap_unreachable()
for{}
C:hq=int32(*_u8(a,uint32(b)))
if hq!=35{goto D
}
E:f=b+1
j=0
h2=Fn14438(m,f)
a=m.M
if h2!=6{h=j
goto d
}
h3=int32(*_i8(a,uint32(f)))
h4=Fn14708(m,h3)
a=m.M
if h4!=0{goto i
}
h5=int32(*_i8(a,uint32(f)))
h6=Fn14713(m,h5)
a=m.M
a2=h6&255
if uint32(a2-97)<6{goto i
}
if a2!=0{h=j
goto d
}
i:h7=int32(*_i8(a,uint32(f)+1))
h8=Fn14708(m,h7)
a=m.M
if h8!=0{goto j
}
h9=int32(*_i8(a,uint32(f)+1))
ia=Fn14713(m,h9)
a=m.M
a3=ia&255
if uint32(a3-97)<6{goto j
}
if a3!=0{h=j
goto d
}
j:ib=int32(*_i8(a,uint32(f)+2))
ic=Fn14708(m,ib)
a=m.M
if ic!=0{goto k
}
id=int32(*_i8(a,uint32(f)+2))
ie=Fn14713(m,id)
a=m.M
a4=ie&255
if uint32(a4-97)<6{goto k
}
if a4!=0{h=j
goto d
}
k:ig=int32(*_i8(a,uint32(f)+3))
ih=Fn14708(m,ig)
a=m.M
if ih!=0{goto l
}
ii=int32(*_i8(a,uint32(f)+3))
ij=Fn14713(m,ii)
a=m.M
a5=ij&255
if uint32(a5-97)<6{goto l
}
if a5!=0{h=j
goto d
}
l:ik=int32(*_i8(a,uint32(f)+4))
il=Fn14708(m,ik)
a=m.M
if il!=0{goto m
}
im=int32(*_i8(a,uint32(f)+4))
in=Fn14713(m,im)
a=m.M
a6=in&255
if uint32(a6-97)<6{goto m
}
if a6!=0{h=j
goto d
}
m:io=int32(*_i8(a,uint32(f)+5))
ip=Fn14708(m,io)
a=m.M
if ip!=0{goto n
}
iq=int32(*_i8(a,uint32(f)+5))
ir=Fn14713(m,iq)
a=m.M
a7=ir&255
if uint32(a7-97)<6{goto n
}
if a7!=0{h=j
goto d
}
n:h=1
d:if h==0{goto o
}
c=b
F:is=int32(*_u8(a,uint32(c)))
if is!=35{goto G
}
iu= *_i32(a,uint32(l0)+360)
if iu==0{k=c
goto f
}
iv= *_i32(a,uint32(l0)+uint32(_consts[94]))
a8=9432355
a9=int32(*_i8(a,uint32(c)))
iw=Fn14713(m,a9)
a=m.M
ix=int32(*(*int8)(unsafe.Add(a,_consts[95])))
iy=Fn14713(m,ix)
a=m.M
if iw==iy{goto H
}
bf=c
bg=a8
I:iC=int32(*_i8(a,uint32(bf)))
iD=int32(*_i8(a,uint32(bg)))
if iD<iC{goto J
}
bh= -1
K:bi=bh
L:if bi==0{d=24025264
goto a
}
bj=9431895
bk=int32(*_i8(a,uint32(c)))
iE=Fn14713(m,bk)
a=m.M
iF=int32(*(*int8)(unsafe.Add(a,_consts[96])))
iG=Fn14713(m,iF)
a=m.M
if iE==iG{goto M
}
bq=c
br=bj
N:iK=int32(*_i8(a,uint32(bq)))
iL=int32(*_i8(a,uint32(br)))
if iL<iK{goto O
}
bs= -1
P:bt=bs
Q:if bt==0{d=24025272
goto a
}
bu=9427315
bv=int32(*_i8(a,uint32(c)))
iM=Fn14713(m,bv)
a=m.M
iN=int32(*(*int8)(unsafe.Add(a,_consts[97])))
iO=Fn14713(m,iN)
a=m.M
if iM==iO{goto R
}
bB=c
bC=bu
S:iS=int32(*_i8(a,uint32(bB)))
iT=int32(*_i8(a,uint32(bC)))
if iT<iS{goto T
}
bD= -1
U:bE=bD
V:if bE==0{d=24025280
goto a
}
bF=9431375
bG=int32(*_i8(a,uint32(c)))
iU=Fn14713(m,bG)
a=m.M
iV=int32(*(*int8)(unsafe.Add(a,_consts[98])))
iW=Fn14713(m,iV)
a=m.M
if iU==iW{goto W
}
bM=c
bN=bF
X:i0=int32(*_i8(a,uint32(bM)))
i1=int32(*_i8(a,uint32(bN)))
if i1<i0{goto Y
}
bO= -1
Z:bP=bO
aa:if bP==0{d=24025288
goto a
}
bQ=9428624
bR=int32(*_i8(a,uint32(c)))
i2=Fn14713(m,bR)
a=m.M
i3=int32(*(*int8)(unsafe.Add(a,_consts[99])))
i4=Fn14713(m,i3)
a=m.M
if i2==i4{goto ab
}
bX=c
bY=bQ
ac:i8=int32(*_i8(a,uint32(bX)))
i9=int32(*_i8(a,uint32(bY)))
if i9<i8{goto ad
}
bZ= -1
ae:b0=bZ
af:if b0==0{d=24025296
goto a
}
b1=9431887
b2=int32(*_i8(a,uint32(c)))
ja=Fn14713(m,b2)
a=m.M
jb=int32(*(*int8)(unsafe.Add(a,_consts[100])))
jc=Fn14713(m,jb)
a=m.M
if ja==jc{goto ag
}
b8=c
b9=b1
ah:jg=int32(*_i8(a,uint32(b8)))
jh=int32(*_i8(a,uint32(b9)))
if jh<jg{goto ai
}
ca= -1
aj:cb=ca
ak:if cb==0{d=24025304
goto a
}
cc=9285745
cd=int32(*_i8(a,uint32(c)))
ji=Fn14713(m,cd)
a=m.M
jj=int32(*(*int8)(unsafe.Add(a,_consts[101])))
jk=Fn14713(m,jj)
a=m.M
if ji==jk{goto al
}
cj=c
ck=cc
am:jo=int32(*_i8(a,uint32(cj)))
jp=int32(*_i8(a,uint32(ck)))
if jp<jo{goto an
}
cl= -1
ao:cm=cl
ap:if cm==0{d=24025312
goto a
}
cn=9431367
co=int32(*_i8(a,uint32(c)))
jq=Fn14713(m,co)
a=m.M
jr=int32(*(*int8)(unsafe.Add(a,_consts[102])))
js=Fn14713(m,jr)
a=m.M
if jq==js{goto aq
}
cu=c
cv=cn
ar:jw=int32(*_i8(a,uint32(cu)))
jx=int32(*_i8(a,uint32(cv)))
if jx<jw{goto as
}
cw= -1
at:cx=cw
au:if cx==0{d=24025320
goto a
}
cy=9432210
cz=int32(*_i8(a,uint32(c)))
jy=Fn14713(m,cz)
a=m.M
jz=int32(*(*int8)(unsafe.Add(a,_consts[103])))
jA=Fn14713(m,jz)
a=m.M
if jy==jA{goto av
}
cF=c
cG=cy
aw:jE=int32(*_i8(a,uint32(cF)))
jF=int32(*_i8(a,uint32(cG)))
if jF<jE{goto ax
}
cH= -1
ay:cI=cH
az:if cI==0{d=24025328
goto a
}
cJ=9428648
cK=int32(*_i8(a,uint32(c)))
jG=Fn14713(m,cK)
a=m.M
jH=int32(*(*int8)(unsafe.Add(a,_consts[104])))
jI=Fn14713(m,jH)
a=m.M
if jG==jI{goto aA
}
cQ=c
cR=cJ
aB:jM=int32(*_i8(a,uint32(cQ)))
jN=int32(*_i8(a,uint32(cR)))
if jN<jM{goto aC
}
cS= -1
aD:cT=cS
aE:if cT==0{d=24025336
goto a
}
cU=9432152
cV=int32(*_i8(a,uint32(c)))
jO=Fn14713(m,cV)
a=m.M
jP=int32(*(*int8)(unsafe.Add(a,_consts[105])))
jQ=Fn14713(m,jP)
a=m.M
if jO==jQ{goto aF
}
c1=c
c2=cU
aG:jU=int32(*_i8(a,uint32(c1)))
jV=int32(*_i8(a,uint32(c2)))
if jV<jU{goto aH
}
c3= -1
aI:c4=c3
aJ:if c4==0{d=24025344
goto a
}
c5=9285922
c6=int32(*_i8(a,uint32(c)))
jW=Fn14713(m,c6)
a=m.M
jX=int32(*(*int8)(unsafe.Add(a,_consts[106])))
jY=Fn14713(m,jX)
a=m.M
if jW==jY{goto aK
}
dc=c
dd=c5
aL:j2=int32(*_i8(a,uint32(dc)))
j3=int32(*_i8(a,uint32(dd)))
if j3<j2{goto aM
}
de= -1
aN:df=de
aO:if df==0{d=24025352
goto a
}
dg=9428640
dh=int32(*_i8(a,uint32(c)))
j4=Fn14713(m,dh)
a=m.M
j5=int32(*(*int8)(unsafe.Add(a,_consts[107])))
j6=Fn14713(m,j5)
a=m.M
if j4==j6{goto aP
}
dn=c
do=dg
aQ:ka=int32(*_i8(a,uint32(dn)))
kb=int32(*_i8(a,uint32(do)))
if kb<ka{goto aR
}
dp= -1
aS:dq=dp
aT:if dq==0{d=24025360
goto a
}
dr=9428632
ds=int32(*_i8(a,uint32(c)))
kc=Fn14713(m,ds)
a=m.M
kd=int32(*(*int8)(unsafe.Add(a,_consts[108])))
ke=Fn14713(m,kd)
a=m.M
if kc==ke{goto aU
}
dy=c
dz=dr
aV:ki=int32(*_i8(a,uint32(dy)))
kj=int32(*_i8(a,uint32(dz)))
if kj<ki{goto aW
}
dA= -1
aX:dB=dA
aY:if dB==0{d=24025368
goto a
}
dC=9285914
dD=int32(*_i8(a,uint32(c)))
kk=Fn14713(m,dD)
a=m.M
kl=int32(*(*int8)(unsafe.Add(a,_consts[109])))
km=Fn14713(m,kl)
a=m.M
if kk==km{goto aZ
}
dJ=c
dK=dC
a0:kq=int32(*_i8(a,uint32(dJ)))
kr=int32(*_i8(a,uint32(dK)))
if kr<kq{goto a1
}
dL= -1
a2:dM=dL
a3:if dM==0{d=24025376
goto a
}
dN=9285753
dO=int32(*_i8(a,uint32(c)))
ks=Fn14713(m,dO)
a=m.M
kt=int32(*(*int8)(unsafe.Add(a,_consts[110])))
ku=Fn14713(m,kt)
a=m.M
if ks==ku{goto a4
}
dU=c
dV=dN
a5:ky=int32(*_i8(a,uint32(dU)))
kz=int32(*_i8(a,uint32(dV)))
if kz<ky{goto a6
}
dW= -1
a7:dX=dW
a8:if dX==0{d=24025384
goto a
}
if iv==0{k=c
goto f
}
p=0
a9:ac= *_i32(a,uint32(p)+uint32(_consts[111]))
dY=int32(*_i8(a,uint32(c)))
kA=Fn14713(m,dY)
a=m.M
kB=int32(*_i8(a,uint32(ac)))
kC=Fn14713(m,kB)
a=m.M
if kA==kC{goto ba
}
d4=c
d5=ac
bb:kG=int32(*_i8(a,uint32(d4)))
kH=int32(*_i8(a,uint32(d5)))
if kH<kG{goto bc
}
d6= -1
bd:d7=d6
be:if d7!=0{goto bf
}
d=p+24025408
a:d9= *_i32(a,uint32(d))
if d9==0{k=c
goto f
}
ea= *_i32(a,uint32(l0)+uint32(_consts[112]))
kI= *_i32(a,uint32(l2)+24)
kJ= *_i32(a,uint32(ea))
kK= *_i32(a,uint32(kJ)+8)
m.T0[kK].(func(*base.Module,int32,int32))(m,ea,kI)
a=m.M
kL=m.ExcPending
if kL!=0{goto c
}
kM= *_i32(a,uint32(l0)+uint32(_consts[112]))
eb=Fn14437(m,kM,d9)
a=m.M
kN=m.ExcPending
if kN!=0{goto c
}
*_i32(a,uint32(l2)+24)=eb
k=eb
f:r= *_i32(a,uint32(l2)+24)
m5=int32(*_u8(a,uint32(k)))
if m5!=35{s=r
goto p
}
he=int32(*_u8(a,uint32(r)))
if he!=0{goto bg
}
bh: *_i32(a,uint32(l2)+24)=r
goto g
A:b= *_i32(a,uint32(l2)+24)
if b!=0{goto C
}
goto B
c:return
p:hi=int32(*_u8(a,uint32(s)))
if hi!=0{goto bi
}
q: *_i32(a,uint32(l2)+24)=s
goto g
h:Fn14611(m,l0,l1,l2,555)
a=m.M
m7=m.ExcPending
if m7!=0{goto c
}
goto g
o:kO= *_i32(a,uint32(l0)+uint32(_consts[94]))
ec=8811261
ed=int32(*_i8(a,uint32(b)))
kP=Fn14713(m,ed)
a=m.M
kQ=int32(*(*int8)(unsafe.Add(a,_consts[113])))
kR=Fn14713(m,kQ)
a=m.M
if kP==kR{goto bj
}
ej=b
ek=ec
bk:kV=int32(*_i8(a,uint32(ej)))
kW=int32(*_i8(a,uint32(ek)))
if kW<kV{goto bl
}
el= -1
bm:em=el
bn:if em==0{e=24025264
goto b
}
en=8765236
eo=int32(*_i8(a,uint32(b)))
kX=Fn14713(m,eo)
a=m.M
kY=int32(*(*int8)(unsafe.Add(a,_consts[114])))
kZ=Fn14713(m,kY)
a=m.M
if kX==kZ{goto bo
}
eu=b
ev=en
bp:k3=int32(*_i8(a,uint32(eu)))
k4=int32(*_i8(a,uint32(ev)))
if k4<k3{goto bq
}
ew= -1
br:ex=ew
bs:if ex==0{e=24025272
goto b
}
ey=8655095
ez=int32(*_i8(a,uint32(b)))
k5=Fn14713(m,ez)
a=m.M
k6=int32(*(*int8)(unsafe.Add(a,_consts[115])))
k7=Fn14713(m,k6)
a=m.M
if k5==k7{goto bt
}
eF=b
eG=ey
bu:lb=int32(*_i8(a,uint32(eF)))
lc=int32(*_i8(a,uint32(eG)))
if lc<lb{goto bv
}
eH= -1
bw:eI=eH
bx:if eI==0{e=24025280
goto b
}
eJ=8931322
eK=int32(*_i8(a,uint32(b)))
ld=Fn14713(m,eK)
a=m.M
le=int32(*(*int8)(unsafe.Add(a,_consts[116])))
lf=Fn14713(m,le)
a=m.M
if ld==lf{goto by
}
eQ=b
eR=eJ
bz:lj=int32(*_i8(a,uint32(eQ)))
lk=int32(*_i8(a,uint32(eR)))
if lk<lj{goto bA
}
eS= -1
bB:eT=eS
bC:if eT==0{e=24025288
goto b
}
eU=8424036
eV=int32(*_i8(a,uint32(b)))
ll=Fn14713(m,eV)
a=m.M
lm=int32(*(*int8)(unsafe.Add(a,_consts[117])))
ln=Fn14713(m,lm)
a=m.M
if ll==ln{goto bD
}
e1=b
e2=eU
bE:lr=int32(*_i8(a,uint32(e1)))
ls=int32(*_i8(a,uint32(e2)))
if ls<lr{goto bF
}
e3= -1
bG:e4=e3
bH:if e4==0{e=24025296
goto b
}
e5=8877855
e6=int32(*_i8(a,uint32(b)))
lt=Fn14713(m,e6)
a=m.M
lu=int32(*(*int8)(unsafe.Add(a,_consts[118])))
lv=Fn14713(m,lu)
a=m.M
if lt==lv{goto bI
}
fc=b
fd=e5
bJ:lz=int32(*_i8(a,uint32(fc)))
lA=int32(*_i8(a,uint32(fd)))
if lA<lz{goto bK
}
fe= -1
bL:ff=fe
bM:if ff==0{e=24025304
goto b
}
fg=8890111
fh=int32(*_i8(a,uint32(b)))
lB=Fn14713(m,fh)
a=m.M
lC=int32(*(*int8)(unsafe.Add(a,_consts[119])))
lD=Fn14713(m,lC)
a=m.M
if lB==lD{goto bN
}
fn=b
fo=fg
bO:lH=int32(*_i8(a,uint32(fn)))
lI=int32(*_i8(a,uint32(fo)))
if lI<lH{goto bP
}
fp= -1
bQ:fq=fp
bR:if fq==0{e=24025312
goto b
}
fr=8434951
fs=int32(*_i8(a,uint32(b)))
lJ=Fn14713(m,fs)
a=m.M
lK=int32(*(*int8)(unsafe.Add(a,_consts[120])))
lL=Fn14713(m,lK)
a=m.M
if lJ==lL{goto bS
}
fy=b
fz=fr
bT:lP=int32(*_i8(a,uint32(fy)))
lQ=int32(*_i8(a,uint32(fz)))
if lQ<lP{goto bU
}
fA= -1
bV:fB=fA
bW:if fB==0{e=24025320
goto b
}
fC=8711747
fD=int32(*_i8(a,uint32(b)))
lR=Fn14713(m,fD)
a=m.M
lS=int32(*(*int8)(unsafe.Add(a,_consts[121])))
lT=Fn14713(m,lS)
a=m.M
if lR==lT{goto bX
}
fJ=b
fK=fC
bY:lX=int32(*_i8(a,uint32(fJ)))
lY=int32(*_i8(a,uint32(fK)))
if lY<lX{goto bZ
}
fL= -1
b0:fM=fL
b1:if fM==0{e=24025328
goto b
}
fN=8392433
fO=int32(*_i8(a,uint32(b)))
lZ=Fn14713(m,fO)
a=m.M
l3=int32(*(*int8)(unsafe.Add(a,_consts[122])))
l4=Fn14713(m,l3)
a=m.M
if lZ==l4{goto b2
}
fU=b
fV=fN
b3:l8=int32(*_i8(a,uint32(fU)))
l9=int32(*_i8(a,uint32(fV)))
if l9<l8{goto b4
}
fW= -1
b5:fX=fW
b6:if fX==0{e=24025336
goto b
}
fY=9053246
fZ=int32(*_i8(a,uint32(b)))
ma=Fn14713(m,fZ)
a=m.M
mb=int32(*(*int8)(unsafe.Add(a,_consts[123])))
mc=Fn14713(m,mb)
a=m.M
if ma==mc{goto b7
}
f5=b
f6=fY
b8:mg=int32(*_i8(a,uint32(f5)))
mh=int32(*_i8(a,uint32(f6)))
if mh<mg{goto b9
}
f7= -1
ca:f8=f7
cb:if f8==0{e=24025344
goto b
}
f9=8880276
ga=int32(*_i8(a,uint32(b)))
mi=Fn14713(m,ga)
a=m.M
mj=int32(*(*int8)(unsafe.Add(a,_consts[124])))
mk=Fn14713(m,mj)
a=m.M
if mi==mk{goto cc
}
gg=b
gh=f9
cd:mo=int32(*_i8(a,uint32(gg)))
mp=int32(*_i8(a,uint32(gh)))
if mp<mo{goto ce
}
gi= -1
cf:gj=gi
cg:if gj==0{e=24025352
goto b
}
gk=8941865
gl=int32(*_i8(a,uint32(b)))
mq=Fn14713(m,gl)
a=m.M
mr=int32(*(*int8)(unsafe.Add(a,_consts[125])))
ms=Fn14713(m,mr)
a=m.M
if mq==ms{goto ch
}
gs=b
gt=gk
ci:mw=int32(*_i8(a,uint32(gs)))
mx=int32(*_i8(a,uint32(gt)))
if mx<mw{goto cj
}
gu= -1
ck:gv=gu
cl:if gv==0{e=24025360
goto b
}
gw=8804453
gx=int32(*_i8(a,uint32(b)))
my=Fn14713(m,gx)
a=m.M
mz=int32(*(*int8)(unsafe.Add(a,_consts[126])))
mA=Fn14713(m,mz)
a=m.M
if my==mA{goto cm
}
gD=b
gE=gw
cn:mE=int32(*_i8(a,uint32(gD)))
mF=int32(*_i8(a,uint32(gE)))
if mF<mE{goto co
}
gF= -1
cp:gG=gF
cq:if gG==0{e=24025368
goto b
}
gH=9152694
gI=int32(*_i8(a,uint32(b)))
mG=Fn14713(m,gI)
a=m.M
mH=int32(*(*int8)(unsafe.Add(a,_consts[127])))
mI=Fn14713(m,mH)
a=m.M
if mG==mI{goto cr
}
gO=b
gP=gH
cs:mM=int32(*_i8(a,uint32(gO)))
mN=int32(*_i8(a,uint32(gP)))
if mN<mM{goto ct
}
gQ= -1
cu:gR=gQ
cv:if gR==0{e=24025376
goto b
}
gS=9140939
gT=int32(*_i8(a,uint32(b)))
mO=Fn14713(m,gT)
a=m.M
mP=int32(*(*int8)(unsafe.Add(a,_consts[128])))
mQ=Fn14713(m,mP)
a=m.M
if mO==mQ{goto cw
}
gZ=b
g0=gS
cx:mU=int32(*_i8(a,uint32(gZ)))
mV=int32(*_i8(a,uint32(g0)))
if mV<mU{goto cy
}
g1= -1
cz:g2=g1
cA:if g2==0{e=24025384
goto b
}
if kO==0{goto h
}
q=0
cB:aL= *_i32(a,uint32(q)+uint32(_consts[129]))
g3=int32(*_i8(a,uint32(b)))
mW=Fn14713(m,g3)
a=m.M
mX=int32(*_i8(a,uint32(aL)))
mY=Fn14713(m,mX)
a=m.M
if mW==mY{goto cC
}
g9=b
ha=aL
cD:m2=int32(*_i8(a,uint32(g9)))
m3=int32(*_i8(a,uint32(ha)))
if m3<m2{goto cE
}
hb= -1
cF:hc=hb
cG:if hc!=0{goto cH
}
e=q+24025408
b:m4= *_i32(a,uint32(e)+4)
if m4==0{goto h
}
k=b
goto f
D:i=0
hr=Fn14438(m,b)
a=m.M
if hr!=6{g=i
goto e
}
hs=int32(*_i8(a,uint32(b)))
ht=Fn14708(m,hs)
a=m.M
if ht!=0{goto r
}
hu=int32(*_i8(a,uint32(b)))
hv=Fn14713(m,hu)
a=m.M
aR=hv&255
if uint32(aR-97)<6{goto r
}
if aR!=0{g=i
goto e
}
r:hw=int32(*_i8(a,uint32(b)+1))
hx=Fn14708(m,hw)
a=m.M
if hx!=0{goto s
}
hy=int32(*_i8(a,uint32(b)+1))
hz=Fn14713(m,hy)
a=m.M
aS=hz&255
if uint32(aS-97)<6{goto s
}
if aS!=0{g=i
goto e
}
s:hA=int32(*_i8(a,uint32(b)+2))
hB=Fn14708(m,hA)
a=m.M
if hB!=0{goto t
}
hC=int32(*_i8(a,uint32(b)+2))
hD=Fn14713(m,hC)
a=m.M
aT=hD&255
if uint32(aT-97)<6{goto t
}
if aT!=0{g=i
goto e
}
t:hE=int32(*_i8(a,uint32(b)+3))
hF=Fn14708(m,hE)
a=m.M
if hF!=0{goto u
}
hG=int32(*_i8(a,uint32(b)+3))
hH=Fn14713(m,hG)
a=m.M
aU=hH&255
if uint32(aU-97)<6{goto u
}
if aU!=0{g=i
goto e
}
u:hI=int32(*_i8(a,uint32(b)+4))
hJ=Fn14708(m,hI)
a=m.M
if hJ!=0{goto v
}
hK=int32(*_i8(a,uint32(b)+4))
hL=Fn14713(m,hK)
a=m.M
aV=hL&255
if uint32(aV-97)<6{goto v
}
if aV!=0{g=i
goto e
}
v:hM=int32(*_i8(a,uint32(b)+5))
hN=Fn14708(m,hM)
a=m.M
if hN!=0{goto w
}
hO=int32(*_i8(a,uint32(b)+5))
hP=Fn14713(m,hO)
a=m.M
aW=hP&255
if uint32(aW-97)<6{goto w
}
if aW!=0{g=i
goto e
}
w:g=1
e:if g!=0{goto cI
}
h1=int32(*_u8(a,uint32(b)))
if h1!=35{goto o
}
goto E
cI:aX= *_i32(a,uint32(l0)+uint32(_consts[112]))
hQ= *_i32(a,uint32(aX))
hR= *_i32(a,uint32(hQ))
t=0
if b==t{u=t
goto x
}
hS=int32(*_u8(a,uint32(b)))
if hS==0{u=t
goto x
}
aY=1
hT=Fn37997(m,b+aY)
a=m.M
u=hT+aY
x:n=m.T0[hR].(func(*base.Module,int32,int32)int32)(m,aX,u+2)
a=m.M
hU=m.ExcPending
if hU!=0{goto c
}
hV=35
*_u8(a,uint32(n))=uint8(hV)
o=0
cJ:aZ=1
a0=int32(*_u8(a,uint32(b+o)))
*_u8(a,uint32(o+n+aZ))=uint8(a0)
if a0!=0{o=o+aZ
goto cJ
}
Fn14611(m,l0,l1,l2,554)
a=m.M
hW=m.ExcPending
if hW!=0{goto c
}
a1= *_i32(a,uint32(l0)+uint32(_consts[112]))
hX= *_i32(a,uint32(l2)+24)
hY= *_i32(a,uint32(a1))
hZ= *_i32(a,uint32(hY)+8)
m.T0[hZ].(func(*base.Module,int32,int32))(m,a1,hX)
a=m.M
h0=m.ExcPending
if h0!=0{goto c
}
*_i32(a,uint32(l2)+24)=n
c=n
goto F
G:it= *_i32(a,uint32(l2)+24)
s=it
goto p
H:ba=c
bb=a8
bc=a9
cK:if bc&255==0{goto cL
}
bd=1
v=ba+bd
be=int32(*_i8(a,uint32(v)))
iz=Fn14713(m,be)
a=m.M
w=bb+bd
iA=int32(*_i8(a,uint32(w)))
iB=Fn14713(m,iA)
a=m.M
if iz==iB{ba=v
bb=w
bc=be
goto cK
}
bf=v
bg=w
goto I
cL:bi=0
goto L
J:bh=1
goto K
M:bl=c
bm=bj
bn=bk
cM:if bn&255==0{goto cN
}
bo=1
x=bl+bo
bp=int32(*_i8(a,uint32(x)))
iH=Fn14713(m,bp)
a=m.M
y=bm+bo
iI=int32(*_i8(a,uint32(y)))
iJ=Fn14713(m,iI)
a=m.M
if iH==iJ{bl=x
bm=y
bn=bp
goto cM
}
bq=x
br=y
goto N
cN:bt=0
goto Q
O:bs=1
goto P
R:bw=c
bx=bu
by=bv
cO:if by&255==0{goto cP
}
bz=1
z=bw+bz
bA=int32(*_i8(a,uint32(z)))
iP=Fn14713(m,bA)
a=m.M
A=bx+bz
iQ=int32(*_i8(a,uint32(A)))
iR=Fn14713(m,iQ)
a=m.M
if iP==iR{bw=z
bx=A
by=bA
goto cO
}
bB=z
bC=A
goto S
cP:bE=0
goto V
T:bD=1
goto U
W:bH=c
bI=bF
bJ=bG
cQ:if bJ&255==0{goto cR
}
bK=1
B=bH+bK
bL=int32(*_i8(a,uint32(B)))
iX=Fn14713(m,bL)
a=m.M
C=bI+bK
iY=int32(*_i8(a,uint32(C)))
iZ=Fn14713(m,iY)
a=m.M
if iX==iZ{bH=B
bI=C
bJ=bL
goto cQ
}
bM=B
bN=C
goto X
cR:bP=0
goto aa
Y:bO=1
goto Z
ab:bS=c
bT=bQ
bU=bR
cS:if bU&255==0{goto cT
}
bV=1
D=bS+bV
bW=int32(*_i8(a,uint32(D)))
i5=Fn14713(m,bW)
a=m.M
E=bT+bV
i6=int32(*_i8(a,uint32(E)))
i7=Fn14713(m,i6)
a=m.M
if i5==i7{bS=D
bT=E
bU=bW
goto cS
}
bX=D
bY=E
goto ac
cT:b0=0
goto af
ad:bZ=1
goto ae
ag:b3=c
b4=b1
b5=b2
cU:if b5&255==0{goto cV
}
b6=1
F=b3+b6
b7=int32(*_i8(a,uint32(F)))
jd=Fn14713(m,b7)
a=m.M
G=b4+b6
je=int32(*_i8(a,uint32(G)))
jf=Fn14713(m,je)
a=m.M
if jd==jf{b3=F
b4=G
b5=b7
goto cU
}
b8=F
b9=G
goto ah
cV:cb=0
goto ak
ai:ca=1
goto aj
al:ce=c
cf=cc
cg=cd
cW:if cg&255==0{goto cX
}
ch=1
H=ce+ch
ci=int32(*_i8(a,uint32(H)))
jl=Fn14713(m,ci)
a=m.M
I=cf+ch
jm=int32(*_i8(a,uint32(I)))
jn=Fn14713(m,jm)
a=m.M
if jl==jn{ce=H
cf=I
cg=ci
goto cW
}
cj=H
ck=I
goto am
cX:cm=0
goto ap
an:cl=1
goto ao
aq:cp=c
cq=cn
cr=co
cY:if cr&255==0{goto cZ
}
cs=1
J=cp+cs
ct=int32(*_i8(a,uint32(J)))
jt=Fn14713(m,ct)
a=m.M
K=cq+cs
ju=int32(*_i8(a,uint32(K)))
jv=Fn14713(m,ju)
a=m.M
if jt==jv{cp=J
cq=K
cr=ct
goto cY
}
cu=J
cv=K
goto ar
cZ:cx=0
goto au
as:cw=1
goto at
av:cA=c
cB=cy
cC=cz
c0:if cC&255==0{goto c1
}
cD=1
L=cA+cD
cE=int32(*_i8(a,uint32(L)))
jB=Fn14713(m,cE)
a=m.M
N=cB+cD
jC=int32(*_i8(a,uint32(N)))
jD=Fn14713(m,jC)
a=m.M
if jB==jD{cA=L
cB=N
cC=cE
goto c0
}
cF=L
cG=N
goto aw
c1:cI=0
goto az
ax:cH=1
goto ay
aA:cL=c
cM=cJ
cN=cK
c2:if cN&255==0{goto c3
}
cO=1
O=cL+cO
cP=int32(*_i8(a,uint32(O)))
jJ=Fn14713(m,cP)
a=m.M
P=cM+cO
jK=int32(*_i8(a,uint32(P)))
jL=Fn14713(m,jK)
a=m.M
if jJ==jL{cL=O
cM=P
cN=cP
goto c2
}
cQ=O
cR=P
goto aB
c3:cT=0
goto aE
aC:cS=1
goto aD
aF:cW=c
cX=cU
cY=cV
c4:if cY&255==0{goto c5
}
cZ=1
Q=cW+cZ
c0=int32(*_i8(a,uint32(Q)))
jR=Fn14713(m,c0)
a=m.M
R=cX+cZ
jS=int32(*_i8(a,uint32(R)))
jT=Fn14713(m,jS)
a=m.M
if jR==jT{cW=Q
cX=R
cY=c0
goto c4
}
c1=Q
c2=R
goto aG
c5:c4=0
goto aJ
aH:c3=1
goto aI
aK:c7=c
c8=c5
c9=c6
c6:if c9&255==0{goto c7
}
da=1
S=c7+da
db=int32(*_i8(a,uint32(S)))
jZ=Fn14713(m,db)
a=m.M
T=c8+da
j0=int32(*_i8(a,uint32(T)))
j1=Fn14713(m,j0)
a=m.M
if jZ==j1{c7=S
c8=T
c9=db
goto c6
}
dc=S
dd=T
goto aL
c7:df=0
goto aO
aM:de=1
goto aN
aP:di=c
dj=dg
dk=dh
c8:if dk&255==0{goto c9
}
dl=1
U=di+dl
dm=int32(*_i8(a,uint32(U)))
j7=Fn14713(m,dm)
a=m.M
V=dj+dl
j8=int32(*_i8(a,uint32(V)))
j9=Fn14713(m,j8)
a=m.M
if j7==j9{di=U
dj=V
dk=dm
goto c8
}
dn=U
do=V
goto aQ
c9:dq=0
goto aT
aR:dp=1
goto aS
aU:dt=c
du=dr
dv=ds
da:if dv&255==0{goto db
}
dw=1
W=dt+dw
dx=int32(*_i8(a,uint32(W)))
kf=Fn14713(m,dx)
a=m.M
X=du+dw
kg=int32(*_i8(a,uint32(X)))
kh=Fn14713(m,kg)
a=m.M
if kf==kh{dt=W
du=X
dv=dx
goto da
}
dy=W
dz=X
goto aV
db:dB=0
goto aY
aW:dA=1
goto aX
aZ:dE=c
dF=dC
dG=dD
dc:if dG&255==0{goto dd
}
dH=1
Y=dE+dH
dI=int32(*_i8(a,uint32(Y)))
kn=Fn14713(m,dI)
a=m.M
Z=dF+dH
ko=int32(*_i8(a,uint32(Z)))
kp=Fn14713(m,ko)
a=m.M
if kn==kp{dE=Y
dF=Z
dG=dI
goto dc
}
dJ=Y
dK=Z
goto a0
dd:dM=0
goto a3
a1:dL=1
goto a2
a4:dP=c
dQ=dN
dR=dO
de:if dR&255==0{goto df
}
dS=1
aa=dP+dS
dT=int32(*_i8(a,uint32(aa)))
kv=Fn14713(m,dT)
a=m.M
ab=dQ+dS
kw=int32(*_i8(a,uint32(ab)))
kx=Fn14713(m,kw)
a=m.M
if kv==kx{dP=aa
dQ=ab
dR=dT
goto de
}
dU=aa
dV=ab
goto a5
df:dX=0
goto a8
a6:dW=1
goto a7
ba:dZ=c
d0=ac
d1=dY
dg:if d1&255==0{goto dh
}
d2=1
ad=dZ+d2
d3=int32(*_i8(a,uint32(ad)))
kD=Fn14713(m,d3)
a=m.M
ae=d0+d2
kE=int32(*_i8(a,uint32(ae)))
kF=Fn14713(m,kE)
a=m.M
if kD==kF{dZ=ad
d0=ae
d1=d3
goto dg
}
d4=ad
d5=ae
goto bb
dh:d7=0
goto be
bc:d6=1
goto bd
bf:d8=p+8
if d8!=1056{p=d8
goto a9
}
k=c
goto f
bj:ee=b
ef=ec
eg=ed
di:if eg&255==0{goto dj
}
eh=1
af=ee+eh
ei=int32(*_i8(a,uint32(af)))
kS=Fn14713(m,ei)
a=m.M
ag=ef+eh
kT=int32(*_i8(a,uint32(ag)))
kU=Fn14713(m,kT)
a=m.M
if kS==kU{ee=af
ef=ag
eg=ei
goto di
}
ej=af
ek=ag
goto bk
dj:em=0
goto bn
bl:el=1
goto bm
bo:ep=b
eq=en
er=eo
dk:if er&255==0{goto dl
}
es=1
ah=ep+es
et=int32(*_i8(a,uint32(ah)))
k0=Fn14713(m,et)
a=m.M
ai=eq+es
k1=int32(*_i8(a,uint32(ai)))
k2=Fn14713(m,k1)
a=m.M
if k0==k2{ep=ah
eq=ai
er=et
goto dk
}
eu=ah
ev=ai
goto bp
dl:ex=0
goto bs
bq:ew=1
goto br
bt:eA=b
eB=ey
eC=ez
dm:if eC&255==0{goto dn
}
eD=1
aj=eA+eD
eE=int32(*_i8(a,uint32(aj)))
k8=Fn14713(m,eE)
a=m.M
ak=eB+eD
k9=int32(*_i8(a,uint32(ak)))
la=Fn14713(m,k9)
a=m.M
if k8==la{eA=aj
eB=ak
eC=eE
goto dm
}
eF=aj
eG=ak
goto bu
dn:eI=0
goto bx
bv:eH=1
goto bw
by:eL=b
eM=eJ
eN=eK
do:if eN&255==0{goto dp
}
eO=1
al=eL+eO
eP=int32(*_i8(a,uint32(al)))
lg=Fn14713(m,eP)
a=m.M
am=eM+eO
lh=int32(*_i8(a,uint32(am)))
li=Fn14713(m,lh)
a=m.M
if lg==li{eL=al
eM=am
eN=eP
goto do
}
eQ=al
eR=am
goto bz
dp:eT=0
goto bC
bA:eS=1
goto bB
bD:eW=b
eX=eU
eY=eV
dq:if eY&255==0{goto dr
}
eZ=1
an=eW+eZ
e0=int32(*_i8(a,uint32(an)))
lo=Fn14713(m,e0)
a=m.M
ao=eX+eZ
lp=int32(*_i8(a,uint32(ao)))
lq=Fn14713(m,lp)
a=m.M
if lo==lq{eW=an
eX=ao
eY=e0
goto dq
}
e1=an
e2=ao
goto bE
dr:e4=0
goto bH
bF:e3=1
goto bG
bI:e7=b
e8=e5
e9=e6
ds:if e9&255==0{goto dt
}
fa=1
ap=e7+fa
fb=int32(*_i8(a,uint32(ap)))
lw=Fn14713(m,fb)
a=m.M
aq=e8+fa
lx=int32(*_i8(a,uint32(aq)))
ly=Fn14713(m,lx)
a=m.M
if lw==ly{e7=ap
e8=aq
e9=fb
goto ds
}
fc=ap
fd=aq
goto bJ
dt:ff=0
goto bM
bK:fe=1
goto bL
bN:fi=b
fj=fg
fk=fh
du:if fk&255==0{goto dv
}
fl=1
ar=fi+fl
fm=int32(*_i8(a,uint32(ar)))
lE=Fn14713(m,fm)
a=m.M
as=fj+fl
lF=int32(*_i8(a,uint32(as)))
lG=Fn14713(m,lF)
a=m.M
if lE==lG{fi=ar
fj=as
fk=fm
goto du
}
fn=ar
fo=as
goto bO
dv:fq=0
goto bR
bP:fp=1
goto bQ
bS:ft=b
fu=fr
fv=fs
dw:if fv&255==0{goto dx
}
fw=1
at=ft+fw
fx=int32(*_i8(a,uint32(at)))
lM=Fn14713(m,fx)
a=m.M
au=fu+fw
lN=int32(*_i8(a,uint32(au)))
lO=Fn14713(m,lN)
a=m.M
if lM==lO{ft=at
fu=au
fv=fx
goto dw
}
fy=at
fz=au
goto bT
dx:fB=0
goto bW
bU:fA=1
goto bV
bX:fE=b
fF=fC
fG=fD
dy:if fG&255==0{goto dz
}
fH=1
av=fE+fH
fI=int32(*_i8(a,uint32(av)))
lU=Fn14713(m,fI)
a=m.M
aw=fF+fH
lV=int32(*_i8(a,uint32(aw)))
lW=Fn14713(m,lV)
a=m.M
if lU==lW{fE=av
fF=aw
fG=fI
goto dy
}
fJ=av
fK=aw
goto bY
dz:fM=0
goto b1
bZ:fL=1
goto b0
b2:fP=b
fQ=fN
fR=fO
dA:if fR&255==0{goto dB
}
fS=1
ax=fP+fS
fT=int32(*_i8(a,uint32(ax)))
l5=Fn14713(m,fT)
a=m.M
ay=fQ+fS
l6=int32(*_i8(a,uint32(ay)))
l7=Fn14713(m,l6)
a=m.M
if l5==l7{fP=ax
fQ=ay
fR=fT
goto dA
}
fU=ax
fV=ay
goto b3
dB:fX=0
goto b6
b4:fW=1
goto b5
b7:f0=b
f1=fY
f2=fZ
dC:if f2&255==0{goto dD
}
f3=1
az=f0+f3
f4=int32(*_i8(a,uint32(az)))
md=Fn14713(m,f4)
a=m.M
aA=f1+f3
me=int32(*_i8(a,uint32(aA)))
mf=Fn14713(m,me)
a=m.M
if md==mf{f0=az
f1=aA
f2=f4
goto dC
}
f5=az
f6=aA
goto b8
dD:f8=0
goto cb
b9:f7=1
goto ca
cc:gb=b
gc=f9
gd=ga
dE:if gd&255==0{goto dF
}
ge=1
aB=gb+ge
gf=int32(*_i8(a,uint32(aB)))
ml=Fn14713(m,gf)
a=m.M
aC=gc+ge
mm=int32(*_i8(a,uint32(aC)))
mn=Fn14713(m,mm)
a=m.M
if ml==mn{gb=aB
gc=aC
gd=gf
goto dE
}
gg=aB
gh=aC
goto cd
dF:gj=0
goto cg
ce:gi=1
goto cf
ch:gm=b
gn=gk
gp=gl
dG:if gp&255==0{goto dH
}
gq=1
aD=gm+gq
gr=int32(*_i8(a,uint32(aD)))
mt=Fn14713(m,gr)
a=m.M
aE=gn+gq
mu=int32(*_i8(a,uint32(aE)))
mv=Fn14713(m,mu)
a=m.M
if mt==mv{gm=aD
gn=aE
gp=gr
goto dG
}
gs=aD
gt=aE
goto ci
dH:gv=0
goto cl
cj:gu=1
goto ck
cm:gy=b
gz=gw
gA=gx
dI:if gA&255==0{goto dJ
}
gB=1
aF=gy+gB
gC=int32(*_i8(a,uint32(aF)))
mB=Fn14713(m,gC)
a=m.M
aG=gz+gB
mC=int32(*_i8(a,uint32(aG)))
mD=Fn14713(m,mC)
a=m.M
if mB==mD{gy=aF
gz=aG
gA=gC
goto dI
}
gD=aF
gE=aG
goto cn
dJ:gG=0
goto cq
co:gF=1
goto cp
cr:gJ=b
gK=gH
gL=gI
dK:if gL&255==0{goto dL
}
gM=1
aH=gJ+gM
gN=int32(*_i8(a,uint32(aH)))
mJ=Fn14713(m,gN)
a=m.M
aI=gK+gM
mK=int32(*_i8(a,uint32(aI)))
mL=Fn14713(m,mK)
a=m.M
if mJ==mL{gJ=aH
gK=aI
gL=gN
goto dK
}
gO=aH
gP=aI
goto cs
dL:gR=0
goto cv
ct:gQ=1
goto cu
cw:gU=b
gV=gS
gW=gT
dM:if gW&255==0{goto dN
}
gX=1
aJ=gU+gX
gY=int32(*_i8(a,uint32(aJ)))
mR=Fn14713(m,gY)
a=m.M
aK=gV+gX
mS=int32(*_i8(a,uint32(aK)))
mT=Fn14713(m,mS)
a=m.M
if mR==mT{gU=aJ
gV=aK
gW=gY
goto dM
}
gZ=aJ
g0=aK
goto cx
dN:g2=0
goto cA
cy:g1=1
goto cz
cC:g4=b
g5=aL
g6=g3
dO:if g6&255==0{goto dP
}
g7=1
aM=g4+g7
g8=int32(*_i8(a,uint32(aM)))
mZ=Fn14713(m,g8)
a=m.M
aN=g5+g7
m0=int32(*_i8(a,uint32(aN)))
m1=Fn14713(m,m0)
a=m.M
if mZ==m1{g4=aM
g5=aN
g6=g8
goto dO
}
g9=aM
ha=aN
goto cD
dP:hc=0
goto cG
cE:hb=1
goto cF
cH:hd=q+8
if hd!=1056{q=hd
goto cB
}
goto h
bg:hf=he
aO=r
dQ:l=base.I32_extend8_s(hf)
if 127<uint32(l){aP=l
goto y
}
m6= *_i32(a,uint32(l<<2)+uint32(_consts[130]))
if m6&32==0{aP=l
goto y
}
aP=l-32
y: *_u8(a,uint32(aO))=uint8(aP)
hg=aO+1
hh=int32(*_u8(a,uint32(hg)))
if hh!=0{hf=hh
aO=hg
goto dQ
}
goto bh
bi:aQ=s
hj=hi
dR:m8=Fn14713(m,base.I32_extend8_s(hj))
a=m.M
*_u8(a,uint32(aQ))=uint8(m8)
hk=aQ+1
hl=int32(*_u8(a,uint32(hk)))
if hl!=0{aQ=hk
hj=hl
goto dR
}
goto q
goto q
}
func Fn14746(m*base.Module,l0 int32){a:=m.M
var aL,aM,aN,aO,aP,E,aQ,aR,aS,aT,aU,aV,F,G,aW,aX int32
var aY,aZ,e,i,b,a0,a1,a2,H,a3,I,a4,j,k,J,a5 int32
var K,L,l,N,O,n,P,Q,a6,a7,a8,R,o,S,f,a9 int32
var T,ba,bb,bc,bd,U,be,bf,bg,V,W,c,bh,g,X,Y int32
var p,Z,aa,ab,bi,ac,ad,ae,d,q,r,s,af,ag,t,ah int32
var ai,u,v,aj,ak,w,al,am,an,ao,ap,h,aq,bj,bk,bl int32
var ar,bm,bn,bo,bp,as,bq,br,bs,at,x,au,av,y,aw,bt int32
var bu,bv,ax,ay,az,aA,bw,bx,by,aB,aC,bz,bA,bB,z,aD int32
var aE,A,aF,aG,bC,bD,bE,aH,bF,B,aI,bG,bH,bI,bJ,aJ int32
var bK,bL,bM,bN,aK,bO,bP,bQ,bR int32
var C,D int64
aL=m.G0
aM=m.G4
if aL-aM<65536{goto d
}
aN=m.G0
m.G0=aN-32
if l0!=0{goto e
}
f:bR=m.G0
m.G0=bR+32
return
d:base.Wasm_trap_unreachable()
for{}
e:aO= *_i32(a,uint32(l0)+uint32(_consts[131]))
Fn14464(m,l0,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[131]))=0
E= *_i32(a,uint32(l0)+uint32(_consts[112]))
aQ= *_i32(a,uint32(l0)+uint32(_consts[132]))
aR= *_i32(a,uint32(E))
aS= *_i32(a,uint32(aR)+8)
m.T0[aS].(func(*base.Module,int32,int32))(m,E,aQ)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
C=0
*_i64(a,uint32(l0)+uint32(_consts[133]))=C
*_i64(a,uint32(l0)+uint32(_consts[134]))=C
*_i64(a,uint32(l0)+uint32(_consts[132]))=C
D= -1
*_i64(a,uint32(l0)+uint32(_consts[135]))=D
*_i64(a,uint32(l0)+uint32(_consts[136]))=D
*_i64(a,uint32(l0)+uint32(_consts[137]))=D
aU= *_i32(a,uint32(l0)+uint32(_consts[112]))
*_i32(a,uint32(l0)+uint32(_consts[138]))=aU
Fn14716(m,l0,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
base.MemoryFill(m,l0,int32(0),int32(68))
F= *_i32(a,uint32(l0)+uint32(_consts[139]))
if F!=0{goto g
}
h:aZ=m.G0
e=aZ-16
m.G0=e
*_i32(a,uint32(l0)+uint32(_consts[140]))=0
i=72
b=24002304
i:a0= *_i32(a,uint32(b+12))
if a0==0{goto j
}
a2= *_i32(a,uint32(b+16))
H=a2
k: *_i32(a,uint32(e)+12)=H
Fn14592(m,l0,b,l0+i,e+12)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
I=i+4
if I!=488{i=I
b=b+32
goto i
}
Fn14576(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
j=72
k=24002304
l:J=l0+j
Fn14592(m,l0,k,J+420,J)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
K=j+4
if K!=488{j=K
k=k+32
goto l
}
m.G0=e+16
L=l0+5744
l=0
m:N=L+l<<2
O= *_i32(a,uint32(N))
if O!=0{goto n
}
o: *_i32(a,uint32(N))=0
R=l+1
if R!=178{l=R
goto m
}
o=0
p:S=l0+1644+o<<2
q:f= *_i32(a,uint32(S))
if f!=0{goto r
}
V=o+1
if V!=1021{o=V
goto p
}
W= *_i32(a,uint32(l0)+uint32(_consts[141]))
if W!=0{goto s
}
t:x= *_i32(a,uint32(l0)+uint32(_consts[142]))
if x!=0{goto u
}
v:aB= *_i32(a,uint32(l0)+uint32(_consts[143]))
if aB!=0{goto w
}
x:z=0
y:aD=l0+932+z<<2
aE= *_i32(a,uint32(aD))
if aE!=0{goto z
}
A: *_i32(a,uint32(aD))=0
aH=z+1
if aH!=178{z=aH
goto y
}
Fn14576(m,l0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
B= *_i32(a,uint32(l0)+924)
if B!=0{goto B
}
c:aJ= *_i32(a,uint32(l0)+uint32(_consts[112]))
bK= *_i32(a,uint32(aJ))
bL= *_i32(a,uint32(bK)+8)
m.T0[bL].(func(*base.Module,int32,int32))(m,aJ,B)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
base.MemoryFill(m,l0+924,int32(0),int32(720))
Fn14715(m,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aK= *_i32(a,uint32(l0)+uint32(_consts[112]))
bO= *_i32(a,uint32(aK))
bP= *_i32(a,uint32(bO)+8)
m.T0[bP].(func(*base.Module,int32,int32))(m,aK,l0)
a=m.M
bQ=m.ExcPending
if bQ==0{goto f
}
a:return
g:G= *_i32(a,uint32(l0)+uint32(_consts[112]))
aW= *_i32(a,uint32(G))
aX= *_i32(a,uint32(aW)+8)
m.T0[aX].(func(*base.Module,int32,int32))(m,G,F)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto h
j:a1= *_i32(a,uint32(b+28))
H=a1
goto k
n:n=O
C:P= *_i32(a,uint32(n)+4)
Q= *_i32(a,uint32(l0)+uint32(_consts[112]))
a6= *_i32(a,uint32(Q))
a7= *_i32(a,uint32(a6)+8)
m.T0[a7].(func(*base.Module,int32,int32))(m,Q,n)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if P!=0{n=P
goto C
}
goto o
r:a9= *_i32(a,uint32(f))
*_i32(a,uint32(S))=a9
T= *_i32(a,uint32(l0)+uint32(_consts[112]))
ba= *_i32(a,uint32(f)+8)
bb= *_i32(a,uint32(T))
bc= *_i32(a,uint32(bb)+8)
m.T0[bc].(func(*base.Module,int32,int32))(m,T,ba)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
U= *_i32(a,uint32(l0)+uint32(_consts[112]))
be= *_i32(a,uint32(U))
bf= *_i32(a,uint32(be)+8)
m.T0[bf].(func(*base.Module,int32,int32))(m,U,f)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto q
s:c=W
D:bh= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+uint32(_consts[141]))=bh
g= *_i32(a,uint32(c)+4)
X=int32(*_u8(a,uint32(g)))
if X!=0{goto E
}
ac=0
F:ad=L+ac<<2
ae= *_i32(a,uint32(ad))
if ae==0{goto b
}
q=ae
s=0
d=q
r=s
G:af= *_i32(a,uint32(d))
if af==0{goto b
}
ag= *_i32(a,uint32(af)+4)
t=int32(*_u8(a,uint32(g)))
ah=int32(*_u8(a,uint32(ag)))
if t==ah{goto H
}
am=t
an=ah
I:if base.I32_extend8_s(an)<base.I32_extend8_s(am){goto J
}
ao= -1
K:ap=ao
L:h= *_i32(a,uint32(d)+4)
if ap==0{goto M
}
if h!=0{q=h
s=d
d=q
r=s
goto G
}
b:ar= *_i32(a,uint32(l0)+uint32(_consts[112]))
bm= *_i32(a,uint32(c)+4)
bn= *_i32(a,uint32(ar))
bo= *_i32(a,uint32(bn)+8)
m.T0[bo].(func(*base.Module,int32,int32))(m,ar,bm)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
as= *_i32(a,uint32(l0)+uint32(_consts[112]))
bq= *_i32(a,uint32(as))
br= *_i32(a,uint32(bq)+8)
m.T0[br].(func(*base.Module,int32,int32))(m,as,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
at= *_i32(a,uint32(l0)+uint32(_consts[141]))
if at!=0{c=at
goto D
}
goto t
E:Y=X
p=g+1
Z=0
N:aa=base.I32_extend8_s(Y)+Z*31
ab=int32(*_u8(a,uint32(p)))
if ab!=0{Y=ab
p=p+1
Z=aa
goto N
}
bi=base.I32_rem_u_s(aa,int32(178))
ac=bi
goto F
H:ai=1
u=g+ai
v=ag+ai
aj=t
O:if aj==0{goto P
}
ak=int32(*_u8(a,uint32(v)))
w=int32(*_u8(a,uint32(u)))
al=1
if w==ak{u=u+al
v=v+al
aj=w
goto O
}
am=w
an=ak
goto I
P:ap=0
goto L
J:ao=1
goto K
M:if r!=0{goto Q
}
*_i32(a,uint32(ad))=h
R:aq= *_i32(a,uint32(l0)+uint32(_consts[112]))
bj= *_i32(a,uint32(aq))
bk= *_i32(a,uint32(bj)+8)
m.T0[bk].(func(*base.Module,int32,int32))(m,aq,d)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
Q: *_i32(a,uint32(r)+4)=h
goto R
u:au= *_i32(a,uint32(x))
if au!=0{goto S
}
az=x
T:aA= *_i32(a,uint32(l0)+uint32(_consts[112]))
bw= *_i32(a,uint32(aA))
bx= *_i32(a,uint32(bw)+8)
m.T0[bx].(func(*base.Module,int32,int32))(m,aA,az)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto v
S:av=au
y=4
U:aw= *_i32(a,uint32(l0)+uint32(_consts[112]))
bt= *_i32(a,uint32(aw))
bu= *_i32(a,uint32(bt)+8)
m.T0[bu].(func(*base.Module,int32,int32))(m,aw,av)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
ax= *_i32(a,uint32(l0)+uint32(_consts[142]))
ay= *_i32(a,uint32(ax+y))
if ay!=0{av=ay
y=y+4
goto U
}
az=ax
goto T
w:aC= *_i32(a,uint32(l0)+uint32(_consts[112]))
bz= *_i32(a,uint32(aC))
bA= *_i32(a,uint32(bz)+8)
m.T0[bA].(func(*base.Module,int32,int32))(m,aC,aB)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto x
z:A=aE
V:aF= *_i32(a,uint32(A)+4)
aG= *_i32(a,uint32(l0)+uint32(_consts[112]))
bC= *_i32(a,uint32(aG))
bD= *_i32(a,uint32(bC)+8)
m.T0[bD].(func(*base.Module,int32,int32))(m,aG,A)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if aF!=0{A=aF
goto V
}
goto A
B:aI= *_i32(a,uint32(l0)+uint32(_consts[112]))
bG= *_i32(a,uint32(B)+4)
bH= *_i32(a,uint32(aI))
bI= *_i32(a,uint32(bH)+8)
m.T0[bI].(func(*base.Module,int32,int32))(m,aI,bG)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto c
goto c
}
func Fn15018(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,aF,aG,h,aH,D,i,j,E,k,aI,F,l,G,H,I int32
var aJ,J,aK,aL,K,L,aM,N,n,O,o,aN,P,p,q,Q int32
var R,aO,S,aP,aQ,T,U,V,e,b,aR,r,s,W,X,Y int32
var aS,Z,aT,aU,aa,ab,ac,ad,ae,t,f,af,u,ag,ah,v int32
var ai,w,aj,x,ak,al,aV,am,aW,aX,an,ao,ap,y,c,aY int32
var z,A,aq,ar,as,aZ,at,a0,a1,au,av,a2,a3,d,aw,ax int32
var a4,g,B,a5,ay,az,aA,aB,a6,aC,a7,a8,aD,aE,a9 int32
C=0
aF= *_i32(a,uint32(l0)+uint32(_consts[144]))
if aF==C{goto b
}
h=C
c:aH= *_i32(a,uint32(l0)+uint32(_consts[146]))
D=aH+h
i=int32(*_u8(a,uint32(D+2)))
j=int32(*_u16(a,uint32(D)))
if j==0{goto d
}
N=int32(*_u8(a,uint32(i)+uint32(_consts[149])))
n=N<<2
O=l1+n
o=int32(*_u16(a,uint32(O)+1030))
aN=int32(*_u16(a,uint32(l0)+uint32(_consts[147])))
P=int32(*_u16(a,uint32(O)+1028))
p= *_i32(a,uint32(l0)+uint32(_consts[145]))
q=int32(int64(aN)|int64(P<<(uint(p)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(q)
if 16-o<p{goto e
}
e=q
b=o+p
f: *_i32(a,uint32(l0)+uint32(_consts[145]))=b
if 236<=uint32((N-28)&255){goto g
}
f=b
af=e
h:u=j-1
if uint32(j)<257{goto i
}
ag=int32(uint32(u)>>7)+24047872
j:ah=int32(*_u8(a,uint32(ag)))
v=ah<<2
ai=l2+v
w=int32(*_u16(a,uint32(ai)+2))
aj=int32(*_u16(a,uint32(ai)))
x=int32(int64(af)|int64(aj<<(uint(f)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(x)
if 16-w<f{goto k
}
y=x
c=f+w
l: *_i32(a,uint32(l0)+uint32(_consts[145]))=c
if uint32(ah)<4{aw=c
goto m
}
aY= *_i32(a,uint32(v)+uint32(_consts[152]))
z=u-aY
A= *_i32(a,uint32(v)+uint32(_consts[153]))
if 16-A<c{goto n
}
a3=int32(int64(y)|int64(z<<(uint(c)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(a3)
d=c+A
a: *_i32(a,uint32(l0)+uint32(_consts[145]))=d
aw=d
m:ax=h+3
a4= *_i32(a,uint32(l0)+uint32(_consts[144]))
if uint32(ax)<uint32(a4){h=ax
goto c
}
g=aw
o:B=int32(*_u16(a,uint32(l1)+1026))
a5=int32(*_u16(a,uint32(l0)+uint32(_consts[147])))
ay=int32(*_u16(a,uint32(l1)+1024))
az=int32(int64(a5)|int64(ay<<(uint(g)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(az)
if 16-B<g{goto p
}
*_i32(a,uint32(l0)+uint32(_consts[145]))=g+B
return
b:aG= *_i32(a,uint32(l0)+uint32(_consts[145]))
g=aG
goto o
d:E=l1+i<<2
k=int32(*_u16(a,uint32(E)+2))
aI=int32(*_u16(a,uint32(l0)+uint32(_consts[147])))
F=int32(*_u16(a,uint32(E)))
l= *_i32(a,uint32(l0)+uint32(_consts[145]))
G=int32(int64(aI)|int64(F<<(uint(l)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(G)
if!(16-k<l){d=k+l
goto a
}
H= *_i32(a,uint32(l0)+20)
I=1
*_i32(a,uint32(l0)+20)=H+I
aJ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(H+aJ))=uint8(G)
J= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=J+I
aK= *_i32(a,uint32(l0)+8)
aL=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
*_u8(a,uint32(J+aK))=uint8(aL)
K=16
L= *_i32(a,uint32(l0)+uint32(_consts[145]))
aM=int32(uint32(F)>>(uint(K-L)%32))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(aM)
d=k+L-K
goto a
e:Q= *_i32(a,uint32(l0)+20)
R=1
*_i32(a,uint32(l0)+20)=Q+R
aO= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(Q+aO))=uint8(q)
S= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=S+R
aP= *_i32(a,uint32(l0)+8)
aQ=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
*_u8(a,uint32(S+aP))=uint8(aQ)
T=16
U= *_i32(a,uint32(l0)+uint32(_consts[145]))
V=int32(uint32(P)>>(uint(T-U)%32))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(V)
e=V
b=o+U-T
goto f
g:aR= *_i32(a,uint32(n)+uint32(_consts[150]))
r=i-aR
s= *_i32(a,uint32(n)+uint32(_consts[151]))
if 16-s<b{goto q
}
ad=int32(int64(e)|int64(r<<(uint(b)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(ad)
ae=ad
t=b+s
r: *_i32(a,uint32(l0)+uint32(_consts[145]))=t
f=t
af=ae
goto h
q:W=int32(int64(e)|int64(r<<(uint(b)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(W)
X= *_i32(a,uint32(l0)+20)
Y=1
*_i32(a,uint32(l0)+20)=X+Y
aS= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(X+aS))=uint8(W)
Z= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=Z+Y
aT= *_i32(a,uint32(l0)+8)
aU=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
*_u8(a,uint32(Z+aT))=uint8(aU)
aa=16
ab= *_i32(a,uint32(l0)+uint32(_consts[145]))
ac=int32(uint32(r&65535)>>(uint(aa-ab)%32))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(ac)
ae=ac
t=ab+s-aa
goto r
i:ag=24047616+u
goto j
k:ak= *_i32(a,uint32(l0)+20)
al=1
*_i32(a,uint32(l0)+20)=ak+al
aV= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ak+aV))=uint8(x)
am= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=am+al
aW= *_i32(a,uint32(l0)+8)
aX=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
*_u8(a,uint32(am+aW))=uint8(aX)
an=16
ao= *_i32(a,uint32(l0)+uint32(_consts[145]))
ap=int32(uint32(aj)>>(uint(an-ao)%32))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(ap)
y=ap
c=ao+w-an
goto l
n:aq=int32(int64(y)|int64(z<<(uint(c)%32)))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(aq)
ar= *_i32(a,uint32(l0)+20)
as=1
*_i32(a,uint32(l0)+20)=ar+as
aZ= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(ar+aZ))=uint8(aq)
at= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=at+as
a0= *_i32(a,uint32(l0)+8)
a1=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
*_u8(a,uint32(at+a0))=uint8(a1)
au=16
av= *_i32(a,uint32(l0)+uint32(_consts[145]))
a2=int32(uint32(z&65535)>>(uint(au-av)%32))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(a2)
d=av+A-au
goto a
p:aA= *_i32(a,uint32(l0)+20)
aB=1
*_i32(a,uint32(l0)+20)=aA+aB
a6= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(aA+a6))=uint8(az)
aC= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aC+aB
a7= *_i32(a,uint32(l0)+8)
a8=int32(*_u8(a,uint32(l0)+uint32(_consts[148])))
*_u8(a,uint32(aC+a7))=uint8(a8)
aD=16
aE= *_i32(a,uint32(l0)+uint32(_consts[145]))
a9=int32(uint32(ay)>>(uint(aD-aE)%32))
*_u16(a,uint32(l0)+uint32(_consts[147]))=uint16(a9)
*_i32(a,uint32(l0)+uint32(_consts[145]))=aE+B-aD
return
}
func Fn16910(m*base.Module,l0 int32)int32{a:=m.M
var v,w,x,e,y,z,f,g,A,B,C,h,D,E,F,G int32
var i,j,H,I,J,k,K,L,N,O,P,Q,R,c,S,T int32
var U,V,W,X,Y,l,Z,aa,ab,ac,n,ad,ae,af,ag,o int32
var ah,ai,aj,p,ak,al,am,q,r,an,s,ao,t,ap,aq,ar int32
var as,at,u,au,av,aw,ax,d,b,ay int32
var az,aA,aB,aC,aD int64
v=m.G0
w=m.G4
if v-w<65536{goto n
}
x=m.G0
m.G0=x-32
e= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(e)+116)
z= *_i32(a,uint32(y)+40)
f=z&8
if f!=0{goto d
}
g= *_i32(a,uint32(e))
if g<772{goto d
}
if g==65536{goto d
}
A= *_i32(a,uint32(l0)+116)
switch A-1{case 0:goto o
default:case 7:goto p
case 9,19,46,48:goto e
case 11:goto q
case 13,14:goto r
case 16:goto s
case 17,51:goto f
case 50:goto t
}
Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
Fn17929(m,9121391,448,8717742)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
b=0
a:ay=m.G0
m.G0=ay+32
return b
n:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(l0)+116)=d
b=d
goto a
e:d=1
goto g
d:aa= *_i32(a,uint32(l0)+116)
switch aa{case 0:goto h
case 1:goto u
case 2:goto v
case 3:goto w
default:case 9:goto x
case 12:goto y
case 13:goto z
case 14:goto A
case 16:goto B
case 17:goto C
case 18:goto D
case 19:goto E
case 20:goto F
case 45:goto G
case 50:goto H
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
Fn17929(m,9121391,553,8717670)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
n=0
Fn16899(m,l0,80,786691,n,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
b=0
goto a
o:Z= *_i32(a,uint32(l0)+2612)
if Z== -1{goto I
}
*_i32(a,uint32(l0)+116)=47
b=1
goto a
s: *_i32(a,uint32(l0)+116)=20
b=1
goto a
r:Y= *_i32(a,uint32(l0)+644)
if Y==1{goto J
}
l=20
K: *_i32(a,uint32(l0)+116)=l
b=1
goto a
f:V= *_i32(a,uint32(l0)+644)
if V==0{goto L
}
W=int32(*_u8(a,uint32(l0)+2280))
if W!=0{goto i
}
X= *_i32(a,uint32(l0)+2260)
if X==0{goto i
}
*_i32(a,uint32(l0)+116)=15
b=1
goto a
t:T= *_i32(a,uint32(l0)+2232)
if T!=2{goto f
}
U=int32(*_u8(a,uint32(l0)+225))
if U&32!=0{goto f
}
*_i32(a,uint32(l0)+116)=52
b=1
goto a
q:L= *_i32(a,uint32(l0)+168)
switch L-3{case 0,4:c=51
goto c
default:}
N=int32(*_u8(a,uint32(l0)+2010))
if N&16==0{goto j
}
O= *_i32(a,uint32(l0)+1856)
if O!=0{goto j
}
c=18
c: *_i32(a,uint32(l0)+116)=c
az=Fn19039(m)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i64(a,uint32(l0)+88)=az
b=1
goto a
p:E= *_i32(a,uint32(l0)+2616)
if E==4{goto M
}
j=1
H=int32(*_u8(a,uint32(l0)+72))
if H&j!=0{d=j
goto g
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
Fn17929(m,9121391,465,8717742)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
K=m.ExcPending
if K==0{b=0
goto a
}
b:return 0
M:F=int32(*_u8(a,uint32(l0)+2280))
if F==0{goto N
}
O:i=14
P: *_i32(a,uint32(l0)+116)=i
b=1
goto a
N:G= *_i32(a,uint32(l0)+2260)
if G!=0{i=15
goto P
}
goto O
j:P= *_i32(a,uint32(l0)+644)
if P==0{goto Q
}
Q=int32(*_u8(a,uint32(l0)+2280))
if Q!=0{goto k
}
R= *_i32(a,uint32(l0)+2260)
if R==0{goto k
}
c=15
goto c
Q:c=20
goto c
k:c=14
goto c
L: *_i32(a,uint32(l0)+116)=20
b=1
goto a
i: *_i32(a,uint32(l0)+116)=14
b=1
goto a
J:l=17
goto K
I:b=2
goto a
G:u=1
au=Fn16335(m,l0,u)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if au==0{d=u
goto g
}
aw=Fn16938(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw==0{goto R
}
*_i32(a,uint32(l0)+116)=13
b=1
goto a
y:at= *_i32(a,uint32(l0)+952)
if at==0{goto e
}
*_i32(a,uint32(l0)+116)=18
b=1
goto a
F:as= *_i32(a,uint32(l0)+952)
if as!=0{goto e
}
b=2
goto a
E: *_i32(a,uint32(l0)+116)=20
b=1
goto a
D:ap= *_i32(a,uint32(l0)+1856)
if ap==1{goto S
}
aq= *_i32(a,uint32(l0)+168)
if aq==2{goto T
}
if f!=0{goto l
}
ar= *_i32(a,uint32(l0)+904)
if ar==0{goto l
}
*_i32(a,uint32(l0)+116)=19
b=1
goto a
C: *_i32(a,uint32(l0)+116)=18
b=1
goto a
B:r=18
an= *_i32(a,uint32(l0)+644)
if an==1{goto U
}
s=r
V:ao= *_i32(a,uint32(l0)+224)
if ao&16!=0{goto W
}
t=s
X: *_i32(a,uint32(l0)+116)=t
b=1
goto a
A: *_i32(a,uint32(l0)+116)=16
b=1
goto a
x:aD=Fn19039(m)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
*_i64(a,uint32(l0)+88)=aD
am= *_i32(a,uint32(l0)+644)
if am!=0{goto Y
}
q=16
Z: *_i32(a,uint32(l0)+116)=q
b=1
goto a
v: *_i32(a,uint32(l0)+116)=13
b=1
goto a
H:aC=Fn19039(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i64(a,uint32(l0)+80)=aC
b=2
goto a
w:ai=int32(*_u8(a,uint32(l0)+2010))
if ai&16!=0{goto aa
}
ab:p=13
ac: *_i32(a,uint32(l0)+116)=p
b=1
goto a
z:af= *_i32(a,uint32(l0)+168)
if af!=2{goto m
}
ag=int32(*_u8(a,uint32(l0)+225))
if ag&32!=0{goto m
}
aA= *_i64(a,uint32(l0)+2008)
if aA&1048576==0{goto ad
}
o=18
ae: *_i32(a,uint32(l0)+116)=o
b=1
goto a
h: *_i32(a,uint32(l0)+116)=13
b=1
goto a
u:ae= *_i32(a,uint32(l0)+2608)
if ae!=0{goto h
}
b=2
goto a
m:aB=Fn19039(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i64(a,uint32(l0)+80)=aB
b=2
goto a
ad:o=50
goto ae
aa:aj= *_i32(a,uint32(l0)+168)
if aj!=7{p=18
goto ac
}
goto ab
Y:q=14
goto Z
U:s=17
goto V
W:t=r
goto X
S: *_i32(a,uint32(l0)+116)=13
b=1
goto a
T: *_i32(a,uint32(l0)+116)=50
b=1
goto a
l: *_i32(a,uint32(l0)+116)=20
b=1
goto a
R:b=0
goto a
}
func Fn19260(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,j,b,w,x,y,k,z,g,A,l,n,B,C,D,E int32
var F,o,d,e,c,f,h,G,H,I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,p,q int32
var au,av,aw,ax,ay,az,r,aA,aB,aC,s,t,aD,aE,aF,aG int32
var aH,aI,aJ,u,aK,v int32
i=0
j= *_i32(a,uint32(l1)+8)
b=Fn18827(m,100,9132492,81)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{goto h
}
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b)+16)=1
g=Fn18744(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+8)=g
if g==0{goto i
}
*_i32(a,uint32(b)+20)=j
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=F
o=0
d=o
e=o
c=j
f=i
h=i
c:G= *_i32(a,uint32(c))
switch G{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
case 7:goto q
case 8:goto r
case 9:goto s
case 10:goto t
case 11:goto u
case 12:goto v
case 13:goto w
case 14:goto x
case 15:goto y
case 16:goto z
case 17:goto A
case 18:goto B
case 19:goto C
default:}
b:c=c+8
goto c
a:return 0
h:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9132492,129,8775666)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k=0
Fn17930(m,6,524294,k,k)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
e:return v
i:l= *_i32(a,uint32(b)+16)
n=1
*_i32(a,uint32(b)+16)=l-n
if n<l{v=0
goto e
}
Fn18829(m,0,9132492,73)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b))
Fn18963(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18829(m,b,9132492,76)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
j:if e!=3{goto d
}
if d!=3{goto d
}
if 1<uint32(h){goto d
}
if f&-3==0{goto D
}
d:p= *_i32(a,uint32(b)+16)
q=1
*_i32(a,uint32(b)+16)=p-q
if p<=q{goto E
}
F:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9132492,268,8775666)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
r=0
Fn17930(m,6,193,r,r)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
return 0
C:as= *_i32(a,uint32(b)+96)
if as!=0{goto b
}
at= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+96)=at
goto b
B:aq= *_i32(a,uint32(b)+92)
if aq!=0{goto b
}
ar= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+92)=ar
c=c+8
goto c
A:ao= *_i32(a,uint32(b)+88)
if ao!=0{goto b
}
ap= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+88)=ap
c=c+8
goto c
z:am= *_i32(a,uint32(b)+84)
if am!=0{goto b
}
an= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+84)=an
c=c+8
goto c
y:ak= *_i32(a,uint32(b)+80)
if ak!=0{goto b
}
al= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+80)=al
d=d+1
c=c+8
goto c
x:ai= *_i32(a,uint32(b)+76)
if ai!=0{goto b
}
aj= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+76)=aj
c=c+8
goto c
w:ag= *_i32(a,uint32(b)+72)
if ag!=0{goto b
}
ah= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+72)=ah
c=c+8
goto c
v:ae= *_i32(a,uint32(b)+68)
if ae!=0{goto b
}
af= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+68)=af
c=c+8
goto c
u:ac= *_i32(a,uint32(b)+64)
if ac!=0{goto b
}
ad= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+64)=ad
c=c+8
goto c
t:aa= *_i32(a,uint32(b)+60)
if aa!=0{goto b
}
ab= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+60)=ab
c=c+8
f=f+1
goto c
s:Y= *_i32(a,uint32(b)+56)
if Y!=0{goto b
}
Z= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+56)=Z
c=c+8
f=f+1
goto c
r:W= *_i32(a,uint32(b)+52)
if W!=0{goto b
}
X= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+52)=X
c=c+8
h=h+1
goto c
q:U= *_i32(a,uint32(b)+48)
if U!=0{goto b
}
V= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+48)=V
c=c+8
goto c
p:S= *_i32(a,uint32(b)+44)
if S!=0{goto b
}
T= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=T
c=c+8
goto c
o:Q= *_i32(a,uint32(b)+40)
if Q!=0{goto b
}
R= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+40)=R
e=e+1
c=c+8
goto c
n:O= *_i32(a,uint32(b)+36)
if O!=0{goto b
}
P= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+36)=P
e=e+1
c=c+8
goto c
m:L= *_i32(a,uint32(b)+32)
if L!=0{goto b
}
N= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+32)=N
e=e+1
c=c+8
goto c
l:J= *_i32(a,uint32(b)+28)
if J!=0{goto b
}
K= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+28)=K
d=d+1
c=c+8
goto c
k:H= *_i32(a,uint32(b)+24)
if H!=0{goto b
}
I= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+24)=I
d=d+1
c=c+8
goto c
D:if l2==0{goto f
}
aB=Fn18966(m,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto f
}
s= *_i32(a,uint32(b)+16)
t=1
*_i32(a,uint32(b)+16)=s-t
if s<=t{goto G
}
g:Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9132492,274,8775666)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
u=0
Fn17930(m,6,786691,u,u)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
return 0
E:Fn18829(m,g,9132492,73)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b))
Fn18963(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn18829(m,b,9132492,76)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto F
f: *_i32(a,uint32(b))=l2
v=b
goto e
G:aD= *_i32(a,uint32(b)+8)
Fn18829(m,aD,9132492,73)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b))
Fn18963(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn18829(m,b,9132492,76)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto g
goto g
}
func Fn19424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var b,e1,f,e2,d,e3,n,e4,o,e5,p,q,e6,e7,e8,e9 int32
var fa,fb,fc,fd,H,I,J,fe,cb,ff,K,r,cc,cd,ce,L int32
var cf,cg,N,O,ch,ci,P,Q,cj,R,S,ck,T,U,cl,cm int32
var cn,co,cp,cq,cr,cs,fg,V,ct,cu,W,cv,X,Y,cw,Z int32
var aa,cx,ab,ac,cy,cz,ad,ae,af,ag,fh,cA,fi,ah,s,cB int32
var cC,cD,ai,cE,cF,aj,ak,cG,cH,al,am,cI,an,ao,cJ,ap int32
var aq,cK,cL,cM,cN,cO,cP,cQ,cR,fj,ar,cS,cT,as,cU,at int32
var au,cV,av,aw,cW,ax,ay,cX,cY,az,cZ,c0,c1,fk,aA,fl int32
var t,fm,g,fn,u,fo,h,fp,c2,fq,i,fr,j,fs,c3,l int32
var ft,aB,aC,aD,fu,c4,fv,aE,v,c5,c6,c7,aF,c8,c9,aG int32
var aH,da,db,aI,aJ,dc,aK,aL,dd,aM,aN,de,df,dg,dh,di int32
var dj,dk,dl,fw,aO,dm,dn,aP,do,aQ,aR,dp,aS,aT,dq,aU int32
var aV,dr,ds,aW,fx,aX,aY,aZ,fy,dt,fz,a0,w,du,dv,dw int32
var a1,dx,dy,a2,a3,dz,dA,a4,a5,dB,a6,a7,dC,a8,a9,dD int32
var dE,dF,dG,dH,dI,dJ,dK,fA,ba,dL,dM,bb,dN,bc,bd,dO int32
var be,bf,dP,bg,bh,dQ,dR,bi,fB,fC,fD,fE,fF,fG,fH,fI int32
var fJ,fK,fL,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY int32
var fZ,dS,dT,dU,dV,dW,dX,bj,dY,f0,f1,f2,f3,f4,f5,f6 int32
var f7,dZ,f8,f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj,bk,x int32
var d0,bl,bm,bn,gk,d1,gl,bo,y,d2,d3,d4,bp,d5,d6,bq int32
var br,d7,d8,bs,bt,d9,bu,bv,ea,bw,bx,eb,ec,ed,ee,ef int32
var eg,eh,ei,gm,by,ej,ek,bz,el,bA,bB,em,bC,bD,en,bE int32
var bF,eo,ep,bG,k,gn,gp,gq,gr,gs,gt,gu,eq,gv,er,gw int32
var es,bH,gx,z,et,A,bI,bJ,eu,ev,gy,gz,bK,bL,bM,ew int32
var gA,gB,bN,gC,gD,ex,ey,gE,gF,gG,gH,gI,gJ,gK,ez,gL int32
var eA,bO,gM,B,eB,C,bP,bQ,eC,eD,gN,gO,bR,bS,bT,eE int32
var gP,gQ,bU,gR,gS,eF,eG,eH,eI,gT,bV,eJ,gU,gV,eK,gW int32
var gX,gY,gZ,g0,c,g1,eL,g2,eM,bW,g3,D,eN,E,bX,bY int32
var eO,eP,g4,g5,bZ,b0,b1,eQ,g6,g7,b2,g8,g9,eR,eS,e int32
var ha,hb,hc,hd,eT,he,eU,b3,hf,F,eV,G,b4,b5,eW,eX int32
var hg,hh,b6,b7,b8,eY,hi,hj,b9,hk,hl,eZ,e0,ca int32
_,_,_,_,_=ft,gn,gE,gJ,gZ
b=0
if l0==b{ca=b
goto f
}
if l1==0{ca=b
goto f
}
Fn17286(m,l4)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
f=Fn17288(m,l4)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
d=Fn17288(m,l4)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
n=Fn17288(m,l4)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
o=Fn17288(m,l4)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
if f==0{e=b
goto c
}
if d==0{e=b
goto c
}
if n==0{e=b
goto c
}
if o==0{e=b
goto c
}
if 4095<l2{goto B
}
if 3071<l2{goto C
}
if l2<2048{e=b
goto c
}
p=141
q=38
g:e6=Fn17648(m,n,p,0,1,l4)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
if e6==0{e=b
goto c
}
e8=Fn17648(m,o,p,0,1,l4)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
if e8==0{e=b
goto c
}
fa=Fn19425(m,n,f,l4,q,l5)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
if fa==0{e=b
goto c
}
fc=Fn19425(m,o,d,l4,q,l5)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
if fc==0{e=b
goto c
}
H=0
I= *_i32(a,uint32(f)+4)
J=I-1
fe=int32(*_u8(a,uint32(f)+16))
if fe&4!=0{goto D
}
if I==0{goto E
}
fg= *_i32(a,uint32(f))
V= *_i32(a,uint32(fg+J<<2))
ct=0
cu=16
W=int32(uint32(V)>>(uint(cu)%32))
if W!=0{goto F
}
cv=ct
G:if W!=0{goto H
}
X=V
I:Y=int32(uint32(X)>>8)
if Y!=0{goto J
}
cw=0
K:if Y!=0{goto L
}
Z=X
M:aa=int32(uint32(Z)>>4)
if aa!=0{goto N
}
cx=0
O:if aa!=0{goto P
}
ab=Z
Q:ac=int32(uint32(ab)>>2)
if ac!=0{goto R
}
cy=0
S:if ac!=0{goto T
}
cz=ab
U:ad=J<<5|base.B2i32(V!=ct)|cv|cw|cx|cy+base.B2i32(1<uint32(cz))
h:ae=0
af= *_i32(a,uint32(d)+4)
ag=af-1
fh=int32(*_u8(a,uint32(d)+16))
if fh&4!=0{goto V
}
if af==0{goto W
}
fj= *_i32(a,uint32(d))
ar= *_i32(a,uint32(fj+ag<<2))
cS=0
cT=16
as=int32(uint32(ar)>>(uint(cT)%32))
if as!=0{goto X
}
cU=cS
Y:if as!=0{goto Z
}
at=ar
aa:au=int32(uint32(at)>>8)
if au!=0{goto ab
}
cV=0
ac:if au!=0{goto ad
}
av=at
ae:aw=int32(uint32(av)>>4)
if aw!=0{goto af
}
cW=0
ag:if aw!=0{goto ah
}
ax=av
ai:ay=int32(uint32(ax)>>2)
if ay!=0{goto aj
}
cX=0
ak:if ay!=0{goto al
}
cY=ax
am:az=ag<<5|base.B2i32(ar!=cS)|cU|cV|cW|cX+base.B2i32(1<uint32(cY))
i:if l6!=0{goto an
}
cZ=0
ao:if 3071<uint32(l2){goto ap
}
c0=1007
aq:if 4095<l2{goto ar
}
c1=c0
as:if cZ+c1<=ad+az{e=b
goto c
}
Fn17286(m,l4)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
aA=Fn17288(m,l4)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
t=Fn17288(m,l4)
a=m.M
fm=m.ExcPending
if fm!=0{goto a
}
g=Fn17288(m,l4)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
u=Fn17288(m,l4)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
h=Fn17288(m,l4)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
c2=Fn17288(m,l4)
a=m.M
fq=m.ExcPending
if fq!=0{goto a
}
i=Fn17288(m,l4)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
j=Fn17288(m,l4)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
if j==0{c=b
goto b
}
c3=1
l=l2>>(uint(c3)%32)
ft=24343776
aB=0
aC= *(*int32)(unsafe.Add(a,_consts[154]))
aD=aC-c3
fu=int32(*(*uint8)(unsafe.Add(a,_consts[155])))
if fu&4!=0{goto at
}
if aC==0{goto au
}
fw= *(*int32)(unsafe.Add(a,_consts[156]))
aO= *_i32(a,uint32(fw+aD<<2))
dm=0
dn=16
aP=int32(uint32(aO)>>(uint(dn)%32))
if aP!=0{goto av
}
do=dm
aw:if aP!=0{goto ax
}
aQ=aO
ay:aR=int32(uint32(aQ)>>8)
if aR!=0{goto az
}
dp=0
aA:if aR!=0{goto aB
}
aS=aQ
aC:aT=int32(uint32(aS)>>4)
if aT!=0{goto aD
}
dq=0
aE:if aT!=0{goto aF
}
aU=aS
aG:aV=int32(uint32(aU)>>2)
if aV!=0{goto aH
}
dr=0
aI:if aV!=0{goto aJ
}
ds=aU
aK:aW=aD<<5|base.B2i32(aO!=dm)|do|dp|dq|dr+base.B2i32(1<uint32(ds))
j:if l<aW{c=b
goto b
}
fx=24343776
aX=0
aY= *(*int32)(unsafe.Add(a,_consts[154]))
aZ=aY-1
fy=int32(*(*uint8)(unsafe.Add(a,_consts[155])))
if fy&4!=0{goto aL
}
if aY==0{goto aM
}
fA= *(*int32)(unsafe.Add(a,_consts[156]))
ba= *_i32(a,uint32(fA+aZ<<2))
dL=0
dM=16
bb=int32(uint32(ba)>>(uint(dM)%32))
if bb!=0{goto aN
}
dN=dL
aO:if bb!=0{goto aP
}
bc=ba
aQ:bd=int32(uint32(bc)>>8)
if bd!=0{goto aR
}
dO=0
aS:if bd!=0{goto aT
}
be=bc
aU:bf=int32(uint32(be)>>4)
if bf!=0{goto aV
}
dP=0
aW:if bf!=0{goto aX
}
bg=be
aY:bh=int32(uint32(bg)>>2)
if bh!=0{goto aZ
}
dQ=0
a0:if bh!=0{goto a1
}
dR=bg
a2:bi=aZ<<5|base.B2i32(ba!=dL)|dN|dO|dP|dQ+base.B2i32(1<uint32(dR))
k:fB=Fn17387(m,aA,fx,l-bi)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
if fB==0{c=b
goto b
}
fD=Fn17387(m,t,24142280,l)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if fD==0{c=b
goto b
}
fF=Fn17351(m,t,t,aA)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if fF==0{c=b
goto b
}
fH=Fn17385(m,j,f)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
if fH==0{c=b
goto b
}
fJ=Fn17364(m,u,j,d,l4)
a=m.M
fK=m.ExcPending
if fK!=0{goto a
}
if fJ==0{c=b
goto b
}
fL=Fn17364(m,g,d,j,l4)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
if fL==0{c=b
goto b
}
fN=Fn17381(m,g,g,d,l4)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
if fN==0{c=b
goto b
}
fP=Fn17381(m,u,u,j,l4)
a=m.M
fQ=m.ExcPending
if fQ!=0{goto a
}
if fP==0{c=b
goto b
}
fR=Fn17351(m,g,g,u)
a=m.M
fS=m.ExcPending
if fS!=0{goto a
}
if fR==0{c=b
goto b
}
fT=Fn17381(m,h,j,d,l4)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
if fT==0{c=b
goto b
}
fV= *_i32(a,uint32(g)+12)
if fV!=0{goto a3
}
a4:if l6!=0{goto a5
}
dS=h
a6:dT=1
dU=l*20
if dU<=dT{goto a7
}
dV=dU
a8:if 2047<l2{goto a9
}
dW=0
ba:if 3071<l2{goto bb
}
dX=dW
bc:bj=0
l:if bj==0{goto bd
}
f4=Fn17356(m,l0,g,l1,h,l4)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if f4==0{goto be
}
f6=Fn17348(m,l0,l0,l1)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
if f6==0{goto bf
}
if l6==0{goto m
}
dZ=0
f8= *_i32(a,uint32(l0))
f9= *_i32(a,uint32(f8))
if l6==f9&7{x=1
goto d
}
ga=Fn17348(m,l0,l0,h)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
if ga==0{bk=dZ
goto e
}
gc= *_i32(a,uint32(l0))
gd= *_i32(a,uint32(gc))
if l6==gd&7{x=1
goto d
}
ge=Fn17348(m,l0,l0,h)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
if ge==0{bk=dZ
goto e
}
gg= *_i32(a,uint32(l0))
gh= *_i32(a,uint32(gg))
if gh&7==l6{bk=1
goto e
}
gi=Fn17348(m,l0,l0,h)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
x=base.B2i32(gi!=0)
d:if x!=0{goto m
}
c=0
b:Fn17314(m,i)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
if l4!=0{goto bg
}
n:e=c
c:Fn17314(m,f)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
Fn17314(m,d)
a=m.M
hb=m.ExcPending
if hb!=0{goto a
}
Fn17314(m,n)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
Fn17314(m,o)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if l4!=0{goto bh
}
o:ca=e
f:return ca
a:return 0
B:p=201
q=44
goto g
C:p=171
q=41
goto g
D:cb= *_i32(a,uint32(f)+8)
if 0<cb{goto bi
}
cr=H
bj:if I!=0{goto bk
}
cs=0
bl:ad=cs
goto h
bi:ff= *_i32(a,uint32(f))
K=ff
r=J
cc=H
cd=cb
ce=H
bm:if r!=0{goto bn
}
L= -1
bo:cf=0
cg=16
N= *_i32(a,uint32(K))
O=int32(uint32(N)>>(uint(cg)%32))
if O!=0{goto bp
}
ch=cf
bq:ci=0
if O!=0{goto br
}
P=N
bs:Q=int32(uint32(P)>>8)
if Q!=0{goto bt
}
cj=ci
bu:if Q!=0{goto bv
}
R=P
bw:S=int32(uint32(R)>>4)
if S!=0{goto bx
}
ck=0
by:if S!=0{goto bz
}
T=R
bA:U=int32(uint32(T)>>2)
if U!=0{goto bB
}
cl=0
bC:if U!=0{goto bD
}
cm=T
bE:if r!=0{goto bF
}
cn=ch|base.B2i32(N!=ci)|cj|ck|cl+base.B2i32(1<uint32(cm))
bG:co=(L^-1)&32+cc+cn
cp=1
cq=cd-cp
if cq!=0{K=K+4
r=r-cp
cc=co
cd=cq
ce=L
goto bm
}
cr=co
goto bj
bn:L=ce
goto bo
bp:ch=cg
goto bq
br:P=O
goto bs
bt:cj=8
goto bu
bv:R=Q
goto bw
bx:ck=4
goto by
bz:T=S
goto bA
bB:cl=2
goto bC
bD:cm=U
goto bE
bF:cn=cf
goto bG
bk:cs=cr
goto bl
E:ad=0
goto h
F:cv=cu
goto G
H:X=W
goto I
J:cw=8
goto K
L:Z=Y
goto M
N:cx=4
goto O
P:ab=aa
goto Q
R:cy=2
goto S
T:cz=ac
goto U
V:cA= *_i32(a,uint32(d)+8)
if 0<cA{goto bH
}
cQ=ae
bI:if af!=0{goto bJ
}
cR=0
bK:az=cR
goto i
bH:fi= *_i32(a,uint32(d))
ah=fi
s=ag
cB=ae
cC=cA
cD=ae
bL:if s!=0{goto bM
}
ai= -1
bN:cE=0
cF=16
aj= *_i32(a,uint32(ah))
ak=int32(uint32(aj)>>(uint(cF)%32))
if ak!=0{goto bO
}
cG=cE
bP:cH=0
if ak!=0{goto bQ
}
al=aj
bR:am=int32(uint32(al)>>8)
if am!=0{goto bS
}
cI=cH
bT:if am!=0{goto bU
}
an=al
bV:ao=int32(uint32(an)>>4)
if ao!=0{goto bW
}
cJ=0
bX:if ao!=0{goto bY
}
ap=an
bZ:aq=int32(uint32(ap)>>2)
if aq!=0{goto b0
}
cK=0
b1:if aq!=0{goto b2
}
cL=ap
b3:if s!=0{goto b4
}
cM=cG|base.B2i32(aj!=cH)|cI|cJ|cK+base.B2i32(1<uint32(cL))
b5:cN=(ai^-1)&32+cB+cM
cO=1
cP=cC-cO
if cP!=0{ah=ah+4
s=s-cO
cB=cN
cC=cP
cD=ai
goto bL
}
cQ=cN
goto bI
bM:ai=cD
goto bN
bO:cG=cF
goto bP
bQ:al=ak
goto bR
bS:cI=8
goto bT
bU:an=am
goto bV
bW:cJ=4
goto bX
bY:ap=ao
goto bZ
b0:cK=2
goto b1
b2:cL=aq
goto b3
b4:cM=cE
goto b5
bJ:cR=cQ
goto bK
W:az=0
goto i
X:cU=cT
goto Y
Z:at=as
goto aa
ab:cV=8
goto ac
ad:av=au
goto ae
af:cW=4
goto ag
ah:ax=aw
goto ai
aj:cX=2
goto ak
al:cY=ay
goto am
an:cZ= -3
goto ao
ap:c0=1518
goto aq
ar:c1=2030
goto as
at:c4= *(*int32)(unsafe.Add(a,_consts[157]))
if 0<c4{goto b6
}
dk=aB
b7:if aC!=0{goto b8
}
dl=0
b9:aW=dl
goto j
b6:fv= *(*int32)(unsafe.Add(a,_consts[156]))
aE=fv
v=aD
c5=aB
c6=c4
c7=aB
ca:if v!=0{goto cb
}
aF= -1
cc:c8=0
c9=16
aG= *_i32(a,uint32(aE))
aH=int32(uint32(aG)>>(uint(c9)%32))
if aH!=0{goto cd
}
da=c8
ce:db=0
if aH!=0{goto cf
}
aI=aG
cg:aJ=int32(uint32(aI)>>8)
if aJ!=0{goto ch
}
dc=db
ci:if aJ!=0{goto cj
}
aK=aI
ck:aL=int32(uint32(aK)>>4)
if aL!=0{goto cl
}
dd=0
cm:if aL!=0{goto cn
}
aM=aK
co:aN=int32(uint32(aM)>>2)
if aN!=0{goto cp
}
de=0
cq:if aN!=0{goto cr
}
df=aM
cs:if v!=0{goto ct
}
dg=da|base.B2i32(aG!=db)|dc|dd|de+base.B2i32(1<uint32(df))
cu:dh=(aF^-1)&32+c5+dg
di=1
dj=c6-di
if dj!=0{aE=aE+4
v=v-di
c5=dh
c6=dj
c7=aF
goto ca
}
dk=dh
goto b7
cb:aF=c7
goto cc
cd:da=c9
goto ce
cf:aI=aH
goto cg
ch:dc=8
goto ci
cj:aK=aJ
goto ck
cl:dd=4
goto cm
cn:aM=aL
goto co
cp:de=2
goto cq
cr:df=aN
goto cs
ct:dg=c8
goto cu
b8:dl=dk
goto b9
au:aW=0
goto j
av:do=dn
goto aw
ax:aQ=aP
goto ay
az:dp=8
goto aA
aB:aS=aR
goto aC
aD:dq=4
goto aE
aF:aU=aT
goto aG
aH:dr=2
goto aI
aJ:ds=aV
goto aK
aL:dt= *(*int32)(unsafe.Add(a,_consts[157]))
if 0<dt{goto cv
}
dJ=aX
cw:if aY!=0{goto cx
}
dK=0
cy:bi=dK
goto k
cv:fz= *(*int32)(unsafe.Add(a,_consts[156]))
a0=fz
w=aZ
du=aX
dv=dt
dw=aX
cz:if w!=0{goto cA
}
a1= -1
cB:dx=0
dy=16
a2= *_i32(a,uint32(a0))
a3=int32(uint32(a2)>>(uint(dy)%32))
if a3!=0{goto cC
}
dz=dx
cD:dA=0
if a3!=0{goto cE
}
a4=a2
cF:a5=int32(uint32(a4)>>8)
if a5!=0{goto cG
}
dB=dA
cH:if a5!=0{goto cI
}
a6=a4
cJ:a7=int32(uint32(a6)>>4)
if a7!=0{goto cK
}
dC=0
cL:if a7!=0{goto cM
}
a8=a6
cN:a9=int32(uint32(a8)>>2)
if a9!=0{goto cO
}
dD=0
cP:if a9!=0{goto cQ
}
dE=a8
cR:if w!=0{goto cS
}
dF=dz|base.B2i32(a2!=dA)|dB|dC|dD+base.B2i32(1<uint32(dE))
cT:dG=(a1^-1)&32+du+dF
dH=1
dI=dv-dH
if dI!=0{a0=a0+4
w=w-dH
du=dG
dv=dI
dw=a1
goto cz
}
dJ=dG
goto cw
cA:a1=dw
goto cB
cC:dz=dy
goto cD
cE:a4=a3
goto cF
cG:dB=8
goto cH
cI:a6=a5
goto cJ
cK:dC=4
goto cL
cM:a8=a7
goto cN
cO:dD=2
goto cP
cQ:dE=a9
goto cR
cS:dF=dx
goto cT
cx:dK=dJ
goto cy
aM:bi=0
goto k
aN:dN=dM
goto aO
aP:bc=bb
goto aQ
aR:dO=8
goto aS
aT:be=bd
goto aU
aV:dP=4
goto aW
aX:bg=bf
goto aY
aZ:dQ=2
goto a0
a1:dR=bh
goto a2
a3:fW=Fn17348(m,g,g,h)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
if fW==0{c=b
goto b
}
goto a4
a5:fY=Fn17387(m,c2,h,2)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
if fY==0{c=b
goto b
}
dS=c2
goto a6
a7:dV=dT
goto a8
a9:dW=5
goto ba
bb:dX=4
goto bc
bd:dY=0
f0=Fn17649(m,l1,t,l4)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
if f0==0{c=dY
goto b
}
f2=Fn17348(m,l1,l1,aA)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
if f2==0{c=dY
goto b
}
bj=1
goto l
be:c=0
goto b
bf:c=0
goto b
m:d0=dV
cU:bl=0
bm= *_i32(a,uint32(l0)+4)
bn=bm-1
gk=int32(*_u8(a,uint32(l0)+16))
if gk&4!=0{goto cV
}
if bm==0{goto cW
}
gm= *_i32(a,uint32(l0))
by= *_i32(a,uint32(gm+bn<<2))
ej=0
ek=16
bz=int32(uint32(by)>>(uint(ek)%32))
if bz!=0{goto cX
}
el=ej
cY:if bz!=0{goto cZ
}
bA=by
c0:bB=int32(uint32(bA)>>8)
if bB!=0{goto c1
}
em=0
c2:if bB!=0{goto c3
}
bC=bA
c4:bD=int32(uint32(bC)>>4)
if bD!=0{goto c5
}
en=0
c6:if bD!=0{goto c7
}
bE=bC
c8:bF=int32(uint32(bE)>>2)
if bF!=0{goto c9
}
eo=0
da:if bF!=0{goto db
}
ep=bE
dc:bG=bn<<5|base.B2i32(by!=ej)|el|em|en|eo+base.B2i32(1<uint32(ep))
p:if l<bG{goto dd
}
k=0
gn=Fn18127(m,l5,k,2)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
gq=Fn17312(m,i,l0)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if gq==0{c=k
goto b
}
gs=Fn17398(m,i,1)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if gs==0{c=k
goto b
}
Fn17286(m,l4)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
eq=Fn17288(m,l4)
a=m.M
gv=m.ExcPending
if gv!=0{goto a
}
if eq==0{goto de
}
gE=Fn17932(m)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
gG= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=gG|4
gH=Fn17364(m,eq,i,l3,l4)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
gJ=Fn17933(m)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
if l4!=0{goto df
}
q:eH=base.B2i32(gH!=0)
dg:if eH==0{goto r
}
eI=Fn18131(m,l0,dX,l4,l5)
a=m.M
gT=m.ExcPending
if gT!=0{goto a
}
if 0<eI{goto dh
}
bV=int32(uint32(eI)>>30)&2
di:if bV==0{goto r
}
switch bV-3{case 0,1,2,3:goto dj
case 4:goto dk
default:c=k
goto b
}
e:x=bk
goto d
dd:bj=0
goto l
dj:base.Wasm_trap_unreachable()
for{}
dk:gZ=Fn18127(m,l5,3,0)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
c=1
goto b
cV:d1= *_i32(a,uint32(l0)+8)
if 0<d1{goto dl
}
eh=bl
dm:if bm!=0{goto dn
}
ei=0
do:bG=ei
goto p
dl:gl= *_i32(a,uint32(l0))
bo=gl
y=bn
d2=bl
d3=d1
d4=bl
dp:if y!=0{goto dq
}
bp= -1
dr:d5=0
d6=16
bq= *_i32(a,uint32(bo))
br=int32(uint32(bq)>>(uint(d6)%32))
if br!=0{goto ds
}
d7=d5
dt:d8=0
if br!=0{goto du
}
bs=bq
dv:bt=int32(uint32(bs)>>8)
if bt!=0{goto dw
}
d9=d8
dx:if bt!=0{goto dy
}
bu=bs
dz:bv=int32(uint32(bu)>>4)
if bv!=0{goto dA
}
ea=0
dB:if bv!=0{goto dC
}
bw=bu
dD:bx=int32(uint32(bw)>>2)
if bx!=0{goto dE
}
eb=0
dF:if bx!=0{goto dG
}
ec=bw
dH:if y!=0{goto dI
}
ed=d7|base.B2i32(bq!=d8)|d9|ea|eb+base.B2i32(1<uint32(ec))
dJ:ee=(bp^-1)&32+d2+ed
ef=1
eg=d3-ef
if eg!=0{bo=bo+4
y=y-ef
d2=ee
d3=eg
d4=bp
goto dp
}
eh=ee
goto dm
dq:bp=d4
goto dr
ds:d7=d6
goto dt
du:bs=br
goto dv
dw:d9=8
goto dx
dy:bu=bt
goto dz
dA:ea=4
goto dB
dC:bw=bv
goto dD
dE:eb=2
goto dF
dG:ec=bx
goto dH
dI:ed=d5
goto dJ
dn:ei=eh
goto do
cW:bG=0
goto p
cX:el=ek
goto cY
cZ:bA=bz
goto c0
c1:em=8
goto c2
c3:bC=bB
goto c4
c5:en=4
goto c6
c7:bE=bD
goto c8
c9:eo=2
goto da
db:ep=bF
goto dc
r:eJ=d0-1
if eJ==0{goto dK
}
gX=Fn17348(m,l0,l0,dS)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if gX!=0{d0=eJ
goto cU
}
c=k
goto b
de:if l4!=0{goto dL
}
s:eH=0
goto dg
dL:er= *_i32(a,uint32(l4)+36)
if er!=0{goto dM
}
gw= *_i32(a,uint32(l4)+24)
es=gw-1
*_i32(a,uint32(l4)+24)=es
bH= *_i32(a,uint32(l4)+32)
gx= *_i32(a,uint32(l4)+20)
z= *_i32(a,uint32(gx+es<<2))
if uint32(bH)<=uint32(z){goto t
}
et= *_i32(a,uint32(l4)+12)
A=bH-z
*_i32(a,uint32(l4)+12)=et-A
bI=1
bJ=(et-bI)&15
if A&bI==0{bK=A
bL=bJ
goto u
}
eu=1
ev=A-eu
if bJ!=0{bK=ev
bL=bJ-eu
goto u
}
gy= *_i32(a,uint32(l4)+4)
gz= *_i32(a,uint32(gy)+320)
*_i32(a,uint32(l4)+4)=gz
bK=ev
bL=15
u:if bH==z+bI{goto t
}
bM=bL
ew=bK
dN:if bM==0{goto dO
}
bN=bM-1
dP:if bN!=0{goto dQ
}
gC= *_i32(a,uint32(l4)+4)
gD= *_i32(a,uint32(gC)+320)
*_i32(a,uint32(l4)+4)=gD
ex=15
dR:ey=ew-2
if ey!=0{bM=ex
ew=ey
goto dN
}
t: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=z
goto s
dM: *_i32(a,uint32(l4)+36)=er-1
goto s
dO:gA= *_i32(a,uint32(l4)+4)
gB= *_i32(a,uint32(gA)+320)
*_i32(a,uint32(l4)+4)=gB
bN=15
goto dP
dQ:ex=bN-1
goto dR
df:ez= *_i32(a,uint32(l4)+36)
if ez!=0{goto dS
}
gL= *_i32(a,uint32(l4)+24)
eA=gL-1
*_i32(a,uint32(l4)+24)=eA
bO= *_i32(a,uint32(l4)+32)
gM= *_i32(a,uint32(l4)+20)
B= *_i32(a,uint32(gM+eA<<2))
if uint32(bO)<=uint32(B){goto v
}
eB= *_i32(a,uint32(l4)+12)
C=bO-B
*_i32(a,uint32(l4)+12)=eB-C
bP=1
bQ=(eB-bP)&15
if C&bP==0{bR=C
bS=bQ
goto w
}
eC=1
eD=C-eC
if bQ!=0{bR=eD
bS=bQ-eC
goto w
}
gN= *_i32(a,uint32(l4)+4)
gO= *_i32(a,uint32(gN)+320)
*_i32(a,uint32(l4)+4)=gO
bR=eD
bS=15
w:if bO==B+bP{goto v
}
bT=bS
eE=bR
dT:if bT==0{goto dU
}
bU=bT-1
dV:if bU!=0{goto dW
}
gR= *_i32(a,uint32(l4)+4)
gS= *_i32(a,uint32(gR)+320)
*_i32(a,uint32(l4)+4)=gS
eF=15
dX:eG=eE-2
if eG!=0{bT=eF
eE=eG
goto dT
}
v: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=B
goto q
dS: *_i32(a,uint32(l4)+36)=ez-1
goto q
dU:gP= *_i32(a,uint32(l4)+4)
gQ= *_i32(a,uint32(gP)+320)
*_i32(a,uint32(l4)+4)=gQ
bU=15
goto dV
dW:eF=bU-1
goto dX
dh:bV=7
goto di
dK:Fn17928(m)
a=m.M
gU=m.ExcPending
if gU!=0{goto a
}
Fn17929(m,9134867,437,8931041)
a=m.M
gV=m.ExcPending
if gV!=0{goto a
}
eK=0
Fn17930(m,3,121,eK,eK)
a=m.M
gW=m.ExcPending
if gW!=0{goto a
}
c=k
goto b
bg:eL= *_i32(a,uint32(l4)+36)
if eL!=0{goto dY
}
g2= *_i32(a,uint32(l4)+24)
eM=g2-1
*_i32(a,uint32(l4)+24)=eM
bW= *_i32(a,uint32(l4)+32)
g3= *_i32(a,uint32(l4)+20)
D= *_i32(a,uint32(g3+eM<<2))
if uint32(bW)<=uint32(D){goto x
}
eN= *_i32(a,uint32(l4)+12)
E=bW-D
*_i32(a,uint32(l4)+12)=eN-E
bX=1
bY=(eN-bX)&15
if E&bX==0{bZ=E
b0=bY
goto y
}
eO=1
eP=E-eO
if bY!=0{bZ=eP
b0=bY-eO
goto y
}
g4= *_i32(a,uint32(l4)+4)
g5= *_i32(a,uint32(g4)+320)
*_i32(a,uint32(l4)+4)=g5
bZ=eP
b0=15
y:if bW==D+bX{goto x
}
b1=b0
eQ=bZ
dZ:if b1==0{goto d0
}
b2=b1-1
d1:if b2!=0{goto d2
}
g8= *_i32(a,uint32(l4)+4)
g9= *_i32(a,uint32(g8)+320)
*_i32(a,uint32(l4)+4)=g9
eR=15
d3:eS=eQ-2
if eS!=0{b1=eR
eQ=eS
goto dZ
}
x: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=D
goto n
dY: *_i32(a,uint32(l4)+36)=eL-1
goto n
d0:g6= *_i32(a,uint32(l4)+4)
g7= *_i32(a,uint32(g6)+320)
*_i32(a,uint32(l4)+4)=g7
b2=15
goto d1
d2:eR=b2-1
goto d3
bh:eT= *_i32(a,uint32(l4)+36)
if eT!=0{goto d4
}
he= *_i32(a,uint32(l4)+24)
eU=he-1
*_i32(a,uint32(l4)+24)=eU
b3= *_i32(a,uint32(l4)+32)
hf= *_i32(a,uint32(l4)+20)
F= *_i32(a,uint32(hf+eU<<2))
if uint32(b3)<=uint32(F){goto z
}
eV= *_i32(a,uint32(l4)+12)
G=b3-F
*_i32(a,uint32(l4)+12)=eV-G
b4=1
b5=(eV-b4)&15
if G&b4==0{b6=G
b7=b5
goto A
}
eW=1
eX=G-eW
if b5!=0{b6=eX
b7=b5-eW
goto A
}
hg= *_i32(a,uint32(l4)+4)
hh= *_i32(a,uint32(hg)+320)
*_i32(a,uint32(l4)+4)=hh
b6=eX
b7=15
A:if b3==F+b4{goto z
}
b8=b7
eY=b6
d5:if b8==0{goto d6
}
b9=b8-1
d7:if b9!=0{goto d8
}
hk= *_i32(a,uint32(l4)+4)
hl= *_i32(a,uint32(hk)+320)
*_i32(a,uint32(l4)+4)=hl
eZ=15
d9:e0=eY-2
if e0!=0{b8=eZ
eY=e0
goto d5
}
z: *_i32(a,uint32(l4)+40)=0
*_i32(a,uint32(l4)+32)=F
goto o
d4: *_i32(a,uint32(l4)+36)=eT-1
goto o
d6:hi= *_i32(a,uint32(l4)+4)
hj= *_i32(a,uint32(hi)+320)
*_i32(a,uint32(l4)+4)=hj
b9=15
goto d7
d8:eZ=b9-1
goto d9
}
func Fn19654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,ab,b,ac,ad,ae,af,ag,ah,ai,aj,ak,al,y,am,z int32
var g,s,l,an,ao,ap,e,t,aq,ar,as,at,au,av,aw,ax int32
var ay,az,A,aA,aB,B,aC,aD,C,aE,D,h,u,n,aF,aG int32
var aH,d,v,aI,aJ,aK,aL,aM,aN,aO,aP,E,aQ,aR,F,aS int32
var aT,aU,aV,aW,G,aX,H,i,w,o,aY,aZ,a0,p,a1,a2 int32
var a3,a4,I,a5,a6,J,K,a7,L,a8,a9,ba,N,bb,O,P int32
var j,x,q,bc,bd,be,k,bf,bg,r,bh,bi,bj,Q,R,S int32
var T,bk,bl,U,V,bm,W,X,bn,Y,Z,bo,aa,c int32
_=bi
f=0
ab=m.G0
b=ab-320
m.G0=b
ac= *_i32(a,uint32(l1))
if ac!=0{goto k
}
l:y= *_i32(a,uint32(l1)+4)
if y==0{goto m
}
am= *_i32(a,uint32(y))
z=am
n:if z<=0{c=1
goto b
}
g=f
o:s= *_i32(a,uint32(l1)+4)
l=0
if s==l{e=l
goto c
}
if g<0{e=l
goto c
}
an= *_i32(a,uint32(s))
if an<=g{e=l
goto c
}
ao= *_i32(a,uint32(s)+4)
ap= *_i32(a,uint32(ao+g<<2))
e=ap
c:t=g+1
*_i32(a,uint32(b)+152)=t
*_i32(a,uint32(b)+148)=9844351
*_i32(a,uint32(b)+144)=l3
aq=Fn17237(m,l2,9792671,b+144)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq<=0{goto p
}
as= *_i32(a,uint32(e))
if as!=0{goto q
}
r:B= *_i32(a,uint32(e)+4)
if B==0{goto h
}
aC=Fn19655(m,B,l2,l3+2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto h
}
c=0
b:m.G0=b+320
return c
k: *_i32(a,uint32(b)+180)=9844351
*_i32(a,uint32(b)+176)=l3
ad=Fn17237(m,l2,9791240,b+176)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<=0{c=f
goto b
}
*_i32(a,uint32(b)+164)=9844351
*_i32(a,uint32(b)+160)=l3
af=Fn17237(m,l2,9717760,b+160)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af<=0{c=f
goto b
}
ah= *_i32(a,uint32(l1))
ai=Fn19745(m,l2,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai<=0{c=f
goto b
}
ak=Fn17237(m,l2,9843598,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak<=0{c=f
goto b
}
goto l
a:return 0
m:z= -1
goto n
s:c=1
goto b
p:c=0
goto b
q: *_i32(a,uint32(b)+132)=9844351
*_i32(a,uint32(b)+128)=l3
at=Fn17237(m,l2,9791264,b+128)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{goto t
}
*_i32(a,uint32(b)+116)=9844351
*_i32(a,uint32(b)+112)=l3
av=Fn17237(m,l2,9717978,b+112)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av<=0{goto u
}
ax= *_i32(a,uint32(e))
ay=Fn19745(m,l2,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<=0{goto v
}
A=0
aA=Fn17237(m,l2,9843598,A)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA<=0{c=A
goto b
}
goto r
t:c=0
goto b
u:c=0
goto b
v:c=0
goto b
h:C= *_i32(a,uint32(e)+8)
if C==0{goto w
}
aE= *_i32(a,uint32(C))
D=aE
x:if 0<D{goto y
}
z:Z= *_i32(a,uint32(l1)+4)
if Z==0{goto A
}
bo= *_i32(a,uint32(Z))
aa=bo
B:if t<aa{g=t
goto o
}
goto s
w:D= -1
goto x
y:h=0
C:u= *_i32(a,uint32(e)+8)
n=0
if u==n{d=n
goto d
}
if h<0{d=n
goto d
}
aF= *_i32(a,uint32(u))
if aF<=h{d=n
goto d
}
aG= *_i32(a,uint32(u)+4)
aH= *_i32(a,uint32(aG+h<<2))
d=aH
d:v=h+1
*_i32(a,uint32(b)+104)=v
*_i32(a,uint32(b)+100)=9844351
*_i32(a,uint32(b)+96)=l3
aI=Fn17237(m,l2,9792686,b+96)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI<=0{goto D
}
aK= *_i32(a,uint32(d)+12)
if aK!=0{goto E
}
F:F= *_i32(a,uint32(d))
if F==0{goto i
}
aS=Fn19655(m,F,l2,l3+4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{goto i
}
c=0
goto b
D:c=0
goto b
E: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=l3
aL=Fn17237(m,l2,9612988,b+80)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<=0{goto G
}
aN= *_i32(a,uint32(d)+12)
aO=Fn19520(m,l2,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<=0{goto H
}
E=0
aQ=Fn17237(m,l2,9843598,E)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ<=0{c=E
goto b
}
goto F
G:c=0
goto b
H:c=0
goto b
i:aU= *_i32(a,uint32(d)+4)
if aU==0{goto e
}
*_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=l3
aV=Fn17237(m,l2,9792058,b- -64)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV<=0{goto I
}
G= *_i32(a,uint32(d)+4)
if G==0{goto J
}
aX= *_i32(a,uint32(G))
H=aX
K:if H<=0{goto e
}
i=0
L:w= *_i32(a,uint32(d)+4)
o=0
if w==o{p=o
goto f
}
if i<0{p=o
goto f
}
aY= *_i32(a,uint32(w))
if aY<=i{p=o
goto f
}
aZ= *_i32(a,uint32(w)+4)
a0= *_i32(a,uint32(aZ+i<<2))
p=a0
f: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l3
a1=Fn17237(m,l2,9717993,b+48)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1<=0{goto M
}
a3=Fn19520(m,l2,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if 0<a3{goto N
}
c=0
goto b
e:a8= *_i32(a,uint32(d)+8)
if a8==0{goto j
}
*_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l3
a9=Fn17237(m,l2,9792166,b+32)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9<=0{goto O
}
N= *_i32(a,uint32(d)+8)
if N==0{goto P
}
bb= *_i32(a,uint32(N))
O=bb
Q:if O<=0{goto j
}
P=0
j=P
R:x= *_i32(a,uint32(d)+8)
q=0
if x==q{k=q
goto g
}
if j<0{k=q
goto g
}
bc= *_i32(a,uint32(x))
if bc<=j{k=q
goto g
}
bd= *_i32(a,uint32(x)+4)
be= *_i32(a,uint32(bd+j<<2))
k=be
g:bf=Fn19065(m,k)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
r=Fn19058(m,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn19064(m,b+192,128,k,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Q=9844351
*_i32(a,uint32(b)+4)=Q
if r!=0{goto S
}
R=Q
T: *_i32(a,uint32(b+20))=R
*_i32(a,uint32(b+16))=b+192
*_i32(a,uint32(b))=l3
if r!=0{goto U
}
S=9844351
V: *_i32(a,uint32(b)+12)=S
if r!=0{goto W
}
T=9844351
X: *_i32(a,uint32(b)+8)=T
bk=Fn17237(m,l2,9732685,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk<=0{c=P
goto b
}
U=j+1
V= *_i32(a,uint32(d)+8)
if V==0{goto Y
}
bm= *_i32(a,uint32(V))
W=bm
Z:if U<W{j=U
goto R
}
j:X= *_i32(a,uint32(e)+8)
if X==0{goto aa
}
bn= *_i32(a,uint32(X))
Y=bn
ab:if v<Y{h=v
goto C
}
goto z
I:c=0
goto b
J:H= -1
goto K
M:c=0
goto b
N:I=0
a5=Fn17237(m,l2,9843598,I)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5<=0{c=I
goto b
}
J=i+1
K= *_i32(a,uint32(d)+4)
if K==0{goto ac
}
a7= *_i32(a,uint32(K))
L=a7
ad:if L<=J{goto e
}
i=J
goto L
ac:L= -1
goto ad
O:c=0
goto b
P:O= -1
goto Q
S:R=9560404
goto T
U:S=9560758
goto V
W:T=r
goto X
Y:W= -1
goto Z
aa:Y= -1
goto ab
A:aa= -1
goto B
}
func Fn20683(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,a4,n,an,ao,e,o,p,j,q,s,r,t,u,v,a5 int32
var a6,a7,a8,a9,ap,ba,aq,C,bb,bc,bd,w,x,y,c,z int32
var d,f,k,ar,as,at,be,bf,au,bg,av,bh,bi,P,aw,bj int32
var B,bk,bl,D,bm,bn,ax,bo,ay,bp,bq,Q,br,az,A,bs int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,R,g,E,S,bD,T int32
var bE,aA,aB,bF,aC,F,U,bG,V,bH,aD,aE,bI,aF,G,W int32
var bJ,X,bK,aG,aH,bL,aI,H,Y,bM,Z,bN,aJ,aK,bO,aL int32
var I,aa,bP,ab,bQ,aM,aN,bR,aO,J,ac,bS,ad,bT,aP,aQ int32
var bU,aR,K,ae,bV,af,bW,aS,aT,bX,aU,L,ag,bY,ah,bZ int32
var aV,aW,b0,aX,N,ai,b1,aj,b2,aY,aZ,b3,a0,O,ak,b4 int32
var al,b5,a1,a2,b6,a3,h,i,am,b7,b8,b9,ca,cb,b int32
l=0
a4=m.G0
n=a4-32
m.G0=n
if l0==l{goto e
}
an=1
if l1==0{b=an
goto b
}
ao= *_i32(a,uint32(l1))
if ao==0{b=an
goto b
}
e=l1
o=l
p=0
j=ao
q=l
s=l
r=l
t=l
u=l
v=l
k:a5=int32(*_u8(a,uint32(j)))
switch a5-99{case 0:goto l
case 1:goto m
default:w=o
x=p
y=q
c=s
z=r
d=t
f=u
k=v
case 13:goto n
}
d:ar=e+20
as= *_i32(a,uint32(ar))
if as!=0{e=ar
o=w
p=x
j=as
q=y
s=c
r=z
t=d
u=f
v=k
goto k
}
if k==0{goto i
}
*_i32(a,uint32(n)+28)=l0+16
at=l0+272
be=Fn18914(m,k,n+28,255,at)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto i
}
au=0
*_i32(a,uint32(at))=au
b=au
b:m.G0=n+32
return b
e:b=0
goto b
f:Fn17928(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn17929(m,9108902,C,8672389)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(n)+16)=j
Fn17930(m,57,252,9040380,n+16)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto e
o:if r==0{w=o
x=p
y=q
c=e
z=e
d=t
f=u
k=v
goto d
}
C=152
goto f
g:w=o
x=p
y=q
c=s
z=r
d=t
f=u
k=v
goto d
n:a8=int32(*_u8(a,uint32(j)+1))
switch a8-114{case 0:goto p
default:w=o
x=p
y=q
c=s
z=r
d=t
f=u
k=v
goto d
case 3:goto q
}
m:a7=Fn37990(m,8464904,j+1)
a=m.M
if a7!=0{goto g
}
if o==0{w=e
x=p
y=q
c=s
z=r
d=e
f=u
k=v
goto d
}
C=126
goto f
l:a6=Fn37990(m,8847668,j+1)
a=m.M
if a6!=0{goto g
}
if p==0{w=o
x=e
y=q
c=s
z=r
d=t
f=u
k=e
goto d
}
C=115
goto f
q:ap=int32(*_u8(a,uint32(j)+2))
if ap!=98{goto r
}
ba=int32(*_u8(a,uint32(j)+3))
aq=0-ba
s:if aq==0{goto o
}
goto g
p:a9=Fn37990(m,8594315,j+2)
a=m.M
if a9!=0{goto g
}
if q==0{w=o
x=p
y=e
c=s
z=r
d=t
f=e
k=v
goto d
}
C=141
goto f
r:aq=98-ap
goto s
a:return 0
i:if f==0{goto j
}
bg= *_i32(a,uint32(f)+4)
if bg!=4{goto e
}
av= *_i32(a,uint32(f)+8)
bh= *_i32(a,uint32(l0)+4)
Fn18829(m,bh,9119672,149)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
P=0
*_i32(a,uint32(l0)+4)=P
if av==P{goto j
}
aw=Fn18840(m,av,9119672,152)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(l0)+4)=aw
if aw==0{b=P
goto b
}
j:if c!=0{goto t
}
u:if d==0{goto v
}
bC= *_i32(a,uint32(d)+4)
if bC!=4{b=0
goto b
}
R=64
g= *_i32(a,uint32(d)+8)
E=g
S=9380554
w:bD=int32(*_i8(a,uint32(E)))
T=Fn18778(m,bD)
a=m.M
bE=int32(*_i8(a,uint32(S)))
aA=Fn18778(m,bE)
a=m.M
if T!=aA{aC=aA
goto x
}
aB=1
bF=int32(*_u8(a,uint32(E)))
if bF!=0{E=E+aB
S=S+aB
goto w
}
aC=T
x:if T-aC==0{h=R
i=24557985
goto c
}
F=g
U=9369189
y:bG=int32(*_i8(a,uint32(F)))
V=Fn18778(m,bG)
a=m.M
bH=int32(*_i8(a,uint32(U)))
aD=Fn18778(m,bH)
a=m.M
if V!=aD{aF=aD
goto z
}
aE=1
bI=int32(*_u8(a,uint32(F)))
if bI!=0{F=F+aE
U=U+aE
goto y
}
aF=V
z:if V-aF==0{goto A
}
G=g
W=9394478
B:bJ=int32(*_i8(a,uint32(G)))
X=Fn18778(m,bJ)
a=m.M
bK=int32(*_i8(a,uint32(W)))
aG=Fn18778(m,bK)
a=m.M
if X!=aG{aI=aG
goto C
}
aH=1
bL=int32(*_u8(a,uint32(G)))
if bL!=0{G=G+aH
W=W+aH
goto B
}
aI=X
C:if X-aI==0{goto D
}
H=g
Y=9380586
E:bM=int32(*_i8(a,uint32(H)))
Z=Fn18778(m,bM)
a=m.M
bN=int32(*_i8(a,uint32(Y)))
aJ=Fn18778(m,bN)
a=m.M
if Z!=aJ{aL=aJ
goto F
}
aK=1
bO=int32(*_u8(a,uint32(H)))
if bO!=0{H=H+aK
Y=Y+aK
goto E
}
aL=Z
F:if Z-aL==0{goto G
}
I=g
aa=9392443
H:bP=int32(*_i8(a,uint32(I)))
ab=Fn18778(m,bP)
a=m.M
bQ=int32(*_i8(a,uint32(aa)))
aM=Fn18778(m,bQ)
a=m.M
if ab!=aM{aO=aM
goto I
}
aN=1
bR=int32(*_u8(a,uint32(I)))
if bR!=0{I=I+aN
aa=aa+aN
goto H
}
aO=ab
I:if ab-aO==0{goto J
}
J=g
ac=9409776
K:bS=int32(*_i8(a,uint32(J)))
ad=Fn18778(m,bS)
a=m.M
bT=int32(*_i8(a,uint32(ac)))
aP=Fn18778(m,bT)
a=m.M
if ad!=aP{aR=aP
goto L
}
aQ=1
bU=int32(*_u8(a,uint32(J)))
if bU!=0{J=J+aQ
ac=ac+aQ
goto K
}
aR=ad
L:if ad-aR==0{h=R
i=24557908
goto c
}
K=g
ae=9394623
M:bV=int32(*_i8(a,uint32(K)))
af=Fn18778(m,bV)
a=m.M
bW=int32(*_i8(a,uint32(ae)))
aS=Fn18778(m,bW)
a=m.M
if af!=aS{aU=aS
goto N
}
aT=1
bX=int32(*_u8(a,uint32(K)))
if bX!=0{K=K+aT
ae=ae+aT
goto M
}
aU=af
N:if af-aU==0{goto O
}
L=g
ag=9380731
P:bY=int32(*_i8(a,uint32(L)))
ah=Fn18778(m,bY)
a=m.M
bZ=int32(*_i8(a,uint32(ag)))
aV=Fn18778(m,bZ)
a=m.M
if ah!=aV{aX=aV
goto Q
}
aW=1
b0=int32(*_u8(a,uint32(L)))
if b0!=0{L=L+aW
ag=ag+aW
goto P
}
aX=ah
Q:if ah-aX==0{goto R
}
N=g
ai=9392588
S:b1=int32(*_i8(a,uint32(N)))
aj=Fn18778(m,b1)
a=m.M
b2=int32(*_i8(a,uint32(ai)))
aY=Fn18778(m,b2)
a=m.M
if aj!=aY{a0=aY
goto T
}
aZ=1
b3=int32(*_u8(a,uint32(N)))
if b3!=0{N=N+aZ
ai=ai+aZ
goto S
}
a0=aj
T:if aj-a0==0{goto U
}
O=g
ak=9409921
V:b4=int32(*_i8(a,uint32(O)))
al=Fn18778(m,b4)
a=m.M
b5=int32(*_i8(a,uint32(ak)))
a1=Fn18778(m,b5)
a=m.M
if al!=a1{a3=a1
goto W
}
a2=1
b6=int32(*_u8(a,uint32(O)))
if b6!=0{O=O+a2
ak=ak+a2
goto V
}
a3=al
W:if al-a3!=0{am=0
goto X
}
h=R
i=24557963
c: *_i32(a,uint32(l0+348))=11
*_i32(a,uint32(l0+344))=i
*_i32(a,uint32(l0+352))=h
am=1
X:if am!=0{goto Y
}
Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9119672,232,8567646)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(d)+8)
*_i32(a,uint32(n))=ca
Fn17930(m,57,122,9029729,n)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto e
t:B=0
bk= *_i32(a,uint32(c)+4)
if bk!=5{b=B
goto b
}
bl= *_i32(a,uint32(c)+8)
D= *_i32(a,uint32(c)+12)
if D==1312{goto h
}
if D==1952{goto h
}
if D==2592{goto h
}
Fn17928(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn17929(m,9119672,175,8414030)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ax=0
Fn17930(m,57,105,ax,ax)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
b=B
goto b
h:ay= *_i32(a,uint32(l0)+12)
if ay==0{goto Z
}
az=ay
aa:A=Fn17984(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if A==0{b=B
goto b
}
bt=Fn17991(m,A,az)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{goto ab
}
ac:Fn17985(m,A)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
b=B
goto b
Z:bp= *_i32(a,uint32(l0))
bq= *_i32(a,uint32(l0)+4)
Q=Fn18003(m,bp,9376737,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(l0)+12)=Q
if Q==0{b=B
goto b
}
az=Q
goto aa
ad:by=Fn17995(m,A,l0+276,64)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn17985(m,A)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if by==0{goto e
}
bB= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+340)=bB
goto u
ab:bv=Fn17992(m,A,bl,D)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv!=0{goto ad
}
goto ac
v:b=1
goto b
A:h=32
i=24557974
goto c
D:h=28
i=24557919
goto c
G:h=32
i=24557886
goto c
J:h=48
i=24557897
goto c
O:h=28
i=24557930
goto c
R:h=32
i=24557941
goto c
U:h=48
i=24557952
goto c
Y:b7= *_i32(a,uint32(l0)+352)
*_i32(a,uint32(l0)+356)=b7
b=am
goto b
}
func Fn21587(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,ag,E,N,c,g,k,s,t,l,n,o,p,q,u,v int32
var w,x,ah,ai,aj,ak,O,P,al,G,am,an,ao,F,ap,aq int32
var ar,y,d,e,z,A,B,C,D,h,i,j,r,Q,R,S int32
var as,T,U,at,au,V,av,W,X,aw,ax,H,ay,az,aA,aB int32
var aC,aD,aE,aF,I,aG,aH,aI,aJ,Y,aK,Z,aL,aM,aa,aN int32
var aO,aP,aQ,aR,aS,J,aT,aU,aV,aW,ab,aX,ac,aY,aZ,ad int32
var a0,a1,ae,a2,a3,a4,af,a5,a6,K,a7,a8,b int32
var L int64
f=0
ag=m.G0
E=ag-32
m.G0=E
if l0==f{goto n
}
if l1==0{goto h
}
N= *_i32(a,uint32(l1))
if N==0{goto h
}
c=l1
g=N
k=f
s=f
t=f
l=f
n=f
o=f
p=f
q=f
u=f
v=f
w=f
x=f
o:ah=int32(*_u8(a,uint32(g)))
switch ah-100{case 0:goto p
default:y=k
d=s
e=t
z=l
A=n
B=o
C=p
D=q
h=u
i=v
j=w
r=x
case 5:goto q
case 12:goto r
case 15:goto s
}
c:Q=c+20
R= *_i32(a,uint32(Q))
if R!=0{c=Q
g=R
k=y
s=d
t=e
l=z
n=A
o=B
p=C
q=D
u=h
v=i
w=j
x=r
goto o
}
S= *_i32(a,uint32(l0))
if S==0{goto t
}
as= *_i32(a,uint32(S)+4)
T=as
u:if h==0{goto i
}
U=l0+32
at=Fn20070(m,U,h,r,T)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto v
}
V= *_i32(a,uint32(U))
if V==0{goto w
}
av= *_i32(a,uint32(V)+12)
W=1
X=int32(uint32(av)>>(uint(W)%32))&W
x:if X==0{goto i
}
Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9135365,350,8568519)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
H=0
Fn17930(m,57,183,H,H)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=H
b:m.G0=E+32
return b
n:b=0
goto b
h:a8= *_i32(a,uint32(l0))
if a8!=0{}
y:b=1
goto b
d:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9112730,F,8674111)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(E))=g
Fn17930(m,57,252,9040380,E)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b=0
goto b
z:if l==0{y=k
d=s
e=c
z=c
A=n
B=o
C=p
D=q
h=u
i=v
j=w
r=x
goto c
}
F=112
goto d
e:y=k
d=s
e=t
z=l
A=n
B=o
C=p
D=q
h=u
i=v
j=w
r=x
goto c
s:ao=Fn37990(m,8498094,g+1)
a=m.M
if ao==0{goto z
}
goto e
r:ak=int32(*_u8(a,uint32(g)+1))
switch ak-97{case 0:goto A
default:y=k
d=s
e=t
z=l
A=n
B=o
C=p
D=q
h=u
i=v
j=w
r=x
goto c
case 10:goto B
case 17:goto C
}
q:aj=Fn37990(m,8661332,g+1)
a=m.M
if aj!=0{goto e
}
if p==0{y=k
d=s
e=t
z=l
A=n
B=o
C=c
D=q
h=u
i=c
j=w
r=x
goto c
}
F=63
goto d
p:ai=Fn37990(m,8464904,g+1)
a=m.M
if ai!=0{goto e
}
if k==0{y=c
d=s
e=t
z=l
A=n
B=o
C=p
D=q
h=c
i=v
j=w
r=x
goto c
}
F=52
goto d
C:an=Fn37990(m,8594315,g+2)
a=m.M
if an!=0{goto e
}
if n==0{y=k
d=s
e=t
z=l
A=c
B=o
C=p
D=q
h=u
i=v
j=w
r=c
goto c
}
F=100
goto d
B:am=Fn37990(m,9384666,g+2)
a=m.M
if am!=0{goto e
}
if o==0{y=k
d=s
e=t
z=l
A=n
B=c
C=p
D=q
h=u
i=v
j=c
r=x
goto c
}
F=89
goto d
A:O=int32(*_u8(a,uint32(g)+2))
if O!=115{goto D
}
P=int32(*_u8(a,uint32(g)+3))
if P!=115{goto E
}
al=int32(*_u8(a,uint32(g)+4))
G=al
j:if G!=0{goto e
}
if q==0{y=k
d=c
e=t
z=l
A=n
B=o
C=p
D=c
h=u
i=v
j=w
r=x
goto c
}
F=78
goto d
D:G=115-O
goto j
E:G=115-P
goto j
a:return 0
t:T=0
goto u
i:if j!=0{goto F
}
G:if d==0{goto f
}
aC= *_i32(a,uint32(l0)+40)
if aC==0{goto k
}
aD= *_i32(a,uint32(d)+12)
if aD!=0{goto k
}
Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9135365,369,8568519)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
I=0
Fn17930(m,57,254,I,I)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
b=I
goto b
v:b=0
goto b
w:X=0
goto x
F:az=Fn18895(m,j,E+28)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{aB= *_i32(a,uint32(E)+28)
*_i32(a,uint32(l0)+40)=base.B2i32(aB==0)
goto G
}
b=0
goto b
f:if e==0{goto g
}
aP= *_i32(a,uint32(l0)+40)
if aP==0{goto l
}
aQ= *_i32(a,uint32(e)+12)
if 15<aQ{goto l
}
Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9135365,294,9047072)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
J=0
Fn17930(m,57,112,J,J)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
b=J
goto b
k:aH= *_i32(a,uint32(l0)+4)
aI= *_i32(a,uint32(l0)+8)
Fn18831(m,aH,aI,9135365,203)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i64(a,uint32(l0)+4)=0
Y=l0+4
aK= *_i32(a,uint32(d)+12)
if aK==0{goto H
}
aM= *_i32(a,uint32(d)+8)
if aM==0{goto f
}
aa=0
aN=Fn18914(m,d,Y,aa,l0+8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{b=aa
goto b
}
goto f
H:Z=Fn18826(m,1,9135365,208)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(Y))=Z
if Z!=0{goto f
}
b=0
goto b
g:ae=1
if i==0{b=ae
goto b
}
a2=Fn18906(m,i,E+16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{goto I
}
L= *_i64(a,uint32(E)+16)
a4= *_i32(a,uint32(l0)+40)
if a4!=0{goto J
}
if L!=0{goto m
}
af=298
K:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9135365,af,9047072)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
K=0
Fn17930(m,57,123,K,K)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
b=K
goto b
l:aU= *_i32(a,uint32(l0)+12)
aV= *_i32(a,uint32(l0)+16)
Fn18831(m,aU,aV,9135365,203)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i64(a,uint32(l0)+12)=0
ab=l0+12
aX= *_i32(a,uint32(e)+12)
if aX==0{goto L
}
aZ= *_i32(a,uint32(e)+8)
if aZ==0{goto g
}
ad=0
a0=Fn18914(m,e,ab,ad,l0+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{b=ad
goto b
}
goto g
L:ac=Fn18826(m,1,9135365,208)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(ab))=ac
if ac!=0{goto g
}
b=0
goto b
I:b=0
goto b
m: *_i64(a,uint32(l0)+24)=L
b=ae
goto b
J:if 1000<=uint64(L){goto m
}
af=294
goto K
goto y
}
func Fn21605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,an,h,Q,c,i,o,p,v,w,q,r,s,t,x,u int32
var y,z,A,B,ao,ap,aq,R,S,T,ar,K,as,at,au,J int32
var av,aw,ax,C,D,e,f,E,F,G,H,g,I,j,k,l int32
var n,U,V,ay,az,aA,W,aB,X,aC,aD,Y,aE,aF,aG,aH int32
var aI,Z,aJ,aa,aK,aL,ab,aM,aN,L,aO,aP,ac,aQ,aR,ad int32
var aS,aT,ae,aU,aV,N,aW,af,aX,aY,ag,aZ,ah,a0,a1,a2 int32
var a3,ai,a4,a5,a6,O,a7,aj,b int32
var P,ak,al,am int64
d=0
an=m.G0
h=an-16
m.G0=h
if l0==d{goto j
}
if l1==0{goto f
}
Q= *_i32(a,uint32(l1))
if Q==0{goto f
}
c=l1
i=Q
o=d
p=d
v=d
w=d
q=d
r=d
s=d
t=d
x=d
u=d
y=d
z=d
A=d
B=d
k:ao=int32(*_u8(a,uint32(i)))
switch ao-109{case 0:goto l
case 1:goto m
default:C=o
D=p
e=v
f=w
E=q
F=r
G=s
H=t
g=x
I=u
j=y
k=z
l=A
n=B
case 3:goto n
case 5:goto o
case 6:goto p
}
c:U=c+20
V= *_i32(a,uint32(U))
if V!=0{c=U
i=V
o=C
p=D
v=e
w=f
q=E
r=F
s=G
t=H
x=g
u=I
y=j
z=k
A=l
B=n
goto k
}
if e==0{goto g
}
ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+12)
Fn18831(m,ay,az,9121190,151)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i64(a,uint32(l0)+8)=0
W=l0+8
aB= *_i32(a,uint32(e)+12)
if aB==0{goto q
}
aD= *_i32(a,uint32(e)+8)
if aD==0{goto g
}
Y=0
aE=Fn18914(m,e,W,Y,l0+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{b=Y
goto b
}
g:if f==0{goto h
}
aG= *_i32(a,uint32(l0)+16)
aH= *_i32(a,uint32(l0)+20)
Fn18831(m,aG,aH,9121190,151)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i64(a,uint32(l0)+16)=0
Z=l0+16
aJ= *_i32(a,uint32(f)+12)
if aJ==0{goto r
}
aL= *_i32(a,uint32(f)+8)
if aL==0{goto h
}
ab=0
aM=Fn18914(m,f,Z,ab,l0+20)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{b=ab
goto b
}
h:if k!=0{goto s
}
t:if n!=0{goto u
}
v:if l!=0{goto w
}
x:if j!=0{goto y
}
z:if g==0{goto f
}
N=0
aW= *_i32(a,uint32(g)+4)
if aW!=4{b=N
goto b
}
af= *_i32(a,uint32(g)+8)
aX= *_i32(a,uint32(l0)+4)
Fn18829(m,aX,9121190,178)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
if af!=0{goto A
}
B:ah=1
C:if ah==0{b=N
goto b
}
a0= *_i32(a,uint32(l0)+56)
Fn17981(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(l0)+4)
ai=Fn18003(m,a2,9376522,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l0)+56)=ai
if ai==0{goto D
}
aj=1
E:if aj==0{b=N
goto b
}
f:b=1
b:m.G0=h+16
return b
j:b=0
goto b
d:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9109586,J,8672463)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(h))=i
Fn17930(m,57,252,9040380,h)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b=0
goto b
F:if p==0{C=o
D=c
e=v
f=c
E=q
F=r
G=s
H=t
g=x
I=u
j=y
k=z
l=A
n=B
goto c
}
J=126
goto d
e:C=o
D=p
e=v
f=w
E=q
F=r
G=s
H=t
g=x
I=u
j=y
k=z
l=A
n=B
goto c
p:au=Fn37990(m,8498094,i+1)
a=m.M
if au==0{goto F
}
goto e
o:at=int32(*_u8(a,uint32(i)+1))
if at!=0{goto e
}
if q==0{C=o
D=p
e=v
f=w
E=c
F=r
G=s
H=t
g=x
I=u
j=y
k=z
l=A
n=c
goto c
}
J=115
goto d
n:R=int32(*_u8(a,uint32(i)+1))
switch R-97{case 0:goto G
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16:C=o
D=p
e=v
f=w
E=q
F=r
G=s
H=t
g=x
I=u
j=y
k=z
l=A
n=B
goto c
case 17:goto H
default:}
if R!=0{goto e
}
if r==0{C=o
D=p
e=v
f=w
E=q
F=c
G=s
H=t
g=x
I=u
j=y
k=z
l=c
n=B
goto c
}
J=102
goto d
m:aq=int32(*_u8(a,uint32(i)+1))
if aq!=0{goto e
}
if t==0{C=o
D=p
e=v
f=w
E=q
F=r
G=s
H=c
g=x
I=u
j=y
k=c
l=A
n=B
goto c
}
J=67
goto d
l:ap=Fn37990(m,8581030,i+1)
a=m.M
if ap!=0{goto e
}
if o==0{C=c
D=p
e=v
f=w
E=q
F=r
G=s
H=t
g=x
I=u
j=c
k=z
l=A
n=B
goto c
}
J=54
goto d
H:as=Fn37990(m,8594315,i+2)
a=m.M
if as!=0{goto e
}
if s==0{C=o
D=p
e=v
f=w
E=q
F=r
G=c
H=t
g=c
I=u
j=y
k=z
l=A
n=B
goto c
}
J=93
goto d
G:S=int32(*_u8(a,uint32(i)+2))
if S!=115{goto I
}
T=int32(*_u8(a,uint32(i)+3))
if T!=115{goto J
}
ar=int32(*_u8(a,uint32(i)+4))
K=ar
i:if K!=0{goto e
}
if u==0{C=o
D=p
e=c
f=w
E=q
F=r
G=s
H=t
g=x
I=c
j=y
k=z
l=A
n=B
goto c
}
J=82
goto d
I:K=115-S
goto i
J:K=115-T
goto i
a:return 0
q:X=Fn18826(m,1,9121190,156)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(W))=X
if X!=0{goto g
}
b=0
goto b
r:aa=Fn18826(m,1,9121190,156)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(Z))=aa
if aa!=0{goto h
}
b=0
goto b
s:L=0
aO=Fn18906(m,k,h+8)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{b=L
goto b
}
P= *_i64(a,uint32(h)+8)
if uint64(P)<2{b=L
goto b
}
if 1<uint64(base.I64_popcnt(P)){b=L
goto b
}
*_i64(a,uint32(l0)+24)=P
goto t
u:ac=0
aQ=Fn18906(m,n,h+8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{b=ac
goto b
}
ak= *_i64(a,uint32(h)+8)
if ak==0{b=ac
goto b
}
*_i64(a,uint32(l0)+32)=ak
goto v
w:ad=0
aS=Fn18906(m,l,h+8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{b=ad
goto b
}
al= *_i64(a,uint32(h)+8)
if al==0{b=ad
goto b
}
*_i64(a,uint32(l0)+40)=al
goto x
y:ae=0
aU=Fn18906(m,j,h+8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{b=ae
goto b
}
am= *_i64(a,uint32(h)+8)
if am==0{b=ae
goto b
}
*_i64(a,uint32(l0)+48)=am
goto z
A:ag=Fn18840(m,af,9121190,181)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+4)=ag
if ag==0{ah=0
goto C
}
goto B
D:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9121190,170,8464315)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
O=0
Fn17930(m,57,147,O,O)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
aj=O
goto E
}
func Fn21642(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,F,b,s,t,u,h,c,d,G,H,I,J,K,L,N int32
var O,P,Q,v,R,S,T,U,V,W,X,Y,Z,w,x,y int32
var aa,k,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var z,A,ap,l,aq,ar,as,at,au,av,aw,ax,ay,e,B,C int32
var az,aA,aB,n,o,p,q,j,D,aC,r,aD,aE,E,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,g int32
var i int64
f=0
F=m.G0
b=F-176
m.G0=b
if l0==f{g=f
goto c
}
i=0
*_i64(a,uint32(b)+168)=i
*_i64(a,uint32(b)+160)=i
*_i64(a,uint32(b)+152)=i
*_i64(a,uint32(b)+144)=i
*_i64(a,uint32(b)+136)=i
*_i64(a,uint32(b)+128)=i
s=0
if l1==s{n=f
o=f
p=s
goto d
}
t=0
u= *_i32(a,uint32(l1))
if u==t{n=f
o=f
p=t
goto d
}
h=l1
c=u
d=f
j:G=int32(*_u8(a,uint32(c)))
switch G-100{case 0:goto k
default:e=d
case 5:goto l
case 7:goto m
case 9:goto n
case 12:goto o
case 15:goto p
}
b:B=h+20
C= *_i32(a,uint32(B))
if C!=0{h=B
c=C
d=e
goto j
}
az= *_i32(a,uint32(b)+132)
aA= *_i32(a,uint32(b)+136)
aB= *_i32(a,uint32(b)+140)
n=az
o=aA
p=aB
d:q=l0+4
j=0
D= *_i32(a,uint32(l0))
if D==j{goto q
}
aC= *_i32(a,uint32(D)+4)
r=aC
r:aD=Fn20073(m,q,p,j,o,n,j,j,r)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{g=f
goto c
}
E= *_i32(a,uint32(q))
if E==0{goto e
}
aF= *_i32(a,uint32(E))
aG=Fn18466(m,aF,9369123)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==0{goto s
}
f: *_i32(a,uint32(l0)+44)=1
e:aM= *_i32(a,uint32(b)+144)
aN=Fn18926(m,aM,l0+32,l0+36)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{g=f
goto c
}
aP=Fn21645(m,l0,b+128,r)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g=aP
c:m.G0=b+176
return g
g: *_i32(a,uint32(b)+128)=h
e=d
goto b
p:ao=int32(*_u8(a,uint32(c)+1))
switch ao-97{case 0:goto t
default:e=d
goto b
case 4:goto u
}
o:aj=Fn37990(m,8594314,c+1)
a=m.M
if aj!=0{e=d
goto b
}
ak= *_i32(a,uint32(b)+132)
if ak!=0{goto v
}
*_i32(a,uint32(b)+132)=h
e=d
goto b
n:Y=int32(*_u8(a,uint32(c)+1))
if Y!=97{e=d
goto b
}
Z=int32(*_u8(a,uint32(c)+2))
if Z!=99{e=d
goto b
}
w=int32(*_u8(a,uint32(c)+3))
if w!=0{goto w
}
af= *_i32(a,uint32(b)+140)
if af!=0{goto x
}
*_i32(a,uint32(b)+140)=h
e=d
goto b
m:R=int32(*_u8(a,uint32(c)+1))
if R!=101{e=d
goto b
}
S=int32(*_u8(a,uint32(c)+2))
if S!=121{e=d
goto b
}
T=int32(*_u8(a,uint32(c)+3))
if T!=0{e=d
goto b
}
U= *_i32(a,uint32(b)+128)
if U==0{goto g
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9111711,107,8673367)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+32)=c
Fn17930(m,57,252,9040380,b+32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=f
goto c
l:N=Fn37990(m,8706198,c+1)
a=m.M
if N!=0{e=d
goto b
}
if 5<=d{goto y
}
*_i32(a,uint32(b+152+d<<2))=h
v=d+1
*_i32(a,uint32(b)+172)=v
e=v
goto b
k:H=Fn37990(m,8464904,c+1)
a=m.M
if H!=0{e=d
goto b
}
I= *_i32(a,uint32(b)+136)
if I==0{*_i32(a,uint32(b)+136)=h
e=d
goto b
}
Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9111711,62,8673367)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b))=c
Fn17930(m,57,252,9040380,b)
a=m.M
L=m.ExcPending
if L==0{g=f
goto c
}
a:return 0
y:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9111711,73,8673367)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+20)=5
*_i32(a,uint32(b)+16)=c
Fn17930(m,57,126,8590149,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g=f
goto c
w:if w!=108{e=d
goto b
}
x=int32(*_u8(a,uint32(c)+4))
if x!=101{goto z
}
y=int32(*_u8(a,uint32(c)+5))
if y!=110{goto A
}
aa=int32(*_u8(a,uint32(c)+6))
k=aa
h:if k!=0{e=d
goto b
}
ab= *_i32(a,uint32(b)+148)
if ab!=0{goto B
}
*_i32(a,uint32(b)+148)=h
e=d
goto b
z:k=101-x
goto h
A:k=110-y
goto h
B:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9111711,132,8673367)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+48)=c
Fn17930(m,57,252,9040380,b+48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
g=f
goto c
x:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9111711,141,8673367)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+64)=c
Fn17930(m,57,252,9040380,b- -64)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g=f
goto c
v:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9111711,154,8673367)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+80)=c
Fn17930(m,57,252,9040380,b+80)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
g=f
goto c
u:au=Fn37990(m,8510783,c+2)
a=m.M
if au!=0{e=d
goto b
}
av= *_i32(a,uint32(b)+128)
if av==0{goto g
}
Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9111711,180,8673367)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(b)+112)=c
Fn17930(m,57,252,9040380,b+112)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g=f
goto c
t:z=int32(*_u8(a,uint32(c)+2))
if z!=108{goto C
}
A=int32(*_u8(a,uint32(c)+3))
if A!=116{goto D
}
ap=int32(*_u8(a,uint32(c)+4))
l=ap
i:if l!=0{e=d
goto b
}
aq= *_i32(a,uint32(b)+144)
if aq!=0{goto E
}
*_i32(a,uint32(b)+144)=h
e=d
goto b
C:l=108-z
goto i
D:l=116-A
goto i
E:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9111711,169,8673367)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+96)=c
Fn17930(m,57,252,9040380,b+96)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
g=f
goto c
q:r=0
goto r
s:aI= *_i32(a,uint32(q))
aJ= *_i32(a,uint32(aI))
aK=Fn18466(m,aJ,9376787)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{goto e
}
goto f
goto f
}
func Fn21756(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,ec,ed,ee,g,ef,x,eg,eh,o,ei,ej,bN,ek,el,em int32
var bO,en,eo,ep,bP,eq,er,es,bQ,et,bR,eu,ev,y,ew,bS int32
var bT,bU,ex,bV,ey,ez,bW,bX,eA,eB,eC,eD,S,z,T,bY int32
var eE,c,bZ,A,h,eF,B,eG,b0,eH,eI,eJ,eK,U,l,b1 int32
var V,W,X,eL,b2,eM,Y,C,b3,b4,b5,Z,b6,b7,aa,ab int32
var b8,b9,ac,ad,ca,ae,af,cb,ag,ah,cc,cd,ce,cf,cg,ch int32
var ci,cj,eN,ai,ck,cl,aj,cm,ak,al,cn,am,an,co,ao,ap int32
var cp,cq,aq,ar,as,at,eO,cr,eP,au,D,cs,ct,cu,av,cv int32
var cw,aw,ax,cx,cy,ay,az,cz,aA,aB,cA,aC,aD,cB,cC,cD int32
var cE,cF,cG,cH,cI,eQ,aE,cJ,cK,aF,cL,aG,aH,cM,aI,aJ int32
var cN,aK,aL,cO,cP,aM,aN,aO,aP,eR,cQ,eS,aQ,E,cR,cS int32
var cT,aR,cU,cV,aS,aT,cW,cX,aU,aV,cY,aW,aX,cZ,aY,aZ int32
var c0,c1,c2,c3,c4,c5,c6,c7,eT,a0,c8,c9,a1,da,a2,a3 int32
var db,a4,a5,dc,a6,a7,dd,de,a8,a9,ba,bb,eU,df,eV,bc int32
var F,dg,dh,di,bd,dj,dk,be,bf,dl,dm,bg,bh,dn,bi,bj int32
var do,bk,bl,dp,dq,dr,ds,dt,du,dv,dw,eW,bm,dx,dy,bn int32
var dz,bo,bp,dA,bq,br,dB,bs,bt,dC,dD,bu,p,dE,dF,bv int32
var G,eX,q,dG,dH,dI,eY,eZ,bw,bx,dJ,dK,dL,dM,dN,H int32
var I,dO,J,dP,dQ,e0,e1,dR,e2,by,dS,n,e3,dT,K,dU int32
var L,e4,j,e5,e6,e7,e8,e9,fa,dV,fb,b,fc,bz,fd,d int32
var bA,fe,bB,ff,fg,fh,fi,fj,dW,bC,fk,fl,fm,e,fn,bD int32
var fo,bE,fp,fq,fr,fs,ft,dX,bF,fu,fv,fw,fx,fy,fz,r int32
var fA,i,fB,dY,fC,fD,fE,s,dZ,d0,bG,N,fF,t,d1,d2 int32
var d3,fG,fH,bH,bI,d4,d5,d6,d7,d8,O,P,d9,Q,R,u int32
var fI,fJ,fK,ea,fL,f,fM,bJ,fN,bK,fO,fP,fQ,fR,fS,eb int32
var bL,fT,fU,fV,fW,fX,bM,fY,v,w int32
var fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8,f9,ga,gb,gc,gd,ge int64
var gf,gg,gh,gi,gj,gk,gl,gm int64
_,_=fx,fW
k=0
ec=m.G0
ed=m.G4
if ec-ed<65536{goto y
}
ee=m.G0
g=ee-16
m.G0=g
if l1&7==0{goto z
}
if l1&4==0{y=1
goto k
}
if l2==1{goto A
}
eu=Fn18134(m,l0)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
y=base.B2i32(eu!=0)
k:ew=base.B2i32(l1&2==0)
bS=y&ew
if l1&2==0{z=bS
goto l
}
if y==0{z=bS
goto l
}
bT=0
*_i32(a,uint32(g)+12)=bT
*_i32(a,uint32(g)+8)=bT
bU=g+12
if bU!=0{goto B
}
C:bV=0
ey= *_i32(a,uint32(g)+12)
if ey==bV{S=bV
goto m
}
if l0==0{goto D
}
ez= *_i32(a,uint32(l0)+36)
bW=base.B2i32(3<ez)
E:bX= *_i32(a,uint32(g)+12)
if bW!=0{goto F
}
eC=Fn18135(m,l0,bX)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
S=eC
m:z=base.B2i32(S!=0)
l:if l1&1==0{K=z
goto n
}
if z==0{w=k
goto c
}
T=0
*_i32(a,uint32(g)+12)=T
*_i32(a,uint32(g)+8)=T
bY=g+8
if bY!=0{goto G
}
H:c= *_i32(a,uint32(g)+8)
if c==0{K=T
goto n
}
bZ=0
A=g+12
*_i32(a,uint32(A))=bZ
h=Fn17308(m)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
if h!=0{goto I
}
dT=bZ
J:K=base.B2i32(dT!=0)
n:dU=3
if l1&dU!=dU{goto K
}
if K==0{w=k
goto c
}
L=0
e4=m.G0
j=e4-16
m.G0=j
*_i32(a,uint32(j)+12)=L
*_i32(a,uint32(j)+8)=L
e5= *_i32(a,uint32(l0)+8)
if e5==L{v=k
goto d
}
e6= *_i32(a,uint32(l0)+16)
if e6==0{v=k
goto d
}
e7= *_i32(a,uint32(l0)+72)
if e7==0{v=k
goto d
}
e8= *_i32(a,uint32(l0)+68)
if e8==0{v=k
goto d
}
e9= *_i32(a,uint32(l0)+96)
Fn19011(m,e9,j+12,j+8)
a=m.M
fa=m.ExcPending
if fa!=0{goto a
}
dV= *_i32(a,uint32(j)+12)
fb= *_i32(a,uint32(j)+8)
b=Fn18827(m,100,9131449,92)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
if b!=0{goto L
}
M:if b==0{goto o
}
if b==0{goto p
}
fl= *_i32(a,uint32(b)+12)
if fl==0{goto p
}
*_i32(a,uint32(b)+8)=9276512
*_i32(a,uint32(b)+4)=9196190
*_i32(a,uint32(b))=8471782
fm=m.G0
e=fm-32
m.G0=e
fn= *_i32(a,uint32(b)+12)
if fn!=0{goto N
}
dX=0
O:Fn164(m,e+12)
a=m.M
bF=b+dX*20
fu= *_i32(a,uint32(e)+28)
*_i32(a,uint32(bF)+32)=fu
gd= *_i64(a,uint32(e)+20)
*_i64(a,uint32(bF)+24)=gd
ge= *_i64(a,uint32(e)+12)
*_i64(a,uint32(bF)+16)=ge
m.G0=e+32
fv= *_i32(a,uint32(b)+96)
fw= *_i32(a,uint32(b)+12)
fx=m.T0[fw].(func(*base.Module,int32,int32)int32)(m,b+16,fv)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
p:fz= *_i32(a,uint32(l0)+96)
r=Fn17281(m,fz)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
if r==0{goto o
}
i=Fn17308(m)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
if i==0{goto P
}
fC= *_i32(a,uint32(l0)+72)
fD=Fn18139(m,r,l0,fC,i)
a=m.M
fE=m.ExcPending
if fE!=0{goto a
}
if fD==0{Q=r
R=i
u=0
goto g
}
s= *_i32(a,uint32(l0)+68)
if s!=0{goto Q
}
dZ=0
R:if dZ==0{goto S
}
bG= *_i32(a,uint32(i)+12)
if bG!=0{goto T
}
N=1
U:fF= *_i32(a,uint32(s)+12)
if bG!=fF{O=N
goto e
}
t= *_i32(a,uint32(i)+4)
d1= *_i32(a,uint32(s)+4)
if d1<t{O=N
goto e
}
if bG!=0{goto V
}
d2= -1
W:if t<d1{goto q
}
if t<=0{goto X
}
d3=t<<2-4
fG= *_i32(a,uint32(i))
fH= *_i32(a,uint32(s))
bH=d3+fG
bI=fH+d3
d4=t+1
Y:d5= *_i32(a,uint32(bH))
d6= *_i32(a,uint32(bI))
if uint32(d6)<uint32(d5){O=N
goto e
}
if uint32(d5)<uint32(d6){goto q
}
d7=4
d8=d4-1
if 2<=d8{bH=bH-d7
bI=bI-d7
d4=d8
goto Y
}
P=0
h:Q=r
R=i
u=base.B2i32(P==0)
g:Fn17307(m,R)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
Fn17285(m,Q)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
if b==0{goto r
}
fK= *_i32(a,uint32(b)+12)
if fK==0{goto r
}
if u==1{goto Z
}
ea=8797594
aa: *_i32(a,uint32(b))=ea
fL=m.G0
f=fL-32
m.G0=f
fM= *_i32(a,uint32(b)+12)
if fM!=0{goto ab
}
eb=0
ac:Fn164(m,f+12)
a=m.M
bL=b+eb*20
fT= *_i32(a,uint32(f)+28)
*_i32(a,uint32(bL)+32)=fT
gl= *_i64(a,uint32(f)+20)
*_i64(a,uint32(bL)+24)=gl
gm= *_i64(a,uint32(f)+12)
*_i64(a,uint32(bL)+16)=gm
m.G0=f+32
fU= *_i32(a,uint32(b)+96)
fV= *_i32(a,uint32(b)+12)
fW=m.T0[fV].(func(*base.Module,int32,int32)int32)(m,b+16,fU)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
bM=8927351
*_i32(a,uint32(b)+8)=bM
*_i32(a,uint32(b)+4)=bM
*_i32(a,uint32(b))=bM
r:Fn18829(m,b,9131449,108)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
v=u
d:m.G0=j+16
w=base.B2i32(v!=0)
c:m.G0=g+16
return w
y:base.Wasm_trap_unreachable()
for{}
z:w=1
goto c
A:ef=m.G0
x=ef-16
m.G0=x
eg=Fn18133(m,l0,x+12)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg!=0{goto ad
}
bR=0
ae:m.G0=x+16
y=base.B2i32(bR!=0)
goto k
a:return 0
ad:o= *_i32(a,uint32(x)+12)
if o&1!=0{goto af
}
ag:if o&8!=0{goto ah
}
ai:if o&128!=0{goto aj
}
ak:if o&256!=0{goto al
}
am:bR=base.B2i32(o==0)
goto ae
af:Fn17928(m)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
Fn17929(m,9128153,37,8429706)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
bN=0
Fn17930(m,5,117,bN,bN)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
goto ag
ah:Fn17928(m)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
Fn17929(m,9128153,39,8429706)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
bO=0
Fn17930(m,5,120,bO,bO)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto ai
aj:Fn17928(m)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
Fn17929(m,9128153,41,8429706)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
bP=0
Fn17930(m,5,126,bP,bP)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
goto ak
al:Fn17928(m)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
Fn17929(m,9128153,43,8429706)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
bQ=0
Fn17930(m,5,103,bQ,bQ)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto am
B:ex= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(bU))=ex
goto C
D:bW=0
goto E
F:eA=Fn18136(m,l0,bX,g+8)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
S=eA
goto m
G:eE= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(bY))=eE
goto H
I:B= *_i32(a,uint32(l0)+12)
if B!=0{goto an
}
U=0
l= *_i32(a,uint32(l0)+8)
if l==U{n=U
goto b
}
b1= *_i32(a,uint32(l0)+64)
if b1==0{goto ao
}
a9=0
ba= *_i32(a,uint32(c)+4)
bb=ba-1
eU=int32(*_u8(a,uint32(c)+16))
if eU&4!=0{goto ap
}
if ba==0{goto aq
}
eW= *_i32(a,uint32(c))
bm= *_i32(a,uint32(eW+bb<<2))
dx=0
dy=16
bn=int32(uint32(bm)>>(uint(dy)%32))
if bn!=0{goto ar
}
dz=dx
as:if bn!=0{goto at
}
bo=bm
au:bp=int32(uint32(bo)>>8)
if bp!=0{goto av
}
dA=0
aw:if bp!=0{goto ax
}
bq=bo
ay:br=int32(uint32(bq)>>4)
if br!=0{goto az
}
dB=0
aA:if br!=0{goto aB
}
bs=bq
aC:bt=int32(uint32(bs)>>2)
if bt!=0{goto aD
}
dC=0
aE:if bt!=0{goto aF
}
dD=bs
aG:bu=bb<<5|base.B2i32(bm!=dx)|dz|dA|dB|dC+base.B2i32(1<uint32(dD))
s:n=base.B2i32(bu==b1)
b:Fn17307(m,h)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
dT=n
goto J
i:dP=0
*_i32(a,uint32(A))=dP
dQ=64
if J==dP{by=dQ
goto t
}
if c==0{by=dQ
goto t
}
e0=Fn17326(m,c,24142280)
a=m.M
if e0<0{goto aH
}
e1=Fn17326(m,c,J)
a=m.M
if e1<0{goto aI
}
dR=32
aJ:e2= *_i32(a,uint32(A))
by=dR|e2
t: *_i32(a,uint32(A))=by
dS=0
aK:n=base.B2i32(dS!=0)
goto b
aL:p= *_i32(a,uint32(l0)+12)
if p!=0{goto aM
}
dE=0
aN:if dE==0{goto aO
}
bv= *_i32(a,uint32(h)+12)
if bv!=0{goto aP
}
G=1
aQ:eX= *_i32(a,uint32(p)+12)
if bv!=eX{H=G
goto f
}
q= *_i32(a,uint32(h)+4)
dG= *_i32(a,uint32(p)+4)
if dG<q{H=G
goto f
}
if bv!=0{goto aR
}
dH= -1
aS:if q<dG{goto u
}
if q<=0{goto aT
}
dI=q<<2-4
eY= *_i32(a,uint32(h))
eZ= *_i32(a,uint32(p))
bw=dI+eY
bx=eZ+dI
dJ=q+1
aU:dK= *_i32(a,uint32(bw))
dL= *_i32(a,uint32(bx))
if uint32(dL)<uint32(dK){H=G
goto f
}
if uint32(dK)<uint32(dL){goto u
}
dM=4
dN=dJ-1
if 2<=dN{bw=bw-dM
bx=bx-dM
dJ=dN
goto aU
}
I=0
j:if I<0{goto aV
}
dO=B
aW:J=dO
goto i
an:if l0==0{goto aX
}
eG= *_i32(a,uint32(l0)+36)
b0=eG
aY:if b0==0{J=B
goto i
}
eH= *_i32(a,uint32(l0)+64)
if eH==0{J=B
goto i
}
eI= *_i32(a,uint32(l0)+64)
eJ=Fn17387(m,h,24142280,eI)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
if eJ!=0{goto aL
}
n=0
goto b
aX:b0=0
goto aY
ao:V=0
W= *_i32(a,uint32(l)+4)
X=W-1
eL=int32(*_u8(a,uint32(l)+16))
if eL&4!=0{goto aZ
}
if W==0{goto a0
}
eN= *_i32(a,uint32(l))
ai= *_i32(a,uint32(eN+X<<2))
ck=0
cl=16
aj=int32(uint32(ai)>>(uint(cl)%32))
if aj!=0{goto a1
}
cm=ck
a2:if aj!=0{goto a3
}
ak=ai
a4:al=int32(uint32(ak)>>8)
if al!=0{goto a5
}
cn=0
a6:if al!=0{goto a7
}
am=ak
a8:an=int32(uint32(am)>>4)
if an!=0{goto a9
}
co=0
ba:if an!=0{goto bb
}
ao=am
bc:ap=int32(uint32(ao)>>2)
if ap!=0{goto bd
}
cp=0
be:if ap!=0{goto bf
}
cq=ao
bg:aq=X<<5|base.B2i32(ai!=ck)|cm|cn|co|cp+base.B2i32(1<uint32(cq))
v:ar=0
as= *_i32(a,uint32(c)+4)
at=as-1
eO=int32(*_u8(a,uint32(c)+16))
if eO&4!=0{goto bh
}
if as==0{goto bi
}
eQ= *_i32(a,uint32(c))
aE= *_i32(a,uint32(eQ+at<<2))
cJ=0
cK=16
aF=int32(uint32(aE)>>(uint(cK)%32))
if aF!=0{goto bj
}
cL=cJ
bk:if aF!=0{goto bl
}
aG=aE
bm:aH=int32(uint32(aG)>>8)
if aH!=0{goto bn
}
cM=0
bo:if aH!=0{goto bp
}
aI=aG
bq:aJ=int32(uint32(aI)>>4)
if aJ!=0{goto br
}
cN=0
bs:if aJ!=0{goto bt
}
aK=aI
bu:aL=int32(uint32(aK)>>2)
if aL!=0{goto bv
}
cO=0
bw:if aL!=0{goto bx
}
cP=aK
by:aM=at<<5|base.B2i32(aE!=cJ)|cL|cM|cN|cO+base.B2i32(1<uint32(cP))
w:if aq<=aM{n=U
goto b
}
aN=0
aO= *_i32(a,uint32(c)+4)
aP=aO-1
eR=int32(*_u8(a,uint32(c)+16))
if eR&4!=0{goto bz
}
if aO==0{goto bA
}
eT= *_i32(a,uint32(c))
a0= *_i32(a,uint32(eT+aP<<2))
c8=0
c9=16
a1=int32(uint32(a0)>>(uint(c9)%32))
if a1!=0{goto bB
}
da=c8
bC:if a1!=0{goto bD
}
a2=a0
bE:a3=int32(uint32(a2)>>8)
if a3!=0{goto bF
}
db=0
bG:if a3!=0{goto bH
}
a4=a2
bI:a5=int32(uint32(a4)>>4)
if a5!=0{goto bJ
}
dc=0
bK:if a5!=0{goto bL
}
a6=a4
bM:a7=int32(uint32(a6)>>2)
if a7!=0{goto bN
}
dd=0
bO:if a7!=0{goto bP
}
de=a6
bQ:a8=aP<<5|base.B2i32(a0!=c8)|da|db|dc|dd+base.B2i32(1<uint32(de))
x:n=base.B2i32(1<a8)
goto b
aZ:b2= *_i32(a,uint32(l)+8)
if 0<b2{goto bR
}
ci=V
bS:if W!=0{goto bT
}
cj=0
bU:aq=cj
goto v
bR:eM= *_i32(a,uint32(l))
Y=eM
C=X
b3=V
b4=b2
b5=V
bV:if C!=0{goto bW
}
Z= -1
bX:b6=0
b7=16
aa= *_i32(a,uint32(Y))
ab=int32(uint32(aa)>>(uint(b7)%32))
if ab!=0{goto bY
}
b8=b6
bZ:b9=0
if ab!=0{goto b0
}
ac=aa
b1:ad=int32(uint32(ac)>>8)
if ad!=0{goto b2
}
ca=b9
b3:if ad!=0{goto b4
}
ae=ac
b5:af=int32(uint32(ae)>>4)
if af!=0{goto b6
}
cb=0
b7:if af!=0{goto b8
}
ag=ae
b9:ah=int32(uint32(ag)>>2)
if ah!=0{goto ca
}
cc=0
cb:if ah!=0{goto cc
}
cd=ag
cd:if C!=0{goto ce
}
ce=b8|base.B2i32(aa!=b9)|ca|cb|cc+base.B2i32(1<uint32(cd))
cf:cf=(Z^-1)&32+b3+ce
cg=1
ch=b4-cg
if ch!=0{Y=Y+4
C=C-cg
b3=cf
b4=ch
b5=Z
goto bV
}
ci=cf
goto bS
bW:Z=b5
goto bX
bY:b8=b7
goto bZ
b0:ac=ab
goto b1
b2:ca=8
goto b3
b4:ae=ad
goto b5
b6:cb=4
goto b7
b8:ag=af
goto b9
ca:cc=2
goto cb
cc:cd=ah
goto cd
ce:ce=b6
goto cf
bT:cj=ci
goto bU
a0:aq=0
goto v
a1:cm=cl
goto a2
a3:ak=aj
goto a4
a5:cn=8
goto a6
a7:am=al
goto a8
a9:co=4
goto ba
bb:ao=an
goto bc
bd:cp=2
goto be
bf:cq=ap
goto bg
bh:cr= *_i32(a,uint32(c)+8)
if 0<cr{goto cg
}
cH=ar
ch:if as!=0{goto ci
}
cI=0
cj:aM=cI
goto w
cg:eP= *_i32(a,uint32(c))
au=eP
D=at
cs=ar
ct=cr
cu=ar
ck:if D!=0{goto cl
}
av= -1
cm:cv=0
cw=16
aw= *_i32(a,uint32(au))
ax=int32(uint32(aw)>>(uint(cw)%32))
if ax!=0{goto cn
}
cx=cv
co:cy=0
if ax!=0{goto cp
}
ay=aw
cq:az=int32(uint32(ay)>>8)
if az!=0{goto cr
}
cz=cy
cs:if az!=0{goto ct
}
aA=ay
cu:aB=int32(uint32(aA)>>4)
if aB!=0{goto cv
}
cA=0
cw:if aB!=0{goto cx
}
aC=aA
cy:aD=int32(uint32(aC)>>2)
if aD!=0{goto cz
}
cB=0
cA:if aD!=0{goto cB
}
cC=aC
cC:if D!=0{goto cD
}
cD=cx|base.B2i32(aw!=cy)|cz|cA|cB+base.B2i32(1<uint32(cC))
cE:cE=(av^-1)&32+cs+cD
cF=1
cG=ct-cF
if cG!=0{au=au+4
D=D-cF
cs=cE
ct=cG
cu=av
goto ck
}
cH=cE
goto ch
cl:av=cu
goto cm
cn:cx=cw
goto co
cp:ay=ax
goto cq
cr:cz=8
goto cs
ct:aA=az
goto cu
cv:cA=4
goto cw
cx:aC=aB
goto cy
cz:cB=2
goto cA
cB:cC=aD
goto cC
cD:cD=cv
goto cE
ci:cI=cH
goto cj
bi:aM=0
goto w
bj:cL=cK
goto bk
bl:aG=aF
goto bm
bn:cM=8
goto bo
bp:aI=aH
goto bq
br:cN=4
goto bs
bt:aK=aJ
goto bu
bv:cO=2
goto bw
bx:cP=aL
goto by
bz:cQ= *_i32(a,uint32(c)+8)
if 0<cQ{goto cF
}
c6=aN
cG:if aO!=0{goto cH
}
c7=0
cI:a8=c7
goto x
cF:eS= *_i32(a,uint32(c))
aQ=eS
E=aP
cR=aN
cS=cQ
cT=aN
cJ:if E!=0{goto cK
}
aR= -1
cL:cU=0
cV=16
aS= *_i32(a,uint32(aQ))
aT=int32(uint32(aS)>>(uint(cV)%32))
if aT!=0{goto cM
}
cW=cU
cN:cX=0
if aT!=0{goto cO
}
aU=aS
cP:aV=int32(uint32(aU)>>8)
if aV!=0{goto cQ
}
cY=cX
cR:if aV!=0{goto cS
}
aW=aU
cT:aX=int32(uint32(aW)>>4)
if aX!=0{goto cU
}
cZ=0
cV:if aX!=0{goto cW
}
aY=aW
cX:aZ=int32(uint32(aY)>>2)
if aZ!=0{goto cY
}
c0=0
cZ:if aZ!=0{goto c0
}
c1=aY
c1:if E!=0{goto c2
}
c2=cW|base.B2i32(aS!=cX)|cY|cZ|c0+base.B2i32(1<uint32(c1))
c3:c3=(aR^-1)&32+cR+c2
c4=1
c5=cS-c4
if c5!=0{aQ=aQ+4
E=E-c4
cR=c3
cS=c5
cT=aR
goto cJ
}
c6=c3
goto cG
cK:aR=cT
goto cL
cM:cW=cV
goto cN
cO:aU=aT
goto cP
cQ:cY=8
goto cR
cS:aW=aV
goto cT
cU:cZ=4
goto cV
cW:aY=aX
goto cX
cY:c0=2
goto cZ
c0:c1=aZ
goto c1
c2:c2=cU
goto c3
cH:c7=c6
goto cI
bA:a8=0
goto x
bB:da=c9
goto bC
bD:a2=a1
goto bE
bF:db=8
goto bG
bH:a4=a3
goto bI
bJ:dc=4
goto bK
bL:a6=a5
goto bM
bN:dd=2
goto bO
bP:de=a7
goto bQ
ap:df= *_i32(a,uint32(c)+8)
if 0<df{goto c4
}
dv=a9
c5:if ba!=0{goto c6
}
dw=0
c7:bu=dw
goto s
c4:eV= *_i32(a,uint32(c))
bc=eV
F=bb
dg=a9
dh=df
di=a9
c8:if F!=0{goto c9
}
bd= -1
da:dj=0
dk=16
be= *_i32(a,uint32(bc))
bf=int32(uint32(be)>>(uint(dk)%32))
if bf!=0{goto db
}
dl=dj
dc:dm=0
if bf!=0{goto dd
}
bg=be
de:bh=int32(uint32(bg)>>8)
if bh!=0{goto df
}
dn=dm
dg:if bh!=0{goto dh
}
bi=bg
di:bj=int32(uint32(bi)>>4)
if bj!=0{goto dj
}
do=0
dk:if bj!=0{goto dl
}
bk=bi
dm:bl=int32(uint32(bk)>>2)
if bl!=0{goto dn
}
dp=0
do:if bl!=0{goto dp
}
dq=bk
dq:if F!=0{goto dr
}
dr=dl|base.B2i32(be!=dm)|dn|do|dp+base.B2i32(1<uint32(dq))
ds:ds=(bd^-1)&32+dg+dr
dt=1
du=dh-dt
if du!=0{bc=bc+4
F=F-dt
dg=ds
dh=du
di=bd
goto c8
}
dv=ds
goto c5
c9:bd=di
goto da
db:dl=dk
goto dc
dd:bg=bf
goto de
df:dn=8
goto dg
dh:bi=bh
goto di
dj:do=4
goto dk
dl:bk=bj
goto dm
dn:dp=2
goto do
dp:dq=bl
goto dq
dr:dr=dj
goto ds
c6:dw=dv
goto c7
aq:bu=0
goto s
ar:dz=dy
goto as
at:bo=bn
goto au
av:dA=8
goto aw
ax:bq=bp
goto ay
az:dB=4
goto aA
aB:bs=br
goto aC
aD:dC=2
goto aE
aF:dD=bt
goto aG
aM:dE=h
goto aN
aO:if h!=0{goto dt
}
dF=base.B2i32(p!=0)
du:I=dF
goto j
dt:dF= -1
goto du
aP:G= -1
goto aQ
f:I=H
goto j
aR:dH=1
goto aS
u:H=dH
goto f
aT:I=0
goto j
aV:dO=h
goto aW
aH:dR=16
goto aJ
aI:dS=1
goto aK
K:w=K
goto c
L: *_i32(a,uint32(b)+96)=fb
*_i32(a,uint32(b)+12)=dV
bz=9844351
*_i32(a,uint32(b)+8)=bz
*_i32(a,uint32(b)+4)=bz
*_i32(a,uint32(b))=bz
fd=m.G0
d=fd-32
m.G0=d
if dV!=0{goto dv
}
dW=0
dw:Fn164(m,d+12)
a=m.M
bC=b+dW*20
fk= *_i32(a,uint32(d)+28)
*_i32(a,uint32(bC)+32)=fk
f5= *_i64(a,uint32(d)+20)
*_i64(a,uint32(bC)+24)=f5
f6= *_i64(a,uint32(d)+12)
*_i64(a,uint32(bC)+16)=f6
m.G0=d+32
goto M
dv:bA=d+12
fe= *_i32(a,uint32(b))
bB=0
Fn18918(m,bA,8906213,fe,bB)
a=m.M
ff= *_i32(a,uint32(d)+28)
*_i32(a,uint32(b)+32)=ff
fZ= *_i64(a,uint32(d)+20)
*_i64(a,uint32(b)+24)=fZ
f0= *_i64(a,uint32(d)+12)
*_i64(a,uint32(b)+16)=f0
fg= *_i32(a,uint32(b)+4)
Fn18918(m,bA,8916620,fg,bB)
a=m.M
fh= *_i32(a,uint32(d)+28)
*_i32(a,uint32(b)+52)=fh
f1= *_i64(a,uint32(d)+20)
*_i64(a,uint32(b)+44)=f1
f2= *_i64(a,uint32(d)+12)
*_i64(a,uint32(b)+36)=f2
fi= *_i32(a,uint32(b)+8)
Fn18918(m,bA,9106932,fi,bB)
a=m.M
fj= *_i32(a,uint32(d)+28)
*_i32(a,uint32(b)+72)=fj
f3= *_i64(a,uint32(d)+20)
*_i64(a,uint32(b)+64)=f3
f4= *_i64(a,uint32(d)+12)
*_i64(a,uint32(b)+56)=f4
dW=3
goto dw
o:d9=0
Q=d9
R=L
u=d9
goto g
N:bD=e+12
fo= *_i32(a,uint32(b))
bE=0
Fn18918(m,bD,8906213,fo,bE)
a=m.M
fp= *_i32(a,uint32(e)+28)
*_i32(a,uint32(b)+32)=fp
f7= *_i64(a,uint32(e)+20)
*_i64(a,uint32(b)+24)=f7
f8= *_i64(a,uint32(e)+12)
*_i64(a,uint32(b)+16)=f8
fq= *_i32(a,uint32(b)+4)
Fn18918(m,bD,8916620,fq,bE)
a=m.M
fr= *_i32(a,uint32(e)+28)
*_i32(a,uint32(b)+52)=fr
f9= *_i64(a,uint32(e)+20)
*_i64(a,uint32(b)+44)=f9
ga= *_i64(a,uint32(e)+12)
*_i64(a,uint32(b)+36)=ga
fs= *_i32(a,uint32(b)+8)
Fn18918(m,bD,9106932,fs,bE)
a=m.M
ft= *_i32(a,uint32(e)+28)
*_i32(a,uint32(b)+72)=ft
gb= *_i64(a,uint32(e)+20)
*_i64(a,uint32(b)+64)=gb
gc= *_i64(a,uint32(e)+12)
*_i64(a,uint32(b)+56)=gc
dX=3
goto O
P:dY=0
Q=r
R=dY
u=dY
goto g
Q:dZ=i
goto R
S:if i!=0{goto dx
}
d0=base.B2i32(s!=0)
dy:P=d0
goto h
dx:d0= -1
goto dy
T:N= -1
goto U
e:P=O
goto h
V:d2=1
goto W
q:O=d2
goto e
X:P=0
goto h
Z:ea=8549554
goto aa
ab:bJ=f+12
fN= *_i32(a,uint32(b))
bK=0
Fn18918(m,bJ,8906213,fN,bK)
a=m.M
fO= *_i32(a,uint32(f)+28)
*_i32(a,uint32(b)+32)=fO
gf= *_i64(a,uint32(f)+20)
*_i64(a,uint32(b)+24)=gf
gg= *_i64(a,uint32(f)+12)
*_i64(a,uint32(b)+16)=gg
fP= *_i32(a,uint32(b)+4)
Fn18918(m,bJ,8916620,fP,bK)
a=m.M
fQ= *_i32(a,uint32(f)+28)
*_i32(a,uint32(b)+52)=fQ
gh= *_i64(a,uint32(f)+20)
*_i64(a,uint32(b)+44)=gh
gi= *_i64(a,uint32(f)+12)
*_i64(a,uint32(b)+36)=gi
fR= *_i32(a,uint32(b)+8)
Fn18918(m,bJ,9106932,fR,bK)
a=m.M
fS= *_i32(a,uint32(f)+28)
*_i32(a,uint32(b)+72)=fS
gj= *_i64(a,uint32(f)+20)
*_i64(a,uint32(b)+64)=gj
gk= *_i64(a,uint32(f)+12)
*_i64(a,uint32(b)+56)=gk
eb=3
goto ac
}
func Fn23547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,F,c,o,b,p,d,ab,ac,G,h,H,ad,ae,af,I int32
var ag,J,ah,u,K,ai,L,aj,N,ak,al,am,an,ao,ap,O int32
var aq,P,ar,Q,v,as,at,R,au,av,aw,ax,ay,w,az,aA int32
var s,x,S,aB,aC,y,aD,k,aE,aF,i,aG,j,t,aH,aI int32
var aJ,aK,aL,aM,aN,z,A,B,aO,l,aP,e,T,aQ,C,aR int32
var aS,U,aT,V,aU,W,X,Y,aV,Z,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,a9,aa,q,f int32
var n,D,r,ba,E int64
g=0
F=m.G0
c=F+ -64
m.G0=c
o= *_i32(a,uint32(l0)+24)
b= *_i32(a,uint32(o)+8)
p= *_i32(a,uint32(o)+4)
d= *_i32(a,uint32(o))
ab=int32(*_u8(a,uint32(l1)))
switch ab-168{case 0,2,11:goto m
case 1:goto n
default:}
ac=int32(*_u8(a,uint32(o)+26))
if ac&2==0{goto c
}
G= *_i32(a,uint32(d)+80)
if G==0{goto c
}
h=G
o:H= *_i32(a,uint32(h)+4)
if 0<=H{goto p
}
q:I= *_i32(a,uint32(h)+20)
if I!=0{h=I
goto o
}
c:f=0
a:m.G0=c- -64
return f
i:f=1
goto a
n:au=int32(*_u8(a,uint32(o)+26))
if au&2!=0{f=g
goto a
}
av= *_i32(a,uint32(l0)+16)
aw=int32(*_u8(a,uint32(l1)+2))
if av!=aw{f=g
goto a
}
ax= *_i32(a,uint32(l1)+40)
if ax!=0{f=g
goto a
}
ay= *_i32(a,uint32(d))
w= *_i32(a,uint32(ay)+128)
az= *_i32(a,uint32(b)+40)
if az<=0{goto r
}
aA= *_i32(a,uint32(b)+36)
s=0
x=aA
s:S= *_i32(a,uint32(x))
if S==l1{k=s
goto e
}
aB=Fn23652(m,0,S,l1,-1)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
if aB==0{k=s
goto e
}
y=s+1
aD= *_i32(a,uint32(b)+40)
if y<aD{s=y
x=x+24
goto s
}
k=y
e:if w<k{goto t
}
aF= *_i32(a,uint32(b)+40)
if k<aF{q=k
goto d
}
i= *_i32(a,uint32(d))
aG=int32(*_u8(a,uint32(i)+84))
j= *_i32(a,uint32(b)+36)
t= *_i32(a,uint32(b)+40)
D=base.I64_extend_i32_s(t)
if D&(D-1)!=0{goto f
}
if t!=0{goto u
}
r=24
v:if j==0{goto w
}
aJ= *_i32(a,uint32(i)+356)
if uint32(aJ)<=uint32(j){goto g
}
aK= *_i32(a,uint32(i)+348)
if uint32(aK)<=uint32(j){goto x
}
aL= *_i32(a,uint32(i)+352)
if uint32(j)<uint32(aL){goto g
}
ba=int64(*_u16(a,uint32(i)+310))
if uint64(r)<=uint64(ba){goto f
}
g:aM=Fn22873(m,i,j,r)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
z=aM
y:if z!=0{A=z
goto j
}
*_i32(a,uint32(b)+36)=j
l= -1
z:if l<0{q=l
goto d
}
aP= *_i32(a,uint32(b)+36)
e=aP+l*24
*_i32(a,uint32(e))=l1
T= *_i32(a,uint32(l1)+20)
if T!=0{goto A
}
C=0
B:aR= *_i32(a,uint32(d))
aS= *_i32(a,uint32(l1)+8)
U=Fn23093(m,aR,aS,C,aG&255,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(e)+4)=U
V= *_i32(a,uint32(l1)+12)
if V==0{goto k
}
aU=int32(*_u8(a,uint32(U)+4))
if aU&32!=0{goto k
}
W= *_i32(a,uint32(d)+44)
*_i32(a,uint32(e)+16)=W
X=1
*_i32(a,uint32(d)+44)=W+X
if C!=X{goto h
}
Y= *_i32(a,uint32(V)+20)
aV= *_i32(a,uint32(Y))
if aV!=1{goto h
}
Z=0
aW= *_i32(a,uint32(Y)+8)
aX= *_i32(a,uint32(l1)+20)
aY= *_i32(a,uint32(aX)+8)
aZ=Fn23652(m,Z,aW,aY,Z)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if aZ!=0{goto h
}
a1=0
*_u8(a,uint32(e)+20)=uint8(a1)
a2=int32(*_u8(a,uint32(l1)+4))
a3=int32(uint32(a2)>>2)&1
*_u8(a,uint32(e)+21)=uint8(a3)
C:a5= *_i32(a,uint32(e)+4)
a6= *_i32(a,uint32(a5)+4)
a7=int32(uint32(a6)>>20)&1
*_u8(a,uint32(e)+22)=uint8(a7)
D:a8=int32(*_u8(a,uint32(l1)+4))
if a8&4==0{goto l
}
a9=int32(*_u8(a,uint32(e)+21))
if a9!=0{goto l
}
aa= *_i32(a,uint32(d)+44)
*_i32(a,uint32(e)+8)=aa
*_i32(a,uint32(d)+44)=aa+1
q=l
d: *_i32(a,uint32(l1)+40)=b
*_u16(a,uint32(l1)+34)=uint16(q)
goto i
m:if p==0{f=g
goto a
}
P= *_i32(a,uint32(p))
if P<=0{f=g
goto a
}
ar= *_i32(a,uint32(l1)+28)
Q=P
v=p+24
E:as= *_i32(a,uint32(v))
if as==ar{goto F
}
R=Q-1
if R!=0{Q=R
v=v+48
goto E
}
f=g
goto a
G:ag=int32(*_u8(a,uint32(l1)+7))
if ag&3!=0{goto c
}
J= *_i32(a,uint32(p))
if J<=0{goto c
}
ah= *_i32(a,uint32(h)+4)
u=p+24
K=J
H:ai= *_i32(a,uint32(u))
if ah!=ai{goto I
}
aj= *_i32(a,uint32(l1)+40)
if aj!=0{goto c
}
N=2
ak= *_i32(a,uint32(d)+40)
if ak!=0{f=N
goto a
}
n=0
*_i64(a,uint32(c)+8)=n
*_i32(a,uint32(c)+56)=0
*_i64(a,uint32(c)+48)=n
*_i64(a,uint32(c)+40)=n
*_i64(a,uint32(c)+32)=n
*_i64(a,uint32(c)+24)=n
*_i64(a,uint32(c)+16)=n
al=170
*_u8(a,uint32(c)+8)=uint8(al)
am= *_i32(a,uint32(h)+8)
*_i32(a,uint32(c)+36)=am
an= *_i32(a,uint32(h)+12)
*_u16(a,uint32(c)+40)=uint16(an)
Fn23769(m,d,b,F+-56)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
ap= *_i32(a,uint32(d)+40)
if ap!=0{f=N
goto a
}
*_i32(a,uint32(l1)+40)=b
O=int32(*_i16(a,uint32(c)+42))
*_u16(a,uint32(l1)+34)=uint16(O)
aq= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aq+O*20)+4)=l1
goto i
p:ad= *_i32(a,uint32(h))
ae=Fn23652(m,0,l1,ad,H)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae==0{goto G
}
goto q
b:return 0
I:L=K-1
if L!=0{u=u+48
K=L
goto H
}
goto c
F:Fn23769(m,d,b,l1)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
f=g
goto a
r:k=0
goto e
t: *_i32(a,uint32(c))=w
Fn22913(m,d,8566598,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
q=w
goto d
j:B=A+t*24
E=0
*_i64(a,uint32(B)+16)=E
*_i64(a,uint32(B)+8)=E
*_i64(a,uint32(B))=E
aO= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+40)=aO+1
*_i32(a,uint32(b)+36)=A
l=t
goto z
f:A=j
goto j
u:r=D*48
goto v
w:aH=Fn22872(m,i,r)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
z=aH
goto y
x:if uint64(r)<129{goto f
}
goto g
A:aQ= *_i32(a,uint32(T))
C=aQ
goto B
k: *_i32(a,uint32(e)+16)= -1
goto D
h:a4=1
*_u8(a,uint32(e)+20)=uint8(a4)
goto C
l: *_i32(a,uint32(e)+8)= -1
q=l
goto d
}
func Fn23621(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var k,ai,l,p,c,H,aj,ak,q,r,s,I,al,am,J,an int32
var t,ao,b,K,e,ap,aq,ar,as,L,N,h,i,O,at,P int32
var au,av,aw,u,v,w,x,Q,ax,R,ay,g,S,az,y,T int32
var z,U,V,W,aA,X,A,Y,Z,aB,aC,B,C,D,aa,aD int32
var o,ab,aE,E,F,G,ac,aF,ad,aG,aH,ae,af,aI,aJ,ag int32
var n,ah,j,aK,aL,aM,aN,aO,d,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,f int32
_,_=a0,a2
k=0
ai=m.G0
l=ai-16
m.G0=l
p= *_i32(a,uint32(l2)+40)
c= *_i32(a,uint32(l2)+20)
if c==1{goto i
}
if l4==0{goto j
}
an= *_i32(a,uint32(l0))
t=Fn22872(m,an,base.I64_extend_i32_u(c<<2))
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
if t==0{goto k
}
*_i32(a,uint32(l4))=t
b=t
f:K= *_i32(a,uint32(l1)+8)
if K!=0{goto l
}
m:j=1
aK=int32(*_u8(a,uint32(l0)+27))
if aK&j==0{goto n
}
o:if b==0{f=j
goto a
}
d= *_i32(a,uint32(l0))
if d==0{goto g
}
aP= *_i32(a,uint32(d)+356)
if uint32(aP)<=uint32(b){goto h
}
aQ= *_i32(a,uint32(d)+348)
if uint32(aQ)<=uint32(b){goto p
}
aS= *_i32(a,uint32(d)+352)
if uint32(b)<uint32(aS){goto h
}
aT= *_i32(a,uint32(d)+336)
*_i32(a,uint32(b))=aT
*_i32(a,uint32(d)+336)=b
f=j
a:m.G0=l+16
return f
i:H=int32(*_i16(a,uint32(l1)+32))
if H<0{b=k
goto f
}
if p==0{f=k
goto a
}
aj= *_i32(a,uint32(l1)+4)
ak= *_i32(a,uint32(aj+H*12))
q=ak
r=p
q:s=int32(*_u8(a,uint32(q)))
I=int32(*_u8(a,uint32(r)))
if s==I{goto r
}
al=int32(*_u8(a,uint32(s)+uint32(_consts[158])))
am=int32(*_u8(a,uint32(I)+uint32(_consts[158])))
if al!=am{b=k
goto f
}
s:J=1
q=q+J
r=r+J
goto q
r:if s==0{f=k
goto a
}
goto s
j:b=k
goto f
c:return 0
k:f=1
goto a
b: *_i32(a,uint32(l3))=e
f=0
goto a
l:e=K
t:ap=int32(*_u16(a,uint32(e)+50))
if c!=ap{goto d
}
aq=int32(*_u8(a,uint32(e)+54))
if aq==0{goto d
}
ar= *_i32(a,uint32(e)+36)
if ar!=0{goto d
}
if p!=0{goto u
}
as=int32(*_u16(a,uint32(e)+55))
if as&3!=2{goto d
}
if b==0{goto b
}
if c<=0{goto b
}
L=c&3
N=0
if 4<=uint32(c){goto v
}
v=N
w:w=b+v<<2
x=v<<3+l2+36
Q=L
x:ax= *_i32(a,uint32(x))
*_i32(a,uint32(w))=ax
R=Q-1
if R!=0{w=w+4
x=x+8
Q=R
goto x
}
goto b
d:ah= *_i32(a,uint32(e)+20)
if ah!=0{e=ah
goto t
}
goto m
e:if c==n{goto b
}
goto d
y:ay= *_i32(a,uint32(e)+4)
g=0
z:S=int32(*_i16(a,uint32(ay+g<<1)))
if S<0{n=g
goto e
}
az= *_i32(a,uint32(l1)+4)
y=az+S*12
T=int32(*_u16(a,uint32(y)+10))
if T&512!=0{goto A
}
A=0
B:if A!=0{goto C
}
Y=24563632
D:Z=g<<2
aB= *_i32(a,uint32(e)+32)
aC= *_i32(a,uint32(Z+aB))
B=Y
C=aC
E:D=int32(*_u8(a,uint32(C)))
aa=int32(*_u8(a,uint32(B)))
if D==aa{goto F
}
aI=int32(*_u8(a,uint32(D)+uint32(_consts[158])))
aJ=int32(*_u8(a,uint32(aa)+uint32(_consts[158])))
if aI!=aJ{n=g
goto e
}
G:ag=1
B=B+ag
C=C+ag
goto E
u:if base.B2i32(c<=0)==0{goto y
}
n=0
goto e
v:h=b
i=l2
O=N
H:at= *_i32(a,uint32(i+36))
*_i32(a,uint32(h))=at
P=4
au= *_i32(a,uint32(i+44))
*_i32(a,uint32(h+P))=au
av= *_i32(a,uint32(i+52))
*_i32(a,uint32(h+8))=av
aw= *_i32(a,uint32(i+60))
*_i32(a,uint32(h+12))=aw
u=O+P
if c&2147483644!=u{h=h+16
i=i+32
O=u
goto H
}
if L==0{goto b
}
v=u
goto w
A:z= *_i32(a,uint32(y))
U=Fn37997(m,z)
a=m.M
V=U+z
if T&4!=0{goto I
}
X=V
J:A=X+1
goto B
I:W=1
aA=Fn37997(m,V+W)
a=m.M
X=aA+z+U+W
goto J
C:Y=A
goto D
F:if D!=0{goto G
}
aD= *_i32(a,uint32(y))
o=0
K:ab=l2+36+o<<3
aE= *_i32(a,uint32(ab)+4)
E=aE
F=aD
L:G=int32(*_u8(a,uint32(E)))
ac=int32(*_u8(a,uint32(F)))
if G==ac{goto M
}
aG=int32(*_u8(a,uint32(G)+uint32(_consts[158])))
aH=int32(*_u8(a,uint32(ac)+uint32(_consts[158])))
if aG!=aH{goto N
}
O:ae=1
E=E+ae
F=F+ae
goto L
P:n=g
goto e
N:af=o+1
if af!=c{o=af
goto K
}
goto P
M:if G!=0{goto O
}
if b!=0{goto Q
}
R:if c==o{n=g
goto e
}
ad=g+1
if ad!=c{g=ad
goto z
}
goto b
Q:aF= *_i32(a,uint32(ab))
*_i32(a,uint32(b+Z))=aF
goto R
n:aL= *_i32(a,uint32(l2))
aM= *_i32(a,uint32(aL))
aN= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l)+4)=aN
*_i32(a,uint32(l))=aM
Fn22913(m,l0,9583298,l)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
goto o
g:aW= *(*int32)(unsafe.Add(a,_consts[159]))
if aW!=0{goto S
}
T:a4= *(*int32)(unsafe.Add(a,_consts[160]))
m.T0[a4].(func(*base.Module,int32))(m,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto c
}
f=j
goto a
h:aU= *_i32(a,uint32(d)+528)
if aU==0{goto g
}
Fn22852(m,d,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto c
}
f=j
goto a
p:aR= *_i32(a,uint32(d)+344)
*_i32(a,uint32(b))=aR
*_i32(a,uint32(d)+344)=b
f=j
goto a
S:aX= *(*int32)(unsafe.Add(a,_consts[161]))
aY=m.T0[aX].(func(*base.Module,int32)int32)(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
a0=28166848
a1= *(*int32)(unsafe.Add(a,_consts[162]))
*(*int32)(unsafe.Add(a,_consts[162]))=a1-aY
a2=28166884
a3= *(*int32)(unsafe.Add(a,_consts[163]))
*(*int32)(unsafe.Add(a,_consts[163]))=a3-1
goto T
}
func Fn23926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var dS,dT,dU,b,dV,aP,dW,x,L,aQ,ao,f,aR,aS,aT,aU int32
var dX,aV,aW,dY,dZ,aX,aY,d0,d1,d2,d3,aZ,a0,d4,a1,d5 int32
var a2,d6,a3,d7,a4,d8,d9,ea,eb,V,W,ec,a5,a6,y,ed int32
var z,N,a7,ap,g,a8,a9,ba,bb,ee,bc,bd,ef,eg,be,bf int32
var eh,ei,ej,ek,bg,bh,el,bi,em,bj,en,bk,eo,bl,ep,eq int32
var er,es,X,Y,et,bm,bn,A,eu,ev,ew,ex,B,O,bo,aq int32
var h,bp,bq,br,bs,ey,bt,bu,ez,eA,bv,bw,eB,eC,eD,eE int32
var bx,by,eF,bz,eG,bA,eH,bB,eI,bC,eJ,eK,eL,eM,Z,aa int32
var eN,bD,bE,C,eO,bF,eP,eQ,bG,eR,eS,D,P,bH,ar,i int32
var bI,bJ,bK,bL,eT,bM,bN,eU,eV,bO,bP,eW,eX,eY,eZ,bQ int32
var bR,e0,bS,e1,bT,e2,bU,e3,bV,e4,e5,e6,e7,ab,ac,e8 int32
var bW,bX,u,e9,E,Q,bY,as,j,bZ,b0,b1,b2,fa,b3,b4 int32
var fb,fc,b5,b6,fd,fe,ff,fg,b7,b8,fh,b9,fi,ca,fj,cb int32
var fk,cc,fl,fm,fn,fo,ad,ae,fp,cd,ce,v,aC,ay,aD,fq int32
var cf,fr,k,az,fs,aE,F,R,cg,at,l,ch,ci,cj,ck,ft int32
var cl,cm,fu,fv,cn,co,fw,fx,fy,fz,cp,cq,fA,cr,fB,cs int32
var fC,ct,fD,cu,fE,fF,fG,fH,af,ag,fI,cv,cw,n,ah,cx int32
var d,G,S,cy,au,o,cz,cA,cB,cC,fJ,cD,cE,fK,fL,cF int32
var cG,fM,fN,fO,fP,cH,cI,fQ,cJ,fR,cK,fS,cL,fT,cM,fU int32
var fV,fW,fX,ai,aj,fY,cN,cO,p,cP,aF,cQ,w,fZ,cR,cS int32
var cT,e,av,f0,aG,H,T,cU,aw,q,cV,cW,cX,cY,f1,cZ int32
var c0,f2,f3,c1,c2,f4,f5,f6,f7,c3,c4,f8,c5,f9,c6,ga int32
var c7,gb,c8,gc,gd,ge,gf,ak,al,gg,c9,da,r,aA,db,I int32
var J,U,dc,ax,s,dd,de,df,dg,gh,dh,di,gi,gj,dj,dk int32
var gk,gl,gm,gn,dl,dm,gp,dn,gq,do,gr,dp,gs,dq,gt,gu int32
var gv,gw,am,an,gx,dr,ds,t,dt,aB,du,dv,aH,aI,aJ,dw int32
var dx,dy,aK,dz,aL,gy,aM,gz,dA,dB,gA,gB,dC,gC,gD,aN int32
var K,dD,aO,gE,gF,gG,gH,gI,gJ,dE,gK,gL,gM,gN,dF,gO int32
var dG,gP,dH,gQ,gR,gS,gT,gU,dI,c int32
var dJ,dK,dL,dM,dN,dO,dP,dQ,dR int64
_=fr
dS=m.G0
dT=m.G4
if dS-dT<65536{goto A
}
dU=m.G0
b=dU-32
m.G0=b
*_i32(a,uint32(b)+28)=0
dV= *_i32(a,uint32(l2))
aP=dV+l3
dW=int32(*_u8(a,uint32(aP)))
if dW&15!=12{goto B
}
ew= *_i32(a,uint32(l0))
ex=int32(*_u8(a,uint32(ew+l1)))
if ex&15!=12{goto C
}
D:D=b+28
P= *_i32(a,uint32(l2)+4)
if uint32(P)<=uint32(l3){goto E
}
ar= *_i32(a,uint32(l2))
i=ar+l3
bI=int32(*_u8(a,uint32(i)))
bJ=int32(uint32(bI)>>4)
if uint32(bI)<=191{ab=bJ
ac=1
goto m
}
switch bJ-12{case 0:goto F
case 1:goto G
case 2:goto H
default:}
bQ=l3+8
if uint32(P)<=uint32(bQ){goto I
}
e0=int32(*_u8(a,uint32(i+1)))
if e0!=0{goto J
}
e1=int32(*_u8(a,uint32(i+2)))
if e1!=0{goto K
}
e2=int32(*_u8(a,uint32(i+3)))
if e2!=0{goto L
}
e3=int32(*_u8(a,uint32(i+4)))
if e3!=0{goto M
}
e4=int32(*_u8(a,uint32(bQ+ar)))
e5=int32(*_u8(a,uint32(i+6)))
e6=int32(*_u8(a,uint32(i+5)))
e7=int32(*_u8(a,uint32(i+7)))
ab=e4|(e5<<16|e6<<24|e7<<8)
ac=9
m:dM=base.I64_extend_i32_u(ac)+(base.I64_extend_i32_u(ab)+base.I64_extend_i32_u(l3))
if uint64(base.I64_extend_i32_u(P))<uint64(dM){goto N
}
O:bW=ab
bX=ac
P: *_i32(a,uint32(D))=bW
u=bX
b:if u==0{goto Q
}
e9= *_i32(a,uint32(b)+28)
E=b+28
Q= *_i32(a,uint32(l0)+4)
if uint32(Q)<=uint32(l1){goto R
}
as= *_i32(a,uint32(l0))
j=as+l1
bZ=int32(*_u8(a,uint32(j)))
b0=int32(uint32(bZ)>>4)
if uint32(bZ)<=191{ad=b0
ae=1
goto n
}
switch b0-12{case 0:goto S
case 1:goto T
case 2:goto U
default:}
b7=l1+8
if uint32(Q)<=uint32(b7){goto V
}
fh=int32(*_u8(a,uint32(j+1)))
if fh!=0{goto W
}
fi=int32(*_u8(a,uint32(j+2)))
if fi!=0{goto X
}
fj=int32(*_u8(a,uint32(j+3)))
if fj!=0{goto Y
}
fk=int32(*_u8(a,uint32(j+4)))
if fk!=0{goto Z
}
fl=int32(*_u8(a,uint32(b7+as)))
fm=int32(*_u8(a,uint32(j+6)))
fn=int32(*_u8(a,uint32(j+5)))
fo=int32(*_u8(a,uint32(j+7)))
ad=fl|(fm<<16|fn<<24|fo<<8)
ae=9
n:dN=base.I64_extend_i32_u(ae)+(base.I64_extend_i32_u(ad)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(Q))<uint64(dN){goto aa
}
ab:cd=ad
ce=ae
ac: *_i32(a,uint32(E))=cd
v=ce
c:if v==0{goto ad
}
aC=l3+u
ay=e9+aC
if uint32(aC)<uint32(ay){goto ae
}
af:gS= *_i32(a,uint32(l0)+40)
if gS==0{goto w
}
Fn23394(m,l0,l1)
a=m.M
gT=m.ExcPending
if gT!=0{goto k
}
w:gU=int32(*_u8(a,uint32(l0)+35))
if gU!=0{goto ag
}
dI=0
ah:c=dI
a:m.G0=b+32
return c
A:base.Wasm_trap_unreachable()
for{}
B:x=b+28
L= *_i32(a,uint32(l2)+4)
if uint32(L)<=uint32(l3){goto ai
}
ao= *_i32(a,uint32(l2))
f=ao+l3
aR=int32(*_u8(a,uint32(f)))
aS=int32(uint32(aR)>>4)
if uint32(aR)<=191{V=aS
W=1
goto o
}
switch aS-12{case 0:goto aj
case 1:goto ak
case 2:goto al
default:}
aZ=l3+8
if uint32(L)<=uint32(aZ){goto am
}
d4=int32(*_u8(a,uint32(f+1)))
if d4!=0{goto an
}
d5=int32(*_u8(a,uint32(f+2)))
if d5!=0{goto ao
}
d6=int32(*_u8(a,uint32(f+3)))
if d6!=0{goto ap
}
d7=int32(*_u8(a,uint32(f+4)))
if d7!=0{goto aq
}
d8=int32(*_u8(a,uint32(aZ+ao)))
d9=int32(*_u8(a,uint32(f+6)))
ea=int32(*_u8(a,uint32(f+5)))
eb=int32(*_u8(a,uint32(f+7)))
V=d8|(d9<<16|ea<<24|eb<<8)
W=9
o:dJ=base.I64_extend_i32_u(W)+(base.I64_extend_i32_u(V)+base.I64_extend_i32_u(l3))
if uint64(base.I64_extend_i32_u(L))<uint64(dJ){goto ar
}
as:a5=V
a6=W
at: *_i32(a,uint32(x))=a5
y=a6
d:ed= *_i32(a,uint32(b)+28)
z=b+28
N= *_i32(a,uint32(l0)+4)
if uint32(N)<=uint32(l1){goto au
}
ap= *_i32(a,uint32(l0))
g=ap+l1
a8=int32(*_u8(a,uint32(g)))
a9=int32(uint32(a8)>>4)
if uint32(a8)<=191{X=a9
Y=1
goto p
}
switch a9-12{case 0:goto av
case 1:goto aw
case 2:goto ax
default:}
bg=l1+8
if uint32(N)<=uint32(bg){goto ay
}
el=int32(*_u8(a,uint32(g+1)))
if el!=0{goto az
}
em=int32(*_u8(a,uint32(g+2)))
if em!=0{goto aA
}
en=int32(*_u8(a,uint32(g+3)))
if en!=0{goto aB
}
eo=int32(*_u8(a,uint32(g+4)))
if eo!=0{goto aC
}
ep=int32(*_u8(a,uint32(bg+ap)))
eq=int32(*_u8(a,uint32(g+6)))
er=int32(*_u8(a,uint32(g+5)))
es=int32(*_u8(a,uint32(g+7)))
X=ep|(eq<<16|er<<24|es<<8)
Y=9
p:dK=base.I64_extend_i32_u(Y)+(base.I64_extend_i32_u(X)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(N))<uint64(dK){goto aD
}
aE:bm=X
bn=Y
aF: *_i32(a,uint32(z))=bm
A=bn
e:eu= *_i32(a,uint32(b)+28)
Fn23389(m,l0,l1,A+eu,aP,y+ed)
a=m.M
ev=m.ExcPending
if ev!=0{goto k
}
goto w
ai:aQ=0
*_i32(a,uint32(x))=aQ
y=aQ
goto d
al:aX=l3+4
if uint32(L)<=uint32(aX){goto aG
}
d0=int32(*_u8(a,uint32(aX+ao)))
d1=int32(*_u8(a,uint32(f+2)))
d2=int32(*_u8(a,uint32(f+1)))
d3=int32(*_u8(a,uint32(f+3)))
V=d0|(d1<<16|d2<<24|d3<<8)
W=5
goto o
ak:aV=l3+2
if uint32(L)<=uint32(aV){goto aH
}
dY=int32(*_u8(a,uint32(aV+ao)))
dZ=int32(*_u8(a,uint32(f+1)))
V=dY|dZ<<8
W=3
goto o
aj:aT=l3+1
if!(uint32(L)<=uint32(aT)){dX=int32(*_u8(a,uint32(aT+ao)))
V=dX
W=2
goto o
}
aU=0
*_i32(a,uint32(x))=aU
y=aU
goto d
aH:aW=0
*_i32(a,uint32(x))=aW
y=aW
goto d
aG:aY=0
*_i32(a,uint32(x))=aY
y=aY
goto d
am:a0=0
*_i32(a,uint32(x))=a0
y=a0
goto d
an:a1=0
*_i32(a,uint32(x))=a1
y=a1
goto d
ao:a2=0
*_i32(a,uint32(x))=a2
y=a2
goto d
ap:a3=0
*_i32(a,uint32(x))=a3
y=a3
goto d
aq:a4=0
*_i32(a,uint32(x))=a4
y=a4
goto d
ar:ec= *_i32(a,uint32(l2)+40)
if uint64(base.I64_extend_i32_u(L-ec))<uint64(dJ){a5=0
a6=0
goto at
}
goto as
au:a7=0
*_i32(a,uint32(z))=a7
A=a7
goto e
ax:be=l1+4
if uint32(N)<=uint32(be){goto aI
}
eh=int32(*_u8(a,uint32(be+ap)))
ei=int32(*_u8(a,uint32(g+2)))
ej=int32(*_u8(a,uint32(g+1)))
ek=int32(*_u8(a,uint32(g+3)))
X=eh|(ei<<16|ej<<24|ek<<8)
Y=5
goto p
aw:bc=l1+2
if uint32(N)<=uint32(bc){goto aJ
}
ef=int32(*_u8(a,uint32(bc+ap)))
eg=int32(*_u8(a,uint32(g+1)))
X=ef|eg<<8
Y=3
goto p
av:ba=l1+1
if!(uint32(N)<=uint32(ba)){ee=int32(*_u8(a,uint32(ba+ap)))
X=ee
Y=2
goto p
}
bb=0
*_i32(a,uint32(z))=bb
A=bb
goto e
aJ:bd=0
*_i32(a,uint32(z))=bd
A=bd
goto e
aI:bf=0
*_i32(a,uint32(z))=bf
A=bf
goto e
ay:bh=0
*_i32(a,uint32(z))=bh
A=bh
goto e
az:bi=0
*_i32(a,uint32(z))=bi
A=bi
goto e
aA:bj=0
*_i32(a,uint32(z))=bj
A=bj
goto e
aB:bk=0
*_i32(a,uint32(z))=bk
A=bk
goto e
aC:bl=0
*_i32(a,uint32(z))=bl
A=bl
goto e
aD:et= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(N-et))<uint64(dK){bm=0
bn=0
goto aF
}
goto aE
k:return 0
C:B=b+28
O= *_i32(a,uint32(l0)+4)
if uint32(O)<=uint32(l1){goto aK
}
aq= *_i32(a,uint32(l0))
h=aq+l1
bp=int32(*_u8(a,uint32(h)))
bq=int32(uint32(bp)>>4)
if uint32(bp)<=191{Z=bq
aa=1
goto q
}
switch bq-12{case 0:goto aL
case 1:goto aM
case 2:goto aN
default:}
bx=l1+8
if uint32(O)<=uint32(bx){goto aO
}
eF=int32(*_u8(a,uint32(h+1)))
if eF!=0{goto aP
}
eG=int32(*_u8(a,uint32(h+2)))
if eG!=0{goto aQ
}
eH=int32(*_u8(a,uint32(h+3)))
if eH!=0{goto aR
}
eI=int32(*_u8(a,uint32(h+4)))
if eI!=0{goto aS
}
eJ=int32(*_u8(a,uint32(bx+aq)))
eK=int32(*_u8(a,uint32(h+6)))
eL=int32(*_u8(a,uint32(h+5)))
eM=int32(*_u8(a,uint32(h+7)))
Z=eJ|(eK<<16|eL<<24|eM<<8)
aa=9
q:dL=base.I64_extend_i32_u(aa)+(base.I64_extend_i32_u(Z)+base.I64_extend_i32_u(l1))
if uint64(base.I64_extend_i32_u(O))<uint64(dL){goto aT
}
aU:bD=Z
bE=aa
aV: *_i32(a,uint32(B))=bD
C=bE
f:eO= *_i32(a,uint32(b)+28)
bF=0
Fn23389(m,l0,C+l1,eO,bF,bF)
a=m.M
eP=m.ExcPending
if eP!=0{goto k
}
eQ= *_i32(a,uint32(l0))
bG=eQ+l1
eR=int32(*_u8(a,uint32(bG)))
eS=eR&240|12
*_u8(a,uint32(bG))=uint8(eS)
goto D
aK:bo=0
*_i32(a,uint32(B))=bo
C=bo
goto f
aN:bv=l1+4
if uint32(O)<=uint32(bv){goto aW
}
eB=int32(*_u8(a,uint32(bv+aq)))
eC=int32(*_u8(a,uint32(h+2)))
eD=int32(*_u8(a,uint32(h+1)))
eE=int32(*_u8(a,uint32(h+3)))
Z=eB|(eC<<16|eD<<24|eE<<8)
aa=5
goto q
aM:bt=l1+2
if uint32(O)<=uint32(bt){goto aX
}
ez=int32(*_u8(a,uint32(bt+aq)))
eA=int32(*_u8(a,uint32(h+1)))
Z=ez|eA<<8
aa=3
goto q
aL:br=l1+1
if!(uint32(O)<=uint32(br)){ey=int32(*_u8(a,uint32(br+aq)))
Z=ey
aa=2
goto q
}
bs=0
*_i32(a,uint32(B))=bs
C=bs
goto f
aX:bu=0
*_i32(a,uint32(B))=bu
C=bu
goto f
aW:bw=0
*_i32(a,uint32(B))=bw
C=bw
goto f
aO:by=0
*_i32(a,uint32(B))=by
C=by
goto f
aP:bz=0
*_i32(a,uint32(B))=bz
C=bz
goto f
aQ:bA=0
*_i32(a,uint32(B))=bA
C=bA
goto f
aR:bB=0
*_i32(a,uint32(B))=bB
C=bB
goto f
aS:bC=0
*_i32(a,uint32(B))=bC
C=bC
goto f
aT:eN= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(O-eN))<uint64(dL){bD=0
bE=0
goto aV
}
goto aU
E:bH=0
*_i32(a,uint32(D))=bH
u=bH
goto b
H:bO=l3+4
if uint32(P)<=uint32(bO){goto aY
}
eW=int32(*_u8(a,uint32(bO+ar)))
eX=int32(*_u8(a,uint32(i+2)))
eY=int32(*_u8(a,uint32(i+1)))
eZ=int32(*_u8(a,uint32(i+3)))
ab=eW|(eX<<16|eY<<24|eZ<<8)
ac=5
goto m
G:bM=l3+2
if uint32(P)<=uint32(bM){goto aZ
}
eU=int32(*_u8(a,uint32(bM+ar)))
eV=int32(*_u8(a,uint32(i+1)))
ab=eU|eV<<8
ac=3
goto m
F:bK=l3+1
if!(uint32(P)<=uint32(bK)){eT=int32(*_u8(a,uint32(bK+ar)))
ab=eT
ac=2
goto m
}
bL=0
*_i32(a,uint32(D))=bL
u=bL
goto b
aZ:bN=0
*_i32(a,uint32(D))=bN
u=bN
goto b
aY:bP=0
*_i32(a,uint32(D))=bP
u=bP
goto b
I:bR=0
*_i32(a,uint32(D))=bR
u=bR
goto b
J:bS=0
*_i32(a,uint32(D))=bS
u=bS
goto b
K:bT=0
*_i32(a,uint32(D))=bT
u=bT
goto b
L:bU=0
*_i32(a,uint32(D))=bU
u=bU
goto b
M:bV=0
*_i32(a,uint32(D))=bV
u=bV
goto b
N:e8= *_i32(a,uint32(l2)+40)
if uint64(base.I64_extend_i32_u(P-e8))<uint64(dM){bW=0
bX=0
goto P
}
goto O
Q:c=2
goto a
R:bY=0
*_i32(a,uint32(E))=bY
v=bY
goto c
U:b5=l1+4
if uint32(Q)<=uint32(b5){goto a0
}
fd=int32(*_u8(a,uint32(b5+as)))
fe=int32(*_u8(a,uint32(j+2)))
ff=int32(*_u8(a,uint32(j+1)))
fg=int32(*_u8(a,uint32(j+3)))
ad=fd|(fe<<16|ff<<24|fg<<8)
ae=5
goto n
T:b3=l1+2
if uint32(Q)<=uint32(b3){goto a1
}
fb=int32(*_u8(a,uint32(b3+as)))
fc=int32(*_u8(a,uint32(j+1)))
ad=fb|fc<<8
ae=3
goto n
S:b1=l1+1
if!(uint32(Q)<=uint32(b1)){fa=int32(*_u8(a,uint32(b1+as)))
ad=fa
ae=2
goto n
}
b2=0
*_i32(a,uint32(E))=b2
v=b2
goto c
a1:b4=0
*_i32(a,uint32(E))=b4
v=b4
goto c
a0:b6=0
*_i32(a,uint32(E))=b6
v=b6
goto c
V:b8=0
*_i32(a,uint32(E))=b8
v=b8
goto c
W:b9=0
*_i32(a,uint32(E))=b9
v=b9
goto c
X:ca=0
*_i32(a,uint32(E))=ca
v=ca
goto c
Y:cb=0
*_i32(a,uint32(E))=cb
v=cb
goto c
Z:cc=0
*_i32(a,uint32(E))=cc
v=cc
goto c
aa:fp= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(Q-fp))<uint64(dN){cd=0
ce=0
goto ac
}
goto ab
ad:c=1
goto a
ae:aD=l1+v
fq= *_i32(a,uint32(b)+28)
cf=l4+1
fr=base.B2i32(999<uint32(l4))
k=aC
a2:az= *_i32(a,uint32(l2))
fs=int32(*_u8(a,uint32(az+k)))
aE=fs&15
if uint32(aE-11)<4294967292{goto a3
}
F=b+16
R= *_i32(a,uint32(l2)+4)
if uint32(R)<=uint32(k){goto a4
}
at= *_i32(a,uint32(l2))
l=at+k
ch=int32(*_u8(a,uint32(l)))
ci=int32(uint32(ch)>>4)
if uint32(ch)<=191{af=ci
ag=1
goto r
}
switch ci-12{case 0:goto a5
case 1:goto a6
case 2:goto a7
default:}
cp=k+8
if uint32(R)<=uint32(cp){goto a8
}
fA=int32(*_u8(a,uint32(l+1)))
if fA!=0{goto a9
}
fB=int32(*_u8(a,uint32(l+2)))
if fB!=0{goto ba
}
fC=int32(*_u8(a,uint32(l+3)))
if fC!=0{goto bb
}
fD=int32(*_u8(a,uint32(l+4)))
if fD!=0{goto bc
}
fE=int32(*_u8(a,uint32(cp+at)))
fF=int32(*_u8(a,uint32(l+6)))
fG=int32(*_u8(a,uint32(l+5)))
fH=int32(*_u8(a,uint32(l+7)))
af=fE|(fF<<16|fG<<24|fH<<8)
ag=9
r:dO=base.I64_extend_i32_u(ag)+(base.I64_extend_i32_u(af)+base.I64_extend_i32_u(k))
if uint64(base.I64_extend_i32_u(R))<uint64(dO){goto bd
}
be:cv=af
cw=ag
bf: *_i32(a,uint32(F))=cv
n=cw
g:if n==0{goto bg
}
ah= *_i32(a,uint32(b)+16)
cx=k+n
d=ah+cx
if uint32(ay)<=uint32(d){goto bh
}
G=b+12
S= *_i32(a,uint32(l2)+4)
if uint32(S)<=uint32(d){goto bi
}
au= *_i32(a,uint32(l2))
o=au+d
cz=int32(*_u8(a,uint32(o)))
cA=int32(uint32(cz)>>4)
if uint32(cz)<=191{ai=cA
aj=1
goto s
}
switch cA-12{case 0:goto bj
case 1:goto bk
case 2:goto bl
default:}
cH=d+8
if uint32(S)<=uint32(cH){goto bm
}
fQ=int32(*_u8(a,uint32(o+1)))
if fQ!=0{goto bn
}
fR=int32(*_u8(a,uint32(o+2)))
if fR!=0{goto bo
}
fS=int32(*_u8(a,uint32(o+3)))
if fS!=0{goto bp
}
fT=int32(*_u8(a,uint32(o+4)))
if fT!=0{goto bq
}
fU=int32(*_u8(a,uint32(cH+au)))
fV=int32(*_u8(a,uint32(o+6)))
fW=int32(*_u8(a,uint32(o+5)))
fX=int32(*_u8(a,uint32(o+7)))
ai=fU|(fV<<16|fW<<24|fX<<8)
aj=9
s:dP=base.I64_extend_i32_u(aj)+(base.I64_extend_i32_u(ai)+base.I64_extend_i32_u(d))
if uint64(base.I64_extend_i32_u(S))<uint64(dP){goto br
}
bs:cN=ai
cO=aj
bt: *_i32(a,uint32(G))=cN
p=cO
h:if p==0{goto bu
}
cP= *_i32(a,uint32(b)+12)
aF=cP+(d+p)
if uint32(ay)<uint32(aF){goto bv
}
cQ= *_i32(a,uint32(l0)+40)
w=aD+fq+cQ
if uint32(w)<=uint32(aD){goto bw
}
cR=base.B2i32(aE==7)|base.B2i32(aE==10)
cS=cx+az
cT= *_i32(a,uint32(l0))
e=aD
bx:av=1
f0=int32(*_u8(a,uint32(cT+e)))
aG=f0&15
if uint32(aG-11)<4294967292{c=av
goto a
}
H=b+24
T= *_i32(a,uint32(l0)+4)
if uint32(T)<=uint32(e){goto by
}
aw= *_i32(a,uint32(l0))
q=aw+e
cV=int32(*_u8(a,uint32(q)))
cW=int32(uint32(cV)>>4)
if uint32(cV)<=191{ak=cW
al=1
goto t
}
switch cW-12{case 0:goto bz
case 1:goto bA
case 2:goto bB
default:}
c3=e+8
if uint32(T)<=uint32(c3){goto bC
}
f8=int32(*_u8(a,uint32(q+1)))
if f8!=0{goto bD
}
f9=int32(*_u8(a,uint32(q+2)))
if f9!=0{goto bE
}
ga=int32(*_u8(a,uint32(q+3)))
if ga!=0{goto bF
}
gb=int32(*_u8(a,uint32(q+4)))
if gb!=0{goto bG
}
gc=int32(*_u8(a,uint32(c3+aw)))
gd=int32(*_u8(a,uint32(q+6)))
ge=int32(*_u8(a,uint32(q+5)))
gf=int32(*_u8(a,uint32(q+7)))
ak=gc|(gd<<16|ge<<24|gf<<8)
al=9
t:dQ=base.I64_extend_i32_u(al)+(base.I64_extend_i32_u(ak)+base.I64_extend_i32_u(e))
if uint64(base.I64_extend_i32_u(T))<uint64(dQ){goto bH
}
bI:c9=ak
da=al
bJ: *_i32(a,uint32(H))=c9
r=da
i:if r==0{c=av
goto a
}
aA= *_i32(a,uint32(b)+24)
db=e+r
I=aA+db
if uint32(w)<=uint32(I){c=av
goto a
}
J=b+20
U= *_i32(a,uint32(l0)+4)
if uint32(U)<=uint32(I){goto bK
}
ax= *_i32(a,uint32(l0))
s=ax+I
dd=int32(*_u8(a,uint32(s)))
de=int32(uint32(dd)>>4)
if uint32(dd)<=191{am=de
an=1
goto u
}
switch de-12{case 0:goto bL
case 1:goto bM
case 2:goto bN
default:}
dl=I+8
if uint32(U)<=uint32(dl){goto bO
}
gp=int32(*_u8(a,uint32(s+1)))
if gp!=0{goto bP
}
gq=int32(*_u8(a,uint32(s+2)))
if gq!=0{goto bQ
}
gr=int32(*_u8(a,uint32(s+3)))
if gr!=0{goto bR
}
gs=int32(*_u8(a,uint32(s+4)))
if gs!=0{goto bS
}
gt=int32(*_u8(a,uint32(dl+ax)))
gu=int32(*_u8(a,uint32(s+6)))
gv=int32(*_u8(a,uint32(s+5)))
gw=int32(*_u8(a,uint32(s+7)))
am=gt|(gu<<16|gv<<24|gw<<8)
an=9
u:dR=base.I64_extend_i32_u(an)+(base.I64_extend_i32_u(am)+base.I64_extend_i32_u(I))
if uint64(base.I64_extend_i32_u(U))<uint64(dR){goto bT
}
bU:dr=am
ds=an
bV: *_i32(a,uint32(J))=dr
t=ds
j:if t==0{c=av
goto a
}
dt= *_i32(a,uint32(b)+20)
aB=dt+(I+t)
if uint32(w)<uint32(aB){c=av
goto a
}
du=cT+db
dv=base.B2i32(aG==7)|base.B2i32(aG==10)
if dv&cR!=0{goto bW
}
gy=Fn23390(m,cS,ah,cR,du,aA,dv)
a=m.M
if gy==0{goto v
}
aM=e
x:gz=int32(*_u8(a,uint32(d+az)))
dA=gz&15
if uint32(w)<=uint32(aM){aN=dA
goto y
}
if dA==0{goto bX
}
*_i32(a,uint32(l0)+40)=0
if 999<uint32(l4){goto bY
}
dC=Fn23926(m,l0,I,l2,d,cf)
a=m.M
gC=m.ExcPending
if gC!=0{goto k
}
if dC!=0{c=dC
goto a
}
gD= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=gD+cQ
l:if uint32(aF)<uint32(ay){k=aF
goto a2
}
goto af
a3:c=2
goto a
a4:cg=0
*_i32(a,uint32(F))=cg
n=cg
goto g
a7:cn=k+4
if uint32(R)<=uint32(cn){goto bZ
}
fw=int32(*_u8(a,uint32(cn+at)))
fx=int32(*_u8(a,uint32(l+2)))
fy=int32(*_u8(a,uint32(l+1)))
fz=int32(*_u8(a,uint32(l+3)))
af=fw|(fx<<16|fy<<24|fz<<8)
ag=5
goto r
a6:cl=k+2
if uint32(R)<=uint32(cl){goto b0
}
fu=int32(*_u8(a,uint32(cl+at)))
fv=int32(*_u8(a,uint32(l+1)))
af=fu|fv<<8
ag=3
goto r
a5:cj=k+1
if!(uint32(R)<=uint32(cj)){ft=int32(*_u8(a,uint32(cj+at)))
af=ft
ag=2
goto r
}
ck=0
*_i32(a,uint32(F))=ck
n=ck
goto g
b0:cm=0
*_i32(a,uint32(F))=cm
n=cm
goto g
bZ:co=0
*_i32(a,uint32(F))=co
n=co
goto g
a8:cq=0
*_i32(a,uint32(F))=cq
n=cq
goto g
a9:cr=0
*_i32(a,uint32(F))=cr
n=cr
goto g
ba:cs=0
*_i32(a,uint32(F))=cs
n=cs
goto g
bb:ct=0
*_i32(a,uint32(F))=ct
n=ct
goto g
bc:cu=0
*_i32(a,uint32(F))=cu
n=cu
goto g
bd:fI= *_i32(a,uint32(l2)+40)
if uint64(base.I64_extend_i32_u(R-fI))<uint64(dO){cv=0
cw=0
goto bf
}
goto be
bg:c=2
goto a
bh:c=2
goto a
bi:cy=0
*_i32(a,uint32(G))=cy
p=cy
goto h
bl:cF=d+4
if uint32(S)<=uint32(cF){goto b1
}
fM=int32(*_u8(a,uint32(cF+au)))
fN=int32(*_u8(a,uint32(o+2)))
fO=int32(*_u8(a,uint32(o+1)))
fP=int32(*_u8(a,uint32(o+3)))
ai=fM|(fN<<16|fO<<24|fP<<8)
aj=5
goto s
bk:cD=d+2
if uint32(S)<=uint32(cD){goto b2
}
fK=int32(*_u8(a,uint32(cD+au)))
fL=int32(*_u8(a,uint32(o+1)))
ai=fK|fL<<8
aj=3
goto s
bj:cB=d+1
if!(uint32(S)<=uint32(cB)){fJ=int32(*_u8(a,uint32(cB+au)))
ai=fJ
aj=2
goto s
}
cC=0
*_i32(a,uint32(G))=cC
p=cC
goto h
b2:cE=0
*_i32(a,uint32(G))=cE
p=cE
goto h
b1:cG=0
*_i32(a,uint32(G))=cG
p=cG
goto h
bm:cI=0
*_i32(a,uint32(G))=cI
p=cI
goto h
bn:cJ=0
*_i32(a,uint32(G))=cJ
p=cJ
goto h
bo:cK=0
*_i32(a,uint32(G))=cK
p=cK
goto h
bp:cL=0
*_i32(a,uint32(G))=cL
p=cL
goto h
bq:cM=0
*_i32(a,uint32(G))=cM
p=cM
goto h
br:fY= *_i32(a,uint32(l2)+40)
if uint64(base.I64_extend_i32_u(S-fY))<uint64(dP){cN=0
cO=0
goto bt
}
goto bs
bu:c=2
goto a
bv:c=2
goto a
y:if aN==0{goto l
}
K=ah+n
if aN!=12{goto b3
}
dE=0
Fn23389(m,l0,w,dE,dE,K+1)
a=m.M
gK=m.ExcPending
if gK!=0{goto k
}
gL=int32(*_u8(a,uint32(l0)+35))
if gL!=0{goto b4
}
if K!=0{goto b5
}
b6:dF=K+w
gO= *_i32(a,uint32(l0))
dG=0
*_u8(a,uint32(dF+gO))=uint8(dG)
gP= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=dG
if 999<uint32(l4){goto b7
}
dH=Fn23926(m,l0,dF,l2,d,cf)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto k
}
if dH!=0{c=dH
goto a
}
gR= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=gR+gP
goto l
bw:fZ=int32(*_u8(a,uint32(d+az)))
aN=fZ&15
goto y
by:cU=0
*_i32(a,uint32(H))=cU
r=cU
goto i
bB:c1=e+4
if uint32(T)<=uint32(c1){goto b8
}
f4=int32(*_u8(a,uint32(c1+aw)))
f5=int32(*_u8(a,uint32(q+2)))
f6=int32(*_u8(a,uint32(q+1)))
f7=int32(*_u8(a,uint32(q+3)))
ak=f4|(f5<<16|f6<<24|f7<<8)
al=5
goto t
bA:cZ=e+2
if uint32(T)<=uint32(cZ){goto b9
}
f2=int32(*_u8(a,uint32(cZ+aw)))
f3=int32(*_u8(a,uint32(q+1)))
ak=f2|f3<<8
al=3
goto t
bz:cX=e+1
if!(uint32(T)<=uint32(cX)){f1=int32(*_u8(a,uint32(cX+aw)))
ak=f1
al=2
goto t
}
cY=0
*_i32(a,uint32(H))=cY
r=cY
goto i
b9:c0=0
*_i32(a,uint32(H))=c0
r=c0
goto i
b8:c2=0
*_i32(a,uint32(H))=c2
r=c2
goto i
bC:c4=0
*_i32(a,uint32(H))=c4
r=c4
goto i
bD:c5=0
*_i32(a,uint32(H))=c5
r=c5
goto i
bE:c6=0
*_i32(a,uint32(H))=c6
r=c6
goto i
bF:c7=0
*_i32(a,uint32(H))=c7
r=c7
goto i
bG:c8=0
*_i32(a,uint32(H))=c8
r=c8
goto i
bH:gg= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(T-gg))<uint64(dQ){c9=0
da=0
goto bJ
}
goto bI
bK:dc=0
*_i32(a,uint32(J))=dc
t=dc
goto j
bN:dj=I+4
if uint32(U)<=uint32(dj){goto ca
}
gk=int32(*_u8(a,uint32(dj+ax)))
gl=int32(*_u8(a,uint32(s+2)))
gm=int32(*_u8(a,uint32(s+1)))
gn=int32(*_u8(a,uint32(s+3)))
am=gk|(gl<<16|gm<<24|gn<<8)
an=5
goto u
bM:dh=I+2
if uint32(U)<=uint32(dh){goto cb
}
gi=int32(*_u8(a,uint32(dh+ax)))
gj=int32(*_u8(a,uint32(s+1)))
am=gi|gj<<8
an=3
goto u
bL:df=I+1
if!(uint32(U)<=uint32(df)){gh=int32(*_u8(a,uint32(df+ax)))
am=gh
an=2
goto u
}
dg=0
*_i32(a,uint32(J))=dg
t=dg
goto j
cb:di=0
*_i32(a,uint32(J))=di
t=di
goto j
ca:dk=0
*_i32(a,uint32(J))=dk
t=dk
goto j
bO:dm=0
*_i32(a,uint32(J))=dm
t=dm
goto j
bP:dn=0
*_i32(a,uint32(J))=dn
t=dn
goto j
bQ:do=0
*_i32(a,uint32(J))=do
t=do
goto j
bR:dp=0
*_i32(a,uint32(J))=dp
t=dp
goto j
bS:dq=0
*_i32(a,uint32(J))=dq
t=dq
goto j
bT:gx= *_i32(a,uint32(l0)+40)
if uint64(base.I64_extend_i32_u(U-gx))<uint64(dR){dr=0
ds=0
goto bV
}
goto bU
v:if uint32(aB)<uint32(w){e=aB
goto bx
}
aM=aB
goto x
bW:if ah!=aA{goto v
}
aH=0
if ah==aH{aL=aH
goto z
}
aI=cS
aJ=du
dw=ah
cc:dx=int32(*_u8(a,uint32(aI)))
dy=int32(*_u8(a,uint32(aJ)))
if dx==dy{goto cd
}
aL=dx-dy
z:if aL!=0{goto v
}
aM=e
goto x
cd:aK=1
dz=dw-aK
if dz!=0{aI=aI+aK
aJ=aJ+aK
dw=dz
goto cc
}
aL=aH
goto z
bX:dB=0
Fn23389(m,l0,e,r+t+aA+dt,dB,dB)
a=m.M
gA=m.ExcPending
if gA!=0{goto k
}
gB=int32(*_u8(a,uint32(l0)+35))
if gB==0{goto l
}
c=3
goto a
bY:c=4
goto a
b3:dD=0
aO=p+cP
Fn23389(m,l0,w,dD,dD,aO+K)
a=m.M
gE=m.ExcPending
if gE!=0{goto k
}
gF=int32(*_u8(a,uint32(l0)+35))
if gF!=0{goto ce
}
if K!=0{goto cf
}
cg:if aO==0{goto l
}
gI= *_i32(a,uint32(l0))
gJ= *_i32(a,uint32(l2))
base.MemoryCopy(m,gI+w+K,gJ+d,aO)
goto l
ce:c=3
goto a
cf:gG= *_i32(a,uint32(l0))
gH= *_i32(a,uint32(l2))
base.MemoryCopy(m,gG+w,gH+k,K)
goto cg
b4:c=3
goto a
b5:gM= *_i32(a,uint32(l0))
gN= *_i32(a,uint32(l2))
base.MemoryCopy(m,gM+w,gN+k,K)
goto b6
b7:c=4
goto a
ag:dI=3
goto ah
}
func Fn24740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aw,e,ax,ay,K,w,az,aA,aB,aC,L,aD,aE,x,N,O int32
var aF,y,P,Q,aG,z,R,S,aH,A,T,U,aI,V,aJ,c int32
var f,aK,W,X,Y,Z,aa,ab,B,g,aL,ac,aM,aN,aO,aP int32
var i,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,n,j,ad,k,ae int32
var C,o,a0,p,D,a1,af,a2,q,E,a3,ag,ah,F,ai,l int32
var aj,a4,a5,a6,ak,a7,a8,a9,al,ba,bb,bc,bd,be,bf,r int32
var am,s,bg,bh,an,bi,bj,G,bk,ao,ap,d,H,bl,bm,bn int32
var bo,bp,bq,I,br,bs,aq,J,t,u,bt,bu,ar,bv,as,bw int32
var bx,by,v,bz,bA,h,bB,at,bC,bD,bE,bF,bG,bH,bI,b int32
var bJ,bK,au,av,bL,bM,bN int64
aw=m.G0
e=aw-48
m.G0=e
ax= *_i32(a,uint32(l1)+20)
if ax!=0{goto n
}
ay=int32(*_u8(a,uint32(l0)+488))
if ay&16!=0{goto o
}
p:V= *_i32(a,uint32(l1)+44)
if V!=0{goto q
}
r:c=l0+16
f= *_i32(a,uint32(c)+8)
if 4294967293<uint32(f){goto g
}
aK= *_i32(a,uint32(c)+12)
W=4
X=int32(uint32(f)>>3)
if uint32(X)<=uint32(W){goto s
}
Y=X
t:if uint32(Y)<=uint32(f-aK){goto g
}
Z=128
aa=int32(uint32(f)>>1)
if uint32(aa)<=uint32(Z){goto u
}
ab=aa
v:if 4096<=uint32(f){goto w
}
B=ab
x:if uint32(-2-B)<=uint32(f){goto y
}
g=B+f
z:if uint32(g)<=uint32(f){goto g
}
aL=int32(*_u8(a,uint32(l1)+1075))
if aL&64==0{goto d
}
ac= *_i32(a,uint32(l1)+2064)
if ac!=0{goto A
}
aO= *(*int32)(unsafe.Add(a,_consts[164]))
if aO<=0{goto d
}
B: *_i32(a,uint32(e)+32)=g
Fn24494(m,l1,8445361,e+32)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
d:i=3
aQ=Fn25152(m,l0+36,g)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if aQ!=0{b=i
goto a
}
aS=Fn25152(m,l0+48,g)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if aS!=0{b=i
goto a
}
aU=Fn25152(m,l0+60,g)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
if aU!=0{b=i
goto a
}
aW=Fn25152(m,l0+72,g)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if aW!=0{b=i
goto a
}
aY=Fn25173(m,c,g)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
if aY!=0{b=i
goto a
}
g:n=l1+4
j=0
if l1==j{l=j
goto c
}
if n==0{l=j
goto c
}
*_i32(a,uint32(n))= -1
ad= *_i32(a,uint32(c)+12)
k= *_i32(a,uint32(c)+8)
if ad==k{l=j
goto c
}
ae= *_i32(a,uint32(c)+16)
if uint32(ae)<uint32(k){goto C
}
C=k
D:o=C+1
if uint32(o)<uint32(k){goto E
}
F:if o==0{l=j
goto c
}
a2= *_i32(a,uint32(c))
q=a2
E=0
G:a3= *_i32(a,uint32(q))
if a3==0{ah=q
F=E
goto i
}
ag=E+1
if o!=ag{q=q+4
E=ag
goto G
}
aj=0
H:if aj==0{goto I
}
a4=12
*_u8(a,uint32(l1)+1908)=uint8(a4)
a5=int32(*_u8(a,uint32(l1)+1796))
a6=a5&254
*_u8(a,uint32(l1)+1796)=uint8(a6)
ak= *_i32(a,uint32(l1)+288)
if ak!=0{goto J
}
K: *_i32(a,uint32(l1)+20)=l0
*_i32(a,uint32(l1)+1620)=0
a8= *_i32(a,uint32(l1)+8)
if a8!=0{goto L
}
M:bf= *_i32(a,uint32(l1)+2164)
*_i32(a,uint32(l1)+2164)=bf& -3
r=l0+36
am= *_i32(a,uint32(l1)+4)
s=int32(uint32(am)>>6)
bg= *_i32(a,uint32(r)+4)
if uint32(bg)<=uint32(s){goto j
}
bh= *_i32(a,uint32(r))
an=bh+s<<3
bJ= *_i64(a,uint32(an))
*_i64(a,uint32(an))=bJ|int64(1)<<(uint(base.I64_extend_i32_u(am))%64)
bi= *_i32(a,uint32(r)+8)
if uint32(bi)<=uint32(s){goto j
}
*_i32(a,uint32(r)+8)=s
j:bj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=bj+1
bK= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l0)+136)=bK+1
G= *_i32(a,uint32(l1)+40)
if G==0{goto k
}
bk=int32(*_u8(a,uint32(G)+4))
if bk&32==0{goto k
}
d=G+56
l:H= *_i32(a,uint32(d)+64)
if H==0{goto m
}
bl=int32(*_u8(a,uint32(H)+4))
if bl&32==0{goto m
}
Fn24446(m,H,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
m:bn=int32(*_u8(a,uint32(d)+68))
bo=bn|1
*_u8(a,uint32(d)+68)=uint8(bo)
au= *_i64(a,uint32(d)+40)
av=au+1
*_i64(a,uint32(d)+40)=av
*_i64(a,uint32(l1)+80)=au
if av==9223372036854775807{goto N
}
O: *_i64(a,uint32(l1)+1568)= -1
bp=int32(*_u8(a,uint32(d)+68))
bq=bp&254
*_u8(a,uint32(d)+68)=uint8(bq)
I= *_i32(a,uint32(d)+64)
if I==0{goto h
}
br=int32(*_u8(a,uint32(I)+4))
if br&32==0{goto h
}
Fn24448(m,I,l1)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
h:aq= *_i32(a,uint32(l1)+20)
if aq==0{goto e
}
J= *_i32(a,uint32(n))
if J== -1{goto e
}
t=aq+48
u=int32(uint32(J)>>6)
bt= *_i32(a,uint32(t)+4)
if uint32(bt)<=uint32(u){goto e
}
bu= *_i32(a,uint32(t))
ar=bu+u<<3
bL= *_i64(a,uint32(ar))
*_i64(a,uint32(ar))=bL|int64(1)<<(uint(base.I64_extend_i32_u(J))%64)
bv= *_i32(a,uint32(t)+8)
if uint32(bv)<=uint32(u){goto e
}
*_i32(a,uint32(t)+8)=u
e:as=Fn24742(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if as!=0{goto P
}
v= *_i32(a,uint32(l0)+144)
bM= *_i64(a,uint32(l1)+952)
*_i64(a,uint32(v)+952)=bM
bN= *_i64(a,uint32(l1)+976)
*_i64(a,uint32(v)+976)=bN
bz= *_i32(a,uint32(v)+1076)
bA= *_i32(a,uint32(l1)+1076)
*_i32(a,uint32(v)+1076)=bz&-3|bA&2
h=0
bB=int32(*_u8(a,uint32(l1)+1075))
if bB&64==h{b=h
goto a
}
at= *_i32(a,uint32(l1)+2064)
if at!=0{goto Q
}
bE= *(*int32)(unsafe.Add(a,_consts[164]))
if bE<=0{b=h
goto a
}
R:bF= *_i32(a,uint32(l1)+4)
bG= *_i32(a,uint32(l0)+4)
bH= *_i32(a,uint32(c)+12)
*_i32(a,uint32(e)+8)=bH
*_i32(a,uint32(e)+4)=bG
*_i32(a,uint32(e))=bF
Fn24494(m,l1,8443711,e)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
b=h
a:m.G0=e+48
return b
n:b=7
goto a
o:K=11
w=l0+16
az= *_i32(a,uint32(w)+12)
if az!=1{b=K
goto a
}
aA= *_i32(a,uint32(w)+8)
if aA!=0{goto S
}
L=0
T:if L==0{b=K
goto a
}
aD=int32(*_u16(a,uint32(l0)+488))
aE=aD&65519
*_u16(a,uint32(l0)+488)=uint16(aE)
x=l0+36
N= *_i32(a,uint32(x)+4)
if N!=0{goto U
}
V:y=l0+48
P= *_i32(a,uint32(y)+4)
if P!=0{goto W
}
X:z=l0+60
R= *_i32(a,uint32(z)+4)
if R!=0{goto Y
}
Z:A=l0+72
T= *_i32(a,uint32(A)+4)
if T!=0{goto aa
}
ab:goto p
S:aB= *_i32(a,uint32(w))
aC= *_i32(a,uint32(aB))
L=base.B2i32(aC!=0)
goto T
U:O=N<<3
if O!=0{goto ac
}
ad: *_i32(a,uint32(x)+8)= -1
goto V
ac:aF= *_i32(a,uint32(x))
base.MemoryFill(m,aF,int32(0),O)
goto ad
W:Q=P<<3
if Q!=0{goto ae
}
af: *_i32(a,uint32(y)+8)= -1
goto X
ae:aG= *_i32(a,uint32(y))
base.MemoryFill(m,aG,int32(0),Q)
goto af
Y:S=R<<3
if S!=0{goto ag
}
ah: *_i32(a,uint32(z)+8)= -1
goto Z
ag:aH= *_i32(a,uint32(z))
base.MemoryFill(m,aH,int32(0),S)
goto ah
aa:U=T<<3
if U!=0{goto ai
}
aj: *_i32(a,uint32(A)+8)= -1
goto ab
ai:aI= *_i32(a,uint32(A))
base.MemoryFill(m,aI,int32(0),U)
goto aj
q:Fn24741(m,V)
a=m.M
aJ=m.ExcPending
if aJ==0{*_i32(a,uint32(l1)+44)=0
goto r
}
b:return 0
s:Y=W
goto t
u:ab=Z
goto v
w:B=2048
goto x
y:g= -2
goto z
A:aM= *_i32(a,uint32(ac)+4)
if aM<=0{goto d
}
aN= *(*int32)(unsafe.Add(a,_consts[164]))
if 0<aN{goto B
}
goto d
c:aj=l
goto H
i: *_i32(a,uint32(c)+16)=F
ai=1
*_i32(a,uint32(c)+12)=ad+ai
*_i32(a,uint32(ah))=l1
*_i32(a,uint32(n))=F
l=ai
goto c
C:C=ae
goto D
E:a0= *_i32(a,uint32(c))
p=a0+C<<2+4
D=o
ak:a1= *_i32(a,uint32(p))
if a1==0{ah=p
F=D
goto i
}
af=D+1
if k!=af{p=p+4
D=af
goto ak
}
goto F
I:b=3
goto a
J:a7=0
*_u8(a,uint32(ak))=uint8(a7)
goto K
L:a9=int32(*_u8(a,uint32(l1)+1075))
if a9&64==0{goto f
}
al= *_i32(a,uint32(l1)+2064)
if al!=0{goto al
}
bc= *(*int32)(unsafe.Add(a,_consts[164]))
if bc<=0{goto f
}
am:bd= *(*int32)(unsafe.Add(a,_consts[165]))
*_i32(a,uint32(e)+16)=bd
Fn24494(m,l1,9158803,e+16)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
f: *_i32(a,uint32(l1)+8)=0
goto M
al:ba= *_i32(a,uint32(al)+4)
if ba<=0{goto f
}
bb= *(*int32)(unsafe.Add(a,_consts[164]))
if 0<bb{goto am
}
goto f
an: *_i64(a,uint32(l1)+1568)= -1
*_i64(a,uint32(l1)+80)=0
goto h
k:ao= *_i32(a,uint32(l1)+44)
if ao!=0{goto ao
}
ap= *_i32(a,uint32(l1)+20)
if ap==0{goto an
}
d=ap+368
goto l
ao:d=ao+368
goto l
N: *_i64(a,uint32(d)+40)=0
goto O
P: *_i32(a,uint32(l1)+20)=0
bx= *_i32(a,uint32(l1)+4)
Fn25177(m,c,bx)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
*_i32(a,uint32(l1)+4)= -1
b=as
goto a
Q:bC= *_i32(a,uint32(at)+4)
if bC<=0{b=h
goto a
}
bD= *(*int32)(unsafe.Add(a,_consts[164]))
if 0<bD{goto R
}
b=h
goto a
}
func Fn26864(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,ga,c,aC,d,gb,Q,z,A,aD,B,C,aE,D,E,aF int32
var F,G,aG,aH,aI,aJ,aK,aL,aM,aN,aO,R,x,gc,gd,aP int32
var ge,aQ,gf,aR,gg,gh,gi,gj,S,v,gk,gl,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,gm,gn,gp,T,n,gq,gr,a3,a4 int32
var a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,gs,gt,gu int32
var U,e,gv,gw,bi,bj,bk,bl,bm,bn,bo,V,bp,W,bq,br int32
var bs,bt,bu,bv,gx,gy,gz,gA,bw,gB,bx,gC,by,gD,bz,gE int32
var bA,gF,gG,gH,X,H,I,J,K,L,N,bB,o,Y,gI,gJ int32
var bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int32
var gK,gL,gM,bS,p,Z,gN,gO,bT,bU,bV,bW,bX,bY,bZ,b0 int32
var b1,b2,b3,b4,b5,b6,b7,b8,gP,gQ,gR,b9,q,aa,gS,gT int32
var ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp int32
var gU,gV,gW,cq,r,ab,gX,gY,cr,cs,ct,cu,cv,cw,cx,cy int32
var cz,cA,cB,cC,cD,cE,cF,cG,gZ,g0,g1,O,P,f,ac,g2 int32
var g3,cH,cI,cJ,cK,cL,cM,cN,ad,cO,ae,cP,cQ,cR,cS,cT int32
var cU,g4,g5,g6,g7,cV,cW,g8,cX,g9,cY,ha,cZ,hb,c0,hc int32
var hd,g,af,he,hf,c1,c2,c3,c4,c5,c6,c7,ag,c8,ah,c9 int32
var da,db,dc,dd,de,hg,hh,hi,hj,df,dg,hk,dh,hl,di,hm int32
var dj,hn,dk,ho,hp,h,ai,hq,hr,dl,dm,dn,do,dp,dq,dr int32
var aj,ds,ak,dt,du,dv,dw,dx,dy,hs,ht,hu,hv,dz,dA,hw int32
var dB,hx,dC,hy,dD,hz,dE,hA,hB,i,al,hC,hD,dF,dG,dH int32
var dI,dJ,dK,dL,am,dM,an,dN,dO,dP,dQ,dR,dS,hE,hF,hG int32
var hH,dT,dU,hI,dV,hJ,dW,hK,dX,hL,dY,hM,hN,dZ,d0,d1 int32
var d2,d3,d4,d5,s,ao,hO,hP,d6,d7,d8,d9,ea,eb,ec,ed int32
var ee,ef,eg,eh,ei,ej,ek,el,hQ,hR,hS,em,t,ap,hT,hU int32
var en,eo,ep,eq,er,es,et,eu,ev,ew,ex,ey,ez,eA,eB,eC int32
var hV,hW,hX,eD,eE,j,aq,hY,hZ,eF,eG,eH,eI,eJ,eK,eL int32
var ar,eM,as,eN,eO,eP,eQ,eR,eS,h0,h1,h2,h3,eT,eU,h4 int32
var eV,h5,eW,h6,eX,h7,eY,h8,h9,k,at,ia,ib,eZ,e0,e1 int32
var e2,e3,e4,e5,au,e6,av,e7,e8,e9,fa,fb,fc,ic,id,ie int32
var ig,fd,fe,ih,ff,ii,fg,ij,fh,ik,fi,il,im,y,aw,in int32
var io,fj,ip,fk,iq,fl,fm,ir,is,it,iu,w,ax,iv,iw,fn int32
var fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy,ix,iy,iz,fz,u int32
var ay,iA,iB,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM int32
var fN,fO,fP,iC,iD,iE,l,az,iF,iG,fQ,fR,fS,fT,fU,fV int32
var fW,aA,fX,aB,fY,fZ,f0,f1,f2,f3,iH,iI,iJ,iK,f4,f5 int32
var iL,f6,iM,f7,iN,f8,iO,f9,iP,iQ int32
b= *_i32(a,uint32(l2)+4)
ga=int32(*_u8(a,uint32(l3)+76))
if ga!=0{goto b
}
gH=int32(*_u8(a,uint32(l2)))
X=base.I32_rotl(gH,int32(31))
switch l4-1{case 0:goto c
case 1:goto d
default:}
switch X-2{case 0:goto e
case 1:goto f
case 2:goto g
default:case 5:goto h
}
a:return
b:c= *_i32(a,uint32(l3)+72)
aC=1
d=l0<<(uint(aC)%32)
gb=int32(*_u8(a,uint32(l2)))
Q=base.I32_rotl(gb,int32(31))
switch l4-aC{case 0:goto i
case 1:goto j
default:}
switch Q-2{case 0:goto k
case 1:goto l
case 2:goto m
default:goto a
case 5:goto n
}
i:switch Q-2{case 0:goto o
case 1:goto p
case 2:goto q
default:goto a
case 5:goto r
}
j:switch Q-2{case 0:goto s
case 1:goto t
case 2:goto u
default:goto a
case 5:}
F=b+16
G=b+32
Fn26858(m,d,l1,b,F,G,c)
a=m.M
Fn26858(m,d+l1<<3,l1,b,F,G,c)
a=m.M
aG=d+l1<<4
Fn26858(m,aG,l1,b,F,G,c)
a=m.M
Fn26858(m,aG+l1<<3,l1,b,F,G,c)
a=m.M
return
u:D=b+16
E=b+32
Fn26853(m,d,l1,b,D,E,c)
a=m.M
Fn26853(m,d+l1<<3,l1,b,D,E,c)
a=m.M
aF=d+l1<<4
Fn26853(m,aF,l1,b,D,E,c)
a=m.M
Fn26853(m,aF+l1<<3,l1,b,D,E,c)
a=m.M
return
t:B=b+16
C=b+32
Fn26851(m,d,l1,b,B,C,c)
a=m.M
Fn26851(m,d+l1<<3,l1,b,B,C,c)
a=m.M
aE=d+l1<<4
Fn26851(m,aE,l1,b,B,C,c)
a=m.M
Fn26851(m,aE+l1<<3,l1,b,B,C,c)
a=m.M
return
s:z=b+16
A=b+32
Fn26839(m,d,l1,b,z,A,c)
a=m.M
Fn26839(m,d+l1<<3,l1,b,z,A,c)
a=m.M
aD=d+l1<<4
Fn26839(m,aD,l1,b,z,A,c)
a=m.M
Fn26839(m,aD+l1<<3,l1,b,z,A,c)
a=m.M
return
r:aN=b+16
aO=b+32
Fn26858(m,d,l1,b,aN,aO,c)
a=m.M
Fn26858(m,d+l1<<3,l1,b,aN,aO,c)
a=m.M
return
q:aL=b+16
aM=b+32
Fn26853(m,d,l1,b,aL,aM,c)
a=m.M
Fn26853(m,d+l1<<3,l1,b,aL,aM,c)
a=m.M
return
p:aJ=b+16
aK=b+32
Fn26851(m,d,l1,b,aJ,aK,c)
a=m.M
Fn26851(m,d+l1<<3,l1,b,aJ,aK,c)
a=m.M
return
o:aH=b+16
aI=b+32
Fn26839(m,d,l1,b,aH,aI,c)
a=m.M
Fn26839(m,d+l1<<3,l1,b,aH,aI,c)
a=m.M
return
n:U=4
e=d-14
v:if U!=0{goto w
}
return
m:T=4
n=d-8
x:if T!=0{goto y
}
return
l:S=4
v=d-6
z:if S!=0{goto A
}
return
k:R=4
x=d+2
B:if R==0{return
}
gc=int32(*_u8(a,uint32(b+16)))
gd=int32(*_u8(a,uint32(b)))
aP=x-6
ge=int32(*_u16(a,uint32(aP)))
aQ=x-4
gf=int32(*_u16(a,uint32(aQ)))
aR=x-2
gg=int32(*_u16(a,uint32(aR)))
gh=int32(*_u16(a,uint32(x)))
gi=Fn26835(m,gc,gd,ge,gf,gg,gh,c)
a=m.M
gj=int32(*_u8(a,uint32(b+32)))
Fn26836(m,gi,gj,aP,aQ,aR,x,c)
a=m.M
R=R-1
x=x+l1<<1
goto B
A:gk=int32(*_u8(a,uint32(b+16)))
gl=int32(*_u8(a,uint32(b)))
aS=int32(*_u16(a,uint32(v)))
aT=v+2
aU=int32(*_u16(a,uint32(aT)))
aV=v+4
aW=int32(*_u16(a,uint32(aV)))
aX=v+6
aY=int32(*_u16(a,uint32(aX)))
aZ=v+8
a0=int32(*_u16(a,uint32(aZ)))
a1=v+10
a2=int32(*_u16(a,uint32(a1)))
gm=Fn26846(m,gk,gl,aS,aU,aW,aY,a0,a2,c)
a=m.M
gn=int32(*_u8(a,uint32(b+32)))
gp=Fn26847(m,aS,aU,aW,aY,a0,a2,c)
a=m.M
Fn26848(m,gm,gn,gp,v,aT,aV,aX,aZ,a1,c)
a=m.M
S=S-1
v=v+l1<<1
goto z
y:gq=int32(*_u8(a,uint32(b+16)))
gr=int32(*_u8(a,uint32(b)))
a3=int32(*_u16(a,uint32(n)))
a4=n+2
a5=int32(*_u16(a,uint32(a4)))
a6=n+4
a7=int32(*_u16(a,uint32(a6)))
a8=n+6
a9=int32(*_u16(a,uint32(a8)))
ba=n+8
bb=int32(*_u16(a,uint32(ba)))
bc=n+10
bd=int32(*_u16(a,uint32(bc)))
be=n+12
bf=int32(*_u16(a,uint32(be)))
bg=n+14
bh=int32(*_u16(a,uint32(bg)))
gs=Fn26842(m,gq,gr,a3,a5,a7,a9,bb,bd,bf,bh,c)
a=m.M
gt=int32(*_u8(a,uint32(b+32)))
gu=Fn26843(m,a3,a5,a7,a9,bb,bd,bf,bh,c)
a=m.M
Fn26844(m,gs,gt,gu,n,a4,a6,a8,ba,bc,be,bg,c)
a=m.M
T=T-1
n=n+l1<<1
goto x
w:gv=int32(*_u8(a,uint32(b+16)))
gw=int32(*_u8(a,uint32(b)))
bi=e+6
bj=int32(*_u16(a,uint32(bi)))
bk=e+8
bl=int32(*_u16(a,uint32(bk)))
bm=e+10
bn=int32(*_u16(a,uint32(bm)))
bo=e+12
V=int32(*_u16(a,uint32(bo)))
bp=e+14
W=int32(*_u16(a,uint32(bp)))
bq=e+16
br=int32(*_u16(a,uint32(bq)))
bs=e+18
bt=int32(*_u16(a,uint32(bs)))
bu=e+20
bv=int32(*_u16(a,uint32(bu)))
gx=Fn26842(m,gv,gw,bj,bl,bn,V,W,br,bt,bv,c)
a=m.M
gy=int32(*_u8(a,uint32(b+32)))
gz=Fn26843(m,bj,bl,bn,V,W,br,bt,bv,c)
a=m.M
gA=int32(*_u16(a,uint32(e)))
bw=e+2
gB=int32(*_u16(a,uint32(bw)))
bx=e+4
gC=int32(*_u16(a,uint32(bx)))
by=e+22
gD=int32(*_u16(a,uint32(by)))
bz=e+24
gE=int32(*_u16(a,uint32(bz)))
bA=e+26
gF=int32(*_u16(a,uint32(bA)))
gG=Fn26843(m,gA,gB,gC,V,W,gD,gE,gF,c)
a=m.M
Fn26856(m,gx,gy,gz,gG,e,bw,bx,bi,bk,bm,bo,bp,bq,bs,bu,by,bz,bA,c)
a=m.M
U=U-1
e=e+l1<<1
goto v
c:switch X-2{case 0:goto C
case 1:goto D
case 2:goto E
default:goto a
case 5:goto F
}
d:switch X-2{case 0:goto G
case 1:goto H
case 2:goto I
default:goto a
case 5:}
O=b+16
P=b+32
f=l0-7
ac=4
J:if ac!=0{goto K
}
g=l0+l1<<2-7
af=4
L:if af!=0{goto M
}
h=l0+l1<<3-7
ai=4
N:if ai!=0{goto O
}
i=l0+l1*12-7
al=4
P:if al!=0{goto Q
}
return
I:L=b+16
N=b+32
bB=4
o=l0-bB
Y=bB
R:if Y!=0{goto S
}
bS=4
p=l0+l1<<2-bS
Z=bS
T:if Z!=0{goto U
}
b9=4
q=l0+l1<<3-b9
aa=b9
V:if aa!=0{goto W
}
cq=4
r=l0+l1*12-cq
ab=cq
X:if ab!=0{goto Y
}
return
H:J=b+16
K=b+32
Fn26827(m,l0,l1,b,J,K)
a=m.M
Fn26827(m,l0+l1<<2,l1,b,J,K)
a=m.M
Fn26827(m,l0+l1<<3,l1,b,J,K)
a=m.M
Fn26827(m,l0+l1*12,l1,b,J,K)
a=m.M
return
G:H=b+16
I=b+32
Fn26814(m,l0,l1,b,H,I)
a=m.M
Fn26814(m,l0+l1<<2,l1,b,H,I)
a=m.M
Fn26814(m,l0+l1<<3,l1,b,H,I)
a=m.M
Fn26814(m,l0+l1*12,l1,b,H,I)
a=m.M
return
S:gI=int32(*_u8(a,uint32(L)))
gJ=int32(*_u8(a,uint32(b)))
bC=int32(*_u8(a,uint32(o)))
bD=1
bE=o+bD
bF=int32(*_u8(a,uint32(bE)))
bG=o+2
bH=int32(*_u8(a,uint32(bG)))
bI=o+3
bJ=int32(*_u8(a,uint32(bI)))
bK=o+4
bL=int32(*_u8(a,uint32(bK)))
bM=o+5
bN=int32(*_u8(a,uint32(bM)))
bO=o+6
bP=int32(*_u8(a,uint32(bO)))
bQ=o+7
bR=int32(*_u8(a,uint32(bQ)))
gK=Fn26824(m,gI,gJ,bC,bF,bH,bJ,bL,bN,bP,bR)
a=m.M
gL=int32(*_u8(a,uint32(N)))
gM=Fn26825(m,bC,bF,bH,bJ,bL,bN,bP,bR)
a=m.M
Fn26826(m,gK,gL,gM,o,bE,bG,bI,bK,bM,bO,bQ)
a=m.M
o=o+l1
Y=Y-bD
goto R
U:gN=int32(*_u8(a,uint32(L)))
gO=int32(*_u8(a,uint32(b)))
bT=int32(*_u8(a,uint32(p)))
bU=1
bV=p+bU
bW=int32(*_u8(a,uint32(bV)))
bX=p+2
bY=int32(*_u8(a,uint32(bX)))
bZ=p+3
b0=int32(*_u8(a,uint32(bZ)))
b1=p+4
b2=int32(*_u8(a,uint32(b1)))
b3=p+5
b4=int32(*_u8(a,uint32(b3)))
b5=p+6
b6=int32(*_u8(a,uint32(b5)))
b7=p+7
b8=int32(*_u8(a,uint32(b7)))
gP=Fn26824(m,gN,gO,bT,bW,bY,b0,b2,b4,b6,b8)
a=m.M
gQ=int32(*_u8(a,uint32(N)))
gR=Fn26825(m,bT,bW,bY,b0,b2,b4,b6,b8)
a=m.M
Fn26826(m,gP,gQ,gR,p,bV,bX,bZ,b1,b3,b5,b7)
a=m.M
p=p+l1
Z=Z-bU
goto T
W:gS=int32(*_u8(a,uint32(L)))
gT=int32(*_u8(a,uint32(b)))
ca=int32(*_u8(a,uint32(q)))
cb=1
cc=q+cb
cd=int32(*_u8(a,uint32(cc)))
ce=q+2
cf=int32(*_u8(a,uint32(ce)))
cg=q+3
ch=int32(*_u8(a,uint32(cg)))
ci=q+4
cj=int32(*_u8(a,uint32(ci)))
ck=q+5
cl=int32(*_u8(a,uint32(ck)))
cm=q+6
cn=int32(*_u8(a,uint32(cm)))
co=q+7
cp=int32(*_u8(a,uint32(co)))
gU=Fn26824(m,gS,gT,ca,cd,cf,ch,cj,cl,cn,cp)
a=m.M
gV=int32(*_u8(a,uint32(N)))
gW=Fn26825(m,ca,cd,cf,ch,cj,cl,cn,cp)
a=m.M
Fn26826(m,gU,gV,gW,q,cc,ce,cg,ci,ck,cm,co)
a=m.M
q=q+l1
aa=aa-cb
goto V
Y:gX=int32(*_u8(a,uint32(L)))
gY=int32(*_u8(a,uint32(b)))
cr=int32(*_u8(a,uint32(r)))
cs=1
ct=r+cs
cu=int32(*_u8(a,uint32(ct)))
cv=r+2
cw=int32(*_u8(a,uint32(cv)))
cx=r+3
cy=int32(*_u8(a,uint32(cx)))
cz=r+4
cA=int32(*_u8(a,uint32(cz)))
cB=r+5
cC=int32(*_u8(a,uint32(cB)))
cD=r+6
cE=int32(*_u8(a,uint32(cD)))
cF=r+7
cG=int32(*_u8(a,uint32(cF)))
gZ=Fn26824(m,gX,gY,cr,cu,cw,cy,cA,cC,cE,cG)
a=m.M
g0=int32(*_u8(a,uint32(N)))
g1=Fn26825(m,cr,cu,cw,cy,cA,cC,cE,cG)
a=m.M
Fn26826(m,gZ,g0,g1,r,ct,cv,cx,cz,cB,cD,cF)
a=m.M
r=r+l1
ab=ab-cs
goto X
K:g2=int32(*_u8(a,uint32(O)))
g3=int32(*_u8(a,uint32(b)))
cH=f+3
cI=int32(*_u8(a,uint32(cH)))
cJ=f+4
cK=int32(*_u8(a,uint32(cJ)))
cL=f+5
cM=int32(*_u8(a,uint32(cL)))
cN=f+6
ad=int32(*_u8(a,uint32(cN)))
cO=f+7
ae=int32(*_u8(a,uint32(cO)))
cP=f+8
cQ=int32(*_u8(a,uint32(cP)))
cR=f+9
cS=int32(*_u8(a,uint32(cR)))
cT=f+10
cU=int32(*_u8(a,uint32(cT)))
g4=Fn26824(m,g2,g3,cI,cK,cM,ad,ae,cQ,cS,cU)
a=m.M
g5=int32(*_u8(a,uint32(P)))
g6=Fn26825(m,cI,cK,cM,ad,ae,cQ,cS,cU)
a=m.M
g7=int32(*_u8(a,uint32(f)))
cV=1
cW=f+cV
g8=int32(*_u8(a,uint32(cW)))
cX=f+2
g9=int32(*_u8(a,uint32(cX)))
cY=f+11
ha=int32(*_u8(a,uint32(cY)))
cZ=f+12
hb=int32(*_u8(a,uint32(cZ)))
c0=f+13
hc=int32(*_u8(a,uint32(c0)))
hd=Fn26825(m,g7,g8,g9,ad,ae,ha,hb,hc)
a=m.M
Fn26832(m,g4,g5,g6,hd,f,cW,cX,cH,cJ,cL,cN,cO,cP,cR,cT,cY,cZ,c0)
a=m.M
f=f+l1
ac=ac-cV
goto J
M:he=int32(*_u8(a,uint32(O)))
hf=int32(*_u8(a,uint32(b)))
c1=g+3
c2=int32(*_u8(a,uint32(c1)))
c3=g+4
c4=int32(*_u8(a,uint32(c3)))
c5=g+5
c6=int32(*_u8(a,uint32(c5)))
c7=g+6
ag=int32(*_u8(a,uint32(c7)))
c8=g+7
ah=int32(*_u8(a,uint32(c8)))
c9=g+8
da=int32(*_u8(a,uint32(c9)))
db=g+9
dc=int32(*_u8(a,uint32(db)))
dd=g+10
de=int32(*_u8(a,uint32(dd)))
hg=Fn26824(m,he,hf,c2,c4,c6,ag,ah,da,dc,de)
a=m.M
hh=int32(*_u8(a,uint32(P)))
hi=Fn26825(m,c2,c4,c6,ag,ah,da,dc,de)
a=m.M
hj=int32(*_u8(a,uint32(g)))
df=1
dg=g+df
hk=int32(*_u8(a,uint32(dg)))
dh=g+2
hl=int32(*_u8(a,uint32(dh)))
di=g+11
hm=int32(*_u8(a,uint32(di)))
dj=g+12
hn=int32(*_u8(a,uint32(dj)))
dk=g+13
ho=int32(*_u8(a,uint32(dk)))
hp=Fn26825(m,hj,hk,hl,ag,ah,hm,hn,ho)
a=m.M
Fn26832(m,hg,hh,hi,hp,g,dg,dh,c1,c3,c5,c7,c8,c9,db,dd,di,dj,dk)
a=m.M
g=g+l1
af=af-df
goto L
O:hq=int32(*_u8(a,uint32(O)))
hr=int32(*_u8(a,uint32(b)))
dl=h+3
dm=int32(*_u8(a,uint32(dl)))
dn=h+4
do=int32(*_u8(a,uint32(dn)))
dp=h+5
dq=int32(*_u8(a,uint32(dp)))
dr=h+6
aj=int32(*_u8(a,uint32(dr)))
ds=h+7
ak=int32(*_u8(a,uint32(ds)))
dt=h+8
du=int32(*_u8(a,uint32(dt)))
dv=h+9
dw=int32(*_u8(a,uint32(dv)))
dx=h+10
dy=int32(*_u8(a,uint32(dx)))
hs=Fn26824(m,hq,hr,dm,do,dq,aj,ak,du,dw,dy)
a=m.M
ht=int32(*_u8(a,uint32(P)))
hu=Fn26825(m,dm,do,dq,aj,ak,du,dw,dy)
a=m.M
hv=int32(*_u8(a,uint32(h)))
dz=1
dA=h+dz
hw=int32(*_u8(a,uint32(dA)))
dB=h+2
hx=int32(*_u8(a,uint32(dB)))
dC=h+11
hy=int32(*_u8(a,uint32(dC)))
dD=h+12
hz=int32(*_u8(a,uint32(dD)))
dE=h+13
hA=int32(*_u8(a,uint32(dE)))
hB=Fn26825(m,hv,hw,hx,aj,ak,hy,hz,hA)
a=m.M
Fn26832(m,hs,ht,hu,hB,h,dA,dB,dl,dn,dp,dr,ds,dt,dv,dx,dC,dD,dE)
a=m.M
h=h+l1
ai=ai-dz
goto N
Q:hC=int32(*_u8(a,uint32(O)))
hD=int32(*_u8(a,uint32(b)))
dF=i+3
dG=int32(*_u8(a,uint32(dF)))
dH=i+4
dI=int32(*_u8(a,uint32(dH)))
dJ=i+5
dK=int32(*_u8(a,uint32(dJ)))
dL=i+6
am=int32(*_u8(a,uint32(dL)))
dM=i+7
an=int32(*_u8(a,uint32(dM)))
dN=i+8
dO=int32(*_u8(a,uint32(dN)))
dP=i+9
dQ=int32(*_u8(a,uint32(dP)))
dR=i+10
dS=int32(*_u8(a,uint32(dR)))
hE=Fn26824(m,hC,hD,dG,dI,dK,am,an,dO,dQ,dS)
a=m.M
hF=int32(*_u8(a,uint32(P)))
hG=Fn26825(m,dG,dI,dK,am,an,dO,dQ,dS)
a=m.M
hH=int32(*_u8(a,uint32(i)))
dT=1
dU=i+dT
hI=int32(*_u8(a,uint32(dU)))
dV=i+2
hJ=int32(*_u8(a,uint32(dV)))
dW=i+11
hK=int32(*_u8(a,uint32(dW)))
dX=i+12
hL=int32(*_u8(a,uint32(dX)))
dY=i+13
hM=int32(*_u8(a,uint32(dY)))
hN=Fn26825(m,hH,hI,hJ,am,an,hK,hL,hM)
a=m.M
Fn26832(m,hE,hF,hG,hN,i,dU,dV,dF,dH,dJ,dL,dM,dN,dP,dR,dW,dX,dY)
a=m.M
i=i+l1
al=al-dT
goto P
F:eD=b+16
eE=b+32
j=l0-7
aq=4
Z:if aq!=0{goto aa
}
k=l0+l1<<2-7
at=4
ab:if at!=0{goto ac
}
return
E:d3=b+16
d4=b+32
d5=4
s=l0-d5
ao=d5
ad:if ao!=0{goto ae
}
em=4
t=l0+l1<<2-em
ap=em
af:if ap!=0{goto ag
}
return
D:d1=b+16
d2=b+32
Fn26827(m,l0,l1,b,d1,d2)
a=m.M
Fn26827(m,l0+l1<<2,l1,b,d1,d2)
a=m.M
return
C:dZ=b+16
d0=b+32
Fn26814(m,l0,l1,b,dZ,d0)
a=m.M
Fn26814(m,l0+l1<<2,l1,b,dZ,d0)
a=m.M
return
ae:hO=int32(*_u8(a,uint32(d3)))
hP=int32(*_u8(a,uint32(b)))
d6=int32(*_u8(a,uint32(s)))
d7=1
d8=s+d7
d9=int32(*_u8(a,uint32(d8)))
ea=s+2
eb=int32(*_u8(a,uint32(ea)))
ec=s+3
ed=int32(*_u8(a,uint32(ec)))
ee=s+4
ef=int32(*_u8(a,uint32(ee)))
eg=s+5
eh=int32(*_u8(a,uint32(eg)))
ei=s+6
ej=int32(*_u8(a,uint32(ei)))
ek=s+7
el=int32(*_u8(a,uint32(ek)))
hQ=Fn26824(m,hO,hP,d6,d9,eb,ed,ef,eh,ej,el)
a=m.M
hR=int32(*_u8(a,uint32(d4)))
hS=Fn26825(m,d6,d9,eb,ed,ef,eh,ej,el)
a=m.M
Fn26826(m,hQ,hR,hS,s,d8,ea,ec,ee,eg,ei,ek)
a=m.M
s=s+l1
ao=ao-d7
goto ad
ag:hT=int32(*_u8(a,uint32(d3)))
hU=int32(*_u8(a,uint32(b)))
en=int32(*_u8(a,uint32(t)))
eo=1
ep=t+eo
eq=int32(*_u8(a,uint32(ep)))
er=t+2
es=int32(*_u8(a,uint32(er)))
et=t+3
eu=int32(*_u8(a,uint32(et)))
ev=t+4
ew=int32(*_u8(a,uint32(ev)))
ex=t+5
ey=int32(*_u8(a,uint32(ex)))
ez=t+6
eA=int32(*_u8(a,uint32(ez)))
eB=t+7
eC=int32(*_u8(a,uint32(eB)))
hV=Fn26824(m,hT,hU,en,eq,es,eu,ew,ey,eA,eC)
a=m.M
hW=int32(*_u8(a,uint32(d4)))
hX=Fn26825(m,en,eq,es,eu,ew,ey,eA,eC)
a=m.M
Fn26826(m,hV,hW,hX,t,ep,er,et,ev,ex,ez,eB)
a=m.M
t=t+l1
ap=ap-eo
goto af
aa:hY=int32(*_u8(a,uint32(eD)))
hZ=int32(*_u8(a,uint32(b)))
eF=j+3
eG=int32(*_u8(a,uint32(eF)))
eH=j+4
eI=int32(*_u8(a,uint32(eH)))
eJ=j+5
eK=int32(*_u8(a,uint32(eJ)))
eL=j+6
ar=int32(*_u8(a,uint32(eL)))
eM=j+7
as=int32(*_u8(a,uint32(eM)))
eN=j+8
eO=int32(*_u8(a,uint32(eN)))
eP=j+9
eQ=int32(*_u8(a,uint32(eP)))
eR=j+10
eS=int32(*_u8(a,uint32(eR)))
h0=Fn26824(m,hY,hZ,eG,eI,eK,ar,as,eO,eQ,eS)
a=m.M
h1=int32(*_u8(a,uint32(eE)))
h2=Fn26825(m,eG,eI,eK,ar,as,eO,eQ,eS)
a=m.M
h3=int32(*_u8(a,uint32(j)))
eT=1
eU=j+eT
h4=int32(*_u8(a,uint32(eU)))
eV=j+2
h5=int32(*_u8(a,uint32(eV)))
eW=j+11
h6=int32(*_u8(a,uint32(eW)))
eX=j+12
h7=int32(*_u8(a,uint32(eX)))
eY=j+13
h8=int32(*_u8(a,uint32(eY)))
h9=Fn26825(m,h3,h4,h5,ar,as,h6,h7,h8)
a=m.M
Fn26832(m,h0,h1,h2,h9,j,eU,eV,eF,eH,eJ,eL,eM,eN,eP,eR,eW,eX,eY)
a=m.M
j=j+l1
aq=aq-eT
goto Z
ac:ia=int32(*_u8(a,uint32(eD)))
ib=int32(*_u8(a,uint32(b)))
eZ=k+3
e0=int32(*_u8(a,uint32(eZ)))
e1=k+4
e2=int32(*_u8(a,uint32(e1)))
e3=k+5
e4=int32(*_u8(a,uint32(e3)))
e5=k+6
au=int32(*_u8(a,uint32(e5)))
e6=k+7
av=int32(*_u8(a,uint32(e6)))
e7=k+8
e8=int32(*_u8(a,uint32(e7)))
e9=k+9
fa=int32(*_u8(a,uint32(e9)))
fb=k+10
fc=int32(*_u8(a,uint32(fb)))
ic=Fn26824(m,ia,ib,e0,e2,e4,au,av,e8,fa,fc)
a=m.M
id=int32(*_u8(a,uint32(eE)))
ie=Fn26825(m,e0,e2,e4,au,av,e8,fa,fc)
a=m.M
ig=int32(*_u8(a,uint32(k)))
fd=1
fe=k+fd
ih=int32(*_u8(a,uint32(fe)))
ff=k+2
ii=int32(*_u8(a,uint32(ff)))
fg=k+11
ij=int32(*_u8(a,uint32(fg)))
fh=k+12
ik=int32(*_u8(a,uint32(fh)))
fi=k+13
il=int32(*_u8(a,uint32(fi)))
im=Fn26825(m,ig,ih,ii,au,av,ij,ik,il)
a=m.M
Fn26832(m,ic,id,ie,im,k,fe,ff,eZ,e1,e3,e5,e6,e7,e9,fb,fg,fh,fi)
a=m.M
k=k+l1
at=at-fd
goto ab
h:l=l0-7
az=4
ah:if az!=0{goto ai
}
goto a
g:fz=4
u=l0-fz
ay=fz
aj:if ay!=0{goto ak
}
return
f:w=l0-3
ax=4
al:if ax!=0{goto am
}
return
e:y=l0+1
aw=4
an:if aw==0{return
}
in=int32(*_u8(a,uint32(b+16)))
io=int32(*_u8(a,uint32(b)))
fj=y-3
ip=int32(*_u8(a,uint32(fj)))
fk=y-2
iq=int32(*_u8(a,uint32(fk)))
fl=1
fm=y-fl
ir=int32(*_u8(a,uint32(fm)))
is=int32(*_u8(a,uint32(y)))
it=Fn26810(m,in,io,ip,iq,ir,is)
a=m.M
iu=int32(*_u8(a,uint32(b+32)))
Fn26811(m,it,iu,fj,fk,fm,y)
a=m.M
y=y+l1
aw=aw-fl
goto an
am:iv=int32(*_u8(a,uint32(b+16)))
iw=int32(*_u8(a,uint32(b)))
fn=int32(*_u8(a,uint32(w)))
fo=1
fp=w+fo
fq=int32(*_u8(a,uint32(fp)))
fr=w+2
fs=int32(*_u8(a,uint32(fr)))
ft=w+3
fu=int32(*_u8(a,uint32(ft)))
fv=w+4
fw=int32(*_u8(a,uint32(fv)))
fx=w+5
fy=int32(*_u8(a,uint32(fx)))
ix=Fn26818(m,iv,iw,fn,fq,fs,fu,fw,fy)
a=m.M
iy=int32(*_u8(a,uint32(b+32)))
iz=Fn26819(m,fn,fq,fs,fu,fw,fy)
a=m.M
Fn26820(m,ix,iy,iz,w,fp,fr,ft,fv,fx)
a=m.M
w=w+l1
ax=ax-fo
goto al
ak:iA=int32(*_u8(a,uint32(b+16)))
iB=int32(*_u8(a,uint32(b)))
fA=int32(*_u8(a,uint32(u)))
fB=1
fC=u+fB
fD=int32(*_u8(a,uint32(fC)))
fE=u+2
fF=int32(*_u8(a,uint32(fE)))
fG=u+3
fH=int32(*_u8(a,uint32(fG)))
fI=u+4
fJ=int32(*_u8(a,uint32(fI)))
fK=u+5
fL=int32(*_u8(a,uint32(fK)))
fM=u+6
fN=int32(*_u8(a,uint32(fM)))
fO=u+7
fP=int32(*_u8(a,uint32(fO)))
iC=Fn26824(m,iA,iB,fA,fD,fF,fH,fJ,fL,fN,fP)
a=m.M
iD=int32(*_u8(a,uint32(b+32)))
iE=Fn26825(m,fA,fD,fF,fH,fJ,fL,fN,fP)
a=m.M
Fn26826(m,iC,iD,iE,u,fC,fE,fG,fI,fK,fM,fO)
a=m.M
u=u+l1
ay=ay-fB
goto aj
ai:iF=int32(*_u8(a,uint32(b+16)))
iG=int32(*_u8(a,uint32(b)))
fQ=l+3
fR=int32(*_u8(a,uint32(fQ)))
fS=l+4
fT=int32(*_u8(a,uint32(fS)))
fU=l+5
fV=int32(*_u8(a,uint32(fU)))
fW=l+6
aA=int32(*_u8(a,uint32(fW)))
fX=l+7
aB=int32(*_u8(a,uint32(fX)))
fY=l+8
fZ=int32(*_u8(a,uint32(fY)))
f0=l+9
f1=int32(*_u8(a,uint32(f0)))
f2=l+10
f3=int32(*_u8(a,uint32(f2)))
iH=Fn26824(m,iF,iG,fR,fT,fV,aA,aB,fZ,f1,f3)
a=m.M
iI=int32(*_u8(a,uint32(b+32)))
iJ=Fn26825(m,fR,fT,fV,aA,aB,fZ,f1,f3)
a=m.M
iK=int32(*_u8(a,uint32(l)))
f4=1
f5=l+f4
iL=int32(*_u8(a,uint32(f5)))
f6=l+2
iM=int32(*_u8(a,uint32(f6)))
f7=l+11
iN=int32(*_u8(a,uint32(f7)))
f8=l+12
iO=int32(*_u8(a,uint32(f8)))
f9=l+13
iP=int32(*_u8(a,uint32(f9)))
iQ=Fn26825(m,iK,iL,iM,aA,aB,iN,iO,iP)
a=m.M
Fn26832(m,iH,iI,iJ,iQ,l,f5,f6,fQ,fS,fU,fW,fX,fY,f0,f2,f7,f8,f9)
a=m.M
l=l+l1
az=az-f4
goto ah
}
func Fn29374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var a0,P,a1,a2,a3,b,a4,Q,a5,a6,a7,a8,a9,w,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,R,bk,bl,bm,i,bn,bo,S int32
var T,j,x,y,bp,bq,br,bs,k,bt,bu,z,U,bv,V,W int32
var bw,bx,X,Y,by,bz,A,Z,bA,aa,ab,bB,bC,ac,ad,bD int32
var bE,B,bF,bG,f,ae,af,ag,ah,bH,ai,aj,bI,bJ,ak,bK int32
var bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,al,am,g,bV,an,ao int32
var d,bW,ap,aq,ar,as,bX,bY,C,l,D,bZ,E,b0,at,n int32
var au,b1,av,F,aw,G,ax,ay,az,aA,aB,b2,aC,H,aD,I int32
var aE,aF,aG,aH,aI,aJ,o,aK,aL,b3,aM,J,aN,K,aO,aP int32
var aQ,aR,aS,aT,p,q,b4,aU,aV,aW,h,L,aX,N,b5,b6 int32
var b7,b8,b9,ca,c,r,cb,cc,aY,s,t,aZ,e,cd,ce,O int32
var u,v,cf,cg int32
var ch,ci,cj,ck,cl,cm,cn,co,cp int64
a0=l8
P=0
Fn29348(m,l0,l1,l2,l4,l5,l7)
a=m.M
a1= *_i32(a,uint32(l2)+uint32(_consts[166]))
Fn29354(m,l0,l2,l4,l5,l7,P,P)
a=m.M
a2=m.ExcPending
if a2!=0{goto d
}
a3= *_i32(a,uint32(l2)+uint32(_consts[167]))
b= *_i32(a,uint32(a3))
*_u8(a,uint32(b)+1)=uint8(a0)
Fn27576(m,l0,l2,l9,l4,l5,l7,l6)
a=m.M
a4=m.ExcPending
if a4!=0{goto d
}
Q= *_i32(a,uint32(l0)+uint32(_consts[168]))
a5= *_i32(a,uint32(Q)+100)
a6= *_i32(a,uint32(Q)+96)
if l6==0{goto q
}
r:a9= *_i32(a,uint32(l2)+uint32(_consts[167]))
w= *_i32(a,uint32(a9))
ba=int32(*_u8(a,uint32(w)+155))
if ba&128!=0{goto j
}
bb=int32(*_i8(a,uint32(w)+16))
if 0<bb{goto j
}
bc=0
*_u8(a,uint32(w)+132)=uint8(bc)
j:Fn29356(m,l0,l1,l2,l3,l6,l7)
a=m.M
bd=m.ExcPending
if bd!=0{goto d
}
if l6!=0{goto k
}
be=int32(*_u16(a,uint32(l2)+uint32(_consts[169])))
bf=int32(*_u8(a,uint32(l7)+uint32(_consts[170])))
bg=int32(*_u8(a,uint32(l7)+uint32(_consts[171])))
bh=be+bf*bg
*_u16(a,uint32(l2)+uint32(_consts[169]))=uint16(bh)
bi=int32(*_u8(a,uint32(l2)+236))
if bi==1{goto s
}
t:i=int32(*_u16(a,uint32(b)+155))
bn=int32(*_i8(a,uint32(b)+17))
if 0<bn{goto u
}
j=i
v:x=l0+243744
if j&64!=0{goto w
}
bq=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
if bq!=0{goto x
}
y:if j&128==0{goto z
}
A: *_i64(a,uint32(l2)+uint32(_consts[173]))=0
k=l2+6986
bt=int32(*_u8(a,uint32(l2)+uint32(_consts[174])))
bu=int32(*_u8(a,uint32(l2)+uint32(_consts[175])))
if bu!=1{goto e
}
z= *_i32(a,uint32(l2)+uint32(_consts[176]))
U=int32(*_i8(a,uint32(z)+16))
bv=int32(*_u8(a,uint32(z)+155))
V=0
if base.B2i32(bv&128==V)&base.B2i32(U<=V)!=0{goto e
}
W=k+U
bw=int32(*_u8(a,uint32(W)))
bx=bw+1
*_u8(a,uint32(W))=uint8(bx)
X=int32(*_i8(a,uint32(z)+17))
if X<=0{goto e
}
Y=X+k
by=int32(*_u8(a,uint32(Y)))
bz=by+1
*_u8(a,uint32(Y))=uint8(bz)
e:if bt&1==0{goto f
}
A= *_i32(a,uint32(l2)+uint32(_consts[177]))
Z=int32(*_i8(a,uint32(A)+16))
bA=int32(*_u8(a,uint32(A)+155))
aa=0
if base.B2i32(bA&128==aa)&base.B2i32(Z<=aa)!=0{goto f
}
ab=Z+k
bB=int32(*_u8(a,uint32(ab)))
bC=bB+1
*_u8(a,uint32(ab))=uint8(bC)
ac=int32(*_i8(a,uint32(A)+17))
if ac<=0{goto f
}
ad=ac+k
bD=int32(*_u8(a,uint32(ad)))
bE=bD+1
*_u8(a,uint32(ad))=uint8(bE)
f:B=int32(*_i8(a,uint32(b)+17))
bF=int32(*_u8(a,uint32(l0)+uint32(_consts[178])))
if bF!=2{f=B
goto b
}
if B<=0{f=B
goto b
}
B: *_i32(a,uint32(l2)+uint32(_consts[179]))=1
bG=int32(*_u8(a,uint32(b)+17))
f=bG
b:ae=int32(*_i8(a,uint32(b)+16))
af=base.I32_extend8_s(f)
ag=1
if ae<=ag{goto C
}
ah=ae
D:bH=Fn26805(m,x,ah)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[180]))=bH
ai=1
if af<=ai{goto E
}
aj=af
F:bI=Fn26805(m,x,aj)
a=m.M
*_i32(a,uint32(l2)+uint32(_consts[181]))=bI
l:bJ= *_i32(a,uint32(l0)+uint32(_consts[182]))
if bJ!=3{goto m
}
ak=int32(*_u8(a,uint32(b)+2))
if base.B2i32(ak!=16)&base.B2i32(12<uint32(ak))!=0{goto m
}
bK= *_i32(a,uint32(l2)+uint32(_consts[183]))
bL=int32(*_u8(a,uint32(l7)+uint32(_consts[184])))
bM=int32(*_u8(a,uint32(l7)+uint32(_consts[185])))
*_i32(a,uint32(l2)+uint32(_consts[183]))=bK+bL*bM
m:bN=int32(*_u8(a,uint32(l1)+uint32(_consts[186])))
if bN==0{goto k
}
Fn29377(m,x,l2)
a=m.M
k:bO=int32(*_u8(a,uint32(l0)+uint32(_consts[187])))
if bO==3{goto n
}
bP= *_i32(a,uint32(l0)+uint32(_consts[188]))
if bP!=0{goto n
}
bQ=int32(*_u8(a,uint32(l0)+uint32(_consts[189])))
if bQ==0{goto a
}
n:bR=int32(*_u8(a,uint32(b)+132))
if bR==0{goto a
}
bS= *_i32(a,uint32(l0)+uint32(_consts[190]))
if bS!=0{goto a
}
bT=int32(*_u8(a,uint32(l0)+uint32(_consts[172])))
if bT==0{goto a
}
bU= *_i32(a,uint32(l0)+uint32(_consts[191]))
al=bU-l4
am=int32(*_u8(a,uint32(l7)+uint32(_consts[192])))
if al<am{goto G
}
g=am
H:bV= *_i32(a,uint32(l0)+uint32(_consts[193]))
an=bV-l5
ao=int32(*_u8(a,uint32(l7)+uint32(_consts[194])))
if an<ao{goto I
}
d=ao
J:bW= *_i32(a,uint32(l2)+uint32(_consts[167]))
ap= *_i32(a,uint32(bW))
aq=int32(*_u16(a,uint32(ap)+155))
ar=aq&7
as= *_i32(a,uint32(l0)+uint32(_consts[195]))
bX= *_i32(a,uint32(as)+108)
if bX!=0{goto c
}
bY= *_i32(a,uint32(l0)+uint32(_consts[196]))
if bY!=0{goto c
}
C=int32(*_u8(a,uint32(l2)+uint32(_consts[174])))
l= *_i32(a,uint32(l2)+228)
D= *_i32(a,uint32(l2)+224)
bZ= *_i32(a,uint32(l0)+uint32(_consts[197]))
E= *_i32(a,uint32(bZ)+80)
b0=int32(*_u8(a,uint32(l2)+uint32(_consts[175])))
if b0==1{goto K
}
aJ=255
if C&1==0{p=0
goto g
}
o=aJ
aK=aJ
L:aL=l-1
b3= *_i32(a,uint32(l0)+uint32(_consts[191]))
aM= *_i32(a,uint32(l0)+uint32(_consts[193]))
J=8
aN=base.B2i32(D<b3)
M:if aN&1!=0{goto N
}
aS=J&255
if o==255{p=aS
goto g
}
if o==aK{goto O
}
aT=aS
P:p=aT
g:q=p&7
b4=q|aq&65528
*_u16(a,uint32(ap)+155)=uint16(b4)
if q==ar{goto c
}
aU=0
if aU<g{goto Q
}
aV=aU
R:aW= *_i32(a,uint32(l0)+uint32(_consts[193]))
h=l5+aW*l4
L=aV
S:if L==0{goto c
}
aX=0
N=base.B2i32(d==aX)
if N==aX{goto T
}
U:if N==0{goto V
}
W:if N==0{goto X
}
Y:h=h+aW
L=L-1
goto S
d:return
q:a7= *_i32(a,uint32(l2)+uint32(_consts[198]))
a8= *_i32(a,uint32(l2)+uint32(_consts[169]))
*_i32(a,uint32(a7)+78)=a8
goto r
s:bj=int32(*_u16(a,uint32(l2)+uint32(_consts[199])))
R=int32(*_u8(a,uint32(l7<<2+24791040+a6<<1+a5)))
bk=int32(*_u8(a,uint32(R)+uint32(_consts[170])))
bl=int32(*_u8(a,uint32(R)+uint32(_consts[171])))
bm=bj+bk*bl
*_u16(a,uint32(l2)+uint32(_consts[199]))=uint16(bm)
goto t
u:if i&512!=0{goto Z
}
aa:S=i&65279
ab:T=S|512
*_u16(a,uint32(b)+155)=uint16(T)
j=T
goto v
ac:S=i|256
goto ab
Z:bo=int32(*_u8(a,uint32(b)+75))
if bo!=0{goto ac
}
goto aa
w: *_i32(a,uint32(l2)+uint32(_consts[200]))=1
y=int32(*_i8(a,uint32(b)+17))
bp=int32(*_u8(a,uint32(l0)+uint32(_consts[178])))
if bp!=2{f=y
goto b
}
if 0<y{goto B
}
f=y
goto b
x:br=int32(*_u8(a,uint32(l0+j&7<<2)+uint32(_consts[201])))
if br&32!=0{goto l
}
goto y
z:bs=int32(*_i8(a,uint32(b)+16))
if bs<=0{goto l
}
goto A
C:ah=ag
goto D
E:aj=ai
goto F
a:c= *_i32(a,uint32(l2)+uint32(_consts[198]))
r=l2+11376
cb= *_i32(a,uint32(l2)+uint32(_consts[167]))
cc= *_i32(a,uint32(cb))
aY=cc+16
s=int32(*_i8(a,uint32(aY)))
t=int32(*_i8(a,uint32(aY)+1))
if t<=0{O=s
goto h
}
aZ=5
if base.B2i32(s<aZ)&base.B2i32(uint32(aZ)<=uint32(t))!=0{goto o
}
e=0
ad:if e==9{goto o
}
cd=int32(*_u8(a,uint32(e)+uint32(_consts[202])))
if cd==s&255{goto ae
}
p:e=e+1
goto ad
G:g=al
goto H
I:d=an
goto J
c:if l6!=0{goto i
}
switch ar-1{case 0:goto af
case 1:goto ag
default:}
i:goto a
K:at=1
n=D-at
if C&at!=0{goto ah
}
aB=255
ai:b2= *_i32(a,uint32(l0)+uint32(_consts[191]))
aC= *_i32(a,uint32(l0)+uint32(_consts[193]))
H=8
aD=base.B2i32(n<b2)
aj:if aD&1!=0{goto ak
}
aI=H&255
if C&1!=0{o=aI
aK=aB
goto L
}
p=aI
goto g
ah:au=l-1
b1= *_i32(a,uint32(l0)+uint32(_consts[191]))
av= *_i32(a,uint32(l0)+uint32(_consts[193]))
F=8
aw=base.B2i32(n<b1)
al:if aw&1==0{aB=F&255
goto ai
}
G=F
ax=base.B2i32(au<av)
am:if ax&1==0{F=G
aw=0
goto al
}
ay=G&255
az=int32(*_u8(a,uint32(E+av*n+au)))
if uint32(ay)<uint32(az){goto an
}
aA=az
ao:G=aA
ax=0
goto am
an:aA=ay
goto ao
ak:I=H
aE=base.B2i32(l<aC)
ap:if aE&1==0{H=I
aD=0
goto aj
}
aF=I&255
aG=int32(*_u8(a,uint32(E+aC*n+l)))
if uint32(aF)<uint32(aG){goto aq
}
aH=aG
ar:I=aH
aE=0
goto ap
aq:aH=aF
goto ar
N:K=J
aO=base.B2i32(aL<aM)
as:if aO&1==0{J=K
aN=0
goto M
}
aP=K&255
aQ=int32(*_u8(a,uint32(E+aM*D+aL)))
if uint32(aP)<uint32(aQ){goto at
}
aR=aQ
au:K=aR
aO=0
goto as
at:aR=aP
goto au
O:aT=o
goto P
Q:aV=g
goto R
T:b5= *_i32(a,uint32(as)+40)
base.MemoryFill(m,b5+h,int32(0),d)
goto U
V:b6= *_i32(a,uint32(l0)+uint32(_consts[203]))
base.MemoryFill(m,b6+h,q,d)
goto W
X:b7= *_i32(a,uint32(l0)+uint32(_consts[197]))
b8= *_i32(a,uint32(b7)+80)
base.MemoryFill(m,b8+h,q,d)
goto Y
ag:ca= *_i32(a,uint32(l2)+uint32(_consts[204]))
*_i32(a,uint32(l2)+uint32(_consts[204]))=ca-d*g
goto i
af:b9= *_i32(a,uint32(l2)+uint32(_consts[205]))
*_i32(a,uint32(l2)+uint32(_consts[205]))=b9-d*g
goto i
av:u=base.I32_extend8_s(O)&255
v=r+u<<5
ch= *_i64(a,uint32(v)+24)
*_i64(a,uint32(c)+24)=ch
ci= *_i64(a,uint32(v)+16)
*_i64(a,uint32(c)+16)=ci
cj= *_i64(a,uint32(v)+8)
*_i64(a,uint32(c)+8)=cj
ck= *_i64(a,uint32(v))
*_i64(a,uint32(c))=ck
cl= *_i64(a,uint32(r+u<<3)+928)
*_i64(a,uint32(c)+32)=cl
cf=int32(*_u16(a,uint32(r+u<<1)+1224))
*_u16(a,uint32(c)+76)=uint16(cf)
cg=int32(*_u8(a,uint32(r+u)+1160))
*_u8(a,uint32(c)+40)=uint8(cg)
cm= *_i64(a,uint32(l2)+uint32(_consts[206]))
*_i64(a,uint32(c)+44)=cm
cn= *_i64(a,uint32(l2)+uint32(_consts[207]))
*_i64(a,uint32(c)+52)=cn
co= *_i64(a,uint32(l2)+uint32(_consts[208]))
*_i64(a,uint32(c)+60)=co
cp= *_i64(a,uint32(l2)+uint32(_consts[209]))
*_i64(a,uint32(c)+68)=cp
*_i32(a,uint32(l2)+uint32(_consts[166]))=a1
return
h:goto av
o:O=t<<2+s-13
goto h
aw:O=e+20
goto h
ae:ce=int32(*_u8(a,uint32(e)+uint32(_consts[210])))
if ce==t&255{goto aw
}
goto p
goto p
}
func Fn29448(m*base.Module,l0 int32,l1 float64,l2 float64,l3 int32)int32{a:=m.M
var aF,b,aG,H,I,J,K,L,N,c,aH,aI,O,P,aJ,u int32
var v,aK,aL,aM,aN,aO,aP,h,Q,R,S,aQ,i,j,aR,aS int32
var aT,aU,T,k,d,U,V,l,W,aV,aW,aX,X,Y,aY,Z int32
var aa,ab int32
var e,w,ac,n,ad,aZ,ae int64
var af,ag,f,x,ah,y,ai,aj,ak,o,al,z,am,p,q,an float64
var a0,ao,ap,aq,ar,as,A,B,r,a1,g,C,at,au,av,aw float64
var ax,D,a2,ay,az,aA,aB,E,aC,aD,a3,F,aE,s,G,t float64
_=aX
if l3<=0{goto e
}
b= *_i32(a,uint32(l0))
e= *_i64(a,uint32(b)+uint32(_consts[212]))
aG=int32(*_u8(a,uint32(l0)+uint32(_consts[213])))
if aG!=0{goto f
}
H=244220
g:I= *_i32(a,uint32(l0+H))
af=float64(0.9999)
if base.F64_gt(l2,af)!=0{goto h
}
ag=l2
i:if base.F64_lt(l2,float64(0))!=0{goto j
}
f=ag
k:J=I-base.I32_trunc_sat_f64_s(base.F64_mul(f,base.F64_convert_i32_s(I)))
if J<=1{goto l
}
K=J
m:w=base.I64_div_u_s(base.I64_extend_i32_u(l3)<<9,base.I64_extend_i32_u(K))
L= *_i32(a,uint32(l0)+uint32(_consts[214]))
N= *_i32(a,uint32(l0)+uint32(_consts[215]))
if L<N{goto n
}
c=N
o:x=base.F64_convert_i32_s(c)
ac= *_i64(a,uint32(b)+uint32(_consts[216]))
n= *_i64(a,uint32(b)+uint32(_consts[217]))
if c==0{o=float64(0.2)
goto c
}
if n<e{goto p
}
ad=n
q:ah=base.F64_mul(base.F64_abs(base.F64_div(base.F64_convert_i64_s(ac),base.F64_convert_i64_s(ad))),float64(100))
y=base.F64_mul(x,float64(0.6))
if base.F64_ge(ah,y)==0{o=float64(0.0626)
goto c
}
ai=float64(0.2)
aj=base.F64_add(base.F64_mul(base.F64_sub(ah,y),base.F64_div(float64(0.13740000000000002),base.F64_sub(x,y))),float64(0.0626))
if base.F64_gt(aj,ai)!=0{goto r
}
ak=aj
s:o=ak
c:aZ= *_i64(a,uint32(b)+uint32(_consts[218]))
if aZ==0{goto a
}
if e<=0{goto a
}
al=base.F64_div(base.F64_convert_i32_s(100-c),float64(200))
if base.F64_gt(o,al)!=0{goto t
}
z=al
u:am=float64(1)
p=base.F64_add(z,am)
q=base.F64_sub(am,z)
aH= *_i32(a,uint32(b)+uint32(_consts[219]))
if aH==0{goto v
}
aI= *_i32(a,uint32(b)+uint32(_consts[221]))
O= *_i32(a,uint32(b)+uint32(_consts[222]))
if O<0{goto w
}
ao=float64(1e-06)
x:ap=base.F64_div(base.F64_convert_i32_s(aI),base.F64_add(ao,base.F64_convert_i32_s(O)))
y:aq=float64(5)
ar=base.F64_div(x,float64(10))
if base.F64_lt(ar,aq)!=0{goto z
}
as=ar
A:A=base.F64_add(base.F64_div(base.F64_add(ap,float64(-1)),as),float64(1))
B:P= *_i32(a,uint32(b)+uint32(_consts[223]))
if base.F64_gt(A,p)!=0{goto C
}
B=A
D:if base.F64_lt(B,q)!=0{goto E
}
r=B
F:if base.B2i32(0<=P)&base.F64_lt(r,float64(1))==0{goto G
}
H:a1= *_f64(a,uint32(b)+uint32(_consts[220]))
g=base.F64_mul(r,a1)
if 100<=c{goto I
}
au=float64(10)
if base.F64_gt(g,au)!=0{goto J
}
av=g
K:if base.F64_lt(g,float64(0.1))!=0{goto L
}
aw=av
M:ax=aw
N: *_f64(a,uint32(b)+uint32(_consts[220]))=ax
a:D=base.F64_div(l1,base.F64_sub(float64(1),f))
aJ= *_i32(a,uint32(b)+uint32(_consts[224]))
u=aJ-1
v=0
aK= *_i32(a,uint32(b)+uint32(_consts[225]))
if u<v-aK{h=v
goto d
}
aL= *_i32(a,uint32(b)+uint32(_consts[226]))
if aL<=u{h=v
goto d
}
aM= *_i32(a,uint32(b)+uint32(_consts[227]))
aN= *_i32(a,uint32(b)+uint32(_consts[228]))
aO= *_i32(a,uint32(b)+uint32(_consts[229]))
aP=base.I32_rem_s(aN+u,aO)
h=aM+aP*240
d:if h!=0{goto O
}
Q=0
P:R=25
if c<=R{goto Q
}
S=c
R:aQ=base.I32_div_u_s(S*300000-7500000,int32(75))
if 100<c{goto S
}
i=aQ
T:if e==0{goto U
}
j=1125750
V:ay=base.F64_div(D,float64(96))
az=float64(0.6)
if base.F64_gt(f,az)!=0{goto W
}
aA=f
X:if Q!=0{goto Y
}
aB=ay
Z:aR= *_i32(a,uint32(l0)+uint32(_consts[211]))
aS= *_i32(a,uint32(l0)+uint32(_consts[230]))
aT= *_i32(a,uint32(l0))
E= *_f64(a,uint32(aT)+uint32(_consts[220]))
aU= *_i32(a,uint32(l0)+uint32(_consts[168]))
T= *_i32(a,uint32(aU)+72)
k=aR
d=aS
aa:if d<k{goto ab
}
aY= *_i32(a,uint32(l0)+uint32(_consts[231]))
if aY==2{goto ac
}
ab=d
ad:return ab
e:aF= *_i32(a,uint32(l0)+uint32(_consts[211]))
return aF
f:H=442860
goto g
h:ag=af
goto i
j:f=float64(0)
goto k
l:K=1
goto m
n:c=L
goto o
p:ad=e
goto q
r:ak=ai
goto s
t:z=o
goto u
v:if n<e{goto ae
}
ae=n
af:an=base.F64_sub(float64(1),base.F64_div(base.F64_convert_i64_s(ac),base.F64_convert_i64_u(ae)))
a0= *_f64(a,uint32(b)+uint32(_consts[220]))
if base.F64_ne(a0,float64(1))!=0{ap=an
goto y
}
A=an
goto B
ae:ae=e
goto af
w:ao=float64(-1e-06)
goto x
z:as=aq
goto A
C:B=p
goto D
E:r=q
goto F
G:if base.F64_gt(r,float64(1))==0{goto a
}
if 0<P{goto a
}
goto H
I:if base.F64_gt(g,p)!=0{goto ag
}
C=g
ah:if base.F64_lt(C,q)!=0{goto ai
}
at=C
aj:ax=at
goto N
ag:C=p
goto ah
ai:at=q
goto aj
J:av=au
goto K
L:aw=float64(0.1)
goto M
O:a2= *_f64(a,uint32(h)+32)
Q=base.F64_lt(a2,base.F64_add(D,D))
goto P
Q:S=R
goto R
S:i=300000
goto T
U:j=1050000
goto V
W:aA=az
goto X
Y:aB=base.F64_mul(ay,base.F64_sub(float64(1),aA))
goto Z
ab:U=k+d
V=1
l=U>>(uint(V)%32)
aC=float64(5)
W=U>>6<<3
aD= *_f64(a,uint32(W)+uint32(_consts[232]))
a3= *_f64(a,uint32(W)+uint32(_consts[233]))
aV=base.I32_rem_s(l,int32(32))
F=Fn37887(m,aB,base.F64_add(aD,base.F64_mul(base.F64_mul(base.F64_sub(a3,aD),base.F64_convert_i32_s(aV)),float64(0.03125))))
a=m.M
if base.F64_gt(F,aC)!=0{goto ak
}
aE=F
al:if base.F64_lt(F,float64(0.05))!=0{goto am
}
s=aE
an:switch T-8{case 0:G=float64(0.25)
goto b
default:t=float64(-1)
case 2:goto ao
case 4:goto ap
}
aq:aX=base.B2i32(uint64(w)<uint64(base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(E,base.F64_mul(s,base.F64_convert_i32_u(i+j))),t))))
if uint64(w)<uint64(base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(E,base.F64_mul(s,base.F64_convert_i32_u(i+j))),t))){goto ar
}
X=d
as:if uint64(w)<uint64(base.I64_trunc_sat_f64_u(base.F64_div(base.F64_mul(E,base.F64_mul(s,base.F64_convert_i32_u(i+j))),t))){goto at
}
Y=l
au:k=Y
d=X
goto aa
ak:aE=aC
goto al
am:s=float64(0.05)
goto an
b:aW=Fn27029(m,l,0,T)
a=m.M
t=base.F64_mul(G,base.F64_convert_i32_s(aW))
goto aq
ap:G=float64(0.015625)
goto b
ao:G=float64(0.0625)
goto b
ar:X=l+V
goto as
at:Y=k
goto au
ac:Z= *_i32(a,uint32(l0)+uint32(_consts[234]))
if Z<d{goto av
}
aa=Z
aw:ab=aa
goto ad
av:aa=d
goto aw
}
func Fn30245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,e,aG,aH,aI,aJ,aK,aL,aM,T,U,v,V,w,x,y int32
var W,X,l,z,A,B,C,Y,aN,Z,D,f,g,aa,aO,aP int32
var ab,aQ,aR,ac,E,ad,ae,F,G,af,aS,ag,n,ah,H,I int32
var J,K,L,ai,aj,ak,al,am,d,o,p,an,q,aT,j,aU int32
var r,aV,aW,aX,aY,ao,N,s,ap,O,aZ,a0,a1,aq,P,Q int32
var R,t,ar,as,at,au,av,aw,c,h,ax,ay,a2,az,i,a3 int32
var aA,aB,a4,aC,a5,a6,a7,a8,a9,aD,S,k,aE,u,ba,bb int32
var bc,bd,aF int32
b= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l0)+60)
switch e-3{case 0:goto b
case 1:goto c
default:}
if l4<=0{goto a
}
if e<=0{goto a
}
if b==0{goto a
}
T=1
U=e<<(uint(T)%32)
v=3
V=b&v
w=l1
x=l3
y=l4
d:W= *_i32(a,uint32(w))
X=0
l=X
z=e*6
A=X
B=e<<2
C=U
e:Y=2
aN= *_i32(a,uint32(l2+A<<(uint(Y)%32)))
Z= *_i32(a,uint32(aN+x<<(uint(Y)%32)))
D=0
if base.B2i32(uint32(b-T)<uint32(v))==D{goto f
}
ad=W
ae=D
g:F=ad+l
G=Z+ae<<1
af=V
h:aS=int32(*_u16(a,uint32(F)))
*_u16(a,uint32(G))=uint16(aS)
ag=af-1
if ag!=0{F=F+U
G=G+2
af=ag
goto h
}
i:n=2
ah=A+1
if ah!=e{l=l+n
z=z+n
A=ah
B=B+n
C=C+n
goto e
}
H=1
if H<y{w=w+4
x=x+H
y=y-H
goto d
}
a:return
j:P=l1
Q=l3
R=l4
k:t=Q<<2
ar= *_i32(a,uint32(aG+t))
as= *_i32(a,uint32(t+aH))
at= *_i32(a,uint32(t+aI))
au= *_i32(a,uint32(t+aJ))
av= *_i32(a,uint32(P))
aw=0
if b!=1{goto l
}
k=av
aE=aw
m:u=aE<<1
ba=int32(*_u16(a,uint32(k)))
*_u16(a,uint32(au+u))=uint16(ba)
bb=int32(*_u16(a,uint32(k)+2))
*_u16(a,uint32(u+at))=uint16(bb)
bc=int32(*_u16(a,uint32(k)+4))
*_u16(a,uint32(u+as))=uint16(bc)
bd=int32(*_u16(a,uint32(k)+6))
*_u16(a,uint32(u+ar))=uint16(bd)
n:aF=1
if 2<=R{P=P+4
Q=Q+aF
R=R-aF
goto k
}
goto a
o:I=l1
J=l3
K=l4
p:L=J<<2
ai= *_i32(a,uint32(aK+L))
aj= *_i32(a,uint32(L+aL))
ak= *_i32(a,uint32(L+aM))
al= *_i32(a,uint32(I))
am=0
if b!=1{goto q
}
s=al
ap=am
r:O=ap<<1
aZ=int32(*_u16(a,uint32(s)))
*_u16(a,uint32(ak+O))=uint16(aZ)
a0=int32(*_u16(a,uint32(s)+2))
*_u16(a,uint32(O+aj))=uint16(a0)
a1=int32(*_u16(a,uint32(s)+4))
*_u16(a,uint32(O+ai))=uint16(a1)
s:aq=1
if 2<=K{I=I+4
J=J+aq
K=K-aq
goto p
}
goto a
b:if l4<=0{goto a
}
if b==0{goto a
}
aK= *_i32(a,uint32(l2)+8)
aL= *_i32(a,uint32(l2)+4)
aM= *_i32(a,uint32(l2))
goto o
c:if l4<=0{goto a
}
if b==0{goto a
}
aG= *_i32(a,uint32(l2)+12)
aH= *_i32(a,uint32(l2)+8)
aI= *_i32(a,uint32(l2)+4)
aJ= *_i32(a,uint32(l2))
goto j
f:f=W
g=Z
aa=D
t:aO=int32(*_u16(a,uint32(f+l)))
*_u16(a,uint32(g))=uint16(aO)
aP=int32(*_u16(a,uint32(f+C)))
*_u16(a,uint32(g+2))=uint16(aP)
ab=4
aQ=int32(*_u16(a,uint32(f+B)))
*_u16(a,uint32(g+ab))=uint16(aQ)
aR=int32(*_u16(a,uint32(f+z)))
*_u16(a,uint32(g+6))=uint16(aR)
ac=f+e<<(uint(v)%32)
E=aa+ab
if b&-4!=E{f=ac
g=g+8
aa=E
goto t
}
if V==0{goto i
}
ad=ac
ae=E
goto g
q:d=al
o=ai
p=aj
an=am
q=ak
u:aT=int32(*_u16(a,uint32(d)))
*_u16(a,uint32(q))=uint16(aT)
j=2
aU=int32(*_u16(a,uint32(d+j)))
*_u16(a,uint32(p))=uint16(aU)
r=4
aV=int32(*_u16(a,uint32(d+r)))
*_u16(a,uint32(o))=uint16(aV)
aW=int32(*_u16(a,uint32(d+6)))
*_u16(a,uint32(q+j))=uint16(aW)
aX=int32(*_u16(a,uint32(d+8)))
*_u16(a,uint32(p+j))=uint16(aX)
aY=int32(*_u16(a,uint32(d+10)))
*_u16(a,uint32(o+j))=uint16(aY)
ao=d+12
N=an+j
if b&-2!=N{d=ao
o=o+r
p=p+r
an=N
q=q+r
goto u
}
if b&1==0{goto s
}
s=ao
ap=N
goto r
l:c=av
h=0
ax=aw
v:ay=h+au
a2=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(ay))=uint16(a2)
az=h+at
i=2
a3=int32(*_u16(a,uint32(c+i)))
*_u16(a,uint32(az))=uint16(a3)
aA=h+as
aB=4
a4=int32(*_u16(a,uint32(c+aB)))
*_u16(a,uint32(aA))=uint16(a4)
aC=h+ar
a5=int32(*_u16(a,uint32(c+6)))
*_u16(a,uint32(aC))=uint16(a5)
a6=int32(*_u16(a,uint32(c+8)))
*_u16(a,uint32(ay+i))=uint16(a6)
a7=int32(*_u16(a,uint32(c+10)))
*_u16(a,uint32(az+i))=uint16(a7)
a8=int32(*_u16(a,uint32(c+12)))
*_u16(a,uint32(aA+i))=uint16(a8)
a9=int32(*_u16(a,uint32(c+14)))
*_u16(a,uint32(aC+i))=uint16(a9)
aD=c+16
S=ax+i
if b&-2!=S{c=aD
h=h+aB
ax=S
goto v
}
if b&1==0{goto n
}
k=aD
aE=S
goto m
}
func Fn30455(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,e,aG,aH,aI,aJ,aK,aL,aM,T,U,v,V,w,x,y int32
var W,X,l,z,A,B,C,Y,aN,Z,D,f,g,aa,aO,aP int32
var ab,aQ,aR,ac,E,ad,ae,F,G,af,aS,ag,n,ah,H,I int32
var J,K,L,ai,aj,ak,al,am,d,o,p,an,q,aT,j,aU int32
var r,aV,aW,aX,aY,ao,N,s,ap,O,aZ,a0,a1,aq,P,Q int32
var R,t,ar,as,at,au,av,aw,c,h,ax,ay,a2,i,az,a3 int32
var aA,aB,a4,aC,a5,a6,a7,a8,a9,aD,S,k,aE,u,ba,bb int32
var bc,bd,aF int32
b= *_i32(a,uint32(l0)+112)
e= *_i32(a,uint32(l0)+36)
switch e-3{case 0:goto b
case 1:goto c
default:}
if l4<=0{goto a
}
if e<=0{goto a
}
if b==0{goto a
}
T=1
U=e<<(uint(T)%32)
v=3
V=b&v
w=l2
x=l3
y=l4
d:W= *_i32(a,uint32(x))
X=0
l=X
z=e*6
A=X
B=e<<2
C=U
e:Y=2
aN= *_i32(a,uint32(l1+A<<(uint(Y)%32)))
Z= *_i32(a,uint32(aN+w<<(uint(Y)%32)))
D=0
if base.B2i32(uint32(b-T)<uint32(v))==D{goto f
}
ad=W
ae=D
g:F=ad+l
G=Z+ae<<1
af=V
h:aS=int32(*_u16(a,uint32(G)))
*_u16(a,uint32(F))=uint16(aS)
ag=af-1
if ag!=0{F=F+U
G=G+2
af=ag
goto h
}
i:n=2
ah=A+1
if ah!=e{l=l+n
z=z+n
A=ah
B=B+n
C=C+n
goto e
}
H=1
if H<y{w=w+H
x=x+4
y=y-H
goto d
}
a:return
j:P=l2
Q=l3
R=l4
k:t=P<<2
ar= *_i32(a,uint32(aG+t))
as= *_i32(a,uint32(t+aH))
at= *_i32(a,uint32(t+aI))
au= *_i32(a,uint32(t+aJ))
av= *_i32(a,uint32(Q))
aw=0
if b!=1{goto l
}
k=av
aE=aw
m:u=aE<<1
ba=int32(*_u16(a,uint32(au+u)))
*_u16(a,uint32(k))=uint16(ba)
bb=int32(*_u16(a,uint32(u+at)))
*_u16(a,uint32(k)+2)=uint16(bb)
bc=int32(*_u16(a,uint32(u+as)))
*_u16(a,uint32(k)+4)=uint16(bc)
bd=int32(*_u16(a,uint32(u+ar)))
*_u16(a,uint32(k)+6)=uint16(bd)
n:aF=1
if 2<=R{P=P+aF
Q=Q+4
R=R-aF
goto k
}
goto a
o:I=l2
J=l3
K=l4
p:L=I<<2
ai= *_i32(a,uint32(aK+L))
aj= *_i32(a,uint32(L+aL))
ak= *_i32(a,uint32(L+aM))
al= *_i32(a,uint32(J))
am=0
if b!=1{goto q
}
s=al
ap=am
r:O=ap<<1
aZ=int32(*_u16(a,uint32(ak+O)))
*_u16(a,uint32(s))=uint16(aZ)
a0=int32(*_u16(a,uint32(O+aj)))
*_u16(a,uint32(s)+2)=uint16(a0)
a1=int32(*_u16(a,uint32(O+ai)))
*_u16(a,uint32(s)+4)=uint16(a1)
s:aq=1
if 2<=K{I=I+aq
J=J+4
K=K-aq
goto p
}
goto a
b:if l4<=0{goto a
}
if b==0{goto a
}
aK= *_i32(a,uint32(l1)+8)
aL= *_i32(a,uint32(l1)+4)
aM= *_i32(a,uint32(l1))
goto o
c:if l4<=0{goto a
}
if b==0{goto a
}
aG= *_i32(a,uint32(l1)+12)
aH= *_i32(a,uint32(l1)+8)
aI= *_i32(a,uint32(l1)+4)
aJ= *_i32(a,uint32(l1))
goto j
f:f=W
g=Z
aa=D
t:aO=int32(*_u16(a,uint32(g)))
*_u16(a,uint32(f+l))=uint16(aO)
aP=int32(*_u16(a,uint32(g+2)))
*_u16(a,uint32(f+C))=uint16(aP)
ab=4
aQ=int32(*_u16(a,uint32(g+ab)))
*_u16(a,uint32(f+B))=uint16(aQ)
aR=int32(*_u16(a,uint32(g+6)))
*_u16(a,uint32(f+z))=uint16(aR)
ac=f+e<<(uint(v)%32)
E=aa+ab
if b&-4!=E{f=ac
g=g+8
aa=E
goto t
}
if V==0{goto i
}
ad=ac
ae=E
goto g
q:d=al
o=ai
p=aj
an=am
q=ak
u:aT=int32(*_u16(a,uint32(q)))
*_u16(a,uint32(d))=uint16(aT)
j=2
aU=int32(*_u16(a,uint32(p)))
*_u16(a,uint32(d+j))=uint16(aU)
r=4
aV=int32(*_u16(a,uint32(o)))
*_u16(a,uint32(d+r))=uint16(aV)
aW=int32(*_u16(a,uint32(q+j)))
*_u16(a,uint32(d+6))=uint16(aW)
aX=int32(*_u16(a,uint32(p+j)))
*_u16(a,uint32(d+8))=uint16(aX)
aY=int32(*_u16(a,uint32(o+j)))
*_u16(a,uint32(d+10))=uint16(aY)
ao=d+12
N=an+j
if b&-2!=N{d=ao
o=o+r
p=p+r
an=N
q=q+r
goto u
}
if b&1==0{goto s
}
s=ao
ap=N
goto r
l:c=av
h=0
ax=aw
v:ay=h+au
a2=int32(*_u16(a,uint32(ay)))
*_u16(a,uint32(c))=uint16(a2)
i=2
az=h+at
a3=int32(*_u16(a,uint32(az)))
*_u16(a,uint32(c+i))=uint16(a3)
aA=4
aB=h+as
a4=int32(*_u16(a,uint32(aB)))
*_u16(a,uint32(c+aA))=uint16(a4)
aC=h+ar
a5=int32(*_u16(a,uint32(aC)))
*_u16(a,uint32(c+6))=uint16(a5)
a6=int32(*_u16(a,uint32(ay+i)))
*_u16(a,uint32(c+8))=uint16(a6)
a7=int32(*_u16(a,uint32(az+i)))
*_u16(a,uint32(c+10))=uint16(a7)
a8=int32(*_u16(a,uint32(aB+i)))
*_u16(a,uint32(c+12))=uint16(a8)
a9=int32(*_u16(a,uint32(aC+i)))
*_u16(a,uint32(c+14))=uint16(a9)
aD=c+16
S=ax+i
if b&-2!=S{c=aD
h=h+aA
ax=S
goto v
}
if b&1==0{goto n
}
k=aD
aE=S
goto m
}
func Fn31615(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var W,bv,b,bw,h,X,Y,bx,by,w,x,Z,aa,ab,ac,ad int32
var i,bz,bA,y,z,ae,af,bB,bC,ag,bD,bE,ah,bF,ai,bG int32
var aj,bH,ak,bI,A,bJ,bK,al,am,an,ao,bL,ap,aq,ar,as int32
var at,B,au,bM,av,aw,bN,ax,C,d,e,ay,bO,D,E,F int32
var bP,az,aA,bQ,bR,G,bS,aB,bT,aC,aD,bU,f,aE,bV,bW int32
var aF,p,bX,aG,H,I,aH,aI,bY,aJ,aK,g,q,bZ,aL,aM int32
var aN,aO,aP,b0,aQ,aR,aS,J,K,L,j,aT,b1,b2,aU,b3 int32
var r,N,aV,aW,b4,aX,aY,b5,aZ,b6,a0,b7,b8,a1,b9,O int32
var P,ca,a2,cb,cc,Q,a3,k,a4,cd,ce,R,S,a5,a6,a7 int32
var a8,a9,l,cf,cg,ba,ch,bb,ci,bc,bd,cj,ck,be,cl,bf int32
var cm,bg,bh,cn,co,bi,cp,cq,cr,bj,s,t,cs,T,U,ct int32
var bk,bl,u,bm,bn,cu,v,c,cv,bo,cw,bp,cx,bq,cy,V int32
var br,cz,n,o int32
var bs,cA,bt,bu,cB,cC,cD,cE,cF,cG,cH,cI int64
W=0
bv=m.G0
b=bv-80
m.G0=b
bw= *_i32(a,uint32(l1))
if bw==W{goto m
}
h= *_i32(a,uint32(l0))
X= *_i32(a,uint32(l1))
if X<h{goto n
}
if h<X{goto o
}
if 0<h{goto p
}
q:i=0
c:if i== -1{goto r
}
bC= *_i32(a,uint32(l0))
ag=Fn31610(m,b- -64,bC+2)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if ag!=0{n=b
o=ag
goto d
}
bE= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+64)=bE+2
ah=Fn31608(m,b+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if ah==0{goto s
}
V=b
br=ah
t:Fn31597(m,V- -64)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
n=V
o=br
d:m.G0=n+80
return o
m:n=b
o= -3
goto d
n:i=1
goto c
o:i= -1
goto c
p:Y=h<<2-4
bx= *_i32(a,uint32(l0)+12)
by= *_i32(a,uint32(l1)+12)
w=Y+bx
x=by+Y
Z=h
u:aa= *_i32(a,uint32(w))
ab= *_i32(a,uint32(x))
if uint32(ab)<uint32(aa){goto v
}
if uint32(aa)<uint32(ab){goto w
}
ac=4
ad=Z-1
if ad!=0{w=w-ac
x=x-ac
Z=ad
goto u
}
goto q
v:i=1
goto c
w:i= -1
goto c
r:if l3!=0{goto x
}
y=0
y:if l2==0{n=b
o=y
goto d
}
z=0
*_i32(a,uint32(l2))=z
*_i32(a,uint32(l2)+8)=z
ae= *_i32(a,uint32(l2)+4)
if ae<=z{goto f
}
af=ae<<2
if af==0{goto f
}
bB= *_i32(a,uint32(l2)+12)
base.MemoryFill(m,bB,int32(0),af)
f:n=b
o=y
goto d
x:bz=Fn31601(m,l0,l3)
a=m.M
bA=m.ExcPending
if bA==0{y=bz
goto y
}
a:return 0
s:ai=Fn31608(m,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if ai==0{goto z
}
bq=ai
A:Fn31597(m,b+16)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
V=b
br=bq
goto t
z:aj=Fn31612(m,b+48,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if aj==0{goto B
}
bp=aj
C:Fn31597(m,b)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
bq=bp
goto A
B:ak=Fn31612(m,b+32,l1)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if ak==0{goto D
}
bo=ak
E:Fn31597(m,b+48)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
bp=bo
goto C
D:A=0
*_i32(a,uint32(b)+40)=A
*_i32(a,uint32(b)+56)=A
bJ= *_i32(a,uint32(l1)+8)
bK= *_i32(a,uint32(l0)+8)
al=b+32
am= *_i32(a,uint32(al))
if am==A{goto F
}
an=am-1
ao=an*28
bL= *_i32(a,uint32(al)+12)
ap= *_i32(a,uint32(bL+an<<2))
if ap!=0{goto G
}
aq=ao
H:ar=aq
I:as=base.I32_rem_s(ar,int32(28))
if as<=26{goto J
}
ax=W
K:C= *_i32(a,uint32(b)+48)
d= *_i32(a,uint32(b)+32)
e=C-d
ay=Fn31614(m,b+32,e)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if ay!=0{c=ay
goto b
}
L:D=b+48
E=b+32
F= *_i32(a,uint32(D)+8)
bP= *_i32(a,uint32(E)+8)
if F!=bP{goto M
}
if F==1{goto N
}
bR=Fn31599(m,D,E)
a=m.M
G=bR
g:if G!= -1{goto O
}
f=b+32
aE=0
if aE<e{goto P
}
h:if d<C{goto Q
}
R:cq= *_i32(a,uint32(b)+48)
if cq!=0{goto S
}
bj=0
T: *_i32(a,uint32(b)+56)=bj
if l2!=0{goto U
}
V:if l3!=0{goto W
}
i:c=0
b:Fn31597(m,b+32)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
bo=c
goto E
F:ar=0
goto I
G:aq=ao-base.I32_clz(ap)+32
goto H
J:at=b+48
B=27-as
au=Fn31619(m,at,B,at)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if au!=0{c=au
goto b
}
av=b+32
aw=Fn31619(m,av,B,av)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if aw!=0{c=aw
goto b
}
ax=B
goto K
M:az=1
if F==az{goto X
}
aA=az
Y:G=aA
goto g
X:aA= -1
goto Y
N:bQ=Fn31599(m,E,D)
a=m.M
G=bQ
goto g
O:bS= *_i32(a,uint32(b)+76)
aB=bS+e<<2
bT= *_i32(a,uint32(aB))
*_i32(a,uint32(aB))=bT+1
aC=b+48
aD=Fn31623(m,aC,b+32,aC)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if aD==0{goto L
}
c=aD
goto b
P:bV= *_i32(a,uint32(f))
if bV<=e{goto Z
}
bW= *_i32(a,uint32(f)+12)
aF=aE
p=bW
aa:bX= *_i32(a,uint32(p+e<<2))
*_i32(a,uint32(p))=bX
aG=p+4
H=aF+1
I= *_i32(a,uint32(f))
if H<I-e{aF=H
p=aG
goto aa
}
aH=I-H
if 0<aH{goto ab
}
aJ=I
ac: *_i32(a,uint32(f))=aJ-e
goto h
Z:Fn31624(m,f)
a=m.M
goto h
ab:aI=aH<<2
if aI!=0{goto ad
}
ae:bY= *_i32(a,uint32(f))
aJ=bY
goto ac
ad:base.MemoryFill(m,aG,int32(0),aI)
goto ae
Q:aK=d^ -1
g=C
af:q=g-1
bZ= *_i32(a,uint32(b)+48)
if bZ<q{goto j
}
aL= *_i32(a,uint32(b)+60)
aM=2
aN=q<<(uint(aM)%32)
aO= *_i32(a,uint32(aL+aN))
aP=(d-1)<<(uint(aM)%32)
b0= *_i32(a,uint32(b)+44)
aQ= *_i32(a,uint32(aP+b0))
if aO!=aQ{goto ag
}
aR=268435455
ah:aS= *_i32(a,uint32(b)+76)
J=2
K=g<<(uint(J)%32)
*_i32(a,uint32(aS+K+aK<<(uint(J)%32)))=aR
L=g+aK
j=L<<(uint(J)%32)
aT=aS+j
b1= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=(b1+1)&268435455
ai:b2= *_i32(a,uint32(b)+76)
aU=b2+j
b3= *_i32(a,uint32(aU))
*_i32(a,uint32(aU))=(b3-1)&268435455
r=b+16
N=0
*_i32(a,uint32(r))=N
*_i32(a,uint32(r)+8)=N
aV= *_i32(a,uint32(r)+4)
if aV<=N{goto k
}
aW=aV<<2
if aW==0{goto k
}
b4= *_i32(a,uint32(r)+12)
base.MemoryFill(m,b4,int32(0),aW)
k:aX= *_i32(a,uint32(b)+44)
aY= *_i32(a,uint32(b)+28)
if 2<=d{goto aj
}
aZ=0
ak: *_i32(a,uint32(aY))=aZ
b6= *_i32(a,uint32(aX+aP))
*_i32(a,uint32(aY)+4)=b6
*_i32(a,uint32(b)+16)=2
a0=b+16
b7= *_i32(a,uint32(b)+76)
b8= *_i32(a,uint32(b7+j))
a1=Fn31620(m,a0,b8,a0)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
if a1!=0{c=a1
goto b
}
O= *_i32(a,uint32(b)+60)
P= *_i32(a,uint32(b)+12)
if g<3{goto al
}
ca= *_i32(a,uint32(O+K-12))
a2=ca
am: *_i32(a,uint32(P))=a2
cb= *_i32(a,uint32(O+K-8))
*_i32(a,uint32(P)+4)=cb
cc= *_i32(a,uint32(O+aN))
*_i32(a,uint32(P)+8)=cc
Q=3
*_i32(a,uint32(b))=Q
a3=b+16
k= *_i32(a,uint32(a3))
if Q<k{goto an
}
if k<Q{goto ao
}
if 0<k{goto ap
}
aq:l=0
e:if l==1{goto ai
}
cf= *_i32(a,uint32(b)+76)
cg= *_i32(a,uint32(cf+j))
ba=Fn31620(m,b+32,cg,b+16)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if ba!=0{c=ba
goto b
}
bb=Fn31614(m,b+16,L)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if bb!=0{c=bb
goto b
}
bc=b+48
bd=Fn31623(m,bc,b+16,bc)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if bd!=0{c=bd
goto b
}
ck= *_i32(a,uint32(b)+56)
if ck!=1{goto j
}
be=Fn31601(m,b+32,b+16)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
if be!=0{c=be
goto b
}
bf=Fn31614(m,b+16,L)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if bf!=0{c=bf
goto b
}
bg=b+48
bh=Fn31595(m,bg,b+16,bg)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if bh!=0{c=bh
goto b
}
co= *_i32(a,uint32(b)+76)
bi=co+j
cp= *_i32(a,uint32(bi))
*_i32(a,uint32(bi))=(cp-1)&268435455
j:if d<q{g=q
goto af
}
goto R
ag:bs=268435455
cA=int64(*_u32(a,uint32(aL+g<<2-8)))
bt=base.I64_div_u_s(cA|base.I64_extend_i32_u(aO)<<28,base.I64_extend_i32_u(aQ))
if uint64(bs)<=uint64(bt){goto ar
}
bu=bt
as:aR=base.I32_wrap_i64(bu)
goto ah
ar:bu=bs
goto as
aj:b5= *_i32(a,uint32(aX+d<<2-8))
aZ=b5
goto ak
al:a2=0
goto am
an:l=1
goto e
ao:l= -1
goto e
ap:a4=k<<2-4
cd= *_i32(a,uint32(a3)+12)
ce= *_i32(a,uint32(b)+12)
R=a4+cd
S=ce+a4
a5=k
at:a6= *_i32(a,uint32(R))
a7= *_i32(a,uint32(S))
if uint32(a7)<uint32(a6){goto au
}
if uint32(a6)<uint32(a7){goto av
}
a8=4
a9=a5-1
if a9!=0{R=R-a8
S=S-a8
a5=a9
goto at
}
goto aq
au:l=1
goto e
av:l= -1
goto e
S:cr= *_i32(a,uint32(l0)+8)
bj=cr
goto T
U:s=b- -64
t= *_i32(a,uint32(s))
if 0<t{goto aw
}
if t!=0{goto l
}
ax: *_i32(a,uint32(s)+8)=0
l:u=b- -64
cB= *_i64(a,uint32(u)+8)
cC= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(u)+8)=cC
cD= *_i64(a,uint32(u))
cE= *_i64(a,uint32(l2))
*_i64(a,uint32(u))=cE
*_i64(a,uint32(l2))=cD
*_i64(a,uint32(l2)+8)=cB
*_i32(a,uint32(l2)+8)=base.B2i32(bJ!=bK)
goto V
aw:cs= *_i32(a,uint32(s)+12)
T=cs+t<<2-4
U=t+1
ay:ct= *_i32(a,uint32(T))
if ct!=0{goto l
}
*_i32(a,uint32(s))=U-2
bk=1
bl=U-bk
if bk<bl{T=T-4
U=bl
goto ay
}
goto ax
W:bm=b+48
bn=Fn31603(m,bm,ax,bm,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if bn!=0{c=bn
goto b
}
v=b+48
cF= *_i64(a,uint32(v)+8)
cG= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(v)+8)=cG
cH= *_i64(a,uint32(v))
cI= *_i64(a,uint32(l3))
*_i64(a,uint32(v))=cI
*_i64(a,uint32(l3))=cH
*_i64(a,uint32(l3)+8)=cF
goto i
goto i
}
func Fn33077(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,a9,ba,bb,b,W,bc,bd,be,bf,bg,X,Y,bh,bi,bj int32
var bk,bl,bm,bn,bo,Z,aa,bp,bq,br,bs,bt,bu,bv,bw,ab int32
var ac,bx,by,bz,bA,bB,bC,bD,bE,bF,c,bG,h,i,ad,ae int32
var j,x,bH,af,ag,y,f,k,bI,z,bJ,A,ah,ai,bK,aj int32
var ak,l,n,bL,bM,al,am,an,o,bN,ao,bO,ap,aq,bP,bQ int32
var bR,bS,bT,bU,bV,bW,d,bX,p,q,ar,as,r,B,bY,at int32
var au,C,g,s,bZ,D,b0,E,av,aw,b1,ax,ay,t,u,b2 int32
var b3,az,aA,aB,v,b4,aC,b5,aD,aE,b6,b7,b8,b9,ca,cb int32
var aF,aG,aH,aI,aJ,F,aK,aL,G,cc,aM,aN,cd,ce,cf,aO int32
var cg,ch,ci,cj,ck,cl,cm,H,aP,cn,aQ,co,aR,cp,cq,cr int32
var cs,ct,cu,cv,cw,I,cx,cy,cz,cA,cB,J,cC,aS,aT,cD int32
var cE,K,cF,cG,cH,cI,cJ,L,cK,aU,aV,cL,cM,aW,cN,aX int32
var aY,cO,cP,cQ,cR,cS,cT,cU,cV,cW int32
var e,N,O,aZ,P,w,Q,R,a0,S,a1,a2,T,U,a3,a4 int64
var a5,a6,a7,a8,cX int64
var cY,cZ float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bc,bk,bs,bA,bC,bE,bP,bR,bV,b6,b8,ce,ch,ck,cr,cu
_,_,_,_,_,_=cD,cL,cO,cR,cT,cV
V=0
a9=m.G0
ba=m.G4
if a9-ba<65536{goto g
}
bb=m.G0
b=bb-608
m.G0=b
e= *_i64(a,uint32(l0))
if 0<e{goto h
}
W=base.I32_wrap_i64(e)
i:switch W+6{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
case 4:goto n
case 5:goto o
default:}
c=b+80
if e<0{goto p
}
if e==0{goto q
}
N=e
h=512
i=c
r:ad=0
ae=base.B2i32(h!=ad)
if h==ad{f=i
k=ae
goto c
}
if N==0{f=i
k=ae
goto c
}
O=N
j=h-1
x=i
s:aZ=10
P=base.I64_div_s(O,aZ)
bH=int32(*_u8(a,uint32(base.I32_wrap_i64(O-P*aZ))+uint32(_consts[235])))
*_u16(a,uint32(x))=uint16(bH)
af=0
ag=base.B2i32(j!=af)
y=x+2
if j==af{f=y
k=ag
goto c
}
if P!=0{O=P
j=j-1
x=y
goto s
}
f=y
k=ag
c:if k==0{A=f
goto t
}
z=f
u:bJ=0
*_u16(a,uint32(z))=uint16(bJ)
A=z
t:ah=2
ai=A-ah
bK=int32(*_u16(a,uint32(c)))
if bK==45{goto v
}
aj=0
w:ak=c+aj
if uint32(ak)<uint32(ai){goto x
}
y:o=Fn35508(m,b+16,c,(A-c)>>1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ao=0
bO= *_i32(a,uint32(o)+8)
ap=int32(*_i16(a,uint32(o)+4))
if ap<ao{goto z
}
aq=ap>>5
A:bP=Fn35560(m,l1,o,ao,aq)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR=Fn35521(m,o)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(l0)+8)
if bT!=10{goto B
}
C:a1= *_i64(a,uint32(l0))
if a1<=0{G=V
goto f
}
cY=Fn37880(m,base.F64_convert_i64_u(a1))
a=m.M
cb= *_i32(a,uint32(l0)+8)
cZ=Fn37880(m,base.F64_convert_i32_s(cb))
a=m.M
aF=base.I32_trunc_sat_f64_s(base.F64_div(cY,cZ))
aG=aF+1
aH= *_i32(a,uint32(l0)+8)
aI=aG&65535
if aH==0{goto D
}
a2=base.I64_extend_i32_u(aH)
if aI&1!=0{goto E
}
T=1
F:aJ=int32(uint32(aI)>>1)
if aJ!=0{goto G
}
a7=T
H:a8=a7
I:cX= *_i64(a,uint32(l0))
if cX<a8{goto J
}
aL=aG
K:G=base.I32_extend16_s(aL)
f:cc=int32(*_i16(a,uint32(l0)+12))
aM=G-cc
if aM<=0{goto b
}
aN=aM
L:cd=62
*_u16(a,uint32(b)+80)=uint16(cd)
ce=Fn35502(m,l1,b+80,0,1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
aO=aN-1
if aO!=0{aN=aO
goto L
}
b:cg=58
*_u16(a,uint32(b)+80)=uint16(cg)
ch=Fn35502(m,l1,b+80,0,1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj=32
*_u16(a,uint32(b)+80)=uint16(cj)
ck=Fn35502(m,l1,b+80,0,1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm= *_i32(a,uint32(l0)+24)
H=int32(*_i16(a,uint32(l0)+20))
if H<0{goto M
}
aP=H>>5
N:if aP==0{goto d
}
cn= *_i32(a,uint32(l0)+32)
if H&2!=0{goto O
}
aQ=cn
P:co=int32(*_u16(a,uint32(aQ)))
if co!=32{goto d
}
aR= *_i32(a,uint32(l0)+80)
if aR!=0{goto Q
}
R:cq=39
*_u16(a,uint32(b)+80)=uint16(cq)
cr=Fn35502(m,l1,b+80,0,1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
d:ct=2
*_u16(a,uint32(b)+84)=uint16(ct)
*_i32(a,uint32(b)+80)=26254004
cu=Fn35515(m,b+80,l0+16,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=2
*_u16(a,uint32(b)+20)=uint16(cw)
*_i32(a,uint32(b)+16)=26254004
I= *_i32(a,uint32(l0)+84)
if I!=0{goto S
}
T:K= *_i32(a,uint32(l0)+80)
if K!=0{goto U
}
V:aW=0
cN= *_i32(a,uint32(b)+88)
aX=int32(*_i16(a,uint32(b)+84))
if aX<aW{goto W
}
aY=aX>>5
X:cO=Fn35560(m,l1,b+80,aW,aY)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=59
*_u16(a,uint32(b)+606)=uint16(cQ)
cR=Fn35502(m,l1,b+606,0,1)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT=Fn35521(m,b+16)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn35521(m,b+80)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
m.G0=b+608
return
g:base.Wasm_trap_unreachable()
for{}
j:bE=Fn35502(m,l1,25873834,0,3)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(b)+12)=25873834
goto b
k:bC=Fn35502(m,l1,25873842,0,3)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(b)+8)=25873842
goto b
l:bu=120
*_u16(a,uint32(b)+80)=uint16(bu)
bv=Fn35502(m,l1,b+80,0,1)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
ab=int32(*_u16(a,uint32(l0)+14))
if ab!=0{goto Y
}
ac=46
Z: *_u16(a,uint32(b)+80)=uint16(ac)
bx=Fn35502(m,bv,b+80,0,1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz=48
*_u16(a,uint32(b)+80)=uint16(bz)
bA=Fn35502(m,bx,b+80,0,1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto b
m:bm=48
*_u16(a,uint32(b)+80)=uint16(bm)
bn=Fn35502(m,l1,b+80,0,1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Z=int32(*_u16(a,uint32(l0)+14))
if Z!=0{goto aa
}
aa=46
ab: *_u16(a,uint32(b)+80)=uint16(aa)
bp=Fn35502(m,bn,b+80,0,1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=120
*_u16(a,uint32(b)+80)=uint16(br)
bs=Fn35502(m,bp,b+80,0,1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto b
n:be=120
*_u16(a,uint32(b)+80)=uint16(be)
bf=Fn35502(m,l1,b+80,0,1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
X=int32(*_u16(a,uint32(l0)+14))
if X!=0{goto ac
}
Y=46
ad: *_u16(a,uint32(b)+80)=uint16(Y)
bh=Fn35502(m,bf,b+80,0,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=120
*_u16(a,uint32(b)+80)=uint16(bj)
bk=Fn35502(m,bh,b+80,0,1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
o:bc=Fn35502(m,l1,25873828,0,2)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+4)=25873828
goto b
h:W= -7
goto i
a:return
ac:Y=X
goto ad
aa:aa=Z
goto ab
Y:ac=ab
goto Z
q:bI=48
*_u16(a,uint32(c))=uint16(bI)
z=b+82
goto u
p:bG=45
*_u16(a,uint32(c))=uint16(bG)
N=0-e
h=511
i=b+82
goto r
v:aj=ah
goto w
x:l=ai
n=ak
ae:bL=int32(*_u16(a,uint32(l)))
bM=int32(*_u16(a,uint32(n)))
*_u16(a,uint32(l))=uint16(bM)
*_u16(a,uint32(n))=uint16(bL)
al=2
am=l-al
an=n+al
if uint32(an)<uint32(am){l=am
n=an
goto ae
}
goto y
z:aq=bO
goto A
B:bU=47
*_u16(a,uint32(b)+80)=uint16(bU)
bV=Fn35502(m,l1,b+80,0,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
d=b+80
w=int64(*_i32(a,uint32(l0)+8))
if w<0{goto af
}
if w==0{goto ag
}
Q=w
p=512
q=d
ah:ar=0
as=base.B2i32(p!=ar)
if p==ar{g=q
s=as
goto e
}
if Q==0{g=q
s=as
goto e
}
R=Q
r=p-1
B=q
ai:a0=10
S=base.I64_div_s(R,a0)
bY=int32(*_u8(a,uint32(base.I32_wrap_i64(R-S*a0))+uint32(_consts[235])))
*_u16(a,uint32(B))=uint16(bY)
at=0
au=base.B2i32(r!=at)
C=B+2
if r==at{g=C
s=au
goto e
}
if S!=0{R=S
r=r-1
B=C
goto ai
}
g=C
s=au
e:if s==0{E=g
goto aj
}
D=g
ak:b0=0
*_u16(a,uint32(D))=uint16(b0)
E=D
aj:av=2
aw=E-av
b1=int32(*_u16(a,uint32(d)))
if b1==45{goto al
}
ax=0
am:ay=d+ax
if uint32(ay)<uint32(aw){goto an
}
ao:v=Fn35508(m,b+16,d,(E-d)>>1)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
aC=0
b5= *_i32(a,uint32(v)+8)
aD=int32(*_i16(a,uint32(v)+4))
if aD<aC{goto ap
}
aE=aD>>5
aq:b6=Fn35560(m,l1,v,aC,aE)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=Fn35521(m,v)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca= *_i32(a,uint32(l0)+8)
if ca==0{G=V
goto f
}
goto C
ag:bZ=48
*_u16(a,uint32(d))=uint16(bZ)
D=b+82
goto ak
af:bX=45
*_u16(a,uint32(d))=uint16(bX)
Q=0-w
p=511
q=b+82
goto ah
al:ax=av
goto am
an:t=aw
u=ay
ar:b2=int32(*_u16(a,uint32(t)))
b3=int32(*_u16(a,uint32(u)))
*_u16(a,uint32(t))=uint16(b3)
*_u16(a,uint32(u))=uint16(b2)
az=2
aA=t-az
aB=u+az
if uint32(aB)<uint32(aA){t=aA
u=aB
goto ar
}
goto ao
ap:aE=b5
goto aq
D:a8=0
goto I
E:T=a2
goto F
G:F=aJ
U=a2
a3=T
as:a4=U*U
if F&1!=0{goto at
}
a5=1
au:a6=a5*a3
aK=int32(uint32(F)>>1)&32767
if aK!=0{F=aK
U=a4
a3=a6
goto as
}
a7=a6
goto H
at:a5=a4
goto au
J:aL=aF
goto K
M:aP=cm
goto N
O:aQ=l0+22
goto P
Q:cp= *_i32(a,uint32(aR)+4)
if cp==0{goto d
}
goto R
S:cx= *_i32(a,uint32(I))
cy= *_i32(a,uint32(cx)+20)
m.T0[cy].(func(*base.Module,int32,int32))(m,I,b+16)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA= *_i32(a,uint32(l0)+84)
cB= *_i32(a,uint32(cA)+4)
J=0
cC= *_i32(a,uint32(b)+24)
aS=int32(*_i16(a,uint32(b)+20))
if aS<J{goto av
}
aT=aS>>5
aw:cD=Fn35558(m,b+80,cB,J,b+16,J,aT)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
goto T
av:aT=cC
goto aw
U:cF= *_i32(a,uint32(K))
cG= *_i32(a,uint32(cF)+20)
m.T0[cG].(func(*base.Module,int32,int32))(m,K,b+16)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *_i32(a,uint32(l0)+80)
cJ= *_i32(a,uint32(cI)+4)
L=0
cK= *_i32(a,uint32(b)+24)
aU=int32(*_i16(a,uint32(b)+20))
if aU<L{goto ax
}
aV=aU>>5
ay:cL=Fn35558(m,b+80,cJ,L,b+16,L,aV)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
goto V
ax:aV=cK
goto ay
W:aY=cN
goto X
}
func Fn33346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var an,ao,ap,b,aq,ar,as,l,at,au,av,aw,f,ax,ay,C int32
var j,az,n,aA,D,E,aB,aC,q,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,r,F,aN,aO,s,aP,G,aQ,H,aR,aS,I,aT int32
var J,K,aU,aV,aW,L,N,aX,aY,aZ,a0,i,t,O,a1,u int32
var v,a2,w,h,P,k,c,a3,Q,a4,a5,a6,o,a7,R,a8 int32
var a9,ba,g,S,bb,bc,bd,be,T,bf,bg,bh,U,bi,bj,bk int32
var bl,V,bm,bn,bo,W,x,bp,bq,X,br,bs,bt,Y,bu,bv int32
var bw,bx,by,bz,Z,aa,d,bA,y,bB,bC,bD,bE,e,bF,z int32
var bG,bH,bI,bJ,bK,ab,ac,bL,ad,ae,bM,af,ag,bN,bO,bP int32
var bQ,bR,bS,bT,bU,A,bV,bW,bX,bY,bZ,ah,b0,b1,b2,b3 int32
var b4,ai,b5,b6,b7,aj,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch int32
var ci,cj,ak,ck int64
var p,al,am,B float64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=az,aU,bk,bp,bw,bO,bR,bV,bY,b0,ca,cc,ce,cg
an=m.G0
ao=m.G4
if an-ao<65536{goto m
}
ap=m.G0
b=ap-288
m.G0=b
*_i32(a,uint32(b)+284)=0
aq=2
*_u16(a,uint32(b)+224)=uint16(aq)
*_i32(a,uint32(b)+220)=26254004
ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(ar)+104)
l=m.T0[as].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,b+284)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+284)
if 0<au{goto c
}
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(av)+12)
f=m.T0[aw].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=m.G0
C=16
j=ay-C
m.G0=j
az=Fn37732(m,j)
a=m.M
ci= *_i64(a,uint32(j))
cj= *_i64(a,uint32(j)+8)
m.G0=j+C
ak=1000
ck=base.I64_div_s(cj,ak)
p=base.F64_convert_i64_s(ci*ak+ck)
n=b+284
aA= *_i32(a,uint32(n))
if aA<=0{goto n
}
d:aF=Fn31686(m,l1,20,b+284)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn31686(m,f,20,b+284)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(f))
aK= *_i32(a,uint32(aJ)+4)
m.T0[aK].(func(*base.Module,int32))(m,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+284)
if 0<aM{goto c
}
r=aF-aH
if r< -2{goto c
}
F=r+2
aN= *_i32(a,uint32(l0)+268)
if aN<=F{goto c
}
aO= *_i32(a,uint32(l0)+272)
s=aO+F*12
aP= *_i32(a,uint32(s))
if aP!=r{goto c
}
G= *_i32(a,uint32(s)+8)
if G==0{goto c
}
aQ= *_i32(a,uint32(s)+4)
H=b+220
aR=int32(*_u8(a,uint32(H)+4))
if aR&1!=0{goto o
}
p:I=0
aT= *_i32(a,uint32(b)+228)
J=int32(*_i16(a,uint32(b)+224))
if J<I{goto q
}
K=J>>5
r:aU=Fn35518(m,b+220,I,K,G,0,aQ)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c:aW= *_i32(a,uint32(b)+228)
L=int32(*_i16(a,uint32(b)+224))
if L<0{goto s
}
N=L>>5
t:if N<=0{goto u
}
aX=int32(*_u16(a,uint32(l0)+100))
if uint32(aX)<32{goto v
}
aY=int32(*_u16(a,uint32(l0)+164))
if uint32(aY)<32{goto f
}
aZ= *_i32(a,uint32(l0)+224)
if aZ==0{goto f
}
a0=int32(*_u8(a,uint32(l0)+276))
if a0!=0{goto f
}
g=l
b:S= *_i32(a,uint32(l0)+92)
bb= *_i32(a,uint32(S))
bc= *_i32(a,uint32(bb)+100)
m.T0[bc].(func(*base.Module,int32,int32,int32))(m,S,g,b+284)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u16(a,uint32(l0)+100))
if uint32(be)<=31{goto w
}
V=l0+96
bm=int32(*_u16(a,uint32(l0)+164))
if 32<=uint32(bm){goto x
}
y:bo= *_i32(a,uint32(b)+228)
W=int32(*_i16(a,uint32(b)+224))
if W<0{goto z
}
x=W>>5
A:if 0<x{goto B
}
X= *_i32(a,uint32(l0)+92)
br= *_i32(a,uint32(X))
bs= *_i32(a,uint32(br)+128)
m.T0[bs].(func(*base.Module,int32,int32))(m,X,V)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Y= *_i32(a,uint32(l0)+92)
bu= *_i32(a,uint32(Y))
bv= *_i32(a,uint32(bu)+32)
bw=m.T0[bv].(func(*base.Module,int32,int32,int32,int32)int32)(m,Y,l1,l2,l3)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
g:cg=Fn35521(m,b+220)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
m.G0=b+288
return l2
m:base.Wasm_trap_unreachable()
for{}
a:return 0
C: *_i32(a,uint32(n))=1
goto d
n:al=float64(1.838821689216e+17)
if base.F64_gt(p,al)!=0{goto D
}
am=float64(-1.84303902528e+17)
if base.F64_lt(p,am)!=0{goto E
}
aB=Fn34592(m,p)
a=m.M
if aB!=0{goto C
}
aC=int32(*_u8(a,uint32(f)+140))
B=p
q=aC
j: *_f64(a,uint32(f)+128)=B
aD=q&240|9
*_u8(a,uint32(f)+140)=uint8(aD)
base.MemoryFill(m,f+4,int32(0),int32(120))
aE=2
*_u8(a,uint32(f)+124)=uint8(aE)
goto d
D:D=int32(*_u8(a,uint32(f)+140))
if D&16!=0{B=al
q=D
goto j
}
*_i32(a,uint32(n))=1
goto d
E:E=int32(*_u8(a,uint32(f)+140))
if E&16!=0{B=am
q=E
goto j
}
*_i32(a,uint32(n))=1
goto d
o:aS=2
*_u16(a,uint32(H)+4)=uint16(aS)
goto p
q:K=aT
goto r
s:N=aW
goto t
u:g=l
goto b
v:g=l
goto b
f:i=256
t=b+220
O=0
a1= *_i32(a,uint32(t)+8)
u=int32(*_i16(a,uint32(t)+4))
if u<O{goto F
}
v=u>>5
G:if uint32(v)<=uint32(O){k=65535
goto e
}
a2= *_i32(a,uint32(t)+16)
if u&2!=0{goto H
}
w=a2
I:h=int32(*_u16(a,uint32(w+0)))
if h&63488!=55296{k=h
goto e
}
if h&1024==0{goto J
}
k=h
e:c=k
K:if uint32(c)<=55295{goto L
}
if uint32(c)<=65535{goto M
}
if 1114111<uint32(c){o=4756
goto h
}
a5=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[236])))
a6=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+a5<<1)+uint32(_consts[237])))
o=c&31+a6<<2
h:a7=int32(*_u16(a,uint32(o<<1)+uint32(_consts[237])))
if base.B2i32(a7&31==2)==0{g=i
goto b
}
R= *_i32(a,uint32(l0)+280)
if R==0{g=i
goto b
}
switch l-258{case 0:goto i
case 1:goto N
case 2:goto O
default:g=i
goto b
}
F:v=a1
goto G
H:w=b+226
goto I
J:if 1==v{k=h
goto e
}
P=int32(*_u16(a,uint32(w+2)))
if P&64512!=56320{k=h
goto e
}
c=h<<10+P-56613888
goto K
L:a3=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[237])))
o=c&31+a3<<2
goto h
M:if uint32(c)<56320{goto P
}
Q=0
Q:a4=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+Q)+uint32(_consts[237])))
o=c&31+a4<<2
goto h
P:Q=640
goto Q
i:Fn35582(m,b+220,R,l0+232,768)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g=i
goto b
O:a9=int32(*_u8(a,uint32(l0)+279))
if a9==0{g=i
goto b
}
goto i
N:a8=int32(*_u8(a,uint32(l0)+278))
if a8!=0{goto i
}
g=i
goto b
w:T= *_i32(a,uint32(l0)+92)
bf= *_i32(a,uint32(T))
bg= *_i32(a,uint32(bf)+128)
m.T0[bg].(func(*base.Module,int32,int32))(m,T,l0+160)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
U= *_i32(a,uint32(l0)+92)
bi= *_i32(a,uint32(U))
bj= *_i32(a,uint32(bi)+32)
bk=m.T0[bj].(func(*base.Module,int32,int32,int32,int32)int32)(m,U,l1,l2,l3)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto g
R:by=2
*_u16(a,uint32(b)+160)=uint16(by)
*_i32(a,uint32(b)+156)=26254004
bz= *_i32(a,uint32(b)+228)
Z=int32(*_i16(a,uint32(b)+224))
if Z<0{goto S
}
aa=Z>>5
T:if 0<aa{goto U
}
ah=V
V:b0=Fn35515(m,b+156,ah,0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=2
*_u16(a,uint32(b)+96)=uint16(b2)
*_i32(a,uint32(b)+92)=26254004
b3= *_i32(a,uint32(l0)+224)
Fn34831(m,b3,l0+160,b+156,b+92,b+284)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
ai= *_i32(a,uint32(l0)+92)
b5= *_i32(a,uint32(ai))
b6= *_i32(a,uint32(b5)+128)
m.T0[b6].(func(*base.Module,int32,int32))(m,ai,b+92)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
aj= *_i32(a,uint32(l0)+92)
b8= *_i32(a,uint32(aj))
b9= *_i32(a,uint32(b8)+32)
ca=m.T0[b9].(func(*base.Module,int32,int32,int32,int32)int32)(m,aj,l1,l2,l3)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=Fn35521(m,b+92)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce=Fn35521(m,b+156)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
goto g
x:bn= *_i32(a,uint32(l0)+224)
if bn!=0{goto R
}
goto y
z:x=bo
goto A
B:bp=Fn35560(m,l2,b+220,0,x)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto g
S:aa=bz
goto T
U: *_i32(a,uint32(b)+88)=25880536
d=b+92
bA=8
*_u16(a,uint32(d)+4)=uint16(bA)
*_i32(a,uint32(d))=26254004
y= *_i32(a,uint32(b+88))
if y==0{goto W
}
bC=int32(*_u16(a,uint32(y+2)))
if bC!=0{goto X
}
bE=40
*_i32(a,uint32(d)+16)=y
*_u16(a,uint32(d)+4)=uint16(bE)
*_i32(a,uint32(d)+12)=2
k: *_i32(a,uint32(b)+20)=25880540
e=b+24
bF=8
*_u16(a,uint32(e)+4)=uint16(bF)
*_i32(a,uint32(e))=26254004
z= *_i32(a,uint32(b+20))
if z==0{goto Y
}
bH=int32(*_u16(a,uint32(z+4)))
if bH!=0{goto Z
}
bJ=72
*_i32(a,uint32(e)+16)=z
*_u16(a,uint32(e)+4)=uint16(bJ)
*_i32(a,uint32(e)+12)=3
l:bK= *_i32(a,uint32(b)+228)
ab=int32(*_i16(a,uint32(b)+224))
if ab<0{goto aa
}
ac=ab>>5
ab:bL= *_i32(a,uint32(d)+8)
ad=int32(*_i16(a,uint32(d)+4))
if ad<0{goto ac
}
ae=ad>>5
ad:bM= *_i32(a,uint32(e)+8)
af=int32(*_i16(a,uint32(e)+4))
if af<0{goto ae
}
ag=af>>5
af:Fn35552(m,b+220,ac,d,ae,e,ag)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn35521(m,e)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+16)=bQ
bR=Fn35521(m,d)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+12)=bT
bU=39
*_u16(a,uint32(b)+92)=uint16(bU)
A=0
bV=Fn35518(m,b+220,A,A,b+92,A,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=39
*_u16(a,uint32(b)+92)=uint16(bX)
bY=Fn35502(m,b+220,b+92,0,1)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
ah=b+220
goto V
W:bB=2
*_u16(a,uint32(d)+4)=uint16(bB)
goto k
X:bD=1
*_u16(a,uint32(d)+4)=uint16(bD)
*_i64(a,uint32(d)+12)=0
goto k
Y:bG=2
*_u16(a,uint32(e)+4)=uint16(bG)
goto l
Z:bI=1
*_u16(a,uint32(e)+4)=uint16(bI)
*_i64(a,uint32(e)+12)=0
goto l
aa:ac=bK
goto ab
ac:ae=bL
goto ad
ae:ag=bM
goto af
}
func Fn34617(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aj,c,j,ak,e,al,f,am,g,an,r,w,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,O,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,h,x,P,a2,Q,a3,a4,a5,a6,a7,a8 int32
var y,a9,ba,R,i,bb,k,S,bc,bd,be,T,l,s,bf,bg int32
var bh,bi,bj,o,t,U,bk,bl,z,bm,bn,bo,bp,bq,br,bs int32
var bt,bu,bv,bw,bx,d,by,bz,p,bA,bB,bC,bD,bE,b,V int32
var bF,bG,bH,W,bI,bJ,X,bK,bL,bM,Y,u,bN,Z,bO,aa int32
var A,bP,bQ,bR,bS,B,C,bT,bU,bV,bW,D,ab,n,q,bX int32
var bY,ac,ad,ae,bZ,E,b0,b1,b2,b3,b4,b5,v,b6,af,b7 int32
var ag,F,b8,b9,ca,cb,G,H,cc,cd,ce,cf,I,ah,cg,ch int32
var ci,cj,ck,cl int32
var J,K,L,N,cm,cn,co,cp,cq,ai int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=av,ax,aC,aE,aJ,aL,aU,a4,bn,bq,bt,bv,bB,bD,b1,b4
_,_,_=cg,ci,ck
aj=m.G0
c=aj-256
m.G0=c
*_i32(a,uint32(l0))=25985296
*_i32(a,uint32(l0))=25983124
j=l0+4
J=0
*_i64(a,uint32(j)+24)=J
ak=0
*_u8(a,uint32(j)+20)=uint8(ak)
*_i64(a,uint32(j)+12)=4294967321
*_i64(a,uint32(j)+32)=J
*_i64(a,uint32(j)+40)=J
*_i64(a,uint32(j)+48)=4785074604081152
*_i32(a,uint32(j)+8)=l0+56
*_i32(a,uint32(j)+4)=26253776
*_i32(a,uint32(j))=26253720
*_i32(a,uint32(l0))=25983800
e=l0+156
K=0
*_i64(a,uint32(e)+24)=K
al=0
*_u8(a,uint32(e)+20)=uint8(al)
*_i64(a,uint32(e)+12)=4294967321
*_i64(a,uint32(e)+32)=K
*_i64(a,uint32(e)+40)=K
*_i64(a,uint32(e)+48)=4785074604081152
*_i32(a,uint32(e)+8)=l0+208
*_i32(a,uint32(e)+4)=26253776
*_i32(a,uint32(e))=26253720
f=l0+308
L=0
*_i64(a,uint32(f)+24)=L
am=0
*_u8(a,uint32(f)+20)=uint8(am)
*_i64(a,uint32(f)+12)=4294967321
*_i64(a,uint32(f)+32)=L
*_i64(a,uint32(f)+40)=L
*_i64(a,uint32(f)+48)=4785074604081152
*_i32(a,uint32(f)+8)=l0+360
*_i32(a,uint32(f)+4)=26253776
*_i32(a,uint32(f))=26253720
g=l0+460
N=0
*_i64(a,uint32(g)+24)=N
an=0
*_u8(a,uint32(g)+20)=uint8(an)
*_i64(a,uint32(g)+12)=4294967321
*_i64(a,uint32(g)+32)=N
*_i64(a,uint32(g)+40)=N
*_i64(a,uint32(g)+48)=4785074604081152
*_i32(a,uint32(g)+8)=l0+512
*_i32(a,uint32(g)+4)=26253776
*_i32(a,uint32(g))=26253720
r=0
*_i32(a,uint32(l0)+628)=r
*_u8(a,uint32(l0)+624)=uint8(r)
*_i32(a,uint32(l0)+612)=l1
*_i32(a,uint32(c)+104)=r
w=l0+632
Fn35243(m,w,20637,20638,r,c+104)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(c)+104)
if ap<=0{goto k
}
l: *_i32(a,uint32(l0)+620)=0
aq=Fn34335(m,l3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0)+616)=aq
*_i32(a,uint32(c)+44)=15
*_i32(a,uint32(c)+40)=25983828
as=2
*_u16(a,uint32(c)+108)=uint16(as)
*_i32(a,uint32(c)+104)=26254004
cm= *_i64(a,uint32(c)+40)
*_i64(a,uint32(c)+32)=cm
Fn35561(m,c+104,c+32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn35483(m,e,c+104,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn35521(m,c+104)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35449(m,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(c)+44)=34
*_i32(a,uint32(c)+40)=25983860
az=2
*_u16(a,uint32(c)+108)=uint16(az)
*_i32(a,uint32(c)+104)=26254004
cn= *_i64(a,uint32(c)+40)
*_i64(a,uint32(c)+24)=cn
Fn35561(m,c+104,c+24)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn35483(m,f,c+104,l3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn35521(m,c+104)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn35449(m,f)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(c)+44)=32
*_i32(a,uint32(c)+40)=25983930
aG=2
*_u16(a,uint32(c)+108)=uint16(aG)
*_i32(a,uint32(c)+104)=26254004
co= *_i64(a,uint32(c)+40)
*_i64(a,uint32(c)+16)=co
Fn35561(m,c+104,c+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn35483(m,g,c+104,l3)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn35521(m,c+104)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn35449(m,g)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if l2==0{goto m
}
*_i32(a,uint32(c)+108)=57
*_i32(a,uint32(c)+104)=25983996
aR=2
*_u16(a,uint32(c)+44)=uint16(aR)
*_i32(a,uint32(c)+40)=26254004
cp= *_i64(a,uint32(c)+104)
*_i64(a,uint32(c)+8)=cp
Fn35561(m,c+40,c+8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
O=Fn35481(m,c+104,c+40,l3)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn35521(m,c+40)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=1
*_u8(a,uint32(l0)+624)=uint8(aW)
aX= *_i32(a,uint32(l3))
if aX<=0{goto n
}
o:ck=Fn35414(m,O)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
c:m.G0=c+256
return l0
a:return 0
k: *_i32(a,uint32(l0)+628)=w
*_i32(a,uint32(w)+16)=20621
goto l
m:aN= *_i32(a,uint32(l3))
if 0<aN{goto c
}
aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO)+20)
m.T0[aP].(func(*base.Module,int32,int32))(m,l0,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto c
n:aY= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(aY)+20)
m.T0[aZ].(func(*base.Module,int32,int32))(m,l0,O)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=m.G0
h=a1-96
m.G0=h
x=0
P=Fn34401(m,h+8,9152607,x,x,x)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Q=Fn34736(m,h+84,8636404,P,l3)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn34397(m,P)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(l3))
if a6<=0{goto p
}
q:bv=Fn34737(m,Q)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
m.G0=h+96
bx=m.G0
d=bx-272
m.G0=d
*_i32(a,uint32(d)+124)=12
*_i32(a,uint32(d)+120)=25984112
by=2
*_u16(a,uint32(d)+60)=uint16(by)
*_i32(a,uint32(d)+56)=26254004
cq= *_i64(a,uint32(d)+120)
*_i64(a,uint32(d))=cq
Fn35561(m,d+56,d)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
p=Fn35481(m,d+120,d+56,l3)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn35521(m,d+56)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD=Fn35449(m,p)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
b=d+8
V=0
*_i32(a,uint32(b)+44)=V
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b))=26273368
if p==V{goto r
}
bF=Fn35421(m,p)
a=m.M
*_i32(a,uint32(b)+20)=bF-1
bG= *_i32(a,uint32(b)+16)
bH=Fn35401(m,bG)
a=m.M
*_i32(a,uint32(b)+40)=bH
W=0
*_i32(a,uint32(b)+32)=W
*_i64(a,uint32(b)+24)= -4294967296
bI= *_i32(a,uint32(b)+20)
if bI<W{goto d
}
bJ= *_i32(a,uint32(b)+16)
X=0
bK=Fn35423(m,bJ,X)
a=m.M
*_i32(a,uint32(b)+32)=bK
bL= *_i32(a,uint32(b)+16)
bM=Fn35422(m,bL,X)
a=m.M
*_i32(a,uint32(b)+28)=bM
d:Y=0
*_i32(a,uint32(b)+12)=Y
*_i32(a,uint32(b)+36)=Y
u= *_i32(a,uint32(b)+32)
bN= *_i32(a,uint32(b)+28)
if u<=bN{goto s
}
Z= *_i32(a,uint32(b)+24)
bO= *_i32(a,uint32(b)+20)
if Z<bO{goto t
}
C= *_i32(a,uint32(b)+36)
bT= *_i32(a,uint32(b)+40)
if bT<=C{ab=0
goto u
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=C+1
bU= *_i32(a,uint32(b)+16)
bV= *_i32(a,uint32(bU)+44)
bW=Fn35883(m,bV,C)
a=m.M
D=bW
e: *_i32(a,uint32(b)+12)=D
ab=1
u:if ab!=0{goto f
}
v:cg=Fn35724(m,b)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=Fn35414(m,p)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
m.G0=d+272
goto o
p:Fn34739(m,h+72,Q,8564838,l3)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l3))
if 0<a8{goto g
}
w:y= *_i32(a,uint32(h+72)+4)
if y==0{goto x
}
a9= *_i32(a,uint32(y)+104)
ba= *_i32(a,uint32(y)+108)
R=base.B2i32(a9<ba-1)
y:if R==0{goto g
}
i=h+8
bb=m.G0
k=bb-16
m.G0=k
S=0
*_i32(a,uint32(k)+12)=S
bc= *_i32(a,uint32(h+72)+4)
bd=Fn35651(m,bc,k+12,S,l3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(k)+8)=bd
T=8
l= *_i32(a,uint32(k)+12)
*_u16(a,uint32(i)+4)=uint16(T)
*_i32(a,uint32(i))=26254004
s= *_i32(a,uint32(k+T))
if s==0{goto z
}
if l< -1{goto b
}
if 0&base.B2i32(l== -1)!=0{goto b
}
if l== -1{goto A
}
bg=int32(*_u16(a,uint32(s+l<<1)))
if bg!=0{goto b
}
o=l
t=8
h:if o<=1023{goto B
}
*_i32(a,uint32(i)+8)=o
U=t| -32
C: *_i32(a,uint32(i)+16)=s
*_u16(a,uint32(i)+4)=uint16(U)
*_i32(a,uint32(i)+12)=o+1
i:bk= *_i32(a,uint32(k)+8)
*_i32(a,uint32(k)+4)=bk
m.G0=k+16
bl= *_i32(a,uint32(l0)+628)
z=Fn34278(m,64)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if z!=0{goto D
}
E:Fn35256(m,bl,z,1,l3)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn35521(m,h+8)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *_i32(a,uint32(l3))
if bs<=0{goto w
}
g:bt=Fn34737(m,h+72)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto q
x:R=0
goto y
z:bf=2
*_u16(a,uint32(i)+4)=uint16(bf)
goto i
A:if l!= -1{o=l
t=8
goto h
}
bi=Fn35766(m,s)
a=m.M
bj=int32(*_u16(a,uint32(i)+4))
o=bi
t=bj
goto h
b:bh=1
*_u16(a,uint32(i)+4)=uint16(bh)
*_i64(a,uint32(i)+12)=0
goto i
B:U=t&31|o<<5
goto C
D:bn=Fn35514(m,z,h+8)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto E
r: *_i32(a,uint32(b)+40)=0
ai=4294967295
*_i64(a,uint32(b)+20)=ai
*_i64(a,uint32(b)+28)=ai
goto d
s: *_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b)+32)=u+1
D=0
goto e
t:aa=1
A=Z+aa
*_i32(a,uint32(b)+24)=A
bP= *_i32(a,uint32(b)+16)
bQ=Fn35423(m,bP,A)
a=m.M
*_i32(a,uint32(b)+32)=bQ
bR= *_i32(a,uint32(b)+16)
bS=Fn35422(m,bR,A)
a=m.M
*_i32(a,uint32(b)+28)=bS
B= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=B
*_i32(a,uint32(b)+32)=B+aa
D=0
goto e
f:n=d+56
q= *_i32(a,uint32(b)+4)
bX=2
*_u16(a,uint32(n)+4)=uint16(bX)
*_i32(a,uint32(n))=26254004
if uint32(q)<=65535{goto F
}
if 1114111<uint32(q){goto G
}
bY=int32(uint32(q)>>10)-10304
*_u16(a,uint32(n)+6)=uint16(bY)
ac=q&1023| -9216
ad=8
ae=66
H: *_u16(a,uint32(n+ad))=uint16(ac)
*_u16(a,uint32(n)+4)=uint16(ae)
G:bZ= *_i32(a,uint32(l0)+628)
E=Fn34278(m,64)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if E!=0{goto I
}
J:Fn35256(m,bZ,E,1,l3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=Fn35521(m,n)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
v= *_i32(a,uint32(b)+32)
b6= *_i32(a,uint32(b)+28)
if v<=b6{goto K
}
af= *_i32(a,uint32(b)+24)
b7= *_i32(a,uint32(b)+20)
if af<b7{goto L
}
H= *_i32(a,uint32(b)+36)
cc= *_i32(a,uint32(b)+40)
if cc<=H{ah=0
goto M
}
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+36)=H+1
cd= *_i32(a,uint32(b)+16)
ce= *_i32(a,uint32(cd)+44)
cf=Fn35883(m,ce,H)
a=m.M
I=cf
j: *_i32(a,uint32(b)+12)=I
ah=1
M:if ah!=0{goto f
}
goto v
F:ac=q
ad=6
ae=34
goto H
I:b1=Fn35514(m,E,n)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
goto J
K: *_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+4)=v
*_i32(a,uint32(b)+32)=v+1
I=0
goto j
L:ag=1
F=af+ag
*_i32(a,uint32(b)+24)=F
b8= *_i32(a,uint32(b)+16)
b9=Fn35423(m,b8,F)
a=m.M
*_i32(a,uint32(b)+32)=b9
ca= *_i32(a,uint32(b)+16)
cb=Fn35422(m,ca,F)
a=m.M
*_i32(a,uint32(b)+28)=cb
G= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+8)=G
*_i32(a,uint32(b)+4)=G
*_i32(a,uint32(b)+32)=G+ag
I=0
goto j
}
func Fn35383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var ar,cN,b,cO,cP,cQ,C,j,k,as,W,at,D,bu,au,av int32
var E,bv,bw,bx,by,aw,ax,ay,X,az,aA,d,bz,cR,aB,aC int32
var aD,cS,bA,cT,bB,aE,bC,aF,Y,cU,F,G,bD,aG,bE,aH int32
var Z,cV,H,I,bF,aI,bG,aJ,aa,cW,v,l,ab,bH,bI,J int32
var aK,c,e,n,bJ,bK,bL,w,bM,cX,cY,bN,ac,K,aL,x int32
var cZ,L,aM,bO,bP,bQ,y,bR,c0,c1,bS,ad,N,aN,aO,aP int32
var bT,aQ,aR,aS,aT,aU,aV,bU,ae,aW,aX,bV,bW,bX,aY,aZ int32
var bY,bZ,b0,a0,a1,a2,af,a3,z,o,p,q,r,f,g,h int32
var c2,a4,b1,b2,a5,b3,ag,c3,a6,c4,b4,b5,b6,ah,a7,a8 int32
var b7,b8,a9,ba,b9,ca,cb,ai,bb,cc,c5,cd,bc,bd,ce,cf int32
var be,cg,ch,ci,aj,bf,ak,cj,bg,ck,bh,cl,c6,cm,c7,al int32
var c8,c9,cn,A,co,da,cp,db,O,cq,dc,bi,bj,dd,cr,bk int32
var cs,bl,am,de,P,Q,ct,bm,cu,bn,an,df,R,S,cv,bo int32
var cw,bp,ao,dg,s,B,cx,i,cy,bq,T,cz,cA,cB,t,dh int32
var cC,di,dj,cD,U,cE,ap,cF,cG,dk,dl,br,aq,cH,cI,dm int32
var cJ,cK,bs,bt,cL,u,dn,cM,V int32
ar=0
cN=m.G0
b=cN-368
m.G0=b
cO=int32(*_u16(a,uint32(l1)+4))
cP= *_i32(a,uint32(l0)+8)
cQ=int32(*_u16(a,uint32(l1)+2))
C=ar
j=b+208
k=b+288
as=ar
W=ar
at=cO+(l0+cP+cQ<<16)
w:D=int32(*_u8(a,uint32(at)))
if 12<=uint32(as&65535){goto x
}
if 191<uint32(D&255){goto y
}
au=int32(uint32(D&240)>>4)
z: *_u16(a,uint32(j))=uint16(au)
*_u16(a,uint32(k))=uint16(C)
av=C+au
E=D&15
if 11<uint32(E){goto A
}
*_u16(a,uint32(j)+2)=uint16(E)
*_u16(a,uint32(k)+2)=uint16(av)
bw=4
aw=av+E
ax=j+bw
ay=E
X=W+2
az=k+bw
i:aA=at+1
if uint32(X&65535)<32{C=aw
j=ax
k=az
as=ay
W=X
at=aA
goto w
}
if l4!=0{goto B
}
if l3<l2{V=1
goto f
}
A= *_i32(a,uint32(l5))
co=l0+18
da= *_i32(a,uint32(l0))
cp=int32(*_u16(a,uint32(l0)+16))
db=base.B2i32(l6==2)
O=l2
C:cq=O<<1&62
dc=int32(*_u16(a,uint32(cq+(b+288))))
bi=aA+dc
bj=int32(*_u16(a,uint32(b+208+cq)))
if l6&-3==0{s=bj
B=bi
goto e
}
if 60<=uint32(cp){goto D
}
E:if bj&65535==0{goto F
}
cr=bj
bk=bi
G:cs=1
bl=bk+cs
am=cr-cs
de=int32(*_u8(a,uint32(bk)))
if de==59{P=am
Q=bl
goto j
}
if am&65535!=0{cr=am
bk=bl
goto G
}
P=am
Q=bl
j:if l6<2{s=P
B=Q
goto e
}
if P&65535==0{goto H
}
ct=P
bm=Q
I:cu=1
bn=bm+cu
an=ct-cu
df=int32(*_u8(a,uint32(bm)))
if df==59{R=an
S=bn
goto k
}
if an&65535!=0{ct=an
bm=bn
goto I
}
R=an
S=bn
k:if l6==2{s=R
B=S
goto e
}
if R&65535==0{goto J
}
cv=R
bo=S
K:cw=1
bp=bo+cw
ao=cv-cw
dg=int32(*_u8(a,uint32(bo)))
if dg==59{s=ao
B=bp
goto e
}
if ao&65535!=0{cv=ao
bo=bp
goto K
}
s=ao
B=bp
e:if s&65535==0{u=A
goto b
}
cx=s
i=A
cy=B
L:bq=cx
T=cy
M:cz=1
cA=T+cz
cB=bq-cz
t=int32(*_u8(a,uint32(T)))
if uint32(cp)<=uint32(t){goto N
}
cC=int32(*_u16(a,uint32(co+t<<1)))
if cC==65534{goto O
}
U=cB
cE=cC
ap=cA
P:cF=65535
cG=cE&cF
if cG!=cF{goto Q
}
if t!=59{goto R
}
if db&base.B2i32(i==A)==0{u=i
goto b
}
dl=int32(*_u16(a,uint32(l0)+136))
if dl!=65535{goto S
}
if U&65535!=0{bq=U
T=ap
goto M
}
u=A
b:dn=int32(*_u8(a,uint32(u)))
if dn!=0{goto g
}
*_i32(a,uint32(l5)+4)=O
V=0
f:m.G0=b+368
return V
y: *_u16(a,uint32(k))=uint16(C)
bx=D&63+12
*_u16(a,uint32(j))=uint16(bx)
by=2
aw=C+bx
ax=j+by
ay=0
X=W+1
az=k+by
goto i
x:bu=4
au=as<<(uint(bu)%32)&48|int32(uint32(D&240)>>(uint(bu)%32))+12
goto z
A:bv=2
aw=av
ax=j+bv
ay=E
X=W+1
az=k+bv
goto i
B:if l2<=l3{goto T
}
U:V=1
goto f
V:V=0
goto f
T:d=l2
W:bz=d<<1&62
cR=int32(*_u16(a,uint32(bz+(b+288))))
aB=aA+cR
aC=int32(*_u16(a,uint32(b+208+bz)))
aD=200
cS= *_i32(a,uint32(l0))
bA=int32(*_u16(a,uint32(l0)+16))
if l6&-3==0{v=aB
l=aC
goto c
}
if uint32(bA&65535)<60{goto l
}
cT=int32(*_u16(a,uint32(l0)+136))
if cT==65535{goto l
}
f=b
g=aD
h=0
a:if g&65535!=0{goto X
}
Y:a4=h&65535
if l6!=2{al=a4
goto m
}
if a4!=0{al=a4
goto m
}
if d<64976{goto n
}
b1=30
if uint32(d)<65008{ag=b1
goto h
}
if 1114111<uint32(d){goto n
}
b2=65534
if d&b2==b2{ag=b1
goto h
}
n:a5=Fn34915(m,d)
a=m.M
if a5==18{goto Z
}
if 32<uint32(a5){a6=8707918
goto aa
}
ag=a5
h:c3= *_i32(a,uint32(ag<<2)+uint32(_consts[238]))
a6=c3
aa:c4=60
*_u8(a,uint32(b))=uint8(c4)
b4=b+1
b5=199
b6=int32(*_u8(a,uint32(a6)))
if b6!=0{goto ab
}
ai=b4
bb=b5
cc=3
ac:if bb&65535!=0{goto ad
}
bc=ai
bd=0
ae:if d!=0{goto af
}
aj=4
ag:if bd&65535==0{goto o
}
bf=d
ak=aj
cj=bd
ah:bg=bf&15
if uint32(bg)<10{goto ai
}
ck=bg+55
aj: *_u8(a,uint32(ak+(bc-1)))=uint8(ck)
bh=cj-1
cl=bf>>4
if base.B2i32(cl==0)&base.B2i32(ak<2)!=0{goto ak
}
if bh&65535!=0{bf=cl
ak=ak-1
cj=bh
goto ah
}
ak:if bh&65535==0{goto o
}
c6=62
*_u8(a,uint32(bc+aj))=uint8(c6)
o:cm=(aj+cc)&65535
c7=0
*_u8(a,uint32(b+cm))=uint8(c7)
al=cm
m:if al!=0{goto al
}
am:cn=d+1
if l3+1!=cn{d=cn
goto W
}
goto U
c:if l&65535==0{goto an
}
ab=l0+18
bH=l0+cS
bI=bA&65535
J=v
aK=l
c=b
e=aD
n=0
ao:bJ=1
bK=J+bJ
bL=aK-bJ
w=int32(*_u8(a,uint32(J)))
if uint32(bI)<=uint32(w){goto ap
}
bM=int32(*_u16(a,uint32(ab+w<<1)))
if bM==65534{goto aq
}
ac=bK
K=bL
aL=bM
ar:if aL!=65535{goto as
}
if w!=59{goto at
}
if l6!=2{f=c
g=e
h=n
goto a
}
if n&65535!=0{f=c
g=e
h=n
goto a
}
x=0
cZ=int32(*_u16(a,uint32(l0)+136))
if cZ!=65535{f=c
g=e
h=x
goto a
}
if K&65535==0{f=c
g=e
h=x
goto a
}
L=ac
aM=K
au:bO=1
bP=L+bO
bQ=aM-bO
y=int32(*_u8(a,uint32(L)))
if uint32(bI)<=uint32(y){goto av
}
bR=int32(*_u16(a,uint32(ab+y<<1)))
if bR==65534{goto aw
}
ad=bP
N=bQ
aN=bR
ax:if aN!=65535{goto ay
}
if y!=59{goto az
}
if N&65535!=0{L=ad
aM=N
goto au
}
f=c
g=e
h=x
goto a
l:if aC==0{goto aA
}
bB=aC
aE=aB
aB:bC=1
aF=aE+bC
Y=bB-bC
cU=int32(*_u8(a,uint32(aE)))
if cU==59{F=aF
G=Y
goto p
}
if Y&65535!=0{bB=Y
aE=aF
goto aB
}
F=aF
G=Y
p:if l6<2{v=F
l=G
goto c
}
if G&65535==0{goto aC
}
bD=G
aG=F
aD:bE=1
aH=aG+bE
Z=bD-bE
cV=int32(*_u8(a,uint32(aG)))
if cV==59{H=aH
I=Z
goto q
}
if Z&65535!=0{bD=Z
aG=aH
goto aD
}
H=aH
I=Z
q:if l6==2{v=H
l=I
goto c
}
if I&65535==0{goto aE
}
bF=I
aI=H
aF:bG=1
aJ=aI+bG
aa=bF-bG
cW=int32(*_u8(a,uint32(aI)))
if cW==59{v=aJ
l=aa
goto c
}
if aa&65535!=0{bF=aa
aI=aJ
goto aF
}
v=aJ
l=aa
goto c
aA:F=aB
G=0
goto p
aC:H=F
I=0
goto q
aE:v=H
l=0
goto c
an:f=b
g=aD
h=0
goto a
aG:f=p
g=q
h=r
goto a
d:if o&65535!=0{J=z
aK=o
c=p
e=q
n=r
goto ao
}
goto aG
r:if a2==59{f=c
g=e
h=af
goto a
}
if e&65535==0{goto aH
}
*_u8(a,uint32(c))=uint8(a2)
a3=1
z=a0
o=a1
p=c+a3
q=e-a3
r=af+a3
goto d
ap:a0=bK
a1=bL
a2=w
af=n
goto r
aq:cX=int32(*_u8(a,uint32(J)+1))
cY=int32(*_u16(a,uint32(ab+w<<9+cX<<1)))
bN=2
ac=J+bN
K=aK-bN
aL=cY
goto ar
s:bU=int32(*_u8(a,uint32(bH+aV)))
if bU==0{z=aS
o=aT
p=c
q=e
r=aU
goto d
}
ae=c
aW=e
aX=aV+(bH+1)
bV=aU
bW=bU
aI:if aW&65535!=0{goto aJ
}
aY=ae
aZ=0
aK:bY=1
bZ=bV+bY
b0=int32(*_u8(a,uint32(aX)))
if b0!=0{ae=aY
aW=aZ
aX=aX+bY
bV=bZ
bW=b0
goto aI
}
z=aS
o=aT
p=aY
q=aZ
r=bZ
goto d
as:aS=ac
aT=K
aU=n
aV=aL
goto s
t:if e&65535==0{goto aL
}
*_u8(a,uint32(c))=uint8(bT)
aR=1
z=aO
o=aP
p=c+aR
q=e-aR
r=aQ+aR
goto d
at:aO=ac
aP=K
bT=w
aQ=n
goto t
av:a0=bP
a1=bQ
a2=y
af=x
goto r
aw:c0=int32(*_u8(a,uint32(L)+1))
c1=int32(*_u16(a,uint32(ab+y<<9+c0<<1)))
bS=2
ad=L+bS
N=aM-bS
aN=c1
goto ax
ay:aS=ad
aT=N
aU=x
aV=aN
goto s
az:aO=ad
aP=N
bT=y
aQ=x
goto t
aL:z=aO
o=aP
p=c
q=0
r=aQ+1
goto d
aJ: *_u8(a,uint32(ae))=uint8(bW)
bX=1
aY=ae+bX
aZ=aW-bX
goto aK
aH:z=a0
o=a1
p=c
q=0
r=af+1
goto d
X:c2=0
*_u8(a,uint32(f))=uint8(c2)
goto Y
Z:if d&-1024==55296{goto aM
}
b3=32
aN:ag=b3
goto h
aM:b3=31
goto aN
ab:ah=b4
a7=b5
a8=1
b7=b6
aO:if a7&65535!=0{goto aP
}
a9=ah
ba=0
aQ:b9=1
ca=a8+b9
cb=int32(*_u8(a,uint32(a6+ca&65535-b9)))
if cb!=0{ah=a9
a7=ba
a8=ca
b7=cb
goto aO
}
ai=a9
bb=ba
cc=a8+3
goto ac
aP: *_u8(a,uint32(ah))=uint8(b7)
b8=1
a9=ah+b8
ba=a7-b8
goto aQ
ad:c5=45
*_u8(a,uint32(ai))=uint8(c5)
cd=1
bc=ai+cd
bd=bb-cd
goto ae
af:ce=0
cf=d
aR:be=ce+1
cg=cf>>4
if cg!=0{ce=be
cf=cg
goto aR
}
ch=4
if uint32(be)<=uint32(ch){goto aS
}
ci=be
aT:aj=ci
goto ag
aS:ci=ch
goto aT
ai:ck=bg|48
goto aj
al:c8=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l5,d,l6,b,al)
a=m.M
c9=m.ExcPending
if c9!=0{goto aU
}
if c8==0{goto V
}
goto am
aU:return 0
aV:V=cM
goto f
g:cM=1
if l3!=O{O=O+cM
goto C
}
goto aV
D:dd=int32(*_u16(a,uint32(l0)+136))
if dd!=65535{u=A
goto b
}
goto E
F:P=0
Q=bi
goto j
H:R=0
S=Q
goto k
J:s=0
B=S
goto e
aW:u=bs
goto b
u:if bt&65535!=0{cx=bt
i=bs
cy=cL
goto L
}
goto aW
v:bs=i+1
bt=cJ
cL=cK
goto u
Q:br=cG+(l0+da)
aq=i
aX:cH=int32(*_u8(a,uint32(br)))
if cH==0{bs=aq
bt=U
cL=ap
goto u
}
cI=1
dm=int32(*_u8(a,uint32(aq)))
if dm==cH{br=br+cI
aq=aq+cI
goto aX
}
goto g
N:if t==59{u=i
goto b
}
dh=int32(*_u8(a,uint32(i)))
if t!=dh{goto g
}
cJ=cB
cK=cA
goto v
O:di=int32(*_u8(a,uint32(T)+1))
dj=int32(*_u16(a,uint32(co+t<<9+di<<1)))
cD=2
U=bq-cD
cE=dj
ap=T+cD
goto P
R:dk=int32(*_u8(a,uint32(i)))
if t==dk{cJ=U
cK=ap
goto v
}
goto g
S:u=A
goto b
}
func Fn35408(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,f,b,g,h,i int32
var c int64
d=m.G0
e=m.G4
if d-e<65536{base.Wasm_trap_unreachable()
for{}
}else{f=m.G0
m.G0=f-32
c=0
*_i64(a,uint32(l0)+24)=c
b=0
*_u8(a,uint32(l0)+20)=uint8(b)
*_i64(a,uint32(l0)+12)=4294967321
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+40)=c
*_i32(a,uint32(l0)+48)=b
*_i32(a,uint32(l0)+8)=l0+52
*_i32(a,uint32(l0)+4)=26253776
*_i32(a,uint32(l0))=26253720
g=Fn35409(m,l0,l1,b)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn35409(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var W,d,X,Y,Z,aa,q,ab,r,ac,ad,ae,af,ag,s,t int32
var ah,ai,aj,c,ak,e,al,am,an,u,i,v,w,x,j,ao int32
var y,z,A,g,ap,B,aq,C,k,ar,as,at,au,av,D,l int32
var aw,ax,E,F,ay,az,aA,n,aB,aC,aD,b,aE,G,H,f int32
var I,aF,aG,J,aH,K,L,aI,aJ,aK,aL,N,O,P,Q,h int32
var R,o,aM,p,S,T,aN,U,aO,V,aP,aQ,aR,aS int32
var aT int64
W=m.G0
d=W-16
m.G0=d
if l0==l1{goto b
}
X= *_i32(a,uint32(l0)+24)
Y= *_i32(a,uint32(l0)+48)
if X|Y!=0{goto b
}
Z=int32(*_u8(a,uint32(l1)+20))
if Z&1!=0{goto j
}
ae= *_i32(a,uint32(l1)+16)
af=Fn35405(m,l0,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto b
}
s= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=s
t=s<<2
if t!=0{goto k
}
l:if l2!=0{goto d
}
aj= *_i32(a,uint32(l1)+24)
if aj==0{goto d
}
c=Fn34278(m,856)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if c==0{goto m
}
e= *_i32(a,uint32(l1)+24)
al= *_i32(a,uint32(l0)+8)
am= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c))=26253668
*_i32(a,uint32(c)+852)=am
*_i32(a,uint32(c)+848)=al
an=int32(*_u8(a,uint32(e)+260))
*_u8(a,uint32(c)+260)=uint8(an)
u=4
i=256
base.MemoryCopy(m,c+u,e+u,i)
v=264
base.MemoryCopy(m,c+v,e+v,i)
w=520
base.MemoryCopy(m,c+w,e+w,i)
x=776
base.MemoryCopy(m,c+x,e+x,int32(72))
*_i32(a,uint32(l0)+24)=c
d:j= *_i32(a,uint32(l1)+44)
if j==0{goto e
}
ao= *_i32(a,uint32(j)+4)
if ao==0{goto e
}
y=0
*_i32(a,uint32(d)+12)=y
z= *_i32(a,uint32(l0)+44)
if z==y{goto n
}
E=j
F=z
o:Fn35876(m,F,E,d+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(d)+12)
if az<=0{goto c
}
p:Fn35412(m,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=d+16
return l0
j:aa= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aa))=1114112
*_i32(a,uint32(l0)+16)=1
q= *_i32(a,uint32(l0)+36)
if q!=0{goto q
}
r:r= *_i32(a,uint32(l0)+44)
if r!=0{goto s
}
t:ad=1
*_u8(a,uint32(l0)+20)=uint8(ad)
goto b
q:Fn34280(m,q)
a=m.M
ab=m.ExcPending
if ab==0{*_i64(a,uint32(l0)+36)=0
goto r
}
a:return 0
s:Fn35875(m,r)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto t
k:ah= *_i32(a,uint32(l0)+8)
ai= *_i32(a,uint32(l1)+8)
base.MemoryCopy(m,ah,ai,t)
goto l
u: *_i32(a,uint32(l0)+48)=0
Fn35412(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
m: *_i32(a,uint32(l0)+24)=0
Fn35412(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
c:if l2!=0{goto f
}
aD= *_i32(a,uint32(l1)+48)
if aD==0{goto f
}
b=Fn34278(m,320)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if b==0{goto u
}
G= *_i32(a,uint32(l0)+44)
H=4
f= *_i32(a,uint32(l1)+48)
I=f+H
aF=Fn35408(m,b+H,I)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
J=0
*_i32(a,uint32(b)+156)=J
*_i32(a,uint32(b)+172)=J
*_i64(a,uint32(b)+164)=0
*_i32(a,uint32(b)+160)=G
aH=1
*_u8(a,uint32(b)+188)=uint8(aH)
K= *_i32(a,uint32(f)+176)
*_i32(a,uint32(b)+176)=K
aT= *_i64(a,uint32(f)+180)
*_i64(a,uint32(b)+180)=aT
L= *_i32(a,uint32(f)+156)
if I!=L{goto v
}
N=aF
O=G
P=K
w: *_i32(a,uint32(b)+156)=N
Q= *_i32(a,uint32(O)+4)
h=Q<<3+P
if h<=128{goto x
}
o=Fn34278(m,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b)+164)=o
if o!=0{p=o
goto g
}
*_i64(a,uint32(b)+180)=0
h: *_i32(a,uint32(l0)+48)=b
f:U= *_i32(a,uint32(l0)+36)
if U!=0{goto y
}
z:V= *_i32(a,uint32(l1)+36)
if V==0{goto b
}
aP= *_i32(a,uint32(l1)+40)
Fn35413(m,l0,V,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
e:n= *_i32(a,uint32(l0)+44)
if n==0{goto c
}
aB= *_i32(a,uint32(n)+4)
if aB==0{goto c
}
Fn35875(m,n)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
n:A=0
g=d+12
ap= *_i32(a,uint32(g))
if A<ap{l=A
goto i
}
B=Fn34278(m,24)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if B==0{goto A
}
C=1
k=Fn35871(m,B,20621,20638,C,g)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0)+44)=k
as= *_i32(a,uint32(g))
if as<=0{l=C
goto i
}
at= *_i32(a,uint32(k))
au= *_i32(a,uint32(at)+4)
m.T0[au].(func(*base.Module,int32))(m,k)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
B:D=0
*_i32(a,uint32(l0)+44)=D
l=D
i:if l==0{goto p
}
aw= *_i32(a,uint32(l0)+44)
ax= *_i32(a,uint32(l1)+44)
E=ax
F=aw
goto o
A: *_i32(a,uint32(g))=7
goto B
v:aI=Fn35418(m,L)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b)+176)
aL= *_i32(a,uint32(b)+160)
N=aI
O=aL
P=aK
goto w
g:S=Q<<2
T=p+S
*_i32(a,uint32(b)+168)=T
*_i32(a,uint32(b)+172)=S+T
if h==0{goto h
}
aN= *_i32(a,uint32(f)+164)
base.MemoryCopy(m,p,aN,h)
goto h
x:R=b+192
*_i32(a,uint32(b)+164)=R
p=R
goto g
y:Fn34280(m,U)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
goto z
}
func Fn35418(m*base.Module,l0 int32)int32{var a,b,c,d int32
_=c
a=Fn34278(m,152)
b=m.ExcPending
if b!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=Fn35408(m,a,l0)
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn35574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cL,cM,cN,c,x,cO,a3,d,cP,cQ,cR,cS,cT,a4,a5,cU int32
var cV,ag,a6,cW,cX,a7,ah,ai,cY,cZ,a8,a9,c0,c1,c2,c3 int32
var c4,J,c5,ba,bb,c6,c7,c8,c9,K,da,db,dc,dd,de,df int32
var dg,bc,bd,be,bf,dh,di,dj,dk,b,bg,y,dl,dm,z,bh int32
var dn,do,bi,dp,dq,dr,ds,bj,aj,dt,du,L,bk,N,n,bl int32
var bm,A,k,O,dv,bn,ak,al,am,B,bo,bp,an,bq,ao,ap int32
var o,aq,dw,dx,br,bs,p,g,dy,bt,bu,bv,ar,bw,dz,bx int32
var as,at,by,dA,bz,bA,dB,bB,dC,q,P,au,av,bC,dD,bD int32
var bE,dE,bF,dF,aw,Q,dG,bG,bH,ax,bI,bJ,bK,C,ay,bL int32
var h,R,bM,bN,bO,az,aA,bP,dH,bQ,dI,bR,dJ,r,aB,S int32
var aC,aD,bS,dK,bT,bU,dL,bV,dM,D,T,U,bW,V,e,dN int32
var dO,dP,dQ,dR,dS,dT,aE,dU,E,bX,dV,dW,bY,dX,dY,dZ int32
var d0,bZ,aF,d1,d2,W,b0,X,s,b1,b2,F,l,Y,d3,b3 int32
var aG,aH,aI,G,b4,b5,aJ,b6,aK,aL,t,aM,d4,d5,b7,b8 int32
var u,i,d6,b9,ca,cb,aN,cc,d7,cd,aO,aP,ce,d8,cf,cg int32
var d9,ch,ea,v,Z,aQ,aR,ci,eb,cj,ck,ec,cl,ed,aS,aa int32
var ee,cm,cn,aT,co,cp,cq,H,aU,cr,j,ab,cs,ct,cu,aV int32
var aW,cv,ef,cw,eg,cx,eh,w,aX,ac,aY,aZ,cy,ei,cz,cA int32
var ej,cB,ek,I,ad,ae,cC,af,f,el,em,cD,a0,cE,en,eo int32
var ep,eq,cF,cG,er,cH,a1,es,cI,et,eu,cJ,ev,ew,ex,ey int32
var ez,eA,eB,eC int32
var cK,a2 int64
_,_,_=df,dR,eB
cL=m.G0
cM=m.G4
if cL-cM<65536{goto E
}
cN=m.G0
c=cN-768
m.G0=c
x=int32(*_u16(a,uint32(l0)+4))
if uint32(x)<32{goto j
}
if x&17!=0{goto j
}
cO= *_i32(a,uint32(l0)+8)
a3=base.I32_extend16_s(x)
if a3<0{goto F
}
d=a3>>5
G:if x&8!=0{goto H
}
if x&4==0{goto I
}
cR= *_i32(a,uint32(l0)+16)
cS= *_i32(a,uint32(cR-4))
*_i32(a,uint32(c)+764)=0
cT=2
*_u16(a,uint32(c)+704)=uint16(cT)
*_i32(a,uint32(c)+700)=26254004
if cS!=1{goto k
}
J:if 59<=d{goto l
}
a4=0
K:a5=l0+6
cU= *_i32(a,uint32(l0)+16)
cV=int32(*_u16(a,uint32(l0)+4))
if cV&2!=0{goto L
}
ag=cU
M:if d<=0{goto m
}
a6=d<<1
if a6==0{goto m
}
base.MemoryCopy(m,c- -64,ag,a6)
m:if a4==0{goto N
}
ah=29
ai=0
cY=Fn35509(m,l0,ah,ah,ai,ai,ai)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY==0{goto d
}
a8=a5
a9=ah
O:if l3!=0{goto P
}
Q:J=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1,l2,l3,a8,a9,c- -64,d,0,c+764)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
ba= *_i32(a,uint32(c)+764)
if ba<=0{goto R
}
if ba==15{cD=c- -64
a0=J
goto n
}
S:Fn35503(m,l0)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
d:eB=Fn35521(m,c+700)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
j:m.G0=c+768
return l0
E:base.Wasm_trap_unreachable()
for{}
F:d=cO
goto G
g:Fn34291(m,c+472)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
goto d
o:Fn35503(m,l0)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
goto g
p:ex= *_i32(a,uint32(c)+764)
if ex<=0{goto g
}
goto o
n:cE=0
*_i32(a,uint32(c)+472)=cE
en=Fn35509(m,l0,a0,a0,cE,c+472,1)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
if en==0{goto d
}
*_i32(a,uint32(c)+764)=0
ep= *_i32(a,uint32(l0)+16)
eq=int32(*_u16(a,uint32(l0)+4))
cF=eq&2
if cF!=0{goto T
}
cG=ep
U:er= *_i32(a,uint32(l0)+12)
if cF!=0{goto V
}
cH=er
W:a1=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1,l2,l3,cG,cH,cD,d,0,c+764)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
cI= *_i32(a,uint32(c)+472)
if cI!=0{goto X
}
Y:eu= *_i32(a,uint32(c)+764)
if 0<eu{goto S
}
cJ=int32(*_u16(a,uint32(l0)+4))
if a1<=1023{goto Z
}
*_i32(a,uint32(l0)+8)=a1
ew=cJ|65504
*_u16(a,uint32(l0)+4)=uint16(ew)
goto d
l:c8= *_i32(a,uint32(l0)+16)
c9=int32(*_u16(a,uint32(l0)+4))
cK=0
*_i64(a,uint32(c)+480)=cK
*_i32(a,uint32(c)+476)=100
*_i32(a,uint32(c)+472)=c+496
*_i64(a,uint32(c)+488)=cK
if c9&2!=0{goto aa
}
K=c8
ab:if l3!=0{goto ac
}
ad:df=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l1,l2|16384,l3,c- -64,200,K,d,c+472,c+764)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
bc= *_i32(a,uint32(c)+764)
if bc<=0{goto ae
}
if bc!=15{goto o
}
el= *_i32(a,uint32(c)+484)
Fn34291(m,c+472)
a=m.M
em=m.ExcPending
if em!=0{goto a
}
cD=K
a0=el+d
goto n
k:if 28<d{goto l
}
a4=1
goto K
H: *_i32(a,uint32(c)+764)=0
cP=2
*_u16(a,uint32(c)+704)=uint16(cP)
*_i32(a,uint32(c)+700)=26254004
goto k
I: *_i32(a,uint32(c)+764)=0
cQ=2
*_u16(a,uint32(c)+704)=uint16(cQ)
*_i32(a,uint32(c)+700)=26254004
goto J
L:ag=a5
goto M
N:cW= *_i32(a,uint32(l0)+12)
cX=int32(*_u8(a,uint32(l0)+4))
if cX&2!=0{goto af
}
a7=cW
ag:a8=ag
a9=a7
goto O
af:a7=29
goto ag
a:return 0
P: *_i32(a,uint32(c)+696)=c- -64
Fn35513(m,c+700,0,c+696,d)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
c1= *_i32(a,uint32(c)+696)
*_i32(a,uint32(c)+12)=c1
c2= *_i32(a,uint32(l3))
c3= *_i32(a,uint32(c2)+28)
m.T0[c3].(func(*base.Module,int32,int32))(m,l3,c+700)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
goto Q
R:bb=int32(*_u16(a,uint32(l0)+4))
if!(J<=1023){*_i32(a,uint32(l0)+8)=J
c7=bb|65504
*_u16(a,uint32(l0)+4)=uint16(c7)
goto d
}
c6=bb&31|J<<5
*_u16(a,uint32(l0)+4)=uint16(c6)
goto d
aa:K=l0+6
goto ab
ac: *_i32(a,uint32(c)+60)=K
Fn35513(m,c+700,0,c+60,d)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
db= *_i32(a,uint32(c)+60)
*_i32(a,uint32(c)+16)=db
dc= *_i32(a,uint32(l3))
dd= *_i32(a,uint32(dc)+28)
m.T0[dd].(func(*base.Module,int32,int32))(m,l3,c+700)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
goto ad
ae:bd= *_i32(a,uint32(c)+484)
if 0<bd{goto ah
}
ai:dj= *_i32(a,uint32(c)+472)
dk= *_i32(a,uint32(c)+480)
b=c+20
a2=0
*_i64(a,uint32(b)+18)=a2
bg=1
*_u8(a,uint32(b)+17)=uint8(bg)
*_u8(a,uint32(b)+16)=uint8(bg)
y=0
*_i32(a,uint32(b)+12)=y
*_i32(a,uint32(b)+8)=dk
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=dj
*_i64(a,uint32(b)+26)=a2
*_i64(a,uint32(b)+32)=a2
dl=int32(*_i8(a,uint32(b)+16))
dm= *_i32(a,uint32(c+764))
if y<dm{V=y
goto e
}
z=c+38
bh=int32(*_i8(a,uint32(b)+18))
if 0<bh{goto aj
}
bj= *_i32(a,uint32(b)+12)
if bh==0{goto q
}
if bj<=0{goto q
}
aj=1
*_u8(a,uint32(b)+18)=uint8(aj)
dt= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=dt+aj
e=aj
b:if e==0{goto p
}
ak:dN= *_i32(a,uint32(b)+36)
dO= *_i32(a,uint32(b)+20)
dP= *_i32(a,uint32(b)+32)
dQ= *_i32(a,uint32(b)+24)
dR=Fn35518(m,l0,dN,dO,c- -64,dP,dQ)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
dT=int32(*_i8(a,uint32(b)+16))
aE=0
dU= *_i32(a,uint32(c+764))
if aE<dU{af=aE
goto f
}
E=c+38
bX=int32(*_i8(a,uint32(b)+18))
if 0<bX{goto al
}
bZ= *_i32(a,uint32(b)+12)
if bX==0{goto r
}
if bZ<=0{goto r
}
aF=1
*_u8(a,uint32(b)+18)=uint8(aF)
d1= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=d1+aF
f=aF
c:if f!=0{goto ak
}
goto p
ah:be=bd+d
bf=0
dh=Fn35509(m,l0,be,be,1,bf,bf)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
if dh==0{goto g
}
goto ai
e:e=V
goto b
s:if 0<L{goto am
}
an:N= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(b)+8)
if n<=N{goto ao
}
bm=1
A=N+bm
*_i32(a,uint32(b)+4)=A
k= *_i32(a,uint32(b))
O=int32(*_u16(a,uint32(k+N<<(uint(bm)%32))))
if uint32(O)<=4095{goto ap
}
p=A
g=O
aq:dy=1
*_u8(a,uint32(b)+19)=uint8(dy)
if uint32(g)<=28671{goto ar
}
bx=int32(uint32(g)>>6)
as=bx&63
if uint32(as)<61{q=p
P=as
goto t
}
at=k+p<<1
if as==61{goto as
}
bz=2
bA=p+bz
*_i32(a,uint32(b)+4)=bA
dB=int32(*_u16(a,uint32(at+bz)))
bB=32767
dC=int32(*_u16(a,uint32(at)))
q=bA
P=dB&bB|(bx<<30&1073741824|dC&bB<<15)
t: *_i32(a,uint32(b)+20)=P
au=g&63
if uint32(au)<61{aw=q
Q=au
goto u
}
av=k+q<<1
if au==61{goto at
}
bD=2
bE=q+bD
*_i32(a,uint32(b)+4)=bE
dE=int32(*_u16(a,uint32(av+bD)))
bF=32767
dF=int32(*_u16(a,uint32(av)))
aw=bE
Q=dE&bF|(g<<30&1073741824|dF&bF<<15)
u: *_i32(a,uint32(b)+24)=Q
dG=int32(*_u8(a,uint32(b)+17))
if dG!=0{ax=aw
bI=P
bJ=Q
goto v
}
e=1
goto b
aj:dn= *_i32(a,uint32(b)+28)
do= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+28)=dn+do
bi= *_i32(a,uint32(b)+24)
dp=int32(*_u8(a,uint32(b)+19))
if dp!=0{goto au
}
av:dr= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=dr+bi
ds= *_i32(a,uint32(b)+12)
L=ds
goto s
au:dq= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=dq+bi
goto av
q:du=1
*_u8(a,uint32(z))=uint8(du)
L=bj
goto s
am:if L==1{*_i32(a,uint32(b)+12)=0
goto an
}
bk=1
*_i32(a,uint32(b)+12)=L-bk
e=bk
goto b
ao:bl=0
*_u16(a,uint32(z)+8)=uint16(bl)
*_i64(a,uint32(z))=0
e=bl
goto b
ap:dv=0
*_u8(a,uint32(b)+19)=uint8(dv)
bn=O+1
if n<=A{ao=A
ap=O
o=bn
aq=y
goto w
}
ak=A
al=bn
am=N<<1+k+2
aw:B=int32(*_u16(a,uint32(am)))
bo=base.B2i32(4095<uint32(B))
if 4095<uint32(B){ao=ak
ap=B
o=al
aq=bo
goto w
}
bp=1
an=ak+bp
*_i32(a,uint32(b)+4)=an
bq=B+al+bp
if an!=n{ak=an
al=bq
am=am+2
goto aw
}
ao=n
ap=B
o=bq
aq=bo
w: *_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+20)=o
if dl==0{goto ax
}
dw= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=dw+o
dx= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=dx+o
if aq==0{goto ay
}
bs=ao+1
*_i32(a,uint32(b)+4)=bs
p=bs
g=ap
goto aq
ax:e=1
goto b
ay:br=0
*_u16(a,uint32(z)+8)=uint16(br)
*_i64(a,uint32(z))=0
e=br
goto b
v:if n<=ax{goto az
}
bK=1
C=ax
ay=bI
bL=bJ
aA:h=int32(*_u16(a,uint32(k+C<<1)))
if uint32(h)<4096{V=bK
goto e
}
R=C+1
*_i32(a,uint32(b)+4)=R
if uint32(h)<=28671{goto aB
}
bO=int32(uint32(h)>>6)
az=bO&63
if uint32(az)<61{r=R
aB=az
goto x
}
aA=k+R<<1
if az==61{goto aC
}
bQ=C+3
*_i32(a,uint32(b)+4)=bQ
dI=int32(*_u16(a,uint32(aA+2)))
bR=32767
dJ=int32(*_u16(a,uint32(aA)))
r=bQ
aB=dI&bR|(bO<<30&1073741824|dJ&bR<<15)
x:S=aB+ay
*_i32(a,uint32(b)+20)=S
aC=h&63
if uint32(aC)<61{goto aD
}
aD=k+r<<1
if aC==61{goto aE
}
bT=2
bU=r+bT
*_i32(a,uint32(b)+4)=bU
dL=int32(*_u16(a,uint32(aD+bT)))
bV=32767
dM=int32(*_u16(a,uint32(aD)))
D=bU
T=dL&bV|(h<<30&1073741824|dM&bV<<15)
U=S
h:bW=T+bL
*_i32(a,uint32(b)+24)=bW
if D<n{C=D
ay=U
bL=bW
goto aA
}
V=bK
goto e
aF:bG=ar*bw
*_i32(a,uint32(b)+24)=bG
bH=ar*bt
*_i32(a,uint32(b)+20)=bH
ax=p
bI=bH
bJ=bG
goto v
ar:bt=int32(uint32(g)>>12)
bu=1
bv=g&511
ar=bv+bu
bw=int32(uint32(g)>>9)&7
dz=int32(*_u8(a,uint32(b)+17))
if dz!=0{goto aF
}
*_i32(a,uint32(b)+24)=bw
*_i32(a,uint32(b)+20)=bt
if bv==0{V=bu
goto e
}
*_i32(a,uint32(b)+12)=ar
e=1
goto b
as:by=p+1
*_i32(a,uint32(b)+4)=by
dA=int32(*_u16(a,uint32(at)))
q=by
P=dA&32767
goto t
at:bC=q+1
*_i32(a,uint32(b)+4)=bC
dD=int32(*_u16(a,uint32(av)))
aw=bC
Q=dD&32767
goto u
az:e=1
goto b
aB:bM=h&511+1
bN=ay+bM*int32(uint32(h)>>12)
*_i32(a,uint32(b)+20)=bN
D=R
T=int32(uint32(h)>>9)&7*bM
U=bN
goto h
aC:bP=C+2
*_i32(a,uint32(b)+4)=bP
dH=int32(*_u16(a,uint32(aA)))
r=bP
aB=dH&32767
goto x
aD:D=r
T=aC
U=S
goto h
aE:bS=r+1
*_i32(a,uint32(b)+4)=bS
dK=int32(*_u16(a,uint32(aD)))
D=bS
T=dK&32767
U=S
goto h
f:f=af
goto c
y:if 0<W{goto aG
}
aH:X= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(b)+8)
if s<=X{goto aI
}
b2=1
F=X+b2
*_i32(a,uint32(b)+4)=F
l= *_i32(a,uint32(b))
Y=int32(*_u16(a,uint32(l+X<<(uint(b2)%32))))
if uint32(Y)<=4095{goto aJ
}
u=F
i=Y
aK:d6=1
*_u8(a,uint32(b)+19)=uint8(d6)
if uint32(i)<=28671{goto aL
}
cd=int32(uint32(i)>>6)
aO=cd&63
if uint32(aO)<61{v=u
Z=aO
goto z
}
aP=l+u<<1
if aO==61{goto aM
}
cf=2
cg=u+cf
*_i32(a,uint32(b)+4)=cg
d9=int32(*_u16(a,uint32(aP+cf)))
ch=32767
ea=int32(*_u16(a,uint32(aP)))
v=cg
Z=d9&ch|(cd<<30&1073741824|ea&ch<<15)
z: *_i32(a,uint32(b)+20)=Z
aQ=i&63
if uint32(aQ)<61{aS=v
aa=aQ
goto A
}
aR=l+v<<1
if aQ==61{goto aN
}
cj=2
ck=v+cj
*_i32(a,uint32(b)+4)=ck
ec=int32(*_u16(a,uint32(aR+cj)))
cl=32767
ed=int32(*_u16(a,uint32(aR)))
aS=ck
aa=ec&cl|(i<<30&1073741824|ed&cl<<15)
A: *_i32(a,uint32(b)+24)=aa
ee=int32(*_u8(a,uint32(b)+17))
if ee!=0{aT=aS
co=Z
cp=aa
goto B
}
f=1
goto c
al:dV= *_i32(a,uint32(b)+28)
dW= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+28)=dV+dW
bY= *_i32(a,uint32(b)+24)
dX=int32(*_u8(a,uint32(b)+19))
if dX!=0{goto aO
}
aP:dZ= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=dZ+bY
d0= *_i32(a,uint32(b)+12)
W=d0
goto y
aO:dY= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=dY+bY
goto aP
r:d2=1
*_u8(a,uint32(E))=uint8(d2)
W=bZ
goto y
aG:if W==1{*_i32(a,uint32(b)+12)=0
goto aH
}
b0=1
*_i32(a,uint32(b)+12)=W-b0
f=b0
goto c
aI:b1=0
*_u16(a,uint32(E)+8)=uint16(b1)
*_i64(a,uint32(E))=0
f=b1
goto c
aJ:d3=0
*_u8(a,uint32(b)+19)=uint8(d3)
b3=Y+1
if s<=F{aK=F
aL=Y
t=b3
aM=aE
goto C
}
aG=F
aH=b3
aI=X<<1+l+2
aQ:G=int32(*_u16(a,uint32(aI)))
b4=base.B2i32(4095<uint32(G))
if 4095<uint32(G){aK=aG
aL=G
t=aH
aM=b4
goto C
}
b5=1
aJ=aG+b5
*_i32(a,uint32(b)+4)=aJ
b6=G+aH+b5
if aJ!=s{aG=aJ
aH=b6
aI=aI+2
goto aQ
}
aK=s
aL=G
t=b6
aM=b4
C: *_i32(a,uint32(b)+24)=t
*_i32(a,uint32(b)+20)=t
if dT==0{goto aR
}
d4= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=d4+t
d5= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+36)=d5+t
if aM==0{goto aS
}
b8=aK+1
*_i32(a,uint32(b)+4)=b8
u=b8
i=aL
goto aK
aR:f=1
goto c
aS:b7=0
*_u16(a,uint32(E)+8)=uint16(b7)
*_i64(a,uint32(E))=0
f=b7
goto c
B:if s<=aT{goto aT
}
cq=1
H=aT
aU=co
cr=cp
aU:j=int32(*_u16(a,uint32(l+H<<1)))
if uint32(j)<4096{af=cq
goto f
}
ab=H+1
*_i32(a,uint32(b)+4)=ab
if uint32(j)<=28671{goto aV
}
cu=int32(uint32(j)>>6)
aV=cu&63
if uint32(aV)<61{w=ab
aX=aV
goto D
}
aW=l+ab<<1
if aV==61{goto aW
}
cw=H+3
*_i32(a,uint32(b)+4)=cw
eg=int32(*_u16(a,uint32(aW+2)))
cx=32767
eh=int32(*_u16(a,uint32(aW)))
w=cw
aX=eg&cx|(cu<<30&1073741824|eh&cx<<15)
D:ac=aX+aU
*_i32(a,uint32(b)+20)=ac
aY=j&63
if uint32(aY)<61{goto aX
}
aZ=l+w<<1
if aY==61{goto aY
}
cz=2
cA=w+cz
*_i32(a,uint32(b)+4)=cA
ej=int32(*_u16(a,uint32(aZ+cz)))
cB=32767
ek=int32(*_u16(a,uint32(aZ)))
I=cA
ad=ej&cB|(j<<30&1073741824|ek&cB<<15)
ae=ac
i:cC=ad+cr
*_i32(a,uint32(b)+24)=cC
if I<s{H=I
aU=ae
cr=cC
goto aU
}
af=cq
goto f
aZ:cm=aN*cc
*_i32(a,uint32(b)+24)=cm
cn=aN*b9
*_i32(a,uint32(b)+20)=cn
aT=u
co=cn
cp=cm
goto B
aL:b9=int32(uint32(i)>>12)
ca=1
cb=i&511
aN=cb+ca
cc=int32(uint32(i)>>9)&7
d7=int32(*_u8(a,uint32(b)+17))
if d7!=0{goto aZ
}
*_i32(a,uint32(b)+24)=cc
*_i32(a,uint32(b)+20)=b9
if cb==0{af=ca
goto f
}
*_i32(a,uint32(b)+12)=aN
f=1
goto c
aM:ce=u+1
*_i32(a,uint32(b)+4)=ce
d8=int32(*_u16(a,uint32(aP)))
v=ce
Z=d8&32767
goto z
aN:ci=v+1
*_i32(a,uint32(b)+4)=ci
eb=int32(*_u16(a,uint32(aR)))
aS=ci
aa=eb&32767
goto A
aT:f=1
goto c
aV:cs=j&511+1
ct=aU+cs*int32(uint32(j)>>12)
*_i32(a,uint32(b)+20)=ct
I=ab
ad=int32(uint32(j)>>9)&7*cs
ae=ct
goto i
aW:cv=H+2
*_i32(a,uint32(b)+4)=cv
ef=int32(*_u16(a,uint32(aW)))
w=cv
aX=ef&32767
goto D
aX:I=w
ad=aY
ae=ac
goto i
aY:cy=w+1
*_i32(a,uint32(b)+4)=cy
ei=int32(*_u16(a,uint32(aZ)))
I=cy
ad=ei&32767
ae=ac
goto i
T:cG=l0+6
goto U
V:cH=29
goto W
X:Fn34280(m,cI)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
goto Y
Z:ev=cJ&31|a1<<5
*_u16(a,uint32(l0)+4)=uint16(ev)
goto d
}
func Fn35940(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a1,cY,c,cZ,c0,e,c1,b,c2,bK,bL,c3,u,c4,bM,f int32
var a2,c5,bN,bO,bP,c6,v,bQ,ak,bR,bS,c7,E,bT,a3,bU int32
var a4,F,G,a5,c8,c9,bV,bW,bX,al,am,da,db,dc,a6,bY int32
var bZ,an,H,w,I,ao,b0,b1,a7,a8,ap,J,aq,k,dd,ar int32
var b2,b3,a9,K,L,ba,de,df,b4,b5,b6,as,at,dg,dh,di int32
var bb,b7,dj,bc,b8,dk,bd,dl,be,bf,bg,b9,ca,au,N,x int32
var O,av,cb,cc,bh,bi,aw,P,ax,l,dm,dn,bj,cd,ce,ay int32
var Q,y,R,az,cf,cg,bk,bl,aA,S,aB,n,aC,bm,do,o int32
var ch,ci,cj,bn,aD,ck,cl,cm,bo,bp,cn,co,cp,cq,aE,T int32
var bq,br,dp,dq,dr,ds,dt,cr,cs,ct,du,dv,dw,cu,U,V int32
var W,aF,dx,bs,aG,h,cv,bt,cw,z,cx,bu,aH,aI,cy,p int32
var cz,dy,dz,dA,cA,dB,dC,bv,cB,cC,aJ,X,A,Y,aK,cD int32
var cE,bw,bx,aL,Z,aM,q,g,by,aN,aO,cF,cG,cH,aa,i int32
var dD,dE,dF,dG,dH,bz,dI,cI,bA,cJ,cK,aP,ab,B,ac,aQ int32
var cL,cM,bB,bC,aR,ad,aS,r,cN,ae,af,ag,aT,dJ,bD,aU int32
var j,cO,bE,cP,C,cQ,bF,aV,aW,cR,s,dK,dL,bG,cS,cT int32
var aX,ah,D,ai,aY,cU,cV,bH,bI,aZ,aj,a0,t,dM,dN,d int32
var dO,cW,cX,bJ int32
a1=0
cY=m.G0
c=cY-144
m.G0=c
cZ=int32(*(*uint8)(unsafe.Add(a,_consts[239])))
if cZ&1!=0{goto au
}
av:e= -1
c1=int32(*_u8(a,uint32(l1)))
if c1==61{bJ=e
goto t
}
b=Fn36095(m,l1)
a=m.M
c2=m.ExcPending
if c2!=0{goto b
}
if b==0{bJ=e
goto t
}
bK=61
bL=Fn37989(m,b,bK)
a=m.M
c3=int32(*_u8(a,uint32(bL)))
if c3==bK{goto aw
}
u=0
ax:if u==0{d=e
goto a
}
c4=0
*_u8(a,uint32(u))=uint8(c4)
bM=1
f=u+bM
a2=u-bM
c5=int32(*_i8(a,uint32(a2)))
switch base.I32_rotl(c5-58,int32(31)){case 0:goto ay
case 1:bz=166
goto u
case 2:goto az
default:case 34:goto aA
}
bv=0
cB=int32(*_u8(a,uint32(b)))
if uint32((cB&223-65)&255)<=25{goto aB
}
if 9<uint32((cB-48)&255){goto aC
}
A=1
Y=bv
N:aK=int32(*_u8(a,uint32(b+A)))
if aK==0{goto aD
}
if aK==59{goto aE
}
if uint32((aK-48)&255)<10{goto aF
}
if Y!=0{aM=bv
goto m
}
if aK!=46{aM=bv
goto m
}
cD=1
A=A+cD
Y=cD
goto N
au: *_i32(a,uint32(c)+128)=l1
Fn36001(m,1,9830047,c+128)
a=m.M
c0=m.ExcPending
if c0==0{goto av
}
b:return 0
t:m.G0=c+144
return bJ
a:Fn36083(m,b,0)
a=m.M
dO=m.ExcPending
if dO!=0{goto b
}
cW= -1
if d==cW{goto aG
}
cX=0
aH:bJ=cX
goto t
aw:u=bL
goto ax
aI:bG=0
cS=int32(*_u8(a,uint32(b)))
if uint32((cS&223-65)&255)<=25{goto aJ
}
if 9<uint32((cS-48)&255){goto aK
}
D=1
ai=bG
O:aY=int32(*_u8(a,uint32(b+D)))
if aY==0{goto aL
}
if aY==59{goto aM
}
if uint32((aY-48)&255)<10{goto aN
}
if ai!=0{a0=bG
goto n
}
if aY!=46{a0=bG
goto n
}
cU=1
D=D+cU
ai=cU
goto O
P:bA=0
cJ=int32(*_u8(a,uint32(b)))
if uint32((cJ&223-65)&255)<=25{goto aO
}
if 9<uint32((cJ-48)&255){goto aP
}
B=1
ac=bA
Q:aQ=int32(*_u8(a,uint32(b+B)))
if aQ==0{goto aQ
}
if aQ==59{goto aR
}
if uint32((aQ-48)&255)<10{goto aS
}
if ac!=0{aS=bA
goto o
}
if aQ!=46{aS=bA
goto o
}
cL=1
B=B+cL
ac=cL
goto Q
u:dI=0
*_u8(a,uint32(a2))=uint8(dI)
cI=bz
goto P
az:bz=165
goto u
ay:bN=0
*_u8(a,uint32(a2))=uint8(bN)
bO=58
bP=Fn37989(m,b,bO)
a=m.M
c6=int32(*_u8(a,uint32(bP)))
if c6==bO{goto aT
}
v=bN
aU:if v!=0{goto aV
}
bd=0
dl=int32(*_u8(a,uint32(b)))
if dl==bd{d=e
goto a
}
be=bd
bf=bd
aW:bg=0
b9=int32(*_u8(a,uint32(b)))
if uint32((b9&223-65)&255)<=25{goto aX
}
if 9<uint32((b9-48)&255){goto aY
}
x=1
O=bg
R:av=int32(*_u8(a,uint32(b+x)))
if av==0{goto aZ
}
if av==59{goto a0
}
if uint32((av-48)&255)<10{goto a1
}
if O!=0{ax=bg
goto p
}
if av!=46{ax=bg
goto p
}
cb=1
x=x+cb
O=cb
goto R
aA:bz=168
goto u
S:du=int32(*_u8(a,uint32(b)))
if du!=0{goto a2
}
a3:cu=0
U=cu
V=cu
a4:W= -1
aF=int32(*_u8(a,uint32(f+U)))
if aF!=92{goto a5
}
bs=U+1
aG=int32(*_u8(a,uint32(f+bs)))
if aG==0{p=W
goto i
}
h=base.I32_extend8_s(aG)
cv=h-48
if uint32(cv)<10{bt=cv
goto T
}
if uint32(h-65)<=5{goto a6
}
if h<87{goto U
}
if 5<uint32(h-97){goto U
}
bt=h-87
T:cw=U+2
z=int32(*_i8(a,uint32(f+cw)))
cx=z-48
if uint32(cx)<10{bu=cx
goto V
}
if uint32(z-65)<=5{goto a7
}
if z<87{p=W
goto i
}
if uint32(z-103)<4294967290{p=W
goto i
}
bu=z-87
V:aH=bu+bt<<4
aI=cw
v: *_u8(a,uint32(f+V))=uint8(aH)
cy=1
U=aI+cy
V=V+cy
goto a4
W:if cs== -1{d=e
goto a
}
ct=cr
goto S
X: *_i32(a,uint32(c)+112)=169
dp=Fn36067(m,l0,8390835,c+112)
a=m.M
dq=m.ExcPending
if dq!=0{goto b
}
if dp== -1{d=e
goto a
}
dr=int32(*_u8(a,uint32(bq)))
if dr==0{ct=br
goto S
}
*_i32(a,uint32(c)+100)=bq
*_i32(a,uint32(c)+96)=129
ds=Fn36067(m,l0,8543613,c+96)
a=m.M
dt=m.ExcPending
if dt!=0{goto b
}
cr=br
cs=ds
goto W
Y:ci=int32(*_u8(a,uint32(o)))
if uint32((ci&223-65)&255)<=25{goto a8
}
if 9<uint32((ci-48)&255){T=0
goto q
}
cm=int32(*_u8(a,uint32(o)+1))
if cm==0{T=1
goto q
}
bo=cm
bp=o+2
cn=a1
a9:co=bo-48
if 10<=uint32(co&255){goto ba
}
cp=0
bb:cq=int32(*_u8(a,uint32(bp)))
if cq!=0{bo=cq
bp=bp+1
cn=cp
goto a9
}
aE=base.B2i32(uint32(co&255)<10)
w:T=aE
q:if T==0{d=e
goto a
}
bq=o
br=ch
goto X
Z:do=int32(*_u8(a,uint32(aC)))
if do==0{bq=aC
br=bm
goto X
}
o=aC
ch=bm
goto Y
bc:bj=0
cd=int32(*_u8(a,uint32(b)))
if uint32((cd&223-65)&255)<=25{goto bd
}
if 9<uint32((cd-48)&255){goto be
}
y=1
R=bj
aa:az=int32(*_u8(a,uint32(b+y)))
if az==0{goto bf
}
if az==59{goto bg
}
if uint32((az-48)&255)<10{goto bh
}
if R!=0{aB=bj
goto r
}
if az!=46{aB=bj
goto r
}
cf=1
y=y+cf
R=cf
goto aa
aT:v=bP
goto aU
aV:bQ=0
*_u8(a,uint32(v))=uint8(bQ)
ak=v+1
bR=58
bS=Fn37989(m,ak,bR)
a=m.M
c7=int32(*_u8(a,uint32(bS)))
if c7==bR{goto bi
}
E=bQ
bj:if E==0{goto bk
}
ar=0
*_u8(a,uint32(E))=uint8(ar)
b2=8765757
b3=int32(*_u8(a,uint32(ak)))
if b3==ar{as=b2
at=ar
goto x
}
a9=v+2
K=b2
L=b3
bl:ba=int32(*_u8(a,uint32(K)))
if ba==0{goto bm
}
if L==ba{goto ab
}
de=Fn37838(m,L)
a=m.M
df=Fn37838(m,ba)
a=m.M
if de==df{goto ab
}
as=K
at=L
x:dg=Fn37838(m,at)
a=m.M
dh=int32(*_u8(a,uint32(as)))
di=Fn37838(m,dh)
a=m.M
if dg-di!=0{d=e
goto a
}
bb=E+1
bn:b7=base.B2i32(E!=0)
dj=int32(*_u8(a,uint32(b)))
if dj!=0{be=bb
bf=b7
goto aW
}
bc=bb
b8=b7
bo:dk=int32(*_u8(a,uint32(bc)))
if dk!=0{o=bc
ch=b8
goto Y
}
d=e
goto a
bi:E=bS
goto bj
bk:bT=8765757
a3=0
bU=int32(*_u8(a,uint32(ak)))
if bU==a3{al=bT
am=a3
goto y
}
a4=v+2
F=bT
G=bU
bp:a5=int32(*_u8(a,uint32(F)))
if a5==0{goto bq
}
if G==a5{goto ac
}
c8=Fn37838(m,G)
a=m.M
c9=Fn37838(m,a5)
a=m.M
if c8==c9{goto ac
}
al=F
am=G
y:da=Fn37838(m,am)
a=m.M
db=int32(*_u8(a,uint32(al)))
dc=Fn37838(m,db)
a=m.M
if da-dc!=0{bb=ak
goto bn
}
a6=0
bY=int32(*_u8(a,uint32(b)))
if uint32((bY&223-65)&255)<=25{goto br
}
if 9<uint32((bY-48)&255){goto bs
}
w=1
I=a6
ad:ao=int32(*_u8(a,uint32(b+w)))
if ao==0{goto bt
}
if ao==59{goto bu
}
if uint32((ao-48)&255)<10{goto bv
}
if I!=0{aq=a6
goto s
}
if ao!=46{aq=a6
goto s
}
b0=1
w=w+b0
I=b0
goto ad
bw:al=bW
am=a3
goto y
bq:al=F
am=G
goto y
ac:bV=1
bW=F+bV
bX=int32(*_u8(a,uint32(a4)))
if bX!=0{a4=a4+bV
F=bW
G=bX
goto bp
}
goto bw
c:if k==0{d=e
goto a
}
dd=int32(*_u8(a,uint32(b)))
if dd!=0{goto bc
}
bc=9844351
b8=1
goto bo
s:k=aq
goto c
bt:aq=base.B2i32(I==0)
goto s
ae:a7=b+b1
bx:a8=int32(*_u8(a,uint32(a7)+1))
if uint32((a8&223-65)&255)<26{goto z
}
if a8==45{goto z
}
if uint32((a8-48)&255)<=9{goto z
}
k=0
goto c
br:bZ=1
an=bZ
by:H=int32(*_u8(a,uint32(b+an)))
if H==0{aq=bZ
goto s
}
if H==59{b1=an
goto ae
}
if uint32((H&223-65)&255)<26{goto af
}
if H==45{goto af
}
if!(uint32((H-48)&255)<=9){k=0
goto c
}
af:an=an+1
goto by
bs:k=0
goto c
bu:if I==0{b1=w
goto ae
}
k=0
goto c
bv:w=w+1
I=0
goto ad
z:ap=a7+2
bz:J=int32(*_u8(a,uint32(ap)))
if J==0{goto bA
}
if J==59{a7=ap
goto bx
}
if uint32((J&223-65)&255)<26{goto A
}
if J==45{goto A
}
if uint32((J-48)&255)<=9{goto A
}
k=0
goto c
bA:k=1
goto c
A:ap=ap+1
goto bz
bB:as=b5
at=ar
goto x
bm:as=K
at=L
goto x
ab:b4=1
b5=K+b4
b6=int32(*_u8(a,uint32(a9)))
if b6!=0{a9=a9+b4
K=b5
L=b6
goto bl
}
goto bB
d:if l==0{d=e
goto a
}
if be!=0{aC=be
bm=bf
goto Z
}
*_i32(a,uint32(c)+80)=169
dm=Fn36067(m,l0,8390835,c+80)
a=m.M
dn=m.ExcPending
if dn!=0{goto b
}
cr=bf
cs=dm
goto W
p:l=ax
goto d
aZ:ax=base.B2i32(O==0)
goto p
ag:bh=b+cc
bC:bi=int32(*_u8(a,uint32(bh)+1))
if uint32((bi&223-65)&255)<26{goto B
}
if bi==45{goto B
}
if uint32((bi-48)&255)<=9{goto B
}
l=0
goto d
aX:ca=1
au=ca
bD:N=int32(*_u8(a,uint32(b+au)))
if N==0{ax=ca
goto p
}
if N==59{cc=au
goto ag
}
if uint32((N&223-65)&255)<26{goto ah
}
if N==45{goto ah
}
if!(uint32((N-48)&255)<=9){l=0
goto d
}
ah:au=au+1
goto bD
aY:l=0
goto d
a0:if O==0{cc=x
goto ag
}
l=0
goto d
a1:x=x+1
O=0
goto R
B:aw=bh+2
bE:P=int32(*_u8(a,uint32(aw)))
if P==0{goto bF
}
if P==59{bh=aw
goto bC
}
if uint32((P&223-65)&255)<26{goto C
}
if P==45{goto C
}
if uint32((P-48)&255)<=9{goto C
}
l=0
goto d
bF:l=1
goto d
C:aw=aw+1
goto bE
e:if n==0{d=e
goto a
}
aC=9844351
bm=1
goto Z
r:n=aB
goto e
bf:aB=base.B2i32(R==0)
goto r
ai:bk=b+cg
bG:bl=int32(*_u8(a,uint32(bk)+1))
if uint32((bl&223-65)&255)<26{goto D
}
if bl==45{goto D
}
if uint32((bl-48)&255)<=9{goto D
}
n=0
goto e
bd:ce=1
ay=ce
bH:Q=int32(*_u8(a,uint32(b+ay)))
if Q==0{aB=ce
goto r
}
if Q==59{cg=ay
goto ai
}
if uint32((Q&223-65)&255)<26{goto aj
}
if Q==45{goto aj
}
if!(uint32((Q-48)&255)<=9){n=0
goto e
}
aj:ay=ay+1
goto bH
be:n=0
goto e
bg:if R==0{cg=y
goto ai
}
n=0
goto e
bh:y=y+1
R=0
goto aa
D:aA=bk+2
bI:S=int32(*_u8(a,uint32(aA)))
if S==0{goto bJ
}
if S==59{bk=aA
goto bG
}
if uint32((S&223-65)&255)<26{goto E
}
if S==45{goto E
}
if uint32((S-48)&255)<=9{goto E
}
n=0
goto e
bJ:n=1
goto e
E:aA=aA+1
goto bI
a8:cj=int32(*_u8(a,uint32(o)+1))
if cj==0{T=1
goto q
}
bn=o+2
aD=cj
bK:if uint32((aD&223-65)&255)<26{goto F
}
if aD&255==45{goto F
}
if uint32((aD-48)&255)<=9{goto F
}
T=0
goto q
bL:aE=ck
goto w
F:ck=1
cl=int32(*_u8(a,uint32(bn)))
if cl!=0{bn=bn+ck
aD=cl
goto bK
}
goto bL
ba:if cn!=0{aE=a1
goto w
}
if bo&255!=46{aE=a1
goto w
}
cp=1
goto bb
a2: *_i32(a,uint32(c)+68)=b
*_i32(a,uint32(c)+64)=130
dv=Fn36067(m,l0,8543613,c- -64)
a=m.M
dw=m.ExcPending
if dw!=0{goto b
}
if dv== -1{d=e
goto a
}
goto a3
bM:if p<0{d=e
goto a
}
*_i32(a,uint32(c)+56)=p
*_i32(a,uint32(c)+52)=f
*_i32(a,uint32(c)+48)=131
cz=Fn36067(m,l0,8697706,c+48)
a=m.M
dy=m.ExcPending
if dy!=0{goto b
}
if ct^1|base.B2i32(cz== -1)!=0{goto bN
}
*_i64(a,uint32(c)+32)=4294967428
dz=Fn36067(m,l0,9137305,c+32)
a=m.M
dA=m.ExcPending
if dA!=0{goto b
}
cA=dz
bO:if cA== -1{d=e
goto a
}
dB=Fn36067(m,l0,8390571,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto b
}
d=dB
goto a
i:goto bM
a5:if uint32(aF-40)<3{p=W
goto i
}
if aF!=0{aH=aF
aI=U
goto v
}
dx=0
*_u8(a,uint32(f+V))=uint8(dx)
p=V
goto i
U:if uint32(aG-40)<3{goto bP
}
if aG!=92{p=W
goto i
}
aH=h
aI=bs
goto v
a6:bt=h-55
goto T
a7:bu=z-55
goto V
bP:aH=h
aI=bs
goto v
bN:cA=cz
goto bO
f:if q==0{d=e
goto a
}
g=f
bQ:by=int32(*_u8(a,uint32(g)))
if by!=92{goto bR
}
aN=0
aO=int32(*_u8(a,uint32(g)+1))
if aO==aN{i=aN
goto k
}
cF=g+1
if uint32((aO-48)&255)<10{goto ak
}
switch aO-40{case 0,1,2,52:aa=cF
goto l
default:i=aN
case 25,26,27,28,29,30,57,58,59,60,61,62:goto ak
}
k:if i==0{d=e
goto a
}
dD=int32(*_u8(a,uint32(i)))
if dD==0{goto bS
}
dE=int32(*_u8(a,uint32(f)))
if dE==42{goto bT
}
bU:dG=Fn35942(m,l0,b,f,i)
a=m.M
dH=m.ExcPending
if dH!=0{goto b
}
d=dG
goto a
m:q=aM
goto f
aD:aM=base.B2i32(Y==0)
goto m
al:bw=b+cE
bV:bx=int32(*_u8(a,uint32(bw)+1))
if uint32((bx&223-65)&255)<26{goto G
}
if bx==45{goto G
}
if uint32((bx-48)&255)<=9{goto G
}
q=0
goto f
aB:cC=1
aJ=cC
bW:X=int32(*_u8(a,uint32(b+aJ)))
if X==0{aM=cC
goto m
}
if X==59{cE=aJ
goto al
}
if uint32((X&223-65)&255)<26{goto am
}
if X==45{goto am
}
if!(uint32((X-48)&255)<=9){q=0
goto f
}
am:aJ=aJ+1
goto bW
aC:q=0
goto f
aE:if Y==0{cE=A
goto al
}
q=0
goto f
aF:A=A+1
Y=0
goto N
G:aL=bw+2
bX:Z=int32(*_u8(a,uint32(aL)))
if Z==0{goto bY
}
if Z==59{bw=aL
goto bV
}
if uint32((Z&223-65)&255)<26{goto H
}
if Z==45{goto H
}
if uint32((Z-48)&255)<=9{goto H
}
q=0
goto f
bY:q=1
goto f
H:aL=aL+1
goto bX
bZ:i=0
goto k
l:g=aa+1
goto bQ
bR:switch by-40{case 0,1:goto bZ
case 2:i=g
goto k
default:}
if by!=0{aa=g
goto l
}
i=g
goto k
ak:cG=g+2
cH=int32(*_u8(a,uint32(g)+2))
if uint32((cH-48)&255)<10{aa=cG
goto l
}
switch cH&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:aa=cG
goto l
default:}
if aO!=92{i=aN
goto k
}
aa=cF
goto l
bS:cI=163
goto P
bT:dF=int32(*_u8(a,uint32(u)+2))
if dF==0{goto aI
}
goto bU
g:if r==0{d=e
goto a
}
cN=0
ae=cN
af=cN
b0:ag= -1
aT=int32(*_u8(a,uint32(f+ae)))
if aT!=92{goto b1
}
bD=ae+1
aU=int32(*_u8(a,uint32(f+bD)))
if aU==0{s=ag
goto j
}
j=base.I32_extend8_s(aU)
cO=j-48
if uint32(cO)<10{bE=cO
goto an
}
if uint32(j-65)<=5{goto b2
}
if j<87{goto ao
}
if 5<uint32(j-97){goto ao
}
bE=j-87
an:cP=ae+2
C=int32(*_i8(a,uint32(f+cP)))
cQ=C-48
if uint32(cQ)<10{bF=cQ
goto ap
}
if uint32(C-65)<=5{goto b3
}
if C<87{s=ag
goto j
}
if uint32(C-103)<4294967290{s=ag
goto j
}
bF=C-87
ap:aV=bF+bE<<4
aW=cP
I: *_u8(a,uint32(f+af))=uint8(aV)
cR=1
ae=aW+cR
af=af+cR
goto b0
o:r=aS
goto g
aQ:aS=base.B2i32(ac==0)
goto o
aq:bB=b+cM
b4:bC=int32(*_u8(a,uint32(bB)+1))
if uint32((bC&223-65)&255)<26{goto J
}
if bC==45{goto J
}
if uint32((bC-48)&255)<=9{goto J
}
r=0
goto g
aO:cK=1
aP=cK
b5:ab=int32(*_u8(a,uint32(b+aP)))
if ab==0{aS=cK
goto o
}
if ab==59{cM=aP
goto aq
}
if uint32((ab&223-65)&255)<26{goto ar
}
if ab==45{goto ar
}
if!(uint32((ab-48)&255)<=9){r=0
goto g
}
ar:aP=aP+1
goto b5
aP:r=0
goto g
aR:if ac==0{cM=B
goto aq
}
r=0
goto g
aS:B=B+1
ac=0
goto Q
J:aR=bB+2
b6:ad=int32(*_u8(a,uint32(aR)))
if ad==0{goto b7
}
if ad==59{bB=aR
goto b4
}
if uint32((ad&223-65)&255)<26{goto K
}
if ad==45{goto K
}
if uint32((ad-48)&255)<=9{goto K
}
r=0
goto g
b7:r=1
goto g
K:aR=aR+1
goto b6
b8:if s<0{d=e
goto a
}
*_i32(a,uint32(c)+12)=s
*_i32(a,uint32(c)+8)=f
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(c))=cI
dK=Fn36067(m,l0,8390497,c)
a=m.M
dL=m.ExcPending
if dL!=0{goto b
}
d=dK
goto a
j:goto b8
b1:if uint32(aT-40)<3{s=ag
goto j
}
if aT!=0{aV=aT
aW=ae
goto I
}
dJ=0
*_u8(a,uint32(f+af))=uint8(dJ)
s=af
goto j
ao:if uint32(aU-40)<3{goto b9
}
if aU!=92{s=ag
goto j
}
aV=j
aW=bD
goto I
b2:bE=j-55
goto an
b3:bF=C-55
goto ap
b9:aV=j
aW=bD
goto I
h:if t==0{d=e
goto a
}
*_i32(a,uint32(c)+20)=b
*_i32(a,uint32(c)+16)=135
dM=Fn36067(m,l0,8543613,c+16)
a=m.M
dN=m.ExcPending
if dN!=0{goto b
}
d=dM
goto a
n:t=a0
goto h
aL:a0=base.B2i32(ai==0)
goto n
as:bH=b+cV
ca:bI=int32(*_u8(a,uint32(bH)+1))
if uint32((bI&223-65)&255)<26{goto L
}
if bI==45{goto L
}
if uint32((bI-48)&255)<=9{goto L
}
t=0
goto h
aJ:cT=1
aX=cT
cb:ah=int32(*_u8(a,uint32(b+aX)))
if ah==0{a0=cT
goto n
}
if ah==59{cV=aX
goto as
}
if uint32((ah&223-65)&255)<26{goto at
}
if ah==45{goto at
}
if!(uint32((ah-48)&255)<=9){t=0
goto h
}
at:aX=aX+1
goto cb
aK:t=0
goto h
aM:if ai==0{cV=D
goto as
}
t=0
goto h
aN:D=D+1
ai=0
goto O
L:aZ=bH+2
cc:aj=int32(*_u8(a,uint32(aZ)))
if aj==0{goto cd
}
if aj==59{bH=aZ
goto ca
}
if uint32((aj&223-65)&255)<26{goto M
}
if aj==45{goto M
}
if uint32((aj-48)&255)<=9{goto M
}
t=0
goto h
cd:t=1
goto h
M:aZ=aZ+1
goto cc
aG:cX=cW
goto aH
}
func Fn36662(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var b,ak,s,al,g,D,E,F,w,am,G,an,ao,ap,aq,ar int32
var as,at,au,c,av,H,I,aw,ax,ay,J,az,aA,aB,aC,aD int32
var aE,aF,aG,h,K,aH,aI,aJ,n,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,L,N,aU,aV,aW,aX,aY,aZ,o,d,a0,a1,a2 int32
var a3,t,f,a4,a5,a6,O,a7,a8,p,a9,ba,x,P,y,bb int32
var Q,R,S,z,q,r,T,U,V,bc,W,bd,X,i,be,Y int32
var bf,Z,j,bg,aa,A,B,bh,bi,bj,k,bk,bl,bm,bn,bo int32
var ab,bp,bq,ac,br,bs,bt,bu,bv,u,ad,C,bw,bx,by,ae int32
var bz,af,bA,ag,ah,bB,bC,bD,bE,bF,ai,bG,aj,bH,bI,bJ int32
var bK,bL,bM,bN,bO,bP,l,bQ,bR,bS,bT,bU,bV,bW,bX,bY int32
var e,v int32
b=0
ak=m.G0
s=ak-16
m.G0=s
*_i32(a,uint32(l4))=b
if l0==b{v=b
goto g
}
al= *_i32(a,uint32(l0)+320)
if al==0{goto r
}
s:an= *_i32(a,uint32(l0)+276)
if an!=0{goto t
}
ap= *_i32(a,uint32(l0)+332)
if ap== -1{goto h
}
aq= *_i32(a,uint32(l0)+260)
if aq!=0{goto h
}
ar= *_i32(a,uint32(l0)+840)
if ar!=0{goto h
}
as=int32(*_u8(a,uint32(l0)+844))
if as!=1{goto u
}
h:Fn36713(m,l0,8892254,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
v=b
g:m.G0=s+16
return v
r:g=l0+884
if g!=0{goto v
}
l: *_i32(a,uint32(l0)+896)=0
goto s
v:D= *_i32(a,uint32(g))
if D!=26626304{goto w
}
F=256
w=Fn38022(m,F)
a=m.M
*_i32(a,uint32(g))=w
if w==0{goto x
}
am=0
*_u8(a,uint32(w))=uint8(am)
G=F
y: *_i32(a,uint32(g)+4)=0
*_i32(a,uint32(g)+8)=G
goto l
w:E=0
*_i32(a,uint32(g)+4)=E
*_u8(a,uint32(D))=uint8(E)
goto l
x: *_i32(a,uint32(g))=26626304
G=0
goto y
t: *_i32(a,uint32(s))=8750921
Fn36713(m,l0,8971691,s)
a=m.M
ao=m.ExcPending
if ao==0{v=b
goto g
}
a:return 0
u:au=m.G0
c=au-16
m.G0=c
av=70
H= *_i32(a,uint32(l0)+820)
I=H+5
aw=Fn36699(m,I,l0)
a=m.M
if aw!=0{goto z
}
ax= *_i32(a,uint32(l0)+812)
ay= *_i32(a,uint32(l0)+820)
*_u8(a,uint32(ax+ay))=uint8(av)
*_i32(a,uint32(l0)+828)=I
*_i32(a,uint32(l0)+824)=H+1
J=0
A:if J<0{e=b
goto b
}
az=Fn36705(m,l1,4,l0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az<0{e=b
goto b
}
aB=Fn36705(m,1,2,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB<0{e=b
goto b
}
aD=Fn36705(m,1,2,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD<0{e=b
goto b
}
aF=Fn36705(m,l7,2,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF<0{e=b
goto b
}
if 0<l7{goto B
}
C:aU=Fn36705(m,1,2,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU<0{e=b
goto b
}
aW=Fn36709(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<0{e=b
goto b
}
aY=Fn36714(m,l0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{e=b
goto b
}
o=7
D:d=0
c:if d&1!=0{goto E
}
F:t= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+804)=t
f=1
a4= *_i32(a,uint32(l0)+808)
if t<a4{goto G
}
O= -1
H:if O!=0{d=f
goto c
}
a7=Fn36704(m,c+8,4,l0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{d=f
goto c
}
p= *_i32(a,uint32(c)+8)
if p<=3{goto I
}
x=int32(*_u8(a,uint32(c)+15))
P=base.I32_extend8_s(x)
if uint32(p)<30001{goto m
}
switch x-65{case 0,3,4,13,19,21,35,51:goto m
default:}
Fn36720(m,l0,P,p)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
f:Fn36633(m,l0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
e:bX=Fn36634(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
e=bX
b:m.G0=c+16
v=e
goto g
z:J= -1
goto A
B:h=l6
K=l7
J:aH= *_i32(a,uint32(h))
aI=Fn36705(m,aH,4,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{e=b
goto b
}
n= *_i32(a,uint32(h))
if n== -1{goto n
}
aK= *_i32(a,uint32(h+4))
if aK!=0{goto K
}
aO= *_i32(a,uint32(h+8))
aP= *_i32(a,uint32(l0)+828)
aQ=Fn36699(m,aP+n,l0)
a=m.M
if aQ!=0{goto L
}
if n!=0{goto M
}
N:aT= *_i32(a,uint32(l0)+828)
*_i32(a,uint32(l0)+828)=aT+n
L=0
O:if L!=0{e=b
goto b
}
n:N=K-1
if N!=0{h=h+12
K=N
goto J
}
goto C
K:aL= *_i32(a,uint32(h+8))
aM=Fn36705(m,aL,n,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto n
}
e=b
goto b
L:L= -1
goto O
M:aR= *_i32(a,uint32(l0)+812)
aS= *_i32(a,uint32(l0)+828)
base.MemoryCopy(m,aR+aS,aO,n)
goto N
P:bQ=int32(*_u8(a,uint32(l0)+844))
if bQ==1{goto Q
}
o:bS= *_i32(a,uint32(l0)+800)
bT= *_i32(a,uint32(c)+8)
Fn36707(m,l0,bS+bT+5)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
o=l
goto D
E:a0=Fn36715(m,1,0,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{goto f
}
a2=Fn36711(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2<0{goto f
}
goto F
G: *_i32(a,uint32(l0)+804)=t+1
a5= *_i32(a,uint32(l0)+792)
a6=int32(*_u8(a,uint32(a5+t)))
*_u8(a,uint32(c+15))=uint8(a6)
O=0
goto H
I:a9=int32(*_i8(a,uint32(c)+15))
Fn36720(m,l0,a9,p)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto f
m:y=p-4
*_i32(a,uint32(c)+8)=y
bb= *_i32(a,uint32(l0)+808)
Q= *_i32(a,uint32(l0)+804)
if bb-Q<y{goto R
}
switch x-65{case 0:goto S
default:case 4:goto T
case 13:goto U
case 18:goto V
case 21:goto W
case 25:goto X
}
*_i32(a,uint32(c))=P
Fn36713(m,l0,8432760,c)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn36633(m,l0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM= *_i32(a,uint32(c)+8)
bN= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+800)=bM+bN+5
goto e
R:R=Q+y
S=0
z= *_i32(a,uint32(l0)+796)
if uint32(R)<=uint32(z){A=S
goto i
}
q= *_i32(a,uint32(l0)+800)
r=R-q
T= *_i32(a,uint32(l0)+808)
if q<T{goto Y
}
*_i64(a,uint32(l0)+804)=0
Z: *_i32(a,uint32(l0)+800)=0
aa:if uint32(r)<=uint32(z){A=S
goto i
}
X=z
ab:i=X<<1
if 0<i{goto ac
}
ad:if uint32(i)<uint32(r){goto j
}
if i<=0{goto j
}
be= *_i32(a,uint32(l0)+792)
Y=Fn38025(m,be,i)
a=m.M
if Y==0{goto j
}
*_i32(a,uint32(l0)+796)=i
*_i32(a,uint32(l0)+792)=Y
B=0
p:if B==0{d=f
goto c
}
Fn36725(m,l0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto f
i:B=A
goto p
Y:if q<=0{goto aa
}
U=T-q
if U!=0{goto ae
}
af:bc= *_i32(a,uint32(l0)+808)
W= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+808)=bc-W
bd= *_i32(a,uint32(l0)+804)
*_i32(a,uint32(l0)+804)=bd-W
goto Z
ae:V= *_i32(a,uint32(l0)+792)
base.MemoryCopy(m,V,q+V,U)
goto af
ac:if uint32(i)<uint32(r){X=i
goto ab
}
goto ad
j:bf= *_i32(a,uint32(l0)+796)
Z=bf
ag:j=Z- -8192
if 0<j{goto ah
}
ai:if uint32(j)<uint32(r){goto k
}
if j<=0{goto k
}
bg= *_i32(a,uint32(l0)+792)
aa=Fn38025(m,bg,j)
a=m.M
if aa==0{goto k
}
*_i32(a,uint32(l0)+796)=j
*_i32(a,uint32(l0)+792)=aa
B=0
goto p
ah:if uint32(j)<uint32(r){Z=j
goto ag
}
goto ai
k:Fn36746(m,l0+884,9743031)
a=m.M
A= -1
goto i
d:goto P
S:bO=Fn36721(m,l0)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{d=f
goto c
}
l=o
goto d
V:bI=Fn36723(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{d=f
goto c
}
l=o
goto d
X:bv=m.G0
u=bv-16
m.G0=u
ad= -1
C= *_i32(a,uint32(l0)+804)
bw= *_i32(a,uint32(l0)+808)
if C<bw{goto aj
}
ae=ad
ak:if ae==0{goto al
}
ah=ad
am:m.G0=u+16
if ah!=0{d=f
goto c
}
bB= *_i32(a,uint32(l0)+800)
bC= *_i32(a,uint32(c)+8)
Fn36707(m,l0,bB+bC+5)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+840)
if bE!=0{goto e
}
bF=int32(*_u8(a,uint32(l0)+844))
if bF!=0{goto e
}
if o!=1{goto an
}
ai=Fn36625(m,l0,1)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(l0)+840)=ai
if ai!=0{goto e
}
aj=8402340
ao:Fn36713(m,l0,aj,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto f
U:bt=Fn36722(m,l0,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{d=f
goto c
}
l=o
goto d
T:br=Fn36722(m,l0,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{d=f
goto c
}
l=7
goto d
W:bi=Fn36704(m,l4,4,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{d=f
goto c
}
k= *_i32(a,uint32(l4))
if k== -1{goto ap
}
if l5!=0{goto aq
}
if l3== -1{goto q
}
if k<=l3{goto q
}
Fn36713(m,l0,9146095,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Fn36725(m,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto e
ap:l=1
goto d
aq:bk=Fn36704(m,l2,k,l0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{d=f
goto c
}
l=1
goto d
q:bo= *_i32(a,uint32(l0)+808)
ab= *_i32(a,uint32(l0)+804)
if uint32(k)<=uint32(bo-ab){goto ar
}
ac= -1
as:if ac!=0{d=f
goto c
}
l=1
goto d
ar:if k!=0{goto at
}
au:bq= *_i32(a,uint32(l0)+804)
*_i32(a,uint32(l0)+804)=bq+k
ac=0
goto as
at:bp= *_i32(a,uint32(l0)+792)
base.MemoryCopy(m,l2,bp+ab,k)
goto au
aj: *_i32(a,uint32(l0)+804)=C+1
bx= *_i32(a,uint32(l0)+792)
by=int32(*_u8(a,uint32(bx+C)))
*_u8(a,uint32(u+15))=uint8(by)
ae=0
goto ak
al:bz=int32(*_u8(a,uint32(u)+15))
af=(bz-69)&255
if uint32(af)<=15{goto av
}
ag=4
aw: *_i32(a,uint32(l0)+264)=ag
ah=0
goto am
av:bA=int32(*_u8(a,uint32(af)+uint32(_consts[240])))
ag=bA
goto aw
an:aj=8496466
goto ao
Q:bR= *_i32(a,uint32(l0)+256)
if bR==1{goto e
}
goto o
goto o
}
func Fn37055(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var H,I,aG,aH,c,e,J,K,L,r,g,aI,N,s,O,t int32
var u,P,b,aJ,v,j,Q,w,R,d,f,S,k,l,n,T int32
var x,U,y,V,W,X,Y,Z,o,aa,ab,z,A,ac,h,aK int32
var p,aL,B,ad,aM,aN,ae,af,aO,aP,ag,ah,aQ,aR,ai,aj int32
var C,D,ak,i,aS,q,aT,E,al,aU,aV,am,an,aW,aX,ao int32
var ap,aY,aZ,aq,ar,F,as,G,at,au,av,aw,ax,ay,a0,az int32
var aA,aB,a1,a2,aC,aD,aE,a3,a4,aF,a5,a6 int64
H=0
if 1073741824<=uint64(base.I64_extend_i32_u(l7)*base.I64_extend_i32_u(l6)){goto c
}
if 4294967296<=uint64(l5){goto d
}
aA=2
if base.B2i32(uint64(base.I64_popcnt(l5))<uint64(aA))&base.B2i32(uint64(aA)<=uint64(l5))==0{goto e
}
if l7!=0{goto f
}
I=0
g:if I==0{goto h
}
aG=base.I32_div_u_s(int32(33554431),l7)
if 16777215<uint32(l6){goto a
}
if uint32(aG)<uint32(l6){goto a
}
aH=base.I32_div_u_s(int32(33554431),l6)
if uint64(l5)<=uint64(base.I64_extend_i32_u(aH)){goto i
}
a: *(*int32)(unsafe.Add(a,_consts[241]))=48
return-1
c: *(*int32)(unsafe.Add(a,_consts[241]))=22
return-1
d: *(*int32)(unsafe.Add(a,_consts[241]))=22
return-1
e: *(*int32)(unsafe.Add(a,_consts[241]))=28
return-1
f:I=l6
goto g
h: *(*int32)(unsafe.Add(a,_consts[241]))=28
return-1
i:c=l6<<7
e=c*l7
J=base.I32_wrap_i64(l5)
K=c*J
L=e+K
if uint32(L)<uint32(e){goto j
}
r=l6<<8
g=L+r- -64
if uint32(g)<=uint32(r){goto k
}
aI= *_i32(a,uint32(l0+8))
if uint32(aI)<uint32(g){goto l
}
m:b= *_i32(a,uint32(l0+4))
Fn37054(m,l1,l2,l3,l4,b,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
v=7
j=l7<<(uint(v)%32)
Q=j+J<<(uint(v)%32)
w=l6*Q
R=128
d=b+e+K
f=d+l6<<(uint(v)%32)
S= -64
aB=l5-1
k=l6<<5
l=r+d
n=H
T=H
n:x=w
U=k
y=n
o:V=x+b
W=y+b
a1= *_i64(a,uint32(W))
*_i64(a,uint32(V))=a1
X=8
a2= *_i64(a,uint32(W+X))
*_i64(a,uint32(V+X))=a2
Y=16
Z=U-4
if Z!=0{x=x+Y
U=Z
y=y+Y
goto o
}
o=b
aC=0
p:aa=0
ab=base.B2i32(c==aa)
if ab==aa{goto q
}
r:Fn37056(m,d,f,l,l6)
a=m.M
if ab==0{goto s
}
t:Fn37056(m,f,d,l,l6)
a=m.M
aD=aC+2
if uint64(aD)<uint64(l5){o=o+l6<<8
aC=aD
goto p
}
aE=0
u:a3= *_i64(a,uint32(d+c+S))
z=l6*(j+base.I32_wrap_i64(a3&aB)<<7)
A=w
ac=k
v:h=b+A
aK= *_i32(a,uint32(h))
p=z+b
aL= *_i32(a,uint32(p))
*_i32(a,uint32(h))=aK^aL
B=4
ad=h+B
aM= *_i32(a,uint32(ad))
aN= *_i32(a,uint32(p+B))
*_i32(a,uint32(ad))=aM^aN
ae=8
af=h+ae
aO= *_i32(a,uint32(af))
aP= *_i32(a,uint32(p+ae))
*_i32(a,uint32(af))=aO^aP
ag=12
ah=h+ag
aQ= *_i32(a,uint32(ah))
aR= *_i32(a,uint32(p+ag))
*_i32(a,uint32(ah))=aQ^aR
ai=16
aj=ac-B
if aj!=0{z=z+ai
A=A+ai
ac=aj
goto v
}
Fn37056(m,d,f,l,l6)
a=m.M
a4= *_i64(a,uint32(f+c+S))
C=l6*(j+base.I32_wrap_i64(a4&aB)<<7)
D=l6*(Q+R)
ak=k
w:i=b+D
aS= *_i32(a,uint32(i))
q=C+b
aT= *_i32(a,uint32(q))
*_i32(a,uint32(i))=aS^aT
E=4
al=i+E
aU= *_i32(a,uint32(al))
aV= *_i32(a,uint32(q+E))
*_i32(a,uint32(al))=aU^aV
am=8
an=i+am
aW= *_i32(a,uint32(an))
aX= *_i32(a,uint32(q+am))
*_i32(a,uint32(an))=aW^aX
ao=12
ap=i+ao
aY= *_i32(a,uint32(ap))
aZ= *_i32(a,uint32(q+ao))
*_i32(a,uint32(ap))=aY^aZ
aq=16
ar=ak-E
if ar!=0{C=C+aq
D=D+aq
ak=ar
goto w
}
Fn37056(m,f,d,l,l6)
a=m.M
aF=aE+2
if uint64(aF)<uint64(l5){aE=aF
goto u
}
F=w
as=k
G=n
x:at=G+b
au=F+b
a5= *_i64(a,uint32(au))
*_i64(a,uint32(at))=a5
av=8
a6= *_i64(a,uint32(au+av))
*_i64(a,uint32(at+av))=a6
aw=16
ax=as-4
if ax!=0{F=F+aw
as=ax
G=G+aw
goto x
}
ay=T+1
if ay!=l7{n=c+n
T=ay
goto n
}
Fn37054(m,l1,l2,b,e,l8,l9)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
az=0
y:return az
j: *(*int32)(unsafe.Add(a,_consts[241]))=48
return-1
k: *(*int32)(unsafe.Add(a,_consts[241]))=48
return-1
l:N= *_i32(a,uint32(l0))
if N!=0{goto z
}
A: *_i64(a,uint32(l0))=0
*_i32(a,uint32(l0+8))=0
if 4294967233<=uint32(g){goto B
}
s=Fn38022(m,g+63)
a=m.M
if s!=0{goto C
}
D:O=0
t=O
u=O
E: *_i32(a,uint32(l0))=t
if t!=0{goto F
}
P=0
G: *_i32(a,uint32(l0+8))=P
*_i32(a,uint32(l0+4))=u
if u==0{az= -1
goto y
}
goto m
z:Fn38023(m,N)
a=m.M
goto A
C:t=s
u=(s+63)& -64
goto E
B: *(*int32)(unsafe.Add(a,_consts[241]))=48
goto D
F:P=g
goto G
b:return 0
q:base.MemoryCopy(m,o+e,d,c)
goto r
s:base.MemoryCopy(m,o+l6*(j+R),f,c)
goto t
}
func Fn37231(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aF,aG,aH,T,aI,aJ,u,aK,b,c,U,aL,aM,aN,v,aO int32
var aP,aQ,aR,e,aS,V,i,f,aT,W,aU,aV,aW,aX,X,w int32
var aY,aZ,a0,a1,a2,l,Y,x,y,Z,a3,aa,n,a4,a5,a6 int32
var a7,a8,z,ab,A,B,ac,a9,ad,o,ba,bb,ae,bc,bd,C int32
var af,D,E,ag,be,ah,p,ai,aj,d,g,bf,bg,ak,bh,F int32
var G,H,I,al,bi,am,j,J,K,L,N,O,P,an,bj,ao int32
var k,ap,h,bk,bl,bm,bn,Q,q,aq,ar,R,as,at,bo,r int32
var bp,au,bq,av,br,bs,bt,aw,bu,bv,bw,ax,bx,by,ay,bz int32
var bA,s,az,t,aA,aB,bB,bC,aC,bD,bE,S,aD,aE,bF,bG int32
var bH int32
var bI,bJ int64
var bK float64
_=bu
aF=m.G0
aG=m.G4
if aF-aG<65536{goto q
}
aH=m.G0
m.G0=aH-32
if l3==0{goto r
}
if l0==0{goto f
}
if l1==0{goto f
}
if l2==0{goto f
}
*_i32(a,uint32(l3)+156)=l2
aJ= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(l3)+152)=aJ
u= *_i32(a,uint32(l0)+88)
bI= *_i64(a,uint32(u)+56)
bJ= *_i64(a,uint32(l3)+172)
*_i64(a,uint32(u)+56)=bJ
aK=m.G0
b=aK-20496
m.G0=b
c=l3+116
U= *_i32(a,uint32(c)+16)
if U!=0{goto s
}
aM= *_i32(a,uint32(c)+20)
if aM==0{goto b
}
aN= *_i32(a,uint32(c)+40)
v=Fn37138(m,l0,aN,8526443,8772801)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if v==0{goto b
}
Fn37202(m,v,b+8196)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[242]))
m.T0[aQ].(func(*base.Module,int32))(m,v)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
t:e=Fn15087(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if e!=0{goto u
}
v:ax= *_i32(a,uint32(b)+uint32(_consts[243]))
if ax!=0{goto w
}
x:ay= *_i32(a,uint32(b)+uint32(_consts[244]))
if ay!=0{goto y
}
z:s= *_i32(a,uint32(b)+uint32(_consts[245]))
if s<=0{goto b
}
az=0
if s!=1{goto A
}
aD=az
B:aE= *_i32(a,uint32(b+8200+aD*12))
if aE==0{goto b
}
bF= *(*int32)(unsafe.Add(a,_consts[242]))
m.T0[bF].(func(*base.Module,int32))(m,aE)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
b:m.G0=b+20496
*_i64(a,uint32(u)+56)=bI
f:bH=m.G0
m.G0=bH+32
return
q:base.Wasm_trap_unreachable()
for{}
r:T=0
Fn37099(m,l0,T,l2,9767744,T)
a=m.M
aI=m.ExcPending
if aI==0{goto f
}
a:return
s:Fn37202(m,U,b+8196)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto t
u:V= *_i32(a,uint32(c)+12)
if V!=0{goto C
}
l= *_i32(a,uint32(c))
if l==0{goto c
}
Y=8947902
if l==Y{goto D
}
if l==0{goto E
}
x=l
y=Y
F:Z=int32(*_u8(a,uint32(x)))
a3=int32(*_u8(a,uint32(y)))
if Z!=a3{goto G
}
aa=1
if Z!=0{x=x+aa
y=y+aa
goto F
}
n=1
i:if n!=0{goto H
}
z= *_i32(a,uint32(c))
ab=8941983
if z==ab{goto I
}
if z==0{goto J
}
A=z
B=ab
K:ac=int32(*_u8(a,uint32(A)))
a9=int32(*_u8(a,uint32(B)))
if ac!=a9{goto L
}
ad=1
if ac!=0{A=A+ad
B=B+ad
goto K
}
o=1
j:if o!=0{goto M
}
C= *_i32(a,uint32(c))
af=8406301
if C==af{goto N
}
if C==0{goto O
}
D=C
E=af
P:ag=int32(*_u8(a,uint32(D)))
be=int32(*_u8(a,uint32(E)))
if ag!=be{goto Q
}
ah=1
if ag!=0{D=D+ah
E=E+ah
goto P
}
p=1
k:if p==0{goto d
}
ai= *_i32(a,uint32(c)+44)
aj= *_i32(a,uint32(c)+48)
if l1==0{goto R
}
d=l1
g=0
S:if ai!=0{goto T
}
ak= *_i32(a,uint32(d)+4)
bh= *_i32(a,uint32(l1)+4)
if ak!=bh{h=g
goto e
}
if ak==18{goto l
}
F= *_i32(a,uint32(d)+8)
G= *_i32(a,uint32(l1)+8)
if F==G{goto U
}
if F==0{goto V
}
if G==0{goto W
}
H=F
I=G
X:al=int32(*_u8(a,uint32(H)))
bi=int32(*_u8(a,uint32(I)))
if al!=bi{goto Y
}
am=1
if al!=0{H=H+am
I=I+am
goto X
}
j=1
g:if j==0{h=g
goto e
}
J= *_i32(a,uint32(d)+36)
K= *_i32(a,uint32(l1)+36)
if J==K{goto l
}
if J==0{h=g
goto e
}
if K==0{h=g
goto e
}
L= *_i32(a,uint32(J)+8)
N= *_i32(a,uint32(K)+8)
if L==N{goto Z
}
if L==0{goto aa
}
if N==0{goto ab
}
O=L
P=N
ac:an=int32(*_u8(a,uint32(O)))
bj=int32(*_u8(a,uint32(P)))
if an!=bj{goto ad
}
ao=1
if an!=0{O=O+ao
P=P+ao
goto ac
}
k=1
h:ap=k
ae:if ap==0{h=g
goto e
}
l:h=g+1
e:if aj!=0{goto af
}
ag:bm= *_i32(a,uint32(d)+4)
switch bm-2{case 0:at=d
goto m
default:case 7,11:goto n
case 16:goto ah
}
Q=d
ai:q= *_i32(a,uint32(Q)+28)
if q==0{at=Q
goto m
}
aq= *_i32(a,uint32(q)+4)
if int32(1)<<(uint(aq)%32)&1589248!=0{goto aj
}
ar=0
ak:if ar!=0{Q=q
goto ai
}
R=q
al:as= *_i32(a,uint32(R)+16)
if as!=0{R=as
goto al
}
r=R
o:if r!=0{d=r
g=h
goto S
}
n: *_f64(a,uint32(b))=base.F64_convert_i32_s(h)
am:Fn37203(m,c,b,1,b+8196,e)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
d:au= *_i32(a,uint32(c)+44)
if au!=0{goto an
}
ao:av= *_i32(a,uint32(c)+48)
if av==0{goto c
}
Fn37124(m,l0,av)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
c:bs= *_i32(a,uint32(l0)+84)
if e==0{goto ap
}
bt= *_i32(a,uint32(e))
aw=bt
aq:bu=Fn37238(m,l0,bs,aw,0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn15092(m,e)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto v
C:i= *_i32(a,uint32(l0)+88)
f=Fn15087(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if f==0{goto c
}
W= *_i32(a,uint32(i)+4)
Fn15094(m,f,9560510)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn15094(m,f,V)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn15094(m,f,9560404)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(i)+4)=l1
if f==0{goto ar
}
aX= *_i32(a,uint32(f))
X=aX
as:w=Fn16251(m,X,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if w==0{goto at
}
bK= *_f64(a,uint32(w)+16)
*_f64(a,uint32(b))=bK
Fn16142(m,w)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn15092(m,f)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(i)+4)=W
Fn37203(m,c,b,1,b+8196,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto c
ar:X=0
goto as
at:Fn15092(m,f)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(i)+4)=W
goto c
D:n=1
goto i
E:n=0
goto i
G:n=0
goto i
H:a4= *_i32(a,uint32(c)+44)
a5= *_i32(a,uint32(c)+48)
a6=Fn37204(m,l0,l1,a4,a5,b,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6!=1{goto d
}
Fn37203(m,c,b,1,b+8196,e)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto d
I:o=1
goto j
J:o=0
goto j
L:o=0
goto j
M:ba= *_i32(a,uint32(c)+44)
bb= *_i32(a,uint32(c)+48)
ae=Fn37204(m,l0,l1,ba,bb,b,1024)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if ae<=0{goto d
}
Fn37203(m,c,b,ae,b+8196,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto d
N:p=1
goto k
O:p=0
goto k
Q:p=0
goto k
R: *_f64(a,uint32(b))=float64(0)
goto am
T:bf=Fn37121(m,l0,d,ai)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ap=bf
goto ae
U:j=1
goto g
V:j=0
goto g
W:j=0
goto g
Y:j=0
goto g
Z:k=1
goto h
aa:k=0
goto h
ab:k=0
goto h
ad:k=0
goto h
af:bk=Fn37121(m,l0,d,aj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk!=0{goto n
}
goto ag
m:bo= *_i32(a,uint32(at)+20)
r=bo
goto o
ah:bn= *_i32(a,uint32(d))
r=bn
goto o
aj:ar=base.B2i32(uint32(aq)<=20)
goto ak
an:Fn37124(m,l0,au)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto ao
ap:aw=0
goto aq
w:bx= *(*int32)(unsafe.Add(a,_consts[242]))
m.T0[bx].(func(*base.Module,int32))(m,ax)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto x
y:bz= *(*int32)(unsafe.Add(a,_consts[242]))
m.T0[bz].(func(*base.Module,int32))(m,ay)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto z
A:t=b+8212
aA=az
au:aB= *_i32(a,uint32(t-12))
if aB!=0{goto av
}
aw:aC= *_i32(a,uint32(t))
if aC!=0{goto ax
}
p:S=aA+2
if s&2147483646!=S{t=t+24
aA=S
goto au
}
if s&1==0{goto b
}
aD=S
goto B
av:bB= *(*int32)(unsafe.Add(a,_consts[242]))
m.T0[bB].(func(*base.Module,int32))(m,aB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto aw
ax:bD= *(*int32)(unsafe.Add(a,_consts[242]))
m.T0[bD].(func(*base.Module,int32))(m,aC)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto p
goto p
}
func Fn37418(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var a6,D,a7,al,am,an,ao,a8,ap,aq,E,a9,ar,ba,bb,bc int32
var bd,as,at,au,av,aw,ax,ay,be,F,G,bf,H,I,bg,g int32
var J,bh,bi,bj,bk,bl,bm,K,t,c,h,bn,bo,bp,L,N int32
var O,P,Q,p,i,R,bq,br,j,bs,e,az,S,T,u,aA int32
var v,aB,bt,U,aC,q,aD,w,bu,V,r,bv,aE,x,W,y int32
var f,s,k,aF,aG,aH,z,bw,aI,aJ,X,aK,bx,Y,aL,aM int32
var Z,aN,aO,aa,aP,aQ,ab,by,bz,A,aR,ac,ad,aS,b,l int32
var bA,bB,aT,bC,aU,ae,aV,af,ag int32
var aW,aX,aY,aZ,a0,B,a1,ah,ai,a2,C,bD,a3,aj,a4,a5 int64
var ak,d,bE,bF,bG,n,o int64
a6=int32(*_u8(a,uint32(l0)+24))
if a6&2!=0{goto o
}
aW= *_i64(a,uint32(l0)+48)
if l1!= -1{d=l1
goto c
}
if l4&8192!=0{goto p
}
q:aY= *_i64(a,uint32(l0)+48)
aZ=aY+1
a0= *_i64(a,uint32(l0)+56)
if uint64(a0)<=uint64(aZ){goto r
}
aj=aY
a4=aZ
s: *_i64(a,uint32(l0)+48)=a4
a9= *_i32(a,uint32(l0)+64)
ar=a9+base.I32_wrap_i64(aj)<<4
a5=0
*_i64(a,uint32(ar)+5)=a5
*_i64(a,uint32(ar))=a5
ak=aj
t:if 0<=ak{d=ak
goto c
}
return-1
o:D=l0+8
if D!=0{goto u
}
v:return-1
u: *_i32(a,uint32(D)+4)=0
*_i32(a,uint32(D))=25
goto v
c:if l2==0{goto f
}
ba=Fn37450(m,l0,d,l2,l4)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto f
}
bE= *_i64(a,uint32(l0)+48)
if aW==bE{goto w
}
bc= *_i32(a,uint32(l0)+64)
Fn37392(m,bc+base.I32_wrap_i64(d)<<4)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i64(a,uint32(l0)+48)=aW
return-1
p:aX=Fn37440(m,l0,l2,l4,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if aX!= -1{d=aX
goto c
}
goto q
a:return 0
r:al=l0- -64
am=l0+56
B=16
a1=a0<<1
if uint64(a1)<=uint64(B){goto x
}
ah=a1
y:if 1024<=uint64(ah){goto z
}
ai=ah
A:an=l0+8
if ai!=0{goto B
}
C:E=1
g:if E==0{ak= -1
goto t
}
a3= *_i64(a,uint32(l0)+48)
aj=a3
a4=a3+1
goto s
x:ah=B
goto y
z:ai=1024
goto A
B:a2= *_i64(a,uint32(am))
C=a2+ai
if uint64(a2)<=uint64(C){goto D
}
E:ao=0
Fn37398(m,an,14,ao)
a=m.M
E=ao
goto g
F:a8= *_i32(a,uint32(al))
ap=Fn38025(m,a8,base.I32_wrap_i64(B*C))
a=m.M
if ap==0{goto G
}
*_i64(a,uint32(am))=C
*_i32(a,uint32(al))=ap
goto C
D:bD=base.I64_div_u_s(int64(4294967295),B)
if uint64(C)<=uint64(bD){goto F
}
goto E
G:aq=0
Fn37398(m,an,14,aq)
a=m.M
E=aq
goto g
f:as= -1
at=18
bF= *_i64(a,uint32(l0)+48)
if uint64(bF)<=uint64(d){F=at
goto h
}
au=base.I32_wrap_i64(d)
av= *_i32(a,uint32(l0)+64)
aw= *_i32(a,uint32(av+au<<4)+4)
if aw!=0{G=aw
goto i
}
ax=av+au<<4
ay= *_i32(a,uint32(ax))
if ay==0{F=at
goto h
}
be=int32(*_u8(a,uint32(ax)+12))
if be&1==0{G=ay
goto i
}
F=23
h:Fn37398(m,l0+8,F,0)
a=m.M
G=0
i:if G==0{aa=as
goto j
}
bf=int32(*_u8(a,uint32(l0)+24))
if bf&2!=0{goto H
}
bG= *_i64(a,uint32(l0)+48)
if uint64(bG)<=uint64(d){goto I
}
bg= *_i32(a,uint32(l0)+64)
g=bg+base.I32_wrap_i64(d)<<4
J= *_i32(a,uint32(g)+4)
if J!=0{goto J
}
K:bi= *_i32(a,uint32(g))
if bi!=0{goto L
}
K=J
t=0
M:if K==0{goto N
}
L=K
N=t
O:if N==0{w=L
goto d
}
O= *_i32(a,uint32(N)+52)
if O==0{w=L
goto d
}
P=l0+8
Q=0
if O==Q{q=Q
goto e
}
p=Q
i=O
R=0
P:bq= *_i32(a,uint32(i)+4)
br= *_i32(a,uint32(i)+12)
j=int32(*_u16(a,uint32(i)+10))
bs=int32(*_u16(a,uint32(i)+8))
e=Fn38022(m,16)
a=m.M
if e!=0{goto Q
}
R:if P!=0{goto S
}
T:aA=0
if p==aA{q=aA
goto e
}
v=p
U:aB= *_i32(a,uint32(v))
bt= *_i32(a,uint32(v)+12)
Fn38023(m,bt)
a=m.M
Fn38023(m,v)
a=m.M
if aB!=0{v=aB
goto U
}
q=0
e:aD= *_i32(a,uint32(g)+4)
*_i32(a,uint32(aD)+52)=q
if q!=0{w=aD
goto d
}
r= -1
b:if r<0{aa=as
goto j
}
bv= *_i32(a,uint32(l0)+64)
aE= *_i32(a,uint32(bv+base.I32_wrap_i64(d)<<4)+4)
x=0
W= *_i32(a,uint32(aE)+52)
if W==x{aO=x
goto V
}
y=W
f=W
s=x
k=x
W:aF= *_i32(a,uint32(f)+4)
if aF&768!=0{goto X
}
aI=k
Y:aJ=y
X=f
aK=aI
Z:bx= *_i32(a,uint32(X))
Y=aJ
aL=X
aM=aK
Z=bx
aa:if Z!=0{y=Y
f=Z
s=aL
k=aM
goto W
}
aN=Y
ab:aO=aN
V: *_i32(a,uint32(aE)+52)=aO
aa=0
j:aP=aa
ac:if aP<0{goto ad
}
aQ=base.I32_wrap_i64(d)
ab=aQ<<4
by= *_i32(a,uint32(l0)+64)
Fn37524(m,ab+by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
A= *_i32(a,uint32(l0)+64)
aR=A+ab
ac= *_i32(a,uint32(aR))
if ac==0{af=A
goto k
}
ad= *_i32(a,uint32(aR)+4)
if ad!=0{goto ae
}
b=Fn38022(m,104)
a=m.M
if b!=0{goto af
}
ag:aT= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(aT+aQ<<4)+4)=b
if b==0{goto ah
}
bC= *_i32(a,uint32(b))
aU=bC
ae=b
aV=aT
ai: *_i32(a,uint32(ae)+16)= -2
*_i32(a,uint32(ae))=aU|1
af=aV
k: *_i32(a,uint32(ab+af)+8)=l3
return d
w:return-1
H:H=l0+8
if H!=0{goto aj
}
ak:aP= -1
goto ac
aj: *_i32(a,uint32(H)+4)=0
*_i32(a,uint32(H))=25
goto ak
I:I=l0+8
if I!=0{goto al
}
am:r= -1
goto b
al: *_i32(a,uint32(I)+4)=0
*_i32(a,uint32(I))=18
goto am
an:V=l0+8
if V!=0{goto ao
}
ap:r= -1
goto b
l:r=0
goto b
J:bh=int32(*_u8(a,uint32(J)))
if bh&8!=0{goto l
}
goto K
L:bj=Fn37411(m,l0,d)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj<0{r= -1
goto b
}
bl= *_i32(a,uint32(g)+4)
bm= *_i32(a,uint32(g))
K=bl
t=bm
goto M
N:c=Fn38022(m,104)
a=m.M
if c!=0{goto aq
}
ar: *_i32(a,uint32(g)+4)=c
if c==0{goto an
}
bp= *_i32(a,uint32(g))
L=c
N=bp
goto O
aq:if t!=0{goto as
}
n=0
*_i64(a,uint32(c)+32)=n
*_i64(a,uint32(c)+20)=n
*_i32(a,uint32(c)+16)= -1
h=0
*_u16(a,uint32(c)+12)=uint16(h)
*_i32(a,uint32(c)+8)=656191
bn=1
*_u16(a,uint32(c)+6)=uint16(bn)
*_u8(a,uint32(c)+4)=uint8(h)
*_i64(a,uint32(c)+40)=n
*_i64(a,uint32(c)+48)=n
*_i64(a,uint32(c)+56)=n
*_u16(a,uint32(c)+64)=uint16(h)
*_i32(a,uint32(c)+88)=h
*_u16(a,uint32(c)+84)=uint16(h)
*_i32(a,uint32(c)+80)=h
*_i64(a,uint32(c)+72)=n
*_i32(a,uint32(c)+68)= -2118778880
at:bo=1
*_u8(a,uint32(c)+5)=uint8(bo)
*_i32(a,uint32(c))=0
goto ar
as:base.MemoryCopy(m,c,t,int32(104))
goto at
d:bu= *_i32(a,uint32(w))
*_i32(a,uint32(w))=bu|8
goto l
au:q=U
goto e
m:if R!=0{goto av
}
aw:if p!=0{goto ax
}
U=e
ay:aC= *_i32(a,uint32(i))
if aC!=0{p=U
i=aC
R=e
goto P
}
goto au
az: *_i32(a,uint32(e)+12)=0
goto m
Q: *_u16(a,uint32(e)+10)=uint16(j)
*_u16(a,uint32(e)+8)=uint16(bs)
*_i32(a,uint32(e)+4)=bq
az=0
*_i32(a,uint32(e))=az
if j==az{goto az
}
if j==0{goto aA
}
S=Fn38022(m,j)
a=m.M
if S==0{goto aB
}
if j!=0{goto aC
}
aD:u=S
n: *_i32(a,uint32(e)+12)=u
if u!=0{goto m
}
Fn38023(m,e)
a=m.M
goto R
aA:u=0
goto n
aB:T=0
Fn37398(m,T,14,T)
a=m.M
u=T
goto n
aC:base.MemoryCopy(m,S,br,j)
goto aD
S: *_i32(a,uint32(P)+4)=0
*_i32(a,uint32(P))=14
goto T
av: *_i32(a,uint32(R))=e
goto aw
ax:U=p
goto ay
ao: *_i32(a,uint32(V)+4)=0
*_i32(a,uint32(V))=14
goto ap
aE:if s!=0{aJ=z
X=s
aK=k
goto Z
}
Y=z
aL=0
aM=k
Z=z
goto aa
X:aG=aF& -769
*_i32(a,uint32(f)+4)=aG
if aG&768==0{goto aF
}
if 65535<=k{aN=y
goto ab
}
aI=k+1
goto Y
aF:aH= *_i32(a,uint32(f))
if s==0{goto aG
}
*_i32(a,uint32(s))=aH
z=y
aH: *_i32(a,uint32(f))=0
bw= *_i32(a,uint32(f)+12)
Fn38023(m,bw)
a=m.M
Fn38023(m,f)
a=m.M
goto aE
aG:z=aH
goto aH
ad:return-1
ah:ag=l0+8
if ag!=0{goto aI
}
aJ:return-1
ae:aS= *_i32(a,uint32(ad))
if aS&1==0{aU=aS
ae=ad
aV=A
goto ai
}
af=A
goto k
af:if ac!=0{goto aK
}
o=0
*_i64(a,uint32(b)+32)=o
*_i64(a,uint32(b)+20)=o
*_i32(a,uint32(b)+16)= -1
l=0
*_u16(a,uint32(b)+12)=uint16(l)
*_i32(a,uint32(b)+8)=656191
bA=1
*_u16(a,uint32(b)+6)=uint16(bA)
*_u8(a,uint32(b)+4)=uint8(l)
*_i64(a,uint32(b)+40)=o
*_i64(a,uint32(b)+48)=o
*_i64(a,uint32(b)+56)=o
*_u16(a,uint32(b)+64)=uint16(l)
*_i32(a,uint32(b)+88)=l
*_u16(a,uint32(b)+84)=uint16(l)
*_i32(a,uint32(b)+80)=l
*_i64(a,uint32(b)+72)=o
*_i32(a,uint32(b)+68)= -2118778880
aL:bB=1
*_u8(a,uint32(b)+5)=uint8(bB)
*_i32(a,uint32(b))=0
goto ag
aK:base.MemoryCopy(m,b,ac,int32(104))
goto aL
aI: *_i32(a,uint32(ag)+4)=0
*_i32(a,uint32(ag))=14
goto aJ
}
func Fn37724(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var f,F,G,bh,bi,ap,r,s,aq,ar,t,H,I,bj,J,k int64
var as,bk,bl,o,p,u,g,at,au,av,aw,K,bm,bn,ax,v int64
var w,ay,az,x,L,N,bo,O,P,aA,aB,bp,aC,aD,bq,Q int64
var aE,aF,br,b int64
var bs,h,bt,l,aG,aH,y,bu,bv,R,aI,bw,bx,z,aJ,by int32
var S,T,aK,aL,i,aM,bz,A,U,bA,bB,aN,e,bC,aO,bD int32
var aP,aQ,aR,V,aS,W,bE,aT,B,bF,bG,n,bH,bI,q,aU int32
var bJ,bK,aV,c,aW,X,C,aX,bL,Y,bM,Z,bN,aa,bO,ab int32
var bP,ac,bQ,ad,bR,ae,bS,bT,aY,bU,bV,bW,af,aZ,bX,bY int32
var bZ,b0,b1,b2,b3,a0,ag,b4,b5,D,b6,b7,ah,b8,b9,ai int32
var aj,a1,a2,j,a3,ca,ak,d,al,cb,a4,cc,a5,a6,a7,am int32
var a8,a9,an,cd,ba,ce,bb,ao,bc,bd,cf,cg,be,bf,ch,bg int32
var ci,E,cj,ck,cl,cm,cn int32
f=0
bs=m.G0
h=bs-32
m.G0=h
switch l4{case 0:goto n
case 1:goto o
case 2:b=f
goto a
case 3:goto p
case 4:goto q
case 5:goto r
default:case 14:goto s
case 19:goto t
}
br=Fn37489(m,l0,l2,l3,l4)
a=m.M
cn=m.ExcPending
if cn!=0{goto b
}
b=br
a:m.G0=h+32
return b
r:if l1==0{b=f
goto a
}
be= *_i32(a,uint32(l1))
bf=Fn37997(m,be)
a=m.M
if bf!=0{goto u
}
v:ch= *_i32(a,uint32(l1))
Fn38023(m,ch)
a=m.M
bg=l1+40
ci= *_i32(a,uint32(bg)+8)
Fn38023(m,ci)
a=m.M
*_i32(a,uint32(bg)+8)=0
E= *_i32(a,uint32(l1)+28)
if E!=0{goto w
}
x:cl= *_i32(a,uint32(l1)+32)
Fn37720(m,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto b
}
Fn38023(m,l1)
a=m.M
b=f
goto a
q:bd=l1+40
if 8<=uint64(l3){goto y
}
aF= -1
z:b=aF
goto a
s: *_i32(a,uint32(h+24))= -1
ba=16
*_i64(a,uint32(h+ba))=81604378629
*_i64(a,uint32(h)+8)=17179869187
*_i64(a,uint32(h))=8589934593
ce=m.G0
bb=ce-ba
*_i32(a,uint32(bb)+12)=h
ao=h
Q=int64(1)<<(uint(base.I64_extend_i32_u(int32(0)))%64)
A:bc=ao+4
*_i32(a,uint32(bb)+12)=bc
aE=int64(*_i32(a,uint32(ao)))
if 0<=aE{ao=bc
Q=Q|int64(1)<<(uint(aE)%64)
goto A
}
b=Q
goto a
t:if uint64(l3)<=23{goto B
}
cd=51
*_u8(a,uint32(l2)+11)=uint8(cd)
bq= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=bq|4
b=f
goto a
p:a8=int32(*_u16(a,uint32(l1)+4))
*_u16(a,uint32(l2)+54)=uint16(a8)
aB= *_i64(a,uint32(l2))
*_i64(a,uint32(l2))=aB|128
if aB&8==0{b=f
goto a
}
bp= *_i64(a,uint32(l2)+32)
a9=a8&65535
if a9==258{goto C
}
aC=28
D:if a9==257{goto E
}
aD=aC
F: *_i64(a,uint32(l2)+32)=bp+aD
b=f
goto a
o:e= *_i32(a,uint32(l1)+28)
if e==0{n=l2
o=l3
p=f
goto e
}
G=0
bC=int32(*_u8(a,uint32(e)))
if bC!=1{k=G
goto f
}
bh= *_i64(a,uint32(e)+8)
bi= *_i64(a,uint32(e)+16)
ap=bh-bi
if uint64(ap)<uint64(l3){goto G
}
r=l3
H:if r==0{k=G
goto f
}
s=G
I:aq=4294967295
ar=r-s
if uint64(aq)<=uint64(ar){goto J
}
t=ar
K:aO=base.I32_wrap_i64(t)
bD=int32(*_u8(a,uint32(e)))
if bD!=1{goto g
}
H= *_i64(a,uint32(e)+16)
I=H+t
if uint64(I)<uint64(H){goto g
}
bj= *_i64(a,uint32(e)+8)
if uint64(I)<=uint64(bj){goto L
}
g:aP=0
*_u8(a,uint32(e))=uint8(aP)
V=aP
h:if aO!=0{goto M
}
N:J=t+s
if uint64(J)<uint64(r){s=J
goto I
}
k=J
f:as=l3-k
aS=l2+base.I32_wrap_i64(k)
W= *_i32(a,uint32(l1)+28)
bE=int32(*_u8(a,uint32(W)))
if bE==1{goto O
}
aT=0
P:if aT==0{n=aS
o=as
p=k
goto e
}
B= *_i32(a,uint32(l1)+28)
if B!=0{goto Q
}
R: *_i32(a,uint32(l1)+28)=0
n=aS
o=as
p=k
e:bH=int32(*_u8(a,uint32(l1)+36))
if bH!=0{goto S
}
u= -1
g=Fn37497(m,l0,n,o)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
if g<0{goto T
}
c= *_i32(a,uint32(l1)+32)
if g!=0{goto U
}
V:b0= *_i32(a,uint32(c)+4)
b1= *_i32(a,uint32(b0)+4)
b2=Fn18463(m,b1,n,base.I32_wrap_i64(g))
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
a0=base.B2i32(b2==1)
W:if a0==0{goto X
}
if uint64(g)<uint64(o){goto Y
}
aA=p
Z:b=aA+g
goto a
n:bt=0
*_u8(a,uint32(l1)+36)=uint8(bt)
l=l1+6
aG=int32(*_u16(a,uint32(l1)+4))
if aG==258{goto aa
}
aH=16
ab:if aG==257{goto ac
}
y=aH
ad:bu=Fn37717(m,l,y)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
if bu==0{goto ae
}
aI= *_i32(a,uint32(l1))
bw=Fn37997(m,aI)
a=m.M
bx=int32(*_u16(a,uint32(l1)+4))
z=l1+40
aJ=Fn37718(m,aI,base.I64_extend_i32_u(bw),l,bx,l+y,z)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
*_i32(a,uint32(l1)+32)=aJ
if aJ==0{goto af
}
F=base.I64_extend_i32_u(y|2)
S=0
if 4294967295<uint64(F){A=S
goto d
}
if l==0{goto ag
}
aL=Fn38022(m,24)
a=m.M
if aL==0{A=S
goto d
}
i=aL
aM=l
ah: *_i64(a,uint32(i)+16)=0
*_i64(a,uint32(i)+8)=F
*_i32(a,uint32(i)+4)=aM
bz=1
*_u8(a,uint32(i))=uint8(bz)
*_u8(a,uint32(i)+1)=uint8(base.B2i32(l==0))
A=i
d:U=A
ai: *_i32(a,uint32(l1)+28)=U
if U!=0{b=f
goto a
}
bA= *_i32(a,uint32(l1)+32)
Fn37720(m,bA)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
aN=0
*_i32(a,uint32(l1)+32)=aN
if z!=0{goto aj
}
ak:b= -1
goto a
aa:aH=12
goto ab
ac:y=8
goto ad
b:return 0
ae:R=l1+40
if R!=0{goto al
}
am:b= -1
goto a
al: *_i32(a,uint32(R)+4)=0
*_i32(a,uint32(R))=20
goto am
af:b= -1
goto a
ag:T=Fn38022(m,base.I32_wrap_i64(F))
a=m.M
if T==0{A=S
goto d
}
aK=Fn38022(m,24)
a=m.M
if aK!=0{i=aK
aM=T
goto ah
}
Fn38023(m,T)
a=m.M
U=0
goto ai
aj: *_i32(a,uint32(z)+4)=aN
*_i32(a,uint32(z))=14
goto ak
G:r=ap
goto H
J:t=aq
goto K
L:aQ=0
aR= *_i32(a,uint32(e)+4)
if aR==aQ{V=aQ
goto h
}
*_i64(a,uint32(e)+16)=I
V=aR+base.I32_wrap_i64(H)
goto h
M:base.MemoryCopy(m,l2+base.I32_wrap_i64(s),V,aO)
goto N
O:bk= *_i64(a,uint32(W)+16)
bl= *_i64(a,uint32(W)+8)
aT=base.B2i32(bk==bl)
goto P
Q:bF=int32(*_u8(a,uint32(B)+1))
if bF==1{goto an
}
ao:Fn38023(m,B)
a=m.M
goto R
an:bG= *_i32(a,uint32(B)+4)
Fn38023(m,bG)
a=m.M
goto ao
S:b=p
goto a
T:q=l1+40
if l0==0{goto ap
}
aU=Fn37471(m,l0)
a=m.M
if q==0{goto i
}
bJ= *_i32(a,uint32(aU))
*_i32(a,uint32(q))=bJ
bK= *_i32(a,uint32(aU)+4)
aV=bK
aq: *_i32(a,uint32(q)+4)=aV
i:b=u
goto a
ap:if q==0{goto i
}
*_i32(a,uint32(q))=18
aV=0
goto aq
U:aW=c+24
X=c+8
C=n
at=g
ar:aX= *_i32(a,uint32(c)+40)
if aX==16{goto as
}
af=aX
at:aZ=1
*_i32(a,uint32(c)+40)=af+aZ
bX=int32(*_u8(a,uint32(C)))
bY=int32(*_u8(a,uint32(af+aW)))
bZ=bX^bY
*_u8(a,uint32(C))=uint8(bZ)
au=at-1
if au!=0{C=C+aZ
at=au
goto ar
}
goto V
as:bL=int32(*_u8(a,uint32(X)))
Y=bL+1
*_u8(a,uint32(X))=uint8(Y)
if Y&255==Y{goto c
}
bM=int32(*_u8(a,uint32(c)+9))
Z=bM+1
*_u8(a,uint32(c)+9)=uint8(Z)
if Z&255==Z{goto c
}
bN=int32(*_u8(a,uint32(c)+10))
aa=bN+1
*_u8(a,uint32(c)+10)=uint8(aa)
if aa&255==aa{goto c
}
bO=int32(*_u8(a,uint32(c)+11))
ab=bO+1
*_u8(a,uint32(c)+11)=uint8(ab)
if ab&255==ab{goto c
}
bP=int32(*_u8(a,uint32(c)+12))
ac=bP+1
*_u8(a,uint32(c)+12)=uint8(ac)
if ac&255==ac{goto c
}
bQ=int32(*_u8(a,uint32(c)+13))
ad=bQ+1
*_u8(a,uint32(c)+13)=uint8(ad)
if ad&255==ad{goto c
}
bR=int32(*_u8(a,uint32(c)+14))
ae=bR+1
*_u8(a,uint32(c)+14)=uint8(ae)
if ae&255==ae{goto c
}
bS=int32(*_u8(a,uint32(c)+15))
bT=bS+1
*_u8(a,uint32(c)+15)=uint8(bT)
c:aY=0
bU= *_i32(a,uint32(c))
bV=Fn37716(m,bU,X,aW)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
if bV==0{a0=aY
goto W
}
af=aY
goto at
X:ag=l1+40
if ag!=0{goto au
}
av:b=u
goto a
au: *_i32(a,uint32(ag)+4)=0
*_i32(a,uint32(ag))=20
goto av
Y:b4=1
*_u8(a,uint32(l1)+36)=uint8(b4)
b5= *_i32(a,uint32(l1)+32)
D=l1+6
b6=Fn37719(m,b5,D)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
if b6==0{goto aw
}
b8= *_i32(a,uint32(l1)+32)
Fn37720(m,b8)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
ai=0
*_i32(a,uint32(l1)+32)=ai
av=10
if D==0{goto ax
}
a2=Fn38022(m,24)
a=m.M
if a2==0{ak=ai
goto j
}
j=a2
a3=D
ay: *_i64(a,uint32(j)+16)=0
*_i64(a,uint32(j)+8)=av
*_i32(a,uint32(j)+4)=a3
ca=1
*_u8(a,uint32(j))=uint8(ca)
*_u8(a,uint32(j)+1)=uint8(base.B2i32(D==0))
ak=j
j:d=ak
az: *_i32(a,uint32(l1)+28)=d
if d==0{goto aA
}
aw=o-g
K=0
cb=int32(*_u8(a,uint32(d)))
if cb!=1{P=K
goto k
}
bm= *_i64(a,uint32(d)+8)
bn= *_i64(a,uint32(d)+16)
ax=bm-bn
if uint64(ax)<uint64(aw){goto aB
}
v=aw
aC:if v==0{P=K
goto k
}
w=K
aD:ay=4294967295
az=v-w
if uint64(ay)<=uint64(az){goto aE
}
x=az
aF:a4=base.I32_wrap_i64(x)
cc=int32(*_u8(a,uint32(d)))
if cc!=1{goto l
}
L= *_i64(a,uint32(d)+16)
N=L+x
if uint64(N)<uint64(L){goto l
}
bo= *_i64(a,uint32(d)+8)
if uint64(N)<=uint64(bo){goto aG
}
l:a5=0
*_u8(a,uint32(d))=uint8(a5)
am=a5
m:if a4!=0{goto aH
}
aI:O=x+w
if uint64(O)<uint64(v){w=O
goto aD
}
P=O
k:aA=P+p
goto Z
aw:ah=l1+40
if ah!=0{goto aJ
}
aK:b=u
goto a
aJ: *_i32(a,uint32(ah)+4)=0
*_i32(a,uint32(ah))=20
goto aK
ax:aj=Fn38022(m,base.I32_wrap_i64(av))
a=m.M
if aj==0{ak=ai
goto j
}
a1=Fn38022(m,24)
a=m.M
if a1!=0{j=a1
a3=aj
goto ay
}
Fn38023(m,aj)
a=m.M
d=0
goto az
aA:al=l1+40
if al!=0{goto aL
}
aM:b=u
goto a
aL: *_i32(a,uint32(al)+4)=0
*_i32(a,uint32(al))=14
goto aM
aB:v=ax
goto aC
aE:x=ay
goto aF
aG:a6=0
a7= *_i32(a,uint32(d)+4)
if a7==a6{am=a6
goto m
}
*_i64(a,uint32(d)+16)=N
am=a7+base.I32_wrap_i64(L)
goto m
aH:base.MemoryCopy(m,n+base.I32_wrap_i64(g)+base.I32_wrap_i64(w),am,a4)
goto aI
C:aC=24
goto D
E:aD=20
goto F
B:an=l1+40
if an!=0{goto aN
}
aO:b= -1
goto a
aN: *_i32(a,uint32(an)+4)=0
*_i32(a,uint32(an))=18
goto aO
y:cf= *_i32(a,uint32(bd))
*_i32(a,uint32(l2))=cf
cg= *_i32(a,uint32(bd)+4)
*_i32(a,uint32(l2)+4)=cg
aF=8
goto z
u:base.MemoryFill(m,be,int32(0),bf)
goto v
w:cj=int32(*_u8(a,uint32(E)+1))
if cj==1{goto aP
}
aQ:Fn38023(m,E)
a=m.M
goto x
aP:ck= *_i32(a,uint32(E)+4)
Fn38023(m,ck)
a=m.M
goto aQ
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
