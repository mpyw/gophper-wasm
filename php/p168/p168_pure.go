//go:build !arm64 && !amd64

package p168
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p167"
"math"
"unsafe"
)
func Fn542(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,L,N,O,P,q,p,Q,R,r,S,d,T,U,V int32
var W,X,Y,Z,aa,ab,ac,s,ad,t,u,ae,e,v,af,n int32
var ag,ah,w,x,ai,y,c,aj,z,A,ak,al,am,an,B,ao int32
var C,ap,D,aq,E,F,ar,f,G,as,o,at,au,H,I,av int32
var h,aw,ax,i,ay,az,g,aA,J,aB,aC,j,aD,aE,aF,k int32
var aG,aH,aI,l,aJ,aK int32
K=m.G0
b=K-48
m.G0=b
*_i64(a,uint32(b)+32)=1
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+32
*_i32(a,uint32(b)+12)=b+44
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b)+4)=b+24
*_i32(a,uint32(b))=b+28
N=Fn11538(m,L,8784282,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto e
}
P= *_i32(a,uint32(b)+44)
q=0
p=Fn577(m,P,1,q,q,3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if p==0{goto i
}
*_i32(a,uint32(b)+20)=0
d=Fn18625(m,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if d==0{goto c
}
U=Fn18649(m,d,0,64)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<=0{goto c
}
W= *_i32(a,uint32(b)+32)
X=Fn19386(m,d,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<=0{goto c
}
Z= *_i32(a,uint32(b)+28)
aa= *_i32(a,uint32(b)+24)
ab=Fn18653(m,d,0,b+20,Z,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<ab{goto j
}
c:s=Fn17917(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if s==0{goto k
}
t= *(*int32)(unsafe.Add(a,_consts[0]))
if t==0{goto l
}
e=t
m:v=s
n:af= *_i32(a,uint32(e)+64)
n=base.I32_rem_s(af+1,int32(16))
*_i32(a,uint32(e)+64)=n
ag= *_i32(a,uint32(e)+68)
if ag==n{goto o
}
p:w=2
*_i32(a,uint32(e+n<<(uint(w)%32)))=v
x=Fn17917(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if x!=0{v=x
goto n
}
l=w
b: *_i32(a,uint32(l1)+8)=l
Fn18622(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn18570(m,p)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
e:m.G0=b+48
return
a:return
i:R= *(*int32)(unsafe.Add(a,_consts[1]))
if R==0{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto e
q:r=0
Fn10898(m,r,2,8416920,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto r
j:y= *_i32(a,uint32(b)+20)
c=Fn11462(m,(y+28)&-8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+16)=y
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
z=20
A=c+z
ak= *_i32(a,uint32(b)+28)
al= *_i32(a,uint32(b)+24)
am=Fn18653(m,d,A,b+z,ak,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am<=0{goto s
}
h= *_i32(a,uint32(b)+20)
aw=int32(*_u8(a,uint32(c)+4))
if aw&64!=0{goto f
}
ax= *_i32(a,uint32(c))
if ax!=1{goto f
}
i=Fn11467(m,c,1,h,24)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=h
az= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=az& -513
j=i
g:aD= *_i32(a,uint32(b)+20)
aE=0
*_u8(a,uint32(j+aD)+20)=uint8(aE)
aF= *_i32(a,uint32(b)+40)
k= *_i32(a,uint32(aF))
aG= *_i32(a,uint32(k)+24)
if aG!=0{goto t
}
Fn13804(m,k+8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(k)+16)=262
*_i32(a,uint32(k)+8)=j
h:l=3
goto b
k:l=2
goto b
l:u=Fn11492(m,1,72)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=u
e=u
goto m
o:ah=base.I32_rem_s(base.I32_extend8_s(n+1),int32(16))
*_i32(a,uint32(e)+68)=ah
goto p
s:B= *_i32(a,uint32(c)+4)
if B&64!=0{goto d
}
ao= *_i32(a,uint32(c))
C=ao-1
*_i32(a,uint32(c))=C
if C!=0{goto d
}
if B&128!=0{goto u
}
Fn11415(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d:D=Fn17917(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if D==0{goto v
}
E= *(*int32)(unsafe.Add(a,_consts[0]))
if E==0{goto w
}
f=E
x:G=D
y:as= *_i32(a,uint32(f)+64)
o=base.I32_rem_s(as+1,int32(16))
*_i32(a,uint32(f)+64)=o
at= *_i32(a,uint32(f)+68)
if at==o{goto z
}
A:H=2
*_i32(a,uint32(f+o<<(uint(H)%32)))=G
I=Fn17917(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if I!=0{G=I
goto y
}
l=H
goto b
u:Fn38023(m,c)
a=m.M
goto d
v:l=2
goto b
w:F=Fn11492(m,1,72)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=F
f=F
goto x
z:au=base.I32_rem_s(base.I32_extend8_s(o+1),int32(16))
*_i32(a,uint32(f)+68)=au
goto A
f:g=Fn11462(m,(h+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(g)+16)=h
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
J=h+1
if J!=0{goto B
}
C:aB=int32(*_u8(a,uint32(c)+4))
if aB&64!=0{j=g
goto g
}
aC= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aC-1
j=g
goto g
B:base.MemoryCopy(m,g+20,A,J)
goto C
t:Fn11619(m,k,j)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto h
goto h
}
func Fn789(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,an,b,G,H,ao,f,o,ap,I,aq,ar,J,K,L,N int32
var as,p,at,c,O,au,P,av,aw,ax,ay,q,az,aA,aB,aC int32
var Q,R,aD,S,aE,r,d,aF,s,aG,aH,aI,t,u,aJ,aK int32
var T,aL,g,h,aM,U,aN,aO,V,aP,aQ,W,v,w,aR,aS int32
var aT,aU,aV,aW,aX,aY,aZ,X,a0,Y,a1,i,x,k,a2,y int32
var z,j,Z,A,aa,ab,ac,B,a3,ad,ae,af,a4,e,a5,a6 int32
var a7,a8,a9,ba,ag,bb,ah,bc,bd,be,ai,bf,aj,bg,bh,bi int32
var bj,C,D,ak,E,al,F,l,bk,am int64
_,_,_=aX,a5,a7
n=0
an=m.G0
b=an-48
m.G0=b
*_i64(a,uint32(b)+16)=3
G= *_i32(a,uint32(l0)+28)
if 2<=uint32(G){goto j
}
f= *_i32(a,uint32(l0)+16)
if G==0{goto e
}
o=l0+48
ap=int32(*_u8(a,uint32(l0)+56))
if ap==4{goto k
}
I=1
aq=Fn11526(m,o,b+16,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto e
}
J=9
K=o
L=I
l:N=0
Fn11503(m,J,L,N,N,K)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b:m.G0=b+48
return
e:p=f-24
at= *_i32(a,uint32(p))
if at!=0{goto m
}
n:P=0
Fn13876(m,P,9048336,P)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
j:H=1
Fn11502(m,0,H)
a=m.M
ao=m.ExcPending
if ao==0{J=H
K=0
L=n
goto l
}
a:return
k:bj= *_i64(a,uint32(o))
*_i64(a,uint32(b)+16)=bj
goto e
o:aw= *_i32(a,uint32(O))
ax=Fn22901(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
switch ax-100{case 0:goto p
case 1:goto q
default:}
a9= *_i32(a,uint32(p))
ba= *_i32(a,uint32(c))
ag= *_i32(a,uint32(ba))
if ag==0{goto r
}
bb= *_i32(a,uint32(ag))
ah=bb
s:bc=Fn23098(m,ah)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(c))
ai= *_i32(a,uint32(be))
if ai==0{goto t
}
bf= *_i32(a,uint32(ai))
aj=bf
u:bg=Fn22924(m,aj)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(b))=bg
Fn743(m,a9,bc,8621674,b)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:c=f-20
O= *_i32(a,uint32(c))
au=int32(*_u8(a,uint32(O)+8))
if au!=0{goto o
}
goto n
q: *_i32(a,uint32(l1)+8)=2
goto b
p:q= *_i32(a,uint32(l0)+32)
if q==0{goto g
}
az= *_i32(a,uint32(q)+12)
aA=int32(*_u8(a,uint32(az)))
if aA==1{goto g
}
aB= *_i32(a,uint32(q))
aC=int32(*_u8(a,uint32(aB)+27))
if aC==0{*_i32(a,uint32(l1)+8)=2
goto b
}
g:Q=f-12
R= *_i32(a,uint32(Q))
if R== -1{goto v
}
d=R
w:aF=int32(*_u8(a,uint32(b)+16))
if aF&1==0{goto f
}
s=f-8
aG= *_i32(a,uint32(s))
if aG!=0{goto f
}
aH=Fn11465(m,d,4,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(s))=aH
if d<=0{goto f
}
t=n
u=n
x:aJ= *_i32(a,uint32(c))
aK= *_i32(a,uint32(aJ))
T=Fn22922(m,aK,u)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
g=Fn37997(m,T)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
U=h+20
if g!=0{goto y
}
z:aN=0
*_u8(a,uint32(g+U))=uint8(aN)
aO= *_i32(a,uint32(s))
*_i32(a,uint32(aO+t))=h
V=u+1
if d!=V{t=t+4
u=V
goto x
}
f:aP=Fn13254(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aP
if d<=0{goto b
}
C= *_i64(a,uint32(b)+16)
W=0
v=W
w=W
D=0
A:aR= *_i32(a,uint32(p))
aS= *_i32(a,uint32(c))
aT= *_i32(a,uint32(aS))
Fn758(m,aR,aT,v,b+24)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=base.B2i32(C&2==0)
if aV==0{goto B
}
C:if C&1==0{goto h
}
if C&2==0{goto i
}
aZ=int32(*_u8(a,uint32(b)+33))
if aZ==0{goto i
}
X= *_i32(a,uint32(b)+24)
a0= *_i32(a,uint32(X))
*_i32(a,uint32(X))=a0+1
i:Y= *_i32(a,uint32(l1))
a1= *_i32(a,uint32(f-8))
i= *_i32(a,uint32(a1+w))
x=int32(*_i8(a,uint32(i)+20))
if 57<x{goto d
}
k= *_i32(a,uint32(i)+16)
if x<=47{goto D
}
E:y=i+20
z=b+40
j=0
Z=int32(*_u8(a,uint32(y)))
A=base.B2i32(Z==45)
aa=y+A
ak=int64(*_i8(a,uint32(aa)))
if base.B2i32(1<uint32(k))&base.B2i32(ak==48)!=0{e=j
goto c
}
if 19<k-A{e=j
goto c
}
E=ak-48
*_i64(a,uint32(z))=E
if Z==45{goto F
}
ab=1
G:if k!=ab{goto H
}
l=E
I:a4=int32(*_u8(a,uint32(y)))
if a4==45{goto J
}
if l<0{e=j
goto c
}
K:e=1
c:if e==0{goto d
}
bk= *_i64(a,uint32(b)+40)
a5=Fn13303(m,Y,bk,b+24)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
h:am=D+1
if base.I64_extend_i32_u(d)!=am{v=v+1
w=w+4
D=am
goto A
}
goto b
v:aD= *_i32(a,uint32(c))
S= *_i32(a,uint32(aD))
if S==0{goto L
}
aE=int32(*_u16(a,uint32(S)+144))
r=aE
M: *_i32(a,uint32(Q))=r
d=r
goto w
L:r=0
goto M
y:base.MemoryCopy(m,U,T,g)
goto z
B:aW= *_i32(a,uint32(l1))
aX=Fn13303(m,aW,D,b+24)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto C
d:a7=Fn13286(m,Y,i,b+24)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto h
D:if x!=45{goto d
}
a2=int32(*_u8(a,uint32(i)+21))
if uint32((a2-58)&255)<246{goto d
}
goto E
F:ab=2
goto G
H:ac=A^ -1+k
al=E
B=aa+1
N:a3=int32(*_u8(a,uint32(B)))
ad=a3-48
if 9<uint32(ad&255){e=j
goto c
}
F=al*10+base.I64_extend_i32_u(ad)&255
*_i64(a,uint32(z))=F
ae=1
af=ac-ae
if af!=0{ac=af
al=F
B=B+ae
goto N
}
l=F
goto I
J:if l-1<0{e=j
goto c
}
*_i64(a,uint32(z))=0-l
goto K
r:ah=0
goto s
t:aj=0
goto u
}
func Fn2558(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,d,aI,aJ,p,aK,aL,q,aM,aN,r,aO,aP,T int64
var aQ,b,aR,U,aS,s,aT,t,c,aU,aV,u,aW,V,aX,D int32
var E,W,X,Y,v,Z,w,aa,aY,F,aZ,a0,a1,G,a2,a3 int32
var H,a4,a5,a6,I,a7,a8,a9,ba,bb,bc,bd,k,x,l,ab int32
var be,bf,ac,bg,ad,bh,ae,af,y,bi,ag,J,e,ah,ai,bj int32
var z,aj,f,ak,al,bk,bl,am,bm,an,bn,ao,ap,A,bo,aq int32
var K,g,bp,bq,br,n,ar,bs,bt,as,bu,at,bv,au,av,B int32
var bw,aw,L,h,bx,by,o,ax,bz,bA,ay,bB,az,bC,aA,aB int32
var C,bD,aC,N,i,bE,bF,bG,bH,bI,bJ,bK,aD,bL,O,bM int32
var bN,P,Q,bO,R,S,bP,bQ,aE,bR,bS,aF,bT,bU,aG float64
var aH float32
j=0
aQ=m.G0
b=aQ-80
m.G0=b
*_i32(a,uint32(b)+64)=0
*_i64(a,uint32(b)+56)=j
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=j
*_i64(a,uint32(b)+32)=j
aR= *_i32(a,uint32(l0)+28)
if aR!=4{goto u
}
t=l0+48
c= *(*int32)(unsafe.Add(a,_consts[2]))
aU=int32(*_u8(a,uint32(l0)+56))
if aU==8{goto v
}
F=c
w:if F==0{goto x
}
a0= *_i32(a,uint32(F)+4)
Fn11503(m,3,1,a0+20,0,t)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
b:m.G0=b+80
return
u:U=4
Fn11502(m,U,U)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
s=0
Fn11503(m,1,s,s,s,s)
a=m.M
aT=m.ExcPending
if aT==0{goto b
}
a:return
c:G=l0- -64
a2=int32(*_u8(a,uint32(l0)+72))
if a2!=7{goto y
}
H=l0+80
a4=int32(*_u8(a,uint32(l0)+88))
if a4==5{goto z
}
P=Fn11529(m,H,3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if base.F64_eq(P,P)!=0{Q=P
goto k
}
Fn11503(m,9,3,0,20,H)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
v:if c==0{goto c
}
aV= *_i32(a,uint32(t))
u= *_i32(a,uint32(aV)+16)
if u==c{goto c
}
aW=int32(*_u8(a,uint32(c)+16))
if aW&1!=0{goto A
}
Y=u
B:v= *_i32(a,uint32(Y)+8)
Z=base.B2i32(v==c)
if v==c{w=Z
goto d
}
if v!=0{Y=v
goto B
}
w=Z
d:aa=w
C:if aa!=0{goto c
}
aY= *(*int32)(unsafe.Add(a,_consts[2]))
F=aY
goto w
A:V= *_i32(a,uint32(u)+312)
if V==0{goto D
}
aX= *_i32(a,uint32(u)+328)
D=aX
E=V-1
E:W= *_i32(a,uint32(D))
X=base.B2i32(W==c)
if W==c{w=X
goto d
}
if E!=0{D=D+4
E=E-1
goto E
}
w=X
goto d
D:aa=0
goto C
x:Fn11503(m,9,1,0,18,t)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
y:Fn11503(m,9,2,0,6,G)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
k:I=l0+96
a7=int32(*_u8(a,uint32(l0)+104))
if a7==5{goto F
}
R=Fn11529(m,I,4)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if base.F64_eq(R,R)!=0{S=R
goto l
}
Fn11503(m,9,4,0,20,I)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
z:bN= *_f64(a,uint32(H))
Q=bN
goto k
l:ba= *_i32(a,uint32(G))
bb= *_i32(a,uint32(ba)+24)
if bb==3{goto G
}
Fn11511(m,2,8423652,0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto b
F:bO= *_f64(a,uint32(I))
S=bO
goto l
e: *_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b))=x
Fn11511(m,2,9512162,b)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
G:bc= *_i32(a,uint32(t))
bd= *_i32(a,uint32(bc-8))
k=b+32
x=0
d=j
H:l= *_i32(a,uint32(G))
ab=0
be=int32(*_u8(a,uint32(l)+8))
if be&4!=0{goto I
}
ad= *_i32(a,uint32(l)+16)
bh= *_i32(a,uint32(l)+12)
ae= *_i32(a,uint32(ad+(bh|base.I32_wrap_i64(d))<<2))
if ae== -1{J=ab
goto f
}
af=ae
J:y=af+ad
aJ= *_i64(a,uint32(y)+16)
if aJ!=d{goto m
}
bi= *_i32(a,uint32(y)+24)
if bi!=0{goto m
}
e=y
n:if e==0{goto g
}
ah=int32(*_u8(a,uint32(e)+8))
if ah==10{goto K
}
z=e
aj=ah
L:if aj&255!=7{goto g
}
f= *_i32(a,uint32(z))
ak= *_i32(a,uint32(f)+24)
if ak==3{goto M
}
*_i32(a,uint32(b)+20)=ak
*_i32(a,uint32(b)+16)=x
Fn11511(m,2,8538473,b+16)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
N:if 18437736874454810624<=uint64(base.I64_reinterpret_f64(Q)<<1){goto O
}
aH=base.F32_demote_f64(Q)
if base.F32_eq(aH,float32(0))!=0{goto P
}
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(S)<<1){goto Q
}
bJ=Fn2582(m,bd,b+32,aH,base.F32_demote_f64(S))
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if bJ!=0{goto R
}
aD=2
S: *_i32(a,uint32(l1)+8)=aD
goto b
g:T=d+1
if T!=3{k=k+12
x=x+1
d=T
goto H
}
goto N
f:e=J
goto n
I:aI=int64(*_u32(a,uint32(l)+20))
if uint64(d)<uint64(aI){goto T
}
U:e=0
goto n
T:bf= *_i32(a,uint32(l)+16)
ac=bf+base.I32_wrap_i64(d)<<4
bg=int32(*_u8(a,uint32(ac)+8))
if bg!=0{J=ac
goto f
}
goto U
V:J=ab
goto f
m:ag= *_i32(a,uint32(y)+12)
if ag!= -1{af=ag
goto J
}
goto V
K:ai= *_i32(a,uint32(e))
bj=int32(*_u8(a,uint32(ai)+16))
z=ai+8
aj=bj
goto L
W:bq=int32(*_u8(a,uint32(g)+8))
if bq==5{goto X
}
bQ=Fn13654(m,g)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
aE=bQ
Y: *_f32(a,uint32(k))=base.F32_demote_f64(aE)
n= *_i32(a,uint32(z))
q=1
ar=0
bs=int32(*_u8(a,uint32(n)+8))
if bs&4!=0{goto Z
}
at= *_i32(a,uint32(n)+16)
bv= *_i32(a,uint32(n)+12)
au= *_i32(a,uint32(at+(bv|base.I32_wrap_i64(q))<<2))
if au== -1{L=ar
goto h
}
av=au
aa:B=av+at
aN= *_i64(a,uint32(B)+16)
if aN!=q{goto o
}
bw= *_i32(a,uint32(B)+24)
if bw!=0{goto o
}
h=B
p:if h==0{goto ab
}
bx=int32(*_u8(a,uint32(h)+8))
if bx!=5{goto ac
}
bS= *_f64(a,uint32(h))
aF=bS
ad: *_f32(a,uint32(k+4))=base.F32_demote_f64(aF)
o= *_i32(a,uint32(z))
r=2
ax=0
bz=int32(*_u8(a,uint32(o)+8))
if bz&4!=0{goto ae
}
az= *_i32(a,uint32(o)+16)
bC= *_i32(a,uint32(o)+12)
aA= *_i32(a,uint32(az+(bC|base.I32_wrap_i64(r))<<2))
if aA== -1{N=ax
goto i
}
aB=aA
af:C=aB+az
aP= *_i64(a,uint32(C)+16)
if aP!=r{goto q
}
bD= *_i32(a,uint32(C)+24)
if bD!=0{goto q
}
i=C
r:if i==0{goto ag
}
bE=int32(*_u8(a,uint32(i)+8))
if bE!=5{goto ah
}
bU= *_f64(a,uint32(i))
aG=bU
ai: *_f32(a,uint32(k+8))=base.F32_demote_f64(aG)
goto g
M:p=0
al=0
bk=int32(*_u8(a,uint32(f)+8))
if bk&4!=0{goto aj
}
an= *_i32(a,uint32(f)+16)
bn= *_i32(a,uint32(f)+12)
ao= *_i32(a,uint32(an+(bn|base.I32_wrap_i64(p))<<2))
if ao== -1{K=al
goto j
}
ap=ao
ak:A=ap+an
aL= *_i64(a,uint32(A)+16)
if aL!=p{goto s
}
bo= *_i32(a,uint32(A)+24)
if bo!=0{goto s
}
g=A
t:if g!=0{goto W
}
O=0
goto e
j:g=K
goto t
aj:aK=int64(*_u32(a,uint32(f)+20))
if uint64(p)<uint64(aK){goto al
}
am:g=0
goto t
al:bl= *_i32(a,uint32(f)+16)
am=bl+base.I32_wrap_i64(p)<<4
bm=int32(*_u8(a,uint32(am)+8))
if bm!=0{K=am
goto j
}
goto am
an:K=al
goto j
s:aq= *_i32(a,uint32(A)+12)
if aq!= -1{ap=aq
goto ak
}
goto an
X:bP= *_f64(a,uint32(g))
aE=bP
goto Y
h:h=L
goto p
Z:aM=int64(*_u32(a,uint32(n)+20))
if uint64(q)<uint64(aM){goto ao
}
ap:h=0
goto p
ao:bt= *_i32(a,uint32(n)+16)
as=bt+base.I32_wrap_i64(q)<<4
bu=int32(*_u8(a,uint32(as)+8))
if bu!=0{L=as
goto h
}
goto ap
aq:L=ar
goto h
o:aw= *_i32(a,uint32(B)+12)
if aw!= -1{av=aw
goto aa
}
goto aq
ab:O=1
goto e
ac:bR=Fn13654(m,h)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
aF=bR
goto ad
i:i=N
goto r
ae:aO=int64(*_u32(a,uint32(o)+20))
if uint64(r)<uint64(aO){goto ar
}
as:i=0
goto r
ar:bA= *_i32(a,uint32(o)+16)
ay=bA+base.I32_wrap_i64(r)<<4
bB=int32(*_u8(a,uint32(ay)+8))
if bB!=0{N=ay
goto i
}
goto as
at:N=ax
goto i
q:aC= *_i32(a,uint32(C)+12)
if aC!= -1{aB=aC
goto af
}
goto at
ag:O=2
goto e
ah:bT=Fn13654(m,i)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
aG=bT
goto ai
O:Fn11511(m,3,8890024,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
goto b
P:Fn11511(m,3,9435681,0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto b
Q:Fn11511(m,4,8890024,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
R:aD=3
goto S
}
func Fn2879(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,N,O,b,w,x,c,y,d,z,A,B,P,C,Q,R int32
var S,e,D,T,U,j,V,W,E,F,n,G,k,H,o,X int32
var l,p,Y,Z,q,I,J,aa,f,r,g,s,h,t,ab,u int32
var v,ac,ad,ae,K,af,i,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int32
var aD int64
L=m.G0
N=m.G4
if L-N<65536{goto b
}
O=m.G0
b=O-16
m.G0=b
aD= *_i64(a,uint32(l1)+32)
w=118
x= *_i32(a,uint32(l1)+32)
c=int32(uint32(x)>>3)&127
if uint32(c)<uint32(w){goto c
}
y=246
d:d=y-c
z=3
A=d<<(uint(z)%32)
B=A+x
*_i32(a,uint32(l1)+32)=B
P= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=P+int32(uint32(d)>>29)+base.B2i32(uint32(B)<uint32(A))
*_i64(a,uint32(b)+8)=aD
C=int32(*_u16(a,uint32(l1)+170))
Q=int32(uint32(C)>>2)
*_u8(a,uint32(b)+7)=uint8(Q)
R=int32(*_u8(a,uint32(l1)+168))
S=R<<(uint(z)%32)&56|C<<6|1
*_u8(a,uint32(b)+6)=uint8(S)
e=128-c
if uint32(e)<=uint32(d){goto e
}
n=0
G=c
f:k=l1+40
H=d-n
if H!=0{goto g
}
h:o= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=o+80
X= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=X+base.B2i32(4294967215<uint32(o))
l=int32(uint32(o)>>3)&127
if 118<=uint32(l){goto i
}
q=0
I=l
j:J=10-q
if J!=0{goto k
}
l:aa= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(l1)+20)
r=63
g= *_i32(a,uint32(l1)+28)
s=520192
h= *_i32(a,uint32(l1)+24)
t=4032
*_i32(a,uint32(l1)+8)=aa+(f&r|(g&s|h&t))
ab= *_i32(a,uint32(l1)+16)
u=33030144
v= -33554432
*_i32(a,uint32(l1)+16)=ab+int32(uint32(f&s|(h&u|g&v))>>12)
ac= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l1)+12)=ac+int32(uint32(f&t|(h&s|g&u))>>6)
ad= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=ad+base.I32_rotl(f&v|(h&r|g&t),int32(7))
ae= *_i32(a,uint32(l1))
K=ae+base.I32_rotl(f&u|(h&v|g&r),int32(13))
*_i32(a,uint32(l1))=K
*_u8(a,uint32(l0))=uint8(K)
af= *_i32(a,uint32(l1))
i=8
ag=int32(uint32(af)>>(uint(i)%32))
*_u8(a,uint32(l0)+1)=uint8(ag)
ah=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(ah)
ai=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(ai)
aj= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(aj)
ak= *_i32(a,uint32(l1)+4)
al=int32(uint32(ak)>>(uint(i)%32))
*_u8(a,uint32(l0)+5)=uint8(al)
am=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(am)
an=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(an)
ao= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(ao)
ap= *_i32(a,uint32(l1)+8)
aq=int32(uint32(ap)>>(uint(i)%32))
*_u8(a,uint32(l0)+9)=uint8(aq)
ar=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(ar)
as=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(as)
at= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(at)
au= *_i32(a,uint32(l1)+12)
av=int32(uint32(au)>>(uint(i)%32))
*_u8(a,uint32(l0)+13)=uint8(av)
aw=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(aw)
ax=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(ax)
ay= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(ay)
az= *_i32(a,uint32(l1)+16)
aA=int32(uint32(az)>>(uint(i)%32))
*_u8(a,uint32(l0)+17)=uint8(aA)
aB=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(aB)
aC=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(aC)
base.MemoryFill(m,l1,int32(0),int32(176))
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:y=w
goto d
e:D=l1+40
if e!=0{goto m
}
n:T= *_i32(a,uint32(l1)+172)
m.T0[T].(func(*base.Module,int32,int32))(m,l1,D)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if uint32(c^255)<uint32(d){goto o
}
F=e
p:n=F
G=0
goto f
m:base.MemoryCopy(m,D+c,int32(21275440),e)
goto n
a:return
o:j=e
q:V= *_i32(a,uint32(l1)+172)
m.T0[V].(func(*base.Module,int32,int32))(m,l1,j+21275440)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
E=j+128
if uint32(j+255)<uint32(d){j=E
goto q
}
F=E
goto p
g:base.MemoryCopy(m,G+k,n+21275440,H)
goto h
i:p=128-l
if p!=0{goto r
}
s:Y= *_i32(a,uint32(l1)+172)
m.T0[Y].(func(*base.Module,int32,int32))(m,l1,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
q=p
I=0
goto j
r:base.MemoryCopy(m,l+k,b+6,p)
goto s
k:base.MemoryCopy(m,I+k,b+6+q,J)
goto l
}
func Fn3411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,T,b,r,f,U,V,W,X,s,i,e,Y,Z,aa,c int32
var t,ab,ac,ad,g,ae,af,ag,ah,ai,aj,d,j,ak,h,al int32
var am,u,an,v,w,ao,x,y,ap,aq,ar,as,k,z,A,at int32
var B,C,au,D,av,aw,E,ax,ay,az,F,G,aA,aB,H,aC int32
var I,J,l,n,aD,aE,K,aF,L,N,p,aG,aH,aI,aJ,aK int32
var O,aL,aM,aN,aO,aP,P,aQ,aR,aS,Q,q,R,aT,aU,aV int32
var aW,S,aX,aY,aZ int32
var a0,a1 float64
var a2,a3 int64
_,_,_,_,_=aq,ax,aD,aJ,aV
o=0
T=m.G0
b=T-16
m.G0=b
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b))=o
r=4
f=l0+r
Fn3088(m,b+r,b,l1,l2,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+4)
*(*int32)(unsafe.Add(a,_consts[3]))=V
W= *_i32(a,uint32(l0)+4)
if 0<W{goto h
}
s= *_i32(a,uint32(l0)+8)
i=b+8
e=b+12
Y= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(b))
aa=m.G0
c=aa-128
m.G0=c
t=Fn35508(m,c- -64,Y,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(s))
ad= *_i32(a,uint32(ac)+96)
g=m.T0[ad].(func(*base.Module,int32,int32,int32,int32)int32)(m,s,t,i,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(f))
if 0<af{goto c
}
ag= *_i32(a,uint32(i))
ah=Fn11465(m,ag,16,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(e))=ah
aj= *_i32(a,uint32(i))
if 0<aj{goto i
}
if g==0{goto c
}
j:L= *_i32(a,uint32(g-4))
if L!=0{goto k
}
l:Fn33742(m,g-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c:aJ=Fn35521(m,t)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
m.G0=c+128
O= *_i32(a,uint32(b)+4)
if O!=0{goto m
}
n:aM= *_i32(a,uint32(f))
*(*int32)(unsafe.Add(a,_consts[3]))=aM
aN= *_i32(a,uint32(f))
if 0<aN{goto o
}
aP= *_i32(a,uint32(b)+8)
P=Fn13257(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l3)+8)=775
*_i32(a,uint32(l3))=P
Fn13263(m,P)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+8)
if 0<aS{goto p
}
d:aY= *_i32(a,uint32(b)+12)
Fn11415(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e:m.G0=b+16
return
a:return
h:Fn3104(m,l0,9062224)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l3)+8)=2
goto e
i:d=0
j=1
q:ak=2
*_u16(a,uint32(c)+4)=uint16(ak)
*_i32(a,uint32(c))=26254004
h=g+d*96
al= *_i32(a,uint32(h)+24)
switch al{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4,6:goto v
case 5:goto w
default:}
f:aD=Fn35521(m,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
K=d+1
aF= *_i32(a,uint32(i))
if K<aF{d=K
j=j+1
goto q
}
goto j
b: *_i32(a,uint32(l)+8)=n
goto f
g:l=J
n=5
goto b
r:aC= *_i32(a,uint32(e))
I=aC+d<<4
a1= *_f64(a,uint32(h)+8)
*_f64(a,uint32(I))=base.F64_div(a1,float64(1000))
J=I
goto g
v: *_i32(a,uint32(f))=1
G=j
x:aA= *_i32(a,uint32(e))
Fn13803(m,aA+d<<4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
H=G-1
if 0<H{G=H
goto x
}
goto f
u:ap= *_i32(a,uint32(h)+8)
aq=Fn35527(m,c,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(c)+16)
k=int32(*_i16(a,uint32(c)+4))
if k&2!=0{goto y
}
z=as
z:if k&17!=0{goto A
}
A=z
B:at= *_i32(a,uint32(c)+8)
if k<0{goto C
}
B=k>>5
D:C=Fn3090(m,A,B,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if C==0{goto E
}
az= *_i32(a,uint32(e))
F=az+d<<4
*_i32(a,uint32(F))=C
l=F
n=262
goto b
w:ao= *_i32(a,uint32(e))
x=4
y=ao+d<<(uint(x)%32)
a3= *_i64(a,uint32(h)+8)
*_i64(a,uint32(y))=a3
l=y
n=x
goto b
t:an= *_i32(a,uint32(e))
v=4
w=an+d<<(uint(v)%32)
a2=int64(*_i32(a,uint32(h)+8))
*_i64(a,uint32(w))=a2
l=w
n=v
goto b
s:am= *_i32(a,uint32(e))
u=am+d<<4
a0= *_f64(a,uint32(h)+8)
*_f64(a,uint32(u))=a0
J=u
goto g
y:z=c+6
goto z
A:A=0
goto B
C:B=at
goto D
E:D=j
F:av= *_i32(a,uint32(e))
Fn13803(m,av+d<<4)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
E=D-1
if 0<E{D=E
goto F
}
ax=Fn35521(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
k:N=96
p=L*N+g-N
G:aG=Fn32044(m,p)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=g{p=p-96
goto G
}
goto l
m:Fn11415(m,O)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto n
o:Fn3104(m,l0,9062186)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(l3)+8)=2
goto e
p:Q=0
q=Q
R=Q
H:aT= *_i32(a,uint32(l3))
aU= *_i32(a,uint32(b)+12)
aV=Fn13301(m,aT,aU+q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
S=R+1
aX= *_i32(a,uint32(b)+8)
if S<aX{q=q+16
R=S
goto H
}
goto d
goto d
}
func Fn3585(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,b,U,u,v,V,i,W,j,w,x,X,Y,Z,k,y int32
var z,aa,ab,ac,A,B,ad,ae,n,C,D,af,ag,o,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,p,E,f,e,l,as,F int32
var d,at,au,q,av,G,H,c,g,I,r,J,aw,ax,ay,az int32
var aA,h,K,L,aB,aC,aD,aE,aF,s,aG,N,aH,O,P,aI int32
var aJ,aK,aL,Q,aM,R,S,aN int32
var t,aO,aP,aQ,aR,aS int64
_,_,_=aw,aB,aI
T=m.G0
b=T-128
m.G0=b
Fn3096(m,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
t=0
*_i64(a,uint32(b)+104)=t
*_i64(a,uint32(b)+96)=t
*_i64(a,uint32(b)+16)=t
u=0
*_i32(a,uint32(b)+12)=u
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+124)=u
if uint32(v-5)<=4294967293{goto h
}
j=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w!=6{goto i
}
Z= *_i32(a,uint32(j))
*_i32(a,uint32(b)+116)=Z
e:k=l0- -64
y=int32(*_u8(a,uint32(l0)+72))
if y!=6{goto j
}
ac= *_i32(a,uint32(k))
*_i32(a,uint32(b)+112)=ac
f:A=l0+80
B=b+72
ad=Fn11608(m,A,b+24,B,b+124)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto k
}
Fn11603(m,B)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if v==3{goto d
}
o=l0+96
ah=int32(*_u8(a,uint32(l0)+104))
if ah==4{goto l
}
ai=Fn11526(m,o,b+16,4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto d
}
ak= *_i32(a,uint32(b)+124)
Fn11503(m,9,4,ak,0,o)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:m.G0=b+128
return
a:return
h:Fn11502(m,3,4)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
g:Fn11503(m,9,S,0,28,R)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto c
i:if w==4{goto m
}
x=1
X=Fn11533(m,j,b+116,b+104,x)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto e
}
R=j
S=x
goto g
m: *_i32(a,uint32(b)+116)=0
aO= *_i64(a,uint32(j))
*_i64(a,uint32(b)+104)=aO
goto e
j:if y==4{goto n
}
z=2
aa=Fn11533(m,k,b+112,b+96,z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{R=k
S=z
goto g
}
goto f
n: *_i32(a,uint32(b)+112)=0
aP= *_i64(a,uint32(k))
*_i64(a,uint32(b)+96)=aP
goto f
k:n= *_i32(a,uint32(b)+124)
if n!=0{goto o
}
C=9
p:if n!=0{goto q
}
D=12
r:Fn11503(m,C,3,n,D,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto c
o:C=2
goto p
q:D=0
goto r
d:am= *_i32(a,uint32(b)+116)
aR= *_i64(a,uint32(b)+104)
an=Fn3575(m,b+124,am,aR)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!= -1{goto s
}
t: *_i32(a,uint32(l1)+8)=2
goto c
l:aQ= *_i64(a,uint32(o))
*_i64(a,uint32(b)+16)=aQ
goto d
u:p= *_i32(a,uint32(b)+124)
E= *_i32(a,uint32(b)+120)
f=b+24
e= *_i32(a,uint32(b)+16)
l=b+12
if l==0{goto b
}
as= *_i32(a,uint32(l))
if 0<as{goto b
}
if 4<=e{goto v
}
F=1114112
if uint32(F)<=uint32(E){goto w
}
d=E
x:if uint32(d)<=uint32(p){goto b
}
at=Fn35373(m,l)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[4]))
av= *_i32(a,uint32(q)+12)
G=q+av
H= *_i32(a,uint32(G))
if H!=0{goto y
}
O=p
P=q
z:aI=Fn35382(m,P,O,d,2523,f,e)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:aK= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[3]))=aK
aL= *_i32(a,uint32(b)+12)
if 0<aL{goto A
}
*_i32(a,uint32(l1)+8)=3
goto c
s:ap= *_i32(a,uint32(b)+112)
aS= *_i64(a,uint32(b)+96)
aq=Fn3575(m,b+120,ap,aS)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!= -1{goto u
}
goto t
v: *_i32(a,uint32(l))=1
goto b
w:d=F
goto x
y:c=G+4
g=p
I=H
B:r= *_i32(a,uint32(c))
if uint32(g)<uint32(r){goto C
}
h=g
D:K= *_i32(a,uint32(c)+4)
if uint32(h)<=uint32(K){goto E
}
s=h
F:aG=int32(*_u16(a,uint32(c)+10))
N=I-1
if N!=0{c=c+aG
g=s
I=N
goto B
}
aH= *(*int32)(unsafe.Add(a,_consts[4]))
O=s
P=aH
goto z
C:J= *(*int32)(unsafe.Add(a,_consts[4]))
if uint32(d)<=uint32(r){goto G
}
ay=Fn35382(m,J,g,r,2523,f,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto b
}
aA= *_i32(a,uint32(c))
h=aA
goto D
G:aw=Fn35382(m,J,g,d,2523,f,e)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
E:L=K+1
if uint32(d)<=uint32(L){goto H
}
aD=Fn35384(m,c,h,L,f,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto b
}
aF= *_i32(a,uint32(c)+4)
s=aF+1
goto F
H:aB=Fn35384(m,c,h,d,f,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
A:Q=0
Fn3097(m,Q,Q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn4171(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,H,I,v,w,n,o,x,g,J,h,K,L,N,O,y int32
var P,Q,R,p,S,T,U,z,V,W,c,X,Y,Z,A,q int32
var r,B,i,aa,j,ab,ac,ad,ae,af,ag,C,ah,ai,aj,s int32
var ak,al,am,D,an,ao,d,ap,aq,ar,E,t,u,F,k,as int32
var l,at,au,b,av int32
var aw,e,ax,f int64
G=m.G0
H=m.G4
if G-H<65536{goto c
}
I=m.G0
m.G0=I-32
v=int32(*_u8(a,uint32(l1)))
switch v-45{case 0:goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16:goto e
case 17:goto f
default:}
if v==0{goto g
}
e:A= *_i32(a,uint32(l0)+72)
q= *_i32(a,uint32(l0)+68)
if uint32(A)<uint32(q+3){goto h
}
j=q
i:ab=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
*_u8(a,uint32(j)+2)=uint8(ab)
ac=int32(*(*uint16)(unsafe.Add(a,_consts[6])))
*_u16(a,uint32(j))=uint16(ac)
*_i32(a,uint32(l0)+68)=j+3
j: *_i32(a,uint32(l0))=3093
b=l1
b:av=m.G0
m.G0=av+32
return b
c:base.Wasm_trap_unreachable()
for{}
g:ad=int32(*_u8(a,uint32(l0)+128))
if ad==1{goto k
}
E= *_i32(a,uint32(l0)+72)
t= *_i32(a,uint32(l0)+68)
if uint32(E)<uint32(t+3){goto l
}
l=t
m:at=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
*_u8(a,uint32(l)+2)=uint8(at)
au=int32(*(*uint16)(unsafe.Add(a,_consts[6])))
*_u16(a,uint32(l))=uint16(au)
*_i32(a,uint32(l0)+68)=l+3
goto j
n: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
o: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
f: *_i32(a,uint32(l0))=3087
N= *_i32(a,uint32(l0)+44)
Fn3912(m,N,l1,17)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
y= *_i32(a,uint32(l0)+32)
aw= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(y)+16)=aw
P=int32(*_u8(a,uint32(l0)+120))
if P&16==0{goto p
}
p=y
q:S=int32(*_u8(a,uint32(p)+44))
if S&1!=0{goto r
}
z=p
s:V= *_i32(a,uint32(l0)+12)
W= *_i32(a,uint32(l0)+8)
c=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,l0,z,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto t
}
e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
Z= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=Z
b=l1+1
goto b
d:w= *_i32(a,uint32(l0)+72)
n= *_i32(a,uint32(l0)+68)
if uint32(w)<uint32(n+3){goto u
}
h=n
v:K=int32(*(*uint8)(unsafe.Add(a,_consts[5])))
*_u8(a,uint32(h)+2)=uint8(K)
L=int32(*(*uint16)(unsafe.Add(a,_consts[6])))
*_u16(a,uint32(h))=uint16(L)
*_i32(a,uint32(l0)+68)=h+3
*_i32(a,uint32(l0))=3096
b=l1+1
goto b
u:o= *_i32(a,uint32(l0)+64)
x=w-o+4099
g=Fn4328(m,o,x)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+64)=g
if g==0{goto o
}
*_i32(a,uint32(l0)+72)=g+x
h=g+(n-o)
goto v
a:return 0
p:Fn4163(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+32)
p=R
goto q
r:Fn4164(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0)+32)
z=U
goto s
t:Y= *_i32(a,uint32(l0)+124)
if Y==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
h:r= *_i32(a,uint32(l0)+64)
B=A-r+4099
i=Fn4328(m,r,B)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l0)+64)=i
if i==0{goto n
}
*_i32(a,uint32(l0)+72)=i+B
j=i+(q-r)
goto i
k:ae= *_i32(a,uint32(l0)+44)
af= *_i32(a,uint32(l0)+80)
Fn3912(m,ae,af,13)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
C= *_i32(a,uint32(l0)+32)
ax= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(C)+16)=ax
ah=int32(*_u8(a,uint32(l0)+120))
if ah&16==0{goto w
}
s=C
x:ak=int32(*_u8(a,uint32(s)+44))
if ak&1!=0{goto y
}
D=s
z:an= *_i32(a,uint32(l0)+12)
ao= *_i32(a,uint32(l0)+8)
d=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,l0,D,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto A
}
f=0
*_i64(a,uint32(d)+40)=f
*_i64(a,uint32(d)+32)=f
*_i64(a,uint32(d)+24)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d))=f
ar= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ar
b=l2
goto b
w:Fn4163(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+32)
s=aj
goto x
y:Fn4164(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+32)
D=am
goto z
A:aq= *_i32(a,uint32(l0)+124)
if aq==0{*_i32(a,uint32(l0)+124)=1
b=l2
goto b
}
b=l2
goto b
B: *_i32(a,uint32(l0)+124)=2
b=l2
goto b
l:u= *_i32(a,uint32(l0)+64)
F=E-u+4099
k=Fn4328(m,u,F)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l0)+64)=k
if k==0{goto B
}
*_i32(a,uint32(l0)+72)=k+F
l=k+(t-u)
goto m
}
func Fn4308(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,b,h,P,l,Q,R,u,S,T,U,v,w,V,n,W int32
var X,x,Y,Z,aa,y,ab,ac,e,i,j,o,ad,z,A,B int32
var d,p,ae,C,af,s,ag,ah,ai,aj,ak,D,al,am,an,ao int32
var E,ap,aq,q,ar,as,F,at,au,av,G,aw,ax,ay,az,aA int32
var aB,aC,aD,aE,aF,H,I,k,aG,t,J,aH,aI,r,aJ,aK int32
var K,aL,aM,aN,L,N,aO,aP,aQ,c int32
var f,aR,aS,aT,aU,aV,aW,g int64
O=m.G0
b=O-48
m.G0=b
h= *_i32(a,uint32(l1)+40)
P=int32(*_u8(a,uint32(l1)+44))
if P&1!=0{goto j
}
switch h-1{case 0:goto k
case 1:goto l
case 2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38:goto f
case 3:goto m
case 39:goto n
default:}
if h==101{goto o
}
if h!=181{goto f
}
ab=Fn4311(m,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
c=ab
a:m.G0=b+48
return c
p:aP=Fn4311(m,l0,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
c=aP
goto a
c:Fn4265(m,l0,l1,11)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
c=k
goto a
g:N=t-168
if 28<uint32(N){goto c
}
if int32(1)<<(uint(N)%32)&272629761!=0{c=k
goto a
}
goto c
d:c=0
goto a
j:switch h-40{case 0:goto q
case 1:goto r
default:}
if h==181{goto p
}
n= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(n))
X= *_i32(a,uint32(n)+8)
x= *_i32(a,uint32(W+X<<2-4))
Y= *_i32(a,uint32(x)+4)
if Y==41{goto s
}
t:Fn4265(m,l0,l1,23)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
c=1
goto a
q:w=1
Fn4265(m,l0,l1,w)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
c=w
goto a
r:l= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l))
R= *_i32(a,uint32(l)+8)
u= *_i32(a,uint32(Q+R<<2-4))
S= *_i32(a,uint32(u)+4)
if S==41{goto u
}
v:Fn4265(m,l0,l1,23)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
c=1
goto a
w:v= *_i32(a,uint32(l)+8)
if v==0{goto x
}
*_i32(a,uint32(l)+8)=v-1
x: *_i32(a,uint32(l0)+48)=3190
c=1
goto a
u:T= *_i32(a,uint32(u)+12)
if T==2{goto w
}
goto v
b:return 0
y:y= *_i32(a,uint32(n)+8)
if y==0{goto z
}
*_i32(a,uint32(n)+8)=y-1
z: *_i32(a,uint32(l0)+48)=3190
goto d
s:Z= *_i32(a,uint32(x)+12)
if Z==2{goto y
}
goto t
f:r= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(r))
aK= *_i32(a,uint32(r)+8)
K= *_i32(a,uint32(aJ+aK<<2-4))
aL= *_i32(a,uint32(K)+4)
if aL==41{goto A
}
B:Fn4265(m,l0,l1,23)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
c=1
goto a
k:aH=Fn4303(m,l0,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
c=aH
goto a
n:aC=Fn4268(m,l0,l1,2)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC==0{goto C
}
H= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(H)+8)
if I==0{goto D
}
*_i32(a,uint32(H)+8)=I-1
D:k=1
aG=int32(*_u8(a,uint32(l1)+44))
if aG&2==0{c=k
goto a
}
t= *_i32(a,uint32(l1)+40)
switch t-18{case 0,5,14,22,37:c=k
goto a
case 1,2,3,4,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,23,24,25,26,27,28,29,30,31,32,33,34,35,36:goto c
default:}
J=t-100
if 24<uint32(J){goto g
}
if int32(1)<<(uint(J)%32)&16810081==0{goto g
}
c=k
goto a
o:aA=Fn4303(m,l0,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
c=aA
goto a
m:aw=Fn4274(m,l0,l1,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if aw!=0{c=1
goto a
}
*_i32(a,uint32(l0)+60)=2
ay= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ay)+8)=0
az= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(az)+144)=3
c=1
goto a
l:f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
aR= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=aR
aS= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=aS
aT= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=aT
aU= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=aU
aV= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=aV
aW= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=aW
e= *_i32(a,uint32(l1)+16)
i= *_i32(a,uint32(l1)+20)
if uint32(i)<=uint32(e){d=e
p=e
goto e
}
j=e
o=e
E:ad=int32(*_u8(a,uint32(j)))
z=ad-9
if 23<uint32(z){d=j
p=o
goto e
}
if int32(1)<<(uint(z)%32)&8388627==0{d=j
p=o
goto e
}
A=1
B=j+A
if B!=i{j=B
o=o+A
goto E
}
d=i
p=i
e: *_i32(a,uint32(l1)+16)=d
ae= *_i32(a,uint32(l1))
C=ae+(p-e)
*_i32(a,uint32(l1))=C
if d!=i{goto F
}
G:s=0
H: *_i32(a,uint32(l0)+60)=s
if s!=0{goto I
}
aj= *_i32(a,uint32(b)+16)
ak= *_i32(a,uint32(b)+20)
if aj==ak{goto h
}
D=Fn4272(m,l0,b)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
*_i32(a,uint32(l0)+60)=D
if D==0{goto h
}
am= *_i32(a,uint32(l0)+60)
if am==0{goto J
}
K:an= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(an)+8)=0
ao= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ao)+144)=3
c=1
goto a
F:af= *_i32(a,uint32(b)+16)
if af!=d{*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+4)=C
goto G
}
g=0
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
s=0
goto H
I:ag= *_i32(a,uint32(l0)+60)
if ag==0{goto L
}
M:ah= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ah)+8)=0
ai= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ai)+144)=3
c=1
goto a
L: *_i32(a,uint32(l0)+60)=16
goto M
h:E=1
ap= *_i32(a,uint32(l1)+16)
aq= *_i32(a,uint32(l1)+20)
if ap==aq{c=E
goto a
}
q= *_i32(a,uint32(l0)+16)
ar= *_i32(a,uint32(q))
as= *_i32(a,uint32(q)+8)
F= *_i32(a,uint32(ar+as<<2-4))
at= *_i32(a,uint32(F)+4)
if at==41{goto N
}
O:Fn4265(m,l0,l1,23)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
c=E
goto a
J: *_i32(a,uint32(l0)+60)=16
goto K
P:G= *_i32(a,uint32(q)+8)
if G==0{goto Q
}
*_i32(a,uint32(q)+8)=G-1
Q: *_i32(a,uint32(l0)+48)=3190
goto d
N:au= *_i32(a,uint32(F)+12)
if au==2{goto P
}
goto O
C: *_i32(a,uint32(l0)+60)=2
aE= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aE)+8)=0
aF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aF)+144)=3
c=1
goto a
R:L= *_i32(a,uint32(r)+8)
if L==0{goto i
}
*_i32(a,uint32(r)+8)=L-1
i: *_i32(a,uint32(l0)+48)=3190
goto d
A:aM= *_i32(a,uint32(K)+12)
if aM==2{goto R
}
goto B
goto i
}
func Fn4423(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,r,af,s,ag,ah,C,D,ai,k,t,aj,ak,E,F,al int32
var u,G,H,I,J,K,am,h,L,v,N,O,P,an,ao,l int32
var n,b,ap,Q,aq,ar,as,at,d,o,c,au,av,R,aw,w int32
var e,p,ax,S,ay,az,aA,aB,aC,aD,f,aE,T,aF,aG,x int32
var y,aH,U,V,W,g,q,aI,X,aJ,aK,aL,aM,aN,i,aO int32
var Y,Z,aa,z,A,B,ab,ac,ad,ae,aP int32
j=0
r= *_i32(a,uint32(l0)+28)
if uint32(r-5)<=4294967292{goto k
}
s=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto l
}
C=1
D=Fn11520(m,s,C)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if D==0{Z=s
aa=C
goto f
}
k=D
m:t=l0- -64
aj=int32(*_u8(a,uint32(l0)+72))
if aj==6{goto n
}
E=2
F=Fn11520(m,t,E)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if F==0{Z=t
aa=E
goto f
}
u=F
o:if r==2{goto p
}
G=int32(*_u8(a,uint32(l0)+88))
if G==3{h=1
goto g
}
H=2
if G!=H{goto q
}
h=0
g:L=0
if r!=4{l=L
n=h
goto c
}
v=l0+96
N=int32(*_u8(a,uint32(l0)+104))
if N!=6{goto r
}
ao= *_i32(a,uint32(v))
l=ao
n=h
c:b=Fn4414(m,l,4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if b!=0{goto s
}
t:return
h:Fn11503(m,ae,ad,0,ac,ab)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
return
k:Fn11502(m,2,4)
a=m.M
af=m.ExcPending
if af==0{ab=j
ac=j
ad=j
ae=1
goto h
}
a:return
e:ab=z
ac=A
ad=B
ae=9
goto h
f:z=Z
A=4
B=aa
goto e
l:ah= *_i32(a,uint32(s))
k=ah
goto m
n:ak= *_i32(a,uint32(t))
u=ak
goto o
p:l=j
n=j
goto c
q:I=3
J=l0+80
K=Fn11523(m,J,I)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if K==2{z=J
A=H
B=I
goto e
}
h=base.B2i32(K!=0)
goto g
r:if N==1{l=L
n=h
goto c
}
O=4
P=Fn11520(m,v,O)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if P!=0{l=P
n=h
goto c
}
z=v
A=5
B=O
goto e
s:Q=(l2-2)& -3
if uint32(l2-3)<=1{goto u
}
as=Fn4417(m,k,u,b,0,base.B2i32(Q==0))
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=as
v:if uint32(d)<=4294967279{goto w
}
*_i32(a,uint32(l1)+8)=2
goto t
u:aq=Fn4420(m,base.B2i32(Q==0),k,u,0,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=aq
goto v
w:o=k+20
c= *_i32(a,uint32(k)+16)
if n!=0{goto x
}
if b==22922128{goto i
}
if uint32(d)<uint32(c){goto i
}
aF= *(*int32)(unsafe.Add(a,_consts[7]))
i=aF
d: *_i32(a,uint32(l1))=i
aO= *_i32(a,uint32(i)+4)
if aO&64!=0{goto y
}
Y=262
z: *_i32(a,uint32(l1)+8)=Y
return
x:if d!=0{goto A
}
B:au= *(*int32)(unsafe.Add(a,_consts[7]))
f=au
b: *_i32(a,uint32(l1))=f
aE= *_i32(a,uint32(f)+4)
if aE&64!=0{goto C
}
T=262
D: *_i32(a,uint32(l1)+8)=T
return
j:av= *_i32(a,uint32(b)+20)
R=av&7
if R!=0{goto E
}
aC=Fn4424(m,o,c,0,d,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=aC
goto b
A:if b==22922128{goto j
}
if c!=0{goto j
}
goto B
E:if c==0{goto F
}
w=R*d
if uint32(w)<uint32(c){goto G
}
e=c
H:if 2<=uint32(e){goto I
}
if w==0{goto J
}
aA=int32(*_u8(a,uint32(o)))
aB= *_i32(a,uint32(aA<<2)+uint32(_consts[8]))
f=aB
goto b
F:aw= *(*int32)(unsafe.Add(a,_consts[7]))
f=aw
goto b
G:e=w
goto H
I:p=Fn11465(m,e,1,24)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(p)+16)=e
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
S=p+20
if e!=0{goto K
}
L:ay=0
*_u8(a,uint32(e+S))=uint8(ay)
f=p
goto b
K:base.MemoryCopy(m,S,o,e)
goto L
J:az= *(*int32)(unsafe.Add(a,_consts[7]))
f=az
goto b
C:T=6
goto D
i:aG= *_i32(a,uint32(b)+20)
x=aG&7
if x!=0{goto M
}
aM=Fn4424(m,o,c,d,-1,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
i=aM
goto d
M:y=x*d
if uint32(c)<=uint32(y){goto N
}
U=y+o
V=0-x
W=c-y
if uint32(V)<uint32(W){goto O
}
g=W
P:if 2<=uint32(g){goto Q
}
aK=int32(*_u8(a,uint32(U)))
aL= *_i32(a,uint32(aK<<2)+uint32(_consts[8]))
i=aL
goto d
N:aH= *(*int32)(unsafe.Add(a,_consts[7]))
i=aH
goto d
O:g=V
goto P
Q:q=Fn11465(m,g,1,24)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(q)+16)=g
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
X=q+20
if g!=0{goto R
}
S:aJ=0
*_u8(a,uint32(g+X))=uint8(aJ)
i=q
goto d
R:base.MemoryCopy(m,X,U,g)
goto S
y:Y=6
goto z
}
func Fn4574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,B,f,v,d,h,w,p,e,C,D,x,i,E,F,g int32
var j,y,z,n,G,H,q,k,l,N,O,P,Q,I,J,r int32
var R,o,K,L,b,a,s,A,t int32
u= *(*int32)(unsafe.Add(c,uint32(l0)))
B= *(*int32)(unsafe.Add(c,uint32(l1)))
f=u+B
if B==0{goto c
}
if l3==0{goto c
}
v=l2
d=u
i:h=d+1
w=int32(*(*uint8)(unsafe.Add(c,uint32(d))))
p=base.I32_extend8_s(w)
if 0<=p{b=w
a=h
goto a
}
if 93<uint32((p+95)&255){goto d
}
if uint32(f)<=uint32(h){goto d
}
e=d+2
C=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if 93<uint32((C+95)&255){goto j
}
D=w*94+C
x=D-15295
i=D-15134
if uint32(i)<=298{goto k
}
if uint32(i-1289)<=93{goto l
}
if 7968<uint32(i){goto m
}
e:K=x<<1+22573120
n:L=int32(*(*uint16)(unsafe.Add(c,uint32(K))))
if L!=0{b=L
a=e
goto a
}
o:b= -1
a=e
a: *(*int32)(unsafe.Add(c,uint32(v)))=b
s=v+4
if uint32(f)<=uint32(a){A=s
t=a
goto f
}
if uint32(s)<uint32(l2+l3<<2){v=s
d=a
goto i
}
A=s
t=a
f: *(*int32)(unsafe.Add(c,uint32(l0)))=t
*(*int32)(unsafe.Add(c,uint32(l1)))=f-t
return(A-l2)>>2
c:A=l2
t=u
goto f
d:if p!= -114{goto g
}
if uint32(f)<=uint32(h){goto g
}
E=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if 63<=uint32((E+95)&255){goto p
}
F=E+65216
q:b=F
a=d+2
goto a
j:b= -1
a=e
goto a
m:if uint32(i)<=8056{goto o
}
b=i+49287
a=e
goto a
k:switch x-31{case 0:b=65340
a=e
goto a
case 1:goto r
case 2:goto s
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto e
case 29:goto t
case 49:goto u
case 50:goto v
default:}
if x!=137{goto e
}
b=65506
a=e
goto a
v:b=65505
a=e
goto a
u:b=65504
a=e
goto a
t:b=65293
a=e
goto a
s:b=8741
a=e
goto a
r:b=65374
a=e
goto a
l:K=i<<1+22653982
goto n
g:g= -1
if p!= -113{b=g
a=h
goto a
}
if uint32(f)<=uint32(h){b=g
a=h
goto a
}
if f==d+2{goto w
}
j=d+3
y=int32(*(*uint8)(unsafe.Add(c,uint32(d)+1)))
if 93<uint32((y+95)&255){b=g
a=j
goto a
}
z=int32(*(*uint8)(unsafe.Add(c,uint32(d)+2)))
if 93<uint32((z+95)&255){b=g
a=j
goto a
}
n=y*94+z-15134
if uint32(n)<=7371{goto x
}
if uint32(n-7869)<=187{goto y
}
if 8056<uint32(n){goto z
}
J=0
A:o=J
h:if o==166{goto B
}
if o==0{b=g
a=j
goto a
}
b=o
a=j
goto a
p:F= -1
goto q
w:b=g
a=f
goto a
x:G=int32(*(*uint16)(unsafe.Add(c,uint32(n<<1)+uint32(_consts[9]))))
if G==126{goto C
}
H=G
D:o=H&65535
goto h
C:H= -162
goto D
b:R=int32(*(*uint16)(unsafe.Add(c,uint32(r<<1)+uint32(_consts[10]))))
o=R
goto h
E:r=l-2
goto b
F:r=l-1
goto b
y:q=y<<8|z
k=23007264
l=3
G:N=int32(*(*uint16)(unsafe.Add(c,uint32(k))))
if N==q{goto H
}
O=int32(*(*uint16)(unsafe.Add(c,uint32(k+2))))
if q==O{goto E
}
P=int32(*(*uint16)(unsafe.Add(c,uint32(k+4))))
if q==P{goto F
}
Q=int32(*(*uint16)(unsafe.Add(c,uint32(k+6))))
if q==Q{r=l
goto b
}
I=l+4
if I!=391{k=k+8
l=I
goto G
}
b=g
a=j
goto a
H:r=l-3
goto b
z:J=n+50227
goto A
B:b=65508
a=j
goto a
}
func Fn5493(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,d,c,b,aS,j,S,aT,aU,T,aV,U,aW,V,W,s int32
var aX,X,I,f,aY,aZ,Y,k,Z,a0,a1,aa,a2,ab,a3,ac int32
var ad,t,a4,ae,J,l,a5,a6,a7,af,n,ag,a8,a9,ah,ba int32
var ai,bb,aj,ak,u,bc,al,K,v,o,am,bd,be,an,bf,ao int32
var bg,ap,aq,w,bh,ar,L,x,as,at,bi,bj,bk,au,av,y int32
var aw,ax,ay,bl,az,bm,bn,bo,bp,bq,aA,br,bs,aB,bt,bu int32
var p,aC,bv,bw,aD,bx,aE,by,aF,aG,z,bz,aH,N,g,bA int32
var bB,q,aI,bC,bD,aJ,bE,aK,bF,aL,aM,A,bG,aN,O,h int32
var bH,bI,aO,bJ,bK,bL,bM,aP,bN,bO,bP,bQ,bR,bS,P,aQ int32
var bT,aR,bU,bV,i int32
var B,bW,bX,bY,bZ,C,r,b0,b1,D,b2,b3,b4,E,b5,b6 int64
var F,b7,G,b8,b9,ca,cb,Q,cc,H,cd,ce,cf,cg,R int64
_,_,_=bt,bP,bU
e=m.G0
d=e+ -64
m.G0=d
c= *_i32(a,uint32(l0)+4)
b=Fn11470(m,1,64)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(d)+60)=0
*_i32(a,uint32(l2)+4)=b
*_i32(a,uint32(b))=c
*_i32(a,uint32(l2))=23286416
if l3!=0{goto F
}
bk=int32(*_u8(a,uint32(c)+48))
*_u8(a,uint32(b)+58)=uint8(bk)
au=0
av=b+58
G:y=au
aw=0
ax=av
ay=c+56
H:F= *_i64(a,uint32(ay))
*_i64(a,uint32(b)+48)=F
if 2147483648<=uint64(F){goto I
}
if y&base.B2i32(F!=0)!=0{goto J
}
if F!=0{goto K
}
L:if y==0{goto i
}
j:bq=0
*_u8(a,uint32(b)+58)=uint8(bq)
aA= *_i32(a,uint32(b)+12)
if aA!=0{goto M
}
N:bs= *_i32(a,uint32(c)+28)
aB=bs+1
*_i32(a,uint32(c)+28)=aB
*_i32(a,uint32(d)+16)=aB
bt=Fn13850(m,b+12,0,8432082,e+-48)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
k:bL=int32(*_u16(a,uint32(l2)+14))
bM=bL&65523
*_u16(a,uint32(l2)+14)=uint16(bM)
aP=1
O:bN=Fn5430(m,l2,l1,e+-4)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
switch bN+1{case 0:goto P
default:case 2:goto Q
}
bR=int32(*_u8(a,uint32(l1)+4))
if bR&64!=0{P=l1
goto l
}
bS= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bS+1
P=l1
l: *_i32(a,uint32(b)+20)=P
if aP!=0{goto R
}
aQ=1
bT= *_i32(a,uint32(c)+28)
aR=bT+aQ
*_i32(a,uint32(c)+28)=aR
*_i32(a,uint32(d))=aR
bU=Fn13850(m,b+16,0,8432068,d)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
i=aQ
b:m.G0=d- -64
return i
a:return 0
m: *_i32(a,uint32(l2)+88)=9095572
bJ=int32(*_u16(a,uint32(l2)+14))
bK=bJ&65523|4
*_u16(a,uint32(l2)+14)=uint16(bK)
aP=aO
goto O
n:b7=int64(*_u8(a,uint32(c)+32))
p= *_i32(a,uint32(l3))
G=20
aC=0
bv=int32(*_u8(a,uint32(p)+8))
if bv&4!=0{goto S
}
aE= *_i32(a,uint32(p)+16)
by= *_i32(a,uint32(p)+12)
aF= *_i32(a,uint32(aE+(by|base.I32_wrap_i64(G))<<2))
if aF== -1{N=aC
goto c
}
aG=aF
T:z=aG+aE
b9= *_i64(a,uint32(z)+16)
if b9!=G{goto o
}
bz= *_i32(a,uint32(z)+24)
if bz!=0{goto o
}
g=z
p:if g==0{Q=b7
goto q
}
bA=int32(*_u8(a,uint32(g)+8))
if bA==4{goto U
}
cb=Fn13641(m,g,0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Q=cb
q:cc=int64(*_u8(a,uint32(c)+33))
q= *_i32(a,uint32(l3))
H=1000
aI=0
bC=int32(*_u8(a,uint32(q)+8))
if bC&4!=0{goto V
}
aK= *_i32(a,uint32(q)+16)
bF= *_i32(a,uint32(q)+12)
aL= *_i32(a,uint32(aK+(bF|base.I32_wrap_i64(H))<<2))
if aL== -1{O=aI
goto d
}
aM=aL
W:A=aM+aK
ce= *_i64(a,uint32(A)+16)
if ce!=H{goto r
}
bG= *_i32(a,uint32(A)+24)
if bG!=0{goto r
}
h=A
s:if h==0{R=cc
goto t
}
bH=int32(*_u8(a,uint32(h)+8))
if bH==4{goto X
}
cg=Fn13641(m,h,0)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
R=cg
t:if Q==1{goto k
}
aO=base.B2i32(R==1)
goto m
u: *_i64(a,uint32(b)+48)=0
if C!=1{goto n
}
goto j
F:j= *_i32(a,uint32(l3))
B=10
S=0
aT=int32(*_u8(a,uint32(j)+8))
if aT&4!=0{goto Y
}
U= *_i32(a,uint32(j)+16)
aW= *_i32(a,uint32(j)+12)
V= *_i32(a,uint32(U+(aW|base.I32_wrap_i64(B))<<2))
if V== -1{I=S
goto e
}
W=V
Z:s=W+U
bX= *_i64(a,uint32(s)+16)
if bX!=B{goto v
}
aX= *_i32(a,uint32(s)+24)
if aX!=0{goto v
}
f=s
w:if f==0{C=0
goto x
}
aY=int32(*_u8(a,uint32(f)+8))
if aY==4{goto aa
}
bZ=Fn13641(m,f,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
C=bZ
x:r=1
Y=base.B2i32(C==r)
k= *_i32(a,uint32(l3))
Z=0
a0=int32(*_u8(a,uint32(k)+8))
if a0&4!=0{goto ab
}
ab= *_i32(a,uint32(k)+16)
a3= *_i32(a,uint32(k)+12)
ac= *_i32(a,uint32(ab+(a3|base.I32_wrap_i64(r))<<2))
if ac== -1{J=Z
goto f
}
ad=ac
ac:t=ad+ab
b1= *_i64(a,uint32(t)+16)
if b1!=r{goto y
}
a4= *_i32(a,uint32(t)+24)
if a4!=0{goto y
}
l=t
z:if l!=0{goto ad
}
ae:a7=int32(*_u8(a,uint32(c)+48))
*_u8(a,uint32(b)+58)=uint8(a7)
af=b+58
n= *_i32(a,uint32(l3))
D=1002
ag=0
a8=int32(*_u8(a,uint32(n)+8))
if a8&4!=0{goto af
}
ai= *_i32(a,uint32(n)+16)
bb= *_i32(a,uint32(n)+12)
aj= *_i32(a,uint32(ai+(bb|base.I32_wrap_i64(D))<<2))
if aj== -1{K=ag
goto g
}
ak=aj
ag:u=ak+ai
b3= *_i64(a,uint32(u)+16)
if b3!=D{goto A
}
bc= *_i32(a,uint32(u)+24)
if bc!=0{goto A
}
v=u
B:if v!=0{as=v
at=af
goto C
}
if l==0{au=Y
av=af
goto G
}
goto u
e:f=I
goto w
Y:bW=int64(*_u32(a,uint32(j)+20))
if uint64(B)<uint64(bW){goto ah
}
ai:f=0
goto w
ah:aU= *_i32(a,uint32(j)+16)
T=aU+base.I32_wrap_i64(B)<<4
aV=int32(*_u8(a,uint32(T)+8))
if aV!=0{I=T
goto e
}
goto ai
aj:I=S
goto e
v:X= *_i32(a,uint32(s)+12)
if X!= -1{W=X
goto Z
}
goto aj
aa:bY= *_i64(a,uint32(f))
C=bY
goto x
C:bi=Fn5354(m,e+-16,as)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto ak
}
y=Y
aw=1
ax=at
ay=e+ -16
goto H
al:b4= *_i64(a,uint32(d)+48)
*_u8(a,uint32(b)+58)=uint8(base.B2i32(b4==0))
o= *_i32(a,uint32(l3))
E=1002
am=0
bd=int32(*_u8(a,uint32(o)+8))
if bd&4!=0{goto am
}
ao= *_i32(a,uint32(o)+16)
bg= *_i32(a,uint32(o)+12)
ap= *_i32(a,uint32(ao+(bg|base.I32_wrap_i64(E))<<2))
if ap== -1{L=am
goto h
}
aq=ap
an:w=aq+ao
b6= *_i64(a,uint32(w)+16)
if b6!=E{goto D
}
bh= *_i32(a,uint32(w)+24)
if bh!=0{goto D
}
x=w
E:if x==0{goto u
}
as=x
at=b+58
goto C
f:l=J
goto z
ab:b0=int64(*_u32(a,uint32(k)+20))
if uint64(r)<uint64(b0){goto ao
}
ap:l=0
goto z
ao:a1= *_i32(a,uint32(k)+16)
aa=a1+base.I32_wrap_i64(r)<<4
a2=int32(*_u8(a,uint32(aa)+8))
if a2!=0{J=aa
goto f
}
goto ap
aq:J=Z
goto f
y:ae= *_i32(a,uint32(t)+12)
if ae!= -1{ad=ae
goto ac
}
goto aq
ad:a5=Fn5354(m,e+-16,l)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto al
}
goto ae
g:v=K
goto B
af:b2=int64(*_u32(a,uint32(n)+20))
if uint64(D)<uint64(b2){goto ar
}
as:v=0
goto B
ar:a9= *_i32(a,uint32(n)+16)
ah=a9+base.I32_wrap_i64(D)<<4
ba=int32(*_u8(a,uint32(ah)+8))
if ba!=0{K=ah
goto g
}
goto as
at:K=ag
goto g
A:al= *_i32(a,uint32(u)+12)
if al!= -1{ak=al
goto ag
}
goto at
h:x=L
goto E
am:b5=int64(*_u32(a,uint32(o)+20))
if uint64(E)<uint64(b5){goto au
}
av:x=0
goto E
au:be= *_i32(a,uint32(o)+16)
an=be+base.I32_wrap_i64(E)<<4
bf=int32(*_u8(a,uint32(an)+8))
if bf!=0{L=an
goto h
}
goto av
aw:L=am
goto h
D:ar= *_i32(a,uint32(w)+12)
if ar!= -1{aq=ar
goto an
}
goto aw
ak:i=0
goto b
I: *_i32(a,uint32(d)+32)=2147483647
Fn13880(m,9102075,e+-32)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
i=0
goto b
i:if l3!=0{goto n
}
bo=int32(*_u8(a,uint32(c)+32))
if bo!=0{goto k
}
bp=int32(*_u8(a,uint32(c)+33))
aO=bp
goto m
ax: *_i64(a,uint32(b)+48)=0
if y!=0{goto j
}
goto i
J:if aw==0{goto ax
}
az=0
Fn13880(m,9261054,az)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
i=az
goto b
K:bn=1
*_u8(a,uint32(ax))=uint8(bn)
goto L
M:Fn11415(m,aA)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto N
c:g=N
goto p
S:b8=int64(*_u32(a,uint32(p)+20))
if uint64(G)<uint64(b8){goto ay
}
az:g=0
goto p
ay:bw= *_i32(a,uint32(p)+16)
aD=bw+base.I32_wrap_i64(G)<<4
bx=int32(*_u8(a,uint32(aD)+8))
if bx!=0{N=aD
goto c
}
goto az
aA:N=aC
goto c
o:aH= *_i32(a,uint32(z)+12)
if aH!= -1{aG=aH
goto T
}
goto aA
U:ca= *_i64(a,uint32(g))
Q=ca
goto q
d:h=O
goto s
V:cd=int64(*_u32(a,uint32(q)+20))
if uint64(H)<uint64(cd){goto aB
}
aC:h=0
goto s
aB:bD= *_i32(a,uint32(q)+16)
aJ=bD+base.I32_wrap_i64(H)<<4
bE=int32(*_u8(a,uint32(aJ)+8))
if bE!=0{O=aJ
goto d
}
goto aC
aD:O=aI
goto d
r:aN= *_i32(a,uint32(A)+12)
if aN!= -1{aM=aN
goto W
}
goto aD
X:cf= *_i64(a,uint32(h))
R=cf
goto t
Q:bQ= *_i32(a,uint32(d)+60)
P=bQ
goto l
P:bP=Fn37985(m,l0+32,l2+8)
a=m.M
i=0
goto b
R:i=1
goto b
}
func Fn5538(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var R,b,u,S,v,T,U,V,f,g,W,w,X,x,h,i int32
var Y,y,Z,z,j,k,aa,A,ab,B,l,n,ac,C,ad,D int32
var E,ae,o,af,ag,p,ah,ai,q,aj,ak,F,al,am,d,an int32
var r,G,H,ao,I,J,ap,aq,ar,K,c,as,L,at,N,au int32
var O,e,av,aw,P,ax,Q,ay,s,az,aA,aB,aC,aD,t int32
R=m.G0
b=R-128
m.G0=b
u= *(*int32)(unsafe.Add(a,_consts[11]))
if u==0{goto d
}
if l1!=24{goto d
}
S=int32(*_u8(a,uint32(u)))
if S==0{goto d
}
v=Fn5537(m,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if v==0{goto h
}
Fn11415(m,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d:V= *_i32(a,uint32(l0)+28)
if V==0{goto i
}
*_i32(a,uint32(b)+40)=4
*_i64(a,uint32(b)+32)=base.I64_extend_i32_s(l1)
if l2!=0{goto j
}
x=1
k: *_i32(a,uint32(b)+56)=x
if l3!=0{goto l
}
z=1
m: *_i32(a,uint32(b)+72)=z
if l4!=0{goto n
}
B=1
o: *_i32(a,uint32(b)+88)=B
if l5!=0{goto p
}
D=1
q: *_i32(a,uint32(b)+104)=D
E= *_i32(a,uint32(l0)+28)
ae=int32(*_u8(a,uint32(E)+6))
if ae&4==0{q=E
goto e
}
o=Fn11446(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+28)
base.MemoryCopy(m,o,ag,int32(156))
p= *_i32(a,uint32(o)+8)
ah=int32(*_u8(a,uint32(p)+4))
if ah&64!=0{q=o
goto e
}
ai= *_i32(a,uint32(p))
*_i32(a,uint32(p))=ai+1
q=o
e:aj= *_i32(a,uint32(l0)+40)
ak= *_i32(a,uint32(l0)+36)
F=0
Fn12023(m,q,aj,ak,b+112,5,b+32,F,F)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*_u8(a,uint32(b)+120))
switch am{case 0:s=1
goto f
default:case 4:goto r
}
d=Fn12010(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
r=b+112
G=int32(*_u8(a,uint32(r)+8))
if G==10{goto s
}
I=r
J=G
t:switch J&255-2{case 0:goto u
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
default:K=8793884
}
J:c=K
b: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=d+20
Fn13878(m,9054394,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
L= *_i32(a,uint32(d)+4)
if L&64!=0{goto c
}
at= *_i32(a,uint32(d))
N=at-1
*_i32(a,uint32(d))=N
if N!=0{goto c
}
if L&128!=0{goto K
}
Fn11415(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c:s=1
f:Fn13803(m,b+112)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn13803(m,b+48)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn13803(m,b+80)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn13803(m,b+96)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
t=s
g:m.G0=b+128
return t
a:return 0
h:t=1
goto g
i:t=0
goto g
j:f=Fn37997(m,l2)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
w=g+20
if f!=0{goto L
}
M:X=0
*_u8(a,uint32(f+w))=uint8(X)
*_i32(a,uint32(b)+48)=g
x=262
goto k
L:base.MemoryCopy(m,w,l2,f)
goto M
l:h=Fn37997(m,l3)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
y=i+20
if h!=0{goto N
}
O:Z=0
*_u8(a,uint32(h+y))=uint8(Z)
*_i32(a,uint32(b)+64)=i
z=262
goto m
N:base.MemoryCopy(m,y,l3,h)
goto O
n:j=Fn37997(m,l4)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
A=k+20
if j!=0{goto P
}
Q:ab=0
*_u8(a,uint32(j+A))=uint8(ab)
*_i32(a,uint32(b)+80)=k
B=262
goto o
P:base.MemoryCopy(m,A,l4,j)
goto Q
p:l=Fn37997(m,l5)
a=m.M
n=Fn11462(m,(l+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(n)+16)=l
*_i64(a,uint32(n)+8)=0
*_i64(a,uint32(n))=94489280513
C=n+20
if l!=0{goto R
}
S:ad=0
*_u8(a,uint32(l+C))=uint8(ad)
*_i32(a,uint32(b)+96)=n
D=262
goto q
R:base.MemoryCopy(m,C,l5,l)
goto S
r:O= *_i32(a,uint32(b)+112)
if uint32(O)<3{s=O
goto f
}
e=Fn12010(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+16)=e+20
Fn13880(m,9295435,b+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
P= *_i32(a,uint32(e)+4)
if P&64!=0{goto c
}
ax= *_i32(a,uint32(e))
Q=ax-1
*_i32(a,uint32(e))=Q
if Q!=0{goto c
}
if P&128!=0{goto T
}
Fn11415(m,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
H:K=8787396
goto J
v:c=8879606
goto b
u:c=8905609
goto b
C:base.Wasm_trap_unreachable()
for{}
I:c=8524527
goto b
G:c=9023364
goto b
F:c=9017202
goto b
z:c=8423666
goto b
E:c=8952703
goto b
D:c=8952984
goto b
B:c=8987399
goto b
y:c=8850815
goto b
x:c=8524692
goto b
w:c=8482294
goto b
A:ap= *_i32(a,uint32(I))
aq= *_i32(a,uint32(ap)+16)
ar= *_i32(a,uint32(aq)+4)
c=ar+20
goto b
s:H= *_i32(a,uint32(r))
ao=int32(*_u8(a,uint32(H)+16))
I=H+8
J=ao
goto t
K:Fn38023(m,d)
a=m.M
goto c
T:Fn38023(m,e)
a=m.M
goto c
}
func Fn5737(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,b,ag,ah,ai,G,s,H,t,u,aj,I,ak,e,h,i int32
var al,am,J,f,an,ao,v,ap,aq,ar,as,at,au,av,K,aw int32
var j,k,ax,L,ay,N,az,aA,O,aB,P,aC,c,aD,w,aE int32
var Q,x,R,l,n,S,aF,aG,T,y,U,z,o,aH,aI,aJ int32
var A,aK,V,B,W,p,q,X,aL,aM,Y,C,Z,D,r,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aa,aV,aW,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,d,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,g int32
var bh,bi,bj,ab,bk,bl,bm,ac,bn int32
var ad,bo,bp,E,bq,ae,br,bs,F,bt int64
_,_,_,_,_,_,_,_,_=as,aD,aJ,aR,aZ,a3,bf,bo,br
af=m.G0
b=af-112
m.G0=b
ag= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+76)=b+96
*_i32(a,uint32(b)+72)=b+104
*_i32(a,uint32(b)+68)=b+100
*_i32(a,uint32(b)+64)=b+108
ah=Fn11538(m,ag,8689585,b- -64)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah== -1{goto b
}
G= *(*int32)(unsafe.Add(a,_consts[12]))
if G!=0{e=G
goto f
}
s=0
H= *(*int32)(unsafe.Add(a,_consts[13]))
if H==s{e=s
goto f
}
t=H
p:u= *_i32(a,uint32(t)+12)
if u!=0{goto q
}
r:I= *_i32(a,uint32(t)+32)
if I!=0{t=I
goto p
}
e=s
f:if e==0{goto s
}
h= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+88)=0
i=e+20
if uint32(h)<8{j=h
k=i
goto c
}
al= *_i32(a,uint32(i))
am= *_i32(a,uint32(e+23))
if al^1918986352|(am^791624306)!=0{j=h
k=i
goto c
}
J=0
f=Fn5851(m,i,h,J,2,J)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if f==0{j=h
k=i
goto c
}
ao= *_i32(a,uint32(b)+100)
if uint32(ao)<8{c=f
goto g
}
v= *_i32(a,uint32(b)+108)
ap= *_i32(a,uint32(v))
aq= *_i32(a,uint32(v+3))
if ap^1918986352|(aq^791624306)!=0{c=f
goto g
}
*_i32(a,uint32(b)+48)=v
ar= *(*int32)(unsafe.Add(a,_consts[14]))
as=Fn11991(m,ar,0,9591106,b+48)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=int32(*_u8(a,uint32(f)+4))
if au&64!=0{goto b
}
av= *_i32(a,uint32(f))
K=av-1
*_i32(a,uint32(f))=K
if K!=0{goto b
}
Fn11415(m,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:m.G0=b+112
return
a:return
d:a5= *_i32(a,uint32(b)+92)
a6= *_i32(a,uint32(b)+104)
a7= *_i32(a,uint32(b)+96)
a8= *_i32(a,uint32(b)+108)
a9= *_i32(a,uint32(b)+100)
ba=Fn5890(m,a5,a6,a7,a8,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba!=0{goto t
}
j:g= *_i32(a,uint32(b)+88)
if g==0{goto e
}
bh= *_i32(a,uint32(b)+108)
if bh!=g+20{goto e
}
bi=int32(*_u8(a,uint32(g)+4))
if bi&64!=0{goto e
}
bj= *_i32(a,uint32(g))
ab=bj-1
*_i32(a,uint32(g))=ab
if ab!=0{goto e
}
Fn11415(m,g)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
e:if d==0{goto b
}
bl=int32(*_u8(a,uint32(d)+4))
if bl&64!=0{goto b
}
bm= *_i32(a,uint32(d))
ac=bm-1
*_i32(a,uint32(d))=ac
if ac!=0{goto b
}
Fn11415(m,d)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
u:a2= *_i32(a,uint32(N))
*_i32(a,uint32(b)+92)=a2
a3=Fn5895(m,b+92)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d=0
goto d
v:a1= *_i32(a,uint32(L))
*_i32(a,uint32(b)+92)=a1
d=0
goto d
w:aW= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b))=aW
aX= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+4)=aX
aY= *(*int32)(unsafe.Add(a,_consts[14]))
aZ=Fn11991(m,aY,0,9059417,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
g:aD=27992512
ad= *_i64(a,uint32(c)+8)
if ad==0{goto x
}
E=ad
y:w= *(*int32)(unsafe.Add(a,_consts[15]))
aE= *(*int32)(unsafe.Add(a,_consts[16]))
Q= *_i32(a,uint32(w+(aE|base.I32_wrap_i64(E))<<2))
if Q== -1{goto z
}
x=Q+w
R= *_i32(a,uint32(x)+24)
if R==c{z=x
goto k
}
l=x
n=R
A:bq= *_i64(a,uint32(l)+16)
if bq!=E{goto h
}
if n==0{goto h
}
S= *_i32(a,uint32(n)+16)
aF= *_i32(a,uint32(c)+16)
if S!=aF{goto h
}
aG=Fn37983(m,n+20,c+20,S)
a=m.M
if aG==0{z=l
goto k
}
h:T= *_i32(a,uint32(l)+12)
if T== -1{goto B
}
y=T+w
U= *_i32(a,uint32(y)+24)
if U!=c{l=y
n=U
goto A
}
z=y
k:o=z
l:if o!=0{goto C
}
*_i32(a,uint32(b)+92)=0
aI=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if aI!=1{goto m
}
aJ=27992888
ae= *_i64(a,uint32(c)+8)
if ae==0{goto D
}
F=ae
E:A= *(*int32)(unsafe.Add(a,_consts[18]))
aK= *(*int32)(unsafe.Add(a,_consts[19]))
V= *_i32(a,uint32(A+(aK|base.I32_wrap_i64(F))<<2))
if V== -1{goto F
}
B=V+A
W= *_i32(a,uint32(B)+24)
if W==c{D=B
goto n
}
p=B
q=W
G:bt= *_i64(a,uint32(p)+16)
if bt!=F{goto i
}
if q==0{goto i
}
X= *_i32(a,uint32(q)+16)
aL= *_i32(a,uint32(c)+16)
if X!=aL{goto i
}
aM=Fn37983(m,q+20,c+20,X)
a=m.M
if aM==0{D=p
goto n
}
i:Y= *_i32(a,uint32(p)+12)
if Y== -1{goto H
}
C=Y+A
Z= *_i32(a,uint32(C)+24)
if Z!=c{p=C
q=Z
goto G
}
D=C
n:r=D
o:if r==0{goto I
}
aN= *_i32(a,uint32(r))
*_i32(a,uint32(b)+92)=aN
aO=Fn5895(m,b+92)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{d=c
goto d
}
m: *_i32(a,uint32(b)+16)=c
aQ= *(*int32)(unsafe.Add(a,_consts[14]))
aR=Fn11991(m,aQ,0,8477355,b+16)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(c)+4))
if aT&64!=0{goto b
}
aU= *_i32(a,uint32(c))
aa=aU-1
*_i32(a,uint32(c))=aa
if aa!=0{goto b
}
Fn11415(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
c:ax=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if ax&8==0{goto J
}
K:ay=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if ay==1{goto L
}
M:az= *_i32(a,uint32(b)+108)
aA= *_i32(a,uint32(b)+100)
O=Fn5851(m,az,aA,b+88,2,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if O==0{goto w
}
P= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+108)=P+20
aC= *_i32(a,uint32(P)+16)
*_i32(a,uint32(b)+100)=aC
c=O
goto g
N:ak= *_i32(a,uint32(u)+104)
e=ak
goto f
q:aj=int32(*_u8(a,uint32(u)))
if aj!=1{goto N
}
goto r
s: *_i32(a,uint32(b)+88)=0
j=0
k=9844351
goto c
J:L=Fn13251(m,27992512,k,j)
a=m.M
if L!=0{goto v
}
*_i32(a,uint32(b)+92)=0
goto K
L:N=Fn13251(m,27992888,k,j)
a=m.M
if N!=0{goto u
}
*_i32(a,uint32(b)+92)=0
goto M
x:bo=Fn13772(m,c)
a=m.M
bp= *_i64(a,uint32(c)+8)
E=bp
goto y
z:o=0
goto l
B:o=0
goto l
C:aH= *_i32(a,uint32(o))
*_i32(a,uint32(b)+92)=aH
d=c
goto d
D:br=Fn13772(m,c)
a=m.M
bs= *_i64(a,uint32(c)+8)
F=bs
goto E
F:r=0
goto o
H:r=0
goto o
I: *_i32(a,uint32(b)+92)=0
goto m
t:bc= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+32)=bc
bd= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+36)=bd
*_i32(a,uint32(b)+40)=d
be= *(*int32)(unsafe.Add(a,_consts[14]))
bf=Fn11991(m,be,0,9063436,b+32)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto j
goto j
}
func Fn5840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var n,J,b,d,K,w,x,L,N,O,y,P,Q,R,S,T int32
var U,V,W,X,Y,g,h,Z,aa,z,ab,A,ac,ad,ae,o int32
var B,p,af,C,i,j,q,ag,ah,e,D,ai,k,r,E,F int32
var aj,ak,al,s,t,am,an,f,G,ao,l,u,H,I,ap,aq int32
var ar,v,as,at,c int32
_,_,_,_,_,_=S,U,Z,ad,ak,aq
n=0
J=m.G0
b=J-80
m.G0=b
*_i32(a,uint32(l5))=n
*_i32(a,uint32(b)+64)=n
d=l0+20
K= *_i32(a,uint32(l0)+16)
w=1
x=l2^w
L=Fn5841(m,d,K,b+76,b+68,x,n,w)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto g
}
O= *_i32(a,uint32(l0)+16)
y=1
P=Fn5841(m,d,O,b+76,b+68,x,y,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!= -1{goto g
}
R= *_i32(a,uint32(b)+68)
if R== -2{goto k
}
*_i32(a,uint32(b)+48)=d
U=Fn13850(m,l5,0,8456041,b+48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c= -1
b:m.G0=b+80
return c
g:W= *_i32(a,uint32(l0)+16)
X=Fn5842(m,d,W,l1,l2,l3,b- -64,b+72)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto l
}
C= *_i32(a,uint32(b)+72)
if C!=0{goto m
}
i= *_i32(a,uint32(b)+68)
if uint32(i)<4{goto c
}
j= *_i32(a,uint32(b)+76)
q=Fn37982(m,j,122,i)
a=m.M
if q==0{goto d
}
if i+j-q<2{goto d
}
ag=int32(*_u16(a,uint32(q)+1))
if ag!=28777{goto d
}
ah=m.G0
e=ah-16
m.G0=e
D=Fn5843(m,l0,l1,l2,l3,e+12,l5)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if D!= -1{goto n
}
o:s= -1
h:m.G0=e+16
c=s
goto b
a:return 0
k: *_i32(a,uint32(b)+32)=d
S=Fn13850(m,l5,0,8592227,b+32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c= -1
goto b
l:g= *_i32(a,uint32(b)+64)
*_i32(a,uint32(l4))=g
h=int32(*_u16(a,uint32(g)+268))
if h&224==128{goto p
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if h&96==0{goto e
}
if h&128!=0{goto e
}
if z&1==0{goto e
}
ab=Fn13251(m,g+40,8693447,14)
a=m.M
if ab!=0{goto q
}
*_i32(a,uint32(b)+16)=d
ad=Fn13850(m,l5,0,8878253,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c= -1
goto b
p: *_i32(a,uint32(b))=d
Z=Fn13850(m,l5,0,8579533,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c= -1
goto b
f:af=p|4
*_u16(a,uint32(g)+268)=uint16(af)
c=0
goto b
i:B=0
if o&128==B{c=B
goto b
}
p=o
goto f
e:if z&1==0{p=h
goto f
}
o=h
goto i
q:A=int32(*_u16(a,uint32(g)+268))
ac=int32(*(*uint8)(unsafe.Add(a,_consts[21])))
if ac!=0{o=A
goto i
}
p=A
goto f
m: *_i32(a,uint32(l5))=C
c= -1
goto b
c:as=Fn5843(m,l0,l1,l2,l3,l4,l5)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c=as
goto b
d:t=Fn37982(m,j,116,i)
a=m.M
if t==0{goto c
}
if i+j-t<2{goto c
}
am=int32(*_u16(a,uint32(t)+1))
if am!=29281{goto c
}
an=m.G0
f=an-16
m.G0=f
G=Fn5843(m,l0,l1,l2,l3,f+12,l5)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if G!= -1{goto r
}
s:v= -1
j:m.G0=f+16
c=v
goto b
n:k= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l4))=k
r=int32(*_u16(a,uint32(k)+268))
if l2!=0{goto t
}
E=0
u:F=r&65407|E
*_u16(a,uint32(k)+268)=uint16(F)
if r&32!=0{s=D
goto h
}
if r&8!=0{goto v
}
*_i32(a,uint32(e))=l0+20
ak=Fn13850(m,l5,4096,8683385,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto o
t:E=128
goto u
v:aj=F&65439|32
*_u16(a,uint32(k)+268)=uint16(aj)
s=0
goto h
r:l= *_i32(a,uint32(f)+12)
*_i32(a,uint32(l4))=l
u=int32(*_u16(a,uint32(l)+268))
if l2!=0{goto w
}
H=0
x:I=u&65407|H
*_u16(a,uint32(l)+268)=uint16(I)
if u&64!=0{v=G
goto j
}
if u&8!=0{goto y
}
*_i32(a,uint32(f))=l0+20
aq=Fn13850(m,l5,4096,8683263,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto s
w:H=128
goto x
y:ap=I&65439|64
*_u16(a,uint32(l)+268)=uint16(ap)
v=0
goto j
}
func Fn5890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var D,aj,b,i,x,y,k,g,z,ak,al,am,c,e,an,E int32
var F,G,ao,H,I,ap,aq,J,K,L,s,t,ar,N,O,q int32
var A,as,at,au,av,aw,P,Q,u,R,S,T,n,o,ax,U int32
var V,ay,l,W,X,az,Y,Z,B,aA,aB,aa,aC,aD,ab,aE int32
var aF,aG,v,aH,aI,aJ,aK,aL,p,ac,aM,aN,aO,aP,r,f int32
var aQ,ad,aR,ae,aS,aT,aU,aV,af,ag,C,ah,aW,aX,aY,aZ int32
var a0,a1,d,w,a2,a3,a4,a5,a6,ai,a7,a8,h int32
var j,a9,ba,bb,bc,bd,be,bf,bg,bh int64
_=ar
D=0
aj=m.G0
b=aj-272
m.G0=b
*_i32(a,uint32(b)+248)=l4
*_i32(a,uint32(b)+252)=l3
j=0
*_i64(a,uint32(b)+216)=j
*_i64(a,uint32(b)+224)=j
*_i64(a,uint32(b)+232)=j
*_i32(a,uint32(b)+240)=D
*_i64(a,uint32(b)+176)=j
*_i64(a,uint32(b)+184)=j
*_i64(a,uint32(b)+192)=j
*_i64(a,uint32(b)+200)=j
*_i32(a,uint32(b)+208)=D
*_i64(a,uint32(b)+160)=j
*_i64(a,uint32(b)+166)=j
i= -1
x=b+252
y=b+248
k=b+12
g= *_i32(a,uint32(x))
z= *_i32(a,uint32(y))
switch z-1{case 0:goto p
case 1:goto q
default:}
g:c=g
d:e=int32(*_u8(a,uint32(c)))
if uint32(e)<=91{goto r
}
if 236<uint32(e){goto s
}
if 193<uint32(e){goto t
}
if e==92{goto u
}
if base.I32_extend8_s(e)<0{goto b
}
h:c=c+1
goto d
c:m.G0=b+272
return h
e:if 1<uint32(l){h=i
goto c
}
W= *_i32(a,uint32(b)+248)
if W==0{goto i
}
X= *_i32(a,uint32(b)+252)
az=int32(*_u8(a,uint32(X)))
Y=base.B2i32(az==47)
Z=W-Y
if uint32(Z)<5{goto i
}
B=X+Y
aA= *_i32(a,uint32(B))
aB=int32(*_u8(a,uint32(B+4)))
if aA^1634234414|(aB^114)!=0{goto i
}
if Z==5{h=i
goto c
}
aa=int32(*_u8(a,uint32(B)+5))
if aa==47{h=i
goto c
}
if aa==92{h=i
goto c
}
i:if 8<=uint32(l2){goto v
}
w:ab=Fn10879(m,l1,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if ab==0{goto x
}
v=ab
y:aH=Fn10881(m,v)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{p=v
goto l
}
Fn11415(m,v)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
h=i
goto c
q:al=int32(*_u8(a,uint32(g)))
if al!=46{goto g
}
am=int32(*_u8(a,uint32(g)+1))
if am!=46{goto g
}
*_i32(a,uint32(k))=8989741
l=3
goto e
p:ak=int32(*_u8(a,uint32(g)))
if ak!=46{goto g
}
*_i32(a,uint32(k))=8989713
l=4
goto e
z: *_i32(a,uint32(k))=8660619
l=7
goto e
b:goto z
m:V=U+c
ay=int32(*_i8(a,uint32(V)+1))
if-64<=ay{goto b
}
c=V+2
goto d
j:ax=int32(*_i8(a,uint32(c)+2))
if-64<=ax{goto b
}
U=2
goto m
k:U=1
goto m
f: *_i32(a,uint32(k))=o
l=n
goto e
A:P=4
Q=8989713
u=int32(*_u8(a,uint32(c)+2))
if u==0{n=P
o=Q
goto f
}
if uint32(u)<46{c=q
goto d
}
if u!=46{goto B
}
R=3
S=8989741
T=int32(*_u8(a,uint32(c)+3))
if T==47{n=R
o=S
goto f
}
if T!=0{c=q
goto d
}
n=R
o=S
goto f
C:aw=int32(*_i8(a,uint32(c)+1))
if-64<=aw{goto b
}
goto j
D:av=int32(*_u8(a,uint32(c)+1))
if 48<=uint32((av+112)&255){goto b
}
goto j
E:au=int32(*_i8(a,uint32(c)+1))
if-96<=au{goto b
}
goto k
n:at=int32(*_i8(a,uint32(c)+1))
if-64<=at{goto b
}
goto k
F:as=int32(*_i8(a,uint32(c)+1))
if-64<=as{goto b
}
c=c+2
goto d
G:q=c+1
A=int32(*_u8(a,uint32(c)+1))
if uint32(A)<46{c=q
goto d
}
if A==46{goto A
}
if 48<=uint32(A){c=q
goto d
}
*_i32(a,uint32(k))=8829350
l=2
goto e
H:aq=int32(*_u8(a,uint32(g)))
if aq==47{goto I
}
s=g
t=z
J:ar=base.B2i32(s^-1+(c+1)==t)
if s^-1+(c+1)==t{goto K
}
N=8660619
L: *_i32(a,uint32(k))=N
if s^-1+(c+1)==t{goto M
}
O=7
N:l=O
goto e
s:if uint32(e)<=240{goto O
}
if uint32(e)<244{goto C
}
H=7
I=8660619
if e!=244{n=H
o=I
goto f
}
ap=int32(*_i8(a,uint32(c)+1))
if-112<=ap{n=H
o=I
goto f
}
goto j
t:if uint32(e)<224{goto F
}
if e!=224{goto n
}
ao=int32(*_u8(a,uint32(c)+1))
if ao&224!=160{goto b
}
goto k
r:if uint32(e)<=41{goto P
}
if uint32(e)<=47{goto Q
}
if e!=63{goto h
}
an=int32(*_u8(a,uint32(g)))
if an==47{goto R
}
F=g
S: *_i32(a,uint32(y))=F^ -1+(c+1)
G=0
*_i32(a,uint32(k))=G
l=G
goto e
P:if uint32(e)<=12{goto T
}
if uint32(e)<26{goto b
}
goto h
T:if e==0{goto H
}
goto b
Q:switch e-42{case 0:n=6
o=8682449
goto f
default:goto h
case 5:goto G
}
R:E=g+1
*_i32(a,uint32(x))=E
F=E
goto S
u: *_i32(a,uint32(k))=8829299
l=5
goto e
O:switch e-237{case 0:goto E
default:goto n
case 3:goto D
}
I:J=1
K=z-J
*_i32(a,uint32(y))=K
L=g+J
*_i32(a,uint32(x))=L
s=L
t=K
goto J
K:N=0
goto L
M:O=1
goto N
B:if 48<=uint32(u){c=q
goto d
}
n=P
o=Q
goto f
l:ac=0
aM=Fn11238(m,p,ac,b+16,ac)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto U
}
aP= *_i32(a,uint32(b)+252)
r= *_i32(a,uint32(b)+248)
f=Fn11462(m,(r+28)&-8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(f)+16)=r
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
ad=f+20
if r!=0{goto V
}
W:aR=0
*_u8(a,uint32(r+ad))=uint8(aR)
ae= *_i32(a,uint32(b)+40)
if ae&16384!=0{goto X
}
aV= *_i32(a,uint32(b)+64)
af=ae
ag=17
C=aV
Y: *_i32(a,uint32(b)+264)=13
*_i32(a,uint32(b)+256)=0
ah=Fn13284(m,l0+40,f,b+256)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if ah!=0{goto Z
}
Fn11415(m,p)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=int32(*_u8(a,uint32(f)+4))
if a5&64!=0{h=i
goto c
}
a6= *_i32(a,uint32(f))
ai=a6-1
*_i32(a,uint32(f))=ai
if ai==0{goto o
}
h=i
goto c
aa:aK=Fn11472(m,l1,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
p=aK
goto l
v:aC= *_i32(a,uint32(l1))
aD= *_i32(a,uint32(l1+3))
if aC^1918986352|(aD^791624306)==0{goto aa
}
goto w
a:return 0
x:aF=Fn11472(m,l1,l2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
v=aF
goto y
U:Fn11415(m,p)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
h=i
goto c
V:base.MemoryCopy(m,ad,aP,r)
goto W
o:Fn11415(m,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
h=i
goto c
ab:Fn11415(m,p)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto o
X: *_i32(a,uint32(b)+264)=13
*_i32(a,uint32(b)+256)=f
aS=Fn13284(m,l0+152,f,b+256)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto ab
}
aU= *_i32(a,uint32(b)+40)
af=aU
ag=25
C=0
goto Y
Z:aX=int32(*_u8(a,uint32(l0)+44))
if aX&128!=0{goto ac
}
a0=Fn11445(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d=a0
ad: *_i32(a,uint32(ah))=d
*_i32(a,uint32(d)+16)=af
w=0
*_i32(a,uint32(d)+12)=w
*_i32(a,uint32(d)+8)=C
*_i32(a,uint32(d)+4)=w
*_i32(a,uint32(d))=C
a9= *_i64(a,uint32(b)+216)
*_i64(a,uint32(d)+20)=a9
ba= *_i64(a,uint32(b)+224)
*_i64(a,uint32(d)+28)=ba
bb= *_i64(a,uint32(b)+232)
*_i64(a,uint32(d)+36)=bb
a2= *_i32(a,uint32(b)+240)
*_i32(a,uint32(d)+44)=a2
*_i32(a,uint32(d)+48)=f
bc= *_i64(a,uint32(b)+176)
*_i64(a,uint32(d)+52)=bc
bd= *_i64(a,uint32(b)+184)
*_i64(a,uint32(d)+60)=bd
be= *_i64(a,uint32(b)+192)
*_i64(a,uint32(d)+68)=be
bf= *_i64(a,uint32(b)+200)
*_i64(a,uint32(d)+76)=bf
a3= *_i32(a,uint32(b)+208)
*_i32(a,uint32(d)+84)=a3
*_i32(a,uint32(d)+104)=l0
*_i32(a,uint32(d)+100)=p
*_i64(a,uint32(d)+92)=0
*_i32(a,uint32(d)+88)=3
*_u16(a,uint32(d)+122)=uint16(ag)
*_i32(a,uint32(d)+124)=w
bg= *_i64(a,uint32(b)+160)
*_i64(a,uint32(d)+108)=bg
bh= *_i64(a,uint32(b)+166)
*_i64(a,uint32(d)+114)=bh
h=w
goto c
ac:aY=Fn11413(m,128)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
d=aY
goto ad
}
func Fn6558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var af,b,q,ag,ah,ai,aj,ak,al,am,an,ao,c,k,ap,aq int32
var G,H,l,I,r,ar,e,as,J,at,s,au,av,f,t,aw int32
var K,ax,ay,az,L,n,u,aA,g,aB,N,aC,v,aD,aE,h int32
var O,aF,w,x,aG,aH,aI,aJ,aK,P,y,aL,aM,aN,o,aO int32
var Q,aP,i,aQ,aR,aS,aT,R,p,j,z,S,T,U,aU,V int32
var W,X,Y,A,Z,aV,aa,aW,aX,ab,aY,B,aZ,a0,a1,a2 int32
var C,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,D,be,bf,bg int32
var bh,bi,bj,bk,bl,d int32
var bm,ac,ad,ae,E,F,bn,bo,bp int64
_,_,_,_,_,_=am,ay,aJ,a6,be,bk
af=m.G0
b=af-32
m.G0=b
switch l4+559038242{case 0:goto j
case 1:goto k
case 2:goto l
case 3:goto m
default:}
if l4!=0{goto n
}
q=Fn6501(m,l2,b+28)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if q==0{goto o
}
Fn6538(m,q,b+8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn11415(m,q)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=int32(*_u16(a,uint32(l2)+148))
if aj==0{goto p
}
al= *_i32(a,uint32(l3))
am=Fn13302(m,al,b+8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=0
b:m.G0=b+32
return d
n:a8=Fn6499(m,l2,b+28)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8<0{goto q
}
bc=Fn13254(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b)+16)=775
*_i32(a,uint32(b)+8)=bc
D=0
bo=int64(*_i32(a,uint32(b)+28))
be=Fn6554(m,l2,bo,D,b+8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn6551(m,b+8,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=int32(*_u16(a,uint32(l2)+148))
if bh==0{goto r
}
bj= *_i32(a,uint32(l3))
bk=Fn13302(m,bj,b+8)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
d=D
goto b
m:B=Fn6501(m,l2,b+28)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if B==0{goto s
}
a0= *_i32(a,uint32(b)+28)
Fn6502(m,l2,B,a0,b+8)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn11415(m,B)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
C=0
t:a3=int32(*_u16(a,uint32(l2)+148))
if a3==0{goto u
}
a5= *_i32(a,uint32(l3))
a6=Fn13302(m,a5,b+8)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
d=C
goto b
l:i=Fn6501(m,l2,b+8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if i!=0{goto v
}
w:aS=int32(*_u16(a,uint32(l2)+148))
if aS==0{goto x
}
Fn11567(m,l3,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
y:R= -1
if i!=0{ab=R
goto e
}
d=R
goto b
k:y=Fn6501(m,l2,b+8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if y!=0{goto z
}
o=0
A:aO=int32(*_u16(a,uint32(l2)+148))
if aO==0{goto B
}
Fn11567(m,l3,o)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
C:d=o-1
goto b
j:ao=m.G0
c=ao-48
m.G0=c
k=Fn6501(m,l2,c+20)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if k==0{goto D
}
aq= *_i32(a,uint32(c)+20)
if 0<aq{goto E
}
O=Fn13254(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=O
w=O
x=775
f:Fn11415(m,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=int32(*_u16(a,uint32(l2)+148))
if aH==0{goto F
}
aI= *_i32(a,uint32(l3))
aJ=Fn13302(m,aI,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
G:P=0
H:m.G0=c+48
d=P
goto b
a:return 0
o: *_i32(a,uint32(l1)+8)=2
d= -1
goto b
p:ak= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=ak
bm= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=bm
d=0
goto b
D: *_i32(a,uint32(l1)+8)=2
P= -1
goto H
E:G=2
*_i32(a,uint32(c)+8)=G
*_i32(a,uint32(c)+44)=0
H=9836296
l=c+44
if k!=0{r=k
goto g
}
I= *_i32(a,uint32(l))
if I!=0{r=I
goto g
}
f=0
c:if f==0{w=0
x=G
goto f
}
t=Fn13254(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=t
K=f
I:Fn6538(m,K,c+24)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn13301(m,t,c+24)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
L=9836296
n=c+44
u= *_i32(a,uint32(n))
if u!=0{goto J
}
h=0
d:if h!=0{K=h
goto I
}
w=t
x=775
goto f
g:ar=Fn38005(m,r,H)
a=m.M
e=ar+r
as=int32(*_u8(a,uint32(e)))
if as==0{goto K
}
at=Fn37992(m,e,H)
a=m.M
s=at+e
au=int32(*_u8(a,uint32(s)))
if au!=0{goto L
}
*_i32(a,uint32(l))=0
f=e
goto c
K:J=0
*_i32(a,uint32(l))=J
f=J
goto c
L:av=0
*_u8(a,uint32(s))=uint8(av)
*_i32(a,uint32(l))=s+1
f=e
goto c
J:aA=Fn38005(m,u,L)
a=m.M
g=aA+u
aB=int32(*_u8(a,uint32(g)))
if aB==0{goto M
}
aC=Fn37992(m,g,L)
a=m.M
v=aC+g
aD=int32(*_u8(a,uint32(v)))
if aD!=0{goto N
}
*_i32(a,uint32(n))=0
h=g
goto d
M:N=0
*_i32(a,uint32(n))=N
h=N
goto d
N:aE=0
*_u8(a,uint32(v))=uint8(aE)
*_i32(a,uint32(n))=v+1
h=g
goto d
F: *_i32(a,uint32(l1)+8)=x
*_i32(a,uint32(l1))=w
goto G
z:aM=int32(*_u8(a,uint32(y)))
Fn11415(m,y)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
o=base.B2i32(aM==43)
goto A
B:if o!=0{goto O
}
Q=2
P: *_i32(a,uint32(l1)+8)=Q
goto C
O:Q=3
goto P
e:Fn11415(m,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d=ab
goto b
Q:ac=0
p=i+1
h:j=p+1
z=int32(*_i8(a,uint32(p)))
S=z&255
if S==32{p=j
goto h
}
if 4294967290<uint32(z-14){p=j
goto h
}
T=1
switch S-43{case 0:U=T
goto i
default:case 2:goto R
}
V=j-1
W=z
X=T
S:Y=W-48
if uint32(Y)<=9{goto T
}
E=ac
U:if X!=0{goto V
}
F=E
W:aW=int32(*_u16(a,uint32(l2)+148))
if aW==0{goto X
}
Fn11565(m,l3,F)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Y:ab=0
goto e
v:aR=int32(*_u8(a,uint32(i)))
if aR==58{goto Q
}
goto w
x: *_i32(a,uint32(l1)+8)=2
goto y
i:aU=int32(*_i8(a,uint32(j)))
V=j
W=aU
X=U
goto S
R:U=0
goto i
T:A=V+1
Z=Y
ad=ac
Z:ae=ad*10-base.I64_extend_i32_u(Z)
aV=int32(*_i8(a,uint32(A)))
aa=aV-48
if uint32(aa)<10{A=A+1
Z=aa
ad=ae
goto Z
}
E=ae
goto U
V:F=0-E
goto W
X: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=F
goto Y
s: *_i32(a,uint32(b)+16)=2
C= -1
goto t
u:a4= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=a4
bn= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=bn
d=C
goto b
q:ba=int32(*_u16(a,uint32(l2)+148))
if ba==0{goto aa
}
Fn11567(m,l3,0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d= -1
goto b
aa: *_i32(a,uint32(l1)+8)=2
d= -1
goto b
r:bi= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+8)=bi
bp= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l1))=bp
d=D
goto b
}
func Fn7359(m*base.Module)int32{a:=m.M
var e,b,G,ak,al,am,u,l,H,an,ao,ap,n,I,aq,J int32
var K,h,o,ar,as,c,L,N,at,au,av,O,aw,P,v,ax int32
var Q,w,R,p,q,S,ay,az,T,x,U,y,r,s,z,V int32
var A,aA,B,aB,aC,W,aD,C,X,Y,Z,i,aE,aF,aG,aH int32
var aa,aI,ab,aJ,aK,aL,aM,t,aN,aO,aP,aQ,ac,aR,aS,aT int32
var ad,aU,aV,aW,D,E,aX,d,f,aY,aZ,a0,k,a1,a2,j int32
var a3,ae,af,ag,ah,a4,a5,a6,g int32
var a7,ai,aj,a8,a9,F,ba int64
_,_,_=aB,aO,a8
e=m.G0
b=e+ -64
m.G0=b
*_i64(a,uint32(b)+56)=0
G=Fn9457(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+52)=G
al=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if al==1{goto i
}
j:u= *(*int32)(unsafe.Add(a,_consts[23]))
l= *_i32(a,uint32(u)+8)
H= *_i32(a,uint32(u)+16)
*_i32(a,uint32(b)+40)=H
an= *_i32(a,uint32(u)+12)
*_i32(a,uint32(b)+36)=an
*_i32(a,uint32(b)+32)=l
if H&65280!=0{goto k
}
n=l
l:I= *_i32(a,uint32(n)+20)
if I!=0{goto m
}
n:Fn13803(m,e+-32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b)+52)
Fn9459(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
D= *_i32(a,uint32(b)+56)
if D!=0{goto o
}
a6= *(*int32)(unsafe.Add(a,_consts[7]))
g=a6
b:m.G0=b- -64
return g
a:return 0
i:am=1
*_u8(a,uint32(G)+60)=uint8(am)
goto j
k:ao= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ao+1
ap= *_i32(a,uint32(b)+32)
n=ap
goto l
m:aq= *_i32(a,uint32(n)+16)
J=0
K=I
h=aq
o=0
p:ar=int32(*_u8(a,uint32(n)+8))
if ar&4!=0{goto q
}
as= *_i32(a,uint32(h)+24)
a7= *_i64(a,uint32(h)+16)
c=as
L=o
ai=a7
N=h+32
r:at=int32(*_u8(a,uint32(h)+8))
if at==0{goto c
}
if c==0{goto s
}
av=int32(*(*uint8)(unsafe.Add(a,_consts[24])))
if av!=10{goto c
}
O= *(*int32)(unsafe.Add(a,_consts[23]))
aw=int32(*_u8(a,uint32(O)+16))
if aw!=7{goto c
}
P= *_i32(a,uint32(O)+8)
aj= *_i64(a,uint32(c)+8)
if aj==0{goto t
}
F=aj
u:v= *_i32(a,uint32(P)+16)
ax= *_i32(a,uint32(P)+12)
Q= *_i32(a,uint32(v+(ax|base.I32_wrap_i64(F))<<2))
if Q== -1{goto v
}
w=Q+v
R= *_i32(a,uint32(w)+24)
if R==c{y=w
goto e
}
p=w
q=R
w:ba= *_i64(a,uint32(p)+16)
if ba!=F{goto d
}
if q==0{goto d
}
S= *_i32(a,uint32(q)+16)
ay= *_i32(a,uint32(c)+16)
if S!=ay{goto d
}
az=Fn37983(m,q+20,c+20,S)
a=m.M
if az==0{y=p
goto e
}
d:T= *_i32(a,uint32(p)+12)
if T== -1{goto x
}
x=T+v
U= *_i32(a,uint32(x)+24)
if U!=c{p=x
q=U
goto w
}
y=x
e:r=y
f:if r==0{goto c
}
s= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(b)+56)
if z!=0{goto y
}
B=s
z:aB=Fn13743(m,e+-8,B,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
W= *_i32(a,uint32(b)+56)
aD= *_i32(a,uint32(W)+16)
C=B
X=W
Y=aD
A:Z=c+20
if s!=0{goto B
}
C:i= *_i32(a,uint32(b)+56)
*_i32(a,uint32(i)+16)=C
aE= *_i32(a,uint32(c)+16)
aF=Fn37982(m,Z,124,aE)
a=m.M
if aF!=0{goto D
}
t=C+1
aN= *_i32(a,uint32(b)+60)
if uint32(aN)<=uint32(t){goto E
}
ac=i
F:aR=124
*_u8(a,uint32(t+ac+19))=uint8(aR)
aS= *_i32(a,uint32(b)+56)
*_i32(a,uint32(aS)+16)=t
Fn9452(m,e+-8,r,e+-12)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c:ad=K-1
if ad!=0{J=c
K=ad
h=N
o=L
goto p
}
goto n
q:c=J
L=o+1
ai=base.I64_extend_i32_u(o)
N=h+16
goto r
s: *_i64(a,uint32(b))=ai
Fn10898(m,0,2,9011131,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
t:a8=Fn13772(m,c)
a=m.M
a9= *_i64(a,uint32(c)+8)
F=a9
goto u
v:r=0
goto f
x:r=0
goto f
y:V= *_i32(a,uint32(z)+16)
A=V+s
aA= *_i32(a,uint32(b)+60)
if uint32(A)<uint32(aA){C=A
X=z
Y=V
goto A
}
B=A
goto z
B:base.MemoryCopy(m,X+Y+20,Z,s)
goto C
D:aG=int32(*_u8(a,uint32(i)+4))
if aG&64!=0{goto g
}
aH= *_i32(a,uint32(i))
aa=aH-1
*_i32(a,uint32(i))=aa
if aa!=0{goto g
}
Fn11415(m,i)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
g: *_i32(a,uint32(b)+16)=c
*_i64(a,uint32(b)+56)=0
ab=0
Fn10898(m,ab,2,9595678,e+-48)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn13803(m,e+-32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(b)+52)
Fn9459(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
g=ab
goto b
E:aO=Fn13743(m,e+-8,t,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+56)
ac=aQ
goto F
o:E=0
aX= *_i32(a,uint32(D)+16)
*_u8(a,uint32(D+aX)+20)=uint8(E)
d= *_i32(a,uint32(b)+56)
if d==E{g=E
goto b
}
f= *_i32(a,uint32(d)+16)
aY= *_i32(a,uint32(b)+60)
if uint32(aY)<=uint32(f){goto G
}
aZ=int32(*_u8(a,uint32(d)+4))
if aZ&64!=0{goto h
}
a0= *_i32(a,uint32(d))
if a0!=1{goto h
}
k=Fn11467(m,d,1,f,24)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+16)=f
a2= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=a2& -513
g=k
goto b
G:g=d
goto b
h:j=Fn11462(m,(f+28)&-8)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(j)+16)=f
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
ae= *_i32(a,uint32(d)+16)
if uint32(f)<uint32(ae){goto H
}
af=ae
I:ag=af+1
if ag!=0{goto J
}
K:a4=int32(*_u8(a,uint32(d)+4))
if a4&64!=0{g=j
goto b
}
a5= *_i32(a,uint32(d))
*_i32(a,uint32(d))=a5-1
g=j
goto b
H:af=f
goto I
J:ah=20
base.MemoryCopy(m,j+ah,d+ah,ag)
goto K
}
func Fn7577(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var ab,ac,ad,ae,o,p,af,ag,i,u,v,w,ah,b,g,x int32
var ai,y,aj,ak,h,q,z,al,am,j,an,A,ao,ap,B,aq int32
var C,ar,D,E,k,as,F,r,l,at,G,au,s,e,av,aw int32
var ax,H,ay,az,I,aA,aB,t,J,f,K,L,aC,N,aD,O int32
var aE,P,c,aF,aG,aH,aI,aJ,Q,aK,aL,R,aM,S,aN,T int32
var U,aO,V,W,aP,X,d,aQ,aR,aS,aT,aU,Y,aV,aW,Z int32
var aX,aY,aa,aZ,a0 int32
var n,a1,a2 int64
_,_,_=an,aG,aR
ab=m.G0
ac=m.G4
if ab-ac<65536{goto t
}
ad=m.G0
m.G0=ad-32
if l6==0{goto h
}
ae=int32(*_u8(a,uint32(l6)+8))
if ae!=7{goto h
}
o= *_i32(a,uint32(l6))
p= *_i32(a,uint32(o)+4)
if p&32!=0{goto u
}
if p&64==0{goto v
}
i=o
w:u= *_i32(a,uint32(i)+20)
if u==0{goto x
}
v=0
w=1
ah= *_i32(a,uint32(i)+16)
b=ah
g=v
x=u
y:ai=int32(*_u8(a,uint32(i)+8))
if ai&4!=0{goto z
}
y=b+32
aj=int32(*_u8(a,uint32(b)+8))
if aj!=12{h=b
q=y
goto i
}
ak= *_i32(a,uint32(b))
h=ak
q=y
i:z=int32(*_u8(a,uint32(h)+8))
if z!=0{goto A
}
t=g
B:J=x-1
if J!=0{b=q
g=t
x=J
goto y
}
f=t
j:K= *_i32(a,uint32(l5))
if l4!=1{goto C
}
if K<=f{goto d
}
O=f
D:aE= *_i32(a,uint32(l0)+32)
P=0
c=Fn15378(m,aE,P,9205761,P)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn15399(m,l0,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if l1!=0{goto E
}
if base.B2i32(l7==2)&base.B2i32(l2!=0)==0{goto k
}
Q= *_i32(a,uint32(l2)+4)
if Q==0{goto k
}
Fn15424(m,c,Q)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if c==0{goto b
}
aL= *_i32(a,uint32(c)+4)
R=1
if uint32(R)<uint32(aL-R){goto b
}
*_i32(a,uint32(c)+36)=l3
b:S=O+1
aN= *_i32(a,uint32(l5))
if S<aN{O=S
goto D
}
d:T= *_i32(a,uint32(l6))
U= *_i32(a,uint32(T)+4)
if U&64!=0{goto e
}
*_i32(a,uint32(T)+4)=U& -97
l:a0=m.G0
m.G0=a0+32
return
t:base.Wasm_trap_unreachable()
for{}
e:goto l
h:aO= *_i32(a,uint32(l5))
if aO<=0{goto e
}
V=1
W=0
F:if base.B2i32(l4!=V)==0{goto G
}
Fn7577(m,l0,l1,l2,l3,l4-V,l5+4,0,l7)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c:aa=W+1
aZ= *_i32(a,uint32(l5))
if aa<aZ{W=aa
goto F
}
goto e
u:Fn13880(m,9073088,0)
a=m.M
af=m.ExcPending
if af==0{goto l
}
a:return
v: *_i32(a,uint32(o)+4)=p|32
ag= *_i32(a,uint32(l6))
i=ag
goto w
x:f=0
goto j
z:h=b
q=b+16
goto i
A:al= *_i32(a,uint32(l5))
if al<=g{f=g
goto j
}
if z==10{goto H
}
j=h
I:if base.B2i32(l4!=w)==0{goto J
}
Fn7577(m,l0,l1,l2,l3,l4-w,l5+4,j,l7)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
f:t=g+1
goto B
H:am= *_i32(a,uint32(h))
j=am+8
goto I
J:if l2!=0{s=l2
goto m
}
an=27997584
n=int64(*_u8(a,uint32(j)+8))
A=0
ao=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if ao&4!=0{goto K
}
C= *(*int32)(unsafe.Add(a,_consts[26]))
ar= *(*int32)(unsafe.Add(a,_consts[27]))
D= *_i32(a,uint32(C+(ar|base.I32_wrap_i64(n))<<2))
if D== -1{r=A
goto g
}
E=D
L:k=E+C
a2= *_i64(a,uint32(k)+16)
if a2!=n{goto n
}
as= *_i32(a,uint32(k)+24)
if as!=0{goto n
}
l=k
o:if l!=0{goto M
}
G=0
Fn13870(m,1,8857045,G)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
s=G
m:e=Fn7531(m,s,j,l7,l0,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if l1!=0{goto N
}
if base.B2i32(l7==2)&base.B2i32(l2!=v)==0{goto p
}
H= *_i32(a,uint32(l2)+4)
if H==0{goto p
}
Fn15424(m,e,H)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if e==0{goto q
}
az= *_i32(a,uint32(e)+4)
I=1
if uint32(I)<uint32(az-I){goto q
}
*_i32(a,uint32(e)+36)=l3
q:goto f
g:l=r
goto o
K:a1=int64(*(*uint32)(unsafe.Add(a,_consts[28])))
if uint64(n)<uint64(a1){goto O
}
P:l=0
goto o
O:ap= *(*int32)(unsafe.Add(a,_consts[26]))
B=ap+base.I32_wrap_i64(n)<<4
aq=int32(*_u8(a,uint32(B)+8))
if aq!=0{r=B
goto g
}
goto P
Q:r=A
goto g
n:F= *_i32(a,uint32(k)+12)
if F!= -1{E=F
goto L
}
goto Q
M:at= *_i32(a,uint32(l))
s=at
goto m
N:aw= *_i32(a,uint32(l1)+8)
Fn15424(m,e,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto f
p:Fn15424(m,e,8779310)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto f
C:if K<=f{goto d
}
L=f
R:Fn7577(m,l0,l1,l2,l3,l4-1,l5+4,0,l7)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
N=L+1
aD= *_i32(a,uint32(l5))
if N<aD{L=N
goto R
}
goto d
E:aI= *_i32(a,uint32(l1)+8)
Fn15424(m,c,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
k:Fn15424(m,c,8779310)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
G:aP= *_i32(a,uint32(l0)+32)
X=0
d=Fn15378(m,aP,X,9205761,X)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn15399(m,l0,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if l1!=0{goto S
}
if base.B2i32(l7==2)&base.B2i32(l2!=0)==0{goto r
}
Y= *_i32(a,uint32(l2)+4)
if Y==0{goto r
}
Fn15424(m,d,Y)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if d==0{goto s
}
aW= *_i32(a,uint32(d)+4)
Z=1
if uint32(Z)<uint32(aW-Z){goto s
}
*_i32(a,uint32(d)+36)=l3
s:goto c
S:aT= *_i32(a,uint32(l1)+8)
Fn15424(m,d,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto c
r:Fn15424(m,d,8779310)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
goto c
}
func Fn8336(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,aV,aW,aX,aY,aZ,b,a0,F,a1,U,s,G,a2,V,a3 int32
var a4,W,t,X,a5,l,n,Y,a6,H,Z,aa,a7,ab,a8,ac int32
var ad,ae,u,af,v,ag,ah,ai,aj,ak,al,d,e,am,an,ao int32
var ap,aq,ar,as,at,w,a9,I,au,av,aw,ax,ay,ba,f,g int32
var bb,az,bc,h,q,o,x,bd,be,bf,aA,bg,aB,p,aC,bh int32
var bi,bj,bk,J,aD,K,aE,bl,aF,aG,bm,c,L,aH,y,z int32
var i,bn,aI,bo,bp,aJ,j,bq,br,bs,r,aK,N,aL,bt,A int32
var bu,aM,bv,k,O,bw,aN,P,aO,B,C,aP,bx,by,aQ,Q int32
var aR,R,D,bz,E,bA,aS,bB int32
var aT,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,aU,bO,bP int64
var S,bQ int64
_,_=a9,bO
T=0
aV=m.G0
aW=m.G4
if aV-aW<65536{goto l
}
aX=m.G0
m.G0=aX-32
aY= *_i32(a,uint32(l0)+24)
aZ= *_i32(a,uint32(l0)+16)
b=Fn11462(m,(aY-int32(uint32(aZ^-1)>>30)&1)<<4- -64)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
aT=0
*_i64(a,uint32(b)+8)=aT
*_i64(a,uint32(b))=aT
F=b+16
Fn13598(m,F,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
U=0
*_i32(a,uint32(F)+24)=U
s= *_i32(a,uint32(l0)+24)
if s==U{goto d
}
G=b+48
a2=int32(*_u8(a,uint32(l0)+19))
if a2&2==0{goto g
}
V= *_i32(a,uint32(l0)+216)
if V==0{goto g
}
a3= *(*int32)(unsafe.Add(a,_consts[29]))
a4= *_i32(a,uint32(a3+V))
W=a4
m:t= *_i32(a,uint32(W))
X=t+s<<4
a5=int32(*_u8(a,uint32(l0)))
if a5!=1{goto n
}
ae=s&3
if ae!=0{goto o
}
ak=G
al=t
p:if uint32((s-1)&268435455)<3{goto d
}
d=ak
e=al
q:bE= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=bE
bF= *_i64(a,uint32(e))
*_i64(a,uint32(d))=bF
am=24
bG= *_i64(a,uint32(e+am))
*_i64(a,uint32(d+am))=bG
an=16
bH= *_i64(a,uint32(e+an))
*_i64(a,uint32(d+an))=bH
ao=40
bI= *_i64(a,uint32(e+ao))
*_i64(a,uint32(d+ao))=bI
ap=32
bJ= *_i64(a,uint32(e+ap))
*_i64(a,uint32(d+ap))=bJ
aq=48
bK= *_i64(a,uint32(e+aq))
*_i64(a,uint32(d+aq))=bK
ar=56
bL= *_i64(a,uint32(e+ar))
*_i64(a,uint32(d+ar))=bL
as= -64
at=e-as
if at!=X{d=d-as
e=at
goto q
}
d:if l1==0{goto r
}
ba= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(b)+36)=ba
f= *_i32(a,uint32(l1-16))
if l2!=0{goto s
}
aG=f
t: *_i32(a,uint32(b))=aG
bm= *_i32(a,uint32(l1-12))
*_i32(a,uint32(b)+4)=bm
bN= *_i64(a,uint32(l1-8))
*_i64(a,uint32(b)+8)=bN
u:bB=m.G0
m.G0=bB+32
return F
l:base.Wasm_trap_unreachable()
for{}
a:return 0
g:W=l0+32
goto m
n:l=G
n=t
v:Y=4
a6= *_i32(a,uint32(n+Y))
H= *_i32(a,uint32(n))
Z=8
aa= *_i32(a,uint32(n+Z))
*_i32(a,uint32(l+Z))=aa
*_i32(a,uint32(l+Y))=a6
*_i32(a,uint32(l))=H
if aa&65280!=0{goto w
}
x:ab=12
a8= *_i32(a,uint32(n+ab))
*_i32(a,uint32(l+ab))=a8
ac=16
ad=n+ac
if ad!=X{l=l+ac
n=ad
goto v
}
goto d
w:a7= *_i32(a,uint32(H))
*_i32(a,uint32(H))=a7+1
goto x
o:u=G
af=ae
v=t
y:bC= *_i64(a,uint32(v)+8)
*_i64(a,uint32(u)+8)=bC
bD= *_i64(a,uint32(v))
*_i64(a,uint32(u))=bD
ag=16
ah=u+ag
ai=v+ag
aj=af-1
if aj!=0{u=ah
af=aj
v=ai
goto y
}
ak=ah
al=ai
goto p
e:goto u
b:aK=0
N=l0+48
aL=Fn13251(m,N,8914091,7)
a=m.M
if aL!=0{goto z
}
A=aK
A: *_i32(a,uint32(b)+8)=A
bu= *_i32(a,uint32(A)+12)
if bu!=r{goto B
}
aM=0
C: *_i32(a,uint32(b)+8)=aM
bv= *(*int32)(unsafe.Add(a,_consts[30]))
k= *_i32(a,uint32(bv)+304)
aU= *_i64(a,uint32(k)+8)
if aU==0{goto D
}
S=aU
E:O= *_i32(a,uint32(N)+16)
bw= *_i32(a,uint32(N)+12)
aN= *_i32(a,uint32(O+(bw|base.I32_wrap_i64(S))<<2))
if aN== -1{goto F
}
P=aN+O
aO= *_i32(a,uint32(P)+24)
if aO==k{R=P
goto h
}
B=P
C=aO
G:bQ= *_i64(a,uint32(B)+16)
if bQ!=S{goto f
}
if C==0{goto f
}
aP= *_i32(a,uint32(C)+16)
bx= *_i32(a,uint32(k)+16)
if aP!=bx{goto f
}
by=Fn37983(m,C+20,k+20,aP)
a=m.M
if by==0{R=B
goto h
}
f:aQ= *_i32(a,uint32(B)+12)
if aQ== -1{goto H
}
Q=aQ+O
aR= *_i32(a,uint32(Q)+24)
if aR!=k{B=Q
C=aR
goto G
}
R=Q
h:D=R
i:if D!=0{goto I
}
E=aK
J: *_i32(a,uint32(b)+12)=E
bA= *_i32(a,uint32(E)+12)
if bA!=r{goto K
}
aS=0
L: *_i32(a,uint32(b)+12)=aS
goto e
j:j=Fn11437(m)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(j)+12)=6373
*_i32(a,uint32(j)+4)=6388
*_i32(a,uint32(j)+8)=6389
br=Fn11470(m,64,32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(j))=br
*_i64(a,uint32(j)+24)=137438953536
*_i64(a,uint32(j)+16)=0
*_i32(a,uint32(b)+4)=1
*_i32(a,uint32(b))=j
if l0==w{goto e
}
r=aJ
goto b
c:i=Fn11437(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(i)+4)=6384
*_i32(a,uint32(i)+8)=6385
if z!=0{goto M
}
aI=6387
N: *_i32(a,uint32(i)+12)=aI
bo=Fn11470(m,64,16)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(i))=bo
*_i64(a,uint32(i)+24)=68719476800
*_i64(a,uint32(i)+16)=0
*_i32(a,uint32(b))=i
if ax!=0{goto e
}
r=y
goto b
O:c=ay
P:if c==w{aJ=c
goto j
}
L=base.B2i32(c==I)
if c==I{y=c
z=L
goto c
}
if av==c{y=c
z=L
goto c
}
if c==aw{y=c
z=L
goto c
}
aH= *_i32(a,uint32(c)+8)
if aH!=0{c=aH
goto P
}
r=0
goto b
r:w= *(*int32)(unsafe.Add(a,_consts[31]))
a9=base.B2i32(l0==w)
if l0==w{aJ=l0
goto j
}
I= *(*int32)(unsafe.Add(a,_consts[32]))
au=base.B2i32(l0==I)
av= *(*int32)(unsafe.Add(a,_consts[33]))
aw= *(*int32)(unsafe.Add(a,_consts[34]))
ax=au|base.B2i32(l0==av)|base.B2i32(l0==aw)
if ax!=0{y=l0
z=au
goto c
}
ay= *_i32(a,uint32(l0)+8)
if ay!=0{goto O
}
r=0
goto b
s:g=Fn11437(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bM= *_i64(a,uint32(f)+8)
*_i64(a,uint32(g)+8)=bM
az= *_i32(a,uint32(f)+24)
*_i32(a,uint32(g)+24)=az
bc= *_i32(a,uint32(f)+20)
*_i32(a,uint32(g)+20)=bc
h= *_i32(a,uint32(f)+28)
*_i32(a,uint32(g)+28)=h
q= *_i32(a,uint32(f)+16)
*_i32(a,uint32(g)+16)=q
o= *_i32(a,uint32(f)+4)
*_i32(a,uint32(g)+4)=o
x=Fn11465(m,h,az,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(g))=x
be= *_i32(a,uint32(f)+24)
bf= *_i32(a,uint32(f)+28)
aA=be*bf
if aA!=0{goto Q
}
R:if q==0{goto k
}
aB=q&3
if 4<=uint32(q){goto S
}
aD=T
T:K=x+h*aD
aE=aB
U:m.T0[o].(func(*base.Module,int32))(m,K)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
aF=aE-1
if aF!=0{K=K+h
aE=aF
goto U
}
k:aG=g
goto t
Q:bg= *_i32(a,uint32(f))
base.MemoryCopy(m,x,bg,aA)
goto R
S:p=x
aC=T
V:m.T0[o].(func(*base.Module,int32))(m,p)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
m.T0[o].(func(*base.Module,int32))(m,p+h)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
m.T0[o].(func(*base.Module,int32))(m,p+h<<1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
m.T0[o].(func(*base.Module,int32))(m,p+h*3)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
J=aC+4
if q&-4!=J{p=p+h<<2
aC=J
goto V
}
if aB==0{goto k
}
aD=J
goto T
M:aI=6386
goto N
z:bt= *_i32(a,uint32(aL))
A=bt
goto A
B:aM=A
goto C
D:bO=Fn13772(m,k)
a=m.M
bP= *_i64(a,uint32(k)+8)
S=bP
goto E
F:D=0
goto i
H:D=0
goto i
I:bz= *_i32(a,uint32(D))
E=bz
goto J
K:aS=E
goto L
}
func Fn8564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,G,b,H,I,J,f,K,g,h,i,j,s,L,k,t int32
var N,O,c,P,u,Q,R,l,v,w,x,n,o,p,q,r int32
var S,T,y,U,e,V,W,X,Y,Z,aa int32
var z,A,B,ab,ac,ad,ae,af,ag,C,ah,ai,aj,ak,al,am int64
var D,an,ao,ap,aq,ar,as,E,at,F,au,av,aw,ax,ay,az int64
_,_,_=H,I,J
d=0
z=0
G=m.G0
b=G+ -64
m.G0=b
H=28000840
A= *(*int64)(unsafe.Add(a,_consts[35]))
*(*int64)(unsafe.Add(a,_consts[35]))=z
I=28000848
B= *(*int64)(unsafe.Add(a,_consts[36]))
*(*int64)(unsafe.Add(a,_consts[36]))=z
J=28000856
f= *(*int32)(unsafe.Add(a,_consts[37]))
*(*int32)(unsafe.Add(a,_consts[37]))=d
*(*uint8)(unsafe.Add(a,_consts[38]))=uint8(d)
ab= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+56)=ab
ac= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+48)=ac
ad= *(*int64)(unsafe.Add(a,_consts[41]))
*_i64(a,uint32(b)+40)=ad
ae= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(b)+32)=ae
af= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(b)+24)=af
ag= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(b)+16)=ag
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=d
C=32
g=base.I32_wrap_i64(int64(uint64(B)>>(uint(C)%64)))
h=base.I32_wrap_i64(int64(uint64(A)>>(uint(C)%64)))
i=base.I32_wrap_i64(B)
j=base.I32_wrap_i64(A)
if K!=2{goto e
}
t=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N==10{goto f
}
c=t
g:P=int32(*_u8(a,uint32(c)+8))
if P!=7{goto h
}
u=l0- -64
Q=Fn11608(m,u,28000792,28000840,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto i
}
l= *_i32(a,uint32(b))
if l!=0{goto j
}
v=12
k:w=2
if l!=0{goto l
}
x=9
m:n=v
o=w
p=u
q=l
r=x
b:Fn11503(m,r,o,q,n,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
ah= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[39]))=ah
ai= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[40]))=ai
aj= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[41]))=aj
ak= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[42]))=ak
al= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[43]))=al
am= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[44]))=am
*(*int32)(unsafe.Add(a,_consts[37]))=f
D=32
*(*int64)(unsafe.Add(a,_consts[35]))=base.I64_extend_i32_u(j)|base.I64_extend_i32_u(h)<<(uint(D)%64)
*(*int64)(unsafe.Add(a,_consts[36]))=base.I64_extend_i32_u(i)|base.I64_extend_i32_u(g)<<(uint(D)%64)
c:m.G0=b- -64
return
i:Fn11603(m,28000840)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
y= *_i32(a,uint32(c))
U= *_i32(a,uint32(y)+24)
if U==0{goto n
}
e=Fn13279(m,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(e)+24)
if uint32(W)<=1{goto o
}
Fn13341(m,e,l2,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:Z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=775
at= *_i64(a,uint32(c))
*_i32(a,uint32(b)+8)=Z
*_i32(a,uint32(c))=e
*_i64(a,uint32(b))=at
Fn13803(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[37]))=f
F=32
*(*int64)(unsafe.Add(a,_consts[35]))=base.I64_extend_i32_u(j)|base.I64_extend_i32_u(h)<<(uint(F)%64)
au= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[39]))=au
av= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[40]))=av
aw= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[41]))=aw
ax= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[42]))=ax
ay= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[43]))=ay
az= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[44]))=az
*(*int64)(unsafe.Add(a,_consts[36]))=base.I64_extend_i32_u(i)|base.I64_extend_i32_u(g)<<(uint(F)%64)
*_i32(a,uint32(l1)+8)=3
goto c
e:s=2
Fn11502(m,s,s)
a=m.M
L=m.ExcPending
if L==0{k=0
n=k
o=k
p=k
q=d
r=1
goto b
}
a:return
f:O= *_i32(a,uint32(t))
c=O+8
goto g
h:n=6
o=1
p=c
q=d
r=9
goto b
j:v=0
goto k
l:x=w
goto m
n:an= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[39]))=an
ao= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[40]))=ao
ap= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[41]))=ap
aq= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[42]))=aq
ar= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[43]))=ar
as= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[44]))=as
*(*int32)(unsafe.Add(a,_consts[37]))=f
E=32
*(*int64)(unsafe.Add(a,_consts[35]))=base.I64_extend_i32_u(j)|base.I64_extend_i32_u(h)<<(uint(E)%64)
*(*int64)(unsafe.Add(a,_consts[36]))=base.I64_extend_i32_u(i)|base.I64_extend_i32_u(g)<<(uint(E)%64)
*_i32(a,uint32(l1)+8)=3
goto c
o:Fn13340(m,e,309,l2,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto d
goto d
}
func Fn8576(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,J,aE,aF,K,y,aG,b,q,L,aH,z,N,aI,aJ,k int32
var g,O,aK,aL,aM,P,c,Q,R,S,T,aN,A,U,aO,r int32
var aP,aQ,l,n,o,V,W,X,Y,Z,aa,ab,B,d,h,ac int32
var ad,ae,s,af,ag,ah,ai,aj,t,u,ak,al,am,C,v,w int32
var an,aR,aS,ao,ap,x,D,aT,aq,aU int32
var aV,aW,i,ar,E,F,as,aX,G,at int64
var e,au,H,av,aY,aw,p,ax,ay,j,az,I,aA,aB,aC,aD float64
f= *_i32(a,uint32(l0)+28)
if f==0{goto j
}
aF=int32(*_u8(a,uint32(l0)+27))
if aF&8==0{goto k
}
K=10
l:y=0
Fn11503(m,K,f,y,y,y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
return
k:b=l0+48
q=1
L=int32(*_u8(a,uint32(l0)+56))
if f==q{goto m
}
switch L-4{case 0:goto n
case 1:goto o
default:}
ak=q
al=b
am=1
p:C=am
v=ak
w=al
c:if C==0{goto q
}
if uint32(f)<=uint32(v){x=w
goto d
}
C=0
goto c
j:J=1
Fn11502(m,J,-1)
a=m.M
aE=m.ExcPending
if aE==0{K=J
goto l
}
a:return
m:if L!=7{goto r
}
z= *_i32(a,uint32(b))
N= *_i32(a,uint32(z)+20)
if N==0{goto e
}
aI= *_i32(a,uint32(z)+8)
aJ= *_i32(a,uint32(z)+16)
k=0
g=aJ
O=N
s:aK=int32(*_u8(a,uint32(g+8)))
if aK==0{c=k
goto f
}
if k==0{c=g
goto f
}
aL=Fn13685(m,k,g)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if 0<aL{goto t
}
P=k
u:c=P
f:Q=O-1
if Q!=0{k=c
g=g+(32-aI<<2&16)
O=Q
goto s
}
if c==0{goto e
}
R= *_i32(a,uint32(c)+8)
if R&65280==0{r=c
goto g
}
if R&255==10{goto v
}
A=c
w:U= *_i32(a,uint32(A))
aO= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aO+1
r=A
g:aV= *_i64(a,uint32(r))
aP= *_i32(a,uint32(r)+8)
*_i32(a,uint32(l1)+8)=aP
*_i64(a,uint32(l1))=aV
return
r:Fn11508(m,1,6,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return
e:Fn11511(m,1,8492340,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
return
t:P=g
goto u
v:S= *_i32(a,uint32(c))
T=S+8
aN=int32(*_u8(a,uint32(S)+17))
if aN==0{r=T
goto g
}
A=T
goto w
d:D= *_i32(a,uint32(x))
aT= *_i32(a,uint32(x)+4)
aq= *_i32(a,uint32(x)+8)
*_i32(a,uint32(l1)+8)=aq
*_i32(a,uint32(l1)+4)=aT
*_i32(a,uint32(l1))=D
if aq&65280!=0{goto x
}
y:return
b:ak=t
al=u
am=0
goto p
h:B=ab
d=Z
h=aa
p=aw
i:if B==0{goto z
}
if uint32(f)<=uint32(d){x=h
goto d
}
s=b+d<<4
af=int32(*_u8(a,uint32(s)+8))
if af==5{goto A
}
if af!=4{t=d
u=h
goto b
}
as= *_i64(a,uint32(s))
j=base.F64_convert_i64_s(as)
ag=0
if base.B2i32(base.F64_ge(j,float64(9.223372036854776e+18))==ag)&base.F64_ge(j,float64(-9.223372036854776e+18))==ag{goto B
}
G=as
at=base.I64_trunc_sat_f64_s(j)
C:if G!=at{t=d
u=h
goto b
}
aB=base.F64_convert_i64_s(G)
ah=base.F64_gt(p,aB)
if ah!=0{goto D
}
aC=p
E:if ah!=0{goto F
}
ai=h
G:aD=aC
aj=ai
H:B=1
d=d+1
h=aj
p=aD
goto i
o:aY= *_f64(a,uint32(b))
Z=q
aa=b
aw=aY
ab=1
goto h
n:aW= *_i64(a,uint32(l0)+48)
l=l0- -64
n=q
o=b
i=aW
I:V=int32(*_u8(a,uint32(l+8)))
if V!=4{goto J
}
E= *_i64(a,uint32(l))
if E<i{goto K
}
X=o
L:if i<E{goto M
}
F=E
N:Y=n+1
if f!=Y{l=l+16
n=Y
o=X
i=F
goto I
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=F
return
J:if V!=5{t=n
u=o
goto b
}
e=base.F64_convert_i64_s(i)
W=0
if base.B2i32(base.F64_ge(e,float64(9.223372036854776e+18))==W)&base.F64_ge(e,float64(-9.223372036854776e+18))==W{goto O
}
ar=base.I64_trunc_sat_f64_s(e)
P:if ar!=i{t=n
u=o
goto b
}
Z=n
aa=o
aw=e
ab=0
goto h
O:au=float64(1.8446744073709552e+19)
H=base.F64_copysign(base.F64_sub(e,base.F64_mul(base.F64_trunc(base.F64_mul(e,float64(5.421010862427522e-20))),au)),e)
if base.F64_lt(H,float64(0))!=0{goto Q
}
av=H
R:ar=base.I64_trunc_sat_f64_u(av)
goto P
Q:av=base.F64_add(H,au)
goto R
K:X=l
goto L
M:F=i
goto N
A:B=0
goto i
z:ac=b+d<<4
ax= *_f64(a,uint32(ac))
ad=base.F64_gt(p,ax)
if ad!=0{goto S
}
ay=p
T:if ad!=0{goto U
}
ae=h
V:aD=ay
aj=ae
goto H
S:ay=ax
goto T
U:ae=ac
goto V
B:az=float64(1.8446744073709552e+19)
I=base.F64_copysign(base.F64_sub(j,base.F64_mul(base.F64_trunc(base.F64_mul(j,float64(5.421010862427522e-20))),az)),j)
if base.F64_lt(I,float64(0))!=0{goto W
}
aA=I
X:aX= *_i64(a,uint32(s))
G=aX
at=base.I64_trunc_sat_f64_u(aA)
goto C
W:aA=base.F64_add(I,az)
goto X
D:aC=aB
goto E
F:ai=s
goto G
q:an=b+v<<4
aR=Fn13685(m,an,w)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR<0{goto Y
}
ao=w
Z:ap=1
C=ap
v=v+ap
w=ao
goto c
Y:ao=an
goto Z
x:aU= *_i32(a,uint32(D))
*_i32(a,uint32(D))=aU+1
goto y
}
func Fn8578(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,J,aE,aF,K,y,aG,b,q,L,aH,z,N,aI,aJ,k int32
var g,O,aK,aL,aM,P,c,Q,R,S,T,aN,A,U,aO,r int32
var aP,aQ,l,n,o,V,W,X,Y,Z,aa,ab,B,d,h,ac int32
var ad,ae,s,af,ag,ah,ai,aj,t,u,ak,al,am,C,v,w int32
var an,aR,aS,ao,ap,x,D,aT,aq,aU int32
var aV,aW,i,ar,E,F,as,aX,G,at int64
var e,au,H,av,aY,aw,p,ax,ay,j,az,I,aA,aB,aC,aD float64
f= *_i32(a,uint32(l0)+28)
if f==0{goto j
}
aF=int32(*_u8(a,uint32(l0)+27))
if aF&8==0{goto k
}
K=10
l:y=0
Fn11503(m,K,f,y,y,y)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
return
k:b=l0+48
q=1
L=int32(*_u8(a,uint32(l0)+56))
if f==q{goto m
}
switch L-4{case 0:goto n
case 1:goto o
default:}
ak=q
al=b
am=1
p:C=am
v=ak
w=al
c:if C==0{goto q
}
if uint32(f)<=uint32(v){x=w
goto d
}
C=0
goto c
j:J=1
Fn11502(m,J,-1)
a=m.M
aE=m.ExcPending
if aE==0{K=J
goto l
}
a:return
m:if L!=7{goto r
}
z= *_i32(a,uint32(b))
N= *_i32(a,uint32(z)+20)
if N==0{goto e
}
aI= *_i32(a,uint32(z)+8)
aJ= *_i32(a,uint32(z)+16)
k=0
g=aJ
O=N
s:aK=int32(*_u8(a,uint32(g+8)))
if aK==0{c=k
goto f
}
if k==0{c=g
goto f
}
aL=Fn13685(m,k,g)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL<0{goto t
}
P=k
u:c=P
f:Q=O-1
if Q!=0{k=c
g=g+(32-aI<<2&16)
O=Q
goto s
}
if c==0{goto e
}
R= *_i32(a,uint32(c)+8)
if R&65280==0{r=c
goto g
}
if R&255==10{goto v
}
A=c
w:U= *_i32(a,uint32(A))
aO= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aO+1
r=A
g:aV= *_i64(a,uint32(r))
aP= *_i32(a,uint32(r)+8)
*_i32(a,uint32(l1)+8)=aP
*_i64(a,uint32(l1))=aV
return
r:Fn11508(m,1,6,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return
e:Fn11511(m,1,8492340,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
return
t:P=g
goto u
v:S= *_i32(a,uint32(c))
T=S+8
aN=int32(*_u8(a,uint32(S)+17))
if aN==0{r=T
goto g
}
A=T
goto w
d:D= *_i32(a,uint32(x))
aT= *_i32(a,uint32(x)+4)
aq= *_i32(a,uint32(x)+8)
*_i32(a,uint32(l1)+8)=aq
*_i32(a,uint32(l1)+4)=aT
*_i32(a,uint32(l1))=D
if aq&65280!=0{goto x
}
y:return
b:ak=t
al=u
am=0
goto p
h:B=ab
d=Z
h=aa
p=aw
i:if B==0{goto z
}
if uint32(f)<=uint32(d){x=h
goto d
}
s=b+d<<4
af=int32(*_u8(a,uint32(s)+8))
if af==5{goto A
}
if af!=4{t=d
u=h
goto b
}
as= *_i64(a,uint32(s))
j=base.F64_convert_i64_s(as)
ag=0
if base.B2i32(base.F64_ge(j,float64(9.223372036854776e+18))==ag)&base.F64_ge(j,float64(-9.223372036854776e+18))==ag{goto B
}
G=as
at=base.I64_trunc_sat_f64_s(j)
C:if G!=at{t=d
u=h
goto b
}
aB=base.F64_convert_i64_s(G)
ah=base.F64_lt(p,aB)
if ah!=0{goto D
}
aC=p
E:if ah!=0{goto F
}
ai=h
G:aD=aC
aj=ai
H:B=1
d=d+1
h=aj
p=aD
goto i
o:aY= *_f64(a,uint32(b))
Z=q
aa=b
aw=aY
ab=1
goto h
n:aW= *_i64(a,uint32(l0)+48)
l=l0- -64
n=q
o=b
i=aW
I:V=int32(*_u8(a,uint32(l+8)))
if V!=4{goto J
}
E= *_i64(a,uint32(l))
if i<E{goto K
}
X=o
L:if E<i{goto M
}
F=E
N:Y=n+1
if f!=Y{l=l+16
n=Y
o=X
i=F
goto I
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=F
return
J:if V!=5{t=n
u=o
goto b
}
e=base.F64_convert_i64_s(i)
W=0
if base.B2i32(base.F64_ge(e,float64(9.223372036854776e+18))==W)&base.F64_ge(e,float64(-9.223372036854776e+18))==W{goto O
}
ar=base.I64_trunc_sat_f64_s(e)
P:if ar!=i{t=n
u=o
goto b
}
Z=n
aa=o
aw=e
ab=0
goto h
O:au=float64(1.8446744073709552e+19)
H=base.F64_copysign(base.F64_sub(e,base.F64_mul(base.F64_trunc(base.F64_mul(e,float64(5.421010862427522e-20))),au)),e)
if base.F64_lt(H,float64(0))!=0{goto Q
}
av=H
R:ar=base.I64_trunc_sat_f64_u(av)
goto P
Q:av=base.F64_add(H,au)
goto R
K:X=l
goto L
M:F=i
goto N
A:B=0
goto i
z:ac=b+d<<4
ax= *_f64(a,uint32(ac))
ad=base.F64_lt(p,ax)
if ad!=0{goto S
}
ay=p
T:if ad!=0{goto U
}
ae=h
V:aD=ay
aj=ae
goto H
S:ay=ax
goto T
U:ae=ac
goto V
B:az=float64(1.8446744073709552e+19)
I=base.F64_copysign(base.F64_sub(j,base.F64_mul(base.F64_trunc(base.F64_mul(j,float64(5.421010862427522e-20))),az)),j)
if base.F64_lt(I,float64(0))!=0{goto W
}
aA=I
X:aX= *_i64(a,uint32(s))
G=aX
at=base.I64_trunc_sat_f64_u(aA)
goto C
W:aA=base.F64_add(I,az)
goto X
D:aC=aB
goto E
F:ai=s
goto G
q:an=b+v<<4
aR=Fn13685(m,an,w)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 0<aR{goto Y
}
ao=w
Z:ap=1
C=ap
v=v+ap
w=ao
goto c
Y:ao=an
goto Z
x:aU= *_i32(a,uint32(D))
*_i32(a,uint32(D))=aU+1
goto y
}
func Fn8604(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,ap,aq,ar,n,as,at,L,au,N,o,O,c,av,aw,d int32
var P,Q,ax,ay,e,R,w,az,S,x,T,p,q,U,aA,aB int32
var V,y,W,z,f,X,aC,aD,aE,aF,Y,aG,aH,Z,aI,aa int32
var aJ,ab,ac,r,aK,ad,A,g,ae,aL,aM,aN,aO,B,aP,b int32
var s,t,C,aQ,aR,aS,aT,aU,aV,u,aW,af,aX,aY,h,aZ int32
var a0,ag,a1,a2,D,a3,a4,a5,ah,a6,v,l,a7,a8,a9,ba int32
var bb,bc,ai,bd,E,be,bf,bg,aj,bh,bi,bj,bk,ak,bl,bm int32
var al,bn,i,bo,j,F,bp,G,bq,am,br,H,I,an,J,bs int32
var bt,k,ao,bu,bv,bw,bx int64
K=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto t
}
ar=m.G0
m.G0=ar-32
n=m.G0
as= *(*int32)(unsafe.Add(a,_consts[45]))
if uint32(n)<=uint32(as){goto u
}
L= *_i32(a,uint32(l1)+20)
if L!=0{goto v
}
w:m.G0=n
J=1
k:bs=m.G0
m.G0=bs+32
return J
t:base.Wasm_trap_unreachable()
for{}
l:m.G0=n
J=0
goto k
u:Fn12081(m)
a=m.M
at=m.ExcPending
if at==0{goto l
}
a:return 0
v:au= *_i32(a,uint32(l1)+16)
N=K
o=K
O=L
c=au
x:av=int32(*_u8(a,uint32(l1)+8))
if av&4!=0{goto y
}
aw= *_i32(a,uint32(c)+24)
bt= *_i64(a,uint32(c)+16)
k=bt
d=aw
P=o
Q=c+32
z:ax=int32(*_u8(a,uint32(c)+8))
switch ax{case 0:goto c
default:e=c
case 10:goto A
}
B:R=int32(*_u8(a,uint32(e)+8))
if d!=0{goto C
}
if R&255!=7{goto e
}
Y=0
aG=int32(*_u8(a,uint32(l0)+8))
if aG&4!=0{goto D
}
aa= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(l0)+12)
ab= *_i32(a,uint32(aa+(aJ|base.I32_wrap_i64(k))<<2))
if ab== -1{A=Y
goto f
}
ac=ab
E:r=ac+aa
bw= *_i64(a,uint32(r)+16)
if bw!=k{goto m
}
aK= *_i32(a,uint32(r)+24)
if aK!=0{goto m
}
g=r
n:if g==0{goto e
}
ae=int32(*_u8(a,uint32(g)+8))
switch ae-7{case 0:b=g
s=ae
t=0
C=g
goto g
default:case 3:goto F
}
e:aN=Fn13303(m,l0,k,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
i=aN
G:bo=int32(*_u8(a,uint32(i)+9))
if bo==0{goto c
}
j= *_i32(a,uint32(i))
F= *_i32(a,uint32(j))
bp=int32(*_u8(a,uint32(i)+8))
if bp!=10{goto H
}
if F!=1{goto I
}
G= *_i32(a,uint32(j)+8)
bq= *_i32(a,uint32(j)+12)
am= *_i32(a,uint32(j)+16)
*_i32(a,uint32(i)+8)=am
*_i32(a,uint32(i)+4)=bq
*_i32(a,uint32(i))=G
if am&65280==0{goto c
}
br= *_i32(a,uint32(G))
H=br
I=G
o: *_i32(a,uint32(I))=H+1
c:an=O-1
if an!=0{N=d
o=P
O=an
c=Q
goto x
}
goto w
y:k=base.I64_extend_i32_u(o)
d=N
P=o+1
Q=c+16
goto z
A:ay= *_i32(a,uint32(c))
e=ay+8
goto B
g:aQ= *_i32(a,uint32(C))
aR=int32(*_u8(a,uint32(aQ)+4))
if aR&32!=0{goto p
}
aS= *_i32(a,uint32(e))
aT=int32(*_u8(a,uint32(aS)+4))
if aT&32!=0{goto p
}
aU=int32(*_u8(a,uint32(c)+8))
if aU!=10{goto J
}
if t==0{v=s
goto d
}
aV= *_i32(a,uint32(c))
u= *_i32(a,uint32(b))
if aV!=u{h=u
goto h
}
aW=int32(*_u8(a,uint32(u)))
if aW&1==0{h=u
goto h
}
p:af=0
Fn13876(m,af,9037408,af)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
m.G0=n
J=0
goto k
q:aP= *_i32(a,uint32(B))
b=B
s=10
t=1
C=aP+8
goto g
C:if R&255!=7{goto i
}
w= *_i32(a,uint32(l0)+16)
az= *_i32(a,uint32(l0)+12)
ao= *_i64(a,uint32(d)+8)
S= *_i32(a,uint32(w+(az|base.I32_wrap_i64(ao))<<2))
if S== -1{goto K
}
x=S+w
T= *_i32(a,uint32(x)+24)
if T==d{z=x
goto r
}
p=x
q=T
L:bu= *_i64(a,uint32(p)+16)
if bu!=ao{goto j
}
if q==0{goto j
}
U= *_i32(a,uint32(q)+16)
aA= *_i32(a,uint32(d)+16)
if U!=aA{goto j
}
aB=Fn37983(m,q+20,d+20,U)
a=m.M
if aB==0{z=p
goto r
}
j:V= *_i32(a,uint32(p)+12)
if V== -1{goto M
}
y=V+w
W= *_i32(a,uint32(y)+24)
if W!=d{p=y
q=W
goto L
}
z=y
r:f=z
s:if f==0{goto i
}
X=int32(*_u8(a,uint32(f)+8))
switch X-7{case 0:b=f
s=X
t=0
C=f
goto g
default:case 3:goto N
}
i:aE=Fn13286(m,l0,d,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i=aE
goto G
K:f=0
goto s
M:f=0
goto s
N:aC= *_i32(a,uint32(f))
aD=int32(*_u8(a,uint32(aC)+16))
if aD==7{B=f
goto q
}
goto i
f:g=A
goto n
D:bv=int64(*_u32(a,uint32(l0)+20))
if uint64(k)<uint64(bv){goto O
}
P:g=0
goto n
O:aH= *_i32(a,uint32(l0)+16)
Z=aH+base.I32_wrap_i64(k)<<4
aI=int32(*_u8(a,uint32(Z)+8))
if aI!=0{A=Z
goto f
}
goto P
Q:A=Y
goto f
m:ad= *_i32(a,uint32(r)+12)
if ad!= -1{ac=ad
goto E
}
goto Q
F:aL= *_i32(a,uint32(g))
aM=int32(*_u8(a,uint32(aL)+16))
if aM==7{B=g
goto q
}
goto e
b:bc=int32(*_u8(a,uint32(b)+9))
if bc!=0{goto R
}
S:E= *_i32(a,uint32(e))
be=int32(*_u8(a,uint32(e)+9))
if be!=0{goto T
}
aj=E
U:bh= *_i32(a,uint32(b))
bi=Fn8604(m,bh,aj)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=int32(*_u8(a,uint32(b)+9))
if bk!=0{goto V
}
W:bm=int32(*_u8(a,uint32(e)+9))
if bm!=0{goto X
}
Y:if bi!=0{goto c
}
goto l
d:if v&255!=7{goto b
}
l= *_i32(a,uint32(b))
a7= *_i32(a,uint32(l))
if uint32(a7)<2{goto b
}
a8=Fn13279(m,l)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=a8
ba=int32(*_u8(a,uint32(l)+4))
if ba&64!=0{goto b
}
bb= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bb-1
goto b
h:bx= *_i64(a,uint32(h)+8)
aZ= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+8)=aZ
*_i64(a,uint32(b))=bx
a0= *_i32(a,uint32(h))
ag=a0-1
*_i32(a,uint32(h))=ag
if ag==0{goto Z
}
D= *_i32(a,uint32(b)+8)
if D&255==7{goto aa
}
if D&65280==0{v=D
goto d
}
ah= *_i32(a,uint32(b))
a6= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=a6+1
goto b
J:if t==0{v=s
goto d
}
aY= *_i32(a,uint32(b))
h=aY
goto h
Z:Fn11458(m,h)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=int32(*_u8(a,uint32(b)+8))
v=a2
goto d
aa:a3= *_i32(a,uint32(b))
a4=Fn13279(m,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=a4
goto b
R:ai= *_i32(a,uint32(b))
bd= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(ai)+4)=bd|32
goto S
T:bf= *_i32(a,uint32(E)+4)
*_i32(a,uint32(E)+4)=bf|32
bg= *_i32(a,uint32(e))
aj=bg
goto U
V:ak= *_i32(a,uint32(b))
bl= *_i32(a,uint32(ak)+4)
*_i32(a,uint32(ak)+4)=bl& -33
goto W
X:al= *_i32(a,uint32(e))
bn= *_i32(a,uint32(al)+4)
*_i32(a,uint32(al)+4)=bn& -33
goto Y
H:H=F
I=j
goto o
I:H=F
I=j
goto o
}
func Fn8916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var b,ai,e,v,c,k,w,p,d,x,q,f,aj,ak,i,al int32
var am,g,an,ao,y,z,ap,aq,l,A,B,j,C,D,E,F int32
var r,s,G,H,I,J,t,ar,K,L,N,O,P,n,as,Q int32
var at,R,au,S,av,T,U,h,u,V,aw,ax,ay,W,X,Y int32
var Z,az,aa,ab,ac,ad,o,aA,ae,aB,af,aC,ag,aD,ah,aE int32
var aF int32
b=l5
ai=m.G0
e=ai-32
m.G0=e
if uint32(l4)<uint32(l7){goto g
}
v=l7
h:if l9!=0{goto i
}
c=l7
j:if uint32(c)<uint32(l3){goto k
}
k=c
l:w= *_i32(a,uint32(l1))
if uint32(k)<=uint32(2147483646-w){goto m
}
*_i32(a,uint32(e))=k
Fn13872(m,1,8841582,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(e)+16)=p
Fn13872(m,1,8841582,e+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:v=l4
goto h
i:c=v
goto j
k:k=l3
goto l
m:p=w+k+1
d= *_i32(a,uint32(l0))
x= *_i32(a,uint32(d)+16)
if uint32(p)<=uint32(x){goto o
}
q=x
p:if q<0{goto n
}
f=q<<1
if uint32(f)<uint32(p){q=f
goto p
}
aj=int32(*_u8(a,uint32(d)+4))
if aj&64!=0{goto c
}
ak= *_i32(a,uint32(d))
if ak!=1{goto c
}
i=Fn11467(m,d,1,f,24)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=f
am= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=am& -513
l=i
d: *_i32(a,uint32(l0))=l
A=l
q:B=l3-c
if uint32(B)<=uint32(l3){goto r
}
j=0
s:if l6!=0{goto t
}
U=l2
h=j
u=c
u:V=u+1
if V!=0{goto v
}
w:ay= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ay+u
if l6!=0{goto b
}
if h==0{goto b
}
W=h&3
if W!=0{goto x
}
ab=h
y:if uint32(h-1)<3{goto b
}
ac=ab
z:ad= *_i32(a,uint32(l1))
o=1
*_i32(a,uint32(l1))=ad+o
aA= *_i32(a,uint32(l0))
*_u8(a,uint32(ad+aA)+20)=uint8(b)
ae= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ae+o
aB= *_i32(a,uint32(l0))
*_u8(a,uint32(ae+aB)+20)=uint8(b)
af= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=af+o
aC= *_i32(a,uint32(l0))
*_u8(a,uint32(af+aC)+20)=uint8(b)
ag= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ag+o
aD= *_i32(a,uint32(l0))
*_u8(a,uint32(ag+aD)+20)=uint8(b)
ah=ac-4
if ah!=0{ac=ah
goto z
}
b:m.G0=e+32
return
o:A=d
goto q
c:g=Fn11462(m,(f+28)&-8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g))=94489280513
*_i64(a,uint32(g)+8)=0
ao= *_i32(a,uint32(d)+16)
y=ao+1
if y!=0{goto A
}
B:ap=int32(*_u8(a,uint32(d)+4))
if ap&64!=0{l=g
goto d
}
aq= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aq-1
l=g
goto d
a:return
A:z=20
base.MemoryCopy(m,g+z,d+z,y)
goto B
r:j=B
goto s
t:if b!=48{r=l2
s=c
goto e
}
C=0
if l8|base.B2i32(l10!=C)==C{r=l2
s=c
goto e
}
D= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=D+1
if l8!=0{goto C
}
E=43
D: *_u8(a,uint32(A+D)+20)=uint8(E)
F=1
r=l2+F
s=c-F
e:if uint32(l3)<=uint32(c){goto f
}
G=j&3
if G!=0{goto E
}
N=j
F:if 4294967292<uint32(c-l3){goto f
}
O=N
G:P= *_i32(a,uint32(l1))
n=1
*_i32(a,uint32(l1))=P+n
as= *_i32(a,uint32(l0))
*_u8(a,uint32(P+as)+20)=uint8(b)
Q= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=Q+n
at= *_i32(a,uint32(l0))
*_u8(a,uint32(Q+at)+20)=uint8(b)
R= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=R+n
au= *_i32(a,uint32(l0))
*_u8(a,uint32(R+au)+20)=uint8(b)
S= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=S+n
av= *_i32(a,uint32(l0))
*_u8(a,uint32(S+av)+20)=uint8(b)
T=O-4
if T!=0{O=T
goto G
}
f:U=r
h= -1
u=s
goto u
C:E=45
goto D
E:H=G
I=j
H:J= *_i32(a,uint32(l1))
t=1
*_i32(a,uint32(l1))=J+t
ar= *_i32(a,uint32(l0))
*_u8(a,uint32(J+ar)+20)=uint8(b)
K=I-t
L=H-t
if L!=0{H=L
I=K
goto H
}
N=K
goto F
v:aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(l1))
base.MemoryCopy(m,aw+ax+20,U,V)
goto w
x:X=W
I:Y= *_i32(a,uint32(l1))
Z=1
*_i32(a,uint32(l1))=Y+Z
az= *_i32(a,uint32(l0))
*_u8(a,uint32(Y+az)+20)=uint8(b)
aa=X-Z
if aa!=0{X=aa
goto I
}
ab=h& -4
goto y
}
func Fn9198(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,aa,b,h,B,ab,s,ac,ad,C,D,ae,t,af,i,p int32
var u,E,ag,ah,ai,F,G,H,I,J,K,L,v,w,x,y int32
var aj,ak,al,am,an,f,g,ao,ap,N,O,aq,q,P,z,Q int32
var j,ar,as,at,A,R,k,S,T,l,au,av,aw,ax,ay,U int32
var r,az,aA,d,V,aB,n,aC,aD,aE,e,o,aF,aG,aH,W int32
var aI,X,aJ,aK,Y,aL,aM,aN,Z,aO,aP,aQ,aR int32
var aS,aT,aU int64
c=0
aa=m.G0
b=aa-32
m.G0=b
*_i32(a,uint32(b)+28)=c
*_i64(a,uint32(b)+16)=12
*_i32(a,uint32(l1)+8)=2
*_i32(a,uint32(b)+12)=c
h= *_i32(a,uint32(l0)+28)
if uint32(h-6)<=4294967290{goto o
}
s=l0+48
ac=int32(*_u8(a,uint32(l0)+56))
if ac==6{goto p
}
C=1
D=Fn11520(m,s,C)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if D!=0{t=D
goto e
}
F=s
G=C
H=4
q:v=F
w=9
x=H
y=G
f:Fn11503(m,w,y,0,x,v)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
g:m.G0=b+32
return
h:T=t+20
if k==0{goto i
}
l= *_i32(a,uint32(k))
au= *_i32(a,uint32(l)+24)
if au!=0{goto r
}
Fn13804(m,l+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l)+16)=6
ax= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(l)+8)=ax
i:ay= *_i32(a,uint32(b)+16)
U=0
r=Fn11253(m,T,af,8,ay|1,U,U,A,b+12,b+28)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn11186(m,A)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
d= *_i32(a,uint32(b)+12)
if r==0{goto s
}
if d==0{goto d
}
aM=int32(*_u8(a,uint32(d)+4))
if aM&64!=0{goto d
}
aN= *_i32(a,uint32(d))
Z=aN-1
*_i32(a,uint32(d))=Z
if Z!=0{goto d
}
Fn11415(m,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d:aP= *_i32(a,uint32(r)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=aP
aQ=int32(*_u16(a,uint32(r)+80))
aR=aQ|16
*_u16(a,uint32(r)+80)=uint16(aR)
goto g
j:j= *_i32(a,uint32(z))
ar= *_i32(a,uint32(j)+24)
if ar!=0{goto t
}
Fn13804(m,j+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(j)+16)=4
*_i64(a,uint32(j)+8)=0
u:A=P
R=z
k=Q
S=0
goto h
b:Fn11185(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*_u8(a,uint32(b)+16))
if ap&16!=0{q=c
goto k
}
N= *(*int32)(unsafe.Add(a,_consts[46]))
if N!=0{q=N
goto k
}
O=Fn11243(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[46]))=O
q=O
k:if f!=0{P=q
z=f
Q=g
goto j
}
A=q
R=0
k=g
S=1
goto h
v:Fn11185(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[47]))
am=Fn13505(m,J,8450230,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
P=am
z=i
Q=p
goto j
o:B=1
Fn11502(m,B,5)
a=m.M
ab=m.ExcPending
if ab==0{v=c
w=B
x=c
y=c
goto f
}
a:return
l:I=5
if h!=I{f=i
g=p
goto b
}
J=l0+112
K=9
L=int32(*_u8(a,uint32(l0)+120))
if L==K{goto v
}
if L==1{f=i
g=p
goto b
}
v=J
w=K
x=15
y=I
goto f
e:af= *_i32(a,uint32(t)+16)
if h==1{f=c
g=c
goto b
}
i=l0- -64
if uint32(h)<3{f=i
g=c
goto b
}
p=l0+80
if h==3{f=i
g=p
goto b
}
u=l0+96
E=4
ag=int32(*_u8(a,uint32(l0)+104))
if ag==E{goto w
}
ah=Fn11526(m,u,b+16,4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto l
}
F=u
G=E
H=0
goto q
p:ad= *_i32(a,uint32(s))
t=ad
goto e
w:aS= *_i64(a,uint32(u))
*_i64(a,uint32(b)+16)=aS
goto l
t:Fn11616(m,j,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto u
r:Fn11618(m,l)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto i
s: *_i32(a,uint32(b))=T
if d!=0{goto x
}
V=8646096
y: *_i32(a,uint32(b)+4)=V
Fn10898(m,0,2,9520647,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if S!=0{goto m
}
n= *_i32(a,uint32(R))
aC= *_i32(a,uint32(n)+24)
if aC!=0{goto z
}
Fn13804(m,n+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(n)+16)=4
aU=int64(*_i32(a,uint32(b)+28))
*_i64(a,uint32(n)+8)=aU
m:e= *_i32(a,uint32(b)+12)
if k==0{goto n
}
if e==0{goto n
}
o= *_i32(a,uint32(k))
aF= *_i32(a,uint32(o)+24)
if aF!=0{goto A
}
Fn13804(m,o+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
W= *_i32(a,uint32(b)+12)
*_i32(a,uint32(o)+8)=W
aI= *_i32(a,uint32(W)+4)
if aI&64!=0{goto B
}
X=262
C: *_i32(a,uint32(o)+16)=X
c: *_i32(a,uint32(l1)+8)=2
goto g
x:V=d+20
goto y
z:aT=int64(*_i32(a,uint32(b)+28))
Fn11616(m,n,aT)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto m
n:if e==0{goto c
}
aJ=int32(*_u8(a,uint32(e)+4))
if aJ&64!=0{goto c
}
aK= *_i32(a,uint32(e))
Y=aK-1
*_i32(a,uint32(e))=Y
if Y!=0{goto c
}
Fn11415(m,e)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
A:Fn11619(m,o,e)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto c
B:X=6
goto C
}
func Fn9312(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ai,d,aj,ak,b,f,g,c,v,w,p,al,h,am,q,B int32
var C,r,D,E,F,n,x,G,H,i,j,I,J,K,L,N int32
var O,P,Q,R,y,S,T,z,an,U,V,s,t,W,X,ao int32
var ap,Y,Z,aq,ar,A,aa,ab,ac,ad,as,at,u,ae,k,au int32
var av,e,aw,ax,o,af,ay,az,ag,aA,ah,aB,aC,l int32
ai=m.G0
d=ai-256
m.G0=d
switch l3{case 0:goto e
case 1:goto f
default:}
base.MemoryFill(m,d,int32(0),int32(256))
s=l1
t=l2
W=l3& -2
g:X=int32(*_u8(a,uint32(s)))
ao=int32(*_u8(a,uint32(t)))
ap=ao-X
*_u8(a,uint32(d+X))=uint8(ap)
Y=1
Z=int32(*_u8(a,uint32(s+Y)))
aq=int32(*_u8(a,uint32(t+Y)))
ar=aq-Z
*_u8(a,uint32(d+Z))=uint8(ar)
A=2
aa=s+A
ab=t+A
ac=W-A
if ac!=0{s=aa
t=ab
W=ac
goto g
}
if l3&1!=0{goto h
}
i:u= *_i32(a,uint32(l0)+16)
if u==0{goto b
}
ae=l0+20
k=0
j:au=int32(*_u8(a,uint32(k+ae)))
av=int32(*_u8(a,uint32(d+au)))
if av!=0{goto k
}
ah=k+1
if u!=ah{k=ah
goto j
}
b:aB=int32(*_u8(a,uint32(l0)+4))
if aB&64!=0{l=l0
goto a
}
aC= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aC+1
l=l0
a:m.G0=d+256
return l
f:b= *_i32(a,uint32(l0)+16)
if b==0{goto b
}
f=int32(*_u8(a,uint32(l2)))
g=int32(*_u8(a,uint32(l1)))
c=0
v=b-1
w=b+3
l:p=l0+c
al=int32(*_u8(a,uint32(p+20)))
if g==al{goto m
}
U=1
V=c+U
if b!=V{c=V
v=v-U
w=w+3
goto l
}
goto b
e:aj=int32(*_u8(a,uint32(l0)+4))
if aj&64!=0{l=l0
goto a
}
ak= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=ak+1
l=l0
goto a
m:h=Fn11462(m,(b+28)&-8)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
*_i32(a,uint32(h)+16)=b
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
if c!=0{goto n
}
o:q=h+c
*_u8(a,uint32(q+20))=uint8(f)
B=q+21
if b-1==c{z=B
goto d
}
C=c^ -1+b
if C&3!=0{goto p
}
x=B
G=C
H=p+20
q:if uint32(b-c-2)<3{z=x
goto d
}
i=x
j=H+2
I=G
r:J=int32(*_u8(a,uint32(j)))
if J==g{goto s
}
K=J
t: *_u8(a,uint32(i+1))=uint8(K)
L=int32(*_u8(a,uint32(j-1)))
if L==g{goto u
}
N=L
v: *_u8(a,uint32(i))=uint8(N)
O=int32(*_u8(a,uint32(j+1)))
if O==g{goto w
}
P=O
x: *_u8(a,uint32(i+2))=uint8(P)
Q=int32(*_u8(a,uint32(j+2)))
if Q==g{goto y
}
R=Q
z: *_u8(a,uint32(i+3))=uint8(R)
y=4
S=i+y
T=I-y
if T!=0{i=S
j=j+y
I=T
goto r
}
z=S
d:an=0
*_u8(a,uint32(z))=uint8(an)
l=h
goto a
c:return 0
n:base.MemoryCopy(m,h+20,l0+20,c)
goto o
p:r=0
A:D=21
E=int32(*_u8(a,uint32(r+p+D)))
if E==g{goto B
}
F=E
C: *_u8(a,uint32(r+q+D))=uint8(F)
n=r+1
if w&3!=n{r=n
goto A
}
x=n+q+21
G=v-n
H=n+p+20
goto q
B:F=f
goto C
s:K=f
goto t
u:N=f
goto v
w:P=f
goto x
y:R=f
goto z
h:ad=int32(*_u8(a,uint32(aa)))
as=int32(*_u8(a,uint32(ab)))
at=as-ad
*_u8(a,uint32(d+ad))=uint8(at)
goto i
k:e=Fn11462(m,(u+28)&-8)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
*_i32(a,uint32(e)+16)=u
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
if k!=0{goto D
}
E:ax= *_i32(a,uint32(l0)+16)
o=k+20
F:af=int32(*_u8(a,uint32(l0+o)))
ay=int32(*_u8(a,uint32(d+af)))
az=ay+af
*_u8(a,uint32(o+e))=uint8(az)
ag=o+1
if uint32(o-19)<uint32(ax){o=ag
goto F
}
aA=0
*_u8(a,uint32(e+ag))=uint8(aA)
l=e
goto a
D:base.MemoryCopy(m,e+20,ae,k)
goto E
}
func Fn9325(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,ai,J,aj,K,x,ak,al,L,N,am,O,P,Q,R,an int32
var y,n,f,ao,S,T,ap,d,r,z,s,e,b,o,U,c int32
var aq,ar,as,at,au,av,aw,ax,ay,A,B,C,D,az,aA,V int32
var W,aB,aC,X,Y,E,t,k,Z,p,F,u,aa,G,ab,ac int32
var g,i,j,v,q,ad,ae,aD,aE,aF,h,w,l,af,ag,ah int32
var aG,H int32
I=1
ai= *_i32(a,uint32(l0)+28)
if ai!=I{goto k
}
x=l0+48
ak=int32(*_u8(a,uint32(l0)+56))
if ak==6{goto l
}
L=1
N=Fn11520(m,x,L)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
if N!=0{y=N
goto f
}
O=L
P=9
Q=x
R=4
m:Fn11503(m,P,O,0,R,Q)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
return
f:n= *_i32(a,uint32(y)+16)
f=Fn11462(m,(n+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
*_i32(a,uint32(f)+16)=n
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
S=f+20
if n!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
T=0
*_u8(a,uint32(n+S))=uint8(T)
ap=m.G0
d=ap-16
m.G0=d
r= *_i32(a,uint32(f)+16)
if r==T{goto p
}
z=f+20
s=z+r
e=z
b=z
o=r
q:U=int32(*_u8(a,uint32(e)))
if U!=92{goto g
}
c=e+1
if uint32(s)<=uint32(c){goto g
}
aq=int32(*_u8(a,uint32(c)))
switch aq-92{case 0:goto r
default:case 5:goto s
case 6:goto t
case 10:goto u
case 18:goto v
case 22:goto w
case 24:goto x
case 26:goto y
case 28:goto z
}
h:X=0
Y=1
E=int32(*_i8(a,uint32(e)+1))
if E<48{g=c
i=X
j=Y
goto b
}
if 55<uint32(E){g=c
i=X
j=Y
goto b
}
*_u8(a,uint32(d)+12)=uint8(E)
t=e+2
k=r+f+19-e
if k==1{v=t
q=k
goto d
}
Z=1
p=0
F=int32(*_i8(a,uint32(t)))
if F<48{g=t
i=Z
j=p
goto b
}
if 55<uint32(F){g=t
i=Z
j=p
goto b
}
*_u8(a,uint32(d)+13)=uint8(F)
u=e+3
if k==2{v=u
q=k
goto d
}
aa=2
G=int32(*_i8(a,uint32(u)))
if G<48{g=u
i=aa
j=p
goto b
}
if 55<uint32(G){g=u
i=aa
j=p
goto b
}
*_u8(a,uint32(d)+14)=uint8(G)
ab=e+4
ac=3
if k==ac{v=ab
q=k
goto d
}
g=ab
i=ac
j=p
b:if j!=0{goto A
}
v=g
q=i
d:ad=d+12
ae=0
*_u8(a,uint32(ad+q))=uint8(ae)
aD=Fn37981(m,ad,ae,8)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
*_u8(a,uint32(b))=uint8(aD)
w=v-1
l=o-q
e:af=1
ag=b+af
ah=w+af
if uint32(ah)<uint32(s){e=ah
b=ag
o=l
goto q
}
if l==0{goto B
}
aG=0
*_u8(a,uint32(ag))=uint8(aG)
H=l
i: *_i32(a,uint32(f)+16)=H
m.G0=d+16
return
k:J=1
Fn11502(m,J,J)
a=m.M
aj=m.ExcPending
if aj==0{K=0
O=K
P=I
Q=0
R=K
goto m
}
c:return
l:al= *_i32(a,uint32(x))
y=al
goto f
n:base.MemoryCopy(m,S,y+20,n)
goto o
p:H=0
goto i
a:w=h
l=o-1
goto e
g: *_u8(a,uint32(b))=uint8(U)
w=e
l=o
goto e
z:A=e+2
if uint32(s)<=uint32(A){goto h
}
B=int32(*_u8(a,uint32(A)))
if base.B2i32(uint32(B-48)<10)|base.B2i32(uint32(B|32-97)<6)==0{goto h
}
*_u8(a,uint32(d)+12)=uint8(B)
C=e+3
if uint32(s)<=uint32(C){goto j
}
D=int32(*_u8(a,uint32(C)))
if base.B2i32(uint32(D-48)<10)|base.B2i32(uint32(D|32-97)<6)==0{goto j
}
az=0
*_u8(a,uint32(d)+14)=uint8(az)
*_u8(a,uint32(d)+13)=uint8(D)
V=C
W= -3
C:aB=Fn37981(m,d+12,0,16)
a=m.M
aC=m.ExcPending
if aC!=0{goto c
}
*_u8(a,uint32(b))=uint8(aB)
w=V
l=W+o
goto e
r:ay=92
*_u8(a,uint32(b))=uint8(ay)
h=c
goto a
u:ax=12
*_u8(a,uint32(b))=uint8(ax)
h=c
goto a
t:aw=8
*_u8(a,uint32(b))=uint8(aw)
h=c
goto a
y:av=11
*_u8(a,uint32(b))=uint8(av)
h=c
goto a
x:au=9
*_u8(a,uint32(b))=uint8(au)
h=c
goto a
s:at=7
*_u8(a,uint32(b))=uint8(at)
h=c
goto a
w:as=13
*_u8(a,uint32(b))=uint8(as)
h=c
goto a
v:ar=10
*_u8(a,uint32(b))=uint8(ar)
h=c
goto a
j:aA=0
*_u8(a,uint32(d)+13)=uint8(aA)
V=A
W= -2
goto C
A:aF=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(b))=uint8(aF)
h=g
goto a
B:H=0
goto i
}
func Fn9354(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,ah,d,z,A,ai,o,aj,ak,B,C,al,c,p,am,D int32
var an,ao,E,F,G,H,I,J,K,ap,aq,q,ar,as,at,au int32
var av,L,aw,b,ax,N,ay,az,aA,r,aB,s,O,P,t,j int32
var k,Q,aC,e,g,aD,R,aE,aF,aG,aH,l,aI,S,T,U int32
var V,aJ,W,u,h,v,X,f,i,aK,Y,aL,aM,Z,aN,aa int32
var ab,ac,n,aO,aP int32
var ad,aQ,w,x,ae,aR,af,ag int64
y=0
ah=m.G0
d=ah-16
m.G0=d
*_i64(a,uint32(d)+8)=1
z= *_i32(a,uint32(l0)+28)
if uint32(z-3)<=4294967293{goto h
}
o=l0+48
aj=int32(*_u8(a,uint32(l0)+56))
if aj==6{goto i
}
B=1
C=Fn11520(m,o,B)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if C!=0{c=C
goto c
}
H=9
I=o
J=B
K=4
j:Fn11503(m,H,J,0,K,I)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:m.G0=d+16
return
d:q= *_i32(a,uint32(c)+16)
if uint64(base.I64_extend_i32_u(q))<=uint64(x){goto k
}
L=1
aw=base.I32_div_u_s(q-L,base.I32_wrap_i64(x))
b=Fn13258(m,aw+L)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if b==0{goto l
}
N=1
ay=Fn13262(m,b,N,N)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay== -1{goto m
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=b
r=c+20
aB= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(b)+20)
O=aB+s<<4
P= *_i32(a,uint32(c)+16)
ae= *_i64(a,uint32(d)+8)
aR=base.I64_div_s(base.I64_extend_i32_u(P),ae)
t=base.I32_wrap_i64(aR)
if t==0{goto n
}
j=O
k=r
Q=t
af=ae
o:aC= *(*int32)(unsafe.Add(a,_consts[48]))
if aC!=0{goto b
}
e=base.I32_wrap_i64(af)
if 2<=uint32(e){goto p
}
if e==0{goto q
}
aG=int32(*_u8(a,uint32(k)))
aH= *_i32(a,uint32(aG<<2)+uint32(_consts[8]))
l=aH
e:aI= *_i32(a,uint32(l)+4)
*_i32(a,uint32(j))=l
if aI&64!=0{goto r
}
S=262
s: *_i32(a,uint32(j+8))=S
T=j+16
ag= *_i64(a,uint32(d)+8)
U=k+base.I32_wrap_i64(ag)
V=Q-1
if V!=0{j=T
k=U
Q=V
af=ag
goto o
}
aJ= *_i32(a,uint32(c)+16)
W=aJ
u=T
h=U
v=t+s
t:X=W+r
if X!=h{goto u
}
n=v
v: *_i32(a,uint32(b)+32)=0
*_i64(a,uint32(b)+40)=base.I64_extend_i32_u(n)
aO= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=n
aP= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aP+(n-aO)
goto b
f:if 0<w{x=w
goto d
}
Fn11511(m,2,9435437,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
w:aQ= *_i64(a,uint32(d)+8)
w=aQ
goto f
g:H=E
I=F
J=G
K=0
goto j
h:A=1
Fn11502(m,A,2)
a=m.M
ai=m.ExcPending
if ai==0{E=A
F=y
G=y
goto g
}
a:return
c:if z==1{goto x
}
p=l0- -64
am=int32(*_u8(a,uint32(l0)+72))
if am==4{goto y
}
D=2
an=Fn11526(m,p,d+8,D)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto w
}
E=9
F=p
G=D
goto g
i:ak= *_i32(a,uint32(o))
c=ak
goto c
x:x=1
goto d
y:ad= *_i64(a,uint32(p))
*_i64(a,uint32(d)+8)=ad
w=ad
goto f
k:if q==0{goto z
}
ar=Fn13254(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ar
at=int32(*_u8(a,uint32(c)+4))
if at&64==0{goto A
}
B:Fn11570(m,l1,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
z: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
A:au= *_i32(a,uint32(c))
*_i32(a,uint32(c))=au+1
goto B
l: *_i32(a,uint32(l1)+8)=1
goto b
m:Fn11415(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
n:W=P
u=O
h=r
v=s
goto t
p:g=Fn11465(m,e,1,24)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(g)+16)=e
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
R=g+20
if e!=0{goto C
}
D:aE=0
*_u8(a,uint32(e+R))=uint8(aE)
l=g
goto e
C:base.MemoryCopy(m,R,k,e)
goto D
q:aF= *(*int32)(unsafe.Add(a,_consts[7]))
l=aF
goto e
r:S=6
goto s
u:f=X-h
if 2<=uint32(f){goto E
}
aM=int32(*_u8(a,uint32(h)))
Z= *_i32(a,uint32(aM<<2)+uint32(_consts[8]))
aN=int32(*_u8(a,uint32(Z)+4))
if aN&64!=0{goto F
}
aa=262
G:ab=Z
ac=aa
H: *_i32(a,uint32(u)+8)=ac
*_i32(a,uint32(u))=ab
n=v+1
goto v
E:i=Fn11465(m,f,1,24)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(i)+16)=f
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
Y=i+20
if f!=0{goto I
}
J:aL=0
*_u8(a,uint32(f+Y))=uint8(aL)
ab=i
ac=262
goto H
I:base.MemoryCopy(m,Y,h,f)
goto J
F:aa=6
goto G
}
func Fn9595(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,at,b,n,au,p,av,C,aw,ax,P,ay,az,e,i,aA int32
var aB,D,aC,aD,aE,Q,aF,k,R,j,aG,q,aH,S,aI,E int32
var F,T,U,V,r,W,s,X,aJ,Y,Z,aK,aa,aL,aM,f int32
var c,g,aN,aO,aP,aQ,aR,d,G,aS,aT,H,t,aU,I,ab int32
var aV,ac,ad,J,aW,o,ae,aX,aY,af,ag,u,K,ah,ai,aZ int32
var v,aj,a0,a1,w,l,a2,ak,a3,L,N,al,am,an,x,ao int32
var y,ap,aq,a4,a5,a6,a7,a8,a9 int32
var z,ba,bb,O,A,ar,B,bc,as int64
h=0
z=0
at=m.G0
b=at-32
m.G0=b
*_i64(a,uint32(b)+24)=z
n= *_i32(a,uint32(l0)+28)
if 5<=uint32(n){goto l
}
if n==0{goto m
}
C=l0+48
aw=int32(*_u8(a,uint32(l0)+56))
if aw==6{goto n
}
P=Fn11520(m,C,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if P!=0{e=P
goto i
}
Fn11503(m,9,1,0,4,C)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:m.G0=b+32
return
l:Fn11502(m,0,4)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
p=0
Fn11503(m,1,p,p,p,p)
a=m.M
av=m.ExcPending
if av==0{goto b
}
a:return
c:bb= *_i64(a,uint32(b)+24)
aN=Fn11972(m,l0,g,bb,f)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN== -1{goto b
}
if c==0{goto o
}
d= *_i32(a,uint32(c))
G= *_i32(a,uint32(d)+24)
if G==0{goto p
}
H= *_i32(a,uint32(d)+8)
if H&4!=0{goto q
}
J= *_i32(a,uint32(d)+20)
if J==0{goto d
}
aW= *_i32(a,uint32(d)+16)
o=aW+16
ae=J<<5
B=z
r:aX=int32(*_u8(a,uint32(o-8)))
if aX!=0{goto s
}
as=B
t:af=32
ag=ae-af
if ag!=0{o=o+af
ae=ag
B=as
goto r
}
u=J
K=H
j:if u==0{goto d
}
ah=u
ai=32-K<<2&16
u:aZ= *_i32(a,uint32(d)+16)
v=aZ
aj=ah
v:a0=int32(*_u8(a,uint32(v+8)))
switch a0{case 0:goto f
default:case 8:goto w
}
e:a7= *(*int32)(unsafe.Add(a,_consts[49]))
a8= *_i32(a,uint32(a7)+4)
*_i32(a,uint32(b))=a8
Fn11511(m,2,9202981,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
m:f=h
c=h
g=h
goto c
i:if n==1{goto x
}
i=l0- -64
aA=int32(*_u8(a,uint32(l0)+72))
if aA!=7{goto y
}
if uint32(n)<3{f=h
c=i
g=e
goto c
}
D=l0+80
aC=int32(*_u8(a,uint32(l0)+88))
if aC==4{goto z
}
aD=Fn11526(m,D,b+24,3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto k
}
Q=0
Fn11503(m,9,3,Q,Q,D)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
n:ax= *_i32(a,uint32(C))
e=ax
goto i
x:f=h
c=0
g=e
goto c
y:Fn11503(m,9,2,0,6,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
k:if n!=4{f=h
c=i
g=e
goto c
}
k=l0+96
R=int32(*_u8(a,uint32(l0)+104))
if R==8{goto A
}
Y=R
B:if Y&255==1{f=h
c=i
g=e
goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[50]))
if Z==0{goto C
}
aa=4
aL= *_i32(a,uint32(Z)+4)
Fn11503(m,aa,aa,aL+20,0,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
z:ba= *_i64(a,uint32(D))
*_i64(a,uint32(b)+24)=ba
goto k
A:j= *(*int32)(unsafe.Add(a,_consts[50]))
if j==0{goto D
}
aG= *_i32(a,uint32(k))
q= *_i32(a,uint32(aG)+16)
if j==q{goto E
}
aH=int32(*_u8(a,uint32(j)+16))
if aH&1!=0{goto F
}
V=q
G:r= *_i32(a,uint32(V)+8)
W=base.B2i32(r==j)
if r==j{s=W
goto g
}
if r!=0{V=r
goto G
}
s=W
g:X=s
H:if X!=0{goto I
}
aJ=int32(*_u8(a,uint32(l0)+104))
Y=aJ
goto B
D:f=k
c=i
g=e
goto c
E:f=k
c=i
g=e
goto c
F:S= *_i32(a,uint32(q)+312)
if S==0{goto J
}
aI= *_i32(a,uint32(q)+328)
E=aI
F=S-1
K:T= *_i32(a,uint32(E))
U=base.B2i32(T==j)
if T==j{s=U
goto g
}
if F!=0{E=E+4
F=F-1
goto K
}
s=U
goto g
J:X=0
goto H
I:f=k
c=i
g=e
goto c
C:Fn11503(m,9,4,0,19,k)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
o: *_i32(a,uint32(b)+16)=7
*_i32(a,uint32(b)+8)=23707240
aP= *(*int32)(unsafe.Add(a,_consts[51]))
aQ= *_i32(a,uint32(l0)+16)
Fn11631(m,aP,aQ,8551057,6,b+8)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
d:a4= *(*int32)(unsafe.Add(a,_consts[51]))
a5= *_i32(a,uint32(l0)+16)
Fn11631(m,a4,a5,8551057,6,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
p:aS= *_i32(a,uint32(d)+8)
aT= *_i32(a,uint32(d)+20)
u=aT
K=aS
goto j
q:t= *_i32(a,uint32(d)+20)
if t==G{ah=G
ai=16
goto u
}
if t==0{goto d
}
aU= *_i32(a,uint32(d)+16)
I=aU+8
ab=t<<4
O=z
A=z
L:aV=int32(*_u8(a,uint32(I)))
if aV!=0{goto M
}
ar=A
N:ac=16
ad=ab-ac
if ad!=0{I=I+ac
ab=ad
O=O+1
A=ar
goto L
}
u=t
K=H
goto j
M:if O!=A{goto e
}
ar=A+1
goto N
s:aY= *_i32(a,uint32(o+8))
if aY!=0{goto e
}
bc= *_i64(a,uint32(o))
if bc!=B{goto e
}
as=B+1
goto t
f:aq=aj-1
if aq!=0{v=v+ai
aj=aq
goto v
}
goto d
w:a1= *_i32(a,uint32(v))
w= *_i32(a,uint32(a1)+16)
l= *(*int32)(unsafe.Add(a,_consts[49]))
if w==l{goto f
}
a2=int32(*_u8(a,uint32(l)+16))
if a2&1!=0{goto O
}
an=w
P:x= *_i32(a,uint32(an)+8)
ao=base.B2i32(x==l)
if x==l{y=ao
goto h
}
if x!=0{an=x
goto P
}
y=ao
h:ap=y
Q:if ap==0{goto e
}
goto f
O:ak= *_i32(a,uint32(w)+312)
if ak==0{goto R
}
a3= *_i32(a,uint32(w)+328)
L=a3
N=ak-1
S:al= *_i32(a,uint32(L))
am=base.B2i32(al==l)
if al==l{y=am
goto h
}
if N!=0{L=L+4
N=N-1
goto S
}
y=am
goto h
R:ap=0
goto Q
}
func Fn11172(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aS,aT,w,aU,b,aV,x,L,ae,af,aW,N,aX,ag,ah,aY int32
var c,O,ai,aj,P,ak,y,al,am,Q,an,z,ao,R,S,ap int32
var A,aq,ar,e,d,f,n,aZ,B,C,T,U,as,V,at,au int32
var W,o,p,q,i,j,k,D,E,av,aw,X,ax,ay,az,F int32
var G,a0,a1,a2,a3,Y,a4,a5,a6,a7,a8,r,s,a9,aA,ba int32
var bb,bc,bd,H,be,Z,aB,bf,bg,bh,bi,t,bj,bk,bl,bm int32
var aa,bn,ab,bo,bp,aC,u,v,bq,aD,br,aE,bs,aF,g,aG int32
var l,bt,bu,bv,aH,I,aI,bw,aJ,aK,bx,by,aL,ac,aM,bz int32
var J,bA,bB,aN,bC,bD,bE,bF,aO,bG,K,aP,bH,bI,ad,aQ int32
var bJ,h,aR int32
_,_,_,_=a1,a4,bE,bI
if l3&1024==0{goto n
}
o:w=0
aU=m.G0
b=aU-4160
m.G0=b
*_i32(a,uint32(b)+52)=w
aV=int32(*_u8(a,uint32(l2)))
switch aV-97{case 0:goto p
default:ah= -1
case 2:goto q
case 17:L=w
ae=1
goto i
case 22:goto r
case 23:goto s
}
t:if ah== -1{goto u
}
if l3&16384!=0{goto v
}
a2=Fn10879(m,l1,b- -64)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto j
}
h=w
b:m.G0=b+4160
aR=h
w:return aR
n:aS=Fn10881(m,l1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{aR=0
goto w
}
goto o
a:return 0
i:if ae!=0{goto x
}
af=L|268435456
y:aW=Fn37988(m,l2,43)
a=m.M
if aW!=0{goto z
}
N=af
A:aX=Fn37988(m,l2,110)
a=m.M
if aX!=0{goto B
}
ag=N
C: *_i32(a,uint32(b+60))=ag
ah=0
goto t
d:L=x
ae=0
goto i
q:x=4096
goto d
s:x=20480
goto d
p:x=4097
goto d
r:x=36864
goto d
x:af=67108864
goto y
z:N=L|335544320
goto A
B:ag=N|4
goto C
u: *_i32(a,uint32(b))=l2
Fn11194(m,27830676,0,l3,34,8761475,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
h=w
goto b
j:Y= *_i32(a,uint32(b)+60)
if l3&2048==0{goto D
}
*_i32(a,uint32(b)+32)=Y
*_i32(a,uint32(b)+36)=b- -64
a4=Fn13850(m,b+52,0,8607076,b+32)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(b)+52)
a7=Fn11203(m,a6,b+56)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
switch a7{case 0:goto E
case 1:goto f
default:}
D: *_i32(a,uint32(b)+16)=438
H=Fn14064(m,b- -64,Y,b+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if H!= -1{goto F
}
G:ad=0
aQ= *_i32(a,uint32(b)+52)
if aQ==ad{h=ad
goto b
}
Fn11415(m,aQ)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
h=ad
goto b
v:c=b- -64
O=4095
if(c^l1)&3!=0{goto H
}
if l1&3==0{goto I
}
ai=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(c))=uint8(ai)
if ai==0{goto J
}
aj=1
P=c+aj
ak=4094
y=l1+aj
if y&3==0{e=P
d=y
f=ak
n=1
goto e
}
al=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(P))=uint8(al)
if al==0{i=P
j=y
k=ak
goto c
}
am=2
Q=c+am
an=4093
z=l1+am
if z&3==0{e=Q
d=z
f=an
n=1
goto e
}
ao=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(Q))=uint8(ao)
if ao==0{i=Q
j=z
k=an
goto c
}
R=3
S=c+R
ap=4092
A=l1+R
if A&R==0{e=S
d=A
f=ap
n=1
goto e
}
aq=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(S))=uint8(aq)
if aq==0{i=S
j=A
k=ap
goto c
}
ar=4
e=c+ar
d=l1+ar
f=4091
n=1
e:if n==0{F=e
G=d
goto g
}
aZ=int32(*_u8(a,uint32(d)))
if aZ==0{o=e
p=d
q=f
goto h
}
if uint32(f)<4{o=e
p=d
q=f
goto h
}
B=e
C=d
T=f
K:U= *_i32(a,uint32(C))
as= -2139062144
if(16843008-U|U)&as!=as{i=B
j=C
k=T
goto c
}
*_i32(a,uint32(B))=U
V=4
at=B+V
au=C+V
W=T-V
if 3<uint32(W){B=at
C=au
T=W
goto K
}
o=at
p=au
q=W
h:if q==0{F=o
G=p
goto g
}
i=o
j=p
k=q
c:D=i
E=j
av=k
L:aw=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(D))=uint8(aw)
if aw==0{F=D
G=E
goto g
}
X=1
ax=D+X
ay=E+X
az=av-X
if az!=0{D=ax
E=ay
av=az
goto L
}
F=ax
G=ay
g:a0=0
*_u8(a,uint32(F))=uint8(a0)
a1=Fn37997(m,G)
a=m.M
goto j
H:o=c
p=l1
q=O
goto h
I:e=c
d=l1
f=O
n=1
goto e
J:i=c
j=l1
k=O
goto c
f:bb= *_i32(a,uint32(b)+52)
Fn11415(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(b)+56)
h=bd
goto b
E:if l4==0{goto f
}
r=Fn37997(m,b- -64)
a=m.M
s=Fn11462(m,(r+28)&-8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(s)+16)=r
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
aA=s+20
if r!=0{goto M
}
N: *_i32(a,uint32(l4))=s
ba=0
*_u8(a,uint32(r+aA))=uint8(ba)
goto f
M:base.MemoryCopy(m,aA,b- -64,r)
goto N
F:Z= *_i32(a,uint32(b)+52)
aB=l3&128
if aB!=0{goto O
}
bl=Fn11161(m,H,l2,Z,base.B2i32(Y&1==0))
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
aa=bl
P: *_i32(a,uint32(b)+56)=aa
bn=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if bn==1{goto Q
}
aC=aa
R:if aC!=0{goto S
}
bI=Fn14042(m,H)
a=m.M
goto G
O:if Z!=0{goto T
}
bh=Fn11447(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
t=bh
U:base.MemoryFill(m,t,int32(0),int32(168))
*_i64(a,uint32(t)+8)=34359738400
*_i32(a,uint32(t)+4)=H
bj=Fn11205(m,27830688,t,Z,l2)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
aa=bj
goto P
T:bf=Fn11413(m,168)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
t=bf
goto U
Q:ab=0
Fn8856(m,ab,ab,ab)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(b)+56)
aC=bp
goto R
S:if l4!=0{goto V
}
W:aE= *_i32(a,uint32(b)+52)
if aE!=0{goto X
}
Y:aF= *_i32(a,uint32(b)+56)
if aB!=0{goto Z
}
K=aF
aa:if l3&32768==0{h=K
goto b
}
aP= *_i32(a,uint32(K)+4)
bH= *_i32(a,uint32(aP)+8)
*_i32(a,uint32(aP)+8)=bH|8
h=K
goto b
V:u=Fn37997(m,b- -64)
a=m.M
v=Fn11462(m,(u+28)&-8)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(v)+16)=u
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
aD=v+20
if u!=0{goto ab
}
ac: *_i32(a,uint32(l4))=v
br=0
*_u8(a,uint32(aD+u))=uint8(br)
goto W
ab:base.MemoryCopy(m,aD,b- -64,u)
goto ac
X:Fn11415(m,aE)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto Y
Z:g= *_i32(a,uint32(aF)+4)
aG= *_i32(a,uint32(g)+8)
if aG&4==0{goto ad
}
aM=aG
ae:bz= *_i32(a,uint32(g)+48)
if bz&61440==32768{aO=aM
goto k
}
if l4!=0{goto af
}
ag:bD= *_i32(a,uint32(b)+56)
bE=Fn11207(m,bD,3)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
h=0
goto b
k: *_i32(a,uint32(g)+8)=aO|16
bG= *_i32(a,uint32(b)+56)
K=bG
goto aa
ad:l= *_i32(a,uint32(g))
if l!=0{goto ah
}
bw= *_i32(a,uint32(g)+4)
aJ=bw
ai:aK=Fn14066(m,aJ,g+24)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *_i32(a,uint32(g)+8)
if aK!=0{goto aj
}
aL=4
ak:ac=by&-5|aL
*_i32(a,uint32(g)+8)=ac
if aK!=0{aO=ac
goto k
}
aM=ac
goto ae
ah:bt= *_i32(a,uint32(l)+68)
if bt<0{goto al
}
bv=Fn37920(m,l)
a=m.M
aH= *_i32(a,uint32(l)+56)
if bv==0{I=aH
goto l
}
Fn37921(m,l)
a=m.M
I=aH
l:if I<0{goto am
}
aI=I
an:aJ=aI
goto ai
al:bu= *_i32(a,uint32(l)+56)
I=bu
goto l
am: *(*int32)(unsafe.Add(a,_consts[53]))=8
aI= -1
goto an
aj:aL=0
goto ak
af:J= *_i32(a,uint32(l4))
bA=int32(*_u8(a,uint32(J)+4))
if bA&64!=0{goto m
}
bB= *_i32(a,uint32(J))
aN=bB-1
*_i32(a,uint32(J))=aN
if aN!=0{goto m
}
Fn11415(m,J)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
m: *_i32(a,uint32(l4))=0
goto ag
}
func Fn11548(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var al,am,an,b,j,ao,z,r,ap,aq,ar,A,B,as,l,s int32
var at,C,au,av,D,n,E,aw,g,h,F,ax,t,G,H,ay int32
var I,az,J,K,L,o,p,N,O,P,Q,R,S,T,c,d int32
var U,V,W,X,Y,Z,aa,ab,aA,aB,e,aC,aD,ac,aE,aF int32
var aG,u,aH,aI,ad,k,i,aJ,ae,aK,v,w,aL,af,aM,x int32
var y,aN,ag,q,aO,ah,ai,aP,aQ,aR,aS,aj,aT,aU,aV,aW int32
var aX,ak,f int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int64
al=m.G0
am=m.G4
if al-am<65536{goto i
}
an=m.G0
b=an-48
m.G0=b
j= *_i32(a,uint32(l1)+16)
if j&268435539!=0{goto j
}
if j&4096==0{goto k
}
l:A= *_i32(a,uint32(l1)+292)
if A==0{goto m
}
aA=m.T0[A].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=aA
d:e= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(e)+20)
aD= *_i32(a,uint32(aC)+64)
ac=m.T0[aD].(func(*base.Module,int32)int32)(m,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if ac==0{goto n
}
aj=0
Fn12023(m,ac,e,l1,b+32,l2,l3,l4,aj)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=int32(*_u8(a,uint32(b)+40))
if aU==0{goto o
}
Fn13803(m,b+32)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
f=aj
b:m.G0=b+48
return f
i:base.Wasm_trap_unreachable()
for{}
e:ak=0
*_i32(a,uint32(l0)+8)=ak
*_i32(a,uint32(l0))=ak
f= -1
goto b
j:ao= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+16)=ao
if j&1!=0{r=9204602
goto f
}
if j&2!=0{r=9200894
goto f
}
if j&268435456!=0{goto p
}
z=9201108
q:r=z
f:Fn13876(m,0,r,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto e
p:z=9202714
goto q
a:return 0
k:aq=Fn11543(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto e
}
goto l
m:B=Fn13602(m,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=B
l= *_i32(a,uint32(l1)+24)
if l==0{goto d
}
s=B+32
at=int32(*_u8(a,uint32(l1)+19))
if at&2==0{goto g
}
C= *_i32(a,uint32(l1)+216)
if C==0{goto g
}
au= *(*int32)(unsafe.Add(a,_consts[29]))
av= *_i32(a,uint32(au+C))
D=av
r:n= *_i32(a,uint32(D))
E=n+l<<4
aw=int32(*_u8(a,uint32(l1)))
if aw!=1{goto s
}
L=l&3
if L!=0{goto t
}
S=s
T=n
u:if uint32((l-1)&268435455)<3{goto d
}
c=S
d=T
v:a0= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=a0
a1= *_i64(a,uint32(d))
*_i64(a,uint32(c))=a1
U=24
a2= *_i64(a,uint32(d+U))
*_i64(a,uint32(c+U))=a2
V=16
a3= *_i64(a,uint32(d+V))
*_i64(a,uint32(c+V))=a3
W=40
a4= *_i64(a,uint32(d+W))
*_i64(a,uint32(c+W))=a4
X=32
a5= *_i64(a,uint32(d+X))
*_i64(a,uint32(c+X))=a5
Y=48
a6= *_i64(a,uint32(d+Y))
*_i64(a,uint32(c+Y))=a6
Z=56
a7= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=a7
aa= -64
ab=d-aa
if ab!=E{c=c-aa
d=ab
goto v
}
goto d
g:D=l1+32
goto r
s:g=s
h=n
w:F=4
ax= *_i32(a,uint32(h+F))
t= *_i32(a,uint32(h))
G=8
H= *_i32(a,uint32(h+G))
*_i32(a,uint32(g+G))=H
*_i32(a,uint32(g+F))=ax
*_i32(a,uint32(g))=t
if H&65280!=0{goto x
}
y:I=12
az= *_i32(a,uint32(h+I))
*_i32(a,uint32(g+I))=az
J=16
K=h+J
if K!=E{g=g+J
h=K
goto w
}
goto d
x:ay= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ay+1
goto y
t:o=s
p=n
N=L
z:aY= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=aY
aZ= *_i64(a,uint32(p))
*_i64(a,uint32(o))=aZ
O=16
P=o+O
Q=p+O
R=N-1
if R!=0{o=P
p=Q
N=R
goto z
}
S=P
T=Q
goto u
n:aF= *(*int32)(unsafe.Add(a,_consts[1]))
if aF!=0{goto A
}
u=0
if l4==u{f=u
goto b
}
aH= *_i32(a,uint32(l4)+24)
if aH==0{f=u
goto b
}
aI=0
*_i32(a,uint32(b)+32)=aI
ad=32
k= *_i32(a,uint32(l4)+20)
i= *_i32(a,uint32(l4+ad))
aJ= *_i32(a,uint32(l4)+8)
ae=aJ&4
if ae!=0{goto B
}
if uint32(k)<=uint32(i){goto c
}
aM= *_i32(a,uint32(l4)+16)
x=i
y=aM+i<<5+8
C:aN=int32(*_u8(a,uint32(y)))
if aN!=0{q=x
goto h
}
ag=x+1
if k!=ag{x=ag
y=y+32
goto C
}
c:aP= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b))=aP
Fn13876(m,0,9200547,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aR|256
Fn13803(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
f= -1
goto b
A:Fn13803(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
f= -1
goto b
h:if uint32(k)<=uint32(q){goto c
}
if ae!=0{goto D
}
aO= *_i32(a,uint32(l4)+16)
ah=aO+q<<5
ai= *_i32(a,uint32(ah)+24)
if ai!=0{goto E
}
a8= *_i64(a,uint32(ah)+16)
*_i64(a,0)=a8
F:goto c
B:if uint32(k)<=uint32(i){goto c
}
aK= *_i32(a,uint32(l4)+16)
v=i
w=aK+i<<4+8
G:aL=int32(*_u8(a,uint32(w)))
if aL!=0{q=v
goto h
}
af=v+1
if k!=af{v=af
w=w+16
goto G
}
goto c
D: *_i64(a,0)=base.I64_extend_i32_u(q)
goto F
E: *_i32(a,uint32(b+ad))=ai
goto c
o:aV= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=aV|256
Fn13803(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
f= -1
goto b
}
func Fn12303(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,f,N,k,n,w,x,y,b,o,O,P,Q,g,R,S int32
var z,T,U,A,V,W,X,B,Y,C,Z,aa,ab,D,ac,ad int32
var ae,af,h,ag,ah,ai,aj,ak,E,al,am,F,an,ao,c,i int32
var ap,G,aq,ar,as,at,q,au,d,av,p,aw,ax,r,ay,az int32
var aA,aB,aC,H,aD,s,aE,e,t,aF,I,aG,l,aH,u,aI int32
var aJ,v,J,aK,j,aL,K,aM,aN,aO,aP,aQ,aR int32
L=m.G0
f=L-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
N= *_i32(a,uint32(l1)+4)
k=l0+N
n=int32(*_u8(a,uint32(k)+8))
if n==7{goto j
}
if n==10{goto k
}
b=k
o=n
l:if o!=8{goto m
}
g= *_i32(a,uint32(b))
R= *_i32(a,uint32(g))
*_i32(a,uint32(g))=R+1
S= *_i32(a,uint32(l1)+8)
z=l0+S
T=int32(*_u8(a,uint32(z)+8))
if T!=0{goto n
}
Fn12086(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
A=28089048
o:V= *_i32(a,uint32(l1)+32)
Fn12278(m,g,A,V,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(g))
B=X-1
*_i32(a,uint32(g))=B
if B!=0{goto b
}
Fn13596(m,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:aR= *_i32(a,uint32(l0))
m.G0=f+16
return aR+56
c:aP=int32(*_u8(a,uint32(l1)+27))
if aP==0{goto b
}
aQ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aQ)+8)=1
goto b
d:i= *_i32(a,uint32(c))
ap= *_i32(a,uint32(i))
if uint32(ap)<2{goto p
}
G=Fn13279(m,i)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=G
ar=int32(*_u8(a,uint32(i)+4))
if ar&64!=0{q=G
goto f
}
as= *_i32(a,uint32(i))
*_i32(a,uint32(i))=as-1
at= *_i32(a,uint32(c))
q=at
f:au= *_i32(a,uint32(l1)+8)
d=Fn12284(m,q,l0+au,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if d==0{goto c
}
p= *_i32(a,uint32(l1)+32)
aw=int32(*_u8(a,uint32(d)+9))
if aw==0{e=d
goto g
}
ax=int32(*_u8(a,uint32(d)+8))
if ax==10{goto q
}
s=d
r:aE= *_i32(a,uint32(s))
*_i32(a,uint32(f)+12)=aE
e=s
g:t= *_i32(a,uint32(p))
aF= *_i32(a,uint32(p)+4)
I= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+8)=I
*_i32(a,uint32(e)+4)=aF
*_i32(a,uint32(e))=t
if I&65280==0{l=e
goto h
}
aG= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aG+1
l=e
h:aH=int32(*_u8(a,uint32(l1)+27))
if aH==0{goto i
}
u= *_i32(a,uint32(l))
aI= *_i32(a,uint32(l)+4)
aJ= *_i32(a,uint32(l1)+12)
v=l0+aJ
J= *_i32(a,uint32(l)+8)
*_i32(a,uint32(v)+8)=J
*_i32(a,uint32(v)+4)=aI
*_i32(a,uint32(v))=u
if J&65280==0{goto i
}
aK= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aK+1
i:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aL= *_i32(a,uint32(j))
K=aL-1
*_i32(a,uint32(j))=K
if K==0{goto s
}
aN= *_i32(a,uint32(j)+4)
if aN&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
j:c=k
goto d
k:w= *_i32(a,uint32(k))
x=w+8
y=int32(*_u8(a,uint32(w)+16))
if y==7{c=x
goto d
}
b=x
o=y
goto l
t:if uint32(o)<=2{goto u
}
Fn12279(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
F= *_i32(a,uint32(l1)+8)
an=int32(*_u8(a,uint32(l0+F)+8))
if an!=0{goto c
}
Fn12090(m,F,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
m:if o!=6{goto t
}
O= *_i32(a,uint32(l1)+8)
P= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+O,P,l1,l0)
a=m.M
Q=m.ExcPending
if Q==0{goto b
}
a:return 0
n:A=z
goto o
u:if n!=10{goto e
}
C= *_i32(a,uint32(k))
Z= *_i32(a,uint32(C)+24)
if Z==0{goto e
}
aa=Fn12087(m,C)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto e
}
D= *_i32(a,uint32(l1)+8)
ac=int32(*_u8(a,uint32(l0+D)+8))
if ac==0{goto v
}
w:ae=int32(*_u8(a,uint32(l1)+27))
if ae&6==0{goto b
}
af= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+af)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b))=h
ah=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if ah!=2{c=b
goto d
}
ai= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ai+1
Fn13870(m,8192,9041323,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(h))
E=ak-1
*_i32(a,uint32(h))=E
if E!=0{c=b
goto d
}
Fn13315(m,h)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
v:Fn12090(m,D,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto w
p:q=i
goto f
q:r= *_i32(a,uint32(d))
ay= *_i32(a,uint32(r)+24)
if ay!=0{goto x
}
H=r+8
aD=int32(*_u8(a,uint32(r)+17))
if aD==0{e=H
goto g
}
s=H
goto r
x:az= *_i32(a,uint32(l0)+12)
aA= *_i32(a,uint32(az)+4)
aB=Fn12092(m,d,p,1,int32(uint32(aA)>>31),f+12)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
l=aB
goto h
s:Fn13802(m,j)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
goto b
}
func Fn12349(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,U,V,W,n,w,x,X,h,o,y,z,A,B,f,c int32
var Y,C,Z,aa,ab,ac,d,D,E,ad,ae,af,b,ag,ah,ai int32
var aj,ak,F,al,am,an,g,ao,i,ap,j,G,H,aq,ar,e int32
var as,p,I,at,au,k,av,aw,ax,ay,l,az,q,aA,aB,r int32
var J,aC,aD,aE,s,aF,K,aG,L,aH,aI,aJ,aK,t,aL,N int32
var aM,O,aN,aO,aP,aQ,aR,u,aS,P,aT,Q,aU,aV,aW,v int32
var aX,R,aY,S,aZ,a0,a1,a2 int32
_=ax
T=m.G0
U=m.G4
if T-U<65536{goto l
}
V=m.G0
m.G0=V-32
*_i32(a,uint32(l0))=l1
W= *_i32(a,uint32(l1)+4)
n=l0+W
w=int32(*_u8(a,uint32(n)+8))
if w==12{goto m
}
h=n
o=w
n:y=o&255
if y!=7{goto o
}
f=h
p:c= *_i32(a,uint32(f))
Y= *_i32(a,uint32(c))
if uint32(Y)<2{goto q
}
C=Fn13279(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=C
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{g=C
goto c
}
ab= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ab-1
ac= *_i32(a,uint32(f))
g=ac
c:ao= *_i32(a,uint32(l1)+8)
i=Fn12350(m,g,l0+ao,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if i==0{goto e
}
j= *_i32(a,uint32(l1)+32)
G=int32(*_u8(a,uint32(l1)+53))
if G&6!=0{goto r
}
switch G-1{case 0:goto s
default:e=0
case 7:goto t
}
d:as=int32(*_u8(a,uint32(i)+8))
if as!=10{k=i
goto g
}
p= *_i32(a,uint32(i))
I=p+8
at= *_i32(a,uint32(p)+24)
if at==0{k=I
goto g
}
Fn12339(m,p,e,l1,l0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
l=I
u:az=int32(*_u8(a,uint32(l1)+27))
if az==0{goto h
}
q= *_i32(a,uint32(l))
aA= *_i32(a,uint32(l)+4)
aB= *_i32(a,uint32(l1)+12)
r=l0+aB
J= *_i32(a,uint32(l)+8)
*_i32(a,uint32(r)+8)=J
*_i32(a,uint32(r)+4)=aA
*_i32(a,uint32(r))=q
if J&65280==0{goto h
}
aC= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aC+1
h:aD=int32(*_u8(a,uint32(l1)+53))
if aD&6==0{goto b
}
aE= *_i32(a,uint32(l1)+32)
s=l0+aE
aF=int32(*_u8(a,uint32(s)+9))
if aF==0{goto b
}
K= *_i32(a,uint32(s))
aG= *_i32(a,uint32(K))
L=aG-1
*_i32(a,uint32(K))=L
if L!=0{goto b
}
aH= *_i32(a,uint32(s))
Fn13802(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b:aR= *_i32(a,uint32(l1)+8)
u=l0+aR
aS=int32(*_u8(a,uint32(u)+9))
if aS==0{goto i
}
P= *_i32(a,uint32(u))
aT= *_i32(a,uint32(P))
Q=aT-1
*_i32(a,uint32(P))=Q
if Q!=0{goto i
}
aU= *_i32(a,uint32(u))
Fn13802(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
i:aW= *_i32(a,uint32(l1)+4)
v=l0+aW
aX=int32(*_u8(a,uint32(v)+9))
if aX==0{goto j
}
R= *_i32(a,uint32(v))
aY= *_i32(a,uint32(R))
S=aY-1
*_i32(a,uint32(R))=S
if S!=0{goto j
}
aZ= *_i32(a,uint32(v))
Fn13802(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
j:a1= *_i32(a,uint32(l0))
a2=m.G0
m.G0=a2+32
return a1+56
l:base.Wasm_trap_unreachable()
for{}
m:x= *_i32(a,uint32(n))
X=int32(*_u8(a,uint32(x)+8))
h=x
o=X
goto n
e:aJ=int32(*_u8(a,uint32(l1)+53))
if aJ&6==0{goto f
}
aK= *_i32(a,uint32(l1)+32)
t=l0+aK
aL=int32(*_u8(a,uint32(t)+9))
if aL==0{goto f
}
N= *_i32(a,uint32(t))
aM= *_i32(a,uint32(N))
O=aM-1
*_i32(a,uint32(N))=O
if O!=0{goto f
}
aN= *_i32(a,uint32(t))
Fn13802(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f:aP=int32(*_u8(a,uint32(l1)+27))
if aP==0{goto b
}
aQ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aQ)+8)=1
goto b
k:E=D&255
if E==8{goto v
}
if uint32(E)<=2{goto w
}
am= *_i32(a,uint32(l1)+8)
Fn12347(m,d,l0+am,l1,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto e
o:if y!=10{d=h
D=o
goto k
}
z= *_i32(a,uint32(h))
A=z+8
B=int32(*_u8(a,uint32(z)+16))
if B!=7{d=A
D=B
goto k
}
f=A
goto p
q:g=c
goto c
a:return 0
v:ad= *_i32(a,uint32(d))
ae= *_i32(a,uint32(l1)+8)
Fn12346(m,ad,l0+ae,l1,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
w:b=Fn13254(m)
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
F=ak-1
*_i32(a,uint32(b))=F
if F!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
r:e=l0+j
goto d
t:H=l0+j
aq=int32(*_u8(a,uint32(H)+8))
if aq!=0{e=H
goto d
}
Fn12090(m,j,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e=28089048
goto d
s:e=j
goto d
g:av= *_i32(a,uint32(l1)+16)
aw= *_i32(a,uint32(av<<2)+uint32(_consts[54]))
ax=m.T0[aw].(func(*base.Module,int32,int32,int32)int32)(m,k,k,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l=k
goto u
}
func Fn12444(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,b,G,c,h,H,I,J,K,L,e,N,O,P,Q,g int32
var R,n,o,S,T,f,U,V,W,p,X,Y,Z,aa,ab,i int32
var d,ac,q,ad,ae,af,ag,j,ah,ai,aj,ak,r,al,am,an int32
var ao,ap,aq,k,ar,as,at,au,s,av,aw,t,ax,ay,az,aA int32
var u,aB,aC,v,aD,w,aE,x,aF,aG,y,aH,aI,l,aJ,z int32
var aK,A,aL,aM,aN int32
var aO,aP,B,aQ int64
var aR,aS,C,D,E float64
F= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0))=l1
b=l0+F
G= *_i32(a,uint32(l1)+4)
c=l0+G
h= *_i32(a,uint32(l1)+16)
switch h-4{case 0:goto i
case 1:goto j
case 2:goto k
default:}
o=int32(*_u8(a,uint32(c)+8))
if o==h{goto l
}
if h==7{goto m
}
am= *(*int32)(unsafe.Add(a,_consts[55]))
an=Fn13602(m,am)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=an
ap=int32(*_u8(a,uint32(c)+8))
switch ap-1{case 0:goto b
default:case 4:goto n
case 6:goto o
}
f:t=Fn13254(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(b))
*_i32(a,uint32(ay)+24)=t
az= *(*int32)(unsafe.Add(a,_consts[30]))
aA= *_i32(a,uint32(az)+76)
u=Fn13285(m,t,aA,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=int32(*_u8(a,uint32(u)+9))
if aC==0{goto b
}
v= *_i32(a,uint32(u))
aD= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aD+1
b:aI= *_i32(a,uint32(l1)+4)
l=l0+aI
aJ=int32(*_u8(a,uint32(l)+9))
if aJ==0{goto e
}
z= *_i32(a,uint32(l))
aK= *_i32(a,uint32(z))
A=aK-1
*_i32(a,uint32(z))=A
if A!=0{goto e
}
aL= *_i32(a,uint32(l))
Fn13802(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
e:aN= *_i32(a,uint32(l0))
return aN+28
k:L=int32(*_u8(a,uint32(c)+8))
if L==6{goto p
}
P=Fn13655(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g=P
g: *_i32(a,uint32(b))=g
R= *_i32(a,uint32(g)+4)
if R&64!=0{goto q
}
n=262
r: *_i32(a,uint32(b)+8)=n
goto b
j:J=int32(*_u8(a,uint32(c)+8))
if J==5{goto s
}
aS=Fn13654(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
C=aS
t: *_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=C
goto b
i:H=int32(*_u8(a,uint32(c)+8))
if H==4{goto u
}
aP=Fn13641(m,c,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
B=aP
v: *_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=B
goto b
u:aO= *_i64(a,uint32(c))
B=aO
goto v
a:return 0
s:aR= *_f64(a,uint32(c))
C=aR
goto t
p:e= *_i32(a,uint32(c))
N=int32(*_u8(a,uint32(e)+4))
if N&64!=0{g=e
goto g
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
g=e
goto g
q:n=6
goto r
l:aQ= *_i64(a,uint32(c))
S= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=S
*_i64(a,uint32(b))=aQ
goto e
c:w=Fn13254(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=w
x=Fn13300(m,w,0,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=int32(*_u8(a,uint32(x)+9))
if aG==0{goto b
}
y= *_i32(a,uint32(x))
aH= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aH+1
goto b
m:switch o-1{case 0:goto w
default:goto c
case 4:goto x
case 7:}
f= *_i32(a,uint32(c))
U= *_i32(a,uint32(f)+16)
V= *(*int32)(unsafe.Add(a,_consts[56]))
if U==V{goto c
}
W= *_i32(a,uint32(f)+24)
if W!=0{goto d
}
p= *_i32(a,uint32(f)+20)
X= *_i32(a,uint32(p)+100)
if X!=0{goto d
}
Y= *_i32(a,uint32(p)+56)
if Y!=2583{goto d
}
Z= *_i32(a,uint32(f)+12)
if Z&-1073741824==1073741824{goto d
}
aa=Fn13539(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aa
goto b
w: *_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
goto b
x:D= *_f64(a,uint32(c))
if base.F64_eq(D,D)!=0{goto c
}
Fn13644(m,7)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
d:i=1
d=Fn13592(m,c,i)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if d==0{*_i32(a,uint32(b)+8)=7
*_i32(a,uint32(b))=23707240
goto b
}
q= *_i32(a,uint32(c))
ad= *_i32(a,uint32(q)+16)
ae= *_i32(a,uint32(ad)+24)
if ae!=0{j=i
goto h
}
af= *_i32(a,uint32(q)+20)
if af!=23768808{j=i
goto h
}
ag=int32(*_u8(a,uint32(d)+4))
j=int32(uint32(ag&32)>>5)
h:ah=Fn13345(m,d,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=ah
aj=int32(*_u8(a,uint32(d)+4))
if aj&64!=0{goto b
}
ak= *_i32(a,uint32(d))
r=ak-1
*_i32(a,uint32(d))=r
if r!=0{goto b
}
Fn13315(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
n:E= *_f64(a,uint32(c))
if base.F64_eq(E,E)!=0{goto f
}
Fn13644(m,8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto f
o:aq= *_i32(a,uint32(c))
k=Fn13344(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(k)+4))
if as&64!=0{goto y
}
s=k
z:av= *_i32(a,uint32(b))
*_i32(a,uint32(av)+24)=s
goto b
y:at=Fn13279(m,k)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
s=at
goto z
}
func Fn12948(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,h,e,o,p,L,N,q,O,r,P,Q,R,S int32
var c,s,T,U,V,t,W,b,i,u,X,Y,Z,v,aa,ab int32
var ac,ad,ae,af,ag,w,ah,g,x,y,z,j,ai,aj,ak,k int32
var A,al,am,an,ao,ap,aq,l,ar,as,n,B,at,C,d,au int32
var D,E,av,aw,ax,ay,az,aA,F,aB,aC,aD,G,aE,aF,aG int32
var aH,aI,aJ,H,aK,aL,aM,aN,aO,aP,aQ,f int32
var aR int64
I=m.G0
J=m.G4
if I-J<65536{goto h
}
K=m.G0
h=K-16
m.G0=h
*_i32(a,uint32(l0))=l1
e= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(l1)+4)
p=l0+o
L=int32(*_u8(a,uint32(p)+8))
if L==0{goto i
}
q=p
j:O=int32(*_u8(a,uint32(e)+204))
if O&2!=0{goto k
}
c=q
l:s=int32(*_u8(a,uint32(c)+8))
if base.B2i32(s!=10)==0{goto m
}
switch s-7{case 0:goto n
case 1:goto o
default:}
p:H=0
Fn13876(m,H,8592899,H)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=int32(*_u8(a,uint32(l1)+27))
if aL&6!=0{goto q
}
r:aN= *_i32(a,uint32(l0))
f=aN
b:m.G0=h+16
return f
h:base.Wasm_trap_unreachable()
for{}
i:Fn12090(m,o,l0)
a=m.M
N=m.ExcPending
if N==0{q=28089048
goto j
}
a:return 0
k:r=0
Fn13876(m,r,8642639,r)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(l1)+27))
if Q&6!=0{goto s
}
t:S= *_i32(a,uint32(l0))
f=S
goto b
s:R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R)+8)=0
goto t
m:T= *_i32(a,uint32(c))
c=T+8
goto l
c:aP=int32(*_u8(a,uint32(l1)+27))
if aP!=0{goto u
}
v: *_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+104)=0
f=1
goto b
w:Fn13225(m,e,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto c
o:b= *_i32(a,uint32(c))
i= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(i)+296)
if u==0{goto p
}
X= *(*int32)(unsafe.Add(a,_consts[57]))
if X==i{goto x
}
C=0
d=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,i,c,C)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[1]))
if D!=0{goto y
}
E=d
z:if E==0{goto A
}
*_i64(a,uint32(d)+72)=0
aA= *_i32(a,uint32(d)+64)
F= *_i32(a,uint32(aA)+20)
if F==0{goto d
}
m.T0[F].(func(*base.Module,int32))(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[1]))
if aC==0{goto d
}
aD= *_i32(a,uint32(d))
G=aD-1
*_i32(a,uint32(d))=G
if G==0{goto B
}
aF= *_i32(a,uint32(d)+4)
if aF&-1008!=0{goto e
}
Fn13207(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e:aH=int32(*_u8(a,uint32(l1)+27))
if aH&6!=0{goto C
}
D:aJ= *_i32(a,uint32(l0))
f=aJ
goto b
n:aR= *_i64(a,uint32(c))
U= *_i32(a,uint32(c)+8)
*_i32(a,uint32(e)+128)=U
*_i64(a,uint32(e)+120)=aR
V=int32(*_u8(a,uint32(c)+9))
if V!=0{goto E
}
F: *_i32(a,uint32(e)+132)=0
goto c
E:t= *_i32(a,uint32(c))
W= *_i32(a,uint32(t))
*_i32(a,uint32(t))=W+1
goto F
x:Y= *_i32(a,uint32(b))
*_i32(a,uint32(b))=Y+1
Z= *_i32(a,uint32(b)+48)
if Z==0{goto G
}
af=int32(*_u8(a,uint32(b)+96))
if af==0{goto H
}
aq=int32(*_u8(a,uint32(l1)+27))
if aq==0{goto f
}
l= *_i32(a,uint32(b)+88)
ar= *_i32(a,uint32(b)+92)
as= *_i32(a,uint32(l1)+12)
n=l0+as
B= *_i32(a,uint32(b)+96)
*_i32(a,uint32(n)+8)=B
*_i32(a,uint32(n)+4)=ar
*_i32(a,uint32(n))=l
if B&65280==0{goto f
}
at= *_i32(a,uint32(l))
*_i32(a,uint32(l))=at+1
f:f=l1+28
goto b
G:v=0
Fn13876(m,v,8879912,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn13803(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u8(a,uint32(l1)+27))
if ac&6!=0{goto I
}
J:ae= *_i32(a,uint32(l0))
f=ae
goto b
I:ad= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ad)+8)=0
goto J
H:ag= *_i32(a,uint32(b)+136)
if ag==0{k=b
goto g
}
w= *_i32(a,uint32(b)+148)
if w==0{goto K
}
j=w
L:ai= *_i32(a,uint32(j)+48)
if ai!=0{k=j
goto g
}
aj=Fn13227(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
k=aj
g:if e!=k{goto w
}
A=0
Fn13876(m,A,8708565,A)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn13803(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=int32(*_u8(a,uint32(l1)+27))
if an&6!=0{goto M
}
N:ap= *_i32(a,uint32(l0))
f=ap
goto b
K:ah= *_i32(a,uint32(b)+136)
g=ah
O:x= *_i32(a,uint32(g)+136)
if x!=0{g=x
goto O
}
y= *_i32(a,uint32(g)+148)
if y!=0{goto P
}
Q: *_i32(a,uint32(g)+148)=b
*_i32(a,uint32(b)+148)=g
j=g
goto L
P:z=0
*_i32(a,uint32(y)+148)=z
*_i32(a,uint32(g)+148)=z
goto Q
M:ao= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ao)+8)=0
goto N
y:E=C
goto z
A:if D==0{goto R
}
S:ax=int32(*_u8(a,uint32(l1)+27))
if ax&6!=0{goto T
}
U:az= *_i32(a,uint32(l0))
f=az
goto b
R:av= *_i32(a,uint32(i)+4)
*_i32(a,uint32(h))=av
Fn13876(m,0,8642025,h)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto S
T:ay= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ay)+8)=0
goto U
d: *_i32(a,uint32(e)+128)=776
*_i32(a,uint32(e)+120)=d
goto c
B:Fn13596(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto e
C:aI= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aI)+8)=0
goto D
q:aM= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aM)+8)=0
goto r
u:aQ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aQ)+8)=1
goto v
}
func Fn12974(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,d,aa,ab,w,x,y,z,ac,ad,p,ae,af,ag,ah,ai int32
var c,A,B,aj,ak,al,e,am,C,an,D,E,ao,ap,h,q int32
var aq,F,r,G,i,j,H,ar,as,I,s,J,t,k,b,at int32
var K,L,N,au,av,aw,O,P,Q,R,S,ax,ay,az,aA,u int32
var aB,aC,aD,aE,v,T,aF,aG,aH,aI,aJ,aK,aL,aM,l,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,U,g,n int32
var a1,a2,o,V,W,X,a3,a4,a5,a6,a7,a8,a9,ba,f int32
var Y,bb int64
Z=m.G0
d=Z-48
m.G0=d
*_i32(a,uint32(l0))=l1
aa= *_i32(a,uint32(l0)+40)
ab= *_i32(a,uint32(l1)+16)
w=aa+ab
x= *_i32(a,uint32(w+4))
if x!=0{g=x
goto d
}
y= *_i32(a,uint32(w))
if y==0{goto l
}
c=y
m:A= *_i32(a,uint32(l1)+8)
B=int32(*_u8(a,uint32(A)+8))
if B!=6{goto n
}
e= *_i32(a,uint32(A))
am=int32(*_u8(a,uint32(c)+19))
if am&1==0{goto f
}
C= *_i32(a,uint32(c)+216)
if C==0{goto f
}
an= *(*int32)(unsafe.Add(a,_consts[29]))
D= *_i32(a,uint32(an+C))
if D!=0{goto o
}
p:ao=Fn11541(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h=ao
g:q= *_i32(a,uint32(h)+16)
aq= *_i32(a,uint32(h)+12)
Y= *_i64(a,uint32(e)+8)
F= *_i32(a,uint32(q+(aq|base.I32_wrap_i64(Y))<<2))
if F== -1{goto q
}
r=F+q
G= *_i32(a,uint32(r)+24)
if G==e{t=r
goto h
}
i=r
j=G
r:bb= *_i64(a,uint32(i)+16)
if bb!=Y{goto e
}
if j==0{goto e
}
H= *_i32(a,uint32(j)+16)
ar= *_i32(a,uint32(e)+16)
if H!=ar{goto e
}
as=Fn37983(m,j+20,e+20,H)
a=m.M
if as==0{t=i
goto h
}
e:I= *_i32(a,uint32(i)+12)
if I== -1{goto s
}
s=I+q
J= *_i32(a,uint32(s)+24)
if J!=e{i=s
j=J
goto r
}
t=s
h:k=t
i:if k==0{goto t
}
b= *_i32(a,uint32(k))
at= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(at)+12)
L=1
N= *_i32(a,uint32(b)+12)
if N&L!=0{goto u
}
if N&4!=0{goto v
}
av= *_i32(a,uint32(b)+24)
aw=Fn13571(m,av,K)
a=m.M
O=aw
w:P=O
x:if P==0{goto y
}
u= *_i32(a,uint32(c)+16)
if u&2!=0{goto z
}
v= *_i32(a,uint32(b)+12)
T=v&2048
if T==0{l=u
goto j
}
if v&16!=0{l=u
goto j
}
aF= *_i32(a,uint32(b)+24)
aG=int32(*_u8(a,uint32(aF)))
if aG==2{goto A
}
B:Fn12070(m,b,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b)+24)
aJ=int32(*_u8(a,uint32(aI)))
if aJ==2{goto C
}
D:aL= *(*int32)(unsafe.Add(a,_consts[1]))
if aL!=0{goto E
}
aM= *_i32(a,uint32(c)+16)
l=aM
j:if l&268435456==0{goto c
}
aN= *_i32(a,uint32(c)+348)
if aN==0{goto c
}
if l&4096!=0{goto c
}
aO=int32(*_u8(a,uint32(c)))
if aO!=2{goto c
}
aP=Fn11543(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!= -1{goto c
}
aR= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aR)+8)=0
aS= *_i32(a,uint32(l0))
f=aS
b:m.G0=d+48
return f
t:a7= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+4)=e
*_i32(a,uint32(d))=a7
Fn13876(m,0,9198916,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a9)+8)=0
ba= *_i32(a,uint32(l0))
f=ba
goto b
E:a5= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+a5)+8)=0
a6= *_i32(a,uint32(l0))
f=a6
goto b
d:n= *_i32(a,uint32(g))
a1= *_i32(a,uint32(g)+4)
a2= *_i32(a,uint32(l1)+12)
o=l0+a2
V= *_i32(a,uint32(g)+8)
*_i32(a,uint32(o)+8)=V
*_i32(a,uint32(o)+4)=a1
*_i32(a,uint32(o))=n
if V&65280==0{goto k
}
W= *_i32(a,uint32(n)+4)
if W&15!=8{goto F
}
X=0
G:if X==0{goto H
}
Fn13807(m,o)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
k:f=l1+28
goto b
l:z= *_i32(a,uint32(l1)+4)
ac= *_i32(a,uint32(z))
ad= *_i32(a,uint32(z)+16)
p=Fn12039(m,ac,ad,512)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if p==0{goto I
}
ah= *_i32(a,uint32(l0)+40)
ai= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(ah+ai))=p
c=p
goto m
a:return 0
I:af= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+af)+8)=0
ag= *_i32(a,uint32(l0))
f=ag
goto b
n:Fn12055(m,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ak)+8)=0
al= *_i32(a,uint32(l0))
f=al
goto b
f:h=c+160
goto g
o:E= *_i32(a,uint32(D)+4)
if E!=0{h=E
goto g
}
goto p
q:k=0
goto i
s:k=0
goto i
u:O=L
goto w
v:au= *_i32(a,uint32(b)+24)
P=base.B2i32(au==K)
goto x
y:Q= *_i32(a,uint32(b)+12)
if Q&4!=0{goto J
}
R=9037322
K:if Q&1!=0{goto L
}
S=R
M:ax= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+40)=e
*_i32(a,uint32(d)+36)=ax
*_i32(a,uint32(d)+32)=S
Fn13876(m,0,9198782,d+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+az)+8)=0
aA= *_i32(a,uint32(l0))
f=aA
goto b
J:R=8891405
goto K
L:S=9114399
goto M
z:aB= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+20)=e
*_i32(a,uint32(d)+16)=aB
Fn13876(m,0,8406595,d+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aD)+8)=0
aE= *_i32(a,uint32(l0))
f=aE
goto b
A: *_i32(a,uint32(b)+12)=v|16
goto B
C:aK= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aK& -17
goto D
c:aT=int32(*_u8(a,uint32(b)+8))
if aT!=11{goto N
}
aU= *_i32(a,uint32(b)+24)
aV=Fn11542(m,b,e,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{aX= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aX)+8)=0
aY= *_i32(a,uint32(l0))
f=aY
goto b
}
N:if T!=0{g=b
goto d
}
aZ= *_i32(a,uint32(l0)+40)
a0= *_i32(a,uint32(l1)+16)
U=aZ+a0
*_i32(a,uint32(U)+4)=b
*_i32(a,uint32(U))=c
g=b
goto d
F:X=W&128
goto G
H:a3= *_i32(a,uint32(n))
*_i32(a,uint32(n))=a3+1
goto k
}
func Fn13395(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,ah,d,G,H,ai,aj,g,I,J,t,u,K,L,p,h int32
var v,ak,e,N,f,b,c,al,O,P,w,Q,R,am,x,an int32
var k,y,S,ao,T,U,V,W,X,q,ap,Y,Z,aq,i,r int32
var j,z,aa,ar,ab,as,A,at,l,n,B,au,ac,av,s,ad int32
var ae,af,ag,C,D,E,o int32
F=0
ah=m.G0
d=ah-32
m.G0=d
G=8644740
H= *_i32(a,uint32(l2)+4)
if H== -2{goto l
}
*_i32(a,uint32(d))=H
ai= *_i32(a,uint32(l2))
aj=int32(*_i8(a,uint32(ai)))
g=int32(*_i8(a,uint32(aj)+uint32(_consts[58])))
if g== -46{goto c
}
I=45
J=144-g
if uint32(I)<=uint32(J){goto m
}
t=J
n:u=0-g
if t<=u&(g>>31){goto c
}
K=0
if K<g{goto o
}
L=K
p:p=L
h=F
q:v=p+u
if v==1{e=h
goto g
}
ak=int32(*_i8(a,uint32(p)+uint32(_consts[59])))
if v!=ak{e=h
goto g
}
if h==4{goto h
}
*_i32(a,uint32(d|4+h<<2))=v
e=h+1
g:N=p+1
if u+N<t{p=N
h=e
goto q
}
switch e+2{case 0:o=e
goto b
default:case 2:goto c
}
f=e+1
switch e+3{case 0:o=f
goto b
default:b=f
c=G
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
}
a:al=Fn37997(m,c)
a=m.M
O=1
P=al-b<<(uint(O)%32)+O
if 0<b{goto w
}
q=P
x:ap= *_i32(a,uint32(l0))
if ap<q{goto y
}
aq= *_i32(a,uint32(l1))
i=0
r=c
j=aq
z:z=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(j))=uint8(z)
if z!=37{goto A
}
ar=int32(*_u8(a,uint32(r)+1))
if ar!=115{goto i
}
if b<=i{goto i
}
ab=2
as= *_i32(a,uint32(d+i<<(uint(ab)%32)))
A= *_i32(a,uint32(as<<(uint(ab)%32))+uint32(_consts[60]))
at=int32(*_u8(a,uint32(A)))
if at!=34{goto d
}
l=0
n=A
B:B=int32(*_u8(a,uint32(n)+1))
if B!=92{goto C
}
au=int32(*_u8(a,uint32(n)+2))
if au!=92{goto d
}
ac=n+2
D: *_u8(a,uint32(l+j))=uint8(B)
l=l+1
n=ac
goto B
b:m.G0=d+32
return o
l:b=F
c=G
goto a
h:b=1
c=8619023
goto a
c: *_i32(a,uint32(d)+4)= -2
goto h
m:t=I
goto n
o:L=g
goto p
v:b=f
c=8613552
goto a
u:b=f
c=8613612
goto a
t:b=f
c=8613666
goto a
s:b=f
c=8616789
goto a
r:b=f
c=8619023
goto a
w:w=0
Q=P
E:R=2
am= *_i32(a,uint32(d+w<<(uint(R)%32)))
x= *_i32(a,uint32(am<<(uint(R)%32))+uint32(_consts[60]))
an=int32(*_u8(a,uint32(x)))
if an!=34{goto e
}
k=x
y=0
F:S=int32(*_u8(a,uint32(k)+1))
if S!=92{goto G
}
ao=int32(*_u8(a,uint32(k)+2))
if ao!=92{goto e
}
T=k+2
H:k=T
y=y+1
goto F
I:q=W
goto x
j:W=V+Q
X=w+1
if X!=b{w=X
Q=W
goto E
}
goto I
e:U=Fn37997(m,x)
a=m.M
if 0<=U{V=U
goto j
}
o= -2
goto b
G:switch S-34{case 0:V=y
goto j
default:T=k+1
goto H
case 5,10:goto e
}
y:Y=q<<1
if Y<q{goto J
}
Z=Y
K: *_i32(a,uint32(l0))=Z
o= -1
goto b
J:Z=2147483647
goto K
f:i=D
r=E+r
j=C+j
goto z
A:aa=1
if z!=0{C=aa
D=i
E=aa
goto f
}
o=0
goto b
i:ag=1
C=ag
D=i
E=ag
goto f
k:C=af
D=i+1
E=2
goto f
d:s=0
L:ad=int32(*_u8(a,uint32(s+A)))
*_u8(a,uint32(s+j))=uint8(ad)
ae=s+1
if ad!=0{s=ae
goto L
}
af=ae-1
goto k
M:av=0
*_u8(a,uint32(l+j))=uint8(av)
af=l
goto k
C:switch B-34{case 0:goto M
default:ac=n+1
goto D
case 5,10:goto d
}
}
func Fn13704(m*base.Module,l0 int32){a:=m.M
var E,F,G,c,b,h,f,i,H,I,J,K,g,L,N,O int32
var j,P,k,Q,R,S,l,T,n,U,V,W,e,X,Y,Z int32
var aa,o,ab,p,ac,ad,ae,q,af,ag,ah,ai,aj,ak,al,r int32
var s,am,an,ao,ap,aq,ar,t,as,u,v,at,au,av,aw,ax int32
var w,x,ay,y,z,az,aA,aB,A,d,aC int32
var B,C,D,aD,aE,aF int64
var aG,aH float64
E=m.G0
F=m.G4
if E-F<65536{goto h
}
G=m.G0
c=G-32
m.G0=c
b=l0
d:h=int32(*_u8(a,uint32(b)+8))
if h!=8{goto i
}
r= *_i32(a,uint32(b))
s= *_i32(a,uint32(r)+20)
am= *_i32(a,uint32(s)+92)
if am!=0{goto j
}
u=r
v=s
k:at= *_i32(a,uint32(v)+72)
au=m.T0[at].(func(*base.Module,int32,int32,int32)int32)(m,u,c+8,19)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if au!=0{goto e
}
Fn13803(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=ax
aF= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b))=aF
goto d
h:base.Wasm_trap_unreachable()
for{}
a:m.G0=c+32
return
l: *_i64(a,uint32(b))=C
goto a
m:base.Wasm_trap_unreachable()
for{}
n:w=int32(*_u8(a,uint32(b)+8))
if w==10{goto o
}
y=b
z=w
p:switch z&255-2{case 0:goto q
case 1:goto r
case 2:goto s
case 3:goto t
case 4:goto u
case 5:goto v
case 6:goto w
case 7:goto x
case 8,9,13,15:goto y
case 10:goto z
case 11:goto A
case 12:goto B
case 14:goto C
case 16:goto D
case 17:goto E
default:A=8793884
}
F:d=A
c: *_i32(a,uint32(c))=d
Fn13878(m,8611486,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
goto a
e:goto n
i:switch h-2{case 0,1:goto G
case 2:goto H
case 3:goto I
case 4:goto J
case 5,7:goto e
case 6:goto m
case 8:goto K
default:}
aD= *_i64(a,uint32(b))
af= *_i32(a,uint32(b)+8)
Fn13870(m,2,9239862,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
Fn13803(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i32(a,uint32(b)+8)=af
*_i64(a,uint32(b))=aD
goto a
K:al= *_i32(a,uint32(b))
b=al+8
goto d
G:aE= *_i64(a,uint32(b))
ai= *_i32(a,uint32(b)+8)
Fn13870(m,2,9239774,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
Fn13803(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(b)+8)=ai
*_i64(a,uint32(b))=aE
goto a
J:f= *_i32(a,uint32(b))
i= *_i32(a,uint32(f)+16)
if i==0{goto L
}
K=int32(*_i8(a,uint32(f)+20))
if K<=57{goto M
}
e=f
N:X=int32(*_u8(a,uint32(e)+4))
if X&64==0{goto O
}
P:Fn13870(m,8192,9044544,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[1]))
if aa!=0{goto Q
}
Fn13803(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
*_i32(a,uint32(b))=e
ae= *_i32(a,uint32(e)+4)
if ae&64!=0{goto R
}
q=262
S: *_i32(a,uint32(b)+8)=q
goto a
I:aG= *_f64(a,uint32(b))
*_f64(a,uint32(b))=base.F64_add(aG,float64(-1))
goto a
H:B= *_i64(a,uint32(b))
C=B-1
if C<B{goto l
}
*_i32(a,uint32(b)+8)=5
*_i64(a,uint32(b))= -4332462841530417152
goto a
L:Fn13870(m,8192,9113844,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *(*int32)(unsafe.Add(a,_consts[1]))
if I!=0{goto a
}
Fn13803(m,b)
a=m.M
J=m.ExcPending
if J==0{*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))= -1
goto a
}
b:return
M:g=0
L=Fn13637(m,f+20,i,c+8,c+24,g,g,g)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
switch L-4{case 0:goto T
case 1:goto U
default:}
W= *_i32(a,uint32(b))
e=W
goto N
U:S=int32(*_u8(a,uint32(b)+9))
if S==0{goto f
}
l= *_i32(a,uint32(b))
T= *_i32(a,uint32(l))
n=T-1
*_i32(a,uint32(l))=n
if n!=0{goto f
}
U= *_i32(a,uint32(b))
Fn11415(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
f: *_i32(a,uint32(b)+8)=5
aH= *_f64(a,uint32(c)+24)
*_f64(a,uint32(b))=base.F64_add(aH,float64(-1))
goto a
T:O=int32(*_u8(a,uint32(b)+9))
if O==0{goto g
}
j= *_i32(a,uint32(b))
P= *_i32(a,uint32(j))
k=P-1
*_i32(a,uint32(j))=k
if k!=0{goto g
}
Q= *_i32(a,uint32(b))
Fn11415(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
g:D= *_i64(a,uint32(c)+8)
if D!=int64(-9223372036854775807-1){*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=D-1
goto a
}
*_i32(a,uint32(b)+8)=5
*_i64(a,uint32(b))= -4332462841530417152
goto a
O:Y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=Y+1
goto P
Q:o= *_i32(a,uint32(e)+4)
if o&64!=0{goto a
}
ab= *_i32(a,uint32(e))
p=ab-1
*_i32(a,uint32(e))=p
if p!=0{goto a
}
if o&128!=0{goto V
}
Fn11415(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto a
V:Fn38023(m,e)
a=m.M
goto a
R:q=6
goto S
j: *_i32(a,uint32(c)+16)=4
*_i64(a,uint32(c)+8)=1
an= *_i32(a,uint32(b))
ao= *_i32(a,uint32(an)+20)
ap= *_i32(a,uint32(ao)+92)
aq=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,2,b,b,c+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
if aq==0{goto a
}
t= *_i32(a,uint32(b))
as= *_i32(a,uint32(t)+20)
u=t
v=as
goto k
D:A=8787396
goto F
r:d=8879606
goto c
q:d=8905609
goto c
y:base.Wasm_trap_unreachable()
for{}
E:d=8524527
goto c
C:d=9023364
goto c
B:d=9017202
goto c
v:d=8423666
goto c
A:d=8952703
goto c
z:d=8952984
goto c
x:d=8987399
goto c
u:d=8850815
goto c
t:d=8524692
goto c
s:d=8482294
goto c
w:az= *_i32(a,uint32(y))
aA= *_i32(a,uint32(az)+16)
aB= *_i32(a,uint32(aA)+4)
d=aB+20
goto c
o:x= *_i32(a,uint32(b))
ay=int32(*_u8(a,uint32(x)+16))
y=x+8
z=ay
goto p
}
func Fn14406(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,Y,Z,aa,i,A,ab,f,j,k,B,ac,l,C,n,D int32
var o,ad,ae,d,af,ag,E,ah,ai,p,aj,g,ak,al,F,am int32
var an,ao,G,b,ap,H,I,aq,ar,as,J,at,K,au,h,q int32
var r,L,av,s,N,t,O,u,aw,ax,e,ay,az,P,aA,aB int32
var v,aC,w,aD,aE,x,Q,aF,R,aG,aH,S,aI,aJ,T,aK int32
var U,aL,aM,y,aN,aO int32
var aP,V,W,X,c,aQ,aR,aS,aT int64
z= *_i32(a,uint32(l0)+156)
if l2!=0{goto f
}
if z!=0{goto g
}
h:an=Fn14413(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{return 0
}
g:G=0
b= *_i32(a,uint32(l0)+144)
if b==G{goto b
}
ap= *_i32(a,uint32(b))
switch ap-9{case 0:goto i
default:case 5:goto j
}
aM= *_i32(a,uint32(l0)+216)
y=aM-12
*_i32(a,uint32(l0)+216)=y
aN= *_i32(a,uint32(y)+8)
aS= *_i64(a,uint32(y))
aO= *_i32(a,uint32(b)+24)
aT= *_i64(a,uint32(b)+16)
*_i32(a,uint32(l0)+28)=8724495
*_i32(a,uint32(l0)+4)=8643695
*_i64(a,uint32(l0)+32)=aS
*_i32(a,uint32(l0)+40)=aN
*_i64(a,uint32(l0)+16)=aT
*_i32(a,uint32(l0)+24)=aO
*_i32(a,uint32(l0))=4
b:return G
f:if z!=0{goto c
}
Y=Fn14413(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto c
}
i=0
k:A= *_i32(a,uint32(l0)+216)
ab= *_i32(a,uint32(l0)+212)
if A==ab{goto l
}
g=A
m: *_i32(a,uint32(l0)+216)=g+12
ak= *_i32(a,uint32(i)+24)
*_i32(a,uint32(g)+8)=ak
aP= *_i64(a,uint32(i)+16)
*_i64(a,uint32(g))=aP
*_i32(a,uint32(l0)+156)=0
al= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=al+1
F= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=F+40
am= *_i32(a,uint32(F))
*_i32(a,uint32(l0)+128)=base.B2i32(am==2)
goto h
c:aa= *_i32(a,uint32(l0)+144)
i=aa
goto k
a:return 0
n: *_i32(a,uint32(l0))=1
return 0
l:f=l0+208
j=l0+216
k=l0+212
B=0
ac= *_i32(a,uint32(k))
l= *_i32(a,uint32(f))
C=ac-l
if 1073741822<C{p=B
goto d
}
n=1
D=C<<(uint(n)%32)
if uint32(D)<=uint32(n){goto o
}
o=D
p:if l!=0{goto q
}
ae=Fn38022(m,o)
a=m.M
d=ae
r:if d==0{p=B
goto d
}
af= *_i32(a,uint32(j))
ag= *_i32(a,uint32(f))
*_i32(a,uint32(j))=d+(af-ag)
E=1
ah= *_i32(a,uint32(k))
ai= *_i32(a,uint32(f))
*_i32(a,uint32(k))=d+(ah-ai)<<(uint(E)%32)
*_i32(a,uint32(f))=d
p=E
d:if p==0{goto n
}
aj= *_i32(a,uint32(j))
g=aj
goto m
o:o=n
goto p
q:ad=Fn38025(m,l,o)
a=m.M
d=ad
goto r
i:aF= *_i32(a,uint32(l0)+200)
R=aF-4
*_i32(a,uint32(l0)+200)=R
aG= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=aG-12
aH= *_i32(a,uint32(R))
*_i32(a,uint32(l0)+204)=aH
*_i32(a,uint32(l1))=8
S=0
*_i32(a,uint32(l1)+52)=S
c=0
*_i64(a,uint32(l1)+44)=c
*_i64(a,uint32(l1)+36)=c
*_i64(a,uint32(l1)+28)=c
*_i64(a,uint32(l1)+20)=c
*_i64(a,uint32(l1)+12)=c
*_i64(a,uint32(l1)+4)=c
aI= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+40)=aI
aQ= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1)+32)=aQ
aJ= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+52)=aJ
aR= *_i64(a,uint32(b)+28)
*_i64(a,uint32(l1)+44)=aR
*_i32(a,uint32(l0)+156)=S
T= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=T+40
aK= *_i32(a,uint32(l0)+152)
U=1
*_i32(a,uint32(l0)+152)=aK+U
aL= *_i32(a,uint32(T))
*_i32(a,uint32(l0)+128)=base.B2i32(aL==2)
return U
j:H= *_i32(a,uint32(b)+36)
V= *_i64(a,uint32(b)+28)
I=0
*_i32(a,uint32(l0)+156)=I
*_i32(a,uint32(l0)+144)=b+40
*_i32(a,uint32(l0)+128)=I
aq= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=aq+1
ar=Fn14413(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto b
}
J= *_i32(a,uint32(l0)+144)
if J==0{goto b
}
at= *_i32(a,uint32(J))
switch at-9{case 0,5:goto s
default:}
K= *_i32(a,uint32(l0)+200)
au= *_i32(a,uint32(l0)+196)
if K==au{goto t
}
w=K
u: *_i32(a,uint32(w))=9
*_i32(a,uint32(l0)+200)=w+4
aD=Fn14405(m,l0,l1,1,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return aD
s: *_i32(a,uint32(l0)+204)=9
x=Fn38022(m,1)
a=m.M
if x==0{goto v
}
Q=0
*_u8(a,uint32(x))=uint8(Q)
*_i64(a,uint32(l1))=6
W=4294967296
*_i64(a,uint32(l1)+24)=W
*_i64(a,uint32(l1)+16)=W
*_i32(a,uint32(l1)+12)=x
*_i32(a,uint32(l1)+8)=Q
*_i32(a,uint32(l1)+52)=H
*_i32(a,uint32(l1)+40)=H
X=base.I64_extend_i32_u(base.I32_wrap_i64(V))|V&-4294967296
*_i64(a,uint32(l1)+44)=X
*_i64(a,uint32(l1)+32)=X
return 1
w: *_i32(a,uint32(l0))=1
return 0
t:h=l0+192
q=l0+200
r=l0+196
L=0
av= *_i32(a,uint32(r))
s= *_i32(a,uint32(h))
N=av-s
if 1073741822<N{v=L
goto e
}
t=1
O=N<<(uint(t)%32)
if uint32(O)<=uint32(t){goto x
}
u=O
y:if s!=0{goto z
}
ax=Fn38022(m,u)
a=m.M
e=ax
A:if e==0{v=L
goto e
}
ay= *_i32(a,uint32(q))
az= *_i32(a,uint32(h))
*_i32(a,uint32(q))=e+(ay-az)
P=1
aA= *_i32(a,uint32(r))
aB= *_i32(a,uint32(h))
*_i32(a,uint32(r))=e+(aA-aB)<<(uint(P)%32)
*_i32(a,uint32(h))=e
v=P
e:if v==0{goto w
}
aC= *_i32(a,uint32(q))
w=aC
goto u
x:u=t
goto y
z:aw=Fn38025(m,s,u)
a=m.M
e=aw
goto A
v: *_i32(a,uint32(l0))=1
return 0
}
func Fn14407(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,ab,ac,ad,i,A,ae,f,j,k,B,af,l,C,n,D int32
var o,ag,ah,d,ai,aj,E,ak,al,p,am,g,an,ao,F,ap int32
var aq,ar,G,b,as,H,I,at,au,av,J,K,L,N,aw,h int32
var q,r,O,ax,s,P,t,Q,u,ay,az,e,aA,aB,R,aC int32
var aD,v,aE,w,S,aF,aG,x,T,aH,U,aI,aJ,V,aK,aL int32
var W,aM,X,aN,aO,y,aP,aQ int32
var aR,Y,Z,aa,c,aS,aT,aU,aV int64
z= *_i32(a,uint32(l0)+156)
if l2!=0{goto f
}
if z!=0{goto g
}
h:aq=Fn14413(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{return 0
}
g:G=0
b= *_i32(a,uint32(l0)+144)
if b==G{goto b
}
as= *_i32(a,uint32(b))
switch as-9{case 0:goto i
default:case 7:goto j
}
aO= *_i32(a,uint32(l0)+216)
y=aO-12
*_i32(a,uint32(l0)+216)=y
aP= *_i32(a,uint32(y)+8)
aU= *_i64(a,uint32(y))
aQ= *_i32(a,uint32(b)+24)
aV= *_i64(a,uint32(b)+16)
*_i32(a,uint32(l0)+28)=8851991
*_i32(a,uint32(l0)+4)=8416196
*_i64(a,uint32(l0)+32)=aU
*_i32(a,uint32(l0)+40)=aP
*_i64(a,uint32(l0)+16)=aV
*_i32(a,uint32(l0)+24)=aQ
*_i32(a,uint32(l0))=4
b:return G
f:if z!=0{goto c
}
ab=Fn14413(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto c
}
i=0
k:A= *_i32(a,uint32(l0)+216)
ae= *_i32(a,uint32(l0)+212)
if A==ae{goto l
}
g=A
m: *_i32(a,uint32(l0)+216)=g+12
an= *_i32(a,uint32(i)+24)
*_i32(a,uint32(g)+8)=an
aR= *_i64(a,uint32(i)+16)
*_i64(a,uint32(g))=aR
*_i32(a,uint32(l0)+156)=0
ao= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=ao+1
F= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=F+40
ap= *_i32(a,uint32(F))
*_i32(a,uint32(l0)+128)=base.B2i32(ap==2)
goto h
c:ad= *_i32(a,uint32(l0)+144)
i=ad
goto k
a:return 0
n: *_i32(a,uint32(l0))=1
return 0
l:f=l0+208
j=l0+216
k=l0+212
B=0
af= *_i32(a,uint32(k))
l= *_i32(a,uint32(f))
C=af-l
if 1073741822<C{p=B
goto d
}
n=1
D=C<<(uint(n)%32)
if uint32(D)<=uint32(n){goto o
}
o=D
p:if l!=0{goto q
}
ah=Fn38022(m,o)
a=m.M
d=ah
r:if d==0{p=B
goto d
}
ai= *_i32(a,uint32(j))
aj= *_i32(a,uint32(f))
*_i32(a,uint32(j))=d+(ai-aj)
E=1
ak= *_i32(a,uint32(k))
al= *_i32(a,uint32(f))
*_i32(a,uint32(k))=d+(ak-al)<<(uint(E)%32)
*_i32(a,uint32(f))=d
p=E
d:if p==0{goto n
}
am= *_i32(a,uint32(j))
g=am
goto m
o:o=n
goto p
q:ag=Fn38025(m,l,o)
a=m.M
d=ag
goto r
i:aH= *_i32(a,uint32(l0)+200)
U=aH-4
*_i32(a,uint32(l0)+200)=U
aI= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=aI-12
aJ= *_i32(a,uint32(U))
*_i32(a,uint32(l0)+204)=aJ
*_i32(a,uint32(l1))=10
V=0
*_i32(a,uint32(l1)+52)=V
c=0
*_i64(a,uint32(l1)+44)=c
*_i64(a,uint32(l1)+36)=c
*_i64(a,uint32(l1)+28)=c
*_i64(a,uint32(l1)+20)=c
*_i64(a,uint32(l1)+12)=c
*_i64(a,uint32(l1)+4)=c
aK= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+40)=aK
aS= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l1)+32)=aS
aL= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l1)+52)=aL
aT= *_i64(a,uint32(b)+28)
*_i64(a,uint32(l1)+44)=aT
*_i32(a,uint32(l0)+156)=V
W= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=W+40
aM= *_i32(a,uint32(l0)+152)
X=1
*_i32(a,uint32(l0)+152)=aM+X
aN= *_i32(a,uint32(W))
*_i32(a,uint32(l0)+128)=base.B2i32(aN==2)
return X
j:H= *_i32(a,uint32(b)+36)
Y= *_i64(a,uint32(b)+28)
I=0
*_i32(a,uint32(l0)+156)=I
*_i32(a,uint32(l0)+144)=b+40
*_i32(a,uint32(l0)+128)=I
at= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=at+1
au=Fn14413(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto b
}
J= *_i32(a,uint32(l0)+144)
if J==0{goto b
}
K= *_i32(a,uint32(J))
if int32(1)<<(uint(K)%32)&197120!=0{goto s
}
L=0
t:if L==0{goto u
}
*_i32(a,uint32(l0)+204)=13
x=Fn38022(m,1)
a=m.M
if x==0{goto v
}
T=0
*_u8(a,uint32(x))=uint8(T)
*_i64(a,uint32(l1))=6
Z=4294967296
*_i64(a,uint32(l1)+24)=Z
*_i64(a,uint32(l1)+16)=Z
*_i32(a,uint32(l1)+12)=x
*_i32(a,uint32(l1)+8)=T
*_i32(a,uint32(l1)+52)=H
*_i32(a,uint32(l1)+40)=H
aa=base.I64_extend_i32_u(base.I32_wrap_i64(Y))|Y&-4294967296
*_i64(a,uint32(l1)+44)=aa
*_i64(a,uint32(l1)+32)=aa
return 1
s:L=base.B2i32(uint32(K)<=17)
goto t
u:N= *_i32(a,uint32(l0)+200)
aw= *_i32(a,uint32(l0)+196)
if N==aw{goto w
}
w=N
x: *_i32(a,uint32(w))=13
*_i32(a,uint32(l0)+200)=w+4
S=1
aF=Fn14405(m,l0,l1,S,S)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
return aF
y: *_i32(a,uint32(l0))=1
return 0
w:h=l0+192
q=l0+200
r=l0+196
O=0
ax= *_i32(a,uint32(r))
s= *_i32(a,uint32(h))
P=ax-s
if 1073741822<P{v=O
goto e
}
t=1
Q=P<<(uint(t)%32)
if uint32(Q)<=uint32(t){goto z
}
u=Q
A:if s!=0{goto B
}
az=Fn38022(m,u)
a=m.M
e=az
C:if e==0{v=O
goto e
}
aA= *_i32(a,uint32(q))
aB= *_i32(a,uint32(h))
*_i32(a,uint32(q))=e+(aA-aB)
R=1
aC= *_i32(a,uint32(r))
aD= *_i32(a,uint32(h))
*_i32(a,uint32(r))=e+(aC-aD)<<(uint(R)%32)
*_i32(a,uint32(h))=e
v=R
e:if v==0{goto y
}
aE= *_i32(a,uint32(q))
w=aE
goto x
z:u=t
goto A
B:ay=Fn38025(m,s,u)
a=m.M
e=ay
goto C
v: *_i32(a,uint32(l0))=1
return 0
}
func Fn14759(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,aw,ax,B,C,D,d,E,f,F,ay,G,H,e,I,J int32
var K,L,g,N,az,O,P,h,Q,aA,R,i,b,S,s,T int32
var aB,U,j,V,k,W,aC,X,Y,aD,c,Z,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aa,t,u,aN,aO,aP,ab,l,ac,aQ,ad int32
var v,aR,ae,n,af,aS,ag,w,aT,ah,o,ai,aU,aj,x,aV int32
var ak,p,al,aW,am,y,aX,an,q,ao,aY,ap,z,aZ,aq,r int32
var ar,a0,as,A,a1,at,a2,au,a3 int32
av=m.G0
aw=m.G4
if av-aw<65536{goto n
}
ax=m.G0
m.G0=ax-32
B= *_i32(a,uint32(l0)+396)
C=0
D=base.B2i32(B!=C)
d= *_i32(a,uint32(l0)+264)
if l0==C{goto c
}
E= *_i32(a,uint32(l0)+12)
if E==0{goto c
}
f=E
o:F= *_i32(a,uint32(f)+28)
if F!=0{goto p
}
q:G= *_i32(a,uint32(f)+8)
if G!=0{f=G
goto o
}
c:i=0
e:b=l1
r:S= *_i32(a,uint32(b)+20)
if S==0{j=D
goto f
}
s=S
s:T= *_i32(a,uint32(s)+4)
if T!=0{goto t
}
u:U= *_i32(a,uint32(s))
if U!=0{s=U
goto s
}
j=D
f:if b!=i{c=j
goto g
}
if j!=0{goto a
}
v:ab= *_i32(a,uint32(b)+20)
if ab!=0{goto w
}
x:v=0
y:if v!=0{goto z
}
A:ae= *_i32(a,uint32(b)+20)
if ae!=0{goto B
}
C:w=0
D:if w!=0{goto E
}
F:ah= *_i32(a,uint32(b)+20)
if ah!=0{goto G
}
H:x=0
I:if x!=0{goto J
}
K:ak= *_i32(a,uint32(b)+20)
if ak!=0{goto L
}
M:y=0
N:if y!=0{goto O
}
P:an= *_i32(a,uint32(b)+20)
if an!=0{goto Q
}
R:z=0
S:if z!=0{goto T
}
U:aq= *_i32(a,uint32(b)+20)
if aq!=0{goto V
}
W:A=0
X:if A==0{goto a
}
Fn14611(m,l0,b,A,597)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
a:at= *_i32(a,uint32(b)+12)
if at!=0{goto Y
}
h:au= *_i32(a,uint32(b)+8)
if au!=0{b=au
goto r
}
a3=m.G0
m.G0=a3+32
return
n:base.Wasm_trap_unreachable()
for{}
Z:H= *_i32(a,uint32(f)+12)
if H==0{goto c
}
e=H
aa:I= *_i32(a,uint32(e)+28)
if I!=0{goto ab
}
ac:K= *_i32(a,uint32(e)+8)
if K!=0{e=K
goto aa
}
goto c
p:ay= *_i32(a,uint32(F))
if ay==48{goto Z
}
goto q
ad:L= *_i32(a,uint32(e)+12)
if L==0{goto c
}
g=L
ae:N= *_i32(a,uint32(g)+28)
if N!=0{goto af
}
ag:O= *_i32(a,uint32(g)+8)
if O!=0{g=O
goto ae
}
goto c
ab:J= *_i32(a,uint32(I))
if J==16{goto ah
}
if J==39{goto ad
}
goto ac
ah:i=e
goto e
ai:P= *_i32(a,uint32(g)+12)
if P==0{goto c
}
h=P
aj:Q= *_i32(a,uint32(h)+28)
if Q==0{goto i
}
aA= *_i32(a,uint32(Q))
if aA!=16{goto i
}
i=h
goto e
af:az= *_i32(a,uint32(N))
if az==72{goto ai
}
goto ag
i:R= *_i32(a,uint32(h)+8)
if R!=0{h=R
goto aj
}
goto c
g:Z= *_i32(a,uint32(b)+28)
if Z==0{goto ak
}
aE= *_i32(a,uint32(Z))
switch aE-3{case 0:goto al
default:case 3:goto am
case 7:goto j
case 10:goto an
case 17,26,33,35,36,69:goto k
case 98:goto ao
case 113:goto ap
}
ak:if b==0{goto aq
}
aa= *_i32(a,uint32(b)+44)
if aa==5{goto ar
}
t=base.B2i32(aa==7)
l:if t==0{goto a
}
u= *_i32(a,uint32(b)+28)
if u==0{goto a
}
aN=int32(*_u16(a,uint32(u)+9))
if aN&1760==0{goto m
}
aO= *_i32(a,uint32(u))
switch aO-3{case 0,3,7,10,17,26,33,35,36,69,98,113:goto m
default:goto a
}
as:V= *_i32(a,uint32(b)+20)
if V!=0{goto at
}
au:Y=0
av:Fn14611(m,l0,b,Y,597)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if b==i{goto v
}
c=0
goto g
aw:if B==0{goto as
}
j=1
goto f
t:aB= *_i32(a,uint32(T))
if aB==7{goto aw
}
goto u
at:k=V
ax:W= *_i32(a,uint32(k)+4)
if W==0{goto ay
}
aC= *_i32(a,uint32(W))
if aC==7{Y=k
goto av
}
ay:X= *_i32(a,uint32(k))
if X!=0{k=X
goto ax
}
goto au
b:return
d:Fn14607(m,l0,b,b,625,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
goto a
ap:if d!=0{goto az
}
if c==0{goto d
}
goto a
ao:if d!=0{goto aA
}
if c==0{goto d
}
goto a
k:if c==0{goto d
}
goto a
an:if d==0{goto k
}
Fn14676(m,l0,b,8667842)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
Fn14528(m,l0,b,100,1,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
goto a
j:if c==0{goto d
}
goto a
am:if d==0{goto j
}
Fn14528(m,l0,b,76,1,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
goto a
al:if d!=0{goto aB
}
if c==0{goto d
}
goto a
aB:Fn14528(m,l0,b,2,1,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
goto a
aA:Fn14676(m,l0,b,8830790)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
Fn14528(m,l0,b,100,1,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
goto a
az:Fn14676(m,l0,b,8993770)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
Fn14528(m,l0,b,100,1,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
goto a
aq:t=0
goto l
ar:t=1
goto l
m:if c!=0{goto a
}
goto d
w:l=ab
aC:ac= *_i32(a,uint32(l)+4)
if ac==0{goto aD
}
aQ= *_i32(a,uint32(ac))
if aQ==13{v=l
goto y
}
aD:ad= *_i32(a,uint32(l))
if ad!=0{l=ad
goto aC
}
goto x
z:Fn14611(m,l0,b,v,597)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
goto A
B:n=ae
aE:af= *_i32(a,uint32(n)+4)
if af==0{goto aF
}
aS= *_i32(a,uint32(af))
if aS==14{w=n
goto D
}
aF:ag= *_i32(a,uint32(n))
if ag!=0{n=ag
goto aE
}
goto C
E:Fn14611(m,l0,b,w,597)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
goto F
G:o=ah
aG:ai= *_i32(a,uint32(o)+4)
if ai==0{goto aH
}
aU= *_i32(a,uint32(ai))
if aU==149{x=o
goto I
}
aH:aj= *_i32(a,uint32(o))
if aj!=0{o=aj
goto aG
}
goto H
J:Fn14611(m,l0,b,x,597)
a=m.M
aV=m.ExcPending
if aV!=0{goto b
}
goto K
L:p=ak
aI:al= *_i32(a,uint32(p)+4)
if al==0{goto aJ
}
aW= *_i32(a,uint32(al))
if aW==78{y=p
goto N
}
aJ:am= *_i32(a,uint32(p))
if am!=0{p=am
goto aI
}
goto M
O:Fn14611(m,l0,b,y,597)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
goto P
Q:q=an
aK:ao= *_i32(a,uint32(q)+4)
if ao==0{goto aL
}
aY= *_i32(a,uint32(ao))
if aY==159{z=q
goto S
}
aL:ap= *_i32(a,uint32(q))
if ap!=0{q=ap
goto aK
}
goto R
T:Fn14611(m,l0,b,z,597)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
goto U
V:r=aq
aM:ar= *_i32(a,uint32(r)+4)
if ar==0{goto aN
}
a0= *_i32(a,uint32(ar))
if a0==8{A=r
goto X
}
aN:as= *_i32(a,uint32(r))
if as!=0{r=as
goto aM
}
goto W
Y:Fn14759(m,l0,at)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
goto h
goto h
}
func Fn14810(m*base.Module,l0 int32)int64{a:=m.M
var r,y,z,A,B,d,e,b,f,ai,C,s,aj,D,t,E int64
var ak,F,G,g,H,I,al,J,K,u,am,h,an,v,L,ao int64
var N,ap,O,P,Q,i,R,S int64
var T,j,U,k,w,V,l,W,X,Y,x,Z,aa,n,o,ab int32
var c,p,ac,ad,ae,q,af,ag,ah int32
r= *_i64(a,uint32(l0))
if 32<=uint64(r){goto b
}
ai= *_i64(a,uint32(l0)+24)
C=ai+2870177450012600261
c:T=l0+40
s=C+r
j=base.I32_wrap_i64(r)&31
if 8<=uint32(j){goto d
}
K=s
Z=T
aa=j
e:u=K
n=Z
o=aa
f:if uint32(o)<4{goto g
}
ab=4
am=int64(*_u32(a,uint32(n)))
h=base.I64_rotl(am*-7046029288634856825^u,int64(23))*-4417276706812531889+1609587929392839161
c=o-ab
p=n+ab
h:if c==0{i=h
goto a
}
if c&1==0{goto i
}
ac=1
an=int64(*_u8(a,uint32(p)))
v=base.I64_rotl(an*2870177450012600261^h,int64(11))* -7046029288634856825
ad=p+ac
ae=c-ac
j:if c==1{i=v
goto a
}
L=v
q=ad
af=ae
k:ao=int64(*_u8(a,uint32(q+1)))
N=2870177450012600261
ap=int64(*_u8(a,uint32(q)))
O=11
P= -7046029288634856825
Q=base.I64_rotl(ao*N^base.I64_rotl(ap*N^L,O)*P,O)*P
ag=2
ah=af-ag
if ah!=0{L=Q
q=q+ag
af=ah
goto k
}
i=Q
a:R=(int64(uint64(i)>>33)^i)* -4417276706812531889
S=(int64(uint64(R)>>29)^R)*1609587929392839161
return int64(uint64(S)>>32)^S
b:y= *_i64(a,uint32(l0)+16)
z= *_i64(a,uint32(l0)+8)
A= *_i64(a,uint32(l0)+24)
B= *_i64(a,uint32(l0)+32)
d= -4417276706812531889
e=31
b= -7046029288634856825
f=8796714831421723037
C=((((base.I64_rotl(y,int64(7))+base.I64_rotl(z,int64(1))+base.I64_rotl(A,int64(12))+base.I64_rotl(B,int64(18))^base.I64_rotl(z*d,e)*b)*b-f^base.I64_rotl(y*d,e)*b)*b-f^base.I64_rotl(A*d,e)*b)*b-f^base.I64_rotl(B*d,e)*b)*b-f
goto c
d:U=8
k=j-U
if k&U==0{goto l
}
t=s
w=T
V=j
m:if uint32(k)<8{u=t
n=w
o=k
goto f
}
E=t
l=w
W=V
n:ak= *_i64(a,uint32(l))
F= -4417276706812531889
G=31
g= -7046029288634856825
H=27
I=8796714831421723037
al= *_i64(a,uint32(l+8))
J=base.I64_rotl(base.I64_rotl(base.I64_rotl(ak*F,G)*g^E,H)*g-I^base.I64_rotl(al*F,G)*g,H)*g-I
X=16
Y=l+X
x=W-X
if 7<uint32(x){E=J
l=Y
W=x
goto n
}
K=J
Z=Y
aa=x
goto e
l:aj= *_i64(a,uint32(l0)+40)
D= -7046029288634856825
t=base.I64_rotl(base.I64_rotl(aj*-4417276706812531889,int64(31))*D^s,int64(27))*D-8796714831421723037
w=l0+48
V=k
goto m
g:h=u
c=o
p=n
goto h
i:v=h
ad=p
ae=c
goto j
}
func Fn14842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,o,p,s,t,u,v,e,w,x,W,f,b,X,g,y int32
var z,A,B,C,D,Y,E,F,Z,G,H,aa,d,c,ab,h int32
var I,J,ac,K,L,ad,N int32
var q,l,O,P,Q,R,ae,i,af,ag,r,n,S,T,U,V int64
var ah,j,ai,aj int64
k=l1-8
o= *_i32(a,uint32(l0)+4)
p= *_i32(a,uint32(l0)+28)
s=o+p
t=s+2
u= *_i32(a,uint32(l0)+100)
v= *_i32(a,uint32(l0)+200)
e= *_i32(a,uint32(l0)+92)
if l3==1{if uint32(k)<uint32(t){}else{w= *_i32(a,uint32(l0)+188)
x=56
W= *_i32(a,uint32(l0)+192)
q=base.I64_extend_i32_u(x-W)
l=base.I64_extend_i32_u(x-w)
f=p<<8
b=s
for{switch v-5{case 0:Q= *_i64(a,uint32(b))
i=Q
g=base.I32_wrap_i64(int64(uint64(Q*-3523014627271114752)>>(uint(l)%64)))
case 1:P= *_i64(a,uint32(b))
i=P
g=base.I32_wrap_i64(int64(uint64(P*-3523014627193847808)>>(uint(l)%64)))
case 2:O= *_i64(a,uint32(b))
i=O
g=base.I32_wrap_i64(int64(uint64(O*-3523014627193167104)>>(uint(l)%64)))
case 3:R= *_i64(a,uint32(b))
i=R
g=base.I32_wrap_i64(int64(uint64(R*-3523014627327384477)>>(uint(l)%64)))
default:ae= *_i64(a,uint32(b))
X= *_i32(a,uint32(b))
i=ae
g=int32(uint32(X*-1640531535)>>(uint(24-w)%32))
}
y=6
z=67108860
A=255
*_i32(a,uint32(u+int32(uint32(g)>>(uint(y)%32))&z))=f+g&A
B=base.I32_wrap_i64(int64(uint64(i*-3523014627327384477)>>(uint(q)%64)))
*_i32(a,uint32(e+int32(uint32(B)>>(uint(y)%32))&z))=f+B&A
if l2==0{}else{af= *_i64(a,uint32(b+1))
C=base.I32_wrap_i64(int64(uint64(af*-3523014627327384477)>>(uint(q)%64)))
D=e+int32(uint32(C)>>6)&67108860
Y= *_i32(a,uint32(D))
if Y==0{*_i32(a,uint32(D))=f+C&255+256
}else{}
ag= *_i64(a,uint32(b+2))
E=base.I32_wrap_i64(int64(uint64(ag*-3523014627327384477)>>(uint(q)%64)))
F=e+int32(uint32(E)>>6)&67108860
Z= *_i32(a,uint32(F))
if Z!=0{}else{*_i32(a,uint32(F))=f+E&255+512
}
}
if uint32(b+5)<=uint32(k){f=f+768
b=b+3
continue
}
break
break
}
}
}else{if uint32(k)<uint32(t){}else{G= *_i32(a,uint32(l0)+188)
H=64
aa= *_i32(a,uint32(l0)+192)
r=base.I64_extend_i32_u(H-aa)
n=base.I64_extend_i32_u(H-G)
d=p
for{c=d+o
switch v-5{case 0:U= *_i64(a,uint32(c))
j=U
h=base.I32_wrap_i64(int64(uint64(U*-3523014627271114752)>>(uint(n)%64)))
case 1:T= *_i64(a,uint32(c))
j=T
h=base.I32_wrap_i64(int64(uint64(T*-3523014627193847808)>>(uint(n)%64)))
case 2:S= *_i64(a,uint32(c))
j=S
h=base.I32_wrap_i64(int64(uint64(S*-3523014627193167104)>>(uint(n)%64)))
case 3:V= *_i64(a,uint32(c))
j=V
h=base.I32_wrap_i64(int64(uint64(V*-3523014627327384477)>>(uint(n)%64)))
default:ah= *_i64(a,uint32(c))
ab= *_i32(a,uint32(c))
j=ah
h=int32(uint32(ab*-1640531535)>>(uint(32-G)%32))
}
I=2
*_i32(a,uint32(u+h<<(uint(I)%32)))=d
*_i32(a,uint32(e+base.I32_wrap_i64(int64(uint64(j*-3523014627327384477)>>(uint(r)%64)))<<(uint(I)%32)))=d
if l2==0{}else{ai= *_i64(a,uint32(c+1))
J=e+base.I32_wrap_i64(int64(uint64(ai*-3523014627327384477)>>(uint(r)%64)))<<2
ac= *_i32(a,uint32(J))
if ac==0{*_i32(a,uint32(J))=d+1
}else{}
K=2
aj= *_i64(a,uint32(c+K))
L=e+base.I32_wrap_i64(int64(uint64(aj*-3523014627327384477)>>(uint(r)%64)))<<(uint(K)%32)
ad= *_i32(a,uint32(L))
if ad!=0{}else{*_i32(a,uint32(L))=d+2
}
}
N=d+3
if uint32(o+N+2)<=uint32(k){d=N
continue
}
break
break
}
}
}
return
}
func Fn14971(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var R,s,S,T,o,U,V,w,aN,W,aO,x,X,i,p,t int32
var Y,Z,aa,y,ab,z,aP,ac,ad,ae,af,c,j,f,ag,A int32
var B,ah,q,ai,aj,C,k,D,ak,aQ,aR,al,am,aS,aT,an int32
var E,d,b,g,e,ao,h,l,n,ap,F,G,H,aq,ar,r int32
var u,v,aU,as,at,au,aV,aW,av,I,aw,ax,ay,az,J,K int32
var L,aA,aB,aC,aD,aE,N,O,aF,aG,aX,aY,aH,aI,P,Q int32
var aJ,aK,aL,aM int32
R=0
if l3==R{goto f
}
s=l4+4
S=0
if S<l1{goto g
}
T=S
h:o=l0+T
U=int32(*_u16(a,uint32(l4)+2))
if 4<=uint32(l3){goto i
}
w=int32(*_u8(a,uint32(l2)))
switch l3-2{case 0:W=w
goto b
case 1:goto j
default:x=w
}
k:X=int32(*_u8(a,uint32(l2+l3-1)))
if X!=0{goto l
}
return-20
f:return-72
g:T=l1
goto h
c:return aM
a:ao=(0-U)&31
if 32<uint32(b){goto m
}
h=d
l=g
n=b
ap=e
n:if uint32(l2+4)<=uint32(l){goto o
}
if l2==l{aw=h
ax=l
ay=n
az=ap
goto p
}
F=int32(uint32(n)>>3)
G=l-l2
if uint32(F)<uint32(G){goto q
}
H=G
r:aq=H
ar=base.B2i32(uint32(F)<=uint32(G))
r=n-H<<3
s:u=l-aq
v= *_i32(a,uint32(u))
aU=base.B2i32(uint32(o)<=uint32(h))
if ar!=0{goto t
}
as=1
u:if as!=0{goto v
}
at=1
au=s+int32(uint32(v<<(uint(r)%32))>>(uint(ao)%32))<<(uint(at)%32)
aV=int32(*_u8(a,uint32(au)))
aW=int32(*_u8(a,uint32(au)+1))
*_u8(a,uint32(h))=uint8(aW)
av=h+at
I=r+aV
if uint32(I)<=32{h=av
l=u
n=I
ap=v
goto n
}
aw=av
ax=24037152
ay=I
az=v
p:J=aw
K=ay
L=ax
aA=az
w:if uint32(o)<=uint32(J){P=K
Q=L
goto d
}
aB=J
aC=K
aD=L
aE=aA
x:N=aB
O=aC
y:aF=1
aG=s+int32(uint32(aE<<(uint(O)%32))>>(uint(ao)%32))<<(uint(aF)%32)
aX=int32(*_u8(a,uint32(aG)))
aY=int32(*_u8(a,uint32(aG)+1))
*_u8(a,uint32(N))=uint8(aY)
aH=O+aX
aI=N+aF
if uint32(aI)<uint32(o){N=aI
O=aH
goto y
}
P=aH
Q=aD
d:aJ= -20
if P!=32{goto z
}
aK=l1
A:if l2!=Q{goto B
}
aL=aK
C:aM=aL
goto c
e:af=(0-U)&31
c=l0
j=ac
f=ad
ag=ae
D:if 4<=f{goto E
}
if f==0{goto F
}
A=int32(uint32(j)>>3)
if uint32(A)<uint32(f){goto G
}
B=f
H:ah=B
q=j-B<<3
ai=base.B2i32(uint32(A)<=uint32(f))
I:aj=f-ah
C=l2+aj
k= *_i32(a,uint32(C))
if uint32(o-3)<=uint32(c){goto J
}
if ai==0{goto K
}
D=1
ak=s+int32(uint32(k<<(uint(q)%32))>>(uint(af)%32))<<(uint(D)%32)
aQ=int32(*_u8(a,uint32(ak)))
aR=int32(*_u8(a,uint32(ak)+1))
*_u8(a,uint32(c))=uint8(aR)
al=aQ+q
am=s+int32(uint32(k<<(uint(al)%32))>>(uint(af)%32))<<(uint(D)%32)
aS=int32(*_u8(a,uint32(am)))
aT=int32(*_u8(a,uint32(am)+1))
*_u8(a,uint32(c+D))=uint8(aT)
an=c+2
E=al+aS
if uint32(E)<=32{c=an
j=E
f=aj
ag=k
goto D
}
d=an
b=E
g=24037152
e=k
goto a
L:if 8<=l3{goto M
}
if p==0{goto N
}
aa=int32(uint32(i)>>3)
if uint32(aa)<uint32(p){goto O
}
y=p
P:ab=i-y<<3
z=t-y
Q:aP= *_i32(a,uint32(z))
d=l0
b=ab
g=z
e=aP
goto a
l:Z=base.I32_clz(X)-l3<<3+9
if 4<=l1{ac=Z
ad=R
ae=x
goto e
}
d=l0
b=Z
g=l2
e=x
goto a
R:i=8-(base.I32_clz(V)^31)
p=l3-4
t=l2+p
Y= *_i32(a,uint32(t))
if l1<=3{goto L
}
ac=i
ad=p
ae=Y
goto e
i:V=int32(*_u8(a,uint32(l2+l3-1)))
if V==0{aM= -1
goto c
}
if uint32(l3)<=4294967176{goto R
}
return l3
b:aO=int32(*_u8(a,uint32(l2)+1))
x=aO<<8+W
goto k
j:aN=int32(*_u8(a,uint32(l2)+2))
W=aN<<16|w
goto b
M:ab=i&7
z=t-int32(uint32(i)>>3)
goto Q
N:d=l0
b=i
g=t
e=Y
goto a
O:y=aa
goto P
E:ah=int32(uint32(j)>>3)
q=j&7
ai=1
goto I
F:d=c
b=j
g=l2
e=ag
goto a
G:B=A
goto H
J:d=c
b=q
g=C
e=k
goto a
K:d=c
b=q
g=C
e=k
goto a
m:J=d
K=b
L=24037152
aA=e
goto w
o:aq=int32(uint32(n)>>3)
ar=1
r=n&7
goto s
q:H=F
goto r
t:as=aU
goto u
v:if uint32(o)<=uint32(h){P=r
Q=u
goto d
}
aB=h
aC=r
aD=u
aE=v
goto x
z:aK=aJ
goto A
B:aL=aJ
goto C
}
func Fn15231(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var X,Y,Z,e,aa,ab,ac,ad,ae,af,B,g,ag,ah,q,ai int32
var aj,ak,al,r,C,c,D,h,i,s,j,E,am,an,ao,ap int32
var aq,ar,F,k,as,at,au,G,H,av,aw,ax,ay,az,aA,aB int32
var aC,aD,I,b,J,l,n,t,o,K,aE,aF,aG,aH,aI,aJ int32
var f,L,d,u,aK,aL,p,aM,v,N,O,P,Q,aN,R,aO int32
var w,S,aP,aQ,aR,aS,aT,aU,T,x,U,y,aV,aW,aX,aY int32
var V,z,W,A,aZ,a0,a1 int32
_,_,_,_,_=ap,aH,aR,aW,a0
Fn15232(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn15290(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+36)
e= *_i32(a,uint32(Z)+16)
aa=int32(*_u8(a,uint32(e)))
if aa!=60{goto b
}
ab=int32(*_u8(a,uint32(e)+1))
if ab!=63{goto b
}
ac=int32(*_u8(a,uint32(e)+2))
if ac!=120{goto b
}
ad=int32(*_u8(a,uint32(e)+3))
if ad!=109{goto b
}
ae=int32(*_u8(a,uint32(e)+4))
if ae!=108{goto b
}
Fn15201(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:B= *_i32(a,uint32(l0)+8)
if B==0{goto n
}
q=B
o:ai= *_i32(a,uint32(q)+44)
if ai!=0{goto i
}
aj=Fn15361(m,q,0,l1,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto i
}
Fn15273(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
i: *_i32(a,uint32(l0)+216)=2
r= *_i32(a,uint32(l0)+40)
C=0
p:c= *_i32(a,uint32(l0)+36)
D= *_i32(a,uint32(c)+16)
h=C
i=D
s=D
q:j=int32(*_u8(a,uint32(i)))
if j==32{goto d
}
if 2<=uint32((j-9)&255){goto r
}
if j!=10{goto d
}
E=1
*_i32(a,uint32(c)+32)=E
am= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=am+E
s:V=h+1
if V<h{goto t
}
z=V
u:W=1
A=i+W
aZ=int32(*_u8(a,uint32(A)))
if aZ!=0{h=z
i=A
s=s+W
goto q
}
*_i32(a,uint32(c)+16)=A
a0=Fn15280(m,l0)
a=m.M
a1=m.ExcPending
if a1==0{C=z
goto p
}
a:return
n:g=Fn15365(m,9433393)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+8)=g
if g!=0{*_i32(a,uint32(g)+92)=64
q=g
goto o
}
Fn15273(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return
d:aY= *_i32(a,uint32(c)+32)
*_i32(a,uint32(c)+32)=aY+1
goto s
v: *_i32(a,uint32(c)+16)=i
if h<5{goto e
}
an=int32(*_u8(a,uint32(c)+52))
if an&64!=0{goto e
}
ao= *_i32(a,uint32(c)+20)
if 249<ao-s{goto e
}
ap=Fn15280(m,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e:ar= *_i32(a,uint32(l0)+212)
if 1<ar{goto c
}
w:F= *_i32(a,uint32(l0)+36)
k= *_i32(a,uint32(F)+16)
as= *_i32(a,uint32(F)+20)
if uint32(as)<=uint32(k){goto x
}
G=int32(*_u8(a,uint32(k)))
if G!=37{goto y
}
Fn15198(m,l0,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f:I=0
z:b= *_i32(a,uint32(l0)+36)
J= *_i32(a,uint32(b)+16)
l=I
n=J
t=J
A:o=int32(*_u8(a,uint32(n)))
if o==32{goto g
}
if 2<=uint32((o-9)&255){goto B
}
if o!=10{goto g
}
K=1
*_i32(a,uint32(b)+32)=K
aE= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=aE+K
C:T=l+1
if T<l{goto D
}
x=T
E:U=1
y=n+U
aV=int32(*_u8(a,uint32(y)))
if aV!=0{l=x
n=y
t=t+U
goto A
}
*_i32(a,uint32(b)+16)=y
aW=Fn15280(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
I=x
goto z
r:if j!=13{goto v
}
goto d
c:return
F:Fn15223(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto f
x:at= *_i32(a,uint32(l0)+40)
if r<at{goto F
}
Fn15281(m,l0,60)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return
j:Fn15278(m,l0,60,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+40)
if aA<=r{goto c
}
G:Fn15223(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l0)+40)
if r<aC{goto G
}
goto c
y:if G!=60{goto j
}
H=int32(*_u8(a,uint32(k)+1))
if H==63{goto k
}
if H!=33{goto j
}
av=int32(*_u8(a,uint32(k)+2))
if av!=91{goto k
}
Fn15233(m,l0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto f
k:Fn15226(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto f
g:aU= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aU+1
goto C
H: *_i32(a,uint32(b)+16)=n
if l<5{f=b
goto h
}
aF=int32(*_u8(a,uint32(b)+52))
if aF&64!=0{f=b
goto h
}
aG= *_i32(a,uint32(b)+20)
if 249<aG-t{f=b
goto h
}
aH=Fn15280(m,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+36)
f=aJ
h:L= *_i32(a,uint32(f)+52)
if L&64!=0{goto I
}
d= *_i32(a,uint32(l0)+36)
u= *_i32(a,uint32(d))
if u==0{goto l
}
aK= *_i32(a,uint32(d)+16)
aL= *_i32(a,uint32(d)+12)
p=aK-aL
if uint32(p)<81{goto l
}
aM= *_i32(a,uint32(u)+16)
v=Fn15074(m,aM,p-80)
a=m.M
if v!=0{goto J
}
Q=p
K:aN= *_i32(a,uint32(u)+16)
Fn15086(m,aN,d,Q)
a=m.M
l:R= *_i32(a,uint32(l0)+36)
aO= *_i32(a,uint32(R)+52)
w=R
S=aO
L:if S&64!=0{goto m
}
aP= *_i32(a,uint32(w)+20)
aQ= *_i32(a,uint32(w)+16)
if 249<aP-aQ{goto m
}
aR=Fn15280(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
m:aT= *_i32(a,uint32(l0)+212)
if aT<2{goto w
}
goto c
B:if o!=13{goto H
}
goto g
I:w=f
S=L
goto L
J:N= *_i32(a,uint32(d)+36)
O=N+v
if uint32(O)<uint32(N){goto M
}
P=O
N: *_i32(a,uint32(d)+36)=P
Q=p-v
goto K
M:P= -1
goto N
D:x=2147483647
goto E
t:z=2147483647
goto u
}
func Fn15760(m*base.Module,l0 int32)int32{a:=m.M
var ak,al,W,am,a6,an,X,Y,a7,j,ao,I,k,a8,f,a9 int32
var ba,ap,Z,bb,J,aq,ar,l,bc,n,as,bd,K,L,aa,ab int32
var at,be,au,o,bf,bg,bh,bi,bj,bk,av,bl,p,aw,bm,q int32
var ax,N,r,bn,s,ay,az,O,t,u,v,bo,b,bp,bq,ac int32
var d,P,aA,br,Q,ad,aB,aC,aD,bs,bt,bu,bv,bw,bx,w int32
var x,aE,by,R,S,ae,af,aF,bz,aG,y,bA,bB,z,aH,bC int32
var A,aI,e,bD,bE,bF,T,bG,aJ,bH,aK,c,ag,aL,bI,ah int32
var aM,ai,aN,aO,aP,bJ,bK,bL,aQ,bM,bN,B,aR,bO,aS,aT int32
var bP,bQ,bR,C,g,aU,U,bS,bT,bU,D,bV,bW,bX,bY,aV int32
var aW,aj,aX,bZ,aY,b0,aZ,b1,b2,a0,b3,a1,E,F,a2,b4 int32
var G,h,i,a3,H,a4,b5,V,a5 int32
ak=0
al= *_i32(a,uint32(l0)+72)
if al== -1{goto s
}
a5=al
t:return a5
s:W=1
am= *_i32(a,uint32(l0)+52)
if am<=0{V=W
goto p
}
a6= *_i32(a,uint32(l0)+80)
an=a6&1
X=am
Y=ak
u:a7= *_i32(a,uint32(l0)+56)
j= *_i32(a,uint32(a7+Y<<2))
if j==0{q=X
goto q
}
ao= *_i32(a,uint32(j)+24)
if ao<2{q=X
goto q
}
I=ao
k=0
v:a8= *_i32(a,uint32(j)+28)
f=a8+k*20
a9= *_i32(a,uint32(f))
if a9==0{p=I
goto j
}
ba= *_i32(a,uint32(f)+4)
if ba<0{p=I
goto j
}
if k==0{p=I
goto j
}
ap=k
Z=12
w:bb= *_i32(a,uint32(j)+28)
J=bb+Z
aq=J-8
ar= *_i32(a,uint32(aq))
if ar<0{goto a
}
l= *_i32(a,uint32(J-12))
if l==0{goto a
}
bc= *_i32(a,uint32(f)+4)
if bc!=ar{goto a
}
n= *_i32(a,uint32(f))
if n==l{goto d
}
if n==0{goto a
}
as= *_i32(a,uint32(n)+4)
bd= *_i32(a,uint32(l)+4)
if as!=bd{goto a
}
switch as-2{case 0:goto x
default:case 3:goto y
}
a:av=ap-1
if av!=0{ap=av
Z=Z+20
goto w
}
bl= *_i32(a,uint32(j)+24)
p=bl
j:aw=k+1
if aw<p{I=p
k=aw
goto v
}
bm= *_i32(a,uint32(l0)+52)
q=bm
q:ax=Y+1
if ax<q{X=q
Y=ax
goto u
}
if q<=0{V=W
goto p
}
N=W
r=ak
z:bn= *_i32(a,uint32(l0)+56)
s= *_i32(a,uint32(bn+r<<2))
if s==0{H=N
goto k
}
ay= *_i32(a,uint32(s)+24)
if ay<2{H=N
goto k
}
az=0
O=ay
t=N
u=az
v=az
A:bo= *_i32(a,uint32(s)+28)
b=bo+v*20
bp= *_i32(a,uint32(b))
if bp==0{G=O
h=t
i=u
goto l
}
bq= *_i32(a,uint32(b)+4)
if bq<0{G=O
h=t
i=u
goto l
}
if v==0{G=O
h=t
i=u
goto l
}
ac=16
d=t
P=u
aA=v
B:br= *_i32(a,uint32(s)+28)
Q=br+ac
ad=Q-12
aB= *_i32(a,uint32(ad))
if aB<0{E=d
F=P
goto m
}
aC=Q-16
aD= *_i32(a,uint32(aC))
if aD!=0{goto C
}
bC= *_i32(a,uint32(l0)+56)
A= *_i32(a,uint32(bC+aB<<2))
aI= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b))
bD=m.G0
bE=m.G4
if bD-bE<65536{goto D
}
bF=m.G0
m.G0=bF-32
T=1
if A==0{U=T
goto n
}
bG= *_i32(a,uint32(A)+8)
if bG==2{U=T
goto n
}
aJ= *_i32(a,uint32(A)+24)
if aJ<=0{U=T
goto n
}
bH= *_i32(a,uint32(l0)+80)
aK=bH&1
c=T
ag=16
aL=aJ
E:bI= *_i32(a,uint32(A)+28)
ah=bI+ag
aM=ah-12
ai= *_i32(a,uint32(aM))
if ai<0{g=c
goto e
}
if r==ai{g=c
goto e
}
aN=ah-16
aO= *_i32(a,uint32(aN))
if aO==0{goto F
}
bM=Fn15762(m,aO,e,base.B2i32(aK==0))
a=m.M
if bM==0{g=c
goto e
}
bN= *_i32(a,uint32(aM))
if bN!=aI{goto c
}
B= *_i32(a,uint32(aN))
if B==e{C=c
goto f
}
if e==0{goto c
}
if B==0{goto c
}
aR= *_i32(a,uint32(B)+4)
bO= *_i32(a,uint32(e)+4)
if aR!=bO{goto c
}
switch aR-2{case 0:goto G
default:case 3:goto H
}
c:C=0
f: *_i32(a,uint32(ah))=1
g=C
e:aU=aL-1
if aU!=0{c=g
ag=ag+20
aL=aU
goto E
}
U=g
n:bS=m.G0
m.G0=bS+32
bT= *_i32(a,uint32(l0)+56)
bU= *_i32(a,uint32(ad))
D= *_i32(a,uint32(bT+bU<<2))
bV=m.G0
bW=m.G4
if bV-bW<65536{goto I
}
bX=m.G0
m.G0=bX-32
if D==0{goto o
}
bY= *_i32(a,uint32(D)+8)
if bY!=2{goto o
}
aV=0
*_i32(a,uint32(D)+8)=aV
aW= *_i32(a,uint32(D)+24)
if aW<=aV{goto o
}
aj=4
aX=aW
J:bZ= *_i32(a,uint32(D)+28)
aY=bZ+aj
b0= *_i32(a,uint32(aY-4))
if b0!=0{goto r
}
aZ= *_i32(a,uint32(aY))
if aZ<0{goto r
}
b1= *_i32(a,uint32(l0)+56)
b2= *_i32(a,uint32(b1+aZ<<2))
Fn15764(m,l0,b2)
a=m.M
r:a0=aX-1
if a0!=0{aj=aj+20
aX=a0
goto J
}
o:b3=m.G0
m.G0=b3+32
if U!=0{E=d
F=P
goto m
}
*_i32(a,uint32(b)+16)=1
a1=0
K:E=a1
F=b
m:a2=aA-1
if a2!=0{ac=ac+20
d=E
P=F
aA=a2
goto B
}
b4= *_i32(a,uint32(s)+24)
G=b4
h=E
i=F
l:a3=v+1
if a3<G{O=G
t=h
u=i
v=a3
goto A
}
if i==0{H=h
goto k
}
*_i32(a,uint32(i)+16)=2
H=h
k:a4=r+1
b5= *_i32(a,uint32(l0)+52)
if a4<b5{N=H
r=a4
goto z
}
V=H
p: *_i32(a,uint32(l0)+72)=V
a5=V
goto t
d:bh= *_i32(a,uint32(f)+8)
bi= *_i32(a,uint32(J-4))
if bh!=bi{goto a
}
bj= *_i32(a,uint32(f)+12)
bk= *_i32(a,uint32(J))
if bj!=bk{goto a
}
*_i32(a,uint32(aq))= -1
goto a
x:bf= *_i32(a,uint32(n)+32)
bg= *_i32(a,uint32(l)+32)
if bf!=bg{goto a
}
goto d
y:K= *_i32(a,uint32(l)+20)
L= *_i32(a,uint32(n)+20)
if an!=0{goto L
}
if L==K{goto M
}
if L==0{goto N
}
if K==0{goto O
}
aa=L
ab=K
P:at=int32(*_u8(a,uint32(aa)))
be=int32(*_u8(a,uint32(ab)))
if at!=be{goto Q
}
au=1
if at!=0{aa=aa+au
ab=ab+au
goto P
}
o=1
g:if o!=0{goto d
}
goto a
L:if L==K{goto d
}
goto a
M:o=1
goto g
N:o=0
goto g
O:o=0
goto g
Q:o=0
goto g
C:bs= *_i32(a,uint32(b))
bt=Fn15762(m,bs,aD,1)
a=m.M
if bt==0{E=d
F=P
goto m
}
bu= *_i32(a,uint32(b)+4)
bv= *_i32(a,uint32(ad))
if bu!=bv{goto b
}
bw= *_i32(a,uint32(b)+8)
bx= *_i32(a,uint32(Q-8))
if bw==bx{goto b
}
w= *_i32(a,uint32(b))
x= *_i32(a,uint32(aC))
if w==x{z=d
goto h
}
if w==0{goto b
}
if x==0{goto b
}
aE= *_i32(a,uint32(w)+4)
by= *_i32(a,uint32(x)+4)
if aE!=by{goto b
}
switch aE-2{case 0:goto R
default:case 3:goto S
}
b:z=0
h:aH=1
*_i32(a,uint32(b)+16)=aH
*_i32(a,uint32(Q))=aH
a1=z
goto K
R:bA= *_i32(a,uint32(w)+32)
bB= *_i32(a,uint32(x)+32)
if bA==bB{z=d
goto h
}
goto b
S:R= *_i32(a,uint32(x)+20)
S= *_i32(a,uint32(w)+20)
if an!=0{goto T
}
if S==R{goto U
}
if S==0{goto V
}
if R==0{goto W
}
ae=S
af=R
X:aF=int32(*_u8(a,uint32(ae)))
bz=int32(*_u8(a,uint32(af)))
if aF!=bz{goto Y
}
aG=1
if aF!=0{ae=ae+aG
af=af+aG
goto X
}
y=1
i:if y==0{goto b
}
z=d
goto h
T:if S!=R{goto b
}
z=d
goto h
U:y=1
goto i
V:y=0
goto i
W:y=0
goto i
Y:y=0
goto i
D:base.Wasm_trap_unreachable()
for{}
F:aP=2
*_i32(a,uint32(A)+8)=aP
bJ= *_i32(a,uint32(l0)+56)
bK= *_i32(a,uint32(bJ+ai<<(uint(aP)%32)))
bL=Fn15763(m,l0,bK,r,aI,e)
a=m.M
if bL!=0{goto Z
}
aQ=0
aa:g=aQ
goto e
Z:aQ=c
goto aa
G:bQ= *_i32(a,uint32(B)+32)
bR= *_i32(a,uint32(e)+32)
if bQ==bR{C=c
goto f
}
goto c
H:aS= *_i32(a,uint32(e)+20)
aT= *_i32(a,uint32(B)+20)
if aK!=0{goto ab
}
bP=Fn15581(m,aT,aS)
a=m.M
if bP==0{goto c
}
C=c
goto f
ab:if aT!=aS{goto c
}
C=c
goto f
I:base.Wasm_trap_unreachable()
for{}
}
func Fn16853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var L,c,d,N,h,O,P,n,Q,e,v,o,w,R,S,f int32
var T,U,p,V,x,W,X,i,Y,j,q,y,Z,aa,g,ab int32
var ac,z,ad,A,k,ae,af,ag,B,ah,C,ai,aj,ak,al,D int32
var am,an,ao,ap,aq,ar,as,E,at,F,G,r,au,av,l,aw int32
var ax,s,ay,H,I,J,az,aA,K,aB,aC,aD,aE,t,aF,aG int32
var aH,u,aI,b int32
L=m.G0
c=L-16
m.G0=c
d=1
if l3!=0{b=d
goto b
}
N= *_i32(a,uint32(l0)+952)
if N!=0{b=d
goto b
}
h= *_i32(a,uint32(l1)+8)
if h==0{goto e
}
e= *_i32(a,uint32(l1))
v=int32(*_u8(a,uint32(e)))
*_i32(a,uint32(l0)+2096)=v
o=1
*_i32(a,uint32(l1)+8)=h-o
*_i32(a,uint32(l1))=e+o
if v!=o{goto f
}
if 3<=uint32(h){goto g
}
h:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9123752,364,8461522)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p=0
Fn16899(m,l0,50,110,p,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=p
b:m.G0=c+16
return b
e:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9123752,351,8461522)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
n=0
Fn16899(m,l0,50,110,n,n)
a=m.M
Q=m.ExcPending
if Q==0{b=n
goto b
}
a:return 0
f: *_i32(a,uint32(l0)+2096)= -1
b=d
goto b
i: *_i32(a,uint32(l1)+8)=w-f
x=e+3
*_i32(a,uint32(l1))=x+f
W= *_i32(a,uint32(l0)+2112)
Fn19451(m,W,10594)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if f!=0{goto j
}
*_i32(a,uint32(l0)+2112)=0
k:G= *_i32(a,uint32(l1)+8)
if 2<=uint32(G){goto l
}
m:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9123752,419,8461522)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
s=0
Fn16899(m,l0,50,110,s,s)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=s
goto b
g:w=h-3
R=int32(*_u8(a,uint32(e)+2))
S=int32(*_u8(a,uint32(e)+1))
f=R|S<<8
if uint32(f)<=uint32(w){goto i
}
goto h
n:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9123752,376,8461522)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
u=0
Fn16899(m,l0,80,524303,u,u)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
b=u
goto b
j:i=Fn19435(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if i!=0{goto o
}
p: *_i32(a,uint32(l0)+2112)=i
if i==0{goto n
}
j=x
q=f
q:if q==1{goto c
}
y=q-2
Z=int32(*_u8(a,uint32(j)+1))
aa=int32(*_u8(a,uint32(j)))
g=Z|aa<<8
if uint32(y)<uint32(g){goto c
}
if g!=0{goto r
}
c:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9123752,390,8461522)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
z=0
Fn16899(m,l0,50,110,z,z)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b=0
goto b
o: *_i32(a,uint32(i)+24)=10864
goto p
r:A=j+2
*_i32(a,uint32(c)+12)=A
k=Fn17080(m,0,c+12,g,24336824)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if k==0{goto s
}
C=A+g
ai= *_i32(a,uint32(c)+12)
if C!=ai{goto t
}
an= *_i32(a,uint32(l0)+2112)
ao=Fn19448(m,an,k)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto u
}
F=y-g
if F!=0{j=C
q=F
goto q
}
goto k
s:Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9123752,398,8461522)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
B=0
Fn16899(m,l0,50,110,B,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b=0
goto b
t:Fn19091(m,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9123752,404,8461522)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
D=0
Fn16899(m,l0,50,110,D,D)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b=0
goto b
u:Fn19091(m,k)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9123752,411,8461522)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
E=0
Fn16899(m,l0,80,786691,E,E)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b=0
goto b
v:H=0
*_i32(a,uint32(l1)+8)=H
I=r+2
J=I+l
*_i32(a,uint32(l1))=J
if l==H{b=d
goto b
}
*_i32(a,uint32(c)+8)=I
az= *_i32(a,uint32(l0)+2116)
Fn19451(m,az,10593)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
K=Fn17080(m,0,c+8,l,24362780)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+2116)=K
if K!=0{goto w
}
d:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9123752,430,8461522)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
t=0
Fn16899(m,l0,50,110,t,t)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b=t
goto b
l:r= *_i32(a,uint32(l1))
au=int32(*_u8(a,uint32(r)))
av=int32(*_u8(a,uint32(r)+1))
l=au<<8|av
if G-2==l{goto v
}
goto m
w:aC= *_i32(a,uint32(c)+8)
if aC==J{b=d
goto b
}
goto d
goto d
}
func Fn18069(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var R,c,i,q,y,z,r,A,B,C,s,S,T,j,U,V int32
var D,n,W,E,t,o,X,Y,F,Z,g,G,aa,h,ab,H int32
var ac,I,ad,ae,J,af,ag,ah,u,p,K,L,ai,aj,ak,al int32
var am,N,an,b,ao,v,ap,k,aq,l,ar,as,w,at,au,av int32
var x,aw,ax,ay,az,O,aA,d,e,aB,aC,P,aD,f int32
var aE,aF,Q,aG,aH int64
R=m.G0
c=R-32
m.G0=c
i= -1
if l0==0{e=i
goto b
}
q= *_i32(a,uint32(l0))
if q==0{e=i
goto b
}
y= *_i32(a,uint32(q)+16)
if y&16777216==0{goto i
}
am= *_i32(a,uint32(q)+36)
if am==0{goto e
}
*_i32(a,uint32(c)+20)=l1
N=0
*_i32(a,uint32(c)+16)=N
an=m.G0
b=an-96
m.G0=b
*_i32(a,uint32(b)+92)=N
ao= *_i32(a,uint32(c+16)+4)
v=Fn17123(m,ao,b+92)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if v<0{goto j
}
k=b+32
aq= *_i32(a,uint32(b)+92)
*_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=v
*_i32(a,uint32(k)+8)=aq
*_i32(a,uint32(k)+4)=5
*_i32(a,uint32(k))=8780980
l=b+12
ar= *_i32(a,uint32(b)+92)
*_i32(a,uint32(l)+16)= -1
*_i32(a,uint32(l)+12)=v
*_i32(a,uint32(l)+8)=ar
*_i32(a,uint32(l)+4)=5
*_i32(a,uint32(l))=8569919
as= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=as
aE= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=aE
aF= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=aF
w=b+12
*_i32(a,uint32(w)+16)=0
Q=0
*_i64(a,uint32(w)+8)=Q
*_i64(a,uint32(w))=Q
at= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=at
aG= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=aG
aH= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=aH
au=Fn18034(m,l0,b+32)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
x=au
k:aw= *_i32(a,uint32(b)+92)
Fn18829(m,aw,9133708,1063)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
m.G0=b+96
if x!= -2{d=x
goto c
}
e:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9133708,201,8430113)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
O=0
Fn17930(m,6,107,O,O)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f= -2
d:m.G0=c+32
return f|f>>31
b:Fn17928(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17929(m,9133708,203,8430113)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
P=0
Fn17930(m,6,122,P,P)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=e
goto d
c:if 0<d{f=d
goto d
}
e=d
goto b
i:z=y&983047
switch z-65537{case 0,2:goto e
case 1:f=1
goto d
default:}
switch z-6{case 0:goto l
case 1:goto e
default:}
if l1!=0{goto m
}
n:ak=Fn18070(m,l0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{e=0
goto b
}
f=1
goto d
l:r=0
if l1==r{d=r
goto c
}
if l2==0{d=r
goto c
}
A=c+12
B=16
C=c+B
s=0
S= *_i32(a,uint32(l1))
if S!=B{o=s
goto f
}
T= *_i32(a,uint32(l1)+4)
if T==0{o=s
goto f
}
j=Fn17040(m,24173736,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if j==0{o=s
goto f
}
V= *_i32(a,uint32(j)+4)
D= *_i32(a,uint32(j))
n= *_i32(a,uint32(D))
if A!=0{goto o
}
p:if C==0{goto h
}
W= *_i32(a,uint32(D)+8)
E=16
if E<n{goto q
}
t=n
r:if t==0{goto h
}
base.MemoryCopy(m,C,W,t)
h:if n!= -1{g=n
G=j
goto s
}
o=j
f:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9135474,203,8481483)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
F=0
Fn17930(m,13,109,F,F)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g= -1
G=o
s:Fn17094(m,G,24173736)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if uint32(g-17)<4294967280{d= -1
goto c
}
if g!=0{goto t
}
u: *_i32(a,uint32(l2)+16)=g
d=g
goto c
a:return 0
o: *_i32(a,uint32(A))=V
goto p
q:t=E
goto r
t:base.MemoryCopy(m,l2,c+16,g)
goto u
m:h=Fn18070(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if 16<uint32(h){e=i
goto b
}
H=c+16
ac= *_i32(a,uint32(l1))
if ac==4{goto v
}
w:Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9135474,40,8846599)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
J=0
Fn17930(m,13,109,J,J)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
K= -1
x:if K!=h{e=i
goto b
}
L=0
ai=Fn18031(m,l0,L,L,c+16,-1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{e=i
goto b
}
if h!=0{f=h
goto d
}
goto n
y:ag= *_i32(a,uint32(I)+8)
ah= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(ah))
if H==0{goto g
}
if u<h{goto z
}
p=h
A:if p<=0{goto g
}
if p==0{goto g
}
base.MemoryCopy(m,H,ag,p)
g:K=u
goto x
v:I= *_i32(a,uint32(l1)+4)
if I!=0{goto y
}
goto w
z:p=u
goto A
j:x= -1
goto k
}
func Fn19644(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,E,h,F,l,f,i,G,H,I,c,n,J,b,K,L int32
var g,N,O,P,s,Q,R,S,T,U,V,W,X,Y,o,Z int32
var aa,ab,ac,ad,e,ae,af,ag,ah,ai,aj,ak,al,d,t,u int32
var p,am,an,ao,j,ap,aq,ar,as,at,v,au,av,aw,ax,ay int32
var az,w,aA,aB,x,y,z,k,aC,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,A,aQ,aR,B int32
var q,C,D,aS int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=K,N,Q,V,X,ac,ag,aj,ap,as,au,ay,aE,aI,aK,aQ
r=0
E=m.G0
h=E-16
m.G0=h
if l1==r{goto f
}
F= *_i32(a,uint32(l1))
l=F
g:if 0<l{goto h
}
i:m.G0=h+16
return 1
f:l= -1
goto g
h:f=r
j:i=0
if l1==i{c=i
goto b
}
if f<0{c=i
goto b
}
G= *_i32(a,uint32(l1))
if G<=f{c=i
goto b
}
H= *_i32(a,uint32(l1)+4)
I= *_i32(a,uint32(H+f<<2))
c=I
b:n=0
J=m.G0
b=J-224
m.G0=b
*_i32(a,uint32(b)+180)=9844351
*_i32(a,uint32(b)+176)=l3
K=Fn17237(m,l2,9361228,b+176)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b)+164)=9844351
g=l3+4
*_i32(a,uint32(b)+160)=g
N=Fn17237(m,l2,9614916,b+160)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(c))
if P!=0{goto k
}
V=Fn17237(m,l2,9546004,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+116)=9844351
*_i32(a,uint32(b)+112)=g
X=Fn17237(m,l2,9614951,b+112)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
o=l3+16
Z= *_i32(a,uint32(c)+12)
aa= *_i32(a,uint32(c)+16)
Fn17196(m,l2,o,Z,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+100)=9844351
*_i32(a,uint32(b)+96)=g
ac=Fn17237(m,l2,9614800,b+96)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
q= *_i64(a,uint32(c)+24)
e=Fn17054(m,24)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if e!=0{goto l
}
m: *_i32(a,uint32(b)+64)=g
*_i32(a,uint32(b)+68)=9844351
as=Fn17237(m,l2,9612496,b- -64)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
v= *_i32(a,uint32(c)+36)
if v==0{goto n
}
aw= *_i32(a,uint32(c)+32)
Fn17196(m,l2,o,aw,v)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
o: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=g
ay=Fn17237(m,l2,9614881,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
w=0
aA= *_i32(a,uint32(c))
if aA!=0{k=w
goto d
}
aB=int32(*_u8(a,uint32(c)+40))
if aB!=4{k=w
goto d
}
x=int32(*_u8(a,uint32(c)+41))
if x==1{goto p
}
y=0
q:if x==3{goto r
}
z=y
s:k=z
d:if k==0{goto t
}
aG=Fn19058(m,k)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(b)+32)=aG
aI=Fn17237(m,l2,8635152,b+32)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
u: *_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=g
aK=Fn17237(m,l2,9718003,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(c)+44)
aN= *_i32(a,uint32(c)+48)
Fn17196(m,l2,o,aM,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
v:m.G0=b+224
if l1==0{goto w
}
aP= *_i32(a,uint32(l1))
A=aP
x:if f<A-1{goto y
}
e:B=f+1
if l!=B{f=B
goto j
}
goto i
a:return 0
k: *_i32(a,uint32(b)+148)=9844351
s=l3+16
*_i32(a,uint32(b)+144)=s
Q=Fn17237(m,l2,8605248,b+144)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(c)+4)
T= *_i32(a,uint32(c)+8)
Fn17196(m,l2,s,S,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto v
l:C=86400000
D=base.I64_div_u_s(q,C)
af=base.I32_div_u_s(base.I32_wrap_i64(q-D*C),int32(1000))
ag=Fn17486(m,e,0,base.I32_wrap_i64(D),af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(e)+8)
aS=base.I64_rem_u_s(q,int64(1000))
*_u32(a,uint32(b)+84)=uint32(aS)
*_i32(a,uint32(b)+80)=ai
aj=Fn17239(m,b+192,20,9166067,b+80)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=m.G0
d=al-16
m.G0=d
t=b+192
u=Fn37997(m,t)
a=m.M
if 2147483646<uint32(u){j=n
goto c
}
p=0
*_i32(a,uint32(d)+12)=p
*_i32(a,uint32(d)+8)=t
*_i32(a,uint32(d))=u
*_i32(a,uint32(d)+4)=24
am=Fn17490(m,p,d)
a=m.M
if am==p{j=n
goto c
}
if e!=0{goto z
}
A:j=1
c:m.G0=d+16
if j!=0{goto B
}
C:Fn17052(m,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto m
z:an=Fn17048(m,e,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{j=n
goto c
}
goto A
B:ap=Fn17487(m,l2,e)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto C
n:au=Fn17237(m,l2,8926596,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto o
p:y=668
goto q
r:z=794
goto s
t:aC=int32(*_u8(a,uint32(c)+40))
aD=int32(*_u8(a,uint32(c)+41))
*_i32(a,uint32(b)+20)=aD
*_i32(a,uint32(b)+16)=aC
aE=Fn17237(m,l2,9176487,b+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto u
w:A= -1
goto x
y: *_i32(a,uint32(h))=9843598
aQ=Fn17237(m,l2,8635152,h)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto e
goto e
}
func Fn20013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var N,O,P,c,n,z,Q,R,S,i,T,A,U,V,B,W int32
var X,Y,s,Z,t,u,aa,e,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,C,ak,al,v,am,b,an,ao,j,ap,aq,w,D,ar,as int32
var at,au,av,f,aw,ax,ay,E,az,aA,aB,aC,F,aD,aE,G int32
var H,I,aF,aG,J,aH,aI,x,aJ,aK,aL,K,o,aM,aN,L int32
var g,aO,aP,aQ,aR,aS,aT,aU,aV,h,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,y,a4,k,l,a5,a6,p,q,r,a7,a8,d int32
_,_,_,_,_=ap,aJ,aS,a0,a5
N=m.G0
O=m.G4
if N-O<65536{goto i
}
P=m.G0
c=P-80
m.G0=c
n= *_i32(a,uint32(l1))
z= *_i32(a,uint32(l0))
if z==0{goto j
}
i=z
k:T= *_i32(a,uint32(i))
if T==0{goto l
}
m:V= *_i32(a,uint32(i)+4)
if V!=0{goto e
}
B=Fn17054(m,3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(i)+4)=B
if B!=0{goto e
}
n:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9118740,142,8430284)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
s=0
Fn17930(m,13,524299,s,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=s
b:m.G0=c+80
return d
i:base.Wasm_trap_unreachable()
for{}
j:Q=Fn20012(m,l0,l0,l8,l9)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto o
}
S= *_i32(a,uint32(l0))
i=S
goto k
a:return 0
o:d=0
goto b
e:t=0
u=Fn17078(m,l0,l1,l2,24363128,l4,l5,l6,l7,t,t,t)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if u<=0{goto p
}
C= *_i32(a,uint32(l1))
if n==C{goto q
}
b= *_i32(a,uint32(l0))
an= *_i32(a,uint32(b)+8)
Fn18570(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
j=0
*_i32(a,uint32(b)+8)=j
ap=Fn17932(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
w=0
D=b+8
ar= *_i32(a,uint32(b))
as= *_i32(a,uint32(ar))
at=Fn19065(m,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=int32(*_u8(a,uint32(b)+20))
if av&1!=0{goto r
}
G=0
s:x=G
f:switch x+1{case 0:goto t
case 1:goto u
default:k=w
l=j
}
c:a5=Fn17933(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
p=k
q=l
r=1
d:Fn17890(m,q)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn18829(m,p,9118740,235)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
d=r
goto b
l:A=Fn17099(m,24126696)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(i))=A
if A==0{goto n
}
goto m
p:e= *_i32(a,uint32(l0))
if e==0{d=u
goto b
}
ab= *_i32(a,uint32(e))
Fn17140(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(e)+4)
Fn17052(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(e)+8)
Fn18570(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(e)+16)
Fn18829(m,ah,9118740,91)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn18829(m,e,9118740,92)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l0))=0
d=u
goto b
q:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9118740,158,8430284)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
v=0
Fn17930(m,13,786691,v,v)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=v
goto b
u:aL=int32(*_u8(a,uint32(b)+20))
if aL&1!=0{k=w
l=j
goto c
}
K=C-n
*_i32(a,uint32(c)+12)=K
if l5!=0{goto v
}
L=n
g=0
w: *_i32(a,uint32(c)+76)=L
aO= *_i32(a,uint32(b))
aP= *_i32(a,uint32(aO))
aQ=Fn19064(m,c+16,50,aP,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ<=0{goto x
}
aU= *_i32(a,uint32(b)+12)
aV= *_i32(a,uint32(b)+16)
h=Fn17903(m,D,9234060,8705029,c+16,134,aU,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if h==0{k=g
l=h
goto c
}
aX=Fn17866(m,h,c+76,c+12)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{k=g
l=h
goto c
}
aZ= *_i32(a,uint32(c)+12)
if aZ==0{k=g
l=h
goto c
}
a0=Fn17935(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17928(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn17929(m,9118740,225,8430284)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
y=0
Fn17930(m,13,110,y,y)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
p=g
q=h
r=y
goto d
t:aJ=Fn17935(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
p=w
q=j
r= -1
goto d
g:Fn18570(m,f)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
x=0
goto f
h:Fn17928(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn17929(m,9118740,I,8983266)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
J=0
Fn17930(m,11,H,J,J)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto g
r:f=Fn18566(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if f==0{goto y
}
aA=Fn18567(m,f,at)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto z
}
aC= *_i32(a,uint32(f)+8)
F= *_i32(a,uint32(aC)+20)
if F==0{goto A
}
aD=m.T0[F].(func(*base.Module,int32,int32)int32)(m,f,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto g
}
*_i32(a,uint32(D))=f
G=1
goto s
y:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9118740,415,8983266)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
E=0
Fn17930(m,11,524294,E,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
x= -1
goto f
z:H=111
I=420
goto h
A:H=124
I=433
goto h
B:d=0
goto b
v:o=Fn18843(m,n,K,9118740,194)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if o==0{goto B
}
aN=48
*_u8(a,uint32(o))=uint8(aN)
L=o
g=o
goto w
x:aS=Fn17935(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
p=g
q=j
r=0
goto d
}
func Fn20201(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,Z,b,H,aa,ab,ac,v,g,w,x,I,J,ad,ae,af int32
var ag,K,y,z,h,L,N,ah,O,ai,aj,A,ak,al,am,B int32
var C,P,an,ao,ap,k,Q,R,S,i,d,aq,c,ar,as,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,T,aH,D int32
var j,U,l,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,V,bn,bo,W int32
var bp,bq,X,Y,br,e,n,o,p,q,r,s,t,f,bs,bt int64
var E,F,G int64
u=0
Z=m.G0
b=Z-80
m.G0=b
H=int32(*_u8(a,uint32(l0)+408))
aa=H&251
*_u8(a,uint32(l0)+408)=uint8(aa)
if H&48!=16{goto b
}
W=u
c:m.G0=b+80
return W
b:bp= *_i64(a,uint32(l0)+131)
*_i64(a,uint32(b)+39)=bp
bq= *_i64(a,uint32(l0)+124)
*_i64(a,uint32(b)+32)=bq
ab=int32(*_u8(a,uint32(l0)+139))
ac=ab|128
*_u8(a,uint32(b)+47)=uint8(ac)
if l3!=0{goto d
}
S=0
e:X=0
*_i64(a,uint32(b))=X
*_i64(a,uint32(b)+8)=X
Y=3
*_i64(a,uint32(b)+24)=base.I64_extend_i32_u(l3)<<(uint(Y)%64)
br=int64(*_u32(a,uint32(l0)+20))
*_i64(a,uint32(b)+16)=br<<(uint(Y)%64)
i=l0+152
d=l0+92
aq=m.G0
c=aq-16
m.G0=c
if d&7!=0{goto f
}
bs= *_i64(a,uint32(d)+8)
bt= *_i64(a,uint32(d))
E=bs
F=bt
g:G=1
*_i64(a,uint32(c)+8)=E<<63|int64(uint64(F)>>(uint(G)%64))
*_i64(a,uint32(c))=(0-F&G)&-2233785415175766016^int64(uint64(E)>>(uint(G)%64))
Fn20172(m,i,c)
a=m.M
m.G0=c+16
T= *_i32(a,uint32(l0)+8)
if T!=0{goto h
}
i:D=l3& -16
if D!=0{goto j
}
k:j=l3&15
if j!=0{goto l
}
m:l=16
Fn20205(m,i,b,b+l,l)
a=m.M
aI=int32(*_u8(a,uint32(b)))
aJ=int32(*_u8(a,uint32(l0)+140))
aK=aI^aJ
*_u8(a,uint32(b))=uint8(aK)
aL=int32(*_u8(a,uint32(b)+1))
aM=int32(*_u8(a,uint32(l0)+141))
aN=aL^aM
*_u8(a,uint32(b)+1)=uint8(aN)
aO=int32(*_u8(a,uint32(b)+2))
aP=int32(*_u8(a,uint32(l0)+142))
aQ=aO^aP
*_u8(a,uint32(b)+2)=uint8(aQ)
aR=int32(*_u8(a,uint32(b)+3))
aS=int32(*_u8(a,uint32(l0)+143))
aT=aR^aS
*_u8(a,uint32(b)+3)=uint8(aT)
aU=int32(*_u8(a,uint32(b)+4))
aV=int32(*_u8(a,uint32(l0)+144))
aW=aU^aV
*_u8(a,uint32(b)+4)=uint8(aW)
aX=int32(*_u8(a,uint32(b)+5))
aY=int32(*_u8(a,uint32(l0)+145))
aZ=aX^aY
*_u8(a,uint32(b)+5)=uint8(aZ)
a0=int32(*_u8(a,uint32(b)+6))
a1=int32(*_u8(a,uint32(l0)+146))
a2=a0^a1
*_u8(a,uint32(b)+6)=uint8(a2)
a3=int32(*_u8(a,uint32(b)+7))
a4=int32(*_u8(a,uint32(l0)+147))
a5=a3^a4
*_u8(a,uint32(b)+7)=uint8(a5)
a6=int32(*_u8(a,uint32(b)+8))
a7=int32(*_u8(a,uint32(l0)+148))
a8=a6^a7
*_u8(a,uint32(b)+8)=uint8(a8)
a9=int32(*_u8(a,uint32(b)+9))
ba=int32(*_u8(a,uint32(l0)+149))
bb=a9^ba
*_u8(a,uint32(b)+9)=uint8(bb)
bc=int32(*_u8(a,uint32(b)+10))
bd=int32(*_u8(a,uint32(l0)+150))
be=bc^bd
*_u8(a,uint32(b)+10)=uint8(be)
bf=int32(*_u8(a,uint32(b)+11))
bg=int32(*_u8(a,uint32(l0)+151))
bh=bf^bg
*_u8(a,uint32(b)+11)=uint8(bh)
bi=int32(*_u8(a,uint32(b)+15))
bj=bi&127
*_u8(a,uint32(b)+15)=uint8(bj)
*_i32(a,uint32(b)+32)=l
bk= *_i32(a,uint32(l0))
bl=Fn18036(m,bk,l0+108,b+32,b,l)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
V=S|base.B2i32(bl==0)^1
bn=int32(*_u8(a,uint32(l0)+408))
bo=V<<2|bn&235|16
*_u8(a,uint32(l0)+408)=uint8(bo)
W=V
goto c
d:v=l1
g=l3
w=u
x=l2
I=u
n:J=16
*_i32(a,uint32(b)+60)=J
ad= *_i32(a,uint32(l0))
ae=Fn18036(m,ad,b- -64,b+60,b+32,J)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=ag+1
if 2<=uint32(g){goto o
}
C=0
p:P=C+w
an=int32(*_u8(a,uint32(b- -64+C)))
ao=int32(*_u8(a,uint32(l1+P)))
ap=an^ao
*_u8(a,uint32(l2+P))=uint8(ap)
q:k=16
Q=I|base.B2i32(ae==0)
R=w+k
if uint32(R)<uint32(l3){v=v+k
g=g-k
w=R
x=x+k
I=Q
goto n
}
S=base.B2i32(Q!=0)
goto e
a:return 0
o:K=1
if uint32(g)<=uint32(K){goto r
}
y=g
s:if 16<=uint32(y){goto t
}
z=y
u:h=0
v:L=h+x
N=b- -64+h
ah=int32(*_u8(a,uint32(N)))
O=h+v
ai=int32(*_u8(a,uint32(O)))
aj=ah^ai
*_u8(a,uint32(L))=uint8(aj)
A=1
ak=int32(*_u8(a,uint32(N+A)))
al=int32(*_u8(a,uint32(O+A)))
am=ak^al
*_u8(a,uint32(L+A))=uint8(am)
B=h+2
if z&30!=B{h=B
goto v
}
if z&1==0{goto q
}
C=B
goto p
r:y=K
goto s
t:z=16
goto u
f:ar=int32(*_u8(a,uint32(d)+15))
*_u8(a,uint32(c))=uint8(ar)
as=int32(*_u8(a,uint32(d)+14))
*_u8(a,uint32(c)+1)=uint8(as)
at=int32(*_u8(a,uint32(d)+13))
*_u8(a,uint32(c)+2)=uint8(at)
au=int32(*_u8(a,uint32(d)+12))
*_u8(a,uint32(c)+3)=uint8(au)
av=int32(*_u8(a,uint32(d)+11))
*_u8(a,uint32(c)+4)=uint8(av)
aw=int32(*_u8(a,uint32(d)+10))
*_u8(a,uint32(c)+5)=uint8(aw)
ax=int32(*_u8(a,uint32(d)+9))
*_u8(a,uint32(c)+6)=uint8(ax)
ay=int32(*_u8(a,uint32(d)+8))
*_u8(a,uint32(c)+7)=uint8(ay)
az=int32(*_u8(a,uint32(d)+7))
*_u8(a,uint32(c)+8)=uint8(az)
aA=int32(*_u8(a,uint32(d)+6))
*_u8(a,uint32(c)+9)=uint8(aA)
aB=int32(*_u8(a,uint32(d)+5))
*_u8(a,uint32(c)+10)=uint8(aB)
aC=int32(*_u8(a,uint32(d)+4))
*_u8(a,uint32(c)+11)=uint8(aC)
aD=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(c)+12)=uint8(aD)
aE=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(c)+13)=uint8(aE)
aF=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(c)+14)=uint8(aF)
aG=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(c)+15)=uint8(aG)
e= *_i64(a,uint32(c))
n=56
o=65280
p=40
q=16711680
r=24
s=4278190080
t=8
f= *_i64(a,uint32(c)+8)
E=e<<(uint(n)%64)|e&o<<(uint(p)%64)|(e&q<<(uint(r)%64)|e&s<<(uint(t)%64))|(int64(uint64(e)>>(uint(t)%64))&s|int64(uint64(e)>>(uint(r)%64))&q|(int64(uint64(e)>>(uint(p)%64))&o|int64(uint64(e)>>(uint(n)%64))))
F=f<<(uint(n)%64)|f&o<<(uint(p)%64)|(f&q<<(uint(r)%64)|f&s<<(uint(t)%64))|(int64(uint64(f)>>(uint(t)%64))&s|int64(uint64(f)>>(uint(r)%64))&q|(int64(uint64(f)>>(uint(p)%64))&o|int64(uint64(f)>>(uint(n)%64))))
goto g
h:aH= *_i32(a,uint32(l0)+20)
Fn20205(m,i,b,T,(aH+15)&-16)
a=m.M
goto i
j:Fn20205(m,i,b,l2,D)
a=m.M
goto k
l:U=16-j
if U!=0{goto w
}
x:if j!=0{goto y
}
z:Fn20205(m,i,b,b- -64,16)
a=m.M
goto m
w:base.MemoryFill(m,b- -64|j,int32(0),U)
goto x
y:base.MemoryCopy(m,b- -64,l2+D,j)
goto z
}
func Fn20541(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var F,G,H,b,f,I,J,n,K,L,N,O,o,P,i,j int32
var p,Q,R,q,S,r,T,U,s,V,g,W,X,Y,Z,aa int32
var ab,t,ac,d,ad,ae,af,ag,u,ah,v,e,ai,aj,w,ak int32
var k,x,al,y,z,am,an,A,ao,h,l,ap,aq,B,ar,as int32
var at,au,C,av,aw,ax,ay,az,aA,aB,D,aC,E,c,aD int32
F=m.G0
G=m.G4
if F-G<65536{goto h
}
H=m.G0
m.G0=H-32
b= *_i32(a,uint32(l0)+68)
f=int32(*_u8(a,uint32(l0)+80))
if f&8==0{goto i
}
L= *_i32(a,uint32(l0)+84)
if L!=0{goto j
}
if f&2!=0{goto k
}
r= *_i32(a,uint32(l0)+72)
if b!=r{goto l
}
g=l0+16
W= *_i32(a,uint32(l0)+112)
X= *_i32(a,uint32(W)+4)
Y=m.T0[X].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,g,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto m
}
d=l0+72
ad=int32(*_u8(a,uint32(l0)+80))
if ad&1!=0{goto n
}
o:l= *_i32(a,uint32(d))
if uint32(l3)<uint32(l){goto p
}
if l!=0{goto q
}
r:as= *_i32(a,uint32(d))
*_i32(a,uint32(l2))=as
*_i32(a,uint32(d))=0
c:E=1
s:c=E
b:aD=m.G0
m.G0=aD+32
return c
h:base.Wasm_trap_unreachable()
for{}
i:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9125473,387,8803029)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=0
Fn17930(m,57,114,n,n)
a=m.M
K=m.ExcPending
if K==0{c=0
goto b
}
a:return 0
j:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9125473,393,8803029)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=0
Fn17930(m,57,102,o,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=0
goto b
e:if uint32(l3)<uint32(b){goto t
}
aw= *_i32(a,uint32(l0)+112)
ax= *_i32(a,uint32(aw)+4)
ay=m.T0[ax].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l0+16,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto u
}
*_i32(a,uint32(l0)+72)=0
*_i32(a,uint32(l2))=b
goto c
k:if f&1!=0{goto v
}
p= *_i32(a,uint32(l0)+72)
if p==0{goto w
}
if b==p{goto e
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9125473,404,8803029)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
q=0
Fn17930(m,57,107,q,q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=0
goto b
v:i= *_i32(a,uint32(l0+72))
if uint32(b)<=uint32(i){goto f
}
j=b-i
if j==0{goto f
}
base.MemoryFill(m,i+(l0+16),j,j)
f:goto e
w: *_i32(a,uint32(l2))=0
goto c
l:if f&1!=0{goto x
}
if r==0{*_i32(a,uint32(l2))=0
goto c
}
x:Fn17928(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn17929(m,9125473,427,8803029)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
s=0
Fn17930(m,57,107,s,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c=0
goto b
m:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9125473,432,8803029)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
t=0
Fn17930(m,57,102,t,t)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=0
goto b
n:ae= *_i32(a,uint32(d))
if b!=ae{goto y
}
v=g+b-1
e=int32(*_u8(a,uint32(v)))
if e==0{goto g
}
if uint32(b)<uint32(e){goto g
}
k=v
x=e
z:al=int32(*_u8(a,uint32(k)))
if e==al{goto A
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9128040,112,8809387)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
A=0
Fn17930(m,57,100,A,A)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=0
d:if h==0{E=0
goto s
}
goto o
y:Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9128040,97,8809387)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
u=0
Fn17930(m,57,786691,u,u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=0
goto d
g:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9128040,107,8809387)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
w=0
Fn17930(m,57,100,w,w)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h=0
goto d
B: *_i32(a,uint32(d))=b-e
h=1
goto d
A:y=1
z=x-y
if z!=0{k=k-y
x=z
goto z
}
goto B
p:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9125473,442,8803029)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
B=0
Fn17930(m,57,106,B,B)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=0
goto b
q:base.MemoryCopy(m,l1,g,l)
goto r
t:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9125473,409,8803029)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
C=0
Fn17930(m,57,106,C,C)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c=0
goto b
u:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9125473,413,8803029)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
D=0
Fn17930(m,57,102,D,D)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=0
goto b
}
func Fn21544(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,Y,B,H,d,c,j,q,k,l,n,o,r,s,t,u int32
var Z,aa,ab,ac,ad,I,J,ae,D,K,L,af,E,A,ag,ah int32
var ai,v,b,w,x,y,z,f,g,h,i,N,O,P,aj,ak int32
var al,F,am,Q,an,R,ao,ap,G,S,aq,ar,as,at,T,au int32
var C,av,aw,ax,ay,az,aA,aB,aC,U,V,aD,aE,W,X,aF int32
var aG,p int32
e=0
Y=m.G0
B=Y-16
m.G0=B
if l0==e{goto d
}
if l1==0{goto e
}
H= *_i32(a,uint32(l1))
if H==0{goto e
}
d=l1
c=H
j=e
q=e
k=e
l=e
n=e
o=e
r=e
s=e
t=e
u=e
m:Z=int32(*_u8(a,uint32(c)))
switch Z-100{case 0:goto n
default:v=j
b=q
w=k
x=l
y=n
z=o
f=r
g=s
h=t
i=u
case 5:goto o
case 9:goto p
case 15:goto q
}
c:N=d+20
O= *_i32(a,uint32(N))
if O!=0{d=N
c=O
j=v
q=b
k=w
l=x
n=y
o=z
r=f
s=g
t=h
u=i
goto m
}
if i!=0{goto r
}
s:if h!=0{goto t
}
u:if b==0{goto f
}
T= *_i32(a,uint32(l0)+4)
au= *_i32(a,uint32(b)+4)
if au==4{goto v
}
az=Fn18897(m,b,T)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto f
}
d:p=0
b:m.G0=B+16
return p
e:p=1
goto b
g:v=j
b=q
w=k
x=l
y=n
z=o
f=r
g=s
h=t
i=u
goto c
h:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9111922,A,8674860)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(B))=c
Fn17930(m,57,252,9040380,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto d
q:ad=int32(*_u8(a,uint32(c)+1))
switch ad-97{case 0:goto w
default:v=j
b=q
w=k
x=l
y=n
z=o
f=r
g=s
h=t
i=u
goto c
case 8:goto x
}
p:ac=Fn37990(m,8986118,c+1)
a=m.M
if ac!=0{goto g
}
if k==0{v=j
b=d
w=d
x=l
y=n
z=o
f=r
g=s
h=t
i=u
goto c
}
A=232
goto h
o:ab=Fn37990(m,8706198,c+1)
a=m.M
if ab!=0{goto g
}
if l==0{v=j
b=q
w=k
x=d
y=n
z=o
f=d
g=s
h=t
i=u
goto c
}
A=221
goto h
n:aa=Fn37990(m,8464904,c+1)
a=m.M
if aa!=0{goto g
}
if j==0{v=d
b=q
w=k
x=l
y=n
z=o
f=r
g=s
h=d
i=u
goto c
}
A=197
goto h
x:K=int32(*_u8(a,uint32(c)+2))
if K!=122{goto y
}
L=int32(*_u8(a,uint32(c)+3))
if L!=101{goto z
}
af=int32(*_u8(a,uint32(c)+4))
E=af
i:if E!=0{goto g
}
if n==0{v=j
b=q
w=k
x=l
y=d
z=o
f=r
g=s
h=t
i=d
goto c
}
A=258
goto h
w:I=int32(*_u8(a,uint32(c)+2))
if I!=108{goto A
}
J=int32(*_u8(a,uint32(c)+3))
if J!=116{goto B
}
ae=int32(*_u8(a,uint32(c)+4))
D=ae
j:if D!=0{goto g
}
if o==0{v=j
b=q
w=k
x=l
y=n
z=d
f=r
g=d
h=t
i=u
goto c
}
A=247
goto h
A:D=108-I
goto j
B:D=116-J
goto j
y:E=122-K
goto i
z:E=101-L
goto i
a:return 0
r:P= *_i32(a,uint32(l0+8))
aj= *_i32(a,uint32(l0)+4)
if aj==1{goto C
}
R= -1
D:ao=Fn18902(m,i,R)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto d
}
goto s
C:if P==0{goto E
}
Q=Fn18082(m,P)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if Q<=0{goto d
}
R=Q
goto D
E:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9130851,203,8870359)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
F=0
Fn17930(m,57,129,F,F)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
p=F
goto b
t:G=0
S= *_i32(a,uint32(l0+8))
if S==G{p=G
goto b
}
aq=Fn18080(m,S)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn18915(m,h,aq)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{p=G
goto b
}
goto u
f:if g==0{goto k
}
U= *_i32(a,uint32(l0)+16)
if U!=0{goto F
}
G: *_i32(a,uint32(g)+16)=0
k:if f==0{goto e
}
W= *_i32(a,uint32(l0)+56)
if W!=0{goto H
}
l: *_i32(a,uint32(f)+16)=0
goto e
I:aB=Fn18915(m,b,9312214)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{p=C
goto b
}
goto f
v:C=0
switch T{case 0:goto I
case 1:goto J
case 2:default:p=C
goto b
}
ax=Fn18915(m,b,9169405)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto f
}
p=C
goto b
J:av=Fn18915(m,b,9169303)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto f
}
p=C
goto b
K:aD=Fn18917(m,g,U,V)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto d
}
goto k
F:V= *_i32(a,uint32(l0)+20)
if V!=0{goto K
}
goto G
L:aF=Fn18917(m,f,W,X)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto e
}
goto d
H:X= *_i32(a,uint32(l0)+60)
if X!=0{goto L
}
goto l
goto l
}
func Fn21853(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,V,c,N,O,e,b,g,h,i,j,k,l,n,u,v int32
var w,x,y,z,A,W,X,Y,Z,aa,ab,ac,P,Q,ad,L int32
var R,ae,S,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,I,aq int32
var ar,as,B,C,D,E,F,G,H,f,o,p,q,r,s,t int32
var T,U,at,au,av,aw,J int32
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
case 11:goto j
case 14:goto k
case 17:goto l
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
*_i32(a,uint32(c)+28)=q
*_i32(a,uint32(c)+24)=r
*_i32(a,uint32(c)+12)=s
*_i32(a,uint32(c)+20)=t
*_i32(a,uint32(c)+40)=f
*_i32(a,uint32(c)+16)=p
*_i32(a,uint32(c)+8)=o
if f==0{goto e
}
at=Fn18915(m,f,9844351)
a=m.M
au=m.ExcPending
if au!=0{goto d
}
if at!=0{goto e
}
J=0
f:m.G0=c+48
return J
e:av=Fn21862(m,l0,c+8,l2,l3,l4)
a=m.M
aw=m.ExcPending
if aw!=0{goto d
}
J=av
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
aq=m.ExcPending
if aq!=0{goto d
}
Fn17929(m,9109731,I,8676165)
a=m.M
ar=m.ExcPending
if ar!=0{goto d
}
*_i32(a,uint32(c))=b
Fn17930(m,57,252,9040380,c)
a=m.M
as=m.ExcPending
if as!=0{goto d
}
J=0
goto f
l:af=int32(*_u8(a,uint32(b)+1))
if af!=101{goto a
}
ag=int32(*_u8(a,uint32(b)+2))
if ag!=99{goto a
}
ah=int32(*_u8(a,uint32(b)+3))
if ah!=117{goto a
}
ai=int32(*_u8(a,uint32(b)+4))
if ai!=114{goto a
}
aj=int32(*_u8(a,uint32(b)+5))
if aj!=105{goto a
}
ak=int32(*_u8(a,uint32(b)+6))
if ak!=116{goto a
}
al=int32(*_u8(a,uint32(b)+7))
if al!=121{goto a
}
am=int32(*_u8(a,uint32(b)+8))
if am!=45{goto a
}
an=int32(*_u8(a,uint32(b)+9))
switch an-98{case 0:goto m
case 1:goto n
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
k:ac=int32(*_u8(a,uint32(b)+1))
switch ac-114{case 0:goto o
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
case 3:goto p
}
j:Y=int32(*_u8(a,uint32(b)+1))
if Y!=97{goto a
}
Z=int32(*_u8(a,uint32(b)+2))
switch Z-110{case 0:goto q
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
case 10:goto r
}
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
I=303
goto c
r:ab=Fn37990(m,8870724,b+3)
a=m.M
if ab!=0{goto a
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
I=333
goto c
q:aa=Fn37990(m,8464458,b+3)
a=m.M
if aa!=0{goto a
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
I=322
goto c
p:R=int32(*_u8(a,uint32(b)+2))
if R!=98{goto s
}
ae=int32(*_u8(a,uint32(b)+3))
S=ae
t:if S!=0{goto a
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
I=361
goto c
o:P=int32(*_u8(a,uint32(b)+2))
if P!=105{goto u
}
Q=int32(*_u8(a,uint32(b)+3))
if Q!=118{goto v
}
ad=int32(*_u8(a,uint32(b)+4))
L=ad
g:if L!=0{goto a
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
I=350
goto c
u:L=105-P
goto g
v:L=118-Q
goto g
s:S=98-R
goto t
n:ap=Fn37990(m,8404101,b+10)
a=m.M
if ap!=0{goto a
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
I=420
goto c
m:ao=Fn37990(m,8541645,b+10)
a=m.M
if ao!=0{goto a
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
I=409
goto c
d:return 0
}
func Fn23122(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,C,D,E,b,n,c,i,F,G,H,I,o,J,p,K int32
var L,N,O,P,q,Q,R,g,d,S,T,U,V,r,W,s int32
var X,Y,Z,aa,ab,t,ac,ad,u,ae,h,af,ag,ah,ai,v int32
var aj,w,ak,al,am,an,ao,x,y,j,ap,k,l,aq,z,ar int32
var as,at,e int32
var A,B int64
f=l1
C=m.G0
D=m.G4
if C-D<65536{goto i
}
E=m.G0
b=E-160
m.G0=b
n=int32(*_u8(a,uint32(l0)+16))
if n<=f{e=0
goto b
}
c= *_i32(a,uint32(l0)+8)
if 2<=uint32(n){goto j
}
k:if f==0{goto l
}
m: *_u8(a,uint32(l0)+16)=uint8(f)
e=0
b:m.G0=b+160
return e
i:base.Wasm_trap_unreachable()
for{}
c:at= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(l0)+20)=at
e=2058
goto b
d:as= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(l0)+20)=as
e=2314
goto b
j:i= *(*int32)(unsafe.Add(a,_consts[61]))
if f!=1{g=i
d=c
goto e
}
*_i64(a,uint32(b)+112)=510
*_i32(a,uint32(b)+96)=0
A=base.I64_extend_i32_s(i+2)
*_i64(a,uint32(b)+104)=A
F=int32(*_u16(a,uint32(l0)+18))
if F&3==1{goto n
}
L= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+80)=b+96
N= *(*int32)(unsafe.Add(a,_consts[62]))
O=m.T0[N].(func(*base.Module,int32,int32,int32)int32)(m,L,8,b+80)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
q=O
o:if q!=0{goto d
}
Q= *(*int32)(unsafe.Add(a,_consts[61]))
R= *_i32(a,uint32(l0)+8)
g=Q
d=R
e: *_i64(a,uint32(b)+112)=2
*_i32(a,uint32(b)+96)=2
*_i64(a,uint32(b)+104)=base.I64_extend_i32_s(g)
S=int32(*_u16(a,uint32(l0)+18))
if S&3==1{goto p
}
Y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+48)=b+96
Z= *(*int32)(unsafe.Add(a,_consts[62]))
aa=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,Y,8,b+48)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
t=aa
q:if t!=0{goto c
}
r:ac=1
*_u8(a,uint32(c)+28)=uint8(ac)
goto k
n:G=int32(*_u8(a,uint32(c)+29))
if G!=0{g=i
d=c
goto e
}
*_i64(a,uint32(b)+144)=510
*_i64(a,uint32(b)+136)=A
*_i32(a,uint32(b)+128)=1
H= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+64)=b+128
I= *(*int32)(unsafe.Add(a,_consts[62]))
o=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,H,8,b- -64)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if o<0{goto d
}
p=1
*_u8(a,uint32(c)+29)=uint8(p)
K= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=K+p
q=o
goto o
a:return 0
p:T=int32(*_u8(a,uint32(d)+29))
if T!=0{goto r
}
*_i64(a,uint32(b)+144)=510
*_i32(a,uint32(b)+128)=1
*_i64(a,uint32(b)+136)=base.I64_extend_i32_s(g+2)
U= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+32)=b+128
V= *(*int32)(unsafe.Add(a,_consts[62]))
r=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,U,8,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if r<0{goto c
}
s=1
*_u8(a,uint32(d)+29)=uint8(s)
X= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=X+s
t=r
goto q
l:ad= *_i32(a,uint32(c)+20)
u=ad-1
*_i32(a,uint32(c)+20)=u
if u!=0{goto s
}
B=0
*_i64(a,uint32(b)+104)=B
*_i32(a,uint32(b)+96)=2
*_i64(a,uint32(b)+112)=B
ae=int32(*_u16(a,uint32(l0)+18))
if ae&3==1{goto t
}
al= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+16)=b+96
am= *(*int32)(unsafe.Add(a,_consts[62]))
an=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,al,8,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
x=an
u:if x!=0{goto f
}
v:y=0
*_u8(a,uint32(c)+28)=uint8(y)
k=y
l=1
g:aq= *_i32(a,uint32(c)+24)
z=aq-1
*_i32(a,uint32(c)+24)=z
if z==0{goto w
}
h:if l==0{e=k
goto b
}
goto m
s:k=0
l=1
goto g
f:j=0
*_u8(a,uint32(c)+28)=uint8(j)
*_u8(a,uint32(l0)+16)=uint8(j)
ap= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(l0)+20)=ap
k=2058
l=j
goto g
t:h= *_i32(a,uint32(l0)+8)
af=int32(*_u8(a,uint32(h)+29))
if af!=0{goto v
}
*_i32(a,uint32(b)+128)=1
*_i64(a,uint32(b)+144)=510
ag= *(*int32)(unsafe.Add(a,_consts[61]))
*_i64(a,uint32(b)+136)=base.I64_extend_i32_s(ag+2)
ah= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b))=b+128
ai= *(*int32)(unsafe.Add(a,_consts[62]))
v=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,ah,8,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if v<0{goto f
}
w=1
*_u8(a,uint32(h)+29)=uint8(w)
ak= *_i32(a,uint32(h)+24)
*_i32(a,uint32(h)+24)=ak+w
x=v
goto u
w:Fn23123(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto h
goto h
}
func Fn23174(m*base.Module,l0 int32){a:=m.M
var G,H,I,J,K,l,L,d,n,N,O,P,o,Q,e,f int32
var R,p,q,S,T,U,g,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,c,af,ag,ah,r,ai,aj,ak,al,am,s,h,b,an,ao int32
var ap,t,aq,ar,as,at,i,au,u,av,aw,ax,ay,az,aA,aB int32
var aC,v,w,aD,aE,aF,aG,j,x,aH,aI,aJ,y,z,aK,aL int32
var aM,aN,aO,A,aP,aQ,aR,aS,aT,aU,aV,aW,aX,B,k,C int32
var D,aY,aZ,a0,a1,a2,E,a3,a4 int32
var F int64
_,_,_,_,_,_,_=T,Z,ab,ak,as,ay,aI
G=m.G0
H=m.G4
if G-H<65536{goto i
}
I=m.G0
m.G0=I-32
J= *_i32(a,uint32(l0)+60)
Fn22962(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=0
*_i32(a,uint32(l0)+60)=l
L= *_i32(a,uint32(l0)+104)
if l<L{goto j
}
k:e= *_i32(a,uint32(l0)+72)
f= *_i32(a,uint32(e))
R=int32(*_u8(a,uint32(l0)+4))
if R!=0{goto l
}
if f==0{goto c
}
q=f
m:S= *_i32(a,uint32(q)+4)
T=m.T0[S].(func(*base.Module,int32)int32)(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e))=0
c:g= *_i32(a,uint32(l0)+100)
if g!=0{goto n
}
o: *_i32(a,uint32(l0)+56)=0
*_i64(a,uint32(l0)+100)=0
c= *_i32(a,uint32(l0)+232)
if c!=0{goto p
}
aC=int32(*_u8(a,uint32(l0)+4))
if aC!=0{goto d
}
v= *_i32(a,uint32(l0)+64)
w= *_i32(a,uint32(v))
if w==0{goto e
}
aD= *_i32(a,uint32(w)+48)
aE=m.T0[aD].(func(*base.Module,int32)int32)(m,v)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE&2048==0{goto e
}
aG=int32(*_u8(a,uint32(l0)+5))
if aG&5==1{goto f
}
e:j= *_i32(a,uint32(l0)+68)
x= *_i32(a,uint32(j))
if x==0{goto f
}
aH= *_i32(a,uint32(x)+4)
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,j)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(j))=0
f:y= *_i32(a,uint32(l0)+64)
z= *_i32(a,uint32(y))
if z==0{goto q
}
aL=int32(*_u8(a,uint32(l0)+13))
if aL==0{goto r
}
A=1
s:aP=int32(*_u8(a,uint32(l0)+18))
if aP!=5{goto t
}
u:aR=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(aR)
if A!=0{goto b
}
aS=int32(*_u8(a,uint32(l0)+17))
if aS!=6{goto b
}
aT=5
*_u8(a,uint32(l0)+18)=uint8(aT)
b:aU=0
*_u8(a,uint32(l0)+17)=uint8(aU)
d:aV= *_i32(a,uint32(l0)+44)
if aV!=0{goto v
}
w:F=0
*_i64(a,uint32(l0)+80)=F
a3=0
*_u8(a,uint32(l0)+20)=uint8(a3)
*_i64(a,uint32(l0)+88)=F
a4=m.G0
m.G0=a4+32
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:d=16
n=0
x:N= *_i32(a,uint32(l0)+100)
O= *_i32(a,uint32(N+d))
Fn22962(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
o=n+1
Q= *_i32(a,uint32(l0)+104)
if o<Q{d=d+48
n=o
goto x
}
goto k
l:p=24563448
if f==p{q=p
goto m
}
goto c
n:V= *(*int32)(unsafe.Add(a,_consts[63]))
if V!=0{goto y
}
z:ad= *(*int32)(unsafe.Add(a,_consts[64]))
m.T0[ad].(func(*base.Module,int32))(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto o
y:W= *(*int32)(unsafe.Add(a,_consts[65]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=ac-1
goto z
p:af=int32(*_u8(a,uint32(l0)+17))
if af!=6{goto A
}
ag=int32(*_u8(a,uint32(c)+44))
if ag==0{goto B
}
ah=int32(*_u8(a,uint32(c)+43))
if ah==0{goto C
}
s=c
D:h=0
*_i32(a,uint32(c)+104)=h
*_u8(a,uint32(c)+44)=uint8(h)
*_u8(a,uint32(c)+47)=uint8(h)
b=s
g:an=int32(*_i16(a,uint32(b)+40))
if 0<=an{goto E
}
F:aB=0
*_u8(a,uint32(l0)+17)=uint8(aB)
goto d
A:b=c
goto g
B:b=c
goto g
C:r= *_i32(a,uint32(c)+4)
ai= *_i32(a,uint32(r))
aj= *_i32(a,uint32(ai)+56)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32,int32)int32)(m,r,0,1,9)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+232)
s=am
goto D
E:ao=int32(*_u8(a,uint32(b)+44))
if ao!=0{goto G
}
H:au=int32(*_u8(a,uint32(b)+43))
if au==0{goto I
}
J:aA=65535
*_u16(a,uint32(b)+40)=uint16(aA)
goto F
G:ap=int32(*_u8(a,uint32(b)+43))
if ap==0{goto K
}
L:i=0
*_i32(a,uint32(b)+104)=i
*_u8(a,uint32(b)+44)=uint8(i)
*_u8(a,uint32(b)+47)=uint8(i)
goto H
K:t= *_i32(a,uint32(b)+4)
aq= *_i32(a,uint32(t))
ar= *_i32(a,uint32(aq)+56)
as=m.T0[ar].(func(*base.Module,int32,int32,int32,int32)int32)(m,t,0,1,9)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto L
I:u= *_i32(a,uint32(b)+4)
av=int32(*_i16(a,uint32(b)+40))
aw= *_i32(a,uint32(u))
ax= *_i32(a,uint32(aw)+56)
ay=m.T0[ax].(func(*base.Module,int32,int32,int32,int32)int32)(m,u,av+3,1,5)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto J
q:aK=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(aK)
goto b
r:aM= *_i32(a,uint32(z)+32)
aN=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,y,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
A=base.B2i32(aN==0)
goto s
t:aQ=0
*_u8(a,uint32(l0)+18)=uint8(aQ)
goto u
v:aW=int32(*_u8(a,uint32(l0)+12))
if aW==0{goto M
}
a1= *_i32(a,uint32(l0)+68)
a2= *_i32(a,uint32(a1))
E=base.B2i32(a2==0)
N: *_i32(a,uint32(l0)+220)=15574
*_i32(a,uint32(l0)+44)=0
*_u8(a,uint32(l0)+17)=uint8(E)
goto w
M:aX= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=aX+1
B= *_i32(a,uint32(l0)+96)
if B!=0{goto O
}
h:D=0
aY= *_i32(a,uint32(l0)+228)
Fn23113(m,aY,D)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=0
*_u8(a,uint32(l0)+19)=uint8(a0)
E=D
goto N
O:k=B
P: *_i32(a,uint32(k)+20)=1
C= *_i32(a,uint32(k)+48)
if C!=0{k=C
goto P
}
goto h
goto h
}
func Fn23185(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var w,R,S,T,b,l,n,x,U,y,z,V,h,W,A,X int32
var o,p,i,Y,Z,B,aa,C,j,D,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,an,ao,E,q,F,ap,aq,ar,as,at int32
var G,r,k,s,t,au,av,u,H,e,aw,I,J,K,f,L int32
var N,c int32
var ax,d,ay,az,v,g,aA,aB,aC,aD,aE,O,P,aF,Q int64
_,_,_,_=af,ah,aq,as
w=0
R=m.G0
S=m.G4
if R-S<65536{goto f
}
T=m.G0
b=T-32
m.G0=b
l= *_i32(a,uint32(l0)+8)
if l<=0{goto d
}
if l3+base.I64_extend_i32_s(l2)<=base.I64_extend_i32_u(l){goto d
}
ax= *_i64(a,uint32(l0)+24)
d=0
*_i64(a,uint32(l0)+24)=d
ay= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+32)=d
az= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l0)+40)=d
n= *_i32(a,uint32(l0)+52)
x= *_i32(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=d
U= *_i32(a,uint32(l0)+60)
y= *_i32(a,uint32(l0)+56)
*_i64(a,uint32(l0)+56)=d
z= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(l0))
*_i64(a,uint32(l0))=d
h= *_i32(a,uint32(l0)+12)
*_i64(a,uint32(l0)+8)=d
v= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=d
*_i64(a,uint32(b)+8)=ax
*_i64(a,uint32(b)+16)=ay
*_i64(a,uint32(b)+24)=az
W= *_i32(a,uint32(n)+24)
A=m.T0[W].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,n,y,l0,x&17334143,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if A!=0{E=A
goto e
}
if h!=0{goto g
}
h:al= *_i32(a,uint32(l0))
am= *_i32(a,uint32(al)+12)
an=m.T0[am].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,l1,l2,l3)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=an
b:m.G0=b+32
return c
f:base.Wasm_trap_unreachable()
for{}
d:if 0<l3{goto i
}
if l3!=0{goto c
}
G= *_i32(a,uint32(l0)+12)
if G==0{goto c
}
if l2!=0{goto j
}
k:c=w
goto b
e:q=l0+24
F= *_i32(a,uint32(l0))
if F!=0{goto l
}
m: *_i64(a,uint32(l0)+16)=v
*_i32(a,uint32(l0)+12)=h
*_i32(a,uint32(l0)+8)=l
*_i32(a,uint32(l0)+4)=z
*_i32(a,uint32(l0))=V
aA= *_i64(a,uint32(b)+8)
*_i64(a,uint32(q))=aA
aB= *_i64(a,uint32(b)+16)
*_i64(a,uint32(q)+8)=aB
aC= *_i64(a,uint32(b)+24)
*_i64(a,uint32(q)+16)=aC
*_i32(a,uint32(l0)+60)=U
*_i32(a,uint32(l0)+56)=y
*_i32(a,uint32(l0)+52)=n
*_i32(a,uint32(l0)+48)=x
c=E
goto b
a:return 0
g:o=z
g=0
p=h
n:if v<g+base.I64_extend_i32_s(o){goto o
}
i=o
p:Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+12)
B=m.T0[Z].(func(*base.Module,int32,int32,int32,int64)int32)(m,l0,p+4,i,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if B!=0{E=B
goto e
}
C= *_i32(a,uint32(p))
if C!=0{o=i
g=g+base.I64_extend_i32_s(i)
p=C
goto n
}
j=h
q:D= *_i32(a,uint32(j))
ab= *(*int32)(unsafe.Add(a,_consts[63]))
if ab!=0{goto r
}
s:aj= *(*int32)(unsafe.Add(a,_consts[64]))
m.T0[aj].(func(*base.Module,int32))(m,j)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if D!=0{j=D
goto q
}
goto h
o:i=base.I32_wrap_i64(v-g)
goto p
r:ac= *(*int32)(unsafe.Add(a,_consts[65]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=28166848
ag= *(*int32)(unsafe.Add(a,_consts[66]))
*(*int32)(unsafe.Add(a,_consts[66]))=ag-ad
ah=28166884
ai= *(*int32)(unsafe.Add(a,_consts[67]))
*(*int32)(unsafe.Add(a,_consts[67]))=ai-1
goto s
l:ap= *_i32(a,uint32(F)+4)
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto m
c:if l2<=0{goto t
}
aE= *_i64(a,uint32(l0)+16)
r=l1
k=l2
O=aE
u:s= *_i32(a,uint32(l0)+24)
t= *_i32(a,uint32(l0)+4)
P=base.I64_rem_s(O,base.I64_extend_i32_s(t))
if P!=0{goto v
}
au=Fn22857(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
u=3082
H=t+4
if H<=0{c=u
goto b
}
if au!=0{c=u
goto b
}
e=Fn22859(m,base.I64_extend_i32_u(H))
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if e==0{c=u
goto b
}
*_i32(a,uint32(e))=0
if s!=0{goto w
}
*_i32(a,uint32(l0)+12)=e
x: *_i32(a,uint32(l0)+24)=e
I=e
y:J=base.I32_wrap_i64(P)
K=t-J
if k<K{goto z
}
f=K
A:if f!=0{goto B
}
C:aF= *_i64(a,uint32(l0)+16)
Q=aF+base.I64_extend_i32_s(f)
*_i64(a,uint32(l0)+16)=Q
L=0
N=k-f
if L<N{r=r+f
k=N
O=Q
goto u
}
c=L
goto b
i:aD= *_i64(a,uint32(l0)+16)
if l3==aD{goto c
}
as=Fn23186(m,l0,l3)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto c
j:base.MemoryCopy(m,G+4,l1,l2)
goto k
t:c=w
goto b
v:I=s
goto y
w: *_i32(a,uint32(s))=e
goto x
z:f=k
goto A
B:base.MemoryCopy(m,I+J+4,r,f)
goto C
}
func Fn23263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,aG,e,b,aH,K,L,aI,aJ,aK,f,r,N,aL,aM,O int32
var P,s,t,Q,R,S,T,aN,aO,aP,aQ,aR,g,aS,aT,aU int32
var h,aV,aW,aX,aY,aZ,a0,a1,a2,a3,U,V,j,a4,u,W int32
var X,a5,i,Y,Z,k,a6,v,w,x,aa,a7,a8,ab,l,y int32
var ac,a9,ba,ad,ae,z,af,ag,ah,A,ai,bb,bc,aj,ak,al int32
var am,an,ao,ap,n,bd,be,B,C,D,aq,bf,bg,ar,as,E int32
var at,au,d,bh,av,aw,F,G,ax,ay,o,bi,p,bj,az,q int32
var bk,aA,bl,aB,bm,bn,aC,bo,c int32
var aD,aE,H,aF,I int64
_,_=aT,a2
J=0
aD=0
aG=m.G0
e=aG-16
m.G0=e
b= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aH|64
if l2==J{c=J
goto b
}
K= *_i32(a,uint32(l0)+8)
L=1
aI= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aI+L
aJ=int32(*_u8(a,uint32(b)+87))
if aJ!=0{goto s
}
f= *_i32(a,uint32(l2)+12)
if f==0{goto d
}
r= *_i32(a,uint32(l2)+16)
if r!=0{goto t
}
V= *_i32(a,uint32(l2)+4)
if V==0{goto d
}
j=V
u:a4= *_i32(a,uint32(b)+16)
u= *_i32(a,uint32(a4+K<<4))
W=0
X= *_i32(a,uint32(b)+20)
if W<X{goto v
}
w:d=0
x:if d==0{goto y
}
av=int32(*_u8(a,uint32(f)))
if 9<uint32((av-48)&255){goto j
}
aw=av
F=f+1
aF=aD
z:I=aF*10+base.I64_extend_i32_u(aw)&255-48
if 4294967296<uint64(I){goto j
}
G=int32(*_u8(a,uint32(F)))
if 246<=uint32((G-58)&255){aw=G
F=F+1
aF=I
goto z
}
ax=base.I32_wrap_i64(I)
ay=G&255
if ay!=0{goto A
}
o=ax
B: *_i32(a,uint32(d)+44)=o
if ay!=0{goto e
}
if uint32(o)<2{goto e
}
bi= *_i32(a,uint32(l0)+24)
if uint32(bi)<uint32(ax){goto e
}
p=0
bj= *_i32(a,uint32(d)+12)
az= *_i32(a,uint32(bj)+8)
if az==p{c=p
goto b
}
q=az
C:if q!=d{goto D
}
k:aA= *_i32(a,uint32(q)+20)
if aA!=0{q=aA
goto C
}
c=p
b:m.G0=e+16
return c
s:Fn23310(m,l0,l2,0)
a=m.M
aK=m.ExcPending
if aK==0{c=L
goto b
}
a:return 0
d:aC=0
Fn23310(m,l0,l2,aC)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
c=aC
goto b
t:N=int32(*_u8(a,uint32(r)))
if N&223!=67{goto l
}
aL=int32(*_u8(a,uint32(r)+1))
if aL&223!=82{goto l
}
aM=int32(*_u8(a,uint32(b)+180))
*_u8(a,uint32(b)+180)=uint8(K)
O=int32(*_u8(a,uint32(f)))
if 9<uint32((O-48)&255){goto m
}
P=O
s=f+1
aE=aD
E:H=aE*10+base.I64_extend_i32_u(P)&255-48
if 4294967296<uint64(H){goto m
}
t=int32(*_u8(a,uint32(s)))
if 246<=uint32((t-58)&255){P=t
s=s+1
aE=H
goto E
}
Q=base.I32_wrap_i64(H)
R=t&255
if R!=0{goto F
}
S=Q
G: *_i32(a,uint32(b)+176)=S
if R!=0{goto n
}
T= *_i32(a,uint32(l0)+24)
if uint32(Q)<=uint32(T){goto f
}
if T==0{goto f
}
aN=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if aN!=0{goto o
}
f:aQ=int32(*_u8(a,uint32(b)+182))
aR=aQ&254
*_u8(a,uint32(b)+182)=uint8(aR)
*_i32(a,uint32(b)+184)=l2
g=0
*_i32(a,uint32(e)+12)=g
aS= *_i32(a,uint32(l2)+16)
aT=Fn23073(m,b,aS,-1,g,g,e+12,g)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_u8(a,uint32(b)+180)=uint8(aM)
h= *_i32(a,uint32(b)+64)
if h==0{goto c
}
aV=int32(*_u8(a,uint32(b)+182))
if aV&1!=0{goto c
}
aW= *_i32(a,uint32(l0)+12)
if aW<h{goto H
}
I:switch h-7{case 0:goto J
default:case 2:goto c
}
if h&255==6{goto c
}
aY=Fn22924(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn23310(m,l0,l2,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c: *_i32(a,uint32(b)+184)=27913296
a1= *_i32(a,uint32(e)+12)
a2=Fn22907(m,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=g
goto b
l:U= *_i32(a,uint32(l2)+4)
if U==0{goto d
}
if N!=0{goto d
}
j=U
goto u
o:Fn23310(m,l0,l2,8965911)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto f
n:aO=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if aO==0{goto f
}
goto o
m: *_i32(a,uint32(b)+176)=0
goto n
F:S=0
goto G
H: *_i32(a,uint32(l0)+12)=h
goto I
J:Fn23003(m,b)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto c
p:c=0
goto b
v:a5= *_i32(a,uint32(b)+16)
i=W
K:Y=base.B2i32(uint32(i)<2)
Z=a5+(i^Y)<<4
k= *_i32(a,uint32(Z)+12)
if u==0{goto g
}
a6= *_i32(a,uint32(Z))
v=a6
w=u
L:x=int32(*_u8(a,uint32(v)))
aa=int32(*_u8(a,uint32(w)))
if x==aa{goto M
}
a7=int32(*_u8(a,uint32(x)+uint32(_consts[69])))
a8=int32(*_u8(a,uint32(aa)+uint32(_consts[69])))
if a7!=a8{goto N
}
O:ab=1
v=v+ab
w=w+ab
goto L
h:au=i+1
if au!=X{i=au
goto K
}
goto w
g:ad=int32(*_u8(a,uint32(j)))
if ad==0{goto P
}
ae=ad
z=j+1
af=0
Q:ag=(af+ae&223)* -1640531535
ah=int32(*_u8(a,uint32(z)))
if ah!=0{ae=ah
z=z+1
af=ag
goto Q
}
A=ag
R:ai= *_i32(a,uint32(k)+36)
if ai!=0{goto S
}
ak=k+28
al=k+32
T:am=28167332
an= *_i32(a,uint32(ak))
if an==0{E=am
goto i
}
ao=al
ap=an
U:n= *_i32(a,uint32(ao))
bd= *_i32(a,uint32(n)+16)
if A!=bd{goto q
}
be= *_i32(a,uint32(n)+12)
B=be
C=j
V:D=int32(*_u8(a,uint32(B)))
aq=int32(*_u8(a,uint32(C)))
if D==aq{goto W
}
bf=int32(*_u8(a,uint32(D)+uint32(_consts[69])))
bg=int32(*_u8(a,uint32(aq)+uint32(_consts[69])))
if bf!=bg{goto q
}
X:ar=1
B=B+ar
C=C+ar
goto V
N:if Y!=i{goto h
}
l=0
Y:y=int32(*_u8(a,uint32(l)+uint32(_consts[70])))
ac=int32(*_u8(a,uint32(l+u)))
if y==ac{goto Z
}
a9=int32(*_u8(a,uint32(y)+uint32(_consts[69])))
ba=int32(*_u8(a,uint32(ac)+uint32(_consts[69])))
if a9!=ba{goto h
}
aa:l=l+1
goto Y
M:if x!=0{goto O
}
goto g
Z:if y!=0{goto aa
}
goto g
P:A=0
goto R
S:bb= *_i32(a,uint32(k)+24)
bc=base.I32_rem_u_s(A,bb)
aj=ai+bc<<3
ak=aj
al=aj+4
goto T
i:at= *_i32(a,uint32(E)+8)
if at!=0{d=at
goto x
}
goto h
ab:E=am
goto i
q:as=ap-1
if as!=0{ao=n
ap=as
goto U
}
goto ab
W:if D!=0{goto X
}
E=n
goto i
y:Fn23310(m,l0,l2,8428717)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto p
r:Fn23310(m,l0,l2,8965911)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto p
e:aB=0
bm=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if bm==aB{c=aB
goto b
}
goto r
j: *_i32(a,uint32(d)+44)=0
goto e
A:o=0
goto B
ac:bl=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if bl!=0{goto r
}
c=p
goto b
D:bk= *_i32(a,uint32(q)+44)
if bk==o{goto ac
}
goto k
goto k
}
func Fn23519(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,b,v,j,d,k,w,H,e,I,J,K,L,h,l,f int32
var p,i,N,O,P,Q,R,S,T,q,x,y,z,U,V,r int32
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var s,n,am,o,an,ao,ap,aq,ar,A,c,B,C,t,D,g int32
var as,u,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,E,aV int32
var F int64
_,_,_,_,_,_,_,_=R,ac,ah,aq,az,aG,aN,aT
G=m.G0
b=G-80
m.G0=b
v=int32(*_u16(a,uint32(l0)+27))
if v&32!=0{goto d
}
j= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+8)
k=l1
i:w= *_i32(a,uint32(k)+44)
if w!=0{k=w
goto i
}
H= *_i32(a,uint32(k)+24)
e= *_i32(a,uint32(k)+20)
I=v|32
*_u16(a,uint32(l0)+27)=uint16(I)
F= *_i64(a,uint32(j)+32)
J= *_i32(a,uint32(e))
Fn23607(m,d,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(e))
if L<=0{goto d
}
h=e+17
l=1
f=0
j:p= *_i32(a,uint32(h-9))
i= *_i32(a,uint32(h-5))
if i==0{goto f
}
N=int32(*_u8(a,uint32(h)))
if N&3!=0{goto f
}
O= *_i32(a,uint32(d))
P=int32(*_u8(a,uint32(O)+87))
if P!=0{goto b
}
Q= *_i32(a,uint32(d)+116)
R=Fn22992(m,Q+f,i,-1,-1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:A= *_i32(a,uint32(e))
if l<A{h=h+16
l=l+1
f=f+40
goto j
}
c= *_i32(a,uint32(l0)+8)
B=0
*_i32(a,uint32(b)+56)=B
*_i32(a,uint32(b)+44)=l0
*_i32(a,uint32(b)+48)=H
if A<=B{goto d
}
C=0
t=e+8
D=C
g=C
k:as= *_i32(a,uint32(t))
u=0
*_i32(a,uint32(b)+40)=u
*_i32(a,uint32(b)+36)=u
*_i32(a,uint32(b)+32)=u
at=Fn23698(m,b+44,as,b+40,b+36,b+32)
a=m.M
au= *_i32(a,uint32(c))
av=int32(*_u8(a,uint32(au)+87))
if av!=0{goto c
}
aw= *_i32(a,uint32(c)+116)
ax=int32(*_u16(a,uint32(c)+146))
ay= *_i32(a,uint32(b)+40)
az=Fn22992(m,aw+ax*80+g,ay,-1,-1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(c))
aC=int32(*_u8(a,uint32(aB)+87))
if aC!=0{goto c
}
aD= *_i32(a,uint32(c)+116)
aE=int32(*_u16(a,uint32(c)+146))
aF= *_i32(a,uint32(b)+36)
aG=Fn22992(m,aD+aE*120+g,aF,-1,-1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(c))
aJ=int32(*_u8(a,uint32(aI)+87))
if aJ!=0{goto c
}
aK= *_i32(a,uint32(c)+116)
aL=int32(*_u16(a,uint32(c)+146))
aM= *_i32(a,uint32(b)+32)
aN=Fn22992(m,aK+aL*160+g,aM,-1,-1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(c))
aQ=int32(*_u8(a,uint32(aP)+87))
if aQ!=0{goto c
}
aR= *_i32(a,uint32(c)+116)
aS=int32(*_u16(a,uint32(c)+146))
aT=Fn22992(m,aR+aS*40+g,at,-1,-1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c:E=D+1
aV= *_i32(a,uint32(e))
if E<aV{t=t+16
D=E
g=g+40
goto k
}
d:m.G0=b+80
return
a:return
f:if F&68==0{goto g
}
T=int32(*_u8(a,uint32(p)))
if T!=168{goto g
}
q= *_i32(a,uint32(p)+44)
x=int32(*_i16(a,uint32(p)+32))
if 0<=x{z=x
goto h
}
y=int32(*_i16(a,uint32(q)+32))
if 0<=y{z=y
goto h
}
r=9016641
l:if F&4!=0{goto m
}
ae= *_i32(a,uint32(d))
af=int32(*_u8(a,uint32(ae)+87))
if af!=0{goto b
}
ag= *_i32(a,uint32(d)+116)
ah=Fn22992(m,ag+f,r,-1,-1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
g:if i==0{goto n
}
al=Fn37997(m,i)
a=m.M
s=al+1
n=Fn22872(m,j,base.I64_extend_i32_u(s))
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if n==0{goto o
}
if s==0{o=n
goto e
}
base.MemoryCopy(m,n,i,s)
o=n
e:an= *_i32(a,uint32(d))
ao=int32(*_u8(a,uint32(an)+87))
if ao!=0{goto b
}
ap= *_i32(a,uint32(d)+116)
aq=Fn22992(m,ap+f,o,-1,15567)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
h:U= *_i32(a,uint32(q)+4)
V= *_i32(a,uint32(U+z*12))
r=V
goto l
m:W= *_i32(a,uint32(q))
*_i32(a,uint32(b)+20)=r
*_i32(a,uint32(b)+16)=W
X=Fn23042(m,j,8610122,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(d))
aa=int32(*_u8(a,uint32(Z)+87))
if aa!=0{goto b
}
ab= *_i32(a,uint32(d)+116)
ac=Fn22992(m,ab+f,X,-1,15567)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
n: *_i32(a,uint32(b))=l
aj=Fn23042(m,j,9091747,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
o=aj
goto e
o:o=0
goto e
}
func Fn25486(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,aq,y,z,A,ar,B,as,C,i,at,au,D,E,F,av int32
var b,aw,G,ax,ay,az,e,aA,aB,aC,aD,aE,H,aF,aG,aH int32
var aI,I,aJ,aK,aL,J,f,aM,l,n,aN,aO,aP,aQ,K,aR int32
var g,aS,aT,aU,aV,L,aW,aX,aY,h,N,O,aZ,P,o,a0 int32
var c,Q,R,S,T,p,q,d,r,U,s,V,t,W,X,j int32
var Y,a1,Z,aa,u,ab,ac,ad,ae,a2,af,ag,ah,a3,a4,a5 int32
var k int32
var ai,a6,aj,v,ak,al,a7,am,a8,an,w,ao,ap,a9,ba int64
x= -501
ai=base.I64_extend_i32_s(l1)
aq= *_i32(a,uint32(l0)+24)
if aq==0{goto f
}
y= *_i32(a,uint32(l0)+4)
a6= *_i64(a,uint32(l0)+16)
aj=a6^ai
v=33
ak=(int64(uint64(aj)>>(uint(v)%64))^aj)* -49064778989728563
al=(int64(uint64(ak)>>(uint(v)%64))^ak)* -4265267296055464877
z= *_i32(a,uint32(l0)+28)
A=base.I32_wrap_i64(int64(uint64(int64(uint64(al)>>(uint(v)%64))^al)>>(uint(base.I64_extend_i32_u(64-z))%64)))
ar= *_i32(a,uint32(y+A<<2))
if ar==0{goto f
}
B= -1
as= *_i32(a,uint32(l0))
C=1
i=A
j:a7= *_i64(a,uint32(as+i<<3))
if ai==a7{goto k
}
D=1
E=C+D
F=(i+D)&int32(int64(B<<(uint(z)%32))^int64(B))
av= *_i32(a,uint32(y+F<<2))
if uint32(E)<=uint32(av){C=E
i=F
goto j
}
f:b=0
l:if b==0{k=x
goto c
}
aw=int32(*_u8(a,uint32(b)+92))
if aw&2!=0{k=x
goto c
}
G= *_i32(a,uint32(l0)+1256)
if G!=0{goto m
}
n:e= *_i32(a,uint32(b)+48)
if e==0{goto d
}
*_i32(a,uint32(b)+48)=0
aA=int32(*_u8(a,uint32(b)+92))
aB=aA&243
*_u8(a,uint32(b)+92)=uint8(aB)
aC=int32(*_u8(a,uint32(b)+94))
switch aC{case 0:goto g
case 1:goto o
default:}
Fn37790(m,9426600,9125777,911,8874198)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:return k
k:at= *_i32(a,uint32(l0)+8)
au= *_i32(a,uint32(at+i<<2))
b=au
goto l
m:ax= *_i32(a,uint32(l0)+1352)
ay=m.T0[G].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{k= -902
goto c
}
goto n
a:return 0
b:aS=g|2
*_u8(a,uint32(b)+92)=uint8(aS)
aT=int32(*_u8(a,uint32(b)+94))
switch aT{case 0:goto h
case 1:goto p
default:}
Fn37790(m,9426600,9125777,911,8874198)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:aR= *_i32(a,uint32(l0)+1444)
*_i32(a,uint32(l0)+1444)=aR-1
g=K
goto b
q:Fn37790(m,9214071,9125777,915,8874198)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:if l1!=0{goto r
}
l=int32(*_u8(a,uint32(b)+92))
if l&1!=0{K=l
goto i
}
n=l
s:aN= *_i32(a,uint32(l0)+1436)
*_i32(a,uint32(l0)+1436)=aN-1
aO= *_i32(a,uint32(b))
if aO!=3{g=n
goto b
}
aP= *_i32(a,uint32(l0)+1440)
*_i32(a,uint32(l0)+1440)=aP-1
g=n
goto b
g:aH=int32(*_u8(a,uint32(e)+92))
if aH!=0{goto d
}
aI= *_i32(a,uint32(l0)+328)
if e==aI{goto d
}
I=l0+1332
Fn25462(m,e,I)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn25566(m,I,e)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto d
o:aE=int32(*_u8(a,uint32(b)+96))
H=aE&127
if 8<=uint32(H){goto q
}
Fn25467(m,l0+H<<5+72,b+4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=0
*_u8(a,uint32(b)+94)=uint8(aG)
goto g
r:aL=int32(*_u8(a,uint32(l0)+1623))
J=base.B2i32(aL==0)^l1
f=int32(*_u8(a,uint32(b)+92))
if f&1!=0{goto t
}
if J&1!=0{n=f
goto s
}
aM= *_i32(a,uint32(l0)+1432)
*_i32(a,uint32(l0)+1432)=aM-1
g=f
goto b
t:if J&1==0{g=f
goto b
}
K=f
goto i
u:k=0
goto c
v:Fn37790(m,9214071,9125777,915,8874198)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:am=int64(*_i32(a,uint32(b)+56))
aY= *_i32(a,uint32(l0)+24)
if aY==0{goto e
}
h= *_i32(a,uint32(l0)+4)
a8= *_i64(a,uint32(l0)+16)
an=a8^am
w=33
ao=(int64(uint64(an)>>(uint(w)%64))^an)* -49064778989728563
ap=(int64(uint64(ao)>>(uint(w)%64))^ao)* -4265267296055464877
N= *_i32(a,uint32(l0)+28)
O=base.I32_wrap_i64(int64(uint64(int64(uint64(ap)>>(uint(w)%64))^ap)>>(uint(base.I64_extend_i32_u(64-N))%64)))
aZ= *_i32(a,uint32(h+O<<2))
if aZ==0{goto e
}
P= -1
o=int32(int64(P<<(uint(N)%32))^int64(P))
a0= *_i32(a,uint32(l0))
c=O
Q=1
w:a9= *_i64(a,uint32(a0+c<<3))
if am==a9{goto x
}
af=1
ag=Q+af
ah=(c+af)&o
a3= *_i32(a,uint32(h+ah<<2))
if uint32(ag)<=uint32(a3){c=ah
Q=ag
goto w
}
e:Fn25566(m,l0+1332,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto u
p:aV=int32(*_u8(a,uint32(b)+96))
L=aV&127
if 8<=uint32(L){goto v
}
Fn25467(m,l0+L<<5+72,b+4)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=0
*_u8(a,uint32(b)+94)=uint8(aX)
goto h
x:R=(c+1)&o
S=2
T= *_i32(a,uint32(h+R<<(uint(S)%32)))
if uint32(S)<=uint32(T){goto y
}
ad=c
ae=h
z: *_i32(a,uint32(ae+ad<<2))=0
a2= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=a2-1
goto e
y:q=c
r=R
s=h
t=T
p=q
d=r
U=s
V=t
A:W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(l0)+8)
j=2
Y=p<<(uint(j)%32)
a1= *_i32(a,uint32(X+d<<(uint(j)%32)))
*_i32(a,uint32(X+Y))=a1
Z=1
*_i32(a,uint32(U+Y))=V-Z
aa=3
ba= *_i64(a,uint32(W+d<<(uint(aa)%32)))
*_i64(a,uint32(W+p<<(uint(aa)%32)))=ba
u= *_i32(a,uint32(l0)+4)
ab=(d+Z)&o
ac= *_i32(a,uint32(u+ab<<(uint(j)%32)))
if uint32(j)<=uint32(ac){q=d
r=ab
s=u
t=ac
p=q
d=r
U=s
V=t
goto A
}
ad=d
ae=u
goto z
}
func Fn26162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,t,b,U,V,u,v,g,W,w,h,x,X,c,i,d int32
var j,Y,k,y,z,Z,aa,ab,aE,A,aF,ac,ad,B,ae,af int32
var l,e,n,ag,C,o,D,ah,p,E,F,ai,aj,aG,G,aH int32
var ak,al,H,am,an,ao,q,I,J,aI,K,aJ,ap,aq,L,ar int32
var as,at,au,av,N,r,O,aw,s,P,Q,R,ax,ay,az,aK int32
var S,aL,aA,aB,T,aC,aD int32
f=0
t=base.I32_div_s(l3,int32(2))
b=base.I32_div_u_s(t+l1<<14,l3)
if l3<l1{U=t
}else{U=f-t
}
V=base.I32_div_s((l1-l3)<<13+U,l3)
u=V+128
v=u
g=f
for{if base.B2i32(49151<v)==0{v=v+b
g=g+1
continue
}
break
break
}
W=l3-1
w=b*W+V+128
h=W
for{if base.B2i32(w>>14+4<l1)==0{w=w-b
h=h-1
continue
}
break
break
}
if l1<=l3{c=24780560
}else{x=l3<<4
if l1*13<=x{c=24781600
}else{if l1*11<=x{c=24782624
}else{if x<l1*9{X=24784672
}else{X=24783648
}
c=X
}
}
}
if g<=h{i=l2
d=u
j=f
for{if base.B2i32(uint32(g)<=uint32(j))==0{Y=0
k= -3
y=Y
z=Y
for{if base.B2i32(k==5)==0{Z=k+d>>14
aa=0
if aa<Z{ab=Z
}else{ab=aa
}
aE=int32(*_u8(a,uint32(l0+ab)))
A=1
aF=int32(*_i16(a,uint32(c+int32(uint32(d)>>4)&1008+y<<(uint(A)%32))))
k=k+A
y=y+A
z=aE*aF+z
continue
}
break
break
}
ac=(z- -64)>>7
ad=0
if ad<ac{B=ac
}else{B=ad
}
if 255<=B{ae=255
}else{ae=B
}
*_u8(a,uint32(i))=uint8(ae)
af=1
i=i+af
d=d+b
j=j+af
continue
}
break
break
}
l=i
e=d
n=j
for{if h<n{break
}
ao=0
q= -3
I=ao
J=ao
for{if base.B2i32(q==5)==0{aI=int32(*_u8(a,uint32(q+(l0+e>>14))))
K=1
aJ=int32(*_i16(a,uint32(c+int32(uint32(e)>>4)&1008+I<<(uint(K)%32))))
q=q+K
I=I+K
J=aI*aJ+J
continue
}
break
break
}
ap=(J- -64)>>7
aq=0
if aq<ap{L=ap
}else{L=aq
}
if 255<=L{ar=255
}else{ar=L
}
*_u8(a,uint32(l))=uint8(ar)
as=1
l=l+as
e=e+b
n=n+as
continue
break
}
ag=l1-1
C=l
o=e
D=n
for{if l3<=D{break
}
ah=0
p= -3
E=ah
F=ah
for{if base.B2i32(p==5)==0{ai=p+o>>14
if ai<ag{aj=ai
}else{aj=ag
}
aG=int32(*_u8(a,uint32(l0+aj)))
G=1
aH=int32(*_i16(a,uint32(c+int32(uint32(o)>>4)&1008+E<<(uint(G)%32))))
p=p+G
E=E+G
F=aG*aH+F
continue
}
break
break
}
ak=(F- -64)>>7
al=0
if al<ak{H=ak
}else{H=al
}
if 255<=H{am=255
}else{am=H
}
*_u8(a,uint32(C))=uint8(am)
an=1
C=C+an
o=o+b
D=D+an
continue
break
}
}else{at=0
if at<l3{au=l3
}else{au=at
}
av=l1-1
N=l2
r=u
O=f
for{if O==au{break
}
aw=0
s= -3
P=aw
Q=aw
for{if base.B2i32(s==5)==0{R=s+r>>14
if R<av{ax=R
}else{ax=av
}
ay=0
if ay<=R{az=ax
}else{az=ay
}
aK=int32(*_u8(a,uint32(l0+az)))
S=1
aL=int32(*_i16(a,uint32(c+int32(uint32(r)>>4)&1008+P<<(uint(S)%32))))
s=s+S
P=P+S
Q=aK*aL+Q
continue
}
break
break
}
aA=(Q- -64)>>7
aB=0
if aB<aA{T=aA
}else{T=aB
}
if 255<=T{aC=255
}else{aC=T
}
*_u8(a,uint32(N))=uint8(aC)
aD=1
N=N+aD
r=r+b
O=O+aD
continue
break
}
}
return
}
func Fn29658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var Q,aX,c,aY,aZ,R,S,T,U,n,v,w,i,x,a0,a1 int32
var a2,a3,g,a4,V,a5,W,X,Y,Z,aa,o,p,ab,ac,a6 int32
var h,ad,j,a7,a8,a9,ba,ae,y,af,k,l,bb,bc,bd,be int32
var z,bf,bg,bh,ag,bi,bj,A,ah,bk,bl,bm,bn,B,e,q int32
var ai,bo,bp,aj,C,ak,al,am,bq,br,bs,an,D,ao,ap,aq int32
var bt,E,F,ar,bu,bv,bw,bx,G,by,bz,bA,bB,H,bC,b int32
var as,I,at,au,av,bD,aw,r,ax,ay,az,J,aA,aB,aC,aD int32
var d,bE,f,bF,aE,bG,bH,aF,bI,bJ,bK,aG,bL,bM,s,bN int32
var aH,aI,aJ,aK,aL,aM,K,aN,aO,t,aP,L,aQ,aR,u,bO int32
var N,aS,aT,bP int32
var bQ,bR,aU,O,aV,P,aW,bS int64
Q=0
aX=m.G0
c=aX-192
m.G0=c
aY= *_i32(a,uint32(l0)+4)
aZ= *_i32(a,uint32(l0))
R=3
S=int32(*_u8(a,uint32(l5)))
if uint32(S)<=uint32(R){goto d
}
T=S
e:U=int32(1)<<(uint(T)%32)
n=0
if n<l7{goto f
}
v=n
g:w=v
i=Q
x=Q
h:if w!=0{goto i
}
o= *_i32(a,uint32(l6))
p=int32(*_i8(a,uint32(l5)+16))
ab=0
if 7<uint32((p-1)&255){h=ab
goto a
}
ac= *_i32(a,uint32(o+p<<2+216))
if ac== -1{h=ab
goto a
}
a6= *_i32(a,uint32(o+ac<<2+396))
h=a6
a:if 7<uint32((p-1)&255){goto b
}
ad= *_i32(a,uint32(o+p<<2+216))
if ad== -1{goto b
}
j=o+ad<<4+268
j: *_i32(a,uint32(l0)+uint32(_consts[71]))=j
a7= *_i32(a,uint32(j))
if a7!= -1{goto k
}
l:a9= *_i32(a,uint32(l0)+uint32(_consts[72]))
Fn26098(m,a9,5,8565222,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto m
}
n:if h+1228==0{goto c
}
ae=0
if ae<l7{goto o
}
y=ae
p:if 3<=y{goto q
}
af=y
r:k=0
l=l0+24
s:if k==af<<2{goto c
}
bb= *_i32(a,uint32(l0)+4048)
bc= *_i32(a,uint32(bb))
bd=int32(*_u8(a,uint32(bc)))
be= *_i32(a,uint32(k+(h+1268)))
z=base.B2i32(k!=0)<<2
bf= *_i32(a,uint32(h+1244+z))
bg= *_i32(a,uint32(z+(h+1252)))
bh= *_i32(a,uint32(z+(h+1260)))
ag=4
bi= *_i32(a,uint32(l-ag))
bj= *_i32(a,uint32(l))
Fn26793(m,l+24,bd,be,bf,bg,bh,l1+aZ,l2+aY,j,bi,bj)
a=m.M
k=k+ag
l=l+1336
goto s
d:T=R
goto e
f:v=l7
goto g
t:m.G0=c+192
return
i:a0= *_i32(a,uint32(l6)+8)
a1= *_i32(a,uint32(a0+i))
a2= *_i32(a,uint32(l6)+12)
a3= *_i32(a,uint32(a2+i))
g=l0+x
a4= *_i32(a,uint32(l6)+16)
V= *_i32(a,uint32(a4+i))
*_i32(a,uint32(g+44))=V
*_i32(a,uint32(g+40))=a3
*_i32(a,uint32(g+36))=a1
a5= *_i32(a,uint32(l6)+4)
W= *_i32(a,uint32(a5+i))
*_i32(a,uint32(g+32))=W
X= *_i32(a,uint32(g+24))
Y=0
Z=2
aa= *_i32(a,uint32(g+20))
*_i32(a,uint32(g+28))=W+V*((l1-base.B2i32(X!=Y)&l1&base.B2i32(U&131077!=n))<<(uint(Z)%32)>>(uint(X)%32))+(l2-base.B2i32(aa!=Y)&l2&base.B2i32(U&65539!=n))<<(uint(Z)%32)>>(uint(aa)%32)
w=w-1
i=i+4
x=x+1336
goto h
b:j=0
goto j
k:a8= *_i32(a,uint32(j)+4)
if a8!= -1{goto n
}
goto l
m:return
u:A=2
ah=l3<<(uint(A)%32)
bk= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(l0)+4)
bm= *_i32(a,uint32(l0)+4048)
bn= *_i32(a,uint32(bm))
B=int32(*_u8(a,uint32(bn)))
e=l0+24
q=0
v:if q==v{goto t
}
if l4!=0{goto w
}
br=int32(*_u8(a,uint32(B)+uint32(_consts[73])))
bs= *_i32(a,uint32(e))
an=bs+1
D=int32(uint32(br)>>(uint(an)%32))
ao=int32(base.Ui32(int32(64))>>(uint(an)%32))
if uint32(D)<uint32(ao){goto x
}
ap=ao
y:if uint32(D)<4{goto z
}
aq=ap
A:bt= *_i32(a,uint32(e-4))
E=int32(uint32(ah)>>(uint(bt)%32))
F=aq
B:ar=e-8
bu= *_i32(a,uint32(ar)+8)
bv= *_i32(a,uint32(ar)+4)
bw=int32(*_u8(a,uint32(bu+(B<<2+24791040+bv<<1))))
if base.B2i32(l4==0)&base.B2i32(uint32(bw)<3)==0{goto C
}
D:e=e+1336
q=q+1
goto v
c:goto u
o:y=l7
goto p
q:af=3
goto r
w:ai=4
bo=int32(*_u8(a,uint32(B)+uint32(_consts[74])))
bp= *_i32(a,uint32(e-ai))
aj=bp+1
C=int32(uint32(bo)>>(uint(aj)%32))
ak=int32(base.Ui32(int32(64))>>(uint(aj)%32))
if uint32(C)<uint32(ak){goto E
}
al=ak
F:if uint32(C)<4{goto G
}
am=al
H:bq= *_i32(a,uint32(e))
E=am
F=int32(uint32(ah)>>(uint(bq)%32))
goto B
E:al=C
goto F
G:am=ai
goto H
x:ap=D
goto y
z:aq=4
goto A
C:bx= *_i32(a,uint32(l5)+8)
*_i32(a,uint32(c)+16)=bx
G= *_i32(a,uint32(e-4))
by= *_i32(a,uint32(l0)+uint32(_consts[75]))
bz= *_i32(a,uint32(l0)+uint32(_consts[71]))
bA= *_i32(a,uint32(l0)+uint32(_consts[76]))
bB= *_i32(a,uint32(bA)+140)
H= *_i32(a,uint32(e))
bC= *_i32(a,uint32(l5+20))
*_i32(a,uint32(c)+12)=bC
b=c+20
as=0
I=e+24
*_i32(a,uint32(b)+160)=as
*_i32(a,uint32(b)+144)=int32(uint32(bB)>>3)&1
*_i32(a,uint32(b)+140)=by
*_i32(a,uint32(b)+132)=H
*_i32(a,uint32(b)+128)=G
*_i32(a,uint32(b)+104)=(bl+l2)<<(uint(A)%32)>>(uint(G)%32)
*_i32(a,uint32(b)+100)=(bk+l1)<<(uint(A)%32)>>(uint(H)%32)
*_i32(a,uint32(b)+96)=F
*_i32(a,uint32(b)+92)=E
*_i64(a,uint32(b))=0
at=4096
au=288
av=10
*_i32(a,uint32(b)+168)=at-int32(uint32(au)>>(uint(G)%32))<<(uint(av)%32)
*_i32(a,uint32(b)+164)=at-int32(uint32(au)>>(uint(H)%32))<<(uint(av)%32)
Fn29653(m,c+104,c+12,E,F,as)
a=m.M
*_i32(a,uint32(b)+136)=bz
bQ= *_i64(a,uint32(I))
*_i64(a,uint32(b)+108)=bQ
bR= *_i64(a,uint32(I)+8)
*_i64(a,uint32(b)+116)=bR
bD= *_i32(a,uint32(I)+16)
*_i32(a,uint32(b)+124)=bD
aU=0
*_i64(a,uint32(c)+88)=aU
*_i32(a,uint32(c)+84)=q
*_i32(a,uint32(c)+72)=0
*_i64(a,uint32(c)+64)=aU
aw=11
r= *_i32(a,uint32(l0)+uint32(_consts[75]))
if r<aw{goto I
}
ax=21-r
J: *_i32(a,uint32(c)+80)=ax
ay=10
if r<=ay{goto K
}
az=r
L: *_i32(a,uint32(c)+76)=az-7
J=4
aA= *_i32(a,uint32(e+J))
aB=20
aC= *_i32(a,uint32(e+aB))
aD=c+16
d=c+aB
bE=m.G0
f=bE-32
m.G0=f
bF=int32(*_i16(a,uint32(aD)+2))
aE=1
bG= *_i32(a,uint32(d)+128)
bH= *_i32(a,uint32(d)+104)
aF=int32(int64(bF<<(uint(aE-bG)%32))+int64(bH<<(uint(J)%32)))
bI=int32(*_i16(a,uint32(aD)))
bJ= *_i32(a,uint32(d)+132)
bK= *_i32(a,uint32(d)+100)
aG=int32(int64(bI<<(uint(aE-bJ)%32))+int64(bK<<(uint(J)%32)))
bL= *_i32(a,uint32(d)+120)
bM= *_i32(a,uint32(d)+116)
s= *_i32(a,uint32(d)+136)
bN=Fn26782(m,s)
a=m.M
if bN==0{goto M
}
aI= *_i32(a,uint32(s)+4)
O=base.I64_extend_i32_s(aI)*base.I64_extend_i32_s(aG)+base.I64_extend_i32_s(aI<<3-131072)
if O<0{goto N
}
aV=int64(uint64(O+128)>>8)
O:aJ= *_i32(a,uint32(s))
P=base.I64_extend_i32_s(aJ)*base.I64_extend_i32_s(aF)+base.I64_extend_i32_s(aJ<<3-131072)
if P<0{goto P
}
aW=int64(uint64(P+128)>>8)
Q:aK=base.I32_wrap_i64(aW)
aL=base.I32_wrap_i64(aV)
R:bS= *_i64(a,uint32(s)+8)
*_i64(a,uint32(f)+8)=bS
aM= *_i32(a,uint32(d)+164)
K=aL+32
aN=bL<<10+4096
if K<aN{goto S
}
aO=aN
T:if K<aM{goto U
}
t=aO
V: *_i32(a,uint32(f)+28)=t
*_i32(a,uint32(f)+20)=t&1023
aP= *_i32(a,uint32(d)+168)
L=aK+32
aQ=bM<<10+4096
if L<aQ{goto W
}
aR=aQ
X:if L<aP{goto Y
}
u=aR
Z: *_i32(a,uint32(f)+24)=u
*_i32(a,uint32(f)+16)=u&1023
bO= *_i32(a,uint32(d)+112)
N= *_i32(a,uint32(d)+124)
aS=10
aT=bO+N*(t>>(uint(aS)%32))+u>>(uint(aS)%32)
bP= *_i32(a,uint32(d)+4)
if uint32(bP)<=1{goto aa
}
Fn26788(m,aT,N,aA,aC,d,f+8)
a=m.M
ab:m.G0=f+32
goto D
I:ax=aw
goto J
K:az=ay
goto L
M:aH=6
aK=aF<<(uint(aH)%32)
aL=aG<<(uint(aH)%32)
goto R
N:aV=0-int64(uint64(128-O)>>8)
goto O
P:aW=0-int64(uint64(128-P)>>8)
goto Q
S:aO=K
goto T
U:t=aM
goto V
W:aR=L
goto X
Y:u=aP
goto Z
aa:Fn26783(m,aT,N,aA,aC,d,f+8)
a=m.M
goto ab
}
func Fn29848(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,aW,d,c,aX,q,r,aY,R,A,aZ,B,s,n,o,a0 int32
var a1,a2,S,T,t,C,p,u,U,D,a3,a4,e,h,f,a5 int32
var a6,V,E,a7,v,W,X,F,Y,G,Z,a8,i,H,I,J int32
var aa,ab,ac,ad,w,x,K,j,ae,L,af,ag,y,ah,N,ai int32
var aj,ak,al,am,an,a9,ba,O,bb,bc,ao,ap,aq,ar,bd,as int32
var at,au,av,be,g,bf,aw,ax,bg,ay,az,k,aA,aB,aC,aD int32
var bh,aE,bi,aF,aG,b int32
var aH,bj,aI,bk,aJ,aK,aL,aM,aN,P,Q,aO,z,bl,aP,bm int64
var aQ,aR,bn,aS,aT,bo,bp,bq,aU,aV int64
_=a7
l=0
aW=m.G0
d=aW-16
m.G0=d
c=2
if l1<=l{b=c
goto a
}
if l0<=0{b=c
goto a
}
if l3==0{b=c
goto a
}
if l2==0{e=l0
h=l1
goto e
}
aX= *_i32(a,uint32(l2)+8)
if aX==0{goto k
}
q= *_i32(a,uint32(l2)+20)
r= *_i32(a,uint32(l2)+24)
aY= *_i32(a,uint32(l2)+12)
R= -2
A=aY&R
aZ= *_i32(a,uint32(l2)+16)
B=aZ&R
if A|B<0{s=l
goto c
}
if q<=0{s=l
goto c
}
if r<=0{s=l
goto c
}
s=base.B2i32(q<=l0-A)&base.B2i32(q<=l0)&base.B2i32(A<l0)&base.B2i32(B<l1)&base.B2i32(r<=l1)&base.B2i32(r<=l1-B)
c:if s==0{b=c
goto a
}
n=r
o=q
l:a0= *_i32(a,uint32(l2)+28)
if a0==0{goto m
}
a1= *_i32(a,uint32(l2)+32)
*_i32(a,uint32(d)+12)=a1
a2= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(d)+8)=a2
S=d+12
T=d+8
t= *_i32(a,uint32(T))
C= *_i32(a,uint32(S))
if n<=0{p=C
goto f
}
if C!=0{p=C
goto f
}
aH=base.I64_extend_i32_u(n)
bj=base.I64_div_u_s(aH+base.I64_extend_i32_s(t)*base.I64_extend_i32_s(o)-1,aH)
p=base.I32_wrap_i64(bj)
f:if o<=0{u=t
goto g
}
if t!=0{u=t
goto g
}
aI=base.I64_extend_i32_u(o)
bk=base.I64_div_u_s(aI+base.I64_extend_i32_s(p)*base.I64_extend_i32_s(n)-1,aI)
u=base.I32_wrap_i64(bk)
g:U=0
if uint32(p-1073741824)<3221225473{D=U
goto h
}
if uint32(u-1073741824)<3221225473{D=U
goto h
}
*_i32(a,uint32(S))=p
*_i32(a,uint32(T))=u
D=1
h:if D==0{b=c
goto a
}
a3= *_i32(a,uint32(d)+8)
a4= *_i32(a,uint32(d)+12)
e=a4
h=a3
e: *_i32(a,uint32(l3)+8)=h
*_i32(a,uint32(l3)+4)=e
if e<=0{b=c
goto a
}
if h<=0{b=c
goto a
}
f= *_i32(a,uint32(l3))
if 12<uint32(f){b=c
goto a
}
a5= *_i32(a,uint32(l3)+12)
if 0<a5{goto i
}
a6= *_i32(a,uint32(l3)+80)
if a6!=0{goto i
}
aJ=base.I64_extend_i32_u(e)
V=int32(*_u8(a,uint32(f)+uint32(_consts[77])))
if 2147483647<uint64(aJ*base.I64_extend_i32_u(V)){b=c
goto a
}
aK=base.I64_extend_i32_u(h)
E=e*V
aL=aK*base.I64_extend_i32_u(E)
if uint32(f)<11{goto n
}
a7=base.B2i32(f==12)
if f==12{goto o
}
aN=0
p:v=1
W=int32(uint32(e+v)>>(uint(v)%32))
if f==12{goto q
}
X=0
r:P=aN
Q=base.I64_extend_i32_u(W)*base.I64_extend_i32_u(int32(uint32(h+v)>>(uint(v)%32)))
F=W
Y=X
s:G=1
aO=Q<<1
z=aO+(P+aL)
Z=0
if z!=0{goto t
}
u:a8=Fn38022(m,G*base.I32_wrap_i64(z))
a=m.M
i=a8
j:if i==0{b=G
goto a
}
*_i32(a,uint32(l3)+16)=i
*_i32(a,uint32(l3)+80)=i
H=base.I32_wrap_i64(aL)
if uint32(f)<11{goto v
}
*_i32(a,uint32(l3)+48)=H
*_i32(a,uint32(l3)+32)=E
*_i32(a,uint32(l3)+36)=F
*_i32(a,uint32(l3)+40)=F
I=base.I32_wrap_i64(Q)
*_i32(a,uint32(l3)+52)=I
J=i+H
*_i32(a,uint32(l3)+20)=J
*_i32(a,uint32(l3)+56)=I
*_i32(a,uint32(l3)+24)=J+I
if f==12{goto w
}
x:aa=Y
ab=60
ac=base.I32_wrap_i64(P)
ad=44
y: *_i32(a,uint32(l3+ab))=ac
*_i32(a,uint32(ad+l3))=aa
i:w=2
x= *_i32(a,uint32(l3))
if 12<uint32(x){g=w
goto b
}
K= *_i32(a,uint32(l3)+8)
j= *_i32(a,uint32(l3)+4)
if 11<=uint32(x){goto z
}
as= *_i32(a,uint32(l3)+20)
at=as>>31
au=as^at-at
av=int32(*_u8(a,uint32(x)+uint32(_consts[77])))
bq=int64(*_u32(a,uint32(l3)+24))
be= *_i32(a,uint32(l3)+16)
if base.B2i32(j*av<=au)&base.B2i32(uint64(base.I64_extend_i32_s(K-1)*base.I64_extend_i32_u(au)+base.I64_extend_i32_s(j)*base.I64_extend_i32_u(av))<=uint64(bq))&base.B2i32(be!=0)!=0{goto d
}
g=w
b:if l2==0{b=g
goto a
}
if g!=0{b=g
goto a
}
bf= *_i32(a,uint32(l2)+48)
if bf==0{goto A
}
aw= *_i32(a,uint32(l3)+16)
ax= *_i32(a,uint32(l3)+8)
bg= *_i32(a,uint32(l3))
if uint32(bg)<=10{goto B
}
k=0
aA= *_i32(a,uint32(l3)+32)
*_i32(a,uint32(l3)+32)=k-aA
aB= *_i32(a,uint32(l3)+36)
*_i32(a,uint32(l3)+36)=k-aB
aC= *_i32(a,uint32(l3)+40)
*_i32(a,uint32(l3)+40)=k-aC
aU=1
aV=base.I64_extend_i32_s(ax)-aU
aD=base.I32_wrap_i64(aV)
*_i32(a,uint32(l3)+16)=aw+aA*aD
bh= *_i32(a,uint32(l3)+20)
aE=base.I32_wrap_i64(int64(uint64(aV)>>(uint(aU)%64)))
*_i32(a,uint32(l3)+20)=bh+aB*aE
bi= *_i32(a,uint32(l3)+24)
*_i32(a,uint32(l3)+24)=bi+aE*aC
aF= *_i32(a,uint32(l3)+28)
if aF==k{b=k
goto a
}
aG= *_i32(a,uint32(l3)+44)
*_i32(a,uint32(l3)+44)=0-aG
*_i32(a,uint32(l3)+28)=aF+aG*aD
b=k
a:m.G0=d+16
return b
k:n=l1
o=l0
goto l
m:e=o
h=n
goto e
n:aM=0
P=aM
Q=aM
F=l
Y=0
goto s
o:aN=aJ*aK
goto p
q:X=e
goto r
t:bl=base.I64_div_u_s(int64(2147418112),z)
aP=base.I64_extend_i32_u(G)
if 4294967295<uint64(z*aP){i=Z
goto j
}
if uint64(bl)<uint64(aP){i=Z
goto j
}
goto u
v:aa=H
ab=20
ac=E
ad=24
goto y
w: *_i32(a,uint32(l3)+28)=J+base.I32_wrap_i64(aO)
goto x
d:g=0
goto b
C:if ao&1==0{g=w
goto b
}
goto d
z:ae= *_i32(a,uint32(l3)+40)
L=31
af=ae>>(uint(L)%32)
ag=ae^af-af
y=1
ah=2
N=base.I32_div_s(j+y,ah)
ai= *_i32(a,uint32(l3)+36)
aj=ai>>(uint(L)%32)
ak=ai^aj-aj
al= *_i32(a,uint32(l3)+32)
am=al>>(uint(L)%32)
an=al^am-am
bm=int64(*_u32(a,uint32(l3)+48))
aQ=base.I64_extend_i32_s(j)
aR=base.I64_extend_i32_s(K-y)
bn=int64(*_u32(a,uint32(l3)+52))
aS=base.I64_extend_i32_s(N)
a9=base.I32_div_s(K+y,ah)
aT=base.I64_extend_i32_s(a9-y)
bo=int64(*_u32(a,uint32(l3)+56))
ba= *_i32(a,uint32(l3)+16)
O=0
bb= *_i32(a,uint32(l3)+20)
bc= *_i32(a,uint32(l3)+24)
ao=base.B2i32(N<=ag)&(base.B2i32(N<=ak)&(base.B2i32(j<=an)&(base.B2i32(uint64(aQ+aR*base.I64_extend_i32_u(an))<=uint64(bm))&base.B2i32(uint64(aS+aT*base.I64_extend_i32_u(ak))<=uint64(bn))&base.B2i32(uint64(base.I64_extend_i32_u(ag)*aT+aS)<=uint64(bo)))))&base.B2i32(ba!=O)&base.B2i32(bb!=O)&base.B2i32(bc!=O)
if x!=12{goto C
}
ap= *_i32(a,uint32(l3)+44)
aq=ap>>31
ar=ap^aq-aq
bp=int64(*_u32(a,uint32(l3)+60))
bd= *_i32(a,uint32(l3)+28)
if base.B2i32(j<=ar)&base.B2i32(uint64(base.I64_extend_i32_u(ar)*aR+aQ)<=uint64(bp))&base.B2i32(bd!=0)&ao!=0{goto d
}
g=w
goto b
A:b=0
goto a
B:ay=0
az= *_i32(a,uint32(l3)+20)
*_i32(a,uint32(l3)+20)=ay-az
*_i32(a,uint32(l3)+16)=aw+az*(ax-1)
b=ay
goto a
}
func Fn30201(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var h,a,i,j,k,l,n,o,p,q,r,s,t,u,v,w float32
var x,y,z,A,B,C,D,d,P,Q,E,e,b,g,F float32
var G,R,H,I,J int32
var S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,K,L float64
var N,f,ag,ah,ai float64
var O,aj int64
h=float32(0)
if l1==13{goto e
}
a=base.F32_div(base.F32_convert_i32_u(l0),float32(1023))
switch l1-1{case 0,5,13,14:goto f
default:b=h
case 3:goto g
case 4:goto h
case 6:goto i
case 7:J=l0
goto j
case 8:goto k
case 9:goto l
case 10:goto m
case 11:goto n
case 15:goto o
case 16:goto p
case 17:goto q
}
a:g=base.F32_mul(b,float32(65535))
if base.F32_lt(g,float32(0))!=0{goto r
}
F=base.F32_floor(base.F32_add(g,float32(0.5)))
s:J=base.I32_trunc_sat_f32_u(F)
j:return J
e:G=l0<<2
R= *(*int32)(unsafe.Add(c,uint32(G)+uint32(_consts[78])))
H= *(*int32)(unsafe.Add(c,uint32(G)+uint32(_consts[79])))
return(R-H)*(l0-l0)+H
q:if base.F32_le(a,float32(0.5))!=0{goto t
}
d=base.F32_div(base.F32_add(a,float32(-0.5599107)),float32(0.17883277))
I=int32(uint32(base.I32_reinterpret_f32(d))>>20)&2047
if uint32(I)<1067{goto c
}
if base.F32_eq(d,math.Float32frombits(uint32(0xff800000)))!=0{E=float32(0)
goto d
}
if 2040<=uint32(I){goto u
}
if base.F32_gt(d,float32(88.72283))!=0{goto v
}
if base.F32_lt(d,float32(-103.97208))==0{goto c
}
Q=Fn37874(m,float32(2.524355e-29))
c=m.M
e=Q
b:ai=Fn37887(m,base.F64_promote_f32(base.F32_div(base.F32_add(e,float32(0.28466892)),float32(12))),float64(1.2000000476837158))
c=m.M
b=base.F32_demote_f64(ai)
goto a
p:C=float32(0)
if base.F32_gt(a,C)!=0{goto w
}
D=C
x:ac=Fn37887(m,base.F64_promote_f32(D),float64(2.5999999046325684))
c=m.M
b=base.F32_div(base.F32_demote_f64(ac),float32(0.9165553))
goto a
o:if base.F32_gt(a,float32(0))==0{b=h
goto a
}
aa=Fn37887(m,base.F64_promote_f32(a),float64(0.012683313339948654))
c=m.M
v=base.F32_demote_f64(aa)
w=base.F32_add(v,float32(-0.8359375))
x=float32(0)
if base.F32_gt(w,x)!=0{goto y
}
y=x
z:z=base.F32_add(base.F32_mul(v,float32(-18.6875)),float32(18.851562))
A=float32(1.1754944e-38)
if base.F32_gt(z,A)!=0{goto A
}
B=A
B:ab=Fn37887(m,base.F64_promote_f32(base.F32_div(y,B)),float64(6.27258825302124))
c=m.M
b=base.F32_demote_f64(ab)
goto a
n:if base.F32_lt(a,float32(0.08124286))!=0{goto C
}
u=float32(1)
if base.F32_lt(a,u)==0{b=u
goto a
}
Z=Fn37887(m,base.F64_promote_f32(base.F32_div(base.F32_add(a,float32(0.09929682)),float32(1.0992968))),float64(2.222222328186035))
c=m.M
b=base.F32_demote_f64(Z)
goto a
m:if base.F32_lt(a,float32(0.08124286))!=0{goto D
}
Y=Fn37887(m,base.F64_promote_f32(base.F32_div(base.F32_add(a,float32(0.09929682)),float32(1.0992968))),float64(2.222222328186035))
c=m.M
b=base.F32_demote_f64(Y)
goto a
l:if base.F32_le(a,float32(0))!=0{goto E
}
s=float32(1)
if base.F32_lt(a,s)!=0{goto F
}
t=s
G:X=Fn37887(m,float64(10),base.F64_promote_f32(base.F32_mul(base.F32_add(t,float32(-1)),float32(2.5))))
c=m.M
b=base.F32_demote_f64(X)
goto a
k:if base.F32_le(a,float32(0))!=0{goto H
}
p=float32(1)
if base.F32_lt(a,p)!=0{goto I
}
q=p
J:r=base.F32_add(q,float32(-1))
W=Fn37887(m,float64(10),base.F64_promote_f32(base.F32_add(r,r)))
c=m.M
b=base.F32_demote_f64(W)
goto a
i:if base.F32_lt(a,float32(0.09128634))!=0{goto K
}
o=float32(1)
if base.F32_lt(a,o)==0{b=o
goto a
}
V=Fn37887(m,base.F64_promote_f32(base.F32_div(base.F32_add(a,float32(0.1115722)),float32(1.1115721))),float64(2.222222328186035))
c=m.M
b=base.F32_demote_f64(V)
goto a
h:l=float32(1)
if base.F32_gt(a,l)!=0{goto L
}
n=a
M:U=Fn37887(m,base.F64_promote_f32(n),float64(2.799999952316284))
c=m.M
b=base.F32_demote_f64(U)
goto a
g:j=float32(1)
if base.F32_gt(a,j)!=0{goto N
}
k=a
O:T=Fn37887(m,base.F64_promote_f32(k),float64(2.200000047683716))
c=m.M
b=base.F32_demote_f64(T)
goto a
f:if base.F32_lt(a,float32(0.08124286))!=0{goto P
}
i=float32(1)
if base.F32_lt(a,i)==0{b=i
goto a
}
S=Fn37887(m,base.F64_promote_f32(base.F32_div(base.F32_add(a,float32(0.09929682)),float32(1.0992968))),float64(2.222222328186035))
c=m.M
b=base.F32_demote_f64(S)
goto a
P:b=base.F32_div(a,float32(4.5))
goto a
N:k=j
goto O
L:n=l
goto M
K:b=base.F32_mul(a,float32(0.25))
goto a
H:b=float32(0.005)
goto a
I:q=a
goto J
E:b=float32(0.0015811388)
goto a
F:t=a
goto G
D:b=base.F32_div(a,float32(4.5))
goto a
C:b=base.F32_div(a,float32(4.5))
goto a
y:y=w
goto z
A:B=z
goto B
w:D=a
goto x
t:ad=Fn37887(m,base.F64_promote_f32(base.F32_mul(base.F32_mul(a,a),float32(0.33333334))),float64(1.2000000476837158))
c=m.M
b=base.F32_demote_f64(ad)
goto a
d:e=E
goto b
c:ae= *(*float64)(unsafe.Add(c,_consts[80]))
af= *(*float64)(unsafe.Add(c,_consts[81]))
K=base.F64_mul(af,base.F64_promote_f32(d))
L= *(*float64)(unsafe.Add(c,_consts[82]))
N=base.F64_add(K,L)
f=base.F64_sub(K,base.F64_sub(N,L))
ag= *(*float64)(unsafe.Add(c,_consts[83]))
ah= *(*float64)(unsafe.Add(c,_consts[84]))
O=base.I64_reinterpret_f64(N)
aj= *(*int64)(unsafe.Add(c,uint32(base.I32_wrap_i64(O)&31<<3)+uint32(_consts[85])))
E=base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(ae,f),ag),base.F64_mul(f,f)),base.F64_add(base.F64_mul(ah,f),float64(1))),base.F64_reinterpret_i64(O<<47+aj)))
goto d
u:e=base.F32_add(d,d)
goto b
v:P=Fn37874(m,float32(1.5845633e+29))
c=m.M
e=P
goto b
r:F=base.F32_ceil(base.F32_add(g,float32(-0.5)))
goto s
}
func Fn30542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,N,aL,O,aM,P,aN,w,Q,R,S,T,U,V,W,X int32
var Y,d,g,Z,aa,ab,ac,ad,ae,h,i,j,k,l,n,x int32
var y,af,o,z,aO,e,ag,aP,p,A,aQ,aR,ah,aS,aT,B int32
var q,b,aU,aV,r,aW,C,f,D,aX,c,s,aY,t,aZ,a0 int32
var a1,E,F,a2,a3,a4,G,H,a5,a6,a7,a8,a9,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,ba int32
var aA,aB,bb,bc,aC,bd,aD,I,aE,J,aF,be,u,aG,bf,aH int32
var bg,aI,aJ,bh,aK,bi,bj,K,L,bk,bl,bm,bn int32
v=2
N=l2<<(uint(v)%32)
aL= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(N+aL))
aM= *_i32(a,uint32(l1)+4)
P= *_i32(a,uint32(aM+N))
aN= *_i32(a,uint32(l1))
w=3
Q=aN+l2<<(uint(w)%32)
R= *_i32(a,uint32(Q)+4)
S= *_i32(a,uint32(Q))
T= *_i32(a,uint32(l0)+140)
U= *_i32(a,uint32(T&w<<(uint(v)%32))+uint32(_consts[86]))
V=1
W= *_i32(a,uint32((T+V)&w<<(uint(v)%32))+uint32(_consts[86]))
X= *_i32(a,uint32(l3)+4)
Y= *_i32(a,uint32(l3))
d= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
Z= *_i32(a,uint32(g)+52)
aa= *_i32(a,uint32(g)+48)
ab= *_i32(a,uint32(g)+44)
ac= *_i32(a,uint32(g)+40)
ad= *_i32(a,uint32(l0)+112)
ae=int32(uint32(ad)>>(uint(V)%32))
if ae!=0{h=R
i=S
j=Y
k=U
l=W
n=X
x=O
y=P
af=ae
for{o=255
z=k&o
aO=int32(*_u8(a,uint32(y)))
e=2
ag=aO<<(uint(e)%32)
aP= *_i32(a,uint32(ab+ag))
p=d+aP
A=int32(*_u8(a,uint32(i)))
aQ=int32(*_u8(a,uint32(z+(p+A))))
aR=int32(*_u8(a,uint32(x)))
ah=aR<<(uint(e)%32)
aS= *_i32(a,uint32(aa+ah))
aT= *_i32(a,uint32(ag+Z))
B=16
q=d+(aS+aT)>>(uint(B)%32)
b=1
aU=int32(*_u8(a,uint32(q+A+int32(uint32(z)>>(uint(b)%32)))))
aV= *_i32(a,uint32(ah+ac))
r=d+aV
aW=int32(*_u8(a,uint32(r+A+z)))
C=int32(*_u8(a,uint32(i+b)))
f=8
D=int32(uint32(k)>>(uint(f)%32))&o
aX=int32(*_u8(a,uint32(q+C+int32(uint32(D)>>(uint(b)%32)))))
c=3
s=2016
aY=int32(*_u8(a,uint32(C+r+D)))
t=63488
aZ=int32(*_u8(a,uint32(p+C+D)))
a0=aX<<(uint(c)%32)&s|aY<<(uint(f)%32)&t|int32(uint32(aZ)>>(uint(c)%32))
*_u16(a,uint32(j+e))=uint16(a0)
a1=aU<<(uint(c)%32)&s|aW<<(uint(f)%32)&t|int32(uint32(aQ)>>(uint(c)%32))
*_u16(a,uint32(j))=uint16(a1)
E=l&o
F=int32(*_u8(a,uint32(h)))
a2=int32(*_u8(a,uint32(E+(p+F))))
a3=int32(*_u8(a,uint32(q+F+int32(uint32(E)>>(uint(b)%32)))))
a4=int32(*_u8(a,uint32(F+r+E)))
G=int32(*_u8(a,uint32(h+b)))
H=int32(uint32(l)>>(uint(f)%32))&o
a5=int32(*_u8(a,uint32(q+G+int32(uint32(H)>>(uint(b)%32)))))
a6=int32(*_u8(a,uint32(G+r+H)))
a7=int32(*_u8(a,uint32(p+G+H)))
a8=a5<<(uint(c)%32)&s|a6<<(uint(f)%32)&t|int32(uint32(a7)>>(uint(c)%32))
*_u16(a,uint32(n+e))=uint16(a8)
a9=a3<<(uint(c)%32)&s|a4<<(uint(f)%32)&t|int32(uint32(a2)>>(uint(c)%32))
*_u16(a,uint32(n))=uint16(a9)
ai=h+e
aj=4
ak=j+aj
al=i+e
am=n+aj
an=base.I32_rotl(l,B)
ao=base.I32_rotl(k,B)
ap=x+b
aq=y+b
ar=af-b
if ar!=0{h=ai
i=al
j=ak
k=ao
l=an
n=am
x=ap
y=aq
af=ar
continue
}
break
break
}
as=ai
at=al
au=ak
av=ao
aw=an
ax=am
ay=ap
az=aq
}else{as=R
at=S
au=Y
av=U
aw=W
ax=X
ay=O
az=P
}
if ad&1!=0{ba=int32(*_u8(a,uint32(ay)))
aA=2
aB=ba<<(uint(aA)%32)
bb= *_i32(a,uint32(aa+aB))
bc=int32(*_u8(a,uint32(az)))
aC=bc<<(uint(aA)%32)
bd= *_i32(a,uint32(Z+aC))
aD=d+(bb+bd)>>16
I=int32(*_u8(a,uint32(at)))
aE=255
J=av&aE
aF=1
be=int32(*_u8(a,uint32(aD+I+int32(uint32(J)>>(uint(aF)%32)))))
u=3
aG=2016
bf= *_i32(a,uint32(aB+ac))
aH=d+bf
bg=int32(*_u8(a,uint32(aH+I+J)))
aI=8
aJ=63488
bh= *_i32(a,uint32(aC+ab))
aK=d+bh
bi=int32(*_u8(a,uint32(aK+I+J)))
bj=be<<(uint(u)%32)&aG|bg<<(uint(aI)%32)&aJ|int32(uint32(bi)>>(uint(u)%32))
*_u16(a,uint32(au))=uint16(bj)
K=int32(*_u8(a,uint32(as)))
L=aw&aE
bk=int32(*_u8(a,uint32(aD+K+int32(uint32(L)>>(uint(aF)%32)))))
bl=int32(*_u8(a,uint32(aH+K+L)))
bm=int32(*_u8(a,uint32(K+aK+L)))
bn=bk<<(uint(u)%32)&aG|bl<<(uint(aI)%32)&aJ|int32(uint32(bm)>>(uint(u)%32))
*_u16(a,uint32(ax))=uint16(bn)
}else{}
return
}
func Fn31255(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,ad,ae,af,ag,u,ah,ai,i,j,aj,k,e,ak,al,v int32
var w,c,x,am,an,f,ao,l,y,n,z,o,p,q,ap,aq int32
var g,r,ar,as,at,A,au,B,av,C,D,E,aw,ax,d,F int32
var G,ay,az,aA,H,aB,I,aC,aD,J,K,h,s,aE,aF,aG int32
var L,aH,N,aI,O,P,Q,aJ,aK,aL,b,R,S,aM,aN,T int32
var U,V,aO,W,X,Y,aP,aQ,aR,aS,aT,Z,aa,ab,ac int32
t=l0+10
ad= *_i32(a,uint32(l1)+168)
if uint32(ad)<uint32(t){goto g
}
h:af=int32(*_u8(a,uint32(l0)+9))
ag=int32(*_u8(a,uint32(l0)+7))
u=16
ah=int32(*_u8(a,uint32(l0)+6))
ai=int32(*_u8(a,uint32(l0)+8))
i=8
j=af|(ag<<(uint(u)%32)|ah<<24|ai<<(uint(i)%32))
aj= *_i32(a,uint32(l1)+168)
k= *_i32(a,uint32(l0)+2)
e=int32(uint32((base.I32_rotr(k,u)^k)&-16711936)>>(uint(i)%32))^base.I32_rotr(k,i)
if uint32(e)<10{goto b
}
if uint32(aj-l0)<uint32(e){goto b
}
ak=base.I32_div_u_s(e-10,int32(11))
if uint32(j)<=uint32(ak){goto i
}
b:Fn30746(m,l1,8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
i:if j!=0{goto j
}
k:return
g:Fn30746(m,l1,8)
a=m.M
ae=m.ExcPending
if ae==0{goto h
}
a:return
j:if l2!=0{goto l
}
v=5
m:w=1
c=t
x=0
n:am=int32(*_u8(a,uint32(c)+2))
an=int32(*_u8(a,uint32(c)+1))
f=8
ao=int32(*_u8(a,uint32(c)))
l=16
y=am|(an<<(uint(f)%32)|ao<<(uint(l)%32))
n= *_i32(a,uint32(c)+7)
z= -16711936
o=int32(uint32((n^base.I32_rotr(n,l))&z)>>(uint(f)%32))^base.I32_rotr(n,f)
p= *_i32(a,uint32(c)+3)
q=int32(uint32((p^base.I32_rotr(p,l))&z)>>(uint(f)%32))^base.I32_rotr(p,f)
if base.B2i32(uint32(o)<uint32(e))&base.B2i32(uint32(q)<uint32(e))==0{goto o
}
p:if uint32(y)<uint32(w){goto q
}
r:if q==0{goto c
}
g=l0+q
r=g+4
ar= *_i32(a,uint32(l1)+168)
if uint32(ar)<uint32(r){goto s
}
t:at=int32(*_u8(a,uint32(g)+2))
A=at<<8
au=int32(*_u8(a,uint32(g)+1))
B=au<<16
av=int32(*_u8(a,uint32(g)))
C=av<<24
D=int32(*_u8(a,uint32(g)+3))
E=A|(B|C)|D
aw= *_i32(a,uint32(l1)+168)
if uint32(int32(uint32(aw-r)>>2))<uint32(E){goto u
}
if E==0{goto c
}
v:d=r
F=B+C+A+D
G=0
w:ay=int32(*_u8(a,uint32(d+2)))
az=int32(*_u8(a,uint32(d+1)))
aA=int32(*_u8(a,uint32(d)))
H=ay|(az<<8|aA<<16)
aB=int32(*_u8(a,uint32(d+3)))
I=H+aB
if 1114112<=uint32(I){goto x
}
y:if uint32(H)<uint32(G){goto z
}
A:J=1
K=F-J
if K!=0{d=d+4
F=K
G=I+J
goto w
}
c:if o==0{goto d
}
h=l0+o
s=h+4
aE= *_i32(a,uint32(l1)+168)
if uint32(aE)<uint32(s){goto B
}
C:aG=int32(*_u8(a,uint32(h)+2))
L=aG<<8
aH=int32(*_u8(a,uint32(h)+1))
N=aH<<16
aI=int32(*_u8(a,uint32(h)))
O=aI<<24
P=int32(*_u8(a,uint32(h)+3))
Q=L|(N|O)|P
aJ= *_i32(a,uint32(l1)+168)
aK=base.I32_div_u_s(aJ-s,v)
if uint32(aK)<uint32(Q){goto D
}
if Q==0{goto d
}
E:b=s
R=N+O+L+P
S=0
F:aM=int32(*_u8(a,uint32(b)+1))
aN=int32(*_u8(a,uint32(b)+2))
T=int32(*_u8(a,uint32(b)))
U=int32(*_u8(a,uint32(b)+4))
V=int32(*_u8(a,uint32(b)+3))
if l2!=0{goto G
}
W=V<<8|U
X=b+5
H:Y=aM<<8|(aN|T<<16)
if 17<=uint32(T){goto I
}
J:if uint32(Y)<uint32(S){goto K
}
e:aR= *_i32(a,uint32(l1)+172)
if aR==0{goto f
}
aS= *_i32(a,uint32(l1)+180)
if uint32(W)<uint32(aS){goto f
}
Fn30746(m,l1,16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f:Z=1
aa=R-Z
if aa!=0{b=X
R=aa
S=Y+Z
goto F
}
d:ab=1
ac=x+ab
if ac!=j{w=y+ab
c=c+11
x=ac
goto n
}
goto k
l:v=6
goto m
o:Fn30746(m,l1,8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto p
q:Fn30746(m,l1,8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto r
s:Fn30746(m,l1,8)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto t
u:Fn30746(m,l1,8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto v
x:Fn30746(m,l1,8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto y
z:Fn30746(m,l1,8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto A
B:Fn30746(m,l1,8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto C
D:Fn30746(m,l1,8)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto E
G:aO=int32(*_u8(a,uint32(b)+5))
W=aO|(U<<8|V<<16)
X=b+6
goto H
I:Fn30746(m,l1,8)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto J
K:Fn30746(m,l1,8)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto e
goto e
}
func Fn32267(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var K,d,b,L,e,c,N,r,s,t,O,h,u,P,Q,R int32
var S,T,g,U,v,V,W,X,i,Y,w,Z,x,y,aa,ab int32
var ac,ad,ae,j,af,z,A,B,k,ag,ah,ai,f,aj,C,ak int32
var al,l,n,am,an,D,ao,E,F,G,ap,aq,ar,as,at,o int32
var au,H,I,J,p,av,aw,ax,ay,q,az,aA,aB,aC,aD,aE int32
var aF int32
_,_,_=O,aC,aE
K=m.G0
d=K-32
m.G0=d
b=d+20
L=m.G0
e=L-16
m.G0=e
switch l2{case 0:goto d
case 1:goto e
case 2:goto f
default:}
f=Fn32268(m,e+4,l1,l4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
C= *_i32(a,uint32(l4))
if C<=0{goto g
}
*_i32(a,uint32(b)+8)=C
I=0
*_i32(a,uint32(b)+4)=I
*_i32(a,uint32(b))=25849108
J= *_i32(a,uint32(f))
if J==I{goto b
}
p=J
h:av= *_i32(a,uint32(p))
aw= *_i32(a,uint32(av)+4)
m.T0[aw].(func(*base.Module,int32))(m,p)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:m.G0=e+16
*_i32(a,uint32(d)+16)=l3
*_i32(a,uint32(d)+12)=26254056
ay= *_i32(a,uint32(l4))
if 0<ay{goto c
}
q= *_i32(a,uint32(d)+24)
if q==0{goto i
}
aA= *_i32(a,uint32(q))
aB= *_i32(a,uint32(aA)+16)
aC=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,q,d+12,l4)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c:aE=Fn32253(m,d+20)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
m.G0=d+32
return
f:i=Fn32268(m,e+8,l1,l4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
w= *_i32(a,uint32(l4))
if w<=0{goto j
}
*_i32(a,uint32(b)+8)=w
A=0
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=25849108
B= *_i32(a,uint32(i))
if B==A{goto b
}
k=B
k:ag= *_i32(a,uint32(k))
ah= *_i32(a,uint32(ag)+4)
m.T0[ah].(func(*base.Module,int32))(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
e:S=Fn32268(m,e+12,l1,l4)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g= *_i32(a,uint32(S))
Fn32081(m,g+4,l4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b))=25849108
v= *_i32(a,uint32(l4))
if v<=0{goto l
}
*_i32(a,uint32(b)+8)=v
*_i32(a,uint32(b)+4)=0
V= *_i32(a,uint32(g))
W= *_i32(a,uint32(V)+4)
m.T0[W].(func(*base.Module,int32))(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
d:c=Fn34278(m,284)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{goto m
}
*_i32(a,uint32(c))=25842336
O=Fn32068(m,c+4)
a=m.M
h=0
*_i32(a,uint32(c)+280)=h
*_u8(a,uint32(c)+148)=uint8(h)
*_i32(a,uint32(c)+144)=8
*_i32(a,uint32(c)+140)=c+152
*_u8(a,uint32(c)+136)=uint8(h)
*_i32(a,uint32(c))=25849244
*_i32(a,uint32(b))=25849108
u= *_i32(a,uint32(l4))
if u<=0{goto n
}
*_i32(a,uint32(b)+8)=u
*_i32(a,uint32(b)+4)=0
P= *_i32(a,uint32(c))
Q= *_i32(a,uint32(P)+4)
m.T0[Q].(func(*base.Module,int32))(m,c)
a=m.M
R=m.ExcPending
if R==0{goto b
}
a:return
m:r= *_i32(a,uint32(l4))
if r<=0{goto o
}
t=r
p: *_i32(a,uint32(b)+8)=t
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=25849108
goto b
o:s=7
*_i32(a,uint32(l4))=s
t=s
goto p
n: *_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=c
goto b
l: *_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=g
goto b
j:Z= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(Z)+140)
y=l1- -64
aa= *_i32(a,uint32(x))
ab= *_i32(a,uint32(aa)+16)
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,x,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn32269(m,i,ac,y,1,l4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
j= *_i32(a,uint32(i))
Fn32081(m,j+4,l4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(b))=25849108
z= *_i32(a,uint32(l4))
if!(0<z){*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=j
goto b
}
*_i32(a,uint32(b)+8)=z
*_i32(a,uint32(b)+4)=0
k=j
goto k
g:ak= *_i32(a,uint32(l0)+8)
Fn32269(m,f,ak+4,l1- -64,1,l4)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if 4<=l2{goto q
}
r:ao= *_i32(a,uint32(l0)+8)
E= *_i32(a,uint32(ao)+140)
F=l2-1
G=l1+F<<6
ap= *_i32(a,uint32(E))
aq= *_i32(a,uint32(ap)+20)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,E,G)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn32269(m,f,ar,G,F,l4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
o= *_i32(a,uint32(f))
Fn32081(m,o+4,l4)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(b))=25849108
H= *_i32(a,uint32(l4))
if 0<H{goto s
}
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=o
goto b
q:l=l1+128
n=3
t:am= *_i32(a,uint32(l0)+8)
Fn32269(m,f,am+72,l,n-1,l4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
D=n+1
if l2!=D{l=l- -64
n=D
goto t
}
goto r
s: *_i32(a,uint32(b)+8)=H
*_i32(a,uint32(b)+4)=0
p=o
goto h
i:az= *_i32(a,uint32(d)+28)
*_i32(a,uint32(l4))=az
goto c
}
func Fn32298(m*base.Module,l0 int32)int32{a:=m.M
var e,b,k,l,f,g,c,h,n,i,o,p,d,j,q,r int32
var s,t int32
e=0
*_i32(a,uint32(l0))=25849780
b= *_i32(a,uint32(l0)+4)
if b!=0{goto c
}
d:return l0
c:k= *_i32(a,uint32(b)+52)
Fn33742(m,k)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
f= *_i32(a,uint32(b)+4)
if 0<f{goto e
}
f:q=int32(*_u8(a,uint32(b)+16))
if q!=0{goto g
}
b:Fn33742(m,b)
a=m.M
t=m.ExcPending
if t==0{*_i32(a,uint32(l0)+4)=0
goto d
}
a:return 0
e:g=f
c=e
h=e
h:n= *_i32(a,uint32(b)+8)
i= *_i32(a,uint32(n+c))
if i!=0{goto i
}
d=g
j:j=h+1
if j<d{g=d
c=c+4
h=j
goto h
}
goto f
i:Fn33742(m,i)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b)+4)
d=p
goto j
g:r= *_i32(a,uint32(b)+8)
Fn34280(m,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto b
goto b
}
func Fn32379(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,b,aF,l,aG,aH,Y,x,Z,aI,y,aJ,cm,aK,aa,ab int32
var d,aL,z,aM,cn,aN,co,A,cp,cq,aO,aP,aQ,aR,aS,cr int32
var ac,aT,aU,aV,aW,aX,aY,aZ,a0,n,a1,a2,cs,ct,a3,ad int32
var a4,B,a5,ae,a6,cu,a7,a8,a9,ba,bb,bc,af,o,ag,C int32
var bd,cv,be,bf,D,cw,bg,bh,cx,bi,E,cy,bj,cz,bk,F int32
var ah,ai,bl,G,aj,H,bm,ak,I,cA,bn,bo,cB,h,bp,bq int32
var cC,cD,br,al,bs,J,bt,am,bu,cE,bv,bw,bx,by,bz,bA int32
var an,p,ao,K,bB,cF,bC,bD,L,cG,bE,bF,cH,bG,N,O int32
var P,bH,i,q,cI,ap,aq,ar,j,as,at,bI,au,cJ,r,cK int32
var s,bJ,t,bK,bL,Q,k,u,av,c,bM,aw,bN,R,bO,cL int32
var bP,ax,ay,e,bQ,S,bR,cM,bS,cN,T,cO,cP,bT,bU,bV int32
var cQ,bW,bX,v,az,aA,U,bY,bZ,w,V,b0,b1,b2,b3,cR int32
var cS,b4,b5,cT,cU,b6,aB,b7,b8,aC,b9,ca,cb,cc,cd,ce int32
var cV,cW,cf,cg,aD,W,cX,ch,aE,X,cY,ci,cj,cZ,f int32
var c0,ck,c1,cl int64
g=int32(*_i16(a,uint32(l0)+2))
b=int32(*_i16(a,uint32(l0)))
aF=g+b
l=int32(*_i16(a,uint32(l1)+2))
aG=int32(*_i16(a,uint32(l1)))
aH=l+aG
if aF<aH{f=0
goto a
}
if g<=l{goto l
}
Y=g-l
x=Y+b
if 128<x{goto m
}
if b<=0{goto e
}
if b&3!=0{goto n
}
aa=b
o:if uint32(b)<4{goto e
}
ab=2
d=aa<<(uint(ab)%32)+l0-12
aL=aa+4
p:z=d+(g<<(uint(ab)%32)-l<<(uint(ab)%32))
aM=12
cn= *_i32(a,uint32(d+aM))
*_i32(a,uint32(z+aM))=cn
aN=8
co= *_i32(a,uint32(d+aN))
*_i32(a,uint32(z+aN))=co
A=4
cp= *_i32(a,uint32(d+A))
*_i32(a,uint32(z+A))=cp
cq= *_i32(a,uint32(d))
*_i32(a,uint32(z))=cq
aO=aL-A
if A<aO{d=d-16
aL=aO
goto p
}
e:aP=Y<<2
if aP!=0{goto q
}
r: *_u16(a,uint32(l0))=uint16(x)
aQ=g-Y
*_u16(a,uint32(l0)+2)=uint16(aQ)
aR=base.I32_extend16_s(x)
aS=int32(*_i16(a,uint32(l1)))
cr=int32(*_i16(a,uint32(l1)+2))
ac=aR
aT=x
aU=aS
aV=base.I32_extend16_s(aQ)+aR
aW=aS+cr
s:aX=0
if aW<aV{goto t
}
bk=ac
F=aT
ah=aX
ai=aU
u:bl=2
G= *_i32(a,uint32(l1+ai<<(uint(bl)%32)))
aj=l0+bk<<(uint(bl)%32)
H= *_i32(a,uint32(aj))
if ai==1{goto v
}
h=base.I32_div_u_s(H,G+1)
if h<=2{goto w
}
cC=int32(*_i16(a,uint32(l1)+2))
cD=int32(*_i16(a,uint32(l0)+2))
br=cC-cD
al=int32(*_i16(a,uint32(l1)))
if al<=0{goto x
}
bs=4
J=l0+br<<2+bs
bt=0
am=l1+bs
bu=al
y:cE= *_i32(a,uint32(J))
c1=int64(*_u32(a,uint32(am)))
cl=base.I64_extend_i32_u(bt)+c1*base.I64_extend_i32_u(h)
bv=268435455
bw=cE-base.I32_wrap_i64(cl)&bv
*_i32(a,uint32(J))=bw&bv
bx=base.I32_wrap_i64(int64(uint64(cl)>>28))+int32(uint32(bw)>>31)
by=4
bz=bu-1
if bz!=0{J=J+by
bt=bx
am=am+by
bu=bz
goto y
}
bA=bx
z:an=br+al
p=int32(*_i16(a,uint32(l0)))
if an<p{goto A
}
B:if 0<p{goto C
}
if p!=0{goto b
}
D:cH=0
*_u16(a,uint32(l0)+2)=uint16(cH)
b:bG=h+ah
if uint32(H)<uint32((h+1)*G){f=bG
goto a
}
N=aj
O=bG
E:P=int32(*_i16(a,uint32(l1)+2))
bH=int32(*_i16(a,uint32(l1)))
i=P+bH
q=int32(*_i16(a,uint32(l0)+2))
cI=int32(*_i16(a,uint32(l0)))
ap=q+cI
if i<ap{Q=N
goto d
}
if ap<i{f=O
goto a
}
if q<P{goto F
}
aq=P
G:if i<=aq{Q=N
goto d
}
ar=2
j=i
as=l0+(i<<(uint(ar)%32)-q<<(uint(ar)%32))
at=l1+bH<<(uint(ar)%32)
bI=N
H:au=0
if j<=P{r=au
goto f
}
if i<j{r=0
goto f
}
cJ= *_i32(a,uint32(at))
r=cJ
f:if j<=q{s=au
goto g
}
if ap<j{s=au
goto g
}
cK= *_i32(a,uint32(as))
s=cK
g:if uint32(s)<uint32(r){goto I
}
bJ=bI
J:if uint32(r)<uint32(s){goto K
}
t=bJ
L:if s==r{goto M
}
if 0<t{f=O
goto a
}
Q=t
d:k=int32(*_i16(a,uint32(l0)+2))
u=int32(*_i16(a,uint32(l1)+2))
if u<k{goto N
}
bW=u
bX=k
O:v=int32(*_i16(a,uint32(l1)))
if v<=0{goto h
}
az=base.I32_extend16_s(bX)
aA=base.I32_extend16_s(bW)
U=0
if v!=1{goto P
}
b9=U
ca=U
Q:cb=2
cc=ca<<(uint(cb)%32)
cd=4
ce=cc+(l0+(aA-az)<<(uint(cb)%32)+cd)
cV= *_i32(a,uint32(ce))
cW= *_i32(a,uint32(l1+cd+cc))
cf=cV-(b9+cW)
*_i32(a,uint32(ce))=cf&268435455
cg=cf
R:if 0<=cg{goto h
}
aD=2
W=aA<<(uint(aD)%32)+v<<(uint(aD)%32)-az<<(uint(aD)%32)+l0+4
S:cX= *_i32(a,uint32(W))
ch=cX-1
*_i32(a,uint32(W))=ch&268435455
if ch<0{W=W+4
goto S
}
h:aE=int32(*_i16(a,uint32(l0)))
if 0<aE{goto T
}
if aE!=0{goto i
}
j:cZ=0
*_u16(a,uint32(l0)+2)=uint16(cZ)
i:N=Q
O=O+1
goto E
a:return f&65535
m:base.Wasm_trap_unreachable()
for{}
l:ac=b
aT=b
aU=aG
aV=aF
aW=aH
goto s
n:Z=2
aI=b&3
y=l0+b<<(uint(Z)%32)
aJ=aI
U:cm= *_i32(a,uint32(y))
*_i32(a,uint32(y+(g<<(uint(Z)%32)-l<<(uint(Z)%32))))=cm
aK=aJ-1
if aK!=0{y=y-4
aJ=aK
goto U
}
aa=b-aI
goto o
q:base.MemoryFill(m,l0+4,int32(0),aP)
goto r
t:aY=ac
aZ=aX
V:a0=2
n= *_i32(a,uint32(l0+aY<<(uint(a0)%32)))
if n<=a0{goto W
}
cs=int32(*_i16(a,uint32(l1)+2))
ct=int32(*_i16(a,uint32(l0)+2))
a3=cs-ct
ad=int32(*_i16(a,uint32(l1)))
if ad<=0{goto X
}
a4=4
B=l0+a3<<2+a4
a5=0
ae=l1+a4
a6=ad
Y:cu= *_i32(a,uint32(B))
c0=int64(*_u32(a,uint32(ae)))
ck=base.I64_extend_i32_u(a5)+c0*base.I64_extend_i32_u(n)
a7=268435455
a8=cu-base.I32_wrap_i64(ck)&a7
*_i32(a,uint32(B))=a8&a7
a9=base.I32_wrap_i64(int64(uint64(ck)>>28))+int32(uint32(a8)>>31)
ba=4
bb=a6-1
if bb!=0{B=B+ba
a5=a9
ae=ae+ba
a6=bb
goto Y
}
bc=a9
Z:af=a3+ad
o=int32(*_i16(a,uint32(l0)))
if af<o{goto aa
}
ab:if 0<o{goto ac
}
if o!=0{goto c
}
ad:cx=0
*_u16(a,uint32(l0)+2)=uint16(cx)
c:bi=n+aZ
E=int32(*_i16(a,uint32(l0)))
cy=int32(*_i16(a,uint32(l0)+2))
bj=int32(*_i16(a,uint32(l1)))
cz=int32(*_i16(a,uint32(l1)+2))
if bj+cz<E+cy{aY=E
aZ=bi
goto V
}
bk=E
F=E
ah=bi
ai=bj
goto u
W:if n<=0{goto c
}
a1=n
ae:Fn32375(m,l0,l1)
a=m.M
a2=a1-1
if a2!=0{a1=a2
goto ae
}
goto c
X:bc=0
goto Z
aa:ag=bc
C=af<<2+l0+4
bd=af
af:if ag==0{goto c
}
cv= *_i32(a,uint32(C))
be=cv-ag
*_i32(a,uint32(C))=be&268435455
bf=bd+1
if bf<o{ag=int32(uint32(be)>>31)
C=C+4
bd=bf
goto af
}
goto ab
ac:D=o
ag:cw= *_i32(a,uint32(l0+D&65535<<2))
if cw!=0{goto c
}
bg=1
bh=D-bg
*_u16(a,uint32(l0))=uint16(bh)
if bg<base.I32_extend16_s(D){D=bh
goto ag
}
goto ad
v:bm=base.I32_div_u_s(H,G)
*_i32(a,uint32(aj))=H-bm*G
ak=ah+bm
if 0<base.I32_extend16_s(F){goto ah
}
if F&65535!=0{f=ak
goto a
}
ai:cB=0
*_u16(a,uint32(l0)+2)=uint16(cB)
f=ak
goto a
ah:I=F
aj:cA= *_i32(a,uint32(l0+I&65535<<2))
if cA!=0{f=ak
goto a
}
bn=1
bo=I-bn
*_u16(a,uint32(l0))=uint16(bo)
if bn<base.I32_extend16_s(I){I=bo
goto aj
}
goto ai
w:if h<=0{goto b
}
bp=h
ak:Fn32375(m,l0,l1)
a=m.M
bq=bp-1
if bq!=0{bp=bq
goto ak
}
goto b
x:bA=0
goto z
A:ao=bA
K=an<<2+l0+4
bB=an
al:if ao==0{goto b
}
cF= *_i32(a,uint32(K))
bC=cF-ao
*_i32(a,uint32(K))=bC&268435455
bD=bB+1
if bD<p{ao=int32(uint32(bC)>>31)
K=K+4
bB=bD
goto al
}
goto B
C:L=p
am:cG= *_i32(a,uint32(l0+L&65535<<2))
if cG!=0{goto b
}
bE=1
bF=L-bE
*_u16(a,uint32(l0))=uint16(bF)
if bE<base.I32_extend16_s(L){L=bF
goto am
}
goto D
F:aq=q
goto G
I:bJ=1
goto J
K:t= -1
goto L
M:bK=4
bL=j-1
if bL<=aq{Q=t
goto d
}
j=bL
as=as-bK
at=at-bK
bI=t
goto H
an:base.Wasm_trap_unreachable()
for{}
N:av=k-u
c=int32(*_i16(a,uint32(l0)))
bM=av+c
if 128<bM{goto an
}
if c<=0{goto k
}
if c&3==0{goto ao
}
aw=2
bN=c&3
R=l0+c<<(uint(aw)%32)
bO=bN
ap:cL= *_i32(a,uint32(R))
*_i32(a,uint32(R+(k<<(uint(aw)%32)-u<<(uint(aw)%32))))=cL
bP=bO-1
if bP!=0{R=R-4
bO=bP
goto ap
}
ax=c-bN
aq:if uint32(c)<4{goto k
}
ay=2
e=ax<<(uint(ay)%32)+l0-12
bQ=ax+4
ar:S=e+(k<<(uint(ay)%32)-u<<(uint(ay)%32))
bR=12
cM= *_i32(a,uint32(e+bR))
*_i32(a,uint32(S+bR))=cM
bS=8
cN= *_i32(a,uint32(e+bS))
*_i32(a,uint32(S+bS))=cN
T=4
cO= *_i32(a,uint32(e+T))
*_i32(a,uint32(S+T))=cO
cP= *_i32(a,uint32(e))
*_i32(a,uint32(S))=cP
bT=bQ-T
if T<bT{e=e-16
bQ=bT
goto ar
}
k:bU=av<<2
if bU!=0{goto as
}
at:bV=k-av
*_u16(a,uint32(l0)+2)=uint16(bV)
*_u16(a,uint32(l0))=uint16(bM)
cQ=int32(*_u16(a,uint32(l1)+2))
bW=cQ
bX=bV
goto O
ao:ax=c
goto aq
as:base.MemoryFill(m,l0+4,int32(0),bU)
goto at
P:bY=2
bZ=8
w=aA<<(uint(bY)%32)-az<<(uint(bY)%32)+l0+bZ
V=l1+bZ
b0=U
b1=U
au:b2=4
b3=w-b2
cR= *_i32(a,uint32(b3))
cS= *_i32(a,uint32(V-b2))
b4=cR-(b0+cS)
b5=268435455
*_i32(a,uint32(b3))=b4&b5
cT= *_i32(a,uint32(w))
cU= *_i32(a,uint32(V))
b6=31
aB=cT-(cU+int32(uint32(b4)>>(uint(b6)%32)))
*_i32(a,uint32(w))=aB&b5
b7=int32(uint32(aB)>>(uint(b6)%32))
b8=8
aC=b1+2
if v&32766!=aC{w=w+b8
V=V+b8
b0=b7
b1=aC
goto au
}
if v&1==0{cg=aB
goto R
}
b9=b7
ca=aC
goto Q
T:X=aE
av:cY= *_i32(a,uint32(l0+X&65535<<2))
if cY!=0{goto i
}
ci=1
cj=X-ci
*_u16(a,uint32(l0))=uint16(cj)
if ci<base.I32_extend16_s(X){X=cj
goto av
}
goto j
goto j
}
func Fn33362(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,ar,d,r,i,as,at,au,av,A,B,C,e,s,b,j int32
var D,k,l,E,t,F,G,c,aw,H,I,ax,ay,J,u,K int32
var az,aA,aB,L,aC,aD,N,aE,O,aF,aG,aH,aI,P,Q,R int32
var S,T,U,V,W,X,aJ,Y,Z,aa,ab,v,w,n,ac,ad int32
var ae,af,ag,ah,ai,aK,aj,ak,al,x,am,an,ao,ap,f,aL int32
var g,h,o,p,y,q,aM,aN,aO,aq int32
z=0
ar=m.G0
d=ar-80
m.G0=d
if z<l2{goto e
}
aq=l0
f:m.G0=d+80
return aq
e:r=l0
i=z
g:as= *_i32(a,uint32(l3))
at= *_i32(a,uint32(as)+12)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l3,1,l2<<1,d+16,64,d+12)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
A= *_i32(a,uint32(d)+12)
if A<=15{goto h
}
C=A
e=au
i:if l2<=i{goto j
}
s=r
b=e
j=i
k:D=1
k=j+D
l=int32(*_u16(a,uint32(l1+j<<(uint(D)%32))))
if l&64512!=55296{goto b
}
if l2==k{goto b
}
E=int32(*_u16(a,uint32(l1+k<<1)))
if E&64512!=56320{goto b
}
t=l<<10+E-56613888
F=j+2
l:if 4294946304<=uint32(s-40960){goto m
}
G=s&-128|80
n:c=t-G
if-80<=c{goto o
}
if 4294956628<=uint32(c){goto p
}
Y=0
Z=Y-c
aa=253
ab=base.I32_div_u_s(Z,aa)
v=Z-ab*aa
if v!=0{goto q
}
w=3
r:n=ab+base.B2i32(v!=0)
if 4294774510<=uint32(c){goto s
}
*_u8(a,uint32(b)+3)=uint8(w)
aj=3
*_u8(a,uint32(b))=uint8(aj)
ak=253
al=base.I32_div_u_s(n,ak)
x=n-al*ak
if x!=0{goto t
}
am=aj
u: *_u8(a,uint32(b)+2)=uint8(am)
an=0
ao=base.I32_rem_u_s((al+base.B2i32(x!=an))&65535,int32(253))
if ao!=0{goto v
}
ap=3
w: *_u8(a,uint32(b)+1)=uint8(ap)
x:f=b+4
a:g=f
h=F
o=t
y:if l2<=h{p=o
y=g
q=h
goto d
}
if uint32(g)<=uint32(C+e-4){s=o
b=g
j=h
goto k
}
p=o
y=g
q=h
d:aM= *_i32(a,uint32(l3))
aN= *_i32(a,uint32(aM)+8)
m.T0[aN].(func(*base.Module,int32,int32,int32))(m,l3,e,y-e)
a=m.M
aO=m.ExcPending
if aO!=0{goto c
}
if q<l2{r=p
i=q
goto g
}
aq=p
goto f
c:return 0
h:B=64
*_i32(a,uint32(d)+12)=B
C=B
e=d+16
goto i
j:p=r
y=e
q=i
goto d
z:aL=2
*_u8(a,uint32(b))=uint8(aL)
g=b+1
h=k
o=0
goto y
b:if l==65534{goto z
}
t=l
F=k
goto l
m:G=30292
goto n
o:if c<=80{goto A
}
if uint32(c)<=10667{goto B
}
J=253
u=base.I32_div_u_s(c,J)
K=c-u*J+3
if uint32(c)<=192785{goto C
}
*_u8(a,uint32(b)+3)=uint8(K)
aD=255
*_u8(a,uint32(b))=uint8(aD)
N=253
aE=base.I32_rem_u_s(u,N)
O=3
aF=aE+O
*_u8(a,uint32(b)+2)=uint8(aF)
aG=base.I32_div_u_s(c,int32(64009))
aH=base.I32_rem_u_s(aG&65535,N)
aI=aH+O
*_u8(a,uint32(b)+1)=uint8(aI)
goto x
A:aw=c-127
*_u8(a,uint32(b))=uint8(aw)
f=b+1
goto a
B:H=253
I=base.I32_div_u_s(c&65535,H)
ax=I-46
*_u8(a,uint32(b))=uint8(ax)
ay=c-I*H+3
*_u8(a,uint32(b)+1)=uint8(ay)
f=b+2
goto a
C: *_u8(a,uint32(b)+2)=uint8(K)
az=base.I32_div_u_s(c,int32(64009))
aA=az-4
*_u8(a,uint32(b))=uint8(aA)
aB=base.I32_rem_u_s(u&65535,int32(253))
L=3
aC=aB+L
*_u8(a,uint32(b)+1)=uint8(aC)
f=b+L
goto a
p:P=0
Q=P-c
R=65535
S=253
T=base.I32_div_u_s(Q&R,S)
U=Q-T*S
V=U&R
if V!=0{goto D
}
W=3
E: *_u8(a,uint32(b)+1)=uint8(W)
if V!=0{goto F
}
X=0
G:aJ=X-T+49
*_u8(a,uint32(b))=uint8(aJ)
f=b+2
goto a
D:W=P-U
goto E
F:X= -1
goto G
q:w=Y-v
goto r
s: *_u8(a,uint32(b)+2)=uint8(w)
ac=65535
ad=253
ae=base.I32_div_u_s(n&ac,ad)
af=n-ae*ad
ag=af&ac
if ag!=0{goto H
}
ah=3
I: *_u8(a,uint32(b)+1)=uint8(ah)
if ag!=0{goto J
}
ai=0
K:aK=ai-ae+7
*_u8(a,uint32(b))=uint8(aK)
f=b+3
goto a
H:ah=0-af
goto I
J:ai= -1
goto K
t:am=0-x
goto u
v:ap=an-ao
goto w
}
func Fn33867(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var L,N,O,b,P,Q,R,c,S,T,U,t,V,g,u,v int32
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,i,w,aj int32
var x,n,y,ak,o,p,al,am,an,ao,ap,d,aq,ar,as,at int32
var au,av,aw,ax,ay,az,z,aA,q,aB,aC,aD,A,aE,B,C int32
var aF,aG,aH,aI,aJ,aK,aL,D,E,aM,h,F,G,aN,aO,aP int32
var r,H,aQ,j,e,aR,f,aS,s,aT,k,aU,I,J,aV,l int32
var aW,aX,K int32
var aY int64
_,_,_,_,_,_,_,_,_,_,_,_=T,Z,ae,ag,am,ao,au,aw,aF,aH,aK,aW
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
b=O-160
m.G0=b
P= *_i32(a,uint32(l4))
if P<=0{goto j
}
K= -1
k:m.G0=b+160
return K
i:base.Wasm_trap_unreachable()
for{}
j:Q=2
*_u16(a,uint32(b)+92)=uint16(Q)
*_i32(a,uint32(b)+88)=26254004
if l2|l3!=0{goto l
}
m:if l0==0{goto e
}
c=Fn15043(m,l0,25862280,25838992,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if c!=0{goto n
}
d=Fn15043(m,l0,25862280,25880016,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if d==0{goto e
}
switch l1-6{case 0:goto o
case 1:goto p
default:}
*_i32(a,uint32(l4))=16
l= -1
c:aW=Fn35521(m,b+88)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
K=l
goto k
l:Fn35555(m,b+88,l2,l3)
a=m.M
R=m.ExcPending
if R==0{goto m
}
a:return 0
b: *_i32(a,uint32(b)+20)=l2
r=b+88
H=b+20
aQ= *_i32(a,uint32(r)+8)
j=int32(*_i16(a,uint32(r)+4))
if j<0{goto q
}
e=j>>5
r:aR= *_i32(a,uint32(l4))
if aR<=0{goto s
}
I=e
t:J=I
u:aV= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+4)=aV
l=J
goto c
v:E=b+88
aM=m.G0
h=aM-16
m.G0=h
F= *_i32(a,uint32(c)+112)
if F!=0{goto w
}
x:Fn35503(m,E)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
y:m.G0=h+16
goto b
e: *_i32(a,uint32(l4))=16
l= -1
goto c
n:switch l1{case 0:goto v
case 1:goto z
case 2:goto A
case 3:goto B
case 4:goto C
case 5:goto D
default:}
*_i32(a,uint32(l4))=16
l= -1
goto c
D:ai=2
*_u16(a,uint32(b)+28)=uint16(ai)
*_i32(a,uint32(b)+24)=26254004
i=c+98
if i==0{goto E
}
aj=int32(*_u16(a,uint32(i)))
if aj==0{goto F
}
x=0
n=c+100
G:y=x+1
ak=int32(*_u16(a,uint32(n)))
if ak!=0{x=y
n=n+2
goto G
}
o=y
p=i
f: *_i32(a,uint32(b)+156)=o
*_i32(a,uint32(b)+152)=p
aY= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+8)=aY
Fn35561(m,b+24,b+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn35529(m,b+88,b+24)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn35521(m,b+24)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
C:ab= *_i32(a,uint32(c))
ac= *_i32(a,uint32(ab)+216)
m.T0[ac].(func(*base.Module,int32,int32))(m,b+24,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn35529(m,b+88,b+24)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn35521(m,b+24)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
B:Z=Fn31949(m,c,b+88)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
A:t=b+88
V=m.G0
g=V-16
m.G0=g
u= *_i32(a,uint32(c)+112)
if u!=0{goto H
}
I:Fn35503(m,t)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
J:m.G0=g+16
goto b
z:T=Fn31947(m,c,b+88)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
H: *_i32(a,uint32(g)+12)=0
v=1
Fn32451(m,u+752,v,v,t,g+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(g)+12)
if X<=0{goto J
}
goto I
E:w=0
o=w
p=w
goto f
F:o=0
p=i
goto f
p:ay= *_i32(a,uint32(d))
az= *_i32(a,uint32(ay)+152)
z=m.T0[az].(func(*base.Module,int32)int32)(m,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if z<=0{goto b
}
q=0
K:aB= *_i32(a,uint32(d))
aC= *_i32(a,uint32(aB)+156)
m.T0[aC].(func(*base.Module,int32,int32,int32))(m,b+24,d,q)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
A=0
aE= *_i32(a,uint32(b)+32)
B=int32(*_i16(a,uint32(b)+28))
if B<A{goto L
}
C=B>>5
M:aF=Fn35560(m,b+88,b+24,A,C)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn35521(m,b+24)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=59
*_u16(a,uint32(b)+24)=uint16(aJ)
aK=Fn35502(m,b+88,b+24,0,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
D=q+1
if z!=D{q=D
goto K
}
goto b
o:ar= *_i32(a,uint32(d))
as= *_i32(a,uint32(ar)+192)
m.T0[as].(func(*base.Module,int32,int32))(m,b+24,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn35529(m,b+88,b+24)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn35521(m,b+24)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
L:C=aE
goto M
w:G=0
*_i32(a,uint32(h)+12)=G
Fn32451(m,F+752,1,G,E,h+12)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(h)+12)
if aO<=0{goto y
}
goto x
q:e=aQ
goto r
s:if l3<0{goto g
}
if j&1!=0{goto g
}
f= *_i32(a,uint32(H))
if l3==0{goto h
}
if f!=0{goto h
}
g: *_i32(a,uint32(l4))=1
J=e
goto u
h:if e<=0{k=f
goto d
}
if l3<e{k=f
goto d
}
aS= *_i32(a,uint32(r)+16)
if j&2!=0{goto N
}
s=aS
O:if s==f{k=f
goto d
}
Fn35776(m,f,s,e)
a=m.M
aT= *_i32(a,uint32(H))
k=aT
d:aU=Fn35780(m,k,l3,e,l4)
a=m.M
I=aU
goto t
N:s=b+94
goto O
}
func Fn35020(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,t,O,b,P,k,u,v,w,x,Q,y,d,z,l,A int32
var n,c,B,o,p,f,C,g,e,D,R,E,S,T,F,U int32
var h,V,G,W,X,H,Y,Z,aa,ab,ac,I,ad,J,ae,q int32
var i,r,K,L,N,s,af,ag int32
j=0
t= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(t){goto c
}
O=int32(*_u8(a,uint32(l0)+36))
b= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(b)+60)
k=t
u=P
j:v=1
*_i32(a,uint32(l1))=k+v
w=int32(*_u8(a,uint32(k)))
x=int32(*_i8(a,uint32(l0)+36))
Q=x+v
*_u8(a,uint32(l0)+36)=uint8(Q)
*_u8(a,uint32(x+(l0+37)))=uint8(w)
y=int32(*_i8(a,uint32(w)+uint32(_consts[87])))
if y==0{goto k
}
d=u<<5+y
z=0
l=74
A=z
n=z
l:c=(l+n)>>1
if c==A{g=j
goto e
}
B= *_i32(a,uint32(c<<2)+uint32(_consts[88]))
if B<=d{goto m
}
o=c
p=n
n:if o!=p{l=o
A=c
n=p
goto l
}
g=j
e: *_i32(a,uint32(b)+60)=g
d: *_i32(a,uint32(l4))=18
o:q=int32(*_i8(a,uint32(l0)+36))
if q<2{goto c
}
i=base.I32_extend8_s(q-O)
r=base.I32_extend8_s(q-1)
if r<=i{goto p
}
K=i-r
*_u8(a,uint32(l0)+254)=uint8(K)
L=0
N=L-base.I32_extend8_s(K)
if N==L{s=i
goto f
}
base.MemoryCopy(m,l0+222,l0+38,N)
s=i
f:af=1
*_u8(a,uint32(l0)+36)=uint8(af)
ag= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ag-s
c:return
g:switch l3-2{case 0:goto q
case 1:goto r
default:}
e=int32(*_u8(a,uint32(c)+uint32(_consts[89])))
D=base.I32_extend8_s(e)
switch e-1{case 0,1:goto s
case 2,3,4,5,6,7,8,9,10,11,12,13,14:goto t
case 15:goto u
default:}
if e==255{goto b
}
t:ac= *_i32(a,uint32(b)+64)
I=1
ad=int32(*_u16(a,uint32(ac<<(uint(I)%32))+uint32(_consts[90])))
if int32(uint32(ad)>>(uint(D)%32))&I==0{goto b
}
*_u8(a,uint32(b)+48)=uint8(e)
a:J= *_i32(a,uint32(l4))
if J<=0{goto v
}
switch J-18{case 0:goto o
case 1:goto h
default:goto c
}
w: *_i32(a,uint32(b)+60)=0
goto g
x: *_i32(a,uint32(b)+60)=d
if f==0{goto c
}
if f==255{goto d
}
goto g
y:g=d
goto e
k:g=j
goto e
z:f=int32(*_u8(a,uint32(c)+uint32(_consts[91])))
if uint32(f-1)<2{goto w
}
if f!=255{goto A
}
goto y
m:if d<=B{goto z
}
o=l
p=c
goto n
A:C= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(C){goto x
}
k=C
u=d
goto j
h: *_i32(a,uint32(l0)+256)=0
goto c
b: *_i32(a,uint32(l4))=19
goto h
q:if c!=48{goto b
}
goto a
r:h=int32(*_u8(a,uint32(c)+uint32(_consts[92])))
switch h-1{case 0,32:goto i
case 1:goto B
case 2,3,4,5,6,7,8,9,10,11,12,13,14,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31:goto C
case 15:goto D
case 16:goto E
case 33:goto F
default:}
if h==255{goto b
}
C:ab= *_i32(a,uint32(b)+64)
if ab==0{goto b
}
*_u8(a,uint32(b)+51)=uint8(h)
goto a
s:T= *_i32(a,uint32(b)+64)
F=1
U=int32(*_u16(a,uint32(T<<(uint(F)%32))+uint32(_consts[90])))
if int32(uint32(U)>>(uint(D)%32))&F==0{goto b
}
*_u8(a,uint32(b)+50)=uint8(e)
goto a
u:R=int32(*_u8(a,uint32(b)+50))
if R==0{goto d
}
E=int32(*_i8(a,uint32(b)+52))
if E<=1{goto G
}
H:S=2
*_u8(a,uint32(b)+52)=uint8(S)
goto a
G: *_u8(a,uint32(b)+53)=uint8(E)
goto H
F:aa=34
*_u8(a,uint32(b)+50)=uint8(aa)
goto a
i: *_u8(a,uint32(b)+49)=uint8(h)
goto a
B:Z= *_i32(a,uint32(b)+64)
if Z==0{goto b
}
goto i
E:X=int32(*_u8(a,uint32(b)+51))
if X==0{goto d
}
H=int32(*_i8(a,uint32(b)+52))
if H<=1{goto I
}
J:Y=3
*_u8(a,uint32(b)+52)=uint8(Y)
goto a
D:V=int32(*_u8(a,uint32(b)+50))
if V==0{goto d
}
G=int32(*_i8(a,uint32(b)+52))
if G<=1{goto K
}
L:W=2
*_u8(a,uint32(b)+52)=uint8(W)
goto a
K: *_u8(a,uint32(b)+53)=uint8(G)
goto L
I: *_u8(a,uint32(b)+53)=uint8(H)
goto J
v:ae=0
*_u8(a,uint32(l0)+36)=uint8(ae)
return
p:s=r
goto f
}
func Fn35380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aK,aj,aL,ak,I,al,J,A,aM,s,t,am,K,an,L,B int32
var aN,u,v,ao,N,ap,O,C,aO,n,g,D,aq,ar,w,P int32
var b,c,h,as,at,au,o,av,aP,aQ,aw,E,x,Q,p,aR int32
var y,R,ax,ay,az,q,aA,aS,aT,aB,F,z,S,T,U,aC int32
var V,W,X,Y,Z,aa,aD,G,ab,ac,aE,aF,aG,ad,ae,aH int32
var aI,aJ,af,ag,ah,H,ai,r,i,j,k,l,d,e,f,aU int32
aK= *_i32(a,uint32(l0))
aj=int32(*_u16(a,uint32(l0)+16))
if l3&-3==0{n=l1
g=l2
goto b
}
if uint32(aj&65535)<60{goto d
}
aL=int32(*_u16(a,uint32(l0)+136))
if aL==65535{goto d
}
d=l4
e=l5
f=0
a:if e&65535!=0{goto j
}
k:return f&65535
b:if g&65535==0{goto l
}
D=l0+18
aq=l0+aK
ar=aj&65535
w=n
P=g
b=l4
c=l5
h=0
m:as=1
at=w+as
au=P-as
o=int32(*_u8(a,uint32(w)))
if uint32(ar)<=uint32(o){goto n
}
av=int32(*_u16(a,uint32(D+o<<1)))
if av==65534{goto o
}
E=at
x=au
Q=av
p:if Q!=65535{goto q
}
if o!=59{goto r
}
if l3!=2{d=b
e=c
f=h
goto a
}
if h&65535!=0{d=b
e=c
f=h
goto a
}
p=0
aR=int32(*_u16(a,uint32(l0)+136))
if aR!=65535{d=b
e=c
f=p
goto a
}
if x&65535==0{d=b
e=c
f=p
goto a
}
y=E
R=x
s:ax=1
ay=y+ax
az=R-ax
q=int32(*_u8(a,uint32(y)))
if uint32(ar)<=uint32(q){goto t
}
aA=int32(*_u16(a,uint32(D+q<<1)))
if aA==65534{goto u
}
F=ay
z=az
S=aA
v:if S!=65535{goto w
}
if q!=59{goto x
}
if z&65535!=0{y=F
R=z
goto s
}
d=b
e=c
f=p
goto a
d:if l2==0{goto y
}
ak=l2
I=l1
z:al=1
J=I+al
A=ak-al
aM=int32(*_u8(a,uint32(I)))
if aM==59{s=J
t=A
goto e
}
if A&65535!=0{ak=A
I=J
goto z
}
s=J
t=A
e:if l3<2{n=s
g=t
goto b
}
if t&65535==0{goto A
}
am=t
K=s
B:an=1
L=K+an
B=am-an
aN=int32(*_u8(a,uint32(K)))
if aN==59{u=L
v=B
goto f
}
if B&65535!=0{am=B
K=L
goto B
}
u=L
v=B
f:if l3==2{n=u
g=v
goto b
}
if v&65535==0{goto C
}
ao=v
N=u
D:ap=1
O=N+ap
C=ao-ap
aO=int32(*_u8(a,uint32(N)))
if aO==59{n=O
g=C
goto b
}
if C&65535!=0{ao=C
N=O
goto D
}
n=O
g=C
goto b
y:s=l1
t=0
goto e
A:u=s
v=0
goto f
C:n=u
g=0
goto b
l:d=l4
e=l5
f=0
goto a
E:d=j
e=k
f=l
goto a
c:if i&65535!=0{w=r
P=i
b=j
c=k
h=l
goto m
}
goto E
g:if ah==59{d=b
e=c
f=H
goto a
}
if c&65535==0{goto F
}
*_u8(a,uint32(b))=uint8(ah)
ai=1
r=af
i=ag
j=b+ai
k=c-ai
l=H+ai
goto c
n:af=at
ag=au
ah=o
H=h
goto g
o:aP=int32(*_u8(a,uint32(w)+1))
aQ=int32(*_u16(a,uint32(D+o<<9+aP<<1)))
aw=2
E=w+aw
x=P-aw
Q=aQ
goto p
h:aD=int32(*_u8(a,uint32(aq+aa)))
if aD==0{r=X
i=Y
j=b
k=c
l=Z
goto c
}
G=b
ab=c
ac=aa+(aq+1)
aE=Z
aF=aD
G:if ab&65535!=0{goto H
}
ad=G
ae=0
I:aH=1
aI=aE+aH
aJ=int32(*_u8(a,uint32(ac)))
if aJ!=0{G=ad
ab=ae
ac=ac+aH
aE=aI
aF=aJ
goto G
}
r=X
i=Y
j=ad
k=ae
l=aI
goto c
q:X=E
Y=x
Z=h
aa=Q
goto h
i:if c&65535==0{goto J
}
*_u8(a,uint32(b))=uint8(aC)
W=1
r=T
i=U
j=b+W
k=c-W
l=V+W
goto c
r:T=E
U=x
aC=o
V=h
goto i
t:af=ay
ag=az
ah=q
H=p
goto g
u:aS=int32(*_u8(a,uint32(y)+1))
aT=int32(*_u16(a,uint32(D+q<<9+aS<<1)))
aB=2
F=y+aB
z=R-aB
S=aT
goto v
w:X=F
Y=z
Z=p
aa=S
goto h
x:T=F
U=z
aC=q
V=p
goto i
J:r=T
i=U
j=b
k=0
l=V+1
goto c
H: *_u8(a,uint32(G))=uint8(aF)
aG=1
ad=G+aG
ae=ab-aG
goto I
F:r=af
i=ag
j=b
k=0
l=H+1
goto c
j:aU=0
*_u8(a,uint32(d))=uint8(aU)
goto k
}
func Fn35442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,af,ag,ah,ai,aj,ak,al,i,am,P,r,Q,R,l,n int32
var o,p,q,b,k,c,d,e,f,g,h,an,ao,ap,s,S int32
var aq,ar,as,T,U,at,au,V,W,av,aw,t,u,ax,ay,az int32
var aA,X,aB,Y,Z,aC,aD,aE,aF,aa,aG,v,w,x,y,ab int32
var ac,aH,aI,ad,aJ,aK,ae,aL,z,A,B,C,D,E,F,G int32
var H,I,J,K,L,N,O int32
j=0
af= *_i32(a,uint32(l0)+24)
ag= *_i32(a,uint32(l0)+48)
if af|ag!=0{goto a
}
ah=int32(*_u8(a,uint32(l0)+20))
if ah&1!=0{goto a
}
ai= *_i32(a,uint32(l0)+16)
aj=Fn35439(m,l0,ai+l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto h
}
if aj==0{goto a
}
al= *_i32(a,uint32(l1))
i= *_i32(a,uint32(l0)+8)
am= *_i32(a,uint32(i))
j:switch l3{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
default:goto j
}
a:return
h:return
b:b=am
k=q
c=j
d=al
e=l
f=n
g=o
h=p
c:switch k{case 0:goto o
case 1:goto p
case 2:goto q
default:}
if d<b{goto r
}
if d<=b{goto s
}
aF= *_i32(a,uint32(l0)+28)
aa=2
*_i32(a,uint32(aF+c<<(uint(aa)%32)))=b
aG= *_i32(a,uint32(i+f<<(uint(aa)%32)))
v=aG
w=d
x=g
y=f+1
i:b=v
k=1
c=c+1
d=w
g=x
h=y
goto c
m:R=1
l=j
n=R
o=R
p=j
q=3
goto b
l:Q=1
l=Q
n=j
o=j
p=Q
q=2
goto b
n:r=1
l=j
n=j
o=r
p=r
q=r
goto b
k:P=1
l=P
n=P
o=j
p=j
q=0
goto b
e:b=J
k=3
c=K
d=L
f=N
g=O
goto c
f:b=E
k=2
c=F
d=G
e=H
h=I
goto c
g:b=z
k=0
c=A
d=B
e=C
f=D
goto c
d:ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(ad+c<<2))=1114112
*_i32(a,uint32(l0)+28)=i
*_i32(a,uint32(l0)+8)=ad
*_i32(a,uint32(l0)+16)=c+1
aJ= *_i32(a,uint32(l0)+32)
aK= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+32)=aK
*_i32(a,uint32(l0)+12)=aJ
ae= *_i32(a,uint32(l0)+36)
if ae==0{goto a
}
Fn34280(m,ae)
a=m.M
aL=m.ExcPending
if aL!=0{goto h
}
*_i64(a,uint32(l0)+36)=0
goto a
s:if b==1114112{goto d
}
ab=1
ac=2
aH= *_i32(a,uint32(l1+g<<(uint(ac)%32)))
aI= *_i32(a,uint32(i+f<<(uint(ac)%32)))
E=aI
F=c
G=aH
H=g+ab
I=f+ab
goto f
q:if b<d{goto t
}
if d<b{goto u
}
if b==1114112{goto d
}
Y=1
Z=2
aC= *_i32(a,uint32(l1+e<<(uint(Z)%32)))
aD= *_i32(a,uint32(i+h<<(uint(Z)%32)))
J=aD
K=c
L=aC
N=h+Y
O=e+Y
goto e
p:if b<d{goto v
}
if d<b{goto w
}
if b==1114112{goto d
}
aw= *_i32(a,uint32(l0)+28)
t=2
*_i32(a,uint32(aw+c<<(uint(t)%32)))=b
u=1
ax= *_i32(a,uint32(l1+g<<(uint(t)%32)))
ay= *_i32(a,uint32(i+h<<(uint(t)%32)))
z=ay
A=c+u
B=ax
C=g+u
D=h+u
goto g
o:if b<d{goto x
}
if d<b{goto y
}
if b==1114112{goto d
}
ap= *_i32(a,uint32(l0)+28)
s=2
*_i32(a,uint32(ap+c<<(uint(s)%32)))=b
S=1
aq= *_i32(a,uint32(l1+e<<(uint(s)%32)))
ar= *_i32(a,uint32(i+f<<(uint(s)%32)))
v=ar
w=aq
x=e+S
y=f+S
goto i
x:an= *_i32(a,uint32(i+f<<2))
E=an
F=c
G=d
H=e
I=f+1
goto f
y:ao= *_i32(a,uint32(l1+e<<2))
J=b
K=c
L=ao
N=f
O=e+1
goto e
v:as= *_i32(a,uint32(l0)+28)
T=2
*_i32(a,uint32(as+c<<(uint(T)%32)))=b
U=1
at= *_i32(a,uint32(i+h<<(uint(T)%32)))
J=at
K=c+U
L=d
N=h+U
O=g
goto e
w:au= *_i32(a,uint32(l0)+28)
V=2
*_i32(a,uint32(au+c<<(uint(V)%32)))=d
W=1
av= *_i32(a,uint32(l1+g<<(uint(V)%32)))
E=b
F=c+W
G=av
H=g+W
I=h
goto f
t:az= *_i32(a,uint32(i+h<<2))
z=az
A=c
B=d
C=e
D=h+1
goto g
u:aA= *_i32(a,uint32(l0)+28)
X=2
*_i32(a,uint32(aA+c<<(uint(X)%32)))=d
aB= *_i32(a,uint32(l1+e<<(uint(X)%32)))
v=b
w=aB
x=e+1
y=h
goto i
r:aE= *_i32(a,uint32(l1+g<<2))
z=b
A=c
B=aE
C=g+1
D=f
goto g
}
func Fn37352(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,ae,af,ag,ah,h,ai,aj,c,ak,al,e,am,an,ao,ap int32
var r,F,aq,d,s,G,ar,t,u,as,H,I,J,K,at,v int32
var au,l,L,N,O,P,b,av,w,aw,Q,n,ax,ay,x,az int32
var aA,aB,aC,y,R,S,z,i,aD,aE,o,aF,A,aG,aH,aI int32
var aJ,T,aK,f,aL,aM,B,aN,U,C,V,W,aO,aP,aQ,aR int32
var aS,X,Y,aT,aU,Z,aa,aV,D,aW,ab,aX,aY,aZ,a0,ac int32
var a1,j,a2,a3,a4,a5,a6,a7,ad,a8,a9,k,p,ba,g,bb int32
var E,bc,bd,be,bf int32
var bg float64
_,_=aR,a5
q=0
ae=m.G0
af=m.G4
if ae-af<65536{goto p
}
ag=m.G0
m.G0=ag-32
if l1!=2{goto q
}
h=Fn16150(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+8)
if aj!=0{E=q
goto f
}
c=Fn16153(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l0)+8)
if al!=0{g=q
goto c
}
e=Fn16163(m,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if e==0{goto r
}
r=0
if l0==r{d=r
goto g
}
F= *_i32(a,uint32(l0)+12)
if F==0{d=r
goto g
}
aq= *_i32(a,uint32(F)+100)
d=aq
g:if d==0{goto s
}
if h==0{g=e
goto c
}
if h==0{goto t
}
H=Fn37997(m,h)
a=m.M
I=0
if I<H{goto u
}
J=I
v:K=J
w:if K==0{g=e
goto c
}
at= *_i32(a,uint32(d)+88)
v=Fn16239(m,at,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if v==0{g=e
goto c
}
l= *_i32(a,uint32(l0)+12)
L= *_i32(a,uint32(l)+72)
N= *_i32(a,uint32(l)+68)
O= *_i32(a,uint32(l)+4)
P= *_i32(a,uint32(l))
b=Fn37140(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if b==0{goto x
}
if d==0{goto d
}
if b==0{goto d
}
*_i32(a,uint32(b)+36)=1
Q=0
*_i32(a,uint32(b)+28)=Q
n= *_i32(a,uint32(d)+240)
if n==Q{goto h
}
ax=int32(*_u8(a,uint32(n)+44))
if ax&2==0{goto h
}
ay= *_i32(a,uint32(n)+32)
*_i32(a,uint32(b)+24)=ay
*_i32(a,uint32(n)+32)=b
d:if c==0{goto i
}
az= *_i32(a,uint32(c))
if az<=0{goto i
}
if c!=0{goto y
}
z:y= *_i32(a,uint32(l0)+12)
R=0
*_i32(a,uint32(y)+72)=R
S= *_i32(a,uint32(c))
*_i32(a,uint32(y)+68)=S
if R<S{goto A
}
k=y
B: *_i32(a,uint32(k)+72)=L
*_i32(a,uint32(k)+68)=N
*_i32(a,uint32(k)+4)=O
*_i32(a,uint32(k))=P
j:Fn16141(m,v)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g=e
c:if c==0{E=g
goto f
}
Fn16157(m,c)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
E=g
f:if h!=0{goto C
}
k:Fn16145(m,l0,E)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
l:bf=m.G0
m.G0=bf+32
return
p:base.Wasm_trap_unreachable()
for{}
q:Fn16139(m,l0,12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if l0==0{goto l
}
*_i32(a,uint32(l0)+8)=12
goto l
a:return
r:an= *(*int32)(unsafe.Add(a,_consts[93]))
ao= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[ao].(func(*base.Module,int32,int32,int32))(m,an,9775949,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=0
goto c
s:s=0
if l0==s{t=s
goto m
}
G= *_i32(a,uint32(l0)+12)
if G==0{t=s
goto m
}
ar= *_i32(a,uint32(G)+100)
t=ar
m:u=0
Fn37099(m,t,u,u,9775679,u)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
g=e
goto c
t:K=0
goto w
u:J=H
goto v
x:w=0
Fn37099(m,d,w,w,9776017,w)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto j
h:x= *_i32(a,uint32(d)+244)
*_i32(a,uint32(b)+24)=x
if x!=0{goto D
}
E: *_i32(a,uint32(d)+244)=b
goto d
D: *_i32(a,uint32(x)+28)=b
goto E
i:p= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(p)+72)=L
*_i32(a,uint32(p)+68)=N
*_i32(a,uint32(p)+4)=O
*_i32(a,uint32(p))=P
goto j
y:aA= *_i32(a,uint32(c)+8)
aB= *_i32(a,uint32(c))
Fn16135(m,aA,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto z
A:z=q
F:i= *_i32(a,uint32(l0)+12)
aD= *_i32(a,uint32(i)+72)
*_i32(a,uint32(i)+72)=aD+1
aE= *_i32(a,uint32(c)+8)
o= *_i32(a,uint32(aE+z<<2))
*_i32(a,uint32(i)+4)=o
aF= *_i32(a,uint32(o)+4)
if aF!=18{T=o
goto n
}
A= *_i32(a,uint32(o))
if A!=0{goto G
}
H:aH= *(*int32)(unsafe.Add(a,_consts[93]))
aI= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aI].(func(*base.Module,int32,int32,int32))(m,aH,9812709,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
o:ad=z+1
a8= *_i32(a,uint32(c))
if ad<a8{z=ad
goto F
}
a9= *_i32(a,uint32(l0)+12)
k=a9
goto B
n:aK= *_i32(a,uint32(T)+32)
*_i32(a,uint32(i))=aK
f=Fn16244(m,v,i)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if f==0{goto o
}
aM= *_i32(a,uint32(f))
switch aM-1{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
default:}
b:Fn16142(m,f)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto o
G:aG= *_i32(a,uint32(A)+4)
if aG==1{T=A
goto n
}
goto H
e:a2=Fn15353(m,j,8711854,8785022)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(j)+36)=a2
a4= *_i32(a,uint32(e)+4)
a5=Fn16161(m,a4,j)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
L:a0= *_i32(a,uint32(f)+24)
ac=Fn15383(m,b,0,8850815,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if ac==0{goto b
}
j=ac
goto e
K:bg= *_f64(a,uint32(f)+16)
D=Fn16152(m,bg)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ab=Fn15383(m,b,0,8680183,D)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if D!=0{goto M
}
N:if ab!=0{j=ab
goto e
}
goto b
J:aU= *_i32(a,uint32(f)+8)
if aU!=0{goto O
}
Z=9844351
P:aa=Fn15383(m,b,0,8767399,Z)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aa!=0{j=aa
goto e
}
goto b
I:B= *_i32(a,uint32(f)+4)
if B==0{goto b
}
aN= *_i32(a,uint32(B))
if aN<=0{goto b
}
U=0
C=U
V=B
W=U
Q:aO= *_i32(a,uint32(e)+4)
aP= *_i32(a,uint32(V)+8)
aQ= *_i32(a,uint32(aP+C))
aR=Fn16160(m,aO,aQ)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
X=W+1
Y= *_i32(a,uint32(f)+4)
aT= *_i32(a,uint32(Y))
if X<aT{C=C+4
V=Y
W=X
goto Q
}
goto b
O:Z=8879606
goto P
M:aY= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[aY].(func(*base.Module,int32))(m,D)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto N
C:bc= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[bc].(func(*base.Module,int32))(m,h)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto k
goto k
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
