//go:build !arm64 && !amd64

package p160
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p159"
"unsafe"
)
func Fn215(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,b,t,u,v,w,x,y,z,A,B,C,D,E,F,G int32
var H,I,J,K,L,N,O,d,P,Q,R,e,S,T,U,V int32
var f,W,g,X,Y,h,Z,aa,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,ak,al,am,an,ao,ap,aq,ar,as,c,at,i,j,au,av int32
var aw int32
var k,l,n,o,p,q,r,ax,ay,az,aA,aB,aC,aD,aE int64
_=at
s=m.G0
b=s-16
m.G0=b
t=Fn13254(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=t
k= *_i64(a,uint32(l1))
if k== -9999999{goto d
}
Fn11550(m,l0,8683995,4,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e:l= *_i64(a,uint32(l1)+8)
if l== -9999999{goto f
}
Fn11550(m,l0,8823017,5,l)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
g:n= *_i64(a,uint32(l1)+16)
if n== -9999999{goto h
}
Fn11550(m,l0,8424562,3,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i:o= *_i64(a,uint32(l1)+24)
if o== -9999999{goto j
}
Fn11550(m,l0,8635366,4,o)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k:p= *_i64(a,uint32(l1)+32)
if p== -9999999{goto l
}
Fn11550(m,l0,8886264,6,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
m:q= *_i64(a,uint32(l1)+40)
if q== -9999999{goto n
}
Fn11550(m,l0,9005990,6,q)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o:r= *_i64(a,uint32(l1)+48)
if r== -9999999{goto p
}
Fn11553(m,l0,8725617,8,base.F64_div(base.F64_convert_i64_s(r),float64(1e+06)))
a=m.M
I=m.ExcPending
if I!=0{goto a
}
q:Fn213(m,l0,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn378(m,l2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1)+212)
Fn11552(m,l0,8929644,12,base.B2i32(L!=0))
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(l1)+212)
if O==0{goto b
}
d= *_i32(a,uint32(l1)+216)
if d== -9999999{goto r
}
Fn11550(m,l0,8916323,9,base.I64_extend_i32_u(d))
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
s:R= *_i32(a,uint32(l1)+216)
switch R-1{case 0:goto t
case 1:goto u
case 2:goto v
default:}
b:af= *_i32(a,uint32(l1)+196)
if af!=0{goto w
}
x:Fn369(m,l1)
a=m.M
aw=m.ExcPending
if aw==0{m.G0=b+16
return
}
a:return
d:Fn11552(m,l0,8683995,4,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto e
f:Fn11552(m,l0,8823017,5,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto g
h:Fn11552(m,l0,8424562,3,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto i
j:Fn11552(m,l0,8635366,4,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto k
l:Fn11552(m,l0,8886264,6,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto m
n:Fn11552(m,l0,9005990,6,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto o
p:Fn11552(m,l0,8725617,8,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto q
r:Fn11552(m,l0,8916323,9,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto s
u:h= *_i32(a,uint32(l1)+56)
if h== -9999999{goto y
}
Fn11550(m,l0,8926399,4,base.I64_extend_i32_s(h))
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
z:ab= *_i32(a,uint32(l1)+68)
Fn11552(m,l0,8465352,6,base.B2i32(ab!=0))
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1)+60)
Fn11555(m,l0,8682071,7,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
v:f= *_i32(a,uint32(l1)+60)
if f!=0{goto A
}
B:g= *_i32(a,uint32(l1)+64)
if g==0{goto b
}
X= *_i32(a,uint32(g))
Fn11555(m,l0,9019935,5,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
t:e= *_i32(a,uint32(l1)+56)
if e== -9999999{goto C
}
Fn11550(m,l0,8926399,4,base.I64_extend_i32_s(e))
a=m.M
T=m.ExcPending
if T!=0{goto a
}
D:U= *_i32(a,uint32(l1)+68)
Fn11552(m,l0,8465352,6,base.B2i32(U!=0))
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
C:Fn11552(m,l0,8926399,4,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto D
A:Fn11555(m,l0,8682071,7,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto B
y:Fn11552(m,l0,8926399,4,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto z
w:ag=Fn13254(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=ag
ax= *_i64(a,uint32(l1)+72)
Fn11550(m,b,8683995,4,ax)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
ay= *_i64(a,uint32(l1)+80)
Fn11550(m,b,8823017,5,ay)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
az= *_i64(a,uint32(l1)+88)
Fn11550(m,b,8424562,3,az)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
aA= *_i64(a,uint32(l1)+96)
Fn11550(m,b,8635366,4,aA)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
aB= *_i64(a,uint32(l1)+104)
Fn11550(m,b,8886264,6,aB)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
aC= *_i64(a,uint32(l1)+112)
Fn11550(m,b,9005990,6,aC)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l1)+168)
if ao!=0{goto E
}
F:aq= *_i32(a,uint32(l1)+172)
if aq==0{goto c
}
ar= *_i32(a,uint32(l1)+152)
if ar!=1{goto c
}
aE= *_i64(a,uint32(l1)+160)
Fn11550(m,b,8529077,8,aE)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c:c= *_i32(a,uint32(l1)+136)
if c!=0{goto G
}
H:Fn11557(m,l0,8876573,8,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto x
E:aD=int64(*_i32(a,uint32(l1)+128))
Fn11550(m,b,8424465,7,aD)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto F
G:at=base.B2i32(c==1)
if c==1{goto I
}
i=8822909
J:if c==1{goto K
}
j=17
L:Fn11552(m,b,i,j,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto H
I:i=8822890
goto J
K:j=18
goto L
}
func Fn355(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var S,T,U,b,V,c,W,X,Y,h,Z,aa,i,ab,e,j int32
var ac,ad,k,ae,af,l,ag,ah,n,ai,o,aj,p,ak,al,q int32
var am,r,an,ao,f,ap,s,t,aq,u,v,ar,w,as,at,x int32
var au,y int32
var d,z,av,aw,ax,ay,az,aA,aB,A,B,C,D,aC,E,F int64
var aD,G,H,aE,I,J,aF,K,L,aG,N,O,aH,aI,aJ,aK int64
var aL,aM,g,P,aN,aO,Q,R int64
if l2&1!=0{goto c
}
S= *_i32(a,uint32(l0)+188)
if S==0{goto c
}
T= *_i32(a,uint32(l0)+184)
if T!=0{goto c
}
d=0
*_i64(a,uint32(l0)+48)=d
*_i64(a,uint32(l0)+40)=d
*_i64(a,uint32(l0)+32)=d
*_i64(a,uint32(l0)+24)=d
c:z= *_i64(a,uint32(l0))
if z!= -9999999{goto b
}
av= *_i64(a,uint32(l0)+8)
if av!= -9999999{goto b
}
aw= *_i64(a,uint32(l0)+16)
if aw!= -9999999{goto b
}
ax= *_i64(a,uint32(l0)+24)
if ax!= -9999999{goto b
}
ay= *_i64(a,uint32(l0)+32)
if ay!= -9999999{goto b
}
az= *_i64(a,uint32(l0)+40)
if az== -9999999{goto i
}
b:aA= *_i64(a,uint32(l0)+48)
if aA== -9999999{goto j
}
k:if z== -9999999{goto d
}
l:aC= *_i64(a,uint32(l0)+8)
if aC== -9999999{goto m
}
n:aD= *_i64(a,uint32(l0)+16)
if aD== -9999999{goto o
}
p:aE= *_i64(a,uint32(l0)+24)
if aE== -9999999{goto q
}
r:aF= *_i64(a,uint32(l0)+32)
if aF== -9999999{goto s
}
t:aG= *_i64(a,uint32(l0)+40)
if aG== -9999999{goto u
}
v:U= *_i32(a,uint32(l0)+64)
if U!=0{goto e
}
b= *_i32(a,uint32(l1)+64)
if b==0{goto w
}
if l2&2!=0{f=b
goto f
}
V= *_i32(a,uint32(b))
c=Fn11470(m,1,144)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn11471(m,V)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(c))=X
aH= *_i64(a,uint32(b)+4)
*_i64(a,uint32(c)+4)=aH
aI= *_i64(a,uint32(b)+12)
*_i64(a,uint32(c)+12)=aI
aJ= *_i64(a,uint32(b)+20)
*_i64(a,uint32(c)+20)=aJ
aK= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c)+32)=aK
aL= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c)+40)=aL
aM= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+48)=aM
g= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+56)=g
P= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c)+64)=P
aN= *_i64(a,uint32(b)+72)
*_i64(a,uint32(c)+72)=aN
if g!=0{goto x
}
Q=P
y:k=Fn11462(m,base.I32_wrap_i64(Q)*20)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(c)+88)=k
af= *_i32(a,uint32(b)+64)
l=af*20
if l!=0{goto z
}
A:ah= *_i32(a,uint32(b)+72)
n=Fn11462(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(c)+92)=n
o= *_i32(a,uint32(b)+72)
if o!=0{goto B
}
C:R= *_i64(a,uint32(b)+48)
if R==0{goto g
}
p=Fn11462(m,base.I32_wrap_i64(R)<<4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(c)+96)=p
al= *_i32(a,uint32(b)+48)
q=al<<4
if q==0{goto g
}
am= *_i32(a,uint32(b)+96)
base.MemoryCopy(m,p,am,q)
g:r= *_i32(a,uint32(b)+136)
if r!=0{goto D
}
E:f=c
f: *_i32(a,uint32(l0)+64)=f
ap= *_i32(a,uint32(l0)+56)
if ap== -9999999{goto F
}
G:aq= *_i32(a,uint32(l0)+68)
if aq== -9999999{goto H
}
I:ar= *_i32(a,uint32(l0)+60)
if ar!=0{goto e
}
w= *_i32(a,uint32(l1)+60)
if w!=0{goto J
}
x=0
K: *_i32(a,uint32(l0)+60)=x
e:au= *_i32(a,uint32(l0)+216)
if au!=0{goto h
}
y= *_i32(a,uint32(l1)+216)
if y==0{goto h
}
*_i32(a,uint32(l0)+212)=1
*_i32(a,uint32(l0)+216)=y
h:return
d:C= *_i64(a,uint32(l1))
if C!= -9999999{goto L
}
D=0
M: *_i64(a,uint32(l0))=D
goto l
i:aB= *_i64(a,uint32(l0)+48)
if aB!= -9999999{goto d
}
A= *_i64(a,uint32(l1)+48)
if A!= -9999999{goto N
}
B=0
O: *_i64(a,uint32(l0)+48)=B
goto d
j: *_i64(a,uint32(l0)+48)=0
goto k
N:B=A
goto O
L:D=C
goto M
m:E= *_i64(a,uint32(l1)+8)
if E!= -9999999{goto P
}
F=0
Q: *_i64(a,uint32(l0)+8)=F
goto n
P:F=E
goto Q
o:G= *_i64(a,uint32(l1)+16)
if G!= -9999999{goto R
}
H=0
S: *_i64(a,uint32(l0)+16)=H
goto p
R:H=G
goto S
q:I= *_i64(a,uint32(l1)+24)
if I!= -9999999{goto T
}
J=0
U: *_i64(a,uint32(l0)+24)=J
goto r
T:J=I
goto U
s:K= *_i64(a,uint32(l1)+32)
if K!= -9999999{goto V
}
L=0
W: *_i64(a,uint32(l0)+32)=L
goto t
V:L=K
goto W
u:N= *_i64(a,uint32(l1)+40)
if N!= -9999999{goto X
}
O=0
Y: *_i64(a,uint32(l0)+40)=O
goto v
X:O=N
goto Y
w:f=0
goto f
a:return
x:h=Fn11462(m,base.I32_wrap_i64(g)<<3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c)+80)=h
aa= *_i32(a,uint32(b)+56)
i=Fn11462(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(c)+84)=i
e= *_i32(a,uint32(b)+56)
j=e<<3
if j!=0{goto Z
}
aa:if e!=0{goto ab
}
ac:aO= *_i64(a,uint32(b)+64)
Q=aO
goto y
Z:ac= *_i32(a,uint32(b)+80)
base.MemoryCopy(m,h,ac,j)
goto aa
ab:ad= *_i32(a,uint32(b)+84)
base.MemoryCopy(m,i,ad,e)
goto ac
z:ag= *_i32(a,uint32(b)+88)
base.MemoryCopy(m,k,ag,l)
goto A
B:aj= *_i32(a,uint32(b)+92)
base.MemoryCopy(m,n,aj,o)
goto C
D:an=Fn11471(m,r)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(c)+136)=an
goto E
F:s= *_i32(a,uint32(l1)+56)
if s!= -9999999{goto ad
}
t=0
ae: *_i32(a,uint32(l0)+56)=t
goto G
ad:t=s
goto ae
H:u= *_i32(a,uint32(l1)+68)
if u!= -9999999{goto af
}
v=0
ag: *_i32(a,uint32(l0)+68)=v
goto I
af:v=u
goto ag
J:as=Fn11471(m,w)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
x=as
goto K
}
func Fn363(m*base.Module,l0 int32)int32{a:=m.M
var ay,az,x,aA,y,aB,z,aC,A,g,aD,aE,aF,k,B,aG int64
var l,aH,C,D,E,i,F int64
var cs,ct,G,b,cu,h,aI,aJ,H,aK,aL,I,aM,J,K,aN int32
var aO,L,aP,aQ,aR,aS,aT,aU,aV,N,aW,aX,d,cv,O,aY int32
var aZ,P,a0,a1,Q,a2,R,S,a3,a4,T,a5,a6,a7,a8,a9 int32
var ba,bb,U,bc,bd,e,cw,V,be,bf,W,bg,bh,X,bi,bj int32
var Y,Z,aa,bk,bl,bm,bn,bo,bp,bq,br,ab,bs,bt,bu,n int32
var bv,bw,bx,cx,ac,o,p,by,bz,ad,ae,q,bA,bB,bC,bD int32
var bE,bF,bG,bH,af,r,cy,s,bI,bJ,cz,ag,j,t,bK,bL int32
var ah,u,v,bM,bN,bO,bP,bQ,bR,ai,bS,c,bT,aj,bU,bV int32
var ak,bW,bX,al,bY,am,w,bZ,an,b0,b1,b2,b3,b4,b5,b6 int32
var b7,ao,ap,b8,b9,f,aq,ca,cb,ar,cc,cd,as,ce,at,au int32
var cf,av,cg,ch,ci,cj,ck,cl,cm,cn,aw,co,cp,cq,ax,cr int32
var cA int32
ay=0
cs= *_i32(a,uint32(l0))
ct=int32(*_u8(a,uint32(cs)))
G=1
b=Fn11470(m,G,20)
a=m.M
cu=m.ExcPending
if cu!=0{goto c
}
if ct==77{goto f
}
*_i32(a,uint32(b)+16)=7200
*_i32(a,uint32(b))=2
n= *_i32(a,uint32(l0))
bv=int32(*_u8(a,uint32(n)))
if bv!=74{goto g
}
bw=1
*_i32(a,uint32(b))=bw
bx=n+bw
*_i32(a,uint32(l0))=bx
cx=int32(*_u8(a,uint32(n)+1))
ac=cx
o=bx
h:if ac&255==48{goto i
}
ad=o
ae=ac
j:if uint32((ae-48)&255)<=9{goto k
}
af=ad
aC=ay
l:if af==o{goto m
}
A=aC
n: *_u32(a,uint32(b)+4)=uint32(A)
if A== -9999999{goto a
}
r=af
o:cy=int32(*_u8(a,uint32(r)))
if cy==47{goto p
}
q:return b
c:return 0
a:Fn11415(m,b)
a=m.M
cA=m.ExcPending
if cA!=0{goto c
}
return 0
f: *_i32(a,uint32(b))=3
*_i32(a,uint32(b)+16)=7200
h= *_i32(a,uint32(l0))
aI=h+1
*_i32(a,uint32(l0))=aI
aJ=int32(*_u8(a,uint32(h)+1))
if aJ==48{goto r
}
J=aJ
K=G
aN=aI
s:if uint32((J-48)&255)<=9{goto t
}
aX=K
d=aN
az=ay
u:if aX==1{goto v
}
x=az
w: *_u32(a,uint32(b)+4)=uint32(x)
if x== -9999999{goto a
}
cv=int32(*_u8(a,uint32(d)))
if cv!=46{goto a
}
O=1
aY=d+O
*_i32(a,uint32(l0))=aY
aZ=int32(*_u8(a,uint32(d)+1))
if aZ==48{goto x
}
R=aZ
S=O
a3=aY
y:if uint32((R-48)&255)<=9{goto z
}
bd=S
aA=0
e=a3
A:if bd==1{goto B
}
y=aA
C: *_u32(a,uint32(b)+8)=uint32(y)
if y== -9999999{goto a
}
cw=int32(*_u8(a,uint32(e)))
if cw!=46{goto a
}
V=1
be=e+V
*_i32(a,uint32(l0))=be
bf=int32(*_u8(a,uint32(e)+1))
if bf==48{goto D
}
bj=be
Y=V
Z=bf
E:if uint32((Z-48)&255)<=9{goto F
}
bt=bj
bu=Y
aB=0
G:if bu==1{goto H
}
z=aB
I: *_u32(a,uint32(b)+12)=uint32(z)
if z!= -9999999{r=bt
goto o
}
goto a
r:H=G
J:aK=1
aL=H+h+aK
*_i32(a,uint32(l0))=aL
I=H+aK
aM=int32(*_u8(a,uint32(aL)))
if aM==48{H=I
goto J
}
J=aM
K=I
aN=I+h
goto s
t:aO=J
L=K
aP=0
K:aQ=1
aR=L+h+aQ
*_i32(a,uint32(l0))=aR
aS=10
aT=48
aU=255
aV=aP*aS+(aO-aT)&aU
N=L+aQ
aW=int32(*_u8(a,uint32(aR)))
if uint32((aW-aT)&aU)<uint32(aS){aO=aW
L=N
aP=aV
goto K
}
aX=N
d=N+h
az=base.I64_extend_i32_s(aV)
goto u
v:x= -9999999
goto w
x:P=O
L:a0=1
a1=P+d+a0
*_i32(a,uint32(l0))=a1
Q=P+a0
a2=int32(*_u8(a,uint32(a1)))
if a2==48{P=Q
goto L
}
R=a2
S=Q
a3=Q+d
goto y
z:a4=R
T=S
a5=0
M:a6=1
a7=T+d+a6
*_i32(a,uint32(l0))=a7
a8=10
a9=48
ba=255
bb=a5*a8+(a4-a9)&ba
U=T+a6
bc=int32(*_u8(a,uint32(a7)))
if uint32((bc-a9)&ba)<uint32(a8){a4=bc
T=U
a5=bb
goto M
}
bd=U
aA=base.I64_extend_i32_s(bb)
e=U+d
goto A
B:y= -9999999
goto C
D:W=V
N:bg=1
bh=W+e+bg
*_i32(a,uint32(l0))=bh
X=W+bg
bi=int32(*_u8(a,uint32(bh)))
if bi==48{W=X
goto N
}
bj=X+e
Y=X
Z=bi
goto E
F:aa=Y
bk=0
bl=Z
O:bm=1
bn=aa+e+bm
*_i32(a,uint32(l0))=bn
bo=10
bp=48
bq=255
br=bk*bo+(bl-bp)&bq
ab=aa+bm
bs=int32(*_u8(a,uint32(bn)))
if uint32((bs-bp)&bq)<uint32(bo){aa=ab
bk=br
bl=bs
goto O
}
bt=ab+e
bu=ab
aB=base.I64_extend_i32_s(br)
goto G
H:z= -9999999
goto I
g:ac=bv
o=n
goto h
i:p=o+1
P: *_i32(a,uint32(l0))=p
by=int32(*_u8(a,uint32(p)))
bz=p+1
if by==48{p=bz
goto P
}
ad=bz-1
ae=by
goto j
k:q=ad+1
bA=ae
bB=0
Q: *_i32(a,uint32(l0))=q
bC=10
bD=48
bE=255
bF=bB*bC+(bA-bD)&bE
bG=int32(*_u8(a,uint32(q)))
bH=q+1
if uint32((bG-bD)&bE)<uint32(bC){q=bH
bA=bG
bB=bF
goto Q
}
af=bH-1
aC=base.I64_extend_i32_s(bF)
goto l
m:A= -9999999
goto n
p:s=r+1
*_i32(a,uint32(l0))=s
g=0
aD=4294967296
bI=int32(*_u8(a,uint32(s)))
switch bI-43{case 0:aE=aD
goto d
default:ag=bI
j=s
aF=aD
case 2:goto R
}
S:if ag&255==48{goto T
}
ah=j
u=ag
U:k= -9999999
if uint32((u-48)&255)<=9{goto V
}
c=ah
bT=u
B=g
W:if c==j{i=k
goto b
}
if B== -9999999{i=k
goto b
}
if bT&255!=58{goto X
}
aj=1
bU=c+aj
*_i32(a,uint32(l0))=bU
bV=int32(*_u8(a,uint32(c)+1))
if bV==48{goto Y
}
am=aj
w=bV
bZ=bU
Z:if 9<uint32((w-48)&255){goto aa
}
an=am
b0=w
b1=0
ab:b2=1
b3=c+an+b2
*_i32(a,uint32(l0))=b3
b4=10
b5=48
b6=255
b7=b1*b4+(b0-b5)&b6
ao=an+b2
ap=int32(*_u8(a,uint32(b3)))
if uint32((ap-b5)&b6)<uint32(b4){an=ao
b0=ap
b1=b7
goto ab
}
b8=ao
b9=ap
aG=base.I64_extend_i32_s(b7)
f=c+ao
ac:if b8==1{goto ad
}
l=aG
ae:if l== -9999999{i=k
goto b
}
if b9&255!=58{goto af
}
aq=1
ca=f+aq
*_i32(a,uint32(l0))=ca
cb=int32(*_u8(a,uint32(f)+1))
if cb==48{goto ag
}
at=aq
au=cb
cf=ca
ah:if 9<uint32((au-48)&255){goto ai
}
av=at
cg=au
ch=0
aj:ci=1
cj=f+av+ci
*_i32(a,uint32(l0))=cj
ck=10
cl=48
cm=255
cn=ch*ck+(cg-cl)&cm
aw=av+ci
co=int32(*_u8(a,uint32(cj)))
if uint32((co-cl)&cm)<uint32(ck){av=aw
cg=co
ch=cn
goto aj
}
cp=aw
aH=base.I64_extend_i32_s(cn)
cq=f+aw
ak:if cp==1{goto al
}
C=aH
am:if C== -9999999{i=k
goto b
}
ax=cq
D=C
E=l
e:if ax==j{goto an
}
i=aF*(E*4294967236+B*4294963696-D)>>32
b:F=i
ao:cr=base.I32_wrap_i64(F)
*_i32(a,uint32(b)+16)=cr
if F== -9999999{goto a
}
*_i32(a,uint32(b)+16)=0-cr
goto q
d:bJ=r+2
*_i32(a,uint32(l0))=bJ
cz=int32(*_u8(a,uint32(s)+1))
ag=cz
j=bJ
aF=aE
goto S
R:aE= -4294967296
goto d
T:t=j+1
ap: *_i32(a,uint32(l0))=t
bK=int32(*_u8(a,uint32(t)))
bL=t+1
if bK==48{t=bL
goto ap
}
ah=bL-1
u=bK
goto U
V:v=ah+1
bM=u
bN=0
aq: *_i32(a,uint32(l0))=v
bO=10
bP=48
bQ=255
bR=bN*bO+(bM-bP)&bQ
ai=int32(*_u8(a,uint32(v)))
bS=v+1
if uint32((ai-bP)&bQ)<uint32(bO){v=bS
bM=ai
bN=bR
goto aq
}
c=bS-1
bT=ai
B=base.I64_extend_i32_s(bR)
goto W
X:ax=c
D=g
E=g
goto e
Y:ak=aj
ar:bW=1
bX=c+ak+bW
*_i32(a,uint32(l0))=bX
al=ak+bW
bY=int32(*_u8(a,uint32(bX)))
if bY==48{ak=al
goto ar
}
am=al
w=bY
bZ=c+al
goto Z
aa:b8=am
b9=w
aG=g
f=bZ
goto ac
ad:l= -9999999
goto ae
af:ax=f
D=g
E=l
goto e
ag:ar=aq
as:cc=1
cd=f+ar+cc
*_i32(a,uint32(l0))=cd
as=ar+cc
ce=int32(*_u8(a,uint32(cd)))
if ce==48{ar=as
goto as
}
at=as
au=ce
cf=f+as
goto ah
ai:cp=at
aH=g
cq=cf
goto ak
al:C= -9999999
goto am
an:F= -9999999
goto ao
}
func Fn384(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,aP,P,v,Q,R,i,S,T,aQ,U,aR,c,aS,V,w int64
var W,X,j,Y,Z,aT,aa,aU,d,aV,ab,x,ac,ad,k,ae int64
var af,aW,ag,aX,e,aY,ah,y,ai,aj,l,ak,al,aZ,n,a0 int64
var am,z,an,ao,o,ap,aq,a1,ar,p,A,as,at,au,B,f int64
var av,aw,ax,ay,C,D,q,r,g,s,az,aA,a2,a3,E,aB int64
var aC,a4,F,aD,G,aE,aF,H,I,t,a5,a6,aG,a7,J,K int64
var aH,b,a8,aI,L,aJ,aK,u,aL,aM,a9 int64
var ba,aN,N,bb,bc,aO,O int32
h= *_i64(a,uint32(l1)+48)
if h<0{goto d
}
i=h
e:if 1000000<=i{goto f
}
aR= *_i64(a,uint32(l1)+40)
c=aR
g:if c<0{goto h
}
j=c
i:if 60<=j{goto j
}
aU= *_i64(a,uint32(l1)+32)
d=aU
k:if d<0{goto l
}
k=d
m:if 60<=k{goto n
}
aX= *_i64(a,uint32(l1)+24)
e=aX
o:if e<0{goto p
}
l=e
q:if 24<=l{goto r
}
s:n= *_i64(a,uint32(l1)+8)
if n<0{goto t
}
o=n
u:if 12<=o{goto v
}
w:ar= *_i64(a,uint32(l0))
ba= *_i32(a,uint32(l1)+68)
p= *_i64(a,uint32(l0)+8)
if p<=0{goto x
}
B=ar
f=p
y:if 13<=f{goto z
}
C=B
D=f
A:q= *_i64(a,uint32(l1)+8)
r= *_i64(a,uint32(l1)+16)
if ba!=0{goto B
}
if 0<=r{b=q
goto a
}
aD=C
G=D
aE=q
aF=r
C:H=G-1
bc=base.B2i32(H<=0)
if H<=0{goto D
}
I=H
E:t=aD-base.I64_extend_i32_u(bc)
if t&3==0{goto F
}
G:O=10237328
b:aG=aE-1
a7=int64(*_i32(a,uint32(O+base.I32_wrap_i64(I)<<2)))
J=aF+a7
if J<0{aD=t
G=I
aE=aG
aF=J
goto C
}
K=aG
aH=J
H: *_i64(a,uint32(l1)+8)=K
*_i64(a,uint32(l1)+16)=aH
b=K
a:if b<0{goto I
}
u=b
J:if 12<=u{goto K
}
L:return
d:aP= *_i64(a,uint32(l1)+40)
P= -1
v=1000000
Q=base.I64_div_u_s(h^P,v)
*_i64(a,uint32(l1)+40)=aP+(Q^P)
R=h+Q*v+v
*_i64(a,uint32(l1)+48)=R
i=R
goto e
f:S=1000000
T=base.I64_div_u_s(i,S)
aQ= *_i64(a,uint32(l1)+40)
U=T+aQ
*_i64(a,uint32(l1)+40)=U
*_i64(a,uint32(l1)+48)=i-T*S
c=U
goto g
h:aS= *_i64(a,uint32(l1)+32)
V= -1
w=60
W=base.I64_div_u_s(c^V,w)
*_i64(a,uint32(l1)+32)=aS+(W^V)
X=c+W*w+w
*_i64(a,uint32(l1)+40)=X
j=X
goto i
j:Y=60
Z=base.I64_div_u_s(j,Y)
aT= *_i64(a,uint32(l1)+32)
aa=Z+aT
*_i64(a,uint32(l1)+32)=aa
*_i64(a,uint32(l1)+40)=j-Z*Y
d=aa
goto k
l:aV= *_i64(a,uint32(l1)+24)
ab= -1
x=60
ac=base.I64_div_u_s(d^ab,x)
*_i64(a,uint32(l1)+24)=aV+(ac^ab)
ad=d+ac*x+x
*_i64(a,uint32(l1)+32)=ad
k=ad
goto m
n:ae=60
af=base.I64_div_u_s(k,ae)
aW= *_i64(a,uint32(l1)+24)
ag=af+aW
*_i64(a,uint32(l1)+24)=ag
*_i64(a,uint32(l1)+32)=k-af*ae
e=ag
goto o
p:aY= *_i64(a,uint32(l1)+16)
ah= -1
y=24
ai=base.I64_div_u_s(e^ah,y)
*_i64(a,uint32(l1)+16)=aY+(ai^ah)
aj=e+ai*y+y
*_i64(a,uint32(l1)+24)=aj
l=aj
goto q
r:ak=24
al=base.I64_div_u_s(l,ak)
aZ= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=al+aZ
*_i64(a,uint32(l1)+24)=l-al*ak
goto s
t:a0= *_i64(a,uint32(l1))
am= -1
z=12
an=base.I64_div_u_s(n^am,z)
*_i64(a,uint32(l1))=a0+(an^am)
ao=n+an*z+z
*_i64(a,uint32(l1)+8)=ao
o=ao
goto u
v:ap=12
aq=base.I64_div_u_s(o,ap)
a1= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=aq+a1
*_i64(a,uint32(l1)+8)=o-aq*ap
goto w
x:A=12
as=base.I64_div_s(0-p,A)
at=ar+(as^ -1)
*_i64(a,uint32(l0))=at
au=p+as*A+A
*_i64(a,uint32(l0)+8)=au
B=at
f=au
goto y
z:av=12
aw=base.I64_div_u_s(f,av)
ax=B+aw
*_i64(a,uint32(l0))=ax
ay=f-aw*av
*_i64(a,uint32(l0)+8)=ay
C=ax
D=ay
goto A
B:if 0<=r{b=q
goto a
}
g=C
s=D
az=q
aA=r
M:if g&3==0{goto N
}
O:N=10237328
c:E=s+1
bb=base.B2i32(12<E)
if 12<E{goto P
}
aB=E
Q:aC=az-1
a4=int64(*_i32(a,uint32(N+base.I32_wrap_i64(s)<<2)))
F=aA+a4
if F<0{g=g+base.I64_extend_i32_u(bb)
s=aB
az=aC
aA=F
goto M
}
K=aC
aH=F
goto H
N:a2=base.I64_rem_s(g,int64(400))
aN=10237264
a3=base.I64_rem_s(g,int64(100))
if a3!=0{N=aN
goto c
}
if a2==0{N=aN
goto c
}
goto O
P:aB=s-11
goto Q
D:I=G+11
goto E
F:a5=base.I64_rem_s(t,int64(400))
aO=10237264
a6=base.I64_rem_s(t,int64(100))
if a6!=0{O=aO
goto b
}
if a5==0{O=aO
goto b
}
goto G
I:a8= *_i64(a,uint32(l1))
aI= -1
L=12
aJ=base.I64_div_u_s(b^aI,L)
*_i64(a,uint32(l1))=a8+(aJ^aI)
aK=b+aJ*L+L
*_i64(a,uint32(l1)+8)=aK
u=aK
goto J
K:aL=12
aM=base.I64_div_u_s(u,aL)
a9= *_i64(a,uint32(l1))
*_i64(a,uint32(l1))=aM+a9
*_i64(a,uint32(l1)+8)=u-aM*aL
goto L
}
func Fn670(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,y,T,U,V,b,z,k,d,W,l,X,Y,A,Z,aa int32
var p,B,ab,C,ac,D,ad,E,f,i,ae,af,F,ag,j,G int32
var q,ah,r,s,t,H,c,e,ai,n,aj,ak,I,al,J,am int32
var u,K,an,L,ao,N,ap,O,aq,g,h,ar,as,at,P,Q int32
var v,au,R,S,w,o int32
if uint32(l3)<=uint32(l1){o=l1
goto c
}
x=base.I32_div_s(l0,int32(128))
y=1
T=int32(*_u16(a,uint32(x<<(uint(y)%32))+uint32(_consts[0])))
U=int32(*_u16(a,uint32(T<<8+10300960+(l0-x<<7)<<(uint(y)%32))))
V=int32(*_u8(a,uint32(U*12)+uint32(_consts[1])))
b=l1
z=0
k=V
e:d=int32(*_u8(a,uint32(b)))
if l4==0{f=d
i=1
goto a
}
if uint32(d)<192{f=d
i=1
goto a
}
W=int32(*_u8(a,uint32(b)+1))
l=W&63
if d&32==0{goto f
}
if d&16==0{goto g
}
if d&8==0{goto h
}
aa=int32(*_u8(a,uint32(b)+4))
p=63
B=aa&p
ab=int32(*_u8(a,uint32(b)+3))
C=ab&p
ac=int32(*_u8(a,uint32(b)+2))
D=ac&p
if d&4==0{goto i
}
ad=int32(*_u8(a,uint32(b)+5))
E=6
f=ad&63|(d<<30&1073741824|l<<24|D<<18|C<<12|B<<(uint(E)%32))
i=E
a:ae= *_i32(a,uint32(k<<2)+uint32(_consts[2]))
af=int32(*_u16(a,uint32(int32(uint32(f)>>6)&33554430)+uint32(_consts[0])))
F=1
ag=int32(*_u16(a,uint32(af<<8+10300960+f&127<<(uint(F)%32))))
j=int32(*_u8(a,uint32(ag*12)+uint32(_consts[1])))
if int32(uint32(ae)>>(uint(j)%32))&F==0{o=b
goto c
}
if(base.B2i32(k!=13)|base.B2i32(j!=14)|z)&1==0{o=b
goto c
}
if k!=11{goto d
}
if j!=11{goto d
}
if l4==0{goto j
}
G=b
k:q=G-1
ah=int32(*_i8(a,uint32(q)))
if ah< -64{G=q
goto k
}
r=q
l:if uint32(r)<=uint32(l2){goto d
}
s=r
t=0
m:if l4!=0{goto n
}
O=s-1
aq=int32(*_u8(a,uint32(O)))
g=O
h=aq
b:ar=int32(*_u16(a,uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[0])))
as=int32(*_u16(a,uint32(ar<<8+10300960+h&127<<1)))
at=int32(*_u8(a,uint32(as*12)+uint32(_consts[1])))
if at==11{goto o
}
Q=t
p:if Q&1!=0{o=b
goto c
}
d:v=14
au=base.B2i32(k==v)
if k==v{goto q
}
R=j
r:if j!=3{goto s
}
S=R
t:w=b+i
if uint32(w)<uint32(l3){b=w
z=base.B2i32(j==13)&au
k=S
goto e
}
o=w
c:return o
f:f=d<<6&1984|l
i=2
goto a
g:X=int32(*_u8(a,uint32(b)+2))
f=X&63|(d<<12&61440|l<<6)
i=3
goto a
h:Y=int32(*_u8(a,uint32(b)+3))
A=63
Z=int32(*_u8(a,uint32(b)+2))
f=Y&A|(d<<18&1835008|l<<12|Z&A<<6)
i=4
goto a
i:f=d<<24&50331648|l<<18|D<<12|C<<6|B
i=5
goto a
j:r=b-1
goto l
n:H=s
u:c=H-1
e=int32(*_u8(a,uint32(c)))
if e&192==128{H=c
goto u
}
if uint32(e)<192{g=c
h=e
goto b
}
ai=int32(*_u8(a,uint32(c+1)))
n=ai&63
if e&32==0{goto v
}
if e&16==0{goto w
}
if e&8==0{goto x
}
J=4
am=int32(*_u8(a,uint32(c+J)))
u=63
K=am&u
an=int32(*_u8(a,uint32(c+3)))
L=an&u
ao=int32(*_u8(a,uint32(c+2)))
N=ao&u
if e&J==0{goto y
}
ap=int32(*_u8(a,uint32(c+5)))
g=c
h=ap&63|(e<<30&1073741824|n<<24|N<<18|L<<12|K<<6)
goto b
v:g=c
h=e<<6&1984|n
goto b
w:aj=int32(*_u8(a,uint32(c+2)))
g=c
h=aj&63|(e<<12&61440|n<<6)
goto b
x:ak=int32(*_u8(a,uint32(c+3)))
I=63
al=int32(*_u8(a,uint32(c+2)))
g=c
h=ak&I|(e<<18&1835008|n<<12|al&I<<6)
goto b
y:g=c
h=e<<24&50331648|n<<18|N<<12|L<<6|K
goto b
o:P=t+1
if uint32(l2)<uint32(g){s=g
t=P
goto m
}
Q=P
goto p
q:R=v
goto r
s:S=j
goto t
}
func Fn719(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,V,e,w,W,r,X,Y,x,y,Z,z,A,B,aa,s int32
var ab,C,ac,ad,j,k,l,n,ae,d,af,ag,ah,g,ai,D int32
var aj,ak,al,am,E,an,o,t,F,ao,ap,b,G,p,H,aq int32
var ar,f,I,J,K,L,as,at,c,u,au,av,aw,h,ax,N int32
var ay,az,O,aA,aB,aC,aD,P,aE,aF,aG,aH,aI,Q,q,aJ int32
var aK,R,aL,aM,aN,aO,aP,S,aQ,T,aR,aS,aT,aU,aV,aW int32
var aX,aY,U,aZ,v int64
_,_,_,_=aB,aF,aH,aM
i=0
V=m.G0
e=V-16
m.G0=e
*_i64(a,uint32(e)+8)=0
w= *_i32(a,uint32(l0)+28)
if w&-2!=2{goto l
}
r=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if X==6{goto m
}
x=1
y=Fn11520(m,r,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if y!=0{z=y
goto h
}
j=r
k=9
l=x
n=4
f:Fn11503(m,k,l,0,n,j)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
i:m.G0=e+16
return
g:d=Fn691(m,z,1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if d==0{goto n
}
ag= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=ag+1
aY= *_i64(a,uint32(e)+8)
ah= *_i32(a,uint32(d)+16)
g=Fn13254(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
*(*int32)(unsafe.Add(a,_consts[3]))=0
D=int32(*(*uint8)(unsafe.Add(a,_consts[4])))
if D!=0{goto j
}
if uint32(ah-32)<4294967263{goto j
}
aj=1
*(*uint8)(unsafe.Add(a,_consts[4]))=uint8(aj)
ak= *(*int32)(unsafe.Add(a,_consts[5]))
o=ak
o:t= *_i32(a,uint32(A))
F= *_i32(a,uint32(t)+20)
if F==0{goto b
}
U=aY&1
ao= *_i32(a,uint32(d)+20)
ap= *_i32(a,uint32(t)+16)
b=ap
G=i
p=i
H=F
p:aq=int32(*_u8(a,uint32(t)+8))
if aq&4!=0{goto q
}
ar= *_i32(a,uint32(b)+24)
aZ= *_i64(a,uint32(b)+16)
v=aZ
f=ar
I=p
J=b+32
r:K=int32(*_u8(a,uint32(b)+8))
if K!=6{goto s
}
at= *_i32(a,uint32(b))
c=0
u=at
t:au= *_i32(a,uint32(d))
av= *_i32(a,uint32(u)+16)
aw= *(*int32)(unsafe.Add(a,_consts[6]))
h=Fn675(m,au,u+20,av,0,(ao^-1)<<11&1073741824,o,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if 0<=h{goto u
}
if h!= -1{goto v
}
if U==0{goto c
}
aD=int32(*_u8(a,uint32(b)+9))
if aD!=0{goto w
}
x:if f!=0{goto y
}
aH=Fn13303(m,g,v,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
c:if c==0{goto d
}
aO=int32(*_u8(a,uint32(c)+4))
if aO&64!=0{goto d
}
aP= *_i32(a,uint32(c))
S=aP-1
*_i32(a,uint32(c))=S
if S!=0{goto d
}
Fn11415(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
d:T=H-1
if T!=0{b=J
G=f
p=I
H=T
goto p
}
b:aR= *(*int32)(unsafe.Add(a,_consts[5]))
if aR!=o{goto z
}
A: *(*uint8)(unsafe.Add(a,_consts[4]))=uint8(D)
aT= *(*int32)(unsafe.Add(a,_consts[3]))
if aT!=0{goto B
}
k:aW= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=aW-1
goto i
l:Fn11502(m,2,3)
a=m.M
W=m.ExcPending
if W==0{j=i
k=1
l=i
n=0
goto f
}
a:return
h:A=l0- -64
B=9
aa=int32(*_u8(a,uint32(l0)+72))
if aa!=7{goto C
}
if w==2{goto g
}
s=l0+80
ab=int32(*_u8(a,uint32(l0)+88))
if ab==4{goto D
}
C=3
ac=Fn11526(m,s,e+8,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto g
}
j=s
k=B
l=C
n=0
goto f
m:Y= *_i32(a,uint32(r))
z=Y
goto h
C:j=A
k=B
l=2
n=6
goto f
D:aX= *_i64(a,uint32(s))
*_i64(a,uint32(e)+8)=aX
goto g
n: *_i32(a,uint32(l1)+8)=2
goto i
j:al= *_i32(a,uint32(d))
am= *(*int32)(unsafe.Add(a,_consts[7]))
E=Fn672(m,al,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if E!=0{o=E
goto o
}
*(*int32)(unsafe.Add(a,_consts[3]))=1
goto k
q:v=base.I64_extend_i32_u(p)
f=G
I=p+1
J=b+16
goto r
s:if K==0{goto d
}
L=Fn13655(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=L
u=L
goto t
E:aM=Fn13303(m,g,v,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto c
u:if h==0{goto F
}
G:if base.I32_wrap_i64(U)!=0{goto c
}
az=int32(*_u8(a,uint32(b)+9))
if az!=0{goto H
}
I:if f==0{goto E
}
aB=Fn13286(m,g,f,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto c
F:N=0
Fn10898(m,N,8,8575773,N)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto G
H:O= *_i32(a,uint32(b))
aA= *_i32(a,uint32(O))
*_i32(a,uint32(O))=aA+1
goto I
e: *(*int32)(unsafe.Add(a,_consts[3]))=q
if c==0{goto b
}
aJ=int32(*_u8(a,uint32(c)+4))
if aJ&64!=0{goto b
}
aK= *_i32(a,uint32(c))
R=aK-1
*_i32(a,uint32(c))=R
if R!=0{goto b
}
Fn11415(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
J:q=5
goto e
K:q=3
goto e
L:q=2
goto e
M:if uint32(h+23)<21{goto N
}
Q=1
O:q=Q
goto e
v:switch h+53{case 0:goto K
default:goto M
case 6:goto L
case 17:goto J
}
w:P= *_i32(a,uint32(b))
aE= *_i32(a,uint32(P))
*_i32(a,uint32(P))=aE+1
goto x
y:aF=Fn13286(m,g,f,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto c
N:Q=4
goto O
z:Fn673(m,o)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto A
B:aU= *_i32(a,uint32(l1))
Fn13315(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto k
}
func Fn782(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,d,b,x,ad,k,l,y,z,ae,af,ag,n,ah,A,ai int32
var aj,B,C,D,E,F,G,H,ak,al,am,I,an,J,ao,K int32
var ap,L,aq,o,ar,as,at,N,O,P,p,au,av,h,c,aw int32
var Q,e,ax,ay,R,S,az,T,aA,aB,i,U,q,aC,r,V int32
var aD,s,t,W,aE,aF,aG,aH,X,Y,j,aI,aJ,Z,aK,aL int32
var aM,aN,aO,aa,aP,aQ,aR,aS,aT,f,aU,aV,aW,aX,aY,aZ int32
var a0,g,a1,a2 int32
var u,a3,a4,a5,ab,ac,a6,v,a7,a8,a9,ba,bb,bc,bd,be int64
var bf,bg,bh int64
_,_,_=aN,aU,a1
w=0
u=0
d=m.G0
b=d+ -64
m.G0=b
*_i64(a,uint32(b)+40)=u
*_i64(a,uint32(b)+32)=u
*_i64(a,uint32(b)+16)=u
*_i64(a,uint32(b)+24)=3
*_i64(a,uint32(b)+8)= -1
x= *_i32(a,uint32(l0)+28)
if x&-2!=2{goto i
}
k= *_i32(a,uint32(l0)+16)
l=l0+48
y=int32(*_u8(a,uint32(l0)+56))
if y!=6{goto j
}
ag= *_i32(a,uint32(l))
*_i32(a,uint32(b)+16)=ag
g:if x==2{goto d
}
n=l0+80
ah=int32(*_u8(a,uint32(l0)+88))
if ah==4{goto k
}
A=3
ai=Fn11526(m,n,d+-40,A)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto d
}
B=n
C=A
D=9
l:E=D
F=B
G=C
H=0
m:Fn11503(m,E,G,0,H,F)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:m.G0=b- -64
return
d:al= *_i32(a,uint32(k-12))
if al!=0{goto n
}
o:I=0
Fn13876(m,I,9048417,I)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
i:Fn11502(m,2,3)
a=m.M
ad=m.ExcPending
if ad==0{B=w
C=w
D=1
goto l
}
a:return
j:if y==4{goto p
}
z=1
ae=Fn11533(m,l,d+-48,d+-56,z)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto g
}
E=9
F=l
G=z
H=28
goto m
p:a3= *_i64(a,uint32(l))
*_i64(a,uint32(b)+8)=a3
goto g
k:a4= *_i64(a,uint32(n))
*_i64(a,uint32(b)+24)=a4
goto d
q:J=k-16
ao= *_i32(a,uint32(J))
if ao==0{goto r
}
L= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+40)=L
aq= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+36)=aq
o= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+32)=o
if L&65280!=0{goto s
}
t:as= *_i32(a,uint32(l0)+28)
if uint32(as)<=2{goto u
}
v:O=k-4
P= *_i32(a,uint32(O))
if P==0{goto w
}
h=P
x:c= *_i32(a,uint32(b)+16)
if c!=0{goto y
}
a6= *_i64(a,uint32(b)+8)
v=a6
z:if v<=0{goto A
}
aN=Fn13312(m,h,v)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aa= *_i32(a,uint32(b)+16)
if aa!=0{goto B
}
bc= *_i64(a,uint32(b)+8)
aW=int32(*_u8(a,uint32(h)+4))
if aW&128!=0{goto C
}
aZ=Fn11438(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
g=aZ
D:bd= *_i64(a,uint32(b)+40)
*_i64(a,uint32(g)+32)=bd
be= *_i64(a,uint32(b)+32)
*_i64(a,uint32(g)+24)=be
bf= *_i64(a,uint32(b)+24)
*_i64(a,uint32(g)+16)=bf
bg= *_i64(a,uint32(b)+16)
*_i64(a,uint32(g)+8)=bg
bh= *_i64(a,uint32(b)+8)
*_i64(a,uint32(g))=bh
*_i32(a,uint32(b)+56)=13
*_i32(a,uint32(b)+48)=g
a1=Fn13303(m,h,bc,d+-16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
E: *_i32(a,uint32(l1)+8)=3
goto b
n:am=int32(*_u8(a,uint32(k-8)))
if am!=0{goto q
}
goto o
r:K=0
Fn13876(m,K,9048257,K)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
s:ar= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ar+1
goto t
u:at=int32(*_u8(a,uint32(l0)+72))
N=(at-1)&255
if uint32(N)<=4{goto F
}
ab=3
G: *_i64(a,uint32(b)+24)=ab
goto v
F:a5=int64(*_u8(a,uint32(N)+uint32(_consts[8])))
ab=a5
goto G
w:p=Fn11440(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn13253(m,p,13,369,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(O))=p
h=p
goto x
y:aw=int32(*_u8(a,uint32(c)+20))
switch aw-58{case 0,6:goto H
default:}
Q= *_i32(a,uint32(c)+16)
e=Fn11462(m,(Q+29)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=58
*_u8(a,uint32(e)+20)=uint8(ay)
R=1
*_i32(a,uint32(e)+16)=Q+R
*_i64(a,uint32(e))=94489280513
*_i64(a,uint32(e)+8)=0
S= *_i32(a,uint32(b)+16)
az= *_i32(a,uint32(S)+16)
T=az+R
if T==0{i=e
goto e
}
base.MemoryCopy(m,e+21,S+20,T)
i=e
e: *_i32(a,uint32(b)+16)=i
U= *_i32(a,uint32(J))
q=i+20
if q==0{goto c
}
aC=Fn37997(m,q)
a=m.M
if U==0{goto c
}
r= *_i32(a,uint32(U)+128)
if r==0{goto c
}
V=aC&1073741823
aD= *_i32(a,uint32(r)+4)
s=2
I:t=r+s<<2
W=t+8
aE=Fn38000(m,W,q,V)
a=m.M
if aE!=0{goto h
}
aF=int32(*_u8(a,uint32(V+W)))
if aF!=0{goto h
}
aG= *_i32(a,uint32(t))
Y=aG
J:ac=base.I64_extend_i32_s(Y)
*_i64(a,uint32(b)+8)=ac
v=ac
goto z
H:aA=int32(*_u8(a,uint32(c)+4))
if aA&64!=0{i=c
goto e
}
aB= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aB+1
i=c
goto e
c:Y=0
goto J
h:aH= *_i32(a,uint32(t+4))
X=aH+s
if X<aD{s=X
goto I
}
goto c
A:j= *_i32(a,uint32(b)+16)
if j==0{goto f
}
aI=int32(*_u8(a,uint32(j)+4))
if aI&64!=0{goto f
}
aJ= *_i32(a,uint32(j))
Z=aJ-1
*_i32(a,uint32(j))=Z
if Z!=0{goto f
}
Fn11415(m,j)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f:aL=int32(*_u8(a,uint32(b)+40))
if aL!=0{goto K
}
L: *_i32(a,uint32(l1)+8)=2
goto b
K:Fn13803(m,d+-32)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto L
B:aP=int32(*_u8(a,uint32(h)+4))
if aP&128!=0{goto M
}
aS=Fn11438(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=aS
N:a7= *_i64(a,uint32(b)+40)
*_i64(a,uint32(f)+32)=a7
a8= *_i64(a,uint32(b)+32)
*_i64(a,uint32(f)+24)=a8
a9= *_i64(a,uint32(b)+24)
*_i64(a,uint32(f)+16)=a9
ba= *_i64(a,uint32(b)+16)
*_i64(a,uint32(f)+8)=ba
bb= *_i64(a,uint32(b)+8)
*_i64(a,uint32(f))=bb
*_i32(a,uint32(b)+56)=13
*_i32(a,uint32(b)+48)=f
aU=Fn13286(m,h,aa,d+-16)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto E
M:aQ=Fn11413(m,40)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f=aQ
goto N
C:aX=Fn11413(m,40)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
g=aX
goto D
}
func Fn1058(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var an,g,ao,C,j,ap,aq,k,ar,as,l,at,D,au,av,aw int32
var E,ax,n,o,F,G,H,h,p,ay,I,az,aA,aB,aC,aD int32
var aE,q,d,J,aF,aG,aH,r,aI,aJ,aK,aL,K,aM,aN,L int32
var aO,aP,aQ,aR,c,s,N,f,aS,O,aT,aU,aV,P,t,Q int32
var u,R,aW,S,T,U,aX,V,aY,aZ,W,v,a0,a1,a2,a3 int32
var a4,a5,w,a6,a7,X,a8,Y,a9,ba,bb,bc,x,bd,b,Z int32
var aa,be,bf,bg,ab,bh,y,z,ac,ad,ae,i,af,ag,e int32
var A,ah,ai,B,aj,ak,al,am int64
an=m.G0
g=an-16
m.G0=g
Fn1045(m,l3)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if l1<0{goto m
}
B=int64(*_u32(a,uint32(l0)+4))
if uint64(B)<=uint64(l1){goto n
}
aE= *_i32(a,uint32(l0))
q=aE
o:d=q+base.I32_wrap_i64(l1)
if d!=0{goto p
}
J=Fn1043(m,1,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l3))=J
c=J
q:s= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+16)=s
N= *_i32(a,uint32(l0)+8)
f=N+d
switch l2-1{case 0:goto r
case 1,2,3:goto s
case 4:b=c
goto b
case 5:goto t
case 6:goto u
case 7:goto v
default:}
e:P= *_i32(a,uint32(l0)+4)
t= *_i32(a,uint32(l0))
if P+(t+(d^-1))!=0{goto w
}
x:switch l2-3{case 0:goto y
case 1:goto z
case 2:goto A
default:b=c
}
b:Z= *_i32(a,uint32(b)+4)
aa=1
be= *(*int32)(unsafe.Add(a,_consts[9]))
if b==be{i=aa
goto g
}
bf= *_i32(a,uint32(b))
bg= *_i32(a,uint32(b)+4)
ab=bf+bg
if ab==0{i=aa
goto g
}
bh= *_i32(a,uint32(b)+8)
y=bh
z=ab-1
B:ac=int32(*_u8(a,uint32(y)))
ad=base.B2i32(ac==0)
if ac!=0{i=ad
goto g
}
ae=1
if z!=0{y=y+ae
z=z-ae
goto B
}
i=ad
g:if i==0{e=Z
goto c
}
af= *_i32(a,uint32(l3))
ag=0
*_i32(a,uint32(af)+16)=ag
*_i32(a,uint32(af)+4)=ag
e=Z
c:m.G0=g+16
return e
a:return 0
p:al=0
if al<l1{goto C
}
am=al
D:L=Fn1043(m,q,base.I32_wrap_i64(am))
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(l3))=L
if d!=0{goto E
}
F:aR= *_i32(a,uint32(l3))
c=aR
goto q
n:if l1==B{goto G
}
if uint64(l1)<=uint64(B){goto h
}
aH= *_i32(a,uint32(l0))
aj=4026531840
if uint64(aj)<=uint64(l1){goto H
}
ak=l1
I:r=Fn1043(m,aH,base.I32_wrap_i64(ak))
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l3))=r
aJ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(r)+16)=aJ
aK= *_i32(a,uint32(l0)+4)
aL= *_i32(a,uint32(l0))
K=aK+aL
if K==0{goto h
}
aM= *_i32(a,uint32(r)+8)
aN= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aM,aN,K)
h:e=base.I32_wrap_i64(l1)
goto c
m:A=0-l1
C= *_i32(a,uint32(l0))
if uint64(A)<=uint64(base.I64_extend_i32_u(C)){q=C
goto o
}
switch l2-1{case 0,1,2,3,4:goto J
default:case 6:goto K
case 7:goto L
}
j:D=1
au= *(*int32)(unsafe.Add(a,_consts[9]))
if l0==au{h=D
goto i
}
av= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(l0)+4)
E=av+aw
if E==0{h=D
goto i
}
ax= *_i32(a,uint32(l0)+8)
n=ax
o=E-1
M:F=int32(*_u8(a,uint32(n)))
G=base.B2i32(F==0)
if F!=0{h=G
goto i
}
H=1
if o!=0{n=n+H
o=o-H
goto M
}
h=G
i:if h!=0{goto N
}
ah=4026531840
if uint64(ah)<=uint64(A){goto O
}
ai=A
P:I=Fn1043(m,base.I32_wrap_i64(ai)+1,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l3))=I
aA= *_i32(a,uint32(I)+8)
aB=1
*_u8(a,uint32(aA))=uint8(aB)
aC= *_i32(a,uint32(l3))
aD= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aC)+16)=aD
e=0
goto c
K:as= *_i32(a,uint32(l0)+16)
if as!=0{goto j
}
l= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l3))=l
at= *_i32(a,uint32(l)+12)
*_i32(a,uint32(l)+12)=at+1
e=0
goto c
L:aq= *_i32(a,uint32(l0)+16)
if aq!=1{goto j
}
k= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l3))=k
ar= *_i32(a,uint32(k)+12)
*_i32(a,uint32(k)+12)=ar+1
e=0
goto c
J:j= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l3))=j
ap= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+12)=ap+1
e=0
goto c
N:p= *(*int32)(unsafe.Add(a,_consts[9]))
*_i32(a,uint32(l3))=p
ay= *_i32(a,uint32(p)+12)
*_i32(a,uint32(p)+12)=ay+1
e=0
goto c
O:ai=ah
goto P
G: *_i32(a,uint32(l3))=l0
aG= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aG+1
goto h
H:ak=aj
goto I
C:am=l1
goto D
E:aP= *_i32(a,uint32(L)+8)
aQ= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aP,aQ,d)
goto F
k:Fn1045(m,l3)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l3))=x
b=x
goto b
f:a4= *_i32(a,uint32(c))
a5= *_i32(a,uint32(c)+4)
w=Fn1043(m,a4,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(g)+12)=w
a7= *_i32(a,uint32(w)+8)
X=1
*_u8(a,uint32(a7+d-X))=uint8(X)
a8= *_i32(a,uint32(l3))
Y=Fn1039(m,a8,w)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba= *_i32(a,uint32(l3))
bb= *_i32(a,uint32(ba)+16)
*_i32(a,uint32(Y)+16)=bb
Fn1045(m,g+12)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
x=Y
goto k
l:v=Fn1043(m,W+1,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(v)+8)
a2=1
*_u8(a,uint32(a1))=uint8(a2)
a3= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(v)+16)=a3
x=v
goto k
d:if d!=0{goto f
}
aZ= *_i32(a,uint32(l0))
W=aZ
goto l
t:aV=int32(*_i8(a,uint32(f)))
if 0<aV{goto d
}
goto e
u:if s!=1{b=c
goto b
}
aU=int32(*_i8(a,uint32(f)))
if aU<=0{goto e
}
goto d
v:if s!=0{b=c
goto b
}
aT=int32(*_i8(a,uint32(f)))
if 0<aT{goto d
}
goto e
s:O=int32(*_i8(a,uint32(f)))
if 5<O{goto d
}
if O!=5{b=c
goto b
}
goto e
r:aS=int32(*_i8(a,uint32(f)))
if 4<aS{goto d
}
b=c
goto b
w:Q=d+1
u=N+Q
R=Q-P-t
Q:aW=int32(*_u8(a,uint32(u)))
if aW!=0{goto d
}
S=1
T=R+S
if T!=0{u=u+S
R=T
goto Q
}
goto x
A:base.Wasm_trap_unreachable()
for{}
z:if d==0{W=t
goto l
}
V=1
aY=int32(*_u8(a,uint32(f-V)))
if aY&129==V{b=c
goto b
}
goto f
y:if d==0{b=c
goto b
}
U=1
aX=int32(*_u8(a,uint32(f-U)))
if aX&U==0{b=c
goto b
}
goto f
goto f
}
func Fn2549(m*base.Module,l0 int32,l1 int32){a:=m.M
var aW,aX,aY,c,X,aZ,n,a0,o,d,a1,a2,p,a3,Y,a4 int32
var w,x,Z,aa,ab,q,ac,r,ad,a5,y,a6,z,a7,a8,a9 int32
var ae,ba,bb,bc,A,bd,be,bf,af,bg,B,bh,bi,bj,ag,bk int32
var C,bl,bm,bn,ah,bo,D,bp,bq,br,ai,bs,bt,bu,bv,aj int32
var bw,b,ak,bx,al,by,E,am,s,t,f,bz,bA,F,u,bB int32
var bC,bD,bE,an,ao,ap,aq,ar,as,G,g,at,au,H,h,av int32
var aw,I,i,ax,ay,J,j,az,bF,k,K,L,bG,aA,N,l int32
var aB,O,P,bH,aC,e,Q,R,v,S,bI,bJ,aD,bK,aE,bL int32
var aF,bM,aG,aH,aI,aJ,aK,aL,T,aM,aN,U,aO,aP,aQ,bN int32
var aR,V,aS,aT,aU int32
var bO,bP,bQ,bR,aV,bS,W int64
aW=m.G0
aX=m.G4
if aW-aX<65536{goto k
}
aY=m.G0
c=aY-48
m.G0=c
*_i64(a,uint32(c)+8)=0
X= *_i32(a,uint32(l0)+28)
if uint32(X-7)<=4294967293{goto l
}
o=l0+48
d= *(*int32)(unsafe.Add(a,_consts[10]))
a1=int32(*_u8(a,uint32(l0)+56))
if a1==8{goto m
}
y=d
n:if y!=0{goto o
}
Fn11503(m,9,1,0,18,o)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
b:m.G0=c+48
return
k:base.Wasm_trap_unreachable()
for{}
l:Fn11502(m,5,6)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
n=0
Fn11503(m,1,n,n,n,n)
a=m.M
a0=m.ExcPending
if a0==0{goto b
}
a:return
e:A=l0+80
bd=int32(*_u8(a,uint32(l0)+88))
if bd==4{goto p
}
be=Fn11526(m,A,c+40,3)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be!=0{goto f
}
af=0
Fn11503(m,9,3,af,af,A)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto b
o:bb= *_i32(a,uint32(y)+4)
Fn11503(m,3,1,bb+20,0,o)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
c:z=l0- -64
a7=int32(*_u8(a,uint32(l0)+72))
if a7==4{goto q
}
a8=Fn11526(m,z,c+16,2)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto e
}
ae=0
Fn11503(m,9,2,ae,ae,z)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
m:if d==0{goto c
}
a2= *_i32(a,uint32(o))
p= *_i32(a,uint32(a2)+16)
if p==d{goto c
}
a3=int32(*_u8(a,uint32(d)+16))
if a3&1!=0{goto r
}
ab=p
s:q= *_i32(a,uint32(ab)+8)
ac=base.B2i32(q==d)
if q==d{r=ac
goto d
}
if q!=0{ab=q
goto s
}
r=ac
d:ad=r
t:if ad!=0{goto c
}
a5= *(*int32)(unsafe.Add(a,_consts[10]))
y=a5
goto n
r:Y= *_i32(a,uint32(p)+312)
if Y==0{goto u
}
a4= *_i32(a,uint32(p)+328)
w=a4
x=Y-1
v:Z= *_i32(a,uint32(w))
aa=base.B2i32(Z==d)
if Z==d{r=aa
goto d
}
if x!=0{w=w+4
x=x-1
goto v
}
r=aa
goto d
u:ad=0
goto t
q:bO= *_i64(a,uint32(z))
*_i64(a,uint32(c)+16)=bO
goto e
f:B=l0+96
bh=int32(*_u8(a,uint32(l0)+104))
if bh==4{goto w
}
bi=Fn11526(m,B,c+32,4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto g
}
ag=0
Fn11503(m,9,4,ag,ag,B)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto b
p:bP= *_i64(a,uint32(A))
*_i64(a,uint32(c)+40)=bP
goto f
g:C=l0+112
bl=int32(*_u8(a,uint32(l0)+120))
if bl==4{goto x
}
bm=Fn11526(m,C,c+24,5)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!=0{goto h
}
ah=0
Fn11503(m,9,5,ah,ah,C)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
w:bQ= *_i64(a,uint32(B))
*_i64(a,uint32(c)+32)=bQ
goto g
h:if X==5{W=0
goto i
}
D=l0+128
bp=int32(*_u8(a,uint32(l0)+136))
if bp==4{goto y
}
bq=Fn11526(m,D,c+8,6)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto z
}
bS= *_i64(a,uint32(c)+8)
W=bS
i:bt= *_i32(a,uint32(c)+40)
bu= *_i32(a,uint32(c)+32)
bv= *_i32(a,uint32(c)+24)
aj=0
bw= *_i32(a,uint32(o))
b= *_i32(a,uint32(bw-8))
if b==aj{aT=aj
goto A
}
ak= *_i32(a,uint32(b)+8)
if 0<ak{goto B
}
C:aT=1
A:if aT==1{goto D
}
aU=2
E: *_i32(a,uint32(l1)+8)=aU
goto b
x:bR= *_i64(a,uint32(C))
*_i64(a,uint32(c)+24)=bR
goto h
y:aV= *_i64(a,uint32(D))
*_i64(a,uint32(c)+8)=aV
W=aV
goto i
z:ai=0
Fn11503(m,9,6,ai,ai,D)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto b
B:bx= *_i32(a,uint32(b)+uint32(_consts[11]))
if bx!=0{goto F
}
al=1752
G:by= *_i32(a,uint32(b)+4)
E=by
am=ak
s=0
H:if 0<E{goto I
}
aR=E
V=am
J:aS=s+1
if aS<V{E=aR
am=V
s=aS
goto H
}
goto C
F:al=1751
goto G
I:t=0
K:f=m.T0[al].(func(*base.Module,int32,int32,int32)int32)(m,b,t,s)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+uint32(_consts[11]))
if bA!=0{goto L
}
u=f<<2
bB= *_i32(a,uint32(b+6200+u))
bC= *_i32(a,uint32(u+(b+2064)))
bD= *_i32(a,uint32(u+(b+1040)))
bE= *_i32(a,uint32(u+(b+16)))
an=bC
ao=bB
ap=bD
aq=bE
M:ar=aq+bt
as=0
if as<ar{goto N
}
G=as
O:if 255<=G{goto P
}
g=G
Q:at=ap+bu
au=0
if au<at{goto R
}
H=au
S:if 255<=H{goto T
}
h=H
U:av=an+bv
aw=0
if aw<av{goto V
}
I=aw
W:if 255<=I{goto X
}
i=I
Y:ax=ao+base.I32_wrap_i64(W)
ay=0
if ay<ax{goto Z
}
J=ay
aa:if 127<=J{goto ab
}
j=J
ac:az=0
bF= *_i32(a,uint32(b)+uint32(_consts[11]))
if bF==az{goto ad
}
O=h<<8+g<<16+i+j<<24
ae:if O== -1{goto af
}
aO=O
ag:Fn2721(m,b,t,s,aO)
a=m.M
aP=t+1
aQ= *_i32(a,uint32(b)+4)
if aP<aQ{t=aP
goto K
}
bN= *_i32(a,uint32(b)+8)
aR=aQ
V=bN
goto J
L:F=255
an=f&F
ao=int32(uint32(f)>>24)&127
ap=int32(uint32(f)>>8)&F
aq=int32(uint32(f)>>16)&F
goto M
N:G=ar
goto O
P:g=255
goto Q
R:H=at
goto S
T:h=255
goto U
V:I=av
goto W
X:i=255
goto Y
Z:J=ax
goto aa
ab:j=127
goto ac
ad:k= *_i32(a,uint32(b)+12)
if 0<k{goto ah
}
ai: *_i32(a,uint32(b)+12)=k+1
N=k
aj:l=b+N<<2
*_i32(a,uint32(l+1040))=h
*_i32(a,uint32(l+16))=g
*_i32(a,uint32(l+2064))=i
*_i32(a,uint32(l)+uint32(_consts[12]))=j
*_i32(a,uint32(l+3088))=0
aB=N
ak:O=aB
goto ae
ah:K=b+3088
L=az
al:bG= *_i32(a,uint32(K))
if bG!=0{goto am
}
aA=L+1
if k!=aA{K=K+4
L=aA
goto al
}
if k==256{aB= -1
goto ak
}
goto ai
am:N=L
goto aj
af:P=0
bH= *_i32(a,uint32(b)+uint32(_consts[11]))
if bH==P{goto an
}
U=h<<8+g<<16+i+j<<24
j:aO=U
goto ag
ao:e=b+6200
Q=1
R= -1
v=P
S=P
ap:bI= *_i32(a,uint32(e-3112))
if bI==0{goto aq
}
aL=Q
T=R
aM=v
ar:aN=S+1
if aC!=aN{e=e+4
Q=aL
R=T
v=aM
S=aN
goto ap
}
U=T
goto j
an:aC= *_i32(a,uint32(b)+12)
if 0<aC{goto ao
}
U= -1
goto j
aq:bJ= *_i32(a,uint32(e-5160))
aD=bJ-h
bK= *_i32(a,uint32(e-6184))
aE=bK-g
bL= *_i32(a,uint32(e-4136))
aF=bL-i
bM= *_i32(a,uint32(e))
aG=bM-j
aH=aD*aD+aE*aE+aF*aF+aG*aG
aI=Q|base.B2i32(aH<v)
if aI!=0{goto as
}
aJ=v
at:if aI!=0{goto au
}
aK=R
av:aL=0
T=aK
aM=aJ
goto ar
as:aJ=aH
goto at
au:aK=S
goto av
D:aU=3
goto E
}
func Fn2931(m*base.Module,l0 int32,l1 int32){a:=m.M
var aZ,b,at,au,av,aw,ax,ay,az,aA,a0,a1,aB,F,f,G int32
var k,H,l,I,aC,J,n,K,o,L,p,N,g,O,a2,aD int32
var a3,a4,aE,a5,a6,a7,aF,aG,aH,P,c,Q,q,R,aI,S int32
var r,T,s,U,t,V,h,W,u,X,a8,Y,a9,aJ,ba,bb int32
var aK,bc,bd,be,bf,aL,aM,aN,Z,d,aa,v,ab,w,ac,aO int32
var ad,x,ae,y,af,z,ag,i,ah,bg,ai,bh,aP,bi,bj,aQ int32
var bk,bl,bm,bn,aR,aS,aT,aj,e,ak,A,al,aU,am,B,an int32
var C,ao,D,ap,j,aq,E,ar,bo,as,bp,aV,bq,br,aW,bs int32
var bt,bu,bv,aX,aY int32
var bw,bx,by,bz,bA,bB,bC int64
aZ=m.G0
b=aZ+ -64
m.G0=b
at= *_i32(a,uint32(l0)+28)
au= *_i32(a,uint32(l0)+24)
av= *_i32(a,uint32(l0)+20)
aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l0)+12)
ay= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=a0
bw= *_i64(a,uint32(l1)+4)
*_i64(a,uint32(b)+4)=bw
bx= *_i64(a,uint32(l1)+12)
*_i64(a,uint32(b)+12)=bx
by= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(b)+20)=by
bz= *_i64(a,uint32(l1)+28)
*_i64(a,uint32(b)+28)=bz
bA= *_i64(a,uint32(l1)+36)
*_i64(a,uint32(b)+36)=bA
bB= *_i64(a,uint32(l1)+44)
*_i64(a,uint32(b)+44)=bB
bC= *_i64(a,uint32(l1)+52)
*_i64(a,uint32(b)+52)=bC
a1= *_i32(a,uint32(l1)+60)
*_i32(a,uint32(b)+60)=a1
F=aw
G= -16
H=at
I=ay
J=aA
K=av
L=az
N=ax
O=au
aB=F
f=G
k=H
l=I
aC=J
n=K
o=L
p=N
g=O
for{a2=int32(*_u8(a,uint32(f)+uint32(_consts[13])))
aD=2
a3= *_i32(a,uint32(b+a2<<(uint(aD)%32)))
a4=int32(*_u8(a,uint32(f)+uint32(_consts[14])))
aE=base.I32_rotl(a3+(aC+(p^(l^o))),a4)
a5=int32(*_u8(a,uint32(f)+uint32(_consts[15])))
a6= *_i32(a,uint32(b+a5<<(uint(aD)%32)))
a7=int32(*_u8(a,uint32(f)+uint32(_consts[16])))
aF=base.I32_rotl(a6+(aB+(k&(n^g)^g))+1352829926,a7)
aG=f+1
if aG!=0{F=k
G=aG
H=g
I=o
J=p
K=aF
L=aE
N=l
O=n
aB=F
f=G
k=H
l=I
aC=J
n=K
o=L
p=N
g=O
continue
}
break
break
}
P=k
Q=16
R=g
S=p
T=aF
U=aE
V=o
W=l
X=n
aH=P
c=Q
q=R
aI=S
r=T
s=U
t=V
h=W
u=X
for{a8=int32(*_u8(a,uint32(c)+uint32(_consts[17])))
Y=2
a9= *_i32(a,uint32(b+a8<<(uint(Y)%32)))
aJ=int32(uint32(c)>>(uint(Y)%32))&1073741820
ba= *_i32(a,uint32(aJ)+uint32(_consts[18]))
bb=int32(*_u8(a,uint32(c)+uint32(_consts[19])))
aK=base.I32_rotl(a9+(aI+(q^(r|(u^-1))))+ba,bb)
bc= *_i32(a,uint32(aJ)+uint32(_consts[20]))
bd=int32(*_u8(a,uint32(c)+uint32(_consts[21])))
be= *_i32(a,uint32(b+bd<<(uint(Y)%32)))
bf=int32(*_u8(a,uint32(c)+uint32(_consts[22])))
aL=base.I32_rotl(bc+(be+(aH+(s&(t^h)^h))),bf)
aM=c+1
if aM!=32{P=h
Q=aM
R=u
S=q
T=aK
U=aL
V=s
W=t
X=r
aH=P
c=Q
q=R
aI=S
r=T
s=U
t=V
h=W
u=X
continue
}
break
break
}
Z=h
aa=32
ab=r
ac=s
ad=q
ae=aK
af=aL
ag=t
ah=u
aN=Z
d=aa
v=ab
w=ac
aO=ad
x=ae
y=af
z=ag
i=ah
for{bg=int32(*_u8(a,uint32(d)+uint32(_consts[17])))
ai=2
bh= *_i32(a,uint32(b+bg<<(uint(ai)%32)))
aP=int32(uint32(d)>>(uint(ai)%32))&1073741820
bi= *_i32(a,uint32(aP)+uint32(_consts[18]))
bj=int32(*_u8(a,uint32(d)+uint32(_consts[19])))
aQ=base.I32_rotl(bh+(aO+(y&(v^i)^i))+bi,bj)
bk= *_i32(a,uint32(aP)+uint32(_consts[20]))
bl=int32(*_u8(a,uint32(d)+uint32(_consts[21])))
bm= *_i32(a,uint32(b+bl<<(uint(ai)%32)))
bn=int32(*_u8(a,uint32(d)+uint32(_consts[22])))
aR=base.I32_rotl(bk+(bm+(aN+(z^(x|(w^-1))))),bn)
aS=d+1
if aS!=48{Z=z
aa=aS
ab=y
ac=x
ad=i
ae=aR
af=aQ
ag=w
ah=v
aN=Z
d=aa
v=ab
w=ac
aO=ad
x=ae
y=af
z=ag
i=ah
continue
}
break
break
}
aj=z
ak=48
al=v
am=i
an=aR
ao=aQ
ap=x
aq=y
ar=w
aT=aj
e=ak
A=al
aU=am
B=an
C=ao
D=ap
j=aq
E=ar
for{bo=int32(*_u8(a,uint32(e)+uint32(_consts[17])))
as=2
bp= *_i32(a,uint32(b+bo<<(uint(as)%32)))
aV=int32(uint32(e)>>(uint(as)%32))&1073741820
bq= *_i32(a,uint32(aV)+uint32(_consts[18]))
br=int32(*_u8(a,uint32(e)+uint32(_consts[19])))
aW=base.I32_rotl(bp+(aU+(A^(C^D)))+bq,br)
bs= *_i32(a,uint32(aV)+uint32(_consts[20]))
bt=int32(*_u8(a,uint32(e)+uint32(_consts[21])))
bu= *_i32(a,uint32(b+bt<<(uint(as)%32)))
bv=int32(*_u8(a,uint32(e)+uint32(_consts[22])))
aX=base.I32_rotl(bs+(bu+(aT+(E&(B^j)^j))),bv)
aY=e+1
if aY!=64{aj=E
ak=aY
al=D
am=A
an=aX
ao=aW
ap=C
aq=B
ar=j
aT=aj
e=ak
A=al
aU=am
B=an
C=ao
D=ap
j=aq
E=ar
continue
}
break
break
}
*_i32(a,uint32(l0)+28)=j+at
*_i32(a,uint32(l0)+24)=C+au
*_i32(a,uint32(l0)+20)=aW+av
*_i32(a,uint32(l0)+16)=A+aw
*_i32(a,uint32(l0)+12)=D+ax
*_i32(a,uint32(l0)+8)=B+ay
*_i32(a,uint32(l0)+4)=aX+az
*_i32(a,uint32(l0))=E+aA
base.MemoryFill(m,b,int32(0),int32(64))
m.G0=b- -64
return
}
func Fn4412(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,aa,ab,ac,b,ad,w,ae,i,af,ag,x,y,ah,c,j int32
var ai,z,aj,ak,A,B,C,D,E,F,G,al,k,am,an,ao int32
var H,l,f,ap,n,aq,ar,I,as,J,at,au,av,aw,g,K int32
var L,ax,o,ay,az,aA,aB,aC,N,O,p,h,P,q,Q,d int32
var aD,aE,aF,aG,r,aH,aI,aJ,aK,aL,aM,aN,aO,R,aP,aQ int32
var aR,S,s,aS,T,t,U,V,aT,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,e,u,W,a4,a5,a6,a7,X,Y int32
var a8,a9,ba,Z int64
_=a4
v=0
aa=m.G0
ab=m.G4
if aa-ab<65536{goto m
}
ac=m.G0
b=ac-576
m.G0=b
ad= *_i32(a,uint32(l0)+28)
if ad!=2{goto n
}
i=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af==6{goto o
}
x=1
y=Fn11520(m,i,x)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if y!=0{c=y
goto g
}
D=9
E=i
F=x
G=4
p:Fn11503(m,D,F,0,G,E)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=b+576
return
m:base.Wasm_trap_unreachable()
for{}
h:k= *(*int32)(unsafe.Add(a,_consts[23]))
if k==23254548{goto q
}
ao=int32(*_u8(a,uint32(b)+568))
if ao&1==0{goto d
}
H=0
l= *(*int32)(unsafe.Add(a,_consts[24]))
if l==H{goto e
}
f= *(*int32)(unsafe.Add(a,_consts[25]))
if f==0{goto e
}
ap=Fn37997(m,l)
a=m.M
n=Fn695(m,0,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if n==0{goto r
}
J=0
at= *(*int32)(unsafe.Add(a,_consts[6]))
au=Fn675(m,f,l,ap,J,J,n,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn696(m,n)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if au<0{goto e
}
s:g= *(*int32)(unsafe.Add(a,_consts[24]))
K=59
L=Fn37989(m,g,K)
a=m.M
ax=int32(*_u8(a,uint32(L)))
if ax==K{goto t
}
o=0
u:if o==0{goto v
}
aA=Fn11472(m,g,o-g)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
p=1
h=aA
i:P= *_i32(a,uint32(k)+8)
if P==0{goto f
}
q=b+16
Q= -1
d= *(*int32)(unsafe.Add(a,_consts[26]))
if d==0{r=Q
goto j
}
switch int32(1){case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
default:r=Q
}
j:if r==0{goto f
}
*_i32(a,uint32(b))=h
*_i32(a,uint32(b)+4)=P
aH=Fn13850(m,b+540,0,8607330,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(b)+540)
aK=Fn11072(m,aJ,aH,0,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto f
}
aM=0
*(*uint8)(unsafe.Add(a,_consts[27]))=uint8(aM)
f:aN=1
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(aN)
if p==0{goto d
}
Fn11415(m,h)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d:R=0
aP=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if aP==R{goto B
}
*_i64(a,uint32(b)+548)=0
a9= *(*int64)(unsafe.Add(a,_consts[29]))
S= *_i32(a,uint32(c)+16)
s=Fn11462(m,S+21)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i64(a,uint32(b)+556)=base.I64_rotl(a9,int64(32))
*_i32(a,uint32(b)+564)=s
T=20
t=s+T
*_i32(a,uint32(b)+540)=t
*_i32(a,uint32(b)+544)=t+S
*_i32(a,uint32(b)+12)=c+T
U= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=U
ba= *_i64(a,uint32(b)+568)
Z=ba&8
if U!=0{goto k
}
e=s
u=t
W=R
C:a4=27983540
a5= *(*int32)(unsafe.Add(a,_consts[30]))
*(*int32)(unsafe.Add(a,_consts[30]))=a5+W
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=1
*_i32(a,uint32(e)+16)=u-e-20
*_i32(a,uint32(e)+4)=22
a6=0
*_u8(a,uint32(u))=uint8(a6)
*_i32(a,uint32(l1))=e
a7= *_i32(a,uint32(e)+4)
if a7&64!=0{goto D
}
X=262
E: *_i32(a,uint32(l1)+8)=X
if Z==0{goto b
}
Y=0
*(*int32)(unsafe.Add(a,_consts[31]))=Y
*(*uint8)(unsafe.Add(a,_consts[28]))=uint8(Y)
goto b
l:D=C
E=A
F=B
G=0
goto p
n:w=2
Fn11502(m,w,w)
a=m.M
ae=m.ExcPending
if ae==0{A=v
B=v
C=1
goto l
}
a:return
g:j=l0- -64
ai=int32(*_u8(a,uint32(l0)+72))
if ai==4{goto F
}
z=2
aj=Fn11526(m,j,b+568,z)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto h
}
A=j
B=z
C=9
goto l
o:ag= *_i32(a,uint32(i))
c=ag
goto g
F:a8= *_i64(a,uint32(j))
*_i64(a,uint32(b)+568)=a8
goto h
q: *_i32(a,uint32(l1))=c
am=int32(*_u8(a,uint32(c)+4))
if am&64==0{an= *_i32(a,uint32(c))
*_i32(a,uint32(c))=an+1
*_i32(a,uint32(l1)+8)=262
goto b
}
*_i32(a,uint32(l1)+8)=6
goto b
e:aC=int32(*(*uint8)(unsafe.Add(a,_consts[27])))
if aC==0{goto d
}
N= *(*int32)(unsafe.Add(a,_consts[32]))
if N!=0{goto G
}
O=8792238
H:p=H
h=O
goto i
r:Fn641(m,f)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
I=0
Fn10898(m,I,2,9146125,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto s
t:o=L
goto u
v:ay=Fn11471(m,g)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
p=1
h=ay
goto i
G:O=N
goto H
c:r=0
goto j
A:aG= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aG|8192
goto c
z:aF= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aF& -81
goto c
y:aE= *_i32(a,uint32(d)+8)
*_i32(a,uint32(q))=aE
goto c
x:aD= *_i32(a,uint32(d)+4)
*_i32(a,uint32(q))=aD
goto c
w: *_i32(a,uint32(q))=d+32
goto c
B: *_i32(a,uint32(l1))=c
aQ=int32(*_u8(a,uint32(c)+4))
if aQ&64==0{aR= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aR+1
*_i32(a,uint32(l1)+8)=262
goto b
}
*_i32(a,uint32(l1)+8)=6
goto b
k:V=b+16
aT= *(*int32)(unsafe.Add(a,_consts[33]))
aU= *_i32(a,uint32(aT)+32)
aV=m.T0[aU].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+12,b+8,V,128,27983548)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(b)+8)
aY= *_i32(a,uint32(k)+36)
m.T0[aY].(func(*base.Module,int32,int32,int32,int32))(m,V,aV,b+540,base.B2i32(aX==0)&base.B2i32(Z!=0))
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+8)
if a0!=0{goto k
}
a1= *_i32(a,uint32(b)+552)
a2= *_i32(a,uint32(b)+540)
a3= *_i32(a,uint32(b)+564)
e=a3
u=a2
W=a1
goto C
D:X=6
goto E
}
func Fn4586(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var u,D,l,j,g,q,e,k,h,f,d,v,E,r,w,F int32
var G,H,I,s,x,y,z,J,A,R,S,B,C,K,T,L int32
var N,O,P,i,o,U,V,Q,W,a,b,t,p,n int32
u= *(*int32)(unsafe.Add(c,uint32(l0)))
D= *(*int32)(unsafe.Add(c,uint32(l1)))
l=u+D
if D==0{goto g
}
if l3==0{goto g
}
j=l2
g=u
i:q=g+1
e=int32(*(*int8)(unsafe.Add(c,uint32(g))))
k=e&255
if 0<=e{goto j
}
h= -1
if k==128{a=q
b=h
goto a
}
if k==255{a=q
b=h
goto a
}
if q==l{goto k
}
f=g+2
d=int32(*(*uint8)(unsafe.Add(c,uint32(g)+1)))
if 4294967173<=uint32(e){goto l
}
if uint32(d)<48{goto c
}
m:if 57<uint32(d){goto e
}
if uint32(l)<=uint32(f){goto n
}
v=g+3
E=int32(*(*uint8)(unsafe.Add(c,uint32(g)+2)))
if 125<uint32((E+127)&255){a=v
b=h
goto a
}
if uint32(l)<=uint32(v){a=v
b=h
goto a
}
r=g+4
w=int32(*(*uint8)(unsafe.Add(c,uint32(g)+3)))
if 9<uint32((w-48)&255){a=r
b=h
goto a
}
F=10
G=((k*F+d)*126+E)*F
if uint32((e+112)&255)<=83{goto o
}
s=w+G-1687218
if 39419<uint32(s){a=r
b=h
goto a
}
x=205
y=0
p:z=x+y
J=1
A=z>>(uint(J)%32)
R=int32(*(*uint16)(unsafe.Add(c,uint32(z&2147483646<<(uint(J)%32))+uint32(_consts[34]))))
if uint32(s)<uint32(R){goto q
}
S=int32(*(*uint16)(unsafe.Add(c,uint32(z<<1|2)+uint32(_consts[34]))))
if uint32(s&65535)<=uint32(S){K=A
goto r
}
B=x
C=A+1
s:if C<=B{x=B
y=C
goto p
}
K= -1
r:T=int32(*(*uint16)(unsafe.Add(c,uint32(K<<1)+uint32(_consts[35]))))
a=r
b=s+T
a: *(*int32)(unsafe.Add(c,uint32(j)))=b
t=j+4
if uint32(l)<=uint32(a){p=t
n=a
goto d
}
if uint32(t)<uint32(l2+l3<<2){j=t
g=a
goto i
}
p=t
n=a
d: *(*int32)(unsafe.Add(c,uint32(l0)))=n
*(*int32)(unsafe.Add(c,uint32(l1)))=l-n
return(p-l2)>>2
g:p=l2
n=u
goto d
j:a=q
b=k
goto a
k: *(*int32)(unsafe.Add(c,uint32(j)))= -1
p=j+4
n=l
goto d
c:N=d+ -64
if 6<uint32((e+95)&255){goto f
}
if d==127{goto f
}
if 96<uint32(N&255){goto f
}
if base.I32_extend8_s(d)<0{goto t
}
O= -64
u:a=f
b=k*96+d+O+43110
goto a
e:if 6<=uint32((e+86)&255){goto v
}
if uint32((d+1)&255)<162{goto c
}
w:if 4294967287<uint32(e){goto x
}
L= -170
y:a=f
b=(L+k)*94+d+57183
goto a
l:if 83<uint32((e+112)&255){goto e
}
if 47<uint32(d){goto m
}
goto e
n: *(*int32)(unsafe.Add(c,uint32(j)))= -1
p=j+4
n=f
goto d
o:H=w+G
if 2924793<uint32(H){goto z
}
I=H-1810682
A:a=r
b=I
goto a
z:I= -1
goto A
q:B=A-1
C=y
goto s
v:if uint32(e)<4294967288{goto c
}
if 162<=uint32((d+1)&255){goto w
}
goto c
x:L= -242
goto y
f:if d==127{a=f
b=h
goto a
}
if 190<uint32(N&255){a=f
b=h
goto a
}
P=k*192+d
i=P-24832
if uint32(i)<6443{goto b
}
o=P-24768
if uint32(i)<=7870{goto B
}
if uint32(i)<16698{goto b
}
if uint32(i)<=16702{goto C
}
if 80<uint32(o-24080){goto b
}
Q=int32(*(*uint16)(unsafe.Add(c,uint32(o<<1)+uint32(_consts[36]))))
if Q==0{goto b
}
a=f
b=Q
goto a
t:O= -65
goto u
b:if uint32(e)<4294967210{goto h
}
if uint32((e+80)&255)<72{goto h
}
if 160<uint32(d){a=f
b=h
goto a
}
h:W=int32(*(*uint16)(unsafe.Add(c,uint32(i<<1)+uint32(_consts[37]))))
a=f
b=W
goto a
B:if i==6499{goto b
}
if i==7615{goto b
}
if 4294967282<uint32(o-7830){goto b
}
if i==7807{goto b
}
U=int32(*(*uint16)(unsafe.Add(c,uint32(o<<1)+uint32(_consts[38]))))
a=f
b=U
goto a
C:V=int32(*(*uint16)(unsafe.Add(c,uint32(o<<1)+uint32(_consts[39]))))
a=f
b=V
goto a
}
func Fn4731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,n,F,G,H,I,J,K,u,aL,aM,L,N,O,P,v int32
var d,b,g,c,Q,R,S,T,U,V,w,aN,aO,W,X,Y int32
var p,aP,aQ,j,aR,aS,q,r,Z,aa,ab,ac,ad,ae,x,aT int32
var aU,af,ag,y,ah,ai,aj,ak,al,am,z,aV,aW,an,ao,ap int32
var o,aq,ar,aX,aY,aZ,A,as,at,au,av,aw,ax,B,a0,a1 int32
var ay,az,aA,k,C,D,a2,a3,a4,a5,a6,s,t,aB,aC,aD int32
var aE,aF,aG,E,a7,a8,aH,aI,e,f,aJ,aK,h,i int32
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(l-n)<uint32(l1){goto d
}
if l1==0{h=l
i=n
goto b
}
O=l
P=n
e:v=l0
d=O
b=P
g=l1+1
f:c= *_i32(a,uint32(v))
if uint32(c)<=127{goto g
}
if uint32(c)<=2047{goto h
}
j=g-2
if c&-2048==55296{goto i
}
if 65535<uint32(c){goto j
}
k:y=g+1
if uint32(d-b)<uint32(y){goto l
}
ap=d
o=b
m:aq=63
ar=128
aX=c&aq|ar
*_u8(a,uint32(o)+2)=uint8(aX)
aY=int32(uint32(c)>>12)|224
*_u8(a,uint32(o))=uint8(aY)
aZ=int32(uint32(c)>>6)&aq|ar
*_u8(a,uint32(o)+1)=uint8(aZ)
e=ap
f=o+3
c:aJ=1
aK=g-aJ
if aK!=aJ{v=v+4
d=e
b=f
g=aK
goto f
}
h=e
i=f
b: *_i32(a,uint32(l2)+4)=h
*_i32(a,uint32(l2))=i
return
d:F= *_i32(a,uint32(l2)+24)
G=1
H=l-F-20
I=int32(uint32(H)>>(uint(G)%32))
if uint32(l1)<uint32(I){goto n
}
J=l1
o:K=J+H
u=Fn11479(m,F,G,K,21)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if u==0{h=l
i=n
goto b
}
aM= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
L=20
N=u+L
O=K+N
P=N+(n-aM)-L
goto e
n:J=I
goto o
a:return
g: *_u8(a,uint32(b))=uint8(c)
e=d
f=b+1
goto c
h:if uint32(d-b)<uint32(g){goto p
}
Y=d
p=b
q:aP=c&63|128
*_u8(a,uint32(p)+1)=uint8(aP)
aQ=int32(uint32(c)>>6)|192
*_u8(a,uint32(p))=uint8(aQ)
e=Y
f=p+2
goto c
p:Q= *_i32(a,uint32(l2)+24)
R=1
S=d-Q-20
T=int32(uint32(S)>>(uint(R)%32))
if uint32(g)<uint32(T){goto r
}
U=g
s:V=U+S
w=Fn11479(m,Q,R,V,21)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if w==0{h=d
i=b
goto b
}
aO= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=w
W=20
X=w+W
Y=X+V
p=b-aO+X-W
goto q
r:U=T
goto s
j:if uint32(c)<=1114111{goto t
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=b
Fn4757(m,c,3526,l2)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
s= *_i32(a,uint32(l2)+4)
t= *_i32(a,uint32(l2))
if uint32(j)<=uint32(s-t){e=s
f=t
goto c
}
aB= *_i32(a,uint32(l2)+24)
aC=1
aD=s-aB-20
aE=int32(uint32(aD)>>(uint(aC)%32))
if uint32(j)<uint32(aE){goto u
}
aF=j
v:aG=aF+aD
E=Fn11479(m,aB,aC,aG,21)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if E==0{h=s
i=t
goto b
}
a8= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=E
aH=20
aI=E+aH
e=aI+aG
f=aI+(t-a8)-aH
goto c
i:aR= *_i32(a,uint32(l2)+20)
if aR==4{goto k
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=b
Fn4757(m,c,3526,l2)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
q= *_i32(a,uint32(l2)+4)
r= *_i32(a,uint32(l2))
if uint32(j)<=uint32(q-r){e=q
f=r
goto c
}
Z= *_i32(a,uint32(l2)+24)
aa=1
ab=q-Z-20
ac=int32(uint32(ab)>>(uint(aa)%32))
if uint32(j)<uint32(ac){goto w
}
ad=j
x:ae=ad+ab
x=Fn11479(m,Z,aa,ae,21)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if x==0{h=q
i=r
goto b
}
aU= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=x
af=20
ag=x+af
e=ag+ae
f=ag+(r-aU)-af
goto c
w:ad=ac
goto x
l:ah= *_i32(a,uint32(l2)+24)
ai=1
aj=d-ah-20
ak=int32(uint32(aj)>>(uint(ai)%32))
if uint32(y)<uint32(ak){goto y
}
al=y
z:am=al+aj
z=Fn11479(m,ah,ai,am,21)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if z==0{h=d
i=b
goto b
}
aW= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=z
an=20
ao=z+an
ap=ao+am
o=b-aW+ao-an
goto m
y:al=ak
goto z
t:A=g+2
if uint32(d-b)<uint32(A){goto A
}
aA=d
k=b
B:C=63
D=128
a2=c&C|D
*_u8(a,uint32(k)+3)=uint8(a2)
a3=int32(uint32(c)>>18)|240
*_u8(a,uint32(k))=uint8(a3)
a4=int32(uint32(c)>>6)&C|D
*_u8(a,uint32(k)+2)=uint8(a4)
a5=int32(uint32(c)>>12)&C|D
*_u8(a,uint32(k)+1)=uint8(a5)
e=aA
f=k+4
goto c
A:as= *_i32(a,uint32(l2)+24)
at=1
au=d-as-20
av=int32(uint32(au)>>(uint(at)%32))
if uint32(A)<uint32(av){goto C
}
aw=A
D:ax=aw+au
B=Fn11479(m,as,at,ax,21)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if B==0{h=d
i=b
goto b
}
a1= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=B
ay=20
az=B+ay
aA=az+ax
k=b-a1+az-ay
goto B
C:aw=av
goto D
u:aF=aE
goto v
}
func Fn4951(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,n,f,v,g,ad,w,ae int64
var af,ag,ah,b,ai,aj,x,ak,y,al,am,an,o,p,ao,ap int32
var aq,ar,as,at,au,c,d,h,av,q,aw,r,z,ax,A,B int32
var C,ay,e,D,az,aA,E,F,G,aB,aC,H,aD,aE,I,aF int32
var J,aG,aH,K,aI,s,L,aJ,aK,i,j,N,O,aL,aM,t int32
var aN,P,Q,R,aO,aP,aQ,aR,aS,S,aT,aU,aV,aW,T,aX int32
var aY,aZ,a0,U,a1,a2,a3,a4,V,a5,a6,a7,a8,a9,W,ba int32
var bb,bc,bd,u,be,X,bf,bg,bh,bi,Y,bj,bk,bl,bm,Z int32
var bn,bo,bp,bq,aa,br,bs,bt,bu,bv,k,bw,bx,ab,by,bz int32
var bA,bB,bC,bD,ac,bE int32
l=0
af=m.G0
ag=m.G4
if af-ag<65536{goto h
}
ah=m.G0
b=ah-80
m.G0=b
ai= *_i32(a,uint32(l0)+28)
aj=int32(*_u8(a,uint32(l0)+24))
x=0
*_i32(a,uint32(b)+72)=x
ak= *(*int32)(unsafe.Add(a,_consts[40]))
*_i32(a,uint32(b)+52)=ak
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b+72
if aj==8{goto i
}
y=x
j:al=Fn11539(m,ai,y,9600784,b+48)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto b
}
an= *_i32(a,uint32(b)+76)
o= *_i32(a,uint32(an))
p= *_i32(a,uint32(o-8))
if p==0{goto k
}
ar= *_i32(a,uint32(p)+8)
if uint32(ar)<=1{goto l
}
c= *_i32(a,uint32(p))
d= *_i32(a,uint32(b)+72)
if d==0{goto f
}
h= *_i32(a,uint32(d)+24)
if h==0{goto c
}
av=int32(*_u8(a,uint32(d)+8))
if av&4!=0{goto m
}
C= *_i32(a,uint32(d)+20)
if C==0{goto c
}
ay= *_i32(a,uint32(d)+16)
e=ay+24
D=C<<5
g=l
n:az=int32(*_u8(a,uint32(e-16)))
if az!=0{goto o
}
w=g
p:E=32
F=D-E
if F!=0{e=e+E
D=F
g=w
goto n
}
c:G= *_i32(a,uint32(c))
aB= *_i32(a,uint32(G)+4)
aC= *_i32(a,uint32(aB)+96)
H=m.T0[aC].(func(*base.Module,int32)int32)(m,G)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if H!=h{goto q
}
J= *_i32(a,uint32(c))
aG= *_i32(a,uint32(J)+4)
aH= *_i32(a,uint32(aG)+128)
K=m.T0[aH].(func(*base.Module,int32)int32)(m,J)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
s= *_i32(a,uint32(b)+72)
L= *_i32(a,uint32(s)+20)
if L!=0{goto r
}
s:R= *_i32(a,uint32(c))
aO= *_i32(a,uint32(R)+4)
aP= *_i32(a,uint32(aO)+56)
aQ=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,R,K)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto f
}
aS=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if aS&1==0{goto g
}
S= *_i32(a,uint32(c))
aT= *_i32(a,uint32(S)+4)
aU= *_i32(a,uint32(aT)+108)
aV=m.T0[aU].(func(*base.Module,int32)int32)(m,S)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{goto g
}
T= *_i32(a,uint32(c))
aX= *_i32(a,uint32(T)+4)
aY= *_i32(a,uint32(aX)+116)
aZ=m.T0[aY].(func(*base.Module,int32)int32)(m,T)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
U= *_i32(a,uint32(c))
a1= *_i32(a,uint32(U)+4)
a2= *_i32(a,uint32(a1)+108)
a3=m.T0[a2].(func(*base.Module,int32)int32)(m,U)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
V= *_i32(a,uint32(c))
a5= *_i32(a,uint32(V)+4)
a6= *_i32(a,uint32(a5)+112)
a7=m.T0[a6].(func(*base.Module,int32)int32)(m,V)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn5089(m,aZ,a3,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
f:W= *_i32(a,uint32(c))
ba= *_i32(a,uint32(W)+4)
bb= *_i32(a,uint32(ba)+8)
bc=m.T0[bb].(func(*base.Module,int32)int32)(m,W)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto t
}
u=2
be=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if be&1==0{k=u
goto d
}
X= *_i32(a,uint32(c))
bf= *_i32(a,uint32(X)+4)
bg= *_i32(a,uint32(bf)+108)
bh=m.T0[bg].(func(*base.Module,int32)int32)(m,X)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh==0{k=u
goto d
}
Y= *_i32(a,uint32(c))
bj= *_i32(a,uint32(Y)+4)
bk= *_i32(a,uint32(bj)+116)
bl=m.T0[bk].(func(*base.Module,int32)int32)(m,Y)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
Z= *_i32(a,uint32(c))
bn= *_i32(a,uint32(Z)+4)
bo= *_i32(a,uint32(bn)+108)
bp=m.T0[bo].(func(*base.Module,int32)int32)(m,Z)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
aa= *_i32(a,uint32(c))
br= *_i32(a,uint32(aa)+4)
bs= *_i32(a,uint32(br)+112)
bt=m.T0[bs].(func(*base.Module,int32)int32)(m,aa)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn5089(m,bl,bp,bt)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
k=u
d: *_i32(a,uint32(l1)+8)=k
bw=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if bw&4==0{goto b
}
bx= *_i32(a,uint32(c)+4)
ab= *_i32(a,uint32(c))
by= *_i32(a,uint32(ab)+4)
bz= *_i32(a,uint32(by)+144)
bA=m.T0[bz].(func(*base.Module,int32)int32)(m,ab)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn5090(m,bx,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
b:m.G0=b+80
return
h:base.Wasm_trap_unreachable()
for{}
i:y=l0+16
goto j
a:return
k:ao= *_i32(a,uint32(o)+16)
ap= *_i32(a,uint32(ao)+4)
*_i32(a,uint32(b))=ap
Fn13876(m,0,9048228,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
l:as= *_i32(a,uint32(o)+16)
at= *_i32(a,uint32(as)+4)
*_i32(a,uint32(b)+16)=at
Fn13876(m,0,9022407,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
e:bD=int32(*_u8(a,uint32(l0)+24))
if bD==8{goto u
}
ac=2
v:Fn11511(m,ac,8422077,0)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
goto b
m:q= *_i32(a,uint32(d)+20)
if q==h{goto c
}
if q==0{goto c
}
aw= *_i32(a,uint32(d)+16)
r=aw+8
z=q<<4
n=l
f=l
w:ax=int32(*_u8(a,uint32(r)))
if ax!=0{goto x
}
v=f
y:A=16
B=z-A
if B!=0{r=r+A
z=B
n=n+1
f=v
goto w
}
goto c
x:if n!=f{goto e
}
v=f+1
goto y
o:aA= *_i32(a,uint32(e))
if aA!=0{goto e
}
ad= *_i64(a,uint32(e-8))
if ad!=g{goto e
}
w=g+1
goto p
q:aE=int32(*_u8(a,uint32(l0)+24))
*_i32(a,uint32(b)+36)=h
*_i32(a,uint32(b)+32)=H
if aE==8{goto z
}
I=2
A:Fn11511(m,I,8484196,b+32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
z:I=1
goto A
r:aJ= *_i32(a,uint32(s)+8)
aK= *_i32(a,uint32(s)+16)
i=0
j=aK
N=L
B:O=j+8
aL=int32(*_u8(a,uint32(O)))
if aL!=0{goto C
}
P=i
D:Q=N-1
if Q!=0{i=P
j=j+(32-aJ<<2&16)
N=Q
goto B
}
goto s
C:aM= *_i32(a,uint32(O))
ae= *_i64(a,uint32(j))
t=K+i*24
aN=253
*_u8(a,uint32(t)+16)=uint8(aN)
*_i32(a,uint32(t)+8)=aM
*_i64(a,uint32(t))=ae
P=i+1
goto D
t:k=3
goto d
u:ac=1
goto v
}
func Fn5246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,Q,b,h,l,o,n,x,R,S,T,U,y,V,W,X int32
var Y,Z,aa,ab,ac,p,ad,ae,af,ag,ah,z,ai,aj,d,ak int32
var A,q,r,B,al,am,an,ao,ap,aq,C,e,g,ar,as,at int32
var s,au,av,aw,ax,ay,az,aA,aB,i,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,c,aT,aU,aV,aW int32
var aX,D,aY,E,F,G,H,I,t,j,aZ,a0,u,k,v,J int32
var a1,a2,K,a3,L,N,O,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var f,bd,P,be int32
var bf,bg int64
_,_,_,_,_,_=au,aE,aI,aM,aO,aX
w=0
Q=m.G0
b=Q-192
m.G0=b
*_i32(a,uint32(b)+188)=w
h= *_i32(a,uint32(l0)+20)
l=w
m:o=l+h
n=int32(*_u8(a,uint32(o+20)))
if uint32((n-48)&255)<10{goto h
}
if uint32((n&223-65)&255)<26{goto h
}
x=n-43
if 3<uint32(x){goto i
}
if x==1{goto i
}
h:l=l+1
goto m
n:if l==0{goto b
}
if n!=58{goto b
}
R=int32(*_u8(a,uint32(o+21)))
if R!=47{goto b
}
S=int32(*_u8(a,uint32(o+22)))
if S!=47{goto b
}
T= *_i32(a,uint32(h)+16)
if 7<=uint32(T){goto o
}
p:Y= *(*int32)(unsafe.Add(a,_consts[42]))
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f=Z
c:m.G0=b+192
return f
i:goto n
q:P=1
*_i32(a,uint32(b)+24)=P
*_i64(a,uint32(b)+16)= -4294967295
Fn13872(m,P,9513995,b+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
r: *_i32(a,uint32(b)+8)=e
*_i64(a,uint32(b))=30064771073
Fn13872(m,1,9513995,b)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:ab= *_i32(a,uint32(l0)+24)
if ab!=0{goto g
}
ac=int32(*_u8(a,uint32(l0)+28))
if ac!=0{goto g
}
p=0
ad= *(*int32)(unsafe.Add(a,_consts[43]))
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!= -1{goto g
}
ag= *(*int32)(unsafe.Add(a,_consts[44]))
if ag!=0{f=p
goto c
}
ah= *_i32(a,uint32(l0)+20)
z=ah+20
if l1==8{goto s
}
Fn13863(m,1,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
f=p
goto c
o:U= *_i32(a,uint32(h)+20)
y=h+23
V= *_i32(a,uint32(y))
if U^1701603686|(V^791624293)==0{goto b
}
W= *_i32(a,uint32(h)+20)
X= *_i32(a,uint32(y))
if W^1918986352|(X^791624306)==0{goto b
}
goto p
a:return 0
g:d=Fn5176(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if d!=0{goto t
}
*(*int32)(unsafe.Add(a,_consts[45]))=0
aS=1
*(*uint8)(unsafe.Add(a,_consts[46]))=uint8(aS)
c=Fn5247(m,l0,l1,b+188)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if c!=0{goto u
}
Fn13874(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn13875(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+188)
f=bc
goto c
s:Fn13863(m,2,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=p
goto c
t:A= *_i32(a,uint32(d))
if A==0{goto e
}
q= *(*int32)(unsafe.Add(a,_consts[47]))
if q==0{goto d
}
r= *_i32(a,uint32(q))
if r==0{goto d
}
B= *_i32(a,uint32(q)+12)
if B==0{goto d
}
al=int32(*_u8(a,uint32(B)))
if al==1{goto d
}
am=int32(*_u8(a,uint32(r)+24))
if am!=73{goto d
}
an= *_i32(a,uint32(r)+16)
switch an-4{case 0,12:goto e
default:}
d:ao=Fn13298(m,28089272,A)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto e
}
aq=int32(*_u8(a,uint32(d)+297))
if aq!=1{goto e
}
C= *_i32(a,uint32(d))
e= *_i32(a,uint32(C)+16)
if 4294967289<=uint32(e){goto r
}
if e== -8{goto q
}
g=Fn11462(m,e+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(g)+3)=as
at= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(g))=at
if e==0{goto j
}
if e==0{goto j
}
base.MemoryCopy(m,g+7,C+20,e)
j:s=0
*_u8(a,uint32(e+g+7))=uint8(s)
au=Fn11238(m,g,s,b+40,s)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn11415(m,g)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e:ax= *_i32(a,uint32(d)+300)
ay= *_i32(a,uint32(d)+308)
Fn13866(m,ax,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(d)+280)
aB= *(*int32)(unsafe.Add(a,_consts[50]))
i=aA&(aB^ -1)
if i!=0{goto v
}
w:aQ=Fn5167(m,d,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f=aQ
goto c
v:if i&1!=0{goto x
}
y:if i&2!=0{goto z
}
A:if i&4!=0{goto B
}
C:aO=27990256
aP= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=aP|i
goto w
x:aC= *(*int32)(unsafe.Add(a,_consts[51]))
aD= *_i32(a,uint32(aC)+292)
aE=Fn11840(m,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto y
z:aG= *(*int32)(unsafe.Add(a,_consts[51]))
aH= *_i32(a,uint32(aG)+296)
aI=Fn11840(m,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto A
B:aK= *(*int32)(unsafe.Add(a,_consts[51]))
aL= *_i32(a,uint32(aK)+300)
aM=Fn11840(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto C
u:aU=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if aU==1{goto D
}
E:aX=28088664
D= *(*int32)(unsafe.Add(a,_consts[53]))
*(*int32)(unsafe.Add(a,_consts[53]))=D|4096
bf= *(*int64)(unsafe.Add(a,_consts[54]))
bg= *(*int64)(unsafe.Add(a,_consts[55]))
Fn11392(m,c,bf,bg)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
E= *_i32(a,uint32(c)+304)
if E==0{goto f
}
F= *_i32(a,uint32(c)+68)
if F==0{goto f
}
G= *_i32(a,uint32(c)+312)
H=G+E<<4
I= *_i32(a,uint32(c)+72)
t=G
j=I
F:aZ=int32(*_u8(a,uint32(j)+24))
if aZ==145{goto G
}
N=t
H:O=j+28
if uint32(O)<uint32(I+F*28){t=N
j=O
goto F
}
f: *(*int32)(unsafe.Add(a,_consts[53]))=D
a4=Fn5244(m,c)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn13874(m)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn13875(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn5167(m,a4,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f=a8
goto c
D:aV= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(c)+300)=aV
aW= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(c)+308)=aW
goto E
G:a0= *_i32(a,uint32(j)+4)
u= *_i32(a,uint32(a0)+16)
k=t
I:v= *_i32(a,uint32(k+4))
if v==u{goto k
}
J= *_i32(a,uint32(v)+16)
a1= *_i32(a,uint32(u)+16)
if J==a1{goto J
}
l:K=k+16
if uint32(K)<uint32(H){k=K
goto I
}
goto f
K:a3= *_i32(a,uint32(j)+16)
*_i32(a,uint32(k+12))=a3
L=k+16
if uint32(H)<=uint32(L){goto f
}
N=L
goto H
k:goto K
J:a2=Fn37983(m,v+20,u+20,J)
a=m.M
if a2==0{goto k
}
goto l
goto l
}
func Fn5653(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,r,ae,j,af,h,d,ag,ah,k,ai,B,aj,s,t int32
var C,D,E,l,F,n,G,ak,u,al,o,am,H,an,ao,I int32
var p,ap,aq,ar,as,at,J,v,au,av,K,aw,ax,ay,L,q int32
var w,az,aA,N,aB,O,aC,P,x,aD,y,Q,R,aE,S,aF int32
var aG,aH,T,c,U,aI,aJ,aK,V,aL,aM,aN,i,aO,aP,aQ int32
var aR,W,aS,aT,X,aU,Y,aV,aW,aX,aY,Z,aZ,a0,a1,a2 int32
var z,e,a3,a4,aa,a5,ab,a6,a7,a8,a9,ba,bb,bc,A,f int32
var bd,be,ac,bf,ad,bg int32
_=aJ
g=m.G0
b=g+ -64
m.G0=b
*_i32(a,uint32(b)+56)=0
r= *_i32(a,uint32(l0)+28)
if uint32(r-5)<=4294967292{goto q
}
h=l0+48
d= *(*int32)(unsafe.Add(a,_consts[57]))
ag=int32(*_u8(a,uint32(l0)+56))
if ag==8{goto r
}
u=d
s:if u!=0{goto t
}
Fn11503(m,9,1,0,18,h)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=b- -64
return
q:Fn11502(m,2,4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
af=m.ExcPending
if af==0{goto b
}
a:return
f:if r!=2{goto u
}
ay= *_i32(a,uint32(h))
L= *_i32(a,uint32(ay-16))
if L!=0{Q=9242758
R=L
goto g
}
v:S=0
Fn13876(m,S,9048978,S)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
t:as= *_i32(a,uint32(u)+4)
Fn11503(m,3,1,as+20,0,h)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
c:o=l0- -64
am=int32(*_u8(a,uint32(l0)+72))
if am!=6{goto w
}
I= *_i32(a,uint32(o))
if I!=0{p=I
goto h
}
J=0
goto f
r:if d==0{goto c
}
ah= *_i32(a,uint32(h))
k= *_i32(a,uint32(ah)+16)
if k==d{goto c
}
ai=int32(*_u8(a,uint32(d)+16))
if ai&1!=0{goto x
}
E=k
y:l= *_i32(a,uint32(E)+8)
F=base.B2i32(l==d)
if l==d{n=F
goto d
}
if l!=0{E=l
goto y
}
n=F
d:G=n
z:if G!=0{goto c
}
ak= *(*int32)(unsafe.Add(a,_consts[57]))
u=ak
goto s
x:B= *_i32(a,uint32(k)+312)
if B==0{goto A
}
aj= *_i32(a,uint32(k)+328)
s=aj
t=B-1
B:C= *_i32(a,uint32(s))
D=base.B2i32(C==d)
if C==d{n=D
goto d
}
if t!=0{s=s+4
t=t-1
goto B
}
n=D
goto d
A:G=0
goto z
h:ap= *_i32(a,uint32(p)+16)
aq=Fn37997(m,p+20)
a=m.M
if ap==aq{J=p
goto f
}
Fn11503(m,9,2,0,16,o)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
w:H=Fn11520(m,o,2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if H!=0{p=H
goto h
}
Fn11503(m,9,2,0,16,o)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
i:aI=int32(*_i8(a,uint32(U)+20))
*_i32(a,uint32(b)+40)=T
*_i32(a,uint32(b)+36)=aI
*_i32(a,uint32(b)+32)=J+20
aJ=Fn13850(m,g+-4,0,9562865,g+-32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
C:V=Fn36648(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if V!=0{goto D
}
aN= *_i32(a,uint32(b)+60)
i=Fn36649(m,c,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+60)
Fn11415(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if i==0{goto E
}
if i==0{goto F
}
aT= *_i32(a,uint32(i)+28)
X=aT
G:if X!=3{goto j
}
Fn36628(m,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Y=Fn13254(m)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=Y
Fn13263(m,Y)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
H:aX=Fn36660(m,c,g+-8)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
switch aX+2{case 0,2:goto I
case 1:goto k
default:}
a7= *_i32(a,uint32(b)+56)
Fn11571(m,l1,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+56)
Fn38023(m,a9)
a=m.M
goto H
J:aG= *_i32(a,uint32(q)+16)
if aG==1{T=x
c=y
U=q
goto i
}
Fn11511(m,3,8660877,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
g:aE= *(*int32)(unsafe.Add(a,_consts[58]))
T=Q
c=R
U=aE
goto i
l:if r!=4{goto K
}
w=l0+96
az=int32(*_u8(a,uint32(l0)+104))
if az==6{goto L
}
N=Fn11520(m,w,4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if N!=0{P=N
goto m
}
O=4
Fn11503(m,9,O,0,O,w)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
u:v=l0+80
au=int32(*_u8(a,uint32(l0)+88))
if au==6{goto M
}
K=Fn11520(m,v,3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if K!=0{q=K
goto l
}
Fn11503(m,9,3,0,4,v)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
M:av= *_i32(a,uint32(v))
q=av
goto l
K:x=9242758
N:aD= *_i32(a,uint32(h))
y= *_i32(a,uint32(aD-16))
if y==0{goto v
}
if q!=0{goto J
}
Q=x
R=y
goto g
m:x=P+20
goto N
L:aA= *_i32(a,uint32(w))
P=aA
goto m
D:Fn36628(m,V)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto C
j:Fn36628(m,i)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if c==0{goto O
}
bb= *_i32(a,uint32(c)+892)
if bb==0{goto P
}
bc= *_i32(a,uint32(c)+884)
A=bc
n:f=Fn5583(m,A)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(b))=f+20
Fn10898(m,0,2,8629505,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
ac= *_i32(a,uint32(f)+4)
if ac&64!=0{goto e
}
bf= *_i32(a,uint32(f))
ad=bf-1
*_i32(a,uint32(f))=ad
if ad!=0{goto e
}
if ac&128!=0{goto Q
}
Fn11415(m,f)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
E:if c==0{goto R
}
aR= *_i32(a,uint32(c)+256)
W=aR
S:if W!=3{goto j
}
Fn36628(m,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
R:W=1
goto S
F:X=7
goto G
I:if c==0{goto T
}
a1= *_i32(a,uint32(c)+892)
if a1==0{goto U
}
a2= *_i32(a,uint32(c)+884)
z=a2
o:e=Fn5583(m,z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+16)=e+20
Fn10898(m,0,2,8629359,g+-48)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
aa= *_i32(a,uint32(e)+4)
if aa&64!=0{goto p
}
a5= *_i32(a,uint32(e))
ab=a5-1
*_i32(a,uint32(e))=ab
if ab!=0{goto p
}
if aa&128!=0{goto V
}
Fn11415(m,e)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
p: *_i32(a,uint32(l1)+8)=2
goto b
k:Z=Fn36648(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if Z==0{goto b
}
Fn36628(m,Z)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto k
T:z=9775526
goto o
U:z=9722635
goto o
V:Fn38023(m,e)
a=m.M
*_i32(a,uint32(l1)+8)=2
goto b
O:A=9775526
goto n
P:A=9722635
goto n
Q:Fn38023(m,f)
a=m.M
goto e
}
func Fn6513(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ap,aq,ar,b,c,as,at,au,av,e,aw,H,ax,I,ay,az int32
var h,n,J,o,aA,p,aB,aC,K,aD,L,N,O,P,aE,i int32
var q,Q,r,aF,s,aG,aH,R,aI,t,S,T,U,V,u,aJ int32
var v,W,w,aK,x,aL,aM,X,aN,Y,y,Z,aO,j,aP,aQ int32
var aR,aa,aS,aT,aU,aV,z,aW,aX,aY,aZ,ab,d,a0,A,ac int32
var k,l,ad,a1,a2,B,a3,a4,ae,a5,a6,a7,af,a8,ag,a9 int32
var f,ba,bb,ah,bc,C,bd,be,D,bf,E,bg,bh,bi,g,ai int32
var bj,aj,F,G,bk,bl,bm,ak,bn,al,am,bo,an,bp,ao,bq int32
_,_,_,_,_,_=ay,aB,aG,aL,bg,bl
ap=m.G0
aq=m.G4
if ap-aq<65536{goto e
}
ar=m.G0
b=ar-16
m.G0=b
*_i64(a,uint32(b)+8)=0
if l1|l2==0{goto b
}
c=Fn11437(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(c)+16)=6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
at=0
*_u8(a,uint32(c)+26)=uint8(at)
au= *(*int32)(unsafe.Add(a,_consts[59]))
*_i32(a,uint32(c)+20)=au
av=int32(*(*uint16)(unsafe.Add(a,_consts[60])))
*_u16(a,uint32(c)+24)=uint16(av)
e=Fn2997(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if e==0{goto f
}
ay=Fn13743(m,b+8,256,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if l1!=0{goto g
}
h:if l2!=0{goto i
}
u= *_i32(a,uint32(b)+8)
if u==0{goto j
}
aJ= *_i32(a,uint32(u)+16)
v=aJ
W=u
k:w=v+65
aK= *_i32(a,uint32(b)+12)
if uint32(w)<uint32(aK){Y=v
y=W
Z=w
goto l
}
x=w
m:aL=Fn13743(m,b+8,x,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
X= *_i32(a,uint32(b)+8)
aN= *_i32(a,uint32(X)+16)
Y=aN
y=X
Z=x
l:base.MemoryCopy(m,Y+y+20,int32(27996136),int32(65))
*_i32(a,uint32(y)+16)=Z
aO= *_i32(a,uint32(e)+40)
j=Fn11462(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(e)+4)
m.T0[aQ].(func(*base.Module,int32,int32))(m,j,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aa= *_i32(a,uint32(b)+8)
aS= *_i32(a,uint32(aa)+16)
aT= *_i32(a,uint32(e)+8)
m.T0[aT].(func(*base.Module,int32,int32,int32))(m,j,aa+20,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(e)+32)
z=Fn11462(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(e)+12)
m.T0[aX].(func(*base.Module,int32,int32))(m,z,j)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn11415(m,j)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
ab= *_i32(a,uint32(e)+32)
d=Fn11465(m,ab,2,24)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i64(a,uint32(d))=94489280513
*_i32(a,uint32(d)+16)=ab<<1
*_i64(a,uint32(d)+8)=0
A=d+20
ac= *_i32(a,uint32(e)+32)
if ac!=0{goto n
}
o:a5= *_i32(a,uint32(e)+32)
a6=0
*_u8(a,uint32(A+a5<<1))=uint8(a6)
Fn11415(m,z)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
af= *_i32(a,uint32(c)+4)
if af&64!=0{goto c
}
a8= *_i32(a,uint32(c))
ag=a8-1
*_i32(a,uint32(c))=ag
if ag!=0{goto c
}
if af&128!=0{goto p
}
Fn11415(m,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
c:f= *_i32(a,uint32(b)+8)
if f==0{goto d
}
ba=int32(*_u8(a,uint32(f)+4))
if ba&64!=0{goto d
}
bb= *_i32(a,uint32(f))
ah=bb-1
*_i32(a,uint32(f))=ah
if ah!=0{goto d
}
Fn11415(m,f)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
d:C= *_i32(a,uint32(l0))
if C!=0{goto q
}
E=1
r:bg=Fn13743(m,l0,E,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(l0))
g=E
ai=bi
s:bj=58
*_u8(a,uint32(g+ai+19))=uint8(bj)
aj= *_i32(a,uint32(l0))
*_i32(a,uint32(aj)+16)=g
F= *_i32(a,uint32(d)+16)
G=F+g
bk= *_i32(a,uint32(l0)+4)
if uint32(bk)<=uint32(G){goto t
}
al=g
am=aj
u:if F!=0{goto v
}
w:bo= *_i32(a,uint32(l0))
*_i32(a,uint32(bo)+16)=G
an= *_i32(a,uint32(d)+4)
if an&64!=0{goto b
}
bp= *_i32(a,uint32(d))
ao=bp-1
*_i32(a,uint32(d))=ao
if ao!=0{goto b
}
if an&128!=0{goto x
}
Fn11415(m,d)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
b:m.G0=b+16
return
e:base.Wasm_trap_unreachable()
for{}
a:return
q:be= *_i32(a,uint32(C)+16)
D=be+1
bf= *_i32(a,uint32(l0)+4)
if uint32(D)<uint32(bf){g=D
ai=C
goto s
}
E=D
goto r
y:Fn11415(m,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
f:H= *_i32(a,uint32(c)+4)
if H&64!=0{goto b
}
ax= *_i32(a,uint32(c))
I=ax-1
*_i32(a,uint32(c))=I
if I!=0{goto b
}
if H&128==0{goto y
}
Fn38023(m,c)
a=m.M
goto b
g:h= *_i32(a,uint32(l1)+16)
n= *_i32(a,uint32(b)+8)
if n!=0{goto z
}
p=h
A:aB=Fn13743(m,b+8,p,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
K= *_i32(a,uint32(b)+8)
aD= *_i32(a,uint32(K)+16)
L=p
N=K
O=aD
B:if h!=0{goto C
}
D:aE= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aE)+16)=L
goto h
z:J= *_i32(a,uint32(n)+16)
o=J+h
aA= *_i32(a,uint32(b)+12)
if uint32(o)<uint32(aA){L=o
N=n
O=J
goto B
}
p=o
goto A
C:P=20
base.MemoryCopy(m,N+O+P,l1+P,h)
goto D
i:i= *_i32(a,uint32(l2)+16)
q= *_i32(a,uint32(b)+8)
if q!=0{goto E
}
s=i
F:aG=Fn13743(m,b+8,s,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
R= *_i32(a,uint32(b)+8)
aI= *_i32(a,uint32(R)+16)
t=s
S=R
T=aI
G:if i!=0{goto H
}
I:V= *_i32(a,uint32(b)+8)
*_i32(a,uint32(V)+16)=t
v=t
W=V
goto k
E:Q= *_i32(a,uint32(q)+16)
r=Q+i
aF= *_i32(a,uint32(b)+12)
if uint32(r)<uint32(aF){t=r
S=q
T=Q
goto G
}
s=r
goto F
H:U=20
base.MemoryCopy(m,S+T+U,l2+U,i)
goto I
j:x=65
goto m
n:k=A
l=z
ad=ac
J:a1=int32(*_u8(a,uint32(l)))
a2=int32(*_u8(a,uint32(int32(uint32(a1)>>4))+uint32(_consts[61])))
*_u8(a,uint32(k))=uint8(a2)
B=1
a3=int32(*_u8(a,uint32(l)))
a4=int32(*_u8(a,uint32(a3&15)+uint32(_consts[61])))
*_u8(a,uint32(k+B))=uint8(a4)
ae=ad-B
if ae!=0{k=k+2
l=l+B
ad=ae
goto J
}
goto o
p:Fn38023(m,c)
a=m.M
goto c
t:bl=Fn13743(m,l0,G,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ak= *_i32(a,uint32(l0))
bn= *_i32(a,uint32(ak)+16)
al=bn
am=ak
goto u
v:base.MemoryCopy(m,al+am+20,A,F)
goto w
x:Fn38023(m,d)
a=m.M
goto b
}
func Fn6619(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var ag,b,n,ah,i,B,ai,c,C,D,o,E,t,j,aj,ak int32
var al,am,an,p,ao,F,d,G,ap,u,aq,H,k,I,e,ar int32
var J,K,L,as,at,au,N,av,O,aw,P,ax,v,ay,az,aA int32
var aB,Q,aC,R,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,q,aR,aS,aT,aU,w,S,aV,T,U,V,x,f,y int32
var l,W,z,X,Y,r,s,Z,aa,aW,ab,ac,aX,aY,ad,aZ int32
var a0,ae,a1,a2,a3,a4,a5,a6,g,a7,af,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,h int32
var A,bj,bk int64
ag=m.G0
b=ag-80
m.G0=b
n= *_i32(a,uint32(l1)+16)
ah= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+64)=ah
i= -1
if n==0{h=i
goto b
}
B=l1+20
ai= *_i32(a,uint32(B))
c= *_i32(a,uint32(l0))
C= *_i32(a,uint32(c))
D=base.I32_rem_u_s(ai,C)
o=0
E=c
t=C
j:j= *_i32(a,uint32(E)+8)
if uint32(D)<uint32(o){p=t
goto e
}
aj= *_i32(a,uint32(j)+4)
if uint32(aj+o)<=uint32(D){p=t
goto e
}
ak= *_i32(a,uint32(j))
al=Fn6590(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto k
}
an= *_i32(a,uint32(c))
p=an
e:ao= *_i32(a,uint32(j)+4)
F=ao+o
if uint32(F)<uint32(p){o=F
E=j
t=p
goto j
}
l:G=0
Fn10898(m,G,2,8953885,G)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h=i
b:m.G0=b+80
return h
m:u= *_i32(a,uint32(d)+136)
if u==0{goto n
}
aq= *_i32(a,uint32(u)+16)
H=u+20
k=aq
o:I=k+n
e=Fn11462(m,(I+28)&-8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(e)+16)=I
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
J=e+20
if k!=0{goto p
}
q:if n!=0{goto r
}
s:K=l2+20
L= *_i32(a,uint32(l2)+16)
as= *_i32(a,uint32(d)+120)
if as!=0{goto t
}
u: *_i32(a,uint32(b)+64)=L
*_i32(a,uint32(b)+60)=K
N=1
v:A=Fn13411(m,8929809,22)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if 2147483648<=A{goto w
}
if A<=0{goto x
}
v=base.I32_wrap_i64(A)
f: *_i32(a,uint32(b)+36)=v
ay= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+40)=ay
az= *_i32(a,uint32(b)+64)
*_i32(a,uint32(b)+44)=az
*_i32(a,uint32(b)+32)=e
aA=Fn6514(m,d,0,b+68,9174652,8600516,b+32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Q= *_i32(a,uint32(e)+4)
if Q&64!=0{goto c
}
aC= *_i32(a,uint32(e))
R=aC-1
*_i32(a,uint32(e))=R
if R!=0{goto c
}
if Q&128!=0{goto y
}
Fn11415(m,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c:if N==0{goto z
}
A:bj=Fn13411(m,9065975,29)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if bj==0{goto g
}
aH=int32(*_u8(a,uint32(c)+12))
if aH==1{goto B
}
C:ae=0
Fn10898(m,ae,2,9016019,ae)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(b)+68)
Fn11415(m,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
h=i
goto b
k:d= *_i32(a,uint32(j))
if d!=0{goto m
}
goto l
a:return 0
n:H=23338592
k=17
goto o
p:base.MemoryCopy(m,J,H,k)
goto q
r:base.MemoryCopy(m,J+k,B,n)
goto s
t:at=Fn6518(m,d,b+60,b- -64,K,L)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{N=0
goto v
}
goto u
w:O=0
Fn10898(m,O,8,9467125,O)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
v=2147483647
goto f
x:P=0
Fn10898(m,P,8,8599835,P)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
v=1440
goto f
y:Fn38023(m,e)
a=m.M
goto c
z:aE= *_i32(a,uint32(b)+60)
Fn11415(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto A
g:a4= *_i32(a,uint32(b)+68)
a5=Fn6489(m,d,a4,aA)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if 0<=a5{goto D
}
E:af=0
Fn10898(m,af,2,8653997,af)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+68)
Fn11415(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h=i
goto b
B:bk=Fn13411(m,8913344,25)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if bk==0{goto h
}
aJ= *_i32(a,uint32(c)+20)
*_i32(a,uint32(b)+16)=aJ
aK=Fn6514(m,d,0,b+76,9196094,9223099,b+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+76)
aN=Fn6489(m,d,aM,aK)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN<0{goto F
}
q=Fn6501(m,d,b+72)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *_i32(a,uint32(b)+76)
Fn11415(m,aS)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if q!=0{goto G
}
H:aU=0
*_u8(a,uint32(c)+12)=uint8(aU)
I:ad=0
Fn10898(m,ad,2,9052080,ad)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
h:a0=int32(*_u8(a,uint32(c)+12))
if a0!=0{goto g
}
goto C
G:w= *_i32(a,uint32(b)+72)
S= *_i32(a,uint32(c)+24)
aV= *_i32(a,uint32(S)+16)
if w==aV{goto J
}
ac=1
K: *_u8(a,uint32(c)+12)=uint8(base.B2i32(ac==0))
Fn11415(m,q)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(c)+12))
if aY!=0{goto h
}
goto I
F:aP= *_i32(a,uint32(b)+76)
Fn11415(m,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto H
J:T=S+20
if w==0{goto L
}
U=int32(*_u8(a,uint32(q)))
if U==0{goto M
}
V=1
x=q+V
f=T
y=w-V
l=U
N:W=int32(*_u8(a,uint32(f)))
if l!=W{r=f
s=l
goto d
}
if W==0{r=f
s=l
goto d
}
if y==0{r=f
s=l
goto d
}
z=1
X=f+z
Y=int32(*_u8(a,uint32(x)))
if Y!=0{x=x+z
f=X
y=y-z
l=Y
goto N
}
r=X
s=0
d:Z=r
aa=s
O:aW=int32(*_u8(a,uint32(Z)))
ab=aa-aW
P:ac=ab
goto K
L:ab=0
goto P
M:Z=T
aa=0
goto O
Q:bb= *_i32(a,uint32(b)+68)
Fn11415(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(b)+76)
if bd!=3{goto i
}
be=int32(*_u16(a,uint32(g)))
bf=int32(*_u8(a,uint32(g+2)))
if be^20267|(bf^75)!=0{goto i
}
Fn11415(m,g)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
h=0
goto b
D:g=Fn6501(m,d,b+76)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if g!=0{goto Q
}
goto E
i: *_i32(a,uint32(b))=g
Fn10898(m,0,2,8622667,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
Fn11415(m,g)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
h=i
goto b
}
func Fn7885(m*base.Module,l0 int32,l1 int32){a:=m.M
var a8,b,a9,ba,bb,bc,bd,be,bf,bg,f,bh,t,u,k,v int32
var w,l,o,x,d,bi int32
var y,z,A,B,C,D,E,p,q,F,G,H,I,J,K,L int64
var N,O,P,Q,R,S,T,n,U,V,W,X,Y,Z,aa,ab int64
var ac,ad,ae,af,ag,r,ah,ai,aj,e,bj,ak,bk,al,bl,am int64
var bm,an,bn,ao,bo,ap,bp,s,aq,g,ar,as,h,at,c,au int64
var av,i,aw,ax,ay,az,j,aA,aB,aC,aD,aE,aF,aG,aH,aI int64
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int64
var aZ,a0,a1,a2,a3,a4,a5,a6,a7 int64
a8=m.G0
b=a8-32
m.G0=b
a9= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+20
*_i32(a,uint32(b)+8)=b+28
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+24
ba=Fn11538(m,a9,8549570,b)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba== -1{goto i
}
be= *_i32(a,uint32(b)+20)
if be!=16{goto j
}
f=Fn11437(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
t=8
*_i32(a,uint32(f)+16)=t
y=0
*_i64(a,uint32(f)+8)=y
*_i64(a,uint32(f))=94489280513
u= *_i32(a,uint32(b)+28)
z= *_i64(a,uint32(u))
A=z^8317987319222330741
B=z^7816392313619706465
C= *_i64(a,uint32(u+t))
D=C^7237128888997146477
E=C^8387220255154660723
k= *_i32(a,uint32(b)+24)
p=int64(*_u32(a,uint32(b)+16))
v=base.I32_wrap_i64(p)
w=v&7
if p==y{goto k
}
l=k+v-w
l:if k!=l{goto m
}
r=D
ah=A
ai=E
aj=B
d=k
n:e=p<<56
switch w-1{case 0:ap=e
goto b
case 1:ao=e
goto c
case 2:an=e
goto d
case 3:am=e
goto e
case 4:al=e
goto f
case 5:ak=e
goto g
case 6:goto o
default:s=e
}
p:aq=s^ai
g=16
ar=aq+aj
as=base.I64_rotl(aq,g)^ar
h=21
at=r+ah
c=32
au=as+base.I64_rotl(at,c)
av=base.I64_rotl(as,h)^au
i=13
aw=at^base.I64_rotl(r,i)
ax=ar+aw
ay=av+base.I64_rotl(ax,c)
az=base.I64_rotl(av,g)^ay
j=17
aA=ax^base.I64_rotl(aw,j)
aB=au+aA
aC=az+base.I64_rotl(aB,c)
aD=base.I64_rotl(az,h)^aC
aE=base.I64_rotl(aA,i)^aB
aF=ay+aE
aG=base.I64_rotl(aF,c)^255+aD
aH=base.I64_rotl(aD,g)^aG
aI=base.I64_rotl(aE,j)^aF
aJ=aI+(s^aC)
aK=base.I64_rotl(aJ,c)+aH
aL=base.I64_rotl(aH,h)^aK
aM=aJ^base.I64_rotl(aI,i)
aN=aM+aG
aO=base.I64_rotl(aN,c)+aL
aP=base.I64_rotl(aL,g)^aO
aQ=base.I64_rotl(aM,j)^aN
aR=aQ+aK
aS=base.I64_rotl(aR,c)+aP
aT=base.I64_rotl(aP,h)^aS
aU=base.I64_rotl(aQ,i)^aR
aV=aU+aO
aW=base.I64_rotl(aV,c)+aT
aX=base.I64_rotl(aT,g)^aW
aY=base.I64_rotl(aU,j)^aV
aZ=aY+aS
a0=base.I64_rotl(aZ,c)+aX
a1=base.I64_rotl(aX,h)^a0
a2=base.I64_rotl(aY,i)^aZ
a3=a2+aW
a4=base.I64_rotl(a3,c)+a1
a5=base.I64_rotl(a2,j)^a3
a6=base.I64_rotl(a5,i)^(a5+a0)
a7=a6+a4
*_i64(a,uint32(f+20))=base.I64_rotl(base.I64_rotl(a1,g)^a4,h)^base.I64_rotl(a6,j)^base.I64_rotl(a7,c)^a7
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
bi=0
*_u8(a,uint32(f)+28)=uint8(bi)
h:m.G0=b+32
return
a:return
i:bc= *(*int32)(unsafe.Add(a,_consts[44]))
Fn7880(m,bc)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto h
j:bf= *(*int32)(unsafe.Add(a,_consts[62]))
Fn11514(m,bf,2,8838099,0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto h
k:l=k
goto l
m:q=D
F=A
G=E
H=B
o=k
q:I= *_i64(a,uint32(o))
J=I^G
K=J+H
L=q+F
N=13
O=L^base.I64_rotl(q,N)
P=K+O
Q=17
R=P^base.I64_rotl(O,Q)
S=16
T=base.I64_rotl(J,S)^K
n=32
U=T+base.I64_rotl(L,n)
V=U+R
W=base.I64_rotl(R,N)^V
X=21
Y=base.I64_rotl(T,X)^U
Z=Y+base.I64_rotl(P,n)
aa=Z+W
ab=base.I64_rotl(W,Q)^aa
ac=base.I64_rotl(Y,S)^Z
ad=ac+base.I64_rotl(V,n)
ae=base.I64_rotl(ac,X)^ad
af=base.I64_rotl(aa,n)
ag=ad^I
x=o+8
if x!=l{q=ab
F=ag
G=ae
H=af
o=x
goto q
}
r=ab
ah=ag
ai=ae
aj=af
d=l
goto n
b:bp=int64(*_u8(a,uint32(d)))
s=ap|bp
goto p
c:bo=int64(*_u8(a,uint32(d+1)))
ap=bo<<8|ao
goto b
d:bn=int64(*_u8(a,uint32(d+2)))
ao=bn<<16|an
goto c
e:bm=int64(*_u8(a,uint32(d+3)))
an=bm<<24|am
goto d
f:bl=int64(*_u8(a,uint32(d+4)))
am=bl<<32|al
goto e
g:bk=int64(*_u8(a,uint32(d+5)))
al=bk<<40|ak
goto f
o:bj=int64(*_u8(a,uint32(d+6)))
ak=bj<<48|e
goto g
}
func Fn8458(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,E,q,r,F,G,H,i,I,J,s,K,L,N,c,O int32
var P,Q,R,S,t,T,U,V,d,W,X,Y,Z,aa,u,ab int32
var ac,ad,e,ae,af,ag,ah,ai,aj,v,ak,al,am,j,an,k int32
var w,ao,ap,aq,ar,as,f,at,au,av,aw,x,ax,ay,az,g int32
var aA,aB,aC,aD,aE,y,aF,aG,aH,h,aI,aJ,aK,aL,z,A int32
var aM,aN,aO,l,aP,B,C,aQ,aR,aS,n,o,p,aT,D,aU int32
var aV,aW int32
b=28090392
E= *(*int32)(unsafe.Add(a,_consts[63]))
*(*int32)(unsafe.Add(a,_consts[64]))=E
q= *_i32(a,uint32(l0-104))
if q!=0{goto d
}
e:J=int32(*_u8(a,uint32(l0-87)))
if J!=0{goto f
}
g:S=int32(*_u8(a,uint32(l0-71)))
if S!=0{goto h
}
i:aa=int32(*_u8(a,uint32(l0-119)))
if aa!=0{goto j
}
k:ai= *_i32(a,uint32(l0-56))
switch ai-2{case 0,1:goto l
default:case 5:goto m
case 8,9:goto n
}
b:D= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(l1))=D
aU= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(l2))=(aU-D)>>4
aV=Fn13540(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
return aV
d:r= *(*int32)(unsafe.Add(a,_consts[64]))
F= *(*int32)(unsafe.Add(a,_consts[65]))
if r==F{goto o
}
i=r
p: *_i32(a,uint32(i)+8)=776
*_i32(a,uint32(i))=q
I= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=I+16
goto e
o:Fn13218(m,b)
a=m.M
G=m.ExcPending
if G==0{H= *(*int32)(unsafe.Add(a,_consts[64]))
i=H
goto p
}
a:return 0
f:s= *(*int32)(unsafe.Add(a,_consts[64]))
K= *(*int32)(unsafe.Add(a,_consts[65]))
if s==K{goto q
}
c=s
r:O= *_i32(a,uint32(l0-92))
P= *_i32(a,uint32(l0-96))
Q= *_i32(a,uint32(l0-88))
*_i32(a,uint32(c)+8)=Q
*_i32(a,uint32(c)+4)=O
*_i32(a,uint32(c))=P
R= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=R+16
goto g
q:Fn13218(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[64]))
c=N
goto r
h:t= *(*int32)(unsafe.Add(a,_consts[64]))
T= *(*int32)(unsafe.Add(a,_consts[65]))
if t==T{goto s
}
d=t
t:W= *_i32(a,uint32(l0-76))
X= *_i32(a,uint32(l0-80))
Y= *_i32(a,uint32(l0-72))
*_i32(a,uint32(d)+8)=Y
*_i32(a,uint32(d)+4)=W
*_i32(a,uint32(d))=X
Z= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=Z+16
goto i
s:Fn13218(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[64]))
d=V
goto t
j:u= *(*int32)(unsafe.Add(a,_consts[64]))
ab= *(*int32)(unsafe.Add(a,_consts[65]))
if u==ab{goto u
}
e=u
v:ae= *_i32(a,uint32(l0-124))
af= *_i32(a,uint32(l0-128))
ag= *_i32(a,uint32(l0-120))
*_i32(a,uint32(e)+8)=ag
*_i32(a,uint32(e)+4)=ae
*_i32(a,uint32(e))=af
ah= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=ah+16
goto k
u:Fn13218(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[64]))
e=ad
goto v
c: *_i32(a,uint32(o)+8)=p
aT= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=aT+16
goto b
n:aL= *_i32(a,uint32(l0-48))
if aL==0{goto b
}
z= *_i32(a,uint32(l0-36))
if z!=0{goto w
}
x:B= *_i32(a,uint32(l0-32))
if B==0{goto b
}
C= *(*int32)(unsafe.Add(a,_consts[64]))
aQ= *(*int32)(unsafe.Add(a,_consts[65]))
if C==aQ{goto y
}
n=C
z: *_i32(a,uint32(n))=B
o=n
p=776
goto c
l:aw=int32(*_u8(a,uint32(l0-7)))
if aw!=0{goto A
}
B:aE=int32(*_u8(a,uint32(l0-23)))
if aE==0{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[64]))
aF= *(*int32)(unsafe.Add(a,_consts[65]))
if y==aF{goto C
}
h=y
D:aI= *_i32(a,uint32(l0-24))
aJ= *_i32(a,uint32(l0-32))
aK= *_i32(a,uint32(l0-28))
*_i32(a,uint32(h)+4)=aK
*_i32(a,uint32(h))=aJ
o=h
p=aI
goto c
m:aj= *_i32(a,uint32(l0-32))
v= *(*int32)(unsafe.Add(a,_consts[64]))
ak= *(*int32)(unsafe.Add(a,_consts[65]))
if v==ak{goto E
}
j=v
F: *_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=aj
an= *(*int32)(unsafe.Add(a,_consts[64]))
k=an+16
*(*int32)(unsafe.Add(a,_consts[64]))=k
w=l0-40
ao=int32(*_u8(a,uint32(w)))
if ao==0{goto b
}
ap=int32(*_u8(a,uint32(l0-39)))
if ap==0{goto b
}
aq= *(*int32)(unsafe.Add(a,_consts[65]))
if aq==k{goto G
}
f=k
H:at= *_i32(a,uint32(w))
au= *_i32(a,uint32(l0-48))
av= *_i32(a,uint32(l0-44))
*_i32(a,uint32(f)+4)=av
*_i32(a,uint32(f))=au
o=f
p=at
goto c
E:Fn13218(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[64]))
j=am
goto F
G:Fn13218(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[64]))
f=as
goto H
A:x= *(*int32)(unsafe.Add(a,_consts[64]))
ax= *(*int32)(unsafe.Add(a,_consts[65]))
if x==ax{goto I
}
g=x
J:aA= *_i32(a,uint32(l0-12))
aB= *_i32(a,uint32(l0-16))
aC= *_i32(a,uint32(l0-8))
*_i32(a,uint32(g)+8)=aC
*_i32(a,uint32(g)+4)=aA
*_i32(a,uint32(g))=aB
aD= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=aD+16
goto B
I:Fn13218(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[64]))
g=az
goto J
C:Fn13218(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[64]))
h=aH
goto D
w:A= *(*int32)(unsafe.Add(a,_consts[64]))
aM= *(*int32)(unsafe.Add(a,_consts[65]))
if A==aM{goto K
}
l=A
L: *_i32(a,uint32(l)+8)=776
*_i32(a,uint32(l))=z
aP= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[64]))=aP+16
goto x
K:Fn13218(m,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[64]))
l=aO
goto L
y:Fn13218(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[64]))
n=aS
goto z
}
func Fn8964(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,A,ap,b,aq,R,S,ar,as,T,U,V,at,au,av,W int32
var aw,X,B,ax,ay,az,h,j,aA,p,aB,Y,aC,aD,q,Z int32
var r,aa,aE,aF,ab,ac,l,ad,c,s,e,C,t,D,aG,u int32
var ae,E,F,af,G,v,H,aH,w,ag,I,J,ah,k,x,ai int32
var K,y,L,aI,z,aj,N,O,ak,g,d,aJ,f,aK,aL,aM int32
var al,am,aN,aO,aP,P,Q,aQ,aR,aS,n,aT,an,aU,aV,ao int32
var o int64
i=l1
A=0
ap=m.G0
b=ap-80
m.G0=b
*_u8(a,uint32(b)+72)=uint8(A)
o=0
*_i64(a,uint32(b)+64)=o
*_i64(a,uint32(b)+16)=o
*_u8(a,uint32(b)+48)=uint8(A)
*_i64(a,uint32(b)+40)=o
*_i64(a,uint32(b)+32)=o
*_i64(a,uint32(b)+24)=o
aq=38
*_u8(a,uint32(b)+16)=uint8(aq)
R=b- -64
switch l2{case 0:goto j
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto h
default:h=A
j=R
}
c:aA=int32(*_u8(a,uint32(l0)))
if aA==0{goto k
}
q= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(q))
if Z!=0{goto l
}
m:ab= *_i32(a,uint32(q)+4)
if ab==0{goto i
}
ac=1
l=q+20
ad=ac
n:c= *_i32(a,uint32(l-4))
s=int32(*_u16(a,uint32(l)))
if base.B2i32(uint32(l2)<2)==0{goto o
}
*_i32(a,uint32(b)+12)=c
f=c
p:switch l2{case 0:goto q
case 1,2,3,4,5,6,7,8:goto r
case 9,10,11,12:goto s
case 13:goto t
default:n=0
}
d:if s!=0{goto u
}
v:an=b+16
aU=59
*_u8(a,uint32(an+s)+1)=uint8(aU)
Fn11556(m,l3,b- -64,h+n,an,s+2)
a=m.M
aV=m.ExcPending
if aV!=0{goto g
}
w:ao=ad+1
if uint32(ao)<=uint32(ab){l=l+12
ad=ao
goto n
}
i:m.G0=b+80
return
h: *_u8(a,uint32(b)+64)=uint8(i)
h=1
j=R|1
goto c
j:if uint32(i)<=127{goto h
}
if uint32(i)<=2047{goto x
}
if uint32(i)<=65535{goto y
}
W=4
aw=240
*_u8(a,uint32(b)+64)=uint8(aw)
X=63
B=128
ax=i&X|B
*_u8(a,uint32(b)+67)=uint8(ax)
ay=int32(uint32(i)>>12)|B
*_u8(a,uint32(b)+65)=uint8(ay)
az=int32(uint32(i)>>6)&X|B
*_u8(a,uint32(b)+66)=uint8(az)
h=W
j=b- -64|W
goto c
x:S=2
ar=i&63|128
*_u8(a,uint32(b)+65)=uint8(ar)
as=int32(uint32(i)>>6)|192
*_u8(a,uint32(b)+64)=uint8(as)
h=S
j=b- -64|S
goto c
y:T=3
U=63
V=128
at=i&U|V
*_u8(a,uint32(b)+66)=uint8(at)
au=int32(uint32(i)>>12)|224
*_u8(a,uint32(b)+64)=uint8(au)
av=int32(uint32(i)>>6)&U|V
*_u8(a,uint32(b)+65)=uint8(av)
h=T
j=b- -64|T
goto c
k:p=int32(*_u16(a,uint32(l0)+8))
if p!=0{goto z
}
A:Y=b+16
aC=59
*_u8(a,uint32(Y+p)+1)=uint8(aC)
Fn11556(m,l3,b- -64,h,Y,p+2)
a=m.M
aD=m.ExcPending
if aD!=0{goto g
}
goto i
z:aB= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,b+16|1,aB,p)
goto A
g:return
l:r=int32(*_u16(a,uint32(q)+8))
if r!=0{goto B
}
C:aa=b+16
aE=59
*_u8(a,uint32(aa+r)+1)=uint8(aE)
Fn11556(m,l3,b- -64,h,aa,r+2)
a=m.M
aF=m.ExcPending
if aF!=0{goto g
}
goto m
B:base.MemoryCopy(m,b+16|1,Z,r)
goto C
o:e= -1
switch l2-1{case 0:goto D
case 1:goto E
case 2:goto F
case 3:k=23544992
x=127
goto e
case 4:goto G
case 5:goto H
case 6:goto I
case 7:goto J
case 8,9,10:goto K
case 11,12:goto L
default:d=e
}
a:if d== -1{goto w
}
aJ= *_i32(a,uint32(b)+12)
f=aJ
goto p
b: *_i32(a,uint32(b+12))=g
d=0
goto a
K:if 93<uint32(c-32){d=e
goto a
}
g=c
goto b
L:if c==92{d=e
goto a
}
if 4294967202<=uint32(c-126){g=c
goto b
}
d=e
goto a
e:if uint32(c)<128{g=c
goto b
}
if 65535<uint32(c){d=e
goto a
}
ai=k+x<<2-4
if uint32(ai)<uint32(k){d=e
goto a
}
K=ai
y=k
M:L=2
aI=base.I32_div_s((K-y)>>(uint(L)%32),L)
z=y+aI<<(uint(L)%32)
aj=int32(*_u16(a,uint32(z)))
if c<aj{goto N
}
if uint32(c)<=uint32(aj){goto O
}
N=K
O=z+4
P:if uint32(O)<=uint32(N){K=N
y=O
goto M
}
d=e
goto a
H:k=23546016
x=128
goto e
J:k=23545504
x=128
goto e
I:if c==127{d=e
goto a
}
k=23544480
x=128
goto e
E:if uint32(c)<128{g=c
goto b
}
if uint32(c-160)<96{g=c
goto b
}
if 65535<uint32(c){d=e
goto a
}
G=23544472
v=23544368
Q:H=2
aH=base.I32_div_s((G-v)>>(uint(H)%32),H)
w=v+aH<<(uint(H)%32)
ag=int32(*_u16(a,uint32(w)))
if c<ag{goto R
}
if uint32(c)<=uint32(ag){goto S
}
I=G
J=w+4
T:if uint32(J)<=uint32(I){G=I
v=J
goto Q
}
d=e
goto a
F:if uint32(c)<164{g=c
goto b
}
if uint32(c-191)<65{g=c
goto b
}
if 65535<uint32(c){d=e
goto a
}
C=23544360
t=23544256
U:D=2
aG=base.I32_div_s((C-t)>>(uint(D)%32),D)
u=t+aG<<(uint(D)%32)
ae=int32(*_u16(a,uint32(u)))
if c<ae{goto V
}
if uint32(c)<=uint32(ae){goto W
}
E=C
F=u+4
X:if uint32(F)<=uint32(E){C=E
t=F
goto U
}
d=e
goto a
G:if uint32(c)<161{g=c
goto b
}
if c==173{g=c
goto b
}
if c==8470{goto Y
}
if c==167{goto Z
}
if 94<uint32(c-1025){d=e
goto a
}
switch c-1104{case 0,13:d=e
goto a
case 1,2,3,4,5,6,7,8,9,10,11,12:goto aa
default:}
if c==1037{d=e
goto a
}
aa:g=c-864
goto b
D:if uint32(c)<=255{g=c
goto b
}
d=e
goto a
Y:g=240
goto b
Z:g=253
goto b
W:af=int32(*_u8(a,uint32(u)+2))
if af!=0{g=af
goto b
}
d=e
goto a
V:E=u-4
F=t
goto X
S:ah=int32(*_u8(a,uint32(w)+2))
if ah!=0{g=ah
goto b
}
d=e
goto a
R:I=w-4
J=v
goto T
O:ak=int32(*_u8(a,uint32(z)+2))
if ak!=0{g=ak
goto b
}
d=e
goto a
N:N=z-4
O=y
goto P
f:n=1
goto d
t: *_u8(a,uint32(b- -64|h))=uint8(f)
goto f
s: *_u8(a,uint32(b- -64|h))=uint8(f)
goto f
r: *_u8(a,uint32(b- -64|h))=uint8(f)
goto f
q:if uint32(f)<=127{goto ab
}
if uint32(f)<=2047{goto ac
}
if uint32(f)<=65535{goto ad
}
aP=int32(uint32(f)>>18)|240
*_u8(a,uint32(b- -64|h))=uint8(aP)
P=63
Q=128
aQ=f&P|Q
*_u8(a,uint32(j)+3)=uint8(aQ)
aR=int32(uint32(f)>>6)&P|Q
*_u8(a,uint32(j)+2)=uint8(aR)
aS=int32(uint32(f)>>12)&P|Q
*_u8(a,uint32(j)+1)=uint8(aS)
n=4
goto d
ab: *_u8(a,uint32(b- -64|h))=uint8(f)
goto f
ac:aK=int32(uint32(f)>>6)|192
*_u8(a,uint32(b- -64|h))=uint8(aK)
aL=f&63|128
*_u8(a,uint32(j)+1)=uint8(aL)
n=2
goto d
ad:aM=int32(uint32(f)>>12)|224
*_u8(a,uint32(b- -64|h))=uint8(aM)
al=63
am=128
aN=f&al|am
*_u8(a,uint32(j)+2)=uint8(aN)
aO=int32(uint32(f)>>6)&al|am
*_u8(a,uint32(j)+1)=uint8(aO)
n=3
goto d
u:aT= *_i32(a,uint32(l-8))
base.MemoryCopy(m,b+16|ac,aT,s)
goto v
}
func Fn9303(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,X,A,Y,o,Z,aa,B,C,ab,D,E,F,G,ac int32
var p,c,ad,q,b,ae,k,H,l,r,I,J,af,s,t,K int32
var L,N,u,O,n,d,P,ag,f,Q,R,ah,g,S,ai,h int32
var T,aj,v,U,V,w,ak,i,al,am,j,an,ao,e,ap,W int32
var aq,ar,x int32
y=0
z=1
X= *_i32(a,uint32(l0)+28)
if X!=z{goto e
}
o=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==6{goto f
}
B=1
C=Fn11520(m,o,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if C!=0{p=C
goto b
}
D=o
E=9
F=B
G=4
g:Fn11503(m,E,F,0,G,D)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return
b:c= *_i32(a,uint32(p)+16)
if c==0{goto h
}
q=p+20
b=Fn11465(m,2,c,24)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+16)=c<<1
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
k=b+20
H=c&3
if H==0{goto i
}
l=k
r=q
I=H
j:J=int32(*_u8(a,uint32(r)))
switch J-36{case 0,4,5,6,7,10,27,55,56,57,58:goto k
default:s=l
}
l: *_u8(a,uint32(s))=uint8(J)
t=1
K=r+t
L=s+t
N=I-t
if N!=0{l=L
r=K
I=N
goto j
}
u=L
O=K
m:if 4<=uint32(c){goto n
}
w=u
o:ak=0
*_u8(a,uint32(w))=uint8(ak)
i=w-k
al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{goto c
}
am= *_i32(a,uint32(b))
if am!=1{goto c
}
j=Fn11467(m,b,1,i,24)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=i
ao= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=ao& -513
x=j
d: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=x
return
e:A=1
Fn11502(m,A,A)
a=m.M
Y=m.ExcPending
if Y==0{D=y
E=z
F=y
G=0
goto g
}
a:return
f:aa= *_i32(a,uint32(o))
p=aa
goto b
h: *_i32(a,uint32(l1)+8)=6
ad= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(l1))=ad
return
i:u=k
O=q
goto m
k:af=92
*_u8(a,uint32(l))=uint8(af)
s=l+1
goto l
n:n=u
d=O
p:P=int32(*_u8(a,uint32(d)))
switch P-36{case 0,4,5,6,7,10,27,55,56,57,58:goto q
default:f=n
}
r: *_u8(a,uint32(f))=uint8(P)
Q=1
R=int32(*_u8(a,uint32(d+Q)))
switch R-36{case 0,4,5,6,7,10,27,55,56,57,58:goto s
default:g=f+Q
}
t: *_u8(a,uint32(g))=uint8(R)
S=int32(*_u8(a,uint32(d+2)))
switch S-36{case 0,4,5,6,7,10,27,55,56,57,58:goto u
default:h=g+1
}
v: *_u8(a,uint32(h))=uint8(S)
T=int32(*_u8(a,uint32(d+3)))
switch T-36{case 0,4,5,6,7,10,27,55,56,57,58:goto w
default:v=h+1
}
x: *_u8(a,uint32(v))=uint8(T)
U=v+1
V=d+4
if V!=c+q{n=U
d=V
goto p
}
w=U
goto o
q:ag=92
*_u8(a,uint32(n))=uint8(ag)
f=n+1
goto r
s:ah=92
*_u8(a,uint32(f)+1)=uint8(ah)
g=f+2
goto t
u:ai=92
*_u8(a,uint32(g)+1)=uint8(ai)
h=g+2
goto v
w:aj=92
*_u8(a,uint32(h)+1)=uint8(aj)
v=h+2
goto x
c:e=Fn11462(m,(i+28)&-8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
W=i+1
if W!=0{goto y
}
z:aq=int32(*_u8(a,uint32(b)+4))
if aq&64!=0{x=e
goto d
}
ar= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ar-1
x=e
goto d
y:base.MemoryCopy(m,e+20,k,W)
goto z
}
func Fn9360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var G,c,b,az,aA,w,l,H,I,n,x,J,f,o,K,L int32
var y,N,aB,u,h,z,O,aC,P,i,d,p,q,aD,Q,aE int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,j,r,s,aF int32
var ad,aG,ae,af,ag,A,ah,ai,aj,ak,B,g,k,aH,aI,aJ int32
var al,am,C,an,D,ao,E,ap,F,aq,ar,as,at,au,av,aw int32
var v,t,aK,aL,aM,ax,ay,e int32
if l3!=0{goto p
}
G=0
q:if G==0{goto r
}
c=l2+l3
b=l0+l1
az=int32(*_u8(a,uint32(l0)))
aA=int32(*_u8(a,uint32(l2)))
w=az
l=l0+1
s:if w&255!=48{goto c
}
if uint32(b)<=uint32(l){goto c
}
H=int32(*_u8(a,uint32(l)))
if uint32((H-48)&255)<10{w=H
l=l+1
goto s
}
c:I=1
n=l2+I
x=aA
t:if x&255!=48{goto d
}
if uint32(c)<=uint32(n){goto d
}
J=int32(*_u8(a,uint32(n)))
if uint32((J-48)&255)<10{n=n+1
x=J
goto t
}
d:f=l-I
o=w
K=x
L=n-1
e:y=o&255
if base.B2i32(5<=uint32(y-9))&base.B2i32(y!=32)==0{goto u
}
u=K
h=L
v:z=u&255
if base.B2i32(5<=uint32(z-9))&base.B2i32(z!=32)==0{goto w
}
if 9<uint32((o-48)&255){goto f
}
if 9<uint32((u-48)&255){goto f
}
if y==48{goto g
}
if z==48{goto g
}
P=0
i=P
d=P
h:p=i+h
q=f+i
aD=base.B2i32(q==b)
if aD==0{goto x
}
y:if p!=c{goto z
}
A:if d==0{g=q
k=p
goto b
}
e=d
a:return e
p:G=l1
goto q
r:return base.B2i32(uint32(l3)<uint32(l1))-base.B2i32(uint32(l1)<uint32(l3))
B:ax=1
if uint32(b)<=uint32(t){goto C
}
ay=ax
D:e=ay
goto a
u:N=f+1
aB=int32(*_u8(a,uint32(N)))
f=N
o=aB
goto e
w:O=h+1
aC=int32(*_u8(a,uint32(O)))
u=aC
h=O
goto v
i:if l4!=0{goto E
}
ar=C
as=D
F:at=255
au=ar&at
av=as&at
if uint32(au)<uint32(av){goto G
}
if uint32(av)<uint32(au){goto H
}
aw=1
v=ao+aw
t=an+aw
aK=base.B2i32(uint32(b)<=uint32(t))
if uint32(b)<=uint32(t){goto j
}
if uint32(c)<=uint32(v){goto j
}
aL=int32(*_u8(a,uint32(v)))
aM=int32(*_u8(a,uint32(t)))
f=t
o=aM
K=aL
L=v
goto e
f:C=o
an=f
D=u
ao=h
goto i
b:aH=base.B2i32(g==b)
if g==b{goto k
}
if k==c{goto k
}
aI=int32(*_u8(a,uint32(k)))
aJ=int32(*_u8(a,uint32(g)))
C=aJ
an=g
D=aI
ao=k
goto i
g:j=0
I:r=j+h
s=f+j
aF=base.B2i32(s==b)
if aF==0{goto J
}
K:if r==c{goto L
}
aG=int32(*_u8(a,uint32(r)))
ae=aG-58
if s==b{goto l
}
if uint32(ae&255)<246{goto l
}
af=int32(*_u8(a,uint32(s)))
if uint32((af-48)&255)<=9{ag=af
goto m
}
return-1
n:U=1
if p==c{e=U
goto a
}
V=int32(*_u8(a,uint32(p)))
if 9<uint32((V-48)&255){e=U
goto a
}
W=255
X=T&W
Y=V&W
if uint32(X)<uint32(Y){goto M
}
aa=1
if uint32(d)<=uint32(aa){goto N
}
ab=d
O:if uint32(Y)<uint32(X){goto P
}
ac=d
Q:i=i+1
d=ac
goto h
x:Q=int32(*_u8(a,uint32(q)))
if uint32((Q-48)&255)<10{T=Q
goto n
}
goto y
z:aE=int32(*_u8(a,uint32(p)))
R=aE-58
if q==b{goto o
}
if uint32(R&255)<246{goto o
}
S=int32(*_u8(a,uint32(q)))
if uint32((S-48)&255)<=9{T=S
goto n
}
return-1
o:if uint32(R&255)<246{goto A
}
return-1
M:if d!=0{goto R
}
Z= -1
S:i=i+1
d=Z
goto h
R:Z=d
goto S
N:ab=aa
goto O
P:ac=ab
goto Q
L:g=f+j
k=j+h
goto b
T:if 245<uint32(ae&255){goto U
}
B=0
V:if B==0{g=s
k=r
goto b
}
e=B
goto a
l:goto T
m:A=1
if r==c{e=A
goto a
}
ah=int32(*_u8(a,uint32(r)))
if 9<uint32((ah-48)&255){e=A
goto a
}
ai=255
aj=ag&ai
ak=ah&ai
if uint32(aj)<uint32(ak){goto W
}
if uint32(ak)<uint32(aj){e=A
goto a
}
j=j+1
goto I
J:ad=int32(*_u8(a,uint32(s)))
if uint32((ad-48)&255)<10{ag=ad
goto m
}
goto K
W:return-1
U:B= -1
goto V
k:al=1
if g==b{goto X
}
am=al
Y:return am
X:am=aH&base.B2i32(k==c)-al
goto Y
E:E=C&255
if uint32(E-97)<26{goto Z
}
ap=E
aa:F=D&255
if uint32(F-97)<26{goto ab
}
aq=F
ac:ar=ap
as=aq
goto F
Z:ap=E&95
goto aa
ab:aq=F&95
goto ac
G:return-1
H:return 1
j:goto B
C:ay=aK&base.B2i32(uint32(c)<=uint32(v))-ax
goto D
}
func Fn9555(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var Z,aa,ab,b,ac,ad,ae,c,d,l,af,ag,n,ah,ai,aj int32
var ak,al,am,an,o,A,ao,ap,aq,B,ar,p,C,as,at,D int32
var au,E,av,aw,F,ax,G,ay,az,H,aA,I,aB,aC,q,r int32
var J,K,L,aD,i,s,aE,N,aF,t,O,aG,u,P,Q,aH int32
var v,aI,R,aJ,w,S,aK,e,aL,j,aM,g,f,h,aN,T int32
var aO,aP,aQ,aR,k,aS,U,aT,V,aU,aV,aW,x,aX,aY,aZ int32
var a0,W,y,a1,a2,z,a3,a4,a5,a6,X,a7,a8,a9 int32
var Y int64
_,_,_=ad,ak,a5
Z=m.G0
aa=m.G4
if Z-aa<65536{goto h
}
ab=m.G0
b=ab-80
m.G0=b
ac= *(*int32)(unsafe.Add(a,_consts[67]))
ad=Fn11547(m,l0,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c= *_i32(a,uint32(l0))
*_i32(a,uint32(c-12))=0
d=c-16
*_i32(a,uint32(d))=l2
l=c-4
*_i32(a,uint32(l))=l1
af= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c-8))=af
ag= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=ag+1
n=b+60
Y=0
*_i64(a,uint32(n)+12)=Y
*_i64(a,uint32(n)+4)=Y
*_i32(a,uint32(n))=27832196
ah= *_i32(a,uint32(l))
ai= *_i32(a,uint32(ah))
aj= *_i32(a,uint32(d))
ak=Fn14764(m,ai,aj,b+60)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[67]))
an= *_i32(a,uint32(b)+64)
o= *_i32(a,uint32(b)+68)
if o!=0{goto i
}
A=9844351
j:Fn11638(m,am,c,8884994,5,A,o-base.B2i32(o!=0))
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn14434(m,b+60)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[67]))
B= *_i32(a,uint32(d))
if B!=0{goto k
}
p=0
l:if p!=0{goto m
}
C=9844351
n:Fn11637(m,aq,c,8939413,4,C)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[67]))
D= *_i32(a,uint32(d))
if D==0{goto o
}
au= *_i32(a,uint32(D)+44)
E=au
p:Fn11635(m,at,c,8922776,4,base.I64_extend_i32_u(E))
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *(*int32)(unsafe.Add(a,_consts[67]))
F= *_i32(a,uint32(d))
if F==0{goto q
}
ax= *_i32(a,uint32(F)+48)
G=ax
r:Fn11635(m,aw,c,8928476,4,base.I64_extend_i32_u(G))
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[67]))
H= *_i32(a,uint32(d))
if H==0{goto s
}
aA= *_i32(a,uint32(H)+52)
I=aA
t:Fn11635(m,az,c,8746707,6,base.I64_extend_i32_u(I))
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[67]))
q=1
r= *_i32(a,uint32(d))
if r==0{i=q
goto b
}
J= *_i32(a,uint32(r)+44)
if 13<uint32(J){i=q
goto b
}
K=int32(1)<<(uint(J)%32)
if K&8479!=0{goto u
}
if K&224==0{i=q
goto b
}
L= *_i32(a,uint32(r)+28)
if L==0{s=1
goto c
}
aD=int32(*_u8(a,uint32(L)+9))
i=base.B2i32(aD&224!=0)
b:s=i
c:Fn11634(m,aC,c,8404697,11,base.I64_extend_i32_u(s))
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
N= *_i32(a,uint32(d))
if N==0{goto v
}
aF= *_i32(a,uint32(N)+44)
t=aF
w:O= *(*int32)(unsafe.Add(a,_consts[67]))
if 4<uint32(t){goto d
}
if t==3{goto d
}
Fn11632(m,O,c,9021539,2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
x:R= *_i32(a,uint32(d))
if R==0{goto y
}
aJ= *_i32(a,uint32(R)+20)
w=aJ
z:if w!=0{goto A
}
*_i32(a,uint32(b)+48)=1
B:aX= *(*int32)(unsafe.Add(a,_consts[67]))
Fn11631(m,aX,c,8888280,9,b+40)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn13803(m,b+40)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(d))
W= *_i32(a,uint32(a0)+12)
if W!=0{goto C
}
*_i32(a,uint32(b)+32)=1
e:a7= *(*int32)(unsafe.Add(a,_consts[67]))
Fn11631(m,a7,c,9013332,5,b+24)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
Fn13803(m,b+24)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
m.G0=b+80
return
h:base.Wasm_trap_unreachable()
for{}
a:return
i:A=an
goto j
k:ar= *_i32(a,uint32(B)+32)
p=ar
goto l
m:C=p
goto n
o:E=0
goto p
q:G=0
goto r
s:I=0
goto t
u:s=0
goto c
v:t=0
goto w
d:u=0
P= *_i32(a,uint32(d))
if P==u{v=u
goto f
}
Q= *_i32(a,uint32(P)+28)
if Q==0{v=u
goto f
}
aH= *_i32(a,uint32(Q))
v=aH
f:Fn11635(m,O,c,9021539,2,base.I64_extend_i32_u(v))
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto x
y:w=0
goto z
A:S=Fn13254(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+48)=775
*_i32(a,uint32(b)+40)=S
e=w
D:if e==0{goto E
}
aL= *_i32(a,uint32(e)+20)
j=aL
F:if j!=0{goto G
}
H:if e==0{goto I
}
aW= *_i32(a,uint32(e))
x=aW
J:if x!=0{e=x
goto D
}
goto B
E:j=0
goto F
G:if e==0{goto K
}
aM= *_i32(a,uint32(e)+24)
g=aM
L:if g!=0{goto M
}
aT= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(b)+24)=aT
V=6
N: *_i32(a,uint32(b)+32)=V
aU=Fn37997(m,j)
a=m.M
Fn13292(m,S,j,aU,b+24)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto H
K:g=0
goto L
M:f=Fn37997(m,g)
a=m.M
if 2<=uint32(f){goto O
}
if f==0{goto P
}
aQ=int32(*_u8(a,uint32(g)))
aR= *_i32(a,uint32(aQ<<2)+uint32(_consts[68]))
k=aR
g: *_i32(a,uint32(b)+24)=k
aS=int32(*_u8(a,uint32(k)+4))
if aS&64!=0{goto Q
}
U=262
R:V=U
goto N
O:h=Fn11465(m,f,1,24)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(h)+16)=f
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
T=h+20
if f!=0{goto S
}
T:aO=0
*_u8(a,uint32(f+T))=uint8(aO)
k=h
goto g
S:base.MemoryCopy(m,T,g,f)
goto T
P:aP= *(*int32)(unsafe.Add(a,_consts[66]))
k=aP
goto g
Q:U=6
goto R
I:x=0
goto J
C:y=Fn13254(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=y
Fn13263(m,y)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
z=W
U:a3= *_i32(a,uint32(l))
Fn9555(m,b+8,a3,z)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn13301(m,y,b+8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
X= *_i32(a,uint32(z)+8)
if X!=0{z=X
goto U
}
goto e
goto e
}
func Fn10353(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,f,d,aa,ab,ac,s,ad,ae,af,ag,b,t,ah,u,v int32
var w,ai,j,aj,ak,x,g,al,am,y,an,ao,n,ap,z,aq int32
var h,ar,as,A,at,au,i,av,aw,o,ax,ay,az,B,C,aA int32
var aB,D,aC,aD,aE,aF,aG,aH,aI,E,F,e,aJ,G,aK,aL int32
var k,H,aM,aN,I,J,aO,aP,K,aQ,L,p,aR,N,aS,aT int32
var O,aU,P,aV,aW,Q,aX,aY,R,aZ,a0,q,r,S,a1,a2 int32
var T,a3,a4,U,a5,a6,V,a7,a8,W,X,Y,a9,c,Z int32
_,_,_,_=al,ar,av,aA
l=0
f=m.G0
d=f+ -64
m.G0=d
*_i32(a,uint32(d)+60)=l
*_i32(a,uint32(d)+56)=l
*_i32(a,uint32(d)+52)=l
aa= *_i32(a,uint32(l0)+28)
ab=int32(*_u8(a,uint32(l0)+24))
ac= *(*int32)(unsafe.Add(a,_consts[69]))
*_i32(a,uint32(d)+4)=ac
*_i32(a,uint32(f+-48))=f+ -8
*_i32(a,uint32(f+-44))=f+ -20
*_i32(a,uint32(f+-40))=f+ -12
*_i32(a,uint32(f+-36))=f+ -24
*_i32(a,uint32(d))=f+ -28
*_i32(a,uint32(d)+8)=f+ -4
*_i32(a,uint32(d)+12)=f+ -16
if ab==8{goto f
}
s=l
g:ad=Fn11539(m,aa,s,9600385,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad== -1{goto d
}
af= *_i32(a,uint32(d)+36)
ag= *_i32(a,uint32(af))
b= *_i32(a,uint32(ag-8))
if b==0{goto h
}
u= *_i32(a,uint32(d)+60)
v= *_i32(a,uint32(d)+56)
w= *_i32(a,uint32(d)+52)
ai=m.G0
j=ai-48
m.G0=j
if b!=0{goto i
}
x=0
j: *_i32(a,uint32(j))=9831257
g=0
al=Fn15158(m,g,g,g,x,g,25,1,3,g,g,g,g,g,8635152,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c= -1
b:m.G0=j+48
if c== -1{goto k
}
Z=3
l: *_i32(a,uint32(l1)+8)=Z
d:m.G0=d- -64
return
f:s=l0+16
goto g
a:return
h:t=0
Fn13876(m,t,8520852,t)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
m:y= *_i32(a,uint32(b)+4)
if y==0{goto n
}
an= *_i32(a,uint32(y))
ao= *_i32(a,uint32(an))
n=ao
o:if n==0{goto e
}
if n==0{goto p
}
ap= *_i32(a,uint32(n)+8)
z=ap
q:if z==0{goto e
}
aq= *_i32(a,uint32(b)+32)
*_i32(a,uint32(j)+32)=9830913
h=0
ar=Fn15158(m,h,h,h,aq,h,25,1,3,h,h,h,h,h,8635152,j+32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c= -1
goto b
i:aj= *_i32(a,uint32(b))
if aj!=0{goto m
}
ak= *_i32(a,uint32(b)+32)
x=ak
goto j
e:if v!=0{goto r
}
E= *_i32(a,uint32(b))
F=0
*_i32(a,uint32(E)+20)=F
*_i32(a,uint32(E)+12)=F
c:e= -1
aJ= *_i32(a,uint32(b))
G=Fn15573(m,aJ,9358516)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if G<0{c=e
goto b
}
aL= *_i32(a,uint32(b))
k=b+28
H=Fn15539(m,aL,1,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if H<0{c=e
goto b
}
aN= *_i32(a,uint32(b))
if u!=0{goto s
}
I=9433393
t:J=Fn15573(m,aN,I)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if J<0{c=e
goto b
}
aP= *_i32(a,uint32(b))
K=Fn15539(m,aP,1,k)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if K<0{c=e
goto b
}
L=G+H+J+K
p= *_i32(a,uint32(b))
aR= *_i32(a,uint32(p)+12)
if aR!=0{goto u
}
q=p
r=L
v:if w!=0{goto w
}
W=r
X=q
x:Y=Fn15573(m,X,9790113)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if Y<0{c=e
goto b
}
c=Y+W
goto b
n:n=0
goto o
p:z=0
goto q
r:A=Fn15124(m,v)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if A==0{goto y
}
o= *_i32(a,uint32(b))
*_i32(a,uint32(o)+12)=A
ax= *_i32(a,uint32(o)+20)
if ax==0{goto z
}
C=o
A:aA=Fn15127(m,C,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
D= *_i32(a,uint32(b)+40)
if D==0{goto c
}
aC= *_i32(a,uint32(D)+60)
if aC!=0{goto c
}
aD= *_i32(a,uint32(b))
aE= *_i32(a,uint32(aD)+12)
aF= *_i32(a,uint32(aE))
aG=Fn15578(m,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(b)+40)
*_i32(a,uint32(aI)+60)=aG
goto c
y:au= *_i32(a,uint32(b)+32)
*_i32(a,uint32(j)+16)=9756788
i=0
av=Fn15158(m,i,i,i,au,i,25,32,3,i,i,i,i,i,8635152,j+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c= -1
goto b
z:ay=Fn15070(m,4000)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
B= *_i32(a,uint32(b))
*_i32(a,uint32(B)+20)=ay
C=B
goto A
s:I=u
goto t
u:N=Fn15573(m,p,9358614)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if N<0{c=e
goto b
}
aT= *_i32(a,uint32(b))
O=Fn15539(m,aT,1,k)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if O<0{c=e
goto b
}
P= *_i32(a,uint32(b))
aV= *_i32(a,uint32(P)+12)
aW= *_i32(a,uint32(aV))
Q=Fn15573(m,P,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if Q<0{c=e
goto b
}
aY= *_i32(a,uint32(b))
R=Fn15539(m,aY,1,k)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if R<0{c=e
goto b
}
a0= *_i32(a,uint32(b))
q=a0
r=N+L+O+Q+R
goto v
w:S=Fn15573(m,q,9358717)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if S<0{c=e
goto b
}
a2= *_i32(a,uint32(b))
T=Fn15539(m,a2,1,k)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if T<0{c=e
goto b
}
a4= *_i32(a,uint32(b))
U=Fn15573(m,a4,w)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if U<0{c=e
goto b
}
a6= *_i32(a,uint32(b))
V=Fn15539(m,a6,1,k)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if V<0{c=e
goto b
}
a8= *_i32(a,uint32(b))
W=S+r+T+U+V
X=a8
goto x
k:Z=2
goto l
}
func Fn10398(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,ae,e,x,af,k,ag,y,z,ah,A,l,ai,aj,u,n int32
var B,ak,C,D,al,am,E,o,i,v,w,F,G,H,an,I int32
var p,ao,ap,J,q,r,s,K,L,N,O,aq,d,P,ar,Q int32
var as,f,R,S,at,au,g,T,av,aw,ax,ay,az,b,aA,aB int32
var j,aC,aD,U,aE,aF,aG,V,aH,c,aI,aJ,W,aK,X,aL int32
var aM,aN,Y,aO,aP,aQ,Z,aR,aS,aT,aU,aV,aa,aW,ab,aX int32
var aY,aZ,a0,h,a1,a2,a3,ac,a4,a5,a6,a7,a8,ad,a9 int32
_,_=aS,a5
t=0
ae=m.G0
e=ae-16
m.G0=e
x= *_i32(a,uint32(l0)+28)
if x&-2!=2{goto k
}
k=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag!=6{goto l
}
A= *_i32(a,uint32(k))
if A!=0{l=A
goto h
}
u=0
m:n=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B!=6{goto n
}
am= *_i32(a,uint32(n))
E=am
o:o=E
i=0
p:v=0
if x==2{d=v
goto c
}
w=l0+80
F=int32(*_u8(a,uint32(l0)+88))
if F!=6{goto q
}
I= *_i32(a,uint32(w))
if I==0{d=v
goto c
}
p=I
r:ao= *_i32(a,uint32(p)+16)
ap=Fn37997(m,p+20)
a=m.M
if ao==ap{d=p
goto c
}
J=3
s:q=J
r=w
s=17
e:K=s
L=q
N=r
O=9
t:Fn11503(m,O,L,0,K,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:m.G0=e+16
return
c:P= *_i32(a,uint32(l0)+16)
if i!=0{goto u
}
if d==0{goto v
}
aY= *_i32(a,uint32(o)+16)
aZ=Fn37997(m,o+20)
a=m.M
if aY!=aZ{goto w
}
h=Fn10399(m,u,o)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if h==0{goto b
}
*_i32(a,uint32(e))=d
a2=int32(*_u8(a,uint32(d)+4))
if a2&64!=0{goto x
}
a3= *_i32(a,uint32(d))
*_i32(a,uint32(d))=a3+1
ac=262
y: *_i32(a,uint32(e)+8)=ac
a4= *_i32(a,uint32(P-52))
a5=Fn13286(m,a4,h,e)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=int32(*_u8(a,uint32(h)+4))
if a7&64!=0{goto i
}
a8= *_i32(a,uint32(h))
ad=a8-1
*_i32(a,uint32(h))=ad
if ad!=0{goto i
}
Fn11415(m,h)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=3
goto b
k:Fn11502(m,2,3)
a=m.M
af=m.ExcPending
if af==0{K=0
L=t
N=t
O=1
goto t
}
a:return
h:ai= *_i32(a,uint32(l)+16)
aj=Fn37997(m,l+20)
a=m.M
if ai==aj{u=l
goto m
}
q=1
r=k
s=16
goto e
l:y=1
z=Fn11520(m,k,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if z!=0{l=z
goto h
}
q=y
r=k
s=16
goto e
n:if B==7{goto z
}
C=2
D=Fn11520(m,n,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if D!=0{E=D
goto o
}
q=C
r=n
s=26
goto e
z:ak= *_i32(a,uint32(n))
o=t
i=ak
goto p
q:if F==1{d=v
goto c
}
G=3
H=Fn11520(m,w,G)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if H!=0{p=H
goto r
}
J=G
goto s
u:if d!=0{goto A
}
Q= *_i32(a,uint32(i)+20)
if Q!=0{goto B
}
C: *_i32(a,uint32(l1)+8)=3
goto b
A:Fn11511(m,3,8422892,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
B:as= *_i32(a,uint32(i)+16)
f=as
R=0
S=Q
D:at=int32(*_u8(a,uint32(i)+8))
if at&4!=0{goto E
}
au= *_i32(a,uint32(f)+24)
g=au
T=f+32
F:av=int32(*_u8(a,uint32(f)+8))
if av==0{goto d
}
if g==0{goto G
}
ax= *_i32(a,uint32(g)+16)
ay=Fn37997(m,g+20)
a=m.M
if ax!=ay{goto H
}
b=Fn10399(m,u,g)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if b==0{goto b
}
aB=int32(*_u8(a,uint32(f)+8))
if aB==6{goto I
}
U=Fn13649(m,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if U!=0{c=U
goto f
}
aF=int32(*_u8(a,uint32(b)+4))
if aF&64!=0{goto b
}
aG= *_i32(a,uint32(b))
V=aG-1
*_i32(a,uint32(b))=V
if V!=0{goto b
}
Fn11415(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
E:g=R
T=f+16
goto F
d:ab=S-1
if ab!=0{f=T
R=g
S=ab
goto D
}
goto C
G:Fn11510(m,2,8528183,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
H:Fn11511(m,3,8582171,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
f:aI= *_i32(a,uint32(c)+16)
aJ=Fn37997(m,c+20)
a=m.M
if aI!=aJ{goto J
}
*_i32(a,uint32(e))=c
aQ= *_i32(a,uint32(c)+4)
if aQ&64!=0{goto K
}
Z=262
L: *_i32(a,uint32(e)+8)=Z
aR= *_i32(a,uint32(P-52))
aS=Fn13286(m,aR,b,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=int32(*_u8(a,uint32(b)+4))
if aU&64!=0{goto d
}
aV= *_i32(a,uint32(b))
aa=aV-1
*_i32(a,uint32(b))=aa
if aa!=0{goto d
}
Fn11415(m,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto d
I:j= *_i32(a,uint32(f))
aC=int32(*_u8(a,uint32(j)+4))
if aC&64!=0{c=j
goto f
}
aD= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aD+1
c=j
goto f
J:W= *_i32(a,uint32(c)+4)
if W&64!=0{goto g
}
aK= *_i32(a,uint32(c))
X=aK-1
*_i32(a,uint32(c))=X
if X!=0{goto g
}
if W&128!=0{goto M
}
Fn11415(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
g:aM=int32(*_u8(a,uint32(b)+4))
if aM&64!=0{goto j
}
aN= *_i32(a,uint32(b))
Y=aN-1
*_i32(a,uint32(b))=Y
if Y!=0{goto j
}
Fn11415(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
j:Fn11511(m,3,8582258,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
M:Fn38023(m,c)
a=m.M
goto g
K:Z=6
goto L
v:Fn11511(m,3,8849879,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
w:Fn11511(m,2,8582139,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
x:ac=6
goto y
}
func Fn10845(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var al,q,L,z,am,an,ao,b,ap,aq,ar,h,N,r,O,i int32
var as,at,s,P,A,au,av,aw,ax,B,C,Q,j,k,R,ay int32
var az,aA,S,T,D,f,E,l,U,F,V,W,t,u,X,Y int32
var aB,Z,n,aa,c,aC,aD,aE,aF,aG,ab,aH,aI,aJ,v,aK int32
var ac,aL,ad,ae,af,aM,aN,ag,w,x,o,aO,G,aP,aQ,H int32
var aR,y,d,I,J,aS,aT,ah,ai,aj,p,K,aU,aV,g,aW int32
var ak,aX,e int32
var aY,aZ,a0,a1 int64
al=m.G0
q=al-16
m.G0=q
L=1
z= *_i32(a,uint32(l0))
am= *_i32(a,uint32(l0)+4)
an= *_i32(a,uint32(l0)+788)
ao= *_i32(a,uint32(l0)+136)
b= *_i32(a,uint32(z))
ap= *_i32(a,uint32(z)+4)
aq=Fn10846(m,l1,z,am,an,ao,l0+700,b,ap,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{e=L
goto b
}
h= *_i32(a,uint32(l1))
if h==0{goto g
}
*_i32(a,uint32(l1)+48)=20
*_i32(a,uint32(l1)+44)=l1+24
N=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l1)+12)=uint8(N)
if h==1{goto h
}
r=b+1
O=255
if N&O==O{goto i
}
if 7<=uint32(h){goto j
}
n=r
k:aa=0
c=Fn37982(m,n,aa,b+h-n)
a=m.M
if c==aa{goto l
}
aC=Fn11472(m,n,c-n)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l1)+16)=aC
aE= *_i32(a,uint32(l1))
if uint32(aE)<uint32(c-b+32){goto m
}
aF= *_i32(a,uint32(c)+1)
*_i32(a,uint32(l1)+20)=aF
aG= *_i32(a,uint32(l1)+44)
aY= *_i64(a,uint32(c)+5)
*_i64(a,uint32(aG))=aY
ab=int32(*_u16(a,uint32(c)+14))
*_i32(a,uint32(l1)+52)=ab
aH=int32(*_u8(a,uint32(c)+16))
*_u8(a,uint32(l1)+56)=uint8(aH)
aI=int32(*_u16(a,uint32(c)+17))
*_u16(a,uint32(l1)+58)=uint16(aI)
aJ= *_i32(a,uint32(l1))
v=c+32
if uint32(aJ)<=uint32(v-b){goto n
}
ac= *_i32(a,uint32(l1)+44)
aL= *_i32(a,uint32(v)+8)
*_i32(a,uint32(ac)+16)=aL
aZ= *_i64(a,uint32(v))
*_i64(a,uint32(ac)+8)=aZ
ad= *_i32(a,uint32(l1)+52)
ae= *_i32(a,uint32(l1))
af=c+45
if uint32(ae)<=uint32(af-b){y=ad
d=af
goto e
}
aM=int32(*_u8(a,uint32(c)+19))
aN=int32(*_u8(a,uint32(c)+20))
ag=aM<<16|aN<<24|ad
*_i32(a,uint32(l1)+52)=ag
w=int32(*_u8(a,uint32(c)+21))
*_i32(a,uint32(l1)+48)=w
x=c+44
if uint32(w)<21{y=ag
d=x
goto e
}
if uint32(ae)<uint32(x-b+w-20){goto o
}
o=Fn11462(m,w)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
G= *_i32(a,uint32(l1)+44)
a0= *_i64(a,uint32(G))
*_i64(a,uint32(o))=a0
a1= *_i64(a,uint32(G)+8)
*_i64(a,uint32(o)+8)=a1
aP= *_i32(a,uint32(G)+16)
*_i32(a,uint32(o)+16)=aP
aQ= *_i32(a,uint32(l1)+48)
H=aQ-20
if H!=0{goto p
}
q: *_i32(a,uint32(l1)+44)=o
aR= *_i32(a,uint32(l1)+52)
y=aR
d=H+x
e:if y&524288==0{goto r
}
I= *_i32(a,uint32(l1))
J=d-b
if uint32(I)<uint32(J+1){goto s
}
if J==I{goto t
}
ah=0
ai=I-J
aj=Fn37982(m,d,ah,ai)
a=m.M
if aj!=0{goto u
}
p=ai
v:K=Fn11462(m,p+1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if p!=0{goto w
}
x: *_i32(a,uint32(l1)+584)=K
aV=0
*_u8(a,uint32(p+K))=uint8(aV)
e=ah
b:m.G0=q+16
return e
a:return 0
c: *_i32(a,uint32(q))=g
Fn10898(m,0,2,9514357,q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ak=0
Fn10898(m,ak,2,9038008,ak)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=L
goto b
g:g=400
goto c
h:g=407
goto c
i: *_i32(a,uint32(l1)+580)=2000
i=0
as= *(*int32)(unsafe.Add(a,_consts[70]))
*_i32(a,uint32(l1)+574)=as
at=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
*_u8(a,uint32(l1)+578)=uint8(at)
s=l1+574
P=l1+61
A=h-1
if uint32(A)<3{k=i
goto d
}
au=int32(*_u16(a,uint32(b)+1))
*_i32(a,uint32(l1)+580)=au
av=int32(*_u8(a,uint32(b)+3))
if av!=35{goto y
}
if uint32(A)<8{k=i
goto d
}
aw=int32(*_u8(a,uint32(b)+8))
*_u8(a,uint32(s)+4)=uint8(aw)
ax= *_i32(a,uint32(b)+4)
*_i32(a,uint32(s))=ax
B=b+9
z:C=r-B+A
if C==0{k=i
goto d
}
Q=512
if Q<=C{goto A
}
j=C
B:if j==0{k=j
goto d
}
base.MemoryCopy(m,P,B,j)
k=j
d:R=0
*_u8(a,uint32(l1)+579)=uint8(R)
*_u8(a,uint32(k+P))=uint8(R)
ay= *_i32(a,uint32(l1)+580)
if ay!=1040{e=i
goto b
}
az=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
*_u8(a,uint32(s)+4)=uint8(az)
aA= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(s))=aA
e=i
goto b
y:B=b+3
goto z
A:j=Q
goto B
j:S=9510415
T=int32(*_u8(a,uint32(r)))
if T==0{goto C
}
D=b+2
f=S
E=5
l=T
D:U=int32(*_u8(a,uint32(f)))
if l!=U{t=f
u=l
goto f
}
if U==0{t=f
u=l
goto f
}
if E==0{t=f
u=l
goto f
}
F=1
V=f+F
W=int32(*_u8(a,uint32(D)))
if W!=0{D=D+F
f=V
E=E-F
l=W
goto D
}
t=V
u=0
f:X=t
Y=u
E:aB=int32(*_u8(a,uint32(X)))
if Y-aB!=0{goto F
}
Z=b+7
G:n=Z
goto k
C:X=S
Y=0
goto E
F:Z=r
goto G
l:g=434
goto c
m:g=439
goto c
n:aK=1
*_u8(a,uint32(l1)+60)=uint8(aK)
y=ab
d=v
goto e
o:g=485
goto c
p:base.MemoryCopy(m,o+20,x,H)
goto q
r:e=0
goto b
s:g=502
goto c
t:aS=Fn11471(m,9844351)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l1)+584)=aS
e=0
goto b
u:p=aj-d
goto v
w:base.MemoryCopy(m,K,d,p)
goto x
}
func Fn11041(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aW,aX,d,b,w,aY,aZ,ai,a0,aj,a1,a2,a3,a4,ak,a5 int32
var al,a6,a7,F,a8,a9,am,ba,an,bb,bc,G,bd,ao,be,bf int32
var bg,k,bh,bi,l,x,ap,H,bj,n,bk,aq,bl,I,bm,bn int32
var o,ar,y,as,at,bo,i,p,J,e,bp,au,bq,av,c,z int32
var K,A,j,aw,ax,L,br,N,bs,ay,az,bt,aA,O,aB,aC int32
var P,bu,aD,bv,bw,bx,Q,q,f,R,S,by,T,bz,U,bA int32
var aE,aF,bB,B,V,aG,aH,W,bC,aI,bD,bE,bF,aJ,X,bG int32
var bH,aK,aL,Y,r,g,Z,aa,bI,ab,bJ,ac,bK,aM,aN,bL int32
var C,ad,aO,aP,aQ,bM,ae,bN,bO,bP,aR,h,s,bQ,aS,bR int32
var bS,bT,bU,D,bV,aT,bW,bX,bY,E,af,bZ,t,b0,aU,b1 int32
var ag,b2,b3,u,b4 int32
var b5,v,aV,ah int64
_=bi
aW=m.G0
aX=m.G4
if aW-aX<65536{goto s
}
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+20)=0
if uint32(l0)<=2{goto t
}
bg= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+32)=bg
b5= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+24)=b5
if l0!=3{goto b
}
k=l1
u:if k==0{goto b
}
bh= *(*int32)(unsafe.Add(a,_consts[74]))
bi=base.B2i32(l0==2)
if l0==2{goto v
}
l=bh+20
w:x=d+ -44
if k!=0{H=k
goto h
}
ap= *_i32(a,uint32(x))
if ap!=0{H=ap
goto h
}
o=0
f:if o==0{goto i
}
ar=base.B2i32(l0!=2)
y=o
v=0
x:as=61
at=Fn37989(m,y,as)
a=m.M
bo=int32(*_u8(a,uint32(at)))
if bo==as{goto y
}
i=0
z: *_i32(a,uint32(b)+44)=i
if ar==0{goto A
}
e=y
B:bp=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if bp&1!=0{goto C
}
au=28086528
D:aV= *_i64(a,uint32(au))
if aV<=v{goto E
}
if i!=0{goto F
}
aJ=9844351
*_i32(a,uint32(b)+44)=aJ
X=0
bG=Fn11472(m,aJ,X)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
*_i32(a,uint32(b)+44)=bG
if l0==2{ae=X
goto j
}
aK=X
G:aL=Fn37997(m,e)
a=m.M
if aL!=0{goto H
}
aQ=e
I:bM=0
*_u8(a,uint32(aQ))=uint8(bM)
ae=aK
j:bN= *(*int32)(unsafe.Add(a,_consts[76]))
bO=m.T0[bN].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,d+-20,ae,d+-48)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO!=0{goto J
}
K:bX= *_i32(a,uint32(b)+44)
Fn11415(m,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ah=v+1
k:E=d+ -44
af= *_i32(a,uint32(E))
if af!=0{goto L
}
u=0
g:if u!=0{y=u
v=ah
goto x
}
i:Fn11415(m,k)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b:m.G0=b- -64
return
s:base.Wasm_trap_unreachable()
for{}
t:w=Fn13256(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(b)+32)=775
*_i32(a,uint32(b)+24)=w
switch l0-1{case 0:goto M
case 1:goto N
default:}
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if aZ==0{goto l
}
ai= *(*int32)(unsafe.Add(a,_consts[78]))
a0= *_i32(a,uint32(ai))
aj=a0-1
*_i32(a,uint32(ai))=aj
if aj!=0{goto l
}
a1= *(*int32)(unsafe.Add(a,_consts[78]))
Fn13802(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
l: *(*int32)(unsafe.Add(a,_consts[79]))=775
*(*int32)(unsafe.Add(a,_consts[78]))=w
Fn11066(m,d+-40)
a=m.M
a3=m.ExcPending
if a3==0{goto b
}
a:return
m:be=Fn11471(m,ao)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
k=be
goto u
N:a9=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
if a9==0{goto n
}
am= *(*int32)(unsafe.Add(a,_consts[81]))
ba= *_i32(a,uint32(am))
an=ba-1
*_i32(a,uint32(am))=an
if an!=0{goto n
}
bb= *(*int32)(unsafe.Add(a,_consts[81]))
Fn13802(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
n: *(*int32)(unsafe.Add(a,_consts[82]))=775
*(*int32)(unsafe.Add(a,_consts[81]))=w
G= *(*int32)(unsafe.Add(a,_consts[83]))
if G==0{goto b
}
bd=int32(*_u8(a,uint32(G)))
if bd==0{goto b
}
ao=G
goto m
M:a4=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if a4==0{goto o
}
ak= *(*int32)(unsafe.Add(a,_consts[85]))
a5= *_i32(a,uint32(ak))
al=a5-1
*_i32(a,uint32(ak))=al
if al!=0{goto o
}
a6= *(*int32)(unsafe.Add(a,_consts[85]))
Fn13802(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
o: *(*int32)(unsafe.Add(a,_consts[86]))=775
*(*int32)(unsafe.Add(a,_consts[85]))=w
F= *(*int32)(unsafe.Add(a,_consts[87]))
if F==0{goto b
}
a8=int32(*_u8(a,uint32(F)))
if a8!=0{ao=F
goto m
}
goto b
v:l=23672529
goto w
h:bj=Fn38005(m,H,l)
a=m.M
n=bj+H
bk=int32(*_u8(a,uint32(n)))
if bk==0{goto O
}
bl=Fn37992(m,n,l)
a=m.M
I=bl+n
bm=int32(*_u8(a,uint32(I)))
if bm!=0{goto P
}
*_i32(a,uint32(x))=0
o=n
goto f
O:aq=0
*_i32(a,uint32(x))=aq
o=aq
goto f
P:bn=0
*_u8(a,uint32(I))=uint8(bn)
*_i32(a,uint32(x))=I+1
o=n
goto f
y:i=at
goto z
A:p=y
Q:J=int32(*_u8(a,uint32(p)))
if base.B2i32(5<=uint32(J-9))&base.B2i32(J!=32)==0{goto R
}
if p==i{ah=v
goto k
}
if J==0{ah=v
goto k
}
e=p
goto B
R:p=p+1
goto Q
C:au=28087568
goto D
E: *_i64(a,uint32(b))=aV
Fn10898(m,0,2,9465624,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto i
F: *_i32(a,uint32(b)+44)=i+1
av=0
*_u8(a,uint32(i))=uint8(av)
c= *_i32(a,uint32(b)+44)
z=Fn37997(m,c)
a=m.M
if ar==av{goto S
}
if z!=0{goto T
}
W=c
U:bC=0
*_u8(a,uint32(W))=uint8(bC)
aI=W-c
bD= *_i32(a,uint32(b)+44)
bE=Fn11472(m,bD,aI)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
*_i32(a,uint32(b)+44)=bE
aK=aI
goto G
S:if z!=0{goto V
}
P=c
W:bu=0
*_u8(a,uint32(P))=uint8(bu)
aD=P-c
bv= *_i32(a,uint32(b)+44)
bw=Fn11472(m,bv,aD)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(b)+44)=bw
ae=aD
goto j
V:K=z
A=c
j=c
X:aw=int32(*_u8(a,uint32(j)))
ax=K-1
if uint32(ax)<2{goto c
}
if aw!=37{goto c
}
L=int32(*_u8(a,uint32(j)+1))
br=Fn37837(m,L)
a=m.M
if br==0{goto c
}
N=int32(*_u8(a,uint32(j)+2))
bs=Fn37837(m,N)
a=m.M
if bs==0{goto c
}
ay=6
az=9
bt=int32(uint32(N)>>(uint(ay)%32))*az+(N&15|(int32(uint32(L)>>(uint(ay)%32))*az+L)<<4)
*_u8(a,uint32(A))=uint8(bt)
aA=j+2
O=K-3
Y:aB=1
aC=A+aB
if O!=0{K=O
A=aC
j=aA+aB
goto X
}
P=aC
goto W
c: *_u8(a,uint32(A))=uint8(aw)
aA=j
O=ax
goto Y
T:Q=z
q=c
f=c
Z:R=Q-1
S=int32(*_u8(a,uint32(f)))
if S==43{goto aa
}
if uint32(R)<2{goto d
}
if S!=37{goto d
}
T=int32(*_u8(a,uint32(f)+1))
bz=Fn37837(m,T)
a=m.M
if bz==0{goto d
}
U=int32(*_u8(a,uint32(f)+2))
bA=Fn37837(m,U)
a=m.M
if bA==0{goto d
}
aE=6
aF=9
bB=int32(uint32(U)>>(uint(aE)%32))*aF+(U&15|(int32(uint32(T)>>(uint(aE)%32))*aF+T)<<4)
*_u8(a,uint32(q))=uint8(bB)
B=Q-3
V=f+2
p:aG=1
aH=q+aG
if B!=0{Q=B
q=aH
f=V+aG
goto Z
}
W=aH
goto U
aa:by=32
*_u8(a,uint32(q))=uint8(by)
B=R
V=f
goto p
d: *_u8(a,uint32(q))=uint8(S)
B=R
V=f
goto p
H:Y=aL
r=e
g=e
ab:Z=Y-1
aa=int32(*_u8(a,uint32(g)))
if aa==43{goto ac
}
if uint32(Z)<2{goto e
}
if aa!=37{goto e
}
ab=int32(*_u8(a,uint32(g)+1))
bJ=Fn37837(m,ab)
a=m.M
if bJ==0{goto e
}
ac=int32(*_u8(a,uint32(g)+2))
bK=Fn37837(m,ac)
a=m.M
if bK==0{goto e
}
aM=6
aN=9
bL=int32(uint32(ac)>>(uint(aM)%32))*aN+(ac&15|(int32(uint32(ab)>>(uint(aM)%32))*aN+ab)<<4)
*_u8(a,uint32(r))=uint8(bL)
C=Y-3
ad=g+2
q:aO=1
aP=r+aO
if C!=0{Y=C
r=aP
g=ad+aO
goto ab
}
aQ=aP
goto I
ac:bI=32
*_u8(a,uint32(r))=uint8(bI)
C=Z
ad=g
goto q
e: *_u8(a,uint32(r))=uint8(aa)
C=Z
ad=g
goto q
J:aR= *_i32(a,uint32(b)+44)
h= *_i32(a,uint32(b)+16)
if 2<=uint32(h){goto ad
}
if h==0{goto ae
}
bT=int32(*_u8(a,uint32(aR)))
bU= *_i32(a,uint32(bT<<2)+uint32(_consts[68]))
D=bU
r: *_i32(a,uint32(b)+48)=D
bV= *_i32(a,uint32(D)+4)
if bV&64!=0{goto af
}
aT=262
ag: *_i32(a,uint32(b)+56)=aT
Fn11035(m,e,d+-16,d+-40)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
goto K
ad:s=Fn11465(m,h,1,24)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(s)+16)=h
*_i64(a,uint32(s)+8)=0
*_i64(a,uint32(s))=94489280513
aS=s+20
if h!=0{goto ah
}
ai:bR=0
*_u8(a,uint32(h+aS))=uint8(bR)
D=s
goto r
ah:base.MemoryCopy(m,aS,aR,h)
goto ai
ae:bS= *(*int32)(unsafe.Add(a,_consts[66]))
D=bS
goto r
af:aT=6
goto ag
L:bZ=Fn38005(m,af,l)
a=m.M
t=bZ+af
b0=int32(*_u8(a,uint32(t)))
if b0==0{goto aj
}
b1=Fn37992(m,t,l)
a=m.M
ag=b1+t
b2=int32(*_u8(a,uint32(ag)))
if b2!=0{goto ak
}
*_i32(a,uint32(E))=0
u=t
goto g
aj:aU=0
*_i32(a,uint32(E))=aU
u=aU
goto g
ak:b3=0
*_u8(a,uint32(ag))=uint8(b3)
*_i32(a,uint32(E))=ag+1
u=t
goto g
}
func Fn11306(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aG,c,aH,g,aI,e,D,aJ,aK,aL,aM,aN,r,aO,aP,aQ int32
var p,aR,E,aS,s,d,aT,aU,F,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,a3,a4,a5,a6,a7,a8,G,a9,H,I,ba,bb,J,K,bc int32
var bd,be,bf,bg,bh,bi,bj,L,bk,t,N,O,bl,l,bm,bn int32
var bo,bp,bq,n,u,br,f,h,bs,bt,v,P,w,Q,R,S int32
var T,x,U,V,W,X,Y,Z,aa,ab,ac,y,i,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,o,ap,aq,ar,as,bu,at int32
var au,z,av,j,A,aw,bv,ax,B,ay,bw,az,C,aA,k,aB int32
var aC,bx,aD,aE,aF,by,q,b int32
aG= *_i32(a,uint32(l0)+68)
c=aG+l2*28
aH= *_i32(a,uint32(l1)+36)
g=aH+l2*36
aI= *_i32(a,uint32(g)+20)
if l3==aI{goto g
}
bd= *_i32(a,uint32(g)+12)
if bd!=l3{goto a
}
be=int32(*_u8(a,uint32(c)+24))
switch be-22{case 0:goto h
case 1:goto i
default:}
a:b=0
b:return b
g:e=1
D=int32(*_u8(a,uint32(c)+24))
switch D-22{case 0:goto j
case 1,2,3,4,5,6,7,8:goto a
case 9:goto k
default:}
switch D-68{case 0:goto l
default:goto a
case 3:b=e
goto b
}
j:bb=int32(*_u8(a,uint32(c)+25))
if bb!=8{goto a
}
J= *_i32(a,uint32(l1)+44)
if J==0{b=e
goto b
}
K= *_i32(a,uint32(g))
if K<0{b=e
goto b
}
bc=int32(*_u8(a,uint32(J+K*40)))
if bc&128==0{goto a
}
b=e
goto b
k:a4=int32(*_u8(a,uint32(c)+25))
switch a4-1{case 0:goto m
default:goto a
case 7:goto n
}
l:aJ=int32(*_u8(a,uint32(c)+25))
switch aJ{case 0:goto o
case 1:goto p
default:}
c:s=0
f:d=s
q:if d==0{goto a
}
aT= *_i32(a,uint32(d)+8)
if aT!=0{goto a
}
aU= *_i32(a,uint32(d)+292)
if aU!=0{goto a
}
F= *_i32(a,uint32(d)+280)
aV= *_i32(a,uint32(F)+64)
if aV!=8622{goto a
}
aW= *_i32(a,uint32(F)+8)
if aW!=1284{goto a
}
aX= *_i32(a,uint32(d)+228)
if aX!=0{goto a
}
aY= *_i32(a,uint32(d)+232)
if aY!=0{goto a
}
aZ= *_i32(a,uint32(d)+240)
if aZ!=0{goto a
}
a0= *_i32(a,uint32(d)+244)
if a0!=0{goto a
}
a1= *_i32(a,uint32(d)+252)
if a1!=0{goto a
}
a2= *_i32(a,uint32(d)+320)
if a2!=0{goto a
}
a3= *_i32(a,uint32(d)+16)
if a3&4179!=4096{goto a
}
b=e
goto b
o:p= *_i32(a,uint32(l0)+12)
if p==0{goto c
}
aR=int32(*_u8(a,uint32(l0)+6))
if aR&16!=0{goto c
}
E= *_i32(a,uint32(p)+16)
if E&2!=0{goto c
}
aS= *_i32(a,uint32(c)+4)
switch aS&15-1{case 0:s=p
goto f
default:goto c
case 2:goto r
}
p:aK=int32(*_u8(a,uint32(l0)+7))
if aK&2!=0{goto s
}
aM= *_i32(a,uint32(l0)+124)
aN= *_i32(a,uint32(c)+4)
r=aM+aN<<4
t:aO=int32(*_u8(a,uint32(r)+8))
if aO!=6{goto c
}
aP= *_i32(a,uint32(r)+16)
aQ=Fn11386(m,l4,l0,aP)
a=m.M
d=aQ
goto q
s:aL= *_i32(a,uint32(c)+4)
r=aL
goto t
r:if E&32!=0{s=p
goto f
}
goto c
n:H= *_i32(a,uint32(l1)+44)
if H==0{b=e
goto b
}
I= *_i32(a,uint32(g))
if I<0{b=e
goto b
}
ba=int32(*_u8(a,uint32(H+I*40)))
if ba&128==0{goto a
}
b=e
goto b
m:a5=int32(*_u8(a,uint32(l0)+7))
if a5&2!=0{goto u
}
a7= *_i32(a,uint32(l0)+124)
a8= *_i32(a,uint32(c)+4)
G=a7+a8<<4
v:a9=int32(*_u8(a,uint32(G)+8))
if a9!=7{goto a
}
b=e
goto b
u:a6= *_i32(a,uint32(c)+4)
G=a6
goto v
i:l=1
bm=int32(*_u8(a,uint32(c)+25))
if bm==l{goto w
}
aE= *_i32(a,uint32(l1)+44)
if aE==0{b=l
goto b
}
aF= *_i32(a,uint32(g))
if aF<0{b=l
goto b
}
by= *_i32(a,uint32(aE+aF*40))
q=by
e:if q&7!=0{b=l
goto b
}
goto a
h:bf=int32(*_u8(a,uint32(c)+26))
switch bf-1{case 0:goto x
default:goto a
case 7:}
t=1
N= *_i32(a,uint32(l1)+44)
if N==0{b=t
goto b
}
O= *_i32(a,uint32(g)+4)
if O<0{b=t
goto b
}
bl=int32(*_u8(a,uint32(N+O*40)))
if bl&128==0{goto a
}
b=t
goto b
x:bg=int32(*_u8(a,uint32(l0)+7))
if bg&2!=0{goto y
}
bi= *_i32(a,uint32(l0)+124)
bj= *_i32(a,uint32(c)+8)
L=bi+bj<<4
z:bk=int32(*_u8(a,uint32(L)+8))
if bk!=7{goto a
}
b=1
goto b
y:bh= *_i32(a,uint32(c)+8)
L=bh
goto z
w:bn=int32(*_u8(a,uint32(l0)+7))
if bn&2!=0{goto A
}
bp= *_i32(a,uint32(l0)+124)
bq= *_i32(a,uint32(c)+4)
n=bp+bq<<4
B:u=int32(*_u8(a,uint32(n)+8))
switch u-7{case 0:goto C
default:case 4:b=l
goto b
}
aC=int32(1)<<(uint(u)%32)
bx=int32(*_u8(a,uint32(n)+9))
if bx!=0{q=aC
goto e
}
if u==6{goto D
}
aD=aC
E:q=aD
goto e
C:br=int32(*_u8(a,uint32(n)+9))
if br!=0{goto F
}
f= -2147483520
G:h= *_i32(a,uint32(n))
bs= *_i32(a,uint32(h)+24)
if bs==0{goto H
}
bt=int32(*_u8(a,uint32(h)+8))
if bt&4!=0{goto I
}
ao= *_i32(a,uint32(h)+20)
if ao==0{k=f
goto d
}
o= *_i32(a,uint32(h)+16)
ap=ao<<5
aq=32
ar=ap-aq
if ar&aq!=0{goto J
}
as=int32(*_u8(a,uint32(o)+8))
if as!=0{goto K
}
au=f
L:z=au
av=o+32
M:if ar==0{k=z
goto d
}
j=av
A=z
N:aw=int32(*_u8(a,uint32(j+8)))
if aw!=0{goto O
}
B=A
P:ay=int32(*_u8(a,uint32(j+40)))
if ay!=0{goto Q
}
C=B
R:aA=j- -64
if aA!=o+ap{j=aA
A=C
goto N
}
k=C
d:aB=k
S:q=aB
goto e
A:bo= *_i32(a,uint32(c)+4)
n=bo
goto B
F:f= -1073741696
goto G
H:aB=f|536870912
goto S
I:v=f|2097152
P= *_i32(a,uint32(h)+20)
if P==0{k=v
goto d
}
w= *_i32(a,uint32(h)+16)
Q=4
R=P<<(uint(Q)%32)
S=R-16
T=(int32(uint32(S)>>(uint(Q)%32))+1)&3
if T==0{goto T
}
x=w
U=T<<4
V=v
U:W=int32(*_u8(a,uint32(x+8)))
if W!=0{goto V
}
X=0
W:Y=X|V
Z=16
aa=x+Z
ab=U-Z
if ab!=0{x=aa
U=ab
V=Y
goto U
}
ac=aa
y=Y
X:if uint32(S)<48{k=y
goto d
}
i=ac
ad=y
Y:ae=int32(*_u8(a,uint32(i+56)))
if ae!=0{goto Z
}
af=0
aa:ag=int32(*_u8(a,uint32(i+40)))
if ag!=0{goto ab
}
ah=0
ac:ai=int32(*_u8(a,uint32(i+24)))
if ai!=0{goto ad
}
aj=0
ae:ak=int32(*_u8(a,uint32(i+8)))
if ak!=0{goto af
}
al=0
ag:am=af|(ah|(aj|(al|ad)))
an=i- -64
if an!=w+R{i=an
ad=am
goto Y
}
k=am
goto d
T:ac=w
y=v
goto X
V:X=int32(1024)<<(uint(W)%32)
goto W
Z:af=int32(1024)<<(uint(ae)%32)
goto aa
ab:ah=int32(1024)<<(uint(ag)%32)
goto ac
ad:aj=int32(1024)<<(uint(ai)%32)
goto ae
af:al=int32(1024)<<(uint(ak)%32)
goto ag
J:z=f
av=o
goto M
K:bu= *_i32(a,uint32(o)+24)
if bu!=0{goto ah
}
at=4194304
ai:au=int32(int64(int32(1024)<<(uint(as)%32))|int64(at))|f
goto L
ah:at=8388608
goto ai
O:bv= *_i32(a,uint32(j+24))
if bv!=0{goto aj
}
ax=4194304
ak:B=int32(int64(int32(1024)<<(uint(aw)%32))|int64(ax))|A
goto P
aj:ax=8388608
goto ak
Q:bw= *_i32(a,uint32(j+56))
if bw!=0{goto al
}
az=4194304
am:C=int32(int64(int32(1024)<<(uint(ay)%32))|int64(az))|B
goto R
al:az=8388608
goto am
D:aD= -2147483584
goto E
}
func Fn11541(m*base.Module,l0 int32)int32{a:=m.M
var ao,ap,aq,j,H,w,I,J,x,e,ar,c,as,K,at,au int32
var av,L,aw,k,N,ax,b,d,O,l,ay,n,P,y,Q,R int32
var z,f,az,g,o,aA,S,aB,aC,T,aD,U,V,aE,aF,s int32
var A,aG,W,B,X,t,u,Y,aH,aI,Z,C,aa,D,v,aJ int32
var p,ab,ac,aK,q,aL,aM,aN,aO,aP,aQ,ad,aR,aS,aT,aU int32
var ae,af,aV,aW,ag,r,ah,E,ai,aj,F,h,aX,i,aY,aZ int32
var a0,ak,a1 int32
var a2,a3,a4,a5,a6,al,a7,a8,G,a9,ba,bb,am,an int64
_=a7
ao=m.G0
ap=m.G4
if ao-ap<65536{goto i
}
aq=m.G0
m.G0=aq-32
j= *(*int32)(unsafe.Add(a,_consts[88]))
H= *_i32(a,uint32(j)+4)
w= *_i32(a,uint32(j))
if 56<=uint32(H-w){goto j
}
I=72
J=H-j
if uint32(J)<=uint32(I){goto k
}
x=J
l:e=Fn11462(m,x)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(e)+8)=j
*(*int32)(unsafe.Add(a,_consts[88]))=e
*_i32(a,uint32(e)+4)=x+e
*_i32(a,uint32(e))=e+72
c=e+16
m:as= *_i32(a,uint32(l0)+184)
K=0
Fn13253(m,c,as,K,K)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+184)
Fn13270(m,c,au,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
L= *_i32(a,uint32(l0)+180)
if L!=0{goto n
}
o:aV= *(*int32)(unsafe.Add(a,_consts[89]))
aW= *_i32(a,uint32(l0)+216)
ag= *_i32(a,uint32(aV+aW))
if ag==0{goto p
}
ak=ag
q: *_i32(a,uint32(ak)+4)=c
a1=m.G0
m.G0=a1+32
return c
i:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(j))=w+56
c=w
goto m
k:x=I
goto l
a:return 0
n:aw= *_i32(a,uint32(l0)+176)
k=aw
N=L<<5
r:ax=int32(*_u8(a,uint32(k+8)))
if ax!=0{goto s
}
t:ae=32
af=N-ae
if af!=0{k=k+ae
N=af
goto r
}
goto o
s:b= *_i32(a,uint32(k+24))
d= *_i32(a,uint32(k))
O=int32(*_u8(a,uint32(d)+8))
l= *_i32(a,uint32(d)+24)
if l0==l{goto u
}
if O&255!=11{p=d
goto b
}
aC=int32(*_u8(a,uint32(l)+19))
if aC&1==0{goto d
}
T= *_i32(a,uint32(l)+216)
if T==0{goto d
}
aD= *(*int32)(unsafe.Add(a,_consts[89]))
U= *_i32(a,uint32(aD+T))
if U!=0{goto v
}
w:aE=Fn11541(m,l)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
s=aE
e:al= *_i64(a,uint32(b)+8)
if al==0{goto x
}
G=al
y:A= *_i32(a,uint32(s)+16)
aG= *_i32(a,uint32(s)+12)
W= *_i32(a,uint32(A+(aG|base.I32_wrap_i64(G))<<2))
if W== -1{goto z
}
B=W+A
X= *_i32(a,uint32(B)+24)
if X==b{D=B
goto f
}
t=B
u=X
A:a9= *_i64(a,uint32(t)+16)
if a9!=G{goto c
}
if u==0{goto c
}
Y= *_i32(a,uint32(u)+16)
aH= *_i32(a,uint32(b)+16)
if Y!=aH{goto c
}
aI=Fn37983(m,u+20,b+20,Y)
a=m.M
if aI==0{D=t
goto f
}
c:Z= *_i32(a,uint32(t)+12)
if Z== -1{goto B
}
C=Z+A
aa= *_i32(a,uint32(C)+24)
if aa!=b{t=C
u=aa
goto A
}
D=C
f:v=D
g:if v==0{goto C
}
aJ= *_i32(a,uint32(v))
p=aJ
b:ab= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=ab+1
ac=ab<<5
aK= *_i32(a,uint32(c)+16)
q=ac+aK
*_i32(a,uint32(q)+8)=13
*_i32(a,uint32(q))=p
aL=int32(*_u8(a,uint32(b)+4))
if aL&64!=0{goto D
}
aM= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=aM& -17
aN=int32(*_u8(a,uint32(b)+4))
if aN&64==0{goto E
}
F:ba= *_i64(a,uint32(b)+8)
if ba==0{aP= *_i32(a,uint32(b)+16)
bb=Fn13773(m,b+20,aP)
a=m.M
*_i64(a,uint32(b)+8)=bb
}
D: *_i32(a,uint32(q)+24)=b
am= *_i64(a,uint32(b)+8)
*_i64(a,uint32(q)+16)=am
aQ= *_i32(a,uint32(c)+12)
ad=(aQ|base.I32_wrap_i64(am))<<2
aR= *_i32(a,uint32(c)+16)
aS= *_i32(a,uint32(ad+aR))
*_i32(a,uint32(q)+12)=aS
aT= *_i32(a,uint32(c)+16)
*_i32(a,uint32(aT+ad))=ac
aU= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=aU+1
goto t
u:if O&255==11{goto h
}
ay=int32(*_u8(a,uint32(d)+13))
if ay&8!=0{goto h
}
o=d
G:aA=int32(*_u8(a,uint32(o)+9))
if aA==0{goto H
}
S= *_i32(a,uint32(o))
aB= *_i32(a,uint32(S))
*_i32(a,uint32(S))=aB+1
p=o
goto b
h:n= *(*int32)(unsafe.Add(a,_consts[88]))
P= *_i32(a,uint32(n)+4)
y= *_i32(a,uint32(n))
if 40<=uint32(P-y){goto I
}
Q=56
R=P-n
if uint32(R)<=uint32(Q){goto J
}
z=R
K:f=Fn11462(m,z)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(f)+8)=n
*(*int32)(unsafe.Add(a,_consts[88]))=f
*_i32(a,uint32(f)+4)=f+z
*_i32(a,uint32(f))=f+56
g=f+16
L:a2= *_i64(a,uint32(d)+32)
*_i64(a,uint32(g)+32)=a2
a3= *_i64(a,uint32(d)+24)
*_i64(a,uint32(g)+24)=a3
a4= *_i64(a,uint32(d)+16)
*_i64(a,uint32(g)+16)=a4
a5= *_i64(a,uint32(d)+8)
*_i64(a,uint32(g)+8)=a5
a6= *_i64(a,uint32(d))
*_i64(a,uint32(g))=a6
o=g
goto G
I: *_i32(a,uint32(n))=y+40
g=y
goto L
J:z=Q
goto K
H:p=o
goto b
d:s=l+160
goto e
v:V= *_i32(a,uint32(U)+4)
if V!=0{s=V
goto e
}
goto w
x:a7=Fn13772(m,b)
a=m.M
a8= *_i64(a,uint32(b)+8)
G=a8
goto y
z:v=0
goto g
B:v=0
goto g
C:p=0
goto b
E:aO= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aO+1
goto F
p:r= *(*int32)(unsafe.Add(a,_consts[88]))
ah= *_i32(a,uint32(r)+4)
E= *_i32(a,uint32(r))
if 16<=uint32(ah-E){goto M
}
ai=32
aj=ah-r
if uint32(aj)<=uint32(ai){goto N
}
F=aj
O:h=Fn11462(m,F)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(h)+8)=r
*(*int32)(unsafe.Add(a,_consts[88]))=h
*_i32(a,uint32(h)+4)=h+F
*_i32(a,uint32(h))=h+32
i=h+16
P:an=0
*_i64(a,uint32(i)+8)=an
*_i64(a,uint32(i))=an
aY= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(i)+8)=aY
aZ= *(*int32)(unsafe.Add(a,_consts[89]))
a0= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(aZ+a0))=i
ak=i
goto q
M: *_i32(a,uint32(r))=E+16
i=E
goto P
N:F=ai
goto O
}
func Fn11686(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aB,i,d,b,G,H,j,aC,k,aD,aE,I,aF,J,K,L int32
var aG,N,l,aH,n,aI,aJ,O,aK,P,Q,R,aL,S,o,aM int32
var p,aN,aO,T,aP,U,V,W,aQ,X,q,aR,r,aS,aT,Y int32
var aU,Z,aa,ab,aV,ac,s,aW,t,aX,aY,ad,aZ,ae,af,ag int32
var a0,ah,u,a1,v,a2,a3,ai,a4,e,aj,ak,a5,al,f,a6 int32
var a7,a8,a9,am,an,ba,ao,bb,g,bc,bd,be,bf,ap,w,x int32
var bg,y,bh,z,bi,bj,bk,h,aq,bl,ar,A,bm,as,at,B int32
var bn,C,bo,bp,bq,D,au,av,E,br,F,bs,bt,aw,bu,ax int32
var ay,az,bv,c,bw,aA,bx int32
_,_,_,_,_,_,_,_,_,_,_=aD,aI,aN,aS,aX,a2,a7,bd,bi,bo,bs
aB= *_i32(a,uint32(l2)+16)
if aB!=0{goto d
}
e:return
d:i=0
f:d=int32(*_u8(a,uint32(i+(l2+20))))
if uint32(d)<=31{goto g
}
w=d&255
if w==l1&255{goto c
}
if w==92{goto c
}
if w!=36{goto h
}
c:x= *_i32(a,uint32(l0))
if x==0{goto i
}
bg= *_i32(a,uint32(x)+16)
y=bg+1
bh= *_i32(a,uint32(l0)+4)
if uint32(y)<uint32(bh){h=y
aq=x
goto j
}
z=y
k:bi=Fn13743(m,l0,z,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(l0))
h=z
aq=bk
j:bl=92
*_u8(a,uint32(h+aq+19))=uint8(bl)
ar= *_i32(a,uint32(l0))
*_i32(a,uint32(ar)+16)=h
as=h
at=ar
l:B=as+1
bn= *_i32(a,uint32(l0)+4)
if uint32(B)<uint32(bn){D=B
au=at
goto m
}
C=B
n:bo=Fn13743(m,l0,C,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq= *_i32(a,uint32(l0))
D=C
au=bq
m: *_u8(a,uint32(D+au+19))=uint8(d)
c=D
b:bw= *_i32(a,uint32(l0))
*_i32(a,uint32(bw)+16)=c
aA=i+1
bx= *_i32(a,uint32(l2)+16)
if uint32(aA)<uint32(bx){i=aA
goto f
}
goto e
o:if b==0{goto p
}
av= *_i32(a,uint32(b)+16)
E=av+2
br= *_i32(a,uint32(l0)+4)
if uint32(E)<uint32(br){ax=E
ay=b
az=av
goto q
}
F=E
r:bs=Fn13743(m,l0,F,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aw= *_i32(a,uint32(l0))
bu= *_i32(a,uint32(aw)+16)
ax=F
ay=aw
az=bu
q:bv=25948
*_u16(a,uint32(ay+az)+20)=uint16(bv)
c=ax
goto b
g:b= *_i32(a,uint32(l0))
G=d&255
switch G-9{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
case 4:goto w
default:}
if G==27{goto o
}
if b==0{goto x
}
ah= *_i32(a,uint32(b)+16)
u=ah+2
a1= *_i32(a,uint32(l0)+4)
if uint32(u)<uint32(a1){e=u
aj=b
ak=ah
goto y
}
v=u
z:a2=Fn13743(m,l0,v,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
ai= *_i32(a,uint32(l0))
a4= *_i32(a,uint32(ai)+16)
e=v
aj=ai
ak=a4
y:a5=12380
*_u16(a,uint32(aj+ak)+20)=uint16(a5)
al= *_i32(a,uint32(l0))
*_i32(a,uint32(al)+16)=e
f=e+1
a6= *_i32(a,uint32(l0)+4)
if uint32(a6)<=uint32(f){goto A
}
am=al
B:an=48
ba=int32(uint32(d&120)>>3)|an
*_u8(a,uint32(f+am+19))=uint8(ba)
ao= *_i32(a,uint32(l0))
*_i32(a,uint32(ao)+16)=f
bb=d&7|an
g=e+2
bc= *_i32(a,uint32(l0)+4)
if uint32(bc)<=uint32(g){goto C
}
ap=ao
D: *_u8(a,uint32(g+ap+19))=uint8(bb)
c=g
goto b
u:if b==0{goto E
}
ac= *_i32(a,uint32(b)+16)
s=ac+2
aW= *_i32(a,uint32(l0)+4)
if uint32(s)<uint32(aW){ae=s
af=b
ag=ac
goto F
}
t=s
G:aX=Fn13743(m,l0,t,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ad= *_i32(a,uint32(l0))
aZ= *_i32(a,uint32(ad)+16)
ae=t
af=ad
ag=aZ
F:a0=30300
*_u16(a,uint32(af+ag)+20)=uint16(a0)
c=ae
goto b
v:if b==0{goto H
}
X= *_i32(a,uint32(b)+16)
q=X+2
aR= *_i32(a,uint32(l0)+4)
if uint32(q)<uint32(aR){Z=q
aa=b
ab=X
goto I
}
r=q
J:aS=Fn13743(m,l0,r,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Y= *_i32(a,uint32(l0))
aU= *_i32(a,uint32(Y)+16)
Z=r
aa=Y
ab=aU
I:aV=26204
*_u16(a,uint32(aa+ab)+20)=uint16(aV)
c=Z
goto b
s:if b==0{goto K
}
S= *_i32(a,uint32(b)+16)
o=S+2
aM= *_i32(a,uint32(l0)+4)
if uint32(o)<uint32(aM){U=o
V=b
W=S
goto L
}
p=o
M:aN=Fn13743(m,l0,p,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
T= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(T)+16)
U=p
V=T
W=aP
L:aQ=29788
*_u16(a,uint32(V+W)+20)=uint16(aQ)
c=U
goto b
w:if b==0{goto N
}
N= *_i32(a,uint32(b)+16)
l=N+2
aH= *_i32(a,uint32(l0)+4)
if uint32(l)<uint32(aH){P=l
Q=b
R=N
goto O
}
n=l
P:aI=Fn13743(m,l0,n,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
O= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(O)+16)
P=n
Q=O
R=aK
O:aL=29276
*_u16(a,uint32(Q+R)+20)=uint16(aL)
c=P
goto b
t:if b==0{goto Q
}
H= *_i32(a,uint32(b)+16)
j=H+2
aC= *_i32(a,uint32(l0)+4)
if uint32(j)<uint32(aC){J=j
K=b
L=H
goto R
}
k=j
S:aD=Fn13743(m,l0,k,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
I= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(I)+16)
J=k
K=I
L=aF
R:aG=28252
*_u16(a,uint32(K+L)+20)=uint16(aG)
c=J
goto b
Q:k=2
goto S
a:return
N:n=2
goto P
K:p=2
goto M
H:r=2
goto J
E:t=2
goto G
x:v=2
goto z
A:a7=Fn13743(m,l0,f,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(l0))
am=a9
goto B
C:bd=Fn13743(m,l0,g,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0))
ap=bf
goto D
h:A= *_i32(a,uint32(l0))
if A==0{goto T
}
bm= *_i32(a,uint32(A)+16)
as=bm
at=A
goto l
i:z=1
goto k
T:C=1
goto n
p:F=2
goto r
}
func Fn11792(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,K,L,b,q,r,N,s,O,t,u,k,P,Q,v,d int32
var g,R,S,w,x,l,y,T,U,V,n,z,W,X,Y,c int32
var Z,aa,h,ab,ac,ad,ae,af,ag,ah,ai,A,aj,B,ak,al int32
var am,an,ao,ap,aq,e,ar,as,at,au,av,i,aw,C,ax,ay int32
var az,j,D,aA,aB,o,p,E,aC,aD,aE,F,G,H,I,aF int32
var f,aG,aH int64
_,_=W,ak
J=m.G0
K=m.G4
if J-K<65536{goto i
}
L=m.G0
b=L-112
m.G0=b
q= *_i32(a,uint32(l0)+28)
if q==0{goto j
}
O=int32(*_u8(a,uint32(l0)+56))
if O!=8{goto k
}
t=q-1
*_i32(a,uint32(b)+84)=t
if t!=0{goto l
}
u=0
m: *_i32(a,uint32(b)+76)=u
k= *_i32(a,uint32(l0)+48)
P=int32(*_u8(a,uint32(l0)+27))
if P&8!=0{goto n
}
v=0
o: *_i32(a,uint32(b)+92)=v
d= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(k)+16)
R=Fn11793(m,d,k,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto b
}
*_i32(a,uint32(b)+40)=k
*_i32(a,uint32(b)+36)=g
w=0
*_i32(a,uint32(b)+88)=w
*_i32(a,uint32(b)+64)=776
*_i32(a,uint32(b)+104)=w
*_i32(a,uint32(b)+56)=d
x=48
*_i32(a,uint32(b)+48)=x
l=d+x
y= *_i32(a,uint32(d)+52)
*_i32(a,uint32(b)+72)=b+96
if y&16777216!=0{goto p
}
c=Fn11448(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=0
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=73014444033
*_i64(a,uint32(c)+204)=f
aa= *_i32(a,uint32(d)+12)
*_i32(a,uint32(c)+12)=aa&805306368
h=c+48
ab=int32(*_u8(a,uint32(d)+48))
if ab!=1{goto q
}
base.MemoryCopy(m,h,l,int32(92))
r: *_i32(a,uint32(c)+60)=g
ac=int32(*_u8(a,uint32(l)))
if ac==1{goto s
}
t: *_i32(a,uint32(b)+28)=h
ae=int32(*_u8(a,uint32(h)))
if ae==1{goto d
}
af= *_i32(a,uint32(d)+60)
if g==af{goto u
}
v:ah= *_i32(a,uint32(c)+52)
*_i32(a,uint32(c)+52)=ah|67108864
ai= *_i32(a,uint32(c)+104)
A=Fn11462(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+84)=A
B= *_i32(a,uint32(c)+104)
if B==0{goto d
}
base.MemoryFill(m,A,int32(0),B)
d:ak=Fn12021(m,b+48,b+28)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*_u8(a,uint32(h)))
if am==1{goto e
}
an= *_i32(a,uint32(b)+28)
ao=int32(*_u8(a,uint32(an)+7))
if ao&4==0{goto e
}
ap= *_i32(a,uint32(c)+84)
Fn11415(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e:e= *(*int32)(unsafe.Add(a,_consts[90]))
ar= *_i32(a,uint32(e))
if ar!=0{goto w
}
au= *_i32(a,uint32(c&-2097152))
if e==au{goto x
}
Fn11412(m,9034478)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
b:m.G0=b+112
return
f:Fn11503(m,F,G,0,H,I)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
j:r=1
Fn11502(m,r,-1)
a=m.M
N=m.ExcPending
if N==0{s=0
F=r
G=s
H=s
I=0
goto f
}
a:return
k:F=9
G=1
H=18
I=l0+48
goto f
l:u=l0- -64
goto m
n:Q= *_i32(a,uint32(l0)+44)
v=Q
goto o
g:az=int32(*_u8(a,uint32(b)+104))
switch az{case 0:goto b
default:case 10:goto y
}
c:aE= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l1)+8)=aE
aH= *_i64(a,uint32(b)+96)
*_i64(a,uint32(l1))=aH
goto b
p:T= *_i32(a,uint32(d)+208)
U= *_i32(a,uint32(d)+12)
Fn11794(m,b+8,l,g,T,k,int32(uint32(y&8388608)>>23),U&805306368)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n= *_i32(a,uint32(b)+8)
z=48
*_i32(a,uint32(b)+28)=n+z
W=Fn12021(m,b+z,b+28)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(n))
*_i32(a,uint32(n))=Y-1
goto g
q:base.MemoryCopy(m,h,l,int32(156))
goto r
s:ad= *_i32(a,uint32(d)+212)
*_i32(a,uint32(c)+104)=ad
goto t
u:ag=int32(*_u8(a,uint32(d)+55))
if ag&4==0{goto d
}
goto v
h:goto g
w:as= *_i32(a,uint32(e)+220)
m.T0[as].(func(*base.Module,int32))(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto h
z:Fn11412(m,9530259)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:av= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=av-224
i= *_i32(a,uint32(e)+76)
if c==i{goto z
}
*_i32(a,uint32(c))=i
aw= *_i32(a,uint32(e)+16)
C=8
*_i32(a,uint32(c)+220)=aw^(c+220^(int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(C)%32))^base.I32_rotr(i,C)))
*_i32(a,uint32(e)+76)=c
goto h
y:j= *_i32(a,uint32(b)+96)
D= *_i32(a,uint32(j))
if D==1{goto A
}
*_i32(a,uint32(j))=D-1
o= *_i32(a,uint32(b)+96)
p= *_i32(a,uint32(o)+8)
E= *_i32(a,uint32(o)+16)
*_i32(a,uint32(b)+104)=E
aC= *_i32(a,uint32(o)+12)
*_i32(a,uint32(b)+100)=aC
*_i32(a,uint32(b)+96)=p
if E&65280==0{goto c
}
aD= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aD+1
goto c
A:aG= *_i64(a,uint32(j)+8)
aA= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+104)=aA
*_i64(a,uint32(b)+96)=aG
Fn11458(m,j)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
goto c
}
func Fn11896(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var A,b,f,g,n,o,B,C,p,D,E,F,G,H,I,J int32
var K,L,N,c,O,h,i,u,P,Q,v,R,S,T,U,V int32
var l,W,q,r,w,X,Y,s,Z,x,t,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,d,ak,j,k,y,al,am,z,an,ao,ap int32
var aq,ar,e,as,at int32
A=m.G0
b=A-48
m.G0=b
f= *_i32(a,uint32(l1)+12)
g= *_i32(a,uint32(l1)+8)
n=int32(*_u16(a,uint32(g)))
if uint32(n-512)<4{goto g
}
if uint32(n-768)<3{goto g
}
if n!=256{goto c
}
o= *_i32(a,uint32(g)+8)
B=int32(*_u16(a,uint32(o)))
if B!=64{goto c
}
C=int32(*_u8(a,uint32(o)+16))
if C!=6{goto c
}
p= *_i32(a,uint32(o)+8)
D= *_i32(a,uint32(p)+16)
if D!=7{goto c
}
E= *_i32(a,uint32(p)+20)
F= *_i32(a,uint32(p+23))
if E^1112493127|(F^1397506370)!=0{goto c
}
if f==0{goto m
}
G= *(*int32)(unsafe.Add(a,_consts[91]))
if uint32(b)<=uint32(G){goto h
}
H= *(*int32)(unsafe.Add(a,_consts[92]))
Fn11891(m,b,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn11892(m,H,b,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(b)))
if K!=1{goto i
}
L=int32(*_u8(a,uint32(b)+16))
if L==6{goto i
}
Fn13646(m,b+8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i:c=Fn11908(m,l0,80,b,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+16)=2
h=int32(*_u8(a,uint32(c)+24))
if h==173{goto n
}
i=3
o:switch l2-1{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
default:}
u=2
*_u8(a,uint32(l0))=uint8(u)
*_u8(a,uint32(c)+27)=uint8(u)
e=c
b:m.G0=b+48
return e
u:Fn13872(m,64,8449537,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:Fn11863(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:if l2==3{goto f
}
if l2&3==0{goto f
}
s=int32(*_u16(a,uint32(g)))
if uint32(s-768)<3{goto j
}
if s==550{goto j
}
if s!=516{goto f
}
j:Z=int32(*_u8(a,uint32(b)+24))
if Z!=4{goto u
}
x=0
t=Fn11847(m,x,156,b+24,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=4
*_u8(a,uint32(t)+27)=uint8(ab)
ac= *_i32(a,uint32(t)+4)
*_i32(a,uint32(t)+12)=ac
f:if f==0{goto v
}
ag= *(*int32)(unsafe.Add(a,_consts[91]))
if uint32(b)<=uint32(ag){goto h
}
ah= *(*int32)(unsafe.Add(a,_consts[92]))
Fn11891(m,b,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn11892(m,ah,b,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
w:d=Fn11908(m,l0,81,b+24,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
j=int32(*_u8(a,uint32(d)+24))
if j==173{goto x
}
k=3
y:switch l2-1{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
default:}
y=2
*_u8(a,uint32(l0))=uint8(y)
*_u8(a,uint32(d)+27)=uint8(y)
e:if l3!=0{goto E
}
F:aq=int32(*_u8(a,uint32(b)))
if aq!=1{e=d
goto b
}
Fn11910(m,d,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e=d
goto b
k:Y= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=Y|2
goto d
l:if q!=174{goto d
}
goto k
m:Fn13872(m,64,9214338,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:l=Fn11906(m,b+24,g,l2,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if l==0{goto d
}
q=int32(*_u8(a,uint32(l)+24))
if l2==1{goto G
}
w=q-84
if 12<uint32(w){goto d
}
if int32(1)<<(uint(w)%32)&4617==0{goto d
}
H: *_i32(a,uint32(l)+16)=2
goto d
g:U=int32(*_u16(a,uint32(g)+2))
V=U|32768
*_u16(a,uint32(g)+2)=uint16(V)
goto c
a:return 0
n:i=1
goto o
t:T=i*5+h
*_u8(a,uint32(c)+24)=uint8(T)
e=c
goto b
s:S=i<<2+h
*_u8(a,uint32(c)+24)=uint8(S)
e=c
goto b
r:v=2
*_u8(a,uint32(l0))=uint8(v)
*_u8(a,uint32(c)+27)=uint8(v)
R=i*3+h
*_u8(a,uint32(c)+24)=uint8(R)
e=c
goto b
q:Q=i<<1+h
*_u8(a,uint32(c)+24)=uint8(Q)
e=c
goto b
p:P=i+h
*_u8(a,uint32(c)+24)=uint8(P)
e=c
goto b
G:r=q-84
if 12<uint32(r){goto l
}
if int32(1)<<(uint(r)%32)&4617!=0{goto H
}
if r!=1{goto l
}
goto k
v:switch l2{case 0,3:goto I
default:case 5:goto J
}
af=0
*_u8(a,uint32(b))=uint8(af)
goto w
J:Fn13872(m,64,8842907,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
I:Fn13872(m,64,8859304,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
x:k=1
goto y
D:ap=k*5+j
*_u8(a,uint32(d)+24)=uint8(ap)
goto e
C:ao=k<<2+j
*_u8(a,uint32(d)+24)=uint8(ao)
goto e
B:z=2
*_u8(a,uint32(l0))=uint8(z)
*_u8(a,uint32(d)+27)=uint8(z)
an=k*3+j
*_u8(a,uint32(d)+24)=uint8(an)
goto e
A:am=k<<1+j
*_u8(a,uint32(d)+24)=uint8(am)
goto e
z:al=k+j
*_u8(a,uint32(d)+24)=uint8(al)
goto e
E: *_i32(a,uint32(d)+16)=1
goto F
}
func Fn12295(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,e,W,j,l,z,A,B,b,n,X,Y,Z,aa,p,ab int32
var C,ac,D,ad,ae,f,af,E,F,ag,G,ah,ai,aj,q,ak int32
var H,al,I,am,an,ao,J,ap,K,aq,ar,as,at,r,au,L int32
var av,N,aw,ax,ay,az,g,aA,aB,aC,aD,aE,O,aF,aG,c int32
var h,aH,P,aI,aJ,aK,aL,s,aM,d,aN,aO,t,aP,aQ,u int32
var aR,aS,aT,aU,aV,Q,aW,v,aX,k,aY,o,aZ,w,a0,a1 int32
var x,R,a2,i,a3,S,a4,a5,a6,a7,y,a8,T,a9,U,ba int32
var bb,bc,bd,be int32
var bf int64
V=m.G0
e=V-16
m.G0=e
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(e)+12)=0
W= *_i32(a,uint32(l1)+4)
j=l0+W
l=int32(*_u8(a,uint32(j)+8))
if l==7{goto l
}
if l==10{goto m
}
b=j
n=l
n:if n!=8{goto o
}
f= *_i32(a,uint32(b))
af= *_i32(a,uint32(f))
E=1
*_i32(a,uint32(f))=af+E
F= *_i32(a,uint32(l1)+8)
ag= *_i32(a,uint32(F)+12)
if ag==E{goto p
}
G=0
q:ah= *_i32(a,uint32(l1)+32)
Fn12278(m,f,F+G,l0+ah,l1,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l1)+32)
q=l0+aj
ak=int32(*_u8(a,uint32(q)+9))
if ak==0{goto f
}
H= *_i32(a,uint32(q))
al= *_i32(a,uint32(H))
I=al-1
*_i32(a,uint32(H))=I
if I!=0{goto f
}
am= *_i32(a,uint32(q))
Fn13802(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f:ao= *_i32(a,uint32(f))
J=ao-1
*_i32(a,uint32(f))=J
if J!=0{goto b
}
Fn13596(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b:be= *_i32(a,uint32(l0))
m.G0=e+16
return be+56
d:a7= *_i32(a,uint32(l1)+32)
y=l0+a7
a8=int32(*_u8(a,uint32(y)+9))
if a8==0{goto g
}
T= *_i32(a,uint32(y))
a9= *_i32(a,uint32(T))
U=a9-1
*_i32(a,uint32(T))=U
if U!=0{goto g
}
ba= *_i32(a,uint32(y))
Fn13802(m,ba)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
g:bc=int32(*_u8(a,uint32(l1)+27))
if bc==0{goto b
}
bd= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bd)+8)=1
goto b
c:h= *_i32(a,uint32(c))
aH= *_i32(a,uint32(h))
if uint32(aH)<2{goto r
}
P=Fn13279(m,h)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=P
aJ=int32(*_u8(a,uint32(h)+4))
if aJ&64!=0{s=P
goto h
}
aK= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aK-1
aL= *_i32(a,uint32(c))
s=aL
h:aM= *_i32(a,uint32(l1)+8)
d=Fn12280(m,s,aM,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if d==0{goto d
}
aO= *_i32(a,uint32(l1)+32)
t=l0+aO
aP=int32(*_u8(a,uint32(d)+9))
if aP==0{k=d
goto i
}
aQ=int32(*_u8(a,uint32(d)+8))
if aQ==10{goto s
}
v=d
t:aX= *_i32(a,uint32(v))
*_i32(a,uint32(e)+12)=aX
k=v
i:bf= *_i64(a,uint32(t))
aY= *_i32(a,uint32(t)+8)
*_i32(a,uint32(k)+8)=aY
*_i64(a,uint32(k))=bf
o=k
u:aZ=int32(*_u8(a,uint32(l1)+27))
if aZ==0{goto j
}
w= *_i32(a,uint32(o))
a0= *_i32(a,uint32(o)+4)
a1= *_i32(a,uint32(l1)+12)
x=l0+a1
R= *_i32(a,uint32(o)+8)
*_i32(a,uint32(x)+8)=R
*_i32(a,uint32(x)+4)=a0
*_i32(a,uint32(x))=w
if R&65280==0{goto j
}
a2= *_i32(a,uint32(w))
*_i32(a,uint32(w))=a2+1
j:i= *_i32(a,uint32(e)+12)
if i==0{goto b
}
a3= *_i32(a,uint32(i))
S=a3-1
*_i32(a,uint32(i))=S
if S==0{goto v
}
a5= *_i32(a,uint32(i)+4)
if a5&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
l:c=j
goto c
m:z= *_i32(a,uint32(j))
A=z+8
B=int32(*_u8(a,uint32(z)+16))
if B==7{c=A
goto c
}
b=A
n=B
goto n
w:if uint32(n)<=2{goto x
}
Fn12279(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto d
o:if n!=6{goto w
}
X= *_i32(a,uint32(l1)+8)
Y= *_i32(a,uint32(l1)+32)
Fn12277(m,b,X,l0+Y,l1,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l1)+32)
p=l0+aa
ab=int32(*_u8(a,uint32(p)+9))
if ab==0{goto b
}
C= *_i32(a,uint32(p))
ac= *_i32(a,uint32(C))
D=ac-1
*_i32(a,uint32(C))=D
if D!=0{goto b
}
ad= *_i32(a,uint32(p))
Fn13802(m,ad)
a=m.M
ae=m.ExcPending
if ae==0{goto b
}
a:return 0
p:G=16
goto q
x:if l!=10{goto e
}
K= *_i32(a,uint32(j))
aq= *_i32(a,uint32(K)+24)
if aq==0{goto e
}
ar=Fn12087(m,K)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto e
}
at= *_i32(a,uint32(l1)+32)
r=l0+at
au=int32(*_u8(a,uint32(r)+9))
if au==0{goto k
}
L= *_i32(a,uint32(r))
av= *_i32(a,uint32(L))
N=av-1
*_i32(a,uint32(L))=N
if N!=0{goto k
}
aw= *_i32(a,uint32(r))
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
k:ay=int32(*_u8(a,uint32(l1)+27))
if ay&6==0{goto b
}
az= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+az)+8)=0
goto b
e:g=Fn13254(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b))=g
aB=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aB!=2{c=b
goto c
}
aC= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aC+1
Fn13870(m,8192,9041323,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(g))
O=aE-1
*_i32(a,uint32(g))=O
if O!=0{c=b
goto c
}
Fn13315(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto d
r:s=h
goto h
s:u= *_i32(a,uint32(d))
aR= *_i32(a,uint32(u)+24)
if aR!=0{goto y
}
Q=u+8
aW=int32(*_u8(a,uint32(u)+17))
if aW==0{k=Q
goto i
}
v=Q
goto t
y:aS= *_i32(a,uint32(l0)+12)
aT= *_i32(a,uint32(aS)+4)
aU=Fn12092(m,d,t,2,int32(uint32(aT)>>31),e+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
o=aU
goto u
v:Fn13802(m,i)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
goto b
}
func Fn12523(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var af,d,ag,n,t,ah,F,ai,e,G,H,aj,o,ak,al,am int32
var u,an,I,ao,J,ap,aq,i,ar,K,as,at,v,au,L,av int32
var b,aw,f,N,h,w,r,ax,x,y,p,O,z,P,Q,R int32
var A,ay,S,T,U,az,k,aA,aB,q,B,aC,aD,aE,aF,aG int32
var V,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,l,aT,aU int32
var aV,aW,aX,aY,W,aZ,X,a0,a1,a2,a3,a4,a5,a6,Y int32
var a7,a8,Z,C,aa,D,s,a9,ba,j,ab,bb,g,ac int64
var c,ad,E,ae float64
_,_=aV,a4
af=m.G0
d=af-48
m.G0=d
*_i32(a,uint32(l0))=l1
ag= *_i32(a,uint32(l1)+4)
n=l0+ag
t=int32(*_u8(a,uint32(n)+8))
ah=int32(*_u8(a,uint32(l1)+16))
if ah&1!=0{goto i
}
if t&255!=10{b=n
goto c
}
i= *_i32(a,uint32(n))
ar= *_i32(a,uint32(i))
K=ar-1
*_i32(a,uint32(i))=K
if K==0{goto j
}
v=i+8
au=int32(*_u8(a,uint32(i)+17))
if au==0{b=v
goto c
}
L= *_i32(a,uint32(v))
av= *_i32(a,uint32(L))
*_i32(a,uint32(L))=av+1
b=v
c:aw= *_i32(a,uint32(l1)+8)
f=l0+aw
k:N=int32(*_u8(a,uint32(f)+8))
if N!=6{goto l
}
h= *_i32(a,uint32(f))
w=int32(*_i8(a,uint32(h)+20))
if 57<w{l=h
goto d
}
r= *_i32(a,uint32(h)+16)
if w<=47{goto m
}
n:x=h+20
y=d+24
p=0
O=int32(*_u8(a,uint32(x)))
z=base.B2i32(O==45)
P=x+z
Z=int64(*_i8(a,uint32(P)))
if base.B2i32(1<uint32(r))&base.B2i32(Z==48)!=0{k=p
goto e
}
if 19<r-z{k=p
goto e
}
C=Z-48
*_i64(a,uint32(y))=C
if O==45{goto o
}
Q=1
p:if r!=Q{goto q
}
s=C
r:az=int32(*_u8(a,uint32(x)))
if az==45{goto s
}
if s<0{k=p
goto e
}
t:k=1
e:if k==0{l=h
goto d
}
a9= *_i64(a,uint32(d)+24)
ac=a9
u:a2= *_i32(a,uint32(l1)+12)
a3= *_i32(a,uint32(l0+a2))
a4=Fn13303(m,a3,ac,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f:a6= *_i32(a,uint32(l0))
Y=a6+28
v:m.G0=d+48
return Y
i:if t&255==12{goto w
}
e=n
G=t
x:if G&255==10{goto y
}
o=Fn11437(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i64(a,uint32(o))=111669149698
a7= *_i64(a,uint32(e))
al= *_i32(a,uint32(e)+8)
*_i32(a,uint32(o)+24)=0
*_i32(a,uint32(o)+16)=al
*_i64(a,uint32(o)+8)=a7
*_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=o
z:am= *_i32(a,uint32(l1)+4)
u=l0+am
an=int32(*_u8(a,uint32(u)+9))
if an==0{b=e
goto c
}
I= *_i32(a,uint32(u))
ao= *_i32(a,uint32(I))
J=ao-1
*_i32(a,uint32(I))=J
if J!=0{b=e
goto c
}
ap= *_i32(a,uint32(u))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b=e
goto c
w:F= *_i32(a,uint32(n))
ai=int32(*_u8(a,uint32(F)+8))
e=F
G=ai
goto x
y:H= *_i32(a,uint32(e))
aj= *_i32(a,uint32(H))
*_i32(a,uint32(H))=aj+1
goto z
a:return 0
j:a8= *_i64(a,uint32(i)+8)
as= *_i32(a,uint32(i)+16)
*_i32(a,uint32(d)+40)=as
*_i64(a,uint32(d)+32)=a8
Fn11458(m,i)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b=d+32
goto c
b: *_i64(a,uint32(d)+24)=g
ac=g
goto u
A:Fn12533(m,f)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(b)+9))
if aY==0{goto f
}
W= *_i32(a,uint32(b))
aZ= *_i32(a,uint32(W))
X=aZ-1
*_i32(a,uint32(W))=X
if X!=0{goto f
}
a0= *_i32(a,uint32(b))
Fn13802(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto f
d:aT= *_i32(a,uint32(l1)+12)
aU= *_i32(a,uint32(l0+aT))
aV=Fn13286(m,aU,l,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto f
B:Fn12086(m,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS= *(*int32)(unsafe.Add(a,_consts[66]))
l=aS
goto d
C:aO= *_i32(a,uint32(f))
ab= *_i64(a,uint32(aO)+8)
*_i64(a,uint32(d)+8)=ab
*_i64(a,uint32(d))=ab
Fn13870(m,2,9531794,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(f))
bb= *_i64(a,uint32(aQ)+8)
g=bb
goto b
D:g=1
goto b
E:g=0
goto b
F:c= *_f64(a,uint32(f))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto G
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto H
}
j=base.I64_trunc_sat_f64_s(c)
g:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{g=j
goto b
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{g=j
goto b
}
if base.F64_eq(c,base.F64_convert_i64_s(j))!=0{g=j
goto b
}
Fn13652(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
g=j
goto b
I:aB= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+8)
if B&65280!=0{goto J
}
K:Fn13870(m,8192,9081252,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn13803(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=aB
*_i32(a,uint32(b))=q
aF= *(*int32)(unsafe.Add(a,_consts[44]))
if aF!=0{goto L
}
aK= *(*int32)(unsafe.Add(a,_consts[66]))
l=aK
goto d
M:aA= *_i32(a,uint32(f))
f=aA+8
goto k
N:ba= *_i64(a,uint32(f))
g=ba
goto b
l:switch N{case 0:goto B
case 1:goto I
case 2:goto E
case 3:goto D
case 4:goto N
case 5:goto F
default:goto A
case 9:goto C
case 10:goto M
}
m:if w!=45{l=h
goto d
}
ax=int32(*_u8(a,uint32(h)+21))
if uint32((ax-58)&255)<246{l=h
goto d
}
goto n
o:Q=2
goto p
q:R=z^ -1+r
aa=C
A=P+1
O:ay=int32(*_u8(a,uint32(A)))
S=ay-48
if 9<uint32(S&255){k=p
goto e
}
D=aa*10+base.I64_extend_i32_u(S)&255
*_i64(a,uint32(y))=D
T=1
U=R-T
if U!=0{R=U
aa=D
A=A+T
goto O
}
s=D
goto r
s:if s-1<0{k=p
goto e
}
*_i64(a,uint32(y))=0-s
goto t
J:aC= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aC+1
goto K
L:if B&65280==0{goto h
}
aG= *_i32(a,uint32(q))
V=aG-1
*_i32(a,uint32(q))=V
if V!=0{goto h
}
aH= *_i32(a,uint32(b))
Fn13802(m,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
h:aJ= *_i32(a,uint32(l0))
Y=aJ
goto v
G:Fn13653(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
j=0
goto g
H:Fn13653(m,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
ad=float64(1.8446744073709552e+19)
E=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),ad)),c)
if base.F64_lt(E,float64(0))!=0{goto P
}
ae=E
Q:j=base.I64_trunc_sat_f64_u(ae)
goto g
P:ae=base.F64_add(E,ad)
goto Q
}
func Fn14820(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var G,dr,ds,n,dt,H,du,dv,k,I,J,K,L,N,O,P int32
var b,dw,Q,R,g,S,T,U,dx,dy,V,W,dz,h,c,X int32
var Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT int32
var o,dA,dB,dC,l,aU,aV,dD,d,aW,p,aX,aY,aZ,q,a0 int32
var a1,a2,r,a3,a4,a5,s,a6,a7,a8,t,a9,ba,bb,u,bc int32
var bd,be,v,bf,bg,bh,w,bi,bj,bk,x,bl,bm,bn,y,bo int32
var bp,bq,z,br,bs,bt,A,bu,bv,bw,B,bx,by,bz,C,bA int32
var bB,bC,D,bD,bE,bF,E,bG,bH,bI,bJ,dE,i,e,bK,bL int32
var bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch int32
var ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,ct,cu,cv,cw,cx int32
var dF,cy,cz,dG,j,f,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ int32
var cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de,df int32
var dg,dh,di,dj,dk,dl,dm,dn,dH,F,do,dp,dq int32
G= *_i32(a,uint32(l0)+4)
if 2097152001<=uint32(l4-G){goto c
}
d:return
c:dr= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+16)=dr
ds= *_i32(a,uint32(l0)+20)
n=1
*_i32(a,uint32(l0)+20)=ds+n
dt= *_i32(a,uint32(l2)+4)
H=n<<(uint(dt)%32)
du= *_i32(a,uint32(l2)+8)
dv= *_i32(a,uint32(l2)+28)
k=n<<(uint(du-base.B2i32(5<uint32(dv)))%32)
if uint32(k)<uint32(H){goto e
}
I=k
f:J=l3-G
K=J&(k-1)
L=2
if uint32(k)<=uint32(L){goto g
}
N=k
h:if uint32(K)<2{goto i
}
O=0
j:P=I+K+O
*_i32(a,uint32(l0)+4)=l3-P
b=J-P
dw= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=b+dw
Q=2
R= *_i32(a,uint32(l0)+16)
g=b+Q
if uint32(R)<uint32(g){goto k
}
S=R-b
l: *_i32(a,uint32(l0)+16)=S
T= *_i32(a,uint32(l0)+12)
if uint32(T)<uint32(g){goto m
}
U=T-b
n: *_i32(a,uint32(l0)+12)=U
dx= *_i32(a,uint32(l0)+92)
dy= *_i32(a,uint32(l2)+12)
V=int32(1)<<(uint(dy)%32)
W=16
dz=base.I32_div_s(V,W)
if W<=V{goto o
}
p:o= *_i32(a,uint32(l2)+28)
dA= *_i32(a,uint32(l0)+108)
if dA!=0{goto b
}
if o==1{goto a
}
if 2<uint32(o-3){goto b
}
dB= *_i32(a,uint32(l2)+140)
if dB==1{goto a
}
b:dC= *_i32(a,uint32(l2)+8)
l=int32(1)<<(uint(dC)%32)
aU= *_i32(a,uint32(l0)+100)
if o==6{goto q
}
bJ=16
dE=base.I32_div_s(l,bJ)
if bJ<=l{goto r
}
a:cx= *_i32(a,uint32(l0)+32)
if cx!=0{goto s
}
t:dn= *_i32(a,uint32(l1)+12)
dH= *_i32(a,uint32(l1)+16)
if uint32(dH)<uint32(dn){goto u
}
v:F=0
*_i32(a,uint32(l0)+180)=F
*_i32(a,uint32(l0)+24)=F
do= *_i32(a,uint32(l0)+28)
dp=do-b
if uint32(dp)<=uint32(do){goto w
}
dq=F
x: *_i32(a,uint32(l0)+28)=dq
goto d
e:I=H
goto f
g:N=L
goto h
i:O=N
goto j
k:S=Q
goto l
m:U=2
goto n
o:h=b+2
c=dx
X=dz
y:Y= *_i32(a,uint32(c))
if uint32(h)<=uint32(Y){goto z
}
Z=0
A: *_i32(a,uint32(c))=Z
aa=c+4
ab= *_i32(a,uint32(aa))
if uint32(h)<=uint32(ab){goto B
}
ac=0
C: *_i32(a,uint32(aa))=ac
ad=c+8
ae= *_i32(a,uint32(ad))
if uint32(h)<=uint32(ae){goto D
}
af=0
E: *_i32(a,uint32(ad))=af
ag=c+12
ah= *_i32(a,uint32(ag))
if uint32(h)<=uint32(ah){goto F
}
ai=0
G: *_i32(a,uint32(ag))=ai
aj=c+16
ak= *_i32(a,uint32(aj))
if uint32(h)<=uint32(ak){goto H
}
al=0
I: *_i32(a,uint32(aj))=al
am=c+20
an= *_i32(a,uint32(am))
if uint32(h)<=uint32(an){goto J
}
ao=0
K: *_i32(a,uint32(am))=ao
ap=c+24
aq= *_i32(a,uint32(ap))
if uint32(h)<=uint32(aq){goto L
}
ar=0
M: *_i32(a,uint32(ap))=ar
as=c+28
at= *_i32(a,uint32(as))
if uint32(h)<=uint32(at){goto N
}
au=0
O: *_i32(a,uint32(as))=au
av=c+32
aw= *_i32(a,uint32(av))
if uint32(h)<=uint32(aw){goto P
}
ax=0
Q: *_i32(a,uint32(av))=ax
ay=c+36
az= *_i32(a,uint32(ay))
if uint32(h)<=uint32(az){goto R
}
aA=0
S: *_i32(a,uint32(ay))=aA
aB=c+40
aC= *_i32(a,uint32(aB))
if uint32(h)<=uint32(aC){goto T
}
aD=0
U: *_i32(a,uint32(aB))=aD
aE=c+44
aF= *_i32(a,uint32(aE))
if uint32(h)<=uint32(aF){goto V
}
aG=0
W: *_i32(a,uint32(aE))=aG
aH=c+48
aI= *_i32(a,uint32(aH))
if uint32(h)<=uint32(aI){goto X
}
aJ=0
Y: *_i32(a,uint32(aH))=aJ
aK=c+52
aL= *_i32(a,uint32(aK))
if uint32(h)<=uint32(aL){goto Z
}
aM=0
aa: *_i32(a,uint32(aK))=aM
aN=c+56
aO= *_i32(a,uint32(aN))
if uint32(h)<=uint32(aO){goto ab
}
aP=0
ac: *_i32(a,uint32(aN))=aP
aQ=c+60
aR= *_i32(a,uint32(aQ))
if uint32(h)<=uint32(aR){goto ad
}
aS=0
ae: *_i32(a,uint32(aQ))=aS
aT=X-1
if aT!=0{c=c- -64
X=aT
goto y
}
goto p
z:Z=Y-b
goto A
B:ac=ab-b
goto C
D:af=ae-b
goto E
F:ai=ah-b
goto G
H:al=ak-b
goto I
J:ao=an-b
goto K
L:ar=aq-b
goto M
N:au=at-b
goto O
P:ax=aw-b
goto Q
R:aA=az-b
goto S
T:aD=aC-b
goto U
V:aG=aF-b
goto W
X:aJ=aI-b
goto Y
Z:aM=aL-b
goto aa
ab:aP=aO-b
goto ac
ad:aS=aR-b
goto ae
q:aV=16
dD=base.I32_div_s(l,aV)
if l<aV{goto a
}
d=aU
aW=dD
af:p= *_i32(a,uint32(d))
if uint32(g)<=uint32(p){goto ag
}
aX=0
ah:if p==1{goto ai
}
aY=aX
aj: *_i32(a,uint32(d))=aY
aZ=d+4
q= *_i32(a,uint32(aZ))
if uint32(g)<=uint32(q){goto ak
}
a0=0
al:if q==1{goto am
}
a1=a0
an: *_i32(a,uint32(aZ))=a1
a2=d+8
r= *_i32(a,uint32(a2))
if uint32(g)<=uint32(r){goto ao
}
a3=0
ap:if r==1{goto aq
}
a4=a3
ar: *_i32(a,uint32(a2))=a4
a5=d+12
s= *_i32(a,uint32(a5))
if uint32(g)<=uint32(s){goto as
}
a6=0
at:if s==1{goto au
}
a7=a6
av: *_i32(a,uint32(a5))=a7
a8=d+16
t= *_i32(a,uint32(a8))
if uint32(g)<=uint32(t){goto aw
}
a9=0
ax:if t==1{goto ay
}
ba=a9
az: *_i32(a,uint32(a8))=ba
bb=d+20
u= *_i32(a,uint32(bb))
if uint32(g)<=uint32(u){goto aA
}
bc=0
aB:if u==1{goto aC
}
bd=bc
aD: *_i32(a,uint32(bb))=bd
be=d+24
v= *_i32(a,uint32(be))
if uint32(g)<=uint32(v){goto aE
}
bf=0
aF:if v==1{goto aG
}
bg=bf
aH: *_i32(a,uint32(be))=bg
bh=d+28
w= *_i32(a,uint32(bh))
if uint32(g)<=uint32(w){goto aI
}
bi=0
aJ:if w==1{goto aK
}
bj=bi
aL: *_i32(a,uint32(bh))=bj
bk=d+32
x= *_i32(a,uint32(bk))
if uint32(g)<=uint32(x){goto aM
}
bl=0
aN:if x==1{goto aO
}
bm=bl
aP: *_i32(a,uint32(bk))=bm
bn=d+36
y= *_i32(a,uint32(bn))
if uint32(g)<=uint32(y){goto aQ
}
bo=0
aR:if y==1{goto aS
}
bp=bo
aT: *_i32(a,uint32(bn))=bp
bq=d+40
z= *_i32(a,uint32(bq))
if uint32(g)<=uint32(z){goto aU
}
br=0
aV:if z==1{goto aW
}
bs=br
aX: *_i32(a,uint32(bq))=bs
bt=d+44
A= *_i32(a,uint32(bt))
if uint32(g)<=uint32(A){goto aY
}
bu=0
aZ:if A==1{goto a0
}
bv=bu
a1: *_i32(a,uint32(bt))=bv
bw=d+48
B= *_i32(a,uint32(bw))
if uint32(g)<=uint32(B){goto a2
}
bx=0
a3:if B==1{goto a4
}
by=bx
a5: *_i32(a,uint32(bw))=by
bz=d+52
C= *_i32(a,uint32(bz))
if uint32(g)<=uint32(C){goto a6
}
bA=0
a7:if C==1{goto a8
}
bB=bA
a9: *_i32(a,uint32(bz))=bB
bC=d+56
D= *_i32(a,uint32(bC))
if uint32(g)<=uint32(D){goto ba
}
bD=0
bb:if D==1{goto bc
}
bE=bD
bd: *_i32(a,uint32(bC))=bE
bF=d+60
E= *_i32(a,uint32(bF))
if uint32(g)<=uint32(E){goto be
}
bG=0
bf:if E==1{goto bg
}
bH=bG
bh: *_i32(a,uint32(bF))=bH
bI=aW-1
if bI!=0{d=d- -64
aW=bI
goto af
}
goto a
ag:aX=p-b
goto ah
ai:aY=1
goto aj
ak:a0=q-b
goto al
am:a1=1
goto an
ao:a3=r-b
goto ap
aq:a4=1
goto ar
as:a6=s-b
goto at
au:a7=1
goto av
aw:a9=t-b
goto ax
ay:ba=1
goto az
aA:bc=u-b
goto aB
aC:bd=1
goto aD
aE:bf=v-b
goto aF
aG:bg=1
goto aH
aI:bi=w-b
goto aJ
aK:bj=1
goto aL
aM:bl=x-b
goto aN
aO:bm=1
goto aP
aQ:bo=y-b
goto aR
aS:bp=1
goto aT
aU:br=z-b
goto aV
aW:bs=1
goto aX
aY:bu=A-b
goto aZ
a0:bv=1
goto a1
a2:bx=B-b
goto a3
a4:by=1
goto a5
a6:bA=C-b
goto a7
a8:bB=1
goto a9
ba:bD=D-b
goto bb
bc:bE=1
goto bd
be:bG=E-b
goto bf
bg:bH=1
goto bh
r:i=b+2
e=aU
bK=dE
bi:bL= *_i32(a,uint32(e))
if uint32(i)<=uint32(bL){goto bj
}
bM=0
bk: *_i32(a,uint32(e))=bM
bN=e+4
bO= *_i32(a,uint32(bN))
if uint32(i)<=uint32(bO){goto bl
}
bP=0
bm: *_i32(a,uint32(bN))=bP
bQ=e+8
bR= *_i32(a,uint32(bQ))
if uint32(i)<=uint32(bR){goto bn
}
bS=0
bo: *_i32(a,uint32(bQ))=bS
bT=e+12
bU= *_i32(a,uint32(bT))
if uint32(i)<=uint32(bU){goto bp
}
bV=0
bq: *_i32(a,uint32(bT))=bV
bW=e+16
bX= *_i32(a,uint32(bW))
if uint32(i)<=uint32(bX){goto br
}
bY=0
bs: *_i32(a,uint32(bW))=bY
bZ=e+20
b0= *_i32(a,uint32(bZ))
if uint32(i)<=uint32(b0){goto bt
}
b1=0
bu: *_i32(a,uint32(bZ))=b1
b2=e+24
b3= *_i32(a,uint32(b2))
if uint32(i)<=uint32(b3){goto bv
}
b4=0
bw: *_i32(a,uint32(b2))=b4
b5=e+28
b6= *_i32(a,uint32(b5))
if uint32(i)<=uint32(b6){goto bx
}
b7=0
by: *_i32(a,uint32(b5))=b7
b8=e+32
b9= *_i32(a,uint32(b8))
if uint32(i)<=uint32(b9){goto bz
}
ca=0
bA: *_i32(a,uint32(b8))=ca
cb=e+36
cc= *_i32(a,uint32(cb))
if uint32(i)<=uint32(cc){goto bB
}
cd=0
bC: *_i32(a,uint32(cb))=cd
ce=e+40
cf= *_i32(a,uint32(ce))
if uint32(i)<=uint32(cf){goto bD
}
cg=0
bE: *_i32(a,uint32(ce))=cg
ch=e+44
ci= *_i32(a,uint32(ch))
if uint32(i)<=uint32(ci){goto bF
}
cj=0
bG: *_i32(a,uint32(ch))=cj
ck=e+48
cl= *_i32(a,uint32(ck))
if uint32(i)<=uint32(cl){goto bH
}
cm=0
bI: *_i32(a,uint32(ck))=cm
cn=e+52
co= *_i32(a,uint32(cn))
if uint32(i)<=uint32(co){goto bJ
}
cp=0
bK: *_i32(a,uint32(cn))=cp
cq=e+56
cr= *_i32(a,uint32(cq))
if uint32(i)<=uint32(cr){goto bL
}
cs=0
bM: *_i32(a,uint32(cq))=cs
ct=e+60
cu= *_i32(a,uint32(ct))
if uint32(i)<=uint32(cu){goto bN
}
cv=0
bO: *_i32(a,uint32(ct))=cv
cw=bK-1
if cw!=0{e=e- -64
bK=cw
goto bi
}
goto a
bj:bM=bL-b
goto bk
bl:bP=bO-b
goto bm
bn:bS=bR-b
goto bo
bp:bV=bU-b
goto bq
br:bY=bX-b
goto bs
bt:b1=b0-b
goto bu
bv:b4=b3-b
goto bw
bx:b7=b6-b
goto by
bz:ca=b9-b
goto bA
bB:cd=cc-b
goto bC
bD:cg=cf-b
goto bE
bF:cj=ci-b
goto bG
bH:cm=cl-b
goto bI
bJ:cp=co-b
goto bK
bL:cs=cr-b
goto bM
bN:cv=cu-b
goto bO
s:dF= *_i32(a,uint32(l0)+96)
cy=int32(1)<<(uint(cx)%32)
cz=16
dG=base.I32_div_s(cy,cz)
if cz<=cy{goto bP
}
bQ:goto t
bP:j=b+2
f=dF
cA=dG
bR:cB= *_i32(a,uint32(f))
if uint32(j)<=uint32(cB){goto bS
}
cC=0
bT: *_i32(a,uint32(f))=cC
cD=f+4
cE= *_i32(a,uint32(cD))
if uint32(j)<=uint32(cE){goto bU
}
cF=0
bV: *_i32(a,uint32(cD))=cF
cG=f+8
cH= *_i32(a,uint32(cG))
if uint32(j)<=uint32(cH){goto bW
}
cI=0
bX: *_i32(a,uint32(cG))=cI
cJ=f+12
cK= *_i32(a,uint32(cJ))
if uint32(j)<=uint32(cK){goto bY
}
cL=0
bZ: *_i32(a,uint32(cJ))=cL
cM=f+16
cN= *_i32(a,uint32(cM))
if uint32(j)<=uint32(cN){goto b0
}
cO=0
b1: *_i32(a,uint32(cM))=cO
cP=f+20
cQ= *_i32(a,uint32(cP))
if uint32(j)<=uint32(cQ){goto b2
}
cR=0
b3: *_i32(a,uint32(cP))=cR
cS=f+24
cT= *_i32(a,uint32(cS))
if uint32(j)<=uint32(cT){goto b4
}
cU=0
b5: *_i32(a,uint32(cS))=cU
cV=f+28
cW= *_i32(a,uint32(cV))
if uint32(j)<=uint32(cW){goto b6
}
cX=0
b7: *_i32(a,uint32(cV))=cX
cY=f+32
cZ= *_i32(a,uint32(cY))
if uint32(j)<=uint32(cZ){goto b8
}
c0=0
b9: *_i32(a,uint32(cY))=c0
c1=f+36
c2= *_i32(a,uint32(c1))
if uint32(j)<=uint32(c2){goto ca
}
c3=0
cb: *_i32(a,uint32(c1))=c3
c4=f+40
c5= *_i32(a,uint32(c4))
if uint32(j)<=uint32(c5){goto cc
}
c6=0
cd: *_i32(a,uint32(c4))=c6
c7=f+44
c8= *_i32(a,uint32(c7))
if uint32(j)<=uint32(c8){goto ce
}
c9=0
cf: *_i32(a,uint32(c7))=c9
da=f+48
db= *_i32(a,uint32(da))
if uint32(j)<=uint32(db){goto cg
}
dc=0
ch: *_i32(a,uint32(da))=dc
dd=f+52
de= *_i32(a,uint32(dd))
if uint32(j)<=uint32(de){goto ci
}
df=0
cj: *_i32(a,uint32(dd))=df
dg=f+56
dh= *_i32(a,uint32(dg))
if uint32(j)<=uint32(dh){goto ck
}
di=0
cl: *_i32(a,uint32(dg))=di
dj=f+60
dk= *_i32(a,uint32(dj))
if uint32(j)<=uint32(dk){goto cm
}
dl=0
cn: *_i32(a,uint32(dj))=dl
dm=cA-1
if dm!=0{f=f- -64
cA=dm
goto bR
}
goto bQ
bS:cC=cB-b
goto bT
bU:cF=cE-b
goto bV
bW:cI=cH-b
goto bX
bY:cL=cK-b
goto bZ
b0:cO=cN-b
goto b1
b2:cR=cQ-b
goto b3
b4:cU=cT-b
goto b5
b6:cX=cW-b
goto b7
b8:c0=cZ-b
goto b9
ca:c3=c2-b
goto cb
cc:c6=c5-b
goto cd
ce:c9=c8-b
goto cf
cg:dc=db-b
goto ch
ci:df=de-b
goto cj
ck:di=dh-b
goto cl
cm:dl=dk-b
goto cn
u: *_i32(a,uint32(l1)+16)=dn
goto v
w:dq=dp
goto x
}
func Fn15047(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var s,ak,al,am,i,t,an,ao,ap,u,aq,ar,as,at,v,au int32
var av,aw,ax,ay,w,x,c,b,j,az,k,y,z,aA,aB,A int32
var B,C,aC,aD,aE,aF,aG,aH,aI,D,aJ,E,aK,d,e,F int32
var G,H,I,aL,J,aM,aN,aO,l,K,L,N,aP,aQ,O,P int32
var Q,aR,aS,aT,n,o,R,aU,f,aV,p,S,T,aW,aX,U int32
var V,W,aY,aZ,a0,X,g,a1,a2,q,Y,Z,a3,a4,aa,ab int32
var ac,a5,a6,a7,ad,h,a8,a9,ba,r,ae,af,bb,bc,ag,ah int32
var ai,bd,be,bf,aj,bg int32
s=0
ak=m.G0
al=m.G4
if ak-al<65536{goto i
}
am=m.G0
m.G0=am-32
i= *_i32(a,uint32(l1)+8)
if l4==0{goto j
}
if l0==i{goto f
}
u= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(i)+4)
ar=Fn37990(m,u,aq)
a=m.M
if ar!=0{goto k
}
f:as= *_i32(a,uint32(l1)+4)
if l2!=as{goto a
}
at= *_i32(a,uint32(l1)+28)
if at==1{goto a
}
*_i32(a,uint32(l1)+28)=l3
c:bg=m.G0
m.G0=bg+32
return
i:base.Wasm_trap_unreachable()
for{}
a:goto c
g:l= *_i32(a,uint32(l0)+20)
K=l>>8
L= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(l0)+16)
if l&1!=0{goto l
}
O=K
m:P=2
if l&P!=0{goto n
}
Q=P
o:aR= *_i32(a,uint32(N))
aS= *_i32(a,uint32(aR)+24)
m.T0[aS].(func(*base.Module,int32,int32,int32,int32,int32))(m,N,l1,O+l2,Q,l4)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if uint32(L)<2{goto a
}
n=l0+L<<3+16
o=l0+24
R= *_i32(a,uint32(l0)+8)
if R&2==0{goto p
}
q:f=o
r:aV=int32(*_u8(a,uint32(l1)+54))
if aV!=0{goto a
}
p= *_i32(a,uint32(f+4))
S=p>>8
T= *_i32(a,uint32(f))
if p&1!=0{goto s
}
U=S
t:V=2
if p&V!=0{goto u
}
W=V
v:aY= *_i32(a,uint32(T))
aZ= *_i32(a,uint32(aY)+24)
m.T0[aZ].(func(*base.Module,int32,int32,int32,int32,int32))(m,T,l1,U+l2,W,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
X=f+8
if uint32(X)<uint32(n){f=X
goto r
}
goto a
e:aw= *_i32(a,uint32(l1)+16)
if aw!=l2{goto w
}
x:if l3!=1{goto a
}
*_i32(a,uint32(l1)+32)=1
goto c
k:v= *_i32(a,uint32(l1))
if l0==v{goto e
}
au= *_i32(a,uint32(v)+4)
av=Fn37990(m,u,au)
a=m.M
if av!=0{goto g
}
goto e
j:t= *_i32(a,uint32(l0)+4)
an= *_i32(a,uint32(i)+4)
if t==an{goto f
}
ao= *_i32(a,uint32(l1))
ap= *_i32(a,uint32(ao)+4)
if t==ap{goto e
}
goto g
y: *_i32(a,uint32(l1)+32)=l3
ay= *_i32(a,uint32(l1)+44)
if ay==4{goto d
}
w= *_i32(a,uint32(l0)+12)
if w==0{goto z
}
x=l0+16
c=x
b=s
j=s
A:az=0
*_u16(a,uint32(l1)+52)=uint16(az)
k= *_i32(a,uint32(c+4))
y=k>>8
z= *_i32(a,uint32(c))
if k&1!=0{goto B
}
A=y
C:B=2
if k&B!=0{goto D
}
C=B
E:aC= *_i32(a,uint32(z))
aD= *_i32(a,uint32(aC)+20)
m.T0[aD].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,z,l1,l2,A+l2,C,l4)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
aF=int32(*_u8(a,uint32(l1)+54))
if aF==0{goto F
}
G=b
H=j
G:if H!=0{goto H
}
I=4
I: *_i32(a,uint32(l1)+44)=I
if G==0{goto d
}
goto a
w:ax= *_i32(a,uint32(l1)+20)
if l2!=ax{goto y
}
goto x
d: *_i32(a,uint32(l1)+20)=l2
aL= *_i32(a,uint32(l1)+40)
J=1
*_i32(a,uint32(l1)+40)=aL+J
aM= *_i32(a,uint32(l1)+36)
if aM!=J{goto a
}
aN= *_i32(a,uint32(l1)+24)
if aN!=2{goto a
}
aO=1
*_u8(a,uint32(l1)+54)=uint8(aO)
goto c
z: *_i32(a,uint32(l1)+44)=4
goto d
J: *_i32(a,uint32(l1)+44)=3
if b!=0{goto a
}
goto d
B:aA= *_i32(a,uint32(l2))
aB= *_i32(a,uint32(aA+y))
A=aB
goto C
D:C=1
goto E
b:return
F:aG=int32(*_u8(a,uint32(l1)+53))
if aG!=1{d=b
e=j
goto h
}
aH=int32(*_u8(a,uint32(l1)+52))
if aH==1{goto K
}
E=1
aK=int32(*_u8(a,uint32(l0)+8))
if aK&E==0{goto J
}
d=b
e=E
h:F=c+8
if uint32(F)<uint32(x+w<<3){c=F
b=d
j=e
goto A
}
G=d
H=e
goto G
K:aI= *_i32(a,uint32(l1)+24)
if aI!=1{goto L
}
M: *_i32(a,uint32(l1)+44)=3
goto c
L:D=1
aJ=int32(*_u8(a,uint32(l0)+8))
if aJ&2!=0{d=D
e=D
goto h
}
goto M
H:I=3
goto I
l:aP= *_i32(a,uint32(l2))
aQ= *_i32(a,uint32(aP+K))
O=aQ
goto m
n:Q=l3
goto o
N:if R&1==0{goto O
}
h=o
P:a8=int32(*_u8(a,uint32(l1)+54))
if a8!=0{goto a
}
a9= *_i32(a,uint32(l1)+36)
if a9==1{goto Q
}
R:r= *_i32(a,uint32(h+4))
ae=r>>8
af= *_i32(a,uint32(h))
if r&1!=0{goto S
}
ag=ae
T:ah=2
if r&ah!=0{goto U
}
ai=ah
V:bd= *_i32(a,uint32(af))
be= *_i32(a,uint32(bd)+24)
m.T0[be].(func(*base.Module,int32,int32,int32,int32,int32))(m,af,l1,ag+l2,ai,l4)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
aj=h+8
if uint32(aj)<uint32(n){h=aj
goto P
}
goto a
p:aU= *_i32(a,uint32(l1)+36)
if aU!=1{goto N
}
goto q
s:aW= *_i32(a,uint32(l2))
aX= *_i32(a,uint32(aW+S))
U=aX
goto t
u:W=l3
goto v
O:g=o
W:a1=int32(*_u8(a,uint32(l1)+54))
if a1!=0{goto a
}
a2= *_i32(a,uint32(l1)+36)
if a2==1{goto a
}
q= *_i32(a,uint32(g+4))
Y=q>>8
Z= *_i32(a,uint32(g))
if q&1!=0{goto X
}
aa=Y
Y:ab=2
if q&ab!=0{goto Z
}
ac=ab
aa:a5= *_i32(a,uint32(Z))
a6= *_i32(a,uint32(a5)+24)
m.T0[a6].(func(*base.Module,int32,int32,int32,int32,int32))(m,Z,l1,aa+l2,ac,l4)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
ad=g+8
if uint32(ad)<uint32(n){g=ad
goto W
}
goto a
X:a3= *_i32(a,uint32(l2))
a4= *_i32(a,uint32(a3+Y))
aa=a4
goto Y
Z:ac=l3
goto aa
Q:ba= *_i32(a,uint32(l1)+24)
if ba==1{goto a
}
goto R
S:bb= *_i32(a,uint32(l2))
bc= *_i32(a,uint32(bb+ae))
ag=bc
goto T
U:ai=l3
goto V
}
func Fn16350(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,E,b,e,F,G,H,k,l,n,I,o,c,J,K,L int32
var N,O,p,q,P,Q,f,R,r,s,S,t,T,u,g,U int32
var v,h,V,w,x,i,W,y,X,z,Y,A,Z,B,aa,C int32
var ab,ac,ad,ae,j int32
var af,D,ag,ah,ai,aj int64
d=0
E=m.G0
b=E-352
m.G0=b
if l0==d{j=d
goto c
}
e= *_i32(a,uint32(l0)+716)
if e==0{goto d
}
e:base.MemoryFill(m,b+232,int32(0),int32(112))
G= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(b)+344)=G
*_i32(a,uint32(b)+224)=1
*_i32(a,uint32(b)+208)=2
H= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+228)=H
if e!=0{goto f
}
k=l0+720
g:l=int32(*_u16(a,uint32(k)))
*_i32(a,uint32(b)+220)=0
n=8
I=l<<(uint(n)%32)|int32(uint32(l)>>(uint(n)%32))
*_u16(a,uint32(b)+206)=uint16(I)
*_i32(a,uint32(b)+216)=b+206
*_i32(a,uint32(b)+232)=b+208
o= *_i32(a,uint32(l0)+712)
if o!=0{goto h
}
i:c=0
*_i32(a,uint32(b)+200)=c
*_i32(a,uint32(b)+184)=c
*_i32(a,uint32(b)+168)=c
*_i32(a,uint32(b)+196)=l0+72
J= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+188)=J
*_i32(a,uint32(b)+180)=l0+588
K= *_i32(a,uint32(l0)+584)
*_i32(a,uint32(b)+172)=K
*_i32(a,uint32(b)+164)=l0+624
L= *_i32(a,uint32(l0)+620)
*_i32(a,uint32(b)+156)=L
af= *_i64(a,uint32(l0)+696)
D=1000000000
ag=base.I64_div_u_s(af,D)
*_i64(a,uint32(b)+256)=ag
ah= *_i64(a,uint32(l0)+688)
ai=base.I64_div_u_s(ah,D)
*_i64(a,uint32(b)+264)=ai
*_i32(a,uint32(b)+240)=b+188
*_i32(a,uint32(b)+244)=b+172
*_i32(a,uint32(b)+276)=b+156
*_i32(a,uint32(b)+348)=c
*_i32(a,uint32(b)+16)=c
N= *_i32(a,uint32(l0)+680)
*_i32(a,uint32(b)+280)=N
O= *_i32(a,uint32(l0)+672)
*_i32(a,uint32(b)+272)=O
p= *_i32(a,uint32(l0)+668)
if p==c{goto a
}
q=Fn20005(m,p,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(b)+8)=q
if q<=0{goto a
}
Q= *_i32(a,uint32(b)+16)
if Q==0{goto a
}
*_i32(a,uint32(b)+348)=b+8
a:f= *_i32(a,uint32(l0)+736)
if f!=0{goto j
}
r=0
k: *_i32(a,uint32(b)+284)=r
s= *_i32(a,uint32(l0)+740)
if s!=0{goto l
}
m:t= *_i32(a,uint32(l0)+748)
if t!=0{goto n
}
o:T= *_i32(a,uint32(l0)+752)
*_i32(a,uint32(b)+296)=T
u=0
g= *_i32(a,uint32(l0)+656)
if g!=0{goto p
}
v=u
q: *_i32(a,uint32(b)+304)=v
h= *_i32(a,uint32(l0)+660)
if h!=0{goto r
}
w=u
s: *_i32(a,uint32(b)+308)=w
x=0
i= *_i32(a,uint32(l0)+772)
if i!=0{goto t
}
y=x
u: *_i32(a,uint32(b)+312)=y
aj=int64(*_u32(a,uint32(l0)+784))
*_i64(a,uint32(b)+320)=aj
X= *_i32(a,uint32(l0)+756)
*_i32(a,uint32(b)+328)=X
z= *_i32(a,uint32(l0)+760)
if z!=0{goto v
}
A=x
w: *_i32(a,uint32(b)+332)=A
Z=int32(*_u8(a,uint32(l0)+768))
*_i32(a,uint32(b)+336)=Z
B= *_i32(a,uint32(l0)+776)
if B!=0{goto x
}
C=0
y: *_i32(a,uint32(b)+340)=C
ab=Fn17089(m,b+224,l1,24110112)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *_i32(a,uint32(b)+16)
Fn18829(m,ad,9135520,223)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
j=ab
c:m.G0=b+352
return j
d:F= *_i32(a,uint32(l0)+720)
if F==0{j=d
goto c
}
goto e
f:k=e+12
goto g
h: *_u8(a,uint32(b)+139)=uint8(o)
*_i32(a,uint32(b)+152)=0
*_i32(a,uint32(b)+140)=1
*_i32(a,uint32(b)+148)=b+139
*_i32(a,uint32(b)+236)=b+140
goto i
b:return 0
j:R=Fn37997(m,f)
a=m.M
*_i32(a,uint32(b)+132)=0
*_i32(a,uint32(b)+120)=R
*_i32(a,uint32(b)+128)=f
r=b+120
goto k
l: *_i32(a,uint32(b)+112)=s
*_i32(a,uint32(b)+116)=0
S= *_i32(a,uint32(l0)+744)
*_i32(a,uint32(b)+104)=S
*_i32(a,uint32(b)+300)=b+104
goto m
n: *_i64(a,uint32(b)+288)=base.I64_extend_i32_u(t)
goto o
p:U=Fn37997(m,g)
a=m.M
*_i32(a,uint32(b)+68)=0
*_i32(a,uint32(b)+56)=U
*_i32(a,uint32(b)+64)=g
v=b+56
goto q
r:V=Fn37997(m,h)
a=m.M
*_i32(a,uint32(b)+84)=0
*_i32(a,uint32(b)+72)=V
*_i32(a,uint32(b)+80)=h
w=b+72
goto s
t:W=Fn37997(m,i)
a=m.M
*_i32(a,uint32(b)+100)=0
*_i32(a,uint32(b)+88)=W
*_i32(a,uint32(b)+96)=i
y=b+88
goto u
v: *_i32(a,uint32(b)+48)=z
*_i32(a,uint32(b)+52)=0
Y= *_i32(a,uint32(l0)+764)
*_i32(a,uint32(b)+40)=Y
A=b+40
goto w
x: *_i32(a,uint32(b)+32)=B
*_i32(a,uint32(b)+36)=0
aa= *_i32(a,uint32(l0)+780)
*_i32(a,uint32(b)+24)=aa
C=b+24
goto y
}
func Fn16463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,S,T,U,d,V,W,j,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,p,ah,q,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int32
var at,r,au,s,av,aw,t,ax,u,v,ay,w,x,y,z,A int32
var B,k,C,D,az,E,F,G,l,h,f,aA,n,H,I,J int32
var K,L,N,O,aB,P,Q,R,o,i,g,aC,aD,aE,aF,aG int32
var c,b,aH int32
e=0
S=m.G0
T=m.G4
if S-T<65536{goto k
}
U=m.G0
m.G0=U-32
if l1!=92{goto h
}
if l2!=1{goto h
}
d=0
V=Fn16601(m,l0,d,d,d,d,d,d,l3)
a=m.M
W=m.ExcPending
if W!=0{goto e
}
b=V
a:aH=m.G0
m.G0=aH+32
return b
k:base.Wasm_trap_unreachable()
for{}
h:if l0==0{goto l
}
switch l1-16{case 0:goto m
default:case 4:goto n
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
case 17:goto z
case 24:goto A
case 25:goto B
case 26:goto C
case 27:goto D
case 28:goto E
case 29:goto F
case 34:goto G
case 35:goto H
case 36:goto I
case 62:goto J
case 83:goto K
case 84:goto L
case 107:goto M
case 108:goto N
case 109:goto O
case 110:goto P
case 114:goto Q
case 115:goto R
}
aD= *_i32(a,uint32(l0)+4)
aE= *_i32(a,uint32(aD)+88)
aF=m.T0[aE].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto e
}
c=aF
b:b=c
goto a
e:return 0
l:switch l1-98{case 0,4:default:c=e
goto b
}
j=0
X=Fn16629(m,j,j,l3,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto e
}
b=X
goto a
R:aC= *_i32(a,uint32(l0)+208)
b=aC
goto a
N:n= *_i32(a,uint32(l0)+204)
H=0
I= -256
J=65024
K=base.B2i32(n!=256)&base.B2i32(n&I!=J)
L=base.B2i32(n!=H)&K
if l2&I==J{goto S
}
N=(K^1)&base.B2i32(l2!=H)
T:if l2==256{goto U
}
O=N
V:if O!=0{c=e
goto b
}
aB= *_i32(a,uint32(l0)+4)
P= *_i32(a,uint32(aB))
Q=0
if l2==Q{goto W
}
R=l2-769
if uint32(l2-65277)<3{goto i
}
if uint32(R)<4{goto i
}
if l2!=256{g=Q
goto c
}
i:o=1
if P!=131071{goto X
}
if uint32(l2-65277)<3{i=l2
goto f
}
if l2!=256{g=o
goto c
}
i=l2
f: *_i32(a,uint32(l0+208))=i
g=1
c:b=base.B2i32(g!=0)
goto a
Q:aA= *_i32(a,uint32(l0)+204)
b=aA
goto a
M:x= -256
y=65024
z=base.B2i32(l2!=256)&base.B2i32(l2&x!=y)
A=0
B=z&base.B2i32(l2!=A)
k= *_i32(a,uint32(l0)+208)
if k&x==y{goto Y
}
C=(z^ -1)&base.B2i32(k!=A)
Z:if k==256{goto aa
}
D=C
ab:if D!=0{c=e
goto b
}
az= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(az))
F=0
if l2==F{goto ac
}
G=l2-769
if uint32(l2-65277)<3{goto j
}
if uint32(G)<4{goto j
}
if l2!=256{f=F
goto d
}
j:l=1
if E!=131071{goto ad
}
if uint32(l2-65277)<3{h=l2
goto g
}
if l2!=256{f=l
goto d
}
h=l2
g: *_i32(a,uint32(l0+204))=h
f=1
d:b=base.B2i32(f!=0)
goto a
L:v= *_i32(a,uint32(l0)+216)
ay= *_i32(a,uint32(v)+16)
w=ay&(l2^ -1)
*_i32(a,uint32(v)+16)=w
b=w
goto a
K:t= *_i32(a,uint32(l0)+216)
ax= *_i32(a,uint32(t)+16)
u=ax|l2
*_i32(a,uint32(t)+16)=u
b=u
goto a
P:if uint32(l2-33)<4294967264{goto ae
}
*_i32(a,uint32(l0)+312)=l2
b=1
goto a
O:aw= *_i32(a,uint32(l0)+308)
if uint32(aw)<=uint32(l2-1){goto af
}
*_i32(a,uint32(l0)+304)=l2
b=1
goto a
I:if uint32(l2-16385)<4294951423{goto ag
}
*_i32(a,uint32(l0)+308)=l2
av= *_i32(a,uint32(l0)+304)
if uint32(av)<=uint32(l2){c=1
goto b
}
*_i32(a,uint32(l0)+304)=l2
b=1
goto a
J:au= *_i32(a,uint32(l0)+200)
s=au&(l2^ -1)
*_i32(a,uint32(l0)+200)=s
b=s
goto a
z:at= *_i32(a,uint32(l0)+200)
r=at|l2
*_i32(a,uint32(l0)+200)=r
b=r
goto a
y:as= *_i32(a,uint32(l0)+100)
b=as
goto a
x:ar= *_i32(a,uint32(l0)+96)
b=ar
goto a
w:aq= *_i32(a,uint32(l0)+92)
b=aq
goto a
v:ap= *_i32(a,uint32(l0)+108)
b=ap
goto a
u:ao= *_i32(a,uint32(l0)+104)
b=ao
goto a
t:an= *_i32(a,uint32(l0)+84)
b=an
goto a
s:am= *_i32(a,uint32(l0)+88)
b=am
goto a
r:al= *_i32(a,uint32(l0)+80)
b=al
goto a
q:ak= *_i32(a,uint32(l0)+72)
b=ak
goto a
p:aj= *_i32(a,uint32(l0)+76)
b=aj
goto a
o:ai= *_i32(a,uint32(l0)+68)
b=ai
goto a
n:p= *_i32(a,uint32(l0)+24)
if p==0{goto ah
}
ah= *_i32(a,uint32(p)+52)
q=ah
ai:b=q
goto a
F:ag= *_i32(a,uint32(l0)+40)
b=ag
goto a
E:af= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=l2
b=af
goto a
D:ae= *_i32(a,uint32(l0)+28)
b=ae
goto a
C:if l2<0{c=e
goto b
}
ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=l2
b=ad
goto a
H:if l2<0{c=e
goto b
}
ac= *_i32(a,uint32(l0)+212)
*_i32(a,uint32(l0)+212)=l2
b=ac
goto a
G:ab= *_i32(a,uint32(l0)+212)
b=ab
goto a
m: *_i32(a,uint32(l0)+232)=l3
b=1
goto a
B:aa= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=l2
b=aa
goto a
A:Z= *_i32(a,uint32(l0)+224)
b=Z
goto a
ah:q=0
goto ai
ag:b=0
goto a
af:b=0
goto a
ae:b=0
goto a
Y:C=B
goto Z
aa:D=B
goto ab
ac:h=0
goto g
ad:if E!=65536{f=l
goto d
}
if uint32(G)<4{h=l2
goto g
}
f=l
goto d
S:N=L
goto T
U:O=L
goto V
W:i=0
goto f
X:if P!=65536{g=o
goto c
}
if uint32(R)<4{i=l2
goto f
}
g=o
goto c
}
func Fn16809(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var G,an,b,ao,ap,aq,H,ar,as,at,au,av,aw,ax,ay,az int32
var r,aA,aB,I,J,K,aC,aD,L,N,O,aE,aF,d,e,aG int32
var aH,P,Q,aI,aJ,aK,aL,R,aM,aN,s,aO,S,T,aP,t int32
var aQ,aR,aS,i,f,g,U,aT,aU,aV,aW,aX,aY,V,u,W int32
var X,aZ,j,Y,a0,Z,k,v,a1,a2,a3,aa,w,x,a4,y int32
var ab,a5,ac,z,a6,a7,a8,h,a9,ad,ba,bb,A,bc,bd,be int32
var ae,l,af,bf,ag,bg,bh,B,bi,bj,n,bk,o,ah,bl,bm int32
var ai,bn,bo,p,q,aj,C,ak,bp,D,bq,al,am,br,bs,E int32
var bt,bu,bv,bw,bx,by,bz,F,bA,c int32
G=0
an=m.G0
b=an-16
m.G0=b
*_i32(a,uint32(b)+12)=G
*_i32(a,uint32(b)+8)=G
if l2!=128{goto c
}
ao= *_i32(a,uint32(l0)+60)
if ao!=0{goto c
}
ap= *_i32(a,uint32(l0)+2284)
if ap==0{goto c
}
aq= *_i32(a,uint32(l0)+2436)
if aq!=0{goto c
}
H=Fn16749(m,l0,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if uint32(H)<2{c=H
goto b
}
c:as=Fn18870(m,l1,51,2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto f
}
au=Fn18859(m,l1,2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto f
}
aw=Fn18859(m,l1,2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto m
}
f:Fn17928(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn17929(m,9121362,872,8914200)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
r=0
Fn16899(m,l0,80,786691,r,r)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=r
b:m.G0=b+16
return c
a:return 0
m:aB= *_i32(a,uint32(l0)+2160)
if aB==0{goto n
}
J=l0+2172
K=l0+2176
o:aC= *_i32(a,uint32(K))
*_i32(a,uint32(b+8))=aC
aD= *_i32(a,uint32(J))
*_i32(a,uint32(b+12))=aD
L=1
N= *_i32(a,uint32(b)+12)
O=base.B2i32(N!=L)
if O==0{goto p
}
R=N
q:if R!=0{S=O
goto g
}
Fn17928(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn17929(m,9121362,884,8914200)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
s=0
Fn16899(m,l0,80,101,s,s)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c=s
goto b
n:I= *_i32(a,uint32(l0)+4)
J=I+396
K=I+400
goto o
g:T=int32(*_u16(a,uint32(l0)+930))
if T==0{goto h
}
aP= *_i32(a,uint32(l0)+612)
if aP!=0{goto h
}
t=0
*_i32(a,uint32(l0)+640)=t
aQ=Fn16810(m,l0,l1,T,t)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{c=t
goto b
}
r:bj= *_i32(a,uint32(l0)+2396)
if bj!=1{goto i
}
n=0
bk= *_i32(a,uint32(l0)+2536)
if bk!=0{goto s
}
t: *_i32(a,uint32(l0)+2536)=0
bo= *_i32(a,uint32(l0)+640)
if bo!=0{goto u
}
al=n
v: *_i32(a,uint32(l0)+2536)=al
am=1
w:if am!=0{goto i
}
Fn17928(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn17929(m,9121362,935,8914200)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
E=0
Fn16899(m,l0,80,786691,E,E)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
c=E
goto b
p:aE= *_i32(a,uint32(b)+8)
aF=int32(*_u16(a,uint32(aE)))
if aF!=0{S=L
goto g
}
d=b+8
e=b+12
aG= *_i32(a,uint32(l0)+1784)
aH=int32(*_u16(a,uint32(aG)+18))
switch aH&3-1{case 0:goto x
case 1:goto y
case 2:goto z
default:}
P= *_i32(a,uint32(l0)+2160)
if P==0{goto A
}
*_i32(a,uint32(d))=P
aK= *_i32(a,uint32(l0)+2156)
*_i32(a,uint32(e))=aK
d:aL= *_i32(a,uint32(b)+12)
R=aL
goto q
y: *_i32(a,uint32(d))=24119626
*_i32(a,uint32(e))=1
goto d
x: *_i32(a,uint32(d))=24119624
*_i32(a,uint32(e))=1
goto d
z: *_i32(a,uint32(d))=24119624
*_i32(a,uint32(e))=2
goto d
A:Q= *_i32(a,uint32(l0)+4)
aI= *_i32(a,uint32(Q)+400)
*_i32(a,uint32(d))=aI
aJ= *_i32(a,uint32(Q)+396)
*_i32(a,uint32(e))=aJ
goto d
h:aS= *_i32(a,uint32(l0)+2160)
i=0
f=i
g=i
U=i
B:aT= *_i32(a,uint32(b)+8)
aU=int32(*_u16(a,uint32(aT+f)))
aV=Fn16596(m,l0,aU,131076)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{l=g
goto j
}
aX= *_i32(a,uint32(b)+8)
aY=int32(*_u16(a,uint32(aX+f)))
V=772
u=0
W= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(W)+980)
if X==u{k=u
goto k
}
aZ= *_i32(a,uint32(W)+976)
j=aZ
Y=X
C:a0=int32(*_u16(a,uint32(j+16)))
if aY!=a0{goto D
}
k=j
k:if k==0{goto E
}
v=0
a1= *_i32(a,uint32(l0)+12)
a2= *_i32(a,uint32(a1)+116)
a3= *_i32(a,uint32(a2)+40)
aa=k+a3&8
w= *_i32(a,uint32(aa)+20)
if w<v{h=v
goto e
}
x= *_i32(a,uint32(aa)+24)
if x<0{h=v
goto e
}
if x!=0{goto F
}
y=1
G:if w!=0{goto H
}
z=y
I:a6= *_i32(a,uint32(l0)+12)
a7= *_i32(a,uint32(a6)+116)
a8=int32(*_u8(a,uint32(a7)+40))
if a8&8!=0{h=z
goto e
}
h=z
e:if h==0{l=g
goto j
}
a9= *_i32(a,uint32(b)+8)
ad=int32(*_u16(a,uint32(a9+f)))
if ad==0{goto J
}
bd=Fn16810(m,l0,l1,ad,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{goto K
}
ae=g+1
if S&base.B2i32(aS!=i)==0{ag=ae
goto L
}
l=ae
j:af=U+1
bf= *_i32(a,uint32(b)+12)
if uint32(af)<uint32(bf){f=f+2
g=l
U=af
goto B
}
ag=l
L:if ag!=0{goto r
}
Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9121362,928,8914200)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
B=0
Fn16899(m,l0,80,101,B,B)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
c=B
goto b
D:Z=Y-1
if Z!=0{j=j+40
Y=Z
goto C
}
k=u
goto k
E:h=0
goto e
F:a4=Fn16941(m,l0,V,x)
a=m.M
y=base.B2i32(a4<=0)
goto G
H:ab=0
a5=Fn16941(m,l0,V,w)
a=m.M
if ab<=a5{goto M
}
ac=ab
N:z=ac
goto I
M:ac=y
goto N
J:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9121362,913,8914200)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
A=0
Fn16899(m,l0,80,101,A,A)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c=A
goto b
K:c=0
goto b
i:bu=Fn18860(m,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto l
}
bw=Fn18860(m,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{goto l
}
c=1
goto b
s:o=l0+2512
ah=n
O:bl= *_i32(a,uint32(o))
Fn18570(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(o))=0
ai=ah+1
bn= *_i32(a,uint32(l0)+2536)
if ai!=bn{o=o+4
ah=ai
goto O
}
goto t
u:p=l0+2512
q=l0+2528
aj=n
P:C= *_i32(a,uint32(p-1896))
*_i32(a,uint32(p))=C
ak= *_i32(a,uint32(C)+20)
*_i32(a,uint32(C)+20)=ak+1
if base.B2i32(0<ak)!=1{am=n
goto w
}
bp=int32(*_u16(a,uint32(q-1896)))
*_u16(a,uint32(q))=uint16(bp)
D=aj+1
bq= *_i32(a,uint32(l0)+640)
if D!=bq{p=p+4
q=q+2
aj=D
goto P
}
al=D
goto v
l:Fn17928(m)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn17929(m,9121362,941,8914200)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
F=0
Fn16899(m,l0,80,786691,F,F)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
c=F
goto b
}
func Fn17243(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,X,g,b,d,Y,Z,aa,n,ab,w,o,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,p,q,x,r,an,y,ao,e,ap int32
var aq,ar,z,A,B,h,i,j,s,t,C,k,f,D,E,u int32
var F,G,l,H,as,I,at,au,av,aw,J,ax,K,ay,L,az int32
var N,aA,O,aB,P,aC,Q,aD,R,aE,S,aF,aG,T,aH,aI int32
var aJ,aK,U,V,aL,W,c int32
v=0
X=m.G0
g=X-240
m.G0=g
b= *_i32(a,uint32(l0)+40)
if b==v{goto c
}
d=1
switch l1-d{case 0:goto d
case 1:goto e
default:case 9:goto f
case 10:c=d
goto a
case 40:goto g
case 41:goto h
case 81:goto i
case 82:goto j
case 83:goto k
case 84,85:goto l
case 86:goto m
case 87:goto n
case 88:goto o
case 93:goto p
case 135:goto q
case 136:goto r
case 139:goto s
}
c:c=0
a:m.G0=g+240
return c
e:aK= *_i32(a,uint32(l0)+20)
if aK==0{c=d
goto a
}
U=0
V= *_i32(a,uint32(b))
if V==U{c=U
goto a
}
aL= *_i32(a,uint32(V)+40)
if aL!=0{goto t
}
W= -1
u:c=W
goto a
p:aI= *_i32(a,uint32(b)+36)
Fn17193(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
*_i32(a,uint32(b)+36)=l3
c=d
goto a
h: *_i32(a,uint32(b)+28)=l2
T= *_i32(a,uint32(b))
if T==0{goto v
}
aH= *_i32(a,uint32(T)+40)
*_i32(a,uint32(aH)+28)=l2
c=d
goto a
g:aG= *_i32(a,uint32(b)+28)
c=aG
goto a
m: *_i32(a,uint32(b)+32)=l2
c=d
goto a
l:aF= *_i32(a,uint32(b)+32)
c=aF
goto a
i:P=0
aC= *_i32(a,uint32(l0)+20)
if aC==P{c=P
goto a
}
Q= *_i32(a,uint32(b))
if Q!=0{goto w
}
R=b
x:aE= *_i32(a,uint32(R)+32)
S=9
c=base.B2i32(aE&S==S)
goto a
k:ax= *_i32(a,uint32(l0)+20)
if ax==0{goto c
}
K= *_i32(a,uint32(b))
if K!=0{goto y
}
L=b
z:az= *_i32(a,uint32(L)+32)
N=9
if az&N!=N{c=0
goto a
}
aA=int32(*_u8(a,uint32(b)+44))
if l2!=0{goto A
}
O=0
B:aB=aA&253|O
*_u8(a,uint32(b)+44)=uint8(aB)
c=1
goto a
j:aw=int32(*_u8(a,uint32(b)+44))
J=1
*_i32(a,uint32(l3))=int32(uint32(aw)>>(uint(J)%32))&J
c=d
goto a
o:au=int32(*_u8(a,uint32(b)+44))
av=au&254|base.B2i32(0<l2)
*_u8(a,uint32(b)+44)=uint8(av)
c=d
goto a
n:at=int32(*_u8(a,uint32(b)+44))
c=at&1
goto a
f:r=0
an= *_i32(a,uint32(l0)+20)
if an==r{c=r
goto a
}
y= *_i32(a,uint32(b))
if y!=0{goto C
}
e=b
D:ap= *_i32(a,uint32(e)+40)
aq= *_i32(a,uint32(ap))
if base.B2i32(aq==1)==0{c=r
goto a
}
ar= *_i32(a,uint32(e)+4)
z= *_i32(a,uint32(e)+8)
A= *_i32(a,uint32(e)+20)
B= *_i32(a,uint32(e)+12)
h=B
i=240
j=A
s=g
t=v
E:C=z-j
if uint32(C)<uint32(h){goto F
}
k=h
G:if k!=0{goto H
}
l=t
I: *_i32(a,uint32(e)+12)=B
*_i32(a,uint32(e)+20)=A
if l!=0{goto J
}
H=0
K:if H!=0{goto c
}
as= *_i32(a,uint32(g))
if l!=0{goto L
}
I=0
M:c=I
goto a
s:ai= *_i32(a,uint32(b)+40)
aj= *_i32(a,uint32(ai))
if base.B2i32(aj==1)==0{c=0
goto a
}
ak= *_i32(a,uint32(b)+28)
al= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(b)+8)
p=am-al
if 239<uint32(p){goto N
}
q=p
O:if uint32(ak)<=uint32(q){goto P
}
x=0
Q:c=x
goto a
d: *_i32(a,uint32(b)+20)=0
*_i64(a,uint32(b)+12)=0
c=d
goto a
r:ah= *_i32(a,uint32(b)+24)
c=ah
goto a
q:Y= *_i32(a,uint32(b))
if Y!=0{goto R
}
w=1024
if uint32(l2)<=uint32(w){goto S
}
o=l2
T:ac= *_i32(a,uint32(b)+4)
if ac!=0{goto U
}
V: *_i32(a,uint32(b)+24)=o
af=int32(*_u8(a,uint32(b)+44))
ag=af&247
*_u8(a,uint32(b)+44)=uint8(ag)
c=1
goto a
R:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
Fn17929(m,9124117,465,8870296)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
n=0
Fn17930(m,32,123,n,n)
a=m.M
ab=m.ExcPending
if ab==0{c=n
goto a
}
b:return 0
S:o=w
goto T
U:ad=Fn17247(m,b+4,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==0{c=0
goto a
}
goto V
N:q=p-240
goto O
P:x=q
goto Q
C:ao= *_i32(a,uint32(y)+40)
e=ao
goto D
F:k=C
goto G
H:if uint32(k)<uint32(i){goto W
}
f=i
X:if f!=0{goto Y
}
Z:D=h-f
*_i32(a,uint32(e)+12)=D
E=j+f
if E!=z{goto aa
}
u=0
ab: *_i32(a,uint32(e)+20)=u
F=f+t
G=i-f
if G!=0{h=D
i=G
j=u
s=s+f
t=F
goto E
}
l=F
goto I
W:f=k
goto X
Y:base.MemoryCopy(m,s,j+ar,f)
goto Z
aa:u=E
goto ab
J:H=base.B2i32(l!=240)
goto K
L:I=as
goto M
y:ay= *_i32(a,uint32(K)+40)
L=ay
goto z
A:O=2
goto B
w:aD= *_i32(a,uint32(Q)+40)
R=aD
goto x
v:c=d
goto a
t:W=0
goto u
}
func Fn19116(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var h,L,c,j,d,N,O,P,Q,R,S,T,U,V,W,X int32
var Y,Z,w,x,aa,y,ab,b,ac,ad,ae,af,k,z,ag,ah int32
var A,ai,l,n,o,aj,B,ak,al,C,p,am,an,q,D,ao int32
var ap,E,aq,r,s,t,ar,F,as,at,G,u,au,av,aw,H int32
var ax,ay,az,v,aA,aB,aC,aD,aE,aF,aG,aH,I,J,g,aI int32
var aJ,K,aK,aL,aM,i,f,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,e int32
h=0
L=m.G0
c=L-48
m.G0=c
*_i32(a,uint32(c)+20)=h
*_i32(a,uint32(c)+16)=h
*_i32(a,uint32(c)+12)=h
j=l7&1
d=h
c:if j!=0{goto h
}
Fn18829(m,d,9133923,251)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(c)+20)
Fn18829(m,U,9133923,252)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(c)+16)
Fn18829(m,W,9133923,253)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
i:Y=Fn19117(m,l4,c+24,c+20,c+16,c+12,l7)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto j
}
b= *_i32(a,uint32(c)+24)
ac=Fn37990(m,b,l3)
a=m.M
if ac==0{goto b
}
ad=Fn37990(m,l3,9171489)
a=m.M
if ad==0{goto k
}
an=Fn37990(m,l3,9209583)
a=m.M
if an==0{goto l
}
av=Fn37990(m,b,9209530)
a=m.M
if av==0{goto m
}
n:H=Fn37990(m,b,9292994)
a=m.M
if H==0{goto o
}
p:ay=Fn37990(m,b,9183434)
a=m.M
if ay==0{goto q
}
r:v=Fn37990(m,b,9292999)
a=m.M
if v==0{goto s
}
t:if H==0{goto u
}
v:if v==0{goto w
}
x:aD=Fn37990(m,b,9328577)
a=m.M
if aD==0{goto y
}
z:if v==0{goto A
}
B:aG=Fn37990(m,b,9371544)
a=m.M
if aG!=0{d=b
goto c
}
aH=Fn37990(m,l3,9212818)
a=m.M
if aH!=0{d=b
goto c
}
b:I=1
J=0
g= *_i32(a,uint32(c)+20)
aI=Fn19118(m,g,c+28)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{i=I
f=J
goto e
}
K= *_i32(a,uint32(c)+16)
aK=Fn19119(m,c+28,K,c+12,l5,l6)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{i=I
f=J
goto e
}
*_i32(a,uint32(l0))=K
aM= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1))=aM
if l2!=0{goto C
}
i=0
f=1
e:if j==0{goto D
}
Fn18836(m,b,0,9133923,275)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn18836(m,g,0,9133923,276)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if i==0{e=f
goto d
}
aP= *_i32(a,uint32(c)+16)
aQ= *_i32(a,uint32(c)+12)
Fn18836(m,aP,aQ,9133923,278)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
e=f
d:m.G0=c+48
return e
h:Fn18836(m,d,0,9133923,251)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+20)
Fn18836(m,O,0,9133923,252)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(c)+16)
R= *_i32(a,uint32(c)+12)
Fn18836(m,Q,R,9133923,253)
a=m.M
S=m.ExcPending
if S==0{goto i
}
a:return 0
j:w=0
x=Fn17920(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if x<0{goto E
}
y=8388607
F:if y&x!=108{e=w
goto d
}
*_i32(a,uint32(c)+4)=l3
*_i32(a,uint32(c))=9613682
Fn17926(m,2,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e=w
goto d
E:y=2147483647
goto F
k:ae=Fn37990(m,b,9171546)
a=m.M
if ae==0{goto b
}
af=Fn37990(m,b,9171829)
a=m.M
if af==0{goto b
}
k=Fn37997(m,b)
a=m.M
if k<13{d=b
goto c
}
z=b+k
ag=Fn37990(m,z-11,9171829)
a=m.M
if ag!=0{d=b
goto c
}
ah=int32(*_u8(a,uint32(z-12)))
if ah!=32{d=b
goto c
}
A=k-12
if A== -1{goto G
}
l=A
H:n=56
I:o= *_i32(a,uint32(n)+uint32(_consts[93]))
aj=int32(*_u8(a,uint32(o)+8))
if aj&1!=0{goto f
}
B= *_i32(a,uint32(o)+12)
ak=Fn37997(m,B)
a=m.M
if ak!=l{goto f
}
al=Fn18853(m,B,b,l)
a=m.M
if al==0{p=o
goto J
}
f:C=n-4
if C!= -4{n=C
goto I
}
p=0
J:if p==0{d=b
goto c
}
am= *_i32(a,uint32(p)+96)
if am==0{d=b
goto c
}
goto b
G:ai=Fn37997(m,b)
a=m.M
l=ai
goto H
l:q=Fn37997(m,b)
a=m.M
if q<12{d=b
goto c
}
D=b+q
ao=Fn37990(m,D-10,9209583)
a=m.M
if ao!=0{d=b
goto c
}
ap=int32(*_u8(a,uint32(D-11)))
if ap!=32{d=b
goto c
}
E=q-11
if E== -1{goto K
}
r=E
L:s=56
M:t= *_i32(a,uint32(s)+uint32(_consts[93]))
ar=int32(*_u8(a,uint32(t)+8))
if ar&1!=0{goto g
}
F= *_i32(a,uint32(t)+12)
as=Fn37997(m,F)
a=m.M
if as!=r{goto g
}
at=Fn18853(m,F,b,r)
a=m.M
if at==0{u=t
goto N
}
g:G=s-4
if G!= -4{s=G
goto M
}
u=0
N:if u==0{d=b
goto c
}
au= *_i32(a,uint32(u)+60)
if au==0{d=b
goto c
}
goto b
K:aq=Fn37997(m,b)
a=m.M
r=aq
goto L
m:aw=Fn37990(m,l3,9209536)
a=m.M
if aw==0{goto b
}
goto n
o:ax=Fn37990(m,l3,9292999)
a=m.M
if ax==0{goto b
}
goto p
q:az=Fn37990(m,l3,9183438)
a=m.M
if az==0{goto b
}
goto r
s:aA=Fn37990(m,l3,9292974)
a=m.M
if aA==0{goto b
}
goto t
u:aB=Fn37990(m,l3,9292974)
a=m.M
if aB==0{goto b
}
goto v
w:aC=Fn37990(m,l3,9371544)
a=m.M
if aC==0{goto b
}
goto x
y:aE=Fn37990(m,l3,9371544)
a=m.M
if aE==0{goto b
}
goto z
A:aF=Fn37990(m,l3,9212818)
a=m.M
if aF==0{goto b
}
goto B
D:Fn18829(m,b,9133923,275)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn18829(m,g,9133923,276)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if i==0{e=f
goto d
}
aW= *_i32(a,uint32(c)+16)
Fn18829(m,aW,9133923,278)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e=f
goto d
C: *_i32(a,uint32(l2))=b
if j!=0{goto O
}
Fn18829(m,g,9133923,276)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e=1
goto d
O:Fn18836(m,g,0,9133923,276)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
e=1
goto d
}
func Fn19162(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ae,af,ag,h,ah,C,i,j,ai,aj,ak,c,p,al,am,an int32
var q,r,ao,ap,aq,k,ar,as,at,au,av,aw,ax,ay,D,E int32
var az,aA,F,G,aB,g,H,I,aC,aD,aE,aF,s,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ,aR,J,l,aS,aT,aU,aV,aW int32
var aX,aY,aZ,a0,t,a1,a2,a3,a4,b,a5,n,K,u,L,N int32
var a6,a7,O,v,a8,w,P,x,a9,Q,ba,bb,e,R,bc,S int32
var bd,o,T,y,U,V,be,bf,W,z,bg,A,X,B,bh,Y int32
var bi,bj,f,Z,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,aa,bu int32
var bv,ab,ac,bw,ad,d int32
ae=m.G0
af=m.G4
if ae-af<65536{goto k
}
ag=m.G0
h=ag-16
m.G0=h
if l0==0{goto l
}
ah= *_i32(a,uint32(l0))
C=ah
m:if C<=0{d=1
goto c
}
i=0
n:j=0
if l0==j{c=j
goto g
}
if i<0{c=j
goto g
}
ai= *_i32(a,uint32(l0))
if ai<=i{c=j
goto g
}
aj= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(aj+i<<2))
c=ak
g:p=Fn19168(m,c,156)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if p!=0{goto o
}
q=j
p:r=Fn19168(m,c,157)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if r!=0{goto q
}
k=0
r:ar= *_i32(a,uint32(c))
as=Fn19065(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
switch as-150{case 0:goto s
case 1:goto t
case 2:goto u
default:case 5:goto v
}
b:ab=1
ac=i+ab
if l0==0{goto w
}
bw= *_i32(a,uint32(l0))
ad=bw
x:if ac<ad{i=ac
goto n
}
d=ab
c:m.G0=h+16
return d
k:base.Wasm_trap_unreachable()
for{}
l:C= -1
goto m
f:d=0
goto c
a:return 0
o:am= *_i32(a,uint32(p))
if am!=30{goto f
}
an= *_i32(a,uint32(p)+4)
q=an
goto p
q:ap= *_i32(a,uint32(r))
if ap!=4{goto f
}
aq= *_i32(a,uint32(r)+4)
k=aq
goto r
v:bq= *_i32(a,uint32(c))
br=Fn19065(m,bq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br==155{goto y
}
aa=0
z:bu=Fn19162(m,aa,l1,l2,l3,l4,l5)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{goto b
}
goto f
u:if l3==0{goto b
}
aL= *_i32(a,uint32(c))
aM=Fn19065(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if 4294967293<=uint32(aM-155){goto A
}
J= -1
B:if J!=158{goto b
}
l=0
aS= *_i32(a,uint32(c))
aT=Fn19065(m,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=152{goto i
}
aV= *_i32(a,uint32(c)+4)
aW= *_i32(a,uint32(aV))
aX=Fn19065(m,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=158{goto i
}
aZ= *_i32(a,uint32(c)+4)
a0= *_i32(a,uint32(aZ)+4)
t=Fn17062(m,a0,24363748,l4,l5)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn20026(m,t,l4,l5)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto C
}
Fn20024(m,t)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
i:b=0
D:if b==0{d=l
goto c
}
if k==0{goto j
}
a5= *_i32(a,uint32(k))
n=0
K= *_i32(a,uint32(k)+8)
if K==n{goto E
}
if b==0{e=n
goto d
}
O= *_i32(a,uint32(b)+200)
if O==0{goto F
}
w=O
G:P= *_i32(a,uint32(w)+12)
if P==0{goto H
}
Q=P
I:ba=Fn17049(m,Q,K,a5)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
e=ba
d:R=e
J:if R!=0{goto j
}
Fn20024(m,b)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
d=l
goto c
t:if l2==0{goto b
}
aA= *_i32(a,uint32(l2))
if aA!=0{goto b
}
F=0
G= *_i32(a,uint32(c)+4)
aB=m.G0
g=aB-16
m.G0=g
H=g+12
I=g+8
if H!=0{goto K
}
L:if I!=0{goto M
}
N:aE= *_i32(a,uint32(g)+12)
aF= *_i32(a,uint32(g)+8)
s=Fn19158(m,aE,24125804,l1,-1,aF,l4,l5)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
m.G0=g+16
if s==0{d=F
goto c
}
aH=Fn18387(m,s,l4,l5)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l2))=aH
Fn17071(m,s)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l2))
if aK==0{d=F
goto c
}
goto b
s:if l2==0{goto b
}
au= *_i32(a,uint32(l2))
if au!=0{goto b
}
av= *_i32(a,uint32(c))
aw=Fn19065(m,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==150{goto O
}
D=0
P:E=Fn18387(m,D,l4,l5)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l2))=E
if E!=0{goto b
}
goto f
O:ay= *_i32(a,uint32(c)+4)
D=ay
goto P
K:aC= *_i32(a,uint32(G))
*_i32(a,uint32(H))=aC
goto L
M:aD= *_i32(a,uint32(G)+4)
*_i32(a,uint32(I))=aD
goto N
A:aO= *_i32(a,uint32(c)+4)
aP= *_i32(a,uint32(aO))
aQ=Fn19065(m,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
J=aQ
goto B
C:b=t
goto D
j:if q==0{goto h
}
S=Fn17029(m,h+12,q)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if S<0{goto h
}
o=0
T= *_i32(a,uint32(h)+12)
if T==o{goto Q
}
if b==0{f=o
goto e
}
W= *_i32(a,uint32(b)+200)
if W==0{goto R
}
A=W
S:X= *_i32(a,uint32(A)+8)
if X==0{goto T
}
Y=X
U:bi=Fn17049(m,Y,T,S)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
f=bi
e:Z=f
V:bk= *_i32(a,uint32(h)+12)
Fn18829(m,bk,9122759,251)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if Z!=0{goto h
}
Fn20024(m,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
d=l
goto c
E:u=1
if b==0{e=u
goto d
}
L= *_i32(a,uint32(b)+200)
if L==0{e=u
goto d
}
N= *_i32(a,uint32(L)+12)
if N==0{e=u
goto d
}
Fn17052(m,N)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+200)
*_i32(a,uint32(a7)+12)=0
R=1
goto J
F:v=Fn17099(m,24363864)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+200)=v
if v==0{e=n
goto d
}
w=v
goto G
H:x=Fn17054(m,4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(w)+12)=x
if x==0{e=n
goto d
}
Q=x
goto I
h:bn=Fn19448(m,l3,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!=0{goto b
}
Fn20024(m,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
d=l
goto c
Q:y=1
if b==0{f=y
goto e
}
U= *_i32(a,uint32(b)+200)
if U==0{f=y
goto e
}
V= *_i32(a,uint32(U)+8)
if V==0{f=y
goto e
}
Fn17052(m,V)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+200)
*_i32(a,uint32(bf)+8)=0
Z=1
goto V
R:z=Fn17099(m,24363864)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(b)+200)=z
if z==0{f=o
goto e
}
A=z
goto S
T:B=Fn17054(m,12)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
*_i32(a,uint32(A)+8)=B
if B==0{f=o
goto e
}
Y=B
goto U
y:bt= *_i32(a,uint32(c)+4)
aa=bt
goto z
w:ad= -1
goto x
}
func Fn22961(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var W,X,Y,d,w,Z,x,aa,ab,ac,y,ad,e,ae,af,ag int32
var ah,ai,aj,z,g,ak,A,B,C,p,D,E,al,am,F,an int32
var ao,ap,G,aq,h,k,q,ar,as,b,at,au,l,av,c,aw int32
var ax,ay,H,az,aA,aB,aC,aD,I,aE,aF,J,aG,aH,aI,aJ int32
var aK,K,L,s,N,O,aL,P,aM,aN,aO,aP,aQ,t,Q,R int32
var aR,u,S,aS,aT,T,aU,v,f,aV,i,aW,r,aX,aY,aZ int32
var a0,a1,n,a2,a3,j int32
var a4,a5,o,a6,U,a7,a8,V,a9,ba,bb int64
_,_=aJ,aO
W=m.G0
X=m.G4
if W-X<65536{goto m
}
Y=m.G0
d=Y-32
m.G0=d
if l1==0{goto n
}
x= *_i32(a,uint32(l0)+228)
aa= *_i32(a,uint32(x)+52)
ab=int32(*_u8(a,uint32(x)+41))
ac= *(*int32)(unsafe.Add(a,_consts[94]))
y=m.T0[ac].(func(*base.Module,int32,int32,int32)int32)(m,aa,l1,ab&3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if y==0{goto o
}
h=y
p:k= *_i32(a,uint32(l0)+228)
q= *_i32(a,uint32(h)+4)
ar= *_i32(a,uint32(q))
if ar==0{goto q
}
a8= *_i64(a,uint32(k)+16)
V=1
*_i64(a,uint32(k)+16)=a8+V
a9= *_i64(a,uint32(q)+32)
*_i64(a,uint32(q)+32)=a9+V
c=q
r: *_i32(a,uint32(l2))=c
aw= *_i32(a,uint32(c)+20)
if aw==0{goto g
}
if l3&1!=0{goto g
}
ax= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(l0)+200)=ax+1
j=0
b:m.G0=d+32
return j
m:base.Wasm_trap_unreachable()
for{}
n: *_i32(a,uint32(d)+8)=9116851
*_i32(a,uint32(d)+4)=65231
*_i32(a,uint32(d))=8713303
w=11
Fn22847(m,w,9158234,d)
a=m.M
Z=m.ExcPending
if Z==0{j=w
goto b
}
a:return 0
c:a2= *_i32(a,uint32(l0)+228)
bb= *_i64(a,uint32(a2)+16)
if bb==0{goto s
}
h: *_i32(a,uint32(l2))=0
j=n
goto b
o:e= *_i32(a,uint32(l0)+228)
ae=int32(*_u8(a,uint32(e)+41))
if ae==2{n=7
goto c
}
af= *_i32(a,uint32(e)+52)
ag= *(*int32)(unsafe.Add(a,_consts[95]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,af)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(e)+28)
if ah<=aj{goto d
}
z= *_i32(a,uint32(e)+8)
if z!=0{goto t
}
u:B=0
*_i32(a,uint32(e)+8)=B
C= *_i32(a,uint32(e)+4)
if C==B{goto d
}
p=C
v:a5= *_i64(a,uint32(p)+32)
if a5==0{E=p
goto i
}
D= *_i32(a,uint32(p)+44)
if D!=0{p=D
goto v
}
d:ao= *_i32(a,uint32(e)+52)
ap= *(*int32)(unsafe.Add(a,_consts[94]))
G=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,ao,l1,2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if G==0{n=7
goto c
}
h=G
goto p
i:al= *_i32(a,uint32(e)+48)
am= *_i32(a,uint32(e)+44)
F=m.T0[am].(func(*base.Module,int32,int32)int32)(m,al,E)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
switch F{case 0,5:goto d
default:n=F
goto c
}
w: *_i32(a,uint32(e)+8)=g
E=g
goto i
t:g=z
x:a4= *_i64(a,uint32(g)+32)
if a4==0{goto y
}
z:A= *_i32(a,uint32(g)+44)
if A!=0{g=A
goto x
}
goto u
y:ak=int32(*_u8(a,uint32(g)+28))
if ak&8==0{goto w
}
goto z
q:as= *_i32(a,uint32(h)+4)
b=as
A:o=0
*_i64(a,uint32(b)+40)=o
*_i64(a,uint32(b)+32)=o
*_i64(a,uint32(b)+24)=o
*_i64(a,uint32(b)+16)=o
at= *_i32(a,uint32(h))
*_i64(a,uint32(b)+48)=o
*_i32(a,uint32(b))=h
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b)+8)=b+48
au=1
*_u16(a,uint32(b)+28)=uint16(au)
*_i32(a,uint32(b)+24)=l1
*_i32(a,uint32(b)+4)=at
l= *_i32(a,uint32(h)+4)
av= *_i32(a,uint32(l))
if av==0{b=l
goto A
}
a6= *_i64(a,uint32(k)+16)
U=1
*_i64(a,uint32(k)+16)=a6+U
a7= *_i64(a,uint32(l)+32)
*_i64(a,uint32(l)+32)=a7+U
c=l
goto r
g:ay= *_i32(a,uint32(l0)+164)
if ay==l1{goto B
}
*_i32(a,uint32(c)+20)=l0
aA= *_i32(a,uint32(l0)+64)
aB= *_i32(a,uint32(aA))
if aB==0{goto j
}
aC= *_i32(a,uint32(l0)+28)
if uint32(aC)<uint32(l1){goto j
}
if l3&1==0{goto C
}
j:aD= *_i32(a,uint32(l0)+160)
if uint32(aD)<uint32(l1){goto D
}
if l3&1==0{goto k
}
J= *(*int32)(unsafe.Add(a,_consts[96]))
if J!=0{goto E
}
F:aH= *_i32(a,uint32(l0)+32)
if uint32(l1)<=uint32(aH){goto G
}
H:K=0
L= *_i32(a,uint32(l0)+104)
if K<L{goto I
}
J:R= *(*int32)(unsafe.Add(a,_consts[97]))
if R==0{goto k
}
m.T0[R].(func(*base.Module))(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
k:u=0
S= *_i32(a,uint32(l0)+168)
if S==u{j=u
goto b
}
aS= *_i32(a,uint32(c)+4)
base.MemoryFill(m,aS,int32(0),S)
j=u
goto b
e:f= *_i32(a,uint32(c)+12)
aV=int32(*_u8(a,uint32(c)+28))
if aV&2==0{goto f
}
i= *_i32(a,uint32(c)+44)
aW= *_i32(a,uint32(f)+8)
if c==aW{goto K
}
L:r= *_i32(a,uint32(c)+40)
if r==0{goto M
}
*_i32(a,uint32(r)+44)=i
if i!=0{goto l
}
*_i32(a,uint32(f))=r
f:ba= *_i64(a,uint32(f)+16)
*_i64(a,uint32(f)+16)=ba-1
aY= *_i32(a,uint32(f)+52)
aZ= *_i32(a,uint32(c))
a0= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[a0].(func(*base.Module,int32,int32,int32))(m,aY,aZ,1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
n=v
goto c
B: *_i32(a,uint32(d)+24)=9116851
*_i32(a,uint32(d)+20)=65263
*_i32(a,uint32(d)+16)=8713303
H=11
Fn22847(m,H,9158234,d+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
v=H
goto e
C:aT= *_i32(a,uint32(l0)+204)
*_i32(a,uint32(l0)+204)=aT+1
T=Fn23188(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if T!=0{v=T
goto e
}
j=0
goto b
D:I=13
aE= *_i32(a,uint32(l0)+28)
if uint32(aE)<uint32(l1){v=I
goto e
}
Fn22906(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
n=I
goto c
E:m.T0[J].(func(*base.Module))(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto F
G:aI= *_i32(a,uint32(l0)+60)
aJ=Fn23115(m,aI,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto H
I:s=16
N=K
O=L
N:aL= *_i32(a,uint32(l0)+100)
P=aL+s
aM= *_i32(a,uint32(P+4))
if uint32(l1)<=uint32(aM){goto O
}
t=O
P:Q=N+1
if Q<t{s=s+48
N=Q
O=t
goto N
}
goto J
O:aN= *_i32(a,uint32(P))
aO=Fn23115(m,aN,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0)+104)
t=aQ
goto P
K: *_i32(a,uint32(f)+8)=i
goto L
l: *_i32(a,uint32(i)+40)=r
goto f
Q:aX=2
*_u8(a,uint32(f)+41)=uint8(aX)
*_i32(a,uint32(f))=0
goto f
M: *_i32(a,uint32(f)+4)=i
if i==0{goto Q
}
goto l
s:Fn22970(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto h
goto h
}
func Fn23327(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,R,b,g,E,j,e,h,S,T,f,q,U,V,c,F int32
var W,X,Y,Z,G,H,aa,r,ab,ac,x,I,ad,ae,af,s int32
var l,k,n,ag,ah,y,z,A,t,J,K,ai,aj,i,o,B int32
var p,C,ak,al,L,am,an,N,ao,O,ap,D,aq,ar,u,as int32
var v,at,au,av,P,aw,Q,ax,d int32
w=0
R=m.G0
b=R-128
m.G0=b
g=l1+l2
E=int32(*_u8(a,uint32(l0)+9))
j=E+1
e= *_i32(a,uint32(l0)+56)
h=e+E
S=int32(*_u8(a,uint32(h)+2))
if S!=0{goto d
}
T=int32(*_u8(a,uint32(e+j)))
if T!=0{goto d
}
i=l1
o=0
B=j
p=l2
C=g
h:ak=int32(*_u8(a,uint32(h)+6))
al=int32(*_u8(a,uint32(h)+5))
L=ak|al<<8
am= *_i32(a,uint32(l0)+52)
an=int32(*_u8(a,uint32(am)+24))
if an&12==0{goto e
}
if p==0{goto e
}
base.MemoryFill(m,i+e,int32(0),p)
e:if i<=L{goto i
}
u=8
as=i<<(uint(u)%32)|int32(uint32(i&65280)>>(uint(u)%32))
*_u16(a,uint32(B+e))=uint16(as)
v=i+e
*_u8(a,uint32(v)+3)=uint8(p)
at=int32(uint32(p)>>(uint(u)%32))
*_u8(a,uint32(v)+2)=uint8(at)
*_u8(a,uint32(v)+1)=uint8(o)
au=int32(uint32(o)>>(uint(u)%32))
*_u8(a,uint32(v))=uint8(au)
j:av= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=av+l2
d=0
a:m.G0=b+128
return d
f: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=75178
*_i32(a,uint32(b)+32)=8713303
Q=11
Fn22847(m,Q,9158234,b+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
d=Q
goto a
k: *_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=75206
*_i32(a,uint32(b)+64)=8713303
P=11
Fn22847(m,P,9158234,b- -64)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
d=P
goto a
d:f=j
l:q=e+f
U=int32(*_u8(a,uint32(q)))
V=int32(*_u8(a,uint32(q)+1))
c=U<<8|V
if l1<=c{goto m
}
if uint32(f)<uint32(c){f=c
goto l
}
if c!=0{goto n
}
X= *_i32(a,uint32(l0)+52)
Y= *_i32(a,uint32(X)+40)
if 3<Y{s=0
l=g
k=w
n=l2
goto c
}
goto f
c:if f<=j{z=l1
A=n
t=k
goto g
}
ag=int32(*_u8(a,uint32(q)+3))
ah=int32(*_u8(a,uint32(q)+2))
y=ag|ah<<8+f
if y+3<l1{z=l1
A=n
t=k
goto g
}
if l1<y{goto k
}
z=f
A=l-f
t=l1+k-y
g:J=int32(*_u8(a,uint32(h)+7))
if J<t{goto o
}
aj=J-t
*_u8(a,uint32(h)+7)=uint8(aj)
i=z
o=s
B=f
p=A
C=l
goto h
m:Z= *_i32(a,uint32(l0)+52)
G= *_i32(a,uint32(Z)+40)
if G-4<c{goto f
}
if c==0{goto p
}
if g+3<c{s=c
l=g
k=w
n=l2
goto c
}
if c<g{goto q
}
r=c+e
ab=int32(*_u8(a,uint32(r)+2))
ac=int32(*_u8(a,uint32(r)+3))
x=ab<<8|ac+c
if G<x{goto r
}
ae=int32(*_u8(a,uint32(r)+1))
af=int32(*_u8(a,uint32(r)))
s=ae|af<<8
l=x
k=c-g
n=x-l1
goto c
n: *_i32(a,uint32(b)+88)=9116851
*_i32(a,uint32(b)+84)=75173
*_i32(a,uint32(b)+80)=8713303
F=11
Fn22847(m,F,9158234,b+80)
a=m.M
W=m.ExcPending
if W==0{d=F
goto a
}
b:return 0
p:s=0
l=g
k=w
n=l2
goto c
q: *_i32(a,uint32(b)+104)=9116851
*_i32(a,uint32(b)+100)=75190
*_i32(a,uint32(b)+96)=8713303
H=11
Fn22847(m,H,9158234,b+96)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
d=H
goto a
r: *_i32(a,uint32(b)+120)=9116851
*_i32(a,uint32(b)+116)=75193
*_i32(a,uint32(b)+112)=8713303
I=11
Fn22847(m,I,9158234,b+112)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
d=I
goto a
o: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=75212
*_i32(a,uint32(b)+48)=8713303
K=11
Fn22847(m,K,9158234,b+48)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
d=K
goto a
i:if i<L{goto s
}
if B!=j{goto t
}
*_u8(a,uint32(h)+6)=uint8(C)
D=8
aq=int32(uint32(C)>>(uint(D)%32))
*_u8(a,uint32(h)+5)=uint8(aq)
ar=o<<(uint(D)%32)|int32(uint32(o)>>(uint(D)%32))
*_u16(a,uint32(e+j))=uint16(ar)
goto j
s: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=75226
*_i32(a,uint32(b))=8713303
N=11
Fn22847(m,N,9158234,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
d=N
goto a
t: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=75227
*_i32(a,uint32(b)+16)=8713303
O=11
Fn22847(m,O,9158234,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
d=O
goto a
}
func Fn23725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,A,B,f,C,D,r,g,o,p,N,s,O,E,e int32
var P,Q,R,h,S,T,U,i,V,W,X,Y,t,F,Z,aa int32
var ab,u,ac,ad,G,q,v,ae,af,ag,ah,j,H,ai,I,J int32
var aj,d,w,ak,al,am,an,k,x,ao,ap,aq,ar,l,y,as int32
var at,au,av,n,K,aw,ax,z,ay,L int32
_,_,_,_,_,_=P,S,af,al,ap,at
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l4))
switch l1-1{case 0:L=0
goto e
case 1:goto f
default:}
H=int32(*_u8(a,uint32(l0)+19))
if H==0{goto g
}
J=H-1
*_u8(a,uint32(l0)+19)=uint8(J)
aj= *_i32(a,uint32(l0+J&255<<2)+136)
d=aj
h:w= *_i32(a,uint32(b)+108)
ak= *_i32(a,uint32(b)+112)
if ak<=w{goto i
}
*_i32(a,uint32(b)+108)=w+1
an= *_i32(a,uint32(b)+104)
k=an+w*20
*_i32(a,uint32(k)+16)=c
*_i32(a,uint32(k)+12)=l5
*_i32(a,uint32(k)+8)=l3
*_i32(a,uint32(k)+4)=l2
*_i32(a,uint32(k))=64797
j:x= *_i32(a,uint32(b)+108)
ao= *_i32(a,uint32(b)+112)
if ao<=x{goto k
}
*_i32(a,uint32(b)+108)=x+1
ar= *_i32(a,uint32(b)+104)
l=ar+x*20
*_i32(a,uint32(l)+16)=0
*_i32(a,uint32(l)+12)=d
*_i32(a,uint32(l)+8)=c
*_i32(a,uint32(l)+4)=l5
*_i32(a,uint32(l))=99
l:y= *_i32(a,uint32(b)+108)
as= *_i32(a,uint32(b)+112)
if as<=y{goto m
}
*_i32(a,uint32(b)+108)=y+1
av= *_i32(a,uint32(b)+104)
n=av+y*20
*_i32(a,uint32(n)+16)=c
*_i32(a,uint32(n)+12)=l5
*_i32(a,uint32(n)+8)=d
*_i32(a,uint32(n)+4)=l2
*_i32(a,uint32(n))=64908
n:K= *_i32(a,uint32(b)+108)
if 0<K{goto o
}
p:if d==0{goto d
}
z=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(z){goto d
}
ay=z+1
*_u8(a,uint32(l0)+19)=uint8(ay)
*_i32(a,uint32(l0+z<<2)+136)=d
d:L=l2
e:return L
f:A= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=A+c
B= *_i32(a,uint32(b)+108)
f=A+1
if c<=0{goto q
}
C=B+c
D=c-1
r=l4+8
g=0
r:o=g+f
p=g+l5
N= *_i32(a,uint32(r))
s=Fn23081(m,l0,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
E= *_i32(a,uint32(b)+112)
e= *_i32(a,uint32(b)+108)
if g<D{goto s
}
if E<=e{goto t
}
*_i32(a,uint32(b)+108)=e+1
U= *_i32(a,uint32(b)+104)
i=U+e*20
*_i32(a,uint32(i)+16)=0
*_i32(a,uint32(i)+12)=o
*_i32(a,uint32(i)+8)=l3
*_i32(a,uint32(i)+4)=p
*_i32(a,uint32(i))=54
b:V= *_i32(a,uint32(b))
W=int32(*_u8(a,uint32(V)+87))
if W!=0{goto c
}
X= *_i32(a,uint32(b)+104)
Y= *_i32(a,uint32(b)+108)
t=X+Y*20
F=t-19
Z=int32(*_u8(a,uint32(F)))
if Z!=0{goto u
}
if s==0{goto c
}
ab=254
*_u8(a,uint32(F))=uint8(ab)
*_i32(a,uint32(t-4))=s
c:u= *_i32(a,uint32(b)+108)
if 0<u{goto v
}
w:G=g+1
if c!=G{r=r+16
g=G
goto r
}
q=u
v=D
x:ae= *_i32(a,uint32(b)+112)
if ae<=q{goto y
}
*_i32(a,uint32(b)+108)=q+1
ah= *_i32(a,uint32(b)+104)
j=ah+q*20
*_i32(a,uint32(j)+16)=0
*_i32(a,uint32(j)+12)=v
*_i32(a,uint32(j)+8)=f
*_i32(a,uint32(j)+4)=l5
*_i32(a,uint32(j))=82
return f
q:q=B
v=c-1
goto x
a:return 0
s:if!(E<=e){*_i32(a,uint32(b)+108)=e+1
R= *_i32(a,uint32(b)+104)
h=R+e*20
*_i32(a,uint32(h)+16)=0
*_i32(a,uint32(h)+12)=o
*_i32(a,uint32(h)+8)=C
*_i32(a,uint32(h)+4)=p
*_i32(a,uint32(h))=53
goto b
}
P=Fn23055(m,b,53,p,C,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
t:S=Fn23055(m,b,54,p,l3,o)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
u:Fn23046(m,b,t-20,s,-2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
v:ac= *_i32(a,uint32(b)+104)
ad=128
*_u16(a,uint32(ac+u*20-18))=uint16(ad)
goto w
y:af=Fn23055(m,b,82,l5,f,v)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return f
g:ai= *_i32(a,uint32(l0)+48)
I=ai+1
*_i32(a,uint32(l0)+48)=I
d=I
goto h
i:al=Fn23044(m,b,29,l2,l3,l5,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto j
k:ap=Fn23055(m,b,99,l5,c,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto l
m:at=Fn23044(m,b,140,l2,d,l5,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto n
o:aw= *_i32(a,uint32(b)+104)
ax=16
*_u16(a,uint32(aw+K*20-18))=uint16(ax)
goto p
}
func Fn23746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64){a:=m.M
var T,p,C,D,w,q,c,U,f,V,W,X,Y,Z,E,aa int32
var F,G,ab,H,I,r,ac,g,ad,x,ae,af,ag,h,J,K int32
var i,ah,y,ai,aj,L,ak,j,k,N,z,al,b,am,e,s int32
var A,an,t,O,u,ao,P,Q,v,ap,aq,d,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,R,l,aI int32
var B,aJ,aK,aL,n,aM,o,S int32
var aN int64
_,_,_,_,_,_=ae,ai,ap,aC,aE,aJ
T=m.G0
p=T-16
m.G0=p
C=l2+1
D=int32(*_u8(a,uint32(l1)+44))
if C<D{goto i
}
j:m.G0=p+16
return
i:w=C
q=D
k:c=l1+760+w*96
U= *_i32(a,uint32(c)+56)
if U==0{o=q
goto d
}
f= *_i32(a,uint32(c)+84)
V=int32(*_u16(a,uint32(f)+46))
if V!=0{o=q
goto d
}
aN= *_i64(a,uint32(f))
if aN&l4!=0{o=q
goto d
}
W= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=l3
X=int32(*_u8(a,uint32(f)+41))
if X&1!=0{goto l
}
k=int32(*_u16(a,uint32(f)+24))
N=0
z=Fn23747(m,l0,c,N,N,p+12)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b= *_i32(a,uint32(p)+12)
if k==0{goto e
}
if b==0{goto e
}
am= *_i32(a,uint32(l0)+8)
e=k
s=b
A=z
m:an=int32(*_i8(a,uint32(s)))
if an<=65{goto n
}
O=1
if uint32(e)<2{v=O
goto f
}
u=0
o:ao=int32(*_i8(a,uint32(u+(b+k-1))))
if ao<=65{goto p
}
v=e+u
f:ap=Fn23478(m,am,98,A,v,0,s,v)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e:if b==0{goto b
}
d= *_i32(a,uint32(l0))
if d==0{goto g
}
ar= *_i32(a,uint32(d)+356)
if uint32(ar)<=uint32(b){goto h
}
as= *_i32(a,uint32(d)+348)
if uint32(as)<=uint32(b){goto q
}
au= *_i32(a,uint32(d)+352)
if uint32(b)<uint32(au){goto h
}
av= *_i32(a,uint32(d)+336)
*_i32(a,uint32(b))=av
*_i32(a,uint32(d)+336)=b
b:R= *_i32(a,uint32(c)+56)
l= *_i32(a,uint32(l0)+8)
aI= *_i32(a,uint32(l)+112)
B= *_i32(a,uint32(l)+108)
if aI<=B{goto r
}
*_i32(a,uint32(l)+108)=B+1
aL= *_i32(a,uint32(l)+104)
n=aL+B*20
*_i32(a,uint32(n)+16)=k
*_i32(a,uint32(n)+12)=z
*_i32(a,uint32(n)+8)=l3
*_i32(a,uint32(n)+4)=R
*_i32(a,uint32(n))=64834
c: *_i32(a,uint32(c)+12)=W
*_i32(a,uint32(c)+56)=0
aM=int32(*_u8(a,uint32(l1)+44))
o=aM
d:S=w+1
if S<o&255{w=S
q=o
goto k
}
goto j
l:Y= *_i32(a,uint32(f)+52)
Z= *_i32(a,uint32(Y))
E=int32(*_u8(a,uint32(l0)+19))
if E==0{goto s
}
G=E-1
*_u8(a,uint32(l0)+19)=uint8(G)
ab= *_i32(a,uint32(l0+136+G&255<<2))
H=ab
t:I=0
r=Fn23743(m,l0,Z,c,I,I,H)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g= *_i32(a,uint32(l0)+8)
ad= *_i32(a,uint32(g)+112)
x= *_i32(a,uint32(g)+108)
if ad<=x{goto u
}
*_i32(a,uint32(g)+108)=x+1
ag= *_i32(a,uint32(g)+104)
h=ag+x*20
J=0
*_i32(a,uint32(h)+16)=J
*_i32(a,uint32(h)+12)=J
*_i32(a,uint32(h)+8)=l3
*_i32(a,uint32(h)+4)=r
*_i32(a,uint32(h))=13
v:K= *_i32(a,uint32(c)+56)
i= *_i32(a,uint32(l0)+8)
ah= *_i32(a,uint32(i)+112)
y= *_i32(a,uint32(i)+108)
if ah<=y{goto w
}
L=1
*_i32(a,uint32(i)+108)=y+L
ak= *_i32(a,uint32(i)+104)
j=ak+y*20
*_i32(a,uint32(j)+16)=L
*_i32(a,uint32(j)+12)=r
*_i32(a,uint32(j)+8)=l3
*_i32(a,uint32(j)+4)=K
*_i32(a,uint32(j))=64834
goto c
s:aa= *_i32(a,uint32(l0)+48)
F=aa+1
*_i32(a,uint32(l0)+48)=F
H=F
goto t
a:return
u:ae=Fn23055(m,g,13,r,l3,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto v
w:ai=Fn23044(m,i,66,K,l3,r,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
n:t=1
if t<e{e=e-t
s=s+t
A=A+t
goto m
}
goto e
p:P=1
Q=u-P
if 2<e+Q+P{u=Q
goto o
}
v=O
goto f
g:ay= *(*int32)(unsafe.Add(a,_consts[99]))
if ay!=0{goto x
}
y:aG= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aG].(func(*base.Module,int32))(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
h:aw= *_i32(a,uint32(d)+528)
if aw==0{goto g
}
Fn22852(m,d,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
q:at= *_i32(a,uint32(d)+344)
*_i32(a,uint32(b))=at
*_i32(a,uint32(d)+344)=b
goto b
x:az= *(*int32)(unsafe.Add(a,_consts[101]))
aA=m.T0[az].(func(*base.Module,int32)int32)(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=28166848
aD= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aD-aA
aE=28166884
aF= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=aF-1
goto y
r:aJ=Fn23044(m,l,66,R,l3,z,k)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto c
goto c
}
func Fn24756(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var K,aA,b,g,aB,n,L,f,o,N,aC,v,w,x,O,P int32
var Q,R,S,y,p,aD,aE,aF,h,aG,q,aH,T,aI,aJ,aK int32
var aL,aM,U,V,aN,aO,W,X,Y,aP,aQ,Z,aR,aS,aT,aa int32
var aU,z,ab,A,i,B,ac,ad,C,D,ae,af,ag,r,s,j int32
var ah,k,aV,aW,ai,aX,c,aj,ak,aY,al,aZ,t,a0,a1,am int32
var a2,an,a3,a4,a5,a6,ao,a7,a8,ap,E,aq,ar,as,F,a9 int32
var G,u,ba,at,bb,bc,bd,be,bf,au,bg,l,bh,bi,bj,H int32
var bk,bl,bm,I,bn,av,bo,bp,d,e,bq,br,J int32
var aw,ax,bs,bt,bu,ay,az int64
_=bi
K=0
aA=m.G0
b=aA-160
m.G0=b
if l1<K{goto j
}
g=b+128
aB=0
*_u16(a,uint32(g)+24)=uint16(aB)
*_i64(a,uint32(g)+16)= -1
*_i64(a,uint32(g)+8)=8589934592
*_i32(a,uint32(g)+4)=b+152
*_i32(a,uint32(g))=b+144
n=b+32
L=b+48
aw=0
*_i64(a,uint32(n)+8)=aw
*_i64(a,uint32(n))=aw
if L==0{goto k
}
*_i32(a,uint32(n)+8)=10
*_i32(a,uint32(n))=L
k:f=l0+36
o= *_i32(a,uint32(f)+8)
N= *_i32(a,uint32(f)+4)
if uint32(o)<uint32(N){goto l
}
m:P= -1
Q= -1
R=0
n: *_i32(a,uint32(b+28))=Q
*_i32(a,uint32(f)+8)=P
if R!=0{goto o
}
j=K
p:ah=3
k=0
aV=Fn24414(m,l0+340,b+32)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{d=ah
e=k
goto b
}
ai= *_i32(a,uint32(b)+36)
if l3!=0{goto f
}
if ai!=0{goto f
}
F= -1
q:Fn24746(m,l0,0,b+156)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
G= *_i32(a,uint32(b)+156)
if uint32(G)<uint32(l1){goto r
}
u=l1
s:if j==0{goto c
}
ba=int32(*_u8(a,uint32(j)+1075))
if ba&64==0{goto c
}
at= *_i32(a,uint32(j)+2064)
if at!=0{goto t
}
bd= *(*int32)(unsafe.Add(a,_consts[104]))
if bd<=0{goto c
}
u:be= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b))=be
*_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b)+8)=G
Fn24494(m,j,9093106,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
c:au= *_i32(a,uint32(b)+36)
if au!=0{goto v
}
if l3==0{goto w
}
bi=Fn25429(m,base.I64_extend_i32_u(u))
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
d=0
e=k
b:Fn24995(m,b+128)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn24990(m,b+32)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if l2==0{J=d
goto g
}
*_i32(a,uint32(l2))=e
J=d
g:m.G0=b+160
return J
j:J=10
goto g
l:aC= *_i32(a,uint32(f))
v=o
w=aC+o<<3
x=0-o<<6
x:ax= *_i64(a,uint32(w))
if ax!=0{goto y
}
O=v+1
if N!=O{v=O
w=w+8
x=x+ -64
goto x
}
goto m
y:P=v
Q=base.I32_wrap_i64(base.I64_ctz(ax))-x
R=1
goto n
o:S=l0+48
y=l0+16
z:p= *_i32(a,uint32(b)+28)
aD= *_i32(a,uint32(y)+8)
if uint32(p)<uint32(aD){goto A
}
h=0
B:if h!=0{goto C
}
D:q= *_i32(a,uint32(l0)+144)
if q==0{goto d
}
aH=int32(*_u8(a,uint32(q)+1075))
if aH&64==0{goto d
}
T= *_i32(a,uint32(q)+2064)
if T!=0{goto E
}
aK= *(*int32)(unsafe.Add(a,_consts[104]))
if aK<=0{goto d
}
F: *_i32(a,uint32(b)+16)=p
Fn24494(m,q,8443834,b+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d:Fn25177(m,y,p)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
U= *_i32(a,uint32(b)+28)
V=int32(uint32(U)>>6)
aN= *_i32(a,uint32(f)+4)
if uint32(V)<uint32(aN){goto G
}
H:X= *_i32(a,uint32(b)+28)
Y=int32(uint32(X)>>6)
aP= *_i32(a,uint32(S)+4)
if uint32(Y)<uint32(aP){goto I
}
J:aa=0
K:aU= *_i32(a,uint32(b)+28)
z=0
ab= -1
A=aU+1
i=int32(uint32(A)>>6)
B= *_i32(a,uint32(f)+4)
if uint32(B)<=uint32(i){r=ab
s=z
goto e
}
ac= *_i32(a,uint32(f))
bu= *_i64(a,uint32(ac+i<<3))
ay=int64(uint64(bu)>>(uint(base.I64_extend_i32_u(A))%64))
if ay==0{goto L
}
ag=A+base.I32_wrap_i64(base.I64_ctz(ay))
M:r=ag
s=1
e: *_i32(a,uint32(b+28))=r
if s!=0{goto z
}
j=aa
goto p
N:Fn24754(m,h,b+128)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn24991(m,b+32,b+128)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{aa=h
goto K
}
d=3
e=0
goto b
A:aE= *_i32(a,uint32(y))
aF= *_i32(a,uint32(aE+p<<2))
h=aF
goto B
C:aG= *_i32(a,uint32(h))
if aG== -1059136595{goto N
}
goto D
E:aI= *_i32(a,uint32(T)+4)
if aI<=0{goto d
}
aJ= *(*int32)(unsafe.Add(a,_consts[104]))
if 0<aJ{goto F
}
goto d
a:return 0
G:aO= *_i32(a,uint32(f))
W=aO+V<<3
bs= *_i64(a,uint32(W))
*_i64(a,uint32(W))=bs&base.I64_rotl(int64(-2),base.I64_extend_i32_u(U))
goto H
I:aQ= *_i32(a,uint32(S))
Z=aQ+Y<<3
bt= *_i64(a,uint32(Z))
*_i64(a,uint32(Z))=bt&base.I64_rotl(int64(-2),base.I64_extend_i32_u(X))
goto J
O:C=i<<3+ac+8
D=ad<<6
ae=ad+B
P:az= *_i64(a,uint32(C))
if az==0{goto Q
}
ag=base.I32_wrap_i64(base.I64_ctz(az))-D
goto M
L:if i==B-1{r=ab
s=z
goto e
}
ad=i^ -1
goto O
Q:af=ae-1
if af!=0{C=C+8
D=D+ -64
ae=af
goto P
}
r= -1
s=z
goto e
f:aX= *_i32(a,uint32(l0)+468)
c=b+32
aj= *_i32(a,uint32(c)+4)
ak= *_i32(a,uint32(c)+8)
if uint32(aj)<uint32(ak){goto R
}
al=ak+100
aZ= *(*int32)(unsafe.Add(a,_consts[105]))
t=m.T0[aZ].(func(*base.Module,int32,int32)int32)(m,al,8)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if t==0{as=27
goto S
}
a1= *_i32(a,uint32(c)+8)
am=a1<<3
if am!=0{goto T
}
U:an=int32(*_u8(a,uint32(c)+12))
if an&1!=0{goto V
}
ao=an
W: *_i32(a,uint32(c)+8)=al
*_i32(a,uint32(c))=t
a7=ao|1
*_u8(a,uint32(c)+12)=uint8(a7)
a8= *_i32(a,uint32(c)+4)
ap=t
E=a8
X:aq=1
*_i32(a,uint32(c)+4)=E+aq
ar=ap+E<<3
*_u16(a,uint32(ar)+4)=uint16(aq)
*_i32(a,uint32(ar))=aX
as=0
S:if as!=0{d=ah
e=k
goto b
}
F=ai
goto q
R:aY= *_i32(a,uint32(c))
ap=aY
E=aj
goto X
T:a2= *_i32(a,uint32(c))
base.MemoryCopy(m,t,a2,am)
goto U
V:a3= *_i32(a,uint32(c))
a4= *(*int32)(unsafe.Add(a,_consts[106]))
m.T0[a4].(func(*base.Module,int32))(m,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=int32(*_u8(a,uint32(c)+12))
ao=a6
goto W
r:u=G
goto s
t:bb= *_i32(a,uint32(at)+4)
if bb<=0{goto c
}
bc= *(*int32)(unsafe.Add(a,_consts[104]))
if 0<bc{goto u
}
goto c
h:d=0
e=l
goto b
Y:H=0
if F<H{goto h
}
bk= *_i32(a,uint32(b)+32)
bl=int32(*_u8(a,uint32(bk+F<<3)+6))
if bl&1==0{goto Z
}
bm=m.G0
I=bm+ -64
m.G0=I
aa:bn= *_i32(a,uint32(l0+468))
av=Fn14034(m,bn,I,64)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if av==0{goto ab
}
if 0<=av{goto i
}
bp= *(*int32)(unsafe.Add(a,_consts[107]))
if bp==27{goto i
}
ab:m.G0=I- -64
d=H
e=l-1
goto b
v:bg= *_i32(a,uint32(b)+32)
l=Fn24987(m,bg,au,base.I64_extend_i32_u(u))
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if l<0{goto ac
}
if l!=0{goto Y
}
goto h
ac:d=12
e=k
goto b
w:d=0
e=k
goto b
Z:d=H
e=l
goto b
i:goto aa
}
func Fn25893(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,aP,b,ac,aQ,f,ad,k,t,ae,u,af,v,F,ag,ah int32
var ai,G,aj,l,n,g,H,w,ak,I,J,o,K,x,L,N int32
var al,aR,aS,am,p,O,an,q,ao,P,ap,y,aT,aq,aU,h int32
var ar,z,Q,R,as,at,au,av,A,S,r,T,aw,ax,U,B int32
var V,ay,s,az,W,aA,X,aV,aW,c,d,i,C,Y,Z,D int32
var aB,aC,aD,aX,j,aE,aF,aG,aH,aI,aJ,aK,E,aL,aM,aN int32
var aO,aY,aZ,aa int32
var ab int64
e=0
aP=m.G0
b=aP-256
m.G0=b
if l1!=0{goto m
}
aQ=0
*_u8(a,uint32(l2))=uint8(aQ)
aa=e
c:m.G0=b+256
return aa
a:L=0
N=base.B2i32(x!=L)&K
*_u8(a,uint32(I-N))=uint8(L)
al=x-N
if al==L{aa=e
goto c
}
aR=int32(*_u8(a,uint32(J)))
if aR!=0{goto n
}
if o!=0{goto o
}
am=32
p:if N!=0{goto q
}
p=o
r:if p==0{goto d
}
if b!=0{goto s
}
t:aq=0
aU=m.G0
h=aU-32
ab=0
*_i64(a,uint32(h)+16)=ab
*_i64(a,uint32(h)+8)=ab
*_i64(a,uint32(h))=ab
ar=p>>31
z=p^ar-ar
Q=aq
R=h+23
as=1
at=aq
u:au=0
if base.B2i32(z==au)&base.B2i32(as<=Q)==au{goto v
}
r=R
T=at
w:if 0<=p{U=r
B=T
goto e
}
if uint32(r)<=uint32(h){U=r
B=T
goto e
}
aw=45
ax=r-1
*_u8(a,uint32(ax))=uint8(aw)
U=ax
B=aw
e:V=b+32
if V!=0{goto x
}
y:aW=m.G0
c=aW-192
m.G0=c
d=0
i=9577290
z:C=int32(*_u8(a,uint32(i)))
if C!=0{goto A
}
aM=d
B:aN=0
*_u8(a,uint32(aM+c))=uint8(aN)
if l0==aN{goto f
}
aO= *_i32(a,uint32(l0)+180)
if aO==0{goto f
}
m.T0[aO].(func(*base.Module,int32,int32))(m,l0,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto g
}
h:m.G0=c+192
d:aa=al
goto c
C:f=l2
ad=l1
k=e
t=ac
ae=1
u=e
D:af=255
v=t&af
F=base.B2i32(uint32(v)<161)&base.B2i32(uint32((t-127)&af)<162)
if F==0{goto E
}
if ae==0{goto F
}
if k!=0{goto G
}
aj=v
H:l=f
n=aj
g=u
H=1
i:w=ad+1
ak=int32(*_u8(a,uint32(w)))
if ak==0{I=l
J=w
o=n
K=F
x=g
goto a
}
if uint32(g)<79{f=l
ad=w
k=n
t=ak
ae=H
u=g
goto D
}
I=l
J=w
o=n
K=F
x=g
goto a
m:ac=int32(*_u8(a,uint32(l1)))
if ac!=0{goto C
}
I=l2
J=l1
o=e
K=1
x=e
goto a
E: *_u8(a,uint32(f))=uint8(t)
ag=1
l=f+ag
n=k
g=u+ag
H=0
goto i
F:ah=32
*_u8(a,uint32(f))=uint8(ah)
if v==ah{goto I
}
ai=v
J:G=1
l=f+G
n=ai
g=u+G
H=G
goto i
I:ai=k
goto J
G:aj=k
goto H
n:Fn25808(m,l0,9040920)
a=m.M
aS=m.ExcPending
if aS==0{goto d
}
g:return 0
o:am=o
goto p
q:p=am
goto r
s:O=0
if l1==O{y=O
goto b
}
an=int32(*_u8(a,uint32(l1)))
if an==0{y=O
goto b
}
q=0
ao=an
K: *_u8(a,uint32(q+b))=uint8(ao)
P=q+1
ap=int32(*_u8(a,uint32(q+(l1+1))))
if ap==0{y=P
goto b
}
if uint32(q)<30{q=P
ao=ap
goto K
}
y=P
b:aT=0
*_u8(a,uint32(y+b))=uint8(aT)
goto t
v:av=1
A=R-av
S=int32(*_u8(a,uint32(z&15)+uint32(_consts[108])))
*_u8(a,uint32(A))=uint8(S)
if uint32(h)<uint32(A){z=int32(uint32(z)>>4)
Q=Q+av
R=A
as=2
at=S
goto u
}
r=A
T=S
goto w
x:ay=0
if B==ay{X=ay
goto j
}
s=0
az=B
L: *_u8(a,uint32(s+V))=uint8(az)
W=s+1
aA=int32(*_u8(a,uint32(s+(U+1))))
if aA==0{X=W
goto j
}
if uint32(s)<30{s=W
az=aA
goto L
}
X=W
j:aV=0
*_u8(a,uint32(X+V))=uint8(aV)
goto y
A:if b==0{Z=C
goto k
}
if C!=64{Z=C
goto k
}
Y=int32(*_u8(a,uint32(i)+1))
if Y!=0{goto M
}
Z=64
k:aI=i
aJ=Z
N: *_u8(a,uint32(d+c))=uint8(aJ)
aK=1
E=d+aK
aL=aI+aK
O:if uint32(E)<191{d=E
i=aL
goto z
}
aM=E
goto B
M:D= -1
aB=b-32
P:aC=D+1
aD=aB+32
if D==8{goto Q
}
aX=int32(*_u8(a,uint32(D)+uint32(_consts[109])))
if aX!=Y{D=aC
aB=aD
goto P
}
Q:if 7<uint32(aC){aI=i+1
aJ=Y
goto N
}
j=0
R:aE=int32(*_u8(a,uint32(j+aD)))
if aE==0{goto l
}
if 31<uint32(j){goto l
}
*_u8(a,uint32(j+(d+c)))=uint8(aE)
aF=191
aG=j+1
if d+aG!=aF{j=aG
goto R
}
aH=aF
S:E=aH
aL=i+2
goto O
T:aH=j+d
goto S
l:goto T
f:Fn25809(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto g
}
goto h
goto h
}
func Fn25963(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,ae,b,af,ag,x,ah,ai,y,aj,n,ak,al,f,k,am int32
var an,z,ao,d,ap,aq,ar,as,at,au,av,A,aw,ax,B,ay int32
var az,aA,aB,C,D,E,aC,F,aD,aE,G,aF,aG,aH,aI,g int32
var h,H,aJ,o,aK,l,aL,I,aM,aN,aO,p,i,J,j,K int32
var L,e,N,O,aP,aQ,P,aR,aS,aT,aU,aV,aW,q,r,Q int32
var R,s,S,T,aX,aY,U,V,t,aZ,a0,W,a1,a2,X,a3 int32
var u,Y,a4,a5,Z,v,aa,a6,a7,ab,ac,ad,c int32
var a8,a9 int64
w=0
ae=m.G0
b=ae-96
m.G0=b
af= *_i32(a,uint32(l1)+8)
if af==1684632167{goto g
}
ac= *_i32(a,uint32(l1)+8)
ad=825259617
*_i32(a,uint32(l4))=base.B2i32(ac==ad)
if ac!=ad{c=29
goto a
}
h:c=0
a:m.G0=b+96
return c
d: *_i32(a,uint32(l4))=0
c=18
goto a
g:if l2!=0{goto i
}
W=29
a1= *_i32(a,uint32(l3))
if a1==0{c=W
goto a
}
a2= *_i32(a,uint32(l3)+4)
if a2==0{c=W
goto a
}
X= *_i32(a,uint32(l1)+4)
a3= *_i32(a,uint32(X)+8)
u=a3
Y=X
j:if u==0{goto d
}
a4= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(Y))
Z=u
v=a5
k:aa= *_i32(a,uint32(v))
a6= *_i32(a,uint32(aa)+152)
if a4==a6{goto l
}
e:ab=Z-1
if ab!=0{Z=ab
v=v+4
goto k
}
goto d
i:ag= *_i32(a,uint32(l0)+400)
x=0
ah= *_i32(a,uint32(l0)+404)
ai= *_i32(a,uint32(ah)+292)
y=Fn25966(m,l1,ag,b+52,x,x,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if y!=0{c=y
goto a
}
n= *_i32(a,uint32(l0)+32)
ak= *_i32(a,uint32(l0)+28)
al= *_i32(a,uint32(l0)+404)
f= *_i32(a,uint32(al)+292)
a8= *_i64(a,uint32(b)+52)
*_i64(a,uint32(b)+68)=a8
k=b+76
*_i32(a,uint32(k)+16)=9160584
*_i32(a,uint32(k)+12)=f
*_i64(a,uint32(k)+4)=0
*_i32(a,uint32(k))=b+68
am=Fn26001(m,b+76,b+67,1)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if am==0{goto m
}
z=int32(*_u8(a,uint32(b)+67))
if z!=0{goto n
}
d=9
ap=Fn26001(m,b+76,b+66,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap==0{c=d
goto a
}
ar=Fn26001(m,b+76,b+65,1)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if ar==0{c=d
goto a
}
at=Fn26001(m,b+76,b- -64,1)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at==0{c=d
goto a
}
av=int32(*_u8(a,uint32(b)+65))
A=1
*_i32(a,uint32(l3))=av+A
aw=int32(*_u8(a,uint32(b)+64))
*_i32(a,uint32(l3)+4)=aw+A
ax=int32(*_u8(a,uint32(b)+66))
B=ax<<4&16
if B==0{goto o
}
E=B+16
if E!=32{goto p
}
F=l3+8
aD=Fn26004(m,b+76,F)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
if aD==0{c=d
goto a
}
G=l3+12
aF=Fn26004(m,b+76,G)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if aF==0{c=d
goto a
}
aH= *_i32(a,uint32(G))
aI= *_i32(a,uint32(F))
g=aI
h=aH
q:if g!=0{goto r
}
H=h
s: *_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b))=g
Fn25952(m,f,9157739,b)
a=m.M
aJ=m.ExcPending
if aJ==0{c=18
goto a
}
b:return 0
m:c=9
goto a
n: *_i32(a,uint32(b)+48)=z
Fn25952(m,f,9157022,b+48)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
c=25
goto a
o:ay=Fn26003(m,b+76,b+62)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay==0{c=d
goto a
}
aA=Fn26003(m,b+76,b+60)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA==0{c=d
goto a
}
C=int32(*_u16(a,uint32(b)+62))
*_i32(a,uint32(l3)+8)=C
D=int32(*_u16(a,uint32(b)+60))
*_i32(a,uint32(l3)+12)=D
g=C
h=D
goto q
p: *_i32(a,uint32(b)+32)=E
Fn25952(m,f,9157561,b+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
c=18
goto a
t:o=1
aK=base.I32_div_u_s(ak,h)
if uint32(aK)<uint32(g){l=o
goto c
}
if n!=0{goto u
}
v:l=0
c:if l!=0{goto w
}
I=b+76
aM= *_i32(a,uint32(I))
aN= *_i32(a,uint32(aM)+4)
aO= *_i32(a,uint32(I)+4)
if aN-aO!=0{c=d
goto a
}
p= *_i32(a,uint32(l1)+4)
i= *_i32(a,uint32(p)+8)
if i==0{goto x
}
J=i&3
j= *_i32(a,uint32(l1))
K= *_i32(a,uint32(p))
L=0
if 4<=uint32(i){goto y
}
Q=L
R=w
z:s=K+R<<2
S=Q
T=J
A:aX= *_i32(a,uint32(s))
aY= *_i32(a,uint32(aX)+152)
U=S+base.B2i32(aY==j)
V=T-1
if V!=0{s=s+4
S=U
T=V
goto A
}
t=U
f:aZ= *_i32(a,uint32(l3)+4)
a0= *_i32(a,uint32(l3))
if t==aZ*a0{u=i
Y=p
goto j
}
c=18
goto a
r:if h!=0{goto t
}
H=0
goto s
u:if uint32(n)<uint32(g){l=o
goto c
}
if uint32(n)<uint32(h){l=o
goto c
}
goto v
w:a9= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+16)=a9
Fn25952(m,f,9157787,b+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
c=25
goto a
x:t=0
goto f
y:e=K
N=L
O=w
B:aP= *_i32(a,uint32(e))
aQ= *_i32(a,uint32(aP)+152)
P=4
aR= *_i32(a,uint32(e+P))
aS= *_i32(a,uint32(aR)+152)
aT= *_i32(a,uint32(e+8))
aU= *_i32(a,uint32(aT)+152)
aV= *_i32(a,uint32(e+12))
aW= *_i32(a,uint32(aV)+152)
q=N+base.B2i32(aQ==j)+base.B2i32(aS==j)+base.B2i32(aU==j)+base.B2i32(aW==j)
r=O+P
if i&-4!=r{e=e+16
N=q
O=r
goto B
}
if J==0{t=q
goto f
}
Q=q
R=r
goto z
C: *_i32(a,uint32(l4))=1
goto h
l:a7= *_i32(a,uint32(aa)+8)
if a7==825259617{goto C
}
goto e
goto e
}
func Fn25966(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,V,b,z,W,A,X,Y,B,Z,aa,ab,C,ac,h,d int32
var ad,ae,af,ag,f,p,D,q,j,ah,ai,i,r,s,aj,k int32
var l,ak,t,al,am,an,E,F,n,u,g,G,ao,v,w,e int32
var H,ap,aq,I,J,ar,as,at,au,av,K,aw,L,ax,ay,az int32
var aA,x,aB,N,aC,aD,O,y,P,aE,aF,aG,Q,aH,aI,c int32
var R,S,T,U int64
o=0
V=m.G0
b=V-160
m.G0=b
z= *_i32(a,uint32(l0)+124)
if z==o{goto e
}
W= *_i32(a,uint32(l0)+136)
if W!=0{goto e
}
A= *_i32(a,uint32(l0)+128)
if uint32(A)<=uint32(l3){goto m
}
*_i32(a,uint32(l2)+4)=A-l3
*_i32(a,uint32(l2))=l3+z
c=0
a:m.G0=b+160
return c
c:c=20
goto a
e:B= *_i32(a,uint32(l0)+116)
if B==0{goto n
}
ab= *_i32(a,uint32(l0)+16)
if ab!=0{goto o
}
h=0
p:d= *_i32(a,uint32(l0)+12)
R= *_i64(a,uint32(l1)+16)
if R==0{goto f
}
if uint64(base.I64_extend_i32_u(d))<=uint64(R){goto f
}
ad= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=ad
Fn25952(m,l5,9334859,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto c
m:X= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+144)=X
Fn25952(m,l5,8506949,b+144)
a=m.M
Y=m.ExcPending
if Y==0{goto c
}
b:return 0
n:Z= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=Z
Fn25952(m,l5,8535740,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto c
g:aH= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+36)=Q
*_i32(a,uint32(b)+32)=aH
Fn25952(m,l5,8582687,b+32)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
goto c
h: *_i32(a,uint32(l2)+4)=q
aF= *_i32(a,uint32(l0)+124)
*_i32(a,uint32(l2))=aF+l3
aG= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+136)=base.B2i32(aG!=j)
c=0
goto a
i:n=j
u=0
g=o
G=o
q:ao= *_i32(a,uint32(l0)+108)
v=ao+u
w= *_i32(a,uint32(v+8))
if uint32(w)<uint32(n){goto r
}
e=n
s:if h!=0{goto t
}
T= *_i64(a,uint32(v))
U= *_i64(a,uint32(l1)+16)
if U==0{goto j
}
if uint64(T)<=uint64(U){goto j
}
at= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+48)=at
Fn25952(m,l5,9334787,b+48)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
c=9
goto a
k:E=1
*_i32(a,uint32(l0)+136)=E
F=E
goto i
u:am= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+128)=am
Fn25952(m,l5,9003206,b+128)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
c=3
goto a
o:C= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(C)+36)
if ac==0{goto u
}
h=C+32
goto p
f:if uint32(d)<=uint32(l3){goto v
}
f=l0+124
p=d-l3
if uint32(l4)<uint32(p){goto w
}
D=p
x:if l4!=0{goto y
}
q=p
z:j=q+l3
if B==1{goto A
}
B:ai= *_i32(a,uint32(f)+4)
if d!=ai{goto C
}
D:t=0
E:if t!=0{c=t
goto a
}
*_i64(a,uint32(l0)+132)=4294967297
al= *_i32(a,uint32(l0)+116)
if al!=0{F=0
goto i
}
if j==0{goto h
}
Q=j
goto g
v:af= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+112)=af
Fn25952(m,l5,8506949,b+112)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto c
w:D=l4
goto x
y:q=D
goto z
A:if h!=0{goto k
}
ah= *_i32(a,uint32(l1)+24)
if ah!=0{goto k
}
goto B
C:if d==0{goto F
}
i=Fn25953(m,d)
a=m.M
if i==0{goto G
}
r= *_i32(a,uint32(f)+4)
if r==0{k=d
l=i
goto d
}
if uint32(r)<uint32(d){goto H
}
s=d
I:if s==0{k=d
l=i
goto d
}
aj= *_i32(a,uint32(f))
base.MemoryCopy(m,i,aj,s)
k=d
l=i
d:ak= *_i32(a,uint32(f))
Fn38023(m,ak)
a=m.M
*_i32(a,uint32(f)+4)=k
*_i32(a,uint32(f))=l
goto D
F:k=0
l=0
goto d
G:t=26
goto E
H:s=r
goto I
J:Q=y
goto g
r:e=w
goto s
l:if F!=0{goto K
}
x=29
aB= *_i32(a,uint32(l0)+132)
if aB==0{c=x
goto a
}
N= *_i32(a,uint32(l0)+128)
if uint32(N)<=uint32(g){c=x
goto a
}
if uint32(N-g)<uint32(e){c=x
goto a
}
if e!=0{goto L
}
M:O=e+g
N:y=n-e
if y==0{goto h
}
P=G+1
aE= *_i32(a,uint32(l0)+116)
if uint32(P)<uint32(aE){n=y
u=u+16
g=O
G=P
goto q
}
goto J
O: *_i32(a,uint32(b)+156)=J
az= *_i32(a,uint32(h))
*_i32(a,uint32(b)+152)=az+I
goto l
t:S= *_i64(a,uint32(v))
H= *_i32(a,uint32(h)+4)
if uint64(base.I64_extend_i32_u(H))<uint64(S){goto P
}
I=base.I32_wrap_i64(S)
J=H-I
if uint32(w)<=uint32(J){goto O
}
ar= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+96)=ar
Fn25952(m,l5,8670292,b+96)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
c=9
goto a
P:ap= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+80)=ap
Fn25952(m,l5,8670237,b+80)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
c=9
goto a
j:av= *_i32(a,uint32(l1)+4)
K=m.T0[av].(func(*base.Module,int32,int32,int64,int32,int32)int32)(m,l1,0,T,e,b+152)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if K!=0{c=K
goto a
}
L= *_i32(a,uint32(b)+156)
if e==L{goto l
}
ax= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+72)=L
*_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+64)=ax
Fn25952(m,l5,8581553,b- -64)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
goto c
K: *_i32(a,uint32(l0)+128)=e
aA= *_i32(a,uint32(b)+152)
*_i32(a,uint32(l0)+124)=aA
O=g
goto N
L:aC= *_i32(a,uint32(f))
aD= *_i32(a,uint32(b)+152)
base.MemoryCopy(m,aC+g,aD,e)
goto M
}
func Fn29210(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32){a:=m.M
var ae,af,ag,o,D,p,q,r,s,t,e,b,c,ah,E,F int32
var j,u,ai,v,aj,f,ak,al,am,w,an,ao,ap,aq,ar,as int32
var G,H,I,J,K,at,L,N,O,P,Q,au,k,x,R,av int32
var S,aw,ax,g,ay,az,aA,aB,aC,y,h,T,aD,aE,U,aF int32
var aG,aH,aI,V,aJ,W,X,aK,Y,z,A,Z,aL,aa,aM,d int32
var aN,aO,i,aP,l,ab,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,B,C,ac,a1,ad,a2,a3,n,a4,a5,a6 int32
ae=m.G0
af=m.G4
if ae-af<65536{base.Wasm_trap_unreachable()
for{}
}else{ag=m.G0
m.G0=ag-32
o=l2+1752
D=l2+12268
p=l2+6010
q=l2+5760
r=l2+752
s=l2+7268
t=l2+500
e=l2+250
b=l5
c=l14
for{ah= *_i32(a,uint32(l2)+2756)
E=l6-b
if base.B2i32(c<=ah)&base.B2i32(2<E)==0{break
}
aA= *_i32(a,uint32(l8))
aB=6
*_u8(a,uint32(l2+aA))=uint8(aB)
aC= *_i32(a,uint32(l8))
y=2
h=base.I32_div_s(b+(l6-1),y)
T=h-b
*_u8(a,uint32(e+aC))=uint8(T)
aD= *_i32(a,uint32(l8))
aE= *_i32(a,uint32(l7))
*_u8(a,uint32(t+aD))=uint8(aE)
U= *_i32(a,uint32(l8))
aF= *_i32(a,uint32(l13))
aG=int32(*_u8(a,uint32(U+e)))
*_i32(a,uint32(s+U<<(uint(y)%32)))=aF+aG
aH= *_i32(a,uint32(l8))
*_i32(a,uint32(r+aH<<(uint(y)%32)))=c
aI= *_i32(a,uint32(l8))
V=1
*_u8(a,uint32(q+aI))=uint8(V)
aJ= *_i32(a,uint32(l8))
*_u8(a,uint32(p+aJ))=uint8(V)
if l11==0{}else{W= *_i32(a,uint32(l9))
if W<2{}else{if l10<W{}else{X= *_i32(a,uint32(l8))
aK=int32(*_u8(a,uint32(e+X)))
if uint32(aK)<=6{Y=2
*_i32(a,uint32(D+X<<(uint(Y)%32)))=Y
}else{}
*_i32(a,uint32(l9))=1
}
}
}
z= *_i32(a,uint32(l7))
A= *_i32(a,uint32(l8))
Z= *_i32(a,uint32(l2+A<<2)+uint32(_consts[110]))
if 0<Z{if Z!=1{aL= *_i32(a,uint32(l12))
aa=aL
}else{*_i32(a,uint32(l12))=z
aa=z
}
aM=int32(*_u8(a,uint32(l2+A+250)))
*_i32(a,uint32(l2+A<<2)+uint32(_consts[111]))=z+aM-aa
}else{}
d=0
aN=Fn29419(m,l0,l1,l3,l4,h,l6-h,T,d,d,d,l15)
a=m.M
aO= *_i32(a,uint32(l8))
i=2
*_i32(a,uint32(o+aO<<(uint(i)%32)))=aN
aP= *_i32(a,uint32(l8))
l=1
*_i32(a,uint32(l8))=aP+l
ab=c+l
Fn29210(m,l0,l1,l2,l3,l4,b,h,l7,l8,l9,l10,l11,l12,l13,ab,l15)
a=m.M
aQ= *_i32(a,uint32(l8))
aR=5
*_u8(a,uint32(l2+aQ))=uint8(aR)
aS= *_i32(a,uint32(l8))
*_u8(a,uint32(e+aS))=uint8(d)
aT= *_i32(a,uint32(l8))
aU= *_i32(a,uint32(l7))
*_u8(a,uint32(t+aT))=uint8(aU)
aV= *_i32(a,uint32(l8))
aW= *_i32(a,uint32(l13))
*_i32(a,uint32(s+aV<<(uint(i)%32)))=aW
aX= *_i32(a,uint32(l8))
*_i32(a,uint32(o+aX<<(uint(i)%32)))=d
aY= *_i32(a,uint32(l8))
*_i32(a,uint32(r+aY<<(uint(i)%32)))=c
aZ= *_i32(a,uint32(l8))
*_u8(a,uint32(q+aZ))=uint8(l)
a0= *_i32(a,uint32(l8))
*_u8(a,uint32(p+a0))=uint8(l)
B= *_i32(a,uint32(l7))
C= *_i32(a,uint32(l8))
ac= *_i32(a,uint32(l2+C<<(uint(i)%32))+uint32(_consts[110]))
if d<ac{if ac!=1{a1= *_i32(a,uint32(l12))
ad=a1
}else{*_i32(a,uint32(l12))=B
ad=B
}
a2=int32(*_u8(a,uint32(l2+C+250)))
*_i32(a,uint32(l2+C<<2)+uint32(_consts[111]))=B+a2-ad
}else{}
a3= *_i32(a,uint32(l8))
n=1
*_i32(a,uint32(l8))=a3+n
a4= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=a4+n
a5= *_i32(a,uint32(l13))
*_i32(a,uint32(l13))=a5+n
b=h+n
c=ab
continue
break
}
if l6<b{F=b
}else{F=l6
}
j=b
u=E
for{if j==F{break
}
ai= *_i32(a,uint32(l8))
v=1
*_u8(a,uint32(l2+ai))=uint8(v)
aj= *_i32(a,uint32(l8))
f=0
*_u8(a,uint32(e+aj))=uint8(f)
ak= *_i32(a,uint32(l8))
al= *_i32(a,uint32(l7))
*_u8(a,uint32(t+ak))=uint8(al)
am= *_i32(a,uint32(l8))
w=2
an= *_i32(a,uint32(l13))
*_i32(a,uint32(s+am<<(uint(w)%32)))=an
ao= *_i32(a,uint32(l8))
*_i32(a,uint32(r+ao<<(uint(w)%32)))=6
ap=Fn29419(m,l0,l1,l3,l4,j,u,f,f,f,f,l15)
a=m.M
aq= *_i32(a,uint32(l8))
*_i32(a,uint32(o+aq<<(uint(w)%32)))=ap
ar= *_i32(a,uint32(l8))
*_u8(a,uint32(q+ar))=uint8(v)
as= *_i32(a,uint32(l8))
*_u8(a,uint32(p+as))=uint8(v)
G= *_i32(a,uint32(l2)+2752)
if c<G{H=G
}else{H=c
}
*_i32(a,uint32(l2)+2752)=H
I= *_i32(a,uint32(l8))
if l11!=0{J=2
K=1
at= *_i32(a,uint32(l9))
if K<at{L=J
}else{L=K
}
*_i32(a,uint32(D+I<<(uint(J)%32)))=L
N=1
O= *_i32(a,uint32(l9))
if l10<=O{P=N
}else{P=O+N
}
*_i32(a,uint32(l9))=P
Q= *_i32(a,uint32(l8))
au=1
*_u8(a,uint32(l2+13268+Q))=uint8(au)
k=Q
}else{k=I
}
x= *_i32(a,uint32(l7))
R= *_i32(a,uint32(l2+k<<2)+uint32(_consts[110]))
if 0<R{if R!=1{av= *_i32(a,uint32(l12))
S=av
}else{*_i32(a,uint32(l12))=x
S=x
}
aw=int32(*_u8(a,uint32(l2+k+250)))
*_i32(a,uint32(l2+k<<2)+uint32(_consts[111]))=x+aw-S
}else{}
ax= *_i32(a,uint32(l8))
g=1
*_i32(a,uint32(l8))=ax+g
ay= *_i32(a,uint32(l7))
*_i32(a,uint32(l7))=ay+g
az= *_i32(a,uint32(l13))
*_i32(a,uint32(l13))=az+g
j=j+g
u=u-g
continue
break
}
a6=m.G0
m.G0=a6+32
return
}
}
func Fn29475(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var L,j,N,c,O,d,P,b,e,k,r,Q,s,f,t,R int32
var u,l,v,S,g,w,x,y,T,z,n,o,A,U,V,W int32
var X,B,C,p,Y,Z,D,E,F,h,aa,ab,G,H,I,i int32
var ac,ad int32
var ae,J,as,at,au,av,aw,af,ag,ah,ai,aj,ax,ay,az,aA int64
var q,ak,al,am,an,K,ao,aB,aC,aD,aE,aF,aG,ap,aH,aI int64
var aJ,aK,aL int64
var aq,ar float64
L=0
j=3
N=l0<<(uint(j)%32)
c=l2<<(uint(j)%32)
O=L-c
d=l0-1
P=l2*d
b=L
e=l1
k=l1+c
c:if d==b{goto d
}
g=d
w=l1+l2*(l0-2)<<(uint(j)%32)
x=l1+P<<(uint(j)%32)
e:if g<=b{goto f
}
y=3
T=b<<(uint(y)%32)
z=g-1
af= *_i64(a,uint32(T+(l1+z*l2<<(uint(y)%32))))
ag=63
ah=af>>(uint(ag)%64)
ai= *_i64(a,uint32(l1+l2*g<<(uint(y)%32)+T))
aj=ai>>(uint(ag)%64)
if uint64(ai^aj-aj)<=uint64(af^ah-ah){goto g
}
n=w
o=x
A=l0
h:if A!=0{goto i
}
V=3
W=l3+g<<(uint(V)%32)
az= *_i64(a,uint32(W))
X=l3+z<<(uint(V)%32)
aA= *_i64(a,uint32(X))
*_i64(a,uint32(W))=aA
*_i64(a,uint32(X))=az
g:g=z
w=w+O
x=x+O
goto e
j:return 0
a:goto j
d:r=3
Q=l0<<(uint(r)%32)
s=0
f=d
t=l1+(Q+P<<(uint(r)%32))
k:if f<0{goto l
}
R=3
u=f<<(uint(R)%32)
ae= *_i64(a,uint32(u+(l1+l2*f<<(uint(R)%32))))
if ae==0{goto a
}
l=s
J=0
v=t
m:if l!=0{goto n
}
av= *_i64(a,uint32(l3+u))
aw=base.I64_div_s((av-J)<<16,ae)
*_i64(a,uint32(l4+u))=aw
s=s-8
f=f-1
t=(l2^-1)<<(uint(r)%32)+t
goto k
l:return 1
n:as= *_i64(a,uint32(l+(l4+Q)))
at= *_i64(a,uint32(v))
au=base.I64_div_s(as*at,int64(65536))
S=8
l=l+S
J=au+J
v=v+S
goto m
f:B=l0
q=0
C=e
o:if B!=0{goto p
}
p=b<<3
Y=l3+p
Z=l1+l2*b<<3+p
if uint64(q)<4194304{goto q
}
G=k
H=b
r:if d==H{goto b
}
ap= *_i64(a,uint32(Z))
if ap==0{goto a
}
I=H+1
aH= *_i64(a,uint32(l1+I*l2<<3+p))
aq=base.F64_convert_i64_s(aH)
ar=base.F64_convert_i64_s(ap)
i=0
s:if i==N{goto t
}
ad=i+G
aK= *_i64(a,uint32(ad))
aL= *_i64(a,uint32(i+e))
*_i64(a,uint32(ad))=aK-base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(aq,base.F64_convert_i64_s(aL)),ar))
i=i+8
goto s
i:ax= *_i64(a,uint32(o))
ay= *_i64(a,uint32(n))
*_i64(a,uint32(o))=ay
*_i64(a,uint32(n))=ax
U=8
n=n+U
o=o+U
A=A-1
goto h
p:ak= *_i64(a,uint32(C))
al=ak>>63
am=ak^al-al
if uint64(q)<uint64(am){goto u
}
an=q
v:B=B-1
q=an
C=C+8
goto o
u:an=am
goto v
b:b=b+1
e=e+c
k=c+k
goto c
q:D=k
E=b
w:if E==d{goto b
}
K= *_i64(a,uint32(Z))
if K==0{goto a
}
F=E+1
ao= *_i64(a,uint32(l1+F*l2<<3+p))
h=0
x:if h!=N{ab=h+D
aE= *_i64(a,uint32(ab))
aF= *_i64(a,uint32(h+e))
aG=base.I64_div_s(aF*ao,K)
*_i64(a,uint32(ab))=aE-aG
h=h+8
goto x
}
aa=l3+F<<3
aB= *_i64(a,uint32(aa))
aC= *_i64(a,uint32(Y))
aD=base.I64_div_s(aC*ao,K)
*_i64(a,uint32(aa))=aB-aD
D=D+c
E=F
goto w
t:ac=l3+I<<3
aI= *_i64(a,uint32(ac))
aJ= *_i64(a,uint32(Y))
*_i64(a,uint32(ac))=aI-base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(aq,base.F64_convert_i64_s(aJ)),ar))
G=G+c
H=I
goto r
}
func Fn30271(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,c,l,b,n,o,p,q,r,s,t,u,d,v,w,x int32
var y,z,A,B,C,D,e,E,F,G,H,I,J,K,L,N int32
var f,O,P,Q,R,S,T,U,V,W,g,X,Y,Z,aa,ab int32
var ac,ad,ae,af,h,ag,ah,ai,aj,ak,al,am,an,ao,i,ap int32
var aq,ar,as,at,au,av,aw,ax,j,ay,az,aA,aB,aC,aD,aE int32
var aF int32
k= *_i32(a,uint32(l0))
c=k+l1
l=int32(*_u8(a,uint32(c)))
b=128
*_i32(a,uint32(l2))=l-b
n=int32(*_u8(a,uint32(c)+1))
*_i32(a,uint32(l2)+4)=n-b
o=int32(*_u8(a,uint32(c)+2))
*_i32(a,uint32(l2)+8)=o-b
p=int32(*_u8(a,uint32(c)+3))
*_i32(a,uint32(l2)+12)=p-b
q=int32(*_u8(a,uint32(c)+4))
*_i32(a,uint32(l2)+16)=q-b
r=int32(*_u8(a,uint32(c)+5))
*_i32(a,uint32(l2)+20)=r-b
s=int32(*_u8(a,uint32(c)+6))
*_i32(a,uint32(l2)+24)=s-b
t=int32(*_u8(a,uint32(c)+7))
*_i32(a,uint32(l2)+28)=t-b
u= *_i32(a,uint32(l0)+4)
d=u+l1
v=int32(*_u8(a,uint32(d)))
*_i32(a,uint32(l2)+32)=v-b
w=int32(*_u8(a,uint32(d)+1))
*_i32(a,uint32(l2)+36)=w-b
x=int32(*_u8(a,uint32(d)+2))
*_i32(a,uint32(l2)+40)=x-b
y=int32(*_u8(a,uint32(d)+3))
*_i32(a,uint32(l2)+44)=y-b
z=int32(*_u8(a,uint32(d)+4))
*_i32(a,uint32(l2)+48)=z-b
A=int32(*_u8(a,uint32(d)+5))
*_i32(a,uint32(l2)+52)=A-b
B=int32(*_u8(a,uint32(d)+6))
*_i32(a,uint32(l2)+56)=B-b
C=int32(*_u8(a,uint32(d)+7))
*_i32(a,uint32(l2)+60)=C-b
D= *_i32(a,uint32(l0)+8)
e=D+l1
E=int32(*_u8(a,uint32(e)))
*_i32(a,uint32(l2)+64)=E-b
F=int32(*_u8(a,uint32(e)+1))
*_i32(a,uint32(l2)+68)=F-b
G=int32(*_u8(a,uint32(e)+2))
*_i32(a,uint32(l2)+72)=G-b
H=int32(*_u8(a,uint32(e)+3))
*_i32(a,uint32(l2)+76)=H-b
I=int32(*_u8(a,uint32(e)+4))
*_i32(a,uint32(l2)+80)=I-b
J=int32(*_u8(a,uint32(e)+5))
*_i32(a,uint32(l2)+84)=J-b
K=int32(*_u8(a,uint32(e)+6))
*_i32(a,uint32(l2)+88)=K-b
L=int32(*_u8(a,uint32(e)+7))
*_i32(a,uint32(l2)+92)=L-b
N= *_i32(a,uint32(l0)+12)
f=N+l1
O=int32(*_u8(a,uint32(f)))
*_i32(a,uint32(l2)+96)=O-b
P=int32(*_u8(a,uint32(f)+1))
*_i32(a,uint32(l2)+100)=P-b
Q=int32(*_u8(a,uint32(f)+2))
*_i32(a,uint32(l2)+104)=Q-b
R=int32(*_u8(a,uint32(f)+3))
*_i32(a,uint32(l2)+108)=R-b
S=int32(*_u8(a,uint32(f)+4))
*_i32(a,uint32(l2)+112)=S-b
T=int32(*_u8(a,uint32(f)+5))
*_i32(a,uint32(l2)+116)=T-b
U=int32(*_u8(a,uint32(f)+6))
*_i32(a,uint32(l2)+120)=U-b
V=int32(*_u8(a,uint32(f)+7))
*_i32(a,uint32(l2)+124)=V-b
W= *_i32(a,uint32(l0)+16)
g=W+l1
X=int32(*_u8(a,uint32(g)))
*_i32(a,uint32(l2)+128)=X-b
Y=int32(*_u8(a,uint32(g)+1))
*_i32(a,uint32(l2)+132)=Y-b
Z=int32(*_u8(a,uint32(g)+2))
*_i32(a,uint32(l2)+136)=Z-b
aa=int32(*_u8(a,uint32(g)+3))
*_i32(a,uint32(l2)+140)=aa-b
ab=int32(*_u8(a,uint32(g)+4))
*_i32(a,uint32(l2)+144)=ab-b
ac=int32(*_u8(a,uint32(g)+5))
*_i32(a,uint32(l2)+148)=ac-b
ad=int32(*_u8(a,uint32(g)+6))
*_i32(a,uint32(l2)+152)=ad-b
ae=int32(*_u8(a,uint32(g)+7))
*_i32(a,uint32(l2)+156)=ae-b
af= *_i32(a,uint32(l0)+20)
h=af+l1
ag=int32(*_u8(a,uint32(h)))
*_i32(a,uint32(l2)+160)=ag-b
ah=int32(*_u8(a,uint32(h)+1))
*_i32(a,uint32(l2)+164)=ah-b
ai=int32(*_u8(a,uint32(h)+2))
*_i32(a,uint32(l2)+168)=ai-b
aj=int32(*_u8(a,uint32(h)+3))
*_i32(a,uint32(l2)+172)=aj-b
ak=int32(*_u8(a,uint32(h)+4))
*_i32(a,uint32(l2)+176)=ak-b
al=int32(*_u8(a,uint32(h)+5))
*_i32(a,uint32(l2)+180)=al-b
am=int32(*_u8(a,uint32(h)+6))
*_i32(a,uint32(l2)+184)=am-b
an=int32(*_u8(a,uint32(h)+7))
*_i32(a,uint32(l2)+188)=an-b
ao= *_i32(a,uint32(l0)+24)
i=ao+l1
ap=int32(*_u8(a,uint32(i)))
*_i32(a,uint32(l2)+192)=ap-b
aq=int32(*_u8(a,uint32(i)+1))
*_i32(a,uint32(l2)+196)=aq-b
ar=int32(*_u8(a,uint32(i)+2))
*_i32(a,uint32(l2)+200)=ar-b
as=int32(*_u8(a,uint32(i)+3))
*_i32(a,uint32(l2)+204)=as-b
at=int32(*_u8(a,uint32(i)+4))
*_i32(a,uint32(l2)+208)=at-b
au=int32(*_u8(a,uint32(i)+5))
*_i32(a,uint32(l2)+212)=au-b
av=int32(*_u8(a,uint32(i)+6))
*_i32(a,uint32(l2)+216)=av-b
aw=int32(*_u8(a,uint32(i)+7))
*_i32(a,uint32(l2)+220)=aw-b
ax= *_i32(a,uint32(l0)+28)
j=ax+l1
ay=int32(*_u8(a,uint32(j)))
*_i32(a,uint32(l2)+224)=ay-b
az=int32(*_u8(a,uint32(j)+1))
*_i32(a,uint32(l2)+228)=az-b
aA=int32(*_u8(a,uint32(j)+2))
*_i32(a,uint32(l2)+232)=aA-b
aB=int32(*_u8(a,uint32(j)+3))
*_i32(a,uint32(l2)+236)=aB-b
aC=int32(*_u8(a,uint32(j)+4))
*_i32(a,uint32(l2)+240)=aC-b
aD=int32(*_u8(a,uint32(j)+5))
*_i32(a,uint32(l2)+244)=aD-b
aE=int32(*_u8(a,uint32(j)+6))
*_i32(a,uint32(l2)+248)=aE-b
aF=int32(*_u8(a,uint32(j)+7))
*_i32(a,uint32(l2)+252)=aF-b
return
}
func Fn30277(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,l,d,n,b,o,p,q,r,s,t,u,v,e,w,x int32
var y,z,A,B,C,D,E,f,F,G,H,I,J,K,L,N int32
var O,g,P,Q,R,S,T,U,V,W,X,h,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,i,ah,ai,aj,ak,al,am,an,ao,ap,j int32
var aq,ar,as,at,au,av,aw,ax,ay,k,az,aA,aB,aC,aD,aE int32
var aF,aG int32
c=l1<<1
l= *_i32(a,uint32(l0))
d=c+l
n=int32(*_i16(a,uint32(d)))
b=2048
*_i32(a,uint32(l2))=n-b
o=int32(*_i16(a,uint32(d)+2))
*_i32(a,uint32(l2)+4)=o-b
p=int32(*_i16(a,uint32(d)+4))
*_i32(a,uint32(l2)+8)=p-b
q=int32(*_i16(a,uint32(d)+6))
*_i32(a,uint32(l2)+12)=q-b
r=int32(*_i16(a,uint32(d)+8))
*_i32(a,uint32(l2)+16)=r-b
s=int32(*_i16(a,uint32(d)+10))
*_i32(a,uint32(l2)+20)=s-b
t=int32(*_i16(a,uint32(d)+12))
*_i32(a,uint32(l2)+24)=t-b
u=int32(*_i16(a,uint32(d)+14))
*_i32(a,uint32(l2)+28)=u-b
v= *_i32(a,uint32(l0)+4)
e=v+c
w=int32(*_i16(a,uint32(e)))
*_i32(a,uint32(l2)+32)=w-b
x=int32(*_i16(a,uint32(e)+2))
*_i32(a,uint32(l2)+36)=x-b
y=int32(*_i16(a,uint32(e)+4))
*_i32(a,uint32(l2)+40)=y-b
z=int32(*_i16(a,uint32(e)+6))
*_i32(a,uint32(l2)+44)=z-b
A=int32(*_i16(a,uint32(e)+8))
*_i32(a,uint32(l2)+48)=A-b
B=int32(*_i16(a,uint32(e)+10))
*_i32(a,uint32(l2)+52)=B-b
C=int32(*_i16(a,uint32(e)+12))
*_i32(a,uint32(l2)+56)=C-b
D=int32(*_i16(a,uint32(e)+14))
*_i32(a,uint32(l2)+60)=D-b
E= *_i32(a,uint32(l0)+8)
f=E+c
F=int32(*_i16(a,uint32(f)))
*_i32(a,uint32(l2)+64)=F-b
G=int32(*_i16(a,uint32(f)+2))
*_i32(a,uint32(l2)+68)=G-b
H=int32(*_i16(a,uint32(f)+4))
*_i32(a,uint32(l2)+72)=H-b
I=int32(*_i16(a,uint32(f)+6))
*_i32(a,uint32(l2)+76)=I-b
J=int32(*_i16(a,uint32(f)+8))
*_i32(a,uint32(l2)+80)=J-b
K=int32(*_i16(a,uint32(f)+10))
*_i32(a,uint32(l2)+84)=K-b
L=int32(*_i16(a,uint32(f)+12))
*_i32(a,uint32(l2)+88)=L-b
N=int32(*_i16(a,uint32(f)+14))
*_i32(a,uint32(l2)+92)=N-b
O= *_i32(a,uint32(l0)+12)
g=O+c
P=int32(*_i16(a,uint32(g)))
*_i32(a,uint32(l2)+96)=P-b
Q=int32(*_i16(a,uint32(g)+2))
*_i32(a,uint32(l2)+100)=Q-b
R=int32(*_i16(a,uint32(g)+4))
*_i32(a,uint32(l2)+104)=R-b
S=int32(*_i16(a,uint32(g)+6))
*_i32(a,uint32(l2)+108)=S-b
T=int32(*_i16(a,uint32(g)+8))
*_i32(a,uint32(l2)+112)=T-b
U=int32(*_i16(a,uint32(g)+10))
*_i32(a,uint32(l2)+116)=U-b
V=int32(*_i16(a,uint32(g)+12))
*_i32(a,uint32(l2)+120)=V-b
W=int32(*_i16(a,uint32(g)+14))
*_i32(a,uint32(l2)+124)=W-b
X= *_i32(a,uint32(l0)+16)
h=X+c
Y=int32(*_i16(a,uint32(h)))
*_i32(a,uint32(l2)+128)=Y-b
Z=int32(*_i16(a,uint32(h)+2))
*_i32(a,uint32(l2)+132)=Z-b
aa=int32(*_i16(a,uint32(h)+4))
*_i32(a,uint32(l2)+136)=aa-b
ab=int32(*_i16(a,uint32(h)+6))
*_i32(a,uint32(l2)+140)=ab-b
ac=int32(*_i16(a,uint32(h)+8))
*_i32(a,uint32(l2)+144)=ac-b
ad=int32(*_i16(a,uint32(h)+10))
*_i32(a,uint32(l2)+148)=ad-b
ae=int32(*_i16(a,uint32(h)+12))
*_i32(a,uint32(l2)+152)=ae-b
af=int32(*_i16(a,uint32(h)+14))
*_i32(a,uint32(l2)+156)=af-b
ag= *_i32(a,uint32(l0)+20)
i=ag+c
ah=int32(*_i16(a,uint32(i)))
*_i32(a,uint32(l2)+160)=ah-b
ai=int32(*_i16(a,uint32(i)+2))
*_i32(a,uint32(l2)+164)=ai-b
aj=int32(*_i16(a,uint32(i)+4))
*_i32(a,uint32(l2)+168)=aj-b
ak=int32(*_i16(a,uint32(i)+6))
*_i32(a,uint32(l2)+172)=ak-b
al=int32(*_i16(a,uint32(i)+8))
*_i32(a,uint32(l2)+176)=al-b
am=int32(*_i16(a,uint32(i)+10))
*_i32(a,uint32(l2)+180)=am-b
an=int32(*_i16(a,uint32(i)+12))
*_i32(a,uint32(l2)+184)=an-b
ao=int32(*_i16(a,uint32(i)+14))
*_i32(a,uint32(l2)+188)=ao-b
ap= *_i32(a,uint32(l0)+24)
j=ap+c
aq=int32(*_i16(a,uint32(j)))
*_i32(a,uint32(l2)+192)=aq-b
ar=int32(*_i16(a,uint32(j)+2))
*_i32(a,uint32(l2)+196)=ar-b
as=int32(*_i16(a,uint32(j)+4))
*_i32(a,uint32(l2)+200)=as-b
at=int32(*_i16(a,uint32(j)+6))
*_i32(a,uint32(l2)+204)=at-b
au=int32(*_i16(a,uint32(j)+8))
*_i32(a,uint32(l2)+208)=au-b
av=int32(*_i16(a,uint32(j)+10))
*_i32(a,uint32(l2)+212)=av-b
aw=int32(*_i16(a,uint32(j)+12))
*_i32(a,uint32(l2)+216)=aw-b
ax=int32(*_i16(a,uint32(j)+14))
*_i32(a,uint32(l2)+220)=ax-b
ay= *_i32(a,uint32(l0)+28)
k=ay+c
az=int32(*_i16(a,uint32(k)))
*_i32(a,uint32(l2)+224)=az-b
aA=int32(*_i16(a,uint32(k)+2))
*_i32(a,uint32(l2)+228)=aA-b
aB=int32(*_i16(a,uint32(k)+4))
*_i32(a,uint32(l2)+232)=aB-b
aC=int32(*_i16(a,uint32(k)+6))
*_i32(a,uint32(l2)+236)=aC-b
aD=int32(*_i16(a,uint32(k)+8))
*_i32(a,uint32(l2)+240)=aD-b
aE=int32(*_i16(a,uint32(k)+10))
*_i32(a,uint32(l2)+244)=aE-b
aF=int32(*_i16(a,uint32(k)+12))
*_i32(a,uint32(l2)+248)=aF-b
aG=int32(*_i16(a,uint32(k)+14))
*_i32(a,uint32(l2)+252)=aG-b
return
}
func Fn30293(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,ak,al,am,b,an,w,I,ao,J,ap,K,aq,ar,x,L int32
var as,y,N,at,au,av,O,P,aw,ax,Q,ay,R,S,az,z int32
var T,e,f,q,U,aA,g,j,h,d,r,s,A,t,V,B int32
var k,W,aB,X,aC,aD,C,Y,aE,Z,D,E,aa,ab,ac,aF int32
var F,ad,c,i,u,ae,af,G,l,H,ag,ah,ai,n,o,p int32
var aj,aG,aH int32
v=0
ak=m.G0
al=m.G4
if ak-al<65536{goto d
}
am=m.G0
m.G0=am-32
b= *_i32(a,uint32(l0)+364)
if l1==0{goto e
}
*_i32(a,uint32(b)+16)=19158
*_i32(a,uint32(b)+8)=19159
ar= *_i32(a,uint32(l0)+244)
if ar<=0{goto a
}
x=l0+248
L=v
f:as= *_i32(a,uint32(x))
y= *_i32(a,uint32(as)+20)
if 4<=uint32(y){goto g
}
h:O=b+92+y<<2
P= *_i32(a,uint32(O))
if P==0{goto i
}
R=P
j:base.MemoryFill(m,R,int32(0),int32(1028))
S=L+1
az= *_i32(a,uint32(l0)+244)
if S<az{x=x+4
L=S
goto f
}
a:z=0
T= *_i32(a,uint32(l0)+272)
if z<T{goto k
}
aj=z
l: *_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+188)=aj
*_i32(a,uint32(b)+32)=0
aG= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(b)+28)=aG
aH=m.G0
m.G0=aH+32
return
d:base.Wasm_trap_unreachable()
for{}
e: *_i32(a,uint32(b)+16)=19156
*_i32(a,uint32(b)+8)=19157
an= *_i32(a,uint32(l0)+244)
if an<=0{goto a
}
w=l0+248
I=v
m:ao= *_i32(a,uint32(w))
J= *_i32(a,uint32(ao)+20)
Fn30279(m,l0,1,J,b+36+J<<2)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
K=I+1
aq= *_i32(a,uint32(l0)+244)
if K<aq{w=w+4
I=K
goto m
}
goto a
b:return
g:N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+24)=y
*_i32(a,uint32(N)+20)=50
at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(at))
m.T0[au].(func(*base.Module,int32))(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
goto h
i:aw= *_i32(a,uint32(l0)+4)
ax= *_i32(a,uint32(aw))
Q=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1028)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(O))=Q
R=Q
goto j
k:e=z
f=v
q=T
n:U=2
aA= *_i32(a,uint32(l0+276+f<<(uint(U)%32)))
g= *_i32(a,uint32(l0+248+aA<<(uint(U)%32)))
j= *_i32(a,uint32(g)+56)
if j<=0{n=e
o=f
p=q
goto c
}
h= *_i32(a,uint32(g)+4)
d= *_i32(a,uint32(g)+52)
if 0<d{goto o
}
F=j&3
ad=0
if 4<=uint32(j){goto p
}
af=ad
G=e
q:l=b+200+G*12
H=af
ag=F
r: *_i32(a,uint32(l))=d
*_i32(a,uint32(l-4))=H
*_i32(a,uint32(l-8))=h
ah=1
ai=ag-ah
if ai!=0{l=l+12
H=H+ah
ag=ai
goto r
}
n=F+G
o=f
p=q
c:if o<p{e=n
f=o
q=p
goto n
}
aj=n
goto l
o:r=d
s=e
A=0
t=f
V=j
s:B=b+192+s*12
*_i32(a,uint32(B)+8)=r
*_i32(a,uint32(B)+4)=A
*_i32(a,uint32(B))=h
if 0<r{goto t
}
Z=r
D=t
E=V
u:aa=1
ab=s+aa
ac=A+aa
if ac<E{r=Z
s=ab
A=ac
t=D
V=E
goto s
}
aF= *_i32(a,uint32(l0)+272)
n=ab
o=D
p=aF
goto c
t:k=b+312+t<<2
W=0
v: *_i32(a,uint32(k))=s
aB= *_i32(a,uint32(g)+20)
X=aB<<2
aC= *_i32(a,uint32(b+36+X))
*_i32(a,uint32(k-260))=aC
aD= *_i32(a,uint32(X+(b+92)))
*_i32(a,uint32(k-204))=aD
C=W+1
Y= *_i32(a,uint32(g)+52)
if C<Y{k=k+4
W=C
goto v
}
aE= *_i32(a,uint32(g)+56)
Z=Y
D=C+t
E=aE
goto u
p:c=b+e*12
i=ad
w: *_i32(a,uint32(c+236))=d
*_i32(a,uint32(c+232))=i+3
*_i32(a,uint32(c+228))=h
*_i32(a,uint32(c+224))=d
*_i32(a,uint32(c+220))=i+2
*_i32(a,uint32(c+216))=h
*_i32(a,uint32(c+212))=d
*_i32(a,uint32(c+208))=i+1
*_i32(a,uint32(c+204))=h
*_i32(a,uint32(c+200))=d
*_i32(a,uint32(c+196))=i
*_i32(a,uint32(c+192))=h
u=i+4
if u!=j&2147483644{c=c+48
i=u
goto w
}
ae=u+e
if F==0{n=ae
o=f
p=q
goto c
}
af=u
G=ae
goto q
}
func Fn30525(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ac,ad,ae,b,af,ag,ah,ai,aj,ak,al,w,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,x,ax,ay,y,l,az,aA,aB,i int32
var g,aC,aD,aE,n,z,o,p,A,aF,q,r,s,B,C,D int32
var E,F,d,G,c,H,I,t,J,u,K,L,N,aG,aH,aI int32
var aJ,aK,aL,aM,aN,j,aO,O,P,aP,Q,aQ,aR,v,k,aS int32
var aT,h,R,S,aU,aV,T,U,V,e,f,W,aW,aX,aY,aZ int32
var X,Y,Z,aa,ab,a0,a1 int32
ac=m.G0
ad=m.G4
if ac-ad<65536{goto i
}
ae=m.G0
m.G0=ae-32
b= *_i32(a,uint32(l0)+424)
af= *_i32(a,uint32(b)+56)
if af==0{goto j
}
k:an= *_i32(a,uint32(b)+76)
switch an{case 0:goto c
case 1:goto d
case 2:goto l
default:}
a:a1=m.G0
m.G0=a1+32
return
i:base.Wasm_trap_unreachable()
for{}
j:ag= *_i32(a,uint32(b)+72)
ah= *_i32(a,uint32(b+ag<<2- -64))
ai= *_i32(a,uint32(l0)+428)
aj= *_i32(a,uint32(ai)+12)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,l0,ah)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak==0{goto a
}
w=1
*_i32(a,uint32(b)+56)=w
am= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=am+w
goto k
b:return
d:aG= *_i32(a,uint32(b)+72)
aH= *_i32(a,uint32(b+aG<<2- -64))
aI= *_i32(a,uint32(b)+80)
aJ= *_i32(a,uint32(l0)+432)
aK= *_i32(a,uint32(aJ)+4)
m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,aH,b+60,aI,l1,l2,l3)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
aM= *_i32(a,uint32(b)+60)
aN= *_i32(a,uint32(b)+80)
if uint32(aM)<uint32(aN){goto a
}
j= *_i32(a,uint32(l0)+316)
aO= *_i32(a,uint32(b)+84)
if aO!=1{goto e
}
O= *_i32(a,uint32(l0)+36)
if O<=0{goto e
}
P=j<<2
aP= *_i32(a,uint32(l0)+216)
Q= *_i32(a,uint32(l0)+424)
aQ= *_i32(a,uint32(Q)+68)
aR= *_i32(a,uint32(Q)+64)
v=0
k=aP
m:aS= *_i32(a,uint32(k)+36)
aT= *_i32(a,uint32(k)+12)
h=base.I32_div_s(aS*aT,j)
if 0<h{goto n
}
f:Z=v+1
if Z!=O{v=Z
k=k+84
goto m
}
e: *_i32(a,uint32(b)+56)=0
aa=2
*_i32(a,uint32(b)+76)=aa
*_i32(a,uint32(b)+80)=j+aa
ab=1
*_i32(a,uint32(b)+60)=j+ab
a0= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=a0^ab
goto a
c: *_i32(a,uint32(b)+60)=0
x= *_i32(a,uint32(l0)+316)
*_i32(a,uint32(b)+80)=x-1
ax= *_i32(a,uint32(b)+84)
ay= *_i32(a,uint32(l0)+320)
if ax!=ay{goto g
}
y= *_i32(a,uint32(l0)+36)
if y<=0{goto g
}
l= *_i32(a,uint32(l0)+424)
az= *_i32(a,uint32(l)+72)
aA= *_i32(a,uint32(l+az<<2- -64))
aB= *_i32(a,uint32(l0)+216)
i=0
g=aB
o:aC= *_i32(a,uint32(g)+44)
aD= *_i32(a,uint32(g)+36)
aE= *_i32(a,uint32(g)+12)
n=aD*aE
z=base.I32_rem_u_s(aC,n)
if z!=0{goto p
}
o=n
q:p=base.I32_div_s(n,x)
if i==0{goto r
}
s:if p<=0{goto h
}
q=1
r=p<<(uint(q)%32)
if r<=q{goto t
}
s=r
u:B=s&7
C=2
D= *_i32(a,uint32(aA+i<<(uint(C)%32)))
E=o<<(uint(C)%32)
F=D+E
d= *_i32(a,uint32(F-4))
G=0
if 8<=r{goto v
}
J=G
w:u=D+(E+J<<2)
K=B
x: *_i32(a,uint32(u))=d
L=K-1
if L!=0{u=u+4
K=L
goto x
}
h:N=i+1
if N!=y{i=N
g=g+84
goto o
}
g: *_i32(a,uint32(b)+76)=1
goto d
l:ao= *_i32(a,uint32(b)+72)
ap= *_i32(a,uint32(b+ao<<2- -64))
aq= *_i32(a,uint32(b)+80)
ar= *_i32(a,uint32(l0)+432)
as= *_i32(a,uint32(ar)+4)
m.T0[as].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,ap,b+60,aq,l1,l2,l3)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(b)+60)
av= *_i32(a,uint32(b)+80)
if uint32(au)<uint32(av){goto a
}
*_i32(a,uint32(b)+76)=0
aw= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(aw){goto a
}
goto c
p:o=z
goto q
r:A=1
aF=base.I32_div_s(o-A,p)
*_i32(a,uint32(l)+80)=aF+A
goto s
t:s=q
goto u
v:c=F
H=G
y: *_i32(a,uint32(c))=d
*_i32(a,uint32(c+28))=d
*_i32(a,uint32(c+24))=d
*_i32(a,uint32(c+20))=d
*_i32(a,uint32(c+16))=d
*_i32(a,uint32(c+12))=d
I=8
*_i32(a,uint32(c+I))=d
*_i32(a,uint32(c+4))=d
t=H+I
if s&2147483640!=t{c=c+32
H=t
goto y
}
if B==0{goto h
}
J=t
goto w
n:R=2
S=v<<(uint(R)%32)
aU= *_i32(a,uint32(aQ+S))
aV= *_i32(a,uint32(S+aR))
T=h*(P+4)
U=h*(P+8)
V=0-h<<(uint(R)%32)
e=aU
f=aV
W=h
z:aW= *_i32(a,uint32(f+T))
*_i32(a,uint32(f+V))=aW
aX= *_i32(a,uint32(e+T))
*_i32(a,uint32(e+V))=aX
aY= *_i32(a,uint32(f))
*_i32(a,uint32(f+U))=aY
aZ= *_i32(a,uint32(e))
*_i32(a,uint32(e+U))=aZ
X=4
Y=W-1
if Y!=0{e=e+X
f=f+X
W=Y
goto z
}
goto f
goto f
}
func Fn30529(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ac,ad,ae,b,af,ag,ah,ai,aj,ak,al,w,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,x,ax,ay,y,l,az,aA,aB,i int32
var g,aC,aD,aE,n,z,o,p,A,aF,q,r,s,B,C,D int32
var E,F,d,G,c,H,I,t,J,u,K,L,N,aG,aH,aI int32
var aJ,aK,aL,aM,aN,j,aO,O,P,aP,Q,aQ,aR,v,k,aS int32
var aT,h,R,S,aU,aV,T,U,V,e,f,W,aW,aX,aY,aZ int32
var X,Y,Z,aa,ab,a0,a1 int32
ac=m.G0
ad=m.G4
if ac-ad<65536{goto i
}
ae=m.G0
m.G0=ae-32
b= *_i32(a,uint32(l0)+424)
af= *_i32(a,uint32(b)+56)
if af==0{goto j
}
k:an= *_i32(a,uint32(b)+76)
switch an{case 0:goto c
case 1:goto d
case 2:goto l
default:}
a:a1=m.G0
m.G0=a1+32
return
i:base.Wasm_trap_unreachable()
for{}
j:ag= *_i32(a,uint32(b)+72)
ah= *_i32(a,uint32(b+ag<<2- -64))
ai= *_i32(a,uint32(l0)+428)
aj= *_i32(a,uint32(ai)+16)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,l0,ah)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak==0{goto a
}
w=1
*_i32(a,uint32(b)+56)=w
am= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=am+w
goto k
b:return
d:aG= *_i32(a,uint32(b)+72)
aH= *_i32(a,uint32(b+aG<<2- -64))
aI= *_i32(a,uint32(b)+80)
aJ= *_i32(a,uint32(l0)+432)
aK= *_i32(a,uint32(aJ)+8)
m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,aH,b+60,aI,l1,l2,l3)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
aM= *_i32(a,uint32(b)+60)
aN= *_i32(a,uint32(b)+80)
if uint32(aM)<uint32(aN){goto a
}
j= *_i32(a,uint32(l0)+316)
aO= *_i32(a,uint32(b)+84)
if aO!=1{goto e
}
O= *_i32(a,uint32(l0)+36)
if O<=0{goto e
}
P=j<<2
aP= *_i32(a,uint32(l0)+216)
Q= *_i32(a,uint32(l0)+424)
aQ= *_i32(a,uint32(Q)+68)
aR= *_i32(a,uint32(Q)+64)
v=0
k=aP
m:aS= *_i32(a,uint32(k)+36)
aT= *_i32(a,uint32(k)+12)
h=base.I32_div_s(aS*aT,j)
if 0<h{goto n
}
f:Z=v+1
if Z!=O{v=Z
k=k+84
goto m
}
e: *_i32(a,uint32(b)+56)=0
aa=2
*_i32(a,uint32(b)+76)=aa
*_i32(a,uint32(b)+80)=j+aa
ab=1
*_i32(a,uint32(b)+60)=j+ab
a0= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=a0^ab
goto a
c: *_i32(a,uint32(b)+60)=0
x= *_i32(a,uint32(l0)+316)
*_i32(a,uint32(b)+80)=x-1
ax= *_i32(a,uint32(b)+84)
ay= *_i32(a,uint32(l0)+320)
if ax!=ay{goto g
}
y= *_i32(a,uint32(l0)+36)
if y<=0{goto g
}
l= *_i32(a,uint32(l0)+424)
az= *_i32(a,uint32(l)+72)
aA= *_i32(a,uint32(l+az<<2- -64))
aB= *_i32(a,uint32(l0)+216)
i=0
g=aB
o:aC= *_i32(a,uint32(g)+44)
aD= *_i32(a,uint32(g)+36)
aE= *_i32(a,uint32(g)+12)
n=aD*aE
z=base.I32_rem_u_s(aC,n)
if z!=0{goto p
}
o=n
q:p=base.I32_div_s(n,x)
if i==0{goto r
}
s:if p<=0{goto h
}
q=1
r=p<<(uint(q)%32)
if r<=q{goto t
}
s=r
u:B=s&7
C=2
D= *_i32(a,uint32(aA+i<<(uint(C)%32)))
E=o<<(uint(C)%32)
F=D+E
d= *_i32(a,uint32(F-4))
G=0
if 8<=r{goto v
}
J=G
w:u=D+(E+J<<2)
K=B
x: *_i32(a,uint32(u))=d
L=K-1
if L!=0{u=u+4
K=L
goto x
}
h:N=i+1
if N!=y{i=N
g=g+84
goto o
}
g: *_i32(a,uint32(b)+76)=1
goto d
l:ao= *_i32(a,uint32(b)+72)
ap= *_i32(a,uint32(b+ao<<2- -64))
aq= *_i32(a,uint32(b)+80)
ar= *_i32(a,uint32(l0)+432)
as= *_i32(a,uint32(ar)+8)
m.T0[as].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,ap,b+60,aq,l1,l2,l3)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(b)+60)
av= *_i32(a,uint32(b)+80)
if uint32(au)<uint32(av){goto a
}
*_i32(a,uint32(b)+76)=0
aw= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(aw){goto a
}
goto c
p:o=z
goto q
r:A=1
aF=base.I32_div_s(o-A,p)
*_i32(a,uint32(l)+80)=aF+A
goto s
t:s=q
goto u
v:c=F
H=G
y: *_i32(a,uint32(c))=d
*_i32(a,uint32(c+28))=d
*_i32(a,uint32(c+24))=d
*_i32(a,uint32(c+20))=d
*_i32(a,uint32(c+16))=d
*_i32(a,uint32(c+12))=d
I=8
*_i32(a,uint32(c+I))=d
*_i32(a,uint32(c+4))=d
t=H+I
if s&2147483640!=t{c=c+32
H=t
goto y
}
if B==0{goto h
}
J=t
goto w
n:R=2
S=v<<(uint(R)%32)
aU= *_i32(a,uint32(aQ+S))
aV= *_i32(a,uint32(S+aR))
T=h*(P+4)
U=h*(P+8)
V=0-h<<(uint(R)%32)
e=aU
f=aV
W=h
z:aW= *_i32(a,uint32(f+T))
*_i32(a,uint32(f+V))=aW
aX= *_i32(a,uint32(e+T))
*_i32(a,uint32(e+V))=aX
aY= *_i32(a,uint32(f))
*_i32(a,uint32(f+U))=aY
aZ= *_i32(a,uint32(e))
*_i32(a,uint32(e+U))=aZ
X=4
Y=W-1
if Y!=0{e=e+X
f=f+X
W=Y
goto z
}
goto f
goto f
}
func Fn30533(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ac,ad,ae,b,af,ag,ah,ai,aj,ak,al,w,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,x,ax,ay,y,l,az,aA,aB,i int32
var g,aC,aD,aE,n,z,o,p,A,aF,q,r,s,B,C,D int32
var E,F,d,G,c,H,I,t,J,u,K,L,N,aG,aH,aI int32
var aJ,aK,aL,aM,aN,j,aO,O,P,aP,Q,aQ,aR,v,k,aS int32
var aT,h,R,S,aU,aV,T,U,V,e,f,W,aW,aX,aY,aZ int32
var X,Y,Z,aa,ab,a0,a1 int32
ac=m.G0
ad=m.G4
if ac-ad<65536{goto i
}
ae=m.G0
m.G0=ae-32
b= *_i32(a,uint32(l0)+424)
af= *_i32(a,uint32(b)+56)
if af==0{goto j
}
k:an= *_i32(a,uint32(b)+76)
switch an{case 0:goto c
case 1:goto d
case 2:goto l
default:}
a:a1=m.G0
m.G0=a1+32
return
i:base.Wasm_trap_unreachable()
for{}
j:ag= *_i32(a,uint32(b)+72)
ah= *_i32(a,uint32(b+ag<<2- -64))
ai= *_i32(a,uint32(l0)+428)
aj= *_i32(a,uint32(ai)+20)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,l0,ah)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak==0{goto a
}
w=1
*_i32(a,uint32(b)+56)=w
am= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+84)=am+w
goto k
b:return
d:aG= *_i32(a,uint32(b)+72)
aH= *_i32(a,uint32(b+aG<<2- -64))
aI= *_i32(a,uint32(b)+80)
aJ= *_i32(a,uint32(l0)+432)
aK= *_i32(a,uint32(aJ)+12)
m.T0[aK].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,aH,b+60,aI,l1,l2,l3)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
aM= *_i32(a,uint32(b)+60)
aN= *_i32(a,uint32(b)+80)
if uint32(aM)<uint32(aN){goto a
}
j= *_i32(a,uint32(l0)+316)
aO= *_i32(a,uint32(b)+84)
if aO!=1{goto e
}
O= *_i32(a,uint32(l0)+36)
if O<=0{goto e
}
P=j<<2
aP= *_i32(a,uint32(l0)+216)
Q= *_i32(a,uint32(l0)+424)
aQ= *_i32(a,uint32(Q)+68)
aR= *_i32(a,uint32(Q)+64)
v=0
k=aP
m:aS= *_i32(a,uint32(k)+36)
aT= *_i32(a,uint32(k)+12)
h=base.I32_div_s(aS*aT,j)
if 0<h{goto n
}
f:Z=v+1
if Z!=O{v=Z
k=k+84
goto m
}
e: *_i32(a,uint32(b)+56)=0
aa=2
*_i32(a,uint32(b)+76)=aa
*_i32(a,uint32(b)+80)=j+aa
ab=1
*_i32(a,uint32(b)+60)=j+ab
a0= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+72)=a0^ab
goto a
c: *_i32(a,uint32(b)+60)=0
x= *_i32(a,uint32(l0)+316)
*_i32(a,uint32(b)+80)=x-1
ax= *_i32(a,uint32(b)+84)
ay= *_i32(a,uint32(l0)+320)
if ax!=ay{goto g
}
y= *_i32(a,uint32(l0)+36)
if y<=0{goto g
}
l= *_i32(a,uint32(l0)+424)
az= *_i32(a,uint32(l)+72)
aA= *_i32(a,uint32(l+az<<2- -64))
aB= *_i32(a,uint32(l0)+216)
i=0
g=aB
o:aC= *_i32(a,uint32(g)+44)
aD= *_i32(a,uint32(g)+36)
aE= *_i32(a,uint32(g)+12)
n=aD*aE
z=base.I32_rem_u_s(aC,n)
if z!=0{goto p
}
o=n
q:p=base.I32_div_s(n,x)
if i==0{goto r
}
s:if p<=0{goto h
}
q=1
r=p<<(uint(q)%32)
if r<=q{goto t
}
s=r
u:B=s&7
C=2
D= *_i32(a,uint32(aA+i<<(uint(C)%32)))
E=o<<(uint(C)%32)
F=D+E
d= *_i32(a,uint32(F-4))
G=0
if 8<=r{goto v
}
J=G
w:u=D+(E+J<<2)
K=B
x: *_i32(a,uint32(u))=d
L=K-1
if L!=0{u=u+4
K=L
goto x
}
h:N=i+1
if N!=y{i=N
g=g+84
goto o
}
g: *_i32(a,uint32(b)+76)=1
goto d
l:ao= *_i32(a,uint32(b)+72)
ap= *_i32(a,uint32(b+ao<<2- -64))
aq= *_i32(a,uint32(b)+80)
ar= *_i32(a,uint32(l0)+432)
as= *_i32(a,uint32(ar)+12)
m.T0[as].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,l0,ap,b+60,aq,l1,l2,l3)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
au= *_i32(a,uint32(b)+60)
av= *_i32(a,uint32(b)+80)
if uint32(au)<uint32(av){goto a
}
*_i32(a,uint32(b)+76)=0
aw= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(aw){goto a
}
goto c
p:o=z
goto q
r:A=1
aF=base.I32_div_s(o-A,p)
*_i32(a,uint32(l)+80)=aF+A
goto s
t:s=q
goto u
v:c=F
H=G
y: *_i32(a,uint32(c))=d
*_i32(a,uint32(c+28))=d
*_i32(a,uint32(c+24))=d
*_i32(a,uint32(c+20))=d
*_i32(a,uint32(c+16))=d
*_i32(a,uint32(c+12))=d
I=8
*_i32(a,uint32(c+I))=d
*_i32(a,uint32(c+4))=d
t=H+I
if s&2147483640!=t{c=c+32
H=t
goto y
}
if B==0{goto h
}
J=t
goto w
n:R=2
S=v<<(uint(R)%32)
aU= *_i32(a,uint32(aQ+S))
aV= *_i32(a,uint32(S+aR))
T=h*(P+4)
U=h*(P+8)
V=0-h<<(uint(R)%32)
e=aU
f=aV
W=h
z:aW= *_i32(a,uint32(f+T))
*_i32(a,uint32(f+V))=aW
aX= *_i32(a,uint32(e+T))
*_i32(a,uint32(e+V))=aX
aY= *_i32(a,uint32(f))
*_i32(a,uint32(f+U))=aY
aZ= *_i32(a,uint32(e))
*_i32(a,uint32(e+U))=aZ
X=4
Y=W-1
if Y!=0{e=e+X
f=f+X
W=Y
goto z
}
goto f
goto f
}
func Fn31892(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,t,u,v,w,x,y,d,e,g,f,z,A,h,i int32
var B,C,j,D,E,k,F,G,l,H,I,n,J,K,o,L int32
var N,p,O,q,P,r,Q,R,S,T,s,U int32
_,_,_,_,_,_,_,_,_,_,_=t,v,x,z,B,D,F,H,J,L,U
b=2
*_u16(a,uint32(l0)+1864)=uint16(b)
*_u16(a,uint32(l0)+1800)=uint16(b)
*_u16(a,uint32(l0)+1736)=uint16(b)
*_u16(a,uint32(l0)+1672)=uint16(b)
*_u16(a,uint32(l0)+1608)=uint16(b)
*_u16(a,uint32(l0)+1544)=uint16(b)
*_u16(a,uint32(l0)+1480)=uint16(b)
*_u16(a,uint32(l0)+1416)=uint16(b)
*_u16(a,uint32(l0)+1352)=uint16(b)
*_u16(a,uint32(l0)+1288)=uint16(b)
*_u16(a,uint32(l0)+1224)=uint16(b)
*_u16(a,uint32(l0)+1160)=uint16(b)
*_u16(a,uint32(l0)+1096)=uint16(b)
*_u16(a,uint32(l0)+1032)=uint16(b)
*_u16(a,uint32(l0)+968)=uint16(b)
*_u16(a,uint32(l0)+904)=uint16(b)
*_u16(a,uint32(l0)+840)=uint16(b)
*_u16(a,uint32(l0)+776)=uint16(b)
*_u16(a,uint32(l0)+712)=uint16(b)
*_u16(a,uint32(l0)+648)=uint16(b)
*_u16(a,uint32(l0)+584)=uint16(b)
*_u16(a,uint32(l0)+520)=uint16(b)
*_u16(a,uint32(l0)+456)=uint16(b)
*_u16(a,uint32(l0)+392)=uint16(b)
*_u16(a,uint32(l0)+328)=uint16(b)
*_u16(a,uint32(l0)+264)=uint16(b)
*_u16(a,uint32(l0)+200)=uint16(b)
*_u16(a,uint32(l0)+136)=uint16(b)
*_u16(a,uint32(l0)+72)=uint16(b)
*_u16(a,uint32(l0)+8)=uint16(b)
c=26254004
*_i32(a,uint32(l0)+1860)=c
*_i32(a,uint32(l0)+1796)=c
*_i32(a,uint32(l0)+1732)=c
*_i32(a,uint32(l0)+1668)=c
*_i32(a,uint32(l0)+1604)=c
*_i32(a,uint32(l0)+1540)=c
*_i32(a,uint32(l0)+1476)=c
*_i32(a,uint32(l0)+1412)=c
*_i32(a,uint32(l0)+1348)=c
*_i32(a,uint32(l0)+1284)=c
*_i32(a,uint32(l0)+1220)=c
*_i32(a,uint32(l0)+1156)=c
*_i32(a,uint32(l0)+1092)=c
*_i32(a,uint32(l0)+1028)=c
*_i32(a,uint32(l0)+964)=c
*_i32(a,uint32(l0)+900)=c
*_i32(a,uint32(l0)+836)=c
*_i32(a,uint32(l0)+772)=c
*_i32(a,uint32(l0)+708)=c
*_i32(a,uint32(l0)+644)=c
*_i32(a,uint32(l0)+580)=c
*_i32(a,uint32(l0)+516)=c
*_i32(a,uint32(l0)+452)=c
*_i32(a,uint32(l0)+388)=c
*_i32(a,uint32(l0)+324)=c
*_i32(a,uint32(l0)+260)=c
*_i32(a,uint32(l0)+196)=c
*_i32(a,uint32(l0)+132)=c
*_i32(a,uint32(l0)+68)=c
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0))=25837984
t=Fn34399(m,l0+1928)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn34399(m,l0+1964)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn34399(m,l0+2000)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i64(a,uint32(l0)+2426)=0
d=2
*_u16(a,uint32(l0)+2364)=uint16(d)
e=26254004
*_i32(a,uint32(l0)+2360)=e
*_u16(a,uint32(l0)+2300)=uint16(d)
*_i32(a,uint32(l0)+2296)=e
*_u16(a,uint32(l0)+2236)=uint16(d)
*_i32(a,uint32(l0)+2232)=e
*_u16(a,uint32(l0)+2172)=uint16(d)
*_i32(a,uint32(l0)+2168)=e
*_u16(a,uint32(l0)+2108)=uint16(d)
*_i32(a,uint32(l0)+2104)=e
*_u16(a,uint32(l0)+2044)=uint16(d)
*_i32(a,uint32(l0)+2040)=e
g=0
*_i32(a,uint32(l0)+2036)=g
*_u8(a,uint32(l0)+2434)=uint8(g)
if l0!=l1{goto c
}
b:return l0
a:return 0
c:f=4
d:z=Fn35528(m,l0+f,l1+f)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
h=f- -64
if h!=1860{f=h
goto d
}
i=2040
B=Fn35528(m,l0+i,l1+i)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
j=2232
D=Fn35528(m,l0+j,l1+j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
k=2104
F=Fn35528(m,l0+k,l1+k)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
l=2296
H=Fn35528(m,l0+l,l1+l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
n=2168
J=Fn35528(m,l0+n,l1+n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
o=2360
L=Fn35528(m,l0+o,l1+o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
p=1928
Fn34404(m,l0+p,l1+p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=1964
Fn34404(m,l0+q,l1+q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
r=2000
Fn34404(m,l0+r,l1+r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=int32(*_u16(a,uint32(l1)+2424))
*_u16(a,uint32(l0)+2424)=uint16(R)
S= *_i32(a,uint32(l1)+1924)
*_i32(a,uint32(l0)+1924)=S
T= *_i32(a,uint32(l1)+2036)
*_i32(a,uint32(l0)+2036)=T
s=2426
U=Fn37985(m,l0+s,l1+s)
a=m.M
goto b
goto b
}
func Fn32357(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var n,i,C,o,p,b,q,D,j,k,E,l,r,f,s,t int32
var u,g,c,v,w,x,y,d,e,F,z,A,h,B int32
n= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(l1))
C= *_i32(a,uint32(l2)+8)
o=int32(*_i16(a,uint32(l2)+4))
if o<0{goto d
}
p=o>>5
e:if i<p{goto f
}
h=i
B=n
g:switch B{case 0:goto h
case 1,2:goto i
case 3:goto j
case 4:goto k
case 5:goto l
case 6:goto m
case 7:goto n
case 8:goto o
case 9:goto p
default:}
q:base.Wasm_trap_unreachable()
for{}
d:p=C
goto e
f:b=i
q=n
r:D= *_i32(a,uint32(l2)+8)
j=int32(*_i16(a,uint32(l2)+4))
if j<0{goto s
}
k=j>>5
t:if uint32(k)<=uint32(b){g=65535
goto b
}
E= *_i32(a,uint32(l2)+16)
if j&2!=0{goto u
}
l=E
v:r=l+b<<1
f=int32(*_u16(a,uint32(r)))
if f&63488!=55296{g=f
goto b
}
if f&1024==0{goto w
}
if b<=0{g=f
goto b
}
u=int32(*_u16(a,uint32(r-2)))
if u&64512!=55296{g=f
goto b
}
g=f+u<<10-56613888
b:c=g
x:switch q{case 0:goto y
case 1:goto z
case 2:goto A
case 3:goto B
case 4:goto C
case 5:goto D
case 6:goto E
case 7:goto F
case 8:goto G
case 9:goto H
default:goto q
}
I:h=d
B=e
goto g
s:k=D
goto t
u:l=l2+6
goto v
w:s=b+1
if s==k{g=f
goto b
}
t=int32(*_u16(a,uint32(l+s<<1)))
if t&64512!=56320{g=f
goto b
}
c=f<<10+t-56613888
goto x
a:F= *_i32(a,uint32(l2)+8)
z=int32(*_i16(a,uint32(l2)+4))
if z<0{goto J
}
A=z>>5
K:if d<A{b=d
q=e
goto r
}
goto I
c:d=b+1
e=9
goto a
L: *_i32(a,uint32(l0)+12)= -1
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b+1
return
M:y=1
d=b+y
e=y
goto a
H:if c==164{goto c
}
*_i32(a,uint32(l0)+12)= -15
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b
return
G:if c==164{goto c
}
*_i32(a,uint32(l0)+12)= -10
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b
return
F:if c==164{goto N
}
*_i32(a,uint32(l0)+12)= -9
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b
return
E:if c==164{goto O
}
*_i32(a,uint32(l0)+12)= -8
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b
return
D:if c==164{goto P
}
*_i32(a,uint32(l0)+12)= -7
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b
return
C:if c==164{goto Q
}
*_i32(a,uint32(l0)+12)= -6
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b
return
B:if c!=39{d=b
e=0
goto a
}
*_i32(a,uint32(l0)+12)=0
*_i64(a,uint32(l0)+4)=8589934631
*_i32(a,uint32(l0))=b+1
return
A:if c==39{goto R
}
*_i64(a,uint32(l0)+8)=2
*_i32(a,uint32(l0)+4)=c
if uint32(c)<65536{goto S
}
x=2
T: *_i32(a,uint32(l0))=x+b
return
z:if c==39{goto U
}
*_i64(a,uint32(l0)+8)=2
*_i32(a,uint32(l0)+4)=c
if uint32(c)<65536{goto V
}
w=2
W: *_i32(a,uint32(l0))=w+b
return
y:if c<=125{goto X
}
if c==164{goto Y
}
if c==126{goto Z
}
if c==8240{*_i32(a,uint32(l0)+12)= -5
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b+1
return
}
aa: *_i64(a,uint32(l0)+8)=0
*_i32(a,uint32(l0)+4)=c
if uint32(c)<65536{goto ab
}
v=2
ac: *_i32(a,uint32(l0))=v+b
return
Y:d=b+1
e=4
goto a
ad: *_i32(a,uint32(l0)+12)= -4
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b+1
return
Z: *_i32(a,uint32(l0)+12)= -3
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b+1
return
ae: *_i32(a,uint32(l0)+12)= -2
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=b+1
return
X:switch c-37{case 0:goto ad
default:goto aa
case 2:goto M
case 6:goto ae
case 8:goto L
}
ab:v=1
goto ac
U: *_i32(a,uint32(l0)+12)=0
*_i64(a,uint32(l0)+4)=39
*_i32(a,uint32(l0))=b+1
return
V:w=1
goto W
R:d=b+1
e=3
goto a
S:x=1
goto T
Q:d=b+1
e=5
goto a
P:d=b+1
e=6
goto a
O:d=b+1
e=7
goto a
N:d=b+1
e=8
goto a
J:A=F
goto K
p: *_i32(a,uint32(l0)+12)= -15
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=h
return
o: *_i32(a,uint32(l0)+12)= -10
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=h
return
n: *_i32(a,uint32(l0)+12)= -9
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=h
return
m: *_i32(a,uint32(l0)+12)= -8
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=h
return
l: *_i32(a,uint32(l0)+12)= -7
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=h
return
k: *_i32(a,uint32(l0)+12)= -6
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=h
return
j: *_i32(a,uint32(l0))= -1
return
i: *_i32(a,uint32(l0))= -1
*_i32(a,uint32(l3))=1
return
h: *_i32(a,uint32(l0))= -1
return
}
func Fn32440(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ac,ad,bN,bO,ae,af,ag,ah,b,c,bP,ai,bQ,bR,bS,bT int32
var bU,aj,ak,al,am,an,ao,bV,x,bW,ap,aq,ar,as,at,au int32
var av,bX,y,bY,aw,bZ,z,b0,b1,ax,ay,b2,b3,az,b4,b5 int32
var b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,ck,cl int32
var cm,cn,co,cp,cq,cr,aA,A,d,aB,aC,cs,aD,ct,aE,B int32
var cu,C,aF,cv,aG,cw,e,aH,D,f,aI,aJ,cx,aK,cy,aL int32
var E,cz,F,aM,cA,aN,cB,g,aO,aP,cC,cD,aQ,aR,G,h int32
var aS,aT,cE,aU,cF,aV,H,cG,I,aW,cH,aX,cI,i,aY,J int32
var j,aZ,a0,cJ,a1,cK,a2,K,cL,L,a3,cM,a4,cN,k,a5 int32
var N,l,a6,a7,cO,a8,cP,a9,O,cQ,P,ba,cR,bb,cS,n int32
var bc,bd,cT,cU,be,cV,cW,bf,bg,bh,cX,cY,cZ,c0,c1,c2 int32
var c3,c4,c5,c6,c7,c8,bi,Q,o,bj,bk,c9,bl,da,bm,R int32
var db,S,bn,dc,bo,dd,p,bp,T,q,bq,br,de,bs,df,bt int32
var U,dg,V,bu,dh,bv,di,r,bw,W,s,bx,by,dj,bz,dk int32
var bA,X,dl,Y,bB,dm,bC,dn,t,bD,Z,u,bE,bF,do,bG int32
var dp,bH,aa,dq,ab,bI,dr,bJ,ds,v,dt,du,dv,dw,dx,dy int32
var bK,bL,dz,dA,bM,dB,dC,dD,dE,dF,dG,w int32
var dH,dI float64
ac=int32(*_u8(a,uint32(l1)))
ad=int32(*_u8(a,uint32(l0)))
bN= *_i32(a,uint32(l0)+4)
bO= *_i32(a,uint32(l1)+4)
if(ac|ad)&1!=0{goto o
}
ae=base.B2i32(bN==bO)
p:if ae&1==0{goto q
}
af=int32(*_u8(a,uint32(l1)+8))
ag=int32(*_u8(a,uint32(l0)+8))
if(af|ag)&1==0{goto r
}
if af&ag!=0{goto k
}
return 0
o:ae=ac&ad
goto p
q:return 0
k:b0= *_i32(a,uint32(l0)+32)
b1= *_i32(a,uint32(l1)+32)
if b0!=b1{goto s
}
ax=int32(*_u8(a,uint32(l1)+36))
ay=int32(*_u8(a,uint32(l0)+36))
b2= *_i32(a,uint32(l0)+40)
b3= *_i32(a,uint32(l1)+40)
if(ax|ay)&1!=0{goto t
}
az=base.B2i32(b2==b3)
u:if az&1==0{goto v
}
b4=int32(*_u8(a,uint32(l0)+45))
b5=int32(*_u8(a,uint32(l1)+45))
if b4!=b5{goto w
}
b6=int32(*_u8(a,uint32(l0)+46))
b7=int32(*_u8(a,uint32(l1)+46))
if b6!=b7{goto x
}
b8=int32(*_u8(a,uint32(l0)+47))
b9=int32(*_u8(a,uint32(l1)+47))
if b8!=b9{goto y
}
ca=int32(*_u8(a,uint32(l0)+48))
cb=int32(*_u8(a,uint32(l1)+48))
if ca!=cb{goto z
}
cc= *_i32(a,uint32(l0)+52)
cd= *_i32(a,uint32(l1)+52)
if cc!=cd{goto A
}
ce= *_i32(a,uint32(l0)+64)
cf= *_i32(a,uint32(l1)+64)
if ce!=cf{goto B
}
cg= *_i32(a,uint32(l0)+76)
ch= *_i32(a,uint32(l1)+76)
if cg!=ch{goto C
}
ci= *_i32(a,uint32(l0)+80)
cj= *_i32(a,uint32(l1)+80)
if ci!=cj{goto D
}
ck= *_i32(a,uint32(l0)+88)
cl= *_i32(a,uint32(l1)+88)
if ck!=cl{goto E
}
cm= *_i32(a,uint32(l0)+96)
cn= *_i32(a,uint32(l1)+96)
if cm!=cn{goto F
}
co= *_i32(a,uint32(l0)+100)
cp= *_i32(a,uint32(l1)+100)
if co!=cp{goto G
}
cq= *_i32(a,uint32(l0)+104)
cr= *_i32(a,uint32(l1)+104)
if cq!=cr{goto H
}
aA=108
A=l0+aA
d=l1+aA
aB=0
aC=int32(*_u16(a,uint32(A)+4))
if aC&1!=0{goto I
}
aD=int32(*_u16(a,uint32(d)+4))
if aD&1!=0{e=aB
goto a
}
ct= *_i32(a,uint32(A)+8)
aE=base.I32_extend16_s(aC)
if aE<0{goto J
}
B=aE>>5
K:cu= *_i32(a,uint32(d)+8)
C=base.I32_extend16_s(aD)
if C<0{goto L
}
aF=C>>5
M:if B!=aF{e=aB
goto a
}
cv= *_i32(a,uint32(d)+16)
if C&2!=0{goto N
}
aG=cv
O:cw=Fn35533(m,A,aG,B)
a=m.M
e=base.B2i32(cw!=0)
a:if e&1==0{goto P
}
aH=236
D=l0+aH
f=l1+aH
aI=0
aJ=int32(*_u16(a,uint32(D)+4))
if aJ&1!=0{goto Q
}
aK=int32(*_u16(a,uint32(f)+4))
if aK&1!=0{g=aI
goto b
}
cy= *_i32(a,uint32(D)+8)
aL=base.I32_extend16_s(aJ)
if aL<0{goto R
}
E=aL>>5
S:cz= *_i32(a,uint32(f)+8)
F=base.I32_extend16_s(aK)
if F<0{goto T
}
aM=F>>5
U:if E!=aM{g=aI
goto b
}
cA= *_i32(a,uint32(f)+16)
if F&2!=0{goto V
}
aN=cA
W:cB=Fn35533(m,D,aN,E)
a=m.M
g=base.B2i32(cB!=0)
b:if g&1==0{goto X
}
aO=int32(*_u8(a,uint32(l1)+364))
aP=int32(*_u8(a,uint32(l0)+364))
cC= *_i32(a,uint32(l0)+368)
cD= *_i32(a,uint32(l1)+368)
if(aO|aP)&1!=0{goto Y
}
aQ=base.B2i32(cC==cD)
Z:if aQ&1==0{goto aa
}
aR=372
G=l0+aR
h=l1+aR
aS=0
aT=int32(*_u16(a,uint32(G)+4))
if aT&1!=0{goto ab
}
aU=int32(*_u16(a,uint32(h)+4))
if aU&1!=0{i=aS
goto c
}
cF= *_i32(a,uint32(G)+8)
aV=base.I32_extend16_s(aT)
if aV<0{goto ac
}
H=aV>>5
ad:cG= *_i32(a,uint32(h)+8)
I=base.I32_extend16_s(aU)
if I<0{goto ae
}
aW=I>>5
af:if H!=aW{i=aS
goto c
}
cH= *_i32(a,uint32(h)+16)
if I&2!=0{goto ag
}
aX=cH
ah:cI=Fn35533(m,G,aX,H)
a=m.M
i=base.B2i32(cI!=0)
c:if i&1==0{goto ai
}
aY=456
J=l0+aY
j=l1+aY
aZ=0
a0=int32(*_u16(a,uint32(J)+4))
if a0&1!=0{goto aj
}
a1=int32(*_u16(a,uint32(j)+4))
if a1&1!=0{k=aZ
goto d
}
cK= *_i32(a,uint32(J)+8)
a2=base.I32_extend16_s(a0)
if a2<0{goto ak
}
K=a2>>5
al:cL= *_i32(a,uint32(j)+8)
L=base.I32_extend16_s(a1)
if L<0{goto am
}
a3=L>>5
an:if K!=a3{k=aZ
goto d
}
cM= *_i32(a,uint32(j)+16)
if L&2!=0{goto ao
}
a4=cM
ap:cN=Fn35533(m,J,a4,K)
a=m.M
k=base.B2i32(cN!=0)
d:if k&1==0{goto aq
}
a5=584
N=l0+a5
l=l1+a5
a6=0
a7=int32(*_u16(a,uint32(N)+4))
if a7&1!=0{goto ar
}
a8=int32(*_u16(a,uint32(l)+4))
if a8&1!=0{n=a6
goto e
}
cP= *_i32(a,uint32(N)+8)
a9=base.I32_extend16_s(a7)
if a9<0{goto as
}
O=a9>>5
at:cQ= *_i32(a,uint32(l)+8)
P=base.I32_extend16_s(a8)
if P<0{goto au
}
ba=P>>5
av:if O!=ba{n=a6
goto e
}
cR= *_i32(a,uint32(l)+16)
if P&2!=0{goto aw
}
bb=cR
ax:cS=Fn35533(m,N,bb,O)
a=m.M
n=base.B2i32(cS!=0)
e:if n&1==0{goto ay
}
dH= *_f64(a,uint32(l0)+712)
dI= *_f64(a,uint32(l1)+712)
if base.F64_ne(dH,dI)!=0{goto az
}
bc=int32(*_u8(a,uint32(l1)+720))
bd=int32(*_u8(a,uint32(l0)+720))
cT= *_i32(a,uint32(l0)+724)
cU= *_i32(a,uint32(l1)+724)
if(bc|bd)&1!=0{goto aA
}
be=base.B2i32(cT==cU)
aB:if be&1==0{goto aC
}
cV= *_i32(a,uint32(l0)+728)
cW= *_i32(a,uint32(l1)+728)
if cV!=cW{goto aD
}
bf=int32(*_u8(a,uint32(l0)+732))
bg=int32(*_u8(a,uint32(l1)+732))
bh=l2&base.B2i32(bf==bg)
if l2!=0{w=bh
goto f
}
if bf!=bg{w=bh
goto f
}
cX= *_i32(a,uint32(l0)+56)
cY= *_i32(a,uint32(l1)+56)
if cX!=cY{goto aE
}
cZ=int32(*_u8(a,uint32(l0)+60))
c0=int32(*_u8(a,uint32(l1)+60))
if cZ!=c0{goto aF
}
c1= *_i32(a,uint32(l0)+84)
c2= *_i32(a,uint32(l1)+84)
if c1!=c2{goto aG
}
c3= *_i32(a,uint32(l0)+68)
c4= *_i32(a,uint32(l1)+68)
if c3!=c4{goto aH
}
c5= *_i32(a,uint32(l0)+72)
c6= *_i32(a,uint32(l1)+72)
if c5!=c6{goto aI
}
c7= *_i32(a,uint32(l0)+92)
c8= *_i32(a,uint32(l1)+92)
if c7!=c8{goto aJ
}
bi=172
Q=l0+bi
o=l1+bi
bj=0
bk=int32(*_u16(a,uint32(Q)+4))
if bk&1!=0{goto aK
}
bl=int32(*_u16(a,uint32(o)+4))
if bl&1!=0{p=bj
goto g
}
da= *_i32(a,uint32(Q)+8)
bm=base.I32_extend16_s(bk)
if bm<0{goto aL
}
R=bm>>5
aM:db= *_i32(a,uint32(o)+8)
S=base.I32_extend16_s(bl)
if S<0{goto aN
}
bn=S>>5
aO:if R!=bn{p=bj
goto g
}
dc= *_i32(a,uint32(o)+16)
if S&2!=0{goto aP
}
bo=dc
aQ:dd=Fn35533(m,Q,bo,R)
a=m.M
p=base.B2i32(dd!=0)
g:if p&1==0{goto aR
}
bp=300
T=l0+bp
q=l1+bp
bq=0
br=int32(*_u16(a,uint32(T)+4))
if br&1!=0{goto aS
}
bs=int32(*_u16(a,uint32(q)+4))
if bs&1!=0{r=bq
goto h
}
df= *_i32(a,uint32(T)+8)
bt=base.I32_extend16_s(br)
if bt<0{goto aT
}
U=bt>>5
aU:dg= *_i32(a,uint32(q)+8)
V=base.I32_extend16_s(bs)
if V<0{goto aV
}
bu=V>>5
aW:if U!=bu{r=bq
goto h
}
dh= *_i32(a,uint32(q)+16)
if V&2!=0{goto aX
}
bv=dh
aY:di=Fn35533(m,T,bv,U)
a=m.M
r=base.B2i32(di!=0)
h:if r&1==0{goto aZ
}
bw=520
W=l0+bw
s=l1+bw
bx=0
by=int32(*_u16(a,uint32(W)+4))
if by&1!=0{goto a0
}
bz=int32(*_u16(a,uint32(s)+4))
if bz&1!=0{t=bx
goto i
}
dk= *_i32(a,uint32(W)+8)
bA=base.I32_extend16_s(by)
if bA<0{goto a1
}
X=bA>>5
a2:dl= *_i32(a,uint32(s)+8)
Y=base.I32_extend16_s(bz)
if Y<0{goto a3
}
bB=Y>>5
a4:if X!=bB{t=bx
goto i
}
dm= *_i32(a,uint32(s)+16)
if Y&2!=0{goto a5
}
bC=dm
a6:dn=Fn35533(m,W,bC,X)
a=m.M
t=base.B2i32(dn!=0)
i:if t&1==0{goto a7
}
bD=648
Z=l0+bD
u=l1+bD
bE=0
bF=int32(*_u16(a,uint32(Z)+4))
if bF&1!=0{goto a8
}
bG=int32(*_u16(a,uint32(u)+4))
if bG&1!=0{v=bE
goto j
}
dp= *_i32(a,uint32(Z)+8)
bH=base.I32_extend16_s(bF)
if bH<0{goto a9
}
aa=bH>>5
ba:dq= *_i32(a,uint32(u)+8)
ab=base.I32_extend16_s(bG)
if ab<0{goto bb
}
bI=ab>>5
bc:if aa!=bI{v=bE
goto j
}
dr= *_i32(a,uint32(u)+16)
if ab&2!=0{goto bd
}
bJ=dr
be:ds=Fn35533(m,Z,bJ,aa)
a=m.M
v=base.B2i32(ds!=0)
j:if v&1==0{goto bf
}
dt=int32(*_u8(a,uint32(l0)+44))
du=int32(*_u8(a,uint32(l1)+44))
if dt!=du{goto bg
}
dv=int32(*_u8(a,uint32(l0)+436))
dw=int32(*_u8(a,uint32(l1)+436))
if dv!=dw{goto bh
}
dx=int32(*_u8(a,uint32(l0)+437))
dy=int32(*_u8(a,uint32(l1)+437))
if dx!=dy{goto bi
}
bK=int32(*_u8(a,uint32(l1)+440))
bL=int32(*_u8(a,uint32(l0)+440))
dz= *_i32(a,uint32(l0)+444)
dA= *_i32(a,uint32(l1)+444)
if(bK|bL)&1!=0{goto bj
}
bM=base.B2i32(dz==dA)
bk:if bM&1==0{goto bl
}
dB=int32(*_u8(a,uint32(l0)+448))
dC=int32(*_u8(a,uint32(l1)+448))
if dB!=dC{goto bm
}
dD=int32(*_u8(a,uint32(l0)+449))
dE=int32(*_u8(a,uint32(l1)+449))
if dD!=dE{w=0
goto f
}
dF= *_i32(a,uint32(l0)+452)
dG= *_i32(a,uint32(l1)+452)
w=base.B2i32(dF==dG)
f:return w
r:ah=12
b=l0+ah
c=l1+ah
if b==c{goto bn
}
bP= *_i32(a,uint32(b))
ai=4
bQ= *_i32(a,uint32(bP-ai))
bR= *_i32(a,uint32(bQ)+4)
bS= *_i32(a,uint32(c))
bT= *_i32(a,uint32(bS-ai))
bU= *_i32(a,uint32(bT)+4)
if bR!=bU{goto bo
}
aj= *_i32(a,uint32(b)+4)
if aj!=0{goto bp
}
am= -1
an=int32(*_i8(a,uint32(b)+10))
if an<0{x=am
goto l
}
ao=int32(*_i16(a,uint32(b)+8))
if ao<0{x=am
goto l
}
bV= *_i32(a,uint32(an<<2)+uint32(_consts[112]))
x=bV+ao
l:bW= *_i32(a,uint32(x<<2)+uint32(_consts[113]))
ap=bW
bq:aq= *_i32(a,uint32(c)+4)
if aq!=0{goto br
}
at= -1
au=int32(*_i8(a,uint32(c)+10))
if au<0{y=at
goto m
}
av=int32(*_i16(a,uint32(c)+8))
if av<0{y=at
goto m
}
bX= *_i32(a,uint32(au<<2)+uint32(_consts[112]))
y=bX+av
m:bY= *_i32(a,uint32(y<<2)+uint32(_consts[113]))
aw=bY
bs:bZ=Fn37990(m,ap,aw)
a=m.M
z=base.B2i32(bZ==0)
n:if z!=0{goto k
}
return 0
bn:z=1
goto n
bo:z=0
goto n
bp:ak= *_i32(a,uint32(aj)+52)
if ak!=0{goto bt
}
al=9844351
bu:ap=al
goto bq
bt:al=ak
goto bu
br:ar= *_i32(a,uint32(aq)+52)
if ar!=0{goto bv
}
as=9844351
bw:aw=as
goto bs
bv:as=ar
goto bw
s:return 0
t:az=ax&ay
goto u
v:return 0
w:return 0
x:return 0
y:return 0
z:return 0
A:return 0
B:return 0
C:return 0
D:return 0
E:return 0
F:return 0
G:return 0
H:return 0
I:cs=int32(*_u16(a,uint32(d)+4))
e=cs
goto a
J:B=ct
goto K
L:aF=cu
goto M
N:aG=l1+114
goto O
P:return 0
Q:cx=int32(*_u16(a,uint32(f)+4))
g=cx
goto b
R:E=cy
goto S
T:aM=cz
goto U
V:aN=l1+242
goto W
X:return 0
Y:aQ=aO&aP
goto Z
aa:return 0
ab:cE=int32(*_u16(a,uint32(h)+4))
i=cE
goto c
ac:H=cF
goto ad
ae:aW=cG
goto af
ag:aX=l1+378
goto ah
ai:return 0
aj:cJ=int32(*_u16(a,uint32(j)+4))
k=cJ
goto d
ak:K=cK
goto al
am:a3=cL
goto an
ao:a4=l1+462
goto ap
aq:return 0
ar:cO=int32(*_u16(a,uint32(l)+4))
n=cO
goto e
as:O=cP
goto at
au:ba=cQ
goto av
aw:bb=l1+590
goto ax
ay:return 0
az:return 0
aA:be=bc&bd
goto aB
aC:return 0
aD:return 0
aE:return 0
aF:return 0
aG:return 0
aH:return 0
aI:return 0
aJ:return 0
aK:c9=int32(*_u16(a,uint32(o)+4))
p=c9
goto g
aL:R=da
goto aM
aN:bn=db
goto aO
aP:bo=l1+178
goto aQ
aR:return 0
aS:de=int32(*_u16(a,uint32(q)+4))
r=de
goto h
aT:U=df
goto aU
aV:bu=dg
goto aW
aX:bv=l1+306
goto aY
aZ:return 0
a0:dj=int32(*_u16(a,uint32(s)+4))
t=dj
goto i
a1:X=dk
goto a2
a3:bB=dl
goto a4
a5:bC=l1+526
goto a6
a7:return 0
a8:do=int32(*_u16(a,uint32(u)+4))
v=do
goto j
a9:aa=dp
goto ba
bb:bI=dq
goto bc
bd:bJ=l1+654
goto be
bf:return 0
bg:return 0
bh:return 0
bi:return 0
bj:bM=bK&bL
goto bk
bl:return 0
bm:return 0
}
func Fn32818(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var P,Q,R,c,s,S,T,U,V,W,X,Y,y,Z,aa,ab int32
var h,ac,ad,l,ae,z,af,ag,ah,ai,aj,ak,i,al,am,n int32
var an,A,ao,ap,aq,ar,as,at,o,au,av,t,aw,B,ax,ay int32
var az,aA,aB,p,aC,aD,u,aE,C,aF,aG,aH,aI,aJ,D,v int32
var aK,aL,aM,E,aN,aO,aP,aQ,aR,F,aS,aT,aU,aV,aW,G int32
var b,f,aX,g,w,aY,H,x,I,J,aZ,a0,a1,a2,a3,j int32
var a4,a5,K,a6,q,k,L,a7,a8,r,a9,N,ba,bb,bc,bd int32
var be,bf,d,e,bg,bh,bi,O int32
_,_,_,_,_,_,_,_,_,_,_=af,aj,ao,as,ax,aA,aF,aI,aQ,ba,be
P=m.G0
Q=m.G4
if P-Q<65536{goto i
}
R=m.G0
c=R-848
m.G0=c
s= *_i32(a,uint32(l0)+48)
if s==0{goto c
}
S= *_i32(a,uint32(l0)+32)
if S<=0{goto c
}
T= *_i32(a,uint32(l0)+36)
if 0<=T{goto j
}
y=s
k:Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+12)
m.T0[aa].(func(*base.Module,int32,int32))(m,l0,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c:switch l1+15{case 0,5,6,7,8,9:goto l
default:case 10:goto m
case 11:goto n
case 12:goto o
case 13:goto p
case 14:goto q
case 15:goto r
}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
j:U= *_i32(a,uint32(s)+68)
V= *_i32(a,uint32(l0)+36)
W=Fn35425(m,U,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto c
}
Y= *_i32(a,uint32(l0)+48)
y=Y
goto k
a:return
d:m.G0=c+848
return
e: *_i32(a,uint32(l0)+36)=O
goto d
b:bg= *_i32(a,uint32(l0))
bh= *_i32(a,uint32(bg)+12)
m.T0[bh].(func(*base.Module,int32,int32))(m,l0,e)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
O=d
goto e
s:d=l2
e=q
goto b
q:k= *_i32(a,uint32(l0)+44)
L=8
a7= *_i32(a,uint32(k))
a8= *_i32(a,uint32(a7)+4)
r=Fn32870(m,c+L,a8,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
N=r+4
ba=Fn35529(m,k+L,N)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(r))=25864188
bc= *_i32(a,uint32(r)+68)
*_i32(a,uint32(k)+72)=bc
bd=int32(*_u8(a,uint32(r)+72))
*_u8(a,uint32(k)+76)=uint8(bd)
be=Fn35521(m,N)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
d= -1
e=k+4
goto b
r:F= *_i32(a,uint32(l0)+48)
if F==0{goto f
}
aS= *_i32(a,uint32(F)+68)
aT=Fn35425(m,aS,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto f
}
O=l2
goto e
l:D= *_i32(a,uint32(l0)+44)
v= *_i32(a,uint32(D))
aK= *_i32(a,uint32(v))
aL= *_i32(a,uint32(v)+4)
aM= *_i32(a,uint32(v)+16)
E=Fn32806(m,c+8,aK,aL,aM,l3)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn32841(m,D+376,E)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn32845(m,E)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=l1
e=aO
goto b
m:p= *_i32(a,uint32(l0)+44)
aC= *_i32(a,uint32(p))
aD= *_i32(a,uint32(aC)+4)
u=Fn32878(m,c+8,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
C=u+4
aF=Fn35529(m,p+308,C)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(u))=25864188
aH= *_i32(a,uint32(u)+68)
*_i32(a,uint32(p)+372)=aH
aI=Fn35521(m,C)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
d= -5
e=p+304
goto b
n:o= *_i32(a,uint32(l0)+44)
au= *_i32(a,uint32(o))
av= *_i32(a,uint32(au)+4)
t=Fn32875(m,c+8,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
B=t+4
ax=Fn35529(m,o+236,B)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(t))=25864188
az= *_i32(a,uint32(t)+68)
*_i32(a,uint32(o)+300)=az
aA=Fn35521(m,B)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d= -4
e=o+232
goto b
o:i= *_i32(a,uint32(l0)+44)
al= *_i32(a,uint32(i))
am= *_i32(a,uint32(al)+4)
n=Fn32883(m,c+8,am,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
A=n+4
ao=Fn35529(m,i+160,A)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(n))=25864188
aq= *_i32(a,uint32(n)+68)
*_i32(a,uint32(i)+224)=aq
ar=int32(*_u8(a,uint32(n)+72))
*_u8(a,uint32(i)+228)=uint8(ar)
as=Fn35521(m,A)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d= -3
e=i+156
goto b
p:h= *_i32(a,uint32(l0)+44)
ac= *_i32(a,uint32(h))
ad= *_i32(a,uint32(ac)+4)
l=Fn32881(m,c+8,ad,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
z=l+4
af=Fn35529(m,h+84,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l))=25864188
ah= *_i32(a,uint32(l)+68)
*_i32(a,uint32(h)+148)=ah
ai=int32(*_u8(a,uint32(l)+72))
*_u8(a,uint32(h)+152)=uint8(ai)
aj=Fn35521(m,z)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d= -2
e=h+80
goto b
f:aV= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(c)+8)=l2
aW= *_i32(a,uint32(l3))
if 0<aW{goto d
}
G=0
b=aV+1216
f= *_i32(a,uint32(b)+8)
aX= *_i32(a,uint32(b))
if f==aX{goto t
}
u:j=Fn34278(m,8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if j!=0{goto v
}
w:K= *_i32(a,uint32(b))
*_i32(a,uint32(b))=K+1
a6= *_i32(a,uint32(b)+4)
*_i32(a,uint32(a6+K<<2))=j
q=j
g:if q!=0{goto s
}
*_i32(a,uint32(l3))=7
goto d
t:if f==8{goto x
}
g=f<<1
y:if g<=0{q=G
goto g
}
w=Fn34278(m,g<<2)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if w==0{q=G
goto g
}
if f<=0{goto h
}
H= *_i32(a,uint32(b)+8)
if f<H{goto z
}
x=H
A:if x<g{goto B
}
I=g
C:J=I<<2
if J==0{goto h
}
aZ= *_i32(a,uint32(b)+4)
base.MemoryCopy(m,w,aZ,J)
h:a0=int32(*_u8(a,uint32(b)+12))
if a0!=0{goto D
}
E:a3=1
*_u8(a,uint32(b)+12)=uint8(a3)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=w
goto u
x:g=32
goto y
z:x=f
goto A
B:I=x
goto C
D:a1= *_i32(a,uint32(b)+4)
Fn34280(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto E
v: *_i32(a,uint32(j))=25863216
a5= *_i32(a,uint32(c+8))
*_i32(a,uint32(j)+4)=a5
goto w
}
func Fn33405(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,N,O,P,b,Q,l,t,R,S,T,d,n,u,h,v int32
var o,p,U,V,W,X,Y,i,Z,aa,ab,q,ac,ad,ae,af int32
var w,ag,ah,x,ai,aj,y,ak,al,am,z,an,A,r,ao,ap int32
var B,aq,C,ar,D,as,at,au,E,av,e,F,aw,s,j,G int32
var ax,H,I,ay,az,aA,J,aB,aC,aD,aE,aF,c,K,f,k int32
var L,aG int64
_,_,_,_,_,_,_=S,X,ae,al,as,aB,aD
g=0
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
b=P-512
m.G0=b
Q= *_i32(a,uint32(l5))
if 0<Q{k=g
goto c
}
if l1==0{goto d
}
if l2==0{goto d
}
if l4<0{goto d
}
if l3!=0{goto e
}
if l4==0{goto e
}
d: *_i32(a,uint32(l5))=1
k=g
c:m.G0=b+512
return k
g:base.Wasm_trap_unreachable()
for{}
e:if l4==0{k=g
goto c
}
l=0
*_i32(a,uint32(b)+504)=l
*_i32(a,uint32(b)+500)=l4
*_i32(a,uint32(b)+496)=l3
*_i32(a,uint32(b)+492)=25881720
t= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+508)=t
R= *_i32(a,uint32(l1)+28)
S=m.T0[R].(func(*base.Module,int32,int32,int32)int32)(m,l1,l,l)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d= *_i32(a,uint32(l2))
if d<=5{goto h
}
A=d
r=g
i:if A!=6{goto j
}
ao= *_i32(a,uint32(b)+500)
ap= *_i32(a,uint32(b)+508)
B=2
*_u16(a,uint32(b)+12)=uint16(B)
*_i32(a,uint32(b)+8)=26254004
aq= *_i32(a,uint32(l1)+44)
C=m.T0[aq].(func(*base.Module,int32)int32)(m,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if 0<=C{goto k
}
F=B
l:s=F
j=b+14
f:G=0
ax= *_i32(a,uint32(b)+16)
H=base.I32_extend16_s(s)
if H<G{goto m
}
I=H>>5
n:Fn33402(m,l0,j,j+I<<1,b+492,l5)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(l5))
if az<=0{goto o
}
J=G
p:aB=Fn35521(m,b+8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f=J
b:k=f
goto c
a:return 0
h:n= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(n)+16)
*_i32(a,uint32(b)+488)=l4+t
*_i32(a,uint32(b)+476)=25881816
h=1
*_i32(a,uint32(b)+484)=h
v=int32(uint32(u)>>(uint(h)%32))&h
*_i32(a,uint32(b)+480)=b+492
if u&h==0{goto q
}
L=0
*_i64(a,uint32(b)+368)=L
*_i64(a,uint32(b)+388)=L
i= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(i)+24)
aa= *_i32(a,uint32(i))
ab=2
*_u16(a,uint32(b)+412)=uint16(ab)
*_i32(a,uint32(b)+384)=l1
*_u8(a,uint32(b)+380)=uint8(v)
*_i32(a,uint32(b)+376)= -1
q=0
*_u8(a,uint32(b)+40)=uint8(q)
*_i32(a,uint32(b)+24)=q
*_i32(a,uint32(b)+16)=i
*_i32(a,uint32(b)+8)=25888292
*_i32(a,uint32(b)+408)=26254004
*_i32(a,uint32(b)+36)=40
*_i32(a,uint32(b)+32)=b+48
*_i32(a,uint32(b)+12)=aa
*_i32(a,uint32(b)+404)=Z
ac= *_i32(a,uint32(i)+44)
Fn33358(m,b+8,ac,n,b+492,d,b+476,q,l5)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn33831(m,b+8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
r:w=0
ag= *_i32(a,uint32(l5))
if ag<=w{goto s
}
x=w
t:f=x
goto b
q: *_u8(a,uint32(b)+380)=uint8(v)
*_i32(a,uint32(b)+376)= -1
*_i64(a,uint32(b)+368)=0
o=0
*_u8(a,uint32(b)+40)=uint8(o)
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+384)=l1
p= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+8)=25888364
*_i32(a,uint32(b)+36)=40
*_i32(a,uint32(b)+32)=b+48
U= *_i32(a,uint32(p))
*_i32(a,uint32(b)+12)=U
V= *_i32(a,uint32(p)+44)
Fn33358(m,b+8,V,n,b+492,d,b+476,o,l5)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn33034(m,b+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto r
u:ai= *_i32(a,uint32(l0)+8)
aj= *_i32(a,uint32(ai)+16)
if aj&-4096==61440{goto v
}
z=d
w:an= *_i32(a,uint32(b)+504)
A=z
r=an
goto i
s:ah= *_i32(a,uint32(b)+504)
if ah<=l4{goto u
}
aG= *_i64(a,uint32(b)+484)
*_i64(a,uint32(l2))=aG
x=l4
goto t
v:y=0
ak= *_i32(a,uint32(l1)+28)
al=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l1,y,y)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
z=6
goto w
j:c=r
x: *_i64(a,uint32(l2))=7
if l4<=c{f=c
goto b
}
K=l4-c
if K==0{f=c
goto b
}
base.MemoryFill(m,l3+c,int32(0),K)
f=c
goto b
y:aw= *_i32(a,uint32(b)+24)
s=e
j=aw
goto f
k:D=C
z: *_u16(a,uint32(b)+476)=uint16(D)
as=Fn35502(m,b+8,b+476,0,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l1)+44)
E=m.T0[au].(func(*base.Module,int32)int32)(m,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if 0<=E{D=E
goto z
}
e=int32(*_u16(a,uint32(b)+12))
if e&17!=0{s=e
j=0
goto f
}
if e&2==0{goto y
}
F=e
goto l
m:I=ax
goto n
A:aD=Fn35521(m,b+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(b)+504)
c=aF
goto x
o:aA= *_i32(a,uint32(b)+504)
if aA<=l4{goto A
}
*_i32(a,uint32(l2)+4)=ao+ap-r
*_i32(a,uint32(l2))=6
J=l4
goto p
}
func Fn36238(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Z,aa,ab,f,s,A,v,B,ac,ad,Q,l,ae,C,af,ag int32
var D,ah,E,c,ai,aj,ak,al,R,am,g,an,F,w,G,ao int32
var ap,S,n,aq,H,ar,as,I,at,J,d,au,av,aw,ax,T int32
var ay,h,U,az,K,aA,L,e,aB,aC,aD,aE,aF,N,x,O int32
var aG,aH,V,o,aI,P,t,aJ,aK,aL,aM,aN,aO,aP,aQ,y int32
var aR,aS,aT,aU,aV,aW,aX,aY,p,u,q,W,aZ,X,a0,z int32
var a1,a2,Y,r,b,a3 int32
var i,j,k int64
Z=m.G0
aa=m.G4
if Z-aa<65536{goto k
}
ab=m.G0
m.G0=ab-32
f= -30
s= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+8)
v=0
if A<=v{l=v
goto e
}
B= *_i32(a,uint32(s)+388)
if B==0{l=v
goto e
}
ac= *_i32(a,uint32(B)+12)
if ac<A{l=v
goto e
}
ad= *_i32(a,uint32(B)+20)
Q=92
l=ad+A*Q-Q
e:if l==0{b=f
goto a
}
ae= *_i32(a,uint32(l)+4)
if ae!=1{b=f
goto a
}
C= *_i32(a,uint32(l)+60)
af= *_i32(a,uint32(l)+44)
if af!=16{g=C
goto h
}
if C<=0{b=f
goto a
}
ag= *_i32(a,uint32(l0)+40)
D= *_i32(a,uint32(ag)+40)
ah= *_i32(a,uint32(D)+28)
E=ah+C<<6
c=E+ -64
ai= *_i32(a,uint32(c))
aj= *_i32(a,uint32(D)+24)
if ai==aj{goto l
}
i=0
*_i64(a,uint32(c)+56)=i
*_i64(a,uint32(c)+48)=i
*_i64(a,uint32(c)+40)=i
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=i
*_i64(a,uint32(c)+8)=i
*_i64(a,uint32(c))=i
am= *_i32(a,uint32(D)+24)
*_i32(a,uint32(c))=am
g=0
h:an= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+8)
w=0
if F<=w{n=w
goto f
}
G= *_i32(a,uint32(an)+388)
if G==0{n=w
goto f
}
ao= *_i32(a,uint32(G)+12)
if ao<F{n=w
goto f
}
ap= *_i32(a,uint32(G)+20)
S=92
n=ap+F*S-S
f:if n==0{b=f
goto a
}
aq= *_i32(a,uint32(n)+4)
if aq!=1{b=f
goto a
}
H= *_i32(a,uint32(n)+76)
ar= *_i32(a,uint32(n)+52)
if ar!=16{h=H
goto i
}
if H<=0{b=f
goto a
}
as= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(as)+40)
at= *_i32(a,uint32(I)+28)
J=at+H<<6
d=J+ -64
au= *_i32(a,uint32(d))
av= *_i32(a,uint32(I)+24)
if au==av{goto m
}
j=0
*_i64(a,uint32(d)+56)=j
*_i64(a,uint32(d)+48)=j
*_i64(a,uint32(d)+40)=j
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
ay= *_i32(a,uint32(I)+24)
*_i32(a,uint32(d))=ay
h=0
i:U= *_i32(a,uint32(l0)+8)
if U<=0{b=f
goto a
}
az= *_i32(a,uint32(l0)+40)
K= *_i32(a,uint32(az)+40)
aA= *_i32(a,uint32(K)+28)
L=aA+U<<6
e=L+ -64
aB= *_i32(a,uint32(e))
aC= *_i32(a,uint32(K)+24)
if aB!=aC{goto n
}
aE= *_i32(a,uint32(L-60))
if aE!=0{goto o
}
p:aF= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(l0)+8)
x=0
if N<=x{o=x
goto g
}
O= *_i32(a,uint32(aF)+388)
if O==0{o=x
goto g
}
aG= *_i32(a,uint32(O)+12)
if aG<N{o=x
goto g
}
aH= *_i32(a,uint32(O)+20)
V=92
o=aH+N*V-V
g:if o==0{b=f
goto a
}
aI= *_i32(a,uint32(o)+4)
if aI!=1{b=f
goto a
}
P= *_i32(a,uint32(o)+68)
t= *_i32(a,uint32(o)+72)
aJ= *_i32(a,uint32(s)+68)
aK= *_i32(a,uint32(aJ)+20)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,P,t)
a=m.M
aM=m.ExcPending
if aM!=0{goto d
}
aN= *_i32(a,uint32(s)+68)
aO= *_i32(a,uint32(aN))
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,P)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto d
}
y=aP+P
if uint32(y)<uint32(t){goto q
}
p=0
r:u= -232
switch aL-33{case 0:goto s
default:b=u
case 27:goto t
case 28:goto u
case 29:goto v
}
a:a3=m.G0
m.G0=a3+32
return b
k:base.Wasm_trap_unreachable()
for{}
l:ak= *_i32(a,uint32(E-56))
al= *_i32(a,uint32(E-60))
if al!=0{goto w
}
R=0
x:g=R
goto h
w:R=ak
goto x
m:aw= *_i32(a,uint32(J-56))
ax= *_i32(a,uint32(J-60))
if ax!=0{goto y
}
T=0
z:h=T
goto i
y:T=aw
goto z
j:switch Y{case 0:goto A
case 1:goto B
case 2:goto C
case 3:goto D
case 4:goto E
case 5:goto F
default:r=0
}
b:b=r^1
goto a
o:a2= *_i32(a,uint32(L-56))
Y=a2
goto j
n:k=0
*_i64(a,uint32(e)+56)=k
*_i64(a,uint32(e)+48)=k
*_i64(a,uint32(e)+40)=k
*_i64(a,uint32(e)+32)=k
*_i64(a,uint32(e)+24)=k
*_i64(a,uint32(e)+16)=k
*_i64(a,uint32(e)+8)=k
*_i64(a,uint32(e))=k
aD= *_i32(a,uint32(K)+24)
*_i32(a,uint32(e))=aD
goto p
d:return 0
q:aR= *_i32(a,uint32(s)+68)
aS= *_i32(a,uint32(aR)+20)
aT=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,y,t)
a=m.M
aU=m.ExcPending
if aU!=0{goto d
}
aV= *_i32(a,uint32(s)+68)
aW= *_i32(a,uint32(aV))
aX=m.T0[aW].(func(*base.Module,int32)int32)(m,y)
a=m.M
aY=m.ExcPending
if aY!=0{goto d
}
if aX+y!=t{b= -232
goto a
}
p=aT
goto r
c:W= *_i32(a,uint32(l0)+8)
if W<=0{b= -30
goto a
}
aZ= *_i32(a,uint32(l0)+40)
X= *_i32(a,uint32(aZ)+40)
a0= *_i32(a,uint32(X)+28)
z=a0+W<<6
*_i32(a,uint32(z-52))=t
*_i32(a,uint32(z-56))=q
*_i32(a,uint32(z-60))=1
a1= *_i32(a,uint32(X)+24)
*_i32(a,uint32(z+-64))=a1
Y=q
goto j
v:if p==61{q=5
goto c
}
if p!=0{b=u
goto a
}
q=3
goto c
t:if p==61{q=4
goto c
}
if p!=0{b=u
goto a
}
q=2
goto c
s:if p!=61{b=u
goto a
}
q=1
goto c
u:if p!=61{b=u
goto a
}
q=0
goto c
F:r=base.B2i32(h<=g)
goto b
E:r=base.B2i32(g<=h)
goto b
D:r=base.B2i32(h<g)
goto b
C:r=base.B2i32(g<h)
goto b
B:r=base.B2i32(h!=g)
goto b
A:r=base.B2i32(h==g)
goto b
}
func Fn36968(m*base.Module,l0 int32,l1 int32){a:=m.M
var arw,b,Bc,cf,Bd,Be,sw,Bf,sx,Bg,Bh,Bi,Bj,sy,sz,Bk int32
var cg,Bl,Bm,sA,Bn,sB,Bo,Bp,Bq,Br,sC,sD,Bs,Bt,Bu,Bv int32
var ch,Bw,Bx,By,Bz,BA,sE,BB,BC,sF,BD,BE,BF,BG,BH,BI int32
var sG,BJ,sH,sI,sJ,BK,ci,BL,BM,sK,BN,sL,BO,BP,BQ,BR int32
var sM,sN,sO,BS,BT,cj,BU,BV,sP,BW,sQ,BX,BY,BZ,B0,sR int32
var sS,B1,B2,B3,B4,ck,B5,B6,B7,B8,B9,sT,Ca,Cb,sU,Cc int32
var Cd,Ce,Cf,Cg,Ch,sV,Ci,sW,Cj,Ck,Cl,Cm,cl,Cn,Co,Cp int32
var Cq,Cr,sX,Cs,Ct,sY,Cu,Cv,Cw,Cx,Cy,Cz,sZ,CA,s0,CB int32
var CC,CD,CE,cm,CF,CG,CH,CI,CJ,s1,CK,CL,s2,CM,CN,CO int32
var CP,CQ,CR,s3,CS,s4,CT,CU,CV,CW,cn,CX,CY,CZ,C0,C1 int32
var s5,C2,C3,s6,C4,C5,C6,C7,C8,C9,s7,Da,s8,s9,Db,Dc int32
var co,Dd,De,ta,Df,tb,Dg,Dh,Di,Dj,tc,td,Dk,Dl,Dm,Dn int32
var cp,Do,Dp,Dq,Dr,Ds,te,Dt,Du,tf,Dv,Dw,Dx,Dy,Dz,DA int32
var tg,DB,th,DC,DD,DE,DF,cq,DG,DH,DI,DJ,DK,ti,DL,DM int32
var tj,DN,DO,DP,DQ,DR,DS,tk,DT,tl,DU,DV,DW,DX,cr,DY int32
var DZ,D0,D1,D2,tm,D3,D4,tn,D5,D6,D7,D8,D9,Ea,to,Eb int32
var tp,Ec,Ed,Ee,Ef,cs,Eg,Eh,Ei,Ej,Ek,tq,El,Em,tr,En int32
var Eo,Ep,Eq,Er,Es,ts,Et,tt,Eu,Ev,Ew,Ex,ct,Ey,Ez,EA int32
var EB,EC,tu,ED,EE,tv,EF,EG,EH,EI,EJ,EK,tw,EL,tx,EM int32
var EN,EO,EP,cu,EQ,ER,ES,ET,EU,ty,EV,EW,tz,EX,EY,EZ int32
var E0,E1,E2,tA,E3,tB,E4,E5,E6,E7,cv,E8,E9,Fa,Fb,Fc int32
var tC,Fd,Fe,tD,Ff,Fg,Fh,Fi,Fj,Fk,tE,Fl,tF,Fm,Fn,Fo int32
var Fp,cw,Fq,Fr,Fs,Ft,Fu,tG,Fv,Fw,tH,Fx,Fy,Fz,FA,FB int32
var FC,tI,FD,tJ,FE,FF,FG,FH,cx,FI,FJ,FK,FL,FM,tK,FN int32
var FO,tL,FP,FQ,FR,FS,FT,FU,tM,FV,tN,tO,FW,cy,FX,FY int32
var tP,FZ,tQ,F0,F1,F2,F3,tR,tS,F4,F5,F6,cz,F7,F8,F9 int32
var Ga,Gb,tT,Gc,Gd,tU,Ge,Gf,Gg,Gh,Gi,Gj,tV,Gk,tW,Gl int32
var Gm,Gn,cA,Go,Gp,Gq,Gr,Gs,tX,Gt,Gu,tY,Gv,Gw,Gx,Gy int32
var Gz,GA,tZ,GB,t0,GC,GD,GE,cB,GF,GG,GH,GI,GJ,t1,GK int32
var GL,t2,GM,GN,GO,GP,GQ,GR,t3,GS,t4,GT,GU,GV,cC,GW int32
var GX,GY,GZ,G1,t5,G2,G3,t6,G4,G5,G6,G7,G8,G9,t7,Ha int32
var t8,Hb,Hc,Hd,cD,He,Hf,Hg,Hh,Hi,t9,Hj,Hk,ua,Hl,Hm int32
var Hn,Ho,Hp,Hq,ub,Hr,uc,Hs,Ht,Hu,cE,Hv,Hw,Hx,Hy,Hz int32
var ud,HA,HB,ue,HC,HD,HE,HF,HG,HH,uf,HI,ug,HJ,HK,HL int32
var cF,HM,HN,HO,HP,HQ,uh,HR,HS,ui,HT,HU,HV,HW,HX,HY int32
var uj,HZ,uk,H0,H1,H2,cG,H3,H4,H5,H6,H7,ul,H8,H9,um int32
var Ia,Ib,Ic,Id,Ie,If,un,Ig,uo,Ih,Ii,Ij,cH,Ik,Il,Im int32
var In,Io,up,Ip,Iq,uq,Ir,Is,It,Iu,Iv,Iw,ur,Ix,us,Iy int32
var Iz,IA,cI,IB,IC,ID,IE,IF,ut,IG,IH,uu,II,IJ,IK,IL int32
var IM,IN,uv,IO,uw,IP,IQ,IR,cJ,IS,IT,IU,IV,IW,ux,IX int32
var IY,uy,IZ,I0,I1,I2,I3,I4,uz,I5,uA,I6,I7,I8,cK,I9 int32
var Ja,Jb,Jc,Jd,uB,Je,Jf,uC,Jg,Jh,Ji,Jj,Jk,Jl,uD,Jm int32
var uE,Jn,Jo,Jp,cL,Jq,Jr,Js,Jt,Ju,uF,Jv,Jw,uG,Jx,Jy int32
var Jz,JA,JB,JC,uH,JD,uI,JE,JF,JG,cM,JH,JI,JJ,JK,JL int32
var uJ,JM,JN,uK,JO,JP,JQ,JR,JS,JT,uL,JU,uM,JV,JW,JX int32
var cN,JY,JZ,J0,J1,J2,uN,J3,J4,uO,J5,J6,J7,J8,J9,Ka int32
var uP,Kb,uQ,Kc,Kd,Ke,cO,Kf,Kg,Kh,Ki,Kj,uR,Kk,Kl,uS int32
var Km,Kn,Ko,Kp,Kq,Kr,uT,Ks,uU,Kt,Ku,Kv,cP,Kw,Kx,Ky int32
var Kz,KA,uV,KB,KC,uW,KD,KE,KF,KG,KH,KI,uX,KJ,uY,KK int32
var KL,KM,cQ,KN,KO,KP,KQ,KR,uZ,KS,KT,u0,KU,KV,KW,KX int32
var KY,KZ,u1,K0,u2,K1,K2,K3,cR,K4,K5,K6,K7,K8,u3,K9 int32
var La,u4,Lb,Lc,Ld,Le,Lf,Lg,u5,Lh,u6,qA,Li,Lj,Lk,cS int32
var Ll,Lm,Ln,Lo,Lp,u7,Lq,Lr,u8,Ls,Lt,Lu,Lv,Lw,Lx,u9 int32
var Ly,va,Lz,LA,LB,LC,cT,LD,LE,LF,LG,LH,vb,LI,LJ,vc int32
var LK,LL,LM,LN,LO,LP,vd,LQ,ve,LR,LS,LT,LU,cU,LV,LW int32
var LX,LY,LZ,vf,L0,L1,vg,L2,L3,L4,L5,L6,L7,vh,L8,vi int32
var L9,Ma,Mb,Mc,cV,Md,Me,Mf,Mg,Mh,vj,Mi,Mj,vk,Mk,Ml int32
var Mm,Mn,Mo,Mp,vl,Mq,vm,Mr,Ms,Mt,Mu,cW,Mv,Mw,Mx,My int32
var Mz,vn,MA,MB,vo,MC,MD,ME,MF,MG,MH,vp,MI,vq,MJ,MK int32
var ML,MM,cX,MN,MO,MP,MQ,MR,vr,MS,MT,vs,MU,MV,MW,MX int32
var MY,MZ,vt,M0,vu,M1,M2,M3,M4,cY,M5,M6,M7,M8,M9,vv int32
var Na,Nb,vw,Nc,Nd,Ne,Nf,Ng,Nh,vx,Ni,vy,Nj,Nk,Nl,Nm int32
var cZ,Nn,No,Np,Nq,Nr,vz,Ns,Nt,vA,Nu,Nv,Nw,Nx,Ny,Nz int32
var vB,NA,vC,NB,NC,ND,NE,c0,NF,NG,NH,NI,NJ,vD,NK,NL int32
var vE,NM,NN,NO,NP,NQ,NR,vF,NS,vG,NT,NU,NV,NW,c1,NX int32
var NY,NZ,N0,N1,vH,N2,N3,vI,N4,N5,N6,N7,N8,N9,vJ,Oa int32
var vK,vL,Ob,Oc,c2,Od,Oe,vM,Of,vN,Og,Oh,Oi,Oj,vO,vP int32
var Ok,Ol,Om,On,Oo,c3,Op,Oq,Or,Os,Ot,vQ,Ou,Ov,vR,Ow int32
var Ox,Oy,Oz,OA,OB,vS,OC,vT,OD,vU,OE,c4,OF,OG,vV,OH int32
var vW,OI,OJ,OK,OL,vX,vY,OM,ON,OO,OP,c5,OQ,OR,OS,OT int32
var OU,vZ,OV,OW,v0,OX,OY,OZ,O0,O1,O2,v1,O3,v2,O4,O5 int32
var O6,O7,O8,O9,Pa,c6,Pb,Pc,Pd,Pe,Pf,v3,Pg,Ph,v4,Pi int32
var Pj,Pk,Pl,Pm,Pn,v5,Po,v6,Pp,qB,Pq,Pr,Ps,c7,Pt,Pu int32
var Pv,Pw,Px,v7,Py,Pz,v8,PA,PB,PC,PD,PE,PF,v9,PG,wa int32
var PH,PI,PJ,PK,c8,PL,PM,PN,PO,PP,wb,PQ,PR,wc,PS,PT int32
var PU,PV,PW,PX,wd,PY,we,PZ,P0,P1,P2,c9,P3,P4,P5,P6 int32
var P7,wf,P8,P9,wg,Qa,Qb,Qc,Qd,Qe,Qf,wh,Qg,wi,Qh,Qi int32
var Qj,Qk,da,Ql,Qm,Qn,Qo,Qp,wj,Qq,Qr,wk,Qs,Qt,Qu,Qv int32
var Qw,Qx,wl,Qy,wm,Qz,QA,QB,QC,db,QD,QE,QF,QG,QH,wn int32
var QI,QJ,wo,QK,QL,QM,QN,QO,QP,wp,QQ,wq int32
var dc,wr,dd,iW,iX,c,e6,d,e7,qC,e,ws,qD,kQ,kR,wt int64
var QR,e8,QS,e9,QT,kS,QU,kT,QV,QW,kU,arx,QX,wu,wv,QY int64
var QZ,Q0,Q1,Q2,Q3,Q4,ary,Q5,Q6,kV,arz,Q7,Q8,arA,Q9,Ra int64
var Rb,arB,Rc,Rd,Re,arC,arD,Rf,Rg,arE,Rh,Ri,arF,arG,de,ww int64
var df,iY,iZ,f,fa,g,fb,qE,h,wx,qF,kW,kX,wy,Rj,fc int64
var Rk,fd,Rl,kY,Rm,kZ,Rn,Ro,k0,arH,Rp,wz,wA,Rq,Rr,Rs int64
var Rt,Ru,Rv,Rw,arI,Rx,Ry,k1,arJ,Rz,RA,arK,RB,RC,RD,arL int64
var RE,RF,RG,arM,arN,RH,RI,arO,RJ,RK,arP,arQ,dg,wB,dh,i0 int64
var i1,i,fe,j,ff,qG,k,wC,qH,k2,k3,wD,RL,fg,RM,fh int64
var RN,k4,RO,k5,RP,RQ,k6,arR,RR,wE,wF,RS,RT,RU,RV,RW int64
var RX,RY,arS,RZ,R0,k7,arT,R1,R2,arU,R3,R4,R5,arV,R6,R7 int64
var R8,arW,arX,R9,Sa,arY,Sb,Sc,arZ,ar0,di,wG,dj,i2,i3,l int64
var fi,n,fj,qI,o,wH,qJ,k8,k9,wI,Sd,fk,Se,fl,Sf,la int64
var Sg,lb,Sh,Si,lc,ar1,Sj,wJ,wK,Sk,Sl,Sm,Sn,So,Sp,Sq int64
var ar2,Sr,Ss,ld,ar3,St,Su,ar4,Sv,Sw,Sx,ar5,Sy,Sz,SA,ar6 int64
var ar7,SB,SC,ar8,SD,SE,ar9,asa,dk,wL,dl,i4,i5,p,fm,q int64
var fn,qK,r,wM,qL,le,lf,wN,SF,fo,SG,fp,SH,lg,SI,lh int64
var SJ,SK,li,asb,SL,wO,wP,SM,SN,SO,SP,SQ,SR,SS,asc,ST int64
var SU,lj,asd,SV,SW,ase,SX,SY,SZ,asf,S0,S1,S2,asg,ash,S3 int64
var S4,asi,S5,S6,asj,ask,dm,wQ,dn,i6,i7,s,fq,t,fr,qM int64
var u,wR,qN,lk,ll,wS,S7,fs,S8,ft,S9,lm,Ta,ln,Tb,Tc int64
var lo,asl,Td,wT,wU,Te,Tf,Tg,Th,Ti,Tj,Tk,asm,Tl,Tm,lp int64
var asn,Tn,To,aso,Tp,Tq,Tr,asp,Ts,Tt,Tu,asq,asr,Tv,Tw,ass int64
var Tx,Ty,ast,asu,do,wV,dp,i8,i9,v,fu,w,fv,qO,x,wW int64
var qP,lq,lr,wX,Tz,fw,TA,fx,TB,ls,TC,lt,TD,TE,lu,asv int64
var TF,wY,wZ,TG,TH,TI,TJ,TK,TL,TM,asw,TN,TO,lv,asx,TP int64
var TQ,asy,TR,TS,TT,asz,TU,TV,TW,asA,asB,TX,TY,asC,TZ,T0 int64
var asD,asE,dq,w0,dr,ja,jb,y,fy,z,fz,qQ,A,w1,qR,lw int64
var lx,w2,T1,fA,T2,fB,T3,ly,T4,lz,T5,T6,lA,asF,T7,w3 int64
var w4,T8,T9,Ua,Ub,Uc,Ud,Ue,asG,Uf,Ug,lB,asH,Uh,Ui,asI int64
var Uj,Uk,Ul,asJ,Um,Un,Uo,asK,asL,Up,Uq,asM,Ur,Us,asN,asO int64
var ds,w5,dt,jc,jd,B,fC,C,fD,qS,D,w6,qT,lC,lD,w7 int64
var Ut,fE,Uu,fF,Uv,lE,Uw,lF,Ux,Uy,lG,asP,Uz,w8,w9,UA int64
var UB,UC,UD,UE,UF,UG,asQ,UH,UI,lH,asR,UJ,UK,asS,UL,UM int64
var UN,asT,UO,UP,UQ,asU,asV,UR,US,asW,UT,UU,asX,asY,du,xa int64
var dv,je,jf,E,fG,F,fH,qU,G,xb,qV,lI,lJ,xc,UV,fI int64
var UW,fJ,UX,lK,UY,lL,UZ,U0,lM,asZ,U1,xd,xe,U2,U3,U4 int64
var U5,U6,U7,U8,as0,U9,Va,lN,as1,Vb,Vc,as2,Vd,Ve,Vf,as3 int64
var Vg,Vh,Vi,as4,as5,Vj,Vk,as6,Vl,Vm,as7,as8,dw,xf,dx,jg int64
var jh,H,fK,I,fL,qW,J,xg,qX,lO,lP,xh,Vn,fM,Vo,fN int64
var Vp,lQ,Vq,lR,Vr,Vs,lS,as9,Vt,xi,xj,Vu,Vv,Vw,Vx,Vy int64
var Vz,VA,ata,VB,VC,lT,atb,VD,VE,atc,VF,VG,VH,atd,VI,VJ int64
var VK,ate,atf,VL,VM,atg,VN,VO,ath,ati,dy,xk,dz,ji,jj,K int64
var fO,L,fP,qY,N,xl,qZ,lU,lV,xm,VP,fQ,VQ,fR,VR,lW int64
var VS,lX,VT,VU,lY,atj,VV,xn,xo,VW,VX,VY,VZ,V0,V1,V2 int64
var atk,V3,V4,lZ,atl,V5,V6,atm,V7,V8,V9,atn,Wa,Wb,Wc,ato int64
var atp,Wd,We,atq,Wf,Wg,atr,ats,dA,xp,dB,jk,jl,O,fS,P int64
var fT,q0,Q,xq,q1,l2,l3,xr,Wh,fU,Wi,fV,Wj,l4,Wk,l5 int64
var Wl,Wm,l6,att,Wn,xs,xt,Wo,Wp,Wq,Wr,Ws,Wt,Wu,atu,Wv int64
var Ww,l7,atv,Wx,Wy,atw,Wz,WA,WB,atx,WC,WD,WE,aty,atz,WF int64
var WG,atA,WH,WI,atB,atC,dC,xu,dD,jm,jn,R,fW,S,fX,q2 int64
var T,xv,q3,l8,l9,xw,WJ,fY,WK,fZ,WL,ma,WM,mb,WN,WO int64
var mc,atD,WP,xx,xy,WQ,WR,WS,WT,WU,WV,WW,atE,WX,WY,md int64
var atF,WZ,W0,atG,W1,W2,W3,atH,W4,W5,W6,atI,atJ,W7,W8,atK int64
var W9,Xa,atL,atM,dE,xz,dF,jo,jp,U,f0,V,f1,q4,W,xA int64
var q5,me,mf,xB,Xb,f2,Xc,f3,Xd,mg,Xe,mh,Xf,Xg,mi,atN int64
var Xh,xC,xD,Xi,Xj,Xk,Xl,Xm,Xn,Xo,atO,Xp,Xq,mj,atP,Xr int64
var Xs,atQ,Xt,Xu,Xv,atR,Xw,Xx,Xy,atS,atT,Xz,XA,atU,XB,XC int64
var atV,atW,dG,xE,dH,jq,jr,X,f4,Y,f5,q6,Z,xF,q7,mk int64
var ml,xG,XD,f6,XE,f7,XF,mm,XG,mn,XH,XI,mo,atX,XJ,xH int64
var xI,XK,XL,XM,XN,XO,XP,XQ,atY,XR,XS,mp,atZ,XT,XU,at0 int64
var XV,XW,XX,at1,XY,XZ,X0,at2,at3,X1,X2,at4,X3,X4,at5,at6 int64
var dI,xJ,dJ,js,jt,aa,f8,ab,f9,q8,ac,xK,q9,mq,mr,xL int64
var X5,ga,X6,gb,X7,ms,X8,mt,X9,Ya,mu,at7,Yb,xM,xN,Yc int64
var Yd,Ye,Yf,Yg,Yh,Yi,at8,Yj,Yk,mv,at9,Yl,Ym,aua,Yn,Yo int64
var Yp,aub,Yq,Yr,Ys,auc,aud,Yt,Yu,aue,Yv,Yw,auf,aug,dK,xO int64
var dL,ju,jv,ad,gc,ae,gd,ra,af,xP,rb,mw,mx,xQ,Yx,ge int64
var Yy,gf,Yz,my,YA,mz,YB,YC,mA,auh,YD,xR,xS,YE,YF,YG int64
var YH,YI,YJ,YK,aui,YL,YM,mB,auj,YN,YO,auk,YP,YQ,YR,aul int64
var YS,YT,YU,aum,aun,YV,YW,auo,YX,YY,aup,auq,dM,xT,dN,jw int64
var jx,ag,gg,ah,gh,rc,ai,xU,rd,mC,mD,xV,YZ,gi,Y0,gj int64
var Y1,mE,Y2,mF,Y3,Y4,mG,aur,Y5,xW,xX,Y6,Y7,Y8,Y9,Za int64
var Zb,Zc,aus,Zd,Ze,mH,aut,Zf,Zg,auu,Zh,Zi,Zj,auv,Zk,Zl int64
var Zm,auw,aux,Zn,Zo,auy,Zp,Zq,auz,auA,dO,xY,dP,jy,jz,aj int64
var gk,ak,gl,re,al,xZ,rf,mI,mJ,x0,Zr,gm,Zs,gn,Zt,mK int64
var Zu,mL,Zv,Zw,mM,auB,Zx,x1,x2,Zy,Zz,ZA,ZB,ZC,ZD,ZE int64
var auC,ZF,ZG,mN,auD,ZH,ZI,auE,ZJ,ZK,ZL,auF,ZM,ZN,ZO,auG int64
var auH,ZP,ZQ,auI,ZR,ZS,auJ,auK,dQ,x3,dR,jA,jB,am,gp,an int64
var gq,rg,ao,x4,rh,mO,mP,x5,ZT,gr,ZU,gs,ZV,mQ,ZW,mR int64
var ZX,ZY,mS,auL,ZZ,x6,x7,Z0,Z1,Z2,Z3,Z4,Z5,Z6,auM,Z7 int64
var Z8,mT,auN,Z9,aaa,auO,aab,aac,aad,auP,aae,aaf,aag,auQ,auR,aah int64
var aai,auS,aaj,aak,auT,auU,dS,x8,dT,jC,jD,ap,gt,aq,gu,ri int64
var ar,x9,rj,mU,mV,ya,aal,gv,aam,gw,aan,mW,aao,mX,aap,aaq int64
var mY,auV,aar,yb,yc,aas,aat,aau,aav,aaw,aax,aay,auW,aaz,aaA,mZ int64
var auX,aaB,aaC,auY,aaD,aaE,aaF,auZ,aaG,aaH,aaI,au0,au1,aaJ,aaK,au2 int64
var aaL,aaM,au3,au4,dU,yd,dV,jE,jF,as,gx,at,gy,rk,au,ye int64
var rl,m0,m1,yf,aaN,gz,aaO,gA,aaP,m2,aaQ,m3,aaR,aaS,m4,au5 int64
var aaT,yg,yh,aaU,aaV,aaW,aaX,aaY,aaZ,aa0,au6,aa1,aa2,m5,au7,aa3 int64
var aa4,au8,aa5,aa6,aa7,au9,aa8,aa9,aba,ava,avb,abb,abc,avc,abd,abe int64
var avd,ave,dW,yi,dX,jG,jH,av,gB,aw,gC,rm,ax,yj,rn,m6 int64
var m7,yk,abf,gD,abg,gE,abh,m8,abi,m9,abj,abk,na,avf,abl,yl int64
var ym,abm,abn,abo,abp,abq,abr,abs,avg,abt,abu,nb,avh,abv,abw,avi int64
var abx,aby,abz,avj,abA,abB,abC,avk,avl,abD,abE,avm,abF,abG,avn,avo int64
var dY,yn,dZ,jI,jJ,ay,gF,az,gG,ro,aA,yo,rp,nc,nd,yp int64
var abH,gH,abI,gI,abJ,ne,abK,nf,abL,abM,ng,avp,abN,yq,yr,abO int64
var abP,abQ,abR,abS,abT,abU,avq,abV,abW,nh,avr,abX,abY,avs,abZ,ab0 int64
var ab1,avt,ab2,ab3,ab4,avu,avv,ab5,ab6,avw,ab7,ab8,avx,avy,d0,ys int64
var d1,jK,jL,aB,gJ,aC,gK,rq,aD,yt,rr,ni,nj,yu,ab9,gL int64
var aca,gM,acb,nk,acc,nl,acd,ace,nm,avz,acf,yv,yw,acg,ach,aci int64
var acj,ack,acl,acm,avA,acn,aco,nn,avB,acp,acq,avC,acr,acs,act,avD int64
var acu,acv,acw,avE,avF,acx,acy,avG,acz,acA,avH,avI,d2,yx,d3,jM int64
var jN,aE,gN,aF,gO,rs,aG,yy,rt,no,np,yz,acB,gP,acC,gQ int64
var acD,nq,acE,nr,acF,acG,ns,avJ,acH,yA,yB,acI,acJ,acK,acL,acM int64
var acN,acO,avK,acP,acQ,nt,avL,acR,acS,avM,acT,acU,acV,avN,acW,acX int64
var acY,avO,avP,acZ,ac0,avQ,ac1,ac2,avR,avS,d4,yC,d5,jO,jP,aH int64
var gR,aI,gS,ru,aJ,yD,rv,nu,nv,yE,ac3,gT,ac4,gU,ac5,nw int64
var ac6,nx,ac7,ac8,ny,avT,ac9,yF,yG,ada,adb,adc,add,ade,adf,adg int64
var avU,adh,adi,nz,avV,adj,adk,avW,adl,adm,adn,avX,ado,adp,adq,avY int64
var avZ,adr,ads,av0,adt,adu,av1,av2,d6,yH,d7,jQ,jR,aK,gV,aL int64
var gW,rw,aM,yI,rx,nA,nB,yJ,adv,gX,adw,gY,adx,nC,ady,nD int64
var adz,adA,nE,av3,adB,yK,yL,adC,adD,adE,adF,adG,adH,adI,av4,adJ int64
var adK,nF,av5,adL,adM,av6,adN,adO,adP,av7,adQ,adR,adS,av8,av9,adT int64
var adU,awa,adV,adW,awb,awc,d8,yM,d9,jS,jT,aN,gZ,aO,g0,ry int64
var aP,yN,rz,nG,nH,yO,adX,g1,adY,g2,adZ,nI,ad0,nJ,ad1,ad2 int64
var nK,awd,ad3,yP,yQ,ad4,ad5,ad6,ad7,ad8,ad9,aea,awe,aeb,aec,nL int64
var awf,aed,aee,awg,aef,aeg,aeh,awh,aei,aej,aek,awi,awj,ael,aem,awk int64
var aen,aeo,awl,awm,ea,yR,eb,jU,jV,aQ,g3,aR,g4,rA,aS,yS int64
var rB,nM,nN,yT,aep,g5,aeq,g6,aer,nO,aes,nP,aet,aeu,nQ,awn int64
var aev,yU,yV,aew,aex,aey,aez,aeA,aeB,aeC,awo,aeD,aeE,nR,awp,aeF int64
var aeG,awq,aeH,aeI,aeJ,awr,aeK,aeL,aeM,aws,awt,aeN,aeO,awu,aeP,aeQ int64
var awv,aww,ec,yW,ed,jW,jX,aT,g7,aU,g8,rC,aV,yX,rD,nS int64
var nT,yY,aeR,g9,aeS,ha,aeT,nU,aeU,nV,aeV,aeW,nW,awx,aeX,yZ int64
var y0,aeY,aeZ,ae0,ae1,ae2,ae3,ae4,awy,ae5,ae6,nX,awz,ae7,ae8,awA int64
var ae9,afa,afb,awB,afc,afd,afe,awC,awD,aff,afg,awE,afh,afi,awF,awG int64
var ee,y1,ef,jY,jZ,aW,hb,aX,hc,rE,aY,y2,rF,nY,nZ,y3 int64
var afj,hd,afk,he,afl,n0,afm,n1,afn,afo,n2,awH,afp,y4,y5,afq int64
var afr,afs,aft,afu,afv,afw,awI,afx,afy,n3,awJ,afz,afA,awK,afB,afC int64
var afD,awL,afE,afF,afG,awM,awN,afH,afI,awO,afJ,afK,awP,awQ,eg,y6 int64
var eh,j0,j1,aZ,hf,a0,hg,rG,a1,y7,rH,n4,n5,y8,afL,hh int64
var afM,hi,afN,n6,afO,n7,afP,afQ,n8,awR,afR,y9,za,afS,afT,afU int64
var afV,afW,afX,afY,awS,afZ,af0,n9,awT,af1,af2,awU,af3,af4,af5,awV int64
var af6,af7,af8,awW,awX,af9,aga,awY,agb,agc,awZ,aw0,ei,zb,ej,j2 int64
var j3,a2,hj,a3,hk,rI,a4,zc,rJ,oa,ob,zd,agd,hl,age,hm int64
var agf,oc,agg,od,agh,agi,oe,aw1,agj,ze,zf,agk,agl,agm,agn,ago int64
var agp,agq,aw2,agr,ags,of,aw3,agt,agu,aw4,agv,agw,agx,aw5,agy,agz int64
var agA,aw6,aw7,agB,agC,aw8,agD,agE,aw9,axa,ek,zg,el,j4,j5,a5 int64
var hn,a6,ho,rK,a7,zh,rL,og,oh,zi,agF,hp,agG,hq,agH,oi int64
var agI,oj,agJ,agK,ok,axb,agL,zj,zk,agM,agN,agO,agP,agQ,agR,agS int64
var axc,agT,agU,ol,axd,agV,agW,axe,agX,agY,agZ,axf,ag0,ag1,ag2,axg int64
var axh,ag3,ag4,axi,ag5,ag6,axj,axk,em,zl,en,j6,j7,a8,hr,a9 int64
var hs,rM,ba,zm,rN,om,on,zn,ag7,ht,ag8,hu,ag9,oo,aha,op int64
var ahb,ahc,oq,axl,ahd,zo,zp,ahe,ahf,ahg,ahh,ahi,ahj,ahk,axm,ahl int64
var ahm,or,axn,ahn,aho,axo,ahp,ahq,ahr,axp,ahs,aht,ahu,axq,axr,ahv int64
var ahw,axs,ahx,ahy,axt,axu,eo,zq,ep,j8,j9,bb,hv,bc,hw,rO int64
var bd,zr,rP,os,ot,zs,ahz,hx,ahA,hy,ahB,ou,ahC,ov,ahD,ahE int64
var ow,axv,ahF,zt,zu,ahG,ahH,ahI,ahJ,ahK,ahL,ahM,axw,ahN,ahO,ox int64
var axx,ahP,ahQ,axy,ahR,ahS,ahT,axz,ahU,ahV,ahW,axA,axB,ahX,ahY,axC int64
var ahZ,ah0,axD,axE,eq,zv,er,ka,kb,be,hz,bf,hA,rQ,bg,zw int64
var rR,oy,oz,zx,ah1,hB,ah2,hC,ah3,oA,ah4,oB,ah5,ah6,oC,axF int64
var ah7,zy,zz,ah8,ah9,aia,aib,aic,aid,aie,axG,aif,aig,oD,axH,aih int64
var aii,axI,aij,aik,ail,axJ,aim,ain,aio,axK,axL,aip,aiq,axM,air,ais int64
var axN,axO,es,zA,et,kc,kd,bh,hD,bi,hE,rS,bj,zB,rT,oE int64
var oF,zC,ait,hF,aiu,hG,aiv,oG,aiw,oH,aix,aiy,oI,axP,aiz,zD int64
var zE,aiA,aiB,aiC,aiD,aiE,aiF,aiG,axQ,aiH,aiI,oJ,axR,aiJ,aiK,axS int64
var aiL,aiM,aiN,axT,aiO,aiP,aiQ,axU,axV,aiR,aiS,axW,aiT,aiU,axX,axY int64
var eu,zF,ev,ke,kf,bk,hH,bl,hI,rU,bm,zG,rV,oK,oL,zH int64
var aiV,hJ,aiW,hK,aiX,oM,aiY,oN,aiZ,ai0,oO,axZ,ai1,zI,zJ,ai2 int64
var ai3,ai4,ai5,ai6,ai7,ai8,ax0,ai9,aja,oP,ax1,ajb,ajc,ax2,ajd,aje int64
var ajf,ax3,ajg,ajh,aji,ax4,ax5,ajj,ajk,ax6,ajl,ajm,ax7,ax8,ew,zK int64
var ex,kg,kh,bn,hL,bo,hM,rW,bp,zL,rX,oQ,oR,zM,ajn,hN int64
var ajo,hO,ajp,oS,ajq,oT,ajr,ajs,oU,ax9,ajt,zN,zO,aju,ajv,ajw int64
var ajx,ajy,ajz,ajA,aya,ajB,ajC,oV,ayb,ajD,ajE,ayc,ajF,ajG,ajH,ayd int64
var ajI,ajJ,ajK,aye,ayf,ajL,ajM,ayg,ajN,ajO,ayh,ayi,ey,zP,ez,ki int64
var kj,bq,hP,br,hQ,rY,bs,zQ,rZ,oW,oX,zR,ajP,hR,ajQ,hS int64
var ajR,oY,ajS,oZ,ajT,ajU,o0,ayj,ajV,zS,zT,ajW,ajX,ajY,ajZ,aj0 int64
var aj1,aj2,ayk,aj3,aj4,o1,ayl,aj5,aj6,aym,aj7,aj8,aj9,ayn,aka,akb int64
var akc,ayo,ayp,akd,ake,ayq,akf,akg,ayr,ays,eA,zU,eB,kk,kl,bt int64
var hT,bu,hU,r0,bv,zV,r1,o2,o3,zW,akh,hV,aki,hW,akj,o4 int64
var akk,o5,akl,akm,o6,ayt,akn,zX,zY,ako,akp,akq,akr,aks,akt,aku int64
var ayu,akv,akw,o7,ayv,akx,aky,ayw,akz,akA,akB,ayx,akC,akD,akE,ayy int64
var ayz,akF,akG,ayA,akH,akI,ayB,ayC,eC,zZ,eD,km,kn,bw,hX,bx int64
var hY,r2,by,z0,r3,o8,o9,z1,akJ,hZ,akK,h0,akL,pa,akM,pb int64
var akN,akO,pc,ayD,akP,z2,z3,akQ,akR,akS,akT,akU,akV,akW,ayE,akX int64
var akY,pd,ayF,akZ,ak0,ayG,ak1,ak2,ak3,ayH,ak4,ak5,ak6,ayI,ayJ,ak7 int64
var ak8,ayK,ak9,ala,ayL,ayM,eE,z4,eF,ko,kp,bz,h1,bA,h2,r4 int64
var bB,z5,r5,pe,pf,z6,alb,h3,alc,h4,ald,pg,ale,ph,alf,alg int64
var pi,ayN,alh,z7,z8,ali,alj,alk,all,alm,aln,alo,ayO,alp,alq,pj int64
var ayP,alr,als,ayQ,alt,alu,alv,ayR,alw,alx,aly,ayS,ayT,alz,alA,ayU int64
var alB,alC,ayV,ayW,eG,z9,eH,kq,kr,bC,h5,bD,h6,r6,bE,Aa int64
var r7,pk,pl,Ab,alD,h7,alE,h8,alF,pm,alG,pn,alH,alI,po,ayX int64
var alJ,Ac,Ad,alK,alL,alM,alN,alO,alP,alQ,ayY,alR,alS,pp,ayZ,alT int64
var alU,ay0,alV,alW,alX,ay1,alY,alZ,al0,ay2,ay3,al1,al2,ay4,al3,al4 int64
var ay5,ay6,eI,Ae,eJ,ks,kt,bF,h9,bG,ia,r8,bH,Af,r9,pq int64
var pr,Ag,al5,ib,al6,ic,al7,ps,al8,pt,al9,ama,pu,ay7,amb,Ah int64
var Ai,amc,amd,ame,amf,amg,amh,ami,ay8,amj,amk,pv,ay9,aml,amm,aza int64
var amn,amo,amp,azb,amq,amr,ams,azc,azd,amt,amu,aze,amv,amw,azf,azg int64
var eK,Aj,eL,ku,kv,bI,id,bJ,ie,sa,bK,Ak,sb,pw,px,Al int64
var amx,ig,amy,ih,amz,py,amA,pz,amB,amC,pA,azh,amD,Am,An,amE int64
var amF,amG,amH,amI,amJ,amK,azi,amL,amM,pB,azj,amN,amO,azk,amP,amQ int64
var amR,azl,amS,amT,amU,azm,azn,amV,amW,azo,amX,amY,azp,azq,eM,Ao int64
var eN,kw,kx,bL,ii,bM,ij,sc,bN,Ap,sd,pC,pD,Aq,amZ,ik int64
var am0,il,am1,pE,am2,pF,am3,am4,pG,azr,am5,Ar,As,am6,am7,am8 int64
var am9,ana,anb,anc,azs,and,ane,pH,azt,anf,ang,azu,anh,ani,anj,azv int64
var ank,anl,anm,azw,azx,ann,ano,azy,anp,anq,azz,azA,eO,At,eP,ky int64
var kz,bO,im,bP,in,se,bQ,Au,sf,pI,pJ,Av,anr,io,ans,ip int64
var ant,pK,anu,pL,anv,anw,pM,azB,anx,Aw,Ax,anz,anA,anB,anC,anD int64
var anE,anF,azC,anG,anH,pN,azD,anI,anJ,azE,anK,anL,anM,azF,anN,anO int64
var anP,azG,azH,anQ,anR,azI,anS,anT,azJ,azK,eQ,Ay,eR,kA,kB,bR int64
var iq,bS,ir,sg,bT,Az,sh,pO,pP,AA,anU,is,anV,it,anW,pQ int64
var anX,pR,anY,anZ,pS,azL,an0,AB,AC,an1,an2,an3,an4,an5,an6,an7 int64
var azM,an8,an9,pT,azN,aoa,aob,azO,aoc,aod,aoe,azP,aof,aog,aoh,azQ int64
var azR,aoi,aoj,azS,aok,aol,azT,azU,eS,AD,eT,kC,kD,bU,iu,bV int64
var iv,si,bW,AE,sj,pU,pV,AF,aom,iw,aon,ix,aoo,pW,aop,pX int64
var aoq,aor,pY,azV,aos,AG,AH,aot,aou,aov,aow,aox,aoy,aoz,azW,aoA int64
var aoB,pZ,azX,aoC,aoD,azY,aoE,aoF,aoG,azZ,aoH,aoI,aoJ,az0,az1,aoK int64
var aoL,az2,aoM,aoN,az3,az4,eU,AI,eV,kE,kF,bX,iy,bY,iz,sk int64
var bZ,AJ,sl,p0,p1,AK,aoO,iA,aoP,iB,aoQ,p2,aoR,p3,aoS,aoT int64
var p4,az5,aoU,AL,AM,aoV,aoW,aoX,aoY,aoZ,ao0,ao1,az6,ao2,ao3,p5 int64
var az7,ao4,ao5,az8,ao6,ao7,ao8,az9,ao9,apa,apb,aAa,aAb,apc,apd,aAc int64
var ape,apf,aAd,aAe,eW,AN,eX,kG,kH,b0,iC,b1,iD,sm,b2,AO int64
var sn,p6,p7,AP,apg,iE,aph,iF,api,p8,apj,p9,apk,apl,qa,aAf int64
var apm,AQ,AR,apn,apo,app,apq,apr,aps,apt,aAg,apu,apv,qb,aAh,apw int64
var apx,aAi,apy,apz,apA,aAj,apB,apC,apD,aAk,aAl,apE,apF,aAm,apG,apH int64
var aAn,aAo,eY,AS,eZ,kI,kJ,b3,iG,b4,iH,so,b5,AT,sp,qc int64
var qd,AU,apI,iI,apJ,iJ,apK,qe,apL,qf,apM,apN,qg,aAp,apO,AV int64
var AW,apP,apQ,apR,apS,apT,apU,apV,aAq,apW,apX,qh,aAr,apY,apZ,aAs int64
var ap0,ap1,ap2,aAt,ap3,ap4,ap5,aAu,aAv,ap6,ap7,aAw,ap8,ap9,aAx,aAy int64
var e0,AX,e1,kK,kL,b6,iK,b7,iL,sq,b8,AY,sr,qi,qj,AZ int64
var aqa,iM,aqb,iN,aqc,qk,aqd,ql,aqe,aqf,qm,aAz,aqg,A0,A1,aqh int64
var aqi,aqj,aqk,aql,aqm,aqn,aAA,aqo,aqp,qn,aAB,aqq,aqr,aAC,aqs,aqt int64
var aqu,aAD,aqv,aqw,aqx,aAE,aAF,aqy,aqz,aAG,aqA,aqB,aAH,aAI,e2,A2 int64
var e3,kM,kN,b9,iO,ca,iP,ss,cb,A3,st,qo,qp,A4,aqC,iQ int64
var aqD,iR,aqE,qq,aqF,qr,aqG,aqH,qs,aAJ,aqI,A5,A6,aqJ,aqK,aqL int64
var aqM,aqN,aqO,aqP,aAK,aqQ,aqR,qt,aAL,aqS,aqT,aAM,aqU,aqV,aqW,aAN int64
var aqX,aqY,aqZ,aAO,aAP,aq0,aq1,aAQ,aq2,aq3,aAR,aAS,e4,A7,e5,kO int64
var kP,cc,iS,cd,iT,su,ce,A8,sv,qu,qv,A9,aq4,iU,aq5,iV int64
var aq6,qw,aq7,qx,aq8,aq9,qy,aAT,ara,Ba,Bb,arb,arc,ard,are,arf int64
var arg,arh,aAU,ari,arj,qz,aAV,ark,arl,aAW,arm,arn,aro,aAX,arp,arq int64
var arr,aAY,aAZ,ars,art,aA0,aru,arv,aA1,aA2 int64
arw=m.G0
b=arw-192
m.G0=b
Bc= *_i32(a,uint32(l1+12))
cf=1
dc=base.I64_extend_i32_s(Bc<<(uint(cf)%32))
wr=base.I64_extend_i32_s(Bc)
Bd= *_i32(a,uint32(l1+16))
dd=base.I64_extend_i32_s(Bd)
Be= *_i32(a,uint32(l1+8))
iW=base.I64_extend_i32_s(Be<<(uint(cf)%32))
sw= *_i32(a,uint32(l1+20))
iX=base.I64_extend_i32_s(sw<<(uint(cf)%32))
Bf= *_i32(a,uint32(l1+4))
c=base.I64_extend_i32_s(Bf<<(uint(cf)%32))
sx= *_i32(a,uint32(l1+24))
e6=base.I64_extend_i32_s(sx)
Bg= *_i32(a,uint32(l1))
d=base.I64_extend_i32_s(Bg<<(uint(cf)%32))
Bh= *_i32(a,uint32(l1+32))
Bi=19
e7=base.I64_extend_i32_s(Bh*Bi)
qC=base.I64_extend_i32_s(Bh)
Bj= *_i32(a,uint32(l1+36))
sy=38
e=base.I64_extend_i32_s(Bj*sy)
sz= *_i32(a,uint32(l1+28))
ws=base.I64_extend_i32_s(sz<<(uint(cf)%32))
qD=base.I64_extend_i32_s(sw)
kQ=base.I64_extend_i32_s(Be)
kR=base.I64_extend_i32_s(sz*sy)
wt=base.I64_extend_i32_s(sz)
QR=c*dc+kQ*kQ+d*dd+kR*wt+e7*base.I64_extend_i32_s(sx<<(uint(cf)%32))+e*iX
e8=33554432
QS=QR+e8
e9=26
QT=c*dd+iW*wr+qD*d+e7*ws+e*e6+QS>>(uint(e9)%64)
kS=16777216
QU=QT+kS
kT=25
QV=dc*wr+dd*iW+iX*c+e6*d+e7*qC+e*ws+QU>>(uint(kT)%64)
QW=QV+e8
kU=4227858432
arx=QV-QW&kU
*_u32(a,uint32(b+168))=uint32(arx)
QX=base.I64_extend_i32_s(Bf)
wu=base.I64_extend_i32_s(sx*Bi)
wv=base.I64_extend_i32_s(Bd<<(uint(cf)%32))
QY=base.I64_extend_i32_s(Bg)
QZ=base.I64_extend_i32_s(sw*sy)*qD+QY*QY+wu*wv+dc*kR+e7*iW+c*e
Q0=QZ+e8
Q1=iX*wu+d*QX+dd*kR+e7*dc+e*kQ+Q0>>(uint(e9)%64)
Q2=Q1+kS
Q3=d*kQ+c*QX+wu*e6+iX*kR+e7*wv+e*dc+Q2>>(uint(kT)%64)
Q4=Q3+e8
ary=Q3-Q4&kU
*_u32(a,uint32(b+152))=uint32(ary)
Q5=iW*qD+dd*dc+c*e6+d*wt+e*qC+QW>>(uint(e9)%64)
Q6=Q5+kS
kV=4261412864
arz=Q5-Q6&kV
*_u32(a,uint32(b+172))=uint32(arz)
Q7=d*wr+c*kQ+e6*kR+e7*iX+e*dd+Q4>>(uint(e9)%64)
Q8=Q7+kS
arA=Q7-Q8&kV
*_u32(a,uint32(b+156))=uint32(arA)
Q9=base.I64_extend_i32_s(Bj)
Ra=e6*iW+dd*dd+dc*iX+c*ws+d*qC+e*Q9+Q6>>(uint(kT)%64)
Rb=Ra+e8
arB=Ra-Rb&kU
*_u32(a,uint32(b+176))=uint32(arB)
Rc= -67108864
Rd=QR-QS&Rc+Q8>>(uint(kT)%64)
Re=Rd+e8
arC=QT-QU&kV+int64(uint64(Re)>>(uint(e9)%64))
*_u32(a,uint32(b+164))=uint32(arC)
arD=Rd-Re&kU
*_u32(a,uint32(b+160))=uint32(arD)
Rf=dc*e6+qD*wv+iW*wt+c*qC+d*Q9+Rb>>(uint(e9)%64)
Rg=Rf+kS
arE=Rf-Rg&kV
*_u32(a,uint32(b+180))=uint32(arE)
Rh=QZ-Q0&Rc+Rg>>(uint(kT)%64)*19
Ri=Rh+e8
arF=Q1-Q2&kV+int64(uint64(Ri)>>(uint(e9)%64))
*_u32(a,uint32(b+148))=uint32(arF)
arG=Rh-Ri&kU
*_u32(a,uint32(b+144))=uint32(arG)
Bk= *_i32(a,uint32(b+156))
cg=1
de=base.I64_extend_i32_s(Bk<<(uint(cg)%32))
ww=base.I64_extend_i32_s(Bk)
Bl= *_i32(a,uint32(b+160))
df=base.I64_extend_i32_s(Bl)
Bm= *_i32(a,uint32(b+152))
iY=base.I64_extend_i32_s(Bm<<(uint(cg)%32))
sA= *_i32(a,uint32(b+164))
iZ=base.I64_extend_i32_s(sA<<(uint(cg)%32))
Bn= *_i32(a,uint32(b+148))
f=base.I64_extend_i32_s(Bn<<(uint(cg)%32))
sB= *_i32(a,uint32(b+168))
fa=base.I64_extend_i32_s(sB)
Bo= *_i32(a,uint32(b+144))
g=base.I64_extend_i32_s(Bo<<(uint(cg)%32))
Bp= *_i32(a,uint32(b+176))
Bq=19
fb=base.I64_extend_i32_s(Bp*Bq)
qE=base.I64_extend_i32_s(Bp)
Br= *_i32(a,uint32(b+180))
sC=38
h=base.I64_extend_i32_s(Br*sC)
sD= *_i32(a,uint32(b+172))
wx=base.I64_extend_i32_s(sD<<(uint(cg)%32))
qF=base.I64_extend_i32_s(sA)
kW=base.I64_extend_i32_s(Bm)
kX=base.I64_extend_i32_s(sD*sC)
wy=base.I64_extend_i32_s(sD)
Rj=f*de+kW*kW+g*df+kX*wy+fb*base.I64_extend_i32_s(sB<<(uint(cg)%32))+h*iZ
fc=33554432
Rk=Rj+fc
fd=26
Rl=f*df+iY*ww+qF*g+fb*wx+h*fa+Rk>>(uint(fd)%64)
kY=16777216
Rm=Rl+kY
kZ=25
Rn=de*ww+df*iY+iZ*f+fa*g+fb*qE+h*wx+Rm>>(uint(kZ)%64)
Ro=Rn+fc
k0=4227858432
arH=Rn-Ro&k0
*_u32(a,uint32(b+120))=uint32(arH)
Rp=base.I64_extend_i32_s(Bn)
wz=base.I64_extend_i32_s(sB*Bq)
wA=base.I64_extend_i32_s(Bl<<(uint(cg)%32))
Rq=base.I64_extend_i32_s(Bo)
Rr=base.I64_extend_i32_s(sA*sC)*qF+Rq*Rq+wz*wA+de*kX+fb*iY+f*h
Rs=Rr+fc
Rt=iZ*wz+g*Rp+df*kX+fb*de+h*kW+Rs>>(uint(fd)%64)
Ru=Rt+kY
Rv=g*kW+f*Rp+wz*fa+iZ*kX+fb*wA+h*de+Ru>>(uint(kZ)%64)
Rw=Rv+fc
arI=Rv-Rw&k0
*_u32(a,uint32(b+104))=uint32(arI)
Rx=iY*qF+df*de+f*fa+g*wy+h*qE+Ro>>(uint(fd)%64)
Ry=Rx+kY
k1=4261412864
arJ=Rx-Ry&k1
*_u32(a,uint32(b+124))=uint32(arJ)
Rz=g*ww+f*kW+fa*kX+fb*iZ+h*df+Rw>>(uint(fd)%64)
RA=Rz+kY
arK=Rz-RA&k1
*_u32(a,uint32(b+108))=uint32(arK)
RB=base.I64_extend_i32_s(Br)
RC=fa*iY+df*df+de*iZ+f*wx+g*qE+h*RB+Ry>>(uint(kZ)%64)
RD=RC+fc
arL=RC-RD&k0
*_u32(a,uint32(b+128))=uint32(arL)
RE= -67108864
RF=Rj-Rk&RE+RA>>(uint(kZ)%64)
RG=RF+fc
arM=Rl-Rm&k1+int64(uint64(RG)>>(uint(fd)%64))
*_u32(a,uint32(b+116))=uint32(arM)
arN=RF-RG&k0
*_u32(a,uint32(b+112))=uint32(arN)
RH=de*fa+qF*wA+iY*wy+f*qE+g*RB+RD>>(uint(fd)%64)
RI=RH+kY
arO=RH-RI&k1
*_u32(a,uint32(b+132))=uint32(arO)
RJ=Rr-Rs&RE+RI>>(uint(kZ)%64)*19
RK=RJ+fc
arP=Rt-Ru&k1+int64(uint64(RK)>>(uint(fd)%64))
*_u32(a,uint32(b+100))=uint32(arP)
arQ=RJ-RK&k0
*_u32(a,uint32(b+96))=uint32(arQ)
Bs=b+96
Bt=b+120
Bu=b+108
Bv= *_i32(a,uint32(Bu))
ch=1
dg=base.I64_extend_i32_s(Bv<<(uint(ch)%32))
wB=base.I64_extend_i32_s(Bv)
Bw=b+112
Bx= *_i32(a,uint32(Bw))
dh=base.I64_extend_i32_s(Bx)
By=b+104
Bz= *_i32(a,uint32(By))
i0=base.I64_extend_i32_s(Bz<<(uint(ch)%32))
BA=b+116
sE= *_i32(a,uint32(BA))
i1=base.I64_extend_i32_s(sE<<(uint(ch)%32))
BB=b+100
BC= *_i32(a,uint32(BB))
i=base.I64_extend_i32_s(BC<<(uint(ch)%32))
sF= *_i32(a,uint32(Bt))
fe=base.I64_extend_i32_s(sF)
BD= *_i32(a,uint32(Bs))
j=base.I64_extend_i32_s(BD<<(uint(ch)%32))
BE=b+128
BF= *_i32(a,uint32(BE))
BG=19
ff=base.I64_extend_i32_s(BF*BG)
qG=base.I64_extend_i32_s(BF)
BH=b+132
BI= *_i32(a,uint32(BH))
sG=38
k=base.I64_extend_i32_s(BI*sG)
BJ=b+124
sH= *_i32(a,uint32(BJ))
wC=base.I64_extend_i32_s(sH<<(uint(ch)%32))
qH=base.I64_extend_i32_s(sE)
k2=base.I64_extend_i32_s(Bz)
k3=base.I64_extend_i32_s(sH*sG)
wD=base.I64_extend_i32_s(sH)
RL=i*dg+k2*k2+j*dh+k3*wD+ff*base.I64_extend_i32_s(sF<<(uint(ch)%32))+k*i1
fg=33554432
RM=RL+fg
fh=26
RN=i*dh+i0*wB+qH*j+ff*wC+k*fe+RM>>(uint(fh)%64)
k4=16777216
RO=RN+k4
k5=25
RP=dg*wB+dh*i0+i1*i+fe*j+ff*qG+k*wC+RO>>(uint(k5)%64)
RQ=RP+fg
k6=4227858432
arR=RP-RQ&k6
*_u32(a,uint32(Bt))=uint32(arR)
RR=base.I64_extend_i32_s(BC)
wE=base.I64_extend_i32_s(sF*BG)
wF=base.I64_extend_i32_s(Bx<<(uint(ch)%32))
RS=base.I64_extend_i32_s(BD)
RT=base.I64_extend_i32_s(sE*sG)*qH+RS*RS+wE*wF+dg*k3+ff*i0+i*k
RU=RT+fg
RV=i1*wE+j*RR+dh*k3+ff*dg+k*k2+RU>>(uint(fh)%64)
RW=RV+k4
RX=j*k2+i*RR+wE*fe+i1*k3+ff*wF+k*dg+RW>>(uint(k5)%64)
RY=RX+fg
arS=RX-RY&k6
*_u32(a,uint32(By))=uint32(arS)
RZ=i0*qH+dh*dg+i*fe+j*wD+k*qG+RQ>>(uint(fh)%64)
R0=RZ+k4
k7=4261412864
arT=RZ-R0&k7
*_u32(a,uint32(BJ))=uint32(arT)
R1=j*wB+i*k2+fe*k3+ff*i1+k*dh+RY>>(uint(fh)%64)
R2=R1+k4
arU=R1-R2&k7
*_u32(a,uint32(Bu))=uint32(arU)
R3=base.I64_extend_i32_s(BI)
R4=fe*i0+dh*dh+dg*i1+i*wC+j*qG+k*R3+R0>>(uint(k5)%64)
R5=R4+fg
arV=R4-R5&k6
*_u32(a,uint32(BE))=uint32(arV)
R6= -67108864
R7=RL-RM&R6+R2>>(uint(k5)%64)
R8=R7+fg
arW=RN-RO&k7+int64(uint64(R8)>>(uint(fh)%64))
*_u32(a,uint32(BA))=uint32(arW)
arX=R7-R8&k6
*_u32(a,uint32(Bw))=uint32(arX)
R9=dg*fe+qH*wF+i0*wD+i*qG+j*R3+R5>>(uint(fh)%64)
Sa=R9+k4
arY=R9-Sa&k7
*_u32(a,uint32(BH))=uint32(arY)
Sb=RT-RU&R6+Sa>>(uint(k5)%64)*19
Sc=Sb+fg
arZ=RV-RW&k7+int64(uint64(Sc)>>(uint(fh)%64))
*_u32(a,uint32(BB))=uint32(arZ)
ar0=Sb-Sc&k6
*_u32(a,uint32(Bs))=uint32(ar0)
sI=b+96
Fn36970(m,sI,l1,sI)
a=m.M
sJ=b+144
Fn36970(m,sJ,sJ,sI)
a=m.M
BK= *_i32(a,uint32(b+156))
ci=1
di=base.I64_extend_i32_s(BK<<(uint(ci)%32))
wG=base.I64_extend_i32_s(BK)
BL= *_i32(a,uint32(b+160))
dj=base.I64_extend_i32_s(BL)
BM= *_i32(a,uint32(b+152))
i2=base.I64_extend_i32_s(BM<<(uint(ci)%32))
sK= *_i32(a,uint32(b+164))
i3=base.I64_extend_i32_s(sK<<(uint(ci)%32))
BN= *_i32(a,uint32(b+148))
l=base.I64_extend_i32_s(BN<<(uint(ci)%32))
sL= *_i32(a,uint32(b+168))
fi=base.I64_extend_i32_s(sL)
BO= *_i32(a,uint32(sJ))
n=base.I64_extend_i32_s(BO<<(uint(ci)%32))
BP= *_i32(a,uint32(b+176))
BQ=19
fj=base.I64_extend_i32_s(BP*BQ)
qI=base.I64_extend_i32_s(BP)
BR= *_i32(a,uint32(b+180))
sM=38
o=base.I64_extend_i32_s(BR*sM)
sN= *_i32(a,uint32(b+172))
wH=base.I64_extend_i32_s(sN<<(uint(ci)%32))
qJ=base.I64_extend_i32_s(sK)
k8=base.I64_extend_i32_s(BM)
k9=base.I64_extend_i32_s(sN*sM)
wI=base.I64_extend_i32_s(sN)
Sd=l*di+k8*k8+n*dj+k9*wI+fj*base.I64_extend_i32_s(sL<<(uint(ci)%32))+o*i3
fk=33554432
Se=Sd+fk
fl=26
Sf=l*dj+i2*wG+qJ*n+fj*wH+o*fi+Se>>(uint(fl)%64)
la=16777216
Sg=Sf+la
lb=25
Sh=di*wG+dj*i2+i3*l+fi*n+fj*qI+o*wH+Sg>>(uint(lb)%64)
Si=Sh+fk
lc=4227858432
ar1=Sh-Si&lc
*_u32(a,uint32(b+72))=uint32(ar1)
Sj=base.I64_extend_i32_s(BN)
wJ=base.I64_extend_i32_s(sL*BQ)
wK=base.I64_extend_i32_s(BL<<(uint(ci)%32))
Sk=base.I64_extend_i32_s(BO)
Sl=base.I64_extend_i32_s(sK*sM)*qJ+Sk*Sk+wJ*wK+di*k9+fj*i2+l*o
Sm=Sl+fk
Sn=i3*wJ+n*Sj+dj*k9+fj*di+o*k8+Sm>>(uint(fl)%64)
So=Sn+la
Sp=n*k8+l*Sj+wJ*fi+i3*k9+fj*wK+o*di+So>>(uint(lb)%64)
Sq=Sp+fk
ar2=Sp-Sq&lc
*_u32(a,uint32(b+56))=uint32(ar2)
Sr=i2*qJ+dj*di+l*fi+n*wI+o*qI+Si>>(uint(fl)%64)
Ss=Sr+la
ld=4261412864
ar3=Sr-Ss&ld
*_u32(a,uint32(b+76))=uint32(ar3)
St=n*wG+l*k8+fi*k9+fj*i3+o*dj+Sq>>(uint(fl)%64)
Su=St+la
ar4=St-Su&ld
*_u32(a,uint32(b+60))=uint32(ar4)
Sv=base.I64_extend_i32_s(BR)
Sw=fi*i2+dj*dj+di*i3+l*wH+n*qI+o*Sv+Ss>>(uint(lb)%64)
Sx=Sw+fk
ar5=Sw-Sx&lc
*_u32(a,uint32(b+80))=uint32(ar5)
Sy= -67108864
Sz=Sd-Se&Sy+Su>>(uint(lb)%64)
SA=Sz+fk
ar6=Sf-Sg&ld+int64(uint64(SA)>>(uint(fl)%64))
*_u32(a,uint32(b+68))=uint32(ar6)
ar7=Sz-SA&lc
*_u32(a,uint32(b+64))=uint32(ar7)
SB=di*fi+qJ*wK+i2*wI+l*qI+n*Sv+Sx>>(uint(fl)%64)
SC=SB+la
ar8=SB-SC&ld
*_u32(a,uint32(b+84))=uint32(ar8)
SD=Sl-Sm&Sy+SC>>(uint(lb)%64)*19
SE=SD+fk
ar9=Sn-So&ld+int64(uint64(SE)>>(uint(fl)%64))
*_u32(a,uint32(b+52))=uint32(ar9)
asa=SD-SE&lc
*_u32(a,uint32(b+48))=uint32(asa)
sO=b+96
BS=b+48
Fn36970(m,sO,sO,BS)
a=m.M
BT= *_i32(a,uint32(b+108))
cj=1
dk=base.I64_extend_i32_s(BT<<(uint(cj)%32))
wL=base.I64_extend_i32_s(BT)
BU= *_i32(a,uint32(b+112))
dl=base.I64_extend_i32_s(BU)
BV= *_i32(a,uint32(b+104))
i4=base.I64_extend_i32_s(BV<<(uint(cj)%32))
sP= *_i32(a,uint32(b+116))
i5=base.I64_extend_i32_s(sP<<(uint(cj)%32))
BW= *_i32(a,uint32(b+100))
p=base.I64_extend_i32_s(BW<<(uint(cj)%32))
sQ= *_i32(a,uint32(b+120))
fm=base.I64_extend_i32_s(sQ)
BX= *_i32(a,uint32(sO))
q=base.I64_extend_i32_s(BX<<(uint(cj)%32))
BY= *_i32(a,uint32(b+128))
BZ=19
fn=base.I64_extend_i32_s(BY*BZ)
qK=base.I64_extend_i32_s(BY)
B0= *_i32(a,uint32(b+132))
sR=38
r=base.I64_extend_i32_s(B0*sR)
sS= *_i32(a,uint32(b+124))
wM=base.I64_extend_i32_s(sS<<(uint(cj)%32))
qL=base.I64_extend_i32_s(sP)
le=base.I64_extend_i32_s(BV)
lf=base.I64_extend_i32_s(sS*sR)
wN=base.I64_extend_i32_s(sS)
SF=p*dk+le*le+q*dl+lf*wN+fn*base.I64_extend_i32_s(sQ<<(uint(cj)%32))+r*i5
fo=33554432
SG=SF+fo
fp=26
SH=p*dl+i4*wL+qL*q+fn*wM+r*fm+SG>>(uint(fp)%64)
lg=16777216
SI=SH+lg
lh=25
SJ=dk*wL+dl*i4+i5*p+fm*q+fn*qK+r*wM+SI>>(uint(lh)%64)
SK=SJ+fo
li=4227858432
asb=SJ-SK&li
*_u32(a,uint32(b+72))=uint32(asb)
SL=base.I64_extend_i32_s(BW)
wO=base.I64_extend_i32_s(sQ*BZ)
wP=base.I64_extend_i32_s(BU<<(uint(cj)%32))
SM=base.I64_extend_i32_s(BX)
SN=base.I64_extend_i32_s(sP*sR)*qL+SM*SM+wO*wP+dk*lf+fn*i4+p*r
SO=SN+fo
SP=i5*wO+q*SL+dl*lf+fn*dk+r*le+SO>>(uint(fp)%64)
SQ=SP+lg
SR=q*le+p*SL+wO*fm+i5*lf+fn*wP+r*dk+SQ>>(uint(lh)%64)
SS=SR+fo
asc=SR-SS&li
*_u32(a,uint32(b+56))=uint32(asc)
ST=i4*qL+dl*dk+p*fm+q*wN+r*qK+SK>>(uint(fp)%64)
SU=ST+lg
lj=4261412864
asd=ST-SU&lj
*_u32(a,uint32(b+76))=uint32(asd)
SV=q*wL+p*le+fm*lf+fn*i5+r*dl+SS>>(uint(fp)%64)
SW=SV+lg
ase=SV-SW&lj
*_u32(a,uint32(b+60))=uint32(ase)
SX=base.I64_extend_i32_s(B0)
SY=fm*i4+dl*dl+dk*i5+p*wM+q*qK+r*SX+SU>>(uint(lh)%64)
SZ=SY+fo
asf=SY-SZ&li
*_u32(a,uint32(b+80))=uint32(asf)
S0= -67108864
S1=SF-SG&S0+SW>>(uint(lh)%64)
S2=S1+fo
asg=SH-SI&lj+int64(uint64(S2)>>(uint(fp)%64))
*_u32(a,uint32(b+68))=uint32(asg)
ash=S1-S2&li
*_u32(a,uint32(b+64))=uint32(ash)
S3=dk*fm+qL*wP+i4*wN+p*qK+q*SX+SZ>>(uint(fp)%64)
S4=S3+lg
asi=S3-S4&lj
*_u32(a,uint32(b+84))=uint32(asi)
S5=SN-SO&S0+S4>>(uint(lh)%64)*19
S6=S5+fo
asj=SP-SQ&lj+int64(uint64(S6)>>(uint(fp)%64))
*_u32(a,uint32(b+52))=uint32(asj)
ask=S5-S6&li
*_u32(a,uint32(BS))=uint32(ask)
B1=b+48
B2=b+72
B3=b+60
B4= *_i32(a,uint32(B3))
ck=1
dm=base.I64_extend_i32_s(B4<<(uint(ck)%32))
wQ=base.I64_extend_i32_s(B4)
B5=b+64
B6= *_i32(a,uint32(B5))
dn=base.I64_extend_i32_s(B6)
B7=b+56
B8= *_i32(a,uint32(B7))
i6=base.I64_extend_i32_s(B8<<(uint(ck)%32))
B9=b+68
sT= *_i32(a,uint32(B9))
i7=base.I64_extend_i32_s(sT<<(uint(ck)%32))
Ca=b+52
Cb= *_i32(a,uint32(Ca))
s=base.I64_extend_i32_s(Cb<<(uint(ck)%32))
sU= *_i32(a,uint32(B2))
fq=base.I64_extend_i32_s(sU)
Cc= *_i32(a,uint32(B1))
t=base.I64_extend_i32_s(Cc<<(uint(ck)%32))
Cd=b+80
Ce= *_i32(a,uint32(Cd))
Cf=19
fr=base.I64_extend_i32_s(Ce*Cf)
qM=base.I64_extend_i32_s(Ce)
Cg=b+84
Ch= *_i32(a,uint32(Cg))
sV=38
u=base.I64_extend_i32_s(Ch*sV)
Ci=b+76
sW= *_i32(a,uint32(Ci))
wR=base.I64_extend_i32_s(sW<<(uint(ck)%32))
qN=base.I64_extend_i32_s(sT)
lk=base.I64_extend_i32_s(B8)
ll=base.I64_extend_i32_s(sW*sV)
wS=base.I64_extend_i32_s(sW)
S7=s*dm+lk*lk+t*dn+ll*wS+fr*base.I64_extend_i32_s(sU<<(uint(ck)%32))+u*i7
fs=33554432
S8=S7+fs
ft=26
S9=s*dn+i6*wQ+qN*t+fr*wR+u*fq+S8>>(uint(ft)%64)
lm=16777216
Ta=S9+lm
ln=25
Tb=dm*wQ+dn*i6+i7*s+fq*t+fr*qM+u*wR+Ta>>(uint(ln)%64)
Tc=Tb+fs
lo=4227858432
asl=Tb-Tc&lo
*_u32(a,uint32(B2))=uint32(asl)
Td=base.I64_extend_i32_s(Cb)
wT=base.I64_extend_i32_s(sU*Cf)
wU=base.I64_extend_i32_s(B6<<(uint(ck)%32))
Te=base.I64_extend_i32_s(Cc)
Tf=base.I64_extend_i32_s(sT*sV)*qN+Te*Te+wT*wU+dm*ll+fr*i6+s*u
Tg=Tf+fs
Th=i7*wT+t*Td+dn*ll+fr*dm+u*lk+Tg>>(uint(ft)%64)
Ti=Th+lm
Tj=t*lk+s*Td+wT*fq+i7*ll+fr*wU+u*dm+Ti>>(uint(ln)%64)
Tk=Tj+fs
asm=Tj-Tk&lo
*_u32(a,uint32(B7))=uint32(asm)
Tl=i6*qN+dn*dm+s*fq+t*wS+u*qM+Tc>>(uint(ft)%64)
Tm=Tl+lm
lp=4261412864
asn=Tl-Tm&lp
*_u32(a,uint32(Ci))=uint32(asn)
Tn=t*wQ+s*lk+fq*ll+fr*i7+u*dn+Tk>>(uint(ft)%64)
To=Tn+lm
aso=Tn-To&lp
*_u32(a,uint32(B3))=uint32(aso)
Tp=base.I64_extend_i32_s(Ch)
Tq=fq*i6+dn*dn+dm*i7+s*wR+t*qM+u*Tp+Tm>>(uint(ln)%64)
Tr=Tq+fs
asp=Tq-Tr&lo
*_u32(a,uint32(Cd))=uint32(asp)
Ts= -67108864
Tt=S7-S8&Ts+To>>(uint(ln)%64)
Tu=Tt+fs
asq=S9-Ta&lp+int64(uint64(Tu)>>(uint(ft)%64))
*_u32(a,uint32(B9))=uint32(asq)
asr=Tt-Tu&lo
*_u32(a,uint32(B5))=uint32(asr)
Tv=dm*fq+qN*wU+i6*wS+s*qM+t*Tp+Tr>>(uint(ft)%64)
Tw=Tv+lm
ass=Tv-Tw&lp
*_u32(a,uint32(Cg))=uint32(ass)
Tx=Tf-Tg&Ts+Tw>>(uint(ln)%64)*19
Ty=Tx+fs
ast=Th-Ti&lp+int64(uint64(Ty)>>(uint(ft)%64))
*_u32(a,uint32(Ca))=uint32(ast)
asu=Tx-Ty&lo
*_u32(a,uint32(B1))=uint32(asu)
Cj=b+48
Ck=b+72
Cl=b+60
Cm= *_i32(a,uint32(Cl))
cl=1
do=base.I64_extend_i32_s(Cm<<(uint(cl)%32))
wV=base.I64_extend_i32_s(Cm)
Cn=b+64
Co= *_i32(a,uint32(Cn))
dp=base.I64_extend_i32_s(Co)
Cp=b+56
Cq= *_i32(a,uint32(Cp))
i8=base.I64_extend_i32_s(Cq<<(uint(cl)%32))
Cr=b+68
sX= *_i32(a,uint32(Cr))
i9=base.I64_extend_i32_s(sX<<(uint(cl)%32))
Cs=b+52
Ct= *_i32(a,uint32(Cs))
v=base.I64_extend_i32_s(Ct<<(uint(cl)%32))
sY= *_i32(a,uint32(Ck))
fu=base.I64_extend_i32_s(sY)
Cu= *_i32(a,uint32(Cj))
w=base.I64_extend_i32_s(Cu<<(uint(cl)%32))
Cv=b+80
Cw= *_i32(a,uint32(Cv))
Cx=19
fv=base.I64_extend_i32_s(Cw*Cx)
qO=base.I64_extend_i32_s(Cw)
Cy=b+84
Cz= *_i32(a,uint32(Cy))
sZ=38
x=base.I64_extend_i32_s(Cz*sZ)
CA=b+76
s0= *_i32(a,uint32(CA))
wW=base.I64_extend_i32_s(s0<<(uint(cl)%32))
qP=base.I64_extend_i32_s(sX)
lq=base.I64_extend_i32_s(Cq)
lr=base.I64_extend_i32_s(s0*sZ)
wX=base.I64_extend_i32_s(s0)
Tz=v*do+lq*lq+w*dp+lr*wX+fv*base.I64_extend_i32_s(sY<<(uint(cl)%32))+x*i9
fw=33554432
TA=Tz+fw
fx=26
TB=v*dp+i8*wV+qP*w+fv*wW+x*fu+TA>>(uint(fx)%64)
ls=16777216
TC=TB+ls
lt=25
TD=do*wV+dp*i8+i9*v+fu*w+fv*qO+x*wW+TC>>(uint(lt)%64)
TE=TD+fw
lu=4227858432
asv=TD-TE&lu
*_u32(a,uint32(Ck))=uint32(asv)
TF=base.I64_extend_i32_s(Ct)
wY=base.I64_extend_i32_s(sY*Cx)
wZ=base.I64_extend_i32_s(Co<<(uint(cl)%32))
TG=base.I64_extend_i32_s(Cu)
TH=base.I64_extend_i32_s(sX*sZ)*qP+TG*TG+wY*wZ+do*lr+fv*i8+v*x
TI=TH+fw
TJ=i9*wY+w*TF+dp*lr+fv*do+x*lq+TI>>(uint(fx)%64)
TK=TJ+ls
TL=w*lq+v*TF+wY*fu+i9*lr+fv*wZ+x*do+TK>>(uint(lt)%64)
TM=TL+fw
asw=TL-TM&lu
*_u32(a,uint32(Cp))=uint32(asw)
TN=i8*qP+dp*do+v*fu+w*wX+x*qO+TE>>(uint(fx)%64)
TO=TN+ls
lv=4261412864
asx=TN-TO&lv
*_u32(a,uint32(CA))=uint32(asx)
TP=w*wV+v*lq+fu*lr+fv*i9+x*dp+TM>>(uint(fx)%64)
TQ=TP+ls
asy=TP-TQ&lv
*_u32(a,uint32(Cl))=uint32(asy)
TR=base.I64_extend_i32_s(Cz)
TS=fu*i8+dp*dp+do*i9+v*wW+w*qO+x*TR+TO>>(uint(lt)%64)
TT=TS+fw
asz=TS-TT&lu
*_u32(a,uint32(Cv))=uint32(asz)
TU= -67108864
TV=Tz-TA&TU+TQ>>(uint(lt)%64)
TW=TV+fw
asA=TB-TC&lv+int64(uint64(TW)>>(uint(fx)%64))
*_u32(a,uint32(Cr))=uint32(asA)
asB=TV-TW&lu
*_u32(a,uint32(Cn))=uint32(asB)
TX=do*fu+qP*wZ+i8*wX+v*qO+w*TR+TT>>(uint(fx)%64)
TY=TX+ls
asC=TX-TY&lv
*_u32(a,uint32(Cy))=uint32(asC)
TZ=TH-TI&TU+TY>>(uint(lt)%64)*19
T0=TZ+fw
asD=TJ-TK&lv+int64(uint64(T0)>>(uint(fx)%64))
*_u32(a,uint32(Cs))=uint32(asD)
asE=TZ-T0&lu
*_u32(a,uint32(Cj))=uint32(asE)
CB=b+48
CC=b+72
CD=b+60
CE= *_i32(a,uint32(CD))
cm=1
dq=base.I64_extend_i32_s(CE<<(uint(cm)%32))
w0=base.I64_extend_i32_s(CE)
CF=b+64
CG= *_i32(a,uint32(CF))
dr=base.I64_extend_i32_s(CG)
CH=b+56
CI= *_i32(a,uint32(CH))
ja=base.I64_extend_i32_s(CI<<(uint(cm)%32))
CJ=b+68
s1= *_i32(a,uint32(CJ))
jb=base.I64_extend_i32_s(s1<<(uint(cm)%32))
CK=b+52
CL= *_i32(a,uint32(CK))
y=base.I64_extend_i32_s(CL<<(uint(cm)%32))
s2= *_i32(a,uint32(CC))
fy=base.I64_extend_i32_s(s2)
CM= *_i32(a,uint32(CB))
z=base.I64_extend_i32_s(CM<<(uint(cm)%32))
CN=b+80
CO= *_i32(a,uint32(CN))
CP=19
fz=base.I64_extend_i32_s(CO*CP)
qQ=base.I64_extend_i32_s(CO)
CQ=b+84
CR= *_i32(a,uint32(CQ))
s3=38
A=base.I64_extend_i32_s(CR*s3)
CS=b+76
s4= *_i32(a,uint32(CS))
w1=base.I64_extend_i32_s(s4<<(uint(cm)%32))
qR=base.I64_extend_i32_s(s1)
lw=base.I64_extend_i32_s(CI)
lx=base.I64_extend_i32_s(s4*s3)
w2=base.I64_extend_i32_s(s4)
T1=y*dq+lw*lw+z*dr+lx*w2+fz*base.I64_extend_i32_s(s2<<(uint(cm)%32))+A*jb
fA=33554432
T2=T1+fA
fB=26
T3=y*dr+ja*w0+qR*z+fz*w1+A*fy+T2>>(uint(fB)%64)
ly=16777216
T4=T3+ly
lz=25
T5=dq*w0+dr*ja+jb*y+fy*z+fz*qQ+A*w1+T4>>(uint(lz)%64)
T6=T5+fA
lA=4227858432
asF=T5-T6&lA
*_u32(a,uint32(CC))=uint32(asF)
T7=base.I64_extend_i32_s(CL)
w3=base.I64_extend_i32_s(s2*CP)
w4=base.I64_extend_i32_s(CG<<(uint(cm)%32))
T8=base.I64_extend_i32_s(CM)
T9=base.I64_extend_i32_s(s1*s3)*qR+T8*T8+w3*w4+dq*lx+fz*ja+y*A
Ua=T9+fA
Ub=jb*w3+z*T7+dr*lx+fz*dq+A*lw+Ua>>(uint(fB)%64)
Uc=Ub+ly
Ud=z*lw+y*T7+w3*fy+jb*lx+fz*w4+A*dq+Uc>>(uint(lz)%64)
Ue=Ud+fA
asG=Ud-Ue&lA
*_u32(a,uint32(CH))=uint32(asG)
Uf=ja*qR+dr*dq+y*fy+z*w2+A*qQ+T6>>(uint(fB)%64)
Ug=Uf+ly
lB=4261412864
asH=Uf-Ug&lB
*_u32(a,uint32(CS))=uint32(asH)
Uh=z*w0+y*lw+fy*lx+fz*jb+A*dr+Ue>>(uint(fB)%64)
Ui=Uh+ly
asI=Uh-Ui&lB
*_u32(a,uint32(CD))=uint32(asI)
Uj=base.I64_extend_i32_s(CR)
Uk=fy*ja+dr*dr+dq*jb+y*w1+z*qQ+A*Uj+Ug>>(uint(lz)%64)
Ul=Uk+fA
asJ=Uk-Ul&lA
*_u32(a,uint32(CN))=uint32(asJ)
Um= -67108864
Un=T1-T2&Um+Ui>>(uint(lz)%64)
Uo=Un+fA
asK=T3-T4&lB+int64(uint64(Uo)>>(uint(fB)%64))
*_u32(a,uint32(CJ))=uint32(asK)
asL=Un-Uo&lA
*_u32(a,uint32(CF))=uint32(asL)
Up=dq*fy+qR*w4+ja*w2+y*qQ+z*Uj+Ul>>(uint(fB)%64)
Uq=Up+ly
asM=Up-Uq&lB
*_u32(a,uint32(CQ))=uint32(asM)
Ur=T9-Ua&Um+Uq>>(uint(lz)%64)*19
Us=Ur+fA
asN=Ub-Uc&lB+int64(uint64(Us)>>(uint(fB)%64))
*_u32(a,uint32(CK))=uint32(asN)
asO=Ur-Us&lA
*_u32(a,uint32(CB))=uint32(asO)
CT=b+48
CU=b+72
CV=b+60
CW= *_i32(a,uint32(CV))
cn=1
ds=base.I64_extend_i32_s(CW<<(uint(cn)%32))
w5=base.I64_extend_i32_s(CW)
CX=b+64
CY= *_i32(a,uint32(CX))
dt=base.I64_extend_i32_s(CY)
CZ=b+56
C0= *_i32(a,uint32(CZ))
jc=base.I64_extend_i32_s(C0<<(uint(cn)%32))
C1=b+68
s5= *_i32(a,uint32(C1))
jd=base.I64_extend_i32_s(s5<<(uint(cn)%32))
C2=b+52
C3= *_i32(a,uint32(C2))
B=base.I64_extend_i32_s(C3<<(uint(cn)%32))
s6= *_i32(a,uint32(CU))
fC=base.I64_extend_i32_s(s6)
C4= *_i32(a,uint32(CT))
C=base.I64_extend_i32_s(C4<<(uint(cn)%32))
C5=b+80
C6= *_i32(a,uint32(C5))
C7=19
fD=base.I64_extend_i32_s(C6*C7)
qS=base.I64_extend_i32_s(C6)
C8=b+84
C9= *_i32(a,uint32(C8))
s7=38
D=base.I64_extend_i32_s(C9*s7)
Da=b+76
s8= *_i32(a,uint32(Da))
w6=base.I64_extend_i32_s(s8<<(uint(cn)%32))
qT=base.I64_extend_i32_s(s5)
lC=base.I64_extend_i32_s(C0)
lD=base.I64_extend_i32_s(s8*s7)
w7=base.I64_extend_i32_s(s8)
Ut=B*ds+lC*lC+C*dt+lD*w7+fD*base.I64_extend_i32_s(s6<<(uint(cn)%32))+D*jd
fE=33554432
Uu=Ut+fE
fF=26
Uv=B*dt+jc*w5+qT*C+fD*w6+D*fC+Uu>>(uint(fF)%64)
lE=16777216
Uw=Uv+lE
lF=25
Ux=ds*w5+dt*jc+jd*B+fC*C+fD*qS+D*w6+Uw>>(uint(lF)%64)
Uy=Ux+fE
lG=4227858432
asP=Ux-Uy&lG
*_u32(a,uint32(CU))=uint32(asP)
Uz=base.I64_extend_i32_s(C3)
w8=base.I64_extend_i32_s(s6*C7)
w9=base.I64_extend_i32_s(CY<<(uint(cn)%32))
UA=base.I64_extend_i32_s(C4)
UB=base.I64_extend_i32_s(s5*s7)*qT+UA*UA+w8*w9+ds*lD+fD*jc+B*D
UC=UB+fE
UD=jd*w8+C*Uz+dt*lD+fD*ds+D*lC+UC>>(uint(fF)%64)
UE=UD+lE
UF=C*lC+B*Uz+w8*fC+jd*lD+fD*w9+D*ds+UE>>(uint(lF)%64)
UG=UF+fE
asQ=UF-UG&lG
*_u32(a,uint32(CZ))=uint32(asQ)
UH=jc*qT+dt*ds+B*fC+C*w7+D*qS+Uy>>(uint(fF)%64)
UI=UH+lE
lH=4261412864
asR=UH-UI&lH
*_u32(a,uint32(Da))=uint32(asR)
UJ=C*w5+B*lC+fC*lD+fD*jd+D*dt+UG>>(uint(fF)%64)
UK=UJ+lE
asS=UJ-UK&lH
*_u32(a,uint32(CV))=uint32(asS)
UL=base.I64_extend_i32_s(C9)
UM=fC*jc+dt*dt+ds*jd+B*w6+C*qS+D*UL+UI>>(uint(lF)%64)
UN=UM+fE
asT=UM-UN&lG
*_u32(a,uint32(C5))=uint32(asT)
UO= -67108864
UP=Ut-Uu&UO+UK>>(uint(lF)%64)
UQ=UP+fE
asU=Uv-Uw&lH+int64(uint64(UQ)>>(uint(fF)%64))
*_u32(a,uint32(C1))=uint32(asU)
asV=UP-UQ&lG
*_u32(a,uint32(CX))=uint32(asV)
UR=ds*fC+qT*w9+jc*w7+B*qS+C*UL+UN>>(uint(fF)%64)
US=UR+lE
asW=UR-US&lH
*_u32(a,uint32(C8))=uint32(asW)
UT=UB-UC&UO+US>>(uint(lF)%64)*19
UU=UT+fE
asX=UD-UE&lH+int64(uint64(UU)>>(uint(fF)%64))
*_u32(a,uint32(C2))=uint32(asX)
asY=UT-UU&lG
*_u32(a,uint32(CT))=uint32(asY)
s9=b+96
Db=b+48
Fn36970(m,s9,Db,s9)
a=m.M
Dc= *_i32(a,uint32(b+108))
co=1
du=base.I64_extend_i32_s(Dc<<(uint(co)%32))
xa=base.I64_extend_i32_s(Dc)
Dd= *_i32(a,uint32(b+112))
dv=base.I64_extend_i32_s(Dd)
De= *_i32(a,uint32(b+104))
je=base.I64_extend_i32_s(De<<(uint(co)%32))
ta= *_i32(a,uint32(b+116))
jf=base.I64_extend_i32_s(ta<<(uint(co)%32))
Df= *_i32(a,uint32(b+100))
E=base.I64_extend_i32_s(Df<<(uint(co)%32))
tb= *_i32(a,uint32(b+120))
fG=base.I64_extend_i32_s(tb)
Dg= *_i32(a,uint32(s9))
F=base.I64_extend_i32_s(Dg<<(uint(co)%32))
Dh= *_i32(a,uint32(b+128))
Di=19
fH=base.I64_extend_i32_s(Dh*Di)
qU=base.I64_extend_i32_s(Dh)
Dj= *_i32(a,uint32(b+132))
tc=38
G=base.I64_extend_i32_s(Dj*tc)
td= *_i32(a,uint32(b+124))
xb=base.I64_extend_i32_s(td<<(uint(co)%32))
qV=base.I64_extend_i32_s(ta)
lI=base.I64_extend_i32_s(De)
lJ=base.I64_extend_i32_s(td*tc)
xc=base.I64_extend_i32_s(td)
UV=E*du+lI*lI+F*dv+lJ*xc+fH*base.I64_extend_i32_s(tb<<(uint(co)%32))+G*jf
fI=33554432
UW=UV+fI
fJ=26
UX=E*dv+je*xa+qV*F+fH*xb+G*fG+UW>>(uint(fJ)%64)
lK=16777216
UY=UX+lK
lL=25
UZ=du*xa+dv*je+jf*E+fG*F+fH*qU+G*xb+UY>>(uint(lL)%64)
U0=UZ+fI
lM=4227858432
asZ=UZ-U0&lM
*_u32(a,uint32(b+72))=uint32(asZ)
U1=base.I64_extend_i32_s(Df)
xd=base.I64_extend_i32_s(tb*Di)
xe=base.I64_extend_i32_s(Dd<<(uint(co)%32))
U2=base.I64_extend_i32_s(Dg)
U3=base.I64_extend_i32_s(ta*tc)*qV+U2*U2+xd*xe+du*lJ+fH*je+E*G
U4=U3+fI
U5=jf*xd+F*U1+dv*lJ+fH*du+G*lI+U4>>(uint(fJ)%64)
U6=U5+lK
U7=F*lI+E*U1+xd*fG+jf*lJ+fH*xe+G*du+U6>>(uint(lL)%64)
U8=U7+fI
as0=U7-U8&lM
*_u32(a,uint32(b+56))=uint32(as0)
U9=je*qV+dv*du+E*fG+F*xc+G*qU+U0>>(uint(fJ)%64)
Va=U9+lK
lN=4261412864
as1=U9-Va&lN
*_u32(a,uint32(b+76))=uint32(as1)
Vb=F*xa+E*lI+fG*lJ+fH*jf+G*dv+U8>>(uint(fJ)%64)
Vc=Vb+lK
as2=Vb-Vc&lN
*_u32(a,uint32(b+60))=uint32(as2)
Vd=base.I64_extend_i32_s(Dj)
Ve=fG*je+dv*dv+du*jf+E*xb+F*qU+G*Vd+Va>>(uint(lL)%64)
Vf=Ve+fI
as3=Ve-Vf&lM
*_u32(a,uint32(b+80))=uint32(as3)
Vg= -67108864
Vh=UV-UW&Vg+Vc>>(uint(lL)%64)
Vi=Vh+fI
as4=UX-UY&lN+int64(uint64(Vi)>>(uint(fJ)%64))
*_u32(a,uint32(b+68))=uint32(as4)
as5=Vh-Vi&lM
*_u32(a,uint32(b+64))=uint32(as5)
Vj=du*fG+qV*xe+je*xc+E*qU+F*Vd+Vf>>(uint(fJ)%64)
Vk=Vj+lK
as6=Vj-Vk&lN
*_u32(a,uint32(b+84))=uint32(as6)
Vl=U3-U4&Vg+Vk>>(uint(lL)%64)*19
Vm=Vl+fI
as7=U5-U6&lN+int64(uint64(Vm)>>(uint(fJ)%64))
*_u32(a,uint32(b+52))=uint32(as7)
as8=Vl-Vm&lM
*_u32(a,uint32(Db))=uint32(as8)
Dk=b+48
Dl=b+72
Dm=b+60
Dn= *_i32(a,uint32(Dm))
cp=1
dw=base.I64_extend_i32_s(Dn<<(uint(cp)%32))
xf=base.I64_extend_i32_s(Dn)
Do=b+64
Dp= *_i32(a,uint32(Do))
dx=base.I64_extend_i32_s(Dp)
Dq=b+56
Dr= *_i32(a,uint32(Dq))
jg=base.I64_extend_i32_s(Dr<<(uint(cp)%32))
Ds=b+68
te= *_i32(a,uint32(Ds))
jh=base.I64_extend_i32_s(te<<(uint(cp)%32))
Dt=b+52
Du= *_i32(a,uint32(Dt))
H=base.I64_extend_i32_s(Du<<(uint(cp)%32))
tf= *_i32(a,uint32(Dl))
fK=base.I64_extend_i32_s(tf)
Dv= *_i32(a,uint32(Dk))
I=base.I64_extend_i32_s(Dv<<(uint(cp)%32))
Dw=b+80
Dx= *_i32(a,uint32(Dw))
Dy=19
fL=base.I64_extend_i32_s(Dx*Dy)
qW=base.I64_extend_i32_s(Dx)
Dz=b+84
DA= *_i32(a,uint32(Dz))
tg=38
J=base.I64_extend_i32_s(DA*tg)
DB=b+76
th= *_i32(a,uint32(DB))
xg=base.I64_extend_i32_s(th<<(uint(cp)%32))
qX=base.I64_extend_i32_s(te)
lO=base.I64_extend_i32_s(Dr)
lP=base.I64_extend_i32_s(th*tg)
xh=base.I64_extend_i32_s(th)
Vn=H*dw+lO*lO+I*dx+lP*xh+fL*base.I64_extend_i32_s(tf<<(uint(cp)%32))+J*jh
fM=33554432
Vo=Vn+fM
fN=26
Vp=H*dx+jg*xf+qX*I+fL*xg+J*fK+Vo>>(uint(fN)%64)
lQ=16777216
Vq=Vp+lQ
lR=25
Vr=dw*xf+dx*jg+jh*H+fK*I+fL*qW+J*xg+Vq>>(uint(lR)%64)
Vs=Vr+fM
lS=4227858432
as9=Vr-Vs&lS
*_u32(a,uint32(Dl))=uint32(as9)
Vt=base.I64_extend_i32_s(Du)
xi=base.I64_extend_i32_s(tf*Dy)
xj=base.I64_extend_i32_s(Dp<<(uint(cp)%32))
Vu=base.I64_extend_i32_s(Dv)
Vv=base.I64_extend_i32_s(te*tg)*qX+Vu*Vu+xi*xj+dw*lP+fL*jg+H*J
Vw=Vv+fM
Vx=jh*xi+I*Vt+dx*lP+fL*dw+J*lO+Vw>>(uint(fN)%64)
Vy=Vx+lQ
Vz=I*lO+H*Vt+xi*fK+jh*lP+fL*xj+J*dw+Vy>>(uint(lR)%64)
VA=Vz+fM
ata=Vz-VA&lS
*_u32(a,uint32(Dq))=uint32(ata)
VB=jg*qX+dx*dw+H*fK+I*xh+J*qW+Vs>>(uint(fN)%64)
VC=VB+lQ
lT=4261412864
atb=VB-VC&lT
*_u32(a,uint32(DB))=uint32(atb)
VD=I*xf+H*lO+fK*lP+fL*jh+J*dx+VA>>(uint(fN)%64)
VE=VD+lQ
atc=VD-VE&lT
*_u32(a,uint32(Dm))=uint32(atc)
VF=base.I64_extend_i32_s(DA)
VG=fK*jg+dx*dx+dw*jh+H*xg+I*qW+J*VF+VC>>(uint(lR)%64)
VH=VG+fM
atd=VG-VH&lS
*_u32(a,uint32(Dw))=uint32(atd)
VI= -67108864
VJ=Vn-Vo&VI+VE>>(uint(lR)%64)
VK=VJ+fM
ate=Vp-Vq&lT+int64(uint64(VK)>>(uint(fN)%64))
*_u32(a,uint32(Ds))=uint32(ate)
atf=VJ-VK&lS
*_u32(a,uint32(Do))=uint32(atf)
VL=dw*fK+qX*xj+jg*xh+H*qW+I*VF+VH>>(uint(fN)%64)
VM=VL+lQ
atg=VL-VM&lT
*_u32(a,uint32(Dz))=uint32(atg)
VN=Vv-Vw&VI+VM>>(uint(lR)%64)*19
VO=VN+fM
ath=Vx-Vy&lT+int64(uint64(VO)>>(uint(fN)%64))
*_u32(a,uint32(Dt))=uint32(ath)
ati=VN-VO&lS
*_u32(a,uint32(Dk))=uint32(ati)
DC=b+48
DD=b+72
DE=b+60
DF= *_i32(a,uint32(DE))
cq=1
dy=base.I64_extend_i32_s(DF<<(uint(cq)%32))
xk=base.I64_extend_i32_s(DF)
DG=b+64
DH= *_i32(a,uint32(DG))
dz=base.I64_extend_i32_s(DH)
DI=b+56
DJ= *_i32(a,uint32(DI))
ji=base.I64_extend_i32_s(DJ<<(uint(cq)%32))
DK=b+68
ti= *_i32(a,uint32(DK))
jj=base.I64_extend_i32_s(ti<<(uint(cq)%32))
DL=b+52
DM= *_i32(a,uint32(DL))
K=base.I64_extend_i32_s(DM<<(uint(cq)%32))
tj= *_i32(a,uint32(DD))
fO=base.I64_extend_i32_s(tj)
DN= *_i32(a,uint32(DC))
L=base.I64_extend_i32_s(DN<<(uint(cq)%32))
DO=b+80
DP= *_i32(a,uint32(DO))
DQ=19
fP=base.I64_extend_i32_s(DP*DQ)
qY=base.I64_extend_i32_s(DP)
DR=b+84
DS= *_i32(a,uint32(DR))
tk=38
N=base.I64_extend_i32_s(DS*tk)
DT=b+76
tl= *_i32(a,uint32(DT))
xl=base.I64_extend_i32_s(tl<<(uint(cq)%32))
qZ=base.I64_extend_i32_s(ti)
lU=base.I64_extend_i32_s(DJ)
lV=base.I64_extend_i32_s(tl*tk)
xm=base.I64_extend_i32_s(tl)
VP=K*dy+lU*lU+L*dz+lV*xm+fP*base.I64_extend_i32_s(tj<<(uint(cq)%32))+N*jj
fQ=33554432
VQ=VP+fQ
fR=26
VR=K*dz+ji*xk+qZ*L+fP*xl+N*fO+VQ>>(uint(fR)%64)
lW=16777216
VS=VR+lW
lX=25
VT=dy*xk+dz*ji+jj*K+fO*L+fP*qY+N*xl+VS>>(uint(lX)%64)
VU=VT+fQ
lY=4227858432
atj=VT-VU&lY
*_u32(a,uint32(DD))=uint32(atj)
VV=base.I64_extend_i32_s(DM)
xn=base.I64_extend_i32_s(tj*DQ)
xo=base.I64_extend_i32_s(DH<<(uint(cq)%32))
VW=base.I64_extend_i32_s(DN)
VX=base.I64_extend_i32_s(ti*tk)*qZ+VW*VW+xn*xo+dy*lV+fP*ji+K*N
VY=VX+fQ
VZ=jj*xn+L*VV+dz*lV+fP*dy+N*lU+VY>>(uint(fR)%64)
V0=VZ+lW
V1=L*lU+K*VV+xn*fO+jj*lV+fP*xo+N*dy+V0>>(uint(lX)%64)
V2=V1+fQ
atk=V1-V2&lY
*_u32(a,uint32(DI))=uint32(atk)
V3=ji*qZ+dz*dy+K*fO+L*xm+N*qY+VU>>(uint(fR)%64)
V4=V3+lW
lZ=4261412864
atl=V3-V4&lZ
*_u32(a,uint32(DT))=uint32(atl)
V5=L*xk+K*lU+fO*lV+fP*jj+N*dz+V2>>(uint(fR)%64)
V6=V5+lW
atm=V5-V6&lZ
*_u32(a,uint32(DE))=uint32(atm)
V7=base.I64_extend_i32_s(DS)
V8=fO*ji+dz*dz+dy*jj+K*xl+L*qY+N*V7+V4>>(uint(lX)%64)
V9=V8+fQ
atn=V8-V9&lY
*_u32(a,uint32(DO))=uint32(atn)
Wa= -67108864
Wb=VP-VQ&Wa+V6>>(uint(lX)%64)
Wc=Wb+fQ
ato=VR-VS&lZ+int64(uint64(Wc)>>(uint(fR)%64))
*_u32(a,uint32(DK))=uint32(ato)
atp=Wb-Wc&lY
*_u32(a,uint32(DG))=uint32(atp)
Wd=dy*fO+qZ*xo+ji*xm+K*qY+L*V7+V9>>(uint(fR)%64)
We=Wd+lW
atq=Wd-We&lZ
*_u32(a,uint32(DR))=uint32(atq)
Wf=VX-VY&Wa+We>>(uint(lX)%64)*19
Wg=Wf+fQ
atr=VZ-V0&lZ+int64(uint64(Wg)>>(uint(fR)%64))
*_u32(a,uint32(DL))=uint32(atr)
ats=Wf-Wg&lY
*_u32(a,uint32(DC))=uint32(ats)
DU=b+48
DV=b+72
DW=b+60
DX= *_i32(a,uint32(DW))
cr=1
dA=base.I64_extend_i32_s(DX<<(uint(cr)%32))
xp=base.I64_extend_i32_s(DX)
DY=b+64
DZ= *_i32(a,uint32(DY))
dB=base.I64_extend_i32_s(DZ)
D0=b+56
D1= *_i32(a,uint32(D0))
jk=base.I64_extend_i32_s(D1<<(uint(cr)%32))
D2=b+68
tm= *_i32(a,uint32(D2))
jl=base.I64_extend_i32_s(tm<<(uint(cr)%32))
D3=b+52
D4= *_i32(a,uint32(D3))
O=base.I64_extend_i32_s(D4<<(uint(cr)%32))
tn= *_i32(a,uint32(DV))
fS=base.I64_extend_i32_s(tn)
D5= *_i32(a,uint32(DU))
P=base.I64_extend_i32_s(D5<<(uint(cr)%32))
D6=b+80
D7= *_i32(a,uint32(D6))
D8=19
fT=base.I64_extend_i32_s(D7*D8)
q0=base.I64_extend_i32_s(D7)
D9=b+84
Ea= *_i32(a,uint32(D9))
to=38
Q=base.I64_extend_i32_s(Ea*to)
Eb=b+76
tp= *_i32(a,uint32(Eb))
xq=base.I64_extend_i32_s(tp<<(uint(cr)%32))
q1=base.I64_extend_i32_s(tm)
l2=base.I64_extend_i32_s(D1)
l3=base.I64_extend_i32_s(tp*to)
xr=base.I64_extend_i32_s(tp)
Wh=O*dA+l2*l2+P*dB+l3*xr+fT*base.I64_extend_i32_s(tn<<(uint(cr)%32))+Q*jl
fU=33554432
Wi=Wh+fU
fV=26
Wj=O*dB+jk*xp+q1*P+fT*xq+Q*fS+Wi>>(uint(fV)%64)
l4=16777216
Wk=Wj+l4
l5=25
Wl=dA*xp+dB*jk+jl*O+fS*P+fT*q0+Q*xq+Wk>>(uint(l5)%64)
Wm=Wl+fU
l6=4227858432
att=Wl-Wm&l6
*_u32(a,uint32(DV))=uint32(att)
Wn=base.I64_extend_i32_s(D4)
xs=base.I64_extend_i32_s(tn*D8)
xt=base.I64_extend_i32_s(DZ<<(uint(cr)%32))
Wo=base.I64_extend_i32_s(D5)
Wp=base.I64_extend_i32_s(tm*to)*q1+Wo*Wo+xs*xt+dA*l3+fT*jk+O*Q
Wq=Wp+fU
Wr=jl*xs+P*Wn+dB*l3+fT*dA+Q*l2+Wq>>(uint(fV)%64)
Ws=Wr+l4
Wt=P*l2+O*Wn+xs*fS+jl*l3+fT*xt+Q*dA+Ws>>(uint(l5)%64)
Wu=Wt+fU
atu=Wt-Wu&l6
*_u32(a,uint32(D0))=uint32(atu)
Wv=jk*q1+dB*dA+O*fS+P*xr+Q*q0+Wm>>(uint(fV)%64)
Ww=Wv+l4
l7=4261412864
atv=Wv-Ww&l7
*_u32(a,uint32(Eb))=uint32(atv)
Wx=P*xp+O*l2+fS*l3+fT*jl+Q*dB+Wu>>(uint(fV)%64)
Wy=Wx+l4
atw=Wx-Wy&l7
*_u32(a,uint32(DW))=uint32(atw)
Wz=base.I64_extend_i32_s(Ea)
WA=fS*jk+dB*dB+dA*jl+O*xq+P*q0+Q*Wz+Ww>>(uint(l5)%64)
WB=WA+fU
atx=WA-WB&l6
*_u32(a,uint32(D6))=uint32(atx)
WC= -67108864
WD=Wh-Wi&WC+Wy>>(uint(l5)%64)
WE=WD+fU
aty=Wj-Wk&l7+int64(uint64(WE)>>(uint(fV)%64))
*_u32(a,uint32(D2))=uint32(aty)
atz=WD-WE&l6
*_u32(a,uint32(DY))=uint32(atz)
WF=dA*fS+q1*xt+jk*xr+O*q0+P*Wz+WB>>(uint(fV)%64)
WG=WF+l4
atA=WF-WG&l7
*_u32(a,uint32(D9))=uint32(atA)
WH=Wp-Wq&WC+WG>>(uint(l5)%64)*19
WI=WH+fU
atB=Wr-Ws&l7+int64(uint64(WI)>>(uint(fV)%64))
*_u32(a,uint32(D3))=uint32(atB)
atC=WH-WI&l6
*_u32(a,uint32(DU))=uint32(atC)
Ec=b+48
Ed=b+72
Ee=b+60
Ef= *_i32(a,uint32(Ee))
cs=1
dC=base.I64_extend_i32_s(Ef<<(uint(cs)%32))
xu=base.I64_extend_i32_s(Ef)
Eg=b+64
Eh= *_i32(a,uint32(Eg))
dD=base.I64_extend_i32_s(Eh)
Ei=b+56
Ej= *_i32(a,uint32(Ei))
jm=base.I64_extend_i32_s(Ej<<(uint(cs)%32))
Ek=b+68
tq= *_i32(a,uint32(Ek))
jn=base.I64_extend_i32_s(tq<<(uint(cs)%32))
El=b+52
Em= *_i32(a,uint32(El))
R=base.I64_extend_i32_s(Em<<(uint(cs)%32))
tr= *_i32(a,uint32(Ed))
fW=base.I64_extend_i32_s(tr)
En= *_i32(a,uint32(Ec))
S=base.I64_extend_i32_s(En<<(uint(cs)%32))
Eo=b+80
Ep= *_i32(a,uint32(Eo))
Eq=19
fX=base.I64_extend_i32_s(Ep*Eq)
q2=base.I64_extend_i32_s(Ep)
Er=b+84
Es= *_i32(a,uint32(Er))
ts=38
T=base.I64_extend_i32_s(Es*ts)
Et=b+76
tt= *_i32(a,uint32(Et))
xv=base.I64_extend_i32_s(tt<<(uint(cs)%32))
q3=base.I64_extend_i32_s(tq)
l8=base.I64_extend_i32_s(Ej)
l9=base.I64_extend_i32_s(tt*ts)
xw=base.I64_extend_i32_s(tt)
WJ=R*dC+l8*l8+S*dD+l9*xw+fX*base.I64_extend_i32_s(tr<<(uint(cs)%32))+T*jn
fY=33554432
WK=WJ+fY
fZ=26
WL=R*dD+jm*xu+q3*S+fX*xv+T*fW+WK>>(uint(fZ)%64)
ma=16777216
WM=WL+ma
mb=25
WN=dC*xu+dD*jm+jn*R+fW*S+fX*q2+T*xv+WM>>(uint(mb)%64)
WO=WN+fY
mc=4227858432
atD=WN-WO&mc
*_u32(a,uint32(Ed))=uint32(atD)
WP=base.I64_extend_i32_s(Em)
xx=base.I64_extend_i32_s(tr*Eq)
xy=base.I64_extend_i32_s(Eh<<(uint(cs)%32))
WQ=base.I64_extend_i32_s(En)
WR=base.I64_extend_i32_s(tq*ts)*q3+WQ*WQ+xx*xy+dC*l9+fX*jm+R*T
WS=WR+fY
WT=jn*xx+S*WP+dD*l9+fX*dC+T*l8+WS>>(uint(fZ)%64)
WU=WT+ma
WV=S*l8+R*WP+xx*fW+jn*l9+fX*xy+T*dC+WU>>(uint(mb)%64)
WW=WV+fY
atE=WV-WW&mc
*_u32(a,uint32(Ei))=uint32(atE)
WX=jm*q3+dD*dC+R*fW+S*xw+T*q2+WO>>(uint(fZ)%64)
WY=WX+ma
md=4261412864
atF=WX-WY&md
*_u32(a,uint32(Et))=uint32(atF)
WZ=S*xu+R*l8+fW*l9+fX*jn+T*dD+WW>>(uint(fZ)%64)
W0=WZ+ma
atG=WZ-W0&md
*_u32(a,uint32(Ee))=uint32(atG)
W1=base.I64_extend_i32_s(Es)
W2=fW*jm+dD*dD+dC*jn+R*xv+S*q2+T*W1+WY>>(uint(mb)%64)
W3=W2+fY
atH=W2-W3&mc
*_u32(a,uint32(Eo))=uint32(atH)
W4= -67108864
W5=WJ-WK&W4+W0>>(uint(mb)%64)
W6=W5+fY
atI=WL-WM&md+int64(uint64(W6)>>(uint(fZ)%64))
*_u32(a,uint32(Ek))=uint32(atI)
atJ=W5-W6&mc
*_u32(a,uint32(Eg))=uint32(atJ)
W7=dC*fW+q3*xy+jm*xw+R*q2+S*W1+W3>>(uint(fZ)%64)
W8=W7+ma
atK=W7-W8&md
*_u32(a,uint32(Er))=uint32(atK)
W9=WR-WS&W4+W8>>(uint(mb)%64)*19
Xa=W9+fY
atL=WT-WU&md+int64(uint64(Xa)>>(uint(fZ)%64))
*_u32(a,uint32(El))=uint32(atL)
atM=W9-Xa&mc
*_u32(a,uint32(Ec))=uint32(atM)
Eu=b+48
Ev=b+72
Ew=b+60
Ex= *_i32(a,uint32(Ew))
ct=1
dE=base.I64_extend_i32_s(Ex<<(uint(ct)%32))
xz=base.I64_extend_i32_s(Ex)
Ey=b+64
Ez= *_i32(a,uint32(Ey))
dF=base.I64_extend_i32_s(Ez)
EA=b+56
EB= *_i32(a,uint32(EA))
jo=base.I64_extend_i32_s(EB<<(uint(ct)%32))
EC=b+68
tu= *_i32(a,uint32(EC))
jp=base.I64_extend_i32_s(tu<<(uint(ct)%32))
ED=b+52
EE= *_i32(a,uint32(ED))
U=base.I64_extend_i32_s(EE<<(uint(ct)%32))
tv= *_i32(a,uint32(Ev))
f0=base.I64_extend_i32_s(tv)
EF= *_i32(a,uint32(Eu))
V=base.I64_extend_i32_s(EF<<(uint(ct)%32))
EG=b+80
EH= *_i32(a,uint32(EG))
EI=19
f1=base.I64_extend_i32_s(EH*EI)
q4=base.I64_extend_i32_s(EH)
EJ=b+84
EK= *_i32(a,uint32(EJ))
tw=38
W=base.I64_extend_i32_s(EK*tw)
EL=b+76
tx= *_i32(a,uint32(EL))
xA=base.I64_extend_i32_s(tx<<(uint(ct)%32))
q5=base.I64_extend_i32_s(tu)
me=base.I64_extend_i32_s(EB)
mf=base.I64_extend_i32_s(tx*tw)
xB=base.I64_extend_i32_s(tx)
Xb=U*dE+me*me+V*dF+mf*xB+f1*base.I64_extend_i32_s(tv<<(uint(ct)%32))+W*jp
f2=33554432
Xc=Xb+f2
f3=26
Xd=U*dF+jo*xz+q5*V+f1*xA+W*f0+Xc>>(uint(f3)%64)
mg=16777216
Xe=Xd+mg
mh=25
Xf=dE*xz+dF*jo+jp*U+f0*V+f1*q4+W*xA+Xe>>(uint(mh)%64)
Xg=Xf+f2
mi=4227858432
atN=Xf-Xg&mi
*_u32(a,uint32(Ev))=uint32(atN)
Xh=base.I64_extend_i32_s(EE)
xC=base.I64_extend_i32_s(tv*EI)
xD=base.I64_extend_i32_s(Ez<<(uint(ct)%32))
Xi=base.I64_extend_i32_s(EF)
Xj=base.I64_extend_i32_s(tu*tw)*q5+Xi*Xi+xC*xD+dE*mf+f1*jo+U*W
Xk=Xj+f2
Xl=jp*xC+V*Xh+dF*mf+f1*dE+W*me+Xk>>(uint(f3)%64)
Xm=Xl+mg
Xn=V*me+U*Xh+xC*f0+jp*mf+f1*xD+W*dE+Xm>>(uint(mh)%64)
Xo=Xn+f2
atO=Xn-Xo&mi
*_u32(a,uint32(EA))=uint32(atO)
Xp=jo*q5+dF*dE+U*f0+V*xB+W*q4+Xg>>(uint(f3)%64)
Xq=Xp+mg
mj=4261412864
atP=Xp-Xq&mj
*_u32(a,uint32(EL))=uint32(atP)
Xr=V*xz+U*me+f0*mf+f1*jp+W*dF+Xo>>(uint(f3)%64)
Xs=Xr+mg
atQ=Xr-Xs&mj
*_u32(a,uint32(Ew))=uint32(atQ)
Xt=base.I64_extend_i32_s(EK)
Xu=f0*jo+dF*dF+dE*jp+U*xA+V*q4+W*Xt+Xq>>(uint(mh)%64)
Xv=Xu+f2
atR=Xu-Xv&mi
*_u32(a,uint32(EG))=uint32(atR)
Xw= -67108864
Xx=Xb-Xc&Xw+Xs>>(uint(mh)%64)
Xy=Xx+f2
atS=Xd-Xe&mj+int64(uint64(Xy)>>(uint(f3)%64))
*_u32(a,uint32(EC))=uint32(atS)
atT=Xx-Xy&mi
*_u32(a,uint32(Ey))=uint32(atT)
Xz=dE*f0+q5*xD+jo*xB+U*q4+V*Xt+Xv>>(uint(f3)%64)
XA=Xz+mg
atU=Xz-XA&mj
*_u32(a,uint32(EJ))=uint32(atU)
XB=Xj-Xk&Xw+XA>>(uint(mh)%64)*19
XC=XB+f2
atV=Xl-Xm&mj+int64(uint64(XC)>>(uint(f3)%64))
*_u32(a,uint32(ED))=uint32(atV)
atW=XB-XC&mi
*_u32(a,uint32(Eu))=uint32(atW)
EM=b+48
EN=b+72
EO=b+60
EP= *_i32(a,uint32(EO))
cu=1
dG=base.I64_extend_i32_s(EP<<(uint(cu)%32))
xE=base.I64_extend_i32_s(EP)
EQ=b+64
ER= *_i32(a,uint32(EQ))
dH=base.I64_extend_i32_s(ER)
ES=b+56
ET= *_i32(a,uint32(ES))
jq=base.I64_extend_i32_s(ET<<(uint(cu)%32))
EU=b+68
ty= *_i32(a,uint32(EU))
jr=base.I64_extend_i32_s(ty<<(uint(cu)%32))
EV=b+52
EW= *_i32(a,uint32(EV))
X=base.I64_extend_i32_s(EW<<(uint(cu)%32))
tz= *_i32(a,uint32(EN))
f4=base.I64_extend_i32_s(tz)
EX= *_i32(a,uint32(EM))
Y=base.I64_extend_i32_s(EX<<(uint(cu)%32))
EY=b+80
EZ= *_i32(a,uint32(EY))
E0=19
f5=base.I64_extend_i32_s(EZ*E0)
q6=base.I64_extend_i32_s(EZ)
E1=b+84
E2= *_i32(a,uint32(E1))
tA=38
Z=base.I64_extend_i32_s(E2*tA)
E3=b+76
tB= *_i32(a,uint32(E3))
xF=base.I64_extend_i32_s(tB<<(uint(cu)%32))
q7=base.I64_extend_i32_s(ty)
mk=base.I64_extend_i32_s(ET)
ml=base.I64_extend_i32_s(tB*tA)
xG=base.I64_extend_i32_s(tB)
XD=X*dG+mk*mk+Y*dH+ml*xG+f5*base.I64_extend_i32_s(tz<<(uint(cu)%32))+Z*jr
f6=33554432
XE=XD+f6
f7=26
XF=X*dH+jq*xE+q7*Y+f5*xF+Z*f4+XE>>(uint(f7)%64)
mm=16777216
XG=XF+mm
mn=25
XH=dG*xE+dH*jq+jr*X+f4*Y+f5*q6+Z*xF+XG>>(uint(mn)%64)
XI=XH+f6
mo=4227858432
atX=XH-XI&mo
*_u32(a,uint32(EN))=uint32(atX)
XJ=base.I64_extend_i32_s(EW)
xH=base.I64_extend_i32_s(tz*E0)
xI=base.I64_extend_i32_s(ER<<(uint(cu)%32))
XK=base.I64_extend_i32_s(EX)
XL=base.I64_extend_i32_s(ty*tA)*q7+XK*XK+xH*xI+dG*ml+f5*jq+X*Z
XM=XL+f6
XN=jr*xH+Y*XJ+dH*ml+f5*dG+Z*mk+XM>>(uint(f7)%64)
XO=XN+mm
XP=Y*mk+X*XJ+xH*f4+jr*ml+f5*xI+Z*dG+XO>>(uint(mn)%64)
XQ=XP+f6
atY=XP-XQ&mo
*_u32(a,uint32(ES))=uint32(atY)
XR=jq*q7+dH*dG+X*f4+Y*xG+Z*q6+XI>>(uint(f7)%64)
XS=XR+mm
mp=4261412864
atZ=XR-XS&mp
*_u32(a,uint32(E3))=uint32(atZ)
XT=Y*xE+X*mk+f4*ml+f5*jr+Z*dH+XQ>>(uint(f7)%64)
XU=XT+mm
at0=XT-XU&mp
*_u32(a,uint32(EO))=uint32(at0)
XV=base.I64_extend_i32_s(E2)
XW=f4*jq+dH*dH+dG*jr+X*xF+Y*q6+Z*XV+XS>>(uint(mn)%64)
XX=XW+f6
at1=XW-XX&mo
*_u32(a,uint32(EY))=uint32(at1)
XY= -67108864
XZ=XD-XE&XY+XU>>(uint(mn)%64)
X0=XZ+f6
at2=XF-XG&mp+int64(uint64(X0)>>(uint(f7)%64))
*_u32(a,uint32(EU))=uint32(at2)
at3=XZ-X0&mo
*_u32(a,uint32(EQ))=uint32(at3)
X1=dG*f4+q7*xI+jq*xG+X*q6+Y*XV+XX>>(uint(f7)%64)
X2=X1+mm
at4=X1-X2&mp
*_u32(a,uint32(E1))=uint32(at4)
X3=XL-XM&XY+X2>>(uint(mn)%64)*19
X4=X3+f6
at5=XN-XO&mp+int64(uint64(X4)>>(uint(f7)%64))
*_u32(a,uint32(EV))=uint32(at5)
at6=X3-X4&mo
*_u32(a,uint32(EM))=uint32(at6)
E4=b+48
E5=b+72
E6=b+60
E7= *_i32(a,uint32(E6))
cv=1
dI=base.I64_extend_i32_s(E7<<(uint(cv)%32))
xJ=base.I64_extend_i32_s(E7)
E8=b+64
E9= *_i32(a,uint32(E8))
dJ=base.I64_extend_i32_s(E9)
Fa=b+56
Fb= *_i32(a,uint32(Fa))
js=base.I64_extend_i32_s(Fb<<(uint(cv)%32))
Fc=b+68
tC= *_i32(a,uint32(Fc))
jt=base.I64_extend_i32_s(tC<<(uint(cv)%32))
Fd=b+52
Fe= *_i32(a,uint32(Fd))
aa=base.I64_extend_i32_s(Fe<<(uint(cv)%32))
tD= *_i32(a,uint32(E5))
f8=base.I64_extend_i32_s(tD)
Ff= *_i32(a,uint32(E4))
ab=base.I64_extend_i32_s(Ff<<(uint(cv)%32))
Fg=b+80
Fh= *_i32(a,uint32(Fg))
Fi=19
f9=base.I64_extend_i32_s(Fh*Fi)
q8=base.I64_extend_i32_s(Fh)
Fj=b+84
Fk= *_i32(a,uint32(Fj))
tE=38
ac=base.I64_extend_i32_s(Fk*tE)
Fl=b+76
tF= *_i32(a,uint32(Fl))
xK=base.I64_extend_i32_s(tF<<(uint(cv)%32))
q9=base.I64_extend_i32_s(tC)
mq=base.I64_extend_i32_s(Fb)
mr=base.I64_extend_i32_s(tF*tE)
xL=base.I64_extend_i32_s(tF)
X5=aa*dI+mq*mq+ab*dJ+mr*xL+f9*base.I64_extend_i32_s(tD<<(uint(cv)%32))+ac*jt
ga=33554432
X6=X5+ga
gb=26
X7=aa*dJ+js*xJ+q9*ab+f9*xK+ac*f8+X6>>(uint(gb)%64)
ms=16777216
X8=X7+ms
mt=25
X9=dI*xJ+dJ*js+jt*aa+f8*ab+f9*q8+ac*xK+X8>>(uint(mt)%64)
Ya=X9+ga
mu=4227858432
at7=X9-Ya&mu
*_u32(a,uint32(E5))=uint32(at7)
Yb=base.I64_extend_i32_s(Fe)
xM=base.I64_extend_i32_s(tD*Fi)
xN=base.I64_extend_i32_s(E9<<(uint(cv)%32))
Yc=base.I64_extend_i32_s(Ff)
Yd=base.I64_extend_i32_s(tC*tE)*q9+Yc*Yc+xM*xN+dI*mr+f9*js+aa*ac
Ye=Yd+ga
Yf=jt*xM+ab*Yb+dJ*mr+f9*dI+ac*mq+Ye>>(uint(gb)%64)
Yg=Yf+ms
Yh=ab*mq+aa*Yb+xM*f8+jt*mr+f9*xN+ac*dI+Yg>>(uint(mt)%64)
Yi=Yh+ga
at8=Yh-Yi&mu
*_u32(a,uint32(Fa))=uint32(at8)
Yj=js*q9+dJ*dI+aa*f8+ab*xL+ac*q8+Ya>>(uint(gb)%64)
Yk=Yj+ms
mv=4261412864
at9=Yj-Yk&mv
*_u32(a,uint32(Fl))=uint32(at9)
Yl=ab*xJ+aa*mq+f8*mr+f9*jt+ac*dJ+Yi>>(uint(gb)%64)
Ym=Yl+ms
aua=Yl-Ym&mv
*_u32(a,uint32(E6))=uint32(aua)
Yn=base.I64_extend_i32_s(Fk)
Yo=f8*js+dJ*dJ+dI*jt+aa*xK+ab*q8+ac*Yn+Yk>>(uint(mt)%64)
Yp=Yo+ga
aub=Yo-Yp&mu
*_u32(a,uint32(Fg))=uint32(aub)
Yq= -67108864
Yr=X5-X6&Yq+Ym>>(uint(mt)%64)
Ys=Yr+ga
auc=X7-X8&mv+int64(uint64(Ys)>>(uint(gb)%64))
*_u32(a,uint32(Fc))=uint32(auc)
aud=Yr-Ys&mu
*_u32(a,uint32(E8))=uint32(aud)
Yt=dI*f8+q9*xN+js*xL+aa*q8+ab*Yn+Yp>>(uint(gb)%64)
Yu=Yt+ms
aue=Yt-Yu&mv
*_u32(a,uint32(Fj))=uint32(aue)
Yv=Yd-Ye&Yq+Yu>>(uint(mt)%64)*19
Yw=Yv+ga
auf=Yf-Yg&mv+int64(uint64(Yw)>>(uint(gb)%64))
*_u32(a,uint32(Fd))=uint32(auf)
aug=Yv-Yw&mu
*_u32(a,uint32(E4))=uint32(aug)
Fm=b+48
Fn=b+72
Fo=b+60
Fp= *_i32(a,uint32(Fo))
cw=1
dK=base.I64_extend_i32_s(Fp<<(uint(cw)%32))
xO=base.I64_extend_i32_s(Fp)
Fq=b+64
Fr= *_i32(a,uint32(Fq))
dL=base.I64_extend_i32_s(Fr)
Fs=b+56
Ft= *_i32(a,uint32(Fs))
ju=base.I64_extend_i32_s(Ft<<(uint(cw)%32))
Fu=b+68
tG= *_i32(a,uint32(Fu))
jv=base.I64_extend_i32_s(tG<<(uint(cw)%32))
Fv=b+52
Fw= *_i32(a,uint32(Fv))
ad=base.I64_extend_i32_s(Fw<<(uint(cw)%32))
tH= *_i32(a,uint32(Fn))
gc=base.I64_extend_i32_s(tH)
Fx= *_i32(a,uint32(Fm))
ae=base.I64_extend_i32_s(Fx<<(uint(cw)%32))
Fy=b+80
Fz= *_i32(a,uint32(Fy))
FA=19
gd=base.I64_extend_i32_s(Fz*FA)
ra=base.I64_extend_i32_s(Fz)
FB=b+84
FC= *_i32(a,uint32(FB))
tI=38
af=base.I64_extend_i32_s(FC*tI)
FD=b+76
tJ= *_i32(a,uint32(FD))
xP=base.I64_extend_i32_s(tJ<<(uint(cw)%32))
rb=base.I64_extend_i32_s(tG)
mw=base.I64_extend_i32_s(Ft)
mx=base.I64_extend_i32_s(tJ*tI)
xQ=base.I64_extend_i32_s(tJ)
Yx=ad*dK+mw*mw+ae*dL+mx*xQ+gd*base.I64_extend_i32_s(tH<<(uint(cw)%32))+af*jv
ge=33554432
Yy=Yx+ge
gf=26
Yz=ad*dL+ju*xO+rb*ae+gd*xP+af*gc+Yy>>(uint(gf)%64)
my=16777216
YA=Yz+my
mz=25
YB=dK*xO+dL*ju+jv*ad+gc*ae+gd*ra+af*xP+YA>>(uint(mz)%64)
YC=YB+ge
mA=4227858432
auh=YB-YC&mA
*_u32(a,uint32(Fn))=uint32(auh)
YD=base.I64_extend_i32_s(Fw)
xR=base.I64_extend_i32_s(tH*FA)
xS=base.I64_extend_i32_s(Fr<<(uint(cw)%32))
YE=base.I64_extend_i32_s(Fx)
YF=base.I64_extend_i32_s(tG*tI)*rb+YE*YE+xR*xS+dK*mx+gd*ju+ad*af
YG=YF+ge
YH=jv*xR+ae*YD+dL*mx+gd*dK+af*mw+YG>>(uint(gf)%64)
YI=YH+my
YJ=ae*mw+ad*YD+xR*gc+jv*mx+gd*xS+af*dK+YI>>(uint(mz)%64)
YK=YJ+ge
aui=YJ-YK&mA
*_u32(a,uint32(Fs))=uint32(aui)
YL=ju*rb+dL*dK+ad*gc+ae*xQ+af*ra+YC>>(uint(gf)%64)
YM=YL+my
mB=4261412864
auj=YL-YM&mB
*_u32(a,uint32(FD))=uint32(auj)
YN=ae*xO+ad*mw+gc*mx+gd*jv+af*dL+YK>>(uint(gf)%64)
YO=YN+my
auk=YN-YO&mB
*_u32(a,uint32(Fo))=uint32(auk)
YP=base.I64_extend_i32_s(FC)
YQ=gc*ju+dL*dL+dK*jv+ad*xP+ae*ra+af*YP+YM>>(uint(mz)%64)
YR=YQ+ge
aul=YQ-YR&mA
*_u32(a,uint32(Fy))=uint32(aul)
YS= -67108864
YT=Yx-Yy&YS+YO>>(uint(mz)%64)
YU=YT+ge
aum=Yz-YA&mB+int64(uint64(YU)>>(uint(gf)%64))
*_u32(a,uint32(Fu))=uint32(aum)
aun=YT-YU&mA
*_u32(a,uint32(Fq))=uint32(aun)
YV=dK*gc+rb*xS+ju*xQ+ad*ra+ae*YP+YR>>(uint(gf)%64)
YW=YV+my
auo=YV-YW&mB
*_u32(a,uint32(FB))=uint32(auo)
YX=YF-YG&YS+YW>>(uint(mz)%64)*19
YY=YX+ge
aup=YH-YI&mB+int64(uint64(YY)>>(uint(gf)%64))
*_u32(a,uint32(Fv))=uint32(aup)
auq=YX-YY&mA
*_u32(a,uint32(Fm))=uint32(auq)
FE=b+48
FF=b+72
FG=b+60
FH= *_i32(a,uint32(FG))
cx=1
dM=base.I64_extend_i32_s(FH<<(uint(cx)%32))
xT=base.I64_extend_i32_s(FH)
FI=b+64
FJ= *_i32(a,uint32(FI))
dN=base.I64_extend_i32_s(FJ)
FK=b+56
FL= *_i32(a,uint32(FK))
jw=base.I64_extend_i32_s(FL<<(uint(cx)%32))
FM=b+68
tK= *_i32(a,uint32(FM))
jx=base.I64_extend_i32_s(tK<<(uint(cx)%32))
FN=b+52
FO= *_i32(a,uint32(FN))
ag=base.I64_extend_i32_s(FO<<(uint(cx)%32))
tL= *_i32(a,uint32(FF))
gg=base.I64_extend_i32_s(tL)
FP= *_i32(a,uint32(FE))
ah=base.I64_extend_i32_s(FP<<(uint(cx)%32))
FQ=b+80
FR= *_i32(a,uint32(FQ))
FS=19
gh=base.I64_extend_i32_s(FR*FS)
rc=base.I64_extend_i32_s(FR)
FT=b+84
FU= *_i32(a,uint32(FT))
tM=38
ai=base.I64_extend_i32_s(FU*tM)
FV=b+76
tN= *_i32(a,uint32(FV))
xU=base.I64_extend_i32_s(tN<<(uint(cx)%32))
rd=base.I64_extend_i32_s(tK)
mC=base.I64_extend_i32_s(FL)
mD=base.I64_extend_i32_s(tN*tM)
xV=base.I64_extend_i32_s(tN)
YZ=ag*dM+mC*mC+ah*dN+mD*xV+gh*base.I64_extend_i32_s(tL<<(uint(cx)%32))+ai*jx
gi=33554432
Y0=YZ+gi
gj=26
Y1=ag*dN+jw*xT+rd*ah+gh*xU+ai*gg+Y0>>(uint(gj)%64)
mE=16777216
Y2=Y1+mE
mF=25
Y3=dM*xT+dN*jw+jx*ag+gg*ah+gh*rc+ai*xU+Y2>>(uint(mF)%64)
Y4=Y3+gi
mG=4227858432
aur=Y3-Y4&mG
*_u32(a,uint32(FF))=uint32(aur)
Y5=base.I64_extend_i32_s(FO)
xW=base.I64_extend_i32_s(tL*FS)
xX=base.I64_extend_i32_s(FJ<<(uint(cx)%32))
Y6=base.I64_extend_i32_s(FP)
Y7=base.I64_extend_i32_s(tK*tM)*rd+Y6*Y6+xW*xX+dM*mD+gh*jw+ag*ai
Y8=Y7+gi
Y9=jx*xW+ah*Y5+dN*mD+gh*dM+ai*mC+Y8>>(uint(gj)%64)
Za=Y9+mE
Zb=ah*mC+ag*Y5+xW*gg+jx*mD+gh*xX+ai*dM+Za>>(uint(mF)%64)
Zc=Zb+gi
aus=Zb-Zc&mG
*_u32(a,uint32(FK))=uint32(aus)
Zd=jw*rd+dN*dM+ag*gg+ah*xV+ai*rc+Y4>>(uint(gj)%64)
Ze=Zd+mE
mH=4261412864
aut=Zd-Ze&mH
*_u32(a,uint32(FV))=uint32(aut)
Zf=ah*xT+ag*mC+gg*mD+gh*jx+ai*dN+Zc>>(uint(gj)%64)
Zg=Zf+mE
auu=Zf-Zg&mH
*_u32(a,uint32(FG))=uint32(auu)
Zh=base.I64_extend_i32_s(FU)
Zi=gg*jw+dN*dN+dM*jx+ag*xU+ah*rc+ai*Zh+Ze>>(uint(mF)%64)
Zj=Zi+gi
auv=Zi-Zj&mG
*_u32(a,uint32(FQ))=uint32(auv)
Zk= -67108864
Zl=YZ-Y0&Zk+Zg>>(uint(mF)%64)
Zm=Zl+gi
auw=Y1-Y2&mH+int64(uint64(Zm)>>(uint(gj)%64))
*_u32(a,uint32(FM))=uint32(auw)
aux=Zl-Zm&mG
*_u32(a,uint32(FI))=uint32(aux)
Zn=dM*gg+rd*xX+jw*xV+ag*rc+ah*Zh+Zj>>(uint(gj)%64)
Zo=Zn+mE
auy=Zn-Zo&mH
*_u32(a,uint32(FT))=uint32(auy)
Zp=Y7-Y8&Zk+Zo>>(uint(mF)%64)*19
Zq=Zp+gi
auz=Y9-Za&mH+int64(uint64(Zq)>>(uint(gj)%64))
*_u32(a,uint32(FN))=uint32(auz)
auA=Zp-Zq&mG
*_u32(a,uint32(FE))=uint32(auA)
tO=b+48
Fn36970(m,tO,tO,b+96)
a=m.M
FW= *_i32(a,uint32(b+60))
cy=1
dO=base.I64_extend_i32_s(FW<<(uint(cy)%32))
xY=base.I64_extend_i32_s(FW)
FX= *_i32(a,uint32(b+64))
dP=base.I64_extend_i32_s(FX)
FY= *_i32(a,uint32(b+56))
jy=base.I64_extend_i32_s(FY<<(uint(cy)%32))
tP= *_i32(a,uint32(b+68))
jz=base.I64_extend_i32_s(tP<<(uint(cy)%32))
FZ= *_i32(a,uint32(b+52))
aj=base.I64_extend_i32_s(FZ<<(uint(cy)%32))
tQ= *_i32(a,uint32(b+72))
gk=base.I64_extend_i32_s(tQ)
F0= *_i32(a,uint32(tO))
ak=base.I64_extend_i32_s(F0<<(uint(cy)%32))
F1= *_i32(a,uint32(b+80))
F2=19
gl=base.I64_extend_i32_s(F1*F2)
re=base.I64_extend_i32_s(F1)
F3= *_i32(a,uint32(b+84))
tR=38
al=base.I64_extend_i32_s(F3*tR)
tS= *_i32(a,uint32(b+76))
xZ=base.I64_extend_i32_s(tS<<(uint(cy)%32))
rf=base.I64_extend_i32_s(tP)
mI=base.I64_extend_i32_s(FY)
mJ=base.I64_extend_i32_s(tS*tR)
x0=base.I64_extend_i32_s(tS)
Zr=aj*dO+mI*mI+ak*dP+mJ*x0+gl*base.I64_extend_i32_s(tQ<<(uint(cy)%32))+al*jz
gm=33554432
Zs=Zr+gm
gn=26
Zt=aj*dP+jy*xY+rf*ak+gl*xZ+al*gk+Zs>>(uint(gn)%64)
mK=16777216
Zu=Zt+mK
mL=25
Zv=dO*xY+dP*jy+jz*aj+gk*ak+gl*re+al*xZ+Zu>>(uint(mL)%64)
Zw=Zv+gm
mM=4227858432
auB=Zv-Zw&mM
*_u32(a,uint32(b+24))=uint32(auB)
Zx=base.I64_extend_i32_s(FZ)
x1=base.I64_extend_i32_s(tQ*F2)
x2=base.I64_extend_i32_s(FX<<(uint(cy)%32))
Zy=base.I64_extend_i32_s(F0)
Zz=base.I64_extend_i32_s(tP*tR)*rf+Zy*Zy+x1*x2+dO*mJ+gl*jy+aj*al
ZA=Zz+gm
ZB=jz*x1+ak*Zx+dP*mJ+gl*dO+al*mI+ZA>>(uint(gn)%64)
ZC=ZB+mK
ZD=ak*mI+aj*Zx+x1*gk+jz*mJ+gl*x2+al*dO+ZC>>(uint(mL)%64)
ZE=ZD+gm
auC=ZD-ZE&mM
*_u32(a,uint32(b+8))=uint32(auC)
ZF=jy*rf+dP*dO+aj*gk+ak*x0+al*re+Zw>>(uint(gn)%64)
ZG=ZF+mK
mN=4261412864
auD=ZF-ZG&mN
*_u32(a,uint32(b+28))=uint32(auD)
ZH=ak*xY+aj*mI+gk*mJ+gl*jz+al*dP+ZE>>(uint(gn)%64)
ZI=ZH+mK
auE=ZH-ZI&mN
*_u32(a,uint32(b+12))=uint32(auE)
ZJ=base.I64_extend_i32_s(F3)
ZK=gk*jy+dP*dP+dO*jz+aj*xZ+ak*re+al*ZJ+ZG>>(uint(mL)%64)
ZL=ZK+gm
auF=ZK-ZL&mM
*_u32(a,uint32(b+32))=uint32(auF)
ZM= -67108864
ZN=Zr-Zs&ZM+ZI>>(uint(mL)%64)
ZO=ZN+gm
auG=Zt-Zu&mN+int64(uint64(ZO)>>(uint(gn)%64))
*_u32(a,uint32(b+20))=uint32(auG)
auH=ZN-ZO&mM
*_u32(a,uint32(b+16))=uint32(auH)
ZP=dO*gk+rf*x2+jy*x0+aj*re+ak*ZJ+ZL>>(uint(gn)%64)
ZQ=ZP+mK
auI=ZP-ZQ&mN
*_u32(a,uint32(b+36))=uint32(auI)
ZR=Zz-ZA&ZM+ZQ>>(uint(mL)%64)*19
ZS=ZR+gm
auJ=ZB-ZC&mN+int64(uint64(ZS)>>(uint(gn)%64))
*_u32(a,uint32(b+4))=uint32(auJ)
auK=ZR-ZS&mM
*_u32(a,uint32(b))=uint32(auK)
F4=b+24
F5=b+12
F6= *_i32(a,uint32(F5))
cz=1
dQ=base.I64_extend_i32_s(F6<<(uint(cz)%32))
x3=base.I64_extend_i32_s(F6)
F7=b+16
F8= *_i32(a,uint32(F7))
dR=base.I64_extend_i32_s(F8)
F9=b+8
Ga= *_i32(a,uint32(F9))
jA=base.I64_extend_i32_s(Ga<<(uint(cz)%32))
Gb=b+20
tT= *_i32(a,uint32(Gb))
jB=base.I64_extend_i32_s(tT<<(uint(cz)%32))
Gc=b+4
Gd= *_i32(a,uint32(Gc))
am=base.I64_extend_i32_s(Gd<<(uint(cz)%32))
tU= *_i32(a,uint32(F4))
gp=base.I64_extend_i32_s(tU)
Ge= *_i32(a,uint32(b))
an=base.I64_extend_i32_s(Ge<<(uint(cz)%32))
Gf=b+32
Gg= *_i32(a,uint32(Gf))
Gh=19
gq=base.I64_extend_i32_s(Gg*Gh)
rg=base.I64_extend_i32_s(Gg)
Gi=b+36
Gj= *_i32(a,uint32(Gi))
tV=38
ao=base.I64_extend_i32_s(Gj*tV)
Gk=b+28
tW= *_i32(a,uint32(Gk))
x4=base.I64_extend_i32_s(tW<<(uint(cz)%32))
rh=base.I64_extend_i32_s(tT)
mO=base.I64_extend_i32_s(Ga)
mP=base.I64_extend_i32_s(tW*tV)
x5=base.I64_extend_i32_s(tW)
ZT=am*dQ+mO*mO+an*dR+mP*x5+gq*base.I64_extend_i32_s(tU<<(uint(cz)%32))+ao*jB
gr=33554432
ZU=ZT+gr
gs=26
ZV=am*dR+jA*x3+rh*an+gq*x4+ao*gp+ZU>>(uint(gs)%64)
mQ=16777216
ZW=ZV+mQ
mR=25
ZX=dQ*x3+dR*jA+jB*am+gp*an+gq*rg+ao*x4+ZW>>(uint(mR)%64)
ZY=ZX+gr
mS=4227858432
auL=ZX-ZY&mS
*_u32(a,uint32(F4))=uint32(auL)
ZZ=base.I64_extend_i32_s(Gd)
x6=base.I64_extend_i32_s(tU*Gh)
x7=base.I64_extend_i32_s(F8<<(uint(cz)%32))
Z0=base.I64_extend_i32_s(Ge)
Z1=base.I64_extend_i32_s(tT*tV)*rh+Z0*Z0+x6*x7+dQ*mP+gq*jA+am*ao
Z2=Z1+gr
Z3=jB*x6+an*ZZ+dR*mP+gq*dQ+ao*mO+Z2>>(uint(gs)%64)
Z4=Z3+mQ
Z5=an*mO+am*ZZ+x6*gp+jB*mP+gq*x7+ao*dQ+Z4>>(uint(mR)%64)
Z6=Z5+gr
auM=Z5-Z6&mS
*_u32(a,uint32(F9))=uint32(auM)
Z7=jA*rh+dR*dQ+am*gp+an*x5+ao*rg+ZY>>(uint(gs)%64)
Z8=Z7+mQ
mT=4261412864
auN=Z7-Z8&mT
*_u32(a,uint32(Gk))=uint32(auN)
Z9=an*x3+am*mO+gp*mP+gq*jB+ao*dR+Z6>>(uint(gs)%64)
aaa=Z9+mQ
auO=Z9-aaa&mT
*_u32(a,uint32(F5))=uint32(auO)
aab=base.I64_extend_i32_s(Gj)
aac=gp*jA+dR*dR+dQ*jB+am*x4+an*rg+ao*aab+Z8>>(uint(mR)%64)
aad=aac+gr
auP=aac-aad&mS
*_u32(a,uint32(Gf))=uint32(auP)
aae= -67108864
aaf=ZT-ZU&aae+aaa>>(uint(mR)%64)
aag=aaf+gr
auQ=ZV-ZW&mT+int64(uint64(aag)>>(uint(gs)%64))
*_u32(a,uint32(Gb))=uint32(auQ)
auR=aaf-aag&mS
*_u32(a,uint32(F7))=uint32(auR)
aah=dQ*gp+rh*x7+jA*x5+am*rg+an*aab+aad>>(uint(gs)%64)
aai=aah+mQ
auS=aah-aai&mT
*_u32(a,uint32(Gi))=uint32(auS)
aaj=Z1-Z2&aae+aai>>(uint(mR)%64)*19
aak=aaj+gr
auT=Z3-Z4&mT+int64(uint64(aak)>>(uint(gs)%64))
*_u32(a,uint32(Gc))=uint32(auT)
auU=aaj-aak&mS
*_u32(a,uint32(b))=uint32(auU)
Gl=b+24
Gm=b+12
Gn= *_i32(a,uint32(Gm))
cA=1
dS=base.I64_extend_i32_s(Gn<<(uint(cA)%32))
x8=base.I64_extend_i32_s(Gn)
Go=b+16
Gp= *_i32(a,uint32(Go))
dT=base.I64_extend_i32_s(Gp)
Gq=b+8
Gr= *_i32(a,uint32(Gq))
jC=base.I64_extend_i32_s(Gr<<(uint(cA)%32))
Gs=b+20
tX= *_i32(a,uint32(Gs))
jD=base.I64_extend_i32_s(tX<<(uint(cA)%32))
Gt=b+4
Gu= *_i32(a,uint32(Gt))
ap=base.I64_extend_i32_s(Gu<<(uint(cA)%32))
tY= *_i32(a,uint32(Gl))
gt=base.I64_extend_i32_s(tY)
Gv= *_i32(a,uint32(b))
aq=base.I64_extend_i32_s(Gv<<(uint(cA)%32))
Gw=b+32
Gx= *_i32(a,uint32(Gw))
Gy=19
gu=base.I64_extend_i32_s(Gx*Gy)
ri=base.I64_extend_i32_s(Gx)
Gz=b+36
GA= *_i32(a,uint32(Gz))
tZ=38
ar=base.I64_extend_i32_s(GA*tZ)
GB=b+28
t0= *_i32(a,uint32(GB))
x9=base.I64_extend_i32_s(t0<<(uint(cA)%32))
rj=base.I64_extend_i32_s(tX)
mU=base.I64_extend_i32_s(Gr)
mV=base.I64_extend_i32_s(t0*tZ)
ya=base.I64_extend_i32_s(t0)
aal=ap*dS+mU*mU+aq*dT+mV*ya+gu*base.I64_extend_i32_s(tY<<(uint(cA)%32))+ar*jD
gv=33554432
aam=aal+gv
gw=26
aan=ap*dT+jC*x8+rj*aq+gu*x9+ar*gt+aam>>(uint(gw)%64)
mW=16777216
aao=aan+mW
mX=25
aap=dS*x8+dT*jC+jD*ap+gt*aq+gu*ri+ar*x9+aao>>(uint(mX)%64)
aaq=aap+gv
mY=4227858432
auV=aap-aaq&mY
*_u32(a,uint32(Gl))=uint32(auV)
aar=base.I64_extend_i32_s(Gu)
yb=base.I64_extend_i32_s(tY*Gy)
yc=base.I64_extend_i32_s(Gp<<(uint(cA)%32))
aas=base.I64_extend_i32_s(Gv)
aat=base.I64_extend_i32_s(tX*tZ)*rj+aas*aas+yb*yc+dS*mV+gu*jC+ap*ar
aau=aat+gv
aav=jD*yb+aq*aar+dT*mV+gu*dS+ar*mU+aau>>(uint(gw)%64)
aaw=aav+mW
aax=aq*mU+ap*aar+yb*gt+jD*mV+gu*yc+ar*dS+aaw>>(uint(mX)%64)
aay=aax+gv
auW=aax-aay&mY
*_u32(a,uint32(Gq))=uint32(auW)
aaz=jC*rj+dT*dS+ap*gt+aq*ya+ar*ri+aaq>>(uint(gw)%64)
aaA=aaz+mW
mZ=4261412864
auX=aaz-aaA&mZ
*_u32(a,uint32(GB))=uint32(auX)
aaB=aq*x8+ap*mU+gt*mV+gu*jD+ar*dT+aay>>(uint(gw)%64)
aaC=aaB+mW
auY=aaB-aaC&mZ
*_u32(a,uint32(Gm))=uint32(auY)
aaD=base.I64_extend_i32_s(GA)
aaE=gt*jC+dT*dT+dS*jD+ap*x9+aq*ri+ar*aaD+aaA>>(uint(mX)%64)
aaF=aaE+gv
auZ=aaE-aaF&mY
*_u32(a,uint32(Gw))=uint32(auZ)
aaG= -67108864
aaH=aal-aam&aaG+aaC>>(uint(mX)%64)
aaI=aaH+gv
au0=aan-aao&mZ+int64(uint64(aaI)>>(uint(gw)%64))
*_u32(a,uint32(Gs))=uint32(au0)
au1=aaH-aaI&mY
*_u32(a,uint32(Go))=uint32(au1)
aaJ=dS*gt+rj*yc+jC*ya+ap*ri+aq*aaD+aaF>>(uint(gw)%64)
aaK=aaJ+mW
au2=aaJ-aaK&mZ
*_u32(a,uint32(Gz))=uint32(au2)
aaL=aat-aau&aaG+aaK>>(uint(mX)%64)*19
aaM=aaL+gv
au3=aav-aaw&mZ+int64(uint64(aaM)>>(uint(gw)%64))
*_u32(a,uint32(Gt))=uint32(au3)
au4=aaL-aaM&mY
*_u32(a,uint32(b))=uint32(au4)
GC=b+24
GD=b+12
GE= *_i32(a,uint32(GD))
cB=1
dU=base.I64_extend_i32_s(GE<<(uint(cB)%32))
yd=base.I64_extend_i32_s(GE)
GF=b+16
GG= *_i32(a,uint32(GF))
dV=base.I64_extend_i32_s(GG)
GH=b+8
GI= *_i32(a,uint32(GH))
jE=base.I64_extend_i32_s(GI<<(uint(cB)%32))
GJ=b+20
t1= *_i32(a,uint32(GJ))
jF=base.I64_extend_i32_s(t1<<(uint(cB)%32))
GK=b+4
GL= *_i32(a,uint32(GK))
as=base.I64_extend_i32_s(GL<<(uint(cB)%32))
t2= *_i32(a,uint32(GC))
gx=base.I64_extend_i32_s(t2)
GM= *_i32(a,uint32(b))
at=base.I64_extend_i32_s(GM<<(uint(cB)%32))
GN=b+32
GO= *_i32(a,uint32(GN))
GP=19
gy=base.I64_extend_i32_s(GO*GP)
rk=base.I64_extend_i32_s(GO)
GQ=b+36
GR= *_i32(a,uint32(GQ))
t3=38
au=base.I64_extend_i32_s(GR*t3)
GS=b+28
t4= *_i32(a,uint32(GS))
ye=base.I64_extend_i32_s(t4<<(uint(cB)%32))
rl=base.I64_extend_i32_s(t1)
m0=base.I64_extend_i32_s(GI)
m1=base.I64_extend_i32_s(t4*t3)
yf=base.I64_extend_i32_s(t4)
aaN=as*dU+m0*m0+at*dV+m1*yf+gy*base.I64_extend_i32_s(t2<<(uint(cB)%32))+au*jF
gz=33554432
aaO=aaN+gz
gA=26
aaP=as*dV+jE*yd+rl*at+gy*ye+au*gx+aaO>>(uint(gA)%64)
m2=16777216
aaQ=aaP+m2
m3=25
aaR=dU*yd+dV*jE+jF*as+gx*at+gy*rk+au*ye+aaQ>>(uint(m3)%64)
aaS=aaR+gz
m4=4227858432
au5=aaR-aaS&m4
*_u32(a,uint32(GC))=uint32(au5)
aaT=base.I64_extend_i32_s(GL)
yg=base.I64_extend_i32_s(t2*GP)
yh=base.I64_extend_i32_s(GG<<(uint(cB)%32))
aaU=base.I64_extend_i32_s(GM)
aaV=base.I64_extend_i32_s(t1*t3)*rl+aaU*aaU+yg*yh+dU*m1+gy*jE+as*au
aaW=aaV+gz
aaX=jF*yg+at*aaT+dV*m1+gy*dU+au*m0+aaW>>(uint(gA)%64)
aaY=aaX+m2
aaZ=at*m0+as*aaT+yg*gx+jF*m1+gy*yh+au*dU+aaY>>(uint(m3)%64)
aa0=aaZ+gz
au6=aaZ-aa0&m4
*_u32(a,uint32(GH))=uint32(au6)
aa1=jE*rl+dV*dU+as*gx+at*yf+au*rk+aaS>>(uint(gA)%64)
aa2=aa1+m2
m5=4261412864
au7=aa1-aa2&m5
*_u32(a,uint32(GS))=uint32(au7)
aa3=at*yd+as*m0+gx*m1+gy*jF+au*dV+aa0>>(uint(gA)%64)
aa4=aa3+m2
au8=aa3-aa4&m5
*_u32(a,uint32(GD))=uint32(au8)
aa5=base.I64_extend_i32_s(GR)
aa6=gx*jE+dV*dV+dU*jF+as*ye+at*rk+au*aa5+aa2>>(uint(m3)%64)
aa7=aa6+gz
au9=aa6-aa7&m4
*_u32(a,uint32(GN))=uint32(au9)
aa8= -67108864
aa9=aaN-aaO&aa8+aa4>>(uint(m3)%64)
aba=aa9+gz
ava=aaP-aaQ&m5+int64(uint64(aba)>>(uint(gA)%64))
*_u32(a,uint32(GJ))=uint32(ava)
avb=aa9-aba&m4
*_u32(a,uint32(GF))=uint32(avb)
abb=dU*gx+rl*yh+jE*yf+as*rk+at*aa5+aa7>>(uint(gA)%64)
abc=abb+m2
avc=abb-abc&m5
*_u32(a,uint32(GQ))=uint32(avc)
abd=aaV-aaW&aa8+abc>>(uint(m3)%64)*19
abe=abd+gz
avd=aaX-aaY&m5+int64(uint64(abe)>>(uint(gA)%64))
*_u32(a,uint32(GK))=uint32(avd)
ave=abd-abe&m4
*_u32(a,uint32(b))=uint32(ave)
GT=b+24
GU=b+12
GV= *_i32(a,uint32(GU))
cC=1
dW=base.I64_extend_i32_s(GV<<(uint(cC)%32))
yi=base.I64_extend_i32_s(GV)
GW=b+16
GX= *_i32(a,uint32(GW))
dX=base.I64_extend_i32_s(GX)
GY=b+8
GZ= *_i32(a,uint32(GY))
jG=base.I64_extend_i32_s(GZ<<(uint(cC)%32))
G1=b+20
t5= *_i32(a,uint32(G1))
jH=base.I64_extend_i32_s(t5<<(uint(cC)%32))
G2=b+4
G3= *_i32(a,uint32(G2))
av=base.I64_extend_i32_s(G3<<(uint(cC)%32))
t6= *_i32(a,uint32(GT))
gB=base.I64_extend_i32_s(t6)
G4= *_i32(a,uint32(b))
aw=base.I64_extend_i32_s(G4<<(uint(cC)%32))
G5=b+32
G6= *_i32(a,uint32(G5))
G7=19
gC=base.I64_extend_i32_s(G6*G7)
rm=base.I64_extend_i32_s(G6)
G8=b+36
G9= *_i32(a,uint32(G8))
t7=38
ax=base.I64_extend_i32_s(G9*t7)
Ha=b+28
t8= *_i32(a,uint32(Ha))
yj=base.I64_extend_i32_s(t8<<(uint(cC)%32))
rn=base.I64_extend_i32_s(t5)
m6=base.I64_extend_i32_s(GZ)
m7=base.I64_extend_i32_s(t8*t7)
yk=base.I64_extend_i32_s(t8)
abf=av*dW+m6*m6+aw*dX+m7*yk+gC*base.I64_extend_i32_s(t6<<(uint(cC)%32))+ax*jH
gD=33554432
abg=abf+gD
gE=26
abh=av*dX+jG*yi+rn*aw+gC*yj+ax*gB+abg>>(uint(gE)%64)
m8=16777216
abi=abh+m8
m9=25
abj=dW*yi+dX*jG+jH*av+gB*aw+gC*rm+ax*yj+abi>>(uint(m9)%64)
abk=abj+gD
na=4227858432
avf=abj-abk&na
*_u32(a,uint32(GT))=uint32(avf)
abl=base.I64_extend_i32_s(G3)
yl=base.I64_extend_i32_s(t6*G7)
ym=base.I64_extend_i32_s(GX<<(uint(cC)%32))
abm=base.I64_extend_i32_s(G4)
abn=base.I64_extend_i32_s(t5*t7)*rn+abm*abm+yl*ym+dW*m7+gC*jG+av*ax
abo=abn+gD
abp=jH*yl+aw*abl+dX*m7+gC*dW+ax*m6+abo>>(uint(gE)%64)
abq=abp+m8
abr=aw*m6+av*abl+yl*gB+jH*m7+gC*ym+ax*dW+abq>>(uint(m9)%64)
abs=abr+gD
avg=abr-abs&na
*_u32(a,uint32(GY))=uint32(avg)
abt=jG*rn+dX*dW+av*gB+aw*yk+ax*rm+abk>>(uint(gE)%64)
abu=abt+m8
nb=4261412864
avh=abt-abu&nb
*_u32(a,uint32(Ha))=uint32(avh)
abv=aw*yi+av*m6+gB*m7+gC*jH+ax*dX+abs>>(uint(gE)%64)
abw=abv+m8
avi=abv-abw&nb
*_u32(a,uint32(GU))=uint32(avi)
abx=base.I64_extend_i32_s(G9)
aby=gB*jG+dX*dX+dW*jH+av*yj+aw*rm+ax*abx+abu>>(uint(m9)%64)
abz=aby+gD
avj=aby-abz&na
*_u32(a,uint32(G5))=uint32(avj)
abA= -67108864
abB=abf-abg&abA+abw>>(uint(m9)%64)
abC=abB+gD
avk=abh-abi&nb+int64(uint64(abC)>>(uint(gE)%64))
*_u32(a,uint32(G1))=uint32(avk)
avl=abB-abC&na
*_u32(a,uint32(GW))=uint32(avl)
abD=dW*gB+rn*ym+jG*yk+av*rm+aw*abx+abz>>(uint(gE)%64)
abE=abD+m8
avm=abD-abE&nb
*_u32(a,uint32(G8))=uint32(avm)
abF=abn-abo&abA+abE>>(uint(m9)%64)*19
abG=abF+gD
avn=abp-abq&nb+int64(uint64(abG)>>(uint(gE)%64))
*_u32(a,uint32(G2))=uint32(avn)
avo=abF-abG&na
*_u32(a,uint32(b))=uint32(avo)
Hb=b+24
Hc=b+12
Hd= *_i32(a,uint32(Hc))
cD=1
dY=base.I64_extend_i32_s(Hd<<(uint(cD)%32))
yn=base.I64_extend_i32_s(Hd)
He=b+16
Hf= *_i32(a,uint32(He))
dZ=base.I64_extend_i32_s(Hf)
Hg=b+8
Hh= *_i32(a,uint32(Hg))
jI=base.I64_extend_i32_s(Hh<<(uint(cD)%32))
Hi=b+20
t9= *_i32(a,uint32(Hi))
jJ=base.I64_extend_i32_s(t9<<(uint(cD)%32))
Hj=b+4
Hk= *_i32(a,uint32(Hj))
ay=base.I64_extend_i32_s(Hk<<(uint(cD)%32))
ua= *_i32(a,uint32(Hb))
gF=base.I64_extend_i32_s(ua)
Hl= *_i32(a,uint32(b))
az=base.I64_extend_i32_s(Hl<<(uint(cD)%32))
Hm=b+32
Hn= *_i32(a,uint32(Hm))
Ho=19
gG=base.I64_extend_i32_s(Hn*Ho)
ro=base.I64_extend_i32_s(Hn)
Hp=b+36
Hq= *_i32(a,uint32(Hp))
ub=38
aA=base.I64_extend_i32_s(Hq*ub)
Hr=b+28
uc= *_i32(a,uint32(Hr))
yo=base.I64_extend_i32_s(uc<<(uint(cD)%32))
rp=base.I64_extend_i32_s(t9)
nc=base.I64_extend_i32_s(Hh)
nd=base.I64_extend_i32_s(uc*ub)
yp=base.I64_extend_i32_s(uc)
abH=ay*dY+nc*nc+az*dZ+nd*yp+gG*base.I64_extend_i32_s(ua<<(uint(cD)%32))+aA*jJ
gH=33554432
abI=abH+gH
gI=26
abJ=ay*dZ+jI*yn+rp*az+gG*yo+aA*gF+abI>>(uint(gI)%64)
ne=16777216
abK=abJ+ne
nf=25
abL=dY*yn+dZ*jI+jJ*ay+gF*az+gG*ro+aA*yo+abK>>(uint(nf)%64)
abM=abL+gH
ng=4227858432
avp=abL-abM&ng
*_u32(a,uint32(Hb))=uint32(avp)
abN=base.I64_extend_i32_s(Hk)
yq=base.I64_extend_i32_s(ua*Ho)
yr=base.I64_extend_i32_s(Hf<<(uint(cD)%32))
abO=base.I64_extend_i32_s(Hl)
abP=base.I64_extend_i32_s(t9*ub)*rp+abO*abO+yq*yr+dY*nd+gG*jI+ay*aA
abQ=abP+gH
abR=jJ*yq+az*abN+dZ*nd+gG*dY+aA*nc+abQ>>(uint(gI)%64)
abS=abR+ne
abT=az*nc+ay*abN+yq*gF+jJ*nd+gG*yr+aA*dY+abS>>(uint(nf)%64)
abU=abT+gH
avq=abT-abU&ng
*_u32(a,uint32(Hg))=uint32(avq)
abV=jI*rp+dZ*dY+ay*gF+az*yp+aA*ro+abM>>(uint(gI)%64)
abW=abV+ne
nh=4261412864
avr=abV-abW&nh
*_u32(a,uint32(Hr))=uint32(avr)
abX=az*yn+ay*nc+gF*nd+gG*jJ+aA*dZ+abU>>(uint(gI)%64)
abY=abX+ne
avs=abX-abY&nh
*_u32(a,uint32(Hc))=uint32(avs)
abZ=base.I64_extend_i32_s(Hq)
ab0=gF*jI+dZ*dZ+dY*jJ+ay*yo+az*ro+aA*abZ+abW>>(uint(nf)%64)
ab1=ab0+gH
avt=ab0-ab1&ng
*_u32(a,uint32(Hm))=uint32(avt)
ab2= -67108864
ab3=abH-abI&ab2+abY>>(uint(nf)%64)
ab4=ab3+gH
avu=abJ-abK&nh+int64(uint64(ab4)>>(uint(gI)%64))
*_u32(a,uint32(Hi))=uint32(avu)
avv=ab3-ab4&ng
*_u32(a,uint32(He))=uint32(avv)
ab5=dY*gF+rp*yr+jI*yp+ay*ro+az*abZ+ab1>>(uint(gI)%64)
ab6=ab5+ne
avw=ab5-ab6&nh
*_u32(a,uint32(Hp))=uint32(avw)
ab7=abP-abQ&ab2+ab6>>(uint(nf)%64)*19
ab8=ab7+gH
avx=abR-abS&nh+int64(uint64(ab8)>>(uint(gI)%64))
*_u32(a,uint32(Hj))=uint32(avx)
avy=ab7-ab8&ng
*_u32(a,uint32(b))=uint32(avy)
Hs=b+24
Ht=b+12
Hu= *_i32(a,uint32(Ht))
cE=1
d0=base.I64_extend_i32_s(Hu<<(uint(cE)%32))
ys=base.I64_extend_i32_s(Hu)
Hv=b+16
Hw= *_i32(a,uint32(Hv))
d1=base.I64_extend_i32_s(Hw)
Hx=b+8
Hy= *_i32(a,uint32(Hx))
jK=base.I64_extend_i32_s(Hy<<(uint(cE)%32))
Hz=b+20
ud= *_i32(a,uint32(Hz))
jL=base.I64_extend_i32_s(ud<<(uint(cE)%32))
HA=b+4
HB= *_i32(a,uint32(HA))
aB=base.I64_extend_i32_s(HB<<(uint(cE)%32))
ue= *_i32(a,uint32(Hs))
gJ=base.I64_extend_i32_s(ue)
HC= *_i32(a,uint32(b))
aC=base.I64_extend_i32_s(HC<<(uint(cE)%32))
HD=b+32
HE= *_i32(a,uint32(HD))
HF=19
gK=base.I64_extend_i32_s(HE*HF)
rq=base.I64_extend_i32_s(HE)
HG=b+36
HH= *_i32(a,uint32(HG))
uf=38
aD=base.I64_extend_i32_s(HH*uf)
HI=b+28
ug= *_i32(a,uint32(HI))
yt=base.I64_extend_i32_s(ug<<(uint(cE)%32))
rr=base.I64_extend_i32_s(ud)
ni=base.I64_extend_i32_s(Hy)
nj=base.I64_extend_i32_s(ug*uf)
yu=base.I64_extend_i32_s(ug)
ab9=aB*d0+ni*ni+aC*d1+nj*yu+gK*base.I64_extend_i32_s(ue<<(uint(cE)%32))+aD*jL
gL=33554432
aca=ab9+gL
gM=26
acb=aB*d1+jK*ys+rr*aC+gK*yt+aD*gJ+aca>>(uint(gM)%64)
nk=16777216
acc=acb+nk
nl=25
acd=d0*ys+d1*jK+jL*aB+gJ*aC+gK*rq+aD*yt+acc>>(uint(nl)%64)
ace=acd+gL
nm=4227858432
avz=acd-ace&nm
*_u32(a,uint32(Hs))=uint32(avz)
acf=base.I64_extend_i32_s(HB)
yv=base.I64_extend_i32_s(ue*HF)
yw=base.I64_extend_i32_s(Hw<<(uint(cE)%32))
acg=base.I64_extend_i32_s(HC)
ach=base.I64_extend_i32_s(ud*uf)*rr+acg*acg+yv*yw+d0*nj+gK*jK+aB*aD
aci=ach+gL
acj=jL*yv+aC*acf+d1*nj+gK*d0+aD*ni+aci>>(uint(gM)%64)
ack=acj+nk
acl=aC*ni+aB*acf+yv*gJ+jL*nj+gK*yw+aD*d0+ack>>(uint(nl)%64)
acm=acl+gL
avA=acl-acm&nm
*_u32(a,uint32(Hx))=uint32(avA)
acn=jK*rr+d1*d0+aB*gJ+aC*yu+aD*rq+ace>>(uint(gM)%64)
aco=acn+nk
nn=4261412864
avB=acn-aco&nn
*_u32(a,uint32(HI))=uint32(avB)
acp=aC*ys+aB*ni+gJ*nj+gK*jL+aD*d1+acm>>(uint(gM)%64)
acq=acp+nk
avC=acp-acq&nn
*_u32(a,uint32(Ht))=uint32(avC)
acr=base.I64_extend_i32_s(HH)
acs=gJ*jK+d1*d1+d0*jL+aB*yt+aC*rq+aD*acr+aco>>(uint(nl)%64)
act=acs+gL
avD=acs-act&nm
*_u32(a,uint32(HD))=uint32(avD)
acu= -67108864
acv=ab9-aca&acu+acq>>(uint(nl)%64)
acw=acv+gL
avE=acb-acc&nn+int64(uint64(acw)>>(uint(gM)%64))
*_u32(a,uint32(Hz))=uint32(avE)
avF=acv-acw&nm
*_u32(a,uint32(Hv))=uint32(avF)
acx=d0*gJ+rr*yw+jK*yu+aB*rq+aC*acr+act>>(uint(gM)%64)
acy=acx+nk
avG=acx-acy&nn
*_u32(a,uint32(HG))=uint32(avG)
acz=ach-aci&acu+acy>>(uint(nl)%64)*19
acA=acz+gL
avH=acj-ack&nn+int64(uint64(acA)>>(uint(gM)%64))
*_u32(a,uint32(HA))=uint32(avH)
avI=acz-acA&nm
*_u32(a,uint32(b))=uint32(avI)
HJ=b+24
HK=b+12
HL= *_i32(a,uint32(HK))
cF=1
d2=base.I64_extend_i32_s(HL<<(uint(cF)%32))
yx=base.I64_extend_i32_s(HL)
HM=b+16
HN= *_i32(a,uint32(HM))
d3=base.I64_extend_i32_s(HN)
HO=b+8
HP= *_i32(a,uint32(HO))
jM=base.I64_extend_i32_s(HP<<(uint(cF)%32))
HQ=b+20
uh= *_i32(a,uint32(HQ))
jN=base.I64_extend_i32_s(uh<<(uint(cF)%32))
HR=b+4
HS= *_i32(a,uint32(HR))
aE=base.I64_extend_i32_s(HS<<(uint(cF)%32))
ui= *_i32(a,uint32(HJ))
gN=base.I64_extend_i32_s(ui)
HT= *_i32(a,uint32(b))
aF=base.I64_extend_i32_s(HT<<(uint(cF)%32))
HU=b+32
HV= *_i32(a,uint32(HU))
HW=19
gO=base.I64_extend_i32_s(HV*HW)
rs=base.I64_extend_i32_s(HV)
HX=b+36
HY= *_i32(a,uint32(HX))
uj=38
aG=base.I64_extend_i32_s(HY*uj)
HZ=b+28
uk= *_i32(a,uint32(HZ))
yy=base.I64_extend_i32_s(uk<<(uint(cF)%32))
rt=base.I64_extend_i32_s(uh)
no=base.I64_extend_i32_s(HP)
np=base.I64_extend_i32_s(uk*uj)
yz=base.I64_extend_i32_s(uk)
acB=aE*d2+no*no+aF*d3+np*yz+gO*base.I64_extend_i32_s(ui<<(uint(cF)%32))+aG*jN
gP=33554432
acC=acB+gP
gQ=26
acD=aE*d3+jM*yx+rt*aF+gO*yy+aG*gN+acC>>(uint(gQ)%64)
nq=16777216
acE=acD+nq
nr=25
acF=d2*yx+d3*jM+jN*aE+gN*aF+gO*rs+aG*yy+acE>>(uint(nr)%64)
acG=acF+gP
ns=4227858432
avJ=acF-acG&ns
*_u32(a,uint32(HJ))=uint32(avJ)
acH=base.I64_extend_i32_s(HS)
yA=base.I64_extend_i32_s(ui*HW)
yB=base.I64_extend_i32_s(HN<<(uint(cF)%32))
acI=base.I64_extend_i32_s(HT)
acJ=base.I64_extend_i32_s(uh*uj)*rt+acI*acI+yA*yB+d2*np+gO*jM+aE*aG
acK=acJ+gP
acL=jN*yA+aF*acH+d3*np+gO*d2+aG*no+acK>>(uint(gQ)%64)
acM=acL+nq
acN=aF*no+aE*acH+yA*gN+jN*np+gO*yB+aG*d2+acM>>(uint(nr)%64)
acO=acN+gP
avK=acN-acO&ns
*_u32(a,uint32(HO))=uint32(avK)
acP=jM*rt+d3*d2+aE*gN+aF*yz+aG*rs+acG>>(uint(gQ)%64)
acQ=acP+nq
nt=4261412864
avL=acP-acQ&nt
*_u32(a,uint32(HZ))=uint32(avL)
acR=aF*yx+aE*no+gN*np+gO*jN+aG*d3+acO>>(uint(gQ)%64)
acS=acR+nq
avM=acR-acS&nt
*_u32(a,uint32(HK))=uint32(avM)
acT=base.I64_extend_i32_s(HY)
acU=gN*jM+d3*d3+d2*jN+aE*yy+aF*rs+aG*acT+acQ>>(uint(nr)%64)
acV=acU+gP
avN=acU-acV&ns
*_u32(a,uint32(HU))=uint32(avN)
acW= -67108864
acX=acB-acC&acW+acS>>(uint(nr)%64)
acY=acX+gP
avO=acD-acE&nt+int64(uint64(acY)>>(uint(gQ)%64))
*_u32(a,uint32(HQ))=uint32(avO)
avP=acX-acY&ns
*_u32(a,uint32(HM))=uint32(avP)
acZ=d2*gN+rt*yB+jM*yz+aE*rs+aF*acT+acV>>(uint(gQ)%64)
ac0=acZ+nq
avQ=acZ-ac0&nt
*_u32(a,uint32(HX))=uint32(avQ)
ac1=acJ-acK&acW+ac0>>(uint(nr)%64)*19
ac2=ac1+gP
avR=acL-acM&nt+int64(uint64(ac2)>>(uint(gQ)%64))
*_u32(a,uint32(HR))=uint32(avR)
avS=ac1-ac2&ns
*_u32(a,uint32(b))=uint32(avS)
H0=b+24
H1=b+12
H2= *_i32(a,uint32(H1))
cG=1
d4=base.I64_extend_i32_s(H2<<(uint(cG)%32))
yC=base.I64_extend_i32_s(H2)
H3=b+16
H4= *_i32(a,uint32(H3))
d5=base.I64_extend_i32_s(H4)
H5=b+8
H6= *_i32(a,uint32(H5))
jO=base.I64_extend_i32_s(H6<<(uint(cG)%32))
H7=b+20
ul= *_i32(a,uint32(H7))
jP=base.I64_extend_i32_s(ul<<(uint(cG)%32))
H8=b+4
H9= *_i32(a,uint32(H8))
aH=base.I64_extend_i32_s(H9<<(uint(cG)%32))
um= *_i32(a,uint32(H0))
gR=base.I64_extend_i32_s(um)
Ia= *_i32(a,uint32(b))
aI=base.I64_extend_i32_s(Ia<<(uint(cG)%32))
Ib=b+32
Ic= *_i32(a,uint32(Ib))
Id=19
gS=base.I64_extend_i32_s(Ic*Id)
ru=base.I64_extend_i32_s(Ic)
Ie=b+36
If= *_i32(a,uint32(Ie))
un=38
aJ=base.I64_extend_i32_s(If*un)
Ig=b+28
uo= *_i32(a,uint32(Ig))
yD=base.I64_extend_i32_s(uo<<(uint(cG)%32))
rv=base.I64_extend_i32_s(ul)
nu=base.I64_extend_i32_s(H6)
nv=base.I64_extend_i32_s(uo*un)
yE=base.I64_extend_i32_s(uo)
ac3=aH*d4+nu*nu+aI*d5+nv*yE+gS*base.I64_extend_i32_s(um<<(uint(cG)%32))+aJ*jP
gT=33554432
ac4=ac3+gT
gU=26
ac5=aH*d5+jO*yC+rv*aI+gS*yD+aJ*gR+ac4>>(uint(gU)%64)
nw=16777216
ac6=ac5+nw
nx=25
ac7=d4*yC+d5*jO+jP*aH+gR*aI+gS*ru+aJ*yD+ac6>>(uint(nx)%64)
ac8=ac7+gT
ny=4227858432
avT=ac7-ac8&ny
*_u32(a,uint32(H0))=uint32(avT)
ac9=base.I64_extend_i32_s(H9)
yF=base.I64_extend_i32_s(um*Id)
yG=base.I64_extend_i32_s(H4<<(uint(cG)%32))
ada=base.I64_extend_i32_s(Ia)
adb=base.I64_extend_i32_s(ul*un)*rv+ada*ada+yF*yG+d4*nv+gS*jO+aH*aJ
adc=adb+gT
add=jP*yF+aI*ac9+d5*nv+gS*d4+aJ*nu+adc>>(uint(gU)%64)
ade=add+nw
adf=aI*nu+aH*ac9+yF*gR+jP*nv+gS*yG+aJ*d4+ade>>(uint(nx)%64)
adg=adf+gT
avU=adf-adg&ny
*_u32(a,uint32(H5))=uint32(avU)
adh=jO*rv+d5*d4+aH*gR+aI*yE+aJ*ru+ac8>>(uint(gU)%64)
adi=adh+nw
nz=4261412864
avV=adh-adi&nz
*_u32(a,uint32(Ig))=uint32(avV)
adj=aI*yC+aH*nu+gR*nv+gS*jP+aJ*d5+adg>>(uint(gU)%64)
adk=adj+nw
avW=adj-adk&nz
*_u32(a,uint32(H1))=uint32(avW)
adl=base.I64_extend_i32_s(If)
adm=gR*jO+d5*d5+d4*jP+aH*yD+aI*ru+aJ*adl+adi>>(uint(nx)%64)
adn=adm+gT
avX=adm-adn&ny
*_u32(a,uint32(Ib))=uint32(avX)
ado= -67108864
adp=ac3-ac4&ado+adk>>(uint(nx)%64)
adq=adp+gT
avY=ac5-ac6&nz+int64(uint64(adq)>>(uint(gU)%64))
*_u32(a,uint32(H7))=uint32(avY)
avZ=adp-adq&ny
*_u32(a,uint32(H3))=uint32(avZ)
adr=d4*gR+rv*yG+jO*yE+aH*ru+aI*adl+adn>>(uint(gU)%64)
ads=adr+nw
av0=adr-ads&nz
*_u32(a,uint32(Ie))=uint32(av0)
adt=adb-adc&ado+ads>>(uint(nx)%64)*19
adu=adt+gT
av1=add-ade&nz+int64(uint64(adu)>>(uint(gU)%64))
*_u32(a,uint32(H8))=uint32(av1)
av2=adt-adu&ny
*_u32(a,uint32(b))=uint32(av2)
Ih=b+24
Ii=b+12
Ij= *_i32(a,uint32(Ii))
cH=1
d6=base.I64_extend_i32_s(Ij<<(uint(cH)%32))
yH=base.I64_extend_i32_s(Ij)
Ik=b+16
Il= *_i32(a,uint32(Ik))
d7=base.I64_extend_i32_s(Il)
Im=b+8
In= *_i32(a,uint32(Im))
jQ=base.I64_extend_i32_s(In<<(uint(cH)%32))
Io=b+20
up= *_i32(a,uint32(Io))
jR=base.I64_extend_i32_s(up<<(uint(cH)%32))
Ip=b+4
Iq= *_i32(a,uint32(Ip))
aK=base.I64_extend_i32_s(Iq<<(uint(cH)%32))
uq= *_i32(a,uint32(Ih))
gV=base.I64_extend_i32_s(uq)
Ir= *_i32(a,uint32(b))
aL=base.I64_extend_i32_s(Ir<<(uint(cH)%32))
Is=b+32
It= *_i32(a,uint32(Is))
Iu=19
gW=base.I64_extend_i32_s(It*Iu)
rw=base.I64_extend_i32_s(It)
Iv=b+36
Iw= *_i32(a,uint32(Iv))
ur=38
aM=base.I64_extend_i32_s(Iw*ur)
Ix=b+28
us= *_i32(a,uint32(Ix))
yI=base.I64_extend_i32_s(us<<(uint(cH)%32))
rx=base.I64_extend_i32_s(up)
nA=base.I64_extend_i32_s(In)
nB=base.I64_extend_i32_s(us*ur)
yJ=base.I64_extend_i32_s(us)
adv=aK*d6+nA*nA+aL*d7+nB*yJ+gW*base.I64_extend_i32_s(uq<<(uint(cH)%32))+aM*jR
gX=33554432
adw=adv+gX
gY=26
adx=aK*d7+jQ*yH+rx*aL+gW*yI+aM*gV+adw>>(uint(gY)%64)
nC=16777216
ady=adx+nC
nD=25
adz=d6*yH+d7*jQ+jR*aK+gV*aL+gW*rw+aM*yI+ady>>(uint(nD)%64)
adA=adz+gX
nE=4227858432
av3=adz-adA&nE
*_u32(a,uint32(Ih))=uint32(av3)
adB=base.I64_extend_i32_s(Iq)
yK=base.I64_extend_i32_s(uq*Iu)
yL=base.I64_extend_i32_s(Il<<(uint(cH)%32))
adC=base.I64_extend_i32_s(Ir)
adD=base.I64_extend_i32_s(up*ur)*rx+adC*adC+yK*yL+d6*nB+gW*jQ+aK*aM
adE=adD+gX
adF=jR*yK+aL*adB+d7*nB+gW*d6+aM*nA+adE>>(uint(gY)%64)
adG=adF+nC
adH=aL*nA+aK*adB+yK*gV+jR*nB+gW*yL+aM*d6+adG>>(uint(nD)%64)
adI=adH+gX
av4=adH-adI&nE
*_u32(a,uint32(Im))=uint32(av4)
adJ=jQ*rx+d7*d6+aK*gV+aL*yJ+aM*rw+adA>>(uint(gY)%64)
adK=adJ+nC
nF=4261412864
av5=adJ-adK&nF
*_u32(a,uint32(Ix))=uint32(av5)
adL=aL*yH+aK*nA+gV*nB+gW*jR+aM*d7+adI>>(uint(gY)%64)
adM=adL+nC
av6=adL-adM&nF
*_u32(a,uint32(Ii))=uint32(av6)
adN=base.I64_extend_i32_s(Iw)
adO=gV*jQ+d7*d7+d6*jR+aK*yI+aL*rw+aM*adN+adK>>(uint(nD)%64)
adP=adO+gX
av7=adO-adP&nE
*_u32(a,uint32(Is))=uint32(av7)
adQ= -67108864
adR=adv-adw&adQ+adM>>(uint(nD)%64)
adS=adR+gX
av8=adx-ady&nF+int64(uint64(adS)>>(uint(gY)%64))
*_u32(a,uint32(Io))=uint32(av8)
av9=adR-adS&nE
*_u32(a,uint32(Ik))=uint32(av9)
adT=d6*gV+rx*yL+jQ*yJ+aK*rw+aL*adN+adP>>(uint(gY)%64)
adU=adT+nC
awa=adT-adU&nF
*_u32(a,uint32(Iv))=uint32(awa)
adV=adD-adE&adQ+adU>>(uint(nD)%64)*19
adW=adV+gX
awb=adF-adG&nF+int64(uint64(adW)>>(uint(gY)%64))
*_u32(a,uint32(Ip))=uint32(awb)
awc=adV-adW&nE
*_u32(a,uint32(b))=uint32(awc)
Iy=b+24
Iz=b+12
IA= *_i32(a,uint32(Iz))
cI=1
d8=base.I64_extend_i32_s(IA<<(uint(cI)%32))
yM=base.I64_extend_i32_s(IA)
IB=b+16
IC= *_i32(a,uint32(IB))
d9=base.I64_extend_i32_s(IC)
ID=b+8
IE= *_i32(a,uint32(ID))
jS=base.I64_extend_i32_s(IE<<(uint(cI)%32))
IF=b+20
ut= *_i32(a,uint32(IF))
jT=base.I64_extend_i32_s(ut<<(uint(cI)%32))
IG=b+4
IH= *_i32(a,uint32(IG))
aN=base.I64_extend_i32_s(IH<<(uint(cI)%32))
uu= *_i32(a,uint32(Iy))
gZ=base.I64_extend_i32_s(uu)
II= *_i32(a,uint32(b))
aO=base.I64_extend_i32_s(II<<(uint(cI)%32))
IJ=b+32
IK= *_i32(a,uint32(IJ))
IL=19
g0=base.I64_extend_i32_s(IK*IL)
ry=base.I64_extend_i32_s(IK)
IM=b+36
IN= *_i32(a,uint32(IM))
uv=38
aP=base.I64_extend_i32_s(IN*uv)
IO=b+28
uw= *_i32(a,uint32(IO))
yN=base.I64_extend_i32_s(uw<<(uint(cI)%32))
rz=base.I64_extend_i32_s(ut)
nG=base.I64_extend_i32_s(IE)
nH=base.I64_extend_i32_s(uw*uv)
yO=base.I64_extend_i32_s(uw)
adX=aN*d8+nG*nG+aO*d9+nH*yO+g0*base.I64_extend_i32_s(uu<<(uint(cI)%32))+aP*jT
g1=33554432
adY=adX+g1
g2=26
adZ=aN*d9+jS*yM+rz*aO+g0*yN+aP*gZ+adY>>(uint(g2)%64)
nI=16777216
ad0=adZ+nI
nJ=25
ad1=d8*yM+d9*jS+jT*aN+gZ*aO+g0*ry+aP*yN+ad0>>(uint(nJ)%64)
ad2=ad1+g1
nK=4227858432
awd=ad1-ad2&nK
*_u32(a,uint32(Iy))=uint32(awd)
ad3=base.I64_extend_i32_s(IH)
yP=base.I64_extend_i32_s(uu*IL)
yQ=base.I64_extend_i32_s(IC<<(uint(cI)%32))
ad4=base.I64_extend_i32_s(II)
ad5=base.I64_extend_i32_s(ut*uv)*rz+ad4*ad4+yP*yQ+d8*nH+g0*jS+aN*aP
ad6=ad5+g1
ad7=jT*yP+aO*ad3+d9*nH+g0*d8+aP*nG+ad6>>(uint(g2)%64)
ad8=ad7+nI
ad9=aO*nG+aN*ad3+yP*gZ+jT*nH+g0*yQ+aP*d8+ad8>>(uint(nJ)%64)
aea=ad9+g1
awe=ad9-aea&nK
*_u32(a,uint32(ID))=uint32(awe)
aeb=jS*rz+d9*d8+aN*gZ+aO*yO+aP*ry+ad2>>(uint(g2)%64)
aec=aeb+nI
nL=4261412864
awf=aeb-aec&nL
*_u32(a,uint32(IO))=uint32(awf)
aed=aO*yM+aN*nG+gZ*nH+g0*jT+aP*d9+aea>>(uint(g2)%64)
aee=aed+nI
awg=aed-aee&nL
*_u32(a,uint32(Iz))=uint32(awg)
aef=base.I64_extend_i32_s(IN)
aeg=gZ*jS+d9*d9+d8*jT+aN*yN+aO*ry+aP*aef+aec>>(uint(nJ)%64)
aeh=aeg+g1
awh=aeg-aeh&nK
*_u32(a,uint32(IJ))=uint32(awh)
aei= -67108864
aej=adX-adY&aei+aee>>(uint(nJ)%64)
aek=aej+g1
awi=adZ-ad0&nL+int64(uint64(aek)>>(uint(g2)%64))
*_u32(a,uint32(IF))=uint32(awi)
awj=aej-aek&nK
*_u32(a,uint32(IB))=uint32(awj)
ael=d8*gZ+rz*yQ+jS*yO+aN*ry+aO*aef+aeh>>(uint(g2)%64)
aem=ael+nI
awk=ael-aem&nL
*_u32(a,uint32(IM))=uint32(awk)
aen=ad5-ad6&aei+aem>>(uint(nJ)%64)*19
aeo=aen+g1
awl=ad7-ad8&nL+int64(uint64(aeo)>>(uint(g2)%64))
*_u32(a,uint32(IG))=uint32(awl)
awm=aen-aeo&nK
*_u32(a,uint32(b))=uint32(awm)
IP=b+24
IQ=b+12
IR= *_i32(a,uint32(IQ))
cJ=1
ea=base.I64_extend_i32_s(IR<<(uint(cJ)%32))
yR=base.I64_extend_i32_s(IR)
IS=b+16
IT= *_i32(a,uint32(IS))
eb=base.I64_extend_i32_s(IT)
IU=b+8
IV= *_i32(a,uint32(IU))
jU=base.I64_extend_i32_s(IV<<(uint(cJ)%32))
IW=b+20
ux= *_i32(a,uint32(IW))
jV=base.I64_extend_i32_s(ux<<(uint(cJ)%32))
IX=b+4
IY= *_i32(a,uint32(IX))
aQ=base.I64_extend_i32_s(IY<<(uint(cJ)%32))
uy= *_i32(a,uint32(IP))
g3=base.I64_extend_i32_s(uy)
IZ= *_i32(a,uint32(b))
aR=base.I64_extend_i32_s(IZ<<(uint(cJ)%32))
I0=b+32
I1= *_i32(a,uint32(I0))
I2=19
g4=base.I64_extend_i32_s(I1*I2)
rA=base.I64_extend_i32_s(I1)
I3=b+36
I4= *_i32(a,uint32(I3))
uz=38
aS=base.I64_extend_i32_s(I4*uz)
I5=b+28
uA= *_i32(a,uint32(I5))
yS=base.I64_extend_i32_s(uA<<(uint(cJ)%32))
rB=base.I64_extend_i32_s(ux)
nM=base.I64_extend_i32_s(IV)
nN=base.I64_extend_i32_s(uA*uz)
yT=base.I64_extend_i32_s(uA)
aep=aQ*ea+nM*nM+aR*eb+nN*yT+g4*base.I64_extend_i32_s(uy<<(uint(cJ)%32))+aS*jV
g5=33554432
aeq=aep+g5
g6=26
aer=aQ*eb+jU*yR+rB*aR+g4*yS+aS*g3+aeq>>(uint(g6)%64)
nO=16777216
aes=aer+nO
nP=25
aet=ea*yR+eb*jU+jV*aQ+g3*aR+g4*rA+aS*yS+aes>>(uint(nP)%64)
aeu=aet+g5
nQ=4227858432
awn=aet-aeu&nQ
*_u32(a,uint32(IP))=uint32(awn)
aev=base.I64_extend_i32_s(IY)
yU=base.I64_extend_i32_s(uy*I2)
yV=base.I64_extend_i32_s(IT<<(uint(cJ)%32))
aew=base.I64_extend_i32_s(IZ)
aex=base.I64_extend_i32_s(ux*uz)*rB+aew*aew+yU*yV+ea*nN+g4*jU+aQ*aS
aey=aex+g5
aez=jV*yU+aR*aev+eb*nN+g4*ea+aS*nM+aey>>(uint(g6)%64)
aeA=aez+nO
aeB=aR*nM+aQ*aev+yU*g3+jV*nN+g4*yV+aS*ea+aeA>>(uint(nP)%64)
aeC=aeB+g5
awo=aeB-aeC&nQ
*_u32(a,uint32(IU))=uint32(awo)
aeD=jU*rB+eb*ea+aQ*g3+aR*yT+aS*rA+aeu>>(uint(g6)%64)
aeE=aeD+nO
nR=4261412864
awp=aeD-aeE&nR
*_u32(a,uint32(I5))=uint32(awp)
aeF=aR*yR+aQ*nM+g3*nN+g4*jV+aS*eb+aeC>>(uint(g6)%64)
aeG=aeF+nO
awq=aeF-aeG&nR
*_u32(a,uint32(IQ))=uint32(awq)
aeH=base.I64_extend_i32_s(I4)
aeI=g3*jU+eb*eb+ea*jV+aQ*yS+aR*rA+aS*aeH+aeE>>(uint(nP)%64)
aeJ=aeI+g5
awr=aeI-aeJ&nQ
*_u32(a,uint32(I0))=uint32(awr)
aeK= -67108864
aeL=aep-aeq&aeK+aeG>>(uint(nP)%64)
aeM=aeL+g5
aws=aer-aes&nR+int64(uint64(aeM)>>(uint(g6)%64))
*_u32(a,uint32(IW))=uint32(aws)
awt=aeL-aeM&nQ
*_u32(a,uint32(IS))=uint32(awt)
aeN=ea*g3+rB*yV+jU*yT+aQ*rA+aR*aeH+aeJ>>(uint(g6)%64)
aeO=aeN+nO
awu=aeN-aeO&nR
*_u32(a,uint32(I3))=uint32(awu)
aeP=aex-aey&aeK+aeO>>(uint(nP)%64)*19
aeQ=aeP+g5
awv=aez-aeA&nR+int64(uint64(aeQ)>>(uint(g6)%64))
*_u32(a,uint32(IX))=uint32(awv)
aww=aeP-aeQ&nQ
*_u32(a,uint32(b))=uint32(aww)
I6=b+24
I7=b+12
I8= *_i32(a,uint32(I7))
cK=1
ec=base.I64_extend_i32_s(I8<<(uint(cK)%32))
yW=base.I64_extend_i32_s(I8)
I9=b+16
Ja= *_i32(a,uint32(I9))
ed=base.I64_extend_i32_s(Ja)
Jb=b+8
Jc= *_i32(a,uint32(Jb))
jW=base.I64_extend_i32_s(Jc<<(uint(cK)%32))
Jd=b+20
uB= *_i32(a,uint32(Jd))
jX=base.I64_extend_i32_s(uB<<(uint(cK)%32))
Je=b+4
Jf= *_i32(a,uint32(Je))
aT=base.I64_extend_i32_s(Jf<<(uint(cK)%32))
uC= *_i32(a,uint32(I6))
g7=base.I64_extend_i32_s(uC)
Jg= *_i32(a,uint32(b))
aU=base.I64_extend_i32_s(Jg<<(uint(cK)%32))
Jh=b+32
Ji= *_i32(a,uint32(Jh))
Jj=19
g8=base.I64_extend_i32_s(Ji*Jj)
rC=base.I64_extend_i32_s(Ji)
Jk=b+36
Jl= *_i32(a,uint32(Jk))
uD=38
aV=base.I64_extend_i32_s(Jl*uD)
Jm=b+28
uE= *_i32(a,uint32(Jm))
yX=base.I64_extend_i32_s(uE<<(uint(cK)%32))
rD=base.I64_extend_i32_s(uB)
nS=base.I64_extend_i32_s(Jc)
nT=base.I64_extend_i32_s(uE*uD)
yY=base.I64_extend_i32_s(uE)
aeR=aT*ec+nS*nS+aU*ed+nT*yY+g8*base.I64_extend_i32_s(uC<<(uint(cK)%32))+aV*jX
g9=33554432
aeS=aeR+g9
ha=26
aeT=aT*ed+jW*yW+rD*aU+g8*yX+aV*g7+aeS>>(uint(ha)%64)
nU=16777216
aeU=aeT+nU
nV=25
aeV=ec*yW+ed*jW+jX*aT+g7*aU+g8*rC+aV*yX+aeU>>(uint(nV)%64)
aeW=aeV+g9
nW=4227858432
awx=aeV-aeW&nW
*_u32(a,uint32(I6))=uint32(awx)
aeX=base.I64_extend_i32_s(Jf)
yZ=base.I64_extend_i32_s(uC*Jj)
y0=base.I64_extend_i32_s(Ja<<(uint(cK)%32))
aeY=base.I64_extend_i32_s(Jg)
aeZ=base.I64_extend_i32_s(uB*uD)*rD+aeY*aeY+yZ*y0+ec*nT+g8*jW+aT*aV
ae0=aeZ+g9
ae1=jX*yZ+aU*aeX+ed*nT+g8*ec+aV*nS+ae0>>(uint(ha)%64)
ae2=ae1+nU
ae3=aU*nS+aT*aeX+yZ*g7+jX*nT+g8*y0+aV*ec+ae2>>(uint(nV)%64)
ae4=ae3+g9
awy=ae3-ae4&nW
*_u32(a,uint32(Jb))=uint32(awy)
ae5=jW*rD+ed*ec+aT*g7+aU*yY+aV*rC+aeW>>(uint(ha)%64)
ae6=ae5+nU
nX=4261412864
awz=ae5-ae6&nX
*_u32(a,uint32(Jm))=uint32(awz)
ae7=aU*yW+aT*nS+g7*nT+g8*jX+aV*ed+ae4>>(uint(ha)%64)
ae8=ae7+nU
awA=ae7-ae8&nX
*_u32(a,uint32(I7))=uint32(awA)
ae9=base.I64_extend_i32_s(Jl)
afa=g7*jW+ed*ed+ec*jX+aT*yX+aU*rC+aV*ae9+ae6>>(uint(nV)%64)
afb=afa+g9
awB=afa-afb&nW
*_u32(a,uint32(Jh))=uint32(awB)
afc= -67108864
afd=aeR-aeS&afc+ae8>>(uint(nV)%64)
afe=afd+g9
awC=aeT-aeU&nX+int64(uint64(afe)>>(uint(ha)%64))
*_u32(a,uint32(Jd))=uint32(awC)
awD=afd-afe&nW
*_u32(a,uint32(I9))=uint32(awD)
aff=ec*g7+rD*y0+jW*yY+aT*rC+aU*ae9+afb>>(uint(ha)%64)
afg=aff+nU
awE=aff-afg&nX
*_u32(a,uint32(Jk))=uint32(awE)
afh=aeZ-ae0&afc+afg>>(uint(nV)%64)*19
afi=afh+g9
awF=ae1-ae2&nX+int64(uint64(afi)>>(uint(ha)%64))
*_u32(a,uint32(Je))=uint32(awF)
awG=afh-afi&nW
*_u32(a,uint32(b))=uint32(awG)
Jn=b+24
Jo=b+12
Jp= *_i32(a,uint32(Jo))
cL=1
ee=base.I64_extend_i32_s(Jp<<(uint(cL)%32))
y1=base.I64_extend_i32_s(Jp)
Jq=b+16
Jr= *_i32(a,uint32(Jq))
ef=base.I64_extend_i32_s(Jr)
Js=b+8
Jt= *_i32(a,uint32(Js))
jY=base.I64_extend_i32_s(Jt<<(uint(cL)%32))
Ju=b+20
uF= *_i32(a,uint32(Ju))
jZ=base.I64_extend_i32_s(uF<<(uint(cL)%32))
Jv=b+4
Jw= *_i32(a,uint32(Jv))
aW=base.I64_extend_i32_s(Jw<<(uint(cL)%32))
uG= *_i32(a,uint32(Jn))
hb=base.I64_extend_i32_s(uG)
Jx= *_i32(a,uint32(b))
aX=base.I64_extend_i32_s(Jx<<(uint(cL)%32))
Jy=b+32
Jz= *_i32(a,uint32(Jy))
JA=19
hc=base.I64_extend_i32_s(Jz*JA)
rE=base.I64_extend_i32_s(Jz)
JB=b+36
JC= *_i32(a,uint32(JB))
uH=38
aY=base.I64_extend_i32_s(JC*uH)
JD=b+28
uI= *_i32(a,uint32(JD))
y2=base.I64_extend_i32_s(uI<<(uint(cL)%32))
rF=base.I64_extend_i32_s(uF)
nY=base.I64_extend_i32_s(Jt)
nZ=base.I64_extend_i32_s(uI*uH)
y3=base.I64_extend_i32_s(uI)
afj=aW*ee+nY*nY+aX*ef+nZ*y3+hc*base.I64_extend_i32_s(uG<<(uint(cL)%32))+aY*jZ
hd=33554432
afk=afj+hd
he=26
afl=aW*ef+jY*y1+rF*aX+hc*y2+aY*hb+afk>>(uint(he)%64)
n0=16777216
afm=afl+n0
n1=25
afn=ee*y1+ef*jY+jZ*aW+hb*aX+hc*rE+aY*y2+afm>>(uint(n1)%64)
afo=afn+hd
n2=4227858432
awH=afn-afo&n2
*_u32(a,uint32(Jn))=uint32(awH)
afp=base.I64_extend_i32_s(Jw)
y4=base.I64_extend_i32_s(uG*JA)
y5=base.I64_extend_i32_s(Jr<<(uint(cL)%32))
afq=base.I64_extend_i32_s(Jx)
afr=base.I64_extend_i32_s(uF*uH)*rF+afq*afq+y4*y5+ee*nZ+hc*jY+aW*aY
afs=afr+hd
aft=jZ*y4+aX*afp+ef*nZ+hc*ee+aY*nY+afs>>(uint(he)%64)
afu=aft+n0
afv=aX*nY+aW*afp+y4*hb+jZ*nZ+hc*y5+aY*ee+afu>>(uint(n1)%64)
afw=afv+hd
awI=afv-afw&n2
*_u32(a,uint32(Js))=uint32(awI)
afx=jY*rF+ef*ee+aW*hb+aX*y3+aY*rE+afo>>(uint(he)%64)
afy=afx+n0
n3=4261412864
awJ=afx-afy&n3
*_u32(a,uint32(JD))=uint32(awJ)
afz=aX*y1+aW*nY+hb*nZ+hc*jZ+aY*ef+afw>>(uint(he)%64)
afA=afz+n0
awK=afz-afA&n3
*_u32(a,uint32(Jo))=uint32(awK)
afB=base.I64_extend_i32_s(JC)
afC=hb*jY+ef*ef+ee*jZ+aW*y2+aX*rE+aY*afB+afy>>(uint(n1)%64)
afD=afC+hd
awL=afC-afD&n2
*_u32(a,uint32(Jy))=uint32(awL)
afE= -67108864
afF=afj-afk&afE+afA>>(uint(n1)%64)
afG=afF+hd
awM=afl-afm&n3+int64(uint64(afG)>>(uint(he)%64))
*_u32(a,uint32(Ju))=uint32(awM)
awN=afF-afG&n2
*_u32(a,uint32(Jq))=uint32(awN)
afH=ee*hb+rF*y5+jY*y3+aW*rE+aX*afB+afD>>(uint(he)%64)
afI=afH+n0
awO=afH-afI&n3
*_u32(a,uint32(JB))=uint32(awO)
afJ=afr-afs&afE+afI>>(uint(n1)%64)*19
afK=afJ+hd
awP=aft-afu&n3+int64(uint64(afK)>>(uint(he)%64))
*_u32(a,uint32(Jv))=uint32(awP)
awQ=afJ-afK&n2
*_u32(a,uint32(b))=uint32(awQ)
JE=b+24
JF=b+12
JG= *_i32(a,uint32(JF))
cM=1
eg=base.I64_extend_i32_s(JG<<(uint(cM)%32))
y6=base.I64_extend_i32_s(JG)
JH=b+16
JI= *_i32(a,uint32(JH))
eh=base.I64_extend_i32_s(JI)
JJ=b+8
JK= *_i32(a,uint32(JJ))
j0=base.I64_extend_i32_s(JK<<(uint(cM)%32))
JL=b+20
uJ= *_i32(a,uint32(JL))
j1=base.I64_extend_i32_s(uJ<<(uint(cM)%32))
JM=b+4
JN= *_i32(a,uint32(JM))
aZ=base.I64_extend_i32_s(JN<<(uint(cM)%32))
uK= *_i32(a,uint32(JE))
hf=base.I64_extend_i32_s(uK)
JO= *_i32(a,uint32(b))
a0=base.I64_extend_i32_s(JO<<(uint(cM)%32))
JP=b+32
JQ= *_i32(a,uint32(JP))
JR=19
hg=base.I64_extend_i32_s(JQ*JR)
rG=base.I64_extend_i32_s(JQ)
JS=b+36
JT= *_i32(a,uint32(JS))
uL=38
a1=base.I64_extend_i32_s(JT*uL)
JU=b+28
uM= *_i32(a,uint32(JU))
y7=base.I64_extend_i32_s(uM<<(uint(cM)%32))
rH=base.I64_extend_i32_s(uJ)
n4=base.I64_extend_i32_s(JK)
n5=base.I64_extend_i32_s(uM*uL)
y8=base.I64_extend_i32_s(uM)
afL=aZ*eg+n4*n4+a0*eh+n5*y8+hg*base.I64_extend_i32_s(uK<<(uint(cM)%32))+a1*j1
hh=33554432
afM=afL+hh
hi=26
afN=aZ*eh+j0*y6+rH*a0+hg*y7+a1*hf+afM>>(uint(hi)%64)
n6=16777216
afO=afN+n6
n7=25
afP=eg*y6+eh*j0+j1*aZ+hf*a0+hg*rG+a1*y7+afO>>(uint(n7)%64)
afQ=afP+hh
n8=4227858432
awR=afP-afQ&n8
*_u32(a,uint32(JE))=uint32(awR)
afR=base.I64_extend_i32_s(JN)
y9=base.I64_extend_i32_s(uK*JR)
za=base.I64_extend_i32_s(JI<<(uint(cM)%32))
afS=base.I64_extend_i32_s(JO)
afT=base.I64_extend_i32_s(uJ*uL)*rH+afS*afS+y9*za+eg*n5+hg*j0+aZ*a1
afU=afT+hh
afV=j1*y9+a0*afR+eh*n5+hg*eg+a1*n4+afU>>(uint(hi)%64)
afW=afV+n6
afX=a0*n4+aZ*afR+y9*hf+j1*n5+hg*za+a1*eg+afW>>(uint(n7)%64)
afY=afX+hh
awS=afX-afY&n8
*_u32(a,uint32(JJ))=uint32(awS)
afZ=j0*rH+eh*eg+aZ*hf+a0*y8+a1*rG+afQ>>(uint(hi)%64)
af0=afZ+n6
n9=4261412864
awT=afZ-af0&n9
*_u32(a,uint32(JU))=uint32(awT)
af1=a0*y6+aZ*n4+hf*n5+hg*j1+a1*eh+afY>>(uint(hi)%64)
af2=af1+n6
awU=af1-af2&n9
*_u32(a,uint32(JF))=uint32(awU)
af3=base.I64_extend_i32_s(JT)
af4=hf*j0+eh*eh+eg*j1+aZ*y7+a0*rG+a1*af3+af0>>(uint(n7)%64)
af5=af4+hh
awV=af4-af5&n8
*_u32(a,uint32(JP))=uint32(awV)
af6= -67108864
af7=afL-afM&af6+af2>>(uint(n7)%64)
af8=af7+hh
awW=afN-afO&n9+int64(uint64(af8)>>(uint(hi)%64))
*_u32(a,uint32(JL))=uint32(awW)
awX=af7-af8&n8
*_u32(a,uint32(JH))=uint32(awX)
af9=eg*hf+rH*za+j0*y8+aZ*rG+a0*af3+af5>>(uint(hi)%64)
aga=af9+n6
awY=af9-aga&n9
*_u32(a,uint32(JS))=uint32(awY)
agb=afT-afU&af6+aga>>(uint(n7)%64)*19
agc=agb+hh
awZ=afV-afW&n9+int64(uint64(agc)>>(uint(hi)%64))
*_u32(a,uint32(JM))=uint32(awZ)
aw0=agb-agc&n8
*_u32(a,uint32(b))=uint32(aw0)
JV=b+24
JW=b+12
JX= *_i32(a,uint32(JW))
cN=1
ei=base.I64_extend_i32_s(JX<<(uint(cN)%32))
zb=base.I64_extend_i32_s(JX)
JY=b+16
JZ= *_i32(a,uint32(JY))
ej=base.I64_extend_i32_s(JZ)
J0=b+8
J1= *_i32(a,uint32(J0))
j2=base.I64_extend_i32_s(J1<<(uint(cN)%32))
J2=b+20
uN= *_i32(a,uint32(J2))
j3=base.I64_extend_i32_s(uN<<(uint(cN)%32))
J3=b+4
J4= *_i32(a,uint32(J3))
a2=base.I64_extend_i32_s(J4<<(uint(cN)%32))
uO= *_i32(a,uint32(JV))
hj=base.I64_extend_i32_s(uO)
J5= *_i32(a,uint32(b))
a3=base.I64_extend_i32_s(J5<<(uint(cN)%32))
J6=b+32
J7= *_i32(a,uint32(J6))
J8=19
hk=base.I64_extend_i32_s(J7*J8)
rI=base.I64_extend_i32_s(J7)
J9=b+36
Ka= *_i32(a,uint32(J9))
uP=38
a4=base.I64_extend_i32_s(Ka*uP)
Kb=b+28
uQ= *_i32(a,uint32(Kb))
zc=base.I64_extend_i32_s(uQ<<(uint(cN)%32))
rJ=base.I64_extend_i32_s(uN)
oa=base.I64_extend_i32_s(J1)
ob=base.I64_extend_i32_s(uQ*uP)
zd=base.I64_extend_i32_s(uQ)
agd=a2*ei+oa*oa+a3*ej+ob*zd+hk*base.I64_extend_i32_s(uO<<(uint(cN)%32))+a4*j3
hl=33554432
age=agd+hl
hm=26
agf=a2*ej+j2*zb+rJ*a3+hk*zc+a4*hj+age>>(uint(hm)%64)
oc=16777216
agg=agf+oc
od=25
agh=ei*zb+ej*j2+j3*a2+hj*a3+hk*rI+a4*zc+agg>>(uint(od)%64)
agi=agh+hl
oe=4227858432
aw1=agh-agi&oe
*_u32(a,uint32(JV))=uint32(aw1)
agj=base.I64_extend_i32_s(J4)
ze=base.I64_extend_i32_s(uO*J8)
zf=base.I64_extend_i32_s(JZ<<(uint(cN)%32))
agk=base.I64_extend_i32_s(J5)
agl=base.I64_extend_i32_s(uN*uP)*rJ+agk*agk+ze*zf+ei*ob+hk*j2+a2*a4
agm=agl+hl
agn=j3*ze+a3*agj+ej*ob+hk*ei+a4*oa+agm>>(uint(hm)%64)
ago=agn+oc
agp=a3*oa+a2*agj+ze*hj+j3*ob+hk*zf+a4*ei+ago>>(uint(od)%64)
agq=agp+hl
aw2=agp-agq&oe
*_u32(a,uint32(J0))=uint32(aw2)
agr=j2*rJ+ej*ei+a2*hj+a3*zd+a4*rI+agi>>(uint(hm)%64)
ags=agr+oc
of=4261412864
aw3=agr-ags&of
*_u32(a,uint32(Kb))=uint32(aw3)
agt=a3*zb+a2*oa+hj*ob+hk*j3+a4*ej+agq>>(uint(hm)%64)
agu=agt+oc
aw4=agt-agu&of
*_u32(a,uint32(JW))=uint32(aw4)
agv=base.I64_extend_i32_s(Ka)
agw=hj*j2+ej*ej+ei*j3+a2*zc+a3*rI+a4*agv+ags>>(uint(od)%64)
agx=agw+hl
aw5=agw-agx&oe
*_u32(a,uint32(J6))=uint32(aw5)
agy= -67108864
agz=agd-age&agy+agu>>(uint(od)%64)
agA=agz+hl
aw6=agf-agg&of+int64(uint64(agA)>>(uint(hm)%64))
*_u32(a,uint32(J2))=uint32(aw6)
aw7=agz-agA&oe
*_u32(a,uint32(JY))=uint32(aw7)
agB=ei*hj+rJ*zf+j2*zd+a2*rI+a3*agv+agx>>(uint(hm)%64)
agC=agB+oc
aw8=agB-agC&of
*_u32(a,uint32(J9))=uint32(aw8)
agD=agl-agm&agy+agC>>(uint(od)%64)*19
agE=agD+hl
aw9=agn-ago&of+int64(uint64(agE)>>(uint(hm)%64))
*_u32(a,uint32(J3))=uint32(aw9)
axa=agD-agE&oe
*_u32(a,uint32(b))=uint32(axa)
Kc=b+24
Kd=b+12
Ke= *_i32(a,uint32(Kd))
cO=1
ek=base.I64_extend_i32_s(Ke<<(uint(cO)%32))
zg=base.I64_extend_i32_s(Ke)
Kf=b+16
Kg= *_i32(a,uint32(Kf))
el=base.I64_extend_i32_s(Kg)
Kh=b+8
Ki= *_i32(a,uint32(Kh))
j4=base.I64_extend_i32_s(Ki<<(uint(cO)%32))
Kj=b+20
uR= *_i32(a,uint32(Kj))
j5=base.I64_extend_i32_s(uR<<(uint(cO)%32))
Kk=b+4
Kl= *_i32(a,uint32(Kk))
a5=base.I64_extend_i32_s(Kl<<(uint(cO)%32))
uS= *_i32(a,uint32(Kc))
hn=base.I64_extend_i32_s(uS)
Km= *_i32(a,uint32(b))
a6=base.I64_extend_i32_s(Km<<(uint(cO)%32))
Kn=b+32
Ko= *_i32(a,uint32(Kn))
Kp=19
ho=base.I64_extend_i32_s(Ko*Kp)
rK=base.I64_extend_i32_s(Ko)
Kq=b+36
Kr= *_i32(a,uint32(Kq))
uT=38
a7=base.I64_extend_i32_s(Kr*uT)
Ks=b+28
uU= *_i32(a,uint32(Ks))
zh=base.I64_extend_i32_s(uU<<(uint(cO)%32))
rL=base.I64_extend_i32_s(uR)
og=base.I64_extend_i32_s(Ki)
oh=base.I64_extend_i32_s(uU*uT)
zi=base.I64_extend_i32_s(uU)
agF=a5*ek+og*og+a6*el+oh*zi+ho*base.I64_extend_i32_s(uS<<(uint(cO)%32))+a7*j5
hp=33554432
agG=agF+hp
hq=26
agH=a5*el+j4*zg+rL*a6+ho*zh+a7*hn+agG>>(uint(hq)%64)
oi=16777216
agI=agH+oi
oj=25
agJ=ek*zg+el*j4+j5*a5+hn*a6+ho*rK+a7*zh+agI>>(uint(oj)%64)
agK=agJ+hp
ok=4227858432
axb=agJ-agK&ok
*_u32(a,uint32(Kc))=uint32(axb)
agL=base.I64_extend_i32_s(Kl)
zj=base.I64_extend_i32_s(uS*Kp)
zk=base.I64_extend_i32_s(Kg<<(uint(cO)%32))
agM=base.I64_extend_i32_s(Km)
agN=base.I64_extend_i32_s(uR*uT)*rL+agM*agM+zj*zk+ek*oh+ho*j4+a5*a7
agO=agN+hp
agP=j5*zj+a6*agL+el*oh+ho*ek+a7*og+agO>>(uint(hq)%64)
agQ=agP+oi
agR=a6*og+a5*agL+zj*hn+j5*oh+ho*zk+a7*ek+agQ>>(uint(oj)%64)
agS=agR+hp
axc=agR-agS&ok
*_u32(a,uint32(Kh))=uint32(axc)
agT=j4*rL+el*ek+a5*hn+a6*zi+a7*rK+agK>>(uint(hq)%64)
agU=agT+oi
ol=4261412864
axd=agT-agU&ol
*_u32(a,uint32(Ks))=uint32(axd)
agV=a6*zg+a5*og+hn*oh+ho*j5+a7*el+agS>>(uint(hq)%64)
agW=agV+oi
axe=agV-agW&ol
*_u32(a,uint32(Kd))=uint32(axe)
agX=base.I64_extend_i32_s(Kr)
agY=hn*j4+el*el+ek*j5+a5*zh+a6*rK+a7*agX+agU>>(uint(oj)%64)
agZ=agY+hp
axf=agY-agZ&ok
*_u32(a,uint32(Kn))=uint32(axf)
ag0= -67108864
ag1=agF-agG&ag0+agW>>(uint(oj)%64)
ag2=ag1+hp
axg=agH-agI&ol+int64(uint64(ag2)>>(uint(hq)%64))
*_u32(a,uint32(Kj))=uint32(axg)
axh=ag1-ag2&ok
*_u32(a,uint32(Kf))=uint32(axh)
ag3=ek*hn+rL*zk+j4*zi+a5*rK+a6*agX+agZ>>(uint(hq)%64)
ag4=ag3+oi
axi=ag3-ag4&ol
*_u32(a,uint32(Kq))=uint32(axi)
ag5=agN-agO&ag0+ag4>>(uint(oj)%64)*19
ag6=ag5+hp
axj=agP-agQ&ol+int64(uint64(ag6)>>(uint(hq)%64))
*_u32(a,uint32(Kk))=uint32(axj)
axk=ag5-ag6&ok
*_u32(a,uint32(b))=uint32(axk)
Kt=b+24
Ku=b+12
Kv= *_i32(a,uint32(Ku))
cP=1
em=base.I64_extend_i32_s(Kv<<(uint(cP)%32))
zl=base.I64_extend_i32_s(Kv)
Kw=b+16
Kx= *_i32(a,uint32(Kw))
en=base.I64_extend_i32_s(Kx)
Ky=b+8
Kz= *_i32(a,uint32(Ky))
j6=base.I64_extend_i32_s(Kz<<(uint(cP)%32))
KA=b+20
uV= *_i32(a,uint32(KA))
j7=base.I64_extend_i32_s(uV<<(uint(cP)%32))
KB=b+4
KC= *_i32(a,uint32(KB))
a8=base.I64_extend_i32_s(KC<<(uint(cP)%32))
uW= *_i32(a,uint32(Kt))
hr=base.I64_extend_i32_s(uW)
KD= *_i32(a,uint32(b))
a9=base.I64_extend_i32_s(KD<<(uint(cP)%32))
KE=b+32
KF= *_i32(a,uint32(KE))
KG=19
hs=base.I64_extend_i32_s(KF*KG)
rM=base.I64_extend_i32_s(KF)
KH=b+36
KI= *_i32(a,uint32(KH))
uX=38
ba=base.I64_extend_i32_s(KI*uX)
KJ=b+28
uY= *_i32(a,uint32(KJ))
zm=base.I64_extend_i32_s(uY<<(uint(cP)%32))
rN=base.I64_extend_i32_s(uV)
om=base.I64_extend_i32_s(Kz)
on=base.I64_extend_i32_s(uY*uX)
zn=base.I64_extend_i32_s(uY)
ag7=a8*em+om*om+a9*en+on*zn+hs*base.I64_extend_i32_s(uW<<(uint(cP)%32))+ba*j7
ht=33554432
ag8=ag7+ht
hu=26
ag9=a8*en+j6*zl+rN*a9+hs*zm+ba*hr+ag8>>(uint(hu)%64)
oo=16777216
aha=ag9+oo
op=25
ahb=em*zl+en*j6+j7*a8+hr*a9+hs*rM+ba*zm+aha>>(uint(op)%64)
ahc=ahb+ht
oq=4227858432
axl=ahb-ahc&oq
*_u32(a,uint32(Kt))=uint32(axl)
ahd=base.I64_extend_i32_s(KC)
zo=base.I64_extend_i32_s(uW*KG)
zp=base.I64_extend_i32_s(Kx<<(uint(cP)%32))
ahe=base.I64_extend_i32_s(KD)
ahf=base.I64_extend_i32_s(uV*uX)*rN+ahe*ahe+zo*zp+em*on+hs*j6+a8*ba
ahg=ahf+ht
ahh=j7*zo+a9*ahd+en*on+hs*em+ba*om+ahg>>(uint(hu)%64)
ahi=ahh+oo
ahj=a9*om+a8*ahd+zo*hr+j7*on+hs*zp+ba*em+ahi>>(uint(op)%64)
ahk=ahj+ht
axm=ahj-ahk&oq
*_u32(a,uint32(Ky))=uint32(axm)
ahl=j6*rN+en*em+a8*hr+a9*zn+ba*rM+ahc>>(uint(hu)%64)
ahm=ahl+oo
or=4261412864
axn=ahl-ahm&or
*_u32(a,uint32(KJ))=uint32(axn)
ahn=a9*zl+a8*om+hr*on+hs*j7+ba*en+ahk>>(uint(hu)%64)
aho=ahn+oo
axo=ahn-aho&or
*_u32(a,uint32(Ku))=uint32(axo)
ahp=base.I64_extend_i32_s(KI)
ahq=hr*j6+en*en+em*j7+a8*zm+a9*rM+ba*ahp+ahm>>(uint(op)%64)
ahr=ahq+ht
axp=ahq-ahr&oq
*_u32(a,uint32(KE))=uint32(axp)
ahs= -67108864
aht=ag7-ag8&ahs+aho>>(uint(op)%64)
ahu=aht+ht
axq=ag9-aha&or+int64(uint64(ahu)>>(uint(hu)%64))
*_u32(a,uint32(KA))=uint32(axq)
axr=aht-ahu&oq
*_u32(a,uint32(Kw))=uint32(axr)
ahv=em*hr+rN*zp+j6*zn+a8*rM+a9*ahp+ahr>>(uint(hu)%64)
ahw=ahv+oo
axs=ahv-ahw&or
*_u32(a,uint32(KH))=uint32(axs)
ahx=ahf-ahg&ahs+ahw>>(uint(op)%64)*19
ahy=ahx+ht
axt=ahh-ahi&or+int64(uint64(ahy)>>(uint(hu)%64))
*_u32(a,uint32(KB))=uint32(axt)
axu=ahx-ahy&oq
*_u32(a,uint32(b))=uint32(axu)
KK=b+24
KL=b+12
KM= *_i32(a,uint32(KL))
cQ=1
eo=base.I64_extend_i32_s(KM<<(uint(cQ)%32))
zq=base.I64_extend_i32_s(KM)
KN=b+16
KO= *_i32(a,uint32(KN))
ep=base.I64_extend_i32_s(KO)
KP=b+8
KQ= *_i32(a,uint32(KP))
j8=base.I64_extend_i32_s(KQ<<(uint(cQ)%32))
KR=b+20
uZ= *_i32(a,uint32(KR))
j9=base.I64_extend_i32_s(uZ<<(uint(cQ)%32))
KS=b+4
KT= *_i32(a,uint32(KS))
bb=base.I64_extend_i32_s(KT<<(uint(cQ)%32))
u0= *_i32(a,uint32(KK))
hv=base.I64_extend_i32_s(u0)
KU= *_i32(a,uint32(b))
bc=base.I64_extend_i32_s(KU<<(uint(cQ)%32))
KV=b+32
KW= *_i32(a,uint32(KV))
KX=19
hw=base.I64_extend_i32_s(KW*KX)
rO=base.I64_extend_i32_s(KW)
KY=b+36
KZ= *_i32(a,uint32(KY))
u1=38
bd=base.I64_extend_i32_s(KZ*u1)
K0=b+28
u2= *_i32(a,uint32(K0))
zr=base.I64_extend_i32_s(u2<<(uint(cQ)%32))
rP=base.I64_extend_i32_s(uZ)
os=base.I64_extend_i32_s(KQ)
ot=base.I64_extend_i32_s(u2*u1)
zs=base.I64_extend_i32_s(u2)
ahz=bb*eo+os*os+bc*ep+ot*zs+hw*base.I64_extend_i32_s(u0<<(uint(cQ)%32))+bd*j9
hx=33554432
ahA=ahz+hx
hy=26
ahB=bb*ep+j8*zq+rP*bc+hw*zr+bd*hv+ahA>>(uint(hy)%64)
ou=16777216
ahC=ahB+ou
ov=25
ahD=eo*zq+ep*j8+j9*bb+hv*bc+hw*rO+bd*zr+ahC>>(uint(ov)%64)
ahE=ahD+hx
ow=4227858432
axv=ahD-ahE&ow
*_u32(a,uint32(KK))=uint32(axv)
ahF=base.I64_extend_i32_s(KT)
zt=base.I64_extend_i32_s(u0*KX)
zu=base.I64_extend_i32_s(KO<<(uint(cQ)%32))
ahG=base.I64_extend_i32_s(KU)
ahH=base.I64_extend_i32_s(uZ*u1)*rP+ahG*ahG+zt*zu+eo*ot+hw*j8+bb*bd
ahI=ahH+hx
ahJ=j9*zt+bc*ahF+ep*ot+hw*eo+bd*os+ahI>>(uint(hy)%64)
ahK=ahJ+ou
ahL=bc*os+bb*ahF+zt*hv+j9*ot+hw*zu+bd*eo+ahK>>(uint(ov)%64)
ahM=ahL+hx
axw=ahL-ahM&ow
*_u32(a,uint32(KP))=uint32(axw)
ahN=j8*rP+ep*eo+bb*hv+bc*zs+bd*rO+ahE>>(uint(hy)%64)
ahO=ahN+ou
ox=4261412864
axx=ahN-ahO&ox
*_u32(a,uint32(K0))=uint32(axx)
ahP=bc*zq+bb*os+hv*ot+hw*j9+bd*ep+ahM>>(uint(hy)%64)
ahQ=ahP+ou
axy=ahP-ahQ&ox
*_u32(a,uint32(KL))=uint32(axy)
ahR=base.I64_extend_i32_s(KZ)
ahS=hv*j8+ep*ep+eo*j9+bb*zr+bc*rO+bd*ahR+ahO>>(uint(ov)%64)
ahT=ahS+hx
axz=ahS-ahT&ow
*_u32(a,uint32(KV))=uint32(axz)
ahU= -67108864
ahV=ahz-ahA&ahU+ahQ>>(uint(ov)%64)
ahW=ahV+hx
axA=ahB-ahC&ox+int64(uint64(ahW)>>(uint(hy)%64))
*_u32(a,uint32(KR))=uint32(axA)
axB=ahV-ahW&ow
*_u32(a,uint32(KN))=uint32(axB)
ahX=eo*hv+rP*zu+j8*zs+bb*rO+bc*ahR+ahT>>(uint(hy)%64)
ahY=ahX+ou
axC=ahX-ahY&ox
*_u32(a,uint32(KY))=uint32(axC)
ahZ=ahH-ahI&ahU+ahY>>(uint(ov)%64)*19
ah0=ahZ+hx
axD=ahJ-ahK&ox+int64(uint64(ah0)>>(uint(hy)%64))
*_u32(a,uint32(KS))=uint32(axD)
axE=ahZ-ah0&ow
*_u32(a,uint32(b))=uint32(axE)
K1=b+24
K2=b+12
K3= *_i32(a,uint32(K2))
cR=1
eq=base.I64_extend_i32_s(K3<<(uint(cR)%32))
zv=base.I64_extend_i32_s(K3)
K4=b+16
K5= *_i32(a,uint32(K4))
er=base.I64_extend_i32_s(K5)
K6=b+8
K7= *_i32(a,uint32(K6))
ka=base.I64_extend_i32_s(K7<<(uint(cR)%32))
K8=b+20
u3= *_i32(a,uint32(K8))
kb=base.I64_extend_i32_s(u3<<(uint(cR)%32))
K9=b+4
La= *_i32(a,uint32(K9))
be=base.I64_extend_i32_s(La<<(uint(cR)%32))
u4= *_i32(a,uint32(K1))
hz=base.I64_extend_i32_s(u4)
Lb= *_i32(a,uint32(b))
bf=base.I64_extend_i32_s(Lb<<(uint(cR)%32))
Lc=b+32
Ld= *_i32(a,uint32(Lc))
Le=19
hA=base.I64_extend_i32_s(Ld*Le)
rQ=base.I64_extend_i32_s(Ld)
Lf=b+36
Lg= *_i32(a,uint32(Lf))
u5=38
bg=base.I64_extend_i32_s(Lg*u5)
Lh=b+28
u6= *_i32(a,uint32(Lh))
zw=base.I64_extend_i32_s(u6<<(uint(cR)%32))
rR=base.I64_extend_i32_s(u3)
oy=base.I64_extend_i32_s(K7)
oz=base.I64_extend_i32_s(u6*u5)
zx=base.I64_extend_i32_s(u6)
ah1=be*eq+oy*oy+bf*er+oz*zx+hA*base.I64_extend_i32_s(u4<<(uint(cR)%32))+bg*kb
hB=33554432
ah2=ah1+hB
hC=26
ah3=be*er+ka*zv+rR*bf+hA*zw+bg*hz+ah2>>(uint(hC)%64)
oA=16777216
ah4=ah3+oA
oB=25
ah5=eq*zv+er*ka+kb*be+hz*bf+hA*rQ+bg*zw+ah4>>(uint(oB)%64)
ah6=ah5+hB
oC=4227858432
axF=ah5-ah6&oC
*_u32(a,uint32(K1))=uint32(axF)
ah7=base.I64_extend_i32_s(La)
zy=base.I64_extend_i32_s(u4*Le)
zz=base.I64_extend_i32_s(K5<<(uint(cR)%32))
ah8=base.I64_extend_i32_s(Lb)
ah9=base.I64_extend_i32_s(u3*u5)*rR+ah8*ah8+zy*zz+eq*oz+hA*ka+be*bg
aia=ah9+hB
aib=kb*zy+bf*ah7+er*oz+hA*eq+bg*oy+aia>>(uint(hC)%64)
aic=aib+oA
aid=bf*oy+be*ah7+zy*hz+kb*oz+hA*zz+bg*eq+aic>>(uint(oB)%64)
aie=aid+hB
axG=aid-aie&oC
*_u32(a,uint32(K6))=uint32(axG)
aif=ka*rR+er*eq+be*hz+bf*zx+bg*rQ+ah6>>(uint(hC)%64)
aig=aif+oA
oD=4261412864
axH=aif-aig&oD
*_u32(a,uint32(Lh))=uint32(axH)
aih=bf*zv+be*oy+hz*oz+hA*kb+bg*er+aie>>(uint(hC)%64)
aii=aih+oA
axI=aih-aii&oD
*_u32(a,uint32(K2))=uint32(axI)
aij=base.I64_extend_i32_s(Lg)
aik=hz*ka+er*er+eq*kb+be*zw+bf*rQ+bg*aij+aig>>(uint(oB)%64)
ail=aik+hB
axJ=aik-ail&oC
*_u32(a,uint32(Lc))=uint32(axJ)
aim= -67108864
ain=ah1-ah2&aim+aii>>(uint(oB)%64)
aio=ain+hB
axK=ah3-ah4&oD+int64(uint64(aio)>>(uint(hC)%64))
*_u32(a,uint32(K8))=uint32(axK)
axL=ain-aio&oC
*_u32(a,uint32(K4))=uint32(axL)
aip=eq*hz+rR*zz+ka*zx+be*rQ+bf*aij+ail>>(uint(hC)%64)
aiq=aip+oA
axM=aip-aiq&oD
*_u32(a,uint32(Lf))=uint32(axM)
air=ah9-aia&aim+aiq>>(uint(oB)%64)*19
ais=air+hB
axN=aib-aic&oD+int64(uint64(ais)>>(uint(hC)%64))
*_u32(a,uint32(K9))=uint32(axN)
axO=air-ais&oC
*_u32(a,uint32(b))=uint32(axO)
qA=b+48
Fn36970(m,qA,b,qA)
a=m.M
Li=b+72
Lj=b+60
Lk= *_i32(a,uint32(Lj))
cS=1
es=base.I64_extend_i32_s(Lk<<(uint(cS)%32))
zA=base.I64_extend_i32_s(Lk)
Ll=b+64
Lm= *_i32(a,uint32(Ll))
et=base.I64_extend_i32_s(Lm)
Ln=b+56
Lo= *_i32(a,uint32(Ln))
kc=base.I64_extend_i32_s(Lo<<(uint(cS)%32))
Lp=b+68
u7= *_i32(a,uint32(Lp))
kd=base.I64_extend_i32_s(u7<<(uint(cS)%32))
Lq=b+52
Lr= *_i32(a,uint32(Lq))
bh=base.I64_extend_i32_s(Lr<<(uint(cS)%32))
u8= *_i32(a,uint32(Li))
hD=base.I64_extend_i32_s(u8)
Ls= *_i32(a,uint32(qA))
bi=base.I64_extend_i32_s(Ls<<(uint(cS)%32))
Lt=b+80
Lu= *_i32(a,uint32(Lt))
Lv=19
hE=base.I64_extend_i32_s(Lu*Lv)
rS=base.I64_extend_i32_s(Lu)
Lw=b+84
Lx= *_i32(a,uint32(Lw))
u9=38
bj=base.I64_extend_i32_s(Lx*u9)
Ly=b+76
va= *_i32(a,uint32(Ly))
zB=base.I64_extend_i32_s(va<<(uint(cS)%32))
rT=base.I64_extend_i32_s(u7)
oE=base.I64_extend_i32_s(Lo)
oF=base.I64_extend_i32_s(va*u9)
zC=base.I64_extend_i32_s(va)
ait=bh*es+oE*oE+bi*et+oF*zC+hE*base.I64_extend_i32_s(u8<<(uint(cS)%32))+bj*kd
hF=33554432
aiu=ait+hF
hG=26
aiv=bh*et+kc*zA+rT*bi+hE*zB+bj*hD+aiu>>(uint(hG)%64)
oG=16777216
aiw=aiv+oG
oH=25
aix=es*zA+et*kc+kd*bh+hD*bi+hE*rS+bj*zB+aiw>>(uint(oH)%64)
aiy=aix+hF
oI=4227858432
axP=aix-aiy&oI
*_u32(a,uint32(Li))=uint32(axP)
aiz=base.I64_extend_i32_s(Lr)
zD=base.I64_extend_i32_s(u8*Lv)
zE=base.I64_extend_i32_s(Lm<<(uint(cS)%32))
aiA=base.I64_extend_i32_s(Ls)
aiB=base.I64_extend_i32_s(u7*u9)*rT+aiA*aiA+zD*zE+es*oF+hE*kc+bh*bj
aiC=aiB+hF
aiD=kd*zD+bi*aiz+et*oF+hE*es+bj*oE+aiC>>(uint(hG)%64)
aiE=aiD+oG
aiF=bi*oE+bh*aiz+zD*hD+kd*oF+hE*zE+bj*es+aiE>>(uint(oH)%64)
aiG=aiF+hF
axQ=aiF-aiG&oI
*_u32(a,uint32(Ln))=uint32(axQ)
aiH=kc*rT+et*es+bh*hD+bi*zC+bj*rS+aiy>>(uint(hG)%64)
aiI=aiH+oG
oJ=4261412864
axR=aiH-aiI&oJ
*_u32(a,uint32(Ly))=uint32(axR)
aiJ=bi*zA+bh*oE+hD*oF+hE*kd+bj*et+aiG>>(uint(hG)%64)
aiK=aiJ+oG
axS=aiJ-aiK&oJ
*_u32(a,uint32(Lj))=uint32(axS)
aiL=base.I64_extend_i32_s(Lx)
aiM=hD*kc+et*et+es*kd+bh*zB+bi*rS+bj*aiL+aiI>>(uint(oH)%64)
aiN=aiM+hF
axT=aiM-aiN&oI
*_u32(a,uint32(Lt))=uint32(axT)
aiO= -67108864
aiP=ait-aiu&aiO+aiK>>(uint(oH)%64)
aiQ=aiP+hF
axU=aiv-aiw&oJ+int64(uint64(aiQ)>>(uint(hG)%64))
*_u32(a,uint32(Lp))=uint32(axU)
axV=aiP-aiQ&oI
*_u32(a,uint32(Ll))=uint32(axV)
aiR=es*hD+rT*zE+kc*zC+bh*rS+bi*aiL+aiN>>(uint(hG)%64)
aiS=aiR+oG
axW=aiR-aiS&oJ
*_u32(a,uint32(Lw))=uint32(axW)
aiT=aiB-aiC&aiO+aiS>>(uint(oH)%64)*19
aiU=aiT+hF
axX=aiD-aiE&oJ+int64(uint64(aiU)>>(uint(hG)%64))
*_u32(a,uint32(Lq))=uint32(axX)
axY=aiT-aiU&oI
*_u32(a,uint32(qA))=uint32(axY)
Lz=b+48
LA=b+72
LB=b+60
LC= *_i32(a,uint32(LB))
cT=1
eu=base.I64_extend_i32_s(LC<<(uint(cT)%32))
zF=base.I64_extend_i32_s(LC)
LD=b+64
LE= *_i32(a,uint32(LD))
ev=base.I64_extend_i32_s(LE)
LF=b+56
LG= *_i32(a,uint32(LF))
ke=base.I64_extend_i32_s(LG<<(uint(cT)%32))
LH=b+68
vb= *_i32(a,uint32(LH))
kf=base.I64_extend_i32_s(vb<<(uint(cT)%32))
LI=b+52
LJ= *_i32(a,uint32(LI))
bk=base.I64_extend_i32_s(LJ<<(uint(cT)%32))
vc= *_i32(a,uint32(LA))
hH=base.I64_extend_i32_s(vc)
LK= *_i32(a,uint32(Lz))
bl=base.I64_extend_i32_s(LK<<(uint(cT)%32))
LL=b+80
LM= *_i32(a,uint32(LL))
LN=19
hI=base.I64_extend_i32_s(LM*LN)
rU=base.I64_extend_i32_s(LM)
LO=b+84
LP= *_i32(a,uint32(LO))
vd=38
bm=base.I64_extend_i32_s(LP*vd)
LQ=b+76
ve= *_i32(a,uint32(LQ))
zG=base.I64_extend_i32_s(ve<<(uint(cT)%32))
rV=base.I64_extend_i32_s(vb)
oK=base.I64_extend_i32_s(LG)
oL=base.I64_extend_i32_s(ve*vd)
zH=base.I64_extend_i32_s(ve)
aiV=bk*eu+oK*oK+bl*ev+oL*zH+hI*base.I64_extend_i32_s(vc<<(uint(cT)%32))+bm*kf
hJ=33554432
aiW=aiV+hJ
hK=26
aiX=bk*ev+ke*zF+rV*bl+hI*zG+bm*hH+aiW>>(uint(hK)%64)
oM=16777216
aiY=aiX+oM
oN=25
aiZ=eu*zF+ev*ke+kf*bk+hH*bl+hI*rU+bm*zG+aiY>>(uint(oN)%64)
ai0=aiZ+hJ
oO=4227858432
axZ=aiZ-ai0&oO
*_u32(a,uint32(LA))=uint32(axZ)
ai1=base.I64_extend_i32_s(LJ)
zI=base.I64_extend_i32_s(vc*LN)
zJ=base.I64_extend_i32_s(LE<<(uint(cT)%32))
ai2=base.I64_extend_i32_s(LK)
ai3=base.I64_extend_i32_s(vb*vd)*rV+ai2*ai2+zI*zJ+eu*oL+hI*ke+bk*bm
ai4=ai3+hJ
ai5=kf*zI+bl*ai1+ev*oL+hI*eu+bm*oK+ai4>>(uint(hK)%64)
ai6=ai5+oM
ai7=bl*oK+bk*ai1+zI*hH+kf*oL+hI*zJ+bm*eu+ai6>>(uint(oN)%64)
ai8=ai7+hJ
ax0=ai7-ai8&oO
*_u32(a,uint32(LF))=uint32(ax0)
ai9=ke*rV+ev*eu+bk*hH+bl*zH+bm*rU+ai0>>(uint(hK)%64)
aja=ai9+oM
oP=4261412864
ax1=ai9-aja&oP
*_u32(a,uint32(LQ))=uint32(ax1)
ajb=bl*zF+bk*oK+hH*oL+hI*kf+bm*ev+ai8>>(uint(hK)%64)
ajc=ajb+oM
ax2=ajb-ajc&oP
*_u32(a,uint32(LB))=uint32(ax2)
ajd=base.I64_extend_i32_s(LP)
aje=hH*ke+ev*ev+eu*kf+bk*zG+bl*rU+bm*ajd+aja>>(uint(oN)%64)
ajf=aje+hJ
ax3=aje-ajf&oO
*_u32(a,uint32(LL))=uint32(ax3)
ajg= -67108864
ajh=aiV-aiW&ajg+ajc>>(uint(oN)%64)
aji=ajh+hJ
ax4=aiX-aiY&oP+int64(uint64(aji)>>(uint(hK)%64))
*_u32(a,uint32(LH))=uint32(ax4)
ax5=ajh-aji&oO
*_u32(a,uint32(LD))=uint32(ax5)
ajj=eu*hH+rV*zJ+ke*zH+bk*rU+bl*ajd+ajf>>(uint(hK)%64)
ajk=ajj+oM
ax6=ajj-ajk&oP
*_u32(a,uint32(LO))=uint32(ax6)
ajl=ai3-ai4&ajg+ajk>>(uint(oN)%64)*19
ajm=ajl+hJ
ax7=ai5-ai6&oP+int64(uint64(ajm)>>(uint(hK)%64))
*_u32(a,uint32(LI))=uint32(ax7)
ax8=ajl-ajm&oO
*_u32(a,uint32(Lz))=uint32(ax8)
LR=b+48
LS=b+72
LT=b+60
LU= *_i32(a,uint32(LT))
cU=1
ew=base.I64_extend_i32_s(LU<<(uint(cU)%32))
zK=base.I64_extend_i32_s(LU)
LV=b+64
LW= *_i32(a,uint32(LV))
ex=base.I64_extend_i32_s(LW)
LX=b+56
LY= *_i32(a,uint32(LX))
kg=base.I64_extend_i32_s(LY<<(uint(cU)%32))
LZ=b+68
vf= *_i32(a,uint32(LZ))
kh=base.I64_extend_i32_s(vf<<(uint(cU)%32))
L0=b+52
L1= *_i32(a,uint32(L0))
bn=base.I64_extend_i32_s(L1<<(uint(cU)%32))
vg= *_i32(a,uint32(LS))
hL=base.I64_extend_i32_s(vg)
L2= *_i32(a,uint32(LR))
bo=base.I64_extend_i32_s(L2<<(uint(cU)%32))
L3=b+80
L4= *_i32(a,uint32(L3))
L5=19
hM=base.I64_extend_i32_s(L4*L5)
rW=base.I64_extend_i32_s(L4)
L6=b+84
L7= *_i32(a,uint32(L6))
vh=38
bp=base.I64_extend_i32_s(L7*vh)
L8=b+76
vi= *_i32(a,uint32(L8))
zL=base.I64_extend_i32_s(vi<<(uint(cU)%32))
rX=base.I64_extend_i32_s(vf)
oQ=base.I64_extend_i32_s(LY)
oR=base.I64_extend_i32_s(vi*vh)
zM=base.I64_extend_i32_s(vi)
ajn=bn*ew+oQ*oQ+bo*ex+oR*zM+hM*base.I64_extend_i32_s(vg<<(uint(cU)%32))+bp*kh
hN=33554432
ajo=ajn+hN
hO=26
ajp=bn*ex+kg*zK+rX*bo+hM*zL+bp*hL+ajo>>(uint(hO)%64)
oS=16777216
ajq=ajp+oS
oT=25
ajr=ew*zK+ex*kg+kh*bn+hL*bo+hM*rW+bp*zL+ajq>>(uint(oT)%64)
ajs=ajr+hN
oU=4227858432
ax9=ajr-ajs&oU
*_u32(a,uint32(LS))=uint32(ax9)
ajt=base.I64_extend_i32_s(L1)
zN=base.I64_extend_i32_s(vg*L5)
zO=base.I64_extend_i32_s(LW<<(uint(cU)%32))
aju=base.I64_extend_i32_s(L2)
ajv=base.I64_extend_i32_s(vf*vh)*rX+aju*aju+zN*zO+ew*oR+hM*kg+bn*bp
ajw=ajv+hN
ajx=kh*zN+bo*ajt+ex*oR+hM*ew+bp*oQ+ajw>>(uint(hO)%64)
ajy=ajx+oS
ajz=bo*oQ+bn*ajt+zN*hL+kh*oR+hM*zO+bp*ew+ajy>>(uint(oT)%64)
ajA=ajz+hN
aya=ajz-ajA&oU
*_u32(a,uint32(LX))=uint32(aya)
ajB=kg*rX+ex*ew+bn*hL+bo*zM+bp*rW+ajs>>(uint(hO)%64)
ajC=ajB+oS
oV=4261412864
ayb=ajB-ajC&oV
*_u32(a,uint32(L8))=uint32(ayb)
ajD=bo*zK+bn*oQ+hL*oR+hM*kh+bp*ex+ajA>>(uint(hO)%64)
ajE=ajD+oS
ayc=ajD-ajE&oV
*_u32(a,uint32(LT))=uint32(ayc)
ajF=base.I64_extend_i32_s(L7)
ajG=hL*kg+ex*ex+ew*kh+bn*zL+bo*rW+bp*ajF+ajC>>(uint(oT)%64)
ajH=ajG+hN
ayd=ajG-ajH&oU
*_u32(a,uint32(L3))=uint32(ayd)
ajI= -67108864
ajJ=ajn-ajo&ajI+ajE>>(uint(oT)%64)
ajK=ajJ+hN
aye=ajp-ajq&oV+int64(uint64(ajK)>>(uint(hO)%64))
*_u32(a,uint32(LZ))=uint32(aye)
ayf=ajJ-ajK&oU
*_u32(a,uint32(LV))=uint32(ayf)
ajL=ew*hL+rX*zO+kg*zM+bn*rW+bo*ajF+ajH>>(uint(hO)%64)
ajM=ajL+oS
ayg=ajL-ajM&oV
*_u32(a,uint32(L6))=uint32(ayg)
ajN=ajv-ajw&ajI+ajM>>(uint(oT)%64)*19
ajO=ajN+hN
ayh=ajx-ajy&oV+int64(uint64(ajO)>>(uint(hO)%64))
*_u32(a,uint32(L0))=uint32(ayh)
ayi=ajN-ajO&oU
*_u32(a,uint32(LR))=uint32(ayi)
L9=b+48
Ma=b+72
Mb=b+60
Mc= *_i32(a,uint32(Mb))
cV=1
ey=base.I64_extend_i32_s(Mc<<(uint(cV)%32))
zP=base.I64_extend_i32_s(Mc)
Md=b+64
Me= *_i32(a,uint32(Md))
ez=base.I64_extend_i32_s(Me)
Mf=b+56
Mg= *_i32(a,uint32(Mf))
ki=base.I64_extend_i32_s(Mg<<(uint(cV)%32))
Mh=b+68
vj= *_i32(a,uint32(Mh))
kj=base.I64_extend_i32_s(vj<<(uint(cV)%32))
Mi=b+52
Mj= *_i32(a,uint32(Mi))
bq=base.I64_extend_i32_s(Mj<<(uint(cV)%32))
vk= *_i32(a,uint32(Ma))
hP=base.I64_extend_i32_s(vk)
Mk= *_i32(a,uint32(L9))
br=base.I64_extend_i32_s(Mk<<(uint(cV)%32))
Ml=b+80
Mm= *_i32(a,uint32(Ml))
Mn=19
hQ=base.I64_extend_i32_s(Mm*Mn)
rY=base.I64_extend_i32_s(Mm)
Mo=b+84
Mp= *_i32(a,uint32(Mo))
vl=38
bs=base.I64_extend_i32_s(Mp*vl)
Mq=b+76
vm= *_i32(a,uint32(Mq))
zQ=base.I64_extend_i32_s(vm<<(uint(cV)%32))
rZ=base.I64_extend_i32_s(vj)
oW=base.I64_extend_i32_s(Mg)
oX=base.I64_extend_i32_s(vm*vl)
zR=base.I64_extend_i32_s(vm)
ajP=bq*ey+oW*oW+br*ez+oX*zR+hQ*base.I64_extend_i32_s(vk<<(uint(cV)%32))+bs*kj
hR=33554432
ajQ=ajP+hR
hS=26
ajR=bq*ez+ki*zP+rZ*br+hQ*zQ+bs*hP+ajQ>>(uint(hS)%64)
oY=16777216
ajS=ajR+oY
oZ=25
ajT=ey*zP+ez*ki+kj*bq+hP*br+hQ*rY+bs*zQ+ajS>>(uint(oZ)%64)
ajU=ajT+hR
o0=4227858432
ayj=ajT-ajU&o0
*_u32(a,uint32(Ma))=uint32(ayj)
ajV=base.I64_extend_i32_s(Mj)
zS=base.I64_extend_i32_s(vk*Mn)
zT=base.I64_extend_i32_s(Me<<(uint(cV)%32))
ajW=base.I64_extend_i32_s(Mk)
ajX=base.I64_extend_i32_s(vj*vl)*rZ+ajW*ajW+zS*zT+ey*oX+hQ*ki+bq*bs
ajY=ajX+hR
ajZ=kj*zS+br*ajV+ez*oX+hQ*ey+bs*oW+ajY>>(uint(hS)%64)
aj0=ajZ+oY
aj1=br*oW+bq*ajV+zS*hP+kj*oX+hQ*zT+bs*ey+aj0>>(uint(oZ)%64)
aj2=aj1+hR
ayk=aj1-aj2&o0
*_u32(a,uint32(Mf))=uint32(ayk)
aj3=ki*rZ+ez*ey+bq*hP+br*zR+bs*rY+ajU>>(uint(hS)%64)
aj4=aj3+oY
o1=4261412864
ayl=aj3-aj4&o1
*_u32(a,uint32(Mq))=uint32(ayl)
aj5=br*zP+bq*oW+hP*oX+hQ*kj+bs*ez+aj2>>(uint(hS)%64)
aj6=aj5+oY
aym=aj5-aj6&o1
*_u32(a,uint32(Mb))=uint32(aym)
aj7=base.I64_extend_i32_s(Mp)
aj8=hP*ki+ez*ez+ey*kj+bq*zQ+br*rY+bs*aj7+aj4>>(uint(oZ)%64)
aj9=aj8+hR
ayn=aj8-aj9&o0
*_u32(a,uint32(Ml))=uint32(ayn)
aka= -67108864
akb=ajP-ajQ&aka+aj6>>(uint(oZ)%64)
akc=akb+hR
ayo=ajR-ajS&o1+int64(uint64(akc)>>(uint(hS)%64))
*_u32(a,uint32(Mh))=uint32(ayo)
ayp=akb-akc&o0
*_u32(a,uint32(Md))=uint32(ayp)
akd=ey*hP+rZ*zT+ki*zR+bq*rY+br*aj7+aj9>>(uint(hS)%64)
ake=akd+oY
ayq=akd-ake&o1
*_u32(a,uint32(Mo))=uint32(ayq)
akf=ajX-ajY&aka+ake>>(uint(oZ)%64)*19
akg=akf+hR
ayr=ajZ-aj0&o1+int64(uint64(akg)>>(uint(hS)%64))
*_u32(a,uint32(Mi))=uint32(ayr)
ays=akf-akg&o0
*_u32(a,uint32(L9))=uint32(ays)
Mr=b+48
Ms=b+72
Mt=b+60
Mu= *_i32(a,uint32(Mt))
cW=1
eA=base.I64_extend_i32_s(Mu<<(uint(cW)%32))
zU=base.I64_extend_i32_s(Mu)
Mv=b+64
Mw= *_i32(a,uint32(Mv))
eB=base.I64_extend_i32_s(Mw)
Mx=b+56
My= *_i32(a,uint32(Mx))
kk=base.I64_extend_i32_s(My<<(uint(cW)%32))
Mz=b+68
vn= *_i32(a,uint32(Mz))
kl=base.I64_extend_i32_s(vn<<(uint(cW)%32))
MA=b+52
MB= *_i32(a,uint32(MA))
bt=base.I64_extend_i32_s(MB<<(uint(cW)%32))
vo= *_i32(a,uint32(Ms))
hT=base.I64_extend_i32_s(vo)
MC= *_i32(a,uint32(Mr))
bu=base.I64_extend_i32_s(MC<<(uint(cW)%32))
MD=b+80
ME= *_i32(a,uint32(MD))
MF=19
hU=base.I64_extend_i32_s(ME*MF)
r0=base.I64_extend_i32_s(ME)
MG=b+84
MH= *_i32(a,uint32(MG))
vp=38
bv=base.I64_extend_i32_s(MH*vp)
MI=b+76
vq= *_i32(a,uint32(MI))
zV=base.I64_extend_i32_s(vq<<(uint(cW)%32))
r1=base.I64_extend_i32_s(vn)
o2=base.I64_extend_i32_s(My)
o3=base.I64_extend_i32_s(vq*vp)
zW=base.I64_extend_i32_s(vq)
akh=bt*eA+o2*o2+bu*eB+o3*zW+hU*base.I64_extend_i32_s(vo<<(uint(cW)%32))+bv*kl
hV=33554432
aki=akh+hV
hW=26
akj=bt*eB+kk*zU+r1*bu+hU*zV+bv*hT+aki>>(uint(hW)%64)
o4=16777216
akk=akj+o4
o5=25
akl=eA*zU+eB*kk+kl*bt+hT*bu+hU*r0+bv*zV+akk>>(uint(o5)%64)
akm=akl+hV
o6=4227858432
ayt=akl-akm&o6
*_u32(a,uint32(Ms))=uint32(ayt)
akn=base.I64_extend_i32_s(MB)
zX=base.I64_extend_i32_s(vo*MF)
zY=base.I64_extend_i32_s(Mw<<(uint(cW)%32))
ako=base.I64_extend_i32_s(MC)
akp=base.I64_extend_i32_s(vn*vp)*r1+ako*ako+zX*zY+eA*o3+hU*kk+bt*bv
akq=akp+hV
akr=kl*zX+bu*akn+eB*o3+hU*eA+bv*o2+akq>>(uint(hW)%64)
aks=akr+o4
akt=bu*o2+bt*akn+zX*hT+kl*o3+hU*zY+bv*eA+aks>>(uint(o5)%64)
aku=akt+hV
ayu=akt-aku&o6
*_u32(a,uint32(Mx))=uint32(ayu)
akv=kk*r1+eB*eA+bt*hT+bu*zW+bv*r0+akm>>(uint(hW)%64)
akw=akv+o4
o7=4261412864
ayv=akv-akw&o7
*_u32(a,uint32(MI))=uint32(ayv)
akx=bu*zU+bt*o2+hT*o3+hU*kl+bv*eB+aku>>(uint(hW)%64)
aky=akx+o4
ayw=akx-aky&o7
*_u32(a,uint32(Mt))=uint32(ayw)
akz=base.I64_extend_i32_s(MH)
akA=hT*kk+eB*eB+eA*kl+bt*zV+bu*r0+bv*akz+akw>>(uint(o5)%64)
akB=akA+hV
ayx=akA-akB&o6
*_u32(a,uint32(MD))=uint32(ayx)
akC= -67108864
akD=akh-aki&akC+aky>>(uint(o5)%64)
akE=akD+hV
ayy=akj-akk&o7+int64(uint64(akE)>>(uint(hW)%64))
*_u32(a,uint32(Mz))=uint32(ayy)
ayz=akD-akE&o6
*_u32(a,uint32(Mv))=uint32(ayz)
akF=eA*hT+r1*zY+kk*zW+bt*r0+bu*akz+akB>>(uint(hW)%64)
akG=akF+o4
ayA=akF-akG&o7
*_u32(a,uint32(MG))=uint32(ayA)
akH=akp-akq&akC+akG>>(uint(o5)%64)*19
akI=akH+hV
ayB=akr-aks&o7+int64(uint64(akI)>>(uint(hW)%64))
*_u32(a,uint32(MA))=uint32(ayB)
ayC=akH-akI&o6
*_u32(a,uint32(Mr))=uint32(ayC)
MJ=b+48
MK=b+72
ML=b+60
MM= *_i32(a,uint32(ML))
cX=1
eC=base.I64_extend_i32_s(MM<<(uint(cX)%32))
zZ=base.I64_extend_i32_s(MM)
MN=b+64
MO= *_i32(a,uint32(MN))
eD=base.I64_extend_i32_s(MO)
MP=b+56
MQ= *_i32(a,uint32(MP))
km=base.I64_extend_i32_s(MQ<<(uint(cX)%32))
MR=b+68
vr= *_i32(a,uint32(MR))
kn=base.I64_extend_i32_s(vr<<(uint(cX)%32))
MS=b+52
MT= *_i32(a,uint32(MS))
bw=base.I64_extend_i32_s(MT<<(uint(cX)%32))
vs= *_i32(a,uint32(MK))
hX=base.I64_extend_i32_s(vs)
MU= *_i32(a,uint32(MJ))
bx=base.I64_extend_i32_s(MU<<(uint(cX)%32))
MV=b+80
MW= *_i32(a,uint32(MV))
MX=19
hY=base.I64_extend_i32_s(MW*MX)
r2=base.I64_extend_i32_s(MW)
MY=b+84
MZ= *_i32(a,uint32(MY))
vt=38
by=base.I64_extend_i32_s(MZ*vt)
M0=b+76
vu= *_i32(a,uint32(M0))
z0=base.I64_extend_i32_s(vu<<(uint(cX)%32))
r3=base.I64_extend_i32_s(vr)
o8=base.I64_extend_i32_s(MQ)
o9=base.I64_extend_i32_s(vu*vt)
z1=base.I64_extend_i32_s(vu)
akJ=bw*eC+o8*o8+bx*eD+o9*z1+hY*base.I64_extend_i32_s(vs<<(uint(cX)%32))+by*kn
hZ=33554432
akK=akJ+hZ
h0=26
akL=bw*eD+km*zZ+r3*bx+hY*z0+by*hX+akK>>(uint(h0)%64)
pa=16777216
akM=akL+pa
pb=25
akN=eC*zZ+eD*km+kn*bw+hX*bx+hY*r2+by*z0+akM>>(uint(pb)%64)
akO=akN+hZ
pc=4227858432
ayD=akN-akO&pc
*_u32(a,uint32(MK))=uint32(ayD)
akP=base.I64_extend_i32_s(MT)
z2=base.I64_extend_i32_s(vs*MX)
z3=base.I64_extend_i32_s(MO<<(uint(cX)%32))
akQ=base.I64_extend_i32_s(MU)
akR=base.I64_extend_i32_s(vr*vt)*r3+akQ*akQ+z2*z3+eC*o9+hY*km+bw*by
akS=akR+hZ
akT=kn*z2+bx*akP+eD*o9+hY*eC+by*o8+akS>>(uint(h0)%64)
akU=akT+pa
akV=bx*o8+bw*akP+z2*hX+kn*o9+hY*z3+by*eC+akU>>(uint(pb)%64)
akW=akV+hZ
ayE=akV-akW&pc
*_u32(a,uint32(MP))=uint32(ayE)
akX=km*r3+eD*eC+bw*hX+bx*z1+by*r2+akO>>(uint(h0)%64)
akY=akX+pa
pd=4261412864
ayF=akX-akY&pd
*_u32(a,uint32(M0))=uint32(ayF)
akZ=bx*zZ+bw*o8+hX*o9+hY*kn+by*eD+akW>>(uint(h0)%64)
ak0=akZ+pa
ayG=akZ-ak0&pd
*_u32(a,uint32(ML))=uint32(ayG)
ak1=base.I64_extend_i32_s(MZ)
ak2=hX*km+eD*eD+eC*kn+bw*z0+bx*r2+by*ak1+akY>>(uint(pb)%64)
ak3=ak2+hZ
ayH=ak2-ak3&pc
*_u32(a,uint32(MV))=uint32(ayH)
ak4= -67108864
ak5=akJ-akK&ak4+ak0>>(uint(pb)%64)
ak6=ak5+hZ
ayI=akL-akM&pd+int64(uint64(ak6)>>(uint(h0)%64))
*_u32(a,uint32(MR))=uint32(ayI)
ayJ=ak5-ak6&pc
*_u32(a,uint32(MN))=uint32(ayJ)
ak7=eC*hX+r3*z3+km*z1+bw*r2+bx*ak1+ak3>>(uint(h0)%64)
ak8=ak7+pa
ayK=ak7-ak8&pd
*_u32(a,uint32(MY))=uint32(ayK)
ak9=akR-akS&ak4+ak8>>(uint(pb)%64)*19
ala=ak9+hZ
ayL=akT-akU&pd+int64(uint64(ala)>>(uint(h0)%64))
*_u32(a,uint32(MS))=uint32(ayL)
ayM=ak9-ala&pc
*_u32(a,uint32(MJ))=uint32(ayM)
M1=b+48
M2=b+72
M3=b+60
M4= *_i32(a,uint32(M3))
cY=1
eE=base.I64_extend_i32_s(M4<<(uint(cY)%32))
z4=base.I64_extend_i32_s(M4)
M5=b+64
M6= *_i32(a,uint32(M5))
eF=base.I64_extend_i32_s(M6)
M7=b+56
M8= *_i32(a,uint32(M7))
ko=base.I64_extend_i32_s(M8<<(uint(cY)%32))
M9=b+68
vv= *_i32(a,uint32(M9))
kp=base.I64_extend_i32_s(vv<<(uint(cY)%32))
Na=b+52
Nb= *_i32(a,uint32(Na))
bz=base.I64_extend_i32_s(Nb<<(uint(cY)%32))
vw= *_i32(a,uint32(M2))
h1=base.I64_extend_i32_s(vw)
Nc= *_i32(a,uint32(M1))
bA=base.I64_extend_i32_s(Nc<<(uint(cY)%32))
Nd=b+80
Ne= *_i32(a,uint32(Nd))
Nf=19
h2=base.I64_extend_i32_s(Ne*Nf)
r4=base.I64_extend_i32_s(Ne)
Ng=b+84
Nh= *_i32(a,uint32(Ng))
vx=38
bB=base.I64_extend_i32_s(Nh*vx)
Ni=b+76
vy= *_i32(a,uint32(Ni))
z5=base.I64_extend_i32_s(vy<<(uint(cY)%32))
r5=base.I64_extend_i32_s(vv)
pe=base.I64_extend_i32_s(M8)
pf=base.I64_extend_i32_s(vy*vx)
z6=base.I64_extend_i32_s(vy)
alb=bz*eE+pe*pe+bA*eF+pf*z6+h2*base.I64_extend_i32_s(vw<<(uint(cY)%32))+bB*kp
h3=33554432
alc=alb+h3
h4=26
ald=bz*eF+ko*z4+r5*bA+h2*z5+bB*h1+alc>>(uint(h4)%64)
pg=16777216
ale=ald+pg
ph=25
alf=eE*z4+eF*ko+kp*bz+h1*bA+h2*r4+bB*z5+ale>>(uint(ph)%64)
alg=alf+h3
pi=4227858432
ayN=alf-alg&pi
*_u32(a,uint32(M2))=uint32(ayN)
alh=base.I64_extend_i32_s(Nb)
z7=base.I64_extend_i32_s(vw*Nf)
z8=base.I64_extend_i32_s(M6<<(uint(cY)%32))
ali=base.I64_extend_i32_s(Nc)
alj=base.I64_extend_i32_s(vv*vx)*r5+ali*ali+z7*z8+eE*pf+h2*ko+bz*bB
alk=alj+h3
all=kp*z7+bA*alh+eF*pf+h2*eE+bB*pe+alk>>(uint(h4)%64)
alm=all+pg
aln=bA*pe+bz*alh+z7*h1+kp*pf+h2*z8+bB*eE+alm>>(uint(ph)%64)
alo=aln+h3
ayO=aln-alo&pi
*_u32(a,uint32(M7))=uint32(ayO)
alp=ko*r5+eF*eE+bz*h1+bA*z6+bB*r4+alg>>(uint(h4)%64)
alq=alp+pg
pj=4261412864
ayP=alp-alq&pj
*_u32(a,uint32(Ni))=uint32(ayP)
alr=bA*z4+bz*pe+h1*pf+h2*kp+bB*eF+alo>>(uint(h4)%64)
als=alr+pg
ayQ=alr-als&pj
*_u32(a,uint32(M3))=uint32(ayQ)
alt=base.I64_extend_i32_s(Nh)
alu=h1*ko+eF*eF+eE*kp+bz*z5+bA*r4+bB*alt+alq>>(uint(ph)%64)
alv=alu+h3
ayR=alu-alv&pi
*_u32(a,uint32(Nd))=uint32(ayR)
alw= -67108864
alx=alb-alc&alw+als>>(uint(ph)%64)
aly=alx+h3
ayS=ald-ale&pj+int64(uint64(aly)>>(uint(h4)%64))
*_u32(a,uint32(M9))=uint32(ayS)
ayT=alx-aly&pi
*_u32(a,uint32(M5))=uint32(ayT)
alz=eE*h1+r5*z8+ko*z6+bz*r4+bA*alt+alv>>(uint(h4)%64)
alA=alz+pg
ayU=alz-alA&pj
*_u32(a,uint32(Ng))=uint32(ayU)
alB=alj-alk&alw+alA>>(uint(ph)%64)*19
alC=alB+h3
ayV=all-alm&pj+int64(uint64(alC)>>(uint(h4)%64))
*_u32(a,uint32(Na))=uint32(ayV)
ayW=alB-alC&pi
*_u32(a,uint32(M1))=uint32(ayW)
Nj=b+48
Nk=b+72
Nl=b+60
Nm= *_i32(a,uint32(Nl))
cZ=1
eG=base.I64_extend_i32_s(Nm<<(uint(cZ)%32))
z9=base.I64_extend_i32_s(Nm)
Nn=b+64
No= *_i32(a,uint32(Nn))
eH=base.I64_extend_i32_s(No)
Np=b+56
Nq= *_i32(a,uint32(Np))
kq=base.I64_extend_i32_s(Nq<<(uint(cZ)%32))
Nr=b+68
vz= *_i32(a,uint32(Nr))
kr=base.I64_extend_i32_s(vz<<(uint(cZ)%32))
Ns=b+52
Nt= *_i32(a,uint32(Ns))
bC=base.I64_extend_i32_s(Nt<<(uint(cZ)%32))
vA= *_i32(a,uint32(Nk))
h5=base.I64_extend_i32_s(vA)
Nu= *_i32(a,uint32(Nj))
bD=base.I64_extend_i32_s(Nu<<(uint(cZ)%32))
Nv=b+80
Nw= *_i32(a,uint32(Nv))
Nx=19
h6=base.I64_extend_i32_s(Nw*Nx)
r6=base.I64_extend_i32_s(Nw)
Ny=b+84
Nz= *_i32(a,uint32(Ny))
vB=38
bE=base.I64_extend_i32_s(Nz*vB)
NA=b+76
vC= *_i32(a,uint32(NA))
Aa=base.I64_extend_i32_s(vC<<(uint(cZ)%32))
r7=base.I64_extend_i32_s(vz)
pk=base.I64_extend_i32_s(Nq)
pl=base.I64_extend_i32_s(vC*vB)
Ab=base.I64_extend_i32_s(vC)
alD=bC*eG+pk*pk+bD*eH+pl*Ab+h6*base.I64_extend_i32_s(vA<<(uint(cZ)%32))+bE*kr
h7=33554432
alE=alD+h7
h8=26
alF=bC*eH+kq*z9+r7*bD+h6*Aa+bE*h5+alE>>(uint(h8)%64)
pm=16777216
alG=alF+pm
pn=25
alH=eG*z9+eH*kq+kr*bC+h5*bD+h6*r6+bE*Aa+alG>>(uint(pn)%64)
alI=alH+h7
po=4227858432
ayX=alH-alI&po
*_u32(a,uint32(Nk))=uint32(ayX)
alJ=base.I64_extend_i32_s(Nt)
Ac=base.I64_extend_i32_s(vA*Nx)
Ad=base.I64_extend_i32_s(No<<(uint(cZ)%32))
alK=base.I64_extend_i32_s(Nu)
alL=base.I64_extend_i32_s(vz*vB)*r7+alK*alK+Ac*Ad+eG*pl+h6*kq+bC*bE
alM=alL+h7
alN=kr*Ac+bD*alJ+eH*pl+h6*eG+bE*pk+alM>>(uint(h8)%64)
alO=alN+pm
alP=bD*pk+bC*alJ+Ac*h5+kr*pl+h6*Ad+bE*eG+alO>>(uint(pn)%64)
alQ=alP+h7
ayY=alP-alQ&po
*_u32(a,uint32(Np))=uint32(ayY)
alR=kq*r7+eH*eG+bC*h5+bD*Ab+bE*r6+alI>>(uint(h8)%64)
alS=alR+pm
pp=4261412864
ayZ=alR-alS&pp
*_u32(a,uint32(NA))=uint32(ayZ)
alT=bD*z9+bC*pk+h5*pl+h6*kr+bE*eH+alQ>>(uint(h8)%64)
alU=alT+pm
ay0=alT-alU&pp
*_u32(a,uint32(Nl))=uint32(ay0)
alV=base.I64_extend_i32_s(Nz)
alW=h5*kq+eH*eH+eG*kr+bC*Aa+bD*r6+bE*alV+alS>>(uint(pn)%64)
alX=alW+h7
ay1=alW-alX&po
*_u32(a,uint32(Nv))=uint32(ay1)
alY= -67108864
alZ=alD-alE&alY+alU>>(uint(pn)%64)
al0=alZ+h7
ay2=alF-alG&pp+int64(uint64(al0)>>(uint(h8)%64))
*_u32(a,uint32(Nr))=uint32(ay2)
ay3=alZ-al0&po
*_u32(a,uint32(Nn))=uint32(ay3)
al1=eG*h5+r7*Ad+kq*Ab+bC*r6+bD*alV+alX>>(uint(h8)%64)
al2=al1+pm
ay4=al1-al2&pp
*_u32(a,uint32(Ny))=uint32(ay4)
al3=alL-alM&alY+al2>>(uint(pn)%64)*19
al4=al3+h7
ay5=alN-alO&pp+int64(uint64(al4)>>(uint(h8)%64))
*_u32(a,uint32(Ns))=uint32(ay5)
ay6=al3-al4&po
*_u32(a,uint32(Nj))=uint32(ay6)
NB=b+48
NC=b+72
ND=b+60
NE= *_i32(a,uint32(ND))
c0=1
eI=base.I64_extend_i32_s(NE<<(uint(c0)%32))
Ae=base.I64_extend_i32_s(NE)
NF=b+64
NG= *_i32(a,uint32(NF))
eJ=base.I64_extend_i32_s(NG)
NH=b+56
NI= *_i32(a,uint32(NH))
ks=base.I64_extend_i32_s(NI<<(uint(c0)%32))
NJ=b+68
vD= *_i32(a,uint32(NJ))
kt=base.I64_extend_i32_s(vD<<(uint(c0)%32))
NK=b+52
NL= *_i32(a,uint32(NK))
bF=base.I64_extend_i32_s(NL<<(uint(c0)%32))
vE= *_i32(a,uint32(NC))
h9=base.I64_extend_i32_s(vE)
NM= *_i32(a,uint32(NB))
bG=base.I64_extend_i32_s(NM<<(uint(c0)%32))
NN=b+80
NO= *_i32(a,uint32(NN))
NP=19
ia=base.I64_extend_i32_s(NO*NP)
r8=base.I64_extend_i32_s(NO)
NQ=b+84
NR= *_i32(a,uint32(NQ))
vF=38
bH=base.I64_extend_i32_s(NR*vF)
NS=b+76
vG= *_i32(a,uint32(NS))
Af=base.I64_extend_i32_s(vG<<(uint(c0)%32))
r9=base.I64_extend_i32_s(vD)
pq=base.I64_extend_i32_s(NI)
pr=base.I64_extend_i32_s(vG*vF)
Ag=base.I64_extend_i32_s(vG)
al5=bF*eI+pq*pq+bG*eJ+pr*Ag+ia*base.I64_extend_i32_s(vE<<(uint(c0)%32))+bH*kt
ib=33554432
al6=al5+ib
ic=26
al7=bF*eJ+ks*Ae+r9*bG+ia*Af+bH*h9+al6>>(uint(ic)%64)
ps=16777216
al8=al7+ps
pt=25
al9=eI*Ae+eJ*ks+kt*bF+h9*bG+ia*r8+bH*Af+al8>>(uint(pt)%64)
ama=al9+ib
pu=4227858432
ay7=al9-ama&pu
*_u32(a,uint32(NC))=uint32(ay7)
amb=base.I64_extend_i32_s(NL)
Ah=base.I64_extend_i32_s(vE*NP)
Ai=base.I64_extend_i32_s(NG<<(uint(c0)%32))
amc=base.I64_extend_i32_s(NM)
amd=base.I64_extend_i32_s(vD*vF)*r9+amc*amc+Ah*Ai+eI*pr+ia*ks+bF*bH
ame=amd+ib
amf=kt*Ah+bG*amb+eJ*pr+ia*eI+bH*pq+ame>>(uint(ic)%64)
amg=amf+ps
amh=bG*pq+bF*amb+Ah*h9+kt*pr+ia*Ai+bH*eI+amg>>(uint(pt)%64)
ami=amh+ib
ay8=amh-ami&pu
*_u32(a,uint32(NH))=uint32(ay8)
amj=ks*r9+eJ*eI+bF*h9+bG*Ag+bH*r8+ama>>(uint(ic)%64)
amk=amj+ps
pv=4261412864
ay9=amj-amk&pv
*_u32(a,uint32(NS))=uint32(ay9)
aml=bG*Ae+bF*pq+h9*pr+ia*kt+bH*eJ+ami>>(uint(ic)%64)
amm=aml+ps
aza=aml-amm&pv
*_u32(a,uint32(ND))=uint32(aza)
amn=base.I64_extend_i32_s(NR)
amo=h9*ks+eJ*eJ+eI*kt+bF*Af+bG*r8+bH*amn+amk>>(uint(pt)%64)
amp=amo+ib
azb=amo-amp&pu
*_u32(a,uint32(NN))=uint32(azb)
amq= -67108864
amr=al5-al6&amq+amm>>(uint(pt)%64)
ams=amr+ib
azc=al7-al8&pv+int64(uint64(ams)>>(uint(ic)%64))
*_u32(a,uint32(NJ))=uint32(azc)
azd=amr-ams&pu
*_u32(a,uint32(NF))=uint32(azd)
amt=eI*h9+r9*Ai+ks*Ag+bF*r8+bG*amn+amp>>(uint(ic)%64)
amu=amt+ps
aze=amt-amu&pv
*_u32(a,uint32(NQ))=uint32(aze)
amv=amd-ame&amq+amu>>(uint(pt)%64)*19
amw=amv+ib
azf=amf-amg&pv+int64(uint64(amw)>>(uint(ic)%64))
*_u32(a,uint32(NK))=uint32(azf)
azg=amv-amw&pu
*_u32(a,uint32(NB))=uint32(azg)
NT=b+48
NU=b+72
NV=b+60
NW= *_i32(a,uint32(NV))
c1=1
eK=base.I64_extend_i32_s(NW<<(uint(c1)%32))
Aj=base.I64_extend_i32_s(NW)
NX=b+64
NY= *_i32(a,uint32(NX))
eL=base.I64_extend_i32_s(NY)
NZ=b+56
N0= *_i32(a,uint32(NZ))
ku=base.I64_extend_i32_s(N0<<(uint(c1)%32))
N1=b+68
vH= *_i32(a,uint32(N1))
kv=base.I64_extend_i32_s(vH<<(uint(c1)%32))
N2=b+52
N3= *_i32(a,uint32(N2))
bI=base.I64_extend_i32_s(N3<<(uint(c1)%32))
vI= *_i32(a,uint32(NU))
id=base.I64_extend_i32_s(vI)
N4= *_i32(a,uint32(NT))
bJ=base.I64_extend_i32_s(N4<<(uint(c1)%32))
N5=b+80
N6= *_i32(a,uint32(N5))
N7=19
ie=base.I64_extend_i32_s(N6*N7)
sa=base.I64_extend_i32_s(N6)
N8=b+84
N9= *_i32(a,uint32(N8))
vJ=38
bK=base.I64_extend_i32_s(N9*vJ)
Oa=b+76
vK= *_i32(a,uint32(Oa))
Ak=base.I64_extend_i32_s(vK<<(uint(c1)%32))
sb=base.I64_extend_i32_s(vH)
pw=base.I64_extend_i32_s(N0)
px=base.I64_extend_i32_s(vK*vJ)
Al=base.I64_extend_i32_s(vK)
amx=bI*eK+pw*pw+bJ*eL+px*Al+ie*base.I64_extend_i32_s(vI<<(uint(c1)%32))+bK*kv
ig=33554432
amy=amx+ig
ih=26
amz=bI*eL+ku*Aj+sb*bJ+ie*Ak+bK*id+amy>>(uint(ih)%64)
py=16777216
amA=amz+py
pz=25
amB=eK*Aj+eL*ku+kv*bI+id*bJ+ie*sa+bK*Ak+amA>>(uint(pz)%64)
amC=amB+ig
pA=4227858432
azh=amB-amC&pA
*_u32(a,uint32(NU))=uint32(azh)
amD=base.I64_extend_i32_s(N3)
Am=base.I64_extend_i32_s(vI*N7)
An=base.I64_extend_i32_s(NY<<(uint(c1)%32))
amE=base.I64_extend_i32_s(N4)
amF=base.I64_extend_i32_s(vH*vJ)*sb+amE*amE+Am*An+eK*px+ie*ku+bI*bK
amG=amF+ig
amH=kv*Am+bJ*amD+eL*px+ie*eK+bK*pw+amG>>(uint(ih)%64)
amI=amH+py
amJ=bJ*pw+bI*amD+Am*id+kv*px+ie*An+bK*eK+amI>>(uint(pz)%64)
amK=amJ+ig
azi=amJ-amK&pA
*_u32(a,uint32(NZ))=uint32(azi)
amL=ku*sb+eL*eK+bI*id+bJ*Al+bK*sa+amC>>(uint(ih)%64)
amM=amL+py
pB=4261412864
azj=amL-amM&pB
*_u32(a,uint32(Oa))=uint32(azj)
amN=bJ*Aj+bI*pw+id*px+ie*kv+bK*eL+amK>>(uint(ih)%64)
amO=amN+py
azk=amN-amO&pB
*_u32(a,uint32(NV))=uint32(azk)
amP=base.I64_extend_i32_s(N9)
amQ=id*ku+eL*eL+eK*kv+bI*Ak+bJ*sa+bK*amP+amM>>(uint(pz)%64)
amR=amQ+ig
azl=amQ-amR&pA
*_u32(a,uint32(N5))=uint32(azl)
amS= -67108864
amT=amx-amy&amS+amO>>(uint(pz)%64)
amU=amT+ig
azm=amz-amA&pB+int64(uint64(amU)>>(uint(ih)%64))
*_u32(a,uint32(N1))=uint32(azm)
azn=amT-amU&pA
*_u32(a,uint32(NX))=uint32(azn)
amV=eK*id+sb*An+ku*Al+bI*sa+bJ*amP+amR>>(uint(ih)%64)
amW=amV+py
azo=amV-amW&pB
*_u32(a,uint32(N8))=uint32(azo)
amX=amF-amG&amS+amW>>(uint(pz)%64)*19
amY=amX+ig
azp=amH-amI&pB+int64(uint64(amY)>>(uint(ih)%64))
*_u32(a,uint32(N2))=uint32(azp)
azq=amX-amY&pA
*_u32(a,uint32(NT))=uint32(azq)
vL=b+96
Ob=b+48
Fn36970(m,vL,Ob,vL)
a=m.M
Oc= *_i32(a,uint32(b+108))
c2=1
eM=base.I64_extend_i32_s(Oc<<(uint(c2)%32))
Ao=base.I64_extend_i32_s(Oc)
Od= *_i32(a,uint32(b+112))
eN=base.I64_extend_i32_s(Od)
Oe= *_i32(a,uint32(b+104))
kw=base.I64_extend_i32_s(Oe<<(uint(c2)%32))
vM= *_i32(a,uint32(b+116))
kx=base.I64_extend_i32_s(vM<<(uint(c2)%32))
Of= *_i32(a,uint32(b+100))
bL=base.I64_extend_i32_s(Of<<(uint(c2)%32))
vN= *_i32(a,uint32(b+120))
ii=base.I64_extend_i32_s(vN)
Og= *_i32(a,uint32(vL))
bM=base.I64_extend_i32_s(Og<<(uint(c2)%32))
Oh= *_i32(a,uint32(b+128))
Oi=19
ij=base.I64_extend_i32_s(Oh*Oi)
sc=base.I64_extend_i32_s(Oh)
Oj= *_i32(a,uint32(b+132))
vO=38
bN=base.I64_extend_i32_s(Oj*vO)
vP= *_i32(a,uint32(b+124))
Ap=base.I64_extend_i32_s(vP<<(uint(c2)%32))
sd=base.I64_extend_i32_s(vM)
pC=base.I64_extend_i32_s(Oe)
pD=base.I64_extend_i32_s(vP*vO)
Aq=base.I64_extend_i32_s(vP)
amZ=bL*eM+pC*pC+bM*eN+pD*Aq+ij*base.I64_extend_i32_s(vN<<(uint(c2)%32))+bN*kx
ik=33554432
am0=amZ+ik
il=26
am1=bL*eN+kw*Ao+sd*bM+ij*Ap+bN*ii+am0>>(uint(il)%64)
pE=16777216
am2=am1+pE
pF=25
am3=eM*Ao+eN*kw+kx*bL+ii*bM+ij*sc+bN*Ap+am2>>(uint(pF)%64)
am4=am3+ik
pG=4227858432
azr=am3-am4&pG
*_u32(a,uint32(b+72))=uint32(azr)
am5=base.I64_extend_i32_s(Of)
Ar=base.I64_extend_i32_s(vN*Oi)
As=base.I64_extend_i32_s(Od<<(uint(c2)%32))
am6=base.I64_extend_i32_s(Og)
am7=base.I64_extend_i32_s(vM*vO)*sd+am6*am6+Ar*As+eM*pD+ij*kw+bL*bN
am8=am7+ik
am9=kx*Ar+bM*am5+eN*pD+ij*eM+bN*pC+am8>>(uint(il)%64)
ana=am9+pE
anb=bM*pC+bL*am5+Ar*ii+kx*pD+ij*As+bN*eM+ana>>(uint(pF)%64)
anc=anb+ik
azs=anb-anc&pG
*_u32(a,uint32(b+56))=uint32(azs)
and=kw*sd+eN*eM+bL*ii+bM*Aq+bN*sc+am4>>(uint(il)%64)
ane=and+pE
pH=4261412864
azt=and-ane&pH
*_u32(a,uint32(b+76))=uint32(azt)
anf=bM*Ao+bL*pC+ii*pD+ij*kx+bN*eN+anc>>(uint(il)%64)
ang=anf+pE
azu=anf-ang&pH
*_u32(a,uint32(b+60))=uint32(azu)
anh=base.I64_extend_i32_s(Oj)
ani=ii*kw+eN*eN+eM*kx+bL*Ap+bM*sc+bN*anh+ane>>(uint(pF)%64)
anj=ani+ik
azv=ani-anj&pG
*_u32(a,uint32(b+80))=uint32(azv)
ank= -67108864
anl=amZ-am0&ank+ang>>(uint(pF)%64)
anm=anl+ik
azw=am1-am2&pH+int64(uint64(anm)>>(uint(il)%64))
*_u32(a,uint32(b+68))=uint32(azw)
azx=anl-anm&pG
*_u32(a,uint32(b+64))=uint32(azx)
ann=eM*ii+sd*As+kw*Aq+bL*sc+bM*anh+anj>>(uint(il)%64)
ano=ann+pE
azy=ann-ano&pH
*_u32(a,uint32(b+84))=uint32(azy)
anp=am7-am8&ank+ano>>(uint(pF)%64)*19
anq=anp+ik
azz=am9-ana&pH+int64(uint64(anq)>>(uint(il)%64))
*_u32(a,uint32(b+52))=uint32(azz)
azA=anp-anq&pG
*_u32(a,uint32(Ob))=uint32(azA)
Ok=49
for{Ol=b+48
Om=b+72
On=b+60
Oo= *_i32(a,uint32(On))
c3=1
eO=base.I64_extend_i32_s(Oo<<(uint(c3)%32))
At=base.I64_extend_i32_s(Oo)
Op=b+64
Oq= *_i32(a,uint32(Op))
eP=base.I64_extend_i32_s(Oq)
Or=b+56
Os= *_i32(a,uint32(Or))
ky=base.I64_extend_i32_s(Os<<(uint(c3)%32))
Ot=b+68
vQ= *_i32(a,uint32(Ot))
kz=base.I64_extend_i32_s(vQ<<(uint(c3)%32))
Ou=b+52
Ov= *_i32(a,uint32(Ou))
bO=base.I64_extend_i32_s(Ov<<(uint(c3)%32))
vR= *_i32(a,uint32(Om))
im=base.I64_extend_i32_s(vR)
Ow= *_i32(a,uint32(Ol))
bP=base.I64_extend_i32_s(Ow<<(uint(c3)%32))
Ox=b+80
Oy= *_i32(a,uint32(Ox))
Oz=19
in=base.I64_extend_i32_s(Oy*Oz)
se=base.I64_extend_i32_s(Oy)
OA=b+84
OB= *_i32(a,uint32(OA))
vS=38
bQ=base.I64_extend_i32_s(OB*vS)
OC=b+76
vT= *_i32(a,uint32(OC))
Au=base.I64_extend_i32_s(vT<<(uint(c3)%32))
sf=base.I64_extend_i32_s(vQ)
pI=base.I64_extend_i32_s(Os)
pJ=base.I64_extend_i32_s(vT*vS)
Av=base.I64_extend_i32_s(vT)
anr=bO*eO+pI*pI+bP*eP+pJ*Av+in*base.I64_extend_i32_s(vR<<(uint(c3)%32))+bQ*kz
io=33554432
ans=anr+io
ip=26
ant=bO*eP+ky*At+sf*bP+in*Au+bQ*im+ans>>(uint(ip)%64)
pK=16777216
anu=ant+pK
pL=25
anv=eO*At+eP*ky+kz*bO+im*bP+in*se+bQ*Au+anu>>(uint(pL)%64)
anw=anv+io
pM=4227858432
azB=anv-anw&pM
*_u32(a,uint32(Om))=uint32(azB)
anx=base.I64_extend_i32_s(Ov)
Aw=base.I64_extend_i32_s(vR*Oz)
Ax=base.I64_extend_i32_s(Oq<<(uint(c3)%32))
anz=base.I64_extend_i32_s(Ow)
anA=base.I64_extend_i32_s(vQ*vS)*sf+anz*anz+Aw*Ax+eO*pJ+in*ky+bO*bQ
anB=anA+io
anC=kz*Aw+bP*anx+eP*pJ+in*eO+bQ*pI+anB>>(uint(ip)%64)
anD=anC+pK
anE=bP*pI+bO*anx+Aw*im+kz*pJ+in*Ax+bQ*eO+anD>>(uint(pL)%64)
anF=anE+io
azC=anE-anF&pM
*_u32(a,uint32(Or))=uint32(azC)
anG=ky*sf+eP*eO+bO*im+bP*Av+bQ*se+anw>>(uint(ip)%64)
anH=anG+pK
pN=4261412864
azD=anG-anH&pN
*_u32(a,uint32(OC))=uint32(azD)
anI=bP*At+bO*pI+im*pJ+in*kz+bQ*eP+anF>>(uint(ip)%64)
anJ=anI+pK
azE=anI-anJ&pN
*_u32(a,uint32(On))=uint32(azE)
anK=base.I64_extend_i32_s(OB)
anL=im*ky+eP*eP+eO*kz+bO*Au+bP*se+bQ*anK+anH>>(uint(pL)%64)
anM=anL+io
azF=anL-anM&pM
*_u32(a,uint32(Ox))=uint32(azF)
anN= -67108864
anO=anr-ans&anN+anJ>>(uint(pL)%64)
anP=anO+io
azG=ant-anu&pN+int64(uint64(anP)>>(uint(ip)%64))
*_u32(a,uint32(Ot))=uint32(azG)
azH=anO-anP&pM
*_u32(a,uint32(Op))=uint32(azH)
anQ=eO*im+sf*Ax+ky*Av+bO*se+bP*anK+anM>>(uint(ip)%64)
anR=anQ+pK
azI=anQ-anR&pN
*_u32(a,uint32(OA))=uint32(azI)
anS=anA-anB&anN+anR>>(uint(pL)%64)*19
anT=anS+io
azJ=anC-anD&pN+int64(uint64(anT)>>(uint(ip)%64))
*_u32(a,uint32(Ou))=uint32(azJ)
azK=anS-anT&pM
*_u32(a,uint32(Ol))=uint32(azK)
OD=Ok-1
if OD!=0{Ok=OD
continue
}
break
break
}
vU=b+48
Fn36970(m,vU,vU,b+96)
a=m.M
OE= *_i32(a,uint32(b+60))
c4=1
eQ=base.I64_extend_i32_s(OE<<(uint(c4)%32))
Ay=base.I64_extend_i32_s(OE)
OF= *_i32(a,uint32(b+64))
eR=base.I64_extend_i32_s(OF)
OG= *_i32(a,uint32(b+56))
kA=base.I64_extend_i32_s(OG<<(uint(c4)%32))
vV= *_i32(a,uint32(b+68))
kB=base.I64_extend_i32_s(vV<<(uint(c4)%32))
OH= *_i32(a,uint32(b+52))
bR=base.I64_extend_i32_s(OH<<(uint(c4)%32))
vW= *_i32(a,uint32(b+72))
iq=base.I64_extend_i32_s(vW)
OI= *_i32(a,uint32(vU))
bS=base.I64_extend_i32_s(OI<<(uint(c4)%32))
OJ= *_i32(a,uint32(b+80))
OK=19
ir=base.I64_extend_i32_s(OJ*OK)
sg=base.I64_extend_i32_s(OJ)
OL= *_i32(a,uint32(b+84))
vX=38
bT=base.I64_extend_i32_s(OL*vX)
vY= *_i32(a,uint32(b+76))
Az=base.I64_extend_i32_s(vY<<(uint(c4)%32))
sh=base.I64_extend_i32_s(vV)
pO=base.I64_extend_i32_s(OG)
pP=base.I64_extend_i32_s(vY*vX)
AA=base.I64_extend_i32_s(vY)
anU=bR*eQ+pO*pO+bS*eR+pP*AA+ir*base.I64_extend_i32_s(vW<<(uint(c4)%32))+bT*kB
is=33554432
anV=anU+is
it=26
anW=bR*eR+kA*Ay+sh*bS+ir*Az+bT*iq+anV>>(uint(it)%64)
pQ=16777216
anX=anW+pQ
pR=25
anY=eQ*Ay+eR*kA+kB*bR+iq*bS+ir*sg+bT*Az+anX>>(uint(pR)%64)
anZ=anY+is
pS=4227858432
azL=anY-anZ&pS
*_u32(a,uint32(b+24))=uint32(azL)
an0=base.I64_extend_i32_s(OH)
AB=base.I64_extend_i32_s(vW*OK)
AC=base.I64_extend_i32_s(OF<<(uint(c4)%32))
an1=base.I64_extend_i32_s(OI)
an2=base.I64_extend_i32_s(vV*vX)*sh+an1*an1+AB*AC+eQ*pP+ir*kA+bR*bT
an3=an2+is
an4=kB*AB+bS*an0+eR*pP+ir*eQ+bT*pO+an3>>(uint(it)%64)
an5=an4+pQ
an6=bS*pO+bR*an0+AB*iq+kB*pP+ir*AC+bT*eQ+an5>>(uint(pR)%64)
an7=an6+is
azM=an6-an7&pS
*_u32(a,uint32(b+8))=uint32(azM)
an8=kA*sh+eR*eQ+bR*iq+bS*AA+bT*sg+anZ>>(uint(it)%64)
an9=an8+pQ
pT=4261412864
azN=an8-an9&pT
*_u32(a,uint32(b+28))=uint32(azN)
aoa=bS*Ay+bR*pO+iq*pP+ir*kB+bT*eR+an7>>(uint(it)%64)
aob=aoa+pQ
azO=aoa-aob&pT
*_u32(a,uint32(b+12))=uint32(azO)
aoc=base.I64_extend_i32_s(OL)
aod=iq*kA+eR*eR+eQ*kB+bR*Az+bS*sg+bT*aoc+an9>>(uint(pR)%64)
aoe=aod+is
azP=aod-aoe&pS
*_u32(a,uint32(b+32))=uint32(azP)
aof= -67108864
aog=anU-anV&aof+aob>>(uint(pR)%64)
aoh=aog+is
azQ=anW-anX&pT+int64(uint64(aoh)>>(uint(it)%64))
*_u32(a,uint32(b+20))=uint32(azQ)
azR=aog-aoh&pS
*_u32(a,uint32(b+16))=uint32(azR)
aoi=eQ*iq+sh*AC+kA*AA+bR*sg+bS*aoc+aoe>>(uint(it)%64)
aoj=aoi+pQ
azS=aoi-aoj&pT
*_u32(a,uint32(b+36))=uint32(azS)
aok=an2-an3&aof+aoj>>(uint(pR)%64)*19
aol=aok+is
azT=an4-an5&pT+int64(uint64(aol)>>(uint(it)%64))
*_u32(a,uint32(b+4))=uint32(azT)
azU=aok-aol&pS
*_u32(a,uint32(b))=uint32(azU)
OM=99
for{ON=b+24
OO=b+12
OP= *_i32(a,uint32(OO))
c5=1
eS=base.I64_extend_i32_s(OP<<(uint(c5)%32))
AD=base.I64_extend_i32_s(OP)
OQ=b+16
OR= *_i32(a,uint32(OQ))
eT=base.I64_extend_i32_s(OR)
OS=b+8
OT= *_i32(a,uint32(OS))
kC=base.I64_extend_i32_s(OT<<(uint(c5)%32))
OU=b+20
vZ= *_i32(a,uint32(OU))
kD=base.I64_extend_i32_s(vZ<<(uint(c5)%32))
OV=b+4
OW= *_i32(a,uint32(OV))
bU=base.I64_extend_i32_s(OW<<(uint(c5)%32))
v0= *_i32(a,uint32(ON))
iu=base.I64_extend_i32_s(v0)
OX= *_i32(a,uint32(b))
bV=base.I64_extend_i32_s(OX<<(uint(c5)%32))
OY=b+32
OZ= *_i32(a,uint32(OY))
O0=19
iv=base.I64_extend_i32_s(OZ*O0)
si=base.I64_extend_i32_s(OZ)
O1=b+36
O2= *_i32(a,uint32(O1))
v1=38
bW=base.I64_extend_i32_s(O2*v1)
O3=b+28
v2= *_i32(a,uint32(O3))
AE=base.I64_extend_i32_s(v2<<(uint(c5)%32))
sj=base.I64_extend_i32_s(vZ)
pU=base.I64_extend_i32_s(OT)
pV=base.I64_extend_i32_s(v2*v1)
AF=base.I64_extend_i32_s(v2)
aom=bU*eS+pU*pU+bV*eT+pV*AF+iv*base.I64_extend_i32_s(v0<<(uint(c5)%32))+bW*kD
iw=33554432
aon=aom+iw
ix=26
aoo=bU*eT+kC*AD+sj*bV+iv*AE+bW*iu+aon>>(uint(ix)%64)
pW=16777216
aop=aoo+pW
pX=25
aoq=eS*AD+eT*kC+kD*bU+iu*bV+iv*si+bW*AE+aop>>(uint(pX)%64)
aor=aoq+iw
pY=4227858432
azV=aoq-aor&pY
*_u32(a,uint32(ON))=uint32(azV)
aos=base.I64_extend_i32_s(OW)
AG=base.I64_extend_i32_s(v0*O0)
AH=base.I64_extend_i32_s(OR<<(uint(c5)%32))
aot=base.I64_extend_i32_s(OX)
aou=base.I64_extend_i32_s(vZ*v1)*sj+aot*aot+AG*AH+eS*pV+iv*kC+bU*bW
aov=aou+iw
aow=kD*AG+bV*aos+eT*pV+iv*eS+bW*pU+aov>>(uint(ix)%64)
aox=aow+pW
aoy=bV*pU+bU*aos+AG*iu+kD*pV+iv*AH+bW*eS+aox>>(uint(pX)%64)
aoz=aoy+iw
azW=aoy-aoz&pY
*_u32(a,uint32(OS))=uint32(azW)
aoA=kC*sj+eT*eS+bU*iu+bV*AF+bW*si+aor>>(uint(ix)%64)
aoB=aoA+pW
pZ=4261412864
azX=aoA-aoB&pZ
*_u32(a,uint32(O3))=uint32(azX)
aoC=bV*AD+bU*pU+iu*pV+iv*kD+bW*eT+aoz>>(uint(ix)%64)
aoD=aoC+pW
azY=aoC-aoD&pZ
*_u32(a,uint32(OO))=uint32(azY)
aoE=base.I64_extend_i32_s(O2)
aoF=iu*kC+eT*eT+eS*kD+bU*AE+bV*si+bW*aoE+aoB>>(uint(pX)%64)
aoG=aoF+iw
azZ=aoF-aoG&pY
*_u32(a,uint32(OY))=uint32(azZ)
aoH= -67108864
aoI=aom-aon&aoH+aoD>>(uint(pX)%64)
aoJ=aoI+iw
az0=aoo-aop&pZ+int64(uint64(aoJ)>>(uint(ix)%64))
*_u32(a,uint32(OU))=uint32(az0)
az1=aoI-aoJ&pY
*_u32(a,uint32(OQ))=uint32(az1)
aoK=eS*iu+sj*AH+kC*AF+bU*si+bV*aoE+aoG>>(uint(ix)%64)
aoL=aoK+pW
az2=aoK-aoL&pZ
*_u32(a,uint32(O1))=uint32(az2)
aoM=aou-aov&aoH+aoL>>(uint(pX)%64)*19
aoN=aoM+iw
az3=aow-aox&pZ+int64(uint64(aoN)>>(uint(ix)%64))
*_u32(a,uint32(OV))=uint32(az3)
az4=aoM-aoN&pY
*_u32(a,uint32(b))=uint32(az4)
O4=OM-1
if O4!=0{OM=O4
continue
}
break
break
}
O5=b+48
Fn36970(m,O5,b,O5)
a=m.M
O6=50
for{O7=b+48
O8=b+72
O9=b+60
Pa= *_i32(a,uint32(O9))
c6=1
eU=base.I64_extend_i32_s(Pa<<(uint(c6)%32))
AI=base.I64_extend_i32_s(Pa)
Pb=b+64
Pc= *_i32(a,uint32(Pb))
eV=base.I64_extend_i32_s(Pc)
Pd=b+56
Pe= *_i32(a,uint32(Pd))
kE=base.I64_extend_i32_s(Pe<<(uint(c6)%32))
Pf=b+68
v3= *_i32(a,uint32(Pf))
kF=base.I64_extend_i32_s(v3<<(uint(c6)%32))
Pg=b+52
Ph= *_i32(a,uint32(Pg))
bX=base.I64_extend_i32_s(Ph<<(uint(c6)%32))
v4= *_i32(a,uint32(O8))
iy=base.I64_extend_i32_s(v4)
Pi= *_i32(a,uint32(O7))
bY=base.I64_extend_i32_s(Pi<<(uint(c6)%32))
Pj=b+80
Pk= *_i32(a,uint32(Pj))
Pl=19
iz=base.I64_extend_i32_s(Pk*Pl)
sk=base.I64_extend_i32_s(Pk)
Pm=b+84
Pn= *_i32(a,uint32(Pm))
v5=38
bZ=base.I64_extend_i32_s(Pn*v5)
Po=b+76
v6= *_i32(a,uint32(Po))
AJ=base.I64_extend_i32_s(v6<<(uint(c6)%32))
sl=base.I64_extend_i32_s(v3)
p0=base.I64_extend_i32_s(Pe)
p1=base.I64_extend_i32_s(v6*v5)
AK=base.I64_extend_i32_s(v6)
aoO=bX*eU+p0*p0+bY*eV+p1*AK+iz*base.I64_extend_i32_s(v4<<(uint(c6)%32))+bZ*kF
iA=33554432
aoP=aoO+iA
iB=26
aoQ=bX*eV+kE*AI+sl*bY+iz*AJ+bZ*iy+aoP>>(uint(iB)%64)
p2=16777216
aoR=aoQ+p2
p3=25
aoS=eU*AI+eV*kE+kF*bX+iy*bY+iz*sk+bZ*AJ+aoR>>(uint(p3)%64)
aoT=aoS+iA
p4=4227858432
az5=aoS-aoT&p4
*_u32(a,uint32(O8))=uint32(az5)
aoU=base.I64_extend_i32_s(Ph)
AL=base.I64_extend_i32_s(v4*Pl)
AM=base.I64_extend_i32_s(Pc<<(uint(c6)%32))
aoV=base.I64_extend_i32_s(Pi)
aoW=base.I64_extend_i32_s(v3*v5)*sl+aoV*aoV+AL*AM+eU*p1+iz*kE+bX*bZ
aoX=aoW+iA
aoY=kF*AL+bY*aoU+eV*p1+iz*eU+bZ*p0+aoX>>(uint(iB)%64)
aoZ=aoY+p2
ao0=bY*p0+bX*aoU+AL*iy+kF*p1+iz*AM+bZ*eU+aoZ>>(uint(p3)%64)
ao1=ao0+iA
az6=ao0-ao1&p4
*_u32(a,uint32(Pd))=uint32(az6)
ao2=kE*sl+eV*eU+bX*iy+bY*AK+bZ*sk+aoT>>(uint(iB)%64)
ao3=ao2+p2
p5=4261412864
az7=ao2-ao3&p5
*_u32(a,uint32(Po))=uint32(az7)
ao4=bY*AI+bX*p0+iy*p1+iz*kF+bZ*eV+ao1>>(uint(iB)%64)
ao5=ao4+p2
az8=ao4-ao5&p5
*_u32(a,uint32(O9))=uint32(az8)
ao6=base.I64_extend_i32_s(Pn)
ao7=iy*kE+eV*eV+eU*kF+bX*AJ+bY*sk+bZ*ao6+ao3>>(uint(p3)%64)
ao8=ao7+iA
az9=ao7-ao8&p4
*_u32(a,uint32(Pj))=uint32(az9)
ao9= -67108864
apa=aoO-aoP&ao9+ao5>>(uint(p3)%64)
apb=apa+iA
aAa=aoQ-aoR&p5+int64(uint64(apb)>>(uint(iB)%64))
*_u32(a,uint32(Pf))=uint32(aAa)
aAb=apa-apb&p4
*_u32(a,uint32(Pb))=uint32(aAb)
apc=eU*iy+sl*AM+kE*AK+bX*sk+bY*ao6+ao8>>(uint(iB)%64)
apd=apc+p2
aAc=apc-apd&p5
*_u32(a,uint32(Pm))=uint32(aAc)
ape=aoW-aoX&ao9+apd>>(uint(p3)%64)*19
apf=ape+iA
aAd=aoY-aoZ&p5+int64(uint64(apf)>>(uint(iB)%64))
*_u32(a,uint32(Pg))=uint32(aAd)
aAe=ape-apf&p4
*_u32(a,uint32(O7))=uint32(aAe)
Pp=O6-1
if Pp!=0{O6=Pp
continue
}
break
break
}
qB=b+96
Fn36970(m,qB,b+48,qB)
a=m.M
Pq=b+120
Pr=b+108
Ps= *_i32(a,uint32(Pr))
c7=1
eW=base.I64_extend_i32_s(Ps<<(uint(c7)%32))
AN=base.I64_extend_i32_s(Ps)
Pt=b+112
Pu= *_i32(a,uint32(Pt))
eX=base.I64_extend_i32_s(Pu)
Pv=b+104
Pw= *_i32(a,uint32(Pv))
kG=base.I64_extend_i32_s(Pw<<(uint(c7)%32))
Px=b+116
v7= *_i32(a,uint32(Px))
kH=base.I64_extend_i32_s(v7<<(uint(c7)%32))
Py=b+100
Pz= *_i32(a,uint32(Py))
b0=base.I64_extend_i32_s(Pz<<(uint(c7)%32))
v8= *_i32(a,uint32(Pq))
iC=base.I64_extend_i32_s(v8)
PA= *_i32(a,uint32(qB))
b1=base.I64_extend_i32_s(PA<<(uint(c7)%32))
PB=b+128
PC= *_i32(a,uint32(PB))
PD=19
iD=base.I64_extend_i32_s(PC*PD)
sm=base.I64_extend_i32_s(PC)
PE=b+132
PF= *_i32(a,uint32(PE))
v9=38
b2=base.I64_extend_i32_s(PF*v9)
PG=b+124
wa= *_i32(a,uint32(PG))
AO=base.I64_extend_i32_s(wa<<(uint(c7)%32))
sn=base.I64_extend_i32_s(v7)
p6=base.I64_extend_i32_s(Pw)
p7=base.I64_extend_i32_s(wa*v9)
AP=base.I64_extend_i32_s(wa)
apg=b0*eW+p6*p6+b1*eX+p7*AP+iD*base.I64_extend_i32_s(v8<<(uint(c7)%32))+b2*kH
iE=33554432
aph=apg+iE
iF=26
api=b0*eX+kG*AN+sn*b1+iD*AO+b2*iC+aph>>(uint(iF)%64)
p8=16777216
apj=api+p8
p9=25
apk=eW*AN+eX*kG+kH*b0+iC*b1+iD*sm+b2*AO+apj>>(uint(p9)%64)
apl=apk+iE
qa=4227858432
aAf=apk-apl&qa
*_u32(a,uint32(Pq))=uint32(aAf)
apm=base.I64_extend_i32_s(Pz)
AQ=base.I64_extend_i32_s(v8*PD)
AR=base.I64_extend_i32_s(Pu<<(uint(c7)%32))
apn=base.I64_extend_i32_s(PA)
apo=base.I64_extend_i32_s(v7*v9)*sn+apn*apn+AQ*AR+eW*p7+iD*kG+b0*b2
app=apo+iE
apq=kH*AQ+b1*apm+eX*p7+iD*eW+b2*p6+app>>(uint(iF)%64)
apr=apq+p8
aps=b1*p6+b0*apm+AQ*iC+kH*p7+iD*AR+b2*eW+apr>>(uint(p9)%64)
apt=aps+iE
aAg=aps-apt&qa
*_u32(a,uint32(Pv))=uint32(aAg)
apu=kG*sn+eX*eW+b0*iC+b1*AP+b2*sm+apl>>(uint(iF)%64)
apv=apu+p8
qb=4261412864
aAh=apu-apv&qb
*_u32(a,uint32(PG))=uint32(aAh)
apw=b1*AN+b0*p6+iC*p7+iD*kH+b2*eX+apt>>(uint(iF)%64)
apx=apw+p8
aAi=apw-apx&qb
*_u32(a,uint32(Pr))=uint32(aAi)
apy=base.I64_extend_i32_s(PF)
apz=iC*kG+eX*eX+eW*kH+b0*AO+b1*sm+b2*apy+apv>>(uint(p9)%64)
apA=apz+iE
aAj=apz-apA&qa
*_u32(a,uint32(PB))=uint32(aAj)
apB= -67108864
apC=apg-aph&apB+apx>>(uint(p9)%64)
apD=apC+iE
aAk=api-apj&qb+int64(uint64(apD)>>(uint(iF)%64))
*_u32(a,uint32(Px))=uint32(aAk)
aAl=apC-apD&qa
*_u32(a,uint32(Pt))=uint32(aAl)
apE=eW*iC+sn*AR+kG*AP+b0*sm+b1*apy+apA>>(uint(iF)%64)
apF=apE+p8
aAm=apE-apF&qb
*_u32(a,uint32(PE))=uint32(aAm)
apG=apo-app&apB+apF>>(uint(p9)%64)*19
apH=apG+iE
aAn=apq-apr&qb+int64(uint64(apH)>>(uint(iF)%64))
*_u32(a,uint32(Py))=uint32(aAn)
aAo=apG-apH&qa
*_u32(a,uint32(qB))=uint32(aAo)
PH=b+96
PI=b+120
PJ=b+108
PK= *_i32(a,uint32(PJ))
c8=1
eY=base.I64_extend_i32_s(PK<<(uint(c8)%32))
AS=base.I64_extend_i32_s(PK)
PL=b+112
PM= *_i32(a,uint32(PL))
eZ=base.I64_extend_i32_s(PM)
PN=b+104
PO= *_i32(a,uint32(PN))
kI=base.I64_extend_i32_s(PO<<(uint(c8)%32))
PP=b+116
wb= *_i32(a,uint32(PP))
kJ=base.I64_extend_i32_s(wb<<(uint(c8)%32))
PQ=b+100
PR= *_i32(a,uint32(PQ))
b3=base.I64_extend_i32_s(PR<<(uint(c8)%32))
wc= *_i32(a,uint32(PI))
iG=base.I64_extend_i32_s(wc)
PS= *_i32(a,uint32(PH))
b4=base.I64_extend_i32_s(PS<<(uint(c8)%32))
PT=b+128
PU= *_i32(a,uint32(PT))
PV=19
iH=base.I64_extend_i32_s(PU*PV)
so=base.I64_extend_i32_s(PU)
PW=b+132
PX= *_i32(a,uint32(PW))
wd=38
b5=base.I64_extend_i32_s(PX*wd)
PY=b+124
we= *_i32(a,uint32(PY))
AT=base.I64_extend_i32_s(we<<(uint(c8)%32))
sp=base.I64_extend_i32_s(wb)
qc=base.I64_extend_i32_s(PO)
qd=base.I64_extend_i32_s(we*wd)
AU=base.I64_extend_i32_s(we)
apI=b3*eY+qc*qc+b4*eZ+qd*AU+iH*base.I64_extend_i32_s(wc<<(uint(c8)%32))+b5*kJ
iI=33554432
apJ=apI+iI
iJ=26
apK=b3*eZ+kI*AS+sp*b4+iH*AT+b5*iG+apJ>>(uint(iJ)%64)
qe=16777216
apL=apK+qe
qf=25
apM=eY*AS+eZ*kI+kJ*b3+iG*b4+iH*so+b5*AT+apL>>(uint(qf)%64)
apN=apM+iI
qg=4227858432
aAp=apM-apN&qg
*_u32(a,uint32(PI))=uint32(aAp)
apO=base.I64_extend_i32_s(PR)
AV=base.I64_extend_i32_s(wc*PV)
AW=base.I64_extend_i32_s(PM<<(uint(c8)%32))
apP=base.I64_extend_i32_s(PS)
apQ=base.I64_extend_i32_s(wb*wd)*sp+apP*apP+AV*AW+eY*qd+iH*kI+b3*b5
apR=apQ+iI
apS=kJ*AV+b4*apO+eZ*qd+iH*eY+b5*qc+apR>>(uint(iJ)%64)
apT=apS+qe
apU=b4*qc+b3*apO+AV*iG+kJ*qd+iH*AW+b5*eY+apT>>(uint(qf)%64)
apV=apU+iI
aAq=apU-apV&qg
*_u32(a,uint32(PN))=uint32(aAq)
apW=kI*sp+eZ*eY+b3*iG+b4*AU+b5*so+apN>>(uint(iJ)%64)
apX=apW+qe
qh=4261412864
aAr=apW-apX&qh
*_u32(a,uint32(PY))=uint32(aAr)
apY=b4*AS+b3*qc+iG*qd+iH*kJ+b5*eZ+apV>>(uint(iJ)%64)
apZ=apY+qe
aAs=apY-apZ&qh
*_u32(a,uint32(PJ))=uint32(aAs)
ap0=base.I64_extend_i32_s(PX)
ap1=iG*kI+eZ*eZ+eY*kJ+b3*AT+b4*so+b5*ap0+apX>>(uint(qf)%64)
ap2=ap1+iI
aAt=ap1-ap2&qg
*_u32(a,uint32(PT))=uint32(aAt)
ap3= -67108864
ap4=apI-apJ&ap3+apZ>>(uint(qf)%64)
ap5=ap4+iI
aAu=apK-apL&qh+int64(uint64(ap5)>>(uint(iJ)%64))
*_u32(a,uint32(PP))=uint32(aAu)
aAv=ap4-ap5&qg
*_u32(a,uint32(PL))=uint32(aAv)
ap6=eY*iG+sp*AW+kI*AU+b3*so+b4*ap0+ap2>>(uint(iJ)%64)
ap7=ap6+qe
aAw=ap6-ap7&qh
*_u32(a,uint32(PW))=uint32(aAw)
ap8=apQ-apR&ap3+ap7>>(uint(qf)%64)*19
ap9=ap8+iI
aAx=apS-apT&qh+int64(uint64(ap9)>>(uint(iJ)%64))
*_u32(a,uint32(PQ))=uint32(aAx)
aAy=ap8-ap9&qg
*_u32(a,uint32(PH))=uint32(aAy)
PZ=b+96
P0=b+120
P1=b+108
P2= *_i32(a,uint32(P1))
c9=1
e0=base.I64_extend_i32_s(P2<<(uint(c9)%32))
AX=base.I64_extend_i32_s(P2)
P3=b+112
P4= *_i32(a,uint32(P3))
e1=base.I64_extend_i32_s(P4)
P5=b+104
P6= *_i32(a,uint32(P5))
kK=base.I64_extend_i32_s(P6<<(uint(c9)%32))
P7=b+116
wf= *_i32(a,uint32(P7))
kL=base.I64_extend_i32_s(wf<<(uint(c9)%32))
P8=b+100
P9= *_i32(a,uint32(P8))
b6=base.I64_extend_i32_s(P9<<(uint(c9)%32))
wg= *_i32(a,uint32(P0))
iK=base.I64_extend_i32_s(wg)
Qa= *_i32(a,uint32(PZ))
b7=base.I64_extend_i32_s(Qa<<(uint(c9)%32))
Qb=b+128
Qc= *_i32(a,uint32(Qb))
Qd=19
iL=base.I64_extend_i32_s(Qc*Qd)
sq=base.I64_extend_i32_s(Qc)
Qe=b+132
Qf= *_i32(a,uint32(Qe))
wh=38
b8=base.I64_extend_i32_s(Qf*wh)
Qg=b+124
wi= *_i32(a,uint32(Qg))
AY=base.I64_extend_i32_s(wi<<(uint(c9)%32))
sr=base.I64_extend_i32_s(wf)
qi=base.I64_extend_i32_s(P6)
qj=base.I64_extend_i32_s(wi*wh)
AZ=base.I64_extend_i32_s(wi)
aqa=b6*e0+qi*qi+b7*e1+qj*AZ+iL*base.I64_extend_i32_s(wg<<(uint(c9)%32))+b8*kL
iM=33554432
aqb=aqa+iM
iN=26
aqc=b6*e1+kK*AX+sr*b7+iL*AY+b8*iK+aqb>>(uint(iN)%64)
qk=16777216
aqd=aqc+qk
ql=25
aqe=e0*AX+e1*kK+kL*b6+iK*b7+iL*sq+b8*AY+aqd>>(uint(ql)%64)
aqf=aqe+iM
qm=4227858432
aAz=aqe-aqf&qm
*_u32(a,uint32(P0))=uint32(aAz)
aqg=base.I64_extend_i32_s(P9)
A0=base.I64_extend_i32_s(wg*Qd)
A1=base.I64_extend_i32_s(P4<<(uint(c9)%32))
aqh=base.I64_extend_i32_s(Qa)
aqi=base.I64_extend_i32_s(wf*wh)*sr+aqh*aqh+A0*A1+e0*qj+iL*kK+b6*b8
aqj=aqi+iM
aqk=kL*A0+b7*aqg+e1*qj+iL*e0+b8*qi+aqj>>(uint(iN)%64)
aql=aqk+qk
aqm=b7*qi+b6*aqg+A0*iK+kL*qj+iL*A1+b8*e0+aql>>(uint(ql)%64)
aqn=aqm+iM
aAA=aqm-aqn&qm
*_u32(a,uint32(P5))=uint32(aAA)
aqo=kK*sr+e1*e0+b6*iK+b7*AZ+b8*sq+aqf>>(uint(iN)%64)
aqp=aqo+qk
qn=4261412864
aAB=aqo-aqp&qn
*_u32(a,uint32(Qg))=uint32(aAB)
aqq=b7*AX+b6*qi+iK*qj+iL*kL+b8*e1+aqn>>(uint(iN)%64)
aqr=aqq+qk
aAC=aqq-aqr&qn
*_u32(a,uint32(P1))=uint32(aAC)
aqs=base.I64_extend_i32_s(Qf)
aqt=iK*kK+e1*e1+e0*kL+b6*AY+b7*sq+b8*aqs+aqp>>(uint(ql)%64)
aqu=aqt+iM
aAD=aqt-aqu&qm
*_u32(a,uint32(Qb))=uint32(aAD)
aqv= -67108864
aqw=aqa-aqb&aqv+aqr>>(uint(ql)%64)
aqx=aqw+iM
aAE=aqc-aqd&qn+int64(uint64(aqx)>>(uint(iN)%64))
*_u32(a,uint32(P7))=uint32(aAE)
aAF=aqw-aqx&qm
*_u32(a,uint32(P3))=uint32(aAF)
aqy=e0*iK+sr*A1+kK*AZ+b6*sq+b7*aqs+aqu>>(uint(iN)%64)
aqz=aqy+qk
aAG=aqy-aqz&qn
*_u32(a,uint32(Qe))=uint32(aAG)
aqA=aqi-aqj&aqv+aqz>>(uint(ql)%64)*19
aqB=aqA+iM
aAH=aqk-aql&qn+int64(uint64(aqB)>>(uint(iN)%64))
*_u32(a,uint32(P8))=uint32(aAH)
aAI=aqA-aqB&qm
*_u32(a,uint32(PZ))=uint32(aAI)
Qh=b+96
Qi=b+120
Qj=b+108
Qk= *_i32(a,uint32(Qj))
da=1
e2=base.I64_extend_i32_s(Qk<<(uint(da)%32))
A2=base.I64_extend_i32_s(Qk)
Ql=b+112
Qm= *_i32(a,uint32(Ql))
e3=base.I64_extend_i32_s(Qm)
Qn=b+104
Qo= *_i32(a,uint32(Qn))
kM=base.I64_extend_i32_s(Qo<<(uint(da)%32))
Qp=b+116
wj= *_i32(a,uint32(Qp))
kN=base.I64_extend_i32_s(wj<<(uint(da)%32))
Qq=b+100
Qr= *_i32(a,uint32(Qq))
b9=base.I64_extend_i32_s(Qr<<(uint(da)%32))
wk= *_i32(a,uint32(Qi))
iO=base.I64_extend_i32_s(wk)
Qs= *_i32(a,uint32(Qh))
ca=base.I64_extend_i32_s(Qs<<(uint(da)%32))
Qt=b+128
Qu= *_i32(a,uint32(Qt))
Qv=19
iP=base.I64_extend_i32_s(Qu*Qv)
ss=base.I64_extend_i32_s(Qu)
Qw=b+132
Qx= *_i32(a,uint32(Qw))
wl=38
cb=base.I64_extend_i32_s(Qx*wl)
Qy=b+124
wm= *_i32(a,uint32(Qy))
A3=base.I64_extend_i32_s(wm<<(uint(da)%32))
st=base.I64_extend_i32_s(wj)
qo=base.I64_extend_i32_s(Qo)
qp=base.I64_extend_i32_s(wm*wl)
A4=base.I64_extend_i32_s(wm)
aqC=b9*e2+qo*qo+ca*e3+qp*A4+iP*base.I64_extend_i32_s(wk<<(uint(da)%32))+cb*kN
iQ=33554432
aqD=aqC+iQ
iR=26
aqE=b9*e3+kM*A2+st*ca+iP*A3+cb*iO+aqD>>(uint(iR)%64)
qq=16777216
aqF=aqE+qq
qr=25
aqG=e2*A2+e3*kM+kN*b9+iO*ca+iP*ss+cb*A3+aqF>>(uint(qr)%64)
aqH=aqG+iQ
qs=4227858432
aAJ=aqG-aqH&qs
*_u32(a,uint32(Qi))=uint32(aAJ)
aqI=base.I64_extend_i32_s(Qr)
A5=base.I64_extend_i32_s(wk*Qv)
A6=base.I64_extend_i32_s(Qm<<(uint(da)%32))
aqJ=base.I64_extend_i32_s(Qs)
aqK=base.I64_extend_i32_s(wj*wl)*st+aqJ*aqJ+A5*A6+e2*qp+iP*kM+b9*cb
aqL=aqK+iQ
aqM=kN*A5+ca*aqI+e3*qp+iP*e2+cb*qo+aqL>>(uint(iR)%64)
aqN=aqM+qq
aqO=ca*qo+b9*aqI+A5*iO+kN*qp+iP*A6+cb*e2+aqN>>(uint(qr)%64)
aqP=aqO+iQ
aAK=aqO-aqP&qs
*_u32(a,uint32(Qn))=uint32(aAK)
aqQ=kM*st+e3*e2+b9*iO+ca*A4+cb*ss+aqH>>(uint(iR)%64)
aqR=aqQ+qq
qt=4261412864
aAL=aqQ-aqR&qt
*_u32(a,uint32(Qy))=uint32(aAL)
aqS=ca*A2+b9*qo+iO*qp+iP*kN+cb*e3+aqP>>(uint(iR)%64)
aqT=aqS+qq
aAM=aqS-aqT&qt
*_u32(a,uint32(Qj))=uint32(aAM)
aqU=base.I64_extend_i32_s(Qx)
aqV=iO*kM+e3*e3+e2*kN+b9*A3+ca*ss+cb*aqU+aqR>>(uint(qr)%64)
aqW=aqV+iQ
aAN=aqV-aqW&qs
*_u32(a,uint32(Qt))=uint32(aAN)
aqX= -67108864
aqY=aqC-aqD&aqX+aqT>>(uint(qr)%64)
aqZ=aqY+iQ
aAO=aqE-aqF&qt+int64(uint64(aqZ)>>(uint(iR)%64))
*_u32(a,uint32(Qp))=uint32(aAO)
aAP=aqY-aqZ&qs
*_u32(a,uint32(Ql))=uint32(aAP)
aq0=e2*iO+st*A6+kM*A4+b9*ss+ca*aqU+aqW>>(uint(iR)%64)
aq1=aq0+qq
aAQ=aq0-aq1&qt
*_u32(a,uint32(Qw))=uint32(aAQ)
aq2=aqK-aqL&aqX+aq1>>(uint(qr)%64)*19
aq3=aq2+iQ
aAR=aqM-aqN&qt+int64(uint64(aq3)>>(uint(iR)%64))
*_u32(a,uint32(Qq))=uint32(aAR)
aAS=aq2-aq3&qs
*_u32(a,uint32(Qh))=uint32(aAS)
Qz=b+96
QA=b+120
QB=b+108
QC= *_i32(a,uint32(QB))
db=1
e4=base.I64_extend_i32_s(QC<<(uint(db)%32))
A7=base.I64_extend_i32_s(QC)
QD=b+112
QE= *_i32(a,uint32(QD))
e5=base.I64_extend_i32_s(QE)
QF=b+104
QG= *_i32(a,uint32(QF))
kO=base.I64_extend_i32_s(QG<<(uint(db)%32))
QH=b+116
wn= *_i32(a,uint32(QH))
kP=base.I64_extend_i32_s(wn<<(uint(db)%32))
QI=b+100
QJ= *_i32(a,uint32(QI))
cc=base.I64_extend_i32_s(QJ<<(uint(db)%32))
wo= *_i32(a,uint32(QA))
iS=base.I64_extend_i32_s(wo)
QK= *_i32(a,uint32(Qz))
cd=base.I64_extend_i32_s(QK<<(uint(db)%32))
QL=b+128
QM= *_i32(a,uint32(QL))
QN=19
iT=base.I64_extend_i32_s(QM*QN)
su=base.I64_extend_i32_s(QM)
QO=b+132
QP= *_i32(a,uint32(QO))
wp=38
ce=base.I64_extend_i32_s(QP*wp)
QQ=b+124
wq= *_i32(a,uint32(QQ))
A8=base.I64_extend_i32_s(wq<<(uint(db)%32))
sv=base.I64_extend_i32_s(wn)
qu=base.I64_extend_i32_s(QG)
qv=base.I64_extend_i32_s(wq*wp)
A9=base.I64_extend_i32_s(wq)
aq4=cc*e4+qu*qu+cd*e5+qv*A9+iT*base.I64_extend_i32_s(wo<<(uint(db)%32))+ce*kP
iU=33554432
aq5=aq4+iU
iV=26
aq6=cc*e5+kO*A7+sv*cd+iT*A8+ce*iS+aq5>>(uint(iV)%64)
qw=16777216
aq7=aq6+qw
qx=25
aq8=e4*A7+e5*kO+kP*cc+iS*cd+iT*su+ce*A8+aq7>>(uint(qx)%64)
aq9=aq8+iU
qy=4227858432
aAT=aq8-aq9&qy
*_u32(a,uint32(QA))=uint32(aAT)
ara=base.I64_extend_i32_s(QJ)
Ba=base.I64_extend_i32_s(wo*QN)
Bb=base.I64_extend_i32_s(QE<<(uint(db)%32))
arb=base.I64_extend_i32_s(QK)
arc=base.I64_extend_i32_s(wn*wp)*sv+arb*arb+Ba*Bb+e4*qv+iT*kO+cc*ce
ard=arc+iU
are=kP*Ba+cd*ara+e5*qv+iT*e4+ce*qu+ard>>(uint(iV)%64)
arf=are+qw
arg=cd*qu+cc*ara+Ba*iS+kP*qv+iT*Bb+ce*e4+arf>>(uint(qx)%64)
arh=arg+iU
aAU=arg-arh&qy
*_u32(a,uint32(QF))=uint32(aAU)
ari=kO*sv+e5*e4+cc*iS+cd*A9+ce*su+aq9>>(uint(iV)%64)
arj=ari+qw
qz=4261412864
aAV=ari-arj&qz
*_u32(a,uint32(QQ))=uint32(aAV)
ark=cd*A7+cc*qu+iS*qv+iT*kP+ce*e5+arh>>(uint(iV)%64)
arl=ark+qw
aAW=ark-arl&qz
*_u32(a,uint32(QB))=uint32(aAW)
arm=base.I64_extend_i32_s(QP)
arn=iS*kO+e5*e5+e4*kP+cc*A8+cd*su+ce*arm+arj>>(uint(qx)%64)
aro=arn+iU
aAX=arn-aro&qy
*_u32(a,uint32(QL))=uint32(aAX)
arp= -67108864
arq=aq4-aq5&arp+arl>>(uint(qx)%64)
arr=arq+iU
aAY=aq6-aq7&qz+int64(uint64(arr)>>(uint(iV)%64))
*_u32(a,uint32(QH))=uint32(aAY)
aAZ=arq-arr&qy
*_u32(a,uint32(QD))=uint32(aAZ)
ars=e4*iS+sv*Bb+kO*A9+cc*su+cd*arm+aro>>(uint(iV)%64)
art=ars+qw
aA0=ars-art&qz
*_u32(a,uint32(QO))=uint32(aA0)
aru=arc-ard&arp+art>>(uint(qx)%64)*19
arv=aru+iU
aA1=are-arf&qz+int64(uint64(arv)>>(uint(iV)%64))
*_u32(a,uint32(QI))=uint32(aA1)
aA2=aru-arv&qy
*_u32(a,uint32(Qz))=uint32(aA2)
Fn36970(m,l0,b+96,b+144)
a=m.M
m.G0=b+192
return
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
