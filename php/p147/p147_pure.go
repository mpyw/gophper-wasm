//go:build !arm64 && !amd64

package p147
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p146"
"math"
"unsafe"
)
func Fn536(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,ak,b,al,am,an,ao,ap,h,aq,ar,as,at,au,I,av int32
var J,K,aw,e,L,ax,v,ay,az,N,aA,i,aB,O,aC,P int32
var Q,aD,f,R,aE,w,aF,aG,S,aH,aI,aJ,aK,aL,aM,aN int32
var j,aO,aP,x,aQ,T,aR,E,U,F,aS,k,aT,aU,y,aV int32
var V,aW,G,c,d,H,W,aX,aY,z,aZ,l,a0,a1,a2,X int32
var n,a3,a4,Y,o,A,a5,a6,a7,B,a8,a9,ba,bb,Z,bc int32
var p,q,bd,aa,be,bf,bg,bh,bi,ab,bj,bk,ac,bl,ad,bm int32
var bn,r,bo,bp,ae,s,C,bq,br,bs,D,bt,bu,bv,bw,af int32
var bx,t,u,by,ag,bz,bA,bB,bC,bD,ah,bE,bF,ai,bG,aj int32
var bH,bI,bJ,bK,bL,bM,bN int32
_,_,_,_,_,_,_,_=aI,bh,bj,bm,bC,bE,bH,bJ
g=0
ak=m.G0
b=ak-48
m.G0=b
*_i32(a,uint32(b)+44)=g
al= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+44
*_i32(a,uint32(b)+4)=b+16
*_i32(a,uint32(b))=b+20
am=Fn11538(m,al,8391577,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am== -1{goto b
}
*_i32(a,uint32(l1)+8)=2
ao= *_i32(a,uint32(b)+16)
if ao<0{goto l
}
h=Fn17197(m,24127388)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if h==0{goto c
}
ar= *_i32(a,uint32(b)+20)
as= *_i32(a,uint32(b)+16)
at=Fn17210(m,h,ar,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{goto m
}
i=Fn604(m,h)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if i!=0{goto n
}
O=Fn17917(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if O==0{goto c
}
P= *(*int32)(unsafe.Add(a,_consts[0]))
if P==0{goto o
}
f=P
p:R=O
q:aE= *_i32(a,uint32(f)+64)
w=base.I32_rem_s(aE+1,int32(16))
*_i32(a,uint32(f)+64)=w
aF= *_i32(a,uint32(f)+68)
if aF==w{goto r
}
s: *_i32(a,uint32(f+w<<2))=R
S=Fn17917(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if S!=0{R=S
goto q
}
c:aI=Fn17198(m,h)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:m.G0=b+48
return
a:return
l:Fn11511(m,1,8841668,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
n:aK= *_i32(a,uint32(i))
aL=Fn19065(m,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
switch aL-22{case 0,2:goto t
default:c=g
d=g
}
u:H= *_i32(a,uint32(b)+44)
W=Fn13254(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(H)+8))
if aY==10{goto v
}
l=H
w:Fn13804(m,l)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l)+8)=775
*_i32(a,uint32(l))=W
X=l
x: *_i32(a,uint32(b)+44)=X
if c!=0{goto y
}
z:if d!=0{goto A
}
B: *_i32(a,uint32(l1)+8)=3
d:bJ=Fn17198(m,h)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
Fn17520(m,i)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if c!=0{goto C
}
g:if d==0{goto b
}
Fn19451(m,d,221)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
goto b
m:I=Fn17917(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if I==0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[0]))
if J==0{goto D
}
e=J
E:L=I
F:ax= *_i32(a,uint32(e)+64)
v=base.I32_rem_s(ax+1,int32(16))
*_i32(a,uint32(e)+64)=v
ay= *_i32(a,uint32(e)+68)
if ay==v{goto G
}
H: *_i32(a,uint32(e+v<<2))=L
N=Fn17917(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if N!=0{L=N
goto F
}
goto c
D:K=Fn11492(m,1,72)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=K
e=K
goto E
G:az=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(e)+68)=az
goto H
o:Q=Fn11492(m,1,72)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=Q
f=Q
goto p
r:aG=base.I32_rem_s(base.I32_extend8_s(w+1),int32(16))
*_i32(a,uint32(f)+68)=aG
goto s
t:aN=m.G0
j=aN-16
m.G0=j
*_i32(a,uint32(j)+12)=0
aO=Fn17534(m,i,j+12)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{E=g
goto h
}
x= *_i32(a,uint32(j)+12)
if x==0{goto I
}
aQ= *_i32(a,uint32(x))
T=aQ
J:if T!=0{goto K
}
Fn19439(m,x)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
E=g
h:U=16
m.G0=j+U
F=0
aS=m.G0
k=aS-U
m.G0=k
*_i32(a,uint32(k)+12)=F
aT=Fn17535(m,i,k+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{G=F
goto i
}
y= *_i32(a,uint32(k)+12)
if y==0{goto L
}
aV= *_i32(a,uint32(y))
V=aV
M:if V!=0{goto N
}
Fn19439(m,y)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
G=F
i:m.G0=k+16
c=E
d=G
goto u
I:T= -1
goto J
K:E=x
goto h
L:V= -1
goto M
N:G=y
goto i
O: *_i32(a,uint32(b)+44)=0
goto d
P:a1=Fn11622(m,z,W)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1== -1{goto O
}
X=z+8
goto x
v:z= *_i32(a,uint32(H))
aZ= *_i32(a,uint32(z)+24)
if aZ!=0{goto P
}
l=z+8
goto w
y:n=Fn17197(m,24127388)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if n==0{goto d
}
if c==0{goto Q
}
a4= *_i32(a,uint32(c))
Y=a4
R:if 0<Y{goto S
}
T:bm=Fn17198(m,n)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto z
Q:Y= -1
goto R
S:o=0
U:A=0
if c==A{B=A
goto e
}
if o<0{B=A
goto e
}
a5= *_i32(a,uint32(c))
if a5<=o{B=A
goto e
}
a6= *_i32(a,uint32(c)+4)
a7= *_i32(a,uint32(a6+o<<2))
B=a7
e:a8=Fn19141(m,n,B)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto j
}
ba=Fn17205(m,n,115,0,b+12)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba<=0{goto j
}
Z= *_i32(a,uint32(b)+12)
bc= *_i32(a,uint32(Z)+4)
p= *_i32(a,uint32(Z))
q=Fn11462(m,(p+28)&-8)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(q)+16)=p
*_i64(a,uint32(q)+8)=0
*_i64(a,uint32(q))=94489280513
aa=q+20
if p!=0{goto V
}
W:be=0
*_u8(a,uint32(p+aa))=uint8(be)
*_i32(a,uint32(b)+32)=262
*_i32(a,uint32(b)+24)=q
bf= *_i32(a,uint32(b)+44)
bg= *_i32(a,uint32(bf))
bh=Fn13301(m,bg,b+24)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
j:ab=0
bj=Fn17205(m,n,1,ab,ab)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
ac=o+1
if c==0{goto X
}
bl= *_i32(a,uint32(c))
ad=bl
Y:if ac<ad{o=ac
goto U
}
goto T
V:base.MemoryCopy(m,aa,bc,p)
goto W
X:ad= -1
goto Y
A:r=Fn17197(m,24127388)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if r==0{goto d
}
if d==0{goto Z
}
bp= *_i32(a,uint32(d))
ae=bp
aa:if 0<ae{goto ab
}
ac:bH=Fn17198(m,r)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto B
Z:ae= -1
goto aa
ab:s=0
ad:C=0
if d==C{D=C
goto f
}
if s<0{D=C
goto f
}
bq= *_i32(a,uint32(d))
if bq<=s{D=C
goto f
}
br= *_i32(a,uint32(d)+4)
bs= *_i32(a,uint32(br+s<<2))
D=bs
f:bt=Fn19110(m,r,D)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt==0{goto k
}
bv=Fn17205(m,r,115,0,b+12)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv<=0{goto k
}
af= *_i32(a,uint32(b)+12)
bx= *_i32(a,uint32(af)+4)
t= *_i32(a,uint32(af))
u=Fn11462(m,(t+28)&-8)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
*_i32(a,uint32(u)+16)=t
*_i64(a,uint32(u)+8)=0
*_i64(a,uint32(u))=94489280513
ag=u+20
if t!=0{goto ae
}
af:bz=0
*_u8(a,uint32(t+ag))=uint8(bz)
*_i32(a,uint32(b)+32)=262
*_i32(a,uint32(b)+24)=u
bA= *_i32(a,uint32(b)+44)
bB= *_i32(a,uint32(bA))
bC=Fn13301(m,bB,b+24)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
k:ah=0
bE=Fn17205(m,r,1,ah,ah)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
ai=s+1
if d==0{goto ag
}
bG= *_i32(a,uint32(d))
aj=bG
ah:if ai<aj{s=ai
goto ad
}
goto ac
ae:base.MemoryCopy(m,ag,bx,t)
goto af
ag:aj= -1
goto ah
C:Fn19451(m,c,219)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto g
goto g
}
func Fn549(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,V,b,W,X,Y,Z,aa,ab,ac,ad,z,u,ae,af,A int32
var ag,ah,k,ai,B,aj,ak,x,C,al,am,D,an,E,ao,l int32
var ap,d,aq,F,G,ar,e,as,at,H,au,av,c,aw,ax,ay int32
var I,az,aA,aB,p,aC,aD,aE,n,aF,aG,aH,aI,aJ,aK,aL int32
var aM,J,f,g,h,aN,aO,aP,K,aQ,aR,aS,aT,aU,aV,aW int32
var y,aX,aY,L,aZ,a0,i,N,a1,a2,a3,q,a4,r,a5,O int32
var a6,a7,a8,a9,ba,s,t,bb,P,bc,Q,R,bd,o,S,be int32
var v,bf,bg,T,U,bh,w,bi,bj,bk,bl int32
_=as
j=0
V=m.G0
b=V-96
m.G0=b
*_i32(a,uint32(b)+56)=j
*_i32(a,uint32(b)+48)=j
W= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b- -64
*_i32(a,uint32(b+20))=b+92
*_i32(a,uint32(b+24))=b+60
*_i32(a,uint32(b+28))=b+52
*_i32(a,uint32(b+32))=b+56
*_i32(a,uint32(b+36))=b+48
*_i32(a,uint32(b))=b+76
*_i32(a,uint32(b)+4)=b+72
*_i32(a,uint32(b)+8)=b+88
*_i32(a,uint32(b)+12)=b+68
X=Fn11538(m,W,9599852,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto c
}
Z= *_i32(a,uint32(b)+72)
if Z<0{goto i
}
ab= *_i32(a,uint32(b)+64)
if ab<0{goto j
}
ad= *_i32(a,uint32(b)+92)
z=0
u=Fn577(m,ad,z,9844351,z,4)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if u==0{goto k
}
ah= *_i32(a,uint32(b)+60)
k=Fn593(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if k==0{goto l
}
if k==0{goto m
}
ak= *_i32(a,uint32(k)+12)
x=ak
n:if x<=0{E=j
goto g
}
C= *_i32(a,uint32(b)+56)
if C==0{goto o
}
am= *_i32(a,uint32(b)+48)
if x==am{E=C
goto g
}
D=0
Fn10898(m,D,2,9018037,D)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
e:Fn18570(m,u)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Fn595(m,k)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c:m.G0=b+96
return
a:return
i:Fn11511(m,1,8841695,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
j:Fn11511(m,3,8841217,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
k:af= *(*int32)(unsafe.Add(a,_consts[1]))
if af==0{goto p
}
q: *_i32(a,uint32(l1)+8)=2
goto c
p:A=0
Fn10898(m,A,2,8415810,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto q
l:B=0
Fn10898(m,B,2,8776033,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto e
g:ao= *_i32(a,uint32(b)+72)
l=Fn11462(m,ao+1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=Fn18029(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if d==0{goto d
}
F= *_i32(a,uint32(b)+68)
G= *_i32(a,uint32(b)+64)
ar=m.G0
e=ar-16
m.G0=e
*_i32(a,uint32(e)+12)=0
if k!=0{goto r
}
s:if u==0{goto t
}
c=Fn18625(m,u)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if c==0{goto u
}
aA=Fn17954(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA<=0{goto v
}
p=0
aC=Fn17955(m,c,p,e+12,F,G)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC<=0{f=p
g=c
h=j
goto b
}
aE= *_i32(a,uint32(e)+12)
n=Fn18826(m,aE,9126035,45)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if n==0{goto w
}
aG=Fn17955(m,c,n,e+12,F,G)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<=0{f=p
g=c
h=n
goto b
}
aI= *_i32(a,uint32(e)+12)
aJ=Fn18043(m,d,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ<=0{f=p
g=c
h=n
goto b
}
aL=Fn18042(m,d,0,n,E)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f=base.B2i32(aL!=0)
g=c
h=n
b:Fn18622(m,g)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(e)+12)
Fn18831(m,h,aO,9126035,58)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
K=f
x:m.G0=e+16
if K==0{goto d
}
aQ= *_i32(a,uint32(b)+76)
aR= *_i32(a,uint32(b)+72)
aS=Fn18037(m,d,l,b+84,aQ,aR)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto d
}
aU= *_i32(a,uint32(b)+84)
aV=Fn18040(m,d,l+aU,b+80)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto y
}
L=0
z:if L==0{goto d
}
aZ= *_i32(a,uint32(b)+80)
a0= *_i32(a,uint32(b)+84)
i=aZ+a0
if 0<i{goto A
}
d:N=Fn17917(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if N!=0{goto B
}
w=2
f: *_i32(a,uint32(l1)+8)=w
Fn11415(m,l)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn18030(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto e
m:x=0
goto n
o:Fn11511(m,6,8776058,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
B:Q= *(*int32)(unsafe.Add(a,_consts[0]))
if Q==0{goto C
}
o=Q
D:S=N
E:be= *_i32(a,uint32(o)+64)
v=base.I32_rem_s(be+1,int32(16))
*_i32(a,uint32(o)+64)=v
bf= *_i32(a,uint32(o)+68)
if bf==v{goto F
}
G:T=2
*_i32(a,uint32(o+v<<(uint(T)%32)))=S
U=Fn17917(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if U!=0{S=U
goto E
}
w=T
goto f
A:a2=0
*_u8(a,uint32(i+l))=uint8(a2)
a3= *_i32(a,uint32(b)+88)
q= *_i32(a,uint32(a3))
a4= *_i32(a,uint32(q)+24)
if a4!=0{goto H
}
Fn13804(m,q+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(b)+80)
ba= *_i32(a,uint32(b)+84)
s=a9+ba
t=Fn11462(m,(s+28)&-8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
P=t+20
if s!=0{goto I
}
J:bc=0
*_u8(a,uint32(s+P))=uint8(bc)
*_i32(a,uint32(q)+16)=262
*_i32(a,uint32(q)+8)=t
w=3
goto f
h:J=0
f=J
g=J
h=j
goto b
r:as=Fn18027(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
H=0
au=Fn18042(m,d,k,H,H)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto h
}
goto s
t:K=1
goto x
u:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9126035,37,8500307)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
I=0
Fn17930(m,6,524294,I,I)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto h
v:f=0
g=c
h=j
goto b
w:f=p
g=c
h=0
goto b
y:y=0
aX=Fn18042(m,d,y,y,y)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
L=aX
goto z
H:r=Fn11462(m,(i+28)&-8)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(r)+16)=i
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
O=r+20
if i!=0{goto K
}
L:a6=0
*_u8(a,uint32(i+O))=uint8(a6)
Fn11619(m,q,r)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
w=3
goto f
K:base.MemoryCopy(m,O,l,i)
goto L
I:base.MemoryCopy(m,P,l,s)
goto J
C:R=Fn11492(m,1,72)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=R
o=R
goto D
F:bg=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(o)+68)=bg
goto G
}
func Fn555(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,R,b,u,S,T,U,V,W,v,p,X,Y,w,Z,aa int32
var ab,ac,x,d,c,e,ad,ae,af,ag,g,ah,y,ai,i,aj int32
var ak,z,al,am,j,A,an,q,r,ao,B,ap,s,t,n,aq int32
var C,ar,as,at,D,k,E,au,av,aw,ax,h,F,ay,az,aA int32
var G,H,aB,aC,aD,aE,I,aF,o,aG,J,K,aH,aI,aJ,aK int32
var aL,aM,L,aN,aO,aP,aQ,aR,f,aS,N int32
var O,P,Q int64
_=aO
l=0
R=m.G0
b=R-112
m.G0=b
*_i64(a,uint32(b)+104)=0
u=9844351
*_i32(a,uint32(b)+88)=u
*_i32(a,uint32(b)+84)=l
*_i32(a,uint32(b)+80)=u
*_i32(a,uint32(b)+64)=l
*_i32(a,uint32(b)+60)=l
*_i32(a,uint32(b)+56)=l
S= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+48))=b+56
*_i32(a,uint32(b+44))=b+80
*_i32(a,uint32(b+40))=b+60
*_i32(a,uint32(b+36))=b+84
*_i32(a,uint32(b+32))=b- -64
*_i32(a,uint32(b+28))=b+88
*_i32(a,uint32(b+24))=b+104
*_i32(a,uint32(b+20))=b+68
*_i32(a,uint32(b+16))=b+92
*_i32(a,uint32(b)+12)=b+72
*_i32(a,uint32(b)+8)=b+96
*_i32(a,uint32(b)+4)=b+76
*_i32(a,uint32(b))=b+100
T=Fn11538(m,S,9600340,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T== -1{goto c
}
V= *_i32(a,uint32(b)+72)
if V==0{goto h
}
v= *_i32(a,uint32(b)+100)
p= *_i32(a,uint32(b)+76)
X= *_i32(a,uint32(b)+96)
Y= *_i32(a,uint32(b)+92)
w= *_i32(a,uint32(b)+68)
O= *_i64(a,uint32(b)+104)
Z= *_i32(a,uint32(b)+88)
aa= *_i32(a,uint32(b)+64)
ab= *_i32(a,uint32(b)+84)
P=int64(*_u32(a,uint32(b)+60))
ac= *_i32(a,uint32(b)+80)
x= *_i32(a,uint32(b)+56)
d=m.G0
c=d+ -64
m.G0=c
*_i32(a,uint32(c)+56)=w
*_i32(a,uint32(c)+60)=Y
*_i32(a,uint32(c)+52)=Z
*_i32(a,uint32(c)+48)=aa
e=0
*_i32(a,uint32(c)+20)=e
*_u8(a,uint32(c)+15)=uint8(e)
*_i32(a,uint32(c)+8)=e
if p<e{goto i
}
if w<0{goto j
}
if x<0{goto k
}
if 2147483648<=uint64(P){goto l
}
g=Fn593(m,X)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if g==0{goto m
}
i=Fn18029(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if i==0{goto n
}
if g==0{goto o
}
am= *_i32(a,uint32(g)+16)
j=am&983047
p:A=0
*_i32(a,uint32(c)+40)=A
Q=0
*_i64(a,uint32(c)+32)=Q
*_i64(a,uint32(c)+24)=Q
if base.B2i32(1<uint32(j-6))&base.B2i32(2<=uint32(j-65539))==A{goto q
}
r=0
if g==r{goto r
}
ao= *_i32(a,uint32(g))
B=ao
s:if B!=1018{s=r
goto f
}
*_i32(a,uint32(c)+40)=9
*_i64(a,uint32(c)+32)=73014444048
ap=1
*_u8(a,uint32(c)+24)=uint8(ap)
s=r
f:t=0
if base.I32_wrap_i64(O)&1!=0{goto t
}
n=Fn8686(m,v,p,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if n==0{goto u
}
at= *_i32(a,uint32(n)+16)
D=at
k=n
E=n+20
v:au=Fn585(m,g,i,d+-40,d+-4,d+-8,d+-50,d+-12,d+-16,d+-49,ab,base.I32_wrap_i64(P),O,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au== -1{o=t
goto d
}
aw=Fn586(m,g,i,d+-40,d+-56,d+-48,E,D,ac,x)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw== -1{o=t
goto d
}
h= *_i32(a,uint32(c)+8)
F= *_i32(a,uint32(c)+16)
if s!=0{goto w
}
ay=Fn18040(m,i,h+F+20,d+-44)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto x
}
aA= *_i32(a,uint32(c)+20)
G=aA
y:H=F+G
aB=0
*_u8(a,uint32(h+H+20))=uint8(aB)
*_i32(a,uint32(h)+16)=H
o=h
d:aG=int32(*_u8(a,uint32(c)+14))
if aG==1{goto z
}
A:aI=int32(*_u8(a,uint32(c)+15))
if aI==1{goto B
}
C:if k==0{goto e
}
aL=int32(*_u8(a,uint32(k)+4))
if aL&64!=0{goto e
}
aM= *_i32(a,uint32(k))
L=aM-1
*_i32(a,uint32(k))=L
if L!=0{goto e
}
Fn11415(m,k)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e:aO=Fn18027(m,i)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn18030(m,i)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn595(m,g)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f=o
b:m.G0=c- -64
if f!=0{goto D
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=b+112
return
a:return
h:Fn11516(m,2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
i:Fn13880(m,8841695,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=e
goto b
j:Fn13880(m,8841610,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f=e
goto b
k:Fn13880(m,8841652,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=e
goto b
l:Fn13880(m,8841487,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
f=e
goto b
m:y=0
Fn10898(m,y,2,8776033,y)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f=e
goto b
n:Fn595(m,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
z=0
Fn10898(m,z,2,8448912,z)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f=e
goto b
o:j=0
goto p
q: *_i32(a,uint32(c)+40)=9
*_i64(a,uint32(c)+32)=73014444048
an=1
*_u8(a,uint32(c)+24)=uint8(an)
*_u8(a,uint32(c)+26)=uint8(base.B2i32(j==65539))
q=base.B2i32(j==7)
*_u8(a,uint32(c)+27)=uint8(q)
*_u8(a,uint32(c)+28)=uint8(base.B2i32(j==65540))
*_u8(a,uint32(c)+25)=uint8(q)
s=q
goto f
r:B=0
goto s
t:D=p
k=0
E=v
goto v
u:C=0
Fn10898(m,C,2,8452589,C)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn18030(m,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
f=t
goto b
x:Fn492(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u8(a,uint32(h)+4))
if aD&64!=0{goto g
}
aE= *_i32(a,uint32(h))
I=aE-1
*_i32(a,uint32(h))=I
if I!=0{goto g
}
Fn11415(m,h)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g:o=0
goto d
w:G=0
goto y
z:J= *_i32(a,uint32(c)+60)
K= *_i32(a,uint32(c)+56)
if K!=0{goto E
}
F:Fn11415(m,J)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto A
E:base.MemoryFill(m,J,int32(0),K)
goto F
B:aJ= *_i32(a,uint32(c)+52)
Fn11415(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto C
D: *_i32(a,uint32(l1))=f
aS= *_i32(a,uint32(f)+4)
if aS&64!=0{goto G
}
N=262
H: *_i32(a,uint32(l1)+8)=N
goto c
G:N=6
goto H
}
func Fn677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var al,K,p,am,L,r,q,k,d,N,an,x,s,O,P,ao int32
var ap,aq,ar,y,Q,as,at,z,R,t,au,av,A,S,aw,B int32
var C,D,T,U,V,E,W,F,ax,b,c,G,e,ay,az,u int32
var aA,aB,X,aC,aD,H,Y,aE,Z,aF,aa,aG,ab,f,g,ac int32
var h,aH,aI,v,aJ,aK,ad,aL,aM,I,ae,aN,af,aO,ag,aP int32
var ah,aQ,l,i,j,n,aR,aS,ai,aT,aU,J,aj,o,ak,w int32
al= *_i32(a,uint32(l2)+84)
if uint32(l0)<uint32(al){goto h
}
i:am=int32(*_u8(a,uint32(l3)+129))
if am&2!=0{ak=0
goto e
}
return-1
d:return w
e: *_i32(a,uint32(l4))=ak
w=0
goto d
j:L= *_i32(a,uint32(l3)+76)
r=L+p
q= *_i32(a,uint32(K+92))
k=q-p
d= *_i32(a,uint32(l2)+56)
if l1!=0{goto k
}
as=int32(*_u16(a,uint32(l3)+60))
if as!=0{goto l
}
aw= *_i32(a,uint32(l3)+84)
if uint32(aw-d)<uint32(k){goto m
}
B=0
if k==B{F=B
goto f
}
C=r
D=d
T=k
n:U=int32(*_u8(a,uint32(C)))
V=int32(*_u8(a,uint32(D)))
if U==V{goto o
}
F=U-V
f:if F!=0{goto p
}
o=d+k
a:ak=o-d
goto e
h:K=l2+l0<<2
p= *_i32(a,uint32(K)+88)
if p!= -1{goto j
}
goto i
q:if uint32(q)<=uint32(p){o=d
goto a
}
ax= *_i32(a,uint32(l3)+84)
b=r
c=d
r:if uint32(ax)<=uint32(c){w=1
goto d
}
G=c+1
e=int32(*_u8(a,uint32(c)))
if N&524288!=0{goto s
}
aQ=int32(*_u8(a,uint32(b)))
l=G
i=e
j=aQ
n=b+1
b:if i==j{goto g
}
aR=int32(*_u16(a,uint32(int32(uint32(j)>>6)&33554430)+uint32(_consts[2])))
aS=int32(*_u16(a,uint32(aR<<8+10300960+j&127<<1)))
ai=aS*12
aT= *_i32(a,uint32(ai)+uint32(_consts[3]))
if i==aT+j{goto g
}
aU=int32(*_u8(a,uint32(ai)+uint32(_consts[4])))
J=aU<<2+10263536
t:aj= *_i32(a,uint32(J))
if uint32(i)<uint32(aj){goto u
}
if i!=aj{J=J+4
goto t
}
g:if uint32(n)<uint32(q+L){b=n
c=l
goto r
}
o=l
goto a
k:N= *_i32(a,uint32(l3)+128)
if N&655360!=0{goto q
}
if k==0{o=d
goto a
}
an= *_i32(a,uint32(l3)+84)
x=r
s=d
O=p-q
v:if uint32(an)<=uint32(s){w=1
goto d
}
P= *_i32(a,uint32(l3)+40)
ao=int32(*_u8(a,uint32(x)))
ap=int32(*_u8(a,uint32(P+ao)))
aq=int32(*_u8(a,uint32(s)))
ar=int32(*_u8(a,uint32(P+aq)))
if ap!=ar{goto w
}
y=1
Q=O+y
if Q!=0{x=x+y
s=s+y
O=Q
goto v
}
o=d+k
goto a
w:return-1
l:if k==0{o=d
goto a
}
at= *_i32(a,uint32(l3)+84)
z=r
R=p-q
t=d
x:if uint32(at)<=uint32(t){w=1
goto d
}
au=int32(*_u8(a,uint32(z)))
av=int32(*_u8(a,uint32(t)))
if au!=av{goto y
}
A=1
S=R+A
if S!=0{z=z+A
R=S
t=t+A
goto x
}
o=d+k
goto a
y:return-1
m:return 1
o:E=1
W=T-E
if W!=0{C=C+E
D=D+E
T=W
goto n
}
F=B
goto f
p:return-1
s:if uint32(e)<192{f=e
g=G
goto c
}
if e&32==0{goto z
}
az=int32(*_u8(a,uint32(G)))
u=az&63
if e&16==0{goto A
}
if e&8==0{goto B
}
aD=int32(*_u8(a,uint32(c)+4))
H=63
Y=aD&H
aE=int32(*_u8(a,uint32(c)+3))
Z=aE&H
aF=int32(*_u8(a,uint32(c)+2))
aa=aF&H
if e&4==0{goto C
}
aG=int32(*_u8(a,uint32(c)+5))
ab=6
f=aG&63|(e<<30&1073741824|u<<24|aa<<18|Z<<12|Y<<(uint(ab)%32))
g=c+ab
c:ac=b+1
h=int32(*_u8(a,uint32(b)))
if uint32(h)<192{l=g
i=f
j=h
n=ac
goto b
}
if h&32==0{goto D
}
aI=int32(*_u8(a,uint32(ac)))
v=aI&63
if h&16==0{goto E
}
if h&8==0{goto F
}
aM=int32(*_u8(a,uint32(b)+4))
I=63
ae=aM&I
aN=int32(*_u8(a,uint32(b)+3))
af=aN&I
aO=int32(*_u8(a,uint32(b)+2))
ag=aO&I
if h&4==0{goto G
}
aP=int32(*_u8(a,uint32(b)+5))
ah=6
l=g
i=f
j=aP&63|(h<<30&1073741824|v<<24|ag<<18|af<<12|ae<<(uint(ah)%32))
n=b+ah
goto b
z:ay=int32(*_u8(a,uint32(c)+1))
f=e<<6&1984|ay&63
g=c+2
goto c
A:aA=int32(*_u8(a,uint32(c)+2))
f=aA&63|(e<<12&61440|u<<6)
g=c+3
goto c
B:aB=int32(*_u8(a,uint32(c)+3))
X=63
aC=int32(*_u8(a,uint32(c)+2))
f=aB&X|(e<<18&1835008|u<<12|aC&X<<6)
g=c+4
goto c
C:f=e<<24&50331648|u<<18|aa<<12|Z<<6|Y
g=c+5
goto c
D:aH=int32(*_u8(a,uint32(b)+1))
l=g
i=f
j=h<<6&1984|aH&63
n=b+2
goto b
E:aJ=int32(*_u8(a,uint32(b)+2))
l=g
i=f
j=aJ&63|(h<<12&61440|v<<6)
n=b+3
goto b
F:aK=int32(*_u8(a,uint32(b)+3))
ad=63
aL=int32(*_u8(a,uint32(b)+2))
l=g
i=f
j=aK&ad|(h<<18&1835008|v<<12|aL&ad<<6)
n=b+4
goto b
G:l=g
i=f
j=h<<24&50331648|v<<18|ag<<12|af<<6|ae
n=b+5
goto b
u:return-1
}
func Fn1175(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,aw,J,ax,l,ay,n,f,az,v,o,aA,K,aB,w,x int32
var L,N,O,p,P,q,Q,aC,e,R,aD,g,y,h,aE,aF int32
var S,aG,T,i,aH,aI,U,aJ,V,W,b,aK,c,aL,aM,X int32
var aN,aO,aP,Y,r,Z,aa,aQ,ab,ac,ad,aR,d,ae,z,A int32
var af,ag,s,aS,aT,aU,aV,aW,aX,ah,aY,aZ,ai,aj,a0,B int32
var a1,a2,ak,a3,a4,al,a5,am,an,ao,C,a6,a7,j,ap,D int32
var t,a8,a9,ba,aq,E,k,bb,bc,ar,bd,be,F,bf,bg,bh int32
var bi,bj,bk,as,bl,bm,bn,G,bo,H,bp,bq,br,u,bs,bt int32
var at,bu,bv,au,bw,av,bx,by,bz,bA,bB int32
_,_,_,_,_,_=aT,aW,a6,bm,bu,bx
I=0
aw= *_i32(a,uint32(l0)+28)
if aw!=1{goto r
}
n=l0+48
f= *(*int32)(unsafe.Add(a,_consts[5]))
az=int32(*_u8(a,uint32(l0)+56))
if az==8{goto s
}
F=f
t:if F==0{goto u
}
bg= *_i32(a,uint32(F)+4)
Fn11503(m,3,1,bg+20,0,n)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
return
r:J=1
Fn11502(m,J,J)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
l=0
Fn11503(m,1,l,l,l,l)
a=m.M
ay=m.ExcPending
if ay==0{return
}
a:return
v:bi=int32(*_u8(a,uint32(e-472)))
if bi==0{goto h
}
bj= *(*int32)(unsafe.Add(a,_consts[6]))
bk= *(*int32)(unsafe.Add(a,_consts[7]))
as=Fn13506(m,e-480,0,bj,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if as==0{goto h
}
bm=Fn11223(m,as)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
h:G= *_i32(a,uint32(g))
bo= *_i32(a,uint32(G)+32)
switch bo-1{case 0:goto w
default:case 3:goto x
}
d:au= *_i32(a,uint32(e-492))
bw= *_i32(a,uint32(au)+32)
if bw!=1{goto i
}
av= *_i32(a,uint32(au)+20)
if av==0{goto i
}
bx=Fn37926(m,av)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
i:bz= *_i32(a,uint32(g))
bA= *_i32(a,uint32(bz)+32)
if bA==4{goto y
}
*_i32(a,uint32(l1)+8)=3
return
s:v= *_i32(a,uint32(n))
if f==0{e=v
goto j
}
o= *_i32(a,uint32(v)+16)
if o==f{e=v
goto j
}
aA=int32(*_u8(a,uint32(f)+16))
if aA&1!=0{goto z
}
O=o
A:p= *_i32(a,uint32(O)+8)
P=base.B2i32(p==f)
if p==f{q=P
goto e
}
if p!=0{O=p
goto A
}
q=P
e:Q=q
B:if Q==0{goto C
}
aC= *_i32(a,uint32(n))
e=aC
j:R=e-504
Fn1136(m,R,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
g=e-496
y= *_i32(a,uint32(g))
h= *_i32(a,uint32(y)+24)
if h!=0{goto D
}
E: *_i32(a,uint32(y)+28)=0
T=e-316
i= *_i32(a,uint32(T))
if i!=0{goto F
}
G:V=0
base.MemoryFill(m,e-312,V,int32(257))
W=e-52
*_i32(a,uint32(W))=V
b= *_i32(a,uint32(R))
aK=m.G0
c=aK-48
m.G0=c
*_i64(a,uint32(c)+32)=0
aL=Fn24343(m,c+32,b,7,c+28)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if b==0{goto k
}
if aL==0{goto k
}
X= *_i32(a,uint32(b)+288)
if X!=0{goto H
}
I: *_i32(a,uint32(b)+1620)=0
aO= *_i32(a,uint32(b)+20)
if aO!=0{goto J
}
Y= *_i32(a,uint32(b)+16)
if Y!=0{goto K
}
L:ab= *_i32(a,uint32(b)+44)
if ab!=0{d=ab
goto l
}
ac=3
ad=Fn24739(m,16,1,ac,7,ac)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ad!=0{d=ad
goto l
}
j=27
b: *_i32(a,uint32(c)+28)=j
k:ap=c+32
D=int32(*_u16(a,uint32(ap)+4))
if D==0{goto c
}
t= *_i32(a,uint32(ap))
if t==0{goto c
}
a8= *_i32(a,uint32(t))
if a8!= -1059136595{goto c
}
a9=int32(*_u16(a,uint32(t)+24))
if uint32(a9)<uint32(D){goto c
}
ba=D-1
*_u16(a,uint32(t)+24)=uint16(ba)
c:aq= *_i32(a,uint32(c)+28)
m.G0=c+48
*_i32(a,uint32(W))=aq
if aq==0{goto v
}
E= *_i32(a,uint32(g))
k= *_i32(a,uint32(E)+24)
if k!=0{goto M
}
N: *_i32(a,uint32(E)+28)=0
*_i32(a,uint32(l1)+8)=2
return
C:be= *(*int32)(unsafe.Add(a,_consts[5]))
F=be
goto t
z:K= *_i32(a,uint32(o)+312)
if K==0{goto O
}
aB= *_i32(a,uint32(o)+328)
w=aB
x=K-1
P:L= *_i32(a,uint32(w))
N=base.B2i32(L==f)
if L==f{q=N
goto e
}
if x!=0{w=w+4
x=x-1
goto P
}
q=N
goto e
O:Q=0
goto B
D:aE=int32(*_u8(a,uint32(h)+4))
if aE&64!=0{goto m
}
aF= *_i32(a,uint32(h))
S=aF-1
*_i32(a,uint32(h))=S
if S!=0{goto m
}
Fn11415(m,h)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
m: *_i32(a,uint32(y)+24)=0
goto E
F:aH=int32(*_u8(a,uint32(i)+4))
if aH&64!=0{goto n
}
aI= *_i32(a,uint32(i))
U=aI-1
*_i32(a,uint32(i))=U
if U!=0{goto n
}
Fn11415(m,i)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
n: *_i32(a,uint32(T))=0
goto G
H:aN=0
*_u8(a,uint32(X))=uint8(aN)
goto I
J:Fn24486(m,b,8948600,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
j=2
goto b
K:r= *_i32(a,uint32(b)+16)
if r==0{goto f
}
Z= *_i32(a,uint32(r)+444)
if Z==0{goto f
}
aa=Z-1
*_i32(a,uint32(r)+444)=aa
if aa!=0{goto f
}
*_i32(a,uint32(r)+8)=0
f: *_i32(a,uint32(b)+16)=0
Fn24421(m,b,Y,1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto L
l:if d==0{s=I
goto g
}
ae=int32(*_u16(a,uint32(d)+84))
if ae==0{s=I
goto g
}
z=ae-1
A=d+86
Q:af=int32(*_u16(a,uint32(A)))
ag=base.B2i32(16383<uint32(af))
if 16383<uint32(af){s=ag
goto g
}
if z!=0{z=z-1
A=A+2
goto Q
}
s=ag
g:if s!=0{goto R
}
aS= *_i32(a,uint32(b)+1036)
*_i32(a,uint32(c)+16)=aS
aT=Fn24763(m,d,6,c+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(b)+1072)
*_i32(a,uint32(c))=int32(uint32(aV)>>10)&1
aW=Fn24763(m,d,21,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+44)=0
ah=Fn24740(m,d,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if ah!=0{goto S
}
*_i32(a,uint32(b)+44)=d
*_i32(a,uint32(c)+44)=0
aj=Fn24757(m,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aj==0{goto o
}
am=aj
T:if am==3{goto U
}
an=43
V:C=an
p:a6=Fn24747(m,d,b)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
j=C
goto b
R:j=93
goto b
S:Fn24741(m,d)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if ah==3{goto W
}
ai=2
X:j=ai
goto b
W:ai=27
goto X
Y:if B==3{goto Z
}
ao=43
aa:C=ao
goto p
o:B=Fn24759(m,d,c+44)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(c)+44)
if B|a2==0{goto ab
}
if B!=0{goto Y
}
ac: *_i32(a,uint32(c)+44)=0
al=Fn24757(m,d)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if al==0{goto o
}
am=al
goto T
ab:ak=Fn24761(m,d,c+40)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if ak==0{goto ac
}
a4= *_i32(a,uint32(ak)+8)
C=a4
goto p
U:an=27
goto V
Z:ao=27
goto aa
M:bb=int32(*_u8(a,uint32(k)+4))
if bb&64!=0{goto q
}
bc= *_i32(a,uint32(k))
ar=bc-1
*_i32(a,uint32(k))=ar
if ar!=0{goto q
}
Fn11415(m,k)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
q: *_i32(a,uint32(E)+24)=0
goto N
u:Fn11503(m,9,1,0,18,n)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
return
w:at= *_i32(a,uint32(G)+20)
if at==0{goto d
}
bu=Fn37926(m,at)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto d
x:H= *_i32(a,uint32(G)+24)
if H==0{goto d
}
bp= *_i32(a,uint32(H)+16)
bq=0
*_u8(a,uint32(H+bp)+20)=uint8(bq)
br= *_i32(a,uint32(g))
u= *_i32(a,uint32(br)+24)
*_i32(a,uint32(l1))=u
bs=int32(*_u8(a,uint32(u)+4))
if bs&64==0{bt= *_i32(a,uint32(u))
*_i32(a,uint32(u))=bt+1
*_i32(a,uint32(l1)+8)=262
return
}
*_i32(a,uint32(l1)+8)=6
return
y: *_i32(a,uint32(l1)+8)=6
bB= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(l1))=bB
return
}
func Fn2362(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,as,h,at,t,C,x,au,n,D,i,d,E,F,G,H int32
var I,av,P,y,z,J,aw,Q,K,ax,o,p,j,f,R,S int32
var ay,T,az,U,V,q,e,k,u,aA,L,aB,W,X,r,s int32
var N,Y,Z,A,v,aa,O,ab,ac,ad,B,ae,af,ag,ah,ai int32
var aj,ak,g,w,aC,aD,al,aE,aF,l,am,aG,aH,an,aI,aJ int32
var ao,ap,aK,aL,aM,aq,c int32
var ar int64
b=0
as=m.G0
h=as-16
m.G0=h
at=Fn37982(m,l0,58,l1)
a=m.M
if at==b{goto m
}
t=Fn37982(m,l0,46,l1)
a=m.M
if t!=0{goto n
}
U=l1
V=0
o:q=l0+U
e=V
k=l0
u= -1
p:if uint32(q)<=uint32(k){goto q
}
aA=int32(*_u8(a,uint32(k)))
if aA!=58{goto r
}
L=k+1
if uint32(q)<=uint32(L){c=b
goto a
}
aB=int32(*_u8(a,uint32(L)))
if aB==58{goto s
}
if l0==k{c=b
goto a
}
r=e
s=L
N=u
e:if uint32(q)<=uint32(s){goto t
}
Y=q-s
Z=0
A=Z
v=Z
u:aa=A+s
O=int32(*_u8(a,uint32(aa)))
ab=(O-48)&255
if uint32(ab)<=9{goto v
}
ac=(O-97)&255
if uint32(ac)<=5{goto w
}
ad=(O-65)&255
if 5<uint32(ad){af=A
ag=v
ah=aa
goto x
}
B=ad+v<<4+10
f:ae=A+1
if Y!=ae{A=ae
v=B
goto u
}
af=Y
ag=B
ah=q
x:ai=ag
aj=ah
ak=base.B2i32(uint32(af-5)<4294967292)
y:if l2==0{goto g
}
if 7<r{goto g
}
*_i32(a,uint32(l2+r<<2))=ai
g:if ak|base.B2i32(7<r)==0{e=r+1
k=aj
u=N
goto p
}
c=b
a:m.G0=h+16
return c
m:c=b
goto a
n:if uint32(t)<=uint32(l0){n=t
goto h
}
C=t
z:x=C-1
au=int32(*_u8(a,uint32(x)))
if au==58{n=C
goto h
}
if uint32(l0)<uint32(x){C=x
goto z
}
n=x
h:D=n-l0
i=n+(l1-D)
d=n
E=b
A:if uint32(i)<=uint32(d){goto B
}
F=int32(*_u8(a,uint32(d)))
if uint32((F-58)&255)<246{goto C
}
G=(F-48)&255
H=i-d
if H==1{goto D
}
I=d+1
av=int32(*_u8(a,uint32(d)+1))
P=(av-48)&255
if 9<uint32(P){goto E
}
y=G*10+P
if 255<uint32(y){c=b
goto a
}
z=1
if H==2{goto F
}
J=d+2
aw=int32(*_u8(a,uint32(d)+2))
Q=(aw-48)&255
if 9<uint32(Q){goto G
}
K=y*10+Q
if 255<uint32(K){c=b
goto a
}
if H==3{goto H
}
ax=int32(*_u8(a,uint32(d)+3))
if uint32((ax-48)&255)<10{c=b
goto a
}
o=J
p=z
j=K
f=d+3
c:if F&255!=48{goto i
}
R=0
if(base.B2i32(j!=R)|p)&1==R{goto i
}
c=b
goto a
I:if uint32(D)<2{goto J
}
if i!=f{c=b
goto a
}
T=2
az=int32(*_u8(a,uint32(n-T)))
U=D-base.B2i32(az!=58)
V=T
goto o
B:c=b
goto a
C:c=b
goto a
D:o=d
p=0
j=G
f=i
goto c
E:o=d
p=0
j=G
f=I
goto c
F:o=I
p=z
j=y
f=i
goto c
G:o=I
p=z
j=y
f=J
goto c
H:o=J
p=z
j=K
f=i
goto c
i: *_i32(a,uint32(E+h))=j
S=E+4
if S==16{goto I
}
if uint32(i)<=uint32(f){goto K
}
ay=int32(*_u8(a,uint32(f)))
if ay==46{d=o+2
E=S
goto A
}
c=b
goto a
K:c=b
goto a
J:c=b
goto a
j:if l2==0{goto k
}
if t==0{goto k
}
ar=0
*_i64(a,uint32(l2)+8)=ar
*_i64(a,uint32(l2))=ar
*_i64(a,uint32(l2)+16)=281470681743360
aC= *_i32(a,uint32(h)+4)
aD= *_i32(a,uint32(h))
al=8
*_i32(a,uint32(l2)+24)=aC+aD<<(uint(al)%32)
aE= *_i32(a,uint32(h)+12)
aF= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l2)+28)=aE+aF<<(uint(al)%32)
d:c=base.B2i32(g==8)|base.B2i32(0<=w)
goto a
L:if 7<e{c=b
goto a
}
g=W
w=e
goto j
q:g=e
w=u
goto j
r:r=e
s=k
N=u
goto e
s:if 0<=u{c=b
goto a
}
if l2==0{goto l
}
if 7<e{goto l
}
*_i32(a,uint32(l2+e<<2))= -1
l:W=e+1
X=k+2
if X==q{goto L
}
r=W
s=X
N=e
goto e
t:ai=0
aj=s
ak=1
goto y
v:B=v<<4|ab
goto f
w:B=ac+v<<4+10
goto f
k:if l2==0{goto d
}
if w<0{goto d
}
l=w-g+8
if 7<=uint32(l){goto b
}
am=l2+g<<2
aG= *_i32(a,uint32(am-4))
*_i32(a,uint32(l2)+28)=aG
if l==6{goto b
}
aH= *_i32(a,uint32(am-8))
*_i32(a,uint32(l2)+24)=aH
if 4<uint32(l){goto b
}
an=l2+g<<2
aI= *_i32(a,uint32(an-12))
*_i32(a,uint32(l2)+20)=aI
if l==4{goto b
}
aJ= *_i32(a,uint32(an-16))
*_i32(a,uint32(l2)+16)=aJ
if 2<uint32(l){goto b
}
ao=2
ap=l2+g<<(uint(ao)%32)
aK= *_i32(a,uint32(ap-20))
*_i32(a,uint32(l2)+12)=aK
if l==ao{goto b
}
aL= *_i32(a,uint32(ap-24))
*_i32(a,uint32(l2)+8)=aL
if l!=0{goto b
}
aM= *_i32(a,uint32(l2+g<<2-28))
*_i32(a,uint32(l2)+4)=aM
b:aq=36-g<<2
if aq==0{goto d
}
base.MemoryFill(m,l2+w<<2,int32(0),aq)
goto d
}
func Fn3198(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,cW,d,bp,cX,bq,cY,aw,cZ,c0,br,bs,c1,bt,bu,bv int32
var bw,c2,bx,c3,e,ax,c4,Y,am,c5,c6,c7,c8,by,c9,bz int32
var bA,ay,B,bB,Z,C,bC,bD,da,az,aA,db,bE,aB,T,an int32
var aC,bF,aD,dc,bG,dd,aE,aF,t,D,E,bH,bI,ao,de,aG int32
var bJ,df,dg,dh,U,bK,bL,bM,bN,ap,aq,aH,aI,u,F,bO int32
var bP,di,aJ,aK,dj,bQ,aL,bR,aa,ab,G,bS,aM,dk,bT,dl int32
var aN,bU,f,j,k,v,bV,H,bW,bX,dm,aO,aP,dn,bY,aQ int32
var bZ,ac,ad,I,b0,aR,do,b1,dp,aS,b2,g,l,n,b3,b4 int32
var b5,dq,aT,aU,dr,b6,b7,b8,ds,dt,aV,b9,du,dv,aW,aX int32
var ca,J,aY,b,dw,dx,dy,dz,dA,dB,dC,dD,cb,w,dE,cc int32
var dF,dG,aZ,V,cd,dH,ae,af,dI,dJ,dK,dL,ce,dM,cf,cg int32
var a0,K,ch,ag,L,ci,cj,dN,a1,a2,dO,ck,a3,W,ar,a4 int32
var cl,a5,dP,cm,dQ,a6,a7,x,N,O,cn,co,as,dR,a8,cp int32
var cq,dS,dT,X,cr,cs,ct,cu,at,au,a9,ba,y,P,cv,cw int32
var dU,bb,bc,dV,cx,bd,cy,ah,ai,Q,cz,be,dW,cA,dX,bf int32
var cB,h,o,p,z,cC,R,cD,cE,dY,bg,bh,dZ,cF,bi,cG int32
var aj,ak,S,cH,bj,d0,cI,d1,bk,cJ,i,q,r,cK,cL,cM int32
var d2,bl,av,d3,cN,cO,cP,d4,d5,bm,cQ,d6,cR,d7,bn,bo int32
var cS,cT,d8,s,c,d9,ea,eb,ec,ed,ee,ef,eg,cU,A,eh int32
var ei,ej,ek,cV int32
al=0
cW=m.G0
d=cW-48
m.G0=d
*_i32(a,uint32(d)+44)=al
bp=1
cX= *_i32(a,uint32(l0)+28)
if cX!=bp{goto W
}
aw=l0+48
cZ=int32(*_u8(a,uint32(l0)+56))
if cZ==6{goto X
}
br=1
bs=Fn11520(m,aw,br)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if bs!=0{bx=bs
goto q
}
bt=aw
bu=br
bv=9
bw=4
Y:Fn11503(m,bv,bu,0,bw,bt)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
l:m.G0=d+48
return
q:Fn3096(m,0)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
e=bx+20
ax=0
c4=m.G0
Y=c4+ -64
m.G0=Y
am=d+44
c5=Fn35060(m,am)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
if c5==0{J=ax
goto i
}
if e==0{goto Z
}
c7=int32(*_u8(a,uint32(e)))
if c7==0{J=ax
goto i
}
c8= *(*int32)(unsafe.Add(a,_consts[9]))
by=int32(*_u16(a,uint32(c8)))
if by!=0{goto aa
}
aG=e
ab:bJ= *(*int32)(unsafe.Add(a,_consts[10]))
df= *(*int32)(unsafe.Add(a,_consts[11]))
dg= *(*int32)(unsafe.Add(a,_consts[12]))
dh= *(*int32)(unsafe.Add(a,_consts[13]))
U=int32(uint32(bJ)>>1)
bK=bJ
bL=al
ac:bM=int32(*_u16(a,uint32(dg+U<<1)))
if by==0{goto ad
}
dq=Fn37990(m,aG,dh+bM<<1)
a=m.M
aT=dq
ae:if aT<0{aW=U
aX=bL
goto r
}
if aT!=0{aW=bK
aX=U
goto r
}
aU=0
dr= *(*int32)(unsafe.Add(a,_consts[14]))
b6=int32(*_i16(a,uint32(dr+U<<1)))
if b6<aU{goto af
}
ag:b7= *(*int32)(unsafe.Add(a,_consts[15]))
b8=b6&4095
if uint32(b7)<=uint32(b8){J=aU
goto i
}
ds= *(*int32)(unsafe.Add(a,_consts[16]))
dt= *(*int32)(unsafe.Add(a,_consts[17]))
aV=1
b9=int32(*_u16(a,uint32(ds+(dt-aV)*b7<<(uint(aV)%32)+b8<<(uint(aV)%32))))
if b9==0{J=aU
goto i
}
du= *(*int32)(unsafe.Add(a,_consts[18]))
dv=int32(*_u16(a,uint32(du+b9<<1)))
J=dv
i:m.G0=Y- -64
aY=J&65535
b= *_i32(a,uint32(d)+44)
if 0<b{goto ah
}
cc=Fn13257(m,aY)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=cc
Fn13263(m,cc)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
if aY==0{goto l
}
aZ=0
ai:V=0
*_i32(a,uint32(d)+44)=V
cd=aZ&65535
dH=m.G0
ae=dH+ -64
m.G0=ae
af=d+44
dI=Fn35060(m,af)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
if dI==0{s=V
goto f
}
if e==0{goto aj
}
dK=int32(*_u8(a,uint32(e)))
if dK==0{s=V
goto f
}
dL= *(*int32)(unsafe.Add(a,_consts[9]))
ce=int32(*_u16(a,uint32(dL)))
if ce!=0{goto ak
}
a8=e
al:cp= *(*int32)(unsafe.Add(a,_consts[10]))
cq= *(*int32)(unsafe.Add(a,_consts[11]))
dS= *(*int32)(unsafe.Add(a,_consts[12]))
dT= *(*int32)(unsafe.Add(a,_consts[13]))
X=int32(uint32(cp)>>1)
cr=V
cs=cp
am:ct=int32(*_u16(a,uint32(dS+X<<1)))
if ce==0{goto an
}
d2=Fn37990(m,a8,dT+ct<<1)
a=m.M
bl=d2
ao:if bl<0{bn=X
bo=cr
goto s
}
if bl!=0{bn=cs
bo=X
goto s
}
av=0
d3= *(*int32)(unsafe.Add(a,_consts[14]))
cN=int32(*_i16(a,uint32(d3+X<<1)))
if cN<av{goto ap
}
aq:cO= *(*int32)(unsafe.Add(a,_consts[15]))
cP=cN&4095
if uint32(cO)<=uint32(cP){s=av
goto f
}
d4= *(*int32)(unsafe.Add(a,_consts[16]))
d5= *(*int32)(unsafe.Add(a,_consts[17]))
bm=1
cQ=int32(*_u16(a,uint32(d4+(d5-bm)*cO<<(uint(bm)%32)+cP<<(uint(bm)%32))))
if cQ==0{s=av
goto f
}
d6= *(*int32)(unsafe.Add(a,_consts[18]))
cR=d6+cQ<<1
d7=int32(*_u16(a,uint32(cR)))
if uint32(cd)<uint32(d7){goto ar
}
*_i32(a,uint32(af))=8
s=av
f:m.G0=ae- -64
c= *_i32(a,uint32(d)+44)
if 0<c{goto as
}
Fn11571(m,l1,s)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
cV=aZ+1
if uint32(cV&65535)<uint32(aY){aZ=cV
goto ai
}
goto l
W:bq=1
Fn11502(m,bq,bq)
a=m.M
cY=m.ExcPending
if cY==0{bt=al
bu=al
bv=bp
bw=0
goto Y
}
a:return
X:c0= *_i32(a,uint32(aw))
bx=c0
goto q
Z: *_i32(a,uint32(am))=1
J=ax
goto i
t:J=0
goto i
aa:c9=Fn37997(m,e)
a=m.M
if 60<=uint32(c9){goto at
}
bz=0
bA=int32(*_u8(a,uint32(e)))
if bA==bz{ao=Y
goto m
}
ay=e
B=bA
bB=bz
Z=Y
au:C=ay+1
if base.I32_extend8_s(B)<0{goto u
}
bC=1
bD=int32(*_u8(a,uint32(B&255)+uint32(_consts[19])))
switch bD{case 0:goto u
case 1:goto av
case 2:t=C
D=B
E=bC
goto j
default:}
t=C
D=bD
E=0
j: *_u8(a,uint32(Z))=uint8(D)
bH=Z+1
bI=int32(*_u8(a,uint32(t)))
if bI!=0{ay=t
B=bI
bB=E
Z=bH
goto au
}
ao=bH
m:de=0
*_u8(a,uint32(ao))=uint8(de)
aG=Y
goto ab
at: *_i32(a,uint32(am))=15
goto t
n:t=T
D=an
E=aF
goto j
aw:aF=1
goto n
v:if aB&255==0{ao=Z
goto m
}
T=ay+2
an=aB
ax:if base.I32_extend8_s(an)<0{goto w
}
aC=0
bF=int32(*_u8(a,uint32(an&255)+uint32(_consts[19])))
switch bF{case 0:goto w
case 1:goto ay
case 2:goto aw
default:t=T
D=bF
E=aC
goto j
}
av:if bB&255!=0{t=C
D=B
E=bC
goto j
}
az=0
aA=int32(*_i8(a,uint32(C)))
if aA<az{t=C
D=B
E=az
goto j
}
db=int32(*_u8(a,uint32(aA)+uint32(_consts[19])))
bE=1
if uint32(bE)<uint32((db-bE)&255){t=C
D=B
E=az
goto j
}
aB=aA
goto v
u:da=int32(*_u8(a,uint32(C)))
aB=da
goto v
az:ao=Z
goto m
x:if aE&255!=0{T=T+1
an=aE
goto ax
}
goto az
w:dd=int32(*_u8(a,uint32(T)))
aE=dd
goto x
ay:aD=int32(*_i8(a,uint32(T)))
if aD<0{aF=aC
goto n
}
dc=int32(*_u8(a,uint32(aD)+uint32(_consts[19])))
bG=1
if uint32((dc-bG)&255)<=uint32(bG){aE=aD
goto x
}
aF=aC
goto n
ad:bN=0
ap=aG
aq=df+bM<<1
aH=bN
aI=bN
aA:u=ap+1
F=int32(*_i8(a,uint32(ap)))
if F==0{goto aB
}
if F<0{goto y
}
bO=1
bP=int32(*_u8(a,uint32(F)+uint32(_consts[19])))
switch bP{case 0:goto y
case 1:goto aC
case 2:f=F
j=u
k=bO
goto b
default:}
f=bP
j=u
k=0
b:v=aq+1
bV=0
H=int32(*_i8(a,uint32(aq)))
if H==bV{goto aD
}
if H<0{goto z
}
bW=1
bX=int32(*_u8(a,uint32(H)+uint32(_consts[19])))
switch bX{case 0:goto z
case 1:goto aE
case 2:g=H
l=v
n=bW
goto c
default:}
g=bX
l=v
n=0
c:if(g|f)&255!=0{goto aF
}
b5=bV
aG:aT=b5
goto ae
aB:f=0
j=u
k=aH
goto b
A:f=ab
j=G
k=aa
goto b
aH:f=ab
j=G
k=1
goto b
B:bR=ap+2
aa=0
if aL&255==aa{goto aI
}
ab=aL
G=bR
aJ:if base.I32_extend8_s(ab)<0{goto C
}
bS=int32(*_u8(a,uint32(ab&255)+uint32(_consts[19])))
switch bS{case 0:goto C
case 1:goto aK
case 2:goto aH
default:f=bS
j=G
k=aa
goto b
}
aC:if aH&255!=0{f=F
j=u
k=bO
goto b
}
aJ=0
aK=int32(*_i8(a,uint32(u)))
if aK<aJ{f=F
j=u
k=aJ
goto b
}
dj=int32(*_u8(a,uint32(aK)+uint32(_consts[19])))
bQ=1
if uint32(bQ)<uint32((dj-bQ)&255){f=F
j=u
k=aJ
goto b
}
aL=aK
goto B
y:di=int32(*_u8(a,uint32(u)))
aL=di
goto B
aI:f=0
j=bR
k=aa
goto b
aL:f=0
j=bU
k=aa
goto b
D:bU=G+1
if aN&255!=0{ab=aN
G=bU
goto aJ
}
goto aL
C:dl=int32(*_u8(a,uint32(G)))
aN=dl
goto D
aK:aM=int32(*_i8(a,uint32(G)))
if aM<0{goto A
}
dk=int32(*_u8(a,uint32(aM)+uint32(_consts[19])))
bT=1
if uint32(bT)<uint32((dk-bT)&255){goto A
}
aN=aM
goto D
aD:g=0
l=v
n=aI
goto c
E:g=ad
l=I
n=ac
goto c
aM:g=ad
l=I
n=1
goto c
F:bZ=aq+2
ac=0
if aQ&255==ac{goto aN
}
ad=aQ
I=bZ
aO:if base.I32_extend8_s(ad)<0{goto G
}
b0=int32(*_u8(a,uint32(ad&255)+uint32(_consts[19])))
switch b0{case 0:goto G
case 1:goto aP
case 2:goto aM
default:g=b0
l=I
n=ac
goto c
}
aE:if aI&255!=0{g=H
l=v
n=bW
goto c
}
aO=0
aP=int32(*_i8(a,uint32(v)))
if aP<aO{g=H
l=v
n=aO
goto c
}
dn=int32(*_u8(a,uint32(aP)+uint32(_consts[19])))
bY=1
if uint32(bY)<uint32((dn-bY)&255){g=H
l=v
n=aO
goto c
}
aQ=aP
goto F
z:dm=int32(*_u8(a,uint32(v)))
aQ=dm
goto F
aN:g=0
l=bZ
n=ac
goto c
aQ:g=0
l=b2
n=ac
goto c
H:b2=I+1
if aS&255!=0{ad=aS
I=b2
goto aO
}
goto aQ
G:dp=int32(*_u8(a,uint32(I)))
aS=dp
goto H
aP:aR=int32(*_i8(a,uint32(I)))
if aR<0{goto E
}
do=int32(*_u8(a,uint32(aR)+uint32(_consts[19])))
b1=1
if uint32(b1)<uint32((do-b1)&255){goto E
}
aS=aR
goto H
aF:b3=255
b4=f&b3-g&b3
if b4==0{ap=j
aq=l
aH=k
aI=n
goto aA
}
b5=b4
goto aG
r:ca=int32(uint32(aW+aX)>>1)
if U!=ca{U=ca
bK=aW
bL=aX
goto ac
}
goto t
af: *_i32(a,uint32(am))= -122
goto ag
ah:if uint32(b)<=31{goto aR
}
if uint32(b+128)<=8{goto aS
}
if uint32(b-65536)<=34{goto aT
}
if uint32(b-65792)<=32{goto aU
}
if uint32(b-66048)<=13{goto aV
}
if uint32(b-66304)<=21{goto aW
}
if uint32(b-66560)<=8{goto aX
}
if b&-2==66816{goto aY
}
cb=9160398
aZ:w=cb
g: *_i32(a,uint32(d)+24)=w
*_i64(a,uint32(d)+16)=base.I64_extend_i32_u(b)
Fn3176(m,0,b,8628445,d+16)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto l
aR:dw= *_i32(a,uint32(b<<2)+uint32(_consts[20]))
w=dw
goto g
aS:dx= *_i32(a,uint32(b<<2)+uint32(_consts[21]))
w=dx
goto g
aT:dy= *_i32(a,uint32(b<<2)+uint32(_consts[22]))
w=dy
goto g
aU:dz= *_i32(a,uint32(b<<2)+uint32(_consts[23]))
w=dz
goto g
aV:dA= *_i32(a,uint32(b<<2)+uint32(_consts[24]))
w=dA
goto g
aW:dB= *_i32(a,uint32(b<<2)+uint32(_consts[25]))
w=dB
goto g
aX:dC= *_i32(a,uint32(b<<2)+uint32(_consts[26]))
w=dC
goto g
aY:dD= *_i32(a,uint32(b<<2)+uint32(_consts[27]))
cb=dD
goto aZ
aj: *_i32(a,uint32(af))=1
s=V
goto f
ak:dM=Fn37997(m,e)
a=m.M
if 60<=uint32(dM){goto a0
}
cf=0
cg=int32(*_u8(a,uint32(e)))
if cg==cf{as=ae
goto o
}
a0=e
K=cg
ch=cf
ag=ae
a1:L=a0+1
if base.I32_extend8_s(K)<0{goto I
}
ci=1
cj=int32(*_u8(a,uint32(K&255)+uint32(_consts[19])))
switch cj{case 0:goto I
case 1:goto a2
case 2:x=L
N=K
O=ci
goto k
default:}
x=L
N=cj
O=0
k: *_u8(a,uint32(ag))=uint8(N)
cn=ag+1
co=int32(*_u8(a,uint32(x)))
if co!=0{a0=x
K=co
ch=O
ag=cn
goto a1
}
as=cn
o:dR=0
*_u8(a,uint32(as))=uint8(dR)
a8=ae
goto al
a0: *_i32(a,uint32(af))=15
s=V
goto f
p:x=W
N=ar
O=a7
goto k
a3:a7=1
goto p
J:if a3&255==0{as=ag
goto o
}
W=a0+2
ar=a3
a4:if base.I32_extend8_s(ar)<0{goto K
}
a4=0
cl=int32(*_u8(a,uint32(ar&255)+uint32(_consts[19])))
switch cl{case 0:goto K
case 1:goto a5
case 2:goto a3
default:x=W
N=cl
O=a4
goto k
}
a2:if ch&255!=0{x=L
N=K
O=ci
goto k
}
a1=0
a2=int32(*_i8(a,uint32(L)))
if a2<a1{x=L
N=K
O=a1
goto k
}
dO=int32(*_u8(a,uint32(a2)+uint32(_consts[19])))
ck=1
if uint32(ck)<uint32((dO-ck)&255){x=L
N=K
O=a1
goto k
}
a3=a2
goto J
I:dN=int32(*_u8(a,uint32(L)))
a3=dN
goto J
a6:as=ag
goto o
L:if a6&255!=0{W=W+1
ar=a6
goto a4
}
goto a6
K:dQ=int32(*_u8(a,uint32(W)))
a6=dQ
goto L
a5:a5=int32(*_i8(a,uint32(W)))
if a5<0{a7=a4
goto p
}
dP=int32(*_u8(a,uint32(a5)+uint32(_consts[19])))
cm=1
if uint32((dP-cm)&255)<=uint32(cm){a6=a5
goto L
}
a7=a4
goto p
ar:cT=1
d8=int32(*_u16(a,uint32(cR+cd<<(uint(cT)%32))+2))
s=cq+d8<<(uint(cT)%32)
goto f
a7:s=0
goto f
an:cu=0
at=a8
au=cq+ct<<1
a9=cu
ba=cu
a8:y=at+1
P=int32(*_i8(a,uint32(at)))
if P==0{goto a9
}
if P<0{goto M
}
cv=1
cw=int32(*_u8(a,uint32(P)+uint32(_consts[19])))
switch cw{case 0:goto M
case 1:goto ba
case 2:h=P
o=y
p=cv
goto d
default:}
h=cw
o=y
p=0
d:z=au+1
cC=0
R=int32(*_i8(a,uint32(au)))
if R==cC{goto bb
}
if R<0{goto N
}
cD=1
cE=int32(*_u8(a,uint32(R)+uint32(_consts[19])))
switch cE{case 0:goto N
case 1:goto bc
case 2:i=R
q=z
r=cD
goto e
default:}
i=cE
q=z
r=0
e:if(i|h)&255!=0{goto bd
}
cM=cC
be:bl=cM
goto ao
a9:h=0
o=y
p=a9
goto d
O:h=ai
o=Q
p=ah
goto d
bf:h=ai
o=Q
p=1
goto d
P:cy=at+2
ah=0
if bd&255==ah{goto bg
}
ai=bd
Q=cy
bh:if base.I32_extend8_s(ai)<0{goto Q
}
cz=int32(*_u8(a,uint32(ai&255)+uint32(_consts[19])))
switch cz{case 0:goto Q
case 1:goto bi
case 2:goto bf
default:h=cz
o=Q
p=ah
goto d
}
ba:if a9&255!=0{h=P
o=y
p=cv
goto d
}
bb=0
bc=int32(*_i8(a,uint32(y)))
if bc<bb{h=P
o=y
p=bb
goto d
}
dV=int32(*_u8(a,uint32(bc)+uint32(_consts[19])))
cx=1
if uint32(cx)<uint32((dV-cx)&255){h=P
o=y
p=bb
goto d
}
bd=bc
goto P
M:dU=int32(*_u8(a,uint32(y)))
bd=dU
goto P
bg:h=0
o=cy
p=ah
goto d
bj:h=0
o=cB
p=ah
goto d
R:cB=Q+1
if bf&255!=0{ai=bf
Q=cB
goto bh
}
goto bj
Q:dX=int32(*_u8(a,uint32(Q)))
bf=dX
goto R
bi:be=int32(*_i8(a,uint32(Q)))
if be<0{goto O
}
dW=int32(*_u8(a,uint32(be)+uint32(_consts[19])))
cA=1
if uint32(cA)<uint32((dW-cA)&255){goto O
}
bf=be
goto R
bb:i=0
q=z
r=ba
goto e
S:i=ak
q=S
r=aj
goto e
bk:i=ak
q=S
r=1
goto e
T:cG=au+2
aj=0
if bi&255==aj{goto bl
}
ak=bi
S=cG
bm:if base.I32_extend8_s(ak)<0{goto U
}
cH=int32(*_u8(a,uint32(ak&255)+uint32(_consts[19])))
switch cH{case 0:goto U
case 1:goto bn
case 2:goto bk
default:i=cH
q=S
r=aj
goto e
}
bc:if ba&255!=0{i=R
q=z
r=cD
goto e
}
bg=0
bh=int32(*_i8(a,uint32(z)))
if bh<bg{i=R
q=z
r=bg
goto e
}
dZ=int32(*_u8(a,uint32(bh)+uint32(_consts[19])))
cF=1
if uint32(cF)<uint32((dZ-cF)&255){i=R
q=z
r=bg
goto e
}
bi=bh
goto T
N:dY=int32(*_u8(a,uint32(z)))
bi=dY
goto T
bl:i=0
q=cG
r=aj
goto e
bo:i=0
q=cJ
r=aj
goto e
V:cJ=S+1
if bk&255!=0{ak=bk
S=cJ
goto bm
}
goto bo
U:d1=int32(*_u8(a,uint32(S)))
bk=d1
goto V
bn:bj=int32(*_i8(a,uint32(S)))
if bj<0{goto S
}
d0=int32(*_u8(a,uint32(bj)+uint32(_consts[19])))
cI=1
if uint32(cI)<uint32((d0-cI)&255){goto S
}
bk=bj
goto V
bd:cK=255
cL=h&cK-i&cK
if cL==0{at=o
au=q
a9=p
ba=r
goto a8
}
cM=cL
goto be
s:cS=int32(uint32(bn+bo)>>1)
if X!=cS{X=cS
cr=bo
cs=bn
goto am
}
goto a7
ap: *_i32(a,uint32(af))= -122
goto aq
as:if uint32(c)<=31{goto bp
}
if uint32(c+128)<=8{goto bq
}
if uint32(c-65536)<=34{goto br
}
if uint32(c-65792)<=32{goto bs
}
if uint32(c-66048)<=13{goto bt
}
if uint32(c-66304)<=21{goto bu
}
if uint32(c-66560)<=8{goto bv
}
if c&-2==66816{goto bw
}
cU=9160398
bx:A=cU
h: *_i32(a,uint32(d)+8)=A
*_i64(a,uint32(d))=base.I64_extend_i32_u(c)
Fn3176(m,0,c,8628445,d)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei= *_i32(a,uint32(l1))
Fn13315(m,ei)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto l
bp:d9= *_i32(a,uint32(c<<2)+uint32(_consts[20]))
A=d9
goto h
bq:ea= *_i32(a,uint32(c<<2)+uint32(_consts[21]))
A=ea
goto h
br:eb= *_i32(a,uint32(c<<2)+uint32(_consts[22]))
A=eb
goto h
bs:ec= *_i32(a,uint32(c<<2)+uint32(_consts[23]))
A=ec
goto h
bt:ed= *_i32(a,uint32(c<<2)+uint32(_consts[24]))
A=ed
goto h
bu:ee= *_i32(a,uint32(c<<2)+uint32(_consts[25]))
A=ee
goto h
bv:ef= *_i32(a,uint32(c<<2)+uint32(_consts[26]))
A=ef
goto h
bw:eg= *_i32(a,uint32(c<<2)+uint32(_consts[27]))
cU=eg
goto bx
}
func Fn3728(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,N,b,O,P,Q,R,S,T,U,V,W,X,Y,Z,n int32
var u,v,aa,o,ab,w,x,y,ac,e,ad,p,ae,z,A,af int32
var ag,B,q,ah,ai,aj,ak,al,C,c,D,E,am,an,F,f int32
var g,ao,G,ap,aq,ar,as,at,au,l,r,h,av,aw,ax,ay int32
var az,H,aA,i,j,aB,I,aC,aD,aE,aF,aG,aH,k,aI,aJ int32
var aK,aL,s,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,J,K,t,a2,L,a3 int32
_=aY
d=0
N=m.G0
b=N-128
m.G0=b
*_i32(a,uint32(b)+120)=d
*_i32(a,uint32(b)+116)=d
*_i32(a,uint32(b)+112)=d
*_i32(a,uint32(b)+104)=d
*_i32(a,uint32(b)+100)=d
*_i32(a,uint32(b)+88)=d
if l2!=0{goto f
}
O= *_i32(a,uint32(l0)+28)
if uint32(O)<5{goto f
}
Fn13870(m,8192,9089191,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[1]))
if Q!=0{goto b
}
f:R= *_i32(a,uint32(l0)+28)
S= *(*int32)(unsafe.Add(a,_consts[28]))
*_i32(a,uint32(b)+52)=S
*_i32(a,uint32(b- -64))=b+100
*_i32(a,uint32(b+68))=b+120
*_i32(a,uint32(b+72))=b+116
*_i32(a,uint32(b)+48)=b+124
*_i32(a,uint32(b)+56)=b+108
*_i32(a,uint32(b)+60)=b+104
T=Fn11538(m,R,8391196,b+48)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto b
}
V= *_i32(a,uint32(b)+108)
W= *_i32(a,uint32(V)+16)
if W==0{goto j
}
Y= *_i32(a,uint32(b)+124)
Z= *_i32(a,uint32(Y))
n=Z-24
u= *_i32(a,uint32(n))
if u==0{goto k
}
o= *_i32(a,uint32(b)+104)
if o!=0{goto l
}
w=0
m: *_i32(a,uint32(b)+92)=w
x= *_i32(a,uint32(b)+100)
if x==0{e=d
goto g
}
y=Fn3674(m,u,x,4)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if y!=0{e=y
goto g
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+128
return
a:return
j:Fn11516(m,2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
k:v=0
Fn13876(m,v,9048938,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
l: *_i32(a,uint32(b)+96)=o+20
ab= *_i32(a,uint32(o)+16)
w=ab
goto m
g:ad= *_i32(a,uint32(b)+92)
if ad!=0{goto n
}
p=0
o:ae= *_i32(a,uint32(b)+108)
z=ae+20
A= *_i32(a,uint32(n))
if l2==0{goto p
}
q:ag= *_i32(a,uint32(b)+116)
if ag!=0{goto r
}
B=0
s:q=Fn35924(m,A,z,p,e,B,b+88)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if q!=0{goto t
}
C= *_i32(a,uint32(b)+116)
if C==0{goto d
}
c= *_i32(a,uint32(C))
D= *_i32(a,uint32(c)+24)
E= *_i32(a,uint32(b)+112)
if E!=0{goto u
}
if D!=0{goto v
}
Fn13804(m,c+8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(c)+16)=6
au= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(c)+8)=au
d:l= *_i32(a,uint32(b)+120)
r= *_i32(a,uint32(b)+88)
if r!=0{goto w
}
if l==0{goto e
}
k= *_i32(a,uint32(l))
aI= *_i32(a,uint32(k)+24)
if aI!=0{goto x
}
Fn13804(m,k+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(k)+16)=6
aL= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(k)+8)=aL
e: *_i32(a,uint32(l1)+8)=3
c:if e==0{goto b
}
J= *_i32(a,uint32(e))
if J!=0{goto y
}
h:Fn11415(m,e)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
n:p=b+92
goto o
z:s=Fn35923(m,A,z,p,e,b+80)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if s!=0{goto A
}
aR= *_i32(a,uint32(n))
aS= *_i32(a,uint32(b)+80)
aT=Fn35910(m,aR,aS,0,b+84)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT== -1{goto B
}
aX= *(*int32)(unsafe.Add(a,_consts[29]))
aY=Fn11547(m,l1,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l1))
a1= *_i32(a,uint32(b)+84)
*_i32(a,uint32(a0-8))=a1
goto c
p:af= *_i32(a,uint32(b)+120)
if af==0{goto z
}
goto q
r:B=b+112
goto s
t:ai= *_i32(a,uint32(b)+108)
aj=Fn35913(m,q)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=aj
*_i32(a,uint32(b))=ai+20
Fn10898(m,0,2,9536296,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
u:if D!=0{goto C
}
Fn13804(m,c+8)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
F= *_i32(a,uint32(b)+112)
f=Fn37997(m,F)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
G=g+20
if f!=0{goto D
}
E:ap=0
*_u8(a,uint32(f+G))=uint8(ap)
*_i32(a,uint32(c)+16)=262
*_i32(a,uint32(c)+8)=g
F:aq= *_i32(a,uint32(b)+112)
Fn35945(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
C:Fn11620(m,c,E)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto F
D:base.MemoryCopy(m,G,F,f)
goto E
v:Fn11618(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto d
w:if l==0{goto i
}
h= *_i32(a,uint32(l))
av= *_i32(a,uint32(h)+24)
if av!=0{goto G
}
Fn13804(m,h+8)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
H= *_i32(a,uint32(b)+88)
aA= *_i32(a,uint32(H)+4)
i= *_i32(a,uint32(H))
j=Fn11462(m,(i+28)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
I=j+20
if i!=0{goto H
}
I:aC=0
*_u8(a,uint32(i+I))=uint8(aC)
*_i32(a,uint32(h)+16)=262
*_i32(a,uint32(h)+8)=j
i:aD= *_i32(a,uint32(b)+88)
aE= *_i32(a,uint32(aD)+4)
Fn35945(m,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(b)+88)
Fn35945(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto e
G:aw= *_i32(a,uint32(r)+4)
ax= *_i32(a,uint32(r))
Fn11621(m,h,aw,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto i
H:base.MemoryCopy(m,I,aA,i)
goto I
x:Fn11618(m,k)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto e
A:aN= *_i32(a,uint32(b)+108)
aO=Fn35913(m,s)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+40)=s
*_i32(a,uint32(b)+36)=aO
*_i32(a,uint32(b)+32)=aN+20
Fn10898(m,0,2,9536296,b+32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
B:aV= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+16)=aV+20
Fn10898(m,0,2,9059445,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
y:K=J
t=e+4
J:Fn35919(m,K)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
L= *_i32(a,uint32(t))
if L!=0{K=L
t=t+4
goto J
}
goto h
goto h
}
func Fn4614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,u,K,h,v,l,L,i,w,x,n,j,k,N int32
var O,y,e,f,P,Q,R,S,z,T,U,g,A,B,C,D int32
var E,o,V,p,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,al,d,am,q,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,c,aD,r,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,aN,aO,aP,F,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,s,a0,t,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,b,G,bh int32
H=m.G0
I=m.G4
if H-I<65536{goto q
}
J=m.G0
m.G0=J-32
if uint32(l0)<=1119{h=l0<<1+22603168
goto g
}
if l0==8254{goto r
}
if uint32(l0+-8192)<=4351{h=l0<<1+22589024
goto g
}
if uint32(l0-19968)<=20991{h=l0<<1+22574176
goto g
}
u= *(*int32)(unsafe.Add(a,_consts[30]))
if l0<u{goto k
}
K= *(*int32)(unsafe.Add(a,_consts[31]))
if K<=l0{goto k
}
h=(l0-u)<<1+22656096
g:v=int32(*_u16(a,uint32(h)))
if v!=0{i=v
goto l
}
s:if l0<=65339{goto t
}
switch l0-65504{case 0:goto u
case 1:goto v
case 2:goto w
default:}
if l0!=65340{goto h
}
c=8512
c:aD=int32(*_u8(a,uint32(l1)+29))
if aD<<8!=512{goto x
}
y:F= -1
aQ= *_i32(a,uint32(l1)+24)
aR= *_i32(a,uint32(l1)+16)
aS=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,int32(uint32(c)>>8),aQ)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS<0{b=F
goto b
}
aU= *_i32(a,uint32(l1)+24)
aV= *_i32(a,uint32(l1)+16)
aW=m.T0[aV].(func(*base.Module,int32,int32)int32)(m,c&255,aU)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW<0{b=F
goto b
}
d:G=0
z:bh=m.G0
m.G0=bh+32
return G
q:base.Wasm_trap_unreachable()
for{}
b:G=b
goto z
e:b= -1
goto b
i:a0=int32(*_u8(a,uint32(l1)+29))
if a0<<8!=1024{goto A
}
m: *_i32(a,uint32(l1)+28)=1024
bd= *_i32(a,uint32(l1)+24)
be= *_i32(a,uint32(l1)+16)
bf=m.T0[be].(func(*base.Module,int32,int32)int32)(m,s&127,bd)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf<0{goto e
}
goto d
B:if 65535<uint32(d){s=d
goto i
}
aY=Fn4752(m,l0,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if 0<=aY{goto d
}
goto e
n:if uint32(d-160)<=63{goto C
}
if 37502<uint32(d){goto B
}
c=d
goto c
j:V=int32(*_u8(a,uint32(l1)+29))
if V!=0{goto D
}
E:ai= *_i32(a,uint32(l1)+24)
aj= *_i32(a,uint32(l1)+16)
ak=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,o,ai)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if 0<=ak{goto d
}
goto e
h:j=22656560
k=1
F:N=int32(*_u16(a,uint32(j)))
if N==l0{goto G
}
O=int32(*_u16(a,uint32(j+2)))
if l0==O{D=k
goto o
}
y=k+2
if y!=95{j=j+4
k=y
goto F
}
e=22657088
f=3
H:P=int32(*_u16(a,uint32(e)))
if P==l0{goto I
}
Q=int32(*_u16(a,uint32(e+2)))
if l0==Q{goto J
}
R=int32(*_u16(a,uint32(e+4)))
if l0==R{goto K
}
S=int32(*_u16(a,uint32(e+6)))
if l0==S{g=f
goto f
}
z=f+4
if z!=379{e=e+8
f=z
goto H
}
if l0==0{goto L
}
T=Fn4752(m,l0,l1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if 0<=T{goto d
}
goto e
l:w=0
if i&128!=0{goto M
}
x=w
N:if x!=0{goto h
}
n=i&65535
if 127<uint32(n){d=n
goto n
}
o=n
goto j
k:l=l0-57344
if 1879<uint32(l){goto s
}
L=base.I32_div_u_s(l&65535,int32(94))
i=L*162+l+32545
goto l
r:s=65662
goto i
M:x=base.B2i32(base.I32_extend16_s(i)<w)
goto N
w:c=8780
goto c
v:c=8562
goto c
u:c=8561
goto c
O:c=8514
goto c
t:if l0==165{goto P
}
if l0==8741{goto O
}
if l0!=65293{goto h
}
c=8541
goto c
P:s=65628
goto i
p:if l0!=0{d=E
goto n
}
o=0
goto j
o:E=D+11553
goto p
G:D=k-1
goto o
f:A=65535
B=94
C=base.I32_div_u_s(g&A,B)
E=(g-C*B+C<<8+31009)&A
goto p
J:g=f-2
goto f
K:g=f-1
goto f
I:g=f-3
goto f
L:o=0
goto j
a:return 0
D:p= -1
W= *_i32(a,uint32(l1)+24)
X= *_i32(a,uint32(l1)+16)
Y=m.T0[X].(func(*base.Module,int32,int32)int32)(m,27,W)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<0{b=p
goto b
}
aa= *_i32(a,uint32(l1)+24)
ab= *_i32(a,uint32(l1)+16)
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,40,aa)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<0{b=p
goto b
}
ae= *_i32(a,uint32(l1)+24)
af= *_i32(a,uint32(l1)+16)
ag=m.T0[af].(func(*base.Module,int32,int32)int32)(m,66,ae)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag<0{b=p
goto b
}
*_i32(a,uint32(l1)+28)=0
goto E
C:am=int32(*_u8(a,uint32(l1)+29))
if am<<8!=1280{goto Q
}
R:az= *_i32(a,uint32(l1)+24)
aA= *_i32(a,uint32(l1)+16)
aB=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,d-128,az)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if 0<=aB{goto d
}
goto e
Q:q= -1
an= *_i32(a,uint32(l1)+24)
ao= *_i32(a,uint32(l1)+16)
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,27,an)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap<0{b=q
goto b
}
ar= *_i32(a,uint32(l1)+24)
as= *_i32(a,uint32(l1)+16)
at=m.T0[as].(func(*base.Module,int32,int32)int32)(m,40,ar)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<0{b=q
goto b
}
av= *_i32(a,uint32(l1)+24)
aw= *_i32(a,uint32(l1)+16)
ax=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,73,av)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<0{b=q
goto b
}
*_i32(a,uint32(l1)+28)=1280
goto R
x:r= -1
aE= *_i32(a,uint32(l1)+24)
aF= *_i32(a,uint32(l1)+16)
aG=m.T0[aF].(func(*base.Module,int32,int32)int32)(m,27,aE)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG<0{b=r
goto b
}
aI= *_i32(a,uint32(l1)+24)
aJ= *_i32(a,uint32(l1)+16)
aK=m.T0[aJ].(func(*base.Module,int32,int32)int32)(m,36,aI)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK<0{b=r
goto b
}
aM= *_i32(a,uint32(l1)+24)
aN= *_i32(a,uint32(l1)+16)
aO=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,66,aM)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO<0{b=r
goto b
}
*_i32(a,uint32(l1)+28)=512
goto y
A:t= -1
a1= *_i32(a,uint32(l1)+24)
a2= *_i32(a,uint32(l1)+16)
a3=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,27,a1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3<0{b=t
goto b
}
a5= *_i32(a,uint32(l1)+24)
a6= *_i32(a,uint32(l1)+16)
a7=m.T0[a6].(func(*base.Module,int32,int32)int32)(m,40,a5)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7<0{b=t
goto b
}
a9= *_i32(a,uint32(l1)+24)
ba= *_i32(a,uint32(l1)+16)
bb=m.T0[ba].(func(*base.Module,int32,int32)int32)(m,74,a9)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb<0{b=t
goto b
}
goto m
goto m
}
func Fn6509(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var cy,b,d,cz,aN,cA,aO,cB,cC,k,aP,cD,cE,aQ,cF,aR int32
var cG,aS,aT,x,cH,aU,Y,y,aV,aW,Z,aX,aa,l,n,ab int32
var cI,cJ,aY,aZ,a0,z,A,cK,cL,cM,o,a1,cN,cO,a2,cP int32
var a3,cQ,a4,a5,B,cR,a6,ac,C,a7,cS,cT,cU,cV,cW,cX int32
var ad,cY,cZ,c0,a8,c1,a9,c2,c3,ba,D,bb,ae,bc,af,p int32
var q,ag,c4,c5,bd,be,bf,E,F,c6,c7,c8,bg,ah,bh,ai int32
var r,s,aj,c9,da,bi,bj,bk,G,H,db,dc,dd,bl,de,bm int32
var I,df,bn,dg,bo,h,bp,dh,di,ak,bq,dj,dk,br,dl,dm int32
var dn,do,dp,al,dq,dr,bs,ds,dt,am,bt,bu,bv,bw,an,du int32
var dv,c,bx,dw,dx,by,dy,bz,dz,bA,bB,J,dA,bC,ao,e int32
var dB,ap,bD,bE,bF,aq,ar,bG,dC,bH,dD,bI,as,bJ,at,bK int32
var dE,bL,bM,bN,bO,au,av,bP,dF,bQ,dG,bR,aw,bS,ax,bT int32
var dH,bU,bV,ay,az,bW,dI,bX,dJ,bY,aA,bZ,aB,dK,b0,dL int32
var b1,dM,b2,b3,dN,dO,b4,dP,b5,dQ,b6,b7,K,dR,b8,aC int32
var t,dS,u,L,b9,dT,dU,ca,dV,cb,dW,cc,cd,N,dX,ce int32
var aD,f,dY,cf,dZ,d0,cg,d1,ch,d2,ci,cj,O,d3,ck,aE int32
var v,cl,cm,g,aF,d4,cn,aG,co,P,Q,cp,d5,d6,cq,aH int32
var cr,aI,R,w,aJ,aK,d7,d8,d9,ea,cs,eb,ct,ec,ed,ee int32
var ef,eg,eh,aL,ei,cu,cv,ej,cw,ek,el,i,j int32
var S,em,en,T,eo,ep,U,eq,er,V,es,et,W,eu,ev,X int64
var ew,ex,cx,ey,ez,aM,eA,eB,eC,eD,eE,eF,eG,eH,eI int64
_,_,_=cY,dq,ey
cy=m.G0
b=cy-96
m.G0=b
d=Fn11440(m)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
aN=0
Fn13253(m,d,aN,4917,aN)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
aO= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=aO-1
if aO!=0{goto q
}
N:D= *_i32(a,uint32(l4))
bb=8996132
ae=0
bc=int32(*_u8(a,uint32(D)))
if bc==ae{E=bb
F=ae
goto f
}
af=D+1
p=bb
q=bc
O:ag=int32(*_u8(a,uint32(p)))
if ag==0{goto P
}
if q==ag{goto r
}
c4=Fn37838(m,q)
a=m.M
c5=Fn37838(m,ag)
a=m.M
if c4==c5{goto r
}
E=p
F=q
f:c6=Fn37838(m,F)
a=m.M
c7=int32(*_u8(a,uint32(E)))
c8=Fn37838(m,c7)
a=m.M
if c6-c8!=0{goto Q
}
bl=2
R:Fn11415(m,l4)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
bm=l2+bl<<2
I=bm+100
df= *_i32(a,uint32(bm)+100)
if df!=0{goto S
}
*_i32(a,uint32(I))=d
am=0
bt=3
if d==am{i=am
j=bt
goto c
}
bu=16
bv=l0+bu
bw=b+32
an=b+bu
T: *_i32(a,uint32(b)+88)=1
du=Fn6510(m,l2,b+80)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
if du==0{goto b
}
c= *_i32(a,uint32(b)+80)
U=0
bx=0
dw=int32(*_u8(a,uint32(c)+8))
if dw&4!=0{goto U
}
bz= *_i32(a,uint32(c)+16)
dz= *_i32(a,uint32(c)+12)
bA= *_i32(a,uint32(bz+(dz|base.I32_wrap_i64(U))<<2))
if bA== -1{ao=bx
goto g
}
bB=bA
V:J=bB+bz
er= *_i64(a,uint32(J)+16)
if er!=U{goto s
}
dA= *_i32(a,uint32(J)+24)
if dA!=0{goto s
}
e=J
t:if e==0{goto b
}
dB=int32(*_u8(a,uint32(e)+8))
if dB!=6{goto b
}
ap= *_i32(a,uint32(e))
bD= *_i32(a,uint32(ap)+16)
if bD==7{goto W
}
bL=ap
bM=bD
X:if bM!=8{goto h
}
bN=bL+20
bO=8963981
if bN==bO{goto Y
}
au=bN
av=bO
bP=8
Z:dF=int32(*_u8(a,uint32(au)))
bQ=int32(*_u8(a,uint32(dF)+uint32(_consts[32])))
dG=int32(*_u8(a,uint32(av)))
bR=int32(*_u8(a,uint32(dG)+uint32(_consts[32])))
if bQ==bR{goto aa
}
ax=bQ-bR
u:if ax==0{goto v
}
bT= *_i32(a,uint32(e))
dH= *_i32(a,uint32(bT)+16)
if dH!=8{goto h
}
bU=bT+20
bV=8963956
if bU==bV{goto ab
}
ay=bU
az=bV
bW=8
ac:dI=int32(*_u8(a,uint32(ay)))
bX=int32(*_u8(a,uint32(dI)+uint32(_consts[32])))
dJ=int32(*_u8(a,uint32(az)))
bY=int32(*_u8(a,uint32(dJ)+uint32(_consts[32])))
if bX==bY{goto ad
}
aB=bX-bY
w:if aB!=0{goto h
}
v:dK= *_i32(a,uint32(e))
b0=int32(*_u8(a,uint32(dK)+20))
if b0==112{goto ae
}
u=0
L=1
af:W=base.I64_extend_i32_u(L)
b9=0
dT=int32(*_u8(a,uint32(c)+8))
if dT&4!=0{goto ag
}
cb= *_i32(a,uint32(c)+16)
dW= *_i32(a,uint32(c)+12)
cc= *_i32(a,uint32(cb+(dW|base.I32_wrap_i64(W))<<2))
if cc== -1{aD=b9
goto i
}
cd=cc
ah:N=cd+cb
ev= *_i64(a,uint32(N)+16)
if ev!=W{goto x
}
dX= *_i32(a,uint32(N)+24)
if dX!=0{goto x
}
f=N
y:if f==0{goto b
}
dY=int32(*_u8(a,uint32(f)+8))
if dY!=6{goto b
}
X=base.I64_extend_i32_u(L+1)
cf=0
dZ=int32(*_u8(a,uint32(c)+8))
if dZ&4!=0{goto ai
}
ch= *_i32(a,uint32(c)+16)
d2= *_i32(a,uint32(c)+12)
ci= *_i32(a,uint32(ch+(d2|base.I32_wrap_i64(X))<<2))
if ci== -1{aE=cf
goto j
}
cj=ci
aj:O=cj+ch
ex= *_i64(a,uint32(O)+16)
if ex!=X{goto z
}
d3= *_i32(a,uint32(O)+24)
if d3!=0{goto z
}
v=O
A:if v==0{goto b
}
cl= *_i32(a,uint32(I))
if u!=0{goto ak
}
cm=f
al:g= *_i32(a,uint32(cm))
cx= *_i64(a,uint32(g)+8)
if cx==0{goto am
}
aM=cx
an:aF= *_i32(a,uint32(cl)+16)
d4= *_i32(a,uint32(cl)+12)
cn= *_i32(a,uint32(aF+(d4|base.I32_wrap_i64(aM))<<2))
if cn== -1{goto ao
}
aG=cn+aF
co= *_i32(a,uint32(aG)+24)
if co==g{aI=aG
goto B
}
P=aG
Q=co
ap:eA= *_i64(a,uint32(P)+16)
if eA!=aM{goto k
}
if Q==0{goto k
}
cp= *_i32(a,uint32(Q)+16)
d5= *_i32(a,uint32(g)+16)
if cp!=d5{goto k
}
d6=Fn37983(m,Q+20,g+20,cp)
a=m.M
if d6==0{aI=P
goto B
}
k:cq= *_i32(a,uint32(P)+12)
if cq== -1{goto aq
}
aH=cq+aF
cr= *_i32(a,uint32(aH)+24)
if cr!=g{P=aH
Q=cr
goto ap
}
aI=aH
B:R=aI
C:if R==0{goto b
}
w= *_i32(a,uint32(R))
eB= *_i64(a,uint32(bv)+8)
*_i64(a,uint32(b)+8)=eB
eC= *_i64(a,uint32(bv))
*_i64(a,uint32(b))=eC
if b0==112{goto ar
}
aJ=bw
aK=an
as:eF= *_i64(a,uint32(f)+8)
*_i64(a,uint32(aK)+8)=eF
eG= *_i64(a,uint32(f))
*_i64(a,uint32(aK))=eG
eH= *_i64(a,uint32(v))
*_i64(a,uint32(aJ))=eH
eI= *_i64(a,uint32(v)+8)
*_i64(a,uint32(aJ)+8)=eI
*_i32(a,uint32(w)+36)=L+2
*_i32(a,uint32(w)+28)=b
*_i32(a,uint32(w)+24)=b- -64
d7=Fn12021(m,w,w+48)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
if d7!=0{goto b
}
Fn13803(m,b- -64)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=int32(*_u8(a,uint32(b)+89))
if ea==0{goto d
}
cs= *_i32(a,uint32(b)+80)
eb= *_i32(a,uint32(cs))
ct=eb-1
*_i32(a,uint32(cs))=ct
if ct!=0{goto d
}
at:ec= *_i32(a,uint32(b)+80)
Fn13802(m,ec)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
d:ee= *_i32(a,uint32(I))
if ee!=0{goto T
}
i=am
j=bt
c: *_i32(a,uint32(l1)+8)=j
m.G0=b+96
return i
a:return 0
b:aL=2
ei=int32(*_u8(a,uint32(b)+89))
if ei==0{goto au
}
cu= -1
cv= *_i32(a,uint32(b)+80)
ej= *_i32(a,uint32(cv))
cw=ej-1
*_i32(a,uint32(cv))=cw
if cw!=0{i=cu
j=aL
goto c
}
ek= *_i32(a,uint32(b)+80)
Fn13802(m,ek)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
i=cu
j=aL
goto c
e:Fn11415(m,l4)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
Fn13313(m,d)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
Fn11415(m,d)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
goto b
q: *_i32(a,uint32(b)+88)=1
cB=Fn6510(m,l2,b+80)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB==0{goto e
}
k= *_i32(a,uint32(b)+80)
S=0
aP=0
cD=int32(*_u8(a,uint32(k)+8))
if cD&4!=0{goto av
}
aR= *_i32(a,uint32(k)+16)
cG= *_i32(a,uint32(k)+12)
aS= *_i32(a,uint32(aR+(cG|base.I32_wrap_i64(S))<<2))
if aS== -1{Y=aP
goto l
}
aT=aS
aw:x=aT+aR
en= *_i64(a,uint32(x)+16)
if en!=S{goto D
}
cH= *_i32(a,uint32(x)+24)
if cH!=0{goto D
}
y=x
E:if y==0{goto e
}
aV= *_i32(a,uint32(y))
aW= *_i32(a,uint32(l4))
Z=0
aX=int32(*_u8(a,uint32(aV+20)))
if aX==Z{z=aW
A=Z
goto m
}
aa=aV+21
l=aW
n=aX
ax:ab=int32(*_u8(a,uint32(l)))
if ab==0{goto ay
}
if n==ab{goto F
}
cI=Fn37838(m,n)
a=m.M
cJ=Fn37838(m,ab)
a=m.M
if cI==cJ{goto F
}
z=l
A=n
m:cK=Fn37838(m,A)
a=m.M
cL=int32(*_u8(a,uint32(z)))
cM=Fn37838(m,cL)
a=m.M
if cK-cM!=0{goto e
}
o= *_i32(a,uint32(b)+80)
T=1
a1=0
cN=int32(*_u8(a,uint32(o)+8))
if cN&4!=0{goto az
}
a3= *_i32(a,uint32(o)+16)
cQ= *_i32(a,uint32(o)+12)
a4= *_i32(a,uint32(a3+(cQ|base.I32_wrap_i64(T))<<2))
if a4== -1{ac=a1
goto n
}
a5=a4
aA:B=a5+a3
ep= *_i64(a,uint32(B)+16)
if ep!=T{goto G
}
cR= *_i32(a,uint32(B)+24)
if cR!=0{goto G
}
C=B
H:if C==0{goto e
}
a7= *_i32(a,uint32(C))
cS= *_i32(a,uint32(a7)+16)
cT=int32(*_u8(a,uint32(d)+4))
if cT&128!=0{goto aB
}
cW=Fn11442(m)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
ad=cW
aC:base.MemoryCopy(m,ad,l4+8,int32(72))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=ad
cY=Fn13293(m,d,a7+20,cS,b)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=int32(*_u8(a,uint32(b)+89))
if c0==0{goto I
}
a8= *_i32(a,uint32(b)+80)
c1= *_i32(a,uint32(a8))
a9=c1-1
*_i32(a,uint32(a8))=a9
if a9!=0{goto I
}
c2= *_i32(a,uint32(b)+80)
Fn13802(m,c2)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
I:ba= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=ba-1
if ba!=0{goto q
}
goto N
l:y=Y
goto E
av:em=int64(*_u32(a,uint32(k)+20))
if uint64(S)<uint64(em){goto aD
}
aE:y=0
goto E
aD:cE= *_i32(a,uint32(k)+16)
aQ=cE+base.I32_wrap_i64(S)<<4
cF=int32(*_u8(a,uint32(aQ)+8))
if cF!=0{Y=aQ
goto l
}
goto aE
aF:Y=aP
goto l
D:aU= *_i32(a,uint32(x)+12)
if aU!= -1{aT=aU
goto aw
}
goto aF
aG:z=aZ
A=Z
goto m
ay:z=l
A=n
goto m
F:aY=1
aZ=l+aY
a0=int32(*_u8(a,uint32(aa)))
if a0!=0{aa=aa+aY
l=aZ
n=a0
goto ax
}
goto aG
n:C=ac
goto H
az:eo=int64(*_u32(a,uint32(o)+20))
if uint64(T)<uint64(eo){goto aH
}
aI:C=0
goto H
aH:cO= *_i32(a,uint32(o)+16)
a2=cO+base.I32_wrap_i64(T)<<4
cP=int32(*_u8(a,uint32(a2)+8))
if cP!=0{ac=a2
goto n
}
goto aI
aJ:ac=a1
goto n
G:a6= *_i32(a,uint32(B)+12)
if a6!= -1{a5=a6
goto aA
}
goto aJ
aB:cU=Fn11413(m,72)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
ad=cU
goto aC
aK:E=be
F=ae
goto f
P:E=p
F=q
goto f
r:bd=1
be=p+bd
bf=int32(*_u8(a,uint32(af)))
if bf!=0{af=af+bd
p=be
q=bf
goto O
}
goto aK
Q:bg=8996143
ah=0
bh=int32(*_u8(a,uint32(D)))
if bh==ah{G=bg
H=ah
goto o
}
ai=D+1
r=bg
s=bh
aL:aj=int32(*_u8(a,uint32(r)))
if aj==0{goto aM
}
if s==aj{goto J
}
c9=Fn37838(m,s)
a=m.M
da=Fn37838(m,aj)
a=m.M
if c9==da{goto J
}
G=r
H=s
o:db=Fn37838(m,H)
a=m.M
dc=int32(*_u8(a,uint32(G)))
dd=Fn37838(m,dc)
a=m.M
bl=base.B2i32(db-dd==0)
goto R
aN:G=bj
H=ah
goto o
aM:G=r
H=s
goto o
J:bi=1
bj=r+bi
bk=int32(*_u8(a,uint32(ai)))
if bk!=0{ai=ai+bi
r=bj
s=bk
goto aL
}
goto aN
S:bn= *_i32(a,uint32(d)+20)
if bn!=0{goto aO
}
aP:Fn13313(m,d)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
Fn11415(m,d)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
i=0
j=3
goto c
aO:dg= *_i32(a,uint32(d)+16)
bo=0
h=dg
bp=bn
aQ:dh=int32(*_u8(a,uint32(d)+8))
if dh&4!=0{goto aR
}
di= *_i32(a,uint32(h)+24)
ak=di
bq=h+32
aS:dj=int32(*_u8(a,uint32(h)+8))
if dj!=0{goto aT
}
aU:bs=bp-1
if bs!=0{bo=ak
h=bq
bp=bs
goto aQ
}
goto aP
aR:ak=bo
bq=h+16
goto aS
aT:dk= *_i32(a,uint32(h))
br= *_i32(a,uint32(I))
dl=int32(*_u8(a,uint32(br)+4))
if dl&128!=0{goto aV
}
do=Fn11442(m)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
al=do
aW:base.MemoryCopy(m,al,dk,int32(72))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=al
dq=Fn13286(m,br,ak,b)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto aU
aV:dm=Fn11413(m,72)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
al=dm
goto aW
g:e=ao
goto t
U:eq=int64(*_u32(a,uint32(c)+20))
if uint64(U)<uint64(eq){goto aX
}
aY:e=0
goto t
aX:dx= *_i32(a,uint32(c)+16)
by=dx+base.I32_wrap_i64(U)<<4
dy=int32(*_u8(a,uint32(by)+8))
if dy!=0{ao=by
goto g
}
goto aY
aZ:ao=bx
goto g
s:bC= *_i32(a,uint32(J)+12)
if bC!= -1{bB=bC
goto V
}
goto aZ
ae:V=1
b3=0
dN=int32(*_u8(a,uint32(c)+8))
if dN&4!=0{goto a0
}
b5= *_i32(a,uint32(c)+16)
dQ= *_i32(a,uint32(c)+12)
b6= *_i32(a,uint32(b5+(dQ|base.I32_wrap_i64(V))<<2))
if b6== -1{aC=b3
goto p
}
b7=b6
a1:K=b7+b5
et= *_i64(a,uint32(K)+16)
if et!=V{goto K
}
dR= *_i32(a,uint32(K)+24)
if dR!=0{goto K
}
t=K
L:if t==0{goto b
}
dS=int32(*_u8(a,uint32(t)+8))
if dS!=6{goto b
}
u=t
L=2
goto af
h:dL=int32(*_u8(a,uint32(b)+89))
if dL==0{goto d
}
b1= *_i32(a,uint32(b)+80)
dM= *_i32(a,uint32(b1))
b2=dM-1
*_i32(a,uint32(b1))=b2
if b2==0{goto at
}
goto d
W:bE=ap+20
bF=8965495
if bE==bF{goto a2
}
aq=bE
ar=bF
bG=7
a3:dC=int32(*_u8(a,uint32(aq)))
bH=int32(*_u8(a,uint32(dC)+uint32(_consts[32])))
dD=int32(*_u8(a,uint32(ar)))
bI=int32(*_u8(a,uint32(dD)+uint32(_consts[32])))
if bH==bI{goto a4
}
at=bH-bI
M:if at==0{goto v
}
bK= *_i32(a,uint32(e))
dE= *_i32(a,uint32(bK)+16)
bL=bK
bM=dE
goto X
a2:at=0
goto M
a5:at=0
goto M
a4:as=1
bJ=bG-as
if bJ!=0{aq=aq+as
ar=ar+as
bG=bJ
goto a3
}
goto a5
Y:ax=0
goto u
a6:ax=0
goto u
aa:aw=1
bS=bP-aw
if bS!=0{au=au+aw
av=av+aw
bP=bS
goto Z
}
goto a6
ab:aB=0
goto w
a7:aB=0
goto w
ad:aA=1
bZ=bW-aA
if bZ!=0{ay=ay+aA
az=az+aA
bW=bZ
goto ac
}
goto a7
p:t=aC
goto L
a0:es=int64(*_u32(a,uint32(c)+20))
if uint64(V)<uint64(es){goto a8
}
a9:t=0
goto L
a8:dO= *_i32(a,uint32(c)+16)
b4=dO+base.I32_wrap_i64(V)<<4
dP=int32(*_u8(a,uint32(b4)+8))
if dP!=0{aC=b4
goto p
}
goto a9
ba:aC=b3
goto p
K:b8= *_i32(a,uint32(K)+12)
if b8!= -1{b7=b8
goto a1
}
goto ba
i:f=aD
goto y
ag:eu=int64(*_u32(a,uint32(c)+20))
if uint64(W)<uint64(eu){goto bb
}
bc:f=0
goto y
bb:dU= *_i32(a,uint32(c)+16)
ca=dU+base.I32_wrap_i64(W)<<4
dV=int32(*_u8(a,uint32(ca)+8))
if dV!=0{aD=ca
goto i
}
goto bc
bd:aD=b9
goto i
x:ce= *_i32(a,uint32(N)+12)
if ce!= -1{cd=ce
goto ah
}
goto bd
j:v=aE
goto A
ai:ew=int64(*_u32(a,uint32(c)+20))
if uint64(X)<uint64(ew){goto be
}
bf:v=0
goto A
be:d0= *_i32(a,uint32(c)+16)
cg=d0+base.I32_wrap_i64(X)<<4
d1=int32(*_u8(a,uint32(cg)+8))
if d1!=0{aE=cg
goto j
}
goto bf
bg:aE=cf
goto j
z:ck= *_i32(a,uint32(O)+12)
if ck!= -1{cj=ck
goto aj
}
goto bg
ak:cm=u
goto al
am:ey=Fn13772(m,g)
a=m.M
ez= *_i64(a,uint32(g)+8)
aM=ez
goto an
ao:R=0
goto C
aq:R=0
goto C
ar:eD= *_i64(a,uint32(u)+8)
*_i64(a,uint32(an)+8)=eD
eE= *_i64(a,uint32(u))
*_i64(a,uint32(an))=eE
aJ=b+48
aK=bw
goto as
au:i= -1
j=aL
goto c
}
func Fn8155(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,b,ah,ai,c,aj,ak,al,J,am,an,z,d,ao,s,ap int32
var aq,ar,as,k,at,au,av,A,aw,K,ax,B,t,C,ay,D int32
var az,L,E,F,G,aA,u,N,O,P,Q,f,aB,l,aC,R int32
var aD,aE,g,aF,aG,h,i,H,v,S,n,o,aH,T,aI,e int32
var p,q,aJ,aK,j,aL,aM,U,aN,aO,V,aP,W,X,Y,aQ int32
var w,aR,aS,x,aT,aU,r,aV,aW,aX,I,aY,aZ,a0,Z,y int32
var a1,a2,aa,a3,ab,a4,a5,ac,a6,ad,a7,a8,a9,ae,ba,af int32
var bb,bc int32
_=ar
ag=m.G0
b=ag-32
m.G0=b
ah= *_i32(a,uint32(l0)+28)
if ah!=0{goto n
}
c= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aj){goto o
}
J= *_i32(a,uint32(c)+24)
if J!=0{z=J
goto f
}
am=Fn13538(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
z=am
f:d=Fn13279(m,z)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=c-4148
ap= *_i32(a,uint32(s))
switch ap{case 0,2:goto g
case 1:goto p
default:}
h:av= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+8)=av
A=6
i: *_i32(a,uint32(b)+16)=A
aw= *(*int32)(unsafe.Add(a,_consts[33]))
K=8
Fn8291(m,aw,8940235,K,d,b+K)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
B=c-4152
t= *_i32(a,uint32(B))
if t!=0{goto q
}
r:W= *_i32(a,uint32(s))
if W==1{goto s
}
Z=W
t:if Z==2{goto u
}
v: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=d
w:m.G0=b+32
return
n:Fn11501(m)
a=m.M
ai=m.ExcPending
if ai==0{goto w
}
a:return
o:ak=Fn13497(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
z=ak
goto f
g:k= *_i32(a,uint32(c-4152))
if k==0{goto h
}
*_i32(a,uint32(b)+8)=k
at=int32(*_u8(a,uint32(k)+4))
if at&64!=0{A=6
goto i
}
au= *_i32(a,uint32(k))
*_i32(a,uint32(k))=au+1
A=262
goto i
p:aq=int32(*_u8(a,uint32(c-4100)))
if aq==0{goto h
}
ar=Fn8125(m,c-4168)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto g
q:C=1
ay= *_i32(a,uint32(s))
if ay!=C{goto d
}
D= *_i32(a,uint32(c-4128))
if D==0{goto d
}
az= *_i32(a,uint32(D))
if az!=23672768{goto d
}
L=0
*_i32(a,uint32(b)+28)=L
E=b+28
F= *_i32(a,uint32(D)+4)
if F==L{goto j
}
G= *_i32(a,uint32(F)+56)
if G==0{goto j
}
if E==0{P=G
goto x
}
aA= *_i32(a,uint32(F)+60)
N=aA
O=G
y: *_i32(a,uint32(E))=N
P=O
x:Q=P
z:f= *_i32(a,uint32(b)+28)
if f==0{goto A
}
l=Fn11462(m,(f+28)&-8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(l)+16)=f
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
R=l+20
if f!=0{goto B
}
C:aD=0
*_u8(a,uint32(f+R))=uint8(aD)
aE= *_i32(a,uint32(B))
h=aE
i=l
k:H=0
v= *_i32(a,uint32(i)+16)
if v==H{e=h
p=i
q=H
goto b
}
S= *_i32(a,uint32(h)+16)
if uint32(S)<=uint32(v){e=h
p=i
q=H
goto b
}
n=S+(v^ -1)
o=Fn11462(m,(n+28)&-8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
T=o+20
if n!=0{goto D
}
E:aI=0
*_u8(a,uint32(n+T))=uint8(aI)
*_i32(a,uint32(b)+16)=262
*_i32(a,uint32(b)+8)=o
j=i
l:aL=int32(*_u8(a,uint32(j)+4))
if aL&64!=0{goto c
}
aM= *_i32(a,uint32(j))
U=aM-1
*_i32(a,uint32(j))=U
if U!=0{goto c
}
Fn11415(m,j)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
c:aO= *(*int32)(unsafe.Add(a,_consts[33]))
V=8
Fn8291(m,aO,8940435,V,d,b+V)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto r
b: *_i32(a,uint32(b)+8)=e
aJ=int32(*_u8(a,uint32(e)+4))
if aJ&64!=0{goto F
}
aK= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aK+1
*_i32(a,uint32(b)+16)=262
if q!=0{goto c
}
j=p
goto l
d:g= *_i32(a,uint32(c-4160))
if g==0{goto G
}
aF=int32(*_u8(a,uint32(g)+4))
if aF&64!=0{h=t
i=g
goto k
}
aG= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aG+1
h=t
i=g
goto k
j:u=0
if E==u{Q=u
goto z
}
N=u
O=u
goto y
A:aB= *_i32(a,uint32(B))
e=aB
p=0
q=C
goto b
B:base.MemoryCopy(m,R,Q,f)
goto C
G:e=t
p=0
q=C
goto b
D:base.MemoryCopy(m,T,h+v+21,n)
goto E
F: *_i32(a,uint32(b)+16)=6
if q==0{j=p
goto l
}
goto c
s:X=2
Y= *_i32(a,uint32(c-4128))
if Y==0{x=X
goto e
}
aQ= *_i32(a,uint32(Y))
if aQ!=23672768{x=X
goto e
}
w= *_i32(a,uint32(c-4160))
*_i32(a,uint32(b)+8)=w
aR=int32(*_u8(a,uint32(w)+4))
if aR&64!=0{x=6
goto e
}
aS= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aS+1
x=262
e: *_i32(a,uint32(b)+16)=x
aT= *(*int32)(unsafe.Add(a,_consts[34]))
Fn8291(m,aT,9137635,4,d,b+8)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
r= *_i32(a,uint32(c-4124))
if r!=0{goto H
}
aX= *(*int32)(unsafe.Add(a,_consts[8]))
*_i32(a,uint32(b)+8)=aX
I=6
m: *_i32(a,uint32(b)+16)=I
aY= *(*int32)(unsafe.Add(a,_consts[35]))
Fn8291(m,aY,8940244,11,d,b+8)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(s))
Z=a0
goto t
H: *_i32(a,uint32(b)+8)=r
aV=int32(*_u8(a,uint32(r)+4))
if aV&64!=0{I=6
goto m
}
aW= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aW+1
I=262
goto m
u:y= *_i32(a,uint32(c-4116))
*_i32(a,uint32(b)+8)=y
a1=int32(*_u8(a,uint32(y)+4))
if a1&64!=0{goto I
}
a2= *_i32(a,uint32(y))
*_i32(a,uint32(y))=a2+1
aa=262
J: *_i32(a,uint32(b)+16)=aa
a3= *(*int32)(unsafe.Add(a,_consts[36]))
ab=8
Fn8291(m,a3,8985474,ab,d,b+ab)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=int32(*_u8(a,uint32(c-4060)))
ac= *_i32(a,uint32(a5<<2)+uint32(_consts[37]))
*_i32(a,uint32(b)+8)=ac
a6= *_i32(a,uint32(ac)+4)
if a6&64!=0{goto K
}
ad=262
L: *_i32(a,uint32(b)+16)=ad
a7= *(*int32)(unsafe.Add(a,_consts[36]))
Fn8291(m,a7,8658506,9,d,b+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=int32(*_u8(a,uint32(c-4059)))
ae= *_i32(a,uint32(a9<<2)+uint32(_consts[37]))
*_i32(a,uint32(b)+8)=ae
ba= *_i32(a,uint32(ae)+4)
if ba&64!=0{goto M
}
af=262
N: *_i32(a,uint32(b)+16)=af
bb= *(*int32)(unsafe.Add(a,_consts[36]))
Fn8291(m,bb,8910235,9,d,b+8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto v
I:aa=6
goto J
K:ad=6
goto L
M:af=6
goto N
}
func Fn8265(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,aE,b,aF,aG,aH,aI,K,aJ,q,i,aK,L,aL,r,N int32
var aM,aN,O,P,aO,aP,aQ,j,aR,Q,B,R,S,T,U,V int32
var c,f,W,aS,C,X,aT,aU,l,t,Y,Z,aV,aa,ab,ac int32
var aW,D,ad,aX,u,ae,aY,af,ag,aZ,a0,a1,k,a2,v,ah int32
var E,ai,aj,ak,al,am,d,g,an,n,a3,F,ao,a4,e,w int32
var ap,a5,a6,aq,ar,as,a7,at,au,av,a8,G,aw,a9,x,ax int32
var ba,ay,o,bb,bc,bd,H int32
var I,y,J,az,z,aA,aB,be,h,aC,aD,s,bf,p int64
_,_,_=aP,a0,bc
A=0
I=0
aE=m.G0
b=aE-16
m.G0=b
aF=1
*_u8(a,uint32(b)+11)=uint8(aF)
aG= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+11
aH=Fn11538(m,aG,9136256,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH== -1{goto b
}
K=int32(*_u8(a,uint32(b)+11))
aJ= *_i32(a,uint32(b)+12)
q= *_i32(a,uint32(aJ))
i= *_i32(a,uint32(q)+24)
if i<=0{goto f
}
if K&1==0{goto f
}
aK=int32(*_u8(a,uint32(q)+8))
if aK&4==0{goto j
}
aA=int64(*_u32(a,uint32(q)+20))
if aA!=0{h=aA
goto d
}
s=0
n=A
e:a3= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(a3))
ao= *_i32(a,uint32(F)+20)
if ao==0{p=s
o=n
goto c
}
a4= *_i32(a,uint32(F)+16)
e=a4
w=0
ap=ao
k:a5=int32(*_u8(a,uint32(F)+8))
if a5&4!=0{goto l
}
a6= *_i32(a,uint32(e)+16)
aq=a6
ar=w
as=e+32
m:a7=int32(*_u8(a,uint32(e)+8))
if a7!=0{goto n
}
o:ay=ap-1
if ay!=0{e=as
w=ar
ap=ay
goto k
}
p=s
o=n
c:bb= *(*int32)(unsafe.Add(a,_consts[38]))
bc=Fn11547(m,l1,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
H= *_i32(a,uint32(l1))
*_i64(a,uint32(H-16))= -1
*_i32(a,uint32(H-24))=o
*_i64(a,uint32(H-32))=p
b:m.G0=b+16
return
a:return
d:aC=4026531840
if uint64(aC)<=uint64(h){goto p
}
aD=h
q:k=Fn11476(m,base.I32_wrap_i64(aD),16,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if k==0{goto b
}
v=base.I32_wrap_i64(h)
if v==0{s=h
n=k
goto e
}
ah=v&7
if ah!=0{goto r
}
am=k
s:if uint32((v-1)&268435455)<7{s=h
n=k
goto e
}
d=am
t:g=1
*_i32(a,uint32(d+120))=g
*_i32(a,uint32(d+104))=g
*_i32(a,uint32(d+88))=g
*_i32(a,uint32(d+72))=g
*_i32(a,uint32(d+56))=g
*_i32(a,uint32(d+40))=g
*_i32(a,uint32(d+24))=g
*_i32(a,uint32(d+8))=g
an=d+128
if an!=k+v<<4{d=an
goto t
}
s=h
n=k
goto e
g:aZ= *(*int32)(unsafe.Add(a,_consts[39]))
a0=Fn11991(m,aZ,0,8528102,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
f:if i<=0{p=I
o=A
goto c
}
if K&1!=0{p=I
o=A
goto c
}
j=Fn11476(m,i,16,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if j==0{goto b
}
Q=i&7
if Q!=0{goto u
}
V=j
v:if 7<=uint32((i-1)&268435455){goto w
}
x:aB=base.I64_extend_i32_u(i)
aS= *_i32(a,uint32(b)+12)
C= *_i32(a,uint32(aS))
X= *_i32(a,uint32(C)+20)
if X==0{p=aB
o=j
goto c
}
aT= *_i32(a,uint32(C)+8)
aU= *_i32(a,uint32(C)+16)
l=aU
t=0
Y=X
y:Z=l+8
aV=int32(*_u8(a,uint32(Z)))
if aV!=0{goto z
}
af=t
A:ag=Y-1
if ag!=0{l=l+(32-aT<<2&16)
t=af
Y=ag
goto y
}
p=aB
o=j
goto c
j:L= *_i32(a,uint32(q)+20)
if L==0{goto B
}
aL= *_i32(a,uint32(q)+16)
r=aL+16
N=L<<5
y=I
C:aM=int32(*_u8(a,uint32(r-8)))
if aM!=0{goto D
}
z=y
E:O=32
P=N-O
if P!=0{r=r+O
N=P
y=z
goto C
}
if uint64(z)<9223372036854775807{goto F
}
aO= *(*int32)(unsafe.Add(a,_consts[39]))
aP=Fn11991(m,aO,0,9037344,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
B:h=1
goto d
D:aN= *_i32(a,uint32(r+8))
if aN!=0{goto g
}
J= *_i64(a,uint32(r))
if J<0{goto g
}
if uint64(y)<uint64(J){goto G
}
az=y
H:z=az
goto E
G:az=J
goto H
F:h=z+1
goto d
u:B=j
R=Q
I:S=1
*_i32(a,uint32(B+8))=S
T=B+16
U=R-S
if U!=0{B=T
R=U
goto I
}
V=T
goto v
w:c=V
J:f=1
*_i32(a,uint32(c+120))=f
*_i32(a,uint32(c+104))=f
*_i32(a,uint32(c+88))=f
*_i32(a,uint32(c+72))=f
*_i32(a,uint32(c+56))=f
*_i32(a,uint32(c+40))=f
*_i32(a,uint32(c+24))=f
*_i32(a,uint32(c+8))=f
W=c+128
if W!=j+i<<4{c=W
goto J
}
goto x
z:aa= *_i32(a,uint32(Z))
if aa&65280==0{u=l
goto h
}
if aa&255==10{goto K
}
D=l
L:ad= *_i32(a,uint32(D))
aX= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=aX+1
u=D
h:be= *_i64(a,uint32(u))
ae=j+t<<4
aY= *_i32(a,uint32(u)+8)
*_i32(a,uint32(ae)+8)=aY
*_i64(a,uint32(ae))=be
af=t+1
goto A
K:ab= *_i32(a,uint32(l))
ac=ab+8
aW=int32(*_u8(a,uint32(ab)+17))
if aW==0{u=ac
goto h
}
D=ac
goto L
p:aD=aC
goto q
r:E=k
ai=ah
M:aj=1
*_i32(a,uint32(E+8))=aj
ak=E+16
al=ai-aj
if al!=0{E=ak
ai=al
goto M
}
am=ak
goto s
l:aq=w
ar=w+1
as=e+16
goto m
n:at= *_i32(a,uint32(e)+8)
if at&65280==0{x=e
goto i
}
if at&255==10{goto N
}
G=e
O:aw= *_i32(a,uint32(G))
a9= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=a9+1
x=G
i:bf= *_i64(a,uint32(x))
ax=n+aq<<4
ba= *_i32(a,uint32(x)+8)
*_i32(a,uint32(ax)+8)=ba
*_i64(a,uint32(ax))=bf
goto o
N:au= *_i32(a,uint32(e))
av=au+8
a8=int32(*_u8(a,uint32(au)+17))
if a8==0{x=av
goto i
}
G=av
goto O
}
func Fn8491(m*base.Module,l0 int32,l1 int32){a:=m.M
var aq,b,I,ar,as,at,au,g,av,aw,k,ax,ay,w,az,aA int32
var aB,aC,aD,aE,J,d,l,aF,x,aG,K,aH,aI,aJ,L,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,c,y,aU,N,z,O,n int32
var o,P,aV,aW,Q,A,R,B,p,S,aX,aY,T,aZ,U,a0 int32
var V,W,q,a1,X,C,r,a2,a3,D,a4,a5,Y,a6,s,a7 int32
var a8,a9,ba,bb,bc,Z,aa,bd,be,bf,bg,bh,bi,ab,h,i int32
var bj,j,e,ac,bk,ad,bl,ae,bm,bn,t,bo,af,bp,bq,f int32
var br,bs,bt,E,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK int32
var F,ag,ah,bL,bM,G,bN,u,bO,bP,v,ai,aj,ak,H,al int64
var am,an,ao,ap int64
_,_=bJ,bL
aq=m.G0
b=aq-96
m.G0=b
I= *_i32(a,uint32(l0)+16)
ar= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+88
*_i32(a,uint32(b)+16)=b+92
as=Fn11538(m,ar,8635180,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto c
}
au= *_i32(a,uint32(b)+88)
if au==0{goto c
}
g= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+84)=g
av=Fn9432(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+80)=av
k= *_i32(a,uint32(b)+84)
ax=int32(*_u8(a,uint32(k)))
if ax!=120{goto b
}
*_i32(a,uint32(b)+84)=k+1
ay=int32(*_u8(a,uint32(k)+1))
if ay!=58{goto b
}
*_i32(a,uint32(b)+84)=k+2
w=Fn9439(m,b+80)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+88)
aB=Fn9440(m,w,b+84,g+aA,b+80)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto b
}
aD=int32(*_u8(a,uint32(w)+8))
if aD!=4{goto b
}
aE= *_i32(a,uint32(b)+84)
J=aE-1
*_i32(a,uint32(b)+84)=J
F= *_i64(a,uint32(w))
if F<0{goto b
}
if F!=0{goto o
}
f=J
p:br=int32(*_u8(a,uint32(f)))
if br!=59{goto b
}
*_i32(a,uint32(b)+84)=f+1
bs=int32(*_u8(a,uint32(f)+1))
if bs!=109{goto b
}
*_i32(a,uint32(b)+84)=f+2
bt=int32(*_u8(a,uint32(f)+2))
if bt!=58{goto b
}
*_i32(a,uint32(b)+84)=f+3
E=Fn9439(m,b+80)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(b)+88)
bw=Fn9440(m,E,b+84,g+bv,b+80)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{goto b
}
by=int32(*_u8(a,uint32(E)+8))
if by!=7{goto b
}
bz= *_i32(a,uint32(E))
Fn11546(m,I,bz)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(b)+80)
Fn9433(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
c:m.G0=b+96
return
a:return
b:bD= *_i32(a,uint32(b)+80)
Fn9433(m,bD)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+4)=bF
bG= *_i32(a,uint32(b)+84)
bH= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b))=bG-bH
bI= *(*int32)(unsafe.Add(a,_consts[40]))
bJ=Fn11991(m,bI,0,8582863,b)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
goto c
o:d=I-88
ag=F+1
q:l=Fn9439(m,b+80)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(b)+56)=0
x= *_i32(a,uint32(b)+84)
aG=int32(*_u8(a,uint32(x)))
if aG!=59{goto b
}
*_i32(a,uint32(b)+84)=x+1
K=int32(*_u8(a,uint32(x)+1))
switch K-67{case 0,12:goto r
case 1,2,3,4,5,6,7,8,9,10,11:goto b
default:}
if K!=114{goto b
}
r:aH= *_i32(a,uint32(b)+88)
aI=Fn9440(m,l,b+84,g+aH,b+80)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{goto b
}
L= *_i32(a,uint32(b)+84)
aK=int32(*_u8(a,uint32(L)))
if aK==44{goto s
}
t:aO=int32(*_u8(a,uint32(l)+8))
if aO!=8{goto f
}
aP= *_i32(a,uint32(l))
aQ=Fn8471(m,b- -64,d,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ== -1{goto u
}
c= *_i32(a,uint32(b)+72)
if c!=0{goto v
}
u= *_i64(a,uint32(b)+64)
S=0
aX=int32(*_u8(a,uint32(d)+8))
if aX&4!=0{goto w
}
U= *_i32(a,uint32(d)+16)
a0= *_i32(a,uint32(d)+12)
V= *_i32(a,uint32(U+(a0|base.I32_wrap_i64(u))<<2))
if V== -1{C=S
goto d
}
W=V
x:q=W+U
bP= *_i64(a,uint32(q)+16)
if bP!=u{goto g
}
a1= *_i32(a,uint32(q)+24)
if a1!=0{goto g
}
r=q
h:if r==0{goto i
}
a2= *_i32(a,uint32(r))
s=a2
y:a7=int32(*_u8(a,uint32(s)+16))
if a7!=0{goto z
}
A:a9= *_i32(a,uint32(s))
*_i32(a,uint32(b)+40)=776
*_i32(a,uint32(b)+32)=a9
Fn9438(m,b+80,b+32)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
i:bb= *_i32(a,uint32(l))
bc=int32(*_u8(a,uint32(b)+56))
if bc!=0{goto B
}
Z=0
C:aa=Fn8469(m,d,bb,Z)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if aa!=0{goto D
}
Fn13803(m,b+48)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[1]))
if bf==0{goto b
}
E:bg= *_i32(a,uint32(b)+80)
Fn9433(m,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto c
F:bq= *_i32(a,uint32(b)+84)
f=bq
goto p
D:ab=48
h=b+ab
i=aa+8
bj= *_i32(a,uint32(b+80))
j=bj+ab
G:v= *_i64(a,uint32(j))
if v<=0{goto j
}
ai=v&3
aj=0
if 4<=uint64(v){goto H
}
al=aj
I:t=j+base.I32_wrap_i64(al)<<2+12
am=ai
J:bo= *_i32(a,uint32(t))
if h==bo{goto K
}
L:an=am-1
if an!=0{t=t+4
am=an
goto J
}
j:af= *_i32(a,uint32(j)+8)
if af!=0{j=af
goto G
}
Fn13803(m,b+48)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
ao=1
ap=ag-ao
if uint64(ao)<uint64(ap){ag=ap
goto q
}
goto F
f:Fn13803(m,b+48)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
s: *_i32(a,uint32(b)+84)=L+1
aL= *_i32(a,uint32(b)+88)
aM=Fn9440(m,b+48,b+84,g+aL,b+80)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto f
}
goto t
u:Fn13803(m,b+48)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *(*int32)(unsafe.Add(a,_consts[1]))
if aT!=0{goto E
}
goto b
k:a4=int32(*_u8(a,uint32(c)+4))
if a4&64!=0{goto l
}
a5= *_i32(a,uint32(c))
Y=a5-1
*_i32(a,uint32(c))=Y
if Y!=0{goto l
}
Fn11415(m,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
l:if D==0{goto i
}
s=D
goto y
M:a3= *_i32(a,uint32(p))
D=a3
goto k
v:ah= *_i64(a,uint32(c)+8)
if ah==0{goto N
}
G=ah
O:y= *_i32(a,uint32(d)+16)
aU= *_i32(a,uint32(d)+12)
N= *_i32(a,uint32(y+(aU|base.I32_wrap_i64(G))<<2))
if N== -1{goto P
}
z=N+y
O= *_i32(a,uint32(z)+24)
if O==c{B=z
goto m
}
n=z
o=O
Q:bN= *_i64(a,uint32(n)+16)
if bN!=G{goto e
}
if o==0{goto e
}
P= *_i32(a,uint32(o)+16)
aV= *_i32(a,uint32(c)+16)
if P!=aV{goto e
}
aW=Fn37983(m,o+20,c+20,P)
a=m.M
if aW==0{B=n
goto m
}
e:Q= *_i32(a,uint32(n)+12)
if Q== -1{goto R
}
A=Q+y
R= *_i32(a,uint32(A)+24)
if R!=c{n=A
o=R
goto Q
}
B=A
m:p=B
n:if p!=0{goto M
}
D=0
goto k
N:bL=Fn13772(m,c)
a=m.M
bM= *_i64(a,uint32(c)+8)
G=bM
goto O
P:p=0
goto n
R:p=0
goto n
d:r=C
goto h
w:bO=int64(*_u32(a,uint32(d)+20))
if uint64(u)<uint64(bO){goto S
}
T:r=0
goto h
S:aY= *_i32(a,uint32(d)+16)
T=aY+base.I32_wrap_i64(u)<<4
aZ=int32(*_u8(a,uint32(T)+8))
if aZ!=0{C=T
goto d
}
goto T
U:C=S
goto d
g:X= *_i32(a,uint32(q)+12)
if X!= -1{W=X
goto x
}
goto U
z:Fn9438(m,b+80,s+8)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto A
B:Z=b+48
goto C
H:e=j+24
ak=aj
V:ac=e-12
bk= *_i32(a,uint32(ac))
if h==bk{goto W
}
X:ad=e-8
bl= *_i32(a,uint32(ad))
if h==bl{goto Y
}
Z:ae=e-4
bm= *_i32(a,uint32(ae))
if h==bm{goto aa
}
ab:bn= *_i32(a,uint32(e))
if h==bn{goto ac
}
ad:H=ak+4
if v&9223372036854775804!=H{e=e+16
ak=H
goto V
}
if ai==0{goto j
}
al=H
goto I
W: *_i32(a,uint32(ac))=i
goto X
Y: *_i32(a,uint32(ad))=i
goto Z
aa: *_i32(a,uint32(ae))=i
goto ab
ac: *_i32(a,uint32(e))=i
goto ad
K: *_i32(a,uint32(t))=i
goto L
}
func Fn10160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var I,ak,d,c,al,am,an,ao,ap,n,aq,ar,as,at,au,J int32
var av,w,aw,ax,ay,x,az,aA,aB,aC,y,aD,K,aE,aF,z int32
var o,aG,aH,aI,aJ,p,b,e,q,aK,i,aL,r,aM,aN,aO int32
var aP,C,aQ,aR,aS,aT,aU,aV,A,L,s,D,aW,aX,aY,N int32
var aZ,a0,a1,a2,a3,O,a4,a5,a6,a7,a8,P,a9,ba,Q,bb int32
var t,l,R,S,E,bc,f,bd,F,be,bf,bg,bh,bi,bj,bk int32
var bl,T,U,h,j,V,bm,k,bn,bo,bp,bq,br,bs,bt,W int32
var bu,X,B,Y,bv,bw,Z,aa,bx,u,g,ab,ac,G,by,bz int32
var bA,ad,ae,bB,af,ag,ah,bC,bD,bE,ai,bF,v,bG,bH,bI int32
var bJ,bK,bL,bM int32
var bN,bO,bP,bQ,H,aj int64
_,_,_=aT,a6,bK
I=0
ak=m.G0
d=ak-32
m.G0=d
c=Fn11470(m,1,16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn13254(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=am
bN= *_i64(a,uint32(l1)+88)
bO= *(*int64)(unsafe.Add(a,_consts[41]))
Fn11553(m,c,8930911,4,base.F64_div(base.F64_convert_i64_u(bN-bO),float64(1e+09)))
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
bP=int64(*_i32(a,uint32(l1)+76))
Fn11550(m,c,8402641,6,bP)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
n= *_i32(a,uint32(l1)+8)
if n!=0{goto g
}
h:at= *_i32(a,uint32(l1))
if at!=0{goto i
}
j:x= *_i32(a,uint32(l1)+72)
az=int32(*_u8(a,uint32(x)+4))
if az&64==0{goto k
}
l:Fn11554(m,c,8947381,4,x)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
bQ=int64(*_i32(a,uint32(l1)+68))
Fn11550(m,c,8928476,4,bQ)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
y=int32(*_u16(a,uint32(l1)+30))
if y==0{goto m
}
aD= *_i32(a,uint32(l1)+32)
K=aD+y<<5
aE= *_i32(a,uint32(K-8))
if aE==0{z=y
goto e
}
aF=int32(*_u8(a,uint32(K-16)))
z=y-base.B2i32(aF==0)
e:o=Fn11470(m,1,16)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=Fn13254(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(o)+8)=775
*_i32(a,uint32(o))=aH
Fn11557(m,c,8570074,6,o)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if z!=0{goto n
}
V=o
o:Fn11415(m,V)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if l3==0{goto c
}
k= *_i32(a,uint32(l1)+148)
if k==0{goto c
}
bn=int32(*_u8(a,uint32(k)))
if bn!=2{goto c
}
bo= *_i32(a,uint32(k)+80)
if bo==0{goto c
}
bp=int32(*_u8(a,uint32(l1)+16))
if bp&16!=0{goto c
}
bq= *_i32(a,uint32(l1)+44)
br=Fn13254(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
*_i32(a,uint32(d)+24)=775
*_i32(a,uint32(d)+16)=br
Fn11557(m,c,8593273,9,d+16)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[42]))=l2
if l2!=0{goto p
}
W=0
q: *(*int32)(unsafe.Add(a,_consts[43]))=W
*(*int32)(unsafe.Add(a,_consts[44]))=bq
bu= *_i32(a,uint32(k)+60)
if bu==0{goto c
}
X=0
B=X
Y=X
r:bv= *_i32(a,uint32(k)+80)
bw= *_i32(a,uint32(bv+B))
Z=20
aa=bw+Z
bx=0
u=Fn37997(m,aa)
a=m.M
g=Fn38022(m,Z)
a=m.M
*_u8(a,uint32(g)+16)=uint8(bx)
ab=1
*_i32(a,uint32(g)+12)=ab
ac=u+ab
*_i32(a,uint32(g)+4)=ac
*_i32(a,uint32(g))=u
G=Fn38022(m,ac)
a=m.M
*_i32(a,uint32(g)+8)=G
if u!=0{goto s
}
t:by=0
*_u8(a,uint32(u+G))=uint8(by)
Fn9966(m,d,g)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(g)+12)
ad=bA-1
*_i32(a,uint32(g)+12)=ad
if ad==0{goto u
}
v:bB= *_i32(a,uint32(k)+80)
af= *_i32(a,uint32(bB+B))
ag=af+20
ah= *_i32(a,uint32(af)+16)
bC=int32(*_u8(a,uint32(d)+8))
if bC==0{goto w
}
Fn11557(m,d+16,ag,ah,d)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
x:ai=Y+1
bF= *_i32(a,uint32(k)+60)
if uint32(ai)<uint32(bF){B=B+4
Y=ai
goto r
}
c:v= *_i32(a,uint32(l1)+12)
if v!=0{goto y
}
z:bJ= *_i32(a,uint32(l0))
bK=Fn13301(m,bJ,c)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn11415(m,c)
a=m.M
bM=m.ExcPending
if bM==0{m.G0=d+32
return
}
a:return
g:aq=int32(*_u8(a,uint32(n)+4))
if aq&64==0{goto A
}
B:Fn11554(m,c,8721985,8,n)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto h
A:ar= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ar+1
goto B
i:au= *_i32(a,uint32(l1)+16)
if au==2{goto C
}
J=9114112
D:Fn11555(m,c,8922776,4,J)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
w= *_i32(a,uint32(l1))
aw=int32(*_u8(a,uint32(w)+4))
if aw&64==0{goto E
}
F:Fn11554(m,c,8549002,5,w)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto j
C:J=9113645
goto D
E:ax= *_i32(a,uint32(w))
*_i32(a,uint32(w))=ax+1
goto F
k:aA= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aA+1
goto l
m:z=0
goto e
n:p=0
b=o
e=I
q=I
H=0
G:aK= *_i32(a,uint32(l1)+32)
i=aK+p
aL= *_i32(a,uint32(i+24))
if aL!=0{goto H
}
if l4!=0{goto I
}
a8=int32(*_u8(a,uint32(i+16)))
if a8!=0{goto J
}
Q=9335120
bb=0
t=Fn37997(m,Q)
a=m.M
l=Fn38022(m,20)
a=m.M
*_u8(a,uint32(l)+16)=uint8(bb)
R=1
*_i32(a,uint32(l)+12)=R
S=t+R
*_i32(a,uint32(l)+4)=S
*_i32(a,uint32(l))=t
E=Fn38022(m,S)
a=m.M
*_i32(a,uint32(l)+8)=E
if t!=0{goto K
}
L:bc=0
*_u8(a,uint32(t+E))=uint8(bc)
f=l
M:bd= *_i32(a,uint32(l1)+32)
F= *_i32(a,uint32(bd+p))
if F==0{goto d
}
if e!=0{goto d
}
if f==0{goto d
}
be= *_i32(a,uint32(F)+16)
bf= *_i32(a,uint32(f)+8)
bg= *_i32(a,uint32(f))
Fn11556(m,b,F+20,be,bf,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
N:bl= *_i32(a,uint32(f)+12)
T=bl-1
*_i32(a,uint32(f)+12)=T
if T==0{goto O
}
P:h=b
j=e
b:aj=H+1
if base.I64_extend_i32_u(z)!=aj{p=p+32
b=h
e=j
q=q+1
H=aj
goto G
}
V=h
goto o
H:r=Fn11470(m,1,16)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn13254(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(r)+8)=775
*_i32(a,uint32(r))=aN
aP= *_i32(a,uint32(l1)+32)
C= *_i32(a,uint32(aP+p))
if C!=0{goto Q
}
aS= *_i32(a,uint32(b))
aT=Fn13303(m,aS,H,r)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
R:Fn11415(m,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
h=r
j=1
goto b
Q:aQ= *_i32(a,uint32(C)+16)
Fn11557(m,b,C+20,aQ,r)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto R
I:A=i+8
L=int32(*_u8(a,uint32(i+16)))
s= *_i32(a,uint32(i))
if s==0{goto f
}
if e!=0{goto f
}
D=0
switch L{case 0:goto S
default:case 9:h=b
j=D
goto b
}
aY=int32(*_u8(a,uint32(i+17)))
if aY!=0{goto T
}
U:a0= *_i32(a,uint32(s)+16)
Fn11557(m,b,s+20,a0,A)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
h=b
j=D
goto b
f:switch L{case 0:goto V
default:case 9:h=b
j=e
goto b
}
a3=int32(*_u8(a,uint32(i+17)))
if a3!=0{goto W
}
X:a5= *_i32(a,uint32(b))
a6=Fn13303(m,a5,base.I64_extend_i32_u(q-e),A)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
h=b
j=e
goto b
S:aW= *_i32(a,uint32(s)+16)
Fn11551(m,b,s+20,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h=b
j=D
goto b
T:N= *_i32(a,uint32(A))
aZ= *_i32(a,uint32(N))
*_i32(a,uint32(N))=aZ+1
goto U
V:Fn11559(m,b,base.I64_extend_i32_u(q-e))
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
h=b
j=e
goto b
W:O= *_i32(a,uint32(A))
a4= *_i32(a,uint32(O))
*_i32(a,uint32(O))=a4+1
goto X
J:P=0
a9=Fn9978(m,i+8,P,P)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
f=a9
goto M
K:base.MemoryCopy(m,E,Q,t)
goto L
d:bi= *_i32(a,uint32(f)+8)
bj= *_i32(a,uint32(f))
Fn11564(m,b,base.I64_extend_i32_u(q-e),bi,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto N
O:U= *_i32(a,uint32(f)+8)
if U!=0{goto Y
}
Z:Fn38023(m,f)
a=m.M
goto P
Y:Fn38023(m,U)
a=m.M
goto Z
p:W=l2+16
goto q
s:base.MemoryCopy(m,G,aa,u)
goto t
u:ae= *_i32(a,uint32(g)+8)
if ae!=0{goto aa
}
ab:Fn38023(m,g)
a=m.M
goto v
aa:Fn38023(m,ae)
a=m.M
goto ab
w:Fn11551(m,d+16,ag,ah)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto x
y:bG=int32(*_u8(a,uint32(v)+4))
if bG&64==0{goto ac
}
ad:Fn11554(m,c,8934680,16,v)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto z
ac:bH= *_i32(a,uint32(v))
*_i32(a,uint32(v))=bH+1
goto ad
}
func Fn10513(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var d,ad,b,ae,C,af,w,ag,ah,e,D,ai,l,x,aj,ak int32
var f,g,al,am,an,E,ao,ap,h,F,p,y,G,H,aq,z int32
var I,ar,J,as,q,at,K,au,L,N,av,aw,j,ax,ay,az int32
var aA,aB,O,n,aC,aD,aE,aF,aG,aH,aI,aJ,P,c,A,aK int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,Q,R,aU,S,aV,aW,aX int32
var aY,aZ,T,a0,a1,a2,a3,a4,a5,a6,U,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,V,k,bh,bi,W,o,bj,bk,r,bl,bm int32
var bn,bo,bp,bq,br,bs,bt,bu,X,bv,Y,bw,bx,by,bz,bA int32
var bB,bC,bD,bE,s,bF,bG,bH,bI,Z,bJ,bK,bL,t,bM,i int32
var bN,u,v,bO,aa int32
var ab,B,bP,ac int64
_,_,_,_,_,_,_,_,_=ag,ao,ay,aA,br,bt,bx,bz,bD
d=0
ad=m.G0
b=ad-12624
m.G0=b
if l3<0{goto o
}
B=l3
p:C=Fn11434(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
w=0
*_u8(a,uint32(C))=uint8(w)
*_i32(a,uint32(b)+104)=C
*_i32(a,uint32(b)+108)=w
ag=Fn13812(m,b+104,l2,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e= *_i32(a,uint32(b)+104)
if e==0{u=e
v=d
goto f
}
D= *_i32(a,uint32(b)+108)
if D==0{u=e
v=d
goto f
}
ai=int32(*_u8(a,uint32(e)))
if ai!=47{goto q
}
f=e+1
g:g=Fn37997(m,f)
a=m.M
if 4095<uint32(g){u=e
v=d
goto f
}
al=Fn37510(m,l0,B,0,b+12416)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{i=d
goto c
}
if uint32(g)<2{goto i
}
an=int32(*_u8(a,uint32(f+g-1)))
if an!=47{goto i
}
*_i32(a,uint32(b)+52)=f
*_i32(a,uint32(b)+48)=l1
E=0
ao=Fn13850(m,b+4216,E,8609615,b+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c=f
A=E
r:aK= *_i32(a,uint32(b)+uint32(_consts[45]))
aL=Fn11238(m,aK,2,b+12480,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if 0<=aL{goto j
}
aN= *_i32(a,uint32(b)+uint32(_consts[45]))
aO=Fn11237(m,aN,511,9,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto j
}
aQ= *_i32(a,uint32(b)+uint32(_consts[45]))
Fn11415(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if A==0{goto b
}
aS=int32(*_u8(a,uint32(c)+4))
if aS&64!=0{goto b
}
aT= *_i32(a,uint32(c))
Q=aT-1
*_i32(a,uint32(c))=Q
if Q==0{t=c
goto d
}
b:i=d
c:bN= *_i32(a,uint32(b)+104)
u=bN
v=i
f:Fn11415(m,u)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aa=v
s:m.G0=b+12624
return aa
o:ab=Fn37439(m,l0,l2,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ab<0{aa=d
goto s
}
B=ab
goto p
a:return 0
q:l=D
t:x=l+e
aj=int32(*_u8(a,uint32(x)))
if aj!=47{goto u
}
if l==1{f=e
goto g
}
ak=int32(*_u8(a,uint32(x-1)))
if ak==46{f=x+1
goto g
}
v:l=l-1
goto t
u:if l!=1{goto v
}
f=e
goto g
d:Fn11415(m,t)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
i:if g!=0{goto w
}
x:h=b+112
F=0
if g==F{goto y
}
p=h+g
y=F
z:G=y+(p-1)
if uint32(G)<uint32(h){goto A
}
H=y-1
aq=int32(*_u8(a,uint32(G)))
if aq==47{y=H
goto z
}
z=H
B:I=z+(p-1)
if uint32(I)<uint32(h){goto C
}
J=z-1
as=int32(*_u8(a,uint32(I)))
if as!=47{z=J
goto B
}
q=J
D:at=int32(*_u8(a,uint32(q+p)))
if at!=47{goto E
}
K=q-1
if uint32(h)<=uint32(p+K){q=K
goto D
}
au=47
*_u16(a,uint32(h))=uint16(au)
j=1
e:if j!=0{goto F
}
G: *_i32(a,uint32(b)+64)=l1
ay=Fn13850(m,b+4216,0,8635152,b- -64)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
H:O=0
n=Fn9274(m,f,g,O,O)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+uint32(_consts[45]))
aE=Fn10881(m,aD)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto I
}
aG= *_i32(a,uint32(b)+uint32(_consts[45]))
Fn11415(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(n)+4))
if aI&64!=0{goto b
}
aJ= *_i32(a,uint32(n))
P=aJ-1
*_i32(a,uint32(n))=P
if P!=0{goto b
}
t=n
goto d
w:base.MemoryCopy(m,b+112,f,g)
goto x
k: *_i32(a,uint32(b)+80)=l1
*_i32(a,uint32(b)+84)=b+112
aA=Fn13850(m,b+4216,0,8609615,b+80)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto H
y:j=0
goto e
A:aw=47
*_u16(a,uint32(h))=uint16(aw)
j=1
goto e
C:ar=46
*_u16(a,uint32(h))=uint16(ar)
j=1
goto e
E:L=g+q
N=1
av=0
*_u8(a,uint32(L+h+N))=uint8(av)
j=L+N
goto e
F:if j!=1{goto k
}
ax=int32(*_u8(a,uint32(b)+112))
if ax!=46{goto k
}
goto G
I:c=n
A=1
goto r
j:R= *_i32(a,uint32(b)+uint32(_consts[45]))
if A==0{goto J
}
*_i32(a,uint32(b)+32)=R
*_i32(a,uint32(b)+36)=c+20
S=Fn13850(m,b+4220,0,8609615,b+32)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if S==0{goto K
}
if 4097<=uint32(S){goto L
}
a8= *_i32(a,uint32(b)+uint32(_consts[46]))
a9=Fn10881(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=0{goto M
}
k=Fn37423(m,l0,B,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if k==0{s=d
goto h
}
bi= *_i32(a,uint32(b)+uint32(_consts[46]))
W=0
o=Fn11241(m,bi,9140521,8,W,W)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if o!=0{goto l
}
bD=Fn37412(m,k)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
s=d
h:bF= *_i32(a,uint32(b)+uint32(_consts[46]))
Fn11415(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH=int32(*_u8(a,uint32(c)+4))
if bH&64!=0{goto m
}
bI= *_i32(a,uint32(c))
Z=bI-1
*_i32(a,uint32(c))=Z
if Z!=0{goto m
}
Fn11415(m,c)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
m:bK= *_i32(a,uint32(b)+uint32(_consts[45]))
Fn11415(m,bK)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
i=s
goto c
J:Fn11415(m,R)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
i=1
goto c
K:aW= *_i32(a,uint32(b)+uint32(_consts[45]))
Fn11415(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(c)+4))
if aY&64!=0{goto b
}
aZ= *_i32(a,uint32(c))
T=aZ-1
*_i32(a,uint32(c))=T
if T==0{t=c
goto d
}
goto b
L: *_i32(a,uint32(b))=4096
Fn10898(m,0,2,9526802,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *_i32(a,uint32(b)+uint32(_consts[46]))
Fn11415(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3= *_i32(a,uint32(b)+uint32(_consts[45]))
Fn11415(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=int32(*_u8(a,uint32(c)+4))
if a5&64!=0{i=d
goto c
}
a6= *_i32(a,uint32(c))
U=a6-1
*_i32(a,uint32(c))=U
if U!=0{i=d
goto c
}
Fn11415(m,c)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
i=d
goto c
M:bb= *_i32(a,uint32(b)+uint32(_consts[46]))
Fn11415(m,bb)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(b)+uint32(_consts[45]))
Fn11415(m,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf=int32(*_u8(a,uint32(c)+4))
if bf&64!=0{goto b
}
bg= *_i32(a,uint32(c))
V=bg-1
*_i32(a,uint32(c))=V
if V==0{t=c
goto d
}
goto b
l:bP=Fn37425(m,k,b+4224,8192)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
r=base.I32_wrap_i64(bP)
if 0<r{goto N
}
if 0<=r{goto O
}
P:bn=Fn10514(m,k,b+88)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn!=0{goto Q
}
R:br=Fn11207(m,o,3)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt=Fn37412(m,k)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
s=d
goto h
O:X= *_i32(a,uint32(o)+56)
bv= *_i32(a,uint32(X))
Y= *_i32(a,uint32(bv)+40)
if Y!=0{goto S
}
n:bz=Fn11207(m,o,3)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB=Fn37412(m,k)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
s=base.B2i32(bB==0)
goto h
N:bl=Fn11217(m,o,b+4224,r)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==r{goto l
}
goto P
Q: *_i32(a,uint32(b)+16)=l2
bp= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+20)=bp
Fn10898(m,0,2,9594474,b+16)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto R
S:ac= *_i64(a,uint32(b)+uint32(_consts[47]))
*_i64(a,uint32(b)+96)=ac
*_i64(a,uint32(b)+88)=ac
bw= *_i32(a,uint32(b)+uint32(_consts[46]))
bx=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,X,bw,1,b+88,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto n
goto n
}
func Fn11241(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var v,X,Y,Z,c,aa,C,w,ab,D,ac,ad,ae,af,ag,ah int32
var ai,aj,q,ak,E,F,j,f,d,k,al,G,am,an,H,ao int32
var I,ap,J,aq,K,n,ar,as,at,au,o,av,aw,ax,b,ay int32
var az,aA,aB,aC,L,aD,aE,aF,aG,e,x,aH,aI,aJ,aK,aL int32
var aM,aN,y,aO,aP,z,aQ,N,p,aR,aS,aT,aU,aV,aW,u int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,r,a7,A,a8,a9,ba int32
var bb,bc,bd,be,B,O,bf,bg,bh,bi,P,bj,Q,R,bk,S int32
var bl,bm,g,h,bn,l,i,bo,bp,T,bq,s,br,bs,U,bt int32
var V,t int32
var bu,W,bv int64
_,_,_,_,_=aE,a0,a2,a5,bg
v=0
X=m.G0
Y=m.G4
if X-Y<65536{goto q
}
Z=m.G0
c=Z-32
m.G0=c
if l3!=0{goto r
}
w=v
s:if l0!=0{goto t
}
u:D=0
Fn13880(m,8395357,D)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
t=D
d:m.G0=c+32
return t
q:base.Wasm_trap_unreachable()
for{}
r:if l2&65536!=0{goto v
}
C=v
w: *_i32(a,uint32(l3))=0
w=C
goto s
v:aa= *_i32(a,uint32(l3))
C=aa
goto w
x:if l2&1!=0{goto y
}
j=l0
f=v
d=l2
z: *_i32(a,uint32(c)+28)=j
k=Fn11236(m,j,c+28,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if k==0{goto A
}
if d&256==0{goto i
}
an= *_i32(a,uint32(k)+8)
if an!=0{goto i
}
H=0
Fn11192(m,k,l4,d,2,1,44,8603724,H)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
l=H
i=f
c:if i==0{goto g
}
bo=int32(*_u8(a,uint32(i)+4))
if bo&64!=0{goto g
}
bp= *_i32(a,uint32(i))
T=bp-1
*_i32(a,uint32(i))=T
if T!=0{goto g
}
Fn11415(m,i)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g:if l3==0{t=l
goto d
}
if l!=0{t=l
goto d
}
s= *_i32(a,uint32(l3))
if s==0{goto B
}
br=int32(*_u8(a,uint32(s)+4))
if br&64!=0{goto j
}
bs= *_i32(a,uint32(s))
U=bs-1
*_i32(a,uint32(s))=U
if U!=0{goto j
}
Fn11415(m,s)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
j:V=0
*_i32(a,uint32(l3))=V
t=V
goto d
t:ab=int32(*_u8(a,uint32(l0)))
if ab!=0{goto x
}
goto u
a:return 0
y:if w!=0{goto C
}
ag=Fn37997(m,l0)
a=m.M
ah= *(*int32)(unsafe.Add(a,_consts[49]))
ai=Fn10882(m,l0,ag,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
q=ai
D:ak= *(*int32)(unsafe.Add(a,_consts[1]))
if ak!=0{l=0
i=q
goto c
}
if q!=0{goto E
}
E=l0
F:if q!=0{goto G
}
F=l2
H:j=E
f=q
d=F
goto z
C:ad= *(*int32)(unsafe.Add(a,_consts[48]))
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,w)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
q=ae
goto D
E:E=q+20
goto F
G:F=l2&-16386|16384
goto H
A:G=0
Fn11189(m,9151078,l4,d,21,9005142,G)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
l=G
i=f
goto c
i:I= *_i32(a,uint32(k))
ap= *_i32(a,uint32(I))
if ap==0{goto I
}
K= *_i32(a,uint32(I)+20)
n=l2&2048
if n!=0{goto J
}
at=Fn11471(m,K)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
o=at
K:av= *_i32(a,uint32(c)+28)
aw= *_i32(a,uint32(k))
ax= *_i32(a,uint32(aw))
b=m.T0[ax].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,k,av,l1,d&-9,l3,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if b==0{goto L
}
Fn11198(m,o)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if n==0{goto k
}
aC=int32(*_u8(a,uint32(b)+80))
if aC&1!=0{goto k
}
L=0
Fn11192(m,k,l4,d,2,1,41,8570103,L)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn11207(m,b,3)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn38023(m,o)
a=m.M
l=L
i=f
goto c
I:J=0
Fn11192(m,k,l4,d,2,1,40,8761903,J)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
l=J
i=f
goto c
J:ar=Fn11493(m,K)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
o=ar
goto K
b:if n!=0{goto M
}
Fn11415(m,o)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
l=g
i=h
goto c
L:if d&8!=0{goto N
}
O:Fn11198(m,o)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g=0
h=f
goto b
N:Fn11197(m,o,l4,8782418)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto O
k: *_i32(a,uint32(b)+56)=k
if l3==0{e=f
goto h
}
if f==0{e=f
goto h
}
aG= *_i32(a,uint32(l3))
if aG!=0{e=f
goto h
}
*_i32(a,uint32(l3))=f
e=0
h:x= *_i32(a,uint32(b)+112)
if x!=0{goto P
}
if n==0{goto l
}
aJ=Fn11493(m,j)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
y=aJ
m: *_i32(a,uint32(b)+112)=y
if l4==0{goto e
}
aO= *_i32(a,uint32(b)+116)
if aO!=0{goto e
}
if n!=0{goto e
}
aP= *(*int32)(unsafe.Add(a,_consts[50]))
if l4==aP{goto e
}
z= *_i32(a,uint32(l4)+24)
*_i32(a,uint32(b)+116)=z
aQ= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aQ+1
e:if d&16!=0{goto Q
}
bi= *_i32(a,uint32(b))
P= *_i32(a,uint32(bi)+20)
if P==0{g=b
h=e
goto b
}
bj=int32(*_u8(a,uint32(b)+100))
if bj&1!=0{g=b
h=e
goto b
}
Q=97
R=Fn37989(m,l1,Q)
a=m.M
bk=int32(*_u8(a,uint32(R)))
if bk==Q{goto R
}
S=0
S:if S==0{g=b
h=e
goto b
}
bu= *_i64(a,uint32(b)+120)
if bu!=0{g=b
h=e
goto b
}
W=0
*_i64(a,uint32(c)+16)=W
bl=m.T0[P].(func(*base.Module,int32,int64,int32,int32)int32)(m,b,W,1,c+16)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl!=0{g=b
h=e
goto b
}
bv= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+120)=bv
g=b
h=e
goto b
l:aM=Fn11471(m,j)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
y=aM
goto m
T:Fn11415(m,x)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto l
P:if n==0{goto T
}
Fn38023(m,x)
a=m.M
aH=Fn11493(m,j)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
y=aH
goto m
Q:N=int32(uint32(d)>>5)&1
p=c+16
if p==0{r=2
goto f
}
*_i32(a,uint32(p))=0
if N&2!=0{goto n
}
aR= *_i32(a,uint32(b))
aS= *_i32(a,uint32(aR)+20)
if aS==0{goto n
}
*_i32(a,uint32(p))=b
r=0
f:switch r{case 0:g=b
h=e
goto b
case 1:goto U
default:}
*_i32(a,uint32(c))=j
Fn11192(m,k,l4,d,2,1,6,8633611,c)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=Fn11207(m,b,3)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
g=0
h=e
goto b
U:a7= *_i32(a,uint32(c)+16)
A= *_i32(a,uint32(a7)+112)
if A!=0{goto V
}
if n==0{goto o
}
ba=Fn11493(m,j)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
B=ba
p:O= *_i32(a,uint32(c)+16)
*_i32(a,uint32(O)+112)=B
g=O
h=e
goto b
n:if N&1!=0{goto W
}
aV=Fn11157(m,0,2097152)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
u=aV
X: *_i32(a,uint32(p))=u
if u==0{r=2
goto f
}
aX=Fn11230(m,b,u,-1,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto Y
}
a2=Fn11207(m,b,3)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(p))
a5=Fn11225(m,a4,0,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
r=1
goto f
W:aT=Fn11160(m,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
u=aT
goto X
Y:aZ= *_i32(a,uint32(p))
a0=Fn11207(m,aZ,3)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(p))=0
r=3
goto f
o:bd=Fn11471(m,j)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
B=bd
goto p
Z:Fn11415(m,A)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto o
V:if n==0{goto Z
}
Fn38023(m,A)
a=m.M
a8=Fn11493(m,j)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
B=a8
goto p
R:S=R
goto S
M:Fn38023(m,o)
a=m.M
l=g
i=h
goto c
B:t=0
goto d
}
func Fn11413(m*base.Module,l0 int32)int32{var a,b,c int32
a=Fn38022(m,l0)
if a!=0{b=0
}else{b=l0
}
if b==0{return a
}
Fn11422(m)
c=m.ExcPending
if c!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn12310(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aA,aB,aC,f,aD,x,aE,aF,o,T,U,aG,aH,b,V,W int32
var aI,X,c,Y,aJ,aK,q,aL,r,aM,aN,i,aO,y,aP,aQ int32
var d,z,aR,aS,aT,aU,j,Z,aV,aa,aW,A,B,aX,ab,C int32
var ac,s,t,ad,aY,aZ,ae,D,af,E,u,ag,a0,a1,a2,ah int32
var ai,a3,a4,F,aj,a5,k,a6,a7,a8,a9,G,ba,bb,H,ak int32
var bc,I,bd,al,be,bf,bg,J,am,K,bh,bi,bj,g,bk,bl int32
var L,bm,bn,bo,bp,bq,an,br,N,bs,h,bt,bu,v,O,bv int32
var ao,bw,p,bx,P,by,bz,Q,ap,bA,l,bB,bC,bD,bE,aq int32
var bF,bG,bH,bI,bJ,bK,e,bL,ar,as,at,bM,R,au,bN,w int32
var bO,av,bP,n,bQ,aw,bR,bS,bT,bU,S,bV,ax,bW,ay,bX int32
var bY,bZ int32
var az,b0,b1 int64
_,_=aT,a7
aA=m.G0
aB=m.G4
if aA-aB<65536{goto q
}
aC=m.G0
f=aC-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
aD= *_i32(a,uint32(l1)+4)
x=l0+aD
aE=int32(*_u8(a,uint32(x)+8))
if aE==12{goto r
}
o=x
s:T= *_i32(a,uint32(l1)+32)
U=l0+T
aG=int32(*_u8(a,uint32(U)+8))
if aG==0{goto t
}
b=U
u:V=int32(*_u8(a,uint32(o)+8))
if V!=8{goto v
}
X=o
w:c= *_i32(a,uint32(X))
Y= *_i32(a,uint32(c)+16)
aJ= *_i32(a,uint32(l0)+40)
aK= *_i32(a,uint32(l1)+16)
q=aJ+aK
aL= *_i32(a,uint32(q))
if Y!=aL{l=c
goto c
}
r= *_i32(a,uint32(q)+4)
if 16<=r{goto x
}
if r<0{goto y
}
if r&4==0{l=c
goto c
}
I= *_i32(a,uint32(q)+8)
bd= *_i32(a,uint32(I)+28)
if bd&33554431!=0{goto z
}
al=0
A:be= *_i32(a,uint32(I))
J=al
am=be
B:K=c+am
bh=int32(*_u8(a,uint32(K)+8))
if bh==0{l=c
goto c
}
if J==0{g=K
goto g
}
bi=Fn12308(m,J,K,b,f+12,0,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
e=bi
e:bL=int32(*_u8(a,uint32(l1)+27))
if bL==0{goto b
}
if e==0{goto b
}
ar= *_i32(a,uint32(e)+8)
if ar&65280==0{w=e
goto h
}
if ar&255==10{goto C
}
R=e
D:au= *_i32(a,uint32(R))
bN= *_i32(a,uint32(au))
*_i32(a,uint32(au))=bN+1
w=R
h:b1= *_i64(a,uint32(w))
bO= *_i32(a,uint32(l1)+12)
av=l0+bO
bP= *_i32(a,uint32(w)+8)
*_i32(a,uint32(av)+8)=bP
*_i64(a,uint32(av))=b1
b:n= *_i32(a,uint32(f)+12)
if n==0{goto d
}
bQ= *_i32(a,uint32(n))
aw=bQ-1
*_i32(a,uint32(n))=aw
if aw==0{goto E
}
bS= *_i32(a,uint32(n)+4)
if bS&-1008!=0{goto d
}
Fn13207(m,n)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
d:bU= *_i32(a,uint32(l1)+4)
S=l0+bU
bV=int32(*_u8(a,uint32(S)+9))
if bV==0{goto i
}
ax= *_i32(a,uint32(S))
bW= *_i32(a,uint32(ax))
ay=bW-1
*_i32(a,uint32(ax))=ay
if ay!=0{goto i
}
bX= *_i32(a,uint32(S))
Fn13802(m,bX)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
i:bZ= *_i32(a,uint32(l0))
m.G0=f+16
return bZ+56
q:base.Wasm_trap_unreachable()
for{}
r:aF= *_i32(a,uint32(x))
o=aF
goto s
t:Fn12090(m,T,l0)
a=m.M
aH=m.ExcPending
if aH==0{b=28089048
goto u
}
a:return 0
c:bB= *_i32(a,uint32(l1)+8)
bC= *_i32(a,uint32(bB))
bD=int32(*_u8(a,uint32(b)+8))
if bD==10{goto F
}
aq=b
G:bF= *_i32(a,uint32(l0)+40)
bG= *_i32(a,uint32(l1)+16)
bH= *_i32(a,uint32(l)+20)
bI= *_i32(a,uint32(bH)+24)
bJ=m.T0[bI].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,bC,aq,bF+bG)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
e=bJ
goto e
g:bk=int32(*_u8(a,uint32(g)+9))
if bk==0{h=g
goto j
}
bl=int32(*_u8(a,uint32(g)+8))
if bl==10{goto H
}
N=g
I:bs= *_i32(a,uint32(N))
*_i32(a,uint32(f)+12)=bs
h=N
j:bt=int32(*_u8(a,uint32(b)+8))
if bt==10{goto J
}
v=b
K:O= *_i32(a,uint32(v))
bv= *_i32(a,uint32(v)+4)
ao= *_i32(a,uint32(v)+8)
*_i32(a,uint32(h)+8)=ao
*_i32(a,uint32(h)+4)=bv
*_i32(a,uint32(h))=O
if ao&65280==0{p=h
goto k
}
bw= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bw+1
p=h
k:bx=int32(*_u8(a,uint32(l1)+27))
if bx==0{goto b
}
P= *_i32(a,uint32(p))
by= *_i32(a,uint32(p)+4)
bz= *_i32(a,uint32(l1)+12)
Q=l0+bz
ap= *_i32(a,uint32(p)+8)
*_i32(a,uint32(Q)+8)=ap
*_i32(a,uint32(Q)+4)=by
*_i32(a,uint32(Q))=P
if ap&65280==0{goto b
}
bA= *_i32(a,uint32(P))
*_i32(a,uint32(P))=bA+1
goto b
l:bf= *_i32(a,uint32(l1)+8)
Fn12307(m,o,bf,l1,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
e=28089048
goto e
v:if V!=10{goto l
}
W= *_i32(a,uint32(o))
aI=int32(*_u8(a,uint32(W)+16))
if aI!=8{goto l
}
X=W+8
goto w
x:aM= *_i32(a,uint32(q)+8)
J=aM
am=r
goto B
y:aN= *_i32(a,uint32(l1)+8)
i= *_i32(a,uint32(aN))
aO= *_i32(a,uint32(c)+12)
if 1073741824<=uint32(aO){goto L
}
d=c
z=Y
M:aR= *_i32(a,uint32(z)+244)
if aR!=0{goto m
}
aS=int32(*_u8(a,uint32(z)+17))
if aS&128==0{goto m
}
aT=Fn13538(m,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
m:j= *_i32(a,uint32(d)+24)
if j!=0{goto N
}
O:ag= *_i32(a,uint32(d)+16)
a0= *_i32(a,uint32(ag)+244)
if a0!=0{l=d
goto c
}
a1=int32(*_u8(a,uint32(ag)+17))
if a1&128==0{l=d
goto c
}
a2=int32(*_u8(a,uint32(b)+8))
if a2==10{goto P
}
a4=int32(*_u8(a,uint32(b)+9))
if a4==0{k=b
goto n
}
F=b
Q:aj= *_i32(a,uint32(F))
a5= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=a5+1
k=F
n:a6= *_i32(a,uint32(d)+24)
a7=Fn13285(m,a6,i,k)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9=int32(*_u8(a,uint32(l1)+27))
if a9==0{goto b
}
G= *_i32(a,uint32(k))
ba= *_i32(a,uint32(k)+4)
bb= *_i32(a,uint32(l1)+12)
H=l0+bb
ak= *_i32(a,uint32(k)+8)
*_i32(a,uint32(H)+8)=ak
*_i32(a,uint32(H)+4)=ba
*_i32(a,uint32(H))=G
if ak&65280==0{goto b
}
bc= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bc+1
goto b
L:y=Fn13494(m,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if y==0{e=28089048
goto e
}
aQ= *_i32(a,uint32(y)+16)
d=y
z=aQ
goto M
N:Z= *_i32(a,uint32(j))
if 2<=uint32(Z){goto R
}
A=j
S:B= *_i32(a,uint32(A)+16)
aX= *_i32(a,uint32(A)+12)
az= *_i64(a,uint32(i)+8)
ab= *_i32(a,uint32(B+(aX|base.I32_wrap_i64(az))<<2))
if ab== -1{goto T
}
C=ab+B
ac= *_i32(a,uint32(C)+24)
if ac==i{E=C
goto o
}
s=C
t=ac
U:b0= *_i64(a,uint32(s)+16)
if b0!=az{goto f
}
if t==0{goto f
}
ad= *_i32(a,uint32(t)+16)
aY= *_i32(a,uint32(i)+16)
if ad!=aY{goto f
}
aZ=Fn37983(m,t+20,i+20,ad)
a=m.M
if aZ==0{E=s
goto o
}
f:ae= *_i32(a,uint32(s)+12)
if ae== -1{goto V
}
D=ae+B
af= *_i32(a,uint32(D)+24)
if af!=i{s=D
t=af
goto U
}
E=D
o:u=E
p:if u!=0{g=u
goto g
}
goto O
R:aV=int32(*_u8(a,uint32(j)+4))
if aV&64==0{goto W
}
X:aa=Fn13279(m,j)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(d)+24)=aa
A=aa
goto S
W: *_i32(a,uint32(j))=Z-1
goto X
T:u=0
goto p
V:u=0
goto p
P:ah= *_i32(a,uint32(b))
ai=ah+8
a3=int32(*_u8(a,uint32(ah)+17))
if a3!=0{F=ai
goto Q
}
k=ai
goto n
z:al=I
goto A
H:L= *_i32(a,uint32(g))
bm= *_i32(a,uint32(L)+24)
if bm!=0{goto Y
}
an=L+8
br=int32(*_u8(a,uint32(L)+17))
if br==0{h=an
goto j
}
N=an
goto I
Y:bn= *_i32(a,uint32(l0)+12)
bo= *_i32(a,uint32(bn)+4)
bp=Fn12092(m,g,b,8,int32(uint32(bo)>>31),f+12)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
p=bp
goto k
J:bu= *_i32(a,uint32(b))
v=bu+8
goto K
F:bE= *_i32(a,uint32(b))
aq=bE+8
goto G
C:as= *_i32(a,uint32(e))
at=as+8
bM=int32(*_u8(a,uint32(as)+17))
if bM==0{w=at
goto h
}
R=at
goto D
E:Fn13802(m,n)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto d
goto d
}
func Fn14049(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,u,d,e,f,j,N,v,aB,O,P,w,aC,Q,R,x int32
var aD,S,T,aE,g,aF,aG,y,U,V,W,X,k,b,aH,h int32
var r,Y,Z,aa,z,aI,ab,c,ac,A,aJ,ad,i,ae,B,aK int32
var af,ag,ah,l,ai,C,aL,aM,s,D,n,E,F,G,aj,ak int32
var H,aN,al,o,I,am,an,J,aO,ao,p,K,ap,aq,L,aP int32
var ar,t,as,at int32
var aQ,aR,au,aS,av,aw,ax,ay,aT,aU,az,aA int64
q=0
if l0<q{goto f
}
if l4==0{goto g
}
aQ= *_i64(a,uint32(l4))
if aQ<0{goto f
}
aR= *_i64(a,uint32(l4)+8)
if 0<=aR{goto g
}
f: *(*int32)(unsafe.Add(a,_consts[51]))=28
return-1
g:if l0!=0{goto s
}
t:aE=m.G0
g=aE-16
m.G0=g
if l4!=0{goto u
}
aG=Fn37731(m,l0,l1,l2,l3,0)
a=m.M
y=aG
h:m.G0=g+16
return y
a:U=8
V=0
if l0==V{k=V
goto i
}
av=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(U)
W=base.I32_wrap_i64(av)
if uint32(l0|U)<65536{k=W
goto i
}
if base.I32_wrap_i64(int64(uint64(av)>>32))!=0{goto v
}
X=W
w:k=X
i:b=Fn38022(m,k)
a=m.M
if b==0{goto b
}
aH=int32(*_u8(a,uint32(b-4)))
if aH&3==0{goto b
}
if k==0{goto b
}
base.MemoryFill(m,b,int32(0),k)
b:if b!=0{goto x
}
*(*int32)(unsafe.Add(a,_consts[51]))=48
return-1
s:u=4
d=l3+u
e=l2+u
f=l1+u
j=q
y:if l1==0{goto j
}
N= *_i32(a,uint32(l1))
if N==0{goto j
}
v=f
z:aB= *_i32(a,uint32(v))
if aB==j{goto a
}
O=v+4
if uint32(O)<uint32(f+N<<2){v=O
goto z
}
j:if l2==0{goto k
}
P= *_i32(a,uint32(l2))
if P==0{goto k
}
w=e
A:aC= *_i32(a,uint32(w))
if aC==j{goto a
}
Q=w+4
if uint32(Q)<uint32(e+P<<2){w=Q
goto A
}
k:if l3==0{goto l
}
R= *_i32(a,uint32(l3))
if R==0{goto l
}
x=d
B:aD= *_i32(a,uint32(x))
if aD==j{goto a
}
S=x+4
if uint32(S)<uint32(d+R<<2){x=S
goto B
}
l:T=j+1
if T<l0{j=T
goto y
}
goto t
u:au= *_i64(a,uint32(l4)+8)
if!(1000000<=uint64(au)){*_i32(a,uint32(g)+12)=0
aS= *_i64(a,uint32(l4))
*_i64(a,uint32(g))=aS
*_i32(a,uint32(g)+8)=base.I32_wrap_i64(au)*1000
aF=Fn37731(m,l0,l1,l2,l3,g)
a=m.M
y=aF
goto h
}
*(*int32)(unsafe.Add(a,_consts[51]))=28
y= -1
goto h
m:Fn38023(m,b)
a=m.M
return at
v:X= -1
goto w
x:h=0
r=q
C:Y=0
if l1==Y{c=Y
goto c
}
Z=0
aa= *_i32(a,uint32(l1))
if aa==Z{c=Z
goto c
}
z=f
D:aI= *_i32(a,uint32(z))
if aI==h{goto E
}
ab=z+4
if uint32(ab)<uint32(f+aa<<2){z=ab
goto D
}
c=0
c:if l2==0{i=c
goto d
}
ac= *_i32(a,uint32(l2))
if ac==0{i=c
goto d
}
A=e
F:aJ= *_i32(a,uint32(A))
if h!=aJ{goto G
}
i=c|2
d:if l3==0{goto e
}
ae= *_i32(a,uint32(l3))
if ae==0{goto e
}
B=d
H:aK= *_i32(a,uint32(B))
if h!=aK{goto I
}
ag=i|512
J:ah=b+r<<3
*_u16(a,uint32(ah)+4)=uint16(ag)
*_i32(a,uint32(ah))=h
l=r+1
K:ai=h+1
if ai!=l0{h=ai
r=l
goto C
}
if l4==0{C= -1
goto n
}
aw= *_i64(a,uint32(l4))
if 2147483<aw{C=2147483647
goto n
}
ax=2147483647
ay=1000
aT= *_i64(a,uint32(l4)+8)
aU=base.I64_div_s(aT+999,ay)
az=aw*ay+aU
if ax<=az{goto L
}
aA=az
M:C=base.I32_wrap_i64(aA)
n:aL=Fn14047(m,b,l,C)
a=m.M
aM=m.ExcPending
if aM!=0{goto N
}
if aL<0{goto O
}
if l1!=0{goto P
}
Q:if l2!=0{goto R
}
S:if l3!=0{goto T
}
U:if l<=0{goto V
}
s=0
D=q
W:n=b+D<<3
E=int32(*_u16(a,uint32(n)+6))
F=int32(*_u16(a,uint32(n)+4))
if F&1==0{o=s
goto o
}
if E&12289==0{o=s
goto o
}
G= *_i32(a,uint32(l1))
aj=f+G<<2
ak= *_i32(a,uint32(n))
if G!=0{goto X
}
Y: *_i32(a,uint32(aj))=ak
*_i32(a,uint32(l1))=G+1
Z:o=s+1
o:if F&2==0{p=o
goto p
}
if E&4098==0{p=o
goto p
}
I= *_i32(a,uint32(l2))
am=e+I<<2
an= *_i32(a,uint32(n))
if I!=0{goto aa
}
ab: *_i32(a,uint32(am))=an
*_i32(a,uint32(l2))=I+1
ac:p=o+1
p:if F&512==0{t=p
goto q
}
if E&512==0{t=p
goto q
}
K= *_i32(a,uint32(l3))
ap=d+K<<2
aq= *_i32(a,uint32(n))
if K!=0{goto ad
}
r: *_i32(a,uint32(ap))=aq
*_i32(a,uint32(l3))=K+1
ae:t=p+1
q:as=D+1
if l!=as{s=t
D=as
goto W
}
at=t
goto m
E:c=1
goto c
G:ad=A+4
if uint32(ad)<uint32(e+ac<<2){A=ad
goto F
}
i=c
goto d
e:if i==0{l=r
goto K
}
ag=i
goto J
I:af=B+4
if uint32(af)<uint32(d+ae<<2){B=af
goto H
}
goto e
L:aA=ax
goto M
N:return 0
O:Fn38023(m,b)
a=m.M
return-1
P: *_i32(a,uint32(l1))=0
goto Q
R: *_i32(a,uint32(l2))=0
goto S
T: *_i32(a,uint32(l3))=0
goto U
V:at=0
goto m
X:H=f
af:aN= *_i32(a,uint32(H))
if aN==ak{goto Z
}
al=H+4
if uint32(al)<uint32(aj){H=al
goto af
}
goto Y
aa:J=e
ag:aO= *_i32(a,uint32(J))
if aO==an{goto ac
}
ao=J+4
if uint32(ao)<uint32(am){J=ao
goto ag
}
goto ab
ad:L=d
ah:aP= *_i32(a,uint32(L))
if aP==aq{goto ae
}
ar=L+4
if uint32(ar)<uint32(ap){L=ar
goto ah
}
goto r
goto r
}
func Fn14861(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var az,ae,E,b,b7,aA,aB,b8,af,F,b9,ca,cb,aC,cc,aD int32
var aE,Q,aF,cd,aG,i,aH,aI,ce,aJ,aK,aL,aM,aN,aO,aP int32
var aQ,ag,aR,j,R,k,ah,aS,cf,cg,aT,aU,S,aV,ai,aW int32
var aX,aY,l,G,ch,ci,aZ,n,aj,cj,ck,a0,o,p,T,a1 int32
var q,c,d,H,ak,a2,a3,cl,e,al,am,a4,I,an,ao,ap int32
var cm,cn,J,a5,U,a6,a7,a8,r,a9,ba,bb,bc,bd,K,s int32
var co,cp,be,aq,t,cq,cr,bf,g,V,bg,bh,bi,bj,bk,u int32
var bl,bm,bn,bo,bp,L,v,cs,ct,bq,ar,w,cu,cv,br,as int32
var bs,W,X,bt,at,bu,bv,bw,x,bx,by,bz,bA,bB,f,cw int32
var au,bC,Y,bD,av,cx,N,bE,Z,bF,bG,bH,y,bI,bJ,bK int32
var bL,bM,O,z,cy,cz,bN,aw,A,cA,cB,bO,h,aa,bP,bQ int32
var bR,bS,bT,B,bU,bV,bW,bX,bY,P,C,cC,cD,bZ,ax,D int32
var cE,cF,b0,ay,b1,ab,ac,b2,ad,b3,b4 int32
var cG,b5,b6,cH int64
az= *_i32(a,uint32(l0)+188)
ae= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+4)
b=l1-E
b7= *_i32(a,uint32(l0)+184)
aA=int32(1)<<(uint(b7)%32)
if uint32(aA)<uint32(b-ae){goto t
}
aB=ae
u:b8= *_i32(a,uint32(l0)+24)
if b8!=0{goto v
}
af=aB
w:cG= *_i64(a,uint32(l1))
b5=cG* -3523014627271114752
F= *_i32(a,uint32(l0)+180)
b9= *_i32(a,uint32(F)+192)
ca= *_i32(a,uint32(F)+92)
cb= *_i32(a,uint32(l0)+196)
aC= *_i32(a,uint32(l0)+12)
cc= *_i32(a,uint32(l0)+192)
b6=base.I64_extend_i32_u(64-cc)
aD= *_i32(a,uint32(l0)+92)
aE= *_i32(a,uint32(l0)+100)
Q= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(Q){goto f
}
aF= -1
cd= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(Q){goto x
}
aG=b
y:i=Q
z:aH=2
cH= *_i64(a,uint32(i+E))
aI=aD+base.I32_wrap_i64(int64(uint64(cH*-3523014627271114752)>>(uint(b6)%64)))<<(uint(aH)%32)
ce= *_i32(a,uint32(aI))
*_i32(a,uint32(aE+i&int32(int64(aF<<(uint(az)%32))^int64(aF))<<(uint(aH)%32)))=ce
*_i32(a,uint32(aI))=i
if cd!=0{goto f
}
if i!=aG-1{i=i+1
goto z
}
f:aJ=base.I32_wrap_i64(int64(uint64(b5)>>(uint(base.I64_extend_i32_u(66-b9))%64)))<<4+ca
aK=int32(1)<<(uint(cb)%32)
*_i32(a,uint32(l0)+28)=b
aL= *_i32(a,uint32(aD+base.I32_wrap_i64(int64(uint64(b5)>>(uint(b6)%64)))<<2))
if uint32(aL)<uint32(af){goto A
}
aM=int32(1)<<(uint(az)%32)
aN=b-aM
if uint32(aN)<=uint32(b){goto B
}
aO=0
C:aP=1
aQ=4
ag=3
aR=l2-ag
j=ag
R=aK
k=aL
D:ah=E+k
aS=3
cf= *_i32(a,uint32(ah+j-aS))
cg= *_i32(a,uint32(l1+j-aS))
if cf!=cg{p=j
goto b
}
if uint32(aR)<=uint32(l1){goto E
}
aT= *_i32(a,uint32(ah))
aU= *_i32(a,uint32(l1))
if aT==aU{goto F
}
o=int32(uint32(base.I32_ctz(aT^aU))>>3)
g:if uint32(o)<=uint32(j){p=j
goto b
}
*_i32(a,uint32(l3))=b+ag-k
if l1+o!=l2{p=o
goto b
}
q=o
c=R
a:d=E+aC
H= *_i32(a,uint32(F))
ak= *_i32(a,uint32(F)+4)
a2=H-(aC+ak)
a3= *_i32(a,uint32(aJ)+12)
cl= *_i32(a,uint32(F)+100)
if c==0{goto G
}
e=l1+4
al=3
if uint32(al)<=uint32(c){goto H
}
am=c
I:a4=am
I=q
an=aJ
J:ao= *_i32(a,uint32(an))
if ao==0{goto K
}
ap=ao+ak
cm= *_i32(a,uint32(ap))
cn= *_i32(a,uint32(l1))
if cm!=cn{X=I
goto h
}
J=ap+4
a5=e+(H-J)
if uint32(a5)<uint32(l2){goto L
}
U=l2
M:a6=U-3
if uint32(e)<uint32(a6){goto N
}
K=J
s=e
O:if uint32(U-1)<=uint32(s){aq=K
t=s
goto i
}
co=int32(*_u16(a,uint32(K)))
cp=int32(*_u16(a,uint32(s)))
if co!=cp{aq=K
t=s
goto i
}
be=2
aq=K+be
t=s+be
i:if uint32(t)<uint32(U){goto P
}
bf=t
Q:g=bf-e
j:if H==g+J{goto R
}
bs=g
S:W=bs+4
if uint32(W)<=uint32(I){X=I
goto h
}
*_i32(a,uint32(l3))=b+a2+al-ao
if W+l1==l2{ad=W
goto c
}
X=W
h:bt=a4-1
if bt!=0{a4=bt
I=X
an=an+4
goto J
}
at=X
bu=am
T:bv=c-bu
bw=a3&255
if uint32(bv)<uint32(bw){goto U
}
x=bw
V:if x==0{ad=at
goto c
}
bx=x&3
if 4<=uint32(x){goto W
}
X:bA=bx<<2
Y:bB=bA-4
if bB!=0{bA=bB
goto Y
}
Z:f=l1+4
cw= *_i32(a,uint32(l1))
au=cl+int32(uint32(a3)>>8)<<2
bC=x
Y=at
aa:bD= *_i32(a,uint32(au))
av=ak+bD
cx= *_i32(a,uint32(av))
if cx!=cw{ac=Y
goto k
}
N=av+4
bE=f+(H-N)
if uint32(bE)<uint32(l2){goto ab
}
Z=l2
ac:bF=Z-3
if uint32(f)<uint32(bF){goto ad
}
O=N
z=f
ae:if uint32(Z-1)<=uint32(z){aw=O
A=z
goto l
}
cy=int32(*_u16(a,uint32(O)))
cz=int32(*_u16(a,uint32(z)))
if cy!=cz{aw=O
A=z
goto l
}
bN=2
aw=O+bN
A=z+bN
l:if uint32(A)<uint32(Z){goto af
}
bO=A
ag:h=bO-f
m:if H==h+N{goto ah
}
b1=h
ai:ab=b1+4
if uint32(ab)<=uint32(Y){ac=Y
goto k
}
*_i32(a,uint32(l3))=b+a2+3-bD
if l1+ab==l2{ad=ab
goto c
}
ac=ab
k:b2=bC-1
if b2!=0{au=au+4
bC=b2
Y=ac
goto aa
}
ad=ac
c:return ad
t:aB=b-aA
goto u
v:af=ae
goto w
x:aG=Q
goto y
A:q=3
c=aK
goto a
B:aO=aN
goto C
aj:q=p
c=T
goto a
b:if uint32(k)<=uint32(aO){q=p
c=R
goto a
}
T=R-1
if T==0{q=p
c=T
goto a
}
a1= *_i32(a,uint32(aE+k&(aM-aP)<<2))
if uint32(af)<=uint32(a1){j=p
R=T
k=a1
goto D
}
goto aj
n:if uint32(l2-aP)<=uint32(l){n=l
aj=G
goto o
}
ch=int32(*_u16(a,uint32(G)))
ci=int32(*_u16(a,uint32(l)))
if ch!=ci{n=l
aj=G
goto o
}
aZ=2
n=l+aZ
aj=G+aZ
o:if uint32(n)<uint32(l2){goto ak
}
a0=n
al:o=a0-l1
goto g
E:l=l1
G=ah
goto n
F:S=0
am:aV=S+(k+(E+aQ))
ai=S+(l1+aQ)
if uint32(aR)<=uint32(ai){l=ai
G=aV
goto n
}
aW=S+4
aX= *_i32(a,uint32(aV))
aY= *_i32(a,uint32(ai))
if aX==aY{S=aW
goto am
}
o=int32(uint32(base.I32_ctz(aY^aX))>>3)+aW
goto g
ak:cj=int32(*_u8(a,uint32(aj)))
ck=int32(*_u8(a,uint32(n)))
a0=n+base.B2i32(cj==ck)
goto al
G:at=q
bu=0
goto T
H:am=al
goto I
K:return I
an:g=int32(uint32(base.I32_ctz(a7^a8))>>3)
goto j
L:U=a5
goto M
N:a7= *_i32(a,uint32(J))
a8= *_i32(a,uint32(e))
if a7!=a8{goto an
}
b3=8
r=0
ao:a9=r+(l1+b3)
if uint32(a6)<=uint32(a9){goto ap
}
ba=r+4
bb= *_i32(a,uint32(r+(ap+b3)))
bc= *_i32(a,uint32(a9))
if bb==bc{r=ba
goto ao
}
g=int32(uint32(base.I32_ctz(bc^bb))>>3)+ba
goto j
ap:bd=4
K=J+r+bd
s=e+r+bd
goto O
P:cq=int32(*_u8(a,uint32(aq)))
cr=int32(*_u8(a,uint32(t)))
bf=t+base.B2i32(cq==cr)
goto Q
R:V=e+g
bg=l2-3
if uint32(bg)<=uint32(V){goto aq
}
bh= *_i32(a,uint32(d))
bi= *_i32(a,uint32(V))
if bh!=bi{goto ar
}
bj=4
bk=e+g
u=0
as:bl=bk+bj+u
if uint32(bg)<=uint32(bl){goto at
}
bm=u+4
bn= *_i32(a,uint32(u+(d+bj)))
bo= *_i32(a,uint32(bl))
if bn==bo{u=bm
goto as
}
as=int32(uint32(base.I32_ctz(bn^bo))>>3)+bm
p:bs=as+g
goto S
ar:as=int32(uint32(base.I32_ctz(bh^bi))>>3)
goto p
d:if uint32(w)<uint32(l2){goto au
}
br=w
av:as=br-V
goto p
q:if uint32(l2-1)<=uint32(v){ar=L
w=v
goto d
}
cs=int32(*_u16(a,uint32(L)))
ct=int32(*_u16(a,uint32(v)))
if cs!=ct{ar=L
w=v
goto d
}
bq=2
ar=L+bq
w=v+bq
goto d
aq:L=d
v=V
goto q
at:bp=4
L=d+u+bp
v=bk+u+bp
goto q
au:cu=int32(*_u8(a,uint32(ar)))
cv=int32(*_u8(a,uint32(w)))
br=w+base.B2i32(cu==cv)
goto av
U:x=bv
goto V
W:by=0
aw:bz=by+4
if x&252!=bz{by=bz
goto aw
}
if bx==0{goto Z
}
goto X
ax:h=int32(uint32(base.I32_ctz(bG^bH))>>3)
goto m
ab:Z=bE
goto ac
ad:bG= *_i32(a,uint32(N))
bH= *_i32(a,uint32(f))
if bG!=bH{goto ax
}
b4=8
y=0
ay:bI=y+(l1+b4)
if uint32(bF)<=uint32(bI){goto az
}
bJ=y+4
bK= *_i32(a,uint32(y+(av+b4)))
bL= *_i32(a,uint32(bI))
if bK==bL{y=bJ
goto ay
}
h=int32(uint32(base.I32_ctz(bL^bK))>>3)+bJ
goto m
az:bM=4
O=N+y+bM
z=f+y+bM
goto ae
af:cA=int32(*_u8(a,uint32(aw)))
cB=int32(*_u8(a,uint32(A)))
bO=A+base.B2i32(cA==cB)
goto ag
ah:aa=f+h
bP=l2-3
if uint32(bP)<=uint32(aa){goto aA
}
bQ= *_i32(a,uint32(d))
bR= *_i32(a,uint32(aa))
if bQ!=bR{goto aB
}
bS=4
bT=f+h
B=0
aC:bU=bT+bS+B
if uint32(bP)<=uint32(bU){goto aD
}
bV=B+4
bW= *_i32(a,uint32(B+(d+bS)))
bX= *_i32(a,uint32(bU))
if bW==bX{B=bV
goto aC
}
ay=int32(uint32(base.I32_ctz(bW^bX))>>3)+bV
r:b1=ay+h
goto ai
aB:ay=int32(uint32(base.I32_ctz(bQ^bR))>>3)
goto r
e:if uint32(D)<uint32(l2){goto aE
}
b0=D
aF:ay=b0-aa
goto r
s:if uint32(l2-1)<=uint32(C){ax=P
D=C
goto e
}
cC=int32(*_u16(a,uint32(P)))
cD=int32(*_u16(a,uint32(C)))
if cC!=cD{ax=P
D=C
goto e
}
bZ=2
ax=P+bZ
D=C+bZ
goto e
aA:P=d
C=aa
goto s
aD:bY=4
P=d+B+bY
C=bT+B+bY
goto s
aE:cE=int32(*_u8(a,uint32(ax)))
cF=int32(*_u8(a,uint32(D)))
b0=D+base.B2i32(cE==cF)
goto aF
}
func Fn14862(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var az,ae,E,b,b7,aA,aB,b8,af,F,b9,ca,cb,aC,cc,aD int32
var aE,Q,aF,cd,aG,i,aH,aI,ce,aJ,aK,aL,aM,aN,aO,aP int32
var aQ,ag,aR,j,R,k,ah,aS,cf,cg,aT,aU,S,aV,ai,aW int32
var aX,aY,l,G,ch,ci,aZ,n,aj,cj,ck,a0,o,p,T,a1 int32
var q,c,d,H,ak,a2,a3,cl,e,al,am,a4,I,an,ao,ap int32
var cm,cn,J,a5,U,a6,a7,a8,r,a9,ba,bb,bc,bd,K,s int32
var co,cp,be,aq,t,cq,cr,bf,g,V,bg,bh,bi,bj,bk,u int32
var bl,bm,bn,bo,bp,L,v,cs,ct,bq,ar,w,cu,cv,br,as int32
var bs,W,X,bt,at,bu,bv,bw,x,bx,by,bz,bA,bB,f,cw int32
var au,bC,Y,bD,av,cx,N,bE,Z,bF,bG,bH,y,bI,bJ,bK int32
var bL,bM,O,z,cy,cz,bN,aw,A,cA,cB,bO,h,aa,bP,bQ int32
var bR,bS,bT,B,bU,bV,bW,bX,bY,P,C,cC,cD,bZ,ax,D int32
var cE,cF,b0,ay,b1,ab,ac,b2,ad,b3,b4 int32
var cG,b5,b6,cH int64
az= *_i32(a,uint32(l0)+188)
ae= *_i32(a,uint32(l0)+16)
E= *_i32(a,uint32(l0)+4)
b=l1-E
b7= *_i32(a,uint32(l0)+184)
aA=int32(1)<<(uint(b7)%32)
if uint32(aA)<uint32(b-ae){goto t
}
aB=ae
u:b8= *_i32(a,uint32(l0)+24)
if b8!=0{goto v
}
af=aB
w:cG= *_i64(a,uint32(l1))
b5=cG* -3523014627193847808
F= *_i32(a,uint32(l0)+180)
b9= *_i32(a,uint32(F)+192)
ca= *_i32(a,uint32(F)+92)
cb= *_i32(a,uint32(l0)+196)
aC= *_i32(a,uint32(l0)+12)
cc= *_i32(a,uint32(l0)+192)
b6=base.I64_extend_i32_u(64-cc)
aD= *_i32(a,uint32(l0)+92)
aE= *_i32(a,uint32(l0)+100)
Q= *_i32(a,uint32(l0)+28)
if uint32(b)<=uint32(Q){goto f
}
aF= -1
cd= *_i32(a,uint32(l0)+220)
if uint32(b)<uint32(Q){goto x
}
aG=b
y:i=Q
z:aH=2
cH= *_i64(a,uint32(i+E))
aI=aD+base.I32_wrap_i64(int64(uint64(cH*-3523014627193847808)>>(uint(b6)%64)))<<(uint(aH)%32)
ce= *_i32(a,uint32(aI))
*_i32(a,uint32(aE+i&int32(int64(aF<<(uint(az)%32))^int64(aF))<<(uint(aH)%32)))=ce
*_i32(a,uint32(aI))=i
if cd!=0{goto f
}
if i!=aG-1{i=i+1
goto z
}
f:aJ=base.I32_wrap_i64(int64(uint64(b5)>>(uint(base.I64_extend_i32_u(66-b9))%64)))<<4+ca
aK=int32(1)<<(uint(cb)%32)
*_i32(a,uint32(l0)+28)=b
aL= *_i32(a,uint32(aD+base.I32_wrap_i64(int64(uint64(b5)>>(uint(b6)%64)))<<2))
if uint32(aL)<uint32(af){goto A
}
aM=int32(1)<<(uint(az)%32)
aN=b-aM
if uint32(aN)<=uint32(b){goto B
}
aO=0
C:aP=1
aQ=4
ag=3
aR=l2-ag
j=ag
R=aK
k=aL
D:ah=E+k
aS=3
cf= *_i32(a,uint32(ah+j-aS))
cg= *_i32(a,uint32(l1+j-aS))
if cf!=cg{p=j
goto b
}
if uint32(aR)<=uint32(l1){goto E
}
aT= *_i32(a,uint32(ah))
aU= *_i32(a,uint32(l1))
if aT==aU{goto F
}
o=int32(uint32(base.I32_ctz(aT^aU))>>3)
g:if uint32(o)<=uint32(j){p=j
goto b
}
*_i32(a,uint32(l3))=b+ag-k
if l1+o!=l2{p=o
goto b
}
q=o
c=R
a:d=E+aC
H= *_i32(a,uint32(F))
ak= *_i32(a,uint32(F)+4)
a2=H-(aC+ak)
a3= *_i32(a,uint32(aJ)+12)
cl= *_i32(a,uint32(F)+100)
if c==0{goto G
}
e=l1+4
al=3
if uint32(al)<=uint32(c){goto H
}
am=c
I:a4=am
I=q
an=aJ
J:ao= *_i32(a,uint32(an))
if ao==0{goto K
}
ap=ao+ak
cm= *_i32(a,uint32(ap))
cn= *_i32(a,uint32(l1))
if cm!=cn{X=I
goto h
}
J=ap+4
a5=e+(H-J)
if uint32(a5)<uint32(l2){goto L
}
U=l2
M:a6=U-3
if uint32(e)<uint32(a6){goto N
}
K=J
s=e
O:if uint32(U-1)<=uint32(s){aq=K
t=s
goto i
}
co=int32(*_u16(a,uint32(K)))
cp=int32(*_u16(a,uint32(s)))
if co!=cp{aq=K
t=s
goto i
}
be=2
aq=K+be
t=s+be
i:if uint32(t)<uint32(U){goto P
}
bf=t
Q:g=bf-e
j:if H==g+J{goto R
}
bs=g
S:W=bs+4
if uint32(W)<=uint32(I){X=I
goto h
}
*_i32(a,uint32(l3))=b+a2+al-ao
if W+l1==l2{ad=W
goto c
}
X=W
h:bt=a4-1
if bt!=0{a4=bt
I=X
an=an+4
goto J
}
at=X
bu=am
T:bv=c-bu
bw=a3&255
if uint32(bv)<uint32(bw){goto U
}
x=bw
V:if x==0{ad=at
goto c
}
bx=x&3
if 4<=uint32(x){goto W
}
X:bA=bx<<2
Y:bB=bA-4
if bB!=0{bA=bB
goto Y
}
Z:f=l1+4
cw= *_i32(a,uint32(l1))
au=cl+int32(uint32(a3)>>8)<<2
bC=x
Y=at
aa:bD= *_i32(a,uint32(au))
av=ak+bD
cx= *_i32(a,uint32(av))
if cx!=cw{ac=Y
goto k
}
N=av+4
bE=f+(H-N)
if uint32(bE)<uint32(l2){goto ab
}
Z=l2
ac:bF=Z-3
if uint32(f)<uint32(bF){goto ad
}
O=N
z=f
ae:if uint32(Z-1)<=uint32(z){aw=O
A=z
goto l
}
cy=int32(*_u16(a,uint32(O)))
cz=int32(*_u16(a,uint32(z)))
if cy!=cz{aw=O
A=z
goto l
}
bN=2
aw=O+bN
A=z+bN
l:if uint32(A)<uint32(Z){goto af
}
bO=A
ag:h=bO-f
m:if H==h+N{goto ah
}
b1=h
ai:ab=b1+4
if uint32(ab)<=uint32(Y){ac=Y
goto k
}
*_i32(a,uint32(l3))=b+a2+3-bD
if l1+ab==l2{ad=ab
goto c
}
ac=ab
k:b2=bC-1
if b2!=0{au=au+4
bC=b2
Y=ac
goto aa
}
ad=ac
c:return ad
t:aB=b-aA
goto u
v:af=ae
goto w
x:aG=Q
goto y
A:q=3
c=aK
goto a
B:aO=aN
goto C
aj:q=p
c=T
goto a
b:if uint32(k)<=uint32(aO){q=p
c=R
goto a
}
T=R-1
if T==0{q=p
c=T
goto a
}
a1= *_i32(a,uint32(aE+k&(aM-aP)<<2))
if uint32(af)<=uint32(a1){j=p
R=T
k=a1
goto D
}
goto aj
n:if uint32(l2-aP)<=uint32(l){n=l
aj=G
goto o
}
ch=int32(*_u16(a,uint32(G)))
ci=int32(*_u16(a,uint32(l)))
if ch!=ci{n=l
aj=G
goto o
}
aZ=2
n=l+aZ
aj=G+aZ
o:if uint32(n)<uint32(l2){goto ak
}
a0=n
al:o=a0-l1
goto g
E:l=l1
G=ah
goto n
F:S=0
am:aV=S+(k+(E+aQ))
ai=S+(l1+aQ)
if uint32(aR)<=uint32(ai){l=ai
G=aV
goto n
}
aW=S+4
aX= *_i32(a,uint32(aV))
aY= *_i32(a,uint32(ai))
if aX==aY{S=aW
goto am
}
o=int32(uint32(base.I32_ctz(aY^aX))>>3)+aW
goto g
ak:cj=int32(*_u8(a,uint32(aj)))
ck=int32(*_u8(a,uint32(n)))
a0=n+base.B2i32(cj==ck)
goto al
G:at=q
bu=0
goto T
H:am=al
goto I
K:return I
an:g=int32(uint32(base.I32_ctz(a7^a8))>>3)
goto j
L:U=a5
goto M
N:a7= *_i32(a,uint32(J))
a8= *_i32(a,uint32(e))
if a7!=a8{goto an
}
b3=8
r=0
ao:a9=r+(l1+b3)
if uint32(a6)<=uint32(a9){goto ap
}
ba=r+4
bb= *_i32(a,uint32(r+(ap+b3)))
bc= *_i32(a,uint32(a9))
if bb==bc{r=ba
goto ao
}
g=int32(uint32(base.I32_ctz(bc^bb))>>3)+ba
goto j
ap:bd=4
K=J+r+bd
s=e+r+bd
goto O
P:cq=int32(*_u8(a,uint32(aq)))
cr=int32(*_u8(a,uint32(t)))
bf=t+base.B2i32(cq==cr)
goto Q
R:V=e+g
bg=l2-3
if uint32(bg)<=uint32(V){goto aq
}
bh= *_i32(a,uint32(d))
bi= *_i32(a,uint32(V))
if bh!=bi{goto ar
}
bj=4
bk=e+g
u=0
as:bl=bk+bj+u
if uint32(bg)<=uint32(bl){goto at
}
bm=u+4
bn= *_i32(a,uint32(u+(d+bj)))
bo= *_i32(a,uint32(bl))
if bn==bo{u=bm
goto as
}
as=int32(uint32(base.I32_ctz(bn^bo))>>3)+bm
p:bs=as+g
goto S
ar:as=int32(uint32(base.I32_ctz(bh^bi))>>3)
goto p
d:if uint32(w)<uint32(l2){goto au
}
br=w
av:as=br-V
goto p
q:if uint32(l2-1)<=uint32(v){ar=L
w=v
goto d
}
cs=int32(*_u16(a,uint32(L)))
ct=int32(*_u16(a,uint32(v)))
if cs!=ct{ar=L
w=v
goto d
}
bq=2
ar=L+bq
w=v+bq
goto d
aq:L=d
v=V
goto q
at:bp=4
L=d+u+bp
v=bk+u+bp
goto q
au:cu=int32(*_u8(a,uint32(ar)))
cv=int32(*_u8(a,uint32(w)))
br=w+base.B2i32(cu==cv)
goto av
U:x=bv
goto V
W:by=0
aw:bz=by+4
if x&252!=bz{by=bz
goto aw
}
if bx==0{goto Z
}
goto X
ax:h=int32(uint32(base.I32_ctz(bG^bH))>>3)
goto m
ab:Z=bE
goto ac
ad:bG= *_i32(a,uint32(N))
bH= *_i32(a,uint32(f))
if bG!=bH{goto ax
}
b4=8
y=0
ay:bI=y+(l1+b4)
if uint32(bF)<=uint32(bI){goto az
}
bJ=y+4
bK= *_i32(a,uint32(y+(av+b4)))
bL= *_i32(a,uint32(bI))
if bK==bL{y=bJ
goto ay
}
h=int32(uint32(base.I32_ctz(bL^bK))>>3)+bJ
goto m
az:bM=4
O=N+y+bM
z=f+y+bM
goto ae
af:cA=int32(*_u8(a,uint32(aw)))
cB=int32(*_u8(a,uint32(A)))
bO=A+base.B2i32(cA==cB)
goto ag
ah:aa=f+h
bP=l2-3
if uint32(bP)<=uint32(aa){goto aA
}
bQ= *_i32(a,uint32(d))
bR= *_i32(a,uint32(aa))
if bQ!=bR{goto aB
}
bS=4
bT=f+h
B=0
aC:bU=bT+bS+B
if uint32(bP)<=uint32(bU){goto aD
}
bV=B+4
bW= *_i32(a,uint32(B+(d+bS)))
bX= *_i32(a,uint32(bU))
if bW==bX{B=bV
goto aC
}
ay=int32(uint32(base.I32_ctz(bW^bX))>>3)+bV
r:b1=ay+h
goto ai
aB:ay=int32(uint32(base.I32_ctz(bQ^bR))>>3)
goto r
e:if uint32(D)<uint32(l2){goto aE
}
b0=D
aF:ay=b0-aa
goto r
s:if uint32(l2-1)<=uint32(C){ax=P
D=C
goto e
}
cC=int32(*_u16(a,uint32(P)))
cD=int32(*_u16(a,uint32(C)))
if cC!=cD{ax=P
D=C
goto e
}
bZ=2
ax=P+bZ
D=C+bZ
goto e
aA:P=d
C=aa
goto s
aD:bY=4
P=d+B+bY
C=bT+B+bY
goto s
aE:cE=int32(*_u8(a,uint32(ax)))
cF=int32(*_u8(a,uint32(D)))
b0=D+base.B2i32(cE==cF)
goto aF
}
func Fn14997(m*base.Module,l0 int32){a:=m.M
var u,eZ,ba,e0,ao,ap,e1,bb,bc,e2,e3,U,e4,e5,I,bd int32
var e6,be,i,bf,bg,bh,V,bi,bj,bk,bl,bm,bn,v,bo,bp int32
var bq,br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF int32
var e7,bG,bH,bI,bJ,W,bK,bL,bM,bN,bO,bP,w,bQ,bR,bS int32
var bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,X,b7 int32
var k,Y,b8,b,e8,f,e9,fa,fb,b9,A,B,fc,aq,ar,ca int32
var cb,cc,as,cd,ce,cf,cg,ch,at,h,fd,ci,fe,cj,ff,ck int32
var fg,cl,fh,cm,fi,cn,fj,co,fk,cp,fl,cq,fm,cr,fn,cs int32
var fo,ct,fp,cu,fq,cv,fr,cw,fs,au,cx,cy,cz,Z,aa,cA int32
var av,C,cB,cC,cD,cE,g,cF,cG,cH,ft,cI,fu,cJ,fv,cK int32
var fw,cL,fx,cM,fy,cN,fz,cO,fA,cP,fB,cQ,fC,cR,fD,cS int32
var fE,cT,fF,cU,fG,cV,fH,cW,cX,fI,ab,aw,cY,cZ,ac,ax int32
var J,ay,az,c0,c1,c2,aA,c3,c4,c5,aB,c6,c7,fJ,aC,c8 int32
var c9,da,db,aD,aE,dc,D,dd,de,fK,df,fL,dg,fM,dh,fN int32
var aF,di,dj,dk,K,aG,dl,fO,dm,dn,aH,do,dp,dq,aI,dr int32
var ds,fP,aJ,dt,du,dv,dw,aK,aL,dx,E,dy,dz,fQ,dA,fR int32
var dB,fS,dC,fT,aM,dD,dE,dF,aN,aO,dG,fU,fV,dH,dI,dJ int32
var aP,fW,o,ad,fX,fY,aQ,dK,dL,dM,fZ,aR,f0,aS,dN,dO int32
var f1,f2,aT,dP,dQ,dR,f3,f4,dS,x,F,G,aU,dT,dU,y int32
var dV,dW,dX,dY,dZ,f5,ae,L,j,f6,N,f7,O,f8,P,Q int32
var f9,d0,ga,af,gb,gc,gd,ge,d1,gf,ag,gg,gh,gi,gj,d2 int32
var gk,ah,gl,gm,gn,gp,d3,gq,ai,gr,gs,gt,gu,d4,d5,d6 int32
var z,d7,d8,d9,ea,eb,gv,gw,gx,gy,gz,ec,c,d,e,gA int32
var ed,gB,ee,gC,ef,gD,eg,gE,eh,gF,ei,gG,ej,gH,ek,gI int32
var el,gJ,em,gK,en,gL,eo,gM,ep,gN,eq,gO,er,gP,es,gQ int32
var et,gR,eu,gS,ev,gT,aV,aj,aW,l,ew,aX,gU,q,p,gV int32
var n,ex,gW,gX,ey,gY,gZ,ez,g0,g1,eA,g2,g3,eB,g4,g5 int32
var eC,g6,g7,eD,eE,g8,g9,eF,eG,aY,r,s,ak,ha,hb,aZ int32
var hc,eH,hd,a0,he,hf,a1,hg,hh,a2,hi,hj,a3,hk,hl,a4 int32
var hm,hn,t,eI,ho,hp,hq,eJ,R,a5,eK,hr,eL,eM,eN,hs int32
var eO,eP,eQ,eR,a6,S,ht,hu,al,hv,hw,a7,eS,hx,a8,hy int32
var hz,a9,H,hA,hB,T,eT,eU,am,hC,eV,eW,eX,an,hD,hE int32
var eY int32
u= *_i32(a,uint32(l0)+44)
eZ= *_i32(a,uint32(l0)+116)
ba=eZ
o:e0= *_i32(a,uint32(l0)+60)
ao= *_i32(a,uint32(l0)+108)
ap=e0-(ba+ao)
e1= *_i32(a,uint32(l0)+44)
if uint32(u-262+e1)<=uint32(ao){goto p
}
X=ap
b7=ao
q:k= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(k)+4)
if Y==0{goto d
}
b8= *_i32(a,uint32(l0)+116)
if uint32(Y)<uint32(X){goto r
}
b=X
s:if X!=0{goto t
}
eJ=b8
u:R=b+eJ
*_i32(a,uint32(l0)+116)=R
a5= *_i32(a,uint32(l0)+uint32(_consts[52]))
if uint32(a5+R)<3{goto e
}
eK= *_i32(a,uint32(l0)+56)
hr= *_i32(a,uint32(l0)+108)
eL=hr-a5
eM=eK+eL
eN=int32(*_u8(a,uint32(eM)))
*_i32(a,uint32(l0)+72)=eN
hs=int32(*_u8(a,uint32(eM+1)))
eO= *_i32(a,uint32(l0)+88)
eP= *_i32(a,uint32(l0)+84)
eQ=int32(int64(hs)^int64(eN<<(uint(eO)%32)))&eP
*_i32(a,uint32(l0)+72)=eQ
eR=eQ
a6=a5
S=eL
v:if a6==0{goto e
}
ht= *_i32(a,uint32(l0)+64)
hu= *_i32(a,uint32(l0)+52)
al=1
hv= *_i32(a,uint32(l0)+68)
hw=int32(*_u8(a,uint32(S+(eK+2))))
a7=int32(int64(hw)^int64(eR<<(uint(eO)%32)))&eP
eS=hv+a7<<(uint(al)%32)
hx=int32(*_u16(a,uint32(eS)))
*_u16(a,uint32(ht+hu&S<<(uint(al)%32)))=uint16(hx)
a8=a6-al
*_i32(a,uint32(l0)+uint32(_consts[52]))=a8
*_i32(a,uint32(l0)+72)=a7
*_u16(a,uint32(eS))=uint16(S)
if 2<uint32(a8+R){eR=a7
a6=a8
S=S+al
goto v
}
e:if 261<uint32(R){goto d
}
hy= *_i32(a,uint32(l0))
hz= *_i32(a,uint32(hy)+4)
if hz!=0{ba=R
goto o
}
d:a9= *_i32(a,uint32(l0)+60)
H= *_i32(a,uint32(l0)+uint32(_consts[53]))
if uint32(a9)<=uint32(H){goto f
}
hA= *_i32(a,uint32(l0)+116)
hB= *_i32(a,uint32(l0)+108)
T=hA+hB
if uint32(H)<uint32(T){goto w
}
eV=T+258
if uint32(eV)<=uint32(H){goto f
}
eW=eV-H
eX=a9-H
if uint32(eW)<uint32(eX){goto x
}
an=eX
y:if an!=0{goto z
}
A:hE= *_i32(a,uint32(l0)+uint32(_consts[53]))
eY=hE+an
B: *_i32(a,uint32(l0)+uint32(_consts[53]))=eY
f:return
p:bb=u-ap
if bb!=0{goto C
}
D:e2= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=e2-u
e3= *_i32(a,uint32(l0)+108)
U=e3-u
*_i32(a,uint32(l0)+108)=U
e4= *_i32(a,uint32(l0)+92)
*_i32(a,uint32(l0)+92)=e4-u
e5= *_i32(a,uint32(l0)+uint32(_consts[52]))
if uint32(U)<uint32(e5){goto E
}
F:I= *_i32(a,uint32(l0)+76)
bd=1
e6= *_i32(a,uint32(l0)+68)
be=e6+I<<(uint(bd)%32)
i= *_i32(a,uint32(l0)+44)
bf=I&3
if bf!=0{goto G
}
bm=be
bn=I
H:if 3<=uint32(I-bd){goto I
}
J:bF=1
e7= *_i32(a,uint32(l0)+64)
bG=e7+i<<(uint(bF)%32)
bH=i&3
if bH==0{goto K
}
bI=bH
bJ=bG
L:W=bJ-2
bK=int32(*_u16(a,uint32(W)))
bL=bK-i
if uint32(bL)<=uint32(bK){goto M
}
bM=0
N: *_u16(a,uint32(W))=uint16(bM)
bN=bI-1
if bN!=0{bI=bN
bJ=W
goto L
}
bO=W
bP=i& -4
O:if 3<=uint32(i-bF){goto P
}
Q: *_i32(a,uint32(l0)+uint32(_consts[54]))=1
X=ap+u
b7=U
goto q
C:bc= *_i32(a,uint32(l0)+56)
base.MemoryCopy(m,bc,bc+u,bb)
goto D
E: *_i32(a,uint32(l0)+uint32(_consts[52]))=U
goto F
G:bg=bf
bh=be
R:V=bh-2
bi=int32(*_u16(a,uint32(V)))
bj=bi-i
if uint32(bj)<=uint32(bi){goto S
}
bk=0
T: *_u16(a,uint32(V))=uint16(bk)
bl=bg-1
if bl!=0{bg=bl
bh=V
goto R
}
bm=V
bn=I& -4
goto H
S:bk=bj
goto T
I:v=bm-8
bo=bn
U:bp=int32(*_u16(a,uint32(v)))
bq=bp-i
if uint32(bq)<=uint32(bp){goto V
}
br=0
W: *_u16(a,uint32(v))=uint16(br)
bs=v+6
bt=int32(*_u16(a,uint32(bs)))
bu=bt-i
if uint32(bu)<=uint32(bt){goto X
}
bv=0
Y: *_u16(a,uint32(bs))=uint16(bv)
bw=v+4
bx=int32(*_u16(a,uint32(bw)))
by=bx-i
if uint32(by)<=uint32(bx){goto Z
}
bz=0
aa: *_u16(a,uint32(bw))=uint16(bz)
bA=v+2
bB=int32(*_u16(a,uint32(bA)))
bC=bB-i
if uint32(bC)<=uint32(bB){goto ab
}
bD=0
ac: *_u16(a,uint32(bA))=uint16(bD)
bE=bo-4
if bE!=0{v=v-8
bo=bE
goto U
}
goto J
V:br=bq
goto W
X:bv=bu
goto Y
Z:bz=by
goto aa
ab:bD=bC
goto ac
K:bO=bG
bP=i
goto O
M:bM=bL
goto N
P:w=bO-8
bQ=bP
ad:bR=int32(*_u16(a,uint32(w)))
bS=bR-i
if uint32(bS)<=uint32(bR){goto ae
}
bT=0
af: *_u16(a,uint32(w))=uint16(bT)
bU=w+6
bV=int32(*_u16(a,uint32(bU)))
bW=bV-i
if uint32(bW)<=uint32(bV){goto ag
}
bX=0
ah: *_u16(a,uint32(bU))=uint16(bX)
bY=w+4
bZ=int32(*_u16(a,uint32(bY)))
b0=bZ-i
if uint32(b0)<=uint32(bZ){goto ai
}
b1=0
aj: *_u16(a,uint32(bY))=uint16(b1)
b2=w+2
b3=int32(*_u16(a,uint32(b2)))
b4=b3-i
if uint32(b4)<=uint32(b3){goto ak
}
b5=0
al: *_u16(a,uint32(b2))=uint16(b5)
b6=bQ-4
if b6!=0{w=w-8
bQ=b6
goto ad
}
goto Q
ae:bT=bS
goto af
ag:bX=bW
goto ah
ai:b1=b0
goto aj
ak:b5=b4
goto al
r:b=Y
goto s
t:e8= *_i32(a,uint32(l0)+56)
f=e8+b7+b8
*_i32(a,uint32(k)+4)=Y-b
if b!=0{goto am
}
an:fa= *_i32(a,uint32(k)+28)
fb= *_i32(a,uint32(fa)+24)
switch fb-1{case 0:goto ao
case 1:goto ap
default:}
g:ho= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ho+b
hp= *_i32(a,uint32(k)+8)
*_i32(a,uint32(k)+8)=hp+b
hq= *_i32(a,uint32(l0)+116)
eJ=hq
goto u
am:e9= *_i32(a,uint32(k))
base.MemoryCopy(m,f,e9,b)
goto an
ap:fW= *_i32(a,uint32(k)+48)
o=0
if f==o{goto aq
}
ad=fW^ -1
if 23<=uint32(b){goto ar
}
aV=f
aj=b
aW=ad
as:if 8<=uint32(aj){goto at
}
r=aV
s=aj
ak=aW
au:if s==0{t=ak
goto a
}
ha=int32(*_u8(a,uint32(r)))
hb= *_i32(a,uint32((ha^ak)&255<<2)+uint32(_consts[55]))
aZ=hb^int32(uint32(ak)>>8)
if s==1{t=aZ
goto a
}
hc=int32(*_u8(a,uint32(r)+1))
eH=2
hd= *_i32(a,uint32((hc^aZ)&255<<(uint(eH)%32))+uint32(_consts[55]))
a0=hd^int32(uint32(aZ)>>8)
if s==eH{t=a0
goto a
}
he=int32(*_u8(a,uint32(r)+2))
hf= *_i32(a,uint32((he^a0)&255<<2)+uint32(_consts[55]))
a1=hf^int32(uint32(a0)>>8)
if s==3{t=a1
goto a
}
hg=int32(*_u8(a,uint32(r)+3))
hh= *_i32(a,uint32((hg^a1)&255<<2)+uint32(_consts[55]))
a2=hh^int32(uint32(a1)>>8)
if s==4{t=a2
goto a
}
hi=int32(*_u8(a,uint32(r)+4))
hj= *_i32(a,uint32((hi^a2)&255<<2)+uint32(_consts[55]))
a3=hj^int32(uint32(a2)>>8)
if s==5{t=a3
goto a
}
hk=int32(*_u8(a,uint32(r)+5))
hl= *_i32(a,uint32((hk^a3)&255<<2)+uint32(_consts[55]))
a4=hl^int32(uint32(a3)>>8)
if s==6{t=a4
goto a
}
hm=int32(*_u8(a,uint32(r)+6))
hn= *_i32(a,uint32((hm^a4)&255<<2)+uint32(_consts[55]))
t=hn^int32(uint32(a4)>>8)
a:eI=t^ -1
av: *_i32(a,uint32(k)+48)=eI
goto g
ao:b9= *_i32(a,uint32(k)+48)
A=b9&65535
B=int32(uint32(b9)>>16)
if b==1{goto aw
}
if f!=0{goto ax
}
dJ=1
ay:aP=dJ
h: *_i32(a,uint32(k)+48)=aP
goto g
aw:fc=int32(*_u8(a,uint32(f)))
aq=A+fc
if 65520<uint32(aq){goto az
}
ar=aq
aA:ca=ar+B
cb=ca<<16
if 65520<uint32(ca){goto aB
}
cc=cb
aC:aP=cc|ar
goto h
az:ar=aq-65521
goto aA
aB:cc=cb+983040
goto aC
ax:if 16<=uint32(b){goto aD
}
if b==0{K=A
aG=B
goto i
}
c1=b&3
if c1==0{goto aE
}
c2=b
aA=f
c3=A
c4=B
c5=c1
aF:aB=1
c6=aA+aB
c7=c2-aB
fJ=int32(*_u8(a,uint32(aA)))
aC=c3+fJ
c8=aC+c4
c9=c5-aB
if c9!=0{c2=c7
aA=c6
c3=aC
c4=c8
c5=c9
goto aF
}
da=c7
db=c6
aD=aC
aE=c8
aG:if uint32(b)<4{K=aD
aG=aE
goto i
}
dc=da
D=db
dd=aD
de=aE
aH:fK=int32(*_u8(a,uint32(D)))
df=dd+fK
fL=int32(*_u8(a,uint32(D+1)))
dg=df+fL
fM=int32(*_u8(a,uint32(D+2)))
dh=dg+fM
fN=int32(*_u8(a,uint32(D+3)))
aF=dh+fN
di=aF+(dh+(dg+(de+df)))
dj=4
dk=dc-dj
if dk!=0{dc=dk
D=D+dj
dd=aF
de=di
goto aH
}
K=aF
aG=di
i:dl=65521
fO=base.I32_rem_u_s(aG,dl)
if 65520<uint32(K){goto aI
}
dm=K
aJ:aP=fO<<16|dm
goto h
j:dJ=dI<<16|dH
goto ay
c:dG=65521
fU=base.I32_rem_u_s(aO,dG)
fV=base.I32_rem_u_s(aN,dG)
dH=fV
dI=fU
goto j
k:if uint32(J)<4{aN=aK
aO=aL
goto c
}
dx=dv
E=dw
dy=aK
dz=aL
aK:fQ=int32(*_u8(a,uint32(E)))
dA=dy+fQ
fR=int32(*_u8(a,uint32(E+1)))
dB=dA+fR
fS=int32(*_u8(a,uint32(E+2)))
dC=dB+fS
fT=int32(*_u8(a,uint32(E+3)))
aM=dC+fT
dD=aM+(dC+(dB+(dz+dA)))
dE=4
dF=dx-dE
if dF!=0{dx=dF
E=E+dE
dy=aM
dz=dD
goto aK
}
aN=aM
aO=dD
goto c
aL:dn=J
aH=ax
do=ay
dp=az
dq=c0
aM:aI=1
dr=aH+aI
ds=dn-aI
fP=int32(*_u8(a,uint32(aH)))
aJ=do+fP
dt=aJ+dp
du=dq-aI
if du!=0{dn=ds
aH=dr
do=aJ
dp=dt
dq=du
goto aM
}
dv=ds
dw=dr
aK=aJ
aL=dt
goto k
aD:if 5552<=uint32(b){goto aN
}
cB=f
cC=b
cD=A
cE=B
aO:g=cB
cF=cC
cG=cD
cH=cE
aP:ft=int32(*_u8(a,uint32(g)))
cI=cG+ft
fu=int32(*_u8(a,uint32(g+1)))
cJ=cI+fu
fv=int32(*_u8(a,uint32(g+2)))
cK=cJ+fv
fw=int32(*_u8(a,uint32(g+3)))
cL=cK+fw
fx=int32(*_u8(a,uint32(g+4)))
cM=cL+fx
fy=int32(*_u8(a,uint32(g+5)))
cN=cM+fy
fz=int32(*_u8(a,uint32(g+6)))
cO=cN+fz
fA=int32(*_u8(a,uint32(g+7)))
cP=cO+fA
fB=int32(*_u8(a,uint32(g+8)))
cQ=cP+fB
fC=int32(*_u8(a,uint32(g+9)))
cR=cQ+fC
fD=int32(*_u8(a,uint32(g+10)))
cS=cR+fD
fE=int32(*_u8(a,uint32(g+11)))
cT=cS+fE
fF=int32(*_u8(a,uint32(g+12)))
cU=cT+fF
fG=int32(*_u8(a,uint32(g+13)))
cV=cU+fG
fH=int32(*_u8(a,uint32(g+14)))
cW=cV+fH
cX=15
fI=int32(*_u8(a,uint32(g+cX)))
ab=cW+fI
aw=cI+cH+cJ+cK+cL+cM+cN+cO+cP+cQ+cR+cS+cT+cU+cV+cW+ab
cY=16
cZ=g+cY
ac=cF-cY
if uint32(cX)<uint32(ac){g=cZ
cF=ac
cG=ab
cH=aw
goto aP
}
if ac==0{aN=ab
aO=aw
goto c
}
ax=cZ
J=ac
ay=ab
az=aw
aQ:c0=J&3
if c0!=0{goto aL
}
dv=J
dw=ax
aK=ay
aL=az
goto k
aN:as=f
cd=b
ce=A
cf=B
aR:cg=ce
ch=cf
at=0
aS:h=as+at
fd=int32(*_u8(a,uint32(h)))
ci=cg+fd
fe=int32(*_u8(a,uint32(h+1)))
cj=ci+fe
ff=int32(*_u8(a,uint32(h+2)))
ck=cj+ff
fg=int32(*_u8(a,uint32(h+3)))
cl=ck+fg
fh=int32(*_u8(a,uint32(h+4)))
cm=cl+fh
fi=int32(*_u8(a,uint32(h+5)))
cn=cm+fi
fj=int32(*_u8(a,uint32(h+6)))
co=cn+fj
fk=int32(*_u8(a,uint32(h+7)))
cp=co+fk
fl=int32(*_u8(a,uint32(h+8)))
cq=cp+fl
fm=int32(*_u8(a,uint32(h+9)))
cr=cq+fm
fn=int32(*_u8(a,uint32(h+10)))
cs=cr+fn
fo=int32(*_u8(a,uint32(h+11)))
ct=cs+fo
fp=int32(*_u8(a,uint32(h+12)))
cu=ct+fp
fq=int32(*_u8(a,uint32(h+13)))
cv=cu+fq
fr=int32(*_u8(a,uint32(h+14)))
cw=cv+fr
fs=int32(*_u8(a,uint32(h+15)))
au=cw+fs
cx=ci+ch+cj+ck+cl+cm+cn+co+cp+cq+cr+cs+ct+cu+cv+cw+au
cy=at+16
if cy!=5552{cg=au
ch=cx
at=cy
goto aS
}
cz=65521
Z=base.I32_rem_u_s(cx,cz)
aa=base.I32_rem_u_s(au,cz)
cA=5552
av=as+cA
C=cd-cA
if 5551<uint32(C){as=av
cd=C
ce=aa
cf=Z
goto aR
}
if C==0{dH=aa
dI=Z
goto j
}
if uint32(C)<16{ax=av
J=C
ay=aa
az=Z
goto aQ
}
cB=av
cC=C
cD=aa
cE=Z
goto aO
aE:da=b
db=f
aD=A
aE=B
goto aG
aI:dm=K-dl
goto aJ
aq:eI=0
goto av
ar:if f&3==0{x=f
F=b
G=ad
goto b
}
fX=int32(*_u8(a,uint32(f)))
fY= *_i32(a,uint32((fX^ad)&255<<2)+uint32(_consts[55]))
aQ=fY^int32(uint32(ad)>>8)
dK=1
dL=f+dK
dM=b-dK
if dM==0{goto l
}
if dL&3==0{goto l
}
fZ=int32(*_u8(a,uint32(f)+1))
aR=2
f0= *_i32(a,uint32((fZ^aQ)&255<<(uint(aR)%32))+uint32(_consts[55]))
aS=f0^int32(uint32(aQ)>>8)
dN=f+aR
dO=b-aR
if dO==0{goto m
}
if dN&3==0{goto m
}
f1=int32(*_u8(a,uint32(f)+2))
f2= *_i32(a,uint32((f1^aS)&255<<2)+uint32(_consts[55]))
aT=f2^int32(uint32(aS)>>8)
dP=3
dQ=f+dP
dR=b-dP
if dR==0{goto n
}
if dQ&3==0{goto n
}
f3=int32(*_u8(a,uint32(f)+3))
f4= *_i32(a,uint32((f3^aT)&255<<2)+uint32(_consts[55]))
dS=4
x=f+dS
F=b-dS
G=f4^int32(uint32(aT)>>8)
b:aU=base.I32_div_u_s(F,int32(20))
dT=aU-1
if dT==0{goto aT
}
dU=G
y=x
dV=o
dW=o
dX=o
dY=o
dZ=dT
aU:f5= *_i32(a,uint32(y))
ae=f5^dU
L=22
j=1020
f6= *_i32(a,uint32(int32(uint32(ae)>>(uint(L)%32))&j)+uint32(_consts[56]))
N=14
f7= *_i32(a,uint32(int32(uint32(ae)>>(uint(N)%32))&j)+uint32(_consts[57]))
O=6
f8= *_i32(a,uint32(int32(uint32(ae)>>(uint(O)%32))&j)+uint32(_consts[58]))
P=255
Q=2
f9= *_i32(a,uint32(ae&P<<(uint(Q)%32))+uint32(_consts[59]))
d0=f6^(f7^(f8^f9))
ga= *_i32(a,uint32(y+16))
af=ga^dY
gb= *_i32(a,uint32(int32(uint32(af)>>(uint(L)%32))&j)+uint32(_consts[56]))
gc= *_i32(a,uint32(int32(uint32(af)>>(uint(N)%32))&j)+uint32(_consts[57]))
gd= *_i32(a,uint32(int32(uint32(af)>>(uint(O)%32))&j)+uint32(_consts[58]))
ge= *_i32(a,uint32(af&P<<(uint(Q)%32))+uint32(_consts[59]))
d1=gb^(gc^(gd^ge))
gf= *_i32(a,uint32(y+12))
ag=gf^dX
gg= *_i32(a,uint32(int32(uint32(ag)>>(uint(L)%32))&j)+uint32(_consts[56]))
gh= *_i32(a,uint32(int32(uint32(ag)>>(uint(N)%32))&j)+uint32(_consts[57]))
gi= *_i32(a,uint32(int32(uint32(ag)>>(uint(O)%32))&j)+uint32(_consts[58]))
gj= *_i32(a,uint32(ag&P<<(uint(Q)%32))+uint32(_consts[59]))
d2=gg^(gh^(gi^gj))
gk= *_i32(a,uint32(y+8))
ah=gk^dV
gl= *_i32(a,uint32(int32(uint32(ah)>>(uint(L)%32))&j)+uint32(_consts[56]))
gm= *_i32(a,uint32(int32(uint32(ah)>>(uint(N)%32))&j)+uint32(_consts[57]))
gn= *_i32(a,uint32(int32(uint32(ah)>>(uint(O)%32))&j)+uint32(_consts[58]))
gp= *_i32(a,uint32(ah&P<<(uint(Q)%32))+uint32(_consts[59]))
d3=gl^(gm^(gn^gp))
gq= *_i32(a,uint32(y+4))
ai=gq^dW
gr= *_i32(a,uint32(int32(uint32(ai)>>(uint(L)%32))&j)+uint32(_consts[56]))
gs= *_i32(a,uint32(int32(uint32(ai)>>(uint(N)%32))&j)+uint32(_consts[57]))
gt= *_i32(a,uint32(int32(uint32(ai)>>(uint(O)%32))&j)+uint32(_consts[58]))
gu= *_i32(a,uint32(ai&P<<(uint(Q)%32))+uint32(_consts[59]))
d4=gr^(gs^(gt^gu))
d5=dZ-1
if d5!=0{dU=d0
y=y+20
dV=d3
dW=d4
dX=d2
dY=d1
dZ=d5
goto aU
}
d6=20
z=x+aU*d6-d6
d7=d0
d8=d3
d9=d4
ea=d2
eb=d1
aV:gv= *_i32(a,uint32(z)+16)
gw= *_i32(a,uint32(z)+12)
gx= *_i32(a,uint32(z)+8)
gy= *_i32(a,uint32(z)+4)
gz= *_i32(a,uint32(z))
ec=gz^d7
c=8
d=255
e=2
gA= *_i32(a,uint32(ec&d<<(uint(e)%32))+uint32(_consts[55]))
ed=int32(uint32(ec)>>(uint(c)%32))^gA
gB= *_i32(a,uint32(ed&d<<(uint(e)%32))+uint32(_consts[55]))
ee=int32(uint32(ed)>>(uint(c)%32))^gB
gC= *_i32(a,uint32(ee&d<<(uint(e)%32))+uint32(_consts[55]))
ef=int32(uint32(ee)>>(uint(c)%32))^gC
gD= *_i32(a,uint32(ef&d<<(uint(e)%32))+uint32(_consts[55]))
eg=gy^(gD^d9)^int32(uint32(ef)>>(uint(c)%32))
gE= *_i32(a,uint32(eg&d<<(uint(e)%32))+uint32(_consts[55]))
eh=int32(uint32(eg)>>(uint(c)%32))^gE
gF= *_i32(a,uint32(eh&d<<(uint(e)%32))+uint32(_consts[55]))
ei=int32(uint32(eh)>>(uint(c)%32))^gF
gG= *_i32(a,uint32(ei&d<<(uint(e)%32))+uint32(_consts[55]))
ej=int32(uint32(ei)>>(uint(c)%32))^gG
gH= *_i32(a,uint32(ej&d<<(uint(e)%32))+uint32(_consts[55]))
ek=gx^(gH^d8)^int32(uint32(ej)>>(uint(c)%32))
gI= *_i32(a,uint32(ek&d<<(uint(e)%32))+uint32(_consts[55]))
el=int32(uint32(ek)>>(uint(c)%32))^gI
gJ= *_i32(a,uint32(el&d<<(uint(e)%32))+uint32(_consts[55]))
em=int32(uint32(el)>>(uint(c)%32))^gJ
gK= *_i32(a,uint32(em&d<<(uint(e)%32))+uint32(_consts[55]))
en=int32(uint32(em)>>(uint(c)%32))^gK
gL= *_i32(a,uint32(en&d<<(uint(e)%32))+uint32(_consts[55]))
eo=gw^(gL^ea)^int32(uint32(en)>>(uint(c)%32))
gM= *_i32(a,uint32(eo&d<<(uint(e)%32))+uint32(_consts[55]))
ep=int32(uint32(eo)>>(uint(c)%32))^gM
gN= *_i32(a,uint32(ep&d<<(uint(e)%32))+uint32(_consts[55]))
eq=int32(uint32(ep)>>(uint(c)%32))^gN
gO= *_i32(a,uint32(eq&d<<(uint(e)%32))+uint32(_consts[55]))
er=int32(uint32(eq)>>(uint(c)%32))^gO
gP= *_i32(a,uint32(er&d<<(uint(e)%32))+uint32(_consts[55]))
es=gv^(gP^eb)^int32(uint32(er)>>(uint(c)%32))
gQ= *_i32(a,uint32(es&d<<(uint(e)%32))+uint32(_consts[55]))
et=int32(uint32(es)>>(uint(c)%32))^gQ
gR= *_i32(a,uint32(et&d<<(uint(e)%32))+uint32(_consts[55]))
eu=int32(uint32(et)>>(uint(c)%32))^gR
gS= *_i32(a,uint32(eu&d<<(uint(e)%32))+uint32(_consts[55]))
ev=int32(uint32(eu)>>(uint(c)%32))^gS
gT= *_i32(a,uint32(ev&d<<(uint(e)%32))+uint32(_consts[55]))
aV=z+20
aj=F+aU*-20
aW=int32(uint32(ev)>>(uint(c)%32))^gT
goto as
l:x=dL
F=dM
G=aQ
goto b
m:x=dN
F=dO
G=aS
goto b
n:x=dQ
F=dR
G=aT
goto b
aT:z=x
d7=G
d8=o
d9=o
ea=o
eb=o
goto aV
at:l=aV
ew=aj
aX=aW
aW:gU=int32(*_u8(a,uint32(l)))
q=255
p=2
gV= *_i32(a,uint32((gU^aX)&q<<(uint(p)%32))+uint32(_consts[55]))
n=8
ex=gV^int32(uint32(aX)>>(uint(n)%32))
gW=int32(*_u8(a,uint32(l+1)))
gX= *_i32(a,uint32((gW^ex)&q<<(uint(p)%32))+uint32(_consts[55]))
ey=int32(uint32(ex)>>(uint(n)%32))^gX
gY=int32(*_u8(a,uint32(l+p)))
gZ= *_i32(a,uint32((gY^ey)&q<<(uint(p)%32))+uint32(_consts[55]))
ez=int32(uint32(ey)>>(uint(n)%32))^gZ
g0=int32(*_u8(a,uint32(l+3)))
g1= *_i32(a,uint32((g0^ez)&q<<(uint(p)%32))+uint32(_consts[55]))
eA=int32(uint32(ez)>>(uint(n)%32))^g1
g2=int32(*_u8(a,uint32(l+4)))
g3= *_i32(a,uint32((g2^eA)&q<<(uint(p)%32))+uint32(_consts[55]))
eB=int32(uint32(eA)>>(uint(n)%32))^g3
g4=int32(*_u8(a,uint32(l+5)))
g5= *_i32(a,uint32((g4^eB)&q<<(uint(p)%32))+uint32(_consts[55]))
eC=int32(uint32(eB)>>(uint(n)%32))^g5
g6=int32(*_u8(a,uint32(l+6)))
g7= *_i32(a,uint32((g6^eC)&q<<(uint(p)%32))+uint32(_consts[55]))
eD=int32(uint32(eC)>>(uint(n)%32))^g7
eE=7
g8=int32(*_u8(a,uint32(l+eE)))
g9= *_i32(a,uint32((g8^eD)&q<<(uint(p)%32))+uint32(_consts[55]))
eF=int32(uint32(eD)>>(uint(n)%32))^g9
eG=l+n
aY=ew-n
if uint32(eE)<uint32(aY){l=eG
ew=aY
aX=eF
goto aW
}
r=eG
s=aY
ak=eF
goto au
w:eT=258
eU=a9-T
if uint32(eT)<=uint32(eU){goto aX
}
am=eU
aY:if am!=0{goto aZ
}
a0:eY=T+am
goto B
aX:am=eT
goto aY
aZ:hC= *_i32(a,uint32(l0)+56)
base.MemoryFill(m,hC+T,int32(0),am)
goto a0
x:an=eW
goto y
z:hD= *_i32(a,uint32(l0)+56)
base.MemoryFill(m,hD+H,int32(0),an)
goto A
}
func Fn15885(m*base.Module,l0 int32){a:=m.M
var g,h,i,c,j,k,d,l,n,e,o,b,f,p,q,r int32
var s,t,u,v,w,x int32
g=m.G0
h=m.G4
if g-h<65536{goto e
}
i=m.G0
m.G0=i-32
if l0!=0{goto f
}
g:x=m.G0
m.G0=x+32
return
e:base.Wasm_trap_unreachable()
for{}
f:c= *_i32(a,uint32(l0)+48)
if c==0{goto b
}
j= *_i32(a,uint32(l0)+52)
if j!=0{goto b
}
Fn15366(m,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:d= *_i32(a,uint32(l0)+92)
if d!=0{goto h
}
i:n= *_i32(a,uint32(l0)+32)
if n==0{goto c
}
e= *_i32(a,uint32(l0)+28)
if e==0{goto c
}
Fn15887(m,e)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i64(a,uint32(l0)+28)=0
c:b= *_i32(a,uint32(l0)+128)
if b!=0{goto j
}
k:t= *_i32(a,uint32(l0)+80)
Fn15097(m,t)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[v].(func(*base.Module,int32))(m,l0)
a=m.M
w=m.ExcPending
if w==0{goto g
}
a:return
h:Fn15886(m,d)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
goto i
j:f= *_i32(a,uint32(b))
if f!=0{goto l
}
d:r= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[r].(func(*base.Module,int32))(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto k
l:p= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[p].(func(*base.Module,int32))(m,f)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto d
goto d
}
func Fn15886(m*base.Module,l0 int32){a:=m.M
var p,ah,q,ai,r,aj,f,s,ak,t,al,am,an,ao,ap,u int32
var aq,ar,v,as,at,w,au,x,g,y,av,z,A,aw,ax,ay int32
var B,az,aA,C,aB,aC,D,d,E,F,aD,aE,G,aF,aG,aH int32
var H,e,I,J,aI,aJ,K,aK,aL,aM,L,h,N,aN,aO,aP int32
var O,P,i,Q,aQ,b,aR,R,aS,aT,S,aU,aV,aW,T,aX int32
var aY,U,aZ,V,a0,a1,W,j,X,a2,a3,a4,a5,Y,a6,a7 int32
var a8,a9,Z,ba,aa,k,ab,ac,l,bb,bc,bd,ad,be,bf,n int32
var bg,bh,o,ae,bi,bj,bk,bl,af,bm,ag,bn,bo,bp,bq int32
var c int64
if l0!=0{goto f
}
g:return
f:p= *_i32(a,uint32(l0)+72)
if p!=0{goto h
}
i:q= *_i32(a,uint32(l0)+88)
if q!=0{goto j
}
k:r= *_i32(a,uint32(l0)+128)
if r!=0{goto l
}
m:w= *_i32(a,uint32(l0)+140)
if w!=0{goto n
}
o:D= *_i32(a,uint32(l0)+116)
if D!=0{goto p
}
q:H= *_i32(a,uint32(l0)+120)
if H!=0{goto r
}
s:L= *_i32(a,uint32(l0)+112)
if L!=0{goto t
}
u:aP= *_i32(a,uint32(l0)+164)
if aP!=0{goto v
}
w:Z= *_i32(a,uint32(l0)+100)
if Z!=0{goto x
}
y:o= *_i32(a,uint32(l0)+180)
if o!=0{goto z
}
A:af= *_i32(a,uint32(l0)+156)
if af!=0{goto B
}
C:ag= *_i32(a,uint32(l0)+48)
if ag!=0{goto D
}
b:bp= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[bp].(func(*base.Module,int32))(m,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto g
h:Fn16058(m,p)
a=m.M
ah=m.ExcPending
if ah==0{goto i
}
a:return
j:Fn15885(m,q)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto k
l:aj= *_i32(a,uint32(l0)+132)
if 0<aj{goto E
}
v=r
F:as= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[as].(func(*base.Module,int32))(m,v)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto m
E:f=0
s=0
G:ak= *_i32(a,uint32(l0)+128)
t= *_i32(a,uint32(ak+f))
al= *_i32(a,uint32(t)+4)
am= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[am].(func(*base.Module,int32))(m,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[ao].(func(*base.Module,int32))(m,t)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
u=s+1
aq= *_i32(a,uint32(l0)+132)
if u<aq{f=f+4
s=u
goto G
}
ar= *_i32(a,uint32(l0)+128)
v=ar
goto F
n:au= *_i32(a,uint32(l0)+144)
if 0<au{goto H
}
C=w
I:aB= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aB].(func(*base.Module,int32))(m,C)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto o
H:x=0
g=x
y=x
J:av= *_i32(a,uint32(l0)+140)
z= *_i32(a,uint32(av+g))
A= *_i32(a,uint32(z)+4)
if A!=0{goto K
}
L:ax= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[ax].(func(*base.Module,int32))(m,z)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
B=y+1
az= *_i32(a,uint32(l0)+144)
if B<az{g=g+4
y=B
goto J
}
aA= *_i32(a,uint32(l0)+140)
C=aA
goto I
K:Fn16058(m,A)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto L
p:d=D
M:E= *_i32(a,uint32(d)+4)
F= *_i32(a,uint32(d)+12)
if F!=0{goto N
}
O:G= *_i32(a,uint32(d)+32)
if G!=0{goto P
}
Q:aG= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aG].(func(*base.Module,int32))(m,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if E!=0{d=E
goto M
}
*_i32(a,uint32(l0)+116)=0
goto q
N:aD= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aD].(func(*base.Module,int32))(m,F)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto O
P:Fn15687(m,G)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto Q
r:e=H
R:I= *_i32(a,uint32(e)+4)
J= *_i32(a,uint32(e)+12)
if J!=0{goto S
}
T:K= *_i32(a,uint32(e)+32)
if K!=0{goto U
}
V:aL= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aL].(func(*base.Module,int32))(m,e)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if I!=0{e=I
goto R
}
*_i32(a,uint32(l0)+120)=0
goto s
S:aI= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aI].(func(*base.Module,int32))(m,J)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto T
U:Fn15687(m,K)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto V
t:h=L
W:N= *_i32(a,uint32(h))
aN= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aN].(func(*base.Module,int32))(m,h)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if N!=0{h=N
goto W
}
goto u
v:O= *_i32(a,uint32(l0)+168)
if O!=0{goto X
}
Y:a1= *_i32(a,uint32(l0)+172)
if 0<a1{goto Z
}
aa:a7= *_i32(a,uint32(l0)+164)
a8= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[a8].(func(*base.Module,int32))(m,a7)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto w
X:if 0<O{goto ab
}
ac: *_i32(a,uint32(l0)+168)=0
goto Y
ab:P=0
i=P
Q=P
ad:aQ= *_i32(a,uint32(l0)+164)
b= *_i32(a,uint32(aQ+i))
aR=int32(*_u8(a,uint32(b)+32))
if aR&1==0{goto c
}
R= *_i32(a,uint32(b)+12)
if R!=0{goto ae
}
af:S= *_i32(a,uint32(b)+16)
if S==0{goto c
}
aU= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aU].(func(*base.Module,int32))(m,S)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c:aW=int32(*_u8(a,uint32(b)+32))
if aW&2==0{goto d
}
T= *_i32(a,uint32(b)+20)
if T==0{goto d
}
aX= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aX].(func(*base.Module,int32))(m,T)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d:U= *_i32(a,uint32(b)+24)
if U!=0{goto ag
}
ah: *_i32(a,uint32(b)+56)=0
c=0
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
*_i64(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=c
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
V=Q+1
a0= *_i32(a,uint32(l0)+168)
if V<a0{i=i+4
Q=V
goto ad
}
goto ac
ae:aS= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[aS].(func(*base.Module,int32))(m,R)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto af
ag:Fn16058(m,U)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto ah
Z:W=0
j=W
X=W
ai:a2= *_i32(a,uint32(l0)+164)
a3= *_i32(a,uint32(a2+j))
a4= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[a4].(func(*base.Module,int32))(m,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Y=X+1
a6= *_i32(a,uint32(l0)+172)
if Y<a6{j=j+4
X=Y
goto ai
}
goto aa
x:ba= *_i32(a,uint32(l0)+104)
if ba<=0{n=Z
goto e
}
aa=0
k=aa
ab=aa
aj:ac= *_i32(a,uint32(l0)+100)
l= *_i32(a,uint32(ac+k))
if l==0{n=ac
goto e
}
Fn15888(m,l0,l)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[bc].(func(*base.Module,int32))(m,l)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ad=ab+1
be= *_i32(a,uint32(l0)+104)
if ad<be{k=k+4
ab=ad
goto aj
}
bf= *_i32(a,uint32(l0)+100)
n=bf
e:bg= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[bg].(func(*base.Module,int32))(m,n)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto y
z:ae= *_i32(a,uint32(o))
if ae!=0{goto ak
}
al:bk= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[bk].(func(*base.Module,int32))(m,o)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto A
ak:bi= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[bi].(func(*base.Module,int32))(m,ae)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto al
B:Fn15097(m,af)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto C
D:bn= *(*int32)(unsafe.Add(a,_consts[60]))
m.T0[bn].(func(*base.Module,int32))(m,ag)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
goto b
}
func Fn16352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,ad,e,ae,c,af,C,D,ag,b,ah,u,E,ai,F,aj int32
var G,ak,al,H,am,f,I,an,J,ao,ap,aq,h,K,i,L int32
var j,ar,as,v,k,l,at,au,w,av,aw,ax,ay,x,az,aA int32
var y,aB,aC,N,aD,n,o,aE,aF,z,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,O,p,aT,aU,P,A,aV,aW,aX int32
var Q,aY,aZ,a0,a1,a2,a3,q,a4,a5,R,S,a6,a7,a8,r int32
var a9,ba,T,U,bb,bc,bd,s,t,be,bf,V,bg,d,bh,bi int32
var bj,W int32
var X,bk,Y,Z,B,aa,ab,ac,bl,bm int64
g=0
ad=m.G0
e=ad-16
m.G0=e
ae= *_i32(a,uint32(l1))
*_i32(a,uint32(e)+12)=ae
c=Fn17080(m,g,e+12,l2,24110112)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if c==0{d=g
goto b
}
if l0!=0{goto k
}
l:D=Fn16555(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if D==0{d=g
goto b
}
b=D
m:ah= *_i32(a,uint32(c))
if ah!=1{goto n
}
u= *_i32(a,uint32(c)+4)
E=u>>8
if E==3{goto c
}
if E==254{goto c
}
if u==256{goto c
}
s=259
t=295
d:Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9135520,t,8430600)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
V=0
Fn17930(m,20,s,V,V)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
d=b
b:Fn17094(m,c,24110112)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if l0!=0{goto o
}
e:Fn16556(m,d)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
p:W=0
q:m.G0=e+16
return W
a:return 0
k:C= *_i32(a,uint32(l0))
if C!=0{b=C
goto m
}
goto l
n:s=254
t=288
goto d
c: *_i32(a,uint32(b))=u
ai= *_i32(a,uint32(c)+120)
*_i32(a,uint32(b)+724)=ai
F= *_i32(a,uint32(c)+8)
aj= *_i32(a,uint32(F))
if aj!=2{goto r
}
G= *_i32(a,uint32(F)+8)
ak=int32(*_u8(a,uint32(G)))
al=int32(*_u8(a,uint32(G)+1))
H=ak<<8|al|50331648
*_i32(a,uint32(b)+720)=H
am=m.G0
f=am+ -64
m.G0=f
*_i32(a,uint32(f)+12)=H
I=Fn16502(m,f,27899088,9)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if I!=0{h=I
goto f
}
J=Fn16502(m,f,27899664,167)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if J!=0{h=J
goto f
}
ap=Fn16502(m,f,27910352,2)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h=ap
f:m.G0=f- -64
*_i32(a,uint32(b)+716)=h
if h==0{d=b
goto b
}
K=0
i= *_i32(a,uint32(c)+20)
if i==K{v=K
goto g
}
L=0
j= *_i32(a,uint32(i))
if j==L{v=L
goto g
}
if 32<uint32(j){d=b
goto b
}
if j!=0{goto s
}
t:as= *_i32(a,uint32(i))
v=as
g: *_i32(a,uint32(b)+584)=v
k= *_i32(a,uint32(c)+16)
if k==0{w=g
goto h
}
l= *_i32(a,uint32(k))
if l==0{w=g
goto h
}
if 512<uint32(l){d=b
goto b
}
if l!=0{goto u
}
v:au= *_i32(a,uint32(k))
w=au
h: *_i32(a,uint32(b)+4)=w
X= *_i64(a,uint32(c)+32)
if X!=0{goto w
}
bk=Fn19039(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Y=bk
x: *_i64(a,uint32(b)+696)=Y
Z= *_i64(a,uint32(c)+40)
if Z==0{goto y
}
B=Z*1000000000
z: *_i64(a,uint32(b)+688)=B
aa= *_i64(a,uint32(b)+696)
ab=aa+B
if uint64(ab)<uint64(aa){goto A
}
ac=ab
B: *_i64(a,uint32(b)+704)=ac
aw= *_i32(a,uint32(b)+672)
Fn20024(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(c)+48)
*_i32(a,uint32(b)+672)=ay
x=0
*_i32(a,uint32(c)+48)=x
az= *_i32(a,uint32(b)+668)
Fn18570(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+668)=0
y= *_i32(a,uint32(c)+124)
if y!=0{goto C
}
D:n= *_i32(a,uint32(c)+52)
if n==0{z=x
goto i
}
o= *_i32(a,uint32(n))
if o==0{z=x
goto i
}
if 32<uint32(o){d=b
goto b
}
if o!=0{goto E
}
F:aF= *_i32(a,uint32(n))
z=aF
i: *_i32(a,uint32(b)+620)=z
aG= *_i32(a,uint32(c)+56)
*_i32(a,uint32(b)+680)=aG
aH= *_i32(a,uint32(c)+60)
aI=Fn16353(m,b+736,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{d=b
goto b
}
aK= *_i32(a,uint32(c)+80)
aL=Fn16353(m,b+656,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{d=b
goto b
}
aN= *_i32(a,uint32(c)+84)
aO=Fn16353(m,b+660,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{d=b
goto b
}
bl= *_i64(a,uint32(c)+64)
*_u32(a,uint32(b)+748)=uint32(bl)
aQ= *_i32(a,uint32(c)+72)
*_i32(a,uint32(b)+752)=aQ
aR= *_i32(a,uint32(b)+740)
Fn18829(m,aR,9135520,373)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
O=0
p= *_i32(a,uint32(c)+76)
if p!=0{goto G
}
P=O
H: *_i32(a,uint32(b)+740)=P
A= *_i32(a,uint32(c)+12)
if A!=0{goto I
}
Q=0
J: *_i32(a,uint32(b)+712)=Q
aY= *_i32(a,uint32(c)+88)
aZ=Fn16353(m,b+772,aY)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{d=b
goto b
}
bm= *_i64(a,uint32(c)+96)
*_u32(a,uint32(b)+784)=uint32(bm)
a1= *_i32(a,uint32(c)+104)
*_i32(a,uint32(b)+756)=a1
a2= *_i32(a,uint32(b)+760)
Fn18829(m,a2,9135520,401)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
q= *_i32(a,uint32(c)+108)
if q!=0{goto K
}
R=O
S=0
L: *_i32(a,uint32(b)+764)=S
*_i32(a,uint32(b)+760)=R
a6= *_i32(a,uint32(c)+112)
*_u8(a,uint32(b)+768)=uint8(a6)
a7= *_i32(a,uint32(b)+776)
Fn18829(m,a7,9135520,413)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
r= *_i32(a,uint32(c)+116)
if r!=0{goto M
}
T=0
U=0
N: *_i32(a,uint32(b)+780)=U
*_i32(a,uint32(b)+776)=T
Fn17094(m,c,24110112)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if l0==0{goto j
}
bc= *_i32(a,uint32(l0))
if bc!=0{goto j
}
*_i32(a,uint32(l0))=b
j:bd= *_i32(a,uint32(e)+12)
*_i32(a,uint32(l1))=bd
W=b
goto q
r:s=137
t=304
goto d
s:ar= *_i32(a,uint32(i)+8)
base.MemoryCopy(m,b+588,ar,j)
goto t
u:at= *_i32(a,uint32(k)+8)
base.MemoryCopy(m,b+72,at,l)
goto v
w:Y=X*1000000000
goto x
y:B=3000000000
goto z
A:ac= -1
goto B
C:aB= *_i32(a,uint32(y)+8)
*_i32(a,uint32(e)+8)=aB
aC= *_i32(a,uint32(y))
N=Fn20004(m,e+8,aC,l3,l4)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+668)=N
if N==0{d=b
goto b
}
goto D
E:aE= *_i32(a,uint32(n)+8)
base.MemoryCopy(m,b+624,aE,o)
goto F
G:aT= *_i32(a,uint32(p))
*_i32(a,uint32(b)+744)=aT
aU= *_i32(a,uint32(p)+8)
*_i32(a,uint32(p)+8)=0
P=aU
goto H
I:aV= *_i32(a,uint32(A))
if aV==1{aW= *_i32(a,uint32(A)+8)
aX=int32(*_u8(a,uint32(aW)))
Q=aX
goto J
}
s=271
t=384
goto d
K:a4= *_i32(a,uint32(q)+8)
*_i32(a,uint32(q)+8)=0
a5= *_i32(a,uint32(q))
R=a4
S=a5
goto L
M:a9= *_i32(a,uint32(r)+8)
*_i32(a,uint32(r)+8)=0
ba= *_i32(a,uint32(r))
T=a9
U=ba
goto N
o:bi= *_i32(a,uint32(l0))
if bi==d{goto p
}
goto e
goto e
}
func Fn17100(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,B,C,e,l,d,c,D,n,E,F,o,G,H,p,I int32
var J,K,L,N,O,q,P,Q,r,R,S,s,T,t,U,V int32
var W,u,X,v,Y,Z,aa,ab,ac,w,i,ad,ae,x,af,ag int32
var f,y,ah,ai,aj,ak,z,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,g,h,aw,ax,j,ay,b,k,az int32
A=m.G0
B=m.G4
if A-B<65536{goto j
}
C=m.G0
m.G0=C-32
e= *_i32(a,uint32(l1)+16)
if e!=0{goto k
}
l:d=0
m:c=1
D=int32(*_u8(a,uint32(l1)))
switch D{case 0:goto n
case 1,6:goto o
case 2:goto p
default:b=c
case 4:goto q
case 5:goto r
}
b:k=b
g:az=m.G0
m.G0=az+32
return k
j:base.Wasm_trap_unreachable()
for{}
k:l= *_i32(a,uint32(e)+16)
if l!=0{d=l
goto m
}
goto l
d:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9119649,h,8436439)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
j=0
Fn17930(m,13,g,j,j)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b=j
goto b
c:g=524301
h=162
goto d
h:Fn17095(m,l0,l1,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
g=100
h=168
goto d
f:ar= *_i32(a,uint32(l0))
as= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(ar+as))= -1
if d==0{b=c
goto b
}
at=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,1,l0,l1,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{b=c
goto b
}
goto h
o:if d==0{goto s
}
t=0
U=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,t,l0,l1,t)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
switch U{case 0:g=100
h=168
goto d
default:case 2:b=c
goto b
}
s:if l2==0{goto t
}
v= *_i32(a,uint32(l1)+20)
if v!=0{goto u
}
v:Z=Fn17133(m,l0,0,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<0{goto c
}
w:if l0==0{goto e
}
w= *_i32(a,uint32(l0))
if w==0{goto e
}
i= *_i32(a,uint32(l1)+16)
if i==0{goto e
}
ad=int32(*_u8(a,uint32(i)+4))
if ad&2==0{goto e
}
ae= *_i32(a,uint32(i)+20)
x=w+ae
*_i32(a,uint32(x)+8)=1
*_i64(a,uint32(x))=0
e:af= *_i32(a,uint32(l1)+12)
if 0<af{goto x
}
i:if d==0{b=c
goto b
}
am=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,1,l0,l1,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{b=c
goto b
}
goto h
p:if d==0{goto y
}
q=0
P=m.T0[d].(func(*base.Module,int32,int32,int32,int32)int32)(m,q,l0,l1,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
switch P{case 0:g=100
h=168
goto d
default:case 2:b=c
goto b
}
y:if l2!=0{goto z
}
S= *_i32(a,uint32(l1)+20)
s=Fn18827(m,S,9119649,113)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0))=s
if s!=0{goto f
}
k=0
goto g
r:N=Fn17103(m,l0,l1,l2)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto c
}
b=c
goto b
n:p= *_i32(a,uint32(l1)+8)
if p!=0{goto A
}
K=Fn17103(m,l0,l1,l2)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto c
}
b=c
goto b
q:if e==0{b=c
goto b
}
n= *_i32(a,uint32(e)+28)
if n!=0{goto B
}
o= *_i32(a,uint32(e)+4)
if o==0{b=c
goto b
}
G=m.T0[o].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto c
}
b=c
goto b
B:E=m.T0[n].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l3,l4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{b=c
goto b
}
goto c
a:return 0
A:I=Fn17102(m,l0,p,l3,l4)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{goto c
}
b=c
goto b
z:r= *_i32(a,uint32(l1)+20)
if r==0{goto f
}
R= *_i32(a,uint32(l0))
base.MemoryFill(m,R,int32(0),r)
goto f
C:ap= *_i32(a,uint32(l0))
Fn18829(m,ap,9119649,142)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l0))=0
goto c
D:ab=Fn17133(m,l0,0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab<0{goto C
}
goto w
t:W= *_i32(a,uint32(l1)+20)
u=Fn18827(m,W,9119649,135)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0))=u
if u!=0{goto D
}
k=0
goto g
u:Y= *_i32(a,uint32(l0))
base.MemoryFill(m,Y,int32(0),v)
goto v
E:Fn17095(m,l0,l1,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
x:ag= *_i32(a,uint32(l1)+8)
f=ag
y=0
F:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(f)+8)
aj=Fn17102(m,ah+ai,f,l3,l4)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto E
}
z=y+1
al= *_i32(a,uint32(l1)+12)
if z<al{f=f+20
y=z
goto F
}
goto i
goto i
}
func Fn17102(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,d,w,x,y,e,j,b,h,z,A,c,B,k,l,n int32
var C,o,p,q,D,r,E,F,s,t,u,G,f,H,I,J int32
var i,K,L,N,g int32
v=m.G0
d=v-16
m.G0=d
w= *_i32(a,uint32(l1)+16)
x=m.T0[w].(func(*base.Module)int32)(m)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
e= *_i32(a,uint32(l1))
j=e&4096
if j!=0{goto e
}
b=l0
f:if e&1!=0{goto g
}
if e&768!=0{goto h
}
if e&6!=0{goto i
}
L=Fn17100(m,b,x,j,l2,l3)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
g=L
c:m.G0=d+16
return g
b:return 0
e: *_i32(a,uint32(d)+12)=l0
b=d+12
goto f
a:g=1
goto c
d: *_i32(a,uint32(b))=0
goto a
g:h=l1
j:z=int32(*_u16(a,uint32(h)))
if z&774!=0{goto k
}
A= *_i32(a,uint32(h)+16)
c=m.T0[A].(func(*base.Module)int32)(m)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
k=int32(*_u8(a,uint32(c)))
if k!=0{goto l
}
o= *_i32(a,uint32(c)+8)
if o!=0{h=o
goto j
}
p= *_i32(a,uint32(c)+16)
if p!=0{goto m
}
r=1
E= *_i32(a,uint32(c)+4)
if E==r{goto n
}
s=0
o: *_i32(a,uint32(b))=s
g=r
goto c
p: *_i32(a,uint32(b))=0
goto a
q:t= *_i32(a,uint32(c)+16)
if t!=0{goto r
}
*_i32(a,uint32(b))=0
goto a
k: *_i32(a,uint32(b))=0
goto a
l:switch k-1{case 0,1,5:goto p
default:goto a
case 3:case 4:goto q
}
l= *_i32(a,uint32(c)+16)
if l==0{goto d
}
n= *_i32(a,uint32(l)+12)
if n==0{goto d
}
m.T0[n].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
goto a
m:q= *_i32(a,uint32(p)+16)
if q==0{*_i32(a,uint32(b))=0
goto a
}
m.T0[q].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
goto a
n:F= *_i32(a,uint32(c)+20)
s=F
goto o
r:u= *_i32(a,uint32(t)+16)
if u==0{*_i32(a,uint32(b))=0
goto a
}
m.T0[u].(func(*base.Module,int32,int32))(m,b,c)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
h: *_i32(a,uint32(b))=0
goto a
i:f=Fn19435(m)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if f!=0{goto s
}
t:if f==0{goto u
}
*_i32(a,uint32(b))=f
goto a
s: *_i32(a,uint32(f)+24)=10938
goto t
u:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
Fn17929(m,9119649,231,8436335)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
i=0
Fn17930(m,13,524303,i,i)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
g=i
goto c
}
func Fn19666(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,t,b,u,v,w,x,y,z,A,p,B,C,f,D,E int32
var F,G,g,H,I,J,K,h,L,N,O,P,Q,R,q,S int32
var T,U,V,W,X,Y,r,i,Z,aa,ab,s,ac,ad,ae,af int32
var ag,ah,ai,aj,j,k,ak,al,am,an,ao,ap,aq,ar,as,at int32
var e,l,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,n,aG int32
var aH,aI,aJ,aK,aL,aM,aN,o,aO,aP,aQ,aR,c int32
d=0
t=m.G0
b=t-416
m.G0=b
u= *_i32(a,uint32(l1))
v=Fn19064(m,b+256,80,u,1)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v<=0{c=d
goto a
}
*_i32(a,uint32(b)+244)=9844351
*_i32(a,uint32(b)+240)=l3
*_i32(a,uint32(b)+248)=b+256
x=Fn17237(m,l2,9740416,b+240)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if x<=0{c=d
goto a
}
*_i32(a,uint32(b)+228)=9844351
*_i32(a,uint32(b)+224)=l3
z=Fn17237(m,l2,9791350,b+224)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z<=0{c=d
goto a
}
p= *_i32(a,uint32(l1)+4)
B= *_i32(a,uint32(p))
C= *_i32(a,uint32(p)+8)
*_i32(a,uint32(b)+220)=C
*_i32(a,uint32(b)+216)=B
*_i32(a,uint32(b)+212)=9844351
f=l3+4
*_i32(a,uint32(b)+208)=f
D=Fn17237(m,l2,8604527,b+208)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D<=0{c=d
goto a
}
F=Fn17213(m,l2,9843593)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if F<=0{c=d
goto a
}
g= *_i32(a,uint32(l1)+8)
if g!=0{goto c
}
d:h= *_i32(a,uint32(l1)+12)
if h!=0{goto e
}
f: *_i32(a,uint32(b)+164)=9844351
*_i32(a,uint32(b)+160)=l3
Q=Fn17237(m,l2,9792528,b+160)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q<=0{c=d
goto a
}
q= *_i32(a,uint32(l1)+16)
S= *_i32(a,uint32(q))
T=Fn19064(m,b+336,80,S,1)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if T<=0{goto g
}
*_i32(a,uint32(b)+148)=9844351
*_i32(a,uint32(b)+144)=f
*_i32(a,uint32(b)+152)=b+336
V=Fn17237(m,l2,9740435,b+144)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V<=0{goto h
}
*_i32(a,uint32(b)+132)=9844351
*_i32(a,uint32(b)+128)=f
X=Fn17237(m,l2,9791362,b+128)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X<=0{goto i
}
r=l3+8
i= *_i32(a,uint32(q)+4)
Z= *_i32(a,uint32(i))
switch Z{case 0:goto j
case 1:goto k
default:c=d
}
a:m.G0=b+416
return c
b:return 0
c:H= *_i32(a,uint32(g))
I= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+204)=I
*_i32(a,uint32(b)+200)=H
*_i32(a,uint32(b)+196)=9844351
*_i32(a,uint32(b)+192)=l3
J=Fn17237(m,l2,9732425,b+192)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J<=0{c=d
goto a
}
goto d
e:L= *_i32(a,uint32(h))
N= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b)+188)=N
*_i32(a,uint32(b)+184)=L
*_i32(a,uint32(b)+180)=9844351
*_i32(a,uint32(b)+176)=l3
O=Fn17237(m,l2,9732380,b+176)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O<=0{c=d
goto a
}
goto f
g:c=d
goto a
h:c=d
goto a
i:c=d
goto a
k: *_i32(a,uint32(b)+116)=9844351
*_i32(a,uint32(b)+112)=r
ai=Fn17237(m,l2,9792285,b+112)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai<=0{goto l
}
j= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b)+100)=9844351
k=l3+12
*_i32(a,uint32(b)+96)=k
ak=Fn17237(m,l2,9792017,b+96)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if ak<=0{goto m
}
am= *_i32(a,uint32(j))
an=Fn19803(m,l2,am,k)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an<=0{goto n
}
ap=Fn17213(m,l2,9843598)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap<=0{goto o
}
ar= *_i32(a,uint32(j)+4)
if ar!=0{goto p
}
q:c=1
goto a
j: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=r
aa=Fn17237(m,l2,9612403,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa<=0{goto r
}
s= *_i32(a,uint32(i)+4)
ac= *_i32(a,uint32(s))
ad= *_i32(a,uint32(s)+8)
*_i32(a,uint32(b)+4)=ad
*_i32(a,uint32(b))=ac
ae=Fn17237(m,l2,8605243,b)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae<=0{c=d
goto a
}
ag=Fn17213(m,l2,9843598)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
c=base.B2i32(0<ag)
goto a
r:c=d
goto a
l:c=d
goto a
m:c=0
goto a
n:c=0
goto a
o:c=0
goto a
p: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=k
as=Fn17237(m,l2,9792427,b+80)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as<=0{goto s
}
e= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+68)=9844351
l=l3+16
*_i32(a,uint32(b)+64)=l
au=Fn17237(m,l2,9613388,b- -64)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if au<=0{goto t
}
aw= *_i32(a,uint32(e))
ax= *_i32(a,uint32(aw))
ay=Fn17011(m,l2,ax)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay<=0{goto u
}
aA=Fn17213(m,l2,9843598)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if aA<=0{goto v
}
aC= *_i32(a,uint32(e))
aD= *_i32(a,uint32(aC)+4)
if aD!=0{goto w
}
x: *_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=l
aM=Fn17237(m,l2,9613754,b+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if aM<=0{goto y
}
o= *_i32(a,uint32(e)+4)
if o==0{goto z
}
aO= *_i32(a,uint32(o)+8)
aP= *_i32(a,uint32(o))
aQ=Fn19804(m,l2,aO,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if aQ<=0{c=0
goto a
}
goto q
s:c=0
goto a
t:c=0
goto a
u:c=0
goto a
v:c=0
goto a
w: *_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=l
aE=Fn17237(m,l2,9612884,b+48)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
if aE<=0{goto A
}
n=0
aG= *_i32(a,uint32(e))
aH= *_i32(a,uint32(aG)+4)
aI=Fn19962(m,l2,n,aH,l3+20)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
if aI<=0{c=n
goto a
}
aK=Fn17213(m,l2,9843598)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if aK<=0{c=n
goto a
}
goto x
A:c=0
goto a
y:c=0
goto a
z:c=0
goto a
}
func Fn19892(m*base.Module,l0 int32)int32{a:=m.M
var u,ad,b,O,ae,af,ag,g,ah,j,ai,aj,A,P,ak,al int32
var am,Q,B,an,ao,ap,h,aq,R,ar,i,as,C,o,at,p int32
var v,au,av,aw,w,k,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,D,aK,aL,S,aM,aN,q,aO,aP,c,aQ,aR,r int32
var aS,T,aT,U,s,x,aU,aV,aW,d,aX,aY,aZ,a0,a1,a2 int32
var a3,a4,y,a5,E,a6,F,z,a7,a8,a9,l,V,G,ba,bb int32
var n,bc,bd,be,bf,bg,bh,bi,bj,bk,W,bl,bm,bn,bo,X int32
var Y,bp,Z,e,bq,t,br,bs,bt,f,bu,bv,bw,H,bx,by int32
var I,J,bz,aa,ab,bA,bB,K,bC,ac,bD,L,bE,bF,bG,N int32
u=0
ad=m.G0
b=ad-16
m.G0=b
O= *_i32(a,uint32(l0)+156)
if O!=0{N=O
goto i
}
ae= *_i32(a,uint32(l0)+204)
af= *_i32(a,uint32(ae))
if base.B2i32(af==1)==0{goto o
}
ag= *_i32(a,uint32(l0)+156)
if ag!=0{goto d
}
g=Fn18826(m,20,9131921,94)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if g==0{goto d
}
*_i32(a,uint32(g)+16)= -1
*_i64(a,uint32(g)+8)= -1
*_i64(a,uint32(g))=0
*_i32(a,uint32(l0)+156)=g
j=Fn19842(m,l0,401,b+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if j==0{goto p
}
A= *_i32(a,uint32(j))
if A==0{goto q
}
ak= *_i32(a,uint32(A)+4)
if ak==258{goto r
}
al=Fn17001(m,A)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(g)+12)=al
Q= *_i32(a,uint32(j)+4)
if Q==0{goto j
}
B=Q
s:an= *_i32(a,uint32(B)+4)
if an==258{goto t
}
ao=Fn17001(m,B)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(g)+16)=ao
j:h=Fn19842(m,l0,89,b+12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
R= *_i32(a,uint32(b)+12)
if h==0{goto u
}
i= *_i32(a,uint32(l0)+156)
if h==0{goto v
}
as= *_i32(a,uint32(h))
C=as
w:if C<=0{goto x
}
o=Fn19438(m,12238)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if o!=0{goto y
}
z:if o!=0{goto A
}
B: *_i32(a,uint32(i)+4)=o
if o==0{goto C
}
p=u
D:v=0
if h==v{w=v
goto e
}
if p<0{w=v
goto e
}
au= *_i32(a,uint32(h))
if au<=p{w=v
goto e
}
av= *_i32(a,uint32(h)+4)
aw= *_i32(a,uint32(av+p<<2))
w=aw
e:k=Fn19890(m,w,0,R)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if k==0{goto E
}
ay= *_i32(a,uint32(k)+4)
az=Fn19065(m,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==746{goto F
}
aC= *_i32(a,uint32(i)+4)
aD=Fn19446(m,aC,k)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if 0<=aD{goto k
}
aF= *_i32(a,uint32(i)+4)
aG=Fn19448(m,aF,k)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto l
}
Fn17928(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn17929(m,9131921,61,8895343)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
D=0
Fn17930(m,34,524303,D,D)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
I=k
J=D
m:Fn19889(m,I)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
ac=J
G:Fn19451(m,h,11976)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
L= *_i32(a,uint32(i)+4)
if L!=0{goto H
}
I:Fn19451(m,L,12237)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
*_i32(a,uint32(i)+4)=0
*_i32(a,uint32(b)+12)=ac
Fn19705(m,j)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
d:bG= *_i32(a,uint32(l0)+156)
N=bG
i:m.G0=b+16
return N
o:N=0
goto i
a:return 0
n:Fn17928(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn17929(m,9131921,aa,8895343)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
K=0
Fn17930(m,34,ab,K,K)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
ac=K
goto G
f:Fn19705(m,j)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn17052(m,H)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto d
J:bv=Fn17001(m,t)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
*_i32(a,uint32(g)+8)=bv
H=t
goto f
b:bu= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(l0)+132)=bu|2048
H=f
goto f
p:aj= *_i32(a,uint32(b)+12)
if aj== -1{goto j
}
f=u
goto b
q:P= *_i32(a,uint32(j)+4)
if P!=0{B=P
goto s
}
f=0
goto b
r:f=0
goto b
t:f=0
goto b
u:if R!= -1{goto K
}
Fn19705(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto d
K:f=0
goto b
v:C= -1
goto w
x:I=0
J=u
goto m
y: *_i32(a,uint32(o)+20)=12239
goto z
A: *_i32(a,uint32(o)+24)=12236
goto B
C:aa=38
ab=524303
goto n
L:aM= *_i32(a,uint32(i)+4)
Fn19455(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
q=0
Fn19889(m,q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn19451(m,h,11976)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(b)+12)=1
c=Fn19842(m,l0,747,b+12)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if c==0{goto M
}
r= *_i32(a,uint32(l0)+156)
if c==0{goto N
}
aS= *_i32(a,uint32(c))
T=aS
O:if T==0{goto P
}
if c==0{goto Q
}
aT= *_i32(a,uint32(c))
U=aT
R:if U<=0{e=1
goto c
}
s=u
S:x=0
if c==x{d=x
goto g
}
if s<0{d=x
goto g
}
aU= *_i32(a,uint32(c))
if aU<=s{d=x
goto g
}
aV= *_i32(a,uint32(c)+4)
aW= *_i32(a,uint32(aV+s<<2))
d=aW
g:aX= *_i32(a,uint32(d)+4)
aY=Fn19065(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==746{goto T
}
a0= *_i32(a,uint32(d))
a1=Fn19065(m,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==746{goto U
}
a3= *_i32(a,uint32(d))
a4=m.G0
y=a4-16
m.G0=y
*_i32(a,uint32(y)+4)=a3
a5= *_i32(a,uint32(r)+4)
E=Fn19446(m,a5,y)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
F= *_i32(a,uint32(r)+4)
z=0
if F==z{l=z
goto h
}
if E<0{l=z
goto h
}
a7= *_i32(a,uint32(F))
if a7<=E{l=z
goto h
}
a8= *_i32(a,uint32(F)+4)
a9= *_i32(a,uint32(a8+E<<2))
l=a9
h:m.G0=y+16
if l==0{goto V
}
bk= *_i32(a,uint32(l))
*_i32(a,uint32(l))=bk|1
W=l
W:bl= *_i32(a,uint32(W)+12)
bm= *_i32(a,uint32(d)+4)
bn=Fn19448(m,bl,bm)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto X
}
*_i32(a,uint32(d)+4)=0
Y:X=1
Y=s+X
if c==0{goto Z
}
bp= *_i32(a,uint32(c))
Z=bp
aa:if Y<Z{s=Y
goto S
}
e=X
c:Fn19451(m,c,12148)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(b)+12)=e
if e<=0{f=q
goto b
}
ab:t=Fn19842(m,l0,748,b+12)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if t==0{goto ac
}
bt= *_i32(a,uint32(t)+4)
if bt!=258{goto J
}
f=t
goto b
E:aa=45
ab=524299
goto n
l:S=p+1
if C!=S{p=S
goto D
}
goto L
k:aL= *_i32(a,uint32(l0)+132)
*_i32(a,uint32(l0)+132)=aL|2048
I=k
J= -1
goto m
F:aB= *_i32(a,uint32(i))
if aB!=0{goto k
}
*_i32(a,uint32(i))=k
goto l
M:aR= *_i32(a,uint32(b)+12)
if aR== -1{goto ab
}
f=q
goto b
N:T= -1
goto O
P:e= -1
goto c
Q:U= -1
goto R
T:e= -1
goto c
U:e= -1
goto c
V:V= *_i32(a,uint32(r))
if V==0{goto Y
}
G=0
ba= *_i32(a,uint32(d))
bb= *_i32(a,uint32(V))
n=Fn19890(m,G,ba,bb&16)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if n==0{e=G
goto c
}
bd= *_i32(a,uint32(r))
be= *_i32(a,uint32(bd)+8)
*_i32(a,uint32(n)+8)=be
bf= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bf|6
bg= *_i32(a,uint32(r)+4)
bh=Fn19448(m,bg,n)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{W=n
goto W
}
Fn19889(m,n)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
e=G
goto c
X:e=0
goto c
Z:Z= -1
goto aa
ac:bs= *_i32(a,uint32(b)+12)
if bs!= -1{f=q
goto b
}
H=q
goto f
H: *_i32(a,uint32(L)+24)=12236
goto I
}
func Fn20157(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var T,G,s,t,h,U,H,V,I,W,J,X,Q,R,g,o int32
var p,q,r,K,Y,u,v,Z,w,c,aa,x,ab,y,ac,i int32
var ad,ae,af,ag,ah,j,ai,aj,ak,al,am,k,an,ao,ap,aq int32
var ar,l,as,z,A,at,B,d,au,C,av,D,aw,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,S,aH,aI,aJ,aK,aL,E,aM,e int32
var aN,f,aO,n,aP,b,aQ,L,F,aR,aS,aT,aU,aV,N,aW int32
var aX,aY,aZ,a0,O,a1,a2,a3,a4,a5,P int32
T= *_i32(a,uint32(l2)+12)
G= *_i32(a,uint32(l0)+12)
s=16
t= -16711936
h=8
U= *_i32(a,uint32(l2)+8)
H= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l2)+4)
I= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(l2))
J= *_i32(a,uint32(l0))
X= *_i32(a,uint32(l2)+240)
Q=1
R=X>>(uint(Q)%32)
g=l2
o=T^(int32(uint32((G^base.I32_rotr(G,s))&t)>>(uint(h)%32))^base.I32_rotr(G,h))
p=W^(int32(uint32((J^base.I32_rotr(J,s))&t)>>(uint(h)%32))^base.I32_rotr(J,h))
q=U^(int32(uint32((H^base.I32_rotr(H,s))&t)>>(uint(h)%32))^base.I32_rotr(H,h))
r=V^(int32(uint32((I^base.I32_rotr(I,s))&t)>>(uint(h)%32))^base.I32_rotr(I,h))
K=R-Q
for{Y= *_i32(a,uint32(g+28))
u=255
v=2
Z= *_i32(a,uint32(p&u<<(uint(v)%32))+uint32(_consts[61]))
w=6
c=1020
aa= *_i32(a,uint32(int32(uint32(r)>>(uint(w)%32))&c)+uint32(_consts[62]))
x=14
ab= *_i32(a,uint32(int32(uint32(q)>>(uint(x)%32))&c)+uint32(_consts[63]))
y=22
ac= *_i32(a,uint32(int32(uint32(o)>>(uint(y)%32))&c)+uint32(_consts[64]))
i=Y^(Z^(aa^(ab^ac)))
ad= *_i32(a,uint32(g+24))
ae= *_i32(a,uint32(o&u<<(uint(v)%32))+uint32(_consts[61]))
af= *_i32(a,uint32(int32(uint32(p)>>(uint(w)%32))&c)+uint32(_consts[62]))
ag= *_i32(a,uint32(int32(uint32(r)>>(uint(x)%32))&c)+uint32(_consts[63]))
ah= *_i32(a,uint32(int32(uint32(q)>>(uint(y)%32))&c)+uint32(_consts[64]))
j=ad^(ae^(af^(ag^ah)))
ai= *_i32(a,uint32(g+20))
aj= *_i32(a,uint32(q&u<<(uint(v)%32))+uint32(_consts[61]))
ak= *_i32(a,uint32(int32(uint32(o)>>(uint(w)%32))&c)+uint32(_consts[62]))
al= *_i32(a,uint32(int32(uint32(p)>>(uint(x)%32))&c)+uint32(_consts[63]))
am= *_i32(a,uint32(int32(uint32(r)>>(uint(y)%32))&c)+uint32(_consts[64]))
k=ai^(aj^(ak^(al^am)))
an= *_i32(a,uint32(g+16))
ao= *_i32(a,uint32(r&u<<(uint(v)%32))+uint32(_consts[61]))
ap= *_i32(a,uint32(int32(uint32(q)>>(uint(w)%32))&c)+uint32(_consts[62]))
aq= *_i32(a,uint32(int32(uint32(o)>>(uint(x)%32))&c)+uint32(_consts[63]))
ar= *_i32(a,uint32(int32(uint32(p)>>(uint(y)%32))&c)+uint32(_consts[64]))
l=an^(ao^(ap^(aq^ar)))
if K!=0{as= *_i32(a,uint32(g+44))
z=255
A=2
at= *_i32(a,uint32(l&z<<(uint(A)%32))+uint32(_consts[61]))
B=6
d=1020
au= *_i32(a,uint32(int32(uint32(k)>>(uint(B)%32))&d)+uint32(_consts[62]))
C=14
av= *_i32(a,uint32(int32(uint32(j)>>(uint(C)%32))&d)+uint32(_consts[63]))
D=22
aw= *_i32(a,uint32(int32(uint32(i)>>(uint(D)%32))&d)+uint32(_consts[64]))
ax= *_i32(a,uint32(g+40))
ay= *_i32(a,uint32(i&z<<(uint(A)%32))+uint32(_consts[61]))
az= *_i32(a,uint32(int32(uint32(l)>>(uint(B)%32))&d)+uint32(_consts[62]))
aA= *_i32(a,uint32(int32(uint32(k)>>(uint(C)%32))&d)+uint32(_consts[63]))
aB= *_i32(a,uint32(int32(uint32(j)>>(uint(D)%32))&d)+uint32(_consts[64]))
aC= *_i32(a,uint32(g+36))
aD= *_i32(a,uint32(j&z<<(uint(A)%32))+uint32(_consts[61]))
aE= *_i32(a,uint32(int32(uint32(i)>>(uint(B)%32))&d)+uint32(_consts[62]))
aF= *_i32(a,uint32(int32(uint32(l)>>(uint(C)%32))&d)+uint32(_consts[63]))
aG= *_i32(a,uint32(int32(uint32(k)>>(uint(D)%32))&d)+uint32(_consts[64]))
S=g+32
aH= *_i32(a,uint32(S))
aI= *_i32(a,uint32(k&z<<(uint(A)%32))+uint32(_consts[61]))
aJ= *_i32(a,uint32(int32(uint32(j)>>(uint(B)%32))&d)+uint32(_consts[62]))
aK= *_i32(a,uint32(int32(uint32(i)>>(uint(C)%32))&d)+uint32(_consts[63]))
aL= *_i32(a,uint32(int32(uint32(l)>>(uint(D)%32))&d)+uint32(_consts[64]))
g=S
o=as^(at^(au^(av^aw)))
p=aH^(aI^(aJ^(aK^aL)))
q=ax^(ay^(az^(aA^aB)))
r=aC^(aD^(aE^(aF^aG)))
K=K-1
continue
}
break
break
}
E=l2+R<<5
aM= *_i32(a,uint32(E))
e=255
aN=int32(*_u8(a,uint32(k&e)+uint32(_consts[65])))
f=16
aO=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(f)%32))&e)+uint32(_consts[65])))
n=24
aP=int32(*_u8(a,uint32(int32(uint32(l)>>(uint(n)%32)))+uint32(_consts[65])))
b=8
aQ=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(b)%32))&e)+uint32(_consts[65])))
L=aM^(aN|(aO<<(uint(f)%32)|aP<<(uint(n)%32)|aQ<<(uint(b)%32)))
F= -16711936
*_i32(a,uint32(l1))=int32(uint32((L^base.I32_rotr(L,f))&F)>>(uint(b)%32))^base.I32_rotr(L,b)
aR= *_i32(a,uint32(E+4))
aS=int32(*_u8(a,uint32(j&e)+uint32(_consts[65])))
aT=int32(*_u8(a,uint32(int32(uint32(l)>>(uint(f)%32))&e)+uint32(_consts[65])))
aU=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(n)%32)))+uint32(_consts[65])))
aV=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(b)%32))&e)+uint32(_consts[65])))
N=aR^(aS|(aT<<(uint(f)%32)|aU<<(uint(n)%32)|aV<<(uint(b)%32)))
*_i32(a,uint32(l1)+4)=int32(uint32((N^base.I32_rotr(N,f))&F)>>(uint(b)%32))^base.I32_rotr(N,b)
aW= *_i32(a,uint32(E+b))
aX=int32(*_u8(a,uint32(i&e)+uint32(_consts[65])))
aY=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(f)%32))&e)+uint32(_consts[65])))
aZ=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(n)%32)))+uint32(_consts[65])))
a0=int32(*_u8(a,uint32(int32(uint32(l)>>(uint(b)%32))&e)+uint32(_consts[65])))
O=aW^(aX|(aY<<(uint(f)%32)|aZ<<(uint(n)%32)|a0<<(uint(b)%32)))
*_i32(a,uint32(l1)+8)=int32(uint32((O^base.I32_rotr(O,f))&F)>>(uint(b)%32))^base.I32_rotr(O,b)
a1= *_i32(a,uint32(E+12))
a2=int32(*_u8(a,uint32(l&e)+uint32(_consts[65])))
a3=int32(*_u8(a,uint32(int32(uint32(j)>>(uint(f)%32))&e)+uint32(_consts[65])))
a4=int32(*_u8(a,uint32(int32(uint32(i)>>(uint(n)%32)))+uint32(_consts[65])))
a5=int32(*_u8(a,uint32(int32(uint32(k)>>(uint(b)%32))&e)+uint32(_consts[65])))
P=a1^(a2|(a3<<(uint(f)%32)|a4<<(uint(n)%32)|a5<<(uint(b)%32)))
*_i32(a,uint32(l1)+12)=int32(uint32((P^base.I32_rotr(P,f))&F)>>(uint(b)%32))^base.I32_rotr(P,b)
return
}
func Fn21064(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var Z,aa,ab,b,f,ac,r,ad,ae,af,ag,ah,C,ai,aj,ak int32
var al,am,an,c,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,g,aG,aH,e,aI,aJ,h,s,D,aK int32
var E,t,aL,F,n,u,aM,v,aN,G,H,aO,I,o,w,aP int32
var x,aQ,J,K,aR,L,aS,aT,N,aU,O,aV,aW,P,Q,p int32
var y,aX,z,aY,R,S,aZ,T,a0,a1,a2,U,a3,V,a4,a5 int32
var d,i,j,W,a6,X,a7,k,a8,a9,ba,q,bb,A,bc,bd int32
var be,l,bf,bg,bh,bi,bj,bk,B int32
var bl,bm,bn,bo,bp,bq,Y,br,bs int64
_=ag
Z=m.G0
aa=m.G4
if Z-aa<65536{goto k
}
ab=m.G0
b=ab-160
m.G0=b
f=0
*_i32(a,uint32(b)+156)=f
*_i32(a,uint32(b)+152)=f
*_i32(a,uint32(b)+148)=f
*_i32(a,uint32(b)+144)=f
*_i32(a,uint32(b)+140)=f
ac= *_i32(a,uint32(l0))
r=Fn20062(m,ac,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if r==0{goto l
}
ae=Fn19123(m,r,b+156,b+152,b+148,b+144)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn17198(m,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ae<=0{B=1
goto e
}
C= *_i32(a,uint32(b)+152)
ai=Fn37997(m,C)
a=m.M
if uint32(ai)<11{goto f
}
*_i32(a,uint32(b)+16)=l6
*_i32(a,uint32(b)+12)=l5
aj=Fn19118(m,C,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto m
}
n:l=0
c:bf= *_i32(a,uint32(b)+156)
Fn18829(m,bf,9124374,262)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *_i32(a,uint32(b)+152)
Fn18829(m,bh,9124374,263)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
bj= *_i32(a,uint32(b)+148)
Fn18829(m,bj,9124374,264)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
B=l
e:m.G0=b+160
return B
k:base.Wasm_trap_unreachable()
for{}
a:return 0
l:B=1
goto e
f:c= *_i32(a,uint32(b)+156)
ao=Fn37990(m,c,9171546)
a=m.M
if ao==0{goto o
}
ap=Fn37990(m,c,9171829)
a=m.M
if ap==0{goto p
}
aq=Fn37990(m,c,9172482)
a=m.M
if aq!=0{goto q
}
P=24454896
Q=8705029
r:if l2&2!=0{goto g
}
p=l0+4
y=8705029
s:aX=int32(*_i8(a,uint32(p)))
z=Fn18778(m,aX)
a=m.M
aY=int32(*_i8(a,uint32(y)))
R=Fn18778(m,aY)
a=m.M
if z!=R{T=R
goto t
}
S=1
aZ=int32(*_u8(a,uint32(p)))
if aZ!=0{p=p+S
y=y+S
goto s
}
T=z
t:if z-T==0{goto g
}
a0= *_i32(a,uint32(P)+4)
*_i32(a,uint32(b)+140)=a0
d=b+32
i=Q
h:j=b+12
W=0
if i==W{X=W
goto u
}
a6=Fn37997(m,i)
a=m.M
X=a6
u: *_i32(a,uint32(j)+16)= -1
*_i32(a,uint32(j)+12)=X
*_i32(a,uint32(j)+8)=i
*_i32(a,uint32(j)+4)=4
*_i32(a,uint32(j))=8908572
a7= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+16)=a7
bl= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+8)=bl
bm= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d))=bm
k=b+12
a8= *_i32(a,uint32(b)+148)
a9= *_i32(a,uint32(b)+144)
*_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=a9
*_i32(a,uint32(k)+8)=a8
*_i32(a,uint32(k)+4)=5
*_i32(a,uint32(k))=9147760
ba= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+36)=ba
bn= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+28)=bn
bo= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d)+20)=bo
q=b+12
*_i64(a,uint32(q)+12)= -4294967292
*_i32(a,uint32(q)+8)=b+140
*_i32(a,uint32(q)+4)=1
*_i32(a,uint32(q))=8922776
bb= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+56)=bb
bp= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+48)=bp
bq= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d)+40)=bq
A=b+12
*_i32(a,uint32(A)+16)=0
Y=0
*_i64(a,uint32(A)+8)=Y
*_i64(a,uint32(A))=Y
bc= *_i32(a,uint32(b)+28)
*_i32(a,uint32(d)+76)=bc
br= *_i64(a,uint32(b)+20)
*_i64(a,uint32(d)+68)=br
bs= *_i64(a,uint32(b)+12)
*_i64(a,uint32(d)+60)=bs
bd=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,b+32,l4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
l=bd
goto c
m:al= *_i32(a,uint32(b)+148)
am=Fn19119(m,b+32,al,b+144,13321,b+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto f
}
goto n
i:if l2&1!=0{goto j
}
aL= *_i32(a,uint32(t)+12)
F=l0+4
n=F
u=8703498
v:aM=int32(*_i8(a,uint32(n)))
v=Fn18778(m,aM)
a=m.M
aN=int32(*_i8(a,uint32(u)))
G=Fn18778(m,aN)
a=m.M
if v!=G{I=G
goto w
}
H=1
aO=int32(*_u8(a,uint32(n)))
if aO!=0{n=n+H
u=u+H
goto v
}
I=v
w:if v-I==0{goto j
}
o=F
w=8704223
x:aP=int32(*_i8(a,uint32(o)))
x=Fn18778(m,aP)
a=m.M
aQ=int32(*_i8(a,uint32(w)))
J=Fn18778(m,aQ)
a=m.M
if x!=J{L=J
goto y
}
K=1
aR=int32(*_u8(a,uint32(o)))
if aR!=0{o=o+K
w=w+K
goto x
}
L=x
y:if x-L!=0{P=t
Q=aL
goto r
}
j:aS= *_i32(a,uint32(b)+148)
aT= *_i32(a,uint32(b)+144)
N= *_i32(a,uint32(l0))
if N==0{goto z
}
aU= *_i32(a,uint32(N)+4)
O=aU
A:aV=Fn21038(m,aS,aT,l3,l4,l5,l6,O,l0+36)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
l=aV
goto c
o:t=24454864
goto i
p:t=24454880
goto i
b:aI= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b)+140)=aI
aJ= *_i32(a,uint32(e)+12)
h=b+32
s= *_i32(a,uint32(e)+8)
D=0
if s==D{E=D
goto B
}
aK=Fn37997(m,s)
a=m.M
E=aK
B: *_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=E
*_i32(a,uint32(h)+8)=s
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8916780
d=b+52
i=aJ
goto h
d:aG= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+140)=aG
aH= *_i32(a,uint32(g)+12)
d=b+32
i=aH
goto h
q:ar=Fn37990(m,c,9209536)
a=m.M
if ar==0{goto C
}
as=Fn37990(m,c,9209530)
a=m.M
if as==0{goto D
}
at=Fn37990(m,c,9171599)
a=m.M
if at==0{goto E
}
au=Fn37990(m,c,9172263)
a=m.M
if au==0{goto F
}
av=Fn37990(m,c,9209564)
a=m.M
if av==0{goto G
}
aw=Fn37990(m,c,9171568)
a=m.M
if aw==0{goto H
}
ax=Fn37990(m,c,9209550)
a=m.M
if ax==0{goto I
}
ay=Fn37990(m,c,9171802)
a=m.M
if ay==0{goto J
}
az=Fn37990(m,c,9209579)
a=m.M
if az==0{goto K
}
aA=Fn37990(m,c,9171583)
a=m.M
if aA==0{goto L
}
aB=Fn37990(m,c,9172248)
a=m.M
if aB==0{goto M
}
aC=Fn37990(m,c,9292999)
a=m.M
if aC==0{goto N
}
aD=Fn37990(m,c,9292974)
a=m.M
if aD==0{goto O
}
aE=Fn37990(m,c,9292994)
a=m.M
if aE==0{goto P
}
aF=Fn37990(m,c,9257269)
a=m.M
if aF!=0{l=1
goto c
}
g=24455136
goto d
C:e=24454912
goto b
D:e=24454928
goto b
E:e=24454944
goto b
F:e=24454960
goto b
G:e=24454976
goto b
H:e=24454992
goto b
I:e=24455008
goto b
J:e=24455024
goto b
K:e=24455040
goto b
L:e=24455056
goto b
M:e=24455072
goto b
N:g=24455088
goto d
O:g=24455104
goto d
P:g=24455120
goto d
z:O=0
goto A
g:a1= *_i32(a,uint32(b)+148)
a2= *_i32(a,uint32(b)+144)
U= *_i32(a,uint32(l0))
if U==0{goto Q
}
a3= *_i32(a,uint32(U)+4)
V=a3
R:a4=Fn21076(m,a1,a2,l3,l4,V,l0+36)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
l=a4
goto c
Q:V=0
goto R
}
func Fn21430(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,a9,c,k,aq,ba,bb,ar,bc,b,bd,d,be,e,bf,bg int32
var bh,as,bi,G,H,I,x,at,au,av,bj,bk,bl,bm,bn,aw int32
var q,J,K,L,bo,ax,bp,N,y,ay,az,aA,O,aB,aC,P int32
var Q,aD,aE,R,S,aF,T,U,aG,V,W,aH,aI,aJ,aK,aL int32
var aM,aN,aO,bq,X,aP,aQ,Y,aR,Z,aa,aS,ab,ac,aT,ad int32
var ae,aU,aV,z,br,bs,bt,bu,j,bv,bw,bx,by,bz,bA,bB int32
var bC,bD,A,bE,bF,bG,af,bH,bI,ag,bJ,bK,bL,ah,bM,bN int32
var B,bO,bP,bQ,ai,bR,bS,aj,bT,bU,bV,ak,bW,bX,C,bY int32
var bZ,b0,al,b1,b2,n,b3,aW,r,b4,b5,s,b6,b7,b8,D int32
var b9,ca,cb,cc,t,cd,ce,cf,E,cg,ch,ci,cj,u,am,ck int32
var cl,cm,F,cn,co,cp,aX,cq,cr,aY,cs,ct,cu,cv,aZ,cw int32
var cx,cy,v,cz,an,cA,w,cB,ao,cC,ap,cD,cE,o,cF,a0 int32
var a1,cG,cH,a2,p,cI,a3,a4,a5,a6,cJ,cK,a7,cL,cM,a8 int32
var cN,cO,f,g,h,i,cP,cQ,cR int32
var cS,cT,cU,cV,cW,cX,cY,cZ int64
l=0
a9=m.G0
c=a9-160
m.G0=c
*_i32(a,uint32(c)+156)=l
*_i32(a,uint32(c)+152)=l
*_i32(a,uint32(c)+148)=l
k=l1+48
if l1!=0{goto s
}
aq=0
t:if aq==0{goto u
}
b=Fn19435(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if b!=0{goto v
}
w:d=Fn19435(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if d!=0{goto x
}
y:e=Fn19435(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if e!=0{goto z
}
A:if b==0{goto i
}
if d==0{goto i
}
if e!=0{goto B
}
i:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9120825,484,8450559)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
as=0
Fn17930(m,57,524303,as,as)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
f=l
g=b
h=d
i=e
b:Fn19439(m,g)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
Fn19439(m,h)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
Fn19439(m,i)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
m.G0=c+160
return f
s:aq=l0
goto t
u:Fn17928(m)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
Fn17929(m,9120825,475,8450559)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ar=0
Fn17930(m,57,786690,ar,ar)
a=m.M
bc=m.ExcPending
if bc==0{f=l
g=l
h=l
i=l
goto b
}
a:return 0
v: *_i32(a,uint32(b)+24)=14234
goto w
x: *_i32(a,uint32(d)+24)=14234
goto y
z: *_i32(a,uint32(e)+24)=14234
goto A
B:G=l2&1
if G!=0{goto C
}
if l2&2==0{goto D
}
H=9360981
I=9360813
x=8419140
j:at=c+152
au=c+148
av=c+156
if at!=0{goto E
}
F:if au!=0{goto G
}
H:if av!=0{goto I
}
J:Fn19384(m,l1,b,d,e)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if b==0{goto K
}
bn= *_i32(a,uint32(b))
aw=bn
L:q= *_i32(a,uint32(c)+152)
J=0
K= *_i32(a,uint32(q)+4)
L=K-1
bo=int32(*_u8(a,uint32(q)+16))
if bo&4!=0{goto M
}
if K==0{goto N
}
bq= *_i32(a,uint32(q))
X= *_i32(a,uint32(bq+L<<2))
aP=0
aQ=16
Y=int32(uint32(X)>>(uint(aQ)%32))
if Y!=0{goto O
}
aR=aP
P:if Y!=0{goto Q
}
Z=X
R:aa=int32(uint32(Z)>>8)
if aa!=0{goto S
}
aS=0
T:if aa!=0{goto U
}
ab=Z
V:ac=int32(uint32(ab)>>4)
if ac!=0{goto W
}
aT=0
X:if ac!=0{goto Y
}
ad=ab
Z:ae=int32(uint32(ad)>>2)
if ae!=0{goto aa
}
aU=0
ab:if ae!=0{goto ac
}
aV=ad
ad:z=L<<5|base.B2i32(X!=aP)|aR|aS|aT|aU+base.B2i32(1<uint32(aV))
k:if G!=0{goto ae
}
*_i32(a,uint32(c)+116)=z
*_i32(a,uint32(c)+112)=x
bt=Fn17237(m,l0,9823661,c+112)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if 0<bt{goto l
}
f=0
g=b
h=d
i=e
goto b
C:H=9360972
I=9360807
x=8419125
goto j
D:H=l
I=l
x=8417644
goto j
E:bj= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(at))=bj
goto F
G:bk= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(au))=bk
goto H
I:bl= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(av))=bl
goto J
K:aw= -1
goto L
M:ax= *_i32(a,uint32(q)+8)
if 0<ax{goto af
}
aN=J
ag:if K!=0{goto ah
}
aO=0
ai:z=aO
goto k
af:bp= *_i32(a,uint32(q))
N=bp
y=L
ay=J
az=ax
aA=J
aj:if y!=0{goto ak
}
O= -1
al:aB=0
aC=16
P= *_i32(a,uint32(N))
Q=int32(uint32(P)>>(uint(aC)%32))
if Q!=0{goto am
}
aD=aB
an:aE=0
if Q!=0{goto ao
}
R=P
ap:S=int32(uint32(R)>>8)
if S!=0{goto aq
}
aF=aE
ar:if S!=0{goto as
}
T=R
at:U=int32(uint32(T)>>4)
if U!=0{goto au
}
aG=0
av:if U!=0{goto aw
}
V=T
ax:W=int32(uint32(V)>>2)
if W!=0{goto ay
}
aH=0
az:if W!=0{goto aA
}
aI=V
aB:if y!=0{goto aC
}
aJ=aD|base.B2i32(P!=aE)|aF|aG|aH+base.B2i32(1<uint32(aI))
aD:aK=(O^-1)&32+ay+aJ
aL=1
aM=az-aL
if aM!=0{N=N+4
y=y-aL
ay=aK
az=aM
aA=O
goto aj
}
aN=aK
goto ag
ak:O=aA
goto al
am:aD=aC
goto an
ao:R=Q
goto ap
aq:aF=8
goto ar
as:T=S
goto at
au:aG=4
goto av
aw:V=U
goto ax
ay:aH=2
goto az
aA:aI=W
goto aB
aC:aJ=aB
goto aD
ah:aO=aN
goto ai
N:z=0
goto k
O:aR=aQ
goto P
Q:Z=Y
goto R
S:aS=8
goto T
U:ab=aa
goto V
W:aT=4
goto X
Y:ad=ac
goto Z
aa:aU=2
goto ab
ac:aV=ae
goto ad
l:j=0
bv= *_i32(a,uint32(c)+152)
bw=Fn18103(m,l0,H,bv)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if bw==0{f=j
g=b
h=d
i=e
goto b
}
by= *_i32(a,uint32(c)+148)
bz=Fn18103(m,l0,I,by)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz==0{f=j
g=b
h=d
i=e
goto b
}
if G==0{goto m
}
bB= *_i32(a,uint32(c)+156)
bC=Fn18103(m,l0,9360790,bB)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{f=j
g=b
h=d
i=e
goto b
}
A=0
if b==A{af=A
goto n
}
bE= *_i32(a,uint32(b))
if bE<=A{af=A
goto n
}
bF= *_i32(a,uint32(b)+4)
bG= *_i32(a,uint32(bF+0))
af=bG
n:bH=Fn18103(m,l0,9362405,af)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
if bH==0{f=j
g=b
h=d
i=e
goto b
}
ag=0
if b==ag{ah=ag
goto o
}
bJ= *_i32(a,uint32(b))
if bJ<=1{ah=ag
goto o
}
bK= *_i32(a,uint32(b)+4)
bL= *_i32(a,uint32(bK+4))
ah=bL
o:bM=Fn18103(m,l0,9362367,ah)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==0{f=j
g=b
h=d
i=e
goto b
}
B=0
if d==B{ai=B
goto p
}
bO= *_i32(a,uint32(d))
if bO<=B{ai=B
goto p
}
bP= *_i32(a,uint32(d)+4)
bQ= *_i32(a,uint32(bP+0))
ai=bQ
p:bR=Fn18103(m,l0,9362394,ai)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{f=j
g=b
h=d
i=e
goto b
}
aj=0
if d==aj{ak=aj
goto q
}
bT= *_i32(a,uint32(d))
if bT<=1{ak=aj
goto q
}
bU= *_i32(a,uint32(d)+4)
bV= *_i32(a,uint32(bU+4))
ak=bV
q:bW=Fn18103(m,l0,9362356,ak)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{f=j
g=b
h=d
i=e
goto b
}
C=0
if e==C{al=C
goto r
}
bY= *_i32(a,uint32(e))
if bY<=C{al=C
goto r
}
bZ= *_i32(a,uint32(e)+4)
b0= *_i32(a,uint32(bZ+0))
al=b0
r:b1=Fn18103(m,l0,9360848,al)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{f=j
g=b
h=d
i=e
goto b
}
n=2
aE:if b==0{goto aF
}
b3= *_i32(a,uint32(b))
aW=b3
aG:if aW<=n{goto m
}
r=n+1
*_i32(a,uint32(c)+96)=r
b4=Fn17237(m,l0,9362055,c+96)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if b4<=0{f=j
g=b
h=d
i=e
goto b
}
s=0
if b==s{D=s
goto f
}
if n<0{D=s
goto f
}
b6= *_i32(a,uint32(b))
if b6<=n{D=s
goto f
}
b7= *_i32(a,uint32(b)+4)
b8= *_i32(a,uint32(b7+n<<2))
D=b8
f:b9=Fn18103(m,l0,s,D)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{goto aH
}
*_i32(a,uint32(c)+80)=r
cb=Fn17237(m,l0,9362028,c+80)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb<=0{goto aI
}
t=0
if d==t{E=t
goto g
}
if n<0{E=t
goto g
}
cd= *_i32(a,uint32(d))
if cd<=n{E=t
goto g
}
ce= *_i32(a,uint32(d)+4)
cf= *_i32(a,uint32(ce+n<<2))
E=cf
g:cg=Fn18103(m,l0,t,E)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
if cg==0{goto aJ
}
*_i32(a,uint32(c)+64)=r
ci=Fn17237(m,l0,9362040,c- -64)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci<=0{goto aK
}
u=0
am=r-2
if e==u{F=u
goto h
}
if am<0{F=u
goto h
}
ck= *_i32(a,uint32(e))
if ck<=am{F=u
goto h
}
cl= *_i32(a,uint32(e)+4)
cm= *_i32(a,uint32(cl+am<<2))
F=cm
h:cn=Fn18103(m,l0,u,F)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if cn!=0{n=r
goto aE
}
f=j
g=b
h=d
i=e
goto b
ae: *_i32(a,uint32(c)+136)=aw
*_i32(a,uint32(c)+132)=z
*_i32(a,uint32(c)+128)=x
br=Fn17237(m,l0,9823729,c+128)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if 0<br{goto l
}
f=0
g=b
h=d
i=e
goto b
m:if l2&128==0{goto e
}
cp= *_i32(a,uint32(l1)+88)
aX=cp&61440
if aX!=4096{goto aL
}
if k==0{goto aM
}
cu= *_i32(a,uint32(l1+64))
cv= *(*int32)(unsafe.Add(a,_consts[66]))
cW= *_i64(a,uint32(k))
cX= *(*int64)(unsafe.Add(a,_consts[67]))
cY= *_i64(a,uint32(l1+56))
cZ= *(*int64)(unsafe.Add(a,_consts[68]))
aZ=base.B2i32(base.I64_extend_i32_u(cu^cv)|(cW^cX|(cY^cZ))==0)
aN:if aZ!=0{goto aO
}
if k==0{goto aP
}
cy= *_i32(a,uint32(k))
v=cy
aQ:if k==0{goto aR
}
cz= *_i32(a,uint32(k)+4)
an=cz
aS:if k==0{goto aT
}
cA= *_i32(a,uint32(k)+8)
w=cA
aU:if k==0{goto aV
}
cB= *_i32(a,uint32(k)+12)
ao=cB
aW:if k==0{goto aX
}
cC= *_i32(a,uint32(k)+16)
ap=cC
aY:cD=Fn17237(m,l0,9791729,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD<=0{f=j
g=b
h=d
i=e
goto b
}
switch v-672{case 0:goto aZ
case 1:goto a0
case 2:goto a1
case 3:goto a2
default:}
switch v-1094{case 0:goto a3
case 1:goto a4
default:}
if v==64{o=24343680
goto c
}
a0=0
a5: *_i32(a,uint32(c)+48)=a0
if v==64{goto a6
}
a1=9844351
a7: *_i32(a,uint32(c)+52)=a1
cG=Fn17237(m,l0,9732773,c+48)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if cG<=0{f=j
g=b
h=d
i=e
goto b
}
if an==911{goto a8
}
a2=0
a9:switch w-672{case 0:goto ba
case 1:goto bb
case 2:goto bc
case 3:goto bd
default:}
switch w-1094{case 0:goto be
case 1:goto bf
default:}
if w==64{p=24343680
goto d
}
a3=0
bg: *_i32(a,uint32(c)+36)=a3
*_i32(a,uint32(c)+32)=a2
a4=9844351
if w==64{goto bh
}
a5=a4
bi:if an!=911{goto bj
}
a6=a5
bk: *_i32(a,uint32(c)+40)=a6
cJ=Fn17237(m,l0,9732741,c+32)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ<=0{f=j
g=b
h=d
i=e
goto b
}
*_i32(a,uint32(c)+16)=ao
if ao==20{goto bl
}
a7=9844351
bm: *_i32(a,uint32(c)+20)=a7
cL=Fn17237(m,l0,9732918,c+16)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL<=0{f=j
g=b
h=d
i=e
goto b
}
*_i32(a,uint32(c))=ap
if ap==1{goto bn
}
a8=9844351
bo: *_i32(a,uint32(c)+4)=a8
cN=Fn17237(m,l0,9732612,c)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN<=0{f=j
g=b
h=d
i=e
goto b
}
e:f=1
g=b
h=d
i=e
goto b
aF:aW= -1
goto aG
aH:f=j
g=b
h=d
i=e
goto b
aI:f=j
g=b
h=d
i=e
goto b
aJ:f=j
g=b
h=d
i=e
goto b
aK:f=j
g=b
h=d
i=e
goto b
aL:if aX!=0{goto e
}
if k==0{goto bp
}
cq= *_i32(a,uint32(l1+64))
cr= *(*int32)(unsafe.Add(a,_consts[66]))
cS= *_i64(a,uint32(k))
cT= *(*int64)(unsafe.Add(a,_consts[67]))
cU= *_i64(a,uint32(l1+56))
cV= *(*int64)(unsafe.Add(a,_consts[68]))
aY=base.B2i32(base.I64_extend_i32_u(cq^cr)|(cS^cT|(cU^cV))==0)
bq:if aY!=0{goto e
}
cs=Fn17237(m,l0,9825287,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if 0<cs{goto e
}
f=j
g=b
h=d
i=e
goto b
bp:aY=1
goto bq
aM:aZ=1
goto aN
aO:cw=Fn17237(m,l0,9730549,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
if 0<cw{goto e
}
f=j
g=b
h=d
i=e
goto b
aP:v=64
goto aQ
aR:an=911
goto aS
aT:w=64
goto aU
aV:ao=20
goto aW
aX:ap=1
goto aY
c:cF= *_i32(a,uint32(o)+4)
a0=cF
goto a5
a4:o=24343728
goto c
a3:o=24343720
goto c
a1:o=24343712
goto c
a0:o=24343704
goto c
aZ:o=24343696
goto c
a2:o=24343688
goto c
a6:a1=9515825
goto a7
a8:a2=9419683
goto a9
d:cI= *_i32(a,uint32(p)+4)
a3=cI
goto bg
bf:p=24343728
goto d
be:p=24343720
goto d
bc:p=24343712
goto d
bb:p=24343704
goto d
ba:p=24343696
goto d
bd:p=24343688
goto d
bh:a5=9515825
goto bi
bj:a6=a4
goto bk
bl:a7=9515825
goto bm
bn:a8=9515825
goto bo
}
func Fn21568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,af,g,ag,ah,l,ai,aj,ak,al,v,am,an,ao,w,ap int32
var aq,ar,x,as,at,au,av,p,y,aw,H,ax,ay,az,aA,aB int32
var aC,aD,z,b,aE,I,aF,aG,aH,A,J,q,j,aI,K,L int32
var aJ,r,N,O,P,Q,R,aK,aL,i,S,B,e,aM,aN,aO int32
var T,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,C,a1,D int32
var n,s,U,k,f,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int32
var bd,be,bf,bg,E,bh,V,W,c,d,bi,X,F,G,Y,Z int32
var bj,bk,aa,bl,t,u,bm,ab,ac,ad,bn,o int32
var ae,bo,bp,bq int64
h=0
af=m.G0
g=af-80
m.G0=g
ag=Fn21569(m,l0,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{o=h
goto c
}
l= *_i32(a,uint32(l0)+8)
if l==0{goto i
}
if l2==0{goto j
}
at= *_i32(a,uint32(l0)+52)
if at!=0{goto k
}
b=Fn18461(m,l)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if b==0{goto l
}
I= *_i32(a,uint32(l0)+44)
if I==0{goto e
}
if b==I{goto e
}
Y=154
Z=347
m:Fn17928(m)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
Fn17929(m,9130889,Z,8877632)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
aa=0
Fn17930(m,57,Y,aa,aa)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
t=b
u=h
d:Fn18832(m,l1,l2)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ab=t
ac=u
ad=0
n:Fn18831(m,ac,ab,9130889,373)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
o=ad
c:m.G0=g+80
return o
a:return 0
i:ai= *_i32(a,uint32(l0)+20)
if ai!=0{goto o
}
p:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9130889,321,8877632)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
v=0
Fn17930(m,57,114,v,v)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
o=v
goto c
q:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9130889,326,8877632)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
w=0
Fn17930(m,57,150,w,w)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
o=w
goto c
o:aj= *_i32(a,uint32(l0)+16)
if aj!=0{goto q
}
goto p
j:Fn17928(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn17929(m,9130889,332,8877632)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
x=0
Fn17930(m,57,105,x,x)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
o=x
goto c
f:if X!=0{ab=F
ac=G
ad=1
goto n
}
t=F
u=G
goto d
k:au= *_i32(a,uint32(l0)+36)
av= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(g)+76)=l2
p=g+32
*_i64(a,uint32(p)+12)= -4294967292
*_i32(a,uint32(p)+8)=g+76
*_i32(a,uint32(p)+4)=2
*_i32(a,uint32(p))=8872313
y=g+12
*_i32(a,uint32(y)+16)=0
ae=0
*_i64(a,uint32(y)+8)=ae
*_i64(a,uint32(y))=ae
aw= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+68)=aw
bo= *_i64(a,uint32(g)+20)
*_i64(a,uint32(g)+60)=bo
bp= *_i64(a,uint32(g)+12)
*_i64(a,uint32(g)+52)=bp
H=0
ax=Fn18465(m,l,g+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<=0{z=H
goto g
}
az=Fn18463(m,l,av,au)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{z=H
goto g
}
aB= *_i32(a,uint32(g)+76)
aC=Fn18464(m,l,l1,0,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
z=base.B2i32(aC!=0)
g:X=z
F=0
G=h
goto f
l:t=0
u=h
goto d
e:aF= *_i32(a,uint32(l0)+4)
if aF!=0{goto r
}
aG=base.I32_div_u_s(l2,b)
bq=int64(*_u32(a,uint32(l0)+12))
if int64(uint64(base.I64_extend_i32_u(aG))>>(uint(bq)%64))!=0{Y=105
Z=355
goto m
}
r:aH= *_i32(a,uint32(l0)+48)
if aH!=0{goto s
}
q=0
t:j=Fn18827(m,b,9130889,363)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if j==0{goto u
}
K= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(l0)+4)
aJ= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l0)+44)
N= *_i32(a,uint32(l0)+24)
O= *_i32(a,uint32(l0)+28)
P= *_i32(a,uint32(l0)+32)
Q= *_i32(a,uint32(l0)+36)
R= *_i32(a,uint32(l0)+56)
aK= *_i32(a,uint32(l0)+12)
aL=m.G0
i=aL-16
m.G0=i
*_i32(a,uint32(i)+12)=q
S=0
*_u8(a,uint32(i)+11)=uint8(S)
if r==S{goto h
}
if r==0{goto h
}
base.MemoryCopy(m,j,aJ,r)
h: *_i32(a,uint32(i)+4)=16777216
B=base.I32_div_s(aK,int32(8))
e=Fn18460(m,K)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if e==0{goto v
}
if L==1{goto w
}
x:T=i-B+8
aP=Fn18463(m,e,T,B)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{c=e
d=h
goto b
}
aR=Fn18463(m,e,N,O)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{c=e
d=h
goto b
}
if R!=0{goto y
}
z:aV=Fn18463(m,e,P,Q)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV==0{c=e
d=h
goto b
}
if q!=0{goto A
}
B:aZ=Fn18464(m,e,j,0,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{c=e
d=h
goto b
}
if uint32(l2)<uint32(b){goto C
}
C=b
D:if C!=0{goto E
}
F:Fn18459(m,e)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if uint32(l2)<=uint32(b){goto G
}
D=b
n=2
s=l2-b
H:U=8
*_i32(a,uint32(i)+4)=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(U)%32))^base.I32_rotr(n,U)
k=0
f=Fn18460(m,K)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if f==0{goto I
}
if base.B2i32(L!=1)==0{goto J
}
K:a5=Fn18463(m,f,T,B)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{c=f
d=k
goto b
}
a7=Fn18463(m,f,N,O)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{c=f
d=k
goto b
}
if R!=0{goto L
}
M:bb=Fn18463(m,f,P,Q)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{c=f
d=k
goto b
}
if q!=0{goto N
}
O:bf=Fn18464(m,f,j,0,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if bf==0{c=f
d=k
goto b
}
if uint32(s)<uint32(b){goto P
}
E=b
Q:if E!=0{goto R
}
S:Fn18459(m,f)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
V=1
W=b+D
if uint32(W)<uint32(l2){D=W
n=n+V
s=s-b
goto H
}
c=0
d=V
b:Fn18459(m,c)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
m.G0=i+16
X=d
F=b
G=j
goto f
s:A=l2<<3
J=8
q=int32(uint32((A^base.I32_rotr(A,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(A,J)
goto t
u:t=b
u=0
goto d
v:c=0
d=h
goto b
w:aN=Fn18463(m,e,j,r)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{c=e
d=h
goto b
}
goto x
y:aT=Fn18463(m,e,i+11,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{c=e
d=h
goto b
}
goto z
A:aX=Fn18463(m,e,i+12,4)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{c=e
d=h
goto b
}
goto B
C:C=l2
goto D
E:base.MemoryCopy(m,l1,j,C)
goto F
G:c=0
d=1
goto b
I:c=0
d=k
goto b
J:a3=Fn18463(m,f,j,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{c=f
d=k
goto b
}
goto K
L:a9=Fn18463(m,f,i+11,1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{c=f
d=k
goto b
}
goto M
N:bd=Fn18463(m,f,i+12,4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd==0{c=f
d=k
goto b
}
goto O
P:E=s
goto Q
R:base.MemoryCopy(m,l1+D,j,E)
goto S
}
func Fn23112(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,J,K,g,d,L,N,O,P,Q,q,r,R,s,S,f int32
var T,h,U,V,t,W,X,Y,Z,j,aa,i,ab,ac,ad,ae int32
var af,ag,ah,k,ai,b,aj,u,l,v,ak,al,c,am,an,ao int32
var ap,n,aq,ar,o,as,at,w,au,x,av,aw,e,ax,ay,az int32
var aA,aB,aC,y,aD,aE,z,aF,aG,aH,aI,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,A,aY,aZ,a0,a1,a2 int32
var a3,B,a4,a5,C,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var bh,bi,bj,bk,bl,D,E int32
var bm,F,G,H,p,bn,bo,bp,bq int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=V,Y,ag,az,aB,aD,aJ,aP,aR,a0,a2,a4,ba,bg,bi
I=m.G0
J=m.G4
if I-J<65536{goto k
}
K=m.G0
g=K-16
m.G0=g
d= *_i32(a,uint32(l1))
L=int32(*_u8(a,uint32(l0)+15))
if L!=0{goto l
}
m:O= *_i32(a,uint32(l0)+228)
bm= *_i64(a,uint32(O)+16)
if bm!=0{goto b
}
if d==0{goto b
}
P= *_i32(a,uint32(l0)+168)
if d==P{goto b
}
*_i64(a,uint32(g)+8)=0
Q=int32(*_u8(a,uint32(l0)+17))
if Q==0{goto e
}
q= *_i32(a,uint32(l0)+64)
r= *_i32(a,uint32(q))
if r==0{goto e
}
R= *_i32(a,uint32(r)+24)
s=m.T0[R].(func(*base.Module,int32,int32)int32)(m,q,g+8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if s!=0{D=s
goto f
}
e:f=d+8
T= *(*int32)(unsafe.Add(a,_consts[69]))
if T<f{goto g
}
h= *(*int32)(unsafe.Add(a,_consts[70]))
if h==0{goto g
}
U= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[70]))=U
V=28167308
t= *(*int32)(unsafe.Add(a,_consts[71]))
*(*int32)(unsafe.Add(a,_consts[71]))=t-1
W= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[73]))=base.B2i32(t<=W)
X= *(*int32)(unsafe.Add(a,_consts[74]))
if uint32(X)<uint32(f){goto n
}
o:Y=28166852
Z= *(*int32)(unsafe.Add(a,_consts[75]))
j=Z+1
*(*int32)(unsafe.Add(a,_consts[75]))=j
aa= *(*int32)(unsafe.Add(a,_consts[76]))
if uint32(j)<=uint32(aa){b=h
goto c
}
*(*int32)(unsafe.Add(a,_consts[76]))=j
b=h
c: *_i64(a,uint32(b+d))=0
aj= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(l0)+108)=aj+1
u= *_i32(a,uint32(l0)+96)
if u!=0{goto p
}
q:ak= *_i32(a,uint32(l0)+228)
Fn23113(m,ak,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c= *_i32(a,uint32(l0)+228)
am= *_i32(a,uint32(c)+32)
if am!=0{goto r
}
s:e= *_i32(a,uint32(l0)+224)
if e==0{goto h
}
ax= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(e)<uint32(ax){goto i
}
ay= *(*int32)(unsafe.Add(a,_consts[78]))
if uint32(ay)<=uint32(e){goto i
}
az=28167304
aA= *(*int32)(unsafe.Add(a,_consts[70]))
*_i32(a,uint32(e))=aA
*(*int32)(unsafe.Add(a,_consts[70]))=e
aB=28166852
aC= *(*int32)(unsafe.Add(a,_consts[75]))
y=1
*(*int32)(unsafe.Add(a,_consts[75]))=aC-y
aD=28167308
aE= *(*int32)(unsafe.Add(a,_consts[71]))
z=aE+y
*(*int32)(unsafe.Add(a,_consts[71]))=z
aF= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[73]))=base.B2i32(z<aF)
h: *_i32(a,uint32(l0)+224)=b
p=base.I64_extend_i32_u(d)
*_i64(a,uint32(l0)+168)=p
aV= *(*int32)(unsafe.Add(a,_consts[79]))
aW=base.I32_div_u_s(aV,d)
*_i32(a,uint32(l0)+164)=aW+1
bn= *_i64(a,uint32(g)+8)
bo=base.I64_div_s(p+bn-1,p)
*_u32(a,uint32(l0)+28)=uint32(bo)
b:bp= *_i64(a,uint32(l0)+168)
*_u32(a,uint32(l1))=uint32(bp)
if l2<0{goto t
}
A=l2
u: *_u16(a,uint32(l0)+150)=uint16(A)
E=0
v:m.G0=g+16
return E
k:base.Wasm_trap_unreachable()
for{}
f:bq= *_i64(a,uint32(l0)+168)
*_u32(a,uint32(l1))=uint32(bq)
E=D
goto v
d:D=7
goto f
w:aY= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(b)<uint32(aY){goto j
}
aZ= *(*int32)(unsafe.Add(a,_consts[78]))
if uint32(aZ)<=uint32(b){goto j
}
a0=28167304
a1= *(*int32)(unsafe.Add(a,_consts[70]))
*_i32(a,uint32(b))=a1
*(*int32)(unsafe.Add(a,_consts[70]))=b
a2=28166852
a3= *(*int32)(unsafe.Add(a,_consts[75]))
B=1
*(*int32)(unsafe.Add(a,_consts[75]))=a3-B
a4=28167308
a5= *(*int32)(unsafe.Add(a,_consts[71]))
C=a5+B
*(*int32)(unsafe.Add(a,_consts[71]))=C
a6= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[73]))=base.B2i32(C<a6)
goto d
l:N= *_i32(a,uint32(l0)+28)
if N!=0{goto b
}
goto m
a:return 0
g:i=Fn22859(m,base.I64_extend_i32_s(f))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if i==0{goto d
}
ac= *(*int32)(unsafe.Add(a,_consts[80]))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,i)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *(*int32)(unsafe.Add(a,_consts[74]))
if uint32(af)<uint32(f){goto x
}
y:ag=28166856
ah= *(*int32)(unsafe.Add(a,_consts[81]))
k=ah+ad
*(*int32)(unsafe.Add(a,_consts[81]))=k
ai= *(*int32)(unsafe.Add(a,_consts[82]))
if uint32(k)<=uint32(ai){b=i
goto c
}
*(*int32)(unsafe.Add(a,_consts[82]))=k
b=i
goto c
n: *(*int32)(unsafe.Add(a,_consts[74]))=f
goto o
x: *(*int32)(unsafe.Add(a,_consts[74]))=f
goto y
p:l=u
z: *_i32(a,uint32(l)+20)=1
v= *_i32(a,uint32(l)+48)
if v!=0{l=v
goto z
}
goto q
r:an= *_i32(a,uint32(c)+36)
ao=int32(*_u8(a,uint32(c)+40))
ap= *(*int32)(unsafe.Add(a,_consts[83]))
n=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,d,an+48,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if n==0{goto w
}
ar= *(*int32)(unsafe.Add(a,_consts[84]))
o= *_i32(a,uint32(c)+24)
if o<0{goto A
}
w=o
B:m.T0[ar].(func(*base.Module,int32,int32))(m,n,w)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
x= *_i32(a,uint32(c)+52)
if x!=0{goto C
}
D: *_i32(a,uint32(c)+32)=d
*_i32(a,uint32(c)+52)=n
goto s
A:F=1000000000
as= *_i32(a,uint32(c)+36)
at= *_i32(a,uint32(c)+32)
G=base.I64_div_s(0-base.I64_extend_i32_s(o)<<10,base.I64_extend_i32_s(as+at))
if F<=G{goto E
}
H=G
F:w=base.I32_wrap_i64(H)
goto B
E:H=F
goto F
C:av= *(*int32)(unsafe.Add(a,_consts[85]))
m.T0[av].(func(*base.Module,int32))(m,x)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto D
i:aG= *(*int32)(unsafe.Add(a,_consts[80]))
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=28166856
aK= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=aK-aH
aL= *(*int32)(unsafe.Add(a,_consts[86]))
if aL!=0{goto G
}
H:aT= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[aT].(func(*base.Module,int32))(m,e)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto h
G:aM= *(*int32)(unsafe.Add(a,_consts[80]))
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,e)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=28166848
aQ= *(*int32)(unsafe.Add(a,_consts[88]))
*(*int32)(unsafe.Add(a,_consts[88]))=aQ-aN
aR=28166884
aS= *(*int32)(unsafe.Add(a,_consts[89]))
*(*int32)(unsafe.Add(a,_consts[89]))=aS-1
goto H
t:aX=int32(*_u16(a,uint32(l0)+150))
A=aX
goto u
j:a7= *(*int32)(unsafe.Add(a,_consts[80]))
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=28166856
bb= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=bb-a8
bc= *(*int32)(unsafe.Add(a,_consts[86]))
if bc!=0{goto I
}
J:bk= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[bk].(func(*base.Module,int32))(m,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto d
I:bd= *(*int32)(unsafe.Add(a,_consts[80]))
be=m.T0[bd].(func(*base.Module,int32)int32)(m,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=28166848
bh= *(*int32)(unsafe.Add(a,_consts[88]))
*(*int32)(unsafe.Add(a,_consts[88]))=bh-be
bi=28166884
bj= *(*int32)(unsafe.Add(a,_consts[89]))
*(*int32)(unsafe.Add(a,_consts[89]))=bj-1
goto J
}
func Fn23305(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ah,b,w,o,x,E,f,c,ai,d,aj,ak,al,h,j,F int32
var am,p,an,ao,g,G,ap,H,aq,ar,as,at,q,I,au,av int32
var aw,y,r,J,ax,K,ay,az,s,L,aA,N,O,P,aB,Q int32
var z,A,R,k,aC,aD,B,S,T,U,aE,V,t,aF,aG,aH int32
var W,l,X,Y,aI,aJ,C,Z,aK,aa,aL,u,aM,i,ab,aN int32
var ac,aO,ad,ae,aP,n,aQ,D,aR,af,aS,v,ag,aT,e int32
ah=m.G0
b=ah-144
m.G0=b
w=int32(*_u16(a,uint32(l0)+18))
o=int32(*_u16(a,uint32(l0)+24))
x=w+o<<1
E= *_i32(a,uint32(l0)+52)
f= *_i32(a,uint32(E)+40)
c= *_i32(a,uint32(l0)+56)
ai=int32(*_u8(a,uint32(l0)+9))
d=c+ai
aj=int32(*_u8(a,uint32(d)+7))
if l1<aj{goto f
}
ak=int32(*_u8(a,uint32(d)+2))
al=int32(*_u8(a,uint32(d)+1))
h=ak|al<<8
j=f-4
if j<h{goto g
}
if h==0{t=j
goto c
}
p=h+c
an=int32(*_u8(a,uint32(p)))
ao=int32(*_u8(a,uint32(p)+1))
g=an<<8|ao
if uint32(j)<uint32(g){goto h
}
if g!=0{goto i
}
j:as=int32(*_u8(a,uint32(d)+6))
at=int32(*_u8(a,uint32(d)+5))
q=as|at<<8
if uint32(h)<=uint32(q){goto k
}
av=int32(*_u8(a,uint32(p)+3))
aw=int32(*_u8(a,uint32(p)+2))
y=av|aw<<8
r=y+h
if g!=0{goto l
}
if r<=f{Q=0
z=y
goto e
}
*_i32(a,uint32(b)+88)=9116851
*_i32(a,uint32(b)+84)=74894
*_i32(a,uint32(b)+80)=8713303
P=11
Fn22847(m,P,9158234,b+80)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
e=P
a:m.G0=b+144
return e
d:aQ= *_i32(a,uint32(l0)+20)
D=n-x
aR=int32(*_u8(a,uint32(d)+7))
if aQ!=D+aR{goto m
}
v=0
*_u16(a,uint32(d)+1)=uint16(v)
ag=8
aT=n<<(uint(ag)%32)|int32(uint32(n&65280)>>(uint(ag)%32))
*_u16(a,uint32(d)+5)=uint16(aT)
if D==v{e=v
goto a
}
base.MemoryFill(m,c+x,int32(0),D)
e=v
goto a
c:if o==0{goto n
}
aF=int32(*_u8(a,uint32(d)+5))
aG=int32(*_u8(a,uint32(d)+6))
aH= *_i32(a,uint32(E))
W= *_i32(a,uint32(aH)+224)
if f!=0{goto o
}
p:l=w+c
X=f
Y=o
q:aI=int32(*_u8(a,uint32(l+1)))
aJ=int32(*_u8(a,uint32(l)))
C=aI|aJ<<8
if t<C{goto r
}
aa=C+W
aL= *_i32(a,uint32(l0)+76)
u=m.T0[aL].(func(*base.Module,int32,int32)int32)(m,l0,aa)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
i=X-u
if base.B2i32(aF<<8|aG<=i)&base.B2i32(u+C<=f)==0{goto s
}
ac=8
aO=i<<(uint(ac)%32)|int32(uint32(i&65280)>>(uint(ac)%32))
*_u16(a,uint32(l))=uint16(aO)
if u!=0{goto t
}
u:ad=Y-1
if ad!=0{l=l+2
X=i
Y=ad
goto q
}
ae=i
v:aP=0
*_u8(a,uint32(d)+7)=uint8(aP)
n=ae
goto d
f:t=f-4
goto c
g: *_i32(a,uint32(b)+56)=9116851
*_i32(a,uint32(b)+52)=74874
*_i32(a,uint32(b)+48)=8713303
F=11
Fn22847(m,F,9158234,b+48)
a=m.M
am=m.ExcPending
if am==0{e=F
goto a
}
b:return 0
h: *_i32(a,uint32(b)+72)=9116851
*_i32(a,uint32(b)+68)=74877
*_i32(a,uint32(b)+64)=8713303
G=11
Fn22847(m,G,9158234,b- -64)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
e=G
goto a
i:H=g+c
aq=int32(*_u8(a,uint32(H)))
if aq!=0{t=j
goto c
}
ar=int32(*_u8(a,uint32(H)+1))
if ar!=0{t=j
goto c
}
goto j
k: *_i32(a,uint32(b)+136)=9116851
*_i32(a,uint32(b)+132)=74885
*_i32(a,uint32(b)+128)=8713303
I=11
Fn22847(m,I,9158234,b+128)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
e=I
goto a
e:A=z+q
R=h-q
if R!=0{goto w
}
x:if o==0{n=A
goto d
}
k=w+c
y:aC=int32(*_u8(a,uint32(k+1)))
aD=int32(*_u8(a,uint32(k)))
B=aC|aD<<8
if uint32(h)<=uint32(B){goto z
}
S=z
A:T=B+S
U=8
aE=T<<(uint(U)%32)|int32(uint32(T&65280)>>(uint(U)%32))
*_u16(a,uint32(k))=uint16(aE)
B:V=k+2
if uint32(V)<uint32(c+x){k=V
goto y
}
n=A
goto d
l:if uint32(g)<uint32(r){goto C
}
K=g+c
ay=int32(*_u8(a,uint32(K)+2))
az=int32(*_u8(a,uint32(K)+3))
s=ay<<8|az
if f<s+g{goto D
}
N=g-r
if N!=0{goto E
}
F:Q=s
z=s+y
goto e
C: *_i32(a,uint32(b)+104)=9116851
*_i32(a,uint32(b)+100)=74888
*_i32(a,uint32(b)+96)=8713303
J=11
Fn22847(m,J,9158234,b+96)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
e=J
goto a
D: *_i32(a,uint32(b)+120)=9116851
*_i32(a,uint32(b)+116)=74890
*_i32(a,uint32(b)+112)=8713303
L=11
Fn22847(m,L,9158234,b+112)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
e=L
goto a
E:O=r+c
base.MemoryCopy(m,O+s,O,N)
goto F
w:base.MemoryCopy(m,A+c,c+q,R)
goto x
z:if uint32(g)<=uint32(B){goto B
}
S=Q
goto A
n:ae=f
goto v
o:base.MemoryCopy(m,W,c,f)
goto p
r: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=74927
*_i32(a,uint32(b)+16)=8713303
Z=11
Fn22847(m,Z,9158234,b+16)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
e=Z
goto a
s: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=74933
*_i32(a,uint32(b)+32)=8713303
ab=11
Fn22847(m,ab,9158234,b+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
e=ab
goto a
t:base.MemoryCopy(m,i+c,aa,u)
goto u
m: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=74947
*_i32(a,uint32(b))=8713303
af=11
Fn22847(m,af,9158234,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
e=af
goto a
}
func Fn23511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var y,ah,ai,aj,d,b,ak,al,z,n,am,A,an,j,B,C int32
var o,D,E,F,p,G,ao,ap,H,I,J,K,L,N,O,k int32
var aq,ar,q,r,s,P,as,at,Q,R,t,u,au,av,aw,f int32
var ax,c,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,g,aQ,aR,aS,aT,aU,h,aV,aW,S,aX,aY int32
var l,aZ,a0,a1,a2,i,T,U,a3,V,a4,a5,a6,a7,W,a8 int32
var a9,v,ba,X,bb,Y,bc,e,bd,Z,be,bf,bg,bh,bi,bj int32
var bk,bl,aa,bm,bn,bo,bp,bq,ab,br,w,bs,bt,ac,ad,bu int32
var ae,af,ag,bv,bw,bx,by,bz,x int32
_,_=aK,aM
y=0
ah=m.G0
ai=m.G4
if ah-ai<65536{goto m
}
aj=m.G0
d=aj-48
m.G0=d
b= *_i32(a,uint32(l0))
ak=int32(*_u8(a,uint32(l1)+43))
if ak==1{goto n
}
aR=int32(*_i16(a,uint32(l1)+34))
if aR<0{goto o
}
aU= *_i32(a,uint32(l1)+44)
h=Fn23513(m,b,aU,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if h==0{goto p
}
aW=int32(*_u8(a,uint32(l0)+220))
S=0
*_u8(a,uint32(l0)+220)=uint8(S)
aX= *_i32(a,uint32(l0)+44)
aY= *_i32(a,uint32(l0)+100)
l= *_i32(a,uint32(h)+24)
aZ=m.G0
a0=m.G4
if aZ-a0<65536{goto q
}
a1=m.G0
m.G0=a1-32
if l==0{goto e
}
a2= *_i32(a,uint32(l))
if a2<=0{goto e
}
i=l+52
T=S
r:U=i-28
a3= *_i32(a,uint32(U))
if 0<=a3{goto f
}
V= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=V+1
*_i32(a,uint32(U))=V
a4=int32(*_u8(a,uint32(i-31)))
if a4&4==0{goto f
}
a5= *_i32(a,uint32(i))
a6= *_i32(a,uint32(a5))
a7= *_i32(a,uint32(a6)+24)
Fn23528(m,l0,a7)
a=m.M
f:W=T+1
a8= *_i32(a,uint32(l))
if W<a8{i=i+48
T=W
goto r
}
e:a9=m.G0
m.G0=a9+32
v=l1+34
ba=65535
*_u16(a,uint32(v))=uint16(ba)
X=0
*_u16(a,uint32(b)+308)=uint16(X)
bb= *_i32(a,uint32(b)+364)
*_i32(a,uint32(b)+364)=X
Y=1
bc= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=bc+Y
e=Fn23492(m,l0,h,64)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
*_i32(a,uint32(l0)+100)=aY
*_i32(a,uint32(l0)+44)=aX
*_i32(a,uint32(b)+364)=bb
if e!=0{goto s
}
*_i32(a,uint32(l1)+34)=0
w=Y
g:Fn23322(m,b,h,1)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(b)+304)
ac=bt-1
*_i32(a,uint32(b)+304)=ac
ad=0
if ac==ad{goto t
}
ae=ad
u: *_u8(a,uint32(l0)+220)=uint8(aW)
*_u16(a,uint32(b)+308)=uint16(ae)
af=w
v:ag= *_i32(a,uint32(l1)+60)
bv=int32(*_u16(a,uint32(ag)+78))
bw=bv|2
*_u16(a,uint32(ag)+78)=uint16(bw)
bx=int32(*_u8(a,uint32(b)+87))
if bx!=0{goto w
}
h:bz= *_i32(a,uint32(l0)+40)
x=bz+af
i:m.G0=d+48
return x
m:base.Wasm_trap_unreachable()
for{}
n:al= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=al+1
z= *_i32(a,uint32(l1)+52)
if z!=0{goto x
}
y:an= *_i32(a,uint32(l1)+48)
j= *_i32(a,uint32(an))
B=int32(*_u8(a,uint32(j)))
if B==0{goto z
}
C=B
o=j+1
D=y
A:E=(D+C&223)* -1640531535
F=int32(*_u8(a,uint32(o)))
if F!=0{C=F
o=o+1
D=E
goto A
}
p=E
B:G= *_i32(a,uint32(b)+400)
if G!=0{goto C
}
I=b+392
J=b+396
D:K=28167332
L= *_i32(a,uint32(I))
if L==0{t=K
goto d
}
N=J
O=L
E:k= *_i32(a,uint32(N))
aq= *_i32(a,uint32(k)+16)
if p!=aq{goto j
}
ar= *_i32(a,uint32(k)+12)
q=ar
r=j
F:s=int32(*_u8(a,uint32(q)))
P=int32(*_u8(a,uint32(r)))
if s==P{goto G
}
as=int32(*_u8(a,uint32(s)+uint32(_consts[90])))
at=int32(*_u8(a,uint32(P)+uint32(_consts[90])))
if as!=at{goto j
}
H:Q=1
q=q+Q
r=r+Q
goto F
b:aQ= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=aQ-1
x=g
goto i
x:n=z
I:am= *_i32(a,uint32(n))
if b==am{goto J
}
A= *_i32(a,uint32(n)+24)
if A!=0{n=A
goto I
}
goto y
J:g=0
goto b
z:p=y
goto B
C:ao= *_i32(a,uint32(b)+388)
ap=base.I32_rem_u_s(p,ao)
H=G+ap<<3
I=H
J=H+4
goto D
d:u= *_i32(a,uint32(t)+8)
if u==0{goto K
}
*_i32(a,uint32(d)+44)=0
av= *_i32(a,uint32(u))
aw= *_i32(a,uint32(av)+8)
f=Fn23052(m,b,l1,u,aw,d+44)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c= *_i32(a,uint32(d)+44)
if f!=0{goto L
}
M:if c==0{g=f
goto b
}
if b==0{goto k
}
az= *_i32(a,uint32(b)+356)
if uint32(az)<=uint32(c){goto l
}
aA= *_i32(a,uint32(b)+348)
if uint32(aA)<=uint32(c){goto N
}
aC= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(aC){goto l
}
aD= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=aD
*_i32(a,uint32(b)+336)=c
g=f
goto b
O:t=K
goto d
j:R=O-1
if R!=0{N=k
O=R
goto E
}
goto O
G:if s!=0{goto H
}
t=k
goto d
K: *_i32(a,uint32(d))=j
Fn22913(m,l0,8627371,d)
a=m.M
au=m.ExcPending
if au==0{g=1
goto b
}
a:return 0
L: *_i32(a,uint32(d)+16)=c
Fn22913(m,l0,8635152,d+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l0)+12)=f
goto M
k:aG= *(*int32)(unsafe.Add(a,_consts[86]))
if aG!=0{goto P
}
Q:aO= *(*int32)(unsafe.Add(a,_consts[87]))
m.T0[aO].(func(*base.Module,int32))(m,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
g=f
goto b
l:aE= *_i32(a,uint32(b)+528)
if aE==0{goto k
}
Fn22852(m,b,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
g=f
goto b
N:aB= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=aB
*_i32(a,uint32(b)+344)=c
g=f
goto b
P:aH= *(*int32)(unsafe.Add(a,_consts[80]))
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,c)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=28166848
aL= *(*int32)(unsafe.Add(a,_consts[88]))
*(*int32)(unsafe.Add(a,_consts[88]))=aL-aI
aM=28166884
aN= *(*int32)(unsafe.Add(a,_consts[89]))
*(*int32)(unsafe.Add(a,_consts[89]))=aN-1
goto Q
o:aS= *_i32(a,uint32(l1))
*_i32(a,uint32(d)+32)=aS
Fn22913(m,l0,9055408,d+32)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
x=1
goto i
p:af=1
goto v
q:base.Wasm_trap_unreachable()
for{}
c:bo=int32(*_u16(a,uint32(l1)+34))
*_u16(a,uint32(l1)+36)=uint16(bo)
bp= *_i32(a,uint32(b)+528)
if bp==0{goto R
}
S:Fn22849(m,b,e)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
w=0
goto g
T:bk= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l1)+4)=bk
bl=int32(*_u16(a,uint32(e)+34))
*_u16(a,uint32(l1)+34)=uint16(bl)
aa=0
*_i32(a,uint32(e)+4)=aa
*_u16(a,uint32(e)+34)=uint16(aa)
bm= *_i32(a,uint32(l1)+28)
bn= *_i32(a,uint32(e)+28)
*_i32(a,uint32(l1)+28)=bm|bn&98
goto c
s:Z= *_i32(a,uint32(l1)+16)
if Z==0{goto T
}
Fn23677(m,l0,Z,v,l1+4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+40)
if bf!=0{goto c
}
bg= *_i32(a,uint32(h)+20)
bh= *_i32(a,uint32(bg))
bi=int32(*_i16(a,uint32(v)))
if bh!=bi{goto c
}
Fn23678(m,l0,l1,h,64)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto c
R:bq= *_i32(a,uint32(e)+24)
ab=bq-1
*_i32(a,uint32(e)+24)=ab
if ab!=0{w=0
goto g
}
goto S
t:bu=int32(*_u16(a,uint32(b)+310))
ae=bu
goto u
w:Fn23412(m,b,l1)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto h
goto h
}
func Fn23589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var o,q,e,r,s,p,af,J,ag,ah,K,L,ai,aj,f,z int32
var N,ak,al,am,b,an,O,ao,ap,aq,P,ar,as,at,au,av int32
var A,aw,ax,ay,az,B,t,Q,aA,R,aB,S,T,aC,g,C int32
var aD,c,aE,U,aF,aG,aH,V,aI,aJ,aK,aL,aM,D,aN,aO int32
var aP,aQ,E,u,W,aR,aS,d,aT,X,aU,aV,aW,Y,aX,Z int32
var aY,aZ,a0,i,v,a1,h,F,aa,ab,ac,a2,a3,w,a4,a5 int32
var a6,G,a7,a8,a9,ba,H,x,ad,bb,I,y,j,bc,bd,be int32
var ae,bf,bg,bh int32
var k,l,n int64
_=bf
o=0
q=m.G0
e=q+ -64
m.G0=e
r= *_i32(a,uint32(l4)+16)
s= *_i32(a,uint32(l0))
p=Fn23623(m,s,l4,o)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if l5!=0{goto i
}
K=o
j:if p!=0{goto k
}
l:if l2!=0{goto m
}
T=int32(*_u8(a,uint32(r)+43))
if T==2{goto n
}
aS= *_i32(a,uint32(l0))
d=Fn22872(m,aS,52)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if d==0{goto c
}
n=0
*_i64(a,uint32(d)+24)=n
*_i64(a,uint32(d)+32)=n
*_i64(a,uint32(d))=n
X=0
*_i32(a,uint32(d)+48)=X
*_i64(a,uint32(d)+40)=n
*_i64(a,uint32(d)+16)=n
*_i64(a,uint32(d)+8)=n
*_i32(a,uint32(d)+24)=1
aU=65535
*_u16(a,uint32(d)+34)=uint16(aU)
aV=76
*_u8(a,uint32(d))=uint8(aV)
aW= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(aW)+132)
if X<Y{goto c
}
*_i32(a,uint32(e)+16)=Y
Fn22913(m,l0,9538071,q+-48)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c:if T==1{goto o
}
Z=13
p:aY= *_i32(a,uint32(l0))
aZ=Fn23443(m,aY,d)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
i=aZ
v=Z
b:if l3==0{I=i
goto d
}
a1= *_i32(a,uint32(l3))
if a1<=0{I=i
goto d
}
h=i
F=l3+8
aa=0
q:ab= *_i32(a,uint32(F))
if ab!=0{goto r
}
w=0
s:if h==0{goto t
}
G= *_i32(a,uint32(h))
a7= *_i32(a,uint32(h)+4)
if a7<=G{goto u
}
*_i32(a,uint32(h))=G+1
H=h+G<<4
*_i32(a,uint32(H+20))=0
*_i64(a,uint32(H+12))=0
*_i32(a,uint32(H+8))=w
x=h
e:ad=aa+1
bb= *_i32(a,uint32(l3))
if ad<bb{h=x
F=F+16
aa=ad
goto q
}
I=x
d:y=0
j=Fn23434(m,l0,I,p,K,y,y,y,276955136,y)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if j!=0{goto v
}
w: *_i64(a,uint32(e)+48)=0
*_i32(a,uint32(e)+40)=l1
*_u8(a,uint32(e)+36)=uint8(v)
*_i32(a,uint32(e)+56)=0
if l2!=0{goto x
}
ae= -1
y: *_i32(a,uint32(e)+44)=ae
bf=Fn23430(m,l0,j,q+-28)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if j!=0{goto z
}
f:m.G0=e- -64
return
a:return
i:J=0
ag=Fn23499(m,s,l5,J,J)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
K=ag
goto j
k: *_i32(a,uint32(p)+24)= -1
L= *_i32(a,uint32(p)+16)
*_i32(a,uint32(p)+16)=0
ai= *_i32(a,uint32(L)+24)
*_i32(a,uint32(L)+24)=ai-1
goto l
m:aj=int32(*_u16(a,uint32(l2)+50))
if aj==0{goto A
}
f=0
z=o
N=o
B:ak= *_i32(a,uint32(l2)+4)
al=int32(*_u16(a,uint32(ak+z)))
am= *_i32(a,uint32(l0))
b=Fn22872(m,am,52)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if b!=0{goto C
}
D:if f==0{goto E
}
A= *_i32(a,uint32(f))
aw= *_i32(a,uint32(f)+4)
if aw<=A{goto F
}
*_i32(a,uint32(f))=A+1
B=f+A<<4
*_i32(a,uint32(B+20))=0
*_i64(a,uint32(B+12))=0
*_i32(a,uint32(B+8))=b
t=f
g:Q=N+1
aA=int32(*_u16(a,uint32(l2)+50))
if uint32(Q)<uint32(aA){f=t
z=z+2
N=Q
goto B
}
R=t
G:aB=int32(*_u8(a,uint32(r)+43))
if aB==1{goto H
}
S=13
I:i=R
v=S
goto b
A:R=0
goto G
C:k=0
*_i64(a,uint32(b)+24)=k
*_i64(a,uint32(b)+32)=k
*_i64(a,uint32(b))=k
O=0
*_i32(a,uint32(b)+48)=O
*_i64(a,uint32(b)+40)=k
*_i64(a,uint32(b)+16)=k
*_i64(a,uint32(b)+8)=k
*_i32(a,uint32(b)+24)=1
ao=65535
*_u16(a,uint32(b)+34)=uint16(ao)
ap=76
*_u8(a,uint32(b))=uint8(ap)
aq= *_i32(a,uint32(l0))
P= *_i32(a,uint32(aq)+132)
if P<=O{goto J
}
K:as=al+1
*_u16(a,uint32(b)+32)=uint16(as)
goto D
J: *_i32(a,uint32(e)+32)=P
Fn22913(m,l0,9538071,q+-32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto K
E:at= *_i32(a,uint32(l0))
au=Fn23443(m,at,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
t=au
goto g
F:ax= *_i32(a,uint32(l0))
ay=Fn23509(m,ax,f,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
t=ay
goto g
H:S=12
goto I
n:aC=int32(*_i16(a,uint32(r)+34))
if aC<=0{goto L
}
g=0
C=o
M:aD= *_i32(a,uint32(l0))
c=Fn22872(m,aD,52)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if c!=0{goto N
}
O:if g==0{goto P
}
D= *_i32(a,uint32(g))
aN= *_i32(a,uint32(g)+4)
if aN<=D{goto Q
}
*_i32(a,uint32(g))=D+1
E=g+D<<4
*_i32(a,uint32(E+20))=0
*_i64(a,uint32(E+12))=0
*_i32(a,uint32(E+8))=c
u=g
h:W=C+1
aR=int32(*_i16(a,uint32(r)+34))
if W<aR{g=u
C=W
goto M
}
i=u
v=12
goto b
L:i=0
v=12
goto b
N:l=0
*_i64(a,uint32(c)+24)=l
*_i64(a,uint32(c)+32)=l
*_i64(a,uint32(c))=l
U=0
*_i32(a,uint32(c)+48)=U
*_i64(a,uint32(c)+40)=l
*_i64(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=l
*_i32(a,uint32(c)+24)=1
aF=65535
*_u16(a,uint32(c)+34)=uint16(aF)
aG=76
*_u8(a,uint32(c))=uint8(aG)
aH= *_i32(a,uint32(l0))
V= *_i32(a,uint32(aH)+132)
if V<=U{goto R
}
S:aJ=C+1
*_u16(a,uint32(c)+32)=uint16(aJ)
goto O
R: *_i32(a,uint32(e))=V
Fn22913(m,l0,9538071,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto S
P:aK= *_i32(a,uint32(l0))
aL=Fn23443(m,aK,c)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
u=aL
goto h
Q:aO= *_i32(a,uint32(l0))
aP=Fn23509(m,aO,g,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
u=aP
goto h
o:Z=12
goto p
r:ac=0
a2=Fn23499(m,s,ab,ac,ac)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
w=a2
goto s
t:a4= *_i32(a,uint32(l0))
a5=Fn23443(m,a4,w)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
x=a5
goto e
u:a8= *_i32(a,uint32(l0))
a9=Fn23509(m,a8,h,w)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
x=a9
goto e
v:bd= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=bd|134217728
goto w
x:be=int32(*_u16(a,uint32(l2)+50))
ae=be
goto y
z:Fn23322(m,s,j,1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto f
goto f
}
func Fn23830(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,cG,o,aX,cH,cI,cJ,x,C,D,s,E,aY,aZ,a0,a1 int64
var a2,F,a3,cK,t,a4,cL,G,a5,H,a6,a7,a8,a9,ba,I int64
var bb,bc,cM,u,bd int64
var cN,i,be,cO,cP,cQ,cR,b,cS,L,cT,cU,cV,J,N,cW int32
var bf,bg,bh,p,O,cX,cY,bi,y,cZ,c0,c1,c2,q,P,c3 int32
var c,bj,bk,bl,bm,bn,bo,bp,bq,br,c4,j,bs,bt,bu,bv int32
var bw,bx,c5,k,by,bz,bA,bB,bC,bD,c6,d,bE,bF,bG,bH int32
var bI,bJ,bK,bL,bM,c7,c8,bN,z,c9,da,db,dc,dd,e,bO int32
var bP,bQ,bR,bS,bT,bU,bV,bW,de,K,Q,df,bX,bY,bZ,dg int32
var dh,r,R,di,f,b0,b1,b2,b3,b4,b5,b6,b7,b8,dj,l int32
var b9,ca,cb,cc,cd,ce,dk,n,cf,cg,ch,ci,cj,ck,dl,g int32
var cl,cm,cn,co,cp,cq,cr,cs,ct,dm,dn,cu,A,do,dp,dq int32
var dr,ds,h,cv,cw,cx,cy,cz,cA,cB,cC,cD int32
var cE,dt,du,v,S,dv,dw,dx,dy,dz,T,U,V,dA,dB,dC float64
var dD,dE,W,X,dF,dG,dH,dI,dJ,Y,Z,dK,dL,dM,dN,dO float64
var aa,ab,ac,dP,dQ,dR,dS,dT,ad,ae,dU,dV,dW,dX,dY,af float64
var ag,dZ,d0,d1,d2,d3,ah,ai,d4,d5,d6,d7,d8,aj,ak,d9 float64
var ea,eb,ec,ed,al,am,ee,ef,eg,eh,ei,an,ao,ej,ek,el float64
var em,en,ap,aq,eo,ep,eq,er,es,ar,as,et,eu,ev,ew,ex float64
var at,au,ey,ez,eA,eB,eC,eD,eE,w,av,eF,eG,eH,eI,eJ float64
var cF,aw,ax,eK,eL,eM,eN,eO,ay,az,eP,eQ,eR,eS,eT,aA float64
var aB,eU,eV,eW,eX,eY,aC,aD,aE,eZ,e0,e1,e2,e3,aF,aG float64
var e4,e5,e6,e7,e8,aH,aI,e9,fa,fb,fc,fd,aJ,aK,fe,ff float64
var fg,fh,fi,aL,aM,fj,fk,fl,fm,fn,aN,aO,fo,fp,fq,fr float64
var fs,aP,aQ,ft,fu,fv,fw,fx,aR,aS,fy,fz,fA,fB,fC,aT float64
var aU,fD,fE,fF,fG,fH,aV,aW,fI,fJ,fK,fL,fM float64
_,_,_=c2,dc,dr
B=0
cN=m.G0
i=cN-32
m.G0=i
be= *_i32(a,uint32(l0)+8)
cO=int32(*_i16(a,uint32(be)+16))
if 0<=cO{goto k
}
cR= *_i32(a,uint32(be)+8)
b=cR
l:cS= *_i32(a,uint32(l2))
L=Fn23035(m,cS)
a=m.M
cT=m.ExcPending
if cT!=0{goto c
}
if b==0{goto a
}
if L==5{goto a
}
cG= *_i64(a,uint32(b)+24)
*_i64(a,uint32(b)+24)=cG+1
cU=int32(*_u8(a,uint32(b)+32))
if cU==0{goto m
}
if L==1{goto n
}
de=0
*_u8(a,uint32(b)+33)=uint8(de)
K= *_i32(a,uint32(l2))
Q=int32(*_u16(a,uint32(K)+16))
if Q&8!=0{goto o
}
if Q&36!=0{goto p
}
if Q&18==0{w=float64(0)
goto d
}
eE=Fn22865(m,K)
a=m.M
df=m.ExcPending
if df!=0{goto c
}
w=eE
d: *_f64(a,uint32(i)+24)=w
av= *_f64(a,uint32(b))
*_f64(a,uint32(i)+16)=av
*_f64(a,uint32(i)+8)=base.F64_add(av,w)
bX=base.F64_gt(base.F64_abs(av),base.F64_abs(w))
if bX!=0{goto q
}
bY=i+24
r:eF= *_f64(a,uint32(bY))
eG= *_f64(a,uint32(b)+8)
if bX!=0{goto s
}
bZ=i+16
t:eH= *_f64(a,uint32(bZ))
eI= *_f64(a,uint32(i)+8)
*_f64(a,uint32(b)+8)=base.F64_add(eG,base.F64_add(eH,base.F64_sub(eF,eI)))
eJ= *_f64(a,uint32(i)+8)
*_f64(a,uint32(b))=eJ
a:m.G0=i+32
return
k:cP=Fn23012(m,l0,40)
a=m.M
cQ=m.ExcPending
if cQ==0{b=cP
goto l
}
c:return
f:dg=1
*_u8(a,uint32(b)+33)=uint8(dg)
G= *_i64(a,uint32(b)+16)
if uint64(G-4503599627370496)<=18437736874454810624{goto u
}
*_f64(a,uint32(b))=base.F64_convert_i64_s(G)
cF=float64(0)
v:dh=1
*_u8(a,uint32(b)+32)=uint8(dh)
*_f64(a,uint32(b)+8)=cF
r= *_i32(a,uint32(l2))
R=int32(*_u16(a,uint32(r)+16))
if R&36!=0{goto w
}
if R&8!=0{goto x
}
bc=0
if R&18==0{u=bc
goto g
}
dm= *_i32(a,uint32(r)+8)
if dm==0{u=bc
goto g
}
dn=m.G0
cu=16
A=dn-cu
m.G0=A
*_i64(a,uint32(A)+8)=0
do= *_i32(a,uint32(r)+8)
dp= *_i32(a,uint32(r)+12)
dq=int32(*_u8(a,uint32(r)+18))
dr=Fn23037(m,do,A+8,dp,dq)
a=m.M
cM= *_i64(a,uint32(A)+8)
m.G0=A+cu
u=cM
g:ds=m.G0
h=ds-32
if uint64(u-4503599627370496)<=18437736874454810624{goto y
}
aV=base.F64_convert_i64_s(u)
*_f64(a,uint32(h)+24)=aV
aW= *_f64(a,uint32(b))
*_f64(a,uint32(h)+16)=aW
*_f64(a,uint32(h)+8)=base.F64_add(aW,aV)
cB=base.F64_gt(base.F64_abs(aW),base.F64_abs(aV))
if cB!=0{goto z
}
cC=h+24
A:fI= *_f64(a,uint32(cC))
fJ= *_f64(a,uint32(b)+8)
if cB!=0{goto B
}
cD=h+16
C:fK= *_f64(a,uint32(cD))
fL= *_f64(a,uint32(h)+8)
*_f64(a,uint32(b)+8)=base.F64_add(fJ,base.F64_add(fK,base.F64_sub(fI,fL)))
fM= *_f64(a,uint32(h)+8)
*_f64(a,uint32(b))=fM
D:goto a
m:o= *_i64(a,uint32(b)+16)
if L!=1{goto E
}
p= *_i32(a,uint32(l2))
O=int32(*_u16(a,uint32(p)+16))
if O&36!=0{goto F
}
if O&8!=0{goto G
}
if O&18==0{s=B
goto b
}
cX= *_i32(a,uint32(p)+8)
if cX==0{s=B
goto b
}
cY=m.G0
bi=16
y=cY-bi
m.G0=y
*_i64(a,uint32(y)+8)=0
cZ= *_i32(a,uint32(p)+8)
c0= *_i32(a,uint32(p)+12)
c1=int32(*_u8(a,uint32(p)+18))
c2=Fn23037(m,cZ,y+8,c0,c1)
a=m.M
cJ= *_i64(a,uint32(y)+8)
m.G0=y+bi
x=cJ
h:if x<0{D=x
goto i
}
C=x
H:if o<=0{s=C
goto b
}
if uint64(C)<=uint64(o^9223372036854775807){s=C
goto b
}
goto f
E:if uint64(o-4503599627370496)<=18437736874454810624{goto I
}
*_f64(a,uint32(b))=base.F64_convert_i64_s(o)
cE=float64(0)
J:cV=1
*_u8(a,uint32(b)+32)=uint8(cV)
*_f64(a,uint32(b)+8)=cE
J= *_i32(a,uint32(l2))
N=int32(*_u16(a,uint32(J)+16))
if N&8!=0{goto K
}
if N&36!=0{goto L
}
if N&18==0{v=float64(0)
goto e
}
du=Fn22865(m,J)
a=m.M
cW=m.ExcPending
if cW!=0{goto c
}
v=du
e: *_f64(a,uint32(i)+24)=v
S= *_f64(a,uint32(b))
*_f64(a,uint32(i)+16)=S
*_f64(a,uint32(i)+8)=base.F64_add(S,v)
bf=base.F64_gt(base.F64_abs(S),base.F64_abs(v))
if bf!=0{goto M
}
bg=i+24
N:dv= *_f64(a,uint32(bg))
dw= *_f64(a,uint32(b)+8)
if bf!=0{goto O
}
bh=i+16
P:dx= *_f64(a,uint32(bh))
dy= *_f64(a,uint32(i)+8)
*_f64(a,uint32(b)+8)=base.F64_add(dw,base.F64_add(dx,base.F64_sub(dv,dy)))
dz= *_f64(a,uint32(i)+8)
*_f64(a,uint32(b))=dz
goto a
I:aX=base.I64_rem_s(o,int64(16384))
*_f64(a,uint32(b))=base.F64_convert_i64_s(o-aX)
cE=base.F64_convert_i64_s(aX)
goto J
K:dt= *_f64(a,uint32(J))
v=dt
goto e
L:cH= *_i64(a,uint32(J))
v=base.F64_convert_i64_s(cH)
goto e
M:bg=i+16
goto N
O:bh=i+24
goto P
b: *_i64(a,uint32(b)+16)=o+s
goto a
i:if 0<=o{s=D
goto b
}
if D+1< -9223372036854775807-o{goto f
}
s=D
goto b
F:cI= *_i64(a,uint32(p))
x=cI
goto h
G:T= *_f64(a,uint32(p))
if base.F64_lt(T,float64(-9.223372036854775e+18))!=0{D=int64(-9223372036854775807-1)
goto i
}
if base.F64_gt(T,float64(9.223372036854775e+18))!=0{C=9223372036854775807
goto H
}
x=base.I64_trunc_sat_f64_s(T)
goto h
n:q= *_i32(a,uint32(l2))
P=int32(*_u16(a,uint32(q)+16))
if P&36!=0{goto Q
}
if P&8!=0{goto R
}
if P&18==0{t=B
goto j
}
c7= *_i32(a,uint32(q)+8)
if c7==0{t=B
goto j
}
c8=m.G0
bN=16
z=c8-bN
m.G0=z
*_i64(a,uint32(z)+8)=0
c9= *_i32(a,uint32(q)+8)
da= *_i32(a,uint32(q)+12)
db=int32(*_u8(a,uint32(q)+18))
dc=Fn23037(m,c9,z+8,da,db)
a=m.M
cK= *_i64(a,uint32(z)+8)
m.G0=z+bN
t=cK
j:dd=m.G0
e=dd-32
if uint64(t-4503599627370496)<=18437736874454810624{goto S
}
at=base.F64_convert_i64_s(t)
*_f64(a,uint32(e)+24)=at
au= *_f64(a,uint32(b))
*_f64(a,uint32(e)+16)=au
*_f64(a,uint32(e)+8)=base.F64_add(au,at)
bU=base.F64_gt(base.F64_abs(au),base.F64_abs(at))
if bU!=0{goto T
}
bV=e+24
U:ey= *_f64(a,uint32(bV))
ez= *_f64(a,uint32(b)+8)
if bU!=0{goto V
}
bW=e+16
W:eA= *_f64(a,uint32(bW))
eB= *_f64(a,uint32(e)+8)
*_f64(a,uint32(b)+8)=base.F64_add(ez,base.F64_add(eA,base.F64_sub(ey,eB)))
eC= *_f64(a,uint32(e)+8)
*_f64(a,uint32(b))=eC
X:goto a
Q:E= *_i64(a,uint32(q))
c3=m.G0
c=c3-32
if uint64(E-4503599627370496)<=18437736874454810624{goto Y
}
Y=base.F64_convert_i64_s(E)
*_f64(a,uint32(c)+24)=Y
Z= *_f64(a,uint32(b))
*_f64(a,uint32(c)+16)=Z
*_f64(a,uint32(c)+8)=base.F64_add(Z,Y)
bp=base.F64_gt(base.F64_abs(Z),base.F64_abs(Y))
if bp!=0{goto Z
}
bq=c+24
aa:dK= *_f64(a,uint32(bq))
dL= *_f64(a,uint32(b)+8)
if bp!=0{goto ab
}
br=c+16
ac:dM= *_f64(a,uint32(br))
dN= *_f64(a,uint32(c)+8)
*_f64(a,uint32(b)+8)=base.F64_add(dL,base.F64_add(dM,base.F64_sub(dK,dN)))
dO= *_f64(a,uint32(c)+8)
*_f64(a,uint32(b))=dO
ad:goto a
Y:aY=base.I64_rem_s(E,int64(16384))
U=base.F64_convert_i64_s(E-aY)
*_f64(a,uint32(c)+24)=U
V= *_f64(a,uint32(b))
*_f64(a,uint32(c)+16)=V
*_f64(a,uint32(c)+8)=base.F64_add(V,U)
bj=base.F64_gt(base.F64_abs(V),base.F64_abs(U))
if bj!=0{goto ae
}
bk=c+24
af:dA= *_f64(a,uint32(bk))
dB= *_f64(a,uint32(b)+8)
if bj!=0{goto ag
}
bl=c+16
ah:dC= *_f64(a,uint32(bl))
dD= *_f64(a,uint32(c)+8)
*_f64(a,uint32(b)+8)=base.F64_add(dB,base.F64_add(dC,base.F64_sub(dA,dD)))
dE= *_f64(a,uint32(c)+8)
*_f64(a,uint32(b))=dE
W=base.F64_convert_i64_s(aY)
*_f64(a,uint32(c)+24)=W
X= *_f64(a,uint32(b))
*_f64(a,uint32(c)+16)=X
*_f64(a,uint32(c)+8)=base.F64_add(X,W)
bm=base.F64_gt(base.F64_abs(X),base.F64_abs(W))
if bm!=0{goto ai
}
bn=c+24
aj:dF= *_f64(a,uint32(bn))
dG= *_f64(a,uint32(b)+8)
if bm!=0{goto ak
}
bo=c+16
al:dH= *_f64(a,uint32(bo))
dI= *_f64(a,uint32(c)+8)
*_f64(a,uint32(b)+8)=base.F64_add(dG,base.F64_add(dH,base.F64_sub(dF,dI)))
dJ= *_f64(a,uint32(c)+8)
*_f64(a,uint32(b))=dJ
goto ad
ae:bk=c+16
goto af
ag:bl=c+24
goto ah
ai:bn=c+16
goto aj
ak:bo=c+24
goto al
Z:bq=c+16
goto aa
ab:br=c+24
goto ac
R:aa= *_f64(a,uint32(q))
if base.F64_lt(aa,float64(-9.223372036854775e+18))!=0{goto am
}
if base.F64_gt(aa,float64(9.223372036854775e+18))!=0{goto an
}
F=base.I64_trunc_sat_f64_s(aa)
c6=m.G0
d=c6-32
if uint64(F-4503599627370496)<=18437736874454810624{goto ao
}
an=base.F64_convert_i64_s(F)
*_f64(a,uint32(d)+24)=an
ao= *_f64(a,uint32(b))
*_f64(a,uint32(d)+16)=ao
*_f64(a,uint32(d)+8)=base.F64_add(ao,an)
bK=base.F64_gt(base.F64_abs(ao),base.F64_abs(an))
if bK!=0{goto ap
}
bL=d+24
aq:ej= *_f64(a,uint32(bL))
ek= *_f64(a,uint32(b)+8)
if bK!=0{goto ar
}
bM=d+16
as:el= *_f64(a,uint32(bM))
em= *_f64(a,uint32(d)+8)
*_f64(a,uint32(b)+8)=base.F64_add(ek,base.F64_add(el,base.F64_sub(ej,em)))
en= *_f64(a,uint32(d)+8)
*_f64(a,uint32(b))=en
at:goto a
am:aZ=int64(-9223372036854775807-1)
c4=m.G0
j=c4-32
a0=base.I64_rem_s(aZ,int64(16384))
ab=base.F64_convert_i64_s(aZ-a0)
*_f64(a,uint32(j)+24)=ab
ac= *_f64(a,uint32(b))
*_f64(a,uint32(j)+16)=ac
*_f64(a,uint32(j)+8)=base.F64_add(ac,ab)
bs=base.F64_gt(base.F64_abs(ac),base.F64_abs(ab))
if bs!=0{goto au
}
bt=j+24
av:dP= *_f64(a,uint32(bt))
dQ= *_f64(a,uint32(b)+8)
if bs!=0{goto aw
}
bu=j+16
ax:dR= *_f64(a,uint32(bu))
dS= *_f64(a,uint32(j)+8)
*_f64(a,uint32(b)+8)=base.F64_add(dQ,base.F64_add(dR,base.F64_sub(dP,dS)))
dT= *_f64(a,uint32(j)+8)
*_f64(a,uint32(b))=dT
ad=base.F64_convert_i64_s(a0)
*_f64(a,uint32(j)+24)=ad
ae= *_f64(a,uint32(b))
*_f64(a,uint32(j)+16)=ae
*_f64(a,uint32(j)+8)=base.F64_add(ae,ad)
bv=base.F64_gt(base.F64_abs(ae),base.F64_abs(ad))
if bv!=0{goto ay
}
bw=j+24
az:dU= *_f64(a,uint32(bw))
dV= *_f64(a,uint32(b)+8)
if bv!=0{goto aA
}
bx=j+16
aB:dW= *_f64(a,uint32(bx))
dX= *_f64(a,uint32(j)+8)
*_f64(a,uint32(b)+8)=base.F64_add(dV,base.F64_add(dW,base.F64_sub(dU,dX)))
dY= *_f64(a,uint32(j)+8)
*_f64(a,uint32(b))=dY
goto a
au:bt=j+16
goto av
aw:bu=j+24
goto ax
ay:bw=j+16
goto az
aA:bx=j+24
goto aB
an:a1=9223372036854775807
c5=m.G0
k=c5-32
a2=base.I64_rem_s(a1,int64(16384))
af=base.F64_convert_i64_s(a1-a2)
*_f64(a,uint32(k)+24)=af
ag= *_f64(a,uint32(b))
*_f64(a,uint32(k)+16)=ag
*_f64(a,uint32(k)+8)=base.F64_add(ag,af)
by=base.F64_gt(base.F64_abs(ag),base.F64_abs(af))
if by!=0{goto aC
}
bz=k+24
aD:dZ= *_f64(a,uint32(bz))
d0= *_f64(a,uint32(b)+8)
if by!=0{goto aE
}
bA=k+16
aF:d1= *_f64(a,uint32(bA))
d2= *_f64(a,uint32(k)+8)
*_f64(a,uint32(b)+8)=base.F64_add(d0,base.F64_add(d1,base.F64_sub(dZ,d2)))
d3= *_f64(a,uint32(k)+8)
*_f64(a,uint32(b))=d3
ah=base.F64_convert_i64_s(a2)
*_f64(a,uint32(k)+24)=ah
ai= *_f64(a,uint32(b))
*_f64(a,uint32(k)+16)=ai
*_f64(a,uint32(k)+8)=base.F64_add(ai,ah)
bB=base.F64_gt(base.F64_abs(ai),base.F64_abs(ah))
if bB!=0{goto aG
}
bC=k+24
aH:d4= *_f64(a,uint32(bC))
d5= *_f64(a,uint32(b)+8)
if bB!=0{goto aI
}
bD=k+16
aJ:d6= *_f64(a,uint32(bD))
d7= *_f64(a,uint32(k)+8)
*_f64(a,uint32(b)+8)=base.F64_add(d5,base.F64_add(d6,base.F64_sub(d4,d7)))
d8= *_f64(a,uint32(k)+8)
*_f64(a,uint32(b))=d8
goto a
aC:bz=k+16
goto aD
aE:bA=k+24
goto aF
aG:bC=k+16
goto aH
aI:bD=k+24
goto aJ
ao:a3=base.I64_rem_s(F,int64(16384))
aj=base.F64_convert_i64_s(F-a3)
*_f64(a,uint32(d)+24)=aj
ak= *_f64(a,uint32(b))
*_f64(a,uint32(d)+16)=ak
*_f64(a,uint32(d)+8)=base.F64_add(ak,aj)
bE=base.F64_gt(base.F64_abs(ak),base.F64_abs(aj))
if bE!=0{goto aK
}
bF=d+24
aL:d9= *_f64(a,uint32(bF))
ea= *_f64(a,uint32(b)+8)
if bE!=0{goto aM
}
bG=d+16
aN:eb= *_f64(a,uint32(bG))
ec= *_f64(a,uint32(d)+8)
*_f64(a,uint32(b)+8)=base.F64_add(ea,base.F64_add(eb,base.F64_sub(d9,ec)))
ed= *_f64(a,uint32(d)+8)
*_f64(a,uint32(b))=ed
al=base.F64_convert_i64_s(a3)
*_f64(a,uint32(d)+24)=al
am= *_f64(a,uint32(b))
*_f64(a,uint32(d)+16)=am
*_f64(a,uint32(d)+8)=base.F64_add(am,al)
bH=base.F64_gt(base.F64_abs(am),base.F64_abs(al))
if bH!=0{goto aO
}
bI=d+24
aP:ee= *_f64(a,uint32(bI))
ef= *_f64(a,uint32(b)+8)
if bH!=0{goto aQ
}
bJ=d+16
aR:eg= *_f64(a,uint32(bJ))
eh= *_f64(a,uint32(d)+8)
*_f64(a,uint32(b)+8)=base.F64_add(ef,base.F64_add(eg,base.F64_sub(ee,eh)))
ei= *_f64(a,uint32(d)+8)
*_f64(a,uint32(b))=ei
goto at
aK:bF=d+16
goto aL
aM:bG=d+24
goto aN
aO:bI=d+16
goto aP
aQ:bJ=d+24
goto aR
ap:bL=d+16
goto aq
ar:bM=d+24
goto as
S:a4=base.I64_rem_s(t,int64(16384))
ap=base.F64_convert_i64_s(t-a4)
*_f64(a,uint32(e)+24)=ap
aq= *_f64(a,uint32(b))
*_f64(a,uint32(e)+16)=aq
*_f64(a,uint32(e)+8)=base.F64_add(aq,ap)
bO=base.F64_gt(base.F64_abs(aq),base.F64_abs(ap))
if bO!=0{goto aS
}
bP=e+24
aT:eo= *_f64(a,uint32(bP))
ep= *_f64(a,uint32(b)+8)
if bO!=0{goto aU
}
bQ=e+16
aV:eq= *_f64(a,uint32(bQ))
er= *_f64(a,uint32(e)+8)
*_f64(a,uint32(b)+8)=base.F64_add(ep,base.F64_add(eq,base.F64_sub(eo,er)))
es= *_f64(a,uint32(e)+8)
*_f64(a,uint32(b))=es
ar=base.F64_convert_i64_s(a4)
*_f64(a,uint32(e)+24)=ar
as= *_f64(a,uint32(b))
*_f64(a,uint32(e)+16)=as
*_f64(a,uint32(e)+8)=base.F64_add(as,ar)
bR=base.F64_gt(base.F64_abs(as),base.F64_abs(ar))
if bR!=0{goto aW
}
bS=e+24
aX:et= *_f64(a,uint32(bS))
eu= *_f64(a,uint32(b)+8)
if bR!=0{goto aY
}
bT=e+16
aZ:ev= *_f64(a,uint32(bT))
ew= *_f64(a,uint32(e)+8)
*_f64(a,uint32(b)+8)=base.F64_add(eu,base.F64_add(ev,base.F64_sub(et,ew)))
ex= *_f64(a,uint32(e)+8)
*_f64(a,uint32(b))=ex
goto X
aS:bP=e+16
goto aT
aU:bQ=e+24
goto aV
aW:bS=e+16
goto aX
aY:bT=e+24
goto aZ
T:bV=e+16
goto U
V:bW=e+24
goto W
o:eD= *_f64(a,uint32(K))
w=eD
goto d
p:cL= *_i64(a,uint32(K))
w=base.F64_convert_i64_s(cL)
goto d
q:bY=i+16
goto r
s:bZ=i+24
goto t
u:a5=base.I64_rem_s(G,int64(16384))
*_f64(a,uint32(b))=base.F64_convert_i64_s(G-a5)
cF=base.F64_convert_i64_s(a5)
goto v
w:H= *_i64(a,uint32(r))
di=m.G0
f=di-32
if uint64(H-4503599627370496)<=18437736874454810624{goto a0
}
aA=base.F64_convert_i64_s(H)
*_f64(a,uint32(f)+24)=aA
aB= *_f64(a,uint32(b))
*_f64(a,uint32(f)+16)=aB
*_f64(a,uint32(f)+8)=base.F64_add(aB,aA)
b6=base.F64_gt(base.F64_abs(aB),base.F64_abs(aA))
if b6!=0{goto a1
}
b7=f+24
a2:eU= *_f64(a,uint32(b7))
eV= *_f64(a,uint32(b)+8)
if b6!=0{goto a3
}
b8=f+16
a4:eW= *_f64(a,uint32(b8))
eX= *_f64(a,uint32(f)+8)
*_f64(a,uint32(b)+8)=base.F64_add(eV,base.F64_add(eW,base.F64_sub(eU,eX)))
eY= *_f64(a,uint32(f)+8)
*_f64(a,uint32(b))=eY
a5:goto a
a0:a6=base.I64_rem_s(H,int64(16384))
aw=base.F64_convert_i64_s(H-a6)
*_f64(a,uint32(f)+24)=aw
ax= *_f64(a,uint32(b))
*_f64(a,uint32(f)+16)=ax
*_f64(a,uint32(f)+8)=base.F64_add(ax,aw)
b0=base.F64_gt(base.F64_abs(ax),base.F64_abs(aw))
if b0!=0{goto a6
}
b1=f+24
a7:eK= *_f64(a,uint32(b1))
eL= *_f64(a,uint32(b)+8)
if b0!=0{goto a8
}
b2=f+16
a9:eM= *_f64(a,uint32(b2))
eN= *_f64(a,uint32(f)+8)
*_f64(a,uint32(b)+8)=base.F64_add(eL,base.F64_add(eM,base.F64_sub(eK,eN)))
eO= *_f64(a,uint32(f)+8)
*_f64(a,uint32(b))=eO
ay=base.F64_convert_i64_s(a6)
*_f64(a,uint32(f)+24)=ay
az= *_f64(a,uint32(b))
*_f64(a,uint32(f)+16)=az
*_f64(a,uint32(f)+8)=base.F64_add(az,ay)
b3=base.F64_gt(base.F64_abs(az),base.F64_abs(ay))
if b3!=0{goto ba
}
b4=f+24
bb:eP= *_f64(a,uint32(b4))
eQ= *_f64(a,uint32(b)+8)
if b3!=0{goto bc
}
b5=f+16
bd:eR= *_f64(a,uint32(b5))
eS= *_f64(a,uint32(f)+8)
*_f64(a,uint32(b)+8)=base.F64_add(eQ,base.F64_add(eR,base.F64_sub(eP,eS)))
eT= *_f64(a,uint32(f)+8)
*_f64(a,uint32(b))=eT
goto a5
a6:b1=f+16
goto a7
a8:b2=f+24
goto a9
ba:b4=f+16
goto bb
bc:b5=f+24
goto bd
a1:b7=f+16
goto a2
a3:b8=f+24
goto a4
x:aC= *_f64(a,uint32(r))
if base.F64_lt(aC,float64(-9.223372036854775e+18))!=0{goto be
}
if base.F64_gt(aC,float64(9.223372036854775e+18))!=0{goto bf
}
I=base.I64_trunc_sat_f64_s(aC)
dl=m.G0
g=dl-32
if uint64(I-4503599627370496)<=18437736874454810624{goto bg
}
aP=base.F64_convert_i64_s(I)
*_f64(a,uint32(g)+24)=aP
aQ= *_f64(a,uint32(b))
*_f64(a,uint32(g)+16)=aQ
*_f64(a,uint32(g)+8)=base.F64_add(aQ,aP)
cr=base.F64_gt(base.F64_abs(aQ),base.F64_abs(aP))
if cr!=0{goto bh
}
cs=g+24
bi:ft= *_f64(a,uint32(cs))
fu= *_f64(a,uint32(b)+8)
if cr!=0{goto bj
}
ct=g+16
bk:fv= *_f64(a,uint32(ct))
fw= *_f64(a,uint32(g)+8)
*_f64(a,uint32(b)+8)=base.F64_add(fu,base.F64_add(fv,base.F64_sub(ft,fw)))
fx= *_f64(a,uint32(g)+8)
*_f64(a,uint32(b))=fx
bl:goto a
be:a7=int64(-9223372036854775807-1)
dj=m.G0
l=dj-32
a8=base.I64_rem_s(a7,int64(16384))
aD=base.F64_convert_i64_s(a7-a8)
*_f64(a,uint32(l)+24)=aD
aE= *_f64(a,uint32(b))
*_f64(a,uint32(l)+16)=aE
*_f64(a,uint32(l)+8)=base.F64_add(aE,aD)
b9=base.F64_gt(base.F64_abs(aE),base.F64_abs(aD))
if b9!=0{goto bm
}
ca=l+24
bn:eZ= *_f64(a,uint32(ca))
e0= *_f64(a,uint32(b)+8)
if b9!=0{goto bo
}
cb=l+16
bp:e1= *_f64(a,uint32(cb))
e2= *_f64(a,uint32(l)+8)
*_f64(a,uint32(b)+8)=base.F64_add(e0,base.F64_add(e1,base.F64_sub(eZ,e2)))
e3= *_f64(a,uint32(l)+8)
*_f64(a,uint32(b))=e3
aF=base.F64_convert_i64_s(a8)
*_f64(a,uint32(l)+24)=aF
aG= *_f64(a,uint32(b))
*_f64(a,uint32(l)+16)=aG
*_f64(a,uint32(l)+8)=base.F64_add(aG,aF)
cc=base.F64_gt(base.F64_abs(aG),base.F64_abs(aF))
if cc!=0{goto bq
}
cd=l+24
br:e4= *_f64(a,uint32(cd))
e5= *_f64(a,uint32(b)+8)
if cc!=0{goto bs
}
ce=l+16
bt:e6= *_f64(a,uint32(ce))
e7= *_f64(a,uint32(l)+8)
*_f64(a,uint32(b)+8)=base.F64_add(e5,base.F64_add(e6,base.F64_sub(e4,e7)))
e8= *_f64(a,uint32(l)+8)
*_f64(a,uint32(b))=e8
goto a
bm:ca=l+16
goto bn
bo:cb=l+24
goto bp
bq:cd=l+16
goto br
bs:ce=l+24
goto bt
bf:a9=9223372036854775807
dk=m.G0
n=dk-32
ba=base.I64_rem_s(a9,int64(16384))
aH=base.F64_convert_i64_s(a9-ba)
*_f64(a,uint32(n)+24)=aH
aI= *_f64(a,uint32(b))
*_f64(a,uint32(n)+16)=aI
*_f64(a,uint32(n)+8)=base.F64_add(aI,aH)
cf=base.F64_gt(base.F64_abs(aI),base.F64_abs(aH))
if cf!=0{goto bu
}
cg=n+24
bv:e9= *_f64(a,uint32(cg))
fa= *_f64(a,uint32(b)+8)
if cf!=0{goto bw
}
ch=n+16
bx:fb= *_f64(a,uint32(ch))
fc= *_f64(a,uint32(n)+8)
*_f64(a,uint32(b)+8)=base.F64_add(fa,base.F64_add(fb,base.F64_sub(e9,fc)))
fd= *_f64(a,uint32(n)+8)
*_f64(a,uint32(b))=fd
aJ=base.F64_convert_i64_s(ba)
*_f64(a,uint32(n)+24)=aJ
aK= *_f64(a,uint32(b))
*_f64(a,uint32(n)+16)=aK
*_f64(a,uint32(n)+8)=base.F64_add(aK,aJ)
ci=base.F64_gt(base.F64_abs(aK),base.F64_abs(aJ))
if ci!=0{goto by
}
cj=n+24
bz:fe= *_f64(a,uint32(cj))
ff= *_f64(a,uint32(b)+8)
if ci!=0{goto bA
}
ck=n+16
bB:fg= *_f64(a,uint32(ck))
fh= *_f64(a,uint32(n)+8)
*_f64(a,uint32(b)+8)=base.F64_add(ff,base.F64_add(fg,base.F64_sub(fe,fh)))
fi= *_f64(a,uint32(n)+8)
*_f64(a,uint32(b))=fi
goto a
bu:cg=n+16
goto bv
bw:ch=n+24
goto bx
by:cj=n+16
goto bz
bA:ck=n+24
goto bB
bg:bb=base.I64_rem_s(I,int64(16384))
aL=base.F64_convert_i64_s(I-bb)
*_f64(a,uint32(g)+24)=aL
aM= *_f64(a,uint32(b))
*_f64(a,uint32(g)+16)=aM
*_f64(a,uint32(g)+8)=base.F64_add(aM,aL)
cl=base.F64_gt(base.F64_abs(aM),base.F64_abs(aL))
if cl!=0{goto bC
}
cm=g+24
bD:fj= *_f64(a,uint32(cm))
fk= *_f64(a,uint32(b)+8)
if cl!=0{goto bE
}
cn=g+16
bF:fl= *_f64(a,uint32(cn))
fm= *_f64(a,uint32(g)+8)
*_f64(a,uint32(b)+8)=base.F64_add(fk,base.F64_add(fl,base.F64_sub(fj,fm)))
fn= *_f64(a,uint32(g)+8)
*_f64(a,uint32(b))=fn
aN=base.F64_convert_i64_s(bb)
*_f64(a,uint32(g)+24)=aN
aO= *_f64(a,uint32(b))
*_f64(a,uint32(g)+16)=aO
*_f64(a,uint32(g)+8)=base.F64_add(aO,aN)
co=base.F64_gt(base.F64_abs(aO),base.F64_abs(aN))
if co!=0{goto bG
}
cp=g+24
bH:fo= *_f64(a,uint32(cp))
fp= *_f64(a,uint32(b)+8)
if co!=0{goto bI
}
cq=g+16
bJ:fq= *_f64(a,uint32(cq))
fr= *_f64(a,uint32(g)+8)
*_f64(a,uint32(b)+8)=base.F64_add(fp,base.F64_add(fq,base.F64_sub(fo,fr)))
fs= *_f64(a,uint32(g)+8)
*_f64(a,uint32(b))=fs
goto bl
bC:cm=g+16
goto bD
bE:cn=g+24
goto bF
bG:cp=g+16
goto bH
bI:cq=g+24
goto bJ
bh:cs=g+16
goto bi
bj:ct=g+24
goto bk
y:bd=base.I64_rem_s(u,int64(16384))
aR=base.F64_convert_i64_s(u-bd)
*_f64(a,uint32(h)+24)=aR
aS= *_f64(a,uint32(b))
*_f64(a,uint32(h)+16)=aS
*_f64(a,uint32(h)+8)=base.F64_add(aS,aR)
cv=base.F64_gt(base.F64_abs(aS),base.F64_abs(aR))
if cv!=0{goto bK
}
cw=h+24
bL:fy= *_f64(a,uint32(cw))
fz= *_f64(a,uint32(b)+8)
if cv!=0{goto bM
}
cx=h+16
bN:fA= *_f64(a,uint32(cx))
fB= *_f64(a,uint32(h)+8)
*_f64(a,uint32(b)+8)=base.F64_add(fz,base.F64_add(fA,base.F64_sub(fy,fB)))
fC= *_f64(a,uint32(h)+8)
*_f64(a,uint32(b))=fC
aT=base.F64_convert_i64_s(bd)
*_f64(a,uint32(h)+24)=aT
aU= *_f64(a,uint32(b))
*_f64(a,uint32(h)+16)=aU
*_f64(a,uint32(h)+8)=base.F64_add(aU,aT)
cy=base.F64_gt(base.F64_abs(aU),base.F64_abs(aT))
if cy!=0{goto bO
}
cz=h+24
bP:fD= *_f64(a,uint32(cz))
fE= *_f64(a,uint32(b)+8)
if cy!=0{goto bQ
}
cA=h+16
bR:fF= *_f64(a,uint32(cA))
fG= *_f64(a,uint32(h)+8)
*_f64(a,uint32(b)+8)=base.F64_add(fE,base.F64_add(fF,base.F64_sub(fD,fG)))
fH= *_f64(a,uint32(h)+8)
*_f64(a,uint32(b))=fH
goto D
bK:cw=h+16
goto bL
bM:cx=h+24
goto bN
bO:cz=h+16
goto bP
bQ:cA=h+24
goto bR
z:cC=h+16
goto A
B:cD=h+24
goto C
}
func Fn25491(m*base.Module,l0 int32)int32{a:=m.M
var b,aL,aM,z,A,B,aN,C,aO,D,j,aP,aQ,E,F,G int32
var aR,d,aS,aT,aU,aV,aW,aX,aY,H,aZ,a0,I,a1,a2,a3 int32
var a4,a5,a6,a7,a8,J,a9,K,ba,L,bb,bc,bd,N,be,o int32
var bf,bg,O,P,bh,bi,bj,h,bk,bl,Q,R,S,bm,T,bn int32
var U,k,bo,bp,V,W,X,bq,c,Y,br,bs,bt,bu,bv,bw int32
var Z,bx,aa,by,p,bz,ab,bA,ac,bB,ad,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,ae,bL,af,bM,q,bN,ag,bO,ah,bP,ai,bQ int32
var bR,bS,bT,aj,bU,ak,al,bV,am,bW,bX,bY,g,bZ,b0,b1 int32
var i,r,b2,s,b3,t,an,l,b4,ao,b5,b6,b7,b8,b9,ca int32
var u,ap,cb,aq,ar,as,cc,at,cd,au,n,ce,cf,av,aw,ax int32
var cg,f,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs,v,ay int32
var e,ct int32
var az,cu,aA,w,aB,aC,cv,aD,cw,aE,x,aF,aG,cx,aH,cy int64
var aI,y,aJ,aK,cz int64
b= *_i32(a,uint32(l0)+328)
aL=int32(*_u8(a,uint32(b)+8))
switch aL{case 0:goto o
case 1,5:goto p
default:}
q:P= *_i32(a,uint32(l0)+1248)
if P==0{goto f
}
bh= *_i32(a,uint32(l0)+1352)
bi=m.T0[P].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto f
}
return-902
c:return 0
r:Fn37790(m,9214071,9125777,915,8874198)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:return e
p:be= *_i32(a,uint32(l0+332)+4)
o= *_i32(a,uint32(be))
if o==0{goto s
}
bf= *_i32(a,uint32(o)+16)
bg= *_i32(a,uint32(o)+12)
O=base.B2i32(bf!=bg)
t:if O==0{goto q
}
return 0
o:az=int64(*_i32(a,uint32(b)+4))
aM= *_i32(a,uint32(l0)+24)
if aM==0{goto g
}
z= *_i32(a,uint32(l0)+4)
cu= *_i64(a,uint32(l0)+16)
aA=cu^az
w=33
aB=(int64(uint64(aA)>>(uint(w)%64))^aA)* -49064778989728563
aC=(int64(uint64(aB)>>(uint(w)%64))^aB)* -4265267296055464877
A= *_i32(a,uint32(l0)+28)
B=base.I32_wrap_i64(int64(uint64(int64(uint64(aC)>>(uint(w)%64))^aC)>>(uint(base.I64_extend_i32_u(64-A))%64)))
aN= *_i32(a,uint32(z+B<<2))
if aN==0{goto g
}
C= -1
aO= *_i32(a,uint32(l0))
D=1
j=B
u:cv= *_i64(a,uint32(aO+j<<3))
if az==cv{goto v
}
E=1
F=D+E
G=(j+E)&int32(int64(C<<(uint(A)%32))^int64(C))
aR= *_i32(a,uint32(z+G<<2))
if uint32(F)<=uint32(aR){D=F
j=G
goto u
}
g:d=0
w:if d==0{goto d
}
aS=int32(*_u8(a,uint32(d)+92))
if aS&2!=0{goto d
}
aT=int32(*_u8(a,uint32(b)+69))
if aT==0{goto d
}
*_i32(a,uint32(d)+48)=0
aU=int32(*_u8(a,uint32(d)+92))
aV=aU&243
*_u8(a,uint32(d)+92)=uint8(aV)
aW=int32(*_u8(a,uint32(d)+94))
switch aW{case 0:goto h
case 1:goto x
default:}
Fn37790(m,9426600,9125777,911,8874198)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:L= *_i32(a,uint32(l0)+1248)
if L==0{goto y
}
bb= *_i32(a,uint32(l0)+1352)
bc=m.T0[L].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc!=0{goto z
}
N=0
A:return N
v:aP= *_i32(a,uint32(l0)+8)
aQ= *_i32(a,uint32(aP+j<<2))
d=aQ
goto w
h:I= *_i32(a,uint32(l0)+1248)
if I==0{goto i
}
a1= *_i32(a,uint32(l0)+1352)
a2=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{goto i
}
return-902
x:aY=int32(*_u8(a,uint32(d)+96))
H=aY&127
if 8<=uint32(H){goto r
}
Fn25467(m,l0+H<<5+72,d+4)
a=m.M
aZ=m.ExcPending
if aZ==0{a0=0
*_u8(a,uint32(d)+94)=uint8(a0)
goto h
}
a:return 0
i:a4=int32(*_u8(a,uint32(b)+9))
if a4&1==0{goto B
}
a5=int32(*_u8(a,uint32(d)+93))
a6=a5|2
*_u8(a,uint32(d)+93)=uint8(a6)
a7= *_i32(a,uint32(d))
if a7==3{goto c
}
a8=int32(*_u8(a,uint32(d)+93))
J=3
if a8&J!=J{goto c
}
a9= *_i32(a,uint32(d)+56)
K=Fn25486(m,l0,a9,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if K< -900{e=K
goto b
}
goto c
B:return 0
y:return 0
z:N= -902
goto A
s:O=0
goto t
f:h=0
bk=int32(*_u8(a,uint32(b)+8))
switch bk-1{case 0:goto C
default:e=h
goto b
case 2:goto D
case 6:goto E
case 7:}
ao= *_i32(a,uint32(b)+4)
if ao==0{goto F
}
aH=base.I64_extend_i32_s(ao)
cb= *_i32(a,uint32(l0)+24)
if cb==0{goto j
}
aq= *_i32(a,uint32(l0)+4)
cy= *_i64(a,uint32(l0)+16)
aI=cy^aH
y=33
aJ=(int64(uint64(aI)>>(uint(y)%64))^aI)* -49064778989728563
aK=(int64(uint64(aJ)>>(uint(y)%64))^aJ)* -4265267296055464877
ar= *_i32(a,uint32(l0)+28)
as=base.I32_wrap_i64(int64(uint64(int64(uint64(aK)>>(uint(y)%64))^aK)>>(uint(base.I64_extend_i32_u(64-ar))%64)))
cc= *_i32(a,uint32(aq+as<<2))
if cc==0{goto j
}
at= -1
cd= *_i32(a,uint32(l0))
au=1
n=as
G:cz= *_i64(a,uint32(cd+n<<3))
if aH==cz{goto H
}
av=1
aw=au+av
ax=(n+av)&int32(int64(at<<(uint(ar)%32))^int64(at))
cg= *_i32(a,uint32(aq+ax<<2))
if uint32(aw)<=uint32(cg){au=aw
n=ax
goto G
}
j:f=0
I:if f==0{e=h
goto b
}
ch=int32(*_u8(a,uint32(f)+92))
if ch&2!=0{e=h
goto b
}
ci=0
*_u8(a,uint32(f)+95)=uint8(ci)
cj=int32(*_u8(a,uint32(f)+93))
if cj&1!=0{e=h
goto b
}
ck=int32(*_u8(a,uint32(l0)+1604))
if ck&1!=0{goto J
}
cr=Fn25498(m,l0,f,0,1)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
v=cr
K:if v<= -901{goto L
}
ay=0
M:e=ay
goto b
E:al=int32(*_u8(a,uint32(b)+56))
if al&2!=0{goto c
}
bV=int32(*_u8(a,uint32(l0)+1624))
am=1
bW=bV|al<<(uint(am)%32)&2|4
*_u8(a,uint32(l0)+1624)=uint8(bW)
bX= *_i32(a,uint32(b)+12)
bY=m.G0
g=bY-16
m.G0=g
*_i32(a,uint32(g)+12)=am
*_i32(a,uint32(g)+8)=bX
*_i32(a,uint32(g)+4)=0
*_i32(a,uint32(g))=l0
bZ=Fn25434(m,l0,16560,g)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{goto N
}
Fn37790(m,9436193,9125777,2472,8421445)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
D:bS= *_i32(a,uint32(b)+4)
bT= *_i32(a,uint32(b)+12)
aj=Fn25486(m,l0,bS,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if aj<= -901{goto O
}
ak=0
P:return ak
C:aD=int64(*_i32(a,uint32(b)+4))
bl= *_i32(a,uint32(l0)+24)
if bl==0{goto k
}
Q= *_i32(a,uint32(l0)+4)
cw= *_i64(a,uint32(l0)+16)
aE=cw^aD
x=33
aF=(int64(uint64(aE)>>(uint(x)%64))^aE)* -49064778989728563
aG=(int64(uint64(aF)>>(uint(x)%64))^aF)* -4265267296055464877
R= *_i32(a,uint32(l0)+28)
S=base.I32_wrap_i64(int64(uint64(int64(uint64(aG)>>(uint(x)%64))^aG)>>(uint(base.I64_extend_i32_u(64-R))%64)))
bm= *_i32(a,uint32(Q+S<<2))
if bm==0{goto k
}
T= -1
bn= *_i32(a,uint32(l0))
U=1
k=S
Q:cx= *_i64(a,uint32(bn+k<<3))
if aD==cx{goto R
}
V=1
W=U+V
X=(k+V)&int32(int64(T<<(uint(R)%32))^int64(T))
bq= *_i32(a,uint32(Q+X<<2))
if uint32(W)<=uint32(bq){U=W
k=X
goto Q
}
k:c=0
S:if c==0{e=h
goto b
}
Y=int32(*_u8(a,uint32(c)+92))
if Y&2!=0{e=h
goto b
}
br= *_i32(a,uint32(b)+36)
switch br{case 0:goto T
case 1:goto l
case 2:goto U
case 3:goto e
default:}
Fn37790(m,9436744,9125777,2681,9413688)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
R:bo= *_i32(a,uint32(l0)+8)
bp= *_i32(a,uint32(bo+k<<2))
c=bp
goto S
e:bG=int32(*_u8(a,uint32(b)+9))
if bG&1!=0{goto V
}
W:bJ= *_i32(a,uint32(c))
if bJ==3{goto m
}
bK=int32(*_u8(a,uint32(c)+93))
ae=3
if bK&ae!=ae{goto m
}
bL= *_i32(a,uint32(c)+56)
af=Fn25486(m,l0,bL,0)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if af< -900{e=af
goto b
}
m:q=b+56
bN= *_i32(a,uint32(q))
ag=1
if uint32(bN-ag)<=uint32(ag){goto X
}
ah=0
Y:if ah==0{goto c
}
bP= *_i32(a,uint32(b)+4)
ai=Fn25531(m,l0,bP,q)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if-901<ai{goto c
}
e=ai
goto b
l:bF= *_i32(a,uint32(c))
if bF==3{goto e
}
*_i32(a,uint32(c))=2
goto e
U:bD=Y&252
*_u8(a,uint32(c)+92)=uint8(bD)
bE= *_i32(a,uint32(l0)+1432)
*_i32(a,uint32(l0)+1432)=bE+1
goto l
T:bs= *_i32(a,uint32(c))
if bs!=3{goto Z
}
aa:bt=int32(*_u8(a,uint32(b)+9))
if bt&1!=0{goto ab
}
ac:bw=int32(*_u8(a,uint32(c)+93))
Z=3
if bw&Z==Z{goto ad
}
ae:p=b+56
bz= *_i32(a,uint32(p))
ab=1
if uint32(bz-ab)<=uint32(ab){goto af
}
ac=0
ag:if ac==0{goto c
}
bB= *_i32(a,uint32(b)+4)
ad=Fn25531(m,l0,bB,p)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if-901<ad{goto c
}
e=ad
goto b
Z: *_i32(a,uint32(c))=1
goto aa
ab:bu=int32(*_u8(a,uint32(c)+93))
bv=bu|2
*_u8(a,uint32(c)+93)=uint8(bv)
goto ac
ad:bx= *_i32(a,uint32(c)+56)
aa=Fn25486(m,l0,bx,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if aa< -900{e=aa
goto b
}
goto ae
af:bA= *_i32(a,uint32(p)+8)
ac=base.B2i32(bA!=0)
goto ag
V:bH=int32(*_u8(a,uint32(c)+93))
bI=bH|2
*_u8(a,uint32(c)+93)=uint8(bI)
goto W
X:bO= *_i32(a,uint32(q)+8)
ah=base.B2i32(bO!=0)
goto Y
O:ak=aj
goto P
ah:if-901<l{goto c
}
e=l
goto b
N:b1= *_i32(a,uint32(g)+4)
i=b1
ai:if i==0{goto aj
}
r= *_i32(a,uint32(i)+40)
*_i32(a,uint32(i)+40)=0
b2= *_i32(a,uint32(i)+56)
s=Fn25486(m,l0,b2,7)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if-901<s{i=r
goto ai
}
if r==0{l=s
goto n
}
t=r
ak:an= *_i32(a,uint32(t)+40)
*_i32(a,uint32(t)+40)=0
if an!=0{t=an
goto ak
}
l=s
n:m.G0=g+16
goto ah
aj:l=0
goto n
F:b5=0
*_u8(a,uint32(l0)+1625)=uint8(b5)
b6=int32(*_u8(a,uint32(l0)+1604))
if b6&1!=0{goto al
}
b9=Fn25497(m,l0,0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
u=b9
am:if u<= -901{goto an
}
ap=0
ao:return ap
al:b7=Fn25496(m,l0,0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
u=b7
goto am
an:ap=u
goto ao
H:ce= *_i32(a,uint32(l0)+8)
cf= *_i32(a,uint32(ce+n<<2))
f=cf
goto I
J:cl= *_i32(a,uint32(f)+72)
cm=int32(*_u8(a,uint32(f)+95))
cn= *_i32(a,uint32(f)+56)
co= *_i32(a,uint32(f)+76)
cp=Fn25517(m,l0,f+68,f- -64,cl,cm,cn,0,co)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
v=cp
goto K
L:ay=v
goto M
}
func Fn25876(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,ad,q,ae,af,j,ag,d,ah,E,F,ai,G,aj,ak,H int32
var al,am,r,an,I,ao,b,J,K,ap,aq,ar,as,at,au,L int32
var N,O,av,aw,ax,ay,az,aA,P,h,c,Q,aB,aC,k,aD int32
var f,aE,R,s,t,l,aF,S,aG,aH,T,U,aI,aJ,aK,u int32
var V,n,W,i,aL,e,aM,X,aN,aO,v,Y,aP,w,x,aQ int32
var aR,aS,aT,y,z,aU,aV,A,o,aW,aX,p,Z,B,aY,aZ int32
var C,D,a0,a1,a2,aa,ab,a3,a4,ac,a5,a6,a7,a8 int32
_=a5
g=l2+1
ad= *_i32(a,uint32(l0)+792)
if uint32(ad)<uint32(g){goto c
}
q= *_i32(a,uint32(l0)+820)
if q!=0{goto j
}
k:j=Fn25827(m,l0,g)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if j==0{goto c
}
if g!=0{goto l
}
m: *_i32(a,uint32(l0)+824)=g
*_i32(a,uint32(l0)+820)=j
d=j
n:Fn25836(m,l0,d,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if l2==0{goto d
}
E= *_i32(a,uint32(l0)+220)
F=768
ai=int32(*_u8(a,uint32(l0)+391))
if ai&32!=0{goto o
}
G=base.B2i32(E&2048==0)
p:if G==0{goto d
}
aj= *_i32(a,uint32(l0)+416)
ak=Fn14991(m,aj,d,l2)
a=m.M
*_i32(a,uint32(l0)+416)=ak
d:H=0
al=Fn25846(m,l0,H,H)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{goto q
}
r=l2+d
an=0
*_u8(a,uint32(r))=uint8(an)
I=Fn37997(m,d)
a=m.M
if l2-I<=12{goto r
}
b=I+d
J=int32(*_i8(a,uint32(b)+1))
K=J&255
if J<0{goto s
}
as=int32(*_u8(a,uint32(b)+4))
at=int32(*_u8(a,uint32(b)+2))
au=int32(*_u8(a,uint32(b)+3))
L=as|(at<<16|K<<24|au<<8)
t:N=int32(*_i8(a,uint32(b)+5))
O=N&255
if N<0{goto u
}
ay=int32(*_u8(a,uint32(b)+8))
az=int32(*_u8(a,uint32(b)+6))
aA=int32(*_u8(a,uint32(b)+7))
P=ay|(az<<16|O<<24|aA<<8)
v:h=int32(*_u8(a,uint32(b)+9))
c=int32(*_u8(a,uint32(b)+10))
if base.B2i32(h==0)&base.B2i32(c!=2)!=0{goto e
}
Q=1
if base.B2i32(c!=3)&base.B2i32(uint32((h-Q)&255)<=uint32(Q))!=0{goto e
}
if h!=3{goto f
}
if c==4{goto f
}
e:Fn25816(m,l0,8478336)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
return 0
w:Fn25816(m,l0,8402340)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
return 0
c:a5=Fn25846(m,l0,l2,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn25816(m,l0,8402340)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
return 0
j:ae= *_i32(a,uint32(l0)+824)
if uint32(g)<=uint32(ae){d=q
goto n
}
*_i64(a,uint32(l0)+820)=0
Fn25824(m,l0,q)
a=m.M
af=m.ExcPending
if af==0{goto k
}
a:return 0
l:base.MemoryFill(m,j,int32(0),g)
goto m
o:G=base.B2i32(E&F!=F)
goto p
q:ac=0
x:return ac
r:Fn25816(m,l0,9018971)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return 0
s:ap=int32(*_u8(a,uint32(b)+2))
aq=int32(*_u8(a,uint32(b)+4))
ar=int32(*_u8(a,uint32(b)+3))
L=0-(ap*2147418112-(aq|(ar<<8|K<<24)))&2147483647
goto t
u:av=int32(*_u8(a,uint32(b)+6))
aw=int32(*_u8(a,uint32(b)+8))
ax=int32(*_u8(a,uint32(b)+7))
P=0-(av*2147418112-(aw|(ax<<8|O<<24)))&2147483647
goto v
f:if 4<=uint32(h){goto y
}
z:k=b+11
aD=Fn37997(m,k)
a=m.M
f=Fn25829(m,l0,c<<2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if f==0{goto w
}
if c!=0{goto A
}
B:if l0==0{goto b
}
if l1==0{goto b
}
if d==0{goto b
}
if k==0{goto b
}
U=0
if base.B2i32(f==U)&base.B2i32(U<c)!=0{goto b
}
aI=Fn37997(m,d)
a=m.M
if 4<=uint32(h){goto C
}
if uint32(c)<=255{goto D
}
Fn25817(m,l0,8478360)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:Fn25824(m,l0,f)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ac=3
goto x
y:Fn25816(m,l0,8919504)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto z
A:R=b+aD+11
s=0
E:t=R+1
*_i32(a,uint32(f+s<<2))=t
if uint32(t)<=uint32(r){goto F
}
G:Fn25824(m,l0,f)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn25816(m,l0,9146667)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return 0
H:T=s+1
if T!=c{R=l
s=T
goto E
}
goto B
F:l=t
I:aF=int32(*_u8(a,uint32(l)))
if aF==0{goto H
}
S=l+1
if uint32(S)<=uint32(r){l=S
goto I
}
goto G
C:Fn25817(m,l0,8919531)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
g:w=aI+1
x=Fn25829(m,l0,w)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l1)+176)=x
if x==0{goto J
}
if w!=0{goto K
}
L: *_u8(a,uint32(l1)+197)=uint8(c)
*_u8(a,uint32(l1)+196)=uint8(h)
*_i32(a,uint32(l1)+184)=P
*_i32(a,uint32(l1)+180)=L
aS= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=aS|128
aT=Fn37997(m,k)
a=m.M
y=aT+1
z=Fn25829(m,l0,y)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l1)+188)=z
if z==0{goto M
}
if y!=0{goto N
}
O:A=c<<2+4
o=Fn25829(m,l0,A)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l1)+192)=o
if o==0{goto P
}
if A!=0{goto Q
}
R:if c!=0{goto S
}
T:a3= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=a3|1024
goto b
U:u=f
V=c
V:n= *_i32(a,uint32(u))
if n==0{goto h
}
W=Fn37997(m,n)
a=m.M
i=0
aL=m.G0
e=aL-16
m.G0=e
*_i32(a,uint32(e)+12)=i
*_i32(a,uint32(e)+8)=i
aM=Fn25798(m,n,W,e+12,e+8)
a=m.M
if aM==i{v=i
goto i
}
X= *_i32(a,uint32(e)+8)
if W!=X{goto W
}
X:aO= *_i32(a,uint32(e)+12)
v=aO
i:m.G0=e+16
if v==0{goto h
}
Y=V-1
if Y!=0{u=u+4
V=Y
goto V
}
goto g
D:if c==0{goto g
}
goto U
Y:Fn25817(m,l0,8660097)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
h:goto Y
W:aN=int32(*_u8(a,uint32(n+X)))
if aN!=0{v=i
goto i
}
goto X
J:Fn25817(m,l0,8902436)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
K:base.MemoryCopy(m,x,d,w)
goto L
M:Fn25808(m,l0,8540640)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
N:base.MemoryCopy(m,z,k,y)
goto O
P:Fn25808(m,l0,8569993)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
Q:base.MemoryFill(m,o,int32(0),A)
goto R
S:p=f
Z=c
B=o
Z:aY= *_i32(a,uint32(p))
aZ=Fn37997(m,aY)
a=m.M
C=aZ+1
D=Fn25829(m,l0,C)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(B))=D
if D==0{goto aa
}
if C!=0{goto ab
}
ac:aa=4
ab=Z-1
if ab!=0{p=p+aa
Z=ab
B=B+aa
goto Z
}
goto T
aa:Fn25808(m,l0,8660058)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
ab:a2= *_i32(a,uint32(p))
base.MemoryCopy(m,D,a2,C)
goto ac
}
func Fn26224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var D,E,F,G,aD,j,b,r,H,I,aE,J,aF,K,k,c int32
var L,N,O,l,e,P,Q,R,S,n,f,T,U,V,W,X int32
var d,Y,s,g,Z,aa,ab,t,h,u,v,o,p,aG,aH,aI int32
var ac,ad,ae,w,aJ,af,aK,aL,aM,ag,ah,aN,ai,aj,ak,x int32
var al,am,an,ao,ap,aq,aO,aP,y,ar,as,at,q,z,A,i int32
var B,au,aQ,C,av,aw,ax,aR int32
var ay,aS,aT,az,aU,aA,aB,aV,aW,aX,aC int64
D=int32(*_i16(a,uint32(l0)+24))
E=int32(*_i16(a,uint32(l0)+26))
F=int32(*_i16(a,uint32(l0)+28))
G=int32(*_i16(a,uint32(l0)+30))
aD=m.G0
j=aD-480
m.G0=j
b= *_i32(a,uint32(l13)+12)
r=1
H=l2-r
I=l3-r
aE= *_i32(a,uint32(l13)+24)
if aE!=0{J= *_i32(a,uint32(l13)+16)
K=J
k=J
}else{aF= *_i32(a,uint32(l13)+16)
K=aF
k=14-b
}
c=1
L=r<<(uint(k)%32)>>(uint(c)%32)
N=2
O=14-(K+b)
l=l9
e=l7
for{if e<l9+l7{P=8
if P<=l{Q=P
}else{Q=l
}
R=Q-4
if R<= -4{S= -4
}else{S=R
}
ay=base.I64_extend_i32_s((e+4)<<(uint(l12)%32))
n=l8
f=l6
for{if l6+l8<=f{break
}
U=8
if U<=n{V=U
}else{V=n
}
W=V-4
if W<= -4{X= -4
}else{X=W
}
aS=int64(*_i32(a,uint32(l0)))
aT=int64(*_i32(a,uint32(l0)+12))
az=base.I64_extend_i32_s((f+4)<<(uint(l11)%32))
aU=int64(*_i32(a,uint32(l0)+8))
aA=(aS+(aT*ay+az*aU))>>(uint(base.I64_extend_i32_u(l11))%64)
aB=16
aV=int64(*_i32(a,uint32(l0)+4))
aW=int64(*_i32(a,uint32(l0)+20))
aX=int64(*_i32(a,uint32(l0)+16))
aC=(aV+(aW*ay+aX*az))>>(uint(base.I64_extend_i32_u(l12))%64)
d= -7
for{if d==8{break
}
y=base.I32_wrap_i64(int64(uint64(aC)>>(uint(aB)%64)))+d
if y<I{ar=y
}else{ar=I
}
as=0
if as<=y{at=ar
}else{at=as
}
q= -4
z=base.I32_wrap_i64(int64(uint64(aA)>>(uint(aB)%64)))-7
A=(d+4)*E+(base.I32_wrap_i64(aA)&65532-(D+E)<<(uint(N)%32))&-64
for{if q==4{break
}
i=0
B=16384
for{if i==8{break
}
aQ=int32(*_i8(a,uint32(i+((A+512)>>10<<3+24789408))))
C=i+z
if C<H{av=C
}else{av=H
}
aw=0
if aw<=C{ax=av
}else{ax=aw
}
aR=int32(*_u8(a,uint32(l1+at*l4+ax)))
i=i+1
B=aQ*aR+B
continue
break
}
*_i32(a,uint32(j+d<<5+q<<2+240))=(B+c<<(uint(b)%32)>>(uint(c)%32))>>(uint(b)%32)
au=1
q=q+au
z=z+au
A=A+D
continue
break
}
d=d+1
continue
break
}
Y=f-l6
s=j
g= -4
for{if g==S{break
}
aa=g+(e+(4-l7))
ab=aa*l10
t=s
h= -4
u=(g+4)*G+(base.I32_wrap_i64(aC)&65532-(F+G)<<(uint(N)%32))&-64
for{if h==X{break
}
v=t
o=0
p=c<<(uint(22-b)%32)
for{if o==8{break
}
aO= *_i32(a,uint32(v))
aP=int32(*_i8(a,uint32(o+((u+512)>>10<<3+24789408))))
v=v+32
o=o+1
p=aO*aP+p
continue
break
}
aG= *_i32(a,uint32(l13)+24)
if aG!=0{aH= *_i32(a,uint32(l13)+4)
aI= *_i32(a,uint32(l13)+8)
ac=1
ad=h+(Y+4)
ae=aH+aI*aa<<(uint(ac)%32)+ad<<(uint(ac)%32)
w=(p+L)>>(uint(k)%32)
aJ= *_i32(a,uint32(l13))
if aJ!=0{af=int32(*_u16(a,uint32(ae)))
aK= *_i32(a,uint32(l13)+28)
if aK!=0{aL= *_i32(a,uint32(l13)+36)
aM= *_i32(a,uint32(l13)+32)
ag=(aL*w+aM*af)>>4
}else{ag=(w+af)>>1
}
ah= -1
aN= *_i32(a,uint32(l13)+16)
ai=aN+b
aj=int32(int64(int32(int64(ag+c<<(uint(O)%32)>>(uint(c)%32))+int64(ah<<(uint(22-ai)%32))))+int64(ah<<(uint(21-ai)%32)))>>(uint(O)%32)
ak=0
if ak<aj{x=aj
}else{x=ak
}
if 255<=x{al=255
}else{al=x
}
*_u8(a,uint32(l5+ab+ad))=uint8(al)
}else{*_u16(a,uint32(ae))=uint16(w)
}
}else{am=384
an=(p+L)>>(uint(k)%32)
if an<=am{ao=am
}else{ao=an
}
ap=ao-384
if 255<=uint32(ap){aq=255
}else{aq=ap
}
*_u8(a,uint32(l5+Y+ab+h+4))=uint8(aq)
}
t=t+4
h=h+1
u=u+F
continue
break
}
s=s+32
g=g+1
continue
break
}
Z=8
n=n-Z
f=f+Z
continue
break
}
T=8
l=l-T
e=e+T
continue
}
break
break
}
m.G0=j+480
return
}
func Fn29479(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var h,a8,b,a9,c,N,ba,bb,r,bc,i,O,P,bd,j,be int32
var bf,ai,bg,aj,ak,k,s,t,u,v,d,al,w,x,bh,y int32
var bi,l,z,bj,am,A,e,B,C,an,bk,bl,bm,ao,ap,aq int32
var ar,n,Q,R,S,bn,bo,bp,as,at,au,f,D,E,F,G int32
var H,T,U,av,bq,br,bs,aw,ax,ay,bt,bu,bv,V,W,X int32
var Y,Z,aa,bw,ab,bx,ac,by,o,az,I,aA,bz,p,bA,aB int32
var bB,aC,aD,aE,aF,bC,aG,aH,bD,aI,bE,bF,bG,bH,bI,bJ int32
var bK,J,aJ,bL,aK,bM,aL,bN,aM,aN,bO,bP,ad,bQ,bR,aO int32
var aP,bS,bT,aQ,bU,aR,bV,bW,bX,ae,af,bY int32
var ag,bZ,b0,b1,q,aS,aT,K,aU,aV,g,L,aW,aX,aY,ah int64
var b2,b3,b4,aZ,a0,b5,a1,b6,a2,b7,b8,b9 int64
var a3,a4,a5,a6,a7 float64
h=0
a8=m.G0
b=a8-80
m.G0=b
a9= *_i32(a,uint32(l2)+28)
c=a9+l1<<6
N= *_i32(a,uint32(l2)+12)
ag=int64(*_i32(a,uint32(N)+uint32(_consts[91])))
ba=int32(*_u8(a,uint32(l2)+80))
if ba!=0{goto e
}
bb= *_i32(a,uint32(l2)+8)
r= *_i32(a,uint32(bb)+uint32(_consts[92]))
bc= *_i32(a,uint32(l2)+44)
i= *_i32(a,uint32(l2)+48)
O= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(l2)+36)
j= *_i32(a,uint32(l2)+40)
be= *_i32(a,uint32(l2)+16)
if be<=0{goto f
}
bf= *_i32(a,uint32(r)+100)
ai=0
bg= *_i32(a,uint32(r)+96)
aj=base.B2i32(bf!=ai)
ak=base.B2i32(bg!=ai)
g:k= *_i32(a,uint32(r)+72)
s=int32(*_u8(a,uint32(r)+76))
t=P+(bc+i*O)
u=P+(bd+j*O)
v=l3+646352
d=c+32
al=64
w=int32(uint32(al)>>(uint(aj)%32))
x=int32(uint32(al)>>(uint(ak)%32))
bh= *_i32(a,uint32(l0)+12)
y=bh-O
bi= *_i32(a,uint32(l0)+4)
l=bi-P
z=(l+7)&-8+8
bj= *_i32(a,uint32(l2)+32)
am= *_i32(a,uint32(bj)+36)
if am!=0{goto h
}
ar=0
n=ar
Q=ar
K= -1
R=h
S=h
i:if n==16{Y=Q
Z=R
aa=S
goto b
}
Fn29480(m,u,l,y,j,t,i,s,k,x,w,n,l3,v,z,b,b+72,l5)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aU= *_i64(a,uint32(b)+72)
if base.B2i32(K!= -1)&base.B2i32(K<=aU)==0{goto j
}
as=Q
aV=K
at=R
au=S
k:n=n+1
Q=as
K=aV
R=at
S=au
goto i
c:m.G0=b+80
return
e: *_i32(a,uint32(c)+48)=0
*_i64(a,uint32(l2)+72)=9223372036854775807
bZ= *_i64(a,uint32(l2)+136)
*_i64(a,uint32(l2)+136)=bZ+ag
b0= *_i64(a,uint32(l2)+104)
b1= *_i64(a,uint32(l2)+56)
*_i64(a,uint32(l2)+104)=b0+b1
goto c
f:aj=h
ak=0
goto g
b: *_i32(a,uint32(c)+40)=Z
*_i32(a,uint32(c)+36)=aa
*_i32(a,uint32(c)+32)=Y
*_i32(a,uint32(b))=2
b2= *_i64(a,uint32(d))
*_i64(a,uint32(b)+48)=b2
bw= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+56)=bw
ab=0
bx=m.G0
ac=bx-4704
m.G0=ac
by= *_i32(a,uint32(l2)+24)
o= *_i32(a,uint32(l2)+8)
az= *_i32(a,uint32(o)+216)
I= *_i32(a,uint32(o)+uint32(_consts[92]))
aA=int32(*_u8(a,uint32(I)+76))
bz= *_i32(a,uint32(I)+72)
p= *_i32(a,uint32(l2)+16)
if ab<p{goto l
}
aC=ab
aD=ab
m:aE=2
aF=p<<(uint(aE)%32)
bC= *_i32(a,uint32(az+aF+1268))
aG=0
aH=base.B2i32(aG<p)<<(uint(aE)%32)
bD= *_i32(a,uint32(az+aH)+1260)
aI= *_i32(a,uint32(l2)+4)
bE= *_i32(a,uint32(aI+aF+40))
bF= *_i32(a,uint32(aH+aI)+32)
bG= *_i32(a,uint32(o)+uint32(_consts[93]))
bH= *_i32(a,uint32(o)+44)
Fn26193(m,l0,b,o+p*44+13880,ac,by,aC,aD,aA,bz,bC,bD,bE,bF,bG,aG,bH)
a=m.M
bI= *_i32(a,uint32(l2))
bJ= *_i32(a,uint32(l2)+4)
b3=Fn29472(m,l0,bI,bJ,p,aA)
a=m.M
m.G0=ac+4704
*_i64(a,uint32(l2)+72)=b3
bK= *_i32(a,uint32(N)+uint32(_consts[94]))
J=l2+192
aJ=4
bL= *_i32(a,uint32(d))
aK=bL<<(uint(aJ)%32)
bM= *_i32(a,uint32(aK)+uint32(_consts[95]))
if 0<bM{goto n
}
ad=aJ
o:bQ= *_i32(a,uint32(aK)+uint32(_consts[96]))
if 0<bQ{goto p
}
aQ=ad
q:b4= *_i64(a,uint32(l2)+56)
aZ=base.I64_extend_i32_u(k<<1-16)
a3=float64(128)
a0=4
bU= *_i32(a,uint32(N)+uint32(_consts[97]))
a4=base.F64_convert_i32_s(bU)
a5=float64(0.001953125)
b5= *_i64(a,uint32(l2)+72)
aR=9
a1=base.I64_extend_i32_s(bK+aQ<<(uint(aR)%32))
a6=base.F64_add(base.F64_mul(base.F64_convert_i64_s(b5>>(uint(aZ)%64)),a3),base.F64_mul(base.F64_mul(a4,base.F64_convert_i64_s(a1>>(uint(a0)%64))),a5))
bV= *_i32(a,uint32(c)+32)
if bV<=aR{goto r
}
a7=a6
s:ae=base.F64_lt(a7,base.F64_add(base.F64_mul(base.F64_convert_i64_s(b4>>(uint(aZ)%64)),a3),base.F64_mul(base.F64_mul(base.F64_convert_i64_s(ag>>(uint(a0)%64)),a4),a5)))
if ae!=0{goto t
}
af=0
u: *_i32(a,uint32(c)+48)=af
b6= *_i64(a,uint32(l2)+136)
if ae!=0{goto v
}
a2=ag
w: *_i64(a,uint32(l2)+136)=b6+a2
b7= *_i64(a,uint32(l2)+104)
b8= *_i64(a,uint32(l2+56+af<<3))
*_i64(a,uint32(l2)+104)=b7+b8
if ae==0{goto c
}
bY= *_i32(a,uint32(d)+8)
*_i32(a,uint32(J)+8)=bY
b9= *_i64(a,uint32(d))
*_i64(a,uint32(J))=b9
goto c
x:if 1<am{Y=e
Z=B
aa=C
goto b
}
f=e-1
D=e
g=q
E=B
F=C
y:if e+2<=f{goto z
}
if 9<uint32(f){V=D
ah=g
W=E
X=F
goto d
}
Fn29480(m,u,l,y,j,t,i,s,k,x,w,f,l3,v,z,b,b+72,l5)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aY= *_i64(a,uint32(b)+72)
if base.B2i32(g!= -1)&base.B2i32(g<=aY)!=0{V=D
ah=g
W=E
X=F
goto d
}
bu= *_i32(a,uint32(b)+4)
bv= *_i32(a,uint32(b))
V=f
ah=aY
W=bu
X=bv
d:f=f+2
D=V
g=ah
E=W
F=X
goto y
h:A= -16
e=0
q= -1
B=h
C=h
A:if A==0{goto x
}
an= *_i32(a,uint32(A)+uint32(_consts[98]))
Fn29480(m,u,l,y,j,t,i,s,k,x,w,an,l3,v,z,b,b+72,l5)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
aS= *_i64(a,uint32(b)+72)
if base.B2i32(q!= -1)&base.B2i32(q<=aS)==0{goto B
}
ao=e
aT=q
ap=B
aq=C
C:A=A+4
e=ao
q=aT
B=ap
C=aq
goto A
a:return
B:bl= *_i32(a,uint32(b)+4)
bm= *_i32(a,uint32(b))
ao=an
aT=aS
ap=bl
aq=bm
goto C
j:bo= *_i32(a,uint32(b)+4)
bp= *_i32(a,uint32(b))
as=n
aV=aU
at=bo
au=bp
goto k
z:G=0
H=D
L=g
T=E
U=F
D:if G==112{Y=H
Z=T
aa=U
goto b
}
av= *_i32(a,uint32(G+H<<2)+uint32(_consts[98]))
Fn29480(m,u,l,y,j,t,i,s,k,x,w,av,l3,v,z,b,b+72,l5)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
aW= *_i64(a,uint32(b)+72)
if base.B2i32(L!= -1)&base.B2i32(L<=aW)==0{goto E
}
aw=H
aX=L
ax=T
ay=U
F:G=G+56
H=aw
L=aX
T=ax
U=ay
goto D
E:br= *_i32(a,uint32(b)+4)
bs= *_i32(a,uint32(b))
aw=av
aX=aW
ax=br
ay=bs
goto F
l:bA= *_i32(a,uint32(I)+100)
aB=0
bB= *_i32(a,uint32(I)+96)
aC=base.B2i32(bB!=aB)
aD=base.B2i32(bA!=aB)
goto m
n:aL=4
bN=int32(*_u16(a,uint32(J)+4))
aM=96
aN=65535
bO=int32(*_u16(a,uint32(d)+4))
bP=Fn27488(m,128,aL,(bN+aM)&aN,(bO+aM)&aN)
a=m.M
ad=bP+aL
goto o
p:bR=int32(*_u16(a,uint32(J)+8))
aO=32
aP=65535
bS=int32(*_u16(a,uint32(d)+8))
bT=Fn27488(m,128,4,(bR+aO)&aP,(bS+aO)&aP)
a=m.M
aQ=bT+ad
goto q
r:bW= *_i32(a,uint32(l2)+32)
bX= *_i32(a,uint32(bW)+28)
a7=base.F64_mul(a6,base.F64_add(base.F64_mul(base.F64_convert_i32_s(bX),float64(0.01)),float64(1)))
goto s
t:af=2
goto u
v:a2=a1
goto w
}
func Fn30643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aK,o,aL,aM,aN,aO,B,i,c,aP,d,p,e,k,C,aQ int32
var r,aR,D,s,aS,q,aT,E,F,G,aU,aV,t,H,aW,aX int32
var u,I,J,K,aY,aZ,L,a0,a1,N,O,P,a2,a3,l,v int32
var Q,a4,a5,R,S,T,U,j,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,f,w,a6,g,ai,aj,ak,al,am,n,an int32
var x,ao,y,ap,aq,ar,as,at,au,a7,z,b,A,av,aw,h int32
var a8,a9,ax,ay,az,aA,aB,aC,ba,bb,aD,aE,bc,bd,aF,aG int32
var be,bf,aH,aI,bg,bh,aJ int32
aK=m.G0
o=aK-320
m.G0=o
aL= *_i32(a,uint32(l0)+324)
aM= *_i32(a,uint32(l0)+420)
aN= *_i32(a,uint32(aM)+124)
if aN==8{aO= *_i32(a,uint32(l0)+212)
if aO==12{B=16
}else{B=1
}
i=B
}else{i=1
}
c=aL+4096
aP= *_i32(a,uint32(l1)+80)
d=l2
p=0
for{e=p+o
k=p+aP
C=192
aQ= *_i32(a,uint32(k+C))
r=96
aR=int32(*_i16(a,uint32(d+r)))
D=aQ*(i*aR)
s= -64
aS= *_i32(a,uint32(k-s))
q=32
aT=int32(*_i16(a,uint32(d+q)))
E=aS*(i*aT)
F=(D+E)*6810
G=F+E*4209
aU= *_i32(a,uint32(k))
aV=int32(*_i16(a,uint32(d)))
t=aU*(i<<13*aV)|2048
H=128
aW= *_i32(a,uint32(k+H))
aX=int32(*_i16(a,uint32(d-s)))
u=aW*(i*aX)
I=t+u*9373
J=G+I
K=224
aY= *_i32(a,uint32(k+K))
aZ=int32(*_i16(a,uint32(d+112)))
L=aY*(i*aZ)
a0= *_i32(a,uint32(k+r))
a1=int32(*_i16(a,uint32(d+48)))
N=a0*(i*a1)
O=L+N
P=O*7791
a2= *_i32(a,uint32(k+q))
a3=int32(*_i16(a,uint32(d+16)))
l=a2*(i*a3)
v=N-L
Q=160
a4= *_i32(a,uint32(k+Q))
a5=int32(*_i16(a,uint32(d+80)))
R=a4*(i*a5)
S=R<<13
T=v*2531+S
U=P+l*11443+T
j=12
*_i32(a,uint32(e+288))=(J-U)>>(uint(j)%32)
*_i32(a,uint32(e))=(J+U)>>(uint(j)%32)
V=F+D*-17828
W=u*-3580+t
X=V+W
Y=O*4815
Z=v*-6627+S
aa=l*10323-(Y+Z)
*_i32(a,uint32(e+256))=(X-aa)>>(uint(j)%32)
*_i32(a,uint32(e+q))=(X+aa)>>(uint(j)%32)
ab=(l-(R+v))<<1
ac=(u*-11586+t)>>(uint(j)%32)
*_i32(a,uint32(e-s))=ab+ac
*_i32(a,uint32(e+K))=ac-ab
ad=l*5260-Y+Z
ae=W-V
*_i32(a,uint32(e+r))=(ad+ae)>>(uint(j)%32)
*_i32(a,uint32(e+C))=(ae-ad)>>(uint(j)%32)
af=l*1812-P+T
ag=I-G
*_i32(a,uint32(e+H))=(af+ag)>>(uint(j)%32)
*_i32(a,uint32(e+Q))=(ag-af)>>(uint(j)%32)
ah=p+4
if ah!=q{d=d+2
p=ah
continue
}
break
break
}
f=o
w=0
for{a6= *_i32(a,uint32(l3+w))
g=a6+l4<<1
ai= *_i32(a,uint32(f+28))
aj= *_i32(a,uint32(f+12))
ak=ai+aj
al=ak*7791
am=4
n= *_i32(a,uint32(f+am))
an= *_i32(a,uint32(f+20))
x=13
ao=an<<(uint(x)%32)
y=aj-ai
ap=ao+y*2531
aq=al+n*11443+ap
ar= *_i32(a,uint32(f+24))
as= *_i32(a,uint32(f+8))
at=(ar+as)*6810
au=at+as*4209
a7= *_i32(a,uint32(f))
z=a7<<(uint(x)%32)+65536
b=16
A= *_i32(a,uint32(f+b))
av=z+A*9373
aw=au+av
h=32766
a8=int32(*_u16(a,uint32(c+int32(uint32(aq+aw)>>(uint(b)%32))&h)))
*_u16(a,uint32(g))=uint16(a8)
a9=int32(*_u16(a,uint32(c+int32(uint32(aw-aq)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+18)=uint16(a9)
ax=ak*4815
ay=y*-6627+ao
az=n*10323-(ax+ay)
aA=at+ar*-17828
aB=A*-3580+z
aC=aA+aB
ba=int32(*_u16(a,uint32(c+int32(uint32(az+aC)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+2)=uint16(ba)
bb=int32(*_u16(a,uint32(c+int32(uint32(aC-az)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+16)=uint16(bb)
aD=(n-(y+an))<<(uint(x)%32)
aE=A*-11586+z
bc=int32(*_u16(a,uint32(c+int32(uint32(aD+aE)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+4)=uint16(bc)
bd=int32(*_u16(a,uint32(c+int32(uint32(aE-aD)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+14)=uint16(bd)
aF=n*5260-ax+ay
aG=aB-aA
be=int32(*_u16(a,uint32(c+int32(uint32(aF+aG)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+6)=uint16(be)
bf=int32(*_u16(a,uint32(c+int32(uint32(aG-aF)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+12)=uint16(bf)
aH=n*1812-al+ap
aI=av-au
bg=int32(*_u16(a,uint32(c+int32(uint32(aH+aI)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+8)=uint16(bg)
bh=int32(*_u16(a,uint32(c+int32(uint32(aI-aH)>>(uint(b)%32))&h)))
*_u16(a,uint32(g)+10)=uint16(bh)
aJ=w+am
if aJ!=40{f=f+32
w=aJ
continue
}
break
break
}
m.G0=o+320
return
}
func Fn30661(m*base.Module,l0 int32){a:=m.M
var o,aM,aN,aO,aP,T,aQ,f,U,V,i,p,v,aR,W,aS int32
var aT,X,aU,aV,aW,aX,w,x,Y,y,z,Z,j,q,A,aY int32
var aa,aZ,ab,a0,ac,a1,a2,a3,a4,B,C,ad,D,r,a5,E int32
var a6,ae,af,s,a7,ag,n,ah,b,a8,F,ai,aj,a9,ba,bb int32
var ak,bc,bd,be,bf,al,am,c,bg,G,an,ao,bh,bi,bj,g int32
var bk,d,ap,bl,aq,bm,bn,H,I,bo,J,h,t,ar,e,K int32
var bp,bq,br,bs,L,bt,bu,bv,bw,k,bx,by,bz,bA,bB,as int32
var bC,at,au,av,aw,N,ax,O,P,ay,az,aA,aB,aC,aD,Q int32
var R,l,aE,aF,S,aG,aH,aI,aJ,aK,u,bD,aL,bE int32
o=0
aM=m.G0
aN=m.G4
if aM-aN<65536{goto d
}
aO=m.G0
m.G0=aO-32
aP= *_i32(a,uint32(l0)+16)
if aP!=0{goto e
}
T=56
f:aQ= *_i32(a,uint32(l0+T))
f= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(f)+68)
if U!=0{goto g
}
y=o
z=o
h:Z= *_i32(a,uint32(f)+72)
if Z!=0{goto i
}
D=y
r=z
j:if r==0{goto b
}
a5= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(a5)+44)
a6= *_i32(a,uint32(f)+76)
ae=E-a6
if uint32(ae)<=uint32(E){goto k
}
af=0
l:if E!=0{goto m
}
s=D
n:if uint32(s)<uint32(D){goto o
}
n=1000000000
p:ah= *_i32(a,uint32(f)+68)
if ah!=0{goto q
}
r:am= *_i32(a,uint32(f)+72)
if am==0{goto b
}
c=am
s:bg= *_i32(a,uint32(c))
if bg==0{goto t
}
u:aL= *_i32(a,uint32(c)+44)
if aL!=0{c=aL
goto s
}
b:bE=m.G0
m.G0=bE+32
return
d:base.Wasm_trap_unreachable()
for{}
e:T=212
goto f
g:V=base.B2i32(8<aQ)
i=U
p=o
v=o
v:aR= *_i32(a,uint32(i))
if aR==0{goto w
}
w=p
x=v
x:Y= *_i32(a,uint32(i)+44)
if Y!=0{i=Y
p=w
v=x
goto v
}
y=w
z=x
goto h
w:W= *_i32(a,uint32(i)+8)
aS= *_i32(a,uint32(i)+12)
aT= *_i32(a,uint32(i)+4)
X=W*aT<<(uint(V)%32)
if uint32(p^-1)<uint32(X){goto y
}
z:w=int32(int64(p)+int64(X))
x=int32(int64(v)+int64(W*aS<<(uint(V)%32)))
goto x
y:aU= *_i32(a,uint32(l0))
*_i64(a,uint32(aU)+20)=42949673014
aV= *_i32(a,uint32(l0))
aW= *_i32(a,uint32(aV))
m.T0[aW].(func(*base.Module,int32))(m,l0)
a=m.M
aX=m.ExcPending
if aX==0{goto z
}
a:return
i:j=Z
q=y
A=z
A:aY= *_i32(a,uint32(j))
if aY==0{goto B
}
B=q
C=A
C:ad= *_i32(a,uint32(j)+44)
if ad!=0{j=ad
q=B
A=C
goto A
}
D=B
r=C
goto j
B:aa= *_i32(a,uint32(j)+8)
aZ= *_i32(a,uint32(j)+12)
ab=7
a0= *_i32(a,uint32(j)+4)
ac=a0*aa<<(uint(ab)%32)
if uint32(q^-1)<uint32(ac){goto D
}
E:B=q+ac
C=A+aa*aZ<<(uint(ab)%32)
goto C
D:a1= *_i32(a,uint32(l0))
*_i64(a,uint32(a1)+20)=47244640310
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(a2))
m.T0[a3].(func(*base.Module,int32))(m,l0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto E
k:af=ae
goto l
m:s=af
goto n
o:a7=base.I32_div_u_s(s,r)
if uint32(s)<uint32(r){goto F
}
ag=a7
G:n=ag
goto p
F:ag=1
goto G
q:b=ah
H:a8= *_i32(a,uint32(b))
if a8==0{goto I
}
J:al= *_i32(a,uint32(b)+44)
if al!=0{b=al
goto H
}
goto r
I:F= *_i32(a,uint32(b)+4)
ai=1
aj= *_i32(a,uint32(b)+12)
a9=base.I32_div_u_s(F-ai,aj)
if uint32(a9+ai)<=uint32(n){goto K
}
*_i32(a,uint32(b)+16)=aj*n
Fn30669(m,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+40)=1
bb= *_i32(a,uint32(b)+16)
ak=bb
L:bc= *_i32(a,uint32(b)+8)
bd=Fn30665(m,l0,1,bc,ak)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(b))=bd
*_i32(a,uint32(b)+36)=0
*_i64(a,uint32(b)+24)=0
bf= *_i32(a,uint32(f)+80)
*_i32(a,uint32(b)+20)=bf
goto J
K: *_i32(a,uint32(b)+16)=F
ak=F
goto L
t:G= *_i32(a,uint32(c)+4)
an=1
ao= *_i32(a,uint32(c)+12)
bh=base.I32_div_u_s(G-an,ao)
if uint32(bh+an)<=uint32(n){goto M
}
*_i32(a,uint32(c)+16)=ao*n
Fn30669(m,l0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(c)+40)=1
bj= *_i32(a,uint32(c)+16)
g=bj
N:bk= *_i32(a,uint32(c)+8)
d=bk<<7
ap=base.I32_div_u_s(int32(999999988),d)
bl= *_i32(a,uint32(l0)+4)
if 999999989<=uint32(d){goto O
}
P:if ap<g{goto Q
}
H=g
R: *_i32(a,uint32(bl)+80)=H
I=Fn30667(m,l0,1,g<<2)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if g!=0{goto S
}
T: *_i32(a,uint32(c))=I
*_i32(a,uint32(c)+36)=0
*_i64(a,uint32(c)+24)=0
bD= *_i32(a,uint32(f)+80)
*_i32(a,uint32(c)+20)=bD
goto u
M: *_i32(a,uint32(c)+16)=G
g=G
goto N
O:aq= *_i32(a,uint32(l0))
*_i32(a,uint32(aq)+20)=70
bm= *_i32(a,uint32(aq))
m.T0[bm].(func(*base.Module,int32))(m,l0)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto P
Q:H=ap
goto R
S:J=H
h=0
U:t= *_i32(a,uint32(l0)+4)
ar=g-h
if uint32(J)<uint32(ar){goto V
}
e=ar
W:K=e*d
if 1000000001<=uint32(K){goto X
}
Y:L=K|19
if 1000000001<=uint32(L){goto Z
}
aa:k=Fn38022(m,L)
a=m.M
if k==0{goto ab
}
ac:bB= *_i32(a,uint32(t)+64)
*_i32(a,uint32(k))=bB
as=0
*_i32(a,uint32(k)+8)=as
*_i32(a,uint32(k)+4)=K
bC= *_i32(a,uint32(t)+76)
*_i32(a,uint32(t)+76)=bC+L
*_i32(a,uint32(t)+64)=k
if e==as{u=h
goto c
}
at=k+12
au=at&7
if au!=0{goto ad
}
av=0
ae:aw=at+av
N=e&3
if N==0{goto af
}
ax=N+h
O=aw
P=I+h<<2
ay=N
ag: *_i32(a,uint32(P))=O
az=O+d
aA=ay-1
if aA!=0{O=az
P=P+4
ay=aA
goto ag
}
aB=az
aC=e& -4
aD=ax
Q=ax
ah:if uint32(e)<4{u=aD
goto c
}
R=aB
l=I+Q<<2
aE=0-Q
aF=aC
ai: *_i32(a,uint32(l))=R
S=4
aG=R+d
*_i32(a,uint32(l+S))=aG
aH=aG+d
*_i32(a,uint32(l+8))=aH
aI=aH+d
*_i32(a,uint32(l+12))=aI
aJ=aE-S
aK=aF-S
if aK!=0{R=aI+d
l=l+16
aE=aJ
aF=aK
goto ai
}
u=0-aJ
c:if uint32(u)<uint32(g){J=e
h=u
goto U
}
goto T
V:e=J
goto W
X:bp= *_i32(a,uint32(l0))
*_i64(a,uint32(bp)+20)=34359738422
bq= *_i32(a,uint32(l0))
br= *_i32(a,uint32(bq))
m.T0[br].(func(*base.Module,int32))(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto Y
Z:bt= *_i32(a,uint32(l0))
*_i64(a,uint32(bt)+20)=12884901942
bu= *_i32(a,uint32(l0))
bv= *_i32(a,uint32(bu))
m.T0[bv].(func(*base.Module,int32))(m,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto aa
ab:bx= *_i32(a,uint32(l0))
*_i64(a,uint32(bx)+20)=17179869238
by= *_i32(a,uint32(l0))
bz= *_i32(a,uint32(by))
m.T0[bz].(func(*base.Module,int32))(m,l0)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto ac
ad:av=8-au
goto ae
af:aB=aw
aC=e
aD=h
Q=h
goto ah
}
func Fn30717(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var am,an,ao,e,ap,v,aq,ar,as,at,w,au,av,aw,j,h int32
var x,y,ax,ay,az,aA,f,k,aB,aC,aD,aE,z,A,aF,aG int32
var B,aH,aI,C,l,n,D,aJ,aK,i,aL,o,E,aM,p,aN int32
var q,aO,aP,aQ,F,r,aR,G,aS,aT,d,H,aU,aV,I,aW int32
var aX,J,aY,aZ,K,a0,a1,L,a2,a3,N,a4,a5,O,a6,a7 int32
var P,a8,a9,Q,ba,bb,R,bc,bd,S,be,bf,T,bg,bh,U int32
var bi,bj,V,bk,bl,W,bm,bn,b,c,X,bo,Y,Z,bp,s int32
var aa,t,ab,bq,br,ac,ad,ae,u,af,bs,ag,ah,ai,bt,bu int32
var aj,bv,ak,bw,bx,al,by int32
var g int64
am=m.G0
an=m.G4
if am-an<65536{goto g
}
ao=m.G0
m.G0=ao-32
e= *_i32(a,uint32(l0)+444)
ap= *_i32(a,uint32(l0)+276)
if ap!=0{goto h
}
i:aH= *_i32(a,uint32(e)+28)
if aH== -1{goto c
}
aI= *_i32(a,uint32(l0)+356)
if aI<=0{goto c
}
C=e+32
l=0
j:n=2
D=l<<(uint(n)%32)
aJ= *_i32(a,uint32(l1+D))
aK= *_i32(a,uint32(D+(l0+360)))
i=aK<<(uint(n)%32)
aL= *_i32(a,uint32(l0+332+i))
o= *_i32(a,uint32(aL)+20)
E=e+68+o<<(uint(n)%32)
aM= *_i32(a,uint32(E))
p=i+(e+48)
aN= *_i32(a,uint32(p))
q=aM+aN
aO=Fn30722(m,l0,q)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{goto k
}
F=0
r=Fn30722(m,l0,q+1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
G=q+r+2
aS=Fn30722(m,l0,G)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{b=F
c=G
goto b
}
d= *_i32(a,uint32(E))
H=d+20
aU=Fn30722(m,l0,H)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto l
}
I=d+21
aW=Fn30722(m,l0,I)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto m
}
J=d+22
aY=Fn30722(m,l0,J)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto n
}
K=d+23
a0=Fn30722(m,l0,K)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto o
}
L=d+24
a2=Fn30722(m,l0,L)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{goto p
}
N=d+25
a4=Fn30722(m,l0,N)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{goto q
}
O=d+26
a6=Fn30722(m,l0,O)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto r
}
P=d+27
a8=Fn30722(m,l0,P)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto s
}
Q=d+28
ba=Fn30722(m,l0,Q)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto t
}
R=d+29
bc=Fn30722(m,l0,R)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto u
}
S=d+30
be=Fn30722(m,l0,S)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{goto v
}
T=d+31
bg=Fn30722(m,l0,T)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto w
}
U=d+32
bi=Fn30722(m,l0,U)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto x
}
V=d+33
bk=Fn30722(m,l0,V)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{goto y
}
W=d+34
bm=Fn30722(m,l0,W)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm!=0{goto z
}
b=16384
c=W
b:X=1
bo=int32(*_u8(a,uint32(o+(l0+228))))
if b<X<<(uint(bo)%32)>>(uint(X)%32){s=F
goto d
}
Y=r<<2
Z=1
bp=int32(*_u8(a,uint32(o+(l0+244))))
if Z<<(uint(bp)%32)>>(uint(Z)%32)<b{goto A
}
s=Y+4
d: *_i32(a,uint32(p))=s
aa=int32(uint32(b)>>1)
if aa!=0{goto B
}
u=b
C:af=i+C
bs= *_i32(a,uint32(af))
if r!=0{goto D
}
ag=u+1
E:ah=(bs+ag)&65535
*_i32(a,uint32(af))=ah
ai=ah
F:bt= *_i32(a,uint32(l0)+412)
bu=ai<<(uint(bt)%32)
*_u16(a,uint32(aJ))=uint16(bu)
aj=l+1
bv= *_i32(a,uint32(l0)+356)
if aj<bv{l=aj
goto j
}
c:al=1
G:by=m.G0
m.G0=by+32
return al
g:base.Wasm_trap_unreachable()
for{}
h:v= *_i32(a,uint32(e)+64)
if v!=0{goto H
}
aq= *_i32(a,uint32(l0)+440)
ar= *_i32(a,uint32(aq)+8)
as=m.T0[ar].(func(*base.Module,int32)int32)(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto I
}
J:aw= *_i32(a,uint32(l0)+328)
if 0<aw{goto K
}
L: *_i32(a,uint32(e)+28)= -16
*_i64(a,uint32(e)+20)=0
aG= *_i32(a,uint32(l0)+276)
B=aG
M: *_i32(a,uint32(e)+64)=B-1
goto i
H:B=v
goto M
a:return 0
I:w= *_i32(a,uint32(l0))
*_i32(a,uint32(w)+20)=24
au= *_i32(a,uint32(w))
m.T0[au].(func(*base.Module,int32))(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto J
K:j=l0+332
h=e+48
x=0
N:y= *_i32(a,uint32(j))
ax= *_i32(a,uint32(l0)+220)
if ax!=0{goto O
}
P:aA= *_i32(a,uint32(y)+20)
f= *_i32(a,uint32(e+68+aA<<2))
g=0
*_i64(a,uint32(f)+56)=g
*_i64(a,uint32(f)+48)=g
*_i64(a,uint32(f)+40)=g
*_i64(a,uint32(f)+32)=g
*_i64(a,uint32(f)+24)=g
*_i64(a,uint32(f)+16)=g
*_i64(a,uint32(f)+8)=g
*_i64(a,uint32(f))=g
k=0
*_i32(a,uint32(h))=k
*_i32(a,uint32(h-16))=k
aB= *_i32(a,uint32(l0)+220)
if aB==k{goto e
}
aC= *_i32(a,uint32(l0)+400)
if aC==0{goto f
}
e:aD= *_i32(a,uint32(y)+24)
aE= *_i32(a,uint32(e+132+aD<<2))
base.MemoryFill(m,aE,int32(0),int32(256))
f:z=4
A=x+1
aF= *_i32(a,uint32(l0)+328)
if A<aF{j=j+z
h=h+z
x=A
goto N
}
goto L
O:ay= *_i32(a,uint32(l0)+400)
if ay!=0{goto e
}
az= *_i32(a,uint32(l0)+408)
if az!=0{goto f
}
goto P
z:ak= *_i32(a,uint32(l0))
*_i32(a,uint32(ak)+20)=126
bw= *_i32(a,uint32(ak)+4)
m.T0[bw].(func(*base.Module,int32,int32))(m,l0,-1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(e)+28)= -1
al=1
goto G
k: *_i32(a,uint32(p))=0
aQ= *_i32(a,uint32(i+C))
ai=aQ
goto F
l:b=1
c=H
goto b
m:b=2
c=I
goto b
n:b=4
c=J
goto b
o:b=8
c=K
goto b
p:b=16
c=L
goto b
q:b=32
c=N
goto b
r:b=64
c=O
goto b
s:b=128
c=P
goto b
t:b=256
c=Q
goto b
u:b=512
c=R
goto b
v:b=1024
c=S
goto b
w:b=2048
c=T
goto b
x:b=4096
c=U
goto b
y:b=8192
c=V
goto b
A:s=Y+12
goto d
B:t=aa
ab=b
Q:bq=Fn30722(m,l0,c+14)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq!=0{goto R
}
ac=0
S:ad=ac|ab
ae=int32(uint32(t)>>1)
if ae!=0{t=ae
ab=ad
goto Q
}
u=ad
goto C
R:ac=t
goto S
D:ag=u^ -1
goto E
}
func Fn30751(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,aA,aB,aC,aD,bh,bi,Z,aE,aF,bj,bk,aG,aH,bl,bm int32
var bn,bo,bp,bq,aa,ab,ac,u,v,w,x,ad,ae,af,ag,y int32
var ah,ai,z,aj,ak,aI,A,B,C,D,f,aJ,E,aK,F,G int32
var H,g,aL,aM,aN,aO,aP,aQ,aR,aS,aT,h,aU,aV,aW,aX int32
var p,q,al,aY,aZ,i,a0,a1,a2,a3,j,I,J,am,K,a4 int32
var an,a5,L,N,ao,O,a6,ap,a7,k,P,Q,aq,R,a8,ar int32
var a9,S,T,as,U,ba,at,bb,au,av,aw,ax,ay,V,bc,r int32
var s,t,l,n,o,b,d,bd,be,br,bs,c,bf,bg,W,X int32
var Y,bt,az int32
e=0
aA= *_i32(a,uint32(l0)+72)
if aA!=1869968492{goto h
}
if l2!=0{goto i
}
aa=e
ab=e
j:ac=int32(*_u16(a,uint32(l0)+110))
if ac==0{A=e
B=e
C=e
D=e
goto d
}
u= *_i32(a,uint32(l0)+112)
v= *_i32(a,uint32(u)+4)
w= *_i32(a,uint32(u))
if ac==1{goto k
}
x=u+8
ad=w
ae=v
af=v
ag=w
l:y= *_i32(a,uint32(x+4))
if ae<y{goto m
}
ah=ae
n:if y<af{goto o
}
ai=af
p:z= *_i32(a,uint32(x))
if ad<z{goto q
}
aj=ad
r:if z<ag{goto s
}
ak=ag
t:aI=x+8
if uint32(aI)<uint32(u+ac<<3){x=aI
ad=aj
ae=ah
af=ai
ag=ak
goto l
}
A=aj
B=ah
C=ai
D=ak
d:f=63
aJ=ab&f
E=aJ+B&f
aK=aa&f
F=aK+A&f
G=C&f+aJ
H=D&f+aK
g=6
aL=ab>>(uint(g)%32)
aM=B>>(uint(g)%32)+aL
aN=aa>>(uint(g)%32)
aO=A>>(uint(g)%32)+aN
aP=C>>(uint(g)%32)+aL
aQ=D>>(uint(g)%32)+aN
aR=2
switch l1-aR{case 0:goto u
case 1:goto v
case 2:goto w
default:au=E
av=aR
aw=F
ax=H
ay=G
}
e:V=6
bc=63
r=ay>>(uint(V)%32)+aP
s=av
t=(aw+bc)>>(uint(V)%32)+aO
l=(au+bc)>>(uint(V)%32)+aM
n=ax>>(uint(V)%32)+aQ
b:o=l-r
b=t-n
d=1
if 16777215<t{c=d
goto a
}
if n< -16777216{c=d
goto a
}
if 65535<b{c=d
goto a
}
if 65535<o{c=d
goto a
}
if r< -16777216{c=d
goto a
}
if 16777215<l{c=d
goto a
}
bd= *_i32(a,uint32(l0)+4)
if bd==0{goto x
}
be= *_i32(a,uint32(bd)+88)
br=int32(*_u16(a,uint32(be)+12))
if br<<4<b{c=d
goto a
}
bs=int32(*_u16(a,uint32(be)+14))
c=base.B2i32(bs<<4<o)
a:switch s-1{case 0:goto y
default:W=o
X=b
Y=b
case 4:goto z
case 5:goto A
}
c: *_i32(a,uint32(l0)+104)=l
*_i32(a,uint32(l0)+100)=n
*_u8(a,uint32(l0)+94)=uint8(s)
bt=256
*_u16(a,uint32(l0)+92)=uint16(bt)
*_i32(a,uint32(l0)+80)=X
*_i32(a,uint32(l0)+84)=Y
*_i32(a,uint32(l0)+76)=W
az=c
f:return az&255
h:if aA!=1398163232{az=1
goto f
}
aB= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(aB)+20)
aD= *_i32(a,uint32(aC))
bh= *_i32(a,uint32(aD)+8)
bi=Fn37990(m,bh,8835567)
a=m.M
if bi!=0{goto B
}
aG=aC
aH=aD
C:bl= *_i32(a,uint32(aH)+20)
bm= *_i32(a,uint32(bl))
bn=m.T0[bm].(func(*base.Module,int32,int32,int32)int32)(m,aG,l0,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto D
}
az=bn
goto f
B:Z=aB+24
E:aE= *_i32(a,uint32(Z))
aF= *_i32(a,uint32(aE))
bj= *_i32(a,uint32(aF)+8)
bk=Fn37990(m,bj,8835567)
a=m.M
if bk!=0{Z=Z+4
goto E
}
aG=aE
aH=aF
goto C
D:return 0
i:bp= *_i32(a,uint32(l2)+4)
bq= *_i32(a,uint32(l2))
aa=bq
ab=bp
goto j
k:A=w
B=v
C=v
D=w
goto d
m:ah=y
goto n
o:ai=y
goto p
q:aj=z
goto r
s:ak=z
goto t
w:k= *_i32(a,uint32(l0))
P= *_i32(a,uint32(k)+180)
Q= *_i32(a,uint32(k)+188)
if Q<P{goto F
}
aq=Q
G:R= *_i32(a,uint32(k)+196)
if R<aq{goto H
}
a8=R
I:if P<Q{goto J
}
ar=Q
K:if ar<R{goto L
}
a9=R
M:S= *_i32(a,uint32(k)+184)
T= *_i32(a,uint32(k)+192)
if S<T{goto N
}
as=T
O:U= *_i32(a,uint32(k)+200)
if as<U{goto P
}
ba=U
Q:if T<S{goto R
}
at=T
S:if U<at{goto T
}
bb=U
U:au=E+a8
av=6
aw=F-ba
ax=H-bb
ay=a9+G
goto e
v:j= *_i32(a,uint32(l0))
I= *_i32(a,uint32(j)+184)
J= *_i32(a,uint32(j)+192)
if I<J{goto V
}
am=J
W:K= *_i32(a,uint32(j)+200)
if am<K{goto X
}
a4=K
Y:if J<I{goto Z
}
an=J
aa:if K<an{goto ab
}
a5=K
ac:L= *_i32(a,uint32(j)+180)
N= *_i32(a,uint32(j)+188)
if L<N{goto ad
}
ao=N
ae:O= *_i32(a,uint32(j)+196)
if ao<O{goto af
}
a6=O
ag:if N<L{goto ah
}
ap=N
ai:if O<ap{goto aj
}
a7=O
ak:au=E-a4
av=5
aw=F-a6
ax=H-a7
ay=G-a5
goto e
u:aS=H+31
aT=6
h=int32(uint32(aS)>>(uint(aT)%32))+aQ
aU=F+32
aV=int32(uint32(aU)>>(uint(aT)%32))+aO
if h!=aV{goto al
}
aW=63
aX=31
if aU&aW+aS&aW-aX<=aX{goto am
}
p=h+1
q=h
g:al=1
aY=G+31
aZ=6
i=int32(uint32(aY)>>(uint(aZ)%32))+aP
a0=E+32
a1=int32(uint32(a0)>>(uint(aZ)%32))+aM
if i!=a1{goto an
}
a2=63
a3=31
if a0&a2+aY&a2-a3<=a3{goto ao
}
r=i
s=al
t=p
l=i+1
n=q
goto b
al:p=aV
q=h
goto g
am:p=h
q=h-1
goto g
an:r=i
s=al
t=p
l=a1
n=q
goto b
ao:r=i-1
s=al
t=p
l=i
n=q
goto b
V:am=I
goto W
X:a4=am
goto Y
Z:an=I
goto aa
ab:a5=an
goto ac
ad:ao=L
goto ae
af:a6=ao
goto ag
ah:ap=L
goto ai
aj:a7=ap
goto ak
F:aq=P
goto G
H:a8=aq
goto I
J:ar=P
goto K
L:a9=ar
goto M
N:as=S
goto O
P:ba=as
goto Q
R:at=S
goto S
T:bb=at
goto U
x:c=0
goto a
A:W=o*3
X=b
Y=b
goto c
z:bf=3
bg=b*bf
W=o
X=bg
Y=(bg+bf)& -4
goto c
y:W=o
X=b
Y=(b+15)>>3& -2
goto c
}
func Fn31399(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,aE,aF,aG,G,s,aH,k,H,t,b,aI,aJ,aK,I,J int32
var K,L,N,l,O,aL,P,aM,aN,aO,Q,n,u,j,v,w int32
var R,o,S,aP,T,aQ,aR,aS,U,f,p,V,x,W,X,Y int32
var g,aT,aU,aV,Z,aa,aW,aX,q,aY,aZ,e,a0,y,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,z,ak,h,A,al,am,an,c,d int32
var ao,ap,aq,B,C,ar,as,at,au,D,av,r,E,aw,a1,ax int32
var a2 int32
var F,ay,az,aA,aB,aC,aD int64
i=0
aE=m.G0
aF=m.G4
if aE-aF<65536{goto g
}
aG=m.G0
m.G0=aG-32
G= *_i32(a,uint32(l0)+16)
if G&8==0{goto h
}
i:a2=m.G0
m.G0=a2+32
return
g:base.Wasm_trap_unreachable()
for{}
h:s=l1+l2*204+4
aH= *_i32(a,uint32(s)+200)
F=int64(*_i32(a,uint32(s)+196))
k= *_i32(a,uint32(l0))
ay=F*base.I64_extend_i32_s(k)
az=63
aA=32768
aB=16
H=aH+base.I32_wrap_i64(int64(uint64(ay+ay>>(uint(az)%64)+aA)>>(uint(aB)%64)))
t= *_i32(a,uint32(l0)+4)
aC=base.I64_extend_i32_s(t)*F
b=base.I32_wrap_i64(int64(uint64(aC+aC>>(uint(az)%64)+aA)>>(uint(aB)%64)))
if l2==0{goto j
}
aK=int32(*_u8(a,uint32(l3)+109))
if aK!=0{goto k
}
l: *_i32(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+8)=H
ax=G
m: *_i32(a,uint32(l0)+16)=ax|8
goto i
a:a1= *_i32(a,uint32(l0)+16)
ax=a1
goto m
d:g= *_i32(a,uint32(l0)+20)
if g!=0{goto n
}
e=H
o:a0=int32(*_u8(a,uint32(l3)+112))
if a0==0{c=b
d=e
goto b
}
if b<=64{goto p
}
aj=48
z= *_i32(a,uint32(s)+8)
if z<=aj{goto q
}
ak=z
r:if uint32(b-z+39)<79{goto s
}
h=b
t:if uint32(h)<=191{goto u
}
c=(h+32)&2147483584
d=e
b: *_i32(a,uint32(l0)+12)=c
ao=c+d
ap=32
aq= -64
B=(ao+ap)&aq-ao
C=(d+ap)&aq-d
ar=31
as=C>>(uint(ar)%32)
at=B>>(uint(ar)%32)
if uint32(B^at-at)<uint32(C^as-as){goto v
}
au=C
w:D=au+d
*_i32(a,uint32(l0)+8)=D
if Y==0{goto a
}
av=64
if c<av{goto x
}
r=(c+32)&2147483584
y:E=int32(uint32(r)>>1)
*_i32(a,uint32(l0)+12)=r
if r&64!=0{goto z
}
aw=(D+E+32)& -64
A: *_i32(a,uint32(l0)+8)=aw-E
goto a
k: *_i32(a,uint32(l0)+12)=b
I=int32(*_u8(a,uint32(l1)+2492))
J=2
K= *_i32(a,uint32(l1)+412)
if K==0{goto e
}
L=k+t
N= *_i32(a,uint32(l1)+2488)
l=l1+432
O=K
B:aL= *_i32(a,uint32(l-4))
P=L-aL
if P<0-N{goto e
}
aM= *_i32(a,uint32(l-8))
if L<=aM+N{goto C
}
Q=O-1
if Q!=0{l=l+32
O=Q
goto B
}
e:n=i
u=J
j=0
f:v=int32(*_u8(a,uint32(l3)+111))
w= *_i32(a,uint32(l1)+928)
if w==0{goto D
}
R= *_i32(a,uint32(l1)+2488)
o=w<<5+l1+916
S=w
E:aP= *_i32(a,uint32(o-8))
T=aP-k
if T<0-R{f=i
p=j
goto c
}
aQ= *_i32(a,uint32(o-4))
if aQ-R<=k{goto F
}
U=S-1
if U!=0{o=o-32
S=U
goto E
}
f=i
p=j
c:switch p-1{case 0:goto G
case 1:goto H
case 2:goto I
default:Y=base.B2i32(v!=0)
goto d
}
j:aI=int32(*_u8(a,uint32(l3)+108))
if aI==0{goto l
}
*_i32(a,uint32(l0)+12)=b
aJ=int32(*_u8(a,uint32(l3)+110))
Y=base.B2i32(aJ!=0)
goto d
C:if I==0{goto J
}
K:aO= *_i32(a,uint32(l))
n=aO
u=3
j=1
goto f
J:aN= *_i32(a,uint32(l1)+2484)
if aN<P{n=i
u=J
j=0
goto f
}
goto K
D:f=i
p=j
goto c
F:if I==0{goto L
}
M:aS= *_i32(a,uint32(o))
f=aS
p=u
goto c
L:aR= *_i32(a,uint32(l1)+2484)
if aR<=T{f=i
p=j
goto c
}
goto M
I: *_i32(a,uint32(l0)+8)=f
*_i32(a,uint32(l0)+12)=n-f
goto a
H: *_i32(a,uint32(l0)+8)=f
if v==0{goto a
}
W=64
if b<W{goto N
}
X=(b+32)&2147483584
O: *_i32(a,uint32(l0)+12)=X
goto a
G: *_i32(a,uint32(l0)+8)=n-b
if v==0{goto a
}
V=64
if b<V{goto P
}
x=(b+32)&2147483584
Q: *_i32(a,uint32(l0)+12)=x
*_i32(a,uint32(l0)+8)=n-x
goto a
P:x=V
goto Q
N:X=W
goto O
n:aT=int32(*_u8(a,uint32(g)+16))
if aT&8==0{goto R
}
Z=k
aa=t
S:aW= *_i32(a,uint32(g))
aX= *_i32(a,uint32(g)+4)
q=1
aD=base.I64_extend_i32_s(Z-(aW+aX>>(uint(q)%32))+aa>>(uint(q)%32))*F
aY= *_i32(a,uint32(g)+8)
aZ= *_i32(a,uint32(g)+12)
e=base.I32_wrap_i64(int64(uint64(aD+aD>>63+32768)>>16))+(aY-b>>(uint(q)%32)+aZ>>(uint(q)%32))
goto o
R:Fn31399(m,g,l1,l2,l3)
a=m.M
aU= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(l0)+4)
Z=aU
aa=aV
goto S
p:if 32<=b{goto T
}
y=(e+32)& -64
if b<=0{goto U
}
ab=b+e
ac=(ab+32)& -64
ad=y-e
ae=31
af=ad>>(uint(ae)%32)
ag=ac-ab
ah=ag>>(uint(ae)%32)
if uint32(ag^ah-ah)<uint32(ad^af-af){goto V
}
ai=y
W:c=b
d=ai
goto b
T:c=64
d=(e+int32(uint32(b)>>1))& -64
goto b
U:c=b
d=y
goto b
V:ai=ac
goto W
q:ak=aj
goto r
s:h=ak
goto t
u:A=h&63
if uint32(A)<10{c=h
d=e
goto b
}
al=h&192
if uint32(A)<=31{goto X
}
am=54
if uint32(A)<uint32(am){goto Y
}
an=h
Z:c=an
d=e
goto b
X:c=al|10
d=e
goto b
Y:an=al|am
goto Z
v:au=B
goto w
x:r=av
goto y
z:aw=(D+E)&-64|32
goto A
}
func Fn31420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var q,aa,c,ab,b,ac,r,ad,e,f,ae,s,af,a5,ag,z int32
var l,P,ah,A,ai,t,aj,B,C,ak,Q,al,am,an,u,i int32
var j,ao,ap,D,k,aq,ar,E,d,a6,F,n,as,v,G,at int32
var H,au,R,av,aw,ax,w,o,ay,p,S,g,az,a7,a8,aA int32
var aB,a9,T,U,I,V,W,h,aC,ba,bb,aD,aE,X,bc,Y int32
var J,Z,bd,aF,aG,K,x,aH,aI,aJ,L,aK,be,aL,aM,aN int32
var aO,aP,aQ,aR,bf,aS,aT,N,y,aU,aV,aW,O,aX,bg,aY int32
var aZ,a0,a1,a2,a3,a4 int32
_,_=be,bg
q=0
if l6!=0{goto i
}
aa=q
j:c=l0+aa
*_i32(a,uint32(c))=0
if l6!=0{goto k
}
ab=516
l:b=l0+ab
*_i32(a,uint32(b))=0
if 2<=uint32(l1){goto m
}
D=q
k=q
n: *_i32(a,uint32(c))=k
*_i32(a,uint32(b))=D
if 2<=uint32(l3){goto o
}
p=D
p: *_i32(a,uint32(c))=k
*_i32(a,uint32(b))=p
if k==0{goto e
}
S=k
g=c+36
q:az=g-32
switch S{case 0:goto e
case 1:goto r
default:}
aA=g-28
aB= *_i32(a,uint32(aA))
a9= *_i32(a,uint32(g))
T= *_i32(a,uint32(az))
U=a9-T
if aB<=U{goto s
}
*_i32(a,uint32(aA))=U
I=T
V=U
f: *_i32(a,uint32(g-24))=I+V
*_i32(a,uint32(g-20))=I
S=S-1
g=g+32
goto q
i:aa=1032
goto j
k:ab=1548
goto l
m:ac=l1
r=l2
ad=0
e=q
f=q
t:ae=r+2
s=ad&1
if s!=0{goto u
}
af=r
v:a5=int32(*_i16(a,uint32(af)))
if s!=0{goto w
}
ag=ae
x:z=int32(*_i16(a,uint32(ag)))
l=a5-z
if s!=0{goto y
}
P=b
z:ah=P+4
if s!=0{goto A
}
A=e
B:if A==0{u=ah
goto c
}
ai=A<<5
t=P+36
aj=A
B=ai
C:C=t-32
ak= *_i32(a,uint32(C))
if z<ak{goto D
}
if z==ak{goto E
}
am=32
an=aj-1
if an!=0{t=t+am
aj=an
B=B-am
goto C
}
u=ah+ai
c: *_i32(a,uint32(u)+4)=l
*_i32(a,uint32(u))=z
if s!=0{goto F
}
i=e+1
j=f
a:ao=1
ap=ac-2
if uint32(ao)<uint32(ap){ac=ap
r=r+4
ad=ao
e=i
f=j
goto t
}
D=i
k=j
goto n
u:af=ae
goto v
w:ag=r
goto x
y:P=c
goto z
A:A=f
goto B
D:if B==0{u=C
goto c
}
base.MemoryCopy(m,t,C,B)
u=C
goto c
E:Q=t-28
al= *_i32(a,uint32(Q))
if l<0{goto G
}
if l<=al{i=e
j=f
goto a
}
*_i32(a,uint32(Q))=l
i=e
j=f
goto a
G:if al<=l{i=e
j=f
goto a
}
*_i32(a,uint32(Q))=l
i=e
j=f
goto a
F:i=e
j=f+1
goto a
o:aq=b+4
ar=l3
E=l4
d=D
H:a6=int32(*_i16(a,uint32(E)))
F=int32(*_i16(a,uint32(E)+2))
n=a6-F
if d==0{w=aq
goto d
}
as=d<<5
v=b+36
G=as
at=0
I:H=v-32
au= *_i32(a,uint32(H))
if F<au{goto J
}
if F==au{goto K
}
aw=32
ax=at+1
if d!=ax{v=v+aw
G=G-aw
at=ax
goto I
}
w=aq+as
d: *_i32(a,uint32(w)+4)=n
*_i32(a,uint32(w))=F
o=d+1
b:ay=ar-2
if 1<uint32(ay){ar=ay
E=E+4
d=o
goto H
}
p=o
goto p
J:if G==0{w=H
goto d
}
base.MemoryCopy(m,v,H,G)
w=H
goto d
K:R=v-28
av= *_i32(a,uint32(R))
if n<0{goto L
}
if n<=av{o=d
goto b
}
*_i32(a,uint32(R))=n
o=d
goto b
L:if av<=n{o=d
goto b
}
*_i32(a,uint32(R))=n
o=d
goto b
e:if p==0{goto g
}
W=p
h=b+36
M:aC=h-32
switch W{case 0:goto g
case 1:goto N
default:}
aD=h-28
aE= *_i32(a,uint32(aD))
X= *_i32(a,uint32(aC))
bc= *_i32(a,uint32(h))
Y=X-bc
if Y<=aE{goto O
}
*_i32(a,uint32(aD))=Y
J=X
Z=Y
h: *_i32(a,uint32(h-20))=J+Z
*_i32(a,uint32(h-24))=J
W=W-1
h=h+32
goto M
r:a7= *_i32(a,uint32(g-28))
a8= *_i32(a,uint32(az))
I=a8
V=a7
goto f
s:I=T
V=aB
goto f
g:if k!=0{goto P
}
Q:if p!=0{goto R
}
S:return
N:ba= *_i32(a,uint32(h-28))
bb= *_i32(a,uint32(aC))
J=bb
Z=ba
goto h
O:J=X
Z=aE
goto h
P:bd= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=bd-l5
aF= *_i32(a,uint32(c)+12)
aG=k-1
if aG!=0{goto T
}
aQ=aF
aR=c+4
U: *_i32(a,uint32(aR)+8)=aQ+l5
goto Q
T:K=aF
x=c+44
aH=aG
V:aI=x+4
aJ= *_i32(a,uint32(aI))
L=base.I32_div_s(aJ-K,int32(2))
aK=L+K
be=base.B2i32(L<l5)
if L<l5{goto W
}
aL=K+l5
X: *_i32(a,uint32(x-32))=aL
if L<l5{goto Y
}
aM=aJ-l5
Z: *_i32(a,uint32(aI))=aM
aN= *_i32(a,uint32(x))
aO=x+32
aP=aH-1
if aP!=0{K=aN
x=aO
aH=aP
goto V
}
aQ=aN
aR=aO-40
goto U
W:aL=aK
goto X
Y:aM=aK
goto Z
R:bf= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=bf-l5
aS= *_i32(a,uint32(b)+12)
aT=p-1
if aT!=0{goto aa
}
a3=aS
a4=b+4
ab: *_i32(a,uint32(a4)+8)=a3+l5
goto S
aa:N=aS
y=b+44
aU=aT
ac:aV=y+4
aW= *_i32(a,uint32(aV))
O=base.I32_div_s(aW-N,int32(2))
aX=O+N
bg=base.B2i32(O<l5)
if O<l5{goto ad
}
aY=N+l5
ae: *_i32(a,uint32(y-32))=aY
if O<l5{goto af
}
aZ=aW-l5
ag: *_i32(a,uint32(aV))=aZ
a0= *_i32(a,uint32(y))
a1=y+32
a2=aU-1
if a2!=0{N=a0
y=a1
aU=a2
goto ac
}
a3=a0
a4=a1-40
goto ab
ad:aY=aX
goto ae
af:aZ=aX
goto ag
}
func Fn32389(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 float64,l6 int32)float64{a:=m.M
var am,an,h,w,x,ao,l,L,ap,y,aq,N,O,ar,P,as int64
var at,au,r,n,z,av int64
var aV,Q,aw,R,i,S,ax,ay,A,s,aW,T,U,aX,V,W int32
var az,t,B,X,aA,Y,aB,aC,aD,u,aE,aF,C,aG,D,Z int32
var b,aH,aa,aY,aI,v,e,E,ab,F,ac,c,o,j,ad,aJ int32
var aK,aZ,aL,aM,aN,aO,aP,p,ae,af,aQ,ag,G,f,aR,ah int32
var a0,aS,H,g,ai,I,aj,d,q,k,ak,a1,al int32
var aT,J,aU,K float64
am=0
aV=1
*_u8(a,uint32(l6))=uint8(aV)
Q= *_i32(a,uint32(l0))
aw=int32(*_u8(a,uint32(Q)))
if aw!=48{V=Q
W=aw
goto w
}
R=Q
x:i=R+1
if l3==0{goto y
}
*_i32(a,uint32(l0))=i
if l1==i{goto k
}
S=R+2
if l1==S{goto z
}
ax=int32(*_i8(a,uint32(i)))
if l3!=ax{goto A
}
ay=int32(*_i8(a,uint32(S)))
if 55<uint32(ay){goto B
}
if 9<uint32(ay-48){s=i
goto g
}
A=S
C: *_i32(a,uint32(l0))=A
if A==l1{goto k
}
s=A
g:aW=int32(*_u8(a,uint32(s)))
T=s
U=aW
D:if U&255==48{R=T
goto x
}
V=T
W=U
w:az=base.I32_extend8_s(W)
if 55<az{goto l
}
if 9<uint32(az-48){goto l
}
t=V
B=W
an=am
E:h=base.I64_extend8_s(base.I64_extend_i32_u(B))+an<<3-48
X=base.I32_wrap_i64(h>>53)
if X!=0{goto F
}
if l3==0{goto G
}
f=t+1
*_i32(a,uint32(l0))=f
aR=B&255
if 55<uint32(aR){goto m
}
if l1==f{goto m
}
ah=t+2
if ah==l1{g=f
goto d
}
a0=int32(*_i8(a,uint32(f)))
if a0!=l3{g=f
goto d
}
aS=int32(*_i8(a,uint32(ah)))
if 55<uint32(aS){g=f
goto d
}
if 9<uint32(aS-48){g=f
goto d
}
H=ah
H: *_i32(a,uint32(l0))=H
if l1==H{n=h
goto e
}
g=H
d:ai=int32(*_i8(a,uint32(g)))
if 55<ai{I=g
r=h
goto n
}
if uint32(ai-48)<10{t=g
B=ai
an=h
goto E
}
I=g
r=h
n:if l4!=0{n=r
goto e
}
if l1==I{n=r
goto e
}
aj=I
I:d=int32(*_i8(a,uint32(aj)))
if 128<=d{goto J
}
if uint32(d)<33{goto K
}
h:k=0
a:if k&1==0{K=l5
goto f
}
ak=aj+1
*_i32(a,uint32(l0))=ak
if l1!=ak{aj=ak
goto I
}
n=r
e:a1=0
*_u8(a,uint32(l6))=uint8(a1)
al=base.B2i32(n==0)
z=n
o:if l2!=0{goto L
}
av=z
M:return base.F64_convert_i64_s(av)
N:aX=0
*_u8(a,uint32(l6))=uint8(aX)
if l2!=0{goto O
}
aT=float64(0)
P:return aT
k:goto N
y:A=i
goto C
z:s=i
goto g
A:T=i
U=ax
goto D
B:s=i
goto g
O:aT=math.Float64frombits(uint64(0x8000000000000000))
goto P
f:return K
l:I=V
r=am
goto n
F:aA=1
if 2<=X{goto Q
}
u=aA
R:w=h>>(uint(base.I64_extend_i32_u(u))%64)
aE= -1
aF=base.I32_wrap_i64(h)&int32(int64(aE<<(uint(u)%32))^int64(aE))
C=t
aG=B
D=0-u
Z=1
S:if l3==0{goto T
}
b=C+1
*_i32(a,uint32(l0))=b
aH=(aG-56)&255
if uint32(aH)<248{goto p
}
if l1==b{goto p
}
aa=C+2
if aa==l1{e=b
goto c
}
aY=int32(*_i8(a,uint32(b)))
if aY!=l3{e=b
goto c
}
aI=int32(*_i8(a,uint32(aa)))
if 55<uint32(aI){e=b
goto c
}
if 9<uint32(aI-48){e=b
goto c
}
v=aa
U: *_i32(a,uint32(l0))=v
if l1!=v{e=v
goto c
}
F=v
q:if l4!=0{goto r
}
if l1==F{goto r
}
ac=F
V:c=int32(*_i8(a,uint32(ac)))
if 128<=c{goto W
}
if uint32(c)<33{goto X
}
i:j=0
b:if j&1==0{K=l5
goto f
}
ad=ac+1
*_i32(a,uint32(l0))=ad
if l1!=ad{ac=ad
goto V
}
r:aJ=1
aK=aJ<<(uint(u-aJ)%32)
if aK<aF{goto Y
}
if aK!=aF{x=w
goto s
}
x=w+base.I64_extend_i32_u(base.I32_wrap_i64(w)|(Z^-1))&1
s:aZ=0
*_u8(a,uint32(l6))=uint8(aZ)
ao=int64(uint64(x)>>53)
l=x>>(uint(ao&1)%64)
aL=base.B2i32(l==0)
aM=base.I32_wrap_i64(ao)&1
if aM==D{al=aL
z=l
goto o
}
if l==0{al=aL
z=l
goto o
}
aN=aM-D
if 9007199254740992<=uint64(l){goto Z
}
p=aN
y=l
aa:if 971<p{J=math.Float64frombits(uint64(0x7ff0000000000000))
goto t
}
if p< -1074{J=float64(0)
goto t
}
aq=y&4503599627370496
if p== -1074{goto u
}
if aq!=0{goto u
}
ae=p
N=y
ab:af=ae-1
O=N<<1
ar=N&2251799813685248
aQ=base.B2i32(ar==0)
if ae< -1072{ag=aQ
G=af
P=O
goto v
}
if ar==0{ae=af
N=O
goto ab
}
ag=aQ
G=af
P=O
v:as=base.I64_extend_i32_u(G+1075)<<52
if ag&1!=0{goto ac
}
at=as
ad:if G== -1074{goto ae
}
au=as
af:J=base.F64_reinterpret_i64(P&4503599627370495|au)
t:if l2!=0{goto ag
}
aU=J
ah:K=aU
goto f
Q:Y=X
aB=aA
ai:aC=1
aD=aB+aC
if 3<uint32(Y){Y=int32(uint32(Y)>>(uint(aC)%32))
aB=aD
goto ai
}
u=aD
goto R
aj:ag=base.B2i32(aq==0)
G=p
P=y
goto v
u:goto aj
ak:C=e
aG=E
D=D-3
Z=Z&base.B2i32(E==48)
goto S
j:F=ab
goto q
c:E=int32(*_u8(a,uint32(e)))
if 55<uint32(E){ab=e
goto j
}
if uint32(base.I32_extend8_s(E)-48)<=9{goto ak
}
ab=e
goto j
p:if 247<uint32(aH){ab=b
goto j
}
if b==l1{F=b
goto q
}
e=b
goto c
T:v=C+1
goto U
X:j=base.I32_wrap_i64(int64(base.Ui64(int64(4294983168))>>(uint(base.I64_extend_i32_u(c))%64)))
goto b
W:o=1
if c<=8191{goto al
}
switch c+ -8192{case 0,1,2,3,4,5,6,7,8,9,10,40,41,47,95:j=o
goto b
case 11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,42,43,44,45,46,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:goto i
default:}
if c==12288{j=o
goto b
}
if c!=65279{goto i
}
j=o
goto b
al:if c==160{j=o
goto b
}
if c==5760{j=o
goto b
}
if c!=6158{goto i
}
j=o
goto b
Y:x=w+1
goto s
Z:aO=aN
L=l
am:aP=aO+1
ap=int64(uint64(L)>>1)
if 18014398509481983<uint64(L){aO=aP
L=ap
goto am
}
p=aP
y=ap
goto aa
ac:at=0
goto ad
ae:au=at
goto af
ag:aU=base.F64_neg(J)
goto ah
m:if base.B2i32(l1==f)|base.B2i32(uint32(aR)<56)!=0{n=h
goto e
}
g=f
goto d
G:H=t+1
goto H
K:k=base.I32_wrap_i64(int64(base.Ui64(int64(4294983168))>>(uint(base.I64_extend_i32_u(d))%64)))
goto a
J:q=1
if d<=8191{goto an
}
switch d+ -8192{case 0,1,2,3,4,5,6,7,8,9,10,40,41,47,95:k=q
goto a
case 11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,42,43,44,45,46,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94:goto h
default:}
if d==12288{k=q
goto a
}
if d!=65279{goto h
}
k=q
goto a
an:if d==160{k=q
goto a
}
if d==5760{k=q
goto a
}
if d!=6158{goto h
}
k=q
goto a
L:if al!=0{K=math.Float64frombits(uint64(0x8000000000000000))
goto f
}
av=0-z
goto M
}
func Fn32525(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var C,ac,c,ad,D,r,ae,af,i,s,E,t,ag,g,F,G int32
var o,H,ah,I,J,K,d,e,f,L,p,q,N,O,u,ai int32
var aj,ak,al,v,w,x,P,am,an,ao,ap,aq,ar,as,Q,at int32
var y,R,S,j,au,av,z,aw,ax,ay,az,aA,aB,aC,b,k int32
var aD,T,l,aE,U,h,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,V,W,A,X,Y,aY,Z int32
var aZ,a0,B,aa,a1,a2,a3 int32
var ab,n int64
_,_,_,_=ar,aK,aQ,aS
C=0
ac=m.G0
c=ac-304
m.G0=c
ad= *_i32(a,uint32(l7))
if C<ad{goto d
}
ab=0
*_i64(a,uint32(c)+296)=ab
D=0
*_i32(a,uint32(c)+292)=D
*_u8(a,uint32(c)+256)=uint8(D)
*_i32(a,uint32(c)+252)=8
*_i64(a,uint32(c)+240)=ab
*_i32(a,uint32(c)+248)=c+260
r=Fn32464(m,l1,c+240,l7)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(r))
if af!=2{goto e
}
i= *_i32(a,uint32(r)+4)
*_i32(a,uint32(l6)+16)=i
s=i*12
if 67108863<uint32(s){goto f
}
E=i*768|4
g:t=Fn34278(m,E)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if t==0{p=C
goto b
}
*_i32(a,uint32(t))=s
g=t+4
if i==0{p=g
goto b
}
F=i*768+ -64
G=(int32(uint32(F)>>6)+1)&4
if G!=0{goto h
}
K=g
i:if uint32(F)<448{p=g
goto b
}
d=K
j:e=2
*_u16(a,uint32(d+452))=uint16(e)
f=26254004
*_i32(a,uint32(d+448))=f
*_u16(a,uint32(d+388))=uint16(e)
*_i32(a,uint32(d+384))=f
*_u16(a,uint32(d+324))=uint16(e)
*_i32(a,uint32(d+320))=f
*_u16(a,uint32(d+260))=uint16(e)
*_i32(a,uint32(d+256))=f
*_u16(a,uint32(d+196))=uint16(e)
*_i32(a,uint32(d+192))=f
*_u16(a,uint32(d+132))=uint16(e)
*_i32(a,uint32(d+128))=f
*_u16(a,uint32(d+68))=uint16(e)
*_i32(a,uint32(d- -64))=f
*_u16(a,uint32(d+4))=uint16(e)
*_i32(a,uint32(d))=f
L=d+512
if L!=g+s<<6{d=L
goto j
}
p=g
b:q= *_i32(a,uint32(l6)+20)
if q!=0{goto k
}
l: *_i32(a,uint32(l6)+20)=p
al= *_i32(a,uint32(l6)+16)
if 0<al{goto m
}
n:y=2
R= *_i32(a,uint32(l2))
if R!=0{goto o
}
S=y
p:j=Fn32264(m,l0,y,S,l7)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l7))
if av<=0{goto q
}
if j==0{goto c
}
az= *_i32(a,uint32(j))
aA= *_i32(a,uint32(az)+4)
m.T0[aA].(func(*base.Module,int32))(m,j)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c: *_i32(a,uint32(l6)+12)=l5
*_i32(a,uint32(l6)+8)=l4
aC=m.G0
b=aC-240
m.G0=b
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=2
k=b+24
aD=17
*_u8(a,uint32(k)+10)=uint8(aD)
T=0
*_u16(a,uint32(k)+8)=uint16(T)
*_i32(a,uint32(k)+4)=T
*_i32(a,uint32(k))=25849780
l=b+36
aE=17
*_u8(a,uint32(l)+10)=uint8(aE)
U=0
*_u16(a,uint32(l)+8)=uint16(U)
*_i32(a,uint32(l)+4)=U
*_i32(a,uint32(l))=25849780
h=0
*_u8(a,uint32(b)+116)=uint8(h)
*_i32(a,uint32(b)+96)= -2
aF=65533
*_u16(a,uint32(b)+84)=uint16(aF)
*_i32(a,uint32(b)+80)=4
*_i32(a,uint32(b)+72)=h
*_i32(a,uint32(b)+48)=h
n=0
*_i64(a,uint32(b)+176)=n
*_u16(a,uint32(b)+172)=uint16(h)
*_i64(a,uint32(b)+164)=n
*_i32(a,uint32(b)+140)=2
*_u8(a,uint32(b)+136)=uint8(h)
*_i64(a,uint32(b)+128)=38654705671
*_i64(a,uint32(b)+120)=n
aG=65535
*_u16(a,uint32(b)+108)=uint16(aG)
*_i64(a,uint32(b)+144)=n
*_i64(a,uint32(b)+152)=n
*_u16(a,uint32(b)+160)=uint16(h)
*_i64(a,uint32(b)+184)=12884901888
aH=Fn34399(m,b+192)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn32449(m,c,b+8,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn34397(m,aH)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn32724(m,b+168)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn32724(m,b+156)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Fn32607(m,b+144)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn32717(m,b+120)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn32298(m,l)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn32298(m,k)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
m.G0=b+240
Fn32447(m,l6+24,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn32448(m,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
r:aW= *_i32(a,uint32(c)+292)
Fn33742(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
V= *_i32(a,uint32(c)+244)
if 0<V{goto s
}
t:a1=int32(*_u8(a,uint32(c)+256))
if a1==0{goto d
}
a2= *_i32(a,uint32(c)+248)
Fn34280(m,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
d:m.G0=c+304
return
a:return
e: *_i32(a,uint32(l7))=16
goto r
f:E= -1
goto g
h:o=g
H=G
u:ah=2
*_u16(a,uint32(o+4))=uint16(ah)
*_i32(a,uint32(o))=26254004
I=o- -64
J=H-1
if J!=0{o=I
H=J
goto u
}
K=I
goto i
k:N=q-4
O= *_i32(a,uint32(N))
if O!=0{goto v
}
w:Fn33742(m,N)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto l
v:u=O<<6+q+ -64
x:ai=Fn35521(m,u)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=q{u=u+ -64
goto x
}
goto w
m:v=0
w=v
x=v
P=v
y:am= *_i32(a,uint32(l6)+20)
an= *_i32(a,uint32(r)+8)
ao= *_i32(a,uint32(an+x))
Fn32468(m,c,ao,l7)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn32507(m,l0,c,l2,l3,w+am,l7)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn32298(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Q=P+1
at= *_i32(a,uint32(l6)+16)
if Q<at{w=w+768
x=x+4
P=Q
goto y
}
goto n
o:S=base.B2i32(R!=y)
goto p
q:z= *_i32(a,uint32(l6)+264)
if z!=0{goto z
}
A: *_i32(a,uint32(l6)+264)=j
if j!=0{goto c
}
*_i32(a,uint32(l7))=7
goto c
z:aw= *_i32(a,uint32(z))
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32))(m,z)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto A
s:W=0
A=W
X=V
Y=W
B:aY= *_i32(a,uint32(c)+248)
Z= *_i32(a,uint32(aY+A))
if Z!=0{goto C
}
B=X
D:aa=Y+1
if aa<B{A=A+4
X=B
Y=aa
goto B
}
goto t
C:Fn33742(m,Z)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(c)+244)
B=a0
goto D
}
func Fn34295(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,aM,j,W,aN,aO,X,aP,aQ,aR,aS,Y,A,aT,aU,p int32
var Z,q,e,aa,ab,k,d,r,aV,ac,B,C,D,l,ad,ae int32
var E,af,F,G,f,H,aW,aX,ag,ah,g,b,aY,ai,aj,ak int32
var I,al,aZ,am,J,K,an,a0,ao,ap,a1,aq,a2,h,s,L int32
var N,ar,a3,as,at,a4,au,a5,O,t,a6,av,aw,P,ax,ay int32
var az,n,Q,aA,c,u,aB,aC,aD,R,S,aE,a7,aF,a8,aG int32
var a9,i,T,v,U,V,aH,ba,aI,aJ,bb,aK,bc,o,w,x int32
var aL,y int32
z=0
aM= *_i32(a,uint32(l2))
if z<aM{y=z
goto a
}
j=l0+18
W=int32(*_i8(a,uint32(l0)+18))
if 0<W{goto j
}
Y= *_i32(a,uint32(l0)+12)
if W==0{goto c
}
if Y<=0{goto c
}
A=1
*_u8(a,uint32(l0)+18)=uint8(A)
aT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aT+A
return A
a:return y
d:if 0<p{goto k
}
l:q= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+8)
if e<=q{goto m
}
ab=1
k=q+ab
*_i32(a,uint32(l0)+4)=k
d= *_i32(a,uint32(l0))
r=int32(*_u16(a,uint32(d+q<<(uint(ab)%32))))
if uint32(r)<=4095{goto n
}
g=k
b=r
o:aY=1
*_u8(a,uint32(l0)+19)=uint8(aY)
if uint32(b)<=28671{goto p
}
am=int32(uint32(b)>>6)
J=am&63
if uint32(J)<61{h=g
s=J
goto e
}
K=d+g<<1
if J==61{goto q
}
ao=2
ap=g+ao
*_i32(a,uint32(l0)+4)=ap
a1=int32(*_u16(a,uint32(K+ao)))
aq=32767
a2=int32(*_u16(a,uint32(K)))
h=ap
s=a1&aq|(am<<30&1073741824|a2&aq<<15)
e: *_i32(a,uint32(l0)+20)=s
L=b&63
if uint32(L)<61{O=h
t=L
goto f
}
N=d+h<<1
if L==61{goto r
}
as=2
at=h+as
*_i32(a,uint32(l0)+4)=at
a4=int32(*_u16(a,uint32(N+as)))
au=32767
a5=int32(*_u16(a,uint32(N)))
O=at
t=a4&au|(b<<30&1073741824|a5&au<<15)
f: *_i32(a,uint32(l0)+24)=t
a6=int32(*_u8(a,uint32(l0)+17))
if a6!=0{P=O
ax=s
ay=t
goto g
}
return 1
j:aN= *_i32(a,uint32(l0)+28)
aO= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+28)=aN+aO
X= *_i32(a,uint32(l0)+24)
aP=int32(*_u8(a,uint32(l0)+19))
if aP!=0{goto s
}
t:aR= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aR+X
aS= *_i32(a,uint32(l0)+12)
p=aS
goto d
s:aQ= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=aQ+X
goto t
c:aU=1
*_u8(a,uint32(j))=uint8(aU)
p=Y
goto d
k:if p==1{*_i32(a,uint32(l0)+12)=0
goto l
}
Z=1
*_i32(a,uint32(l0)+12)=p-Z
return Z
m:aa=0
*_u16(a,uint32(j)+8)=uint16(aa)
*_i64(a,uint32(j))=0
return aa
n:aV=0
*_u8(a,uint32(l0)+19)=uint8(aV)
ac=r+1
if e<=k{F=k
G=r
f=ac
H=z
goto h
}
B=k
C=ac
D=q<<1+d+2
u:l=int32(*_u16(a,uint32(D)))
ad=base.B2i32(4095<uint32(l))
if 4095<uint32(l){F=B
G=l
f=C
H=ad
goto h
}
ae=1
E=B+ae
*_i32(a,uint32(l0)+4)=E
af=l+C+ae
if E!=e{B=E
C=af
D=D+2
goto u
}
F=e
G=l
f=af
H=ad
h: *_i32(a,uint32(l0)+24)=f
*_i32(a,uint32(l0)+20)=f
if l1==0{goto v
}
aW= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aW+f
aX= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aX+f
if H==0{goto w
}
ah=F+1
*_i32(a,uint32(l0)+4)=ah
g=ah
b=G
goto o
v:return 1
w:ag=0
*_u16(a,uint32(j)+8)=uint16(ag)
*_i64(a,uint32(j))=0
return ag
g:if e<=P{goto x
}
az=1
n=P
Q=ax
aA=ay
y:c=int32(*_u16(a,uint32(d+n<<1)))
if uint32(c)<4096{y=az
goto a
}
u=n+1
*_i32(a,uint32(l0)+4)=u
if uint32(c)<=28671{goto z
}
aD=int32(uint32(c)>>6)
R=aD&63
if uint32(R)<61{i=u
T=R
goto i
}
S=d+u<<1
if R==61{goto A
}
aF=n+3
*_i32(a,uint32(l0)+4)=aF
a8=int32(*_u16(a,uint32(S+2)))
aG=32767
a9=int32(*_u16(a,uint32(S)))
i=aF
T=a8&aG|(aD<<30&1073741824|a9&aG<<15)
i:v=T+Q
*_i32(a,uint32(l0)+20)=v
U=c&63
if uint32(U)<61{goto B
}
V=d+i<<1
if U==61{goto C
}
aI=2
aJ=i+aI
*_i32(a,uint32(l0)+4)=aJ
bb=int32(*_u16(a,uint32(V+aI)))
aK=32767
bc=int32(*_u16(a,uint32(V)))
o=aJ
w=bb&aK|(c<<30&1073741824|bc&aK<<15)
x=v
b:aL=w+aA
*_i32(a,uint32(l0)+24)=aL
if o<e{n=o
Q=x
aA=aL
goto y
}
y=az
goto a
D:av=I*al
*_i32(a,uint32(l0)+24)=av
aw=I*ai
*_i32(a,uint32(l0)+20)=aw
P=g
ax=aw
ay=av
goto g
p:ai=int32(uint32(b)>>12)
aj=1
ak=b&511
I=ak+aj
al=int32(uint32(b)>>9)&7
aZ=int32(*_u8(a,uint32(l0)+17))
if aZ!=0{goto D
}
*_i32(a,uint32(l0)+24)=al
*_i32(a,uint32(l0)+20)=ai
if ak==0{y=aj
goto a
}
*_i32(a,uint32(l0)+12)=I
return 1
q:an=g+1
*_i32(a,uint32(l0)+4)=an
a0=int32(*_u16(a,uint32(K)))
h=an
s=a0&32767
goto e
r:ar=h+1
*_i32(a,uint32(l0)+4)=ar
a3=int32(*_u16(a,uint32(N)))
O=ar
t=a3&32767
goto f
x:return 1
z:aB=c&511+1
aC=Q+aB*int32(uint32(c)>>12)
*_i32(a,uint32(l0)+20)=aC
o=u
w=int32(uint32(c)>>9)&7*aB
x=aC
goto b
A:aE=n+2
*_i32(a,uint32(l0)+4)=aE
a7=int32(*_u16(a,uint32(S)))
i=aE
T=a7&32767
goto i
B:o=i
w=U
x=v
goto b
C:aH=i+1
*_i32(a,uint32(l0)+4)=aH
ba=int32(*_u16(a,uint32(V)))
o=aH
w=ba&32767
x=v
goto b
}
func Fn34616(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,ab,c,ac,p,ad,ae,e,af,k,ag,b,ah,z,ai,A int32
var aj,ak,al,am,an,B,ao,ap,C,aq,D,E,ar,F,h,as int32
var G,at,au,av,aw,ax,ay,az,aA,H,I,aB,aC,aD,aE,aF int32
var aG,J,K,aH,aI,aJ,aK,L,aL,aM,aN,aO,aP,N,aQ,aR int32
var d,f,q,aS,aT,O,aU,aV,aW,aX,aY,aZ,a0,a1,P,a2 int32
var r,Q,l,R,S,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,T,U,V,s,bh,t,u,bi,W,v,X,bj,bk int32
var bl,bm,bn,bo,bp,Y,bq,Z,n,o,br,bs,bt,bu,aa,bv int32
var bw,bx,i,w,by,bz,j int32
var x,y,bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK int64
_=bn
g=0
ab=m.G0
c=ab-544
m.G0=c
ac= *_i32(a,uint32(l6))
if g<ac{j=g
goto b
}
if l3-l2<4{j=g
goto b
}
p=0
*_i32(a,uint32(c)+376)=p
x=4294967295
*_i64(a,uint32(c)+368)=x
y=0
*_i64(a,uint32(c)+360)=y
*_i32(a,uint32(c)+196)=p
*_i64(a,uint32(c)+188)=x
*_i64(a,uint32(c)+180)=y
*_i32(a,uint32(c)+16)=p
*_i64(a,uint32(c)+8)=x
*_i64(a,uint32(c))=y
Fn35793(m,l1,base.I64_extend_i32_s(l2))
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l6))
if 0<ae{i=g
goto e
}
e=g
m:bA=Fn35792(m,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=base.I32_wrap_i64(bA)
if l3<=k{i=e
goto e
}
ag=base.I32_rem_u_s(e,int32(3))
b=c+ag*180
ah= *_i32(a,uint32(l0)+612)
z=Fn34605(m,b,l1,ah,l3)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if z==1{goto n
}
if z<2{goto o
}
C=e+1
bB=Fn35792(m,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if l3<=base.I32_wrap_i64(bB){goto c
}
D=20
E=3
ar=base.I32_rem_u_s(C,E)
F=180
h=c+ar*F
as=base.I32_rem_u_s(e+2,E)
G=c+as*F
p:at= *_i32(a,uint32(l0)+612)
au=Fn34605(m,h,l1,at,l3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au<=0{goto f
}
aw= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=aw
bC=Fn35792(m,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if l3<=base.I32_wrap_i64(bC){goto c
}
ay= *_i32(a,uint32(l0)+612)
az=Fn34605(m,G,l1,ay,l3)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto q
}
r:H= *_i32(a,uint32(h)+16)
if H<=0{goto f
}
I=H-1
*_i32(a,uint32(h)+16)=I
aB= *_i32(a,uint32(h+D+I<<2))
aC= *_i32(a,uint32(h)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aB+aC))
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(l0)+612)
aF=Fn34605(m,G,l1,aE,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto r
}
q:aK= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+12)=aK
c:L=b+20
aL= *_i32(a,uint32(b)+12)
aM= *_i32(a,uint32(L+aL<<2))
aN= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aM+aN))
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+12)
N=aP<<2
aQ= *_i32(a,uint32(L+N))
aR= *_i32(a,uint32(N+b+100))
d=aQ
f=C
q=aR
g:bD=Fn35792(m,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if 2<q{goto d
}
if l3<=base.I32_wrap_i64(bD){goto d
}
aT=base.I32_rem_u_s(f,int32(3))
O=c+aT*180
aU= *_i32(a,uint32(l0)+612)
aV=Fn34605(m,O,l1,aU,l3)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if 0<aV{goto h
}
if d!=0{goto s
}
t:bE=Fn35792(m,l1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=Fn35789(m,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=base.I32_rem_u_s(f+1,int32(3))
P=d+k
bF=Fn35792(m,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
r=base.I32_wrap_i64(bF)-base.I32_wrap_i64(bE)
Q=l3-(P+r)
if Q<=0{s=r
goto i
}
l=r
R=aZ
S=Q
u:a3=Fn35795(m,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5=Fn35425(m,l0+156,R)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto j
}
a7=Fn35425(m,l0+308,a3)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7==0{goto j
}
a9= *_i32(a,uint32(l0)+612)
ba=Fn34605(m,c+a1*180,l1,a9,l3)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
Fn35793(m,l1,base.I64_extend_i32_s(l+P))
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if 0<ba{s=l
goto i
}
j:bG=Fn35792(m,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn35789(m,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bH=Fn35792(m,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
T=base.I32_wrap_i64(bH)-base.I32_wrap_i64(bG)
U=T+l
V=S-T
if 0<V{l=U
R=be
S=V
goto u
}
s=U
i:t=f+base.B2i32(d<=0)
u=s+d
v:bI=Fn35792(m,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
W=base.I32_wrap_i64(bI)
if l3<=W{n=u
goto k
}
v=u
X=W
w:bj=Fn35795(m,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl=Fn35425(m,l0+460,bj)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{n=v
goto k
}
bn=Fn35789(m,l1)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bJ=Fn35792(m,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
Y=base.I32_wrap_i64(bJ)+(v-X)
bK=Fn35792(m,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Z=base.I32_wrap_i64(bK)
if Z<l3{v=Y
X=Z
goto w
}
n=Y
k:if n<=0{goto l
}
o= *_i32(a,uint32(l4)+4)
if-1<=o{goto x
}
y:bs=Fn35902(m,l4,o+1,l6)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto l
}
bu= *_i32(a,uint32(l4)+4)
aa=bu
z:bv= *_i32(a,uint32(l4)+16)
*_i32(a,uint32(bv+aa<<2))=n+k
bw= *_i32(a,uint32(l4)+4)
*_i32(a,uint32(l4)+4)=bw+1
l:bx= *_i32(a,uint32(l6))
if bx<=0{e=t
goto m
}
i=t
e:w= *_i32(a,uint32(l4)+4)
if 0<w{goto A
}
if 0<l3{j=i
goto b
}
B:j=i-1
b:m.G0=c+544
return j
a:return 0
n:A=b+20
aj= *_i32(a,uint32(b)+12)
ak= *_i32(a,uint32(A+aj<<2))
al= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(ak+al))
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+12)
B=an<<2
ao= *_i32(a,uint32(A+B))
ap= *_i32(a,uint32(B+b+100))
d=ao
f=e+1
q=ap
goto g
o:d=0
f=e
q=0
goto g
f:J= *_i32(a,uint32(b)+16)
if J<=0{goto c
}
K=J-1
*_i32(a,uint32(b)+16)=K
aH= *_i32(a,uint32(b+D+K<<2))
aI= *_i32(a,uint32(b)+8)
Fn35793(m,l1,base.I64_extend_i32_s(aH+aI))
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto p
d:t=f
u=d
goto v
h:Fn35793(m,l1,base.I64_extend_i32_s(d+k))
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto d
s:aX= *_i32(a,uint32(O)+4)
if 2<aX{goto h
}
goto t
x:br= *_i32(a,uint32(l4)+8)
if o<br{aa=o
goto z
}
goto y
A:by= *_i32(a,uint32(l4)+16)
bz= *_i32(a,uint32(by+w<<2-4))
if bz<l3{j=i
goto b
}
*_i32(a,uint32(l4)+4)=w-1
goto B
}
func Fn34890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ad,k,z,aY,aZ,ae,l,K,L,af,a0,ag,ah,ai,aj,ak int32
var n,al,A,t,am,u,N,O,d,an,a1,ao,a2,a3,a4,B int32
var a5,v,ap,P,aq,Q,a6,ar,as,at,au,R,av,aw,S,ax int32
var ay,az,aA,aB,aC,g,C,T,e,h,aD,D,w,aE,i,o int32
var p,c,a7,aF,a8,a9,ba,E,bb,aG,U,x,aH,F,G,aI int32
var f,b,bc,aJ,bd,be,bf,H,bg,aK,I,aL,aM,bh,q,bi int32
var aN,V,J,j,W,X,Y,aO,bj,aP,aQ,aR,Z,aa,r,s int32
var aS,bk,aT,bl,ab,bm,aU,bn,aV,aW,aX,y,ac int32
switch l4&11{case 0:goto n
case 1:goto o
default:}
au=l4&8
if au==0{goto p
}
R=l0
av=l1+1
aw=0
q:S=int32(*_u16(a,uint32(R)))
ax=65535
ay=65532
az=aw+base.B2i32(uint32((S-8239)&ax)<65531)&base.B2i32(uint32((S-8298)&ax)<uint32(ay))&base.B2i32(S&ay!=8204)
aA=R+2
aB=1
aC=av-aB
if aB<aC{R=aA
av=aC
aw=az
goto q
}
g=aA-l1<<1
C=az
r:if C<=l3{goto s
}
T=C
h: *_i32(a,uint32(l5))=15
return T
c:return ac
s:e=l1
h=l2
t:aD=1
D=e-aD
w=int32(*_u16(a,uint32(g+D<<(uint(aD)%32))))
if e<2{i=D
o=w
goto d
}
if w&64512!=56320{i=D
o=w
goto d
}
aE=int32(*_u16(a,uint32(g+e<<1-4)))
if aE&64512!=55296{i=D
o=w
goto d
}
i=e-2
o=w+aE<<10-56613888
d:if l4&1==0{goto u
}
if i<=0{goto v
}
p=i
c=o
w:if uint32(c)<=55295{goto x
}
if uint32(c)<=65535{goto y
}
if 1114111<uint32(c){E=4756
goto e
}
a9=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[99])))
ba=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+a9<<1)+uint32(_consts[100])))
E=c&31+ba<<2
e:bb=int32(*_u16(a,uint32(E<<1)+uint32(_consts[100])))
if int32(1)<<(uint(bb&31)%32)&448==0{goto z
}
aG=1
U=p-aG
x=int32(*_u16(a,uint32(g+U<<(uint(aG)%32))))
if x&64512!=56320{goto A
}
if p<2{goto B
}
aH=int32(*_u16(a,uint32(g+p<<1-4)))
if aH&64512!=55296{F=x
G=U
goto i
}
F=x+aH<<10-56613888
G=p-2
i:aI=0
if aI<G{p=G
c=F
goto w
}
f=aI
b=F
a:if au==0{goto C
}
if b&-4==8204{y=h
goto b
}
switch b-8234{case 0,1,2,3,4,60,61,62,63:y=h
goto b
default:}
C:if l4&2!=0{goto D
}
J=h
j=f
E:if e<=j{y=J
goto b
}
W=(e-j)&3
if W==0{goto F
}
X=J
Y=g+j<<1
aO=W
G:bj=int32(*_u16(a,uint32(Y)))
*_u16(a,uint32(X))=uint16(bj)
aP=2
aQ=X+aP
aR=aO-1
if aR!=0{X=aQ
Y=Y+aP
aO=aR
goto G
}
Z=aQ
aa=j+W
H:if 4294967292<uint32(j-e){y=Z
goto b
}
r=Z
s=g+aa<<1
aS=e-aa
I:bk=int32(*_u16(a,uint32(s)))
*_u16(a,uint32(r))=uint16(bk)
aT=2
bl=int32(*_u16(a,uint32(s+aT)))
*_u16(a,uint32(r+aT))=uint16(bl)
ab=4
bm=int32(*_u16(a,uint32(s+ab)))
*_u16(a,uint32(r+ab))=uint16(bm)
aU=6
bn=int32(*_u16(a,uint32(s+aU)))
*_u16(a,uint32(r+aU))=uint16(bn)
aV=8
aW=r+aV
aX=aS-ab
if aX!=0{r=aW
s=s+aV
aS=aX
goto I
}
y=aW
b:if 0<f{e=f
h=y
goto t
}
ac=C
goto c
o:if l3<l1{T=l1
goto h
}
aj=l2
ak=l1
n=l1
j:al=1
A=n-al
t=int32(*_u16(a,uint32(l0+A<<(uint(al)%32))))
if n<2{u=A
N=t
goto k
}
if t&64512!=56320{u=A
N=t
goto k
}
am=int32(*_u16(a,uint32(l0+n<<1-4)))
if am&64512!=55296{O=A
d=t
goto J
}
u=n-2
N=t+am<<10-56613888
k:if u<=0{goto K
}
O=u
d=N
J:an=1
if uint32(d)<=55295{goto L
}
if uint32(d)<=65535{goto M
}
if 1114111<uint32(d){B=4756
goto f
}
a3=int32(*_u16(a,uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[99])))
a4=int32(*_u16(a,uint32(int32(uint32(d)>>4)&126+a3<<1)+uint32(_consts[100])))
B=d&31+a4<<2
f:a5=int32(*_u16(a,uint32(B<<1)+uint32(_consts[100])))
if an<<(uint(a5&31)%32)&448!=0{n=O
goto j
}
v=O
ap=an
N:P=aj
aq=v
Q=l0+v<<1
O:a6=int32(*_u16(a,uint32(Q)))
*_u16(a,uint32(P))=uint16(a6)
ar=2
as=P+ar
at=aq+1
if at<ak{P=as
aq=at
Q=Q+ar
goto O
}
if ap!=0{aj=as
ak=v
n=v
goto j
}
ac=l1
goto c
n:if l3<l1{T=l1
goto h
}
ad=l2
k=l1
P:z=k-1
if k<2{l=z
goto l
}
aY=int32(*_u16(a,uint32(l0+z<<1)))
if aY&-1024!=56320{l=z
goto l
}
aZ=int32(*_u16(a,uint32(l0+k<<1-4)))
if aZ&64512==55296{goto Q
}
ae=z
R:l=ae
l:K=ad
L=l0+l<<1
af=l
S:a0=int32(*_u16(a,uint32(L)))
*_u16(a,uint32(K))=uint16(a0)
ag=2
ah=K+ag
ai=af+1
if ai<k{K=ah
L=L+ag
af=ai
goto S
}
if 0<l{ad=ah
k=l
goto P
}
ac=l1
goto c
Q:ae=k-2
goto R
K:v=u
ap=0
goto N
L:a1=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[100])))
B=d&31+a1<<2
goto f
M:if uint32(d)<56320{goto T
}
ao=0
U:a2=int32(*_u16(a,uint32(int32(uint32(d)>>4)&268435454+ao)+uint32(_consts[100])))
B=d&31+a2<<2
goto f
T:ao=640
goto U
p:g=l0
C=l1
goto r
u:f=i
b=o
goto a
v:f=i
b=o
goto a
x:a7=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[100])))
E=c&31+a7<<2
goto e
y:if uint32(c)<56320{goto V
}
aF=0
W:a8=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+aF)+uint32(_consts[100])))
E=c&31+a8<<2
goto e
V:aF=640
goto W
z:f=p
b=c
goto a
A:F=x
G=U
goto i
B:f=0
b=x
goto a
D:if uint32(b)<=55295{goto X
}
if uint32(b)<=65535{goto Y
}
if 1114111<uint32(b){H=3796
goto g
}
be=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[101])))
bf=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+be<<1)+uint32(_consts[102])))
H=b&31+bf<<2
g:bg=int32(*_i16(a,uint32(H<<1)+uint32(_consts[102])))
aK=bg>>13
if aK== -4{goto Z
}
q=b+aK
m:if uint32(q)<=65535{goto aa
}
bi=q&1023|56320
*_u16(a,uint32(h)+2)=uint16(bi)
aN=int32(uint32(q)>>10)-10304
V=2
ab: *_u16(a,uint32(h))=uint16(aN)
J=h+V<<1
j=f+V
goto E
X:bc=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[102])))
H=b&31+bc<<2
goto g
Y:if uint32(b)<56320{goto ac
}
aJ=0
ad:bd=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+aJ)+uint32(_consts[102])))
H=b&31+bd<<2
goto g
ac:aJ=640
goto ad
Z:I= -156
ae:aL= *_i32(a,uint32(I)+uint32(_consts[103]))
aM=aL&2097151
if aM==b{goto af
}
if aM<=b{goto ag
}
ah:q=b
goto m
af:bh= *_i32(a,uint32(int32(uint32(aL)>>19)&8188)+uint32(_consts[104]))
q=bh&2097151
goto m
ag:if I!=0{I=I+4
goto ae
}
goto ah
aa:aN=q
V=1
goto ab
F:Z=J
aa=j
goto H
}
func Fn35091(m*base.Module,l0 int32,l1 int32){a:=m.M
var cJ,b,bu,v,c,cK,S,T,bv,U,ay,w,az,aA,aB,aC int32
var cL,aD,aE,V,aF,aG,aH,aI,aJ,cM,aK,aL,aM,W,aN,aO int32
var aP,aQ,aR,C,X,k,bw,bx,aS,by,aT,cN,aU,bz,bA,bB int32
var bC,bD,bE,d,bF,e,cO,bG,cP,bH,cQ,bI,cR,bJ,cS,bK int32
var cT,bL,cU,bM,cV,Y,bN,f,bO,bP,x,Z,aa,bQ,aV,bR int32
var cW,cX,bS,bT,bU,bV,bW,D,E,bX,o,ab,aW,bY,F,G int32
var aX,bZ,ac,ad,H,g,aY,s,b0,cY,b1,aZ,b2,a0,b3,cZ int32
var ae,c0,I,b4,b5,a1,b6,a2,a3,b7,af,y,t,J,l,c1 int32
var b8,a4,b9,c2,ag,c3,ca,ah,cb,a5,cc,K,L,N,ai,O int32
var cd,u,z,P,ce,cf,aj,p,q,a6,a7,a8,cg,c4,a9,ch int32
var c5,c6,ak,al,am,ba,ci,cj,ck,bb,cl,c7,cm,cn,n,A int32
var co,an,bc,r,ao,bd,be,bf,c8,bg,bh,ap,bi,bj,bk,bl int32
var bm,c9,bn,bo,bp,aq,bq,ar,as,at,au,B,Q,h,cp,cq int32
var br,cr,bs,da,bt,cs,ct,cu,cv,cw,cx,i,cy,j,db,cz int32
var dc,cA,dd,cB,de,cC,df,cD,dg,cE,dh,cF,di,av,cG,dj int32
var cH,R,aw,ax,dk,dl,dm int32
var cI int64
cJ=m.G0
b=cJ-16
m.G0=b
bu= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if bu==v{goto k
}
c= *_i32(a,uint32(l0)+4)
cK= *_i32(a,uint32(c)+52)
if cK==1{goto r
}
s:f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=f
bO= *_i32(a,uint32(l0)+20)
if uint32(bO)<=uint32(f){goto t
}
bP=(bu-v)>>1
x= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+8)=x
Z=bO-f
aa= *_i32(a,uint32(c)+56)
bQ=aa&65535
if bQ==0{goto c
}
if uint32(Z)<4{goto c
}
aV=int32(*_u16(a,uint32(v)))
if aV&-1024!=56320{goto c
}
*_u8(a,uint32(f)+3)=uint8(aV)
*_u8(a,uint32(f)+1)=uint8(aa)
bR=8
cW=int32(uint32(aV)>>(uint(bR)%32))
*_u8(a,uint32(f)+2)=uint8(cW)
cX=int32(uint32(aa)>>(uint(bR)%32))
*_u8(a,uint32(f))=uint8(cX)
bS=f+4
*_i32(a,uint32(b)+12)=bS
if x!=0{goto u
}
bU=0
v:bV=1
*_i32(a,uint32(c)+56)=0
D=v+2
E=bS
bX=bU
o=bV
ab=Z-4
aW=bP-bV
w:bY=aW<<1
if uint32(ab)<uint32(bY){goto x
}
F=bY
y:G=ab-F
aX=int32(uint32(F)>>1)
bZ=aW-aX
if bX!=0{goto z
}
if F==0{u=D
z=E
P=o
goto d
}
af=D
y=E
t=aX
A:J=af+2
l=int32(*_u16(a,uint32(af)))
if l&63488!=55296{goto B
}
if t==1{goto C
}
if l&1024!=0{goto D
}
a4=int32(*_u16(a,uint32(J)))
if a4&64512!=56320{goto E
}
b9=8
c2=int32(uint32(l)>>(uint(b9)%32))
*_u8(a,uint32(y))=uint8(c2)
ag= *_i32(a,uint32(b)+12)
*_u8(a,uint32(ag)+3)=uint8(a4)
c3=int32(uint32(a4)>>(uint(b9)%32))
*_u8(a,uint32(ag)+2)=uint8(c3)
*_u8(a,uint32(ag)+1)=uint8(l)
ca=4
ah=ag+ca
cb=t-1
a5=af+ca
F: *_i32(a,uint32(b)+12)=ah
cc=cb-1
if cc!=0{af=a5
y=ah
t=cc
goto A
}
u=a5
z=ah
P=o
d:if bZ==0{R=u
aw=z
ax=G
goto e
}
if G==0{R=u
aw=z
ax=G
goto e
}
ce=2
cf=u+ce
aj=int32(*_u16(a,uint32(u)))
if aj&63488!=55296{goto G
}
p=aj
q=cf
a6=z
a7=P
a8=G
l:if p&1024==0{goto H
}
*_i32(a,uint32(l1))=12
ak=p
al=q
am=0
f: *_i32(a,uint32(c)+56)=ak&65535
ba=al
ci=a6
cj=a7
ck=a8
bb=am
I:if bb==0{R=ba
aw=ci
ax=ck
goto e
}
cm=ba
cn=cj
n=bb
J:A=b+4
co=b+12
an= *_i32(a,uint32(l0)+20)
bc=b+8
r= *_i32(a,uint32(co))
if bc==0{goto m
}
ao= *_i32(a,uint32(bc))
if ao==0{goto m
}
if n<=0{goto K
}
if uint32(r)<uint32(an){goto L
}
ar=A
as=r
at=n
au=ao
g: *_i32(a,uint32(bc))=au
B=ar
Q=as
h=at
a: *_i32(a,uint32(co))=Q
if 0<h{goto M
}
N:dj= *_i32(a,uint32(l0)+20)
cH= *_i32(a,uint32(b)+12)
R=cm
aw=cH
ax=dj-cH
e:dk= *_i32(a,uint32(l1))
if 0<dk{goto h
}
dl= *_i32(a,uint32(l0)+12)
if uint32(dl)<=uint32(R){goto h
}
if ax!=0{goto h
}
*_i32(a,uint32(l1))=15
h: *_i32(a,uint32(l0)+16)=aw
*_i32(a,uint32(l0)+8)=R
dm= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+24)=dm
k:m.G0=b+16
return
r:S=26236224
T=2
bv=l0+16
U= *_i32(a,uint32(l0)+20)
ay=l0+24
w= *_i32(a,uint32(bv))
if ay==0{goto n
}
az= *_i32(a,uint32(ay))
if az==0{goto n
}
if uint32(w)<uint32(U){goto O
}
aO=S
aP=w
aQ=T
aR=az
o: *_i32(a,uint32(ay))=aR
C=aO
X=aP
k=aQ
i: *_i32(a,uint32(bv))=X
if 0<k{goto P
}
Q: *_i32(a,uint32(c)+52)=0
goto s
O:aG=S
aH=T
aI=w
aJ=az
R:cM=int32(*_u8(a,uint32(aG)))
*_u8(a,uint32(aI))=uint8(cM)
*_i32(a,uint32(aJ))= -1
aK=1
aL=aH-aK
aM=aJ+4
W=aI+aK
aN=aG+aK
if uint32(aH)<2{aO=aN
aP=W
aQ=aL
aR=aM
goto o
}
if uint32(W)<uint32(U){aG=aN
aH=aL
aI=W
aJ=aM
goto R
}
aO=aN
aP=W
aQ=aL
aR=aM
goto o
n:if uint32(U)<=uint32(w){goto S
}
aA=S
aB=T
aC=w
T:cL=int32(*_u8(a,uint32(aA)))
*_u8(a,uint32(aC))=uint8(cL)
aD=1
aE=aB-aD
V=aC+aD
aF=aA+aD
if uint32(aB)<2{C=aF
X=V
k=aE
goto i
}
if uint32(V)<uint32(U){aA=aF
aB=aE
aC=V
goto T
}
C=aF
X=V
k=aE
goto i
S:C=S
X=w
k=T
goto i
P:if c==0{goto p
}
*_u8(a,uint32(c)+63)=uint8(k)
bw=c+76
bx=k&7
if bx==0{goto U
}
aS=C
by=bx
aT=bw
V:cN=int32(*_u8(a,uint32(aS)))
*_u8(a,uint32(aT))=uint8(cN)
aU=1
bz=aT+aU
bA=aS+aU
bB=by-aU
if bB!=0{aS=bA
by=bB
aT=bz
goto V
}
bC=bA
bD=bz
bE=k& -8
W:if uint32(k)<8{goto p
}
d=bC
bF=bE+8
e=bD
X:cO=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(e))=uint8(cO)
bG=1
cP=int32(*_u8(a,uint32(d+bG)))
*_u8(a,uint32(e+bG))=uint8(cP)
bH=2
cQ=int32(*_u8(a,uint32(d+bH)))
*_u8(a,uint32(e+bH))=uint8(cQ)
bI=3
cR=int32(*_u8(a,uint32(d+bI)))
*_u8(a,uint32(e+bI))=uint8(cR)
bJ=4
cS=int32(*_u8(a,uint32(d+bJ)))
*_u8(a,uint32(e+bJ))=uint8(cS)
bK=5
cT=int32(*_u8(a,uint32(d+bK)))
*_u8(a,uint32(e+bK))=uint8(cT)
bL=6
cU=int32(*_u8(a,uint32(d+bL)))
*_u8(a,uint32(e+bL))=uint8(cU)
bM=7
cV=int32(*_u8(a,uint32(d+bM)))
*_u8(a,uint32(e+bM))=uint8(cV)
Y=8
bN=bF-Y
if Y<bN{d=d+Y
bF=bN
e=e+Y
goto X
}
p: *_i32(a,uint32(l1))=15
goto Q
U:bC=C
bD=bw
bE=k
goto W
t: *_i32(a,uint32(l1))=15
goto k
G:cl=8
c7=aj<<(uint(cl)%32)|int32(uint32(aj)>>(uint(cl)%32))
*_u16(a,uint32(b)+4)=uint16(c7)
cm=cf
cn=P
n=ce
goto J
c:bW=0
if bQ!=0{p=aa
q=v
a6=f
a7=bW
a8=Z
goto l
}
D=v
E=f
bX=x
o=bW
ab=Z
aW=bP
goto w
u:cI= -1
*_i64(a,uint32(x))=cI
*_i64(a,uint32(x)+8)=cI
bT=x+16
*_i32(a,uint32(b)+8)=bT
bU=bT
goto v
x:F=ab& -2
goto y
b:cd=ai<<1+G
if K!=0{p=K
q=L
a6=N
a7=O
a8=cd
goto l
}
ba=L
ci=N
cj=O
ck=cd
bb=bZ
goto I
z:if F==0{u=D
z=E
P=o
goto d
}
ac=D
ad=E
H=aX
g=o
Y:aY=ac+2
s=int32(*_u16(a,uint32(ac)))
if s&63488!=55296{goto Z
}
if H==1{goto j
}
if s&1024!=0{goto j
}
a0=int32(*_u16(a,uint32(aY)))
if a0&64512!=56320{goto j
}
b3=8
cZ=int32(uint32(s)>>(uint(b3)%32))
*_u8(a,uint32(ad))=uint8(cZ)
ae= *_i32(a,uint32(b)+12)
*_u8(a,uint32(ae)+3)=uint8(a0)
c0=int32(uint32(a0)>>(uint(b3)%32))
*_u8(a,uint32(ae)+2)=uint8(c0)
*_u8(a,uint32(ae)+1)=uint8(s)
I= *_i32(a,uint32(b)+8)
*_i32(a,uint32(I)+8)=g
*_i32(a,uint32(I)+4)=g
*_i32(a,uint32(I))=g
*_i32(a,uint32(I)+12)=g
b4=4
b5=ae+b4
*_i32(a,uint32(b)+12)=b5
*_i32(a,uint32(b)+8)=I+16
a1=b5
b6=H-1
a2=g+2
a3=ac+b4
aa:b7=b6-1
if b7!=0{ac=a3
ad=a1
H=b7
g=a2
goto Y
}
u=a3
z=a1
P=a2
goto d
ab:K=s
L=aY
N=ad
ai=H
O=g
goto b
j:goto ab
Z:b0=8
cY=int32(uint32(s)>>(uint(b0)%32))
*_u8(a,uint32(ad))=uint8(cY)
b1= *_i32(a,uint32(b)+12)
*_u8(a,uint32(b1)+1)=uint8(s)
aZ= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aZ))=g
*_i32(a,uint32(aZ)+4)=g
b2=b1+2
*_i32(a,uint32(b)+12)=b2
*_i32(a,uint32(b)+8)=aZ+b0
a1=b2
b6=H
a2=g+1
a3=aY
goto aa
B:c1=int32(uint32(l)>>8)
*_u8(a,uint32(y))=uint8(c1)
b8= *_i32(a,uint32(b)+12)
*_u8(a,uint32(b8)+1)=uint8(l)
ah=b8+2
cb=t
a5=J
goto F
C:K=l
L=J
N=y
ai=t
O=o
goto b
D:K=l
L=J
N=y
ai=t
O=o
goto b
E:K=l
L=J
N=y
ai=t
O=o
goto b
H:cg=0
c4= *_i32(a,uint32(l0)+12)
if uint32(c4)<=uint32(q){ak=p
al=q
am=cg
goto f
}
a9=int32(*_u16(a,uint32(q)))
if a9&64512!=56320{*_i32(a,uint32(l1))=12
ak=p
al=q
am=cg
goto f
}
*_u8(a,uint32(b)+7)=uint8(a9)
ch=8
c5=int32(uint32(a9)>>(uint(ch)%32))
*_u8(a,uint32(b)+6)=uint8(c5)
*_u8(a,uint32(b)+5)=uint8(p)
c6=int32(uint32(p)>>(uint(ch)%32))
*_u8(a,uint32(b)+4)=uint8(c6)
ak=0
al=q+2
am=4
goto f
L:bj=A
bk=n
bl=r
bm=ao
ac:c9=int32(*_u8(a,uint32(bj)))
*_u8(a,uint32(bl))=uint8(c9)
*_i32(a,uint32(bm))=cn
bn=1
bo=bk-bn
bp=bm+4
aq=bl+bn
bq=bj+bn
if uint32(bk)<2{ar=bq
as=aq
at=bo
au=bp
goto g
}
if uint32(aq)<uint32(an){bj=bq
bk=bo
bl=aq
bm=bp
goto ac
}
ar=bq
as=aq
at=bo
au=bp
goto g
m:if n<=0{goto ad
}
if uint32(an)<=uint32(r){goto ae
}
bd=A
be=n
bf=r
af:c8=int32(*_u8(a,uint32(bd)))
*_u8(a,uint32(bf))=uint8(c8)
bg=1
bh=be-bg
ap=bf+bg
bi=bd+bg
if uint32(be)<2{B=bi
Q=ap
h=bh
goto a
}
if uint32(ap)<uint32(an){bd=bi
be=bh
bf=ap
goto af
}
B=bi
Q=ap
h=bh
goto a
K:ar=A
as=r
at=n
au=ao
goto g
ad:B=A
Q=r
h=n
goto a
ae:B=A
Q=r
h=n
goto a
M:if c==0{goto q
}
*_u8(a,uint32(c)+63)=uint8(h)
cp=c+76
cq=h&7
if cq==0{goto ag
}
br=B
cr=cq
bs=cp
ah:da=int32(*_u8(a,uint32(br)))
*_u8(a,uint32(bs))=uint8(da)
bt=1
cs=bs+bt
ct=br+bt
cu=cr-bt
if cu!=0{br=ct
cr=cu
bs=cs
goto ah
}
cv=ct
cw=cs
cx=h& -8
ai:if uint32(h)<8{goto q
}
i=cv
cy=cx+8
j=cw
aj:db=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(j))=uint8(db)
cz=1
dc=int32(*_u8(a,uint32(i+cz)))
*_u8(a,uint32(j+cz))=uint8(dc)
cA=2
dd=int32(*_u8(a,uint32(i+cA)))
*_u8(a,uint32(j+cA))=uint8(dd)
cB=3
de=int32(*_u8(a,uint32(i+cB)))
*_u8(a,uint32(j+cB))=uint8(de)
cC=4
df=int32(*_u8(a,uint32(i+cC)))
*_u8(a,uint32(j+cC))=uint8(df)
cD=5
dg=int32(*_u8(a,uint32(i+cD)))
*_u8(a,uint32(j+cD))=uint8(dg)
cE=6
dh=int32(*_u8(a,uint32(i+cE)))
*_u8(a,uint32(j+cE))=uint8(dh)
cF=7
di=int32(*_u8(a,uint32(i+cF)))
*_u8(a,uint32(j+cF))=uint8(di)
av=8
cG=cy-av
if av<cG{i=i+av
cy=cG
j=j+av
goto aj
}
q: *_i32(a,uint32(l1))=15
goto N
ag:cv=B
cw=cp
cx=h
goto ai
}
func Fn35095(m*base.Module,l0 int32,l1 int32){a:=m.M
var cI,b,bu,v,c,cJ,S,T,bv,U,ax,w,ay,az,aA,aB int32
var cK,aC,aD,V,aE,aF,aG,aH,aI,cL,aJ,aK,aL,W,aM,aN int32
var aO,aP,aQ,C,X,k,bw,bx,aR,by,aS,cM,aT,bz,bA,bB int32
var bC,bD,bE,d,bF,e,cN,bG,cO,bH,cP,bI,cQ,bJ,cR,bK int32
var cS,bL,cT,bM,cU,Y,bN,f,bO,bP,x,Z,aa,bQ,aU,bR int32
var cV,cW,bS,bT,bU,bV,bW,D,E,bX,o,ab,aV,bY,F,G int32
var aW,bZ,ac,ad,H,g,aX,s,b0,b1,cX,aY,b2,aZ,ae,b3 int32
var cY,cZ,I,b4,b5,a0,b6,a1,a2,b7,af,y,t,J,l,b8 int32
var c0,a3,ag,b9,c1,c2,ca,ah,cb,a4,cc,K,L,N,ai,O int32
var cd,u,z,P,ce,cf,a5,p,q,a6,a7,a8,cg,c3,a9,ch int32
var c4,c5,aj,ak,al,ba,ci,cj,ck,bb,cl,cm,n,A,cn,am int32
var bc,r,an,bd,be,bf,c6,bg,bh,ao,bi,bj,bk,bl,bm,c7 int32
var bn,bo,bp,ap,bq,aq,ar,as,at,B,Q,h,co,cp,br,cq int32
var bs,c8,bt,cr,cs,ct,cu,cv,cw,i,cx,j,c9,cy,da,cz int32
var db,cA,dc,cB,dd,cC,de,cD,df,cE,dg,au,cF,dh,cG,R int32
var av,aw,di,dj,dk int32
var cH int64
cI=m.G0
b=cI-16
m.G0=b
bu= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if bu==v{goto k
}
c= *_i32(a,uint32(l0)+4)
cJ= *_i32(a,uint32(c)+52)
if cJ==1{goto r
}
s:f= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+12)=f
bO= *_i32(a,uint32(l0)+20)
if uint32(bO)<=uint32(f){goto t
}
bP=(bu-v)>>1
x= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+8)=x
Z=bO-f
aa= *_i32(a,uint32(c)+56)
bQ=aa&65535
if bQ==0{goto c
}
if uint32(Z)<4{goto c
}
aU=int32(*_u16(a,uint32(v)))
if aU&-1024!=56320{goto c
}
*_u8(a,uint32(f)+2)=uint8(aU)
*_u8(a,uint32(f))=uint8(aa)
bR=8
cV=int32(uint32(aU)>>(uint(bR)%32))
*_u8(a,uint32(f)+3)=uint8(cV)
cW=int32(uint32(aa)>>(uint(bR)%32))
*_u8(a,uint32(f)+1)=uint8(cW)
bS=f+4
*_i32(a,uint32(b)+12)=bS
if x!=0{goto u
}
bU=0
v:bV=1
*_i32(a,uint32(c)+56)=0
D=v+2
E=bS
bX=bU
o=bV
ab=Z-4
aV=bP-bV
w:bY=aV<<1
if uint32(ab)<uint32(bY){goto x
}
F=bY
y:G=ab-F
aW=int32(uint32(F)>>1)
bZ=aV-aW
if bX!=0{goto z
}
if F==0{u=D
z=E
P=o
goto d
}
af=D
y=E
t=aW
A:J=af+2
l=int32(*_u16(a,uint32(af)))
if l&63488!=55296{goto B
}
if t==1{goto C
}
if l&1024!=0{goto D
}
a3=int32(*_u16(a,uint32(J)))
if a3&64512!=56320{goto E
}
*_u8(a,uint32(y))=uint8(l)
ag= *_i32(a,uint32(b)+12)
b9=8
c1=int32(uint32(a3)>>(uint(b9)%32))
*_u8(a,uint32(ag)+3)=uint8(c1)
*_u8(a,uint32(ag)+2)=uint8(a3)
c2=int32(uint32(l)>>(uint(b9)%32))
*_u8(a,uint32(ag)+1)=uint8(c2)
ca=4
ah=ag+ca
cb=t-1
a4=af+ca
F: *_i32(a,uint32(b)+12)=ah
cc=cb-1
if cc!=0{af=a4
y=ah
t=cc
goto A
}
u=a4
z=ah
P=o
d:if bZ==0{R=u
av=z
aw=G
goto e
}
if G==0{R=u
av=z
aw=G
goto e
}
ce=2
cf=u+ce
a5=int32(*_u16(a,uint32(u)))
if a5&63488!=55296{goto G
}
p=a5
q=cf
a6=z
a7=P
a8=G
l:if p&1024==0{goto H
}
*_i32(a,uint32(l1))=12
aj=p
ak=q
al=0
f: *_i32(a,uint32(c)+56)=aj&65535
ba=ak
ci=a6
cj=a7
ck=a8
bb=al
I:if bb==0{R=ba
av=ci
aw=ck
goto e
}
cl=ba
cm=cj
n=bb
J:A=b+4
cn=b+12
am= *_i32(a,uint32(l0)+20)
bc=b+8
r= *_i32(a,uint32(cn))
if bc==0{goto m
}
an= *_i32(a,uint32(bc))
if an==0{goto m
}
if n<=0{goto K
}
if uint32(r)<uint32(am){goto L
}
aq=A
ar=r
as=n
at=an
g: *_i32(a,uint32(bc))=at
B=aq
Q=ar
h=as
a: *_i32(a,uint32(cn))=Q
if 0<h{goto M
}
N:dh= *_i32(a,uint32(l0)+20)
cG= *_i32(a,uint32(b)+12)
R=cl
av=cG
aw=dh-cG
e:di= *_i32(a,uint32(l1))
if 0<di{goto h
}
dj= *_i32(a,uint32(l0)+12)
if uint32(dj)<=uint32(R){goto h
}
if aw!=0{goto h
}
*_i32(a,uint32(l1))=15
h: *_i32(a,uint32(l0)+16)=av
*_i32(a,uint32(l0)+8)=R
dk= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+24)=dk
k:m.G0=b+16
return
r:S=26236226
T=2
bv=l0+16
U= *_i32(a,uint32(l0)+20)
ax=l0+24
w= *_i32(a,uint32(bv))
if ax==0{goto n
}
ay= *_i32(a,uint32(ax))
if ay==0{goto n
}
if uint32(w)<uint32(U){goto O
}
aN=S
aO=w
aP=T
aQ=ay
o: *_i32(a,uint32(ax))=aQ
C=aN
X=aO
k=aP
i: *_i32(a,uint32(bv))=X
if 0<k{goto P
}
Q: *_i32(a,uint32(c)+52)=0
goto s
O:aF=S
aG=T
aH=w
aI=ay
R:cL=int32(*_u8(a,uint32(aF)))
*_u8(a,uint32(aH))=uint8(cL)
*_i32(a,uint32(aI))= -1
aJ=1
aK=aG-aJ
aL=aI+4
W=aH+aJ
aM=aF+aJ
if uint32(aG)<2{aN=aM
aO=W
aP=aK
aQ=aL
goto o
}
if uint32(W)<uint32(U){aF=aM
aG=aK
aH=W
aI=aL
goto R
}
aN=aM
aO=W
aP=aK
aQ=aL
goto o
n:if uint32(U)<=uint32(w){goto S
}
az=S
aA=T
aB=w
T:cK=int32(*_u8(a,uint32(az)))
*_u8(a,uint32(aB))=uint8(cK)
aC=1
aD=aA-aC
V=aB+aC
aE=az+aC
if uint32(aA)<2{C=aE
X=V
k=aD
goto i
}
if uint32(V)<uint32(U){az=aE
aA=aD
aB=V
goto T
}
C=aE
X=V
k=aD
goto i
S:C=S
X=w
k=T
goto i
P:if c==0{goto p
}
*_u8(a,uint32(c)+63)=uint8(k)
bw=c+76
bx=k&7
if bx==0{goto U
}
aR=C
by=bx
aS=bw
V:cM=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(aS))=uint8(cM)
aT=1
bz=aS+aT
bA=aR+aT
bB=by-aT
if bB!=0{aR=bA
by=bB
aS=bz
goto V
}
bC=bA
bD=bz
bE=k& -8
W:if uint32(k)<8{goto p
}
d=bC
bF=bE+8
e=bD
X:cN=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(e))=uint8(cN)
bG=1
cO=int32(*_u8(a,uint32(d+bG)))
*_u8(a,uint32(e+bG))=uint8(cO)
bH=2
cP=int32(*_u8(a,uint32(d+bH)))
*_u8(a,uint32(e+bH))=uint8(cP)
bI=3
cQ=int32(*_u8(a,uint32(d+bI)))
*_u8(a,uint32(e+bI))=uint8(cQ)
bJ=4
cR=int32(*_u8(a,uint32(d+bJ)))
*_u8(a,uint32(e+bJ))=uint8(cR)
bK=5
cS=int32(*_u8(a,uint32(d+bK)))
*_u8(a,uint32(e+bK))=uint8(cS)
bL=6
cT=int32(*_u8(a,uint32(d+bL)))
*_u8(a,uint32(e+bL))=uint8(cT)
bM=7
cU=int32(*_u8(a,uint32(d+bM)))
*_u8(a,uint32(e+bM))=uint8(cU)
Y=8
bN=bF-Y
if Y<bN{d=d+Y
bF=bN
e=e+Y
goto X
}
p: *_i32(a,uint32(l1))=15
goto Q
U:bC=C
bD=bw
bE=k
goto W
t: *_i32(a,uint32(l1))=15
goto k
G: *_u16(a,uint32(b)+4)=uint16(a5)
cl=cf
cm=P
n=ce
goto J
c:bW=0
if bQ!=0{p=aa
q=v
a6=f
a7=bW
a8=Z
goto l
}
D=v
E=f
bX=x
o=bW
ab=Z
aV=bP
goto w
u:cH= -1
*_i64(a,uint32(x))=cH
*_i64(a,uint32(x)+8)=cH
bT=x+16
*_i32(a,uint32(b)+8)=bT
bU=bT
goto v
x:F=ab& -2
goto y
b:cd=ai<<1+G
if K!=0{p=K
q=L
a6=N
a7=O
a8=cd
goto l
}
ba=L
ci=N
cj=O
ck=cd
bb=bZ
goto I
z:if F==0{u=D
z=E
P=o
goto d
}
ac=D
ad=E
H=aW
g=o
Y:aX=ac+2
s=int32(*_u16(a,uint32(ac)))
if s&63488!=55296{goto Z
}
if H==1{goto j
}
if s&1024!=0{goto j
}
aZ=int32(*_u16(a,uint32(aX)))
if aZ&64512!=56320{goto j
}
*_u8(a,uint32(ad))=uint8(s)
ae= *_i32(a,uint32(b)+12)
b3=8
cY=int32(uint32(aZ)>>(uint(b3)%32))
*_u8(a,uint32(ae)+3)=uint8(cY)
*_u8(a,uint32(ae)+2)=uint8(aZ)
cZ=int32(uint32(s)>>(uint(b3)%32))
*_u8(a,uint32(ae)+1)=uint8(cZ)
I= *_i32(a,uint32(b)+8)
*_i32(a,uint32(I)+8)=g
*_i32(a,uint32(I)+4)=g
*_i32(a,uint32(I))=g
*_i32(a,uint32(I)+12)=g
b4=4
b5=ae+b4
*_i32(a,uint32(b)+12)=b5
*_i32(a,uint32(b)+8)=I+16
a0=b5
b6=H-1
a1=g+2
a2=ac+b4
aa:b7=b6-1
if b7!=0{ac=a2
ad=a0
H=b7
g=a1
goto Y
}
u=a2
z=a0
P=a1
goto d
ab:K=s
L=aX
N=ad
ai=H
O=g
goto b
j:goto ab
Z: *_u8(a,uint32(ad))=uint8(s)
b0= *_i32(a,uint32(b)+12)
b1=8
cX=int32(uint32(s)>>(uint(b1)%32))
*_u8(a,uint32(b0)+1)=uint8(cX)
aY= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aY))=g
*_i32(a,uint32(aY)+4)=g
b2=b0+2
*_i32(a,uint32(b)+12)=b2
*_i32(a,uint32(b)+8)=aY+b1
a0=b2
b6=H
a1=g+1
a2=aX
goto aa
B: *_u8(a,uint32(y))=uint8(l)
b8= *_i32(a,uint32(b)+12)
c0=int32(uint32(l)>>8)
*_u8(a,uint32(b8)+1)=uint8(c0)
ah=b8+2
cb=t
a4=J
goto F
C:K=l
L=J
N=y
ai=t
O=o
goto b
D:K=l
L=J
N=y
ai=t
O=o
goto b
E:K=l
L=J
N=y
ai=t
O=o
goto b
H:cg=0
c3= *_i32(a,uint32(l0)+12)
if uint32(c3)<=uint32(q){aj=p
ak=q
al=cg
goto f
}
a9=int32(*_u16(a,uint32(q)))
if a9&64512!=56320{*_i32(a,uint32(l1))=12
aj=p
ak=q
al=cg
goto f
}
*_u8(a,uint32(b)+6)=uint8(a9)
ch=8
c4=int32(uint32(a9)>>(uint(ch)%32))
*_u8(a,uint32(b)+7)=uint8(c4)
*_u8(a,uint32(b)+4)=uint8(p)
c5=int32(uint32(p)>>(uint(ch)%32))
*_u8(a,uint32(b)+5)=uint8(c5)
aj=0
ak=q+2
al=4
goto f
L:bj=A
bk=n
bl=r
bm=an
ac:c7=int32(*_u8(a,uint32(bj)))
*_u8(a,uint32(bl))=uint8(c7)
*_i32(a,uint32(bm))=cm
bn=1
bo=bk-bn
bp=bm+4
ap=bl+bn
bq=bj+bn
if uint32(bk)<2{aq=bq
ar=ap
as=bo
at=bp
goto g
}
if uint32(ap)<uint32(am){bj=bq
bk=bo
bl=ap
bm=bp
goto ac
}
aq=bq
ar=ap
as=bo
at=bp
goto g
m:if n<=0{goto ad
}
if uint32(am)<=uint32(r){goto ae
}
bd=A
be=n
bf=r
af:c6=int32(*_u8(a,uint32(bd)))
*_u8(a,uint32(bf))=uint8(c6)
bg=1
bh=be-bg
ao=bf+bg
bi=bd+bg
if uint32(be)<2{B=bi
Q=ao
h=bh
goto a
}
if uint32(ao)<uint32(am){bd=bi
be=bh
bf=ao
goto af
}
B=bi
Q=ao
h=bh
goto a
K:aq=A
ar=r
as=n
at=an
goto g
ad:B=A
Q=r
h=n
goto a
ae:B=A
Q=r
h=n
goto a
M:if c==0{goto q
}
*_u8(a,uint32(c)+63)=uint8(h)
co=c+76
cp=h&7
if cp==0{goto ag
}
br=B
cq=cp
bs=co
ah:c8=int32(*_u8(a,uint32(br)))
*_u8(a,uint32(bs))=uint8(c8)
bt=1
cr=bs+bt
cs=br+bt
ct=cq-bt
if ct!=0{br=cs
cq=ct
bs=cr
goto ah
}
cu=cs
cv=cr
cw=h& -8
ai:if uint32(h)<8{goto q
}
i=cu
cx=cw+8
j=cv
aj:c9=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(j))=uint8(c9)
cy=1
da=int32(*_u8(a,uint32(i+cy)))
*_u8(a,uint32(j+cy))=uint8(da)
cz=2
db=int32(*_u8(a,uint32(i+cz)))
*_u8(a,uint32(j+cz))=uint8(db)
cA=3
dc=int32(*_u8(a,uint32(i+cA)))
*_u8(a,uint32(j+cA))=uint8(dc)
cB=4
dd=int32(*_u8(a,uint32(i+cB)))
*_u8(a,uint32(j+cB))=uint8(dd)
cC=5
de=int32(*_u8(a,uint32(i+cC)))
*_u8(a,uint32(j+cC))=uint8(de)
cD=6
df=int32(*_u8(a,uint32(i+cD)))
*_u8(a,uint32(j+cD))=uint8(df)
cE=7
dg=int32(*_u8(a,uint32(i+cE)))
*_u8(a,uint32(j+cE))=uint8(dg)
au=8
cF=cx-au
if au<cF{i=i+au
cx=cF
j=j+au
goto aj
}
q: *_i32(a,uint32(l1))=15
goto N
ag:cu=B
cv=co
cw=h
goto ai
}
func Fn35117(m*base.Module,l0 int32,l1 int32){a:=m.M
var av,D,aw,ax,E,ad,bd,ae,be,w,bf,ay,X,i,x,Y int32
var q,r,af,s,ag,az,aA,ah,F,y,z,G,aB,t,aC,aD int32
var aE,ai,aj,aF,aG,aH,aI,aJ,H,Z,I,aa,ak,al,aK,aL int32
var aM,e,g,b,A,c,d,f,u,J,ab,aN,h,aO,aP,aQ int32
var bg,aR,aS,aT,aU,aV,bh,aW,aX,aY,bi,aZ,a0,bj,a1,ac int32
var am,a2,a3,an,a4,bk,a5,v,j,k,l,n,o,a6,a7,a8 int32
var a9,ba,K,L,N,O,P,Q,R,S,p,B,T,U,C,V int32
var W,bl,bm,bb,bc,ao,ap,aq,ar,as,at,au int32
av=0
D= *_i32(a,uint32(l0)+4)
aw=int32(*_u8(a,uint32(D)+36))
if aw!=0{goto i
}
ax=av
j:E=D+37
ad= *_i32(a,uint32(D)+44)
bd= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(l0)+20)
be= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+12)
bf= *_i32(a,uint32(l0)+8)
if ad&16777216!=0{goto k
}
ay=1
l:X=ax
i=bf
x=bd
Y=aw
q=be
r=ad
af=ay
s=int32(uint32(ad)>>16)
ag=av
d:if af==0{goto m
}
if uint32(w)<=uint32(i){goto n
}
aM=0
e=X
g=i
b=x
A=Y
c=q
d=r
f=s
u=ag
o:if uint32(ae)<=uint32(c){goto p
}
J=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(E+A&255))=uint8(J)
ab=A+1
if 125<uint32(J){goto q
}
aN=int32(*_u8(a,uint32(J)+uint32(_consts[105])))
h=base.I32_extend8_s(aN)
aO=253
if aN&aO!=aO{goto r
}
aP=h
s:aQ=255
if f&aQ==aQ{goto t
}
aR=16777216
aS=12
if d&65535!=0{goto u
}
aT=0
if aP&255==253{goto v
}
ap=u
aq=g
ar=b
as=c
at=aT
au=f
e:X=ap
i=aq
x=ar
Y=A
q=as
r=at
af=0
s=au
ag=u
goto d
i:ax= -1
goto j
k:ay=0
goto l
b:bl= *_i32(a,uint32(l1))
if 0<bl{ao=p
goto f
}
bm=int32(*_u8(a,uint32(l0)+2))
if bm==0{ao=p
goto f
}
if C&65535!=0{goto w
}
bb=0
x:if B==w{goto y
}
bc=p
z:ao=bc
f: *_u8(a,uint32(D)+36)=uint8(ao)
*_i32(a,uint32(l0)+24)=T
*_i32(a,uint32(l0)+16)=U
*_i32(a,uint32(l0)+8)=B
*_i32(a,uint32(D)+44)=C&65535|(V&255<<16|W)
return
c: *_i32(a,uint32(l1))=S
p=K
B=L
T=N
U=O
C=P
V=Q
W=R
goto b
m:az=w-i
aA=(ae-q)>>1
if az<aA{goto A
}
ah=aA
B:if 0<ah{goto C
}
aH=i
aI=x
aJ=q
D:H=aH
Z=aI
I=aJ
aa=0
E:ak=16777216
if uint32(w)<=uint32(H){p=aa
B=H
T=Z
U=I
C=r
V=s
W=ak
goto b
}
if uint32(I)<uint32(ae){p=aa
B=H
T=Z
U=I
C=r
V=s
W=ak
goto b
}
K=aa
L=H
N=Z
O=I
P=r
Q=s
R=ak
S=15
goto c
F:al=1
aK=0
aL=F+al
X=aL
i=y+al
x=z
Y=aK
q=G
r=aK
af=al
s=255
ag=aL
goto d
A:ah=az
goto B
C:F=X
y=i
z=x
G=q
aB=ah+1
G:t=int32(*_u8(a,uint32(y)))
if base.B2i32(t!=92)&base.B2i32(uint32((t-32)&255)<94)==0{goto H
}
if t==43{goto F
}
I: *_u16(a,uint32(G))=uint16(t)
if z!=0{goto J
}
aE=F
ai=0
K:aj=1
aF=G+2
aG=aB-aj
if aj<aG{F=aE
y=y+aj
z=ai
G=aF
aB=aG
goto G
}
aH=y+1
aI=ai
aJ=aF
goto D
H:if int32(1)<<(uint(t)%32)&9728!=0{goto L
}
aC=0
M:if aC!=0{goto I
}
*_u8(a,uint32(E))=uint8(t)
*_i32(a,uint32(l1))=12
aD=1
H=y+aD
Z=z
I=G
aa=aD
goto E
L:aC=base.B2i32(uint32(t)<=13)
goto M
J: *_i32(a,uint32(z))=F
aE=F+1
ai=z+4
goto K
n:p=Y
B=i
T=x
U=q
C=r
V=s
W=0
goto b
g:K=ab
L=a7
N=b
O=c
P=a8
Q=f
R=a9
S=ba
goto c
v:a7=g+1
a8=aT
a9=aR
ba=aS
goto g
N:p=o
B=w
T=j
U=k
C=l
V=n
W=aM
goto b
p:K=A
L=g
N=b
O=c
P=d
Q=f
R=aM
S=15
goto c
r:if 0<=h{goto O
}
a2=1
a3=u+a2
an=g+a2
a4=255
if f&a4==a4{goto P
}
if d&65535==0{goto Q
}
a7=an
a8=d
a9=16777216
ba=12
goto g
q:aP=253
goto s
t:bg=43
*_u8(a,uint32(E))=uint8(bg)
K=1
L=g
N=b
O=c
P=d
Q=255
R=16777216
S=12
goto c
u:K=A
L=g
N=b
O=c
P=d
Q=f
R=aR
S=aS
goto c
a:a6=g+1
if a6!=w{e=v
g=a6
b=j
A=o
c=k
d=l
f=n
u=aU
goto o
}
goto N
h:v=e
j=b
k=c
l=h
n=1
o=ab
goto a
O:aU=u+1
aV=f&255
switch aV{case 0:goto h
case 1,3,4,6:goto R
case 2:goto S
case 5:goto T
case 7:goto U
default:}
if aV==255{goto h
}
v=e
j=b
k=c
l=d
n=f
o=ab
goto a
U:bj=d<<6|h
*_u16(a,uint32(c))=uint16(bj)
a1=c+2
if b==0{goto V
}
*_i32(a,uint32(b))=e
am=0
v=aU
j=b+4
k=a1
l=am
n=am
o=am
goto a
T:bi=d<<2|int32(uint32(h)>>4)
*_u16(a,uint32(c))=uint16(bi)
if b!=0{goto W
}
aZ=e
a0=0
X: *_u8(a,uint32(E))=uint8(J)
v=aZ
j=a0
k=c+2
l=h&15
n=6
o=1
goto a
S:bh=d<<4|int32(uint32(h)>>2)
*_u16(a,uint32(c))=uint16(bh)
if b!=0{goto Y
}
aW=e
aX=0
Z: *_u8(a,uint32(E))=uint8(J)
aY=3
v=aW
j=aX
k=c+2
l=h&aY
n=aY
o=1
goto a
R:v=e
j=b
k=c
l=d&65535<<6|h
n=f+1
o=ab
goto a
Y: *_i32(a,uint32(b))=e
aW=u
aX=b+4
goto Z
W: *_i32(a,uint32(b))=e
aZ=u
a0=b+4
goto X
V:ac=0
v=e
j=ac
k=a1
l=ac
n=ac
o=ac
goto a
P:bk=43
*_u16(a,uint32(c))=uint16(bk)
if b!=0{goto aa
}
a5=0
ab:ap=a3
aq=an
ar=a5
as=c+2
at=d
au=255
goto e
aa: *_i32(a,uint32(b))=e-1
a5=b+4
goto ab
Q:ap=a3
aq=an
ar=b
as=c
at=0
au=f
goto e
w:bb=p
goto x
y:bc=bb
goto z
}
func Fn36984(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,aO,d,e,f,aP,g,h,i,aQ,j,k,l,aR,n,o int32
var p,aS,q,r,s,aT,t,u,v,aU,w,x,y,aV,z,A int32
var B,aW,C,D,b,E,aX,F,G,H,aY,I,J,K,aZ,L int32
var N,O,a0,P,Q,R,a1,S,T,U,a2,V,W,X,a3,Y int32
var Z,aa,a4,ab,ac,ad,a5,ae,af,ag,a6,ah,ai,aj,a7,ak int32
var al,am,a8,an,ao,ap,a9,aq,ar,as,ba,at,au,av,bb,aw int32
var ax,ay,bc,az,aA,aB,bd,aC,aD,aE,be,aF,aG,aH,bf,aI int32
var aJ,aK,bg,aL,aM,aN,bh int32
c=4
aO= *_i32(a,uint32(l1+c))
d=l0+c
e= *_i32(a,uint32(d))
f=8
aP= *_i32(a,uint32(l1+f))
g=l0+f
h= *_i32(a,uint32(g))
i=12
aQ= *_i32(a,uint32(l1+i))
j=l0+i
k= *_i32(a,uint32(j))
l=16
aR= *_i32(a,uint32(l1+l))
n=l0+l
o= *_i32(a,uint32(n))
p=20
aS= *_i32(a,uint32(l1+p))
q=l0+p
r= *_i32(a,uint32(q))
s=24
aT= *_i32(a,uint32(l1+s))
t=l0+s
u= *_i32(a,uint32(t))
v=28
aU= *_i32(a,uint32(l1+v))
w=l0+v
x= *_i32(a,uint32(w))
y=32
aV= *_i32(a,uint32(l1+y))
z=l0+y
A= *_i32(a,uint32(z))
B=36
aW= *_i32(a,uint32(l1+B))
C=l0+B
D= *_i32(a,uint32(C))
b=0-l2
E= *_i32(a,uint32(l0))
aX= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=b&(E^aX)^E
*_i32(a,uint32(C))=D^(D^aW)&b
*_i32(a,uint32(z))=A^(A^aV)&b
*_i32(a,uint32(w))=x^(x^aU)&b
*_i32(a,uint32(t))=u^(u^aT)&b
*_i32(a,uint32(q))=r^(r^aS)&b
*_i32(a,uint32(n))=o^(o^aR)&b
*_i32(a,uint32(j))=k^(k^aQ)&b
*_i32(a,uint32(g))=h^(h^aP)&b
*_i32(a,uint32(d))=e^(e^aO)&b
F=40
G=l0+F
H= *_i32(a,uint32(G))
aY= *_i32(a,uint32(l1+F))
I=44
J=l0+I
K= *_i32(a,uint32(J))
aZ= *_i32(a,uint32(l1+I))
L=48
N=l0+L
O= *_i32(a,uint32(N))
a0= *_i32(a,uint32(l1+L))
P=52
Q=l0+P
R= *_i32(a,uint32(Q))
a1= *_i32(a,uint32(l1+P))
S=56
T=l0+S
U= *_i32(a,uint32(T))
a2= *_i32(a,uint32(l1+S))
V=60
W=l0+V
X= *_i32(a,uint32(W))
a3= *_i32(a,uint32(l1+V))
Y= -64
Z=l0-Y
aa= *_i32(a,uint32(Z))
a4= *_i32(a,uint32(l1-Y))
ab=68
ac=l0+ab
ad= *_i32(a,uint32(ac))
a5= *_i32(a,uint32(l1+ab))
ae=72
af=l0+ae
ag= *_i32(a,uint32(af))
a6= *_i32(a,uint32(l1+ae))
ah=76
ai=l0+ah
aj= *_i32(a,uint32(ai))
a7= *_i32(a,uint32(l1+ah))
*_i32(a,uint32(ai))=(aj^a7)&b^aj
*_i32(a,uint32(af))=ag^(ag^a6)&b
*_i32(a,uint32(ac))=ad^(ad^a5)&b
*_i32(a,uint32(Z))=aa^(aa^a4)&b
*_i32(a,uint32(W))=X^(X^a3)&b
*_i32(a,uint32(T))=U^(U^a2)&b
*_i32(a,uint32(Q))=R^(R^a1)&b
*_i32(a,uint32(N))=O^(O^a0)&b
*_i32(a,uint32(J))=K^(K^aZ)&b
*_i32(a,uint32(G))=H^(H^aY)&b
ak=80
al=l0+ak
am= *_i32(a,uint32(al))
a8= *_i32(a,uint32(l1+ak))
an=84
ao=l0+an
ap= *_i32(a,uint32(ao))
a9= *_i32(a,uint32(l1+an))
aq=88
ar=l0+aq
as= *_i32(a,uint32(ar))
ba= *_i32(a,uint32(l1+aq))
at=92
au=l0+at
av= *_i32(a,uint32(au))
bb= *_i32(a,uint32(l1+at))
aw=96
ax=l0+aw
ay= *_i32(a,uint32(ax))
bc= *_i32(a,uint32(l1+aw))
az=100
aA=l0+az
aB= *_i32(a,uint32(aA))
bd= *_i32(a,uint32(l1+az))
aC=104
aD=l0+aC
aE= *_i32(a,uint32(aD))
be= *_i32(a,uint32(l1+aC))
aF=108
aG=l0+aF
aH= *_i32(a,uint32(aG))
bf= *_i32(a,uint32(l1+aF))
aI=112
aJ=l0+aI
aK= *_i32(a,uint32(aJ))
bg= *_i32(a,uint32(l1+aI))
aL=116
aM=l0+aL
aN= *_i32(a,uint32(aM))
bh= *_i32(a,uint32(l1+aL))
*_i32(a,uint32(aM))=(aN^bh)&b^aN
*_i32(a,uint32(aJ))=aK^(aK^bg)&b
*_i32(a,uint32(aG))=aH^(aH^bf)&b
*_i32(a,uint32(aD))=aE^(aE^be)&b
*_i32(a,uint32(aA))=aB^(aB^bd)&b
*_i32(a,uint32(ax))=ay^(ay^bc)&b
*_i32(a,uint32(au))=av^(av^bb)&b
*_i32(a,uint32(ar))=as^(as^ba)&b
*_i32(a,uint32(ao))=ap^(ap^a9)&b
*_i32(a,uint32(al))=am^(am^a8)&b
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
