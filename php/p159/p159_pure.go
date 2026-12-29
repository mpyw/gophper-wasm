//go:build !arm64 && !amd64

package p159
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p158"
"unsafe"
)
func Fn219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var n,P,b,o,f,Q,i,R,j,p,q,r,s,t,S,T int32
var U,u,v,c,V,w,W,e,X,Y,Z,aa,g,ab,ac,k int32
var x,ad,ae,y,af,ag,ah,ai,aj,z,ak,l,A,al,am,B int32
var an,ao,ap,aq,ar,as,C,d,at,D,au,av,aw,ax,ay,az int32
var aA,aB,aC,E,F,h int32
var G,H,I,J,K,L,N,O,aD,aE,aF,aG,aH,aI,aJ int64
_=ag
n=0
P=m.G0
b=P-96
m.G0=b
*_i32(a,uint32(b)+92)=n
o= *_i32(a,uint32(l0))
f=o-8
Q= *_i32(a,uint32(f))
if Q==n{goto h
}
u= *(*int32)(unsafe.Add(a,_consts[0]))
if u!=0{goto i
}
v=10236884
j:c=Fn337(m,l1,l2,b+92,v)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w= *(*int32)(unsafe.Add(a,_consts[1]))
if w!=0{goto k
}
l:e= *_i32(a,uint32(b)+92)
if e==0{goto f
}
X= *_i32(a,uint32(e)+12)
if X!=0{goto g
}
Y= *_i32(a,uint32(e)+8)
if Y!=0{goto g
}
Fn378(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+92)=0
f:as= *_i32(a,uint32(f))
C=72
base.MemoryCopy(m,as+C,c+C,int32(104))
d= *_i32(a,uint32(f))
*_i32(a,uint32(d)+204)=0
at= *_i32(a,uint32(c)+196)
*_i32(a,uint32(d)+196)=at
G= *_i64(a,uint32(c))
if G!= -9999999{goto m
}
n:H= *_i64(a,uint32(c)+8)
if H!= -9999999{goto o
}
p:I= *_i64(a,uint32(c)+16)
if I!= -9999999{goto q
}
r:J= *_i64(a,uint32(c)+24)
if J== -9999999{goto d
}
*_i64(a,uint32(d)+24)=J
K= *_i64(a,uint32(c)+32)
if K!= -9999999{goto s
}
D=d+32
N=0
*_i64(a,uint32(D)+8)=N
*_i64(a,uint32(D))=N
d:O= *_i64(a,uint32(c)+48)
if O!= -9999999{goto t
}
u:aD= *_i64(a,uint32(c))
if aD!=1970{goto b
}
aE= *_i64(a,uint32(c)+8)
if aE!=1{goto b
}
aF= *_i64(a,uint32(c)+16)
if aF!=1{goto b
}
aG= *_i64(a,uint32(c)+24)
if aG!=0{goto b
}
aH= *_i64(a,uint32(c)+32)
if aH!=0{goto b
}
aI= *_i64(a,uint32(c)+40)
if aI!=0{goto b
}
aJ= *_i64(a,uint32(c)+48)
if aJ!=0{goto b
}
au= *_i32(a,uint32(c)+192)
if au==0{goto b
}
av= *_i32(a,uint32(c)+216)
if av!=1{goto b
}
aw= *_i32(a,uint32(c)+56)
if aw!=0{goto b
}
ax= *_i32(a,uint32(c)+68)
if ax!=0{goto b
}
Fn392(m,d,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
b:Fn369(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(f))
Fn387(m,aA,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(f))
Fn390(m,aC)
a=m.M
E= *_i32(a,uint32(f))
F=0
*_i32(a,uint32(E)+196)=F
base.MemoryFill(m,E+72,F,int32(104))
h=1
c:m.G0=b+96
return h
v:ap= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=ap
aq= *(*int32)(unsafe.Add(a,_consts[2]))
Fn13876(m,aq,8638581,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
h=0
goto c
h:i= *_i32(a,uint32(o)+16)
R=int32(*_u8(a,uint32(i)))
if R==1{goto v
}
j=i
w:p=int32(*_u8(a,uint32(j)))
q= *_i32(a,uint32(j)+8)
if q==0{goto x
}
if p&255==2{j=q
goto w
}
x:r= *_i32(a,uint32(i)+4)
s=0
t= *(*int32)(unsafe.Add(a,_consts[2]))
if p&255!=1{goto y
}
T= *_i32(a,uint32(j)+4)
*_i32(a,uint32(b)+20)=T
*_i32(a,uint32(b)+16)=r
Fn13876(m,t,8638687,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=s
goto c
y: *_i32(a,uint32(b)+32)=r
Fn13876(m,t,8638810,b+32)
a=m.M
S=m.ExcPending
if S==0{h=s
goto c
}
a:return 0
i:v=u
goto j
k:Fn378(m,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[1]))=0
goto l
g: *(*int32)(unsafe.Add(a,_consts[1]))=e
aa= *_i32(a,uint32(e)+8)
if aa==0{goto f
}
if l3!=0{goto z
}
l= *_i32(a,uint32(e))
A=int32(*_u8(a,uint32(l)+8))
al= *_i32(a,uint32(l)+4)
am= *_i32(a,uint32(l)+12)
*_i32(a,uint32(b)+60)=am
*_i32(a,uint32(b)+52)=al
*_i32(a,uint32(b)+48)=l1
if A!=0{goto A
}
B=32
B: *_i32(a,uint32(b)+56)=base.I32_extend8_s(B)
Fn10898(m,0,2,8632286,b+48)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
e:Fn369(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=0
goto c
z:g=Fn12010(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+92)
k= *_i32(a,uint32(ac))
x=int32(*_u8(a,uint32(k)+8))
ad= *_i32(a,uint32(k)+4)
ae= *_i32(a,uint32(k)+12)
*_i32(a,uint32(b+80))=ae
*_i32(a,uint32(b)+64)=g+20
*_i32(a,uint32(b)+68)=l1
*_i32(a,uint32(b)+72)=ad
if x!=0{goto C
}
y=32
D: *_i32(a,uint32(b)+76)=base.I32_extend8_s(y)
af= *(*int32)(unsafe.Add(a,_consts[3]))
ag=Fn11991(m,af,0,8632280,b- -64)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u8(a,uint32(g)+4))
if ai&64!=0{goto e
}
aj= *_i32(a,uint32(g))
z=aj-1
*_i32(a,uint32(g))=z
if z!=0{goto e
}
Fn11415(m,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto e
C:y=x
goto D
A:B=A
goto B
m: *_i64(a,uint32(d))=G
goto n
o: *_i64(a,uint32(d)+8)=H
goto p
q: *_i64(a,uint32(d)+16)=I
goto r
s: *_i64(a,uint32(d)+32)=K
L= *_i64(a,uint32(c)+40)
if L== -9999999{*_i64(a,uint32(d)+40)=0
goto d
}
*_i64(a,uint32(d)+40)=L
goto d
t: *_i64(a,uint32(d)+48)=O
goto u
}
func Fn390(m*base.Module,l0 int32){a:=m.M
var aE,b,s,t,aF,u,v,w,aG,aH,aI,x,y,z,aJ,g int32
var A,aK,B,C,aL,aM,aN,D,E,aO,aP,aQ,F int32
var c,G,h,H,I,J,K,L,i,N,O,P,d,aR,Q,aS int64
var aT,j,aU,aV,R,S,T,U,V,W,X,aW,aX,aY,k,l int64
var Y,Z,aa,ab,ac,n,ad,ae,af,e,aZ,ag,a0,a1,o,a2 int64
var a3,ah,ai,aj,ak,al,am,an,a4,p,ao,ap,aq,ar,as,q int64
var at,au,av,f,a5,aw,a6,a7,r,a8,a9,ax,ay,az,aA,aB int64
var aC,aD,ba int64
aE=m.G0
b=aE-16
m.G0=b
c= *_i64(a,uint32(l0)+176)
s= *_i32(a,uint32(l0)+68)
t= *_i32(a,uint32(l0)+56)
aF= *_i32(a,uint32(l0)+216)
switch aF-1{case 0,1: *_i64(a,uint32(l0)+204)=4294967297
u=3600
G=base.I64_extend_i32_s(s*u)+(c+base.I64_extend_i32_s(t))
h=86400
H=base.I64_div_s(G,h)
I=G-H*h
J=I>>63
K=J&h+I
v=base.I32_wrap_i64(K)
w=60
aG=base.I32_rem_u_s(v,w)
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(aG)
aH=base.I32_div_u_s(v,u)
L=base.I64_extend_i32_u(aH)
*_i64(a,uint32(l0)+24)=L
aI=base.I32_div_s(base.I32_wrap_i64(L*4294963696+K),w)
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(aI)
i=H+J
N=i+719468
if i< -719468{O=i+573372
}else{O=N
}
P=base.I64_div_s(O,int64(146097))
d=P*-146097+N
aR=base.I64_div_u_s(d,int64(36524))
Q=1460
aS=base.I64_div_u_s(d,Q)
aT=base.I64_div_u_s(d,int64(146096))
j=d+aR-(aS+aT)
aU=base.I64_div_u_s(j,Q)
aV=base.I64_div_u_s(j,int64(36500))
R=base.I64_div_u_s(j,int64(365))
S=d-aU+aV+R*-365
T=S*5+2
if uint64(T)<1530{U=3
}else{U= -9
}
V=153
W=base.I64_div_u_s(T,V)
X=U+W
*_i64(a,uint32(l0)+8)=X
aW=base.I64_div_u_s(W*V+2,int64(5))
*_i64(a,uint32(l0)+16)=S-aW+1
*_i64(a,uint32(l0))=base.I64_extend_i32_u(base.B2i32(X<3))+(R+P*400)
case 2:x=0
*_i32(a,uint32(b)+12)=x
y= *_i32(a,uint32(l0)+64)
z=b+12
aJ=m.G0
g=aJ-16
m.G0=g
if y==x{}else{A=Fn358(m,y,c,g+8)
a=m.M
if A==0{}else{if z!=0{aK= *_i32(a,uint32(A))
*_i32(a,uint32(z))=aK
}else{}
}
}
m.G0=g+16
*_i64(a,uint32(l0)+204)=4294967297
aX= *_i64(a,uint32(l0)+176)
aY=int64(*_i32(a,uint32(b)+12))
k=aX+aY
*_i64(a,uint32(l0)+176)=k
l=86400
Y=base.I64_div_s(k,l)
Z=k-Y*l
aa=Z>>63
ab=aa&l+Z
B=base.I32_wrap_i64(ab)
C=60
aL=base.I32_rem_u_s(B,C)
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(aL)
aM=base.I32_div_u_s(B,int32(3600))
ac=base.I64_extend_i32_u(aM)
*_i64(a,uint32(l0)+24)=ac
aN=base.I32_div_s(base.I32_wrap_i64(ac*4294963696+ab),C)
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(aN)
n=Y+aa
ad=n+719468
if n< -719468{ae=n+573372
}else{ae=ad
}
af=base.I64_div_s(ae,int64(146097))
e=af*-146097+ad
aZ=base.I64_div_u_s(e,int64(36524))
ag=1460
a0=base.I64_div_u_s(e,ag)
a1=base.I64_div_u_s(e,int64(146096))
o=e+aZ-(a0+a1)
a2=base.I64_div_u_s(o,ag)
a3=base.I64_div_u_s(o,int64(36500))
ah=base.I64_div_u_s(o,int64(365))
ai=e-a2+a3+ah*-365
aj=ai*5+2
if uint64(aj)<1530{ak=3
}else{ak= -9
}
al=153
am=base.I64_div_u_s(aj,al)
an=ak+am
*_i64(a,uint32(l0)+8)=an
a4=base.I64_div_u_s(am*al+2,int64(5))
*_i64(a,uint32(l0)+16)=ai-a4+1
*_i64(a,uint32(l0))=base.I64_extend_i32_u(base.B2i32(an<3))+(ah+af*400)
default: *_i64(a,uint32(l0)+204)=4294967297
p=86400
ao=base.I64_div_s(c,p)
ap=c-ao*p
aq=ap>>63
ar=aq&p+ap
D=base.I32_wrap_i64(ar)
E=60
aO=base.I32_rem_u_s(D,E)
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(aO)
aP=base.I32_div_u_s(D,int32(3600))
as=base.I64_extend_i32_u(aP)
*_i64(a,uint32(l0)+24)=as
aQ=base.I32_div_s(base.I32_wrap_i64(as*4294963696+ar),E)
*_i64(a,uint32(l0)+32)=base.I64_extend_i32_s(aQ)
q=ao+aq
at=q+719468
if q< -719468{au=q+573372
}else{au=at
}
av=base.I64_div_s(au,int64(146097))
f=av*-146097+at
a5=base.I64_div_u_s(f,int64(36524))
aw=1460
a6=base.I64_div_u_s(f,aw)
a7=base.I64_div_u_s(f,int64(146096))
r=f+a5-(a6+a7)
a8=base.I64_div_u_s(r,aw)
a9=base.I64_div_u_s(r,int64(36500))
ax=base.I64_div_u_s(r,int64(365))
ay=f-a8+a9+ax*-365
az=ay*5+2
if uint64(az)<1530{aA=3
}else{aA= -9
}
aB=153
aC=base.I64_div_u_s(az,aB)
aD=aA+aC
*_i64(a,uint32(l0)+8)=aD
ba=base.I64_div_u_s(aC*aB+2,int64(5))
*_i64(a,uint32(l0)+16)=ay-ba+1
*_i64(a,uint32(l0))=base.I64_extend_i32_u(base.B2i32(aD<3))+(ax+av*400)
}
F=1
*_i32(a,uint32(l0)+212)=F
*_i64(a,uint32(l0)+176)=c
*_i32(a,uint32(l0)+192)=F
*_i32(a,uint32(l0)+68)=s
*_i32(a,uint32(l0)+56)=t
m.G0=b+16
return
}
func Fn496(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,ao,b,B,ap,i,aq,d,C,x,c,j,ar,D,as,y int32
var z,E,F,G,k,H,l,I,at,au,J,av,K,aw,L,ax int32
var ay,az,N,n,h,o,aA,O,aB,aC,P,aD,p,Q,aE,aF int32
var R,A,S,T,U,aG,aH,q,r,aI,V,aJ,aK,W,aL,aM int32
var aN,X,Y,aO,aP,aQ,s,aR,aS,aT,aU,aV,Z,aW,aa,ab int32
var aX,e,ac,aY,t,aZ,a0,ad,a1,ae,a2,af,ag,a3,f,ah int32
var a4,u,a5,a6,ai,a7,a8,a9,ba,aj,bb,ak,al,bc,g,am int32
var bd,v,be,bf,an,bg,bh int32
w=0
ao=m.G0
b=ao-4128
m.G0=b
B= *_i32(a,uint32(l0)+28)
if B&-2!=2{goto k
}
d=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==8{goto l
}
J=C
m:if J&255==6{goto n
}
K=Fn11520(m,d,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if K!=0{N=K
goto h
}
L= *(*int32)(unsafe.Add(a,_consts[4]))
if L==0{goto o
}
ay= *_i32(a,uint32(L)+4)
Fn11503(m,5,1,ay+20,0,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b:m.G0=b+4128
return
k:Fn11502(m,2,3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
aq=m.ExcPending
if aq==0{goto b
}
a:return
c:o=l0- -64
aA=int32(*_u8(a,uint32(l0)+72))
if aA!=6{goto p
}
P= *_i32(a,uint32(o))
if P!=0{p=P
goto i
}
aD= *_i32(a,16)
R=0
A=aD
q:if B==2{q=1
goto e
}
S=int32(*_u8(a,uint32(l0)+88))
if S==3{q=1
goto e
}
if S!=2{goto r
}
q=0
e: *_i32(a,uint32(l1)+8)=2
r=Fn567(m,n,h,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if r==0{goto s
}
if A==0{goto t
}
W=R+20
aL=Fn37997(m,W)
a=m.M
if aL!=A{goto u
}
aM=Fn10879(m,W,b+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto v
}
X=2
Y=8827720
w: *_i32(a,uint32(b)+16)=Y
Fn494(m,2,X,8635152,b+16)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d:if h==0{goto b
}
Fn20024(m,r)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
h:n=0
h=N
goto c
l:x= *_i32(a,uint32(d))
c= *(*int32)(unsafe.Add(a,_consts[4]))
if c==0{n=x
h=w
goto c
}
j= *_i32(a,uint32(x)+16)
if j==c{n=x
h=w
goto c
}
ar=int32(*_u8(a,uint32(c)+16))
if ar&1!=0{goto x
}
G=j
y:k= *_i32(a,uint32(G)+8)
H=base.B2i32(k==c)
if k==c{l=H
goto f
}
if k!=0{G=k
goto y
}
l=H
f:I=l
z:if I!=0{goto A
}
au=int32(*_u8(a,uint32(l0)+56))
J=au
goto m
x:D= *_i32(a,uint32(j)+312)
if D==0{goto B
}
as= *_i32(a,uint32(j)+328)
y=as
z=D-1
C:E= *_i32(a,uint32(y))
F=base.B2i32(E==c)
if E==c{l=F
goto f
}
if z!=0{y=y+4
z=z-1
goto C
}
l=F
goto f
B:I=0
goto z
A:at= *_i32(a,uint32(d))
n=at
h=w
goto c
n:av= *_i32(a,uint32(d))
N=av
goto h
o:Fn11503(m,9,1,0,34,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
i:Q= *_i32(a,uint32(p)+16)
aE=Fn37997(m,p+20)
a=m.M
if Q==aE{R=p
A=Q
goto q
}
Fn11503(m,9,2,0,16,o)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
p:O=Fn11520(m,o,2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if O!=0{p=O
goto i
}
Fn11503(m,9,2,0,16,o)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
r:T=l0+80
U=Fn11523(m,T,3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if U!=2{q=base.B2i32(U!=0)
goto e
}
Fn11503(m,9,3,0,2,T)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
s:V=0
Fn10898(m,V,2,9027122,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
j:s=Fn17250(m,b+32,8437053)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if s!=0{goto D
}
ae=Fn17917(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if ae!=0{goto E
}
F: *_i32(a,uint32(b))=b+32
Fn10898(m,0,2,8618121,b)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
g:a9=Fn17198(m,s)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9!=0{goto d
}
aj=Fn17917(m)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if aj==0{goto d
}
ak= *(*int32)(unsafe.Add(a,_consts[5]))
if ak==0{goto G
}
g=ak
H:am=aj
I:bd= *_i32(a,uint32(g)+64)
v=base.I32_rem_s(bd+1,int32(16))
*_i32(a,uint32(g)+64)=v
be= *_i32(a,uint32(g)+68)
if be==v{goto J
}
K: *_i32(a,uint32(g+v<<2))=am
an=Fn17917(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if an!=0{am=an
goto I
}
goto d
t:aK=0
*_u8(a,uint32(b)+32)=uint8(aK)
goto j
v:aP=Fn10881(m,b+32)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto d
}
goto j
u:X=1
Y=8582139
goto w
D:if q==0{goto L
}
M:aU=Fn19141(m,s,r)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{*_i32(a,uint32(l1)+8)=3
goto g
}
N:Z=Fn17917(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if Z==0{goto g
}
aa= *(*int32)(unsafe.Add(a,_consts[5]))
if aa==0{goto O
}
e=aa
P:ac=Z
Q:aY= *_i32(a,uint32(e)+64)
t=base.I32_rem_s(aY+1,int32(16))
*_i32(a,uint32(e)+64)=t
aZ= *_i32(a,uint32(e)+68)
if aZ==t{goto R
}
S: *_i32(a,uint32(e+t<<2))=ac
ad=Fn17917(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if ad!=0{ac=ad
goto Q
}
goto g
L:aS=Fn19523(m,s,r)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto N
}
goto M
O:ab=Fn11492(m,1,72)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=ab
e=ab
goto P
R:a0=base.I32_rem_s(base.I32_extend8_s(t+1),int32(16))
*_i32(a,uint32(e)+68)=a0
goto S
E:af= *(*int32)(unsafe.Add(a,_consts[5]))
if af==0{goto T
}
f=af
U:ah=ae
V:a4= *_i32(a,uint32(f)+64)
u=base.I32_rem_s(a4+1,int32(16))
*_i32(a,uint32(f)+64)=u
a5= *_i32(a,uint32(f)+68)
if a5==u{goto W
}
X: *_i32(a,uint32(f+u<<2))=ah
ai=Fn17917(m)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if ai!=0{ah=ai
goto V
}
goto F
T:ag=Fn11492(m,1,72)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=ag
f=ag
goto U
W:a6=base.I32_rem_s(base.I32_extend8_s(u+1),int32(16))
*_i32(a,uint32(f)+68)=a6
goto X
G:al=Fn11492(m,1,72)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=al
g=al
goto H
J:bf=base.I32_rem_s(base.I32_extend8_s(v+1),int32(16))
*_i32(a,uint32(g)+68)=bf
goto K
}
func Fn513(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,ad,f,z,ae,k,af,c,A,w,b,l,ag,B,ah,x int32
var y,C,D,E,n,F,o,G,ai,aj,H,ak,I,al,J,am int32
var an,ao,K,p,g,L,N,O,ap,aq,q,r,ar,P,as,s int32
var at,au,av,Q,aw,R,S,ax,d,T,ay,t,az,aA,U,aB int32
var aC,aD,aE,aF,h,aG,V,aH,aI,aJ,aK,W,aL,i,j,aM int32
var X,aN,Y,aO,Z,aa,aP,e,ab,aQ,u,aR,aS,ac,aT,aU int32
var aV,aW int32
_=aV
v=0
ad=m.G0
f=ad-16
m.G0=f
z= *_i32(a,uint32(l0)+28)
if z&-2!=2{goto k
}
c=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A==8{goto l
}
H=A
m:if H&255==6{goto n
}
I=Fn11520(m,c,1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if I!=0{K=I
goto g
}
J= *(*int32)(unsafe.Add(a,_consts[6]))
if J==0{goto o
}
an= *_i32(a,uint32(J)+4)
Fn11503(m,5,1,an+20,0,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:m.G0=f+16
return
k:Fn11502(m,2,3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
k=0
Fn11503(m,1,k,k,k,k)
a=m.M
af=m.ExcPending
if af==0{goto b
}
a:return
c:if z==2{q=1
goto e
}
L=int32(*_u8(a,uint32(l0)+88))
if L==3{q=1
goto e
}
if L!=2{goto p
}
q=0
e: *_i32(a,uint32(l1)+8)=2
r=Fn576(m,p,g)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if r==0{goto q
}
s=Fn17197(m,24127388)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if q!=0{goto h
}
au=Fn19521(m,s,r)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto h
}
Q=Fn17917(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if Q==0{goto d
}
R= *(*int32)(unsafe.Add(a,_consts[5]))
if R==0{goto r
}
d=R
s:T=Q
t:ay= *_i32(a,uint32(d)+64)
t=base.I32_rem_s(ay+1,int32(16))
*_i32(a,uint32(d)+64)=t
az= *_i32(a,uint32(d)+68)
if az==t{goto u
}
v: *_i32(a,uint32(d+t<<2))=T
U=Fn17917(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if U!=0{T=U
goto t
}
d:if g!=0{goto w
}
i:aV=Fn17198(m,s)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
g:p=0
g=K
goto c
l:w= *_i32(a,uint32(c))
b= *(*int32)(unsafe.Add(a,_consts[6]))
if b==0{p=w
g=v
goto c
}
l= *_i32(a,uint32(w)+16)
if l==b{p=w
g=v
goto c
}
ag=int32(*_u8(a,uint32(b)+16))
if ag&1!=0{goto x
}
E=l
y:n= *_i32(a,uint32(E)+8)
F=base.B2i32(n==b)
if n==b{o=F
goto f
}
if n!=0{E=n
goto y
}
o=F
f:G=o
z:if G!=0{goto A
}
aj=int32(*_u8(a,uint32(l0)+56))
H=aj
goto m
x:B= *_i32(a,uint32(l)+312)
if B==0{goto B
}
ah= *_i32(a,uint32(l)+328)
x=ah
y=B-1
C:C= *_i32(a,uint32(x))
D=base.B2i32(C==b)
if C==b{o=D
goto f
}
if y!=0{x=x+4
y=y-1
goto C
}
o=D
goto f
B:G=0
goto z
A:ai= *_i32(a,uint32(c))
p=ai
g=v
goto c
n:ak= *_i32(a,uint32(c))
K=ak
goto g
o:Fn11503(m,9,1,0,34,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
p:N=l0+80
O=Fn11523(m,N,3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if O!=2{q=base.B2i32(O!=0)
goto e
}
Fn11503(m,9,3,0,2,N)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
q:P=0
Fn10898(m,P,2,9026987,P)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
h:aC=Fn19108(m,s,r)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{goto j
}
aE=Fn17205(m,s,115,0,f+12)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE<=0{goto j
}
h= *_i32(a,uint32(l0)+64)
aG= *_i32(a,uint32(h)+24)
if aG!=0{goto D
}
Fn13804(m,h+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
W= *_i32(a,uint32(f)+12)
aL= *_i32(a,uint32(W)+4)
i= *_i32(a,uint32(W))
j=Fn11462(m,(i+28)&-8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
X=j+20
if i!=0{goto E
}
F:aN=0
*_u8(a,uint32(i+X))=uint8(aN)
*_i32(a,uint32(h)+16)=262
*_i32(a,uint32(h)+8)=j
G: *_i32(a,uint32(l1)+8)=3
goto d
r:S=Fn11492(m,1,72)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=S
d=S
goto s
u:aA=base.I32_rem_s(base.I32_extend8_s(t+1),int32(16))
*_i32(a,uint32(d)+68)=aA
goto v
j:Y=Fn17917(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if Y==0{goto d
}
Z= *(*int32)(unsafe.Add(a,_consts[5]))
if Z==0{goto H
}
e=Z
I:ab=Y
J:aQ= *_i32(a,uint32(e)+64)
u=base.I32_rem_s(aQ+1,int32(16))
*_i32(a,uint32(e)+64)=u
aR= *_i32(a,uint32(e)+68)
if aR==u{goto K
}
L: *_i32(a,uint32(e+u<<2))=ab
ac=Fn17917(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ac!=0{ab=ac
goto J
}
goto d
D:V= *_i32(a,uint32(f)+12)
aH= *_i32(a,uint32(V)+4)
aI= *_i32(a,uint32(V))
Fn11621(m,h,aH,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto G
E:base.MemoryCopy(m,X,aL,i)
goto F
H:aa=Fn11492(m,1,72)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=aa
e=aa
goto I
K:aS=base.I32_rem_s(base.I32_extend8_s(u+1),int32(16))
*_i32(a,uint32(e)+68)=aS
goto L
w:Fn20017(m,r)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto i
goto i
}
func Fn540(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,S,b,T,U,V,W,w,u,X,Y,x,Z,d,aa,ab int32
var ac,v,ad,ae,k,af,y,ag,ah,ai,g,aj,ak,al,am,e int32
var z,an,A,B,ao,h,C,ap,s,aq,ar,D,E,as,F,c int32
var at,G,au,av,aw,ax,H,ay,I,az,J,aA,K,L,aB,i int32
var N,aC,t,aD,aE,O,P,aF,l,aG,aH,n,aI,aJ,j,aK int32
var Q,aL,aM,o,aN,aO,aP,p,aQ,aR,aS,q,r,aT,aU,aV int32
var R int64
f=0
S=m.G0
b=S-80
m.G0=b
*_i64(a,uint32(b)+64)=1
*_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+48)=f
T= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+32))=b- -64
*_i32(a,uint32(b+36))=b+56
*_i32(a,uint32(b+40))=b+48
*_i32(a,uint32(b)+16)=b+60
*_i32(a,uint32(b)+20)=b+52
*_i32(a,uint32(b)+24)=b+72
*_i32(a,uint32(b)+28)=b+76
U=Fn11538(m,T,9600523,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U== -1{goto e
}
W= *_i32(a,uint32(b)+76)
w=0
u=Fn577(m,W,w,9844351,w,3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if u==0{goto j
}
*_i32(a,uint32(b)+44)=0
d=Fn18625(m,u)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if d==0{e=f
goto b
}
ab=Fn17954(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab<=0{e=f
goto b
}
v= *_i32(a,uint32(b)+56)
R= *_i64(a,uint32(b)+64)
ad=Fn19386(m,d,base.I32_wrap_i64(R))
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad<=0{e=f
goto b
}
if v==0{g=f
goto f
}
k=Fn590(m,v)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if k==0{goto k
}
if R!=4{g=k
goto f
}
ah=Fn19388(m,d,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<=0{e=k
goto b
}
g=k
f:aj= *_i32(a,uint32(b)+60)
ak= *_i32(a,uint32(b)+52)
al=Fn17955(m,d,0,b+44,aj,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<al{goto l
}
e=g
b:z=Fn17917(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if z==0{goto m
}
A= *(*int32)(unsafe.Add(a,_consts[5]))
if A==0{goto n
}
h=A
o:C=z
p:ap= *_i32(a,uint32(h)+64)
s=base.I32_rem_s(ap+1,int32(16))
*_i32(a,uint32(h)+64)=s
aq= *_i32(a,uint32(h)+68)
if aq==s{goto q
}
r:D=2
*_i32(a,uint32(h+s<<(uint(D)%32)))=C
E=Fn17917(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if E!=0{C=E
goto p
}
q=D
r=e
c: *_i32(a,uint32(l1)+8)=q
Fn592(m,r)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
Fn18622(m,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
Fn18570(m,u)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e:m.G0=b+80
return
a:return
j:Y= *(*int32)(unsafe.Add(a,_consts[7]))
if Y==0{goto s
}
t: *_i32(a,uint32(l1)+8)=2
goto e
s:x=0
Fn10898(m,x,2,8415562,x)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto t
l:F= *_i32(a,uint32(b)+44)
c=Fn11462(m,(F+28)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(c)+16)=F
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
G=c+20
au= *_i32(a,uint32(b)+60)
av= *_i32(a,uint32(b)+52)
aw=Fn17955(m,d,G,b+44,au,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<=0{goto u
}
l= *_i32(a,uint32(b)+44)
aG=int32(*_u8(a,uint32(c)+4))
if aG&64!=0{goto g
}
aH= *_i32(a,uint32(c))
if aH!=1{goto g
}
n=Fn11467(m,c,1,l,24)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i64(a,uint32(n)+8)=0
*_i32(a,uint32(n)+16)=l
aJ= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=aJ& -513
o=n
h:aN= *_i32(a,uint32(b)+44)
aO=0
*_u8(a,uint32(o+aN)+20)=uint8(aO)
aP= *_i32(a,uint32(b)+72)
p= *_i32(a,uint32(aP))
aQ= *_i32(a,uint32(p)+24)
if aQ!=0{goto v
}
Fn13804(m,p+8)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(p)+16)=262
*_i32(a,uint32(p)+8)=o
i:q=3
r=g
goto c
k: *_i32(a,uint32(b))=v
y=0
Fn10898(m,y,2,8625641,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=y
goto b
m:q=2
r=e
goto c
n:B=Fn11492(m,1,72)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=B
h=B
goto o
q:ar=base.I32_rem_s(base.I32_extend8_s(s+1),int32(16))
*_i32(a,uint32(h)+68)=ar
goto r
u:H= *_i32(a,uint32(c)+4)
if H&64!=0{goto d
}
ay= *_i32(a,uint32(c))
I=ay-1
*_i32(a,uint32(c))=I
if I!=0{goto d
}
if H&128!=0{goto w
}
Fn11415(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d:J=Fn17917(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if J==0{goto x
}
K= *(*int32)(unsafe.Add(a,_consts[5]))
if K==0{goto y
}
i=K
z:N=J
A:aC= *_i32(a,uint32(i)+64)
t=base.I32_rem_s(aC+1,int32(16))
*_i32(a,uint32(i)+64)=t
aD= *_i32(a,uint32(i)+68)
if aD==t{goto B
}
C:O=2
*_i32(a,uint32(i+t<<(uint(O)%32)))=N
P=Fn17917(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if P!=0{N=P
goto A
}
q=O
r=g
goto c
w:Fn38023(m,c)
a=m.M
goto d
x:q=2
r=g
goto c
y:L=Fn11492(m,1,72)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[5]))=L
i=L
goto z
B:aE=base.I32_rem_s(base.I32_extend8_s(t+1),int32(16))
*_i32(a,uint32(i)+68)=aE
goto C
g:j=Fn11462(m,(l+28)&-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(j)+16)=l
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
Q=l+1
if Q!=0{goto D
}
E:aL=int32(*_u8(a,uint32(c)+4))
if aL&64!=0{o=j
goto h
}
aM= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aM-1
o=j
goto h
D:base.MemoryCopy(m,j+20,G,Q)
goto E
v:Fn11619(m,p,o)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto i
goto i
}
func Fn2536(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,an,E,ao,g,ap,h,c,aq,ar,i,as,F,at,q int32
var r,G,H,I,j,J,k,K,L,s,au,d,f,av,aw,l int32
var ax,N,ay,t,u,O,P,Q,n,R,o,S,az,v,T,aA int32
var U,V,W,aB,aC,aD,p,w,aE,aF,aG,X,aH,aI,aJ,x int32
var aK,aL,aM,Y,aN,y,aO,aP,aQ,Z,aR,z,aS,aT,aU,aa int32
var aV,A,aW,aX,aY,ab,aZ,B,a0,a1,a2,ac,a3,C,a4,a5 int32
var a6,ad,ae,a7,D,a8,a9,ba,af,bb,ag,bc,ah,bd,ai,be int32
var aj,bf,bg,ak,bh,bi,bj,bk,bl,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,bv,al,bw,am int64
e=m.G0
b=e+ -64
m.G0=b
an= *_i32(a,uint32(l0)+28)
if an!=10{goto o
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[8]))
aq=int32(*_u8(a,uint32(l0)+56))
if aq==8{goto p
}
s=c
q:if s!=0{goto r
}
Fn11503(m,9,1,0,18,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=b- -64
return
o:E=10
Fn11502(m,E,E)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
ap=m.ExcPending
if ap==0{goto b
}
a:return
f:x=l0+96
aK=int32(*_u8(a,uint32(l0)+104))
if aK==4{goto s
}
aL=Fn11526(m,x,e+-48,4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL!=0{goto g
}
Y=0
Fn11503(m,9,4,Y,Y,x)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
r:aI= *_i32(a,uint32(s)+4)
Fn11503(m,3,1,aI+20,0,h)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
c:w=l0+80
aE=int32(*_u8(a,uint32(l0)+88))
if aE==4{goto t
}
aF=Fn11526(m,w,e+-40,3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto f
}
X=0
Fn11503(m,9,3,X,X,w)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
u:aC= *_i32(a,uint32(v)+4)
Fn11503(m,3,2,aC+20,0,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
h:Fn11503(m,9,U,0,W,V)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
v:T=l0- -64
aA=int32(*_u8(a,uint32(l0)+72))
if aA==8{p=T
goto c
}
U=2
V=T
W=18
goto h
i:f=l0- -64
av=int32(*_u8(a,uint32(l0)+72))
if av==8{goto w
}
v=d
x:if v!=0{goto u
}
U=2
V=f
W=18
goto h
p:if c==0{goto v
}
ar= *_i32(a,uint32(h))
i= *_i32(a,uint32(ar)+16)
if i==c{d=c
goto i
}
as=int32(*_u8(a,uint32(c)+16))
if as&1!=0{goto y
}
I=i
z:j= *_i32(a,uint32(I)+8)
J=base.B2i32(j==c)
if j==c{k=J
goto d
}
if j!=0{I=j
goto z
}
k=J
d:K=k
A:L= *(*int32)(unsafe.Add(a,_consts[8]))
if K!=0{d=L
goto i
}
s=L
goto q
y:F= *_i32(a,uint32(i)+312)
if F==0{goto B
}
at= *_i32(a,uint32(i)+328)
q=at
r=F-1
C:G= *_i32(a,uint32(q))
H=base.B2i32(G==c)
if G==c{k=H
goto d
}
if r!=0{q=q+4
r=r-1
goto C
}
k=H
goto d
B:K=0
goto A
w:if d==0{p=f
goto c
}
aw= *_i32(a,uint32(f))
l= *_i32(a,uint32(aw)+16)
if l==d{p=f
goto c
}
ax=int32(*_u8(a,uint32(d)+16))
if ax&1!=0{goto D
}
Q=l
E:n= *_i32(a,uint32(Q)+8)
R=base.B2i32(n==d)
if n==d{o=R
goto e
}
if n!=0{Q=n
goto E
}
o=R
e:S=o
F:if S!=0{p=f
goto c
}
az= *(*int32)(unsafe.Add(a,_consts[8]))
v=az
goto x
D:N= *_i32(a,uint32(l)+312)
if N==0{goto G
}
ay= *_i32(a,uint32(l)+328)
t=ay
u=N-1
H:O= *_i32(a,uint32(t))
P=base.B2i32(O==d)
if O==d{o=P
goto e
}
if u!=0{t=t+4
u=u-1
goto H
}
o=P
goto e
G:S=0
goto F
t:bp= *_i64(a,uint32(w))
*_i64(a,uint32(b)+24)=bp
goto f
g:y=l0+112
aO=int32(*_u8(a,uint32(l0)+120))
if aO==4{goto I
}
aP=Fn11526(m,y,e+-8,5)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto j
}
Z=0
Fn11503(m,9,5,Z,Z,y)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
s:bq= *_i64(a,uint32(x))
*_i64(a,uint32(b)+16)=bq
goto g
j:z=l0+128
aS=int32(*_u8(a,uint32(l0)+136))
if aS==4{goto J
}
aT=Fn11526(m,z,e+-16,6)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!=0{goto k
}
aa=0
Fn11503(m,9,6,aa,aa,z)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
I:br= *_i64(a,uint32(y))
*_i64(a,uint32(b)+56)=br
goto j
k:A=l0+144
aW=int32(*_u8(a,uint32(l0)+152))
if aW==4{goto K
}
aX=Fn11526(m,A,e+-56,7)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX!=0{goto l
}
ab=0
Fn11503(m,9,7,ab,ab,A)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
J:bs= *_i64(a,uint32(z))
*_i64(a,uint32(b)+48)=bs
goto k
l:B=l0+160
a0=int32(*_u8(a,uint32(l0)+168))
if a0==4{goto L
}
a1=Fn11526(m,B,b,8)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto m
}
ac=0
Fn11503(m,9,8,ac,ac,B)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
K:bt= *_i64(a,uint32(A))
*_i64(a,uint32(b)+8)=bt
goto l
m:C=l0+176
a4=int32(*_u8(a,uint32(l0)+184))
if a4==4{goto M
}
a5=Fn11526(m,C,e+-24,9)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto n
}
ad=9
ae=0
Fn11503(m,ad,ad,ae,ae,C)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto b
L:bu= *_i64(a,uint32(B))
*_i64(a,uint32(b))=bu
goto m
n:D=l0+192
a8=int32(*_u8(a,uint32(l0)+200))
if a8==4{goto N
}
a9=Fn11526(m,D,e+-32,10)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto O
}
bw= *_i64(a,uint32(b)+32)
am=bw
P:ag= *_i32(a,uint32(b)+8)
if ag<=0{goto Q
}
ah= *_i32(a,uint32(b))
if ah<=0{goto R
}
ai= *_i32(a,uint32(b)+40)
if ai<=0{goto S
}
aj=base.I32_wrap_i64(am)
if aj<=0{goto T
}
bg= *_i32(a,uint32(h))
ak=8
bh= *_i32(a,uint32(bg-ak))
bi= *_i32(a,uint32(p))
bj= *_i32(a,uint32(bi-ak))
bk= *_i32(a,uint32(b)+24)
bl= *_i32(a,uint32(b)+16)
bm= *_i32(a,uint32(b)+56)
bn= *_i32(a,uint32(b)+48)
Fn2741(m,bh,bj,bk,bl,bm,bn,ag,ah,ai,aj)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
M:bv= *_i64(a,uint32(C))
*_i64(a,uint32(b)+40)=bv
goto n
N:al= *_i64(a,uint32(D))
*_i64(a,uint32(b)+32)=al
am=al
goto P
O:af=0
Fn11503(m,9,10,af,af,D)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
Q:Fn11511(m,7,9435437,0)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto b
R:Fn11511(m,8,9435437,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
S:Fn11511(m,9,9435437,0)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
T:Fn11511(m,10,9435437,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
goto b
}
func Fn2735(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var X,Y,Z,aa,I,ab,u,J,K,d,L,N,O,b,v,w int32
var c,x,y,z,o,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am int32
var i,P,e,Q,an,f,A,p,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,j,B,az,k,C,q,l,R,D,r,aA,aB,aC int32
var aD,aE,aF,aG,aH,aI,aJ,aK,g,S,E,T,aL,F,s,n int32
var U,G,t,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,h,V int32
var H,W,aX int32
X=m.G0
Y=m.G4
if X-Y<65536{goto k
}
Z=m.G0
m.G0=Z-32
if l3|l4<0{goto f
}
aa= *_i32(a,uint32(l0)+uint32(_consts[9]))
if aa==0{goto l
}
m:ab= *_i32(a,uint32(l0)+uint32(_consts[10]))
u=0
*_i32(a,uint32(l0)+uint32(_consts[10]))=u
if u<l1{goto n
}
J=u
o:K= *_i32(a,uint32(l0)+4)
if l1<K{goto p
}
d=K-1
q:if d<0{goto e
}
L=0
if L<l2{goto r
}
N=L
s:O= *_i32(a,uint32(l0)+8)
if l2<O{goto t
}
b=O-1
u:w=d<<2
x=d
z= -1
v=w
c=x
y=z
v:o=0
ac= *_i32(a,uint32(l0)+uint32(_consts[11]))
if b<ac{i=o
goto a
}
ad= *_i32(a,uint32(l0)+uint32(_consts[12]))
if ad<b{i=o
goto a
}
ae= *_i32(a,uint32(l0)+uint32(_consts[13]))
if c<ae{i=o
goto a
}
af= *_i32(a,uint32(l0)+uint32(_consts[14]))
if af<c{i=o
goto a
}
ag= *_i32(a,uint32(l0)+uint32(_consts[9]))
if ag!=0{goto w
}
ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(ak+b<<2))
am=int32(*_u8(a,uint32(al+c)))
i=am
a:if l3!=i{goto x
}
if y== -1{goto e
}
e=y
y:Q=d+1
an= *_i32(a,uint32(l0)+4)
if an<=Q{k=d
goto g
}
f=Q
A=d<<2+4
z:p=0
ao= *_i32(a,uint32(l0)+uint32(_consts[11]))
if b<ao{j=p
goto b
}
ap= *_i32(a,uint32(l0)+uint32(_consts[12]))
if ap<b{j=p
goto b
}
aq= *_i32(a,uint32(l0)+uint32(_consts[13]))
if f<aq{j=p
goto b
}
ar= *_i32(a,uint32(l0)+uint32(_consts[14]))
if ar<=f-1{j=p
goto b
}
as= *_i32(a,uint32(l0)+uint32(_consts[9]))
if as!=0{goto A
}
aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(aw+b<<2))
ay=int32(*_u8(a,uint32(ax+f)))
j=ay
b:if l3==j{goto B
}
Fn2721(m,l0,f,b,l4)
a=m.M
B=f+1
az= *_i32(a,uint32(l0)+4)
if B<az{f=B
A=A+4
goto z
}
k=B-1
g:if b<=0{goto h
}
if k<e{goto h
}
C=1
q=b-C
l=e
R=C
D=e<<2
C:r=0
aA= *_i32(a,uint32(l0)+uint32(_consts[11]))
if b<=aA{g=r
goto c
}
aB= *_i32(a,uint32(l0)+uint32(_consts[12]))
if aB<q{g=r
goto c
}
aC= *_i32(a,uint32(l0)+uint32(_consts[13]))
if l<aC{g=r
goto c
}
aD= *_i32(a,uint32(l0)+uint32(_consts[14]))
if aD<l{g=r
goto c
}
aE= *_i32(a,uint32(l0)+uint32(_consts[9]))
if aE!=0{goto D
}
aI= *_i32(a,uint32(l0))
aJ= *_i32(a,uint32(aI+q<<2))
aK=int32(*_u8(a,uint32(aJ+l)))
g=aK
c:S=base.B2i32(g==l3)|base.B2i32(g==l4)
if R!=0{goto E
}
E=S
i:T=l+1
if k+C!=T{l=T
R=E
D=D+4
goto C
}
h:aL= *_i32(a,uint32(l0)+8)
if aL-1<=b{goto e
}
if k<e{goto e
}
F=1
s=b+F
n=e
U=F
G=e<<2
F:t=0
aM= *_i32(a,uint32(l0)+uint32(_consts[11]))
if s<aM{h=t
goto d
}
aN= *_i32(a,uint32(l0)+uint32(_consts[12]))
if aN<=b{h=t
goto d
}
aO= *_i32(a,uint32(l0)+uint32(_consts[13]))
if n<aO{h=t
goto d
}
aP= *_i32(a,uint32(l0)+uint32(_consts[14]))
if aP<n{h=t
goto d
}
aQ= *_i32(a,uint32(l0)+uint32(_consts[9]))
if aQ!=0{goto G
}
aU= *_i32(a,uint32(l0))
aV= *_i32(a,uint32(aU+s<<2))
aW=int32(*_u8(a,uint32(aV+n)))
h=aW
d:V=base.B2i32(h==l3)|base.B2i32(h==l4)
if U!=0{goto H
}
H=V
j:W=n+1
if k+F!=W{n=W
U=H
G=G+4
goto F
}
e: *_i32(a,uint32(l0)+uint32(_consts[10]))=ab
f:aX=m.G0
m.G0=aX+32
return
k:base.Wasm_trap_unreachable()
for{}
l:I= *_i32(a,uint32(l0)+12)
if I<=l4{goto f
}
if I<=l3{goto f
}
goto m
n:J=l1
goto o
p:d=J
goto q
r:N=l2
goto s
t:b=N
goto u
w:ah= *_i32(a,uint32(l0)+uint32(_consts[15]))
ai= *_i32(a,uint32(ah+b<<2))
aj= *_i32(a,uint32(ai+v))
i=aj
goto a
x:Fn2721(m,l0,c,b,l4)
a=m.M
P=0
if P<c{w=v-4
x=c-1
z=c
v=w
c=x
y=z
goto v
}
e=P
goto y
B:k=f-1
goto g
A:at= *_i32(a,uint32(l0)+uint32(_consts[15]))
au= *_i32(a,uint32(at+b<<2))
av= *_i32(a,uint32(au+A))
j=av
goto b
D:aF= *_i32(a,uint32(l0)+uint32(_consts[15]))
aG= *_i32(a,uint32(aF+q<<2))
aH= *_i32(a,uint32(aG+D))
g=aH
goto c
E:if S!=0{E=1
goto i
}
Fn2735(m,l0,l,q,l3,l4)
a=m.M
E=0
goto i
G:aR= *_i32(a,uint32(l0)+uint32(_consts[15]))
aS= *_i32(a,uint32(aR+s<<2))
aT= *_i32(a,uint32(aS+G))
h=aT
goto d
H:if V!=0{H=1
goto j
}
Fn2735(m,l0,n,s,l3,l4)
a=m.M
H=0
goto j
}
func Fn2911(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aa,aF,ab,o,ac,y,p,i,aG,z,ad,ae,A,q,B,aH int32
var C,af,ag,D,r,E,aI,F,ah,ai,s,t,u,b,h,c int32
var d,j,v,G,aj,ak,H,al,am,I,J,an,ao,ap,K,aq int32
var ar,L,N,as,at,O,au,av,P,Q,aw,ax,ay,R,e,g int32
var f,S,aJ,T,az,aA,U,w,V,aK,W,aB,aC,X,x,Y int32
var aL,Z,aD,aE,k,l,n int32
aa=0
aF= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aF+l2
ab=l0+4
o= *_i32(a,uint32(ab))
ac=3
y=o&ac
p= *_i32(a,uint32(l0))
i=(aa-l1)&ac
if i==aa{b=l1
h=l2
c=o
d=p
j=y
}else{if l2<i{b=l1
h=l2
c=o
d=p
j=y
}else{aG=int32(*_u8(a,uint32(l1)))
z=aG<<24|int32(uint32(o)>>8)
ad=y+1
if ad==4{ae=(z*380141568|int32(uint32(z*-862048943)>>17))*461845907
A=ae
q=base.I32_rotl(ae^p,int32(13))*5-430675100
B=0
}else{A=z
q=p
B=ad
}
if i==1{s=A
t=q
u=B
}else{aH=int32(*_u8(a,uint32(l1)+1))
C=aH<<24|int32(uint32(A)>>8)
af=B+1
if af==4{ag=(C*380141568|int32(uint32(C*-862048943)>>17))*461845907
D=ag
r=base.I32_rotl(ag^q,int32(13))*5-430675100
E=0
}else{D=C
r=q
E=af
}
if i==2{s=D
t=r
u=E
}else{aI=int32(*_u8(a,uint32(l1)+2))
F=aI<<24|int32(uint32(D)>>8)
ah=E+1
if ah!=4{s=F
t=r
u=ah
}else{ai=(F*380141568|int32(uint32(F*-862048943)>>17))*461845907
s=ai
t=base.I32_rotl(ai^r,int32(13))*5-430675100
u=0
}
}
}
b=l1+i
h=l2-i
c=s
d=t
j=u
}
}
v=b+h&-4
switch j-1{case 0:if h<4{e=b
g=c
f=d
}else{N=b
as=c
at=d
for{O= *_i32(a,uint32(N))
au=int32(uint32(as)>>24)|O<<8
av=base.I32_rotl(at^(int32(uint32(au*-862048943)>>17)|au*380141568)*461845907,int32(13))*5-430675100
P=N+4
if uint32(P)<uint32(v){N=P
as=O
at=av
continue
}
break
break
}
e=P
g=O
f=av
}
case 1:if h<4{e=b
g=c
f=d
}else{J=b
an=c
ao=d
for{ap=16
K= *_i32(a,uint32(J))
aq=int32(uint32(an)>>(uint(ap)%32))|K<<(uint(ap)%32)
ar=base.I32_rotl(ao^(int32(uint32(aq*-862048943)>>17)|aq*380141568)*461845907,int32(13))*5-430675100
L=J+4
if uint32(L)<uint32(v){J=L
an=K
ao=ar
continue
}
break
break
}
e=L
g=K
f=ar
}
case 2:if h<4{e=b
g=c
f=d
}else{G=b
aj=c
ak=d
for{H= *_i32(a,uint32(G))
al=int32(uint32(aj)>>8)|H<<24
am=base.I32_rotl(ak^(int32(uint32(al*-862048943)>>17)|al*380141568)*461845907,int32(13))*5-430675100
I=G+4
if uint32(I)<uint32(v){G=I
aj=H
ak=am
continue
}
break
break
}
e=I
g=H
f=am
}
default:if h<4{e=b
g=c
f=d
}else{Q=b
aw=d
for{ax= *_i32(a,uint32(Q))
ay=base.I32_rotl(aw^(int32(uint32(ax*-862048943)>>17)|ax*380141568)*461845907,int32(13))*5-430675100
R=Q+4
if uint32(R)<uint32(v){Q=R
aw=ay
continue
}
break
break
}
e=R
g=c
f=ay
}
}
S=h&3
if S==0{k=g
l=f
n=j
}else{aJ=int32(*_u8(a,uint32(e)))
T=aJ<<24|int32(uint32(g)>>8)
az=j+1
if az==4{aA=(T*380141568|int32(uint32(T*-862048943)>>17))*461845907
U=aA
w=base.I32_rotl(aA^f,int32(13))*5-430675100
V=0
}else{U=T
w=f
V=az
}
if S==1{k=U
l=w
n=V
}else{aK=int32(*_u8(a,uint32(e)+1))
W=aK<<24|int32(uint32(U)>>8)
aB=V+1
if aB==4{aC=(W*380141568|int32(uint32(W*-862048943)>>17))*461845907
X=aC
x=base.I32_rotl(aC^w,int32(13))*5-430675100
Y=0
}else{X=W
x=w
Y=aB
}
if S==2{k=X
l=x
n=Y
}else{aL=int32(*_u8(a,uint32(e)+2))
Z=aL<<24|int32(uint32(X)>>8)
aD=Y+1
if aD!=4{k=Z
l=x
n=aD
}else{aE=(Z*380141568|int32(uint32(Z*-862048943)>>17))*461845907
k=aE
l=base.I32_rotl(aE^x,int32(13))*5-430675100
n=0
}
}
}
}
*_i32(a,uint32(l0))=l
*_i32(a,uint32(ab))=k&-256|n
return
}
func Fn3234(m*base.Module,l0 int32,l1 int32){a:=m.M
var af,ag,f,b,j,ah,ai,aj,ak,y,al,am,an,r,e,ao int32
var s,ap,z,aq,A,ar,as,at,au,t,B,C,av,D,E,aw int32
var ax,ay,F,d,G,az,aA,H,I,J,K,u,L,v,N,O int32
var c,aB,aC,aD,aE,w,aF,o,P,Q,k,aG,R,aH,p,S int32
var aI,aJ,aK,aL,aM,g,aN,aO,aP,aQ,aR,T,U,h,V,aS int32
var i,q,W,aT,aU,l,X,Y,Z,aa,x,ab,aV,aW,aX,aY int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,ac int32
var be,bf,bg,bh,ad,n,bi,bj,bk int32
var ae,bl,bm int64
af=m.G0
ag=m.G4
if af-ag<65536{goto i
}
f=m.G0
b=f+ -64
m.G0=b
j=0
*_i32(a,uint32(b)+52)=j
*_i32(a,uint32(b)+48)=j
*_i32(a,uint32(b)+44)=j
*_i32(a,uint32(b)+40)= -1
*_i32(a,uint32(b)+36)=j
Fn3096(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+28)
aj=int32(*_u8(a,uint32(l0)+24))
ak= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(b)+20)=ak
*_i32(a,uint32(f+-32))=f+ -20
*_i32(a,uint32(b)+16)=f+ -28
*_i32(a,uint32(b)+24)=f+ -12
*_i32(a,uint32(b)+28)=f+ -16
if aj==8{goto j
}
y=0
k:al=Fn11539(m,ai,y,9599234,f+-48)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto c
}
an= *_i32(a,uint32(b)+36)
r= *_i32(a,uint32(an))
e=r-32
Fn3096(m,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=r-24
ap= *_i32(a,uint32(s))
if ap==0{goto l
}
A= *_i32(a,uint32(b)+44)
if A==0{goto m
}
ae=Fn13638(m,A,f+-4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=int32(*_u8(a,uint32(b)+60))
if at==1{goto n
}
if uint64(ae-2147483648)<=18446744069414584319{goto o
}
H=base.I32_wrap_i64(ae)
*_i32(a,uint32(b)+40)=H
I= *_i32(a,uint32(b)+48)
if uint32(I)<uint32(H){goto p
}
J= *_i32(a,uint32(b)+44)
if J!=0{goto q
}
K=0
r:u=I
L=K
v=base.B2i32(J==0)
s:N= *_i32(a,uint32(b)+52)
O=0
*_i32(a,uint32(b)+60)=O
*_i32(a,uint32(b)+56)=O
c=r-28
Fn3088(m,f+-4,f+-8,N,u,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[17]))=aC
aD= *_i32(a,uint32(c))
if 0<aD{goto t
}
if v!=0{goto e
}
w=f+ -24
aF=m.G0
o=aF-16
m.G0=o
P=1
Q= *_i32(a,uint32(w))
if Q<0{p=P
goto f
}
if uint32(u)<uint32(Q){p=P
goto f
}
k=0
*_i32(a,uint32(c))=k
aG= *_i32(a,uint32(w))
Fn35785(m,k,k,o+12,N,aG,c)
a=m.M
R= *_i32(a,uint32(c))
if base.B2i32(R!=15)&base.B2i32(k<R)!=0{p=k
goto f
}
*_i32(a,uint32(c))=0
aH= *_i32(a,uint32(o)+12)
*_i32(a,uint32(w))=aH
p=1
f:m.G0=o+16
if p!=0{goto e
}
S= *_i32(a,uint32(b)+60)
if S!=0{goto u
}
v:aJ= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[17]))=aJ
aK= *_i32(a,uint32(c))
if aK<=0{goto e
}
Fn3104(m,e,8507228)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
d:ad= *_i32(a,uint32(b)+44)
if ad==0{goto c
}
n= *_i32(a,uint32(ad))
bi= *_i32(a,uint32(n)+24)
if bi!=0{goto w
}
Fn13804(m,n+8)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(n)+16)=4
bm=int64(*_i32(a,uint32(b)+40))
*_i64(a,uint32(n)+8)=bm
c:m.G0=b- -64
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:y=l0+16
goto k
l:z=0
Fn13876(m,z,8656298,z)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
m:ar= *_i32(a,uint32(b)+48)
u=ar
L=0
v=1
goto s
n:au=int32(*_u8(a,uint32(l0)+24))
t= *_i32(a,uint32(b)+44)
B=int32(*_u8(a,uint32(t)+8))
if B==10{goto x
}
D=t
E=B
y:switch E&255-2{case 0:goto z
case 1:goto A
case 2:goto B
case 3:goto C
case 4:goto D
case 5:goto E
case 6:goto F
case 7:goto G
case 8,9,13,15:goto H
case 10:goto I
case 11:goto J
case 12:goto K
case 14:goto L
case 16:goto M
case 17:goto N
default:F=8793884
}
O:d=F
b: *_i32(a,uint32(b))=d
if au==8{goto P
}
G=3
Q:Fn11510(m,G,8753489,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto c
M:F=8787396
goto O
A:d=8879606
goto b
z:d=8905609
goto b
H:base.Wasm_trap_unreachable()
for{}
N:d=8524527
goto b
L:d=9023364
goto b
K:d=9017202
goto b
E:d=8423666
goto b
J:d=8952703
goto b
I:d=8952984
goto b
G:d=8987399
goto b
D:d=8850815
goto b
C:d=8524692
goto b
B:d=8482294
goto b
F:aw= *_i32(a,uint32(D))
ax= *_i32(a,uint32(aw)+16)
ay= *_i32(a,uint32(ax)+4)
d=ay+20
goto b
x:C= *_i32(a,uint32(t))
av=int32(*_u8(a,uint32(C)+16))
D=C+8
E=av
goto y
P:G=2
goto Q
o: *(*int32)(unsafe.Add(a,_consts[17]))=1
Fn3097(m,0,9474557)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
p: *_i32(a,uint32(l1)+8)=2
goto c
q:K=f+ -24
goto r
t:Fn3104(m,e,9383014)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
e:aM= *_i32(a,uint32(s))
g=Fn33817(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(s))
aP= *_i32(a,uint32(b)+60)
aQ= *_i32(a,uint32(b)+56)
Fn33815(m,aO,g,aP,aQ,L,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if v==0{goto R
}
S:ab= *_i32(a,uint32(b)+60)
if ab!=0{goto T
}
U:aW= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[17]))=aW
aX= *_i32(a,uint32(c))
if 0<aX{goto V
}
aZ=Fn13257(m,9)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aZ
Fn3235(m,e,l1,g,13,9116005)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn3235(m,e,l1,g,12,8747107)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn3235(m,e,l1,g,11,8635301)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn3235(m,e,l1,g,1,8683834)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
Fn3235(m,e,l1,g,5,8424457)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn3235(m,e,l1,g,7,8424339)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn3235(m,e,l1,g,6,8424331)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn3235(m,e,l1,g,2,8711991)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
a9= *_i32(a,uint32(c))
if a9<=0{goto W
}
ac=255
X:be= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[17]))=be
bf= *_i32(a,uint32(c))
if 0<bf{goto Y
}
Fn11550(m,l1,8465209,8,base.I64_extend_i32_u(base.B2i32(base.I32_extend8_s(ac)==1)))
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto d
u:Fn11415(m,S)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto v
R:T= *_i32(a,uint32(b)+60)
U= *_i32(a,uint32(b)+56)
h= *_i32(a,uint32(b)+40)
V=0
aS=m.G0
i=aS-16
m.G0=i
*_i32(a,uint32(i)+8)=V
if h<V{x=h
goto h
}
if U<h{x=h
goto h
}
q=0
if h==q{l=q
goto g
}
if U<=h{l=h
goto g
}
W=T+h<<1
aT=int32(*_u16(a,uint32(W-2)))
if aT&64512!=55296{l=h
goto g
}
aU=int32(*_u16(a,uint32(W)))
l=h-base.B2i32(aU&64512==56320)
g:Fn35787(m,q,q,i+12,T,l,i+8)
a=m.M
X= *_i32(a,uint32(i)+12)
Y= *_i32(a,uint32(i)+8)
if 0<Y{goto Z
}
Z=X
aa:if Y!=15{goto ab
}
aa=X
ac:x=aa
h:m.G0=i+16
*_i32(a,uint32(b)+40)=x
goto S
Z:Z=l
goto aa
ab:aa=Z
goto ac
T:Fn11415(m,ab)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto U
V:Fn3104(m,e,9062146)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
W:ba= *_i32(a,uint32(g))
bb= *_i32(a,uint32(ba)+48)
bc=m.T0[bb].(func(*base.Module,int32,int32)int32)(m,g,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
ac=bc
goto X
Y:Fn3104(m,e,9480348)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
w:bl=int64(*_i32(a,uint32(b)+40))
Fn11616(m,n,bl)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto c
goto c
}
func Fn4331(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var au,E,bi,o,F,p,bj,av,bk,bl,bm,f,G,aw,ax,H int32
var ay,az,bn,aA,aB,aC,I,J,q,K,L,N,r,aD,aE,O int32
var s,P,aF,Q,aG,g,aH,aI,aJ,bo,aK,t,u,h,R,d int32
var v,S,aL,aM,e,aN,aO,aP,aQ,T,U,i,j,b,w,aR int32
var x,V,y,bp,aS,bq,br,bs,k,W,aT,aU,X,Y,Z,aV int32
var aW,z,aX,aY,bt,aZ,a0,aa,ab,l,c,ac,A,ad,B,bu int32
var a1,bv,bw,bx,n,ae,a2,a3,af,a4,a5,a6,by,a7,bz,ag int32
var bA,ah,ai,a8,a9,ba,aj,bb,bB,ak,al,am,an,ao,ap,bc int32
var aq,bd,ar,be,bf,as,bg,bh,C,bC,bD,D,at,bE,bF int32
_=bE
au=l2-l3
E=l0+au<<2
bi=base.B2i32(uint32(l1)<=uint32(E))
if uint32(l1)<=uint32(E){goto m
}
if uint32(l2)<=uint32(l3){goto n
}
if uint32(l2)<uint32(l4){goto o
}
o=l4-l3
F=o<<1
if l3==l5{goto p
}
av=Fn4328(m,l3,F)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if av!=0{f=av
goto b
}
bl=Fn4330(m,l3)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
G=bl
aw=l4
ax=l3
q:if G!=0{H=G
ay=aw
az=ax
goto f
}
return 2
c:if l5!=D{goto r
}
g:return at
h:bC=Fn4345(m,C,bh-C,l6,bi)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
D=C
at=bC
goto c
m:bh=l2
C=l3
goto h
i:I=aA
J=aB
q=aC
K=0
L=128
N=72
r=E
s:aD= -1
aE=base.B2i32(uint32(l1)<=uint32(l0))
if aE==0{goto t
}
g=aD
u:aH=13
aI=g-L
aJ=(r-l0)>>2+1
bo=base.I32_div_u_s(K^-1,aJ)
if uint32(bo)<uint32(aI){D=q
at=aH
goto c
}
aK=aI*aJ+K
if aE==0{goto v
}
aq=I
bd=J
ar=q
be=aK
bf=N
as=r
w:bg=1
if uint32(as)<uint32(l1){I=aq
J=bd
q=ar
K=be+bg
L=g+bg
N=bf
r=as
goto s
}
bh=aq
C=ar
goto h
n:aA=l2
aB=l4
aC=l3
goto i
f:bn=45
*_u8(a,uint32(H))=uint8(bn)
aA=H+1
aB=ay
aC=az
goto i
o:H=l2
ay=l4
az=l3
goto f
b:G=o+f
aw=f+F
ax=f
goto q
p:p=Fn4327(m,F)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if p==0{goto x
}
if o==0{f=p
goto b
}
base.MemoryCopy(m,p,l3,o)
f=p
goto b
a:return 0
x:return 2
t:O=l0
s=aD
y:P= *_i32(a,uint32(O))
if uint32(P)<uint32(s){goto z
}
aF=s
A:if uint32(P)<uint32(L){goto B
}
Q=aF
C:aG=O+4
if uint32(aG)<uint32(l1){O=aG
s=Q
goto y
}
g=Q
goto u
z:aF=P
goto A
B:Q=s
goto C
v:t=I
u=J
h=q
R=aK
d=N
v=r
S=l0
D:aL= *_i32(a,uint32(S))
if uint32(aL)<uint32(g){goto E
}
e=R
F:if aL==g{goto G
}
ak=t
al=u
am=h
an=e
ao=d
ap=v
H:bc=S+4
if uint32(bc)<uint32(l1){t=ak
u=al
h=am
R=an
d=ao
v=ap
S=bc
goto D
}
aq=ak
bd=al
ar=am
be=an
bf=ao
as=ap
goto w
E:aM=R+1
if aM==0{D=h
at=aH
goto c
}
e=aM
goto F
G:aN=26
aO=36
aP=d+aN
if uint32(aP)<=uint32(aO){goto I
}
aQ=aO-d
J:if 36<=uint32(d){goto K
}
T=aQ
L:if uint32(e)<uint32(T){goto M
}
U=t
i=72
j=u
b=h
w=T
aR=e
N:if uint32(U)<uint32(j){goto O
}
x=j-b
V=x<<1
if l5==b{goto P
}
aS=Fn4328(m,b,V)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if aS!=0{k=aS
goto d
}
br=Fn4330(m,b)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
W=br
aT=j
aU=b
Q:if W!=0{X=W
Y=aT
Z=aU
goto j
}
return 2
k:if uint32(ab)<uint32(l){goto R
}
A=l-c
ad=A<<1
if l5==c{goto S
}
a1=Fn4328(m,c,ad)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if a1!=0{n=a1
goto e
}
bw=Fn4330(m,c)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
ae=bw
a2=l
a3=c
T:if ae!=0{af=ae
a4=a2
a5=a3
goto l
}
return 2
I:aQ=aN
goto J
K:T=1
goto L
M:ab=t
l=u
c=h
ac=e
goto k
U:ab=aZ
l=Y
c=Z
ac=z
goto k
j:aV=aR-w
aW=36-w
z=base.I32_div_u_s(aV,aW)
aX=aV-z*aW+w
if uint32(aX)<26{goto V
}
aY=0
W:bt=aX+aY+22
*_u8(a,uint32(X))=uint8(bt)
aZ=X+1
if uint32(i)<uint32(aP){goto X
}
a0=26
Y:if uint32(d)<uint32(i){goto Z
}
aa=1
aa:if uint32(aa)<=uint32(z){U=aZ
i=i+36
j=Y
b=Z
w=aa
aR=z
goto N
}
goto U
O:X=U
Y=j
Z=b
goto j
d:W=x+k
aT=k+V
aU=k
goto Q
P:y=Fn4327(m,V)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if y==0{goto ab
}
if x==0{k=y
goto d
}
base.MemoryCopy(m,y,b,x)
k=y
goto d
ab:return 2
V:aY=75
goto W
X:a0=i+(0-d)
goto Y
Z:aa=a0
goto aa
l:if uint32(ac)<26{goto ac
}
a6=0
ad:by=ac+a6+22
*_u8(a,uint32(af))=uint8(by)
a7=(v-l0)>>2
if a7==au{goto ae
}
ag=int32(uint32(e)>>1)
af:bA=base.I32_div_u_s(ag,a7+1)
ah=bA+ag
if uint32(ah)<456{goto ag
}
ai=ah
a8=0
ah:a9=a8+36
ba=base.I32_div_u_s(ai,int32(35))
if 15959<uint32(ai){ai=ba
a8=a9
goto ah
}
aj=ba
bb=a9
ai:bB=base.I32_div_u_s(aj*36&65532,(aj+38)&65535)
ak=af+1
al=a4
am=a5
an=0
ao=bb+bB
ap=v+4
goto H
R:af=ab
a4=l
a5=c
goto l
e:ae=A+n
a2=ad+n
a3=n
goto T
S:B=Fn4327(m,ad)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if B==0{goto aj
}
if A==0{n=B
goto e
}
base.MemoryCopy(m,B,c,A)
n=B
goto e
aj:return 2
ac:a6=75
goto ad
ae:bz=base.I32_div_u_s(e,int32(700))
ag=bz
goto af
ag:aj=ah
bb=0
goto ai
r:bE=Fn4330(m,D)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto g
goto g
}
func Fn4428(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,a3,d,ab,a4,E,a5,a6,ac,ad,a7,f,F,a8,a9,ae int32
var af,ba,e,G,ag,ah,ai,bb,bc,A,bd,be,q,bf,bg,bh int32
var aj,bi,H,bj,bk,ak,n,bl,al,bm,I,bn,bo,am,an,bp int32
var ao,B,bq,br,ap,w,bs,bt,aq,bu,ar,bv,bw,g,c,as int32
var at,au,r,av,x,h,b,o,bx,by,aw,J,ax,ay,bz,az int32
var bA,K,y,bB,L,N,O,aA,aB,aC,P,aD,Q,aE,R,bC int32
var i,aF,j,S,k,aG,aH,aI,s,T,C,bD,t,aJ,bE,bF int32
var aK,bG,aL,U,V,W,X,aM,bH,Y,aN,Z,p,z,bI,bJ int32
var aO,aP,bK,bL,aQ,u,D,bM,aR,aa,v,aS,bN,aT,bO,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,bP int32
l=0
a3=m.G0
d=a3-16
m.G0=d
ab= *_i32(a,uint32(l0)+28)
if ab&-2!=2{goto q
}
E=l0+48
a5=int32(*_u8(a,uint32(l0)+56))
if a5==6{goto r
}
ac=1
ad=Fn11520(m,E,ac)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if ad==0{aU=E
aV=ac
goto j
}
f=ad
s:F=l0- -64
a8=int32(*_u8(a,uint32(l0)+72))
if a8==6{goto t
}
ae=2
af=Fn11520(m,F,ae)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if af==0{aU=F
aV=ae
goto j
}
e=af
u:if ab==2{A=l
goto f
}
G=l0+80
ag=int32(*_u8(a,uint32(l0)+88))
if ag!=6{goto v
}
bc= *_i32(a,uint32(G))
A=bc
f:bd= *_i32(a,uint32(e)+16)
if bd==0{goto w
}
q=Fn4414(m,A,3)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if q==0{goto e
}
bg= *_i32(a,uint32(q))
if uint32(bg-21)<=4{goto x
}
an=0
*_i32(a,uint32(d)+4)=an
bp= *_i32(a,uint32(f)+16)
ao=4
B=Fn4756(m,f+20,bp,q,23248256,an,ao,d+ao)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(e)+16)
ap=4
w=Fn4756(m,e+20,br,q,23248256,0,ap,d+ap)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(w)+16)
if bt!=0{g=B
c=w
goto c
}
aq= *_i32(a,uint32(B)+4)
if aq&64!=0{goto k
}
if aq&128!=0{goto y
}
Fn11415(m,B)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
k:ar= *_i32(a,uint32(w)+4)
if ar&64!=0{goto l
}
if ar&128!=0{goto z
}
Fn11415(m,w)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
l:Fn11516(m,2)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
e:m.G0=d+16
return
m:Fn11503(m,a2,a1,0,a0,aZ)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto e
q:Fn11502(m,2,3)
a=m.M
a4=m.ExcPending
if a4==0{aZ=l
a0=l
a1=l
a2=1
goto m
}
a:return
n:aZ=aW
a0=aY
a1=aX
a2=9
goto m
j:aW=aU
aX=aV
aY=4
goto n
r:a6= *_i32(a,uint32(E))
f=a6
goto s
t:a9= *_i32(a,uint32(F))
e=a9
goto u
v:if ag==1{A=l
goto f
}
ah=3
ai=Fn11520(m,G,ah)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ai!=0{A=ai
goto f
}
aW=G
aX=ah
aY=5
goto n
w:Fn11516(m,2)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto e
c:as= *_i32(a,uint32(g)+16)
at= *_i32(a,uint32(c)+16)
if uint32(as)<uint32(at){v=l
goto b
}
au=20
r=c+au
av=g+au
x=av+as
h=av
b=at
o=l
A:switch b{case 0:D=h
goto o
case 1:goto B
default:}
aw=x-h
if uint32(aw)<uint32(b){v=o
goto b
}
if base.B2i32(1023<uint32(aw))&base.B2i32(9<=uint32(b))==0{goto C
}
R=0
bC=m.G0
i=bC-1024
m.G0=i
aF=b-1
if uint32(x-h)<=uint32(aF){goto D
}
j=b+1
S= -1024
E:k=i+S
*_i32(a,uint32(k+1052))=j
*_i32(a,uint32(k+1048))=j
*_i32(a,uint32(k+1044))=j
*_i32(a,uint32(k+1040))=j
*_i32(a,uint32(k+1036))=j
*_i32(a,uint32(k+1032))=j
*_i32(a,uint32(k+1028))=j
*_i32(a,uint32(k+1024))=j
aG=S+32
if aG!=0{S=aG
goto E
}
aH=3
aI=b&aH
if uint32(aH)<=uint32(aF){goto F
}
V=R
G:W=b-V
X=r+V
aM=aI
H:bH=int32(*_u8(a,uint32(X)))
*_i32(a,uint32(i+bH<<2))=W
Y=1
aN=aM-Y
if aN!=0{W=W-Y
X=X+Y
aM=aN
goto H
}
I:Z=x-b
if uint32(Z)<uint32(h){goto J
}
p=h
K:z=0
L:bI=int32(*_u8(a,uint32(r+z)))
bJ=int32(*_u8(a,uint32(p+z)))
if bI!=bJ{goto M
}
aO=z+1
if b!=aO{z=aO
goto L
}
u=p
d:m.G0=i+1024
D=u
o:if D==0{v=o
goto b
}
bM= *_i32(a,uint32(c)+16)
aR=D
aa=bM
N:h=aR+aa
b=aa
o=o+1
goto A
x:bh=int32(*_u8(a,uint32(f)+5))
if bh&2!=0{n=f
goto g
}
aj=0
*_i32(a,uint32(d)+12)=aj
bi= *_i32(a,uint32(f)+16)
H=Fn4756(m,f+20,bi,q,23248256,aj,4,d+12)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(d)+12)
if bk!=0{n=H
goto g
}
ak= *_i32(a,uint32(f)+4)
if ak&64!=0{n=H
goto g
}
*_i32(a,uint32(f)+4)=ak|512
n=H
g:bl=int32(*_u8(a,uint32(e)+5))
if bl&2!=0{goto O
}
al=0
*_i32(a,uint32(d)+8)=al
bm= *_i32(a,uint32(e)+16)
I=Fn4756(m,e+20,bm,q,23248256,al,4,d+8)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo= *_i32(a,uint32(d)+8)
if bo!=0{g=n
c=I
goto c
}
am= *_i32(a,uint32(e)+4)
if am&64!=0{g=n
c=I
goto c
}
*_i32(a,uint32(e)+4)=am|512
g=n
c=I
goto c
O:g=n
c=e
goto c
y:Fn38023(m,B)
a=m.M
goto k
z:Fn38023(m,w)
a=m.M
goto l
b:if g==f{goto h
}
aS= *_i32(a,uint32(g)+4)
if aS&64!=0{goto h
}
if aS&128!=0{goto P
}
Fn11415(m,g)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
h:if c==e{goto i
}
aT= *_i32(a,uint32(c)+4)
if aT&64!=0{goto i
}
if aT&128!=0{goto Q
}
Fn11415(m,c)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
i: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(v)
goto e
B:bx=int32(*_i8(a,uint32(r)))
by=Fn37982(m,h,bx,x-h)
a=m.M
D=by
goto o
C:J=x-b
if uint32(J)<uint32(h){v=o
goto b
}
ax=b-2
ay=1
bz=int32(*_i8(a,uint32(r)))
az=b-ay
bA=int32(*_u8(a,uint32(r+az)))
K=h
R:y=Fn37982(m,K,bz,J+ay-K)
a=m.M
if y==0{v=o
goto b
}
bB=int32(*_u8(a,uint32(y+az)))
if bB==bA{goto S
}
T:aE=y+1
if uint32(aE)<=uint32(J){K=aE
goto R
}
v=o
goto b
S:L=0
if ax==L{Q=L
goto p
}
N=c+21
O=y+1
aA=ax
U:aB=int32(*_u8(a,uint32(N)))
aC=int32(*_u8(a,uint32(O)))
if aB==aC{goto V
}
Q=aB-aC
p:if Q==0{aR=y
aa=b
goto N
}
goto T
V:P=1
aD=aA-P
if aD!=0{N=N+P
O=O+P
aA=aD
goto U
}
Q=L
goto p
D:u=R
goto d
F:s=b
T=R
W:C=r+T
bD=int32(*_u8(a,uint32(C)))
t=2
*_i32(a,uint32(i+bD<<(uint(t)%32)))=s
aJ=1
bE=int32(*_u8(a,uint32(C+aJ)))
*_i32(a,uint32(i+bE<<(uint(t)%32)))=s-aJ
bF=int32(*_u8(a,uint32(C+t)))
*_i32(a,uint32(i+bF<<(uint(t)%32)))=s-t
aK=3
bG=int32(*_u8(a,uint32(C+aK)))
*_i32(a,uint32(i+bG<<(uint(t)%32)))=s-aK
aL=4
U=T+aL
if b&-4!=U{s=s-aL
T=U
goto W
}
if aI==0{goto I
}
V=U
goto G
J:u=0
goto d
X:u=aP
goto d
M:if b==z{goto Y
}
aP=0
if p==Z{u=aP
goto d
}
bK=int32(*_u8(a,uint32(p+b)))
bL= *_i32(a,uint32(i+bK<<2))
aQ=p+bL
if uint32(aQ)<=uint32(Z){p=aQ
goto K
}
goto X
Y:u=p
goto d
P:Fn38023(m,g)
a=m.M
goto h
Q:Fn38023(m,c)
a=m.M
goto i
}
func Fn5816(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,O,P,Q,r,R,S,c,e,T,U,V,g,W,X int32
var Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,aq,ar,as,at,s,au,d,k,av,t,l,u,h,i int32
var v,aw,ax,w,n,x,o,j,ay,p,f,y,az,aA,aB,aC int32
var aD,aE,z,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR int32
var A,aS,aT,aU,aV,aW,aX,B,aY,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,a7,C,D,a8,E,a9,F,ba,bb,G,bc,H,bd,I,be int32
var bf,bg,bh,bi,bj,J,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var bu int32
var K,bv,bw,q,bx,L int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=U,X,aa,ag,aj,ar,aB,aK,aQ,aU,a3,bi,bl,bq,bt,bv
N=m.G0
b=N-80
m.G0=b
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+64)=b+72
P=Fn11538(m,O,8805266,b- -64)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto b
}
r= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(r)+20)
S= *_i32(a,uint32(R))
c=r-S
e= *_i32(a,uint32(c))
if e==0{goto j
}
g=int32(*_u16(a,uint32(e)+122))
if g&64!=0{goto k
}
if g&8!=0{goto l
}
ac=int32(*(*uint8)(unsafe.Add(a,_consts[18])))
if ac!=1{goto d
}
ad= *_i32(a,uint32(e)+104)
ae=int32(*_u8(a,uint32(ad)+268))
if ae&128!=0{goto d
}
af= *(*int32)(unsafe.Add(a,_consts[19]))
ag=Fn11991(m,af,0,8739381,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
b:m.G0=b+80
return
a:return
j:T= *(*int32)(unsafe.Add(a,_consts[19]))
U=Fn11991(m,T,0,8521345,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
k:W= *(*int32)(unsafe.Add(a,_consts[19]))
X=Fn11991(m,W,0,8579243,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
l:Z= *(*int32)(unsafe.Add(a,_consts[19]))
aa=Fn11991(m,Z,0,8738948,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
d:if g&4!=0{goto m
}
if g&256!=0{goto n
}
f=e
o:L= *_i64(a,uint32(b)+72)
if L!=8192{goto p
}
A= *_i32(a,uint32(f)+16)
if A&8192!=0{goto q
}
if A&4096==0{goto e
}
aS=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if aS==0{goto r
}
aW=Fn5897(m,f,b+68,1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto e
}
B= *_i32(a,uint32(c))
aY= *_i32(a,uint32(B)+104)
aZ= *_i32(a,uint32(aY))
a0= *_i32(a,uint32(B)+48)
*_i32(a,uint32(b)+32)=a0
*_i32(a,uint32(b)+36)=aZ
a1= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+40)=a1
a2= *(*int32)(unsafe.Add(a,_consts[19]))
a3=Fn11991(m,a2,0,8632003,b+32)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(b)+68)
Fn11415(m,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
m:ai= *(*int32)(unsafe.Add(a,_consts[19]))
aj=Fn11991(m,ai,0,8946784,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
n:al= *_i32(a,uint32(e)+104)
*_i32(a,uint32(b)+68)=al
am=Fn5895(m,b+68)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am== -1{goto s
}
at= *_i32(a,uint32(b)+68)
s=at+40
au= *_i32(a,uint32(c))
d= *_i32(a,uint32(au)+48)
K= *_i64(a,uint32(d)+8)
if K==0{goto t
}
q=K
u:k= *_i32(a,uint32(s)+16)
av= *_i32(a,uint32(s)+12)
t= *_i32(a,uint32(k+(av|base.I32_wrap_i64(q))<<2))
if t== -1{goto v
}
l=t+k
u= *_i32(a,uint32(l)+24)
if u==d{o=l
goto f
}
h=l
i=u
w:bx= *_i64(a,uint32(h)+16)
if bx!=q{goto c
}
if i==0{goto c
}
v= *_i32(a,uint32(i)+16)
aw= *_i32(a,uint32(d)+16)
if v!=aw{goto c
}
ax=Fn37983(m,i+20,d+20,v)
a=m.M
if ax==0{o=h
goto f
}
c:w= *_i32(a,uint32(h)+12)
if w== -1{goto x
}
n=w+k
x= *_i32(a,uint32(n)+24)
if x!=d{h=n
i=x
goto w
}
o=n
f:j=o
g:if j!=0{goto y
}
p=0
z: *_i32(a,uint32(c))=p
f=p
goto o
s:ao= *_i32(a,uint32(b)+68)
ap= *_i32(a,uint32(ao))
*_i32(a,uint32(b)+48)=ap
aq= *(*int32)(unsafe.Add(a,_consts[21]))
ar=Fn11991(m,aq,0,8889906,b+48)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
t:bv=Fn13772(m,d)
a=m.M
bw= *_i64(a,uint32(d)+8)
q=bw
goto u
v:j=0
goto g
x:j=0
goto g
y:ay= *_i32(a,uint32(j))
p=ay
goto z
A: *_i32(a,uint32(l1)+8)=3
goto b
B:bs= *(*int32)(unsafe.Add(a,_consts[19]))
bt=Fn11991(m,bs,0,9070045,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto b
C:bp= *(*int32)(unsafe.Add(a,_consts[19]))
bq=Fn11991(m,bp,0,9066371,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto b
h:D= *_i32(a,uint32(c))
a8= *_i32(a,uint32(D)+16)
*_i32(a,uint32(D)+20)=a8
E= *_i32(a,uint32(c))
a9= *_i32(a,uint32(E)+16)
*_i32(a,uint32(E)+16)=a9& -61441
F= *_i32(a,uint32(c))
ba= *_i32(a,uint32(F)+16)
*_i32(a,uint32(F)+16)=ba|C
bb= *_i32(a,uint32(c))
G= *_i32(a,uint32(bb)+104)
bc=int32(*_u16(a,uint32(G)+268))
H=2
bd=bc|H
*_u16(a,uint32(G)+268)=uint16(bd)
I= *_i32(a,uint32(c))
be=int32(*_u16(a,uint32(I)+122))
bf=be|H
*_u16(a,uint32(I)+122)=uint16(bf)
bg= *_i32(a,uint32(c))
bh= *_i32(a,uint32(bg)+104)
bi=Fn5833(m,bh,b+68)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
J= *_i32(a,uint32(b)+68)
if J==0{goto A
}
*_i32(a,uint32(b))=J
bk= *(*int32)(unsafe.Add(a,_consts[21]))
bl=Fn11991(m,bk,0,8635152,b)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(b)+68)
Fn11415(m,bn)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto b
p:if L!=4096{goto B
}
y= *_i32(a,uint32(f)+16)
if y&4096!=0{goto D
}
if y&8192==0{goto i
}
az=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if az==0{goto E
}
aD=Fn5897(m,f,b+68,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto i
}
z= *_i32(a,uint32(c))
aF= *_i32(a,uint32(z)+104)
aG= *_i32(a,uint32(aF))
aH= *_i32(a,uint32(z)+48)
*_i32(a,uint32(b)+16)=aH
*_i32(a,uint32(b)+20)=aG
aI= *_i32(a,uint32(b)+68)
*_i32(a,uint32(b)+24)=aI
aJ= *(*int32)(unsafe.Add(a,_consts[19]))
aK=Fn11991(m,aJ,0,8624283,b+16)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+68)
Fn11415(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
D: *_i32(a,uint32(l1)+8)=3
goto b
i:aO=int32(*(*uint8)(unsafe.Add(a,_consts[20])))
if aO!=0{C=4096
goto h
}
aP= *(*int32)(unsafe.Add(a,_consts[19]))
aQ=Fn11991(m,aP,0,9066232,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
E:aA= *(*int32)(unsafe.Add(a,_consts[19]))
aB=Fn11991(m,aA,0,8544171,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
q: *_i32(a,uint32(l1)+8)=3
goto b
e:a7=int32(*(*uint8)(unsafe.Add(a,_consts[22])))
if a7==0{goto C
}
C=8192
goto h
r:aT= *(*int32)(unsafe.Add(a,_consts[19]))
aU=Fn11991(m,aT,0,8544029,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
goto b
}
func Fn6959(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bm,b,k,ad,bn,ae,bo,af,l,bp,ag,bq,br,D,bs,ah int32
var bt,E,F,bu,bv,G,bw,bx,by,bz,bA,ai,aj,ak,al,bB int32
var bC,am,H,an,ao,bD,d,bE,ap,e,bF,I,bG,u,J,aq int32
var ar,as,K,at,au,av,L,aw,ax,ay,N,az,f,g,i,q int32
var bH,O,v,w,P,aA,Q,aB,aC,R,x,y,S,aD,aE,aF int32
var T,z,U,aG,V,aH,aI,W,h,j,aJ,A,r,X,aK,aL int32
var aM,bI,aN,aO,aP,aQ,aR,Y,aS,aT,aU,aV,bJ,aW,Z,aX int32
var B,s,aa,aY,aZ,a0,bK,a1,a2,a3,a4,a5,ab,a6,a7,a8 int32
var a9,bL,ba,ac,bb,bc,n,o,bd,bM,be,bN,t,bO,bf,C int32
var bP,bQ,bg,bR,bS,bT,bU,p,bh,bV,bi,bW,bj,c,bk int32
var bX,bY,bZ,b0,b1,bl int64
bm=m.G0
b=bm-4112
m.G0=b
k= *_i32(a,uint32(l0)+uint32(_consts[23]))
if k!=0{goto p
}
q: *_i64(a,uint32(l0)+uint32(_consts[24]))=0
af=0
*_u8(a,uint32(l0)+uint32(_consts[25]))=uint8(af)
*_u16(a,uint32(l0)+uint32(_consts[26]))=uint16(af)
l= -1
bp= *_i32(a,uint32(l0)+uint32(_consts[27]))
ag=1
bq=Fn6486(m,bp,ag,ag)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
if bq== -1{c=l
goto a
}
D= *_i32(a,uint32(l0)+uint32(_consts[27]))
bs= *_i32(a,uint32(D))
ah=Fn11218(m,bs)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
E=255
F=ah&E
bu=base.B2i32(F==E)
if bu==0{goto r
}
s: *_i32(a,uint32(l1))=base.I32_extend8_s(ah)
if F==E{c=l
goto a
}
if F==45{goto t
}
bQ= *_i32(a,uint32(l0)+uint32(_consts[27]))
bg=l0+82006
bR=Fn6487(m,bQ,bg,1024,b+16)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
if bR<0{c=l
goto a
}
bT= *_i32(a,uint32(l1))
if bT!=43{goto u
}
b1=int64(*_u32(a,uint32(b)+16))
bl=b1
v: *_i64(a,uint32(l0)+uint32(_consts[24]))=bl
p= *_i32(a,uint32(l0)+uint32(_consts[23]))
if p!=0{goto w
}
x:bj=0
*_u16(a,uint32(l0)+uint32(_consts[26]))=uint16(bj)
c=bj
a:m.G0=b+4112
return c
p:ad= *_i32(a,uint32(k)+4)
if ad&64!=0{goto g
}
bn= *_i32(a,uint32(k))
ae=bn-1
*_i32(a,uint32(k))=ae
if ae!=0{goto g
}
if ad&128!=0{goto y
}
Fn11415(m,k)
a=m.M
bo=m.ExcPending
if bo!=0{goto b
}
g: *_i32(a,uint32(l0)+uint32(_consts[23]))=0
goto q
y:Fn38023(m,k)
a=m.M
goto g
b:return 0
r:bv= *_i32(a,uint32(D)+196)
*_i32(a,uint32(D)+196)=bv+1
goto s
t:G= *_i32(a,uint32(l0)+uint32(_consts[27]))
bw= *_i32(a,uint32(G))
bx=Fn11221(m,bw,b+16,4096,b+12)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if bx==0{c=l
goto a
}
bz= *_i32(a,uint32(G)+196)
bA= *_i32(a,uint32(b)+12)
*_i32(a,uint32(G)+196)=bz+bA
ai=int32(*_u8(a,uint32(b)+19))
aj=int32(*_u8(a,uint32(b)+18))
ak=int32(*_u8(a,uint32(b)+17))
al=int32(*_u8(a,uint32(b)+16))
if al!=77{goto d
}
if ak&255!=79{goto d
}
if aj&255!=86{goto d
}
if ai&255!=69{goto d
}
bB=int32(*_u8(a,uint32(b)+20))
if bB!=68{goto d
}
bC=int32(*_u8(a,uint32(b)+21))
if bC==32{goto z
}
d:if al!=65{goto e
}
if ak&255!=83{goto e
}
if aj&255!=75{goto e
}
if ai&255!=32{goto e
}
am=2
H=b+16|4
A:an=32
ao=Fn37989(m,H,an)
a=m.M
bD=int32(*_u8(a,uint32(ao)))
if bD==an{goto B
}
d=0
C:if d==0{c=l
goto a
}
bE=0
*_u8(a,uint32(d))=uint8(bE)
ap=1
e=d+ap
bF=Fn37997(m,e)
a=m.M
I=Fn37984(m,e,58,bF+ap)
a=m.M
if I==0{c=l
goto a
}
bG=0
*_u8(a,uint32(I))=uint8(bG)
*_i32(a,uint32(l0)+uint32(_consts[28]))=am
u=l0+83052
J=254
if(u^e)&3!=0{goto D
}
if e&3==0{goto E
}
aq=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(l0)+uint32(_consts[29]))=uint8(aq)
if aq==0{goto F
}
ar=l0+83053
as=253
K=d+2
if K&3==0{goto G
}
at=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(l0)+uint32(_consts[30]))=uint8(at)
if at==0{h=as
j=ar
goto c
}
au=l0+83054
av=252
bk=3
L=d+bk
if L&bk==0{goto H
}
aw=int32(*_u8(a,uint32(L)))
*_u8(a,uint32(l0)+uint32(_consts[31]))=uint8(aw)
if aw==0{h=av
j=au
goto c
}
ax=l0+83055
ay=251
N=d+4
if N&3==0{goto I
}
az=int32(*_u8(a,uint32(N)))
*_u8(a,uint32(l0)+uint32(_consts[32]))=uint8(az)
if az==0{h=ay
j=ax
goto c
}
f=250
g=l0+83056
i=d+5
q=1
f:if q==0{W=g
goto j
}
bH=int32(*_u8(a,uint32(i)))
if bH==0{goto J
}
if uint32(f)<4{x=f
y=g
S=i
goto k
}
O=f
v=g
w=i
K:P= *_i32(a,uint32(w))
aA= -2139062144
if(16843008-P|P)&aA!=aA{aD=O
aE=v
aF=w
goto L
}
*_i32(a,uint32(v))=P
Q=4
aB=v+Q
aC=w+Q
R=O-Q
if 3<uint32(R){O=R
v=aB
w=aC
goto K
}
x=R
y=aB
S=aC
k:if x==0{W=y
goto j
}
aD=x
aE=y
aF=S
L:T=aD
z=aE
U=aF
M:aG=int32(*_u8(a,uint32(U)))
*_u8(a,uint32(z))=uint8(aG)
if aG==0{goto N
}
V=1
aH=z+V
aI=T-V
if aI!=0{T=aI
z=aH
U=U+V
goto M
}
W=aH
j:h=0
j=W
c:if h!=0{goto O
}
P:aJ=I+1
*_i32(a,uint32(l0)+uint32(_consts[33]))=aJ+(e^ -1)
A=H
l:r=A+1
X=int32(*_i8(a,uint32(A)))
aK=X&255
if aK==32{A=r
goto l
}
if 4294967290<uint32(X-14){A=r
goto l
}
aL=1
switch aK-43{case 0:aM=aL
goto m
default:case 2:goto Q
}
aN=r-1
aO=X
aP=aL
R:aQ=0
aR=aO-48
if uint32(aR)<=9{goto S
}
Z=aQ
T:if aP!=0{goto U
}
aX=Z
V: *_u16(a,uint32(l0)+uint32(_consts[34]))=uint16(aX)
B=aJ
n:s=B+1
aa=int32(*_i8(a,uint32(B)))
aY=aa&255
if aY==32{B=s
goto n
}
if 4294967290<uint32(aa-14){B=s
goto n
}
aZ=1
switch aY-43{case 0:a0=aZ
goto o
default:case 2:goto W
}
a1=s-1
a2=aa
a3=aZ
X:a4=0
a5=a2-48
if uint32(a5)<=9{goto Y
}
ac=a4
Z:if a3!=0{goto aa
}
bb=ac
ab: *_u16(a,uint32(l0)+uint32(_consts[35]))=uint16(bb)
c=1
goto a
e:bc=Fn37997(m,b+16)
a=m.M
n=bc-2
o= *_i32(a,uint32(l0)+uint32(_consts[23]))
if o!=0{goto ac
}
ad:if n<=0{goto ae
}
t=Fn11462(m,(bc+26)&-8)
a=m.M
bO=m.ExcPending
if bO!=0{goto b
}
*_i32(a,uint32(t)+16)=n
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
bf=t+20
if n!=0{goto af
}
ag: *_i32(a,uint32(l0)+uint32(_consts[23]))=t
C=0
*_u8(a,uint32(n+bf))=uint8(C)
if uint32(n)<11{c=C
goto a
}
bY= *_i64(a,uint32(b)+16)
bZ= *_i64(a,uint32(b)+19)
if bY^4923073571147041859|(bZ^5645067812788851795)!=0{c=C
goto a
}
bP=1
*_u16(a,uint32(l0)+uint32(_consts[26]))=uint16(bP)
c=C
goto a
z:bX= *_i64(a,uint32(l0)+uint32(_consts[36]))
*_i64(a,uint32(l0)+uint32(_consts[36]))=bX+1
am=1
H=b+16|6
goto A
B:d=ao
goto C
D:x=J
y=u
S=e
goto k
E:f=J
g=u
i=e
q=1
goto f
F:h=J
j=u
goto c
G:f=as
g=ar
i=K
q=1
goto f
H:f=av
g=au
i=L
q=1
goto f
I:f=ay
g=ax
i=N
q=1
goto f
J:h=f
j=g
goto c
N:h=T
j=z
goto c
O:base.MemoryFill(m,j,int32(0),h)
goto P
m:bI=int32(*_i8(a,uint32(r)))
aN=r
aO=bI
aP=aM
goto R
Q:aM=0
goto m
S:Y=aN+1
aS=aR
aT=aQ
ah:aU=10
aV=aT*aU-aS
bJ=int32(*_i8(a,uint32(Y)))
aW=bJ-48
if uint32(aW)<uint32(aU){Y=Y+1
aS=aW
aT=aV
goto ah
}
Z=aV
goto T
U:aX=0-Z
goto V
o:bK=int32(*_i8(a,uint32(s)))
a1=s
a2=bK
a3=a0
goto X
W:a0=0
goto o
Y:ab=a1+1
a6=a5
a7=a4
ai:a8=10
a9=a7*a8-a6
bL=int32(*_i8(a,uint32(ab)))
ba=bL-48
if uint32(ba)<uint32(a8){ab=ab+1
a6=ba
a7=a9
goto ai
}
ac=a9
goto Z
aa:bb=0-ac
goto ab
ac:bd= *_i32(a,uint32(o)+4)
if bd&64!=0{goto h
}
bM= *_i32(a,uint32(o))
be=bM-1
*_i32(a,uint32(o))=be
if be!=0{goto h
}
if bd&128!=0{goto aj
}
Fn11415(m,o)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
h: *_i32(a,uint32(l0)+uint32(_consts[23]))=0
goto ad
aj:Fn38023(m,o)
a=m.M
goto h
ae:c=0
goto a
af:base.MemoryCopy(m,bf,b+16,n)
goto ag
u:b0=Fn37979(m,bg,0,10)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
bl=b0
goto v
w:bh= *_i32(a,uint32(p)+4)
if bh&64!=0{goto i
}
bV= *_i32(a,uint32(p))
bi=bV-1
*_i32(a,uint32(p))=bi
if bi!=0{goto i
}
if bh&128!=0{goto ak
}
Fn11415(m,p)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
i: *_i32(a,uint32(l0)+uint32(_consts[23]))=0
goto x
ak:Fn38023(m,p)
a=m.M
goto i
}
func Fn7526(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,bl,c,e,bm,bn,ap,bo,bp,aq,bq,ar,br,as,at,w int32
var bs,au,L,x,bt,bu,N,av,h,aw,bv,O,bw,bx,ax,P int32
var by,Q,ay,i,az,bz,R,bA,bB,aA,y,bC,bD,g,S,bE int32
var T,j,z,U,bF,V,f,A,aB,k,aC,bG,W,bH,bI,aD int32
var X,aE,l,aF,bJ,Y,bK,bL,aG,Z,B,aH,n,aI,bM,aa int32
var bN,bO,aJ,ab,aK,o,aL,bP,ac,bQ,bR,aM,ad,C,aN,p int32
var aO,bS,ae,bT,bU,aP,af,aQ,q,aR,bV,ag,bW,bX,aS,ah int32
var aT,bY,aU,bZ,aV,b0,b1,aW,b2,aX,b3,aY,aZ,D,b4,a0 int32
var ai,E,b5,b6,b7,a1,b8,b9,a2,ca,a3,cb,a4,a5,F,cc int32
var a6,aj,G,cd,a7,ce,ak,cf,a8,cg,ch,b,d,ci,cj,ck int32
var cl,cm,cn,co,H,a9,cp,cq,al,ba,cr,cs,am,ct,cu,cv int32
var bb,cw,bc,bd,be,cx,cy,an,s,t,cz,bf,cA,bg,bh,bi int32
var cB,cC,ao,u,v,cD,bj,cE,bk,cF,cG int32
var I,cH,cI,J,cJ,cK,K,cL,cM,cN,cO,cP int64
_,_,_,_,_=bn,bZ,b7,ci,cn
r=0
bl=m.G0
c=bl-32
m.G0=c
e=Fn7527(m,l2)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if e==0{goto F
}
N= *_i32(a,uint32(e)+44)
if N!=0{goto G
}
Q=0
H:ay=8991167
if Q!=0{goto I
}
J:y=0
q:if y==0{f=r
goto d
}
bC= *(*int32)(unsafe.Add(a,_consts[37]))
bD= *_i32(a,uint32(y)+12)
g= *_i32(a,uint32(bD)+40)
S=Fn7635(m,bC,e,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if l1!=S{goto K
}
T=0
L:if S!=0{goto M
}
j=0
N:if j==0{f=g
goto d
}
z=T
O:if z==0{b=j
d=g
goto b
}
U= *_i32(a,uint32(z)+16)
if U==0{b=j
d=g
goto b
}
bF= *_i32(a,uint32(U))
if bF==3{b=j
d=g
goto b
}
V= *_i32(a,uint32(U)+28)
if j==V{f=g
goto d
}
if z!=V{z=V
goto O
}
f=g
d:A= *_i32(a,uint32(e)+44)
aB=9437421
if A!=0{goto P
}
Q:X=0
r:if X!=0{goto c
}
aE=8856155
if A!=0{goto R
}
S:Z=0
s:if Z!=0{goto c
}
B= *_i32(a,uint32(e)+44)
aH=9437421
if B!=0{goto T
}
U:ab=0
t:if ab!=0{goto c
}
aK=8856155
if B!=0{goto V
}
W:ad=0
u:if ad!=0{goto c
}
C= *_i32(a,uint32(e)+44)
aN=9437421
if C!=0{goto X
}
Y:af=0
v:if af!=0{goto c
}
aQ=8856155
if C!=0{goto Z
}
aa:ah=0
w:if ah!=0{goto c
}
aT=Fn7528(m,101)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aU= *_i32(a,uint32(e)+12)
if aU==0{b=aT
d=f
goto b
}
ak=aU
ab:cf= *_i32(a,uint32(ak)+4)
if cf!=1{goto ac
}
cg=Fn7528(m,301)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
b=cg
d=f
b:ci=Fn7529(m,l0,b,e)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if d==0{goto e
}
ck= *(*int32)(unsafe.Add(a,_consts[37]))
if ck==0{goto e
}
cl= *_i32(a,uint32(b)+16)
if cl==0{goto e
}
cm= *(*int32)(unsafe.Add(a,_consts[38]))
cn=Fn11547(m,c+16,cm)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
H= *_i32(a,uint32(c)+16)
a9=H+32
cN=int64(*_i32(a,uint32(b)))
cp=int32(*_u8(a,uint32(H)+40))
if cp==10{goto ad
}
al=a9
ae: *_i32(a,uint32(al)+8)=4
*_i64(a,uint32(al))=cN
ba=H+48
cO= *_i64(a,uint32(l0))
cr=int32(*_u8(a,uint32(H)+56))
if cr==10{goto af
}
am=ba
ag:ct= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(am)+8)=ct
*_i64(a,uint32(am))=cO
Fn7692(m,d,c+12,c+8)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
cv= *_i32(a,uint32(c)+8)
bb=Fn15433(m,e,cv)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
bc= *_i32(a,uint32(c)+16)
bd=bc- -64
be= *_i32(a,uint32(c)+12)
cx=int32(*_u8(a,uint32(bc)+72))
if cx==10{goto ah
}
an=bd
ai:s=Fn37997(m,be)
a=m.M
t=Fn11462(m,(s+28)&-8)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
*_i32(a,uint32(t)+16)=s
*_i64(a,uint32(t)+8)=0
*_i64(a,uint32(t))=94489280513
bf=t+20
if s!=0{goto aj
}
ak:cA=0
*_u8(a,uint32(s+bf))=uint8(cA)
*_i32(a,uint32(an)+8)=262
*_i32(a,uint32(an))=t
if bb!=0{goto al
}
am:bk= *_i32(a,uint32(c)+8)
if bk!=0{goto an
}
x:cG= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l0)+8)=cG
cP= *_i64(a,uint32(c)+16)
*_i64(a,uint32(l0))=cP
e:m.G0=c+32
return l0
a:return 0
F:bn=27997584
I=1
ap=0
bo=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if bo&4!=0{goto ao
}
ar= *(*int32)(unsafe.Add(a,_consts[40]))
br= *(*int32)(unsafe.Add(a,_consts[41]))
as= *_i32(a,uint32(ar+(br|base.I32_wrap_i64(I))<<2))
if as== -1{L=ap
goto f
}
at=as
ap:w=at+ar
cI= *_i64(a,uint32(w)+16)
if cI!=I{goto y
}
bs= *_i32(a,uint32(w)+24)
if bs!=0{goto y
}
x=w
z:if x!=0{goto aq
}
Fn13870(m,1,8857045,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
b=0
d=r
goto b
f:x=L
goto z
ao:cH=int64(*(*uint32)(unsafe.Add(a,_consts[42])))
if uint64(I)<uint64(cH){goto ar
}
as:x=0
goto z
ar:bp= *(*int32)(unsafe.Add(a,_consts[40]))
aq=bp+base.I32_wrap_i64(I)<<4
bq=int32(*_u8(a,uint32(aq)+8))
if bq!=0{L=aq
goto f
}
goto as
at:L=ap
goto f
y:au= *_i32(a,uint32(w)+12)
if au!= -1{at=au
goto ap
}
goto at
aq:bt= *_i32(a,uint32(x))
b=bt
d=r
goto b
c:b7=27997584
K=300
a1=0
b8=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if b8&4!=0{goto au
}
a3= *(*int32)(unsafe.Add(a,_consts[40]))
cb= *(*int32)(unsafe.Add(a,_consts[41]))
a4= *_i32(a,uint32(a3+(cb|base.I32_wrap_i64(K))<<2))
if a4== -1{aj=a1
goto g
}
a5=a4
av:F=a5+a3
cM= *_i64(a,uint32(F)+16)
if cM!=K{goto A
}
cc= *_i32(a,uint32(F)+24)
if cc!=0{goto A
}
G=F
B:if G!=0{goto aw
}
a7=0
Fn13870(m,1,8857045,a7)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
b=a7
d=f
goto b
ax:bZ=27997584
J=1
aV=0
b0=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if b0&4!=0{goto ay
}
aX= *(*int32)(unsafe.Add(a,_consts[40]))
b3= *(*int32)(unsafe.Add(a,_consts[41]))
aY= *_i32(a,uint32(aX+(b3|base.I32_wrap_i64(J))<<2))
if aY== -1{ai=aV
goto h
}
aZ=aY
az:D=aZ+aX
cK= *_i64(a,uint32(D)+16)
if cK!=J{goto C
}
b4= *_i32(a,uint32(D)+24)
if b4!=0{goto C
}
E=D
D:if E!=0{goto aA
}
Fn13870(m,1,8857045,0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
b=0
d=r
goto b
G:av=8991167
if N!=0{goto aB
}
aC:P=0
E:if P!=0{goto ax
}
by= *_i32(a,uint32(e)+44)
Q=by
goto H
aB:h=N
aD:aw= *_i32(a,uint32(h)+8)
if aw==0{goto i
}
bv=Fn37990(m,aw,8796988)
a=m.M
if bv!=0{goto i
}
O= *_i32(a,uint32(h)+36)
if O==0{goto aE
}
bw= *_i32(a,uint32(O)+8)
bx=Fn37990(m,bw,av)
a=m.M
if bx==0{P=h
goto E
}
i:ax= *_i32(a,uint32(h)+24)
if ax!=0{h=ax
goto aD
}
goto aC
aE:if av|O!=0{goto i
}
P=h
goto E
I:i=Q
aF:az= *_i32(a,uint32(i)+8)
if az==0{goto j
}
bz=Fn37990(m,az,8922776)
a=m.M
if bz!=0{goto j
}
R= *_i32(a,uint32(i)+36)
if R==0{goto aG
}
bA= *_i32(a,uint32(R)+8)
bB=Fn37990(m,bA,ay)
a=m.M
if bB==0{y=i
goto q
}
j:aA= *_i32(a,uint32(i)+24)
if aA!=0{i=aA
goto aF
}
goto J
aG:if ay|R!=0{goto j
}
y=i
goto q
K:T=S
goto L
M:j=T
goto N
P:k=A
aH:aC= *_i32(a,uint32(k)+8)
if aC==0{goto k
}
bG=Fn37990(m,aC,8922892)
a=m.M
if bG!=0{goto k
}
W= *_i32(a,uint32(k)+36)
if W==0{goto aI
}
bH= *_i32(a,uint32(W)+8)
bI=Fn37990(m,bH,aB)
a=m.M
if bI==0{X=k
goto r
}
k:aD= *_i32(a,uint32(k)+24)
if aD!=0{k=aD
goto aH
}
goto Q
aI:if aB|W!=0{goto k
}
X=k
goto r
R:l=A
aJ:aF= *_i32(a,uint32(l)+8)
if aF==0{goto l
}
bJ=Fn37990(m,aF,8922892)
a=m.M
if bJ!=0{goto l
}
Y= *_i32(a,uint32(l)+36)
if Y==0{goto aK
}
bK= *_i32(a,uint32(Y)+8)
bL=Fn37990(m,bK,aE)
a=m.M
if bL==0{Z=l
goto s
}
l:aG= *_i32(a,uint32(l)+24)
if aG!=0{l=aG
goto aJ
}
goto S
aK:if aE|Y!=0{goto l
}
Z=l
goto s
T:n=B
aL:aI= *_i32(a,uint32(n)+8)
if aI==0{goto m
}
bM=Fn37990(m,aI,8923672)
a=m.M
if bM!=0{goto m
}
aa= *_i32(a,uint32(n)+36)
if aa==0{goto aM
}
bN= *_i32(a,uint32(aa)+8)
bO=Fn37990(m,bN,aH)
a=m.M
if bO==0{ab=n
goto t
}
m:aJ= *_i32(a,uint32(n)+24)
if aJ!=0{n=aJ
goto aL
}
goto U
aM:if aH|aa!=0{goto m
}
ab=n
goto t
V:o=B
aN:aL= *_i32(a,uint32(o)+8)
if aL==0{goto n
}
bP=Fn37990(m,aL,8923672)
a=m.M
if bP!=0{goto n
}
ac= *_i32(a,uint32(o)+36)
if ac==0{goto aO
}
bQ= *_i32(a,uint32(ac)+8)
bR=Fn37990(m,bQ,aK)
a=m.M
if bR==0{ad=o
goto u
}
n:aM= *_i32(a,uint32(o)+24)
if aM!=0{o=aM
goto aN
}
goto W
aO:if aK|ac!=0{goto n
}
ad=o
goto u
X:p=C
aP:aO= *_i32(a,uint32(p)+8)
if aO==0{goto o
}
bS=Fn37990(m,aO,8872998)
a=m.M
if bS!=0{goto o
}
ae= *_i32(a,uint32(p)+36)
if ae==0{goto aQ
}
bT= *_i32(a,uint32(ae)+8)
bU=Fn37990(m,bT,aN)
a=m.M
if bU==0{af=p
goto v
}
o:aP= *_i32(a,uint32(p)+24)
if aP!=0{p=aP
goto aP
}
goto Y
aQ:if aN|ae!=0{goto o
}
af=p
goto v
Z:q=C
aR:aR= *_i32(a,uint32(q)+8)
if aR==0{goto p
}
bV=Fn37990(m,aR,8872998)
a=m.M
if bV!=0{goto p
}
ag= *_i32(a,uint32(q)+36)
if ag==0{goto aS
}
bW= *_i32(a,uint32(ag)+8)
bX=Fn37990(m,bW,aQ)
a=m.M
if bX==0{ah=q
goto w
}
p:aS= *_i32(a,uint32(q)+24)
if aS!=0{q=aS
goto aR
}
goto aa
aS:if aQ|ag!=0{goto p
}
ah=q
goto w
h:E=ai
goto D
ay:cJ=int64(*(*uint32)(unsafe.Add(a,_consts[42])))
if uint64(J)<uint64(cJ){goto aT
}
aU:E=0
goto D
aT:b1= *(*int32)(unsafe.Add(a,_consts[40]))
aW=b1+base.I32_wrap_i64(J)<<4
b2=int32(*_u8(a,uint32(aW)+8))
if b2!=0{ai=aW
goto h
}
goto aU
aV:ai=aV
goto h
C:a0= *_i32(a,uint32(D)+12)
if a0!= -1{aZ=a0
goto az
}
goto aV
aA:b5= *_i32(a,uint32(E))
b=b5
d=r
goto b
g:G=aj
goto B
au:cL=int64(*(*uint32)(unsafe.Add(a,_consts[42])))
if uint64(K)<uint64(cL){goto aW
}
aX:G=0
goto B
aW:b9= *(*int32)(unsafe.Add(a,_consts[40]))
a2=b9+base.I32_wrap_i64(K)<<4
ca=int32(*_u8(a,uint32(a2)+8))
if ca!=0{aj=a2
goto g
}
goto aX
aY:aj=a1
goto g
A:a6= *_i32(a,uint32(F)+12)
if a6!= -1{a5=a6
goto av
}
goto aY
aw:cd= *_i32(a,uint32(G))
b=cd
d=f
goto b
ac:a8= *_i32(a,uint32(ak)+24)
if a8!=0{ak=a8
goto ab
}
b=aT
d=f
goto b
ad:cq= *_i32(a,uint32(a9))
al=cq+8
goto ae
af:cs= *_i32(a,uint32(ba))
am=cs+8
goto ag
ah:cy= *_i32(a,uint32(bd))
an=cy+8
goto ai
aj:base.MemoryCopy(m,bf,be,s)
goto ak
al:bg= *_i32(a,uint32(c)+16)
bh=bg+80
bi= *_i32(a,uint32(bb)+8)
cB=int32(*_u8(a,uint32(bg)+88))
if cB==10{goto aZ
}
ao=bh
a0:u=Fn37997(m,bi)
a=m.M
v=Fn11462(m,(u+28)&-8)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
*_i32(a,uint32(v)+16)=u
*_i64(a,uint32(v)+8)=0
*_i64(a,uint32(v))=94489280513
bj=v+20
if u!=0{goto a1
}
a2:cE=0
*_u8(a,uint32(u+bj))=uint8(cE)
*_i32(a,uint32(ao)+8)=262
*_i32(a,uint32(ao))=v
goto am
aZ:cC= *_i32(a,uint32(bh))
ao=cC+8
goto a0
a1:base.MemoryCopy(m,bj,bi,u)
goto a2
an:Fn11415(m,bk)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto x
goto x
}
func Fn7574(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,as,b,at,c,au,av,aw,ax,ay,az,aA,aB,v,w,G int32
var aC,aD,h,H,I,aE,J,d,K,i,L,aF,N,O,aG,aH int32
var g,x,y,j,aI,aJ,P,z,aK,aL,aM,aN,Q,f,aO,aP int32
var aQ,aR,aS,aT,aU,aV,aW,A,aX,B,aY,aZ,R,C,a0,D int32
var k,a1,a2,S,a3,T,U,a4,a5,a6,a7,V,a8,a9,l,ba int32
var bb,W,bc,bd,X,Y,be,Z,aa,ab,bf,bg,ac,bh,ad,bi int32
var ae,af,q,bj,ag,E,r,bk,ah,bl,ai,bm,bn,bo,aj,bp int32
var F,ak,bq,br,bs,bt,bu,bv,bw,bx,n,by,bz,al,bA,e int32
var am,o,an,s,ao,ap,t,aq,ar,u,bB,bC int64
_,_,_,_,_,_,_,_,_=av,aA,aL,aP,aT,a1,a6,bd,bw
p=0
as=m.G0
b=as-48
m.G0=b
at= *_i32(a,uint32(l3)+32)
c=Fn15378(m,at,p,9205761,p)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn15399(m,l3,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if l1==0{goto e
}
ax=int32(*_u8(a,uint32(l1)+8))
switch ax-1{case 0:goto e
default:case 6:goto j
}
f:if l2!=1{e=c
goto b
}
bq= *_i32(a,uint32(l0)+4)
br= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=0
Fn7537(m,c,br,bq,b+16)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *_i32(a,uint32(b)+16)
bu=Fn7534(m,c,8991167)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn15420(m,c,bu,8922776,bt+20)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
n= *_i32(a,uint32(b)+16)
if n==0{e=c
goto b
}
by=int32(*_u8(a,uint32(n)+4))
if by&64!=0{e=c
goto b
}
bz= *_i32(a,uint32(n))
al=bz-1
*_i32(a,uint32(n))=al
if al!=0{e=c
goto b
}
Fn11415(m,n)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
e=c
b:m.G0=b+48
return e
a:return 0
j:v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(v)+4)
if w&32!=0{goto k
}
if w&64==0{goto l
}
h=v
m:H= *_i32(a,uint32(h)+20)
if H!=0{goto n
}
F=h
o:ak= *_i32(a,uint32(F)+4)
if ak&64!=0{goto f
}
*_i32(a,uint32(F)+4)=ak& -97
goto f
e:if l2!=1{e=c
goto b
}
ay=Fn7534(m,c,8991167)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=Fn15420(m,c,ay,8796988,8879606)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e=c
goto b
k:G=0
Fn13880(m,9073088,G)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e=G
goto b
l: *_i32(a,uint32(v)+4)=w|32
aD= *_i32(a,uint32(l1))
h=aD
goto m
n:I=b+47
aE= *_i32(a,uint32(h)+16)
J=base.B2i32(l2!=1)
d=aE
K=H
i=p
L=p
p:aF=int32(*_u8(a,uint32(h)+8))
if aF&4!=0{goto q
}
N=d+32
O= *_i32(a,uint32(d)+24)
am= *_i64(a,uint32(d)+16)
aG=int32(*_u8(a,uint32(d)+8))
if aG!=12{g=d
o=am
x=N
y=i
j=O
goto g
}
aH= *_i32(a,uint32(d))
g=aH
o=am
x=N
y=i
j=O
g:aI=int32(*_u8(a,uint32(g)+8))
if aI!=0{goto r
}
s:aj=K-1
if aj!=0{d=x
K=aj
i=y
L=j
goto p
}
bp= *_i32(a,uint32(l1))
F=bp
goto o
q:g=d
o=base.I64_extend_i32_u(i)
x=d+16
y=i+1
j=L
goto g
r:aJ= *_i32(a,uint32(l3)+32)
P=0
z=Fn15378(m,aJ,P,8779310,P)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn15399(m,c,z)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l3)+32)
Q=0
f=Fn15378(m,aN,Q,8418371,Q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn15399(m,z,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if j!=0{goto t
}
an=0
*_i64(a,uint32(b)+8)=an
if o<an{goto u
}
aZ=0
*_u8(a,uint32(b)+47)=uint8(aZ)
R=I
t=o
v:C=R-1
aq=10
ar=base.I64_div_u_s(t,aq)
a0=base.I32_wrap_i64(t-ar*aq)|48
*_u8(a,uint32(C))=uint8(a0)
if 9<uint64(t){R=C
t=ar
goto v
}
D=C
w:k=I-D
a1=Fn13743(m,b+8,k,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if k!=0{goto x
}
y:T= *_i32(a,uint32(b)+8)
*_i32(a,uint32(T)+16)=k
U=0
*_u8(a,uint32(T+k)+20)=uint8(U)
if J==U{goto z
}
A:V= *_i32(a,uint32(b)+8)
a8= *_i32(a,uint32(V)+16)
Fn15428(m,f,V+20,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
l= *_i32(a,uint32(b)+8)
if l==0{goto c
}
ba=int32(*_u8(a,uint32(l)+4))
if ba&64!=0{goto c
}
bb= *_i32(a,uint32(l))
W=bb-1
*_i32(a,uint32(l))=W
if W!=0{goto c
}
Fn11415(m,l)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
c:bd=27997584
X=int32(*_u8(a,uint32(g)+8))
if X==10{goto B
}
Z=g
aa=X
C:u=base.I64_extend_i32_u(aa)&255
ab=0
bf=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if bf&4!=0{goto D
}
ad= *(*int32)(unsafe.Add(a,_consts[40]))
bi= *(*int32)(unsafe.Add(a,_consts[41]))
ae= *_i32(a,uint32(ad+(bi|base.I32_wrap_i64(u))<<2))
if ae== -1{E=ab
goto d
}
af=ae
E:q=af+ad
bC= *_i64(a,uint32(q)+16)
if bC!=u{goto h
}
bj= *_i32(a,uint32(q)+24)
if bj!=0{goto h
}
r=q
i:if r!=0{goto F
}
ah=0
Fn13870(m,1,8857045,ah)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
ai=ah
G:bm=Fn7531(m,ai,Z,l2,z,1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn15424(m,bm,8884994)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto s
t:if J==0{goto H
}
I:Fn15427(m,f,j+20)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto c
H:aR=Fn7534(m,f,8991167)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=Fn15420(m,f,aR,8922776,8847620)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto I
u:aW=0
*_u8(a,uint32(b)+47)=uint8(aW)
A=b+46
s=0-o
J:ao=10
ap=base.I64_div_u_s(s,ao)
aX=base.I32_wrap_i64(s-ap*ao)|48
*_u8(a,uint32(A))=uint8(aX)
B=A-1
if 9<uint64(s){A=B
s=ap
goto J
}
aY=45
*_u8(a,uint32(B))=uint8(aY)
D=B
goto w
x:S= *_i32(a,uint32(b)+8)
a3= *_i32(a,uint32(S)+16)
base.MemoryCopy(m,S+a3+20,D,k)
goto y
z:a4=Fn7534(m,f,8991167)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn15420(m,f,a4,8922776,8481809)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto A
B:Y= *_i32(a,uint32(g))
be=int32(*_u8(a,uint32(Y)+16))
Z=Y+8
aa=be
goto C
d:r=E
goto i
D:bB=int64(*(*uint32)(unsafe.Add(a,_consts[42])))
if uint64(u)<uint64(bB){goto K
}
L:r=0
goto i
K:bg= *(*int32)(unsafe.Add(a,_consts[40]))
ac=bg+base.I32_wrap_i64(u)<<4
bh=int32(*_u8(a,uint32(ac)+8))
if bh!=0{E=ac
goto d
}
goto L
M:E=ab
goto d
h:ag= *_i32(a,uint32(q)+12)
if ag!= -1{af=ag
goto E
}
goto M
F:bk= *_i32(a,uint32(r))
ai=bk
goto G
}
func Fn7781(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,b,D,w,ab,q,ac,r,c,ad,x,s,ae,E,af,y int32
var z,F,G,H,t,I,u,J,ag,v,K,L,ah,ai,A,aj int32
var ak,al,am,an,d,ao,ap,B,N,aq,ar,as,at,e,au,av int32
var aw,f,g,ax,O,ay,h,az,P,Q,aA,aB,R,S,C,aC int32
var i,aD,aE,aF,j,k,aG,T,aH,l,aI,U,V,aJ,aK,W int32
var X,n,aL,aM,aN,Y,o,p,aO,Z,aP,aQ int32
_=as
aa=m.G0
b=aa-192
m.G0=b
D=128
base.MemoryFill(m,b- -64,int32(0),D)
*_i32(a,uint32(b)+12)=D
w= *_i32(a,uint32(l0)+28)
if w&-2!=2{goto h
}
r=l0+48
c= *(*int32)(unsafe.Add(a,_consts[43]))
ad=int32(*_u8(a,uint32(l0)+56))
if ad==8{goto i
}
A=c
j:if A==0{goto k
}
ak= *_i32(a,uint32(A)+4)
Fn11503(m,3,1,ak+20,0,r)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=b+192
return
h:Fn11502(m,2,3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q=0
Fn11503(m,1,q,q,q,q)
a=m.M
ac=m.ExcPending
if ac==0{goto b
}
a:return
l:am=Fn14026(m,K,b- -64,b+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto m
}
ar=int32(*_u16(a,uint32(b)+64))
switch ar-1{case 0:goto n
case 1:goto o
case 2:goto p
default:}
Fn11511(m,1,9374769,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
i:x= *_i32(a,uint32(r))
if c==0{v=x
goto d
}
s= *_i32(a,uint32(x)+16)
if s==c{v=x
goto d
}
ae=int32(*_u8(a,uint32(c)+16))
if ae&1!=0{goto q
}
H=s
r:t= *_i32(a,uint32(H)+8)
I=base.B2i32(t==c)
if t==c{u=I
goto c
}
if t!=0{H=t
goto r
}
u=I
c:J=u
s:if J==0{goto t
}
ag= *_i32(a,uint32(r))
v=ag
d:K= *_i32(a,uint32(v-32))
if 0<=K{goto l
}
L=0
Fn11514(m,L,1,9049039,L)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
t:ai= *(*int32)(unsafe.Add(a,_consts[43]))
A=ai
goto j
q:E= *_i32(a,uint32(s)+312)
if E==0{goto u
}
af= *_i32(a,uint32(s)+328)
y=af
z=E-1
v:F= *_i32(a,uint32(y))
G=base.B2i32(F==c)
if F==c{u=G
goto c
}
if z!=0{y=y+4
z=z-1
goto v
}
u=G
goto c
u:J=0
goto s
k:Fn11503(m,9,1,0,18,r)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
m:d= *(*int32)(unsafe.Add(a,_consts[44]))
*(*int32)(unsafe.Add(a,_consts[45]))=d
*_i32(a,uint32(v-24))=d
if d==6{goto e
}
if d==26{goto e
}
if d<= -10001{goto w
}
ap=Fn37789(m,d)
a=m.M
B=ap
x:if B!=0{goto y
}
N=9844351
z: *_i32(a,uint32(b)+8)=N
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8937339
Fn10898(m,0,2,8631619,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
w:ao=Fn14059(m,-10000-d)
a=m.M
B=ao
goto x
y:N=B
goto z
p:n= *_i32(a,uint32(l0)+64)
aL= *_i32(a,uint32(n)+24)
if aL!=0{goto A
}
Fn13804(m,n+8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y=b- -64|2
o=Fn37997(m,Y)
a=m.M
p=Fn11462(m,(o+28)&-8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
Z=p+20
if o!=0{goto B
}
C:aP=0
*_u8(a,uint32(o+Z))=uint8(aP)
*_i32(a,uint32(n)+16)=262
*_i32(a,uint32(n)+8)=p
D: *_i32(a,uint32(l1)+8)=3
goto b
n:C=Fn14060(m,1,b- -64|4,b+16,46)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
i= *_i32(a,uint32(l0)+64)
aD= *_i32(a,uint32(i)+24)
if aD!=0{goto E
}
Fn13804(m,i+8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
j=Fn37997(m,C)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
T=k+20
if j!=0{goto F
}
G:aH=0
*_u8(a,uint32(j+T))=uint8(aH)
*_i32(a,uint32(i)+16)=262
*_i32(a,uint32(i)+8)=k
H:if w==2{goto f
}
l= *_i32(a,uint32(l0)+80)
aI= *_i32(a,uint32(l)+24)
if aI!=0{goto I
}
Fn13804(m,l+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
W=int32(*_u16(a,uint32(b)+66))
*_i32(a,uint32(l)+16)=4
X=8
*_i64(a,uint32(l)+8)=base.I64_extend_i32_u((W<<(uint(X)%32)|int32(uint32(W)>>(uint(X)%32)))&65535)
f: *_i32(a,uint32(l1)+8)=3
goto b
o:as=Fn14060(m,2,b- -64|8,b+16,46)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e= *_i32(a,uint32(l0)+64)
au= *_i32(a,uint32(e)+24)
if au!=0{goto J
}
Fn13804(m,e+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f=Fn37997(m,b+16)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
O=g+20
if f!=0{goto K
}
L:ay=0
*_u8(a,uint32(f+O))=uint8(ay)
*_i32(a,uint32(e)+16)=262
*_i32(a,uint32(e)+8)=g
M:if w==2{goto g
}
h= *_i32(a,uint32(l0)+80)
az= *_i32(a,uint32(h)+24)
if az!=0{goto N
}
Fn13804(m,h+8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
R=int32(*_u16(a,uint32(b)+66))
*_i32(a,uint32(h)+16)=4
S=8
*_i64(a,uint32(h)+8)=base.I64_extend_i32_u((R<<(uint(S)%32)|int32(uint32(R)>>(uint(S)%32)))&65535)
g: *_i32(a,uint32(l1)+8)=3
goto b
J:Fn11620(m,e,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto M
K:base.MemoryCopy(m,O,b+16,f)
goto L
N:P=int32(*_u16(a,uint32(b)+66))
Q=8
Fn11616(m,h,base.I64_extend_i32_u((P<<(uint(Q)%32)|int32(uint32(P)>>(uint(Q)%32)))&65535))
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto g
E:Fn11620(m,i,C)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto H
F:base.MemoryCopy(m,T,C,j)
goto G
I:U=int32(*_u16(a,uint32(b)+66))
V=8
Fn11616(m,l,base.I64_extend_i32_u((U<<(uint(V)%32)|int32(uint32(U)>>(uint(V)%32)))&65535))
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto f
A:Fn11620(m,n,b- -64|2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto D
B:base.MemoryCopy(m,Z,Y,o)
goto C
}
func Fn7782(m*base.Module,l0 int32,l1 int32){a:=m.M
var aa,b,D,w,ab,q,ac,r,c,ad,x,s,ae,E,af,y int32
var z,F,G,H,t,I,u,J,ag,v,K,L,ah,ai,A,aj int32
var ak,al,am,an,d,ao,ap,B,N,aq,ar,as,at,e,au,av int32
var aw,f,g,ax,O,ay,h,az,P,Q,aA,aB,R,S,C,aC int32
var i,aD,aE,aF,j,k,aG,T,aH,l,aI,U,V,aJ,aK,W int32
var X,n,aL,aM,aN,Y,o,p,aO,Z,aP,aQ int32
_=as
aa=m.G0
b=aa-192
m.G0=b
D=128
base.MemoryFill(m,b- -64,int32(0),D)
*_i32(a,uint32(b)+12)=D
w= *_i32(a,uint32(l0)+28)
if w&-2!=2{goto h
}
r=l0+48
c= *(*int32)(unsafe.Add(a,_consts[43]))
ad=int32(*_u8(a,uint32(l0)+56))
if ad==8{goto i
}
A=c
j:if A==0{goto k
}
ak= *_i32(a,uint32(A)+4)
Fn11503(m,3,1,ak+20,0,r)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=b+192
return
h:Fn11502(m,2,3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q=0
Fn11503(m,1,q,q,q,q)
a=m.M
ac=m.ExcPending
if ac==0{goto b
}
a:return
l:am=Fn14028(m,K,b- -64,b+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am<0{goto m
}
ar=int32(*_u16(a,uint32(b)+64))
switch ar-1{case 0:goto n
case 1:goto o
case 2:goto p
default:}
Fn11511(m,1,9374724,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
i:x= *_i32(a,uint32(r))
if c==0{v=x
goto d
}
s= *_i32(a,uint32(x)+16)
if s==c{v=x
goto d
}
ae=int32(*_u8(a,uint32(c)+16))
if ae&1!=0{goto q
}
H=s
r:t= *_i32(a,uint32(H)+8)
I=base.B2i32(t==c)
if t==c{u=I
goto c
}
if t!=0{H=t
goto r
}
u=I
c:J=u
s:if J==0{goto t
}
ag= *_i32(a,uint32(r))
v=ag
d:K= *_i32(a,uint32(v-32))
if 0<=K{goto l
}
L=0
Fn11514(m,L,1,9049039,L)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
t:ai= *(*int32)(unsafe.Add(a,_consts[43]))
A=ai
goto j
q:E= *_i32(a,uint32(s)+312)
if E==0{goto u
}
af= *_i32(a,uint32(s)+328)
y=af
z=E-1
v:F= *_i32(a,uint32(y))
G=base.B2i32(F==c)
if F==c{u=G
goto c
}
if z!=0{y=y+4
z=z-1
goto v
}
u=G
goto c
u:J=0
goto s
k:Fn11503(m,9,1,0,18,r)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
m:d= *(*int32)(unsafe.Add(a,_consts[44]))
*(*int32)(unsafe.Add(a,_consts[45]))=d
*_i32(a,uint32(v-24))=d
if d==6{goto e
}
if d==26{goto e
}
if d<= -10001{goto w
}
ap=Fn37789(m,d)
a=m.M
B=ap
x:if B!=0{goto y
}
N=9844351
z: *_i32(a,uint32(b)+8)=N
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8938004
Fn10898(m,0,2,8631619,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
w:ao=Fn14059(m,-10000-d)
a=m.M
B=ao
goto x
y:N=B
goto z
p:n= *_i32(a,uint32(l0)+64)
aL= *_i32(a,uint32(n)+24)
if aL!=0{goto A
}
Fn13804(m,n+8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
Y=b- -64|2
o=Fn37997(m,Y)
a=m.M
p=Fn11462(m,(o+28)&-8)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
*_i32(a,uint32(p)+16)=o
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
Z=p+20
if o!=0{goto B
}
C:aP=0
*_u8(a,uint32(o+Z))=uint8(aP)
*_i32(a,uint32(n)+16)=262
*_i32(a,uint32(n)+8)=p
D: *_i32(a,uint32(l1)+8)=3
goto b
n:C=Fn14060(m,1,b- -64|4,b+16,46)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
i= *_i32(a,uint32(l0)+64)
aD= *_i32(a,uint32(i)+24)
if aD!=0{goto E
}
Fn13804(m,i+8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
j=Fn37997(m,C)
a=m.M
k=Fn11462(m,(j+28)&-8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
T=k+20
if j!=0{goto F
}
G:aH=0
*_u8(a,uint32(j+T))=uint8(aH)
*_i32(a,uint32(i)+16)=262
*_i32(a,uint32(i)+8)=k
H:if w==2{goto f
}
l= *_i32(a,uint32(l0)+80)
aI= *_i32(a,uint32(l)+24)
if aI!=0{goto I
}
Fn13804(m,l+8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
W=int32(*_u16(a,uint32(b)+66))
*_i32(a,uint32(l)+16)=4
X=8
*_i64(a,uint32(l)+8)=base.I64_extend_i32_u((W<<(uint(X)%32)|int32(uint32(W)>>(uint(X)%32)))&65535)
f: *_i32(a,uint32(l1)+8)=3
goto b
o:as=Fn14060(m,2,b- -64|8,b+16,46)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e= *_i32(a,uint32(l0)+64)
au= *_i32(a,uint32(e)+24)
if au!=0{goto J
}
Fn13804(m,e+8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f=Fn37997(m,b+16)
a=m.M
g=Fn11462(m,(f+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
O=g+20
if f!=0{goto K
}
L:ay=0
*_u8(a,uint32(f+O))=uint8(ay)
*_i32(a,uint32(e)+16)=262
*_i32(a,uint32(e)+8)=g
M:if w==2{goto g
}
h= *_i32(a,uint32(l0)+80)
az= *_i32(a,uint32(h)+24)
if az!=0{goto N
}
Fn13804(m,h+8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
R=int32(*_u16(a,uint32(b)+66))
*_i32(a,uint32(h)+16)=4
S=8
*_i64(a,uint32(h)+8)=base.I64_extend_i32_u((R<<(uint(S)%32)|int32(uint32(R)>>(uint(S)%32)))&65535)
g: *_i32(a,uint32(l1)+8)=3
goto b
J:Fn11620(m,e,b+16)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto M
K:base.MemoryCopy(m,O,b+16,f)
goto L
N:P=int32(*_u16(a,uint32(b)+66))
Q=8
Fn11616(m,h,base.I64_extend_i32_u((P<<(uint(Q)%32)|int32(uint32(P)>>(uint(Q)%32)))&65535))
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto g
E:Fn11620(m,i,C)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto H
F:base.MemoryCopy(m,T,C,j)
goto G
I:U=int32(*_u16(a,uint32(b)+66))
V=8
Fn11616(m,l,base.I64_extend_i32_u((U<<(uint(V)%32)|int32(uint32(U)>>(uint(V)%32)))&65535))
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto f
A:Fn11620(m,n,b- -64|2)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto D
B:base.MemoryCopy(m,Z,Y,o)
goto C
}
func Fn9752(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,b,q,P,g,Q,R,S,T,U,f,k,V,W int32
var r,X,Y,Z,s,aa,ab,t,ac,ad,u,ae,af,ag,v,ah int32
var ai,w,aj,ak,al,am,l,an,ao,ap,aq,ar,as,h,at,au int32
var x,av,y,aw,ax,ay,z,az,aA,aB,A,i,n,o,aC,d int32
var aD,aE,B,aF,aG,C,aH,aI,D,aJ,aK,aL,aM,j,aN,aO int32
var aP,aQ,aR,aS,E,aT,aU,F,aV,aW,G,aX,aY,aZ,H,p int32
var I,a0,a1,a2,J,a3,a4,a5,a6,e,c,a7 int32
var a8,a9,ba,K int64
_=P
L=m.G0
N=m.G4
if L-N<65536{goto h
}
O=m.G0
m.G0=O-32
b=23633176
q=2
if l0==0{e=q
goto c
}
if l1==0{e=q
goto c
}
P=23633176
g=0
Q= *(*int32)(unsafe.Add(a,_consts[46]))
if Q==0{f=g
goto d
}
R= *(*int32)(unsafe.Add(a,_consts[47]))
if R==0{f=g
goto d
}
S= *(*int32)(unsafe.Add(a,_consts[48]))
if S==0{f=g
goto d
}
T= *(*int32)(unsafe.Add(a,_consts[49]))
if T==0{f=g
goto d
}
U= *(*int32)(unsafe.Add(a,_consts[50]))
f=base.B2i32(U!=0)
d:if f!=1{e=10
goto c
}
if l0!=0{goto i
}
j:k=3
V=Fn9741(m,l0,l1,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{e=k
goto c
}
r=8
X=Fn9741(m,l0+r,l1+r,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto k
}
u=16
ae=Fn9741(m,l0+u,l1+u,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto l
}
al= *_i32(a,uint32(l1)+24)
if al==0{goto m
}
am= *(*int32)(unsafe.Add(a,_consts[46]))
l=m.T0[am].(func(*base.Module,int32,int32)int32)(m,b,4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l0)+24)=l
if l==0{goto n
}
ap= *_i32(a,uint32(l1)+24)
aq= *_i32(a,uint32(ap))
*_i32(a,uint32(l))=aq
o:ar= *_i32(a,uint32(l1)+28)
if ar==0{goto p
}
as= *(*int32)(unsafe.Add(a,_consts[46]))
h=m.T0[as].(func(*base.Module,int32,int32)int32)(m,b,16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+28)=h
if h==0{goto q
}
x= *_i32(a,uint32(l1)+28)
a8= *_i64(a,uint32(x)+8)
*_i64(a,uint32(h)+8)=a8
a9= *_i64(a,uint32(x))
*_i64(a,uint32(h))=a9
r:av= *_i32(a,uint32(l1)+32)
if av!=0{goto s
}
y=32
aw=Fn9741(m,l0+y,l1+y,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto e
}
Fn9753(m,l0,7,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c=3
b:a7=m.G0
m.G0=a7+32
return c
h:base.Wasm_trap_unreachable()
for{}
c:c=e
goto b
i:base.MemoryFill(m,l0,int32(0),int32(84))
goto j
a:return 0
k:Fn9764(m,l0,1,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s= *_i32(a,uint32(l0)+24)
if s!=0{goto t
}
t= *_i32(a,uint32(l0)+28)
if t==0{e=k
goto c
}
ac= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[ac].(func(*base.Module,int32,int32))(m,b,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
c=3
goto b
t:aa= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aa].(func(*base.Module,int32,int32))(m,b,s)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
c=3
goto b
l:Fn9764(m,l0,3,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v= *_i32(a,uint32(l0)+24)
if v!=0{goto u
}
w= *_i32(a,uint32(l0)+28)
if w==0{e=k
goto c
}
aj= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aj].(func(*base.Module,int32,int32))(m,b,w)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
c=3
goto b
u:ah= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[ah].(func(*base.Module,int32,int32))(m,b,v)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
c=3
goto b
m: *_i32(a,uint32(l0)+24)=0
goto o
n:Fn9753(m,l0,7,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=3
goto b
p: *_i32(a,uint32(l0)+28)=0
goto r
q:Fn9753(m,l0,7,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=3
goto b
e:z=40
az=Fn9741(m,l0+z,l1+z,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{goto v
}
*_i64(a,uint32(l0)+48)=0
A= *_i32(a,uint32(l1)+48)
if A==0{goto w
}
i=71
n=A
o=0
x:aC= *(*int32)(unsafe.Add(a,_consts[46]))
d=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,b,16)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if d==0{goto y
}
K=0
*_i64(a,uint32(d)+8)=K
*_i64(a,uint32(d))=K
aM= *_i32(a,uint32(l0)+48)
if aM==0{goto z
}
j=i
A:aN=Fn9741(m,d,n,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto B
}
if o!=0{goto C
}
D: *_i32(a,uint32(l0)+52)=d
H= *_i32(a,uint32(n)+8)
if H!=0{i=j
n=H
o=d
goto x
}
p=j
E:I=56
a0=Fn9741(m,l0+I,l1+I,b)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto F
}
J= -64
a3=Fn9741(m,l0-J,l1-J,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{goto G
}
*_i64(a,uint32(l0)+76)=1
a6= *_i32(a,uint32(l1)+72)
*_i32(a,uint32(l0)+72)=a6
e=0
goto c
s:ba= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+32)=ba
goto e
v:Fn9753(m,l0,7,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c=3
goto b
w:p=71
goto E
y:Fn9764(m,l0,i,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
B= *_i32(a,uint32(l0)+24)
if B!=0{goto H
}
C= *_i32(a,uint32(l0)+28)
if C==0{goto f
}
aH= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aH].(func(*base.Module,int32,int32))(m,b,C)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
f:D= *_i32(a,uint32(l0)+40)
aJ= *_i32(a,uint32(l0)+44)
if D!=aJ{goto I
}
J: *_i64(a,uint32(l0)+40)=0
c=3
goto b
H:aF= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aF].(func(*base.Module,int32,int32))(m,b,B)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto f
I:aK= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aK].(func(*base.Module,int32,int32))(m,b,D)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto J
z: *_i32(a,uint32(l0)+48)=d
j=i|8
goto A
B:aP= *_i32(a,uint32(l0)+48)
if d!=aP{goto K
}
L:Fn9764(m,l0,j,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
E= *_i32(a,uint32(l0)+24)
if E!=0{goto M
}
F= *_i32(a,uint32(l0)+28)
if F==0{goto g
}
aV= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aV].(func(*base.Module,int32,int32))(m,b,F)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
g:G= *_i32(a,uint32(l0)+40)
aX= *_i32(a,uint32(l0)+44)
if G!=aX{goto N
}
O: *_i64(a,uint32(l0)+40)=0
c=3
goto b
K:aQ= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aQ].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto L
M:aT= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aT].(func(*base.Module,int32,int32))(m,b,E)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto g
N:aY= *(*int32)(unsafe.Add(a,_consts[50]))
m.T0[aY].(func(*base.Module,int32,int32))(m,b,G)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto O
C: *_i32(a,uint32(o)+8)=d
goto D
F:Fn9753(m,l0,p,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
c=3
goto b
G:Fn9753(m,l0,p|16,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
c=3
goto b
}
func Fn9864(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var a6,b,a7,c,x,a8,y,z,ai,a9,ba,aj,l,bb,ak,al int32
var A,B,bc,bd,am,be,bf,e,an,ao,C,ap,bg,bh,aq,D int32
var E,n,ar,o,as,F,bi,at,p,bj,au,av,bk,bl,G,aw int32
var ax,ay,H,bm,bn,az,aA,bo,bp,bq,br,bs,bt,I,f,bu int32
var aB,bv,J,bw,bx,aC,by,g,K,L,bz,bA,aD,q,bB,aE int32
var aF,N,O,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO int32
var bP,bQ,bR,r,bS,j,bT,bU,aG,bV,P,bW,h,Q,R,bX int32
var bY,aH,s,bZ,aI,aJ,S,T,b0,b1,b2,b3,b4,b5,aK,b6 int32
var aL,b7,aM,U,t,b8,b9,ca,aN,aO,cb,k,cc,cd,aP,ce int32
var V,cf,i,W,X,cg,ch,aQ,u,ci,aR,aS,Y,Z,cj,ck int32
var cl,cm,cn,co,aa,ab,aT,cp,cq,aU,v,cr,aV,aW,ac,ad int32
var cs,ct,aX,cu,cv,cw,ae,af,aY,cx,cy,aZ,w,cz,a0,a1 int32
var ag,ah,cA,cB,a2,cC,cD,d,cE,cF int32
var cG,cH,cI,cJ,a3,a4,a5 int64
var cK float64
a6=m.G0
b=a6-4208
m.G0=b
a7= *(*int32)(unsafe.Add(a,_consts[51]))
*_i32(a,uint32(b)+uint32(_consts[52]))=a7
cG= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(b)+uint32(_consts[54]))=cG
cH= *(*int64)(unsafe.Add(a,_consts[55]))
*_i64(a,uint32(b)+uint32(_consts[56]))=cH
c=l1
b:x=int32(*_u8(a,uint32(c)))
if x!=37{goto t
}
e=c+1
an=int32(*_u8(a,uint32(c)+1))
switch an{case 0:goto u
default:d=e
case 37:goto v
case 72,82,85:goto w
case 83:goto x
case 99:goto y
case 112:goto z
case 114:goto A
case 115:goto B
case 116:goto C
case 117:goto D
}
c:c=d+1
goto b
E:cE= *_i32(a,uint32(b)+uint32(_consts[54]))
*_i32(a,uint32(l0))=cE
cF= *_i32(a,uint32(b)+uint32(_consts[56]))
m.G0=b+4208
return cF
l:d=c
goto c
t:if x==0{goto E
}
a8=base.I32_extend8_s(x)
y= *_i32(a,uint32(b)+uint32(_consts[57]))
if y==0{goto d
}
z= *_i32(a,uint32(b)+uint32(_consts[56]))
if z==0{goto d
}
ai=1
if uint32(y-ai)<uint32(z+ai){goto d
}
a9= *_i32(a,uint32(b)+uint32(_consts[54]))
A=a9
B=z
m: *_u8(a,uint32(A+B))=uint8(a8)
bc= *_i32(a,uint32(b)+uint32(_consts[54]))
bd= *_i32(a,uint32(b)+uint32(_consts[56]))
am=1
be=0
*_u8(a,uint32(bc+bd+am))=uint8(be)
bf= *_i32(a,uint32(b)+uint32(_consts[56]))
*_i32(a,uint32(b)+uint32(_consts[56]))=bf+am
goto l
d:ba= *_i32(a,uint32(b)+uint32(_consts[54]))
aj=1025
l=Fn38025(m,ba,y+aj)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[54]))=l
bb= *_i32(a,uint32(b)+uint32(_consts[57]))
*_i32(a,uint32(b)+uint32(_consts[57]))=bb+aj
ak= *_i32(a,uint32(b)+uint32(_consts[56]))
if ak!=0{A=l
B=ak
goto m
}
al=0
*_u8(a,uint32(l))=uint8(al)
A=l
B=al
goto m
u:cw=37
ae= *_i32(a,uint32(b)+uint32(_consts[57]))
if ae==0{goto e
}
af= *_i32(a,uint32(b)+uint32(_consts[56]))
if af==0{goto e
}
aY=1
if uint32(ae-aY)<uint32(af+aY){goto e
}
cx= *_i32(a,uint32(b)+uint32(_consts[54]))
ag=cx
ah=af
n: *_u8(a,uint32(ag+ah))=uint8(cw)
cA= *_i32(a,uint32(b)+uint32(_consts[54]))
cB= *_i32(a,uint32(b)+uint32(_consts[56]))
a2=1
cC=0
*_u8(a,uint32(cA+cB+a2))=uint8(cC)
cD= *_i32(a,uint32(b)+uint32(_consts[56]))
*_i32(a,uint32(b)+uint32(_consts[56]))=cD+a2
goto l
v:co=37
aa= *_i32(a,uint32(b)+uint32(_consts[57]))
if aa==0{goto f
}
ab= *_i32(a,uint32(b)+uint32(_consts[56]))
if ab==0{goto f
}
aT=1
if uint32(aa-aT)<uint32(ab+aT){goto f
}
cp= *_i32(a,uint32(b)+uint32(_consts[54]))
ac=cp
ad=ab
o: *_u8(a,uint32(ac+ad))=uint8(co)
cs= *_i32(a,uint32(b)+uint32(_consts[54]))
ct= *_i32(a,uint32(b)+uint32(_consts[56]))
aX=1
cu=0
*_u8(a,uint32(cs+ct+aX))=uint8(cu)
cv= *_i32(a,uint32(b)+uint32(_consts[56]))
*_i32(a,uint32(b)+uint32(_consts[56]))=cv+aX
c=c+2
goto b
x:b5= *(*int32)(unsafe.Add(a,_consts[58]))
aK=Fn13251(m,b5,8936289,13)
a=m.M
if aK!=0{goto F
}
U=0
G:if U!=0{goto H
}
t=0
I:if t==0{d=e
goto c
}
b8=int32(*(*uint8)(unsafe.Add(a,_consts[59])))
if b8!=7{d=e
goto c
}
b9= *(*int32)(unsafe.Add(a,_consts[60]))
ca=Fn37997(m,t)
a=m.M
aN=Fn13251(m,b9,t,ca)
a=m.M
if aN==0{d=e
goto c
}
aO= *_i32(a,uint32(aN))
cb= *_i32(a,uint32(aO)+16)
if 99<uint32(cb){d=e
goto c
}
k=Fn11471(m,aO+20)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
J:cd=Fn37992(m,k,9716812)
a=m.M
aP=cd+k
ce=int32(*_u8(a,uint32(aP)))
if ce!=0{goto K
}
V=0
L:if V!=0{goto M
}
i=Fn37997(m,k)
a=m.M
W= *_i32(a,uint32(b)+uint32(_consts[57]))
if W==0{goto g
}
X= *_i32(a,uint32(b)+uint32(_consts[56]))
if X==0{goto g
}
if uint32(W-1)<uint32(i+X){goto g
}
cg= *_i32(a,uint32(b)+uint32(_consts[54]))
Y=cg
Z=X
p:if i!=0{goto N
}
O:cj= *_i32(a,uint32(b)+uint32(_consts[54]))
ck= *_i32(a,uint32(b)+uint32(_consts[56]))
cl=0
*_u8(a,uint32(cj+ck+i))=uint8(cl)
cm= *_i32(a,uint32(b)+uint32(_consts[56]))
*_i32(a,uint32(b)+uint32(_consts[56]))=cm+i
Fn11415(m,k)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
c=c+2
goto b
w:bL=int32(*(*uint8)(unsafe.Add(a,_consts[61])))
if bL!=7{d=e
goto c
}
switch an-72{case 0:goto P
default:d=e
goto c
case 10:goto Q
case 13:goto R
}
D:a3=Fn9959(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
a4=1000000000
a5=base.I64_div_u_s(a3,a4)
*_i64(a,uint32(b)+64)=a5
bJ=base.I32_div_u_s(base.I32_wrap_i64(a3-a5*a4),int32(1000))
*_i64(a,uint32(b)+72)=base.I64_extend_i32_u(bJ)
Fn9948(m,b+4184,8442067,b- -64)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
c=c+2
goto b
C:cI=Fn9959(m)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
cJ=base.I64_div_u_s(cI,int64(1000000000))
*_i64(a,uint32(b)+48)=cJ
Fn9948(m,b+4184,8442292,b+48)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
c=c+2
goto b
B:if l2==0{d=e
goto c
}
bt=Fn37997(m,l2)
a=m.M
I=bt+1
f=Fn38022(m,I)
a=m.M
if f==0{goto h
}
if I==0{goto h
}
base.MemoryCopy(m,f,l2,I)
h:bu=Fn37992(m,f,9614599)
a=m.M
aB=bu+f
bv=int32(*_u8(a,uint32(aB)))
if bv!=0{goto S
}
J=0
T:if J!=0{goto U
}
bx=Fn37997(m,f)
a=m.M
aC=Fn37984(m,f,46,bx+1)
a=m.M
if aC!=0{goto V
}
W:g=Fn37997(m,f)
a=m.M
K= *_i32(a,uint32(b)+uint32(_consts[57]))
if K==0{goto i
}
L= *_i32(a,uint32(b)+uint32(_consts[56]))
if L==0{goto i
}
if uint32(K-1)<uint32(g+L){goto i
}
bz= *_i32(a,uint32(b)+uint32(_consts[54]))
N=bz
O=L
q:if g!=0{goto X
}
Y:bC= *_i32(a,uint32(b)+uint32(_consts[54]))
bD= *_i32(a,uint32(b)+uint32(_consts[56]))
bE=0
*_u8(a,uint32(bC+bD+g))=uint8(bE)
bF= *_i32(a,uint32(b)+uint32(_consts[56]))
*_i32(a,uint32(b)+uint32(_consts[56]))=bF+g
Fn38023(m,f)
a=m.M
c=c+2
goto b
A:cK=Fn5990(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+32)=base.I32_trunc_sat_f64_s(base.F64_mul(cK,float64(1e+06)))
Fn9948(m,b+4184,8432099,b+32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
c=c+2
goto b
z:bp=Fn14000(m)
a=m.M
*_i64(a,uint32(b)+16)=base.I64_extend_i32_s(bp)
Fn9948(m,b+4184,8442292,b+16)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c=c+2
goto b
y:ao=b+80
C= *(*int32)(unsafe.Add(a,_consts[62]))
if ao==0{goto Z
}
bg=Fn37997(m,C)
a=m.M
if 4095<uint32(bg+1){goto aa
}
bh=Fn37991(m,ao,C)
a=m.M
aq=bh
ab:D=aq
r:if D==0{d=e
goto c
}
E=b+80
n=Fn37997(m,E)
a=m.M
if n==0{goto ac
}
ar= -1
if n!=1{goto ad
}
ay=E
H=ar
ae:bm=int32(*_u8(a,uint32(ay)))
bn= *_i32(a,uint32((bm^H)&255<<2)+uint32(_consts[63]))
az=bn^int32(uint32(H)>>8)
af:aA=az^ -1
ag: *_i32(a,uint32(b))=aA
Fn9948(m,b+4184,8442666,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
c=c+2
goto b
Z:ap=Fn37993(m,C)
a=m.M
if ap!=0{aq=ap
goto ab
}
*(*int32)(unsafe.Add(a,_consts[44]))=48
D=0
goto r
aa: *(*int32)(unsafe.Add(a,_consts[44]))=68
D=0
goto r
ac:aA=0
goto ag
ad:o=E
as=n& -2
F=ar
ah:bi=int32(*_u8(a,uint32(o)))
at=255
p=2
bj= *_i32(a,uint32((bi^F)&at<<(uint(p)%32))+uint32(_consts[63]))
au=8
av=bj^int32(uint32(F)>>(uint(au)%32))
bk=int32(*_u8(a,uint32(o+1)))
bl= *_i32(a,uint32((av^bk)&at<<(uint(p)%32))+uint32(_consts[63]))
G=bl^int32(uint32(av)>>(uint(au)%32))
aw=o+p
ax=as-p
if ax!=0{o=aw
as=ax
F=G
goto ah
}
if n&1==0{az=G
goto af
}
ay=aw
H=G
goto ae
a:return 0
S:J=aB
goto T
U:bw=95
*_u8(a,uint32(J))=uint8(bw)
goto h
V:by=95
*_u8(a,uint32(aC))=uint8(by)
goto W
i:bA= *_i32(a,uint32(b)+uint32(_consts[54]))
aD=g+1024
q=Fn38025(m,bA,K+aD)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[54]))=q
bB= *_i32(a,uint32(b)+uint32(_consts[57]))
*_i32(a,uint32(b)+uint32(_consts[57]))=bB+aD
aE= *_i32(a,uint32(b)+uint32(_consts[56]))
if aE!=0{N=q
O=aE
goto q
}
aF=0
*_u8(a,uint32(q))=uint8(aF)
N=q
O=aF
goto q
X:base.MemoryCopy(m,N+O,f,g)
goto Y
j:if r==0{d=e
goto c
}
bS= *_i32(a,uint32(r))
j=Fn11471(m,bS+20)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
ai:bU=Fn37992(m,j,9603480)
a=m.M
aG=bU+j
bV=int32(*_u8(a,uint32(aG)))
if bV!=0{goto aj
}
P=0
ak:if P!=0{goto al
}
h=Fn37997(m,j)
a=m.M
Q= *_i32(a,uint32(b)+uint32(_consts[57]))
if Q==0{goto k
}
R= *_i32(a,uint32(b)+uint32(_consts[56]))
if R==0{goto k
}
if uint32(Q-1)<uint32(h+R){goto k
}
bX= *_i32(a,uint32(b)+uint32(_consts[54]))
S=bX
T=R
s:if h!=0{goto am
}
an:b0= *_i32(a,uint32(b)+uint32(_consts[54]))
b1= *_i32(a,uint32(b)+uint32(_consts[56]))
b2=0
*_u8(a,uint32(b0+b1+h))=uint8(b2)
b3= *_i32(a,uint32(b)+uint32(_consts[56]))
*_i32(a,uint32(b)+uint32(_consts[56]))=b3+h
Fn11415(m,j)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
c=c+2
goto b
R:bQ= *(*int32)(unsafe.Add(a,_consts[64]))
bR=Fn13251(m,bQ,9313029,9)
a=m.M
r=bR
goto j
Q:bO= *(*int32)(unsafe.Add(a,_consts[64]))
bP=Fn13251(m,bO,9270328,11)
a=m.M
r=bP
goto j
P:bM= *(*int32)(unsafe.Add(a,_consts[64]))
bN=Fn13251(m,bM,9182162,9)
a=m.M
r=bN
goto j
aj:P=aG
goto ak
al:bW=95
*_u8(a,uint32(P))=uint8(bW)
goto ai
k:bY= *_i32(a,uint32(b)+uint32(_consts[54]))
aH=h+1024
s=Fn38025(m,bY,Q+aH)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[54]))=s
bZ= *_i32(a,uint32(b)+uint32(_consts[57]))
*_i32(a,uint32(b)+uint32(_consts[57]))=bZ+aH
aI= *_i32(a,uint32(b)+uint32(_consts[56]))
if aI!=0{S=s
T=aI
goto s
}
aJ=0
*_u8(a,uint32(s))=uint8(aJ)
S=s
T=aJ
goto s
am:base.MemoryCopy(m,S+T,j,h)
goto an
F:b6= *_i32(a,uint32(aK))
aL= *_i32(a,uint32(b6+20))
b7= *(*int32)(unsafe.Add(a,_consts[65]))
if aL!=0{goto ao
}
aM=b7
ap:U=aM
goto G
ao:aM=aL
goto ap
H:t=U+20
goto I
K:V=aP
goto L
M:cf=95
*_u8(a,uint32(V))=uint8(cf)
goto J
g:ch= *_i32(a,uint32(b)+uint32(_consts[54]))
aQ=i+1024
u=Fn38025(m,ch,W+aQ)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[54]))=u
ci= *_i32(a,uint32(b)+uint32(_consts[57]))
*_i32(a,uint32(b)+uint32(_consts[57]))=ci+aQ
aR= *_i32(a,uint32(b)+uint32(_consts[56]))
if aR!=0{Y=u
Z=aR
goto p
}
aS=0
*_u8(a,uint32(u))=uint8(aS)
Y=u
Z=aS
goto p
N:base.MemoryCopy(m,Y+Z,k,i)
goto O
f:cq= *_i32(a,uint32(b)+uint32(_consts[54]))
aU=1025
v=Fn38025(m,cq,aa+aU)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[54]))=v
cr= *_i32(a,uint32(b)+uint32(_consts[57]))
*_i32(a,uint32(b)+uint32(_consts[57]))=cr+aU
aV= *_i32(a,uint32(b)+uint32(_consts[56]))
if aV!=0{ac=v
ad=aV
goto o
}
aW=0
*_u8(a,uint32(v))=uint8(aW)
ac=v
ad=aW
goto o
e:cy= *_i32(a,uint32(b)+uint32(_consts[54]))
aZ=1025
w=Fn38025(m,cy,ae+aZ)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[54]))=w
cz= *_i32(a,uint32(b)+uint32(_consts[57]))
*_i32(a,uint32(b)+uint32(_consts[57]))=cz+aZ
a0= *_i32(a,uint32(b)+uint32(_consts[56]))
if a0!=0{ag=w
ah=a0
goto n
}
a1=0
*_u8(a,uint32(w))=uint8(a1)
ag=w
ah=a1
goto n
}
func Fn10087(m*base.Module,l0 int32){a:=m.M
var B,aH,b,aI,aJ,aK,aL,aM,e,d,W,X,aN,aO,f,g int32
var C,Y,D,aP,Z,aa,ab,aQ,aR,aS,aT,aU,aV,E,s,ac int32
var F,aW,ad,G,j,ae,aX,aY,aZ,af,a0,a1,a2,ag,H,a3 int32
var ah,ai,aj,t,c,a4,a5,a6,u,v,ak,I,a7,al,am,an int32
var a8,a9,ba,bb,bc,bd,J,w,ao,K,be,ap,L,k,aq,bf int32
var bg,bh,ar,bi,bj,bk,as,N,bl,bm,bn,l,bo,bp,bq,br int32
var x,at,au,y,av,O,bs,P,bt,aw,bu,bv,z,Q,R,n int32
var ax,o,h,A,bw,bx,S,T,U,ay,az,V,by,bz,bA,i int32
var bB,aA,aB,bC,bD,bE,bF,p,aC,bG,aD,bH,aE,bI,q,r int32
var bJ,aF,bK,aG,bL int32
_,_=bw,bx
B=0
aH=m.G0
b=aH-48
m.G0=b
aI=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if aI==B{goto g
}
aJ= *_i32(a,uint32(l0)+28)
aK= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+36)=aK
*_i32(a,uint32(b)+32)=aJ+20
Fn9927(m,8,7,9317826,9094851,b+32)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+28)
e=aM+20
d= *_i32(a,uint32(l0)+32)
W=b+44
X=b+40
aN= *(*int32)(unsafe.Add(a,_consts[67]))
aO=m.G0
f=aO-16
m.G0=f
g= *_i32(a,uint32(aN)+4)
C=Fn37997(m,e)
a=m.M
if e!=0{goto p
}
aT= *_i32(a,uint32(g))
aU= *_i32(a,uint32(g)+12)
aV=base.I32_rem_u_s(int32(-1237862857),aU)
E=0
s=0
ac=aT+aV<<2
q:F=0
aW= *_i32(a,uint32(ac))
ad= *_i32(a,uint32(aW))
if ad==F{H=F
goto h
}
G=ad
r:j= *_i32(a,uint32(G))
ae= *_i32(a,uint32(j)+12)
if e==0{goto s
}
if ae==1{goto b
}
aY= *_i32(a,uint32(j)+8)
if E!=aY{goto b
}
aZ=int32(*_u8(a,uint32(s)))
af= *_i32(a,uint32(j)+4)
a0=int32(*_u8(a,uint32(af)))
if aZ!=a0{goto b
}
a1=Fn37983(m,s,af,E)
a=m.M
if a1!=0{goto b
}
t:a2= *_i32(a,uint32(j))
*_i32(a,uint32(f+12))=a2
H=1
h:if H==0{goto u
}
O= *_i32(a,uint32(f)+12)
bs= *_i32(a,uint32(O))
switch bs-1{case 0,1:goto v
case 2:goto w
default:}
x:bz= *_i32(a,uint32(f)+12)
bA= *_i32(a,uint32(bz))
i=bA
d:m.G0=f+16
bB= *_i32(a,uint32(l0)+28)
aA=bB+20
aB= *_i32(a,uint32(l0)+32)
if i!=0{goto y
}
*_i32(a,uint32(b)+4)=aB
*_i32(a,uint32(b))=aA
Fn9927(m,8,7,9262917,9094786,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
g:m.G0=b+48
return
a:return
p:if C==0{goto z
}
Y=5381
D=e
A:aP=int32(*_i8(a,uint32(D)))
Z=aP^Y*33
aa=D+1
if uint32(aa)<uint32(e+C){Y=Z
D=aa
goto A
}
ab=Z
B:aQ= *_i32(a,uint32(g))
aR= *_i32(a,uint32(g)+12)
aS=base.I32_rem_u_s(ab,aR)
E=C
s=e
ac=aQ+aS<<2
goto q
z:ab=5381
goto B
C:H=F
goto h
b:ag= *_i32(a,uint32(G)+8)
if ag!=0{G=ag
goto r
}
goto C
s:if ae==0{goto b
}
aX= *_i32(a,uint32(j)+4)
if aX==s{goto t
}
goto b
u:a3=Fn37997(m,e)
a=m.M
ah=Fn37984(m,e,47,a3+1)
a=m.M
if ah==0{i=B
goto d
}
ai=1
aj=ah-e
t=aj+ai
c=Fn38022(m,aj+2)
a=m.M
if c!=0{goto D
}
E:a5=Fn37997(m,c)
a=m.M
a6=Fn37984(m,c,47,a5+1)
a=m.M
u=a6
F:v=u+(ai-c)
if c!=0{goto G
}
bb= *_i32(a,uint32(g))
bc= *_i32(a,uint32(g)+12)
bd=base.I32_rem_u_s(int32(-1237862857),bc)
J=0
w=0
ao=bb+bd<<2
H:K=0
be= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(be))
if ap==K{N=K
goto i
}
L=ap
I:k= *_i32(a,uint32(L))
aq= *_i32(a,uint32(k)+12)
if c==0{goto J
}
if aq==1{goto c
}
bg= *_i32(a,uint32(k)+8)
if J!=bg{goto c
}
bh=int32(*_u8(a,uint32(w)))
ar= *_i32(a,uint32(k)+4)
bi=int32(*_u8(a,uint32(ar)))
if bh!=bi{goto c
}
bj=Fn37983(m,w,ar,J)
a=m.M
if bj!=0{goto c
}
K:bk= *_i32(a,uint32(k))
*_i32(a,uint32(f+12))=bk
N=1
i:if N==0{goto j
}
bl= *_i32(a,uint32(f)+12)
bm= *_i32(a,uint32(bl))
if bm!=1{goto j
}
*_i32(a,uint32(X))=d
bn=0
l=Fn38022(m,20)
a=m.M
*_u8(a,uint32(l)+16)=uint8(bn)
*_i64(a,uint32(l)+8)=4294967296
*_i64(a,uint32(l))=0
*_i32(a,uint32(W))=l
bo= *_i32(a,uint32(f)+12)
bp= *_i32(a,uint32(bo)+8)
bq= *_i32(a,uint32(bp)+8)
*_i32(a,uint32(f))=bq
*_i32(a,uint32(f)+4)=v+e
Fn9948(m,l,8606821,f)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn38023(m,c)
a=m.M
i=1
goto d
D:if t==0{goto k
}
if t==0{goto k
}
base.MemoryCopy(m,c,e,t)
k:a4=0
*_u8(a,uint32(t+c))=uint8(a4)
goto E
L:Fn38023(m,c)
a=m.M
i=0
goto d
j:if u!=c{goto M
}
N:goto L
G:if v==0{goto O
}
ak=5381
I=c
P:a7=int32(*_i8(a,uint32(I)))
al=a7^ak*33
am=I+1
if uint32(am)<uint32(c+v){ak=al
I=am
goto P
}
an=al
Q:a8= *_i32(a,uint32(g))
a9= *_i32(a,uint32(g)+12)
ba=base.I32_rem_u_s(an,a9)
J=v
w=c
ao=a8+ba<<2
goto H
O:an=5381
goto Q
R:N=K
goto i
c:as= *_i32(a,uint32(L)+8)
if as!=0{L=as
goto I
}
goto R
J:if aq==0{goto c
}
bf= *_i32(a,uint32(k)+4)
if bf==w{goto K
}
goto c
M:x=c
at=0
S:au=int32(*_u8(a,uint32(x)))
if au==47{goto T
}
y=at
U:if au==0{goto V
}
av=x+1
if av!=u{x=av
at=y
goto S
}
V:if y!=0{u=y
goto F
}
goto N
T:y=x
goto U
l:V= *_i32(a,uint32(ay))
by= *_i32(a,uint32(V)+12)
*_i32(a,uint32(V)+12)=by+1
*_i32(a,uint32(X))=az
*_i32(a,uint32(W))=V
goto x
w:P= *_i32(a,uint32(O)+12)
bt= *_i32(a,uint32(P)+4)
aw=bt-1
if aw<0{i=B
goto d
}
bu= *_i32(a,uint32(P)+8)
bv= *_i32(a,uint32(P)+12)
z=0
Q=aw
W:R=int32(uint32(Q-z)>>1)+z
n=bv+R*bu
ax= *_i32(a,uint32(n)+4)
o= *_i32(a,uint32(n))
h= *_i32(a,uint32(n)+16)
A= *_i32(a,uint32(n)+20)
if h!=A{goto e
}
if h!=d{goto e
}
if o!=ax{goto e
}
S=o
m:ay=n+12
az=S
goto l
v:ay=O+8
az=d
goto l
X:i=0
goto d
n:if uint32(d)<uint32(h){goto Y
}
T=R+1
Z:if uint32(d)<uint32(h){goto aa
}
U=Q
ab:if T<=U{z=T
Q=U
goto W
}
goto X
e:bw=base.B2i32(uint32(A)<uint32(d))
if uint32(A)<uint32(d){goto o
}
if uint32(d)<uint32(h){goto o
}
if o==ax{S=o
goto m
}
o:bx=base.B2i32(uint32(d)<uint32(h))
if uint32(d)<uint32(h){goto n
}
if uint32(A)<uint32(d){goto n
}
S=d-h+o
goto m
Y:T=z
goto Z
aa:U=R-1
goto ab
y:bC= *_i32(a,uint32(b)+44)
bD= *_i32(a,uint32(bC)+8)
*_i32(a,uint32(b)+16)=aA
*_i32(a,uint32(b)+20)=aB
*_i32(a,uint32(b)+24)=bD
bE= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+28)=bE
Fn9927(m,8,7,9317164,8996499,b+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
p= *_i32(a,uint32(l0)+28)
aC= *_i32(a,uint32(p)+4)
if aC&64!=0{goto f
}
bG= *_i32(a,uint32(p))
aD=bG-1
*_i32(a,uint32(p))=aD
if aD!=0{goto f
}
if aC&128!=0{goto ac
}
Fn11415(m,p)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
f:aE= *_i32(a,uint32(b)+44)
bI= *_i32(a,uint32(aE)+8)
q= *_i32(a,uint32(aE))
r=Fn11462(m,(q+28)&-8)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(r)+16)=q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
aF=r+20
if q!=0{goto ad
}
ae: *_i32(a,uint32(l0)+28)=r
bK=0
*_u8(a,uint32(q+aF))=uint8(bK)
aG= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l0)+36)=aG
*_i32(a,uint32(l0)+32)=aG
goto g
ac:Fn38023(m,p)
a=m.M
goto f
ad:base.MemoryCopy(m,aF,bI,q)
goto ae
}
func Fn11310(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var av,f,c,aw,ax,ay,az,aA,aB,u,I,o,d,p,aC,i int32
var j,J,aD,K,aE,aF,aG,L,aH,N,aI,aJ,aK,O,aL,P int32
var aM,aN,aO,aP,aQ,aR,g,b,aS,e,k,aT,Q,R,v,aU int32
var aV,aW,S,aX,aY,T,U,w,aZ,a0,a1,V,a2,a3,a4,a5 int32
var a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl int32
var bm,bn,bo,bp,bq,br,W,bs,bt,bu,bv,X,bw,bx,by,bz int32
var bA,x,bB,bC,Y,Z,aa,l,ab,ac,ad,bD,bE,ae,bF,af int32
var bG,ag,ah,q,bH,ai,y,z,bI,bJ,bK,bL,bM,bN,bO,bP int32
var bQ,bR,n,bS,bT,bU,A,aj,ak,h,B,bV,al,C,am,r int32
var s,an,bW,bX,ao,D,ap,E,F,aq,ar,G,bY,bZ,b0,b1 int32
var as,b2,b3,b4,b5,b6,b7,b8,b9,ca int32
var at,cb,t,cc,cd,au,ce,cf,H,cg int64
_=ce
av=m.G0
f=av-16
m.G0=f
c=int32(*_u8(a,uint32(l3)+24))
if uint32(c)<=150{goto v
}
if c==203{goto f
}
if c!=151{goto g
}
f:b5= *_i32(a,uint32(l2))
b6= *_i32(a,uint32(b5))
Fn11331(m,l0,l1,b6)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *_i32(a,uint32(l2))
b9= *_i32(a,uint32(b8)+4)
Fn11331(m,l0,l1,b9)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
b:m.G0=f+16
return
g:aw=int32(*_u8(a,uint32(l3)+25))
if aw==1{goto w
}
aA= *_i32(a,uint32(l0)+56)
aB= *_i32(a,uint32(l4))
u=aA+aB<<4
x:I=int32(*_u8(a,uint32(u)+8))
if I==254{goto y
}
e=I
k=u
z:switch e-254{case 0:goto j
case 1:goto b
default:}
switch c-152{case 0:goto k
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,37,38,39,40,41,42,44,45:goto l
case 17:goto A
case 35,36,43:goto B
case 46:goto C
default:}
switch c-43{case 0,3:goto D
case 1,4:goto k
case 2,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33:goto l
case 34:goto m
default:}
if c==125{goto m
}
l:aY= *_i32(a,uint32(l2)+16)
if aY==0{goto b
}
T=0
U=T
w=T
E:aZ= *_i32(a,uint32(l2))
a0= *_i32(a,uint32(aZ+w))
Fn11331(m,l0,l1,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
V=U+1
a2= *_i32(a,uint32(l2)+16)
if uint32(V)<uint32(a2){U=V
w=w+4
goto E
}
goto b
F:if c==78{goto f
}
goto g
v:switch c-107{case 0,19:goto f
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto g
default:goto F
}
j:aT= *_i32(a,uint32(l2)+16)
if aT==0{goto b
}
Q=0
R=Q
v=Q
G:aU= *_i32(a,uint32(l2))
aV= *_i32(a,uint32(aU+v))
Fn11331(m,l0,l1,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
S=R+1
aX= *_i32(a,uint32(l2)+16)
if uint32(S)<uint32(aX){R=S
v=v+4
goto G
}
goto b
w:ax= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(ax)+124)
az= *_i32(a,uint32(l3)+4)
u=ay+az<<4
goto x
y:o= *_i32(a,uint32(l4))
d=0
p= *_i32(a,uint32(l0)+4)
aC= *_i32(a,uint32(p)+44)
i=aC+o*40
j= *_i32(a,uint32(i))
if j&1022==d{b=d
goto c
}
if j&1!=0{b=d
goto c
}
if j&1020==0{goto H
}
if j&1018==0{goto I
}
if j&1014==0{goto J
}
if j&1006!=0{b=d
goto c
}
aP=int32(*_u8(a,uint32(i)+4))
if aP&1==0{b=d
goto c
}
aQ=int32(*_u8(a,uint32(i)+25))
if aQ!=0{b=d
goto c
}
aR=int32(*_u8(a,uint32(i)+24))
if aR!=0{b=d
goto c
}
at= *_i64(a,uint32(i)+8)
cb= *_i64(a,uint32(i)+16)
if at!=cb{b=d
goto c
}
*_i64(a,uint32(f))=at
g=4
d: *_i32(a,uint32(f)+8)=g
b=f
c:if b==0{goto j
}
aS=int32(*_u8(a,uint32(b)+8))
e=aS
k=b
goto z
H:J=1
aD= *_i32(a,uint32(p)+40)
K= *_i32(a,uint32(aD+o<<5)+8)
if K<0{g=J
goto d
}
aE= *_i32(a,uint32(l0))
aF= *_i32(a,uint32(aE)+68)
aG=int32(*_u8(a,uint32(aF+K*28)+24))
if aG!=124{g=J
goto d
}
b=d
goto c
I:L=2
aH= *_i32(a,uint32(p)+40)
N= *_i32(a,uint32(aH+o<<5)+8)
if N<0{g=L
goto d
}
aI= *_i32(a,uint32(l0))
aJ= *_i32(a,uint32(aI)+68)
aK=int32(*_u8(a,uint32(aJ+N*28)+24))
if aK!=124{g=L
goto d
}
b=d
goto c
J:O=3
aL= *_i32(a,uint32(p)+40)
P= *_i32(a,uint32(aL+o<<5)+8)
if P<0{g=O
goto d
}
aM= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(aM)+68)
aO=int32(*_u8(a,uint32(aN+P*28)+24))
if aO!=124{g=O
goto d
}
b=d
goto c
a:return
n:bY= *_i32(a,uint32(ar)+68)
bZ= *_i32(a,uint32(aq)+16)
if G!=0{goto K
}
b1= *_i32(a,uint32(l3)+16)
as=b1
L:b2=base.I32_div_s(as+l3-bY,int32(7))
b3= *_i32(a,uint32(bZ+b2))
Fn11331(m,l0,l1,b3)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
goto b
o:h= *_i32(a,uint32(k))
au= *_i64(a,uint32(h)+8)
if au==0{goto M
}
H=au
N:B= *_i32(a,uint32(A)+16)
bV= *_i32(a,uint32(A)+12)
al= *_i32(a,uint32(B+(bV|base.I32_wrap_i64(H))<<2))
if al== -1{goto O
}
C=al+B
am= *_i32(a,uint32(C)+24)
if am==h{E=C
goto p
}
r=C
s=am
P:cg= *_i64(a,uint32(r)+16)
if cg!=H{goto h
}
if s==0{goto h
}
an= *_i32(a,uint32(s)+16)
bW= *_i32(a,uint32(h)+16)
if an!=bW{goto h
}
bX=Fn37983(m,s+20,h+20,an)
a=m.M
if bX==0{E=r
goto p
}
h:ao= *_i32(a,uint32(r)+12)
if ao== -1{goto Q
}
D=ao+B
ap= *_i32(a,uint32(D)+24)
if ap!=h{r=D
s=ap
goto P
}
E=D
p:F=E
q:aq=aj
ar=ak
G=F
goto n
e:bS= *_i32(a,uint32(l2))
bT= *_i32(a,uint32(bS+n<<2))
Fn11331(m,l0,l1,bT)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
goto b
R:bR=int32(*_u8(a,uint32(f)+8))
n=base.B2i32(bR==3)
goto e
B:if c!=187{goto r
}
if e!=4{goto r
}
W= *_i32(a,uint32(l0))
bs= *_i32(a,uint32(W)+124)
bt= *_i32(a,uint32(l3)+8)
bu= *_i32(a,uint32(bs+bt<<4))
bv= *_i32(a,uint32(l0)+4)
l=bu
ab=bv
ac=W
S:t= *_i64(a,uint32(k))
ad=0
bD=int32(*_u8(a,uint32(l)+8))
if bD&4!=0{goto T
}
af= *_i32(a,uint32(l)+16)
bG= *_i32(a,uint32(l)+12)
ag= *_i32(a,uint32(af+(bG|base.I32_wrap_i64(t))<<2))
if ag== -1{y=ad
goto i
}
ah=ag
U:q=ah+af
cd= *_i64(a,uint32(q)+16)
if cd!=t{goto s
}
bH= *_i32(a,uint32(q)+24)
if bH!=0{goto s
}
z=q
t:aq=ab
ar=ac
G=z
goto n
m:if e!=7{goto V
}
bq= *_i32(a,uint32(k))
br= *_i32(a,uint32(bq)+24)
n=base.B2i32(br!=0)
goto e
C:n=base.B2i32(e!=1)
goto e
A:n=base.B2i32(e==1)
goto e
k:bb=Fn11324(m,f,k)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb== -1{goto W
}
bj=int32(*_u8(a,uint32(f)+8))
n=base.B2i32(bj==2)
goto e
D:a3=Fn11324(m,f,k)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!= -1{goto R
}
a5= *_i32(a,uint32(l2))
a6= *_i32(a,uint32(a5))
Fn11331(m,l0,l1,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(l2))
a9= *_i32(a,uint32(a8)+4)
Fn11331(m,l0,l1,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
W:bd= *_i32(a,uint32(l2))
be= *_i32(a,uint32(bd))
Fn11331(m,l0,l1,be)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(l2))
bh= *_i32(a,uint32(bg)+4)
Fn11331(m,l0,l1,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
V:bk= *_i32(a,uint32(l2))
bl= *_i32(a,uint32(bk))
Fn11331(m,l0,l1,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *_i32(a,uint32(l2))
bo= *_i32(a,uint32(bn)+4)
Fn11331(m,l0,l1,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
u:if bA==0{goto X
}
bQ= *_i32(a,uint32(l2)+16)
n=bQ-1
goto e
r:if c!=188{goto Y
}
if e==6{X= *_i32(a,uint32(l0))
bw= *_i32(a,uint32(X)+124)
bx= *_i32(a,uint32(l3)+8)
by= *_i32(a,uint32(bw+bx<<4))
bz= *_i32(a,uint32(l0)+4)
A=by
aj=bz
ak=X
goto o
}
Y:bA=base.B2i32(c!=195)
if c!=195{goto u
}
if base.B2i32(e==4)|base.B2i32(e==6)==0{goto u
}
x= *_i32(a,uint32(l0))
bB= *_i32(a,uint32(x)+124)
bC= *_i32(a,uint32(l3)+8)
Y=4
Z= *_i32(a,uint32(bB+bC<<(uint(Y)%32)))
aa= *_i32(a,uint32(l0)+4)
if e!=Y{A=Z
aj=aa
ak=x
goto o
}
l=Z
ab=aa
ac=x
goto S
i:z=y
goto t
T:cc=int64(*_u32(a,uint32(l)+20))
if uint64(t)<uint64(cc){goto Z
}
aa:z=0
goto t
Z:bE= *_i32(a,uint32(l)+16)
ae=bE+base.I32_wrap_i64(t)<<4
bF=int32(*_u8(a,uint32(ae)+8))
if bF!=0{y=ae
goto i
}
goto aa
ab:y=ad
goto i
s:ai= *_i32(a,uint32(q)+12)
if ai!= -1{ah=ai
goto U
}
goto ab
X:bI= *_i32(a,uint32(l0)+4)
bJ= *_i32(a,uint32(bI)+16)
bK= *_i32(a,uint32(l3)+16)
bL= *_i32(a,uint32(l0))
bM= *_i32(a,uint32(bL)+68)
bN=base.I32_div_s(l3+bK-bM,int32(7))
bO= *_i32(a,uint32(bJ+bN))
Fn11331(m,l0,l1,bO)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
goto b
M:ce=Fn13772(m,h)
a=m.M
cf= *_i64(a,uint32(h)+8)
H=cf
goto N
O:F=0
goto q
Q:F=0
goto q
K:b0= *_i32(a,uint32(G))
as=b0
goto L
}
func Fn12094(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var X,c,z,j,f,Y,u,p,q,Z,aa,ab,ac,ad,A,ae int32
var v,r,s,t,af,ag,ah,ai,aj,ak,w,al,am,x,B,an int32
var ao,ap,aq,ar,C,D,E,y,h,g,k,as,l,at,F,G int32
var au,H,I,av,aw,ax,J,d,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,K,aL,L,aM,N,aN,O,aO,aP,aQ,i int32
var aR,aS,b,aT,n,aU,P,Q,aV,R,S,aW,aX,aY,T,e int32
var aZ,U,a0,a1,a2,a3,a4,V,a5,W,a6,o int32
var a7,a8,a9,ba,bb int64
_,_,_=aB,aH,a1
X=m.G0
c=X-32
m.G0=c
z=int32(*_u8(a,uint32(l1)+8))
if z!=10{goto m
}
j= *_i32(a,uint32(l1))
f=j+8
Y= *_i32(a,uint32(j)+24)
if Y!=0{goto n
}
ae=int32(*_u8(a,uint32(j)+16))
v=ae
r=f
o:s=1
t= *_i32(a,uint32(l0)+28)
if int32(uint32(t)>>(uint(v)%32))&s!=0{o=s
goto e
}
if t&29360128==0{w=t
goto j
}
if v&255!=8{w=t
goto j
}
af= *_i32(a,uint32(l0)+20)
ag= *_i32(a,uint32(r))
ah= *_i32(a,uint32(ag)+16)
a8= *_i64(a,uint32(l0+24))
*_i64(a,uint32(c))=a8
ai=Fn12058(m,af,c,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{o=s
goto e
}
ak= *_i32(a,uint32(l0)+28)
w=ak
j:al=Fn12049(m,w,r,l2,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{o=s
goto e
}
i=r
d:if l3==0{goto p
}
aS=m.G0
b=aS-48
m.G0=b
aT= *(*int32)(unsafe.Add(a,_consts[7]))
if aT!=0{goto f
}
bb= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+32)=bb
n=Fn11835(m,b+32)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
P=int32(*_u8(a,uint32(i)+8))
if P==10{goto q
}
R=i
S=P
r:switch S&255-2{case 0,1,16:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8,9,13,15:goto z
case 10:goto A
case 11:goto B
case 12:goto C
case 14:goto D
case 17:goto E
default:T=8793884
}
F:e=T
b:aZ= *_i32(a,uint32(l0)+20)
U= *_i32(a,uint32(aZ)+4)
a0= *_i32(a,uint32(l0)+8)
a1=Fn11837(m,a0,b+44,b+40,0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(b+16))=n
*_i32(a,uint32(b))=e
*_i32(a,uint32(b)+4)=U
*_i32(a,uint32(b)+8)=U
a3= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+12)=a3
Fn13878(m,9203421,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
V= *_i32(a,uint32(n)+4)
if V&64!=0{goto f
}
a5= *_i32(a,uint32(n))
W=a5-1
*_i32(a,uint32(n))=W
if W!=0{goto f
}
if V&128!=0{goto G
}
Fn11415(m,n)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
f:m.G0=b+48
k:o=0
e:m.G0=c+32
return o
g:x= *_i32(a,uint32(j)+8)
B= *_i32(a,uint32(j)+16)
*_i32(a,uint32(c)+24)=B
an= *_i32(a,uint32(j)+12)
*_i32(a,uint32(c)+20)=an
*_i32(a,uint32(c)+16)=x
if B&65280!=0{goto H
}
I:ap= *_i32(a,uint32(l0)+28)
aq=Fn12050(m,ap,c+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto J
}
Fn13803(m,c+16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
i=f
goto d
K:if p&32==0{i=f
goto d
}
if q!=4{i=f
goto d
}
goto g
m:v=z
r=l1
goto o
n:u=1
p= *_i32(a,uint32(l0)+28)
q=int32(*_u8(a,uint32(j)+16))
if int32(uint32(p)>>(uint(q)%32))&u!=0{o=u
goto e
}
if p&29360128==0{goto l
}
if q!=8{goto l
}
Z= *_i32(a,uint32(l0)+20)
aa= *_i32(a,uint32(f))
ab= *_i32(a,uint32(aa)+16)
a7= *_i64(a,uint32(l0+24))
*_i64(a,uint32(c)+8)=a7
ac=Fn12058(m,Z,c+8,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{o=u
goto e
}
if l2!=0{i=f
goto d
}
L:if p&112!=0{goto g
}
A=12
if p&A!=A{i=f
goto d
}
goto g
l:if l2!=0{goto K
}
if q==1{i=f
goto d
}
goto L
a:return 0
H:ao= *_i32(a,uint32(x))
*_i32(a,uint32(x))=ao+1
goto I
J:C= *_i32(a,uint32(l1))
D= *_i32(a,uint32(C)+24)
if D&1!=0{goto M
}
E=C+24
N:y= *_i32(a,uint32(E))
h=m.G0
g=h+ -64
m.G0=g
a9= *_i64(a,uint32(y)+24)
*_i64(a,uint32(g)+48)=a9
k=Fn11835(m,h+-16)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
ba= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(g)+40)=ba
l=Fn11835(m,h+-24)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
F=int32(*_u8(a,uint32(f)+8))
if F==10{goto O
}
H=f
I=F
P:switch I&255-2{case 0,1,16:goto Q
case 2:goto R
case 3:goto S
case 4:goto T
case 5:goto U
case 6:goto V
case 7:goto W
case 8,9,13,15:goto X
case 10:goto Y
case 11:goto Z
case 12:goto aa
case 14:goto ab
case 17:goto ac
default:J=8793884
}
ad:d=J
c:ay= *_i32(a,uint32(y)+20)
az= *_i32(a,uint32(ay)+4)
aA= *_i32(a,uint32(y)+8)
aB=Fn11837(m,aA,h+-4,h+-8,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(g)+56)
aE= *_i32(a,uint32(l0)+20)
aF= *_i32(a,uint32(aE)+4)
aG= *_i32(a,uint32(l0)+8)
aH=Fn11837(m,aG,h+-4,h+-8,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(h+-48))=aF
*_i32(a,uint32(h+-40))=l
aJ= *_i32(a,uint32(g)+56)
*_i32(a,uint32(h+-44))=aJ
*_i32(a,uint32(g))=d
*_i32(a,uint32(g)+4)=az
*_i32(a,uint32(g)+8)=aD
*_i32(a,uint32(g)+12)=k
Fn13878(m,9203575,g)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
K= *_i32(a,uint32(k)+4)
if K&64!=0{goto h
}
aL= *_i32(a,uint32(k))
L=aL-1
*_i32(a,uint32(k))=L
if L!=0{goto h
}
if K&128!=0{goto ae
}
Fn11415(m,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
h:N= *_i32(a,uint32(l)+4)
if N&64!=0{goto i
}
aN= *_i32(a,uint32(l))
O=aN-1
*_i32(a,uint32(l))=O
if O!=0{goto i
}
if N&128!=0{goto af
}
Fn11415(m,l)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
i:m.G0=g- -64
Fn13803(m,c+16)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto k
M:E=D&-2+8
goto N
Q:J=8787396
goto ad
X:base.Wasm_trap_unreachable()
for{}
ac:d=8524527
goto c
ab:d=9023364
goto c
aa:d=9017202
goto c
U:d=8423666
goto c
Z:d=8952703
goto c
Y:d=8952984
goto c
W:d=8987399
goto c
T:d=8850815
goto c
S:d=8524692
goto c
R:d=8482294
goto c
V:av= *_i32(a,uint32(H))
aw= *_i32(a,uint32(av)+16)
ax= *_i32(a,uint32(aw)+4)
d=ax+20
goto c
O:G= *_i32(a,uint32(f))
au=int32(*_u8(a,uint32(G)+16))
H=G+8
I=au
goto P
ae:Fn38023(m,k)
a=m.M
goto h
af:Fn38023(m,l)
a=m.M
goto i
p:Fn12059(m,l0,i)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto k
s:T=8787396
goto F
z:base.Wasm_trap_unreachable()
for{}
E:e=8524527
goto b
D:e=9023364
goto b
C:e=9017202
goto b
w:e=8423666
goto b
B:e=8952703
goto b
A:e=8952984
goto b
y:e=8987399
goto b
v:e=8850815
goto b
u:e=8524692
goto b
t:e=8482294
goto b
x:aW= *_i32(a,uint32(R))
aX= *_i32(a,uint32(aW)+16)
aY= *_i32(a,uint32(aX)+4)
e=aY+20
goto b
q:Q= *_i32(a,uint32(i))
aV=int32(*_u8(a,uint32(Q)+16))
R=Q+8
S=aV
goto r
G:Fn38023(m,n)
a=m.M
goto f
}
func Fn12519(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,d,aj,l,t,ak,G,al,e,H,I,am,n,an,ao,ap int32
var u,aq,J,ar,K,as,at,h,au,L,av,aw,v,ax,N,ay int32
var b,az,i,O,g,w,r,aA,x,y,o,P,z,Q,R,S int32
var A,aB,T,U,V,aC,k,aD,p,B,aE,aF,aG,aH,aI,W int32
var aJ,aK,aL,aM,q,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,X,aZ,Y,a0,a1,a2,a3,a4,a5,a6,C,a7,Z,a8,aa int32
var a9,ba,bb,ab int32
var bc,bd,ac,D,ad,E,s,be,bf,j,ae,bg,f,af int64
var c,ag,F,ah float64
_,_=aP,a4
ai=m.G0
d=ai-48
m.G0=d
*_i32(a,uint32(l0))=l1
aj= *_i32(a,uint32(l1)+4)
l=l0+aj
t=int32(*_u8(a,uint32(l)+8))
ak=int32(*_u8(a,uint32(l1)+16))
if ak&1!=0{goto j
}
if t&255!=10{b=l
goto c
}
h= *_i32(a,uint32(l))
au= *_i32(a,uint32(h))
L=au-1
*_i32(a,uint32(h))=L
if L==0{goto k
}
v=h+8
ax=int32(*_u8(a,uint32(h)+17))
if ax==0{b=v
goto c
}
N= *_i32(a,uint32(v))
ay= *_i32(a,uint32(N))
*_i32(a,uint32(N))=ay+1
b=v
c:az= *_i32(a,uint32(l1)+8)
i=l0+az
O=int32(*_u8(a,uint32(i)+8))
if O!=6{goto l
}
g= *_i32(a,uint32(i))
w=int32(*_i8(a,uint32(g)+20))
if 57<w{q=g
goto d
}
r= *_i32(a,uint32(g)+16)
if w<=47{goto m
}
n:x=g+20
y=d+24
o=0
P=int32(*_u8(a,uint32(x)))
z=base.B2i32(P==45)
Q=x+z
ac=int64(*_i8(a,uint32(Q)))
if base.B2i32(1<uint32(r))&base.B2i32(ac==48)!=0{k=o
goto e
}
if 19<r-z{k=o
goto e
}
D=ac-48
*_i64(a,uint32(y))=D
if P==45{goto o
}
R=1
p:if r!=R{goto q
}
s=D
r:aC=int32(*_u8(a,uint32(x)))
if aC==45{goto s
}
if s<0{k=o
goto e
}
t:k=1
e:if k==0{q=g
goto d
}
be= *_i64(a,uint32(d)+24)
af=be
u:a2= *_i32(a,uint32(l1)+12)
a3= *_i32(a,uint32(l0+a2))
a4=Fn13303(m,a3,af,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f:a6= *_i32(a,uint32(l1)+8)
C=l0+a6
a7=int32(*_u8(a,uint32(C)+9))
if a7==0{goto g
}
Z= *_i32(a,uint32(C))
a8= *_i32(a,uint32(Z))
aa=a8-1
*_i32(a,uint32(Z))=aa
if aa!=0{goto g
}
a9= *_i32(a,uint32(C))
Fn13802(m,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
g:bb= *_i32(a,uint32(l0))
ab=bb+28
v:m.G0=d+48
return ab
j:if t&255==12{goto w
}
e=l
H=t
x:if H&255==10{goto y
}
n=Fn11437(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i64(a,uint32(n))=111669149698
bc= *_i64(a,uint32(e))
ao= *_i32(a,uint32(e)+8)
*_i32(a,uint32(n)+24)=0
*_i32(a,uint32(n)+16)=ao
*_i64(a,uint32(n)+8)=bc
*_i32(a,uint32(e)+8)=778
*_i32(a,uint32(e))=n
z:ap= *_i32(a,uint32(l1)+4)
u=l0+ap
aq=int32(*_u8(a,uint32(u)+9))
if aq==0{b=e
goto c
}
J= *_i32(a,uint32(u))
ar= *_i32(a,uint32(J))
K=ar-1
*_i32(a,uint32(J))=K
if K!=0{b=e
goto c
}
as= *_i32(a,uint32(u))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b=e
goto c
w:G= *_i32(a,uint32(l))
al=int32(*_u8(a,uint32(G)+8))
e=G
H=al
goto x
y:I= *_i32(a,uint32(e))
am= *_i32(a,uint32(I))
*_i32(a,uint32(I))=am+1
goto z
a:return 0
k:bd= *_i64(a,uint32(h)+8)
av= *_i32(a,uint32(h)+16)
*_i32(a,uint32(d)+40)=av
*_i64(a,uint32(d)+32)=bd
Fn11458(m,h)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b=d+32
goto c
b: *_i64(a,uint32(d)+24)=f
af=f
goto u
A:Fn12533(m,i)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=int32(*_u8(a,uint32(b)+9))
if aY==0{goto f
}
X= *_i32(a,uint32(b))
aZ= *_i32(a,uint32(X))
Y=aZ-1
*_i32(a,uint32(X))=Y
if Y!=0{goto f
}
a0= *_i32(a,uint32(b))
Fn13802(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto f
B:aU= *_i32(a,uint32(i))
ae= *_i64(a,uint32(aU)+8)
*_i64(a,uint32(d)+8)=ae
*_i64(a,uint32(d))=ae
Fn13870(m,2,9531794,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW= *_i32(a,uint32(i))
bg= *_i64(a,uint32(aW)+8)
f=bg
goto b
C:f=1
goto b
D:f=0
goto b
E:c= *_f64(a,uint32(i))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto F
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto G
}
j=base.I64_trunc_sat_f64_s(c)
h:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{f=j
goto b
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{f=j
goto b
}
if base.F64_eq(c,base.F64_convert_i64_s(j))!=0{f=j
goto b
}
Fn13652(m,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=j
goto b
d:aN= *_i32(a,uint32(l1)+12)
aO= *_i32(a,uint32(l0+aN))
aP=Fn13286(m,aO,q,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto f
H:aD= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(b))
B= *_i32(a,uint32(b)+8)
if B&65280!=0{goto I
}
J:Fn13870(m,8192,9081252,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn13803(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(b)+8)=B
*_i32(a,uint32(b)+4)=aD
*_i32(a,uint32(b))=p
aH= *(*int32)(unsafe.Add(a,_consts[7]))
if aH!=0{goto K
}
aM= *(*int32)(unsafe.Add(a,_consts[65]))
q=aM
goto d
L:bf= *_i64(a,uint32(i))
f=bf
goto b
l:switch O-1{case 0:goto H
case 1:goto D
case 2:goto C
case 3:goto L
case 4:goto E
default:goto A
case 8:goto B
}
m:if w!=45{q=g
goto d
}
aA=int32(*_u8(a,uint32(g)+21))
if uint32((aA-58)&255)<246{q=g
goto d
}
goto n
o:R=2
goto p
q:S=z^ -1+r
ad=D
A=Q+1
M:aB=int32(*_u8(a,uint32(A)))
T=aB-48
if 9<uint32(T&255){k=o
goto e
}
E=ad*10+base.I64_extend_i32_u(T)&255
*_i64(a,uint32(y))=E
U=1
V=S-U
if V!=0{S=V
ad=E
A=A+U
goto M
}
s=E
goto r
s:if s-1<0{k=o
goto e
}
*_i64(a,uint32(y))=0-s
goto t
I:aE= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aE+1
goto J
K:if B&65280==0{goto i
}
aI= *_i32(a,uint32(p))
W=aI-1
*_i32(a,uint32(p))=W
if W!=0{goto i
}
aJ= *_i32(a,uint32(b))
Fn13802(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
i:aL= *_i32(a,uint32(l0))
ab=aL
goto v
F:Fn13653(m,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
j=0
goto h
G:Fn13653(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ag=float64(1.8446744073709552e+19)
F=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),ag)),c)
if base.F64_lt(F,float64(0))!=0{goto N
}
ah=F
O:j=base.I64_trunc_sat_f64_u(ah)
goto h
N:ah=base.F64_add(F,ag)
goto O
}
func Fn12842(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aw,ax,ay,b,az,d,aA,aB,aC,aD,aE,aF,aG,z,g,aH int32
var l,n,i,aI,aJ,A,aK,aL,B,q,C,aM,D,E,F,G int32
var h,H,I,o,J,K,L,N,r,O,P,Q,R,s,S,T int32
var U,j,V,W,X,aN,aO,p,Y,Z,t,u,aa,ab,ac,ad int32
var ae,c,af,f,ag,ah,v,aP,aQ,ai,aR,aS,aj,aT,aU,aV int32
var aW,ak,aX,aY,al,k,am,aZ,an,a0,ao,a1,a2,ap,w,a3 int32
var a4,a5,e,aq,a6,ar,as,a7,a8,a9,at,ba,bb,bc,bd,be int32
var x,bf,au,av,y,bg int32
var bh,bi,bj,bk int64
_,_,_,_=aV,a5,a7,bb
aw=m.G0
ax=m.G4
if aw-ax<65536{goto k
}
ay=m.G0
m.G0=ay-32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=az
d= *_i32(a,uint32(b)+12)
aA=int32(*_u8(a,uint32(d)+5))
if aA&8==0{goto c
}
Fn12067(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *(*int32)(unsafe.Add(a,_consts[7]))
if aC==0{goto c
}
aD=int32(*_u8(a,uint32(l1)+27))
if aD&6==0{goto d
}
aE= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aE)+8)=0
d:al= *_i32(a,uint32(b)+28)
if al!=0{goto l
}
m:w= *_i32(a,uint32(b)+24)
if w&134479872!=0{goto n
}
*(*int32)(unsafe.Add(a,_consts[68]))=b
b:be= *(*int32)(unsafe.Add(a,_consts[7]))
if be!=0{goto o
}
av=l1+28
p:y=av
e:bg=m.G0
m.G0=bg+32
return y
k:base.Wasm_trap_unreachable()
for{}
c:aF=int32(*_u8(a,uint32(d)))
if aF==2{goto q
}
*(*int32)(unsafe.Add(a,_consts[69]))=b
*_i32(a,uint32(b)+32)=l0
aS= *_i32(a,uint32(l1)+12)
aj=l0+aS
*_i32(a,uint32(aj)+8)=1
aT= *_i32(a,uint32(d)+56)
m.T0[aT].(func(*base.Module,int32,int32))(m,b,aj)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=27830836
aW= *(*int32)(unsafe.Add(a,_consts[70]))
ak=aW-1
*(*int32)(unsafe.Add(a,_consts[70]))=ak
if ak==0{goto r
}
s:aX=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if aX==1{goto t
}
u: *(*int32)(unsafe.Add(a,_consts[69]))=l0
goto d
a:return 0
q:aG= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+32)=l0
*_i32(a,uint32(b)+4)=0
z= *_i32(a,uint32(d)+68)
*_i32(a,uint32(b))=z
*_i32(a,uint32(b)+8)=l0+aG
g= *_i32(a,uint32(b)+28)
aH= *_i32(a,uint32(d)+20)
if uint32(aH)<uint32(g){goto v
}
aO=int32(*_u8(a,uint32(d)+5))
if aO&1!=0{goto f
}
*_i32(a,uint32(b))=z+g*28
f:p= *_i32(a,uint32(d)+60)
if uint32(p)<=uint32(g){goto g
}
Y=b+g<<4+48
Z=p-g
t=Z&7
if t!=0{goto w
}
ad=Y
ae=Z
x:if 4294967288<uint32(g-p){goto g
}
c=ad
af=ae
y:f=0
*_i32(a,uint32(c+120))=f
*_i32(a,uint32(c+104))=f
*_i32(a,uint32(c+88))=f
*_i32(a,uint32(c+72))=f
*_i32(a,uint32(c+56))=f
*_i32(a,uint32(c+40))=f
*_i32(a,uint32(c+24))=f
ag=8
*_i32(a,uint32(c+ag))=f
ah=af-ag
if ah!=0{c=c+128
af=ah
goto y
}
g:v= *_i32(a,uint32(d)+36)
if v&1!=0{goto z
}
ai=v
A: *(*int32)(unsafe.Add(a,_consts[69]))=b
*_i32(a,uint32(b)+40)=ai
aR= *_i32(a,uint32(b))
y=aR|1
goto e
v:l= *_i32(a,uint32(b)+28)
n= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(n)+20)
aI=int32(*_u8(a,uint32(n)+5))
if aI&1==0{goto B
}
C:A=l<<4
aK= *_i32(a,uint32(n)+44)
aL= *_i32(a,uint32(n)+60)
B=aK+aL
if i==B{goto D
}
E=b+A
F=(B-i)<<4
if i+1==l{goto E
}
G=l-i
h=E
H=0
I=G& -2
F:o=h+F
J=40
K=h+J
L= *_i32(a,uint32(K))
*_i32(a,uint32(o+J))=L
N=0
*_i32(a,uint32(K))=N
r=32
bh= *_i64(a,uint32(h+r))
*_i64(a,uint32(o+r))=bh
O=24
P=h+O
Q= *_i32(a,uint32(P))
*_i32(a,uint32(o+O))=Q
R=16
bi= *_i64(a,uint32(h+R))
*_i64(a,uint32(o+R))=bi
*_i32(a,uint32(P))=N
s=Q|(H|L)
S=h-r
T=I-2
if T!=0{h=S
H=s
I=T
goto F
}
if G&1==0{X=s
goto G
}
U=s
j=S+32
H:V=F+j
W= *_i32(a,uint32(j)+8)
*_i32(a,uint32(V)+8)=W
bj= *_i64(a,uint32(j))
*_i64(a,uint32(V))=bj
*_i32(a,uint32(j)+8)=0
X=U|W
G:if X&65280==0{goto h
}
I:aN= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=aN|524288
h:goto f
B:aJ= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aJ+i*28
goto C
D:q=b+A+41
C=i-l
J:aM=int32(*_u8(a,uint32(q)))
if aM!=0{goto I
}
D=C+1
if D!=0{q=q-16
C=D
goto J
}
goto h
E:U=0
j=E+32
goto H
w:u=Y
aa=t
K: *_i32(a,uint32(u+8))=0
ab=u+16
ac=aa-1
if ac!=0{u=ab
aa=ac
goto K
}
ad=ab
ae=p-g-t
goto x
z:aP= *(*int32)(unsafe.Add(a,_consts[72]))
aQ= *_i32(a,uint32(aP+v))
ai=aQ
goto A
r: *(*int32)(unsafe.Add(a,_consts[70]))=65536
m.Gophper.Yield(m)
a=m.M
goto s
t:Fn12099(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto u
l:k=b+48
am=al
L:aZ=int32(*_u8(a,uint32(k+9)))
if aZ==0{goto i
}
an= *_i32(a,uint32(k))
a0= *_i32(a,uint32(an))
ao=a0-1
*_i32(a,uint32(an))=ao
if ao!=0{goto i
}
a1= *_i32(a,uint32(k))
Fn13802(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
i:ap=am-1
if ap!=0{k=k+16
am=ap
goto L
}
goto m
n:if w&134217728!=0{goto M
}
N:if w&262144!=0{goto O
}
*(*int32)(unsafe.Add(a,_consts[68]))=b
goto b
M:a3= *_i32(a,uint32(b)+44)
Fn12107(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto N
O:a5=28089384
e= *(*int32)(unsafe.Add(a,_consts[73]))
aq= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[73]))=aq
bk= *_i64(a,uint32(aq))
*(*int64)(unsafe.Add(a,_consts[68]))=bk
a6= *_i32(a,uint32(e)+4)
ar=a6-e
if ar==16384{goto P
}
at= *(*int32)(unsafe.Add(a,_consts[74]))
if 31<uint32(at){goto j
}
ba= *(*int32)(unsafe.Add(a,_consts[75]))
if ar!=ba{goto j
}
bb=28090640
bc= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(e)+8)=bc
*(*int32)(unsafe.Add(a,_consts[74]))=at+1
*(*int32)(unsafe.Add(a,_consts[76]))=e
goto b
P:as= *(*int32)(unsafe.Add(a,_consts[77]))
if uint32(as)<=31{goto Q
}
Fn11415(m,e)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
Q:a7=28090648
a8= *(*int32)(unsafe.Add(a,_consts[78]))
*_i32(a,uint32(e)+8)=a8
*(*int32)(unsafe.Add(a,_consts[77]))=as+1
*(*int32)(unsafe.Add(a,_consts[78]))=e
goto b
j:Fn11415(m,e)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
o:x= *_i32(a,uint32(l0))
bf=int32(*_u8(a,uint32(x)+24))
if bf==149{av=x
goto p
}
*(*int32)(unsafe.Add(a,_consts[79]))=x
au=28089832
*_i32(a,uint32(l0))=au
y=au
goto e
}
func Fn13342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aK,aL,aM,h,aN,P,aO,t,Q,aP,R,S,aQ,d,T,U int32
var aR,u,aS,b,i,aT,V,aU,v,W,X,aV,Y,Z,j,aa int32
var ab,ac,aW,aX,ad,ae,k,af,l,ag,ah,ai,aj,w,x,y int32
var ak,al,am,z,an,n,aY,ao,aZ,ap,a0,aq,ar,a1,as,at int32
var o,a2,au,a3,av,A,a4,aw,B,ax,p,q,C,a5,D,E int32
var F,ay,az,aA,G,aB,H,aC,I,aD,e,f,a6,a7,J,a8 int32
var a9,K,aE,ba,aF,bb,L,aG,c,aH,r,bc int32
var s,bd,g,be,N,bf,bg,aI,bh,bi,O,bj,aJ,bk int64
aK=m.G0
aL=m.G4
if aK-aL<65536{goto k
}
aM=m.G0
m.G0=aM-32
h=m.G0
if l0==l1{goto l
}
aN= *(*int32)(unsafe.Add(a,_consts[80]))
if uint32(h)<=uint32(aN){goto m
}
t= *_i32(a,uint32(l0)+4)
if t&32!=0{goto n
}
if t&64==0{goto o
}
p:R= *_i32(a,uint32(l0)+24)
S= *_i32(a,uint32(l1)+24)
if R==S{goto q
}
if uint32(S)<uint32(R){goto r
}
aG= -1
s:c=aG
a:aH= *_i32(a,uint32(l0)+4)
if aH&64==0{goto t
}
u:m.G0=h
r=c
c:bc=m.G0
m.G0=bc+32
return r
k:base.Wasm_trap_unreachable()
for{}
l:m.G0=h
r=0
goto c
m:P=0
Fn13876(m,P,8711363,P)
a=m.M
aO=m.ExcPending
if aO==0{m.G0=h
r=1
goto c
}
e:return 0
n:Q=0
Fn13876(m,Q,9332733,Q)
a=m.M
aP=m.ExcPending
if aP!=0{goto e
}
m.G0=h
r=1
goto c
o: *_i32(a,uint32(l0)+4)=t|32
goto p
q:aQ= *_i32(a,uint32(l0)+20)
if aQ!=0{goto v
}
w:c=0
goto a
v:d=0
s=0
x:T=base.I32_wrap_i64(s)
U= *_i32(a,uint32(l0)+16)
aR=int32(*_u8(a,uint32(l0)+8))
if aR&4!=0{goto y
}
u=U+T<<5
aS= *_i32(a,uint32(u)+24)
bd= *_i64(a,uint32(u)+16)
b=aS
i=u
g=bd
z:aT=int32(*_u8(a,uint32(i)+8))
if aT==0{L=d
goto f
}
if l3!=0{goto A
}
if b==0{goto B
}
aI= *_i64(a,uint32(b)+8)
if aI==0{goto C
}
O=aI
D:av=1
A= *_i32(a,uint32(l1)+16)
a4= *_i32(a,uint32(l1)+12)
aw= *_i32(a,uint32(A+(a4|base.I32_wrap_i64(O))<<2))
if aw== -1{c=av
goto a
}
B=aw+A
ax= *_i32(a,uint32(B)+24)
if ax==b{e=B
f=d
goto b
}
p=B
q=ax
E:if q==0{goto d
}
bj= *_i64(a,uint32(p)+16)
if bj!=O{goto d
}
C= *_i32(a,uint32(q)+16)
a5= *_i32(a,uint32(b)+16)
if C!=a5{goto d
}
D=0
if C==D{H=D
goto g
}
E=q+20
F=b+20
ay=C
F:az=int32(*_u8(a,uint32(E)))
aA=int32(*_u8(a,uint32(F)))
if az==aA{goto G
}
H=az-aA
g:if H==0{e=p
f=d
goto b
}
d:aC= *_i32(a,uint32(p)+12)
if aC== -1{c=av
goto a
}
I=aC+A
aD= *_i32(a,uint32(I)+24)
if aD!=b{p=I
q=aD
goto E
}
e=I
f=d
b:a6=int32(*_u8(a,uint32(i)+8))
if a6==12{goto H
}
J=i
I:a8=int32(*_u8(a,uint32(e)+8))
if a8==12{goto J
}
K=e
K:aE=int32(*_u8(a,uint32(K)+8))
ba=int32(*_u8(a,uint32(J)+8))
if ba==0{goto L
}
if aE&255==0{goto M
}
aF=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,J,K)
a=m.M
bb=m.ExcPending
if bb!=0{goto e
}
if aF!=0{c=aF
goto a
}
L=f
f:aJ=s+1
bk=int64(*_u32(a,uint32(l0)+20))
if uint64(aJ)<uint64(bk){d=L
s=aJ
goto x
}
goto w
y:b=0
i=U+T<<4
g=s
goto z
A:V= *_i32(a,uint32(l1)+16)
aU=int32(*_u8(a,uint32(l1)+8))
if aU&4!=0{goto N
}
j=V+d<<5-32
aa=d
O:ab=j+32
ac=aa+1
aW=int32(*_u8(a,uint32(j+40)))
if aW==0{j=ab
aa=ac
goto O
}
be= *_i64(a,uint32(j+48))
aX= *_i32(a,uint32(j+56))
ad=ab
ae=ac-1
N=be
k=aX
P:if b|k==0{goto Q
}
if b==0{goto h
}
if k==0{goto h
}
l= *_i32(a,uint32(b)+16)
ag= *_i32(a,uint32(k)+16)
if l==ag{goto R
}
if uint32(ag)<uint32(l){goto S
}
ah= -1
T:c=ah
goto a
i:e=ad
f=ae+1
goto b
N:v=V+d<<4+8
W=d
U:X=W+1
aV=int32(*_u8(a,uint32(v)))
Y=v+16
if aV==0{v=Y
W=X
goto U
}
Z=X-1
ad=Y-24
ae=Z
N=base.I64_extend_i32_u(Z)
k=0
goto P
Q:if g==N{goto i
}
if uint64(N)<uint64(g){goto V
}
af= -1
W:c=af
goto a
V:af=1
goto W
R:aj=20
w=0
if l==w{n=w
goto j
}
x=b+aj
y=k+aj
ak=l
X:al=int32(*_u8(a,uint32(x)))
am=int32(*_u8(a,uint32(y)))
if al==am{goto Y
}
n=al-am
j:if n!=0{c=n
goto a
}
goto i
h:if b!=0{goto Z
}
ai= -1
aa:c=ai
goto a
S:ah=1
goto T
Z:ai=1
goto aa
Y:z=1
an=ak-z
if an!=0{x=x+z
y=y+z
ak=an
goto X
}
n=w
goto j
B:aY=int32(*_u8(a,uint32(l1)+8))
if aY&4!=0{goto ab
}
aq=1
ar= *_i32(a,uint32(l1)+16)
a1= *_i32(a,uint32(l1)+12)
as= *_i32(a,uint32(ar+(a1|base.I32_wrap_i64(g))<<2))
if as== -1{c=aq
goto a
}
at=as
ac:o=at+ar
bg= *_i64(a,uint32(o)+16)
if g==bg{goto ad
}
ae:au= *_i32(a,uint32(o)+12)
if au!= -1{at=au
goto ac
}
c=aq
goto a
ab:ao=1
bf=int64(*_u32(a,uint32(l1)+20))
if uint64(bf)<=uint64(g){c=ao
goto a
}
aZ= *_i32(a,uint32(l1)+16)
ap=aZ+base.I32_wrap_i64(g)<<4
a0=int32(*_u8(a,uint32(ap)+8))
if a0!=0{e=ap
f=d
goto b
}
c=ao
goto a
ad:a2= *_i32(a,uint32(o)+24)
if a2==0{e=o
f=d
goto b
}
goto ae
C:a3= *_i32(a,uint32(b)+16)
bh=Fn13773(m,b+20,a3)
a=m.M
*_i64(a,uint32(b)+8)=bh
bi= *_i64(a,uint32(b)+8)
O=bi
goto D
G:G=1
aB=ay-G
if aB!=0{E=E+G
F=F+G
ay=aB
goto F
}
H=D
goto g
H:a7= *_i32(a,uint32(i))
J=a7
goto I
J:a9= *_i32(a,uint32(e))
K=a9
goto K
L:if aE&255==0{L=f
goto f
}
c= -1
goto a
M:c=1
goto a
r:aG=1
goto s
t: *_i32(a,uint32(l0)+4)=aH& -97
goto u
}
func Fn13627(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var V,W,X,v,w,x,c,y,d,n,h,e,i,z,j,k int32
var Y,A,Z,B,aa,ab,C,o,D,E,F,ac,l,G,p,ad int32
var ae,af,ag,ah,ai,H,q,I,r,J,K,aj,ak,L,al,s int32
var b,am,an,ao,N,ap,aq,ar,as,at,au,O,P,t,av,aw int32
var ax,Q,f,g,ay,R,az,S,aA,aB,T,u,U,aC,aD int32
V=m.G0
W=m.G4
if V-W<65536{goto j
}
X=m.G0
m.G0=X-32
v= *_i32(a,uint32(l0)+68)
w=28
x=l3*w
c=v+x
y=l2*w
d=v+y
n=int32(*_u8(a,uint32(d)+24))
switch n-46{case 0,1,6,63:goto a
case 2,3,4,5,7,9,10,12,13,14,15,16,17,18,19,20,21,23,24,25,26,27,28,29,30,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78:l=l2
goto d
case 8:f=l2
g=3
goto c
case 11:goto k
case 22:goto l
case 31,79:goto m
default:}
switch n-146{case 0,16:goto a
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,17,18,19,20:l=l2
goto d
case 21:goto n
default:}
if n!=14{l=l2
goto d
}
a:aD=m.G0
m.G0=aD+32
return
j:base.Wasm_trap_unreachable()
for{}
c:ay= *_i32(a,uint32(l0)+88)
R=ay+1
*_i32(a,uint32(l0)+88)=R
az= *_i32(a,uint32(l0)+96)
S=Fn11463(m,az,R*12)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
*_i32(a,uint32(l0)+96)=S
aB= *_i32(a,uint32(l0)+88)
T=12
u=S+aB*T
U=4
*_i32(a,uint32(u-U))=l3
*_i32(a,uint32(u-8))=f
aC= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(u-T))=(aC+l1)<<(uint(U)%32)|g+48
goto a
o:f=l2+1
g=0
goto c
m:Q=1
f=l2+Q
g=Q
goto c
k:f=l2+1
g=2
goto c
n:af= *_i32(a,uint32(l0)+60)
if l4!=0{goto p
}
q:ai=int32(*_u8(a,uint32(c)+24))
if ai!=70{goto o
}
H=4
q=(l1+af)<<(uint(H)%32)+48
I=c+28
r=c-H
r:J=28
K=I-J
aj=int32(*_u8(a,uint32(r)))
if aj==70{I=K
r=r-J
goto r
}
ak= *_i32(a,uint32(l0)+68)
L=base.I32_div_s(K-ak,int32(28))
if l3!=L{goto s
}
t:s=c-28
b=c-24
u:am=int32(*_u8(a,uint32(b+20)))
if am!=167{goto f
}
an= *_i32(a,uint32(b+8))
if an!=q{goto f
}
ao= *_i32(a,uint32(l0)+68)
N=28
ap=base.I32_div_s(d-ao+N,N)
Fn13628(m,l0,l1,0,ap,l3)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
goto a
d:G=l+1
p=0
if l4==p{f=G
g=p
goto c
}
ad=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad!=0{f=G
g=p
goto c
}
goto a
l:if uint32(x)<=uint32(y+28){k=l2
goto g
}
h=d+52
e=0
i=l2+1
v:z=int32(*_u8(a,uint32(h)))
switch z-59{case 0,2,9,10,53,54,59,69:goto w
case 1,70,71,72:goto x
case 3,4,5,6,7,8,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,55,56,57,58,60,61,62,63,64,65,66,67,68:j=e
goto e
default:}
if z!=209{j=e
goto e
}
w:j=e+1
e:if uint32(h+4)<uint32(c){h=h+28
e=j
i=i+1
goto v
}
k=i
g:Y= *_i32(a,uint32(l0)+88)
A=Y+1
*_i32(a,uint32(l0)+88)=A
Z= *_i32(a,uint32(l0)+96)
B=Fn11463(m,Z,A*12)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
*_i32(a,uint32(l0)+96)=B
ab= *_i32(a,uint32(l0)+88)
C=12
o=B+ab*C
D=4
E=1
F=k+E
*_i32(a,uint32(o-D))=F
*_i32(a,uint32(o-8))=l2+E
ac= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(o-C))=(ac+l1)<<(uint(D)%32)+52
if l3==F{goto a
}
l=k
goto d
x:if e==0{k=i
goto g
}
j=e-1
goto e
b:return
p:ag=m.T0[l4].(func(*base.Module,int32,int32)int32)(m,l0,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if ag==0{goto a
}
goto q
s:Fn13628(m,l0,l1,0,L,l3)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
goto t
y:P= *_i32(a,uint32(l0)+68)
t=28
av=base.I32_div_s(d-P+t,t)
aw=base.I32_div_s(s-P,t)
Fn13628(m,l0,l1,0,av,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
goto a
f:ar=int32(*_u8(a,uint32(b+21)))
if ar&6!=0{goto z
}
A:at=int32(*_u8(a,uint32(b+22)))
if at&6!=0{goto B
}
h:O=28
s=s-O
b=b-O
goto u
i:goto y
z:as= *_i32(a,uint32(b))
if as==q{goto i
}
goto A
B:au= *_i32(a,uint32(b+4))
if au==q{goto i
}
goto h
goto h
}
func Fn14065(m*base.Module,l0 int32)int32{a:=m.M
var ak,al,F,G,H,am,e,an,k,I,t,ao,J,g,l,ap int32
var u,K,L,d,N,o,j,z,p,O,P,A,b,Q,v,R int32
var S,q,w,B,T,f,r,n,C,s,U,V,D,c,W,x int32
var X,Y,y,aq,Z,aa,ab,ac,E,ad,ae,af int32
var ag,ah,ai,h,aj,i int64
_,_=ak,aq
ak=base.B2i32(l0<0)
if l0<0{goto d
}
al= *(*int32)(unsafe.Add(a,_consts[81]))
if al<=l0{goto d
}
F= *(*int32)(unsafe.Add(a,_consts[82]))
if F==0{goto i
}
G=F+l0*20
H= *_i32(a,uint32(G))
if 0<=H{e=H
goto b
}
am=int32(*_u8(a,uint32(G)+8))
if am!=1{e=l0
goto b
}
*(*int32)(unsafe.Add(a,_consts[44]))=8
e: *(*int32)(unsafe.Add(a,_consts[44]))=8
return-1
j:l=Fn14064(m,8511363,67108864,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto k
}
if 0<=l{goto l
}
af= -1
m:return af
b:an=m.G0
k=an-32
m.G0=k
switch int32(2){case 0:g=3
goto a
case 1:goto n
case 2:goto o
case 3:goto p
default:case 6,7,8:goto q
}
*(*int32)(unsafe.Add(a,_consts[44]))=28
c:g= -1
a:m.G0=k+32
if 0<=g{goto j
}
goto e
d:if l0<0{goto e
}
e=l0
goto b
i:e=l0
goto b
q: *(*int32)(unsafe.Add(a,_consts[44]))=58
goto c
p: *_i32(a,uint32(k)+8)=4
ao= *_i32(a,0)
J=Fn37747(m,e,ao&4095)
a=m.M
if J==0{goto r
}
*(*int32)(unsafe.Add(a,_consts[44]))=J
goto c
o:I=Fn37746(m,e,k+8)
a=m.M
if I!=0{goto s
}
ag= *_i64(a,uint32(k)+16)
ah=ag&64
t=int32(*_u16(a,uint32(k)+10))
if ag&16386!=0{goto t
}
if ah!=0{goto u
}
g=t|134217728
goto a
n:g=0
goto a
s: *(*int32)(unsafe.Add(a,_consts[44]))=I
goto c
t:if ah==0{g=t|67108864
goto a
}
g=t|335544320
goto a
u:g=t|268435456
goto a
r:g=0
goto a
k:return 0
l:u= *(*int32)(unsafe.Add(a,_consts[81]))
if e<u{goto v
}
if u!=0{goto w
}
L=64
x:d=L
y:if d<=e{d=d<<1
goto y
}
N= *(*int32)(unsafe.Add(a,_consts[82]))
o=Fn38025(m,N,d*20)
a=m.M
j= *(*int32)(unsafe.Add(a,_consts[81]))
if o==0{goto z
}
if d<=j{goto f
}
z=(d-j)&3
if z!=0{goto A
}
A=j
B:if 4294967292<uint32(j-d){goto f
}
b=o+A*20
Q=d-A
C:v= -1
*_i32(a,uint32(b))=v
R=4
h=0
*_i64(a,uint32(b+R))=h
*_i64(a,uint32(b+12))=h
*_i64(a,uint32(b+24))=h
*_i32(a,uint32(b+20))=v
*_i64(a,uint32(b+32))=h
*_i64(a,uint32(b+44))=h
*_i32(a,uint32(b+40))=v
*_i64(a,uint32(b+52))=h
*_i64(a,uint32(b- -64))=h
*_i32(a,uint32(b+60))=v
*_i64(a,uint32(b+72))=h
S=Q-R
if S!=0{b=b+80
Q=S
goto C
}
f: *(*int32)(unsafe.Add(a,_consts[81]))=d
*(*int32)(unsafe.Add(a,_consts[82]))=o
q=d
w=o
B=0
g:if q<=l{goto D
}
y=w
E:if B|base.B2i32(y==0)!=1{goto F
}
G:aq=Fn37744(m,l)
a=m.M
*(*int32)(unsafe.Add(a,_consts[44]))=48
ae= -1
H:af=ae
goto m
v:K= *(*int32)(unsafe.Add(a,_consts[82]))
q=u
w=K
B=base.B2i32(K==0)
goto g
w:L=u
goto x
z:q=j
w=N
B=1
goto g
A:p=o+j*20
O=z
I: *_i32(a,uint32(p))= -1
ai=0
*_i64(a,uint32(p+4))=ai
*_i64(a,uint32(p+12))=ai
P=O-1
if P!=0{p=p+20
O=P
goto I
}
A=j+z
goto B
F:Z=y+e*20
aa=1
ab= *_i32(a,uint32(Z)+4)
if uint32(ab)<=uint32(aa){goto J
}
ac=ab
K: *_i32(a,uint32(Z)+4)=ac+1
E=y+l*20
ad=0
*_u8(a,uint32(E)+8)=uint8(ad)
*_i32(a,uint32(E))=e
*_i32(a,uint32(E)+4)=ad
ae=l
goto H
D:if q!=0{goto L
}
T=64
M:f=T
N:if f<=l{f=f<<1
goto N
}
r=Fn38025(m,w,f*20)
a=m.M
if r==0{goto G
}
n= *(*int32)(unsafe.Add(a,_consts[81]))
if f<=n{goto h
}
C=(f-n)&3
if C!=0{goto O
}
D=n
P:if 4294967292<uint32(n-f){goto h
}
c=r+D*20
W=f-D
Q:x= -1
*_i32(a,uint32(c))=x
X=4
i=0
*_i64(a,uint32(c+X))=i
*_i64(a,uint32(c+12))=i
*_i64(a,uint32(c+24))=i
*_i32(a,uint32(c+20))=x
*_i64(a,uint32(c+32))=i
*_i64(a,uint32(c+44))=i
*_i32(a,uint32(c+40))=x
*_i64(a,uint32(c+52))=i
*_i64(a,uint32(c- -64))=i
*_i32(a,uint32(c+60))=x
*_i64(a,uint32(c+72))=i
Y=W-X
if Y!=0{c=c+80
W=Y
goto Q
}
h: *(*int32)(unsafe.Add(a,_consts[81]))=f
*(*int32)(unsafe.Add(a,_consts[82]))=r
y=r
goto E
L:T=q
goto M
O:s=r+n*20
U=C
R: *_i32(a,uint32(s))= -1
aj=0
*_i64(a,uint32(s+4))=aj
*_i64(a,uint32(s+12))=aj
V=U-1
if V!=0{s=s+20
U=V
goto R
}
D=n+C
goto P
J:ac=aa
goto K
}
func Fn14414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aG,b,aH,aI,n,g,r,d,Z,aa,ab,ac,aJ,C,t,o int32
var aK,D,ad,E,aL,aM,h,aN,aO,aP,aQ,aR,aS,aT,aU,i int32
var u,F,G,ae,aV,aW,aX,af,ag,ah,aY,ai,aZ,e,a0,aj int32
var ak,H,al,a1,a2,am,a3,a4,I,s,J,v,K,an,ao,L int32
var ap,w,N,O,aq,P,ar,x,Q,R,as,S,at,y,a5,f int32
var au,a6,j,p,z,T,A,q,a7,U,av,V,a8,a9,k,ba int32
var bb,bc,bd,be,bf,bg,bh,l,B,W,X,aw,bi,bj,bk,ax int32
var ay,az,bl,aA,bm,c,bn,aB int32
var aC,Y,bo,bp,bq,br,bs,aD,aE,bt,aF int64
aG=m.G0
b=aG-32
m.G0=b
aH= *_i32(a,uint32(l0)+132)
if aH!=0{goto d
}
aI= *_i32(a,uint32(l0)+172)
if aI<0{goto d
}
n=l0+144
g=l0+136
r=l0+140
d=l0+148
Z=l0+112
aa=b+20
i:aC=0
*_i64(a,uint32(b)+16)=aC
Y= *_i64(a,uint32(Z))
*_i64(a,uint32(aa))=Y
ab= *_i32(a,uint32(Z)+8)
*_i32(a,uint32(aa)+8)=ab
*_i64(a,uint32(b)+8)=aC
ac= *_i32(a,uint32(d))
aJ= *_i32(a,uint32(r))
if ac==aJ{goto j
}
e=ac
k: *_i32(a,uint32(l0)+148)=e+40
bo= *_i64(a,uint32(b)+8)
*_i64(a,uint32(e)+4)=bo
bp= *_i64(a,uint32(b)+16)
*_i64(a,uint32(e)+12)=bp
bq= *_i64(a,uint32(b)+24)
*_i64(a,uint32(e)+20)=bq
*_i32(a,uint32(e)+36)=ab
*_i64(a,uint32(e)+28)=base.I64_extend_i32_u(base.I32_wrap_i64(Y))|Y&-4294967296
*_i32(a,uint32(e))=9
a0= *_i32(a,uint32(l0)+168)
aj=a0-4
*_i32(a,uint32(l0)+168)=aj
ak= *_i32(a,uint32(aj))
*_i32(a,uint32(l0)+172)=ak
if 0<=ak{goto i
}
d:H= *_i32(a,uint32(l0)+188)
al=H-24
a1= *_i32(a,uint32(al))
if a1==0{goto e
}
a2= *_i32(a,uint32(H-20))
if a2==0{goto e
}
am=H-12
br= *_i64(a,uint32(am))
a3= *_i32(a,uint32(am)+8)
*_i32(a,uint32(l0)+40)=a3
*_i64(a,uint32(l0)+32)=br
*_i32(a,uint32(l0)+28)=8415992
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9577262
bs= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+16)=bs
a4= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+24)=a4
f:aB=0
l:m.G0=b+32
return aB
m: *_i32(a,uint32(l0))=1
goto f
j:C= *_i32(a,uint32(r))
t= *_i32(a,uint32(d))
o= *_i32(a,uint32(g))
aK= *_i32(a,uint32(n))
if o!=aK{i=C
u=o
F=t
goto g
}
if C!=t{i=C
u=o
F=t
goto g
}
D=1
ad=(t-o)<<(uint(D)%32)
if uint32(ad)<=uint32(D){goto n
}
E=ad
o:if o!=0{goto p
}
aM=Fn38022(m,E)
a=m.M
h=aM
q:if h==0{goto r
}
aN= *_i32(a,uint32(n))
aO= *_i32(a,uint32(g))
*_i32(a,uint32(n))=h+(aN-aO)
aP= *_i32(a,uint32(d))
aQ= *_i32(a,uint32(g))
*_i32(a,uint32(d))=h+(aP-aQ)
aR= *_i32(a,uint32(r))
aS= *_i32(a,uint32(g))
*_i32(a,uint32(r))=h+(aR-aS)<<1
*_i32(a,uint32(g))=h
aT= *_i32(a,uint32(r))
aU= *_i32(a,uint32(d))
i=aT
u=h
F=aU
g:if i==F{goto s
}
t:ai=1
u:if ai==0{goto m
}
aZ= *_i32(a,uint32(d))
e=aZ
goto k
n:E=D
goto o
p:aL=Fn38025(m,o,E)
a=m.M
h=aL
goto q
r:ai=0
goto u
s:G= *_i32(a,uint32(n))
if i==G{goto v
}
ae=i-G
if ae!=0{goto w
}
x:aV= *_i32(a,uint32(g))
aW= *_i32(a,uint32(n))
aX= *_i32(a,uint32(d))
af=aW
ag=aV
ah=aX
y: *_i32(a,uint32(d))=ah-af+ag
aY= *_i32(a,uint32(g))
*_i32(a,uint32(n))=aY
goto t
v:af=i
ag=u
ah=i
goto y
w:base.MemoryCopy(m,u,G,ae)
goto x
e:I=0
*_i32(a,uint32(al))=I
*_i32(a,uint32(l0)+176)=I
s=1
aD= *_i64(a,uint32(l0)+112)
J= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=J+s
v= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=v+s
K= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=K-s
an= *_i32(a,uint32(l0)+76)
ao=int32(*_i8(a,uint32(an)))
if I<=ao{w=s
goto a
}
L=ao&255
if L&224==192{w=2
goto a
}
if L&240==224{w=3
goto a
}
if L&248==240{goto z
}
ap=0
A:w=ap
a:N=2
*_i32(a,uint32(l0)+120)=v+N
*_i32(a,uint32(l0)+112)=J+N
O=an+w
*_i32(a,uint32(l0)+76)=O
*_i32(a,uint32(l0)+84)=K-N
aq=int32(*_i8(a,uint32(O)))
if 0<=aq{x=s
goto b
}
P=aq&255
if P&224==192{x=2
goto b
}
if P&240==224{x=3
goto b
}
if P&248==240{goto B
}
ar=0
C:x=ar
b:Q=3
*_i32(a,uint32(l0)+120)=v+Q
*_i32(a,uint32(l0)+112)=J+Q
R=O+x
*_i32(a,uint32(l0)+76)=R
*_i32(a,uint32(l0)+84)=K-Q
as=int32(*_i8(a,uint32(R)))
if 0<=as{y=1
goto c
}
S=as&255
if S&224==192{y=2
goto c
}
if S&240==224{y=3
goto c
}
if S&248==240{goto D
}
at=0
E:y=at
c: *_i32(a,uint32(l0)+76)=y+R
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+16)=0
aE= *_i64(a,uint32(l0)+112)
a5= *_i32(a,uint32(l0)+120)
f=l0+148
au= *_i32(a,uint32(l0)+148)
a6= *_i32(a,uint32(l0)+140)
if au==a6{goto F
}
c=au
G: *_i32(a,uint32(f))=c+40
*_i32(a,uint32(c))=l1
*_i32(a,uint32(c)+36)=a5
*_i32(a,uint32(c)+24)=v
bt= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+4)=bt
bn= *_i32(a,uint32(b)+16)
*_i32(a,uint32(c)+12)=bn
aF= -4294967296
*_i64(a,uint32(c)+28)=base.I64_extend_i32_u(base.I32_wrap_i64(aE))|aE&aF
*_i64(a,uint32(c)+16)=base.I64_extend_i32_u(base.I32_wrap_i64(aD))|aD&aF
aB=1
goto l
z:ap=4
goto A
B:ar=4
goto C
D:at=4
goto E
H: *_i32(a,uint32(l0))=1
goto f
F:j=l0+136
p=l0+144
z=l0+140
T= *_i32(a,uint32(z))
A= *_i32(a,uint32(f))
q= *_i32(a,uint32(j))
a7= *_i32(a,uint32(p))
if q!=a7{l=T
B=q
W=A
goto h
}
if T!=A{l=T
B=q
W=A
goto h
}
U=1
av=(A-q)<<(uint(U)%32)
if uint32(av)<=uint32(U){goto I
}
V=av
J:if q!=0{goto K
}
a9=Fn38022(m,V)
a=m.M
k=a9
L:if k==0{goto M
}
ba= *_i32(a,uint32(p))
bb= *_i32(a,uint32(j))
*_i32(a,uint32(p))=k+(ba-bb)
bc= *_i32(a,uint32(f))
bd= *_i32(a,uint32(j))
*_i32(a,uint32(f))=k+(bc-bd)
be= *_i32(a,uint32(z))
bf= *_i32(a,uint32(j))
*_i32(a,uint32(z))=k+(be-bf)<<1
*_i32(a,uint32(j))=k
bg= *_i32(a,uint32(z))
bh= *_i32(a,uint32(f))
l=bg
B=k
W=bh
h:if l==W{goto N
}
O:aA=1
P:if aA==0{goto H
}
bm= *_i32(a,uint32(f))
c=bm
goto G
I:V=U
goto J
K:a8=Fn38025(m,q,V)
a=m.M
k=a8
goto L
M:aA=0
goto P
N:X= *_i32(a,uint32(p))
if l==X{goto Q
}
aw=l-X
if aw!=0{goto R
}
S:bi= *_i32(a,uint32(j))
bj= *_i32(a,uint32(p))
bk= *_i32(a,uint32(f))
ax=bj
ay=bi
az=bk
T: *_i32(a,uint32(f))=az-ax+ay
bl= *_i32(a,uint32(j))
*_i32(a,uint32(p))=bl
goto O
Q:ax=l
ay=B
az=l
goto T
R:base.MemoryCopy(m,B,X,aw)
goto S
}
func Fn15395(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var D,af,ag,ah,E,ai,F,b,aj,c,ak,al,am,an,ao,ap int32
var aq,o,p,ar,as,at,q,G,r,h,H,s,I,J,au,av int32
var aw,ax,K,ay,L,az,d,N,O,P,j,Q,k,aA,R,S int32
var t,T,aB,u,aC,aD,e,aE,aF,aG,aH,aI,aJ,aK,v,w int32
var aL,aM,aN,aO,U,aP,V,aQ,f,W,X,Y,l,Z,n,aR int32
var aa,ab,x,ac,aS,y,aT,aU,g,aV,aW,aX,aY,aZ,a0,a1 int32
var z,A,a2,i,a3,a4,a5,a6,B,C,a7,a8,a9,ad,ae int32
D= *_i32(a,uint32(l1)+4)
if D==2{goto u
}
if l5==0{goto c
}
if D!=3{goto c
}
if l3==0{goto d
}
av= *_i32(a,uint32(l3)+4)
if av!=3{goto d
}
aw= *_i32(a,uint32(l3)+8)
ax= *_i32(a,uint32(l1)+8)
if aw!=ax{goto d
}
K= *_i32(a,uint32(l1)+40)
if K!=0{goto v
}
w:e= *_i32(a,uint32(l1)+20)
if e!=0{goto x
}
y:v= *_i32(a,uint32(l1)+28)
w= *_i32(a,uint32(l1)+24)
if w!=0{goto z
}
A:if v!=0{goto B
}
C: *_i64(a,uint32(l1)+24)=0
Fn15359(m,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
return l3
k:return ae
b:ae=l1
goto k
u:if l3==0{goto D
}
af= *_i32(a,uint32(l3)+4)
if af!=2{return 0
}
D:if l4==0{goto E
}
ag= *_i32(a,uint32(l4)+4)
if ag!=2{return 0
}
E:ah= *_i32(a,uint32(l1)+8)
E= *_i32(a,uint32(l1)+36)
if E!=0{goto F
}
F=0
G:b=Fn15396(m,l2,ah,F,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c= *_i32(a,uint32(l1)+20)
if c!=0{goto H
}
I:o= *_i32(a,uint32(l1)+28)
p= *_i32(a,uint32(l1)+24)
if p!=0{goto J
}
K:if o!=0{goto L
}
M: *_i64(a,uint32(l1)+24)=0
ar= *_i32(a,uint32(l1)+32)
if l0!=ar{goto N
}
O: *_i32(a,uint32(l1)+28)=l3
*_i32(a,uint32(l1)+20)=l2
*_i32(a,uint32(l1)+24)=l4
if l3==0{goto P
}
*_i32(a,uint32(l3)+24)=l1
l:if l4!=0{goto Q
}
R:if b==0{goto b
}
if l1==b{goto b
}
q= *_i32(a,uint32(b)+20)
if q==0{goto b
}
G= *_i32(a,uint32(q)+44)
if b==G{goto S
}
h=G
T:if h==0{goto b
}
H= *_i32(a,uint32(h)+24)
if H!=b{h=H
goto T
}
s= *_i32(a,uint32(b)+24)
*_i32(a,uint32(h)+24)=s
if s==0{goto m
}
I=h
J=s
U: *_i32(a,uint32(J)+28)=I
m:Fn15363(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
F:ai= *_i32(a,uint32(E)+8)
F=ai
goto G
a:return 0
H:ak= *_i32(a,uint32(l1)+4)
if ak==2{goto V
}
an= *_i32(a,uint32(c)+12)
if l1==an{goto W
}
X:ap= *_i32(a,uint32(c)+16)
if ap!=l1{goto e
}
aq= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c)+16)=aq
e: *_i32(a,uint32(l1)+20)=0
goto I
V:al= *_i32(a,uint32(c)+44)
if al!=l1{goto e
}
am= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+44)=am
goto e
W:ao= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+12)=ao
goto X
J: *_i32(a,uint32(p)+28)=o
goto K
L: *_i32(a,uint32(o)+24)=p
goto M
N:as=Fn15390(m,l1,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as<0{ae=0
goto k
}
goto O
P:if l2==0{goto l
}
*_i32(a,uint32(l2)+44)=l1
goto l
Q: *_i32(a,uint32(l4)+28)=l1
goto R
S:r= *_i32(a,uint32(b)+24)
*_i32(a,uint32(q)+44)=r
if r!=0{I=0
J=r
goto U
}
goto m
c:i= *_i32(a,uint32(l1)+20)
if i==0{goto n
}
a3= *_i32(a,uint32(i)+12)
if l1==a3{goto Y
}
Z:a5= *_i32(a,uint32(i)+16)
if a5!=l1{goto n
}
a6= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(i)+16)=a6
n:B= *_i32(a,uint32(l1)+28)
C= *_i32(a,uint32(l1)+24)
if C!=0{goto aa
}
ab:if B!=0{goto ac
}
ad:a7= *_i32(a,uint32(l1)+32)
if a7==l0{goto o
}
a8=Fn15390(m,l1,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if 0<=a8{goto o
}
ad=0
*_i32(a,uint32(l1)+28)=ad
*_i64(a,uint32(l1)+20)=0
return ad
d:if l4==0{goto c
}
aM= *_i32(a,uint32(l4)+4)
if aM!=3{goto c
}
aN= *_i32(a,uint32(l4)+8)
aO= *_i32(a,uint32(l1)+8)
if aN!=aO{goto c
}
U= *_i32(a,uint32(l1)+40)
if U!=0{goto ae
}
af:g= *_i32(a,uint32(l1)+20)
if g!=0{goto ag
}
ah:z= *_i32(a,uint32(l1)+28)
A= *_i32(a,uint32(l1)+24)
if A!=0{goto ai
}
aj:if z!=0{goto ak
}
al: *_i64(a,uint32(l1)+24)=0
Fn15359(m,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
return l4
v:ay= *_i32(a,uint32(l3)+40)
L=Fn15591(m,ay,K,-1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if L==0{goto am
}
d= *_i32(a,uint32(l3)+40)
if d==0{goto f
}
if d==l3+44{goto f
}
N= *_i32(a,uint32(l3)+32)
if N==0{u=d
goto p
}
O= *_i32(a,uint32(N)+80)
if O==0{u=d
goto p
}
P= -1
if d==0{t=P
goto q
}
j=O
an:if j==0{t=P
goto q
}
Q= *_i32(a,uint32(j)+16)
if Q!=0{goto ao
}
ap:S= *_i32(a,uint32(j)+20)
if S!=0{j=S
goto an
}
t=0
q:T=t
aq:if T!=0{goto f
}
aB= *_i32(a,uint32(l3)+40)
u=aB
p:aC= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[aC].(func(*base.Module,int32))(m,u)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f: *_i32(a,uint32(l3)+44)=0
*_i32(a,uint32(l3)+40)=L
goto w
am:return 0
ao:k=Q
ar:if uint32(d)<uint32(k+20){goto as
}
aA= *_i32(a,uint32(k)+4)
if!(uint32(aA)<uint32(d)){T=1
goto aq
}
as:R= *_i32(a,uint32(k))
if R!=0{k=R
goto ar
}
goto ap
x:aE= *_i32(a,uint32(l1)+4)
if aE==2{goto at
}
aH= *_i32(a,uint32(e)+12)
if l1==aH{goto au
}
av:aJ= *_i32(a,uint32(e)+16)
if aJ!=l1{goto g
}
aK= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(e)+16)=aK
g: *_i32(a,uint32(l1)+20)=0
goto y
at:aF= *_i32(a,uint32(e)+44)
if aF!=l1{goto g
}
aG= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(e)+44)=aG
goto g
au:aI= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(e)+12)=aI
goto av
z: *_i32(a,uint32(w)+28)=v
goto A
B: *_i32(a,uint32(v)+24)=w
goto C
ae:aP= *_i32(a,uint32(l4)+40)
V=Fn15591(m,U,aP,-1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if V==0{goto aw
}
f= *_i32(a,uint32(l4)+40)
if f==0{goto h
}
if f==l4+44{goto h
}
W= *_i32(a,uint32(l4)+32)
if W==0{y=f
goto r
}
X= *_i32(a,uint32(W)+80)
if X==0{y=f
goto r
}
Y= -1
if f==0{x=Y
goto s
}
l=X
ax:if l==0{x=Y
goto s
}
Z= *_i32(a,uint32(l)+16)
if Z!=0{goto ay
}
az:ab= *_i32(a,uint32(l)+20)
if ab!=0{l=ab
goto ax
}
x=0
s:ac=x
aA:if ac!=0{goto h
}
aS= *_i32(a,uint32(l4)+40)
y=aS
r:aT= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[aT].(func(*base.Module,int32))(m,y)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
h: *_i32(a,uint32(l4)+44)=0
*_i32(a,uint32(l4)+40)=V
goto af
aw:return 0
ay:n=Z
aB:if uint32(f)<uint32(n+20){goto aC
}
aR= *_i32(a,uint32(n)+4)
if!(uint32(aR)<uint32(f)){ac=1
goto aA
}
aC:aa= *_i32(a,uint32(n))
if aa!=0{n=aa
goto aB
}
goto az
ag:aV= *_i32(a,uint32(l1)+4)
if aV==2{goto aD
}
aY= *_i32(a,uint32(g)+12)
if l1==aY{goto aE
}
aF:a0= *_i32(a,uint32(g)+16)
if a0!=l1{goto i
}
a1= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(g)+16)=a1
i: *_i32(a,uint32(l1)+20)=0
goto ah
aD:aW= *_i32(a,uint32(g)+44)
if aW!=l1{goto i
}
aX= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(g)+44)=aX
goto i
aE:aZ= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(g)+12)=aZ
goto aF
ai: *_i32(a,uint32(A)+28)=z
goto aj
ak: *_i32(a,uint32(z)+24)=A
goto al
Y:a4= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(i)+12)=a4
goto Z
aa: *_i32(a,uint32(C)+28)=B
goto ab
ac: *_i32(a,uint32(B)+24)=C
goto ad
o: *_i32(a,uint32(l1)+28)=l3
*_i32(a,uint32(l1)+20)=l2
*_i32(a,uint32(l1)+24)=l4
if l3==0{goto aG
}
*_i32(a,uint32(l3)+24)=l1
if l4==0{goto j
}
t: *_i32(a,uint32(l4)+28)=l1
goto b
j:if l2==0{goto b
}
*_i32(a,uint32(l2)+16)=l1
goto b
aG:if l2!=0{goto aH
}
if l4!=0{goto t
}
goto b
aH: *_i32(a,uint32(l2)+12)=l1
if l4!=0{goto t
}
goto j
goto j
}
func Fn15630(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var bl,bm,bn,g,b,au,n,av,D,E,aw,bo,ax,o,F,ay int32
var G,H,az,bp,aA,p,e,bq,aB,I,J,aC,br,aD,q,aE int32
var K,L,aF,bs,aG,r,h,bt,bu,s,bv,k,bw,bx,aH,aI int32
var aJ,by,aK,bz,bA,bB,bC,bD,N,aL,O,P,aM,bE,aN,t int32
var bF,bG,Q,aO,R,S,aP,bH,aQ,u,bI,bJ,T,aR,U,V int32
var aS,bK,aT,v,bL,bM,W,aU,X,Y,aV,bN,aW,w,bO,bP int32
var Z,aX,aa,ab,aY,bQ,aZ,x,bR,bS,ac,a0,ad,ae,a1,bT int32
var a2,y,a3,bU,bV,af,a4,ag,ah,a5,bW,a6,z,bX,bY,ai int32
var a7,aj,ak,a8,bZ,a9,A,b0,b1,al,ba,am,an,bb,b2,bc int32
var B,bd,C,f,b3,i,b4,ao,ap,aq,ar,be,b5,bf,l,b6 int32
var b7,b8,b9,ca,cb,cc,cd,bg,c,d,j,as,bh,bi,at,bj int32
var ce,cf,cg,ch,ci,bk int32
bl=m.G0
bm=m.G4
if bl-bm<65536{goto v
}
bn=m.G0
g=bn-32
m.G0=g
if l0!=0{goto w
}
x:m.G0=g+32
return
v:base.Wasm_trap_unreachable()
for{}
w:b=l0
y:au= *_i32(a,uint32(b)+36)
if au==0{goto c
}
n= *_i32(a,uint32(au)+8)
if n==0{goto c
}
av=8836670
if n==av{goto z
}
if n==0{goto A
}
D=n
E=av
B:aw=int32(*_u8(a,uint32(D)))
bo=int32(*_u8(a,uint32(E)))
if aw!=bo{goto C
}
ax=1
if aw!=0{D=D+ax
E=E+ax
goto B
}
o=1
f:if o==0{goto c
}
F= *_i32(a,uint32(b)+8)
ay=8687675
if F==ay{goto D
}
if F==0{goto E
}
G=F
H=ay
F:az=int32(*_u8(a,uint32(G)))
bp=int32(*_u8(a,uint32(H)))
if az!=bp{goto G
}
aA=1
if az!=0{G=G+aA
H=H+aA
goto F
}
p=1
g:if p!=0{goto H
}
N= *_i32(a,uint32(b)+8)
aL=9114399
if N==aL{goto I
}
if N==0{goto J
}
O=N
P=aL
K:aM=int32(*_u8(a,uint32(O)))
bE=int32(*_u8(a,uint32(P)))
if aM!=bE{goto L
}
aN=1
if aM!=0{O=O+aN
P=P+aN
goto K
}
t=1
h:if t!=0{goto M
}
Q= *_i32(a,uint32(b)+8)
aO=8778298
if Q==aO{goto N
}
if Q==0{goto O
}
R=Q
S=aO
P:aP=int32(*_u8(a,uint32(R)))
bH=int32(*_u8(a,uint32(S)))
if aP!=bH{goto Q
}
aQ=1
if aP!=0{R=R+aQ
S=S+aQ
goto P
}
u=1
i:if u!=0{goto R
}
T= *_i32(a,uint32(b)+8)
aR=8778305
if T==aR{goto S
}
if T==0{goto T
}
U=T
V=aR
U:aS=int32(*_u8(a,uint32(U)))
bK=int32(*_u8(a,uint32(V)))
if aS!=bK{goto V
}
aT=1
if aS!=0{U=U+aT
V=V+aT
goto U
}
v=1
j:if v!=0{goto W
}
W= *_i32(a,uint32(b)+8)
aU=9114415
if W==aU{goto X
}
if W==0{goto Y
}
X=W
Y=aU
Z:aV=int32(*_u8(a,uint32(X)))
bN=int32(*_u8(a,uint32(Y)))
if aV!=bN{goto aa
}
aW=1
if aV!=0{X=X+aW
Y=Y+aW
goto Z
}
w=1
k:if w!=0{goto ab
}
Z= *_i32(a,uint32(b)+8)
aX=8778319
if Z==aX{goto ac
}
if Z==0{goto ad
}
aa=Z
ab=aX
ae:aY=int32(*_u8(a,uint32(aa)))
bQ=int32(*_u8(a,uint32(ab)))
if aY!=bQ{goto af
}
aZ=1
if aY!=0{aa=aa+aZ
ab=ab+aZ
goto ae
}
x=1
l:if x!=0{goto ag
}
ac= *_i32(a,uint32(b)+8)
a0=8814545
if ac==a0{goto ah
}
if ac==0{goto ai
}
ad=ac
ae=a0
aj:a1=int32(*_u8(a,uint32(ad)))
bT=int32(*_u8(a,uint32(ae)))
if a1!=bT{goto ak
}
a2=1
if a1!=0{ad=ad+a2
ae=ae+a2
goto aj
}
y=1
m:if y!=0{goto al
}
af= *_i32(a,uint32(b)+8)
a4=9270250
if af==a4{goto am
}
if af==0{goto an
}
ag=af
ah=a4
ao:a5=int32(*_u8(a,uint32(ag)))
bW=int32(*_u8(a,uint32(ah)))
if a5!=bW{goto ap
}
a6=1
if a5!=0{ag=ag+a6
ah=ah+a6
goto ao
}
z=1
n:if z!=0{goto aq
}
ai= *_i32(a,uint32(b)+8)
a7=9270261
if ai==a7{goto ar
}
if ai==0{goto as
}
aj=ai
ak=a7
at:a8=int32(*_u8(a,uint32(aj)))
bZ=int32(*_u8(a,uint32(ak)))
if a8!=bZ{goto au
}
a9=1
if a8!=0{aj=aj+a9
ak=ak+a9
goto at
}
A=1
o:if A!=0{goto av
}
al= *_i32(a,uint32(b)+8)
ba=8836811
if al==ba{goto aw
}
if al==0{goto ax
}
am=al
an=ba
ay:bb=int32(*_u8(a,uint32(am)))
b2=int32(*_u8(a,uint32(an)))
if bb!=b2{goto az
}
bc=1
if bb!=0{am=am+bc
an=an+bc
goto ay
}
B=1
p:if B==0{goto c
}
bd= *_i32(a,uint32(l2)+8)
C=0
f=Fn15631(m,b,3,8836811,C,8836803,l1,l3)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if f==0{c=f
d=C
goto b
}
if bd==0{c=f
d=C
goto b
}
i=bd
aA:b4= *_i32(a,uint32(i)+12)
if b4!=3{goto d
}
ao= *_i32(a,uint32(i)+24)
ap= *_i32(a,uint32(f)+24)
if ao==ap{goto aB
}
if ao==0{goto aC
}
if ap==0{goto aD
}
aq=ao
ar=ap
aE:be=int32(*_u8(a,uint32(aq)))
b5=int32(*_u8(a,uint32(ar)))
if be!=b5{goto aF
}
bf=1
if be!=0{aq=aq+bf
ar=ar+bf
goto aE
}
l=1
e:if l==0{goto d
}
b6= *_i32(a,uint32(i)+28)
b7= *_i32(a,uint32(f)+28)
if b6!=b7{goto d
}
b8= *_i32(a,uint32(i)+40)
b9= *_i32(a,uint32(f)+40)
if b8!=b9{goto d
}
ca= *(*int32)(unsafe.Add(a,_consts[84]))
if ca!=0{goto aG
}
aH:Fn15617(m,f,i)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
c:bk= *_i32(a,uint32(b)+24)
if bk!=0{b=bk
goto y
}
goto x
z:o=1
goto f
A:o=0
goto f
C:o=0
goto f
t:if j==0{goto u
}
*_i32(a,uint32(j)+4)=l2
bi= *_i32(a,uint32(l2)+8)
if bi==0{goto aI
}
at=bi
aJ:bj= *_i32(a,uint32(at))
if bj!=0{at=bj
goto aJ
}
*_i32(a,uint32(at))=j
aK:ce= *_i32(a,uint32(j)+12)
if ce!=4{goto u
}
cf= *_i32(a,uint32(b)+12)
Fn15630(m,cf,bh,l2,j)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
u:if as==0{goto c
}
ch= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[ch].(func(*base.Module,int32))(m,as)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
goto c
D:p=1
goto g
E:p=0
goto g
G:p=0
goto g
H:e=Fn15438(m,b,8671197)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if e==0{goto aL
}
aB=8778298
if e==aB{goto aM
}
if e==0{goto aN
}
I=e
J=aB
aO:aC=int32(*_u8(a,uint32(I)))
br=int32(*_u8(a,uint32(J)))
if aC!=br{goto aP
}
aD=1
if aC!=0{I=I+aD
J=J+aD
goto aO
}
q=1
q:if q!=0{goto aQ
}
aE=9114399
if e==aE{goto aR
}
if e==0{goto aS
}
K=e
L=aE
aT:aF=int32(*_u8(a,uint32(K)))
bs=int32(*_u8(a,uint32(L)))
if aF!=bs{goto aU
}
aG=1
if aF!=0{K=K+aG
L=L+aG
goto aT
}
r=1
r:if r!=0{goto aV
}
*_i64(a,uint32(g)+20)=0
*_i32(a,uint32(g)+16)=e
h=0
bt=Fn15158(m,h,h,h,l2,b,20,1652,2,h,e,h,h,h,9827643,g+16)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if 0<=bt{k=l1
goto s
}
s=0
Fn15147(m,s,s,s,20,s)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
k=l1
s:bw= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[bw].(func(*base.Module,int32))(m,e)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
aH=k
aI=k
aW:aJ=Fn15438(m,b,9021539)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
aK=Fn15440(m,b,8908005,8994066)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn15620(m,4,aJ,aK,0,aI,l3)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[bC].(func(*base.Module,int32))(m,aJ)
a=m.M
bD=m.ExcPending
if bD==0{j=bA
as=aK
bh=aH
goto t
}
a:return
aL:aH=l1
aI=0
goto aW
aM:q=1
goto q
aN:q=0
goto q
aP:q=0
goto q
aQ:k=2
goto s
aR:r=1
goto r
aS:r=0
goto r
aU:r=0
goto r
aV:k=1
goto s
b:j=c
as=d
bh=l1
goto t
I:t=1
goto h
J:t=0
goto h
L:t=0
goto h
M:bF=Fn15631(m,b,5,9114399,9090872,8814545,l1,l3)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
c=bF
d=0
goto b
N:u=1
goto i
O:u=0
goto i
Q:u=0
goto i
R:bI=Fn15631(m,b,6,8778298,9090799,8814545,l1,l3)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
c=bI
d=0
goto b
S:v=1
goto j
T:v=0
goto j
V:v=0
goto j
W:bL=Fn15631(m,b,7,8778305,8850885,8427389,l1,l3)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
c=bL
d=0
goto b
X:w=1
goto k
Y:w=0
goto k
aa:w=0
goto k
ab:bO=Fn15631(m,b,8,9114415,8850905,8836803,l1,l3)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
c=bO
d=0
goto b
ac:x=1
goto l
ad:x=0
goto l
af:x=0
goto l
ag:bR=Fn15631(m,b,9,8778319,8850885,8836803,l1,l3)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
c=bR
d=0
goto b
ah:y=1
goto m
ai:y=0
goto m
ak:y=0
goto m
al:a3=8814545
bU=Fn15631(m,b,10,a3,8939413,a3,l1,l3)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
c=bU
d=0
goto b
am:z=1
goto n
an:z=0
goto n
ap:z=0
goto n
aq:bX=Fn15631(m,b,11,9270250,8850870,8427389,l1,l3)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
c=bX
d=0
goto b
ar:A=1
goto o
as:A=0
goto o
au:A=0
goto o
av:b0=Fn15631(m,b,12,9270261,8850870,8836803,l1,l3)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
c=b0
d=0
goto b
aw:B=1
goto p
ax:B=0
goto p
az:B=0
goto p
aX:c=f
d=C
goto b
d:bg= *_i32(a,uint32(i))
if bg!=0{i=bg
goto aA
}
goto aX
aB:l=1
goto e
aC:l=0
goto e
aD:l=0
goto e
aF:l=0
goto e
aG:cb= *_i32(a,uint32(f)+24)
*_i32(a,uint32(g))=cb
Fn15618(m,9737259,g)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto aH
aI: *_i32(a,uint32(l2)+8)=j
goto aK
}
func Fn16422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,W,e,X,Y,A,Z,t,aa,ab,ac,ad,ae,af,ag,j int32
var ah,h,k,u,B,o,f,ai,d,aj,ak,C,D,p,E,F int32
var v,al,am,q,G,H,r,I,w,an,ao,J,K,L,N,x int32
var i,l,ap,O,y,s,aq,ar,z,g,P,Q,R,as,at,S int32
var T,b,U,au,av,V,aw,ax,ay,az,aA,aB,aC,n int32
c=0
W=m.G0
e=W-16
m.G0=e
*_i32(a,uint32(e)+12)=c
*_i32(a,uint32(e)+8)=c
*_i32(a,uint32(e)+4)=c
if l0==c{n=c
goto d
}
if l1==0{goto b
}
if l2==0{goto b
}
if l3==0{goto b
}
if l4==0{goto b
}
if l5==0{goto b
}
if l6==0{goto b
}
if l7!=0{goto f
}
b:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
Fn17929(m,9127954,1140,8541742)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
A=0
Fn16899(m,l0,47,110,A,A)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
n=c
d:m.G0=e+16
return n
f:t=1
aa= *_i32(a,uint32(l0)+2472)
if aa==t{goto g
}
j=0
*_i32(a,uint32(l2))=j
*_i32(a,uint32(l3))=j
*_i32(a,uint32(l4))=j
*_i32(a,uint32(l7))=j
ah=65535
*_u16(a,uint32(l5))=uint16(ah)
h= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l1)+8)
u=e+4
B=e+8
o=e+12
if o==j{b=c
goto a
}
if h==0{b=c
goto a
}
if k==0{b=c
goto a
}
if l2==0{b=c
goto a
}
if l3==0{b=c
goto a
}
if l4==0{b=c
goto a
}
if l5==0{b=c
goto a
}
if u==0{b=c
goto a
}
if l7==0{b=c
goto a
}
if l6==0{b=c
goto a
}
f=0
*_i32(a,uint32(u))=f
*_i32(a,uint32(B))=f
*_i32(a,uint32(l7))=f
*_i32(a,uint32(l4))=f
*_i32(a,uint32(l3))=f
*_i32(a,uint32(l2))=f
*_i32(a,uint32(l6))= -1
ai=65535
*_u16(a,uint32(l5))=uint16(ai)
*_i32(a,uint32(o))=f
if k<2{b=c
goto a
}
d=1
if uint32(k)<34{b=d
goto a
}
aj=int32(*_u8(a,uint32(h)+1))
ak=int32(*_u8(a,uint32(h)))
if aj|ak<<8!=771{b=d
goto a
}
C=34
*_i32(a,uint32(l2))=C
if k==C{b=d
goto a
}
D=k-35
p=int32(*_u8(a,uint32(h)+34))
if uint32(D)<uint32(p){b=d
goto a
}
E=D-p
if uint32(E)<2{b=d
goto a
}
F=E-2
v=p+h
al=int32(*_u8(a,uint32(v)+35))
am=int32(*_u8(a,uint32(v)+36))
q=al<<8|am
if uint32(F)<=uint32(q){b=d
goto a
}
G=F+(q^ -1)
H=v+35+q
r=int32(*_u8(a,uint32(H)+2))
if uint32(G)<uint32(r){b=d
goto a
}
*_i32(a,uint32(l3))=p+q+r+38
I=G-r
if uint32(I)<2{b=d
goto a
}
w=H+2+r
an=int32(*_u8(a,uint32(w)+1))
ao=int32(*_u8(a,uint32(w)+2))
J=an<<8|ao
*_i32(a,uint32(o))=J
if J==0{b=d
goto a
}
K=I-2
if K==0{b=d
goto a
}
L= -4-h
N=w+3
x=K
i=N
l=0
h:if uint32(x-1)<3{b=d
goto a
}
ap= *_i32(a,uint32(o))
if uint32(ap)<=uint32(i-N){b=d
goto a
}
if 1<l{b=d
goto a
}
O=4
y=x-O
s=i+O
aq=int32(*_u8(a,uint32(i)+3))
ar=int32(*_u8(a,uint32(i)+2))
z=8
g=aq|ar<<(uint(z)%32)
P=int32(*_u16(a,uint32(i)))
Q=(P<<(uint(z)%32)|int32(uint32(P)>>(uint(z)%32)))&65535
if Q!=0{goto i
}
*_i32(a,uint32(l7))=s+L
*_i32(a,uint32(B))=g
R=l+1
j:if uint32(g)<=uint32(y){S=R
goto e
}
b=d
a:U=b
k:if U!=1{goto l
}
ax= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+2476)=ax
ay= *_i32(a,uint32(l3))
*_i32(a,uint32(l0)+2480)=ay
az=int32(*_u16(a,uint32(l5)))
*_i32(a,uint32(l0)+2492)=az
aA= *_i32(a,uint32(l4))
*_i32(a,uint32(l0)+2484)=aA
aB= *_i32(a,uint32(l6))
*_i32(a,uint32(l0)+2496)=aB
*_i32(a,uint32(l0)+2472)=1
aC= *_i32(a,uint32(l7))
*_i32(a,uint32(l0)+2488)=aC
n=t
goto d
c:return 0
g:ab= *_i32(a,uint32(l0)+2476)
*_i32(a,uint32(l2))=ab
ac= *_i32(a,uint32(l0)+2480)
*_i32(a,uint32(l3))=ac
ad= *_i32(a,uint32(l0)+2484)
*_i32(a,uint32(l4))=ad
ae= *_i32(a,uint32(l0)+2492)
af= *_i32(a,uint32(l0)+2496)
*_i32(a,uint32(l6))=af
*_u16(a,uint32(l5))=uint16(ae)
ag= *_i32(a,uint32(l0)+2488)
*_i32(a,uint32(l7))=ag
n=t
goto d
m:b=d
goto a
e:T=y-g
if T!=0{x=T
i=g+s
l=S
goto h
}
goto m
n: *_i32(a,uint32(l4))=s+L
as=65037
*_u16(a,uint32(l5))=uint16(as)
*_i32(a,uint32(u))=g
if uint32(y)<uint32(g){b=d
goto a
}
at=int32(*_u8(a,uint32(s)))
*_i32(a,uint32(l6))=at
S=l+1
goto e
i:if Q!=65037{R=l
goto j
}
if g!=0{goto n
}
U=0
goto k
l:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto c
}
Fn17929(m,9127954,1168,8541742)
a=m.M
av=m.ExcPending
if av!=0{goto c
}
V=0
Fn16899(m,l0,47,110,V,V)
a=m.M
aw=m.ExcPending
if aw!=0{goto c
}
n=0
goto d
}
func Fn17841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,aj,ak,al,am,n,an,b,C,ao,g,ap,o,aq,c,ar int32
var p,D,E,as,F,at,au,av,aw,ax,ay,az,aA,G,aB,H int32
var aC,aD,aE,aF,i,I,J,aG,aH,aI,K,aJ,aK,aL,aM,aN int32
var aO,aP,aQ,L,aR,aS,aT,aU,N,q,aV,aW,aX,aY,aZ,a0 int32
var a1,O,a2,a3,P,a4,a5,a6,a7,a8,a9,j,Q,r,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var R,bs,bt,bu,bv,bw,bx,by,s,S,h,bz,bA,bB,bC,bD int32
var bE,bF,T,bG,bH,bI,bJ,bK,bL,bM,bN,bO,U,bP,bQ,bR int32
var bS,V,bT,W,bU,bV,bW,bX,X,d,f,Y,bY,Z,t,bZ int32
var k,aa,l,u,v,ab,ac,b0,b1,w,x,y,ad,b2,b3,z int32
var b4,b5,ae,af,b6,ag,A,ah,b7,ai,b8,B,b9 int32
e=0
aj=m.G0
ak=m.G4
if aj-ak<65536{goto j
}
al=m.G0
m.G0=al-32
if l1==0{goto k
}
if l3!=0{b=l3
C=e
goto c
}
am= *_i32(a,uint32(l0)+104)
n=Fn17281(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if n!=0{b=n
C=n
goto c
}
B=0
d:b9=m.G0
m.G0=b9+32
return B
j:base.Wasm_trap_unreachable()
for{}
k:B=1
goto d
c:Fn17286(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=Fn17288(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
o=Fn17288(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if o==0{goto l
}
c=Fn18720(m,l1,4,9127565,1229)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if c==0{goto m
}
p=c
D=l1
n:E=Fn17308(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(p))=E
if E==0{d=c
f=e
goto b
}
F=D-1
if F!=0{p=p+4
D=F
goto n
}
at= *_i32(a,uint32(l2))
au= *_i32(a,uint32(at)+16)
av= *_i32(a,uint32(au)+4)
if base.B2i32(av==0)==0{goto o
}
G= *_i32(a,uint32(c))
aB= *_i32(a,uint32(l0))
H= *_i32(a,uint32(aB)+152)
if H!=0{goto p
}
aE=Fn17316(m,G,1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{d=c
f=e
goto b
}
e:if l1!=1{goto q
}
r:q=l1-1
aV= *_i32(a,uint32(c+q<<2))
aW= *_i32(a,uint32(l0))
aX= *_i32(a,uint32(aW)+140)
aY=m.T0[aX].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,aV,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto s
}
a3= *_i32(a,uint32(l0))
P= *_i32(a,uint32(a3)+144)
if P!=0{goto t
}
u:if q!=0{goto v
}
w:bs= *_i32(a,uint32(l2))
bt= *_i32(a,uint32(bs)+16)
bu= *_i32(a,uint32(bt)+4)
if base.B2i32(bu==0)==0{goto x
}
y:s=l2
S=l1
z:h= *_i32(a,uint32(s))
bz= *_i32(a,uint32(h)+16)
bA= *_i32(a,uint32(bz)+4)
if base.B2i32(bA==0)==0{goto A
}
B:X=S-1
if X!=0{s=s+4
S=X
goto z
}
d=c
f=1
b:if b!=0{goto C
}
f:Fn17285(m,C)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
if d!=0{goto D
}
E:B=f
goto d
a:return 0
l:d=e
f=e
goto b
m:d=0
f=e
goto b
o:aw= *_i32(a,uint32(c))
ax= *_i32(a,uint32(l2))
ay= *_i32(a,uint32(ax)+16)
az=Fn17312(m,aw,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto e
}
d=c
f=e
goto b
p:aC=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,l0,G,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto e
}
d=c
f=e
goto b
q:i=0
I=l1-1
F:J=i+(l2+4)
aG= *_i32(a,uint32(J))
aH= *_i32(a,uint32(aG)+16)
aI= *_i32(a,uint32(aH)+4)
if base.B2i32(aI==0)==0{goto G
}
L=i+c
aR= *_i32(a,uint32(L+4))
aS= *_i32(a,uint32(L))
aT=Fn17312(m,aR,aS)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{d=c
f=e
goto b
}
H:N=I-1
if N!=0{i=i+4
I=N
goto F
}
goto r
G:K=i+c
aJ= *_i32(a,uint32(K+4))
aK= *_i32(a,uint32(K))
aL= *_i32(a,uint32(J))
aM= *_i32(a,uint32(aL)+16)
aN= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(aN)+128)
aP=m.T0[aO].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,aJ,aK,aM,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto H
}
d=c
f=e
goto b
s:Fn17928(m)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
Fn17929(m,9127565,1273,8928747)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
O=0
Fn17930(m,16,524291,O,O)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
d=c
f=e
goto b
t:a4=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,g,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{d=c
f=e
goto b
}
a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(a6)+144)
a8=m.T0[a7].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,g,b)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{d=c
f=e
goto b
}
goto u
v:j=l1<<2
Q=q
I:r=j+(l2-4)
ba= *_i32(a,uint32(r))
bb= *_i32(a,uint32(ba)+16)
bc= *_i32(a,uint32(bb)+4)
if base.B2i32(bc==0)==0{goto J
}
K:R=Q-1
if R!=0{j=j-4
Q=R
goto I
}
goto w
J:bd= *_i32(a,uint32(j+c-8))
be= *_i32(a,uint32(l0))
bf= *_i32(a,uint32(be)+128)
bg=m.T0[bf].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,o,bd,g,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{d=c
f=e
goto b
}
bi= *_i32(a,uint32(r))
bj= *_i32(a,uint32(bi)+16)
bk= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(bk)+128)
bm=m.T0[bl].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,g,bj,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{d=c
f=e
goto b
}
bo= *_i32(a,uint32(r))
bp= *_i32(a,uint32(bo)+16)
bq=Fn17312(m,bp,o)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{d=c
f=e
goto b
}
goto K
x:bv= *_i32(a,uint32(l2))
bw= *_i32(a,uint32(bv)+16)
bx=Fn17312(m,bw,g)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx==0{d=c
f=e
goto b
}
goto y
A:bB= *_i32(a,uint32(h)+16)
bC= *_i32(a,uint32(l0))
bD= *_i32(a,uint32(bC)+132)
bE=m.T0[bD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,bB,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if bE==0{d=c
f=e
goto b
}
T= *_i32(a,uint32(h)+8)
bG= *_i32(a,uint32(l0))
bH= *_i32(a,uint32(bG)+128)
bI=m.T0[bH].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,T,T,g,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI==0{d=c
f=e
goto b
}
bK= *_i32(a,uint32(h)+16)
bL= *_i32(a,uint32(l0))
bM= *_i32(a,uint32(bL)+128)
bN=m.T0[bM].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,g,bK,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{d=c
f=e
goto b
}
U= *_i32(a,uint32(h)+12)
bP= *_i32(a,uint32(l0))
bQ= *_i32(a,uint32(bP)+128)
bR=m.T0[bQ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,U,U,g,b)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
if bR==0{d=c
f=e
goto b
}
V= *_i32(a,uint32(h)+16)
bT= *_i32(a,uint32(l0))
W= *_i32(a,uint32(bT)+152)
if W!=0{goto L
}
bW=Fn17316(m,V,1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if bW==0{d=c
f=e
goto b
}
M: *_i32(a,uint32(h)+20)=1
goto B
L:bU=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,l0,V,b)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
if bU!=0{goto M
}
d=c
f=e
goto b
C:Y= *_i32(a,uint32(b)+36)
if Y!=0{goto N
}
bY= *_i32(a,uint32(b)+24)
Z=bY-1
*_i32(a,uint32(b)+24)=Z
t= *_i32(a,uint32(b)+32)
bZ= *_i32(a,uint32(b)+20)
k= *_i32(a,uint32(bZ+Z<<2))
if uint32(t)<=uint32(k){goto g
}
aa= *_i32(a,uint32(b)+12)
l=t-k
*_i32(a,uint32(b)+12)=aa-l
u=1
v=(aa-u)&15
if l&u==0{w=l
x=v
goto h
}
ab=1
ac=l-ab
if v!=0{w=ac
x=v-ab
goto h
}
b0= *_i32(a,uint32(b)+4)
b1= *_i32(a,uint32(b0)+320)
*_i32(a,uint32(b)+4)=b1
w=ac
x=15
h:if t==k+u{goto g
}
y=x
ad=w
O:if y==0{goto P
}
z=y-1
Q:if z!=0{goto R
}
b4= *_i32(a,uint32(b)+4)
b5= *_i32(a,uint32(b4)+320)
*_i32(a,uint32(b)+4)=b5
ae=15
S:af=ad-2
if af!=0{y=ae
ad=af
goto O
}
g: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=k
goto f
N: *_i32(a,uint32(b)+36)=Y-1
goto f
P:b2= *_i32(a,uint32(b)+4)
b3= *_i32(a,uint32(b2)+320)
*_i32(a,uint32(b)+4)=b3
z=15
goto Q
R:ae=z-1
goto S
D:ag=l1
A=d
T:ah= *_i32(a,uint32(A))
if ah!=0{goto U
}
i:Fn18829(m,d,9127565,1357)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
goto E
U:Fn17305(m,ah)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
ai=ag-1
if ai!=0{ag=ai
A=A+4
goto T
}
goto i
goto i
}
func Fn18304(m*base.Module,l0 int32,l1 int32){a:=m.M
var ald,b,T,Cg,c1,Ch,Ci,tx,Cj,ty,Ck,Cl,Cm,Cn,tz,tA int32
var U,V,Co,c2,Cp,Cq,tB,Cr,tC,Cs,Ct,Cu,Cv,tD,tE,f int32
var Cw,c3,Cx,Cy,tF,Cz,tG,CA,CB,CC,CD,tH,tI,tJ,J,W int32
var CE,c4,CF,CG,tK,CH,tL,CI,CJ,CK,CL,tM,tN,K,Q,CM int32
var c5,CN,CO,tO,CP,tP,CQ,CR,CS,CT,tQ,tR,g,CU,c6,CV int32
var CW,tS,CX,tT,CY,CZ,C0,C1,tU,tV,h,C2,c7,C3,C4,tW int32
var C5,tX,C6,C7,C8,C9,tY,tZ,i,Da,c8,Db,Dc,t0,Dd,t1 int32
var De,Df,Dg,Dh,t2,t3,j,Di,c9,Dj,Dk,t4,Dl,t5,Dm,Dn int32
var Do,Dp,t6,t7,L,R,Dq,da,Dr,Ds,t8,Dt,t9,Du,Dv,Dw int32
var Dx,ua,ub,k,Dy,db,Dz,DA,uc,DB,ud,DC,DD,DE,DF,ue int32
var uf,l,DG,dc,DH,DI,ug,DJ,uh,DK,DL,DM,DN,ui,uj,n int32
var DO,dd,DP,DQ,uk,DR,ul,DS,DT,DU,DV,um,un,o,DW,de int32
var DX,DY,uo,DZ,up,D0,D1,D2,D3,uq,ur,p,D4,df,D5,D6 int32
var us,D7,ut,D8,D9,Ea,Eb,uu,uv,q,Ec,dg,Ed,Ee,uw,Ef int32
var ux,Eg,Eh,Ei,Ej,uy,uz,r,Ek,dh,El,Em,uA,En,uB,Eo int32
var Ep,Eq,Er,uC,uD,s,Es,di,Et,Eu,uE,Ev,uF,Ew,Ex,Ey int32
var Ez,uG,uH,t,EA,dj,EB,EC,uI,ED,uJ,EE,EF,EG,EH,uK int32
var uL,N,EI,dk,EJ,EK,uM,EL,uN,EM,EN,EO,EP,uO,uP,EQ int32
var dl,ER,ES,uQ,ET,uR,EU,EV,EW,EX,uS,uT,EY,dm,EZ,E0 int32
var uU,E1,uV,E2,E3,E4,E5,uW,uX,E6,dn,E7,E8,uY,E9,uZ int32
var Fa,Fb,Fc,Fd,u0,u1,Fe,do,Ff,Fg,u2,Fh,u3,Fi,Fj,Fk int32
var Fl,u4,u5,Fm,dp,Fn,Fo,u6,Fp,u7,Fq,Fr,Fs,Ft,u8,u9 int32
var Fu,dq,Fv,Fw,va,Fx,vb,Fy,Fz,FA,FB,vc,vd,FC,dr,FD int32
var FE,ve,FF,vf,FG,FH,FI,FJ,vg,vh,FK,ds,FL,FM,vi,FN int32
var vj,FO,FP,FQ,FR,vk,vl,FS,dt,FT,FU,vm,FV,vn,FW,FX int32
var FY,FZ,vo,vp,F0,du,F1,F2,vq,F3,vr,F4,F5,F6,F7,vs int32
var vt,F8,dv,F9,Ga,vu,Gb,vv,Gc,Gd,Ge,Gf,vw,vx,Gg,dw int32
var Gh,Gi,vy,Gj,vz,Gk,Gl,Gm,Gn,vA,vB,Go,dx,Gp,Gq,vC int32
var Gr,vD,Gs,Gt,Gu,Gv,vE,vF,Gw,dy,Gx,Gy,vG,Gz,vH,GA int32
var GB,GC,GD,vI,vJ,GE,dz,GF,GG,vK,GH,vL,GI,GJ,GK,GL int32
var vM,vN,GM,dA,GN,GO,vO,GP,vP,GQ,GR,GS,GT,vQ,vR,GU int32
var dB,GV,GW,vS,GX,vT,GY,GZ,G1,G2,vU,vV,G3,dC,G4,G5 int32
var vW,G6,vX,G7,G8,G9,Ha,vY,vZ,Hb,dD,Hc,Hd,v0,He,v1 int32
var Hf,Hg,Hh,Hi,v2,v3,c,Hj,dE,Hk,Hl,v4,Hm,v5,Hn,Ho int32
var Hp,Hq,v6,v7,u,Hr,dF,Hs,Ht,v8,Hu,v9,Hv,Hw,Hx,Hy int32
var wa,wb,v,Hz,dG,HA,HB,wc,HC,wd,HD,HE,HF,HG,we,wf int32
var w,HH,dH,HI,HJ,wg,HK,wh,HL,HM,HN,HO,wi,wj,x,HP int32
var dI,HQ,HR,wk,HS,wl,HT,HU,HV,HW,wm,wn,y,HX,dJ,HY int32
var HZ,wo,H0,wp,H1,H2,H3,H4,wq,wr,z,H5,dK,H6,H7,ws int32
var H8,wt,H9,Ia,Ib,Ic,wu,wv,A,Id,dL,Ie,If,ww,Ig,wx int32
var Ih,Ii,Ij,Ik,wy,wz,B,Il,dM,Im,In,wA,Io,wB,Ip,Iq int32
var Ir,Is,wC,wD,C,It,dN,Iu,Iv,wE,Iw,wF,Ix,Iy,Iz,IA int32
var wG,wH,O,S,IB,dO,IC,ID,wI,IE,wJ,IF,IG,IH,II,wK int32
var wL,IJ,D,IK,dP,IL,IM,wM,IN,wN,IO,IP,IQ,IR,wO,wP int32
var IS,P,IT,dQ,IU,IV,wQ,IW,wR,IX,IY,IZ,I0,wS,wT,I1 int32
var I2,dR,I3,I4,wU,I5,wV,I6,I7,I8,I9,wW,wX,Ja,d,Jb int32
var dS,Jc,Jd,wY,Je,wZ,Jf,Jg,Jh,Ji,w0,w1,Jj,E,Jk,dT int32
var Jl,Jm,w2,Jn,w3,Jo,Jp,Jq,Jr,w4,w5,Js,e,Jt,dU,Ju int32
var Jv,w6,Jw,w7,Jx,Jy,Jz,JA,w8,w9,F,JB,dV,JC,JD,xa int32
var JE,xb,JF,JG,JH,JI,xc,xd,G,JJ,dW,JK,JL,xe,JM,xf int32
var JN,JO,JP,JQ,xg,xh,H,JR,dX,JS,JT,xi,JU,xj,JV,JW int32
var JX,JY,xk,xl,I,JZ,dY,J0,J1,xm,J2,xn,J3,J4,J5,J6 int32
var xo,xp int32
var dZ,xq,d0,jP,jQ,X,fV,Y,fW,rB,Z,xr,rC,lL,lM,xs int64
var J7,fX,J8,fY,J9,lN,Ka,lO,Kb,Kc,lP,ale,Kd,xt,xu,Ke int64
var Kf,Kg,Kh,Ki,Kj,Kk,alf,Kl,Km,lQ,alg,Kn,Ko,alh,Kp,Kq int64
var Kr,ali,Ks,Kt,Ku,alj,alk,Kv,Kw,all,Kx,Ky,alm,aln,d1,xv int64
var d2,jR,jS,aa,fZ,ab,f0,rD,ac,xw,rE,lR,lS,xx,Kz,f1 int64
var KA,f2,KB,lT,KC,lU,KD,KE,lV,alo,KF,xy,xz,KG,KH,KI int64
var KJ,KK,KL,KM,alp,KN,KO,lW,alq,KP,KQ,alr,KR,KS,KT,als int64
var KU,KV,KW,alt,alu,KX,KY,alv,KZ,K0,alw,alx,d3,xA,d4,jT int64
var jU,ad,f3,ae,f4,rF,af,xB,rG,lX,lY,xC,K1,f5,K2,f6 int64
var K3,lZ,K4,l2,K5,K6,l3,aly,K7,xD,xE,K8,K9,La,Lb,Lc int64
var Ld,Le,alz,Lf,Lg,l4,alA,Lh,Li,alB,Lj,Lk,Ll,alC,Lm,Ln int64
var Lo,alD,alE,Lp,Lq,alF,Lr,Ls,alG,alH,d5,xF,d6,jV,jW,ag int64
var f7,ah,f8,rH,ai,xG,rI,l5,l6,xH,Lt,f9,Lu,ga,Lv,l7 int64
var Lw,l8,Lx,Ly,l9,alI,Lz,xI,xJ,LA,LB,LC,LD,LE,LF,LG int64
var alJ,LH,LI,ma,alK,LJ,LK,alL,LL,LM,LN,alM,LO,LP,LQ,alN int64
var alO,LR,LS,alP,LT,LU,alQ,alR,d7,xK,d8,jX,jY,aj,gb,ak int64
var gc,rJ,al,xL,rK,mb,mc,xM,LV,gd,LW,ge,LX,md,LY,me int64
var LZ,L0,mf,alS,L1,xN,xO,L2,L3,L4,L5,L6,L7,L8,alT,L9 int64
var Ma,mg,alU,Mb,Mc,alV,Md,Me,Mf,alW,Mg,Mh,Mi,alX,alY,Mj int64
var Mk,alZ,Ml,Mm,al0,al1,d9,xP,ea,jZ,j0,am,gf,an,gg,rL int64
var ao,xQ,rM,mh,mi,xR,Mn,gh,Mo,gi,Mp,mj,Mq,mk,Mr,Ms int64
var ml,al2,Mt,xS,xT,Mu,Mv,Mw,Mx,My,Mz,MA,al3,MB,MC,mm int64
var al4,MD,ME,al5,MF,MG,MH,al6,MI,MJ,MK,al7,al8,ML,MM,al9 int64
var MN,MO,ama,amb,eb,xU,ec,j1,j2,ap,gj,aq,gk,rN,ar,xV int64
var rO,mn,mo,xW,MP,gl,MQ,gm,MR,mp,MS,mq,MT,MU,mr,amc int64
var MV,xX,xY,MW,MX,MY,MZ,M0,M1,M2,amd,M3,M4,ms,ame,M5 int64
var M6,amf,M7,M8,M9,amg,Na,Nb,Nc,amh,ami,Nd,Ne,amj,Nf,Ng int64
var amk,aml,ed,xZ,ee,j3,j4,as,gn,at,gp,rP,au,x0,rQ,mt int64
var mu,x1,Nh,gq,Ni,gr,Nj,mv,Nk,mw,Nl,Nm,mx,amm,Nn,x2 int64
var x3,No,Np,Nq,Nr,Ns,Nt,Nu,amn,Nv,Nw,my,amo,Nx,Ny,amp int64
var Nz,NA,NB,amq,NC,ND,NE,amr,ams,NF,NG,amt,NH,NI,amu,amv int64
var ef,x4,eg,j5,j6,av,gs,aw,gt,rR,ax,x5,rS,mz,mA,x6 int64
var NJ,gu,NK,gv,NL,mB,NM,mC,NN,NO,mD,amw,NP,x7,x8,NQ int64
var NR,NS,NT,NU,NV,NW,amx,NX,NY,mE,amy,NZ,N0,amz,N1,N2 int64
var N3,amA,N4,N5,N6,amB,amC,N7,N8,amD,N9,Oa,amE,amF,eh,x9 int64
var ei,j7,j8,ay,gw,az,gx,rT,aA,ya,rU,mF,mG,yb,Ob,gy int64
var Oc,gz,Od,mH,Oe,mI,Of,Og,mJ,amG,Oh,yc,yd,Oi,Oj,Ok int64
var Ol,Om,On,Oo,amH,Op,Oq,mK,amI,Or,Os,amJ,Ot,Ou,Ov,amK int64
var Ow,Ox,Oy,amL,amM,Oz,OA,amN,OB,OC,amO,amP,ej,ye,ek,j9 int64
var ka,aB,gA,aC,gB,rV,aD,yf,rW,mL,mM,yg,OD,gC,OE,gD int64
var OF,mN,OG,mO,OH,OI,mP,amQ,OJ,yh,yi,OK,OL,OM,ON,OO int64
var OP,OQ,amR,OR,OS,mQ,amS,OT,OU,amT,OV,OW,OX,amU,OY,OZ int64
var O0,amV,amW,O1,O2,amX,O3,O4,amY,amZ,el,yj,em,kb,kc,aE int64
var gE,aF,gF,rX,aG,yk,rY,mR,mS,yl,O5,gG,O6,gH,O7,mT int64
var O8,mU,O9,Pa,mV,am0,Pb,ym,yn,Pc,Pd,Pe,Pf,Pg,Ph,Pi int64
var am1,Pj,Pk,mW,am2,Pl,Pm,am3,Pn,Po,Pp,am4,Pq,Pr,Ps,am5 int64
var am6,Pt,Pu,am7,Pv,Pw,am8,am9,en,yo,eo,kd,ke,aH,gI,aI int64
var gJ,rZ,aJ,yp,r0,mX,mY,yq,Px,gK,Py,gL,Pz,mZ,PA,m0 int64
var PB,PC,m1,ana,PD,yr,ys,PE,PF,PG,PH,PI,PJ,PK,anb,PL int64
var PM,m2,anc,PN,PO,and,PP,PQ,PR,ane,PS,PT,PU,anf,ang,PV int64
var PW,anh,PX,PY,ani,anj,ep,yt,eq,kf,kg,aK,gM,aL,gN,r1 int64
var aM,yu,r2,m3,m4,yv,PZ,gO,P0,gP,P1,m5,P2,m6,P3,P4 int64
var m7,ank,P5,yw,yx,P6,P7,P8,P9,Qa,Qb,Qc,anl,Qd,Qe,m8 int64
var anm,Qf,Qg,ann,Qh,Qi,Qj,ano,Qk,Ql,Qm,anp,anq,Qn,Qo,anr int64
var Qp,Qq,ans,ant,er,yy,es,kh,ki,aN,gQ,aO,gR,r3,aP,yz int64
var r4,m9,na,yA,Qr,gS,Qs,gT,Qt,nb,Qu,nc,Qv,Qw,nd,anu int64
var Qx,yB,yC,Qy,Qz,QA,QB,QC,QD,QE,anv,QF,QG,ne,anw,QH int64
var QI,anx,QJ,QK,QL,anz,QM,QN,QO,anA,anB,QP,QQ,anC,QR,QS int64
var anD,anE,et,yD,eu,kj,kk,aQ,gU,aR,gV,r5,aS,yE,r6,nf int64
var ng,yF,QT,gW,QU,gX,QV,nh,QW,ni,QX,QY,nj,anF,QZ,yG int64
var yH,Q0,Q1,Q2,Q3,Q4,Q5,Q6,anG,Q7,Q8,nk,anH,Q9,Ra,anI int64
var Rb,Rc,Rd,anJ,Re,Rf,Rg,anK,anL,Rh,Ri,anM,Rj,Rk,anN,anO int64
var ev,yI,ew,kl,km,aT,gY,aU,gZ,r7,aV,yJ,r8,nl,nm,yK int64
var Rl,g0,Rm,g1,Rn,nn,Ro,no,Rp,Rq,np,anP,Rr,yL,yM,Rs int64
var Rt,Ru,Rv,Rw,Rx,Ry,anQ,Rz,RA,nq,anR,RB,RC,anS,RD,RE int64
var RF,anT,RG,RH,RI,anU,anV,RJ,RK,anW,RL,RM,anX,anY,ex,yN int64
var ey,kn,ko,aW,g2,aX,g3,r9,aY,yO,sa,nr,ns,yP,RN,g4 int64
var RO,g5,RP,nt,RQ,nu,RR,RS,nv,anZ,RT,yQ,yR,RU,RV,RW int64
var RX,RY,RZ,R0,an0,R1,R2,nw,an1,R3,R4,an2,R5,R6,R7,an3 int64
var R8,R9,Sa,an4,an5,Sb,Sc,an6,Sd,Se,an7,an8,ez,yS,eA,kp int64
var kq,aZ,g6,a0,g7,sb,a1,yT,sc,nx,ny,yU,Sf,g8,Sg,g9 int64
var Sh,nz,Si,nA,Sj,Sk,nB,an9,Sl,yV,yW,Sm,Sn,So,Sp,Sq int64
var Sr,Ss,aoa,St,Su,nC,aob,Sv,Sw,aoc,Sx,Sy,Sz,aod,SA,SB int64
var SC,aoe,aof,SD,SE,aog,SF,SG,aoh,aoi,eB,yX,eC,kr,ks,a2 int64
var ha,a3,hb,sd,a4,yY,se,nD,nE,yZ,SH,hc,SI,hd,SJ,nF int64
var SK,nG,SL,SM,nH,aoj,SN,y0,y1,SO,SP,SQ,SR,SS,ST,SU int64
var aok,SV,SW,nI,aol,SX,SY,aom,SZ,S0,S1,aon,S2,S3,S4,aoo int64
var aop,S5,S6,aoq,S7,S8,aor,aos,eD,y2,eE,kt,ku,a5,he,a6 int64
var hf,sf,a7,y3,sg,nJ,nK,y4,S9,hg,Ta,hh,Tb,nL,Tc,nM int64
var Td,Te,nN,aot,Tf,y5,y6,Tg,Th,Ti,Tj,Tk,Tl,Tm,aou,Tn int64
var To,nO,aov,Tp,Tq,aow,Tr,Ts,Tt,aox,Tu,Tv,Tw,aoy,aoz,Tx int64
var Ty,aoA,Tz,TA,aoB,aoC,eF,y7,eG,kv,kw,a8,hi,a9,hj,sh int64
var ba,y8,si,nP,nQ,y9,TB,hk,TC,hl,TD,nR,TE,nS,TF,TG int64
var nT,aoD,TH,za,zb,TI,TJ,TK,TL,TM,TN,TO,aoE,TP,TQ,nU int64
var aoF,TR,TS,aoG,TT,TU,TV,aoH,TW,TX,TY,aoI,aoJ,TZ,T0,aoK int64
var T1,T2,aoL,aoM,eH,zc,eI,kx,ky,bb,hm,bc,hn,sj,bd,zd int64
var sk,nV,nW,ze,T3,ho,T4,hp,T5,nX,T6,nY,T7,T8,nZ,aoN int64
var T9,zf,zg,Ua,Ub,Uc,Ud,Ue,Uf,Ug,aoO,Uh,Ui,n0,aoP,Uj int64
var Uk,aoQ,Ul,Um,Un,aoR,Uo,Up,Uq,aoS,aoT,Ur,Us,aoU,Ut,Uu int64
var aoV,aoW,eJ,zh,eK,kz,kA,be,hq,bf,hr,sl,bg,zi,sm,n1 int64
var n2,zj,Uv,hs,Uw,ht,Ux,n3,Uy,n4,Uz,UA,n5,aoX,UB,zk int64
var zl,UC,UD,UE,UF,UG,UH,UI,aoY,UJ,UK,n6,aoZ,UL,UM,ao0 int64
var UN,UO,UP,ao1,UQ,UR,US,ao2,ao3,UT,UU,ao4,UV,UW,ao5,ao6 int64
var eL,zm,eM,kB,kC,bh,hu,bi,hv,sn,bj,zn,so,n7,n8,zo int64
var UX,hw,UY,hx,UZ,n9,U0,oa,U1,U2,ob,ao7,U3,zp,zq,U4 int64
var U5,U6,U7,U8,U9,Va,ao8,Vb,Vc,oc,ao9,Vd,Ve,apa,Vf,Vg int64
var Vh,apb,Vi,Vj,Vk,apc,apd,Vl,Vm,ape,Vn,Vo,apf,apg,eN,zr int64
var eO,kD,kE,bk,hy,bl,hz,sp,bm,zs,sq,od,oe,zt,Vp,hA int64
var Vq,hB,Vr,of,Vs,og,Vt,Vu,oh,aph,Vv,zu,zv,Vw,Vx,Vy int64
var Vz,VA,VB,VC,api,VD,VE,oi,apj,VF,VG,apk,VH,VI,VJ,apl int64
var VK,VL,VM,apm,apn,VN,VO,apo,VP,VQ,app,apq,eP,zw,eQ,kF int64
var kG,bn,hC,bo,hD,sr,bp,zx,ss,oj,ok,zy,VR,hE,VS,hF int64
var VT,ol,VU,om,VV,VW,on,apr,VX,zz,zA,VY,VZ,V0,V1,V2 int64
var V3,V4,aps,V5,V6,oo,apt,V7,V8,apu,V9,Wa,Wb,apv,Wc,Wd int64
var We,apw,apx,Wf,Wg,apy,Wh,Wi,apz,apA,eR,zB,eS,kH,kI,bq int64
var hG,br,hH,st,bs,zC,su,op,oq,zD,Wj,hI,Wk,hJ,Wl,or int64
var Wm,os,Wn,Wo,ot,apB,Wp,zE,zF,Wq,Wr,Ws,Wt,Wu,Wv,Ww int64
var apC,Wx,Wy,ou,apD,Wz,WA,apE,WB,WC,WD,apF,WE,WF,WG,apG int64
var apH,WH,WI,apI,WJ,WK,apJ,apK,eT,zG,eU,kJ,kK,bt,hK,bu int64
var hL,sv,bv,zH,sw,ov,ow,zI,WL,hM,WM,hN,WN,ox,WO,oy int64
var WP,WQ,oz,apL,WR,zJ,zK,WS,WT,WU,WV,WW,WX,WY,apM,WZ int64
var W0,oA,apN,W1,W2,apO,W3,W4,W5,apP,W6,W7,W8,apQ,apR,W9 int64
var Xa,apS,Xb,Xc,apT,apU,eV,zL,eW,kL,kM,bw,hO,bx,hP,sx int64
var by,zM,sy,oB,oC,zN,Xd,hQ,Xe,hR,Xf,oD,Xg,oE,Xh,Xi int64
var oF,apV,Xj,zO,zP,Xk,Xl,Xm,Xn,Xo,Xp,Xq,apW,Xr,Xs,oG int64
var apX,Xt,Xu,apY,Xv,Xw,Xx,apZ,Xy,Xz,XA,ap0,ap1,XB,XC,ap2 int64
var XD,XE,ap3,ap4,eX,zQ,eY,kN,kO,bz,hS,bA,hT,sz,bB,zR int64
var sA,oH,oI,zS,XF,hU,XG,hV,XH,oJ,XI,oK,XJ,XK,oL,ap5 int64
var XL,zT,zU,XM,XN,XO,XP,XQ,XR,XS,ap6,XT,XU,oM,ap7,XV int64
var XW,ap8,XX,XY,XZ,ap9,X0,X1,X2,aqa,aqb,X3,X4,aqc,X5,X6 int64
var aqd,aqe,eZ,zV,e0,kP,kQ,bC,hW,bD,hX,sB,bE,zW,sC,oN int64
var oO,zX,X7,hY,X8,hZ,X9,oP,Ya,oQ,Yb,Yc,oR,aqf,Yd,zY int64
var zZ,Ye,Yf,Yg,Yh,Yi,Yj,Yk,aqg,Yl,Ym,oS,aqh,Yn,Yo,aqi int64
var Yp,Yq,Yr,aqj,Ys,Yt,Yu,aqk,aql,Yv,Yw,aqm,Yx,Yy,aqn,aqo int64
var e1,z0,e2,kR,kS,bF,h0,bG,h1,sD,bH,z1,sE,oT,oU,z2 int64
var Yz,h2,YA,h3,YB,oV,YC,oW,YD,YE,oX,aqp,YF,z3,z4,YG int64
var YH,YI,YJ,YK,YL,YM,aqq,YN,YO,oY,aqr,YP,YQ,aqs,YR,YS int64
var YT,aqt,YU,YV,YW,aqu,aqv,YX,YY,aqw,YZ,Y0,aqx,aqy,e3,z5 int64
var e4,kT,kU,bI,h4,bJ,h5,sF,bK,z6,sG,oZ,o0,z7,Y1,h6 int64
var Y2,h7,Y3,o1,Y4,o2,Y5,Y6,o3,aqz,Y7,z8,z9,Y8,Y9,Za int64
var Zb,Zc,Zd,Ze,aqA,Zf,Zg,o4,aqB,Zh,Zi,aqC,Zj,Zk,Zl,aqD int64
var Zm,Zn,Zo,aqE,aqF,Zp,Zq,aqG,Zr,Zs,aqH,aqI,e5,Aa,e6,kV int64
var kW,bL,h8,bM,h9,sH,bN,Ab,sI,o5,o6,Ac,Zt,ia,Zu,ib int64
var Zv,o7,Zw,o8,Zx,Zy,o9,aqJ,Zz,Ad,Ae,ZA,ZB,ZC,ZD,ZE int64
var ZF,ZG,aqK,ZH,ZI,pa,aqL,ZJ,ZK,aqM,ZL,ZM,ZN,aqN,ZO,ZP int64
var ZQ,aqO,aqP,ZR,ZS,aqQ,ZT,ZU,aqR,aqS,e7,Af,e8,kX,kY,bO int64
var ic,bP,id,sJ,bQ,Ag,sK,pb,pc,Ah,ZV,ie,ZW,ig,ZX,pd int64
var ZY,pe,ZZ,Z0,pf,aqT,Z1,Ai,Aj,Z2,Z3,Z4,Z5,Z6,Z7,Z8 int64
var aqU,Z9,aaa,pg,aqV,aab,aac,aqW,aad,aae,aaf,aqX,aag,aah,aai,aqY int64
var aqZ,aaj,aak,aq0,aal,aam,aq1,aq2,e9,Ak,fa,kZ,k0,bR,ih,bS int64
var ii,sL,bT,Al,sM,ph,pi,Am,aan,ij,aao,ik,aap,pj,aaq,pk int64
var aar,aas,pl,aq3,aat,An,Ao,aau,aav,aaw,aax,aay,aaz,aaA,aq4,aaB int64
var aaC,pm,aq5,aaD,aaE,aq6,aaF,aaG,aaH,aq7,aaI,aaJ,aaK,aq8,aq9,aaL int64
var aaM,ara,aaN,aaO,arb,arc,fb,Ap,fc,k1,k2,bU,il,bV,im,sN int64
var bW,Aq,sO,pn,po,Ar,aaP,in,aaQ,io,aaR,pp,aaS,pq,aaT,aaU int64
var pr,ard,aaV,As,At,aaW,aaX,aaY,aaZ,aa0,aa1,aa2,are,aa3,aa4,ps int64
var arf,aa5,aa6,arg,aa7,aa8,aa9,arh,aba,abb,abc,ari,arj,abd,abe,ark int64
var abf,abg,arl,arm,fd,Au,fe,k3,k4,bX,ip,bY,iq,sP,bZ,Av int64
var sQ,pt,pu,Aw,abh,ir,abi,is,abj,pv,abk,pw,abl,abm,px,arn int64
var abn,Ax,Ay,abo,abp,abq,abr,abs,abt,abu,aro,abv,abw,py,arp,abx int64
var aby,arq,abz,abA,abB,arr,abC,abD,abE,ars,art,abF,abG,aru,abH,abI int64
var arv,arw,ff,Az,fg,k5,k6,b0,it,b1,iu,sR,b2,AA,sS,pz int64
var pA,AB,abJ,iv,abK,iw,abL,pB,abM,pC,abN,abO,pD,arx,abP,AC int64
var AD,abQ,abR,abS,abT,abU,abV,abW,ary,abX,abY,pE,arz,abZ,ab0,arA int64
var ab1,ab2,ab3,arB,ab4,ab5,ab6,arC,arD,ab7,ab8,arE,ab9,aca,arF,arG int64
var fh,AE,fi,k7,k8,b3,ix,b4,iy,sT,b5,AF,sU,pF,pG,AG int64
var acb,iz,acc,iA,acd,pH,ace,pI,acf,acg,pJ,arH,ach,AH,AI,aci int64
var acj,ack,acl,acm,acn,aco,arI,acp,acq,pK,arJ,acr,acs,arK,act,acu int64
var acv,arL,acw,acx,acy,arM,arN,acz,acA,arO,acB,acC,arP,arQ,fj,AJ int64
var fk,k9,la,b6,iB,b7,iC,sV,b8,AK,sW,pL,pM,AL,acD,iD int64
var acE,iE,acF,pN,acG,pO,acH,acI,pP,arR,acJ,AM,AN,acK,acL,acM int64
var acN,acO,acP,acQ,arS,acR,acS,pQ,arT,acT,acU,arU,acV,acW,acX,arV int64
var acY,acZ,ac0,arW,arX,ac1,ac2,arY,ac3,ac4,arZ,ar0,fl,AO,fm,lb int64
var lc,b9,iF,ca,iG,sX,cb,AP,sY,pR,pS,AQ,ac5,iH,ac6,iI int64
var ac7,pT,ac8,pU,ac9,ada,pV,ar1,adb,AR,AS,adc,add,ade,adf,adg int64
var adh,adi,ar2,adj,adk,pW,ar3,adl,adm,ar4,adn,ado,adp,ar5,adq,adr int64
var ads,ar6,ar7,adt,adu,ar8,adv,adw,ar9,asa,fn,AT,fo,ld,le,cc int64
var iJ,cd,iK,sZ,ce,AU,s0,pX,pY,AV,adx,iL,ady,iM,adz,pZ int64
var adA,p0,adB,adC,p1,asb,adD,AW,AX,adE,adF,adG,adH,adI,adJ,adK int64
var asc,adL,adM,p2,asd,adN,adO,ase,adP,adQ,adR,asf,adS,adT,adU,asg int64
var ash,adV,adW,asi,adX,adY,asj,ask,fp,AY,fq,lf,lg,cf,iN,cg int64
var iO,s1,ch,AZ,s2,p3,p4,A0,adZ,iP,ad0,iQ,ad1,p5,ad2,p6 int64
var ad3,ad4,p7,asl,ad5,A1,A2,ad6,ad7,ad8,ad9,aea,aeb,aec,asm,aed int64
var aee,p8,asn,aef,aeg,aso,aeh,aei,aej,asp,aek,ael,aem,asq,asr,aen int64
var aeo,ass,aep,aeq,ast,asu,fr,A3,fs,lh,li,ci,iR,cj,iS,s3 int64
var ck,A4,s4,p9,qa,A5,aer,iT,aes,iU,aet,qb,aeu,qc,aev,aew int64
var qd,asv,aex,A6,A7,aey,aez,aeA,aeB,aeC,aeD,aeE,asw,aeF,aeG,qe int64
var asx,aeH,aeI,asy,aeJ,aeK,aeL,asz,aeM,aeN,aeO,asA,asB,aeP,aeQ,asC int64
var aeR,aeS,asD,asE,ft,A8,fu,lj,lk,cl,iV,cm,iW,s5,cn,A9 int64
var s6,qf,qg,Ba,aeT,iX,aeU,iY,aeV,qh,aeW,qi,aeX,aeY,qj,asF int64
var aeZ,Bb,Bc,ae0,ae1,ae2,ae3,ae4,ae5,ae6,asG,ae7,ae8,qk,asH,ae9 int64
var afa,asI,afb,afc,afd,asJ,afe,aff,afg,asK,asL,afh,afi,asM,afj,afk int64
var asN,asO,fv,Bd,fw,ll,lm,co,iZ,cp,i0,s7,cq,Be,s8,ql int64
var qm,Bf,afl,i1,afm,i2,afn,qn,afo,qo,afp,afq,qp,asP,afr,Bg int64
var Bh,afs,aft,afu,afv,afw,afx,afy,asQ,afz,afA,qq,asR,afB,afC,asS int64
var afD,afE,afF,asT,afG,afH,afI,asU,asV,afJ,afK,asW,afL,afM,asX,asY int64
var fx,Bi,fy,ln,lo,cr,i3,cs,i4,s9,ct,Bj,ta,qr,qs,Bk int64
var afN,i5,afO,i6,afP,qt,afQ,qu,afR,afS,qv,asZ,afT,Bl,Bm,afU int64
var afV,afW,afX,afY,afZ,af0,as0,af1,af2,qw,as1,af3,af4,as2,af5,af6 int64
var af7,as3,af8,af9,aga,as4,as5,agb,agc,as6,agd,age,as7,as8,fz,Bn int64
var fA,lp,lq,cu,i7,cv,i8,tb,cw,Bo,tc,qx,qy,Bp,agf,i9 int64
var agg,ja,agh,qz,agi,qA,agj,agk,qB,as9,agl,Bq,Br,agm,agn,ago int64
var agp,agq,agr,ags,ata,agt,agu,qC,atb,agv,agw,atc,agx,agy,agz,atd int64
var agA,agB,agC,ate,atf,agD,agE,atg,agF,agG,ath,ati,fB,Bs,fC,lr int64
var ls,cx,jb,cy,jc,td,cz,Bt,te,qD,qE,Bu,agH,jd,agI,je int64
var agJ,qF,agK,qG,agL,agM,qH,atj,agN,Bv,Bw,agO,agP,agQ,agR,agS int64
var agT,agU,atk,agV,agW,qI,atl,agX,agY,atm,agZ,ag0,ag1,atn,ag2,ag3 int64
var ag4,ato,atp,ag5,ag6,atq,ag7,ag8,atr,ats,fD,Bx,fE,lt,lu,cA int64
var jf,cB,jg,tf,cC,By,tg,qJ,qK,Bz,ag9,jh,aha,ji,ahb,qL int64
var ahc,qM,ahd,ahe,qN,att,ahf,BA,BB,ahg,ahh,ahi,ahj,ahk,ahl,ahm int64
var atu,ahn,aho,qO,atv,ahp,ahq,atw,ahr,ahs,aht,atx,ahu,ahv,ahw,aty int64
var atz,ahx,ahy,atA,ahz,ahA,atB,atC,fF,BC,fG,lv,lw,cD,jj,cE int64
var jk,th,cF,BD,ti,qP,qQ,BE,ahB,jl,ahC,jm,ahD,qR,ahE,qS int64
var ahF,ahG,qT,atD,ahH,BF,BG,ahI,ahJ,ahK,ahL,ahM,ahN,ahO,atE,ahP int64
var ahQ,qU,atF,ahR,ahS,atG,ahT,ahU,ahV,atH,ahW,ahX,ahY,atI,atJ,ahZ int64
var ah0,atK,ah1,ah2,atL,atM,fH,BH,fI,lx,ly,cG,jn,cH,jo,tj int64
var cI,BI,tk,qV,qW,BJ,ah3,jp,ah4,jq,ah5,qX,ah6,qY,ah7,ah8 int64
var qZ,atN,ah9,BK,BL,aia,aib,aic,aid,aie,aif,aig,atO,aih,aii,q0 int64
var atP,aij,aik,atQ,ail,aim,ain,atR,aio,aip,aiq,atS,atT,air,ais,atU int64
var ait,aiu,atV,atW,fJ,BM,fK,lz,lA,cJ,jr,cK,js,tl,cL,BN int64
var tm,q1,q2,BO,aiv,jt,aiw,ju,aix,q3,aiy,q4,aiz,aiA,q5,atX int64
var aiB,BP,BQ,aiC,aiD,aiE,aiF,aiG,aiH,aiI,atY,aiJ,aiK,q6,atZ,aiL int64
var aiM,at0,aiN,aiO,aiP,at1,aiQ,aiR,aiS,at2,at3,aiT,aiU,at4,aiV,aiW int64
var at5,at6,fL,BR,fM,lB,lC,cM,jv,cN,jw,tn,cO,BS,to,q7 int64
var q8,BT,aiX,jx,aiY,jy,aiZ,q9,ai0,ra,ai1,ai2,rb,at7,ai3,BU int64
var BV,ai4,ai5,ai6,ai7,ai8,ai9,aja,at8,ajb,ajc,rc,at9,ajd,aje,aua int64
var ajf,ajg,ajh,aub,aji,ajj,ajk,auc,aud,ajl,ajm,aue,ajn,ajo,auf,aug int64
var fN,BW,fO,lD,lE,cP,jz,cQ,jA,tp,cR,BX,tq,rd,re,BY int64
var ajp,jB,ajq,jC,ajr,rf,ajs,rg,ajt,aju,rh,auh,ajv,BZ,B0,ajw int64
var ajx,ajy,ajz,ajA,ajB,ajC,aui,ajD,ajE,ri,auj,ajF,ajG,auk,ajH,ajI int64
var ajJ,aul,ajK,ajL,ajM,aum,aun,ajN,ajO,auo,ajP,ajQ,aup,auq,fP,B1 int64
var fQ,lF,lG,cS,jD,cT,jE,tr,cU,B2,ts,rj,rk,B3,ajR,jF int64
var ajS,jG,ajT,rl,ajU,rm,ajV,ajW,rn,aur,ajX,B4,B5,ajY,ajZ,aj0 int64
var aj1,aj2,aj3,aj4,aus,aj5,aj6,ro,aut,aj7,aj8,auu,aj9,aka,akb,auv int64
var akc,akd,ake,auw,aux,akf,akg,auy,akh,aki,auz,auA,fR,B6,fS,lH int64
var lI,cV,jH,cW,jI,tt,cX,B7,tu,rp,rq,B8,akj,jJ,akk,jK int64
var akl,rr,akm,rs,akn,ako,rt,auB,akp,B9,Ca,akq,akr,aks,akt,aku int64
var akv,akw,auC,akx,aky,ru,auD,akz,akA,auE,akB,akC,akD,auF,akE,akF int64
var akG,auG,auH,akH,akI,auI,akJ,akK,auJ,auK,fT,Cb,fU,lJ,lK,cY int64
var jL,cZ,jM,tv,c0,Cc,tw,rv,rw,Cd,akL,jN,akM,jO,akN,rx int64
var akO,ry,akP,akQ,rz,auL,akR,Ce,Cf,akS,akT,akU,akV,akW,akX,akY int64
var auM,akZ,ak0,rA,auN,ak1,ak2,auO,ak3,ak4,ak5,auP,ak6,ak7,ak8,auQ int64
var auR,ak9,ala,auS,alb,alc,auT,auU int64
ald=m.G0
b=ald-192
m.G0=b
T=b+144
Cg= *_i32(a,uint32(l1)+12)
c1=1
dZ=base.I64_extend_i32_s(Cg<<(uint(c1)%32))
xq=base.I64_extend_i32_s(Cg)
Ch= *_i32(a,uint32(l1)+16)
d0=base.I64_extend_i32_s(Ch)
Ci= *_i32(a,uint32(l1)+8)
jP=base.I64_extend_i32_s(Ci<<(uint(c1)%32))
tx= *_i32(a,uint32(l1)+20)
jQ=base.I64_extend_i32_s(tx<<(uint(c1)%32))
Cj= *_i32(a,uint32(l1)+4)
X=base.I64_extend_i32_s(Cj<<(uint(c1)%32))
ty= *_i32(a,uint32(l1)+24)
fV=base.I64_extend_i32_s(ty)
Ck= *_i32(a,uint32(l1))
Y=base.I64_extend_i32_s(Ck<<(uint(c1)%32))
Cl= *_i32(a,uint32(l1)+32)
Cm=19
fW=base.I64_extend_i32_s(Cl*Cm)
rB=base.I64_extend_i32_s(Cl)
Cn= *_i32(a,uint32(l1)+36)
tz=38
Z=base.I64_extend_i32_s(Cn*tz)
tA= *_i32(a,uint32(l1)+28)
xr=base.I64_extend_i32_s(tA<<(uint(c1)%32))
rC=base.I64_extend_i32_s(tx)
lL=base.I64_extend_i32_s(Ci)
lM=base.I64_extend_i32_s(tA*tz)
xs=base.I64_extend_i32_s(tA)
J7=X*dZ+lL*lL+Y*d0+lM*xs+fW*base.I64_extend_i32_s(ty<<(uint(c1)%32))+Z*jQ
fX=33554432
J8=J7+fX
fY=26
J9=X*d0+jP*xq+rC*Y+fW*xr+Z*fV+J8>>(uint(fY)%64)
lN=16777216
Ka=J9+lN
lO=25
Kb=dZ*xq+d0*jP+jQ*X+fV*Y+fW*rB+Z*xr+Ka>>(uint(lO)%64)
Kc=Kb+fX
lP=4227858432
ale=Kb-Kc&lP
*_u32(a,uint32(T)+24)=uint32(ale)
Kd=base.I64_extend_i32_s(Cj)
xt=base.I64_extend_i32_s(ty*Cm)
xu=base.I64_extend_i32_s(Ch<<(uint(c1)%32))
Ke=base.I64_extend_i32_s(Ck)
Kf=base.I64_extend_i32_s(tx*tz)*rC+Ke*Ke+xt*xu+dZ*lM+fW*jP+X*Z
Kg=Kf+fX
Kh=jQ*xt+Y*Kd+d0*lM+fW*dZ+Z*lL+Kg>>(uint(fY)%64)
Ki=Kh+lN
Kj=Y*lL+X*Kd+xt*fV+jQ*lM+fW*xu+Z*dZ+Ki>>(uint(lO)%64)
Kk=Kj+fX
alf=Kj-Kk&lP
*_u32(a,uint32(T)+8)=uint32(alf)
Kl=jP*rC+d0*dZ+X*fV+Y*xs+Z*rB+Kc>>(uint(fY)%64)
Km=Kl+lN
lQ=4261412864
alg=Kl-Km&lQ
*_u32(a,uint32(T)+28)=uint32(alg)
Kn=Y*xq+X*lL+fV*lM+fW*jQ+Z*d0+Kk>>(uint(fY)%64)
Ko=Kn+lN
alh=Kn-Ko&lQ
*_u32(a,uint32(T)+12)=uint32(alh)
Kp=base.I64_extend_i32_s(Cn)
Kq=fV*jP+d0*d0+dZ*jQ+X*xr+Y*rB+Z*Kp+Km>>(uint(lO)%64)
Kr=Kq+fX
ali=Kq-Kr&lP
*_u32(a,uint32(T)+32)=uint32(ali)
Ks= -67108864
Kt=J7-J8&Ks+Ko>>(uint(lO)%64)
Ku=Kt+fX
alj=J9-Ka&lQ+int64(uint64(Ku)>>(uint(fY)%64))
*_u32(a,uint32(T)+20)=uint32(alj)
alk=Kt-Ku&lP
*_u32(a,uint32(T)+16)=uint32(alk)
Kv=dZ*fV+rC*xu+jP*xs+X*rB+Y*Kp+Kr>>(uint(fY)%64)
Kw=Kv+lN
all=Kv-Kw&lQ
*_u32(a,uint32(T)+36)=uint32(all)
Kx=Kf-Kg&Ks+Kw>>(uint(lO)%64)*19
Ky=Kx+fX
alm=Kh-Ki&lQ+int64(uint64(Ky)>>(uint(fY)%64))
*_u32(a,uint32(T)+4)=uint32(alm)
aln=Kx-Ky&lP
*_u32(a,uint32(T))=uint32(aln)
U=b+96
V=b+144
Co= *_i32(a,uint32(V)+12)
c2=1
d1=base.I64_extend_i32_s(Co<<(uint(c2)%32))
xv=base.I64_extend_i32_s(Co)
Cp= *_i32(a,uint32(V)+16)
d2=base.I64_extend_i32_s(Cp)
Cq= *_i32(a,uint32(V)+8)
jR=base.I64_extend_i32_s(Cq<<(uint(c2)%32))
tB= *_i32(a,uint32(V)+20)
jS=base.I64_extend_i32_s(tB<<(uint(c2)%32))
Cr= *_i32(a,uint32(V)+4)
aa=base.I64_extend_i32_s(Cr<<(uint(c2)%32))
tC= *_i32(a,uint32(V)+24)
fZ=base.I64_extend_i32_s(tC)
Cs= *_i32(a,uint32(V))
ab=base.I64_extend_i32_s(Cs<<(uint(c2)%32))
Ct= *_i32(a,uint32(V)+32)
Cu=19
f0=base.I64_extend_i32_s(Ct*Cu)
rD=base.I64_extend_i32_s(Ct)
Cv= *_i32(a,uint32(V)+36)
tD=38
ac=base.I64_extend_i32_s(Cv*tD)
tE= *_i32(a,uint32(V)+28)
xw=base.I64_extend_i32_s(tE<<(uint(c2)%32))
rE=base.I64_extend_i32_s(tB)
lR=base.I64_extend_i32_s(Cq)
lS=base.I64_extend_i32_s(tE*tD)
xx=base.I64_extend_i32_s(tE)
Kz=aa*d1+lR*lR+ab*d2+lS*xx+f0*base.I64_extend_i32_s(tC<<(uint(c2)%32))+ac*jS
f1=33554432
KA=Kz+f1
f2=26
KB=aa*d2+jR*xv+rE*ab+f0*xw+ac*fZ+KA>>(uint(f2)%64)
lT=16777216
KC=KB+lT
lU=25
KD=d1*xv+d2*jR+jS*aa+fZ*ab+f0*rD+ac*xw+KC>>(uint(lU)%64)
KE=KD+f1
lV=4227858432
alo=KD-KE&lV
*_u32(a,uint32(U)+24)=uint32(alo)
KF=base.I64_extend_i32_s(Cr)
xy=base.I64_extend_i32_s(tC*Cu)
xz=base.I64_extend_i32_s(Cp<<(uint(c2)%32))
KG=base.I64_extend_i32_s(Cs)
KH=base.I64_extend_i32_s(tB*tD)*rE+KG*KG+xy*xz+d1*lS+f0*jR+aa*ac
KI=KH+f1
KJ=jS*xy+ab*KF+d2*lS+f0*d1+ac*lR+KI>>(uint(f2)%64)
KK=KJ+lT
KL=ab*lR+aa*KF+xy*fZ+jS*lS+f0*xz+ac*d1+KK>>(uint(lU)%64)
KM=KL+f1
alp=KL-KM&lV
*_u32(a,uint32(U)+8)=uint32(alp)
KN=jR*rE+d2*d1+aa*fZ+ab*xx+ac*rD+KE>>(uint(f2)%64)
KO=KN+lT
lW=4261412864
alq=KN-KO&lW
*_u32(a,uint32(U)+28)=uint32(alq)
KP=ab*xv+aa*lR+fZ*lS+f0*jS+ac*d2+KM>>(uint(f2)%64)
KQ=KP+lT
alr=KP-KQ&lW
*_u32(a,uint32(U)+12)=uint32(alr)
KR=base.I64_extend_i32_s(Cv)
KS=fZ*jR+d2*d2+d1*jS+aa*xw+ab*rD+ac*KR+KO>>(uint(lU)%64)
KT=KS+f1
als=KS-KT&lV
*_u32(a,uint32(U)+32)=uint32(als)
KU= -67108864
KV=Kz-KA&KU+KQ>>(uint(lU)%64)
KW=KV+f1
alt=KB-KC&lW+int64(uint64(KW)>>(uint(f2)%64))
*_u32(a,uint32(U)+20)=uint32(alt)
alu=KV-KW&lV
*_u32(a,uint32(U)+16)=uint32(alu)
KX=d1*fZ+rE*xz+jR*xx+aa*rD+ab*KR+KT>>(uint(f2)%64)
KY=KX+lT
alv=KX-KY&lW
*_u32(a,uint32(U)+36)=uint32(alv)
KZ=KH-KI&KU+KY>>(uint(lU)%64)*19
K0=KZ+f1
alw=KJ-KK&lW+int64(uint64(K0)>>(uint(f2)%64))
*_u32(a,uint32(U)+4)=uint32(alw)
alx=KZ-K0&lV
*_u32(a,uint32(U))=uint32(alx)
f=b+96
Cw= *_i32(a,uint32(f)+12)
c3=1
d3=base.I64_extend_i32_s(Cw<<(uint(c3)%32))
xA=base.I64_extend_i32_s(Cw)
Cx= *_i32(a,uint32(f)+16)
d4=base.I64_extend_i32_s(Cx)
Cy= *_i32(a,uint32(f)+8)
jT=base.I64_extend_i32_s(Cy<<(uint(c3)%32))
tF= *_i32(a,uint32(f)+20)
jU=base.I64_extend_i32_s(tF<<(uint(c3)%32))
Cz= *_i32(a,uint32(f)+4)
ad=base.I64_extend_i32_s(Cz<<(uint(c3)%32))
tG= *_i32(a,uint32(f)+24)
f3=base.I64_extend_i32_s(tG)
CA= *_i32(a,uint32(f))
ae=base.I64_extend_i32_s(CA<<(uint(c3)%32))
CB= *_i32(a,uint32(f)+32)
CC=19
f4=base.I64_extend_i32_s(CB*CC)
rF=base.I64_extend_i32_s(CB)
CD= *_i32(a,uint32(f)+36)
tH=38
af=base.I64_extend_i32_s(CD*tH)
tI= *_i32(a,uint32(f)+28)
xB=base.I64_extend_i32_s(tI<<(uint(c3)%32))
rG=base.I64_extend_i32_s(tF)
lX=base.I64_extend_i32_s(Cy)
lY=base.I64_extend_i32_s(tI*tH)
xC=base.I64_extend_i32_s(tI)
K1=ad*d3+lX*lX+ae*d4+lY*xC+f4*base.I64_extend_i32_s(tG<<(uint(c3)%32))+af*jU
f5=33554432
K2=K1+f5
f6=26
K3=ad*d4+jT*xA+rG*ae+f4*xB+af*f3+K2>>(uint(f6)%64)
lZ=16777216
K4=K3+lZ
l2=25
K5=d3*xA+d4*jT+jU*ad+f3*ae+f4*rF+af*xB+K4>>(uint(l2)%64)
K6=K5+f5
l3=4227858432
aly=K5-K6&l3
*_u32(a,uint32(f)+24)=uint32(aly)
K7=base.I64_extend_i32_s(Cz)
xD=base.I64_extend_i32_s(tG*CC)
xE=base.I64_extend_i32_s(Cx<<(uint(c3)%32))
K8=base.I64_extend_i32_s(CA)
K9=base.I64_extend_i32_s(tF*tH)*rG+K8*K8+xD*xE+d3*lY+f4*jT+ad*af
La=K9+f5
Lb=jU*xD+ae*K7+d4*lY+f4*d3+af*lX+La>>(uint(f6)%64)
Lc=Lb+lZ
Ld=ae*lX+ad*K7+xD*f3+jU*lY+f4*xE+af*d3+Lc>>(uint(l2)%64)
Le=Ld+f5
alz=Ld-Le&l3
*_u32(a,uint32(f)+8)=uint32(alz)
Lf=jT*rG+d4*d3+ad*f3+ae*xC+af*rF+K6>>(uint(f6)%64)
Lg=Lf+lZ
l4=4261412864
alA=Lf-Lg&l4
*_u32(a,uint32(f)+28)=uint32(alA)
Lh=ae*xA+ad*lX+f3*lY+f4*jU+af*d4+Le>>(uint(f6)%64)
Li=Lh+lZ
alB=Lh-Li&l4
*_u32(a,uint32(f)+12)=uint32(alB)
Lj=base.I64_extend_i32_s(CD)
Lk=f3*jT+d4*d4+d3*jU+ad*xB+ae*rF+af*Lj+Lg>>(uint(l2)%64)
Ll=Lk+f5
alC=Lk-Ll&l3
*_u32(a,uint32(f)+32)=uint32(alC)
Lm= -67108864
Ln=K1-K2&Lm+Li>>(uint(l2)%64)
Lo=Ln+f5
alD=K3-K4&l4+int64(uint64(Lo)>>(uint(f6)%64))
*_u32(a,uint32(f)+20)=uint32(alD)
alE=Ln-Lo&l3
*_u32(a,uint32(f)+16)=uint32(alE)
Lp=d3*f3+rG*xE+jT*xC+ad*rF+ae*Lj+Ll>>(uint(f6)%64)
Lq=Lp+lZ
alF=Lp-Lq&l4
*_u32(a,uint32(f)+36)=uint32(alF)
Lr=K9-La&Lm+Lq>>(uint(l2)%64)*19
Ls=Lr+f5
alG=Lb-Lc&l4+int64(uint64(Ls)>>(uint(f6)%64))
*_u32(a,uint32(f)+4)=uint32(alG)
alH=Lr-Ls&l3
*_u32(a,uint32(f))=uint32(alH)
tJ=b+96
Fn18302(m,tJ,l1,tJ)
a=m.M
J=b+144
Fn18302(m,J,J,tJ)
a=m.M
W=b+48
CE= *_i32(a,uint32(J)+12)
c4=1
d5=base.I64_extend_i32_s(CE<<(uint(c4)%32))
xF=base.I64_extend_i32_s(CE)
CF= *_i32(a,uint32(J)+16)
d6=base.I64_extend_i32_s(CF)
CG= *_i32(a,uint32(J)+8)
jV=base.I64_extend_i32_s(CG<<(uint(c4)%32))
tK= *_i32(a,uint32(J)+20)
jW=base.I64_extend_i32_s(tK<<(uint(c4)%32))
CH= *_i32(a,uint32(J)+4)
ag=base.I64_extend_i32_s(CH<<(uint(c4)%32))
tL= *_i32(a,uint32(J)+24)
f7=base.I64_extend_i32_s(tL)
CI= *_i32(a,uint32(J))
ah=base.I64_extend_i32_s(CI<<(uint(c4)%32))
CJ= *_i32(a,uint32(J)+32)
CK=19
f8=base.I64_extend_i32_s(CJ*CK)
rH=base.I64_extend_i32_s(CJ)
CL= *_i32(a,uint32(J)+36)
tM=38
ai=base.I64_extend_i32_s(CL*tM)
tN= *_i32(a,uint32(J)+28)
xG=base.I64_extend_i32_s(tN<<(uint(c4)%32))
rI=base.I64_extend_i32_s(tK)
l5=base.I64_extend_i32_s(CG)
l6=base.I64_extend_i32_s(tN*tM)
xH=base.I64_extend_i32_s(tN)
Lt=ag*d5+l5*l5+ah*d6+l6*xH+f8*base.I64_extend_i32_s(tL<<(uint(c4)%32))+ai*jW
f9=33554432
Lu=Lt+f9
ga=26
Lv=ag*d6+jV*xF+rI*ah+f8*xG+ai*f7+Lu>>(uint(ga)%64)
l7=16777216
Lw=Lv+l7
l8=25
Lx=d5*xF+d6*jV+jW*ag+f7*ah+f8*rH+ai*xG+Lw>>(uint(l8)%64)
Ly=Lx+f9
l9=4227858432
alI=Lx-Ly&l9
*_u32(a,uint32(W)+24)=uint32(alI)
Lz=base.I64_extend_i32_s(CH)
xI=base.I64_extend_i32_s(tL*CK)
xJ=base.I64_extend_i32_s(CF<<(uint(c4)%32))
LA=base.I64_extend_i32_s(CI)
LB=base.I64_extend_i32_s(tK*tM)*rI+LA*LA+xI*xJ+d5*l6+f8*jV+ag*ai
LC=LB+f9
LD=jW*xI+ah*Lz+d6*l6+f8*d5+ai*l5+LC>>(uint(ga)%64)
LE=LD+l7
LF=ah*l5+ag*Lz+xI*f7+jW*l6+f8*xJ+ai*d5+LE>>(uint(l8)%64)
LG=LF+f9
alJ=LF-LG&l9
*_u32(a,uint32(W)+8)=uint32(alJ)
LH=jV*rI+d6*d5+ag*f7+ah*xH+ai*rH+Ly>>(uint(ga)%64)
LI=LH+l7
ma=4261412864
alK=LH-LI&ma
*_u32(a,uint32(W)+28)=uint32(alK)
LJ=ah*xF+ag*l5+f7*l6+f8*jW+ai*d6+LG>>(uint(ga)%64)
LK=LJ+l7
alL=LJ-LK&ma
*_u32(a,uint32(W)+12)=uint32(alL)
LL=base.I64_extend_i32_s(CL)
LM=f7*jV+d6*d6+d5*jW+ag*xG+ah*rH+ai*LL+LI>>(uint(l8)%64)
LN=LM+f9
alM=LM-LN&l9
*_u32(a,uint32(W)+32)=uint32(alM)
LO= -67108864
LP=Lt-Lu&LO+LK>>(uint(l8)%64)
LQ=LP+f9
alN=Lv-Lw&ma+int64(uint64(LQ)>>(uint(ga)%64))
*_u32(a,uint32(W)+20)=uint32(alN)
alO=LP-LQ&l9
*_u32(a,uint32(W)+16)=uint32(alO)
LR=d5*f7+rI*xJ+jV*xH+ag*rH+ah*LL+LN>>(uint(ga)%64)
LS=LR+l7
alP=LR-LS&ma
*_u32(a,uint32(W)+36)=uint32(alP)
LT=LB-LC&LO+LS>>(uint(l8)%64)*19
LU=LT+f9
alQ=LD-LE&ma+int64(uint64(LU)>>(uint(ga)%64))
*_u32(a,uint32(W)+4)=uint32(alQ)
alR=LT-LU&l9
*_u32(a,uint32(W))=uint32(alR)
K=b+96
Q=b+48
Fn18302(m,K,K,Q)
a=m.M
CM= *_i32(a,uint32(K)+12)
c5=1
d7=base.I64_extend_i32_s(CM<<(uint(c5)%32))
xK=base.I64_extend_i32_s(CM)
CN= *_i32(a,uint32(K)+16)
d8=base.I64_extend_i32_s(CN)
CO= *_i32(a,uint32(K)+8)
jX=base.I64_extend_i32_s(CO<<(uint(c5)%32))
tO= *_i32(a,uint32(K)+20)
jY=base.I64_extend_i32_s(tO<<(uint(c5)%32))
CP= *_i32(a,uint32(K)+4)
aj=base.I64_extend_i32_s(CP<<(uint(c5)%32))
tP= *_i32(a,uint32(K)+24)
gb=base.I64_extend_i32_s(tP)
CQ= *_i32(a,uint32(K))
ak=base.I64_extend_i32_s(CQ<<(uint(c5)%32))
CR= *_i32(a,uint32(K)+32)
CS=19
gc=base.I64_extend_i32_s(CR*CS)
rJ=base.I64_extend_i32_s(CR)
CT= *_i32(a,uint32(K)+36)
tQ=38
al=base.I64_extend_i32_s(CT*tQ)
tR= *_i32(a,uint32(K)+28)
xL=base.I64_extend_i32_s(tR<<(uint(c5)%32))
rK=base.I64_extend_i32_s(tO)
mb=base.I64_extend_i32_s(CO)
mc=base.I64_extend_i32_s(tR*tQ)
xM=base.I64_extend_i32_s(tR)
LV=aj*d7+mb*mb+ak*d8+mc*xM+gc*base.I64_extend_i32_s(tP<<(uint(c5)%32))+al*jY
gd=33554432
LW=LV+gd
ge=26
LX=aj*d8+jX*xK+rK*ak+gc*xL+al*gb+LW>>(uint(ge)%64)
md=16777216
LY=LX+md
me=25
LZ=d7*xK+d8*jX+jY*aj+gb*ak+gc*rJ+al*xL+LY>>(uint(me)%64)
L0=LZ+gd
mf=4227858432
alS=LZ-L0&mf
*_u32(a,uint32(Q)+24)=uint32(alS)
L1=base.I64_extend_i32_s(CP)
xN=base.I64_extend_i32_s(tP*CS)
xO=base.I64_extend_i32_s(CN<<(uint(c5)%32))
L2=base.I64_extend_i32_s(CQ)
L3=base.I64_extend_i32_s(tO*tQ)*rK+L2*L2+xN*xO+d7*mc+gc*jX+aj*al
L4=L3+gd
L5=jY*xN+ak*L1+d8*mc+gc*d7+al*mb+L4>>(uint(ge)%64)
L6=L5+md
L7=ak*mb+aj*L1+xN*gb+jY*mc+gc*xO+al*d7+L6>>(uint(me)%64)
L8=L7+gd
alT=L7-L8&mf
*_u32(a,uint32(Q)+8)=uint32(alT)
L9=jX*rK+d8*d7+aj*gb+ak*xM+al*rJ+L0>>(uint(ge)%64)
Ma=L9+md
mg=4261412864
alU=L9-Ma&mg
*_u32(a,uint32(Q)+28)=uint32(alU)
Mb=ak*xK+aj*mb+gb*mc+gc*jY+al*d8+L8>>(uint(ge)%64)
Mc=Mb+md
alV=Mb-Mc&mg
*_u32(a,uint32(Q)+12)=uint32(alV)
Md=base.I64_extend_i32_s(CT)
Me=gb*jX+d8*d8+d7*jY+aj*xL+ak*rJ+al*Md+Ma>>(uint(me)%64)
Mf=Me+gd
alW=Me-Mf&mf
*_u32(a,uint32(Q)+32)=uint32(alW)
Mg= -67108864
Mh=LV-LW&Mg+Mc>>(uint(me)%64)
Mi=Mh+gd
alX=LX-LY&mg+int64(uint64(Mi)>>(uint(ge)%64))
*_u32(a,uint32(Q)+20)=uint32(alX)
alY=Mh-Mi&mf
*_u32(a,uint32(Q)+16)=uint32(alY)
Mj=d7*gb+rK*xO+jX*xM+aj*rJ+ak*Md+Mf>>(uint(ge)%64)
Mk=Mj+md
alZ=Mj-Mk&mg
*_u32(a,uint32(Q)+36)=uint32(alZ)
Ml=L3-L4&Mg+Mk>>(uint(me)%64)*19
Mm=Ml+gd
al0=L5-L6&mg+int64(uint64(Mm)>>(uint(ge)%64))
*_u32(a,uint32(Q)+4)=uint32(al0)
al1=Ml-Mm&mf
*_u32(a,uint32(Q))=uint32(al1)
g=b+48
CU= *_i32(a,uint32(g)+12)
c6=1
d9=base.I64_extend_i32_s(CU<<(uint(c6)%32))
xP=base.I64_extend_i32_s(CU)
CV= *_i32(a,uint32(g)+16)
ea=base.I64_extend_i32_s(CV)
CW= *_i32(a,uint32(g)+8)
jZ=base.I64_extend_i32_s(CW<<(uint(c6)%32))
tS= *_i32(a,uint32(g)+20)
j0=base.I64_extend_i32_s(tS<<(uint(c6)%32))
CX= *_i32(a,uint32(g)+4)
am=base.I64_extend_i32_s(CX<<(uint(c6)%32))
tT= *_i32(a,uint32(g)+24)
gf=base.I64_extend_i32_s(tT)
CY= *_i32(a,uint32(g))
an=base.I64_extend_i32_s(CY<<(uint(c6)%32))
CZ= *_i32(a,uint32(g)+32)
C0=19
gg=base.I64_extend_i32_s(CZ*C0)
rL=base.I64_extend_i32_s(CZ)
C1= *_i32(a,uint32(g)+36)
tU=38
ao=base.I64_extend_i32_s(C1*tU)
tV= *_i32(a,uint32(g)+28)
xQ=base.I64_extend_i32_s(tV<<(uint(c6)%32))
rM=base.I64_extend_i32_s(tS)
mh=base.I64_extend_i32_s(CW)
mi=base.I64_extend_i32_s(tV*tU)
xR=base.I64_extend_i32_s(tV)
Mn=am*d9+mh*mh+an*ea+mi*xR+gg*base.I64_extend_i32_s(tT<<(uint(c6)%32))+ao*j0
gh=33554432
Mo=Mn+gh
gi=26
Mp=am*ea+jZ*xP+rM*an+gg*xQ+ao*gf+Mo>>(uint(gi)%64)
mj=16777216
Mq=Mp+mj
mk=25
Mr=d9*xP+ea*jZ+j0*am+gf*an+gg*rL+ao*xQ+Mq>>(uint(mk)%64)
Ms=Mr+gh
ml=4227858432
al2=Mr-Ms&ml
*_u32(a,uint32(g)+24)=uint32(al2)
Mt=base.I64_extend_i32_s(CX)
xS=base.I64_extend_i32_s(tT*C0)
xT=base.I64_extend_i32_s(CV<<(uint(c6)%32))
Mu=base.I64_extend_i32_s(CY)
Mv=base.I64_extend_i32_s(tS*tU)*rM+Mu*Mu+xS*xT+d9*mi+gg*jZ+am*ao
Mw=Mv+gh
Mx=j0*xS+an*Mt+ea*mi+gg*d9+ao*mh+Mw>>(uint(gi)%64)
My=Mx+mj
Mz=an*mh+am*Mt+xS*gf+j0*mi+gg*xT+ao*d9+My>>(uint(mk)%64)
MA=Mz+gh
al3=Mz-MA&ml
*_u32(a,uint32(g)+8)=uint32(al3)
MB=jZ*rM+ea*d9+am*gf+an*xR+ao*rL+Ms>>(uint(gi)%64)
MC=MB+mj
mm=4261412864
al4=MB-MC&mm
*_u32(a,uint32(g)+28)=uint32(al4)
MD=an*xP+am*mh+gf*mi+gg*j0+ao*ea+MA>>(uint(gi)%64)
ME=MD+mj
al5=MD-ME&mm
*_u32(a,uint32(g)+12)=uint32(al5)
MF=base.I64_extend_i32_s(C1)
MG=gf*jZ+ea*ea+d9*j0+am*xQ+an*rL+ao*MF+MC>>(uint(mk)%64)
MH=MG+gh
al6=MG-MH&ml
*_u32(a,uint32(g)+32)=uint32(al6)
MI= -67108864
MJ=Mn-Mo&MI+ME>>(uint(mk)%64)
MK=MJ+gh
al7=Mp-Mq&mm+int64(uint64(MK)>>(uint(gi)%64))
*_u32(a,uint32(g)+20)=uint32(al7)
al8=MJ-MK&ml
*_u32(a,uint32(g)+16)=uint32(al8)
ML=d9*gf+rM*xT+jZ*xR+am*rL+an*MF+MH>>(uint(gi)%64)
MM=ML+mj
al9=ML-MM&mm
*_u32(a,uint32(g)+36)=uint32(al9)
MN=Mv-Mw&MI+MM>>(uint(mk)%64)*19
MO=MN+gh
ama=Mx-My&mm+int64(uint64(MO)>>(uint(gi)%64))
*_u32(a,uint32(g)+4)=uint32(ama)
amb=MN-MO&ml
*_u32(a,uint32(g))=uint32(amb)
h=b+48
C2= *_i32(a,uint32(h)+12)
c7=1
eb=base.I64_extend_i32_s(C2<<(uint(c7)%32))
xU=base.I64_extend_i32_s(C2)
C3= *_i32(a,uint32(h)+16)
ec=base.I64_extend_i32_s(C3)
C4= *_i32(a,uint32(h)+8)
j1=base.I64_extend_i32_s(C4<<(uint(c7)%32))
tW= *_i32(a,uint32(h)+20)
j2=base.I64_extend_i32_s(tW<<(uint(c7)%32))
C5= *_i32(a,uint32(h)+4)
ap=base.I64_extend_i32_s(C5<<(uint(c7)%32))
tX= *_i32(a,uint32(h)+24)
gj=base.I64_extend_i32_s(tX)
C6= *_i32(a,uint32(h))
aq=base.I64_extend_i32_s(C6<<(uint(c7)%32))
C7= *_i32(a,uint32(h)+32)
C8=19
gk=base.I64_extend_i32_s(C7*C8)
rN=base.I64_extend_i32_s(C7)
C9= *_i32(a,uint32(h)+36)
tY=38
ar=base.I64_extend_i32_s(C9*tY)
tZ= *_i32(a,uint32(h)+28)
xV=base.I64_extend_i32_s(tZ<<(uint(c7)%32))
rO=base.I64_extend_i32_s(tW)
mn=base.I64_extend_i32_s(C4)
mo=base.I64_extend_i32_s(tZ*tY)
xW=base.I64_extend_i32_s(tZ)
MP=ap*eb+mn*mn+aq*ec+mo*xW+gk*base.I64_extend_i32_s(tX<<(uint(c7)%32))+ar*j2
gl=33554432
MQ=MP+gl
gm=26
MR=ap*ec+j1*xU+rO*aq+gk*xV+ar*gj+MQ>>(uint(gm)%64)
mp=16777216
MS=MR+mp
mq=25
MT=eb*xU+ec*j1+j2*ap+gj*aq+gk*rN+ar*xV+MS>>(uint(mq)%64)
MU=MT+gl
mr=4227858432
amc=MT-MU&mr
*_u32(a,uint32(h)+24)=uint32(amc)
MV=base.I64_extend_i32_s(C5)
xX=base.I64_extend_i32_s(tX*C8)
xY=base.I64_extend_i32_s(C3<<(uint(c7)%32))
MW=base.I64_extend_i32_s(C6)
MX=base.I64_extend_i32_s(tW*tY)*rO+MW*MW+xX*xY+eb*mo+gk*j1+ap*ar
MY=MX+gl
MZ=j2*xX+aq*MV+ec*mo+gk*eb+ar*mn+MY>>(uint(gm)%64)
M0=MZ+mp
M1=aq*mn+ap*MV+xX*gj+j2*mo+gk*xY+ar*eb+M0>>(uint(mq)%64)
M2=M1+gl
amd=M1-M2&mr
*_u32(a,uint32(h)+8)=uint32(amd)
M3=j1*rO+ec*eb+ap*gj+aq*xW+ar*rN+MU>>(uint(gm)%64)
M4=M3+mp
ms=4261412864
ame=M3-M4&ms
*_u32(a,uint32(h)+28)=uint32(ame)
M5=aq*xU+ap*mn+gj*mo+gk*j2+ar*ec+M2>>(uint(gm)%64)
M6=M5+mp
amf=M5-M6&ms
*_u32(a,uint32(h)+12)=uint32(amf)
M7=base.I64_extend_i32_s(C9)
M8=gj*j1+ec*ec+eb*j2+ap*xV+aq*rN+ar*M7+M4>>(uint(mq)%64)
M9=M8+gl
amg=M8-M9&mr
*_u32(a,uint32(h)+32)=uint32(amg)
Na= -67108864
Nb=MP-MQ&Na+M6>>(uint(mq)%64)
Nc=Nb+gl
amh=MR-MS&ms+int64(uint64(Nc)>>(uint(gm)%64))
*_u32(a,uint32(h)+20)=uint32(amh)
ami=Nb-Nc&mr
*_u32(a,uint32(h)+16)=uint32(ami)
Nd=eb*gj+rO*xY+j1*xW+ap*rN+aq*M7+M9>>(uint(gm)%64)
Ne=Nd+mp
amj=Nd-Ne&ms
*_u32(a,uint32(h)+36)=uint32(amj)
Nf=MX-MY&Na+Ne>>(uint(mq)%64)*19
Ng=Nf+gl
amk=MZ-M0&ms+int64(uint64(Ng)>>(uint(gm)%64))
*_u32(a,uint32(h)+4)=uint32(amk)
aml=Nf-Ng&mr
*_u32(a,uint32(h))=uint32(aml)
i=b+48
Da= *_i32(a,uint32(i)+12)
c8=1
ed=base.I64_extend_i32_s(Da<<(uint(c8)%32))
xZ=base.I64_extend_i32_s(Da)
Db= *_i32(a,uint32(i)+16)
ee=base.I64_extend_i32_s(Db)
Dc= *_i32(a,uint32(i)+8)
j3=base.I64_extend_i32_s(Dc<<(uint(c8)%32))
t0= *_i32(a,uint32(i)+20)
j4=base.I64_extend_i32_s(t0<<(uint(c8)%32))
Dd= *_i32(a,uint32(i)+4)
as=base.I64_extend_i32_s(Dd<<(uint(c8)%32))
t1= *_i32(a,uint32(i)+24)
gn=base.I64_extend_i32_s(t1)
De= *_i32(a,uint32(i))
at=base.I64_extend_i32_s(De<<(uint(c8)%32))
Df= *_i32(a,uint32(i)+32)
Dg=19
gp=base.I64_extend_i32_s(Df*Dg)
rP=base.I64_extend_i32_s(Df)
Dh= *_i32(a,uint32(i)+36)
t2=38
au=base.I64_extend_i32_s(Dh*t2)
t3= *_i32(a,uint32(i)+28)
x0=base.I64_extend_i32_s(t3<<(uint(c8)%32))
rQ=base.I64_extend_i32_s(t0)
mt=base.I64_extend_i32_s(Dc)
mu=base.I64_extend_i32_s(t3*t2)
x1=base.I64_extend_i32_s(t3)
Nh=as*ed+mt*mt+at*ee+mu*x1+gp*base.I64_extend_i32_s(t1<<(uint(c8)%32))+au*j4
gq=33554432
Ni=Nh+gq
gr=26
Nj=as*ee+j3*xZ+rQ*at+gp*x0+au*gn+Ni>>(uint(gr)%64)
mv=16777216
Nk=Nj+mv
mw=25
Nl=ed*xZ+ee*j3+j4*as+gn*at+gp*rP+au*x0+Nk>>(uint(mw)%64)
Nm=Nl+gq
mx=4227858432
amm=Nl-Nm&mx
*_u32(a,uint32(i)+24)=uint32(amm)
Nn=base.I64_extend_i32_s(Dd)
x2=base.I64_extend_i32_s(t1*Dg)
x3=base.I64_extend_i32_s(Db<<(uint(c8)%32))
No=base.I64_extend_i32_s(De)
Np=base.I64_extend_i32_s(t0*t2)*rQ+No*No+x2*x3+ed*mu+gp*j3+as*au
Nq=Np+gq
Nr=j4*x2+at*Nn+ee*mu+gp*ed+au*mt+Nq>>(uint(gr)%64)
Ns=Nr+mv
Nt=at*mt+as*Nn+x2*gn+j4*mu+gp*x3+au*ed+Ns>>(uint(mw)%64)
Nu=Nt+gq
amn=Nt-Nu&mx
*_u32(a,uint32(i)+8)=uint32(amn)
Nv=j3*rQ+ee*ed+as*gn+at*x1+au*rP+Nm>>(uint(gr)%64)
Nw=Nv+mv
my=4261412864
amo=Nv-Nw&my
*_u32(a,uint32(i)+28)=uint32(amo)
Nx=at*xZ+as*mt+gn*mu+gp*j4+au*ee+Nu>>(uint(gr)%64)
Ny=Nx+mv
amp=Nx-Ny&my
*_u32(a,uint32(i)+12)=uint32(amp)
Nz=base.I64_extend_i32_s(Dh)
NA=gn*j3+ee*ee+ed*j4+as*x0+at*rP+au*Nz+Nw>>(uint(mw)%64)
NB=NA+gq
amq=NA-NB&mx
*_u32(a,uint32(i)+32)=uint32(amq)
NC= -67108864
ND=Nh-Ni&NC+Ny>>(uint(mw)%64)
NE=ND+gq
amr=Nj-Nk&my+int64(uint64(NE)>>(uint(gr)%64))
*_u32(a,uint32(i)+20)=uint32(amr)
ams=ND-NE&mx
*_u32(a,uint32(i)+16)=uint32(ams)
NF=ed*gn+rQ*x3+j3*x1+as*rP+at*Nz+NB>>(uint(gr)%64)
NG=NF+mv
amt=NF-NG&my
*_u32(a,uint32(i)+36)=uint32(amt)
NH=Np-Nq&NC+NG>>(uint(mw)%64)*19
NI=NH+gq
amu=Nr-Ns&my+int64(uint64(NI)>>(uint(gr)%64))
*_u32(a,uint32(i)+4)=uint32(amu)
amv=NH-NI&mx
*_u32(a,uint32(i))=uint32(amv)
j=b+48
Di= *_i32(a,uint32(j)+12)
c9=1
ef=base.I64_extend_i32_s(Di<<(uint(c9)%32))
x4=base.I64_extend_i32_s(Di)
Dj= *_i32(a,uint32(j)+16)
eg=base.I64_extend_i32_s(Dj)
Dk= *_i32(a,uint32(j)+8)
j5=base.I64_extend_i32_s(Dk<<(uint(c9)%32))
t4= *_i32(a,uint32(j)+20)
j6=base.I64_extend_i32_s(t4<<(uint(c9)%32))
Dl= *_i32(a,uint32(j)+4)
av=base.I64_extend_i32_s(Dl<<(uint(c9)%32))
t5= *_i32(a,uint32(j)+24)
gs=base.I64_extend_i32_s(t5)
Dm= *_i32(a,uint32(j))
aw=base.I64_extend_i32_s(Dm<<(uint(c9)%32))
Dn= *_i32(a,uint32(j)+32)
Do=19
gt=base.I64_extend_i32_s(Dn*Do)
rR=base.I64_extend_i32_s(Dn)
Dp= *_i32(a,uint32(j)+36)
t6=38
ax=base.I64_extend_i32_s(Dp*t6)
t7= *_i32(a,uint32(j)+28)
x5=base.I64_extend_i32_s(t7<<(uint(c9)%32))
rS=base.I64_extend_i32_s(t4)
mz=base.I64_extend_i32_s(Dk)
mA=base.I64_extend_i32_s(t7*t6)
x6=base.I64_extend_i32_s(t7)
NJ=av*ef+mz*mz+aw*eg+mA*x6+gt*base.I64_extend_i32_s(t5<<(uint(c9)%32))+ax*j6
gu=33554432
NK=NJ+gu
gv=26
NL=av*eg+j5*x4+rS*aw+gt*x5+ax*gs+NK>>(uint(gv)%64)
mB=16777216
NM=NL+mB
mC=25
NN=ef*x4+eg*j5+j6*av+gs*aw+gt*rR+ax*x5+NM>>(uint(mC)%64)
NO=NN+gu
mD=4227858432
amw=NN-NO&mD
*_u32(a,uint32(j)+24)=uint32(amw)
NP=base.I64_extend_i32_s(Dl)
x7=base.I64_extend_i32_s(t5*Do)
x8=base.I64_extend_i32_s(Dj<<(uint(c9)%32))
NQ=base.I64_extend_i32_s(Dm)
NR=base.I64_extend_i32_s(t4*t6)*rS+NQ*NQ+x7*x8+ef*mA+gt*j5+av*ax
NS=NR+gu
NT=j6*x7+aw*NP+eg*mA+gt*ef+ax*mz+NS>>(uint(gv)%64)
NU=NT+mB
NV=aw*mz+av*NP+x7*gs+j6*mA+gt*x8+ax*ef+NU>>(uint(mC)%64)
NW=NV+gu
amx=NV-NW&mD
*_u32(a,uint32(j)+8)=uint32(amx)
NX=j5*rS+eg*ef+av*gs+aw*x6+ax*rR+NO>>(uint(gv)%64)
NY=NX+mB
mE=4261412864
amy=NX-NY&mE
*_u32(a,uint32(j)+28)=uint32(amy)
NZ=aw*x4+av*mz+gs*mA+gt*j6+ax*eg+NW>>(uint(gv)%64)
N0=NZ+mB
amz=NZ-N0&mE
*_u32(a,uint32(j)+12)=uint32(amz)
N1=base.I64_extend_i32_s(Dp)
N2=gs*j5+eg*eg+ef*j6+av*x5+aw*rR+ax*N1+NY>>(uint(mC)%64)
N3=N2+gu
amA=N2-N3&mD
*_u32(a,uint32(j)+32)=uint32(amA)
N4= -67108864
N5=NJ-NK&N4+N0>>(uint(mC)%64)
N6=N5+gu
amB=NL-NM&mE+int64(uint64(N6)>>(uint(gv)%64))
*_u32(a,uint32(j)+20)=uint32(amB)
amC=N5-N6&mD
*_u32(a,uint32(j)+16)=uint32(amC)
N7=ef*gs+rS*x8+j5*x6+av*rR+aw*N1+N3>>(uint(gv)%64)
N8=N7+mB
amD=N7-N8&mE
*_u32(a,uint32(j)+36)=uint32(amD)
N9=NR-NS&N4+N8>>(uint(mC)%64)*19
Oa=N9+gu
amE=NT-NU&mE+int64(uint64(Oa)>>(uint(gv)%64))
*_u32(a,uint32(j)+4)=uint32(amE)
amF=N9-Oa&mD
*_u32(a,uint32(j))=uint32(amF)
L=b+96
R=b+48
Fn18302(m,L,R,L)
a=m.M
Dq= *_i32(a,uint32(L)+12)
da=1
eh=base.I64_extend_i32_s(Dq<<(uint(da)%32))
x9=base.I64_extend_i32_s(Dq)
Dr= *_i32(a,uint32(L)+16)
ei=base.I64_extend_i32_s(Dr)
Ds= *_i32(a,uint32(L)+8)
j7=base.I64_extend_i32_s(Ds<<(uint(da)%32))
t8= *_i32(a,uint32(L)+20)
j8=base.I64_extend_i32_s(t8<<(uint(da)%32))
Dt= *_i32(a,uint32(L)+4)
ay=base.I64_extend_i32_s(Dt<<(uint(da)%32))
t9= *_i32(a,uint32(L)+24)
gw=base.I64_extend_i32_s(t9)
Du= *_i32(a,uint32(L))
az=base.I64_extend_i32_s(Du<<(uint(da)%32))
Dv= *_i32(a,uint32(L)+32)
Dw=19
gx=base.I64_extend_i32_s(Dv*Dw)
rT=base.I64_extend_i32_s(Dv)
Dx= *_i32(a,uint32(L)+36)
ua=38
aA=base.I64_extend_i32_s(Dx*ua)
ub= *_i32(a,uint32(L)+28)
ya=base.I64_extend_i32_s(ub<<(uint(da)%32))
rU=base.I64_extend_i32_s(t8)
mF=base.I64_extend_i32_s(Ds)
mG=base.I64_extend_i32_s(ub*ua)
yb=base.I64_extend_i32_s(ub)
Ob=ay*eh+mF*mF+az*ei+mG*yb+gx*base.I64_extend_i32_s(t9<<(uint(da)%32))+aA*j8
gy=33554432
Oc=Ob+gy
gz=26
Od=ay*ei+j7*x9+rU*az+gx*ya+aA*gw+Oc>>(uint(gz)%64)
mH=16777216
Oe=Od+mH
mI=25
Of=eh*x9+ei*j7+j8*ay+gw*az+gx*rT+aA*ya+Oe>>(uint(mI)%64)
Og=Of+gy
mJ=4227858432
amG=Of-Og&mJ
*_u32(a,uint32(R)+24)=uint32(amG)
Oh=base.I64_extend_i32_s(Dt)
yc=base.I64_extend_i32_s(t9*Dw)
yd=base.I64_extend_i32_s(Dr<<(uint(da)%32))
Oi=base.I64_extend_i32_s(Du)
Oj=base.I64_extend_i32_s(t8*ua)*rU+Oi*Oi+yc*yd+eh*mG+gx*j7+ay*aA
Ok=Oj+gy
Ol=j8*yc+az*Oh+ei*mG+gx*eh+aA*mF+Ok>>(uint(gz)%64)
Om=Ol+mH
On=az*mF+ay*Oh+yc*gw+j8*mG+gx*yd+aA*eh+Om>>(uint(mI)%64)
Oo=On+gy
amH=On-Oo&mJ
*_u32(a,uint32(R)+8)=uint32(amH)
Op=j7*rU+ei*eh+ay*gw+az*yb+aA*rT+Og>>(uint(gz)%64)
Oq=Op+mH
mK=4261412864
amI=Op-Oq&mK
*_u32(a,uint32(R)+28)=uint32(amI)
Or=az*x9+ay*mF+gw*mG+gx*j8+aA*ei+Oo>>(uint(gz)%64)
Os=Or+mH
amJ=Or-Os&mK
*_u32(a,uint32(R)+12)=uint32(amJ)
Ot=base.I64_extend_i32_s(Dx)
Ou=gw*j7+ei*ei+eh*j8+ay*ya+az*rT+aA*Ot+Oq>>(uint(mI)%64)
Ov=Ou+gy
amK=Ou-Ov&mJ
*_u32(a,uint32(R)+32)=uint32(amK)
Ow= -67108864
Ox=Ob-Oc&Ow+Os>>(uint(mI)%64)
Oy=Ox+gy
amL=Od-Oe&mK+int64(uint64(Oy)>>(uint(gz)%64))
*_u32(a,uint32(R)+20)=uint32(amL)
amM=Ox-Oy&mJ
*_u32(a,uint32(R)+16)=uint32(amM)
Oz=eh*gw+rU*yd+j7*yb+ay*rT+az*Ot+Ov>>(uint(gz)%64)
OA=Oz+mH
amN=Oz-OA&mK
*_u32(a,uint32(R)+36)=uint32(amN)
OB=Oj-Ok&Ow+OA>>(uint(mI)%64)*19
OC=OB+gy
amO=Ol-Om&mK+int64(uint64(OC)>>(uint(gz)%64))
*_u32(a,uint32(R)+4)=uint32(amO)
amP=OB-OC&mJ
*_u32(a,uint32(R))=uint32(amP)
k=b+48
Dy= *_i32(a,uint32(k)+12)
db=1
ej=base.I64_extend_i32_s(Dy<<(uint(db)%32))
ye=base.I64_extend_i32_s(Dy)
Dz= *_i32(a,uint32(k)+16)
ek=base.I64_extend_i32_s(Dz)
DA= *_i32(a,uint32(k)+8)
j9=base.I64_extend_i32_s(DA<<(uint(db)%32))
uc= *_i32(a,uint32(k)+20)
ka=base.I64_extend_i32_s(uc<<(uint(db)%32))
DB= *_i32(a,uint32(k)+4)
aB=base.I64_extend_i32_s(DB<<(uint(db)%32))
ud= *_i32(a,uint32(k)+24)
gA=base.I64_extend_i32_s(ud)
DC= *_i32(a,uint32(k))
aC=base.I64_extend_i32_s(DC<<(uint(db)%32))
DD= *_i32(a,uint32(k)+32)
DE=19
gB=base.I64_extend_i32_s(DD*DE)
rV=base.I64_extend_i32_s(DD)
DF= *_i32(a,uint32(k)+36)
ue=38
aD=base.I64_extend_i32_s(DF*ue)
uf= *_i32(a,uint32(k)+28)
yf=base.I64_extend_i32_s(uf<<(uint(db)%32))
rW=base.I64_extend_i32_s(uc)
mL=base.I64_extend_i32_s(DA)
mM=base.I64_extend_i32_s(uf*ue)
yg=base.I64_extend_i32_s(uf)
OD=aB*ej+mL*mL+aC*ek+mM*yg+gB*base.I64_extend_i32_s(ud<<(uint(db)%32))+aD*ka
gC=33554432
OE=OD+gC
gD=26
OF=aB*ek+j9*ye+rW*aC+gB*yf+aD*gA+OE>>(uint(gD)%64)
mN=16777216
OG=OF+mN
mO=25
OH=ej*ye+ek*j9+ka*aB+gA*aC+gB*rV+aD*yf+OG>>(uint(mO)%64)
OI=OH+gC
mP=4227858432
amQ=OH-OI&mP
*_u32(a,uint32(k)+24)=uint32(amQ)
OJ=base.I64_extend_i32_s(DB)
yh=base.I64_extend_i32_s(ud*DE)
yi=base.I64_extend_i32_s(Dz<<(uint(db)%32))
OK=base.I64_extend_i32_s(DC)
OL=base.I64_extend_i32_s(uc*ue)*rW+OK*OK+yh*yi+ej*mM+gB*j9+aB*aD
OM=OL+gC
ON=ka*yh+aC*OJ+ek*mM+gB*ej+aD*mL+OM>>(uint(gD)%64)
OO=ON+mN
OP=aC*mL+aB*OJ+yh*gA+ka*mM+gB*yi+aD*ej+OO>>(uint(mO)%64)
OQ=OP+gC
amR=OP-OQ&mP
*_u32(a,uint32(k)+8)=uint32(amR)
OR=j9*rW+ek*ej+aB*gA+aC*yg+aD*rV+OI>>(uint(gD)%64)
OS=OR+mN
mQ=4261412864
amS=OR-OS&mQ
*_u32(a,uint32(k)+28)=uint32(amS)
OT=aC*ye+aB*mL+gA*mM+gB*ka+aD*ek+OQ>>(uint(gD)%64)
OU=OT+mN
amT=OT-OU&mQ
*_u32(a,uint32(k)+12)=uint32(amT)
OV=base.I64_extend_i32_s(DF)
OW=gA*j9+ek*ek+ej*ka+aB*yf+aC*rV+aD*OV+OS>>(uint(mO)%64)
OX=OW+gC
amU=OW-OX&mP
*_u32(a,uint32(k)+32)=uint32(amU)
OY= -67108864
OZ=OD-OE&OY+OU>>(uint(mO)%64)
O0=OZ+gC
amV=OF-OG&mQ+int64(uint64(O0)>>(uint(gD)%64))
*_u32(a,uint32(k)+20)=uint32(amV)
amW=OZ-O0&mP
*_u32(a,uint32(k)+16)=uint32(amW)
O1=ej*gA+rW*yi+j9*yg+aB*rV+aC*OV+OX>>(uint(gD)%64)
O2=O1+mN
amX=O1-O2&mQ
*_u32(a,uint32(k)+36)=uint32(amX)
O3=OL-OM&OY+O2>>(uint(mO)%64)*19
O4=O3+gC
amY=ON-OO&mQ+int64(uint64(O4)>>(uint(gD)%64))
*_u32(a,uint32(k)+4)=uint32(amY)
amZ=O3-O4&mP
*_u32(a,uint32(k))=uint32(amZ)
l=b+48
DG= *_i32(a,uint32(l)+12)
dc=1
el=base.I64_extend_i32_s(DG<<(uint(dc)%32))
yj=base.I64_extend_i32_s(DG)
DH= *_i32(a,uint32(l)+16)
em=base.I64_extend_i32_s(DH)
DI= *_i32(a,uint32(l)+8)
kb=base.I64_extend_i32_s(DI<<(uint(dc)%32))
ug= *_i32(a,uint32(l)+20)
kc=base.I64_extend_i32_s(ug<<(uint(dc)%32))
DJ= *_i32(a,uint32(l)+4)
aE=base.I64_extend_i32_s(DJ<<(uint(dc)%32))
uh= *_i32(a,uint32(l)+24)
gE=base.I64_extend_i32_s(uh)
DK= *_i32(a,uint32(l))
aF=base.I64_extend_i32_s(DK<<(uint(dc)%32))
DL= *_i32(a,uint32(l)+32)
DM=19
gF=base.I64_extend_i32_s(DL*DM)
rX=base.I64_extend_i32_s(DL)
DN= *_i32(a,uint32(l)+36)
ui=38
aG=base.I64_extend_i32_s(DN*ui)
uj= *_i32(a,uint32(l)+28)
yk=base.I64_extend_i32_s(uj<<(uint(dc)%32))
rY=base.I64_extend_i32_s(ug)
mR=base.I64_extend_i32_s(DI)
mS=base.I64_extend_i32_s(uj*ui)
yl=base.I64_extend_i32_s(uj)
O5=aE*el+mR*mR+aF*em+mS*yl+gF*base.I64_extend_i32_s(uh<<(uint(dc)%32))+aG*kc
gG=33554432
O6=O5+gG
gH=26
O7=aE*em+kb*yj+rY*aF+gF*yk+aG*gE+O6>>(uint(gH)%64)
mT=16777216
O8=O7+mT
mU=25
O9=el*yj+em*kb+kc*aE+gE*aF+gF*rX+aG*yk+O8>>(uint(mU)%64)
Pa=O9+gG
mV=4227858432
am0=O9-Pa&mV
*_u32(a,uint32(l)+24)=uint32(am0)
Pb=base.I64_extend_i32_s(DJ)
ym=base.I64_extend_i32_s(uh*DM)
yn=base.I64_extend_i32_s(DH<<(uint(dc)%32))
Pc=base.I64_extend_i32_s(DK)
Pd=base.I64_extend_i32_s(ug*ui)*rY+Pc*Pc+ym*yn+el*mS+gF*kb+aE*aG
Pe=Pd+gG
Pf=kc*ym+aF*Pb+em*mS+gF*el+aG*mR+Pe>>(uint(gH)%64)
Pg=Pf+mT
Ph=aF*mR+aE*Pb+ym*gE+kc*mS+gF*yn+aG*el+Pg>>(uint(mU)%64)
Pi=Ph+gG
am1=Ph-Pi&mV
*_u32(a,uint32(l)+8)=uint32(am1)
Pj=kb*rY+em*el+aE*gE+aF*yl+aG*rX+Pa>>(uint(gH)%64)
Pk=Pj+mT
mW=4261412864
am2=Pj-Pk&mW
*_u32(a,uint32(l)+28)=uint32(am2)
Pl=aF*yj+aE*mR+gE*mS+gF*kc+aG*em+Pi>>(uint(gH)%64)
Pm=Pl+mT
am3=Pl-Pm&mW
*_u32(a,uint32(l)+12)=uint32(am3)
Pn=base.I64_extend_i32_s(DN)
Po=gE*kb+em*em+el*kc+aE*yk+aF*rX+aG*Pn+Pk>>(uint(mU)%64)
Pp=Po+gG
am4=Po-Pp&mV
*_u32(a,uint32(l)+32)=uint32(am4)
Pq= -67108864
Pr=O5-O6&Pq+Pm>>(uint(mU)%64)
Ps=Pr+gG
am5=O7-O8&mW+int64(uint64(Ps)>>(uint(gH)%64))
*_u32(a,uint32(l)+20)=uint32(am5)
am6=Pr-Ps&mV
*_u32(a,uint32(l)+16)=uint32(am6)
Pt=el*gE+rY*yn+kb*yl+aE*rX+aF*Pn+Pp>>(uint(gH)%64)
Pu=Pt+mT
am7=Pt-Pu&mW
*_u32(a,uint32(l)+36)=uint32(am7)
Pv=Pd-Pe&Pq+Pu>>(uint(mU)%64)*19
Pw=Pv+gG
am8=Pf-Pg&mW+int64(uint64(Pw)>>(uint(gH)%64))
*_u32(a,uint32(l)+4)=uint32(am8)
am9=Pv-Pw&mV
*_u32(a,uint32(l))=uint32(am9)
n=b+48
DO= *_i32(a,uint32(n)+12)
dd=1
en=base.I64_extend_i32_s(DO<<(uint(dd)%32))
yo=base.I64_extend_i32_s(DO)
DP= *_i32(a,uint32(n)+16)
eo=base.I64_extend_i32_s(DP)
DQ= *_i32(a,uint32(n)+8)
kd=base.I64_extend_i32_s(DQ<<(uint(dd)%32))
uk= *_i32(a,uint32(n)+20)
ke=base.I64_extend_i32_s(uk<<(uint(dd)%32))
DR= *_i32(a,uint32(n)+4)
aH=base.I64_extend_i32_s(DR<<(uint(dd)%32))
ul= *_i32(a,uint32(n)+24)
gI=base.I64_extend_i32_s(ul)
DS= *_i32(a,uint32(n))
aI=base.I64_extend_i32_s(DS<<(uint(dd)%32))
DT= *_i32(a,uint32(n)+32)
DU=19
gJ=base.I64_extend_i32_s(DT*DU)
rZ=base.I64_extend_i32_s(DT)
DV= *_i32(a,uint32(n)+36)
um=38
aJ=base.I64_extend_i32_s(DV*um)
un= *_i32(a,uint32(n)+28)
yp=base.I64_extend_i32_s(un<<(uint(dd)%32))
r0=base.I64_extend_i32_s(uk)
mX=base.I64_extend_i32_s(DQ)
mY=base.I64_extend_i32_s(un*um)
yq=base.I64_extend_i32_s(un)
Px=aH*en+mX*mX+aI*eo+mY*yq+gJ*base.I64_extend_i32_s(ul<<(uint(dd)%32))+aJ*ke
gK=33554432
Py=Px+gK
gL=26
Pz=aH*eo+kd*yo+r0*aI+gJ*yp+aJ*gI+Py>>(uint(gL)%64)
mZ=16777216
PA=Pz+mZ
m0=25
PB=en*yo+eo*kd+ke*aH+gI*aI+gJ*rZ+aJ*yp+PA>>(uint(m0)%64)
PC=PB+gK
m1=4227858432
ana=PB-PC&m1
*_u32(a,uint32(n)+24)=uint32(ana)
PD=base.I64_extend_i32_s(DR)
yr=base.I64_extend_i32_s(ul*DU)
ys=base.I64_extend_i32_s(DP<<(uint(dd)%32))
PE=base.I64_extend_i32_s(DS)
PF=base.I64_extend_i32_s(uk*um)*r0+PE*PE+yr*ys+en*mY+gJ*kd+aH*aJ
PG=PF+gK
PH=ke*yr+aI*PD+eo*mY+gJ*en+aJ*mX+PG>>(uint(gL)%64)
PI=PH+mZ
PJ=aI*mX+aH*PD+yr*gI+ke*mY+gJ*ys+aJ*en+PI>>(uint(m0)%64)
PK=PJ+gK
anb=PJ-PK&m1
*_u32(a,uint32(n)+8)=uint32(anb)
PL=kd*r0+eo*en+aH*gI+aI*yq+aJ*rZ+PC>>(uint(gL)%64)
PM=PL+mZ
m2=4261412864
anc=PL-PM&m2
*_u32(a,uint32(n)+28)=uint32(anc)
PN=aI*yo+aH*mX+gI*mY+gJ*ke+aJ*eo+PK>>(uint(gL)%64)
PO=PN+mZ
and=PN-PO&m2
*_u32(a,uint32(n)+12)=uint32(and)
PP=base.I64_extend_i32_s(DV)
PQ=gI*kd+eo*eo+en*ke+aH*yp+aI*rZ+aJ*PP+PM>>(uint(m0)%64)
PR=PQ+gK
ane=PQ-PR&m1
*_u32(a,uint32(n)+32)=uint32(ane)
PS= -67108864
PT=Px-Py&PS+PO>>(uint(m0)%64)
PU=PT+gK
anf=Pz-PA&m2+int64(uint64(PU)>>(uint(gL)%64))
*_u32(a,uint32(n)+20)=uint32(anf)
ang=PT-PU&m1
*_u32(a,uint32(n)+16)=uint32(ang)
PV=en*gI+r0*ys+kd*yq+aH*rZ+aI*PP+PR>>(uint(gL)%64)
PW=PV+mZ
anh=PV-PW&m2
*_u32(a,uint32(n)+36)=uint32(anh)
PX=PF-PG&PS+PW>>(uint(m0)%64)*19
PY=PX+gK
ani=PH-PI&m2+int64(uint64(PY)>>(uint(gL)%64))
*_u32(a,uint32(n)+4)=uint32(ani)
anj=PX-PY&m1
*_u32(a,uint32(n))=uint32(anj)
o=b+48
DW= *_i32(a,uint32(o)+12)
de=1
ep=base.I64_extend_i32_s(DW<<(uint(de)%32))
yt=base.I64_extend_i32_s(DW)
DX= *_i32(a,uint32(o)+16)
eq=base.I64_extend_i32_s(DX)
DY= *_i32(a,uint32(o)+8)
kf=base.I64_extend_i32_s(DY<<(uint(de)%32))
uo= *_i32(a,uint32(o)+20)
kg=base.I64_extend_i32_s(uo<<(uint(de)%32))
DZ= *_i32(a,uint32(o)+4)
aK=base.I64_extend_i32_s(DZ<<(uint(de)%32))
up= *_i32(a,uint32(o)+24)
gM=base.I64_extend_i32_s(up)
D0= *_i32(a,uint32(o))
aL=base.I64_extend_i32_s(D0<<(uint(de)%32))
D1= *_i32(a,uint32(o)+32)
D2=19
gN=base.I64_extend_i32_s(D1*D2)
r1=base.I64_extend_i32_s(D1)
D3= *_i32(a,uint32(o)+36)
uq=38
aM=base.I64_extend_i32_s(D3*uq)
ur= *_i32(a,uint32(o)+28)
yu=base.I64_extend_i32_s(ur<<(uint(de)%32))
r2=base.I64_extend_i32_s(uo)
m3=base.I64_extend_i32_s(DY)
m4=base.I64_extend_i32_s(ur*uq)
yv=base.I64_extend_i32_s(ur)
PZ=aK*ep+m3*m3+aL*eq+m4*yv+gN*base.I64_extend_i32_s(up<<(uint(de)%32))+aM*kg
gO=33554432
P0=PZ+gO
gP=26
P1=aK*eq+kf*yt+r2*aL+gN*yu+aM*gM+P0>>(uint(gP)%64)
m5=16777216
P2=P1+m5
m6=25
P3=ep*yt+eq*kf+kg*aK+gM*aL+gN*r1+aM*yu+P2>>(uint(m6)%64)
P4=P3+gO
m7=4227858432
ank=P3-P4&m7
*_u32(a,uint32(o)+24)=uint32(ank)
P5=base.I64_extend_i32_s(DZ)
yw=base.I64_extend_i32_s(up*D2)
yx=base.I64_extend_i32_s(DX<<(uint(de)%32))
P6=base.I64_extend_i32_s(D0)
P7=base.I64_extend_i32_s(uo*uq)*r2+P6*P6+yw*yx+ep*m4+gN*kf+aK*aM
P8=P7+gO
P9=kg*yw+aL*P5+eq*m4+gN*ep+aM*m3+P8>>(uint(gP)%64)
Qa=P9+m5
Qb=aL*m3+aK*P5+yw*gM+kg*m4+gN*yx+aM*ep+Qa>>(uint(m6)%64)
Qc=Qb+gO
anl=Qb-Qc&m7
*_u32(a,uint32(o)+8)=uint32(anl)
Qd=kf*r2+eq*ep+aK*gM+aL*yv+aM*r1+P4>>(uint(gP)%64)
Qe=Qd+m5
m8=4261412864
anm=Qd-Qe&m8
*_u32(a,uint32(o)+28)=uint32(anm)
Qf=aL*yt+aK*m3+gM*m4+gN*kg+aM*eq+Qc>>(uint(gP)%64)
Qg=Qf+m5
ann=Qf-Qg&m8
*_u32(a,uint32(o)+12)=uint32(ann)
Qh=base.I64_extend_i32_s(D3)
Qi=gM*kf+eq*eq+ep*kg+aK*yu+aL*r1+aM*Qh+Qe>>(uint(m6)%64)
Qj=Qi+gO
ano=Qi-Qj&m7
*_u32(a,uint32(o)+32)=uint32(ano)
Qk= -67108864
Ql=PZ-P0&Qk+Qg>>(uint(m6)%64)
Qm=Ql+gO
anp=P1-P2&m8+int64(uint64(Qm)>>(uint(gP)%64))
*_u32(a,uint32(o)+20)=uint32(anp)
anq=Ql-Qm&m7
*_u32(a,uint32(o)+16)=uint32(anq)
Qn=ep*gM+r2*yx+kf*yv+aK*r1+aL*Qh+Qj>>(uint(gP)%64)
Qo=Qn+m5
anr=Qn-Qo&m8
*_u32(a,uint32(o)+36)=uint32(anr)
Qp=P7-P8&Qk+Qo>>(uint(m6)%64)*19
Qq=Qp+gO
ans=P9-Qa&m8+int64(uint64(Qq)>>(uint(gP)%64))
*_u32(a,uint32(o)+4)=uint32(ans)
ant=Qp-Qq&m7
*_u32(a,uint32(o))=uint32(ant)
p=b+48
D4= *_i32(a,uint32(p)+12)
df=1
er=base.I64_extend_i32_s(D4<<(uint(df)%32))
yy=base.I64_extend_i32_s(D4)
D5= *_i32(a,uint32(p)+16)
es=base.I64_extend_i32_s(D5)
D6= *_i32(a,uint32(p)+8)
kh=base.I64_extend_i32_s(D6<<(uint(df)%32))
us= *_i32(a,uint32(p)+20)
ki=base.I64_extend_i32_s(us<<(uint(df)%32))
D7= *_i32(a,uint32(p)+4)
aN=base.I64_extend_i32_s(D7<<(uint(df)%32))
ut= *_i32(a,uint32(p)+24)
gQ=base.I64_extend_i32_s(ut)
D8= *_i32(a,uint32(p))
aO=base.I64_extend_i32_s(D8<<(uint(df)%32))
D9= *_i32(a,uint32(p)+32)
Ea=19
gR=base.I64_extend_i32_s(D9*Ea)
r3=base.I64_extend_i32_s(D9)
Eb= *_i32(a,uint32(p)+36)
uu=38
aP=base.I64_extend_i32_s(Eb*uu)
uv= *_i32(a,uint32(p)+28)
yz=base.I64_extend_i32_s(uv<<(uint(df)%32))
r4=base.I64_extend_i32_s(us)
m9=base.I64_extend_i32_s(D6)
na=base.I64_extend_i32_s(uv*uu)
yA=base.I64_extend_i32_s(uv)
Qr=aN*er+m9*m9+aO*es+na*yA+gR*base.I64_extend_i32_s(ut<<(uint(df)%32))+aP*ki
gS=33554432
Qs=Qr+gS
gT=26
Qt=aN*es+kh*yy+r4*aO+gR*yz+aP*gQ+Qs>>(uint(gT)%64)
nb=16777216
Qu=Qt+nb
nc=25
Qv=er*yy+es*kh+ki*aN+gQ*aO+gR*r3+aP*yz+Qu>>(uint(nc)%64)
Qw=Qv+gS
nd=4227858432
anu=Qv-Qw&nd
*_u32(a,uint32(p)+24)=uint32(anu)
Qx=base.I64_extend_i32_s(D7)
yB=base.I64_extend_i32_s(ut*Ea)
yC=base.I64_extend_i32_s(D5<<(uint(df)%32))
Qy=base.I64_extend_i32_s(D8)
Qz=base.I64_extend_i32_s(us*uu)*r4+Qy*Qy+yB*yC+er*na+gR*kh+aN*aP
QA=Qz+gS
QB=ki*yB+aO*Qx+es*na+gR*er+aP*m9+QA>>(uint(gT)%64)
QC=QB+nb
QD=aO*m9+aN*Qx+yB*gQ+ki*na+gR*yC+aP*er+QC>>(uint(nc)%64)
QE=QD+gS
anv=QD-QE&nd
*_u32(a,uint32(p)+8)=uint32(anv)
QF=kh*r4+es*er+aN*gQ+aO*yA+aP*r3+Qw>>(uint(gT)%64)
QG=QF+nb
ne=4261412864
anw=QF-QG&ne
*_u32(a,uint32(p)+28)=uint32(anw)
QH=aO*yy+aN*m9+gQ*na+gR*ki+aP*es+QE>>(uint(gT)%64)
QI=QH+nb
anx=QH-QI&ne
*_u32(a,uint32(p)+12)=uint32(anx)
QJ=base.I64_extend_i32_s(Eb)
QK=gQ*kh+es*es+er*ki+aN*yz+aO*r3+aP*QJ+QG>>(uint(nc)%64)
QL=QK+gS
anz=QK-QL&nd
*_u32(a,uint32(p)+32)=uint32(anz)
QM= -67108864
QN=Qr-Qs&QM+QI>>(uint(nc)%64)
QO=QN+gS
anA=Qt-Qu&ne+int64(uint64(QO)>>(uint(gT)%64))
*_u32(a,uint32(p)+20)=uint32(anA)
anB=QN-QO&nd
*_u32(a,uint32(p)+16)=uint32(anB)
QP=er*gQ+r4*yC+kh*yA+aN*r3+aO*QJ+QL>>(uint(gT)%64)
QQ=QP+nb
anC=QP-QQ&ne
*_u32(a,uint32(p)+36)=uint32(anC)
QR=Qz-QA&QM+QQ>>(uint(nc)%64)*19
QS=QR+gS
anD=QB-QC&ne+int64(uint64(QS)>>(uint(gT)%64))
*_u32(a,uint32(p)+4)=uint32(anD)
anE=QR-QS&nd
*_u32(a,uint32(p))=uint32(anE)
q=b+48
Ec= *_i32(a,uint32(q)+12)
dg=1
et=base.I64_extend_i32_s(Ec<<(uint(dg)%32))
yD=base.I64_extend_i32_s(Ec)
Ed= *_i32(a,uint32(q)+16)
eu=base.I64_extend_i32_s(Ed)
Ee= *_i32(a,uint32(q)+8)
kj=base.I64_extend_i32_s(Ee<<(uint(dg)%32))
uw= *_i32(a,uint32(q)+20)
kk=base.I64_extend_i32_s(uw<<(uint(dg)%32))
Ef= *_i32(a,uint32(q)+4)
aQ=base.I64_extend_i32_s(Ef<<(uint(dg)%32))
ux= *_i32(a,uint32(q)+24)
gU=base.I64_extend_i32_s(ux)
Eg= *_i32(a,uint32(q))
aR=base.I64_extend_i32_s(Eg<<(uint(dg)%32))
Eh= *_i32(a,uint32(q)+32)
Ei=19
gV=base.I64_extend_i32_s(Eh*Ei)
r5=base.I64_extend_i32_s(Eh)
Ej= *_i32(a,uint32(q)+36)
uy=38
aS=base.I64_extend_i32_s(Ej*uy)
uz= *_i32(a,uint32(q)+28)
yE=base.I64_extend_i32_s(uz<<(uint(dg)%32))
r6=base.I64_extend_i32_s(uw)
nf=base.I64_extend_i32_s(Ee)
ng=base.I64_extend_i32_s(uz*uy)
yF=base.I64_extend_i32_s(uz)
QT=aQ*et+nf*nf+aR*eu+ng*yF+gV*base.I64_extend_i32_s(ux<<(uint(dg)%32))+aS*kk
gW=33554432
QU=QT+gW
gX=26
QV=aQ*eu+kj*yD+r6*aR+gV*yE+aS*gU+QU>>(uint(gX)%64)
nh=16777216
QW=QV+nh
ni=25
QX=et*yD+eu*kj+kk*aQ+gU*aR+gV*r5+aS*yE+QW>>(uint(ni)%64)
QY=QX+gW
nj=4227858432
anF=QX-QY&nj
*_u32(a,uint32(q)+24)=uint32(anF)
QZ=base.I64_extend_i32_s(Ef)
yG=base.I64_extend_i32_s(ux*Ei)
yH=base.I64_extend_i32_s(Ed<<(uint(dg)%32))
Q0=base.I64_extend_i32_s(Eg)
Q1=base.I64_extend_i32_s(uw*uy)*r6+Q0*Q0+yG*yH+et*ng+gV*kj+aQ*aS
Q2=Q1+gW
Q3=kk*yG+aR*QZ+eu*ng+gV*et+aS*nf+Q2>>(uint(gX)%64)
Q4=Q3+nh
Q5=aR*nf+aQ*QZ+yG*gU+kk*ng+gV*yH+aS*et+Q4>>(uint(ni)%64)
Q6=Q5+gW
anG=Q5-Q6&nj
*_u32(a,uint32(q)+8)=uint32(anG)
Q7=kj*r6+eu*et+aQ*gU+aR*yF+aS*r5+QY>>(uint(gX)%64)
Q8=Q7+nh
nk=4261412864
anH=Q7-Q8&nk
*_u32(a,uint32(q)+28)=uint32(anH)
Q9=aR*yD+aQ*nf+gU*ng+gV*kk+aS*eu+Q6>>(uint(gX)%64)
Ra=Q9+nh
anI=Q9-Ra&nk
*_u32(a,uint32(q)+12)=uint32(anI)
Rb=base.I64_extend_i32_s(Ej)
Rc=gU*kj+eu*eu+et*kk+aQ*yE+aR*r5+aS*Rb+Q8>>(uint(ni)%64)
Rd=Rc+gW
anJ=Rc-Rd&nj
*_u32(a,uint32(q)+32)=uint32(anJ)
Re= -67108864
Rf=QT-QU&Re+Ra>>(uint(ni)%64)
Rg=Rf+gW
anK=QV-QW&nk+int64(uint64(Rg)>>(uint(gX)%64))
*_u32(a,uint32(q)+20)=uint32(anK)
anL=Rf-Rg&nj
*_u32(a,uint32(q)+16)=uint32(anL)
Rh=et*gU+r6*yH+kj*yF+aQ*r5+aR*Rb+Rd>>(uint(gX)%64)
Ri=Rh+nh
anM=Rh-Ri&nk
*_u32(a,uint32(q)+36)=uint32(anM)
Rj=Q1-Q2&Re+Ri>>(uint(ni)%64)*19
Rk=Rj+gW
anN=Q3-Q4&nk+int64(uint64(Rk)>>(uint(gX)%64))
*_u32(a,uint32(q)+4)=uint32(anN)
anO=Rj-Rk&nj
*_u32(a,uint32(q))=uint32(anO)
r=b+48
Ek= *_i32(a,uint32(r)+12)
dh=1
ev=base.I64_extend_i32_s(Ek<<(uint(dh)%32))
yI=base.I64_extend_i32_s(Ek)
El= *_i32(a,uint32(r)+16)
ew=base.I64_extend_i32_s(El)
Em= *_i32(a,uint32(r)+8)
kl=base.I64_extend_i32_s(Em<<(uint(dh)%32))
uA= *_i32(a,uint32(r)+20)
km=base.I64_extend_i32_s(uA<<(uint(dh)%32))
En= *_i32(a,uint32(r)+4)
aT=base.I64_extend_i32_s(En<<(uint(dh)%32))
uB= *_i32(a,uint32(r)+24)
gY=base.I64_extend_i32_s(uB)
Eo= *_i32(a,uint32(r))
aU=base.I64_extend_i32_s(Eo<<(uint(dh)%32))
Ep= *_i32(a,uint32(r)+32)
Eq=19
gZ=base.I64_extend_i32_s(Ep*Eq)
r7=base.I64_extend_i32_s(Ep)
Er= *_i32(a,uint32(r)+36)
uC=38
aV=base.I64_extend_i32_s(Er*uC)
uD= *_i32(a,uint32(r)+28)
yJ=base.I64_extend_i32_s(uD<<(uint(dh)%32))
r8=base.I64_extend_i32_s(uA)
nl=base.I64_extend_i32_s(Em)
nm=base.I64_extend_i32_s(uD*uC)
yK=base.I64_extend_i32_s(uD)
Rl=aT*ev+nl*nl+aU*ew+nm*yK+gZ*base.I64_extend_i32_s(uB<<(uint(dh)%32))+aV*km
g0=33554432
Rm=Rl+g0
g1=26
Rn=aT*ew+kl*yI+r8*aU+gZ*yJ+aV*gY+Rm>>(uint(g1)%64)
nn=16777216
Ro=Rn+nn
no=25
Rp=ev*yI+ew*kl+km*aT+gY*aU+gZ*r7+aV*yJ+Ro>>(uint(no)%64)
Rq=Rp+g0
np=4227858432
anP=Rp-Rq&np
*_u32(a,uint32(r)+24)=uint32(anP)
Rr=base.I64_extend_i32_s(En)
yL=base.I64_extend_i32_s(uB*Eq)
yM=base.I64_extend_i32_s(El<<(uint(dh)%32))
Rs=base.I64_extend_i32_s(Eo)
Rt=base.I64_extend_i32_s(uA*uC)*r8+Rs*Rs+yL*yM+ev*nm+gZ*kl+aT*aV
Ru=Rt+g0
Rv=km*yL+aU*Rr+ew*nm+gZ*ev+aV*nl+Ru>>(uint(g1)%64)
Rw=Rv+nn
Rx=aU*nl+aT*Rr+yL*gY+km*nm+gZ*yM+aV*ev+Rw>>(uint(no)%64)
Ry=Rx+g0
anQ=Rx-Ry&np
*_u32(a,uint32(r)+8)=uint32(anQ)
Rz=kl*r8+ew*ev+aT*gY+aU*yK+aV*r7+Rq>>(uint(g1)%64)
RA=Rz+nn
nq=4261412864
anR=Rz-RA&nq
*_u32(a,uint32(r)+28)=uint32(anR)
RB=aU*yI+aT*nl+gY*nm+gZ*km+aV*ew+Ry>>(uint(g1)%64)
RC=RB+nn
anS=RB-RC&nq
*_u32(a,uint32(r)+12)=uint32(anS)
RD=base.I64_extend_i32_s(Er)
RE=gY*kl+ew*ew+ev*km+aT*yJ+aU*r7+aV*RD+RA>>(uint(no)%64)
RF=RE+g0
anT=RE-RF&np
*_u32(a,uint32(r)+32)=uint32(anT)
RG= -67108864
RH=Rl-Rm&RG+RC>>(uint(no)%64)
RI=RH+g0
anU=Rn-Ro&nq+int64(uint64(RI)>>(uint(g1)%64))
*_u32(a,uint32(r)+20)=uint32(anU)
anV=RH-RI&np
*_u32(a,uint32(r)+16)=uint32(anV)
RJ=ev*gY+r8*yM+kl*yK+aT*r7+aU*RD+RF>>(uint(g1)%64)
RK=RJ+nn
anW=RJ-RK&nq
*_u32(a,uint32(r)+36)=uint32(anW)
RL=Rt-Ru&RG+RK>>(uint(no)%64)*19
RM=RL+g0
anX=Rv-Rw&nq+int64(uint64(RM)>>(uint(g1)%64))
*_u32(a,uint32(r)+4)=uint32(anX)
anY=RL-RM&np
*_u32(a,uint32(r))=uint32(anY)
s=b+48
Es= *_i32(a,uint32(s)+12)
di=1
ex=base.I64_extend_i32_s(Es<<(uint(di)%32))
yN=base.I64_extend_i32_s(Es)
Et= *_i32(a,uint32(s)+16)
ey=base.I64_extend_i32_s(Et)
Eu= *_i32(a,uint32(s)+8)
kn=base.I64_extend_i32_s(Eu<<(uint(di)%32))
uE= *_i32(a,uint32(s)+20)
ko=base.I64_extend_i32_s(uE<<(uint(di)%32))
Ev= *_i32(a,uint32(s)+4)
aW=base.I64_extend_i32_s(Ev<<(uint(di)%32))
uF= *_i32(a,uint32(s)+24)
g2=base.I64_extend_i32_s(uF)
Ew= *_i32(a,uint32(s))
aX=base.I64_extend_i32_s(Ew<<(uint(di)%32))
Ex= *_i32(a,uint32(s)+32)
Ey=19
g3=base.I64_extend_i32_s(Ex*Ey)
r9=base.I64_extend_i32_s(Ex)
Ez= *_i32(a,uint32(s)+36)
uG=38
aY=base.I64_extend_i32_s(Ez*uG)
uH= *_i32(a,uint32(s)+28)
yO=base.I64_extend_i32_s(uH<<(uint(di)%32))
sa=base.I64_extend_i32_s(uE)
nr=base.I64_extend_i32_s(Eu)
ns=base.I64_extend_i32_s(uH*uG)
yP=base.I64_extend_i32_s(uH)
RN=aW*ex+nr*nr+aX*ey+ns*yP+g3*base.I64_extend_i32_s(uF<<(uint(di)%32))+aY*ko
g4=33554432
RO=RN+g4
g5=26
RP=aW*ey+kn*yN+sa*aX+g3*yO+aY*g2+RO>>(uint(g5)%64)
nt=16777216
RQ=RP+nt
nu=25
RR=ex*yN+ey*kn+ko*aW+g2*aX+g3*r9+aY*yO+RQ>>(uint(nu)%64)
RS=RR+g4
nv=4227858432
anZ=RR-RS&nv
*_u32(a,uint32(s)+24)=uint32(anZ)
RT=base.I64_extend_i32_s(Ev)
yQ=base.I64_extend_i32_s(uF*Ey)
yR=base.I64_extend_i32_s(Et<<(uint(di)%32))
RU=base.I64_extend_i32_s(Ew)
RV=base.I64_extend_i32_s(uE*uG)*sa+RU*RU+yQ*yR+ex*ns+g3*kn+aW*aY
RW=RV+g4
RX=ko*yQ+aX*RT+ey*ns+g3*ex+aY*nr+RW>>(uint(g5)%64)
RY=RX+nt
RZ=aX*nr+aW*RT+yQ*g2+ko*ns+g3*yR+aY*ex+RY>>(uint(nu)%64)
R0=RZ+g4
an0=RZ-R0&nv
*_u32(a,uint32(s)+8)=uint32(an0)
R1=kn*sa+ey*ex+aW*g2+aX*yP+aY*r9+RS>>(uint(g5)%64)
R2=R1+nt
nw=4261412864
an1=R1-R2&nw
*_u32(a,uint32(s)+28)=uint32(an1)
R3=aX*yN+aW*nr+g2*ns+g3*ko+aY*ey+R0>>(uint(g5)%64)
R4=R3+nt
an2=R3-R4&nw
*_u32(a,uint32(s)+12)=uint32(an2)
R5=base.I64_extend_i32_s(Ez)
R6=g2*kn+ey*ey+ex*ko+aW*yO+aX*r9+aY*R5+R2>>(uint(nu)%64)
R7=R6+g4
an3=R6-R7&nv
*_u32(a,uint32(s)+32)=uint32(an3)
R8= -67108864
R9=RN-RO&R8+R4>>(uint(nu)%64)
Sa=R9+g4
an4=RP-RQ&nw+int64(uint64(Sa)>>(uint(g5)%64))
*_u32(a,uint32(s)+20)=uint32(an4)
an5=R9-Sa&nv
*_u32(a,uint32(s)+16)=uint32(an5)
Sb=ex*g2+sa*yR+kn*yP+aW*r9+aX*R5+R7>>(uint(g5)%64)
Sc=Sb+nt
an6=Sb-Sc&nw
*_u32(a,uint32(s)+36)=uint32(an6)
Sd=RV-RW&R8+Sc>>(uint(nu)%64)*19
Se=Sd+g4
an7=RX-RY&nw+int64(uint64(Se)>>(uint(g5)%64))
*_u32(a,uint32(s)+4)=uint32(an7)
an8=Sd-Se&nv
*_u32(a,uint32(s))=uint32(an8)
t=b+48
EA= *_i32(a,uint32(t)+12)
dj=1
ez=base.I64_extend_i32_s(EA<<(uint(dj)%32))
yS=base.I64_extend_i32_s(EA)
EB= *_i32(a,uint32(t)+16)
eA=base.I64_extend_i32_s(EB)
EC= *_i32(a,uint32(t)+8)
kp=base.I64_extend_i32_s(EC<<(uint(dj)%32))
uI= *_i32(a,uint32(t)+20)
kq=base.I64_extend_i32_s(uI<<(uint(dj)%32))
ED= *_i32(a,uint32(t)+4)
aZ=base.I64_extend_i32_s(ED<<(uint(dj)%32))
uJ= *_i32(a,uint32(t)+24)
g6=base.I64_extend_i32_s(uJ)
EE= *_i32(a,uint32(t))
a0=base.I64_extend_i32_s(EE<<(uint(dj)%32))
EF= *_i32(a,uint32(t)+32)
EG=19
g7=base.I64_extend_i32_s(EF*EG)
sb=base.I64_extend_i32_s(EF)
EH= *_i32(a,uint32(t)+36)
uK=38
a1=base.I64_extend_i32_s(EH*uK)
uL= *_i32(a,uint32(t)+28)
yT=base.I64_extend_i32_s(uL<<(uint(dj)%32))
sc=base.I64_extend_i32_s(uI)
nx=base.I64_extend_i32_s(EC)
ny=base.I64_extend_i32_s(uL*uK)
yU=base.I64_extend_i32_s(uL)
Sf=aZ*ez+nx*nx+a0*eA+ny*yU+g7*base.I64_extend_i32_s(uJ<<(uint(dj)%32))+a1*kq
g8=33554432
Sg=Sf+g8
g9=26
Sh=aZ*eA+kp*yS+sc*a0+g7*yT+a1*g6+Sg>>(uint(g9)%64)
nz=16777216
Si=Sh+nz
nA=25
Sj=ez*yS+eA*kp+kq*aZ+g6*a0+g7*sb+a1*yT+Si>>(uint(nA)%64)
Sk=Sj+g8
nB=4227858432
an9=Sj-Sk&nB
*_u32(a,uint32(t)+24)=uint32(an9)
Sl=base.I64_extend_i32_s(ED)
yV=base.I64_extend_i32_s(uJ*EG)
yW=base.I64_extend_i32_s(EB<<(uint(dj)%32))
Sm=base.I64_extend_i32_s(EE)
Sn=base.I64_extend_i32_s(uI*uK)*sc+Sm*Sm+yV*yW+ez*ny+g7*kp+aZ*a1
So=Sn+g8
Sp=kq*yV+a0*Sl+eA*ny+g7*ez+a1*nx+So>>(uint(g9)%64)
Sq=Sp+nz
Sr=a0*nx+aZ*Sl+yV*g6+kq*ny+g7*yW+a1*ez+Sq>>(uint(nA)%64)
Ss=Sr+g8
aoa=Sr-Ss&nB
*_u32(a,uint32(t)+8)=uint32(aoa)
St=kp*sc+eA*ez+aZ*g6+a0*yU+a1*sb+Sk>>(uint(g9)%64)
Su=St+nz
nC=4261412864
aob=St-Su&nC
*_u32(a,uint32(t)+28)=uint32(aob)
Sv=a0*yS+aZ*nx+g6*ny+g7*kq+a1*eA+Ss>>(uint(g9)%64)
Sw=Sv+nz
aoc=Sv-Sw&nC
*_u32(a,uint32(t)+12)=uint32(aoc)
Sx=base.I64_extend_i32_s(EH)
Sy=g6*kp+eA*eA+ez*kq+aZ*yT+a0*sb+a1*Sx+Su>>(uint(nA)%64)
Sz=Sy+g8
aod=Sy-Sz&nB
*_u32(a,uint32(t)+32)=uint32(aod)
SA= -67108864
SB=Sf-Sg&SA+Sw>>(uint(nA)%64)
SC=SB+g8
aoe=Sh-Si&nC+int64(uint64(SC)>>(uint(g9)%64))
*_u32(a,uint32(t)+20)=uint32(aoe)
aof=SB-SC&nB
*_u32(a,uint32(t)+16)=uint32(aof)
SD=ez*g6+sc*yW+kp*yU+aZ*sb+a0*Sx+Sz>>(uint(g9)%64)
SE=SD+nz
aog=SD-SE&nC
*_u32(a,uint32(t)+36)=uint32(aog)
SF=Sn-So&SA+SE>>(uint(nA)%64)*19
SG=SF+g8
aoh=Sp-Sq&nC+int64(uint64(SG)>>(uint(g9)%64))
*_u32(a,uint32(t)+4)=uint32(aoh)
aoi=SF-SG&nB
*_u32(a,uint32(t))=uint32(aoi)
N=b+48
Fn18302(m,N,N,b+96)
a=m.M
EI= *_i32(a,uint32(N)+12)
dk=1
eB=base.I64_extend_i32_s(EI<<(uint(dk)%32))
yX=base.I64_extend_i32_s(EI)
EJ= *_i32(a,uint32(N)+16)
eC=base.I64_extend_i32_s(EJ)
EK= *_i32(a,uint32(N)+8)
kr=base.I64_extend_i32_s(EK<<(uint(dk)%32))
uM= *_i32(a,uint32(N)+20)
ks=base.I64_extend_i32_s(uM<<(uint(dk)%32))
EL= *_i32(a,uint32(N)+4)
a2=base.I64_extend_i32_s(EL<<(uint(dk)%32))
uN= *_i32(a,uint32(N)+24)
ha=base.I64_extend_i32_s(uN)
EM= *_i32(a,uint32(N))
a3=base.I64_extend_i32_s(EM<<(uint(dk)%32))
EN= *_i32(a,uint32(N)+32)
EO=19
hb=base.I64_extend_i32_s(EN*EO)
sd=base.I64_extend_i32_s(EN)
EP= *_i32(a,uint32(N)+36)
uO=38
a4=base.I64_extend_i32_s(EP*uO)
uP= *_i32(a,uint32(N)+28)
yY=base.I64_extend_i32_s(uP<<(uint(dk)%32))
se=base.I64_extend_i32_s(uM)
nD=base.I64_extend_i32_s(EK)
nE=base.I64_extend_i32_s(uP*uO)
yZ=base.I64_extend_i32_s(uP)
SH=a2*eB+nD*nD+a3*eC+nE*yZ+hb*base.I64_extend_i32_s(uN<<(uint(dk)%32))+a4*ks
hc=33554432
SI=SH+hc
hd=26
SJ=a2*eC+kr*yX+se*a3+hb*yY+a4*ha+SI>>(uint(hd)%64)
nF=16777216
SK=SJ+nF
nG=25
SL=eB*yX+eC*kr+ks*a2+ha*a3+hb*sd+a4*yY+SK>>(uint(nG)%64)
SM=SL+hc
nH=4227858432
aoj=SL-SM&nH
*_u32(a,uint32(b)+24)=uint32(aoj)
SN=base.I64_extend_i32_s(EL)
y0=base.I64_extend_i32_s(uN*EO)
y1=base.I64_extend_i32_s(EJ<<(uint(dk)%32))
SO=base.I64_extend_i32_s(EM)
SP=base.I64_extend_i32_s(uM*uO)*se+SO*SO+y0*y1+eB*nE+hb*kr+a2*a4
SQ=SP+hc
SR=ks*y0+a3*SN+eC*nE+hb*eB+a4*nD+SQ>>(uint(hd)%64)
SS=SR+nF
ST=a3*nD+a2*SN+y0*ha+ks*nE+hb*y1+a4*eB+SS>>(uint(nG)%64)
SU=ST+hc
aok=ST-SU&nH
*_u32(a,uint32(b)+8)=uint32(aok)
SV=kr*se+eC*eB+a2*ha+a3*yZ+a4*sd+SM>>(uint(hd)%64)
SW=SV+nF
nI=4261412864
aol=SV-SW&nI
*_u32(a,uint32(b)+28)=uint32(aol)
SX=a3*yX+a2*nD+ha*nE+hb*ks+a4*eC+SU>>(uint(hd)%64)
SY=SX+nF
aom=SX-SY&nI
*_u32(a,uint32(b)+12)=uint32(aom)
SZ=base.I64_extend_i32_s(EP)
S0=ha*kr+eC*eC+eB*ks+a2*yY+a3*sd+a4*SZ+SW>>(uint(nG)%64)
S1=S0+hc
aon=S0-S1&nH
*_u32(a,uint32(b)+32)=uint32(aon)
S2= -67108864
S3=SH-SI&S2+SY>>(uint(nG)%64)
S4=S3+hc
aoo=SJ-SK&nI+int64(uint64(S4)>>(uint(hd)%64))
*_u32(a,uint32(b)+20)=uint32(aoo)
aop=S3-S4&nH
*_u32(a,uint32(b)+16)=uint32(aop)
S5=eB*ha+se*y1+kr*yZ+a2*sd+a3*SZ+S1>>(uint(hd)%64)
S6=S5+nF
aoq=S5-S6&nI
*_u32(a,uint32(b)+36)=uint32(aoq)
S7=SP-SQ&S2+S6>>(uint(nG)%64)*19
S8=S7+hc
aor=SR-SS&nI+int64(uint64(S8)>>(uint(hd)%64))
*_u32(a,uint32(b)+4)=uint32(aor)
aos=S7-S8&nH
*_u32(a,uint32(b))=uint32(aos)
EQ= *_i32(a,uint32(b)+12)
dl=1
eD=base.I64_extend_i32_s(EQ<<(uint(dl)%32))
y2=base.I64_extend_i32_s(EQ)
ER= *_i32(a,uint32(b)+16)
eE=base.I64_extend_i32_s(ER)
ES= *_i32(a,uint32(b)+8)
kt=base.I64_extend_i32_s(ES<<(uint(dl)%32))
uQ= *_i32(a,uint32(b)+20)
ku=base.I64_extend_i32_s(uQ<<(uint(dl)%32))
ET= *_i32(a,uint32(b)+4)
a5=base.I64_extend_i32_s(ET<<(uint(dl)%32))
uR= *_i32(a,uint32(b)+24)
he=base.I64_extend_i32_s(uR)
EU= *_i32(a,uint32(b))
a6=base.I64_extend_i32_s(EU<<(uint(dl)%32))
EV= *_i32(a,uint32(b)+32)
EW=19
hf=base.I64_extend_i32_s(EV*EW)
sf=base.I64_extend_i32_s(EV)
EX= *_i32(a,uint32(b)+36)
uS=38
a7=base.I64_extend_i32_s(EX*uS)
uT= *_i32(a,uint32(b)+28)
y3=base.I64_extend_i32_s(uT<<(uint(dl)%32))
sg=base.I64_extend_i32_s(uQ)
nJ=base.I64_extend_i32_s(ES)
nK=base.I64_extend_i32_s(uT*uS)
y4=base.I64_extend_i32_s(uT)
S9=a5*eD+nJ*nJ+a6*eE+nK*y4+hf*base.I64_extend_i32_s(uR<<(uint(dl)%32))+a7*ku
hg=33554432
Ta=S9+hg
hh=26
Tb=a5*eE+kt*y2+sg*a6+hf*y3+a7*he+Ta>>(uint(hh)%64)
nL=16777216
Tc=Tb+nL
nM=25
Td=eD*y2+eE*kt+ku*a5+he*a6+hf*sf+a7*y3+Tc>>(uint(nM)%64)
Te=Td+hg
nN=4227858432
aot=Td-Te&nN
*_u32(a,uint32(b)+24)=uint32(aot)
Tf=base.I64_extend_i32_s(ET)
y5=base.I64_extend_i32_s(uR*EW)
y6=base.I64_extend_i32_s(ER<<(uint(dl)%32))
Tg=base.I64_extend_i32_s(EU)
Th=base.I64_extend_i32_s(uQ*uS)*sg+Tg*Tg+y5*y6+eD*nK+hf*kt+a5*a7
Ti=Th+hg
Tj=ku*y5+a6*Tf+eE*nK+hf*eD+a7*nJ+Ti>>(uint(hh)%64)
Tk=Tj+nL
Tl=a6*nJ+a5*Tf+y5*he+ku*nK+hf*y6+a7*eD+Tk>>(uint(nM)%64)
Tm=Tl+hg
aou=Tl-Tm&nN
*_u32(a,uint32(b)+8)=uint32(aou)
Tn=kt*sg+eE*eD+a5*he+a6*y4+a7*sf+Te>>(uint(hh)%64)
To=Tn+nL
nO=4261412864
aov=Tn-To&nO
*_u32(a,uint32(b)+28)=uint32(aov)
Tp=a6*y2+a5*nJ+he*nK+hf*ku+a7*eE+Tm>>(uint(hh)%64)
Tq=Tp+nL
aow=Tp-Tq&nO
*_u32(a,uint32(b)+12)=uint32(aow)
Tr=base.I64_extend_i32_s(EX)
Ts=he*kt+eE*eE+eD*ku+a5*y3+a6*sf+a7*Tr+To>>(uint(nM)%64)
Tt=Ts+hg
aox=Ts-Tt&nN
*_u32(a,uint32(b)+32)=uint32(aox)
Tu= -67108864
Tv=S9-Ta&Tu+Tq>>(uint(nM)%64)
Tw=Tv+hg
aoy=Tb-Tc&nO+int64(uint64(Tw)>>(uint(hh)%64))
*_u32(a,uint32(b)+20)=uint32(aoy)
aoz=Tv-Tw&nN
*_u32(a,uint32(b)+16)=uint32(aoz)
Tx=eD*he+sg*y6+kt*y4+a5*sf+a6*Tr+Tt>>(uint(hh)%64)
Ty=Tx+nL
aoA=Tx-Ty&nO
*_u32(a,uint32(b)+36)=uint32(aoA)
Tz=Th-Ti&Tu+Ty>>(uint(nM)%64)*19
TA=Tz+hg
aoB=Tj-Tk&nO+int64(uint64(TA)>>(uint(hh)%64))
*_u32(a,uint32(b)+4)=uint32(aoB)
aoC=Tz-TA&nN
*_u32(a,uint32(b))=uint32(aoC)
EY= *_i32(a,uint32(b)+12)
dm=1
eF=base.I64_extend_i32_s(EY<<(uint(dm)%32))
y7=base.I64_extend_i32_s(EY)
EZ= *_i32(a,uint32(b)+16)
eG=base.I64_extend_i32_s(EZ)
E0= *_i32(a,uint32(b)+8)
kv=base.I64_extend_i32_s(E0<<(uint(dm)%32))
uU= *_i32(a,uint32(b)+20)
kw=base.I64_extend_i32_s(uU<<(uint(dm)%32))
E1= *_i32(a,uint32(b)+4)
a8=base.I64_extend_i32_s(E1<<(uint(dm)%32))
uV= *_i32(a,uint32(b)+24)
hi=base.I64_extend_i32_s(uV)
E2= *_i32(a,uint32(b))
a9=base.I64_extend_i32_s(E2<<(uint(dm)%32))
E3= *_i32(a,uint32(b)+32)
E4=19
hj=base.I64_extend_i32_s(E3*E4)
sh=base.I64_extend_i32_s(E3)
E5= *_i32(a,uint32(b)+36)
uW=38
ba=base.I64_extend_i32_s(E5*uW)
uX= *_i32(a,uint32(b)+28)
y8=base.I64_extend_i32_s(uX<<(uint(dm)%32))
si=base.I64_extend_i32_s(uU)
nP=base.I64_extend_i32_s(E0)
nQ=base.I64_extend_i32_s(uX*uW)
y9=base.I64_extend_i32_s(uX)
TB=a8*eF+nP*nP+a9*eG+nQ*y9+hj*base.I64_extend_i32_s(uV<<(uint(dm)%32))+ba*kw
hk=33554432
TC=TB+hk
hl=26
TD=a8*eG+kv*y7+si*a9+hj*y8+ba*hi+TC>>(uint(hl)%64)
nR=16777216
TE=TD+nR
nS=25
TF=eF*y7+eG*kv+kw*a8+hi*a9+hj*sh+ba*y8+TE>>(uint(nS)%64)
TG=TF+hk
nT=4227858432
aoD=TF-TG&nT
*_u32(a,uint32(b)+24)=uint32(aoD)
TH=base.I64_extend_i32_s(E1)
za=base.I64_extend_i32_s(uV*E4)
zb=base.I64_extend_i32_s(EZ<<(uint(dm)%32))
TI=base.I64_extend_i32_s(E2)
TJ=base.I64_extend_i32_s(uU*uW)*si+TI*TI+za*zb+eF*nQ+hj*kv+a8*ba
TK=TJ+hk
TL=kw*za+a9*TH+eG*nQ+hj*eF+ba*nP+TK>>(uint(hl)%64)
TM=TL+nR
TN=a9*nP+a8*TH+za*hi+kw*nQ+hj*zb+ba*eF+TM>>(uint(nS)%64)
TO=TN+hk
aoE=TN-TO&nT
*_u32(a,uint32(b)+8)=uint32(aoE)
TP=kv*si+eG*eF+a8*hi+a9*y9+ba*sh+TG>>(uint(hl)%64)
TQ=TP+nR
nU=4261412864
aoF=TP-TQ&nU
*_u32(a,uint32(b)+28)=uint32(aoF)
TR=a9*y7+a8*nP+hi*nQ+hj*kw+ba*eG+TO>>(uint(hl)%64)
TS=TR+nR
aoG=TR-TS&nU
*_u32(a,uint32(b)+12)=uint32(aoG)
TT=base.I64_extend_i32_s(E5)
TU=hi*kv+eG*eG+eF*kw+a8*y8+a9*sh+ba*TT+TQ>>(uint(nS)%64)
TV=TU+hk
aoH=TU-TV&nT
*_u32(a,uint32(b)+32)=uint32(aoH)
TW= -67108864
TX=TB-TC&TW+TS>>(uint(nS)%64)
TY=TX+hk
aoI=TD-TE&nU+int64(uint64(TY)>>(uint(hl)%64))
*_u32(a,uint32(b)+20)=uint32(aoI)
aoJ=TX-TY&nT
*_u32(a,uint32(b)+16)=uint32(aoJ)
TZ=eF*hi+si*zb+kv*y9+a8*sh+a9*TT+TV>>(uint(hl)%64)
T0=TZ+nR
aoK=TZ-T0&nU
*_u32(a,uint32(b)+36)=uint32(aoK)
T1=TJ-TK&TW+T0>>(uint(nS)%64)*19
T2=T1+hk
aoL=TL-TM&nU+int64(uint64(T2)>>(uint(hl)%64))
*_u32(a,uint32(b)+4)=uint32(aoL)
aoM=T1-T2&nT
*_u32(a,uint32(b))=uint32(aoM)
E6= *_i32(a,uint32(b)+12)
dn=1
eH=base.I64_extend_i32_s(E6<<(uint(dn)%32))
zc=base.I64_extend_i32_s(E6)
E7= *_i32(a,uint32(b)+16)
eI=base.I64_extend_i32_s(E7)
E8= *_i32(a,uint32(b)+8)
kx=base.I64_extend_i32_s(E8<<(uint(dn)%32))
uY= *_i32(a,uint32(b)+20)
ky=base.I64_extend_i32_s(uY<<(uint(dn)%32))
E9= *_i32(a,uint32(b)+4)
bb=base.I64_extend_i32_s(E9<<(uint(dn)%32))
uZ= *_i32(a,uint32(b)+24)
hm=base.I64_extend_i32_s(uZ)
Fa= *_i32(a,uint32(b))
bc=base.I64_extend_i32_s(Fa<<(uint(dn)%32))
Fb= *_i32(a,uint32(b)+32)
Fc=19
hn=base.I64_extend_i32_s(Fb*Fc)
sj=base.I64_extend_i32_s(Fb)
Fd= *_i32(a,uint32(b)+36)
u0=38
bd=base.I64_extend_i32_s(Fd*u0)
u1= *_i32(a,uint32(b)+28)
zd=base.I64_extend_i32_s(u1<<(uint(dn)%32))
sk=base.I64_extend_i32_s(uY)
nV=base.I64_extend_i32_s(E8)
nW=base.I64_extend_i32_s(u1*u0)
ze=base.I64_extend_i32_s(u1)
T3=bb*eH+nV*nV+bc*eI+nW*ze+hn*base.I64_extend_i32_s(uZ<<(uint(dn)%32))+bd*ky
ho=33554432
T4=T3+ho
hp=26
T5=bb*eI+kx*zc+sk*bc+hn*zd+bd*hm+T4>>(uint(hp)%64)
nX=16777216
T6=T5+nX
nY=25
T7=eH*zc+eI*kx+ky*bb+hm*bc+hn*sj+bd*zd+T6>>(uint(nY)%64)
T8=T7+ho
nZ=4227858432
aoN=T7-T8&nZ
*_u32(a,uint32(b)+24)=uint32(aoN)
T9=base.I64_extend_i32_s(E9)
zf=base.I64_extend_i32_s(uZ*Fc)
zg=base.I64_extend_i32_s(E7<<(uint(dn)%32))
Ua=base.I64_extend_i32_s(Fa)
Ub=base.I64_extend_i32_s(uY*u0)*sk+Ua*Ua+zf*zg+eH*nW+hn*kx+bb*bd
Uc=Ub+ho
Ud=ky*zf+bc*T9+eI*nW+hn*eH+bd*nV+Uc>>(uint(hp)%64)
Ue=Ud+nX
Uf=bc*nV+bb*T9+zf*hm+ky*nW+hn*zg+bd*eH+Ue>>(uint(nY)%64)
Ug=Uf+ho
aoO=Uf-Ug&nZ
*_u32(a,uint32(b)+8)=uint32(aoO)
Uh=kx*sk+eI*eH+bb*hm+bc*ze+bd*sj+T8>>(uint(hp)%64)
Ui=Uh+nX
n0=4261412864
aoP=Uh-Ui&n0
*_u32(a,uint32(b)+28)=uint32(aoP)
Uj=bc*zc+bb*nV+hm*nW+hn*ky+bd*eI+Ug>>(uint(hp)%64)
Uk=Uj+nX
aoQ=Uj-Uk&n0
*_u32(a,uint32(b)+12)=uint32(aoQ)
Ul=base.I64_extend_i32_s(Fd)
Um=hm*kx+eI*eI+eH*ky+bb*zd+bc*sj+bd*Ul+Ui>>(uint(nY)%64)
Un=Um+ho
aoR=Um-Un&nZ
*_u32(a,uint32(b)+32)=uint32(aoR)
Uo= -67108864
Up=T3-T4&Uo+Uk>>(uint(nY)%64)
Uq=Up+ho
aoS=T5-T6&n0+int64(uint64(Uq)>>(uint(hp)%64))
*_u32(a,uint32(b)+20)=uint32(aoS)
aoT=Up-Uq&nZ
*_u32(a,uint32(b)+16)=uint32(aoT)
Ur=eH*hm+sk*zg+kx*ze+bb*sj+bc*Ul+Un>>(uint(hp)%64)
Us=Ur+nX
aoU=Ur-Us&n0
*_u32(a,uint32(b)+36)=uint32(aoU)
Ut=Ub-Uc&Uo+Us>>(uint(nY)%64)*19
Uu=Ut+ho
aoV=Ud-Ue&n0+int64(uint64(Uu)>>(uint(hp)%64))
*_u32(a,uint32(b)+4)=uint32(aoV)
aoW=Ut-Uu&nZ
*_u32(a,uint32(b))=uint32(aoW)
Fe= *_i32(a,uint32(b)+12)
do=1
eJ=base.I64_extend_i32_s(Fe<<(uint(do)%32))
zh=base.I64_extend_i32_s(Fe)
Ff= *_i32(a,uint32(b)+16)
eK=base.I64_extend_i32_s(Ff)
Fg= *_i32(a,uint32(b)+8)
kz=base.I64_extend_i32_s(Fg<<(uint(do)%32))
u2= *_i32(a,uint32(b)+20)
kA=base.I64_extend_i32_s(u2<<(uint(do)%32))
Fh= *_i32(a,uint32(b)+4)
be=base.I64_extend_i32_s(Fh<<(uint(do)%32))
u3= *_i32(a,uint32(b)+24)
hq=base.I64_extend_i32_s(u3)
Fi= *_i32(a,uint32(b))
bf=base.I64_extend_i32_s(Fi<<(uint(do)%32))
Fj= *_i32(a,uint32(b)+32)
Fk=19
hr=base.I64_extend_i32_s(Fj*Fk)
sl=base.I64_extend_i32_s(Fj)
Fl= *_i32(a,uint32(b)+36)
u4=38
bg=base.I64_extend_i32_s(Fl*u4)
u5= *_i32(a,uint32(b)+28)
zi=base.I64_extend_i32_s(u5<<(uint(do)%32))
sm=base.I64_extend_i32_s(u2)
n1=base.I64_extend_i32_s(Fg)
n2=base.I64_extend_i32_s(u5*u4)
zj=base.I64_extend_i32_s(u5)
Uv=be*eJ+n1*n1+bf*eK+n2*zj+hr*base.I64_extend_i32_s(u3<<(uint(do)%32))+bg*kA
hs=33554432
Uw=Uv+hs
ht=26
Ux=be*eK+kz*zh+sm*bf+hr*zi+bg*hq+Uw>>(uint(ht)%64)
n3=16777216
Uy=Ux+n3
n4=25
Uz=eJ*zh+eK*kz+kA*be+hq*bf+hr*sl+bg*zi+Uy>>(uint(n4)%64)
UA=Uz+hs
n5=4227858432
aoX=Uz-UA&n5
*_u32(a,uint32(b)+24)=uint32(aoX)
UB=base.I64_extend_i32_s(Fh)
zk=base.I64_extend_i32_s(u3*Fk)
zl=base.I64_extend_i32_s(Ff<<(uint(do)%32))
UC=base.I64_extend_i32_s(Fi)
UD=base.I64_extend_i32_s(u2*u4)*sm+UC*UC+zk*zl+eJ*n2+hr*kz+be*bg
UE=UD+hs
UF=kA*zk+bf*UB+eK*n2+hr*eJ+bg*n1+UE>>(uint(ht)%64)
UG=UF+n3
UH=bf*n1+be*UB+zk*hq+kA*n2+hr*zl+bg*eJ+UG>>(uint(n4)%64)
UI=UH+hs
aoY=UH-UI&n5
*_u32(a,uint32(b)+8)=uint32(aoY)
UJ=kz*sm+eK*eJ+be*hq+bf*zj+bg*sl+UA>>(uint(ht)%64)
UK=UJ+n3
n6=4261412864
aoZ=UJ-UK&n6
*_u32(a,uint32(b)+28)=uint32(aoZ)
UL=bf*zh+be*n1+hq*n2+hr*kA+bg*eK+UI>>(uint(ht)%64)
UM=UL+n3
ao0=UL-UM&n6
*_u32(a,uint32(b)+12)=uint32(ao0)
UN=base.I64_extend_i32_s(Fl)
UO=hq*kz+eK*eK+eJ*kA+be*zi+bf*sl+bg*UN+UK>>(uint(n4)%64)
UP=UO+hs
ao1=UO-UP&n5
*_u32(a,uint32(b)+32)=uint32(ao1)
UQ= -67108864
UR=Uv-Uw&UQ+UM>>(uint(n4)%64)
US=UR+hs
ao2=Ux-Uy&n6+int64(uint64(US)>>(uint(ht)%64))
*_u32(a,uint32(b)+20)=uint32(ao2)
ao3=UR-US&n5
*_u32(a,uint32(b)+16)=uint32(ao3)
UT=eJ*hq+sm*zl+kz*zj+be*sl+bf*UN+UP>>(uint(ht)%64)
UU=UT+n3
ao4=UT-UU&n6
*_u32(a,uint32(b)+36)=uint32(ao4)
UV=UD-UE&UQ+UU>>(uint(n4)%64)*19
UW=UV+hs
ao5=UF-UG&n6+int64(uint64(UW)>>(uint(ht)%64))
*_u32(a,uint32(b)+4)=uint32(ao5)
ao6=UV-UW&n5
*_u32(a,uint32(b))=uint32(ao6)
Fm= *_i32(a,uint32(b)+12)
dp=1
eL=base.I64_extend_i32_s(Fm<<(uint(dp)%32))
zm=base.I64_extend_i32_s(Fm)
Fn= *_i32(a,uint32(b)+16)
eM=base.I64_extend_i32_s(Fn)
Fo= *_i32(a,uint32(b)+8)
kB=base.I64_extend_i32_s(Fo<<(uint(dp)%32))
u6= *_i32(a,uint32(b)+20)
kC=base.I64_extend_i32_s(u6<<(uint(dp)%32))
Fp= *_i32(a,uint32(b)+4)
bh=base.I64_extend_i32_s(Fp<<(uint(dp)%32))
u7= *_i32(a,uint32(b)+24)
hu=base.I64_extend_i32_s(u7)
Fq= *_i32(a,uint32(b))
bi=base.I64_extend_i32_s(Fq<<(uint(dp)%32))
Fr= *_i32(a,uint32(b)+32)
Fs=19
hv=base.I64_extend_i32_s(Fr*Fs)
sn=base.I64_extend_i32_s(Fr)
Ft= *_i32(a,uint32(b)+36)
u8=38
bj=base.I64_extend_i32_s(Ft*u8)
u9= *_i32(a,uint32(b)+28)
zn=base.I64_extend_i32_s(u9<<(uint(dp)%32))
so=base.I64_extend_i32_s(u6)
n7=base.I64_extend_i32_s(Fo)
n8=base.I64_extend_i32_s(u9*u8)
zo=base.I64_extend_i32_s(u9)
UX=bh*eL+n7*n7+bi*eM+n8*zo+hv*base.I64_extend_i32_s(u7<<(uint(dp)%32))+bj*kC
hw=33554432
UY=UX+hw
hx=26
UZ=bh*eM+kB*zm+so*bi+hv*zn+bj*hu+UY>>(uint(hx)%64)
n9=16777216
U0=UZ+n9
oa=25
U1=eL*zm+eM*kB+kC*bh+hu*bi+hv*sn+bj*zn+U0>>(uint(oa)%64)
U2=U1+hw
ob=4227858432
ao7=U1-U2&ob
*_u32(a,uint32(b)+24)=uint32(ao7)
U3=base.I64_extend_i32_s(Fp)
zp=base.I64_extend_i32_s(u7*Fs)
zq=base.I64_extend_i32_s(Fn<<(uint(dp)%32))
U4=base.I64_extend_i32_s(Fq)
U5=base.I64_extend_i32_s(u6*u8)*so+U4*U4+zp*zq+eL*n8+hv*kB+bh*bj
U6=U5+hw
U7=kC*zp+bi*U3+eM*n8+hv*eL+bj*n7+U6>>(uint(hx)%64)
U8=U7+n9
U9=bi*n7+bh*U3+zp*hu+kC*n8+hv*zq+bj*eL+U8>>(uint(oa)%64)
Va=U9+hw
ao8=U9-Va&ob
*_u32(a,uint32(b)+8)=uint32(ao8)
Vb=kB*so+eM*eL+bh*hu+bi*zo+bj*sn+U2>>(uint(hx)%64)
Vc=Vb+n9
oc=4261412864
ao9=Vb-Vc&oc
*_u32(a,uint32(b)+28)=uint32(ao9)
Vd=bi*zm+bh*n7+hu*n8+hv*kC+bj*eM+Va>>(uint(hx)%64)
Ve=Vd+n9
apa=Vd-Ve&oc
*_u32(a,uint32(b)+12)=uint32(apa)
Vf=base.I64_extend_i32_s(Ft)
Vg=hu*kB+eM*eM+eL*kC+bh*zn+bi*sn+bj*Vf+Vc>>(uint(oa)%64)
Vh=Vg+hw
apb=Vg-Vh&ob
*_u32(a,uint32(b)+32)=uint32(apb)
Vi= -67108864
Vj=UX-UY&Vi+Ve>>(uint(oa)%64)
Vk=Vj+hw
apc=UZ-U0&oc+int64(uint64(Vk)>>(uint(hx)%64))
*_u32(a,uint32(b)+20)=uint32(apc)
apd=Vj-Vk&ob
*_u32(a,uint32(b)+16)=uint32(apd)
Vl=eL*hu+so*zq+kB*zo+bh*sn+bi*Vf+Vh>>(uint(hx)%64)
Vm=Vl+n9
ape=Vl-Vm&oc
*_u32(a,uint32(b)+36)=uint32(ape)
Vn=U5-U6&Vi+Vm>>(uint(oa)%64)*19
Vo=Vn+hw
apf=U7-U8&oc+int64(uint64(Vo)>>(uint(hx)%64))
*_u32(a,uint32(b)+4)=uint32(apf)
apg=Vn-Vo&ob
*_u32(a,uint32(b))=uint32(apg)
Fu= *_i32(a,uint32(b)+12)
dq=1
eN=base.I64_extend_i32_s(Fu<<(uint(dq)%32))
zr=base.I64_extend_i32_s(Fu)
Fv= *_i32(a,uint32(b)+16)
eO=base.I64_extend_i32_s(Fv)
Fw= *_i32(a,uint32(b)+8)
kD=base.I64_extend_i32_s(Fw<<(uint(dq)%32))
va= *_i32(a,uint32(b)+20)
kE=base.I64_extend_i32_s(va<<(uint(dq)%32))
Fx= *_i32(a,uint32(b)+4)
bk=base.I64_extend_i32_s(Fx<<(uint(dq)%32))
vb= *_i32(a,uint32(b)+24)
hy=base.I64_extend_i32_s(vb)
Fy= *_i32(a,uint32(b))
bl=base.I64_extend_i32_s(Fy<<(uint(dq)%32))
Fz= *_i32(a,uint32(b)+32)
FA=19
hz=base.I64_extend_i32_s(Fz*FA)
sp=base.I64_extend_i32_s(Fz)
FB= *_i32(a,uint32(b)+36)
vc=38
bm=base.I64_extend_i32_s(FB*vc)
vd= *_i32(a,uint32(b)+28)
zs=base.I64_extend_i32_s(vd<<(uint(dq)%32))
sq=base.I64_extend_i32_s(va)
od=base.I64_extend_i32_s(Fw)
oe=base.I64_extend_i32_s(vd*vc)
zt=base.I64_extend_i32_s(vd)
Vp=bk*eN+od*od+bl*eO+oe*zt+hz*base.I64_extend_i32_s(vb<<(uint(dq)%32))+bm*kE
hA=33554432
Vq=Vp+hA
hB=26
Vr=bk*eO+kD*zr+sq*bl+hz*zs+bm*hy+Vq>>(uint(hB)%64)
of=16777216
Vs=Vr+of
og=25
Vt=eN*zr+eO*kD+kE*bk+hy*bl+hz*sp+bm*zs+Vs>>(uint(og)%64)
Vu=Vt+hA
oh=4227858432
aph=Vt-Vu&oh
*_u32(a,uint32(b)+24)=uint32(aph)
Vv=base.I64_extend_i32_s(Fx)
zu=base.I64_extend_i32_s(vb*FA)
zv=base.I64_extend_i32_s(Fv<<(uint(dq)%32))
Vw=base.I64_extend_i32_s(Fy)
Vx=base.I64_extend_i32_s(va*vc)*sq+Vw*Vw+zu*zv+eN*oe+hz*kD+bk*bm
Vy=Vx+hA
Vz=kE*zu+bl*Vv+eO*oe+hz*eN+bm*od+Vy>>(uint(hB)%64)
VA=Vz+of
VB=bl*od+bk*Vv+zu*hy+kE*oe+hz*zv+bm*eN+VA>>(uint(og)%64)
VC=VB+hA
api=VB-VC&oh
*_u32(a,uint32(b)+8)=uint32(api)
VD=kD*sq+eO*eN+bk*hy+bl*zt+bm*sp+Vu>>(uint(hB)%64)
VE=VD+of
oi=4261412864
apj=VD-VE&oi
*_u32(a,uint32(b)+28)=uint32(apj)
VF=bl*zr+bk*od+hy*oe+hz*kE+bm*eO+VC>>(uint(hB)%64)
VG=VF+of
apk=VF-VG&oi
*_u32(a,uint32(b)+12)=uint32(apk)
VH=base.I64_extend_i32_s(FB)
VI=hy*kD+eO*eO+eN*kE+bk*zs+bl*sp+bm*VH+VE>>(uint(og)%64)
VJ=VI+hA
apl=VI-VJ&oh
*_u32(a,uint32(b)+32)=uint32(apl)
VK= -67108864
VL=Vp-Vq&VK+VG>>(uint(og)%64)
VM=VL+hA
apm=Vr-Vs&oi+int64(uint64(VM)>>(uint(hB)%64))
*_u32(a,uint32(b)+20)=uint32(apm)
apn=VL-VM&oh
*_u32(a,uint32(b)+16)=uint32(apn)
VN=eN*hy+sq*zv+kD*zt+bk*sp+bl*VH+VJ>>(uint(hB)%64)
VO=VN+of
apo=VN-VO&oi
*_u32(a,uint32(b)+36)=uint32(apo)
VP=Vx-Vy&VK+VO>>(uint(og)%64)*19
VQ=VP+hA
app=Vz-VA&oi+int64(uint64(VQ)>>(uint(hB)%64))
*_u32(a,uint32(b)+4)=uint32(app)
apq=VP-VQ&oh
*_u32(a,uint32(b))=uint32(apq)
FC= *_i32(a,uint32(b)+12)
dr=1
eP=base.I64_extend_i32_s(FC<<(uint(dr)%32))
zw=base.I64_extend_i32_s(FC)
FD= *_i32(a,uint32(b)+16)
eQ=base.I64_extend_i32_s(FD)
FE= *_i32(a,uint32(b)+8)
kF=base.I64_extend_i32_s(FE<<(uint(dr)%32))
ve= *_i32(a,uint32(b)+20)
kG=base.I64_extend_i32_s(ve<<(uint(dr)%32))
FF= *_i32(a,uint32(b)+4)
bn=base.I64_extend_i32_s(FF<<(uint(dr)%32))
vf= *_i32(a,uint32(b)+24)
hC=base.I64_extend_i32_s(vf)
FG= *_i32(a,uint32(b))
bo=base.I64_extend_i32_s(FG<<(uint(dr)%32))
FH= *_i32(a,uint32(b)+32)
FI=19
hD=base.I64_extend_i32_s(FH*FI)
sr=base.I64_extend_i32_s(FH)
FJ= *_i32(a,uint32(b)+36)
vg=38
bp=base.I64_extend_i32_s(FJ*vg)
vh= *_i32(a,uint32(b)+28)
zx=base.I64_extend_i32_s(vh<<(uint(dr)%32))
ss=base.I64_extend_i32_s(ve)
oj=base.I64_extend_i32_s(FE)
ok=base.I64_extend_i32_s(vh*vg)
zy=base.I64_extend_i32_s(vh)
VR=bn*eP+oj*oj+bo*eQ+ok*zy+hD*base.I64_extend_i32_s(vf<<(uint(dr)%32))+bp*kG
hE=33554432
VS=VR+hE
hF=26
VT=bn*eQ+kF*zw+ss*bo+hD*zx+bp*hC+VS>>(uint(hF)%64)
ol=16777216
VU=VT+ol
om=25
VV=eP*zw+eQ*kF+kG*bn+hC*bo+hD*sr+bp*zx+VU>>(uint(om)%64)
VW=VV+hE
on=4227858432
apr=VV-VW&on
*_u32(a,uint32(b)+24)=uint32(apr)
VX=base.I64_extend_i32_s(FF)
zz=base.I64_extend_i32_s(vf*FI)
zA=base.I64_extend_i32_s(FD<<(uint(dr)%32))
VY=base.I64_extend_i32_s(FG)
VZ=base.I64_extend_i32_s(ve*vg)*ss+VY*VY+zz*zA+eP*ok+hD*kF+bn*bp
V0=VZ+hE
V1=kG*zz+bo*VX+eQ*ok+hD*eP+bp*oj+V0>>(uint(hF)%64)
V2=V1+ol
V3=bo*oj+bn*VX+zz*hC+kG*ok+hD*zA+bp*eP+V2>>(uint(om)%64)
V4=V3+hE
aps=V3-V4&on
*_u32(a,uint32(b)+8)=uint32(aps)
V5=kF*ss+eQ*eP+bn*hC+bo*zy+bp*sr+VW>>(uint(hF)%64)
V6=V5+ol
oo=4261412864
apt=V5-V6&oo
*_u32(a,uint32(b)+28)=uint32(apt)
V7=bo*zw+bn*oj+hC*ok+hD*kG+bp*eQ+V4>>(uint(hF)%64)
V8=V7+ol
apu=V7-V8&oo
*_u32(a,uint32(b)+12)=uint32(apu)
V9=base.I64_extend_i32_s(FJ)
Wa=hC*kF+eQ*eQ+eP*kG+bn*zx+bo*sr+bp*V9+V6>>(uint(om)%64)
Wb=Wa+hE
apv=Wa-Wb&on
*_u32(a,uint32(b)+32)=uint32(apv)
Wc= -67108864
Wd=VR-VS&Wc+V8>>(uint(om)%64)
We=Wd+hE
apw=VT-VU&oo+int64(uint64(We)>>(uint(hF)%64))
*_u32(a,uint32(b)+20)=uint32(apw)
apx=Wd-We&on
*_u32(a,uint32(b)+16)=uint32(apx)
Wf=eP*hC+ss*zA+kF*zy+bn*sr+bo*V9+Wb>>(uint(hF)%64)
Wg=Wf+ol
apy=Wf-Wg&oo
*_u32(a,uint32(b)+36)=uint32(apy)
Wh=VZ-V0&Wc+Wg>>(uint(om)%64)*19
Wi=Wh+hE
apz=V1-V2&oo+int64(uint64(Wi)>>(uint(hF)%64))
*_u32(a,uint32(b)+4)=uint32(apz)
apA=Wh-Wi&on
*_u32(a,uint32(b))=uint32(apA)
FK= *_i32(a,uint32(b)+12)
ds=1
eR=base.I64_extend_i32_s(FK<<(uint(ds)%32))
zB=base.I64_extend_i32_s(FK)
FL= *_i32(a,uint32(b)+16)
eS=base.I64_extend_i32_s(FL)
FM= *_i32(a,uint32(b)+8)
kH=base.I64_extend_i32_s(FM<<(uint(ds)%32))
vi= *_i32(a,uint32(b)+20)
kI=base.I64_extend_i32_s(vi<<(uint(ds)%32))
FN= *_i32(a,uint32(b)+4)
bq=base.I64_extend_i32_s(FN<<(uint(ds)%32))
vj= *_i32(a,uint32(b)+24)
hG=base.I64_extend_i32_s(vj)
FO= *_i32(a,uint32(b))
br=base.I64_extend_i32_s(FO<<(uint(ds)%32))
FP= *_i32(a,uint32(b)+32)
FQ=19
hH=base.I64_extend_i32_s(FP*FQ)
st=base.I64_extend_i32_s(FP)
FR= *_i32(a,uint32(b)+36)
vk=38
bs=base.I64_extend_i32_s(FR*vk)
vl= *_i32(a,uint32(b)+28)
zC=base.I64_extend_i32_s(vl<<(uint(ds)%32))
su=base.I64_extend_i32_s(vi)
op=base.I64_extend_i32_s(FM)
oq=base.I64_extend_i32_s(vl*vk)
zD=base.I64_extend_i32_s(vl)
Wj=bq*eR+op*op+br*eS+oq*zD+hH*base.I64_extend_i32_s(vj<<(uint(ds)%32))+bs*kI
hI=33554432
Wk=Wj+hI
hJ=26
Wl=bq*eS+kH*zB+su*br+hH*zC+bs*hG+Wk>>(uint(hJ)%64)
or=16777216
Wm=Wl+or
os=25
Wn=eR*zB+eS*kH+kI*bq+hG*br+hH*st+bs*zC+Wm>>(uint(os)%64)
Wo=Wn+hI
ot=4227858432
apB=Wn-Wo&ot
*_u32(a,uint32(b)+24)=uint32(apB)
Wp=base.I64_extend_i32_s(FN)
zE=base.I64_extend_i32_s(vj*FQ)
zF=base.I64_extend_i32_s(FL<<(uint(ds)%32))
Wq=base.I64_extend_i32_s(FO)
Wr=base.I64_extend_i32_s(vi*vk)*su+Wq*Wq+zE*zF+eR*oq+hH*kH+bq*bs
Ws=Wr+hI
Wt=kI*zE+br*Wp+eS*oq+hH*eR+bs*op+Ws>>(uint(hJ)%64)
Wu=Wt+or
Wv=br*op+bq*Wp+zE*hG+kI*oq+hH*zF+bs*eR+Wu>>(uint(os)%64)
Ww=Wv+hI
apC=Wv-Ww&ot
*_u32(a,uint32(b)+8)=uint32(apC)
Wx=kH*su+eS*eR+bq*hG+br*zD+bs*st+Wo>>(uint(hJ)%64)
Wy=Wx+or
ou=4261412864
apD=Wx-Wy&ou
*_u32(a,uint32(b)+28)=uint32(apD)
Wz=br*zB+bq*op+hG*oq+hH*kI+bs*eS+Ww>>(uint(hJ)%64)
WA=Wz+or
apE=Wz-WA&ou
*_u32(a,uint32(b)+12)=uint32(apE)
WB=base.I64_extend_i32_s(FR)
WC=hG*kH+eS*eS+eR*kI+bq*zC+br*st+bs*WB+Wy>>(uint(os)%64)
WD=WC+hI
apF=WC-WD&ot
*_u32(a,uint32(b)+32)=uint32(apF)
WE= -67108864
WF=Wj-Wk&WE+WA>>(uint(os)%64)
WG=WF+hI
apG=Wl-Wm&ou+int64(uint64(WG)>>(uint(hJ)%64))
*_u32(a,uint32(b)+20)=uint32(apG)
apH=WF-WG&ot
*_u32(a,uint32(b)+16)=uint32(apH)
WH=eR*hG+su*zF+kH*zD+bq*st+br*WB+WD>>(uint(hJ)%64)
WI=WH+or
apI=WH-WI&ou
*_u32(a,uint32(b)+36)=uint32(apI)
WJ=Wr-Ws&WE+WI>>(uint(os)%64)*19
WK=WJ+hI
apJ=Wt-Wu&ou+int64(uint64(WK)>>(uint(hJ)%64))
*_u32(a,uint32(b)+4)=uint32(apJ)
apK=WJ-WK&ot
*_u32(a,uint32(b))=uint32(apK)
FS= *_i32(a,uint32(b)+12)
dt=1
eT=base.I64_extend_i32_s(FS<<(uint(dt)%32))
zG=base.I64_extend_i32_s(FS)
FT= *_i32(a,uint32(b)+16)
eU=base.I64_extend_i32_s(FT)
FU= *_i32(a,uint32(b)+8)
kJ=base.I64_extend_i32_s(FU<<(uint(dt)%32))
vm= *_i32(a,uint32(b)+20)
kK=base.I64_extend_i32_s(vm<<(uint(dt)%32))
FV= *_i32(a,uint32(b)+4)
bt=base.I64_extend_i32_s(FV<<(uint(dt)%32))
vn= *_i32(a,uint32(b)+24)
hK=base.I64_extend_i32_s(vn)
FW= *_i32(a,uint32(b))
bu=base.I64_extend_i32_s(FW<<(uint(dt)%32))
FX= *_i32(a,uint32(b)+32)
FY=19
hL=base.I64_extend_i32_s(FX*FY)
sv=base.I64_extend_i32_s(FX)
FZ= *_i32(a,uint32(b)+36)
vo=38
bv=base.I64_extend_i32_s(FZ*vo)
vp= *_i32(a,uint32(b)+28)
zH=base.I64_extend_i32_s(vp<<(uint(dt)%32))
sw=base.I64_extend_i32_s(vm)
ov=base.I64_extend_i32_s(FU)
ow=base.I64_extend_i32_s(vp*vo)
zI=base.I64_extend_i32_s(vp)
WL=bt*eT+ov*ov+bu*eU+ow*zI+hL*base.I64_extend_i32_s(vn<<(uint(dt)%32))+bv*kK
hM=33554432
WM=WL+hM
hN=26
WN=bt*eU+kJ*zG+sw*bu+hL*zH+bv*hK+WM>>(uint(hN)%64)
ox=16777216
WO=WN+ox
oy=25
WP=eT*zG+eU*kJ+kK*bt+hK*bu+hL*sv+bv*zH+WO>>(uint(oy)%64)
WQ=WP+hM
oz=4227858432
apL=WP-WQ&oz
*_u32(a,uint32(b)+24)=uint32(apL)
WR=base.I64_extend_i32_s(FV)
zJ=base.I64_extend_i32_s(vn*FY)
zK=base.I64_extend_i32_s(FT<<(uint(dt)%32))
WS=base.I64_extend_i32_s(FW)
WT=base.I64_extend_i32_s(vm*vo)*sw+WS*WS+zJ*zK+eT*ow+hL*kJ+bt*bv
WU=WT+hM
WV=kK*zJ+bu*WR+eU*ow+hL*eT+bv*ov+WU>>(uint(hN)%64)
WW=WV+ox
WX=bu*ov+bt*WR+zJ*hK+kK*ow+hL*zK+bv*eT+WW>>(uint(oy)%64)
WY=WX+hM
apM=WX-WY&oz
*_u32(a,uint32(b)+8)=uint32(apM)
WZ=kJ*sw+eU*eT+bt*hK+bu*zI+bv*sv+WQ>>(uint(hN)%64)
W0=WZ+ox
oA=4261412864
apN=WZ-W0&oA
*_u32(a,uint32(b)+28)=uint32(apN)
W1=bu*zG+bt*ov+hK*ow+hL*kK+bv*eU+WY>>(uint(hN)%64)
W2=W1+ox
apO=W1-W2&oA
*_u32(a,uint32(b)+12)=uint32(apO)
W3=base.I64_extend_i32_s(FZ)
W4=hK*kJ+eU*eU+eT*kK+bt*zH+bu*sv+bv*W3+W0>>(uint(oy)%64)
W5=W4+hM
apP=W4-W5&oz
*_u32(a,uint32(b)+32)=uint32(apP)
W6= -67108864
W7=WL-WM&W6+W2>>(uint(oy)%64)
W8=W7+hM
apQ=WN-WO&oA+int64(uint64(W8)>>(uint(hN)%64))
*_u32(a,uint32(b)+20)=uint32(apQ)
apR=W7-W8&oz
*_u32(a,uint32(b)+16)=uint32(apR)
W9=eT*hK+sw*zK+kJ*zI+bt*sv+bu*W3+W5>>(uint(hN)%64)
Xa=W9+ox
apS=W9-Xa&oA
*_u32(a,uint32(b)+36)=uint32(apS)
Xb=WT-WU&W6+Xa>>(uint(oy)%64)*19
Xc=Xb+hM
apT=WV-WW&oA+int64(uint64(Xc)>>(uint(hN)%64))
*_u32(a,uint32(b)+4)=uint32(apT)
apU=Xb-Xc&oz
*_u32(a,uint32(b))=uint32(apU)
F0= *_i32(a,uint32(b)+12)
du=1
eV=base.I64_extend_i32_s(F0<<(uint(du)%32))
zL=base.I64_extend_i32_s(F0)
F1= *_i32(a,uint32(b)+16)
eW=base.I64_extend_i32_s(F1)
F2= *_i32(a,uint32(b)+8)
kL=base.I64_extend_i32_s(F2<<(uint(du)%32))
vq= *_i32(a,uint32(b)+20)
kM=base.I64_extend_i32_s(vq<<(uint(du)%32))
F3= *_i32(a,uint32(b)+4)
bw=base.I64_extend_i32_s(F3<<(uint(du)%32))
vr= *_i32(a,uint32(b)+24)
hO=base.I64_extend_i32_s(vr)
F4= *_i32(a,uint32(b))
bx=base.I64_extend_i32_s(F4<<(uint(du)%32))
F5= *_i32(a,uint32(b)+32)
F6=19
hP=base.I64_extend_i32_s(F5*F6)
sx=base.I64_extend_i32_s(F5)
F7= *_i32(a,uint32(b)+36)
vs=38
by=base.I64_extend_i32_s(F7*vs)
vt= *_i32(a,uint32(b)+28)
zM=base.I64_extend_i32_s(vt<<(uint(du)%32))
sy=base.I64_extend_i32_s(vq)
oB=base.I64_extend_i32_s(F2)
oC=base.I64_extend_i32_s(vt*vs)
zN=base.I64_extend_i32_s(vt)
Xd=bw*eV+oB*oB+bx*eW+oC*zN+hP*base.I64_extend_i32_s(vr<<(uint(du)%32))+by*kM
hQ=33554432
Xe=Xd+hQ
hR=26
Xf=bw*eW+kL*zL+sy*bx+hP*zM+by*hO+Xe>>(uint(hR)%64)
oD=16777216
Xg=Xf+oD
oE=25
Xh=eV*zL+eW*kL+kM*bw+hO*bx+hP*sx+by*zM+Xg>>(uint(oE)%64)
Xi=Xh+hQ
oF=4227858432
apV=Xh-Xi&oF
*_u32(a,uint32(b)+24)=uint32(apV)
Xj=base.I64_extend_i32_s(F3)
zO=base.I64_extend_i32_s(vr*F6)
zP=base.I64_extend_i32_s(F1<<(uint(du)%32))
Xk=base.I64_extend_i32_s(F4)
Xl=base.I64_extend_i32_s(vq*vs)*sy+Xk*Xk+zO*zP+eV*oC+hP*kL+bw*by
Xm=Xl+hQ
Xn=kM*zO+bx*Xj+eW*oC+hP*eV+by*oB+Xm>>(uint(hR)%64)
Xo=Xn+oD
Xp=bx*oB+bw*Xj+zO*hO+kM*oC+hP*zP+by*eV+Xo>>(uint(oE)%64)
Xq=Xp+hQ
apW=Xp-Xq&oF
*_u32(a,uint32(b)+8)=uint32(apW)
Xr=kL*sy+eW*eV+bw*hO+bx*zN+by*sx+Xi>>(uint(hR)%64)
Xs=Xr+oD
oG=4261412864
apX=Xr-Xs&oG
*_u32(a,uint32(b)+28)=uint32(apX)
Xt=bx*zL+bw*oB+hO*oC+hP*kM+by*eW+Xq>>(uint(hR)%64)
Xu=Xt+oD
apY=Xt-Xu&oG
*_u32(a,uint32(b)+12)=uint32(apY)
Xv=base.I64_extend_i32_s(F7)
Xw=hO*kL+eW*eW+eV*kM+bw*zM+bx*sx+by*Xv+Xs>>(uint(oE)%64)
Xx=Xw+hQ
apZ=Xw-Xx&oF
*_u32(a,uint32(b)+32)=uint32(apZ)
Xy= -67108864
Xz=Xd-Xe&Xy+Xu>>(uint(oE)%64)
XA=Xz+hQ
ap0=Xf-Xg&oG+int64(uint64(XA)>>(uint(hR)%64))
*_u32(a,uint32(b)+20)=uint32(ap0)
ap1=Xz-XA&oF
*_u32(a,uint32(b)+16)=uint32(ap1)
XB=eV*hO+sy*zP+kL*zN+bw*sx+bx*Xv+Xx>>(uint(hR)%64)
XC=XB+oD
ap2=XB-XC&oG
*_u32(a,uint32(b)+36)=uint32(ap2)
XD=Xl-Xm&Xy+XC>>(uint(oE)%64)*19
XE=XD+hQ
ap3=Xn-Xo&oG+int64(uint64(XE)>>(uint(hR)%64))
*_u32(a,uint32(b)+4)=uint32(ap3)
ap4=XD-XE&oF
*_u32(a,uint32(b))=uint32(ap4)
F8= *_i32(a,uint32(b)+12)
dv=1
eX=base.I64_extend_i32_s(F8<<(uint(dv)%32))
zQ=base.I64_extend_i32_s(F8)
F9= *_i32(a,uint32(b)+16)
eY=base.I64_extend_i32_s(F9)
Ga= *_i32(a,uint32(b)+8)
kN=base.I64_extend_i32_s(Ga<<(uint(dv)%32))
vu= *_i32(a,uint32(b)+20)
kO=base.I64_extend_i32_s(vu<<(uint(dv)%32))
Gb= *_i32(a,uint32(b)+4)
bz=base.I64_extend_i32_s(Gb<<(uint(dv)%32))
vv= *_i32(a,uint32(b)+24)
hS=base.I64_extend_i32_s(vv)
Gc= *_i32(a,uint32(b))
bA=base.I64_extend_i32_s(Gc<<(uint(dv)%32))
Gd= *_i32(a,uint32(b)+32)
Ge=19
hT=base.I64_extend_i32_s(Gd*Ge)
sz=base.I64_extend_i32_s(Gd)
Gf= *_i32(a,uint32(b)+36)
vw=38
bB=base.I64_extend_i32_s(Gf*vw)
vx= *_i32(a,uint32(b)+28)
zR=base.I64_extend_i32_s(vx<<(uint(dv)%32))
sA=base.I64_extend_i32_s(vu)
oH=base.I64_extend_i32_s(Ga)
oI=base.I64_extend_i32_s(vx*vw)
zS=base.I64_extend_i32_s(vx)
XF=bz*eX+oH*oH+bA*eY+oI*zS+hT*base.I64_extend_i32_s(vv<<(uint(dv)%32))+bB*kO
hU=33554432
XG=XF+hU
hV=26
XH=bz*eY+kN*zQ+sA*bA+hT*zR+bB*hS+XG>>(uint(hV)%64)
oJ=16777216
XI=XH+oJ
oK=25
XJ=eX*zQ+eY*kN+kO*bz+hS*bA+hT*sz+bB*zR+XI>>(uint(oK)%64)
XK=XJ+hU
oL=4227858432
ap5=XJ-XK&oL
*_u32(a,uint32(b)+24)=uint32(ap5)
XL=base.I64_extend_i32_s(Gb)
zT=base.I64_extend_i32_s(vv*Ge)
zU=base.I64_extend_i32_s(F9<<(uint(dv)%32))
XM=base.I64_extend_i32_s(Gc)
XN=base.I64_extend_i32_s(vu*vw)*sA+XM*XM+zT*zU+eX*oI+hT*kN+bz*bB
XO=XN+hU
XP=kO*zT+bA*XL+eY*oI+hT*eX+bB*oH+XO>>(uint(hV)%64)
XQ=XP+oJ
XR=bA*oH+bz*XL+zT*hS+kO*oI+hT*zU+bB*eX+XQ>>(uint(oK)%64)
XS=XR+hU
ap6=XR-XS&oL
*_u32(a,uint32(b)+8)=uint32(ap6)
XT=kN*sA+eY*eX+bz*hS+bA*zS+bB*sz+XK>>(uint(hV)%64)
XU=XT+oJ
oM=4261412864
ap7=XT-XU&oM
*_u32(a,uint32(b)+28)=uint32(ap7)
XV=bA*zQ+bz*oH+hS*oI+hT*kO+bB*eY+XS>>(uint(hV)%64)
XW=XV+oJ
ap8=XV-XW&oM
*_u32(a,uint32(b)+12)=uint32(ap8)
XX=base.I64_extend_i32_s(Gf)
XY=hS*kN+eY*eY+eX*kO+bz*zR+bA*sz+bB*XX+XU>>(uint(oK)%64)
XZ=XY+hU
ap9=XY-XZ&oL
*_u32(a,uint32(b)+32)=uint32(ap9)
X0= -67108864
X1=XF-XG&X0+XW>>(uint(oK)%64)
X2=X1+hU
aqa=XH-XI&oM+int64(uint64(X2)>>(uint(hV)%64))
*_u32(a,uint32(b)+20)=uint32(aqa)
aqb=X1-X2&oL
*_u32(a,uint32(b)+16)=uint32(aqb)
X3=eX*hS+sA*zU+kN*zS+bz*sz+bA*XX+XZ>>(uint(hV)%64)
X4=X3+oJ
aqc=X3-X4&oM
*_u32(a,uint32(b)+36)=uint32(aqc)
X5=XN-XO&X0+X4>>(uint(oK)%64)*19
X6=X5+hU
aqd=XP-XQ&oM+int64(uint64(X6)>>(uint(hV)%64))
*_u32(a,uint32(b)+4)=uint32(aqd)
aqe=X5-X6&oL
*_u32(a,uint32(b))=uint32(aqe)
Gg= *_i32(a,uint32(b)+12)
dw=1
eZ=base.I64_extend_i32_s(Gg<<(uint(dw)%32))
zV=base.I64_extend_i32_s(Gg)
Gh= *_i32(a,uint32(b)+16)
e0=base.I64_extend_i32_s(Gh)
Gi= *_i32(a,uint32(b)+8)
kP=base.I64_extend_i32_s(Gi<<(uint(dw)%32))
vy= *_i32(a,uint32(b)+20)
kQ=base.I64_extend_i32_s(vy<<(uint(dw)%32))
Gj= *_i32(a,uint32(b)+4)
bC=base.I64_extend_i32_s(Gj<<(uint(dw)%32))
vz= *_i32(a,uint32(b)+24)
hW=base.I64_extend_i32_s(vz)
Gk= *_i32(a,uint32(b))
bD=base.I64_extend_i32_s(Gk<<(uint(dw)%32))
Gl= *_i32(a,uint32(b)+32)
Gm=19
hX=base.I64_extend_i32_s(Gl*Gm)
sB=base.I64_extend_i32_s(Gl)
Gn= *_i32(a,uint32(b)+36)
vA=38
bE=base.I64_extend_i32_s(Gn*vA)
vB= *_i32(a,uint32(b)+28)
zW=base.I64_extend_i32_s(vB<<(uint(dw)%32))
sC=base.I64_extend_i32_s(vy)
oN=base.I64_extend_i32_s(Gi)
oO=base.I64_extend_i32_s(vB*vA)
zX=base.I64_extend_i32_s(vB)
X7=bC*eZ+oN*oN+bD*e0+oO*zX+hX*base.I64_extend_i32_s(vz<<(uint(dw)%32))+bE*kQ
hY=33554432
X8=X7+hY
hZ=26
X9=bC*e0+kP*zV+sC*bD+hX*zW+bE*hW+X8>>(uint(hZ)%64)
oP=16777216
Ya=X9+oP
oQ=25
Yb=eZ*zV+e0*kP+kQ*bC+hW*bD+hX*sB+bE*zW+Ya>>(uint(oQ)%64)
Yc=Yb+hY
oR=4227858432
aqf=Yb-Yc&oR
*_u32(a,uint32(b)+24)=uint32(aqf)
Yd=base.I64_extend_i32_s(Gj)
zY=base.I64_extend_i32_s(vz*Gm)
zZ=base.I64_extend_i32_s(Gh<<(uint(dw)%32))
Ye=base.I64_extend_i32_s(Gk)
Yf=base.I64_extend_i32_s(vy*vA)*sC+Ye*Ye+zY*zZ+eZ*oO+hX*kP+bC*bE
Yg=Yf+hY
Yh=kQ*zY+bD*Yd+e0*oO+hX*eZ+bE*oN+Yg>>(uint(hZ)%64)
Yi=Yh+oP
Yj=bD*oN+bC*Yd+zY*hW+kQ*oO+hX*zZ+bE*eZ+Yi>>(uint(oQ)%64)
Yk=Yj+hY
aqg=Yj-Yk&oR
*_u32(a,uint32(b)+8)=uint32(aqg)
Yl=kP*sC+e0*eZ+bC*hW+bD*zX+bE*sB+Yc>>(uint(hZ)%64)
Ym=Yl+oP
oS=4261412864
aqh=Yl-Ym&oS
*_u32(a,uint32(b)+28)=uint32(aqh)
Yn=bD*zV+bC*oN+hW*oO+hX*kQ+bE*e0+Yk>>(uint(hZ)%64)
Yo=Yn+oP
aqi=Yn-Yo&oS
*_u32(a,uint32(b)+12)=uint32(aqi)
Yp=base.I64_extend_i32_s(Gn)
Yq=hW*kP+e0*e0+eZ*kQ+bC*zW+bD*sB+bE*Yp+Ym>>(uint(oQ)%64)
Yr=Yq+hY
aqj=Yq-Yr&oR
*_u32(a,uint32(b)+32)=uint32(aqj)
Ys= -67108864
Yt=X7-X8&Ys+Yo>>(uint(oQ)%64)
Yu=Yt+hY
aqk=X9-Ya&oS+int64(uint64(Yu)>>(uint(hZ)%64))
*_u32(a,uint32(b)+20)=uint32(aqk)
aql=Yt-Yu&oR
*_u32(a,uint32(b)+16)=uint32(aql)
Yv=eZ*hW+sC*zZ+kP*zX+bC*sB+bD*Yp+Yr>>(uint(hZ)%64)
Yw=Yv+oP
aqm=Yv-Yw&oS
*_u32(a,uint32(b)+36)=uint32(aqm)
Yx=Yf-Yg&Ys+Yw>>(uint(oQ)%64)*19
Yy=Yx+hY
aqn=Yh-Yi&oS+int64(uint64(Yy)>>(uint(hZ)%64))
*_u32(a,uint32(b)+4)=uint32(aqn)
aqo=Yx-Yy&oR
*_u32(a,uint32(b))=uint32(aqo)
Go= *_i32(a,uint32(b)+12)
dx=1
e1=base.I64_extend_i32_s(Go<<(uint(dx)%32))
z0=base.I64_extend_i32_s(Go)
Gp= *_i32(a,uint32(b)+16)
e2=base.I64_extend_i32_s(Gp)
Gq= *_i32(a,uint32(b)+8)
kR=base.I64_extend_i32_s(Gq<<(uint(dx)%32))
vC= *_i32(a,uint32(b)+20)
kS=base.I64_extend_i32_s(vC<<(uint(dx)%32))
Gr= *_i32(a,uint32(b)+4)
bF=base.I64_extend_i32_s(Gr<<(uint(dx)%32))
vD= *_i32(a,uint32(b)+24)
h0=base.I64_extend_i32_s(vD)
Gs= *_i32(a,uint32(b))
bG=base.I64_extend_i32_s(Gs<<(uint(dx)%32))
Gt= *_i32(a,uint32(b)+32)
Gu=19
h1=base.I64_extend_i32_s(Gt*Gu)
sD=base.I64_extend_i32_s(Gt)
Gv= *_i32(a,uint32(b)+36)
vE=38
bH=base.I64_extend_i32_s(Gv*vE)
vF= *_i32(a,uint32(b)+28)
z1=base.I64_extend_i32_s(vF<<(uint(dx)%32))
sE=base.I64_extend_i32_s(vC)
oT=base.I64_extend_i32_s(Gq)
oU=base.I64_extend_i32_s(vF*vE)
z2=base.I64_extend_i32_s(vF)
Yz=bF*e1+oT*oT+bG*e2+oU*z2+h1*base.I64_extend_i32_s(vD<<(uint(dx)%32))+bH*kS
h2=33554432
YA=Yz+h2
h3=26
YB=bF*e2+kR*z0+sE*bG+h1*z1+bH*h0+YA>>(uint(h3)%64)
oV=16777216
YC=YB+oV
oW=25
YD=e1*z0+e2*kR+kS*bF+h0*bG+h1*sD+bH*z1+YC>>(uint(oW)%64)
YE=YD+h2
oX=4227858432
aqp=YD-YE&oX
*_u32(a,uint32(b)+24)=uint32(aqp)
YF=base.I64_extend_i32_s(Gr)
z3=base.I64_extend_i32_s(vD*Gu)
z4=base.I64_extend_i32_s(Gp<<(uint(dx)%32))
YG=base.I64_extend_i32_s(Gs)
YH=base.I64_extend_i32_s(vC*vE)*sE+YG*YG+z3*z4+e1*oU+h1*kR+bF*bH
YI=YH+h2
YJ=kS*z3+bG*YF+e2*oU+h1*e1+bH*oT+YI>>(uint(h3)%64)
YK=YJ+oV
YL=bG*oT+bF*YF+z3*h0+kS*oU+h1*z4+bH*e1+YK>>(uint(oW)%64)
YM=YL+h2
aqq=YL-YM&oX
*_u32(a,uint32(b)+8)=uint32(aqq)
YN=kR*sE+e2*e1+bF*h0+bG*z2+bH*sD+YE>>(uint(h3)%64)
YO=YN+oV
oY=4261412864
aqr=YN-YO&oY
*_u32(a,uint32(b)+28)=uint32(aqr)
YP=bG*z0+bF*oT+h0*oU+h1*kS+bH*e2+YM>>(uint(h3)%64)
YQ=YP+oV
aqs=YP-YQ&oY
*_u32(a,uint32(b)+12)=uint32(aqs)
YR=base.I64_extend_i32_s(Gv)
YS=h0*kR+e2*e2+e1*kS+bF*z1+bG*sD+bH*YR+YO>>(uint(oW)%64)
YT=YS+h2
aqt=YS-YT&oX
*_u32(a,uint32(b)+32)=uint32(aqt)
YU= -67108864
YV=Yz-YA&YU+YQ>>(uint(oW)%64)
YW=YV+h2
aqu=YB-YC&oY+int64(uint64(YW)>>(uint(h3)%64))
*_u32(a,uint32(b)+20)=uint32(aqu)
aqv=YV-YW&oX
*_u32(a,uint32(b)+16)=uint32(aqv)
YX=e1*h0+sE*z4+kR*z2+bF*sD+bG*YR+YT>>(uint(h3)%64)
YY=YX+oV
aqw=YX-YY&oY
*_u32(a,uint32(b)+36)=uint32(aqw)
YZ=YH-YI&YU+YY>>(uint(oW)%64)*19
Y0=YZ+h2
aqx=YJ-YK&oY+int64(uint64(Y0)>>(uint(h3)%64))
*_u32(a,uint32(b)+4)=uint32(aqx)
aqy=YZ-Y0&oX
*_u32(a,uint32(b))=uint32(aqy)
Gw= *_i32(a,uint32(b)+12)
dy=1
e3=base.I64_extend_i32_s(Gw<<(uint(dy)%32))
z5=base.I64_extend_i32_s(Gw)
Gx= *_i32(a,uint32(b)+16)
e4=base.I64_extend_i32_s(Gx)
Gy= *_i32(a,uint32(b)+8)
kT=base.I64_extend_i32_s(Gy<<(uint(dy)%32))
vG= *_i32(a,uint32(b)+20)
kU=base.I64_extend_i32_s(vG<<(uint(dy)%32))
Gz= *_i32(a,uint32(b)+4)
bI=base.I64_extend_i32_s(Gz<<(uint(dy)%32))
vH= *_i32(a,uint32(b)+24)
h4=base.I64_extend_i32_s(vH)
GA= *_i32(a,uint32(b))
bJ=base.I64_extend_i32_s(GA<<(uint(dy)%32))
GB= *_i32(a,uint32(b)+32)
GC=19
h5=base.I64_extend_i32_s(GB*GC)
sF=base.I64_extend_i32_s(GB)
GD= *_i32(a,uint32(b)+36)
vI=38
bK=base.I64_extend_i32_s(GD*vI)
vJ= *_i32(a,uint32(b)+28)
z6=base.I64_extend_i32_s(vJ<<(uint(dy)%32))
sG=base.I64_extend_i32_s(vG)
oZ=base.I64_extend_i32_s(Gy)
o0=base.I64_extend_i32_s(vJ*vI)
z7=base.I64_extend_i32_s(vJ)
Y1=bI*e3+oZ*oZ+bJ*e4+o0*z7+h5*base.I64_extend_i32_s(vH<<(uint(dy)%32))+bK*kU
h6=33554432
Y2=Y1+h6
h7=26
Y3=bI*e4+kT*z5+sG*bJ+h5*z6+bK*h4+Y2>>(uint(h7)%64)
o1=16777216
Y4=Y3+o1
o2=25
Y5=e3*z5+e4*kT+kU*bI+h4*bJ+h5*sF+bK*z6+Y4>>(uint(o2)%64)
Y6=Y5+h6
o3=4227858432
aqz=Y5-Y6&o3
*_u32(a,uint32(b)+24)=uint32(aqz)
Y7=base.I64_extend_i32_s(Gz)
z8=base.I64_extend_i32_s(vH*GC)
z9=base.I64_extend_i32_s(Gx<<(uint(dy)%32))
Y8=base.I64_extend_i32_s(GA)
Y9=base.I64_extend_i32_s(vG*vI)*sG+Y8*Y8+z8*z9+e3*o0+h5*kT+bI*bK
Za=Y9+h6
Zb=kU*z8+bJ*Y7+e4*o0+h5*e3+bK*oZ+Za>>(uint(h7)%64)
Zc=Zb+o1
Zd=bJ*oZ+bI*Y7+z8*h4+kU*o0+h5*z9+bK*e3+Zc>>(uint(o2)%64)
Ze=Zd+h6
aqA=Zd-Ze&o3
*_u32(a,uint32(b)+8)=uint32(aqA)
Zf=kT*sG+e4*e3+bI*h4+bJ*z7+bK*sF+Y6>>(uint(h7)%64)
Zg=Zf+o1
o4=4261412864
aqB=Zf-Zg&o4
*_u32(a,uint32(b)+28)=uint32(aqB)
Zh=bJ*z5+bI*oZ+h4*o0+h5*kU+bK*e4+Ze>>(uint(h7)%64)
Zi=Zh+o1
aqC=Zh-Zi&o4
*_u32(a,uint32(b)+12)=uint32(aqC)
Zj=base.I64_extend_i32_s(GD)
Zk=h4*kT+e4*e4+e3*kU+bI*z6+bJ*sF+bK*Zj+Zg>>(uint(o2)%64)
Zl=Zk+h6
aqD=Zk-Zl&o3
*_u32(a,uint32(b)+32)=uint32(aqD)
Zm= -67108864
Zn=Y1-Y2&Zm+Zi>>(uint(o2)%64)
Zo=Zn+h6
aqE=Y3-Y4&o4+int64(uint64(Zo)>>(uint(h7)%64))
*_u32(a,uint32(b)+20)=uint32(aqE)
aqF=Zn-Zo&o3
*_u32(a,uint32(b)+16)=uint32(aqF)
Zp=e3*h4+sG*z9+kT*z7+bI*sF+bJ*Zj+Zl>>(uint(h7)%64)
Zq=Zp+o1
aqG=Zp-Zq&o4
*_u32(a,uint32(b)+36)=uint32(aqG)
Zr=Y9-Za&Zm+Zq>>(uint(o2)%64)*19
Zs=Zr+h6
aqH=Zb-Zc&o4+int64(uint64(Zs)>>(uint(h7)%64))
*_u32(a,uint32(b)+4)=uint32(aqH)
aqI=Zr-Zs&o3
*_u32(a,uint32(b))=uint32(aqI)
GE= *_i32(a,uint32(b)+12)
dz=1
e5=base.I64_extend_i32_s(GE<<(uint(dz)%32))
Aa=base.I64_extend_i32_s(GE)
GF= *_i32(a,uint32(b)+16)
e6=base.I64_extend_i32_s(GF)
GG= *_i32(a,uint32(b)+8)
kV=base.I64_extend_i32_s(GG<<(uint(dz)%32))
vK= *_i32(a,uint32(b)+20)
kW=base.I64_extend_i32_s(vK<<(uint(dz)%32))
GH= *_i32(a,uint32(b)+4)
bL=base.I64_extend_i32_s(GH<<(uint(dz)%32))
vL= *_i32(a,uint32(b)+24)
h8=base.I64_extend_i32_s(vL)
GI= *_i32(a,uint32(b))
bM=base.I64_extend_i32_s(GI<<(uint(dz)%32))
GJ= *_i32(a,uint32(b)+32)
GK=19
h9=base.I64_extend_i32_s(GJ*GK)
sH=base.I64_extend_i32_s(GJ)
GL= *_i32(a,uint32(b)+36)
vM=38
bN=base.I64_extend_i32_s(GL*vM)
vN= *_i32(a,uint32(b)+28)
Ab=base.I64_extend_i32_s(vN<<(uint(dz)%32))
sI=base.I64_extend_i32_s(vK)
o5=base.I64_extend_i32_s(GG)
o6=base.I64_extend_i32_s(vN*vM)
Ac=base.I64_extend_i32_s(vN)
Zt=bL*e5+o5*o5+bM*e6+o6*Ac+h9*base.I64_extend_i32_s(vL<<(uint(dz)%32))+bN*kW
ia=33554432
Zu=Zt+ia
ib=26
Zv=bL*e6+kV*Aa+sI*bM+h9*Ab+bN*h8+Zu>>(uint(ib)%64)
o7=16777216
Zw=Zv+o7
o8=25
Zx=e5*Aa+e6*kV+kW*bL+h8*bM+h9*sH+bN*Ab+Zw>>(uint(o8)%64)
Zy=Zx+ia
o9=4227858432
aqJ=Zx-Zy&o9
*_u32(a,uint32(b)+24)=uint32(aqJ)
Zz=base.I64_extend_i32_s(GH)
Ad=base.I64_extend_i32_s(vL*GK)
Ae=base.I64_extend_i32_s(GF<<(uint(dz)%32))
ZA=base.I64_extend_i32_s(GI)
ZB=base.I64_extend_i32_s(vK*vM)*sI+ZA*ZA+Ad*Ae+e5*o6+h9*kV+bL*bN
ZC=ZB+ia
ZD=kW*Ad+bM*Zz+e6*o6+h9*e5+bN*o5+ZC>>(uint(ib)%64)
ZE=ZD+o7
ZF=bM*o5+bL*Zz+Ad*h8+kW*o6+h9*Ae+bN*e5+ZE>>(uint(o8)%64)
ZG=ZF+ia
aqK=ZF-ZG&o9
*_u32(a,uint32(b)+8)=uint32(aqK)
ZH=kV*sI+e6*e5+bL*h8+bM*Ac+bN*sH+Zy>>(uint(ib)%64)
ZI=ZH+o7
pa=4261412864
aqL=ZH-ZI&pa
*_u32(a,uint32(b)+28)=uint32(aqL)
ZJ=bM*Aa+bL*o5+h8*o6+h9*kW+bN*e6+ZG>>(uint(ib)%64)
ZK=ZJ+o7
aqM=ZJ-ZK&pa
*_u32(a,uint32(b)+12)=uint32(aqM)
ZL=base.I64_extend_i32_s(GL)
ZM=h8*kV+e6*e6+e5*kW+bL*Ab+bM*sH+bN*ZL+ZI>>(uint(o8)%64)
ZN=ZM+ia
aqN=ZM-ZN&o9
*_u32(a,uint32(b)+32)=uint32(aqN)
ZO= -67108864
ZP=Zt-Zu&ZO+ZK>>(uint(o8)%64)
ZQ=ZP+ia
aqO=Zv-Zw&pa+int64(uint64(ZQ)>>(uint(ib)%64))
*_u32(a,uint32(b)+20)=uint32(aqO)
aqP=ZP-ZQ&o9
*_u32(a,uint32(b)+16)=uint32(aqP)
ZR=e5*h8+sI*Ae+kV*Ac+bL*sH+bM*ZL+ZN>>(uint(ib)%64)
ZS=ZR+o7
aqQ=ZR-ZS&pa
*_u32(a,uint32(b)+36)=uint32(aqQ)
ZT=ZB-ZC&ZO+ZS>>(uint(o8)%64)*19
ZU=ZT+ia
aqR=ZD-ZE&pa+int64(uint64(ZU)>>(uint(ib)%64))
*_u32(a,uint32(b)+4)=uint32(aqR)
aqS=ZT-ZU&o9
*_u32(a,uint32(b))=uint32(aqS)
GM= *_i32(a,uint32(b)+12)
dA=1
e7=base.I64_extend_i32_s(GM<<(uint(dA)%32))
Af=base.I64_extend_i32_s(GM)
GN= *_i32(a,uint32(b)+16)
e8=base.I64_extend_i32_s(GN)
GO= *_i32(a,uint32(b)+8)
kX=base.I64_extend_i32_s(GO<<(uint(dA)%32))
vO= *_i32(a,uint32(b)+20)
kY=base.I64_extend_i32_s(vO<<(uint(dA)%32))
GP= *_i32(a,uint32(b)+4)
bO=base.I64_extend_i32_s(GP<<(uint(dA)%32))
vP= *_i32(a,uint32(b)+24)
ic=base.I64_extend_i32_s(vP)
GQ= *_i32(a,uint32(b))
bP=base.I64_extend_i32_s(GQ<<(uint(dA)%32))
GR= *_i32(a,uint32(b)+32)
GS=19
id=base.I64_extend_i32_s(GR*GS)
sJ=base.I64_extend_i32_s(GR)
GT= *_i32(a,uint32(b)+36)
vQ=38
bQ=base.I64_extend_i32_s(GT*vQ)
vR= *_i32(a,uint32(b)+28)
Ag=base.I64_extend_i32_s(vR<<(uint(dA)%32))
sK=base.I64_extend_i32_s(vO)
pb=base.I64_extend_i32_s(GO)
pc=base.I64_extend_i32_s(vR*vQ)
Ah=base.I64_extend_i32_s(vR)
ZV=bO*e7+pb*pb+bP*e8+pc*Ah+id*base.I64_extend_i32_s(vP<<(uint(dA)%32))+bQ*kY
ie=33554432
ZW=ZV+ie
ig=26
ZX=bO*e8+kX*Af+sK*bP+id*Ag+bQ*ic+ZW>>(uint(ig)%64)
pd=16777216
ZY=ZX+pd
pe=25
ZZ=e7*Af+e8*kX+kY*bO+ic*bP+id*sJ+bQ*Ag+ZY>>(uint(pe)%64)
Z0=ZZ+ie
pf=4227858432
aqT=ZZ-Z0&pf
*_u32(a,uint32(b)+24)=uint32(aqT)
Z1=base.I64_extend_i32_s(GP)
Ai=base.I64_extend_i32_s(vP*GS)
Aj=base.I64_extend_i32_s(GN<<(uint(dA)%32))
Z2=base.I64_extend_i32_s(GQ)
Z3=base.I64_extend_i32_s(vO*vQ)*sK+Z2*Z2+Ai*Aj+e7*pc+id*kX+bO*bQ
Z4=Z3+ie
Z5=kY*Ai+bP*Z1+e8*pc+id*e7+bQ*pb+Z4>>(uint(ig)%64)
Z6=Z5+pd
Z7=bP*pb+bO*Z1+Ai*ic+kY*pc+id*Aj+bQ*e7+Z6>>(uint(pe)%64)
Z8=Z7+ie
aqU=Z7-Z8&pf
*_u32(a,uint32(b)+8)=uint32(aqU)
Z9=kX*sK+e8*e7+bO*ic+bP*Ah+bQ*sJ+Z0>>(uint(ig)%64)
aaa=Z9+pd
pg=4261412864
aqV=Z9-aaa&pg
*_u32(a,uint32(b)+28)=uint32(aqV)
aab=bP*Af+bO*pb+ic*pc+id*kY+bQ*e8+Z8>>(uint(ig)%64)
aac=aab+pd
aqW=aab-aac&pg
*_u32(a,uint32(b)+12)=uint32(aqW)
aad=base.I64_extend_i32_s(GT)
aae=ic*kX+e8*e8+e7*kY+bO*Ag+bP*sJ+bQ*aad+aaa>>(uint(pe)%64)
aaf=aae+ie
aqX=aae-aaf&pf
*_u32(a,uint32(b)+32)=uint32(aqX)
aag= -67108864
aah=ZV-ZW&aag+aac>>(uint(pe)%64)
aai=aah+ie
aqY=ZX-ZY&pg+int64(uint64(aai)>>(uint(ig)%64))
*_u32(a,uint32(b)+20)=uint32(aqY)
aqZ=aah-aai&pf
*_u32(a,uint32(b)+16)=uint32(aqZ)
aaj=e7*ic+sK*Aj+kX*Ah+bO*sJ+bP*aad+aaf>>(uint(ig)%64)
aak=aaj+pd
aq0=aaj-aak&pg
*_u32(a,uint32(b)+36)=uint32(aq0)
aal=Z3-Z4&aag+aak>>(uint(pe)%64)*19
aam=aal+ie
aq1=Z5-Z6&pg+int64(uint64(aam)>>(uint(ig)%64))
*_u32(a,uint32(b)+4)=uint32(aq1)
aq2=aal-aam&pf
*_u32(a,uint32(b))=uint32(aq2)
GU= *_i32(a,uint32(b)+12)
dB=1
e9=base.I64_extend_i32_s(GU<<(uint(dB)%32))
Ak=base.I64_extend_i32_s(GU)
GV= *_i32(a,uint32(b)+16)
fa=base.I64_extend_i32_s(GV)
GW= *_i32(a,uint32(b)+8)
kZ=base.I64_extend_i32_s(GW<<(uint(dB)%32))
vS= *_i32(a,uint32(b)+20)
k0=base.I64_extend_i32_s(vS<<(uint(dB)%32))
GX= *_i32(a,uint32(b)+4)
bR=base.I64_extend_i32_s(GX<<(uint(dB)%32))
vT= *_i32(a,uint32(b)+24)
ih=base.I64_extend_i32_s(vT)
GY= *_i32(a,uint32(b))
bS=base.I64_extend_i32_s(GY<<(uint(dB)%32))
GZ= *_i32(a,uint32(b)+32)
G1=19
ii=base.I64_extend_i32_s(GZ*G1)
sL=base.I64_extend_i32_s(GZ)
G2= *_i32(a,uint32(b)+36)
vU=38
bT=base.I64_extend_i32_s(G2*vU)
vV= *_i32(a,uint32(b)+28)
Al=base.I64_extend_i32_s(vV<<(uint(dB)%32))
sM=base.I64_extend_i32_s(vS)
ph=base.I64_extend_i32_s(GW)
pi=base.I64_extend_i32_s(vV*vU)
Am=base.I64_extend_i32_s(vV)
aan=bR*e9+ph*ph+bS*fa+pi*Am+ii*base.I64_extend_i32_s(vT<<(uint(dB)%32))+bT*k0
ij=33554432
aao=aan+ij
ik=26
aap=bR*fa+kZ*Ak+sM*bS+ii*Al+bT*ih+aao>>(uint(ik)%64)
pj=16777216
aaq=aap+pj
pk=25
aar=e9*Ak+fa*kZ+k0*bR+ih*bS+ii*sL+bT*Al+aaq>>(uint(pk)%64)
aas=aar+ij
pl=4227858432
aq3=aar-aas&pl
*_u32(a,uint32(b)+24)=uint32(aq3)
aat=base.I64_extend_i32_s(GX)
An=base.I64_extend_i32_s(vT*G1)
Ao=base.I64_extend_i32_s(GV<<(uint(dB)%32))
aau=base.I64_extend_i32_s(GY)
aav=base.I64_extend_i32_s(vS*vU)*sM+aau*aau+An*Ao+e9*pi+ii*kZ+bR*bT
aaw=aav+ij
aax=k0*An+bS*aat+fa*pi+ii*e9+bT*ph+aaw>>(uint(ik)%64)
aay=aax+pj
aaz=bS*ph+bR*aat+An*ih+k0*pi+ii*Ao+bT*e9+aay>>(uint(pk)%64)
aaA=aaz+ij
aq4=aaz-aaA&pl
*_u32(a,uint32(b)+8)=uint32(aq4)
aaB=kZ*sM+fa*e9+bR*ih+bS*Am+bT*sL+aas>>(uint(ik)%64)
aaC=aaB+pj
pm=4261412864
aq5=aaB-aaC&pm
*_u32(a,uint32(b)+28)=uint32(aq5)
aaD=bS*Ak+bR*ph+ih*pi+ii*k0+bT*fa+aaA>>(uint(ik)%64)
aaE=aaD+pj
aq6=aaD-aaE&pm
*_u32(a,uint32(b)+12)=uint32(aq6)
aaF=base.I64_extend_i32_s(G2)
aaG=ih*kZ+fa*fa+e9*k0+bR*Al+bS*sL+bT*aaF+aaC>>(uint(pk)%64)
aaH=aaG+ij
aq7=aaG-aaH&pl
*_u32(a,uint32(b)+32)=uint32(aq7)
aaI= -67108864
aaJ=aan-aao&aaI+aaE>>(uint(pk)%64)
aaK=aaJ+ij
aq8=aap-aaq&pm+int64(uint64(aaK)>>(uint(ik)%64))
*_u32(a,uint32(b)+20)=uint32(aq8)
aq9=aaJ-aaK&pl
*_u32(a,uint32(b)+16)=uint32(aq9)
aaL=e9*ih+sM*Ao+kZ*Am+bR*sL+bS*aaF+aaH>>(uint(ik)%64)
aaM=aaL+pj
ara=aaL-aaM&pm
*_u32(a,uint32(b)+36)=uint32(ara)
aaN=aav-aaw&aaI+aaM>>(uint(pk)%64)*19
aaO=aaN+ij
arb=aax-aay&pm+int64(uint64(aaO)>>(uint(ik)%64))
*_u32(a,uint32(b)+4)=uint32(arb)
arc=aaN-aaO&pl
*_u32(a,uint32(b))=uint32(arc)
G3= *_i32(a,uint32(b)+12)
dC=1
fb=base.I64_extend_i32_s(G3<<(uint(dC)%32))
Ap=base.I64_extend_i32_s(G3)
G4= *_i32(a,uint32(b)+16)
fc=base.I64_extend_i32_s(G4)
G5= *_i32(a,uint32(b)+8)
k1=base.I64_extend_i32_s(G5<<(uint(dC)%32))
vW= *_i32(a,uint32(b)+20)
k2=base.I64_extend_i32_s(vW<<(uint(dC)%32))
G6= *_i32(a,uint32(b)+4)
bU=base.I64_extend_i32_s(G6<<(uint(dC)%32))
vX= *_i32(a,uint32(b)+24)
il=base.I64_extend_i32_s(vX)
G7= *_i32(a,uint32(b))
bV=base.I64_extend_i32_s(G7<<(uint(dC)%32))
G8= *_i32(a,uint32(b)+32)
G9=19
im=base.I64_extend_i32_s(G8*G9)
sN=base.I64_extend_i32_s(G8)
Ha= *_i32(a,uint32(b)+36)
vY=38
bW=base.I64_extend_i32_s(Ha*vY)
vZ= *_i32(a,uint32(b)+28)
Aq=base.I64_extend_i32_s(vZ<<(uint(dC)%32))
sO=base.I64_extend_i32_s(vW)
pn=base.I64_extend_i32_s(G5)
po=base.I64_extend_i32_s(vZ*vY)
Ar=base.I64_extend_i32_s(vZ)
aaP=bU*fb+pn*pn+bV*fc+po*Ar+im*base.I64_extend_i32_s(vX<<(uint(dC)%32))+bW*k2
in=33554432
aaQ=aaP+in
io=26
aaR=bU*fc+k1*Ap+sO*bV+im*Aq+bW*il+aaQ>>(uint(io)%64)
pp=16777216
aaS=aaR+pp
pq=25
aaT=fb*Ap+fc*k1+k2*bU+il*bV+im*sN+bW*Aq+aaS>>(uint(pq)%64)
aaU=aaT+in
pr=4227858432
ard=aaT-aaU&pr
*_u32(a,uint32(b)+24)=uint32(ard)
aaV=base.I64_extend_i32_s(G6)
As=base.I64_extend_i32_s(vX*G9)
At=base.I64_extend_i32_s(G4<<(uint(dC)%32))
aaW=base.I64_extend_i32_s(G7)
aaX=base.I64_extend_i32_s(vW*vY)*sO+aaW*aaW+As*At+fb*po+im*k1+bU*bW
aaY=aaX+in
aaZ=k2*As+bV*aaV+fc*po+im*fb+bW*pn+aaY>>(uint(io)%64)
aa0=aaZ+pp
aa1=bV*pn+bU*aaV+As*il+k2*po+im*At+bW*fb+aa0>>(uint(pq)%64)
aa2=aa1+in
are=aa1-aa2&pr
*_u32(a,uint32(b)+8)=uint32(are)
aa3=k1*sO+fc*fb+bU*il+bV*Ar+bW*sN+aaU>>(uint(io)%64)
aa4=aa3+pp
ps=4261412864
arf=aa3-aa4&ps
*_u32(a,uint32(b)+28)=uint32(arf)
aa5=bV*Ap+bU*pn+il*po+im*k2+bW*fc+aa2>>(uint(io)%64)
aa6=aa5+pp
arg=aa5-aa6&ps
*_u32(a,uint32(b)+12)=uint32(arg)
aa7=base.I64_extend_i32_s(Ha)
aa8=il*k1+fc*fc+fb*k2+bU*Aq+bV*sN+bW*aa7+aa4>>(uint(pq)%64)
aa9=aa8+in
arh=aa8-aa9&pr
*_u32(a,uint32(b)+32)=uint32(arh)
aba= -67108864
abb=aaP-aaQ&aba+aa6>>(uint(pq)%64)
abc=abb+in
ari=aaR-aaS&ps+int64(uint64(abc)>>(uint(io)%64))
*_u32(a,uint32(b)+20)=uint32(ari)
arj=abb-abc&pr
*_u32(a,uint32(b)+16)=uint32(arj)
abd=fb*il+sO*At+k1*Ar+bU*sN+bV*aa7+aa9>>(uint(io)%64)
abe=abd+pp
ark=abd-abe&ps
*_u32(a,uint32(b)+36)=uint32(ark)
abf=aaX-aaY&aba+abe>>(uint(pq)%64)*19
abg=abf+in
arl=aaZ-aa0&ps+int64(uint64(abg)>>(uint(io)%64))
*_u32(a,uint32(b)+4)=uint32(arl)
arm=abf-abg&pr
*_u32(a,uint32(b))=uint32(arm)
Hb= *_i32(a,uint32(b)+12)
dD=1
fd=base.I64_extend_i32_s(Hb<<(uint(dD)%32))
Au=base.I64_extend_i32_s(Hb)
Hc= *_i32(a,uint32(b)+16)
fe=base.I64_extend_i32_s(Hc)
Hd= *_i32(a,uint32(b)+8)
k3=base.I64_extend_i32_s(Hd<<(uint(dD)%32))
v0= *_i32(a,uint32(b)+20)
k4=base.I64_extend_i32_s(v0<<(uint(dD)%32))
He= *_i32(a,uint32(b)+4)
bX=base.I64_extend_i32_s(He<<(uint(dD)%32))
v1= *_i32(a,uint32(b)+24)
ip=base.I64_extend_i32_s(v1)
Hf= *_i32(a,uint32(b))
bY=base.I64_extend_i32_s(Hf<<(uint(dD)%32))
Hg= *_i32(a,uint32(b)+32)
Hh=19
iq=base.I64_extend_i32_s(Hg*Hh)
sP=base.I64_extend_i32_s(Hg)
Hi= *_i32(a,uint32(b)+36)
v2=38
bZ=base.I64_extend_i32_s(Hi*v2)
v3= *_i32(a,uint32(b)+28)
Av=base.I64_extend_i32_s(v3<<(uint(dD)%32))
sQ=base.I64_extend_i32_s(v0)
pt=base.I64_extend_i32_s(Hd)
pu=base.I64_extend_i32_s(v3*v2)
Aw=base.I64_extend_i32_s(v3)
abh=bX*fd+pt*pt+bY*fe+pu*Aw+iq*base.I64_extend_i32_s(v1<<(uint(dD)%32))+bZ*k4
ir=33554432
abi=abh+ir
is=26
abj=bX*fe+k3*Au+sQ*bY+iq*Av+bZ*ip+abi>>(uint(is)%64)
pv=16777216
abk=abj+pv
pw=25
abl=fd*Au+fe*k3+k4*bX+ip*bY+iq*sP+bZ*Av+abk>>(uint(pw)%64)
abm=abl+ir
px=4227858432
arn=abl-abm&px
*_u32(a,uint32(b)+24)=uint32(arn)
abn=base.I64_extend_i32_s(He)
Ax=base.I64_extend_i32_s(v1*Hh)
Ay=base.I64_extend_i32_s(Hc<<(uint(dD)%32))
abo=base.I64_extend_i32_s(Hf)
abp=base.I64_extend_i32_s(v0*v2)*sQ+abo*abo+Ax*Ay+fd*pu+iq*k3+bX*bZ
abq=abp+ir
abr=k4*Ax+bY*abn+fe*pu+iq*fd+bZ*pt+abq>>(uint(is)%64)
abs=abr+pv
abt=bY*pt+bX*abn+Ax*ip+k4*pu+iq*Ay+bZ*fd+abs>>(uint(pw)%64)
abu=abt+ir
aro=abt-abu&px
*_u32(a,uint32(b)+8)=uint32(aro)
abv=k3*sQ+fe*fd+bX*ip+bY*Aw+bZ*sP+abm>>(uint(is)%64)
abw=abv+pv
py=4261412864
arp=abv-abw&py
*_u32(a,uint32(b)+28)=uint32(arp)
abx=bY*Au+bX*pt+ip*pu+iq*k4+bZ*fe+abu>>(uint(is)%64)
aby=abx+pv
arq=abx-aby&py
*_u32(a,uint32(b)+12)=uint32(arq)
abz=base.I64_extend_i32_s(Hi)
abA=ip*k3+fe*fe+fd*k4+bX*Av+bY*sP+bZ*abz+abw>>(uint(pw)%64)
abB=abA+ir
arr=abA-abB&px
*_u32(a,uint32(b)+32)=uint32(arr)
abC= -67108864
abD=abh-abi&abC+aby>>(uint(pw)%64)
abE=abD+ir
ars=abj-abk&py+int64(uint64(abE)>>(uint(is)%64))
*_u32(a,uint32(b)+20)=uint32(ars)
art=abD-abE&px
*_u32(a,uint32(b)+16)=uint32(art)
abF=fd*ip+sQ*Ay+k3*Aw+bX*sP+bY*abz+abB>>(uint(is)%64)
abG=abF+pv
aru=abF-abG&py
*_u32(a,uint32(b)+36)=uint32(aru)
abH=abp-abq&abC+abG>>(uint(pw)%64)*19
abI=abH+ir
arv=abr-abs&py+int64(uint64(abI)>>(uint(is)%64))
*_u32(a,uint32(b)+4)=uint32(arv)
arw=abH-abI&px
*_u32(a,uint32(b))=uint32(arw)
c=b+48
Fn18302(m,c,b,c)
a=m.M
Hj= *_i32(a,uint32(c)+12)
dE=1
ff=base.I64_extend_i32_s(Hj<<(uint(dE)%32))
Az=base.I64_extend_i32_s(Hj)
Hk= *_i32(a,uint32(c)+16)
fg=base.I64_extend_i32_s(Hk)
Hl= *_i32(a,uint32(c)+8)
k5=base.I64_extend_i32_s(Hl<<(uint(dE)%32))
v4= *_i32(a,uint32(c)+20)
k6=base.I64_extend_i32_s(v4<<(uint(dE)%32))
Hm= *_i32(a,uint32(c)+4)
b0=base.I64_extend_i32_s(Hm<<(uint(dE)%32))
v5= *_i32(a,uint32(c)+24)
it=base.I64_extend_i32_s(v5)
Hn= *_i32(a,uint32(c))
b1=base.I64_extend_i32_s(Hn<<(uint(dE)%32))
Ho= *_i32(a,uint32(c)+32)
Hp=19
iu=base.I64_extend_i32_s(Ho*Hp)
sR=base.I64_extend_i32_s(Ho)
Hq= *_i32(a,uint32(c)+36)
v6=38
b2=base.I64_extend_i32_s(Hq*v6)
v7= *_i32(a,uint32(c)+28)
AA=base.I64_extend_i32_s(v7<<(uint(dE)%32))
sS=base.I64_extend_i32_s(v4)
pz=base.I64_extend_i32_s(Hl)
pA=base.I64_extend_i32_s(v7*v6)
AB=base.I64_extend_i32_s(v7)
abJ=b0*ff+pz*pz+b1*fg+pA*AB+iu*base.I64_extend_i32_s(v5<<(uint(dE)%32))+b2*k6
iv=33554432
abK=abJ+iv
iw=26
abL=b0*fg+k5*Az+sS*b1+iu*AA+b2*it+abK>>(uint(iw)%64)
pB=16777216
abM=abL+pB
pC=25
abN=ff*Az+fg*k5+k6*b0+it*b1+iu*sR+b2*AA+abM>>(uint(pC)%64)
abO=abN+iv
pD=4227858432
arx=abN-abO&pD
*_u32(a,uint32(c)+24)=uint32(arx)
abP=base.I64_extend_i32_s(Hm)
AC=base.I64_extend_i32_s(v5*Hp)
AD=base.I64_extend_i32_s(Hk<<(uint(dE)%32))
abQ=base.I64_extend_i32_s(Hn)
abR=base.I64_extend_i32_s(v4*v6)*sS+abQ*abQ+AC*AD+ff*pA+iu*k5+b0*b2
abS=abR+iv
abT=k6*AC+b1*abP+fg*pA+iu*ff+b2*pz+abS>>(uint(iw)%64)
abU=abT+pB
abV=b1*pz+b0*abP+AC*it+k6*pA+iu*AD+b2*ff+abU>>(uint(pC)%64)
abW=abV+iv
ary=abV-abW&pD
*_u32(a,uint32(c)+8)=uint32(ary)
abX=k5*sS+fg*ff+b0*it+b1*AB+b2*sR+abO>>(uint(iw)%64)
abY=abX+pB
pE=4261412864
arz=abX-abY&pE
*_u32(a,uint32(c)+28)=uint32(arz)
abZ=b1*Az+b0*pz+it*pA+iu*k6+b2*fg+abW>>(uint(iw)%64)
ab0=abZ+pB
arA=abZ-ab0&pE
*_u32(a,uint32(c)+12)=uint32(arA)
ab1=base.I64_extend_i32_s(Hq)
ab2=it*k5+fg*fg+ff*k6+b0*AA+b1*sR+b2*ab1+abY>>(uint(pC)%64)
ab3=ab2+iv
arB=ab2-ab3&pD
*_u32(a,uint32(c)+32)=uint32(arB)
ab4= -67108864
ab5=abJ-abK&ab4+ab0>>(uint(pC)%64)
ab6=ab5+iv
arC=abL-abM&pE+int64(uint64(ab6)>>(uint(iw)%64))
*_u32(a,uint32(c)+20)=uint32(arC)
arD=ab5-ab6&pD
*_u32(a,uint32(c)+16)=uint32(arD)
ab7=ff*it+sS*AD+k5*AB+b0*sR+b1*ab1+ab3>>(uint(iw)%64)
ab8=ab7+pB
arE=ab7-ab8&pE
*_u32(a,uint32(c)+36)=uint32(arE)
ab9=abR-abS&ab4+ab8>>(uint(pC)%64)*19
aca=ab9+iv
arF=abT-abU&pE+int64(uint64(aca)>>(uint(iw)%64))
*_u32(a,uint32(c)+4)=uint32(arF)
arG=ab9-aca&pD
*_u32(a,uint32(c))=uint32(arG)
u=b+48
Hr= *_i32(a,uint32(u)+12)
dF=1
fh=base.I64_extend_i32_s(Hr<<(uint(dF)%32))
AE=base.I64_extend_i32_s(Hr)
Hs= *_i32(a,uint32(u)+16)
fi=base.I64_extend_i32_s(Hs)
Ht= *_i32(a,uint32(u)+8)
k7=base.I64_extend_i32_s(Ht<<(uint(dF)%32))
v8= *_i32(a,uint32(u)+20)
k8=base.I64_extend_i32_s(v8<<(uint(dF)%32))
Hu= *_i32(a,uint32(u)+4)
b3=base.I64_extend_i32_s(Hu<<(uint(dF)%32))
v9= *_i32(a,uint32(u)+24)
ix=base.I64_extend_i32_s(v9)
Hv= *_i32(a,uint32(u))
b4=base.I64_extend_i32_s(Hv<<(uint(dF)%32))
Hw= *_i32(a,uint32(u)+32)
Hx=19
iy=base.I64_extend_i32_s(Hw*Hx)
sT=base.I64_extend_i32_s(Hw)
Hy= *_i32(a,uint32(u)+36)
wa=38
b5=base.I64_extend_i32_s(Hy*wa)
wb= *_i32(a,uint32(u)+28)
AF=base.I64_extend_i32_s(wb<<(uint(dF)%32))
sU=base.I64_extend_i32_s(v8)
pF=base.I64_extend_i32_s(Ht)
pG=base.I64_extend_i32_s(wb*wa)
AG=base.I64_extend_i32_s(wb)
acb=b3*fh+pF*pF+b4*fi+pG*AG+iy*base.I64_extend_i32_s(v9<<(uint(dF)%32))+b5*k8
iz=33554432
acc=acb+iz
iA=26
acd=b3*fi+k7*AE+sU*b4+iy*AF+b5*ix+acc>>(uint(iA)%64)
pH=16777216
ace=acd+pH
pI=25
acf=fh*AE+fi*k7+k8*b3+ix*b4+iy*sT+b5*AF+ace>>(uint(pI)%64)
acg=acf+iz
pJ=4227858432
arH=acf-acg&pJ
*_u32(a,uint32(u)+24)=uint32(arH)
ach=base.I64_extend_i32_s(Hu)
AH=base.I64_extend_i32_s(v9*Hx)
AI=base.I64_extend_i32_s(Hs<<(uint(dF)%32))
aci=base.I64_extend_i32_s(Hv)
acj=base.I64_extend_i32_s(v8*wa)*sU+aci*aci+AH*AI+fh*pG+iy*k7+b3*b5
ack=acj+iz
acl=k8*AH+b4*ach+fi*pG+iy*fh+b5*pF+ack>>(uint(iA)%64)
acm=acl+pH
acn=b4*pF+b3*ach+AH*ix+k8*pG+iy*AI+b5*fh+acm>>(uint(pI)%64)
aco=acn+iz
arI=acn-aco&pJ
*_u32(a,uint32(u)+8)=uint32(arI)
acp=k7*sU+fi*fh+b3*ix+b4*AG+b5*sT+acg>>(uint(iA)%64)
acq=acp+pH
pK=4261412864
arJ=acp-acq&pK
*_u32(a,uint32(u)+28)=uint32(arJ)
acr=b4*AE+b3*pF+ix*pG+iy*k8+b5*fi+aco>>(uint(iA)%64)
acs=acr+pH
arK=acr-acs&pK
*_u32(a,uint32(u)+12)=uint32(arK)
act=base.I64_extend_i32_s(Hy)
acu=ix*k7+fi*fi+fh*k8+b3*AF+b4*sT+b5*act+acq>>(uint(pI)%64)
acv=acu+iz
arL=acu-acv&pJ
*_u32(a,uint32(u)+32)=uint32(arL)
acw= -67108864
acx=acb-acc&acw+acs>>(uint(pI)%64)
acy=acx+iz
arM=acd-ace&pK+int64(uint64(acy)>>(uint(iA)%64))
*_u32(a,uint32(u)+20)=uint32(arM)
arN=acx-acy&pJ
*_u32(a,uint32(u)+16)=uint32(arN)
acz=fh*ix+sU*AI+k7*AG+b3*sT+b4*act+acv>>(uint(iA)%64)
acA=acz+pH
arO=acz-acA&pK
*_u32(a,uint32(u)+36)=uint32(arO)
acB=acj-ack&acw+acA>>(uint(pI)%64)*19
acC=acB+iz
arP=acl-acm&pK+int64(uint64(acC)>>(uint(iA)%64))
*_u32(a,uint32(u)+4)=uint32(arP)
arQ=acB-acC&pJ
*_u32(a,uint32(u))=uint32(arQ)
v=b+48
Hz= *_i32(a,uint32(v)+12)
dG=1
fj=base.I64_extend_i32_s(Hz<<(uint(dG)%32))
AJ=base.I64_extend_i32_s(Hz)
HA= *_i32(a,uint32(v)+16)
fk=base.I64_extend_i32_s(HA)
HB= *_i32(a,uint32(v)+8)
k9=base.I64_extend_i32_s(HB<<(uint(dG)%32))
wc= *_i32(a,uint32(v)+20)
la=base.I64_extend_i32_s(wc<<(uint(dG)%32))
HC= *_i32(a,uint32(v)+4)
b6=base.I64_extend_i32_s(HC<<(uint(dG)%32))
wd= *_i32(a,uint32(v)+24)
iB=base.I64_extend_i32_s(wd)
HD= *_i32(a,uint32(v))
b7=base.I64_extend_i32_s(HD<<(uint(dG)%32))
HE= *_i32(a,uint32(v)+32)
HF=19
iC=base.I64_extend_i32_s(HE*HF)
sV=base.I64_extend_i32_s(HE)
HG= *_i32(a,uint32(v)+36)
we=38
b8=base.I64_extend_i32_s(HG*we)
wf= *_i32(a,uint32(v)+28)
AK=base.I64_extend_i32_s(wf<<(uint(dG)%32))
sW=base.I64_extend_i32_s(wc)
pL=base.I64_extend_i32_s(HB)
pM=base.I64_extend_i32_s(wf*we)
AL=base.I64_extend_i32_s(wf)
acD=b6*fj+pL*pL+b7*fk+pM*AL+iC*base.I64_extend_i32_s(wd<<(uint(dG)%32))+b8*la
iD=33554432
acE=acD+iD
iE=26
acF=b6*fk+k9*AJ+sW*b7+iC*AK+b8*iB+acE>>(uint(iE)%64)
pN=16777216
acG=acF+pN
pO=25
acH=fj*AJ+fk*k9+la*b6+iB*b7+iC*sV+b8*AK+acG>>(uint(pO)%64)
acI=acH+iD
pP=4227858432
arR=acH-acI&pP
*_u32(a,uint32(v)+24)=uint32(arR)
acJ=base.I64_extend_i32_s(HC)
AM=base.I64_extend_i32_s(wd*HF)
AN=base.I64_extend_i32_s(HA<<(uint(dG)%32))
acK=base.I64_extend_i32_s(HD)
acL=base.I64_extend_i32_s(wc*we)*sW+acK*acK+AM*AN+fj*pM+iC*k9+b6*b8
acM=acL+iD
acN=la*AM+b7*acJ+fk*pM+iC*fj+b8*pL+acM>>(uint(iE)%64)
acO=acN+pN
acP=b7*pL+b6*acJ+AM*iB+la*pM+iC*AN+b8*fj+acO>>(uint(pO)%64)
acQ=acP+iD
arS=acP-acQ&pP
*_u32(a,uint32(v)+8)=uint32(arS)
acR=k9*sW+fk*fj+b6*iB+b7*AL+b8*sV+acI>>(uint(iE)%64)
acS=acR+pN
pQ=4261412864
arT=acR-acS&pQ
*_u32(a,uint32(v)+28)=uint32(arT)
acT=b7*AJ+b6*pL+iB*pM+iC*la+b8*fk+acQ>>(uint(iE)%64)
acU=acT+pN
arU=acT-acU&pQ
*_u32(a,uint32(v)+12)=uint32(arU)
acV=base.I64_extend_i32_s(HG)
acW=iB*k9+fk*fk+fj*la+b6*AK+b7*sV+b8*acV+acS>>(uint(pO)%64)
acX=acW+iD
arV=acW-acX&pP
*_u32(a,uint32(v)+32)=uint32(arV)
acY= -67108864
acZ=acD-acE&acY+acU>>(uint(pO)%64)
ac0=acZ+iD
arW=acF-acG&pQ+int64(uint64(ac0)>>(uint(iE)%64))
*_u32(a,uint32(v)+20)=uint32(arW)
arX=acZ-ac0&pP
*_u32(a,uint32(v)+16)=uint32(arX)
ac1=fj*iB+sW*AN+k9*AL+b6*sV+b7*acV+acX>>(uint(iE)%64)
ac2=ac1+pN
arY=ac1-ac2&pQ
*_u32(a,uint32(v)+36)=uint32(arY)
ac3=acL-acM&acY+ac2>>(uint(pO)%64)*19
ac4=ac3+iD
arZ=acN-acO&pQ+int64(uint64(ac4)>>(uint(iE)%64))
*_u32(a,uint32(v)+4)=uint32(arZ)
ar0=ac3-ac4&pP
*_u32(a,uint32(v))=uint32(ar0)
w=b+48
HH= *_i32(a,uint32(w)+12)
dH=1
fl=base.I64_extend_i32_s(HH<<(uint(dH)%32))
AO=base.I64_extend_i32_s(HH)
HI= *_i32(a,uint32(w)+16)
fm=base.I64_extend_i32_s(HI)
HJ= *_i32(a,uint32(w)+8)
lb=base.I64_extend_i32_s(HJ<<(uint(dH)%32))
wg= *_i32(a,uint32(w)+20)
lc=base.I64_extend_i32_s(wg<<(uint(dH)%32))
HK= *_i32(a,uint32(w)+4)
b9=base.I64_extend_i32_s(HK<<(uint(dH)%32))
wh= *_i32(a,uint32(w)+24)
iF=base.I64_extend_i32_s(wh)
HL= *_i32(a,uint32(w))
ca=base.I64_extend_i32_s(HL<<(uint(dH)%32))
HM= *_i32(a,uint32(w)+32)
HN=19
iG=base.I64_extend_i32_s(HM*HN)
sX=base.I64_extend_i32_s(HM)
HO= *_i32(a,uint32(w)+36)
wi=38
cb=base.I64_extend_i32_s(HO*wi)
wj= *_i32(a,uint32(w)+28)
AP=base.I64_extend_i32_s(wj<<(uint(dH)%32))
sY=base.I64_extend_i32_s(wg)
pR=base.I64_extend_i32_s(HJ)
pS=base.I64_extend_i32_s(wj*wi)
AQ=base.I64_extend_i32_s(wj)
ac5=b9*fl+pR*pR+ca*fm+pS*AQ+iG*base.I64_extend_i32_s(wh<<(uint(dH)%32))+cb*lc
iH=33554432
ac6=ac5+iH
iI=26
ac7=b9*fm+lb*AO+sY*ca+iG*AP+cb*iF+ac6>>(uint(iI)%64)
pT=16777216
ac8=ac7+pT
pU=25
ac9=fl*AO+fm*lb+lc*b9+iF*ca+iG*sX+cb*AP+ac8>>(uint(pU)%64)
ada=ac9+iH
pV=4227858432
ar1=ac9-ada&pV
*_u32(a,uint32(w)+24)=uint32(ar1)
adb=base.I64_extend_i32_s(HK)
AR=base.I64_extend_i32_s(wh*HN)
AS=base.I64_extend_i32_s(HI<<(uint(dH)%32))
adc=base.I64_extend_i32_s(HL)
add=base.I64_extend_i32_s(wg*wi)*sY+adc*adc+AR*AS+fl*pS+iG*lb+b9*cb
ade=add+iH
adf=lc*AR+ca*adb+fm*pS+iG*fl+cb*pR+ade>>(uint(iI)%64)
adg=adf+pT
adh=ca*pR+b9*adb+AR*iF+lc*pS+iG*AS+cb*fl+adg>>(uint(pU)%64)
adi=adh+iH
ar2=adh-adi&pV
*_u32(a,uint32(w)+8)=uint32(ar2)
adj=lb*sY+fm*fl+b9*iF+ca*AQ+cb*sX+ada>>(uint(iI)%64)
adk=adj+pT
pW=4261412864
ar3=adj-adk&pW
*_u32(a,uint32(w)+28)=uint32(ar3)
adl=ca*AO+b9*pR+iF*pS+iG*lc+cb*fm+adi>>(uint(iI)%64)
adm=adl+pT
ar4=adl-adm&pW
*_u32(a,uint32(w)+12)=uint32(ar4)
adn=base.I64_extend_i32_s(HO)
ado=iF*lb+fm*fm+fl*lc+b9*AP+ca*sX+cb*adn+adk>>(uint(pU)%64)
adp=ado+iH
ar5=ado-adp&pV
*_u32(a,uint32(w)+32)=uint32(ar5)
adq= -67108864
adr=ac5-ac6&adq+adm>>(uint(pU)%64)
ads=adr+iH
ar6=ac7-ac8&pW+int64(uint64(ads)>>(uint(iI)%64))
*_u32(a,uint32(w)+20)=uint32(ar6)
ar7=adr-ads&pV
*_u32(a,uint32(w)+16)=uint32(ar7)
adt=fl*iF+sY*AS+lb*AQ+b9*sX+ca*adn+adp>>(uint(iI)%64)
adu=adt+pT
ar8=adt-adu&pW
*_u32(a,uint32(w)+36)=uint32(ar8)
adv=add-ade&adq+adu>>(uint(pU)%64)*19
adw=adv+iH
ar9=adf-adg&pW+int64(uint64(adw)>>(uint(iI)%64))
*_u32(a,uint32(w)+4)=uint32(ar9)
asa=adv-adw&pV
*_u32(a,uint32(w))=uint32(asa)
x=b+48
HP= *_i32(a,uint32(x)+12)
dI=1
fn=base.I64_extend_i32_s(HP<<(uint(dI)%32))
AT=base.I64_extend_i32_s(HP)
HQ= *_i32(a,uint32(x)+16)
fo=base.I64_extend_i32_s(HQ)
HR= *_i32(a,uint32(x)+8)
ld=base.I64_extend_i32_s(HR<<(uint(dI)%32))
wk= *_i32(a,uint32(x)+20)
le=base.I64_extend_i32_s(wk<<(uint(dI)%32))
HS= *_i32(a,uint32(x)+4)
cc=base.I64_extend_i32_s(HS<<(uint(dI)%32))
wl= *_i32(a,uint32(x)+24)
iJ=base.I64_extend_i32_s(wl)
HT= *_i32(a,uint32(x))
cd=base.I64_extend_i32_s(HT<<(uint(dI)%32))
HU= *_i32(a,uint32(x)+32)
HV=19
iK=base.I64_extend_i32_s(HU*HV)
sZ=base.I64_extend_i32_s(HU)
HW= *_i32(a,uint32(x)+36)
wm=38
ce=base.I64_extend_i32_s(HW*wm)
wn= *_i32(a,uint32(x)+28)
AU=base.I64_extend_i32_s(wn<<(uint(dI)%32))
s0=base.I64_extend_i32_s(wk)
pX=base.I64_extend_i32_s(HR)
pY=base.I64_extend_i32_s(wn*wm)
AV=base.I64_extend_i32_s(wn)
adx=cc*fn+pX*pX+cd*fo+pY*AV+iK*base.I64_extend_i32_s(wl<<(uint(dI)%32))+ce*le
iL=33554432
ady=adx+iL
iM=26
adz=cc*fo+ld*AT+s0*cd+iK*AU+ce*iJ+ady>>(uint(iM)%64)
pZ=16777216
adA=adz+pZ
p0=25
adB=fn*AT+fo*ld+le*cc+iJ*cd+iK*sZ+ce*AU+adA>>(uint(p0)%64)
adC=adB+iL
p1=4227858432
asb=adB-adC&p1
*_u32(a,uint32(x)+24)=uint32(asb)
adD=base.I64_extend_i32_s(HS)
AW=base.I64_extend_i32_s(wl*HV)
AX=base.I64_extend_i32_s(HQ<<(uint(dI)%32))
adE=base.I64_extend_i32_s(HT)
adF=base.I64_extend_i32_s(wk*wm)*s0+adE*adE+AW*AX+fn*pY+iK*ld+cc*ce
adG=adF+iL
adH=le*AW+cd*adD+fo*pY+iK*fn+ce*pX+adG>>(uint(iM)%64)
adI=adH+pZ
adJ=cd*pX+cc*adD+AW*iJ+le*pY+iK*AX+ce*fn+adI>>(uint(p0)%64)
adK=adJ+iL
asc=adJ-adK&p1
*_u32(a,uint32(x)+8)=uint32(asc)
adL=ld*s0+fo*fn+cc*iJ+cd*AV+ce*sZ+adC>>(uint(iM)%64)
adM=adL+pZ
p2=4261412864
asd=adL-adM&p2
*_u32(a,uint32(x)+28)=uint32(asd)
adN=cd*AT+cc*pX+iJ*pY+iK*le+ce*fo+adK>>(uint(iM)%64)
adO=adN+pZ
ase=adN-adO&p2
*_u32(a,uint32(x)+12)=uint32(ase)
adP=base.I64_extend_i32_s(HW)
adQ=iJ*ld+fo*fo+fn*le+cc*AU+cd*sZ+ce*adP+adM>>(uint(p0)%64)
adR=adQ+iL
asf=adQ-adR&p1
*_u32(a,uint32(x)+32)=uint32(asf)
adS= -67108864
adT=adx-ady&adS+adO>>(uint(p0)%64)
adU=adT+iL
asg=adz-adA&p2+int64(uint64(adU)>>(uint(iM)%64))
*_u32(a,uint32(x)+20)=uint32(asg)
ash=adT-adU&p1
*_u32(a,uint32(x)+16)=uint32(ash)
adV=fn*iJ+s0*AX+ld*AV+cc*sZ+cd*adP+adR>>(uint(iM)%64)
adW=adV+pZ
asi=adV-adW&p2
*_u32(a,uint32(x)+36)=uint32(asi)
adX=adF-adG&adS+adW>>(uint(p0)%64)*19
adY=adX+iL
asj=adH-adI&p2+int64(uint64(adY)>>(uint(iM)%64))
*_u32(a,uint32(x)+4)=uint32(asj)
ask=adX-adY&p1
*_u32(a,uint32(x))=uint32(ask)
y=b+48
HX= *_i32(a,uint32(y)+12)
dJ=1
fp=base.I64_extend_i32_s(HX<<(uint(dJ)%32))
AY=base.I64_extend_i32_s(HX)
HY= *_i32(a,uint32(y)+16)
fq=base.I64_extend_i32_s(HY)
HZ= *_i32(a,uint32(y)+8)
lf=base.I64_extend_i32_s(HZ<<(uint(dJ)%32))
wo= *_i32(a,uint32(y)+20)
lg=base.I64_extend_i32_s(wo<<(uint(dJ)%32))
H0= *_i32(a,uint32(y)+4)
cf=base.I64_extend_i32_s(H0<<(uint(dJ)%32))
wp= *_i32(a,uint32(y)+24)
iN=base.I64_extend_i32_s(wp)
H1= *_i32(a,uint32(y))
cg=base.I64_extend_i32_s(H1<<(uint(dJ)%32))
H2= *_i32(a,uint32(y)+32)
H3=19
iO=base.I64_extend_i32_s(H2*H3)
s1=base.I64_extend_i32_s(H2)
H4= *_i32(a,uint32(y)+36)
wq=38
ch=base.I64_extend_i32_s(H4*wq)
wr= *_i32(a,uint32(y)+28)
AZ=base.I64_extend_i32_s(wr<<(uint(dJ)%32))
s2=base.I64_extend_i32_s(wo)
p3=base.I64_extend_i32_s(HZ)
p4=base.I64_extend_i32_s(wr*wq)
A0=base.I64_extend_i32_s(wr)
adZ=cf*fp+p3*p3+cg*fq+p4*A0+iO*base.I64_extend_i32_s(wp<<(uint(dJ)%32))+ch*lg
iP=33554432
ad0=adZ+iP
iQ=26
ad1=cf*fq+lf*AY+s2*cg+iO*AZ+ch*iN+ad0>>(uint(iQ)%64)
p5=16777216
ad2=ad1+p5
p6=25
ad3=fp*AY+fq*lf+lg*cf+iN*cg+iO*s1+ch*AZ+ad2>>(uint(p6)%64)
ad4=ad3+iP
p7=4227858432
asl=ad3-ad4&p7
*_u32(a,uint32(y)+24)=uint32(asl)
ad5=base.I64_extend_i32_s(H0)
A1=base.I64_extend_i32_s(wp*H3)
A2=base.I64_extend_i32_s(HY<<(uint(dJ)%32))
ad6=base.I64_extend_i32_s(H1)
ad7=base.I64_extend_i32_s(wo*wq)*s2+ad6*ad6+A1*A2+fp*p4+iO*lf+cf*ch
ad8=ad7+iP
ad9=lg*A1+cg*ad5+fq*p4+iO*fp+ch*p3+ad8>>(uint(iQ)%64)
aea=ad9+p5
aeb=cg*p3+cf*ad5+A1*iN+lg*p4+iO*A2+ch*fp+aea>>(uint(p6)%64)
aec=aeb+iP
asm=aeb-aec&p7
*_u32(a,uint32(y)+8)=uint32(asm)
aed=lf*s2+fq*fp+cf*iN+cg*A0+ch*s1+ad4>>(uint(iQ)%64)
aee=aed+p5
p8=4261412864
asn=aed-aee&p8
*_u32(a,uint32(y)+28)=uint32(asn)
aef=cg*AY+cf*p3+iN*p4+iO*lg+ch*fq+aec>>(uint(iQ)%64)
aeg=aef+p5
aso=aef-aeg&p8
*_u32(a,uint32(y)+12)=uint32(aso)
aeh=base.I64_extend_i32_s(H4)
aei=iN*lf+fq*fq+fp*lg+cf*AZ+cg*s1+ch*aeh+aee>>(uint(p6)%64)
aej=aei+iP
asp=aei-aej&p7
*_u32(a,uint32(y)+32)=uint32(asp)
aek= -67108864
ael=adZ-ad0&aek+aeg>>(uint(p6)%64)
aem=ael+iP
asq=ad1-ad2&p8+int64(uint64(aem)>>(uint(iQ)%64))
*_u32(a,uint32(y)+20)=uint32(asq)
asr=ael-aem&p7
*_u32(a,uint32(y)+16)=uint32(asr)
aen=fp*iN+s2*A2+lf*A0+cf*s1+cg*aeh+aej>>(uint(iQ)%64)
aeo=aen+p5
ass=aen-aeo&p8
*_u32(a,uint32(y)+36)=uint32(ass)
aep=ad7-ad8&aek+aeo>>(uint(p6)%64)*19
aeq=aep+iP
ast=ad9-aea&p8+int64(uint64(aeq)>>(uint(iQ)%64))
*_u32(a,uint32(y)+4)=uint32(ast)
asu=aep-aeq&p7
*_u32(a,uint32(y))=uint32(asu)
z=b+48
H5= *_i32(a,uint32(z)+12)
dK=1
fr=base.I64_extend_i32_s(H5<<(uint(dK)%32))
A3=base.I64_extend_i32_s(H5)
H6= *_i32(a,uint32(z)+16)
fs=base.I64_extend_i32_s(H6)
H7= *_i32(a,uint32(z)+8)
lh=base.I64_extend_i32_s(H7<<(uint(dK)%32))
ws= *_i32(a,uint32(z)+20)
li=base.I64_extend_i32_s(ws<<(uint(dK)%32))
H8= *_i32(a,uint32(z)+4)
ci=base.I64_extend_i32_s(H8<<(uint(dK)%32))
wt= *_i32(a,uint32(z)+24)
iR=base.I64_extend_i32_s(wt)
H9= *_i32(a,uint32(z))
cj=base.I64_extend_i32_s(H9<<(uint(dK)%32))
Ia= *_i32(a,uint32(z)+32)
Ib=19
iS=base.I64_extend_i32_s(Ia*Ib)
s3=base.I64_extend_i32_s(Ia)
Ic= *_i32(a,uint32(z)+36)
wu=38
ck=base.I64_extend_i32_s(Ic*wu)
wv= *_i32(a,uint32(z)+28)
A4=base.I64_extend_i32_s(wv<<(uint(dK)%32))
s4=base.I64_extend_i32_s(ws)
p9=base.I64_extend_i32_s(H7)
qa=base.I64_extend_i32_s(wv*wu)
A5=base.I64_extend_i32_s(wv)
aer=ci*fr+p9*p9+cj*fs+qa*A5+iS*base.I64_extend_i32_s(wt<<(uint(dK)%32))+ck*li
iT=33554432
aes=aer+iT
iU=26
aet=ci*fs+lh*A3+s4*cj+iS*A4+ck*iR+aes>>(uint(iU)%64)
qb=16777216
aeu=aet+qb
qc=25
aev=fr*A3+fs*lh+li*ci+iR*cj+iS*s3+ck*A4+aeu>>(uint(qc)%64)
aew=aev+iT
qd=4227858432
asv=aev-aew&qd
*_u32(a,uint32(z)+24)=uint32(asv)
aex=base.I64_extend_i32_s(H8)
A6=base.I64_extend_i32_s(wt*Ib)
A7=base.I64_extend_i32_s(H6<<(uint(dK)%32))
aey=base.I64_extend_i32_s(H9)
aez=base.I64_extend_i32_s(ws*wu)*s4+aey*aey+A6*A7+fr*qa+iS*lh+ci*ck
aeA=aez+iT
aeB=li*A6+cj*aex+fs*qa+iS*fr+ck*p9+aeA>>(uint(iU)%64)
aeC=aeB+qb
aeD=cj*p9+ci*aex+A6*iR+li*qa+iS*A7+ck*fr+aeC>>(uint(qc)%64)
aeE=aeD+iT
asw=aeD-aeE&qd
*_u32(a,uint32(z)+8)=uint32(asw)
aeF=lh*s4+fs*fr+ci*iR+cj*A5+ck*s3+aew>>(uint(iU)%64)
aeG=aeF+qb
qe=4261412864
asx=aeF-aeG&qe
*_u32(a,uint32(z)+28)=uint32(asx)
aeH=cj*A3+ci*p9+iR*qa+iS*li+ck*fs+aeE>>(uint(iU)%64)
aeI=aeH+qb
asy=aeH-aeI&qe
*_u32(a,uint32(z)+12)=uint32(asy)
aeJ=base.I64_extend_i32_s(Ic)
aeK=iR*lh+fs*fs+fr*li+ci*A4+cj*s3+ck*aeJ+aeG>>(uint(qc)%64)
aeL=aeK+iT
asz=aeK-aeL&qd
*_u32(a,uint32(z)+32)=uint32(asz)
aeM= -67108864
aeN=aer-aes&aeM+aeI>>(uint(qc)%64)
aeO=aeN+iT
asA=aet-aeu&qe+int64(uint64(aeO)>>(uint(iU)%64))
*_u32(a,uint32(z)+20)=uint32(asA)
asB=aeN-aeO&qd
*_u32(a,uint32(z)+16)=uint32(asB)
aeP=fr*iR+s4*A7+lh*A5+ci*s3+cj*aeJ+aeL>>(uint(iU)%64)
aeQ=aeP+qb
asC=aeP-aeQ&qe
*_u32(a,uint32(z)+36)=uint32(asC)
aeR=aez-aeA&aeM+aeQ>>(uint(qc)%64)*19
aeS=aeR+iT
asD=aeB-aeC&qe+int64(uint64(aeS)>>(uint(iU)%64))
*_u32(a,uint32(z)+4)=uint32(asD)
asE=aeR-aeS&qd
*_u32(a,uint32(z))=uint32(asE)
A=b+48
Id= *_i32(a,uint32(A)+12)
dL=1
ft=base.I64_extend_i32_s(Id<<(uint(dL)%32))
A8=base.I64_extend_i32_s(Id)
Ie= *_i32(a,uint32(A)+16)
fu=base.I64_extend_i32_s(Ie)
If= *_i32(a,uint32(A)+8)
lj=base.I64_extend_i32_s(If<<(uint(dL)%32))
ww= *_i32(a,uint32(A)+20)
lk=base.I64_extend_i32_s(ww<<(uint(dL)%32))
Ig= *_i32(a,uint32(A)+4)
cl=base.I64_extend_i32_s(Ig<<(uint(dL)%32))
wx= *_i32(a,uint32(A)+24)
iV=base.I64_extend_i32_s(wx)
Ih= *_i32(a,uint32(A))
cm=base.I64_extend_i32_s(Ih<<(uint(dL)%32))
Ii= *_i32(a,uint32(A)+32)
Ij=19
iW=base.I64_extend_i32_s(Ii*Ij)
s5=base.I64_extend_i32_s(Ii)
Ik= *_i32(a,uint32(A)+36)
wy=38
cn=base.I64_extend_i32_s(Ik*wy)
wz= *_i32(a,uint32(A)+28)
A9=base.I64_extend_i32_s(wz<<(uint(dL)%32))
s6=base.I64_extend_i32_s(ww)
qf=base.I64_extend_i32_s(If)
qg=base.I64_extend_i32_s(wz*wy)
Ba=base.I64_extend_i32_s(wz)
aeT=cl*ft+qf*qf+cm*fu+qg*Ba+iW*base.I64_extend_i32_s(wx<<(uint(dL)%32))+cn*lk
iX=33554432
aeU=aeT+iX
iY=26
aeV=cl*fu+lj*A8+s6*cm+iW*A9+cn*iV+aeU>>(uint(iY)%64)
qh=16777216
aeW=aeV+qh
qi=25
aeX=ft*A8+fu*lj+lk*cl+iV*cm+iW*s5+cn*A9+aeW>>(uint(qi)%64)
aeY=aeX+iX
qj=4227858432
asF=aeX-aeY&qj
*_u32(a,uint32(A)+24)=uint32(asF)
aeZ=base.I64_extend_i32_s(Ig)
Bb=base.I64_extend_i32_s(wx*Ij)
Bc=base.I64_extend_i32_s(Ie<<(uint(dL)%32))
ae0=base.I64_extend_i32_s(Ih)
ae1=base.I64_extend_i32_s(ww*wy)*s6+ae0*ae0+Bb*Bc+ft*qg+iW*lj+cl*cn
ae2=ae1+iX
ae3=lk*Bb+cm*aeZ+fu*qg+iW*ft+cn*qf+ae2>>(uint(iY)%64)
ae4=ae3+qh
ae5=cm*qf+cl*aeZ+Bb*iV+lk*qg+iW*Bc+cn*ft+ae4>>(uint(qi)%64)
ae6=ae5+iX
asG=ae5-ae6&qj
*_u32(a,uint32(A)+8)=uint32(asG)
ae7=lj*s6+fu*ft+cl*iV+cm*Ba+cn*s5+aeY>>(uint(iY)%64)
ae8=ae7+qh
qk=4261412864
asH=ae7-ae8&qk
*_u32(a,uint32(A)+28)=uint32(asH)
ae9=cm*A8+cl*qf+iV*qg+iW*lk+cn*fu+ae6>>(uint(iY)%64)
afa=ae9+qh
asI=ae9-afa&qk
*_u32(a,uint32(A)+12)=uint32(asI)
afb=base.I64_extend_i32_s(Ik)
afc=iV*lj+fu*fu+ft*lk+cl*A9+cm*s5+cn*afb+ae8>>(uint(qi)%64)
afd=afc+iX
asJ=afc-afd&qj
*_u32(a,uint32(A)+32)=uint32(asJ)
afe= -67108864
aff=aeT-aeU&afe+afa>>(uint(qi)%64)
afg=aff+iX
asK=aeV-aeW&qk+int64(uint64(afg)>>(uint(iY)%64))
*_u32(a,uint32(A)+20)=uint32(asK)
asL=aff-afg&qj
*_u32(a,uint32(A)+16)=uint32(asL)
afh=ft*iV+s6*Bc+lj*Ba+cl*s5+cm*afb+afd>>(uint(iY)%64)
afi=afh+qh
asM=afh-afi&qk
*_u32(a,uint32(A)+36)=uint32(asM)
afj=ae1-ae2&afe+afi>>(uint(qi)%64)*19
afk=afj+iX
asN=ae3-ae4&qk+int64(uint64(afk)>>(uint(iY)%64))
*_u32(a,uint32(A)+4)=uint32(asN)
asO=afj-afk&qj
*_u32(a,uint32(A))=uint32(asO)
B=b+48
Il= *_i32(a,uint32(B)+12)
dM=1
fv=base.I64_extend_i32_s(Il<<(uint(dM)%32))
Bd=base.I64_extend_i32_s(Il)
Im= *_i32(a,uint32(B)+16)
fw=base.I64_extend_i32_s(Im)
In= *_i32(a,uint32(B)+8)
ll=base.I64_extend_i32_s(In<<(uint(dM)%32))
wA= *_i32(a,uint32(B)+20)
lm=base.I64_extend_i32_s(wA<<(uint(dM)%32))
Io= *_i32(a,uint32(B)+4)
co=base.I64_extend_i32_s(Io<<(uint(dM)%32))
wB= *_i32(a,uint32(B)+24)
iZ=base.I64_extend_i32_s(wB)
Ip= *_i32(a,uint32(B))
cp=base.I64_extend_i32_s(Ip<<(uint(dM)%32))
Iq= *_i32(a,uint32(B)+32)
Ir=19
i0=base.I64_extend_i32_s(Iq*Ir)
s7=base.I64_extend_i32_s(Iq)
Is= *_i32(a,uint32(B)+36)
wC=38
cq=base.I64_extend_i32_s(Is*wC)
wD= *_i32(a,uint32(B)+28)
Be=base.I64_extend_i32_s(wD<<(uint(dM)%32))
s8=base.I64_extend_i32_s(wA)
ql=base.I64_extend_i32_s(In)
qm=base.I64_extend_i32_s(wD*wC)
Bf=base.I64_extend_i32_s(wD)
afl=co*fv+ql*ql+cp*fw+qm*Bf+i0*base.I64_extend_i32_s(wB<<(uint(dM)%32))+cq*lm
i1=33554432
afm=afl+i1
i2=26
afn=co*fw+ll*Bd+s8*cp+i0*Be+cq*iZ+afm>>(uint(i2)%64)
qn=16777216
afo=afn+qn
qo=25
afp=fv*Bd+fw*ll+lm*co+iZ*cp+i0*s7+cq*Be+afo>>(uint(qo)%64)
afq=afp+i1
qp=4227858432
asP=afp-afq&qp
*_u32(a,uint32(B)+24)=uint32(asP)
afr=base.I64_extend_i32_s(Io)
Bg=base.I64_extend_i32_s(wB*Ir)
Bh=base.I64_extend_i32_s(Im<<(uint(dM)%32))
afs=base.I64_extend_i32_s(Ip)
aft=base.I64_extend_i32_s(wA*wC)*s8+afs*afs+Bg*Bh+fv*qm+i0*ll+co*cq
afu=aft+i1
afv=lm*Bg+cp*afr+fw*qm+i0*fv+cq*ql+afu>>(uint(i2)%64)
afw=afv+qn
afx=cp*ql+co*afr+Bg*iZ+lm*qm+i0*Bh+cq*fv+afw>>(uint(qo)%64)
afy=afx+i1
asQ=afx-afy&qp
*_u32(a,uint32(B)+8)=uint32(asQ)
afz=ll*s8+fw*fv+co*iZ+cp*Bf+cq*s7+afq>>(uint(i2)%64)
afA=afz+qn
qq=4261412864
asR=afz-afA&qq
*_u32(a,uint32(B)+28)=uint32(asR)
afB=cp*Bd+co*ql+iZ*qm+i0*lm+cq*fw+afy>>(uint(i2)%64)
afC=afB+qn
asS=afB-afC&qq
*_u32(a,uint32(B)+12)=uint32(asS)
afD=base.I64_extend_i32_s(Is)
afE=iZ*ll+fw*fw+fv*lm+co*Be+cp*s7+cq*afD+afA>>(uint(qo)%64)
afF=afE+i1
asT=afE-afF&qp
*_u32(a,uint32(B)+32)=uint32(asT)
afG= -67108864
afH=afl-afm&afG+afC>>(uint(qo)%64)
afI=afH+i1
asU=afn-afo&qq+int64(uint64(afI)>>(uint(i2)%64))
*_u32(a,uint32(B)+20)=uint32(asU)
asV=afH-afI&qp
*_u32(a,uint32(B)+16)=uint32(asV)
afJ=fv*iZ+s8*Bh+ll*Bf+co*s7+cp*afD+afF>>(uint(i2)%64)
afK=afJ+qn
asW=afJ-afK&qq
*_u32(a,uint32(B)+36)=uint32(asW)
afL=aft-afu&afG+afK>>(uint(qo)%64)*19
afM=afL+i1
asX=afv-afw&qq+int64(uint64(afM)>>(uint(i2)%64))
*_u32(a,uint32(B)+4)=uint32(asX)
asY=afL-afM&qp
*_u32(a,uint32(B))=uint32(asY)
C=b+48
It= *_i32(a,uint32(C)+12)
dN=1
fx=base.I64_extend_i32_s(It<<(uint(dN)%32))
Bi=base.I64_extend_i32_s(It)
Iu= *_i32(a,uint32(C)+16)
fy=base.I64_extend_i32_s(Iu)
Iv= *_i32(a,uint32(C)+8)
ln=base.I64_extend_i32_s(Iv<<(uint(dN)%32))
wE= *_i32(a,uint32(C)+20)
lo=base.I64_extend_i32_s(wE<<(uint(dN)%32))
Iw= *_i32(a,uint32(C)+4)
cr=base.I64_extend_i32_s(Iw<<(uint(dN)%32))
wF= *_i32(a,uint32(C)+24)
i3=base.I64_extend_i32_s(wF)
Ix= *_i32(a,uint32(C))
cs=base.I64_extend_i32_s(Ix<<(uint(dN)%32))
Iy= *_i32(a,uint32(C)+32)
Iz=19
i4=base.I64_extend_i32_s(Iy*Iz)
s9=base.I64_extend_i32_s(Iy)
IA= *_i32(a,uint32(C)+36)
wG=38
ct=base.I64_extend_i32_s(IA*wG)
wH= *_i32(a,uint32(C)+28)
Bj=base.I64_extend_i32_s(wH<<(uint(dN)%32))
ta=base.I64_extend_i32_s(wE)
qr=base.I64_extend_i32_s(Iv)
qs=base.I64_extend_i32_s(wH*wG)
Bk=base.I64_extend_i32_s(wH)
afN=cr*fx+qr*qr+cs*fy+qs*Bk+i4*base.I64_extend_i32_s(wF<<(uint(dN)%32))+ct*lo
i5=33554432
afO=afN+i5
i6=26
afP=cr*fy+ln*Bi+ta*cs+i4*Bj+ct*i3+afO>>(uint(i6)%64)
qt=16777216
afQ=afP+qt
qu=25
afR=fx*Bi+fy*ln+lo*cr+i3*cs+i4*s9+ct*Bj+afQ>>(uint(qu)%64)
afS=afR+i5
qv=4227858432
asZ=afR-afS&qv
*_u32(a,uint32(C)+24)=uint32(asZ)
afT=base.I64_extend_i32_s(Iw)
Bl=base.I64_extend_i32_s(wF*Iz)
Bm=base.I64_extend_i32_s(Iu<<(uint(dN)%32))
afU=base.I64_extend_i32_s(Ix)
afV=base.I64_extend_i32_s(wE*wG)*ta+afU*afU+Bl*Bm+fx*qs+i4*ln+cr*ct
afW=afV+i5
afX=lo*Bl+cs*afT+fy*qs+i4*fx+ct*qr+afW>>(uint(i6)%64)
afY=afX+qt
afZ=cs*qr+cr*afT+Bl*i3+lo*qs+i4*Bm+ct*fx+afY>>(uint(qu)%64)
af0=afZ+i5
as0=afZ-af0&qv
*_u32(a,uint32(C)+8)=uint32(as0)
af1=ln*ta+fy*fx+cr*i3+cs*Bk+ct*s9+afS>>(uint(i6)%64)
af2=af1+qt
qw=4261412864
as1=af1-af2&qw
*_u32(a,uint32(C)+28)=uint32(as1)
af3=cs*Bi+cr*qr+i3*qs+i4*lo+ct*fy+af0>>(uint(i6)%64)
af4=af3+qt
as2=af3-af4&qw
*_u32(a,uint32(C)+12)=uint32(as2)
af5=base.I64_extend_i32_s(IA)
af6=i3*ln+fy*fy+fx*lo+cr*Bj+cs*s9+ct*af5+af2>>(uint(qu)%64)
af7=af6+i5
as3=af6-af7&qv
*_u32(a,uint32(C)+32)=uint32(as3)
af8= -67108864
af9=afN-afO&af8+af4>>(uint(qu)%64)
aga=af9+i5
as4=afP-afQ&qw+int64(uint64(aga)>>(uint(i6)%64))
*_u32(a,uint32(C)+20)=uint32(as4)
as5=af9-aga&qv
*_u32(a,uint32(C)+16)=uint32(as5)
agb=fx*i3+ta*Bm+ln*Bk+cr*s9+cs*af5+af7>>(uint(i6)%64)
agc=agb+qt
as6=agb-agc&qw
*_u32(a,uint32(C)+36)=uint32(as6)
agd=afV-afW&af8+agc>>(uint(qu)%64)*19
age=agd+i5
as7=afX-afY&qw+int64(uint64(age)>>(uint(i6)%64))
*_u32(a,uint32(C)+4)=uint32(as7)
as8=agd-age&qv
*_u32(a,uint32(C))=uint32(as8)
O=b+96
S=b+48
Fn18302(m,O,S,O)
a=m.M
IB= *_i32(a,uint32(O)+12)
dO=1
fz=base.I64_extend_i32_s(IB<<(uint(dO)%32))
Bn=base.I64_extend_i32_s(IB)
IC= *_i32(a,uint32(O)+16)
fA=base.I64_extend_i32_s(IC)
ID= *_i32(a,uint32(O)+8)
lp=base.I64_extend_i32_s(ID<<(uint(dO)%32))
wI= *_i32(a,uint32(O)+20)
lq=base.I64_extend_i32_s(wI<<(uint(dO)%32))
IE= *_i32(a,uint32(O)+4)
cu=base.I64_extend_i32_s(IE<<(uint(dO)%32))
wJ= *_i32(a,uint32(O)+24)
i7=base.I64_extend_i32_s(wJ)
IF= *_i32(a,uint32(O))
cv=base.I64_extend_i32_s(IF<<(uint(dO)%32))
IG= *_i32(a,uint32(O)+32)
IH=19
i8=base.I64_extend_i32_s(IG*IH)
tb=base.I64_extend_i32_s(IG)
II= *_i32(a,uint32(O)+36)
wK=38
cw=base.I64_extend_i32_s(II*wK)
wL= *_i32(a,uint32(O)+28)
Bo=base.I64_extend_i32_s(wL<<(uint(dO)%32))
tc=base.I64_extend_i32_s(wI)
qx=base.I64_extend_i32_s(ID)
qy=base.I64_extend_i32_s(wL*wK)
Bp=base.I64_extend_i32_s(wL)
agf=cu*fz+qx*qx+cv*fA+qy*Bp+i8*base.I64_extend_i32_s(wJ<<(uint(dO)%32))+cw*lq
i9=33554432
agg=agf+i9
ja=26
agh=cu*fA+lp*Bn+tc*cv+i8*Bo+cw*i7+agg>>(uint(ja)%64)
qz=16777216
agi=agh+qz
qA=25
agj=fz*Bn+fA*lp+lq*cu+i7*cv+i8*tb+cw*Bo+agi>>(uint(qA)%64)
agk=agj+i9
qB=4227858432
as9=agj-agk&qB
*_u32(a,uint32(S)+24)=uint32(as9)
agl=base.I64_extend_i32_s(IE)
Bq=base.I64_extend_i32_s(wJ*IH)
Br=base.I64_extend_i32_s(IC<<(uint(dO)%32))
agm=base.I64_extend_i32_s(IF)
agn=base.I64_extend_i32_s(wI*wK)*tc+agm*agm+Bq*Br+fz*qy+i8*lp+cu*cw
ago=agn+i9
agp=lq*Bq+cv*agl+fA*qy+i8*fz+cw*qx+ago>>(uint(ja)%64)
agq=agp+qz
agr=cv*qx+cu*agl+Bq*i7+lq*qy+i8*Br+cw*fz+agq>>(uint(qA)%64)
ags=agr+i9
ata=agr-ags&qB
*_u32(a,uint32(S)+8)=uint32(ata)
agt=lp*tc+fA*fz+cu*i7+cv*Bp+cw*tb+agk>>(uint(ja)%64)
agu=agt+qz
qC=4261412864
atb=agt-agu&qC
*_u32(a,uint32(S)+28)=uint32(atb)
agv=cv*Bn+cu*qx+i7*qy+i8*lq+cw*fA+ags>>(uint(ja)%64)
agw=agv+qz
atc=agv-agw&qC
*_u32(a,uint32(S)+12)=uint32(atc)
agx=base.I64_extend_i32_s(II)
agy=i7*lp+fA*fA+fz*lq+cu*Bo+cv*tb+cw*agx+agu>>(uint(qA)%64)
agz=agy+i9
atd=agy-agz&qB
*_u32(a,uint32(S)+32)=uint32(atd)
agA= -67108864
agB=agf-agg&agA+agw>>(uint(qA)%64)
agC=agB+i9
ate=agh-agi&qC+int64(uint64(agC)>>(uint(ja)%64))
*_u32(a,uint32(S)+20)=uint32(ate)
atf=agB-agC&qB
*_u32(a,uint32(S)+16)=uint32(atf)
agD=fz*i7+tc*Br+lp*Bp+cu*tb+cv*agx+agz>>(uint(ja)%64)
agE=agD+qz
atg=agD-agE&qC
*_u32(a,uint32(S)+36)=uint32(atg)
agF=agn-ago&agA+agE>>(uint(qA)%64)*19
agG=agF+i9
ath=agp-agq&qC+int64(uint64(agG)>>(uint(ja)%64))
*_u32(a,uint32(S)+4)=uint32(ath)
ati=agF-agG&qB
*_u32(a,uint32(S))=uint32(ati)
IJ=49
for{D=b+48
IK= *_i32(a,uint32(D)+12)
dP=1
fB=base.I64_extend_i32_s(IK<<(uint(dP)%32))
Bs=base.I64_extend_i32_s(IK)
IL= *_i32(a,uint32(D)+16)
fC=base.I64_extend_i32_s(IL)
IM= *_i32(a,uint32(D)+8)
lr=base.I64_extend_i32_s(IM<<(uint(dP)%32))
wM= *_i32(a,uint32(D)+20)
ls=base.I64_extend_i32_s(wM<<(uint(dP)%32))
IN= *_i32(a,uint32(D)+4)
cx=base.I64_extend_i32_s(IN<<(uint(dP)%32))
wN= *_i32(a,uint32(D)+24)
jb=base.I64_extend_i32_s(wN)
IO= *_i32(a,uint32(D))
cy=base.I64_extend_i32_s(IO<<(uint(dP)%32))
IP= *_i32(a,uint32(D)+32)
IQ=19
jc=base.I64_extend_i32_s(IP*IQ)
td=base.I64_extend_i32_s(IP)
IR= *_i32(a,uint32(D)+36)
wO=38
cz=base.I64_extend_i32_s(IR*wO)
wP= *_i32(a,uint32(D)+28)
Bt=base.I64_extend_i32_s(wP<<(uint(dP)%32))
te=base.I64_extend_i32_s(wM)
qD=base.I64_extend_i32_s(IM)
qE=base.I64_extend_i32_s(wP*wO)
Bu=base.I64_extend_i32_s(wP)
agH=cx*fB+qD*qD+cy*fC+qE*Bu+jc*base.I64_extend_i32_s(wN<<(uint(dP)%32))+cz*ls
jd=33554432
agI=agH+jd
je=26
agJ=cx*fC+lr*Bs+te*cy+jc*Bt+cz*jb+agI>>(uint(je)%64)
qF=16777216
agK=agJ+qF
qG=25
agL=fB*Bs+fC*lr+ls*cx+jb*cy+jc*td+cz*Bt+agK>>(uint(qG)%64)
agM=agL+jd
qH=4227858432
atj=agL-agM&qH
*_u32(a,uint32(D)+24)=uint32(atj)
agN=base.I64_extend_i32_s(IN)
Bv=base.I64_extend_i32_s(wN*IQ)
Bw=base.I64_extend_i32_s(IL<<(uint(dP)%32))
agO=base.I64_extend_i32_s(IO)
agP=base.I64_extend_i32_s(wM*wO)*te+agO*agO+Bv*Bw+fB*qE+jc*lr+cx*cz
agQ=agP+jd
agR=ls*Bv+cy*agN+fC*qE+jc*fB+cz*qD+agQ>>(uint(je)%64)
agS=agR+qF
agT=cy*qD+cx*agN+Bv*jb+ls*qE+jc*Bw+cz*fB+agS>>(uint(qG)%64)
agU=agT+jd
atk=agT-agU&qH
*_u32(a,uint32(D)+8)=uint32(atk)
agV=lr*te+fC*fB+cx*jb+cy*Bu+cz*td+agM>>(uint(je)%64)
agW=agV+qF
qI=4261412864
atl=agV-agW&qI
*_u32(a,uint32(D)+28)=uint32(atl)
agX=cy*Bs+cx*qD+jb*qE+jc*ls+cz*fC+agU>>(uint(je)%64)
agY=agX+qF
atm=agX-agY&qI
*_u32(a,uint32(D)+12)=uint32(atm)
agZ=base.I64_extend_i32_s(IR)
ag0=jb*lr+fC*fC+fB*ls+cx*Bt+cy*td+cz*agZ+agW>>(uint(qG)%64)
ag1=ag0+jd
atn=ag0-ag1&qH
*_u32(a,uint32(D)+32)=uint32(atn)
ag2= -67108864
ag3=agH-agI&ag2+agY>>(uint(qG)%64)
ag4=ag3+jd
ato=agJ-agK&qI+int64(uint64(ag4)>>(uint(je)%64))
*_u32(a,uint32(D)+20)=uint32(ato)
atp=ag3-ag4&qH
*_u32(a,uint32(D)+16)=uint32(atp)
ag5=fB*jb+te*Bw+lr*Bu+cx*td+cy*agZ+ag1>>(uint(je)%64)
ag6=ag5+qF
atq=ag5-ag6&qI
*_u32(a,uint32(D)+36)=uint32(atq)
ag7=agP-agQ&ag2+ag6>>(uint(qG)%64)*19
ag8=ag7+jd
atr=agR-agS&qI+int64(uint64(ag8)>>(uint(je)%64))
*_u32(a,uint32(D)+4)=uint32(atr)
ats=ag7-ag8&qH
*_u32(a,uint32(D))=uint32(ats)
IS=IJ-1
if IS!=0{IJ=IS
continue
}
break
break
}
P=b+48
Fn18302(m,P,P,b+96)
a=m.M
IT= *_i32(a,uint32(P)+12)
dQ=1
fD=base.I64_extend_i32_s(IT<<(uint(dQ)%32))
Bx=base.I64_extend_i32_s(IT)
IU= *_i32(a,uint32(P)+16)
fE=base.I64_extend_i32_s(IU)
IV= *_i32(a,uint32(P)+8)
lt=base.I64_extend_i32_s(IV<<(uint(dQ)%32))
wQ= *_i32(a,uint32(P)+20)
lu=base.I64_extend_i32_s(wQ<<(uint(dQ)%32))
IW= *_i32(a,uint32(P)+4)
cA=base.I64_extend_i32_s(IW<<(uint(dQ)%32))
wR= *_i32(a,uint32(P)+24)
jf=base.I64_extend_i32_s(wR)
IX= *_i32(a,uint32(P))
cB=base.I64_extend_i32_s(IX<<(uint(dQ)%32))
IY= *_i32(a,uint32(P)+32)
IZ=19
jg=base.I64_extend_i32_s(IY*IZ)
tf=base.I64_extend_i32_s(IY)
I0= *_i32(a,uint32(P)+36)
wS=38
cC=base.I64_extend_i32_s(I0*wS)
wT= *_i32(a,uint32(P)+28)
By=base.I64_extend_i32_s(wT<<(uint(dQ)%32))
tg=base.I64_extend_i32_s(wQ)
qJ=base.I64_extend_i32_s(IV)
qK=base.I64_extend_i32_s(wT*wS)
Bz=base.I64_extend_i32_s(wT)
ag9=cA*fD+qJ*qJ+cB*fE+qK*Bz+jg*base.I64_extend_i32_s(wR<<(uint(dQ)%32))+cC*lu
jh=33554432
aha=ag9+jh
ji=26
ahb=cA*fE+lt*Bx+tg*cB+jg*By+cC*jf+aha>>(uint(ji)%64)
qL=16777216
ahc=ahb+qL
qM=25
ahd=fD*Bx+fE*lt+lu*cA+jf*cB+jg*tf+cC*By+ahc>>(uint(qM)%64)
ahe=ahd+jh
qN=4227858432
att=ahd-ahe&qN
*_u32(a,uint32(b)+24)=uint32(att)
ahf=base.I64_extend_i32_s(IW)
BA=base.I64_extend_i32_s(wR*IZ)
BB=base.I64_extend_i32_s(IU<<(uint(dQ)%32))
ahg=base.I64_extend_i32_s(IX)
ahh=base.I64_extend_i32_s(wQ*wS)*tg+ahg*ahg+BA*BB+fD*qK+jg*lt+cA*cC
ahi=ahh+jh
ahj=lu*BA+cB*ahf+fE*qK+jg*fD+cC*qJ+ahi>>(uint(ji)%64)
ahk=ahj+qL
ahl=cB*qJ+cA*ahf+BA*jf+lu*qK+jg*BB+cC*fD+ahk>>(uint(qM)%64)
ahm=ahl+jh
atu=ahl-ahm&qN
*_u32(a,uint32(b)+8)=uint32(atu)
ahn=lt*tg+fE*fD+cA*jf+cB*Bz+cC*tf+ahe>>(uint(ji)%64)
aho=ahn+qL
qO=4261412864
atv=ahn-aho&qO
*_u32(a,uint32(b)+28)=uint32(atv)
ahp=cB*Bx+cA*qJ+jf*qK+jg*lu+cC*fE+ahm>>(uint(ji)%64)
ahq=ahp+qL
atw=ahp-ahq&qO
*_u32(a,uint32(b)+12)=uint32(atw)
ahr=base.I64_extend_i32_s(I0)
ahs=jf*lt+fE*fE+fD*lu+cA*By+cB*tf+cC*ahr+aho>>(uint(qM)%64)
aht=ahs+jh
atx=ahs-aht&qN
*_u32(a,uint32(b)+32)=uint32(atx)
ahu= -67108864
ahv=ag9-aha&ahu+ahq>>(uint(qM)%64)
ahw=ahv+jh
aty=ahb-ahc&qO+int64(uint64(ahw)>>(uint(ji)%64))
*_u32(a,uint32(b)+20)=uint32(aty)
atz=ahv-ahw&qN
*_u32(a,uint32(b)+16)=uint32(atz)
ahx=fD*jf+tg*BB+lt*Bz+cA*tf+cB*ahr+aht>>(uint(ji)%64)
ahy=ahx+qL
atA=ahx-ahy&qO
*_u32(a,uint32(b)+36)=uint32(atA)
ahz=ahh-ahi&ahu+ahy>>(uint(qM)%64)*19
ahA=ahz+jh
atB=ahj-ahk&qO+int64(uint64(ahA)>>(uint(ji)%64))
*_u32(a,uint32(b)+4)=uint32(atB)
atC=ahz-ahA&qN
*_u32(a,uint32(b))=uint32(atC)
I1=99
for{I2= *_i32(a,uint32(b)+12)
dR=1
fF=base.I64_extend_i32_s(I2<<(uint(dR)%32))
BC=base.I64_extend_i32_s(I2)
I3= *_i32(a,uint32(b)+16)
fG=base.I64_extend_i32_s(I3)
I4= *_i32(a,uint32(b)+8)
lv=base.I64_extend_i32_s(I4<<(uint(dR)%32))
wU= *_i32(a,uint32(b)+20)
lw=base.I64_extend_i32_s(wU<<(uint(dR)%32))
I5= *_i32(a,uint32(b)+4)
cD=base.I64_extend_i32_s(I5<<(uint(dR)%32))
wV= *_i32(a,uint32(b)+24)
jj=base.I64_extend_i32_s(wV)
I6= *_i32(a,uint32(b))
cE=base.I64_extend_i32_s(I6<<(uint(dR)%32))
I7= *_i32(a,uint32(b)+32)
I8=19
jk=base.I64_extend_i32_s(I7*I8)
th=base.I64_extend_i32_s(I7)
I9= *_i32(a,uint32(b)+36)
wW=38
cF=base.I64_extend_i32_s(I9*wW)
wX= *_i32(a,uint32(b)+28)
BD=base.I64_extend_i32_s(wX<<(uint(dR)%32))
ti=base.I64_extend_i32_s(wU)
qP=base.I64_extend_i32_s(I4)
qQ=base.I64_extend_i32_s(wX*wW)
BE=base.I64_extend_i32_s(wX)
ahB=cD*fF+qP*qP+cE*fG+qQ*BE+jk*base.I64_extend_i32_s(wV<<(uint(dR)%32))+cF*lw
jl=33554432
ahC=ahB+jl
jm=26
ahD=cD*fG+lv*BC+ti*cE+jk*BD+cF*jj+ahC>>(uint(jm)%64)
qR=16777216
ahE=ahD+qR
qS=25
ahF=fF*BC+fG*lv+lw*cD+jj*cE+jk*th+cF*BD+ahE>>(uint(qS)%64)
ahG=ahF+jl
qT=4227858432
atD=ahF-ahG&qT
*_u32(a,uint32(b)+24)=uint32(atD)
ahH=base.I64_extend_i32_s(I5)
BF=base.I64_extend_i32_s(wV*I8)
BG=base.I64_extend_i32_s(I3<<(uint(dR)%32))
ahI=base.I64_extend_i32_s(I6)
ahJ=base.I64_extend_i32_s(wU*wW)*ti+ahI*ahI+BF*BG+fF*qQ+jk*lv+cD*cF
ahK=ahJ+jl
ahL=lw*BF+cE*ahH+fG*qQ+jk*fF+cF*qP+ahK>>(uint(jm)%64)
ahM=ahL+qR
ahN=cE*qP+cD*ahH+BF*jj+lw*qQ+jk*BG+cF*fF+ahM>>(uint(qS)%64)
ahO=ahN+jl
atE=ahN-ahO&qT
*_u32(a,uint32(b)+8)=uint32(atE)
ahP=lv*ti+fG*fF+cD*jj+cE*BE+cF*th+ahG>>(uint(jm)%64)
ahQ=ahP+qR
qU=4261412864
atF=ahP-ahQ&qU
*_u32(a,uint32(b)+28)=uint32(atF)
ahR=cE*BC+cD*qP+jj*qQ+jk*lw+cF*fG+ahO>>(uint(jm)%64)
ahS=ahR+qR
atG=ahR-ahS&qU
*_u32(a,uint32(b)+12)=uint32(atG)
ahT=base.I64_extend_i32_s(I9)
ahU=jj*lv+fG*fG+fF*lw+cD*BD+cE*th+cF*ahT+ahQ>>(uint(qS)%64)
ahV=ahU+jl
atH=ahU-ahV&qT
*_u32(a,uint32(b)+32)=uint32(atH)
ahW= -67108864
ahX=ahB-ahC&ahW+ahS>>(uint(qS)%64)
ahY=ahX+jl
atI=ahD-ahE&qU+int64(uint64(ahY)>>(uint(jm)%64))
*_u32(a,uint32(b)+20)=uint32(atI)
atJ=ahX-ahY&qT
*_u32(a,uint32(b)+16)=uint32(atJ)
ahZ=fF*jj+ti*BG+lv*BE+cD*th+cE*ahT+ahV>>(uint(jm)%64)
ah0=ahZ+qR
atK=ahZ-ah0&qU
*_u32(a,uint32(b)+36)=uint32(atK)
ah1=ahJ-ahK&ahW+ah0>>(uint(qS)%64)*19
ah2=ah1+jl
atL=ahL-ahM&qU+int64(uint64(ah2)>>(uint(jm)%64))
*_u32(a,uint32(b)+4)=uint32(atL)
atM=ah1-ah2&qT
*_u32(a,uint32(b))=uint32(atM)
Ja=I1-1
if Ja!=0{I1=Ja
continue
}
break
break
}
d=b+48
Fn18302(m,d,b,d)
a=m.M
Jb= *_i32(a,uint32(d)+12)
dS=1
fH=base.I64_extend_i32_s(Jb<<(uint(dS)%32))
BH=base.I64_extend_i32_s(Jb)
Jc= *_i32(a,uint32(d)+16)
fI=base.I64_extend_i32_s(Jc)
Jd= *_i32(a,uint32(d)+8)
lx=base.I64_extend_i32_s(Jd<<(uint(dS)%32))
wY= *_i32(a,uint32(d)+20)
ly=base.I64_extend_i32_s(wY<<(uint(dS)%32))
Je= *_i32(a,uint32(d)+4)
cG=base.I64_extend_i32_s(Je<<(uint(dS)%32))
wZ= *_i32(a,uint32(d)+24)
jn=base.I64_extend_i32_s(wZ)
Jf= *_i32(a,uint32(d))
cH=base.I64_extend_i32_s(Jf<<(uint(dS)%32))
Jg= *_i32(a,uint32(d)+32)
Jh=19
jo=base.I64_extend_i32_s(Jg*Jh)
tj=base.I64_extend_i32_s(Jg)
Ji= *_i32(a,uint32(d)+36)
w0=38
cI=base.I64_extend_i32_s(Ji*w0)
w1= *_i32(a,uint32(d)+28)
BI=base.I64_extend_i32_s(w1<<(uint(dS)%32))
tk=base.I64_extend_i32_s(wY)
qV=base.I64_extend_i32_s(Jd)
qW=base.I64_extend_i32_s(w1*w0)
BJ=base.I64_extend_i32_s(w1)
ah3=cG*fH+qV*qV+cH*fI+qW*BJ+jo*base.I64_extend_i32_s(wZ<<(uint(dS)%32))+cI*ly
jp=33554432
ah4=ah3+jp
jq=26
ah5=cG*fI+lx*BH+tk*cH+jo*BI+cI*jn+ah4>>(uint(jq)%64)
qX=16777216
ah6=ah5+qX
qY=25
ah7=fH*BH+fI*lx+ly*cG+jn*cH+jo*tj+cI*BI+ah6>>(uint(qY)%64)
ah8=ah7+jp
qZ=4227858432
atN=ah7-ah8&qZ
*_u32(a,uint32(d)+24)=uint32(atN)
ah9=base.I64_extend_i32_s(Je)
BK=base.I64_extend_i32_s(wZ*Jh)
BL=base.I64_extend_i32_s(Jc<<(uint(dS)%32))
aia=base.I64_extend_i32_s(Jf)
aib=base.I64_extend_i32_s(wY*w0)*tk+aia*aia+BK*BL+fH*qW+jo*lx+cG*cI
aic=aib+jp
aid=ly*BK+cH*ah9+fI*qW+jo*fH+cI*qV+aic>>(uint(jq)%64)
aie=aid+qX
aif=cH*qV+cG*ah9+BK*jn+ly*qW+jo*BL+cI*fH+aie>>(uint(qY)%64)
aig=aif+jp
atO=aif-aig&qZ
*_u32(a,uint32(d)+8)=uint32(atO)
aih=lx*tk+fI*fH+cG*jn+cH*BJ+cI*tj+ah8>>(uint(jq)%64)
aii=aih+qX
q0=4261412864
atP=aih-aii&q0
*_u32(a,uint32(d)+28)=uint32(atP)
aij=cH*BH+cG*qV+jn*qW+jo*ly+cI*fI+aig>>(uint(jq)%64)
aik=aij+qX
atQ=aij-aik&q0
*_u32(a,uint32(d)+12)=uint32(atQ)
ail=base.I64_extend_i32_s(Ji)
aim=jn*lx+fI*fI+fH*ly+cG*BI+cH*tj+cI*ail+aii>>(uint(qY)%64)
ain=aim+jp
atR=aim-ain&qZ
*_u32(a,uint32(d)+32)=uint32(atR)
aio= -67108864
aip=ah3-ah4&aio+aik>>(uint(qY)%64)
aiq=aip+jp
atS=ah5-ah6&q0+int64(uint64(aiq)>>(uint(jq)%64))
*_u32(a,uint32(d)+20)=uint32(atS)
atT=aip-aiq&qZ
*_u32(a,uint32(d)+16)=uint32(atT)
air=fH*jn+tk*BL+lx*BJ+cG*tj+cH*ail+ain>>(uint(jq)%64)
ais=air+qX
atU=air-ais&q0
*_u32(a,uint32(d)+36)=uint32(atU)
ait=aib-aic&aio+ais>>(uint(qY)%64)*19
aiu=ait+jp
atV=aid-aie&q0+int64(uint64(aiu)>>(uint(jq)%64))
*_u32(a,uint32(d)+4)=uint32(atV)
atW=ait-aiu&qZ
*_u32(a,uint32(d))=uint32(atW)
Jj=49
for{E=b+48
Jk= *_i32(a,uint32(E)+12)
dT=1
fJ=base.I64_extend_i32_s(Jk<<(uint(dT)%32))
BM=base.I64_extend_i32_s(Jk)
Jl= *_i32(a,uint32(E)+16)
fK=base.I64_extend_i32_s(Jl)
Jm= *_i32(a,uint32(E)+8)
lz=base.I64_extend_i32_s(Jm<<(uint(dT)%32))
w2= *_i32(a,uint32(E)+20)
lA=base.I64_extend_i32_s(w2<<(uint(dT)%32))
Jn= *_i32(a,uint32(E)+4)
cJ=base.I64_extend_i32_s(Jn<<(uint(dT)%32))
w3= *_i32(a,uint32(E)+24)
jr=base.I64_extend_i32_s(w3)
Jo= *_i32(a,uint32(E))
cK=base.I64_extend_i32_s(Jo<<(uint(dT)%32))
Jp= *_i32(a,uint32(E)+32)
Jq=19
js=base.I64_extend_i32_s(Jp*Jq)
tl=base.I64_extend_i32_s(Jp)
Jr= *_i32(a,uint32(E)+36)
w4=38
cL=base.I64_extend_i32_s(Jr*w4)
w5= *_i32(a,uint32(E)+28)
BN=base.I64_extend_i32_s(w5<<(uint(dT)%32))
tm=base.I64_extend_i32_s(w2)
q1=base.I64_extend_i32_s(Jm)
q2=base.I64_extend_i32_s(w5*w4)
BO=base.I64_extend_i32_s(w5)
aiv=cJ*fJ+q1*q1+cK*fK+q2*BO+js*base.I64_extend_i32_s(w3<<(uint(dT)%32))+cL*lA
jt=33554432
aiw=aiv+jt
ju=26
aix=cJ*fK+lz*BM+tm*cK+js*BN+cL*jr+aiw>>(uint(ju)%64)
q3=16777216
aiy=aix+q3
q4=25
aiz=fJ*BM+fK*lz+lA*cJ+jr*cK+js*tl+cL*BN+aiy>>(uint(q4)%64)
aiA=aiz+jt
q5=4227858432
atX=aiz-aiA&q5
*_u32(a,uint32(E)+24)=uint32(atX)
aiB=base.I64_extend_i32_s(Jn)
BP=base.I64_extend_i32_s(w3*Jq)
BQ=base.I64_extend_i32_s(Jl<<(uint(dT)%32))
aiC=base.I64_extend_i32_s(Jo)
aiD=base.I64_extend_i32_s(w2*w4)*tm+aiC*aiC+BP*BQ+fJ*q2+js*lz+cJ*cL
aiE=aiD+jt
aiF=lA*BP+cK*aiB+fK*q2+js*fJ+cL*q1+aiE>>(uint(ju)%64)
aiG=aiF+q3
aiH=cK*q1+cJ*aiB+BP*jr+lA*q2+js*BQ+cL*fJ+aiG>>(uint(q4)%64)
aiI=aiH+jt
atY=aiH-aiI&q5
*_u32(a,uint32(E)+8)=uint32(atY)
aiJ=lz*tm+fK*fJ+cJ*jr+cK*BO+cL*tl+aiA>>(uint(ju)%64)
aiK=aiJ+q3
q6=4261412864
atZ=aiJ-aiK&q6
*_u32(a,uint32(E)+28)=uint32(atZ)
aiL=cK*BM+cJ*q1+jr*q2+js*lA+cL*fK+aiI>>(uint(ju)%64)
aiM=aiL+q3
at0=aiL-aiM&q6
*_u32(a,uint32(E)+12)=uint32(at0)
aiN=base.I64_extend_i32_s(Jr)
aiO=jr*lz+fK*fK+fJ*lA+cJ*BN+cK*tl+cL*aiN+aiK>>(uint(q4)%64)
aiP=aiO+jt
at1=aiO-aiP&q5
*_u32(a,uint32(E)+32)=uint32(at1)
aiQ= -67108864
aiR=aiv-aiw&aiQ+aiM>>(uint(q4)%64)
aiS=aiR+jt
at2=aix-aiy&q6+int64(uint64(aiS)>>(uint(ju)%64))
*_u32(a,uint32(E)+20)=uint32(at2)
at3=aiR-aiS&q5
*_u32(a,uint32(E)+16)=uint32(at3)
aiT=fJ*jr+tm*BQ+lz*BO+cJ*tl+cK*aiN+aiP>>(uint(ju)%64)
aiU=aiT+q3
at4=aiT-aiU&q6
*_u32(a,uint32(E)+36)=uint32(at4)
aiV=aiD-aiE&aiQ+aiU>>(uint(q4)%64)*19
aiW=aiV+jt
at5=aiF-aiG&q6+int64(uint64(aiW)>>(uint(ju)%64))
*_u32(a,uint32(E)+4)=uint32(at5)
at6=aiV-aiW&q5
*_u32(a,uint32(E))=uint32(at6)
Js=Jj-1
if Js!=0{Jj=Js
continue
}
break
break
}
e=b+96
Fn18302(m,e,b+48,e)
a=m.M
Jt= *_i32(a,uint32(e)+12)
dU=1
fL=base.I64_extend_i32_s(Jt<<(uint(dU)%32))
BR=base.I64_extend_i32_s(Jt)
Ju= *_i32(a,uint32(e)+16)
fM=base.I64_extend_i32_s(Ju)
Jv= *_i32(a,uint32(e)+8)
lB=base.I64_extend_i32_s(Jv<<(uint(dU)%32))
w6= *_i32(a,uint32(e)+20)
lC=base.I64_extend_i32_s(w6<<(uint(dU)%32))
Jw= *_i32(a,uint32(e)+4)
cM=base.I64_extend_i32_s(Jw<<(uint(dU)%32))
w7= *_i32(a,uint32(e)+24)
jv=base.I64_extend_i32_s(w7)
Jx= *_i32(a,uint32(e))
cN=base.I64_extend_i32_s(Jx<<(uint(dU)%32))
Jy= *_i32(a,uint32(e)+32)
Jz=19
jw=base.I64_extend_i32_s(Jy*Jz)
tn=base.I64_extend_i32_s(Jy)
JA= *_i32(a,uint32(e)+36)
w8=38
cO=base.I64_extend_i32_s(JA*w8)
w9= *_i32(a,uint32(e)+28)
BS=base.I64_extend_i32_s(w9<<(uint(dU)%32))
to=base.I64_extend_i32_s(w6)
q7=base.I64_extend_i32_s(Jv)
q8=base.I64_extend_i32_s(w9*w8)
BT=base.I64_extend_i32_s(w9)
aiX=cM*fL+q7*q7+cN*fM+q8*BT+jw*base.I64_extend_i32_s(w7<<(uint(dU)%32))+cO*lC
jx=33554432
aiY=aiX+jx
jy=26
aiZ=cM*fM+lB*BR+to*cN+jw*BS+cO*jv+aiY>>(uint(jy)%64)
q9=16777216
ai0=aiZ+q9
ra=25
ai1=fL*BR+fM*lB+lC*cM+jv*cN+jw*tn+cO*BS+ai0>>(uint(ra)%64)
ai2=ai1+jx
rb=4227858432
at7=ai1-ai2&rb
*_u32(a,uint32(e)+24)=uint32(at7)
ai3=base.I64_extend_i32_s(Jw)
BU=base.I64_extend_i32_s(w7*Jz)
BV=base.I64_extend_i32_s(Ju<<(uint(dU)%32))
ai4=base.I64_extend_i32_s(Jx)
ai5=base.I64_extend_i32_s(w6*w8)*to+ai4*ai4+BU*BV+fL*q8+jw*lB+cM*cO
ai6=ai5+jx
ai7=lC*BU+cN*ai3+fM*q8+jw*fL+cO*q7+ai6>>(uint(jy)%64)
ai8=ai7+q9
ai9=cN*q7+cM*ai3+BU*jv+lC*q8+jw*BV+cO*fL+ai8>>(uint(ra)%64)
aja=ai9+jx
at8=ai9-aja&rb
*_u32(a,uint32(e)+8)=uint32(at8)
ajb=lB*to+fM*fL+cM*jv+cN*BT+cO*tn+ai2>>(uint(jy)%64)
ajc=ajb+q9
rc=4261412864
at9=ajb-ajc&rc
*_u32(a,uint32(e)+28)=uint32(at9)
ajd=cN*BR+cM*q7+jv*q8+jw*lC+cO*fM+aja>>(uint(jy)%64)
aje=ajd+q9
aua=ajd-aje&rc
*_u32(a,uint32(e)+12)=uint32(aua)
ajf=base.I64_extend_i32_s(JA)
ajg=jv*lB+fM*fM+fL*lC+cM*BS+cN*tn+cO*ajf+ajc>>(uint(ra)%64)
ajh=ajg+jx
aub=ajg-ajh&rb
*_u32(a,uint32(e)+32)=uint32(aub)
aji= -67108864
ajj=aiX-aiY&aji+aje>>(uint(ra)%64)
ajk=ajj+jx
auc=aiZ-ai0&rc+int64(uint64(ajk)>>(uint(jy)%64))
*_u32(a,uint32(e)+20)=uint32(auc)
aud=ajj-ajk&rb
*_u32(a,uint32(e)+16)=uint32(aud)
ajl=fL*jv+to*BV+lB*BT+cM*tn+cN*ajf+ajh>>(uint(jy)%64)
ajm=ajl+q9
aue=ajl-ajm&rc
*_u32(a,uint32(e)+36)=uint32(aue)
ajn=ai5-ai6&aji+ajm>>(uint(ra)%64)*19
ajo=ajn+jx
auf=ai7-ai8&rc+int64(uint64(ajo)>>(uint(jy)%64))
*_u32(a,uint32(e)+4)=uint32(auf)
aug=ajn-ajo&rb
*_u32(a,uint32(e))=uint32(aug)
F=b+96
JB= *_i32(a,uint32(F)+12)
dV=1
fN=base.I64_extend_i32_s(JB<<(uint(dV)%32))
BW=base.I64_extend_i32_s(JB)
JC= *_i32(a,uint32(F)+16)
fO=base.I64_extend_i32_s(JC)
JD= *_i32(a,uint32(F)+8)
lD=base.I64_extend_i32_s(JD<<(uint(dV)%32))
xa= *_i32(a,uint32(F)+20)
lE=base.I64_extend_i32_s(xa<<(uint(dV)%32))
JE= *_i32(a,uint32(F)+4)
cP=base.I64_extend_i32_s(JE<<(uint(dV)%32))
xb= *_i32(a,uint32(F)+24)
jz=base.I64_extend_i32_s(xb)
JF= *_i32(a,uint32(F))
cQ=base.I64_extend_i32_s(JF<<(uint(dV)%32))
JG= *_i32(a,uint32(F)+32)
JH=19
jA=base.I64_extend_i32_s(JG*JH)
tp=base.I64_extend_i32_s(JG)
JI= *_i32(a,uint32(F)+36)
xc=38
cR=base.I64_extend_i32_s(JI*xc)
xd= *_i32(a,uint32(F)+28)
BX=base.I64_extend_i32_s(xd<<(uint(dV)%32))
tq=base.I64_extend_i32_s(xa)
rd=base.I64_extend_i32_s(JD)
re=base.I64_extend_i32_s(xd*xc)
BY=base.I64_extend_i32_s(xd)
ajp=cP*fN+rd*rd+cQ*fO+re*BY+jA*base.I64_extend_i32_s(xb<<(uint(dV)%32))+cR*lE
jB=33554432
ajq=ajp+jB
jC=26
ajr=cP*fO+lD*BW+tq*cQ+jA*BX+cR*jz+ajq>>(uint(jC)%64)
rf=16777216
ajs=ajr+rf
rg=25
ajt=fN*BW+fO*lD+lE*cP+jz*cQ+jA*tp+cR*BX+ajs>>(uint(rg)%64)
aju=ajt+jB
rh=4227858432
auh=ajt-aju&rh
*_u32(a,uint32(F)+24)=uint32(auh)
ajv=base.I64_extend_i32_s(JE)
BZ=base.I64_extend_i32_s(xb*JH)
B0=base.I64_extend_i32_s(JC<<(uint(dV)%32))
ajw=base.I64_extend_i32_s(JF)
ajx=base.I64_extend_i32_s(xa*xc)*tq+ajw*ajw+BZ*B0+fN*re+jA*lD+cP*cR
ajy=ajx+jB
ajz=lE*BZ+cQ*ajv+fO*re+jA*fN+cR*rd+ajy>>(uint(jC)%64)
ajA=ajz+rf
ajB=cQ*rd+cP*ajv+BZ*jz+lE*re+jA*B0+cR*fN+ajA>>(uint(rg)%64)
ajC=ajB+jB
aui=ajB-ajC&rh
*_u32(a,uint32(F)+8)=uint32(aui)
ajD=lD*tq+fO*fN+cP*jz+cQ*BY+cR*tp+aju>>(uint(jC)%64)
ajE=ajD+rf
ri=4261412864
auj=ajD-ajE&ri
*_u32(a,uint32(F)+28)=uint32(auj)
ajF=cQ*BW+cP*rd+jz*re+jA*lE+cR*fO+ajC>>(uint(jC)%64)
ajG=ajF+rf
auk=ajF-ajG&ri
*_u32(a,uint32(F)+12)=uint32(auk)
ajH=base.I64_extend_i32_s(JI)
ajI=jz*lD+fO*fO+fN*lE+cP*BX+cQ*tp+cR*ajH+ajE>>(uint(rg)%64)
ajJ=ajI+jB
aul=ajI-ajJ&rh
*_u32(a,uint32(F)+32)=uint32(aul)
ajK= -67108864
ajL=ajp-ajq&ajK+ajG>>(uint(rg)%64)
ajM=ajL+jB
aum=ajr-ajs&ri+int64(uint64(ajM)>>(uint(jC)%64))
*_u32(a,uint32(F)+20)=uint32(aum)
aun=ajL-ajM&rh
*_u32(a,uint32(F)+16)=uint32(aun)
ajN=fN*jz+tq*B0+lD*BY+cP*tp+cQ*ajH+ajJ>>(uint(jC)%64)
ajO=ajN+rf
auo=ajN-ajO&ri
*_u32(a,uint32(F)+36)=uint32(auo)
ajP=ajx-ajy&ajK+ajO>>(uint(rg)%64)*19
ajQ=ajP+jB
aup=ajz-ajA&ri+int64(uint64(ajQ)>>(uint(jC)%64))
*_u32(a,uint32(F)+4)=uint32(aup)
auq=ajP-ajQ&rh
*_u32(a,uint32(F))=uint32(auq)
G=b+96
JJ= *_i32(a,uint32(G)+12)
dW=1
fP=base.I64_extend_i32_s(JJ<<(uint(dW)%32))
B1=base.I64_extend_i32_s(JJ)
JK= *_i32(a,uint32(G)+16)
fQ=base.I64_extend_i32_s(JK)
JL= *_i32(a,uint32(G)+8)
lF=base.I64_extend_i32_s(JL<<(uint(dW)%32))
xe= *_i32(a,uint32(G)+20)
lG=base.I64_extend_i32_s(xe<<(uint(dW)%32))
JM= *_i32(a,uint32(G)+4)
cS=base.I64_extend_i32_s(JM<<(uint(dW)%32))
xf= *_i32(a,uint32(G)+24)
jD=base.I64_extend_i32_s(xf)
JN= *_i32(a,uint32(G))
cT=base.I64_extend_i32_s(JN<<(uint(dW)%32))
JO= *_i32(a,uint32(G)+32)
JP=19
jE=base.I64_extend_i32_s(JO*JP)
tr=base.I64_extend_i32_s(JO)
JQ= *_i32(a,uint32(G)+36)
xg=38
cU=base.I64_extend_i32_s(JQ*xg)
xh= *_i32(a,uint32(G)+28)
B2=base.I64_extend_i32_s(xh<<(uint(dW)%32))
ts=base.I64_extend_i32_s(xe)
rj=base.I64_extend_i32_s(JL)
rk=base.I64_extend_i32_s(xh*xg)
B3=base.I64_extend_i32_s(xh)
ajR=cS*fP+rj*rj+cT*fQ+rk*B3+jE*base.I64_extend_i32_s(xf<<(uint(dW)%32))+cU*lG
jF=33554432
ajS=ajR+jF
jG=26
ajT=cS*fQ+lF*B1+ts*cT+jE*B2+cU*jD+ajS>>(uint(jG)%64)
rl=16777216
ajU=ajT+rl
rm=25
ajV=fP*B1+fQ*lF+lG*cS+jD*cT+jE*tr+cU*B2+ajU>>(uint(rm)%64)
ajW=ajV+jF
rn=4227858432
aur=ajV-ajW&rn
*_u32(a,uint32(G)+24)=uint32(aur)
ajX=base.I64_extend_i32_s(JM)
B4=base.I64_extend_i32_s(xf*JP)
B5=base.I64_extend_i32_s(JK<<(uint(dW)%32))
ajY=base.I64_extend_i32_s(JN)
ajZ=base.I64_extend_i32_s(xe*xg)*ts+ajY*ajY+B4*B5+fP*rk+jE*lF+cS*cU
aj0=ajZ+jF
aj1=lG*B4+cT*ajX+fQ*rk+jE*fP+cU*rj+aj0>>(uint(jG)%64)
aj2=aj1+rl
aj3=cT*rj+cS*ajX+B4*jD+lG*rk+jE*B5+cU*fP+aj2>>(uint(rm)%64)
aj4=aj3+jF
aus=aj3-aj4&rn
*_u32(a,uint32(G)+8)=uint32(aus)
aj5=lF*ts+fQ*fP+cS*jD+cT*B3+cU*tr+ajW>>(uint(jG)%64)
aj6=aj5+rl
ro=4261412864
aut=aj5-aj6&ro
*_u32(a,uint32(G)+28)=uint32(aut)
aj7=cT*B1+cS*rj+jD*rk+jE*lG+cU*fQ+aj4>>(uint(jG)%64)
aj8=aj7+rl
auu=aj7-aj8&ro
*_u32(a,uint32(G)+12)=uint32(auu)
aj9=base.I64_extend_i32_s(JQ)
aka=jD*lF+fQ*fQ+fP*lG+cS*B2+cT*tr+cU*aj9+aj6>>(uint(rm)%64)
akb=aka+jF
auv=aka-akb&rn
*_u32(a,uint32(G)+32)=uint32(auv)
akc= -67108864
akd=ajR-ajS&akc+aj8>>(uint(rm)%64)
ake=akd+jF
auw=ajT-ajU&ro+int64(uint64(ake)>>(uint(jG)%64))
*_u32(a,uint32(G)+20)=uint32(auw)
aux=akd-ake&rn
*_u32(a,uint32(G)+16)=uint32(aux)
akf=fP*jD+ts*B5+lF*B3+cS*tr+cT*aj9+akb>>(uint(jG)%64)
akg=akf+rl
auy=akf-akg&ro
*_u32(a,uint32(G)+36)=uint32(auy)
akh=ajZ-aj0&akc+akg>>(uint(rm)%64)*19
aki=akh+jF
auz=aj1-aj2&ro+int64(uint64(aki)>>(uint(jG)%64))
*_u32(a,uint32(G)+4)=uint32(auz)
auA=akh-aki&rn
*_u32(a,uint32(G))=uint32(auA)
H=b+96
JR= *_i32(a,uint32(H)+12)
dX=1
fR=base.I64_extend_i32_s(JR<<(uint(dX)%32))
B6=base.I64_extend_i32_s(JR)
JS= *_i32(a,uint32(H)+16)
fS=base.I64_extend_i32_s(JS)
JT= *_i32(a,uint32(H)+8)
lH=base.I64_extend_i32_s(JT<<(uint(dX)%32))
xi= *_i32(a,uint32(H)+20)
lI=base.I64_extend_i32_s(xi<<(uint(dX)%32))
JU= *_i32(a,uint32(H)+4)
cV=base.I64_extend_i32_s(JU<<(uint(dX)%32))
xj= *_i32(a,uint32(H)+24)
jH=base.I64_extend_i32_s(xj)
JV= *_i32(a,uint32(H))
cW=base.I64_extend_i32_s(JV<<(uint(dX)%32))
JW= *_i32(a,uint32(H)+32)
JX=19
jI=base.I64_extend_i32_s(JW*JX)
tt=base.I64_extend_i32_s(JW)
JY= *_i32(a,uint32(H)+36)
xk=38
cX=base.I64_extend_i32_s(JY*xk)
xl= *_i32(a,uint32(H)+28)
B7=base.I64_extend_i32_s(xl<<(uint(dX)%32))
tu=base.I64_extend_i32_s(xi)
rp=base.I64_extend_i32_s(JT)
rq=base.I64_extend_i32_s(xl*xk)
B8=base.I64_extend_i32_s(xl)
akj=cV*fR+rp*rp+cW*fS+rq*B8+jI*base.I64_extend_i32_s(xj<<(uint(dX)%32))+cX*lI
jJ=33554432
akk=akj+jJ
jK=26
akl=cV*fS+lH*B6+tu*cW+jI*B7+cX*jH+akk>>(uint(jK)%64)
rr=16777216
akm=akl+rr
rs=25
akn=fR*B6+fS*lH+lI*cV+jH*cW+jI*tt+cX*B7+akm>>(uint(rs)%64)
ako=akn+jJ
rt=4227858432
auB=akn-ako&rt
*_u32(a,uint32(H)+24)=uint32(auB)
akp=base.I64_extend_i32_s(JU)
B9=base.I64_extend_i32_s(xj*JX)
Ca=base.I64_extend_i32_s(JS<<(uint(dX)%32))
akq=base.I64_extend_i32_s(JV)
akr=base.I64_extend_i32_s(xi*xk)*tu+akq*akq+B9*Ca+fR*rq+jI*lH+cV*cX
aks=akr+jJ
akt=lI*B9+cW*akp+fS*rq+jI*fR+cX*rp+aks>>(uint(jK)%64)
aku=akt+rr
akv=cW*rp+cV*akp+B9*jH+lI*rq+jI*Ca+cX*fR+aku>>(uint(rs)%64)
akw=akv+jJ
auC=akv-akw&rt
*_u32(a,uint32(H)+8)=uint32(auC)
akx=lH*tu+fS*fR+cV*jH+cW*B8+cX*tt+ako>>(uint(jK)%64)
aky=akx+rr
ru=4261412864
auD=akx-aky&ru
*_u32(a,uint32(H)+28)=uint32(auD)
akz=cW*B6+cV*rp+jH*rq+jI*lI+cX*fS+akw>>(uint(jK)%64)
akA=akz+rr
auE=akz-akA&ru
*_u32(a,uint32(H)+12)=uint32(auE)
akB=base.I64_extend_i32_s(JY)
akC=jH*lH+fS*fS+fR*lI+cV*B7+cW*tt+cX*akB+aky>>(uint(rs)%64)
akD=akC+jJ
auF=akC-akD&rt
*_u32(a,uint32(H)+32)=uint32(auF)
akE= -67108864
akF=akj-akk&akE+akA>>(uint(rs)%64)
akG=akF+jJ
auG=akl-akm&ru+int64(uint64(akG)>>(uint(jK)%64))
*_u32(a,uint32(H)+20)=uint32(auG)
auH=akF-akG&rt
*_u32(a,uint32(H)+16)=uint32(auH)
akH=fR*jH+tu*Ca+lH*B8+cV*tt+cW*akB+akD>>(uint(jK)%64)
akI=akH+rr
auI=akH-akI&ru
*_u32(a,uint32(H)+36)=uint32(auI)
akJ=akr-aks&akE+akI>>(uint(rs)%64)*19
akK=akJ+jJ
auJ=akt-aku&ru+int64(uint64(akK)>>(uint(jK)%64))
*_u32(a,uint32(H)+4)=uint32(auJ)
auK=akJ-akK&rt
*_u32(a,uint32(H))=uint32(auK)
I=b+96
JZ= *_i32(a,uint32(I)+12)
dY=1
fT=base.I64_extend_i32_s(JZ<<(uint(dY)%32))
Cb=base.I64_extend_i32_s(JZ)
J0= *_i32(a,uint32(I)+16)
fU=base.I64_extend_i32_s(J0)
J1= *_i32(a,uint32(I)+8)
lJ=base.I64_extend_i32_s(J1<<(uint(dY)%32))
xm= *_i32(a,uint32(I)+20)
lK=base.I64_extend_i32_s(xm<<(uint(dY)%32))
J2= *_i32(a,uint32(I)+4)
cY=base.I64_extend_i32_s(J2<<(uint(dY)%32))
xn= *_i32(a,uint32(I)+24)
jL=base.I64_extend_i32_s(xn)
J3= *_i32(a,uint32(I))
cZ=base.I64_extend_i32_s(J3<<(uint(dY)%32))
J4= *_i32(a,uint32(I)+32)
J5=19
jM=base.I64_extend_i32_s(J4*J5)
tv=base.I64_extend_i32_s(J4)
J6= *_i32(a,uint32(I)+36)
xo=38
c0=base.I64_extend_i32_s(J6*xo)
xp= *_i32(a,uint32(I)+28)
Cc=base.I64_extend_i32_s(xp<<(uint(dY)%32))
tw=base.I64_extend_i32_s(xm)
rv=base.I64_extend_i32_s(J1)
rw=base.I64_extend_i32_s(xp*xo)
Cd=base.I64_extend_i32_s(xp)
akL=cY*fT+rv*rv+cZ*fU+rw*Cd+jM*base.I64_extend_i32_s(xn<<(uint(dY)%32))+c0*lK
jN=33554432
akM=akL+jN
jO=26
akN=cY*fU+lJ*Cb+tw*cZ+jM*Cc+c0*jL+akM>>(uint(jO)%64)
rx=16777216
akO=akN+rx
ry=25
akP=fT*Cb+fU*lJ+lK*cY+jL*cZ+jM*tv+c0*Cc+akO>>(uint(ry)%64)
akQ=akP+jN
rz=4227858432
auL=akP-akQ&rz
*_u32(a,uint32(I)+24)=uint32(auL)
akR=base.I64_extend_i32_s(J2)
Ce=base.I64_extend_i32_s(xn*J5)
Cf=base.I64_extend_i32_s(J0<<(uint(dY)%32))
akS=base.I64_extend_i32_s(J3)
akT=base.I64_extend_i32_s(xm*xo)*tw+akS*akS+Ce*Cf+fT*rw+jM*lJ+cY*c0
akU=akT+jN
akV=lK*Ce+cZ*akR+fU*rw+jM*fT+c0*rv+akU>>(uint(jO)%64)
akW=akV+rx
akX=cZ*rv+cY*akR+Ce*jL+lK*rw+jM*Cf+c0*fT+akW>>(uint(ry)%64)
akY=akX+jN
auM=akX-akY&rz
*_u32(a,uint32(I)+8)=uint32(auM)
akZ=lJ*tw+fU*fT+cY*jL+cZ*Cd+c0*tv+akQ>>(uint(jO)%64)
ak0=akZ+rx
rA=4261412864
auN=akZ-ak0&rA
*_u32(a,uint32(I)+28)=uint32(auN)
ak1=cZ*Cb+cY*rv+jL*rw+jM*lK+c0*fU+akY>>(uint(jO)%64)
ak2=ak1+rx
auO=ak1-ak2&rA
*_u32(a,uint32(I)+12)=uint32(auO)
ak3=base.I64_extend_i32_s(J6)
ak4=jL*lJ+fU*fU+fT*lK+cY*Cc+cZ*tv+c0*ak3+ak0>>(uint(ry)%64)
ak5=ak4+jN
auP=ak4-ak5&rz
*_u32(a,uint32(I)+32)=uint32(auP)
ak6= -67108864
ak7=akL-akM&ak6+ak2>>(uint(ry)%64)
ak8=ak7+jN
auQ=akN-akO&rA+int64(uint64(ak8)>>(uint(jO)%64))
*_u32(a,uint32(I)+20)=uint32(auQ)
auR=ak7-ak8&rz
*_u32(a,uint32(I)+16)=uint32(auR)
ak9=fT*jL+tw*Cf+lJ*Cd+cY*tv+cZ*ak3+ak5>>(uint(jO)%64)
ala=ak9+rx
auS=ak9-ala&rA
*_u32(a,uint32(I)+36)=uint32(auS)
alb=akT-akU&ak6+ala>>(uint(ry)%64)*19
alc=alb+jN
auT=akV-akW&rA+int64(uint64(alc)>>(uint(jO)%64))
*_u32(a,uint32(I)+4)=uint32(auT)
auU=alb-alc&rz
*_u32(a,uint32(I))=uint32(auU)
Fn18302(m,l0,b+96,b+144)
a=m.M
m.G0=b+192
return
}
func Fn18764(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,b,c,r,s,t,u,v,w,x,y,g,z,A int32
var B,C,D,E,F,G,H,I,J,K,L,h,N,d,e,i int32
var j,k,O,P,Q,R,f,S,T,U,l,V,W,X,Y,Z int32
var aa,ab,n int32
_,_,_,_=t,C,G,K
o=m.G0
p=m.G4
if o-p<65536{goto f
}
q=m.G0
b=q-16
m.G0=b
c=Fn18739(m,l0,4)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if c==0{goto d
}
s= *_i32(a,uint32(c)+16)
if s!=0{goto d
}
t=Fn18804(m,12)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn19045(m,2,11618,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn19045(m,1,11619,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(c)+8)
y= *_i32(a,uint32(x))
if base.B2i32(y==1)==0{goto c
}
g=Fn18767(m,c,0,9207618)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if g==0{goto c
}
A= *_i32(a,uint32(c)+8)
B= *_i32(a,uint32(A))
if B==1{goto g
}
h:E= *_i32(a,uint32(c)+8)
F= *_i32(a,uint32(E))
if F==1{goto i
}
j:I= *_i32(a,uint32(c)+8)
J= *_i32(a,uint32(I))
if base.B2i32(J==1)==0{goto c
}
K=Fn18767(m,c,g,9431173)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:h=0
k:if uint32(h)<=14{goto l
}
d=0
m:e=0
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=e
i=b+12
j=b+8
k=b+4
if d==e{goto e
}
if i!=0{goto n
}
o:if j!=0{goto p
}
q:if k!=0{goto r
}
s:if b!=0{goto t
}
e:f= *_i32(a,uint32(b)+12)
if f==0{goto b
}
S=int32(*_u8(a,uint32(b)+4))
if S&1==0{goto u
}
if f==1172{goto v
}
Z= *_i32(a,uint32(b)+8)
aa= *_i32(a,uint32(b))
Fn18768(m,Z,f,aa,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:n=h+1
if n!=15{h=n
goto k
}
d:m.G0=b+16
return c
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:C=Fn18767(m,c,g,8549559)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto h
i:G=Fn18767(m,c,g,9207500)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto j
l:N= *_i32(a,uint32(h<<2)+uint32(_consts[85]))
d=N
goto m
n:O= *_i32(a,uint32(d))
*_i32(a,uint32(i))=O
goto o
p:P= *_i32(a,uint32(d)+4)
*_i32(a,uint32(j))=P
goto q
r:Q= *_i32(a,uint32(d)+8)
*_i32(a,uint32(k))=Q
goto s
t:R= *_i32(a,uint32(d)+12)
*_i32(a,uint32(b))=R
goto e
u:if f==920{goto w
}
l=f
x:V= *_i32(a,uint32(b))
Fn18768(m,0,l,V,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
w:Fn18768(m,0,920,9174540,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+12)
l=U
goto x
v:X= *_i32(a,uint32(b))
Fn18768(m,0,1172,X,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
goto b
}
func Fn18768(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,y,f,t,z,A,B,l,C,D,E,F,G,g,u,H int32
var I,J,n,h,K,L,N,O,P,b,v,Q,R,S,o,i int32
var T,U,V,W,X,j,w,Y,Z,aa,p,k,ab,ac,ad,ae int32
var af,c,x,ag,ah,ai,aj,ak,q,r,al,am,an,ao,ap,d int32
var aq,ar,s,as,at,au,av,aw int32
_=av
e=0
y=m.G0
f=y+ -64
m.G0=f
if l0==e{goto h
}
t=Fn19057(m,l0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if l3==0{goto i
}
l=l3
j:if t==0{g=e
goto d
}
C=int32(*_u8(a,uint32(t)))
if C==0{g=e
goto d
}
if l==0{g=e
goto d
}
D= *_i32(a,uint32(l)+8)
E= *_i32(a,uint32(D))
if base.B2i32(E==1)==0{g=e
goto d
}
F=Fn18767(m,l,0,t)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
g=F
d:u=Fn19058(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if l3==0{goto k
}
n=l3
l:h=0
if u==h{b=h
goto c
}
K=int32(*_u8(a,uint32(u)))
if K==0{b=h
goto c
}
if n==0{b=h
goto c
}
L= *_i32(a,uint32(n)+8)
N= *_i32(a,uint32(L))
if base.B2i32(N==1)==0{b=h
goto c
}
O=Fn18767(m,n,g,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b=O
c:if l1==0{d=b
goto b
}
v=Fn19057(m,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if l3==0{goto m
}
o=l3
n:i=0
if v==i{j=i
goto e
}
T=int32(*_u8(a,uint32(v)))
if T==0{j=i
goto e
}
if o==0{j=i
goto e
}
U= *_i32(a,uint32(o)+8)
V= *_i32(a,uint32(U))
if base.B2i32(V==1)==0{j=i
goto e
}
W=Fn18767(m,o,b,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j=W
e:w=Fn19058(m,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if l3==0{goto o
}
p=l3
p:k=0
if w==k{c=k
goto f
}
ab=int32(*_u8(a,uint32(w)))
if ab==0{c=k
goto f
}
if p==0{c=k
goto f
}
ac= *_i32(a,uint32(p)+8)
ad= *_i32(a,uint32(ac))
if base.B2i32(ad==1)==0{c=k
goto f
}
ae=Fn18767(m,p,j,w)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c=ae
f:x=Fn19055(m,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if x==0{goto q
}
ah=Fn19064(m,f,50,x,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah<=0{goto r
}
if l3==0{goto s
}
q=l3
t:r=0
al=int32(*_u8(a,uint32(f)))
if al==r{d=r
goto b
}
if q==0{d=r
goto b
}
am= *_i32(a,uint32(q)+8)
an= *_i32(a,uint32(am))
if base.B2i32(an==1)==0{d=r
goto b
}
ao=Fn18767(m,q,c,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d=ao
b:if l2==0{goto g
}
if l3==0{goto u
}
s=l3
v:as=int32(*_u8(a,uint32(l2)))
if as==0{goto g
}
if s==0{goto g
}
at= *_i32(a,uint32(s)+8)
au= *_i32(a,uint32(at))
if base.B2i32(au==1)==0{goto g
}
av=Fn18767(m,s,d,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
g:m.G0=f- -64
return
h:b=0
goto c
a:return
i:A=Fn18764(m,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=A
goto j
k:I=Fn18764(m,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=I
goto l
m:R=Fn18764(m,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
o=R
goto n
o:Z=Fn18764(m,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
p=Z
goto p
q:d=c
goto b
r:d=c
goto b
s:aj=Fn18764(m,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
q=aj
goto t
u:aq=Fn18764(m,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
s=aq
goto v
}
func Fn20545(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,aj,b,R,S,c,f,e,g,h,i,j,k,l,u,v int32
var w,x,y,z,A,ak,al,T,U,V,am,L,an,W,X,ao int32
var N,ap,aq,ar,I,as,at,au,B,C,D,E,F,G,H,n int32
var o,p,q,r,s,t,Y,Z,J,aa,av,aw,ax,ab,ay,az int32
var aA,ac,aB,aC,aD,ad,aE,aF,aG,ae,aH,aI,aJ,af,aK,aL int32
var aM,ag,ah,aN,aO,aP,aQ,K,aR,aS,O,aT,P,ai int32
var Q int64
d=0
aj=m.G0
b=aj-48
m.G0=b
if l0==d{goto f
}
R=0
*_i32(a,uint32(b)+40)=R
Q=0
*_i64(a,uint32(b)+32)=Q
*_i64(a,uint32(b)+24)=Q
*_i64(a,uint32(b)+16)=Q
if l1==R{goto g
}
S= *_i32(a,uint32(l1))
if S==0{goto g
}
c=l1
f=d
e=S
g=d
h=d
i=d
j=d
k=d
l=d
u=d
v=d
w=d
x=d
y=d
z=d
A=d
l:ak=int32(*_u8(a,uint32(e)))
switch ak-105{case 0:goto m
default:B=f
C=g
D=h
E=i
F=j
G=k
H=l
n=u
o=v
p=w
q=x
r=y
s=z
t=A
case 2:goto n
case 5:goto o
case 7:goto p
case 11:goto q
case 12:goto r
}
b:Y=c+20
Z= *_i32(a,uint32(Y))
if Z!=0{c=Y
f=B
e=Z
g=C
h=D
i=E
j=F
k=G
l=H
u=n
v=o
w=p
x=q
y=r
z=s
A=t
goto l
}
*_i32(a,uint32(b)+28)=q
*_i32(a,uint32(b)+24)=r
*_i32(a,uint32(b)+40)=s
*_i32(a,uint32(b)+32)=o
*_i32(a,uint32(b)+16)=p
*_i32(a,uint32(b)+36)=t
*_i32(a,uint32(b)+20)=n
g:J=b+16
aa= *_i32(a,uint32(J)+4)
if aa==0{goto h
}
av= *_i32(a,uint32(l0)+64)
aw=Fn18902(m,aa,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto h
}
K=561
e:Fn17928(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn17929(m,9125473,K,8568793)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
O=0
Fn17930(m,57,104,O,O)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
P=O
i:ai=P
s:m.G0=b+48
return ai
f:ai=0
goto s
c:B=f
C=g
D=h
E=i
F=j
G=k
H=l
n=u
o=v
p=w
q=x
r=y
s=z
t=A
goto b
d:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9110568,I,8675107)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b))=e
Fn17930(m,57,252,9040380,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto f
r:ar=Fn37990(m,8438283,e+1)
a=m.M
if ar!=0{goto c
}
if f==0{B=c
C=g
D=h
E=i
F=j
G=k
H=l
n=u
o=v
p=w
q=x
r=y
s=z
t=c
goto b
}
I=303
goto d
q:aq=Fn37990(m,9117988,e+1)
a=m.M
if aq!=0{goto c
}
if g==0{B=f
C=c
D=h
E=i
F=j
G=k
H=l
n=u
o=v
p=w
q=x
r=y
s=c
t=A
goto b
}
I=292
goto d
p:ap=Fn37990(m,8859250,e+1)
a=m.M
if ap!=0{goto c
}
if h==0{B=f
C=g
D=c
E=i
F=j
G=k
H=l
n=u
o=v
p=w
q=x
r=c
s=z
t=A
goto b
}
I=281
goto d
o:W=int32(*_u8(a,uint32(e)+1))
if W!=117{goto t
}
X=int32(*_u8(a,uint32(e)+2))
if X!=109{goto u
}
ao=int32(*_u8(a,uint32(e)+3))
N=ao
j:if N!=0{goto c
}
if k==0{B=f
C=g
D=h
E=i
F=j
G=c
H=l
n=u
o=v
p=w
q=c
r=y
s=z
t=A
goto b
}
I=270
goto d
n:an=Fn37990(m,8762351,e+1)
a=m.M
if an!=0{goto c
}
if i==0{B=f
C=g
D=h
E=c
F=j
G=k
H=l
n=u
o=v
p=c
q=x
r=y
s=z
t=A
goto b
}
I=259
goto d
m:al=int32(*_u8(a,uint32(e)+1))
if al!=118{goto c
}
T=int32(*_u8(a,uint32(e)+2))
if T!=0{goto v
}
if j==0{B=f
C=g
D=h
E=i
F=c
G=k
H=l
n=u
o=c
p=w
q=x
r=y
s=z
t=A
goto b
}
I=247
goto d
v:if T!=108{goto c
}
U=int32(*_u8(a,uint32(e)+3))
if U!=101{goto w
}
V=int32(*_u8(a,uint32(e)+4))
if V!=110{goto x
}
am=int32(*_u8(a,uint32(e)+5))
L=am
k:if L!=0{goto c
}
if l==0{B=f
C=g
D=h
E=i
F=j
G=k
H=c
n=c
o=v
p=w
q=x
r=y
s=z
t=A
goto b
}
I=238
goto d
w:L=101-U
goto k
x:L=110-V
goto k
t:N=117-W
goto j
u:N=109-X
goto j
a:return 0
h:ab= *_i32(a,uint32(J)+8)
if ab==0{goto y
}
ay=int32(*_u8(a,uint32(l0)+80))
az=Fn18902(m,ab,ay&1)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{K=566
goto e
}
y:ac= *_i32(a,uint32(J)+16)
if ac==0{goto z
}
aB= *_i32(a,uint32(l0)+64)
aC=Fn18932(m,ac,l0,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{K=572
goto e
}
z:ad= *_i32(a,uint32(J)+20)
if ad==0{goto A
}
aE= *_i32(a,uint32(l0)+64)
aF=Fn18932(m,ad,l0+32,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{K=578
goto e
}
A:ae= *_i32(a,uint32(J)+12)
if ae==0{goto B
}
aH= *_i32(a,uint32(l0)+108)
aI=Fn18902(m,ae,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI==0{K=583
goto e
}
B:af= *_i32(a,uint32(J))
if af==0{goto C
}
aK= *_i32(a,uint32(l0)+60)
aL=Fn18902(m,af,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{K=588
goto e
}
C:ag=1
ah= *_i32(a,uint32(J)+24)
if ah==0{P=ag
goto i
}
aN= *_i32(a,uint32(l0)+88)
aO= *_i32(a,uint32(l0)+96)
aP=Fn18924(m,ah,aN,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{P=ag
goto i
}
K=594
goto e
}
func Fn20933(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var Q,R,S,b,c,T,x,y,U,V,z,W,X,Y,Z,aa int32
var ab,j,ac,A,B,ad,o,ae,af,ag,ah,C,ai,D,aj,p int32
var ak,al,am,an,E,F,ao,ap,aq,G,ar,as,at,k,au,av int32
var aw,ax,ay,H,az,q,aA,aB,aC,aD,aE,aF,l,aG,aH,aI int32
var I,aJ,aK,r,aL,aM,aN,s,aO,J,aP,aQ,d,aR,aS,t int32
var n,aT,e,aU,aV,aW,aX,aY,aZ,f,g,K,a0,L,a1,h int32
var N,a2,a3,i,a4,u,a5,a6,a7,a8,v,w,a9,ba,bb,bc int32
var bd,O int32
var be,bf,bg,bh,bi,bj,P,bk,bl int64
_,_,_,_,_,_,_=aa,ag,al,av,aC,aE,aG
Q=m.G0
R=m.G4
if Q-R<65536{goto i
}
S=m.G0
b=S-128
m.G0=b
c=0
*_i32(a,uint32(b)+124)=c
*_i32(a,uint32(b)+116)=c
*_i32(a,uint32(l0)+264)=l2
*_i32(a,uint32(b)+112)=c
T= *_i32(a,uint32(l0)+260)
x= *_i32(a,uint32(T)+16)
if l2!=0{goto j
}
y= -1
k:if x&y==0{goto l
}
X= *_i32(a,uint32(l0))
Y=Fn21466(m,X,l1,b+124,b+116)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{d=c
goto b
}
aa=Fn17932(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if l2!=0{goto m
}
j=x
n:if j&1==0{goto e
}
ac= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+120)=ac
A= *_i32(a,uint32(l0)+260)
B= *_i32(a,uint32(A)+32)
if B!=0{goto o
}
C= *_i32(a,uint32(A)+20)
if C==0{goto p
}
ai= *_i32(a,uint32(b)+116)
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,0,b+120,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+112)=D
p=D
q:if p!=0{l=p
goto c
}
p:ak= *_i32(a,uint32(l0)+264)
if ak==0{goto e
}
al=Fn17935(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=c
b:aR= *_i32(a,uint32(b)+124)
Fn18829(m,aR,9118978,341)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
t=0
*_i32(a,uint32(b)+124)=t
if d==t{goto r
}
*_i32(a,uint32(b)+28)=2
n=b+32
*_i64(a,uint32(n)+12)= -4294967292
*_i32(a,uint32(n)+8)=b+28
*_i32(a,uint32(n)+4)=1
*_i32(a,uint32(n))=8922776
aT= *_i32(a,uint32(l0)+260)
e= *_i32(a,uint32(aT))
aU=int32(*_u8(a,uint32(e)))
if aU!=69{f=e
goto d
}
aV=int32(*_u8(a,uint32(e)+1))
if aV!=67{f=e
goto d
}
aW=int32(*_u8(a,uint32(e)+2))
if aW!=0{f=e
goto d
}
aX= *_i32(a,uint32(d)+32)
if aX&4!=0{goto s
}
aY= *_i32(a,uint32(l0)+260)
aZ= *_i32(a,uint32(aY))
f=aZ
d:g=b+8
K=0
if f==K{L=K
goto t
}
a0=Fn37997(m,f)
a=m.M
L=a0
t: *_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=L
*_i32(a,uint32(g)+8)=f
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=8916780
a1= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=a1
be= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=be
bf= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=bf
u:i=b+8
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=4
*_i32(a,uint32(i)+8)=b+112
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=8990795
a4= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+88)=a4
bi= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+80)=bi
bj= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=bj
u=b+8
*_i32(a,uint32(u)+16)=0
P=0
*_i64(a,uint32(u)+8)=P
*_i64(a,uint32(u))=P
a5= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+108)=a5
bk= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+100)=bk
bl= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+92)=bl
a6=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,b+32,l4)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8= *_i32(a,uint32(b)+112)
v=a8
w=a6
f:a9= *_i32(a,uint32(l0)+260)
ba= *_i32(a,uint32(a9)+48)
m.T0[ba].(func(*base.Module,int32))(m,v)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(b)+124)
Fn18829(m,bc,9118978,370)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
O=w
v:m.G0=b+128
return O
i:base.Wasm_trap_unreachable()
for{}
j:y=l2
goto k
l:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9118978,260,8983285)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
z=0
Fn17930(m,57,524550,z,z)
a=m.M
W=m.ExcPending
if W==0{O=c
goto v
}
a:return 0
c:aG=Fn17933(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(l0)+260)
I= *_i32(a,uint32(aI)+40)
if I!=0{goto w
}
s=l
x:aO= *_i32(a,uint32(l0)+260)
J= *_i32(a,uint32(aO)+44)
if J==0{goto y
}
m.T0[J].(func(*base.Module,int32,int32))(m,s,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(b)+112)
d=aQ
goto b
e:if j&2==0{goto g
}
an= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+120)=an
E= *_i32(a,uint32(l0)+260)
F= *_i32(a,uint32(E)+36)
if F!=0{goto z
}
G= *_i32(a,uint32(E)+24)
if G==0{goto A
}
ar= *_i32(a,uint32(b)+116)
as=m.T0[G].(func(*base.Module,int32,int32,int32)int32)(m,0,b+120,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
k=as
B: *_i32(a,uint32(b)+112)=k
if k!=0{l=k
goto c
}
A:au= *_i32(a,uint32(l0)+264)
if au==0{goto g
}
av=Fn17935(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=c
goto b
m:j=l2
goto n
o:ad= *_i32(a,uint32(b)+116)
o=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,b+120,ad,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+112)=o
af=int32(*_u8(a,uint32(l0)+268))
if af&1==0{p=o
goto q
}
ag=Fn17935(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
v=o
w=c
goto f
g:if j&132==0{goto h
}
ax= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+120)=ax
ay= *_i32(a,uint32(l0)+260)
H= *_i32(a,uint32(ay)+28)
if H!=0{goto C
}
D:aB= *_i32(a,uint32(l0)+264)
if aB==0{goto h
}
aC=Fn17935(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d=c
goto b
z:ao= *_i32(a,uint32(b)+116)
ap=m.T0[F].(func(*base.Module,int32,int32,int32)int32)(m,b+120,ao,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
k=ap
goto B
h:aE=Fn17935(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d=c
goto b
C:az= *_i32(a,uint32(b)+116)
q=m.T0[H].(func(*base.Module,int32,int32,int32)int32)(m,0,b+120,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(b)+112)=q
if q!=0{l=q
goto c
}
goto D
w:aJ=m.T0[I].(func(*base.Module,int32,int32)int32)(m,l,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
r= *_i32(a,uint32(b)+112)
if aJ==0{goto E
}
if r==0{d=c
goto b
}
s=r
goto x
E:aL= *_i32(a,uint32(l0)+260)
aM= *_i32(a,uint32(aL)+48)
m.T0[aM].(func(*base.Module,int32))(m,r)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+112)=0
d=c
goto b
y:d=s
goto b
r:v=t
w=1
goto f
s:h=b+8
N=9405206
a2=Fn37997(m,N)
a=m.M
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=a2
*_i32(a,uint32(h)+8)=N
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8916780
a3= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=a3
bg= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=bg
bh= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=bh
goto u
}
func Fn22563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var s,aC,x,aD,aE,F,aF,G,t,aG,aH,aI,X,aJ,Y,H int32
var r,p,u,aK,Z,e,aL,n,b,aM,aN,q,aO,aa,aP,o int32
var aQ,ab,ac,ad,d,aR,c,aS,ae,aT,aU,aV,aW,aX,aY,af int32
var aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,ag,ah,bb,y int32
var v,z,ai,aj,bc,ak,bd,al,be,bf,I,J,K,am,bg,bh int32
var an,ao,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt,bu,bv int32
var bw,L,bx,by,bz,bA,N,O,ap,g,h,i,j,k,l,bB int32
var bC,aq,bD,bE,bF,w,f,ar,as,bG,at,P,bH,A,au,B int32
var Q,R,av,aw,bI,bJ,S,T,U,ax,bK,bL,V,bM,bN,ay int32
var az,bO,bP,bQ,bR,W,bS,aA,bT,bU,bV,aB,bW,C,D,E int32
var bX,bY int32
s=0
aC=m.G0
x=aC-16
m.G0=x
*_i32(a,uint32(x)+12)=l2
if l2==s{goto j
}
G=0
t=Fn17317(m,l0,l1,G)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if t!=0{goto k
}
Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9125991,541,8750409)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
X=0
Fn17930(m,53,524291,X,X)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Y=G
l:C= -1
D=0
E=Y
c:Fn17705(m,E)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17307(m,D)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
m.G0=x+16
return C
k:H= *_i32(a,uint32(l4)+16)
r= *_i32(a,uint32(l4)+8)
p= *_i32(a,uint32(r)+8)
u= *_i32(a,uint32(r)+92)
aK= *_i32(a,uint32(l4)+44)
if H==0{goto m
}
Z=524304
if u==0{goto n
}
e=Fn17759(m,r)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if e==0{goto o
}
n=524291
b=Fn17281(m,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if b==0{goto p
}
Fn17286(m,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
q=Fn17288(m,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aa=Fn17288(m,b)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
o=Fn17288(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if o!=0{goto q
}
ab=b
ac=271
r:g=ab
h=ac
i=s
j=s
k=n
l=e
b:Fn17928(m)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn17929(m,9125991,h,8765013)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
aq=0
Fn17930(m,53,k,aq,aq)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
Fn17307(m,j)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
Fn17307(m,i)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
w=G
f=g
ar=l
s:if f!=0{goto t
}
g:Fn17285(m,f)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
Fn17756(m,ar)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if w==0{goto u
}
aA=Fn17707(m,w,x+12)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if aA<0{goto v
}
*_i32(a,uint32(l3))=aA
C=1
D=t
E=w
goto c
j:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9125991,535,8750409)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
F=0
Fn17930(m,53,786690,F,F)
a=m.M
aF=m.ExcPending
if aF==0{Y=F
goto l
}
a:return 0
d:ap=0
g=ap
h=N
i=s
j=s
k=O
l=ap
goto b
m:N=247
O=113
goto d
n:N=252
O=Z
goto d
o:N=257
O=Z
goto d
q:ad=283
d=Fn17308(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=Fn17308(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if d==0{g=b
h=ad
i=c
j=d
k=n
l=e
goto b
}
if c==0{g=b
h=ad
i=c
j=d
k=n
l=e
goto b
}
ae=298
aT=Fn17649(m,q,p,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto w
}
x:aV= *_i32(a,uint32(q)+16)
*_i32(a,uint32(q)+16)=aV|4
aW= *_i32(a,uint32(p)+4)
aX=Fn17645(m,q,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto y
}
af=0
aZ=Fn17781(m,r,e,q,af,af,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto e
}
a1=Fn17776(m,r,e,aa,0,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1==0{goto e
}
a3=Fn17353(m,d,t,aa,p,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3==0{goto e
}
a5= *_i32(a,uint32(d)+4)
if a5==0{goto f
}
a6=Fn17351(m,o,p,d)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto z
}
a8= *_i32(a,uint32(p)+4)
a9=Fn17645(m,o,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto A
}
ag= *_i32(a,uint32(q))
ah= *_i32(a,uint32(o))
bb= *_i32(a,uint32(p)+4)
y=bb<<2
v=0
if y==v{goto B
}
if y!=1{goto C
}
K=v
am=v
D:bg=int32(*_u8(a,uint32(ag+K)))
bh=int32(*_u8(a,uint32(ah+K)))
an=am|(bg^bh)
E:ao=an
F:if ao==0{goto f
}
bi=Fn17348(m,c,H,24142280)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi==0{goto G
}
bk=Fn17783(m,r,c,c,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{goto H
}
bm=Fn17371(m,o,d,u,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto I
}
bo=Fn17367(m,o,o,H,u,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo==0{goto J
}
bq=Fn17357(m,o,q,o,p)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq==0{goto K
}
bs=Fn17371(m,o,o,u,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if bs==0{goto L
}
bu=Fn17366(m,c,o,c,u,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto M
}
bw= *_i32(a,uint32(c)+4)
if bw==0{goto f
}
L=Fn17704(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if L==0{goto N
}
Fn17709(m,L,d,c)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
w=L
f=b
ar=e
goto s
p:ab=0
ac=262
goto r
w:g=b
h=ae
i=c
j=d
k=786691
l=e
goto b
e:g=b
h=318
i=c
j=d
k=786691
l=e
goto b
O:g=b
h=ae
i=c
j=d
k=786691
l=e
goto b
y:g=b
h=310
i=c
j=d
k=n
l=e
goto b
f:bz=Fn17649(m,q,p,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if bz!=0{goto x
}
goto O
z:g=b
h=336
i=c
j=d
k=n
l=e
goto b
A:g=b
h=336
i=c
j=d
k=n
l=e
goto b
B:ao=0
goto F
C:z=v
ai=v
P:aj=ag+z
bc=int32(*_u8(a,uint32(aj)))
ak=ah+z
bd=int32(*_u8(a,uint32(ak)))
al=1
be=int32(*_u8(a,uint32(aj+al)))
bf=int32(*_u8(a,uint32(ak+al)))
I=ai|(bc^bd)|(be^bf)
J=z+2
if y&-2!=J{z=J
ai=I
goto P
}
if y&1==0{an=I
goto E
}
K=J
am=I
goto D
G:g=b
h=365
i=c
j=d
k=n
l=e
goto b
H:g=b
h=365
i=c
j=d
k=n
l=e
goto b
I:g=b
h=365
i=c
j=d
k=n
l=e
goto b
J:g=b
h=365
i=c
j=d
k=n
l=e
goto b
K:g=b
h=365
i=c
j=d
k=n
l=e
goto b
L:g=b
h=365
i=c
j=d
k=n
l=e
goto b
M:g=b
h=365
i=c
j=d
k=n
l=e
goto b
N:g=b
h=375
i=c
j=d
k=524330
l=e
goto b
t:as= *_i32(a,uint32(f)+36)
if as!=0{goto Q
}
bG= *_i32(a,uint32(f)+24)
at=bG-1
*_i32(a,uint32(f)+24)=at
P= *_i32(a,uint32(f)+32)
bH= *_i32(a,uint32(f)+20)
A= *_i32(a,uint32(bH+at<<2))
if uint32(P)<=uint32(A){goto h
}
au= *_i32(a,uint32(f)+12)
B=P-A
*_i32(a,uint32(f)+12)=au-B
Q=1
R=(au-Q)&15
if B&Q==0{S=B
T=R
goto i
}
av=1
aw=B-av
if R!=0{S=aw
T=R-av
goto i
}
bI= *_i32(a,uint32(f)+4)
bJ= *_i32(a,uint32(bI)+320)
*_i32(a,uint32(f)+4)=bJ
S=aw
T=15
i:if P==A+Q{goto h
}
U=T
ax=S
R:if U==0{goto S
}
V=U-1
T:if V!=0{goto U
}
bM= *_i32(a,uint32(f)+4)
bN= *_i32(a,uint32(bM)+320)
*_i32(a,uint32(f)+4)=bN
ay=15
V:az=ax-2
if az!=0{U=ay
ax=az
goto R
}
h: *_i32(a,uint32(f)+40)=0
*_i32(a,uint32(f)+32)=A
goto g
Q: *_i32(a,uint32(f)+36)=as-1
goto g
S:bK= *_i32(a,uint32(f)+4)
bL= *_i32(a,uint32(bK)+320)
*_i32(a,uint32(f)+4)=bL
V=15
goto T
U:ay=V-1
goto V
u:Fn17928(m)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
Fn17929(m,9125991,547,8750409)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
W=0
Fn17930(m,53,786691,W,W)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
C= -1
D=t
E=W
goto c
v:Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9125991,553,8750409)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
aB=0
Fn17930(m,53,786691,aB,aB)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
C= -1
D=t
E=w
goto c
}
func Fn23101(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,aw,ax,ay,c,B,C,d,D,az,E,F,o,G,H,I int32
var p,J,aA,aB,K,L,N,O,P,Q,R,h,aC,aD,q,r int32
var s,S,aE,aF,T,U,t,V,W,aG,e,aH,aI,X,aJ,Y int32
var i,aK,aL,Z,j,aa,ab,u,ac,ad,ae,v,af,aM,aN,ag int32
var ah,ai,aj,ak,al,am,k,aO,aP,w,x,y,an,aQ,aR,ao int32
var ap,z,b,aS,aq,aT,aU,aV,ar,l,aW,as,aX,aY,aZ,at int32
var au,a0,av,a1,a2,f,a3,n,a4,a5,a6,g int32
A=0
aw=m.G0
ax=m.G4
if aw-ax<65536{goto h
}
ay=m.G0
c=ay-16
m.G0=c
B=2
if l2==8{goto i
}
C=l2
j:if l2==4{goto k
}
d=C
l:if uint32(d-4)<=4294967292{goto m
}
if l1!=0{goto n
}
aG= *_i32(a,uint32(l0)+8)
e=aG
o:if e==0{goto a
}
aH= *_i32(a,uint32(e)+12)
if aH==0{goto a
}
aI= *_i32(a,uint32(l0)+188)
if aI!=0{goto p
}
Y= *_i32(a,uint32(l0)+4)
if Y!=0{goto q
}
r:j=int32(*_u8(a,uint32(e)+4))
if d!=j&247{goto a
}
aa=int32(*_u8(a,uint32(l1)))
if aa==0{goto s
}
ab=aa
u=l1+1
ac=0
t:ad=(ac+ab&223)* -1640531535
ae=int32(*_u8(a,uint32(u)))
if ae!=0{ab=ae
u=u+1
ac=ad
goto t
}
v=ad
u:af= *_i32(a,uint32(l0)+444)
if af!=0{goto v
}
ah=l0+436
ai=l0+440
w:aj=28167332
ak= *_i32(a,uint32(ah))
if ak==0{z=aj
goto d
}
al=ai
am=ak
x:k= *_i32(a,uint32(al))
aO= *_i32(a,uint32(k)+16)
if v!=aO{goto f
}
aP= *_i32(a,uint32(k)+12)
w=aP
x=l1
y:y=int32(*_u8(a,uint32(w)))
an=int32(*_u8(a,uint32(x)))
if y==an{goto z
}
aQ=int32(*_u8(a,uint32(y)+uint32(_consts[86])))
aR=int32(*_u8(a,uint32(an)+uint32(_consts[86])))
if aQ!=aR{goto f
}
A:ao=1
w=w+ao
x=x+ao
goto y
h:base.Wasm_trap_unreachable()
for{}
c:m.G0=c+16
return g
i:C=B
goto j
k:d=B
goto l
m: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=190281
*_i32(a,uint32(c))=8900726
D=21
Fn22847(m,D,9158234,c)
a=m.M
az=m.ExcPending
if az==0{g=D
goto c
}
b:return 0
a:f=Fn23108(m,l0,d,l1,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if f==0{goto B
}
n=0
*_i32(a,uint32(f)+16)=n
*_i32(a,uint32(f)+8)=l3
*_i32(a,uint32(f)+12)=l4
*_i32(a,uint32(l0)+64)=n
a4=d|l2&8
*_u8(a,uint32(f)+4)=uint8(a4)
a5= *_i32(a,uint32(l0)+292)
if a5!=0{goto C
}
*_i32(a,uint32(l0)+68)= -1
g=n
goto c
n:E=int32(*_u8(a,uint32(l1)))
if E!=0{goto D
}
p=A
E:J= *_i32(a,uint32(l0)+444)
if J!=0{goto F
}
L=l0+436
N=l0+440
G:O=28167332
P= *_i32(a,uint32(L))
if P==0{t=O
goto e
}
Q=N
R=P
H:h= *_i32(a,uint32(Q))
aC= *_i32(a,uint32(h)+16)
if p!=aC{goto g
}
aD= *_i32(a,uint32(h)+12)
q=aD
r=l1
I:s=int32(*_u8(a,uint32(q)))
S=int32(*_u8(a,uint32(r)))
if s==S{goto J
}
aE=int32(*_u8(a,uint32(s)+uint32(_consts[86])))
aF=int32(*_u8(a,uint32(S)+uint32(_consts[86])))
if aE!=aF{goto g
}
K:T=1
q=q+T
r=r+T
goto I
D:F=E
o=l1+1
G=A
L:H=(G+F&223)* -1640531535
I=int32(*_u8(a,uint32(o)))
if I!=0{F=I
o=o+1
G=H
goto L
}
p=H
goto E
F:aA= *_i32(a,uint32(l0)+432)
aB=base.I32_rem_u_s(p,aA)
K=J+aB<<3
L=K
N=K+4
goto G
e:V= *_i32(a,uint32(t)+8)
if V==0{goto a
}
W=20
e=V+d*W-W
goto o
M:t=O
goto e
g:U=R-1
if U!=0{Q=h
R=U
goto H
}
goto M
J:if s!=0{goto K
}
t=h
goto e
p:X=5
Fn22926(m,l0,X,8537781,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
g=X
goto c
q:i=Y
N:aK=int32(*_u16(a,uint32(i)+152))
aL=aK&65532|1
*_u16(a,uint32(i)+152)=uint16(aL)
Z= *_i32(a,uint32(i)+8)
if Z!=0{i=Z
goto N
}
goto r
s:v=0
goto u
v:aM= *_i32(a,uint32(l0)+432)
aN=base.I32_rem_u_s(v,aM)
ag=af+aN<<3
ah=ag
ai=ag+4
goto w
d:b= *_i32(a,uint32(z)+8)
aS=int32(*_u8(a,uint32(b)+4))
if j==aS{goto O
}
l=j
P:aW=int32(*_u8(a,uint32(b)+24))
if aW==l&255{goto Q
}
au=l
R:a0=int32(*_u8(a,uint32(b)+44))
if a0!=au&255{goto a
}
av= *_i32(a,uint32(b)+56)
if av!=0{goto S
}
T: *_i32(a,uint32(b)+52)=0
goto a
U:z=aj
goto d
f:ap=am-1
if ap!=0{al=k
am=ap
goto x
}
goto U
z:if y!=0{goto A
}
z=k
goto d
O:aq= *_i32(a,uint32(b)+16)
if aq!=0{goto V
}
ar=j
W: *_i32(a,uint32(b)+12)=0
l=ar
goto P
V:aT= *_i32(a,uint32(b)+8)
m.T0[aq].(func(*base.Module,int32))(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
aV=int32(*_u8(a,uint32(e)+4))
ar=aV
goto W
Q:as= *_i32(a,uint32(b)+36)
if as!=0{goto X
}
at=l
Y: *_i32(a,uint32(b)+32)=0
au=at
goto R
X:aX= *_i32(a,uint32(b)+28)
m.T0[as].(func(*base.Module,int32))(m,aX)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
aZ=int32(*_u8(a,uint32(e)+4))
at=aZ
goto Y
S:a1= *_i32(a,uint32(b)+48)
m.T0[av].(func(*base.Module,int32))(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
goto T
B:g=7
goto c
C:Fn22921(m,l0,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
g=n
goto c
}
func Fn23395(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var G,b,c,f,w,d,H,I,an,J,K,ao,ap,l,aq,L int32
var h,N,e,g,i,ar,O,P,Q,x,y,z,R,S,n,A int32
var T,B,U,j,k,C,V,W,X,Y,Z,aa,as,ab,ac,o int32
var ad,p,q,r,D,ae,af,ag,E,at,au,ah,s,ai,t,u int32
var v,F,aj,ak,al,am int32
G=0
if 2<=uint32(l1){goto h
}
P=l1
Q=G
i: *_i32(a,uint32(l2))=629145
return P+Q
j:if uint32(c)<=5{goto k
}
o=b+2
ad=int32(*_u8(a,uint32(o)+1))
p=1
q=7
r=9
D=15
ae=int32(*_u8(a,uint32(o)))
af=int32(*_u8(a,uint32(o)+2))
ag=int32(*_u8(a,uint32(o)+3))
E=(int32(uint32(base.I32_extend8_s(ad<<(uint(p)%32)))>>(uint(q)%32))&r+ad)&D<<8|(int32(uint32(base.I32_extend8_s(ae<<(uint(p)%32)))>>(uint(q)%32))&r+ae)&D<<12|(int32(uint32(base.I32_extend8_s(af<<(uint(p)%32)))>>(uint(q)%32))&r+af)<<4&240|(int32(uint32(base.I32_extend8_s(ag<<(uint(p)%32)))>>(uint(q)%32))&r+ag)&D
if uint32(c)<12{goto c
}
if E&64512!=55296{goto c
}
at=int32(*_u8(a,uint32(b)+6))
if at!=92{goto c
}
au=int32(*_u8(a,uint32(b)+7))
if au!=117{goto c
}
ah=8
s=b+ah
ai=int32(*_u8(a,uint32(s)+1))
t=1
u=7
v=9
F=15
aj=int32(*_u8(a,uint32(s)))
ak=int32(*_u8(a,uint32(s)+2))
al=int32(*_u8(a,uint32(s)+3))
am=(int32(uint32(base.I32_extend8_s(ai<<(uint(t)%32)))>>(uint(u)%32))&v+ai)&F<<(uint(ah)%32)|(int32(uint32(base.I32_extend8_s(aj<<(uint(t)%32)))>>(uint(u)%32))&v+aj)&F<<12|(int32(uint32(base.I32_extend8_s(ak<<(uint(t)%32)))>>(uint(u)%32))&v+ak)<<4&240|(int32(uint32(base.I32_extend8_s(al<<(uint(t)%32)))>>(uint(u)%32))&v+al)&F
if am&64512!=56320{goto c
}
*_i32(a,uint32(l2))=E<<10&1047552|am&1023+65536
return f+12
a:return f+2
l: *_i32(a,uint32(l2))=8
goto a
m: *_i32(a,uint32(l2))=12
goto a
n: *_i32(a,uint32(l2))=10
goto a
o: *_i32(a,uint32(l2))=13
goto a
p: *_i32(a,uint32(l2))=9
goto a
q: *_i32(a,uint32(l2))=11
goto a
r:if c!=2{goto s
}
ac=0
t: *_i32(a,uint32(l2))=ac
goto a
u: *_i32(a,uint32(l2))=w
goto a
v:if uint32(c)<=3{goto w
}
V=int32(*_u8(a,uint32(b)+3))
W=1
X=7
Y=9
Z=int32(*_u8(a,uint32(b)+2))
aa=4
*_i32(a,uint32(l2))=((int32(uint32(base.I32_extend8_s(V<<(uint(W)%32)))>>(uint(X)%32))&Y+V)&15|(int32(uint32(base.I32_extend8_s(Z<<(uint(W)%32)))>>(uint(X)%32))&Y+Z)<<(uint(aa)%32))&255
return f+aa
f: *_i32(a,uint32(l2))=629145
goto a
x:x=1
y=int32(*_u8(a,uint32(i)))
if uint32(y)<192{j=y
k=x
goto d
}
z=int32(*_u8(a,uint32(y)+uint32(_consts[87])))
if g<2{j=z
k=x
goto d
}
R=int32(*_u8(a,uint32(i)+1))
if R&192!=128{j=z
k=x
goto d
}
S=4
if S<=g{goto y
}
n=g
z:A=R&63|z<<6
if g==2{j=A
k=n
goto d
}
T=int32(*_u8(a,uint32(i)+2))
if T&192!=128{goto A
}
B=T&63|A<<6
if g==3{j=B
k=n
goto d
}
U=int32(*_u8(a,uint32(i)+3))
if U&192!=128{goto B
}
j=U&63|B<<6
k=n
d: *_i32(a,uint32(l2))=j
C=k
g:return f+(C+e)
h:b=l0
c=l1
f=G
C:w=int32(*_u8(a,uint32(b)+1))
switch w-10{case 0,3:goto D
case 1,2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,25,26,27,28,30,31,32,33,34,35,36,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,83,84,85,86,87,89,90,91,93,94,95,96,97,98,99,101,102,103,105,109:goto f
case 24,29,37,82:goto u
case 38:goto r
case 88:goto l
case 92:goto m
case 100:goto n
case 104:goto o
case 106:goto p
case 107:goto j
case 108:goto q
case 110:goto v
default:}
if w!=226{goto f
}
D:d=0
H=1
E:I=b+d
an=int32(*_u8(a,uint32(I)))
if an!=92{e=d
goto b
}
J=int32(*_u8(a,uint32(b+H)))
switch J-10{case 0:goto F
case 1,2:e=d
goto b
case 3:goto G
default:}
if J!=226{e=d
goto b
}
K=d+3
if uint32(c)<=uint32(K){e=d
goto b
}
ao=int32(*_u8(a,uint32(I+2)))
if ao!=128{e=d
goto b
}
ap=int32(*_u8(a,uint32(b+K)))
if ap&254!=168{e=d
goto b
}
h=d+4
e:N=h+1
if uint32(N)<uint32(c){d=h
H=N
goto E
}
e=h
b:if e==0{goto H
}
if c==e{goto I
}
g=c-e
i=b+e
ar=int32(*_u8(a,uint32(i)))
if ar!=92{goto x
}
O=e+f
if 2<=uint32(g){b=i
c=g
f=O
goto C
}
P=g
Q=O
goto i
G:l=d+2
if uint32(c)<=uint32(l){goto J
}
aq=int32(*_u8(a,uint32(b+l)))
if aq==10{goto K
}
L=l
L:h=L
goto e
F:h=d+2
goto e
J:h=l
goto e
K:L=d+3
goto L
H: *_i32(a,uint32(l2))=629145
return c+f
I: *_i32(a,uint32(l2))=0
return c+f
y:n=S
goto z
A: *_i32(a,uint32(l2))=A
C=2
goto g
B: *_i32(a,uint32(l2))=B
C=3
goto g
w: *_i32(a,uint32(l2))=629145
return c+f
s:as=int32(*_u8(a,uint32(b)+2))
if uint32((as-48)&255)<10{goto M
}
ab=0
N:ac=ab
goto t
M:ab=629145
goto N
k: *_i32(a,uint32(l2))=629145
return c+f
c: *_i32(a,uint32(l2))=E
return f+6
}
func Fn23626(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var l,c,f,v,F,G,H,I,w,J,b,K,d,x,y,e int32
var L,N,O,P,Q,R,S,o,T,z,U,V,p,W,g,X int32
var Y,n,h,Z,A,q,aa,ab,ac,ad,ae,af,ag,r,ah,ai int32
var aj,ak,i,B,al,C,s,am,an,ao,ap,aq,ar,as,t,at int32
var au,av,aw,j,D,u,ax,ay,az,aA,k,E,aB int32
_,_,_,_=U,ai,au,ay
l=m.G0
c=l+ -64
m.G0=c
f= *_i32(a,uint32(l0))
v= *_i32(a,uint32(l0)+8)
if v==0{goto k
}
b=v
l:K= *_i32(a,uint32(f)+16)
d=K+l1<<4
x= *_i32(a,uint32(d))
y=Fn23050(m,f,9413803,x)
a=m.M
if y!=0{goto m
}
*_i32(a,uint32(c)+40)=8524376
*_i32(a,uint32(c)+36)=9413803
*_i32(a,uint32(c)+32)=x
Fn23496(m,l0,9519764,l+-32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+196)
n=16
h=Y
b:Z= *_i32(a,uint32(d))
A=Fn23050(m,f,9389128,Z)
a=m.M
if A==0{goto c
}
q= *_i32(a,uint32(A)+20)
if l1==1{goto e
}
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(aa)+16)
ac= *_i32(a,uint32(ab+l1<<4)+4)
ad=int32(*_u8(a,uint32(ac)+9))
if ad==0{goto e
}
Fn23638(m,l0,l1,q,1,9389128)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:if l3!=0{goto n
}
r= *_i32(a,uint32(b)+108)
ah= *_i32(a,uint32(b)+112)
if ah<=r{goto o
}
*_i32(a,uint32(b)+108)=r+1
ak= *_i32(a,uint32(b)+104)
i=ak+r*20
B=0
*_i32(a,uint32(i)+16)=B
*_i32(a,uint32(i)+12)=B
*_i32(a,uint32(i)+8)=l1
*_i32(a,uint32(i)+4)=q
*_i32(a,uint32(i))=147
c:al= *_i32(a,uint32(d))
C=Fn23050(m,f,9397103,al)
a=m.M
if C==0{goto d
}
s= *_i32(a,uint32(C)+20)
if l1==1{goto f
}
am= *_i32(a,uint32(l0))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an+l1<<4)+4)
ap=int32(*_u8(a,uint32(ao)+9))
if ap==0{goto f
}
Fn23638(m,l0,l1,s,1,9397103)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f:if l3!=0{goto p
}
t= *_i32(a,uint32(b)+108)
at= *_i32(a,uint32(b)+112)
if at<=t{goto q
}
*_i32(a,uint32(b)+108)=t+1
aw= *_i32(a,uint32(b)+104)
j=aw+t*20
D=0
*_i32(a,uint32(j)+16)=D
*_i32(a,uint32(j)+12)=D
*_i32(a,uint32(j)+8)=l1
*_i32(a,uint32(j)+4)=s
*_i32(a,uint32(j))=147
d:u= *_i32(a,uint32(b)+108)
ax= *_i32(a,uint32(b)+112)
if ax<=u{goto r
}
*_i32(a,uint32(b)+108)=u+1
aA= *_i32(a,uint32(b)+104)
k=aA+u*20
*_i32(a,uint32(k)+16)=3
*_i32(a,uint32(k)+12)=l1
*_i32(a,uint32(k)+8)=h
*_i32(a,uint32(k)+4)=l2
*_i32(a,uint32(k))=64884
g:E= *_i32(a,uint32(b)+108)
if E<=0{goto h
}
aB= *_i32(a,uint32(b)+104)
*_u16(a,uint32(aB+E*20-18))=uint16(n)
h:m.G0=c- -64
return
k:F= *_i32(a,uint32(l0)+120)
if F!=0{goto i
}
G=int32(*_u8(a,uint32(f)+80))
if G&8!=0{goto i
}
H=int32(*_u16(a,uint32(l0)+27))
I=H|128
*_u16(a,uint32(l0)+27)=uint16(I)
i:w=Fn23043(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if w==0{goto h
}
b=w
goto l
a:return
m:e= *_i32(a,uint32(y)+20)
if l1==1{goto j
}
L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+16)
O= *_i32(a,uint32(N+l1<<4)+4)
P=int32(*_u8(a,uint32(O)+9))
if P==0{goto j
}
Fn23638(m,l0,l1,e,1,9413803)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j:if l3!=0{goto s
}
o= *_i32(a,uint32(b)+108)
T= *_i32(a,uint32(b)+112)
if T<=o{goto t
}
*_i32(a,uint32(b)+108)=o+1
p=0
W= *_i32(a,uint32(b)+104)
g=W+o*20
*_i32(a,uint32(g)+16)=p
*_i32(a,uint32(g)+12)=p
*_i32(a,uint32(g)+8)=l1
*_i32(a,uint32(g)+4)=e
*_i32(a,uint32(g))=147
n=p
h=e
goto b
s:R= *_i32(a,uint32(d))
*_i32(a,uint32(c)+60)=l3
*_i32(a,uint32(c)+56)=l4
*_i32(a,uint32(c)+52)=9413803
*_i32(a,uint32(c)+48)=R
Fn23496(m,l0,9236107,l+-16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
n=0
h=e
goto b
t:z=0
U=Fn23055(m,b,147,e,l1,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
n=z
h=e
goto b
n:af= *_i32(a,uint32(d))
*_i32(a,uint32(c)+28)=l3
*_i32(a,uint32(c)+24)=l4
*_i32(a,uint32(c)+20)=9389128
*_i32(a,uint32(c)+16)=af
Fn23496(m,l0,9236107,l+-48)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
o:ai=Fn23055(m,b,147,q,l1,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto c
p:ar= *_i32(a,uint32(d))
*_i32(a,uint32(c)+12)=l3
*_i32(a,uint32(c)+8)=l4
*_i32(a,uint32(c)+4)=9397103
*_i32(a,uint32(c))=ar
Fn23496(m,l0,9236107,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto d
q:au=Fn23055(m,b,147,s,l1,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto d
r:ay=Fn23044(m,b,116,l2,h,l1,3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto g
goto g
}
func Fn23918(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,E,F,p,c,b,G,H,I,J,K,q,L,N,O,P int32
var Q,h,k,R,S,r,s,T,U,V,f,W,X,t,Y,Z int32
var aa,ab,ac,e,i,ad,ae,u,v,af,ag,ah,ai,j,d,aj int32
var ak,al,am,an,ao,ap,aq,ar,w,x,as,at,au,av,aw,ax int32
var l,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,y,aK,aL,aM,z,A,aN,aO,B,C,aP,g,D int64
var aQ,aR,n float64
_,_,_,_=ap,at,aC,aE
o=0
E=m.G0
F=m.G4
if E-F<65536{goto n
}
p=m.G0
c=p+ -64
m.G0=c
b=int32(*_u16(a,uint32(l1)+16))
G=int32(*_u8(a,uint32(b&63)+uint32(_consts[88])))
switch G-1{case 0:goto o
case 1:goto p
case 2:goto q
default:case 4:goto r
}
g=0
*_i64(a,uint32(c)+56)=g
*_i64(a,uint32(c)+48)=g
*_i64(a,uint32(c)+40)=g
*_i64(a,uint32(c)+32)=g
*_i64(a,uint32(c)+24)=g
*_i64(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=g
an=Fn23374(m,l1,p+-56)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto s
}
ar=int32(*_u8(a,uint32(l0)+25))
if ar!=0{goto b
}
w= *_i32(a,uint32(l0))
x=1
*_i32(a,uint32(w)+20)=x
as= *_i32(a,uint32(w))
at=Fn22917(m,as,8580672,-1,x,-1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=8
*_u8(a,uint32(l0)+25)=uint8(av)
aw=int32(*_u8(a,uint32(l0)+24))
if aw!=0{goto f
}
ax= *_i32(a,uint32(l0)+4)
l=ax-8
D= *_i64(a,uint32(l))
if 2<=uint64(D){goto t
}
ay= *(*int32)(unsafe.Add(a,_consts[89]))
if ay!=0{goto u
}
v:aG= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[aG].(func(*base.Module,int32))(m,l)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f:aI=1
*_u8(a,uint32(l0)+24)=uint8(aI)
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=100
*_i32(a,uint32(l0)+4)=l0+26
b:m.G0=c- -64
return
n:base.Wasm_trap_unreachable()
for{}
q:t=514
if b&t!=t{goto g
}
Y=int32(*_u8(a,uint32(l1)+18))
if Y!=1{goto g
}
Z= *_i32(a,uint32(l1)+8)
e=b
i=Z
h:if e&2==0{goto i
}
ad=int32(*_u8(a,uint32(l1)+18))
if ad!=1{goto i
}
ae= *_i32(a,uint32(l1)+12)
j=e
d=ae
c:if j&2048==0{goto j
}
aj=int32(*_u8(a,uint32(l1)+19))
if aj!=74{goto j
}
if d==0{goto b
}
aO= *_i64(a,uint32(l0)+8)
B= *_i64(a,uint32(l0)+16)
C=base.I64_extend_i32_u(d)
if uint64(aO)<=uint64(B+C){goto w
}
if d!=0{goto x
}
y:aP= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=aP+C
goto b
o:q=514
if b&q!=q{goto k
}
L=int32(*_u8(a,uint32(l1)+18))
if L!=1{goto k
}
N= *_i32(a,uint32(l1)+8)
h=b
k=N
l:if h&2==0{goto m
}
R=int32(*_u8(a,uint32(l1)+18))
if R!=1{goto m
}
S= *_i32(a,uint32(l1)+12)
f=S
d:if f==0{goto b
}
aM= *_i64(a,uint32(l0)+8)
z= *_i64(a,uint32(l0)+16)
A=base.I64_extend_i32_u(f)
if uint64(aM)<=uint64(z+A){goto z
}
if f!=0{goto A
}
B:aN= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=aN+A
goto b
p:if b&8!=0{goto C
}
if b&36!=0{goto D
}
if b&18==0{n=float64(0)
goto e
}
aR=Fn22865(m,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=aR
e: *_f64(a,uint32(c))=n
Fn23401(m,100,l0,8863001,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
r:aJ= *_i64(a,uint32(l0)+8)
y= *_i64(a,uint32(l0)+16)
if!(uint64(aJ)<=uint64(y+4)){I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(I+base.I32_wrap_i64(y)))=1819047278
aK= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=aK+4
goto b
}
Fn23379(m,l0,8793884,4)
a=m.M
H=m.ExcPending
if H==0{goto b
}
a:return
C:aQ= *_f64(a,uint32(l1))
n=aQ
goto e
D:aL= *_i64(a,uint32(l1))
n=base.F64_convert_i64_s(aL)
goto e
k:if b&1!=0{h=b
k=o
goto l
}
O=Fn22866(m,l1,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u16(a,uint32(l1)+16))
h=Q
k=O
goto l
m:r=h&65535
if h&16!=0{goto E
}
if r&1!=0{goto b
}
U=Fn22983(m,l1,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=U
goto d
E:s= *_i32(a,uint32(l1)+12)
if r&1024==0{f=s
goto d
}
T= *_i32(a,uint32(l1))
f=T+s
goto d
z:Fn23379(m,l0,k,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
A:X= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,X+base.I32_wrap_i64(z),k,f)
goto B
g:if b&1!=0{e=b
i=o
goto h
}
aa=Fn22866(m,l1,1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=int32(*_u16(a,uint32(l1)+16))
e=ac
i=aa
goto h
i:u=e&65535
if e&16!=0{goto F
}
if u&1!=0{j=e
d=o
goto c
}
ag=Fn22983(m,l1,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=int32(*_u16(a,uint32(l1)+16))
j=ai
d=ag
goto c
F:v= *_i32(a,uint32(l1)+12)
if u&1024==0{j=e
d=v
goto c
}
af= *_i32(a,uint32(l1))
j=e
d=af+v
goto c
j:Fn23407(m,l0,i,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
w:Fn23379(m,l0,i,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
x:al= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,al+base.I32_wrap_i64(B),i,d)
goto y
s:ap=Fn23402(m,p+-56,0,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
t: *_i64(a,uint32(l))=D-1
goto f
u:az= *(*int32)(unsafe.Add(a,_consts[91]))
aA=m.T0[az].(func(*base.Module,int32)int32)(m,l)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=28166848
aD= *(*int32)(unsafe.Add(a,_consts[92]))
*(*int32)(unsafe.Add(a,_consts[92]))=aD-aA
aE=28166884
aF= *(*int32)(unsafe.Add(a,_consts[93]))
*(*int32)(unsafe.Add(a,_consts[93]))=aF-1
goto v
}
func Fn24618(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ap,aq,ar,b,e,as,f,at,B,au,av,aw,C,ax,ay,az int32
var p,c,aA,q,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var D,aN,aO,aP,i,n,aQ,E,aR,aS,aT,aU,j,w,aV,aW int32
var F,aX,G,aY,aZ,a0,H,I,r,J,a1,a2,K,L,N,a3 int32
var O,a4,a5,P,Q,s,x,a6,a7,R,S,y,T,a8,a9,U int32
var t,ba,bb,u,bc,V,z,bd,be,bf,bg,W,X,bh,k,bi int32
var bj,Y,bk,l,bl,Z,bm,bn,bo,bp,bq,br,bs,aa,bt,bu int32
var bv,bw,bx,o,ab,by,ac,bz,ad,bA,bB,bC,ae,af,v,ag int32
var bD,bE,ah,ai,aj,bF,ak,bG,bH,A,bI,bJ,al,bK,am,bL int32
var bM,bN,bO,an,bP,g,bQ,bR,bS,bT,h,bU,ao,bV,bW,bX int32
var bY,d int32
ap=m.G0
aq=m.G4
if ap-aq<65536{goto q
}
ar=m.G0
b=ar-80
m.G0=b
e= *_i32(a,uint32(l0)+8)
as= *_i32(a,uint32(e)+120)
if as!=0{goto l
}
f= *_i32(a,uint32(e))
at=int32(*_u8(a,uint32(f)+1624))
if at&2!=0{p=0
goto m
}
B=1
au= *_i32(a,uint32(f)+24)
av= *_i32(a,uint32(f)+1452)
if au!=av{p=B
goto m
}
aw=int32(*_u8(a,uint32(f)+1623))
C=int32(*_u8(a,uint32(f)+1624))
if aw|C&8!=0{goto o
}
ax= *_i32(a,uint32(f)+56)
if ax==0{goto o
}
ay= *_i32(a,uint32(f)+1548)
az= *_i32(a,uint32(f)+1432)
if uint32(az)<uint32(ay){p=B
goto m
}
o:p=base.B2i32(C&12==0)
m:if p!=0{goto l
}
c= *_i32(a,uint32(e))
aA=int32(*_u8(a,uint32(c)+1624))
if aA&2!=0{i=0
goto f
}
q=1
aB= *_i32(a,uint32(c)+328)
if aB!=0{i=q
goto f
}
aC= *_i32(a,uint32(c)+32)
if aC!=0{i=q
goto f
}
aD= *_i32(a,uint32(c)+44)
if aD!=0{i=q
goto f
}
aE=Fn25468(m,c+72)
a=m.M
if aE==0{goto d
}
aF=Fn25468(m,c+104)
a=m.M
if aF==0{goto d
}
aG=Fn25468(m,c+136)
a=m.M
if aG==0{goto d
}
aH=Fn25468(m,c+168)
a=m.M
if aH==0{goto d
}
aI=Fn25468(m,c+200)
a=m.M
if aI==0{goto d
}
aJ=Fn25468(m,c+232)
a=m.M
if aJ==0{goto d
}
aK=Fn25468(m,c+264)
a=m.M
if aK==0{goto d
}
aL=Fn25468(m,c+296)
a=m.M
if aL!=0{goto r
}
d:aM= *_i32(a,uint32(c)+1516)
if 0<aM{i=q
goto f
}
r:D=0
aN= *_i32(a,uint32(c)+56)
if aN==D{i=D
goto f
}
aO= *_i32(a,uint32(c)+1548)
aP= *_i32(a,uint32(c)+1432)
i=base.B2i32(uint32(aP)<uint32(aO))
f:if i!=0{goto l
}
n=16
if l1==0{d=n
goto a
}
aQ=int32(*_u8(a,uint32(l1)+1075))
if aQ&64==0{d=n
goto a
}
E= *_i32(a,uint32(l1)+2064)
if E!=0{goto s
}
t:aS= *_i32(a,uint32(l0))
aT= *_i32(a,uint32(aS)+8)
if aT<=0{d=n
goto a
}
Fn24491(m,l1,l0,9048633,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
d=n
a:m.G0=b+80
return d
q:base.Wasm_trap_unreachable()
for{}
l:j=e+8
w= *_i32(a,uint32(j))
if w==0{goto u
}
aV= *_i32(a,uint32(w)+8)
aW= *_i32(a,uint32(w)+12)
F=base.B2i32(uint32(aW)<=uint32(aV))
v:if F==0{goto w
}
x:a5=int32(*_u8(a,uint32(e)+144))
if a5&4!=0{goto c
}
P=e+104
if l2!=0{goto y
}
Q=16384
z:s=Q
A:x= *_i32(a,uint32(j))
if x==0{goto B
}
a6= *_i32(a,uint32(x)+8)
a7= *_i32(a,uint32(x)+12)
R=base.B2i32(uint32(a7)<=uint32(a6))
C:if R==0{goto c
}
if l1==0{goto n
}
S= *_i32(a,uint32(l1)+4)
y=0
T= *_i32(a,uint32(P))
if T==y{u=y
goto p
}
a8= *_i32(a,uint32(P)+8)
a9=base.I32_rem_u_s(S,a8)
U=T+a9<<2
D:t= *_i32(a,uint32(U))
if t==0{u=y
goto p
}
ba= *_i32(a,uint32(t)+8)
if S!=ba{U=t
goto D
}
bb= *_i32(a,uint32(t)+4)
u=bb
p:if u==0{goto n
}
bc=int32(*_u8(a,uint32(u)+144))
if s!=0{goto E
}
V=1
F:if V==0{goto n
}
z= *_i32(a,uint32(l0)+4)
if z!=0{goto G
}
H:W= *_i32(a,uint32(l1)+20)
if W==0{goto c
}
X= *_i32(a,uint32(l1)+4)
if X== -1{goto c
}
Fn25155(m,W+48,X)
a=m.M
c:bH=int32(*_u8(a,uint32(e)+144))
if bH&4==0{goto e
}
A= *_i32(a,uint32(j))
if A==0{goto I
}
bI= *_i32(a,uint32(A)+8)
bJ= *_i32(a,uint32(A)+12)
al=base.B2i32(uint32(bJ)<=uint32(bI))
J:if al==0{goto e
}
if l1==0{goto g
}
bK=int32(*_u8(a,uint32(l1)+1075))
if bK&64==0{goto g
}
am= *_i32(a,uint32(l1)+2064)
if am!=0{goto K
}
if l0==0{goto g
}
L:bM= *_i32(a,uint32(l0))
bN= *_i32(a,uint32(bM)+8)
if bN<=0{goto g
}
bO=int32(*_u8(a,uint32(e)+144))
if bO&8!=0{goto M
}
an=8406369
N: *_i32(a,uint32(b)+16)=an
Fn24491(m,l1,l0,8619051,b+16)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
g:g= *_i32(a,uint32(l0)+12)
if g==0{goto e
}
switch int32(1){case 0:goto O
case 1:goto P
case 2:goto Q
default:}
e:h=0
if l1==h{d=h
goto a
}
bU=int32(*_u8(a,uint32(l1)+1075))
if bU&64==0{d=h
goto a
}
ao= *_i32(a,uint32(l1)+2064)
if ao!=0{goto R
}
if l0==0{d=h
goto a
}
S:bW= *_i32(a,uint32(l0))
bX= *_i32(a,uint32(bW)+8)
if bX<=0{d=h
goto a
}
Fn24491(m,l1,l0,8926958,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
d=h
goto a
s:aR= *_i32(a,uint32(E)+4)
if aR<=0{d=n
goto a
}
goto t
b:return 0
u:F=1
goto v
w:if l1==0{goto h
}
aX=int32(*_u8(a,uint32(l1)+1075))
if aX&64==0{goto h
}
G= *_i32(a,uint32(l1)+2064)
if G!=0{goto T
}
U:aZ= *_i32(a,uint32(l0))
a0= *_i32(a,uint32(aZ)+8)
if a0<=0{goto h
}
H=0
I= *_i32(a,uint32(j))
if I==H{goto V
}
r=I
J=H
W:a1= *_i32(a,uint32(r)+12)
a2= *_i32(a,uint32(r)+8)
K=a1+J-a2
L= *_i32(a,uint32(r))
if L!=0{r=L
J=K
goto W
}
N=K
X: *_i32(a,uint32(b)+64)=N
Fn24491(m,l1,l0,8670483,b- -64)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
h:O=Fn24633(m,l0,l1)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if O!=0{d=O
goto a
}
goto x
T:aY= *_i32(a,uint32(G)+4)
if aY<=0{goto h
}
goto U
V:N=0
goto X
y:Q=l2
goto z
B:R=1
goto C
n:bh= *_i32(a,uint32(l0)+4)
k=Fn24304(m,bh,l1,j,0,b+76)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if k!=0{goto Y
}
l= *_i32(a,uint32(b)+76)
if l==0{goto Z
}
if l1==0{o=l
goto i
}
bs=int32(*_u8(a,uint32(l1)+1075))
if bs&64==0{o=l
goto i
}
aa= *_i32(a,uint32(l1)+2064)
if aa!=0{goto aa
}
ab:bu= *_i32(a,uint32(l0))
bv= *_i32(a,uint32(bu)+8)
if bv<=0{o=l
goto i
}
*_i32(a,uint32(b)+48)=l
Fn24491(m,l1,l0,8581635,b+48)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
bx= *_i32(a,uint32(b)+76)
o=bx
i:ab=Fn24633(m,l0,l1)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
if ab!=0{d=ab
goto a
}
ac=s-o
if l1==0{goto j
}
bz=int32(*_u8(a,uint32(l1)+1075))
if bz&64==0{goto j
}
ad= *_i32(a,uint32(l1)+2064)
if ad!=0{goto ac
}
ad:bB= *_i32(a,uint32(l0))
bC= *_i32(a,uint32(bB)+8)
if bC<=0{goto j
}
ae=0
af= *_i32(a,uint32(j))
if af==ae{goto ae
}
v=af
ag=ae
af:bD= *_i32(a,uint32(v)+12)
bE= *_i32(a,uint32(v)+8)
ah=bD+ag-bE
ai= *_i32(a,uint32(v))
if ai!=0{v=ai
ag=ah
goto af
}
aj=ah
ag: *_i32(a,uint32(b)+32)=aj
Fn24491(m,l1,l0,8440560,b+32)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
j:if uint32(s)<uint32(ac){goto ah
}
ak=ac
ai:bG=int32(*_u8(a,uint32(e)+144))
if bG&4==0{s=ak
goto A
}
goto c
E:V=bc&2
goto F
G:bd= *_i32(a,uint32(z))
be= *_i32(a,uint32(bd)+28)
bf=m.T0[be].(func(*base.Module,int32,int32)int32)(m,z,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if bf!=0{goto c
}
goto H
Y:if k==81{goto c
}
if uint32(k)<=101{goto aj
}
Y=8646096
ak: *_i32(a,uint32(b)+4)=Y
*_i32(a,uint32(b))=k
Fn24486(m,l1,9519879,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
d=k
goto a
aj:bj= *_i32(a,uint32(k<<2)+uint32(_consts[94]))
Y=bj
goto ak
Z:if l1==0{goto k
}
bl=int32(*_u8(a,uint32(l1)+1075))
if bl&64==0{goto k
}
Z= *_i32(a,uint32(l1)+2064)
if Z!=0{goto al
}
am:bn= *_i32(a,uint32(l0))
bo= *_i32(a,uint32(bn)+8)
if bo<=0{goto k
}
Fn24491(m,l1,l0,9048763,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
k:bq=int32(*_u8(a,uint32(e)+144))
br=bq|4
*_u8(a,uint32(e)+144)=uint8(br)
goto c
al:bm= *_i32(a,uint32(Z)+4)
if bm<=0{goto k
}
goto am
aa:bt= *_i32(a,uint32(aa)+4)
if bt<=0{o=l
goto i
}
goto ab
ac:bA= *_i32(a,uint32(ad)+4)
if bA<=0{goto j
}
goto ad
ae:aj=0
goto ag
ah:ak=0
goto ai
I:al=1
goto J
K:if l0==0{goto g
}
bL= *_i32(a,uint32(am)+4)
if 0<bL{goto L
}
goto g
M:an=9172952
goto N
Q:bS=Fn24323(m,g)
a=m.M
if bS!=0{goto e
}
bT= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=bT|4
goto e
P:bR= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=bR|4
goto e
O:bQ= *_i32(a,uint32(g)+440)
*_i32(a,uint32(g)+440)=bQ& -5
goto e
R:if l0==0{d=h
goto a
}
bV= *_i32(a,uint32(ao)+4)
if 0<bV{goto S
}
d=h
goto a
}
func Fn24821(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,cj,ck,cl,b,cm,cn,bf,bg,co,q,V,bh,W,X,Y int32
var Z,bi,cp,cq,cr,bj,aa,ab,r,bk,ac,ad,ae,cs,ct,cu int32
var s,t,af,bl,ag,ah,ai,aj,bm,cv,cw,cx,bn,ak,al,u int32
var bo,am,an,ao,cy,cz,cA,v,w,ap,bp,aq,ar,as,at,bq int32
var cB,cC,cD,br,au,av,x,bs,aw,ax,ay,cE,cF,cG,y,cH int32
var bt,bu,cI,f,z,bv,bw,cJ,A,bx,B,by,bz,cK,C,bA int32
var az,bB,bC,cL,aA,cM,g,h,cN,aB,i,j,cO,bD,cP,cQ int32
var D,aC,aD,cR,bE,k,l,aE,E,cS,cT,bF,bG,cU,bH,bI int32
var bJ,cV,cW,bK,cX,F,aF,bL,aG,aH,aI,aJ,bM,cY,cZ,c0 int32
var bN,aK,aL,G,bO,aM,aN,aO,c1,c2,c3,H,I,aP,bP,aQ int32
var aR,aS,aT,bQ,c4,c5,c6,bR,aU,aV,J,bS,aW,aX,aY,c7 int32
var c8,c9,K,L,aZ,bT,a0,a1,a2,a3,bU,da,db,dc,bV,a4 int32
var a5,N,bW,a6,a7,a8,dd,de,df,O,dg,bX,bY,dh,n,P int32
var bZ,b0,di,Q,b1,a9,b2,b3,dj,ba,dk,R,dl,bb,o,dm int32
var b4,dn,do,S,bc,dp,b5,p,bd,T,dq,dr,b6,b7,b8,ds int32
var dt,b9,du,dv,ca,cb,dw,be,cc,U,cd,ce,dx,cf,dy,dz int32
var cg,dA,ch,c,d,dB,dC,dD,dE,dF,ci int32
e=0
cj=m.G0
ck=m.G4
if cj-ck<65536{goto A
}
cl=m.G0
b=cl-48
m.G0=b
cm=1
*_u8(a,uint32(l1))=uint8(cm)
cn= *_i32(a,uint32(l0)+1952)
bf=0
bg=Fn24527(m,cn,bf,b+44,bf,3)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if bg==0{goto B
}
ci=bg
C:m.G0=b+48
return ci
A:base.Wasm_trap_unreachable()
for{}
a:return 0
B:q= *_i32(a,uint32(b)+44)
V=9362235
bh=7
if q==0{goto D
}
W=int32(*_u8(a,uint32(q)))
if W==0{goto E
}
X=q+1
Y=V
Z=bh
bi=W
F:cp=int32(*_u8(a,uint32(bi)+uint32(_consts[95])))
cq=int32(*_u8(a,uint32(Y)))
cr=int32(*_u8(a,uint32(cq)+uint32(_consts[95])))
if cp!=cr{goto G
}
bj=1
aa=Y+bj
ab=Z-bj
r=int32(*_u8(a,uint32(X)))
if r==0{ac=aa
ad=r
ae=ab
goto l
}
bk=1
if Z!=bk{X=X+bk
Y=aa
Z=ab
bi=r
goto F
}
ac=aa
ad=r
ae=ab
l:if ae==0{goto H
}
cs=int32(*_u8(a,uint32(ad)+uint32(_consts[95])))
ct=int32(*_u8(a,uint32(ac)))
cu=int32(*_u8(a,uint32(ct)+uint32(_consts[95])))
s=base.B2i32(cs==cu)
c:if s!=0{goto m
}
t= *_i32(a,uint32(b)+44)
af=9362215
bl=3
if t==0{goto I
}
ag=int32(*_u8(a,uint32(t)))
if ag==0{goto J
}
ah=t+1
ai=af
aj=bl
bm=ag
K:cv=int32(*_u8(a,uint32(bm)+uint32(_consts[95])))
cw=int32(*_u8(a,uint32(ai)))
cx=int32(*_u8(a,uint32(cw)+uint32(_consts[95])))
if cv!=cx{goto L
}
bn=1
ak=ai+bn
al=aj-bn
u=int32(*_u8(a,uint32(ah)))
if u==0{am=ak
an=u
ao=al
goto n
}
bo=1
if aj!=bo{ah=ah+bo
ai=ak
aj=al
bm=u
goto K
}
am=ak
an=u
ao=al
n:if ao==0{goto M
}
cy=int32(*_u8(a,uint32(an)+uint32(_consts[95])))
cz=int32(*_u8(a,uint32(am)))
cA=int32(*_u8(a,uint32(cz)+uint32(_consts[95])))
v=base.B2i32(cy==cA)
d:if v!=0{goto m
}
w= *_i32(a,uint32(b)+44)
ap=9362265
bp=6
if w==0{goto N
}
aq=int32(*_u8(a,uint32(w)))
if aq==0{goto O
}
ar=w+1
as=ap
at=bp
bq=aq
P:cB=int32(*_u8(a,uint32(bq)+uint32(_consts[95])))
cC=int32(*_u8(a,uint32(as)))
cD=int32(*_u8(a,uint32(cC)+uint32(_consts[95])))
if cB!=cD{goto Q
}
br=1
au=as+br
av=at-br
x=int32(*_u8(a,uint32(ar)))
if x==0{aw=au
ax=x
ay=av
goto o
}
bs=1
if at!=bs{ar=ar+bs
as=au
at=av
bq=x
goto P
}
aw=au
ax=x
ay=av
o:if ay==0{goto R
}
cE=int32(*_u8(a,uint32(ax)+uint32(_consts[95])))
cF=int32(*_u8(a,uint32(aw)))
cG=int32(*_u8(a,uint32(cF)+uint32(_consts[95])))
y=base.B2i32(cE==cG)
e:if y==0{goto S
}
m:cH= *_i32(a,uint32(b)+44)
bt=58
bu=Fn37989(m,cH,bt)
a=m.M
cI=int32(*_u8(a,uint32(bu)))
if cI==bt{goto T
}
f=0
U:if f==0{goto V
}
z=f+1
bv=58
bw=Fn37989(m,z,bv)
a=m.M
cJ=int32(*_u8(a,uint32(bw)))
if cJ==bv{goto W
}
A=0
X:if A==0{goto Y
}
bx=0
*_u8(a,uint32(A))=uint8(bx)
B=A+1
by=58
bz=Fn37989(m,B,by)
a=m.M
cK=int32(*_u8(a,uint32(bz)))
if cK==by{goto Z
}
C=bx
aa:if C==0{g=e
h=B
goto f
}
bA=0
*_u8(a,uint32(C))=uint8(bA)
az=C+1
bB=58
bC=Fn37989(m,az,bB)
a=m.M
cL=int32(*_u8(a,uint32(bC)))
if cL==bB{goto ab
}
aA=bA
ac:if aA==0{g=az
h=B
goto f
}
cM=0
*_u8(a,uint32(aA))=uint8(cM)
g=az
h=B
f:cN=int32(*_u8(a,uint32(z)))
if cN!=0{D=z
aC=g
aD=h
goto g
}
aB=z
i=g
j=h
ad:cO=int32(*_u8(a,uint32(l0)+1075))
if cO&64==0{goto p
}
bD= *_i32(a,uint32(l0)+2064)
if bD!=0{goto ae
}
af:Fn24489(m,l0,8845379,0)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if f!=0{D=aB
aC=i
aD=j
goto g
}
k=i
l=j
aE=8497425
q:E=Fn24822(m,aE)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
if E==0{goto r
}
if l!=0{goto ag
}
bG=9603448
ah:if k!=0{goto ai
}
bI=9510092
aj: *_i32(a,uint32(b)+40)=E
*_i32(a,uint32(b)+36)=bI
*_i32(a,uint32(b)+32)=bG
bJ=Fn24823(m,l0,9835544,b+32)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if bJ!=0{goto ak
}
bK=0
Fn25142(m,l0,bK,-1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
c=bK
d=E
b:dB= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[dB].(func(*base.Module,int32))(m,d)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
dD= *_i32(a,uint32(b)+44)
dE= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[dE].(func(*base.Module,int32))(m,dD)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
ci=c
goto C
s:c=ch
d=0
goto b
r:ch=27
goto s
S:F= *_i32(a,uint32(b)+44)
aF=9362256
bL=8
if F==0{goto al
}
aG=int32(*_u8(a,uint32(F)))
if aG==0{goto am
}
aH=F+1
aI=aF
aJ=bL
bM=aG
an:cY=int32(*_u8(a,uint32(bM)+uint32(_consts[95])))
cZ=int32(*_u8(a,uint32(aI)))
c0=int32(*_u8(a,uint32(cZ)+uint32(_consts[95])))
if cY!=c0{goto ao
}
bN=1
aK=aI+bN
aL=aJ-bN
G=int32(*_u8(a,uint32(aH)))
if G==0{aM=aK
aN=G
aO=aL
goto t
}
bO=1
if aJ!=bO{aH=aH+bO
aI=aK
aJ=aL
bM=G
goto an
}
aM=aK
aN=G
aO=aL
t:if aO==0{goto ap
}
c1=int32(*_u8(a,uint32(aN)+uint32(_consts[95])))
c2=int32(*_u8(a,uint32(aM)))
c3=int32(*_u8(a,uint32(c2)+uint32(_consts[95])))
H=base.B2i32(c1==c3)
h:if H!=0{goto u
}
I= *_i32(a,uint32(b)+44)
aP=9362293
bP=3
if I==0{goto aq
}
aQ=int32(*_u8(a,uint32(I)))
if aQ==0{goto ar
}
aR=I+1
aS=aP
aT=bP
bQ=aQ
as:c4=int32(*_u8(a,uint32(bQ)+uint32(_consts[95])))
c5=int32(*_u8(a,uint32(aS)))
c6=int32(*_u8(a,uint32(c5)+uint32(_consts[95])))
if c4!=c6{goto at
}
bR=1
aU=aS+bR
aV=aT-bR
J=int32(*_u8(a,uint32(aR)))
if J==0{aW=aU
aX=J
aY=aV
goto v
}
bS=1
if aT!=bS{aR=aR+bS
aS=aU
aT=aV
bQ=J
goto as
}
aW=aU
aX=J
aY=aV
v:if aY==0{goto au
}
c7=int32(*_u8(a,uint32(aX)+uint32(_consts[95])))
c8=int32(*_u8(a,uint32(aW)))
c9=int32(*_u8(a,uint32(c8)+uint32(_consts[95])))
K=base.B2i32(c7==c9)
i:if K!=0{goto u
}
L= *_i32(a,uint32(b)+44)
aZ=9362171
bT=8
if L==0{goto av
}
a0=int32(*_u8(a,uint32(L)))
if a0==0{goto aw
}
a1=L+1
a2=aZ
a3=bT
bU=a0
ax:da=int32(*_u8(a,uint32(bU)+uint32(_consts[95])))
db=int32(*_u8(a,uint32(a2)))
dc=int32(*_u8(a,uint32(db)+uint32(_consts[95])))
if da!=dc{goto ay
}
bV=1
a4=a2+bV
a5=a3-bV
N=int32(*_u8(a,uint32(a1)))
if N==0{a6=a4
a7=N
a8=a5
goto w
}
bW=1
if a3!=bW{a1=a1+bW
a2=a4
a3=a5
bU=N
goto ax
}
a6=a4
a7=N
a8=a5
w:if a8==0{goto az
}
dd=int32(*_u8(a,uint32(a7)+uint32(_consts[95])))
de=int32(*_u8(a,uint32(a6)))
df=int32(*_u8(a,uint32(de)+uint32(_consts[95])))
O=base.B2i32(dd==df)
j:if O==0{goto aA
}
u:dg= *_i32(a,uint32(b)+44)
bX=58
bY=Fn37989(m,dg,bX)
a=m.M
dh=int32(*_u8(a,uint32(bY)))
if dh==bX{goto aB
}
n=0
aC:if n==0{goto aD
}
P=n+1
bZ=58
b0=Fn37989(m,P,bZ)
a=m.M
di=int32(*_u8(a,uint32(b0)))
if di==bZ{goto aE
}
Q=0
aF:if Q==0{goto aG
}
b1=0
*_u8(a,uint32(Q))=uint8(b1)
a9=Q+1
b2=58
b3=Fn37989(m,a9,b2)
a=m.M
dj=int32(*_u8(a,uint32(b3)))
if dj==b2{goto aH
}
ba=b1
aI:if ba==0{R=a9
goto x
}
dk=0
*_u8(a,uint32(ba))=uint8(dk)
R=a9
x:dl=int32(*_u8(a,uint32(P)))
if dl!=0{S=P
bc=R
goto k
}
bb=P
o=R
aJ:dm=int32(*_u8(a,uint32(l0)+1075))
if dm&64==0{goto y
}
b4= *_i32(a,uint32(l0)+2064)
if b4!=0{goto aK
}
aL:Fn24489(m,l0,8845379,0)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if n!=0{S=bb
bc=o
goto k
}
p=o
bd=8497425
z:T=Fn24822(m,bd)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
if T==0{goto r
}
if p!=0{goto aM
}
b7=9603448
aN: *_i32(a,uint32(b)+20)=T
*_i32(a,uint32(b)+16)=b7
b8=Fn24823(m,l0,9835590,b+16)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
if b8!=0{goto aO
}
b9=0
Fn25142(m,l0,b9,-1)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
c=b9
d=T
goto b
D:s=base.B2i32(q|V==0)&1
goto c
E:ac=V
ad=W
ae=bh
goto l
G:s=0
goto c
H:s=1
goto c
I:v=base.B2i32(t|af==0)&1
goto d
J:am=af
an=ag
ao=bl
goto n
L:v=0
goto d
M:v=1
goto d
N:y=base.B2i32(w|ap==0)&1
goto e
O:aw=ap
ax=aq
ay=bp
goto o
Q:y=0
goto e
R:y=1
goto e
g:cR=int32(*_u8(a,uint32(D)))
if cR!=0{goto aP
}
bE=8497425
aQ:k=aC
l=aD
aE=bE
goto q
T:f=bu
goto U
V:aB=0
i=e
j=e
goto ad
W:A=bw
goto X
Y:g=e
h=0
goto f
Z:C=bz
goto aa
ab:aA=bC
goto ac
p:if f!=0{D=aB
aC=i
aD=j
goto g
}
k=i
l=j
aE=8497425
goto q
ae:cP= *_i32(a,uint32(bD)+4)
if cP<=0{goto p
}
goto af
aP:bE=D
goto aQ
ag:cT=int32(*_u8(a,uint32(l)))
if cT!=0{goto aR
}
bF=9603448
aS:bG=bF
goto ah
aR:bF=l
goto aS
ai:cU=int32(*_u8(a,uint32(k)))
if cU!=0{goto aT
}
bH=9510092
aU:bI=bH
goto aj
aT:bH=k
goto aU
ak:Fn24486(m,l0,8463621,0)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
c=bJ
d=E
goto b
aA:dv= *_i32(a,uint32(b)+44)
ca=47
cb=Fn37989(m,dv,ca)
a=m.M
dw=int32(*_u8(a,uint32(cb)))
if dw==ca{goto aV
}
be=0
aW:if be==0{goto aX
}
cc=be+1
U=cc
aY:cd=int32(*_u8(a,uint32(U)))
if cd!=58{goto aZ
}
dz=32
*_u8(a,uint32(U))=uint8(dz)
a0:U=U+1
goto aY
al:H=base.B2i32(F|aF==0)&1
goto h
am:aM=aF
aN=aG
aO=bL
goto t
ao:H=0
goto h
ap:H=1
goto h
aq:K=base.B2i32(I|aP==0)&1
goto i
ar:aW=aP
aX=aQ
aY=bP
goto v
at:K=0
goto i
au:K=1
goto i
av:O=base.B2i32(L|aZ==0)&1
goto j
aw:a6=aZ
a7=a0
a8=bT
goto w
ay:O=0
goto j
az:O=1
goto j
k:dp=int32(*_u8(a,uint32(S)))
if dp!=0{goto a1
}
b5=8497425
a2:p=bc
bd=b5
goto z
aB:n=bY
goto aC
aD:bb=0
o=e
goto aJ
aE:Q=b0
goto aF
aG:R=0
goto x
aH:ba=b3
goto aI
y:if n!=0{S=bb
bc=o
goto k
}
p=o
bd=8497425
goto z
aK:dn= *_i32(a,uint32(b4)+4)
if dn<=0{goto y
}
goto aL
a1:b5=S
goto a2
aM:dr=int32(*_u8(a,uint32(p)))
if dr!=0{goto a3
}
b6=9603448
a4:b7=b6
goto aN
a3:b6=p
goto a4
aO:Fn24486(m,l0,8463621,0)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
c=b8
d=T
goto b
aV:be=cb
goto aW
aX:c=0
d=e
goto b
a5:cg=0
Fn25142(m,l0,cg,-1)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
ch=cg
goto s
aZ:if cd!=0{goto a0
}
*_i32(a,uint32(b))=cc
ce=Fn24823(m,l0,9835634,b)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
if ce==0{goto a5
}
cf=0
Fn24486(m,l0,8463621,cf)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
c=ce
d=cf
goto b
}
func Fn24865(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var w,b,x,e,y,z,A,B,C,D,E,F,f,G,H,I int32
var J,K,L,g,N,O,h,P,i,Q,R,S,T,U,j,V int32
var k,W,X,l,Y,n,Z,o,aa,ab,ac,ad,ae,af,ag,p int32
var ah,q,ai,r,aj,ak,al,am,an,ao,d int32
var s,c,ap,t,u,v,aq,ar int64
w=m.G0
b=w-144
m.G0=b
if l0==0{goto d
}
x=int32(*_u8(a,uint32(l0)+1075))
if x&64==0{goto d
}
e= *_i32(a,uint32(l0)+2064)
if e!=0{goto k
}
A= *(*int32)(unsafe.Add(a,_consts[97]))
if A<=0{goto d
}
l:B=int32(*_u8(a,uint32(l1)+152))
C= *_i32(a,uint32(B<<2)+uint32(_consts[98]))
*_i32(a,uint32(b)+128)=C
Fn24498(m,l0,9553326,b+128)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d:s= *_i64(a,uint32(l0)+752)
if s==0{goto h
}
if l3<=s{goto h
}
Fn24486(m,l0,9075283,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=63
b:m.G0=b+144
return d
k:y= *_i32(a,uint32(e)+4)
if y<=0{goto d
}
z= *(*int32)(unsafe.Add(a,_consts[97]))
if 0<z{goto l
}
goto d
a:return 0
h: *_i64(a,uint32(l2)+16)=l3
c= *_i64(a,uint32(l0)+1920)
if c!=0{goto m
}
ag= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(b)+16)=ag
p=Fn24833(m,l0,l1,8620172,b+16)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if p!=0{d=p
goto b
}
q=int32(*_u8(a,uint32(l1)+152))
if q==34{goto c
}
ai=int32(*_u8(a,uint32(l0)+1075))
if ai&64==0{goto c
}
r= *_i32(a,uint32(l0)+2064)
if r!=0{goto n
}
al= *(*int32)(unsafe.Add(a,_consts[97]))
if al<=0{goto c
}
o: *_i32(a,uint32(b)+4)=9223966
am= *_i32(a,uint32(q<<2)+uint32(_consts[98]))
*_i32(a,uint32(b))=am
Fn24498(m,l0,9158798,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c:ao=34
*_u8(a,uint32(l1)+152)=uint8(ao)
p:d=0
goto b
m:if l3== -1{goto q
}
if c<0{goto r
}
if l3<c{goto s
}
u=l3-c
*_i64(a,uint32(l2)+16)=u
v=u
t:if v!=0{goto g
}
Fn25138(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(l0)+1075))
if L&64==0{goto i
}
g= *_i32(a,uint32(l0)+2064)
if g!=0{goto u
}
v:Fn24489(m,l0,9075577,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i: *_i32(a,uint32(l2)+8)=2
h=int32(*_u8(a,uint32(l1)+152))
if h==0{goto e
}
P=int32(*_u8(a,uint32(l0)+1075))
if P&64==0{goto e
}
i= *_i32(a,uint32(l0)+2064)
if i!=0{goto w
}
S= *(*int32)(unsafe.Add(a,_consts[97]))
if S<=0{goto e
}
x: *_i32(a,uint32(b)+84)=9237888
T= *_i32(a,uint32(h<<2)+uint32(_consts[98]))
*_i32(a,uint32(b)+80)=T
Fn24498(m,l0,9158798,b+80)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e:j=0
*_u8(a,uint32(l1)+152)=uint8(j)
d=j
goto b
g:V=int32(*_u8(a,uint32(l0)+1075))
if V&64==0{goto j
}
k= *_i32(a,uint32(l0)+2064)
if k!=0{goto y
}
z:aq= *_i64(a,uint32(l0)+1920)
*_i64(a,uint32(b)+64)=aq
Fn24489(m,l0,9011501,b- -64)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j:ar= *_i64(a,uint32(l0)+1920)
*_i64(a,uint32(b)+48)=ar
l=Fn24833(m,l0,l1,9012564,b+48)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if l!=0{d=l
goto b
}
n=int32(*_u8(a,uint32(l1)+152))
if n==29{goto f
}
Z=int32(*_u8(a,uint32(l0)+1075))
if Z&64==0{goto f
}
o= *_i32(a,uint32(l0)+2064)
if o!=0{goto A
}
ac= *(*int32)(unsafe.Add(a,_consts[97]))
if ac<=0{goto f
}
B: *_i32(a,uint32(b)+36)=9183458
ad= *_i32(a,uint32(n<<2)+uint32(_consts[98]))
*_i32(a,uint32(b)+32)=ad
Fn24498(m,l0,9158798,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f:af=29
*_u8(a,uint32(l1)+152)=uint8(af)
goto p
C: *_i64(a,uint32(l2)+16)=t
*_i64(a,uint32(l0)+1920)=l3+c
goto g
q:F=int32(*_u8(a,uint32(l0)+1075))
if F&64==0{goto g
}
f= *_i32(a,uint32(l0)+2064)
if f!=0{goto D
}
E:Fn24489(m,l0,9288012,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
ap= *_i64(a,uint32(l2)+16)
v=ap
goto t
D:G= *_i32(a,uint32(f)+4)
if G<=0{goto g
}
goto E
r:t=0-c
if t<=l3{goto C
}
*_i64(a,uint32(b)+104)=l3
*_i64(a,uint32(b)+96)=c
Fn24486(m,l0,9531948,b+96)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d=36
goto b
s: *_i64(a,uint32(b)+120)=l3
*_i64(a,uint32(b)+112)=c
Fn24486(m,l0,9531948,b+112)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=36
goto b
u:N= *_i32(a,uint32(g)+4)
if N<=0{goto i
}
goto v
w:Q= *_i32(a,uint32(i)+4)
if Q<=0{goto e
}
R= *(*int32)(unsafe.Add(a,_consts[97]))
if 0<R{goto x
}
goto e
y:W= *_i32(a,uint32(k)+4)
if W<=0{goto j
}
goto z
A:aa= *_i32(a,uint32(o)+4)
if aa<=0{goto f
}
ab= *(*int32)(unsafe.Add(a,_consts[97]))
if 0<ab{goto B
}
goto f
n:aj= *_i32(a,uint32(r)+4)
if aj<=0{goto c
}
ak= *(*int32)(unsafe.Add(a,_consts[97]))
if 0<ak{goto o
}
goto c
goto c
}
func Fn24915(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,S,T,b,i,U,v,o,V,W,w,j,X,Y,Z,aa int32
var d,c,x,y,z,g,p,A,ab,q,B,ac,r,C,ad,D int32
var ae,e,k,af,f,ag,ah,h,E,ai,F,aj,G,ak,al,am int32
var an,H,ao,ap,I,J,aq,s,K,ar,L,as,at,N,au,O int32
var P,av,aw,t,ax,ay,az,aA,aB,l,aC,aD,aE,aF,n,aG int32
var aH,Q,aI,u int32
var aJ,aK,aL,aM,aN int64
R=m.G0
S=m.G4
if R-S<65536{goto i
}
T=m.G0
b=T-96
m.G0=b
i=Fn24524(m,l0,8398516)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v=0
*_u8(a,uint32(l1))=uint8(v)
if i==v{goto j
}
o=l0+1096
Fn25425(m,o)
a=m.M
aJ= *_i64(a,uint32(o)+8)
*_i64(a,uint32(i)+56)=aJ
aK= *_i64(a,uint32(o))
*_i64(a,uint32(i)+48)=aK
V=int32(*_u8(a,uint32(i)+65))
W=V&254
*_u8(a,uint32(i)+65)=uint8(W)
w=0
*_i32(a,uint32(b)+92)=w
aL= *(*int64)(unsafe.Add(a,_consts[99]))
*_i64(a,uint32(b)+77)=aL
aM= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(b)+72)=aM
j= *_i32(a,uint32(l0)+2092)
if j!=0{goto k
}
d=w
c=0
l:x=0
if c!=0{goto m
}
y=x
n:if d!=0{goto o
}
z=0
p:g=d+c+y+z+24
if g==0{e=x
goto b
}
p=int32(uint32(g)>>7)
if p!=0{goto q
}
A=0
r:ab=g&127|A
*_u8(a,uint32(b)+92)=uint8(ab)
if p==0{e=1
goto b
}
q=int32(uint32(g)>>14)
if q!=0{goto s
}
B=0
t:ac=p&127|B
*_u8(a,uint32(b)+93)=uint8(ac)
if q==0{e=2
goto b
}
r=int32(uint32(g)>>21)
if r!=0{goto u
}
C=0
v:ad=q&127|C
*_u8(a,uint32(b)+94)=uint8(ad)
if r==0{e=3
goto b
}
if 268435456<=uint32(g){goto w
}
D=0
x:ae=r&127|D
*_u8(a,uint32(b)+95)=uint8(ae)
e=4
b:k=g+e+1
if 268435455<uint32(k){goto y
}
af= *(*int32)(unsafe.Add(a,_consts[101]))
f=m.T0[af].(func(*base.Module,int32,int32)int32)(m,1,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if f==0{goto z
}
ah=16
*_u8(a,uint32(f))=uint8(ah)
if e!=0{goto A
}
B:h=e+f
E=9
ai=15360
*_u16(a,uint32(h+E))=uint16(ai)
*_i64(a,uint32(h+1))=145333809100686336
F=Fn24956(m,l0,b+72|4,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
G=Fn37997(m,b+72)
a=m.M
if G!=12{goto C
}
al=3072
*_u16(a,uint32(h)+11)=uint16(al)
am= *_i32(a,uint32(b)+80)
*_i32(a,uint32(h+21))=am
aN= *_i64(a,uint32(b)+72)
*_i64(a,uint32(h+13))=aN
an=int32(*_u8(a,uint32(l0)+1075))
if an&64==0{goto d
}
H= *_i32(a,uint32(l0)+2064)
if H!=0{goto D
}
E: *_i32(a,uint32(b)+48)=b+72
Fn24489(m,l0,9570264,b+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
d:I=e+25
J=I+c
if c!=0{goto F
}
N=J
G:if d==0{goto e
}
if 65535<uint32(d){goto H
}
au= *_i32(a,uint32(j)+4)
O=8
P=h+O
av=int32(*_u8(a,uint32(P)))
aw=av|64
*_u8(a,uint32(P))=uint8(aw)
t=N+f
*_u8(a,uint32(t+1))=uint8(d)
ax=int32(uint32(d)>>(uint(O)%32))
*_u8(a,uint32(t))=uint8(ax)
if d==0{goto e
}
base.MemoryCopy(m,t+2,au,d)
e:if F!=0{l=F
goto f
}
ay=Fn24916(m,l0,f,k)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
l=ay
f:Fn25406(m,f,k)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[96]))
m.T0[aD].(func(*base.Module,int32))(m,f)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn24664(m,l0+2092)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if l==0{goto I
}
n=l
g: *_i32(a,uint32(b))=n
Fn24486(m,l0,8463649,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
u=n
h:m.G0=b+96
return u
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:u=2
goto h
k:X= *_i32(a,uint32(j))
Y=Fn37997(m,X)
a=m.M
Z= *_i32(a,uint32(j)+4)
aa=Fn37997(m,Z)
a=m.M
d=aa
c=Y
goto l
m:y=2
goto n
o:z=2
goto p
q:A= -128
goto r
s:B= -128
goto t
u:C= -128
goto v
w:D= -128
goto x
I:aH= *_i32(a,uint32(l0)+16)
Q=Fn25192(m,aH,8746116)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if Q!=0{goto J
}
K:u=0
goto h
y:n=8
goto g
z:n=27
goto g
A:base.MemoryCopy(m,f+1,b+92,e)
goto B
c:l=8
goto f
C: *_i32(a,uint32(b)+64)=G
Fn24486(m,l0,9155882,b- -64)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto c
D:ao= *_i32(a,uint32(H)+4)
if ao<=0{goto d
}
goto E
H: *_i32(a,uint32(b)+16)=d
Fn24486(m,l0,9155857,b+16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
L: *_i32(a,uint32(b)+32)=c
Fn24486(m,l0,9155832,b+32)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
F:if 65535<uint32(c){goto L
}
aq= *_i32(a,uint32(j))
s=f+I
K=8
ar=int32(uint32(c)>>(uint(K)%32))
*_u8(a,uint32(s))=uint8(ar)
*_u8(a,uint32(s+1))=uint8(c)
L=h+K
as=int32(*_u8(a,uint32(L)))
at=as|128
*_u8(a,uint32(L))=uint8(at)
if c!=0{goto M
}
N:N=J+2
goto G
M:base.MemoryCopy(m,s+2,aq,c)
goto N
J: *_i64(a,uint32(Q))=8589934592
goto K
}
func Fn25694(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var p,b,q,r,g,s,t,u,h,v,c,w,x,y,z,A int32
var B,C,D,E,F,G,H,I,J,K,L,N,O,P,Q,i int32
var R,S,T,U,V,j,W,d,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,k,ar,as,at int32
var e,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,l,aO,aP,aQ,aR,aS,n,aT,f,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,o,be,bf,bg int32
p=m.G0
b=p-16
m.G0=b
if l0<=383{goto g
}
if l0!=384{goto h
}
U= *_i32(a,uint32(l3))
if U==0{goto i
}
j:if l4==0{goto b
}
d=0
k:X=Fn25627(m,b+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto d
}
Z= *_i32(a,uint32(l2)+120)
aa= *_i32(a,uint32(l2)+132)
ab=Fn25624(m,b+12,Z,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto d
}
ad=Fn25624(m,b+12,l2+16,48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto d
}
if d!=0{goto l
}
ai=Fn25624(m,b+12,l5,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai==0{goto d
}
ak= *_i32(a,uint32(l1)+88)
al= *_i32(a,uint32(l1)+92)
am=Fn25624(m,b+12,ak,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto d
}
m:ao= *_i32(a,uint32(l3))
ap=Fn25625(m,b+12,ao+d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto d
}
k=d+48
if uint32(k)<uint32(l4){d=k
goto k
}
b:m.G0=b+16
return
n:aR= *_i32(a,uint32(l3))
if aR==0{goto o
}
p:if l4==0{goto b
}
f=0
q:aU=Fn25623(m,b+12)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto c
}
aW= *_i32(a,uint32(l2)+120)
aX= *_i32(a,uint32(l2)+132)
aY=Fn25624(m,b+12,aW,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto c
}
a0=Fn25624(m,b+12,l2+16,20)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto c
}
if f!=0{goto r
}
a5=Fn25624(m,b+12,l5,1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto c
}
a7= *_i32(a,uint32(l1)+88)
a8= *_i32(a,uint32(l1)+92)
a9=Fn25624(m,b+12,a7,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto c
}
s:bb= *_i32(a,uint32(l3))
bc=Fn25625(m,b+12,bb+f)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if bc==0{goto c
}
o=f+20
if uint32(o)<uint32(l4){f=o
goto q
}
goto b
t:e=0
u:au=Fn25626(m,b+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto e
}
aw= *_i32(a,uint32(l2)+120)
ax= *_i32(a,uint32(l2)+132)
ay=Fn25624(m,b+12,aw,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto e
}
aA=Fn25624(m,b+12,l2+16,32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto e
}
if e!=0{goto v
}
aF=Fn25624(m,b+12,l5,1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto e
}
aH= *_i32(a,uint32(l1)+88)
aI= *_i32(a,uint32(l1)+92)
aJ=Fn25624(m,b+12,aH,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{goto e
}
w:aL= *_i32(a,uint32(l3))
aM=Fn25625(m,b+12,aL+e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{goto e
}
l=e+32
if uint32(l)<uint32(l4){e=l
goto u
}
goto b
g:if l0==1{goto n
}
if l0!=256{goto b
}
q= *_i32(a,uint32(l3))
if q==0{goto x
}
y:if l4==0{goto b
}
goto t
x:r= *_i32(a,uint32(l1)+4)
g=m.T0[r].(func(*base.Module,int32,int32)int32)(m,l4+32,l1)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
*_i32(a,uint32(l3))=g
if g==0{goto b
}
goto y
a:return
h:if l0!=512{goto b
}
t= *_i32(a,uint32(l3))
if t==0{goto z
}
A:if l4==0{goto b
}
c=0
B:w=Fn25628(m,b+12)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{goto f
}
y= *_i32(a,uint32(l2)+120)
z= *_i32(a,uint32(l2)+132)
A=Fn25624(m,b+12,y,z)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto f
}
C=Fn25624(m,b+12,l2+16,64)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto f
}
if c!=0{goto C
}
H=Fn25624(m,b+12,l5,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto f
}
J= *_i32(a,uint32(l1)+88)
K= *_i32(a,uint32(l1)+92)
L=Fn25624(m,b+12,J,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto f
}
D:O= *_i32(a,uint32(l3))
P=Fn25625(m,b+12,O+c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto f
}
i=c- -64
if uint32(i)<uint32(l4){c=i
goto B
}
goto b
z:u= *_i32(a,uint32(l1)+4)
h=m.T0[u].(func(*base.Module,int32,int32)int32)(m,l4- -64,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(l3))=h
if h==0{goto b
}
goto A
E:R= *_i32(a,uint32(l3))
S= *_i32(a,uint32(l1)+12)
m.T0[S].(func(*base.Module,int32,int32))(m,R,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l3))=0
goto b
f:goto E
C:E= *_i32(a,uint32(l3))
F=Fn25624(m,b+12,E,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto D
}
goto f
i:V= *_i32(a,uint32(l1)+4)
j=m.T0[V].(func(*base.Module,int32,int32)int32)(m,l4+48,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l3))=j
if j==0{goto b
}
goto j
F:ar= *_i32(a,uint32(l3))
as= *_i32(a,uint32(l1)+12)
m.T0[as].(func(*base.Module,int32,int32))(m,ar,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l3))=0
goto b
d:goto F
l:af= *_i32(a,uint32(l3))
ag=Fn25624(m,b+12,af,d)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto m
}
goto d
G:aO= *_i32(a,uint32(l3))
aP= *_i32(a,uint32(l1)+12)
m.T0[aP].(func(*base.Module,int32,int32))(m,aO,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(l3))=0
goto b
e:goto G
v:aC= *_i32(a,uint32(l3))
aD=Fn25624(m,b+12,aC,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto w
}
goto e
o:aS= *_i32(a,uint32(l1)+4)
n=m.T0[aS].(func(*base.Module,int32,int32)int32)(m,l4+20,l1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(l3))=n
if n==0{goto b
}
goto p
H:be= *_i32(a,uint32(l3))
bf= *_i32(a,uint32(l1)+12)
m.T0[bf].(func(*base.Module,int32,int32))(m,be,l1)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l3))=0
goto b
c:goto H
r:a2= *_i32(a,uint32(l3))
a3=Fn25624(m,b+12,a2,f)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3!=0{goto s
}
goto c
goto c
}
func Fn27239(m*base.Module,l0 int32){a:=m.M
var aC,d,w,g,x,y,z,aD,q,e,aE,r,b,A,aF,B int32
var aG,C,aH,D,aI,E,aJ,F,aK,G,aL,H,aM,I,aN,j int32
var J,aO,K,aP,L,aQ,N,aR,O,aS,P,aT,Q,aU,k,R int32
var aV,S,aW,T,aX,h,aY,U,V,c,s,l,W,X,i,Y int32
var aZ,Z,a0,aa,n,o,a1,ab,a2,ac,a3,t,a4,a5,ad,a6 int32
var ae,a7,af,a8,ag,a9,ah,ba,ai,bb,aj,bc,ak,bd,al,be int32
var am,bf,an,bg,ao,bh,ap,bi,u,aq,p,v,bj,ar,bk,as int32
var bl,at,bm,au,bn,av,bo,f,bp,bq,br,bs,aw,ax,bt,ay int32
var bu,az int32
var aA,aB int64
aC=int32(*_u8(a,uint32(l0)+uint32(_consts[102])))
if aC!=0{d=1
}else{d=3
}
w= *_i32(a,uint32(l0)+uint32(_consts[103]))
g= *_i32(a,uint32(l0)+uint32(_consts[104]))
if w<g{x=w
}else{x=g
}
y= *_i32(a,uint32(l0)+uint32(_consts[105]))
if y<g{z=y
}else{z=g
}
aD=int32(*_u8(a,uint32(l0)+uint32(_consts[106])))
q=g
e=1
for{if e<q{aE= *_i32(a,uint32(l0)+uint32(_consts[107]))
r=aE+e*404
b= *_i32(a,uint32(r)+8)
*_i32(a,uint32(r)+4)=b
if b==0{az=q
}else{A= *_i32(a,uint32(b)+uint32(_consts[108]))
if A!=0{aF= *_i32(a,uint32(A-4))
Fn38023(m,aF)
a=m.M
}else{}
B= *_i32(a,uint32(b)+uint32(_consts[109]))
if B!=0{aG= *_i32(a,uint32(B-4))
Fn38023(m,aG)
a=m.M
}else{}
C= *_i32(a,uint32(b)+uint32(_consts[110]))
if C!=0{aH= *_i32(a,uint32(C-4))
Fn38023(m,aH)
a=m.M
}else{}
D= *_i32(a,uint32(b)+uint32(_consts[111]))
if D!=0{aI= *_i32(a,uint32(D-4))
Fn38023(m,aI)
a=m.M
}else{}
E= *_i32(a,uint32(b)+uint32(_consts[112]))
if E!=0{aJ= *_i32(a,uint32(E-4))
Fn38023(m,aJ)
a=m.M
}else{}
F= *_i32(a,uint32(b)+uint32(_consts[113]))
if F!=0{aK= *_i32(a,uint32(F-4))
Fn38023(m,aK)
a=m.M
}else{}
G= *_i32(a,uint32(b)+uint32(_consts[114]))
if G!=0{aL= *_i32(a,uint32(G-4))
Fn38023(m,aL)
a=m.M
}else{}
H= *_i32(a,uint32(b)+uint32(_consts[115]))
if H!=0{aM= *_i32(a,uint32(H-4))
Fn38023(m,aM)
a=m.M
}else{}
I= *_i32(a,uint32(b)+uint32(_consts[116]))
if I!=0{aN= *_i32(a,uint32(I-4))
Fn38023(m,aN)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[116]))=0
aA=0
*_i64(a,uint32(b)+uint32(_consts[114]))=aA
*_i64(a,uint32(b)+uint32(_consts[112]))=aA
j=153136
for{if j==153144{break
}
ay= *_i32(a,uint32(b+j))
if ay!=0{bu= *_i32(a,uint32(ay-4))
Fn38023(m,bu)
a=m.M
}else{}
j=j+4
continue
break
}
J= *_i32(a,uint32(b)+uint32(_consts[117]))
if J!=0{aO= *_i32(a,uint32(J-4))
Fn38023(m,aO)
a=m.M
}else{}
K= *_i32(a,uint32(b)+uint32(_consts[118]))
if K!=0{aP= *_i32(a,uint32(K-4))
Fn38023(m,aP)
a=m.M
}else{}
L= *_i32(a,uint32(b)+uint32(_consts[119]))
if L!=0{aQ= *_i32(a,uint32(L-4))
Fn38023(m,aQ)
a=m.M
}else{}
N= *_i32(a,uint32(b)+uint32(_consts[120]))
if N!=0{aR= *_i32(a,uint32(N-4))
Fn38023(m,aR)
a=m.M
}else{}
O= *_i32(a,uint32(b)+uint32(_consts[121]))
if O!=0{aS= *_i32(a,uint32(O-4))
Fn38023(m,aS)
a=m.M
}else{}
P= *_i32(a,uint32(b)+uint32(_consts[122]))
if P!=0{aT= *_i32(a,uint32(P-4))
Fn38023(m,aT)
a=m.M
}else{}
aB=0
*_i64(a,uint32(b)+uint32(_consts[120]))=aB
*_i64(a,uint32(b)+uint32(_consts[122]))=aB
Q= *_i32(a,uint32(b)+uint32(_consts[123]))
if Q!=0{aU= *_i32(a,uint32(Q-4))
Fn38023(m,aU)
a=m.M
}else{}
k=153072
for{if k==153080{break
}
aw=b+k
ax= *_i32(a,uint32(aw))
if ax!=0{bt= *_i32(a,uint32(ax-4))
Fn38023(m,bt)
a=m.M
}else{}
*_i32(a,uint32(aw))=0
k=k+4
continue
break
}
R= *_i32(a,uint32(b)+uint32(_consts[124]))
if R!=0{aV= *_i32(a,uint32(R-4))
Fn38023(m,aV)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[124]))=0
S= *_i32(a,uint32(b)+uint32(_consts[125]))
if S!=0{aW= *_i32(a,uint32(S-4))
Fn38023(m,aW)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[125]))=0
T= *_i32(a,uint32(b)+uint32(_consts[126]))
if T!=0{aX= *_i32(a,uint32(T-4))
Fn38023(m,aX)
a=m.M
}else{}
h= *_i32(a,uint32(b)+uint32(_consts[127]))
if h==0{}else{aY= *_i32(a,uint32(h)+312)
Fn26114(m,aY)
a=m.M
U=0
if U<d{V=d
}else{V=U
}
c=h+252
s=V
for{if s==0{break
}
i=0
*_i32(a,uint32(c))=i
*_i32(a,uint32(c+24))=i
*_i32(a,uint32(c+12))=i
Y=c+36
aZ= *_i32(a,uint32(Y))
Fn26114(m,aZ)
a=m.M
*_i32(a,uint32(Y))=i
Z=c+48
a0= *_i32(a,uint32(Z))
Fn26114(m,a0)
a=m.M
*_i32(a,uint32(Z))=i
c=c+4
s=s-1
continue
break
}
l=244
for{if l==252{break
}
W=h+l
X= *_i32(a,uint32(W))
if X!=0{Fn26114(m,X)
a=m.M
*_i32(a,uint32(W))=0
}else{}
l=l+4
continue
break
}
Fn26114(m,h)
a=m.M
}
aa=0
*_i32(a,uint32(b)+uint32(_consts[127]))=aa
n=aa
for{if n==12{break
}
o=b+153028+n
a1= *_i32(a,uint32(o))
Fn26114(m,a1)
a=m.M
ab=o+12
a2= *_i32(a,uint32(ab))
Fn26114(m,a2)
a=m.M
ac=o+24
a3= *_i32(a,uint32(ac))
Fn26114(m,a3)
a=m.M
t=0
*_i32(a,uint32(ac))=t
*_i32(a,uint32(ab))=t
*_i32(a,uint32(o))=t
n=n+4
continue
break
}
a4= *_i32(a,uint32(b)+uint32(_consts[128]))
Fn26114(m,a4)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[128]))=0
if e<z{if aD!=0{a5= *_i32(a,uint32(b)+uint32(_consts[129]))
*_i32(a,uint32(b)+uint32(_consts[129]))=a5<<1
}else{}
ad= *_i32(a,uint32(b)+uint32(_consts[130]))
if ad!=0{a6= *_i32(a,uint32(ad-4))
Fn38023(m,a6)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[130]))=0
ae= *_i32(a,uint32(b)+uint32(_consts[131]))
if ae!=0{a7= *_i32(a,uint32(ae-4))
Fn38023(m,a7)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[131]))=0
af= *_i32(a,uint32(b)+uint32(_consts[132]))
if af!=0{a8= *_i32(a,uint32(af-4))
Fn38023(m,a8)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[132]))=0
ag= *_i32(a,uint32(b)+uint32(_consts[129]))
if ag!=0{a9= *_i32(a,uint32(ag-4))
Fn38023(m,a9)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[129]))=0
}else{}
if e<x{ah= *_i32(a,uint32(b)+uint32(_consts[133]))
if ah!=0{ba= *_i32(a,uint32(ah-4))
Fn38023(m,ba)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[133]))=0
ai= *_i32(a,uint32(b)+uint32(_consts[134]))
if ai!=0{bb= *_i32(a,uint32(ai-4))
Fn38023(m,bb)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[134]))=0
aj= *_i32(a,uint32(b)+uint32(_consts[135]))
if aj!=0{bc= *_i32(a,uint32(aj-4))
Fn38023(m,bc)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[135]))=0
ak= *_i32(a,uint32(b)+uint32(_consts[136]))
if ak!=0{bd= *_i32(a,uint32(ak-4))
Fn38023(m,bd)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[136]))=0
al= *_i32(a,uint32(b)+uint32(_consts[137]))
if al!=0{be= *_i32(a,uint32(al-4))
Fn38023(m,be)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[137]))=0
}else{}
am= *_i32(a,uint32(b)+uint32(_consts[138]))
if am!=0{bf= *_i32(a,uint32(am-4))
Fn38023(m,bf)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[138]))=0
an= *_i32(a,uint32(b)+uint32(_consts[139]))
if an!=0{bg= *_i32(a,uint32(an-4))
Fn38023(m,bg)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[139]))=0
ao= *_i32(a,uint32(b)+uint32(_consts[140]))
if ao!=0{bh= *_i32(a,uint32(ao-4))
Fn38023(m,bh)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[140]))=0
ap= *_i32(a,uint32(b)+uint32(_consts[141]))
if ap!=0{bi= *_i32(a,uint32(ap-4))
Fn38023(m,bi)
a=m.M
}else{}
u=0
*_i32(a,uint32(b)+uint32(_consts[141]))=u
if u<d{aq=d
}else{aq=u
}
p=b
v=aq
for{if v==0{break
}
bj= *_i32(a,uint32(p))
Fn26114(m,bj)
a=m.M
*_i32(a,uint32(p))=0
p=p+72
v=v-1
continue
break
}
ar= *_i32(a,uint32(b)+uint32(_consts[142]))
if ar!=0{bk= *_i32(a,uint32(ar-4))
Fn38023(m,bk)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[142]))=0
as= *_i32(a,uint32(b)+uint32(_consts[143]))
if as!=0{bl= *_i32(a,uint32(as-4))
Fn38023(m,bl)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[143]))=0
at= *_i32(a,uint32(b)+uint32(_consts[144]))
if at!=0{bm= *_i32(a,uint32(at-4))
Fn38023(m,bm)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[144]))=0
au= *_i32(a,uint32(b)+uint32(_consts[145]))
if au!=0{bn= *_i32(a,uint32(au-4))
Fn38023(m,bn)
a=m.M
}else{}
*_i32(a,uint32(b)+uint32(_consts[145]))=0
av= *_i32(a,uint32(b)+uint32(_consts[146]))
if av!=0{bo= *_i32(a,uint32(av-4))
Fn38023(m,bo)
a=m.M
}else{}
f=0
*_i32(a,uint32(b)+uint32(_consts[146]))=f
bp= *_i32(a,uint32(b)+uint32(_consts[147]))
Fn27549(m,bp,d,f,f,f)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[147]))=f
bq= *_i32(a,uint32(b)+uint32(_consts[148]))
Fn26114(m,bq)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[148]))=f
if b!=0{br= *_i32(a,uint32(b-4))
Fn38023(m,br)
a=m.M
}else{}
*_i64(a,uint32(r)+4)=0
bs= *_i32(a,uint32(l0)+uint32(_consts[104]))
az=bs
}
q=az
e=e+1
continue
}
break
break
}
return
}
func Fn29184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var g,aj,b,k,f,h,l,r,L,ak,s,t,d,i,N,O int32
var P,u,v,w,Q,R,S,c,T,x,n,y,z,U,A,V int32
var B,W,X,al,Y,am,an,ao,ap,Z,aq,ar,as,o,C,p int32
var at,aa,q,au,j,e,ab,D,ac,av,aw,ax,ay,az,E,aA int32
var aB,aC,F,ad,G,H,I,ae,aD,af,ag,aE,aF,ah,aG,aH int32
var aI,J int32
var ai,K int64
var aJ,aK,aL,aM float64
g=0
ai=0
aj=m.G0
b=aj-96
m.G0=b
*_i64(a,uint32(b)+88)=ai
*_i64(a,uint32(b)+80)=ai
k=l2*12
f= *_i32(a,uint32(k)+uint32(_consts[149]))
if g<l4{goto g
}
h=g
h:l=l3
r=h
i:if r!=0{goto j
}
if l1==0{J=g
goto d
}
if l1<f*5{J=g
goto d
}
L=24
if l4!=0{goto k
}
l:s=l4*L
t=Fn26112(m,s)
a=m.M
if t==0{goto e
}
if s!=0{goto m
}
n:d=t
o:i=Fn26111(m,8,l1*(l4+1)<<2)
a=m.M
N=base.B2i32(d!=0)&base.B2i32(i!=0)
if N!=0{goto p
}
aG=1
*_u8(a,uint32(l5))=uint8(aG)
q:if i!=0{goto r
}
s:if d!=0{goto t
}
u:J=N
d:m.G0=b+96
return J
g:h=l4
goto h
j:base.MemoryCopy(m,l,int32(25382800),int32(48))
*_i32(a,uint32(l+52))=0
l=l+56
r=r-1
goto i
e:d=0
goto o
k:ak=base.I32_div_u_s(int32(2147418101),l4)
if uint32(ak)<uint32(L){goto e
}
goto l
m:base.MemoryFill(m,t,int32(0),s)
goto n
p:O=base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(l1),float64(0.1)))
if O<f{goto v
}
P=O
w:u=h
v=i
w=d+16
x:if u!=0{goto y
}
K=0
*_i64(a,uint32(b)+72)=K
*_i64(a,uint32(b)+64)=K
*_i64(a,uint32(b)+56)=K
*_i32(a,uint32(b)+72)=i+l1*l4<<2
Q=0
if Q<f{goto z
}
R=Q
A:S= *_i32(a,uint32(k)+uint32(_consts[150]))
c=d
T=l1
x=g
B:if x!=20{goto C
}
Fn37972(m,d,l4,24,18741)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
j=0
D:if j==h{goto q
}
e=d+j*24
ab= *_i32(a,uint32(e))
if ab<=0{goto c
}
D=5
ac=ab
E:if D==0{goto f
}
av= *_i32(a,uint32(e)+16)
aw=m.T0[S].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,av,ac,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto c
}
ay= *_i32(a,uint32(k)+uint32(_consts[151]))
m.T0[ay].(func(*base.Module,int32,int32,int32,int32))(m,b,l0,l1,b+56)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
E= *_i32(a,uint32(b)+56)
aA= *_i32(a,uint32(e))
if E<=aA{goto f
}
aB= *_i32(a,uint32(e)+16)
aC= *_i32(a,uint32(b)+72)
*_i32(a,uint32(e)+16)=aC
*_i32(a,uint32(e))=E
aK= *_f64(a,uint32(b)+64)
*_f64(a,uint32(e)+8)=aK
*_i32(a,uint32(b)+72)=aB
D=D-1
ac=E
goto E
v:P=f
goto w
y: *_i32(a,uint32(w))=v
u=u-1
v=v+l1<<2
w=w+24
goto x
z:R=f
goto A
C:n=0
y=T
z=1
F:if n!=R{goto G
}
am=m.T0[S].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+80,f,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{q=c
goto b
}
ao= *_i32(a,uint32(k)+uint32(_consts[151]))
m.T0[ao].(func(*base.Module,int32,int32,int32,int32))(m,b,l0,l1,b+56)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Z= *_i32(a,uint32(b)+56)
if Z<P{q=c
goto b
}
aq=Fn29186(m,b+56,c)
a=m.M
if int32(uint32(aq)>>31)==0{q=c
goto b
}
ar= *_i32(a,uint32(c)+16)
as= *_i32(a,uint32(b)+72)
*_i32(a,uint32(c)+16)=as
*_i32(a,uint32(c))=Z
aJ= *_f64(a,uint32(b)+64)
*_f64(a,uint32(c)+8)=aJ
*_i32(a,uint32(b)+72)=ar
o=d
C=h
p=c
H:if C==0{q=p
goto b
}
at=Fn29186(m,p,o)
a=m.M
if int32(uint32(at)>>31)!=0{goto I
}
aa=p
J:o=o+24
C=C-1
p=aa
goto H
G:U=y
K:A=U*1103515245+12345
V=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(A)*base.I64_extend_i32_u(l1))>>32))
B=b+80
W=z
L:X=W-1
if X==0{*_i32(a,uint32(b+80+n<<2))=V
Y=1
n=n+Y
y=A
z=z+Y
goto F
}
al= *_i32(a,uint32(B))
if al!=V{B=B+4
W=X
goto L
}
U=A
goto K
b:c=q
T=y
x=x+1
goto B
a:return 0
I:aa=o
goto J
c:j=j+1
goto D
M:F=l3+j*56
base.MemoryCopy(m,F,b,int32(48))
ad=0
G=ad
H=ad
I=4
N:ae= *_i32(a,uint32(e))
if ae<=H{goto O
}
aD= *_i32(a,uint32(F)+48)
af=aD+I
ag=4
aE= *_i32(a,uint32(e)+16)
aF= *_i32(a,uint32(aE+G))
ah=l0+aF<<5
aL= *_f64(a,uint32(ah))
*_i32(a,uint32(af-ag))=base.I32_trunc_sat_f64_s(base.F64_nearest(aL))
aM= *_f64(a,uint32(ah)+8)
*_i32(a,uint32(af))=base.I32_trunc_sat_f64_s(base.F64_nearest(aM))
G=G+ag
H=H+1
I=I+8
goto N
f:goto M
O: *_i32(a,uint32(F)+52)=ae
goto c
r:aH= *_i32(a,uint32(i-4))
Fn38023(m,aH)
a=m.M
goto s
t:aI= *_i32(a,uint32(d-4))
Fn38023(m,aI)
a=m.M
goto u
}
func Fn29312(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aE,c,aF,aG,aH,N,aI,aJ,aK,aL,aM,aN,O,b,aO,aP int32
var aQ,P,d,aR,Q,h,R,S,i,o,aS,aT,p,q,r,T int32
var f,aU,aV,U,aW,V,W,aX,aY,aZ,X,Y,a0,a1,s,t int32
var u,Z,g,a2,a3,aa,a4,ab,ac,a5,a6,a7,ad,ae,v,w int32
var j,e,af,k,l,a8,a9,n,ag,ah,ai,x,ba,bb,aj,y int32
var z,A,B,C,D,bc,ak,al,am,an,ao,bd,ap,aq,be,ar int32
var as,at,bf,bg,E,au,F,G,H,I,J,K,av,L,aw,bh int32
var bi,ax,ay,az,aA,bj,aB,aC,aD,bk,bl int32
aE=m.G0
c=aE-16
m.G0=c
aF= *_i32(a,uint32(l1)+uint32(_consts[152]))
if aF<=l2{goto a
}
aG= *_i32(a,uint32(l1)+uint32(_consts[153]))
if aG<=l3{goto a
}
aH=int32(*_u8(a,uint32(l1)+uint32(_consts[154])))
N=int32(*_u8(a,uint32(aH)+uint32(_consts[155])))
aI=base.I32_div_s(l3,N)
aJ=base.I32_div_s(l2,N)
aK= *_i32(a,uint32(l1)+uint32(_consts[156]))
aL= *_i32(a,uint32(l1)+uint32(_consts[157]))
aM= *_i32(a,uint32(l1)+uint32(_consts[158]))
aN= *_i32(a,uint32(l1)+uint32(_consts[159]))
O=2
b= *_i32(a,uint32(aM+aN*l2<<(uint(O)%32)+l3<<(uint(O)%32)))
aO=int32(*_u8(a,uint32(b)+155))
if aO&128!=0{goto d
}
aP=int32(*_i8(a,uint32(b)+16))
if 0<aP{goto d
}
aQ= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=aQ+1
a:m.G0=c+16
return
d:P=84
d=aL+aJ*aK*P+aI*P
aR= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=aR+1
Q=int32(*_i8(a,uint32(b)+17))
h=int32(*_u8(a,uint32(b)+2))
if h&247==16{goto f
}
if uint32((h-19)&255)<=3{goto g
}
a7= *_i32(a,uint32(l0)+20)
if 0<Q{goto h
}
ad=1
i: *_i32(a,uint32(l0)+20)=a7+ad
e:ae=2
v=l3<<(uint(ae)%32)
w=l2<<(uint(ae)%32)
j= *_i32(a,uint32(l1)+uint32(_consts[162]))
e= *_i32(a,uint32(j)+32)
af=int32(*_u8(a,uint32(b)))
k=int32(*_u8(a,uint32(af)+uint32(_consts[163])))
l=int32(*_u8(a,uint32(af)+uint32(_consts[164])))
a8=int32(*_u8(a,uint32(j)+140))
if a8&8!=0{goto j
}
E=0
au= *_i32(a,uint32(j)+40)
F=E
G=au+(e*(w+1)+v)
H=au+w*e+v
k:if F==l-base.B2i32(l!=E){goto a
}
I=H
J=k-base.B2i32(k!=E)
K=G
l:if J!=0{goto m
}
F=F+1
G=G+e
H=e+H
goto k
f:R=0
if R<Q{goto n
}
S=1
o:i=R
o=b+8
p:if i==S{goto e
}
aS=int32(*_u16(a,uint32(b)+155))
aT=int32(*_u8(a,uint32(b)+2))
p=int32(uint32(aS)>>4)&3+base.B2i32(uint32((aT-21)&255)<2)
q=int32(*_i8(a,uint32(b)+16))
r=int32(*_i8(a,uint32(b)+17))
if 0<r{goto q
}
aW=int32(*_u8(a,uint32(d)+40))
if uint32(p)<uint32(aW){goto r
}
V=d+q<<2+44
s:W=V
t:aX= *_i32(a,uint32(W))
*_i32(a,uint32(c+12))=aX
aY= *_i32(a,uint32(o))
*_i32(a,uint32(c)+8)=aY
Fn29314(m,l0,c+12,c+8,l1)
a=m.M
i=i+1
o=o+4
goto p
n:S=2
goto o
q:T=5
if base.B2i32(q<T)&base.B2i32(uint32(T)<=uint32(r))!=0{goto b
}
f= -9
u:if f==0{goto b
}
aU=int32(*_u8(a,uint32(f)+uint32(_consts[160])))
if aU==q&255{goto v
}
w:f=f+1
goto u
b:if i!=0{goto x
}
U=0
y:W=d+p<<3+U
goto t
v:aV=int32(*_u8(a,uint32(f)+uint32(_consts[161])))
if aV==r&255{goto b
}
goto w
x:U=4
goto y
r:V=d+p<<3
goto s
g:aZ= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=aZ+1
X=21
Y=base.B2i32(h==19)|base.B2i32(h==X)
a0=int32(*_u16(a,uint32(b)+155))
a1=int32(*_u8(a,uint32(b)+2))
s=int32(uint32(a0)>>4)&3+base.B2i32(uint32((a1-X)&255)<2)
t=int32(*_i8(a,uint32(b)+16))
u=int32(*_i8(a,uint32(b)+17))
if 0<u{goto z
}
a4=int32(*_u8(a,uint32(d)+40))
if uint32(s)<uint32(a4){goto A
}
ab=d+t<<2+44
B:ac=ab
C:a5= *_i32(a,uint32(ac))
*_i32(a,uint32(c+12))=a5
a6= *_i32(a,uint32(b+Y<<2)+8)
*_i32(a,uint32(c)+8)=a6
Fn29314(m,l0,c+12,c+8,l1)
a=m.M
goto e
z:Z=5
if base.B2i32(t<Z)&base.B2i32(uint32(Z)<=uint32(u))!=0{goto c
}
g= -9
D:if g==0{goto c
}
a2=int32(*_u8(a,uint32(g)+uint32(_consts[160])))
if a2==t&255{goto E
}
F:g=g+1
goto D
c:if Y!=0{goto G
}
aa=0
H:ac=d+s<<3+aa
goto C
E:a3=int32(*_u8(a,uint32(g)+uint32(_consts[161])))
if a3==u&255{goto c
}
goto F
G:aa=4
goto H
A:ab=d+s<<3
goto B
h:ad=2
goto i
j:a9= *_i32(a,uint32(j)+40)
n=1
ag=a9<<(uint(n)%32)
ah=3
ai=e<<(uint(n)%32)
x=0
ba= *_i32(a,uint32(l1)+uint32(_consts[165]))
bb= *_i32(a,uint32(ba)+72)
aj=bb-8
y=x
z=ag+(e*(l2<<(uint(ah)%32)|2)+l3<<(uint(ah)%32))
A=ag+w*e<<(uint(n)%32)+v<<(uint(n)%32)
I:if y==l-base.B2i32(l!=x){goto a
}
B=A
C=k-base.B2i32(k!=x)
D=z
J:if C==0{y=y+1
z=z+ai
A=ai+A
goto I
}
bc=int32(*_u16(a,uint32(D)))
ak=int32(*_u16(a,uint32(B)))
al=bc-ak
am=31
an=al>>(uint(am)%32)
ao=int32(uint32(al^an-an)>>(uint(aj)%32))
bd= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=ao+bd
ap=2
aq=B+ap
be=int32(*_u16(a,uint32(aq)))
ar=be-ak
as=ar>>(uint(am)%32)
at=int32(uint32(ar^as-as)>>(uint(aj)%32))
bf= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=at+bf
bg= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=bg+ao*at
B=aq
C=C-1
D=D+ap
goto J
m:av=int32(*_u8(a,uint32(I)))
L=1
aw=I+L
bh=int32(*_u8(a,uint32(aw)))
bi=int32(*_u8(a,uint32(K)))
ax=bi-av
ay=31
az=ax>>(uint(ay)%32)
aA=ax^az-az
bj= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+64)=aA+bj
aB=bh-av
aC=aB>>(uint(ay)%32)
aD=aB^aC-aC
bk= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=aD+bk
bl= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(l0)+68)=bl+aD*aA
I=aw
J=J-L
K=K+L
goto l
}
func Fn29557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int64{a:=m.M
var al,b,bC,am,bD,c,bE,w,g,bF,bG,an,x,bH,n,bI int32
var bJ,bK,bL,ao,y,bM,ap,aq,ar,bN,bO,bP,bQ,z,bR,bS int32
var bT,bU,bV,bW,bX,bY,as,at,bZ,f,b0,b1,b2,au,av,b3 int32
var b4,b5,A,aw,o,B,b6,b7,b8,ax,b9,ca,h,d,cb,cc int32
var cd,ce,cf,cg,C,ay,az,aA,p,aB,D,E,F,G,i,H int32
var ch,ci,cj,ck,cl,I,aC,aD,aE,J,K,L,N,j,O,cm int32
var cn,co,P,Q,aF,aG,aH,R,aI,aJ,aK,aL,aM,aN,S,T int32
var U,V,aO,aP,aQ,aR,W,aS,X,aT,aU,q,r,Y,s,cp int32
var cq,aV,Z,aa,aW,aX,aY,cr,cs,aZ,a0,ab,ac,ad,ae,a1 int32
var ct,cu,cv,a2,af,ag,a3,a4,a5,a6,cw,k,cx,cy,cz,a7 int32
var cA,cB,a8,l,cC,a9,ba,cD,cE,bb,bc,bd,be,bf int32
var cF,cG,cH,cI,t,cJ,bg,cK,cL,bh,bi,cM,cN,bj,bk,bl int64
var bm,u,bn,cO,cP,bo,ah,e,v,ai,bp,bq,cQ,cR,br,bs int64
var cS,cT,bt int64
var aj,ak,bu,bv,cU,bw,cV,bx,by,bz,cW,bA,bB float64
_,_,_,_,_=bK,bP,bT,bX,cC
al=m.G0
b=(al-32832)& -32
m.G0=b
bC= *_i32(a,uint32(l1)+uint32(_consts[166]))
am= *_i32(a,uint32(bC))
bD=255
*_u8(a,uint32(b)+31)=uint8(bD)
c=int32(*_u8(a,uint32(l2)+uint32(_consts[167])))
bE= *_i32(a,uint32(l0)+uint32(_consts[168]))
if bE!=0{goto c
}
h=int32(*_u8(a,uint32(l2)+uint32(_consts[172])))
d=h*c
cb= *_i32(a,uint32(l2<<4)+uint32(_consts[173]))
cc= *_i32(a,uint32(l1)+uint32(_consts[169]))
cd=int32(*_u8(a,uint32(cc)+140))
if cd&8!=0{goto d
}
ck= *_i32(a,uint32(l1)+24)
cl= *_i32(a,uint32(l1)+40)
I=0
if I<h{goto e
}
aC=I
f:aD=0
if aD<c{goto g
}
aE=aD
h:J=b+32
K=ck
L=l3
N=I
i:if base.B2i32(N==aC)==0{goto j
}
P=0
k:Q=b+32
aF=d
bj=0
l:aG=int32(*_i16(a,uint32(Q)))
bk=bj+base.I64_extend_i32_u(aG*aG)
aH=aF-1
if aH!=0{Q=Q+2
aF=aH
bj=bk
goto l
}
R=l5
aI=d
bl=0
m:aJ=int32(*_i16(a,uint32(R)))
bm=bl+base.I64_extend_i32_u(aJ*aJ)
aK=aI-1
if aK!=0{R=R+2
aI=aK
bl=bm
goto m
}
aL=b+32
aM=0
if aM<d{goto n
}
aN=aM
o:S=aN
T=l5
U=aL
V=aL
p:if S!=0{goto q
}
aT=l1+l2<<6+29392
aU=1
q=0
r=255
u=9223372036854775807
Y=0
r:s=base.I32_extend8_s(q)
if s<base.I32_extend8_s(cb){goto s
}
cS=int64(*_i32(a,uint32(l1)+uint32(_consts[174])))
cT=int64(*_i32(a,uint32(aT+base.I32_extend8_s(r)<<2)))
be=r
bt=u-(cS*cT+256)>>9
bf=Y
t: *_u8(a,uint32(am)+72)=uint8(be)
*_u8(a,uint32(am)+73)=uint8(bf)
m.G0=al
return bt
c:w= *_i32(a,uint32(l1)+24)
g= *_i32(a,uint32(l1)+40)
bF= *_i32(a,uint32(l1)+uint32(_consts[169]))
bG= *_i32(a,uint32(bF)+140)
an=bG&8
if an!=0{goto u
}
x=l3
v:bH=int32(*_u8(a,uint32(l2)+uint32(_consts[170])))
n=bH*56
bI= *_i32(a,uint32(l0))
bJ= *_i32(a,uint32(n+bI)+uint32(_consts[171]))
bK=m.T0[bJ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,w,g,x,c,b+32)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
ao=1
y=int32(uint32(c)>>(uint(ao)%32))
bM=int32(*_u8(a,uint32(l2)+uint32(_consts[172])))
ap=int32(uint32(bM)>>(uint(ao)%32))
aq=y+(w+g*ap)
ar=c*ap
bN= *_i32(a,uint32(l0))
bO= *_i32(a,uint32(bN+n)+uint32(_consts[171]))
bP=m.T0[bO].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aq,g,x+ar+y,c,b+32|4)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if an!=0{goto w
}
z=l4
x:bR= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(bR+n)+uint32(_consts[171]))
bT=m.T0[bS].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,w,g,z,c,b+32|8)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV= *_i32(a,uint32(l0))
bW= *_i32(a,uint32(bV+n)+uint32(_consts[171]))
bX=m.T0[bW].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aq,g,z+ar+y,c,b+32|12)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
cF=int64(*_u32(a,uint32(b)+44))
cG=int64(*_u32(a,uint32(b)+32))
cH=int64(*_u32(a,uint32(b)+36))
cI=int64(*_u32(a,uint32(b)+40))
as=base.B2i32(uint64(cH+cI)<uint64(cF+cG))
at=b+31
bZ=m.G0
f=bZ-16
m.G0=f
b0= *_i32(a,uint32(l2<<4)+uint32(_consts[173]))
b1=int32(*_u8(a,uint32(l2)+uint32(_consts[167])))
b2=int32(*_u8(a,uint32(l2)+uint32(_consts[172])))
au=b1*b2
av=l1+l2<<6+29392
b3= *_i32(a,uint32(l1)+uint32(_consts[169]))
b4=int32(*_u8(a,uint32(b3)+140))
if b4&8!=0{goto y
}
A=0
z:aw=1
o=0
t=9223372036854775807
A:B=base.I32_extend8_s(o)
if B<base.I32_extend8_s(b0){goto B
}
b9=int32(*_i8(a,uint32(at)))
cM=int64(*_i32(a,uint32(av+b9<<2)))
cN=int64(*_i32(a,uint32(l1)+uint32(_consts[174])))
m.G0=f+16
ca=int32(*_u8(a,uint32(b)+31))
be=ca
bt=t-(cM*cN+256)>>9
bf=as
goto t
u:x=int32(uint32(l3)>>1)
goto v
a:return 0
w:z=int32(uint32(l4)>>1)
goto x
y:b5= *_i32(a,uint32(l1)+uint32(_consts[175]))
A=b5<<1-16
goto z
B:b6=Fn26784(m,B,as,l2)
a=m.M
cJ=Fn29798(m,l5,l6,b6,au)
a=m.M
bg=int64(uint64(cJ+base.I64_extend_i32_s(aw<<(uint(A)%32)>>(uint(aw)%32)))>>(uint(base.I64_extend_i32_u(A))%64))
Fn29556(m,l1,l2,0,bg,au,f+12,f)
a=m.M
cK= *_i64(a,uint32(f))
b7= *_i32(a,uint32(f)+12)
b8= *_i32(a,uint32(av+B<<2))
ax=b7+b8
*_i32(a,uint32(f)+12)=ax
cL=int64(*_i32(a,uint32(l1)+uint32(_consts[174])))
bh=cK<<7+(cL*base.I64_extend_i32_s(ax)+256)>>9
if bh<t{goto C
}
bi=t
D:o=o+1
t=bi
goto A
C: *_u8(a,uint32(at))=uint8(o)
*_i64(a,uint32(l7))=bg
bi=bh
goto D
d:ce= *_i32(a,uint32(l1)+uint32(_consts[175]))
cf= *_i32(a,uint32(l1)+24)
cg= *_i32(a,uint32(l1)+40)
C=0
if C<h{goto E
}
ay=C
F:az=0
if az<c{goto G
}
aA=az
H:p=1
aB=c<<(uint(p)%32)
D=b+32
E=int32(uint32(l3)>>1)<<(uint(p)%32)
F=cf<<(uint(p)%32)
G=C
I:if base.B2i32(G==ay)==0{goto J
}
P=ce<<1-16
goto k
E:ay=h
goto F
G:aA=c
goto H
J:i=0
H=aA
K:if H==0{D=D+aB
E=E+aB
F=cg<<(uint(p)%32)+F
G=G+1
goto I
}
ch=int32(*_u16(a,uint32(i+F)))
ci=int32(*_u16(a,uint32(i+E)))
cj=ch-ci
*_u16(a,uint32(i+D))=uint16(cj)
i=i+2
H=H-1
goto K
e:aC=h
goto f
g:aE=c
goto h
j:j=0
O=J
L:if base.B2i32(j==aE)!=0{J=J+c<<1
K=K+cl
L=L+c
N=N+1
goto i
}
cm=int32(*_u8(a,uint32(j+K)))
cn=int32(*_u8(a,uint32(j+L)))
co=cm-cn
*_u16(a,uint32(O))=uint16(co)
j=j+1
O=O+2
goto L
n:aN=d
goto o
q:aO= -32768
aP=int32(*_i16(a,uint32(T)))
aQ=int32(*_i16(a,uint32(V)))
aR=(aP+aQ)*(aQ-aP)
if aR<=aO{goto M
}
W=aR
N:if 32767<=W{goto O
}
aS=W
P: *_u16(a,uint32(U))=uint16(aS)
X=2
S=S-1
T=T+X
U=U+X
V=V+X
goto p
M:W=aO
goto N
O:aS=32767
goto P
s:cp= *_i32(a,uint32(l2<<4)+uint32(_consts[176]))
cq= *_i32(a,uint32(cp+0+s<<2))
aV=d
bn=0
Z=b+32
aa=cq+24798208
Q:cO=int64(*_u8(a,uint32(aa)))
cP=int64(*_i16(a,uint32(Z)))
bo=cO*cP+bn
aW=1
aX=aV-aW
if aX!=0{aV=aX
bn=bo
Z=Z+2
aa=aa+aW
goto Q
}
aY=base.B2i32((bk-bm)<<5<bo)
cr= *_i32(a,uint32(l2<<4)+uint32(_consts[176]))
cs= *_i32(a,uint32(cr+aY<<6+s<<2))
aZ=0
if aZ<d{goto R
}
a0=aZ
S:ab=l5
ac=l6
ad=cs+24798208
ae=a0
ah=0
T:if ae!=0{goto U
}
e=int64(uint64(int64(uint64(ah+2048)>>12)+base.I64_extend_i32_s(aU<<(uint(P)%32)>>(uint(aU)%32)))>>(uint(base.I64_extend_i32_u(P))%64))
a5=b+32828
a6=b+32816
cw=m.G0
k=cw-16
m.G0=k
cx= *_i32(a,uint32(l1)+uint32(_consts[169]))
cy=int32(*_u8(a,uint32(cx)+140))
if cy&8!=0{goto V
}
a7=3
W:if e==0{goto X
}
aj=base.F64_convert_i32_s(d)
ak=base.F64_div(base.F64_convert_i64_s(e),aj)
cA= *_i32(a,uint32(l1+0)+68)
cB=int32(*_i16(a,uint32(cA)+2))
a8=cB>>(uint(a7)%32)
bu=base.F64_convert_i32_u(a8)
if 1<a8{goto Y
}
bv=float64(1)
Z:cU=Fn37884(m,base.F64_div(ak,bv))
a=m.M
Fn29535(m,l2,ak,cU,k)
a=m.M
bw=float64(0)
cV= *_f64(a,uint32(k))
bx=base.F64_mul(cV,aj)
if base.F64_lt(bx,bw)!=0{goto aa
}
by=bx
ab:l=base.I32_trunc_sat_f64_s(base.F64_add(by,float64(0.5)))
if l==0{goto ac
}
bz=float64(0)
cW= *_f64(a,uint32(k)+8)
bA=base.F64_mul(base.F64_mul(ak,cW),aj)
if base.F64_lt(bA,bz)!=0{goto ad
}
bB=bA
ae:v=base.I64_trunc_sat_f64_s(base.F64_add(bB,float64(0.5)))
ai=int64(*_i32(a,uint32(l1)+uint32(_consts[174])))
cC=base.B2i32(v<<7+(ai*base.I64_extend_i32_s(l)+256)>>9<e<<11)
if v<<7+(ai*base.I64_extend_i32_s(l)+256)>>9<e<<11{goto af
}
bp=e<<4
ag:if v<<7+(ai*base.I64_extend_i32_s(l)+256)>>9<e<<11{goto ah
}
a9=0
ai:bq=bp
ba=a9
aj:if a5!=0{goto ak
}
al:if a6==0{goto b
}
*_i64(a,uint32(b)+uint32(_consts[177]))=bq
b:m.G0=k+16
cQ= *_i64(a,uint32(b)+uint32(_consts[177]))
cD= *_i32(a,uint32(b)+uint32(_consts[178]))
cE= *_i32(a,uint32(aT+s<<2))
bb=cD+cE
*_i32(a,uint32(b)+uint32(_consts[178]))=bb
cR=int64(*_i32(a,uint32(l1)+uint32(_consts[174])))
br=cQ<<7+(cR*base.I64_extend_i32_s(bb)+256)>>9
if br<u{goto am
}
bc=r
bs=u
bd=Y
an:q=q+1
r=bc
u=bs
Y=bd
goto r
R:a0=d
goto S
U:a1= -32768
ct=int32(*_i16(a,uint32(ac)))
cu=int32(*_u8(a,uint32(ad)))
cv=int32(*_i16(a,uint32(ab)))
a2=ct*cu+cv<<6
if a2<=a1{goto ao
}
af=a2
ap:if 32767<=af{goto aq
}
ag=af
ar:a3=1
a4=2
ab=ab+a4
ac=ac+a4
ad=ad+a3
ae=ae-a3
ah=ah+base.I64_extend_i32_u(ag*ag)
goto T
ao:af=a1
goto ap
aq:ag=32767
goto ar
V:cz= *_i32(a,uint32(l1)+uint32(_consts[175]))
a7=cz-5
goto W
X:if a5!=0{goto as
}
at:if a6==0{goto b
}
*_i64(a,uint32(b)+uint32(_consts[177]))=0
goto b
as: *_i32(a,uint32(b)+uint32(_consts[178]))=0
goto at
Y:bv=base.F64_mul(bu,bu)
goto Z
aa:by=bw
goto ab
ac:bq=e<<4
ba=0
goto aj
ad:bB=bz
goto ae
af:bp=v
goto ag
ah:a9=l
goto ai
ak: *_i32(a,uint32(b)+uint32(_consts[178]))=ba
goto al
am: *_i64(a,uint32(l7))=e
bc=q
bs=br
bd=aY
goto an
}
func Fn30223(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,d,J,K,r,s,t,e,L,ax,N,O,u,v,l,ay int32
var P,az,Q,aA,R,aB,S,w,T,U,x,y,V,aC,W,X int32
var Y,z,A,B,C,n,aD,Z,aE,aa,aF,ab,aG,ac,ad,ae int32
var c,g,af,aH,ag,h,aI,ah,ai,aJ,aj,aK,aL,aM,aN,aO int32
var ak,D,i,j,aP,aQ,aR,aS,al,E,F,G,H,aT,am,aU int32
var an,aV,ao,ap,aq,f,k,ar,aW,as,o,aX,at,au,aY,aZ int32
var a0,a1,av,I,p,q,a2,a3,a4,aw int32
b= *_i32(a,uint32(l0)+28)
d= *_i32(a,uint32(l0)+60)
switch d-3{case 0:goto b
case 1:goto c
default:}
if l4<=0{goto a
}
if d<=0{goto a
}
if b==0{goto a
}
J=3
K=b&J
r=l1
s=l3
t=l4
d:e=0
e:L=2
ax= *_i32(a,uint32(l2+e<<(uint(L)%32)))
N= *_i32(a,uint32(ax+s<<(uint(L)%32)))
O= *_i32(a,uint32(r))
if uint32(b-1)<uint32(J){goto f
}
u=O
v=0
g:l=v+N
ay=int32(*_u8(a,uint32(u+e)))
*_u8(a,uint32(l))=uint8(ay)
P=d+u
az=int32(*_u8(a,uint32(P+e)))
*_u8(a,uint32(l)+1)=uint8(az)
Q=d+P
aA=int32(*_u8(a,uint32(Q+e)))
*_u8(a,uint32(l)+2)=uint8(aA)
R=d+Q
aB=int32(*_u8(a,uint32(R+e)))
*_u8(a,uint32(l)+3)=uint8(aB)
S=d+R
w=v+4
if w!=b&-4{u=S
v=w
goto g
}
if K==0{goto h
}
T=S
U=w
i:x=T+e
y=U+N
V=K
j:aC=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(y))=uint8(aC)
W=1
X=V-W
if X!=0{x=d+x
y=y+W
V=X
goto j
}
h:Y=e+1
if Y!=d{e=Y
goto e
}
z=1
if z<t{r=r+4
s=s+z
t=t-z
goto d
}
a:return
k:E=l1
F=l3
G=l4
l:H=F<<2
aT= *_i32(a,uint32(l2)+8)
am= *_i32(a,uint32(H+aT))
aU= *_i32(a,uint32(l2)+4)
an= *_i32(a,uint32(aU+H))
aV= *_i32(a,uint32(l2))
ao= *_i32(a,uint32(aV+H))
ap= *_i32(a,uint32(E))
aq=0
if b!=1{goto m
}
p=ap
q=aq
n:a2=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(q+ao))=uint8(a2)
a3=int32(*_u8(a,uint32(p)+1))
*_u8(a,uint32(q+an))=uint8(a3)
a4=int32(*_u8(a,uint32(p)+2))
*_u8(a,uint32(q+am))=uint8(a4)
o:aw=1
if 2<=G{E=E+4
F=F+aw
G=G-aw
goto l
}
goto a
p:A=l1
B=l3
C=l4
q:n=B<<2
aD= *_i32(a,uint32(l2)+12)
Z= *_i32(a,uint32(n+aD))
aE= *_i32(a,uint32(l2)+8)
aa= *_i32(a,uint32(aE+n))
aF= *_i32(a,uint32(l2)+4)
ab= *_i32(a,uint32(aF+n))
aG= *_i32(a,uint32(l2))
ac= *_i32(a,uint32(aG+n))
ad= *_i32(a,uint32(A))
ae=0
if b!=1{goto r
}
i=ad
j=ae
s:aP=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(j+ac))=uint8(aP)
aQ=int32(*_u8(a,uint32(i)+1))
*_u8(a,uint32(j+ab))=uint8(aQ)
aR=int32(*_u8(a,uint32(i)+2))
*_u8(a,uint32(j+aa))=uint8(aR)
aS=int32(*_u8(a,uint32(i)+3))
*_u8(a,uint32(Z+j))=uint8(aS)
t:al=1
if 2<=C{A=A+4
B=B+al
C=C-al
goto q
}
goto a
b:if l4<=0{goto a
}
if b==0{goto a
}
goto k
c:if l4<=0{goto a
}
if b==0{goto a
}
goto p
f:T=O
U=0
goto i
r:c=ad
g=ae
u:af=g+ac
aH=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(af))=uint8(aH)
ag=g+ab
h=1
aI=int32(*_u8(a,uint32(c+h)))
*_u8(a,uint32(ag))=uint8(aI)
ah=g+aa
ai=2
aJ=int32(*_u8(a,uint32(c+ai)))
*_u8(a,uint32(ah))=uint8(aJ)
aj=Z+g
aK=int32(*_u8(a,uint32(c+3)))
*_u8(a,uint32(aj))=uint8(aK)
aL=int32(*_u8(a,uint32(c+4)))
*_u8(a,uint32(af+h))=uint8(aL)
aM=int32(*_u8(a,uint32(c+5)))
*_u8(a,uint32(ag+h))=uint8(aM)
aN=int32(*_u8(a,uint32(c+6)))
*_u8(a,uint32(ah+h))=uint8(aN)
aO=int32(*_u8(a,uint32(c+7)))
*_u8(a,uint32(aj+h))=uint8(aO)
ak=c+8
D=g+ai
if b&-2!=D{c=ak
g=D
goto u
}
if b&1==0{goto t
}
i=ak
j=D
goto s
m:f=ap
k=aq
v:ar=k+ao
aW=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(ar))=uint8(aW)
as=k+an
o=1
aX=int32(*_u8(a,uint32(f+o)))
*_u8(a,uint32(as))=uint8(aX)
at=k+am
au=2
aY=int32(*_u8(a,uint32(f+au)))
*_u8(a,uint32(at))=uint8(aY)
aZ=int32(*_u8(a,uint32(f+3)))
*_u8(a,uint32(ar+o))=uint8(aZ)
a0=int32(*_u8(a,uint32(f+4)))
*_u8(a,uint32(as+o))=uint8(a0)
a1=int32(*_u8(a,uint32(f+5)))
*_u8(a,uint32(at+o))=uint8(a1)
av=f+6
I=k+au
if b&-2!=I{f=av
k=I
goto v
}
if b&1==0{goto o
}
p=av
q=I
goto n
}
func Fn30409(m*base.Module,l0 int32)int32{a:=m.M
var aq,ar,as,b,A,Q,d,q,at,au,av,aw,ax,R,B,ay int32
var S,az,aA,aB,aC,aD,T,C,U,V,W,aE,X,Y,r,Z int32
var aa,ab,s,aF,aG,e,aH,ac,ad,aI,ae,aJ,aK,af,f,D int32
var E,g,F,t,h,u,G,aL,aM,aN,aO,aP,k,v,H,I int32
var ag,J,aQ,w,K,L,N,x,y,l,n,o,ah,ai,O,aR int32
var aj,aS,aT,i,ak,p,al,c,am,aU,aV,aW,aX,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,j,an,P,a6,a7,ao,a8,a9,ba,ap,bb int32
var bc,bd,be,bf,bg,bh,z,bi int32
aq=m.G0
ar=m.G4
if aq-ar<65536{goto g
}
as=m.G0
m.G0=as-32
b= *_i32(a,uint32(l0)+24)
A= *_i32(a,uint32(b)+4)
Q= *_i32(a,uint32(b))
d= *_i32(a,uint32(l0)+440)
q= *_i32(a,uint32(d)+164)
if q==0{goto h
}
ae= *_i32(a,uint32(d)+168)
aJ= *_i32(a,uint32(q)+16)
aK= *_i32(a,uint32(q)+12)
af=ae+aJ
f=q
D=ae
E=A
g=aK
F=Q
i:if uint32(D)<uint32(g){goto j
}
ah=E
ai=F
k:O= *_i32(a,uint32(l0)+420)
aR= *_i32(a,uint32(l0)+304)
if aR!=0{goto l
}
m: *_i32(a,uint32(l0)+304)=f
*_i32(a,uint32(O)+112)=f
n:aS= *_i32(a,uint32(f)+8)
aT= *_i32(a,uint32(f)+16)
i=aS-g
ak=ah
p=g
al=ai
c=aT
o: *_i32(a,uint32(d)+164)=0
am= *_i32(a,uint32(l0)+416)
switch am-224{case 0:goto p
default:case 14:goto q
}
ap= *_i32(a,uint32(l0))
*_i32(a,uint32(ap)+24)=am
*_i32(a,uint32(ap)+20)=91
bb= *_i32(a,uint32(l0))
*_i32(a,uint32(bb)+28)=i+p
bc= *_i32(a,uint32(l0))
bd= *_i32(a,uint32(bc)+4)
m.T0[bd].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
c: *_i32(a,uint32(b)+4)=ak
*_i32(a,uint32(b))=al
if 0<i{goto r
}
f:z=1
d:bi=m.G0
m.G0=bi+32
return z
g:base.Wasm_trap_unreachable()
for{}
h:if A==0{goto s
}
R=A
B=Q
t:ay=int32(*_u8(a,uint32(B)))
S=R-1
if S!=0{goto u
}
az= *_i32(a,uint32(b)+12)
aA=m.T0[az].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{goto v
}
aC= *_i32(a,uint32(b)+4)
aD= *_i32(a,uint32(b))
T=aC
C=aD
w:U=1
V=C+U
W=T-U
aE=int32(*_u8(a,uint32(C)))
X=aE|ay<<8
Y=2
r=X-Y
if uint32(X)<uint32(Y){i=r
ak=W
p=0
al=V
c=0
goto o
}
Z= *_i32(a,uint32(l0)+416)
if Z==254{goto x
}
aa=d+Z<<2-796
y:ab= *_i32(a,uint32(aa))
if uint32(r)<uint32(ab){goto z
}
s=ab
A:aF= *_i32(a,uint32(l0)+4)
aG= *_i32(a,uint32(aF)+4)
e=m.T0[aG].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,s+20)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
ac=0
*_i32(a,uint32(e))=ac
*_i32(a,uint32(e)+12)=s
*_i32(a,uint32(e)+8)=r
*_i32(a,uint32(d)+168)=ac
*_i32(a,uint32(d)+164)=e
ad=e+20
*_i32(a,uint32(e)+16)=ad
aI= *_i32(a,uint32(l0)+416)
*_u8(a,uint32(e)+4)=uint8(aI)
af=ad
f=e
D=0
E=W
g=s
F=V
goto i
s:at= *_i32(a,uint32(b)+12)
au=m.T0[at].(func(*base.Module,int32)int32)(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto B
}
aw= *_i32(a,uint32(b))
ax= *_i32(a,uint32(b)+4)
R=ax
B=aw
goto t
a:return 0
B:z=0
goto d
u:T=S
C=B+1
goto w
v:z=0
goto d
x:aa=d+96
goto y
z:s=r
goto A
j:t=af
h=D
u=E
G=F
C: *_i32(a,uint32(b)+4)=u
*_i32(a,uint32(b))=G
*_i32(a,uint32(d)+168)=h
if u==0{goto D
}
k=u
v=G
E:if uint32(g)<=uint32(h){y=t
l=h
n=k
o=v
goto e
}
if k==0{y=t
l=h
n=k
o=v
goto e
}
H=k
I=t
ag=h
J=v
F:aQ=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(I))=uint8(aQ)
w=1
K=H-w
L=I+w
N=J+w
x=ag+w
if uint32(g)<=uint32(x){y=L
l=x
n=K
o=N
goto e
}
if H!=1{H=K
I=L
ag=x
J=N
goto F
}
y=L
l=x
n=K
o=N
e:if uint32(l)<uint32(g){t=y
h=l
u=n
G=o
goto C
}
ah=n
ai=o
goto k
D:aL= *_i32(a,uint32(b)+12)
aM=m.T0[aL].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{aO= *_i32(a,uint32(b))
aP= *_i32(a,uint32(b)+4)
k=aP
v=aO
goto E
}
z=0
goto d
G: *_i32(a,uint32(O)+112)=f
*_i32(a,uint32(aj))=f
goto n
l:aj= *_i32(a,uint32(O)+112)
if aj!=0{goto G
}
goto m
q:if uint32(p)<12{goto b
}
aV=int32(*_u8(a,uint32(c)))
if aV!=65{goto b
}
aW=int32(*_u8(a,uint32(c)+1))
if aW!=100{goto b
}
aX=int32(*_u8(a,uint32(c)+2))
if aX!=111{goto b
}
aY=int32(*_u8(a,uint32(c)+3))
if aY!=98{goto b
}
aZ=int32(*_u8(a,uint32(c)+4))
if aZ!=101{goto b
}
a0=int32(*_u8(a,uint32(c)+6))
a1=int32(*_u8(a,uint32(c)+5))
a2=int32(*_u8(a,uint32(c)+8))
a3=int32(*_u8(a,uint32(c)+7))
a4=int32(*_u8(a,uint32(c)+10))
a5=int32(*_u8(a,uint32(c)+9))
j= *_i32(a,uint32(l0))
an=int32(*_u8(a,uint32(c)+11))
*_i32(a,uint32(j)+36)=an
*_i32(a,uint32(j)+20)=76
P=8
*_i32(a,uint32(j)+32)=a4|a5<<(uint(P)%32)
*_i32(a,uint32(j)+28)=a2|a3<<(uint(P)%32)
*_i32(a,uint32(j)+24)=a0|a1<<(uint(P)%32)
a6= *_i32(a,uint32(j)+4)
m.T0[a6].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_u8(a,uint32(l0)+296)=uint8(an)
*_i32(a,uint32(l0)+292)=1
goto c
p:Fn30408(m,l0,c,p,i)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto c
b:ao= *_i32(a,uint32(l0))
*_i32(a,uint32(ao)+24)=i+p
*_i32(a,uint32(ao)+20)=78
a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8)+4)
m.T0[a9].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto c
r:bf= *_i32(a,uint32(l0)+24)
bg= *_i32(a,uint32(bf)+16)
m.T0[bg].(func(*base.Module,int32,int32))(m,l0,i)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto f
goto f
}
func Fn30426(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,d,J,K,r,s,t,e,L,ax,N,O,u,v,l,ay int32
var P,az,Q,aA,R,aB,S,w,T,U,x,y,V,aC,W,X int32
var Y,z,A,B,C,n,aD,Z,aE,aa,aF,ab,aG,ac,ad,ae int32
var c,g,af,aH,h,ag,aI,ah,ai,aJ,aj,aK,aL,aM,aN,aO int32
var ak,D,i,j,aP,aQ,aR,aS,al,E,F,G,H,aT,am,aU int32
var an,aV,ao,ap,aq,f,k,ar,aW,o,as,aX,at,au,aY,aZ int32
var a0,a1,av,I,p,q,a2,a3,a4,aw int32
b= *_i32(a,uint32(l0)+112)
d= *_i32(a,uint32(l0)+36)
switch d-3{case 0:goto b
case 1:goto c
default:}
if l4<=0{goto a
}
if d<=0{goto a
}
if b==0{goto a
}
J=3
K=b&J
r=l2
s=l3
t=l4
d:e=0
e:L=2
ax= *_i32(a,uint32(l1+e<<(uint(L)%32)))
N= *_i32(a,uint32(ax+r<<(uint(L)%32)))
O= *_i32(a,uint32(s))
if uint32(b-1)<uint32(J){goto f
}
u=O
v=0
g:l=v+N
ay=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(u+e))=uint8(ay)
P=d+u
az=int32(*_u8(a,uint32(l)+1))
*_u8(a,uint32(P+e))=uint8(az)
Q=d+P
aA=int32(*_u8(a,uint32(l)+2))
*_u8(a,uint32(Q+e))=uint8(aA)
R=d+Q
aB=int32(*_u8(a,uint32(l)+3))
*_u8(a,uint32(R+e))=uint8(aB)
S=d+R
w=v+4
if w!=b&-4{u=S
v=w
goto g
}
if K==0{goto h
}
T=S
U=w
i:x=T+e
y=U+N
V=K
j:aC=int32(*_u8(a,uint32(y)))
*_u8(a,uint32(x))=uint8(aC)
W=1
X=V-W
if X!=0{x=d+x
y=y+W
V=X
goto j
}
h:Y=e+1
if Y!=d{e=Y
goto e
}
z=1
if z<t{r=r+z
s=s+4
t=t-z
goto d
}
a:return
k:E=l2
F=l3
G=l4
l:H=E<<2
aT= *_i32(a,uint32(l1)+8)
am= *_i32(a,uint32(H+aT))
aU= *_i32(a,uint32(l1)+4)
an= *_i32(a,uint32(aU+H))
aV= *_i32(a,uint32(l1))
ao= *_i32(a,uint32(aV+H))
ap= *_i32(a,uint32(F))
aq=0
if b!=1{goto m
}
p=ap
q=aq
n:a2=int32(*_u8(a,uint32(q+ao)))
*_u8(a,uint32(p))=uint8(a2)
a3=int32(*_u8(a,uint32(q+an)))
*_u8(a,uint32(p)+1)=uint8(a3)
a4=int32(*_u8(a,uint32(q+am)))
*_u8(a,uint32(p)+2)=uint8(a4)
o:aw=1
if 2<=G{E=E+aw
F=F+4
G=G-aw
goto l
}
goto a
p:A=l2
B=l3
C=l4
q:n=A<<2
aD= *_i32(a,uint32(l1)+12)
Z= *_i32(a,uint32(n+aD))
aE= *_i32(a,uint32(l1)+8)
aa= *_i32(a,uint32(aE+n))
aF= *_i32(a,uint32(l1)+4)
ab= *_i32(a,uint32(aF+n))
aG= *_i32(a,uint32(l1))
ac= *_i32(a,uint32(aG+n))
ad= *_i32(a,uint32(B))
ae=0
if b!=1{goto r
}
i=ad
j=ae
s:aP=int32(*_u8(a,uint32(j+ac)))
*_u8(a,uint32(i))=uint8(aP)
aQ=int32(*_u8(a,uint32(j+ab)))
*_u8(a,uint32(i)+1)=uint8(aQ)
aR=int32(*_u8(a,uint32(j+aa)))
*_u8(a,uint32(i)+2)=uint8(aR)
aS=int32(*_u8(a,uint32(Z+j)))
*_u8(a,uint32(i)+3)=uint8(aS)
t:al=1
if 2<=C{A=A+al
B=B+4
C=C-al
goto q
}
goto a
b:if l4<=0{goto a
}
if b==0{goto a
}
goto k
c:if l4<=0{goto a
}
if b==0{goto a
}
goto p
f:T=O
U=0
goto i
r:c=ad
g=ae
u:af=g+ac
aH=int32(*_u8(a,uint32(af)))
*_u8(a,uint32(c))=uint8(aH)
h=1
ag=g+ab
aI=int32(*_u8(a,uint32(ag)))
*_u8(a,uint32(c+h))=uint8(aI)
ah=2
ai=g+aa
aJ=int32(*_u8(a,uint32(ai)))
*_u8(a,uint32(c+ah))=uint8(aJ)
aj=Z+g
aK=int32(*_u8(a,uint32(aj)))
*_u8(a,uint32(c+3))=uint8(aK)
aL=int32(*_u8(a,uint32(af+h)))
*_u8(a,uint32(c+4))=uint8(aL)
aM=int32(*_u8(a,uint32(ag+h)))
*_u8(a,uint32(c+5))=uint8(aM)
aN=int32(*_u8(a,uint32(ai+h)))
*_u8(a,uint32(c+6))=uint8(aN)
aO=int32(*_u8(a,uint32(aj+h)))
*_u8(a,uint32(c+7))=uint8(aO)
ak=c+8
D=g+ah
if b&-2!=D{c=ak
g=D
goto u
}
if b&1==0{goto t
}
i=ak
j=D
goto s
m:f=ap
k=aq
v:ar=k+ao
aW=int32(*_u8(a,uint32(ar)))
*_u8(a,uint32(f))=uint8(aW)
o=1
as=k+an
aX=int32(*_u8(a,uint32(as)))
*_u8(a,uint32(f+o))=uint8(aX)
at=2
au=k+am
aY=int32(*_u8(a,uint32(au)))
*_u8(a,uint32(f+at))=uint8(aY)
aZ=int32(*_u8(a,uint32(ar+o)))
*_u8(a,uint32(f+3))=uint8(aZ)
a0=int32(*_u8(a,uint32(as+o)))
*_u8(a,uint32(f+4))=uint8(a0)
a1=int32(*_u8(a,uint32(au+o)))
*_u8(a,uint32(f+5))=uint8(a1)
av=f+6
I=k+at
if b&-2!=I{f=av
k=I
goto v
}
if b&1==0{goto o
}
p=av
q=I
goto n
}
func Fn31301(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,aB,b,aC,aD,aE,aF,R,y,aG,S,aH,T,z,aI,aJ int32
var A,p,e,B,f,g,U,aK,V,C,d,W,r,D,aL,aM int32
var aN,X,E,aO,h,i,j,k,Y,aP,F,Z,aa,ab,ac,aQ int32
var ad,ae,G,af,aR,aS,ag,aT,H,aU,aV,I,aW,aX,aY,aZ int32
var ah,ai,n,a0,s,J,aj,l,ak,a1,t,K,al,am,an,a2 int32
var u,L,ao,v,ap,a3,w,N,aq,O,ar,as,at,au,av,P int32
var Q,aw,a4,ax,ay,x,o,a5,az,a6,a7,aA,c int32
_=aM
q=0
aB=m.G0
b=aB-48
m.G0=b
aC= *_i32(a,uint32(l1)+28)
aD= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=aD
aE=Fn30806(m,l1,b+8)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
*_i32(a,uint32(b)+12)=aE
R= *_i32(a,uint32(b)+8)
if R!=0{c=R
goto a
}
y=Fn30831(m,l1,25741792,b+12)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
*_i32(a,uint32(b)+8)=y
if y!=0{c=y
goto a
}
S=1330926671
aH= *_i32(a,uint32(b)+12)
if aH!=S{goto i
}
ad=int32(*_u16(a,uint32(b)+16))
if ad!=0{ae=S
G=ad
goto g
}
c=2
a:m.G0=b+48
return c
b:return 0
g: *_i32(a,uint32(l0)+148)=ae
*_u16(a,uint32(l0)+152)=uint16(G)
af=0
aR=Fn30786(m,aC,16,af,G&65535,af,b+8)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_i32(a,uint32(l0)+156)=aR
ag= *_i32(a,uint32(b)+8)
if ag!=0{c=ag
goto a
}
aT= *_i32(a,uint32(b)+24)
H=Fn30803(m,l1,aT+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(b)+8)=H
if H!=0{c=H
goto a
}
aV=int32(*_u16(a,uint32(b)+16))
I=Fn30819(m,l1,aV<<4)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
*_i32(a,uint32(b)+8)=I
if I!=0{c=I
goto a
}
aX=int32(*_u16(a,uint32(b)+16))
if aX==0{goto j
}
ah=0
ai=ah
n=ah
k:a0= *_i32(a,uint32(l1)+36)
s= *_i32(a,uint32(l1)+32)
if uint32(s+3)<uint32(a0){goto l
}
l=0
ak=s
m: *_i32(a,uint32(l1)+32)=ak
a1= *_i32(a,uint32(l1)+36)
t= *_i32(a,uint32(l1)+32)
if uint32(t+3)<uint32(a1){goto n
}
am=0
an=t
o: *_i32(a,uint32(l1)+32)=an
a2= *_i32(a,uint32(l1)+36)
u= *_i32(a,uint32(l1)+32)
if uint32(u+3)<uint32(a2){goto p
}
v=0
ap=u
q: *_i32(a,uint32(l1)+32)=ap
a3= *_i32(a,uint32(l1)+36)
w= *_i32(a,uint32(l1)+32)
if uint32(w+3)<uint32(a3){goto r
}
O=0
ar=w
s: *_i32(a,uint32(l1)+32)=ar
as= *_i32(a,uint32(l1)+4)
if uint32(as)<uint32(v){o=n
goto d
}
at=as-v
if uint32(at)<uint32(O){goto t
}
au=O
u:av= *_i32(a,uint32(l0)+156)
P=n&65535
if P==0{goto v
}
Q=av
aw=P
w:a4= *_i32(a,uint32(Q))
if a4==l{o=n
goto d
}
ax=aw-1
if ax!=0{Q=Q+16
aw=ax
goto w
}
ay=P
x:x=av+ay<<4
*_i32(a,uint32(x)+12)=au
*_i32(a,uint32(x)+8)=v
*_i32(a,uint32(x)+4)=am
*_i32(a,uint32(x))=l
o=n+1
d:a5=int32(*_u16(a,uint32(b)+16))
az=ai+1
if uint32(az&65535)<uint32(a5){ai=az
n=o
goto k
}
*_u16(a,uint32(l0)+152)=uint16(o)
Fn30821(m,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
a7= *_i32(a,uint32(b)+8)
if o&65535!=0{goto y
}
aA=2
z:c=aA
goto a
i:T= *_i32(a,uint32(b)+24)
z=Fn30803(m,l1,T+12)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
*_i32(a,uint32(b)+44)=z
if z!=0{c=z
goto a
}
aJ=int32(*_u16(a,uint32(b)+16))
if aJ==0{c=2
goto a
}
A=T+28
p=q
e=q
B=q
f=q
g=q
A:U=Fn30831(m,l1,25741824,b+28)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(b)+44)=U
if U!=0{goto B
}
V= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(b)+36)
if uint32(V)<uint32(C){h=p
i=e
j=f
k=g
goto c
}
d= *_i32(a,uint32(b)+28)
W= *_i32(a,uint32(b)+40)
if uint32(W)<=uint32(V-C){goto e
}
if d<=1752003703{goto C
}
if d==1986884728{goto e
}
if d!=1752003704{h=p
i=e
j=f
k=g
goto c
}
e:r=p+1
if d<=1651008867{goto D
}
if base.B2i32(d!=1751474532)&base.B2i32(d!=1651008868)!=0{h=r
i=e
j=f
k=g
goto c
}
if uint32(W)<54{goto E
}
D=Fn30803(m,l1,C+12)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
*_i32(a,uint32(b)+44)=D
if D!=0{c=D
goto a
}
aM=Fn30806(m,l1,b+44)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
X= *_i32(a,uint32(b)+44)
if X!=0{c=X
goto a
}
E=Fn30803(m,l1,A)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(b)+44)=E
if E==0{h=r
i=1
j=f
k=g
goto c
}
c=E
goto a
F:if F&65535==0{c=2
goto a
}
if Z==0{goto G
}
H: *_i32(a,uint32(b)+8)=0
aQ= *_i32(a,uint32(b)+12)
ae=aQ
G=F
goto g
h:goto F
B: *_u16(a,uint32(b)+16)=uint16(B)
F=p
Z=e
aa=f
ab=g
goto h
c:Y=B+1
aP=int32(*_u16(a,uint32(b)+16))
if uint32(Y)<uint32(aP){A=A+16
p=h
e=i
B=Y
f=j
g=k
goto A
}
F=h
Z=i
aa=j
ab=k
goto h
C:if d==1213027416{goto e
}
if d==1447908440{goto e
}
h=p
i=e
j=f
k=g
goto c
I:h=r
i=e
j=f
k=1
goto c
D:if d==1296389185{goto I
}
if d!=1397313095{h=r
i=e
j=f
k=g
goto c
}
h=r
i=e
j=1
k=g
goto c
E:c=142
goto a
G:ac=142
if aa==0{c=ac
goto a
}
if ab==0{c=ac
goto a
}
goto H
j:aY=0
*_u16(a,uint32(l0)+152)=uint16(aY)
Fn30821(m,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
c=2
goto a
l:J= *_i32(a,uint32(s))
aj=8
l=int32(uint32((J^base.I32_rotr(J,int32(16)))&-16711936)>>(uint(aj)%32))^base.I32_rotr(J,aj)
ak=s+4
goto m
n:K= *_i32(a,uint32(t))
al=8
am=int32(uint32((K^base.I32_rotr(K,int32(16)))&-16711936)>>(uint(al)%32))^base.I32_rotr(K,al)
an=t+4
goto o
p:L= *_i32(a,uint32(u))
ao=8
v=int32(uint32((L^base.I32_rotr(L,int32(16)))&-16711936)>>(uint(ao)%32))^base.I32_rotr(L,ao)
ap=u+4
goto q
r:N= *_i32(a,uint32(w))
aq=8
O=int32(uint32((N^base.I32_rotr(N,int32(16)))&-16711936)>>(uint(aq)%32))^base.I32_rotr(N,aq)
ar=w+4
goto s
t:if l<=1752003703{goto J
}
if l==1752003704{goto f
}
if l!=1986884728{o=n
goto d
}
f:au=at& -4
goto u
J:if l==1213027416{goto f
}
if l==1447908440{goto f
}
o=n
goto d
v:ay=0
goto x
y:aA=a7
goto z
}
func Fn31397(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,aw,f,b,H,ax,ay,az,I,aA,aB,aC,J,aD,aE,aF int32
var l,K,u,n,L,N,O,o,p,P,aG,Q,R,S,T,U int32
var V,c,d,W,aH,X,aI,aJ,aK,aL,aM,Y,Z,aN,v,q int32
var aa,ab,aO,w,x,e,ac,r,s,aP,y,z,ad,aQ,h,ae int32
var af,ag,aR,A,ah,B,ai,aS,aj,ak,j,al,am,C,an,t int32
var g,D,aT,i,ao,ap,aq,aU,ar,E,F,as,aV,at,au,G int32
var av,aW int32
var aX,aY,aZ,a0 int64
k=0
aw=m.G0
f=aw-16
m.G0=f
b= *_i32(a,uint32(l1))
H=b<<1
ax=Fn30786(m,l3,4,k,H,k,f+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
*_i32(a,uint32(l0)+12)=ax
az= *_i32(a,uint32(f)+12)
if az!=0{goto a
}
I=0
aA=Fn30786(m,l3,28,I,b,I,f+12)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
*_i32(a,uint32(l0)+8)=aA
aC= *_i32(a,uint32(f)+12)
if aC!=0{goto a
}
J=0
aD=Fn30786(m,l3,16,J,H|1,J,f+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
*_i32(a,uint32(l0)+24)=aD
aF= *_i32(a,uint32(f)+12)
if aF!=0{goto a
}
*_i32(a,uint32(l0))=b
l=0
*_i32(a,uint32(l0)+28)=l
*_i32(a,uint32(l0)+20)=l
*_i32(a,uint32(l0)+4)=l
K= *_i32(a,uint32(l0)+12)
u=K+b<<2
if K!=0{goto k
}
n=l
l: *_i32(a,uint32(l0)+16)=n
if b==0{goto e
}
L= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(l1)+8)
O=b&3
if O==0{goto m
}
o=N
p=L
P=O
n:aX= *_i64(a,uint32(o))
*_i64(a,uint32(p))=aX
aG= *_i32(a,uint32(o+8))
*_i32(a,uint32(p+16))=aG
Q=o+12
R=p+28
S=P-1
if S!=0{o=Q
p=R
P=S
goto n
}
T=Q
U=R
V=b& -4
o:if uint32(b)<4{goto e
}
c=T
d=U
W=V
p:aY= *_i64(a,uint32(c+24))
*_i64(a,uint32(d+56))=aY
aZ= *_i64(a,uint32(c+12))
*_i64(a,uint32(d+28))=aZ
a0= *_i64(a,uint32(c))
*_i64(a,uint32(d))=a0
aH= *_i32(a,uint32(c+8))
*_i32(a,uint32(d+16))=aH
X=44
aI= *_i32(a,uint32(c+20))
*_i32(a,uint32(d+X))=aI
aJ= *_i32(a,uint32(c+32))
*_i32(a,uint32(d+72))=aJ
aK= *_i32(a,uint32(c+36))
*_i32(a,uint32(d+84))=aK
aL= *_i32(a,uint32(c+40))
*_i32(a,uint32(d+88))=aL
aM= *_i32(a,uint32(c+X))
*_i32(a,uint32(d+100))=aM
Y=W-4
if Y!=0{c=c+48
d=d+112
W=Y
goto p
}
e:if l2==0{t=k
goto f
}
*_i32(a,uint32(l0)+32)=l2
Z= *_i32(a,uint32(l2))
if Z==0{t=k
goto f
}
aN= *_i32(a,uint32(l2)+8)
v=k
q=aN
aa=Z
q:ab= *_i32(a,uint32(q))
if ab!=0{goto r
}
C=v
s:an=aa-1
if an!=0{v=C
q=q+16
aa=an
goto q
}
t=C
f:if b==t{goto a
}
if b==0{goto a
}
g=t
D=0
t:aT= *_i32(a,uint32(l0)+8)
i=aT+D*28
ao= *_i32(a,uint32(i)+16)
if ao&4!=0{G=g
goto g
}
ap=0
*_i32(a,uint32(i)+20)=ap
*_i32(a,uint32(i)+16)=ao|4
if g==ap{goto d
}
aq= *_i32(a,uint32(i))
aU= *_i32(a,uint32(i)+4)
ar=g
E=n
u:F= *_i32(a,uint32(E))
as= *_i32(a,uint32(F))
if aq+aU<as{goto h
}
aV= *_i32(a,uint32(F)+4)
if aV+as<aq{goto h
}
*_i32(a,uint32(i)+20)=F
d:if uint32(b)<=uint32(g){G=g
goto g
}
au=g+1
*_i32(a,uint32(l0)+4)=au
*_i32(a,uint32(u+g<<2))=i
G=au
g:av=D+1
if av!=b{g=G
D=av
goto t
}
a:aW= *_i32(a,uint32(f)+12)
m.G0=f+16
return aW
c:return 0
k:n=u
goto l
m:T=N
U=L
V=b
goto o
r:aO= *_i32(a,uint32(q)+8)
w=0
x=w
e=v
ac=w
r=w
s=aO
v:if x==0{goto w
}
y=x
z=ac
ad=s
x:if y&z==0{j=e
goto b
}
if uint32(b)<=uint32(r){j=e
goto b
}
aQ= *_i32(a,uint32(l0)+8)
h=aQ+r*28
ae= *_i32(a,uint32(h)+16)
if ae&4!=0{j=e
goto b
}
af=0
*_i32(a,uint32(h)+20)=af
*_i32(a,uint32(h)+16)=ae|4
if e==af{goto i
}
ag= *_i32(a,uint32(h))
aR= *_i32(a,uint32(h)+4)
A=n
ah=e
y:B= *_i32(a,uint32(A))
ai= *_i32(a,uint32(B))
if ag+aR<ai{goto j
}
aS= *_i32(a,uint32(B)+4)
if aS+ai<ag{goto j
}
*_i32(a,uint32(h)+20)=B
i:if uint32(b)<=uint32(e){j=e
goto b
}
ak=e+1
*_i32(a,uint32(l0)+4)=ak
*_i32(a,uint32(u+e<<2))=h
j=ak
b:al=1
am=r+al
if am!=ab{x=int32(uint32(y)>>(uint(al)%32))
e=j
ac=z
r=am
s=ad
goto v
}
C=j
goto s
w:aP=int32(*_u8(a,uint32(s)))
y=128
z=aP
ad=s+1
goto x
j:aj=ah-1
if aj!=0{A=A+4
ah=aj
goto y
}
goto i
h:at=ar-1
if at!=0{ar=at
E=E+4
goto u
}
goto d
goto d
}
func Fn32415(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var p,J,K,L,N,O,P,Q,R,S,T,U,V,W,u,X int64
var Y,q,e,Z,aa,ab int64
var v,au,r float64
var w,av,aw,f,ac,b,ax,ad,s,ae,ay,c,x,y,az,g int32
var af,t,ag,aA,d,z,A,aB,h,ah,i,B,ai,aj,aC,aD int32
var j,C,D,E,aE,k,l,ak,al,aF,aG,n,F,G,H,aH int32
var o,aI,am,an,ao,ap,aq,ar,I,aJ,aK,as,at,aL,aM,aN int32
p=0
v=float64(0)
switch l1-1{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto k
case 6:goto l
default:}
au=Fn32416(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto m
}
r=base.F64_abs(au)
e:return r
l:aM= *_i32(a,uint32(l0)+44)
return base.F64_convert_i32_s(aM)
k:aL= *_i32(a,uint32(l0)+44)
return base.F64_convert_i32_s(aL)
j:I=0
aJ= *_i32(a,uint32(l0)+8)
aK= *_i32(a,uint32(l0)+44)
as=I-(aJ+aK)
if I<as{goto n
}
at=I
o:return base.F64_convert_i32_u(at)
i:aI= *_i32(a,uint32(l0)+44)
am= *_i32(a,uint32(l0)+40)
an= *_i32(a,uint32(l0)+8)
if am<an{goto p
}
ao=an
q:ap=0-(aI+ao)
aq=0
if aq<ap{goto r
}
ar=aq
s:return base.F64_convert_i32_u(ar)
h:l= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l0)+44)
al=ak^ -1
if al<l{r=v
goto e
}
X= *_i64(a,uint32(l0)+48)
aF= *_i32(a,uint32(l0)+12)
aG=int32(*_u8(a,uint32(l0)+56))
n=al
Y=p
F=(ak+l^ -1)<<2
t:G=n+(0-l)
if aG&1!=0{goto u
}
if 15<uint32(G){o=0
goto a
}
o=base.I32_wrap_i64(int64(uint64(X)>>(uint(base.I64_extend_i32_u(F))%64)))&15
a:q=base.I64_extend8_s(base.I64_extend_i32_u(o))+Y*10
if l<n{goto v
}
w:if q==0{r=v
goto e
}
e=q
x:Z=10
aa=base.I64_div_u_s(e,Z)
if e!=aa*Z{ab=e
goto y
}
if 9<uint64(e){e=aa
goto x
}
ab=0
y:return base.F64_convert_i64_u(ab)
g:ah= *_i32(a,uint32(l0)+40)
i= *_i32(a,uint32(l0)+8)
if ah<i{goto z
}
B=i
A:ai= *_i32(a,uint32(l0)+44)
aj=ai^ -1
if aj<B{r=v
goto e
}
V= *_i64(a,uint32(l0)+48)
aC= *_i32(a,uint32(l0)+12)
aD=int32(*_u8(a,uint32(l0)+56))
j=aj
W=p
C=(i+ai^ -1)<<2
B:D=j+(0-i)
if aD&1!=0{goto C
}
if 15<uint32(D){k=0
goto b
}
k=base.I32_wrap_i64(int64(uint64(V)>>(uint(base.I64_extend_i32_u(C))%64)))&15
b:u=base.I64_extend8_s(base.I64_extend_i32_u(k))+W*10
if B<j{goto D
}
E:return base.F64_convert_i64_u(u)
f:w= *_i32(a,uint32(l0)+12)
av= *_i32(a,uint32(l0)+8)
aw= *_i32(a,uint32(l0)+44)
f=av+aw
ac=1
b=w+f-ac
ax=int32(*_u8(a,uint32(l0)+16))
if ax&ac!=0{goto F
}
if b<0{goto G
}
af=17
if uint32(af)<=uint32(b){goto H
}
t=b
I:ag=2
P= *_i64(a,uint32(l0)+48)
aA=int32(*_u8(a,uint32(l0)+56))
d=t-f
z=t<<(uint(ag)%32)-f<<(uint(ag)%32)
Q=p
R=base.I64_extend_i32_u(t)+1
J:if aA&1!=0{goto K
}
if 15<uint32(d){h=0
goto c
}
h=base.I32_wrap_i64(int64(uint64(P)>>(uint(base.I64_extend_i32_u(z))%64)))&15
c:S=base.I64_extend8_s(base.I64_extend_i32_u(h))+Q*10
T=R-1
if 0<T{d=d-1
z=z-4
Q=S
R=T
goto J
}
U=S
L:return base.F64_convert_i64_s(U)
F:if b<0{goto M
}
ad=17
if uint32(ad)<=uint32(b){goto N
}
s=b
O:ae=2
J= *_i64(a,uint32(l0)+48)
ay=int32(*_u8(a,uint32(l0)+56))
c=s-f
x=s<<(uint(ae)%32)-f<<(uint(ae)%32)
K=p
L=base.I64_extend_i32_u(s)+1
P:if ay&1!=0{goto Q
}
if 15<uint32(c){g=0
goto d
}
g=base.I32_wrap_i64(int64(uint64(J)>>(uint(base.I64_extend_i32_u(x))%64)))&15
d:N=base.I64_extend8_s(base.I64_extend_i32_u(g))+K*10
O=L-1
if 0<O{c=c-1
x=x-4
K=N
L=O
goto P
}
U=N
goto L
M:return float64(0)
N:s=ad
goto O
Q:y=0
if c<y{g=y
goto d
}
if w<=c{g=y
goto d
}
az=int32(*_u8(a,uint32(c+base.I32_wrap_i64(J))))
g=az
goto d
G:return float64(0)
H:t=af
goto I
K:A=0
if d<A{h=A
goto c
}
if w<=d{h=A
goto c
}
aB=int32(*_u8(a,uint32(d+base.I32_wrap_i64(P))))
h=aB
goto c
z:B=ah
goto A
C:E=0
if D<E{k=E
goto b
}
if aC<=D{k=E
goto b
}
aE=int32(*_u8(a,uint32(j+(base.I32_wrap_i64(V)-i))))
k=aE
goto b
D:if uint64(u)<1000000000000000001{j=j-1
W=u
C=C-4
goto B
}
goto E
u:H=0
if G<H{o=H
goto a
}
if aF<=G{o=H
goto a
}
aH=int32(*_u8(a,uint32(n+(base.I32_wrap_i64(X)-l))))
o=aH
goto a
v:if uint64(q)<1000000000000000001{n=n-1
Y=q
F=F-4
goto t
}
goto w
p:ao=am
goto q
r:ar=ap
goto s
n:at=as
goto o
m:return float64(0)
}
func Fn32451(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aC,aD,c,d,l,Q,aE,R,n,q,S,T,aF,U,aG,aH int32
var V,w,aI,W,x,aJ,aK,aL,aM,aN,aO,o,X,aP,aQ,aR int32
var aS,aT,aU,aV,aW,aX,y,p,aY,b,aZ,a0,a1,z,a2,a3 int32
var Y,r,a4,Z,f,a5,a6,s,a7,aa,t,a8,a9,ba,ab,ac int32
var ad,bb,bc,bd,be,bf,ae,bg,bh,bi,bj,A,bk,bl,e,af int32
var ag,bm,g,bn,bo,bp,ah,bq,br,bs,B,C,bt,h,bu,ai int32
var D,u,E,aj,ak,al,F,am,G,H,bv,bw,an,bx,ao,ap int32
var by,bz,bA,bB,bC,bD,bE,i,bF,bG,bH,aq,bI,bJ,bK,I int32
var bL,J,bM,j,bN,ar,K,v,as,at,L,au,av,aw,N,ax int32
var O,P,bO,bP,ay,bQ,az,aA,bR,bS,bT,bU,bV,bW,bX int32
var aB,k int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_=aR,a6,bd,bk,br,bv,by,bA,bC,bJ,bO,bR,bT,bV
aC=0
aD=m.G0
c=aD-272
m.G0=c
d=c+140
*_i64(a,uint32(d)+124)=20
*_u8(a,uint32(d))=uint8(aC)
l= *_i32(a,uint32(l0)+228)
if l<0{n=l
goto b
}
Q= *_i32(a,uint32(l0)+180)
if Q<l{n=l
goto b
}
if Q<=0{n=l
goto b
}
aE= *_i32(a,uint32(l0)+228)
R=aE+1
*_i32(a,uint32(l0)+228)=R
n=R
b:if l2!=0{goto i
}
q=3
j:S= *_i32(a,uint32(l0)+180)
if n!=S{goto c
}
if S<=0{goto c
}
T=Fn34278(m,464)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if T==0{goto k
}
U=Fn32492(m,T,l0,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+228)= -2147483648
*_i32(a,uint32(l0)+224)=U
V=U
l:w=0
aI= *_i32(a,uint32(l4))
if w<aI{y=w
goto d
}
W= *_i32(a,uint32(V)+444)
x= *_i32(a,uint32(W)+4)
aJ= *_i32(a,uint32(W)+8)
if aJ==0{goto m
}
aL= *_i32(a,uint32(x))
aM= *_i32(a,uint32(aL)+8)
aN=m.T0[aM].(func(*base.Module,int32,int32,int32)int32)(m,x,q,5)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
o=aN
n:X=0
aP= *_i32(a,uint32(o))
aQ= *_i32(a,uint32(aP)+8)
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,o,d,X,X,l4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l4))
if 0<aT{y=w
goto d
}
aU= *_i32(a,uint32(o))
aV= *_i32(a,uint32(aU)+12)
aW=m.T0[aV].(func(*base.Module,int32)int32)(m,o)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
y=aW
d:e=y
o:af=int32(*_u16(a,uint32(l3)+4))
if af&1!=0{goto p
}
ag=af&30
q: *_u16(a,uint32(l3)+4)=uint16(ag)
if l1!=0{goto r
}
bE=m.G0
i=bE-16
m.G0=i
bF= *_i32(a,uint32(d)+124)
bG= *_i32(a,uint32(d)+4)
bH=int32(*_u8(a,uint32(d)))
if bH!=0{goto s
}
aq=c+144
t: *_i32(a,uint32(i)+12)=bF<<1+aq
bI= *_i32(a,uint32(d)+128)
bJ=Fn35510(m,c+12,0,i+12,bI)
a=m.M
bK= *_i32(a,uint32(i)+12)
*_i32(a,uint32(i)+8)=bK
m.G0=i+16
I=c+12
bL= *_i32(a,uint32(d)+128)
J=bL-e
bM=m.G0
j=bM-16
m.G0=j
bN= *_i32(a,uint32(I)+8)
ar=int32(*_u16(a,uint32(I)+4))
K=base.I32_extend16_s(ar)
if K<0{goto u
}
v=K>>5
v:if e<v{goto w
}
as=v
x:at=0
if at<=e{goto y
}
L=at
z:if ar&17==0{goto A
}
B:O= -2
P=c+18
e: *_i32(a,uint32(j)+12)=P+L<<1
bO=Fn35510(m,c+76,0,j+12,O)
a=m.M
bP= *_i32(a,uint32(j)+12)
*_i32(a,uint32(j)+8)=bP
m.G0=j+16
ay=0
bQ= *_i32(a,uint32(c)+84)
az=int32(*_i16(a,uint32(c)+80))
if az<ay{goto C
}
aA=az>>5
D:bR=Fn35560(m,l3,c+76,ay,aA)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
bT=Fn35521(m,c+76)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
bV=Fn35521(m,c+12)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
E:Fn32069(m,d)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
m.G0=c+272
return
i:q=0
goto j
f:p=0
aY=m.G0
b=aY-464
m.G0=b
aZ=2
*_u16(a,uint32(b)+40)=uint16(aZ)
*_i32(a,uint32(b)+32)=p
*_u8(a,uint32(b)+28)=uint8(p)
a0=65533
*_u16(a,uint32(b)+16)=uint16(a0)
*_i32(a,uint32(b)+8)=25855404
*_i32(a,uint32(b))=p
*_i32(a,uint32(b)+36)=26254004
Fn35503(m,b+36)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
z=0
*_u8(a,uint32(b)+164)=uint8(z)
*_i32(a,uint32(b)+144)= -2
a2=1
*_u8(a,uint32(b)+140)=uint8(a2)
*_i32(a,uint32(b)+128)=z
aB=0
*_i64(a,uint32(b)+100)=aB
*_i32(a,uint32(b)+192)=z
a3=65535
*_u16(a,uint32(b)+156)=uint16(a3)
Y=b+200
*_i64(a,uint32(Y)+4)=aB
*_i32(a,uint32(Y))=25859152
r=0
*_i32(a,uint32(b)+240)=r
*_i64(a,uint32(b)+232)=0
*_i32(a,uint32(b)+228)=25857888
a4=1
*_u8(a,uint32(b)+224)=uint8(a4)
Z=25856312
*_i32(a,uint32(b)+220)=Z
*_u8(a,uint32(b)+216)=uint8(r)
*_i32(a,uint32(b)+212)=Z
f=b+248
*_i32(a,uint32(f)+80)=r
*_i64(a,uint32(f)+72)= -4294967296
*_u16(a,uint32(f)+68)=uint16(r)
a5=2
*_u16(a,uint32(f)+8)=uint16(a5)
*_i32(a,uint32(f)+4)=26254004
*_i32(a,uint32(f))=25857368
a6=Fn32571(m,b+332)
a=m.M
s=b+344
a7=17
*_u8(a,uint32(s)+10)=uint8(a7)
aa=0
*_u16(a,uint32(s)+8)=uint16(aa)
*_i32(a,uint32(s)+4)=aa
*_i32(a,uint32(s))=25849780
k=0
*_i64(a,uint32(b)+416)=k
t=0
*_u8(a,uint32(b)+408)=uint8(t)
*_i64(a,uint32(b)+400)=4294967295
*_i32(a,uint32(b)+392)=t
*_u8(a,uint32(b)+368)=uint8(t)
*_i32(a,uint32(b)+364)=2
*_i32(a,uint32(b)+360)=b+376
*_i64(a,uint32(b)+424)=k
*_i64(a,uint32(b)+432)=k
*_i64(a,uint32(b)+440)=k
*_i64(a,uint32(b)+448)=k
*_i64(a,uint32(b)+456)=k
a8=Fn32493(m,b,l0,t,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(b))=a8
ba= *_i32(a,uint32(l4))
if 0<ba{A=p
goto g
}
ab= *_i32(a,uint32(b)+440)
*_i32(a,uint32(ab)+256)=5
*_i32(a,uint32(ab)+252)=q
ac= *_i32(a,uint32(b)+440)
ad=0
bb= *_i32(a,uint32(ac))
bc= *_i32(a,uint32(bb)+12)
bd=m.T0[bc].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ac,d,ad,ad,l4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l4))
if 0<bf{A=p
goto g
}
ae= *_i32(a,uint32(b)+440)
bg= *_i32(a,uint32(ae))
bh= *_i32(a,uint32(bg)+16)
bi=m.T0[bh].(func(*base.Module,int32)int32)(m,ae)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
A=bi
g:bk=Fn32446(m,b)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
m.G0=b+464
e=A
goto o
c:if 0<=n{goto f
}
aH= *_i32(a,uint32(l0)+224)
V=aH
goto l
a:return
k: *_i32(a,uint32(l4))=7
goto f
m:aK= *_i32(a,uint32(x+q<<2)+108)
o=aK
goto n
p:ag=2
goto q
r:bm=m.G0
g=bm-16
m.G0=g
bn= *_i32(a,uint32(d)+124)
bo= *_i32(a,uint32(d)+4)
bp=int32(*_u8(a,uint32(d)))
if bp!=0{goto F
}
ah=c+144
G: *_i32(a,uint32(g)+12)=bn<<1+ah
bq= *_i32(a,uint32(d)+128)
br=Fn35510(m,c+12,0,g+12,bq)
a=m.M
bs= *_i32(a,uint32(g)+12)
*_i32(a,uint32(g)+8)=bs
m.G0=g+16
B=c+12
C=0
bt=m.G0
h=bt-16
m.G0=h
bu= *_i32(a,uint32(B)+8)
ai=int32(*_u16(a,uint32(B)+4))
D=base.I32_extend16_s(ai)
if D<C{goto H
}
u=D>>5
I:if C<u{goto J
}
E=u
K:if ai&17==0{goto L
}
M:G= -2
H=c+18
h: *_i32(a,uint32(h)+12)=H+E<<1
bv=Fn35510(m,c+76,0,h+12,G)
a=m.M
bw= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+8)=bw
m.G0=h+16
an=0
bx= *_i32(a,uint32(c)+84)
ao=int32(*_i16(a,uint32(c)+80))
if ao<an{goto N
}
ap=ao>>5
O:by=Fn35560(m,l3,c+76,an,ap)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn35521(m,c+76)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn35521(m,c+12)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto E
F:ah=bo
goto G
H:u=bu
goto I
J:E=C
goto K
L:aj=u-E
if e<aj{goto P
}
ak=aj
Q:al=0
if al<=e{goto R
}
F=al
S:if D&2!=0{goto T
}
am= *_i32(a,uint32(B)+16)
if am!=0{G=F
H=am
goto h
}
goto M
P:ak=e
goto Q
R:F=ak
goto S
T:G=F
H=c+18
goto h
N:ap=bx
goto O
s:aq=bG
goto t
u:v=bN
goto v
w:as=e
goto x
y:L=as
goto z
A:au=v-L
if J<au{goto U
}
av=au
V:aw=0
if aw<=J{goto W
}
N=aw
X:if K&2!=0{goto Y
}
ax= *_i32(a,uint32(I)+16)
if ax!=0{O=N
P=ax
goto e
}
goto B
U:av=J
goto V
W:N=av
goto X
Y:O=N
P=c+18
goto e
C:aA=bQ
goto D
}
func Fn32514(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,aH,b,T,d,c,aI,aJ,aK,aL,aM,aN,aO,U,V,aP int32
var aQ,W,aR,aS,aT,aU,aV,aW,aX,aY,aZ,X,Y,a0,a1,a2 int32
var a3,a4,a5,a6,Z,a7,a8,a9,ba,bb,bc,bd,be,aa,bf,u int32
var o,v,w,bg,p,bh,x,bi,h,ab,y,ac,bj,z,q,A int32
var ad,ae,af,f,bk,ag,B,bl,i,bm,C,D,ah,ai,E,aj int32
var F,ak,al,am,an,ao,j,ap,aq,bn,bo,bp,bq,br,bs,bt int32
var bu,G,r,H,I,bv,s,bw,J,bx,k,ar,K,as,by,L int32
var t,N,at,au,av,g,bz,aw,O,bA,l,bB,P,Q,ax,ay int32
var R,az,S,aA,aB,aC,aD,aE,n,aF,aG,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN int32
var bO,bP int64
_,_,_,_,_,_,_,_,_,_,_,_,_=aJ,aL,aP,aR,aT,aV,aX,bn,br,bC,bG,bI,bK
e=0
aH=m.G0
b=aH-464
m.G0=b
*_i32(a,uint32(l0)+60)=e
T=40
*_i32(a,uint32(l0)+12)=T
*_u16(a,uint32(l0)+4)=uint16(e)
*_i32(a,uint32(l0))=e
*_i32(a,uint32(l0)+116)=e
*_i32(a,uint32(l0)+68)=T
*_u16(a,uint32(l0)+16)=uint16(e)
*_u16(a,uint32(l0)+72)=uint16(e)
*_i32(a,uint32(l0)+8)=l0+17
*_i32(a,uint32(l0)+64)=l0+73
d=b+344
base.MemoryFill(m,d,e,int32(112))
c=b+232
base.MemoryFill(m,c,int32(0),int32(112))
Fn35680(m,d,8587781,l0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ=Fn35666(m,d,9148312,d,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn35666(m,d,8563389,d,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(l0))
if aN<=0{goto g
}
h:Fn35641(m,c)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn35641(m,d)
a=m.M
bN=m.ExcPending
if bN==0{m.G0=b+464
return l0
}
a:return 0
g: *_i32(a,uint32(b)+228)=0
aO=int32(*_u8(a,uint32(l1)+4))
switch aO{case 0:U=9844351
goto d
case 1:goto i
case 2:goto j
default:}
base.Wasm_trap_unreachable()
for{}
e:aP=Fn35666(m,d,V,c,b+228)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
W= *_i32(a,uint32(b)+228)
if W==2{goto k
}
*_i32(a,uint32(l0))=W
l:aT=Fn35666(m,c,8486438,c,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn35666(m,c,l2,c,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn35666(m,c,l3,c,l0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=2
*_u16(a,uint32(b)+168)=uint16(aZ)
*_i32(a,uint32(b)+164)=26254004
X=0
*_i32(a,uint32(b)+100)=X
Y=Fn35656(m,c,X,b+100,l0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+32)=Y
a1= *_i32(a,uint32(l0))
if a1<=0{goto m
}
Fn35503(m,b+164)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
n:a6=2
*_u16(a,uint32(b)+104)=uint16(a6)
*_i32(a,uint32(b)+100)=26254004
*_i32(a,uint32(b)+36)=0
Z=Fn35656(m,c,1,b+36,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(b)+24)=Z
a8= *_i32(a,uint32(l0))
if a8<=0{goto o
}
Fn35503(m,b+100)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
p:bd= *_i32(a,uint32(l0))
if 0<bd{goto f
}
*_i32(a,uint32(b)+456)=25856908
be=2
*_u16(a,uint32(b)+40)=uint16(be)
aa=8
*_i32(a,uint32(b)+460)=aa
*_i32(a,uint32(b)+36)=26254004
bO= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b)+8)=bO
Fn35561(m,b+36,b+aa)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
u=int32(*_i16(a,uint32(b)+168))
o=int32(*_i16(a,uint32(b)+40))
if o&1!=0{goto q
}
v=b+164
w=0
bg= *_i32(a,uint32(b)+172)
if u<w{goto r
}
p=u>>5
s:bh= *_i32(a,uint32(b)+52)
if o&2!=0{goto t
}
x=bh
u:bi= *_i32(a,uint32(b)+44)
if o<0{goto v
}
h=o>>5
w:ab=0
if ab<h{goto x
}
y=ab
y:ac=int32(*_u16(a,uint32(v)+4))
if ac&1!=0{j=255
goto b
}
bj= *_i32(a,uint32(v)+8)
z=base.I32_extend16_s(ac)
if z<0{goto z
}
q=z>>5
A:if w<q{goto B
}
A=q
C:ad=q-A
if p<ad{goto D
}
ae=ad
E:af=0
if af<=p{goto F
}
f=af
G:if x==0{goto H
}
bk= *_i32(a,uint32(v)+16)
ag=h&(h>>31)<<1
B=x+ag
if y<0{goto I
}
i=y
J:bm=base.B2i32(f<i)
C=base.B2i32(i<f)-bm
if f<i{goto K
}
D=i
L:if D<=0{j=C
goto b
}
if z&2!=0{goto M
}
ah=bk
N:ai=A<<1+ah
if ai==B{j=C
goto b
}
E=ai
aj=D+1
F=B
O:ak=int32(*_u16(a,uint32(E)))
al=int32(*_u16(a,uint32(F)))
if ak==al{goto P
}
j=int32(uint32(ak-al)>>15)|1
b:ap=base.I32_extend8_s(j)
Q:aq=ap
R:bn=Fn35521(m,b+36)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if aq==0{goto S
}
bq=0
*_u8(a,uint32(l0)+4)=uint8(bq)
br=Fn34276(m,l0+8,b+164,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
T: *_i32(a,uint32(b)+456)=25856908
bt=2
*_u16(a,uint32(b)+40)=uint16(bt)
*_i32(a,uint32(b)+460)=8
*_i32(a,uint32(b)+36)=26254004
bP= *_i64(a,uint32(b)+456)
*_i64(a,uint32(b))=bP
Fn35561(m,b+36,b)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
G=int32(*_i16(a,uint32(b)+104))
r=int32(*_i16(a,uint32(b)+40))
if r&1!=0{goto U
}
H=b+100
I=0
bv= *_i32(a,uint32(b)+108)
if G<I{goto V
}
s=G>>5
W:bw= *_i32(a,uint32(b)+52)
if r&2!=0{goto X
}
J=bw
Y:bx= *_i32(a,uint32(b)+44)
if r<0{goto Z
}
k=r>>5
aa:ar=0
if ar<k{goto ab
}
K=ar
ac:as=int32(*_u16(a,uint32(H)+4))
if as&1!=0{n=255
goto c
}
by= *_i32(a,uint32(H)+8)
L=base.I32_extend16_s(as)
if L<0{goto ad
}
t=L>>5
ae:if I<t{goto af
}
N=t
ag:at=t-N
if s<at{goto ah
}
au=at
ai:av=0
if av<=s{goto aj
}
g=av
ak:if J==0{goto al
}
bz= *_i32(a,uint32(H)+16)
aw=k&(k>>31)<<1
O=J+aw
if K<0{goto am
}
l=K
an:bB=base.B2i32(g<l)
P=base.B2i32(l<g)-bB
if g<l{goto ao
}
Q=l
ap:if Q<=0{n=P
goto c
}
if L&2!=0{goto aq
}
ax=bz
ar:ay=N<<1+ax
if ay==O{n=P
goto c
}
R=ay
az=Q+1
S=O
as:aA=int32(*_u16(a,uint32(R)))
aB=int32(*_u16(a,uint32(S)))
if aA==aB{goto at
}
n=int32(uint32(aA-aB)>>15)|1
c:aF=base.I32_extend8_s(n)
au:aG=aF
av:bC=Fn35521(m,b+36)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if aG==0{goto aw
}
bF=0
*_u8(a,uint32(l0)+5)=uint8(bF)
bG=Fn34276(m,l0- -64,b+100,l0)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
f:bI=Fn35521(m,b+100)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn35521(m,b+164)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto h
d:V=U
goto e
i:U=l1+5
goto d
j:V=l1+5
goto e
k:aR=Fn35666(m,d,8476035,c,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto l
m: *_i32(a,uint32(b)+36)=Y
a2= *_i32(a,uint32(b)+100)
Fn35513(m,b+164,1,b+36,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+36)
*_i32(a,uint32(b)+28)=a4
goto n
o: *_i32(a,uint32(b)+456)=Z
a9= *_i32(a,uint32(b)+36)
Fn35513(m,b+100,1,b+456,a9)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(b)+456)
*_i32(a,uint32(b)+20)=bb
goto p
q:aq=(u^ -1)&1
goto R
r:p=bg
goto s
t:x=b+42
goto u
v:h=bi
goto w
x:y=h
goto y
z:q=bj
goto A
B:A=w
goto C
D:ae=p
goto E
F:f=ae
goto G
H:ap=base.I32_extend8_s(base.B2i32(f!=0))
goto Q
I:bl=Fn35766(m,B+ag)
a=m.M
i=bl
goto J
K:D=f
goto L
M:ah=b+170
goto N
P:am=2
an=1
ao=aj-an
if an<ao{E=E+am
aj=ao
F=F+am
goto O
}
j=C
goto b
S:bp=1
*_u8(a,uint32(l0)+4)=uint8(bp)
goto T
U:aG=(G^ -1)&1
goto av
V:s=bv
goto W
X:J=b+42
goto Y
Z:k=bx
goto aa
ab:K=k
goto ac
ad:t=by
goto ae
af:N=I
goto ag
ah:au=s
goto ai
aj:g=au
goto ak
al:aF=base.I32_extend8_s(base.B2i32(g!=0))
goto au
am:bA=Fn35766(m,O+aw)
a=m.M
l=bA
goto an
ao:Q=g
goto ap
aq:ax=b+106
goto ar
at:aC=2
aD=1
aE=az-aD
if aD<aE{R=R+aC
az=aE
S=S+aC
goto as
}
n=P
goto c
aw:bE=1
*_u8(a,uint32(l0)+5)=uint8(bE)
goto f
}
func Fn33478(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var r,D,b,E,g,F,s,G,H,I,o,J,K,j,L,e int32
var h,f,l,t,N,O,u,q,v,P,w,x,y,Q,R,S int32
var T,U,p,V,W,z,X,A,Y,c,Z,aa,B,ab,ac,C int32
var ad,ae,af,ag,k,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax int32
var i,d,n,ay,az int64
_,_,_,_,_,_,_=S,V,af,aq,as,au,aw
r=0
*_i64(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=2
D=m.G0
b=D-784
m.G0=b
E= *_i32(a,uint32(l3))
if r<E{goto b
}
g=Fn34278(m,92)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if g==0{goto c
}
s=0
base.MemoryFill(m,g,s,int32(92))
G=2
*_u16(a,uint32(g)+28)=uint16(G)
*_i32(a,uint32(g)+24)=26254004
*_i32(a,uint32(g)+20)=s
H=65533
*_u16(a,uint32(g)+4)=uint16(H)
Fn35503(m,g+24)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(g)+88)=l2
*_i32(a,uint32(l0)+8)=g
o=Fn32747(m,l1,l2+2426,0,l3)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(l3))
if 0<K{goto b
}
j=0
*_i32(a,uint32(b)+500)=j
*_u8(a,uint32(b)+496)=uint8(j)
*_i32(a,uint32(b)+492)=j
*_i64(a,uint32(b)+448)=281474976645120
L=2
*_u16(a,uint32(b)+384)=uint16(L)
i=0
*_i64(a,uint32(b)+456)=i
*_i64(a,uint32(b)+464)=i
*_i64(a,uint32(b)+472)=i
*_i64(a,uint32(b)+480)=i
*_u8(a,uint32(b)+488)=uint8(j)
*_i32(a,uint32(b)+380)=26254004
*_i32(a,uint32(b)+376)=25858952
e=b+504
*_i64(a,uint32(e)+8)=i
*_u8(a,uint32(e)+4)=uint8(j)
*_u16(a,uint32(e)+16)=uint16(j)
*_i64(a,uint32(e)+24)=i
*_i64(a,uint32(e)+32)=i
*_i64(a,uint32(e)+40)=i
*_i64(a,uint32(e)+48)=i
*_u16(a,uint32(e)+56)=uint16(j)
*_i32(a,uint32(e))=25855028
d=0
*_i64(a,uint32(b)+572)=d
h=0
*_u8(a,uint32(b)+568)=uint8(h)
*_u16(a,uint32(b)+580)=uint16(h)
*_i64(a,uint32(b)+584)=d
*_i64(a,uint32(b)+592)=d
*_i64(a,uint32(b)+600)=d
*_i32(a,uint32(b)+660)=h
*_u8(a,uint32(b)+656)=uint8(h)
*_i32(a,uint32(b)+652)=h
*_i64(a,uint32(b)+608)=281474976645120
*_i64(a,uint32(b)+616)=d
*_i64(a,uint32(b)+624)=d
*_i64(a,uint32(b)+632)=d
*_i64(a,uint32(b)+640)=d
*_u8(a,uint32(b)+648)=uint8(h)
f=b+664
*_i64(a,uint32(f)+8)=d
*_u8(a,uint32(f)+4)=uint8(h)
*_u16(a,uint32(f)+16)=uint16(h)
*_i64(a,uint32(f)+24)=d
*_i64(a,uint32(f)+32)=d
*_i64(a,uint32(f)+40)=d
*_i64(a,uint32(f)+48)=d
*_u16(a,uint32(f)+56)=uint16(h)
*_i32(a,uint32(f))=25855028
n=0
*_i64(a,uint32(b)+732)=n
l=0
*_u8(a,uint32(b)+728)=uint8(l)
*_u16(a,uint32(b)+740)=uint16(l)
*_i64(a,uint32(b)+744)=n
*_i64(a,uint32(b)+752)=n
*_i64(a,uint32(b)+760)=n
*_i64(a,uint32(b)+772)=n
t=b+376|4
*_i32(a,uint32(b)+768)=t
*_u8(a,uint32(b)+780)=uint8(l)
N=2
*_u16(a,uint32(b)+40)=uint16(N)
*_i32(a,uint32(b)+36)=26254004
if o!=0{goto d
}
x=l
y=r
e: *_i32(a,uint32(b)+20)=x
*_i32(a,uint32(b)+16)=y
ay= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=ay
Fn35561(m,b+36,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn32663(m,b+36,b+376,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn35521(m,b+36)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l3))
if U<=0{goto f
}
g: *_i32(a,uint32(b)+376)=25858952
as=Fn32393(m,f)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn32393(m,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn35521(m,t)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:m.G0=b+784
return
a:return
c: *_i32(a,uint32(l3))=7
*_i32(a,uint32(l0)+8)=0
goto b
d:O=int32(*_u16(a,uint32(o)))
if O!=0{goto h
}
w=l
i:x=w
y=o
goto e
h:u=l
q=o+2
j:v=u+1
P=int32(*_u16(a,uint32(q)))
if P!=0{u=v
q=q+2
goto j
}
w=v
goto i
f:p=b+364
*_i32(a,uint32(p)+8)=0
V=0
W=int32(*(*uint16)(unsafe.Add(a,_consts[179])))
*_u16(a,uint32(p)+4)=uint16(W)
z=int32(*(*uint16)(unsafe.Add(a,_consts[180])))
*_u16(a,uint32(p)+2)=uint16(z)
*_u16(a,uint32(p))=uint16(z)
Fn32501(m,b+364,b+376,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
A= *_i32(a,uint32(l0)+8)
Y= *_i32(a,uint32(b)+372)
*_i32(a,uint32(A)+12)=Y
az= *_i64(a,uint32(b)+364)
*_i64(a,uint32(A)+4)=az
c=Fn32630(m,b+36)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=0
*_u8(a,uint32(c)+20)=uint8(aa)
*_i32(a,uint32(c)+16)=b+376
B=0
*_u8(a,uint32(c)+29)=uint8(B)
*_u8(a,uint32(c)+28)=uint8(B)
*_i32(a,uint32(c)+24)=5
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(ab)+88)
C=Fn31830(m,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn32633(m,c,ac,C,1,0,l3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn32298(m,C)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
k=Fn34278(m,20)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if k!=0{goto k
}
l: *_i32(a,uint32(l0))=0
*_i32(a,uint32(l0)+12)=k
aq=Fn32652(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto g
k: *_i32(a,uint32(c)+256)=8
*_i32(a,uint32(c)+252)=3
*_i32(a,uint32(k))=25857312
ai=Fn32635(m,c,l3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+256)=8
*_i32(a,uint32(c)+252)=1
*_i32(a,uint32(k)+16)=ai
ak=Fn32635(m,c,l3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(c)+256)=8
*_i32(a,uint32(c)+252)=2
*_i32(a,uint32(k)+8)=ak
am=Fn32635(m,c,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(c)+256)=8
*_i32(a,uint32(c)+252)=0
*_i32(a,uint32(k)+12)=am
ao=Fn32635(m,c,l3)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(k)+4)=ao
goto l
}
func Fn35840(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var u,ah,b,j,c,I,v,J,ai,w,aj,K,L,N,ak,al int32
var am,an,ao,ap,aq,k,ar,as,l,d,O,at,x,au,e,n int32
var y,P,z,o,f,p,Q,q,av,A,g,aw,ax,ay,az,aA int32
var aB,R,S,r,s,T,U,t,V,B,h,aC,aD,aE,W,aF int32
var X,Y,aG,aH,aI,aJ,aK,Z,aL,aM,aN,C,aa,aO,i,ab int32
var aP,aQ,aR,aS,aT,aU,ac,ad,aV,D,E,aW,ae,aX,aY,aZ int32
var a0,a1,a2,a3,af,F,a4,a5,a6,a7,a8,G,a9,H,ag,ba int32
var bb,bc,bd,be,bf int32
_,_,_,_,_,_,_,_,_,_,_,_,_=ap,ar,aD,aG,aJ,aT,aY,a1,a5,a7,ba,bc,be
u=0
ah=m.G0
b=ah-16
m.G0=b
if l2==u{goto n
}
o:j= *_i32(a,uint32(l4)+8)
c=int32(*_i16(a,uint32(l4)+4))
I=c>>5
if c<0{goto p
}
v=I
q:if v<=0{goto f
}
if v!=1{goto r
}
y=c
P=I
z=j
s:if base.I32_extend16_s(y)<0{goto t
}
o=P
u:if 2<=o{goto v
}
V=o
B=u
w:if V!=1{i=B
goto c
}
h=B
g:aC=39
*_u16(a,uint32(b)+6)=uint16(aC)
aD=Fn35502(m,l0,b+6,0,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
W=0
aF= *_i32(a,uint32(l4)+8)
X=int32(*_i16(a,uint32(l4)+4))
if X<W{goto x
}
Y=X>>5
y:aG=Fn35560(m,l0,l4,W,Y)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=39
*_u16(a,uint32(b)+8)=uint16(aI)
aJ=Fn35502(m,l0,b+8,0,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Z=int32(*_u16(a,uint32(l4)+4))
if Z&1!=0{goto z
}
aN= *_i32(a,uint32(l4)+8)
C=base.I32_extend16_s(Z)
if C<0{goto A
}
aa=C>>5
B:if aa==0{i=h
goto c
}
aO=C&30
*_u16(a,uint32(l4)+4)=uint16(aO)
i=h
c:if i<=0{goto f
}
ab=i+1
C:aP=92
*_u16(a,uint32(b)+10)=uint16(aP)
aQ=Fn35502(m,l0,b+10,0,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=39
*_u16(a,uint32(b)+12)=uint16(aS)
aT=Fn35502(m,aQ,b+12,0,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
ac=1
ad=ab-ac
if uint32(ac)<uint32(ad){ab=ad
goto C
}
f:if l1== -1{goto b
}
if l1==32{goto D
}
if uint32(l1-32)<95{goto h
}
if l3==0{goto h
}
Fn35836(m,l0,l1)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b:m.G0=b+16
return
i:a3= *_i32(a,uint32(l4)+8)
af=int32(*_i16(a,uint32(l4)+4))
if af<0{goto E
}
F=af>>5
F:if F==0{goto G
}
if 0<F{goto j
}
H:if uint32(l1-127)<4294967202{goto d
}
if uint32(l1-48)<10{goto d
}
if uint32(l1-65)<26{goto d
}
if 25<uint32(l1-97){goto j
}
d:G=0
if l1<G{H=G
goto k
}
if uint32(l1)<=255{goto I
}
if 27<uint32(l1-8206){H=G
goto k
}
H=base.B2i32(uint32(l1-8232)<4294967272)
k:ag=H
J:if ag==0{goto K
}
j:ba=Fn35532(m,l4,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if l1!=39{goto b
}
bc=Fn35532(m,l4,39)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto b
n:if uint32(l1-32)<95{goto i
}
if l3==0{goto i
}
goto o
p:v=j
goto q
r:J=l4+6
ai= *_i32(a,uint32(l4)+16)
if c&2!=0{goto L
}
w=ai
M:aj=int32(*_u16(a,uint32(w)))
if aj!=39{e=c
n=j
goto e
}
K=c
L=w
N=j
N:ak=int32(*_u16(a,uint32(L)+2))
if ak!=39{e=K
n=N
goto e
}
al=92
*_u16(a,uint32(b)+2)=uint16(al)
am=Fn35502(m,l0,b+2,0,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=39
*_u16(a,uint32(b)+4)=uint16(ao)
ap=Fn35502(m,am,b+4,0,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
k=0
ar=Fn35518(m,l4,k,2,k,k,k)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
l= *_i32(a,uint32(l4)+8)
d=int32(*_i16(a,uint32(l4)+4))
if d<0{goto O
}
O=d>>5
P:if O<=1{e=d
n=l
goto e
}
at= *_i32(a,uint32(l4)+16)
if d&2!=0{goto Q
}
x=at
R:au=int32(*_u16(a,uint32(x)))
if au==39{K=d
L=x
N=l
goto N
}
e=d
n=l
e:y=e
P=base.I32_extend16_s(e)>>5
z=n
goto s
L:w=J
goto M
a:return
O:O=l
goto P
Q:x=J
goto R
t:o=z
goto u
v:f=y
p=o
Q=z
q=u
S:av= *_i32(a,uint32(l4)+16)
if f&2!=0{goto T
}
A=av
U:g=p-2
aw=int32(*_u16(a,uint32(A+g<<1)))
if aw!=39{h=q
goto g
}
ax=int32(*_u16(a,uint32(A+p<<1-2)))
if ax!=39{h=q
goto g
}
if g!=0{goto l
}
if f&1==0{goto l
}
ay=int32(*_u8(a,uint32(l4)+4))
if ay&1!=0{goto V
}
W:aA= *_i32(a,uint32(l4)+8)
aB=int32(*_u16(a,uint32(l4)+4))
r=aB
s=aA
m:T=q+1
U=base.I32_extend16_s(r)
if U<0{goto X
}
t=U>>5
Y:if 1<t{f=r
p=t
Q=s
q=T
goto S
}
V=t
B=T
goto w
T:A=l4+6
goto U
l:if uint32(p)<=1025{goto Z
}
*_i32(a,uint32(l4)+8)=g
S=f| -32
*_u16(a,uint32(l4)+4)=uint16(S)
r=S
s=g
goto m
V:az=2
*_u16(a,uint32(l4)+4)=uint16(az)
goto W
Z:R=f&31|g<<5
*_u16(a,uint32(l4)+4)=uint16(R)
r=R
s=Q
goto m
X:t=s
goto Y
x:Y=aF
goto y
z:aL=int32(*_u8(a,uint32(l4)+4))
if aL&1!=0{goto aa
}
ab:i=h
goto c
aa:aM=2
*_u16(a,uint32(l4)+4)=uint16(aM)
goto ab
A:aa=aN
goto B
D:aV= *_i32(a,uint32(l0)+8)
D=int32(*_i16(a,uint32(l0)+4))
if D<0{goto ac
}
E=D>>5
ad:if E<=0{goto b
}
aW= *_i32(a,uint32(l0)+16)
if D&2!=0{goto ae
}
ae=aW
af:aX=int32(*_u16(a,uint32(E<<1+ae-2)))
if aX==32{goto b
}
aY=Fn35532(m,l0,32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
ac:E=aV
goto ad
ae:ae=l0+6
goto af
h:a1=Fn35532(m,l0,l1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
K:be=Fn35532(m,l0,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
E:F=a3
goto F
G:if base.B2i32(l1!=92)&base.B2i32(l1!=39)!=0{goto H
}
a4=92
*_u16(a,uint32(b)+14)=uint16(a4)
a5=Fn35502(m,l0,b+14,0,1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn35532(m,l0,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
I:a9=int32(*_u8(a,uint32(l1)+uint32(_consts[181])))
ag=int32(uint32(a9)>>2)&1
goto J
}
func Fn36144(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,o,i,k,aa,p,z,A,q,B,C,ab,ac,ad,D,aE int32
var r,E,j,b,s,f,c,d,t,F,G,ae,af,ag,H,aF int32
var u,I,g,J,K,ah,ai,aj,ak,al,am,an,ao,ap,aq,L int32
var ar,N,O,v,as,at,w,P,Q,aG,aH,au,aI,R,l,S int32
var h,aJ,av,T,n,aw,x,aK,U,aL,ax,aM,ay,az,y,aN int32
var V,aO,aA,aP,aB,W,X,aQ,Y,aR,aC,aD,aS,Z int32
_,_=aE,aF
if uint32(l1)<uint32(l2){goto e
}
e=l2
f:o= *_i32(a,uint32(l0))
if o==0{goto g
}
p= *_i32(a,uint32(o))
z=p+4
A=0
q= *_i32(a,uint32(p))
if q<=A{j=A
b=o
s=z
f=p
c=q
goto b
}
B=A
C=q
h:ab=B+C
ac=1
ad=int32(uint32(ab)>>(uint(ac)%32))
D= *_i32(a,uint32(z+(ab<<2|4)))
aE=base.B2i32(uint32(D)<uint32(e))
if uint32(D)<uint32(e){goto i
}
r=B
j:if uint32(D)<uint32(e){goto k
}
E=ad
l:if r<E{B=r
C=E
goto h
}
j=r
b=o
s=z
f=p
c=q
b:if uint32(l2)<uint32(l1){goto m
}
d=l2
n:if d== -1{goto o
}
t=j
p:if t<c{goto q
}
g=t
r:J=j+1
K=J-g
ah=K+c
if 10000<uint32(ah){goto s
}
if K!=1{goto t
}
am=e
an=d
u:if g==J{goto a
}
if uint32(c)<=uint32(g){goto a
}
ao=3
ap=J<<(uint(ao)%32)
aq=4
L=ap|aq
ar=g<<(uint(ao)%32)
N=ar|aq
if 0<K{goto v
}
aH= *_i32(a,uint32(b)+4)
au=aH-N
if au!=0{goto w
}
x:aI= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aI+(ap-ar)
a:R=j<<3
l=R+12
S= *_i32(a,uint32(b)+8)
h=S
y:if uint32(h)<uint32(l){h=h<<1
goto y
}
if h!=S{goto z
}
T=S
A:n=R+8
if uint32(T)<uint32(n){goto B
}
aL= *_i32(a,uint32(b))
ax=aL
C: *_i32(a,uint32(ax+R+4))=am
aM= *_i32(a,uint32(b)+4)
if uint32(aM)<uint32(n){goto D
}
E:ay= *_i32(a,uint32(b)+8)
if uint32(ay)<uint32(l){goto F
}
aO= *_i32(a,uint32(b))
aA=aO
G: *_i32(a,uint32(aA+n))=an
aP= *_i32(a,uint32(b)+4)
if uint32(aP)<uint32(l){goto H
}
I:aB= *_i32(a,uint32(b)+8)
if uint32(aB)<=3{goto J
}
aR= *_i32(a,uint32(b))
aC=aR
K: *_i32(a,uint32(aC))=ah
aD=0
aS= *_i32(a,uint32(b)+4)
if 3<uint32(aS){Z=aD
goto c
}
*_i32(a,uint32(b)+4)=4
Z=aD
c:return Z
e:e=l1
goto f
g:i=Fn38022(m,12)
a=m.M
*_i32(a,uint32(l0))=i
if i==0{Z= -5
goto c
}
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(i))=k
if k!=0{aa=0
*_i32(a,uint32(k))=aa
*_i64(a,uint32(i)+4)=85899345924
j=aa
b=i
s=k+4
f=k
c=0
goto b
}
Fn38023(m,i)
a=m.M
*_i32(a,uint32(l0))=0
return-5
i:r=ad+ac
goto j
k:E=C
goto l
m:d=l1
goto n
o:t=c
goto p
q:F=t
G=c
L:ae=F+G
af=1
ag=ae>>(uint(af)%32)
H= *_i32(a,uint32(s+ae&1073741822<<2))
aF=base.B2i32(uint32(d+1)<uint32(H))
if uint32(d+1)<uint32(H){goto M
}
u=ag+af
N:if uint32(d+1)<uint32(H){goto O
}
I=G
P:if u<I{F=u
G=I
goto L
}
g=u
goto r
M:u=F
goto N
O:I=ag
goto P
s:return-205
t:ai= *_i32(a,uint32(f+g<<3))
if uint32(ai)<uint32(d){goto Q
}
aj=ai
R:ak= *_i32(a,uint32(s+j<<3))
if uint32(e)<uint32(ak){goto S
}
al=ak
T:am=al
an=aj
goto u
Q:aj=d
goto R
S:al=e
goto T
v:O=(c-g)<<3
v=O+L
as= *_i32(a,uint32(b)+8)
if uint32(v)<=uint32(as){Q=f
goto d
}
at=as
U:w=at<<1
if uint32(w)<uint32(v){at=w
goto U
}
*_i32(a,uint32(b)+8)=w
P=Fn38025(m,f,w)
a=m.M
*_i32(a,uint32(b))=P
if P!=0{Q=P
goto d
}
return-5
d:if O!=0{goto V
}
W:aG= *_i32(a,uint32(b)+4)
if uint32(v)<=uint32(aG){goto a
}
*_i32(a,uint32(b)+4)=v
goto a
V:base.MemoryCopy(m,L+Q,N+Q,O)
goto W
w:base.MemoryCopy(m,L+f,N+f,au)
goto x
z:aJ= *_i32(a,uint32(b))
av=Fn38025(m,aJ,h)
a=m.M
*_i32(a,uint32(b))=av
if av!=0{*_i32(a,uint32(b)+8)=h
T=h
goto A
}
return-5
B:aw=T
X:x=aw<<1
if uint32(x)<uint32(n){aw=x
goto X
}
*_i32(a,uint32(b)+8)=x
aK= *_i32(a,uint32(b))
U=Fn38025(m,aK,x)
a=m.M
*_i32(a,uint32(b))=U
if U!=0{ax=U
goto C
}
return-5
D: *_i32(a,uint32(b)+4)=n
goto E
F:az=ay
Y:y=az<<1
if uint32(y)<uint32(l){az=y
goto Y
}
*_i32(a,uint32(b)+8)=y
aN= *_i32(a,uint32(b))
V=Fn38025(m,aN,y)
a=m.M
*_i32(a,uint32(b))=V
if V!=0{aA=V
goto G
}
return-5
H: *_i32(a,uint32(b)+4)=l
goto I
J:W=aB
Z:X=W<<1
if uint32(W)<2{W=X
goto Z
}
*_i32(a,uint32(b)+8)=X
aQ= *_i32(a,uint32(b))
Y=Fn38025(m,aQ,X)
a=m.M
*_i32(a,uint32(b))=Y
if Y!=0{aC=Y
goto K
}
return-5
}
func Fn36156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var q,am,r,s,O,an,e,b,P,ao,k,ap,aq,ar,as,z int32
var at,au,av,Q,aw,ax,ay,R,S,T,U,G,V,W,X,t int32
var l,u,az,i,aA,aB,aC,aD,A,Y,Z,aa,aE,ab,aF,aG int32
var aH,aI,aJ,aK,aL,ac,B,H,v,C,d,n,w,D,aM,ad int32
var aN,aO,aP,aQ,ae,aR,aS,aT,I,aU,af,ag,x,aV,J,aW int32
var aX,ah,ai,aY,aZ,a0,c,f,g,h,K,E,a1,y,o,a2 int32
var F,a3,a4,a5,a6,a7,a8,a9,ba,aj,L,p,N,bb,ak,bc int32
var al,j int32
_=aX
q=0
am=m.G0
r=am-16
m.G0=r
*_i32(a,uint32(l5))=q
*_i32(a,uint32(l7))=q
s= *_i32(a,uint32(l1))
O=l0-39
if uint32(O)<=21{goto m
}
e=q
n:b= *_i32(a,uint32(l4)+8)
*_i32(a,uint32(l6))=0
P= -214
if uint32(l2)<=uint32(s){j=P
goto c
}
ao= *_i32(a,uint32(b)+20)
k=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,s,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b))
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,s)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if k==e{j=P
goto c
}
z=ar+s
if 127<uint32(k){goto d
}
at= *_i32(a,uint32(b)+48)
au=m.T0[at].(func(*base.Module,int32,int32)int32)(m,k,4)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto d
}
Q=1
*_i32(a,uint32(l7))=Q
S=Q
T=0
o:G=T
V=s
W=S
X=1
p:if uint32(l2)<=uint32(z){goto q
}
t=G
l=z
u=W
r:az= *_i32(a,uint32(b)+20)
i=m.T0[az].(func(*base.Module,int32,int32)int32)(m,l,l2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b))
aC=m.T0[aB].(func(*base.Module,int32)int32)(m,l)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
A=aC+l
if i==e{goto s
}
Y=i-41
if 4<uint32(Y){goto e
}
if int32(1)<<(uint(Y)%32)&21==0{goto e
}
Z=i
t:if u!=0{goto u
}
aa= -215
v:aE= *_i32(a,uint32(l7))
if aE!=0{goto w
}
ab=t
x:v=Z
C=ab
d=A
n=l
f:if C!=0{goto y
}
w=0
if v==e{goto z
}
D= -215
switch v-43{case 0,2:goto A
default:c=l2
f=D
g=d
h=w
}
b:K=f
E=V
B:if K==0{goto C
}
bb= *_i32(a,uint32(l1))
*_i32(a,uint32(l4)+40)=c
*_i32(a,uint32(l4)+36)=bb
j=K
c:m.G0=r+16
return j
m:an=int32(*_u8(a,uint32(O)+uint32(_consts[182])))
e=an
goto n
a:return 0
g:G=0
V=z
W=q
X=U
goto p
d:switch k-43{case 0:goto D
default:case 2:goto E
}
aw= *_i32(a,uint32(b)+48)
ax=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,k,12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto F
}
R= -216
G:S=q
T=R
goto o
D: *_i32(a,uint32(l7))=2
U=1
goto g
E: *_i32(a,uint32(l7))=2
U= -1
goto g
F:R=0
goto G
q:v=k
C=G
d=z
n=l2
goto f
H:v=i
C=B
d=A
n=l
goto f
e:aF= *_i32(a,uint32(l7))
if aF!=0{goto I
}
aJ= *_i32(a,uint32(b)+48)
aK=m.T0[aJ].(func(*base.Module,int32,int32)int32)(m,i,12)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto J
}
ac= -216
K:B=ac
H=u
h:if uint32(A)<uint32(l2){t=B
l=A
u=H
goto r
}
goto H
s:Z=e
goto t
u:aa=t
goto v
w:ab=aa
goto x
I:if 127<uint32(i){goto L
}
aG= *_i32(a,uint32(b)+48)
aH=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,i,4)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{B=t
H=u+1
goto h
}
L: *_i32(a,uint32(l7))=0
B= -215
H=u
goto h
J:ac=t
goto K
y:c=n
f=C
g=d
h=0
goto b
z:c=n
f=0
g=d
h=w
goto b
A:if uint32(l2)<=uint32(d){goto M
}
aM= *_i32(a,uint32(b)+20)
ad=m.T0[aM].(func(*base.Module,int32,int32)int32)(m,d,l2)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b))
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
ae=aP+d
if 127<uint32(ad){goto N
}
aR= *_i32(a,uint32(b)+48)
aS=m.T0[aR].(func(*base.Module,int32,int32)int32)(m,ad,4)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto O
}
*_i32(a,uint32(r)+12)=d
I=Fn36153(m,r+12,l2,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if I<0{goto P
}
if v==45{goto Q
}
af=I
R: *_i32(a,uint32(l6))=af
ag=1
x= *_i32(a,uint32(r)+12)
if uint32(l2)<=uint32(x){c=l2
f=D
g=x
h=ag
goto b
}
aV= *_i32(a,uint32(b)+20)
J=m.T0[aV].(func(*base.Module,int32,int32)int32)(m,x,l2)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=base.B2i32(J==e)
if J==e{goto S
}
ah= -215
T:if J==e{goto U
}
ai=l2
V:aY= *_i32(a,uint32(b))
aZ=m.T0[aY].(func(*base.Module,int32)int32)(m,x)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
c=ai
f=ah
g=aZ+x
h=ag
goto b
M:c=n
f= -216
g=d
h=w
goto b
N:c=l2
f=D
g=ae
h=w
goto b
O:c=l2
f=D
g=ae
h=w
goto b
P:j= -200
goto c
Q:af=0-I
goto R
S:ah=0
goto T
U:ai=n
goto V
i: *_i32(a,uint32(l3))=c
*_i32(a,uint32(l1))=g
j=h
goto c
j: *_i32(a,uint32(l5))=al*X
goto i
W:al=0
goto j
k:bc= *_i32(a,uint32(l7))
if bc==2{K= -215
E=ak
goto B
}
goto W
X: *_i32(a,uint32(l5))=0
ak=E
goto k
C:a1= *_i32(a,uint32(l7))
if a1==0{goto i
}
if uint32(c)<=uint32(E){goto X
}
y=0
o=E
Y:a2= *_i32(a,uint32(b)+20)
F=m.T0[a2].(func(*base.Module,int32,int32)int32)(m,o,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b))
a5=m.T0[a4].(func(*base.Module,int32)int32)(m,o)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if 127<uint32(F){p=y
N=o
goto l
}
a7= *_i32(a,uint32(b)+48)
a8=m.T0[a7].(func(*base.Module,int32,int32)int32)(m,F,4)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{p=y
N=o
goto l
}
ba=base.I32_div_u_s(-2147483601-F,int32(10))
if ba<y{goto Z
}
aj=y*10+F-48
L=o+a5
if uint32(L)<uint32(c){y=aj
o=L
goto Y
}
p=aj
N=L
l: *_i32(a,uint32(l5))=p
if p<0{goto aa
}
if p!=0{al=p
goto j
}
ak=N
goto k
Z: *_i32(a,uint32(l5))= -1
j= -200
goto c
aa:j= -200
goto c
}
func Fn37473(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int64{a:=m.M
var h,u,v,i,j,w,x,y,k,l,n,z,o,p,q,f int64
var A,B,C,r,D,E,F,d,e,s,G,H,I,J,K,L int64
var N,O,P,Q,R,S,T,c,b int64
var U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
var aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,t,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,g,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,bb int32
h=0
U=m.G0
V=m.G4
if U-V<65536{goto g
}
W=m.G0
m.G0=W-32
switch l3{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
case 7:goto o
case 8:goto p
case 9:goto q
case 10:goto r
case 11:goto s
case 12:goto t
case 13:goto u
case 14:goto v
case 15:goto w
default:case 17:goto x
case 18:c=h
goto d
case 19:goto y
}
if l0!=0{goto z
}
c:c= -1
d:b=c
a:bb=m.G0
m.G0=bb+32
return b
g:base.Wasm_trap_unreachable()
for{}
s:a8= *_i32(a,uint32(l0)+168)
a9= *_i32(a,uint32(a8)+48)
T=m.T0[a9].(func(*base.Module,int32,int32,int64)int64)(m,l0,l1,l2)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
b=T
goto a
u:a4= *_i32(a,uint32(l0)+164)
a5= *_i32(a,uint32(l0)+168)
a6= *_i32(a,uint32(a5)+44)
S=m.T0[a6].(func(*base.Module,int32,int32)int64)(m,l0,a4)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
b=S
goto a
o:R= *_i64(a,uint32(l0)+152)
b=R
goto a
v:Q= *_i64(a,uint32(l0)+16)
b=Q
goto a
k:if uint64(l2)<64{c= -1
goto d
}
g=l0+120
a1= *_i32(a,uint32(g))
if a1!=0{goto A
}
H= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(l1)+56)=H
I= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l1)+48)=I
J= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l1)+40)=J
K= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l1)+32)=K
L= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l1)+24)=L
N= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l1)+16)=N
O= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l1)+8)=O
P= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1))=P
b=64
goto a
t:if uint64(l2)<=15{goto B
}
if l1==0{goto c
}
aV= *_i32(a,uint32(l0)+164)
G= *_i64(a,uint32(l1))
aW= *_i32(a,uint32(l1)+8)
aX= *_i32(a,uint32(l0)+168)
aY= *_i32(a,uint32(aX)+32)
aZ=m.T0[aY].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,aV,G,aW)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
b=base.I64_extend_i32_u(aZ)-1
goto a
n:C= *_i64(a,uint32(l0)+152)
r= *_i64(a,uint32(l0)+144)
if uint64(l2)<16{goto e
}
if l1==0{goto C
}
aP= *_i32(a,uint32(l1)+8)
switch aP{case 0:goto D
case 1:goto E
case 2:goto F
default:}
e:Fn37398(m,l0,18,0)
a=m.M
C:e= -1
G:if e<0{c= -1
goto d
}
s= *_i64(a,uint32(l0)+136)
if uint64(s^9223372036854775807)<uint64(e){goto H
}
*_i64(a,uint32(l0)+152)=e
aQ= *_i32(a,uint32(l0)+28)
aR= *_i32(a,uint32(l0)+168)
aS= *_i32(a,uint32(aR)+32)
aT=m.T0[aS].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,aQ,e+s,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
b=base.I64_extend_i32_u(aT)-1
goto a
r:aL= *_i32(a,uint32(l0)+168)
aM= *_i32(a,uint32(aL)+28)
m.T0[aM].(func(*base.Module,int32))(m,l0)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
t=0
*_i32(a,uint32(l0)+164)=t
aO= *_i32(a,uint32(l0)+160)
Fn38023(m,aO)
a=m.M
*_i32(a,uint32(l0)+160)=t
b=0
goto a
w:aI= *_i32(a,uint32(l0)+168)
aJ= *_i32(a,uint32(aI)+24)
B=m.T0[aJ].(func(*base.Module,int32)int64)(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
b=B
goto a
i:n= *_i64(a,uint32(l0)+144)
if n!=0{goto I
}
q=l2
J:aE= *_i32(a,uint32(l0)+168)
aF= *_i32(a,uint32(aE)+20)
f=m.T0[aF].(func(*base.Module,int32,int32,int64)int64)(m,l0,l1,q)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if f<0{goto K
}
A= *_i64(a,uint32(l0)+152)
*_i64(a,uint32(l0)+152)=A+f
b=f
goto a
h:au= *_i32(a,uint32(l0)+24)
if au!=0{goto L
}
M:k= *_i64(a,uint32(l0)+136)
if k!=0{goto N
}
O:l=0
*_i64(a,uint32(l0)+152)=l
b=l
goto a
y:if uint64(l2)<=23{goto P
}
w= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l1)+16)=w
x= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(l1)+8)=x
y= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(l1))=y
b=24
goto a
m:ao= *_i32(a,uint32(l0)+24)
Fn38023(m,ao)
a=m.M
ap= *_i32(a,uint32(l0)+160)
Fn38023(m,ap)
a=m.M
aq= *_i32(a,uint32(l0)+28)
if aq!=0{goto Q
}
R:Fn38023(m,l0)
a=m.M
b=0
goto a
l:if 8<=uint64(l2){goto S
}
j= -1
T:b=j
goto a
q:ai= *_i32(a,uint32(l0)+168)
aj= *_i32(a,uint32(ai)+4)
i=m.T0[aj].(func(*base.Module,int32)int64)(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(l0)+164)=0
if i!=0{c=i
goto d
}
al= *_i32(a,uint32(l0)+160)
Fn38023(m,al)
a=m.M
*_i32(a,uint32(l0)+160)=0
b=0
goto a
j:ae= *_i32(a,uint32(l0)+24)
if ae==0{c=h
goto d
}
af= *_i32(a,uint32(l0)+168)
ag= *_i32(a,uint32(af))
m.T0[ag].(func(*base.Module,int32))(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
*_i32(a,uint32(l0)+28)=0
b=0
goto a
x:ab= *_i32(a,uint32(l0)+24)
if ab==0{goto U
}
ac= *_i32(a,uint32(l0)+168)
ad= *_i32(a,uint32(ac)+12)
v=m.T0[ad].(func(*base.Module,int32,int64)int64)(m,l0,l2)
a=m.M
b=v
goto a
p:X= *_i32(a,uint32(l0)+24)
if X==0{goto V
}
Y= *_i32(a,uint32(l0)+168)
Z= *_i32(a,uint32(Y)+8)
u=m.T0[Z].(func(*base.Module,int32)int64)(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
b=u
goto a
V:if l0!=0{goto W
}
X:goto c
W: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=20
goto X
b:return 0
U:if l0!=0{goto Y
}
Z:goto c
Y: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=20
goto Z
S:am= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=am
an= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=an
j=8
goto T
Q:ar= *_i32(a,uint32(l0)+168)
as= *_i32(a,uint32(ar))
m.T0[as].(func(*base.Module,int32))(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
goto R
P:if l0!=0{goto aa
}
ab:goto c
aa: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto ab
L:av= *_i32(a,uint32(l0)+168)
aw= *_i32(a,uint32(av)+16)
ax=m.T0[aw].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax==0{goto c
}
goto M
N:az= *_i32(a,uint32(l0)+28)
aA= *_i32(a,uint32(l0)+168)
aB= *_i32(a,uint32(aA)+32)
aC=m.T0[aB].(func(*base.Module,int32,int32,int64,int32)int32)(m,l0,az,k,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC==0{goto c
}
goto O
I:z= *_i64(a,uint32(l0)+152)
o=n-z
if uint64(o)<uint64(l2){goto ac
}
p=l2
ad:q=p
goto J
ac:p=o
goto ad
K:aH= *(*int32)(unsafe.Add(a,_consts[44]))
if l0!=0{goto ae
}
af:b= -1
goto a
ae: *_i32(a,uint32(l0)+4)=aH
*_i32(a,uint32(l0))=5
goto af
f:if d<0{goto e
}
if uint64(d)<=uint64(r){e=d
goto G
}
goto e
D:F= *_i64(a,uint32(l1))
d=F
goto f
F:E= *_i64(a,uint32(l1))
d=E+r
goto f
E:D= *_i64(a,uint32(l1))
d=D+C
goto f
H:if l0!=0{goto ag
}
ah:b= -1
goto a
ag: *_i32(a,uint32(l0)+4)=61
*_i32(a,uint32(l0))=4
goto ah
B:if l0!=0{goto ai
}
aj:goto c
ai: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=18
goto aj
A:a2= *_i32(a,uint32(g))
a3= *_i32(a,uint32(g)+4)
if l0!=0{goto ak
}
al:b= -1
goto a
ak: *_i32(a,uint32(l0)+4)=a3
*_i32(a,uint32(l0))=a2
goto al
z: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=28
goto c
}
func Fn37701(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var af,d,c,l,f,q,ag,r,ah,s,t,u,v,w,x,y int32
var z,A,n,b,ai,B,aj,ak,al,C,am,an,D,E,F,G int32
var H,ao,ap,aq,I,ar,as,J,at,K,L,N,au,O,g,av int32
var aw,P,e,ax,h,j,Q,R,S,ay,T,U,az,aA,aB,V int32
var aC,aD,W,X,Y,Z,i,o,aa,aE,ab,aF,aG,ac,aH,aI int32
var p,ad,k,ae,aJ int64
af=m.G0
d=af-128
m.G0=d
c=d+32
l= *_i32(a,uint32(l0)+8)
f=l&31
if 9<uint32(f){goto c
}
if l&2147483616!=0{goto c
}
*_i32(a,uint32(c)+20)=2
*_i64(a,uint32(c)+12)=3
*_i64(a,uint32(c)+4)=0
q=1
ag=int32(*_u8(a,uint32(f)+uint32(_consts[183])))
*_i32(a,uint32(c))=q<<(uint(ag)%32)
if uint32(f)<=3{goto f
}
if f==5{goto g
}
t=64
h:if f==4{goto i
}
u=t
j:v=2
w=0
x=u
y=20
k: *_i32(a,uint32(c)+32)=y
*_i32(a,uint32(c)+24)=v
*_i32(a,uint32(c)+36)=w
*_i32(a,uint32(c)+28)=x
if-32<l&-32{goto c
}
*_i32(a,uint32(c)+32)=20
*_i32(a,uint32(c)+24)=2
switch f-3{case 0,2:z=192
A=0
goto l
default:}
z=273
A=512
l: *_i32(a,uint32(c)+36)=A
*_i32(a,uint32(c)+28)=z
c:p=0
*_i64(a,uint32(l0)+16)=p
*_i64(a,uint32(l0)+32)=p
*_i64(a,uint32(d)+24)=p
*_i64(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=0
n=int32(*_u16(a,uint32(l0)+104))
if n==14{goto m
}
ad=33
n: *_i64(a,uint32(d))=ad
b=l0+16
ai=int32(*_u8(a,uint32(l0)+4))
*_i32(a,uint32(d)+8)=d+32
if ai==1{goto o
}
if n==14{goto p
}
U=Fn37547(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if U!=0{goto q
}
aA= *_i32(a,uint32(b)+36)
aB= *_i32(a,uint32(b)+32)
V=Fn37693(m,aA,aB,-1,8)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if V!=0{goto r
}
W= *_i32(a,uint32(b)+36)
X=1
*_u8(a,uint32(W)+59)=uint8(X)
*_u8(a,uint32(W)+56)=uint8(X)
Y=0
s:Z=Y
t:i=Z
d:if i!=0{goto u
}
aF=int32(*_u8(a,uint32(l2)))
if aF&16==0{goto b
}
aG=int32(*_u16(a,uint32(l2)+18))
ac=6
if aG&ac!=ac{goto b
}
aH=int32(*_u8(a,uint32(l2)+16))
if aH&6!=0{goto b
}
aI=int32(*_u8(a,uint32(l1)))
if aI&4==0{goto b
}
aJ= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+128)=aJ
e:m.G0=d+128
return base.B2i32(i==0)
f:if uint32(f)<2{goto v
}
r=273
w:ah=int32(*_u8(a,uint32(f)+uint32(_consts[184])))
if f!=0{goto x
}
s=3
y:v=q
w=ah
x=r
y=s
goto k
v:r=128
goto w
x:s=4
goto y
g:t=32
goto h
i:u=16
goto j
m:ad=4611686018427387905
goto n
o:if n==14{goto z
}
H=Fn37547(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if H!=0{goto A
}
ap= *_i32(a,uint32(b)+36)
aq= *_i32(a,uint32(b)+32)
I=Fn37657(m,ap,aq,d,4)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if I!=0{goto B
}
J= *_i32(a,uint32(b)+36)
at=1
*_u8(a,uint32(J)+60)=uint8(at)
*_i32(a,uint32(J)+56)=16843009
K=0
C:L=K
D:i=L
goto d
z:B=Fn37547(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if B!=0{goto E
}
ak= *_i32(a,uint32(b)+36)
al= *_i32(a,uint32(b)+32)
C=Fn37584(m,ak,al,d+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if C!=0{goto F
}
D= *_i32(a,uint32(b)+36)
E=1
*_u8(a,uint32(D)+59)=uint8(E)
*_u8(a,uint32(D)+56)=uint8(E)
F=0
G:G=F
H:i=G
goto d
a:return 0
E:G=B
goto H
F:Fn37549(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
F=C
goto G
A:L=H
goto D
B:Fn37549(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
K=I
goto C
p:N=Fn37547(m,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if N!=0{goto I
}
O= *_i32(a,uint32(b)+32)
g= *_i32(a,uint32(b)+36)
av= *_i32(a,uint32(g)+16)
if av!=23743{goto J
}
K: *_i32(a,uint32(g)+16)=23743
P= *_i32(a,uint32(g))
if P!=0{goto L
}
e=Fn37541(m,184,O)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if e==0{goto M
}
*_i32(a,uint32(g)+36)=23744
*_i32(a,uint32(g)+24)=23745
*_i32(a,uint32(g)+20)=23746
*_i32(a,uint32(g))=e
*_i64(a,uint32(e)+8)= -1
*_i64(a,uint32(e)+80)=32768
k=0
*_i64(a,uint32(e)+16)=k
*_i64(a,uint32(e))=k
*_i64(a,uint32(e)+24)=k
*_i64(a,uint32(e)+32)=k
*_i64(a,uint32(e)+40)=k
h=e
N:j=0
*_u8(a,uint32(h)+52)=uint8(j)
*_i32(a,uint32(h)+48)=j
*_i32(a,uint32(h)+96)=j
ae=0
*_i64(a,uint32(h)+88)=ae
*_i32(a,uint32(h)+56)=j
*_i64(a,uint32(h)+64)=ae
Q= *_i32(a,uint32(b)+36)
R=1
*_u8(a,uint32(Q)+56)=uint8(R)
*_u8(a,uint32(Q)+59)=uint8(R)
*_i64(a,uint32(h)+72)= -1
S=j
O:T=S
P:i=T
goto d
M:Fn37549(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
T=5
goto P
I:S=N
goto O
J:Fn37545(m,g,O)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto K
L:h=P
goto N
q:Z=U
goto t
r:Fn37549(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Y=V
goto s
u:o= *_i32(a,uint32(l0))
aa=i-3
if uint32(aa)<=6{goto Q
}
ab=20
R:if o!=0{goto S
}
T:goto e
Q:aE=int32(*_u8(a,uint32(aa)+uint32(_consts[185])))
ab=aE
goto R
S: *_i32(a,uint32(o)+4)=0
*_i32(a,uint32(o))=ab
goto T
b: *_i64(a,uint32(l0)+128)= -1
goto e
}
func Fn37731(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var Q,aB,h,q,c,aC,d,aD,i,r,b,e,s,t,u,v int32
var aE,R,l,S,T,U,V,W,aF,aG,w,X,x,Y,f,y int32
var z,A,B,C,aH,Z,n,aa,ab,ac,ad,ae,aI,aJ,D,af int32
var E,ag,g,F,G,H,I,J,aK,ah,o,ai,aj,ak,al,am int32
var aL,aM,K,an,k,aN,p,L,ao,aO,ap,N,O,aq,ar,as int32
var at,j,P,au,aP,av,aQ,aw,aR,ax,aS,ay,aT,aU,az,aA int32
Q=0
aB=m.G0
h=aB-4112
m.G0=h
if l0<Q{goto e
}
q=0
*_i32(a,uint32(h)+12)=q
if l3!=0{goto f
}
c=h+12
g:aC= *_i32(a,uint32(c))
if l2!=0{goto h
}
d=h+12
i:aD= *_i32(a,uint32(d))
if l1!=0{goto j
}
i=h+12
k:r= *_i32(a,uint32(i))
b=h-((aC+(aD+r))<<3+15)&-16
m.G0=b
if r!=0{goto l
}
x=q
m:Y= *_i32(a,uint32(d))
if Y!=0{goto n
}
E=x
o:ag= *_i32(a,uint32(c))
if ag!=0{goto p
}
k=E
q:aN=Fn37779(m,b,k,l4)
a=m.M
if 0<=aN{goto r
}
s:az= -1
t:aA=az
u:m.G0=h+4112
return aA
e: *(*int32)(unsafe.Add(a,_consts[44]))=28
aA= -1
goto u
f:c=l3
goto g
h:d=l2
goto i
j:i=l1
goto k
l:e=q
s=Q
v:t= *_i32(a,uint32(i+4+s<<2))
if t<l0{goto w
}
w=e
x:X=s+1
if X!=r{e=w
s=X
goto v
}
x=w
goto m
w:if e==0{goto y
}
u=b
v=0
z:aE= *_i32(a,uint32(u))
if aE==t{l=v
goto a
}
R=v+1
if e!=R{u=u+8
v=R
goto z
}
S=e
A:T=b+e<<3
*_i32(a,uint32(T)+4)=0
*_i32(a,uint32(T))=t
U=e+1
V=S
B:W=b+V<<3
aF=int32(*_u16(a,uint32(W)+4))
aG=aF|1
*_u16(a,uint32(W)+4)=uint16(aG)
w=U
goto x
a:if e!=l{U=e
V=l
goto B
}
S=l
goto A
y:l=0
goto a
n:f=x
y=0
C:z= *_i32(a,uint32(d+4+y<<2))
if z<l0{goto D
}
D=f
E:af=y+1
if af!=Y{f=D
y=af
goto C
}
E=D
goto o
D:A=0
if f==A{n=A
goto b
}
B=b
C=A
F:aH= *_i32(a,uint32(B))
if aH==z{n=C
goto b
}
Z=C+1
if f!=Z{B=B+8
C=Z
goto F
}
aa=f
G:ab=b+f<<3
*_i32(a,uint32(ab)+4)=0
*_i32(a,uint32(ab))=z
ac=f+1
ad=aa
H:ae=b+ad<<3
aI=int32(*_u16(a,uint32(ae)+4))
aJ=aI|2
*_u16(a,uint32(ae)+4)=uint16(aJ)
D=ac
goto E
b:if f!=n{ac=f
ad=n
goto H
}
aa=n
goto G
p:g=E
F=0
I:G= *_i32(a,uint32(c+4+F<<2))
if G<l0{goto J
}
K=g
K:an=F+1
if an!=ag{g=K
F=an
goto I
}
k=K
goto q
J:H=0
if g==H{o=H
goto c
}
I=b
J=H
L:aK= *_i32(a,uint32(I))
if aK==G{o=J
goto c
}
ah=J+1
if g!=ah{I=I+8
J=ah
goto L
}
ai=g
M:aj=b+g<<3
*_i32(a,uint32(aj)+4)=0
*_i32(a,uint32(aj))=G
ak=g+1
al=ai
N:am=b+al<<3
aL=int32(*_u16(a,uint32(am)+4))
aM=aL|512
*_u16(a,uint32(am)+4)=uint16(aM)
K=ak
goto K
c:if g!=o{ak=g
al=o
goto N
}
ai=o
goto M
d:aT= *_i32(a,uint32(d))
aU= *_i32(a,uint32(i))
az=ay+(aT+aU)
goto t
O:N=0
*_i32(a,uint32(i))=N
*_i32(a,uint32(d))=N
*_i32(a,uint32(c))=N
O=h+16
if l3!=0{goto P
}
aq=O
Q:if l2!=0{goto R
}
ar=O
S:if l1!=0{goto T
}
as=O
U:at=k
j=b
V:P=int32(*_u16(a,uint32(j+6)))
if P&1!=0{goto W
}
X:if P&2!=0{goto Y
}
Z:if P&512!=0{goto aa
}
ab:ax=at-1
if ax!=0{at=ax
j=j+8
goto V
}
aS= *_i32(a,uint32(c))
ay=aS
goto d
r:if k==0{p=0
*_i32(a,uint32(i))=p
*_i32(a,uint32(d))=p
*_i32(a,uint32(c))=p
ay=p
goto d
}
L=b+6
ao=k
ac:aO=int32(*_u8(a,uint32(L)+1))
if aO&64!=0{*(*int32)(unsafe.Add(a,_consts[44]))=8
goto s
}
ap=ao-1
if ap!=0{L=L+8
ao=ap
goto ac
}
goto O
P:aq=l3+4
goto Q
R:ar=l2+4
goto S
T:as=l1+4
goto U
W:au= *_i32(a,uint32(i))
*_i32(a,uint32(i))=au+1
aP= *_i32(a,uint32(j))
*_i32(a,uint32(as+au<<2))=aP
goto X
Y:av= *_i32(a,uint32(d))
*_i32(a,uint32(d))=av+1
aQ= *_i32(a,uint32(j))
*_i32(a,uint32(ar+av<<2))=aQ
goto Z
aa:aw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aw+1
aR= *_i32(a,uint32(j))
*_i32(a,uint32(aq+aw<<2))=aR
goto ab
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
