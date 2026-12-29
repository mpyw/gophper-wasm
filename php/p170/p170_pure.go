//go:build !arm64 && !amd64

package p170
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p169"
"math"
"unsafe"
)
func Fn335(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{a:=m.M
var T,aC,n,aD,c,j,g,aE,aF,k,aG,aH,o,h,aI,aJ int32
var i,e,U,p,V,W,X,Y,b,aK,Z,aa,q,r,s,t int32
var u,v,ab,aL,ac,aM,ad,w,ae,x,y,z,A,B,C,D int32
var af,aN,ag,aO,ah,E,ai,F,G,l,H,I,J,K,L,aj int32
var aP,ak,aQ,al,N,am,O,an,ao,d,aR,aS,aT,ap,aU,f int32
var aq,aV,aW,aX,P,ar,aY,as,at,aZ,a0,Q,au,a1,av,aw int32
var ax,ay int32
var az,a2,a3,aA,R,aB,S int64
var a4,a5,a6,a7 float32
T=0
az=0
aC=m.G0
n=aC-16
m.G0=n
*_i32(a,uint32(l3))=T
aD= *_i32(a,uint32(l0))
c=aD
j=T
p:g=int32(*_u8(a,uint32(c)))
switch g-32{case 0,8:goto g
case 1,2,3,4,5,6,7:o=g
h=c
goto c
default:}
if g==9{goto g
}
if g!=71{o=g
h=c
goto c
}
aE=int32(*_u8(a,uint32(c+1)))
if aE!=77{i=c
goto d
}
aF=int32(*_u8(a,uint32(c+2)))
if aF!=84{i=c
goto d
}
k=c+3
aG=int32(*_u8(a,uint32(k)))
switch aG-43{case 0,2:goto q
default:i=c
}
d: *_i32(a,uint32(l2)+212)=1
e=0
r:U=e+i
p=int32(*_u8(a,uint32(U)))
if uint32((p-48)&255)<10{goto e
}
if uint32((p&-33-65)&255)<26{goto e
}
V=p-43
W=(V<<7|int32(uint32(V&254)>>1))&255
if uint32(W)<3{goto e
}
if W!=26{goto s
}
e:X=1
*_i32(a,uint32(l0))=U+X
e=e+X
goto r
g:ay=c+1
*_i32(a,uint32(l0))=ay
c=ay
j=j+base.B2i32(g==40)
goto p
f:if j==0{goto h
}
a0= *_i32(a,uint32(l0))
Q=a0
au=j
t:a1=int32(*_u8(a,uint32(Q)))
if a1!=41{goto h
}
av=1
aw=Q+av
*_i32(a,uint32(l0))=aw
ax=au-av
if ax!=0{Q=aw
au=ax
goto t
}
h:m.G0=n+16
return S
c:switch o&255-43{case 0:goto u
default:i=h
goto d
case 2:goto v
}
q: *_i32(a,uint32(l0))=k
aH=int32(*_u8(a,uint32(k)))
o=aH
h=k
goto c
v: *_i64(a,uint32(l2)+212)=4294967297
*_i32(a,uint32(l2)+68)=0
*_i32(a,uint32(l0))=h+1
a3=Fn336(m,l0,l3)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
S=0-a3
goto f
u: *_i64(a,uint32(l2)+212)=4294967297
*_i32(a,uint32(l2)+68)=0
*_i32(a,uint32(l0))=h+1
a2=Fn336(m,l0,l3)
a=m.M
aI=m.ExcPending
if aI==0{S=a2
goto f
}
b:return 0
s:Y=1
b=Fn11470(m,Y,e+Y)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if e!=0{goto w
}
x:Z=0
if 5<e{P=Z
R=az
goto i
}
aa=9874576
q=9106599
r=Fn37997(m,q)
a=m.M
s=Fn37997(m,b)
a=m.M
if q==b{goto y
}
if uint32(r)<uint32(s){goto z
}
t=s
A:if t==0{goto j
}
u=q
v=b
ab=t
B:aL=int32(*_u8(a,uint32(u)))
ac=int32(*_u8(a,uint32(aL)+uint32(_consts[0])))
aM=int32(*_u8(a,uint32(v)))
ad=int32(*_u8(a,uint32(aM)+uint32(_consts[0])))
if ac==ad{goto C
}
x=ac-ad
k:if x==0{f=aa
goto a
}
y=8495782
z=Fn37997(m,y)
a=m.M
A=Fn37997(m,b)
a=m.M
if y==b{goto D
}
if uint32(z)<uint32(A){goto E
}
B=A
F:if B==0{goto l
}
C=y
D=b
af=B
G:aN=int32(*_u8(a,uint32(C)))
ag=int32(*_u8(a,uint32(aN)+uint32(_consts[0])))
aO=int32(*_u8(a,uint32(D)))
ah=int32(*_u8(a,uint32(aO)+uint32(_consts[0])))
if ag==ah{goto H
}
F=ag-ah
m:if F==0{f=aa
goto a
}
G=9854496
l=8517370
I:H=Fn37997(m,b)
a=m.M
I=Fn37997(m,l)
a=m.M
if b==l{goto J
}
if uint32(H)<uint32(I){goto K
}
J=I
L:if J==0{goto n
}
K=b
L=l
aj=J
M:aP=int32(*_u8(a,uint32(K)))
ak=int32(*_u8(a,uint32(aP)+uint32(_consts[0])))
aQ=int32(*_u8(a,uint32(L)))
al=int32(*_u8(a,uint32(aQ)+uint32(_consts[0])))
if ak==al{goto N
}
O=ak-al
o:if O==0{f=G
goto a
}
an=G+16
ao= *_i32(a,uint32(an))
if ao!=0{G=an
l=ao
goto I
}
d=9874592
O:a4= *_f32(a,uint32(d+8))
if base.F32_eq(a4,float32(-1))!=0{goto P
}
Q:a5= *_f32(a,uint32(d+24))
if base.F32_eq(a5,float32(-1))!=0{goto R
}
S:a6= *_f32(a,uint32(d+40))
if base.F32_eq(a6,float32(-1))!=0{goto T
}
U:ap=d+48
aU= *_i32(a,uint32(ap))
if aU!=0{d=ap
goto O
}
P=Z
R=az
i:ar=Fn175(m,b,l4,n+12)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if ar!=0{goto V
}
as=P
W:at=base.B2i32(as==0)
aB=R
X:Fn11415(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
*_i32(a,uint32(l3))=at
S=aB
goto f
w:base.MemoryCopy(m,b,i,e)
goto x
a:aq= *_i32(a,uint32(f)+4)
*_i32(a,uint32(l1))=aq
*_i32(a,uint32(l2)+216)=2
aV= *_i32(a,uint32(l1))
*_i32(a,uint32(l2)+68)=aV
a7= *_f32(a,uint32(f)+8)
Fn375(m,l2,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
aA=base.I64_trunc_sat_f32_s(a7)-base.I64_extend_i32_s(aq*3600)
aX=Fn37990(m,9320635,b)
a=m.M
if aX!=0{at=0
aB=aA
goto X
}
P=1
R=aA
goto i
y:x=0
goto k
j:x=r-s
goto k
z:t=r
goto A
C:w=1
ae=ab-w
if ae!=0{u=u+w
v=v+w
ab=ae
goto B
}
goto j
D:F=0
goto m
l:F=z-A
goto m
E:B=z
goto F
H:E=1
ai=af-E
if ai!=0{C=C+E
D=D+E
af=ai
goto G
}
goto l
J:O=0
goto o
n:O=H-I
goto o
K:J=H
goto L
N:N=1
am=aj-N
if am!=0{K=K+N
L=L+N
aj=am
goto M
}
goto n
Y:f=d+16
goto a
Z:f=d+32
goto a
P:aR= *_i32(a,uint32(d+4))
if aR==0{f=d
goto a
}
goto Q
R:aS= *_i32(a,uint32(d+20))
if aS==0{goto Y
}
goto S
T:aT= *_i32(a,uint32(d+36))
if aT==0{goto Z
}
goto U
V: *_i32(a,uint32(l2)+216)=3
*_i32(a,uint32(l2)+64)=ar
as=1
goto W
}
func Fn541(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,N,b,O,P,Q,R,s,q,S,T,t,U,d,V,W int32
var X,r,Y,Z,j,aa,u,ab,ac,ad,g,ae,af,ag,ah,e int32
var v,ai,w,x,aj,h,y,ak,o,al,am,z,A,an,B,c int32
var ao,C,ap,aq,ar,as,D,at,E,au,F,av,G,H,aw,i int32
var I,ax,p,ay,az,J,K,aA,aB,aC,aD,k,aE,aF,aG,l int32
var n,aH,aI,aJ int32
var L int64
f=0
N=m.G0
b=N-80
m.G0=b
*_i64(a,uint32(b)+64)=1
*_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+48)=f
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+32))=b- -64
*_i32(a,uint32(b+36))=b+56
*_i32(a,uint32(b+40))=b+48
*_i32(a,uint32(b)+16)=b+60
*_i32(a,uint32(b)+20)=b+52
*_i32(a,uint32(b)+24)=b+72
*_i32(a,uint32(b)+28)=b+76
P=Fn11538(m,O,9600523,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto e
}
R= *_i32(a,uint32(b)+76)
s=0
q=Fn577(m,R,1,s,s,3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if q==0{goto h
}
*_i32(a,uint32(b)+44)=0
d=Fn18625(m,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if d==0{e=f
goto b
}
W=Fn17948(m,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<=0{e=f
goto b
}
r= *_i32(a,uint32(b)+56)
L= *_i64(a,uint32(b)+64)
Y=Fn19386(m,d,base.I32_wrap_i64(L))
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<=0{e=f
goto b
}
if r==0{g=f
goto f
}
j=Fn590(m,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if j==0{goto i
}
if L!=4{g=j
goto f
}
ac=Fn19388(m,d,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<=0{e=j
goto b
}
g=j
f:ae= *_i32(a,uint32(b)+60)
af= *_i32(a,uint32(b)+52)
ag=Fn17953(m,d,0,b+44,ae,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if 0<ag{goto j
}
e=g
b:v=Fn17917(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if v==0{goto k
}
w= *(*int32)(unsafe.Add(a,_consts[1]))
if w==0{goto l
}
h=w
m:y=v
n:ak= *_i32(a,uint32(h)+64)
o=base.I32_rem_s(ak+1,int32(16))
*_i32(a,uint32(h)+64)=o
al= *_i32(a,uint32(h)+68)
if al==o{goto o
}
p:z=2
*_i32(a,uint32(h+o<<(uint(z)%32)))=y
A=Fn17917(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if A!=0{y=A
goto n
}
l=z
n=e
c: *_i32(a,uint32(l1)+8)=l
Fn592(m,n)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn18622(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn18570(m,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
e:m.G0=b+80
return
a:return
h:T= *(*int32)(unsafe.Add(a,_consts[2]))
if T==0{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto e
q:t=0
Fn10898(m,t,2,8416920,t)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto r
j:B= *_i32(a,uint32(b)+44)
c=Fn11462(m,(B+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(c)+16)=B
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
C=c+20
ap= *_i32(a,uint32(b)+60)
aq= *_i32(a,uint32(b)+52)
ar=Fn17953(m,d,C,b+44,ap,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar<=0{goto s
}
aB= *_i32(a,uint32(b)+44)
aC=0
*_u8(a,uint32(C+aB))=uint8(aC)
aD= *_i32(a,uint32(b)+72)
k= *_i32(a,uint32(aD))
aE= *_i32(a,uint32(k)+24)
if aE!=0{goto t
}
Fn13804(m,k+8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(k)+16)=262
*_i32(a,uint32(k)+8)=c
g:l=3
n=g
goto c
i: *_i32(a,uint32(b))=r
u=0
Fn10898(m,u,2,8625641,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e=u
goto b
k:l=2
n=e
goto c
l:x=Fn11492(m,1,72)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=x
h=x
goto m
o:am=base.I32_rem_s(base.I32_extend8_s(o+1),int32(16))
*_i32(a,uint32(h)+68)=am
goto p
s:D= *_i32(a,uint32(c)+4)
if D&64!=0{goto d
}
at= *_i32(a,uint32(c))
E=at-1
*_i32(a,uint32(c))=E
if E!=0{goto d
}
if D&128!=0{goto u
}
Fn11415(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
d:F=Fn17917(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if F==0{goto v
}
G= *(*int32)(unsafe.Add(a,_consts[1]))
if G==0{goto w
}
i=G
x:I=F
y:ax= *_i32(a,uint32(i)+64)
p=base.I32_rem_s(ax+1,int32(16))
*_i32(a,uint32(i)+64)=p
ay= *_i32(a,uint32(i)+68)
if ay==p{goto z
}
A:J=2
*_i32(a,uint32(i+p<<(uint(J)%32)))=I
K=Fn17917(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if K!=0{I=K
goto y
}
l=J
n=g
goto c
u:Fn38023(m,c)
a=m.M
goto d
v:l=2
n=g
goto c
w:H=Fn11492(m,1,72)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=H
i=H
goto x
z:az=base.I32_rem_s(base.I32_extend8_s(p+1),int32(16))
*_i32(a,uint32(i)+68)=az
goto A
t:Fn11619(m,k,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto g
goto g
}
func Fn616(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,aV,b,l,d,aW,P,Q,n,aX,aY,aZ,R,S,T,a0 int32
var a1,U,o,a2,a3,a4,V,W,X,a5,a6,Y,a7,a8,a9,s int32
var c,Z,ba,aa,ab,bb,bc,bd,ac,be,ad,ae,t,af,u,g int32
var h,v,bf,bg,ag,ah,ai,p,q,bh,bi,bj,w,aj,bk,bl int32
var i,ak,bm,x,al,am,an,y,z,ao,bn,ap,bo,aq,A,ar int32
var B,as,bp,at,au,av,aw,C,D,ax,bq,ay,br,az,E,aA int32
var F,aB,bs,bt,aC,bu,G,bv,bw,bx,by,aD,aE,bz,bA,bB int32
var H,bC,aF,aG,bD,I,aH,bE,f,bF,bG,bH,bI,aI,bJ,aJ int32
var J,K,bK,aK,L,bL,bM,aL,bN,N,aM,aN,aO,bO,aP,bP int32
var O,bQ,bR,bS,r,aQ,aR,bT,j,bU,bV,aS,bW,aT,bX,aU int32
var e int32
_,_=bG,bL
k=0
aV=m.G0
b=aV-544
m.G0=b
l= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l)+32)
if d!=0{goto p
}
c=base.B2i32(l1<=0)
b: *_i64(a,uint32(b)+24)=0
switch c-2{case 0,1:goto q
default:case 3:goto r
case 4:e=k
goto c
}
s:H=Fn17917(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if H<0{goto t
}
aF=8388607
u:if aF&H!=193{goto v
}
aT=0
Fn11193(m,l0,aT,2,1,60,9524559,aT)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
d:aU=0
*(*int32)(unsafe.Add(a,_consts[3]))=aU
e=aU
c:m.G0=b+544
return e
p:if 0<l1{s=k
goto f
}
aW= *_i32(a,uint32(d))
if aW!=0{goto w
}
P= *_i32(a,uint32(d)+124)
switch P-1{case 0:s=P
goto f
case 1:goto g
default:}
Q= *_i32(a,uint32(d)+52)
if Q==3{goto x
}
U=Q
y:if U==2{goto z
}
A:a6= *_i32(a,uint32(d)+52)
Y=a6-4
if uint32(Y)<5{goto B
}
j:a7=int32(*_u8(a,uint32(d)+72))
if a7&2==0{goto g
}
a8= *_i32(a,uint32(d)+304)
if a8!=0{goto g
}
c=6
goto b
f:c=s
goto b
w:c=1
goto b
B:a9=int32(*_u8(a,uint32(Y)+uint32(_consts[4])))
s=a9
goto f
g:c=5
goto b
x:n= *_i32(a,uint32(d)+40)
aX=Fn17203(m,n,1)
a=m.M
if aX!=0{goto C
}
aY=Fn17203(m,n,2)
a=m.M
if aY!=0{goto D
}
aZ=Fn17203(m,n,4)
a=m.M
if aZ!=0{goto E
}
a0= *_i32(a,uint32(d))
if a0!=0{goto j
}
a1= *_i32(a,uint32(d)+52)
U=a1
goto y
C:c=2
goto b
D:c=3
goto b
E:R= *_i32(a,uint32(n)+32)
if R==3{goto F
}
S=5
G:if R==2{goto H
}
T=S
I:c=T
goto b
F:S=8
goto G
H:T=7
goto I
z:o= *_i32(a,uint32(d)+44)
a2=Fn17203(m,o,2)
a=m.M
if a2!=0{goto J
}
a3=Fn17203(m,o,1)
a=m.M
if a3!=0{goto K
}
a4=Fn17203(m,o,4)
a=m.M
if a4!=0{goto L
}
a5= *_i32(a,uint32(d))
if a5!=0{goto j
}
goto A
J:c=3
goto b
K:c=2
goto b
L:V= *_i32(a,uint32(o)+32)
if V==3{goto M
}
W=5
N:if V==2{goto O
}
X=W
P:c=X
goto b
M:W=8
goto N
O:X=7
goto P
r:bb=Fn17920(m)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto s
}
if l1==0{goto Q
}
by= *(*int32)(unsafe.Add(a,_consts[3]))
aD=0
aE=Fn10949(m,by,aD,aD)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*_i32(a,uint32(b)+16)=aE
Fn11193(m,l0,0,2,1,60,8631936,b+16)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn11415(m,aE)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
e=k
goto c
q: *(*int32)(unsafe.Add(a,_consts[3]))=6
Z=1
if l2!=0{e=Z
goto c
}
ba=int32(*_u8(a,uint32(l)+4))
if ba!=0{e=Z
goto c
}
aa=2
if c==aa{goto R
}
ab=aa
S: *_i32(a,uint32(l)+68)=ab
e=0
goto c
R:ab=1
goto S
a:return 0
Q:bd=int32(*_u8(a,uint32(l0)+72))
if bd!=7{goto e
}
ac= *_i32(a,uint32(l0)+56)
if ac==0{goto e
}
be= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(be)+20)
ae=9237363
t=0
af=int32(*_u8(a,uint32(ad)))
if af==t{p=ae
q=t
goto h
}
u=ad+1
g=ae
h=af
T:v=int32(*_u8(a,uint32(g)))
if v==0{goto U
}
if h==v{goto k
}
bf=Fn37838(m,h)
a=m.M
bg=Fn37838(m,v)
a=m.M
if bf==bg{goto k
}
p=g
q=h
h:bh=Fn37838(m,q)
a=m.M
bi=int32(*_u8(a,uint32(p)))
bj=Fn37838(m,bi)
a=m.M
if bh-bj!=0{goto e
}
w= *_i32(a,uint32(l0)+64)
aj= *_i32(a,uint32(w)+20)
if aj==0{goto e
}
bk= *_i32(a,uint32(w)+8)
bl= *_i32(a,uint32(w)+16)
i=bl
ak=aj
V:bm=int32(*_u8(a,uint32(i+8)))
if bm==0{goto l
}
x= *_i32(a,uint32(i))
al= *_i32(a,uint32(x)+16)
if al==21{goto W
}
at=x
au=al
X:if au!=12{goto l
}
av=at+20
aw=9437759
if av==aw{goto Y
}
C=av
D=aw
ax=12
Z:bq=int32(*_u8(a,uint32(C)))
ay=int32(*_u8(a,uint32(bq)+uint32(_consts[5])))
br=int32(*_u8(a,uint32(D)))
az=int32(*_u8(a,uint32(br)+uint32(_consts[5])))
if ay==az{goto aa
}
F=ay-az
m:if F==0{goto i
}
l:aB=ak-1
if aB!=0{i=i+(32-bk<<2&16)
ak=aB
goto V
}
e:bs=Fn17917(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto i
}
aC=0
Fn11193(m,l0,aC,2,1,60,8647017,aC)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
i:G= *_i32(a,uint32(l)+32)
if G==0{goto n
}
bv= *_i32(a,uint32(G))
if bv!=0{goto n
}
*_i32(a,uint32(G)+72)=3
n:bw=int32(*_u16(a,uint32(l0)+80))
bx=bw|8
*_u16(a,uint32(l0)+80)=uint16(bx)
e=k
goto c
ab:p=ah
q=t
goto h
U:p=g
q=h
goto h
k:ag=1
ah=g+ag
ai=int32(*_u8(a,uint32(u)))
if ai!=0{u=u+ag
g=ah
h=ai
goto T
}
goto ab
W:am=x+20
an=9214909
if am==an{goto ac
}
y=am
z=an
ao=21
ad:bn=int32(*_u8(a,uint32(y)))
ap=int32(*_u8(a,uint32(bn)+uint32(_consts[5])))
bo=int32(*_u8(a,uint32(z)))
aq=int32(*_u8(a,uint32(bo)+uint32(_consts[5])))
if ap==aq{goto ae
}
B=ap-aq
o:if B==0{goto i
}
as= *_i32(a,uint32(i))
bp= *_i32(a,uint32(as)+16)
at=as
au=bp
goto X
ac:B=0
goto o
af:B=0
goto o
ae:A=1
ar=ao-A
if ar!=0{y=y+A
z=z+A
ao=ar
goto ad
}
goto af
Y:F=0
goto m
ag:F=0
goto m
aa:E=1
aA=ax-E
if aA!=0{C=C+E
D=D+E
ax=aA
goto Z
}
goto ag
t:aF=2147483647
goto u
v:aG=H
ah:Fn17924(m,aG,b+32,512)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
I= *_i32(a,uint32(b)+24)
if I==0{goto ai
}
bE= *_i32(a,uint32(I)+16)
f=bE+1
bF= *_i32(a,uint32(b)+28)
if uint32(bF)<=uint32(f){goto aj
}
aI=I
ak:bJ=10
*_u8(a,uint32(aI+f+19))=uint8(bJ)
aJ= *_i32(a,uint32(b)+24)
*_i32(a,uint32(aJ)+16)=f
J=Fn37997(m,b+32)
a=m.M
K=f+J
bK= *_i32(a,uint32(b)+28)
if uint32(K)<uint32(bK){N=J
aM=K
aN=f
aO=aJ
goto al
}
aK=J
L=K
am:bL=Fn13743(m,b+24,L,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aL= *_i32(a,uint32(b)+24)
bN= *_i32(a,uint32(aL)+16)
N=aK
aM=L
aN=bN
aO=aL
al:if N!=0{goto an
}
ao:bO= *_i32(a,uint32(b)+24)
*_i32(a,uint32(bO)+16)=aM
aP=Fn17917(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if aP!=0{aG=aP
goto ah
}
O= *_i32(a,uint32(b)+24)
if O!=0{goto ap
}
r=0
aq: *_i32(a,uint32(b))=c
if r!=0{goto ar
}
aQ=9844351
as: *_i32(a,uint32(b)+4)=aQ
if r!=0{goto at
}
aR=9844351
au: *_i32(a,uint32(b)+8)=aR
Fn11193(m,l0,0,2,1,60,8606775,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
j= *_i32(a,uint32(b)+24)
if j==0{goto d
}
bU=int32(*_u8(a,uint32(j)+4))
if bU&64!=0{goto d
}
bV= *_i32(a,uint32(j))
aS=bV-1
*_i32(a,uint32(j))=aS
if aS!=0{goto d
}
Fn11415(m,j)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto d
ai:aH=Fn37997(m,b+32)
a=m.M
aK=aH
L=aH
goto am
aj:bG=Fn13743(m,b+24,f,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(b)+24)
aI=bI
goto ak
an:base.MemoryCopy(m,aN+aO+20,b+32,N)
goto ao
ap:bQ= *_i32(a,uint32(O)+16)
bR=0
*_u8(a,uint32(O+bQ)+20)=uint8(bR)
bS= *_i32(a,uint32(b)+24)
r=bS
goto aq
ar:aQ=9792080
goto as
at:aR=r+20
goto au
}
func Fn2261(m*base.Module,l0 int32,l1 int64){a:=m.M
var k,T,b,U,l,n,i,j,v,V,W,w,o,p,x,y int32
var z,h,A,q,r,X,Y,B,C,s,c,D,E,F,f,G int32
var d,g,e,H,I,J,Z,K,L,aa,ab int32
var N,O,ac,P,ad,ae,af,ag,ah,t,ai,Q,R,S,aj,ak int64
var al,am,an,ao,ap,u int64
k=0
T=m.G0
b=T-48
m.G0=b
N=10000000
O=base.I64_div_s(l1,N)
*_i32(a,uint32(l0)+8)=base.I32_wrap_i64(l1-O*N)*100
ac=base.I64_div_s(l1,int64(600000000))
P=60
ad=base.I64_rem_s(ac,P)
*_u32(a,uint32(b)+4)=uint32(ad)
ae=base.I64_rem_s(O,P)
*_u32(a,uint32(b))=uint32(ae)
af=base.I64_div_s(l1,int64(36000000000))
U=base.I32_rem_s(base.I32_wrap_i64(af),int32(24))
*_i32(a,uint32(b)+8)=U
ag=base.I64_div_s(l1,int64(315360000000000))
if l1<=2648708639999999999{goto d
}
e: *(*int32)(unsafe.Add(a,_consts[3]))=28
f:m.G0=b+48
return
d:l=base.I32_wrap_i64(ag)
ah=base.I64_div_s(l1,int64(864000000000))
if 315360000000000<=l1{goto g
}
z=k
h:h=base.I32_wrap_i64(ah)-z+1
if h<=30{goto i
}
A=0
q=h-31
r=l+1601
X=base.I32_rem_s(r,int32(400))
if X!=0{goto j
}
B=1
k:C=base.B2i32(r&3==A)&B
if C!=0{goto l
}
s=28
m:if uint32(s)<=uint32(q){goto n
}
*_i32(a,uint32(b)+12)=q
if h==31{d=A
goto a
}
b:if C!=0{goto o
}
F= -59
p:f=F+h
if f<=0{d=1
goto a
}
if uint32(f)<32{goto q
}
if uint32(f)<62{goto r
}
if uint32(f)<93{goto s
}
if uint32(f)<123{goto t
}
if uint32(f)<154{goto u
}
if uint32(f)<185{goto v
}
if uint32(f)<215{goto w
}
if uint32(f)<246{goto x
}
if uint32(f)<276{goto y
}
if uint32(f)<307{goto z
}
G=12
A:d=G
a:t=0
*_i64(a,uint32(b)+24)=t
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+32)=t
*_i32(a,uint32(b)+40)=26961524
*_i32(a,uint32(b)+20)=l-299
g=m.G0
e=g+ -64
m.G0=e
ai=Fn37818(m,b)
a=m.M
H=g+ -16
I=g+ -12
J=g+ -8
Fn37816(m,H,I,g+-52,J)
a=m.M
Z= *_i32(a,uint32(e)+12)
K= *_i32(a,uint32(e)+52)
L= *_i32(a,uint32(b)+32)
aa= *_i32(a,uint32(e)+48)
if L!=aa{goto B
}
Q=t
C:if 0<=L{goto D
}
R=0
E:S=ai-(R+base.I64_extend_i32_s(K))
Fn37816(m,H,I,g+-52,J)
a=m.M
aj=int64(*_i32(a,uint32(e)+52))
ab=Fn37813(m,S+aj,g+-48)
a=m.M
if 0<=ab{goto F
}
*(*int32)(unsafe.Add(a,_consts[3]))=61
u= -1
G:m.G0=e- -64
*_i64(a,uint32(l0))=u
if u!= -1{goto f
}
goto e
g:n=k
i=1601
j= -1601
v=k
H:V=base.I32_div_u_s(i,int32(100))
W=base.I32_div_u_s(i,int32(400))
if(n+1601)&3!=0{o=365
goto c
}
if j+V*100!=0{o=366
goto c
}
if j+W*400!=0{goto I
}
w=366
J:o=w
c:p=1
x=o+v
y=n+p
if l!=y{n=y
i=i+p
j=j-p
v=x
goto H
}
z=x
goto h
I:w=365
goto J
i: *_i32(a,uint32(b)+12)=h
d=0
goto a
j:Y=base.I32_rem_s(r,int32(100))
B=base.B2i32(Y!=0)
goto k
l:s=29
goto m
n:c=q-s
if 31<=uint32(c){goto K
}
E=c
L: *_i32(a,uint32(b)+12)=E
goto b
K:if uint32(c)<61{goto M
}
if uint32(c)<92{goto N
}
if uint32(c)<122{goto O
}
if uint32(c)<153{goto P
}
if uint32(c)<184{goto Q
}
if uint32(c)<214{goto R
}
if uint32(c)<245{goto S
}
if uint32(c)<275{goto T
}
if uint32(c)<306{goto U
}
D= -306
V:E=D+c
goto L
M: *_i32(a,uint32(b)+12)=c-31
goto b
N: *_i32(a,uint32(b)+12)=c-61
goto b
O: *_i32(a,uint32(b)+12)=c-92
goto b
P: *_i32(a,uint32(b)+12)=c-122
goto b
Q: *_i32(a,uint32(b)+12)=c-153
goto b
R: *_i32(a,uint32(b)+12)=c-184
goto b
S: *_i32(a,uint32(b)+12)=c-214
goto b
T: *_i32(a,uint32(b)+12)=c-245
goto b
U:D= -275
goto V
o:F= -60
goto p
q:d=2
goto a
r:d=3
goto a
s:d=4
goto a
t:d=5
goto a
u:d=6
goto a
v:d=7
goto a
w:d=8
goto a
x:d=9
goto a
y:d=10
goto a
z:G=11
goto A
B:Q=base.I64_extend_i32_s(Z-K)
goto C
D:R=Q
goto E
F:ak= *_i64(a,uint32(e)+56)
*_i64(a,uint32(b)+40)=ak
al= *_i64(a,uint32(e)+48)
*_i64(a,uint32(b)+32)=al
am= *_i64(a,uint32(e)+40)
*_i64(a,uint32(b)+24)=am
an= *_i64(a,uint32(e)+32)
*_i64(a,uint32(b)+16)=an
ao= *_i64(a,uint32(e)+24)
*_i64(a,uint32(b)+8)=ao
ap= *_i64(a,uint32(e)+16)
*_i64(a,uint32(b))=ap
u=S
goto G
}
func Fn2418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ao,D,ap,b,aq,E,ar,as,at,q,au,av,aw,ax,ay,F int32
var G,H,I,az,aA,aB,i,J,aC,aD,aE,aF,aG,r,aH,j int32
var K,k,e,h,aI,c,aJ,aK,aL,L,N,O,P,s,Q,t int32
var R,u,S,T,U,V,v,w,W,X,Y,Z,aa,f,ab,l int32
var n,ac,ad,x,ae,af,ag,aM,aN,aO,d,aP,ah,ai,aQ,o int32
var y,aj,z,g,A,p,B,aR,C,ak,al,aS,am,aT,aU,aV int32
var aW,an,aX,aY,aZ,a0 int32
_,_,_,_,_=aD,aK,aN,aT,aZ
ao=int32(*_u8(a,uint32(l0)+uint32(_consts[6])))
if ao==1{goto h
}
b=Fn11160(m,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if b==0{goto i
}
as=Fn2419(m,l0,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto b
}
q=Fn2420(m,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if q==0{goto b
}
*_i32(a,uint32(l0)+uint32(_consts[7]))=q
av=Fn2415(m,l0,l1,l2,l3,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto b
}
*_i32(a,uint32(l0)+144)=0
ax=Fn2408(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto b
}
F=l0+148
j:G=int32(*_u8(a,uint32(F)))
if 9<uint32((G-48)&255){goto c
}
H=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((H-48)&255){goto c
}
I=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((I-48)&255){goto c
}
az=int32(*_u8(a,uint32(l0)+151))
if az==32{goto k
}
c:aA=Fn2408(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA!=0{goto j
}
b:Fn2411(m,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn11207(m,b,3)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
return 0
h:D=0
Fn10898(m,D,2,8901525,D)
a=m.M
ap=m.ExcPending
if ap==0{return 0
}
a:return 0
i:E=0
Fn10898(m,E,2,9441028,E)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
return 0
k:i=G*100+H*10+I-5328
*_i32(a,uint32(l0)+144)=i
base.MemoryCopy(m,F,l0+152,int32(4092))
J= *_i32(a,uint32(l0)+uint32(_consts[8]))
if J!=0{goto l
}
m:if i==125{goto d
}
if i==150{goto d
}
if i!=226{goto b
}
Fn2411(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn11207(m,b,3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn11470(m,1,4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
return aF
l: *_i32(a,uint32(l0)+uint32(_consts[8]))=J-4
goto m
d:r=Fn2421(m,q,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if r==0{goto b
}
j=r+12
K=0
k=K
e=K
h=0
e:aI= *_i32(a,uint32(r)+4)
c=Fn2417(m,l0,aI,j,4096)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
switch c+1{case 0:goto b
case 1:goto n
default:}
if uint32(h^-1)<uint32(c){goto b
}
aK=Fn11217(m,b,j,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
L=c&3
if L==0{goto o
}
N=c
O=k
P=e
s=j
Q=L
p:t=int32(*_i8(a,uint32(s)))
R=P+base.B2i32(O==13)&base.B2i32(t==10)
u=1
S=s+u
T=N-u
U=Q-u
if U!=0{N=T
O=t
P=R
s=S
Q=U
goto p
}
V=T
v=t
w=R
W=S
q:X=c+h
if uint32(c-1)<3{k=v
e=w
h=X
goto e
}
Y=V
Z=v
aa=w
f=W
r:ab=int32(*_u8(a,uint32(f)))
l=10
n=13
ac=int32(*_u8(a,uint32(f+1)))
ad=int32(*_u8(a,uint32(f+2)))
x=int32(*_i8(a,uint32(f+3)))
ae=aa+base.B2i32(ab==l)&base.B2i32(Z==n)+base.B2i32(ac==l)&base.B2i32(ab==n)+base.B2i32(ad==l)&base.B2i32(ac==n)+base.B2i32(x==l)&base.B2i32(ad==n)
af=4
ag=Y-af
if ag!=0{Y=ag
Z=x
aa=ae
f=f+af
goto r
}
k=x
e=ae
h=X
goto e
n:Fn2411(m,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn11225(m,b,0,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d=Fn11465(m,e+1,4,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
ah=d+e<<2+4
*_i32(a,uint32(d))=ah
ai=Fn11218(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if ai!= -1{goto s
}
am=d
t: *_i32(a,uint32(am))=0
aT=Fn11207(m,b,3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn2409(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto f
}
an= *_i32(a,uint32(l0)+144)
if an==226{goto u
}
if an!=250{goto f
}
return d
o:V=c
v=k
w=e
W=j
goto q
s:y=d
z=0
A=ah
B=ai
o=y
aj=z
g=A
p=B
v:if aj!=13{goto g
}
if p!=10{goto g
}
aR=0
*_u8(a,uint32(g-1))=uint8(aR)
*_i32(a,uint32(o)+4)=g
C=o+4
ak=g
w:al=Fn11218(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if al!= -1{y=C
z=p
A=ak
B=al
o=y
aj=z
g=A
p=B
goto v
}
am=C
goto t
g: *_u8(a,uint32(g))=uint8(p)
C=o
ak=g+1
goto w
f:Fn11415(m,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
return 0
u:return d
}
func Fn2579(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,af,b,ag,ah,ai,G,aj,e,H,g,d,ak,al,am,an int32
var ao,I,o,x,p,l,i,q,j,ap,J,K,L,n,N,aq int32
var ar,O,as,y,P,Q,r,s,t,R,z,A,u,B,C,at int32
var au,D,S,T,U,V,v,W,X,av,aw,Y,Z,E,ax,aa int32
var ay,F,az,ab,w,ac,aA,aB,aC,aD,aE,aF,aG,ad,aH,aI int32
var ae,aJ,h,f,aK,c int32
k=0
af=m.G0
b=af-16
m.G0=b
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=k
ag=int32(*_i16(a,uint32(l2)+20))
ah=base.I32_div_s(int32(8),ag)
ai=int32(*_u8(a,uint32(l2)+16))
if ai!=0{c=1
goto a
}
G=0
aj= *_i32(a,uint32(l2)+12)
if aj<=G{c=G
goto a
}
e=base.I32_extend16_s(ah)
H=l0+3088
g=k
d=k
e:ak= *_i32(a,uint32(l2)+8)
if g<=ak{goto f
}
g:c=0
a:m.G0=b+16
return c
f:al=Fn2649(m,b+8,l1)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al==0{goto h
}
an=Fn2649(m,b+4,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an==0{goto i
}
I= *_i32(a,uint32(l2)+12)
o=I+(d^ -1)
if o<0{goto j
}
if I<=o{goto k
}
x= *_i32(a,uint32(b)+8)
if x!=0{goto l
}
R= *_i32(a,uint32(b)+4)
if 3<=R{goto m
}
switch R{case 0:goto n
case 1:c=0
goto a
case 2:goto o
default:h=g
f=d
}
c:aK= *_i32(a,uint32(l2)+12)
if f<aK{g=h
d=f
goto e
}
goto g
b:return 0
h:c=1
goto a
i:c=1
goto a
j:c=1
goto a
k:c=1
goto a
l:if x<=0{h=g
f=d
goto c
}
p=x
l=g
i=0
p:if e<=0{r=p
s=l
t=i
goto d
}
if p<=i{r=p
s=l
t=i
goto d
}
q=1
j=q
q:ap= *_i32(a,uint32(b)+4)
J= -1
K=int32(*_i16(a,uint32(l2)+20))
L=8-j*K
n=ap&(int32(int64(J<<(uint(K)%32))^int64(J))<<(uint(L)%32))>>(uint(L)%32)
*_i32(a,uint32(b)+12)=n
N=j+l-1
aq= *_i32(a,uint32(l2)+8)
if aq<=N{c=q
goto a
}
if n<0{c=q
goto a
}
ar= *_i32(a,uint32(l0)+12)
if ar<=n{c=q
goto a
}
O=H+n<<2
as= *_i32(a,uint32(O))
if as!=0{goto r
}
s:Fn2721(m,l0,N,o,n)
a=m.M
y=j+1
P= *_i32(a,uint32(b)+8)
if j<e{goto t
}
u:Q=1
r=P
s=l+y-Q
t=i+y-Q
d:if t<r{p=r
l=s
i=t
goto p
}
h=s
f=d
goto c
r: *_i32(a,uint32(O))=0
goto s
t:if j+i<P{j=y
goto q
}
goto u
m:z=0
A=z
u=g
B=z
C=z
v:at=Fn2649(m,b+12,l1)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at==0{goto w
}
D= *_i32(a,uint32(b)+4)
S=D-C
if S<e{goto x
}
T=e
y:if 0<T{goto z
}
ab=D
w=u
A:ac=e+C
if ac<ab{A=A+1
u=w
B=B-e
C=ac
goto v
}
if A&1!=0{h=w
f=d
goto c
}
aA=Fn2649(m,b+12,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA!=0{h=w
f=d
goto c
}
c=1
goto a
w:c=1
goto a
x:T=S
goto y
z:U=D+B
if U<e{goto B
}
V=e
C:v=0
D:W=1
X=v+u
av= *_i32(a,uint32(l2)+8)
if av<=X{c=W
goto a
}
aw= *_i32(a,uint32(b)+12)
Y=int32(*_i16(a,uint32(l2)+20))
Z= -1
E=aw>>(uint(8-Y*(v+1))%32)&int32(int64(Z<<(uint(Y)%32))^int64(Z))
ax= *_i32(a,uint32(l0)+12)
if ax<=E{c=W
goto a
}
aa=H+E<<2
ay= *_i32(a,uint32(aa))
if ay!=0{goto E
}
F:Fn2721(m,l0,X,o,E)
a=m.M
F=v+1
if V!=F{v=F
goto D
}
az= *_i32(a,uint32(b)+4)
ab=az
w=F+u
goto A
B:V=U
goto C
E: *_i32(a,uint32(aa))=0
goto F
o:aC=Fn2649(m,b+8,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC==0{goto G
}
aE=Fn2649(m,b+4,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE==0{goto H
}
aG= *_i32(a,uint32(b)+8)
ad=aG+g
aH= *_i32(a,uint32(l2)+8)
if aH<ad{goto I
}
aI= *_i32(a,uint32(b)+4)
ae=aI+d
aJ= *_i32(a,uint32(l2)+12)
if aJ<=ae{c=1
goto a
}
h=ad
f=ae
goto c
n:h=0
f=d+1
goto c
G:c=1
goto a
H:c=1
goto a
I:c=1
goto a
}
func Fn3368(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,ag,ah,ai,b,aj,E,ak,j,al,f,d,F,v,k,am int32
var G,an,w,x,H,I,J,l,K,n,L,ao,ap,N,aq,O int32
var ar,as,at,au,av,aw,P,o,e,y,z,Q,R,ax,ay,S int32
var T,h,az,aA,aB,aC,U,V,W,aD,A,aE,p,aF,aG,q int32
var B,aH,aI,aJ,r,aK,aL,aM,aN,aO,X,aP,Y,aQ,aR,aS int32
var aT,aU,aV,Z,aW,i,aX,aY,aa,aZ,c,a0,a1,a2,a3,a4 int32
var a5,a6,a7,s,a8,ab,ac,a9,ba,C,bb,bc,bd,be,bf,bg int32
var bh,bi,bj,g,bk,ad,bl,bm,bn int32
var bo int64
var t,ae,af,D float64
_,_,_=aA,aK,a1
u=0
ag=m.G0
ah=m.G4
if ag-ah<65536{goto k
}
ai=m.G0
b=ai-96
m.G0=b
Fn3096(m,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+44)=0
E= *_i32(a,uint32(l0)+28)
if uint32(E-3)<=4294967293{goto l
}
f=l0+48
d= *(*int32)(unsafe.Add(a,_consts[9]))
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto m
}
N=F
n:if N&255==6{goto o
}
O=Fn11520(m,f,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if O!=0{P=O
goto h
}
as= *(*int32)(unsafe.Add(a,_consts[9]))
if as==0{goto p
}
au= *(*int32)(unsafe.Add(a,_consts[9]))
av= *_i32(a,uint32(au)+4)
Fn11503(m,5,1,av+20,0,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:m.G0=b+96
return
k:base.Wasm_trap_unreachable()
for{}
a:return
l:Fn11502(m,1,2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
d:y=0
if E==1{h=y
goto f
}
z=l0- -64
Q=int32(*_u8(a,uint32(l0)+72))
if Q!=6{goto q
}
S= *_i32(a,uint32(z))
if S==0{h=y
goto f
}
T=S
r:h=T+20
f:if e==0{q=o
goto i
}
az= *(*int32)(unsafe.Add(a,_consts[9]))
aA=Fn11547(m,b+80,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(b)+64)=e
aC= *_i32(a,uint32(e)+4)
if aC&64!=0{goto s
}
U=262
t: *_i32(a,uint32(b)+72)=U
V= *_i32(a,uint32(b)+80)
W= *_i32(a,uint32(V)+16)
aD= *_i32(a,uint32(W)+228)
A=0
Fn12023(m,aD,V,W,A,1,b- -64,A,A)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
p= *_i32(a,uint32(b)+80)
aF= *(*int32)(unsafe.Add(a,_consts[2]))
if aF==0{q=p
goto i
}
aG= *_i32(a,uint32(p)+4)
*_i32(a,uint32(p)+4)=aG|256
g=p
u:bk= *_i32(a,uint32(g))
ad=bk-1
*_i32(a,uint32(g))=ad
if ad==0{goto v
}
bm= *_i32(a,uint32(g)+4)
if bm&-1008!=0{goto b
}
Fn13207(m,g)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
h:o=0
e=P
goto d
m:v= *_i32(a,uint32(f))
if d==0{o=v
e=u
goto d
}
k= *_i32(a,uint32(v)+16)
if k==d{o=v
e=u
goto d
}
am=int32(*_u8(a,uint32(d)+16))
if am&1!=0{goto w
}
J=k
x:l= *_i32(a,uint32(J)+8)
K=base.B2i32(l==d)
if l==d{n=K
goto g
}
if l!=0{J=l
goto x
}
n=K
g:L=n
y:if L!=0{goto z
}
ap=int32(*_u8(a,uint32(l0)+56))
N=ap
goto n
w:G= *_i32(a,uint32(k)+312)
if G==0{goto A
}
an= *_i32(a,uint32(k)+328)
w=an
x=G-1
B:H= *_i32(a,uint32(w))
I=base.B2i32(H==d)
if H==d{n=I
goto g
}
if x!=0{w=w+4
x=x-1
goto B
}
n=I
goto g
A:L=0
goto y
z:ao= *_i32(a,uint32(f))
o=ao
e=u
goto d
o:aq= *_i32(a,uint32(f))
P=aq
goto h
p:Fn11503(m,9,1,0,34,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
q:if Q==1{h=y
goto f
}
R=Fn11520(m,z,2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if R!=0{T=R
goto r
}
Fn11503(m,9,2,0,5,z)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
i:B=q-8
aH= *_i32(a,uint32(B))
if aH==0{goto C
}
aJ= *(*int32)(unsafe.Add(a,_consts[9]))
r=0
aK=Fn13433(m,q,aJ,r,8691172,12,b+48,r,r,r)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(b)+56))
if aM!=4{goto D
}
X= *_i32(a,uint32(B))
aP= *_i32(a,uint32(X)+212)
if aP==0{goto E
}
aV= *_i32(a,uint32(X)+216)
Z=Fn3164(m,aV,B,1,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if Z==0{goto c
}
i=Z
F:if h!=0{goto G
}
aX=Fn3107(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aa=aX
H:Fn34412(m,b+8,aa)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
c=Fn31670(m,i,b+8,b+44)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn34397(m,b+8)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if c==0{goto I
}
bo= *_i64(a,uint32(b)+48)
t=base.F64_mul(base.F64_convert_i64_s(bo),float64(1000))
s=b+44
a8= *_i32(a,uint32(s))
if a8<=0{goto J
}
e:bd= *_i32(a,uint32(b)+44)
if 0<bd{goto K
}
Fn3317(m,l1,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
c:if e==0{goto b
}
g=q
goto u
s:U=6
goto t
C:Fn3101(m,1,9036380)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto c
D:Fn3101(m,1,9064127)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn13803(m,b+48)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto c
E:Y=Fn33563(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(Y))
aS= *_i32(a,uint32(aR)+48)
aT=m.T0[aS].(func(*base.Module,int32)int32)(m,Y)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
i=aT
goto F
G:aa=h
goto H
I:if i!=0{goto L
}
M:a6= *_i32(a,uint32(b)+44)
Fn3101(m,a6,8521218)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto c
L:a3= *_i32(a,uint32(i))
a4= *_i32(a,uint32(a3)+4)
m.T0[a4].(func(*base.Module,int32))(m,i)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto M
N: *_i32(a,uint32(s))=1
goto e
J:ae=float64(1.838821689216e+17)
if base.F64_gt(t,ae)!=0{goto O
}
af=float64(-1.84303902528e+17)
if base.F64_lt(t,af)!=0{goto P
}
a9=Fn34592(m,t)
a=m.M
if a9!=0{goto N
}
ba=int32(*_u8(a,uint32(c)+140))
D=t
C=ba
j: *_f64(a,uint32(c)+128)=D
bb=C&240|9
*_u8(a,uint32(c)+140)=uint8(bb)
base.MemoryFill(m,c+4,int32(0),int32(120))
bc=2
*_u8(a,uint32(c)+124)=uint8(bc)
goto e
O:ab=int32(*_u8(a,uint32(c)+140))
if ab&16!=0{D=ae
C=ab
goto j
}
*_i32(a,uint32(s))=1
goto e
P:ac=int32(*_u8(a,uint32(c)+140))
if ac&16!=0{D=af
C=ac
goto j
}
*_i32(a,uint32(s))=1
goto e
K:be= *_i32(a,uint32(c))
bf= *_i32(a,uint32(be)+4)
m.T0[bf].(func(*base.Module,int32))(m,c)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(b)+44)
Fn3101(m,bh,9556369)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto c
v:Fn13596(m,g)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
goto b
}
func Fn3996(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,f,j,w,x,X,Y,J,Z,K,aa,ab,ac,L,ad,d int32
var N,O,k,l,y,z,e,P,A,n,B,o,Q,C,D,ae int32
var R,p,E,S,F,af,T,U,ag,G,V,b,g,q,h,r int32
var s,ah,t,W,u,v,H,I,ai,i int32
c=l0+40
f=int32(*_u8(a,uint32(l0)+40))
if f!=0{goto j
}
L= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=L+1
ad=int32(*_u8(a,uint32(L)))
d=ad
k:if 0<=base.I32_extend8_s(d){goto l
}
N=d&255
if N==128{goto m
}
if N==255{goto c
}
O= *_i32(a,uint32(l1))
if O!=l2{k=O
l=d
goto d
}
*_u8(a,uint32(c))=uint8(d)
return 3145727
a:return i
n: *_i32(a,uint32(l1))=p+1
U=2097151
ag=int32(*_u8(a,uint32(p)))
G=255
V=ag+(S&G*12600+E&G*1260+F&G*10)
b=V-1687218
if 1237575<uint32(b){i=U
goto a
}
if uint32(V-1726637)<149581{i=U
goto a
}
if b==7457{goto o
}
g=207
q=0
p:h=int32(uint32(g-q)>>1)+q
r= *_i32(a,uint32(h<<3)+uint32(_consts[10]))
if uint32(r)<uint32(b){goto q
}
if uint32(r)<=uint32(b){goto b
}
t=h-1
if t==0{goto b
}
W= *_i32(a,uint32(t<<3)+uint32(_consts[10]))
if uint32(W)<=uint32(b){H=t
I=W
goto e
}
u=t
v=q
f:if uint32(v)<uint32(u){g=u
q=v
goto p
}
H=h
I=r
e:ai= *_i32(a,uint32(H<<3)+uint32(_consts[11]))
i=ai+(b-I)
goto a
c:return 2097151
g:af=int32(*_u8(a,uint32(p)))
if 245<uint32((af-58)&255){goto n
}
*_u8(a,uint32(l0)+42)=uint8(F)
*_u8(a,uint32(l0)+41)=uint8(E)
T=1
*_u8(a,uint32(l0)+40)=uint8(T)
*_u8(a,uint32(l0)+32)=uint8(T)
goto c
h: *_u8(a,uint32(l0)+40)=uint8(R)
return 3145727
i:Q=1
C=o+Q
*_i32(a,uint32(l1))=C
D=int32(*_u8(a,uint32(o)))
if uint32((D+Q)&255)<=129{goto r
}
if l2!=C{p=C
E=n
S=B
F=D
goto g
}
*_u8(a,uint32(l0)+42)=uint8(D)
*_u8(a,uint32(l0)+41)=uint8(n)
R=B
goto h
d:y=k+1
*_i32(a,uint32(l1))=y
z=int32(*_u8(a,uint32(k)))
e=base.I32_extend8_s(z)
if uint32((z-58)&255)<=245{goto s
}
if l2!=y{goto t
}
*_u8(a,uint32(l0)+41)=uint8(e)
R=l
goto h
j:j=int32(*_u8(a,uint32(l0)+41))
w=int32(*_u8(a,uint32(l0)+42))
if w!=0{goto u
}
if j!=0{goto v
}
K=0
*_u8(a,uint32(l0)+40)=uint8(K)
aa=int32(*_u8(a,uint32(l0)+32))
if aa==K{goto w
}
ac=0
*_u8(a,uint32(l0)+32)=uint8(ac)
d=f
goto k
u:x=0
*_u8(a,uint32(c)+2)=uint8(x)
*_u16(a,uint32(c))=uint16(x)
X=int32(*_u8(a,uint32(l0)+32))
if X!=x{*_u8(a,uint32(c))=uint8(w)
return j
}
Y= *_i32(a,uint32(l1))
p=Y
E=j
S=f
F=w
goto g
v:J=0
*_u8(a,uint32(c)+2)=uint8(J)
*_u16(a,uint32(c))=uint16(J)
Z= *_i32(a,uint32(l1))
n=j
B=f
o=Z
goto i
w:ab= *_i32(a,uint32(l1))
k=ab
l=f
goto d
l:return d&255
m:return 8364
s:if-1<=e{goto x
}
y:if uint32(e)<127{goto z
}
P= -260
A:A= *_i32(a,uint32(l&255*760+P+z<<2)+uint32(_consts[12]))
*_i32(a,uint32(l0)+24)=A
if A!=2097151{i=A
goto a
}
B:if e<0{i=2097151
goto a
}
*_i32(a,uint32(l1))=k
return 2097151
x:if 62<uint32((e+-64)&255){goto B
}
goto y
z:P= -256
goto A
t:n=e
B=l
o=y
goto i
r: *_i32(a,uint32(l1))=o
ae=1
*_u8(a,uint32(l0)+32)=uint8(ae)
*_u8(a,uint32(l0)+40)=uint8(n)
return 2097151
o:return 59335
C:H=h
I=r
goto e
b:goto C
q:s=h+1
if uint32(g)<=uint32(s){u=g
v=s
goto f
}
ah= *_i32(a,uint32(s<<3)+uint32(_consts[10]))
if uint32(b)<uint32(ah){goto b
}
u=g
v=s
goto f
}
func Fn4454(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,ab,b,g,ac,r,ad,ae,x,y,af,z,c,A,ag,B int32
var C,ah,ai,D,s,h,aj,i,j,k,l,ak,E,al,am,an int32
var ao,ap,aq,ar,F,G,H,as,at,au,I,av,J,t,K,L int32
var aw,ax,n,N,o,ay,p,az,O,P,Q,aA,aB,R,aC,aD int32
var aE,aF,aG,S,aH,u,aI,T,aJ,aK,aL,U,aM,aN,V,v int32
var aO,W,d,w,aP,aQ,X,aR,aS,aT,Y,aU,Z,e,f,aV int32
var aa,aW int32
q=0
ab=m.G0
b=ab-16
m.G0=b
g= *_i32(a,uint32(l0)+28)
if uint32(g)<=2{goto g
}
r=l0+48
ad=int32(*_u8(a,uint32(l0)+56))
if ad==6{goto h
}
x=1
y=Fn11520(m,r,x)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if y!=0{z=y
goto d
}
i=r
j=9
k=x
l=4
c:Fn11503(m,j,k,0,l,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:m.G0=b+16
return
i:E=Fn4414(m,z,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if E==0{goto b
}
if h!=0{goto j
}
ap= *_i32(a,uint32(s)+16)
aq=Fn4408(m,s+20,ap,b+8,b+12,0,2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq== -1{goto b
}
F=1
k:G=l0+80
H= *_i32(a,uint32(b)+12)
switch H{case 0:goto l
case 1:goto m
default:}
J=g-2
t=G
K=0
L=J
n:aw=Fn4455(m,t)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
n=aw+K
N=L-1
if N!=0{t=t+16
K=n
L=N
goto n
}
o=Fn11470(m,n,4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
p=Fn11470(m,n,4)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+4)=0
O=l0- -64
P=J
o:Q=O+16
aA=Fn4456(m,Q,o,p,b+4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto p
}
aC= *_i32(a,uint32(b)+8)
Fn11415(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn11415(m,o)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn11415(m,p)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[2]))
if aG!=0{goto e
}
S=0
Fn10898(m,S,2,8598103,S)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
g:Fn11502(m,3,-1)
a=m.M
ac=m.ExcPending
if ac==0{i=q
j=1
k=q
l=0
goto c
}
a:return
d:c=l0- -64
A=int32(*_u8(a,uint32(l0)+72))
if A!=6{goto q
}
ai= *_i32(a,uint32(c))
D=ai
r:s=D
h=0
s:aj=int32(*_u8(a,uint32(l0)+27))
if aj&8==0{goto i
}
i=c
j=10
k=g
l=0
goto c
h:ae= *_i32(a,uint32(r))
z=ae
goto d
q:if A==7{goto t
}
B=2
C=Fn11520(m,c,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if C!=0{D=C
goto r
}
i=c
j=9
k=B
l=26
goto c
t:ag= *_i32(a,uint32(c))
s=q
h=ag
goto s
j:am= *(*int32)(unsafe.Add(a,_consts[13]))
an=Fn4407(m,h,b+8,b+12,2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an== -1{goto b
}
F=base.B2i32(h!=am)
goto k
f:Fn11415(m,V)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
W=2
d=G
u:w=W+1
aP=int32(*_u8(a,uint32(d+8)))
if aP==10{goto v
}
X=d
w:aR=Fn4457(m,w,X,v,E)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto x
}
aT= *(*int32)(unsafe.Add(a,_consts[2]))
if aT==0{goto y
}
z: *_i32(a,uint32(l1)+8)=2
goto b
m:I= *_i32(a,uint32(b)+8)
av= *_i32(a,uint32(I))
V=I
v=av
goto f
l:as= *_i32(a,uint32(b)+8)
Fn11415(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn11511(m,2,8856889,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
A:u= *_i32(a,uint32(b)+8)
aI=int32(*(*uint8)(unsafe.Add(a,_consts[14])))
T=Fn4434(m,o,p,n,u,H,aI,F)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn11415(m,o)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn11415(m,p)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if T!=0{V=u
v=T
goto f
}
U=0
Fn10898(m,U,2,8856422,U)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn11415(m,u)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto e
p:R=P-1
if R!=0{O=Q
P=R
goto o
}
goto A
B:Z= *_i32(a,uint32(v)+4)
e=Fn37997(m,Z)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
aa=f+20
if e!=0{goto C
}
D: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
aW=0
*_u8(a,uint32(e+aa))=uint8(aW)
goto b
v:aQ= *_i32(a,uint32(d))
X=aQ+8
goto w
x:if w==g{goto B
}
W=w
d=d+16
goto u
y:Y=0
Fn10898(m,Y,2,8598103,Y)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto z
C:base.MemoryCopy(m,aa,Z,e)
goto D
}
func Fn4548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,y,h,b,c,i,j,g,q,D,u,z,r,n,A,B int32
var v,w,k,x,C,d,l,o,e,f,p,s int32
t= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l1))
h=t+y
if y==0{goto h
}
if l3==0{goto h
}
b=l2
c=t
m:i=c+1
j=int32(*_u8(a,uint32(c)))
if j==27{goto n
}
r= *_i32(a,uint32(l4))
n=base.I32_extend8_s(j)
A=(n-33)&255
if 62<uint32(A){goto i
}
if r!=32{goto i
}
*_i32(a,uint32(b))=j+65344
o=i
d:e=o
f=b+4
c:if uint32(h)<=uint32(e){p=e
s=f
goto e
}
if uint32(f)<uint32(l2+l3<<2){b=f
c=e
goto m
}
p=e
s=f
e: *_i32(a,uint32(l0))=p
*_i32(a,uint32(l1))=h-p
return(s-l2)>>2
h:p=t
s=l2
goto e
b: *_i32(a,uint32(b))= -1
o=l
goto d
f:if 0<=n{goto o
}
if 62<uint32((n+95)&255){l=i
goto b
}
*_i32(a,uint32(b))=j+65216
o=i
goto d
a: *_i32(a,uint32(b))=d
o=c+2
goto d
g:d= -1
goto a
j: *_i32(a,uint32(b))= -1
p=h
s=b+4
goto e
p:l=c+2
goto b
n:if h-i<2{goto j
}
g=c+3
q=int32(*_u8(a,uint32(c)+2))
D=int32(*_u8(a,uint32(c)+1))
switch D-36{case 0:goto q
default:goto p
case 4:}
if q&247==66{goto r
}
if q&255!=73{l=g
goto b
}
*_i32(a,uint32(l4))=32
e=g
f=b
goto c
q:if q&253==64{goto s
}
if q&255!=40{l=g
goto b
}
if uint32(h)<=uint32(g){l=g
goto b
}
u=c+4
z=int32(*_u8(a,uint32(c)+3))
if z&253==64{goto t
}
if z!=63{l=u
goto b
}
*_i32(a,uint32(l4))=160
e=u
f=b
goto c
s: *_i32(a,uint32(l4))=128
e=g
f=b
goto c
t: *_i32(a,uint32(l4))=128
e=u
f=b
goto c
r: *_i32(a,uint32(l4))=0
e=g
f=b
goto c
i:if r!=128{goto u
}
if n<33{goto f
}
v:if i==h{goto j
}
B=int32(*_u8(a,uint32(c)+1))
if 93<uint32((B-33)&255){d= -1
goto a
}
v=j*94+B
if r==128{goto w
}
if 19<uint32(A){goto g
}
d=v+54209
goto a
u:if n<33{goto f
}
if r==160{goto v
}
goto f
w:w=v-3135
k=v-3102
if uint32(k)<=170{goto x
}
if uint32(k-1161)<=93{x=k<<1+22654238
goto k
}
if 7840<uint32(k){goto y
}
l:x=w<<1+22573120
k:C=int32(*_u16(a,uint32(x)))
if C!=0{d=C
goto a
}
goto g
y:if 375<uint32(k-8305){goto g
}
x=k<<1+22640478
goto k
x:switch w-31{case 0:d=65340
goto a
case 1:goto z
case 2:goto A
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto l
case 29:goto B
case 49:goto C
case 50:goto D
default:}
if w!=137{goto l
}
d=65506
goto a
D:d=65505
goto a
C:d=65504
goto a
B:d=65293
goto a
A:d=8741
goto a
z:d=65374
goto a
o: *_i32(a,uint32(b))=j
o=i
goto d
}
func Fn4571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,o,p,B,C,D,E,F,G,t,ag,ah,H,I,u,v int32
var w,J,c,d,i,b,K,ai,q,e,aj,ak,x,r,s,L int32
var N,O,P,Q,R,y,al,am,S,T,an,f,U,ao,ap,z int32
var V,W,X,Y,Z,aa,A,aq,ar,ab,ac,j,ad,as,ae,at int32
var au,g,h,af,k,l int32
n=l1<<1
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(o-p)<uint32(n){goto h
}
u=p
v=o
i:if l1==0{k=u
l=v
goto c
}
w=l0
J=l1
c=u
d=v
i=n+1
j:b= *_i32(a,uint32(w))
if b==175{z=41652
goto f
}
if uint32(b)<=1119{q=b<<1+22603168
goto e
}
if uint32(b+-8192)<=4351{q=b<<1+22589024
goto e
}
if uint32(b-19968)<=20991{q=b<<1+22574176
goto e
}
K= *(*int32)(unsafe.Add(a,_consts[15]))
if uint32(b)<uint32(K){goto g
}
ai= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(ai)<=uint32(b){goto g
}
q=(b-K)<<1+22656096
e:e=int32(*_u16(a,uint32(q)))
if e!=0{goto k
}
g:if b<=65339{goto l
}
switch b-65504{case 0:goto m
case 1:goto n
case 2:goto o
default:}
if b==65340{f=8512
goto a
}
p: *_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3349,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto d
}
x=i-3
r= *_i32(a,uint32(l2)+4)
s= *_i32(a,uint32(l2))
if uint32(x)<=uint32(r-s){g=s
h=r
goto b
}
L= *_i32(a,uint32(l2)+24)
N=1
O=r-L-20
P=int32(uint32(O)>>(uint(N)%32))
if uint32(x)<uint32(P){goto q
}
Q=x
r:R=Q+O
y=Fn11479(m,L,N,R,21)
a=m.M
al=m.ExcPending
if al!=0{goto d
}
if y==0{k=s
l=r
goto c
}
am= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=y
S=20
T=y+S
g=T+(s-am)-S
h=T+R
b:af=J-1
if af!=0{w=w+4
J=af
c=g
d=h
i=i-2
goto j
}
k=g
l=h
c: *_i32(a,uint32(l2)+4)=l
*_i32(a,uint32(l2))=k
return
h:B= *_i32(a,uint32(l2)+24)
C=1
D=o-B-20
E=int32(uint32(D)>>(uint(C)%32))
if uint32(n)<uint32(E){goto s
}
F=n
t:G=F+D
t=Fn11479(m,B,C,G,21)
a=m.M
ag=m.ExcPending
if ag!=0{goto d
}
if t==0{k=p
l=o
goto c
}
ah= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
H=20
I=t+H
u=I+(p-ah)-H
v=G+I
goto i
s:F=E
goto t
d:return
f:if uint32(d-c)<uint32(i){goto u
}
j=c
ad=d
v:as=143
*_u8(a,uint32(j))=uint8(as)
ae=128
at=z|ae
*_u8(a,uint32(j)+2)=uint8(at)
au=int32(uint32(z)>>8)|ae
*_u8(a,uint32(j)+1)=uint8(au)
g=j+3
h=ad
goto b
a:U=128
ao=f|U
*_u8(a,uint32(c)+1)=uint8(ao)
ap=int32(uint32(f)>>8)|U
*_u8(a,uint32(c))=uint8(ap)
g=c+2
h=d
goto b
k:if uint32(e)<=127{goto w
}
if uint32(e)<=255{goto x
}
if 32895<uint32(e){z=e
goto f
}
f=e
goto a
y:aj=0
*_u8(a,uint32(c))=uint8(aj)
g=c+1
h=d
goto b
o:f=8780
goto a
n:f=8562
goto a
m:f=8561
goto a
z:f=8514
goto a
l:if b==0{goto y
}
if b==8741{goto z
}
if b!=65293{goto p
}
f=8541
goto a
q:Q=P
goto r
w: *_u8(a,uint32(c))=uint8(e)
g=c+1
h=d
goto b
x: *_u8(a,uint32(c)+1)=uint8(e)
an=142
*_u8(a,uint32(c))=uint8(an)
g=c+2
h=d
goto b
u:V= *_i32(a,uint32(l2)+24)
W=1
X=d-V-20
Y=int32(uint32(X)>>(uint(W)%32))
if uint32(i)<uint32(Y){goto A
}
Z=i
B:aa=Z+X
A=Fn11479(m,V,W,aa,21)
a=m.M
aq=m.ExcPending
if aq!=0{goto d
}
if A==0{k=c
l=d
goto c
}
ar= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=A
ab=20
ac=A+ab
j=ac+(c-ar)-ab
ad=ac+aa
goto v
A:Z=Y
goto B
}
func Fn5320(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,aW,d,w,Z,E,aX,F,aa,G,H,aY,ab,aZ,ac,p int32
var b,a0,ad,ae,af,I,g,J,h,K,a1,a2,L,ag,ah,ai int32
var x,y,a3,a4,a5,aj,ak,N,i,O,j,P,a6,a7,Q,al int32
var am,an,z,A,a8,a9,ba,bb,ao,bc,ap,bd,aq,e,ar,as int32
var be,bf,R,at,bg,bh,au,av,bi,bj,q,aw,ax,ay,S,k int32
var T,l,U,bk,bl,V,az,aA,aB,B,C,bm,bn,bo,bp,aC int32
var n,bq,br,bs,bt,aD,bu,bv,aE,bw,bx,aF,by,bz,bA,bB int32
var bC,bD,aG,bE,aH,bF,aI,W,f,bG,aJ,aK,X,bH,bI,bJ int32
var bK,aL,bL,bM,aM,bN,bO,aN,o,r,s,bP,aO,aP,bQ,aQ int32
var bR,aR,bS,aS,Y,t,bT,u,c,bU,aT,bV,D,bW,bX,aU int32
var bY,aV,bZ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,b8,b9,ca,cb int64
_,_=b0,b3
v=0
aW=m.G0
d=aW-4240
m.G0=d
w=9317794
Fn37763(m)
a=m.M
Z=Fn37989(m,w,61)
a=m.M
if w==Z{goto m
}
E=Z-w
aX=int32(*_u8(a,uint32(E)+uint32(_consts[17])))
if aX!=0{p=v
goto e
}
F= *(*int32)(unsafe.Add(a,_consts[18]))
if F==0{p=v
goto e
}
aa= *_i32(a,uint32(F))
if aa==0{p=v
goto e
}
G=aa
H=F+4
n:aY=Fn38000(m,w,G,E)
a=m.M
if aY==0{goto o
}
p:ac= *_i32(a,uint32(H))
if ac!=0{G=ac
H=H+4
goto n
}
p=v
e:b=p
q:if b!=0{goto r
}
bb= *(*int32)(unsafe.Add(a,_consts[19]))
ao=Fn13251(m,bb,9066081,12)
a=m.M
if ao==0{goto s
}
bc= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(20+bc))
bd= *(*int32)(unsafe.Add(a,_consts[20]))
if ap!=0{goto t
}
aq=bd
u:e=aq
v:if e==0{goto w
}
ar= *_i32(a,uint32(e)+16)
if ar==4{goto x
}
R=ar
y:if R==3{goto z
}
au=R
A:if au!=2{goto k
}
av=2
bi=Fn13678(m,e+20,av,8746113,av)
a=m.M
if bi!=0{goto k
}
q=1
f:if q!=0{goto c
}
b:m.G0=d+4240
return 0
c:b5=Fn13411(m,8401976,19)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aC=base.I32_wrap_i64(b5)
n=Fn11462(m,aC)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(n)+8)=0
*(*int32)(unsafe.Add(a,_consts[21]))=n
*_i32(a,uint32(n)+4)=n+aC
*_i32(a,uint32(n))=n+16
b6=Fn13411(m,8592103,18)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn13253(m,27990608,base.I32_wrap_i64(b6),3952,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
b7=Fn13411(m,8592103,18)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aD=0
Fn13253(m,27990552,base.I32_wrap_i64(b7),aD,aD)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b8=Fn13411(m,8592103,18)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
aE=0
Fn13253(m,27990664,base.I32_wrap_i64(b8),aE,aE)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
b9=Fn13411(m,8592103,18)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aF=0
Fn13253(m,27990720,base.I32_wrap_i64(b9),aF,aF)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
ca=Fn13411(m,8592103,18)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn13253(m,27990776,base.I32_wrap_i64(ca),501,0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
cb=Fn13411(m,8592103,18)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn13253(m,27990832,base.I32_wrap_i64(cb),3953,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
bD= *(*int32)(unsafe.Add(a,_consts[19]))
aG=Fn13251(m,bD,8400270,14)
a=m.M
if aG!=0{goto B
}
W=0
C:if W!=0{goto D
}
f=0
E:if f!=0{goto F
}
G:aJ= *(*int32)(unsafe.Add(a,_consts[22]))
if aJ==0{o=f
goto g
}
aK=aJ
X=27821268
H:bH=Fn13814(m,aK,d+144)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{goto l
}
bJ=Fn14104(m,d+144,d)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=0{goto l
}
o=d+144
g:r=Fn37997(m,o)
a=m.M
s=Fn11462(m,(r+28)&-8)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(s)+16)=r
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
aO=s+20
if r!=0{goto I
}
J: *(*int32)(unsafe.Add(a,_consts[23]))=s
aP=0
*_u8(a,uint32(r+aO))=uint8(aP)
bQ= *(*int32)(unsafe.Add(a,_consts[19]))
aQ=Fn13251(m,bQ,8968013,12)
a=m.M
if aQ!=0{goto K
}
Y=aP
L:if Y!=0{goto M
}
t=0
N:if t==0{goto d
}
bT=int32(*_u8(a,uint32(t)))
if bT==0{goto d
}
u=Fn37997(m,t)
a=m.M
c=Fn11462(m,(u+28)&-8)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
*_i32(a,uint32(c)+16)=u
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
aT=c+20
if u!=0{goto O
}
P:bV=0
*_u8(a,uint32(u+aT))=uint8(bV)
D=Fn693(m,c)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=D
if D!=0{goto Q
}
R:aU= *_i32(a,uint32(c)+4)
if aU&64!=0{goto d
}
bY= *_i32(a,uint32(c))
aV=bY-1
*_i32(a,uint32(c))=aV
if aV!=0{goto d
}
if aU&128!=0{goto S
}
Fn11415(m,c)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
d:b0=28088664
b1= *(*int32)(unsafe.Add(a,_consts[25]))
*(*int32)(unsafe.Add(a,_consts[25]))=b1|65536
b2= *(*int32)(unsafe.Add(a,_consts[26]))
if b2==0{goto T
}
U: *(*int64)(unsafe.Add(a,_consts[27]))=0
*(*int32)(unsafe.Add(a,_consts[28]))=0
goto b
V:aw=8746113
ax=int32(*_u8(a,uint32(b)))
if ax!=0{goto W
}
aB=aw
X:B=aB
C=0
h:bm=Fn37838(m,C)
a=m.M
bn=int32(*_u8(a,uint32(B)))
bo=Fn37838(m,bn)
a=m.M
if bm-bo!=0{goto b
}
goto c
m:b=0
goto q
Y:p=ab+1
goto e
o:ab=G+E
aZ=int32(*_u8(a,uint32(ab)))
if aZ==61{goto Y
}
goto p
r:a0=Fn37997(m,b)
a=m.M
switch a0-1{case 0:goto Z
case 1:goto V
case 2:default:goto b
}
ae=8866974
af=int32(*_u8(a,uint32(b)))
if af!=0{goto aa
}
ai=ae
ab:x=ai
y=0
i:a3=Fn37838(m,y)
a=m.M
a4=int32(*_u8(a,uint32(x)))
a5=Fn37838(m,a4)
a=m.M
if a3-a5==0{goto b
}
aj=8578816
ak=int32(*_u8(a,uint32(b)))
if ak!=0{goto ac
}
an=aj
ad:z=an
A=0
j:a8=Fn37838(m,A)
a=m.M
a9=int32(*_u8(a,uint32(z)))
ba=Fn37838(m,a9)
a=m.M
if a8-ba==0{goto c
}
goto b
Z:ad=int32(*_u8(a,uint32(b)))
if ad==49{goto c
}
if ad==121{goto c
}
goto b
aa:I=b+1
g=ae
J=2
h=af
ae:K=int32(*_u8(a,uint32(g)))
if K==0{x=g
y=h
goto i
}
if J==0{x=g
y=h
goto i
}
if h!=K{goto af
}
ag:L=1
ag=g+L
ah=int32(*_u8(a,uint32(I)))
if ah!=0{I=I+L
g=ag
J=J-L
h=ah
goto ae
}
ai=ag
goto ab
af:a1=Fn37838(m,h)
a=m.M
a2=Fn37838(m,K)
a=m.M
if a1!=a2{x=g
y=h
goto i
}
goto ag
ac:N=b+1
i=aj
O=2
j=ak
ah:P=int32(*_u8(a,uint32(i)))
if P==0{z=i
A=j
goto j
}
if O==0{z=i
A=j
goto j
}
if j!=P{goto ai
}
aj:Q=1
al=i+Q
am=int32(*_u8(a,uint32(N)))
if am!=0{N=N+Q
i=al
O=O-Q
j=am
goto ah
}
an=al
goto ad
ai:a6=Fn37838(m,j)
a=m.M
a7=Fn37838(m,P)
a=m.M
if a6!=a7{z=i
A=j
goto j
}
goto aj
s:e=0
goto v
t:aq=ap
goto u
w:q=0
goto f
x:as=4
be=Fn13678(m,e+20,as,8879606,as)
a=m.M
if be!=0{bf= *_i32(a,uint32(e)+16)
R=bf
goto y
}
q=1
goto f
k:bj=Fn37968(m,e+20)
a=m.M
q=base.B2i32(bj!=0)
goto f
z:at=3
bg=Fn13678(m,e+20,at,8578816,at)
a=m.M
if bg!=0{bh= *_i32(a,uint32(e)+16)
au=bh
goto A
}
q=1
goto f
W:ay=1
S=b+ay
k=aw
T=ay
l=ax
ak:U=int32(*_u8(a,uint32(k)))
if U==0{B=k
C=l
goto h
}
if T==0{B=k
C=l
goto h
}
if l!=U{goto al
}
am:V=1
az=k+V
aA=int32(*_u8(a,uint32(S)))
if aA!=0{S=S+V
k=az
T=T-V
l=aA
goto ak
}
aB=az
goto X
al:bk=Fn37838(m,l)
a=m.M
bl=Fn37838(m,U)
a=m.M
if bk!=bl{B=k
C=l
goto h
}
goto am
a:return 0
an:bL=Fn13814(m,f,d+144)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if bL==0{o=f
goto g
}
aM=d+144
bN=Fn14104(m,aM,d)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{goto ao
}
aN=aM
ap:o=aN
goto g
B:bE= *_i32(a,uint32(aG))
aH= *_i32(a,uint32(bE+20))
bF= *(*int32)(unsafe.Add(a,_consts[20]))
if aH!=0{goto aq
}
aI=bF
ar:W=aI
goto C
aq:aI=aH
goto ar
D:f=W+20
goto E
F:bG=int32(*_u8(a,uint32(f)))
if bG!=0{goto an
}
goto G
as:o=f
goto g
l:aL= *_i32(a,uint32(X))
if aL!=0{aK=aL
X=X+4
goto H
}
goto as
ao:aN=f
goto ap
I:base.MemoryCopy(m,aO,o,r)
goto J
K:bR= *_i32(a,uint32(aQ))
aR= *_i32(a,uint32(bR+20))
bS= *(*int32)(unsafe.Add(a,_consts[20]))
if aR!=0{goto at
}
aS=bS
au:Y=aS
goto L
at:aS=aR
goto au
M:t=Y+20
goto N
O:base.MemoryCopy(m,aT,t,u)
goto P
Q:bX= *_i32(a,uint32(D)+24)
*_i32(a,uint32(D)+24)=bX+1
goto R
S:Fn38023(m,c)
a=m.M
goto d
T:b3=28090760
b4= *(*int32)(unsafe.Add(a,_consts[29]))
*(*int32)(unsafe.Add(a,_consts[26]))=b4
*(*int32)(unsafe.Add(a,_consts[29]))=3954
goto U
}
func Fn5531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var r,O,b,i,o,P,Q,c,d,R,S,T,U,V,f,W int32
var X,y,z,A,Y,g,e,h,B,Z,aa,ab,j,s,ac,ad int32
var ae,af,ag,ah,ai,k,aj,l,ak,C,al,p,D,E,am,q int32
var an,ao,t,ap,aq,u,ar,as,F,at,v,G,au,H,av,aw int32
var I,ax,ay,az,aA,aB,aC,J,aD,aE,aF,aG,aH,aI,aJ,K int32
var aK,aL,aM int32
var aN,aO,L,N,aP,aQ,w,n,aR,aS int64
var x,aT,aU float64
r=0
O=m.G0
b=O-16
m.G0=b
if l4!=0{goto i
}
i=r
j:o=i+l1
if o!=0{goto k
}
c=r
l:if l4!=0{goto m
}
g=r
n:if 0<l1{goto o
}
p:E= *_i32(a,uint32(l0))
am=int32(*_u8(a,uint32(E)+6))
if am&4==0{u=E
goto g
}
q=Fn11446(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l0))
base.MemoryCopy(m,q,ao,int32(156))
t= *_i32(a,uint32(q)+8)
ap=int32(*_u8(a,uint32(t)+4))
if ap&64!=0{u=q
goto g
}
aq= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aq+1
u=q
g:ar= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(l0)+8)
F=0
Fn12023(m,u,ar,as,b,o,c,F,F)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if c!=0{goto q
}
r:if l4!=0{goto s
}
I=0
t:if I==0{goto u
}
if g==0{goto d
}
aH=int32(*_u8(a,uint32(b)+8))
if aH==0{goto e
}
aI= *_i32(a,uint32(g))
Fn13803(m,aI+8)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aS= *_i64(a,uint32(b)+4)
K= *_i32(a,uint32(g))
aK= *_i32(a,uint32(b))
*_i32(a,uint32(K)+8)=aK
*_i64(a,uint32(K)+12)=aS
*_i32(a,uint32(b)+8)=0
d:aL=int32(*_u8(a,uint32(b)+8))
if aL==0{goto e
}
Fn13803(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
e:m.G0=b+16
return
i:i=2
goto j
k:P=Fn11465(m,o,16,0)
a=m.M
Q=m.ExcPending
if Q==0{c=P
goto l
}
a:return
m:d=Fn23011(m,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if d==0{goto v
}
T=int32(*_u8(a,uint32(d)+8))
if T!=0{goto w
}
f=Fn11437(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(f))=111669149697
*_i32(a,uint32(f)+24)=0
X= *(*int32)(unsafe.Add(a,_consts[30]))
*_i32(a,uint32(f)+16)=X
aN= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(f)+8)=aN
y=778
*_i32(a,uint32(d)+8)=y
*_i32(a,uint32(d))=f
z=f
A=y
x:Y= *_i32(a,uint32(d)+4)
*_i32(a,uint32(c)+8)=A
*_i32(a,uint32(c)+4)=Y
*_i32(a,uint32(c))=z
aO= *_i64(a,uint32(d)+16)
L=aO+1
*_i64(a,uint32(d)+16)=L
*_i32(a,uint32(c)+24)=4
*_i64(a,uint32(c)+16)=L
g=d
goto n
v:Fn11415(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto e
w:U= *_i32(a,uint32(d))
V= *_i32(a,uint32(d)+8)
z=U
A=V
goto x
o:e=l2
h=c+i<<4
B=l1
y:Z= *_i32(a,uint32(e))
aa=int32(*_u16(a,uint32(Z)+16))
ab=int32(*_u8(a,uint32(aa&63)+uint32(_consts[32])))
switch ab-1{case 0:goto z
case 1:goto A
default:case 4:p=1
goto f
}
af= *_i32(a,uint32(e))
ag=Fn22981(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(e))
k=Fn22982(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l=Fn11462(m,(k+28)&-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
C=l+20
if k!=0{goto B
}
C: *_i32(a,uint32(h))=l
al=0
*_u8(a,uint32(k+C))=uint8(al)
p=262
f: *_i32(a,uint32(h+8))=p
D=B-1
if D!=0{e=e+4
h=h+16
B=D
goto y
}
goto p
A:ad= *_i32(a,uint32(e))
aT=Fn22984(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_f64(a,uint32(h))=aT
p=5
goto f
z:j= *_i32(a,uint32(e))
N=0
s=int32(*_u16(a,uint32(j)+16))
if s&36!=0{goto D
}
if s&8!=0{goto E
}
if s&18==0{w=N
goto h
}
ac= *_i32(a,uint32(j)+8)
if ac==0{w=N
goto h
}
aQ=Fn22864(m,j)
a=m.M
w=aQ
h:n=w
c: *_i64(a,uint32(h))=n
p=4
goto f
D:aP= *_i64(a,uint32(j))
n=aP
goto c
E:x= *_f64(a,uint32(j))
if base.F64_lt(x,float64(-9.223372036854775e+18))!=0{goto F
}
if base.F64_gt(x,float64(9.223372036854775e+18))!=0{goto G
}
n=base.I64_trunc_sat_f64_s(x)
goto c
F:n=int64(-9223372036854775807-1)
goto c
G:n=9223372036854775807
goto c
B:base.MemoryCopy(m,C,ag,k)
goto C
q:if 0<l1{goto H
}
I:if l4!=0{goto J
}
K:Fn11415(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto r
H:v=c+i<<4
G=i
L:Fn13803(m,v)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
H=G+1
if H<o{v=v+16
G=H
goto L
}
goto I
J:Fn13803(m,c+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto K
s:I=l2
goto t
u:ax=int32(*_u8(a,uint32(b)+8))
switch ax{case 0:goto M
case 1:goto N
default:case 4:goto O
case 5:goto P
case 6:goto Q
}
aB=Fn13648(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto b
}
Q:J= *_i32(a,uint32(b))
aD= *_i32(a,uint32(J)+16)
Fn22999(m,l3,J+20,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
b:if g==0{goto d
}
Fn13803(m,g)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto d
M:Fn22996(m,l3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
P:aU= *_f64(a,uint32(b))
Fn22995(m,l3,aU)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
N:Fn22998(m,l3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
O:aR= *_i64(a,uint32(b))
Fn22997(m,l3,aR)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
goto b
}
func Fn5841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,al,i,k,am,an,ao,ap,aq,ar,A,B,as,C,D,at int32
var e,E,au,F,f,l,n,o,G,H,I,p,J,q,K,L int32
var N,O,av,g,P,aw,Q,h,r,s,t,R,S,T,u,U int32
var v,V,W,X,Y,Z,b,aa,ab,ac,ad,ae,ax,ay,af,az int32
var aA,ag,ah,aB,w,ai,c,d,x,aj,y,aC,aD,j,ak int32
z=0
*_i32(a,uint32(l3))=z
*_i32(a,uint32(l2))=z
if uint32(l1)<2{j= -1
goto c
}
Fn5844(m)
a=m.M
al=m.ExcPending
if al!=0{goto g
}
i=Fn37982(m,l0,47,l1)
a=m.M
if i==0{goto d
}
if l0==i{goto d
}
k=i-l0
am=int32(*_u8(a,uint32(i-1)))
if am!=58{goto h
}
if uint32(l1-1)<=uint32(k){goto h
}
an=int32(*_u8(a,uint32(i)+1))
if an!=47{goto h
}
*_i32(a,uint32(l2))=0
*_i32(a,uint32(l3))= -2
return-1
j:ak= -1
*_i32(a,uint32(l3))=ak
*_i32(a,uint32(l2))=i
return ak
e:return-1
c:return j
g:return 0
d:ar= *(*int32)(unsafe.Add(a,_consts[33]))
A=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if ar|A&1==0{goto b
}
if l6!=0{goto o
}
D= *(*int32)(unsafe.Add(a,_consts[35]))
if D!=0{goto p
}
q:if A&1==0{goto b
}
O= *(*int32)(unsafe.Add(a,_consts[36]))
if O==0{goto b
}
av= *(*int32)(unsafe.Add(a,_consts[37]))
g=av
P=O<<5
r:aw=int32(*_u8(a,uint32(g+8)))
if aw==0{goto f
}
Q= *_i32(a,uint32(g+24))
h= *_i32(a,uint32(Q)+16)
if uint32(l1)<uint32(h){goto f
}
r=0
if h==r{v=r
goto k
}
s=l0
t=Q+20
R=h
s:S=int32(*_u8(a,uint32(s)))
T=int32(*_u8(a,uint32(t)))
if S==T{goto t
}
v=S-T
k:if v!=0{goto f
}
if l1==h{c=l1
d=g
goto a
}
V=int32(*_u8(a,uint32(l0+h)))
if V==0{goto u
}
if V!=47{goto f
}
c=h
d=g
a:x= *_i32(a,uint32(d))
aj= *_i32(a,uint32(x)+4)
*_i32(a,uint32(l3))=aj
*_i32(a,uint32(l2))=l0+(c-aj)
y=0
switch l4{case 0:goto v
case 1:goto w
case 2:j=y
goto c
default:goto e
}
h:ao=Fn13251(m,27992576,l0,k)
a=m.M
if ao!=0{goto j
}
ap=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if ap!=1{goto d
}
aq=Fn13251(m,27992832,l0,k)
a=m.M
if aq!=0{goto j
}
goto d
b:Y=Fn37982(m,l0+1,46,l1)
a=m.M
if Y==0{j= -1
goto c
}
Z=l0+l1
b=Y
l:if l0==b{goto m
}
aa=int32(*_u8(a,uint32(b-1)))
if aa!=0{goto x
}
ab=0
y:if ab!=0{goto m
}
ac=Fn37982(m,b+1,46,Z-1-b)
a=m.M
if ac!=0{b=ac
goto l
}
return-1
o:B=Fn13251(m,27992512,l0,l1)
a=m.M
if B!=0{c=l1
d=B
goto a
}
as=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if as!=1{goto b
}
C=Fn13251(m,27992888,l0,l1)
a=m.M
if C!=0{c=l1
d=C
goto a
}
goto b
p:at= *(*int32)(unsafe.Add(a,_consts[38]))
e=at
E=D<<5
z:au=int32(*_u8(a,uint32(e+8)))
if au==0{goto i
}
F= *_i32(a,uint32(e+24))
f= *_i32(a,uint32(F)+16)
if uint32(l1)<uint32(f){goto i
}
l=0
if f==l{q=l
goto n
}
n=l0
o=F+20
G=f
A:H=int32(*_u8(a,uint32(n)))
I=int32(*_u8(a,uint32(o)))
if H==I{goto B
}
q=H-I
n:if q!=0{goto i
}
if l1==f{c=l1
d=e
goto a
}
K=int32(*_u8(a,uint32(l0+f)))
if K==0{goto C
}
if K==47{c=f
d=e
goto a
}
i:L=32
N=E-L
if N!=0{e=e+L
E=N
goto z
}
goto q
B:p=1
J=G-p
if J!=0{n=n+p
o=o+p
G=J
goto A
}
q=l
goto n
C:c=f
d=e
goto a
f:W=32
X=P-W
if X!=0{g=g+W
P=X
goto r
}
goto b
t:u=1
U=R-u
if U!=0{s=s+u
t=t+u
R=U
goto s
}
v=r
goto k
u:c=h
d=g
goto a
m:ad=Fn37982(m,b,47,Z-b)
a=m.M
*_i32(a,uint32(l2))=b
if ad==0{goto D
}
af=ad-b
*_i32(a,uint32(l3))=af
az=Fn5845(m,l0,b,af,l4,l5)
a=m.M
aA=m.ExcPending
if aA!=0{goto g
}
if az==0{goto E
}
ag=46
ah=Fn37989(m,b+1,ag)
a=m.M
aB=int32(*_u8(a,uint32(ah)))
if aB==ag{goto F
}
w=0
G:if w!=0{goto H
}
return-1
x:ab=base.B2i32(aa!=47)
goto y
D:ae=Fn37997(m,b)
a=m.M
*_i32(a,uint32(l3))=ae
ax=Fn5845(m,l0,b,ae,l4,l5)
a=m.M
ay=m.ExcPending
if ay!=0{goto g
}
return ax
E:return 0
F:w=ah
goto G
H:ai=0
*_i32(a,uint32(l3))=ai
*_i32(a,uint32(l2))=ai
b=w
goto l
w:aD=int32(*_u8(a,uint32(x)+268))
if aD&128!=0{goto e
}
j=y
goto c
v:aC=int32(*_u8(a,uint32(x)+268))
if aC&128!=0{j=y
goto c
}
goto e
goto e
}
func Fn5872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var X,b,c,Y,A,Z,q,aa,ab,ac,ad,ae,B,C,r,s int32
var D,af,E,ag,F,t,G,u,ah,ai,aj,ak,h,v,al,H int32
var w,I,n,o,J,am,an,K,x,L,y,p,N,ao,ap,O int32
var aq,i,ar,as,at,au,P,av,aw,Q,ax,ay,az,R,aA,aB int32
var aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,e,f,d,aO int32
var aP,j,aQ,aR,aS,aT,aU,aV,aW,k,l,aX,aY,aZ,S,a0 int32
var a1,a2,a3,a4,a5,T,a6,a7,U,a8,a9,ba,bb,V,bc,g int32
var W,bd,be,z,bf int64
_,_,_,_,_=ak,aT,aY,a6,bd
X=m.G0
b=X-96
m.G0=b
c=Fn5868(m,l0,l3,l1,9137603,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if c==0{goto l
}
q= *_i32(a,uint32(c))
if q==0{goto e
}
aa= *_i32(a,uint32(c)+12)
if aa==0{goto e
}
ab= *_i32(a,uint32(c)+20)
if ab!=0{goto m
}
e:Fn9400(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn11194(m,l0,l3,l2,61,9590796,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
g=0
b:m.G0=b+96
return g
a:return 0
l:A=0
Fn11194(m,l0,l3,l2,24,9061585,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=A
goto b
m:ae= *_i32(a,uint32(q)+16)
if ae==4{goto n
}
o:Fn9400(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+80)=l1
Fn11194(m,l0,l3,l2,44,9590617,b+80)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g=0
goto b
p:Fn5844(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=27992512
h= *_i32(a,uint32(c)+12)
W= *_i64(a,uint32(h)+8)
if W==0{goto q
}
z=W
r:v= *(*int32)(unsafe.Add(a,_consts[38]))
al= *(*int32)(unsafe.Add(a,_consts[39]))
H= *_i32(a,uint32(v+(al|base.I32_wrap_i64(z))<<2))
if H== -1{goto s
}
w=H+v
I= *_i32(a,uint32(w)+24)
if I==h{y=w
goto f
}
n=w
o=I
t:bf= *_i64(a,uint32(n)+16)
if bf!=z{goto d
}
if o==0{goto d
}
J= *_i32(a,uint32(o)+16)
am= *_i32(a,uint32(h)+16)
if J!=am{goto d
}
an=Fn37983(m,o+20,h+20,J)
a=m.M
if an==0{y=n
goto f
}
d:K= *_i32(a,uint32(n)+12)
if K== -1{goto u
}
x=K+v
L= *_i32(a,uint32(x)+24)
if L!=h{n=x
o=L
goto t
}
y=x
f:p=y
g:N=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if p!=0{goto v
}
if N&1!=0{goto h
}
i:O= *_i32(a,uint32(c)+20)
aq= *_i32(a,uint32(O)+16)
i=Fn11472(m,O+21,aq-1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(c)+12)
at= *_i32(a,uint32(c)+20)
au= *_i32(a,uint32(at)+16)
P=1
av=Fn5893(m,b+88,as,i,au-P,8685424,0,b+92,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av== -1{goto w
}
aD= *_i32(a,uint32(b)+88)
aE= *_i32(a,uint32(aD)+24)
aF= *_i32(a,uint32(aE)+92)
if 2<=aF{goto x
}
Fn9400(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn11415(m,i)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e= *_i32(a,uint32(b)+88)
f= *_i32(a,uint32(e))
d= *_i32(a,uint32(e)+24)
aO= *_i32(a,uint32(d)+92)
if 1<aO{goto j
}
aP= *_i32(a,uint32(d)+96)
if aP!=0{goto j
}
j= *_i32(a,uint32(e)+4)
if j==0{k=d
l=f
goto c
}
aQ= *_i32(a,uint32(f)+220)
if aQ==j{k=d
l=f
goto c
}
aR= *_i32(a,uint32(f)+224)
if aR==j{k=d
l=f
goto c
}
aS= *_i32(a,uint32(d)+80)
if j==aS{k=d
l=f
goto c
}
aT=Fn11207(m,j,3)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(e)+24)
aW= *_i32(a,uint32(e))
k=aV
l=aW
c:aX= *_i32(a,uint32(k)+48)
aY=Fn13309(m,l+40,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
S= *_i32(a,uint32(e))
a0= *_i32(a,uint32(S)+216)
*_i32(a,uint32(S)+216)=a0-1
Fn11415(m,e)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
y:a5=int32(*_u8(a,uint32(f)+268))
if a5&16==0{goto z
}
A:U= *_i32(a,uint32(b)+92)
if U==0{goto B
}
*_i32(a,uint32(b)+64)=U
Fn11194(m,l0,l3,l2,24,8635152,b- -64)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+92)
Fn11415(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g=1
goto b
n:B=q+20
C=8683553
if B==C{goto C
}
r=B
s=C
D=4
D:af=int32(*_u8(a,uint32(r)))
E=int32(*_u8(a,uint32(af)+uint32(_consts[5])))
ag=int32(*_u8(a,uint32(s)))
F=int32(*_u8(a,uint32(ag)+uint32(_consts[5])))
if E==F{goto E
}
u=E-F
k:if u==0{goto p
}
goto o
C:u=0
goto k
F:u=0
goto k
E:t=1
G=D-t
if G!=0{r=r+t
s=s+t
D=G
goto D
}
goto F
q:bd=Fn13772(m,h)
a=m.M
be= *_i64(a,uint32(h)+8)
z=be
goto r
s:p=0
goto g
u:p=0
goto g
h:Fn9400(m,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
V=0
Fn11194(m,l0,l3,l2,37,8407131,V)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g=V
goto b
v:if N&1==0{goto i
}
ao= *_i32(a,uint32(p))
ap=int32(*_u8(a,uint32(ao)+268))
if ap&128!=0{goto i
}
goto h
w:Q= *_i32(a,uint32(b)+92)
if Q!=0{goto G
}
*_i32(a,uint32(b)+16)=l1
R=16
Fn11194(m,l0,l3,l2,R,8456526,b+R)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
H:Fn11415(m,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn9400(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=0
goto b
G: *_i32(a,uint32(b)+36)=Q
*_i32(a,uint32(b)+32)=l1
Fn11194(m,l0,l3,l2,24,8630157,b+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b)+92)
Fn11415(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto H
x:aG= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+52)=aG
*_i32(a,uint32(b)+48)=i
Fn11194(m,l0,l3,l2,24,8807734,b+48)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn11415(m,i)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn9400(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b)+88)
Fn5831(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
g=0
goto b
j:a2=int32(*_u16(a,uint32(d)+122))
a3=a2|4
*_u16(a,uint32(d)+122)=uint16(a3)
Fn5831(m,e)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto y
z:T=0
a6=Fn5832(m,f,T,T,b+92)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto A
B:g=1
goto b
}
func Fn7188(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,b,ab,ac,ad,p,c,y,ae,af,z,ag,ah,ai,A,d int32
var B,aj,C,D,E,q,r,F,ak,G,al,H,s,I,e,J int32
var t,am,f,an,ao,u,ap,aq,ar,g,as,at,au,av,v,K int32
var h,L,aw,ax,N,O,ay,i,az,aA,P,aB,aC,aD,aE,w int32
var Q,j,R,aF,aG,S,T,aH,k,aI,aJ,U,aK,l,aL,aM int32
var aN,aO,x,V,n,W,aP,aQ,X,Y,aR,o,aS,aT,Z,aU int32
var aV,aW,aX,aY int32
_,_,_,_=au,aD,aN,aX
aa=m.G0
b=aa-48
m.G0=b
ab= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+44
ac=Fn11538(m,ab,9223099,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto b
}
p= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(p-16))
if c==0{goto g
}
ah= *(*int32)(unsafe.Add(a,_consts[41]))
if c!=ah{goto c
}
ai= *(*int32)(unsafe.Add(a,_consts[42]))
A= *_i32(a,uint32(ai)+100)
d= *_i32(a,uint32(A)+16)
B= *_i32(a,uint32(b)+44)
aj= *_i32(a,uint32(B)+16)
if d!=aj{goto c
}
C=20
D=B+C
E=A+C
if D==E{goto h
}
if d==0{goto d
}
q=D
r=E
F=d
i:ak=int32(*_u8(a,uint32(q)))
G=int32(*_u8(a,uint32(ak)+uint32(_consts[5])))
al=int32(*_u8(a,uint32(r)))
H=int32(*_u8(a,uint32(al)+uint32(_consts[5])))
if G==H{goto j
}
e=G-H
e:J=p-24
t=int32(*_u8(a,uint32(J)))
if t==0{u=t
goto f
}
if e!=0{u=t
goto f
}
am= *_i32(a,uint32(p-32))
f=Fn11802(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if f!=0{goto k
}
ao=int32(*_u8(a,uint32(J)))
u=ao
f:if u&255!=0{goto c
}
if e!=0{goto c
}
ap=Fn11547(m,b+24,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto c
}
ar= *_i32(a,uint32(b)+24)
g=Fn11802(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if g==0{goto c
}
at= *(*int32)(unsafe.Add(a,_consts[43]))
au=Fn11547(m,l1,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
v= *_i32(a,uint32(l1))
*_i32(a,uint32(v-8))=1
*_i32(a,uint32(v-16))=g
*_i32(a,uint32(v-12))=c
K= *_i32(a,uint32(l1))
h= *_i32(a,uint32(g)+8)
*_i32(a,uint32(K)+32)=h
L=6
aw=int32(*_u8(a,uint32(h)+4))
if aw&64!=0{goto l
}
ax= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ax+1
N=262
m: *_i32(a,uint32(K)+40)=N
O= *_i32(a,uint32(l1))
ay= *_i32(a,uint32(g)+12)
i= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(O)+48)=i
az=int32(*_u8(a,uint32(i)+4))
if az&64!=0{goto n
}
aA= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aA+1
P=262
o: *_i32(a,uint32(O)+56)=P
Fn13803(m,b+24)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:m.G0=b+48
return
a:return
g:y= *(*int32)(unsafe.Add(a,_consts[2]))
if y!=0{goto p
}
q:z=0
Fn13876(m,z,8521472,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
p:ae= *_i32(a,uint32(y)+16)
af= *(*int32)(unsafe.Add(a,_consts[44]))
if ae==af{goto b
}
goto q
c:aK= *_i32(a,uint32(b)+44)
l=Fn13252(m,c+48,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if l!=0{goto r
}
aU= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b))=aU
aV= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+4)=aV
aW= *(*int32)(unsafe.Add(a,_consts[44]))
aX=Fn11991(m,aW,0,8457100,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
h:e=0
goto e
d:e=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto e
j:s=1
I=F-s
if I!=0{q=q+s
r=r+s
F=I
goto i
}
goto d
k:aC= *(*int32)(unsafe.Add(a,_consts[43]))
aD=Fn11547(m,l1,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
w= *_i32(a,uint32(l1))
*_i32(a,uint32(w-8))=1
*_i32(a,uint32(w-16))=f
*_i32(a,uint32(w-12))=c
Q= *_i32(a,uint32(l1))
j= *_i32(a,uint32(f)+8)
*_i32(a,uint32(Q)+32)=j
R=6
aF=int32(*_u8(a,uint32(j)+4))
if aF&64!=0{goto s
}
aG= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aG+1
S=262
t: *_i32(a,uint32(Q)+40)=S
T= *_i32(a,uint32(l1))
aH= *_i32(a,uint32(f)+12)
k= *_i32(a,uint32(aH)+4)
*_i32(a,uint32(T)+48)=k
aI=int32(*_u8(a,uint32(k)+4))
if aI&64!=0{goto u
}
aJ= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aJ+1
U=262
v: *_i32(a,uint32(T)+56)=U
goto b
l:N=L
goto m
n:P=L
goto o
s:S=R
goto t
u:U=R
goto v
r:aM= *(*int32)(unsafe.Add(a,_consts[43]))
aN=Fn11547(m,l1,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
x= *_i32(a,uint32(l1))
*_i32(a,uint32(x-8))=1
*_i32(a,uint32(x-16))=l
*_i32(a,uint32(x-12))=c
V= *_i32(a,uint32(l1))
n= *_i32(a,uint32(l)+8)
*_i32(a,uint32(V)+32)=n
W=6
aP=int32(*_u8(a,uint32(n)+4))
if aP&64!=0{goto w
}
aQ= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aQ+1
X=262
x: *_i32(a,uint32(V)+40)=X
Y= *_i32(a,uint32(l1))
aR= *_i32(a,uint32(l)+12)
o= *_i32(a,uint32(aR)+4)
*_i32(a,uint32(Y)+48)=o
aS=int32(*_u8(a,uint32(o)+4))
if aS&64!=0{goto y
}
aT= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aT+1
Z=262
z: *_i32(a,uint32(Y)+56)=Z
goto b
w:X=W
goto x
y:Z=W
goto z
}
func Fn8732(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,I,n,J,i,K,L,o,p,N,q,r,s,t,O,b int32
var P,Q,R,u,S,v,T,w,d,j,x,e,U,V,W,X int32
var f,Y,y,Z,g,h,z,A,aa,ab,B,ac,k,c,ad,ae int32
var af,ag,ah,C,ai,D,aj,ak,al,am,E,an,ao,ap,aq,F int32
var ar,G,as,at,au,av,H,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG int64
l=0
I= *_i32(a,uint32(l0)+28)
if I!=2{goto j
}
i=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto k
}
o=1
p=Fn11520(m,i,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if p!=0{b=p
goto g
}
q=i
r=9
s=o
t=4
l:Fn11503(m,r,s,0,t,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return
g:P=int32(*_u8(a,uint32(l0)+72))
if 6<uint32(P){goto m
}
R= *(*int32)(unsafe.Add(a,_consts[19]))
u=Fn13325(m,R,b)
a=m.M
if u==0{goto n
}
S= *_i32(a,uint32(u))
v= *_i32(a,uint32(S)+20)
T= *(*int32)(unsafe.Add(a,_consts[20]))
if v!=0{goto o
}
w=T
p:d=w
q:if d==0{goto r
}
j=6
x= *_i32(a,uint32(d)+4)
if x&64!=0{goto s
}
e= *_i32(a,uint32(d)+16)
switch e{case 0:goto t
case 1:goto u
default:}
if x&128==0{goto v
}
f=Fn11462(m,(e+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y=f+20
if e!=0{goto w
}
x:Z=0
*_u8(a,uint32(y+e))=uint8(Z)
g=262
h=f
c: *_i32(a,uint32(l1))=h
z=g
y:A=l0- -64
*_i32(a,uint32(l1)+8)=z
aa=int32(*_u8(a,uint32(l0)+72))
if aa==6{goto z
}
B=Fn13655(m,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
k=B
c=B
A:ad= *(*int32)(unsafe.Add(a,_consts[45]))
if ad==0{goto b
}
ae= *_i32(a,uint32(b)+16)
switch ae-9{case 0:goto B
default:case 6:goto C
case 8:goto D
case 9:goto E
}
b:ao=Fn13409(m,b,k,1,16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao== -1{goto F
}
G:if c==0{goto e
}
au=int32(*_u8(a,uint32(c)+4))
if au&64!=0{goto e
}
av= *_i32(a,uint32(c))
H=av-1
*_i32(a,uint32(c))=H
if H!=0{goto e
}
Fn11415(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e:return
j:n=2
Fn11502(m,n,n)
a=m.M
J=m.ExcPending
if J==0{q=l
r=1
s=l
t=0
goto l
}
a:return
k:L= *_i32(a,uint32(i))
b=L
goto g
m:Fn11510(m,2,8792987,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
n:d=0
goto q
o:w=v
goto p
r:z=2
goto y
s:g=j
h=d
goto c
u:V=int32(*_u8(a,uint32(d)+20))
W= *_i32(a,uint32(V<<2)+uint32(_consts[46]))
g=j
h=W
goto c
t:U= *(*int32)(unsafe.Add(a,_consts[20]))
g=j
h=U
goto c
v:X= *_i32(a,uint32(d))
*_i32(a,uint32(d))=X+1
g=262
h=d
goto c
w:base.MemoryCopy(m,y,d+20,e)
goto x
z:ab= *_i32(a,uint32(A))
k=ab
c=0
goto A
d:af=Fn10881(m,k+20)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto b
}
ah=int32(*_u8(a,uint32(l1)+9))
if ah==0{goto h
}
C= *_i32(a,uint32(l1))
ai= *_i32(a,uint32(C))
D=ai-1
*_i32(a,uint32(C))=D
if D!=0{goto h
}
aj= *_i32(a,uint32(l1))
Fn11415(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h:if c==0{goto f
}
al=int32(*_u8(a,uint32(c)+4))
if al&64!=0{goto f
}
am= *_i32(a,uint32(c))
E=am-1
*_i32(a,uint32(c))=E
if E!=0{goto f
}
Fn11415(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
return
C:aF= *_i64(a,uint32(b)+20)
aG= *_i64(a,uint32(b+27))
if aF^7020094970018554218|(aG^7526748011686490977)!=0{goto b
}
goto d
E:aC= *_i64(a,uint32(b)+20)
aD= *_i64(a,uint32(b+28))
aE=int64(*_u16(a,uint32(b+36)))
if aC^7811882151316516982|(aD^8031153322870793262)|(aE^31090)!=0{goto b
}
goto d
D:az= *_i64(a,uint32(b)+20)
aA= *_i64(a,uint32(b+28))
aB=int64(*_u8(a,uint32(b+36)))
if az^7091318034731000170|(aA^8386107326048919922)|(aB^104)==0{goto d
}
goto b
B:ax= *_i64(a,uint32(b)+20)
ay=int64(*_u8(a,uint32(b+28)))
if ax^7885636020961960298|(ay^101)==0{goto d
}
goto b
F:aq=int32(*_u8(a,uint32(l1)+9))
if aq==0{goto i
}
F= *_i32(a,uint32(l1))
ar= *_i32(a,uint32(F))
G=ar-1
*_i32(a,uint32(F))=G
if G!=0{goto i
}
as= *_i32(a,uint32(l1))
Fn11415(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=2
goto G
}
func Fn9252(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,am,n,L,N,an,w,ao,ap,O,P,aq,b,x,ar,Q int32
var R,as,S,T,U,V,W,X,at,Y,y,Z,aa,o,g,k int32
var ab,ac,s,ad,au,ae,af,j,z,A,av,aw,t,ag,ax,ay int32
var ah,ai,e,az,B,C,aA,aB,aC,aD,D,h,p,E,F,G int32
var aj,i,u,H,I,v,J,c,d,f,l,aE,aF,aG,q,aH int32
var ak,aI,r,aJ,al int32
K=0
am=m.G0
n=am-256
m.G0=n
L= *_i32(a,uint32(l0)+28)
if uint32(L-3)<=4294967293{goto l
}
w=l0+48
ao=int32(*_u8(a,uint32(l0)+56))
if ao==6{goto m
}
O=1
P=Fn11520(m,w,O)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if P==0{S=w
T=O
goto n
}
b=P
o:if L==1{goto e
}
x=l0- -64
ar=int32(*_u8(a,uint32(l0)+72))
if ar==6{goto p
}
Q=2
R=Fn11520(m,x,Q)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if R!=0{y=R
goto f
}
S=x
T=Q
n:U=9
V=S
W=T
X=4
q:Fn11503(m,U,W,0,X,V)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
r:m.G0=n+256
return
a:l=d-c
if l==f{goto s
}
if c==d{goto t
}
q=Fn11462(m,(l+28)&-8)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(q)+16)=l
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
ak=q+20
if l!=0{goto u
}
v:aI=0
*_u8(a,uint32(ak+l))=uint8(aI)
r=q
c: *_i32(a,uint32(l1))=r
aJ= *_i32(a,uint32(r)+4)
if aJ&64!=0{goto w
}
al=262
x: *_i32(a,uint32(l1)+8)=al
goto r
d:c=v
d=v
f=J
goto a
e:D=b+20
h= *_i32(a,uint32(b)+16)
p=D+h
if h==0{goto y
}
E=0
z:F=E+D
G=int32(*_u8(a,uint32(F)))
if 32<uint32(G){i=F
goto g
}
if G&59==9{goto h
}
switch G{case 0,10,11,12,32:goto h
default:i=F
}
g:if i==p{c=i
d=p
f=h
goto a
}
u=p
A:H=u-1
I=int32(*_u8(a,uint32(H)))
if 32<uint32(I){c=i
d=u
f=h
goto a
}
if I&59==9{goto i
}
switch I{case 0,10,11,12,32:goto i
default:c=i
d=u
f=h
goto a
}
f:Z=20
aa=y+Z
o=b+Z
g= *_i32(a,uint32(b)+16)
k=o+g
ab= *_i32(a,uint32(y)+16)
if ab==1{goto B
}
Fn9251(m,aa,ab,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if g==0{e=o
goto j
}
t=o
ag=g
C:ax=int32(*_u8(a,uint32(t)))
ay=int32(*_u8(a,uint32(n+ax)))
if ay==0{e=t
goto j
}
ah=1
ai=ag-ah
if ai!=0{t=t+ah
ag=ai
goto C
}
e=k
j:if e==k{goto D
}
B=k
E:C=B-1
aA=int32(*_u8(a,uint32(C)))
aB=int32(*_u8(a,uint32(n+aA)))
if aB==0{goto F
}
if C!=e{B=C
goto E
}
aC= *_i32(a,uint32(b)+16)
c=e
d=e
f=aC
goto a
p:Y= *_i32(a,uint32(x))
if Y==0{goto e
}
y=Y
goto f
l:N=1
Fn11502(m,N,2)
a=m.M
an=m.ExcPending
if an==0{U=N
V=K
W=K
X=0
goto q
}
b:return
m:ap= *_i32(a,uint32(w))
b=ap
goto o
B:ac=int32(*_u8(a,uint32(aa)))
if g==0{j=o
goto k
}
s=o
ad=g
G:au=int32(*_u8(a,uint32(s)))
if au!=ac&255{j=s
goto k
}
ae=1
af=ad-ae
if af!=0{s=s+ae
ad=af
goto G
}
j=k
k:if j==k{v=j
J=g
goto d
}
z=k
H:A=z-1
av=int32(*_u8(a,uint32(A)))
if av!=ac&255{c=j
d=z
f=g
goto a
}
if A!=j{z=A
goto H
}
v=j
J=g
goto d
D:az= *_i32(a,uint32(b)+16)
c=e
d=e
f=az
goto a
F:aD= *_i32(a,uint32(b)+16)
c=e
d=B
f=aD
goto a
y:i=D
goto g
I:c=p
d=p
f=h
goto a
h:aj=E+1
if h!=aj{E=aj
goto z
}
goto I
J:v=i
J=h
goto d
i:if H!=i{u=H
goto A
}
goto J
s:aE=int32(*_u8(a,uint32(b)+4))
if aE&64!=0{r=b
goto c
}
aF= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aF+1
r=b
goto c
t:aG= *(*int32)(unsafe.Add(a,_consts[20]))
r=aG
goto c
u:base.MemoryCopy(m,ak,c,l)
goto v
w:al=6
goto x
}
func Fn9267(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,y,z,ae,o,af,ag,A,B,ah,b,p,C,D,E,ai int32
var F,G,H,I,J,K,L,aj,N,O,d,P,ak,Q,al,am int32
var an,ao,e,R,S,ap,c,aq,f,q,r,T,s,ar,U,V int32
var as,at,k,W,au,av,X,g,Y,aw,Z,ax,aa,t,u,h int32
var ay,az,l,v,w,ab,i,j,aA,ac,aB,x,aC,aD,ad int32
n=0
y= *_i32(a,uint32(l0)+28)
if uint32(y-3)<=4294967293{goto j
}
o=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af==6{goto k
}
A=1
B=Fn11520(m,o,A)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if B!=0{b=B
goto e
}
F=o
G=A
H=4
l:I=9
J=H
K=F
L=G
m:Fn11503(m,I,L,0,J,K)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
b:R= *(*int32)(unsafe.Add(a,_consts[47]))
if R==0{goto n
}
c= *(*int32)(unsafe.Add(a,_consts[48]))
aq= *(*int32)(unsafe.Add(a,_consts[49]))
f=R+aq+20
if uint32(f)<=uint32(c){goto o
}
q=e+20
r= *_i32(a,uint32(e)+16)
T=q+r
if r!=0{goto p
}
q:as=int32(*_u8(a,uint32(c)))
at=int32(*_u8(a,uint32(as)+uint32(_consts[50])))
if at==0{goto r
}
if uint32(c+1)<uint32(f){goto s
}
t: *_i32(a,uint32(l1)+8)=2
g= *(*int32)(unsafe.Add(a,_consts[47]))
Y= *_i32(a,uint32(g)+4)
if Y&64!=0{goto d
}
aw= *_i32(a,uint32(g))
Z=aw-1
*_i32(a,uint32(g))=Z
if Z!=0{goto d
}
if Y&128!=0{goto u
}
Fn11415(m,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[47]))=0
v:if r!=0{goto w
}
f:return
g:d= *(*int32)(unsafe.Add(a,_consts[47]))
if d==0{goto c
}
P= *_i32(a,uint32(d)+4)
if P&64!=0{goto c
}
ak= *_i32(a,uint32(d))
Q=ak-1
*_i32(a,uint32(d))=Q
if Q!=0{goto c
}
if P&128!=0{goto x
}
Fn11415(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:am=int32(*_u8(a,uint32(b)+4))
if am&64==0{goto y
}
z: *(*int32)(unsafe.Add(a,_consts[47]))=b
*(*int32)(unsafe.Add(a,_consts[48]))=b+20
ao= *_i32(a,uint32(b)+16)
*(*int32)(unsafe.Add(a,_consts[49]))=ao
e=O
goto b
A:N= *_i32(a,uint32(p))
if N!=0{O=N
goto g
}
e=b
goto b
j:z=1
Fn11502(m,z,2)
a=m.M
ae=m.ExcPending
if ae==0{I=z
J=n
K=n
L=n
goto m
}
a:return
e:if y==1{goto B
}
p=l0- -64
C=int32(*_u8(a,uint32(l0)+72))
if C==6{goto A
}
if C==1{goto C
}
D=2
E=Fn11520(m,p,D)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if E!=0{O=E
goto g
}
F=p
G=D
H=5
goto l
k:ag= *_i32(a,uint32(o))
b=ag
goto e
B:e=b
goto b
C:e=b
goto b
x:Fn38023(m,d)
a=m.M
goto c
y:an= *_i32(a,uint32(b))
*_i32(a,uint32(b))=an+1
goto z
n:S=0
Fn10898(m,S,2,8725812,S)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
o: *_i32(a,uint32(l1)+8)=2
return
p:s=q
D:ar=int32(*_u8(a,uint32(s)))
U=1
*_u8(a,uint32(ar)+uint32(_consts[50]))=uint8(U)
V=s+U
if uint32(V)<uint32(T){s=V
goto D
}
goto q
h:u=t+1
if uint32(f)<=uint32(u){v=u
w=t
goto i
}
h=u
E:ay=int32(*_u8(a,uint32(h)))
az=int32(*_u8(a,uint32(ay)+uint32(_consts[50])))
if az==0{goto F
}
v=h
w=h-1
i:ab=aa+c
i=v-ab
j=Fn11462(m,(i+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
ac=j+20
if i!=0{goto G
}
H: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
aB=0
*_u8(a,uint32(ac+i))=uint8(aB)
*(*int32)(unsafe.Add(a,_consts[48]))=w+2
goto v
r:aa=0
t=c
goto h
s:k=1
I:W=k+c
au=int32(*_u8(a,uint32(W)))
av=int32(*_u8(a,uint32(au)+uint32(_consts[50])))
if av==0{aa=k
t=W
goto h
}
X=k+1
if uint32(c+X)<uint32(f){k=X
goto I
}
goto t
u:Fn38023(m,g)
a=m.M
goto d
J:v=l
w=l-1
goto i
F:l=h+1
if uint32(l)<uint32(f){h=l
goto E
}
goto J
G:base.MemoryCopy(m,ac,ab,i)
goto H
w:x=q
K:aC=int32(*_u8(a,uint32(x)))
aD=0
*_u8(a,uint32(aC)+uint32(_consts[50]))=uint8(aD)
ad=x+1
if uint32(ad)<uint32(T){x=ad
goto K
}
goto f
goto f
}
func Fn9284(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aG,b,y,aH,D,aI,aJ,aK,Z,aL,aa,ab,aM,aN,z,q int32
var A,aO,E,aP,aQ,aR,ac,aS,ad,aT,aU,i,j,ae,af,aV int32
var aW,F,ag,r,s,d,c,aX,aY,G,ah,ai,aj,aZ,ak,a0 int32
var H,t,a1,I,J,K,al,am,an,L,ao,N,ap,O,a2,e int32
var aq,f,P,g,ar,as,at,k,Q,B,a3,l,au,a4,a5,av int32
var a6,aw,R,S,T,U,ax,a7,V,ay,W,h,u,a8,a9,az int32
var aA,ba,bb,aB,n,X,C,o,v,bc,aC,bd,be,w,x,bf int32
var aD,bg,p,aE,aF,bh,Y,bi int32
aG=m.G0
b=aG-32
m.G0=b
y= *_i32(a,uint32(l1))
aH=int32(*_u8(a,uint32(l1)+8))
if aH==6{z=l1
q=y
goto e
}
*_i32(a,uint32(b)+16)=y
D= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=D
aI= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=aI
if D&65280!=0{goto k
}
Z=D
l:if Z&255==6{goto m
}
aa=b+16
ab=Fn11532(m,aa,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if ab!=0{z=aa
q=ab
goto e
}
Fn11508(m,1,4,b+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aE=b+16
aF=l2
n:Fn13803(m,aE)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Y=aF
o:if Y==b{goto p
}
h:m.G0=b+32
return
e:A= *_i32(a,uint32(l2))
aO=int32(*_u8(a,uint32(l2)+8))
if aO==6{i=l2
j=A
goto f
}
*_i32(a,uint32(b))=A
E= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=E
aP= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=aP
if E&65280!=0{goto q
}
ac=E
r:if ac&255==6{goto s
}
ad=Fn11532(m,b,2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ad!=0{i=b
j=ad
goto f
}
Fn11508(m,2,4,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
p=b
c:if z!=b+16{Y=p
goto o
}
aE=z
aF=p
goto n
k:aJ= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aJ+1
aK=int32(*_u8(a,uint32(b)+24))
Z=aK
goto l
m:aL= *_i32(a,uint32(b)+16)
z=b+16
q=aL
goto e
a:return
f:ae=int32(*_u8(a,uint32(l3)+8))
if ae==3{F=1
goto i
}
if ae!=2{goto t
}
F=0
i:ag=20
r=j+ag
s= *_i32(a,uint32(q)+16)
d=q+ag
c= *_i32(a,uint32(j)+16)
switch c{case 0:C=d
goto g
case 1:goto u
default:}
if uint32(s)<uint32(c){goto d
}
G=d+s
if base.B2i32(1023<uint32(s))&base.B2i32(9<=uint32(c))==0{goto v
}
O=0
a2=m.G0
e=a2-1024
m.G0=e
aq=c-1
if uint32(G-d)<=uint32(aq){goto w
}
f=c+1
P= -1024
x:g=e+P
*_i32(a,uint32(g+1052))=f
*_i32(a,uint32(g+1048))=f
*_i32(a,uint32(g+1044))=f
*_i32(a,uint32(g+1040))=f
*_i32(a,uint32(g+1036))=f
*_i32(a,uint32(g+1032))=f
*_i32(a,uint32(g+1028))=f
*_i32(a,uint32(g+1024))=f
ar=P+32
if ar!=0{P=ar
goto x
}
as=3
at=c&as
if uint32(as)<=uint32(aq){goto y
}
S=O
z:T=c-S
U=r+S
ax=at
A:a7=int32(*_u8(a,uint32(U)))
*_i32(a,uint32(e+a7<<2))=T
V=1
ay=ax-V
if ay!=0{T=T-V
U=U+V
ax=ay
goto A
}
B:W=G-c
if uint32(W)<uint32(d){goto C
}
h=d
D:u=0
E:a8=int32(*_u8(a,uint32(r+u)))
a9=int32(*_u8(a,uint32(h+u)))
if a8!=a9{goto F
}
az=u+1
if c!=az{u=az
goto E
}
n=h
b:m.G0=e+1024
X=n
G:if X!=0{C=X
goto g
}
d: *_i32(a,uint32(l0)+8)=2
p=i
goto c
q:aQ= *_i32(a,uint32(A))
*_i32(a,uint32(A))=aQ+1
aR=int32(*_u8(a,uint32(b)+8))
ac=aR
goto r
s:aS= *_i32(a,uint32(b))
i=b
j=aS
goto f
t:af=Fn11524(m,l3,3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if af!=2{goto H
}
Fn11508(m,3,2,l3)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
p=i
goto c
H:F=base.B2i32(af!=0)
goto i
g:o=C-d
if F!=0{goto I
}
be= *_i32(a,uint32(q)+16)
w=be-o
x=Fn11462(m,(w+28)&-8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(x)+16)=w
*_i64(a,uint32(x)+8)=0
*_i64(a,uint32(x))=94489280513
aD=x+20
if w!=0{goto J
}
K: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=x
bg=0
*_u8(a,uint32(w+aD))=uint8(bg)
p=i
goto c
u:aX=int32(*_i8(a,uint32(r)))
aY=Fn37982(m,d,aX,s)
a=m.M
X=aY
goto G
v:if s-c<0{goto d
}
ah=c-2
ai=G-c
aj=1
aZ=int32(*_i8(a,uint32(j)+20))
ak=c-aj
a0=int32(*_u8(a,uint32(r+ak)))
H=d
L:t=Fn37982(m,H,aZ,ai+aj-H)
a=m.M
if t==0{goto d
}
a1=int32(*_u8(a,uint32(t+ak)))
if a1==a0{goto M
}
N:ap=t+1
if uint32(ap)<=uint32(ai){H=ap
goto L
}
goto d
M:I=0
if ah==I{N=I
goto j
}
J=j+21
K=t+1
al=ah
O:am=int32(*_u8(a,uint32(J)))
an=int32(*_u8(a,uint32(K)))
if am==an{goto P
}
N=am-an
j:if N==0{C=t
goto g
}
goto N
P:L=1
ao=al-L
if ao!=0{J=J+L
K=K+L
al=ao
goto O
}
N=I
goto j
w:n=O
goto b
y:k=c
Q=O
Q:B=r+Q
a3=int32(*_u8(a,uint32(B)))
l=2
*_i32(a,uint32(e+a3<<(uint(l)%32)))=k
au=1
a4=int32(*_u8(a,uint32(B+au)))
*_i32(a,uint32(e+a4<<(uint(l)%32)))=k-au
a5=int32(*_u8(a,uint32(B+l)))
*_i32(a,uint32(e+a5<<(uint(l)%32)))=k-l
av=3
a6=int32(*_u8(a,uint32(B+av)))
*_i32(a,uint32(e+a6<<(uint(l)%32)))=k-av
aw=4
R=Q+aw
if c&-4!=R{k=k-aw
Q=R
goto Q
}
if at==0{goto B
}
S=R
goto z
C:n=0
goto b
R:n=aA
goto b
F:if c==u{goto S
}
aA=0
if h==W{n=aA
goto b
}
ba=int32(*_u8(a,uint32(h+c)))
bb= *_i32(a,uint32(e+ba<<2))
aB=h+bb
if uint32(aB)<=uint32(W){h=aB
goto D
}
goto R
S:n=h
goto b
I:v=Fn11462(m,(o+28)&-8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(v)+16)=o
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
aC=v+20
if o!=0{goto T
}
U: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=v
bd=0
*_u8(a,uint32(o+aC))=uint8(bd)
p=i
goto c
T:base.MemoryCopy(m,aC,d,o)
goto U
J:base.MemoryCopy(m,aD,C,w)
goto K
p:Fn13803(m,Y)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto h
goto h
}
func Fn9433(m*base.Module,l0 int32){a:=m.M
var H,aA,h,aB,aC,aD,I,aE,b,q,J,K,L,r,N,aF int32
var s,f,i,t,c,aG,u,v,aH,O,aI,d,w,aJ,P,x int32
var Q,j,k,R,aK,aL,S,y,T,z,l,aM,U,aN,aO,V int32
var aP,n,aQ,aR,W,aS,X,Y,aT,aU,aV,aW,aX,A,aY,Z int32
var aZ,o,aa,ab,B,a0,a1,p,ac,a2,ad,a3,ae,a4,a5,a6 int32
var af,ag,ah,a7,C,a8,a9,ba,ai,aj,bb,D,bc,bd,ak,E int32
var be,bf,F,al,am,bg,an,bh,bi,ao,bj,g,bk,e,bl,ap int32
var bm,aq,bn,ar,bo,as,at,bp,au,av,bq,br,aw,bs,bt,bu int32
var bv,bw int32
var bx,ax,ay,by,bz,G,bA,az,bB int64
_,_,_,_,_,_=aC,aN,aU,a5,bc,by
H=0
aA=m.G0
h=aA-16
m.G0=h
*_i32(a,uint32(h)+12)=l0
aB= *(*int32)(unsafe.Add(a,_consts[51]))
if aB==H{goto k
}
l:aE=m.G0
b=aE-16
m.G0=b
q=h+12
J= *_i32(a,uint32(q))
K= *_i32(a,uint32(J)+4)
L= *_i32(a,uint32(J)+56)
if L!=0{goto m
}
n:if K!=0{goto o
}
p:br= *_i32(a,uint32(q))
aw= *_i32(a,uint32(br)+16)
if aw!=0{goto q
}
e:m.G0=b+16
Fn11415(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
r:m.G0=h+16
return
k:aC=28001244
aD= *(*int32)(unsafe.Add(a,_consts[52]))
I=aD-1
*(*int32)(unsafe.Add(a,_consts[52]))=I
if I!=0{goto r
}
*(*int32)(unsafe.Add(a,_consts[53]))=0
goto l
m:r=L
s:N= *_i32(a,uint32(r)+8)
Fn11461(m,r,4088)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if N!=0{r=N
goto s
}
goto n
a:return
o:s=H
f=K
t:bx= *_i64(a,uint32(f))
if 0<bx{goto u
}
au=s
v:av= *_i32(a,uint32(f)+8)
Fn11461(m,f,4096)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if av!=0{s=au
f=av
goto t
}
goto p
u:i=s
t=0
ax=0
w:c=f+t
aG= *_i32(a,uint32(c+28))
switch aG-1{case 0:goto x
case 1:goto y
default:g=i
}
c:bk=int32(*_u8(a,uint32(c+25)))
if bk==0{goto b
}
e= *_i32(a,uint32(c+16))
bl= *_i32(a,uint32(e))
ap=bl-1
*_i32(a,uint32(e))=ap
if ap==0{goto z
}
aq= *_i32(a,uint32(e)+4)
if aq==26{goto A
}
as=e
at=aq
B:if at&-1008!=0{goto b
}
Fn13207(m,as)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
b:az=ax+1
bB= *_i64(a,uint32(f))
if az<bB{i=g
t=t+16
ax=az
goto w
}
au=g
goto v
f:g=1
goto c
y:if i&1==0{goto C
}
ao= *_i32(a,uint32(c+16))
bj= *_i32(a,uint32(ao)+4)
*_i32(a,uint32(ao)+4)=bj|256
goto f
x:u=c+16
v= *_i32(a,uint32(u))
if i&1!=0{aX= *_i32(a,uint32(v)+4)
*_i32(a,uint32(v)+4)=aX|256
goto f
}
aH= *_i32(a,uint32(v)+16)
O=aH+48
aI= *(*int32)(unsafe.Add(a,_consts[42]))
d= *_i32(a,uint32(aI)+272)
ay= *_i64(a,uint32(d)+8)
if ay==0{goto D
}
G=ay
E:w= *_i32(a,uint32(O)+16)
aJ= *_i32(a,uint32(O)+12)
P= *_i32(a,uint32(w+(aJ|base.I32_wrap_i64(G))<<2))
if P== -1{goto F
}
x=P+w
Q= *_i32(a,uint32(x)+24)
if Q==d{z=x
goto g
}
j=x
k=Q
G:bA= *_i64(a,uint32(j)+16)
if bA!=G{goto d
}
if k==0{goto d
}
R= *_i32(a,uint32(k)+16)
aK= *_i32(a,uint32(d)+16)
if R!=aK{goto d
}
aL=Fn37983(m,k+20,d+20,R)
a=m.M
if aL==0{z=j
goto g
}
d:S= *_i32(a,uint32(j)+12)
if S== -1{goto H
}
y=S+w
T= *_i32(a,uint32(y)+24)
if T!=d{j=y
k=T
goto G
}
z=y
g:l=z
h:if l!=0{goto I
}
U=0
J:aN=28001228
aO= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=aO+1
V= *_i32(a,uint32(u))
aP= *_i32(a,uint32(V)+16)
n=0
Fn12023(m,U,V,aP,b,n,n,n,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=int32(*_u8(a,uint32(b)+8))
W=0
aS= *(*int32)(unsafe.Add(a,_consts[54]))
X=base.B2i32(aR==W)|base.B2i32(aS!=W)
if X!=0{goto K
}
L:aU=28001228
aV= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=aV-1
Fn13803(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
g=X
goto c
D:by=Fn13772(m,d)
a=m.M
bz= *_i64(a,uint32(d)+8)
G=bz
goto E
F:l=0
goto h
H:l=0
goto h
I:aM= *_i32(a,uint32(l))
U=aM
goto J
K:Y= *_i32(a,uint32(u))
aT= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(Y)+4)=aT|256
goto L
C:A= *_i32(a,uint32(c+32))
aY= *_i32(a,uint32(c+36))
Z= *_i32(a,uint32(c+40))
*_i32(a,uint32(b)+8)=Z
*_i32(a,uint32(b)+4)=aY
*_i32(a,uint32(b))=A
if Z&65280!=0{goto M
}
N:o=c+16
aa= *_i32(a,uint32(o))
ab=0
B= *_i32(a,uint32(aa)+16)
a0=int32(*_u8(a,uint32(B)+18))
if a0&32==ab{goto i
}
a1= *_i32(a,uint32(B)+24)
if a1==0{goto i
}
p=aa+40
ac=ab
O:a2=int32(*_u8(a,uint32(p)))
if a2==0{goto P
}
ad=p+4
a3= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=a3|2
P:ae=ac+1
a4= *_i32(a,uint32(B)+24)
if uint32(ae)<uint32(a4){p=p+16
ac=ae
goto O
}
i:a5=28001228
a6= *(*int32)(unsafe.Add(a,_consts[51]))
af=1
*(*int32)(unsafe.Add(a,_consts[51]))=a6+af
ag= *_i32(a,uint32(o))
ah= *_i32(a,uint32(ag)+16)
a7= *_i32(a,uint32(ah)+276)
C=0
Fn12023(m,a7,ag,ah,C,af,b,C,C)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *(*int32)(unsafe.Add(a,_consts[2]))
ba= *(*int32)(unsafe.Add(a,_consts[54]))
ai=a9|ba
if ai!=0{goto Q
}
R:D=0
bc=28001228
bd= *(*int32)(unsafe.Add(a,_consts[51]))
*(*int32)(unsafe.Add(a,_consts[51]))=bd-1
ak= *_i32(a,uint32(o))
E= *_i32(a,uint32(ak)+16)
be=int32(*_u8(a,uint32(E)+18))
if be&32==D{goto j
}
bf= *_i32(a,uint32(E)+24)
if bf==0{goto j
}
F=ak+40
al=D
S:am=F+4
bg= *_i32(a,uint32(am))
*_i32(a,uint32(am))=bg& -3
an=al+1
bh= *_i32(a,uint32(E)+24)
if uint32(an)<uint32(bh){F=F+16
al=an
goto S
}
j:Fn13803(m,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
g=base.B2i32(ai!=D)
goto c
M:aZ= *_i32(a,uint32(A))
*_i32(a,uint32(A))=aZ+1
goto N
Q:aj= *_i32(a,uint32(o))
bb= *_i32(a,uint32(aj)+4)
*_i32(a,uint32(aj)+4)=bb|256
goto R
z:Fn13802(m,e)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
A:bn=int32(*_u8(a,uint32(e)+17))
if bn&2==0{goto b
}
ar= *_i32(a,uint32(e)+8)
bo= *_i32(a,uint32(ar)+4)
as=ar
at=bo
goto B
q:Fn13313(m,aw)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(q))
bu= *_i32(a,uint32(bt)+16)
Fn11459(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto e
goto e
}
func Fn10104(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var P,bA,b,at,h,i,bB,bC,au,bD,av,l,bE,Q,aw,bF int32
var bG,ax,bH,ay,n,bI,R,az,S,bJ,bK,aA,o,bL,T,aB int32
var aC,bM,U,w,bN,x,G,bO,aD,bP,V,aE,bQ,W,aF,X int32
var aG,bR,bS,bT,bU,bV,bW,Y,bX,Z,aH,aI,e,aJ,aK,aL int32
var c,y,aM,aN,H,z,p,aO,aP,aQ,g,aa,aR,bY,aS,aT int32
var bZ,aU,b0,b1,aV,b2,aW,b3,b4,aX,b5,b6,A,aY,aZ,a0 int32
var a1,I,B,J,b7,K,j,k,b8,b9,a2,ca,a3,q,cb,ab int32
var a4,cc,cd,a5,ce,a6,r,cf,ac,a7,ad,cg,ch,a8,s,ci int32
var ae,a9,af,cj,ck,C,L,cl,ba,cm,ag,bb,cn,ah,bc,co int32
var cp,cq,f,d,cr,cs,bd,ct,be,t,cu,ai,bf,cv,cw,bg int32
var cx,bh,u,cy,aj,bi,ak,cz,cA,bj,v,cB,al,bk,cC,am int32
var cD,cE,D,N,cF,bl,cG,an,bm,cH,ao,bn,bo,cI,ap,E int32
var cJ,F,O,cK,bp,cL,aq,bq,cM,ar,br,bs,cN,cO,cP,as int32
var bt,cQ int32
var bu,bv,bw,bx,by,bz int64
P=0
bA=m.G0
b=bA-96
m.G0=b
*_i32(a,uint32(b)+76)=P
*_i32(a,uint32(b)+72)=P
at= *_i32(a,uint32(l2)+104)
if at==P{goto l
}
X= *_i32(a,uint32(l1)+8)
aG= *_i32(a,uint32(l2)+60)
if aG!=0{goto m
}
bW= *_i32(a,uint32(X)+28)
*_i32(a,uint32(bW))=0
Y=at
n:bX= *_i32(a,uint32(Y)+8)
Z= *_i32(a,uint32(Y))
aH=b+76
aI=0
e=Fn38022(m,Z+1)
a=m.M
aJ= *_i32(a,uint32(aH))
if Z!=0{goto o
}
a0=aJ
a1=aI
p:I=a0
B=0
J=a1
e:if J&3==1{goto b
}
if B!=0{goto q
}
r: *_i32(a,uint32(aH))=I
b7=0
*_u8(a,uint32(I+e))=uint8(b7)
K=e
s:if K==0{goto t
}
co=Fn10052(m,K,b+80,b+72)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
Fn38023(m,K)
a=m.M
if co==0{goto u
}
bs=0
cN=Fn9983(m,bs,b+80,bs,X)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP= *_i32(a,uint32(l0))
as=cP+12
v:bt= *_i32(a,uint32(as))
if bt!=0{as=bt+16
goto v
}
*_i32(a,uint32(as))=cN
Fn13803(m,b+80)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
c:m.G0=b+96
return
l:h=Fn38022(m,24)
a=m.M
bu=0
*_i64(a,uint32(h)+4)=bu
*_i32(a,uint32(h))=8649546
*_i64(a,uint32(h)+12)=bu
*_i32(a,uint32(h)+20)=0
i=Fn38022(m,24)
a=m.M
bv=0
*_i64(a,uint32(i)+4)=bv
*_i32(a,uint32(i))=8965495
*_i64(a,uint32(i)+12)=bv
*_i32(a,uint32(i)+20)=0
bB= *_i32(a,uint32(l0))
bC= *(*int32)(unsafe.Add(a,_consts[55]))
au= *_i32(a,uint32(bC<<2)+uint32(_consts[56]))
bD=Fn37997(m,au)
a=m.M
av=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=6
*_i32(a,uint32(l))=8530283
bE=Fn9952(m,au,bD)
a=m.M
*_i32(a,uint32(l)+16)=av
*_i32(a,uint32(l)+12)=av
*_i32(a,uint32(l)+8)=bE
Q=bB+8
w:aw= *_i32(a,uint32(Q))
if aw!=0{Q=aw+12
goto w
}
*_i32(a,uint32(Q))=l
bF= *_i32(a,uint32(l0))
bG= *(*int32)(unsafe.Add(a,_consts[57]))
ax= *_i32(a,uint32(bG<<2)+uint32(_consts[58]))
bH=Fn37997(m,ax)
a=m.M
ay=0
n=Fn38022(m,20)
a=m.M
*_i32(a,uint32(n)+4)=6
*_i32(a,uint32(n))=8711517
bI=Fn9952(m,ax,bH)
a=m.M
*_i32(a,uint32(n)+16)=ay
*_i32(a,uint32(n)+12)=ay
*_i32(a,uint32(n)+8)=bI
R=bF+8
x:az= *_i32(a,uint32(R))
if az!=0{R=az+12
goto x
}
*_i32(a,uint32(R))=n
*_i32(a,uint32(b))=3
S=Fn9949(m,8447544,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn37997(m,S)
a=m.M
aA=0
o=Fn38022(m,20)
a=m.M
*_i32(a,uint32(o)+4)=4
*_i32(a,uint32(o))=8984818
bL=Fn9952(m,S,bK)
a=m.M
*_i32(a,uint32(o)+16)=aA
*_i32(a,uint32(o)+12)=aA
*_i32(a,uint32(o)+8)=bL
Fn38023(m,S)
a=m.M
T=h+8
y:aB= *_i32(a,uint32(T))
if aB!=0{T=aB+12
goto y
}
*_i32(a,uint32(T))=o
aC=8561648
bM=Fn37997(m,aC)
a=m.M
U=bM+1
w=Fn38022(m,U)
a=m.M
if w==0{goto f
}
if U==0{goto f
}
base.MemoryCopy(m,w,aC,U)
f:bN=Fn37997(m,w)
a=m.M
x=Fn38022(m,16)
a=m.M
*_i64(a,uint32(x)+4)=1
G= *_i32(a,uint32(i)+4)
if G!=0{goto z
}
A: *_i32(a,uint32(x)+12)=bN
*_i32(a,uint32(x))=w
*_i32(a,uint32(i)+4)=x
bP=Fn38006(m,w,9357596)
a=m.M
if bP!=0{goto B
}
C:V=h+12
D:aE= *_i32(a,uint32(V))
if aE!=0{V=aE+16
goto D
}
*_i32(a,uint32(V))=i
bQ= *_i32(a,uint32(l0))
W=bQ+12
E:aF= *_i32(a,uint32(W))
if aF!=0{W=aF+16
goto E
}
*_i32(a,uint32(W))=h
goto c
a:return
z:bO= *_i32(a,uint32(G)+4)
if bO==0{goto g
}
aD= *_i32(a,uint32(G))
if aD==0{goto g
}
Fn38023(m,aD)
a=m.M
g:Fn38023(m,G)
a=m.M
goto A
B: *_i32(a,uint32(x)+8)=1
goto C
m:bR= *_i32(a,uint32(aG)+8)
bS=Fn37981(m,bR,0,10)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(X)+28)
*_i32(a,uint32(bU))=bS
bV= *_i32(a,uint32(l2)+104)
Y=bV
goto n
b:Fn38023(m,e)
a=m.M
K=0
goto s
o:aK=bX
aL=Z
c=aJ
y=aI
F:aM=aK
aN=aL
H=0
G:z=aM
p=1-aN
H:aO=int32(*_u8(a,uint32(z)))
if aO==61{goto I
}
g=int32(*_u16(a,uint32(aO<<1)+uint32(_consts[59])))
if g==65535{goto J
}
if g==65534{goto b
}
if H!=0{goto b
}
switch y&3-1{case 0:goto K
case 1:goto L
case 2:goto M
default:}
bY=g<<2
*_u8(a,uint32(c+e))=uint8(bY)
A=c
d:aY=1
aZ=y+aY
if p!=0{aK=z+aY
aL=0-p
c=A
y=aZ
goto F
}
a0=A
a1=aZ
goto p
I:aP=1
aQ=H+aP
if p!=0{aM=z+aP
aN=0-p
H=aQ
goto G
}
I=c
B=aQ
J=y
goto e
J:aa=1
aR=p+aa
if aR==aa{I=c
B=H
J=y
goto e
}
z=z+aa
p=aR
goto H
M:aX=c+e
b5=int32(*_u8(a,uint32(aX)))
b6=b5|g
*_u8(a,uint32(aX))=uint8(b6)
A=c+1
goto d
L:aV=c+1
b2=g<<6
*_u8(a,uint32(e+aV))=uint8(b2)
aW=c+e
b3=int32(*_u8(a,uint32(aW)))
b4=b3|int32(uint32(g)>>2)
*_u8(a,uint32(aW))=uint8(b4)
A=aV
goto d
K:aS=c+1
aT=4
bZ=g<<(uint(aT)%32)
*_u8(a,uint32(e+aS))=uint8(bZ)
aU=c+e
b0=int32(*_u8(a,uint32(aU)))
b1=b0|int32(uint32(g)>>(uint(aT)%32))
*_u8(a,uint32(aU))=uint8(b1)
A=aS
goto d
q:if 2<uint32(B){goto b
}
if(B+J)&3!=0{goto b
}
goto r
t:j=Fn38022(m,24)
a=m.M
bw=0
*_i64(a,uint32(j)+4)=bw
*_i32(a,uint32(j))=8649546
*_i64(a,uint32(j)+12)=bw
*_i32(a,uint32(j)+20)=0
k=Fn38022(m,24)
a=m.M
bx=0
*_i64(a,uint32(k)+4)=bx
*_i32(a,uint32(k))=8965495
*_i64(a,uint32(k)+12)=bx
*_i32(a,uint32(k)+20)=0
b8= *_i32(a,uint32(l0))
b9= *(*int32)(unsafe.Add(a,_consts[55]))
a2= *_i32(a,uint32(b9<<2)+uint32(_consts[56]))
ca=Fn37997(m,a2)
a=m.M
a3=0
q=Fn38022(m,20)
a=m.M
*_i32(a,uint32(q)+4)=6
*_i32(a,uint32(q))=8530283
cb=Fn9952(m,a2,ca)
a=m.M
*_i32(a,uint32(q)+16)=a3
*_i32(a,uint32(q)+12)=a3
*_i32(a,uint32(q)+8)=cb
ab=b8+8
N:a4= *_i32(a,uint32(ab))
if a4!=0{ab=a4+12
goto N
}
*_i32(a,uint32(ab))=q
cc= *_i32(a,uint32(l0))
cd= *(*int32)(unsafe.Add(a,_consts[57]))
a5= *_i32(a,uint32(cd<<2)+uint32(_consts[58]))
ce=Fn37997(m,a5)
a=m.M
a6=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=6
*_i32(a,uint32(r))=8711517
cf=Fn9952(m,a5,ce)
a=m.M
*_i32(a,uint32(r)+16)=a6
*_i32(a,uint32(r)+12)=a6
*_i32(a,uint32(r)+8)=cf
ac=cc+8
O:a7= *_i32(a,uint32(ac))
if a7!=0{ac=a7+12
goto O
}
*_i32(a,uint32(ac))=r
*_i32(a,uint32(b)+32)=206
ad=Fn9949(m,8447544,b+32)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch=Fn37997(m,ad)
a=m.M
a8=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=4
*_i32(a,uint32(s))=8984818
ci=Fn9952(m,ad,ch)
a=m.M
*_i32(a,uint32(s)+16)=a8
*_i32(a,uint32(s)+12)=a8
*_i32(a,uint32(s)+8)=ci
Fn38023(m,ad)
a=m.M
ae=j+8
P:a9= *_i32(a,uint32(ae))
if a9!=0{ae=a9+12
goto P
}
*_i32(a,uint32(ae))=s
*_i32(a,uint32(b)+20)=8884630
*_i32(a,uint32(b)+16)=8984604
af=Fn9949(m,8623275,b+16)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck=Fn37997(m,af)
a=m.M
C=Fn38022(m,16)
a=m.M
*_i64(a,uint32(C)+4)=1
L= *_i32(a,uint32(k)+4)
if L!=0{goto Q
}
R: *_i32(a,uint32(C)+12)=ck
*_i32(a,uint32(C))=af
*_i32(a,uint32(k)+4)=C
cm=Fn38006(m,af,9357596)
a=m.M
if cm!=0{goto S
}
T:ag=j+12
U:bb= *_i32(a,uint32(ag))
if bb!=0{ag=bb+16
goto U
}
*_i32(a,uint32(ag))=k
cn= *_i32(a,uint32(l0))
ah=cn+12
V:bc= *_i32(a,uint32(ah))
if bc!=0{ah=bc+16
goto V
}
*_i32(a,uint32(ah))=j
goto c
Q:cl= *_i32(a,uint32(L)+4)
if cl==0{goto h
}
ba= *_i32(a,uint32(L))
if ba==0{goto h
}
Fn38023(m,ba)
a=m.M
h:Fn38023(m,L)
a=m.M
goto R
S: *_i32(a,uint32(C)+8)=1
goto T
u:cq= *_i32(a,uint32(b)+72)
f=Fn38022(m,24)
a=m.M
by=0
*_i64(a,uint32(f)+4)=by
*_i32(a,uint32(f))=8649546
*_i64(a,uint32(f)+12)=by
*_i32(a,uint32(f)+20)=0
d=Fn38022(m,24)
a=m.M
bz=0
*_i64(a,uint32(d)+4)=bz
*_i32(a,uint32(d))=8965495
*_i64(a,uint32(d)+12)=bz
*_i32(a,uint32(d)+20)=0
cr= *_i32(a,uint32(l0))
cs= *(*int32)(unsafe.Add(a,_consts[55]))
bd= *_i32(a,uint32(cs<<2)+uint32(_consts[56]))
ct=Fn37997(m,bd)
a=m.M
be=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=6
*_i32(a,uint32(t))=8530283
cu=Fn9952(m,bd,ct)
a=m.M
*_i32(a,uint32(t)+16)=be
*_i32(a,uint32(t)+12)=be
*_i32(a,uint32(t)+8)=cu
ai=cr+8
W:bf= *_i32(a,uint32(ai))
if bf!=0{ai=bf+12
goto W
}
*_i32(a,uint32(ai))=t
cv= *_i32(a,uint32(l0))
cw= *(*int32)(unsafe.Add(a,_consts[57]))
bg= *_i32(a,uint32(cw<<2)+uint32(_consts[58]))
cx=Fn37997(m,bg)
a=m.M
bh=0
u=Fn38022(m,20)
a=m.M
*_i32(a,uint32(u)+4)=6
*_i32(a,uint32(u))=8711517
cy=Fn9952(m,bg,cx)
a=m.M
*_i32(a,uint32(u)+16)=bh
*_i32(a,uint32(u)+12)=bh
*_i32(a,uint32(u)+8)=cy
aj=cv+8
X:bi= *_i32(a,uint32(aj))
if bi!=0{aj=bi+12
goto X
}
*_i32(a,uint32(aj))=u
*_i32(a,uint32(b)+64)=206
ak=Fn9949(m,8447544,b- -64)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=Fn37997(m,ak)
a=m.M
bj=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=4
*_i32(a,uint32(v))=8984818
cB=Fn9952(m,ak,cA)
a=m.M
*_i32(a,uint32(v)+16)=bj
*_i32(a,uint32(v)+12)=bj
*_i32(a,uint32(v)+8)=cB
Fn38023(m,ak)
a=m.M
al=f+8
Y:bk= *_i32(a,uint32(al))
if bk!=0{al=bk+12
goto Y
}
*_i32(a,uint32(al))=v
if cq!=0{goto Z
}
bo=8984604
cI=Fn37997(m,bo)
a=m.M
ap=cI+1
E=Fn38022(m,ap)
a=m.M
if E==0{goto i
}
if ap==0{goto i
}
base.MemoryCopy(m,E,bo,ap)
i:cJ=Fn37997(m,E)
a=m.M
F=Fn38022(m,16)
a=m.M
*_i64(a,uint32(F)+4)=1
O= *_i32(a,uint32(d)+4)
if O!=0{goto aa
}
ab: *_i32(a,uint32(F)+12)=cJ
*_i32(a,uint32(F))=E
*_i32(a,uint32(d)+4)=F
cL=Fn38006(m,E,9357596)
a=m.M
if cL!=0{goto ac
}
ad:aq=f+12
ae:bq= *_i32(a,uint32(aq))
if bq!=0{aq=bq+16
goto ae
}
*_i32(a,uint32(aq))=d
cM= *_i32(a,uint32(l0))
ar=cM+12
af:br= *_i32(a,uint32(ar))
if br!=0{ar=br+16
goto af
}
*_i32(a,uint32(ar))=f
goto c
Z: *_i32(a,uint32(b)+48)=8984604
cC= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+52)=cC+20
am=Fn9949(m,8623275,b+48)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=Fn37997(m,am)
a=m.M
D=Fn38022(m,16)
a=m.M
*_i64(a,uint32(D)+4)=1
N= *_i32(a,uint32(d)+4)
if N!=0{goto ag
}
ah: *_i32(a,uint32(D)+12)=cE
*_i32(a,uint32(D))=am
*_i32(a,uint32(d)+4)=D
cG=Fn38006(m,am,9357596)
a=m.M
if cG!=0{goto ai
}
aj:an=f+12
ak:bm= *_i32(a,uint32(an))
if bm!=0{an=bm+16
goto ak
}
*_i32(a,uint32(an))=d
cH= *_i32(a,uint32(l0))
ao=cH+12
al:bn= *_i32(a,uint32(ao))
if bn!=0{ao=bn+16
goto al
}
*_i32(a,uint32(ao))=f
goto c
ag:cF= *_i32(a,uint32(N)+4)
if cF==0{goto j
}
bl= *_i32(a,uint32(N))
if bl==0{goto j
}
Fn38023(m,bl)
a=m.M
j:Fn38023(m,N)
a=m.M
goto ah
ai: *_i32(a,uint32(D)+8)=1
goto aj
aa:cK= *_i32(a,uint32(O)+4)
if cK==0{goto k
}
bp= *_i32(a,uint32(O))
if bp==0{goto k
}
Fn38023(m,bp)
a=m.M
k:Fn38023(m,O)
a=m.M
goto ab
ac: *_i32(a,uint32(F)+8)=1
goto ad
}
func Fn10189(m*base.Module,l0 int32,l1 int32){a:=m.M
var bw,b,bx,by,bz,bA,bB,aF,bC,c,u,K,L,bD,bE,aG int32
var v,bF,aH,aI,N,O,bG,bH,bI,bJ,bK,bL,bM,bN,d,bO int32
var aJ,w,P,Q,bP,bQ,aK,x,bR,aL,aM,R,S,bS,bT,bU int32
var bV,y,bW,o,bX,e,bY,T,U,aN,bZ,b0,aO,z,b1,aP int32
var aQ,V,W,b2,b3,aR,b4,b5,f,q,X,Y,b6,b7,aS,A int32
var b8,aT,aU,Z,aa,b9,ca,cb,cc,g,cd,ab,ac,aV,ce,cf int32
var aW,B,cg,aX,aY,ad,ae,ch,ci,aZ,cj,ck,a0,cl,a1,cm int32
var h,r,af,ag,cn,co,a2,C,cp,a3,a4,ah,ai,cq,cr,cs int32
var ct,cu,cv,cw,cx,t,cy,cz,a5,cA,cB,cC,aj,cD,a6,ak int32
var a7,i,cE,al,am,a8,cF,cG,a9,D,cH,ba,bb,an,ao,cI int32
var cJ,bc,cK,cL,cM,bd,cN,be,p,cO,j,s,cP,ap,aq,cQ int32
var cR,bf,E,cS,bg,bh,ar,as,cT,cU,cV,cW,cX,bi,bj,k int32
var F,at,au,cY,cZ,bk,G,c0,bl,bm,av,aw,c1,c2,c3,c4 int32
var l,H,ax,ay,c5,c6,bn,I,c7,bo,bp,az,aA,c8,c9,da int32
var db,bq,n,dc,aB,aC,br,dd,de,bs,J,df,bt,bu,aD,aE int32
var dg,dh,bv,di,dj,dk,dl,dm,dn,do,dp int32
var dq,dr,ds,dt,du,dv,dw int64
bw=m.G0
b=bw-192
m.G0=b
bx= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+184)=bx
dq= *(*int64)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(b)+176)=dq
dr= *(*int64)(unsafe.Add(a,_consts[62]))
*_i64(a,uint32(b)+168)=dr
by=int32(*_u16(a,uint32(l1)+28))
*_i32(a,uint32(b)+160)=int32(uint32(by)>>1)
Fn9948(m,b+168,9844101,b+160)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+144)=bA
Fn9948(m,b+168,9844101,b+144)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ds= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+136)=ds
dt= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+128)=dt
du= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+120)=du
aF=Fn9973(m,b+120,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
c=b+168
u=2
K= *_i32(a,uint32(c)+4)
if K==0{goto c
}
L= *_i32(a,uint32(c))
if L==0{goto c
}
if uint32(K-1)<uint32(u+L){goto c
}
bD= *_i32(a,uint32(c)+8)
N=bD
O=L
o:base.MemoryCopy(m,N+O,int32(9844171),u)
bG= *_i32(a,uint32(c)+8)
bH= *_i32(a,uint32(c))
bI=0
*_u8(a,uint32(bG+bH+u))=uint8(bI)
bJ= *_i32(a,uint32(c))
*_i32(a,uint32(c))=bJ+u
dv= *_i64(a,uint32(l1)+88)
dw= *(*int64)(unsafe.Add(a,_consts[63]))
*_f64(a,uint32(b)+112)=base.F64_div(base.F64_convert_i64_u(dv-dw),float64(1e+09))
Fn9948(m,b+168,9844161,b+112)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+96)=bL
Fn9948(m,b+168,9843624,b+96)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+80)=aF
Fn9948(m,b+168,9843688,b+80)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
d=b+168
bO=int32(*_u16(a,uint32(l1)+28))
if bO&1!=0{goto A
}
aJ=9844171
B:w=2
P= *_i32(a,uint32(d)+4)
if P==0{goto d
}
Q= *_i32(a,uint32(d))
if Q==0{goto d
}
if uint32(P-1)<uint32(w+Q){goto d
}
bP= *_i32(a,uint32(d)+8)
R=bP
S=Q
p:base.MemoryCopy(m,R+S,aJ,w)
bS= *_i32(a,uint32(d)+8)
bT= *_i32(a,uint32(d))
bU=0
*_u8(a,uint32(bS+bT+w))=uint8(bU)
bV= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bV+w
Fn38023(m,aF)
a=m.M
y= *_i32(a,uint32(l1)+12)
if y==0{goto b
}
bW= *_i32(a,uint32(l1)+16)
if bW==16{goto C
}
h=b+168
r= *_i32(a,uint32(y)+16)
af= *_i32(a,uint32(h)+4)
if af==0{goto e
}
ag= *_i32(a,uint32(h))
if ag==0{goto e
}
if uint32(af-1)<uint32(r+ag){goto e
}
cn= *_i32(a,uint32(h)+8)
ah=cn
ai=ag
q:if r!=0{goto D
}
E:cq= *_i32(a,uint32(h)+8)
cr= *_i32(a,uint32(h))
cs=0
*_u8(a,uint32(cq+cr+r))=uint8(cs)
ct= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ct+r
b:cu= *_i32(a,uint32(l1)+72)
cv= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(b)+68)=cv
*_i32(a,uint32(b)+64)=cu+20
Fn9948(m,b+168,9106395,b- -64)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=int32(*(*uint8)(unsafe.Add(a,_consts[64])))
if cx!=1{goto f
}
t=int32(*_u16(a,uint32(l1)+30))
if t==0{goto F
}
cz= *_i32(a,uint32(l1)+32)
a5=cz+t<<5
cA= *_i32(a,uint32(a5-8))
if cA==0{goto G
}
cC=int32(*_u8(a,uint32(a5-16)))
aj=t-base.B2i32(cC==0)
*_i32(a,uint32(b)+48)=aj
Fn9948(m,b+168,9106398,b+48)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
if aj==0{goto f
}
a6=aj
H:ak=8
a7=a6
I:i=b+168
cE=9
al= *_i32(a,uint32(i)+4)
if al==0{goto g
}
am= *_i32(a,uint32(i))
if am==0{goto g
}
a8=1
if uint32(al-a8)<uint32(am+a8){goto g
}
cF= *_i32(a,uint32(i)+8)
an=cF
ao=am
r: *_u8(a,uint32(an+ao))=uint8(cE)
cI= *_i32(a,uint32(i)+8)
cJ= *_i32(a,uint32(i))
bc=1
cK=0
*_u8(a,uint32(cI+cJ+bc))=uint8(cK)
cL= *_i32(a,uint32(i))
*_i32(a,uint32(i))=cL+bc
cM= *_i32(a,uint32(l1)+32)
bd=cM+ak
cN=int32(*_u8(a,uint32(bd+8)))
if cN!=0{goto J
}
l=b+168
H=3
ax= *_i32(a,uint32(l)+4)
if ax==0{goto h
}
ay= *_i32(a,uint32(l))
if ay==0{goto h
}
if uint32(ax-1)<uint32(H+ay){goto h
}
c5= *_i32(a,uint32(l)+8)
az=c5
aA=ay
s:base.MemoryCopy(m,az+aA,int32(9335120),H)
c8= *_i32(a,uint32(l)+8)
c9= *_i32(a,uint32(l))
da=0
*_u8(a,uint32(c8+c9+H))=uint8(da)
db= *_i32(a,uint32(l))
*_i32(a,uint32(l))=db+H
t:bq=a7-1
if bq!=0{ak=ak+32
a7=bq
goto I
}
f:n=b+168
dc=10
aB= *_i32(a,uint32(n)+4)
if aB==0{goto i
}
aC= *_i32(a,uint32(n))
if aC==0{goto i
}
br=1
if uint32(aB-br)<uint32(aC+br){goto i
}
dd= *_i32(a,uint32(n)+8)
aD=dd
aE=aC
u: *_u8(a,uint32(aD+aE))=uint8(dc)
dg= *_i32(a,uint32(n)+8)
dh= *_i32(a,uint32(n))
bv=1
di=0
*_u8(a,uint32(dg+dh+bv))=uint8(di)
dj= *_i32(a,uint32(n))
*_i32(a,uint32(n))=dj+bv
dk= *_i32(a,uint32(l0))
dl= *_i32(a,uint32(b)+176)
*_i32(a,uint32(b))=dl
Fn9881(m,dk,8635152,b)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(l0))
Fn9882(m,dn)
a=m.M
do=m.ExcPending
if do==0{dp= *_i32(a,uint32(b)+176)
Fn38023(m,dp)
a=m.M
m.G0=b+192
return
}
a:return
c:bE= *_i32(a,uint32(c)+8)
aG=1026
v=Fn38025(m,bE,K+aG)
a=m.M
*_i32(a,uint32(c)+8)=v
bF= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=bF+aG
aH= *_i32(a,uint32(c))
if aH!=0{N=v
O=aH
goto o
}
aI=0
*_u8(a,uint32(v))=uint8(aI)
N=v
O=aI
goto o
A:aJ=9844168
goto B
d:bQ= *_i32(a,uint32(d)+8)
aK=1026
x=Fn38025(m,bQ,P+aK)
a=m.M
*_i32(a,uint32(d)+8)=x
bR= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bR+aK
aL= *_i32(a,uint32(d))
if aL!=0{R=x
S=aL
goto p
}
aM=0
*_u8(a,uint32(x))=uint8(aM)
R=x
S=aM
goto p
C:o=Fn9327(m,y,23640532,6)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
e=b+168
bY=39
T= *_i32(a,uint32(e)+4)
if T==0{goto j
}
U= *_i32(a,uint32(e))
if U==0{goto j
}
aN=1
if uint32(T-aN)<uint32(U+aN){goto j
}
bZ= *_i32(a,uint32(e)+8)
V=bZ
W=U
v: *_u8(a,uint32(V+W))=uint8(bY)
b2= *_i32(a,uint32(e)+8)
b3= *_i32(a,uint32(e))
aR=1
b4=0
*_u8(a,uint32(b2+b3+aR))=uint8(b4)
b5= *_i32(a,uint32(e))
*_i32(a,uint32(e))=b5+aR
f=b+168
q= *_i32(a,uint32(o)+16)
X= *_i32(a,uint32(f)+4)
if X==0{goto k
}
Y= *_i32(a,uint32(f))
if Y==0{goto k
}
if uint32(X-1)<uint32(q+Y){goto k
}
b6= *_i32(a,uint32(f)+8)
Z=b6
aa=Y
w:if q!=0{goto K
}
L:b9= *_i32(a,uint32(f)+8)
ca= *_i32(a,uint32(f))
cb=0
*_u8(a,uint32(b9+ca+q))=uint8(cb)
cc= *_i32(a,uint32(f))
*_i32(a,uint32(f))=cc+q
g=b+168
cd=39
ab= *_i32(a,uint32(g)+4)
if ab==0{goto l
}
ac= *_i32(a,uint32(g))
if ac==0{goto l
}
aV=1
if uint32(ab-aV)<uint32(ac+aV){goto l
}
ce= *_i32(a,uint32(g)+8)
ad=ce
ae=ac
x: *_u8(a,uint32(ad+ae))=uint8(cd)
ch= *_i32(a,uint32(g)+8)
ci= *_i32(a,uint32(g))
aZ=1
cj=0
*_u8(a,uint32(ch+ci+aZ))=uint8(cj)
ck= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ck+aZ
a0= *_i32(a,uint32(o)+4)
if a0&64!=0{goto b
}
cl= *_i32(a,uint32(o))
a1=cl-1
*_i32(a,uint32(o))=a1
if a1!=0{goto b
}
if a0&128!=0{goto M
}
Fn11415(m,o)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto b
j:b0= *_i32(a,uint32(e)+8)
aO=1025
z=Fn38025(m,b0,T+aO)
a=m.M
*_i32(a,uint32(e)+8)=z
b1= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=b1+aO
aP= *_i32(a,uint32(e))
if aP!=0{V=z
W=aP
goto v
}
aQ=0
*_u8(a,uint32(z))=uint8(aQ)
V=z
W=aQ
goto v
k:b7= *_i32(a,uint32(f)+8)
aS=q+1024
A=Fn38025(m,b7,X+aS)
a=m.M
*_i32(a,uint32(f)+8)=A
b8= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=b8+aS
aT= *_i32(a,uint32(f))
if aT!=0{Z=A
aa=aT
goto w
}
aU=0
*_u8(a,uint32(A))=uint8(aU)
Z=A
aa=aU
goto w
K:base.MemoryCopy(m,Z+aa,o+20,q)
goto L
l:cf= *_i32(a,uint32(g)+8)
aW=1025
B=Fn38025(m,cf,ab+aW)
a=m.M
*_i32(a,uint32(g)+8)=B
cg= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=cg+aW
aX= *_i32(a,uint32(g))
if aX!=0{ad=B
ae=aX
goto x
}
aY=0
*_u8(a,uint32(B))=uint8(aY)
ad=B
ae=aY
goto x
M:Fn38023(m,o)
a=m.M
goto b
e:co= *_i32(a,uint32(h)+8)
a2=r+1024
C=Fn38025(m,co,af+a2)
a=m.M
*_i32(a,uint32(h)+8)=C
cp= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=cp+a2
a3= *_i32(a,uint32(h))
if a3!=0{ah=C
ai=a3
goto q
}
a4=0
*_u8(a,uint32(C))=uint8(a4)
ah=C
ai=a4
goto q
D:base.MemoryCopy(m,ah+ai,y+20,r)
goto E
F: *_i32(a,uint32(b)+16)=0
Fn9948(m,b+168,9106398,b+16)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto f
G: *_i32(a,uint32(b)+32)=t
Fn9948(m,b+168,9106398,b+32)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
a6=t
goto H
g:cG= *_i32(a,uint32(i)+8)
a9=1025
D=Fn38025(m,cG,al+a9)
a=m.M
*_i32(a,uint32(i)+8)=D
cH= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=cH+a9
ba= *_i32(a,uint32(i))
if ba!=0{an=D
ao=ba
goto r
}
bb=0
*_u8(a,uint32(D))=uint8(bb)
an=D
ao=bb
goto r
J:be=0
p=Fn9978(m,bd,be,be)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if p!=0{goto N
}
k=b+168
F=3
at= *_i32(a,uint32(k)+4)
if at==0{goto m
}
au= *_i32(a,uint32(k))
if au==0{goto m
}
if uint32(at-1)<uint32(F+au){goto m
}
cY= *_i32(a,uint32(k)+8)
av=cY
aw=au
y:base.MemoryCopy(m,av+aw,int32(9335120),F)
c1= *_i32(a,uint32(k)+8)
c2= *_i32(a,uint32(k))
c3=0
*_u8(a,uint32(c1+c2+F))=uint8(c3)
c4= *_i32(a,uint32(k))
*_i32(a,uint32(k))=c4+F
goto t
N:j=b+168
s= *_i32(a,uint32(p))
cP= *_i32(a,uint32(p)+8)
ap= *_i32(a,uint32(j)+4)
if ap==0{goto n
}
aq= *_i32(a,uint32(j))
if aq==0{goto n
}
if uint32(ap-1)<uint32(aq+s){goto n
}
cQ= *_i32(a,uint32(j)+8)
ar=aq
as=cQ
z:if s!=0{goto O
}
P:cT= *_i32(a,uint32(j)+8)
cU= *_i32(a,uint32(j))
cV=0
*_u8(a,uint32(cT+cU+s))=uint8(cV)
cW= *_i32(a,uint32(j))
*_i32(a,uint32(j))=cW+s
cX= *_i32(a,uint32(p)+12)
bi=cX-1
*_i32(a,uint32(p)+12)=bi
if bi==0{goto Q
}
R:goto t
n:cR= *_i32(a,uint32(j)+8)
bf=s+1024
E=Fn38025(m,cR,ap+bf)
a=m.M
*_i32(a,uint32(j)+8)=E
cS= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=cS+bf
bg= *_i32(a,uint32(j))
if bg!=0{ar=bg
as=E
goto z
}
bh=0
*_u8(a,uint32(E))=uint8(bh)
ar=bh
as=E
goto z
O:base.MemoryCopy(m,ar+as,cP,s)
goto P
Q:bj= *_i32(a,uint32(p)+8)
if bj!=0{goto S
}
T:Fn38023(m,p)
a=m.M
goto R
S:Fn38023(m,bj)
a=m.M
goto T
m:cZ= *_i32(a,uint32(k)+8)
bk=1027
G=Fn38025(m,cZ,at+bk)
a=m.M
*_i32(a,uint32(k)+8)=G
c0= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=c0+bk
bl= *_i32(a,uint32(k))
if bl!=0{av=G
aw=bl
goto y
}
bm=0
*_u8(a,uint32(G))=uint8(bm)
av=G
aw=bm
goto y
h:c6= *_i32(a,uint32(l)+8)
bn=1027
I=Fn38025(m,c6,ax+bn)
a=m.M
*_i32(a,uint32(l)+8)=I
c7= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=c7+bn
bo= *_i32(a,uint32(l))
if bo!=0{az=I
aA=bo
goto s
}
bp=0
*_u8(a,uint32(I))=uint8(bp)
az=I
aA=bp
goto s
i:de= *_i32(a,uint32(n)+8)
bs=1025
J=Fn38025(m,de,aB+bs)
a=m.M
*_i32(a,uint32(n)+8)=J
df= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=df+bs
bt= *_i32(a,uint32(n))
if bt!=0{aD=J
aE=bt
goto u
}
bu=0
*_u8(a,uint32(J))=uint8(bu)
aD=J
aE=bu
goto u
}
func Fn10655(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var e,E,f,g,F,G,n,H,k,q,I,J,K,r,L,N int64
var O,s,P,Q,R,o,S int64
var T,U,V,d,t,W,h,X,Y,u,Z,aa,i,v,l,w int32
var ab,ac,x,ad,p,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var y,ap,aq,ar,as,at,au,z,av,A,b,aw,B,ax,ay,az int32
var aA,aB,aC,c,j,aD,C,aE,aF,D,aG,aH,aI,aJ int32
_,_,_=am,at,aH
e=l3
T=m.G0
U=m.G4
if T-U<65536{goto h
}
V=m.G0
d=V-48
m.G0=d
t= *_i32(a,uint32(l0)+4)
if t&2==0{goto d
}
W= *_i32(a,uint32(l0)+16)
if W==0{goto d
}
h=l0+20
X= *_i32(a,uint32(h)+4)
Y= *_i32(a,uint32(l0)+8)
if uint32(Y)<=uint32(X){goto d
}
u= *_i32(a,uint32(h)+4)
if u<=0{goto i
}
Z= *_i32(a,uint32(h)+12)
aa= *_i32(a,uint32(h))
i=Z+aa*(u-1)
j:v=t&512
if v!=0{goto k
}
f=0
l:p= *_i32(a,uint32(i))
ae=int32(*_u8(a,uint32(p)))
if ae==0{goto b
}
af= *_i32(a,uint32(l0)+80)
if af!=0{goto m
}
n:if v==0{goto o
}
ao= *_i32(a,uint32(i))
y=Fn37997(m,ao)
a=m.M
ap= *_i32(a,uint32(l0)+168)
aq= *_i32(a,uint32(ap)+12)
ar= *_i32(a,uint32(h)+4)
as= *_i32(a,uint32(i))
*_i32(a,uint32(d)+16)=as
*_u32(a,uint32(d)+20)=uint32(e)
*_u32(a,uint32(d)+28)=uint32(f)
g=e-f
*_u32(a,uint32(d)+24)=uint32(g)
at=m.T0[aq].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,ar-1,0,9514206,d+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
z=l0+112
av= *_i32(a,uint32(i))
A=Fn13251(m,z,av,y)
a=m.M
if A!=0{goto p
}
aw= *_i32(a,uint32(i))
*_i32(a,uint32(d)+40)=13
*_i32(a,uint32(d)+32)=0
B=Fn13291(m,z,aw,y,d+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if B==0{goto c
}
ay=int32(*_u8(a,uint32(l0)+116))
if ay&128!=0{goto q
}
aB=Fn11444(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=aB
r: *_i32(a,uint32(B))=c
o=0
*_i64(a,uint32(c)+96)=o
*_i64(a,uint32(c)+88)=e
*_i64(a,uint32(c)+80)=e
*_i64(a,uint32(c)+72)=e
*_i64(a,uint32(c)+64)=o
*_i64(a,uint32(c)+56)=f
*_i64(a,uint32(c)+48)=f
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=o
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=1
c:j=l0+36
aD= *_i32(a,uint32(j)+4)
if aD==0{goto b
}
C= *_i32(a,uint32(j)+4)
if C<=0{goto s
}
aE= *_i32(a,uint32(j)+12)
aF= *_i32(a,uint32(j))
D=aE+aF*(C-1)
t:S= *_i64(a,uint32(D))
*_i64(a,uint32(d)+32)=S+e
aG= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=aG-1
aH=Fn13753(m,j,d+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:aJ= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=aJ-1
d:m.G0=d+48
return 0
h:base.Wasm_trap_unreachable()
for{}
i:i=0
goto j
k:l=l0+36
w= *_i32(a,uint32(l)+4)
if w<=0{goto u
}
ab= *_i32(a,uint32(l)+12)
ac= *_i32(a,uint32(l))
x=ab+ac*(w-1)
v:E= *_i64(a,uint32(x))
ad= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=ad-1
f=E
goto l
u:x=0
goto v
m:ag=Fn37997(m,p)
a=m.M
ah=Fn13251(m,l0+56,p,ag)
a=m.M
if ah==0{goto b
}
goto n
o:ai= *_i32(a,uint32(l0)+168)
aj= *_i32(a,uint32(ai)+12)
ak= *_i32(a,uint32(h)+4)
al= *_i32(a,uint32(i))
*_i32(a,uint32(d))=al
am=m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,ak-1,0,8607942,d)
a=m.M
an=m.ExcPending
if an==0{goto b
}
a:return 0
p:b= *_i32(a,uint32(A))
F= *_i64(a,uint32(b)+40)
if uint64(f)<uint64(F){goto w
}
G= *_i64(a,uint32(b)+48)
if uint64(f)<=uint64(G){goto e
}
*_i64(a,uint32(b)+48)=f
e:n= *_i64(a,uint32(b))
H= *_i64(a,uint32(b)+56)
k=n+1
q=base.I64_div_u_s(n*H+f,k)
*_i64(a,uint32(b)+56)=q
I= *_i64(a,uint32(b)+8)
if uint64(g)<uint64(I){goto x
}
J= *_i64(a,uint32(b)+16)
if uint64(g)<=uint64(J){goto f
}
*_i64(a,uint32(b)+16)=g
f:K= *_i64(a,uint32(b)+24)
r=base.I64_div_u_s(K*n+g,k)
*_i64(a,uint32(b)+24)=r
L= *_i64(a,uint32(b)+72)
if uint64(e)<uint64(L){goto y
}
N= *_i64(a,uint32(b)+80)
if uint64(e)<=uint64(N){goto g
}
*_i64(a,uint32(b)+80)=e
g: *_i64(a,uint32(b))=k
O= *_i64(a,uint32(b)+88)
s=base.I64_div_u_s(O*n+e,k)
*_i64(a,uint32(b)+88)=s
if uint64(k)<11{goto c
}
if uint64(q)<uint64(f){goto z
}
A:if uint64(r)<uint64(g){goto B
}
C:if uint64(e)<=uint64(s){goto c
}
R= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+96)=R+1
goto c
w: *_i64(a,uint32(b)+40)=f
goto e
x: *_i64(a,uint32(b)+8)=g
goto f
y: *_i64(a,uint32(b)+72)=e
goto g
z:P= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+64)=P+1
goto A
B:Q= *_i64(a,uint32(b)+32)
*_i64(a,uint32(b)+32)=Q+1
goto C
q:az=Fn11413(m,104)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=az
goto r
s:D=0
goto t
}
func Fn11406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,s,e,av,f,aw,ax,ay,t,E,az,u,c,g,aA,F int32
var G,H,h,aB,I,v,w,J,aC,x,K,L,aD,N,O,aE int32
var P,b,aF,y,aG,j,Q,aH,aI,aJ,aK,k,R,aL,S,aM int32
var z,T,U,V,W,X,Y,aN,l,Z,aO,aP,aa,n,aQ,A int32
var o,ab,B,ac,ad,aR,C,aS,aT,ae,af,aU,aV,p,ag,ah int32
var ai,q,aj,ak,aW,aX,aY,aZ,al,d,a0,a1,a2,am,a3,a4 int32
var a5,an,r,a6,ao,a7,a8,i,ap,aq,ar,as,at,au,a9 int32
D= *_i32(a,uint32(l0)+40)
s=5
e=D+l2<<(uint(s)%32)
av=int32(*_u8(a,uint32(e)+28))
f=D+l1<<(uint(s)%32)
aw=int32(*_u8(a,uint32(f)+28))
ax=av&(aw|254)
*_u8(a,uint32(e)+28)=uint8(ax)
ay= *_i32(a,uint32(l0)+40)
t=(f-ay)>>(uint(s)%32)
E= *_i32(a,uint32(f)+12)
if 0<=E{goto h
}
i: *_i32(a,uint32(f)+12)= -1
P= *_i32(a,uint32(f)+20)
if P!=0{goto j
}
k: *_i32(a,uint32(f)+20)=0
return
h:az= *_i32(a,uint32(l0)+36)
u=E
l:c=az+u*36
g= *_i32(a,uint32(c))
if t!=g{goto m
}
G=24
n:H= *_i32(a,uint32(c+G))
h= *_i32(a,uint32(c)+8)
if h==l2{goto c
}
if l2==g{goto o
}
aB= *_i32(a,uint32(c)+4)
if aB!=l2{x=1
goto d
}
I=28
if l1==h{v=I
w=32
goto e
}
if l1!=g{goto c
}
v=I
w=24
e:J=c+v
aC= *_i32(a,uint32(J))
*_i32(a,uint32(w+c))=aC
*_i32(a,uint32(J))= -1
c:x=0
d:if l1==h{goto p
}
K=h
q:if l1==g{goto r
}
L=g
s:aD= *_i32(a,uint32(c)+4)
if l1==aD{goto t
}
u:if x!=0{goto v
}
w:if 0<=H{u=H
goto l
}
goto i
m:aA= *_i32(a,uint32(c)+4)
if aA==t{goto x
}
F=32
y:G=F
goto n
x:F=28
goto y
o:if l1!=h{x=0
goto d
}
v=24
w=32
goto e
p: *_i32(a,uint32(c)+8)=l2
K=l2
goto q
r: *_i32(a,uint32(c))=l2
L=l2
goto s
t: *_i32(a,uint32(c)+4)=l2
goto u
v:if l2==L{goto z
}
N=28
A:if l2==K{goto B
}
O=N
C:aE= *_i32(a,uint32(e)+12)
*_i32(a,uint32(c+O))=aE
*_i32(a,uint32(e)+12)=u
goto w
z:N=24
goto A
B:O=32
goto C
j:b=P
D:aF= *_i32(a,uint32(b)+4)
if aF<0{goto E
}
Q= *_i32(a,uint32(l0)+8)
aH= *_i32(a,uint32(b)+64)
aI= *_i32(a,uint32(Q+aH*56)+20)
aJ= *_i32(a,uint32(b)+72)
z=aI
T=Q
U=aJ
F:V= *_i32(a,uint32(U))
if z==0{p=V
goto f
}
W=z
X=T
Y=V
G:aN= *_i32(a,uint32(b)+80)
l=0
Z=W
H:aO= *_i32(a,uint32(l+aN))
if l2==aO{goto I
}
aa=Z-1
if aa!=0{l=l+4
Z=aa
goto H
}
n=0
J:aQ= *_i32(a,uint32(b)+80)
A=0
o=A
ab=A
B=A
K:ac=o+aQ
ad= *_i32(a,uint32(ac))
if ad==l2{goto a
}
if l1!=ad{ae=B
goto L
}
*_i32(a,uint32(ac))=l2
aR= *_i32(a,uint32(b)+72)
C=aR+o
if B&1==0{goto M
}
*_i32(a,uint32(C))=0
a:ae=1
L:af=ab+1
aU= *_i32(a,uint32(b)+64)
aV= *_i32(a,uint32(X+aU*56)+20)
if uint32(af)<uint32(aV){o=o+4
ab=af
B=ae
goto K
}
p=Y
f:if l3==0{goto g
}
ag= *_i32(a,uint32(l0)+44)
ah=40
ai= *_i32(a,uint32(ag+l2*ah))
q= *_i32(a,uint32(b)+60)
aj=ag+q*ah
ak= *_i32(a,uint32(aj))
if ai&(ak^-1)==0{goto g
}
*_i32(a,uint32(aj))=ai|ak
aW=m.G0
aX=m.G4
if aW-aX<65536{goto N
}
aY=m.G0
m.G0=aY-32
aZ= *_i32(a,uint32(l0)+40)
al= *_i32(a,uint32(aZ+q<<5)+20)
if al!=0{goto O
}
P:a9=m.G0
m.G0=a9+32
g:if p!=0{b=p
goto D
}
goto k
Q:aK= *_i32(a,uint32(b)+80)
k=0
R=j
R:aL= *_i32(a,uint32(k+aK))
if aL==t{goto S
}
S=R-1
if S!=0{k=k+4
R=S
goto R
}
W=j
X=y
Y=0
goto G
E:y= *_i32(a,uint32(l0)+8)
aG= *_i32(a,uint32(b)+64)
j= *_i32(a,uint32(y+aG*56)+20)
if j!=0{goto Q
}
p=0
goto f
S:aM= *_i32(a,uint32(b)+72)
z=j
T=y
U=aM+k
goto F
I:aP= *_i32(a,uint32(b)+72)
n=aP+l
goto J
M:if n==0{aT= *_i32(a,uint32(e)+20)
*_i32(a,uint32(C))=aT
*_i32(a,uint32(e)+20)=b
goto a
}
aS= *_i32(a,uint32(n))
*_i32(a,uint32(C))=aS
*_i32(a,uint32(n))=0
goto a
N:base.Wasm_trap_unreachable()
for{}
O:d=al
T:a0= *_i32(a,uint32(d)+4)
if a0<0{goto U
}
a3= *_i32(a,uint32(d)+72)
a4= *_i32(a,uint32(a3))
i=a4
b:ap= *_i32(a,uint32(l0)+44)
aq=40
ar= *_i32(a,uint32(ap+q*aq))
as= *_i32(a,uint32(d)+60)
at=ap+as*aq
au= *_i32(a,uint32(at))
if ar&(au^-1)!=0{goto V
}
W:if i!=0{d=i
goto T
}
goto P
X:a5= *_i32(a,uint32(d)+80)
an=am
r=0
Y:a6= *_i32(a,uint32(r+a5))
if a6==q{goto Z
}
ao=an-1
if ao!=0{an=ao
r=r+4
goto Y
}
i=0
goto b
U:a1= *_i32(a,uint32(l0)+8)
a2= *_i32(a,uint32(d)+64)
am= *_i32(a,uint32(a1+a2*56)+20)
if am!=0{goto X
}
i=0
goto b
Z:a7= *_i32(a,uint32(d)+72)
a8= *_i32(a,uint32(a7+r))
i=a8
goto b
V: *_i32(a,uint32(at))=ar|au
Fn11407(m,l0,as)
a=m.M
goto W
}
func Fn11794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var R,S,T,b,U,v,c,w,V,W,l,X,Y,n,Z,o int32
var aa,ab,e,x,y,ac,ad,z,h,ae,A,af,f,p,ag,ah int32
var q,ai,aj,B,C,D,ak,i,g,E,r,F,G,s,d,al int32
var H,j,I,am,an,ao,J,ap,K,t,aq,ar,as,L,at,au int32
var av,aw,k,N,O,u,P,Q,ax int32
_=S
R= *(*int32)(unsafe.Add(a,_consts[41]))
S=Fn11547(m,l0,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+12)=l6
U= *(*int32)(unsafe.Add(a,_consts[41]))
if l4!=0{goto i
}
v=l2
j:if l2!=0{goto k
}
c=v
l:w=b+48
V=int32(*_u8(a,uint32(l1)))
if V==2{goto m
}
base.MemoryCopy(m,w,l1,int32(92))
ao= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=ao|4194304
J= *_i32(a,uint32(b)+104)
if J==8737{goto n
}
K=J
o: *_i32(a,uint32(b)+104)=8737
*_i32(a,uint32(b)+212)=K
t= *_i32(a,uint32(b)+56)
aq=int32(*_u8(a,uint32(t)+4))
if aq&64==0{goto p
}
q:as= *_i32(a,uint32(l1)+12)
if as!=0{goto f
}
*_i32(a,uint32(b)+208)=l3
L=0
*_i32(a,uint32(b)+60)=L
*_i32(a,uint32(b)+204)=L
b:return
a:return
i:v=U
goto j
k:c=l2
goto l
f: *_i32(a,uint32(b)+208)=l3
*_i32(a,uint32(b)+60)=c
P=0
*_i32(a,uint32(b)+204)=P
if c==P{goto b
}
Q= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=Q|1
if l4==0{goto b
}
if Q&16!=0{goto b
}
*_i32(a,uint32(b)+204)=l4
ax= *_i32(a,uint32(l4))
*_i32(a,uint32(l4))=ax+1
goto b
e: *_i32(a,uint32(b)+84)=u
goto f
g: *_i32(a,uint32(b)+52)=N
O= *_i32(a,uint32(l1)+56)
if O==0{u=k
goto e
}
base.MemoryFill(m,k,int32(0),O)
u=k
goto e
c:at= *_i32(a,uint32(l1)+56)
au=Fn11462(m,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+52)
k=au
N=aw|67108864
goto g
m:base.MemoryCopy(m,w,l1,int32(156))
W= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=W&-4194433|4194304
l= *_i32(a,uint32(b)+56)
X=int32(*_u8(a,uint32(l)+4))
if X&64==0{goto r
}
s:n= *_i32(a,uint32(b)+132)
if n!=0{goto t
}
u:o= *_i32(a,uint32(l1)+72)
if o&1!=0{goto v
}
e=o
w:if l5==0{goto x
}
z= *_i32(a,uint32(l1)+76)
if z==0{goto y
}
if e!=0{f=e
goto d
}
h=Fn13279(m,z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
A= *_i32(a,uint32(l1)+72)
if A&1!=0{goto z
}
*_i32(a,uint32(l1)+72)=h
f=h
d: *_i32(a,uint32(b)+120)=f
y:p= *_i32(a,uint32(l1)+36)
if p&1!=0{goto A
}
q=p
B:if q!=0{goto C
}
B= *_i32(a,uint32(l1)+4)
if B&4194304==0{goto c
}
C= *_i32(a,uint32(l1)+12)
if C!=c{goto D
}
D=0
E:if D!=0{goto c
}
if c!=C{goto F
}
G:ak= *_i32(a,uint32(l1)+56)
i=(ak+7)& -8
g= *(*int32)(unsafe.Add(a,_consts[66]))
E= *_i32(a,uint32(g)+4)
r= *_i32(a,uint32(g))
if uint32(i)<=uint32(E-r){goto H
}
F=i+16
G=E-g
if uint32(G)<uint32(F){goto I
}
s=G
J:d=Fn11462(m,s)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(d)+8)=g
*(*int32)(unsafe.Add(a,_consts[66]))=d
*_i32(a,uint32(d)+4)=s+d
H=d+16
*_i32(a,uint32(d))=H+i
j=H
K:I= *_i32(a,uint32(l1)+36)
if I&1!=0{goto L
}
*_i32(a,uint32(l1)+36)=j
M:an= *_i32(a,uint32(b)+52)
k=j
N=an& -67108865
goto g
r:Y= *_i32(a,uint32(l))
*_i32(a,uint32(l))=Y+1
goto s
t:Z= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Z+1
goto u
v:aa= *(*int32)(unsafe.Add(a,_consts[65]))
ab= *_i32(a,uint32(aa+o))
e=ab
goto w
x:if e!=0{y=e
goto h
}
x= *_i32(a,uint32(b)+124)
if x!=0{y=x
goto h
}
f=0
goto d
h:ac=Fn13279(m,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=ac
goto d
z:af= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(af+A))=h
f=h
goto d
A:ag= *(*int32)(unsafe.Add(a,_consts[65]))
ah= *_i32(a,uint32(ag+p))
q=ah
goto B
C:ai= *_i32(a,uint32(l1)+12)
if ai!=c{goto c
}
aj=int32(*_u8(a,uint32(l1)+7))
if aj&4==0{u=q
goto e
}
goto c
D:D=B&128
goto E
F: *_i32(a,uint32(l1)+12)=c
goto G
H: *_i32(a,uint32(g))=r+i
j=r
goto K
I:s=F
goto J
L:am= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(am+I))=j
goto M
n:ap= *_i32(a,uint32(l1)+164)
K=ap
goto o
p:ar= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ar+1
goto q
}
func Fn11873(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var U,B,V,W,l,C,c,p,f,q,r,X,Y,D,Z,E int32
var b,F,aa,ab,G,g,h,s,H,I,J,t,ac,K,ad,ae int32
var i,u,v,af,ag,L,ah,N,j,ai,aj,k,w,x,ak,al int32
var O,am,P,d,an,ao,ap,aq,ar,Q,R,as,at,n,au,av int32
var aw,y,z,S,ax,T int32
var e,ay,o,A int64
_=U
U=28088568
B= *(*int32)(unsafe.Add(a,_consts[67]))
if B<=0{goto h
}
V= *(*int32)(unsafe.Add(a,_consts[68]))
W= *(*int32)(unsafe.Add(a,_consts[69]))
l=V+W*(B-1)
i:if l==0{goto j
}
C= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(l)<uint32(C){A=l0
goto b
}
e=l0
c=l
k:p=int32(*_u8(a,uint32(c)))
switch p-159{case 0:goto l
case 1,2:goto m
case 3:goto n
default:}
if p==62{A=e
goto b
}
m:if 2<=e{goto o
}
return 1
h:l=0
goto i
j:return 1
b:return base.B2i32(A==0)
p:A=o
goto b
c:T=c-12
if uint32(C)<=uint32(T){e=o
c=T
goto k
}
goto p
d:ax= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+4)=ax
o=e
goto c
e: *_i32(a,uint32(b)+8)=S
goto d
f:R= *_i32(a,uint32(l1)+8)
as=int32(*_u8(a,uint32(l1)+16))
if as!=6{y=R
goto g
}
at= *(*int32)(unsafe.Add(a,_consts[70]))
n=m.T0[at].(func(*base.Module,int32)int32)(m,R)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=n
av=int32(*_u8(a,uint32(n)+4))
if av&64==0{y=n
goto g
}
aw=0
*_u8(a,uint32(l1)+17)=uint8(aw)
y=n
g:ay= *_i64(a,uint32(l1)+12)
z=Q+h<<4
*_i32(a,uint32(z)+12)=0
*_i64(a,uint32(z)+4)=ay
*_i32(a,uint32(z))=y
S=h
goto e
q:ar= *_i32(a,uint32(g)+124)
Q=ar
goto f
o:if p!=0{goto r
}
s:o=e-1
goto c
l:i= *(*int32)(unsafe.Add(a,_consts[71]))
u= *_i32(a,uint32(i)+64)
*_i32(a,uint32(i)+64)=u+1
v= *(*int32)(unsafe.Add(a,_consts[72]))
if uint32(u)<uint32(v){goto t
}
*(*int32)(unsafe.Add(a,_consts[72]))=v<<2
ag= *_i32(a,uint32(i)+68)
L=Fn11463(m,ag,v*112)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(i)+68)=L
N=L
u:j=N+u*28
*_i64(a,uint32(j)+4)= -1
*_i64(a,uint32(j)+12)=4294967295
*_i32(a,uint32(j)+24)=671
ai= *(*int32)(unsafe.Add(a,_consts[73]))
aj= *_i32(a,uint32(c)+4)
*_i32(a,uint32(j)+4)=aj
*_i32(a,uint32(j)+20)=ai
o=e
goto c
n:f= *(*int32)(unsafe.Add(a,_consts[71]))
q= *_i32(a,uint32(f)+64)
*_i32(a,uint32(f)+64)=q+1
r= *(*int32)(unsafe.Add(a,_consts[72]))
if uint32(q)<uint32(r){goto v
}
*(*int32)(unsafe.Add(a,_consts[72]))=r<<2
Y= *_i32(a,uint32(f)+68)
D=Fn11463(m,Y,r*112)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(f)+68)=D
E=D
w:b=E+q*28
*_i32(a,uint32(b)+4)= -1
*_i32(a,uint32(b)+24)=33554594
*_i64(a,uint32(b)+8)= -1
F=0
*_i32(a,uint32(b)+16)=F
aa= *(*int32)(unsafe.Add(a,_consts[73]))
ab= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+12)=ab
*_i32(a,uint32(b)+20)=aa
if l1==F{goto d
}
G=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(b)+26)=uint8(G)
if G==1{goto x
}
ae= *_i32(a,uint32(l1)+8)
S=ae
goto e
v:X= *_i32(a,uint32(f)+68)
E=X
goto w
a:return 0
x:g= *(*int32)(unsafe.Add(a,_consts[71]))
h= *_i32(a,uint32(g)+116)
*_i32(a,uint32(g)+116)=h+1
s= *(*int32)(unsafe.Add(a,_consts[74]))
if uint32(h)<uint32(s){goto q
}
H=s
I=s<<4
y:J=I+256
t=H+16
if uint32(t)<=uint32(h){H=t
I=J
goto y
}
*(*int32)(unsafe.Add(a,_consts[74]))=t
ac= *_i32(a,uint32(g)+124)
K=Fn11463(m,ac,J)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(g)+124)=K
Q=K
goto f
t:af= *_i32(a,uint32(i)+68)
N=af
goto u
r:k= *(*int32)(unsafe.Add(a,_consts[71]))
w= *_i32(a,uint32(k)+64)
*_i32(a,uint32(k)+64)=w+1
x= *(*int32)(unsafe.Add(a,_consts[72]))
if uint32(w)<uint32(x){goto z
}
*(*int32)(unsafe.Add(a,_consts[72]))=x<<2
al= *_i32(a,uint32(k)+68)
O=Fn11463(m,al,x*112)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(k)+68)=O
P=O
A:d=P+w*28
*_i64(a,uint32(d)+4)= -1
*_i64(a,uint32(d)+12)=8589934591
an=0
*_u16(a,uint32(d)+26)=uint16(an)
ao= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(d)+20)=ao
ap=int32(*_u16(a,uint32(c)))
aq= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+4)=aq
*_u16(a,uint32(d)+24)=uint16(ap)
goto s
z:ak= *_i32(a,uint32(k)+68)
P=ak
goto A
}
func Fn12290(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,l,t,u,Q,h,k,v,w,x,y,c,n,z,R,S int32
var T,e,U,A,o,V,W,X,p,Y,Z,B,aa,C,ab,ac int32
var ad,ae,af,f,ag,ah,ai,aj,ak,D,al,am,b,i,an,ao int32
var ap,aq,ar,E,F,as,d,at,au,av,G,aw,H,ax,ay,I int32
var az,j,aA,aB,aC,J,g,aD,aE,aF,K,aG,aH,q,aI,aJ int32
var r,L,aK,aL,aM,aN,s,aO,N,aP,O,aQ,aR,aS int32
*_i32(a,uint32(l0))=l1
P= *_i32(a,uint32(l1)+4)
l=l0+P
t=int32(*_u8(a,uint32(l)+8))
if t==12{goto j
}
h=l
k=t
k:v=k&255
if v==7{goto l
}
if v==10{goto m
}
c=h
n=k
n:z=n&255
if z!=8{goto o
}
e= *_i32(a,uint32(c))
U= *_i32(a,uint32(e))
*_i32(a,uint32(e))=U+1
A= *_i32(a,uint32(l1)+32)
o=l0+A
V=int32(*_u8(a,uint32(o)+8))
switch V{case 0:goto p
default:p=o
case 10:goto q
}
g:Fn12278(m,e,0,p,l1,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(e))
B=Z-1
*_i32(a,uint32(e))=B
if B!=0{goto b
}
Fn13596(m,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b:aN= *_i32(a,uint32(l1)+4)
s=l0+aN
aO=int32(*_u8(a,uint32(s)+9))
if aO==0{goto h
}
N= *_i32(a,uint32(s))
aP= *_i32(a,uint32(N))
O=aP-1
*_i32(a,uint32(N))=O
if O!=0{goto h
}
aQ= *_i32(a,uint32(s))
Fn13802(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
h:aS= *_i32(a,uint32(l0))
return aS+56
j:u= *_i32(a,uint32(l))
Q=int32(*_u8(a,uint32(u)+8))
h=u
k=Q
goto k
c:aL=int32(*_u8(a,uint32(l1)+27))
if aL==0{goto b
}
aM= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aM)+8)=1
goto b
d:i= *_i32(a,uint32(b))
an= *_i32(a,uint32(i))
if uint32(an)<2{goto i
}
ao=Fn13279(m,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=ao
aq=int32(*_u8(a,uint32(i)+4))
if aq&64!=0{goto i
}
ar= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ar-1
i:E= *_i32(a,uint32(l1)+32)
F=l0+E
as=int32(*_u8(a,uint32(F)+8))
if as!=0{j=F
goto e
}
d= *_i32(a,uint32(b))
at=int32(*_u8(a,uint32(d)+4))
if at&64!=0{goto r
}
au= *_i32(a,uint32(d))
*_i32(a,uint32(d))=au+1
av= *_i32(a,uint32(l1)+32)
G=av
s:Fn12090(m,G,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
H=28089048
ax=int32(*_u8(a,uint32(d)+4))
if ax&64!=0{j=H
goto e
}
ay= *_i32(a,uint32(d))
I=ay-1
*_i32(a,uint32(d))=I
if I!=0{j=H
goto e
}
Fn13315(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto c
l:b=h
goto d
m:w= *_i32(a,uint32(h))
x=w+8
y=int32(*_u8(a,uint32(w)+16))
if y==7{b=x
goto d
}
c=x
n=y
goto n
t:if uint32(n&255)<=2{goto u
}
Fn12279(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
o:if z!=6{goto t
}
Fn12288(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*_u8(a,uint32(l1)+27))
if S&6==0{goto b
}
T= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+T)+8)=0
goto b
a:return 0
q:X= *_i32(a,uint32(o))
p=X+8
goto g
p:Fn12090(m,A,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
p=28089048
goto g
u:if k&255!=10{goto f
}
C= *_i32(a,uint32(h))
ab= *_i32(a,uint32(C)+24)
if ab==0{goto f
}
ac=Fn12087(m,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto f
}
ae=int32(*_u8(a,uint32(l1)+27))
if ae&6==0{goto b
}
af= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+af)+8)=0
goto b
f:f=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(c))=f
ah=int32(*_u8(a,uint32(c)+8))
*_i32(a,uint32(c)+8)=775
if ah!=2{b=c
goto d
}
ai= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ai+1
Fn13870(m,8192,9041323,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(f))
D=ak-1
*_i32(a,uint32(f))=D
if D!=0{b=c
goto d
}
Fn13315(m,f)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
e:aA= *_i32(a,uint32(b))
aB=int32(*_u8(a,uint32(j)+8))
if aB==10{goto v
}
J=j
w:g=Fn13301(m,aA,J)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if g==0{goto x
}
aF=int32(*_u8(a,uint32(g)+9))
if aF!=0{goto y
}
z:aH=int32(*_u8(a,uint32(l1)+27))
if aH==0{goto b
}
q= *_i32(a,uint32(g))
aI= *_i32(a,uint32(g)+4)
aJ= *_i32(a,uint32(l1)+12)
r=l0+aJ
L= *_i32(a,uint32(g)+8)
*_i32(a,uint32(r)+8)=L
*_i32(a,uint32(r)+4)=aI
*_i32(a,uint32(r))=q
if L&65280==0{goto b
}
aK= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aK+1
goto b
r:G=E
goto s
v:aC= *_i32(a,uint32(j))
J=aC+8
goto w
x:Fn12079(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto c
y:K= *_i32(a,uint32(g))
aG= *_i32(a,uint32(K))
*_i32(a,uint32(K))=aG+1
goto z
}
func Fn12352(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,U,V,W,n,v,w,X,o,h,x,y,z,A,f,c int32
var Y,B,Z,aa,ab,ac,C,d,D,ad,ae,af,b,ag,ah,ai int32
var aj,ak,E,al,F,G,am,an,H,ao,g,ap,i,aq,j,I int32
var J,ar,as,e,at,p,K,au,av,k,aw,ax,ay,az,l,aA int32
var q,aB,aC,r,L,aD,aE,aF,s,aG,N,aH,O,aI,aJ,aK int32
var aL,t,aM,P,aN,Q,aO,aP,aQ,aR,aS,u,aT,R,aU,S int32
var aV,aW,aX,aY int32
_=ay
T=m.G0
U=m.G4
if T-U<65536{goto k
}
V=m.G0
m.G0=V-32
*_i32(a,uint32(l0))=l1
W= *_i32(a,uint32(l1)+4)
n=l0+W
v=int32(*_u8(a,uint32(n)+8))
if v==12{goto l
}
o=v
h=n
m:x=o&255
if x!=7{goto n
}
f=h
o:c= *_i32(a,uint32(f))
Y= *_i32(a,uint32(c))
if uint32(Y)<2{goto p
}
B=Fn13279(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=B
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{g=B
goto c
}
ab= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ab-1
ac= *_i32(a,uint32(f))
g=ac
c:ap= *_i32(a,uint32(l1)+8)
i=Fn12350(m,g,l0+ap,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if i==0{goto e
}
j= *_i32(a,uint32(l1)+32)
I=int32(*_u8(a,uint32(l1)+53))
if I&6!=0{goto q
}
switch I-1{case 0:goto r
default:e=0
case 7:goto s
}
d:at=int32(*_u8(a,uint32(i)+8))
if at!=10{k=i
goto g
}
p= *_i32(a,uint32(i))
K=p+8
au= *_i32(a,uint32(p)+24)
if au==0{k=K
goto g
}
Fn12339(m,p,e,l1,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
l=K
t:aA=int32(*_u8(a,uint32(l1)+27))
if aA==0{goto h
}
q= *_i32(a,uint32(l))
aB= *_i32(a,uint32(l)+4)
aC= *_i32(a,uint32(l1)+12)
r=l0+aC
L= *_i32(a,uint32(l)+8)
*_i32(a,uint32(r)+8)=L
*_i32(a,uint32(r)+4)=aB
*_i32(a,uint32(r))=q
if L&65280==0{goto h
}
aD= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aD+1
h:aE=int32(*_u8(a,uint32(l1)+53))
if aE&6==0{goto b
}
aF= *_i32(a,uint32(l1)+32)
s=l0+aF
aG=int32(*_u8(a,uint32(s)+9))
if aG==0{goto b
}
N= *_i32(a,uint32(s))
aH= *_i32(a,uint32(N))
O=aH-1
*_i32(a,uint32(N))=O
if O!=0{goto b
}
aI= *_i32(a,uint32(s))
Fn13802(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:aS= *_i32(a,uint32(l1)+4)
u=l0+aS
aT=int32(*_u8(a,uint32(u)+9))
if aT==0{goto i
}
R= *_i32(a,uint32(u))
aU= *_i32(a,uint32(R))
S=aU-1
*_i32(a,uint32(R))=S
if S!=0{goto i
}
aV= *_i32(a,uint32(u))
Fn13802(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
i:aX= *_i32(a,uint32(l0))
aY=m.G0
m.G0=aY+32
return aX+56
k:base.Wasm_trap_unreachable()
for{}
l:w= *_i32(a,uint32(n))
X=int32(*_u8(a,uint32(w)+8))
o=X
h=w
goto m
e:aK=int32(*_u8(a,uint32(l1)+53))
if aK&6==0{goto f
}
aL= *_i32(a,uint32(l1)+32)
t=l0+aL
aM=int32(*_u8(a,uint32(t)+9))
if aM==0{goto f
}
P= *_i32(a,uint32(t))
aN= *_i32(a,uint32(P))
Q=aN-1
*_i32(a,uint32(P))=Q
if Q!=0{goto f
}
aO= *_i32(a,uint32(t))
Fn13802(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
f:aQ=int32(*_u8(a,uint32(l1)+27))
if aQ==0{goto b
}
aR= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aR)+8)=1
goto b
j:D=C&255
if D==8{goto u
}
if uint32(D)<=2{goto v
}
F= *_i32(a,uint32(l1)+8)
G=l0+F
am=int32(*_u8(a,uint32(G)+8))
if am!=0{goto w
}
Fn12090(m,F,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
H=28089048
x:Fn12347(m,d,H,l1,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto e
n:if x!=10{C=o
d=h
goto j
}
y= *_i32(a,uint32(h))
z=y+8
A=int32(*_u8(a,uint32(y)+16))
if A!=7{C=A
d=z
goto j
}
f=z
goto o
p:g=c
goto c
a:return 0
u:ad= *_i32(a,uint32(d))
ae= *_i32(a,uint32(l1)+8)
Fn12346(m,ad,l0+ae,l1,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
v:b=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(d))=b
ah=int32(*_u8(a,uint32(d)+8))
*_i32(a,uint32(d)+8)=775
if ah!=2{g=b
goto c
}
ai= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ai+1
Fn13870(m,8192,9041323,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b))
E=ak-1
*_i32(a,uint32(b))=E
if E!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
w:H=G
goto x
q:e=l0+j
goto d
s:J=l0+j
ar=int32(*_u8(a,uint32(J)+8))
if ar!=0{e=J
goto d
}
Fn12090(m,j,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e=28089048
goto d
r:e=j
goto d
g:aw= *_i32(a,uint32(l1)+16)
ax= *_i32(a,uint32(aw<<2)+uint32(_consts[75]))
ay=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,k,k,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
l=k
goto t
}
func Fn12382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var K,L,N,b,s,t,u,O,v,j,P,Q,w,R,g,n int32
var S,T,o,U,V,W,h,X,Y,k,Z,aa,ab,ac,ad,x int32
var l,ae,af,y,ag,ah,f,z,A,B,ai,aj,c,ak,al,am int32
var an,ao,ap,aq,ar,i,as,at,C,au,p,D,av,aw,d,ax int32
var q,ay,az,r,E,aA,e,aB,F,aC,G,aD,H,aE,I,J int32
var aF int32
var aG,aH int64
K=m.G0
L=m.G4
if K-L<65536{goto k
}
N=m.G0
b=N-48
m.G0=b
s=0
*_i32(a,uint32(b)+12)=s
*_i32(a,uint32(b)+40)=s
*_i64(a,uint32(b)+32)=0
t=int32(*_u8(a,uint32(l0)+8))
if t!=8{goto l
}
v=l0
m:j= *_i32(a,uint32(v))
P=int32(*_u8(a,uint32(l1)+8))
if P==6{goto n
}
w=Fn13655(m,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=w
n=w
o:S= *_i32(a,uint32(j)+20)
T= *_i32(a,uint32(S)+36)
o=m.T0[T].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,n,1,b+32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if o==0{goto p
}
ad=int32(*_u8(a,uint32(o)+8))
if ad!=15{x=o
goto f
}
*_i32(a,uint32(b)+24)=15
b:l= *_i32(a,uint32(b)+40)
if g==0{f=l
goto d
}
ae=int32(*_u8(a,uint32(g)+4))
if ae&64!=0{f=l
goto d
}
af= *_i32(a,uint32(g))
y=af-1
*_i32(a,uint32(g))=y
if y!=0{f=l
goto d
}
Fn11415(m,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f=l
d:z=int32(*_u8(a,uint32(b)+24))
if z!=12{goto q
}
c= *_i32(a,uint32(b)+16)
ak=int32(*_u8(a,uint32(l3)+16))
if ak&1==0{goto g
}
al=int32(*_u8(a,uint32(l2)+8))
if al==10{goto g
}
am=Fn12370(m,c,l2,b+12,l4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=am
c:ax=int32(*_u8(a,uint32(l3)+27))
if ax==0{goto h
}
q= *_i32(a,uint32(d))
ay= *_i32(a,uint32(d)+4)
az= *_i32(a,uint32(l3)+12)
r=l4+az
E= *_i32(a,uint32(d)+8)
*_i32(a,uint32(r)+8)=E
*_i32(a,uint32(r)+4)=ay
*_i32(a,uint32(r))=q
if E&65280==0{goto h
}
aA= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aA+1
h:e= *_i32(a,uint32(b)+12)
if e==0{goto e
}
aB= *_i32(a,uint32(e))
F=aB-1
*_i32(a,uint32(e))=F
if F==0{goto r
}
G= *_i32(a,uint32(e)+4)
if G==26{goto s
}
I=e
J=G
t:if J&-1008!=0{goto e
}
Fn13207(m,I)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
e:m.G0=b+48
return
k:base.Wasm_trap_unreachable()
for{}
i:Fn12307(m,l0,l1,l3,l4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+24)=15
f=0
goto d
f: *_i32(a,uint32(b)+24)=12
*_i32(a,uint32(b)+16)=x
goto b
l:if t!=10{goto i
}
u= *_i32(a,uint32(l0))
O=int32(*_u8(a,uint32(u)+16))
if O!=8{goto i
}
v=u+8
goto m
n:Q= *_i32(a,uint32(l1))
g=0
n=Q
goto o
a:return
p:V= *_i32(a,uint32(j)+20)
W= *_i32(a,uint32(V)+20)
h=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,j,n,1,b+32,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h==b+16{goto u
}
ac= *(*int32)(unsafe.Add(a,_consts[2]))
if ac==0{x=h
goto f
}
*_i32(a,uint32(b)+24)=15
goto b
u:Y=int32(*_u8(a,uint32(h)+8))
if Y!=10{goto b
}
k= *_i32(a,uint32(h))
Z= *_i32(a,uint32(k))
if Z!=1{goto b
}
aG= *_i64(a,uint32(k)+8)
aa= *_i32(a,uint32(k)+16)
*_i32(a,uint32(h)+8)=aa
*_i64(a,uint32(h))=aG
Fn11458(m,k)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
q:A=28089048
if z==15{d=A
goto c
}
B=0
Fn13876(m,B,8522529,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn13803(m,b+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=A
goto c
g:if f==0{goto j
}
ao= *_i32(a,uint32(f)+28)
if ao&33554431==0{goto j
}
ap=Fn12401(m,f,c,l2,b+12,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
d=ap
goto c
j:ar=int32(*_u8(a,uint32(l2)+8))
if ar!=10{goto v
}
if c==l2{d=c
goto c
}
C= *_i32(a,uint32(l2))
au= *_i32(a,uint32(C))
p=C
D=au+1
w: *_i32(a,uint32(p))=D
av=int32(*_u8(a,uint32(c)+9))
if av!=0{goto x
}
y: *_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=p
d=c
goto c
v:i=Fn11437(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i64(a,uint32(i))=111669149697
*_i32(a,uint32(i)+24)=0
at= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=778
aH= *_i64(a,uint32(l2))
*_i32(a,uint32(l2))=i
*_i32(a,uint32(i)+16)=at
*_i64(a,uint32(i)+8)=aH
p=i
D=2
goto w
x:aw= *_i32(a,uint32(c))
*_i32(a,uint32(b)+12)=aw
goto y
r:Fn13802(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto e
s:aD=int32(*_u8(a,uint32(e)+17))
if aD&2==0{goto e
}
H= *_i32(a,uint32(e)+8)
aE= *_i32(a,uint32(H)+4)
I=H
J=aE
goto t
}
func Fn12517(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,e,J,j,n,K,s,L,d,t,u,N,k,O,P,Q int32
var o,R,v,S,w,T,U,g,V,x,W,X,p,Y,y,Z int32
var b,h,z,aa,l,q,ab,ac,ad,ae,af,A,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,B,ar,C,as,at,D,au,av,aw int32
var ax,ay,az,aA,aB,aC,aD,E int32
var aE,aF,aG,i,F,aH,f int64
var c,G,r,H float64
_,_=ax,aB
I=m.G0
e=I-32
m.G0=e
*_i32(a,uint32(l0))=l1
J= *_i32(a,uint32(l1)+4)
j=l0+J
n=int32(*_u8(a,uint32(j)+8))
K=int32(*_u8(a,uint32(l1)+16))
if K&1!=0{goto h
}
if n&255!=10{b=j
goto c
}
g= *_i32(a,uint32(j))
V= *_i32(a,uint32(g))
x=V-1
*_i32(a,uint32(g))=x
if x==0{goto i
}
p=g+8
Y=int32(*_u8(a,uint32(g)+17))
if Y==0{b=p
goto c
}
y= *_i32(a,uint32(p))
Z= *_i32(a,uint32(y))
*_i32(a,uint32(y))=Z+1
b=p
c:h= *_i32(a,uint32(l1)+8)
z=int32(*_u8(a,uint32(h)+8))
if z==6{D=h
goto e
}
switch z-1{case 0:goto j
case 1:f=0
goto b
case 2:goto k
case 3:goto l
case 4:goto m
default:case 8:goto n
}
Fn12533(m,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u8(a,uint32(b)+9))
if aq==0{goto d
}
B= *_i32(a,uint32(b))
ar= *_i32(a,uint32(B))
C=ar-1
*_i32(a,uint32(B))=C
if C!=0{goto d
}
as= *_i32(a,uint32(b))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:aD= *_i32(a,uint32(l0))
E=aD+28
o:m.G0=e+32
return E
h:if n&255==12{goto p
}
d=j
t=n
q:if t&255==10{goto r
}
k=Fn11437(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i64(a,uint32(k))=111669149698
aE= *_i64(a,uint32(d))
P= *_i32(a,uint32(d)+8)
*_i32(a,uint32(k)+24)=0
*_i32(a,uint32(k)+16)=P
*_i64(a,uint32(k)+8)=aE
*_i32(a,uint32(d)+8)=778
*_i32(a,uint32(d))=k
s:Q= *_i32(a,uint32(l1)+4)
o=l0+Q
R=int32(*_u8(a,uint32(o)+9))
if R==0{b=d
goto c
}
v= *_i32(a,uint32(o))
S= *_i32(a,uint32(v))
w=S-1
*_i32(a,uint32(v))=w
if w!=0{b=d
goto c
}
T= *_i32(a,uint32(o))
Fn13802(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=d
goto c
p:s= *_i32(a,uint32(j))
L=int32(*_u8(a,uint32(s)+8))
d=s
t=L
goto q
r:u= *_i32(a,uint32(d))
N= *_i32(a,uint32(u))
*_i32(a,uint32(u))=N+1
goto s
a:return 0
i:aF= *_i64(a,uint32(g)+8)
W= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+24)=W
*_i64(a,uint32(e)+16)=aF
Fn11458(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b=e+16
goto c
b:az= *_i32(a,uint32(l1)+12)
aA= *_i32(a,uint32(l0+az))
aB=Fn13303(m,aA,f,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto d
e:au= *_i32(a,uint32(l1)+12)
av= *_i32(a,uint32(l0+au))
aw= *_i32(a,uint32(D))
ax=Fn13286(m,av,aw,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto d
n:am= *_i32(a,uint32(h))
F= *_i64(a,uint32(am)+8)
*_i64(a,uint32(e)+8)=F
*_i64(a,uint32(e))=F
Fn13870(m,2,9531794,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(h))
aH= *_i64(a,uint32(ao)+8)
f=aH
goto b
m:c= *_f64(a,uint32(h))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto t
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto u
}
i=base.I64_trunc_sat_f64_s(c)
f:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{f=i
goto b
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{f=i
goto b
}
if base.F64_eq(c,base.F64_convert_i64_s(i))!=0{f=i
goto b
}
Fn13652(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f=i
goto b
j:aa= *_i32(a,uint32(b)+4)
l= *_i32(a,uint32(b))
q= *_i32(a,uint32(b)+8)
if q&65280!=0{goto v
}
w:Fn13870(m,8192,9081252,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn13803(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=aa
*_i32(a,uint32(b))=l
ae= *(*int32)(unsafe.Add(a,_consts[2]))
if ae==0{D=28094516
goto e
}
if q&65280==0{goto g
}
af= *_i32(a,uint32(l))
A=af-1
*_i32(a,uint32(l))=A
if A!=0{goto g
}
ag= *_i32(a,uint32(b))
Fn13802(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g:ai= *_i32(a,uint32(l0))
E=ai
goto o
k:f=1
goto b
l:aG= *_i64(a,uint32(h))
f=aG
goto b
v:ab= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ab+1
goto w
t:Fn13653(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
i=0
goto f
u:Fn13653(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
G=float64(1.8446744073709552e+19)
r=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),G)),c)
if base.F64_lt(r,float64(0))!=0{goto x
}
H=r
y:i=base.I64_trunc_sat_f64_u(H)
goto f
x:H=base.F64_add(r,G)
goto y
}
func Fn12550(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ad,ae,af,d,ag,s,ah,o,t,D,E,F,i,g,ai,G int32
var aj,ak,al,am,b,e,H,f,u,p,an,v,w,j,I,x int32
var J,K,L,y,ao,N,O,P,ap,h,aq,ar,as,at,au,av int32
var aw,ax,ay,az,Q,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,k int32
var aK,aL,aM,R,S,aN,z,aO,aP,T,q,U,aQ,V,aR,aS int32
var W,aT,aU,aV,aW,aX,aY int32
var X,A,Y,B,r,aZ,a0,l,Z,a1,n,aa int64
var c,ab,C,ac float64
_,_,_,_=aq,aD,aK,aW
ad=m.G0
ae=m.G4
if ad-ae<65536{goto l
}
af=m.G0
d=af-32
m.G0=d
*_i32(a,uint32(l0))=l1
ag= *_i32(a,uint32(l1)+8)
s=l0+ag
ah= *_i32(a,uint32(l1)+4)
o=l0+ah
t=int32(*_u8(a,uint32(o)+8))
if t!=7{goto m
}
i=o
n:g= *_i32(a,uint32(i))
ai= *_i32(a,uint32(g))
if uint32(ai)<2{goto o
}
G=Fn13279(m,g)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=G
ak=int32(*_u8(a,uint32(g)+4))
if ak&64!=0{b=G
goto g
}
al= *_i32(a,uint32(g))
*_i32(a,uint32(g))=al-1
am= *_i32(a,uint32(i))
b=am
g:e=s
p:H=int32(*_u8(a,uint32(e)+8))
if H!=6{goto q
}
f= *_i32(a,uint32(e))
u=int32(*_i8(a,uint32(f)+20))
if 57<u{k=f
goto c
}
p= *_i32(a,uint32(f)+16)
if u<=47{goto r
}
s:v=f+20
w=d+24
j=0
I=int32(*_u8(a,uint32(v)))
x=base.B2i32(I==45)
J=v+x
X=int64(*_i8(a,uint32(J)))
if base.B2i32(1<uint32(p))&base.B2i32(X==48)!=0{h=j
goto d
}
if 19<p-x{h=j
goto d
}
A=X-48
*_i64(a,uint32(w))=A
if I==45{goto t
}
K=1
u:if p!=K{goto v
}
r=A
w:ap=int32(*_u8(a,uint32(v)))
if ap==45{goto x
}
if r<0{h=j
goto d
}
y:h=1
d:if h==0{k=f
goto c
}
aZ= *_i64(a,uint32(d)+24)
aq=Fn13312(m,b,aZ)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b:aY= *_i32(a,uint32(l0))
m.G0=d+32
return aY+28
l:base.Wasm_trap_unreachable()
for{}
h:aW=Fn13312(m,b,aa)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
e: *_i64(a,uint32(d)+24)=n
aa=n
goto h
i:if S==0{goto z
}
z=R
A:aO=int32(*_u8(a,uint32(s)+8))
if aO==0{goto B
}
T=s
C:q=int32(*_u8(a,uint32(z)+8))
if q!=8{goto D
}
W= *_i32(a,uint32(z))
aT= *_i32(a,uint32(W)+20)
aU= *_i32(a,uint32(aT)+52)
m.T0[aU].(func(*base.Module,int32,int32))(m,W,T)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
m:if t!=10{R=o
S=t
goto i
}
D= *_i32(a,uint32(o))
E=D+8
F=int32(*_u8(a,uint32(D)+16))
if F!=7{R=E
S=F
goto i
}
i=E
goto n
o:b=g
goto g
a:return 0
E:Fn12545(m,e)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
c:aK=Fn13309(m,b,k)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
F:Fn12086(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *(*int32)(unsafe.Add(a,_consts[20]))
k=aJ
goto c
G:aF= *_i32(a,uint32(e))
Z= *_i64(a,uint32(aF)+8)
*_i64(a,uint32(d)+8)=Z
*_i64(a,uint32(d))=Z
Fn13870(m,2,9531794,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(e))
a1= *_i64(a,uint32(aH)+8)
n=a1
goto e
H:n=1
goto e
I:n=0
goto e
J:aC= *(*int32)(unsafe.Add(a,_consts[20]))
aD=Fn13309(m,b,aC)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
K:at=int32(*_u8(a,uint32(b)+4))
if at&64==0{goto L
}
M:c= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto N
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto O
}
l=base.I64_trunc_sat_f64_s(c)
j:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{goto f
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto f
}
if base.F64_eq(c,base.F64_convert_i64_s(l))!=0{goto f
}
Fn13652(m,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
f: *_i64(a,uint32(d)+24)=l
ay=int32(*_u8(a,uint32(b)+4))
if ay&64!=0{goto k
}
az= *_i32(a,uint32(b))
Q=az-1
*_i32(a,uint32(b))=Q
if Q!=0{goto k
}
Fn13315(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
P:as= *_i32(a,uint32(e))
e=as+8
goto p
Q:a0= *_i64(a,uint32(e))
n=a0
goto e
q:switch H{case 0:goto F
case 1:goto J
case 2:goto I
case 3:goto H
case 4:goto Q
case 5:goto K
default:goto E
case 9:goto G
case 10:goto P
}
r:if u!=45{k=f
goto c
}
an=int32(*_u8(a,uint32(f)+21))
if uint32((an-58)&255)<246{k=f
goto c
}
goto s
t:K=2
goto u
v:L=x^ -1+p
Y=A
y=J+1
R:ao=int32(*_u8(a,uint32(y)))
N=ao-48
if 9<uint32(N&255){h=j
goto d
}
B=Y*10+base.I64_extend_i32_u(N)&255
*_i64(a,uint32(w))=B
O=1
P=L-O
if P!=0{L=P
Y=B
y=y+O
goto R
}
r=B
goto w
x:if r-1<0{h=j
goto d
}
*_i64(a,uint32(w))=0-r
goto y
L:au= *_i32(a,uint32(b))
*_i32(a,uint32(b))=au+1
goto M
N:Fn13653(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
l=0
goto j
O:Fn13653(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ab=float64(1.8446744073709552e+19)
C=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),ab)),c)
if base.F64_lt(C,float64(0))!=0{goto S
}
ac=C
T:l=base.I64_trunc_sat_f64_u(ac)
goto j
S:ac=base.F64_add(C,ab)
goto T
k:aB= *(*int32)(unsafe.Add(a,_consts[2]))
if aB==0{aa=l
goto h
}
goto b
z:Fn12084(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
z=28089048
goto A
B:Fn12086(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
T=28089048
goto C
D:if q==6{goto U
}
if 3<=uint32(q){goto V
}
if q!=2{goto b
}
Fn13870(m,8192,9041323,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
U:U=0
Fn13876(m,U,8541829,U)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
V:V=0
Fn13876(m,V,8955043,V)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
goto b
}
func Fn12706(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,ad,ae,af,ag,ah,b,E,ai,p,F,G,aj,q,H,I int32
var J,ak,K,c,al,e,am,r,f,an,d,L,N,ao,s,ap int32
var aq,ar,as,at,t,au,u,av,O,aw,ax,ay,az,g,P,aA int32
var Q,aB,v,i,w,aC,R,x,S,k,l,T,aD,aE,U,y int32
var V,z,n,W,aF,aG,A,aH,aI,aJ,h,aK,aL,o,aM,aN int32
var aO,aP,aQ,X,aR,Y,aS,B,aT,Z,aU,j,aV,C,D,aW int32
var aa,aX,aY,aZ,a0 int32
var ab,a1,a2 int64
ac=m.G0
ad=m.G4
if ac-ad<65536{goto k
}
ae=m.G0
m.G0=ae-32
*_i32(a,uint32(l0))=l1
af= *_i32(a,uint32(l1)+16)
ag= *_i32(a,uint32(l0)+40)
ah= *_i32(a,uint32(l1)+12)
b=l0+ah
E= *_i32(a,uint32(l1)+8)
ai= *_i32(a,uint32(l1)+4)
p=l0+ai
F=int32(*_u8(a,uint32(p)+8))
if F==12{goto l
}
q=p
H=F
m:I=H&255
if I!=8{goto n
}
K=q
o:c= *_i32(a,uint32(K))
al= *_i32(a,uint32(c)+16)
e=af+ag
am= *_i32(a,uint32(e))
if al==am{goto p
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
c:W= *_i32(a,uint32(E))
aF= *_i32(a,uint32(c)+20)
aG= *_i32(a,uint32(aF)+36)
A=m.T0[aG].(func(*base.Module,int32,int32,int32,int32)int32)(m,c,W,5,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if A==0{goto q
}
aQ=int32(*_u8(a,uint32(A)+8))
switch aQ{case 0:goto r
default:X=A
case 15:goto s
}
t: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=X
a:aR= *_i32(a,uint32(l1)+4)
Y=l0+aR
aS=int32(*_u8(a,uint32(Y)+9))
if aS==0{goto e
}
B= *_i32(a,uint32(Y))
aT= *_i32(a,uint32(B))
Z=aT-1
*_i32(a,uint32(B))=Z
if Z!=0{goto e
}
aU= *_i32(a,uint32(l1)+12)
j=l0+aU
aV=int32(*_u8(a,uint32(j)+8))
if aV!=12{goto f
}
C= *_i32(a,uint32(j))
D= *_i32(a,uint32(C))
aW= *_i32(a,uint32(C)+4)
aa= *_i32(a,uint32(C)+8)
*_i32(a,uint32(j)+8)=aa
*_i32(a,uint32(j)+4)=aW
*_i32(a,uint32(j))=D
if aa&65280==0{goto f
}
aX= *_i32(a,uint32(D))
*_i32(a,uint32(D))=aX+1
f:Fn13802(m,B)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
e:aZ= *_i32(a,uint32(l0))
a0=m.G0
m.G0=a0+32
return aZ+28
k:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(b)+8)=1
goto a
l:G= *_i32(a,uint32(p))
aj=int32(*_u8(a,uint32(G)+8))
q=G
H=aj
goto m
n:if I!=10{goto g
}
J= *_i32(a,uint32(q))
ak=int32(*_u8(a,uint32(J)+16))
if ak!=8{goto g
}
K=J+8
goto o
p:r= *_i32(a,uint32(e)+4)
if 16<=r{goto u
}
if 0<r{goto c
}
g= *_i32(a,uint32(c)+24)
if g==0{goto c
}
P= *_i32(a,uint32(g))
if 2<=uint32(P){goto v
}
v=g
w:i= *_i32(a,uint32(E))
w= *_i32(a,uint32(v)+16)
aC= *_i32(a,uint32(v)+12)
ab= *_i64(a,uint32(i)+8)
R= *_i32(a,uint32(w+(aC|base.I32_wrap_i64(ab))<<2))
if R== -1{goto x
}
x=R+w
S= *_i32(a,uint32(x)+24)
if S==i{z=x
goto h
}
k=x
l=S
y:a1= *_i64(a,uint32(k)+16)
if a1!=ab{goto d
}
if l==0{goto d
}
T= *_i32(a,uint32(l)+16)
aD= *_i32(a,uint32(i)+16)
if T!=aD{goto d
}
aE=Fn37983(m,l+20,i+20,T)
a=m.M
if aE==0{z=k
goto h
}
d:U= *_i32(a,uint32(k)+12)
if U== -1{goto z
}
y=U+w
V= *_i32(a,uint32(y)+24)
if V!=i{k=y
l=V
goto y
}
z=y
h:n=z
i:if n==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=n
goto a
u:f=r+c
an=int32(*_u8(a,uint32(f)+8))
if an==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
d= *_i32(a,uint32(e)+8)
if d==0{goto a
}
L= *_i32(a,uint32(d)+4)
if L&7296==0{goto a
}
if L&128==0{goto A
}
B:au=int32(*_u8(a,uint32(f)+8))
if au==8{goto C
}
ax=int32(*_u8(a,uint32(d)+4))
if ax&128!=0{goto D
}
Fn12056(m,d,8411317)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
E: *_i32(a,uint32(b)+8)=15
goto a
A:N= *(*int32)(unsafe.Add(a,_consts[76]))
if N==0{goto F
}
s=N
G:ap= *_i32(a,uint32(d)+20)
if s==ap{goto H
}
aq=int32(*_u8(a,uint32(d)+5))
if aq&8==0{goto I
}
ar= *_i32(a,uint32(d)+32)
as= *_i32(a,uint32(ar)+20)
at=Fn13547(m,as,s)
a=m.M
t=at
j:if t!=0{goto a
}
goto B
F:ao=Fn12017(m)
a=m.M
s=ao
goto G
H:t=1
goto j
I:t=0
goto j
C:u= *_i32(a,uint32(f))
av= *_i32(a,uint32(f)+4)
O= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=O
*_i32(a,uint32(b)+4)=av
*_i32(a,uint32(b))=u
if O&65280==0{goto a
}
aw= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aw+1
goto a
D:Fn12054(m,d)
a=m.M
ay=m.ExcPending
if ay==0{goto E
}
b:return 0
v:aA=int32(*_u8(a,uint32(g)+4))
if aA&64==0{goto J
}
K:Q=Fn13279(m,g)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(c)+24)=Q
v=Q
goto w
J: *_i32(a,uint32(g))=P-1
goto K
x:n=0
goto i
z:n=0
goto i
q:aI= *_i32(a,uint32(c)+20)
aJ= *_i32(a,uint32(aI)+20)
h=m.T0[aJ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,W,5,e,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if b==h{goto L
}
aP= *(*int32)(unsafe.Add(a,_consts[2]))
if aP==0{X=h
goto t
}
*_i32(a,uint32(b)+8)=15
goto a
L:aL=int32(*_u8(a,uint32(h)+8))
if aL!=10{goto a
}
o= *_i32(a,uint32(h))
aM= *_i32(a,uint32(o))
if aM!=1{goto a
}
a2= *_i64(a,uint32(o)+8)
aN= *_i32(a,uint32(o)+16)
*_i32(a,uint32(h)+8)=aN
*_i64(a,uint32(h))=a2
Fn11458(m,o)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
goto a
r: *_i32(a,uint32(b)+8)=1
goto a
s: *_i32(a,uint32(b)+8)=15
goto a
}
func Fn12978(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,d,W,c,X,Y,Z,aa,ab,v,ac,ad,w,x,ae,af int32
var ag,e,ah,y,ai,z,A,aj,ak,h,p,al,B,q,C,i int32
var j,D,am,an,E,r,F,s,k,b,ao,G,H,I,ap,aq int32
var ar,J,K,L,N,O,as,at,au,av,t,aw,ax,ay,az,u int32
var P,aA,aB,aC,aD,aE,aF,aG,aH,l,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,Q,g,n,aW,aX,o,R,S int32
var T,aY,aZ,a0,a1,a2,a3,a4,a5,f int32
var U,a6 int64
V=m.G0
d=V-48
m.G0=d
*_i32(a,uint32(l0))=l1
W= *_i32(a,uint32(l1)+4)
c=Fn12035(m,0,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if c==0{goto l
}
aa= *_i32(a,uint32(l0)+40)
ab= *_i32(a,uint32(l1)+16)
v=aa+ab
ac= *_i32(a,uint32(v))
if c==ac{goto m
}
w= *_i32(a,uint32(l1)+8)
x=int32(*_u8(a,uint32(w)+8))
if x!=6{goto n
}
e= *_i32(a,uint32(w))
ah=int32(*_u8(a,uint32(c)+19))
if ah&1==0{goto f
}
y= *_i32(a,uint32(c)+216)
if y==0{goto f
}
ai= *(*int32)(unsafe.Add(a,_consts[65]))
z= *_i32(a,uint32(ai+y))
if z!=0{goto o
}
p:aj=Fn11541(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h=aj
g:p= *_i32(a,uint32(h)+16)
al= *_i32(a,uint32(h)+12)
U= *_i64(a,uint32(e)+8)
B= *_i32(a,uint32(p+(al|base.I32_wrap_i64(U))<<2))
if B== -1{goto q
}
q=B+p
C= *_i32(a,uint32(q)+24)
if C==e{s=q
goto h
}
i=q
j=C
r:a6= *_i64(a,uint32(i)+16)
if a6!=U{goto d
}
if j==0{goto d
}
D= *_i32(a,uint32(j)+16)
am= *_i32(a,uint32(e)+16)
if D!=am{goto d
}
an=Fn37983(m,j+20,e+20,D)
a=m.M
if an==0{s=i
goto h
}
d:E= *_i32(a,uint32(i)+12)
if E== -1{goto s
}
r=E+p
F= *_i32(a,uint32(r)+24)
if F!=e{i=r
j=F
goto r
}
s=r
h:k=s
i:if k==0{goto t
}
b= *_i32(a,uint32(k))
ao= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(ao)+12)
H=1
I= *_i32(a,uint32(b)+12)
if I&H!=0{goto u
}
if I&4!=0{goto v
}
aq= *_i32(a,uint32(b)+24)
ar=Fn13571(m,aq,G)
a=m.M
J=ar
w:K=J
x:if K==0{goto y
}
t= *_i32(a,uint32(c)+16)
if t&2!=0{goto z
}
u= *_i32(a,uint32(b)+12)
P=u&2048
if P==0{l=t
goto j
}
if u&16!=0{l=t
goto j
}
aA= *_i32(a,uint32(b)+24)
aB=int32(*_u8(a,uint32(aA)))
if aB==2{goto A
}
B:Fn12070(m,b,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+24)
aE=int32(*_u8(a,uint32(aD)))
if aE==2{goto C
}
D:aG= *(*int32)(unsafe.Add(a,_consts[2]))
if aG!=0{goto E
}
aH= *_i32(a,uint32(c)+16)
l=aH
j:if l&268435456==0{goto c
}
aI= *_i32(a,uint32(c)+348)
if aI==0{goto c
}
if l&4096!=0{goto c
}
aJ=int32(*_u8(a,uint32(c)))
if aJ!=2{goto c
}
aK=Fn11543(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!= -1{goto c
}
aM= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aM)+8)=0
aN= *_i32(a,uint32(l0))
f=aN
b:m.G0=d+48
return f
a:return 0
l:Y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Y)+8)=0
Z= *_i32(a,uint32(l0))
f=Z
goto b
t:a2= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+4)=e
*_i32(a,uint32(d))=a2
Fn13876(m,0,9198916,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a4)+8)=0
a5= *_i32(a,uint32(l0))
f=a5
goto b
E:a0= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a0)+8)=0
a1= *_i32(a,uint32(l0))
f=a1
goto b
e:n= *_i32(a,uint32(g))
aW= *_i32(a,uint32(g)+4)
aX= *_i32(a,uint32(l1)+12)
o=l0+aX
R= *_i32(a,uint32(g)+8)
*_i32(a,uint32(o)+8)=R
*_i32(a,uint32(o)+4)=aW
*_i32(a,uint32(o))=n
if R&65280==0{goto k
}
S= *_i32(a,uint32(n)+4)
if S&15!=8{goto F
}
T=0
G:if T==0{goto H
}
Fn13807(m,o)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
k:f=l1+28
goto b
m:ad= *_i32(a,uint32(v+4))
g=ad
goto e
n:Fn12055(m,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+af)+8)=0
ag= *_i32(a,uint32(l0))
f=ag
goto b
f:h=c+160
goto g
o:A= *_i32(a,uint32(z)+4)
if A!=0{h=A
goto g
}
goto p
q:k=0
goto i
s:k=0
goto i
u:J=H
goto w
v:ap= *_i32(a,uint32(b)+24)
K=base.B2i32(ap==G)
goto x
y:L= *_i32(a,uint32(b)+12)
if L&4!=0{goto I
}
N=9037322
J:if L&1!=0{goto K
}
O=N
L:as= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+40)=e
*_i32(a,uint32(d)+36)=as
*_i32(a,uint32(d)+32)=O
Fn13876(m,0,9198782,d+32)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+au)+8)=0
av= *_i32(a,uint32(l0))
f=av
goto b
I:N=8891405
goto J
K:O=9114399
goto L
z:aw= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+20)=e
*_i32(a,uint32(d)+16)=aw
Fn13876(m,0,8406595,d+16)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ay)+8)=0
az= *_i32(a,uint32(l0))
f=az
goto b
A: *_i32(a,uint32(b)+12)=u|16
goto B
C:aF= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aF& -17
goto D
c:aO=int32(*_u8(a,uint32(b)+8))
if aO!=11{goto M
}
aP= *_i32(a,uint32(b)+24)
aQ=Fn11542(m,b,e,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{aS= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aS)+8)=0
aT= *_i32(a,uint32(l0))
f=aT
goto b
}
M:if P!=0{g=b
goto e
}
aU= *_i32(a,uint32(l0)+40)
aV= *_i32(a,uint32(l1)+16)
Q=aU+aV
*_i32(a,uint32(Q)+4)=b
*_i32(a,uint32(Q))=c
g=b
goto e
F:T=S&128
goto G
H:aY= *_i32(a,uint32(n))
*_i32(a,uint32(n))=aY+1
goto k
}
func Fn13035(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,H,I,J,K,s,d,f,g,L,N,h,O,P,Q,b int32
var e,i,j,R,S,k,T,U,V,c,W,X,Y,l,Z,t int32
var aa,u,ab,ac,ad,ae,n,af,v,ag,w,ah,ai,aj,ak,x int32
var y,o,al,am,z,an,A,ao,ap,aq,ar,as,at,au,av,p int32
var aw,B,ax,C,ay,az,aA,aB,aC,aD,q,aE,D,aF,E,aG int32
var aH,aI,aJ,F,aK,aL,aM,G,aN int32
_=aI
r=0
H=m.G0
I=m.G4
if H-I<65536{goto j
}
J=m.G0
m.G0=J-32
*_i32(a,uint32(l0))=l1
K= *_i32(a,uint32(l1)+12)
s=l0+K
*_i32(a,uint32(s)+8)=1
d= *_i32(a,uint32(l1)+4)
f=int32(*_u8(a,uint32(l1)+25))
if f&6!=0{goto k
}
switch f-1{case 0:goto l
default:b=r
case 7:goto m
}
b:e= *_i32(a,uint32(l1)+8)
i=int32(*_u8(a,uint32(l1)+26))
if i&6!=0{goto n
}
switch i-1{case 0:goto o
default:c=r
case 7:goto p
}
c:W= *(*int32)(unsafe.Add(a,_consts[2]))
if W!=0{goto q
}
ak= *(*int32)(unsafe.Add(a,_consts[77]))
x= *_i32(a,uint32(l1)+16)
y= *_i32(a,uint32(ak+x<<2))
o= *_i32(a,uint32(y)+36)
if o&1!=0{goto r
}
z=o
s:an=int32(*_u8(a,uint32(y)))
if an==1{goto t
}
A=28094504
u:ao= *_i32(a,uint32(A))
ap= *_i32(a,uint32(z+ao<<2))
if ap!=3{goto v
}
ar= *(*int32)(unsafe.Add(a,_consts[78]))
as= *_i32(a,uint32(ar+x<<2))
m.T0[as].(func(*base.Module,int32,int32,int32))(m,s,b,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
w:au=int32(*_u8(a,uint32(l1)+25))
if au&6==0{goto g
}
av= *_i32(a,uint32(l1)+4)
p=l0+av
aw=int32(*_u8(a,uint32(p)+9))
if aw==0{goto h
}
B= *_i32(a,uint32(p))
ax= *_i32(a,uint32(B))
C=ax-1
*_i32(a,uint32(B))=C
if C!=0{goto h
}
ay= *_i32(a,uint32(p))
Fn13802(m,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=int32(*_u8(a,uint32(l1)+25))
if aA&6==0{goto g
}
h:aB= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0+aB)+8)=0
g:aC=int32(*_u8(a,uint32(l1)+26))
if aC&6==0{goto d
}
aD= *_i32(a,uint32(l1)+8)
q=l0+aD
aE=int32(*_u8(a,uint32(q)+9))
if aE==0{goto d
}
D= *_i32(a,uint32(q))
aF= *_i32(a,uint32(D))
E=aF-1
*_i32(a,uint32(D))=E
if E!=0{goto d
}
aG= *_i32(a,uint32(q))
Fn13802(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
d:aI=27830836
aJ= *(*int32)(unsafe.Add(a,_consts[79]))
F=aJ-1
*(*int32)(unsafe.Add(a,_consts[79]))=F
if F==0{goto x
}
y:aK=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if aK==1{goto z
}
i:aM= *_i32(a,uint32(l0))
G=aM+28
A:aN=m.G0
m.G0=aN+32
return G
j:base.Wasm_trap_unreachable()
for{}
k:if f==2{goto B
}
g=l0+d
L=int32(*_u8(a,uint32(g)+8))
if L!=10{b=g
goto b
}
N= *_i32(a,uint32(g))
b=N+8
goto b
B:b=l0+d
goto b
m:h=l0+d
O=int32(*_u8(a,uint32(h)+8))
switch O{case 0:goto C
default:b=h
goto b
case 10:goto D
}
l:b=d
goto b
D:Q= *_i32(a,uint32(h))
b=Q+8
goto b
C:Fn12090(m,d,l0)
a=m.M
P=m.ExcPending
if P==0{b=28089048
goto b
}
a:return 0
n:if i==2{goto E
}
j=l0+e
R=int32(*_u8(a,uint32(j)+8))
if R!=10{c=j
goto c
}
S= *_i32(a,uint32(j))
c=S+8
goto c
E:c=l0+e
goto c
p:k=l0+e
T=int32(*_u8(a,uint32(k)+8))
switch T{case 0:goto F
default:c=k
goto c
case 10:goto G
}
o:c=e
goto c
G:V= *_i32(a,uint32(k))
c=V+8
goto c
F:Fn12090(m,e,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=28089048
goto c
q:X=int32(*_u8(a,uint32(l1)+25))
if X&6==0{goto e
}
Y= *_i32(a,uint32(l1)+4)
l=l0+Y
Z=int32(*_u8(a,uint32(l)+9))
if Z==0{goto e
}
t= *_i32(a,uint32(l))
aa= *_i32(a,uint32(t))
u=aa-1
*_i32(a,uint32(t))=u
if u!=0{goto e
}
ab= *_i32(a,uint32(l))
Fn13802(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
e:ad=int32(*_u8(a,uint32(l1)+26))
if ad&6==0{goto f
}
ae= *_i32(a,uint32(l1)+8)
n=l0+ae
af=int32(*_u8(a,uint32(n)+9))
if af==0{goto f
}
v= *_i32(a,uint32(n))
ag= *_i32(a,uint32(v))
w=ag-1
*_i32(a,uint32(v))=w
if w!=0{goto f
}
ah= *_i32(a,uint32(n))
Fn13802(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f:aj= *_i32(a,uint32(l0))
G=aj
goto A
r:al= *(*int32)(unsafe.Add(a,_consts[65]))
am= *_i32(a,uint32(al+o))
z=am
goto s
t:A=28094508
goto u
v:Fn12064(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto w
x: *(*int32)(unsafe.Add(a,_consts[79]))=65536
m.Gophper.Yield(m)
a=m.M
goto y
z:Fn12099(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto i
goto i
}
func Fn14174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,ay,az,aA,b,k,l,n,aB,D,E,aC,aD,o,aE,aF int32
var aG,aH,aI,p,aJ,aK,aL,aM,F,aN,aO,i,q,d,G,H int32
var f,I,e,J,K,L,g,N,O,P,aP,aQ,aR,aS,r,Q int32
var R,s,S,T,U,V,t,W,X,Y,Z,aT,aa,ab,ac,ad int32
var ae,af,ag,h,ah,ai,aj,u,ak,al,am,aU,v,c,aV,aW int32
var w,an,ao,aX,ap,aY,x,y,aZ,aq,ar,a0,a1 int32
var a2,a3,z,A,as,a4,at,a5,au,av,B,aw,a6,ax,j int64
C=0
ay=m.G0
az=m.G4
if ay-az<65536{goto h
}
aA=m.G0
b=aA-32
m.G0=b
k= *_i32(a,uint32(l3)+4)
if uint32(k<<5)<uint32(l2){goto i
}
aM= *_i32(a,uint32(l0)+4)
if 32<aM{goto c
}
F=Fn31607(m,l0,33)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if F==0{goto c
}
if F!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:Fn14149(m,9722699)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:m.G0=b+32
return
i:l=4
k:n=l+1
if uint32(k<<(uint(l+2)%32))<uint32(l2){l=n
goto k
}
Fn14153(m,b+16,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
D=k<<(uint(n)%32)
E=l2-D
Fn14174(m,b+16,l1,E,l3)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn14174(m,l0,l1+E,D,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
o=Fn14172(m,l3,n)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
a2=int64(*_i32(a,uint32(o)))
a3=int64(*_i32(a,uint32(b)+16))
if 76695843<=a2+a3{goto b
}
if o==b+16{goto l
}
aH=Fn31618(m,b+16,o,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
p=aH
m:if p!=0{goto n
}
Fn14156(m,l0,l0,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn31597(m,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn31597(m,b)
a=m.M
aL=m.ExcPending
if aL==0{goto d
}
a:return
l:aF=Fn31622(m,b+16,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
p=aF
goto m
n:if p== -2{goto j
}
goto b
c:if l2!=0{goto o
}
c=C
p:aV= *_i32(a,uint32(l0))
if c<aV{goto q
}
r:ap=0
*_i32(a,uint32(l0)+8)=ap
*_i32(a,uint32(l0))=c
if ap<c{goto s
}
if c!=0{goto e
}
f: *_i32(a,uint32(l0)+8)=0
e:goto d
o:i=l1
q=l2
d=C
t:G= *_i32(a,uint32(l3)+4)
H=base.I32_rem_u_s(q,G)
if H!=0{goto u
}
f=G
v:I=f&3
e= *_i32(a,uint32(l3))
J=1
K=0
if 4<=uint32(f){goto w
}
T=i
U=K
V=J
x:t=T
W=U
X=V
Y=I
y:Z=e*X
aT=int32(*_u8(a,uint32(t)))
aa=aT+e*W
ab=1
ac=Y-ab
if ac!=0{t=t+ab
W=aa
X=Z
Y=ac
goto y
}
ad=aa
ae=Z
z:z=base.I64_extend_i32_u(ad)
if d<=0{j=z
goto g
}
A=base.I64_extend_i32_u(ae)
af= *_i32(a,uint32(l0)+12)
ag=0
if d!=1{goto A
}
ak=ag
aw=z
B:al=af+ak<<2
a6=int64(*_u32(a,uint32(al)))
ax=a6*A+aw
*_i32(a,uint32(al))=base.I32_wrap_i64(ax)&268435455
j=int64(uint64(ax)>>28)
g:am=q-f
if j!=0{goto C
}
v=d
D:if am!=0{i=i+f
q=am
d=v
goto t
}
c=v
goto p
u:f=H
goto v
w:L=e*e
g=i
N=K
O=J
P=f& -4
E:aP=int32(*_u8(a,uint32(g+3)))
aQ=int32(*_u8(a,uint32(g+2)))
aR=int32(*_u8(a,uint32(g+1)))
aS=int32(*_u8(a,uint32(g)))
r=aP+e*(aQ+e*(aR+e*(aS+e*N)))
Q=4
R=g+Q
s=O*(L*L)
S=P-Q
if S!=0{g=R
N=r
O=s
P=S
goto E
}
if I==0{ad=r
ae=s
goto z
}
T=R
U=r
V=s
goto x
A:h=af
ah=ag
as=z
F:a4=int64(*_u32(a,uint32(h)))
at=a4*A+as
ai=268435455
*_i32(a,uint32(h))=base.I32_wrap_i64(at)&ai
aj=h+4
a5=int64(*_u32(a,uint32(aj)))
au=28
av=a5*A+int64(uint64(at)>>(uint(au)%64))
*_i32(a,uint32(aj))=base.I32_wrap_i64(av)&ai
B=int64(uint64(av)>>(uint(au)%64))
u=ah+2
if d&2147483646!=u{h=h+8
ah=u
as=B
goto F
}
if d&1==0{j=B
goto g
}
ak=u
aw=B
goto B
C:aU= *_i32(a,uint32(l0)+12)
*_u32(a,uint32(aU+d<<2))=uint32(j)
v=d+1
goto D
q:aW= *_i32(a,uint32(l0)+12)
w=aW+c<<2
an=c
G: *_i32(a,uint32(w))=0
ao=an+1
aX= *_i32(a,uint32(l0))
if ao<aX{w=w+4
an=ao
goto G
}
goto r
s:aY= *_i32(a,uint32(l0)+12)
x=aY+c<<2-4
y=c+1
H:aZ= *_i32(a,uint32(x))
if aZ!=0{goto e
}
*_i32(a,uint32(l0))=y-2
aq=1
ar=y-aq
if aq<ar{x=x-4
y=ar
goto H
}
goto f
goto f
}
func Fn15308(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,ah,j,q,C,k,r,h,ai,s,t,D,E,e,F int32
var l,aj,ak,b,i,G,u,H,al,am,I,an,J,K,L,N int32
var v,O,w,ao,P,ap,Q,R,S,T,U,aq,ar,x,as,V int32
var at,W,X,Y,Z,aa,au,av,aw,d,ab,ax,ac,n,y,ay int32
var z,ad,o,ae,az,f,aA,af,aB,p,A,aC,ag,aD,B,aE int32
var aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP int64
_=ai
if l0==0{goto b
}
if l1==0{goto b
}
g= *_i32(a,uint32(l0)+76)
c= *_i32(a,uint32(l1))
if c==0{goto e
}
if g!=0{goto f
}
e=0
g:if uint32(g)<=uint32(e){b=e
goto a
}
F= *_i32(a,uint32(l0)+80)
if F==0{b=e
goto a
}
l=F+e*20
aj= *_i32(a,uint32(l))
if aj!=c{b=e
goto a
}
ak= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l)+16)=ak
aG= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l)+8)=aG
aH= *_i64(a,uint32(l1))
*_i64(a,uint32(l))=aH
return
b:return
a:i= *_i32(a,uint32(l0)+72)
if uint32(i)<uint32(g+1){goto h
}
d=g
i:if uint32(d)<=uint32(b){goto d
}
ab=1
if(d-b)&ab!=0{goto j
}
z=d
k:if b+ab==d{goto d
}
ad=20
o=z*ad-ad
ae=z
l:az= *_i32(a,uint32(l0)+80)
f=az+o
aA= *_i32(a,uint32(f)+16)
*_i32(a,uint32(f+36))=aA
aK= *_i64(a,uint32(f)+8)
*_i64(a,uint32(f+28))=aK
af=20
aL= *_i64(a,uint32(f))
*_i64(a,uint32(f+af))=aL
aB= *_i32(a,uint32(l0)+80)
p=aB+o
A=p-af
aM= *_i64(a,uint32(A)+8)
*_i64(a,uint32(p)+8)=aM
aC= *_i32(a,uint32(A)+16)
*_i32(a,uint32(p)+16)=aC
aN= *_i64(a,uint32(A))
*_i64(a,uint32(p))=aN
ag=ae-2
if uint32(b)<uint32(ag){o=o-40
ae=ag
goto l
}
d:aD= *_i32(a,uint32(l0)+80)
B=aD+b*20
aE= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(B)+16)=aE
aO= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(B)+8)=aO
aP= *_i64(a,uint32(l1))
*_i64(a,uint32(B))=aP
aF= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=aF+1
goto b
e:b= -1
goto a
f:ah= *_i32(a,uint32(l0)+80)
j=1
q=g
m:C=1
k=int32(uint32(q-j)>>(uint(C)%32))+j
r=k-C
h= *_i32(a,uint32(ah+r*20))
ai=base.B2i32(uint32(h)<uint32(c))
if c==h{goto n
}
if uint32(h)<uint32(c){goto o
}
s=j
p:if uint32(c)<uint32(h){goto q
}
t=q
r:if uint32(s)<=uint32(t){j=s
q=t
goto m
}
n:if uint32(h)<uint32(c){goto s
}
D=r
t:if k!=0{goto u
}
E=0
v:e=E
goto g
o:s=k+1
goto p
q:t=r
goto r
s:D=k
goto t
u:E=D
goto v
h:if i<=0{goto w
}
if 107374182<uint32(i){goto x
}
G=1
u=int32(uint32(i+G)>>(uint(G)%32))+i
y:H=0
al= *_i32(a,uint32(l0)+80)
am= *(*int32)(unsafe.Add(a,_consts[81]))
I=m.T0[am].(func(*base.Module,int32,int32)int32)(m,al,u*20)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
if I!=0{goto z
}
*_i32(a,uint32(l0)+172)= -1
J=2
*_i32(a,uint32(l0)+84)=J
*_i32(a,uint32(l0)+212)=J
K=0
*_i32(a,uint32(l0)+12)=K
L= *_i32(a,uint32(l0)+496)
if L==K{goto A
}
Y=L
Z=H
aa=500
B:au= *_i32(a,uint32(l0+aa))
Fn15147(m,Y,Z,au,1,l0+384)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
return
z: *_i32(a,uint32(l0)+72)=u
*_i32(a,uint32(l0)+80)=I
aw= *_i32(a,uint32(l0)+76)
d=aw
goto i
A:x= *_i32(a,uint32(l0))
as= *_i32(a,uint32(x)+108)
if as== -554844497{goto C
}
D:at= *_i32(a,uint32(x)+88)
W=0
X=at
E:Y=W
Z=X
aa=4
goto B
x: *_i32(a,uint32(l0)+172)= -1
N=2
*_i32(a,uint32(l0)+84)=N
*_i32(a,uint32(l0)+212)=N
v=0
*_i32(a,uint32(l0)+12)=v
O= *_i32(a,uint32(l0)+496)
if O!=0{goto F
}
w= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(w)+108)
if ao== -554844497{goto G
}
H:ap= *_i32(a,uint32(w)+88)
Q=0
R=ap
I:S=Q
T=R
U=4
J:aq= *_i32(a,uint32(l0+U))
Fn15147(m,S,T,aq,1,l0+384)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
return
w:u=4
goto y
c:return
F:S=O
T=v
U=500
goto J
G:P= *_i32(a,uint32(w)+124)
if P!=0{Q=P
R=v
goto I
}
goto H
C:V= *_i32(a,uint32(x)+124)
if V!=0{W=V
X=H
goto E
}
goto D
j:ax= *_i32(a,uint32(l0)+80)
ac=20
n=ax+d*ac
y=n-ac
ay= *_i32(a,uint32(y)+16)
*_i32(a,uint32(n)+16)=ay
aI= *_i64(a,uint32(y)+8)
*_i64(a,uint32(n)+8)=aI
aJ= *_i64(a,uint32(y))
*_i64(a,uint32(n))=aJ
z=d-1
goto k
}
func Fn16152(m*base.Module,l0 float64)int32{a:=m.M
var am,b,D,E,an,ao,ap,aq,ar,as,at,au,av,F,G,H int32
var aw,ax,o,I,k,J,p,K,q,g,ay,az,r,aA,h,aB int32
var L,N,s,t,O,P,Q,aC,aD,i,aE,R,u,S,T,U int32
var aF,V,W,X,l,Y,Z,v,w,aa,ab,aG,ac,aH,x,aI int32
var aJ,aK,j int32
var c,ad,ae,e,y,z,af,ag,ah,A,B,f,ai,aj,n float64
var aL,d,ak,al,C int64
_=aw
am=m.G0
b=am-192
m.G0=b
if base.F64_gt(l0,float64(0))!=0{goto k
}
D= -1
l:c=base.F64_abs(l0)
if base.F64_eq(c,math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto m
}
E=0
n:switch E+1{case 0:goto o
default:case 2:goto p
}
if base.F64_ne(l0,l0)!=0{goto q
}
if base.F64_eq(l0,float64(0))!=0{goto r
}
if base.F64_gt(l0,float64(0))==0{goto h
}
if base.F64_ne(c,math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto h
}
av=int32(*(*uint8)(unsafe.Add(a,_consts[82])))
*_u8(a,uint32(b)+56)=uint8(av)
aL= *(*int64)(unsafe.Add(a,_consts[83]))
*_i64(a,uint32(b)+48)=aL
b:aI=0
*_u8(a,uint32(b)+147)=uint8(aI)
aJ=Fn15578(m,b+48)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j=aJ
c:m.G0=b+192
return j
o:ap=Fn15578(m,8397115)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
j=ap
goto c
p:an=Fn15578(m,8397116)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
j=an
goto c
k:D=1
goto l
m:E=D
goto n
a:return 0
q:ar=Fn15578(m,9242706)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
j=ar
goto c
r:at=Fn15578(m,9436744)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
j=at
goto c
h:if base.F64_gt(l0,float64(-2.147483648e+09))==0{goto d
}
if base.F64_lt(l0,float64(2.147483647e+09))==0{goto d
}
if base.F64_ne(l0,base.F64_trunc(l0))!=0{goto d
}
F=base.I32_trunc_sat_f64_s(l0)
if F==0{goto s
}
*_i32(a,uint32(b))=F
aw=Fn37958(m,b+160,29,9106399,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
o=b+48
I=int32(*_u8(a,uint32(b)+160))
if I==0{q=o
g=o
goto i
}
k=0
J=I
t: *_u8(a,uint32(b+48+k))=uint8(J)
p=k+1
K=int32(*_u8(a,uint32(k+(b+160|1))))
if K==0{goto u
}
if p<99{k=p
J=K
goto t
}
u:q=o
g=b+48+p
i:if g-q<=98{goto v
}
az=0
*_u8(a,uint32(g-1))=uint8(az)
goto b
d:if base.F64_lt(c,float64(1e-05))|base.F64_gt(c,float64(1e+09))!=0{goto w
}
*_f64(a,uint32(b)+40)=l0
d=base.I64_reinterpret_f64(c)
if d<=4503599627370495{goto x
}
if 9218868437227405311<uint64(d){aj=c
goto j
}
N= -1023
ak=int64(uint64(d)>>32)
if ak!=1072693248{goto y
}
if base.I32_wrap_i64(d)!=0{C=d
s=N
t=1072693248
goto e
}
n=float64(0)
f:P=base.I32_trunc_sat_f64_s(n)
if 0<P{goto z
}
Q=15
A: *_i32(a,uint32(b)+32)=Q-P
aC=Fn37958(m,b+160,28,8869203,b+32)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
i=aC
g:aE=int32(*_u8(a,uint32(b)+160))
if aE==32{goto B
}
V=i
C:W=b+160+V
X=W
D:l=X-1
Y=int32(*_u8(a,uint32(l)))
if Y==48{X=l
goto D
}
if Y!=46{goto E
}
Z=l
F:v=Z
w=W
G:aa=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(v))=uint8(aa)
ab=1
if aa!=0{v=v+ab
w=w+ab
goto G
}
aG=Fn37997(m,b+160)
a=m.M
ac=aG+1
if 100<=ac{goto H
}
x=ac
I:if x==0{goto b
}
base.MemoryCopy(m,b+48,b+160,x)
goto b
s:G=48
*_u8(a,uint32(b)+48)=uint8(G)
H=b+G
q=H
g=H|1
goto i
v:ay=0
*_u8(a,uint32(g))=uint8(ay)
goto b
w: *_f64(a,uint32(b)+24)=l0
*_i64(a,uint32(b)+16)=60129542165
r=Fn37958(m,b+160,28,8996470,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if r<=0{i=r
goto g
}
h=r
J:aB=int32(*_u8(a,uint32(b+160+h)))
if aB==101{i=h
goto g
}
L=1
if L<h{h=h-L
goto J
}
i=0
goto g
j:n=aj
goto f
e:O=t+614242
ad=base.F64_convert_i32_s(int32(uint32(O)>>20)+s)
ae=base.F64_mul(ad,float64(0.30102999566361177))
e=base.F64_add(base.F64_reinterpret_i64(C&4294967295|base.I64_extend_i32_u(O&1048575+1072079006)<<32),float64(-1))
y=base.F64_mul(e,base.F64_mul(e,float64(0.5)))
z=base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(e,y))& -4294967296)
af=float64(0.4342944818781689)
ag=base.F64_mul(z,af)
ah=base.F64_add(ae,ag)
A=base.F64_div(e,base.F64_add(e,float64(2)))
B=base.F64_mul(A,A)
f=base.F64_mul(B,B)
ai=base.F64_add(base.F64_mul(A,base.F64_add(y,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,float64(0.15313837699209373)),float64(0.22222198432149784))),float64(0.3999999999940942))),base.F64_mul(B,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,base.F64_add(base.F64_mul(f,float64(0.14798198605116586)),float64(0.1818357216161805))),float64(0.2857142874366239))),float64(0.6666666666666735)))))),base.F64_sub(base.F64_sub(e,z),y))
aj=base.F64_add(ah,base.F64_add(base.F64_add(ag,base.F64_sub(ae,ah)),base.F64_add(base.F64_mul(ai,af),base.F64_add(base.F64_mul(ad,float64(3.694239077158931e-13)),base.F64_mul(base.F64_add(ai,z),float64(2.5082946711645275e-11))))))
goto j
K:al=base.I64_reinterpret_f64(base.F64_mul(c,float64(1.8014398509481984e+16)))
C=al
s= -1077
t=base.I32_wrap_i64(int64(uint64(al)>>32))
goto e
x:if base.F64_eq(c,float64(0))!=0{goto L
}
if 0<=d{goto K
}
n=base.F64_div(base.F64_sub(c,c),float64(0))
goto f
L:n=math.Float64frombits(uint64(0xfff0000000000000))
goto f
y:C=d
s=N
t=base.I32_wrap_i64(ak)
goto e
z:Q=14
goto A
B:R=i
M:u=b+160
N:S=u+1
T=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(u))=uint8(T)
if T!=0{u=S
goto N
}
U=R-1
aF=int32(*_u8(a,uint32(b)+160))
if aF==32{R=U
goto M
}
V=U
goto C
E:Z=l+1
goto F
H:aH=0
*_u8(a,uint32(b)+258)=uint8(aH)
x=99
goto I
}
func Fn18219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var l,at,bI,bJ,bK,bL,au,bM,q,bN,bO,bP,bQ,bR,bS,bT int32
var bU,bV,bW,bX,bY,bZ,av,b0,b1,b2,b3,aw,b4,c,b5,d int32
var b6,ax,b7,b,n,B,C,D,b8,ay,b9,E,r,az,aA,aB int32
var F,aC,aD,G,H,aE,aF,I,J,aG,K,L,aH,N,O,aI int32
var aJ,aK,aL,aM,aN,aO,aP,ca,P,aQ,aR,Q,aS,R,S,aT int32
var T,U,aU,V,W,aV,aW,g,cb,cc,h,cd,ce,cf,cg,X int32
var aX,ch,ci,cj,ck,cl,cm,Y,cn,f,co,s,Z,cp,t,aY int32
var aa,aZ,a0,u,ab,a1,cq,v,a2,cr,w,ac,a3,a4,a5,cs int32
var x,o,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,ad int32
var a6,cG,cH,cI,ae,af,cJ,a7,cK,i,e,a8,cL,a9,cM,ba int32
var cN,bb,cO,bc,cP,bd,be,p,j,bf,cQ,bg,bh,cR,bi,ag int32
var cS,bj,bk,bl,cT,bm,ah,bn,bo,ai,cU,bp,bq,br,cV,bs int32
var bt,bu,cW,bv,cX,cY,cZ,c0,c1,c2,c3,bw,k,c4,c5,aj int32
var c6,c7,c8,c9,da,db,dc,dd,bx,by,de,bz,ak,df,y,bA int32
var z,al,am,bB,bC,dg,dh,an,ao,ap,bD,di,dj,aq,dk,dl int32
var bE,bF,ar,A,dm,dn,bG,do,dp,dq,as,bH,dr,ds,dt int32
l=0
at= *_i32(a,uint32(l0)+8)
if at==l{goto g
}
bI= *_i32(a,uint32(l0)+12)
if bI==0{goto g
}
bJ= *_i32(a,uint32(l0)+16)
if bJ!=0{goto p
}
g:Fn17928(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17929(m,9127238,230,8687105)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
au=0
Fn17930(m,10,101,au,au)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
return 0
p:q= *_i32(a,uint32(l3))
bN= *_i32(a,uint32(at)+4)
if bN==0{goto c
}
bO= *_i32(a,uint32(l0)+12)
bP= *_i32(a,uint32(bO)+4)
if bP==0{goto c
}
bQ= *_i32(a,uint32(l0)+16)
bR= *_i32(a,uint32(bQ)+4)
if bR==0{goto c
}
bS= *_i32(a,uint32(l0)+8)
bT= *_i32(a,uint32(bS)+12)
if bT!=0{goto c
}
bU= *_i32(a,uint32(l0)+12)
bV= *_i32(a,uint32(bU)+12)
if bV!=0{goto c
}
bW= *_i32(a,uint32(l0)+16)
bX= *_i32(a,uint32(bW)+12)
if base.B2i32(bX!=0)==0{goto q
}
c:Fn17928(m)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
Fn17929(m,9127238,241,8687105)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
av=0
Fn17930(m,10,112,av,av)
a=m.M
b0=m.ExcPending
if b0==0{return 0
}
a:return 0
q:b1= *_i32(a,uint32(l0)+68)
if b1==0{goto r
}
c=Fn17308(m)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
d=Fn17308(m)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if c==0{A=l
goto e
}
if d==0{A=l
goto e
}
if l1==0{goto s
}
b=l1
t:n= *_i32(a,uint32(l0)+12)
B=0
C= *_i32(a,uint32(n)+4)
D=C-1
b8=int32(*_u8(a,uint32(n)+16))
if b8&4!=0{goto u
}
if C==0{goto v
}
ca= *_i32(a,uint32(n))
P= *_i32(a,uint32(ca+D<<2))
aQ=0
aR=16
Q=int32(uint32(P)>>(uint(aR)%32))
if Q!=0{goto w
}
aS=aQ
x:if Q!=0{goto y
}
R=P
z:S=int32(uint32(R)>>8)
if S!=0{goto A
}
aT=0
B:if S!=0{goto C
}
T=R
D:U=int32(uint32(T)>>4)
if U!=0{goto E
}
aU=0
F:if U!=0{goto G
}
V=T
H:W=int32(uint32(V)>>2)
if W!=0{goto I
}
aV=0
J:if W!=0{goto K
}
aW=V
L:g=D<<5|base.B2i32(P!=aQ)|aS|aT|aU|aV+base.B2i32(1<uint32(aW))
h:cb= *_i32(a,uint32(l0)+12)
cc= *_i32(a,uint32(cb)+4)
if g<128{goto b
}
h=cc+2
cd=Fn17313(m,c,h)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto b
}
cf=Fn17313(m,d,h)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf==0{goto b
}
M:X= *_i32(a,uint32(l0)+12)
if l4!=0{goto N
}
cl=Fn17650(m,c,X,b)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
if cl==0{goto b
}
i:Y=0
cn=m.G0
f=cn-16
co= *_i32(a,uint32(c)+12)
if co!=0{o=Y
goto d
}
s= *_i32(a,uint32(c)+4)
if s==0{o=Y
goto d
}
Z= *_i32(a,uint32(c))
cp= *_i32(a,uint32(Z))
if cp==Y{goto O
}
t=0
P: *_i32(a,uint32(f)+12)=t
*_i32(a,uint32(f)+12)=t^ -1
aY=1
aa=t&aY
if s<2{o=aa
goto d
}
if s!=2{goto Q
}
a4=aa
a5=aY
R:cs= *_i32(a,uint32(Z+a5<<2))
if cs!=0{goto S
}
x= -1
T: *_i32(a,uint32(f)+12)=x
*_i32(a,uint32(f)+12)=x^ -1
o=x&a4
d:if o!=0{goto M
}
ct= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=ct|4
cu= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=cu|4
cv=int32(*_u8(a,uint32(l0)+72))
if cv&1!=0{goto U
}
V:cA= *_i32(a,uint32(l0)+12)
cB=Fn17348(m,d,c,cA)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB==0{goto b
}
cD= *_i32(a,uint32(l0)+12)
cE=Fn17348(m,c,d,cD)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
if cE==0{goto b
}
ad=0
if g<ad{ae=ad
goto j
}
a6=int32(uint32(g)>>5)
cG= *_i32(a,uint32(d)+4)
if cG<=a6{ae=ad
goto j
}
cH= *_i32(a,uint32(d))
cI= *_i32(a,uint32(cH+a6<<2))
ae=int32(uint32(cI)>>(uint(g)%32))&1
j:af=0
cJ= *_i32(a,uint32(d)+4)
a7= *_i32(a,uint32(c)+4)
cK=m.G0
i=cK-16
if ae!=0{goto W
}
e=af
X: *_i32(a,uint32(i)+12)=e
a8=e&(a7^cJ)
*_i32(a,uint32(c)+4)=a7^a8
cL= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=cL^a8
a9= *_i32(a,uint32(c)+12)
cM= *_i32(a,uint32(d)+12)
*_i32(a,uint32(i)+12)=e
ba=e&(a9^cM)
*_i32(a,uint32(c)+12)=a9^ba
cN= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=cN^ba
bb= *_i32(a,uint32(c)+16)
cO= *_i32(a,uint32(d)+16)
*_i32(a,uint32(i)+12)=e
bc=e&(bb^cO)&4
*_i32(a,uint32(c)+16)=bb^bc
cP= *_i32(a,uint32(d)+16)
*_i32(a,uint32(d)+16)=cP^bc
if h<=0{goto k
}
bd= *_i32(a,uint32(d))
be= *_i32(a,uint32(c))
if h!=1{goto Y
}
bn=af
Z:bo=bn<<2
ai=bd+bo
cU= *_i32(a,uint32(ai))
bp=bo+be
bq= *_i32(a,uint32(bp))
*_i32(a,uint32(i)+12)=e
br=e&(bq^cU)
*_i32(a,uint32(bp))=bq^br
cV= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=cV^br
k:bs= *_i32(a,uint32(l0)+76)
bt= *_i32(a,uint32(l0)+8)
bu= *_i32(a,uint32(l0)+16)
cW= *_i32(a,uint32(l0)+92)
bv= *_i32(a,uint32(cW)+20)
if bv!=0{goto aa
}
cZ=Fn17299(m,q,bu,c,bt,b,bs)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
if cZ==0{goto b
}
ab:c1= *_i32(a,uint32(l0)+12)
c2=Fn17297(m,0,q,q,c1,b)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
if c2==0{goto b
}
bw= *_i32(a,uint32(l0)+12)
k=Fn17308(m)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if k==0{ar=0
goto ac
}
Fn17286(m,b)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
aj=Fn17288(m,b)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if aj==0{goto f
}
c7=Fn17316(m,k,2)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if c7==0{goto f
}
c9=Fn17351(m,aj,bw,k)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
if c9==0{goto f
}
db=Fn17299(m,k,c,aj,bw,b,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db!=0{bx=k
goto ad
}
f:Fn17307(m,k)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
bx=0
ad:if b!=0{goto ae
}
l:ar=bx
ac:if ar!=0{goto af
}
b:A=b
e:Fn17928(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn17929(m,9127238,347,8687105)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
bG=0
Fn17930(m,10,524291,bG,bG)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
as=A
bH=l
ag:if l1!=as{goto ah
}
m:Fn17305(m,c)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn17305(m,d)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
return bH
r:Fn17928(m)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
Fn17929(m,9127238,245,8687105)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
aw=0
Fn17930(m,10,111,aw,aw)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
return 0
af:dp= *_i32(a,uint32(l2))
Fn17305(m,dp)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
*_i32(a,uint32(l2))=ar
as=b
bH=1
goto ag
s:ax=Fn17281(m,0)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
if ax==0{A=l
goto e
}
b=ax
goto t
u:ay= *_i32(a,uint32(n)+8)
if 0<ay{goto ai
}
aO=B
aj:if C!=0{goto ak
}
aP=0
al:g=aP
goto h
ai:b9= *_i32(a,uint32(n))
E=b9
r=D
az=B
aA=ay
aB=B
am:if r!=0{goto an
}
F= -1
ao:aC=0
aD=16
G= *_i32(a,uint32(E))
H=int32(uint32(G)>>(uint(aD)%32))
if H!=0{goto ap
}
aE=aC
aq:aF=0
if H!=0{goto ar
}
I=G
as:J=int32(uint32(I)>>8)
if J!=0{goto at
}
aG=aF
au:if J!=0{goto av
}
K=I
aw:L=int32(uint32(K)>>4)
if L!=0{goto ax
}
aH=0
ay:if L!=0{goto az
}
N=K
aA:O=int32(uint32(N)>>2)
if O!=0{goto aB
}
aI=0
aC:if O!=0{goto aD
}
aJ=N
aE:if r!=0{goto aF
}
aK=aE|base.B2i32(G!=aF)|aG|aH|aI+base.B2i32(1<uint32(aJ))
aG:aL=(F^-1)&32+az+aK
aM=1
aN=aA-aM
if aN!=0{E=E+4
r=r-aM
az=aL
aA=aN
aB=F
goto am
}
aO=aL
goto aj
an:F=aB
goto ao
ap:aE=aD
goto aq
ar:I=H
goto as
at:aG=8
goto au
av:K=J
goto aw
ax:aH=4
goto ay
az:N=L
goto aA
aB:aI=2
goto aC
aD:aJ=O
goto aE
aF:aK=aC
goto aG
ak:aP=aO
goto al
v:g=0
goto h
w:aS=aR
goto x
y:R=Q
goto z
A:aT=8
goto B
C:T=S
goto D
E:aU=4
goto F
G:V=U
goto H
I:aV=2
goto J
K:aW=W
goto L
N:aX= *_i32(a,uint32(l0)+68)
if base.B2i32(l6!=1)==0{goto aH
}
cj=Fn17651(m,c,X,aX,l4,l5,b)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
if cj!=0{goto i
}
goto b
aH:ch=Fn18780(m,c,X,aX,l4,l5,l7,l8,l9)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch!=0{goto i
}
goto b
O:t= -1
goto P
Q:aZ=1
a0=s-aZ
u=Z+8
ab=0
a1=aa
aI:cq= *_i32(a,uint32(u-4))
if cq!=0{goto aJ
}
v= -1
aK: *_i32(a,uint32(f)+12)=v
a2= -1
*_i32(a,uint32(f)+12)=v^a2
cr= *_i32(a,uint32(u))
if cr!=0{goto aL
}
w=a2
aM: *_i32(a,uint32(f)+12)=w
*_i32(a,uint32(f)+12)=w^ -1
ac=w&(a1&v)
a3=ab+2
if a0&-2!=a3{u=u+8
ab=a3
a1=ac
goto aI
}
if a0&aZ==0{o=ac
goto d
}
a4=ac
a5=ab+3
goto R
aJ:v=0
goto aK
aL:w=0
goto aM
S:x=0
goto T
U:cw= *_i32(a,uint32(l0)+96)
cx= *_i32(a,uint32(l0)+8)
cy=Fn17376(m,l0+76,cw,cx,b)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy==0{goto b
}
goto V
W:e= -1
goto X
Y:p=be
j=bd
bf=af
aN:cQ= *_i32(a,uint32(j))
bg= *_i32(a,uint32(p))
*_i32(a,uint32(i)+12)=e
bh=e&(bg^cQ)
*_i32(a,uint32(p))=bg^bh
cR= *_i32(a,uint32(j))
*_i32(a,uint32(j))=cR^bh
bi=4
ag=j+bi
cS= *_i32(a,uint32(ag))
bj=p+bi
bk= *_i32(a,uint32(bj))
*_i32(a,uint32(i)+12)=e
bl=e&(bk^cS)
*_i32(a,uint32(bj))=bk^bl
cT= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=cT^bl
bm=8
ah=bf+2
if h&2147483646!=ah{p=p+bm
j=j+bm
bf=ah
goto aN
}
if h&1==0{goto k
}
bn=ah
goto Z
aa:cX=m.T0[bv].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,q,bu,c,bt,b,bs)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
if cX!=0{goto ab
}
goto b
ae:by= *_i32(a,uint32(b)+36)
if by!=0{goto aO
}
de= *_i32(a,uint32(b)+24)
bz=de-1
*_i32(a,uint32(b)+24)=bz
ak= *_i32(a,uint32(b)+32)
df= *_i32(a,uint32(b)+20)
y= *_i32(a,uint32(df+bz<<2))
if uint32(ak)<=uint32(y){goto n
}
bA= *_i32(a,uint32(b)+12)
z=ak-y
*_i32(a,uint32(b)+12)=bA-z
al=1
am=(bA-al)&15
if z&al==0{an=z
ao=am
goto o
}
bB=1
bC=z-bB
if am!=0{an=bC
ao=am-bB
goto o
}
dg= *_i32(a,uint32(b)+4)
dh= *_i32(a,uint32(dg)+320)
*_i32(a,uint32(b)+4)=dh
an=bC
ao=15
o:if ak==y+al{goto n
}
ap=ao
bD=an
aP:if ap==0{goto aQ
}
aq=ap-1
aR:if aq!=0{goto aS
}
dk= *_i32(a,uint32(b)+4)
dl= *_i32(a,uint32(dk)+320)
*_i32(a,uint32(b)+4)=dl
bE=15
aT:bF=bD-2
if bF!=0{ap=bE
bD=bF
goto aP
}
n: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=y
goto l
aO: *_i32(a,uint32(b)+36)=by-1
goto l
aQ:di= *_i32(a,uint32(b)+4)
dj= *_i32(a,uint32(di)+320)
*_i32(a,uint32(b)+4)=dj
aq=15
goto aR
aS:bE=aq-1
goto aT
ah:Fn17285(m,as)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto m
goto m
}
func Fn19614(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,x,b,c,y,z,A,B,C,h,D,E,F,G,l,H int32
var I,J,K,L,N,i,n,O,P,o,Q,R,p,S,T,U int32
var V,W,X,Y,Z,j,q,aa,ab,r,ac,ad,s,t,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,d,g int32
var u,v,au,av,aw,ax,k,w,ay,az,aA,aB,aC,aD,e int32
_,_,_,_,_,_,_,_=A,F,J,W,aw,ay,aA,aC
f=0
x=m.G0
b=x-96
m.G0=b
c= *_i32(a,uint32(l3))
if c<f{e=f
goto c
}
switch l1-1{case 0:goto h
case 1:goto i
default:}
if c==0{goto f
}
y= *_i32(a,uint32(l3)+8)
z=int32(*_u8(a,uint32(y)))
*_i32(a,uint32(b)+36)=z
*_i32(a,uint32(b)+32)=9844351
A=Fn17237(m,l0,8432521,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(l3))
if C<2{goto f
}
h=1
j:D= *_i32(a,uint32(l3)+8)
E=int32(*_u8(a,uint32(D+h)))
*_i32(a,uint32(b)+20)=E
*_i32(a,uint32(b)+16)=9362624
F=Fn17237(m,l0,8432521,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=h+1
H= *_i32(a,uint32(l3))
if l<H{h=l
goto j
}
f:I= *_i32(a,uint32(l3)+12)
*_i32(a,uint32(b))=I&7
J=Fn17237(m,l0,9160673,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g:e=1
c:m.G0=b+96
return e
i:if 16<uint32(c){e=f
goto c
}
if c==0{goto d
}
if c!=0{goto k
}
l:Z= *_i32(a,uint32(l3)+12)
j=Z&7
if j==0{goto d
}
if l2==0{goto m
}
r=b+c+79
ac=int32(*_u8(a,uint32(r)))
ad=ac|int32(base.Ui32(int32(255))>>(uint(8-j)%32))
*_u8(a,uint32(r))=uint8(ad)
d:s=16
t=s-c
if t!=0{goto n
}
o:ae=int32(*_u8(a,uint32(b)+95))
af=int32(*_u8(a,uint32(b)+94))
if ae|af!=0{d=s
goto b
}
ag=int32(*_u8(a,uint32(b)+93))
ah=int32(*_u8(a,uint32(b)+92))
if ag|ah!=0{goto p
}
ai=int32(*_u8(a,uint32(b)+91))
aj=int32(*_u8(a,uint32(b)+90))
if ai|aj!=0{goto q
}
ak=int32(*_u8(a,uint32(b)+89))
al=int32(*_u8(a,uint32(b)+88))
if ak|al!=0{goto r
}
am=int32(*_u8(a,uint32(b)+87))
an=int32(*_u8(a,uint32(b)+86))
if am|an!=0{goto s
}
ao=int32(*_u8(a,uint32(b)+85))
ap=int32(*_u8(a,uint32(b)+84))
if ao|ap!=0{goto t
}
aq=int32(*_u8(a,uint32(b)+83))
ar=int32(*_u8(a,uint32(b)+82))
if aq|ar!=0{goto u
}
as=int32(*_u8(a,uint32(b)+81))
at=int32(*_u8(a,uint32(b)+80))
if as|at==0{goto v
}
d=2
b:g=0
w:if uint32(g)<14{goto x
}
u=9844351
y: *_i32(a,uint32(b)+68)=u
v=b+80+g
au=int32(*_u8(a,uint32(v)))
av=int32(*_u8(a,uint32(v+1)))
*_i32(a,uint32(b)+64)=au<<8|av
aw=Fn17237(m,l0,8605396,b- -64)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
k=g+2
if uint32(k)<uint32(d){g=k
goto w
}
w=1
if 13<uint32(k-2){e=w
goto c
}
ay=Fn17213(m,l0,9362624)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e=w
goto c
h:if 4<uint32(c){e=f
goto c
}
if c==0{goto e
}
if c!=0{goto z
}
A:N= *_i32(a,uint32(l3)+12)
i=N&7
if i==0{goto e
}
if l2==0{goto B
}
o=b+c+79
Q=int32(*_u8(a,uint32(o)))
R=Q|int32(base.Ui32(int32(255))>>(uint(8-i)%32))
*_u8(a,uint32(o))=uint8(R)
e:p=4-c
if p!=0{goto C
}
D:S=int32(*_u8(a,uint32(b)+80))
*_i32(a,uint32(b)+48)=S
T=int32(*_u8(a,uint32(b)+81))
*_i32(a,uint32(b)+52)=T
U=int32(*_u8(a,uint32(b)+82))
*_i32(a,uint32(b)+56)=U
V=int32(*_u8(a,uint32(b)+83))
*_i32(a,uint32(b)+60)=V
W=Fn17237(m,l0,9095146,b+48)
a=m.M
X=m.ExcPending
if X==0{goto g
}
a:return 0
z:L= *_i32(a,uint32(l3)+8)
base.MemoryCopy(m,b+80,L,c)
goto A
B:n=b+c+79
O=int32(*_u8(a,uint32(n)))
P=O&(int32(-1)<<(uint(i)%32))
*_u8(a,uint32(n))=uint8(P)
goto e
C:base.MemoryFill(m,b+80+c,l2,p)
goto D
k:Y= *_i32(a,uint32(l3)+8)
base.MemoryCopy(m,b+80,Y,c)
goto l
m:q=b+c+79
aa=int32(*_u8(a,uint32(q)))
ab=aa&(int32(-1)<<(uint(j)%32))
*_u8(a,uint32(q))=uint8(ab)
goto d
n:base.MemoryFill(m,b+80+c,l2,t)
goto o
v:aA=Fn17213(m,l0,9362624)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn17213(m,l0,9362624)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto g
p:d=14
goto b
q:d=12
goto b
r:d=10
goto b
s:d=8
goto b
t:d=6
goto b
u:d=4
goto b
x:u=9362624
goto y
}
func Fn19697(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,C,b,d,D,E,p,g,i,F,G,H,c,n,I,J int32
var K,L,q,N,O,P,Q,R,e,S,f,T,r,U,j,V int32
var W,X,k,Y,Z,aa,ab,ac,s,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,t,ao,u,o,ap,aq,v,ar,as,at,w,au int32
var av,x,aw,l,ax,ay,az,y,aA,aB,z,aC,aD,aE,aF,A int32
var aG,aH,aI,B,aJ int32
h=0
C=m.G0
b=C-112
m.G0=b
*_i32(a,uint32(b)+108)=h
*_i32(a,uint32(b)+104)=h
*_i32(a,uint32(b)+100)=h
d=Fn19790(m,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if d==0{goto g
}
E= *_i32(a,uint32(d))
p=E
h:if 0<p{goto i
}
j:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9128674,291,8817967)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
v=0
Fn17930(m,34,154,v,v)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
b:aC= *_i32(a,uint32(b)+108)
Fn17014(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+104)
Fn17052(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
A=0
*_i32(a,uint32(b)+104)=A
aG= *_i32(a,uint32(b)+100)
Fn17052(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn19701(m,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
B=A
k:Fn19451(m,d,11122)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
m.G0=b+112
return B
l:as=Fn19065(m,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
w= *_i32(a,uint32(b)+100)
if as&-3!=665{goto e
}
if w==0{goto e
}
Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9128674,297,8817967)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
x=0
Fn17930(m,34,159,x,x)
a=m.M
aw=m.ExcPending
if aw==0{goto b
}
a:return 0
g:p= -1
goto h
i:g=h
m:i=0
if d==i{c=i
goto c
}
if g<0{c=i
goto c
}
F= *_i32(a,uint32(d))
if F<=g{c=i
goto c
}
G= *_i32(a,uint32(d)+4)
H= *_i32(a,uint32(G+g<<2))
c=H
c:n= *_i32(a,uint32(c)+4)
if n!=0{goto n
}
o:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9128674,259,8817967)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
q=0
Fn17930(m,34,153,q,q)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c))
P= *_i32(a,uint32(c)+4)
Q= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b+20))=Q
*_i32(a,uint32(b+16))=9361622
*_i32(a,uint32(b)+12)=P
*_i32(a,uint32(b)+8)=9361842
*_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b))=9361290
Fn17926(m,6,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
p:o= *_i32(a,uint32(b)+108)
if o!=0{goto l
}
goto j
f:t=g+1
if d==0{goto q
}
ao= *_i32(a,uint32(d))
u=ao
r:if t<u{g=t
goto m
}
goto p
s:ai=Fn19698(m,c,b+108,b+104,b+100)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto f
}
ak= *_i32(a,uint32(c))
al= *_i32(a,uint32(c)+4)
am= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b+84))=am
*_i32(a,uint32(b+80))=9361622
*_i32(a,uint32(b)+76)=al
*_i32(a,uint32(b)+72)=9361842
*_i32(a,uint32(b)+68)=ak
*_i32(a,uint32(b)+64)=9361290
Fn17926(m,6,b- -64)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
t:e=Fn19531(m,l1,n+1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if e!=0{goto u
}
Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9128674,269,8817967)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
s=0
Fn17930(m,34,135,s,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(c)+4)
ag= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b+52))=ag
*_i32(a,uint32(b+48))=9361622
*_i32(a,uint32(b)+44)=af
*_i32(a,uint32(b)+40)=9361842
*_i32(a,uint32(b)+36)=ae
*_i32(a,uint32(b)+32)=9361290
Fn17926(m,6,b+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
n:I=int32(*_u8(a,uint32(n)))
if I==64{goto t
}
J= *_i32(a,uint32(c)+8)
if J!=0{goto s
}
goto o
u:f=0
v:if e==0{goto w
}
T= *_i32(a,uint32(e))
r=T
x:if r<=f{goto y
}
j=0
if e==j{k=j
goto d
}
if f<0{k=j
goto d
}
V= *_i32(a,uint32(e))
if V<=f{k=j
goto d
}
W= *_i32(a,uint32(e)+4)
X= *_i32(a,uint32(W+f<<2))
k=X
d:Y=Fn19698(m,k,b+108,b+104,b+100)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{f=f+1
goto v
}
Fn19532(m,l1,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
w:r= -1
goto x
y:Fn19532(m,l1,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto f
q:u= -1
goto r
e:l=Fn17099(m,24356936)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if l!=0{aB= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l))=aB
z= *_i32(a,uint32(l)+4)
*_i32(a,uint32(z)+4)=w
*_i32(a,uint32(z))=o
*_i32(a,uint32(b)+104)=0
B=l
goto k
}
Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9128674,303,8817967)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
y=0
Fn17930(m,34,524301,y,y)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
goto b
}
func Fn21774(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,aN,aO,aP,o,aQ,b,aR,S,aS,aT,aU,aV,aW,c,aX int32
var d,T,aY,aZ,U,a0,a1,a2,V,W,X,Y,a3,a4,a5,Z int32
var aa,a6,p,ab,ac,a7,a8,a9,ba,s,bb,bc,bd,be,bf,bg int32
var bh,bi,j,bj,ad,bk,bl,bm,q,bn,ae,af,bo,e,bp,ag int32
var ah,bq,br,n,t,u,v,bs,ai,bt,w,r,aj,ak,al,x int32
var am,an,y,z,ao,ap,A,B,aq,C,D,ar,E,F,as,at int32
var au,av,aw,ax,ay,az,bu,G,aA,aB,H,aC,I,J,aD,K int32
var L,aE,N,O,aF,aG,P,bv,bw,aH,aI,bx,k,g,by,bz int32
var bA,bB,bC,bD,bE,bF,aJ,bG,h,i,l,bH,bI,bJ,bK,bL int32
var aK,f,bM,aL,aM,bN,Q int32
var bO,bP int64
R=0
aN=m.G0
aO=m.G4
if aN-aO<65536{goto k
}
aP=m.G0
o=aP-16
m.G0=o
if l0==0{Q=R
goto e
}
aQ= *_i32(a,uint32(l0))
b=Fn18225(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if b==0{Q=R
goto e
}
S= *_i32(a,uint32(l0)+32)
if S==2{goto l
}
if uint32(S)<3{goto f
}
Fn17928(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn17929(m,9122092,648,8765036)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(o))=aV
Fn17930(m,57,786691,9100148,o)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f=0
b:Fn18226(m,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aL=f
aM=0
m:Fn17345(m,aL)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
Q=aM
e:m.G0=o+16
return Q
k:base.Wasm_trap_unreachable()
for{}
a:return 0
f: *_i32(a,uint32(l0)+56)=l2
*_i32(a,uint32(l0)+52)=l1
c=Fn17344(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if c!=0{goto n
}
o:d=b+8
T= *_i32(a,uint32(l0)+4)
if T!=0{goto p
}
q:U= *_i32(a,uint32(l0)+20)
if U!=0{goto r
}
s:V= *_i32(a,uint32(l0)+28)
if V!= -1{goto t
}
X= *_i32(a,uint32(l0)+40)
if X==0{goto d
}
*_i32(a,uint32(d)+36)=X
d:Y= *_i32(a,uint32(l0)+44)
if Y!=0{goto u
}
v:a4=int32(*_u8(a,uint32(l0)+8))
if a4&4!=0{goto w
}
x:bc= *_i32(a,uint32(l0)+32)
if bc==1{goto y
}
be= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=be& -5
z:bf=int32(*_u8(a,uint32(l0)+8))
if bf&3!=0{goto A
}
B:aL=c
aM=b
goto m
l:aS= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+32)=base.B2i32(uint32(aS)<2048)
goto f
n: *_i32(a,uint32(c)+8)=14589
*_i32(a,uint32(c)+4)=l0
*_i32(a,uint32(c))=2
goto o
p:aY=Fn18677(m,d,T)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{f=c
goto b
}
goto q
r:a0= *_i32(a,uint32(l0)+24)
a1=Fn18672(m,d,U,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{f=c
goto b
}
goto s
t: *_i32(a,uint32(d)+32)=V
W= *_i32(a,uint32(l0)+36)
if W== -1{goto d
}
*_i32(a,uint32(d)+24)=W
goto d
u:a3= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(d)+48)=a3
*_i32(a,uint32(d)+44)=Y
goto v
w:a5= *_i32(a,uint32(l0)+32)
Z= *_i32(a,uint32(l0)+12)
aa= *_i32(a,uint32(l0)+16)
a6=m.G0
p=a6-16
m.G0=p
ab=b+8
ac= *_i32(a,uint32(b)+100)
if a5==1{goto C
}
a9=Fn18685(m,ac,ab,0,Z,aa,p+12,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
s=a9
D:if 0<s{goto E
}
F:m.G0=p+16
if s<=0{f=c
goto b
}
goto x
C:a7=Fn18686(m,ac,ab,Z,aa,p+12,c)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
s=a7
goto D
E:bb= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+104)=bb+1
goto F
y:bd= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=bd|4
goto z
A:bg= *_i32(a,uint32(d))
if bg==0{f=c
goto b
}
bh= *_i32(a,uint32(d)+4)
if bh==0{f=c
goto b
}
bi= *_i32(a,uint32(d)+8)
if bi==0{f=c
goto b
}
j=0
bj= *_i32(a,uint32(b)+92)
ad= *_i32(a,uint32(bj)+44)
if ad!=0{goto G
}
bm= *_i32(a,uint32(b)+100)
q=Fn17281(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if q==0{goto g
}
ae= *_i32(a,uint32(b)+68)
if ae==0{goto H
}
e=ae
I:bp= *_i32(a,uint32(b)+100)
ag=b+8
ah=0
bq=Fn18688(m,bp,ag,ah,ah)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto J
}
n= *_i32(a,uint32(b)+12)
t=0
u= *_i32(a,uint32(n)+4)
v=u-1
bs=int32(*_u8(a,uint32(n)+16))
if bs&4!=0{goto K
}
if u==0{goto L
}
bu= *_i32(a,uint32(n))
G= *_i32(a,uint32(bu+v<<2))
aA=0
aB=16
H=int32(uint32(G)>>(uint(aB)%32))
if H!=0{goto M
}
aC=aA
N:if H!=0{goto O
}
I=G
P:J=int32(uint32(I)>>8)
if J!=0{goto Q
}
aD=0
R:if J!=0{goto S
}
K=I
T:L=int32(uint32(K)>>4)
if L!=0{goto U
}
aE=0
V:if L!=0{goto W
}
N=K
X:O=int32(uint32(N)>>2)
if O!=0{goto Y
}
aF=0
Z:if O!=0{goto aa
}
aG=N
ab:P=v<<5|base.B2i32(G!=aA)|aC|aD|aE|aF+base.B2i32(1<uint32(aG))
h:bv=Fn18663(m,q,ag,P,80,e)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{goto i
}
aH= *_i32(a,uint32(b)+64)
if aH==0{goto ac
}
k=aH
ad:g=Fn17308(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if g==0{h=k
i=e
l=j
goto c
}
bO= *_i64(a,uint32(e))
*_i64(a,uint32(g))=bO
bP= *_i64(a,uint32(e)+8)
*_i64(a,uint32(g)+8)=bP
bz= *_i32(a,uint32(e)+16)
bA= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=bz&-4|(bA&1|4)|2
bB= *_i32(a,uint32(b)+16)
bC= *_i32(a,uint32(b)+8)
bD=Fn17298(m,k,bB,g,bC,q)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17305(m,g)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bD==0{h=k
i=e
l=j
goto c
}
*_i32(a,uint32(b)+64)=k
*_i32(a,uint32(b)+68)=e
aJ=1
bG= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+104)=bG+aJ
h=k
i=e
l=aJ
c:bH= *_i32(a,uint32(b)+64)
if bH!=h{goto ae
}
af:bJ= *_i32(a,uint32(b)+68)
if bJ!=i{goto ag
}
j:Fn17285(m,q)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
aK=l
ah:if aK<=0{f=c
goto b
}
goto B
G:bk=m.T0[ad].(func(*base.Module,int32)int32)(m,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
aK=bk
goto ah
g:h=j
i=0
l=j
goto c
H:af=Fn17309(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if af==0{goto g
}
e=af
goto I
J:h=0
i=e
l=j
goto c
i:h=0
i=e
l=j
goto c
K:ai= *_i32(a,uint32(n)+8)
if 0<ai{goto ai
}
ay=t
aj:if u!=0{goto ak
}
az=0
al:P=az
goto h
ai:bt= *_i32(a,uint32(n))
w=bt
r=v
aj=t
ak=ai
al=t
am:if r!=0{goto an
}
x= -1
ao:am=0
an=16
y= *_i32(a,uint32(w))
z=int32(uint32(y)>>(uint(an)%32))
if z!=0{goto ap
}
ao=am
aq:ap=0
if z!=0{goto ar
}
A=y
as:B=int32(uint32(A)>>8)
if B!=0{goto at
}
aq=ap
au:if B!=0{goto av
}
C=A
aw:D=int32(uint32(C)>>4)
if D!=0{goto ax
}
ar=0
ay:if D!=0{goto az
}
E=C
aA:F=int32(uint32(E)>>2)
if F!=0{goto aB
}
as=0
aC:if F!=0{goto aD
}
at=E
aE:if r!=0{goto aF
}
au=ao|base.B2i32(y!=ap)|aq|ar|as+base.B2i32(1<uint32(at))
aG:av=(x^-1)&32+aj+au
aw=1
ax=ak-aw
if ax!=0{w=w+4
r=r-aw
aj=av
ak=ax
al=x
goto am
}
ay=av
goto aj
an:x=al
goto ao
ap:ao=an
goto aq
ar:A=z
goto as
at:aq=8
goto au
av:C=B
goto aw
ax:ar=4
goto ay
az:E=D
goto aA
aB:as=2
goto aC
aD:at=F
goto aE
aF:au=am
goto aG
ak:az=ay
goto al
L:P=0
goto h
M:aC=aB
goto N
O:I=H
goto P
Q:aD=8
goto R
S:K=J
goto T
U:aE=4
goto V
W:N=L
goto X
Y:aF=2
goto Z
aa:aG=O
goto ab
ac:aI=Fn17308(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if aI==0{goto i
}
k=aI
goto ad
ae:Fn17307(m,h)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto af
ag:Fn17307(m,i)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto j
goto j
}
func Fn21829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,V,c,N,O,e,b,g,h,i,j,k,l,n,u,v int32
var w,x,y,z,A,W,X,Y,Z,aa,P,Q,ab,L,R,ac int32
var S,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,I,ao,ap,aq int32
var B,C,D,E,F,G,H,f,o,p,q,r,s,t,T,U int32
var ar,as,at,au,av,J int32
var K int64
d=0
V=m.G0
c=V-48
m.G0=c
if l0==d{J=d
goto f
}
N=0
*_i32(a,uint32(c)+40)=N
K=0
*_i64(a,uint32(c)+32)=K
*_i64(a,uint32(c)+24)=K
*_i64(a,uint32(c)+16)=K
*_i64(a,uint32(c)+8)=K
if l1==N{goto e
}
O= *_i32(a,uint32(l1))
if O==0{goto e
}
e=l1
b=O
g=d
h=d
i=d
j=d
k=d
l=d
n=d
u=d
v=d
w=d
x=d
y=d
z=d
A=d
h:W=int32(*_u8(a,uint32(b)))
switch W-98{case 0:goto i
default:B=g
C=h
D=i
E=j
F=k
G=l
H=n
f=u
o=v
p=w
q=x
r=y
s=z
t=A
case 3:goto j
case 11:goto k
case 14:goto l
case 17:goto m
}
b:T=e+20
U= *_i32(a,uint32(T))
if U!=0{e=T
b=U
g=B
h=C
i=D
j=E
k=F
l=G
n=H
u=f
v=o
w=p
x=q
y=r
z=s
A=t
goto h
}
*_i32(a,uint32(c)+28)=s
*_i32(a,uint32(c)+24)=t
*_i32(a,uint32(c)+20)=q
*_i32(a,uint32(c)+16)=r
*_i32(a,uint32(c)+32)=f
*_i32(a,uint32(c)+12)=p
*_i32(a,uint32(c)+8)=o
if f==0{goto e
}
ar= *_i32(a,uint32(l0)+72)
as=Fn18917(m,f,l0+9,ar)
a=m.M
at=m.ExcPending
if at!=0{goto d
}
if as!=0{goto e
}
J=0
f:m.G0=c+48
return J
e:au=Fn21862(m,l0,c+8,l2,l3,l4)
a=m.M
av=m.ExcPending
if av!=0{goto d
}
J=au
goto f
a:B=g
C=h
D=i
E=j
F=k
G=l
H=n
f=u
o=v
p=w
q=x
r=y
s=z
t=A
goto b
c:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto d
}
Fn17929(m,9109731,I,8676060)
a=m.M
ap=m.ExcPending
if ap!=0{goto d
}
*_i32(a,uint32(c))=b
Fn17930(m,57,252,9040380,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto d
}
J=0
goto f
m:ad=int32(*_u8(a,uint32(b)+1))
if ad!=101{goto a
}
ae=int32(*_u8(a,uint32(b)+2))
if ae!=99{goto a
}
af=int32(*_u8(a,uint32(b)+3))
if af!=117{goto a
}
ag=int32(*_u8(a,uint32(b)+4))
if ag!=114{goto a
}
ah=int32(*_u8(a,uint32(b)+5))
if ah!=105{goto a
}
ai=int32(*_u8(a,uint32(b)+6))
if ai!=116{goto a
}
aj=int32(*_u8(a,uint32(b)+7))
if aj!=121{goto a
}
ak=int32(*_u8(a,uint32(b)+8))
if ak!=45{goto a
}
al=int32(*_u8(a,uint32(b)+9))
switch al-98{case 0:goto n
case 1:goto o
default:B=g
C=h
D=i
E=j
F=k
G=l
H=n
f=u
o=v
p=w
q=x
r=y
s=z
t=A
goto b
}
l:aa=int32(*_u8(a,uint32(b)+1))
switch aa-114{case 0:goto p
default:B=g
C=h
D=i
E=j
F=k
G=l
H=n
f=u
o=v
p=w
q=x
r=y
s=z
t=A
goto b
case 3:goto q
}
k:Z=Fn37990(m,8870586,b+1)
a=m.M
if Z!=0{goto a
}
if k==0{B=g
C=h
D=i
E=j
F=e
G=l
H=n
f=u
o=v
p=w
q=x
r=e
s=z
t=A
goto b
}
I=155
goto c
j:Y=Fn37990(m,8414208,b+1)
a=m.M
if Y!=0{goto a
}
if h==0{B=g
C=e
D=i
E=j
F=k
G=l
H=n
f=e
o=v
p=w
q=x
r=y
s=z
t=A
goto b
}
I=131
goto c
i:X=Fn37990(m,8541645,b+1)
a=m.M
if X!=0{goto a
}
if g==0{B=e
C=h
D=i
E=j
F=k
G=l
H=n
f=u
o=e
p=w
q=x
r=y
s=z
t=A
goto b
}
I=120
goto c
q:R=int32(*_u8(a,uint32(b)+2))
if R!=98{goto r
}
ac=int32(*_u8(a,uint32(b)+3))
S=ac
s:if S!=0{goto a
}
if n==0{B=g
C=h
D=i
E=j
F=k
G=l
H=e
f=u
o=v
p=w
q=x
r=y
s=z
t=e
goto b
}
I=181
goto c
p:P=int32(*_u8(a,uint32(b)+2))
if P!=105{goto t
}
Q=int32(*_u8(a,uint32(b)+3))
if Q!=118{goto u
}
ab=int32(*_u8(a,uint32(b)+4))
L=ab
g:if L!=0{goto a
}
if l==0{B=g
C=h
D=i
E=j
F=k
G=e
H=n
f=u
o=v
p=w
q=x
r=y
s=e
t=A
goto b
}
I=170
goto c
t:L=105-P
goto g
u:L=118-Q
goto g
r:S=98-R
goto s
o:an=Fn37990(m,8404101,b+10)
a=m.M
if an!=0{goto a
}
if j==0{B=g
C=h
D=i
E=e
F=k
G=l
H=n
f=u
o=v
p=w
q=e
r=y
s=z
t=A
goto b
}
I=240
goto c
n:am=Fn37990(m,8541645,b+10)
a=m.M
if am!=0{goto a
}
if i==0{B=g
C=h
D=e
E=j
F=k
G=l
H=n
f=u
o=v
p=e
q=x
r=y
s=z
t=A
goto b
}
I=229
goto c
d:return 0
}
func Fn21909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,C,D,b,E,F,d,G,p,H,I,q,h,J,K,r int32
var L,N,O,s,t,P,u,Q,R,S,T,i,e,f,U,j int32
var k,v,V,w,W,X,x,Y,Z,y,aa,ab,ac,l,ad,ae int32
var z,af,ag,c,ah,g,n,ai,aj,o,ak,al,am,an,ao,ap int32
var aq,ar,A int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int64
var aI,aJ,aK,aL,aM int64
if l0==0{goto c
}
B= *_i32(a,uint32(l0)+144)
if B==0{goto g
}
h:b=Fn18827(m,192,9118877,197)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b==0{goto c
}
F= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=F
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=d
G= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(b)+156)=G
if l1&3==0{goto d
}
p= *_i32(a,uint32(l0)+144)
if p!=0{goto i
}
j:if l1&1==0{goto d
}
R= *_i32(a,uint32(l0)+148)
if R==0{goto e
}
aE= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(b)+136)=aE
aF= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(b)+128)=aF
aG= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(b)+120)=aG
aH= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(b)+112)=aH
S= *_i32(a,uint32(l0)+184)
if S==0{goto f
}
T= *_i32(a,uint32(b)+184)
if T!=0{goto b
}
i= *_i32(a,uint32(d)+28)
e= *_i32(a,uint32(d)+24)
f=Fn18724(m,i+e<<1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+184)=f
if f==0{goto b
}
*_i32(a,uint32(b)+180)=e
*_i32(a,uint32(b)+188)=i
*_i32(a,uint32(b)+172)=e
j=10
k=f+i<<(uint(j)%32)
*_i32(a,uint32(b)+176)=k
v=k+e<<(uint(j)%32)
*_i32(a,uint32(b)+168)=v
V= *_i32(a,uint32(l0)+188)
w=V<<(uint(j)%32)
if w!=0{goto k
}
l:X= *_i32(a,uint32(l0)+180)
x=X<<10
if x!=0{goto m
}
n:Z= *_i32(a,uint32(l0)+172)
y=Z<<10
if y==0{goto f
}
aa= *_i32(a,uint32(l0)+168)
base.MemoryCopy(m,v,aa,y)
f:ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(ab)+48)
l=Fn18826(m,ac,9118877,227)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(b)+148)=l
if l==0{goto b
}
ae= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(ae)+48)
if z==0{goto e
}
af= *_i32(a,uint32(l0)+148)
base.MemoryCopy(m,l,af,z)
e:ag= *_i32(a,uint32(l0)+152)
if ag==0{goto d
}
c=Fn18826(m,32,9118877,233)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+152)=c
if c==0{goto b
}
g= *_i32(a,uint32(l0)+152)
aI= *_i64(a,uint32(g))
*_i64(a,uint32(c))=aI
aJ= *_i64(a,uint32(g)+8)
*_i64(a,uint32(c)+8)=aJ
aK= *_i64(a,uint32(g)+16)
*_i64(a,uint32(c)+16)=aK
aL= *_i64(a,uint32(g)+24)
*_i64(a,uint32(c)+24)=aL
d:n= *_i32(a,uint32(l0)+8)
ai= *_i32(a,uint32(n)+16)
if ai==0{goto o
}
p:o= *_i32(a,uint32(l0)+12)
ak= *_i32(a,uint32(o)+16)
if ak==0{goto q
}
r:aM= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+8)=aM
A=b
s:return A
c:A=0
goto s
g:C= *_i32(a,uint32(l0)+148)
if C!=0{goto c
}
D= *_i32(a,uint32(l0)+152)
if D!=0{goto c
}
goto h
a:return 0
b:am= *_i32(a,uint32(b)+8)
Fn17981(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+12)
Fn17981(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn20670(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn18829(m,b,9118877,144)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
i:as= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+40)=as
at= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+32)=at
au= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+24)=au
av= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+16)=av
aw= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+48)=aw
ax= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+56)=ax
ay= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b)+64)=ay
az= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(b)+72)=az
aA= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(b)+80)=aA
aB= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(b)+88)=aB
aC= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(b)+96)=aC
aD= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(b)+104)=aD
H= *_i32(a,uint32(l0)+160)
if H!=0{goto t
}
s=p
t=d
u:P= *_i32(a,uint32(t)+52)
u=Fn18843(m,s,P,9118877,213)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+144)=u
if u==0{goto b
}
goto j
t:I= *_i32(a,uint32(b)+160)
if I!=0{goto b
}
q= *_i32(a,uint32(d)+24)
h=Fn18720(m,q,1024,8835436,35)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+160)=h
if h==0{goto b
}
*_i32(a,uint32(b)+164)=q
K= *_i32(a,uint32(l0)+164)
r=K<<10
if r!=0{goto v
}
w:N= *_i32(a,uint32(l0)+144)
O= *_i32(a,uint32(l0)+4)
s=N
t=O
goto u
v:L= *_i32(a,uint32(l0)+160)
base.MemoryCopy(m,h,L,r)
goto w
k:W= *_i32(a,uint32(l0)+184)
base.MemoryCopy(m,f,W,w)
goto l
m:Y= *_i32(a,uint32(l0)+176)
base.MemoryCopy(m,k,Y,x)
goto n
o:aj= *_i32(a,uint32(n)+40)
*_i32(a,uint32(n)+40)=aj+1
goto p
q:al= *_i32(a,uint32(o)+40)
*_i32(a,uint32(o)+40)=al+1
goto r
}
func Fn22314(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,N,b,n,O,P,Q,R,S,T,w,c,U,V,W,X int32
var o,Y,Z,aa,ab,i,ac,ad,x,y,ae,af,z,ag,ah,ai int32
var A,aj,ak,al,am,an,ao,ap,aq,ar,as,B,C,at,au,p int32
var d,e,av,aw,ax,ay,az,aA,j,aB,aC,aD,q,aE,f,r int32
var D,E,F,s,aF,aG,aH,aI,t,u,aJ,v,G,k,H,I int32
var J,l,K,L,aK,aL,aM,g int32
_=aL
h=0
N=m.G0
b=N-96
m.G0=b
n=1
if l1==h{g=n
goto c
}
O=Fn37997(m,l1)
a=m.M
if 50<=uint32(O){goto j
}
S= *_i32(a,uint32(l0))
if l2!=0{goto k
}
T= *_i32(a,uint32(l0)+4)
w=T
l:c=Fn18003(m,S,l1,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if c==0{goto m
}
o=Fn18082(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if o<=0{goto n
}
i=Fn22226(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if c==0{goto o
}
ad= *_i32(a,uint32(c)+12)
x=1
y=int32(uint32(ad)>>(uint(x)%32))&x
p:if y!=0{goto q
}
ah=int32(*_u8(a,uint32(l0)+16))
if ah&2==0{goto r
}
ap= *_i32(a,uint32(l0)+336)
Fn17985(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+332)
Fn17981(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
B=0
*_i32(a,uint32(l0)+276)=B
if i==B{goto d
}
C=l0+17
at=Fn18863(m,b+68,C,256)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto g
}
p=b+68
switch i-672{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:}
switch i-1096{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
default:}
if i!=64{j=h
goto e
}
d=9
e=24557737
b:av=Fn21668(m,p)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{j=h
goto e
}
ax=Fn21663(m,p,-1,e,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{j=h
goto e
}
az=Fn21669(m,p)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
j=base.B2i32(az!=0)
e:if j==0{goto g
}
aB=Fn18868(m,b+68)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto A
}
g:Fn18876(m,b+68)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d: *_i32(a,uint32(l0)+340)=o
*_i32(a,uint32(l0)+332)=c
*_i32(a,uint32(l0)+336)=0
G=l0+280
k=0
B:H=G+k
I=l1+k
J=int32(*_u8(a,uint32(I)))
if J==0{goto C
}
*_u8(a,uint32(H))=uint8(J)
l=k+1
if 49!=l{k=l
goto B
}
K=G+l
L=l1+l
D:aK=0
*_u8(a,uint32(K))=uint8(aK)
aL=Fn37997(m,L)
a=m.M
g=n
c:m.G0=b+96
return g
j:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9130021,208,9008928)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b))=l1
Fn17930(m,57,122,8825016,b)
a=m.M
R=m.ExcPending
if R==0{g=0
goto c
}
a:return 0
k:w=l2
goto l
m:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9130021,216,9008928)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+16)=l1
Fn17930(m,57,122,9071018,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=0
goto c
f:Fn17981(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=0
goto c
n:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9130021,222,9008928)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+36)=o
*_i32(a,uint32(b)+32)=l1
Fn17930(m,57,122,9100122,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto f
o:y=0
goto p
q:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9130021,236,9008928)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
z=0
Fn17930(m,57,183,z,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto f
r:ai=int32(*_u8(a,uint32(l0)+280))
if ai==0{goto h
}
A=l0+280
aj=Fn18072(m,c,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto h
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9130021,258,9008928)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+52)=A
*_i32(a,uint32(b)+48)=l1
Fn17930(m,57,174,8620675,b+48)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto f
h:Fn17981(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=n
goto c
A:q=l0+276
if q==0{goto E
}
aE= *_i32(a,uint32(b+68)+12)
*_i32(a,uint32(q))=aE
E:f=b+68
r=0
D= *_i32(a,uint32(f)+4)
if D==r{goto F
}
s=D
G:aF=int32(*_u8(a,uint32(f)+24))
if aF&1!=0{goto H
}
aI= *_i32(a,uint32(f)+8)
t=s+aI
i:u=t
I:Fn18876(m,b+68)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if u==0{goto d
}
v= *_i32(a,uint32(q))
if v==0{goto d
}
if v==0{goto d
}
base.MemoryCopy(m,C,u,v)
goto d
z:d=11
e=24557819
goto b
y:d=11
e=24557808
goto b
x:d=11
e=24557797
goto b
w:d=11
e=24557786
goto b
u:d=10
e=24557776
goto b
t:d=10
e=24557766
goto b
s:d=10
e=24557756
goto b
v:d=10
e=24557746
goto b
F:E= *_i32(a,uint32(f))
if E==0{t=r
goto i
}
F= *_i32(a,uint32(E)+4)
if F==0{t=r
goto i
}
s=F
goto G
H:aG= *_i32(a,uint32(f)+16)
aH= *_i32(a,uint32(f)+8)
u=s+aG-aH
goto I
C:K=H
L=I
goto D
}
func Fn22445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,f,b,A,B,C,D,n,E,o,F,G,H,I,i,J int32
var p,K,q,L,N,O,r,P,d,Q,R,s,t,h,S,T int32
var j,U,V,W,X,Y,Z,aa,ab,ac,ad,u,ae,af,ag,k int32
var ah,ai,aj,v,ak,al,am,an,ao,w,ap,aq,ar,as,at,x int32
var au,av,aw,ax,ay,az,aA,y,aB,aC,aD,aE,aF,z,aG,aH int32
var aI,l,aJ,aK,g,c int32
e=0
f=m.G0
b=f+ -64
m.G0=b
if l1==e{goto f
}
n= *_i32(a,uint32(l0)+20)
if n!=0{goto g
}
ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(ay)+16)
aA=Fn17304(m,az)
a=m.M
y=base.I32_div_s(aA+7,int32(8))
if uint32(l3)<uint32(y){goto h
}
aE= *_i32(a,uint32(l0)+8)
aF= *_i32(a,uint32(l0)+84)
z=Fn19365(m,l5,l4,l1,aE,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if 0<=z{g=z
goto c
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9129927,1036,8654854)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
l=0
Fn17930(m,57,524292,l,l)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=l
b:m.G0=b- -64
return c
e:c=1
goto b
f:A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(A)+16)
C=Fn17304(m,B)
a=m.M
D=base.I32_div_s(C+7,int32(8))
*_i32(a,uint32(l2))=D
goto e
c: *_i32(a,uint32(l2))=g
goto e
i:aK= *_i32(a,uint32(b)+60)
g=aK
goto c
g:E= *_i32(a,uint32(l0)+84)
switch E-1{case 0:goto j
default:case 4:goto k
}
Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9129927,1014,8654854)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17930(m,57,168,9025298,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c=e
goto b
j:k=Fn18082(m,n)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if k<=0{goto l
}
if uint32(l3)<uint32(k){goto m
}
ao= *_i32(a,uint32(l0)+28)
w=0
ap= *_i32(a,uint32(l0)+8)
aq=Fn22430(m,ao,w,w,l1,f+-4,l4,l5,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<aq{goto i
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9129927,1007,8654854)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
x=0
Fn17930(m,57,524292,x,x)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=0
goto b
k:o= *_i32(a,uint32(l0)+164)
if o==0{goto n
}
p=o
o:K= *_i32(a,uint32(l0)+8)
q=Fn19365(m,l5,l4,p,K,5)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if q<=0{goto p
}
d=q-1
Q= *_i32(a,uint32(l0)+164)
R=int32(*_u8(a,uint32(d+Q)))
s= *_i32(a,uint32(l0)+28)
switch s-672{case 0:goto q
case 1:goto r
case 2:goto s
default:}
if s!=64{goto t
}
t=51
u:h=t
d:if R!=h{goto v
}
V= *_i32(a,uint32(l0)+20)
W=Fn18082(m,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=d{goto w
}
*_i32(a,uint32(l2))=d
u= *_i32(a,uint32(l0)+164)
if l1==u{g=d
goto c
}
if uint32(l3)<uint32(d){goto x
}
if d==0{g=d
goto c
}
base.MemoryCopy(m,l1,u,d)
g=d
goto c
n:F= *_i32(a,uint32(l0)+8)
G= *_i32(a,uint32(F)+16)
H=Fn17304(m,G)
a=m.M
I=base.I32_div_s(H+7,int32(8))
i=Fn18826(m,I,9129927,625)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+164)=i
if i==0{c=e
goto b
}
p=i
goto o
a:return 0
p:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9129927,963,8654854)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r=0
Fn17930(m,57,524292,r,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=e
goto b
s:h=53
goto d
r:h=54
goto d
q:h=52
goto d
t:t= -1
goto u
v:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9129927,968,8654854)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
j=0
Fn17930(m,57,173,j,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
c=j
goto b
w:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9129927,972,8654854)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+20)
ab=Fn18082(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=ab
Fn17930(m,57,166,9096574,f+-32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=0
goto b
x:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9129927,981,8654854)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=l3
Fn17930(m,57,106,9101237,f+-48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=0
goto b
l:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9129927,995,8654854)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
v=0
Fn17930(m,57,166,v,v)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
c=0
goto b
m:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9129927,999,8654854)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(b)+52)=k
*_i32(a,uint32(b)+48)=l3
Fn17930(m,57,106,9101237,f+-16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=0
goto b
h:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9129927,1022,8654854)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(b)+4)=y
*_i32(a,uint32(b))=l3
Fn17930(m,57,106,9101237,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=e
goto b
}
func Fn22891(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,E,F,b,f,g,c,n,j,G,H,h,I,J,i,K int32
var e,L,N,O,P,Q,o,R,S,T,d,U,V,W,X,Y int32
var k,p,q,r,s,Z,aa,ab,t,ac,ad,u,ae,af,v,ag int32
var ah,l,w,x,y,z,ai,aj,ak,A,al,B,am,an,C,ao int32
var ap int32
D=m.G0
E=m.G4
if D-E<65536{goto e
}
F=m.G0
b=F-4368
m.G0=b
f=0
f:g=l1+f
c=0
g:n=int32(*_u8(a,uint32(c+g)))
if n==0{goto d
}
if n==47{goto d
}
c=c+1
goto g
e:base.Wasm_trap_unreachable()
for{}
h:m.G0=b+4368
return
i:j=c+f
if j<=f{goto a
}
G=int32(*_u8(a,uint32(g)))
if G!=46{goto j
}
if c==1{goto a
}
h= *_i32(a,uint32(l0)+16)
if c!=2{e=h
goto c
}
I=int32(*_u8(a,uint32(g)+1))
if I!=46{e=h
goto c
}
if h<2{goto a
}
J= *_i32(a,uint32(l0)+8)
i=h-1
k: *_i32(a,uint32(l0)+16)=i
K=int32(*_u8(a,uint32(i+J)))
if K!=47{i=i-1
goto k
}
a:ap=int32(*_u8(a,uint32(j+l1)))
if ap!=0{f=j+1
goto f
}
goto h
d:goto i
c:L= *_i32(a,uint32(l0)+12)
if L<=c+e+2{goto l
}
*_i32(a,uint32(l0)+16)=e+1
N= *_i32(a,uint32(l0)+8)
O=47
*_u8(a,uint32(N+e))=uint8(O)
if c!=0{goto m
}
n:o= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=o+c
R= *_i32(a,uint32(l0))
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+8)
T=0
*_u8(a,uint32(S+o+c))=uint8(T)
d= *_i32(a,uint32(l0)+8)
U= *(*int32)(unsafe.Add(a,_consts[84]))
V=m.T0[U].(func(*base.Module,int32,int32)int32)(m,d,b+4224)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V!=0{goto o
}
ad= *_i32(a,uint32(b)+uint32(_consts[85]))
if ad&61440!=40960{goto a
}
u= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=u+1
if 201<=u{goto p
}
af= *(*int32)(unsafe.Add(a,_consts[86]))
v=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,d,b+112,4096)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if uint32(v-4096)<=4294963200{goto q
}
B=0
*_u8(a,uint32(b+112+v))=uint8(B)
am=int32(*_u8(a,uint32(b)+112))
if am!=47{goto r
}
C=B
s: *_i32(a,uint32(l0)+16)=C
Fn22891(m,l0,b+112)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
goto a
j:H= *_i32(a,uint32(l0)+16)
e=H
goto c
l: *_i32(a,uint32(l0))=1
goto a
m:P= *_i32(a,uint32(l0)+8)
Q= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,P+Q,g,c)
goto n
b:return
o:X= *(*int32)(unsafe.Add(a,_consts[3]))
if X==44{goto a
}
*_i32(a,uint32(b)+104)=9116851
*_i32(a,uint32(b)+100)=47151
*_i32(a,uint32(b)+96)=8945188
Fn22847(m,14,9158234,b+96)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[3]))
p= *(*int32)(unsafe.Add(a,_consts[87]))
if p==0{goto t
}
r=p
u:if uint32(k)<=76{goto v
}
s=0
w:Z=int32(*_u16(a,uint32(s<<1)+uint32(_consts[88])))
aa= *_i32(a,uint32(r)+20)
ab=Fn37851(m,Z+26781896,aa)
a=m.M
*_i32(a,uint32(b+80))=ab
if d!=0{goto x
}
t=9844351
y: *_i32(a,uint32(b)+76)=t
*_i32(a,uint32(b)+72)=8524304
*_i32(a,uint32(b)+68)=k
*_i32(a,uint32(b)+64)=47151
Fn22847(m,14,8633691,b- -64)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(l0))=14
goto a
t:q=28255024
*(*int32)(unsafe.Add(a,_consts[87]))=q
r=q
goto u
v:s=k
goto w
x:t=d
goto y
p: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=47157
*_i32(a,uint32(b))=8945188
Fn22847(m,14,9158234,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
*_i32(a,uint32(l0))=14
goto a
q: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=47162
*_i32(a,uint32(b)+48)=8945188
Fn22847(m,14,9158234,b+48)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
l= *(*int32)(unsafe.Add(a,_consts[3]))
w= *(*int32)(unsafe.Add(a,_consts[87]))
if w==0{goto z
}
y=w
A:if uint32(l)<=76{goto B
}
z=0
C:ai=int32(*_u16(a,uint32(z<<1)+uint32(_consts[88])))
aj= *_i32(a,uint32(y)+20)
ak=Fn37851(m,ai+26781896,aj)
a=m.M
*_i32(a,uint32(b+32))=ak
if d!=0{goto D
}
A=9844351
E: *_i32(a,uint32(b)+28)=A
*_i32(a,uint32(b)+24)=8807869
*_i32(a,uint32(b)+20)=l
*_i32(a,uint32(b)+16)=47162
Fn22847(m,14,8633691,b+16)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
*_i32(a,uint32(l0))=14
goto a
z:x=28255024
*(*int32)(unsafe.Add(a,_consts[87]))=x
y=x
goto A
B:z=l
goto C
D:A=d
goto E
r:an= *_i32(a,uint32(l0)+16)
C=an+(c^ -1)
goto s
}
func Fn22965(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var S,b,p,q,T,U,r,V,s,W,X,Y,t,u,Z,aa int32
var ab,ac,h,ad,ae,af,ag,v,ah,w,x,ai,y,aj,ak,al int32
var z,am,A,B,an,i,ao,C,e,ap,j,aq,ar,as,D,f int32
var at,k,au,av,aw,o,E,g,ax,l,ay,az,aA,F,aB,G int32
var H,aC,I,aD,aE,aF,aG,J,d,n,K,L,aH,aI,N,aJ int32
var O,P,Q,R,c int32
S=m.G0
b=S-48
m.G0=b
if 2<=uint32(l2){goto h
}
u=0
i:if u==l2{goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[89]))
aa= *_i32(a,uint32(l0)+36)
ab=base.I32_div_u_s(Z,aa)
if l2==ab+1{goto c
}
ac= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(ac)+56)
ad=int32(*_u8(a,uint32(h)+37))
ae=int32(*_u8(a,uint32(h)+36))
af=int32(*_u8(a,uint32(h)+38))
ag=int32(*_u8(a,uint32(h)+39))
if ad|ae|af|ag==0{goto j
}
v=Fn23210(m,l0,l2,b+47,b+40)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if v!=0{c=v
goto b
}
w=int32(*_u8(a,uint32(b)+47))
switch w-1{case 0:goto k
case 1:goto l
default:}
z=Fn23175(m,l0,l2,b+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if z!=0{c=z
goto b
}
if l3!=0{goto m
}
A=l1
n:if l3!=0{goto o
}
B=2
d:an= *_i32(a,uint32(l0)+48)
i=Fn23211(m,l0,b+28,b+36,A,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if i!=0{goto p
}
D= *_i32(a,uint32(b)+28)
if D==0{goto e
}
f= *_i32(a,uint32(D)+72)
at=int32(*_u8(a,uint32(f)+28))
if at&32!=0{goto q
}
Fn22906(m,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e:o= *_i32(a,uint32(b)+36)
if uint32(an)<uint32(o){goto r
}
if uint32(l1)<uint32(o){goto s
}
G=0
t:if G!=0{goto d
}
H= *_i32(a,uint32(b)+32)
aC= *_i32(a,uint32(b)+40)
I=Fn23213(m,l0,H,w,aC,o,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn23212(m,H)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if I!=0{c=I
goto b
}
c:if l3!=0{c=0
goto b
}
aF= *(*int32)(unsafe.Add(a,_consts[89]))
aG= *_i32(a,uint32(l0)+36)
J=base.I32_div_u_s(aF,aG)
d=l2
f:n=d-1
if J+2==d{d=n
goto f
}
if 2<=uint32(n){goto u
}
Q=0
v:if Q==n{d=n
goto f
}
R=1
*_u8(a,uint32(l0)+19)=uint8(R)
*_i32(a,uint32(l0)+48)=d-R
c=0
b:m.G0=b+48
return c
h:p=2
q=l2-p
T= *_i32(a,uint32(l0)+40)
U=base.I32_div_u_s(T,int32(5))
r=1
V=base.I32_rem_u_s(q,U+r)
s=q-V
W= *(*int32)(unsafe.Add(a,_consts[89]))
X= *_i32(a,uint32(l0)+36)
Y=base.I32_div_u_s(W,X)
if s+r==Y{goto w
}
t=p
x:u=t+s
goto i
w:t=3
goto x
j:c=101
goto b
a:return 0
l:if l3!=0{goto c
}
y=Fn23211(m,l0,b+32,b+36,l2,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if y!=0{c=y
goto b
}
ak= *_i32(a,uint32(b)+32)
Fn23212(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
k: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=77284
*_i32(a,uint32(b)+16)=8713303
x=11
Fn22847(m,x,9158234,b+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c=x
goto b
m:A=0
goto n
o:B=0
goto d
p:C= *_i32(a,uint32(b)+32)
if C==0{c=i
goto b
}
e= *_i32(a,uint32(C)+72)
ap=int32(*_u8(a,uint32(e)+28))
if ap&32!=0{goto y
}
Fn22906(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=i
goto b
y:j= *_i32(a,uint32(e)+20)
aq= *_i32(a,uint32(j)+144)
*_i32(a,uint32(j)+144)=e
*_i32(a,uint32(e)+16)=aq
ar= *_i32(a,uint32(j)+128)
*_i32(a,uint32(j)+128)=ar-1
c=i
goto b
q:k= *_i32(a,uint32(f)+20)
au= *_i32(a,uint32(k)+144)
*_i32(a,uint32(k)+144)=f
*_i32(a,uint32(f)+16)=au
av= *_i32(a,uint32(k)+128)
*_i32(a,uint32(k)+128)=av-1
goto e
r:E= *_i32(a,uint32(b)+32)
if E==0{goto g
}
g= *_i32(a,uint32(E)+72)
ax=int32(*_u8(a,uint32(g)+28))
if ax&32!=0{goto z
}
Fn22906(m,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=77336
*_i32(a,uint32(b))=8713303
F=11
Fn22847(m,F,9158234,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=F
goto b
z:l= *_i32(a,uint32(g)+20)
ay= *_i32(a,uint32(l)+144)
*_i32(a,uint32(l)+144)=g
*_i32(a,uint32(g)+16)=ay
az= *_i32(a,uint32(l)+128)
*_i32(a,uint32(l)+128)=az-1
goto g
s:G=l3
goto t
u:K=3
L=d-K
aH= *_i32(a,uint32(l0)+40)
aI=base.I32_div_u_s(aH,int32(5))
N=1
aJ=base.I32_rem_u_s(L,aI+N)
O=L-aJ
if O+N==J{goto A
}
P=2
B:Q=P+O
goto v
A:P=K
goto B
}
func Fn24131(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,Q,b,R,S,f,T,U,c,V,n,w,x,i,y,d int32
var z,e,o,A,p,B,C,j,D,q,W,X,g,Y,Z,k int32
var aa,E,F,r,G,H,s,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,t,I,am,an,ao,ap,aq,ar,as,at,au,av,J,K int32
var aw,L,ax,ay,N,u,az,aA,v,aB,aC,aD,O,h,aE,P int32
var aF int32
_,_,_,_=af,ah,aq,as
l=0
Q= *_i32(a,uint32(l0))
if Q!=0{goto b
}
b= *_i32(a,uint32(l1))
R= *_i32(a,uint32(b))
if 2<=R{goto f
}
v=b
g:aB= *_i32(a,uint32(v)+28)
aC=Fn22857(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto c
}
O=aB*12
h=Fn22861(m,v,base.I64_extend_i32_u(O+56))
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if h==0{goto c
}
P=h+O
*_i32(a,uint32(P+40))=0
*_i64(a,uint32(P+32))=0
*_i32(a,uint32(l1))=h
aF= *_i32(a,uint32(h)+28)
*_i32(a,uint32(h)+28)=aF+1
return
b:return
f:S= *_i32(a,uint32(b)+28)
f=S*12+32
T=Fn22857(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto h
}
i:n=0
if f==n{u=n
goto d
}
*_i32(a,uint32(l0))=7
u=n
d: *_i32(a,uint32(l1))=u
j:az= *_i32(a,uint32(l0))
if az!=0{goto b
}
aA= *_i32(a,uint32(l1))
v=aA
goto g
k:w=0
x=base.B2i32(f==w)
if x==w{goto l
}
m:if x==0{goto n
}
o:i= *_i32(a,uint32(b)+28)
if 0<i{goto p
}
q:ay= *_i32(a,uint32(b))
N=1
*_i32(a,uint32(b))=ay-N
*_i32(a,uint32(c))=N
u=c
goto d
a:return
h:c=Fn22859(m,base.I64_extend_i32_u(f))
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c!=0{goto k
}
goto i
l:base.MemoryFill(m,c,int32(0),f)
goto m
n:base.MemoryCopy(m,c,b,f)
goto o
p:y=i&7
if 8<=uint32(i){goto r
}
A=l
s:p=A*12+c+40
B=y
t: *_i32(a,uint32(p))=0
C=B-1
if C!=0{p=p+12
B=C
goto t
}
u:j=0
D=l
v:q=j+c
W= *_i32(a,uint32(l0))
if W!=0{goto e
}
X= *_i32(a,uint32(q+36))
g=X*56
Y=Fn22857(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto w
}
x:if g==0{goto e
}
*_i32(a,uint32(l0))=7
e:E=0
*_i32(a,uint32(q+40))=E
F= *_i32(a,uint32(b)+28)
if E<F{goto y
}
z:am= *(*int32)(unsafe.Add(a,_consts[90]))
if am!=0{goto A
}
B:au= *(*int32)(unsafe.Add(a,_consts[91]))
m.T0[au].(func(*base.Module,int32))(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto j
r:d=c
z=l
C:e=0
*_i32(a,uint32(d+124))=e
*_i32(a,uint32(d+112))=e
*_i32(a,uint32(d+100))=e
*_i32(a,uint32(d+88))=e
*_i32(a,uint32(d+76))=e
*_i32(a,uint32(d- -64))=e
*_i32(a,uint32(d+52))=e
*_i32(a,uint32(d+40))=e
o=z+8
if i&2147483640!=o{d=d+96
z=o
goto C
}
if y==0{goto u
}
A=o
goto s
D:J=0
K=base.B2i32(g==J)
if K==J{goto E
}
F: *_i32(a,uint32(q+40))=k
if K==0{goto G
}
H:L=D+1
ax= *_i32(a,uint32(b)+28)
if L<ax{j=j+12
D=L
goto v
}
goto q
w:k=Fn22859(m,base.I64_extend_i32_u(g))
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if k!=0{goto D
}
goto x
y:r=c+40
G=0
H=F
I:s= *_i32(a,uint32(r))
if s!=0{goto J
}
t=H
K:I=G+1
if I<t{r=r+12
G=I
H=t
goto I
}
goto z
J:ab= *(*int32)(unsafe.Add(a,_consts[90]))
if ab!=0{goto L
}
M:aj= *(*int32)(unsafe.Add(a,_consts[91]))
m.T0[aj].(func(*base.Module,int32))(m,s)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b)+28)
t=al
goto K
L:ac= *(*int32)(unsafe.Add(a,_consts[92]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=28166848
ag= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=ag-ad
ah=28166884
ai= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=ai-1
goto M
A:an= *(*int32)(unsafe.Add(a,_consts[92]))
ao=m.T0[an].(func(*base.Module,int32)int32)(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=28166848
ar= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=ar-ao
as=28166884
at= *(*int32)(unsafe.Add(a,_consts[94]))
*(*int32)(unsafe.Add(a,_consts[94]))=at-1
goto B
E:base.MemoryFill(m,k,int32(0),g)
goto F
G:aw= *_i32(a,uint32(j+(b+40)))
base.MemoryCopy(m,k,aw,g)
goto H
c: *_i32(a,uint32(l0))=7
goto b
}
func Fn24626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,C,b,d,g,D,p,E,F,G,f,H,I,J,K,L int32
var N,O,q,P,Q,R,S,T,r,U,V,W,h,X,Y,Z int32
var s,t,aa,ab,u,ac,ad,j,ae,l,af,k,ag,ah,ai,i int32
var n,aj,ak,al,am,an,ao,ap,v,aq,w,ar,as,at,x,au int32
var av,y,aw,z,ax,A,ay,az,aA,aB,e,aC,B,aD,aE,aF int32
var aG,aH,c int32
var aI int64
o=0
C=m.G0
b=C-112
m.G0=b
*_i32(a,uint32(l3))=o
d=int32(*_u8(a,uint32(l2)+144))
if d&4!=0{goto i
}
if d&32==0{goto j
}
j=l2+72
ae= *_i32(a,uint32(j)+4)
if ae!=0{goto k
}
l:aA=int32(*_u8(a,uint32(l2)+144))
aB=aA|16
*_u8(a,uint32(l2)+144)=uint8(aB)
e=0
m:if l1==0{c=e
goto a
}
aC=int32(*_u8(a,uint32(l1)+1075))
if aC&64==0{c=e
goto a
}
B= *_i32(a,uint32(l1)+2064)
if B!=0{goto n
}
if l0==0{c=e
goto a
}
o:aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE)+8)
if aF<=0{c=e
goto a
}
aG= *_i32(a,uint32(l3))
*_i32(a,uint32(b)+20)=aG
*_i32(a,uint32(b)+16)=e
Fn24491(m,l1,l0,8441033,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
c=e
a:m.G0=b+112
return c
i:g= *_i32(a,uint32(l2)+128)
if g==7{goto p
}
if d&1==0{goto f
}
N=int32(*_u8(a,uint32(l1)+279))
if N&1==0{goto f
}
O=int32(*_u8(a,uint32(l1)+1075))
if O&64==0{h=d
goto c
}
q= *_i32(a,uint32(l1)+2064)
if q!=0{goto q
}
if l0==0{h=d
goto c
}
r:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+8)
if R<=0{h=d
goto c
}
S= *_i32(a,uint32(l2)+140)
if uint32(g)<=13{goto s
}
r=8707918
t:U= *_i32(a,uint32(l2)+128)
*_i32(a,uint32(b)+88)=U
*_i32(a,uint32(b)+84)=r
*_i32(a,uint32(b)+80)=S
Fn24491(m,l1,l0,9514768,b+80)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
W=int32(*_u8(a,uint32(l2)+144))
h=W
c:X=h|16
*_u8(a,uint32(l2)+144)=uint8(X)
c=0
goto a
p:if l1==0{goto e
}
D=int32(*_u8(a,uint32(l1)+1075))
if D&64==0{goto e
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto u
}
v:F= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(b)+48)=F
Fn24489(m,l1,8723363,b+48)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
e:f= *_i32(a,uint32(l0)+12)
if f==0{goto d
}
switch int32(1){case 0:goto w
case 1:goto x
case 2:goto y
default:}
d:L= *_i32(a,uint32(l1)+2164)
*_i32(a,uint32(l1)+2164)=L|8
c=56
goto a
u:E= *_i32(a,uint32(p)+4)
if E<=0{goto e
}
goto v
b:return 0
y:J=Fn24323(m,f)
a=m.M
if J!=0{goto d
}
K= *_i32(a,uint32(f)+440)
*_i32(a,uint32(f)+440)=K|4
goto d
x:I= *_i32(a,uint32(f)+440)
*_i32(a,uint32(f)+440)=I|4
goto d
w:H= *_i32(a,uint32(f)+440)
*_i32(a,uint32(f)+440)=H& -5
goto d
f:Y= *_i32(a,uint32(l2)+140)
if uint32(g)<=13{goto z
}
s=8707918
A: *_i32(a,uint32(b)+76)=s
*_i32(a,uint32(b)+72)=g
if d&8!=0{goto B
}
t=8785484
C: *_i32(a,uint32(b)+68)=t
*_i32(a,uint32(b)+64)=Y
Fn24486(m,l1,9522159,b- -64)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *_i32(a,uint32(l2)+128)
if ab!=0{c=92
goto a
}
aI= *_i64(a,uint32(l1)+136)
if aI==0{goto D
}
u=18
E:c=u
goto a
q:if l0==0{h=d
goto c
}
P= *_i32(a,uint32(q)+4)
if 0<P{goto r
}
h=d
goto c
s:T= *_i32(a,uint32(g<<2)+uint32(_consts[95]))
r=T
goto t
z:Z= *_i32(a,uint32(g<<2)+uint32(_consts[95]))
s=Z
goto A
B:t=8654641
goto C
D:u=16
goto E
j:ac= *_i32(a,uint32(l2)+140)
*_i32(a,uint32(b))=ac
Fn24486(m,l1,8645362,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
c=92
goto a
k:l=b+96
*_i32(a,uint32(l)+12)=65536
*_i32(a,uint32(l)+8)=0
*_i64(a,uint32(l))=0
af= *_i32(a,uint32(j)+4)
if af==0{goto g
}
k=o
F:ag= *_i32(a,uint32(j)+4)
if uint32(k)<uint32(ag){goto G
}
i=0
H:if i==0{goto g
}
n=b+96
aj= *_i32(a,uint32(n)+4)
if aj!=0{goto I
}
J: *_i32(a,uint32(n)+4)=0
am= *_i32(a,uint32(i)+8)
an= *_i32(a,uint32(i))
ao= *_i32(a,uint32(i)+12)
ap= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b)+44)=ap
*_i32(a,uint32(b)+40)=ao
*_i32(a,uint32(b)+36)=an
*_i32(a,uint32(b)+32)=am
v=Fn25396(m,b+96,9834596,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if v!=0{A=v
goto h
}
w=b+96
ar= *_i32(a,uint32(w))
as= *_i32(a,uint32(w)+4)
Fn24485(m,l1,1,ar,as)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
x=b+96
au= *_i32(a,uint32(x))
av= *_i32(a,uint32(x)+4)
y=Fn25019(m,l1,68,au,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if y!=0{A=y
goto h
}
z=k+1
ax= *_i32(a,uint32(j)+4)
if!(uint32(ax)<=uint32(z)){k=z
goto F
}
g:Fn25153(m,b+96)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
goto l
K:Fn25153(m,b+96)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
e=A
goto m
G:ah= *_i32(a,uint32(j))
ai= *_i32(a,uint32(ah+k<<2))
i=ai
goto H
I:ak= *_i32(a,uint32(n))
al=0
*_u8(a,uint32(ak))=uint8(al)
goto J
h:goto K
n:if l0==0{c=e
goto a
}
aD= *_i32(a,uint32(B)+4)
if 0<aD{goto o
}
c=e
goto a
}
func Fn24844(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var am,e,an,ao,C,ap,aq,ar,as,D,at,au,av,aw,E,ax int32
var ay,b,az,F,aA,aB,j,aC,k,aD,G,H,I,J,l,K int32
var L,aE,u,N,aF,v,aG,aH,O,n,g,P,Q,aI,w,R int32
var S,T,U,V,W,X,Y,d,aJ,o,aK,aL,aM,p,Z,x int32
var aa,aN,aO,aP,aQ,ab,q,h,aR,aS,ac,r,aT,ad,ae,y int32
var f,z,i,af,A,ag,ah,s,t,ai,aj,aU,ak,aV,al,aW int32
var aX,aY,B,aZ,c int32
am=m.G0
e=am-16
m.G0=e
an=int32(*_u8(a,uint32(l1)+155))
ao=an&235
*_u8(a,uint32(l1)+155)=uint8(ao)
*_i32(a,uint32(e)+12)=0
C=l1+104
ap= *_i32(a,uint32(l1)+104)
if ap!=0{goto k
}
l:aw= *_i32(a,uint32(l2))
E=Fn24527(m,aw,0,C,e+12,3)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if E!=0{goto m
}
b= *_i32(a,uint32(C))
az=int32(*_u8(a,uint32(l0)+1061))
switch az-2{case 0:goto n
case 1:goto o
default:}
I=1
J=b
p:l=I-1
K=47
L=Fn37989(m,J,K)
a=m.M
aE=int32(*_u8(a,uint32(L)))
if aE==K{goto q
}
u=0
r:if u!=0{I=l
J=u+1
goto p
}
N=0-l
if 999<uint32(N){goto s
}
if l!=0{goto t
}
if b==0{goto c
}
d=b
d:aJ=int32(*_u8(a,uint32(d)))
if aJ==0{goto c
}
*_i32(a,uint32(l1)+100)=d
p=d
f:Z=int32(*_u8(a,uint32(l1)+155))
x=Z& -9
*_u8(a,uint32(l1)+155)=uint8(x)
aa=int32(*_u8(a,uint32(l0)+1061))
if aa!=2{goto g
}
aN=int32(*_u8(a,uint32(b)))
if aN!=47{goto g
}
aO=Z|8
*_u8(a,uint32(l1)+155)=uint8(aO)
c=0
a:m.G0=e+16
return c
k:aq= *_i32(a,uint32(l1)+108)
ar= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[ar].(func(*base.Module,int32))(m,aq)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
D=0
*_u16(a,uint32(l1)+148)=uint16(D)
*_i32(a,uint32(l1)+108)=D
at= *_i32(a,uint32(l1)+104)
au= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[au].(func(*base.Module,int32))(m,at)
a=m.M
av=m.ExcPending
if av==0{*_i64(a,uint32(l1)+100)=0
goto l
}
b:return 0
m:Fn24486(m,l0,8553330,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
c=E
goto a
c:o=0
*_i32(a,uint32(l1)+100)=o
aK=int32(*_u8(a,uint32(l0)+2166))
if aK&1==o{p=o
goto f
}
aL= *_i32(a,uint32(l2)+8)
if aL!=0{p=o
goto f
}
Fn24486(m,l0,8934969,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
c=3
goto a
o:aB=Fn37997(m,b)
a=m.M
j=Fn37984(m,b,47,aB+1)
a=m.M
if j==0{d=b
goto d
}
aC= *(*int32)(unsafe.Add(a,_consts[97]))
k=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,1,8)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
*_i32(a,uint32(l1)+108)=k
if k==0{goto u
}
*_i32(a,uint32(k))=0
G=1
*_u16(a,uint32(l1)+148)=uint16(G)
if j==b{goto v
}
H=j-b
w: *_i32(a,uint32(k)+4)=H
d=j+1
goto d
n:F= *_i32(a,uint32(e)+12)
if F==0{goto c
}
aA=int32(*_u8(a,uint32(F+b-1)))
if aA!=47{d=b
goto d
}
goto c
u:c=27
goto a
v:H=G
goto w
q:u=L
goto r
s:c=3
goto a
t:aF= *(*int32)(unsafe.Add(a,_consts[97]))
v=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,N,8)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
*_i32(a,uint32(l1)+108)=v
if v==0{goto x
}
aH=int32(*_u16(a,uint32(l1)+148))
O=l
n=b
g=aH
y:P=47
Q=Fn37989(m,n,P)
a=m.M
aI=int32(*_u8(a,uint32(Q)))
if aI==P{goto z
}
w=0
A:R=w-n
if R==0{goto B
}
S=R
C:T=g+1
*_u16(a,uint32(l1)+148)=uint16(T)
U=v+g&65535<<3
*_i32(a,uint32(U)+4)=S
*_i32(a,uint32(U))=n-b
V=T
D:W=1
X=w+W
Y=O+W
if Y!=0{O=Y
n=X
g=V
goto y
}
d=X
goto d
x:c=27
goto a
z:w=Q
goto A
B:if g&65535!=0{V=g
goto D
}
S=1
goto C
g:aP= *_i32(a,uint32(l0)+16)
aQ=int32(*_u8(a,uint32(aP)+440))
if aQ&8==0{q=9844351
goto h
}
ab= *_i32(a,uint32(l1)+112)
if ab!=0{q=ab
goto h
}
c=0
goto a
h:h=0
if aa!=2{goto E
}
r=h
F:aT=Fn37997(m,q)
a=m.M
if aT!=r{c=h
goto a
}
if b==0{c=h
goto a
}
if r==0{goto G
}
ad=int32(*_u8(a,uint32(b)))
if ad==0{goto H
}
ae=1
y=b+ae
f=q
z=r-ae
i=ad
I:af=int32(*_u8(a,uint32(f)))
if i!=af{s=f
t=i
goto e
}
if af==0{s=f
t=i
goto e
}
if z==0{s=f
t=i
goto e
}
A=1
ag=f+A
ah=int32(*_u8(a,uint32(y)))
if ah!=0{y=y+A
f=ag
z=z-A
i=ah
goto I
}
s=ag
t=0
e:ai=s
aj=t
J:aU=int32(*_u8(a,uint32(ai)))
ak=aj-aU
K:if ak!=0{c=h
goto a
}
aV=int32(*_u8(a,uint32(l0)+1075))
if aV&64==0{B=x
goto i
}
al= *_i32(a,uint32(l0)+2064)
if al!=0{goto L
}
j:Fn24489(m,l0,8669173,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY=int32(*_u8(a,uint32(l1)+155))
B=aY
i:aZ=B|8
*_u8(a,uint32(l1)+155)=uint8(aZ)
c=h
goto a
E:aR= *_i32(a,uint32(e)+12)
if p!=0{goto M
}
ac=0
N:r=aR-ac
goto F
M:aS=Fn37997(m,p)
a=m.M
ac=aS
goto N
G:ak=0
goto K
H:ai=q
aj=0
goto J
L:aW= *_i32(a,uint32(al)+4)
if aW<=0{B=x
goto i
}
goto j
goto j
}
func Fn24942(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var r,a,e,s,t,g,u,h,v,d,w,i,x,y,j,z int32
var f,A,B,C,D,E,F,G,H,I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,k,aA,l,n,aB,aC,o,aD,p,q,c int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=E,H,K,O,R,U,X,aa,ad,ag,aj,am,ap,as,av,ay
r=m.G0
a=r-336
m.G0=a
e=Fn25192(m,l1,8746280)
b=m.M
s=m.ExcPending
if s!=0{goto a
}
if e==0{goto c
}
t= *(*int32)(unsafe.Add(b,uint32(l0)+2092))
if t==0{goto d
}
d=Fn24927(m)
b=m.M
w=m.ExcPending
if w!=0{goto a
}
if d==0{goto e
}
i= *(*int32)(unsafe.Add(b,uint32(e)+120))
x=Fn37997(m,i)
b=m.M
Fn24928(m,d,i,x)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
j= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if j!=0{goto f
}
f=9844351
g:A=Fn37997(m,f)
b=m.M
Fn24928(m,d,f,A)
b=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn24929(m,d,a+320)
b=m.M
C=m.ExcPending
if C!=0{goto a
}
D=int32(*(*uint8)(unsafe.Add(b,uint32(a)+320)))
*(*int32)(unsafe.Add(b,uint32(a)+256))=D
E=Fn24725(m,a+272,3,8432604,a+256)
b=m.M
F=m.ExcPending
if F!=0{goto a
}
G=int32(*(*uint8)(unsafe.Add(b,uint32(a)+321)))
*(*int32)(unsafe.Add(b,uint32(a)+240))=G
H=Fn24725(m,a+272|2,3,8432604,a+240)
b=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*(*uint8)(unsafe.Add(b,uint32(a)+322)))
*(*int32)(unsafe.Add(b,uint32(a)+224))=J
K=Fn24725(m,a+272|4,3,8432604,a+224)
b=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*(*uint8)(unsafe.Add(b,uint32(a)+323)))
*(*int32)(unsafe.Add(b,uint32(a)+208))=N
O=Fn24725(m,a+272|6,3,8432604,a+208)
b=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+324)))
*(*int32)(unsafe.Add(b,uint32(a)+192))=Q
R=Fn24725(m,a+272|8,3,8432604,a+192)
b=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*(*uint8)(unsafe.Add(b,uint32(a)+325)))
*(*int32)(unsafe.Add(b,uint32(a)+176))=T
U=Fn24725(m,a+272|10,3,8432604,a+176)
b=m.M
V=m.ExcPending
if V!=0{goto a
}
W=int32(*(*uint8)(unsafe.Add(b,uint32(a)+326)))
*(*int32)(unsafe.Add(b,uint32(a)+160))=W
X=Fn24725(m,a+272|12,3,8432604,a+160)
b=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*(*uint8)(unsafe.Add(b,uint32(a)+327)))
*(*int32)(unsafe.Add(b,uint32(a)+144))=Z
aa=Fn24725(m,a+272|14,3,8432604,a+144)
b=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*(*uint8)(unsafe.Add(b,uint32(a)+328)))
*(*int32)(unsafe.Add(b,uint32(a)+128))=ac
ad=Fn24725(m,a+288,3,8432604,a+128)
b=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*(*uint8)(unsafe.Add(b,uint32(a)+329)))
*(*int32)(unsafe.Add(b,uint32(a)+112))=af
ag=Fn24725(m,a+290,3,8432604,a+112)
b=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*(*uint8)(unsafe.Add(b,uint32(a)+330)))
*(*int32)(unsafe.Add(b,uint32(a)+96))=ai
aj=Fn24725(m,a+292,3,8432604,a+96)
b=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*(*uint8)(unsafe.Add(b,uint32(a)+331)))
*(*int32)(unsafe.Add(b,uint32(a)+80))=al
am=Fn24725(m,a+294,3,8432604,a+80)
b=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=int32(*(*uint8)(unsafe.Add(b,uint32(a)+332)))
*(*int32)(unsafe.Add(b,uint32(a)+64))=ao
ap=Fn24725(m,a+296,3,8432604,a- -64)
b=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=int32(*(*uint8)(unsafe.Add(b,uint32(a)+333)))
*(*int32)(unsafe.Add(b,uint32(a)+48))=ar
as=Fn24725(m,a+298,3,8432604,a+48)
b=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*(*uint8)(unsafe.Add(b,uint32(a)+334)))
*(*int32)(unsafe.Add(b,uint32(a)+32))=au
av=Fn24725(m,a+300,3,8432604,a+32)
b=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=int32(*(*uint8)(unsafe.Add(b,uint32(a)+335)))
*(*int32)(unsafe.Add(b,uint32(a)+16))=ax
ay=Fn24725(m,a+302,3,8432604,a+16)
b=m.M
az=m.ExcPending
if az!=0{goto a
}
k= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if k!=0{goto h
}
l=9844351
i: *(*int32)(unsafe.Add(b,uint32(a)))=l
*(*int32)(unsafe.Add(b,uint32(a)+4))=a+272
n=Fn24833(m,l0,e,8612865,a)
b=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if n!=0{c=n
goto b
}
aC= *(*int32)(unsafe.Add(b,uint32(l0)+16))
o=Fn25192(m,aC,8746280)
b=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if o==0{goto j
}
p=o
q=6
k: *(*int32)(unsafe.Add(b,uint32(p)+88))=q
j:c=0
b:m.G0=a+336
return c
a:return 0
c:c=2
goto b
d:g=0
u= *(*int32)(unsafe.Add(b,uint32(l0)+16))
h=Fn25192(m,u,8746280)
b=m.M
v=m.ExcPending
if v!=0{goto a
}
if h!=0{p=h
q=g
goto k
}
c=g
goto b
e:c=27
goto b
f:z= *(*int32)(unsafe.Add(b,uint32(j)+4))
f=z
goto g
h:aA= *(*int32)(unsafe.Add(b,uint32(k)))
l=aA
goto i
}
func Fn25506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,v,w,af,ag,d,B,ah,ai,aj,ak,al,C,am,D,E int32
var h,F,e,G,an,ao,ap,aq,ar,H,as,I,J,i,j,K int32
var o,at,L,N,au,av,p,O,q,k,c,b,aw,P,Q,ax int32
var ay,x,f,az,R,aA,aB,aC,aD,l,S,aE,y,aF,aG,aH int32
var aI,aJ,aK,aL,z,T,r,U,aM,V,aN,s,W,aO,X,aP int32
var t,Y,aQ,Z,aR,aa,u,aS,ab,aT,ac,ad,ae,g,aU int32
var n int64
A=l1
v=int32(*_u8(a,uint32(l0)+1622))
w=A&1
if w!=0{goto l
}
F= -501
if l3!=0{goto m
}
n:J=1
o:i=J
e:if i==0{g=F
goto b
}
if l3==0{q=v
k=1
goto g
}
j=l2
K=l3
o=v
p:at= *_i32(a,uint32(j))
if at!=9{p=o
goto h
}
L=255
N=o&L
if N==L{goto q
}
av= *_i32(a,uint32(j+4))
if av!=N{g=F
goto b
}
p=o
h:O=K-1
if O!=0{j=j+8
K=O
o=p
goto p
}
q=p
k=0
g:c=l0+1332
b=Fn25565(m,c,96)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if b==0{g= -901
goto b
}
P=0
if k!=0{x=P
goto i
}
Q=Fn25457(m,l2,l3,c)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if Q!=0{x=Q
goto i
}
Fn25566(m,c,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
return-901
r:Fn37790(m,9513187,9125777,7718,8575498)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:return g
l:if l3!=0{g= -501
goto b
}
af= *_i32(a,uint32(l0)+1460)
ag= *_i32(a,uint32(l0)+1464)
if uint32(ag)<=uint32(af){g= -904
goto b
}
if l3!=0{goto s
}
t:E=1
u:h=E
f:if h==0{g= -501
goto b
}
q=v
k=1
goto g
s:d=l2
B=l3
v:ah= *_i32(a,uint32(d))
switch ah-2{case 0:goto w
default:case 2:goto x
case 3:goto y
case 6:goto z
case 7:goto A
}
c:D=B-1
if D!=0{d=d+8
B=D
goto v
}
goto t
x:C=0
am= *_i32(a,uint32(d+4))
if am<C{E=C
goto u
}
goto c
A:al= *_i32(a,uint32(d+4))
if uint32(al)<=1{goto c
}
h=0
goto f
z:ak= *_i32(a,uint32(d+4))
if uint32(ak)<2{goto c
}
h=0
goto f
y:aj= *_i32(a,uint32(d+4))
if 4278206464<=uint32(aj-16777216){goto c
}
h=0
goto f
w:ai= *_i32(a,uint32(d+4))
if uint32(ai)<2{goto c
}
h=0
goto f
m:e=l2
G=l3
B:an= *_i32(a,uint32(e))
switch an-2{case 0:goto C
default:case 2:goto D
case 3:goto E
case 6:goto F
case 7:goto G
}
d:I=G-1
if I!=0{e=e+8
G=I
goto B
}
goto n
D:H=0
as= *_i32(a,uint32(e+4))
if as<H{J=H
goto o
}
goto d
G:ar= *_i32(a,uint32(e+4))
if uint32(ar)<=1{goto d
}
i=0
goto e
F:aq= *_i32(a,uint32(e+4))
if uint32(aq)<2{goto d
}
i=0
goto e
E:ap= *_i32(a,uint32(e+4))
if 4278206464<=uint32(ap-16777216){goto d
}
i=0
goto e
C:ao= *_i32(a,uint32(e+4))
if uint32(ao)<2{goto d
}
i=0
goto e
q:au= *_i32(a,uint32(j+4))
p=au
goto h
a:return 0
i:if w==0{goto H
}
l=P
I:n=0
*_i64(a,uint32(b)+85)=n
*_i64(a,uint32(b)+80)=n
*_i64(a,uint32(b)+72)=n
*_i64(a,uint32(b)+64)=n
*_i64(a,uint32(b)+56)=n
*_i32(a,uint32(b)+16)=x
*_i32(a,uint32(b)+12)=l3
S=0
*_u16(a,uint32(b)+10)=uint16(S)
*_u8(a,uint32(b)+9)=uint8(A)
aE=4
*_u8(a,uint32(b)+8)=uint8(aE)
*_i32(a,uint32(b)+4)=S
*_i32(a,uint32(b))=l3*6
y=Fn25482(m,l0,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if y!=0{goto J
}
if w!=0{goto K
}
z=l0+1356
L:T= *_i32(a,uint32(z))
if T!=0{z=T
goto L
}
*_i32(a,uint32(z))=l
M:if k!=0{goto j
}
r=l3<<3+l2-8
U=l3
N:aM= *_i32(a,uint32(r))
if aM!=3{goto O
}
aN= *_i32(a,uint32(r+4))
*_i32(a,uint32(l0)+1608)=aN
P:s=l3<<3+l2-8
W=l3
Q:aO= *_i32(a,uint32(s))
if aO!=2{goto R
}
aP= *_i32(a,uint32(s+4))
*_u8(a,uint32(l0)+1620)=uint8(aP)
S:t=l3<<3+l2-8
Y=l3
T:aQ= *_i32(a,uint32(t))
if aQ!=8{goto U
}
aR= *_i32(a,uint32(t+4))
*_u8(a,uint32(l0)+1621)=uint8(aR)
V:aa=l3
u=l3<<3+l2-8
W:aS= *_i32(a,uint32(u))
if aS!=6{goto X
}
aT= *_i32(a,uint32(u+4))
*_i32(a,uint32(l0)+1612)=aT
j:ac=0
ad=255
if q&ad!=ad{goto Y
}
ae=ac
Z: *_u8(a,uint32(l0)+1622)=uint8(ae)
g=ac
goto b
H:f=Fn25565(m,c,12)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if f!=0{goto aa
}
ab:Fn25566(m,c,x)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn25566(m,c,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
return-901
k: *_i32(a,uint32(f))=0
*_i32(a,uint32(f)+8)=l3
l=f
goto I
ac: *_i32(a,uint32(f)+4)=0
goto k
aa:if k!=0{goto ac
}
R=Fn25457(m,l2,l3,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(f)+4)=R
if R!=0{goto k
}
Fn25566(m,c,f)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto ab
J:if-900<=y{goto r
}
if l!=0{goto ad
}
ae:Fn25449(m,b,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn25566(m,c,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
return y
ad:aG= *_i32(a,uint32(l)+4)
Fn25566(m,c,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn25566(m,c,l)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto ae
K:aL= *_i32(a,uint32(l0)+1460)
*_i32(a,uint32(l0)+1460)=aL+1
goto M
O:V=U-1
if V!=0{r=r-8
U=V
goto N
}
goto P
R:X=W-1
if X!=0{s=s-8
W=X
goto Q
}
goto S
U:Z=Y-1
if Z!=0{t=t-8
Y=Z
goto T
}
goto V
X:ab=aa-1
if ab!=0{aa=ab
u=u-8
goto W
}
goto j
Y:ae=q
goto Z
}
func Fn25738(m*base.Module,l0 int32,l1 int32){a:=m.M
var e6,b,d4,d5,eb,e7,d6,ec,d7,d8,e8,e9,ed,d9,ee,fa int32
var ef,ea,fb,eg,eh,ei,ej,fc,fd,fe,ff,fg,fh,fi,fj,fk int32
var fl,fm,fn,fo,fp,fq,fr,aE,q,c,fs,r,ft,s,fu,t int32
var u,fv,fw,fx,aF,fy,fz,fA,fB,aG,fC,fD,fE,fF,aH,fG int32
var fH,fI,fJ,aI,fK,fL,fM,fN,aJ,fO,fP,fQ,fR,aK,fS,fT int32
var fU,fV,aL,fW,fX,fY,fZ,aM,f0,f1,f2,f3,aN,f4,f5,f6 int32
var f7,aO,f8,f9,ga,gb,aP,gc,gd,ge,gf,aQ,gg,gh,gi,gj int32
var aR,gk,gl,gm,gn,aS,gp,gq,gr,gs,aT,gt,gu,gv,gw,gx int32
var gy,ek,el,em,en,gz,gA,gB,gC,gD,gE,gF,gG,gH,gI,gJ int32
var gK,gL,gM,gN,aU,v,d,gO,w,gP,x,gQ,y,z,gR,gS int32
var aV,gT,gU,gV,gW,aW,gX,gY,gZ,g0,aX,g1,g2,g3,g4,aY int32
var g5,g6,g7,g8,aZ,g9,ha,hb,hc,a0,hd,he,hf,hg,a1,hh int32
var hi,hj,hk,a2,hl,hm,hn,ho,a3,hp,hq,hr,hs,a4,ht,hu int32
var hv,hw,a5,hx,hy,hz,hA,a6,hB,hC,hD,hE,a7,hF,hG,hH int32
var hI,a8,hJ,hK,hL,hM,a9,hN,hO,hP,hQ,hR,hS,eo,ep,eq int32
var er,hT,hU,hV,hW,hX,hY,hZ,h0,h1,h2,h3,h4,h5,h6,ba int32
var A,e,h7,B,h8,C,h9,D,E,ia,ib,ic,bb,id,ie,ig int32
var ih,bc,ii,ij,ik,il,bd,im,in,io,ip,be,iq,ir,is,it int32
var bf,iu,iv,iw,ix,bg,iy,iz,iA,iB,bh,iC,iD,iE,iF,bi int32
var iG,iH,iI,iJ,bj,iK,iL,iM,iN,bk,iO,iP,iQ,iR,bl,iS int32
var iT,iU,iV,bm,iW,iX,iY,iZ,bn,i0,i1,i2,i3,bo,i4,i5 int32
var i6,i7,bp,i8,i9,ja,jb,jc,jd,es,et,eu,ev,je,jf,jg int32
var jh,ji,jj,jk,jl,jm,jn,jo,jp,jq,jr,bq,F,f,js,G int32
var jt,H,ju,I,J,jv,jw,jx,br,jy,jz,jA,jB,bs,jC,jD int32
var jE,jF,bt,jG,jH,jI,jJ,bu,jK,jL,jM,jN,bv,jO,jP,jQ int32
var jR,bw,jS,jT,jU,jV,bx,jW,jX,jY,jZ,by,j0,j1,j2,j3 int32
var bz,j4,j5,j6,j7,bA,j8,j9,ka,kb,bB,kc,kd,ke,kf,bC int32
var kg,kh,ki,kj,bD,kk,kl,km,kn,bE,ko,kp,kq,kr,bF,ks int32
var kt,ku,kv,kw,kx,ew,ex,ey,ez,ky,kz,kA,kB,kC,kD,kE int32
var kF,kG,kH,kI,kJ,kK,kL,bG,K,g,kM,L,kN,N,kO,O int32
var P,kP,kQ,kR,bH,kS,kT,kU,kV,bI,kW,kX,kY,kZ,bJ,k0 int32
var k1,k2,k3,bK,k4,k5,k6,k7,bL,k8,k9,la,lb,bM,lc,ld int32
var le,lf,bN,lg,lh,li,lj,bO,lk,ll,lm,ln,bP,lo,lp,lq int32
var lr,bQ,ls,lt,lu,lv,bR,lw,lx,ly,lz,bS,lA,lB,lC,lD int32
var bT,lE,lF,lG,lH,bU,lI,lJ,lK,lL,bV,lM,lN,lO,lP,lQ int32
var lR,eA,eB,eC,eD,lS,lT,lU,lV,lW,lX,lY,lZ,l2,l3,l4 int32
var l5,l6,l7,bW,Q,h,l8,R,l9,S,ma,T,U,mb,mc,md int32
var bX,me,mf,mg,mh,bY,mi,mj,mk,ml,bZ,mm,mn,mo,mp,b0 int32
var mq,mr,ms,mt,b1,mu,mv,mw,mx,b2,my,mz,mA,mB,b3,mC int32
var mD,mE,mF,b4,mG,mH,mI,mJ,b5,mK,mL,mM,mN,b6,mO,mP int32
var mQ,mR,b7,mS,mT,mU,mV,b8,mW,mX,mY,mZ,b9,m0,m1,m2 int32
var m3,ca,m4,m5,m6,m7,cb,m8,m9,na,nb,nc,nd,eE,eF,eG int32
var eH,ne,nf,ng,nh,ni,nj,nk,nl,nm,nn,no,np,nq,nr,cc int32
var V,i,ns,W,nt,X,nu,Y,Z,nv,nw,nx,cd,ny,nz,nA int32
var nB,ce,nC,nD,nE,nF,cf,nG,nH,nI,nJ,cg,nK,nL,nM,nN int32
var ch,nO,nP,nQ,nR,ci,nS,nT,nU,nV,cj,nW,nX,nY,nZ,ck int32
var n0,n1,n2,n3,cl,n4,n5,n6,n7,cm,n8,n9,oa,ob,cn,oc int32
var od,oe,of,co,og,oh,oi,oj,cp,ok,ol,om,on,cq,oo,op int32
var oq,or,cr,os,ot,ou,ov,ow,ox,eI,eJ,eK,eL,oy,oz,oA int32
var oB,oC,oD,oE,oF,oG,oH,oI,oJ,oK,oL,cs,aa,j,oM,ab int32
var oN,ac,oO,ad,ae,oP,oQ,oR,ct,oS,oT,oU,oV,cu,oW,oX int32
var oY,oZ,cv,o0,o1,o2,o3,cw,o4,o5,o6,o7,cx,o8,o9,pa int32
var pb,cy,pc,pd,pe,pf,cz,pg,ph,pi,pj,cA,pk,pl,pm,pn int32
var cB,po,pp,pq,pr,cC,ps,pt,pu,pv,cD,pw,px,py,pz,cE int32
var pA,pB,pC,pD,cF,pE,pF,pG,pH,cG,pI,pJ,pK,pL,cH,pM int32
var pN,pO,pP,pQ,pR,eM,eN,eO,eP,pS,pT,pU,pV,pW,pX,pY int32
var pZ,p0,p1,p2,p3,p4,p5,cI,af,k,p6,ag,p7,ah,p8,ai int32
var aj,p9,qa,qb,cJ,qc,qd,qe,qf,cK,qg,qh,qi,qj,cL,qk int32
var ql,qm,qn,cM,qo,qp,qq,qr,cN,qs,qt,qu,qv,cO,qw,qx int32
var qy,qz,cP,qA,qB,qC,qD,cQ,qE,qF,qG,qH,cR,qI,qJ,qK int32
var qL,cS,qM,qN,qO,qP,cT,qQ,qR,qS,qT,cU,qU,qV,qW,qX int32
var cV,qY,qZ,q0,q1,cW,q2,q3,q4,q5,cX,q6,q7,q8,q9,ra int32
var rb,rc,rd,d0,eQ,eR,eS,re,rf,rg,rh,ri,rj,rk,rl,rm int32
var rn,ro,rp,rq,rr,rs,rt,cY,ak,l,ru,al,rv,am,rw,an int32
var ao,rx,ry,rz,cZ,rA,rB,rC,rD,c0,rE,rF,rG,rH,c1,rI int32
var rJ,rK,rL,c2,rM,rN,rO,rP,c3,rQ,rR,rS,rT,c4,rU,rV int32
var rW,rX,c5,rY,rZ,r0,r1,c6,r2,r3,r4,r5,c7,r6,r7,r8 int32
var r9,c8,sa,sb,sc,sd,c9,se,sf,sg,sh,da,si,sj,sk,sl int32
var db,sm,sn,so,sp,dc,sq,sr,ss,st,dd,su,sv,sw,sx,sy int32
var sz,sA,sB,eT,d1,eU,eV,eW,sC,sD,sE,sF,sG,sH,sI,sJ int32
var sK,sL,sM,sN,sO,sP,sQ,sR,de,ap,n,sS,aq,sT,ar,sU int32
var as,at,sV,sW,sX,df,sY,sZ,s0,s1,dg,s2,s3,s4,s5,dh int32
var s6,s7,s8,s9,di,ta,tb,tc,td,dj,te,tf,tg,th,dk,ti int32
var tj,tk,tl,dl,tm,tn,to,tp,dm,tq,tr,ts,tt,dn,tu,tv int32
var tw,tx,do,ty,tz,tA,tB,dp,tC,tD,tE,tF,dq,tG,tH,tI int32
var tJ,dr,tK,tL,tM,tN,ds,tO,tP,tQ,tR,dt,tS,tT,tU,tV int32
var tW,tX,tY,tZ,eX,d2,eY,eZ,e0,t0,t1,t2,t3,t4,t5,t6 int32
var t7,t8,t9,ua,ub,uc,ud,ue,uf,du,au,o,ug,av,uh,aw int32
var ui,ax,ay,uj,uk,ul,dv,um,un,uo,up,dw,uq,ur,us,ut int32
var dx,uu,uv,uw,ux,dy,uy,uz,uA,uB,dz,uC,uD,uE,uF,dA int32
var uG,uH,uI,uJ,dB,uK,uL,uM,uN,dC,uO,uP,uQ,uR,dD,uS int32
var uT,uU,uV,dE,uW,uX,uY,uZ,dF,u0,u1,u2,u3,dG,u4,u5 int32
var u6,u7,dH,u8,u9,va,vb,dI,vc,vd,ve,vf,dJ,vg,vh,vi int32
var vj,vk,vl,vm,vn,e1,d3,e2,e3,e4,vo,vp,vq,vr,vs,vt int32
var vu,vv,vw,vx,vy,vz,vA,vB,vC,vD,dK,az,p,vE,aA,vF int32
var aB,vG,aC,aD,vH,vI,vJ,dL,vK,vL,vM,vN,dM,vO,vP,vQ int32
var vR,dN,vS,vT,vU,vV,dO,vW,vX,vY,vZ,dP,v0,v1,v2,v3 int32
var dQ,v4,v5,v6,v7,dR,v8,v9,wa,wb,dS,wc,wd,we,wf,dT int32
var wg,wh,wi,wj,dU,wk,wl,wm,wn,dV,wo,wp,wq,wr,dW,ws int32
var wt,wu,wv,dX,ww,wx,wy,wz,dY,wA,wB,wC,wD,dZ,wE,wF int32
var wG,wH,wI,wJ,wK,wL,e5 int32
e6=m.G0
b=e6-16
m.G0=b
d4=4096
d5=0
for{eb=l0+d4
e7= *_i32(a,uint32(eb))
if uint32(d5&65535)<64{d6=d5
}else{d6=0
}
ec=d6+1
if uint32(ec&65535)<64{d7=ec
}else{d7=0
}
d8=65535
e8=int32(*_u8(a,uint32(l1+d7&d8)))
e9=int32(*_u8(a,uint32(l1+d6&d8)))
ed=d7+1
if uint32(ed&d8)<64{d9=ed
}else{d9=0
}
ee=65535
fa=int32(*_u8(a,uint32(l1+d9&ee)))
ef=d9+1
if uint32(ef&ee)<64{ea=ef
}else{ea=0
}
fb=int32(*_u8(a,uint32(l1+ea&65535)))
*_i32(a,uint32(eb))=e7^((e8<<8|e9<<16|fa)<<8|fb)
eg=d4+4
if eg!=4168{d4=eg
d5=ea+1
continue
}
break
break
}
eh=0
*_i32(a,uint32(b)+8)=eh
*_i32(a,uint32(b)+12)=eh
ei=b+12
ej=b+8
fc= *_i32(a,uint32(l0)+uint32(_consts[98]))
fd= *_i32(a,uint32(l0)+uint32(_consts[99]))
fe= *_i32(a,uint32(l0)+uint32(_consts[100]))
ff= *_i32(a,uint32(l0)+uint32(_consts[101]))
fg= *_i32(a,uint32(l0)+uint32(_consts[102]))
fh= *_i32(a,uint32(l0)+uint32(_consts[103]))
fi= *_i32(a,uint32(l0)+uint32(_consts[104]))
fj= *_i32(a,uint32(l0)+uint32(_consts[105]))
fk= *_i32(a,uint32(l0)+uint32(_consts[106]))
fl= *_i32(a,uint32(l0)+uint32(_consts[107]))
fm= *_i32(a,uint32(l0)+uint32(_consts[108]))
fn= *_i32(a,uint32(l0)+uint32(_consts[109]))
fo= *_i32(a,uint32(l0)+uint32(_consts[110]))
fp= *_i32(a,uint32(l0)+uint32(_consts[111]))
fq= *_i32(a,uint32(l0)+uint32(_consts[112]))
fr= *_i32(a,uint32(ei))
aE=fq^fr
q=14
c=1020
fs= *_i32(a,uint32(l0+int32(uint32(aE)>>(uint(q)%32))&c)+1024)
r=22
ft= *_i32(a,uint32(l0+int32(uint32(aE)>>(uint(r)%32))&c))
s=6
fu= *_i32(a,uint32(l0+int32(uint32(aE)>>(uint(s)%32))&c)+2048)
t=255
u=2
fv= *_i32(a,uint32(l0+aE&t<<(uint(u)%32))+3072)
fw= *_i32(a,uint32(l0)+uint32(_consts[113]))
fx= *_i32(a,uint32(ej))
aF=fs+ft^fu+fv^(fw^fx)
fy= *_i32(a,uint32(l0+int32(uint32(aF)>>(uint(q)%32))&c)+1024)
fz= *_i32(a,uint32(l0+int32(uint32(aF)>>(uint(r)%32))&c))
fA= *_i32(a,uint32(l0+int32(uint32(aF)>>(uint(s)%32))&c)+2048)
fB= *_i32(a,uint32(l0+aF&t<<(uint(u)%32))+3072)
aG=fp^(fy+fz^fA+fB)^aE
fC= *_i32(a,uint32(l0+int32(uint32(aG)>>(uint(q)%32))&c)+1024)
fD= *_i32(a,uint32(l0+int32(uint32(aG)>>(uint(r)%32))&c))
fE= *_i32(a,uint32(l0+int32(uint32(aG)>>(uint(s)%32))&c)+2048)
fF= *_i32(a,uint32(l0+aG&t<<(uint(u)%32))+3072)
aH=fo^(fC+fD^fE+fF)^aF
fG= *_i32(a,uint32(l0+int32(uint32(aH)>>(uint(q)%32))&c)+1024)
fH= *_i32(a,uint32(l0+int32(uint32(aH)>>(uint(r)%32))&c))
fI= *_i32(a,uint32(l0+int32(uint32(aH)>>(uint(s)%32))&c)+2048)
fJ= *_i32(a,uint32(l0+aH&t<<(uint(u)%32))+3072)
aI=fn^(fG+fH^fI+fJ)^aG
fK= *_i32(a,uint32(l0+int32(uint32(aI)>>(uint(q)%32))&c)+1024)
fL= *_i32(a,uint32(l0+int32(uint32(aI)>>(uint(r)%32))&c))
fM= *_i32(a,uint32(l0+int32(uint32(aI)>>(uint(s)%32))&c)+2048)
fN= *_i32(a,uint32(l0+aI&t<<(uint(u)%32))+3072)
aJ=fm^(fK+fL^fM+fN)^aH
fO= *_i32(a,uint32(l0+int32(uint32(aJ)>>(uint(q)%32))&c)+1024)
fP= *_i32(a,uint32(l0+int32(uint32(aJ)>>(uint(r)%32))&c))
fQ= *_i32(a,uint32(l0+int32(uint32(aJ)>>(uint(s)%32))&c)+2048)
fR= *_i32(a,uint32(l0+aJ&t<<(uint(u)%32))+3072)
aK=fl^(fO+fP^fQ+fR)^aI
fS= *_i32(a,uint32(l0+int32(uint32(aK)>>(uint(q)%32))&c)+1024)
fT= *_i32(a,uint32(l0+int32(uint32(aK)>>(uint(r)%32))&c))
fU= *_i32(a,uint32(l0+int32(uint32(aK)>>(uint(s)%32))&c)+2048)
fV= *_i32(a,uint32(l0+aK&t<<(uint(u)%32))+3072)
aL=fk^(fS+fT^fU+fV)^aJ
fW= *_i32(a,uint32(l0+int32(uint32(aL)>>(uint(q)%32))&c)+1024)
fX= *_i32(a,uint32(l0+int32(uint32(aL)>>(uint(r)%32))&c))
fY= *_i32(a,uint32(l0+int32(uint32(aL)>>(uint(s)%32))&c)+2048)
fZ= *_i32(a,uint32(l0+aL&t<<(uint(u)%32))+3072)
aM=fj^(fW+fX^fY+fZ)^aK
f0= *_i32(a,uint32(l0+int32(uint32(aM)>>(uint(q)%32))&c)+1024)
f1= *_i32(a,uint32(l0+int32(uint32(aM)>>(uint(r)%32))&c))
f2= *_i32(a,uint32(l0+int32(uint32(aM)>>(uint(s)%32))&c)+2048)
f3= *_i32(a,uint32(l0+aM&t<<(uint(u)%32))+3072)
aN=fi^(f0+f1^f2+f3)^aL
f4= *_i32(a,uint32(l0+int32(uint32(aN)>>(uint(q)%32))&c)+1024)
f5= *_i32(a,uint32(l0+int32(uint32(aN)>>(uint(r)%32))&c))
f6= *_i32(a,uint32(l0+int32(uint32(aN)>>(uint(s)%32))&c)+2048)
f7= *_i32(a,uint32(l0+aN&t<<(uint(u)%32))+3072)
aO=fh^(f4+f5^f6+f7)^aM
f8= *_i32(a,uint32(l0+int32(uint32(aO)>>(uint(q)%32))&c)+1024)
f9= *_i32(a,uint32(l0+int32(uint32(aO)>>(uint(r)%32))&c))
ga= *_i32(a,uint32(l0+int32(uint32(aO)>>(uint(s)%32))&c)+2048)
gb= *_i32(a,uint32(l0+aO&t<<(uint(u)%32))+3072)
aP=fg^(f8+f9^ga+gb)^aN
gc= *_i32(a,uint32(l0+int32(uint32(aP)>>(uint(q)%32))&c)+1024)
gd= *_i32(a,uint32(l0+int32(uint32(aP)>>(uint(r)%32))&c))
ge= *_i32(a,uint32(l0+int32(uint32(aP)>>(uint(s)%32))&c)+2048)
gf= *_i32(a,uint32(l0+aP&t<<(uint(u)%32))+3072)
aQ=ff^(gc+gd^ge+gf)^aO
gg= *_i32(a,uint32(l0+int32(uint32(aQ)>>(uint(q)%32))&c)+1024)
gh= *_i32(a,uint32(l0+int32(uint32(aQ)>>(uint(r)%32))&c))
gi= *_i32(a,uint32(l0+int32(uint32(aQ)>>(uint(s)%32))&c)+2048)
gj= *_i32(a,uint32(l0+aQ&t<<(uint(u)%32))+3072)
aR=fe^(gg+gh^gi+gj)^aP
gk= *_i32(a,uint32(l0+int32(uint32(aR)>>(uint(q)%32))&c)+1024)
gl= *_i32(a,uint32(l0+int32(uint32(aR)>>(uint(r)%32))&c))
gm= *_i32(a,uint32(l0+int32(uint32(aR)>>(uint(s)%32))&c)+2048)
gn= *_i32(a,uint32(l0+aR&t<<(uint(u)%32))+3072)
aS=fd^(gk+gl^gm+gn)^aQ
gp= *_i32(a,uint32(l0+int32(uint32(aS)>>(uint(q)%32))&c)+1024)
gq= *_i32(a,uint32(l0+int32(uint32(aS)>>(uint(r)%32))&c))
gr= *_i32(a,uint32(l0+int32(uint32(aS)>>(uint(s)%32))&c)+2048)
gs= *_i32(a,uint32(l0+aS&t<<(uint(u)%32))+3072)
aT=fc^(gp+gq^gr+gs)^aR
gt= *_i32(a,uint32(l0+aT&t<<(uint(u)%32))+3072)
gu= *_i32(a,uint32(l0+int32(uint32(aT)>>(uint(s)%32))&c)+2048)
gv= *_i32(a,uint32(l0+int32(uint32(aT)>>(uint(q)%32))&c)+1024)
gw= *_i32(a,uint32(l0+int32(uint32(aT)>>(uint(r)%32))&c))
gx= *_i32(a,uint32(l0)+uint32(_consts[114]))
gy= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(ei))=gy^aT
*_i32(a,uint32(ej))=gx^(gt+(gu^(gv+gw)))^aS
ek= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[112]))=ek
el= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[113]))=el
em=b+12
en=b+8
gz= *_i32(a,uint32(l0)+uint32(_consts[98]))
gA= *_i32(a,uint32(l0)+uint32(_consts[99]))
gB= *_i32(a,uint32(l0)+uint32(_consts[100]))
gC= *_i32(a,uint32(l0)+uint32(_consts[101]))
gD= *_i32(a,uint32(l0)+uint32(_consts[102]))
gE= *_i32(a,uint32(l0)+uint32(_consts[103]))
gF= *_i32(a,uint32(l0)+uint32(_consts[104]))
gG= *_i32(a,uint32(l0)+uint32(_consts[105]))
gH= *_i32(a,uint32(l0)+uint32(_consts[106]))
gI= *_i32(a,uint32(l0)+uint32(_consts[107]))
gJ= *_i32(a,uint32(l0)+uint32(_consts[108]))
gK= *_i32(a,uint32(l0)+uint32(_consts[109]))
gL= *_i32(a,uint32(l0)+uint32(_consts[110]))
gM= *_i32(a,uint32(l0)+uint32(_consts[111]))
gN= *_i32(a,uint32(em))
aU=ek^gN
v=14
d=1020
gO= *_i32(a,uint32(l0+int32(uint32(aU)>>(uint(v)%32))&d)+1024)
w=22
gP= *_i32(a,uint32(l0+int32(uint32(aU)>>(uint(w)%32))&d))
x=6
gQ= *_i32(a,uint32(l0+int32(uint32(aU)>>(uint(x)%32))&d)+2048)
y=255
z=2
gR= *_i32(a,uint32(l0+aU&y<<(uint(z)%32))+3072)
gS= *_i32(a,uint32(en))
aV=gO+gP^gQ+gR^(el^gS)
gT= *_i32(a,uint32(l0+int32(uint32(aV)>>(uint(v)%32))&d)+1024)
gU= *_i32(a,uint32(l0+int32(uint32(aV)>>(uint(w)%32))&d))
gV= *_i32(a,uint32(l0+int32(uint32(aV)>>(uint(x)%32))&d)+2048)
gW= *_i32(a,uint32(l0+aV&y<<(uint(z)%32))+3072)
aW=gM^(gT+gU^gV+gW)^aU
gX= *_i32(a,uint32(l0+int32(uint32(aW)>>(uint(v)%32))&d)+1024)
gY= *_i32(a,uint32(l0+int32(uint32(aW)>>(uint(w)%32))&d))
gZ= *_i32(a,uint32(l0+int32(uint32(aW)>>(uint(x)%32))&d)+2048)
g0= *_i32(a,uint32(l0+aW&y<<(uint(z)%32))+3072)
aX=gL^(gX+gY^gZ+g0)^aV
g1= *_i32(a,uint32(l0+int32(uint32(aX)>>(uint(v)%32))&d)+1024)
g2= *_i32(a,uint32(l0+int32(uint32(aX)>>(uint(w)%32))&d))
g3= *_i32(a,uint32(l0+int32(uint32(aX)>>(uint(x)%32))&d)+2048)
g4= *_i32(a,uint32(l0+aX&y<<(uint(z)%32))+3072)
aY=gK^(g1+g2^g3+g4)^aW
g5= *_i32(a,uint32(l0+int32(uint32(aY)>>(uint(v)%32))&d)+1024)
g6= *_i32(a,uint32(l0+int32(uint32(aY)>>(uint(w)%32))&d))
g7= *_i32(a,uint32(l0+int32(uint32(aY)>>(uint(x)%32))&d)+2048)
g8= *_i32(a,uint32(l0+aY&y<<(uint(z)%32))+3072)
aZ=gJ^(g5+g6^g7+g8)^aX
g9= *_i32(a,uint32(l0+int32(uint32(aZ)>>(uint(v)%32))&d)+1024)
ha= *_i32(a,uint32(l0+int32(uint32(aZ)>>(uint(w)%32))&d))
hb= *_i32(a,uint32(l0+int32(uint32(aZ)>>(uint(x)%32))&d)+2048)
hc= *_i32(a,uint32(l0+aZ&y<<(uint(z)%32))+3072)
a0=gI^(g9+ha^hb+hc)^aY
hd= *_i32(a,uint32(l0+int32(uint32(a0)>>(uint(v)%32))&d)+1024)
he= *_i32(a,uint32(l0+int32(uint32(a0)>>(uint(w)%32))&d))
hf= *_i32(a,uint32(l0+int32(uint32(a0)>>(uint(x)%32))&d)+2048)
hg= *_i32(a,uint32(l0+a0&y<<(uint(z)%32))+3072)
a1=gH^(hd+he^hf+hg)^aZ
hh= *_i32(a,uint32(l0+int32(uint32(a1)>>(uint(v)%32))&d)+1024)
hi= *_i32(a,uint32(l0+int32(uint32(a1)>>(uint(w)%32))&d))
hj= *_i32(a,uint32(l0+int32(uint32(a1)>>(uint(x)%32))&d)+2048)
hk= *_i32(a,uint32(l0+a1&y<<(uint(z)%32))+3072)
a2=gG^(hh+hi^hj+hk)^a0
hl= *_i32(a,uint32(l0+int32(uint32(a2)>>(uint(v)%32))&d)+1024)
hm= *_i32(a,uint32(l0+int32(uint32(a2)>>(uint(w)%32))&d))
hn= *_i32(a,uint32(l0+int32(uint32(a2)>>(uint(x)%32))&d)+2048)
ho= *_i32(a,uint32(l0+a2&y<<(uint(z)%32))+3072)
a3=gF^(hl+hm^hn+ho)^a1
hp= *_i32(a,uint32(l0+int32(uint32(a3)>>(uint(v)%32))&d)+1024)
hq= *_i32(a,uint32(l0+int32(uint32(a3)>>(uint(w)%32))&d))
hr= *_i32(a,uint32(l0+int32(uint32(a3)>>(uint(x)%32))&d)+2048)
hs= *_i32(a,uint32(l0+a3&y<<(uint(z)%32))+3072)
a4=gE^(hp+hq^hr+hs)^a2
ht= *_i32(a,uint32(l0+int32(uint32(a4)>>(uint(v)%32))&d)+1024)
hu= *_i32(a,uint32(l0+int32(uint32(a4)>>(uint(w)%32))&d))
hv= *_i32(a,uint32(l0+int32(uint32(a4)>>(uint(x)%32))&d)+2048)
hw= *_i32(a,uint32(l0+a4&y<<(uint(z)%32))+3072)
a5=gD^(ht+hu^hv+hw)^a3
hx= *_i32(a,uint32(l0+int32(uint32(a5)>>(uint(v)%32))&d)+1024)
hy= *_i32(a,uint32(l0+int32(uint32(a5)>>(uint(w)%32))&d))
hz= *_i32(a,uint32(l0+int32(uint32(a5)>>(uint(x)%32))&d)+2048)
hA= *_i32(a,uint32(l0+a5&y<<(uint(z)%32))+3072)
a6=gC^(hx+hy^hz+hA)^a4
hB= *_i32(a,uint32(l0+int32(uint32(a6)>>(uint(v)%32))&d)+1024)
hC= *_i32(a,uint32(l0+int32(uint32(a6)>>(uint(w)%32))&d))
hD= *_i32(a,uint32(l0+int32(uint32(a6)>>(uint(x)%32))&d)+2048)
hE= *_i32(a,uint32(l0+a6&y<<(uint(z)%32))+3072)
a7=gB^(hB+hC^hD+hE)^a5
hF= *_i32(a,uint32(l0+int32(uint32(a7)>>(uint(v)%32))&d)+1024)
hG= *_i32(a,uint32(l0+int32(uint32(a7)>>(uint(w)%32))&d))
hH= *_i32(a,uint32(l0+int32(uint32(a7)>>(uint(x)%32))&d)+2048)
hI= *_i32(a,uint32(l0+a7&y<<(uint(z)%32))+3072)
a8=gA^(hF+hG^hH+hI)^a6
hJ= *_i32(a,uint32(l0+int32(uint32(a8)>>(uint(v)%32))&d)+1024)
hK= *_i32(a,uint32(l0+int32(uint32(a8)>>(uint(w)%32))&d))
hL= *_i32(a,uint32(l0+int32(uint32(a8)>>(uint(x)%32))&d)+2048)
hM= *_i32(a,uint32(l0+a8&y<<(uint(z)%32))+3072)
a9=gz^(hJ+hK^hL+hM)^a7
hN= *_i32(a,uint32(l0+a9&y<<(uint(z)%32))+3072)
hO= *_i32(a,uint32(l0+int32(uint32(a9)>>(uint(x)%32))&d)+2048)
hP= *_i32(a,uint32(l0+int32(uint32(a9)>>(uint(v)%32))&d)+1024)
hQ= *_i32(a,uint32(l0+int32(uint32(a9)>>(uint(w)%32))&d))
hR= *_i32(a,uint32(l0)+uint32(_consts[114]))
hS= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(em))=hS^a9
*_i32(a,uint32(en))=hR^(hN+(hO^(hP+hQ)))^a8
eo= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[111]))=eo
ep= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[110]))=ep
eq=b+12
er=b+8
hT= *_i32(a,uint32(l0)+uint32(_consts[98]))
hU= *_i32(a,uint32(l0)+uint32(_consts[99]))
hV= *_i32(a,uint32(l0)+uint32(_consts[100]))
hW= *_i32(a,uint32(l0)+uint32(_consts[101]))
hX= *_i32(a,uint32(l0)+uint32(_consts[102]))
hY= *_i32(a,uint32(l0)+uint32(_consts[103]))
hZ= *_i32(a,uint32(l0)+uint32(_consts[104]))
h0= *_i32(a,uint32(l0)+uint32(_consts[105]))
h1= *_i32(a,uint32(l0)+uint32(_consts[106]))
h2= *_i32(a,uint32(l0)+uint32(_consts[107]))
h3= *_i32(a,uint32(l0)+uint32(_consts[108]))
h4= *_i32(a,uint32(l0)+uint32(_consts[109]))
h5= *_i32(a,uint32(l0)+uint32(_consts[112]))
h6= *_i32(a,uint32(eq))
ba=h5^h6
A=14
e=1020
h7= *_i32(a,uint32(l0+int32(uint32(ba)>>(uint(A)%32))&e)+1024)
B=22
h8= *_i32(a,uint32(l0+int32(uint32(ba)>>(uint(B)%32))&e))
C=6
h9= *_i32(a,uint32(l0+int32(uint32(ba)>>(uint(C)%32))&e)+2048)
D=255
E=2
ia= *_i32(a,uint32(l0+ba&D<<(uint(E)%32))+3072)
ib= *_i32(a,uint32(l0)+uint32(_consts[113]))
ic= *_i32(a,uint32(er))
bb=h7+h8^h9+ia^(ib^ic)
id= *_i32(a,uint32(l0+int32(uint32(bb)>>(uint(A)%32))&e)+1024)
ie= *_i32(a,uint32(l0+int32(uint32(bb)>>(uint(B)%32))&e))
ig= *_i32(a,uint32(l0+int32(uint32(bb)>>(uint(C)%32))&e)+2048)
ih= *_i32(a,uint32(l0+bb&D<<(uint(E)%32))+3072)
bc=eo^(id+ie^ig+ih)^ba
ii= *_i32(a,uint32(l0+int32(uint32(bc)>>(uint(A)%32))&e)+1024)
ij= *_i32(a,uint32(l0+int32(uint32(bc)>>(uint(B)%32))&e))
ik= *_i32(a,uint32(l0+int32(uint32(bc)>>(uint(C)%32))&e)+2048)
il= *_i32(a,uint32(l0+bc&D<<(uint(E)%32))+3072)
bd=ep^(ii+ij^ik+il)^bb
im= *_i32(a,uint32(l0+int32(uint32(bd)>>(uint(A)%32))&e)+1024)
in= *_i32(a,uint32(l0+int32(uint32(bd)>>(uint(B)%32))&e))
io= *_i32(a,uint32(l0+int32(uint32(bd)>>(uint(C)%32))&e)+2048)
ip= *_i32(a,uint32(l0+bd&D<<(uint(E)%32))+3072)
be=h4^(im+in^io+ip)^bc
iq= *_i32(a,uint32(l0+int32(uint32(be)>>(uint(A)%32))&e)+1024)
ir= *_i32(a,uint32(l0+int32(uint32(be)>>(uint(B)%32))&e))
is= *_i32(a,uint32(l0+int32(uint32(be)>>(uint(C)%32))&e)+2048)
it= *_i32(a,uint32(l0+be&D<<(uint(E)%32))+3072)
bf=h3^(iq+ir^is+it)^bd
iu= *_i32(a,uint32(l0+int32(uint32(bf)>>(uint(A)%32))&e)+1024)
iv= *_i32(a,uint32(l0+int32(uint32(bf)>>(uint(B)%32))&e))
iw= *_i32(a,uint32(l0+int32(uint32(bf)>>(uint(C)%32))&e)+2048)
ix= *_i32(a,uint32(l0+bf&D<<(uint(E)%32))+3072)
bg=h2^(iu+iv^iw+ix)^be
iy= *_i32(a,uint32(l0+int32(uint32(bg)>>(uint(A)%32))&e)+1024)
iz= *_i32(a,uint32(l0+int32(uint32(bg)>>(uint(B)%32))&e))
iA= *_i32(a,uint32(l0+int32(uint32(bg)>>(uint(C)%32))&e)+2048)
iB= *_i32(a,uint32(l0+bg&D<<(uint(E)%32))+3072)
bh=h1^(iy+iz^iA+iB)^bf
iC= *_i32(a,uint32(l0+int32(uint32(bh)>>(uint(A)%32))&e)+1024)
iD= *_i32(a,uint32(l0+int32(uint32(bh)>>(uint(B)%32))&e))
iE= *_i32(a,uint32(l0+int32(uint32(bh)>>(uint(C)%32))&e)+2048)
iF= *_i32(a,uint32(l0+bh&D<<(uint(E)%32))+3072)
bi=h0^(iC+iD^iE+iF)^bg
iG= *_i32(a,uint32(l0+int32(uint32(bi)>>(uint(A)%32))&e)+1024)
iH= *_i32(a,uint32(l0+int32(uint32(bi)>>(uint(B)%32))&e))
iI= *_i32(a,uint32(l0+int32(uint32(bi)>>(uint(C)%32))&e)+2048)
iJ= *_i32(a,uint32(l0+bi&D<<(uint(E)%32))+3072)
bj=hZ^(iG+iH^iI+iJ)^bh
iK= *_i32(a,uint32(l0+int32(uint32(bj)>>(uint(A)%32))&e)+1024)
iL= *_i32(a,uint32(l0+int32(uint32(bj)>>(uint(B)%32))&e))
iM= *_i32(a,uint32(l0+int32(uint32(bj)>>(uint(C)%32))&e)+2048)
iN= *_i32(a,uint32(l0+bj&D<<(uint(E)%32))+3072)
bk=hY^(iK+iL^iM+iN)^bi
iO= *_i32(a,uint32(l0+int32(uint32(bk)>>(uint(A)%32))&e)+1024)
iP= *_i32(a,uint32(l0+int32(uint32(bk)>>(uint(B)%32))&e))
iQ= *_i32(a,uint32(l0+int32(uint32(bk)>>(uint(C)%32))&e)+2048)
iR= *_i32(a,uint32(l0+bk&D<<(uint(E)%32))+3072)
bl=hX^(iO+iP^iQ+iR)^bj
iS= *_i32(a,uint32(l0+int32(uint32(bl)>>(uint(A)%32))&e)+1024)
iT= *_i32(a,uint32(l0+int32(uint32(bl)>>(uint(B)%32))&e))
iU= *_i32(a,uint32(l0+int32(uint32(bl)>>(uint(C)%32))&e)+2048)
iV= *_i32(a,uint32(l0+bl&D<<(uint(E)%32))+3072)
bm=hW^(iS+iT^iU+iV)^bk
iW= *_i32(a,uint32(l0+int32(uint32(bm)>>(uint(A)%32))&e)+1024)
iX= *_i32(a,uint32(l0+int32(uint32(bm)>>(uint(B)%32))&e))
iY= *_i32(a,uint32(l0+int32(uint32(bm)>>(uint(C)%32))&e)+2048)
iZ= *_i32(a,uint32(l0+bm&D<<(uint(E)%32))+3072)
bn=hV^(iW+iX^iY+iZ)^bl
i0= *_i32(a,uint32(l0+int32(uint32(bn)>>(uint(A)%32))&e)+1024)
i1= *_i32(a,uint32(l0+int32(uint32(bn)>>(uint(B)%32))&e))
i2= *_i32(a,uint32(l0+int32(uint32(bn)>>(uint(C)%32))&e)+2048)
i3= *_i32(a,uint32(l0+bn&D<<(uint(E)%32))+3072)
bo=hU^(i0+i1^i2+i3)^bm
i4= *_i32(a,uint32(l0+int32(uint32(bo)>>(uint(A)%32))&e)+1024)
i5= *_i32(a,uint32(l0+int32(uint32(bo)>>(uint(B)%32))&e))
i6= *_i32(a,uint32(l0+int32(uint32(bo)>>(uint(C)%32))&e)+2048)
i7= *_i32(a,uint32(l0+bo&D<<(uint(E)%32))+3072)
bp=hT^(i4+i5^i6+i7)^bn
i8= *_i32(a,uint32(l0+bp&D<<(uint(E)%32))+3072)
i9= *_i32(a,uint32(l0+int32(uint32(bp)>>(uint(C)%32))&e)+2048)
ja= *_i32(a,uint32(l0+int32(uint32(bp)>>(uint(A)%32))&e)+1024)
jb= *_i32(a,uint32(l0+int32(uint32(bp)>>(uint(B)%32))&e))
jc= *_i32(a,uint32(l0)+uint32(_consts[114]))
jd= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eq))=jd^bp
*_i32(a,uint32(er))=jc^(i8+(i9^(ja+jb)))^bo
es= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[109]))=es
et= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[108]))=et
eu=b+12
ev=b+8
je= *_i32(a,uint32(l0)+uint32(_consts[98]))
jf= *_i32(a,uint32(l0)+uint32(_consts[99]))
jg= *_i32(a,uint32(l0)+uint32(_consts[100]))
jh= *_i32(a,uint32(l0)+uint32(_consts[101]))
ji= *_i32(a,uint32(l0)+uint32(_consts[102]))
jj= *_i32(a,uint32(l0)+uint32(_consts[103]))
jk= *_i32(a,uint32(l0)+uint32(_consts[104]))
jl= *_i32(a,uint32(l0)+uint32(_consts[105]))
jm= *_i32(a,uint32(l0)+uint32(_consts[106]))
jn= *_i32(a,uint32(l0)+uint32(_consts[107]))
jo= *_i32(a,uint32(l0)+uint32(_consts[110]))
jp= *_i32(a,uint32(l0)+uint32(_consts[111]))
jq= *_i32(a,uint32(l0)+uint32(_consts[112]))
jr= *_i32(a,uint32(eu))
bq=jq^jr
F=14
f=1020
js= *_i32(a,uint32(l0+int32(uint32(bq)>>(uint(F)%32))&f)+1024)
G=22
jt= *_i32(a,uint32(l0+int32(uint32(bq)>>(uint(G)%32))&f))
H=6
ju= *_i32(a,uint32(l0+int32(uint32(bq)>>(uint(H)%32))&f)+2048)
I=255
J=2
jv= *_i32(a,uint32(l0+bq&I<<(uint(J)%32))+3072)
jw= *_i32(a,uint32(l0)+uint32(_consts[113]))
jx= *_i32(a,uint32(ev))
br=js+jt^ju+jv^(jw^jx)
jy= *_i32(a,uint32(l0+int32(uint32(br)>>(uint(F)%32))&f)+1024)
jz= *_i32(a,uint32(l0+int32(uint32(br)>>(uint(G)%32))&f))
jA= *_i32(a,uint32(l0+int32(uint32(br)>>(uint(H)%32))&f)+2048)
jB= *_i32(a,uint32(l0+br&I<<(uint(J)%32))+3072)
bs=jp^(jy+jz^jA+jB)^bq
jC= *_i32(a,uint32(l0+int32(uint32(bs)>>(uint(F)%32))&f)+1024)
jD= *_i32(a,uint32(l0+int32(uint32(bs)>>(uint(G)%32))&f))
jE= *_i32(a,uint32(l0+int32(uint32(bs)>>(uint(H)%32))&f)+2048)
jF= *_i32(a,uint32(l0+bs&I<<(uint(J)%32))+3072)
bt=jo^(jC+jD^jE+jF)^br
jG= *_i32(a,uint32(l0+int32(uint32(bt)>>(uint(F)%32))&f)+1024)
jH= *_i32(a,uint32(l0+int32(uint32(bt)>>(uint(G)%32))&f))
jI= *_i32(a,uint32(l0+int32(uint32(bt)>>(uint(H)%32))&f)+2048)
jJ= *_i32(a,uint32(l0+bt&I<<(uint(J)%32))+3072)
bu=es^(jG+jH^jI+jJ)^bs
jK= *_i32(a,uint32(l0+int32(uint32(bu)>>(uint(F)%32))&f)+1024)
jL= *_i32(a,uint32(l0+int32(uint32(bu)>>(uint(G)%32))&f))
jM= *_i32(a,uint32(l0+int32(uint32(bu)>>(uint(H)%32))&f)+2048)
jN= *_i32(a,uint32(l0+bu&I<<(uint(J)%32))+3072)
bv=et^(jK+jL^jM+jN)^bt
jO= *_i32(a,uint32(l0+int32(uint32(bv)>>(uint(F)%32))&f)+1024)
jP= *_i32(a,uint32(l0+int32(uint32(bv)>>(uint(G)%32))&f))
jQ= *_i32(a,uint32(l0+int32(uint32(bv)>>(uint(H)%32))&f)+2048)
jR= *_i32(a,uint32(l0+bv&I<<(uint(J)%32))+3072)
bw=jn^(jO+jP^jQ+jR)^bu
jS= *_i32(a,uint32(l0+int32(uint32(bw)>>(uint(F)%32))&f)+1024)
jT= *_i32(a,uint32(l0+int32(uint32(bw)>>(uint(G)%32))&f))
jU= *_i32(a,uint32(l0+int32(uint32(bw)>>(uint(H)%32))&f)+2048)
jV= *_i32(a,uint32(l0+bw&I<<(uint(J)%32))+3072)
bx=jm^(jS+jT^jU+jV)^bv
jW= *_i32(a,uint32(l0+int32(uint32(bx)>>(uint(F)%32))&f)+1024)
jX= *_i32(a,uint32(l0+int32(uint32(bx)>>(uint(G)%32))&f))
jY= *_i32(a,uint32(l0+int32(uint32(bx)>>(uint(H)%32))&f)+2048)
jZ= *_i32(a,uint32(l0+bx&I<<(uint(J)%32))+3072)
by=jl^(jW+jX^jY+jZ)^bw
j0= *_i32(a,uint32(l0+int32(uint32(by)>>(uint(F)%32))&f)+1024)
j1= *_i32(a,uint32(l0+int32(uint32(by)>>(uint(G)%32))&f))
j2= *_i32(a,uint32(l0+int32(uint32(by)>>(uint(H)%32))&f)+2048)
j3= *_i32(a,uint32(l0+by&I<<(uint(J)%32))+3072)
bz=jk^(j0+j1^j2+j3)^bx
j4= *_i32(a,uint32(l0+int32(uint32(bz)>>(uint(F)%32))&f)+1024)
j5= *_i32(a,uint32(l0+int32(uint32(bz)>>(uint(G)%32))&f))
j6= *_i32(a,uint32(l0+int32(uint32(bz)>>(uint(H)%32))&f)+2048)
j7= *_i32(a,uint32(l0+bz&I<<(uint(J)%32))+3072)
bA=jj^(j4+j5^j6+j7)^by
j8= *_i32(a,uint32(l0+int32(uint32(bA)>>(uint(F)%32))&f)+1024)
j9= *_i32(a,uint32(l0+int32(uint32(bA)>>(uint(G)%32))&f))
ka= *_i32(a,uint32(l0+int32(uint32(bA)>>(uint(H)%32))&f)+2048)
kb= *_i32(a,uint32(l0+bA&I<<(uint(J)%32))+3072)
bB=ji^(j8+j9^ka+kb)^bz
kc= *_i32(a,uint32(l0+int32(uint32(bB)>>(uint(F)%32))&f)+1024)
kd= *_i32(a,uint32(l0+int32(uint32(bB)>>(uint(G)%32))&f))
ke= *_i32(a,uint32(l0+int32(uint32(bB)>>(uint(H)%32))&f)+2048)
kf= *_i32(a,uint32(l0+bB&I<<(uint(J)%32))+3072)
bC=jh^(kc+kd^ke+kf)^bA
kg= *_i32(a,uint32(l0+int32(uint32(bC)>>(uint(F)%32))&f)+1024)
kh= *_i32(a,uint32(l0+int32(uint32(bC)>>(uint(G)%32))&f))
ki= *_i32(a,uint32(l0+int32(uint32(bC)>>(uint(H)%32))&f)+2048)
kj= *_i32(a,uint32(l0+bC&I<<(uint(J)%32))+3072)
bD=jg^(kg+kh^ki+kj)^bB
kk= *_i32(a,uint32(l0+int32(uint32(bD)>>(uint(F)%32))&f)+1024)
kl= *_i32(a,uint32(l0+int32(uint32(bD)>>(uint(G)%32))&f))
km= *_i32(a,uint32(l0+int32(uint32(bD)>>(uint(H)%32))&f)+2048)
kn= *_i32(a,uint32(l0+bD&I<<(uint(J)%32))+3072)
bE=jf^(kk+kl^km+kn)^bC
ko= *_i32(a,uint32(l0+int32(uint32(bE)>>(uint(F)%32))&f)+1024)
kp= *_i32(a,uint32(l0+int32(uint32(bE)>>(uint(G)%32))&f))
kq= *_i32(a,uint32(l0+int32(uint32(bE)>>(uint(H)%32))&f)+2048)
kr= *_i32(a,uint32(l0+bE&I<<(uint(J)%32))+3072)
bF=je^(ko+kp^kq+kr)^bD
ks= *_i32(a,uint32(l0+bF&I<<(uint(J)%32))+3072)
kt= *_i32(a,uint32(l0+int32(uint32(bF)>>(uint(H)%32))&f)+2048)
ku= *_i32(a,uint32(l0+int32(uint32(bF)>>(uint(F)%32))&f)+1024)
kv= *_i32(a,uint32(l0+int32(uint32(bF)>>(uint(G)%32))&f))
kw= *_i32(a,uint32(l0)+uint32(_consts[114]))
kx= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eu))=kx^bF
*_i32(a,uint32(ev))=kw^(ks+(kt^(ku+kv)))^bE
ew= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[107]))=ew
ex= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[106]))=ex
ey=b+12
ez=b+8
ky= *_i32(a,uint32(l0)+uint32(_consts[98]))
kz= *_i32(a,uint32(l0)+uint32(_consts[99]))
kA= *_i32(a,uint32(l0)+uint32(_consts[100]))
kB= *_i32(a,uint32(l0)+uint32(_consts[101]))
kC= *_i32(a,uint32(l0)+uint32(_consts[102]))
kD= *_i32(a,uint32(l0)+uint32(_consts[103]))
kE= *_i32(a,uint32(l0)+uint32(_consts[104]))
kF= *_i32(a,uint32(l0)+uint32(_consts[105]))
kG= *_i32(a,uint32(l0)+uint32(_consts[108]))
kH= *_i32(a,uint32(l0)+uint32(_consts[109]))
kI= *_i32(a,uint32(l0)+uint32(_consts[110]))
kJ= *_i32(a,uint32(l0)+uint32(_consts[111]))
kK= *_i32(a,uint32(l0)+uint32(_consts[112]))
kL= *_i32(a,uint32(ey))
bG=kK^kL
K=14
g=1020
kM= *_i32(a,uint32(l0+int32(uint32(bG)>>(uint(K)%32))&g)+1024)
L=22
kN= *_i32(a,uint32(l0+int32(uint32(bG)>>(uint(L)%32))&g))
N=6
kO= *_i32(a,uint32(l0+int32(uint32(bG)>>(uint(N)%32))&g)+2048)
O=255
P=2
kP= *_i32(a,uint32(l0+bG&O<<(uint(P)%32))+3072)
kQ= *_i32(a,uint32(l0)+uint32(_consts[113]))
kR= *_i32(a,uint32(ez))
bH=kM+kN^kO+kP^(kQ^kR)
kS= *_i32(a,uint32(l0+int32(uint32(bH)>>(uint(K)%32))&g)+1024)
kT= *_i32(a,uint32(l0+int32(uint32(bH)>>(uint(L)%32))&g))
kU= *_i32(a,uint32(l0+int32(uint32(bH)>>(uint(N)%32))&g)+2048)
kV= *_i32(a,uint32(l0+bH&O<<(uint(P)%32))+3072)
bI=kJ^(kS+kT^kU+kV)^bG
kW= *_i32(a,uint32(l0+int32(uint32(bI)>>(uint(K)%32))&g)+1024)
kX= *_i32(a,uint32(l0+int32(uint32(bI)>>(uint(L)%32))&g))
kY= *_i32(a,uint32(l0+int32(uint32(bI)>>(uint(N)%32))&g)+2048)
kZ= *_i32(a,uint32(l0+bI&O<<(uint(P)%32))+3072)
bJ=kI^(kW+kX^kY+kZ)^bH
k0= *_i32(a,uint32(l0+int32(uint32(bJ)>>(uint(K)%32))&g)+1024)
k1= *_i32(a,uint32(l0+int32(uint32(bJ)>>(uint(L)%32))&g))
k2= *_i32(a,uint32(l0+int32(uint32(bJ)>>(uint(N)%32))&g)+2048)
k3= *_i32(a,uint32(l0+bJ&O<<(uint(P)%32))+3072)
bK=kH^(k0+k1^k2+k3)^bI
k4= *_i32(a,uint32(l0+int32(uint32(bK)>>(uint(K)%32))&g)+1024)
k5= *_i32(a,uint32(l0+int32(uint32(bK)>>(uint(L)%32))&g))
k6= *_i32(a,uint32(l0+int32(uint32(bK)>>(uint(N)%32))&g)+2048)
k7= *_i32(a,uint32(l0+bK&O<<(uint(P)%32))+3072)
bL=kG^(k4+k5^k6+k7)^bJ
k8= *_i32(a,uint32(l0+int32(uint32(bL)>>(uint(K)%32))&g)+1024)
k9= *_i32(a,uint32(l0+int32(uint32(bL)>>(uint(L)%32))&g))
la= *_i32(a,uint32(l0+int32(uint32(bL)>>(uint(N)%32))&g)+2048)
lb= *_i32(a,uint32(l0+bL&O<<(uint(P)%32))+3072)
bM=ew^(k8+k9^la+lb)^bK
lc= *_i32(a,uint32(l0+int32(uint32(bM)>>(uint(K)%32))&g)+1024)
ld= *_i32(a,uint32(l0+int32(uint32(bM)>>(uint(L)%32))&g))
le= *_i32(a,uint32(l0+int32(uint32(bM)>>(uint(N)%32))&g)+2048)
lf= *_i32(a,uint32(l0+bM&O<<(uint(P)%32))+3072)
bN=ex^(lc+ld^le+lf)^bL
lg= *_i32(a,uint32(l0+int32(uint32(bN)>>(uint(K)%32))&g)+1024)
lh= *_i32(a,uint32(l0+int32(uint32(bN)>>(uint(L)%32))&g))
li= *_i32(a,uint32(l0+int32(uint32(bN)>>(uint(N)%32))&g)+2048)
lj= *_i32(a,uint32(l0+bN&O<<(uint(P)%32))+3072)
bO=kF^(lg+lh^li+lj)^bM
lk= *_i32(a,uint32(l0+int32(uint32(bO)>>(uint(K)%32))&g)+1024)
ll= *_i32(a,uint32(l0+int32(uint32(bO)>>(uint(L)%32))&g))
lm= *_i32(a,uint32(l0+int32(uint32(bO)>>(uint(N)%32))&g)+2048)
ln= *_i32(a,uint32(l0+bO&O<<(uint(P)%32))+3072)
bP=kE^(lk+ll^lm+ln)^bN
lo= *_i32(a,uint32(l0+int32(uint32(bP)>>(uint(K)%32))&g)+1024)
lp= *_i32(a,uint32(l0+int32(uint32(bP)>>(uint(L)%32))&g))
lq= *_i32(a,uint32(l0+int32(uint32(bP)>>(uint(N)%32))&g)+2048)
lr= *_i32(a,uint32(l0+bP&O<<(uint(P)%32))+3072)
bQ=kD^(lo+lp^lq+lr)^bO
ls= *_i32(a,uint32(l0+int32(uint32(bQ)>>(uint(K)%32))&g)+1024)
lt= *_i32(a,uint32(l0+int32(uint32(bQ)>>(uint(L)%32))&g))
lu= *_i32(a,uint32(l0+int32(uint32(bQ)>>(uint(N)%32))&g)+2048)
lv= *_i32(a,uint32(l0+bQ&O<<(uint(P)%32))+3072)
bR=kC^(ls+lt^lu+lv)^bP
lw= *_i32(a,uint32(l0+int32(uint32(bR)>>(uint(K)%32))&g)+1024)
lx= *_i32(a,uint32(l0+int32(uint32(bR)>>(uint(L)%32))&g))
ly= *_i32(a,uint32(l0+int32(uint32(bR)>>(uint(N)%32))&g)+2048)
lz= *_i32(a,uint32(l0+bR&O<<(uint(P)%32))+3072)
bS=kB^(lw+lx^ly+lz)^bQ
lA= *_i32(a,uint32(l0+int32(uint32(bS)>>(uint(K)%32))&g)+1024)
lB= *_i32(a,uint32(l0+int32(uint32(bS)>>(uint(L)%32))&g))
lC= *_i32(a,uint32(l0+int32(uint32(bS)>>(uint(N)%32))&g)+2048)
lD= *_i32(a,uint32(l0+bS&O<<(uint(P)%32))+3072)
bT=kA^(lA+lB^lC+lD)^bR
lE= *_i32(a,uint32(l0+int32(uint32(bT)>>(uint(K)%32))&g)+1024)
lF= *_i32(a,uint32(l0+int32(uint32(bT)>>(uint(L)%32))&g))
lG= *_i32(a,uint32(l0+int32(uint32(bT)>>(uint(N)%32))&g)+2048)
lH= *_i32(a,uint32(l0+bT&O<<(uint(P)%32))+3072)
bU=kz^(lE+lF^lG+lH)^bS
lI= *_i32(a,uint32(l0+int32(uint32(bU)>>(uint(K)%32))&g)+1024)
lJ= *_i32(a,uint32(l0+int32(uint32(bU)>>(uint(L)%32))&g))
lK= *_i32(a,uint32(l0+int32(uint32(bU)>>(uint(N)%32))&g)+2048)
lL= *_i32(a,uint32(l0+bU&O<<(uint(P)%32))+3072)
bV=ky^(lI+lJ^lK+lL)^bT
lM= *_i32(a,uint32(l0+bV&O<<(uint(P)%32))+3072)
lN= *_i32(a,uint32(l0+int32(uint32(bV)>>(uint(N)%32))&g)+2048)
lO= *_i32(a,uint32(l0+int32(uint32(bV)>>(uint(K)%32))&g)+1024)
lP= *_i32(a,uint32(l0+int32(uint32(bV)>>(uint(L)%32))&g))
lQ= *_i32(a,uint32(l0)+uint32(_consts[114]))
lR= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(ey))=lR^bV
*_i32(a,uint32(ez))=lQ^(lM+(lN^(lO+lP)))^bU
eA= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[105]))=eA
eB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[104]))=eB
eC=b+12
eD=b+8
lS= *_i32(a,uint32(l0)+uint32(_consts[98]))
lT= *_i32(a,uint32(l0)+uint32(_consts[99]))
lU= *_i32(a,uint32(l0)+uint32(_consts[100]))
lV= *_i32(a,uint32(l0)+uint32(_consts[101]))
lW= *_i32(a,uint32(l0)+uint32(_consts[102]))
lX= *_i32(a,uint32(l0)+uint32(_consts[103]))
lY= *_i32(a,uint32(l0)+uint32(_consts[106]))
lZ= *_i32(a,uint32(l0)+uint32(_consts[107]))
l2= *_i32(a,uint32(l0)+uint32(_consts[108]))
l3= *_i32(a,uint32(l0)+uint32(_consts[109]))
l4= *_i32(a,uint32(l0)+uint32(_consts[110]))
l5= *_i32(a,uint32(l0)+uint32(_consts[111]))
l6= *_i32(a,uint32(l0)+uint32(_consts[112]))
l7= *_i32(a,uint32(eC))
bW=l6^l7
Q=14
h=1020
l8= *_i32(a,uint32(l0+int32(uint32(bW)>>(uint(Q)%32))&h)+1024)
R=22
l9= *_i32(a,uint32(l0+int32(uint32(bW)>>(uint(R)%32))&h))
S=6
ma= *_i32(a,uint32(l0+int32(uint32(bW)>>(uint(S)%32))&h)+2048)
T=255
U=2
mb= *_i32(a,uint32(l0+bW&T<<(uint(U)%32))+3072)
mc= *_i32(a,uint32(l0)+uint32(_consts[113]))
md= *_i32(a,uint32(eD))
bX=l8+l9^ma+mb^(mc^md)
me= *_i32(a,uint32(l0+int32(uint32(bX)>>(uint(Q)%32))&h)+1024)
mf= *_i32(a,uint32(l0+int32(uint32(bX)>>(uint(R)%32))&h))
mg= *_i32(a,uint32(l0+int32(uint32(bX)>>(uint(S)%32))&h)+2048)
mh= *_i32(a,uint32(l0+bX&T<<(uint(U)%32))+3072)
bY=l5^(me+mf^mg+mh)^bW
mi= *_i32(a,uint32(l0+int32(uint32(bY)>>(uint(Q)%32))&h)+1024)
mj= *_i32(a,uint32(l0+int32(uint32(bY)>>(uint(R)%32))&h))
mk= *_i32(a,uint32(l0+int32(uint32(bY)>>(uint(S)%32))&h)+2048)
ml= *_i32(a,uint32(l0+bY&T<<(uint(U)%32))+3072)
bZ=l4^(mi+mj^mk+ml)^bX
mm= *_i32(a,uint32(l0+int32(uint32(bZ)>>(uint(Q)%32))&h)+1024)
mn= *_i32(a,uint32(l0+int32(uint32(bZ)>>(uint(R)%32))&h))
mo= *_i32(a,uint32(l0+int32(uint32(bZ)>>(uint(S)%32))&h)+2048)
mp= *_i32(a,uint32(l0+bZ&T<<(uint(U)%32))+3072)
b0=l3^(mm+mn^mo+mp)^bY
mq= *_i32(a,uint32(l0+int32(uint32(b0)>>(uint(Q)%32))&h)+1024)
mr= *_i32(a,uint32(l0+int32(uint32(b0)>>(uint(R)%32))&h))
ms= *_i32(a,uint32(l0+int32(uint32(b0)>>(uint(S)%32))&h)+2048)
mt= *_i32(a,uint32(l0+b0&T<<(uint(U)%32))+3072)
b1=l2^(mq+mr^ms+mt)^bZ
mu= *_i32(a,uint32(l0+int32(uint32(b1)>>(uint(Q)%32))&h)+1024)
mv= *_i32(a,uint32(l0+int32(uint32(b1)>>(uint(R)%32))&h))
mw= *_i32(a,uint32(l0+int32(uint32(b1)>>(uint(S)%32))&h)+2048)
mx= *_i32(a,uint32(l0+b1&T<<(uint(U)%32))+3072)
b2=lZ^(mu+mv^mw+mx)^b0
my= *_i32(a,uint32(l0+int32(uint32(b2)>>(uint(Q)%32))&h)+1024)
mz= *_i32(a,uint32(l0+int32(uint32(b2)>>(uint(R)%32))&h))
mA= *_i32(a,uint32(l0+int32(uint32(b2)>>(uint(S)%32))&h)+2048)
mB= *_i32(a,uint32(l0+b2&T<<(uint(U)%32))+3072)
b3=lY^(my+mz^mA+mB)^b1
mC= *_i32(a,uint32(l0+int32(uint32(b3)>>(uint(Q)%32))&h)+1024)
mD= *_i32(a,uint32(l0+int32(uint32(b3)>>(uint(R)%32))&h))
mE= *_i32(a,uint32(l0+int32(uint32(b3)>>(uint(S)%32))&h)+2048)
mF= *_i32(a,uint32(l0+b3&T<<(uint(U)%32))+3072)
b4=eA^(mC+mD^mE+mF)^b2
mG= *_i32(a,uint32(l0+int32(uint32(b4)>>(uint(Q)%32))&h)+1024)
mH= *_i32(a,uint32(l0+int32(uint32(b4)>>(uint(R)%32))&h))
mI= *_i32(a,uint32(l0+int32(uint32(b4)>>(uint(S)%32))&h)+2048)
mJ= *_i32(a,uint32(l0+b4&T<<(uint(U)%32))+3072)
b5=eB^(mG+mH^mI+mJ)^b3
mK= *_i32(a,uint32(l0+int32(uint32(b5)>>(uint(Q)%32))&h)+1024)
mL= *_i32(a,uint32(l0+int32(uint32(b5)>>(uint(R)%32))&h))
mM= *_i32(a,uint32(l0+int32(uint32(b5)>>(uint(S)%32))&h)+2048)
mN= *_i32(a,uint32(l0+b5&T<<(uint(U)%32))+3072)
b6=lX^(mK+mL^mM+mN)^b4
mO= *_i32(a,uint32(l0+int32(uint32(b6)>>(uint(Q)%32))&h)+1024)
mP= *_i32(a,uint32(l0+int32(uint32(b6)>>(uint(R)%32))&h))
mQ= *_i32(a,uint32(l0+int32(uint32(b6)>>(uint(S)%32))&h)+2048)
mR= *_i32(a,uint32(l0+b6&T<<(uint(U)%32))+3072)
b7=lW^(mO+mP^mQ+mR)^b5
mS= *_i32(a,uint32(l0+int32(uint32(b7)>>(uint(Q)%32))&h)+1024)
mT= *_i32(a,uint32(l0+int32(uint32(b7)>>(uint(R)%32))&h))
mU= *_i32(a,uint32(l0+int32(uint32(b7)>>(uint(S)%32))&h)+2048)
mV= *_i32(a,uint32(l0+b7&T<<(uint(U)%32))+3072)
b8=lV^(mS+mT^mU+mV)^b6
mW= *_i32(a,uint32(l0+int32(uint32(b8)>>(uint(Q)%32))&h)+1024)
mX= *_i32(a,uint32(l0+int32(uint32(b8)>>(uint(R)%32))&h))
mY= *_i32(a,uint32(l0+int32(uint32(b8)>>(uint(S)%32))&h)+2048)
mZ= *_i32(a,uint32(l0+b8&T<<(uint(U)%32))+3072)
b9=lU^(mW+mX^mY+mZ)^b7
m0= *_i32(a,uint32(l0+int32(uint32(b9)>>(uint(Q)%32))&h)+1024)
m1= *_i32(a,uint32(l0+int32(uint32(b9)>>(uint(R)%32))&h))
m2= *_i32(a,uint32(l0+int32(uint32(b9)>>(uint(S)%32))&h)+2048)
m3= *_i32(a,uint32(l0+b9&T<<(uint(U)%32))+3072)
ca=lT^(m0+m1^m2+m3)^b8
m4= *_i32(a,uint32(l0+int32(uint32(ca)>>(uint(Q)%32))&h)+1024)
m5= *_i32(a,uint32(l0+int32(uint32(ca)>>(uint(R)%32))&h))
m6= *_i32(a,uint32(l0+int32(uint32(ca)>>(uint(S)%32))&h)+2048)
m7= *_i32(a,uint32(l0+ca&T<<(uint(U)%32))+3072)
cb=lS^(m4+m5^m6+m7)^b9
m8= *_i32(a,uint32(l0+cb&T<<(uint(U)%32))+3072)
m9= *_i32(a,uint32(l0+int32(uint32(cb)>>(uint(S)%32))&h)+2048)
na= *_i32(a,uint32(l0+int32(uint32(cb)>>(uint(Q)%32))&h)+1024)
nb= *_i32(a,uint32(l0+int32(uint32(cb)>>(uint(R)%32))&h))
nc= *_i32(a,uint32(l0)+uint32(_consts[114]))
nd= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eC))=nd^cb
*_i32(a,uint32(eD))=nc^(m8+(m9^(na+nb)))^ca
eE= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[103]))=eE
eF= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[102]))=eF
eG=b+12
eH=b+8
ne= *_i32(a,uint32(l0)+uint32(_consts[98]))
nf= *_i32(a,uint32(l0)+uint32(_consts[99]))
ng= *_i32(a,uint32(l0)+uint32(_consts[100]))
nh= *_i32(a,uint32(l0)+uint32(_consts[101]))
ni= *_i32(a,uint32(l0)+uint32(_consts[104]))
nj= *_i32(a,uint32(l0)+uint32(_consts[105]))
nk= *_i32(a,uint32(l0)+uint32(_consts[106]))
nl= *_i32(a,uint32(l0)+uint32(_consts[107]))
nm= *_i32(a,uint32(l0)+uint32(_consts[108]))
nn= *_i32(a,uint32(l0)+uint32(_consts[109]))
no= *_i32(a,uint32(l0)+uint32(_consts[110]))
np= *_i32(a,uint32(l0)+uint32(_consts[111]))
nq= *_i32(a,uint32(l0)+uint32(_consts[112]))
nr= *_i32(a,uint32(eG))
cc=nq^nr
V=14
i=1020
ns= *_i32(a,uint32(l0+int32(uint32(cc)>>(uint(V)%32))&i)+1024)
W=22
nt= *_i32(a,uint32(l0+int32(uint32(cc)>>(uint(W)%32))&i))
X=6
nu= *_i32(a,uint32(l0+int32(uint32(cc)>>(uint(X)%32))&i)+2048)
Y=255
Z=2
nv= *_i32(a,uint32(l0+cc&Y<<(uint(Z)%32))+3072)
nw= *_i32(a,uint32(l0)+uint32(_consts[113]))
nx= *_i32(a,uint32(eH))
cd=ns+nt^nu+nv^(nw^nx)
ny= *_i32(a,uint32(l0+int32(uint32(cd)>>(uint(V)%32))&i)+1024)
nz= *_i32(a,uint32(l0+int32(uint32(cd)>>(uint(W)%32))&i))
nA= *_i32(a,uint32(l0+int32(uint32(cd)>>(uint(X)%32))&i)+2048)
nB= *_i32(a,uint32(l0+cd&Y<<(uint(Z)%32))+3072)
ce=np^(ny+nz^nA+nB)^cc
nC= *_i32(a,uint32(l0+int32(uint32(ce)>>(uint(V)%32))&i)+1024)
nD= *_i32(a,uint32(l0+int32(uint32(ce)>>(uint(W)%32))&i))
nE= *_i32(a,uint32(l0+int32(uint32(ce)>>(uint(X)%32))&i)+2048)
nF= *_i32(a,uint32(l0+ce&Y<<(uint(Z)%32))+3072)
cf=no^(nC+nD^nE+nF)^cd
nG= *_i32(a,uint32(l0+int32(uint32(cf)>>(uint(V)%32))&i)+1024)
nH= *_i32(a,uint32(l0+int32(uint32(cf)>>(uint(W)%32))&i))
nI= *_i32(a,uint32(l0+int32(uint32(cf)>>(uint(X)%32))&i)+2048)
nJ= *_i32(a,uint32(l0+cf&Y<<(uint(Z)%32))+3072)
cg=nn^(nG+nH^nI+nJ)^ce
nK= *_i32(a,uint32(l0+int32(uint32(cg)>>(uint(V)%32))&i)+1024)
nL= *_i32(a,uint32(l0+int32(uint32(cg)>>(uint(W)%32))&i))
nM= *_i32(a,uint32(l0+int32(uint32(cg)>>(uint(X)%32))&i)+2048)
nN= *_i32(a,uint32(l0+cg&Y<<(uint(Z)%32))+3072)
ch=nm^(nK+nL^nM+nN)^cf
nO= *_i32(a,uint32(l0+int32(uint32(ch)>>(uint(V)%32))&i)+1024)
nP= *_i32(a,uint32(l0+int32(uint32(ch)>>(uint(W)%32))&i))
nQ= *_i32(a,uint32(l0+int32(uint32(ch)>>(uint(X)%32))&i)+2048)
nR= *_i32(a,uint32(l0+ch&Y<<(uint(Z)%32))+3072)
ci=nl^(nO+nP^nQ+nR)^cg
nS= *_i32(a,uint32(l0+int32(uint32(ci)>>(uint(V)%32))&i)+1024)
nT= *_i32(a,uint32(l0+int32(uint32(ci)>>(uint(W)%32))&i))
nU= *_i32(a,uint32(l0+int32(uint32(ci)>>(uint(X)%32))&i)+2048)
nV= *_i32(a,uint32(l0+ci&Y<<(uint(Z)%32))+3072)
cj=nk^(nS+nT^nU+nV)^ch
nW= *_i32(a,uint32(l0+int32(uint32(cj)>>(uint(V)%32))&i)+1024)
nX= *_i32(a,uint32(l0+int32(uint32(cj)>>(uint(W)%32))&i))
nY= *_i32(a,uint32(l0+int32(uint32(cj)>>(uint(X)%32))&i)+2048)
nZ= *_i32(a,uint32(l0+cj&Y<<(uint(Z)%32))+3072)
ck=nj^(nW+nX^nY+nZ)^ci
n0= *_i32(a,uint32(l0+int32(uint32(ck)>>(uint(V)%32))&i)+1024)
n1= *_i32(a,uint32(l0+int32(uint32(ck)>>(uint(W)%32))&i))
n2= *_i32(a,uint32(l0+int32(uint32(ck)>>(uint(X)%32))&i)+2048)
n3= *_i32(a,uint32(l0+ck&Y<<(uint(Z)%32))+3072)
cl=ni^(n0+n1^n2+n3)^cj
n4= *_i32(a,uint32(l0+int32(uint32(cl)>>(uint(V)%32))&i)+1024)
n5= *_i32(a,uint32(l0+int32(uint32(cl)>>(uint(W)%32))&i))
n6= *_i32(a,uint32(l0+int32(uint32(cl)>>(uint(X)%32))&i)+2048)
n7= *_i32(a,uint32(l0+cl&Y<<(uint(Z)%32))+3072)
cm=eE^(n4+n5^n6+n7)^ck
n8= *_i32(a,uint32(l0+int32(uint32(cm)>>(uint(V)%32))&i)+1024)
n9= *_i32(a,uint32(l0+int32(uint32(cm)>>(uint(W)%32))&i))
oa= *_i32(a,uint32(l0+int32(uint32(cm)>>(uint(X)%32))&i)+2048)
ob= *_i32(a,uint32(l0+cm&Y<<(uint(Z)%32))+3072)
cn=eF^(n8+n9^oa+ob)^cl
oc= *_i32(a,uint32(l0+int32(uint32(cn)>>(uint(V)%32))&i)+1024)
od= *_i32(a,uint32(l0+int32(uint32(cn)>>(uint(W)%32))&i))
oe= *_i32(a,uint32(l0+int32(uint32(cn)>>(uint(X)%32))&i)+2048)
of= *_i32(a,uint32(l0+cn&Y<<(uint(Z)%32))+3072)
co=nh^(oc+od^oe+of)^cm
og= *_i32(a,uint32(l0+int32(uint32(co)>>(uint(V)%32))&i)+1024)
oh= *_i32(a,uint32(l0+int32(uint32(co)>>(uint(W)%32))&i))
oi= *_i32(a,uint32(l0+int32(uint32(co)>>(uint(X)%32))&i)+2048)
oj= *_i32(a,uint32(l0+co&Y<<(uint(Z)%32))+3072)
cp=ng^(og+oh^oi+oj)^cn
ok= *_i32(a,uint32(l0+int32(uint32(cp)>>(uint(V)%32))&i)+1024)
ol= *_i32(a,uint32(l0+int32(uint32(cp)>>(uint(W)%32))&i))
om= *_i32(a,uint32(l0+int32(uint32(cp)>>(uint(X)%32))&i)+2048)
on= *_i32(a,uint32(l0+cp&Y<<(uint(Z)%32))+3072)
cq=nf^(ok+ol^om+on)^co
oo= *_i32(a,uint32(l0+int32(uint32(cq)>>(uint(V)%32))&i)+1024)
op= *_i32(a,uint32(l0+int32(uint32(cq)>>(uint(W)%32))&i))
oq= *_i32(a,uint32(l0+int32(uint32(cq)>>(uint(X)%32))&i)+2048)
or= *_i32(a,uint32(l0+cq&Y<<(uint(Z)%32))+3072)
cr=ne^(oo+op^oq+or)^cp
os= *_i32(a,uint32(l0+cr&Y<<(uint(Z)%32))+3072)
ot= *_i32(a,uint32(l0+int32(uint32(cr)>>(uint(X)%32))&i)+2048)
ou= *_i32(a,uint32(l0+int32(uint32(cr)>>(uint(V)%32))&i)+1024)
ov= *_i32(a,uint32(l0+int32(uint32(cr)>>(uint(W)%32))&i))
ow= *_i32(a,uint32(l0)+uint32(_consts[114]))
ox= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eG))=ox^cr
*_i32(a,uint32(eH))=ow^(os+(ot^(ou+ov)))^cq
eI= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[101]))=eI
eJ= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[100]))=eJ
eK=b+12
eL=b+8
oy= *_i32(a,uint32(l0)+uint32(_consts[98]))
oz= *_i32(a,uint32(l0)+uint32(_consts[99]))
oA= *_i32(a,uint32(l0)+uint32(_consts[102]))
oB= *_i32(a,uint32(l0)+uint32(_consts[103]))
oC= *_i32(a,uint32(l0)+uint32(_consts[104]))
oD= *_i32(a,uint32(l0)+uint32(_consts[105]))
oE= *_i32(a,uint32(l0)+uint32(_consts[106]))
oF= *_i32(a,uint32(l0)+uint32(_consts[107]))
oG= *_i32(a,uint32(l0)+uint32(_consts[108]))
oH= *_i32(a,uint32(l0)+uint32(_consts[109]))
oI= *_i32(a,uint32(l0)+uint32(_consts[110]))
oJ= *_i32(a,uint32(l0)+uint32(_consts[111]))
oK= *_i32(a,uint32(l0)+uint32(_consts[112]))
oL= *_i32(a,uint32(eK))
cs=oK^oL
aa=14
j=1020
oM= *_i32(a,uint32(l0+int32(uint32(cs)>>(uint(aa)%32))&j)+1024)
ab=22
oN= *_i32(a,uint32(l0+int32(uint32(cs)>>(uint(ab)%32))&j))
ac=6
oO= *_i32(a,uint32(l0+int32(uint32(cs)>>(uint(ac)%32))&j)+2048)
ad=255
ae=2
oP= *_i32(a,uint32(l0+cs&ad<<(uint(ae)%32))+3072)
oQ= *_i32(a,uint32(l0)+uint32(_consts[113]))
oR= *_i32(a,uint32(eL))
ct=oM+oN^oO+oP^(oQ^oR)
oS= *_i32(a,uint32(l0+int32(uint32(ct)>>(uint(aa)%32))&j)+1024)
oT= *_i32(a,uint32(l0+int32(uint32(ct)>>(uint(ab)%32))&j))
oU= *_i32(a,uint32(l0+int32(uint32(ct)>>(uint(ac)%32))&j)+2048)
oV= *_i32(a,uint32(l0+ct&ad<<(uint(ae)%32))+3072)
cu=oJ^(oS+oT^oU+oV)^cs
oW= *_i32(a,uint32(l0+int32(uint32(cu)>>(uint(aa)%32))&j)+1024)
oX= *_i32(a,uint32(l0+int32(uint32(cu)>>(uint(ab)%32))&j))
oY= *_i32(a,uint32(l0+int32(uint32(cu)>>(uint(ac)%32))&j)+2048)
oZ= *_i32(a,uint32(l0+cu&ad<<(uint(ae)%32))+3072)
cv=oI^(oW+oX^oY+oZ)^ct
o0= *_i32(a,uint32(l0+int32(uint32(cv)>>(uint(aa)%32))&j)+1024)
o1= *_i32(a,uint32(l0+int32(uint32(cv)>>(uint(ab)%32))&j))
o2= *_i32(a,uint32(l0+int32(uint32(cv)>>(uint(ac)%32))&j)+2048)
o3= *_i32(a,uint32(l0+cv&ad<<(uint(ae)%32))+3072)
cw=oH^(o0+o1^o2+o3)^cu
o4= *_i32(a,uint32(l0+int32(uint32(cw)>>(uint(aa)%32))&j)+1024)
o5= *_i32(a,uint32(l0+int32(uint32(cw)>>(uint(ab)%32))&j))
o6= *_i32(a,uint32(l0+int32(uint32(cw)>>(uint(ac)%32))&j)+2048)
o7= *_i32(a,uint32(l0+cw&ad<<(uint(ae)%32))+3072)
cx=oG^(o4+o5^o6+o7)^cv
o8= *_i32(a,uint32(l0+int32(uint32(cx)>>(uint(aa)%32))&j)+1024)
o9= *_i32(a,uint32(l0+int32(uint32(cx)>>(uint(ab)%32))&j))
pa= *_i32(a,uint32(l0+int32(uint32(cx)>>(uint(ac)%32))&j)+2048)
pb= *_i32(a,uint32(l0+cx&ad<<(uint(ae)%32))+3072)
cy=oF^(o8+o9^pa+pb)^cw
pc= *_i32(a,uint32(l0+int32(uint32(cy)>>(uint(aa)%32))&j)+1024)
pd= *_i32(a,uint32(l0+int32(uint32(cy)>>(uint(ab)%32))&j))
pe= *_i32(a,uint32(l0+int32(uint32(cy)>>(uint(ac)%32))&j)+2048)
pf= *_i32(a,uint32(l0+cy&ad<<(uint(ae)%32))+3072)
cz=oE^(pc+pd^pe+pf)^cx
pg= *_i32(a,uint32(l0+int32(uint32(cz)>>(uint(aa)%32))&j)+1024)
ph= *_i32(a,uint32(l0+int32(uint32(cz)>>(uint(ab)%32))&j))
pi= *_i32(a,uint32(l0+int32(uint32(cz)>>(uint(ac)%32))&j)+2048)
pj= *_i32(a,uint32(l0+cz&ad<<(uint(ae)%32))+3072)
cA=oD^(pg+ph^pi+pj)^cy
pk= *_i32(a,uint32(l0+int32(uint32(cA)>>(uint(aa)%32))&j)+1024)
pl= *_i32(a,uint32(l0+int32(uint32(cA)>>(uint(ab)%32))&j))
pm= *_i32(a,uint32(l0+int32(uint32(cA)>>(uint(ac)%32))&j)+2048)
pn= *_i32(a,uint32(l0+cA&ad<<(uint(ae)%32))+3072)
cB=oC^(pk+pl^pm+pn)^cz
po= *_i32(a,uint32(l0+int32(uint32(cB)>>(uint(aa)%32))&j)+1024)
pp= *_i32(a,uint32(l0+int32(uint32(cB)>>(uint(ab)%32))&j))
pq= *_i32(a,uint32(l0+int32(uint32(cB)>>(uint(ac)%32))&j)+2048)
pr= *_i32(a,uint32(l0+cB&ad<<(uint(ae)%32))+3072)
cC=oB^(po+pp^pq+pr)^cA
ps= *_i32(a,uint32(l0+int32(uint32(cC)>>(uint(aa)%32))&j)+1024)
pt= *_i32(a,uint32(l0+int32(uint32(cC)>>(uint(ab)%32))&j))
pu= *_i32(a,uint32(l0+int32(uint32(cC)>>(uint(ac)%32))&j)+2048)
pv= *_i32(a,uint32(l0+cC&ad<<(uint(ae)%32))+3072)
cD=oA^(ps+pt^pu+pv)^cB
pw= *_i32(a,uint32(l0+int32(uint32(cD)>>(uint(aa)%32))&j)+1024)
px= *_i32(a,uint32(l0+int32(uint32(cD)>>(uint(ab)%32))&j))
py= *_i32(a,uint32(l0+int32(uint32(cD)>>(uint(ac)%32))&j)+2048)
pz= *_i32(a,uint32(l0+cD&ad<<(uint(ae)%32))+3072)
cE=eI^(pw+px^py+pz)^cC
pA= *_i32(a,uint32(l0+int32(uint32(cE)>>(uint(aa)%32))&j)+1024)
pB= *_i32(a,uint32(l0+int32(uint32(cE)>>(uint(ab)%32))&j))
pC= *_i32(a,uint32(l0+int32(uint32(cE)>>(uint(ac)%32))&j)+2048)
pD= *_i32(a,uint32(l0+cE&ad<<(uint(ae)%32))+3072)
cF=eJ^(pA+pB^pC+pD)^cD
pE= *_i32(a,uint32(l0+int32(uint32(cF)>>(uint(aa)%32))&j)+1024)
pF= *_i32(a,uint32(l0+int32(uint32(cF)>>(uint(ab)%32))&j))
pG= *_i32(a,uint32(l0+int32(uint32(cF)>>(uint(ac)%32))&j)+2048)
pH= *_i32(a,uint32(l0+cF&ad<<(uint(ae)%32))+3072)
cG=oz^(pE+pF^pG+pH)^cE
pI= *_i32(a,uint32(l0+int32(uint32(cG)>>(uint(aa)%32))&j)+1024)
pJ= *_i32(a,uint32(l0+int32(uint32(cG)>>(uint(ab)%32))&j))
pK= *_i32(a,uint32(l0+int32(uint32(cG)>>(uint(ac)%32))&j)+2048)
pL= *_i32(a,uint32(l0+cG&ad<<(uint(ae)%32))+3072)
cH=oy^(pI+pJ^pK+pL)^cF
pM= *_i32(a,uint32(l0+cH&ad<<(uint(ae)%32))+3072)
pN= *_i32(a,uint32(l0+int32(uint32(cH)>>(uint(ac)%32))&j)+2048)
pO= *_i32(a,uint32(l0+int32(uint32(cH)>>(uint(aa)%32))&j)+1024)
pP= *_i32(a,uint32(l0+int32(uint32(cH)>>(uint(ab)%32))&j))
pQ= *_i32(a,uint32(l0)+uint32(_consts[114]))
pR= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eK))=pR^cH
*_i32(a,uint32(eL))=pQ^(pM+(pN^(pO+pP)))^cG
eM= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[99]))=eM
eN= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[98]))=eN
eO=b+12
eP=b+8
pS= *_i32(a,uint32(l0)+uint32(_consts[100]))
pT= *_i32(a,uint32(l0)+uint32(_consts[101]))
pU= *_i32(a,uint32(l0)+uint32(_consts[102]))
pV= *_i32(a,uint32(l0)+uint32(_consts[103]))
pW= *_i32(a,uint32(l0)+uint32(_consts[104]))
pX= *_i32(a,uint32(l0)+uint32(_consts[105]))
pY= *_i32(a,uint32(l0)+uint32(_consts[106]))
pZ= *_i32(a,uint32(l0)+uint32(_consts[107]))
p0= *_i32(a,uint32(l0)+uint32(_consts[108]))
p1= *_i32(a,uint32(l0)+uint32(_consts[109]))
p2= *_i32(a,uint32(l0)+uint32(_consts[110]))
p3= *_i32(a,uint32(l0)+uint32(_consts[111]))
p4= *_i32(a,uint32(l0)+uint32(_consts[112]))
p5= *_i32(a,uint32(eO))
cI=p4^p5
af=14
k=1020
p6= *_i32(a,uint32(l0+int32(uint32(cI)>>(uint(af)%32))&k)+1024)
ag=22
p7= *_i32(a,uint32(l0+int32(uint32(cI)>>(uint(ag)%32))&k))
ah=6
p8= *_i32(a,uint32(l0+int32(uint32(cI)>>(uint(ah)%32))&k)+2048)
ai=255
aj=2
p9= *_i32(a,uint32(l0+cI&ai<<(uint(aj)%32))+3072)
qa= *_i32(a,uint32(l0)+uint32(_consts[113]))
qb= *_i32(a,uint32(eP))
cJ=p6+p7^p8+p9^(qa^qb)
qc= *_i32(a,uint32(l0+int32(uint32(cJ)>>(uint(af)%32))&k)+1024)
qd= *_i32(a,uint32(l0+int32(uint32(cJ)>>(uint(ag)%32))&k))
qe= *_i32(a,uint32(l0+int32(uint32(cJ)>>(uint(ah)%32))&k)+2048)
qf= *_i32(a,uint32(l0+cJ&ai<<(uint(aj)%32))+3072)
cK=p3^(qc+qd^qe+qf)^cI
qg= *_i32(a,uint32(l0+int32(uint32(cK)>>(uint(af)%32))&k)+1024)
qh= *_i32(a,uint32(l0+int32(uint32(cK)>>(uint(ag)%32))&k))
qi= *_i32(a,uint32(l0+int32(uint32(cK)>>(uint(ah)%32))&k)+2048)
qj= *_i32(a,uint32(l0+cK&ai<<(uint(aj)%32))+3072)
cL=p2^(qg+qh^qi+qj)^cJ
qk= *_i32(a,uint32(l0+int32(uint32(cL)>>(uint(af)%32))&k)+1024)
ql= *_i32(a,uint32(l0+int32(uint32(cL)>>(uint(ag)%32))&k))
qm= *_i32(a,uint32(l0+int32(uint32(cL)>>(uint(ah)%32))&k)+2048)
qn= *_i32(a,uint32(l0+cL&ai<<(uint(aj)%32))+3072)
cM=p1^(qk+ql^qm+qn)^cK
qo= *_i32(a,uint32(l0+int32(uint32(cM)>>(uint(af)%32))&k)+1024)
qp= *_i32(a,uint32(l0+int32(uint32(cM)>>(uint(ag)%32))&k))
qq= *_i32(a,uint32(l0+int32(uint32(cM)>>(uint(ah)%32))&k)+2048)
qr= *_i32(a,uint32(l0+cM&ai<<(uint(aj)%32))+3072)
cN=p0^(qo+qp^qq+qr)^cL
qs= *_i32(a,uint32(l0+int32(uint32(cN)>>(uint(af)%32))&k)+1024)
qt= *_i32(a,uint32(l0+int32(uint32(cN)>>(uint(ag)%32))&k))
qu= *_i32(a,uint32(l0+int32(uint32(cN)>>(uint(ah)%32))&k)+2048)
qv= *_i32(a,uint32(l0+cN&ai<<(uint(aj)%32))+3072)
cO=pZ^(qs+qt^qu+qv)^cM
qw= *_i32(a,uint32(l0+int32(uint32(cO)>>(uint(af)%32))&k)+1024)
qx= *_i32(a,uint32(l0+int32(uint32(cO)>>(uint(ag)%32))&k))
qy= *_i32(a,uint32(l0+int32(uint32(cO)>>(uint(ah)%32))&k)+2048)
qz= *_i32(a,uint32(l0+cO&ai<<(uint(aj)%32))+3072)
cP=pY^(qw+qx^qy+qz)^cN
qA= *_i32(a,uint32(l0+int32(uint32(cP)>>(uint(af)%32))&k)+1024)
qB= *_i32(a,uint32(l0+int32(uint32(cP)>>(uint(ag)%32))&k))
qC= *_i32(a,uint32(l0+int32(uint32(cP)>>(uint(ah)%32))&k)+2048)
qD= *_i32(a,uint32(l0+cP&ai<<(uint(aj)%32))+3072)
cQ=pX^(qA+qB^qC+qD)^cO
qE= *_i32(a,uint32(l0+int32(uint32(cQ)>>(uint(af)%32))&k)+1024)
qF= *_i32(a,uint32(l0+int32(uint32(cQ)>>(uint(ag)%32))&k))
qG= *_i32(a,uint32(l0+int32(uint32(cQ)>>(uint(ah)%32))&k)+2048)
qH= *_i32(a,uint32(l0+cQ&ai<<(uint(aj)%32))+3072)
cR=pW^(qE+qF^qG+qH)^cP
qI= *_i32(a,uint32(l0+int32(uint32(cR)>>(uint(af)%32))&k)+1024)
qJ= *_i32(a,uint32(l0+int32(uint32(cR)>>(uint(ag)%32))&k))
qK= *_i32(a,uint32(l0+int32(uint32(cR)>>(uint(ah)%32))&k)+2048)
qL= *_i32(a,uint32(l0+cR&ai<<(uint(aj)%32))+3072)
cS=pV^(qI+qJ^qK+qL)^cQ
qM= *_i32(a,uint32(l0+int32(uint32(cS)>>(uint(af)%32))&k)+1024)
qN= *_i32(a,uint32(l0+int32(uint32(cS)>>(uint(ag)%32))&k))
qO= *_i32(a,uint32(l0+int32(uint32(cS)>>(uint(ah)%32))&k)+2048)
qP= *_i32(a,uint32(l0+cS&ai<<(uint(aj)%32))+3072)
cT=pU^(qM+qN^qO+qP)^cR
qQ= *_i32(a,uint32(l0+int32(uint32(cT)>>(uint(af)%32))&k)+1024)
qR= *_i32(a,uint32(l0+int32(uint32(cT)>>(uint(ag)%32))&k))
qS= *_i32(a,uint32(l0+int32(uint32(cT)>>(uint(ah)%32))&k)+2048)
qT= *_i32(a,uint32(l0+cT&ai<<(uint(aj)%32))+3072)
cU=pT^(qQ+qR^qS+qT)^cS
qU= *_i32(a,uint32(l0+int32(uint32(cU)>>(uint(af)%32))&k)+1024)
qV= *_i32(a,uint32(l0+int32(uint32(cU)>>(uint(ag)%32))&k))
qW= *_i32(a,uint32(l0+int32(uint32(cU)>>(uint(ah)%32))&k)+2048)
qX= *_i32(a,uint32(l0+cU&ai<<(uint(aj)%32))+3072)
cV=pS^(qU+qV^qW+qX)^cT
qY= *_i32(a,uint32(l0+int32(uint32(cV)>>(uint(af)%32))&k)+1024)
qZ= *_i32(a,uint32(l0+int32(uint32(cV)>>(uint(ag)%32))&k))
q0= *_i32(a,uint32(l0+int32(uint32(cV)>>(uint(ah)%32))&k)+2048)
q1= *_i32(a,uint32(l0+cV&ai<<(uint(aj)%32))+3072)
cW=eM^(qY+qZ^q0+q1)^cU
q2= *_i32(a,uint32(l0+int32(uint32(cW)>>(uint(af)%32))&k)+1024)
q3= *_i32(a,uint32(l0+int32(uint32(cW)>>(uint(ag)%32))&k))
q4= *_i32(a,uint32(l0+int32(uint32(cW)>>(uint(ah)%32))&k)+2048)
q5= *_i32(a,uint32(l0+cW&ai<<(uint(aj)%32))+3072)
cX=eN^(q2+q3^q4+q5)^cV
q6= *_i32(a,uint32(l0+cX&ai<<(uint(aj)%32))+3072)
q7= *_i32(a,uint32(l0+int32(uint32(cX)>>(uint(ah)%32))&k)+2048)
q8= *_i32(a,uint32(l0+int32(uint32(cX)>>(uint(af)%32))&k)+1024)
q9= *_i32(a,uint32(l0+int32(uint32(cX)>>(uint(ag)%32))&k))
ra= *_i32(a,uint32(l0)+uint32(_consts[114]))
rb= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eO))=rb^cX
*_i32(a,uint32(eP))=ra^(q6+(q7^(q8+q9)))^cW
rc= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+uint32(_consts[114]))=rc
rd= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+uint32(_consts[115]))=rd
d0=l0
eQ= -2
for{eR=b+12
eS=b+8
re= *_i32(a,uint32(l0)+uint32(_consts[98]))
rf= *_i32(a,uint32(l0)+uint32(_consts[99]))
rg= *_i32(a,uint32(l0)+uint32(_consts[100]))
rh= *_i32(a,uint32(l0)+uint32(_consts[101]))
ri= *_i32(a,uint32(l0)+uint32(_consts[102]))
rj= *_i32(a,uint32(l0)+uint32(_consts[103]))
rk= *_i32(a,uint32(l0)+uint32(_consts[104]))
rl= *_i32(a,uint32(l0)+uint32(_consts[105]))
rm= *_i32(a,uint32(l0)+uint32(_consts[106]))
rn= *_i32(a,uint32(l0)+uint32(_consts[107]))
ro= *_i32(a,uint32(l0)+uint32(_consts[108]))
rp= *_i32(a,uint32(l0)+uint32(_consts[109]))
rq= *_i32(a,uint32(l0)+uint32(_consts[110]))
rr= *_i32(a,uint32(l0)+uint32(_consts[111]))
rs= *_i32(a,uint32(l0)+uint32(_consts[112]))
rt= *_i32(a,uint32(eR))
cY=rs^rt
ak=14
l=1020
ru= *_i32(a,uint32(l0+int32(uint32(cY)>>(uint(ak)%32))&l)+1024)
al=22
rv= *_i32(a,uint32(l0+int32(uint32(cY)>>(uint(al)%32))&l))
am=6
rw= *_i32(a,uint32(l0+int32(uint32(cY)>>(uint(am)%32))&l)+2048)
an=255
ao=2
rx= *_i32(a,uint32(l0+cY&an<<(uint(ao)%32))+3072)
ry= *_i32(a,uint32(l0)+uint32(_consts[113]))
rz= *_i32(a,uint32(eS))
cZ=ru+rv^rw+rx^(ry^rz)
rA= *_i32(a,uint32(l0+int32(uint32(cZ)>>(uint(ak)%32))&l)+1024)
rB= *_i32(a,uint32(l0+int32(uint32(cZ)>>(uint(al)%32))&l))
rC= *_i32(a,uint32(l0+int32(uint32(cZ)>>(uint(am)%32))&l)+2048)
rD= *_i32(a,uint32(l0+cZ&an<<(uint(ao)%32))+3072)
c0=rr^(rA+rB^rC+rD)^cY
rE= *_i32(a,uint32(l0+int32(uint32(c0)>>(uint(ak)%32))&l)+1024)
rF= *_i32(a,uint32(l0+int32(uint32(c0)>>(uint(al)%32))&l))
rG= *_i32(a,uint32(l0+int32(uint32(c0)>>(uint(am)%32))&l)+2048)
rH= *_i32(a,uint32(l0+c0&an<<(uint(ao)%32))+3072)
c1=rq^(rE+rF^rG+rH)^cZ
rI= *_i32(a,uint32(l0+int32(uint32(c1)>>(uint(ak)%32))&l)+1024)
rJ= *_i32(a,uint32(l0+int32(uint32(c1)>>(uint(al)%32))&l))
rK= *_i32(a,uint32(l0+int32(uint32(c1)>>(uint(am)%32))&l)+2048)
rL= *_i32(a,uint32(l0+c1&an<<(uint(ao)%32))+3072)
c2=rp^(rI+rJ^rK+rL)^c0
rM= *_i32(a,uint32(l0+int32(uint32(c2)>>(uint(ak)%32))&l)+1024)
rN= *_i32(a,uint32(l0+int32(uint32(c2)>>(uint(al)%32))&l))
rO= *_i32(a,uint32(l0+int32(uint32(c2)>>(uint(am)%32))&l)+2048)
rP= *_i32(a,uint32(l0+c2&an<<(uint(ao)%32))+3072)
c3=ro^(rM+rN^rO+rP)^c1
rQ= *_i32(a,uint32(l0+int32(uint32(c3)>>(uint(ak)%32))&l)+1024)
rR= *_i32(a,uint32(l0+int32(uint32(c3)>>(uint(al)%32))&l))
rS= *_i32(a,uint32(l0+int32(uint32(c3)>>(uint(am)%32))&l)+2048)
rT= *_i32(a,uint32(l0+c3&an<<(uint(ao)%32))+3072)
c4=rn^(rQ+rR^rS+rT)^c2
rU= *_i32(a,uint32(l0+int32(uint32(c4)>>(uint(ak)%32))&l)+1024)
rV= *_i32(a,uint32(l0+int32(uint32(c4)>>(uint(al)%32))&l))
rW= *_i32(a,uint32(l0+int32(uint32(c4)>>(uint(am)%32))&l)+2048)
rX= *_i32(a,uint32(l0+c4&an<<(uint(ao)%32))+3072)
c5=rm^(rU+rV^rW+rX)^c3
rY= *_i32(a,uint32(l0+int32(uint32(c5)>>(uint(ak)%32))&l)+1024)
rZ= *_i32(a,uint32(l0+int32(uint32(c5)>>(uint(al)%32))&l))
r0= *_i32(a,uint32(l0+int32(uint32(c5)>>(uint(am)%32))&l)+2048)
r1= *_i32(a,uint32(l0+c5&an<<(uint(ao)%32))+3072)
c6=rl^(rY+rZ^r0+r1)^c4
r2= *_i32(a,uint32(l0+int32(uint32(c6)>>(uint(ak)%32))&l)+1024)
r3= *_i32(a,uint32(l0+int32(uint32(c6)>>(uint(al)%32))&l))
r4= *_i32(a,uint32(l0+int32(uint32(c6)>>(uint(am)%32))&l)+2048)
r5= *_i32(a,uint32(l0+c6&an<<(uint(ao)%32))+3072)
c7=rk^(r2+r3^r4+r5)^c5
r6= *_i32(a,uint32(l0+int32(uint32(c7)>>(uint(ak)%32))&l)+1024)
r7= *_i32(a,uint32(l0+int32(uint32(c7)>>(uint(al)%32))&l))
r8= *_i32(a,uint32(l0+int32(uint32(c7)>>(uint(am)%32))&l)+2048)
r9= *_i32(a,uint32(l0+c7&an<<(uint(ao)%32))+3072)
c8=rj^(r6+r7^r8+r9)^c6
sa= *_i32(a,uint32(l0+int32(uint32(c8)>>(uint(ak)%32))&l)+1024)
sb= *_i32(a,uint32(l0+int32(uint32(c8)>>(uint(al)%32))&l))
sc= *_i32(a,uint32(l0+int32(uint32(c8)>>(uint(am)%32))&l)+2048)
sd= *_i32(a,uint32(l0+c8&an<<(uint(ao)%32))+3072)
c9=ri^(sa+sb^sc+sd)^c7
se= *_i32(a,uint32(l0+int32(uint32(c9)>>(uint(ak)%32))&l)+1024)
sf= *_i32(a,uint32(l0+int32(uint32(c9)>>(uint(al)%32))&l))
sg= *_i32(a,uint32(l0+int32(uint32(c9)>>(uint(am)%32))&l)+2048)
sh= *_i32(a,uint32(l0+c9&an<<(uint(ao)%32))+3072)
da=rh^(se+sf^sg+sh)^c8
si= *_i32(a,uint32(l0+int32(uint32(da)>>(uint(ak)%32))&l)+1024)
sj= *_i32(a,uint32(l0+int32(uint32(da)>>(uint(al)%32))&l))
sk= *_i32(a,uint32(l0+int32(uint32(da)>>(uint(am)%32))&l)+2048)
sl= *_i32(a,uint32(l0+da&an<<(uint(ao)%32))+3072)
db=rg^(si+sj^sk+sl)^c9
sm= *_i32(a,uint32(l0+int32(uint32(db)>>(uint(ak)%32))&l)+1024)
sn= *_i32(a,uint32(l0+int32(uint32(db)>>(uint(al)%32))&l))
so= *_i32(a,uint32(l0+int32(uint32(db)>>(uint(am)%32))&l)+2048)
sp= *_i32(a,uint32(l0+db&an<<(uint(ao)%32))+3072)
dc=rf^(sm+sn^so+sp)^da
sq= *_i32(a,uint32(l0+int32(uint32(dc)>>(uint(ak)%32))&l)+1024)
sr= *_i32(a,uint32(l0+int32(uint32(dc)>>(uint(al)%32))&l))
ss= *_i32(a,uint32(l0+int32(uint32(dc)>>(uint(am)%32))&l)+2048)
st= *_i32(a,uint32(l0+dc&an<<(uint(ao)%32))+3072)
dd=re^(sq+sr^ss+st)^db
su= *_i32(a,uint32(l0+dd&an<<(uint(ao)%32))+3072)
sv= *_i32(a,uint32(l0+int32(uint32(dd)>>(uint(am)%32))&l)+2048)
sw= *_i32(a,uint32(l0+int32(uint32(dd)>>(uint(ak)%32))&l)+1024)
sx= *_i32(a,uint32(l0+int32(uint32(dd)>>(uint(al)%32))&l))
sy= *_i32(a,uint32(l0)+uint32(_consts[114]))
sz= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eR))=sz^dd
*_i32(a,uint32(eS))=sy^(su+(sv^(sw+sx)))^dc
sA= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d0))=sA
sB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d0+4))=sB
eT=eQ+2
if uint32(eT)<254{d0=d0+8
eQ=eT
continue
}
break
break
}
d1=l0+1028
eU= -2
for{eV=b+12
eW=b+8
sC= *_i32(a,uint32(l0)+uint32(_consts[98]))
sD= *_i32(a,uint32(l0)+uint32(_consts[99]))
sE= *_i32(a,uint32(l0)+uint32(_consts[100]))
sF= *_i32(a,uint32(l0)+uint32(_consts[101]))
sG= *_i32(a,uint32(l0)+uint32(_consts[102]))
sH= *_i32(a,uint32(l0)+uint32(_consts[103]))
sI= *_i32(a,uint32(l0)+uint32(_consts[104]))
sJ= *_i32(a,uint32(l0)+uint32(_consts[105]))
sK= *_i32(a,uint32(l0)+uint32(_consts[106]))
sL= *_i32(a,uint32(l0)+uint32(_consts[107]))
sM= *_i32(a,uint32(l0)+uint32(_consts[108]))
sN= *_i32(a,uint32(l0)+uint32(_consts[109]))
sO= *_i32(a,uint32(l0)+uint32(_consts[110]))
sP= *_i32(a,uint32(l0)+uint32(_consts[111]))
sQ= *_i32(a,uint32(l0)+uint32(_consts[112]))
sR= *_i32(a,uint32(eV))
de=sQ^sR
ap=14
n=1020
sS= *_i32(a,uint32(l0+int32(uint32(de)>>(uint(ap)%32))&n)+1024)
aq=22
sT= *_i32(a,uint32(l0+int32(uint32(de)>>(uint(aq)%32))&n))
ar=6
sU= *_i32(a,uint32(l0+int32(uint32(de)>>(uint(ar)%32))&n)+2048)
as=255
at=2
sV= *_i32(a,uint32(l0+de&as<<(uint(at)%32))+3072)
sW= *_i32(a,uint32(l0)+uint32(_consts[113]))
sX= *_i32(a,uint32(eW))
df=sS+sT^sU+sV^(sW^sX)
sY= *_i32(a,uint32(l0+int32(uint32(df)>>(uint(ap)%32))&n)+1024)
sZ= *_i32(a,uint32(l0+int32(uint32(df)>>(uint(aq)%32))&n))
s0= *_i32(a,uint32(l0+int32(uint32(df)>>(uint(ar)%32))&n)+2048)
s1= *_i32(a,uint32(l0+df&as<<(uint(at)%32))+3072)
dg=sP^(sY+sZ^s0+s1)^de
s2= *_i32(a,uint32(l0+int32(uint32(dg)>>(uint(ap)%32))&n)+1024)
s3= *_i32(a,uint32(l0+int32(uint32(dg)>>(uint(aq)%32))&n))
s4= *_i32(a,uint32(l0+int32(uint32(dg)>>(uint(ar)%32))&n)+2048)
s5= *_i32(a,uint32(l0+dg&as<<(uint(at)%32))+3072)
dh=sO^(s2+s3^s4+s5)^df
s6= *_i32(a,uint32(l0+int32(uint32(dh)>>(uint(ap)%32))&n)+1024)
s7= *_i32(a,uint32(l0+int32(uint32(dh)>>(uint(aq)%32))&n))
s8= *_i32(a,uint32(l0+int32(uint32(dh)>>(uint(ar)%32))&n)+2048)
s9= *_i32(a,uint32(l0+dh&as<<(uint(at)%32))+3072)
di=sN^(s6+s7^s8+s9)^dg
ta= *_i32(a,uint32(l0+int32(uint32(di)>>(uint(ap)%32))&n)+1024)
tb= *_i32(a,uint32(l0+int32(uint32(di)>>(uint(aq)%32))&n))
tc= *_i32(a,uint32(l0+int32(uint32(di)>>(uint(ar)%32))&n)+2048)
td= *_i32(a,uint32(l0+di&as<<(uint(at)%32))+3072)
dj=sM^(ta+tb^tc+td)^dh
te= *_i32(a,uint32(l0+int32(uint32(dj)>>(uint(ap)%32))&n)+1024)
tf= *_i32(a,uint32(l0+int32(uint32(dj)>>(uint(aq)%32))&n))
tg= *_i32(a,uint32(l0+int32(uint32(dj)>>(uint(ar)%32))&n)+2048)
th= *_i32(a,uint32(l0+dj&as<<(uint(at)%32))+3072)
dk=sL^(te+tf^tg+th)^di
ti= *_i32(a,uint32(l0+int32(uint32(dk)>>(uint(ap)%32))&n)+1024)
tj= *_i32(a,uint32(l0+int32(uint32(dk)>>(uint(aq)%32))&n))
tk= *_i32(a,uint32(l0+int32(uint32(dk)>>(uint(ar)%32))&n)+2048)
tl= *_i32(a,uint32(l0+dk&as<<(uint(at)%32))+3072)
dl=sK^(ti+tj^tk+tl)^dj
tm= *_i32(a,uint32(l0+int32(uint32(dl)>>(uint(ap)%32))&n)+1024)
tn= *_i32(a,uint32(l0+int32(uint32(dl)>>(uint(aq)%32))&n))
to= *_i32(a,uint32(l0+int32(uint32(dl)>>(uint(ar)%32))&n)+2048)
tp= *_i32(a,uint32(l0+dl&as<<(uint(at)%32))+3072)
dm=sJ^(tm+tn^to+tp)^dk
tq= *_i32(a,uint32(l0+int32(uint32(dm)>>(uint(ap)%32))&n)+1024)
tr= *_i32(a,uint32(l0+int32(uint32(dm)>>(uint(aq)%32))&n))
ts= *_i32(a,uint32(l0+int32(uint32(dm)>>(uint(ar)%32))&n)+2048)
tt= *_i32(a,uint32(l0+dm&as<<(uint(at)%32))+3072)
dn=sI^(tq+tr^ts+tt)^dl
tu= *_i32(a,uint32(l0+int32(uint32(dn)>>(uint(ap)%32))&n)+1024)
tv= *_i32(a,uint32(l0+int32(uint32(dn)>>(uint(aq)%32))&n))
tw= *_i32(a,uint32(l0+int32(uint32(dn)>>(uint(ar)%32))&n)+2048)
tx= *_i32(a,uint32(l0+dn&as<<(uint(at)%32))+3072)
do=sH^(tu+tv^tw+tx)^dm
ty= *_i32(a,uint32(l0+int32(uint32(do)>>(uint(ap)%32))&n)+1024)
tz= *_i32(a,uint32(l0+int32(uint32(do)>>(uint(aq)%32))&n))
tA= *_i32(a,uint32(l0+int32(uint32(do)>>(uint(ar)%32))&n)+2048)
tB= *_i32(a,uint32(l0+do&as<<(uint(at)%32))+3072)
dp=sG^(ty+tz^tA+tB)^dn
tC= *_i32(a,uint32(l0+int32(uint32(dp)>>(uint(ap)%32))&n)+1024)
tD= *_i32(a,uint32(l0+int32(uint32(dp)>>(uint(aq)%32))&n))
tE= *_i32(a,uint32(l0+int32(uint32(dp)>>(uint(ar)%32))&n)+2048)
tF= *_i32(a,uint32(l0+dp&as<<(uint(at)%32))+3072)
dq=sF^(tC+tD^tE+tF)^do
tG= *_i32(a,uint32(l0+int32(uint32(dq)>>(uint(ap)%32))&n)+1024)
tH= *_i32(a,uint32(l0+int32(uint32(dq)>>(uint(aq)%32))&n))
tI= *_i32(a,uint32(l0+int32(uint32(dq)>>(uint(ar)%32))&n)+2048)
tJ= *_i32(a,uint32(l0+dq&as<<(uint(at)%32))+3072)
dr=sE^(tG+tH^tI+tJ)^dp
tK= *_i32(a,uint32(l0+int32(uint32(dr)>>(uint(ap)%32))&n)+1024)
tL= *_i32(a,uint32(l0+int32(uint32(dr)>>(uint(aq)%32))&n))
tM= *_i32(a,uint32(l0+int32(uint32(dr)>>(uint(ar)%32))&n)+2048)
tN= *_i32(a,uint32(l0+dr&as<<(uint(at)%32))+3072)
ds=sD^(tK+tL^tM+tN)^dq
tO= *_i32(a,uint32(l0+int32(uint32(ds)>>(uint(ap)%32))&n)+1024)
tP= *_i32(a,uint32(l0+int32(uint32(ds)>>(uint(aq)%32))&n))
tQ= *_i32(a,uint32(l0+int32(uint32(ds)>>(uint(ar)%32))&n)+2048)
tR= *_i32(a,uint32(l0+ds&as<<(uint(at)%32))+3072)
dt=sC^(tO+tP^tQ+tR)^dr
tS= *_i32(a,uint32(l0+dt&as<<(uint(at)%32))+3072)
tT= *_i32(a,uint32(l0+int32(uint32(dt)>>(uint(ar)%32))&n)+2048)
tU= *_i32(a,uint32(l0+int32(uint32(dt)>>(uint(ap)%32))&n)+1024)
tV= *_i32(a,uint32(l0+int32(uint32(dt)>>(uint(aq)%32))&n))
tW= *_i32(a,uint32(l0)+uint32(_consts[114]))
tX= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eV))=tX^dt
*_i32(a,uint32(eW))=tW^(tS+(tT^(tU+tV)))^ds
tY= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d1-4))=tY
tZ= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d1))=tZ
eX=eU+2
if uint32(eX)<254{d1=d1+8
eU=eX
continue
}
break
break
}
d2=l0+2052
eY= -2
for{eZ=b+12
e0=b+8
t0= *_i32(a,uint32(l0)+uint32(_consts[98]))
t1= *_i32(a,uint32(l0)+uint32(_consts[99]))
t2= *_i32(a,uint32(l0)+uint32(_consts[100]))
t3= *_i32(a,uint32(l0)+uint32(_consts[101]))
t4= *_i32(a,uint32(l0)+uint32(_consts[102]))
t5= *_i32(a,uint32(l0)+uint32(_consts[103]))
t6= *_i32(a,uint32(l0)+uint32(_consts[104]))
t7= *_i32(a,uint32(l0)+uint32(_consts[105]))
t8= *_i32(a,uint32(l0)+uint32(_consts[106]))
t9= *_i32(a,uint32(l0)+uint32(_consts[107]))
ua= *_i32(a,uint32(l0)+uint32(_consts[108]))
ub= *_i32(a,uint32(l0)+uint32(_consts[109]))
uc= *_i32(a,uint32(l0)+uint32(_consts[110]))
ud= *_i32(a,uint32(l0)+uint32(_consts[111]))
ue= *_i32(a,uint32(l0)+uint32(_consts[112]))
uf= *_i32(a,uint32(eZ))
du=ue^uf
au=14
o=1020
ug= *_i32(a,uint32(l0+int32(uint32(du)>>(uint(au)%32))&o)+1024)
av=22
uh= *_i32(a,uint32(l0+int32(uint32(du)>>(uint(av)%32))&o))
aw=6
ui= *_i32(a,uint32(l0+int32(uint32(du)>>(uint(aw)%32))&o)+2048)
ax=255
ay=2
uj= *_i32(a,uint32(l0+du&ax<<(uint(ay)%32))+3072)
uk= *_i32(a,uint32(l0)+uint32(_consts[113]))
ul= *_i32(a,uint32(e0))
dv=ug+uh^ui+uj^(uk^ul)
um= *_i32(a,uint32(l0+int32(uint32(dv)>>(uint(au)%32))&o)+1024)
un= *_i32(a,uint32(l0+int32(uint32(dv)>>(uint(av)%32))&o))
uo= *_i32(a,uint32(l0+int32(uint32(dv)>>(uint(aw)%32))&o)+2048)
up= *_i32(a,uint32(l0+dv&ax<<(uint(ay)%32))+3072)
dw=ud^(um+un^uo+up)^du
uq= *_i32(a,uint32(l0+int32(uint32(dw)>>(uint(au)%32))&o)+1024)
ur= *_i32(a,uint32(l0+int32(uint32(dw)>>(uint(av)%32))&o))
us= *_i32(a,uint32(l0+int32(uint32(dw)>>(uint(aw)%32))&o)+2048)
ut= *_i32(a,uint32(l0+dw&ax<<(uint(ay)%32))+3072)
dx=uc^(uq+ur^us+ut)^dv
uu= *_i32(a,uint32(l0+int32(uint32(dx)>>(uint(au)%32))&o)+1024)
uv= *_i32(a,uint32(l0+int32(uint32(dx)>>(uint(av)%32))&o))
uw= *_i32(a,uint32(l0+int32(uint32(dx)>>(uint(aw)%32))&o)+2048)
ux= *_i32(a,uint32(l0+dx&ax<<(uint(ay)%32))+3072)
dy=ub^(uu+uv^uw+ux)^dw
uy= *_i32(a,uint32(l0+int32(uint32(dy)>>(uint(au)%32))&o)+1024)
uz= *_i32(a,uint32(l0+int32(uint32(dy)>>(uint(av)%32))&o))
uA= *_i32(a,uint32(l0+int32(uint32(dy)>>(uint(aw)%32))&o)+2048)
uB= *_i32(a,uint32(l0+dy&ax<<(uint(ay)%32))+3072)
dz=ua^(uy+uz^uA+uB)^dx
uC= *_i32(a,uint32(l0+int32(uint32(dz)>>(uint(au)%32))&o)+1024)
uD= *_i32(a,uint32(l0+int32(uint32(dz)>>(uint(av)%32))&o))
uE= *_i32(a,uint32(l0+int32(uint32(dz)>>(uint(aw)%32))&o)+2048)
uF= *_i32(a,uint32(l0+dz&ax<<(uint(ay)%32))+3072)
dA=t9^(uC+uD^uE+uF)^dy
uG= *_i32(a,uint32(l0+int32(uint32(dA)>>(uint(au)%32))&o)+1024)
uH= *_i32(a,uint32(l0+int32(uint32(dA)>>(uint(av)%32))&o))
uI= *_i32(a,uint32(l0+int32(uint32(dA)>>(uint(aw)%32))&o)+2048)
uJ= *_i32(a,uint32(l0+dA&ax<<(uint(ay)%32))+3072)
dB=t8^(uG+uH^uI+uJ)^dz
uK= *_i32(a,uint32(l0+int32(uint32(dB)>>(uint(au)%32))&o)+1024)
uL= *_i32(a,uint32(l0+int32(uint32(dB)>>(uint(av)%32))&o))
uM= *_i32(a,uint32(l0+int32(uint32(dB)>>(uint(aw)%32))&o)+2048)
uN= *_i32(a,uint32(l0+dB&ax<<(uint(ay)%32))+3072)
dC=t7^(uK+uL^uM+uN)^dA
uO= *_i32(a,uint32(l0+int32(uint32(dC)>>(uint(au)%32))&o)+1024)
uP= *_i32(a,uint32(l0+int32(uint32(dC)>>(uint(av)%32))&o))
uQ= *_i32(a,uint32(l0+int32(uint32(dC)>>(uint(aw)%32))&o)+2048)
uR= *_i32(a,uint32(l0+dC&ax<<(uint(ay)%32))+3072)
dD=t6^(uO+uP^uQ+uR)^dB
uS= *_i32(a,uint32(l0+int32(uint32(dD)>>(uint(au)%32))&o)+1024)
uT= *_i32(a,uint32(l0+int32(uint32(dD)>>(uint(av)%32))&o))
uU= *_i32(a,uint32(l0+int32(uint32(dD)>>(uint(aw)%32))&o)+2048)
uV= *_i32(a,uint32(l0+dD&ax<<(uint(ay)%32))+3072)
dE=t5^(uS+uT^uU+uV)^dC
uW= *_i32(a,uint32(l0+int32(uint32(dE)>>(uint(au)%32))&o)+1024)
uX= *_i32(a,uint32(l0+int32(uint32(dE)>>(uint(av)%32))&o))
uY= *_i32(a,uint32(l0+int32(uint32(dE)>>(uint(aw)%32))&o)+2048)
uZ= *_i32(a,uint32(l0+dE&ax<<(uint(ay)%32))+3072)
dF=t4^(uW+uX^uY+uZ)^dD
u0= *_i32(a,uint32(l0+int32(uint32(dF)>>(uint(au)%32))&o)+1024)
u1= *_i32(a,uint32(l0+int32(uint32(dF)>>(uint(av)%32))&o))
u2= *_i32(a,uint32(l0+int32(uint32(dF)>>(uint(aw)%32))&o)+2048)
u3= *_i32(a,uint32(l0+dF&ax<<(uint(ay)%32))+3072)
dG=t3^(u0+u1^u2+u3)^dE
u4= *_i32(a,uint32(l0+int32(uint32(dG)>>(uint(au)%32))&o)+1024)
u5= *_i32(a,uint32(l0+int32(uint32(dG)>>(uint(av)%32))&o))
u6= *_i32(a,uint32(l0+int32(uint32(dG)>>(uint(aw)%32))&o)+2048)
u7= *_i32(a,uint32(l0+dG&ax<<(uint(ay)%32))+3072)
dH=t2^(u4+u5^u6+u7)^dF
u8= *_i32(a,uint32(l0+int32(uint32(dH)>>(uint(au)%32))&o)+1024)
u9= *_i32(a,uint32(l0+int32(uint32(dH)>>(uint(av)%32))&o))
va= *_i32(a,uint32(l0+int32(uint32(dH)>>(uint(aw)%32))&o)+2048)
vb= *_i32(a,uint32(l0+dH&ax<<(uint(ay)%32))+3072)
dI=t1^(u8+u9^va+vb)^dG
vc= *_i32(a,uint32(l0+int32(uint32(dI)>>(uint(au)%32))&o)+1024)
vd= *_i32(a,uint32(l0+int32(uint32(dI)>>(uint(av)%32))&o))
ve= *_i32(a,uint32(l0+int32(uint32(dI)>>(uint(aw)%32))&o)+2048)
vf= *_i32(a,uint32(l0+dI&ax<<(uint(ay)%32))+3072)
dJ=t0^(vc+vd^ve+vf)^dH
vg= *_i32(a,uint32(l0+dJ&ax<<(uint(ay)%32))+3072)
vh= *_i32(a,uint32(l0+int32(uint32(dJ)>>(uint(aw)%32))&o)+2048)
vi= *_i32(a,uint32(l0+int32(uint32(dJ)>>(uint(au)%32))&o)+1024)
vj= *_i32(a,uint32(l0+int32(uint32(dJ)>>(uint(av)%32))&o))
vk= *_i32(a,uint32(l0)+uint32(_consts[114]))
vl= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(eZ))=vl^dJ
*_i32(a,uint32(e0))=vk^(vg+(vh^(vi+vj)))^dI
vm= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d2-4))=vm
vn= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d2))=vn
e1=eY+2
if uint32(e1)<254{d2=d2+8
eY=e1
continue
}
break
break
}
d3=l0+3076
e2= -2
for{e3=b+12
e4=b+8
vo= *_i32(a,uint32(l0)+uint32(_consts[98]))
vp= *_i32(a,uint32(l0)+uint32(_consts[99]))
vq= *_i32(a,uint32(l0)+uint32(_consts[100]))
vr= *_i32(a,uint32(l0)+uint32(_consts[101]))
vs= *_i32(a,uint32(l0)+uint32(_consts[102]))
vt= *_i32(a,uint32(l0)+uint32(_consts[103]))
vu= *_i32(a,uint32(l0)+uint32(_consts[104]))
vv= *_i32(a,uint32(l0)+uint32(_consts[105]))
vw= *_i32(a,uint32(l0)+uint32(_consts[106]))
vx= *_i32(a,uint32(l0)+uint32(_consts[107]))
vy= *_i32(a,uint32(l0)+uint32(_consts[108]))
vz= *_i32(a,uint32(l0)+uint32(_consts[109]))
vA= *_i32(a,uint32(l0)+uint32(_consts[110]))
vB= *_i32(a,uint32(l0)+uint32(_consts[111]))
vC= *_i32(a,uint32(l0)+uint32(_consts[112]))
vD= *_i32(a,uint32(e3))
dK=vC^vD
az=14
p=1020
vE= *_i32(a,uint32(l0+int32(uint32(dK)>>(uint(az)%32))&p)+1024)
aA=22
vF= *_i32(a,uint32(l0+int32(uint32(dK)>>(uint(aA)%32))&p))
aB=6
vG= *_i32(a,uint32(l0+int32(uint32(dK)>>(uint(aB)%32))&p)+2048)
aC=255
aD=2
vH= *_i32(a,uint32(l0+dK&aC<<(uint(aD)%32))+3072)
vI= *_i32(a,uint32(l0)+uint32(_consts[113]))
vJ= *_i32(a,uint32(e4))
dL=vE+vF^vG+vH^(vI^vJ)
vK= *_i32(a,uint32(l0+int32(uint32(dL)>>(uint(az)%32))&p)+1024)
vL= *_i32(a,uint32(l0+int32(uint32(dL)>>(uint(aA)%32))&p))
vM= *_i32(a,uint32(l0+int32(uint32(dL)>>(uint(aB)%32))&p)+2048)
vN= *_i32(a,uint32(l0+dL&aC<<(uint(aD)%32))+3072)
dM=vB^(vK+vL^vM+vN)^dK
vO= *_i32(a,uint32(l0+int32(uint32(dM)>>(uint(az)%32))&p)+1024)
vP= *_i32(a,uint32(l0+int32(uint32(dM)>>(uint(aA)%32))&p))
vQ= *_i32(a,uint32(l0+int32(uint32(dM)>>(uint(aB)%32))&p)+2048)
vR= *_i32(a,uint32(l0+dM&aC<<(uint(aD)%32))+3072)
dN=vA^(vO+vP^vQ+vR)^dL
vS= *_i32(a,uint32(l0+int32(uint32(dN)>>(uint(az)%32))&p)+1024)
vT= *_i32(a,uint32(l0+int32(uint32(dN)>>(uint(aA)%32))&p))
vU= *_i32(a,uint32(l0+int32(uint32(dN)>>(uint(aB)%32))&p)+2048)
vV= *_i32(a,uint32(l0+dN&aC<<(uint(aD)%32))+3072)
dO=vz^(vS+vT^vU+vV)^dM
vW= *_i32(a,uint32(l0+int32(uint32(dO)>>(uint(az)%32))&p)+1024)
vX= *_i32(a,uint32(l0+int32(uint32(dO)>>(uint(aA)%32))&p))
vY= *_i32(a,uint32(l0+int32(uint32(dO)>>(uint(aB)%32))&p)+2048)
vZ= *_i32(a,uint32(l0+dO&aC<<(uint(aD)%32))+3072)
dP=vy^(vW+vX^vY+vZ)^dN
v0= *_i32(a,uint32(l0+int32(uint32(dP)>>(uint(az)%32))&p)+1024)
v1= *_i32(a,uint32(l0+int32(uint32(dP)>>(uint(aA)%32))&p))
v2= *_i32(a,uint32(l0+int32(uint32(dP)>>(uint(aB)%32))&p)+2048)
v3= *_i32(a,uint32(l0+dP&aC<<(uint(aD)%32))+3072)
dQ=vx^(v0+v1^v2+v3)^dO
v4= *_i32(a,uint32(l0+int32(uint32(dQ)>>(uint(az)%32))&p)+1024)
v5= *_i32(a,uint32(l0+int32(uint32(dQ)>>(uint(aA)%32))&p))
v6= *_i32(a,uint32(l0+int32(uint32(dQ)>>(uint(aB)%32))&p)+2048)
v7= *_i32(a,uint32(l0+dQ&aC<<(uint(aD)%32))+3072)
dR=vw^(v4+v5^v6+v7)^dP
v8= *_i32(a,uint32(l0+int32(uint32(dR)>>(uint(az)%32))&p)+1024)
v9= *_i32(a,uint32(l0+int32(uint32(dR)>>(uint(aA)%32))&p))
wa= *_i32(a,uint32(l0+int32(uint32(dR)>>(uint(aB)%32))&p)+2048)
wb= *_i32(a,uint32(l0+dR&aC<<(uint(aD)%32))+3072)
dS=vv^(v8+v9^wa+wb)^dQ
wc= *_i32(a,uint32(l0+int32(uint32(dS)>>(uint(az)%32))&p)+1024)
wd= *_i32(a,uint32(l0+int32(uint32(dS)>>(uint(aA)%32))&p))
we= *_i32(a,uint32(l0+int32(uint32(dS)>>(uint(aB)%32))&p)+2048)
wf= *_i32(a,uint32(l0+dS&aC<<(uint(aD)%32))+3072)
dT=vu^(wc+wd^we+wf)^dR
wg= *_i32(a,uint32(l0+int32(uint32(dT)>>(uint(az)%32))&p)+1024)
wh= *_i32(a,uint32(l0+int32(uint32(dT)>>(uint(aA)%32))&p))
wi= *_i32(a,uint32(l0+int32(uint32(dT)>>(uint(aB)%32))&p)+2048)
wj= *_i32(a,uint32(l0+dT&aC<<(uint(aD)%32))+3072)
dU=vt^(wg+wh^wi+wj)^dS
wk= *_i32(a,uint32(l0+int32(uint32(dU)>>(uint(az)%32))&p)+1024)
wl= *_i32(a,uint32(l0+int32(uint32(dU)>>(uint(aA)%32))&p))
wm= *_i32(a,uint32(l0+int32(uint32(dU)>>(uint(aB)%32))&p)+2048)
wn= *_i32(a,uint32(l0+dU&aC<<(uint(aD)%32))+3072)
dV=vs^(wk+wl^wm+wn)^dT
wo= *_i32(a,uint32(l0+int32(uint32(dV)>>(uint(az)%32))&p)+1024)
wp= *_i32(a,uint32(l0+int32(uint32(dV)>>(uint(aA)%32))&p))
wq= *_i32(a,uint32(l0+int32(uint32(dV)>>(uint(aB)%32))&p)+2048)
wr= *_i32(a,uint32(l0+dV&aC<<(uint(aD)%32))+3072)
dW=vr^(wo+wp^wq+wr)^dU
ws= *_i32(a,uint32(l0+int32(uint32(dW)>>(uint(az)%32))&p)+1024)
wt= *_i32(a,uint32(l0+int32(uint32(dW)>>(uint(aA)%32))&p))
wu= *_i32(a,uint32(l0+int32(uint32(dW)>>(uint(aB)%32))&p)+2048)
wv= *_i32(a,uint32(l0+dW&aC<<(uint(aD)%32))+3072)
dX=vq^(ws+wt^wu+wv)^dV
ww= *_i32(a,uint32(l0+int32(uint32(dX)>>(uint(az)%32))&p)+1024)
wx= *_i32(a,uint32(l0+int32(uint32(dX)>>(uint(aA)%32))&p))
wy= *_i32(a,uint32(l0+int32(uint32(dX)>>(uint(aB)%32))&p)+2048)
wz= *_i32(a,uint32(l0+dX&aC<<(uint(aD)%32))+3072)
dY=vp^(ww+wx^wy+wz)^dW
wA= *_i32(a,uint32(l0+int32(uint32(dY)>>(uint(az)%32))&p)+1024)
wB= *_i32(a,uint32(l0+int32(uint32(dY)>>(uint(aA)%32))&p))
wC= *_i32(a,uint32(l0+int32(uint32(dY)>>(uint(aB)%32))&p)+2048)
wD= *_i32(a,uint32(l0+dY&aC<<(uint(aD)%32))+3072)
dZ=vo^(wA+wB^wC+wD)^dX
wE= *_i32(a,uint32(l0+dZ&aC<<(uint(aD)%32))+3072)
wF= *_i32(a,uint32(l0+int32(uint32(dZ)>>(uint(aB)%32))&p)+2048)
wG= *_i32(a,uint32(l0+int32(uint32(dZ)>>(uint(az)%32))&p)+1024)
wH= *_i32(a,uint32(l0+int32(uint32(dZ)>>(uint(aA)%32))&p))
wI= *_i32(a,uint32(l0)+uint32(_consts[114]))
wJ= *_i32(a,uint32(l0)+uint32(_consts[115]))
*_i32(a,uint32(e3))=wJ^dZ
*_i32(a,uint32(e4))=wI^(wE+(wF^(wG+wH)))^dY
wK= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d3-4))=wK
wL= *_i32(a,uint32(b)+8)
*_i32(a,uint32(d3))=wL
e5=e2+2
if uint32(e5)<254{d3=d3+8
e2=e5
continue
}
break
break
}
m.G0=b+16
return
}
func Fn25971(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int32{a:=m.M
var af,f,q,r,F,s,G,t,ag,h,H,ah,I,u,ai,aj int32
var J,i,v,w,x,ak,al,K,j,L,am,N,y,an,z,A int32
var O,P,ao,ap,aq,ar,k,Q,l,as,at,d,R,B,S,T int32
var au,av,aw,C,ax,ay,c,az,aA,U,V,aB,aC,n,aD,e int32
var W,X,o,Y,aE,Z,aF,aG,aa,aH,D,ab,aI,ac,aJ,p int32
var E,aK,b int32
var aL,g,ad,ae int64
af=m.G0
f=af-16
m.G0=f
q= *_i32(a,uint32(l1)+8)
if l2!=0{goto h
}
if q==0{goto c
}
i:J=0
i=J
v=J
j:w= *_i32(a,uint32(l1)+40)
if w-1<0{goto e
}
x=v+1
ak= *_i32(a,uint32(l1))
al= *_i32(a,uint32(l1)+32)
K=12
j=al+w*K-K
L=w
k:am= *_i32(a,uint32(j))
if uint32(x)<uint32(am){goto l
}
y= *_i32(a,uint32(j+4))
if y!=0{goto m
}
e:Fn25952(m,l4,8591732,0)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
b=9
a:m.G0=f+16
return b
c:n= *_i32(a,uint32(l1)+88)
if n==0{goto n
}
e= *_i32(a,uint32(l0)+8)
W= *_i32(a,uint32(l1)+80)
X=0
if n!=1{goto o
}
ab=X
p:aI= *_i32(a,uint32(W+ab<<2))
ac=aI-1
if uint32(e)<=uint32(ac){p=e
goto d
}
aJ= *_i32(a,uint32(l0))
*_i32(a,uint32(aJ+ac*48)+40)=1
p=e
d:E=0
if p==E{b=E
goto a
}
aK= *_i32(a,uint32(l0))
*_i32(a,uint32(aK)+40)=1
b=E
goto a
h:if q==0{goto c
}
r= *_i32(a,uint32(l1)+40)
F=12
s=l2
G=0
q:if r-1<0{goto f
}
t=G+1
ag= *_i32(a,uint32(l1)+32)
h=ag+(r*F-F)
H=r
r:ah= *_i32(a,uint32(h))
if uint32(t)<uint32(ah){goto s
}
u= *_i32(a,uint32(h+4))
if u!=0{goto t
}
f:Fn25952(m,l4,8591732,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
b=9
goto a
u:Fn25952(m,l4,8501107,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
b=9
goto a
t:if uint32(u)<=uint32(s){goto v
}
goto u
s:I=H-1
if 0<I{h=h-12
H=I
goto r
}
goto f
b:return 0
v:if t==q{goto i
}
s=s-u
G=t
goto q
w:Fn25952(m,l4,9146837,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
b=9
goto a
m:aL= *_i64(a,uint32(ak+v<<3))
z=i
A=i<<2
O=y
g=aL
x:P= *_i32(a,uint32(l1)+96)
if P==0{goto y
}
k=P
z:Q=0
l= *_i32(a,uint32(l0)+8)
as= *_i32(a,uint32(l0)+12)
if l==as{goto A
}
C=l
B: *_i32(a,uint32(l0)+8)=C+1
ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(l0)+4)
c=ax+ay*C
g:if c==0{goto C
}
*_i32(a,uint32(c)+40)=0
az=255
*_u8(a,uint32(c)+36)=uint8(az)
*_i32(a,uint32(c)+32)=k
*_i64(a,uint32(c)+24)=g
ad=base.I64_extend_i32_u(k)
if uint64(g^-1)<uint64(ad){goto D
}
ae=g+ad
if base.B2i32(l3!=0)&base.B2i32(uint64(l3)<uint64(ae))!=0{goto w
}
U=1
V=O-U
if V!=0{z=z+U
A=A+4
O=V
g=ae
goto x
}
aB= *_i32(a,uint32(l1)+8)
if uint32(aB)<=uint32(x){goto c
}
i=i+y
v=x
goto j
l:N=L-1
if 0<N{j=j-12
L=N
goto k
}
goto e
y:ao= *_i32(a,uint32(l1)+56)
if!(uint32(ao)<=uint32(z)){aq= *_i32(a,uint32(l1)+48)
ar= *_i32(a,uint32(aq+A))
k=ar
goto z
}
Fn25952(m,l4,8951855,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
b=9
goto a
A:at= *_i32(a,uint32(l0)+4)
d=at*l
if d|l<0{c=Q
goto g
}
R= *_i32(a,uint32(l0))
B=Fn25953(m,d<<1)
a=m.M
if B==0{c=Q
goto g
}
*_i32(a,uint32(l0))=B
S=0
T=base.B2i32(d==S)
if T==S{goto E
}
F:if T==0{goto G
}
H:av= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=av<<1
Fn38023(m,R)
a=m.M
aw= *_i32(a,uint32(l0)+8)
C=aw
goto B
E:base.MemoryFill(m,d+B,int32(0),d)
goto F
G:au= *_i32(a,uint32(l0))
base.MemoryCopy(m,au,R,d)
goto H
C:b=26
goto a
D: *_i32(a,uint32(f)+8)=k
*_i64(a,uint32(f))=g
Fn25952(m,l4,9158051,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
b=9
goto a
n:aD= *_i32(a,uint32(l0)+8)
p=aD
goto d
o:o=W
Y=X
I:aE= *_i32(a,uint32(o))
Z=aE-1
if uint32(Z)<uint32(e){goto J
}
K:aG= *_i32(a,uint32(o+4))
aa=aG-1
if uint32(aa)<uint32(e){goto L
}
M:D=Y+2
if n&-2!=D{o=o+8
Y=D
goto I
}
if n&1==0{p=e
goto d
}
ab=D
goto p
J:aF= *_i32(a,uint32(l0))
*_i32(a,uint32(aF+Z*48)+40)=1
goto K
L:aH= *_i32(a,uint32(l0))
*_i32(a,uint32(aH+aa*48)+40)=1
goto M
}
func Fn26225(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var d,ax,b2,s,ay,az,aA,b3,aB,aC,C,t,u,h,i,j int32
var k,l,n,o,b4,f,b5,v,aD,b6,e,b7,w,x,aE,b int32
var y,D,aF,aG,aH,E,F,G,H,I,J,K,aI,c,aJ,L int32
var z,b8,aK,A,p,aL,aM,aN,aO,aP,aQ,aR,aS,aT,N,aU int32
var aV,aW,O,aX,aY,q,aZ,P,B,Q,a0,R,a1,a2,a3,a4 int32
var S,a5,T,U,a6,V,b9,a7,W,a8,a9,ba,X,bb,bc,Y int32
var Z,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,aa,bt int32
var ab,ac,bu,r,bv,ad,bw,ae,bx,by,bz,bA,bB,bC,bD,bE int64
var af,bF,ag,ah,ai,bG,bH,bI,bJ,aj,bK,ak,al,am,bL,bM int64
var bN,bO,an,bP,ao,ap,aq,bQ,bR,ar,bS,as,at,au,bT,bU int64
var g,bV,bW,bX,av,bY,bZ,b0,aw,b1 int64
_=b8
d=0
if d<l0{goto d
}
ax=d
e:b2=int32(*_u8(a,uint32(l3)+uint32(_consts[116])))
s=1
ay=int32(uint32(b2)>>(uint(s)%32))-s
az=3
aA=ay<<(uint(az)%32)
b3=int32(*_u8(a,uint32(l3)+uint32(_consts[117])))
aB=int32(uint32(b3)>>(uint(s)%32))-s
aC=aB<<(uint(az)%32)
C=ax
t=l1
u=l2
h=d
i=d
j=d
k=d
l=d
n=d
o=d
f:if C!=0{goto g
}
ab=base.I64_extend_i32_s(o)
ac=base.I64_extend_i32_s(l)
bu=ab*ac
r=base.I64_extend_i32_s(n)
bv=r*r
if bu==bv{bt=1
goto h
}
ad=bu-bv
bw=ad>>63
ae=ad^bw-bw
bx=int64(uint64(ae)>>32)
if bx==0{goto i
}
c=base.I32_clz(base.I32_wrap_i64(bx))^63
j:by=int64(-1)<<(uint(base.I64_extend_i32_u(c))%64)+ae
if uint32(c)<9{goto k
}
bz=1
bA=base.I64_extend_i32_u(c-8)
bB=(int64(uint64(bz<<(uint(bA)%64))>>(uint(bz)%64))+by)>>(uint(bA)%64)
l:bC=base.I64_extend_i32_s(k)
bD=base.I64_extend_i32_s(j)
aJ=int32(*_u16(a,uint32(base.I32_wrap_i64(bB)<<1)+uint32(_consts[118])))
if ad<0{goto m
}
L=aJ
n:z=2
b8=base.B2i32(uint32(c)<uint32(z))
if uint32(c)<uint32(z){goto o
}
aK=L
p:A=base.I32_extend16_s(aK)
if uint32(c)<uint32(z){goto q
}
p=(c+65534)&65535
r:bE=1
af=base.I64_extend_i32_u(p)
bF=bE<<(uint(af)%64)>>(uint(bE)%64)
ag=(ac*bC-r*bD)*base.I64_extend_i32_s(A)
if ag<0{goto s
}
ah=(ag+bF)>>(uint(af)%64)
t:if ah<=57345{goto u
}
ai=ah
v:if 73727<=ai{goto w
}
bG=ai
x:aL=base.I32_wrap_i64(bG)
*_i32(a,uint32(l6)+8)=aL
bH=0
bI=bH-r
bJ=1
aj=base.I64_extend_i32_u(p)
bK=bJ<<(uint(aj)%64)>>(uint(bJ)%64)
ak=(ab*bD+bI*bC)*base.I64_extend_i32_s(A)
if ak<bH{goto y
}
al=(ak+bK)>>(uint(aj)%64)
z:if al<= -8191{goto A
}
am=al
B:if 8191<=am{goto C
}
bL=am
D:aM=base.I32_wrap_i64(bL)
*_i32(a,uint32(l6)+12)=aM
bM=base.I64_extend_i32_s(i)
bN=base.I64_extend_i32_s(h)
bO=1
an=base.I64_extend_i32_u(p)
bP=bO<<(uint(an)%64)>>(uint(bO)%64)
ao=(ac*bM-r*bN)*base.I64_extend_i32_s(A)
if ao<0{goto E
}
ap=(ao+bP)>>(uint(an)%64)
F:if ap<= -8191{goto G
}
aq=ap
H:if 8191<=aq{goto I
}
bQ=aq
J:aN=base.I32_wrap_i64(bQ)
*_i32(a,uint32(l6)+16)=aN
bR=1
ar=base.I64_extend_i32_u(p)
bS=bR<<(uint(ar)%64)>>(uint(bR)%64)
as=(bN*ab+bM*bI)*base.I64_extend_i32_s(A)
if as<0{goto K
}
at=(as+bS)>>(uint(ar)%64)
L:if at<=57345{goto M
}
au=at
N:if 73727<=au{goto O
}
bT=au
P:aO=base.I32_wrap_i64(bT)
*_i32(a,uint32(l6)+20)=aO
aP= -8388608
aQ=2
aR=aB+l8<<(uint(aQ)%32)
aS=ay+l7<<(uint(aQ)%32)
aT=aR*(65536-aL)+l5<<13-aM*aS
if aT<=aP{goto Q
}
N=aT
R:if 8388607<=N{goto S
}
aU=N
T: *_i32(a,uint32(l6))=aU
aV= -8388608
aW=l4<<13-aR*aN+(65536-aO)*aS
if aW<=aV{goto U
}
O=aW
V:if 8388607<=O{goto W
}
aX=O
X: *_i32(a,uint32(l6)+4)=aX
aY=0
q= *_i32(a,uint32(l6)+8)
if q<=aY{aa=aY
goto a
}
aZ=32768
if uint32(q)<=uint32(aZ){goto Y
}
P=q
Z:B= *_i32(a,uint32(l6)+12)
Q=base.I32_clz(q)
a0=int32(-2147483648)>>(uint(Q)%32)+q
R=Q^31
if 9<=uint32(R){goto aa
}
a3=a0<<(uint(8-R)%32)
ab:bU=1
g=base.I64_extend_i32_u(R+14)
bV=int64(uint64(bU<<(uint(g)%64))>>(uint(bU)%64))
a4= -32768
if B<=a4{goto ac
}
S=B
ad:a5=98303
if uint32(a5)<=uint32(P){goto ae
}
T=P
af:bW=int64(*_i32(a,uint32(l6)+16))
bX=int64(*_i16(a,uint32(a3<<1)+uint32(_consts[118])))
av=bW*bX<<16
if av<0{goto ag
}
bY=int64(uint64(bV+av)>>(uint(g)%64))
ah:U=base.I32_wrap_i64(bY)
a6= -32768
bZ=1
b0=int64(uint64(bZ<<(uint(g)%64))>>(uint(bZ)%64))
if a6<U{goto ai
}
V=a6
aj:b9= *_i32(a,uint32(l6)+20)
aw=bX*base.I64_extend_i32_s(B)*bW
if aw<0{goto ak
}
b1=int64(uint64(b0+aw)>>(uint(g)%64))
al:a7=b9-base.I32_wrap_i64(b1)
if a7<=32768{goto am
}
W=a7
an:a8=base.I32_extend16_s(T)
if T&32768!=0{goto ao
}
a9=int32(uint32(a8+32)>>6)
ap:ba=32767
if S<32767{goto aq
}
X=ba
ar:bb=a9<<6
*_u16(a,uint32(l6)+24)=uint16(bb)
if B<0{goto as
}
bc=int32(uint32(X+32)>>6)
at:if V<ba{goto au
}
Y=32767
av:if W<98303{goto aw
}
Z=98303
ax:bd=bc<<6
*_u16(a,uint32(l6)+26)=uint16(bd)
if U<0{goto ay
}
be=int32(uint32(Y+32)>>6)
az:bf=be<<6
*_u16(a,uint32(l6)+28)=uint16(bf)
bg=base.I32_extend16_s(Z)
if Z&32768!=0{goto aA
}
bh=int32(uint32(bg+32)>>6)
aB:bi=bh<<6
*_u16(a,uint32(l6)+30)=uint16(bi)
bj=base.I32_extend16_s(bd)
bk=31
bl=bj>>(uint(bk)%32)
bm=base.I32_extend16_s(bb)
bn=bm>>(uint(bk)%32)
if uint32((bj^bl-bl)*7+(bm^bn-bn)<<2)<=65535{goto aC
}
b:aa=0
a:bt=aa^1
h:return bt
d:ax=l0
goto e
k:bB=by<<(uint(base.I64_extend_i32_u(8-c))%64)
goto l
g:b4= *_i32(a,uint32(t))
f=b4-aC
b5= *_i32(a,uint32(u))
v=b5-(aC+l5)
if 510<uint32(f-v+255){E=h
F=i
G=j
H=k
I=l
J=n
K=o
goto c
}
aD=4
b6= *_i32(a,uint32(t+aD))
e=b6-aA
b7= *_i32(a,uint32(u+aD))
w=b7-(aA+l4)
if 510<uint32(e-w+255){E=h
F=i
G=j
H=k
I=l
J=n
K=o
goto c
}
x=2
aE=w<<(uint(x)%32)
b=4
y=128
D= -64
aF=v<<(uint(x)%32)
aG=f<<(uint(x)%32)
aH=32
E=(e*aE+(e+w)<<(uint(b)%32)+y)>>(uint(b)%32)+h
F=(f*aE+(f+w)<<(uint(b)%32)-D)>>(uint(b)%32)+i
G=(e*aF+(e+v)<<(uint(b)%32)-D)>>(uint(b)%32)+j
H=(f*aF+(f+v)<<(uint(b)%32)+y)>>(uint(b)%32)+k
I=((e<<(uint(x)%32)+aH)*e+y)>>(uint(b)%32)+l
J=(aG*e+(f+e)<<(uint(b)%32)-D)>>(uint(b)%32)+n
K=((aG+aH)*f+y)>>(uint(b)%32)+o
c:aI=8
C=C-1
t=t+aI
u=u+aI
h=E
i=F
j=G
k=H
l=I
n=J
o=K
goto f
i:c=base.I32_clz(base.I32_wrap_i64(ae))^31
goto j
m:L=0-aJ
goto n
o:aK=L<<(uint(z-c)%32)
goto p
q:p=0
goto r
s:ah=0-(bF-ag)>>(uint(af)%64)
goto t
u:ai=57345
goto v
w:bG=73727
goto x
y:al=0-(bK-ak)>>(uint(aj)%64)
goto z
A:am= -8191
goto B
C:bL=8191
goto D
E:ap=0-(bP-ao)>>(uint(an)%64)
goto F
G:aq= -8191
goto H
I:bQ=8191
goto J
K:at=0-(bS-as)>>(uint(ar)%64)
goto L
M:au=57345
goto N
O:bT=73727
goto P
Q:N=aP
goto R
S:aU=8388607
goto T
U:O=aV
goto V
W:aX=8388607
goto X
Y:P=aZ
goto Z
aa:a1=1
a2=23-Q
a3=(int32(uint32(a1<<(uint(a2)%32))>>(uint(a1)%32))+a0)>>(uint(a2)%32)
goto ab
ac:S=a4
goto ad
ae:T=a5
goto af
ag:bY=0-int64(uint64(bV-av)>>(uint(g)%64))
goto ah
ai:V=U
goto aj
ak:b1=0-int64(uint64(b0-aw)>>(uint(g)%64))
goto al
am:W=32768
goto an
ao:a9=0-int32(uint32(32-a8)>>6)
goto ap
aq:X=S
goto ar
as:bc=0-int32(uint32(32-X)>>6)
goto at
au:Y=V
goto av
aw:Z=W
goto ax
ay:be=0-int32(uint32(32-Y)>>6)
goto az
aA:bh=0-int32(uint32(32-bg)>>6)
goto aB
aC:bo=base.I32_extend16_s(bi)
bp=31
bq=bo>>(uint(bp)%32)
br=base.I32_extend16_s(bf)
bs=br>>(uint(bp)%32)
if uint32(bo^bq-bq+(br^bs-bs))<16384{aa=1
goto a
}
goto b
goto b
}
func Fn27506(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var v,R,g,h,S,T,n,w,x,y,b,z,U,A,d,o int32
var V,W,B,X,C,Y,Z,D,i,p,aa,ab,ac,ad,ae,E int32
var F,af,ag,q,ah,ai,G,H,e,aj,ak,I,al,am,an,ao int32
var ap,aq,ar,as,J,K,r,s,at,L,c,t,au,av,aw,ax int32
var ay,az,aA,u,f,aB,aC,aD,N,aE,O,P,aF,j,Q,aG int32
var aH,aI,aJ int32
var k,l int64
v=0
R=m.G0
g=R-16
m.G0=g
h= *_i32(a,uint32(l2)+16)
S= *_i32(a,uint32(l2)+4)
T= *_i32(a,uint32(l2))
n= *_i32(a,uint32(l0)+uint32(_consts[119]))
w= *_i32(a,uint32(n)+96)
x=int32(*_u8(a,uint32(n)+77))
y= *_i32(a,uint32(l2)+12)
b= *_i32(a,uint32(l2)+8)
z= -1
U= *_i32(a,uint32(n)+36)
A=z<<(uint(U)%32)
d=(y-b+int32(int64(A)^int64(z)))&A
o=base.B2i32(d==v)
if o==v{goto e
}
f:if x!=0{goto a
}
B=h<<2
X= *_i32(a,uint32(l0)+uint32(_consts[145]))
C= *_i32(a,uint32(B+X))
if C==0{goto b
}
Y= *_i32(a,uint32(l0)+uint32(_consts[147]))
Z= *_i32(a,uint32(Y+B))
if Z==0{goto b
}
D=b>>(uint(w)%32)
i=d>>(uint(w)%32)
p=0
aa=base.B2i32(i==p)
if aa==p{goto g
}
h:if i==p{goto a
}
ab= *_i32(a,uint32(l0)+uint32(_consts[147]))
ac= *_i32(a,uint32(ab+h<<2))
base.MemoryFill(m,ac+D,int32(0),i)
a:E=h<<2
F=0
if o==F{goto i
}
j:if x!=0{goto k
}
q=3
l:if o==0{goto m
}
n:G=2
H= *_i32(a,uint32(l2)+16)
e=F
o:if base.B2i32(e==q<<(uint(G)%32))==0{goto p
}
I=H<<2
al= *_i32(a,uint32(l0)+uint32(_consts[121]))
am= *_i32(a,uint32(I+al))
*_i32(a,uint32(l1)+uint32(_consts[124]))=am
an= *_i32(a,uint32(l0)+uint32(_consts[122]))
ao= *_i32(a,uint32(an+I))
*_i32(a,uint32(l1)+uint32(_consts[125]))=ao
ap= *_i32(a,uint32(l0)+uint32(_consts[126]))
if ap==0{goto c
}
aq= *_i32(a,uint32(l0)+uint32(_consts[127]))
*_i32(a,uint32(l1)+uint32(_consts[128]))=aq
ar= *_i32(a,uint32(l0)+uint32(_consts[129]))
if ar==0{goto c
}
as=0
*_u8(a,uint32(l1)+uint32(_consts[130]))=uint8(as)
J=2
if q<J{goto q
}
K=4
r:r=l1+7085
s=K
s:if s!=0{goto t
}
c:c=T
u:if c<S{goto v
}
m.G0=g+16
return
e:V= *_i32(a,uint32(l0)+uint32(_consts[120]))
W= *_i32(a,uint32(V+h<<2))
base.MemoryFill(m,W+b,int32(0),d)
goto f
b:ad= *_i32(a,uint32(l1)+uint32(_consts[146]))
Fn26098(m,ad,7,8589662,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto w
}
goto a
g:base.MemoryFill(m,D+C,int32(0),i)
goto h
w:return
i:af= *_i32(a,uint32(l0)+uint32(_consts[121]))
ag= *_i32(a,uint32(af+E))
base.MemoryFill(m,ag+b,int32(0),d)
goto j
k:q=1
goto l
m:ah= *_i32(a,uint32(l0)+uint32(_consts[122]))
ai= *_i32(a,uint32(ah+E))
base.MemoryFill(m,ai+b,int32(64),d)
goto n
p:aj= *_i32(a,uint32(l0+e)+uint32(_consts[120]))
ak= *_i32(a,uint32(aj+H<<(uint(G)%32)))
*_i32(a,uint32(l1+e)+uint32(_consts[123]))=ak
e=e+4
goto o
q:K=J
goto r
t:at=0
*_u8(a,uint32(r))=uint8(at)
L=1
r=r+L
s=s-L
goto s
v:t=0
au= *_i32(a,uint32(l0)+uint32(_consts[131]))
if au==t{u=t
goto d
}
av= *_i32(a,uint32(l0)+uint32(_consts[132]))
if av==0{u=t
goto d
}
aw= *_i32(a,uint32(l0+459280+l4<<8+l5<<2))
ax= *_i32(a,uint32(l2))
ay= *_i32(a,uint32(l0)+uint32(_consts[119]))
az= *_i32(a,uint32(ay)+36)
aA= *_i32(a,uint32(aw+(c-ax)>>(uint(az)%32)<<3))
u=aA
d: *_i32(a,uint32(g)+12)=u
base.MemoryFill(m,l1+4344,int32(0),int32(96))
k=0
*_i64(a,uint32(l1)+uint32(_consts[133]))=k
*_i64(a,uint32(l1)+uint32(_consts[134]))=k
*_i64(a,uint32(l1)+uint32(_consts[135]))=k
*_i64(a,uint32(l1)+uint32(_consts[136]))=k
l=4629771061636907072
*_i64(a,uint32(l1)+uint32(_consts[137]))=l
*_i64(a,uint32(l1)+uint32(_consts[138]))=l
*_i64(a,uint32(l1)+uint32(_consts[139]))=l
*_i64(a,uint32(l1)+uint32(_consts[140]))=l
f=b
x:if y<=f{goto y
}
aD= *_i32(a,uint32(l0)+uint32(_consts[141]))
N= *_i32(a,uint32(l0)+uint32(_consts[142]))
aE= *_i32(a,uint32(l0)+uint32(_consts[143]))
if N!=0{goto z
}
O=aE
A:P= -1
aF= *_i32(a,uint32(l0)+uint32(_consts[119]))
j= *_i32(a,uint32(aF)+36)
Q=36
*_i32(a,uint32(l1)+uint32(_consts[144]))=aD+(O+int32(int64(P<<(uint(j)%32))^int64(P)))>>(uint(j)%32)*(c>>(uint(j)%32))*Q+f>>(uint(j)%32)*Q
aG= *_i32(a,uint32(l0)+uint32(_consts[119]))
aH=int32(*_u8(a,uint32(aG)+28))
Fn27507(m,l0,l1,l2,l3,g+12,c,f,aH)
a=m.M
aI= *_i32(a,uint32(l0)+uint32(_consts[119]))
aJ= *_i32(a,uint32(aI)+32)
f=aJ+f
goto x
y:aB= *_i32(a,uint32(l0)+uint32(_consts[119]))
aC= *_i32(a,uint32(aB)+32)
c=aC+c
goto u
z:O=(N+7)>>2& -2
goto A
}
func Fn28524(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,g,h,i,j,k,l,n,o,p,q,r,s,t,u float32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K float32
var L,N,c,O,P,Q,R,S,T,U,d,V,W,X,Y,e float32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao float32
var ap,aq float32
var ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
b=float32(0)
f= *_f32(a,uint32(l0))
ar=l2<<5
g= *_f32(a,uint32(l0+ar))
h=base.F32_add(f,g)
as=l2<<4
i= *_f32(a,uint32(l0+as))
at=l2*48
j= *_f32(a,uint32(l0+at))
k=base.F32_add(i,j)
l=base.F32_add(h,k)
au=l2<<3
n= *_f32(a,uint32(l0+au))
av=l2*40
o= *_f32(a,uint32(l0+av))
p=base.F32_add(n,o)
aw=l2*24
q= *_f32(a,uint32(l0+aw))
ax=l2*56
r= *_f32(a,uint32(l0+ax))
s=base.F32_add(q,r)
t=base.F32_add(p,s)
u=base.F32_add(l,t)
ay=l2<<2
v= *_f32(a,uint32(l0+ay))
az=l2*36
w= *_f32(a,uint32(l0+az))
x=base.F32_add(v,w)
aA=l2*20
y= *_f32(a,uint32(l0+aA))
aB=l2*52
z= *_f32(a,uint32(l0+aB))
A=base.F32_add(y,z)
B=base.F32_add(x,A)
aC=l2*12
C= *_f32(a,uint32(l0+aC))
aD=l2*44
D= *_f32(a,uint32(l0+aD))
E=base.F32_add(C,D)
aE=l2*28
F= *_f32(a,uint32(l0+aE))
aF=l2*60
G= *_f32(a,uint32(l0+aF))
H=base.F32_add(F,G)
I=base.F32_add(E,H)
J=base.F32_add(B,I)
*_f32(a,uint32(l1))=base.F32_add(u,J)
K=base.F32_sub(f,g)
L=base.F32_sub(n,o)
N=base.F32_sub(q,r)
c=float32(0.707107)
O=base.F32_mul(base.F32_sub(L,N),c)
P=base.F32_add(K,O)
Q=base.F32_sub(v,w)
R=base.F32_sub(C,D)
S=base.F32_sub(F,G)
T=base.F32_mul(base.F32_sub(R,S),c)
U=base.F32_add(Q,T)
d=float32(0.92388)
V=base.F32_mul(U,d)
W=base.F32_sub(y,z)
X=base.F32_mul(base.F32_add(R,S),c)
Y=base.F32_sub(base.F32_sub(b,W),X)
e=float32(0.382683)
Z=base.F32_mul(Y,e)
*_f32(a,uint32(l1+ay))=base.F32_add(P,base.F32_add(V,Z))
aa=base.F32_sub(h,k)
ab=base.F32_sub(x,A)
ac=base.F32_sub(E,H)
ad=base.F32_mul(base.F32_sub(ab,ac),c)
*_f32(a,uint32(l1+au))=base.F32_add(aa,ad)
ae=base.F32_sub(K,O)
af=base.F32_sub(Q,T)
ag=base.F32_mul(af,e)
ah=base.F32_sub(W,X)
ai=base.F32_mul(ah,d)
*_f32(a,uint32(l1+aC))=base.F32_add(ae,base.F32_add(ag,ai))
*_f32(a,uint32(l1+as))=base.F32_sub(l,t)
*_f32(a,uint32(l1+aA))=base.F32_add(ae,base.F32_sub(base.F32_sub(b,ag),ai))
*_f32(a,uint32(l1+aw))=base.F32_sub(aa,ad)
*_f32(a,uint32(l1+aE))=base.F32_add(P,base.F32_sub(base.F32_sub(b,V),Z))
*_f32(a,uint32(l1+ar))=base.F32_sub(u,J)
aj=base.F32_sub(i,j)
ak=base.F32_mul(base.F32_add(L,N),c)
al=base.F32_sub(base.F32_sub(b,aj),ak)
am=base.F32_sub(base.F32_mul(Y,d),base.F32_mul(U,e))
*_f32(a,uint32(l1+az))=base.F32_add(al,am)
an=base.F32_sub(p,s)
ao=base.F32_mul(base.F32_add(ab,ac),c)
*_f32(a,uint32(l1+av))=base.F32_sub(base.F32_sub(b,an),ao)
ap=base.F32_sub(aj,ak)
aq=base.F32_sub(base.F32_mul(ah,e),base.F32_mul(af,d))
*_f32(a,uint32(l1+aD))=base.F32_add(ap,aq)
*_f32(a,uint32(l1+at))=base.F32_add(base.F32_sub(I,B),b)
*_f32(a,uint32(l1+aB))=base.F32_add(base.F32_sub(b,ap),aq)
*_f32(a,uint32(l1+ax))=base.F32_sub(an,ao)
*_f32(a,uint32(l1+aF))=base.F32_add(base.F32_sub(b,al),am)
return
}
func Fn29239(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var ac,dg,d,dh,di,g,f,b,t,c,u,e,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,n,dj,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,dk,bq,br,bs int32
var bt,bu,bv,dl,bw,bx,dm,by,bz,dn,do,dp,dq,bA,dr,bB int32
var ad,v,ae,w,o,bC,bD,bE,bF,x,bG,bH,bI,bJ,bK,bL int32
var bM,af,bN,bO,y,z,ag,A,p,bP,bQ,bR,bS,B,bT,bU int32
var bV,bW,bX,bY,bZ,b0,b1,b2,ah,C,ai,D,q,b3,b4,b5 int32
var b6,E,b7,b8,b9,ca,cb,cc,cd,aj,ce,ak,F,h,G,i int32
var H,al,am,an,ao,I,ds,J,cf,K,cg,ch,ci,cj,ck,dt int32
var cl,cm,du,dv,dw,L,cn,r,co,cp,cq,cr,cs,dx,ct,cu int32
var dy,dz,dA,dB,j,N,ap,O,aq,ar,as,at,P,au,dC,cv int32
var Q,av,aw,R,k,cw,cx,cy,cz,S,cA,cB,cC,cD,cE,cF int32
var cG,ax,ay,T,cH,cI,dD,cJ,dE,az,cK,cL,U,V,aA,W int32
var s,cM,cN,cO,cP,X,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var Y,aB,aC,Z,l,c0,c1,c2,c3,aa,c4,c5,c6,c7,c8,c9 int32
var da,aD,aE,ab,db,dc,dF,dd,dG,aF,de,df,dH,dI int32
var dJ int64
ac=l1
dg=m.G0
d=dg-32
m.G0=d
if l0!=0{goto c
}
df=0
*_i32(a,uint32(d)+12)=df
*_u8(a,uint32(d)+9)=uint8(ac)
*_u8(a,uint32(d)+8)=uint8(df)
dH=5
*_u8(a,uint32(d)+24)=uint8(dH)
dJ= *_i64(a,uint32(l2))
*_i64(a,uint32(d)+16)=dJ
Fn29238(m,l3,l5,l4,d+8)
a=m.M
dI=m.ExcPending
if dI!=0{goto d
}
a:m.G0=d+32
return
c:dh= *_i32(a,uint32(l2)+4)
if dh!=0{goto e
}
switch ac{case 0:goto b
case 1:goto f
case 2:goto g
case 3:default:goto a
}
cL=0
U=cL
V=l5
aA=cL
h:if U==32{goto i
}
cX=16
cY=1
cZ=0
Y=cZ
aB=cZ
aC=V
j:if Y==16{goto k
}
aF=8
de=1
Fn27425(m,l3+U&cX*l4<<(uint(cY)%32)+aA&cX<<(uint(cY)%32)+Y&aF*l4<<(uint(de)%32)+aB&aF<<(uint(de)%32),l4,aC)
a=m.M
Y=Y+4
aB=aB+aF
aC=aC+256
goto j
g:cv=0
Q=cv
av=cv
aw=l5
l:if Q==16{goto m
}
az=8
cK=1
Fn27425(m,l3+Q&az*l4<<(uint(cK)%32)+av&az<<(uint(cK)%32),l4,aw)
a=m.M
Q=Q+4
av=av+az
aw=aw+256
goto l
f:dB=m.G0
j=dB-256
m.G0=j
N=0
ap=j+128
n:if N==16{goto o
}
Fn27426(m,l3+N,l4,ap)
a=m.M
N=N+2
ap=ap+16
goto n
b:ak=m.G0
F=ak+ -64
m.G0=F
h=ak+ -32
G=0
p:if G==8{goto q
}
L=G+l3
cn=int32(*_i16(a,uint32(L)))
r=1
co=int32(*_i16(a,uint32(L+l4<<(uint(r)%32))))
cp=(cn-co)>>(uint(r)%32)
cq=int32(*_i16(a,uint32(L+l4<<2)))
cr=int32(*_i16(a,uint32(L+l4*6)))
cs=(cq-cr)>>(uint(r)%32)
dx=cp-cs
*_u16(a,uint32(h)+6)=uint16(dx)
ct=(cn+co)>>(uint(r)%32)
cu=(cr+cq)>>(uint(r)%32)
dy=ct-cu
*_u16(a,uint32(h)+4)=uint16(dy)
dz=cs+cp
*_u16(a,uint32(h)+2)=uint16(dz)
dA=cu+ct
*_u16(a,uint32(h))=uint16(dA)
h=h+8
G=G+2
goto p
e:switch ac{case 0:goto b
case 1:goto r
case 2:goto s
case 3:default:goto a
}
bO=0
y=bO
z=l5
ag=bO
t:if y==32{goto u
}
b0=16
b1=1
b2=0
ah=z
C=b2
ai=b2
v:if C==16{goto w
}
aj=8
ce=1
Fn27429(m,l3+y&b0*l4<<(uint(b1)%32)+ag&b0<<(uint(b1)%32)+C&aj*l4<<(uint(ce)%32)+ai&aj<<(uint(ce)%32),l4,ah)
a=m.M
ah=ah+256
C=C+4
ai=ai+aj
goto v
s:bB=0
ad=l5
v=bB
ae=bB
x:if v==16{goto y
}
af=8
bN=1
Fn27429(m,l3+v&af*l4<<(uint(bN)%32)+ae&af<<(uint(bN)%32),l4,ad)
a=m.M
ad=ad+256
v=v+4
ae=ae+af
goto x
r:di=m.G0
g=di-384
m.G0=g
f=l4<<1
b=g+256
t=0
z:if t!=16{a5=l3+t
a6=a5+f
a7=a6+f
a8=a7+f
a9=a8+f
ba=a9+f
bb=ba+f
bc=int32(*_u16(a,uint32(bb)))
bd=int32(*_u16(a,uint32(f+bb)))
be=bc-bd
bf=int32(*_u16(a,uint32(a9)))
bg=int32(*_u16(a,uint32(ba)))
bh=bf-bg
bi=be+bh
bj=int32(*_u16(a,uint32(a7)))
bk=int32(*_u16(a,uint32(a8)))
bl=bj-bk
bm=int32(*_u16(a,uint32(a5)))
bn=int32(*_u16(a,uint32(a6)))
bo=bm-bn
bp=bl+bo
dk=bi+bp
*_u16(a,uint32(b+14))=uint16(dk)
bq=bd+bc
br=bf+bg
bs=bq+br
bt=bj+bk
bu=bm+bn
bv=bt+bu
dl=bs+bv
*_u16(a,uint32(b))=uint16(dl)
bw=bh-be
bx=bo-bl
dm=bw+bx
*_u16(a,uint32(b+8))=uint16(dm)
by=br-bq
bz=bu-bt
dn=by+bz
*_u16(a,uint32(b+6))=uint16(dn)
do=bp-bi
*_u16(a,uint32(b+12))=uint16(do)
dp=bv-bs
*_u16(a,uint32(b+4))=uint16(dp)
dq=bx-bw
*_u16(a,uint32(b+10))=uint16(dq)
bA=2
dr=bz-by
*_u16(a,uint32(b+bA))=uint16(dr)
b=b+16
t=t+bA
goto z
}
c=g+256
u= -256
A:if u!=0{goto B
}
n=0
C:if base.B2i32(n==256)==0{goto D
}
m.G0=g+384
goto a
B:e=u+g
aG=int32(*_i16(a,uint32(c+96)))
aH=int32(*_i16(a,uint32(c+112)))
aI=aG-aH
aJ=int32(*_i16(a,uint32(c- -64)))
aK=int32(*_i16(a,uint32(c+80)))
aL=aJ-aK
aM=aI+aL
aN=32
aO=int32(*_i16(a,uint32(c+aN)))
aP=int32(*_i16(a,uint32(c+48)))
aQ=aO-aP
aR=int32(*_i16(a,uint32(c)))
aS=int32(*_i16(a,uint32(c+16)))
aT=aR-aS
aU=aQ+aT
*_i32(a,uint32(e+284))=aM+aU
aV=aG+aH
aW=aK+aJ
aX=aV+aW
aY=aO+aP
aZ=aR+aS
a0=aY+aZ
*_i32(a,uint32(e+256))=aX+a0
a1=aL-aI
a2=aT-aQ
*_i32(a,uint32(e+272))=a1+a2
a3=aW-aV
a4=aZ-aY
*_i32(a,uint32(e+268))=a3+a4
*_i32(a,uint32(e+280))=aU-aM
*_i32(a,uint32(e+264))=a0-aX
*_i32(a,uint32(e+276))=a2-a1
*_i32(a,uint32(e+260))=a4-a3
c=c+2
u=u+aN
goto A
D:dj= *_i32(a,uint32(n+g))
*_i32(a,uint32(n+l5))=dj
n=n+4
goto C
y:w=0
E:if base.B2i32(w==256)!=0{goto a
}
o=l5+w
bC=o+768
bD= *_i32(a,uint32(o))
bE=o+256
bF= *_i32(a,uint32(bE))
x=1
bG=(bD-bF)>>(uint(x)%32)
bH=o+512
bI= *_i32(a,uint32(bH))
bJ= *_i32(a,uint32(bC))
bK=(bI-bJ)>>(uint(x)%32)
*_i32(a,uint32(bC))=bG-bK
bL=(bD+bF)>>(uint(x)%32)
bM=(bJ+bI)>>(uint(x)%32)
*_i32(a,uint32(bH))=bL-bM
*_i32(a,uint32(bE))=bG+bK
*_i32(a,uint32(o))=bL+bM
w=w+4
goto E
u:A=0
F:if A==1024{goto a
}
p=A+l5
bP=p+3072
bQ= *_i32(a,uint32(p))
bR=p+1024
bS= *_i32(a,uint32(bR))
B=2
bT=(bQ-bS)>>(uint(B)%32)
bU=p+2048
bV= *_i32(a,uint32(bU))
bW= *_i32(a,uint32(bP))
bX=(bV-bW)>>(uint(B)%32)
*_i32(a,uint32(bP))=bT-bX
bY=(bQ+bS)>>(uint(B)%32)
bZ=(bW+bV)>>(uint(B)%32)
*_i32(a,uint32(bU))=bY-bZ
*_i32(a,uint32(bR))=bT+bX
*_i32(a,uint32(p))=bZ+bY
A=A+4
goto F
G:y=y+8
z=z+1024
ag=ag+16
goto t
w:D=0
H:if base.B2i32(D==256)!=0{goto G
}
q=z+D
b3=q+768
b4= *_i32(a,uint32(q))
b5=q+256
b6= *_i32(a,uint32(b5))
E=1
b7=(b4-b6)>>(uint(E)%32)
b8=q+512
b9= *_i32(a,uint32(b8))
ca= *_i32(a,uint32(b3))
cb=(b9-ca)>>(uint(E)%32)
*_i32(a,uint32(b3))=b7-cb
cc=(b4+b6)>>(uint(E)%32)
cd=(ca+b9)>>(uint(E)%32)
*_i32(a,uint32(b8))=cc-cd
*_i32(a,uint32(b5))=b7+cb
*_i32(a,uint32(q))=cc+cd
D=D+4
goto H
q:i=F
H=0
I:if H==8{goto J
}
J=ak+ -32+H
cf=int32(*_i16(a,uint32(J)))
K=1
cg=int32(*_i16(a,uint32(J+8)))
ch=(cf-cg)>>(uint(K)%32)
ci=int32(*_i16(a,uint32(J+16)))
cj=int32(*_i16(a,uint32(J+24)))
ck=(ci-cj)>>(uint(K)%32)
dt=ch-ck
*_u16(a,uint32(i)+6)=uint16(dt)
cl=(cf+cg)>>(uint(K)%32)
cm=(cj+ci)>>(uint(K)%32)
du=cl-cm
*_u16(a,uint32(i)+4)=uint16(du)
dv=ck+ch
*_u16(a,uint32(i)+2)=uint16(dv)
dw=cm+cl
*_u16(a,uint32(i))=uint16(dw)
i=i+8
H=H+2
goto I
K:m.G0=F- -64
goto a
J:al=F
am=0
an=l5
L:if am==4{goto K
}
ao=al
I=0
M:if I!=16{ds=int32(*_i16(a,uint32(ao)))
*_i32(a,uint32(I+an))=ds
ao=ao+8
I=I+4
goto M
}
al=al+2
am=am+1
an=an+16
goto L
o:O=0
aq=j
N:if O==16{goto O
}
Fn27426(m,j+128+O,8,aq)
a=m.M
O=O+2
aq=aq+16
goto N
P:m.G0=j+256
goto a
O:ar=j
as=0
at=l5
Q:if as==8{goto P
}
P=0
au=ar
R:if P!=32{dC=int32(*_i16(a,uint32(au)))
*_i32(a,uint32(at+P))=dC
P=P+4
au=au+16
goto R
}
ar=ar+2
as=as+1
at=at+32
goto Q
m:R=0
S:k=l5+R
if base.B2i32(R==256)==0{goto T
}
ax=k
ay=0
U:if ay==16{goto a
}
T= -16
V:if T!=0{goto W
}
ax=ax- -64
ay=ay+1
goto U
T:cw=k+768
cx= *_i32(a,uint32(cw))
cy=k+512
cz= *_i32(a,uint32(cy))
S=1
cA=(cx+cz)>>(uint(S)%32)
cB=k+256
cC= *_i32(a,uint32(cB))
cD= *_i32(a,uint32(k))
cE=(cC+cD)>>(uint(S)%32)
*_i32(a,uint32(k))=cA+cE
cF=(cD-cC)>>(uint(S)%32)
cG=(cz-cx)>>(uint(S)%32)
*_i32(a,uint32(cw))=cF-cG
*_i32(a,uint32(cy))=cE-cA
*_i32(a,uint32(cB))=cF+cG
R=R+4
goto S
W:cH=ax+T
cI=cH-208
dD= *_i32(a,uint32(cI))
cJ=cH-224
dE= *_i32(a,uint32(cJ))
*_i32(a,uint32(cI))=dE
*_i32(a,uint32(cJ))=dD
T=T+4
goto V
i:W=0
X:if W==1024{goto a
}
s=W+l5
cM=s+3072
cN= *_i32(a,uint32(s))
cO=s+1024
cP= *_i32(a,uint32(cO))
X=2
cQ=(cN-cP)>>(uint(X)%32)
cR=s+2048
cS= *_i32(a,uint32(cR))
cT= *_i32(a,uint32(cM))
cU=(cS-cT)>>(uint(X)%32)
*_i32(a,uint32(cM))=cQ-cU
cV=(cN+cP)>>(uint(X)%32)
cW=(cT+cS)>>(uint(X)%32)
*_i32(a,uint32(cR))=cV-cW
*_i32(a,uint32(cO))=cQ+cU
*_i32(a,uint32(s))=cW+cV
W=W+4
goto X
Y:U=U+8
V=V+1024
aA=aA+16
goto h
k:Z=0
Z:l=V+Z
if base.B2i32(Z==256)==0{goto aa
}
aD=l
aE=0
ab:if aE==16{goto Y
}
ab= -16
ac:if ab!=0{goto ad
}
aD=aD- -64
aE=aE+1
goto ab
aa:c0=l+768
c1= *_i32(a,uint32(c0))
c2=l+512
c3= *_i32(a,uint32(c2))
aa=1
c4=(c1+c3)>>(uint(aa)%32)
c5=l+256
c6= *_i32(a,uint32(c5))
c7= *_i32(a,uint32(l))
c8=(c6+c7)>>(uint(aa)%32)
*_i32(a,uint32(l))=c4+c8
c9=(c7-c6)>>(uint(aa)%32)
da=(c3-c1)>>(uint(aa)%32)
*_i32(a,uint32(c0))=c9-da
*_i32(a,uint32(c2))=c8-c4
*_i32(a,uint32(c5))=c9+da
Z=Z+4
goto Z
ad:db=aD+ab
dc=db-208
dF= *_i32(a,uint32(dc))
dd=db-224
dG= *_i32(a,uint32(dd))
*_i32(a,uint32(dc))=dG
*_i32(a,uint32(dd))=dF
ab=ab+4
goto ac
d:return
}
func Fn29314(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ao,ap,aq,ar,as,at,h,i,au,av,j,aw,ax,k,l,cP int32
var ay,cQ,az,cR,E,F,aA,cS,cT,aB,aC,aD,aE,G,aF,aG int32
var aH,cU,aI,cV,cW,aJ,aK,aL,aM,H,aN,aO,aP,cX,aQ,aR int32
var aS,aT,aU,cY,cZ,aV,aW,aX,aY,I,aZ,a0,a1,c0,a2,a3 int32
var n,J,o,a4,a5,c1,c2,c3,a6,c4,a7,c5,a8,a9,c6,ba int32
var bb,bc,d,K,L,bd,N,c7,be,b,bf,O,P,bg,c8,c9 int32
var bh,bi,bj,bk,Q,bl,bm,bn,da,bo,bp,bq,p,R,q,br int32
var bs,db,dc,r,bt,bu,S,bv,c,bw,dd,de,bx,by,bz,bA int32
var T,bB,bC,bD,df,bE,bF,s,U,t,bG,bH,dg,dh,bI,bJ int32
var e,u,V,bK,v,f,W,bL,X,bM,di,dj,bN,bO,bP,bQ int32
var Y,bR,bS,bT,dk,Z,aa,bU,bV,w,ab,x,bW,bX,dl,dm int32
var bY,bZ,dn,do,b0,b1,b2,b3,ac,b4,b5,b6,dp,b7,b8,b9 int32
var y,ad,z,ca,cb,dq,dr,cc,cd,g,ce,ds,dt,cf,cg,ch int32
var ci,ae,cj,ck,cl,du,af,cm,cn,A,ag,B,co,cp,dv,dw int32
var cq,ah,cr,dx,dy,cs,ct,cu,cv,ai,cw,cx,cy,dz,aj,ak int32
var cz,cA,C,al,D,cB,cC,dA,dB,am,dC,dD,cD,dE,dF,dG int32
var an,cE,cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO int32
ao=0
ap=int32(*_u16(a,uint32(l2)))
aq=int32(*_u16(a,uint32(l1)))
if ap!=aq{ar=2
}else{ar=ao
}
as=int32(*_u16(a,uint32(l2)+2))
at=int32(*_u16(a,uint32(l1)+2))
h=ar|base.B2i32(as!=at)
i=as-at
au=65535
av=0
j=ap-aq
if j&au!=0{aw=2
}else{aw=av
}
ax=base.B2i32(i&au!=av)|aw
k= *_i32(a,uint32(l3)+uint32(_consts[148]))
l=k+11912
cP=int32(*_u8(a,uint32(l3)+uint32(_consts[149])))
if cP==1{ay=2
cQ=base.I32_div_s(base.I32_extend16_s(j),ay)
az=1
cR=base.I32_div_s(base.I32_extend16_s(i),ay)
E=cR<<(uint(az)%32)
F=cQ<<(uint(az)%32)
}else{E=i
F=j
}
aA=l+h<<1
cS=int32(*_u16(a,uint32(aA)))
if h!=0{cT=int32(*_u16(a,uint32(aA-2)))
aB=(-32768-cT)&65535
}else{aB=0
}
aC=(-32768-cS)&65535-aB
if aC<=4{aD=4
}else{aD=aC
}
aE=aD&65535
if 32767<=uint32(aE){G=32767
}else{G=aE
}
aF=14-(base.I32_clz(G)^31)
aG=255
aH=int32(uint32(G<<(uint(aF)%32)<<8+16384)>>15)
cU=int32(*_u16(a,uint32((int32(uint32(aG-aH)>>23)|aH)&aG<<1)+uint32(_consts[150])))
aI=l+ax<<1
cV=int32(*_u16(a,uint32(aI)))
if ax!=0{cW=int32(*_u16(a,uint32(aI-2)))
aJ=(-32768-cW)&65535
}else{aJ=0
}
aK=(-32768-cV)&65535-aJ
if aK<=4{aL=4
}else{aL=aK
}
aM=aL&65535
if 32767<=uint32(aM){H=32767
}else{H=aM
}
aN=14-(base.I32_clz(H)^31)
aO=255
aP=int32(uint32(H<<(uint(aN)%32)<<8+16384)>>15)
cX=int32(*_u16(a,uint32((int32(uint32(aO-aP)>>23)|aP)&aO<<1)+uint32(_consts[150])))
aQ=65535
aR=0
if F&aQ!=0{aS=2
}else{aS=aR
}
aT=base.B2i32(E&aQ!=aR)|aS
aU=l+aT<<1
cY=int32(*_u16(a,uint32(aU)))
if aT!=0{cZ=int32(*_u16(a,uint32(aU-2)))
aV=(-32768-cZ)&65535
}else{aV=0
}
aW=(-32768-cY)&65535-aV
if aW<=4{aX=4
}else{aX=aW
}
aY=aX&65535
if 32767<=uint32(aY){I=32767
}else{I=aY
}
aZ=14-(base.I32_clz(I)^31)
a0=255
a1=int32(uint32(I<<(uint(aZ)%32)<<8+16384)>>15)
c0=int32(*_u16(a,uint32((int32(uint32(a0-a1)>>23)|a1)&a0<<1)+uint32(_consts[150])))
a2=int32(*_u16(a,uint32(k)+uint32(_consts[151])))
a3=int32(uint32(a2)>>4)+5
n=l
J=0
for{o=int32(*_u16(a,uint32(n)))
if J<h{a4=o+(32768-o)>>(uint(a3)%32)
}else{a4=o-int32(uint32(o)>>(uint(a3)%32))
}
*_u16(a,uint32(n))=uint16(a4)
a5=J+1
if 3!=a5{n=n+2
J=a5
continue
}
break
break
}
c1=int32(*_u16(a,uint32(k)+uint32(_consts[151])))
c2=c1+base.B2i32(uint32(a2)<32)
*_u16(a,uint32(k)+uint32(_consts[151]))=uint16(c2)
c3= *_i32(a,uint32(l0)+48)
a6=aF<<9+cU+c3
*_i32(a,uint32(l0)+48)=a6
c4= *_i32(a,uint32(l0)+52)
a7=aN<<9+cX+c4
*_i32(a,uint32(l0)+52)=a7
c5= *_i32(a,uint32(l0)+56)
a8=aZ<<9+c0+c5
*_i32(a,uint32(l0)+56)=a8
a9=l0+h<<2
c6= *_i32(a,uint32(a9)+24)
*_i32(a,uint32(a9)+24)=c6+1
ba=a6
bb=a7
bc=a8
d=ao
K=12000
for{if d!=2{if d!=0{L=i
}else{L=j
}
bd=L&65535
if bd==0{N=0
an=N
cE=N
cF=ba
cG=bb
cH=bc
cI=N
}else{c7=int32(*_u8(a,uint32(l3)+uint32(_consts[149])))
be= *_i32(a,uint32(l3)+uint32(_consts[148]))
b=be+d*138
bf=b+11976
O=base.I32_extend16_s(L)
P=int32(uint32(O)>>31)
bg=bf+P<<1
c8=int32(*_u16(a,uint32(bg)))
if P!=0{c9=int32(*_u16(a,uint32(bg-2)))
bh=(-32768-c9)&65535
}else{bh=0
}
bi=(-32768-c8)&65535-bh
if bi<=4{bj=4
}else{bj=bi
}
bk=bj&65535
if 32767<=uint32(bk){Q=32767
}else{Q=bk
}
bl=14-(base.I32_clz(Q)^31)
bm=255
bn=int32(uint32(Q<<(uint(bl)%32)<<8+16384)>>15)
da=int32(*_u16(a,uint32((int32(uint32(bm-bn)>>23)|bn)&bm<<1)+uint32(_consts[150])))
bo=4
bp=int32(*_u16(a,uint32(b)+uint32(_consts[152])))
bq=int32(uint32(bp)>>(uint(bo)%32))+bo
p=bf
R=0
for{q=int32(*_u16(a,uint32(p)))
if R<P{br=q+(32768-q)>>(uint(bq)%32)
}else{br=q-int32(uint32(q)>>(uint(bq)%32))
}
*_u16(a,uint32(p))=uint16(br)
bs=R+1
if 1!=bs{p=p+2
R=bs
continue
}
break
break
}
db=int32(*_u16(a,uint32(b)+uint32(_consts[152])))
dc=db+base.B2i32(uint32(bp)<32)
*_u16(a,uint32(b)+uint32(_consts[152]))=uint16(dc)
r=b+11922
bt=31
bu=O>>(uint(bt)%32)
S=bu^ -1+(O^bu)
bv=S>>3
if bv!=0{c=base.I32_clz(bv)^bt
}else{c=0
}
bw=r+c<<1
dd=int32(*_u16(a,uint32(bw)))
if c!=0{de=int32(*_u16(a,uint32(bw-2)))
bx=(-32768-de)&65535
}else{bx=0
}
by=(-32768-dd)&65535-bx
if by<=4{bz=4
}else{bz=by
}
bA=bz&65535
if 32767<=uint32(bA){T=32767
}else{T=bA
}
bB=14-(base.I32_clz(T)^31)
bC=255
bD=int32(uint32(T<<(uint(bB)%32)<<8+16384)>>15)
df=int32(*_u16(a,uint32((int32(uint32(bC-bD)>>23)|bD)&bC<<1)+uint32(_consts[150])))
bE=int32(*_u16(a,uint32(b)+uint32(_consts[153])))
bF=int32(uint32(bE)>>4)+5
s=r
U=0
for{t=int32(*_u16(a,uint32(s)))
if U<c{bG=t+(32768-t)>>(uint(bF)%32)
}else{bG=t-int32(uint32(t)>>(uint(bF)%32))
}
*_u16(a,uint32(s))=uint16(bG)
bH=U+1
if 10!=bH{s=s+2
U=bH
continue
}
break
break
}
dg=int32(*_u16(a,uint32(b)+uint32(_consts[153])))
dh=dg+base.B2i32(uint32(bE)<32)
*_u16(a,uint32(b)+uint32(_consts[153]))=uint16(dh)
if c!=0{bI=int32(-2)<<(uint(c+2)%32)
}else{bI=0
}
bJ=bI+S
e=bJ>>3
if c!=0{u=b+11966
}else{u=r+e*10+24
}
V=int32(uint32(bJ)>>1)&3
if c!=0{bK=0
v=bK
f=be+K
W=bK
for{if v==c{cc=W
break
}
bL=1
X=int32(uint32(e)>>(uint(v)%32))&bL
bM=f+X<<(uint(bL)%32)
di=int32(*_u16(a,uint32(bM)))
if X!=0{dj=int32(*_u16(a,uint32(bM-2)))
bN=(-32768-dj)&65535
}else{bN=0
}
bO=(-32768-di)&65535-bN
if bO<=4{bP=4
}else{bP=bO
}
bQ=bP&65535
if 32767<=uint32(bQ){Y=32767
}else{Y=bQ
}
bR=14-(base.I32_clz(Y)^31)
bS=255
bT=int32(uint32(Y<<(uint(bR)%32)<<8+16384)>>15)
dk=int32(*_u16(a,uint32((int32(uint32(bS-bT)>>23)|bT)&bS<<1)+uint32(_consts[150])))
Z=4
aa=f+Z
bU=int32(*_u16(a,uint32(aa)))
bV=int32(uint32(bU)>>(uint(Z)%32))+Z
w=f
ab=0
for{x=int32(*_u16(a,uint32(w)))
if ab<X{bW=x+(32768-x)>>(uint(bV)%32)
}else{bW=x-int32(uint32(x)>>(uint(bV)%32))
}
*_u16(a,uint32(w))=uint16(bW)
bX=ab+1
if 1!=bX{w=w+2
ab=bX
continue
}
break
break
}
dl=int32(*_u16(a,uint32(aa)))
dm=dl+base.B2i32(uint32(bU)<32)
*_u16(a,uint32(aa))=uint16(dm)
v=v+1
f=f+6
W=W+(bR<<9+dk)
continue
break
}
}else{bY=b+11994
bZ=bY+e<<1
dn=int32(*_u16(a,uint32(bZ)))
if e!=0{do=int32(*_u16(a,uint32(bZ-2)))
b0=(-32768-do)&65535
}else{b0=0
}
b1=(-32768-dn)&65535-b0
if b1<=4{b2=4
}else{b2=b1
}
b3=b2&65535
if 32767<=uint32(b3){ac=32767
}else{ac=b3
}
b4=14-(base.I32_clz(ac)^31)
b5=255
b6=int32(uint32(ac<<(uint(b4)%32)<<8+16384)>>15)
dp=int32(*_u16(a,uint32((int32(uint32(b5-b6)>>23)|b6)&b5<<1)+uint32(_consts[150])))
b7=4
b8=int32(*_u16(a,uint32(b)+uint32(_consts[154])))
b9=int32(uint32(b8)>>(uint(b7)%32))+b7
y=bY
ad=0
for{z=int32(*_u16(a,uint32(y)))
if ad<base.I32_extend8_s(e){ca=z+(32768-z)>>(uint(b9)%32)
}else{ca=z-int32(uint32(z)>>(uint(b9)%32))
}
*_u16(a,uint32(y))=uint16(ca)
cb=ad+1
if 1!=cb{y=y+2
ad=cb
continue
}
break
break
}
dq=int32(*_u16(a,uint32(b)+uint32(_consts[154])))
dr=dq+base.B2i32(uint32(b8)<32)
*_u16(a,uint32(b)+uint32(_consts[154]))=uint16(dr)
cc=b4<<9+dp
}
cd=1
g=S&cd
ce=u+V<<(uint(cd)%32)
ds=int32(*_u16(a,uint32(ce)))
if V!=0{dt=int32(*_u16(a,uint32(ce-2)))
cf=(-32768-dt)&65535
}else{cf=0
}
cg=(-32768-ds)&65535-cf
if cg<=4{ch=4
}else{ch=cg
}
ci=ch&65535
if 32767<=uint32(ci){ae=32767
}else{ae=ci
}
cj=14-(base.I32_clz(ae)^31)
ck=255
cl=int32(uint32(ae<<(uint(cj)%32)<<8+16384)>>15)
du=int32(*_u16(a,uint32((int32(uint32(ck-cl)>>23)|cl)&ck<<1)+uint32(_consts[150])))
af=u+8
cm=int32(*_u16(a,uint32(af)))
cn=int32(uint32(cm)>>4)+5
A=u
ag=0
for{B=int32(*_u16(a,uint32(A)))
if ag<V{co=B+(32768-B)>>(uint(cn)%32)
}else{co=B-int32(uint32(B)>>(uint(cn)%32))
}
*_u16(a,uint32(A))=uint16(co)
cp=ag+1
if 3!=cp{A=A+2
ag=cp
continue
}
break
break
}
dv=int32(*_u16(a,uint32(af)))
dw=dv+base.B2i32(uint32(cm)<32)
*_u16(a,uint32(af))=uint16(dw)
if c7&1!=0{if c!=0{cq=66
}else{cq=60
}
ah=r+cq
cr=ah+g<<1
dx=int32(*_u16(a,uint32(cr)))
if g!=0{dy=int32(*_u16(a,uint32(cr-2)))
cs=(-32768-dy)&65535
}else{cs=0
}
ct=(-32768-dx)&65535-cs
if ct<=4{cu=4
}else{cu=ct
}
cv=cu&65535
if 32767<=uint32(cv){ai=32767
}else{ai=cv
}
cw=14-(base.I32_clz(ai)^31)
cx=255
cy=int32(uint32(ai<<(uint(cw)%32)<<8+16384)>>15)
dz=int32(*_u16(a,uint32((int32(uint32(cx-cy)>>23)|cy)&cx<<1)+uint32(_consts[150])))
aj=4
ak=ah+aj
cz=int32(*_u16(a,uint32(ak)))
cA=int32(uint32(cz)>>(uint(aj)%32))+aj
C=ah
al=0
for{D=int32(*_u16(a,uint32(C)))
if al<g{cB=D+(32768-D)>>(uint(cA)%32)
}else{cB=D-int32(uint32(D)>>(uint(cA)%32))
}
*_u16(a,uint32(C))=uint16(cB)
cC=al+1
if 1!=cC{C=C+2
al=cC
continue
}
break
break
}
dA=int32(*_u16(a,uint32(ak)))
dB=dA+base.B2i32(uint32(cz)<32)
*_u16(a,uint32(ak))=uint16(dB)
am=cw<<9+dz
}else{am=0
}
dC= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=dC+(g^1)
dD= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=dD+g
cD=bl<<9+da+(bB<<9+df)+cc+(cj<<9+du)
dE= *_i32(a,uint32(l0)+56)
dF= *_i32(a,uint32(l0)+52)
dG= *_i32(a,uint32(l0)+48)
an=cD
cE=am
cF=dG
cG=dF
cH=dE
cI=cD+am
}
cJ=cF+cI
*_i32(a,uint32(l0)+48)=cJ
if d!=0{cK=E
}else{cK=F
}
if cK&65535!=0{cL=an
}else{cL=0
}
cM=cH+cL
*_i32(a,uint32(l0)+56)=cM
if bd!=0{cN=an+cE
}else{cN=0
}
cO=cG+cN
*_i32(a,uint32(l0)+52)=cO
ba=cJ
bb=cO
bc=cM
d=d+1
K=K+138
continue
}
break
break
}
return
}
func Fn29419(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var ag,bz,b,ah,ai,aj,e,v,w,ak,al,am,bA,bB,c,bC int32
var bD,x,y,z,A,B,C,bE,bF,bG,bH,bI,an,h,D,ao int32
var ap,i,E,aq,ar,as,bJ,bK,d,bL,bM,F,G,H,I,J int32
var K,bN,bO,bP,bQ,bR,j,L,at,bS,k,au,av int32
var l,n int64
var N,o,bT,O,bU,bV,aw,bW,ax,ay,az,aA,bX,aB,aC,aD float64
var bY,aE,bZ,b0,aF,aG,b1,aH,aI,b2,b3,P,f,aJ,aK,aL float64
var Q,R,p,b4,aM,aN,S,aO,aP,aQ,b5,aR,aS,aT,aU,q float64
var aV,T,aW,aX,U,aY,aZ,V,r,b6,W,b7,b8,a0,b9,a1 float64
var a2,a3,a4,ca,a5,a6,a7,cb,a8,cc,cd,a9,ba,ce,bb,bc float64
var cf,cg,X,g,bd,be,bf,Y,Z,s,ch,bg,bh,aa,bi,bj float64
var bk,ci,bl,bm,bn,bo,t,bp,ab,bq,br,ac,bs,bt,bu,bv float64
var ad,u,bw,ae,bx,af,by float64
ag=0
bz=m.G0
b=bz-144
m.G0=b
base.MemoryFill(m,b,ag,int32(40))
l=4607182418800017408
*_i64(a,uint32(b)+64)=l
*_i64(a,uint32(b)+56)=l
*_i64(a,uint32(b)+48)=l
*_i64(a,uint32(b)+40)=l
ah=b+72
base.MemoryFill(m,ah,ag,int32(68))
if l7!=0{goto n
}
o:ai=0
if ai<l5{goto p
}
aj=ai
q:N=float64(100)
e=l4
v=aj
r:if v==0{goto a
}
w=0
ak= *_i32(a,uint32(l1))
al=ak+e*240
am= *_i32(a,uint32(l0)+204)
if w<=e{goto s
}
bB= *_i32(a,uint32(am))
if uint32(al)<uint32(bB){c=w
goto b
}
t:c=ak+e*240
b:if c==0{goto a
}
bC= *_i32(a,uint32(l3))
bD= *_i32(a,uint32(l3)+4)
o= *_f64(a,uint32(c)+64)
bT= *_f64(a,uint32(c)+160)
O=base.F64_mul(o,bT)
*_f64(a,uint32(b)+72)=O
bU= *_f64(a,uint32(b)+80)
*_f64(a,uint32(b)+80)=base.F64_add(O,bU)
bV= *_f64(a,uint32(b)+88)
*_f64(a,uint32(b)+88)=base.F64_add(base.F64_abs(O),bV)
if base.F64_gt(o,float64(0.05))!=0{goto u
}
v:x=0
y=Fn29420(m,l0,l1,e)
a=m.M
if y==x{z=x
goto c
}
aE= *_f64(a,uint32(y)+72)
bZ= *_f64(a,uint32(y)+56)
if base.F64_gt(aE,bZ)==0{z=x
goto c
}
z=base.F64_ge(aE,float64(0.5))
c:if z!=0{goto w
}
aF= *_f64(a,uint32(b)+40)
A=0
B=Fn29420(m,l0,l1,e+1)
a=m.M
if B==A{C=A
goto d
}
aG= *_f64(a,uint32(B)+72)
b1= *_f64(a,uint32(B)+56)
if base.F64_gt(aG,b1)==0{C=A
goto d
}
C=base.F64_ge(aG,float64(0.5))
d:if C!=0{R=aF
goto e
}
aH=Fn29425(m,c)
a=m.M
aI=float64(1)
b2= *_f64(a,uint32(c)+56)
b3= *_f64(a,uint32(c)+64)
P=base.F64_mul(base.F64_sub(b2,b3),float64(0.5))
if base.F64_gt(P,aI)!=0{f=aI
goto f
}
if base.F64_lt(P,float64(0))==0{f=P
goto f
}
f=float64(0)
f:aJ=base.F64_add(base.F64_mul(base.F64_sub(float64(1),aH),f),aH)
if base.F64_gt(f,aJ)!=0{goto x
}
aK=aJ
y:aL=base.F64_mul(aK,aF)
if base.F64_lt(aL,float64(0.01))!=0{goto z
}
Q=aL
A: *_f64(a,uint32(b)+40)=Q
R=Q
e:p= *_f64(a,uint32(b)+72)
bE= *_i32(a,uint32(l2)+uint32(_consts[155]))
bF= *_i32(a,uint32(l3)+28)
b4=Fn29485(m,bE,bF)
a=m.M
aM=base.F64_add(base.F64_mul(b4,float64(0.015)),float64(0.5))
aN=float64(1.5)
if base.F64_lt(aM,aN)!=0{goto B
}
S=aN
C:aO=Fn29426(m,l3,c)
a=m.M
bG= *_i32(a,uint32(l3))
bH= *_i32(a,uint32(l3)+4)
if uint32(bG*bH)<230401{goto D
}
aP=float64(1000)
E:aQ=base.F64_mul(aO,aP)
b5= *_f64(a,uint32(c)+16)
aR=base.F64_mul(aO,b5)
if base.F64_lt(aR,aQ)!=0{goto F
}
aS=aR
G:aT= *_f64(a,uint32(c)+32)
if base.F64_lt(aT,float64(0))!=0{goto H
}
aU=float64(1e-06)
I:q=base.F64_mul(S,base.F64_mul(base.F64_div(aS,base.F64_add(aT,aU)),float64(12.5)))
if base.F64_gt(p,float64(0))!=0{goto J
}
aX=float64(90)
U=base.F64_add(base.F64_mul(q,base.F64_mul(p,float64(0.5))),q)
K:aY=base.F64_mul(S,aX)
if base.F64_lt(U,aY)!=0{goto L
}
aZ=aY
M:if l7!=0{goto N
}
O:an=1
N=base.F64_add(base.F64_mul(R,aZ),N)
e=e+an
v=v-an
goto r
n: *_i32(a,uint32(l7))=0
goto o
p:aj=l5
goto q
P:h=0
base.MemoryFill(m,b,h,int32(40))
n=4607182418800017408
*_i64(a,uint32(b)+64)=n
*_i64(a,uint32(b)+56)=n
*_i64(a,uint32(b)+48)=n
*_i64(a,uint32(b)+40)=n
base.MemoryFill(m,ah,h,int32(68))
V=float64(0)
D=h
Q:ao=D-1
if ao<h-l6{goto g
}
ap=l4+D
i=ap-1
E=0
aq= *_i32(a,uint32(l1))
ar=aq+i*240
as= *_i32(a,uint32(l0)+204)
if E<=i{goto R
}
bK= *_i32(a,uint32(as))
if uint32(ar)<uint32(bK){d=E
goto h
}
S:d=aq+i*240
h:if d==0{goto g
}
bL= *_i32(a,uint32(l3))
bM= *_i32(a,uint32(l3)+4)
r= *_f64(a,uint32(d)+64)
b6= *_f64(a,uint32(d)+160)
W=base.F64_mul(r,b6)
*_f64(a,uint32(b)+72)=W
b7= *_f64(a,uint32(b)+80)
*_f64(a,uint32(b)+80)=base.F64_add(W,b7)
b8= *_f64(a,uint32(b)+88)
*_f64(a,uint32(b)+88)=base.F64_add(base.F64_abs(W),b8)
if base.F64_gt(r,float64(0.05))!=0{goto T
}
U:F=0
G=Fn29420(m,l0,l1,i)
a=m.M
if G==F{H=F
goto i
}
a8= *_f64(a,uint32(G)+72)
cc= *_f64(a,uint32(G)+56)
if base.F64_gt(a8,cc)==0{H=F
goto i
}
H=base.F64_ge(a8,float64(0.5))
i:if H!=0{goto V
}
a9= *_f64(a,uint32(b)+40)
I=0
J=Fn29420(m,l0,l1,ap)
a=m.M
if J==I{K=I
goto j
}
ba= *_f64(a,uint32(J)+72)
ce= *_f64(a,uint32(J)+56)
if base.F64_gt(ba,ce)==0{K=I
goto j
}
K=base.F64_ge(ba,float64(0.5))
j:if K!=0{Z=a9
goto k
}
bb=Fn29425(m,d)
a=m.M
bc=float64(1)
cf= *_f64(a,uint32(d)+56)
cg= *_f64(a,uint32(d)+64)
X=base.F64_mul(base.F64_sub(cf,cg),float64(0.5))
if base.F64_gt(X,bc)!=0{g=bc
goto l
}
if base.F64_lt(X,float64(0))==0{g=X
goto l
}
g=float64(0)
l:bd=base.F64_add(base.F64_mul(base.F64_sub(float64(1),bb),g),bb)
if base.F64_gt(g,bd)!=0{goto W
}
be=bd
X:bf=base.F64_mul(be,a9)
if base.F64_lt(bf,float64(0.01))!=0{goto Y
}
Y=bf
Z: *_f64(a,uint32(b)+40)=Y
Z=Y
k:s= *_f64(a,uint32(b)+72)
bN= *_i32(a,uint32(l2)+uint32(_consts[155]))
bO= *_i32(a,uint32(l3)+28)
ch=Fn29485(m,bN,bO)
a=m.M
bg=base.F64_add(base.F64_mul(ch,float64(0.015)),float64(0.5))
bh=float64(1.5)
if base.F64_lt(bg,bh)!=0{goto aa
}
aa=bh
ab:bi=Fn29426(m,l3,d)
a=m.M
bP= *_i32(a,uint32(l3))
bQ= *_i32(a,uint32(l3)+4)
if uint32(bP*bQ)<230401{goto ac
}
bj=float64(1000)
ad:bk=base.F64_mul(bi,bj)
ci= *_f64(a,uint32(d)+16)
bl=base.F64_mul(bi,ci)
if base.F64_lt(bl,bk)!=0{goto ae
}
bm=bl
af:bn= *_f64(a,uint32(d)+32)
if base.F64_lt(bn,float64(0))!=0{goto ag
}
bo=float64(1e-06)
ah:t=base.F64_mul(aa,base.F64_mul(base.F64_div(bm,base.F64_add(bn,bo)),float64(12.5)))
if base.F64_gt(s,float64(0))!=0{goto ai
}
br=float64(90)
ac=base.F64_add(base.F64_mul(t,base.F64_mul(s,float64(0.5))),t)
aj:bs=base.F64_mul(aa,br)
if base.F64_lt(ac,bs)!=0{goto ak
}
bt=bs
al:if l7!=0{goto am
}
an:V=base.F64_add(base.F64_mul(Z,bt),V)
D=ao
goto Q
a:goto P
s:bA= *_i32(a,uint32(am)+4)
if uint32(al)<uint32(bA){goto t
}
c=w
goto b
u:aw= *_f64(a,uint32(c)+136)
bW= *_f64(a,uint32(c)+128)
ax=base.F64_div(base.F64_abs(aw),base.F64_add(base.F64_abs(bW),float64(1e-06)))
ay=base.F64_mul(base.F64_convert_i32_s(bC),aw)
if base.F64_gt(ay,ax)!=0{goto ao
}
az=ay
ap:aA= *_f64(a,uint32(c)+120)
bX= *_f64(a,uint32(c)+112)
aB=base.F64_div(base.F64_abs(aA),base.F64_add(base.F64_abs(bX),float64(1e-06)))
aC=base.F64_mul(base.F64_convert_i32_s(bD),aA)
if base.F64_lt(aB,aC)!=0{goto aq
}
aD=aC
ar:bY= *_f64(a,uint32(b)+32)
*_f64(a,uint32(b)+32)=base.F64_add(base.F64_mul(o,az),base.F64_add(base.F64_mul(o,aD),bY))
goto v
ao:az=ax
goto ap
aq:aD=aB
goto ar
w:b0= *_f64(a,uint32(b)+40)
R=b0
goto e
x:aK=f
goto y
z:Q=float64(0.01)
goto A
B:S=aM
goto C
D:aP=float64(500)
goto E
F:aS=aQ
goto G
H:aU=float64(-1e-06)
goto I
J:aV=base.F64_add(p,p)
T=float64(90)
if l10!=0{goto as
}
aW=T
at:aX=aW
U=base.F64_add(base.F64_mul(q,aV),q)
goto K
as:aW=base.F64_add(base.F64_mul(aV,T),T)
goto at
L:aZ=U
goto M
N:bI= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=bI+1
goto O
au:j=l5+l6
L=base.I32_trunc_sat_f64_s(V)+base.I32_trunc_sat_f64_s(N)
if l9==0{k=L
goto m
}
*_i32(a,uint32(l8))=j
at= *_i32(a,uint32(l7))
if j<=at{k=L
goto m
}
bu=base.F64_sqrt(base.F64_convert_i32_s(j))
bv=float64(10)
if base.F64_lt(bu,bv)!=0{goto av
}
ad=bv
aw:bS= *_i32(a,uint32(l2)+uint32(_consts[156]))
u=base.F64_sqrt(base.F64_convert_i32_s(bS))
if base.F64_lt(u,ad)!=0{goto ax
}
bw=u
ay:ae=float64(10)
bx=base.F64_sqrt(base.F64_convert_i32_s(at))
if base.F64_lt(bx,ae)!=0{goto az
}
af=ae
aA:if base.F64_lt(u,af)!=0{goto aB
}
by=u
aC:k=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(bw,ae),float64(200)),base.F64_convert_i32_s(L)),base.F64_add(base.F64_mul(by,float64(10)),float64(200)))))
m:m.G0=b+144
au=j*50
if au<k{goto aD
}
av=au
aE:return av
g:goto au
R:bJ= *_i32(a,uint32(as)+4)
if uint32(ar)<uint32(bJ){goto S
}
d=E
goto h
T:a0= *_f64(a,uint32(d)+136)
b9= *_f64(a,uint32(d)+128)
a1=base.F64_div(base.F64_abs(a0),base.F64_add(base.F64_abs(b9),float64(1e-06)))
a2=base.F64_mul(base.F64_convert_i32_s(bL),a0)
if base.F64_gt(a2,a1)!=0{goto aF
}
a3=a2
aG:a4= *_f64(a,uint32(d)+120)
ca= *_f64(a,uint32(d)+112)
a5=base.F64_div(base.F64_abs(a4),base.F64_add(base.F64_abs(ca),float64(1e-06)))
a6=base.F64_mul(base.F64_convert_i32_s(bM),a4)
if base.F64_lt(a5,a6)!=0{goto aH
}
a7=a6
aI:cb= *_f64(a,uint32(b)+32)
*_f64(a,uint32(b)+32)=base.F64_add(base.F64_mul(r,a3),base.F64_add(base.F64_mul(r,a7),cb))
goto U
aF:a3=a1
goto aG
aH:a7=a5
goto aI
V:cd= *_f64(a,uint32(b)+40)
Z=cd
goto k
W:be=g
goto X
Y:Y=float64(0.01)
goto Z
aa:aa=bg
goto ab
ac:bj=float64(500)
goto ad
ae:bm=bk
goto af
ag:bo=float64(-1e-06)
goto ah
ai:bp=base.F64_add(s,s)
ab=float64(90)
if l10!=0{goto aJ
}
bq=ab
aK:br=bq
ac=base.F64_add(base.F64_mul(t,bp),t)
goto aj
aJ:bq=base.F64_add(base.F64_mul(bp,ab),ab)
goto aK
ak:bt=ac
goto al
am:bR= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=bR+1
goto an
av:ad=bu
goto aw
ax:bw=ad
goto ay
az:af=bx
goto aA
aB:by=af
goto aC
aD:av=k
goto aE
}
func Fn30799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var H,c,I,J,K,L,N,O,P,Q,R,S,T,n,U,x int32
var V,W,o,X,y,Y,Z,p,aa,z,ab,ac,q,ad,A,ae int32
var af,r,ag,B,ah,ai,s,aj,C,ak,al,t,am,D,an,ao int32
var E,ap,F,aq,ar,as,at,u,au,av,aw,ax,ay,az,aA,aB int32
var aC,v,w,G,g,e,f,h,i,j,k,l,d,b int32
H=m.G0
c=H-16
m.G0=c
I=Fn37990(m,l1,8552139)
a=m.M
if I==0{goto e
}
aq=Fn37990(m,l1,8928551)
a=m.M
if aq==0{goto f
}
at=Fn37990(m,l1,8853346)
a=m.M
if at==0{goto g
}
az=Fn37990(m,l1,9072312)
a=m.M
if az!=0{goto h
}
if l3!=0{goto i
}
aC= *_i32(a,uint32(l2))
v=aC
j:w=0
if w<v{goto k
}
G=w
l: *_i32(a,uint32(l0)+68)=G
b=w
a:m.G0=c+16
return b
d:d=6
if g<0{b=d
goto a
}
if f<0{b=d
goto a
}
if e<0{b=d
goto a
}
if i<0{b=d
goto a
}
if l<0{b=d
goto a
}
if k<0{b=d
goto a
}
if j<0{b=d
goto a
}
if h<0{b=d
goto a
}
if f<g{b=d
goto a
}
if e<f{b=d
goto a
}
if i<e{b=d
goto a
}
if 500<l{b=d
goto a
}
if 500<uint32(k){b=d
goto a
}
if 500<uint32(j){b=d
goto a
}
if 500<uint32(h){b=d
goto a
}
*_i32(a,uint32(l0)+64)=h
*_i32(a,uint32(l0)+60)=i
*_i32(a,uint32(l0)+56)=j
*_i32(a,uint32(l0)+52)=e
*_i32(a,uint32(l0)+48)=k
*_i32(a,uint32(l0)+44)=f
*_i32(a,uint32(l0)+40)=l
*_i32(a,uint32(l0)+36)=g
b=0
goto a
e:if l3==0{goto m
}
S=Fn37981(m,l2,c+12,10)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
n= *_i32(a,uint32(c)+12)
U=int32(*_u8(a,uint32(n)))
if U!=44{goto b
}
if n==l2{goto b
}
x=n+1
V=Fn37981(m,x,c+12,10)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
o= *_i32(a,uint32(c)+12)
X=int32(*_u8(a,uint32(o)))
if X!=44{goto b
}
if o==x{goto b
}
y=o+1
Y=Fn37981(m,y,c+12,10)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
p= *_i32(a,uint32(c)+12)
aa=int32(*_u8(a,uint32(p)))
if aa!=44{goto b
}
if p==y{goto b
}
z=p+1
ab=Fn37981(m,z,c+12,10)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
q= *_i32(a,uint32(c)+12)
ad=int32(*_u8(a,uint32(q)))
if ad!=44{goto b
}
if q==z{goto b
}
A=q+1
ae=Fn37981(m,A,c+12,10)
a=m.M
af=m.ExcPending
if af!=0{goto c
}
r= *_i32(a,uint32(c)+12)
ag=int32(*_u8(a,uint32(r)))
if ag!=44{goto b
}
if r==A{goto b
}
B=r+1
ah=Fn37981(m,B,c+12,10)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
s= *_i32(a,uint32(c)+12)
aj=int32(*_u8(a,uint32(s)))
if aj!=44{goto b
}
if s==B{goto b
}
C=s+1
ak=Fn37981(m,C,c+12,10)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
t= *_i32(a,uint32(c)+12)
am=int32(*_u8(a,uint32(t)))
if am!=44{goto b
}
if t==C{goto b
}
D=t+1
an=Fn37981(m,D,c+12,10)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
E= *_i32(a,uint32(c)+12)
ap=int32(*_u8(a,uint32(E)))
F=32
if ap|F!=F{goto b
}
if D!=E{g=S
e=ae
f=Y
h=an
i=ak
j=ah
k=ab
l=V
goto d
}
b:b=6
goto a
m:J= *_i32(a,uint32(l2)+28)
K= *_i32(a,uint32(l2)+24)
L= *_i32(a,uint32(l2)+20)
N= *_i32(a,uint32(l2)+16)
O= *_i32(a,uint32(l2)+12)
P= *_i32(a,uint32(l2)+8)
Q= *_i32(a,uint32(l2)+4)
R= *_i32(a,uint32(l2))
g=R
e=N
f=P
h=J
i=K
j=L
k=O
l=Q
goto d
c:return 0
f:if l3!=0{goto n
}
as= *_i32(a,uint32(l2))
if as!=1{goto o
}
*_i32(a,uint32(l0)+28)=1
b=0
goto a
n:ar=Fn37990(m,l2,8996056)
a=m.M
if ar==0{*_i32(a,uint32(l0)+28)=1
b=0
goto a
}
b=6
goto a
o:b=7
goto a
g:if l3==0{ay=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(l0)+32)=uint8(ay)
b=0
goto a
}
u=0
au=Fn37981(m,l2,u,10)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
if au!=0{ax=1
*_u8(a,uint32(l0)+32)=uint8(ax)
b=u
goto a
}
aw=0
*_u8(a,uint32(l0)+32)=uint8(aw)
b=u
goto a
h:b=12
goto a
i:aA=Fn37981(m,l2,0,10)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
v=aA
goto j
k:G=v
goto l
}
func Fn31093(m*base.Module,l0 int32)int32{a:=m.M
var a0,l,Z,E,b,aa,z,ab,a1,a2,a3,a4,ac,F,G,H int32
var ad,ae,af,I,ag,J,ah,a5,a6,f,i,a7,ai,a8,a9,ba int32
var aj,bb,ak,r,n,al,am,K,an,ao,bc,bd,c,be,bf,bg int32
var bh,bi,ap,bj,aq,L,ar,A,bk,s,B,bl,as,t,bm,at int32
var au,C,N,av,u,aw,ax,O,D,bn,ay,bo,d,j,bp,bq int32
var br,bs,bt,bu,v,o,az,aA,P,aB,aC,aD,bv,aE,bw,g int32
var aF,Q,R,bx,S,T,aG,U,by,e,k,bz,bA,bB,bC,bD int32
var bE,w,p,aH,aI,V,aJ,aK,aL,bF,aM,bG,h,aN,W,aO int32
var aP,aQ,aR,bH,x,aS,bI,X,q,bJ,aT,bK,aU,bL,aV,bM int32
var aW,aX,bN,aY,bO,Y,bP,y int32
var bQ,aZ int64
a0=m.G0
l=a0-16
m.G0=l
Z=3
E= *_i32(a,uint32(l0)+32)
if E==0{y=Z
goto d
}
b= *_i32(a,uint32(E)+364)
if b==0{y=Z
goto d
}
aa= *_i32(a,uint32(b)+584)
z= *_i32(a,uint32(b)+580)
ab= *_i32(a,uint32(E)+360)
a1=int32(*_u8(a,uint32(b)+552))
if a1==0{goto f
}
a2= *_i32(a,uint32(b)+560)
if a2!=ab{goto f
}
a3= *_i32(a,uint32(b)+564)
if a3!=z{goto f
}
if z==0{goto g
}
a4= *_i32(a,uint32(b)+568)
ac=z<<2
F=0
if ac==F{J=F
goto h
}
G=aa
H=a4
ad=ac
q:ae=int32(*_u8(a,uint32(G)))
af=int32(*_u8(a,uint32(H)))
if ae==af{goto r
}
J=ae-af
h:if J==0{goto g
}
f:ah=Fn31082(m,b+552,ab,z,aa)
a=m.M
a5=m.ExcPending
if a5!=0{goto i
}
if ah!=0{y=ah
goto d
}
g:a6= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(a6-4))
i=int32(*_u8(a,uint32(f)))
if i!=255{goto s
}
a9=int32(*_u8(a,uint32(f)+3))
ba=int32(*_u8(a,uint32(f)+2))
aj=8
bb=int32(*_u8(a,uint32(f)+1))
ak=16
c=((a9|(ba<<(uint(aj)%32)|bb<<(uint(ak)%32)))<<(uint(aj)%32)+32768)>>(uint(ak)%32)
a:be= *_i32(a,uint32(l0)+24)
if uint32(be)<uint32(c){y=3
goto d
}
bf= *_i32(a,uint32(b)+556)
bg= *_i32(a,uint32(bf)+8)
*_i32(a,uint32(l)+12)=0
bh= *_i32(a,uint32(l0)+20)
bi= *_i32(a,uint32(l0)+16)
ap=(bh-bi-4)>>2
bj= *_i32(a,uint32(b)+572)
aq=bj*c
if uint32(ap)<uint32(aq){Y=161
goto j
}
L= *_i32(a,uint32(b)+600)
ar= *_i32(a,uint32(b)+596)
A=c*5
if uint32(ar+A)<=uint32(L){u=ar
goto e
}
bk= *_i32(a,uint32(b)+592)
s= *_i32(a,uint32(b)+588)
B=Fn30786(m,bg,1,L,L+A,s,l+12)
a=m.M
bl=m.ExcPending
if bl!=0{goto i
}
*_i32(a,uint32(b)+588)=B
as= *_i32(a,uint32(l)+12)
if as!=0{Y=as
goto j
}
t= *_i32(a,uint32(b)+596)
*_i32(a,uint32(b)+592)=B+t
bm= *_i32(a,uint32(b)+600)
*_i32(a,uint32(b)+600)=bm+A
if s==0{u=t
goto e
}
if B==s{u=t
goto e
}
at= *_i32(a,uint32(l0)+16)
au= *_i32(a,uint32(l0)+20)
if uint32(au)<=uint32(at){u=t
goto e
}
C=at
t:N= *_i32(a,uint32(C))
if uint32(N)<uint32(s){goto k
}
if uint32(bk)<=uint32(N){goto k
}
*_i32(a,uint32(C))=N+(B-s)
k:av=C+4
if uint32(av)<uint32(au){C=av
goto t
}
u=t
e: *_i32(a,uint32(b)+596)=A+u
aw=ap-aq
ax=aw+c
if c!=0{goto u
}
aY=0
v:bO= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=bO+ax<<2
Y=aY
j:bP=1
*_u8(a,uint32(b)+553)=uint8(bP)
y=Y
d:m.G0=l+16
return y
r:I=1
ag=ad-I
if ag!=0{G=G+I
H=H+I
ad=ag
goto q
}
J=F
goto h
i:return 0
w:r=f+1
n= *_i32(a,uint32(l0)+8)
switch i-28{case 0:goto x
case 1:goto y
default:}
if uint32(i)<=246{goto z
}
ao=base.B2i32(uint32(n)<uint32(r))|base.B2i32(uint32(f+2)<=uint32(n))
if uint32(i)<=250{goto A
}
if ao==0{goto B
}
bd=int32(*_u8(a,uint32(r)))
c=64148-(bd|i<<8)
goto a
s:if i!=30{goto w
}
a7= *_i32(a,uint32(l0)+8)
ai=0
a8=Fn31085(m,f,a7,ai,ai)
a=m.M
c=a8>>16
goto a
y:if uint32(f+5)<=uint32(n){goto l
}
if uint32(n)<uint32(r){goto l
}
c=0
goto a
x:if uint32(f+3)<=uint32(n){goto C
}
if!(uint32(n)<uint32(r)){c=0
goto a
}
C:al=int32(*_u16(a,uint32(f)+1))
am=8
c=base.I32_extend16_s(al<<(uint(am)%32)|int32(uint32(al)>>(uint(am)%32)))
goto a
l:K= *_i32(a,uint32(f)+1)
an=8
c=int32(uint32((K^base.I32_rotr(K,int32(16)))&-16711936)>>(uint(an)%32))^base.I32_rotr(K,an)
goto a
z:c=i-139
goto a
A:if ao!=0{bc=int32(*_u8(a,uint32(r)))
c=bc|i<<8-63124
goto a
}
c=0
goto a
B:c=0
goto a
u:O=0
D=ax
D:bn= *_i32(a,uint32(b)+576)
ay=(O+aw)<<2
bo= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(ay+bo))
j=int32(*_u8(a,uint32(d)))
if j!=255{goto E
}
br=int32(*_u8(a,uint32(d)+1))
bs=int32(*_u8(a,uint32(d)+4))
bt=int32(*_u8(a,uint32(d)+2))
bu=int32(*_u8(a,uint32(d)+3))
Q=br<<24|(bs|bt<<16|bu<<8)
m:R=Q
F:bx= *_i32(a,uint32(b)+572)
if 2<=uint32(bx){goto G
}
x=R
aS=D
H:bI= *_i32(a,uint32(l0)+16)
X= *_i32(a,uint32(b)+592)
*_i32(a,uint32(bI+ay))=X
q=1
*_i32(a,uint32(b)+592)=X+q
bJ=255
*_u8(a,uint32(X))=uint8(bJ)
aT= *_i32(a,uint32(b)+592)
*_i32(a,uint32(b)+592)=aT+q
bK=int32(uint32(x)>>24)
*_u8(a,uint32(aT))=uint8(bK)
aU= *_i32(a,uint32(b)+592)
*_i32(a,uint32(b)+592)=aU+q
bL=int32(uint32(x)>>16)
*_u8(a,uint32(aU))=uint8(bL)
aV= *_i32(a,uint32(b)+592)
*_i32(a,uint32(b)+592)=aV+q
bM=int32(uint32(x)>>8)
*_u8(a,uint32(aV))=uint8(bM)
aW= *_i32(a,uint32(b)+592)
*_i32(a,uint32(b)+592)=aW+q
*_u8(a,uint32(aW))=uint8(x)
aX=O+q
if aX!=c{O=aX
D=aS
goto D
}
bN= *_i32(a,uint32(l)+12)
aY=bN
goto v
I:v=d+1
o= *_i32(a,uint32(l0)+8)
switch j-28{case 0:goto J
case 1:goto K
default:}
if uint32(j)<=246{g=j-139
goto b
}
aC=base.B2i32(uint32(o)<uint32(v))|base.B2i32(uint32(d+2)<=uint32(o))
if uint32(j)<=250{goto L
}
aE=0
if aC==aE{g=aE
goto b
}
bw=int32(*_u8(a,uint32(v)))
g=64148-(bw|j<<8)
b:if 32767<g{Q=2147483647
goto m
}
if g< -32767{goto M
}
aF=g<<16
N:Q=aF
goto m
E:if j!=30{goto I
}
bp= *_i32(a,uint32(l0)+8)
bq=Fn31085(m,d,bp,0,0)
a=m.M
R=bq
goto F
K:if uint32(d+5)<=uint32(o){goto n
}
if uint32(o)<uint32(v){goto n
}
g=0
goto b
J:if uint32(d+3)<=uint32(o){goto O
}
if!(uint32(o)<uint32(v)){g=0
goto b
}
O:az=int32(*_u16(a,uint32(d)+1))
aA=8
g=base.I32_extend16_s(az<<(uint(aA)%32)|int32(uint32(az)>>(uint(aA)%32)))
goto b
n:P= *_i32(a,uint32(d)+1)
aB=8
g=int32(uint32((P^base.I32_rotr(P,int32(16)))&-16711936)>>(uint(aB)%32))^base.I32_rotr(P,aB)
goto b
L:aD=0
if aC==aD{g=aD
goto b
}
bv=int32(*_u8(a,uint32(v)))
g=bv|j<<8-63124
goto b
M:aF= -2147483647
goto N
G:S=D<<2
T=bn+4
aG=R
U=0
P:by= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(by+S))
k=int32(*_u8(a,uint32(e)))
if k!=255{goto Q
}
bB=int32(*_u8(a,uint32(e)+1))
bC=int32(*_u8(a,uint32(e)+4))
bD=int32(*_u8(a,uint32(e)+2))
bE=int32(*_u8(a,uint32(e)+3))
W=bB<<24|(bC|bD<<16|bE<<8)
o:aO=W
R:bQ=int64(*_i32(a,uint32(T)))
aZ=bQ*base.I64_extend_i32_s(aO)
aP=aG+base.I32_wrap_i64(int64(uint64(aZ+aZ>>63+32768)>>16))
aQ=4
aR=U+1
bH= *_i32(a,uint32(b)+572)
if uint32(U+2)<uint32(bH){S=S+aQ
T=T+aQ
aG=aP
U=aR
goto P
}
x=aP
aS=aR+D
goto H
S:w=e+1
p= *_i32(a,uint32(l0)+8)
switch k-28{case 0:goto T
case 1:goto U
default:}
if uint32(k)<=246{h=k-139
goto c
}
aK=base.B2i32(uint32(p)<uint32(w))|base.B2i32(uint32(e+2)<=uint32(p))
if uint32(k)<=250{goto V
}
aM=0
if aK==aM{h=aM
goto c
}
bG=int32(*_u8(a,uint32(w)))
h=64148-(bG|k<<8)
c:if 32767<h{W=2147483647
goto o
}
if h< -32767{goto W
}
aN=h<<16
X:W=aN
goto o
Q:if k!=30{goto S
}
bz= *_i32(a,uint32(l0)+8)
bA=Fn31085(m,e,bz,0,0)
a=m.M
aO=bA
goto R
U:if uint32(e+5)<=uint32(p){goto p
}
if uint32(p)<uint32(w){goto p
}
h=0
goto c
T:if uint32(e+3)<=uint32(p){goto Y
}
if!(uint32(p)<uint32(w)){h=0
goto c
}
Y:aH=int32(*_u16(a,uint32(e)+1))
aI=8
h=base.I32_extend16_s(aH<<(uint(aI)%32)|int32(uint32(aH)>>(uint(aI)%32)))
goto c
p:V= *_i32(a,uint32(e)+1)
aJ=8
h=int32(uint32((V^base.I32_rotr(V,int32(16)))&-16711936)>>(uint(aJ)%32))^base.I32_rotr(V,aJ)
goto c
V:aL=0
if aK==aL{h=aL
goto c
}
bF=int32(*_u8(a,uint32(w)))
h=bF|k<<8-63124
goto c
W:aN= -2147483647
goto X
}
func Fn31288(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,X,Y,Z,b,l,aa,y,ab,o,s,z,ac,A,B,p int32
var ad,t,ae,C,af,u,ag,ah,D,E,i,ai,aj,ak,F,al int32
var G,H,I,g,am,an,J,ao,ap,v,aq,ar,K,as,at,au int32
var av,L,N,q,r,aw,ax,ay,O,az,P,c,Q,e,R,aA int32
var S,aB,aC,w,aD,T,U,aE,aF,aG,h,f,V,aH,x,W int32
var aI,aJ,aK,aL,n,j,k,aM,aN,aO int32
d=0
X=m.G0
Y=m.G4
if X-Y<65536{goto g
}
Z=m.G0
b=Z-16
m.G0=b
l= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+384)=l1
aa= *_i32(a,uint32(l0)+556)
y=m.T0[aa].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1851878757,l1,b+8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+12)=y
if y!=0{n=d
goto d
}
o= *_i32(a,uint32(l1)+8)
s=l0+360
z=Fn30831(m,l1,25741632,s)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+12)=z
if z!=0{n=d
goto d
}
A=o+6
B= *_i32(a,uint32(l0)+364)
p=A+B*12
ad= *_i32(a,uint32(b)+8)
t=ad+o
if uint32(t)<uint32(p){goto h
}
ae=int32(*_u16(a,uint32(s)))
if ae==1{goto i
}
L=B
N=p
j:q=0
r=Fn30786(m,l,20,q,L,q,b+12)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(b)+12)
if ax!=0{goto k
}
ay= *_i32(a,uint32(l0)+364)
O=Fn30819(m,l1,ay*12)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+12)=O
if O!=0{goto l
}
P= *_i32(a,uint32(l0)+364)
if P!=0{goto m
}
x=d
W=0
n:aI=Fn30786(m,l,20,W,x,r,b+12)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l0)+364)=x
*_i32(a,uint32(l0)+372)=aI
Fn30821(m,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(l0)+364)
*_u16(a,uint32(l0)+358)=uint16(aL)
n=0
d:j=0
k=n
c:Fn30730(m,l,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn30730(m,l,j)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+12)
m.G0=b+16
return aO
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h: *_i32(a,uint32(b)+12)=145
n=d
goto d
i:C=Fn30803(m,l1,p)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b)+12)=C
if C!=0{n=d
goto d
}
u=Fn30802(m,l1,b+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+376)=u
ah= *_i32(a,uint32(b)+12)
if ah!=0{j=0
k=d
goto c
}
D=12
E=0
i=Fn30786(m,l,D,E,u,E,b+D)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+12)
if aj!=0{j=i
k=d
goto c
}
ak= *_i32(a,uint32(l0)+376)
F=Fn30819(m,l1,ak<<2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+12)=F
if F!=0{j=i
k=d
goto c
}
G=2
H=p+u<<(uint(G)%32)+G
if i==0{goto e
}
I= *_i32(a,uint32(l0)+376)
if I==0{goto e
}
g=i
o:am=Fn30831(m,l1,25741692,g)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
J=g+4
ao= *_i32(a,uint32(J))
ap= *_i32(a,uint32(l0)+368)
v=ao+(ap+o)
*_i32(a,uint32(J))=v
*_i32(a,uint32(b)+12)=am
if uint32(H)<=uint32(v){goto p
}
q:ar=0
*_u16(a,uint32(g))=uint16(ar)
r: *_i32(a,uint32(g+8))=0
K=g+12
if uint32(K)<uint32(i+I*12){g=K
goto o
}
e: *_i32(a,uint32(l0)+380)=i
Fn30821(m,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn30803(m,l1,A)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(b)+12)=at
av= *_i32(a,uint32(l0)+364)
L=av
N=H
goto j
p:aq=int32(*_u16(a,uint32(g)))
if uint32(v+aq)<=uint32(t){goto r
}
goto q
k:j=q
k=r
goto c
l:j=q
k=r
goto c
m:c=r
Q=P
e=d
s:R=Fn30831(m,l1,25741664,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+12)=R
if R!=0{h=c
f=e
goto b
}
S=int32(*_u16(a,uint32(c)+8))
if S==0{h=c
f=e
goto b
}
aB= *_i32(a,uint32(c)+12)
aC= *_i32(a,uint32(l0)+368)
w=aB+(aC+o)
*_i32(a,uint32(c)+12)=w
if uint32(w)<uint32(N){h=c
f=e
goto b
}
if uint32(t)<uint32(w+S){h=c
f=e
goto b
}
aD=int32(*_u16(a,uint32(s)))
if aD!=1{goto f
}
T=int32(*_i16(a,uint32(c)+4))
if 0<=T{goto f
}
U=T&65535-32768
aE= *_i32(a,uint32(l0)+376)
if uint32(aE)<=uint32(U){h=c
f=e
goto b
}
aF= *_i32(a,uint32(l0)+380)
aG=int32(*_u16(a,uint32(aF+U*12)))
if aG==0{h=c
f=e
goto b
}
f: *_i32(a,uint32(c)+16)=0
h=c+20
f=e+1
b:V=Q-1
if V!=0{c=h
Q=V
e=f
goto s
}
aH= *_i32(a,uint32(l0)+364)
x=f
W=aH
goto n
}
func Fn31303(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,Z,aa,b,e,ab,ac,ad,t,ae,af,ag,ah,ai,aj,ak int32
var u,al,f,am,an,v,ao,w,ap,k,d,aq,ar,as,at,au int32
var av,x,y,z,A,B,aw,C,ax,ay,g,D,E,F,G,az int32
var h,H,I,J,K,l,aA,i,n,L,j,N,aB,o,aC,O int32
var aD,P,aE,Q,R,p,S,T,aF,q,aG,U,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,r,V,W,c,aU,aV,s int32
var X int64
Y=m.G0
Z=m.G4
if Y-Z<65536{goto j
}
aa=m.G0
b=aa-16
m.G0=b
X=0
*_i64(a,uint32(l0)+852)=X
*_i64(a,uint32(l0)+844)=X
e=l0+844
ab= *_i32(a,uint32(l0)+556)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1128418371,l1,b+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto k
}
t=1
ae= *_i32(a,uint32(l0)+556)
af=m.T0[ae].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1161972803,l1,b+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{f=t
goto c
}
ah= *_i32(a,uint32(l0)+556)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1651273571,l1,b+12)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{f=t
goto c
}
ak= *_i32(a,uint32(l0)+556)
u=m.T0[ak].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1935829368,l1,b+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if u!=0{c=u
goto b
}
f=3
c: *_i32(a,uint32(l0)+852)=f
am= *_i32(a,uint32(b)+12)
if uint32(am)<8{c=3
goto b
}
an= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(l0)+852)
switch v-1{case 0,1:goto l
case 2:goto m
default:U=v
}
n: *_i64(a,uint32(l0)+916)=0
switch U{case 0:goto o
default:case 3:goto p
}
aI= *_i32(a,uint32(l0)+556)
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1128416340,l1,b+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto d
}
aL= *_i32(a,uint32(l0)+556)
aM=m.T0[aL].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1161970772,l1,b+8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto d
}
aO= *_i32(a,uint32(l0)+556)
aP=m.T0[aO].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,1650745716,l1,b+8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto d
}
aR= *_i32(a,uint32(l0)+920)
V=aR
q:if V!=0{s=0
goto f
}
o:W=0
*_i32(a,uint32(l0)+856)=W
s=W
f:m.G0=b+16
return s
j:base.Wasm_trap_unreachable()
for{}
b:aU= *_i32(a,uint32(e))
if aU!=0{goto r
}
g: *_i64(a,uint32(l0)+848)=0
s=c
goto f
a:return 0
k:f=2
goto c
h:c=2
goto b
e: *_i32(a,uint32(l0)+856)=q
aG= *_i32(a,uint32(l0)+852)
U=aG
goto n
m:C=Fn30819(m,l1,8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if C!=0{c=C
goto b
}
ay= *_i32(a,uint32(l1)+36)
g= *_i32(a,uint32(l1)+32)
if uint32(g+1)<uint32(ay){goto s
}
F=0
G=g
t: *_i32(a,uint32(l1)+32)=G
az= *_i32(a,uint32(l1)+36)
h= *_i32(a,uint32(l1)+32)
if uint32(h+1)<uint32(az){goto u
}
J=0
K=h
v: *_i32(a,uint32(l1)+32)=K
l=J&65535
aA= *_i32(a,uint32(l1)+36)
i= *_i32(a,uint32(l1)+32)
if uint32(i+3)<uint32(aA){goto w
}
j=0
N=i
x: *_i32(a,uint32(l1)+32)=N
Fn30821(m,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if F&65535==0{goto h
}
o=3
if base.B2i32(l!=1)&base.B2i32(l!=o)!=0{c=o
goto b
}
if 65535<uint32(j){c=o
goto b
}
if l==3{goto y
}
z:O= *_i32(a,uint32(b)+12)
aD= *_i32(a,uint32(l1)+8)
P=Fn30803(m,l1,aD-8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if P!=0{c=P
goto b
}
Q=8
R=2
if uint32(O)<uint32(j<<(uint(R)%32)+Q){goto A
}
p=j
B:S=p<<2+8
*_i32(a,uint32(l0)+848)=S
T=Fn30818(m,l1,S,e)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if T!=0{c=T
goto b
}
q=p
goto e
l:ao= *_i32(a,uint32(b)+12)
w=Fn30818(m,l1,ao,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if w!=0{c=w
goto b
}
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+848)=k
d= *_i32(a,uint32(l0)+844)
aq=int32(*_u8(a,uint32(d)+4))
ar=int32(*_u8(a,uint32(d)+5))
as=int32(*_u8(a,uint32(d)+6))
at=int32(*_u8(a,uint32(d)+7))
au=int32(*_u8(a,uint32(d)+1))
av=int32(*_u8(a,uint32(d)))
if au<<16|av<<24|65536!=196608{goto C
}
D:z=ar<<16|aq<<24
if z!=0{c=3
goto b
}
A=8
B=as<<(uint(A)%32)|at
if uint32(B*48|A)<=uint32(k){goto E
}
aw=base.I32_div_u_s(k-8,int32(48))
q=aw
goto e
C:x=int32(*_u16(a,uint32(d)+2))
y=8
if(x<<(uint(y)%32)|int32(uint32(x)>>(uint(y)%32))|256)&65535!=768{goto h
}
goto D
E:q=B|z
goto e
s:D=int32(*_u16(a,uint32(g)))
E=8
F=D<<(uint(E)%32)|int32(uint32(D)>>(uint(E)%32))
G=g+2
goto t
u:H=int32(*_u16(a,uint32(h)))
I=8
J=H<<(uint(I)%32)|int32(uint32(H)>>(uint(I)%32))
K=h+2
goto v
w:n= *_i32(a,uint32(i))
L=8
j=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(L)%32))^base.I32_rotr(n,L)
N=i+4
goto x
y:aC= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aC|262144
goto z
A:p=int32(uint32(O-Q)>>(uint(R)%32))
goto B
i: *_i32(a,uint32(l0)+920)=r
V=r
goto q
p: *_i32(a,uint32(l0)+916)=an
aH= *_i32(a,uint32(b)+12)
r=aH
goto i
d:aS= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+916)=aS
aT= *_i32(a,uint32(b)+8)
r=aT
goto i
r:Fn30820(m,l1,e)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto g
goto g
}
func Fn31355(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,cN,b,cO,cP,cQ,cR,aN,cS,aO,aP,ac,cT,aQ,cU,cV int32
var aR,cW,cX,aS,cY,aT,K,cZ,c0,c1,c2,c3,ad,aU,aV,v int32
var c4,B,c5,ae,c6,c7,aW,aX,c,c8,aY,g,c9,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,da,L,db,a7,dc,a8,a9,C,ba,af,dd int32
var de,bb,bc,bd,k,w,N,df,dg,dh,be,bf,x,bg,bh,O int32
var l,di,bi,dj,ag,ah,bj,h,bk,P,dk,dl,dm,dn,bl,bm int32
var bn,D,bo,ai,do,p,d,Q,dp,bp,dq,aj,bq,q,ak,br int32
var bs,r,bt,bu,bv,dr,R,bw,ds,bx,dt,by,du,al,bz,bA int32
var bB,bC,bD,bE,S,bF,bG,dv,bH,bI,bJ,am,an,dw,bK,dx int32
var ao,ap,aq,bL,bM,E,T,bN,bO,dy,bP,dz,dA,ar,as,bQ int32
var at,dB,dC,dD,au,bR,y,dE,F,dF,av,dG,dH,bS,bT,e int32
var dI,bU,i,dJ,bV,bW,bX,bY,bZ,b0,b1,b2,dK,U,dL,b3 int32
var dM,b4,b5,G,b6,aw,dN,dO,b7,b8,b9,n,z,V,dP,dQ int32
var dR,ca,cb,A,cc,cd,W,o,dS,ce,dT,ax,ay,cf,j,cg int32
var X,dU,dV,dW,dX,ch,ci,cj,H,ck,az,dY,s,f,Y,dZ int32
var cl,d0,aA,cm,t,aB,cn,co,u,cp,cq,cr,d1,Z,cs,d2 int32
var ct,d3,cu,d4,aC,cv,cw,cx,cy,cz,cA,aa,cB,cC,d5,cD int32
var cE,cF,aD,aE,d6,cG,d7,aF,aG,aH,cH,cI,I,ab,cJ,cK int32
var d8,cL,d9,ea,aI,aJ,cM,aK,eb,ec,ed,ee,ef,eg,aL,eh int32
var ei,ej,ek,el,em,aM,en,eo,ep int32
var eq,er,es,et,eu,ev int64
J=0
cN=m.G0
b=cN-7680
m.G0=b
cO= *_i32(a,uint32(l1)+100)
base.MemoryFill(m,b+976|4,J,int32(2756))
*_i32(a,uint32(l0)+508)=J
*_i32(a,uint32(l0)+56)=J
*_i32(a,uint32(b)+976)=cO
cP= *_i32(a,uint32(l0))
cQ= *_i32(a,uint32(cP)+8)
cR= *_i32(a,uint32(cQ<<2)+uint32(_consts[157]))
aN= *_i32(a,uint32(cR)+16)
cS=int32(*_u8(a,uint32(aN)))
if cS==J{goto a
}
aO=aN
r:aP=aO-1
s:ac=aP+1
cT=int32(*_u8(a,uint32(ac)))
if cT==32{aP=ac
goto s
}
aQ=Fn31356(m,ac,l0,b+12,b+16)
a=m.M
cU=m.ExcPending
if cU!=0{goto b
}
cV= *_i32(a,uint32(b)+16)
if 1<uint32(cV){goto g
}
aR= *_i32(a,uint32(b)+12)
if aR==0{goto g
}
cW=Fn30727(m,l1,aR,1)
a=m.M
cX=m.ExcPending
if cX!=0{goto b
}
if cW!=0{goto a
}
aS= *_i32(a,uint32(l1)+84)
cY=int32(*_u16(a,uint32(aS)+110))
if cY==0{goto a
}
aT=b+16
K=0
base.MemoryFill(m,aT,K,int32(952))
*_i32(a,uint32(b)+36)=K
*_i64(a,uint32(b)+24)=281474976776192
*_i32(a,uint32(b)+44)=K
*_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+3724)=K
cZ= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+60)=cZ
*_i32(a,uint32(b)+3732)=aT
c0=Fn31362(m,b+976,aS+108)
a=m.M
c1=m.ExcPending
if c1!=0{goto b
}
if c0!=0{goto a
}
c2=Fn31374(m,b+976,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto b
}
if c2!=0{goto a
}
ad=0
aU=b+976
aV=b+1028
v= *_i32(a,uint32(aU)+60)
if v!=0{goto t
}
B=ad
u:c5= *_i32(a,uint32(aU)+2756)
ae= *_i32(a,uint32(c5)+44)
c6=base.I32_div_s(ae,int32(256))
if uint32(v)<uint32(B){goto v
}
w:bc= *_i32(a,uint32(b)+1028)
if bc!=0{goto x
}
bh=ad
y: *_i32(a,uint32(b)+8)=bh
O=b+8
l=l0+60
di= *_i32(a,uint32(b)+60)
bi=base.I32_div_u_s(di,int32(100))
dj= *_i32(a,uint32(O))
switch dj{case 0:at=1
goto h
case 1:goto z
default:}
ag= -1
ah=l
bj=1
A:h=ah
bk=ag
B:P=h+12
dk= *_i32(a,uint32(P))
dl= *_i32(a,uint32(h))
if dk<dl{goto C
}
D:bm=1
bn=bj+bm
D= *_i32(a,uint32(O))
if uint32(bn)<uint32(D){ag=ag-bm
ah=ah+12
bj=bn
goto A
}
if uint32(D)<2{goto E
}
bo=1
ai=D-bo
do= *_i32(a,uint32(l))
p=bo
d=0
Q=do
F:dp= *_i32(a,uint32(l+p*12))
bp=dp-Q
dq=base.B2i32(p==ai)
if p==ai{goto i
}
if bi<bp{goto i
}
ao=d
ap=p
aq=Q
j:bL=ap+1
if uint32(bL)<uint32(D){p=bL
d=ao
Q=aq
goto F
}
bM=1
E=l0+72
T=bM
bN=bM
bO=D
G:dy= *_i32(a,uint32(E))
if dy!=0{goto H
}
ar=T
as=bO
I:bQ=bN+1
if uint32(bQ)<uint32(as){E=E+12
T=ar
bN=bQ
bO=as
goto G
}
at=ar
h: *_i32(a,uint32(O))=at
z:dB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+56)=dB
dC=Fn31374(m,b+976,1)
a=m.M
dD=m.ExcPending
if dD!=0{goto b
}
if dC!=0{goto a
}
au=0
bR=b+2376
y= *_i32(a,uint32(b+2324)+60)
if y!=0{goto J
}
F=au
K:dF= *_i32(a,uint32(b+976)+2756)
av= *_i32(a,uint32(dF)+44)
dG=base.I32_div_s(av,int32(256))
if uint32(y)<uint32(F){goto L
}
M:b8= *_i32(a,uint32(b)+2376)
if b8!=0{goto N
}
cd=au
O: *_i32(a,uint32(b)+8)=cd
W=b+8
o=l0+512
dS= *_i32(a,uint32(b)+60)
ce=base.I32_div_u_s(dS,int32(100))
dT= *_i32(a,uint32(W))
switch dT{case 0:aK=1
goto k
case 1:goto P
default:}
ax= -1
ay=o
cf=1
Q:j=ay
cg=ax
R:X=j+12
dU= *_i32(a,uint32(X))
dV= *_i32(a,uint32(j))
if dU<dV{goto S
}
T:ci=1
cj=cf+ci
H= *_i32(a,uint32(W))
if uint32(cj)<uint32(H){ax=ax-ci
ay=ay+12
cf=cj
goto Q
}
if uint32(H)<2{goto U
}
ck=1
az=H-ck
dY= *_i32(a,uint32(o))
s=ck
f=0
Y=dY
V:dZ= *_i32(a,uint32(o+s*12))
cl=dZ-Y
d0=base.B2i32(s==az)
if s==az{goto l
}
if ce<cl{goto l
}
aF=f
aG=s
aH=Y
m:cH=aG+1
if uint32(cH)<uint32(H){s=cH
f=aF
Y=aH
goto V
}
cI=1
I=l0+524
ab=cI
cJ=cI
cK=H
W:d8= *_i32(a,uint32(I))
if d8!=0{goto X
}
aI=ab
aJ=cK
Y:cM=cJ+1
if uint32(cM)<uint32(aJ){I=I+12
ab=aI
cJ=cM
cK=aJ
goto W
}
aK=aI
k: *_i32(a,uint32(W))=aK
P:eb= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+508)=eb
a:ed= *_i32(a,uint32(l0)+56)
if ed!=0{goto Z
}
ef= *_i32(a,uint32(l0)+44)
eg=base.I32_div_s(ef*50,int32(2048))
aL=eg
aa:eh=0
*_u8(a,uint32(l0)+260)=uint8(eh)
*_i32(a,uint32(l0)+256)=aL
ei=base.I32_div_s(aL,int32(5))
*_i32(a,uint32(l0)+252)=ei
ej= *_i32(a,uint32(l0)+508)
if ej!=0{goto ab
}
el= *_i32(a,uint32(l0)+44)
em=base.I32_div_s(el*50,int32(2048))
aM=em
ac:en=0
*_u8(a,uint32(l0)+712)=uint8(en)
*_i32(a,uint32(l0)+708)=aM
eo=base.I32_div_s(aM,int32(5))
*_i32(a,uint32(l0)+704)=eo
Fn31377(m,b+976)
a=m.M
ep=m.ExcPending
if ep==0{m.G0=b+7680
return
}
b:return
g:ec=int32(*_u8(a,uint32(aQ)))
if ec!=0{aO=aQ
goto r
}
goto a
t:c4= *_i32(a,uint32(aV))
B=v+c4*44
goto u
v:c7=base.I32_div_s(ae*6000,int32(2048))
if uint32(ae+255)<511{goto ad
}
aW=c6
ae:aX= *_i32(a,uint32(aV)+24)
c=v
af:c8=int32(*_i8(a,uint32(c)+1))
if c8==aX{goto ag
}
ah:a9=c+44
if uint32(a9)<uint32(B){c=a9
goto af
}
C=v
ai:ba=C+20
af= *_i32(a,uint32(ba))
if af==0{goto n
}
dd= *_i32(a,uint32(af)+20)
if C==dd{goto n
}
*_i32(a,uint32(ba))=0
de= *_i32(a,uint32(af)+20)
*_i32(a,uint32(C+24))=de
n:bb=C+44
if uint32(bb)<uint32(B){C=bb
goto ai
}
goto w
ad:aW=1
goto ae
ag:aY=int32(*_i16(a,uint32(c)+2))
g=v
aj:c9=int32(*_i8(a,uint32(g+1)))
if aX!=0-c9{goto c
}
aZ=int32(*_i16(a,uint32(g+2)))
if aZ<=aY{goto c
}
a0=int32(*_i16(a,uint32(c)+8))
a1=int32(*_i16(a,uint32(g+8)))
if a0<a1{goto ak
}
a2=a1
al:a3=int32(*_i16(a,uint32(c)+6))
a4=int32(*_i16(a,uint32(g+6)))
if a4<a3{goto am
}
a5=a4
an:a6=a2-a5
if a6<aW{goto c
}
da=base.I32_div_s(c7,a6)
L=aZ-aY+da
db= *_i32(a,uint32(c)+28)
if L<db{goto ao
}
ap:a7=g+28
dc= *_i32(a,uint32(a7))
if dc<=L{goto c
}
*_i32(a,uint32(g+20))=c
*_i32(a,uint32(a7))=L
c:a8=g+44
if uint32(a8)<uint32(B){g=a8
goto aj
}
goto ah
ak:a2=a0
goto al
am:a5=a3
goto an
ao: *_i32(a,uint32(c)+20)=g
*_i32(a,uint32(c)+28)=L
goto ap
x:bd= *_i32(a,uint32(b)+1036)
k=ad
w=bd
aq:N= *_i32(a,uint32(w+20))
if N==0{x=k
goto d
}
if uint32(N)<=uint32(w){x=k
goto d
}
df= *_i32(a,uint32(N)+20)
if w!=df{x=k
goto d
}
if 15<uint32(k){x=k
goto d
}
dg=int32(*_i16(a,uint32(w+2)))
dh=int32(*_i16(a,uint32(N)+2))
be=dg-dh
bf=be>>31
*_i32(a,uint32(l0+60+k*12))=be^bf-bf
x=k+1
d:bg=w+44
if uint32(bg)<uint32(bd+bc*44){k=x
w=bg
goto aq
}
bh=x
goto y
C:eq= *_i64(a,uint32(h))
er= *_i64(a,uint32(P))
*_i64(a,uint32(h))=er
dm= *_i32(a,uint32(h)+8)
dn= *_i32(a,uint32(h+20))
*_i32(a,uint32(h)+8)=dn
*_i32(a,uint32(P)+8)=dm
*_i64(a,uint32(P))=eq
bl=bk+1
if bl!=0{h=h-12
bk=bl
goto B
}
goto D
E:at=1
goto h
i:aj=0
bq=dq&base.B2i32(bp<=bi)
q=p+bq
if uint32(q)<=uint32(d){am=aj
an=d
goto o
}
ak=p+bq-d
br=3
bs=ak&br
if uint32(br)<=uint32(ak-1){goto ar
}
bC=aj
bD=d
as:bE=12
S=l+bD*bE
bF=bC
bG=bs*bE
at:dv= *_i32(a,uint32(S))
*_i32(a,uint32(S))=0
bH=12
bI=bF+dv
bJ=bG-bH
if bJ!=0{S=S+bH
bF=bI
bG=bJ
goto at
}
am=bI
an=q
o:dw=base.I32_div_s(am,an)
*_i32(a,uint32(l+d*12))=dw
if uint32(ai)<=uint32(q){ao=d
ap=q
aq=Q
goto j
}
bK=q+1
dx= *_i32(a,uint32(l+bK*12))
ao=bK
ap=q
aq=dx
goto j
ar:r=l+d*12
bt=aj
bu=ak& -4
bv=d
au:dr= *_i32(a,uint32(r))
R=0
*_i32(a,uint32(r))=R
bw=r+12
ds= *_i32(a,uint32(bw))
*_i32(a,uint32(bw))=R
bx=r+24
dt= *_i32(a,uint32(bx))
*_i32(a,uint32(bx))=R
by=r+36
du= *_i32(a,uint32(by))
*_i32(a,uint32(by))=R
al=du+(dt+(ds+(bt+dr)))
bz=4
bA=bv+bz
bB=bu-bz
if bB!=0{r=r+48
bt=al
bu=bB
bv=bA
goto au
}
if bs==0{am=al
an=q
goto o
}
bC=al
bD=bA
goto as
H:bP=l+T*12
dz= *_i32(a,uint32(E)+8)
*_i32(a,uint32(bP)+8)=dz
es= *_i64(a,uint32(E))
*_i64(a,uint32(bP))=es
dA= *_i32(a,uint32(O))
ar=T+1
as=dA
goto I
J:dE= *_i32(a,uint32(bR))
F=y+dE*44
goto K
L:dH=base.I32_div_s(av*6000,int32(2048))
if uint32(av+255)<511{goto av
}
bS=dG
aw:bT= *_i32(a,uint32(bR)+24)
e=y
ax:dI=int32(*_i8(a,uint32(e)+1))
if dI==bT{goto ay
}
az:b5=e+44
if uint32(b5)<uint32(F){e=b5
goto ax
}
G=y
aA:b6=G+20
aw= *_i32(a,uint32(b6))
if aw==0{goto p
}
dN= *_i32(a,uint32(aw)+20)
if G==dN{goto p
}
*_i32(a,uint32(b6))=0
dO= *_i32(a,uint32(aw)+20)
*_i32(a,uint32(G+24))=dO
p:b7=G+44
if uint32(b7)<uint32(F){G=b7
goto aA
}
goto M
av:bS=1
goto aw
ay:bU=int32(*_i16(a,uint32(e)+2))
i=y
aB:dJ=int32(*_i8(a,uint32(i+1)))
if bT!=0-dJ{goto e
}
bV=int32(*_i16(a,uint32(i+2)))
if bV<=bU{goto e
}
bW=int32(*_i16(a,uint32(e)+8))
bX=int32(*_i16(a,uint32(i+8)))
if bW<bX{goto aC
}
bY=bX
aD:bZ=int32(*_i16(a,uint32(e)+6))
b0=int32(*_i16(a,uint32(i+6)))
if b0<bZ{goto aE
}
b1=b0
aF:b2=bY-b1
if b2<bS{goto e
}
dK=base.I32_div_s(dH,b2)
U=bV-bU+dK
dL= *_i32(a,uint32(e)+28)
if U<dL{goto aG
}
aH:b3=i+28
dM= *_i32(a,uint32(b3))
if dM<=U{goto e
}
*_i32(a,uint32(i+20))=e
*_i32(a,uint32(b3))=U
e:b4=i+44
if uint32(b4)<uint32(F){i=b4
goto aB
}
goto az
aC:bY=bW
goto aD
aE:b1=bZ
goto aF
aG: *_i32(a,uint32(e)+20)=i
*_i32(a,uint32(e)+28)=U
goto aH
N:b9= *_i32(a,uint32(b)+2384)
n=au
z=b9
aI:V= *_i32(a,uint32(z+20))
if V==0{A=n
goto f
}
if uint32(V)<=uint32(z){A=n
goto f
}
dP= *_i32(a,uint32(V)+20)
if z!=dP{A=n
goto f
}
if 15<uint32(n){A=n
goto f
}
dQ=int32(*_i16(a,uint32(z+2)))
dR=int32(*_i16(a,uint32(V)+2))
ca=dQ-dR
cb=ca>>31
*_i32(a,uint32(l0+512+n*12))=ca^cb-cb
A=n+1
f:cc=z+44
if uint32(cc)<uint32(b9+b8*44){n=A
z=cc
goto aI
}
cd=A
goto O
S:et= *_i64(a,uint32(j))
eu= *_i64(a,uint32(X))
*_i64(a,uint32(j))=eu
dW= *_i32(a,uint32(j)+8)
dX= *_i32(a,uint32(j+20))
*_i32(a,uint32(j)+8)=dX
*_i32(a,uint32(X)+8)=dW
*_i64(a,uint32(X))=et
ch=cg+1
if ch!=0{j=j-12
cg=ch
goto R
}
goto T
U:aK=1
goto k
l:aA=0
cm=d0&base.B2i32(cl<=ce)
t=s+cm
if uint32(t)<=uint32(f){aD=aA
aE=f
goto q
}
aB=s+cm-f
cn=3
co=aB&cn
if uint32(cn)<=uint32(aB-1){goto aJ
}
cy=aA
cz=f
aK:cA=12
aa=o+cz*cA
cB=cy
cC=co*cA
aL:d5= *_i32(a,uint32(aa))
*_i32(a,uint32(aa))=0
cD=12
cE=cB+d5
cF=cC-cD
if cF!=0{aa=aa+cD
cB=cE
cC=cF
goto aL
}
aD=cE
aE=t
q:d6=base.I32_div_s(aD,aE)
*_i32(a,uint32(o+f*12))=d6
if uint32(az)<=uint32(t){aF=f
aG=t
aH=Y
goto m
}
cG=t+1
d7= *_i32(a,uint32(o+cG*12))
aF=cG
aG=t
aH=d7
goto m
aJ:u=o+f*12
cp=aA
cq=aB& -4
cr=f
aM:d1= *_i32(a,uint32(u))
Z=0
*_i32(a,uint32(u))=Z
cs=u+12
d2= *_i32(a,uint32(cs))
*_i32(a,uint32(cs))=Z
ct=u+24
d3= *_i32(a,uint32(ct))
*_i32(a,uint32(ct))=Z
cu=u+36
d4= *_i32(a,uint32(cu))
*_i32(a,uint32(cu))=Z
aC=d4+(d3+(d2+(cp+d1)))
cv=4
cw=cr+cv
cx=cq-cv
if cx!=0{u=u+48
cp=aC
cq=cx
cr=cw
goto aM
}
if co==0{aD=aC
aE=t
goto q
}
cy=aC
cz=cw
goto aK
X:cL=o+ab*12
d9= *_i32(a,uint32(I)+8)
*_i32(a,uint32(cL)+8)=d9
ev= *_i64(a,uint32(I))
*_i64(a,uint32(cL))=ev
ea= *_i32(a,uint32(W))
aI=ab+1
aJ=ea
goto Y
Z:ee= *_i32(a,uint32(l0)+60)
aL=ee
goto aa
ab:ek= *_i32(a,uint32(l0)+512)
aM=ek
goto ac
}
func Fn32494(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var z,as,c,at,au,av,aw,ax,A,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,B,aI,aJ,aK,aL,aM,aN,p,C,aO,aP,D,E int32
var F,h,i,q,r,G,H,aQ,aR,I,aS,aT,J,K,aU,aV int32
var j,aW,aX,L,N,aY,aZ,a0,a1,a2,O,s,a3,d,a4,a5 int32
var a6,a7,k,l,t,P,a8,a9,Q,ba,bb,R,S,T,b,U int32
var V,W,bc,bd,be,bf,X,bg,bh,Y,bi,bj,bk,bl,bm,bn int32
var Z,bo,bp,bq,br,bs,e,aa,ab,ac,u,ad,ae,af,ag,ah int32
var v,ai,aj,w,x,bt,f,bu,bv,bw,bx,n,o,y,ak,by int32
var bz,al,bA,bB,am,an,ao,ap,aq,ar,bC,bD,bE,bF,g int32
var bG,bH int64
_,_,_,_,_=aB,aL,a1,bl,br
z=0
as=m.G0
c=as+ -64
m.G0=c
at= *_i32(a,uint32(l1))
au= *_i32(a,uint32(at)+16)
av=m.T0[au].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto g
}
aD= *_i32(a,uint32(l1))
aE= *_i32(a,uint32(aD)+12)
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto h
}
aN=m.G0
p=aN+ -64
m.G0=p
C= *_i32(a,uint32(l1)+36)
aO= *_i32(a,uint32(l1)+12)
aP= *_i32(a,uint32(l1)+8)
D=aO+aP
if D<C{goto i
}
E=D
j:F=E-1
if 0<=F{goto k
}
b=z
l:m.G0=p- -64
U= *_i32(a,uint32(l1)+40)
V= *_i32(a,uint32(l1)+8)
if U<V{goto m
}
W=V
n:if 0<=W{goto o
}
p:bd=int32(*_u8(a,uint32(l0)+28))
if bd&1==0{goto q
}
X=l3+b
bg=int32(*_u8(a,uint32(l0)+16))
if bg==1{goto r
}
bn= *_i32(a,uint32(l0)+88)
Z=Fn35514(m,c,bn+4)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=Fn32077(m,l2,X,Z,34,l4)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br=Fn35521(m,Z)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
e=bp+b
c:aa=0
ab= *_i32(a,uint32(l1)+40)
ac= *_i32(a,uint32(l1)+8)
if ab<ac{goto s
}
u=ac
t:if u<0{goto u
}
ao=aa
v:ap=ao+e
if ap!=0{g=ap
goto b
}
aq= *_i32(a,uint32(l0)+88)
ar= *_i32(a,uint32(aq)+1924)
if ar!= -1{goto w
}
bE=Fn32077(m,l2,l3,aq+260,32,l4)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
g=bE
b:m.G0=c- -64
return g
a:return 0
g:ax= *_i32(a,uint32(l0)+88)
A=Fn35514(m,c,ax+900)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn32077(m,l2,l3,A,32,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn35521(m,A)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
g=az
goto b
h:aH= *_i32(a,uint32(l0)+88)
B=Fn35514(m,c,aH+964)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn32077(m,l2,l3,B,32,l4)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn35521(m,B)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=aJ
goto b
i:E=C
goto j
k:h=l0+4
i=0
q=z
x:r=0
G=int32(*_i16(a,uint32(h)))
if 65533<uint32((G-1)&65535){j=r
goto d
}
H=i-G
if H<0{j=r
goto d
}
aQ=int32(*_i16(a,uint32(h)+2))
aR=base.I32_rem_s(H,aQ)
if aR!=0{j=r
goto d
}
I= *_i32(a,uint32(l1)+36)
aS= *_i32(a,uint32(l1)+12)
aT= *_i32(a,uint32(l1)+8)
J=aS+aT
if J<I{goto y
}
K=J
z:aU=int32(*_i16(a,uint32(h)))
aV=int32(*_i16(a,uint32(h)+4))
j=base.B2i32(aV<=K-1-aU+1)
d:if j!=0{goto A
}
O=q
B:s=0
a3= *_i32(a,uint32(l1)+8)
d=i-a3
a4=int32(*_u8(a,uint32(l1)+56))
if a4==1{goto C
}
if 15<uint32(d){k=s
goto e
}
bG= *_i64(a,uint32(l1)+48)
k=base.I32_wrap_i64(int64(uint64(bG)>>(uint(base.I64_extend_i32_u(d<<2))%64)))&15
e:l=base.I32_extend8_s(k)
D:t= *_i32(a,uint32(l0)+88)
P= *_i32(a,uint32(t)+1924)
if P!= -1{goto E
}
if uint32(l-10)<4294967287{goto F
}
Q=t+l<<6+1092
G:ba=Fn32077(m,l2,l3,Q,32,l4)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
R=ba
H:S=O+R
T=i+1
if F+1!=T{i=T
q=S
goto x
}
b=S
goto l
y:K=I
goto z
A:aW= *_i32(a,uint32(l0)+88)
aX=int32(*_u8(a,uint32(l0)+16))
if aX!=0{goto I
}
L=68
J:N=Fn35514(m,p,aW+L)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn32077(m,l2,l3,N,38,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn35521(m,N)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
O=q+aZ
goto B
I:L=1092
goto J
C:if d<0{k=s
goto e
}
a5= *_i32(a,uint32(l1)+12)
if a5<=d{k=s
goto e
}
a6= *_i32(a,uint32(l1)+48)
a7=int32(*_u8(a,uint32(a6+d)))
l=base.I32_extend8_s(a7)
goto D
E:a8=Fn32075(m,l2,l3,l+P,32,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
R=a8
goto H
F:Q=t+260
goto G
m:W=U
goto n
o:bc= *_i32(a,uint32(l0)+20)
if bc!=1{e=b
goto c
}
goto p
q:be=Fn32077(m,l2,l3+b,l0+24,39,l4)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
e=be+b
goto c
r:bh= *_i32(a,uint32(l0)+88)
Y=Fn35514(m,c,bh+644)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj=Fn32077(m,l2,X,Y,34,l4)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn35521(m,Y)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
e=bj+b
goto c
s:u=ab
goto t
u:ad=0
ae=1
af=ad-u
if af<=ae{goto K
}
ag=af
L:ah=0
v=aa
M:ai=v+(l3+e)
aj=1
w=ah-aj
x=0
bt= *_i32(a,uint32(l1)+8)
f=w-bt
bu=int32(*_u8(a,uint32(l1)+56))
if bu==aj{goto N
}
if 15<uint32(f){n=x
goto f
}
bH= *_i64(a,uint32(l1)+48)
n=base.I32_wrap_i64(int64(uint64(bH)>>(uint(base.I64_extend_i32_u(f<<2))%64)))&15
f:o=base.I32_extend8_s(n)
O:y= *_i32(a,uint32(l0)+88)
ak= *_i32(a,uint32(y)+1924)
if ak!= -1{goto P
}
if uint32(o-10)<4294967287{goto Q
}
al=y+o<<6+1092
R:bA=Fn32077(m,l2,ai,al,33,l4)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
am=bA
S:an=v+am
if w!=ad-ag{ah=w
v=an
goto M
}
ao=an
goto v
K:ag=ae
goto L
N:if f<0{n=x
goto f
}
bv= *_i32(a,uint32(l1)+12)
if bv<=f{n=x
goto f
}
bw= *_i32(a,uint32(l1)+48)
bx=int32(*_u8(a,uint32(bw+f)))
o=base.I32_extend8_s(bx)
goto O
P:by=Fn32075(m,l2,ai,o+ak,33,l4)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
am=by
goto S
Q:al=y+260
goto R
w:bC=Fn32075(m,l2,l3,ar,32,l4)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
g=bC
goto b
}
func Fn34165(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aq,ar,as,o,at,au,E,t,d,i,h,F,G,av,aw,e int32
var ax,H,R,ay,S,az,I,aA,aB,T,U,J,aC,u,v,w int32
var V,x,j,aD,aE,f,aF,K,W,aG,X,aH,L,aI,aJ,Y int32
var Z,N,aK,y,k,z,aa,c,g,ab,aL,b,aM,aN,aO,ac int32
var aP,aQ,A,B,aR,aS,ad,C,O,aT,l,aU,aV,aW,aX,ae int32
var af,aY,ag,ah,aZ,a0,p,a1,a2,a3,a4,a5,a6,a7,D,a8 int32
var a9,ai,ba,aj,ak,bb,bc,q,bd,al,be,bf,bg,r,bh,bi int32
var am,bj,bk,bl,bm,bn,bo,bp,bq,s,br,bs,bt,bu,n,an int32
var P,bv,bw,bx,by,Q,ao,ap int32
_,_,_,_,_=aZ,a6,bb,br,bt
aq=m.G0
ar=m.G4
if aq-ar<65536{goto q
}
as=m.G0
o=as-16
m.G0=o
at= *_i32(a,uint32(l2)+4)
au= *_i32(a,uint32(l2)+12)
E= *_i32(a,uint32(l2)+8)
t= *_i32(a,uint32(l2))
d=t
i=at
h=au
c: *_i32(a,uint32(o)+12)=0
if d==i{goto r
}
if d<=t{w=d
goto j
}
F=d
s:G=F-1
av= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(av)+40)
e=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,l1,G)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
H=o+12
R= -1
if H==0{u=R
goto d
}
ay= *_i32(a,uint32(H))
if 0<ay{u=R
goto d
}
if 1114112<=uint32(e){goto t
}
if uint32(e)<=55295{I=int32(uint32(e)>>4)&268435454+26129888
goto k
}
if uint32(e)<56320{goto u
}
S=0
v:if uint32(e)<=65535{I=int32(uint32(e)>>4)&268435454+S+26129888
goto k
}
az=int32(*_u16(a,uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[158])))
I=int32(uint32(e)>>4)&126+az<<1+26129888
k:aA=int32(*_u16(a,uint32(I)))
aB=int32(*_u16(a,uint32(aA<<3+e&31<<1)+uint32(_consts[159])))
T= *_i32(a,uint32(aB<<2)+uint32(_consts[160]))
U=T&1023
J=T&4095
if uint32(J)<1024{u=U
goto d
}
if uint32(J)<2048{goto w
}
if uint32(J)<3072{goto x
}
aC=int32(*_u16(a,uint32(U<<1)+uint32(_consts[161])))
u=aC
d:v=u
e:if 1<uint32(v){w=F
goto j
}
if t<G{F=G
goto s
}
w=t
j:V= -1
if i<=d{c=d
g=V
goto l
}
x=d
j=V
y:aD= *_i32(a,uint32(l1))
aE= *_i32(a,uint32(aD)+40)
f=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,l1,x)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
K=o+12
W= -1
if K==0{y=W
goto f
}
aG= *_i32(a,uint32(K))
if 0<aG{y=W
goto f
}
if 1114112<=uint32(f){goto z
}
if uint32(f)<=55295{L=int32(uint32(f)>>4)&268435454+26129888
goto m
}
if uint32(f)<56320{goto A
}
X=0
B:if uint32(f)<=65535{L=int32(uint32(f)>>4)&268435454+X+26129888
goto m
}
aH=int32(*_u16(a,uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[158])))
L=int32(uint32(f)>>4)&126+aH<<1+26129888
m:aI=int32(*_u16(a,uint32(L)))
aJ=int32(*_u16(a,uint32(aI<<3+f&31<<1)+uint32(_consts[159])))
Y= *_i32(a,uint32(aJ<<2)+uint32(_consts[160]))
Z=Y&1023
N=Y&4095
if uint32(N)<1024{y=Z
goto f
}
if uint32(N)<2048{goto C
}
if uint32(N)<3072{goto D
}
aK=int32(*_u16(a,uint32(Z<<1)+uint32(_consts[161])))
y=aK
f:k=y
g:if uint32(k)<2{z=j
goto n
}
if j== -1{goto E
}
if k!=j{c=x
g=j
goto l
}
z=j
n:aa=x+1
if i!=aa{x=aa
j=z
goto y
}
c=i
g=z
l:if c<=E{d=c
goto c
}
ab=0
aL=m.G0
b=aL-144
m.G0=b
if g== -1{n=ab
goto h
}
aM= *_i32(a,uint32(l0)+144)
if g==aM{n=ab
goto h
}
Fn35368(m,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l0)+76)
ac=Fn35250(m,aO,g)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *(*int32)(unsafe.Add(a,_consts[162]))
Fn37808(m,aQ)
a=m.M
if ac!=0{n=ac
goto h
}
A=0
*_i32(a,uint32(b)+136)=A
if 212<uint32(g){C=A
goto i
}
B= *_i32(a,uint32(g<<2)+uint32(_consts[163]))
if B==0{C=A
goto i
}
aR=int32(*_i8(a,uint32(B)+uint32(_consts[164])))
if aR<=0{C=A
goto i
}
aS=int32(*_u8(a,uint32(B)+uint32(_consts[165])))
if aS!=0{goto F
}
ad=0
G:C=ad
i:O=Fn35512(m,b+72,C,-1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
l=Fn35514(m,b+8,O)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=45
*_u16(a,uint32(b)+142)=uint16(aV)
aW=Fn35502(m,l,b+142,0,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
ae=l0+80
af=0
aY= *_i32(a,uint32(l0)+88)
ag=int32(*_i16(a,uint32(l0)+84))
if ag<af{goto H
}
ah=ag>>5
I:aZ=Fn35560(m,aW,ae,af,ah)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
p=Fn34180(m,l,b+136)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if p!=0{goto J
}
K:if p!=0{goto L
}
M:a6=Fn35527(m,l,O)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
D=0
a8=Fn35502(m,l,25894288,D,-1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ai=0
ba= *_i32(a,uint32(l0)+88)
aj=int32(*_i16(a,uint32(l0)+84))
if aj<ai{goto N
}
ak=aj>>5
O:bb=Fn35560(m,a8,ae,ai,ak)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(b)+4)=25894288
q=Fn34180(m,l,b+136)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
al= *_i32(a,uint32(b)+136)
if q==0{goto o
}
if al<=0{goto o
}
be= *_i32(a,uint32(q))
bf= *_i32(a,uint32(be)+4)
m.T0[bf].(func(*base.Module,int32))(m,q)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
s=D
b:br=Fn35521(m,l)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=Fn35521(m,O)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
n=s
h:m.G0=b+144
if n==0{goto P
}
if w<E{goto Q
}
an=w
R: *_i32(a,uint32(l2)+8)=an
if h<c{goto S
}
P=c
T: *_i32(a,uint32(l2)+12)=P
bv= *_i32(a,uint32(n))
bw= *_i32(a,uint32(bv)+44)
m.T0[bw].(func(*base.Module,int32,int32,int32,int32))(m,n,l1,l2,base.B2i32(l3!=0)&base.B2i32(h<=c))
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(l2)+12)
Q=by-P
ao=Q+h
if c<h{d=c+Q
i=Q+i
h=ao
goto c
}
ap=ao
U: *_i32(a,uint32(l2)+12)=ap
m.G0=o+16
return
q:base.Wasm_trap_unreachable()
for{}
r:ap=h
goto U
a:return
t: *_i32(a,uint32(H))=1
v= -1
goto e
u:S=640
goto v
w:v=0
goto e
x:v=1
goto e
z: *_i32(a,uint32(K))=1
k= -1
goto g
A:X=640
goto B
C:k=0
goto g
D:k=1
goto g
E:z=k
goto n
F:ad=B+25958449
goto G
H:ah=aY
goto I
p:Fn35368(m,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(l0)+76)
am=Fn35250(m,bi,g)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if am==0{goto V
}
bn= *(*int32)(unsafe.Add(a,_consts[162]))
Fn37808(m,bn)
a=m.M
bo= *_i32(a,uint32(r))
bp= *_i32(a,uint32(bo)+4)
m.T0[bp].(func(*base.Module,int32))(m,r)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
s=am
goto b
J:a2= *_i32(a,uint32(b)+136)
if a2<=0{r=p
goto p
}
goto K
L:a3= *_i32(a,uint32(p))
a4= *_i32(a,uint32(a3)+4)
m.T0[a4].(func(*base.Module,int32))(m,p)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto M
N:ak=ba
goto O
o:if q==0{s=D
goto b
}
if 0<al{s=D
goto b
}
r=q
goto p
V:bk= *_i32(a,uint32(l0)+76)
Fn35255(m,bk,g,r,b+136)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *(*int32)(unsafe.Add(a,_consts[162]))
Fn37808(m,bm)
a=m.M
s=r
goto b
P: *_i32(a,uint32(l2)+8)=c
d=c
goto c
Q:an=E
goto R
S:P=h
goto T
}
func Fn34828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,ae,b,af,C,u,ag,e,ah,ai,c,aj,ak,D,al,E int32
var F,am,an,f,g,i,h,o,G,d,H,p,I,v,J,ao int32
var K,L,ap,N,w,aq,O,ar,P,x,y,z,A,Q,R,S int32
var q,T,as,at,U,j,k,l,au,av,aw,ax,ay,V,W,X int32
var Y,Z,B,aa,n,r,az,ab,ac,aA,s,ad,aB int32
_,_,_,_=am,as,av,ax
t=0
ae=m.G0
b=ae-16
m.G0=b
af= *_i32(a,uint32(l4))
if t<af{goto c
}
C=int32(*_u16(a,uint32(l1)+4))
u=base.I32_extend16_s(C)
if C&17!=0{e=0
goto e
}
if u&2!=0{e=l1+6
goto e
}
ag= *_i32(a,uint32(l1)+16)
e=ag
e:ah= *_i32(a,uint32(l1)+8)
ai=0
*_u16(a,uint32(b)+8)=uint16(ai)
c=l0+4
aj=int32(*_u8(a,uint32(c)+4))
if aj&1!=0{goto l
}
m:D=0
al= *_i32(a,uint32(l0)+12)
E=int32(*_i16(a,uint32(l0)+8))
if E<D{goto n
}
F=E>>5
o:am=Fn35518(m,c,D,F,b+8,0,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if u<0{goto p
}
f=u>>5
q:if f<=0{goto r
}
g=0
i=t
h=t
o= -1
s:G=1
d=g+G
H=g<<(uint(G)%32)
p=int32(*_u16(a,uint32(e+H)))
if p==39{goto t
}
if i&255!=0{j=d
k=p
l=i
goto b
}
if p!=123{j=d
k=p
l=i
goto b
}
if 0<h{goto u
}
N=h
v:w=g+2
if f<=w{goto f
}
aq=int32(*_u16(a,uint32(e+d<<1)))
O=aq-48
if 9<uint32(O&65535){goto f
}
ar=int32(*_u16(a,uint32(e+w<<1)))
if ar==125{S=g
q=O
goto w
}
f:if f<=d{goto g
}
P=int32(*_u16(a,uint32(e+d<<1)))
if 8<uint32((P-49)&65535){goto g
}
if w==f{goto d
}
x=H+(e+4)
y=g
z=P-48
x:A=int32(*_u16(a,uint32(x)))
if uint32((A-48)&65535)<=9{goto y
}
if A!=125{goto d
}
S=y
q=z
w: *_u16(a,uint32(b)+10)=uint16(q)
T=0
as=Fn35502(m,c,b+10,T,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if o<q{goto z
}
U=o
A:B=S+3
aa=T
n=N
r=U
B:if B<f{g=B
i=aa
h=n
o=r
goto s
}
if n<=0{s=r
goto h
}
az= *_i32(a,uint32(l0)+12)
ab=int32(*_i16(a,uint32(l0)+8))
if ab<0{goto C
}
ac=ab>>5
D:Fn35556(m,c,n^-1+ac,(n+256)&65535)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
s=r
h:if s<l3{goto E
}
i: *_i32(a,uint32(l4))=1
c:m.G0=b+16
return
l:ak=2
*_u16(a,uint32(c)+4)=uint16(ak)
goto m
n:F=al
goto o
a:return
d: *_i32(a,uint32(l4))=1
goto c
F:Fn35556(m,c,0,ad)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
g: *_i32(a,uint32(l4))=1
goto c
p:f=ah
goto q
r:s= -1
goto h
j:B=X
aa=Y
n=Z
r=o
goto B
b:if h==0{goto G
}
H: *_u16(a,uint32(b)+14)=uint16(k)
ax=Fn35502(m,c,b+14,0,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
V=h+1
if V!=65279{goto I
}
W=0
J:X=j
Y=l
Z=W
goto j
K:j=g+2
k=v
l=1
goto b
t:if f<=d{v=39
goto k
}
I=int32(*_u16(a,uint32(e+d<<1)))
if I!=39{v=I
goto k
}
j=g+2
k=39
l=i
goto b
k:J=0
if i&255!=0{X=d
Y=J
Z=h
goto j
}
switch v-123{case 0,2:goto K
default:j=d
k=39
l=J
goto b
}
u:ao= *_i32(a,uint32(l0)+12)
K=int32(*_i16(a,uint32(l0)+8))
if K<0{goto L
}
L=K>>5
M:Fn35556(m,c,h^-1+L,(h+256)&65535)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
N=0
goto v
L:L=ao
goto M
y:Q=z*10+A-48
if 255<uint32(Q){goto d
}
R=y+1
if R!=f-2{x=x+2
y=R
z=Q
goto x
}
goto d
z:U=q
goto A
G:au=65535
*_u16(a,uint32(b)+12)=uint16(au)
av=Fn35502(m,c,b+12,0,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto H
I:W=V
goto J
C:ac=az
goto D
E:ad=s+1
if l2<=ad{goto F
}
goto i
goto i
}
func Fn35060(m*base.Module,l0 int32)int32{a:=m.M
var ag,ah,ai,aj,ak,v,c,al,am,i,j,an,b,k,w,x int32
var ao,d,l,g,n,y,z,A,B,C,D,h,E,ap,F,o int32
var G,H,I,J,e,K,p,aq,L,ar,as,at,q,N,O,P int32
var Q,r,R,S,au,T,U,V,W,f,X,Y,Z,aa,ab,s int32
var t,ac,ad,ae,af,u,av,aw,ax,ay int32
ag= *_i32(a,uint32(l0))
if 0<ag{goto c
}
ah= *(*int32)(unsafe.Add(a,_consts[166]))
if ah==2{goto e
}
ai=Fn35370(m,28251152)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto e
}
Fn34999(m,22,22716)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
v=0
c=Fn35224(m,v,26228668,26228672,22717,v,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0))
if 0<am{goto f
}
i=0
if c==i{b=i
goto g
}
j= *_i32(a,uint32(c)+4)
if j==0{b=i
goto g
}
an=Fn35210(m,j)
a=m.M
b=an+j
g:k= -1
if c==0{d=k
goto d
}
w= *_i32(a,uint32(c)+4)
if w==0{d=k
goto d
}
x= *_i32(a,uint32(c)+24)
if x<0{d=k
goto d
}
ao=Fn35210(m,w)
a=m.M
d=x-ao
d:if d<5{goto b
}
l= *_i32(a,uint32(b))
if uint32(l)<8{goto b
}
g=l+1
n=g<<2
if d<=n{goto b
}
y= *_i32(a,uint32(b)+4)
*(*int32)(unsafe.Add(a,_consts[168]))=y
z= *_i32(a,uint32(b)+8)
*(*int32)(unsafe.Add(a,_consts[169]))=z
A= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[170]))=A
B= *_i32(a,uint32(b)+16)
*(*int32)(unsafe.Add(a,_consts[171]))=B
C= *_i32(a,uint32(b)+20)
*(*int32)(unsafe.Add(a,_consts[172]))=C
D= *_i32(a,uint32(b)+24)
*(*int32)(unsafe.Add(a,_consts[173]))=D
h= *_i32(a,uint32(b)+28)
*(*int32)(unsafe.Add(a,_consts[174]))=h
*(*int32)(unsafe.Add(a,_consts[175]))=c
E= *_i32(a,uint32(b)+32)
*(*int32)(unsafe.Add(a,_consts[176]))=E
if l!=8{goto h
}
i:F=2
if uint32(g)<=uint32(F){goto j
}
o=g
k:G=1
H=o-G
I=3
J=H&I
if uint32(o-2)<uint32(I){P=n
Q=G
goto l
}
e=b+16
K=n
p=0
m:aq= *_i32(a,uint32(e))
L=4
ar= *_i32(a,uint32(e-L))
as= *_i32(a,uint32(e-12))
at= *_i32(a,uint32(e-8))
q=(aq+(ar+(as+at)))<<1+K
N=p+L
if H&-4!=N{e=e+16
K=q
p=N
goto m
}
if J==0{W=q
goto n
}
P=q
Q=p+5
l:r=Q<<2+b
R=P
S=J
o:au= *_i32(a,uint32(r))
T=1
U=au<<(uint(T)%32)+R
V=S-T
if V!=0{r=r+4
R=U
S=V
goto o
}
W=U
n:if d<W{goto b
}
*(*int32)(unsafe.Add(a,_consts[177]))=b+g<<2
f=1
X=y+g<<(uint(f)%32)
*(*int32)(unsafe.Add(a,_consts[178]))=b+X<<(uint(f)%32)
Y=X+z
*(*int32)(unsafe.Add(a,_consts[179]))=b+Y<<(uint(f)%32)
Z=Y+A
*(*int32)(unsafe.Add(a,_consts[180]))=b+Z<<(uint(f)%32)
aa=Z+B
*(*int32)(unsafe.Add(a,_consts[181]))=b+aa<<(uint(f)%32)
ab=aa+C
*(*int32)(unsafe.Add(a,_consts[182]))=b+ab<<(uint(f)%32)
s=ab+D
if h!=0{goto p
}
q: *(*int32)(unsafe.Add(a,_consts[183]))=26228682
ad=1
*(*int32)(unsafe.Add(a,_consts[184]))=b+s<<(uint(ad)%32)+h<<(uint(ad)%32)
af=0
r:u=1
*(*int32)(unsafe.Add(a,_consts[185]))=b+s<<(uint(u)%32)+h<<(uint(u)%32)+af<<(uint(u)%32)
f:aw= *_i32(a,uint32(l0))
*(*int32)(unsafe.Add(a,_consts[167]))=aw
Fn35371(m,28251152)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c:ay= *_i32(a,uint32(l0))
return base.B2i32(ay<=0)
b: *_i32(a,uint32(l0))=3
Fn35230(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto f
e:O= *(*int32)(unsafe.Add(a,_consts[167]))
if O<=0{goto c
}
*_i32(a,uint32(l0))=O
goto c
a:return 0
h:ap= *_i32(a,uint32(b)+36)
*(*int32)(unsafe.Add(a,_consts[186]))=ap
goto i
j:o=F
goto k
s: *(*int32)(unsafe.Add(a,_consts[183]))=t
*(*int32)(unsafe.Add(a,_consts[184]))=t+h<<1
if ac&65535!=0{goto t
}
ae=0
u:af=ae
goto r
p:t=b+s<<1
ac=int32(*_u16(a,uint32(t)))
if uint32(ac)<2{goto s
}
goto q
t:ae=E
goto u
}
func Fn35125(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,x,H,ap,W,X,b,Y,Z,I,aq,ar,aa,ab,ac,ad int32
var J,p,c,q,K,r,d,s,e,L,g,t,y,u,v,N int32
var k,O,l,h,z,P,A,Q,ae,as,at,R,af,S,w,B int32
var C,au,D,av,ag,ah,aw,T,U,i,f,n,E,j,ai,aj int32
var ak,al,am,an,ao,F,G,V,ax int32
o=0
x= *_i32(a,uint32(l0)+20)
H= *_i32(a,uint32(l0)+12)
ap= *_i32(a,uint32(l0)+24)
W= *_i32(a,uint32(l0)+16)
X= *_i32(a,uint32(l0)+8)
b= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(b)+24)
Z=int32(*_i8(a,uint32(b)+36))
if Z<=o{goto d
}
if uint32(x)<=uint32(W){goto d
}
I=0
*_u8(a,uint32(b)+36)=uint8(I)
aq= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=I
ar= *_i32(a,uint32(b)+48)
aa=o
ab=ar
ac=aq
ad=I
k:p=ad
q=W
r=aa
s=ap
L=ab
t=o
u=ac
N=X
O=Z
J=p
c=q
K=r
d=s
e=L
g=t
y=u
v=N
k=O
e:if J==0{goto l
}
i=c
f=K
n=d
E=g
m:if uint32(H)<=uint32(f){F=i
G=f
V=n
goto b
}
if uint32(x)<=uint32(i){F=i
G=f
V=n
goto b
}
j=int32(*_i8(a,uint32(f)))
if 0<=j{goto n
}
aj=255
*_u8(a,uint32(b)+37)=uint8(j)
ak=1
if uint32((j+62)&aj)<=50{goto o
}
am=0
p:p=0
q=i
r=f
s=n
L=am
t=E
u=j&aj
N=f+ak
O=ak
J=p
c=q
K=r
d=s
e=L
g=t
y=u
v=N
k=O
goto e
d:aa=X
ab=o
ac=o
ad=1
goto k
b:if uint32(H)<=uint32(G){goto c
}
if uint32(F)<uint32(x){goto c
}
ax= *_i32(a,uint32(l1))
if 0<ax{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+24)=V
*_i32(a,uint32(l0)+8)=G
*_i32(a,uint32(l0)+16)=F
return
f: *_u8(a,uint32(b)+36)=uint8(ao)
F=c
G=an
V=d
goto b
q: *_i32(a,uint32(b)+48)=e
*_i32(a,uint32(b)+44)=h
an=P
ao=z
goto f
r: *_i32(a,uint32(l1))=12
an=C
ao=w
goto f
g:goto r
l:if e<=k{goto s
}
l=0
h=y
t:z=l+k
P=l+v
if uint32(H)<=uint32(P){goto q
}
A=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(l+(b+k+37)))=uint8(A)
Q=base.I32_extend8_s(A)
ae=0
if base.B2i32(base.B2i32(uint32(e)<3)==ae)&base.B2i32(uint32(z)<2)==ae{R=base.B2i32(Q< -64)
goto h
}
if e==3{goto u
}
at=int32(*_u8(a,uint32(int32(uint32(A)>>4))+uint32(_consts[187])))
R=at&(int32(1)<<(uint(h&7)%32))
h:if R==0{goto v
}
w:af=h<<6+A
S=l+1
if k-e+S!=0{l=S
h=af
goto t
}
w=e
B=af
C=S+v
i:if e!=w{goto g
}
if base.B2i32(Y==26239276)&base.B2i32(3<w)!=0{goto g
}
au= *_i32(a,uint32(e<<2)+uint32(_consts[188]))
D=B-au
if uint32(D)<=65535{goto x
}
*_i32(a,uint32(d))=g
av=int32(uint32(D)>>10)-10304
*_u16(a,uint32(c))=uint16(av)
ag=D&1023| -9216
ah=c+2
if uint32(ah)<uint32(x){goto y
}
aw=1
*_u8(a,uint32(b)+65)=uint8(aw)
*_u16(a,uint32(b)+116)=uint16(ag)
*_i32(a,uint32(l1))=15
T=d+4
U=ah
j:p=1
q=U
r=C
s=T
t=e+g
u=B
J=p
c=q
K=r
d=s
g=t
y=u
goto e
s:w=k
B=y
C=v
goto i
a:w=z
B=h
C=l+v
goto i
u:as=int32(*_u8(a,uint32(h&15)+uint32(_consts[189])))
R=as&(int32(1)<<(uint(int32(uint32(Q&224)>>5))%32))
goto h
v:if Y!=26239276{goto a
}
if z-1!=0{goto a
}
if h!=237{goto a
}
if-65<Q{goto a
}
goto w
x: *_i32(a,uint32(d))=g
*_u16(a,uint32(c))=uint16(D)
T=d+4
U=c+2
goto j
y: *_i32(a,uint32(d)+4)=g
*_u16(a,uint32(c)+2)=uint16(ag)
T=d+8
U=c+4
goto j
n:ai=1
*_i32(a,uint32(n))=E
*_u16(a,uint32(i))=uint16(j)
i=i+2
f=f+ai
n=n+4
E=E+ai
goto m
o:if 4294967279<uint32(j){goto z
}
al=2
A:am=base.B2i32(4294967263<uint32(j))+al
goto p
z:al=3
goto A
}
func Fn35437(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var N,b,q,r,O,s,P,t,Q,R,S,T,u,v,U,w int32
var g,x,j,k,y,z,A,V,W,X,Y,Z,aa,B,ab,l int32
var ac,C,n,c,o,p,D,d,h,e,f,i,ad,ae,E,F int32
var af,ag,G,ah,ai,H,aj,I,J,K,ak,L,al int32
N=m.G0
b=N-16
m.G0=b
q= *_i32(a,uint32(l0)+24)
r= *_i32(a,uint32(l0)+48)
if q|r!=0{goto e
}
O= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(O))=1114112
*_i32(a,uint32(l0)+16)=1
s= *_i32(a,uint32(l0)+36)
if s!=0{goto f
}
g:t= *_i32(a,uint32(l0)+44)
if t!=0{goto h
}
i:R=0
*_u8(a,uint32(l0)+20)=uint8(R)
S= *_i32(a,uint32(l0)+48)
T= *_i32(a,uint32(l0)+24)
u=S
v=T
j:if v|u!=0{goto c
}
U=int32(*_u8(a,uint32(l0)+20))
if U&1!=0{goto c
}
w=0
if w<l2{goto k
}
g=w
l:x=0
if x<l1{goto m
}
j=x
n:if 1114111<=j{goto o
}
k=j
p:if uint32(k)<=uint32(g){goto q
}
r:L= *_i32(a,uint32(l0)+36)
if L==0{goto c
}
Fn34280(m,L)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
c:m.G0=b+16
return l0
e:u=r
v=q
goto j
f:Fn34280(m,s)
a=m.M
P=m.ExcPending
if P==0{*_i64(a,uint32(l0)+36)=0
goto g
}
a:return 0
h:Fn35875(m,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto i
k:g=l2
goto l
m:j=l1
goto n
o:k=1114111
goto p
q: *_i32(a,uint32(b)+12)=1114112
*_i32(a,uint32(b)+4)=k
y=1114111
if uint32(y)<=uint32(g){goto s
}
z=g
t: *_i32(a,uint32(b)+8)=z+1
A=b+4
V= *_i32(a,uint32(l0)+24)
W= *_i32(a,uint32(l0)+48)
if V|W!=0{goto b
}
X=int32(*_u8(a,uint32(l0)+20))
if X&1!=0{goto b
}
Y= *_i32(a,uint32(l0)+16)
Z=Fn35439(m,l0,Y+2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto b
}
B=1
ab= *_i32(a,uint32(A))
l= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(l))
C=ab
n=B
c=ac
o=0
p=B
u:D=2
d=C
h=n
e=o
f=o<<(uint(D)%32)
i=A+n<<(uint(D)%32)
v:if c<d{goto w
}
if d<c{goto x
}
if c!=1114112{goto y
}
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(G+f))=1114112
*_i32(a,uint32(l0)+28)=l
*_i32(a,uint32(l0)+8)=G
*_i32(a,uint32(l0)+16)=e+1
ah= *_i32(a,uint32(l0)+32)
ai= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+32)=ai
*_i32(a,uint32(l0)+12)=ah
H= *_i32(a,uint32(l0)+36)
if H==0{goto b
}
Fn34280(m,H)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i64(a,uint32(l0)+36)=0
b:goto r
s:z=y
goto t
d:ak= *_i32(a,uint32(l+p<<2))
C=I
n=J
c=ak
o=K
p=p+1
goto u
w:ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(ad+f))=c
I=d
J=h
K=e+1
goto d
x:ae= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(ae+f))=d
E=4
F=1
af= *_i32(a,uint32(i))
d=af
h=h+F
e=e+F
f=f+E
i=i+E
goto v
y:ag= *_i32(a,uint32(i))
I=ag
J=h+1
K=e
goto d
}
func Fn35843(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,aU,d,aV,B,Z,aa,ab,ac,C,o,ad,aW,ae,D,af int32
var t,aX,E,ag,aY,ah,aZ,j,F,a0,G,ai,a1,u,H,aj int32
var f,a2,I,J,a3,K,a4,L,k,ak,a5,al,am,e,h,g int32
var N,v,w,O,P,a6,Q,an,a7,ao,a8,b,ap,a9,aq,ba int32
var bb,bc,x,ar,as,at,l,au,R,S,av,aw,ax,ay,az,T int32
var aA,aB,aC,aD,bd,aE,y,be,U,aF,bf,aG,bg,c,bh,aH int32
var bi,bj,bk,p,q,r,aI,n,aJ,bl,bm,bn,bo,aK,bp,bq int32
var V,aL,W,z,aM,X,br,A,aN,bs,aO,bt,aP,aQ,aR,aS int32
var bu,Y,aT,bv,i int32
s=0
aU=m.G0
d=aU-16
m.G0=d
*_i32(a,uint32(d)+12)=l1
aV= *_i32(a,uint32(l3)+8)
B=int32(*_i16(a,uint32(l3)+4))
if B<s{goto p
}
Z=B>>5
q:if Z<=0{i=l1
goto a
}
aa=6
ab=l0+aa
ac=B
C=s
o=s
ad=s
r:aW= *_i32(a,uint32(l3)+16)
if ac&2!=0{goto s
}
ae=aW
t:D=int32(*_u16(a,uint32(ae+C)))
switch D-32{case 0:goto u
case 1,2:goto v
case 3:goto w
default:}
if D==126{goto g
}
v:aE= -1
y= *_i32(a,uint32(d)+12)
if l2<=y{i=aE
goto a
}
*_i32(a,uint32(d)+12)=y+1
be= *_i32(a,uint32(l0)+8)
U=int32(*_i16(a,uint32(l0)+4))
if U<0{goto x
}
aF=U>>5
y:if uint32(y)<uint32(aF){goto z
}
c=65535
A:if uint32(c)<=55295{goto B
}
if uint32(c)<=65535{goto C
}
if 1114111<uint32(c){p=3596
goto d
}
if 919551<uint32(c){p=13540
goto d
}
bj=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[190])))
bk=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+bj<<1)+uint32(_consts[191])))
p=c&31+bk<<2
d:q=int32(*_u16(a,uint32(p<<1)+uint32(_consts[191])))
if q&8==0{goto D
}
r=int32(uint32(q)>>3)&8190
aI=r+26021906
n=int32(*_u16(a,uint32(r)+uint32(_consts[192])))
if q&2==0{goto h
}
if n&16==0{goto h
}
aJ=int32(*_u8(a,uint32(n&15)+uint32(_consts[193])))
if n&256!=0{goto E
}
bl=int32(*_u16(a,uint32(aI+aJ<<1)))
V=bl
F:if n&1024!=0{goto G
}
aL=V
H:W=aL+c
i:z=W
e:if D==z&65535{aR=o
goto j
}
i=aE
a:m.G0=d+16
return i
p:Z=aV
goto q
I:bv= *_i32(a,uint32(d)+12)
i=bv
goto a
j:aS=ad+1
bu= *_i32(a,uint32(l3)+8)
Y=int32(*_i16(a,uint32(l3)+4))
if Y<0{goto J
}
aT=Y>>5
K:if aS<aT{ac=Y
C=C+2
o=aR
ad=aS
goto r
}
goto I
k: *_i32(a,uint32(d)+12)=aP
aR=aQ
goto j
g:aM=int32(*_u16(a,uint32(l0)+4))
X=base.I32_extend16_s(aM)
if aM&17!=0{A=0
goto l
}
if X&2!=0{A=l0+6
goto l
}
br= *_i32(a,uint32(l0)+16)
A=br
l:aN= *_i32(a,uint32(d+12))
bs= *_i32(a,uint32(l0)+8)
if X<0{goto L
}
aO=X>>5
M:bt=Fn34581(m,A+aN<<1,aO-aN)
a=m.M
aP=(bt-A)>>1
aQ=o
goto k
N:aP=aD
aQ=o+1
goto k
w:a1= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=a1
u=0
H=10
aj=d+8
f= *_i32(a,uint32(aj))
if l2<=f{goto O
}
a2= *_i32(a,uint32(l0)+8)
I=int32(*_i16(a,uint32(l0)+4))
if I<0{goto P
}
J=I>>5
Q:if uint32(J)<=uint32(f){goto R
}
a3= *_i32(a,uint32(l0)+16)
if I&2!=0{goto S
}
K=a3
T:a4=int32(*_u16(a,uint32(K+f<<1)))
if a4!=48{goto U
}
L=8
k=f+1
if l2<=k{goto V
}
if uint32(J)<=uint32(k){goto W
}
ak=1
a5=int32(*_u16(a,uint32(K+k<<(uint(ak)%32))))
if a5|32!=120{e=k
h=ak
g=L
goto b
}
al=16
am=f+2
X:e=am
h=0
g=al
b:if l2<e{goto Y
}
N=l2
Z:if l2<=e{ax=u
ay=h
goto aa
}
v=e
w=u
O=h
P=e<<1
ab:a6= *_i32(a,uint32(l0)+8)
Q=int32(*_i16(a,uint32(l0)+4))
if Q<0{goto ac
}
an=Q>>5
ad:if uint32(v)<uint32(an){goto ae
}
b=65535
af:ap= -1
if 34<uint32((g-2)&255){l=ap
goto c
}
if uint32(b)<=55295{goto ag
}
if uint32(b)<=65535{goto ah
}
if 1114111<uint32(b){x=4756
goto f
}
bb=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[194])))
bc=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+bb<<1)+uint32(_consts[195])))
x=b&31+bc<<2
f:ar=int32(*_u16(a,uint32(x<<1)+uint32(_consts[195])))
if 703<uint32(ar){goto m
}
as=int32(uint32(ar)>>6)
if as==0{goto m
}
l=as-1
c:au=base.I32_extend8_s(l)
if g<=au{goto ai
}
R=au
aj:if R<0{az=v
T=w
aA=O
goto ak
}
S=R+w*g
if S<=w{goto al
}
av=1
aw=v+av
if N!=aw{v=aw
w=S
O=O+av
P=P+2
goto ab
}
ax=S
ay=1
aa:az=N
T=ax
aA=ay
ak:if aA==0{aB=T
goto n
}
*_i32(a,uint32(aj))=az
aC=T
am: *_i32(a,uint32(l4+o<<2))=aC
aD= *_i32(a,uint32(d)+8)
bd= *_i32(a,uint32(d)+12)
if aD!=bd{goto N
}
i= -1
goto a
u:af= -1
t= *_i32(a,uint32(d)+12)
if l2<=t{i=af
goto a
}
*_i32(a,uint32(d)+12)=t+1
aX= *_i32(a,uint32(l0)+8)
E=int32(*_i16(a,uint32(l0)+4))
if E<0{goto an
}
ag=E>>5
ao:if uint32(t)<uint32(ag){goto ap
}
j=65535
aq:F=0
if j<F{G=F
goto o
}
if uint32(j)<=255{goto ar
}
if 27<uint32(j-8206){G=F
goto o
}
G=base.B2i32(uint32(j-8232)<4294967272)
o:ai=G
as:if ai==0{i=af
goto a
}
goto g
s:ae=l3+aa
goto t
an:ag=aX
goto ao
ap:aY= *_i32(a,uint32(l0)+16)
if E&2!=0{goto at
}
ah=aY
au:aZ=int32(*_u16(a,uint32(t<<1+ah)))
j=aZ
goto aq
at:ah=ab
goto au
ar:a0=int32(*_u8(a,uint32(j)+uint32(_consts[196])))
ai=int32(uint32(a0)>>2)&1
goto as
O:al=H
am=f
goto X
P:J=a2
goto Q
R:e=f
h=u
g=H
goto b
S:K=l0+6
goto T
U:e=f
h=u
g=H
goto b
V:e=k
h=1
g=L
goto b
W:e=k
h=1
g=L
goto b
Y:N=e
goto Z
n:aC=aB
goto am
al:aB=0
goto n
ac:an=a6
goto ad
ae:a7= *_i32(a,uint32(l0)+16)
if Q&2!=0{goto av
}
ao=a7
aw:a8=int32(*_u16(a,uint32(ao+P)))
b=a8
goto af
av:ao=l0+6
goto aw
m:if uint32(b-97)<=25{l=b-87
goto c
}
if uint32(b-65)<=25{l=b-55
goto c
}
if uint32(b-65345)<=25{l=b-55
goto c
}
if 26<=uint32(b-65313){goto ax
}
at=b-23
ay:l=at
goto c
ag:a9=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[195])))
x=b&31+a9<<2
goto f
ah:if uint32(b)<56320{goto az
}
aq=0
aA:ba=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+aq)+uint32(_consts[195])))
x=b&31+ba<<2
goto f
az:aq=640
goto aA
ax:at= -1
goto ay
ai:R=ap
goto aj
x:aF=be
goto y
z:bf= *_i32(a,uint32(l0)+16)
if U&2!=0{goto aB
}
aG=bf
aC:bg=int32(*_u16(a,uint32(y<<1+aG)))
c=bg
goto A
aB:aG=ab
goto aC
B:bh=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[191])))
p=c&31+bh<<2
goto d
C:if uint32(c)<56320{goto aD
}
aH=0
aE:bi=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+aH)+uint32(_consts[191])))
p=c&31+bi<<2
goto d
aD:aH=640
goto aE
D:if q&2==0{W=c
goto i
}
z=c+base.I32_extend16_s(q)>>7
goto e
E:aK=aI+aJ<<2
bp=int32(*_u16(a,uint32(aK)))
bq=int32(*_u16(a,uint32(aK)+2))
V=bp<<16|bq
goto F
h:if n&1==0{W=c
goto i
}
if n&256!=0{bn=int32(*_u16(a,uint32(r)+uint32(_consts[197])))
bo=int32(*_u16(a,uint32(r)+uint32(_consts[198])))
z=bn<<16|bo
goto e
}
bm=int32(*_u16(a,uint32(r)+uint32(_consts[197])))
z=bm
goto e
G:aL=0-V
goto H
L:aO=bs
goto M
J:aT=bu
goto K
}
func Fn36909(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var eS,b,cY,cZ,bA,bB,bC,eT,eU,eV,eW,c0,cq,cr,eX,c1 int32
var e,bD,c2,aW,aX,aY,aZ,a0,a1,a2,f,c,c3,c4,c5,c6 int32
var c7,c8,c9,da,db,cs,ct,cu,cv,cw,cx,cy,dc,dd,de,df int32
var dg,dh,di,dj,cz,bE,dk,a3,a4,a5,a6,a7,a8,a9,g,d int32
var dl,dm,dn,do,dp,dq,dr,ds,dt,cA,cB,cC,cD,cE,cF,cG int32
var du,dv,dw,dx,dy,dz,dA,dB,cH,bF,bG,bH,eY,eZ,e0,e1 int32
var dC,cI,cJ,e2,dD,e3,ba,aT,e4,bI,e5,e6,e7,dE,bJ,bK int32
var bL,e8,e9,fa,fb,dF,cK,cL,fc,dG int32
var cM,dH,dI,fd,bb,dJ,bc,dK,dL,dM,dN,cN,dO,dP,dQ,aH int64
var dR,dS,dT,dU,dV,dW,dX,fe,ff,fg,fh,fi,fj,fk,fl,fm int64
var fn,fo,aI,h,i,j,bM,cO,dY,fp,af,ag,k,l,n,cP int64
var bd,G,fq,fr,dZ,ah,H,fs,ft,d0,ai,I,fu,fv,d1,aj int64
var J,fw,fx,d2,K,ak,fy,fz,d3,L,al,fA,fB,d4,N,am int64
var fC,fD,d5,O,an,fE,fF,d6,P,ao,fG,fH,d7,Q,ap,fI int64
var fJ,d8,R,aq,fK,fL,d9,S,ar,fM,fN,ea,as,aJ,fO,fP int64
var eb,aP,aU,fQ,fR,ec,be,bf,fS,fT,ed,ee,fU,ef,bN,o int64
var p,q,bO,r,s,t,aK,bP,aQ,bQ,bg,bR,bS,bh,bT,bU int64
var bi,bV,bW,bj,bX,bY,bk,bZ,b0,bl,bm,b1,cQ,bn,fV,b2 int64
var fW,b3,fX,b4,fY,b5,fZ,f0,f1,f2,f3,f4,f5,f6,f7,f8 int64
var f9,ga,gb,gc,gd,ge,cR,eg,aL,eh,ei,ej,ek,el,em,en int64
var gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,aM,u,v,w,b6 int64
var cS,eo,gr,at,au,x,y,z,cT,bo,T,gs,gt,ep,av,U int64
var gu,gv,eq,aw,V,gw,gx,er,ax,W,gy,gz,es,X,ay,gA int64
var gB,et,Y,az,gC,gD,eu,Z,aA,gE,gF,ev,aa,aB,gG,gH int64
var ew,ab,aC,gI,gJ,ex,ac,aD,gK,gL,ey,ad,aE,gM,gN,ez int64
var ae,aF,gO,gP,eA,aG,aN,gQ,gR,eB,aR,aV,gS,gT,eC,bp int64
var bq,gU,gV,eD,eE,gW,eF,b7,A,B,C,b8,D,E,F,aO int64
var b9,aS,ca,br,cb,cc,bs,cd,ce,bt,cf,cg,bu,ch,ci,bv int64
var cj,ck,bw,bx,cl,cU,by,gX,cm,gY,cn,gZ,co,g0,cp,g1 int64
var g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd,he,hf,hg,cV int64
var bz,eG,eH,eI,cW,eJ,eK,eL,eM,eN,eO,cX,eP,eQ,eR int64
eS=m.G0
b=eS-704
m.G0=b
if l2==0{goto a
}
cY=l0+72
cM= *_i64(a,uint32(cY))
dH=3
dI=cM+l2<<(uint(dH)%64)
*_i64(a,uint32(cY))=dI
cZ=l0- -64
fd= *_i64(a,uint32(cZ))
*_i64(a,uint32(cZ))=fd+base.I64_extend_i32_u(base.B2i32(uint64(dI)<uint64(cM)))+int64(uint64(l2)>>61)
bb=int64(uint64(cM)>>(uint(dH)%64))
dJ=bb&127
bc=128-dJ
if uint64(bc)<=uint64(l2){goto c
}
eM=l2&3
eN=0
if 4<=uint64(l2){goto d
}
eP=eN
e:dF=base.I32_wrap_i64(eP)
cK=base.I32_wrap_i64(bb)&127+dF+l0+80
cL=l1+dF
eQ=eM
f:fc=int32(*_u8(a,uint32(cL)))
*_u8(a,uint32(cK))=uint8(fc)
dG=1
eR=eQ-1
if eR!=0{cK=cK+dG
cL=cL+dG
eQ=eR
goto f
}
a:m.G0=b+704
return
c:dK=3
dL=bc&dK
dM=0
if uint64(dK)<=uint64(dJ^127){goto g
}
dO=dM
h:c0=base.I32_wrap_i64(dO)
cq=base.I32_wrap_i64(bb)&127+c0+l0+80
cr=l1+c0
dP=dL
i:eX=int32(*_u8(a,uint32(cr)))
*_u8(a,uint32(cq))=uint8(eX)
c1=1
dQ=dP-1
if dQ!=0{cq=cq+c1
cr=cr+c1
dP=dQ
goto i
}
j:e=b+640
bD=0
k:aH= *_i64(a,uint32(l0+80+bD))
dR=56
dS=65280
dT=40
dU=16711680
dV=24
dW=4278190080
dX=8
*_i64(a,uint32(b+bD))=aH<<(uint(dR)%64)|aH&dS<<(uint(dT)%64)|(aH&dU<<(uint(dV)%64)|aH&dW<<(uint(dX)%64))|(int64(uint64(aH)>>(uint(dX)%64))&dW|int64(uint64(aH)>>(uint(dV)%64))&dU|(int64(uint64(aH)>>(uint(dT)%64))&dS|int64(uint64(aH)>>(uint(dR)%64))))
c2=bD+8
if c2!=128{bD=c2
goto k
}
fe= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(e)+56)=fe
ff= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(e)+48)=ff
fg= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(e)+40)=fg
fh= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(e)+32)=fh
fi= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(e)+24)=fi
fj= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(e)+16)=fj
fk= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(e)+8)=fk
fl= *_i64(a,uint32(l0))
*_i64(a,uint32(e))=fl
aW=b+680
aX=b+688
aY=b+672
aZ=b+696
a0=b+664
a1=b+648
a2=b+656
f= -512
l:fm= *_i64(a,uint32(aZ))
fn= *_i64(a,uint32(f)+uint32(_consts[199]))
c=b+f
c3=c+512
fo= *_i64(a,uint32(c3))
aI= *_i64(a,uint32(aY))
h=50
i=46
j=23
bM= *_i64(a,uint32(aW))
cO= *_i64(a,uint32(aX))
dY=fm+(fn+(fo+(base.I64_rotl(aI,h)^base.I64_rotl(aI,i)^base.I64_rotl(aI,j)))+(aI&(bM^cO)^cO))
fp= *_i64(a,uint32(a0))
af=dY+fp
*_i64(a,uint32(a0))=af
ag= *_i64(a,uint32(e))
k=36
l=30
n=25
cP= *_i64(a,uint32(a2))
bd= *_i64(a,uint32(a1))
G=base.I64_rotl(ag,k)^base.I64_rotl(ag,l)^base.I64_rotl(ag,n)+dY+((cP|bd)&ag|cP&bd)
*_i64(a,uint32(aZ))=G
fq= *_i64(a,uint32(f)+uint32(_consts[200]))
c4=c+520
fr= *_i64(a,uint32(c4))
dZ=fq+(fr+(cO+(bM^af&(bM^aI))+(base.I64_rotl(af,h)^base.I64_rotl(af,i)^base.I64_rotl(af,j))))
ah=cP+dZ
*_i64(a,uint32(a2))=ah
H=G&(ag|bd)|ag&bd+dZ+(base.I64_rotl(G,k)^base.I64_rotl(G,l)^base.I64_rotl(G,n))
*_i64(a,uint32(aX))=H
fs= *_i64(a,uint32(f)+uint32(_consts[201]))
c5=c+528
ft= *_i64(a,uint32(c5))
d0=fs+(bM+ft)+(aI^ah&(af^aI))+(base.I64_rotl(ah,h)^base.I64_rotl(ah,i)^base.I64_rotl(ah,j))
ai=bd+d0
*_i64(a,uint32(a1))=ai
I=H&(ag|G)|ag&G+(base.I64_rotl(H,k)^base.I64_rotl(H,l)^base.I64_rotl(H,n))+d0
*_i64(a,uint32(aW))=I
fu= *_i64(a,uint32(f)+uint32(_consts[202]))
c6=c+536
fv= *_i64(a,uint32(c6))
d1=fu+(aI+fv)+(ai&(af^ah)^af)+(base.I64_rotl(ai,h)^base.I64_rotl(ai,i)^base.I64_rotl(ai,j))
aj=ag+d1
*_i64(a,uint32(e))=aj
J=I&(G|H)|G&H+(base.I64_rotl(I,k)^base.I64_rotl(I,l)^base.I64_rotl(I,n))+d1
*_i64(a,uint32(aY))=J
fw= *_i64(a,uint32(f)+uint32(_consts[203]))
c7=c+544
fx= *_i64(a,uint32(c7))
d2=fw+(fx+af)+(aj&(ah^ai)^ah)+(base.I64_rotl(aj,h)^base.I64_rotl(aj,i)^base.I64_rotl(aj,j))
K=d2+(J&(I|H)|I&H+(base.I64_rotl(J,k)^base.I64_rotl(J,l)^base.I64_rotl(J,n)))
*_i64(a,uint32(a0))=K
ak=G+d2
*_i64(a,uint32(aZ))=ak
fy= *_i64(a,uint32(f)+uint32(_consts[204]))
c8=c+552
fz= *_i64(a,uint32(c8))
d3=fy+(fz+ah)+(ak&(ai^aj)^ai)+(base.I64_rotl(ak,h)^base.I64_rotl(ak,i)^base.I64_rotl(ak,j))
L=d3+(K&(J|I)|J&I+(base.I64_rotl(K,k)^base.I64_rotl(K,l)^base.I64_rotl(K,n)))
*_i64(a,uint32(a2))=L
al=d3+H
*_i64(a,uint32(aX))=al
fA= *_i64(a,uint32(f)+uint32(_consts[205]))
c9=c+560
fB= *_i64(a,uint32(c9))
d4=fA+(fB+ai)+(al&(aj^ak)^aj)+(base.I64_rotl(al,h)^base.I64_rotl(al,i)^base.I64_rotl(al,j))
N=d4+(L&(J|K)|J&K+(base.I64_rotl(L,k)^base.I64_rotl(L,l)^base.I64_rotl(L,n)))
*_i64(a,uint32(a1))=N
am=I+d4
*_i64(a,uint32(aW))=am
fC= *_i64(a,uint32(f)+uint32(_consts[206]))
da=c+568
fD= *_i64(a,uint32(da))
d5=fC+(fD+aj)+(am&(al^ak)^ak)+(base.I64_rotl(am,h)^base.I64_rotl(am,i)^base.I64_rotl(am,j))
O=d5+(N&(L|K)|L&K+(base.I64_rotl(N,k)^base.I64_rotl(N,l)^base.I64_rotl(N,n)))
*_i64(a,uint32(e))=O
an=J+d5
*_i64(a,uint32(aY))=an
fE= *_i64(a,uint32(f)+uint32(_consts[207]))
db=c+576
fF= *_i64(a,uint32(db))
d6=fE+(fF+ak)+(an&(al^am)^al)+(base.I64_rotl(an,h)^base.I64_rotl(an,i)^base.I64_rotl(an,j))
P=d6+(O&(L|N)|L&N+(base.I64_rotl(O,k)^base.I64_rotl(O,l)^base.I64_rotl(O,n)))
*_i64(a,uint32(aZ))=P
ao=K+d6
*_i64(a,uint32(a0))=ao
fG= *_i64(a,uint32(f)+uint32(_consts[208]))
cs=c+584
fH= *_i64(a,uint32(cs))
d7=fG+(fH+al)+(ao&(am^an)^am)+(base.I64_rotl(ao,h)^base.I64_rotl(ao,i)^base.I64_rotl(ao,j))
Q=d7+(P&(O|N)|O&N+(base.I64_rotl(P,k)^base.I64_rotl(P,l)^base.I64_rotl(P,n)))
*_i64(a,uint32(aX))=Q
ap=L+d7
*_i64(a,uint32(a2))=ap
fI= *_i64(a,uint32(f)+uint32(_consts[209]))
ct=c+592
fJ= *_i64(a,uint32(ct))
d8=fI+(am+fJ)+(ap&(an^ao)^an)+(base.I64_rotl(ap,h)^base.I64_rotl(ap,i)^base.I64_rotl(ap,j))
R=d8+(Q&(P|O)|P&O+(base.I64_rotl(Q,k)^base.I64_rotl(Q,l)^base.I64_rotl(Q,n)))
*_i64(a,uint32(aW))=R
aq=d8+N
*_i64(a,uint32(a1))=aq
fK= *_i64(a,uint32(f)+uint32(_consts[210]))
cu=c+600
fL= *_i64(a,uint32(cu))
d9=fK+fL+an+(aq&(ap^ao)^ao)+(base.I64_rotl(aq,h)^base.I64_rotl(aq,i)^base.I64_rotl(aq,j))
S=d9+(R&(P|Q)|P&Q+(base.I64_rotl(R,k)^base.I64_rotl(R,l)^base.I64_rotl(R,n)))
*_i64(a,uint32(aY))=S
ar=O+d9
*_i64(a,uint32(e))=ar
fM= *_i64(a,uint32(f)+uint32(_consts[211]))
cv=c+608
fN= *_i64(a,uint32(cv))
ea=fM+fN+ao+(ar&(ap^aq)^ap)+(base.I64_rotl(ar,h)^base.I64_rotl(ar,i)^base.I64_rotl(ar,j))
as=ea+(S&(R|Q)|R&Q+(base.I64_rotl(S,k)^base.I64_rotl(S,l)^base.I64_rotl(S,n)))
*_i64(a,uint32(a0))=as
aJ=P+ea
*_i64(a,uint32(aZ))=aJ
fO= *_i64(a,uint32(f)+uint32(_consts[212]))
cw=c+616
fP= *_i64(a,uint32(cw))
eb=fO+fP+ap+(aJ&(ar^aq)^aq)+(base.I64_rotl(aJ,h)^base.I64_rotl(aJ,i)^base.I64_rotl(aJ,j))
aP=eb+(as&(R|S)|R&S+(base.I64_rotl(as,k)^base.I64_rotl(as,l)^base.I64_rotl(as,n)))
*_i64(a,uint32(a2))=aP
aU=Q+eb
*_i64(a,uint32(aX))=aU
fQ= *_i64(a,uint32(f)+uint32(_consts[213]))
cx=c+624
fR= *_i64(a,uint32(cx))
ec=fQ+fR+aq+(aU&(aJ^ar)^ar)+(base.I64_rotl(aU,h)^base.I64_rotl(aU,i)^base.I64_rotl(aU,j))
be=ec+(aP&(S|as)|S&as+(base.I64_rotl(aP,k)^base.I64_rotl(aP,l)^base.I64_rotl(aP,n)))
*_i64(a,uint32(a1))=be
bf=R+ec
*_i64(a,uint32(aW))=bf
fS= *_i64(a,uint32(f)+uint32(_consts[214]))
cy=c+632
fT= *_i64(a,uint32(cy))
ed=fS+fT+ar+(bf&(aJ^aU)^aJ)+(base.I64_rotl(bf,h)^base.I64_rotl(bf,i)^base.I64_rotl(bf,j))
ee=ed+(be&(aP|as)|aP&as+(base.I64_rotl(be,k)^base.I64_rotl(be,l)^base.I64_rotl(be,n)))
*_i64(a,uint32(e))=ee
*_i64(a,uint32(aY))=ed+S
if f!=0{goto m
}
f0= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=f0+ee
dc=l0+8
f1= *_i64(a,uint32(dc))
f2= *_i64(a,uint32(b+648))
*_i64(a,uint32(dc))=f1+f2
dd=l0+16
f3= *_i64(a,uint32(dd))
f4= *_i64(a,uint32(b+656))
*_i64(a,uint32(dd))=f3+f4
de=l0+24
f5= *_i64(a,uint32(de))
f6= *_i64(a,uint32(b+664))
*_i64(a,uint32(de))=f5+f6
df=l0+32
f7= *_i64(a,uint32(df))
f8= *_i64(a,uint32(b+672))
*_i64(a,uint32(df))=f7+f8
dg=l0+40
f9= *_i64(a,uint32(dg))
ga= *_i64(a,uint32(b+680))
*_i64(a,uint32(dg))=f9+ga
dh=l0+48
gb= *_i64(a,uint32(dh))
gc= *_i64(a,uint32(b+688))
*_i64(a,uint32(dh))=gb+gc
di=l0+56
gd= *_i64(a,uint32(di))
ge= *_i64(a,uint32(b+696))
*_i64(a,uint32(di))=gd+ge
dj=l1+base.I32_wrap_i64(bc)
cR=l2-bc
if 128<=uint64(cR){goto n
}
cH=dj
bz=cR
o:if bz==0{goto b
}
eG=bz&3
eH=0
if 4<=uint64(bz){goto p
}
eJ=eH
q:dC=base.I32_wrap_i64(eJ)
cI=l0+dC+80
cJ=cH+dC
eK=eG
r:e2=int32(*_u8(a,uint32(cJ)))
*_u8(a,uint32(cI))=uint8(e2)
dD=1
eL=eK-1
if eL!=0{cI=cI+dD
cJ=cJ+dD
eK=eL
goto r
}
b:e3=m.G0
ba=e3-16
*_i32(a,uint32(ba)+12)=b
aT=0
s:e4= *_i32(a,uint32(ba)+12)
bI=0
*_u8(a,uint32(e4+aT))=uint8(bI)
e5= *_i32(a,uint32(ba)+12)
*_u8(a,uint32(e5+aT+1))=uint8(bI)
e6= *_i32(a,uint32(ba)+12)
*_u8(a,uint32(e6+aT+2))=uint8(bI)
e7= *_i32(a,uint32(ba)+12)
*_u8(a,uint32(e7+aT+3))=uint8(bI)
dE=aT+4
if 704!=dE{aT=dE
goto s
}
goto a
g:bA=0
dN=dM
t:bB=bA+(l0+base.I32_wrap_i64(bb)&127)
bC=l1+bA
eT=int32(*_u8(a,uint32(bC)))
*_u8(a,uint32(bB+80))=uint8(eT)
eU=int32(*_u8(a,uint32(bC+1)))
*_u8(a,uint32(bB+81))=uint8(eU)
eV=int32(*_u8(a,uint32(bC+2)))
*_u8(a,uint32(bB+82))=uint8(eV)
eW=int32(*_u8(a,uint32(bC+3)))
*_u8(a,uint32(bB+83))=uint8(eW)
cN=dN+4
if bc&252!=cN{bA=bA+4
dN=cN
goto t
}
if dL==0{goto j
}
dO=cN
goto h
m:fU= *_i64(a,uint32(c3))
ef= *_i64(a,uint32(cs))
bN= *_i64(a,uint32(cx))
o=45
p=3
q=6
bO= *_i64(a,uint32(c4))
r=63
s=56
t=7
aK=fU+(ef+(base.I64_rotl(bN,o)^base.I64_rotl(bN,p)^int64(uint64(bN)>>(uint(q)%64))))+(base.I64_rotl(bO,r)^base.I64_rotl(bO,s)^int64(uint64(bO)>>(uint(t)%64)))
*_i64(a,uint32(c+640))=aK
bP= *_i64(a,uint32(ct))
aQ= *_i64(a,uint32(cy))
bQ= *_i64(a,uint32(c5))
bg=bO+bP+(base.I64_rotl(aQ,o)^base.I64_rotl(aQ,p)^int64(uint64(aQ)>>(uint(q)%64)))+(base.I64_rotl(bQ,r)^base.I64_rotl(bQ,s)^int64(uint64(bQ)>>(uint(t)%64)))
*_i64(a,uint32(c+648))=bg
bR= *_i64(a,uint32(cu))
bS= *_i64(a,uint32(c6))
bh=bQ+(bR+(base.I64_rotl(aK,o)^base.I64_rotl(aK,p)^int64(uint64(aK)>>(uint(q)%64))))+(base.I64_rotl(bS,r)^base.I64_rotl(bS,s)^int64(uint64(bS)>>(uint(t)%64)))
*_i64(a,uint32(c+656))=bh
bT= *_i64(a,uint32(cv))
bU= *_i64(a,uint32(c7))
bi=bS+(bT+(base.I64_rotl(bg,o)^base.I64_rotl(bg,p)^int64(uint64(bg)>>(uint(q)%64))))+(base.I64_rotl(bU,r)^base.I64_rotl(bU,s)^int64(uint64(bU)>>(uint(t)%64)))
*_i64(a,uint32(c+664))=bi
bV= *_i64(a,uint32(cw))
bW= *_i64(a,uint32(c8))
bj=bU+(bV+(base.I64_rotl(bh,o)^base.I64_rotl(bh,p)^int64(uint64(bh)>>(uint(q)%64))))+(base.I64_rotl(bW,r)^base.I64_rotl(bW,s)^int64(uint64(bW)>>(uint(t)%64)))
*_i64(a,uint32(c+672))=bj
bX= *_i64(a,uint32(cx))
bY= *_i64(a,uint32(c9))
bk=bW+(bX+(base.I64_rotl(bi,o)^base.I64_rotl(bi,p)^int64(uint64(bi)>>(uint(q)%64))))+(base.I64_rotl(bY,r)^base.I64_rotl(bY,s)^int64(uint64(bY)>>(uint(t)%64)))
*_i64(a,uint32(c+680))=bk
bZ= *_i64(a,uint32(da))
b0= *_i64(a,uint32(db))
bl=bZ+aK+(base.I64_rotl(bk,o)^base.I64_rotl(bk,p)^int64(uint64(bk)>>(uint(q)%64)))+(base.I64_rotl(b0,r)^base.I64_rotl(b0,s)^int64(uint64(b0)>>(uint(t)%64)))
*_i64(a,uint32(c+696))=bl
bm=bY+(aQ+(base.I64_rotl(bj,o)^base.I64_rotl(bj,p)^int64(uint64(bj)>>(uint(q)%64))))+(base.I64_rotl(bZ,r)^base.I64_rotl(bZ,s)^int64(uint64(bZ)>>(uint(t)%64)))
*_i64(a,uint32(c+688))=bm
b1=ef+(base.I64_rotl(bP,r)^base.I64_rotl(bP,s)^int64(uint64(bP)>>(uint(t)%64)))+bh+(base.I64_rotl(bl,o)^base.I64_rotl(bl,p)^int64(uint64(bl)>>(uint(q)%64)))
*_i64(a,uint32(c+712))=b1
cQ= *_i64(a,uint32(cs))
bn=bg+b0+(base.I64_rotl(bm,o)^base.I64_rotl(bm,p)^int64(uint64(bm)>>(uint(q)%64)))+(base.I64_rotl(cQ,r)^base.I64_rotl(cQ,s)^int64(uint64(cQ)>>(uint(t)%64)))
*_i64(a,uint32(c+704))=bn
fV= *_i64(a,uint32(cu))
b2=fV+(bj+(base.I64_rotl(bT,r)^base.I64_rotl(bT,s)^int64(uint64(bT)>>(uint(t)%64))))+(base.I64_rotl(b1,o)^base.I64_rotl(b1,p)^int64(uint64(b1)>>(uint(q)%64)))
*_i64(a,uint32(c+728))=b2
fW= *_i64(a,uint32(ct))
b3=fW+(bi+(base.I64_rotl(bR,r)^base.I64_rotl(bR,s)^int64(uint64(bR)>>(uint(t)%64))))+(base.I64_rotl(bn,o)^base.I64_rotl(bn,p)^int64(uint64(bn)>>(uint(q)%64)))
*_i64(a,uint32(c+720))=b3
fX= *_i64(a,uint32(cv))
b4=fX+(bk+(base.I64_rotl(bV,r)^base.I64_rotl(bV,s)^int64(uint64(bV)>>(uint(t)%64))))+(base.I64_rotl(b3,o)^base.I64_rotl(b3,p)^int64(uint64(b3)>>(uint(q)%64)))
*_i64(a,uint32(c+736))=b4
fY= *_i64(a,uint32(cw))
b5=fY+(bm+(base.I64_rotl(bX,r)^base.I64_rotl(bX,s)^int64(uint64(bX)>>(uint(t)%64))))+(base.I64_rotl(b2,o)^base.I64_rotl(b2,p)^int64(uint64(b2)>>(uint(q)%64)))
*_i64(a,uint32(c+744))=b5
*_i64(a,uint32(c+752))=bN+(base.I64_rotl(aQ,r)^base.I64_rotl(aQ,s)^int64(uint64(aQ)>>(uint(t)%64)))+bl+(base.I64_rotl(b4,o)^base.I64_rotl(b4,p)^int64(uint64(b4)>>(uint(q)%64)))
fZ= *_i64(a,uint32(cy))
*_i64(a,uint32(c+760))=fZ+(bn+(base.I64_rotl(aK,r)^base.I64_rotl(aK,s)^int64(uint64(aK)>>(uint(t)%64))))+(base.I64_rotl(b5,o)^base.I64_rotl(b5,p)^int64(uint64(b5)>>(uint(q)%64)))
f=f+128
goto l
n:cz=dj
eg=cR
u:bE=0
v:aL= *_i64(a,uint32(cz+bE))
eh=56
ei=65280
ej=40
ek=16711680
el=24
em=4278190080
en=8
*_i64(a,uint32(b+bE))=aL<<(uint(eh)%64)|aL&ei<<(uint(ej)%64)|(aL&ek<<(uint(el)%64)|aL&em<<(uint(en)%64))|(int64(uint64(aL)>>(uint(en)%64))&em|int64(uint64(aL)>>(uint(el)%64))&ek|(int64(uint64(aL)>>(uint(ej)%64))&ei|int64(uint64(aL)>>(uint(eh)%64))))
dk=bE+8
if dk!=128{bE=dk
goto v
}
gf= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(e)+56)=gf
gg= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(e)+48)=gg
gh= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(e)+40)=gh
gi= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(e)+32)=gi
gj= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(e)+24)=gj
gk= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(e)+16)=gk
gl= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(e)+8)=gl
gm= *_i64(a,uint32(l0))
*_i64(a,uint32(e))=gm
a3=b+680
a4=b+688
a5=b+672
a6=b+696
a7=b+664
a8=b+648
a9=b+656
g= -512
w:gn= *_i64(a,uint32(a6))
gp= *_i64(a,uint32(g)+uint32(_consts[199]))
d=b+g
dl=d+512
gq= *_i64(a,uint32(dl))
aM= *_i64(a,uint32(a5))
u=50
v=46
w=23
b6= *_i64(a,uint32(a3))
cS= *_i64(a,uint32(a4))
eo=gn+(gp+(gq+(base.I64_rotl(aM,u)^base.I64_rotl(aM,v)^base.I64_rotl(aM,w)))+(aM&(b6^cS)^cS))
gr= *_i64(a,uint32(a7))
at=eo+gr
*_i64(a,uint32(a7))=at
au= *_i64(a,uint32(e))
x=36
y=30
z=25
cT= *_i64(a,uint32(a9))
bo= *_i64(a,uint32(a8))
T=base.I64_rotl(au,x)^base.I64_rotl(au,y)^base.I64_rotl(au,z)+eo+((cT|bo)&au|cT&bo)
*_i64(a,uint32(a6))=T
gs= *_i64(a,uint32(g)+uint32(_consts[200]))
dm=d+520
gt= *_i64(a,uint32(dm))
ep=gs+(gt+(cS+(b6^at&(b6^aM))+(base.I64_rotl(at,u)^base.I64_rotl(at,v)^base.I64_rotl(at,w))))
av=cT+ep
*_i64(a,uint32(a9))=av
U=T&(au|bo)|au&bo+ep+(base.I64_rotl(T,x)^base.I64_rotl(T,y)^base.I64_rotl(T,z))
*_i64(a,uint32(a4))=U
gu= *_i64(a,uint32(g)+uint32(_consts[201]))
dn=d+528
gv= *_i64(a,uint32(dn))
eq=gu+(b6+gv)+(aM^av&(at^aM))+(base.I64_rotl(av,u)^base.I64_rotl(av,v)^base.I64_rotl(av,w))
aw=bo+eq
*_i64(a,uint32(a8))=aw
V=U&(au|T)|au&T+(base.I64_rotl(U,x)^base.I64_rotl(U,y)^base.I64_rotl(U,z))+eq
*_i64(a,uint32(a3))=V
gw= *_i64(a,uint32(g)+uint32(_consts[202]))
do=d+536
gx= *_i64(a,uint32(do))
er=gw+(aM+gx)+(aw&(at^av)^at)+(base.I64_rotl(aw,u)^base.I64_rotl(aw,v)^base.I64_rotl(aw,w))
ax=au+er
*_i64(a,uint32(e))=ax
W=V&(T|U)|T&U+(base.I64_rotl(V,x)^base.I64_rotl(V,y)^base.I64_rotl(V,z))+er
*_i64(a,uint32(a5))=W
gy= *_i64(a,uint32(g)+uint32(_consts[203]))
dp=d+544
gz= *_i64(a,uint32(dp))
es=gy+(gz+at)+(ax&(av^aw)^av)+(base.I64_rotl(ax,u)^base.I64_rotl(ax,v)^base.I64_rotl(ax,w))
X=es+(W&(V|U)|V&U+(base.I64_rotl(W,x)^base.I64_rotl(W,y)^base.I64_rotl(W,z)))
*_i64(a,uint32(a7))=X
ay=T+es
*_i64(a,uint32(a6))=ay
gA= *_i64(a,uint32(g)+uint32(_consts[204]))
dq=d+552
gB= *_i64(a,uint32(dq))
et=gA+(gB+av)+(ay&(aw^ax)^aw)+(base.I64_rotl(ay,u)^base.I64_rotl(ay,v)^base.I64_rotl(ay,w))
Y=et+(X&(W|V)|W&V+(base.I64_rotl(X,x)^base.I64_rotl(X,y)^base.I64_rotl(X,z)))
*_i64(a,uint32(a9))=Y
az=et+U
*_i64(a,uint32(a4))=az
gC= *_i64(a,uint32(g)+uint32(_consts[205]))
dr=d+560
gD= *_i64(a,uint32(dr))
eu=gC+(gD+aw)+(az&(ax^ay)^ax)+(base.I64_rotl(az,u)^base.I64_rotl(az,v)^base.I64_rotl(az,w))
Z=eu+(Y&(W|X)|W&X+(base.I64_rotl(Y,x)^base.I64_rotl(Y,y)^base.I64_rotl(Y,z)))
*_i64(a,uint32(a8))=Z
aA=V+eu
*_i64(a,uint32(a3))=aA
gE= *_i64(a,uint32(g)+uint32(_consts[206]))
ds=d+568
gF= *_i64(a,uint32(ds))
ev=gE+(gF+ax)+(aA&(az^ay)^ay)+(base.I64_rotl(aA,u)^base.I64_rotl(aA,v)^base.I64_rotl(aA,w))
aa=ev+(Z&(Y|X)|Y&X+(base.I64_rotl(Z,x)^base.I64_rotl(Z,y)^base.I64_rotl(Z,z)))
*_i64(a,uint32(e))=aa
aB=W+ev
*_i64(a,uint32(a5))=aB
gG= *_i64(a,uint32(g)+uint32(_consts[207]))
dt=d+576
gH= *_i64(a,uint32(dt))
ew=gG+(gH+ay)+(aB&(az^aA)^az)+(base.I64_rotl(aB,u)^base.I64_rotl(aB,v)^base.I64_rotl(aB,w))
ab=ew+(aa&(Y|Z)|Y&Z+(base.I64_rotl(aa,x)^base.I64_rotl(aa,y)^base.I64_rotl(aa,z)))
*_i64(a,uint32(a6))=ab
aC=X+ew
*_i64(a,uint32(a7))=aC
gI= *_i64(a,uint32(g)+uint32(_consts[208]))
cA=d+584
gJ= *_i64(a,uint32(cA))
ex=gI+(gJ+az)+(aC&(aA^aB)^aA)+(base.I64_rotl(aC,u)^base.I64_rotl(aC,v)^base.I64_rotl(aC,w))
ac=ex+(ab&(aa|Z)|aa&Z+(base.I64_rotl(ab,x)^base.I64_rotl(ab,y)^base.I64_rotl(ab,z)))
*_i64(a,uint32(a4))=ac
aD=Y+ex
*_i64(a,uint32(a9))=aD
gK= *_i64(a,uint32(g)+uint32(_consts[209]))
cB=d+592
gL= *_i64(a,uint32(cB))
ey=gK+(aA+gL)+(aD&(aB^aC)^aB)+(base.I64_rotl(aD,u)^base.I64_rotl(aD,v)^base.I64_rotl(aD,w))
ad=ey+(ac&(ab|aa)|ab&aa+(base.I64_rotl(ac,x)^base.I64_rotl(ac,y)^base.I64_rotl(ac,z)))
*_i64(a,uint32(a3))=ad
aE=ey+Z
*_i64(a,uint32(a8))=aE
gM= *_i64(a,uint32(g)+uint32(_consts[210]))
cC=d+600
gN= *_i64(a,uint32(cC))
ez=gM+gN+aB+(aE&(aD^aC)^aC)+(base.I64_rotl(aE,u)^base.I64_rotl(aE,v)^base.I64_rotl(aE,w))
ae=ez+(ad&(ab|ac)|ab&ac+(base.I64_rotl(ad,x)^base.I64_rotl(ad,y)^base.I64_rotl(ad,z)))
*_i64(a,uint32(a5))=ae
aF=aa+ez
*_i64(a,uint32(e))=aF
gO= *_i64(a,uint32(g)+uint32(_consts[211]))
cD=d+608
gP= *_i64(a,uint32(cD))
eA=gO+gP+aC+(aF&(aD^aE)^aD)+(base.I64_rotl(aF,u)^base.I64_rotl(aF,v)^base.I64_rotl(aF,w))
aG=eA+(ae&(ad|ac)|ad&ac+(base.I64_rotl(ae,x)^base.I64_rotl(ae,y)^base.I64_rotl(ae,z)))
*_i64(a,uint32(a7))=aG
aN=ab+eA
*_i64(a,uint32(a6))=aN
gQ= *_i64(a,uint32(g)+uint32(_consts[212]))
cE=d+616
gR= *_i64(a,uint32(cE))
eB=gQ+gR+aD+(aN&(aF^aE)^aE)+(base.I64_rotl(aN,u)^base.I64_rotl(aN,v)^base.I64_rotl(aN,w))
aR=eB+(aG&(ad|ae)|ad&ae+(base.I64_rotl(aG,x)^base.I64_rotl(aG,y)^base.I64_rotl(aG,z)))
*_i64(a,uint32(a9))=aR
aV=ac+eB
*_i64(a,uint32(a4))=aV
gS= *_i64(a,uint32(g)+uint32(_consts[213]))
cF=d+624
gT= *_i64(a,uint32(cF))
eC=gS+gT+aE+(aV&(aN^aF)^aF)+(base.I64_rotl(aV,u)^base.I64_rotl(aV,v)^base.I64_rotl(aV,w))
bp=eC+(aR&(ae|aG)|ae&aG+(base.I64_rotl(aR,x)^base.I64_rotl(aR,y)^base.I64_rotl(aR,z)))
*_i64(a,uint32(a8))=bp
bq=ad+eC
*_i64(a,uint32(a3))=bq
gU= *_i64(a,uint32(g)+uint32(_consts[214]))
cG=d+632
gV= *_i64(a,uint32(cG))
eD=gU+gV+aF+(bq&(aN^aV)^aN)+(base.I64_rotl(bq,u)^base.I64_rotl(bq,v)^base.I64_rotl(bq,w))
eE=eD+(bp&(aR|aG)|aR&aG+(base.I64_rotl(bp,x)^base.I64_rotl(bp,y)^base.I64_rotl(bp,z)))
*_i64(a,uint32(e))=eE
*_i64(a,uint32(a5))=eD+ae
if g!=0{goto x
}
g2= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=g2+eE
du=l0+8
g3= *_i64(a,uint32(du))
g4= *_i64(a,uint32(b+648))
*_i64(a,uint32(du))=g3+g4
dv=l0+16
g5= *_i64(a,uint32(dv))
g6= *_i64(a,uint32(b+656))
*_i64(a,uint32(dv))=g5+g6
dw=l0+24
g7= *_i64(a,uint32(dw))
g8= *_i64(a,uint32(b+664))
*_i64(a,uint32(dw))=g7+g8
dx=l0+32
g9= *_i64(a,uint32(dx))
ha= *_i64(a,uint32(b+672))
*_i64(a,uint32(dx))=g9+ha
dy=l0+40
hb= *_i64(a,uint32(dy))
hc= *_i64(a,uint32(b+680))
*_i64(a,uint32(dy))=hb+hc
dz=l0+48
hd= *_i64(a,uint32(dz))
he= *_i64(a,uint32(b+688))
*_i64(a,uint32(dz))=hd+he
dA=l0+56
hf= *_i64(a,uint32(dA))
hg= *_i64(a,uint32(b+696))
*_i64(a,uint32(dA))=hf+hg
dB=cz+128
cV=eg-128
if 127<uint64(cV){cz=dB
eg=cV
goto u
}
cH=dB
bz=cV
goto o
x:gW= *_i64(a,uint32(dl))
eF= *_i64(a,uint32(cA))
b7= *_i64(a,uint32(cF))
A=45
B=3
C=6
b8= *_i64(a,uint32(dm))
D=63
E=56
F=7
aO=gW+(eF+(base.I64_rotl(b7,A)^base.I64_rotl(b7,B)^int64(uint64(b7)>>(uint(C)%64))))+(base.I64_rotl(b8,D)^base.I64_rotl(b8,E)^int64(uint64(b8)>>(uint(F)%64)))
*_i64(a,uint32(d+640))=aO
b9= *_i64(a,uint32(cB))
aS= *_i64(a,uint32(cG))
ca= *_i64(a,uint32(dn))
br=b8+b9+(base.I64_rotl(aS,A)^base.I64_rotl(aS,B)^int64(uint64(aS)>>(uint(C)%64)))+(base.I64_rotl(ca,D)^base.I64_rotl(ca,E)^int64(uint64(ca)>>(uint(F)%64)))
*_i64(a,uint32(d+648))=br
cb= *_i64(a,uint32(cC))
cc= *_i64(a,uint32(do))
bs=ca+(cb+(base.I64_rotl(aO,A)^base.I64_rotl(aO,B)^int64(uint64(aO)>>(uint(C)%64))))+(base.I64_rotl(cc,D)^base.I64_rotl(cc,E)^int64(uint64(cc)>>(uint(F)%64)))
*_i64(a,uint32(d+656))=bs
cd= *_i64(a,uint32(cD))
ce= *_i64(a,uint32(dp))
bt=cc+(cd+(base.I64_rotl(br,A)^base.I64_rotl(br,B)^int64(uint64(br)>>(uint(C)%64))))+(base.I64_rotl(ce,D)^base.I64_rotl(ce,E)^int64(uint64(ce)>>(uint(F)%64)))
*_i64(a,uint32(d+664))=bt
cf= *_i64(a,uint32(cE))
cg= *_i64(a,uint32(dq))
bu=ce+(cf+(base.I64_rotl(bs,A)^base.I64_rotl(bs,B)^int64(uint64(bs)>>(uint(C)%64))))+(base.I64_rotl(cg,D)^base.I64_rotl(cg,E)^int64(uint64(cg)>>(uint(F)%64)))
*_i64(a,uint32(d+672))=bu
ch= *_i64(a,uint32(cF))
ci= *_i64(a,uint32(dr))
bv=cg+(ch+(base.I64_rotl(bt,A)^base.I64_rotl(bt,B)^int64(uint64(bt)>>(uint(C)%64))))+(base.I64_rotl(ci,D)^base.I64_rotl(ci,E)^int64(uint64(ci)>>(uint(F)%64)))
*_i64(a,uint32(d+680))=bv
cj= *_i64(a,uint32(ds))
ck= *_i64(a,uint32(dt))
bw=cj+aO+(base.I64_rotl(bv,A)^base.I64_rotl(bv,B)^int64(uint64(bv)>>(uint(C)%64)))+(base.I64_rotl(ck,D)^base.I64_rotl(ck,E)^int64(uint64(ck)>>(uint(F)%64)))
*_i64(a,uint32(d+696))=bw
bx=ci+(aS+(base.I64_rotl(bu,A)^base.I64_rotl(bu,B)^int64(uint64(bu)>>(uint(C)%64))))+(base.I64_rotl(cj,D)^base.I64_rotl(cj,E)^int64(uint64(cj)>>(uint(F)%64)))
*_i64(a,uint32(d+688))=bx
cl=eF+(base.I64_rotl(b9,D)^base.I64_rotl(b9,E)^int64(uint64(b9)>>(uint(F)%64)))+bs+(base.I64_rotl(bw,A)^base.I64_rotl(bw,B)^int64(uint64(bw)>>(uint(C)%64)))
*_i64(a,uint32(d+712))=cl
cU= *_i64(a,uint32(cA))
by=br+ck+(base.I64_rotl(bx,A)^base.I64_rotl(bx,B)^int64(uint64(bx)>>(uint(C)%64)))+(base.I64_rotl(cU,D)^base.I64_rotl(cU,E)^int64(uint64(cU)>>(uint(F)%64)))
*_i64(a,uint32(d+704))=by
gX= *_i64(a,uint32(cC))
cm=gX+(bu+(base.I64_rotl(cd,D)^base.I64_rotl(cd,E)^int64(uint64(cd)>>(uint(F)%64))))+(base.I64_rotl(cl,A)^base.I64_rotl(cl,B)^int64(uint64(cl)>>(uint(C)%64)))
*_i64(a,uint32(d+728))=cm
gY= *_i64(a,uint32(cB))
cn=gY+(bt+(base.I64_rotl(cb,D)^base.I64_rotl(cb,E)^int64(uint64(cb)>>(uint(F)%64))))+(base.I64_rotl(by,A)^base.I64_rotl(by,B)^int64(uint64(by)>>(uint(C)%64)))
*_i64(a,uint32(d+720))=cn
gZ= *_i64(a,uint32(cD))
co=gZ+(bv+(base.I64_rotl(cf,D)^base.I64_rotl(cf,E)^int64(uint64(cf)>>(uint(F)%64))))+(base.I64_rotl(cn,A)^base.I64_rotl(cn,B)^int64(uint64(cn)>>(uint(C)%64)))
*_i64(a,uint32(d+736))=co
g0= *_i64(a,uint32(cE))
cp=g0+(bx+(base.I64_rotl(ch,D)^base.I64_rotl(ch,E)^int64(uint64(ch)>>(uint(F)%64))))+(base.I64_rotl(cm,A)^base.I64_rotl(cm,B)^int64(uint64(cm)>>(uint(C)%64)))
*_i64(a,uint32(d+744))=cp
*_i64(a,uint32(d+752))=b7+(base.I64_rotl(aS,D)^base.I64_rotl(aS,E)^int64(uint64(aS)>>(uint(F)%64)))+bw+(base.I64_rotl(co,A)^base.I64_rotl(co,B)^int64(uint64(co)>>(uint(C)%64)))
g1= *_i64(a,uint32(cG))
*_i64(a,uint32(d+760))=g1+(by+(base.I64_rotl(aO,D)^base.I64_rotl(aO,E)^int64(uint64(aO)>>(uint(F)%64))))+(base.I64_rotl(cp,A)^base.I64_rotl(cp,B)^int64(uint64(cp)>>(uint(C)%64)))
g=g+128
goto w
p:bF=0
eI=eH
y:bG=l0+bF
bH=bF+cH
eY=int32(*_u8(a,uint32(bH)))
*_u8(a,uint32(bG+80))=uint8(eY)
eZ=int32(*_u8(a,uint32(bH+1)))
*_u8(a,uint32(bG+81))=uint8(eZ)
e0=int32(*_u8(a,uint32(bH+2)))
*_u8(a,uint32(bG+82))=uint8(e0)
e1=int32(*_u8(a,uint32(bH+3)))
*_u8(a,uint32(bG+83))=uint8(e1)
cW=eI+4
if bz&124!=cW{bF=bF+4
eI=cW
goto y
}
if eG==0{goto b
}
eJ=cW
goto q
d:bJ=0
eO=eN
z:bK=bJ+(l0+base.I32_wrap_i64(bb)&127)
bL=l1+bJ
e8=int32(*_u8(a,uint32(bL)))
*_u8(a,uint32(bK+80))=uint8(e8)
e9=int32(*_u8(a,uint32(bL+1)))
*_u8(a,uint32(bK+81))=uint8(e9)
fa=int32(*_u8(a,uint32(bL+2)))
*_u8(a,uint32(bK+82))=uint8(fa)
fb=int32(*_u8(a,uint32(bL+3)))
*_u8(a,uint32(bK+83))=uint8(fb)
cX=eO+4
if l2&-4!=cX{bJ=bJ+4
eO=cX
goto z
}
if eM==0{goto a
}
eP=cX
goto e
}
func Fn37232(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ak,al,am,e,an,ao,ap,H,aq,ar,I,J,as,at,b,au int32
var av,aw,ax,ay,K,L,k,az,aA,g,aB,d,N,aC,O,aD int32
var aE,P,r,Q,s,t,R,aF,S,l,u,T,v,w,U,aG int32
var V,n,W,x,y,c,f,aH,X,z,Y,A,B,Z,aI,aa int32
var o,C,ab,D,E,ac,aJ,ad,p,ae,af,h,i,aK,j,ag int32
var ah,ai,F,aL,q,aM,aj,G,aN,aO,aP,aQ int32
var aR,aS int64
ak=m.G0
al=m.G4
if ak-al<65536{goto l
}
am=m.G0
e=am-80
m.G0=e
if l0==0{goto j
}
if l1==0{goto j
}
if l2!=0{goto m
}
j:an= *(*int32)(unsafe.Add(a,_consts[215]))
ao= *(*int32)(unsafe.Add(a,_consts[216]))
m.T0[ao].(func(*base.Module,int32,int32,int32))(m,an,9797487,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:m.G0=e+80
return
l:base.Wasm_trap_unreachable()
for{}
m:if l3==0{goto n
}
ar= *_i32(a,uint32(l3)+100)
if ar!=0{goto o
}
p:J=0
Fn37099(m,l0,J,l2,9794011,J)
a=m.M
as=m.ExcPending
if as==0{goto e
}
a:return
n:H=0
Fn37099(m,l0,H,l2,9815070,H)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto e
q:at= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=0
b= *_i32(a,uint32(l0)+88)
au= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l1
av= *_i32(a,uint32(l0)+72)
aw= *_i32(a,uint32(l0)+76)
ax= *_i32(a,uint32(l0)+68)
aR= *_i64(a,uint32(b)+56)
aS= *_i64(a,uint32(l3)+172)
*_i64(a,uint32(b)+56)=aS
ay= *_i32(a,uint32(b))
K= *_i32(a,uint32(b)+68)
L= *_i32(a,uint32(b)+72)
k=Fn16244(m,I,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+72)=L
*_i32(a,uint32(b)+4)=au
*_i32(a,uint32(b)+68)=K
*_i64(a,uint32(b)+56)=aR
if k!=0{goto r
}
O=0
Fn37099(m,l0,O,l2,9805032,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
s: *_i32(a,uint32(l0)+76)=aw
*_i32(a,uint32(l0)+68)=ax
*_i32(a,uint32(l0)+224)=at
*_i32(a,uint32(l0)+72)=av
*_i32(a,uint32(b)+72)=L
*_i32(a,uint32(b)+68)=K
*_i32(a,uint32(b))=ay
goto e
o:I= *_i32(a,uint32(l3)+168)
if I!=0{goto q
}
goto p
b:Fn16142(m,k)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto s
t: *_i32(a,uint32(e))=15
Fn37099(m,l0,0,c,9802147,e)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
c:ag= *_i32(a,uint32(g))
*_i32(a,uint32(b)+68)=ag
if ag<=0{goto b
}
ah=0
ai=ah
F=ah
u:aL= *_i32(a,uint32(g)+8)
q= *_i32(a,uint32(aL+F))
*_i32(a,uint32(l0)+72)=q
aM= *_i32(a,uint32(q)+4)
if aM==18{goto k
}
aj= *_i32(a,uint32(q)+32)
if aj==0{goto k
}
*_i32(a,uint32(b))=aj
k:G=ai+1
*_i32(a,uint32(b)+72)=G
Fn37243(m,l0,q,j,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(g))
if G<aO{ai=G
F=F+4
goto u
}
goto b
v:aE= *_i32(a,uint32(d)+4)
if aE!=1{j=d
goto c
}
P= *_i32(a,uint32(d)+36)
if P==0{j=d
goto c
}
r= *_i32(a,uint32(P)+8)
Q=8772801
if r==Q{goto w
}
if r==0{goto x
}
s=r
t=Q
y:R=int32(*_u8(a,uint32(s)))
aF=int32(*_u8(a,uint32(t)))
if R!=aF{goto z
}
S=1
if R!=0{s=s+S
t=t+S
goto y
}
l=1
f:if l==0{j=d
goto c
}
u= *_i32(a,uint32(d)+8)
T=8465871
if u==T{goto A
}
if u==0{goto B
}
v=u
w=T
C:U=int32(*_u8(a,uint32(v)))
aG=int32(*_u8(a,uint32(w)))
if U!=aG{goto D
}
V=1
if U!=0{v=v+V
w=w+V
goto C
}
n=1
g:if n==0{j=d
goto c
}
*_i32(a,uint32(e)+16)=d
W= *_i32(a,uint32(d)+24)
x=0
if W==x{goto E
}
y=e+16|4
c=W
f=1
F:aH= *_i32(a,uint32(c)+4)
if aH!=1{goto G
}
X= *_i32(a,uint32(c)+36)
if X==0{goto H
}
z= *_i32(a,uint32(X)+8)
Y=8772801
if z==Y{goto I
}
if z==0{goto J
}
A=z
B=Y
K:Z=int32(*_u8(a,uint32(A)))
aI=int32(*_u8(a,uint32(B)))
if Z!=aI{goto L
}
aa=1
if Z!=0{A=A+aa
B=B+aa
goto K
}
o=1
h:if o==0{goto M
}
C= *_i32(a,uint32(c)+8)
ab=8465871
if C==ab{goto N
}
if C==0{goto O
}
D=C
E=ab
P:ac=int32(*_u8(a,uint32(D)))
aJ=int32(*_u8(a,uint32(E)))
if ac!=aJ{goto Q
}
ad=1
if ac!=0{D=D+ad
E=E+ad
goto P
}
p=1
i:if p==0{goto R
}
if f==15{goto t
}
*_i32(a,uint32(y))=c
ae=f+1
af= *_i32(a,uint32(c)+24)
if af!=0{y=y+4
c=af
f=ae
goto F
}
h=ae
i=x
d:Fn37108(m,l0,e+16,h)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
j=i
goto c
r:aA= *_i32(a,uint32(k))
if aA==1{goto S
}
N=0
Fn37099(m,l0,N,l2,9797163,N)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
S:g= *_i32(a,uint32(k)+4)
if g==0{goto b
}
aB= *_i32(a,uint32(g))
if aB<=0{goto b
}
*_i32(a,uint32(l0)+76)=g
d= *_i32(a,uint32(l2)+12)
if d!=0{goto v
}
j=0
goto c
w:l=1
goto f
x:l=0
goto f
z:l=0
goto f
A:n=1
goto g
B:n=0
goto g
D:n=0
goto g
E:h=1
i=x
goto d
G:h=f
i=c
goto d
H:h=f
i=c
goto d
I:o=1
goto h
J:o=0
goto h
L:o=0
goto h
M:h=f
i=c
goto d
N:p=1
goto i
O:p=0
goto i
Q:p=0
goto i
R:h=f
i=c
goto d
}
func Fn37852(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,o,p,Q,y,a4,z,R,A,B,a5,S,a6,T,g,q int32
var U,h,r,V,C,a7,D,W,E,F,a8,X,a9,Y,i,s int32
var Z,aa,ab,t,u,ac,G,ba,H,ad,I,J,bb,ae,bc,af int32
var j,v,ag,k,f,c,K,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,b,w,l,L,aZ,bd,n,be,d,bf,bg,N,bh int32
var a0,x,bi,a1,e,a2,bj,bk,bl,a3,O int32
var bm int64
_=bk
P=int32(*_u8(a,uint32(l1)))
if P!=0{k=l1
f=P
goto e
}
o=9262194
p=0
Fn37763(m)
a=m.M
Q=Fn37989(m,o,61)
a=m.M
if o==Q{goto j
}
y=Q-o
a4=int32(*_u8(a,uint32(y)+uint32(_consts[217])))
if a4!=0{g=p
goto b
}
z= *(*int32)(unsafe.Add(a,_consts[18]))
if z==0{g=p
goto b
}
R= *_i32(a,uint32(z))
if R==0{g=p
goto b
}
A=R
B=z+4
k:a5=Fn38000(m,o,A,y)
a=m.M
if a5==0{goto l
}
m:T= *_i32(a,uint32(B))
if T!=0{A=T
B=B+4
goto k
}
g=p
b:q=g
n:if q!=0{goto o
}
p:h=l0*12+26937216
r=0
Fn37763(m)
a=m.M
V=Fn37989(m,h,61)
a=m.M
if h==V{goto q
}
C=V-h
a7=int32(*_u8(a,uint32(h+C)))
if a7!=0{i=r
goto c
}
D= *(*int32)(unsafe.Add(a,_consts[18]))
if D==0{i=r
goto c
}
W= *_i32(a,uint32(D))
if W==0{i=r
goto c
}
E=W
F=D+4
r:a8=Fn38000(m,h,E,C)
a=m.M
if a8==0{goto s
}
t:Y= *_i32(a,uint32(F))
if Y!=0{E=Y
F=F+4
goto r
}
i=r
c:s=i
u:if s!=0{goto v
}
w:aa=67
ab=9370347
t=9283010
u=0
Fn37763(m)
a=m.M
ac=Fn37989(m,t,61)
a=m.M
if t==ac{goto x
}
G=ac-t
ba=int32(*_u8(a,uint32(G)+uint32(_consts[218])))
if ba!=0{j=u
goto d
}
H= *(*int32)(unsafe.Add(a,_consts[18]))
if H==0{j=u
goto d
}
ad= *_i32(a,uint32(H))
if ad==0{j=u
goto d
}
I=ad
J=H+4
y:bb=Fn38000(m,t,I,G)
a=m.M
if bb==0{goto z
}
A:af= *_i32(a,uint32(J))
if af!=0{I=af
J=J+4
goto y
}
j=u
d:v=j
B:if v==0{c=ab
K=aa
goto g
}
ag=int32(*_u8(a,uint32(v)))
if ag==0{c=ab
K=aa
goto g
}
k=v
f=ag
e:if f==47{w=k
l=0
L=f
goto C
}
c=k
K=f
g:ah=1
ai=int32(*_u8(a,uint32(c)+1))
if ai==0{b=ah
goto a
}
if ai==47{b=ah
goto a
}
aj=2
ak=int32(*_u8(a,uint32(c)+2))
if ak==0{b=aj
goto a
}
if ak==47{b=aj
goto a
}
al=3
am=int32(*_u8(a,uint32(c)+3))
if am==0{b=al
goto a
}
if am==47{b=al
goto a
}
an=4
ao=int32(*_u8(a,uint32(c)+4))
if ao==0{b=an
goto a
}
if ao==47{b=an
goto a
}
ap=5
aq=int32(*_u8(a,uint32(c)+5))
if aq==0{b=ap
goto a
}
if aq==47{b=ap
goto a
}
ar=6
as=int32(*_u8(a,uint32(c)+6))
if as==0{b=ar
goto a
}
if as==47{b=ar
goto a
}
at=7
au=int32(*_u8(a,uint32(c)+7))
if au==0{b=at
goto a
}
if au==47{b=at
goto a
}
av=8
aw=int32(*_u8(a,uint32(c)+8))
if aw==0{b=av
goto a
}
if aw==47{b=av
goto a
}
ax=9
ay=int32(*_u8(a,uint32(c)+9))
if ay==0{b=ax
goto a
}
if ay==47{b=ax
goto a
}
az=10
aA=int32(*_u8(a,uint32(c)+10))
if aA==0{b=az
goto a
}
if aA==47{b=az
goto a
}
aB=11
aC=int32(*_u8(a,uint32(c)+11))
if aC==0{b=aB
goto a
}
if aC==47{b=aB
goto a
}
aD=12
aE=int32(*_u8(a,uint32(c)+12))
if aE==0{b=aD
goto a
}
if aE==47{b=aD
goto a
}
aF=13
aG=int32(*_u8(a,uint32(c)+13))
if aG==0{b=aF
goto a
}
if aG==47{b=aF
goto a
}
aH=14
aI=int32(*_u8(a,uint32(c)+14))
if aI==0{b=aH
goto a
}
if aI==47{b=aH
goto a
}
aJ=15
aK=int32(*_u8(a,uint32(c)+15))
if aK==0{b=aJ
goto a
}
if aK==47{b=aJ
goto a
}
aL=16
aM=int32(*_u8(a,uint32(c)+16))
if aM==0{b=aL
goto a
}
if aM==47{b=aL
goto a
}
aN=17
aO=int32(*_u8(a,uint32(c)+17))
if aO==0{b=aN
goto a
}
if aO==47{b=aN
goto a
}
aP=18
aQ=int32(*_u8(a,uint32(c)+18))
if aQ==0{b=aP
goto a
}
if aQ==47{b=aP
goto a
}
aR=19
aS=int32(*_u8(a,uint32(c)+19))
if aS==0{b=aR
goto a
}
if aS==47{b=aR
goto a
}
aT=20
aU=int32(*_u8(a,uint32(c)+20))
if aU==0{b=aT
goto a
}
if aU==47{b=aT
goto a
}
aV=21
aW=int32(*_u8(a,uint32(c)+21))
if aW==0{b=aV
goto a
}
if aW==47{b=aV
goto a
}
aX=22
aY=int32(*_u8(a,uint32(c)+22))
if aY==0{b=aX
goto a
}
if aY==47{b=aX
goto a
}
b=23
a:w=c
l=b
L=K
C:aZ=9370347
if L==46{n=aZ
goto h
}
bd=int32(*_u8(a,uint32(w+l)))
if bd!=0{n=aZ
goto h
}
if L!=67{d=w
goto D
}
n=w
h:be=int32(*_u8(a,uint32(n)+1))
if be==0{N=n
goto i
}
d=n
D:bf=Fn37990(m,d,9370347)
a=m.M
if bf==0{N=d
goto i
}
bg=Fn37990(m,d,9174115)
a=m.M
if bg!=0{goto E
}
N=d
i:if l0==0{goto F
}
G:return 0
j:q=0
goto n
H:g=S+1
goto b
l:S=A+y
a6=int32(*_u8(a,uint32(S)))
if a6==61{goto H
}
goto m
o:U=int32(*_u8(a,uint32(q)))
if U!=0{k=q
f=U
goto e
}
goto p
q:s=0
goto u
I:i=X+1
goto c
s:X=E+C
a9=int32(*_u8(a,uint32(X)))
if a9==61{goto I
}
goto t
v:Z=int32(*_u8(a,uint32(s)))
if Z!=0{k=s
f=Z
goto e
}
goto w
x:v=0
goto B
J:j=ae+1
goto d
z:ae=I+G
bc=int32(*_u8(a,uint32(ae)))
if bc==61{goto J
}
goto A
f:return O
E:a0= *(*int32)(unsafe.Add(a,_consts[219]))
if a0!=0{goto K
}
L:e=Fn38022(m,36)
a=m.M
if e!=0{goto M
}
N:if l0|e!=0{goto O
}
a3=26797124
P:O=a3
goto f
F:bh=int32(*_u8(a,uint32(N)+1))
if bh==46{O=26797124
goto f
}
goto G
K:x=a0
Q:bi=Fn37990(m,d,x+8)
a=m.M
if bi==0{O=x
goto f
}
a1= *_i32(a,uint32(x)+32)
if a1!=0{x=a1
goto Q
}
goto L
M:bm= *(*int64)(unsafe.Add(a,_consts[220]))
*_i64(a,uint32(e))=bm
a2=e+8
if l!=0{goto R
}
S:bj=0
*_u8(a,uint32(l+a2))=uint8(bj)
bk=28255292
bl= *(*int32)(unsafe.Add(a,_consts[219]))
*_i32(a,uint32(e)+32)=bl
*(*int32)(unsafe.Add(a,_consts[219]))=e
goto N
R:base.MemoryCopy(m,a2,d,l)
goto S
O:a3=e
goto P
}
func Fn37974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var U,at,c,j,s,V,au,g,av,aw,W,ax,X,ay,az,aA int32
var aB,t,Y,E,Z,F,k,G,u,aa,ab,ac,ad,d,h,e int32
var v,l,i,ae,aC,f,aD,aE,aF,af,aG,aH,aI,aJ,w,ag int32
var ah,ai,H,n,I,J,x,aj,K,ak,L,N,O,o,p,q int32
var P,y,Q,al,z,am,an,b,ao,A,aK,r,R,ap,aq,S int32
var T,B,ar,aL,as,C,D,aM int32
U=0
at=m.G0
c=at-496
m.G0=c
*_i32(a,uint32(c))=l0
j= *_i32(a,uint32(l3)+4)
s= *_i32(a,uint32(l3))
if base.B2i32(j==U)&base.B2i32(s==1)!=0{goto e
}
V=l6+l4<<2
au= *_i32(a,uint32(V))
g=l0-au
av=Fn16372(m,g,l0,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av<=0{goto e
}
W=0-l1
if l5!=0{goto f
}
if l4<2{goto f
}
ax= *_i32(a,uint32(V-8))
X=l0+W
ay=Fn16372(m,X,g,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if 0<=ay{goto b
}
aA=Fn16372(m,X-ax,g,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if 0<=aA{goto b
}
f: *_i32(a,uint32(c)+4)=g
t=base.I32_ctz(s-1)
if t!=0{goto l
}
Y=base.I32_ctz(j)
if Y==0{goto m
}
E=Y+32
n:F=E
k=E-32
G=j
u=U
g:aa=l4+F
ab=int32(uint32(u)>>(uint(k)%32))
ac=0
ad=int32(int64(u<<(uint(32-k)%32))|int64(int32(uint32(G)>>(uint(k)%32))))
if base.B2i32(ab==ac)&base.B2i32(ad==1)==ac{goto o
}
P=aa
y=2
Q=g
p:al=c+y<<2
*_i32(a,uint32(al))=c+240
if l1==0{C=P
D=Q
goto c
}
z=l1
q:am= *_i32(a,uint32(c))
an=256
if uint32(an)<=uint32(z){goto r
}
b=z
s:ao=0
A=base.B2i32(b==ao)
if A==ao{goto t
}
u:r=c
R=am
ap=y& -2
v:aq=r+4
S= *_i32(a,uint32(aq))
if A==0{goto w
}
x: *_i32(a,uint32(r))=b+R
T=r+8
B= *_i32(a,uint32(T))
if A==0{goto y
}
z: *_i32(a,uint32(aq))=b+S
ar=ap-2
if ar!=0{r=T
R=B
ap=ar
goto v
}
if y&1!=0{goto A
}
B:as=z-b
if as!=0{z=as
goto q
}
C=P
D=Q
c:Fn37973(m,D,l1,l2,C,l6)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
C:m.G0=c+496
return
m:Z=0
F=Z
k=Z
G=s
u=j
goto g
b:C=l4
D=l0
goto c
e:if l5!=0{goto C
}
goto b
a:return
l:if 31<uint32(t){E=32
goto n
}
F=t
k=t
G=s
u=j
goto g
o:d=aa
h=ab
e=g
v=c|8
l=ad
i=2
h:ae=l6+d<<2
aC= *_i32(a,uint32(ae))
f=e-aC
aD=Fn16372(m,f,l0,l2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD<=0{goto D
}
if d<2{goto i
}
aF= *_i32(a,uint32(ae-8))
af=e+W
aG=Fn16372(m,af,f,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if 0<=aG{goto E
}
aI=Fn16372(m,af-aF,f,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI<0{goto i
}
o=d
p=i
q=e
d:if uint32(p)<2{C=o
D=q
goto c
}
P=o
y=p
Q=q
goto p
D:o=d
p=i
q=e
goto d
i: *_i32(a,uint32(v))=f
w=base.I32_ctz(l-1)
if w==0{goto F
}
ai=32
if uint32(ai)<=uint32(w){H=ai
goto j
}
n=w
I=l
J=w
x=h
k:aj=1
K=i+aj
ak=v+4
L=d+J
N=int32(uint32(x)>>(uint(n)%32))
O=int32(int64(int32(uint32(I)>>(uint(n)%32)))|int64(x<<(uint(32-n)%32)))
if O!=aj{d=L
h=N
e=f
v=ak
l=O
i=K
goto h
}
if N!=0{d=L
h=N
e=f
v=ak
l=O
i=K
goto h
}
o=L
p=K
q=f
goto d
E:o=d
p=i
q=e
goto d
j:n=H-32
I=h
J=H
x=0
goto k
F:ag=base.I32_ctz(h)
if ag==0{ah=0
n=ah
I=l
J=ah
x=h
goto k
}
H=ag+32
goto j
r:b=an
goto s
t:aK= *_i32(a,uint32(al))
base.MemoryCopy(m,aK,am,b)
goto u
w:base.MemoryCopy(m,R,S,b)
goto x
y:base.MemoryCopy(m,S,B,b)
goto z
A:if A==0{goto G
}
H: *_i32(a,uint32(T))=b+B
goto B
G:aL= *_i32(a,uint32(r+12))
base.MemoryCopy(m,B,aL,b)
goto H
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
