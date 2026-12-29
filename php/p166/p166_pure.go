//go:build !arm64 && !amd64

package p166
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p165"
"math"
"unsafe"
)
func Fn498(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,V,W,X,Y,h,Z,z,aa,g,i,j,A,B,C int32
var ab,p,ac,c,ad,D,ae,E,F,af,d,G,ag,k,ah,ai int32
var H,aj,q,ak,al,am,r,an,I,ao,s,ap,J,K,aq,e int32
var L,ar,l,as,at,N,au,t,av,aw,ax,u,n,ay,az,aA int32
var aB,aC,aD,O,v,w,aE,x,y,aF,aG,P,aH,Q,R,aI int32
var f,S,aJ,o,aK,aL,T,aM int32
U=m.G0
b=U-16
m.G0=b
V= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+12
*_i32(a,uint32(b))=b+8
W=Fn11538(m,V,8635180,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto b
}
*_i32(a,uint32(l1)+8)=2
Y= *_i32(a,uint32(b)+12)
h=Fn11462(m,Y+1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
z= *_i32(a,uint32(b)+12)
aa= *_i32(a,uint32(b)+8)
g=aa
i=h
j=0
d:A=int32(*_u8(a,uint32(g)))
switch A{case 0:goto f
default:case 10,13:goto g
}
*_u8(a,uint32(i))=uint8(A)
B=1
g=g+B
i=i+B
goto d
b:m.G0=b+16
return
a:return
c:Fn18570(m,x)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if h!=0{goto h
}
i:if y!=0{goto j
}
P=Fn17917(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if P==0{goto b
}
Q= *(*int32)(unsafe.Add(a,_consts[0]))
if Q==0{goto k
}
f=Q
l:S=P
m:aJ= *_i32(a,uint32(f)+64)
o=base.I32_rem_s(aJ+1,int32(16))
*_i32(a,uint32(f)+64)=o
aK= *_i32(a,uint32(f)+68)
if aK==o{goto n
}
o: *_i32(a,uint32(f+o<<2))=S
T=Fn17917(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if T!=0{S=T
goto m
}
goto b
p:if z==j{goto q
}
c=Fn19952(m,h,z-j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if c==0{goto r
}
al= *_i32(a,uint32(c))
am= *_i32(a,uint32(al))
r=Fn20002(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if r==0{goto s
}
aw= *_i32(a,uint32(c)+12)
ax= *_i32(a,uint32(c))
u=0
n=Fn17983(m,r,u,u,u)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if n==0{O= -1
goto t
}
az=Fn17551(m,24126992,c+4,aw,ax,n)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(n)+12)
Fn18622(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17985(m,n)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
O=az
t:v=r
w=base.B2i32(0<O)
e:Fn17173(m,c)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
x=v
y=w
goto c
f:ab=0
*_u8(a,uint32(i))=uint8(ab)
goto p
g:C=1
g=g+C
j=j+C
goto d
q:p=0
Fn10898(m,p,2,9324286,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
x=p
y=0
goto c
r:D=Fn17917(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if D!=0{goto u
}
v:q=0
Fn10898(m,q,2,9324300,q)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
x=q
y=0
goto c
u:E= *(*int32)(unsafe.Add(a,_consts[0]))
if E==0{goto w
}
d=E
x:G=D
y:ag= *_i32(a,uint32(d)+64)
k=base.I32_rem_s(ag+1,int32(16))
*_i32(a,uint32(d)+64)=k
ah= *_i32(a,uint32(d)+68)
if ah==k{goto z
}
A: *_i32(a,uint32(d+k<<2))=G
H=Fn17917(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if H!=0{G=H
goto y
}
goto v
w:F=Fn11492(m,1,72)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=F
d=F
goto x
z:ai=base.I32_rem_s(base.I32_extend8_s(k+1),int32(16))
*_i32(a,uint32(d)+68)=ai
goto A
s:I=Fn17917(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if I==0{goto B
}
J= *(*int32)(unsafe.Add(a,_consts[0]))
if J==0{goto C
}
e=J
D:L=I
E:ar= *_i32(a,uint32(e)+64)
l=base.I32_rem_s(ar+1,int32(16))
*_i32(a,uint32(e)+64)=l
as= *_i32(a,uint32(e)+68)
if as==l{goto F
}
G: *_i32(a,uint32(e+l<<2))=L
N=Fn17917(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if N!=0{L=N
goto E
}
t=0
Fn10898(m,t,2,8417057,t)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
v=0
w=t
goto e
B:s=0
Fn10898(m,s,2,8417057,s)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
v=s
w=0
goto e
C:K=Fn11492(m,1,72)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=K
e=K
goto D
F:at=base.I32_rem_s(base.I32_extend8_s(l+1),int32(16))
*_i32(a,uint32(e)+68)=at
goto G
h:Fn11415(m,h)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto i
j: *_i32(a,uint32(l1)+8)=3
goto b
k:R=Fn11492(m,1,72)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[0]))=R
f=R
goto l
n:aL=base.I32_rem_s(base.I32_extend8_s(o+1),int32(16))
*_i32(a,uint32(f)+68)=aL
goto o
}
func Fn1587(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,f,am,O,c,h,v,i,P,w,x,y,Q,an,R,j int32
var ao,ap,b,aq,p,ar,as,at,S,au,av,aw,ax,T,ay,az int32
var aA,aB,aC,U,q,z,V,k,aD,aE,aF,aG,aH,aI,d,aJ int32
var r,aK,aL,aM,aN,aO,aP,W,aQ,aR,X,Y,A,s,g,B int32
var l,Z,C,D,E,aa,aS,ab,n,aT,t,ac,F,G,H,I int32
var J,ad,aU,ae,o,aV,aW,e,aX,u,aY,aZ,a0,a1,a2,a3 int32
var af,a4,a5,ag,ah int32
var a6,ai,K,a7,aj,L,a8,ak,N int64
_=aE
al=m.G0
f=al-16
m.G0=f
am= *_i32(a,uint32(l1)+4)
if am!=1{goto g
}
O= *_i32(a,uint32(l1)+44)
if O!=0{goto j
}
k:k= *_i32(a,uint32(l1)+36)
if k==0{goto h
}
aD= *_i32(a,uint32(k)+12)
if aD==0{goto l
}
aI= *(*int32)(unsafe.Add(a,_consts[1]))
d=m.T0[aI].(func(*base.Module,int32)int32)(m,24)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if d==0{goto h
}
r=Fn13305(m,l0,base.I64_extend_i32_u(l1))
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=int32(*_u8(a,uint32(r)+8))
if aL==1{goto m
}
a7= *_i64(a,uint32(r))
aj=a7+1
n: *_i64(a,uint32(r))=aj
L=0
*_i64(a,uint32(d))=L
*_i64(a,uint32(d)+16)=L
*_i64(a,uint32(d)+8)=L
*_i32(a,uint32(d)+4)=18
aM= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=d
*_i32(a,uint32(d))=aM
aN= *_i32(a,uint32(k)+8)
aO=Fn15578(m,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
*_i32(a,uint32(d)+8)=aO
W= *_i32(a,uint32(k)+12)
if W!=0{goto o
}
X=0
p: *_i32(a,uint32(d)+12)=X
h:Y= *_i32(a,uint32(l1)+44)
if Y==0{goto g
}
A=l1+48
s=Y
q:g= *_i32(a,uint32(s)+36)
if g==0{goto b
}
B= *_i32(a,uint32(g)+16)
l= *(*int32)(unsafe.Add(a,_consts[2]))
if B==l{goto b
}
if B&1!=0{goto r
}
Z=B
s:if Z==0{goto t
}
t=g
u:ac=A
v:F= *_i32(a,uint32(ac))
if F==0{goto w
}
G= *_i32(a,uint32(F)+12)
H= *_i32(a,uint32(t)+12)
if G==H{goto x
}
if G==0{goto y
}
if H==0{goto z
}
I=G
J=H
A:ad=int32(*_u8(a,uint32(I)))
aU=int32(*_u8(a,uint32(J)))
if ad!=aU{goto B
}
ae=1
if ad!=0{I=I+ae
J=J+ae
goto A
}
o=1
c:if o==0{ac=F
goto v
}
b:ah= *_i32(a,uint32(s)+24)
if ah!=0{s=ah
goto q
}
g:m.G0=f+16
return
j:c=O
C:h= *_i32(a,uint32(c)+36)
if h==0{goto d
}
v= *_i32(a,uint32(h)+16)
i= *(*int32)(unsafe.Add(a,_consts[2]))
if v==i{goto i
}
if v&1!=0{goto D
}
P=v
E:if P!=0{goto d
}
w= *_i32(a,uint32(h)+8)
if w==i{goto F
}
if w==0{goto G
}
if i==0{goto H
}
x=w
y=i
I:Q=int32(*_u8(a,uint32(x)))
an=int32(*_u8(a,uint32(y)))
if Q!=an{goto J
}
R=1
if Q!=0{x=x+R
y=y+R
goto I
}
j=1
e:if j==0{goto d
}
ao= *_i32(a,uint32(h)+16)
if ao!=0{goto i
}
*_i32(a,uint32(h)+16)=i
i:ap= *(*int32)(unsafe.Add(a,_consts[1]))
b=m.T0[ap].(func(*base.Module,int32)int32)(m,24)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if b==0{goto g
}
p=Fn13305(m,l0,base.I64_extend_i32_u(l1))
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(p)+8))
if as==1{goto K
}
a6= *_i64(a,uint32(p))
ai=a6+1
L: *_i64(a,uint32(p))=ai
K=0
*_i64(a,uint32(b))=K
*_i64(a,uint32(b)+16)=K
*_i64(a,uint32(b)+8)=K
*_i32(a,uint32(b)+4)=18
at= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l1)+48)=b
*_i32(a,uint32(b))=at
S=Fn449(m,c,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=int32(*_u8(a,uint32(f)))
if av!=0{goto M
}
aw=Fn15578(m,S)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
T=aw
N: *_i32(a,uint32(b)+8)=T
ay= *_i32(a,uint32(c)+36)
az= *_i32(a,uint32(ay)+12)
if az!=0{goto O
}
U=0
P: *_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=U
q= *_i32(a,uint32(c)+24)
z= *_i32(a,uint32(c)+28)
if z!=0{goto Q
}
*_i32(a,uint32(l1)+44)=q
R:if q==0{goto d
}
*_i32(a,uint32(q)+28)=z
d:V= *_i32(a,uint32(c)+24)
if V!=0{c=V
goto C
}
goto k
D:P=0
goto E
F:j=1
goto e
G:j=0
goto e
H:j=0
goto e
J:j=0
goto e
a:return
K: *_i32(a,uint32(p)+8)=4
ai=1
goto L
M:T=S
goto N
O:aA= *_i32(a,uint32(c)+8)
aB=Fn15578(m,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
U=aB
goto P
Q: *_i32(a,uint32(z)+24)=q
goto R
l: *_i32(a,uint32(f)+8)=13
*_i32(a,uint32(f))=k
aE=Fn13300(m,l0,base.I64_extend_i32_u(l1|1),f)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn15433(m,l1,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+36)=aG
goto h
m: *_i32(a,uint32(r)+8)=4
aj=1
goto n
o:aQ=Fn15578(m,W)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
X=aQ
goto p
w:aW= *(*int32)(unsafe.Add(a,_consts[1]))
e=m.T0[aW].(func(*base.Module,int32)int32)(m,24)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if e==0{goto b
}
u=Fn13305(m,l0,base.I64_extend_i32_u(l1))
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ=int32(*_u8(a,uint32(u)+8))
if aZ==1{goto S
}
a8= *_i64(a,uint32(u))
ak=a8+1
T: *_i64(a,uint32(u))=ak
N=0
*_i64(a,uint32(e))=N
*_i64(a,uint32(e)+16)=N
*_i64(a,uint32(e)+8)=N
*_i32(a,uint32(e)+4)=18
a0= *_i32(a,uint32(A))
*_i32(a,uint32(A))=e
*_i32(a,uint32(e))=a0
a1= *_i32(a,uint32(t)+8)
a2=Fn15578(m,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(e)+8)=a2
af= *_i32(a,uint32(t)+12)
if af!=0{goto U
}
ag=0
V: *_i32(a,uint32(e)+12)=ag
goto b
W:aV= *_i32(a,uint32(g)+16)
if aV!=0{goto b
}
*_i32(a,uint32(g)+16)=l
goto b
r:Z=0
goto s
t:C= *_i32(a,uint32(g)+8)
if C==l{goto X
}
if C==0{goto Y
}
if l==0{goto Z
}
D=C
E=l
aa:aa=int32(*_u8(a,uint32(D)))
aS=int32(*_u8(a,uint32(E)))
if aa!=aS{goto ab
}
ab=1
if aa!=0{D=D+ab
E=E+ab
goto aa
}
n=1
f:if n!=0{goto W
}
aT= *_i32(a,uint32(s)+36)
t=aT
goto u
X:n=1
goto f
Y:n=0
goto f
Z:n=0
goto f
ab:n=0
goto f
x:o=1
goto c
y:o=0
goto c
z:o=0
goto c
B:o=0
goto c
S: *_i32(a,uint32(u)+8)=4
ak=1
goto T
U:a4=Fn15578(m,af)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
ag=a4
goto V
}
func Fn2704(m*base.Module,l0 int32)int32{a:=m.M
var j,af,e,q,C,ag,g,ah,D,ai,E,F,G,aj,H,ak int32
var al,am,d,I,an,k,J,K,v,ao,c,L,ap,aq,N,ar int32
var r,w,as,at,O,P,Q,s,au,b,R,S,T,U,av,V int32
var W,aw,ax,ay,f,x,az,aA,t,y,z,l,aB,aC,X,A int32
var aD,h,Y,B,aE,aF,Z,aG,aH,aa,ab,ac,ad,u,n,aI int32
var ae int32
var o,i,p int64
j=0
af=m.G0
e=af-16
m.G0=e
q=e+4
*_i32(a,uint32(q))=j
C=Fn11479(m,j,1,4096,j)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if C!=0{goto g
}
H=j
h:Fn11415(m,H)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn2708(m,9063153,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=0
f:if d==0{goto i
}
k= *_i32(a,uint32(e)+4)
J=e+12
K=e+8
v=0
ao=m.G0
c=ao-48
m.G0=c
if d==v{r=v
goto d
}
o=0
*_i64(a,uint32(c)+40)=o
*_i64(a,uint32(c)+32)=o
*_i64(a,uint32(c)+24)=o
*_i64(a,uint32(c)+16)=o
*_i64(a,uint32(c)+8)=o
L=c+8
ap=Fn29852(m,d,k,L,L|4,c+16,c+20,c+24,0)
a=m.M
if ap!=0{r=v
goto d
}
if J!=0{goto j
}
k:N=1
if K==0{r=N
goto d
}
ar= *_i32(a,uint32(c)+12)
*_i32(a,uint32(K))=ar
r=N
d:m.G0=c+48
if r==0{goto l
}
O=12
P=e+O
Q=e+8
s=0
au=m.G0
b=au-192
m.G0=b
R=b+O
if R!=0{goto m
}
S=s
n:if S==0{f=s
goto b
}
T=0
*_i32(a,uint32(b)+148)=T
i=0
*_i64(a,uint32(b)+140)=i
*_i64(a,uint32(b)+132)=i
*_i64(a,uint32(b)+124)=i
*_i64(a,uint32(b)+116)=i
*_i64(a,uint32(b)+108)=i
*_i64(a,uint32(b)+100)=i
*_i32(a,uint32(b)+12)=4
*_i32(a,uint32(b)+96)=b+12
if d==T{f=s
goto b
}
p=0
*_i64(a,uint32(b)+184)=p
*_i64(a,uint32(b)+176)=p
*_i64(a,uint32(b)+168)=p
*_i64(a,uint32(b)+160)=p
*_i64(a,uint32(b)+152)=p
U=b+152
av=Fn29852(m,d,k,U,U|4,b+160,b+164,b+168,0)
a=m.M
if av!=0{f=s
goto b
}
V= *_i32(a,uint32(b)+152)
*_i32(a,uint32(b)+16)=V
W= *_i32(a,uint32(b)+156)
*_i32(a,uint32(b)+20)=W
if P!=0{goto o
}
p:if Q!=0{goto q
}
r:aw=Fn29853(m,d,k,b+96)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto s
}
ay= *_i32(a,uint32(b)+28)
f=ay
b:m.G0=b+192
if f==0{goto t
}
t=0
y= *_i32(a,uint32(e)+12)
if y<=t{u=t
goto e
}
z= *_i32(a,uint32(e)+8)
if z<=0{u=t
goto e
}
l=Fn2712(m,y,z)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if l==0{u=t
goto e
}
*_i32(a,uint32(l)+uint32(_consts[3]))=0
*_i32(a,uint32(l)+uint32(_consts[4]))=1
aC= *_i32(a,uint32(l)+uint32(_consts[5]))
X=f
A=j
u:aD= *_i32(a,uint32(aC+A<<2))
h=X
Y=y
B=aD
v:aE=int32(*_u8(a,uint32(h+3)))
aF=int32(*_u8(a,uint32(h)))
Z=1
aG=int32(*_u8(a,uint32(h+Z)))
aH=int32(*_u8(a,uint32(h+2)))
*_i32(a,uint32(B))=aE|((aF^-1)&254<<23|aG<<16|aH<<8)
aa=4
ab=h+aa
ac=Y-Z
if ac!=0{h=ab
Y=ac
B=B+aa
goto v
}
ad=A+1
if ad!=z{X=ab
A=ad
goto u
}
u=l
e:Fn38023(m,f)
a=m.M
n=u
c:Fn11415(m,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
ae=n
w:m.G0=e+16
return ae
x:if E!=0{d=g
goto f
}
Fn11415(m,g)
a=m.M
am=m.ExcPending
if am==0{d=0
goto f
}
a:return 0
g:g=C
y:ah= *_i32(a,uint32(q))
D=Fn2655(m,g+ah,4096,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
E= *_i32(a,uint32(q))
if D<=0{goto x
}
F=D+E
*_i32(a,uint32(q))=F
G=Fn11479(m,g,1,F+4096,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if G!=0{g=G
goto y
}
H=g
goto h
i:I=0
Fn2708(m,8702666,I)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ae=I
goto w
j:aq= *_i32(a,uint32(c)+8)
*_i32(a,uint32(J))=aq
goto k
l:w=Fn2705(m,d,k)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if w!=0{n=w
goto c
}
Fn2708(m,8702666,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
n=w
goto c
m:base.MemoryFill(m,R,int32(0),int32(84))
S=1
goto n
o: *_i32(a,uint32(P))=V
goto p
q: *_i32(a,uint32(Q))=W
goto r
s:f=0
goto b
t:x=Fn2705(m,d,k)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if x!=0{n=x
goto c
}
Fn2708(m,8669692,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
n=x
goto c
}
func Fn2881(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,N,O,b,q,r,c,s,d,t,u,v,P,w,Q,R int32
var S,h,x,T,U,i,V,W,y,z,l,A,j,B,n,X int32
var k,o,Y,Z,p,C,D,aa,e,E,f,F,ab,G,H,ac int32
var I,ad,J,ae,af,K,ag,g,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI int32
var aJ int64
L=m.G0
N=m.G4
if L-N<65536{goto b
}
O=m.G0
b=O-16
m.G0=b
aJ= *_i64(a,uint32(l1)+32)
q=118
r= *_i32(a,uint32(l1)+32)
c=int32(uint32(r)>>3)&127
if uint32(c)<uint32(q){goto c
}
s=246
d:d=s-c
t=3
u=d<<(uint(t)%32)
v=u+r
*_i32(a,uint32(l1)+32)=v
P= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=P+int32(uint32(d)>>29)+base.B2i32(uint32(v)<uint32(u))
*_i64(a,uint32(b)+8)=aJ
w=int32(*_u16(a,uint32(l1)+170))
Q=int32(uint32(w)>>2)
*_u8(a,uint32(b)+7)=uint8(Q)
R=int32(*_u8(a,uint32(l1)+168))
S=R<<(uint(t)%32)&56|w<<6|1
*_u8(a,uint32(b)+6)=uint8(S)
h=128-c
if uint32(h)<=uint32(d){goto e
}
l=0
A=c
f:j=l1+40
B=d-l
if B!=0{goto g
}
h:n= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=n+80
X= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=X+base.B2i32(4294967215<uint32(n))
k=int32(uint32(n)>>3)&127
if 118<=uint32(k){goto i
}
p=0
C=k
j:D=10-p
if D!=0{goto k
}
l:aa= *_i32(a,uint32(l1)+4)
e= *_i32(a,uint32(l1)+24)
E=31
f= *_i32(a,uint32(l1)+28)
F=992
*_i32(a,uint32(l1)+4)=aa+(e&E|f&F)
ab= *_i32(a,uint32(l1)+20)
G=65011712
H= -67108864
*_i32(a,uint32(l1)+20)=ab+int32(uint32(e&G|f&H)>>21)
ac= *_i32(a,uint32(l1)+16)
I=2031616
*_i32(a,uint32(l1)+16)=ac+int32(uint32(e&I|f&G)>>16)
ad= *_i32(a,uint32(l1)+12)
J=64512
*_i32(a,uint32(l1)+12)=ad+int32(uint32(e&J|f&I)>>10)
ae= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=ae+int32(uint32(e&F|f&J)>>5)
af= *_i32(a,uint32(l1))
K=af+base.I32_rotl(e&H|f&E,int32(6))
*_i32(a,uint32(l1))=K
*_u8(a,uint32(l0))=uint8(K)
ag= *_i32(a,uint32(l1))
g=8
ah=int32(uint32(ag)>>(uint(g)%32))
*_u8(a,uint32(l0)+1)=uint8(ah)
ai=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(ai)
aj=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(aj)
ak= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(ak)
al= *_i32(a,uint32(l1)+4)
am=int32(uint32(al)>>(uint(g)%32))
*_u8(a,uint32(l0)+5)=uint8(am)
an=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(an)
ao=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(ao)
ap= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(ap)
aq= *_i32(a,uint32(l1)+8)
ar=int32(uint32(aq)>>(uint(g)%32))
*_u8(a,uint32(l0)+9)=uint8(ar)
as=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(as)
at=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(at)
au= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(au)
av= *_i32(a,uint32(l1)+12)
aw=int32(uint32(av)>>(uint(g)%32))
*_u8(a,uint32(l0)+13)=uint8(aw)
ax=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(ax)
ay=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(ay)
az= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(az)
aA= *_i32(a,uint32(l1)+16)
aB=int32(uint32(aA)>>(uint(g)%32))
*_u8(a,uint32(l0)+17)=uint8(aB)
aC=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(aC)
aD=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(aD)
aE= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+20)=uint8(aE)
aF= *_i32(a,uint32(l1)+20)
aG=int32(uint32(aF)>>(uint(g)%32))
*_u8(a,uint32(l0)+21)=uint8(aG)
aH=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+22)=uint8(aH)
aI=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+23)=uint8(aI)
base.MemoryFill(m,l1,int32(0),int32(176))
m.G0=b+16
return
b:base.Wasm_trap_unreachable()
for{}
c:s=q
goto d
e:x=l1+40
if h!=0{goto m
}
n:T= *_i32(a,uint32(l1)+172)
m.T0[T].(func(*base.Module,int32,int32))(m,l1,x)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if uint32(c^255)<uint32(d){goto o
}
z=h
p:l=z
A=0
goto f
m:base.MemoryCopy(m,x+c,int32(21275440),h)
goto n
a:return
o:i=h
q:V= *_i32(a,uint32(l1)+172)
m.T0[V].(func(*base.Module,int32,int32))(m,l1,i+21275440)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y=i+128
if uint32(i+255)<uint32(d){i=y
goto q
}
z=y
goto p
g:base.MemoryCopy(m,A+j,l+21275440,B)
goto h
i:o=128-k
if o!=0{goto r
}
s:Y= *_i32(a,uint32(l1)+172)
m.T0[Y].(func(*base.Module,int32,int32))(m,l1,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
p=o
C=0
goto j
r:base.MemoryCopy(m,k+j,b+6,o)
goto s
k:base.MemoryCopy(m,C+j,b+6+p,D)
goto l
}
func Fn4178(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,L,N,b,O,P,Q,s,R,S,T,t,U,V,c,W int32
var X,Y,Z,aa,ab,ac,i,ad,u,ae,af,v,ag,w,x,ah int32
var ai,y,aj,ak,d,al,am,an,ao,ap,aq,ar,z,as,at,A int32
var au,h,av,j,k,l,aw,B,ax,C,n,ay,az,aA,aB,o int32
var p,q,aC,D,aD,E,r,F,aE,aF,aG,G,aH,aI,aJ,aK int32
var H,aL,I,J,e,aM int32
var f,g int64
K=m.G0
L=m.G4
if K-L<65536{goto e
}
N=m.G0
m.G0=N-32
if l1!=l2{goto f
}
J=l1
g:e=J
c:aM=m.G0
m.G0=aM+32
return e
e:base.Wasm_trap_unreachable()
for{}
f:b=l1
h:O=int32(*_u8(a,uint32(b)))
switch O{case 0:goto i
default:case 9,10,12,13,32:goto j
case 62:goto k
}
l:ao=int32(*_u8(a,uint32(l0)+120))
if ao&16==0{goto m
}
n:aq= *_i32(a,uint32(l0)+32)
ar= *_i32(a,uint32(l0)+40)
z=Fn4150(m,aq,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if z==0{goto o
}
at= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=at
A= *_i32(a,uint32(l0)+32)
au= *_i32(a,uint32(A)+28)
*_i32(a,uint32(au))=b
h=b+6
if uint32(l2)<uint32(h){goto p
}
j=9322431
k=b
l=5
q:aw=int32(*_u8(a,uint32(j)))
B=int32(*_u8(a,uint32(aw)+uint32(_consts[6])))
ax=int32(*_u8(a,uint32(k)))
C=int32(*_u8(a,uint32(ax)+uint32(_consts[6])))
if B!=C{goto r
}
n=1
if l!=0{j=j+n
k=k+n
l=l-n
goto q
}
r:if B==C{goto s
}
o=9254358
p=b
q=5
t:aC=int32(*_u8(a,uint32(o)))
D=int32(*_u8(a,uint32(aC)+uint32(_consts[6])))
aD=int32(*_u8(a,uint32(p)))
E=int32(*_u8(a,uint32(aD)+uint32(_consts[6])))
if D!=E{goto u
}
r=1
if q!=0{o=o+r
p=p+r
q=q-r
goto t
}
u:F= *_i32(a,uint32(l0)+32)
if base.B2i32(D==E)==0{G=F
goto d
}
aE= *_i32(a,uint32(F)+28)
*_i32(a,uint32(aE)+4)=h
*_i32(a,uint32(l0))=3108
aF= *_i32(a,uint32(l0)+32)
aG= *_i32(a,uint32(aF)+28)
*_i32(a,uint32(aG)+16)=21377768
e=h
goto c
v:J=l2
goto g
b:goto v
j:I=b+1
if I!=l2{b=I
goto h
}
goto b
i:Z=int32(*_u8(a,uint32(l0)+128))
if Z!=1{goto l
}
aa= *_i32(a,uint32(l0)+44)
ab= *_i32(a,uint32(l0)+80)
Fn3912(m,aa,ab,14)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i= *_i32(a,uint32(l0)+32)
ad= *_i32(a,uint32(i)+44)
u=ad|4
*_i32(a,uint32(i)+44)=u
ae=int32(*_u8(a,uint32(l0)+120))
if ae&16!=0{goto w
}
Fn4163(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
v= *_i32(a,uint32(l0)+32)
ag= *_i32(a,uint32(v)+44)
w=v
x=ag
x:if x&1!=0{goto y
}
y=w
z:aj= *_i32(a,uint32(l0)+12)
ak= *_i32(a,uint32(l0)+8)
d=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,l0,y,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l0)+32)=d
if d==0{goto A
}
g=0
*_i64(a,uint32(d)+40)=g
*_i64(a,uint32(d)+32)=g
*_i64(a,uint32(d)+24)=g
*_i64(a,uint32(d)+16)=g
*_i64(a,uint32(d)+8)=g
*_i64(a,uint32(d))=g
an= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=an
goto b
k: *_i32(a,uint32(l0))=3087
P=int32(*_u8(a,uint32(l0)+120))
if P&16==0{goto B
}
C:s= *_i32(a,uint32(l0)+32)
R=int32(*_u8(a,uint32(s)+44))
if R&1!=0{goto D
}
t=s
E:U= *_i32(a,uint32(l0)+12)
V= *_i32(a,uint32(l0)+8)
c=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,l0,t,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+32)=c
if c==0{goto F
}
f=0
*_i64(a,uint32(c)+40)=f
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
Y= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=Y
e=b+1
goto c
B:Fn4163(m,l0)
a=m.M
Q=m.ExcPending
if Q==0{goto C
}
a:return 0
D:Fn4164(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l0)+32)
t=T
goto E
F:X= *_i32(a,uint32(l0)+124)
if X!=0{goto b
}
*_i32(a,uint32(l0)+124)=1
goto b
w:w=i
x=u
goto x
y:Fn4164(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l0)+32)
y=ai
goto z
A:am= *_i32(a,uint32(l0)+124)
if am!=0{goto b
}
*_i32(a,uint32(l0)+124)=1
goto b
m:Fn4163(m,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto n
o: *_i32(a,uint32(l0)+124)=2
goto b
d:aH= *_i32(a,uint32(l0)+40)
Fn4151(m,G,z,aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l0)+44)
Fn3912(m,aJ,b,19)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l0))=3109
H= *_i32(a,uint32(l0)+32)
aL= *_i32(a,uint32(H)+44)
*_i32(a,uint32(H)+44)=aL|4
e=b
goto c
p:av=int32(*_u8(a,uint32(b)))
switch av-80{case 0,32:goto G
default:G=A
goto d
case 3,35:}
*_i32(a,uint32(l0))=3106
*_i32(a,uint32(l0)+52)=9254358
e=b
goto c
G: *_i32(a,uint32(l0))=3105
*_i32(a,uint32(l0)+52)=9322431
e=b
goto c
s:ay= *_i32(a,uint32(l0)+32)
az= *_i32(a,uint32(ay)+28)
*_i32(a,uint32(az)+4)=h
*_i32(a,uint32(l0))=3107
aA= *_i32(a,uint32(l0)+32)
aB= *_i32(a,uint32(aA)+28)
*_i32(a,uint32(aB)+16)=21377408
e=h
goto c
}
func Fn4296(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,b,j,N,O,P,t,Q,R,S,T,u,U,V,W,X int32
var Y,Z,aa,ab,v,ac,ad,ae,w,af,ag,ah,ai,aj,ak,al int32
var r,am,an,ao,ap,x,aq,ar,as,at,au,av,aw,ax,ay,az int32
var y,o,z,k,A,aA,B,C,D,E,aB,aC,e,l,n,p int32
var aD,F,G,H,d,q,aE,I,aF,s,aG,aH,J,aI,aJ,aK int32
var aL,aM,aN,K,aO,aP,aQ,aR,c int32
var f,g,aS,aT,aU,aV,aW,aX,h,i int64
_=au
L=m.G0
b=L-48
m.G0=b
j= *_i32(a,uint32(l1)+40)
N=int32(*_u8(a,uint32(l1)+44))
if N&1!=0{goto i
}
switch j-89{case 0:goto j
case 1,2,3,4,5,6,7,9,10,11,13,14,15,16,17,18,19,20,21,22,23,24,25,27,28,29,30,31,32,33,34,36,37,38,39,40,41,42,43,44,45,46,47,48,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,73,74,75,76,77,78,79,80,81,82,83,85,86,87,88,89,90,91,93,94,95,96,97,98:goto d
case 8:goto k
case 12:goto l
case 26,35,49,72,84,92,99:goto e
default:}
switch j-2{case 0:goto m
default:case 2:goto n
case 3:goto o
case 21,22,25:goto e
case 29:goto p
}
d:i=0
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
*_i32(a,uint32(b)+40)=31
K=Fn4268(m,l0,b,2)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if K==0{goto q
}
*_i32(a,uint32(l0)+48)=3184
aR= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aR)+132)=K
c=0
a:m.G0=b+48
return c
i:if uint32(j-31)<2{goto f
}
if j==101{goto f
}
if j!=181{goto r
}
O=Fn4311(m,l0,l1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c=O
goto a
r:u=1
Fn4265(m,l0,l1,u)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
c=u
goto a
f:f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
*_i32(a,uint32(b)+40)=31
t=Fn4268(m,l0,b,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if t==0{goto s
}
*_i32(a,uint32(l0)+48)=3184
T= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(T)+132)=t
c=0
goto a
b:return 0
s: *_i32(a,uint32(l0)+60)=2
R= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(R)+8)=0
S= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(S)+144)=3
c=1
goto a
m:g=0
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b))=g
aS= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(b)+40)=aS
aT= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(b)+32)=aT
aU= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=aU
aV= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=aV
aW= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=aW
aX= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=aX
e= *_i32(a,uint32(l1)+16)
l= *_i32(a,uint32(l1)+20)
if uint32(l)<=uint32(e){d=e
q=e
goto c
}
n=e
p=e
t:aD=int32(*_u8(a,uint32(n)))
F=aD-9
if 23<uint32(F){d=n
q=p
goto c
}
if int32(1)<<(uint(F)%32)&8388627==0{d=n
q=p
goto c
}
G=1
H=n+G
if H!=l{n=H
p=p+G
goto t
}
d=l
q=l
c: *_i32(a,uint32(l1)+16)=d
aE= *_i32(a,uint32(l1))
I=aE+(q-e)
*_i32(a,uint32(l1))=I
if d!=l{goto u
}
v:s=0
w: *_i32(a,uint32(l0)+60)=s
if s==0{goto x
}
y:aJ= *_i32(a,uint32(l0)+60)
if aJ==0{goto z
}
A:aK= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aK)+8)=0
aL= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aL)+144)=3
c=1
goto a
k:Fn4265(m,l0,l1,18)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
c=1
goto a
e:al= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(al)+128)
if r==0{goto B
}
Fn4265(m,l0,l1,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
ap= *_i32(a,uint32(l0)+16)
x=Fn3749(m,ap,r)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
*_i32(a,uint32(l0)+60)=x
if x!=0{goto C
}
au=Fn4311(m,l0,l1)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
aw= *_i32(a,uint32(l0)+60)
if aw!=0{goto D
}
y= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(y)+8)
if o==0{goto g
}
z= *_i32(a,uint32(y))
k=0
A=o
E:aA= *_i32(a,uint32(k+(z+o<<2)-4))
if r!=aA{goto F
}
C=0-k
if C!=0{goto G
}
H:E= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(E)+8)
*_i32(a,uint32(E)+8)=aB-1
g:c=1
goto a
j:ah=Fn4268(m,l0,l1,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==0{goto I
}
*_i32(a,uint32(l0)+48)=3192
c=1
goto a
p:v=Fn4268(m,l0,l1,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if v==0{goto J
}
w=1
*_u8(a,uint32(l0)+45)=uint8(w)
*_i32(a,uint32(l0)+48)=3184
af=0
*_u8(a,uint32(l0)+41)=uint8(af)
ag= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ag)+132)=v
c=w
goto a
l:aa=Fn4303(m,l0,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
c=aa
goto a
o:Fn4265(m,l0,l1,17)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
c=1
goto a
n:V=Fn4274(m,l0,l1,0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V==0{*_i32(a,uint32(l0)+60)=2
X= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(X)+8)=0
Y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(Y)+144)=3
c=1
goto a
}
c=1
goto a
J: *_i32(a,uint32(l0)+60)=2
ad= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ad)+8)=0
ae= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ae)+144)=3
c=1
goto a
I: *_i32(a,uint32(l0)+60)=2
aj= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aj)+8)=0
ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ak)+144)=3
c=1
goto a
B: *_i32(a,uint32(l0)+60)=1
am= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(am)+8)=0
an= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(an)+144)=3
c=1
goto a
C:ar= *_i32(a,uint32(l0)+60)
if ar==0{goto K
}
L:as= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(as)+8)=0
at= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(at)+144)=3
c=1
goto a
K: *_i32(a,uint32(l0)+60)=16
goto L
D:ax= *_i32(a,uint32(l0)+60)
if ax==0{goto M
}
N:ay= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ay)+8)=0
az= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(az)+144)=3
c=1
goto a
M: *_i32(a,uint32(l0)+60)=16
goto N
F:B=A-1
if B!=0{k=k-4
A=B
goto E
}
goto g
G:D=z+o<<2+k
base.MemoryCopy(m,D-4,D,C)
goto H
u:aF= *_i32(a,uint32(b)+16)
if aF!=d{*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+4)=I
goto v
}
h=0
*_i64(a,uint32(b)+40)=h
*_i64(a,uint32(b)+32)=h
*_i64(a,uint32(b)+24)=h
*_i64(a,uint32(b)+16)=h
*_i64(a,uint32(b)+8)=h
*_i64(a,uint32(b))=h
s=0
goto w
h:aM= *_i32(a,uint32(l1)+16)
aN= *_i32(a,uint32(l1)+20)
if aM!=aN{goto d
}
c=1
goto a
x:aG= *_i32(a,uint32(b)+16)
aH= *_i32(a,uint32(b)+20)
if aG==aH{goto h
}
J=Fn4272(m,l0,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
*_i32(a,uint32(l0)+60)=J
if J==0{goto h
}
goto y
z: *_i32(a,uint32(l0)+60)=16
goto A
q: *_i32(a,uint32(l0)+60)=2
aP= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aP)+8)=0
aQ= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aQ)+144)=3
c=1
goto a
}
func Fn4595(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{e:=m.M
var q,x,r,s,k,l,f,t,n,c,d,y,z,A,B,C int32
var F,i,h,j,u,v,G,D,H,g,E,b,a,o,w,p int32
q= *(*int32)(unsafe.Add(e,uint32(l0)))
x= *(*int32)(unsafe.Add(e,uint32(l1)))
r=q+x
if x==0{goto e
}
if l3==0{goto e
}
s=l2
k=q
j:l=k+1
f=int32(*(*uint8)(unsafe.Add(e,uint32(k))))
t=base.I32_extend8_s(f)
if 0<=t{goto k
}
n= -1
if f==128{b=n
a=l
goto a
}
if f==255{b=n
a=l
goto a
}
if uint32(r)<=uint32(l){b=n
a=l
goto a
}
c=k+2
d=int32(*(*uint8)(unsafe.Add(e,uint32(k)+1)))
y=d+95
z=255
A=d+ -64
if base.B2i32(93<uint32(y&z))&base.B2i32(63<=uint32(A&z))!=0{b=n
a=c
goto a
}
if uint32(d)<127{goto l
}
B= -98
m:C=f*157+d+B-25277
if uint32(C)<=13972{goto n
}
i=0
o:if 167<=uint32((t+6)&255){goto p
}
q:if uint32(y&255)<222{goto f
}
switch f-161{case 0:goto g
case 1:goto h
default:g=i
}
b:if g!=0{goto r
}
E= -1
s:b=E
a=c
a: *(*int32)(unsafe.Add(e,uint32(s)))=b
o=s+4
if uint32(r)<=uint32(a){w=o
p=a
goto i
}
if uint32(o)<uint32(l2+l3<<2){s=o
k=a
goto j
}
w=o
p=a
i: *(*int32)(unsafe.Add(e,uint32(l0)))=p
*(*int32)(unsafe.Add(e,uint32(l1)))=r-p
return(w-l2)>>2
e:w=l2
p=q
goto i
k:b=f
a=l
goto a
l:B= -64
goto m
n:F=int32(*(*uint16)(unsafe.Add(e,uint32(C<<1)+uint32(_consts[7]))))
i=F
goto o
t:H=int32(*(*uint16)(unsafe.Add(e,uint32(u)+uint32(_consts[8]))))
g=H+(h-v)
goto b
h:switch A{case 0:b=65340
a=c
goto a
case 1:goto u
case 2:goto v
case 3,4,5:g=i
goto b
case 6:goto w
case 7:goto x
default:}
switch d-204{case 0:goto y
default:g=i
goto b
case 2:goto z
}
g:switch d-194{case 0:goto A
case 1:goto B
case 2,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,34,35,36,37,38,39,40,41,42,43,44,45,46,47,50,51,52,53,54,55,56,57,58,59:g=i
goto b
case 3:goto C
case 33:goto D
case 48:goto E
case 49:goto F
case 60:goto G
default:}
switch d-69{case 0:b=8231
a=c
goto a
default:g=i
goto b
case 9:goto H
case 21:goto I
}
f:h=f<<8|d
if 64064<=uint32(h){goto J
}
if 36416<=uint32(h){goto K
}
if uint32(h-36351)<4294964033{goto d
}
j=2
c:u=j<<3
v=int32(*(*uint16)(unsafe.Add(e,uint32(u)+uint32(_consts[9]))))
if v&255!=64{goto t
}
G=int32(*(*uint16)(unsafe.Add(e,uint32(u)+uint32(_consts[8]))))
if 160<uint32(d){goto L
}
D= -64
M:g=G+(D+d+(f-int32(uint32(v)>>8))*157)
goto b
N:switch f-161{case 0:goto g
case 1:goto h
default:}
if f!=198{g=i
goto b
}
if uint32(d)<161{g=i
goto b
}
goto f
p:if 1<uint32((t+57)&255){goto N
}
goto q
d:j=5
goto c
J:if 65278<uint32(h){goto d
}
j=0
goto c
O:if uint32(h)<50849{goto d
}
if uint32(h)<50943{j=3
goto c
}
if uint32(h-51455)<=4294966848{goto d
}
j=4
goto c
K:if 41214<uint32(h){goto O
}
j=1
goto c
L:D= -98
goto M
G:b=65295
a=c
goto a
F:b=8857
a=c
goto a
E:b=8853
a=c
goto a
D:b=65374
a=c
goto a
C:b=717
a=c
goto a
B:b=65507
a=c
goto a
A:b=175
a=c
goto a
I:b=9588
a=c
goto a
H:b=65105
a=c
goto a
z:b=21317
a=c
goto a
y:b=21313
a=c
goto a
x:b=65505
a=c
goto a
w:b=65504
a=c
goto a
v:b=65128
a=c
goto a
u:b=8725
a=c
goto a
r:E=g
goto s
}
func Fn4628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var t,R,j,k,c,b,f,S,g,T,U,u,V,W,X,d int32
var aw,Y,ax,Z,G,v,l,w,aa,ab,H,ac,ad,ae,af,ag int32
var ah,x,y,ai,I,n,J,o,aj,K,ak,al,z,A,am,an int32
var ay,ao,az,ap,aA,B,aq,e,ar,p,as,L,N,aB,q,O int32
var C,D,P,Q,E,r,at,au,av,aC,aD,h,i,F,s int32
t= *_i32(a,uint32(l0))
R= *_i32(a,uint32(l1))
j=t+R
if R==0{goto l
}
if l3==0{goto m
}
k=l2+l3<<2
c=t
b=l2
n:f=c+1
S=int32(*_u8(a,uint32(c)))
if S==38{goto o
}
*_i32(a,uint32(b))=S
p:h=b+4
i=f
b:if uint32(j)<=uint32(i){F=h
s=i
goto c
}
if uint32(h)<uint32(k){c=i
b=h
goto n
}
F=h
s=i
c: *_i32(a,uint32(l0))=s
*_i32(a,uint32(l1))=j-s
return(F-l2)>>2
l:F=l2
s=t
goto c
m:F=l2
s=t
goto c
f:aC=int32(*_u8(a,uint32(au)))
if aC!=59{h=E
i=r
goto b
}
if at==0{h=E
i=r
goto b
}
aD=int32(*_u8(a,uint32(r)))
*_i32(a,uint32(E))=aD
h=av+8
i=r+1
goto b
a: *_i32(a,uint32(b))=38
ar=c+e
p=b+4
as=base.B2i32(uint32(p)<uint32(k))
if e<2{goto q
}
if uint32(k)<=uint32(p){goto r
}
L=p
N=f
s:aB=int32(*_u8(a,uint32(N)))
*_i32(a,uint32(L))=aB
q=L+4
O=N+1
if uint32(ar)<=uint32(O){goto t
}
if uint32(q)<uint32(k){L=q
N=O
goto s
}
t:C=q
D=O
P=base.B2i32(uint32(q)<uint32(k))
Q=q-4
g:if W==0{h=C
i=D
goto b
}
E=C
r=D
at=P
au=ar
av=Q
goto f
h:h=b+4
i=T+2
goto b
i: *_i32(a,uint32(b))=aq
goto h
d:if 1114111<uint32(B){e=d
goto a
}
aq=B
goto i
o:if!(uint32(f)<uint32(j)){*_i32(a,uint32(b))=38
goto p
}
g=0
u:T=g+c
U=T+1
u=int32(*_u8(a,uint32(U)))
if uint32((u-58)&255)<246{goto v
}
V=0
w:W=base.B2i32(u!=35)&V
if W==0{goto x
}
d=g+1
if u!=59{e=d
goto a
}
aw=int32(*_u8(a,uint32(f)))
if aw!=35{goto j
}
if j-f<2{goto j
}
Y=c+d
ax=int32(*_u8(a,uint32(c)+2))
if ax|32==120{goto y
}
if g==1{goto z
}
ab=0
if uint32(d)<3{B=ab
goto d
}
H=c+2
ac=ab
A:ad=int32(*_u8(a,uint32(H)))
if 10<=uint32((ad-48)&255){e=d
goto a
}
ae=ac*10+ad-48
af=H+1
if uint32(af)<uint32(Y){H=af
ac=ae
goto A
}
B=ae
goto d
v:V=base.B2i32(uint32((u&223-91)&255)<230)
goto w
x:X=g+1
if j-1-c!=X{g=X
goto u
}
e=j-c
goto a
j:if uint32(d)<=1{goto B
}
ah= *(*int32)(unsafe.Add(a,_consts[10]))
if ah==0{e=d
goto a
}
x=22570804
y=ah
C:if g==0{goto D
}
ai=int32(*_u8(a,uint32(f)))
if ai==0{goto E
}
I=c+2
n=y
J=g-1
o=ai
F:aj=int32(*_u8(a,uint32(n)))
if o!=aj{z=n
A=o
goto e
}
if aj==0{z=n
A=o
goto e
}
if J==0{z=n
A=o
goto e
}
K=1
ak=n+K
al=int32(*_u8(a,uint32(I)))
if al!=0{I=I+K
n=ak
J=J-K
o=al
goto F
}
z=ak
A=0
e:am=z
an=A
G:ay=int32(*_u8(a,uint32(am)))
ao=an-ay
H:if ao==0{goto I
}
J:ap= *_i32(a,uint32(x+4))
if ap!=0{x=x+8
y=ap
goto C
}
e=d
goto a
y:if g==2{goto K
}
Z=0
if uint32(d)<4{aq=Z
goto i
}
G=c+3
v=Z
L:l=int32(*_u8(a,uint32(G)))
if uint32((l-48)&255)<=9{goto M
}
if uint32((l-65)&255)<=5{w=v<<4+l-55
goto k
}
if 5<uint32((l-97)&255){e=d
goto a
}
w=v<<4+l-87
k:aa=G+1
if uint32(aa)<uint32(Y){G=aa
v=w
goto L
}
B=w
goto d
K:e=3
goto a
M:w=l+v<<4-48
goto k
z:e=2
goto a
B: *_i32(a,uint32(b))=38
ag=b+4
E=ag
r=f
at=base.B2i32(uint32(ag)<uint32(k))
au=U
av=b
goto f
N:aA= *_i32(a,uint32(x))
*_i32(a,uint32(b))=aA
goto h
D:ao=0
goto H
E:am=y
an=0
goto G
I:az=Fn37997(m,y)
a=m.M
if az==g{goto N
}
goto J
q:C=p
D=f
P=as
Q=b
goto g
r:C=p
D=f
P=as
Q=b
goto g
}
func Fn5234(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var g,N,b,v,c,d,e,w,x,y,O,P,o,Q,R,f int32
var S,T,U,z,h,A,V,W,X,Y,Z,p,i,q,j,B int32
var C,aa,ab,ac,ad,ae,af,ag,ah,ai,r,D,aj,ak,al,E int32
var am,an,F,G,k,l,n,H,ao,ap,aq,ar,as,I,J,s int32
var K,L,at,t,au,av,aw,ax int32
var ay,az,aA,aB,aC,u int64
_,_=ak,am
g=0
N=m.G0
b=N-496
m.G0=b
v= -1
c=g
d=g
e=g
w=g
k:if v!=1{goto l
}
k=c
l=d
n=e
H=w
m:if H!=0{goto n
}
ao= *_i32(a,uint32(k))
*_i32(a,uint32(b)+484)=n
*_i32(a,uint32(b)+488)=l
*_i32(a,uint32(b)+492)=k
ap= *_i32(a,uint32(ao)+28)
aq=m.T0[ap].(func(*base.Module,int32,int32)int32)(m,k,b+192)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*(*int32)(unsafe.Add(a,_consts[11]))=n
*(*int32)(unsafe.Add(a,_consts[12]))=l
if aq!=0{goto a
}
base.MemoryCopy(m,b+336,b+192,int32(144))
c:if l1!=0{goto o
}
p:aC= *_i64(a,uint32(b)+424)
u=aC
f:m.G0=b+496
return u
a:u=0
goto f
n: *(*int32)(unsafe.Add(a,_consts[11]))=n
*(*int32)(unsafe.Add(a,_consts[12]))=l
goto a
b:as=int32(m.ExcTag)
aA=int64(m.ExcVals[0])
m.ExcPending=0
if as==0{goto q
}
m.ExcPending=1
r:return 0
l:x=0
base.MemoryFill(m,b+336,x,int32(144))
y= *(*int32)(unsafe.Add(a,_consts[13]))
if y==x{goto d
}
O= *(*int32)(unsafe.Add(a,_consts[14]))
if O!=0{goto d
}
P=int32(*_u8(a,uint32(l0)+29))
if P!=1{goto d
}
*_i32(a,uint32(b)+488)=d
*_i32(a,uint32(b)+484)=e
*_i32(a,uint32(b)+492)=c
o=m.T0[y].(func(*base.Module)int32)(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if o==0{goto d
}
if l1!=0{goto s
}
t:az= *_i64(a,uint32(o)+88)
u=az
goto f
d:R=int32(*_u8(a,uint32(l0)+28))
switch R{case 0:goto u
case 1:goto v
case 2:goto w
default:goto a
}
s:ay= *_i64(a,uint32(o)+48)
*_u32(a,uint32(l1))=uint32(ay)
goto t
w:r= *_i32(a,uint32(l0))
if r==0{goto a
}
D= *_i32(a,uint32(r))
if D==0{goto a
}
aj= *_i32(a,uint32(D)+28)
if aj==0{goto a
}
ak=28089332
al= *(*int32)(unsafe.Add(a,_consts[12]))
E=0
*(*int32)(unsafe.Add(a,_consts[12]))=E
am=28089328
an= *(*int32)(unsafe.Add(a,_consts[11]))
*(*int32)(unsafe.Add(a,_consts[11]))=b+16
F=b+16
G=b+12
if G==0{goto x
}
*_i32(a,uint32(F)+4)=1
*_i32(a,uint32(F))=G
k=r
l=al
n=an
H=E
goto m
u:p= *_i32(a,uint32(l0)+24)
if p!=0{goto y
}
z: *_i32(a,uint32(b)+484)=e
*_i32(a,uint32(b)+488)=d
*_i32(a,uint32(b)+492)=c
ag= *_i32(a,uint32(l0)+20)
ah=Fn5235(m,ag+20,b+336)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah!=0{goto a
}
goto c
v: *_i32(a,uint32(b)+484)=e
*_i32(a,uint32(b)+488)=d
*_i32(a,uint32(b)+492)=c
f= *_i32(a,uint32(l0))
S= *_i32(a,uint32(f)+68)
if S<0{goto A
}
U=Fn37920(m,f)
a=m.M
z= *_i32(a,uint32(f)+56)
if U==0{h=z
goto g
}
Fn37921(m,f)
a=m.M
h=z
g:if h<0{goto B
}
A=h
C: *_i32(a,uint32(b)+488)=d
*_i32(a,uint32(b)+484)=e
*_i32(a,uint32(b)+492)=c
V=Fn14066(m,A,b+336)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V!= -1{goto c
}
*_i32(a,uint32(b)+484)=e
*_i32(a,uint32(b)+488)=d
*_i32(a,uint32(b)+492)=c
X= *_i32(a,uint32(l0)+20)
Y=Fn5235(m,X+20,b+336)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y==0{goto c
}
goto a
A:T= *_i32(a,uint32(f)+56)
h=T
goto g
B: *(*int32)(unsafe.Add(a,_consts[15]))=8
A= -1
goto C
y:i=0
D:q=i+p
j=int32(*_u8(a,uint32(q+20)))
if uint32((j-48)&255)<10{goto h
}
if uint32((j&223-65)&255)<26{goto h
}
B=j-43
if 3<uint32(B){goto i
}
if B==1{goto i
}
h:i=i+1
goto D
E:C=p+20
if i==0{goto e
}
if j!=58{goto e
}
aa=int32(*_u8(a,uint32(q+21)))
if aa!=47{goto e
}
ab=int32(*_u8(a,uint32(q+22)))
if ab!=47{goto e
}
*_i32(a,uint32(b)+488)=d
*_i32(a,uint32(b)+484)=e
*_i32(a,uint32(b)+492)=c
ac=Fn5235(m,C,b+336)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if ac==0{goto c
}
e: *_i32(a,uint32(b)+488)=d
*_i32(a,uint32(b)+484)=e
*_i32(a,uint32(b)+492)=c
ae=Fn14104(m,C,b+336)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae!= -1{goto c
}
goto z
i:goto E
x:base.Wasm_trap_unreachable()
for{}
q:I=int32(aA)
m.G0=b
J= *_i32(a,uint32(I+4))
s= *_i32(a,uint32(I))
K=b+12
L= *_i32(a,uint32(s)+4)
if L==0{goto j
}
if K==0{goto j
}
at= *_i32(a,uint32(s))
if at==K{goto F
}
t=0
G:if t!=0{goto H
}
Fn14365(m,s,J)
a=m.M
ax=m.ExcPending
if ax!=0{goto r
}
base.Wasm_trap_unreachable()
for{}
j:base.Wasm_trap_unreachable()
for{}
F:t=L
goto G
H:au= *_i32(a,uint32(b)+492)
av= *_i32(a,uint32(b)+488)
aw= *_i32(a,uint32(b)+484)
v=t
c=au
d=av
e=aw
w=J
goto k
o:aB= *_i64(a,uint32(b)+384)
*_u32(a,uint32(l1))=uint32(aB)
goto p
}
func Fn5315(m*base.Module,l0 int32){a:=m.M
var a1,a2,a3,c,a4,a5,d,a6,af,a7,b,a8,a9,ba,B,bb int32
var ag,C,ah,q,r,ai,bc,bd,aj,D,ak,E,F,be,G,bf int32
var al,H,am,s,t,an,bg,bh,ao,I,ap,J,K,aq,ar,as int32
var at,au,L,i,N,k,av,O,aw,ax,u,v,ay,az,bi,aA int32
var aB,P,bj,bk,bl,bm,bn,bo,bp,bq,br,aC,aD,aE,bs,bt int32
var f,Q,bu,aF,R,aG,w,x,aH,bv,bw,aI,S,aJ,T,y int32
var aK,bx,U,by,bz,bA,bB,bC,bD,e,bE,aL,bF,j,aM,bG int32
var bH,aN,bI,aO,bJ,aP,aQ,z,bK,aR,V,W,bL,l,aS,X int32
var aT,aU,Y,g,bM,h,bN,n,bO,bP,bQ,bR,bS,Z,bT,bU int32
var bV,bW,bX,bY,aV,bZ,aa,b0,ab,A,b1,aW,o,b2 int32
var aX,b3,b4,ac,b5,aY,b6,b7,ad,b8,aZ,b9,a0,ca,cb,ae int64
var cc,cd,ce,cf,cg,ch,ci,cj,p,ck,cl int64
_,_,_,_,_,_,_,_,_,_=ba,be,bm,bo,bq,bs,bV,b3,b6,ca
a1=m.G0
a2=m.G4
if a1-a2<65536{goto u
}
a3=m.G0
c=a3-80
m.G0=c
a4= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(c)<=uint32(a4){goto v
}
w:d=l0
j:a6=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if a6!=1{goto b
}
af= *(*int32)(unsafe.Add(a,_consts[18]))
if af==0{goto c
}
a7= *_i32(a,uint32(d)+12)
b= *_i32(a,uint32(a7)+104)
a8= *_i32(a,uint32(b)+16)
a9= *_i32(a,uint32(af)+16)
if uint32(a8)<uint32(a9){goto b
}
ba=27990720
aX= *_i64(a,uint32(b)+8)
if aX==0{goto x
}
ac=aX
y:B= *(*int32)(unsafe.Add(a,_consts[19]))
bb= *(*int32)(unsafe.Add(a,_consts[20]))
ag= *_i32(a,uint32(B+(bb|base.I32_wrap_i64(ac))<<2))
if ag== -1{goto z
}
C=ag+B
ah= *_i32(a,uint32(C)+24)
if ah==b{E=C
goto k
}
q=C
r=ah
A:b5= *_i64(a,uint32(q)+16)
if b5!=ac{goto d
}
if r==0{goto d
}
ai= *_i32(a,uint32(r)+16)
bc= *_i32(a,uint32(b)+16)
if ai!=bc{goto d
}
bd=Fn37983(m,r+20,b+20,ai)
a=m.M
if bd==0{E=q
goto k
}
d:aj= *_i32(a,uint32(q)+12)
if aj== -1{goto B
}
D=aj+B
ak= *_i32(a,uint32(D)+24)
if ak!=b{q=D
r=ak
goto A
}
E=D
k:F=E
l:if F!=0{goto c
}
be=27990664
aY= *_i64(a,uint32(b)+8)
if aY==0{goto C
}
ad=aY
D:G= *(*int32)(unsafe.Add(a,_consts[21]))
bf= *(*int32)(unsafe.Add(a,_consts[22]))
al= *_i32(a,uint32(G+(bf|base.I32_wrap_i64(ad))<<2))
if al== -1{goto E
}
H=al+G
am= *_i32(a,uint32(H)+24)
if am==b{J=H
goto m
}
s=H
t=am
F:b8= *_i64(a,uint32(s)+16)
if b8!=ad{goto e
}
if t==0{goto e
}
an= *_i32(a,uint32(t)+16)
bg= *_i32(a,uint32(b)+16)
if an!=bg{goto e
}
bh=Fn37983(m,t+20,b+20,an)
a=m.M
if bh==0{J=s
goto m
}
e:ao= *_i32(a,uint32(s)+12)
if ao== -1{goto G
}
I=ao+G
ap= *_i32(a,uint32(I)+24)
if ap!=b{s=I
t=ap
goto F
}
J=I
m:K=J
n:if K!=0{goto b
}
aq=20
ar= *(*int32)(unsafe.Add(a,_consts[18]))
as=ar+aq
at= *_i32(a,uint32(ar)+16)
if at==0{goto H
}
au=int32(*_u8(a,uint32(b+aq)))
if au==0{goto I
}
L=b+21
i=as
N=at-1
k=au
J:av=int32(*_u8(a,uint32(i)))
if k!=av{u=i
v=k
goto f
}
if av==0{u=i
v=k
goto f
}
if N==0{u=i
v=k
goto f
}
O=1
aw=i+O
ax=int32(*_u8(a,uint32(L)))
if ax!=0{L=L+O
i=aw
N=N-O
k=ax
goto J
}
u=aw
v=0
f:ay=u
az=v
K:bi=int32(*_u8(a,uint32(ay)))
aA=az-bi
L:if aA==0{goto M
}
bo=Fn13298(m,27990664,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
b:aV= *_i32(a,uint32(d))
bZ= *_i32(a,uint32(aV))
aa=m.T0[bZ].(func(*base.Module,int32,int32)int32)(m,d,aV)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if aa&1!=0{goto N
}
*_i32(a,uint32(d))=aa
o=0
g:if o==0{goto j
}
if o<0{goto O
}
b2= *(*int32)(unsafe.Add(a,_consts[14]))
d=b2
goto j
u:base.Wasm_trap_unreachable()
for{}
v:Fn12081(m)
a=m.M
a5=m.ExcPending
if a5==0{*(*int32)(unsafe.Add(a,_consts[23]))=0
goto w
}
a:return
o:return
c:aC= *_i32(a,uint32(d))
aD=int32(*_u8(a,uint32(aC)+24))
b9= *_i64(a,uint32(int32(uint32(aD)>>3)&24)+uint32(_consts[24]))
if base.I32_wrap_i64(int64(uint64(b9)>>(uint(base.I64_extend_i32_u(aD))%64)))&1!=0{goto b
}
aE= *_i32(a,uint32(aC)+20)
bs=27990832
bt= *_i32(a,uint32(d)+12)
f= *_i32(a,uint32(bt)+104)
a0= *_i64(a,uint32(f)+8)
if a0==0{goto P
}
ae=a0
Q:Q= *(*int32)(unsafe.Add(a,_consts[25]))
bu= *(*int32)(unsafe.Add(a,_consts[26]))
aF= *_i32(a,uint32(Q+(bu|base.I32_wrap_i64(ae))<<2))
if aF== -1{goto R
}
R=aF+Q
aG= *_i32(a,uint32(R)+24)
if aG==f{T=R
goto p
}
w=R
x=aG
S:cc= *_i64(a,uint32(w)+16)
if cc!=ae{goto h
}
if x==0{goto h
}
aH= *_i32(a,uint32(x)+16)
bv= *_i32(a,uint32(f)+16)
if aH!=bv{goto h
}
bw=Fn37983(m,x+20,f+20,aH)
a=m.M
if bw==0{T=w
goto p
}
h:aI= *_i32(a,uint32(w)+12)
if aI== -1{goto T
}
S=aI+Q
aJ= *_i32(a,uint32(S)+24)
if aJ!=f{w=S
x=aJ
goto S
}
T=S
p:y=T
q:if y==0{goto U
}
j= *_i32(a,uint32(y))
p=base.I64_extend_i32_u(aE)
aM=0
bG=int32(*_u8(a,uint32(j)+8))
if bG&4!=0{goto V
}
aO= *_i32(a,uint32(j)+16)
bJ= *_i32(a,uint32(j)+12)
aP= *_i32(a,uint32(aO+(bJ|base.I32_wrap_i64(p))<<2))
if aP== -1{V=aM
goto i
}
aQ=aP
W:z=aQ+aO
cl= *_i64(a,uint32(z)+16)
if cl!=p{goto r
}
bK= *_i32(a,uint32(z)+24)
if bK!=0{goto r
}
W=z
s:if W!=0{goto b
}
Fn13296(m,j,p)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
X:l= *(*int32)(unsafe.Add(a,_consts[27]))
aS= *_i32(a,uint32(l)+4)
X= *_i32(a,uint32(l))
if 16<=uint32(aS-X){goto Y
}
aT=32
aU=aS-l
if uint32(aU)<=uint32(aT){goto Z
}
Y=aU
aa:g=Fn11462(m,Y)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(g)+8)=l
*(*int32)(unsafe.Add(a,_consts[27]))=g
*_i32(a,uint32(g)+4)=g+Y
*_i32(a,uint32(g))=g+32
h=g+16
ab:bN= *_i32(a,uint32(d)+12)
n= *_i32(a,uint32(bN)+104)
bO=int32(*_u8(a,uint32(n)+4))
if bO&64==0{goto ac
}
Z=n
ad: *_i32(a,uint32(h))=Z
*_i32(a,uint32(h)+8)=0
bT= *_i32(a,uint32(d))
bU= *_i32(a,uint32(bT)+20)
*_i32(a,uint32(h)+4)=bU
bV=Fn13298(m,27990552,Z)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *(*int32)(unsafe.Add(a,_consts[28]))
if bX==0{goto ae
}
bY= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(bY))=h
af: *(*int32)(unsafe.Add(a,_consts[29]))=h+8
goto b
x:b3=Fn13772(m,b)
a=m.M
b4= *_i64(a,uint32(b)+8)
ac=b4
goto y
z:F=0
goto l
B:F=0
goto l
C:b6=Fn13772(m,b)
a=m.M
b7= *_i64(a,uint32(b)+8)
ad=b7
goto D
E:K=0
goto n
G:K=0
goto n
t:bq=Fn13298(m,27990720,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
H:aA=0
goto L
I:ay=as
az=0
goto K
M:aB= *(*int32)(unsafe.Add(a,_consts[30]))
if aB==0{goto t
}
P=0
*_i32(a,uint32(c)+16)=P
aZ=0
Fn697(m,aB,b,c+8,P,P,aZ,aZ)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn13668(m,c+8)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if bk==0{goto t
}
bm=Fn13298(m,27990664,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto b
P:ca=Fn13772(m,f)
a=m.M
cb= *_i64(a,uint32(f)+8)
ae=cb
goto Q
R:y=0
goto q
T:y=0
goto q
U:aK=0
Fn13253(m,c+8,64,aK,aK)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(c)+72)=13
*_i32(a,uint32(c)+64)=0
U=Fn13284(m,27990832,f,c- -64)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if U!=0{goto ag
}
aL=0
ah:Fn13296(m,aL,base.I64_extend_i32_u(aE))
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto X
ag:bz=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if bz&128!=0{goto ai
}
bC=Fn11440(m)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
e=bC
aj: *_i32(a,uint32(U))=e
cd= *_i64(a,uint32(c)+56)
*_i64(a,uint32(e)+48)=cd
ce= *_i64(a,uint32(c)+48)
*_i64(a,uint32(e)+40)=ce
cf= *_i64(a,uint32(c)+40)
*_i64(a,uint32(e)+32)=cf
cg= *_i64(a,uint32(c)+32)
*_i64(a,uint32(e)+24)=cg
ch= *_i64(a,uint32(c)+24)
*_i64(a,uint32(e)+16)=ch
ci= *_i64(a,uint32(c)+16)
*_i64(a,uint32(e)+8)=ci
cj= *_i64(a,uint32(c)+8)
*_i64(a,uint32(e))=cj
bE= *_i32(a,uint32(U))
aL=bE
goto ah
ai:bA=Fn11413(m,56)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
e=bA
goto aj
i:W=V
goto s
V:ck=int64(*_u32(a,uint32(j)+20))
if uint64(p)<uint64(ck){goto ak
}
al:W=0
goto s
ak:bH= *_i32(a,uint32(j)+16)
aN=bH+base.I32_wrap_i64(p)<<4
bI=int32(*_u8(a,uint32(aN)+8))
if bI!=0{V=aN
goto i
}
goto al
am:V=aM
goto i
r:aR= *_i32(a,uint32(z)+12)
if aR!= -1{aQ=aR
goto W
}
goto am
Y: *_i32(a,uint32(l))=X+16
h=X
goto ab
Z:Y=aT
goto aa
ac:bP= *_i32(a,uint32(n))
*_i32(a,uint32(n))=bP+1
bQ= *(*int32)(unsafe.Add(a,_consts[32]))
bR=m.T0[bQ].(func(*base.Module,int32)int32)(m,n)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
Z=bR
goto ad
ae: *(*int32)(unsafe.Add(a,_consts[28]))=h
goto af
N:ab=aa& -2
if ab==0{o= -1
goto g
}
A= *(*int32)(unsafe.Add(a,_consts[14]))
if d==A{goto an
}
b1= *_i32(a,uint32(A)+32)
*_i32(a,uint32(A))=ab
if d==b1{goto ao
}
aW=2
ap:o=aW
goto g
an: *_i32(a,uint32(A))=ab
o=0
goto g
ao:aW=1
goto ap
O:m.G0=c+80
goto o
goto o
}
func Fn5362(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,e,c,A,o,j,b,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,p,h,Q,q,R,S,T,r,s,U int32
var V,W,X,Y,t,Z,f,g,aa,ab,ac,ad,l,ae,n,af int32
var ag,d,ah,ai,aj,ak,i,al,am,an,ao,ap,aq,ar,as,at int32
var au,av,aw,ax,k,u,ay,az,aA,aB,aC,aD,aE,v,aF,aG int32
var aH,aI,aJ,w,x,aK,aL,aM,aN,aO,aP,aQ int32
var aR int64
y=m.G0
z=m.G4
if y-z<65536{goto i
}
e=m.G0
c=e+ -64
m.G0=c
A=1
*_u8(a,uint32(c)+47)=uint8(A)
o=0
*_i32(a,uint32(c)+40)=o
*_i32(a,uint32(c)+36)=o
j= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(j-8))
B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+-32))=e+ -28
*_i32(a,uint32(c)+16)=e+ -4
*_i32(a,uint32(c)+20)=e+ -16
*_i32(a,uint32(c)+24)=e+ -17
*_i32(a,uint32(c)+28)=e+ -24
C=Fn11538(m,B,9511322,e+-48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
E= *_i32(a,uint32(b)+60)
if E==0{goto j
}
J= *_i32(a,uint32(c)+60)
K= *_i32(a,uint32(J)+16)
if K==0{goto k
}
N=int32(*(*uint16)(unsafe.Add(a,_consts[33])))
*_u16(a,uint32(b)+36)=uint16(N)
O= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+32)=O
P= *_i32(a,uint32(b)+88)
if P!=0{goto l
}
m:r= *_i32(a,uint32(b)+64)
s=0
U=int32(*_u8(a,uint32(b)+80))
if U==s{goto d
}
V= *_i32(a,uint32(r)+228)
if V!=0{goto d
}
t=8536700
n:Fn13876(m,s,t,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
b:m.G0=c- -64
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:F= *_i32(a,uint32(l0)+16)
G= *_i32(a,uint32(F)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(c))=H+20
Fn13876(m,0,9022203,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
k:Fn11516(m,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
l:p=0
*_i32(a,uint32(b)+88)=p
h= *_i32(a,uint32(b)+92)
Q= *_i32(a,uint32(h))
q=Q-1
*_i32(a,uint32(h))=q
if q==p{goto o
}
S= *_i32(a,uint32(h)+4)
if S&-1008!=0{goto e
}
Fn13207(m,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e: *_i32(a,uint32(b)+92)=0
goto m
o:Fn13596(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto e
p:if l1==0{goto b
}
f= *_i32(a,uint32(l1))
g= *_i32(a,uint32(c)+60)
aa=int32(*_u8(a,uint32(g)+4))
if aa&64==0{goto q
}
r: *_i32(a,uint32(f-16))=g
ac=int32(*_u8(a,uint32(g)+4))
if ac&64==0{goto s
}
t: *_i32(a,uint32(f-12))=g
l=f-32
*_i32(a,uint32(l))=b
ae=int32(*_u16(a,uint32(b)+38))
*_i32(a,uint32(f-60))=ae
n=f-28
*_i32(a,uint32(n))=j
af= *_i32(a,uint32(j))
*_i32(a,uint32(j))=af+1
ag= *_i32(a,uint32(c)+60)
d=f-96
ah= *_i32(a,uint32(b))
ai= *_i32(a,uint32(ah)+4)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,ag,d,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto u
}
aO=Fn37990(m,b+32,9432357)
a=m.M
if aO!=0{goto v
}
f:Fn13803(m,l1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
goto b
d:W=Fn11547(m,l1,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto p
}
Y= *(*int32)(unsafe.Add(a,_consts[35]))
if Y!=0{goto b
}
t=8547974
goto n
q:ab= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ab+1
goto r
s:ad= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ad+1
goto t
u:i=f-88
al=int32(*(*uint16)(unsafe.Add(a,_consts[33])))
*_u16(a,uint32(i)+4)=uint16(al)
am= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(i))=am
an=int32(*_u8(a,uint32(c)+47))
if an==0{goto w
}
x:as=int32(*(*uint16)(unsafe.Add(a,_consts[33])))
*_u16(a,uint32(i)+4)=uint16(as)
at= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(i))=at
au= *_i32(a,uint32(d))
av= *_i32(a,uint32(au)+4)
aw=m.T0[av].(func(*base.Module,int32)int32)(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw==0{goto c
}
k=f-82
u=int32(*_u16(a,uint32(k)))
if u&1!=0{goto h
}
ay= *_i32(a,uint32(l))
az=int32(*_u8(a,uint32(ay)+16))
if az&8==0{goto y
}
aB=Fn5373(m,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=int32(*_u16(a,uint32(k)))
aE=aD|1
*_u16(a,uint32(k))=uint16(aE)
if aB==0{goto c
}
h:v= *_i32(a,uint32(b)+64)
aF=int32(*_u8(a,uint32(b)+80))
if aF==7{goto z
}
Fn5349(m,d,l1,v,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
c: *_i32(a,uint32(b)+88)=d
aJ= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+92)=aJ
w= *_i32(a,uint32(n))
x=0
*_i32(a,uint32(n))=x
aK= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aK-1
aL=Fn37990(m,i,9432357)
a=m.M
if aL==x{goto g
}
aM= *_i32(a,uint32(l))
Fn5343(m,aM,d)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto g
w:aR= *_i64(a,uint32(c)+48)
ao= *_i32(a,uint32(c)+40)
ap= *_i32(a,uint32(c)+36)
aq=Fn5400(m,d,aR,2,ao,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq==0{goto c
}
goto x
y:aA=u|1
*_u16(a,uint32(k))=uint16(aA)
goto h
z:aG= *_i32(a,uint32(b)+72)
Fn5349(m,d,l1,v,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
v:Fn5343(m,b,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto f
goto f
}
func Fn5475(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,I,b,J,K,L,n,c,N,O,P,Q,R,S,T,o int32
var g,U,p,V,W,X,d,Y,q,Z,r,aa,ab,s,ac,t int32
var u,v,ad,ae,w,af,ag,x,ah,ai,aj,ak,y,al,am,z int32
var an,ao,A,ap,aq,e,ar,as,at,au,av,B,aw,ax,ay,az int32
var C,aA,j,aB,aC,aD,aE,D,aF,aG,E,aH,F,aI,aJ,G int32
var aK,k,aL,aM,aN,h,H,i,aO,l,aP,aQ,aR,aS int32
_,_=ah,an
f=0
I=m.G0
b=I-128
m.G0=b
*_i32(a,uint32(b)+120)=f
*_i32(a,uint32(b)+116)=f
*_i32(a,uint32(b)+112)=f
*_i32(a,uint32(b)+104)=f
*_i32(a,uint32(b)+100)=f
J= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+76))=b+96
*_i32(a,uint32(b+72))=b+112
*_i32(a,uint32(b+68))=b+100
*_i32(a,uint32(b- -64))=b+116
*_i32(a,uint32(b)+60)=b+104
*_i32(a,uint32(b)+56)=b+120
*_i32(a,uint32(b)+52)=b+108
*_i32(a,uint32(b)+48)=b+124
K=Fn11538(m,J,9600023,b+48)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K== -1{goto b
}
n= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(n-8))
N= *_i32(a,uint32(c)+60)
if N==0{goto g
}
R=int32(*(*uint16)(unsafe.Add(a,_consts[33])))
*_u16(a,uint32(c)+36)=uint16(R)
S= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(c)+32)=S
T= *_i32(a,uint32(c)+88)
if T!=0{goto h
}
i:d= *_i32(a,uint32(c)+4)
Y= *_i32(a,uint32(d))
q=Fn36648(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if q!=0{goto j
}
k:t= *_i32(a,uint32(b)+104)
u= *_i32(a,uint32(b)+124)
v= *_i32(a,uint32(b)+112)
if v!=0{goto l
}
if t!=0{goto m
}
y=9
n: *_i32(a,uint32(b)+16)=u
*_i32(a,uint32(b)+20)=y
al= *_i32(a,uint32(b)+116)
am= *_i32(a,uint32(b)+100)
if am!=0{goto o
}
z=9242758
p: *_i32(a,uint32(b)+24)=z
an=Fn13850(m,b+92,0,9562962,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
q:A=c+32
ap= *_i32(a,uint32(d))
aq= *_i32(a,uint32(b)+92)
e=Fn36649(m,ap,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+92)
Fn11415(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if e==0{goto r
}
if e==0{goto s
}
av= *_i32(a,uint32(e)+28)
B=av
t:if B!=3{goto c
}
Fn36628(m,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn13254(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ax
*_i32(a,uint32(b)+88)=0
az= *_i32(a,uint32(d))
C=Fn36660(m,az,b+88)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if C!= -1{goto u
}
v:aG= *_i32(a,uint32(d))
E=Fn36648(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if E==0{goto b
}
F=E
w:Fn36628(m,F)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(d))
G=Fn36648(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if G!=0{F=G
goto w
}
b:m.G0=b+128
return
a:return
g:O= *_i32(a,uint32(n)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(b))=P+20
Fn13876(m,0,9022203,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
h:o=0
*_i32(a,uint32(c)+88)=o
g= *_i32(a,uint32(c)+92)
U= *_i32(a,uint32(g))
p=U-1
*_i32(a,uint32(g))=p
if p==o{goto x
}
W= *_i32(a,uint32(g)+4)
if W&-1008!=0{goto d
}
Fn13207(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d: *_i32(a,uint32(c)+92)=0
goto i
x:Fn13596(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto d
j:r=q
y:Fn36628(m,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(d))
s=Fn36648(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if s!=0{r=s
goto y
}
goto k
l:if t!=0{goto z
}
w=9
A: *_i32(a,uint32(b)+32)=u
*_i32(a,uint32(b)+36)=v
*_i32(a,uint32(b)+40)=w
af= *_i32(a,uint32(b)+116)
ag= *_i32(a,uint32(b)+100)
if ag!=0{goto B
}
x=9242758
C: *_i32(a,uint32(b)+44)=x
ah=Fn13850(m,b+92,0,9563014,b+32)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto q
z:ad= *_i32(a,uint32(b)+120)
ae=int32(*_i8(a,uint32(ad)))
w=ae
goto A
B:x=af
goto C
m:aj= *_i32(a,uint32(b)+120)
ak=int32(*_i8(a,uint32(aj)))
y=ak
goto n
o:z=al
goto p
c:h=0
if e==h{l=h
goto e
}
H=e+132
D:i= *_i32(a,uint32(H))
if i==0{l=h
goto e
}
aO=int32(*_i8(a,uint32(i)+4))
if 67!=aO{H=i
goto D
}
l=i+5
e:Fn5482(m,c,h,7,l,0,9124182,1109)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
Fn36628(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn37990(m,A,9432357)
a=m.M
if aR!=0{goto E
}
f: *_i32(a,uint32(l1)+8)=2
goto b
r:au= *_i32(a,uint32(d))
if au!=0{}
goto c
s:B=7
goto t
F:k=0
Fn5482(m,c,k,7,k,k,9124182,1099)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn37990(m,A,9432357)
a=m.M
if aM!=0{goto G
}
H: *_i32(a,uint32(l1)+8)=2
goto b
u:j=C
I:if j<=0{goto F
}
aB= *_i32(a,uint32(b)+88)
Fn11572(m,l1,aB,j)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *_i32(a,uint32(b)+88)
Fn38023(m,aD)
a=m.M
*_i32(a,uint32(b)+88)=0
aE= *_i32(a,uint32(d))
D=Fn36660(m,aE,b+88)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if D!= -1{j=D
goto I
}
goto v
G:Fn5343(m,c,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto H
E:Fn5343(m,c,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto f
goto f
}
func Fn7770(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,ab,b,D,ac,E,u,g,ad,ae,n,F,h,G,af,ag int32
var o,H,i,I,ah,ai,p,J,j,v,K,L,N,aj,ak,w int32
var x,al,O,am,an,c,d,e,f,ao,q,y,ap,P,Q,r int32
var z,aq,R,s,A,ar,S,T,as,B,at,U,V,au,k,av int32
var aw,C,W,ax,ay,az,aA int32
var aB,aC,X,t,Y,Z,aa int64
l=0
ab=m.G0
b=ab-12352
m.G0=b
*_i32(a,uint32(b)+32)=l
*_i64(a,uint32(b)+16)=0
D= *_i32(a,uint32(l0)+28)
if uint32(D-6)<=4294967293{goto g
}
E=l0+48
u=7
g=9
ad=int32(*_u8(a,uint32(l0)+56))
if ad==10{goto h
}
n=E
i:F=int32(*_u8(a,uint32(n)+8))
if F==7{goto j
}
if F!=1{goto k
}
h=0
l:G=l0- -64
af=int32(*_u8(a,uint32(l0)+72))
if af==10{goto m
}
o=G
n:H=int32(*_u8(a,uint32(o)+8))
if H==7{goto o
}
if H!=1{goto p
}
i=0
q:I=l0+80
ah=int32(*_u8(a,uint32(l0)+88))
if ah==10{goto r
}
p=I
s:J=int32(*_u8(a,uint32(p)+8))
if J==7{goto t
}
if J!=1{goto u
}
j=0
v:v=l0+96
K=int32(*_u8(a,uint32(l0)+104))
if K!=4{goto w
}
aB= *_i64(a,uint32(v))
*_i64(a,uint32(b)+24)=aB
w=0
e:if D==4{goto d
}
x=l0+112
al=int32(*_u8(a,uint32(l0)+120))
if al==4{goto x
}
O=5
am=Fn11526(m,x,b+16,O)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto d
}
c=x
d=0
e=O
f=g
c:Fn11503(m,f,e,0,d,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:m.G0=b+12352
return
d:q=0
*_i32(a,uint32(b)+uint32(_consts[36]))=q
*_i32(a,uint32(b)+uint32(_consts[37]))=q
*_i32(a,uint32(b)+36)=q
if h!=0{goto y
}
r=q
z:if i!=0{goto A
}
s=r
B:if j!=0{goto C
}
T=s
D:if T==0{goto E
}
B= *_i32(a,uint32(b)+32)
if 1024<=B{goto F
}
if w!=0{goto G
}
X= *_i64(a,uint32(b)+24)
t= *_i64(a,uint32(b)+16)
if 1000000<=t{goto H
}
*_i64(a,uint32(b)+uint32(_consts[38]))=X
aa=t
I: *_i64(a,uint32(b)+uint32(_consts[39]))=aa
U=b+12336
J:V=Fn14049(m,B+1,b+8236,b+4136,b+36,U)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if V== -1{goto K
}
if h!=0{goto L
}
M:if i!=0{goto N
}
O:if j!=0{goto P
}
f: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(V)
goto b
g:Fn11502(m,4,5)
a=m.M
ac=m.ExcPending
if ac==0{c=l
d=l
e=l
f=1
goto c
}
a:return
h:ae= *_i32(a,uint32(E))
n=ae+8
goto i
j:h=n
goto l
k:c=n
d=u
e=1
f=g
goto c
m:ag= *_i32(a,uint32(G))
o=ag+8
goto n
o:i=o
goto q
p:c=o
d=u
e=2
f=g
goto c
r:ai= *_i32(a,uint32(I))
p=ai+8
goto s
t:j=p
goto v
u:c=p
d=u
e=3
f=g
goto c
Q:N=4
aj=Fn11526(m,v,b+24,N)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{c=v
d=L
e=N
f=g
goto c
}
w=0
goto e
w:L=1
if K!=L{goto Q
}
*_i64(a,uint32(b)+24)=0
w=1
goto e
x:aC= *_i64(a,uint32(x))
*_i64(a,uint32(b)+16)=aC
goto d
y:y=Fn7771(m,1,h,b+8236,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if y== -1{goto b
}
P=0
if P<y{goto R
}
Q=P
S:r=Q
goto z
R:Q=y
goto S
A:z=Fn7771(m,2,i,b+4136,b+32)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if z== -1{goto b
}
if r<z{goto T
}
R=r
U:s=R
goto B
T:R=z
goto U
C:A=Fn7771(m,3,j,b+36,b+32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if A== -1{goto b
}
if s<A{goto V
}
S=s
W:T=S
goto D
V:S=A
goto W
E:Fn13880(m,9047271,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
F:Fn10952(m,B)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
G:U=0
goto J
H:Y=1000000
Z=base.I64_div_u_s(t,Y)
*_i64(a,uint32(b)+uint32(_consts[38]))=X+Z
aa=t-Z*Y
goto I
K:k= *(*int32)(unsafe.Add(a,_consts[15]))
*(*int32)(unsafe.Add(a,_consts[40]))=k
if k<= -10001{goto X
}
aw=Fn37789(m,k)
a=m.M
C=aw
Y:if C!=0{goto Z
}
W=9844351
aa: *_i32(a,uint32(b)+4)=W
*_i32(a,uint32(b))=k
Fn10898(m,0,2,8631593,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
X:av=Fn14059(m,-10000-k)
a=m.M
C=av
goto Y
Z:W=C
goto aa
L:Fn7772(m,h,b+8236)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto M
N:Fn7772(m,i,b+4136)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto O
P:Fn7772(m,j,b+36)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto f
goto f
}
func Fn8591(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,W,b,X,x,Y,l,Z,y,aa,ab,n,ac,z,ad,ae int32
var af,A,ag,i,g,ah,B,ai,aj,ak,al,C,am,an,D,ao int32
var ap,o,p,E,q,c,d,F,r,j,aq,h,ar,as,at,au int32
var av,G,aw,ax,ay,H,az,aA,aB,aC,aD,aE,s,t,u,I int32
var aF int32
var aG,J,aH,e,v,k,f,K,L,N,O,P,Q,R,aI,S int64
var aJ,aK,T,aL,U,aM,V int64
_,_=az,aC
w=0
W=m.G0
b=W-16
m.G0=b
X= *_i32(a,uint32(l0)+28)
if X!=3{goto f
}
l=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==4{goto g
}
y=1
aa=Fn11526(m,l,b+8,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto c
}
s=9
t=l
u=y
d:I=0
Fn11503(m,s,u,I,I,t)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b:m.G0=b+16
return
f:x=3
Fn11502(m,x,x)
a=m.M
Y=m.ExcPending
if Y==0{s=1
t=w
u=w
goto d
}
a:return
c:n=l0- -64
ac=int32(*_u8(a,uint32(l0)+72))
if ac==4{goto h
}
z=2
ad=Fn11526(m,n,b,z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto i
}
aH= *_i64(a,uint32(b))
e=aH
j:if 0<e{goto k
}
if e==0{goto l
}
Fn11511(m,2,9434711,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
g:aG= *_i64(a,uint32(l))
*_i64(a,uint32(b)+8)=aG
goto c
h:J= *_i64(a,uint32(n))
*_i64(a,uint32(b))=J
e=J
goto j
i:s=9
t=n
u=z
goto d
k:if 2147483648<=uint64(e){goto m
}
v= *_i64(a,uint32(b)+8)
if int64(-9223372036854775807-1)-e<v{goto n
}
i=l0+80
if uint64(v)<uint64(e){goto o
}
h=Fn13258(m,base.I32_wrap_i64(e))
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if h==0{goto p
}
as=Fn13262(m,h,0,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto q
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
av=int32(*_u8(a,uint32(l0)+89))
if av!=0{goto r
}
H=h
s:aJ= *_i64(a,uint32(b)+8)
az=Fn13300(m,H,aJ,i)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aK= *_i64(a,uint32(b))
T=aK-1
*_i64(a,uint32(b))=T
if T==0{goto b
}
t:aB= *_i32(a,uint32(l1))
aC=Fn13302(m,aB,i)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aL= *_i64(a,uint32(b)+8)
U=1
*_i64(a,uint32(b)+8)=aL+U
aM= *_i64(a,uint32(b))
V=aM-U
*_i64(a,uint32(b))=V
if V!=0{goto t
}
goto b
m:Fn11511(m,2,8959646,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
n:A=0
Fn13876(m,A,9067687,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
o:g=Fn13258(m,base.I32_wrap_i64(e+v))
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if g==0{goto u
}
B=1
ai=Fn13262(m,g,B,B)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai== -1{goto v
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=g
k= *_i64(a,uint32(b))
f= *_i64(a,uint32(b)+8)
K=k+f
*_u32(a,uint32(g)+20)=uint32(K)
al= *_i32(a,uint32(l1))
C=base.I32_wrap_i64(k)
*_i32(a,uint32(al)+24)=C
am= *_i32(a,uint32(l1))
*_i64(a,uint32(am)+40)=K
an=int32(*_u8(a,uint32(l0)+89))
if an!=0{goto w
}
x:ap= *_i32(a,uint32(l1))
o= *_i32(a,uint32(ap)+16)
if f==0{r=o
goto e
}
L=f&7
if L==0{goto y
}
p=o
N=L
z: *_i32(a,uint32(p+8))=0
E=p+16
O=N-1
if O!=0{p=E
N=O
goto z
}
q=E
P=f& -8
A:if uint64(f)<8{r=q
goto e
}
c=q
Q=P
B:d=0
*_i32(a,uint32(c+120))=d
*_i32(a,uint32(c+104))=d
*_i32(a,uint32(c+88))=d
*_i32(a,uint32(c+72))=d
*_i32(a,uint32(c+56))=d
*_i32(a,uint32(c+40))=d
*_i32(a,uint32(c+24))=d
*_i32(a,uint32(c+8))=d
F=c+128
R=Q-8
if R!=0{c=F
Q=R
goto B
}
r=F
e: *_i64(a,uint32(b))=k-1
if k==0{goto b
}
j=r
C:aI= *_i64(a,uint32(l0)+80)
aq= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(j+8))=aq
*_i64(a,uint32(j))=aI
S= *_i64(a,uint32(b))
*_i64(a,uint32(b))=S-1
if S!=0{j=j+16
goto C
}
goto b
u: *_i32(a,uint32(l1)+8)=1
goto b
v:Fn11415(m,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
w:D= *_i32(a,uint32(i))
ao= *_i32(a,uint32(D))
*_i32(a,uint32(D))=ao+C
goto x
y:q=o
P=f
goto A
p: *_i32(a,uint32(l1)+8)=1
goto b
q:Fn11415(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
r:G= *_i32(a,uint32(i))
aw= *_i32(a,uint32(G))
ax= *_i32(a,uint32(b))
*_i32(a,uint32(G))=aw+ax
ay= *_i32(a,uint32(l1))
H=ay
goto s
l: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
}
func Fn8603(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,ar,as,c,N,at,O,P,d,au,av,e,Q,aw,t,ax int32
var R,u,S,p,q,T,ay,az,U,v,V,w,b,aA,aB,h int32
var r,aC,W,aD,X,Y,Z,aa,x,aE,i,y,aF,aG,z,aH int32
var aI,aJ,aK,ab,n,aL,aM,ac,aN,aO,A,aP,aQ,aR,ad,aS int32
var j,aT,aU,k,B,aV,C,aW,ae,aX,D,E,g,aY,aZ,l int32
var F,a0,G,a1,af,a2,H,I,J,o,a3,a4,a5,a6,a7,ag int32
var K,a8,ah,a9,ba,bb,f,ai,aj,bc,bd,ak,be,al,bf,am int32
var bg,bh,bi,bj,bk,an,bl,bm,bn,bo,bp,bq,L,br,bs,ao int32
var s int32
var ap,bt,bu int64
aq=m.G0
ar=m.G4
if aq-ar<65536{goto s
}
as=m.G0
c=as-16
m.G0=c
N= *_i32(a,uint32(l1)+20)
if N!=0{goto t
}
u:s=1
d:m.G0=c+16
return s
s:base.Wasm_trap_unreachable()
for{}
t:at= *_i32(a,uint32(l1)+16)
O=0
P=N
d=at
v:au=int32(*_u8(a,uint32(l1)+8))
if au&4!=0{goto w
}
av= *_i32(a,uint32(d)+24)
e=av
Q=d+32
x:aw=int32(*_u8(a,uint32(d)+8))
if aw==0{goto c
}
if e!=0{goto y
}
g=Fn13301(m,l0,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if g==0{goto e
}
aZ=int32(*_u8(a,uint32(g)+9))
if aZ==0{goto c
}
l= *_i32(a,uint32(g))
F= *_i32(a,uint32(l))
a0=int32(*_u8(a,uint32(g)+8))
if a0!=10{goto z
}
if F!=1{goto A
}
G= *_i32(a,uint32(l)+8)
a1= *_i32(a,uint32(l)+12)
af= *_i32(a,uint32(l)+16)
*_i32(a,uint32(g)+8)=af
*_i32(a,uint32(g)+4)=a1
*_i32(a,uint32(g))=G
if af&65280==0{goto c
}
a2= *_i32(a,uint32(G))
H=a2
I=G
i: *_i32(a,uint32(I))=H+1
c:ao=P-1
if ao!=0{O=e
P=ao
d=Q
goto v
}
goto u
w:e=O
Q=d+16
goto x
j:Fn13803(m,c)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto c
f:if L!=0{goto j
}
Fn13803(m,c)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
s=0
goto d
B:bn= *_i32(a,uint32(b))
bo= *_i32(a,uint32(f))
bp=Fn8603(m,bn,bo)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
L=bp
goto f
e:Fn12079(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
s=0
goto d
b: *_i32(a,uint32(c)+8)=0
ag=int32(*_u8(a,uint32(h)+8))
if ag==8{goto C
}
f=h
ai=ag
D:if ai&255==7{goto E
}
bf=int32(*_u8(a,uint32(f)+9))
if bf!=0{goto F
}
G:bh= *_i32(a,uint32(b))
bi=Fn13301(m,bh,f)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto j
}
bk=int32(*_u8(a,uint32(f)+9))
if bk==0{goto e
}
an= *_i32(a,uint32(f))
bl= *_i32(a,uint32(an))
*_i32(a,uint32(an))=bl-1
goto e
g:if J&255!=7{goto b
}
o= *_i32(a,uint32(b))
a3= *_i32(a,uint32(o))
if uint32(a3)<2{goto b
}
a4=Fn13279(m,o)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=a4
a6=int32(*_u8(a,uint32(o)+4))
if a6&64!=0{goto b
}
a7= *_i32(a,uint32(o))
*_i32(a,uint32(o))=a7-1
goto b
y:t= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l0)+12)
ap= *_i64(a,uint32(e)+8)
R= *_i32(a,uint32(t+(ax|base.I32_wrap_i64(ap))<<2))
if R== -1{goto H
}
u=R+t
S= *_i32(a,uint32(u)+24)
if S==e{w=u
goto k
}
p=u
q=S
I:bt= *_i64(a,uint32(p)+16)
if bt!=ap{goto h
}
if q==0{goto h
}
T= *_i32(a,uint32(q)+16)
ay= *_i32(a,uint32(e)+16)
if T!=ay{goto h
}
az=Fn37983(m,q+20,e+20,T)
a=m.M
if az==0{w=p
goto k
}
h:U= *_i32(a,uint32(p)+12)
if U== -1{goto J
}
v=U+t
V= *_i32(a,uint32(v)+24)
if V!=e{p=v
q=V
goto I
}
w=v
k:b=w
l:if b!=0{goto K
}
j=Fn13285(m,l0,e,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=int32(*_u8(a,uint32(j)+9))
if aU==0{goto m
}
k= *_i32(a,uint32(j))
B= *_i32(a,uint32(k))
aV=int32(*_u8(a,uint32(j)+8))
if aV!=10{goto L
}
if B!=1{goto M
}
C= *_i32(a,uint32(k)+8)
aW= *_i32(a,uint32(k)+12)
ae= *_i32(a,uint32(k)+16)
*_i32(a,uint32(j)+8)=ae
*_i32(a,uint32(j)+4)=aW
*_i32(a,uint32(j))=C
if ae&65280==0{goto m
}
aX= *_i32(a,uint32(C))
D=aX
E=C
n: *_i32(a,uint32(E))=D+1
m:goto c
H:b=0
goto l
J:b=0
goto l
K:aA=int32(*_u8(a,uint32(d)+8))
if aA==10{goto N
}
h=d
O:r=int32(*_u8(a,uint32(b)+8))
aC=base.B2i32(r!=10)
if aC==0{goto P
}
X=r
Y=b
Q:Z=0
aa=1
if X&255!=7{i=Z
y=aa
goto o
}
x= *_i32(a,uint32(Y))
if x==0{i=Z
y=aa
goto o
}
aE=int32(*_u8(a,uint32(x)+4))
if aE&32!=0{goto R
}
i=x
y=0
o:if d!=b{goto p
}
if r!=10{goto p
}
aF= *_i32(a,uint32(b))
aG=int32(*_u8(a,uint32(aF)))
if aG&1==0{goto q
}
R:z=0
Fn13876(m,z,9037408,z)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
s=z
goto d
N:aB= *_i32(a,uint32(d))
h=aB+8
goto O
P:W= *_i32(a,uint32(b))
aD=int32(*_u8(a,uint32(W)+16))
X=aD
Y=W+8
goto Q
r:ab=int32(*_u8(a,uint32(b)+8))
if ab!=10{J=ab
goto g
}
n= *_i32(a,uint32(b))
aL= *_i32(a,uint32(n)+8)
bu= *_i64(a,uint32(n)+12)
*_i64(a,uint32(b)+4)=bu
*_i32(a,uint32(b))=aL
aM= *_i32(a,uint32(n))
ac=aM-1
*_i32(a,uint32(n))=ac
if ac==0{goto S
}
A= *_i32(a,uint32(b)+8)
if A&255==7{goto T
}
if A&65280==0{J=A
goto g
}
ad= *_i32(a,uint32(b))
aS= *_i32(a,uint32(ad))
*_i32(a,uint32(ad))=aS+1
goto b
q:Fn13650(m,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto r
p:if r!=1{goto q
}
Fn13650(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn11566(m,b)
a=m.M
aJ=m.ExcPending
if aJ==0{goto r
}
a:return 0
S:Fn11458(m,n)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=int32(*_u8(a,uint32(b)+8))
J=aO
goto g
T:aP= *_i32(a,uint32(b))
aQ=Fn13279(m,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aQ
goto b
L:D=B
E=k
goto n
M:D=B
E=k
goto n
z:H=F
I=l
goto i
A:H=F
I=l
goto i
C:K= *_i32(a,uint32(h))
a8= *_i32(a,uint32(h)+4)
ah= *_i32(a,uint32(h)+8)
*_i32(a,uint32(c)+8)=ah
*_i32(a,uint32(c)+4)=a8
*_i32(a,uint32(c))=K
if ah&65280!=0{goto U
}
V:Fn13650(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb=int32(*_u8(a,uint32(c)+8))
f=c
ai=bb
goto D
U:a9= *_i32(a,uint32(K))
*_i32(a,uint32(K))=a9+1
goto V
E:if y!=0{goto B
}
aj= *_i32(a,uint32(i)+4)
if aj&64==0{goto W
}
X:bc= *_i32(a,uint32(b))
bd= *_i32(a,uint32(f))
ak=Fn8603(m,bc,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
al= *_i32(a,uint32(i)+4)
if al&64!=0{L=ak
goto f
}
*_i32(a,uint32(i)+4)=al& -97
L=ak
goto f
W: *_i32(a,uint32(i)+4)=aj|32
goto X
F:am= *_i32(a,uint32(f))
bg= *_i32(a,uint32(am))
*_i32(a,uint32(am))=bg+1
goto G
}
func Fn8795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,b,I,ah,ai,h,aj,d,ak,J,al,am,K,an,L,ao int32
var ap,N,aq,i,k,c,x,O,y,z,A,ar,as,at,au,P int32
var Q,B,R,av,aw,q,l,S,ax,ay,az,T,aA,f,aB,aC int32
var aD,aE,U,aF,r,V,W,s,aG,C,aH,t,aI,aJ,e,D int32
var g,aK,aL,aM,aN,X,aO,E,F,Y,u,aP,n,aQ,aR,o int32
var v,Z,aa,ab,w,G,aS,j,p,aT,ac,aU,ad,ae,H,aV int32
var aW,aX,af int32
_,_,_=ao,aB,aK
ag=m.G0
b=ag-16
m.G0=b
*_i32(a,uint32(b)+12)=0
I=Fn14082(m,l1,8685424)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if I==0{goto k
}
h=Fn11162(m,I,9137603)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=Fn11454(m,4096)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if l0!=3{goto l
}
K=Fn11211(m,h,d,4096)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if K<=0{H=d
goto e
}
L=K
m:ao=Fn10962(m,d,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
N=Fn11211(m,h,d,4096)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if 0<N{L=N
goto m
}
H=d
e:aV=Fn11207(m,h,3)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn11415(m,H)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
af=aV
n:m.G0=b+16
return af
a:return 0
k: *_i32(a,uint32(b))=l1
Fn10898(m,0,2,9158728,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l3)+8)=2
af= -1
goto n
b:g= *_i32(a,uint32(b)+12)
if g!=0{goto o
}
aR= *(*int32)(unsafe.Add(a,_consts[41]))
ad=aR
ae=6
p: *_i32(a,uint32(l3)+8)=ae
*_i32(a,uint32(l3))=ad
H=e
goto e
q:k=d
x=d
y=d-1
A=4096
i=k
c=x
O=y
z=A
f:ar= *_i32(a,uint32(b)+12)
as=int32(*_u8(a,uint32(i+ar-1)))
if as==10{goto g
}
at=Fn11213(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto g
}
P= *_i32(a,uint32(b)+12)
Q=P+(i-c)
B=Q+4096
if uint32(z)<uint32(B){goto r
}
q=i+P
l=c
S=z
s:ax=Fn11221(m,h,q,4096,b+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{goto t
}
k=q
x=l
y=l-1
A=S
i=k
c=x
O=y
z=A
goto f
l:J=1
al=Fn11221(m,h,d,4096,b+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{e=d
D=J
goto b
}
goto q
t:e=l
D=base.B2i32(q==l)
goto b
g:if i!=c{goto u
}
aA= *_i32(a,uint32(b)+12)
f=aA
v:switch l0-1{case 0:goto w
case 1:goto x
default:t=f
}
c: *_i32(a,uint32(b)+12)=t
aI=Fn11221(m,h,c,4096,b+12)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{k=c
i=k
goto f
}
e=c
D=J
goto b
r: *_i32(a,uint32(b)+12)=Q
R=Fn11463(m,c,B)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b)+12)
q=R+aw
l=R
S=B
goto s
u:az= *_i32(a,uint32(b)+12)
T=az+(i-c)
*_i32(a,uint32(b)+12)=T
f=T
goto v
x:if f!=0{goto y
}
z:s=0
A:if s!=f{goto B
}
C=f
C:Fn11572(m,l2,c,C)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
t=C
goto c
w:aB=Fn10962(m,c,f)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[42]))
if aD==0{goto D
}
aE= *(*int32)(unsafe.Add(a,_consts[43]))
U=aE
E:if 0<U{t=f
goto c
}
Fn11078(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
t=f
goto c
D:U=0
goto E
y:r=f
F:V=int32(*_u8(a,uint32(r+O)))
if base.B2i32(5<=uint32(V-9))&base.B2i32(V!=32)!=0{s=r
goto A
}
W=r-1
if W!=0{r=W
goto F
}
goto z
B:aG=0
*_u8(a,uint32(s+c))=uint8(aG)
C=s
goto C
h:if w!=G{goto G
}
j=G
H: *_i32(a,uint32(b)+12)=j
p=Fn11462(m,(j+28)&-8)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
*_i32(a,uint32(p)+16)=j
*_i64(a,uint32(p)+8)=0
*_i64(a,uint32(p))=94489280513
ac=p+20
if j!=0{goto I
}
J:aU=0
*_u8(a,uint32(j+ac))=uint8(aU)
ad=p
ae=262
goto p
i:w=0
G=ab
goto h
d:v=o
K:Z=int32(*_u8(a,uint32(v+(e-1))))
if base.B2i32(5<=uint32(Z-9))&base.B2i32(Z!=32)!=0{w=v
G=o
goto h
}
aa=v-1
if aa!=0{v=aa
goto K
}
ab=o
goto i
o:if D!=0{o=g
goto d
}
switch l0-1{case 0:goto L
case 1:goto M
default:}
j: *_i32(a,uint32(b)+12)=g
o=g
goto d
M:E=g
N:F=E-1
Y=int32(*_u8(a,uint32(F+e)))
if base.B2i32(5<=uint32(Y-9))&base.B2i32(Y!=32)!=0{u=E
goto O
}
if F!=0{E=F
goto N
}
u=0
O:if g!=u{goto P
}
n=g
Q:Fn11572(m,l2,e,n)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(b)+12)=n
if n!=0{o=n
goto d
}
ab=0
goto i
L:aK=Fn10962(m,e,g)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *(*int32)(unsafe.Add(a,_consts[42]))
if aM==0{goto R
}
aN= *(*int32)(unsafe.Add(a,_consts[43]))
X=aN
S:if 0<X{goto j
}
Fn11078(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto j
R:X=0
goto S
P:aP=0
*_u8(a,uint32(e+u))=uint8(aP)
n=u
goto Q
G:aS=0
*_u8(a,uint32(w+e))=uint8(aS)
j=w
goto H
I:base.MemoryCopy(m,ac,e,j)
goto J
}
func Fn9338(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,X,b,D,t,Y,j,Z,E,aa,ab,ac,u,v,w,F int32
var ad,k,l,ae,af,G,n,H,e,g,f,x,ag,ah,ai,y int32
var aj,z,A,ak,al,I,am,J,an,K,o,L,ao,B,N,ap int32
var aq,h,O,P,ar,C,as,c,p,at,au,i,av,aw,ax,Q int32
var q,ay,az,aA,R,S,aB,d,aC,aD,T,U,aE,aF,aG,aH int32
var aI,aJ,r,aK,aL,V,W,aM int32
var aN,aO,aP,aQ int64
s=0
X=m.G0
b=X-16
m.G0=b
D=1
t= *_i32(a,uint32(l0)+28)
if uint32(t)<=uint32(D){goto k
}
j=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==4{goto l
}
E=1
aa=Fn11526(m,j,b+8,E)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto f
}
u=j
v=9
w=E
g:F=0
Fn11503(m,v,w,F,F,u)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
h:m.G0=b+16
return
m:k=t-1
l=k<<2
if 32769<=uint32(l){goto n
}
G=b-(l+15)&-16
m.G0=G
n=G
o:H=l0- -64
e=H
g=n
f=0
p:x=int32(*_u8(a,uint32(e+8)))
if x==7{goto q
}
if x!=6{goto r
}
z= *_i32(a,uint32(e))
*_i32(a,uint32(g))=z
if z==0{goto d
}
A=z
s:ak= *_i32(a,uint32(A)+16)
al=Fn37997(m,A+20)
a=m.M
if ak==al{goto d
}
t:if f!=0{goto u
}
I=27
v:am=int32(*_u8(a,uint32(e+8)))
if am==6{goto w
}
J=I
x:Fn11508(m,f+2,J,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:if uint32(l)<32769{goto h
}
Fn11415(m,n)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto h
k:Fn11502(m,2,-1)
a=m.M
Y=m.ExcPending
if Y==0{u=s
v=D
w=s
goto g
}
a:return
f:ac=int32(*_u8(a,uint32(l0)+27))
if ac&8==0{goto m
}
u=j
v=10
w=t
goto g
l:aN= *_i64(a,uint32(j))
*_i64(a,uint32(b)+8)=aN
goto f
n:ae=Fn11462(m,l)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
n=ae
goto o
y:o=s
z:L=H+o<<4
ao=int32(*_u8(a,uint32(L)+8))
switch ao-1{case 0:goto A
default:case 6:goto B
}
aP= *_i64(a,uint32(b)+8)
aE= *_i32(a,uint32(n+o<<2))
aF=Fn9339(m,aP,aE)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
r=aF
C:aK= *(*int32)(unsafe.Add(a,_consts[35]))
if aK!=0{goto b
}
if r==0{goto e
}
*_i32(a,uint32(l1))=r
aL= *_i32(a,uint32(r)+4)
if aL&64!=0{goto D
}
V=262
E: *_i32(a,uint32(l1)+8)=V
goto b
i:goto y
q:if f!=0{goto F
}
if k==1{goto i
}
ah= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=ah
Fn13879(m,8758554,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
F:Fn11508(m,f+2,5,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
d:K=f+1
if k!=K{e=e+16
g=g+4
f=K
goto p
}
goto i
r:if x==1{goto G
}
y=Fn11520(m,e,f+2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(g))=y
if y!=0{A=y
goto s
}
goto t
G: *_i32(a,uint32(g))=0
goto d
u:I=5
goto v
w:J=16
goto x
H: *_i32(a,uint32(l1)+8)=2
goto b
e:W=o+1
if W!=k{o=W
goto z
}
goto H
A:aQ= *_i64(a,uint32(b)+8)
aH= *(*int32)(unsafe.Add(a,_consts[41]))
aI=Fn9339(m,aQ,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
r=aI
goto C
B:B= *_i32(a,uint32(L))
N= *_i32(a,uint32(B)+20)
if N==0{goto e
}
ap= *_i32(a,uint32(B)+8)
aq= *_i32(a,uint32(B)+16)
h=aq
O=N
I:P=int32(*_u8(a,uint32(h+8)))
if P==0{goto j
}
aO= *_i64(a,uint32(b)+8)
if P==6{goto J
}
C=Fn13649(m,h)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if C==0{d=0
goto c
}
c=C
p=C
K:at= *_i32(a,uint32(p)+16)
au=Fn37997(m,p+20)
a=m.M
if at!=au{goto L
}
q=Fn9339(m,aO,p)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if c==0{d=q
goto c
}
az=int32(*_u8(a,uint32(c)+4))
if az&64!=0{d=q
goto c
}
aA= *_i32(a,uint32(c))
R=aA-1
*_i32(a,uint32(c))=R
if R!=0{d=q
goto c
}
S=q
M:Fn11415(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=S
c:aC= *(*int32)(unsafe.Add(a,_consts[35]))
if aC!=0{goto b
}
if d==0{goto j
}
*_i32(a,uint32(l1))=d
aD= *_i32(a,uint32(d)+4)
if aD&64!=0{goto N
}
T=262
O: *_i32(a,uint32(l1)+8)=T
goto b
j:U=O-1
if U!=0{h=h+(32-ap<<2&16)
O=U
goto I
}
goto e
J:ar= *_i32(a,uint32(h))
c=0
p=ar
goto K
L:i=0
Fn11511(m,2,8582139,i)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if c==0{d=i
goto c
}
aw=int32(*_u8(a,uint32(c)+4))
if aw&64!=0{d=i
goto c
}
ax= *_i32(a,uint32(c))
Q=ax-1
*_i32(a,uint32(c))=Q
if Q==0{S=i
goto M
}
d=i
goto c
N:T=6
goto O
D:V=6
goto E
}
func Fn10705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var q,c,r,s,t,u,v,w,x,J,K,L,N,O,P,Q int64
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag int64
var ah,ai,aj,ak,al,am,an,ao,ap,aq,b,ar,as,at,au,av int64
var d int64
var aw,g,l,ax,y,k,z,e,f,h,i,j,n,ay,A,az int32
var aA,B,C,aB,aC,D,aD,aE,o,aF,E,F,G,H,aG,aH int32
var p,aI,I int32
q=0
aw=m.G0
g=aw-16
m.G0=g
if l2==0{goto d
}
if uint32(l4)<=uint32(l2){goto d
}
l=0
Fn10898(m,l,2,8513877,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
I=l
f: *_i32(a,uint32(l3))=I
m.G0=g+16
return
d:y= *_i32(a,uint32(l1)+84)
if y&32!=0{goto g
}
switch l4-1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
default:d=q
case 7:goto l
}
b: *_i64(a,uint32(l0))=d
m:p=4
e: *_i32(a,uint32(l0)+8)=p
aI= *_i32(a,uint32(l3))
I=aI+l4
goto f
c:return
g:k= *_i32(a,uint32(l1)+96)
switch l4-1{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
case 7:goto u
default:b=q
}
a:if y&64!=0{goto v
}
if base.B2i32(8<=uint32(l4))&base.B2i32(b<0)==0{goto w
}
C=Fn13718(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
*_i32(a,uint32(l0))=C
aC=int32(*_u8(a,uint32(C)+4))
if aC&64!=0{goto x
}
D=262
y:p=D
goto e
n:ay= *_i32(a,uint32(l3))
aq=int64(*_u8(a,uint32(ay)))
b=aq
goto a
o:n= *_i32(a,uint32(l3))
if k==16{goto z
}
ap=int64(*_u16(a,uint32(n)))
b=ap
goto a
p:j= *_i32(a,uint32(l3))
if k==16{goto A
}
al=int64(*_u16(a,uint32(j)))
am=int64(*_u8(a,uint32(j)+2))
b=al|am<<16
goto a
q:i= *_i32(a,uint32(l3))
if k==16{goto B
}
ah=int64(*_u32(a,uint32(i)))
b=ah
goto a
r:h= *_i32(a,uint32(l3))
Y=int64(*_u8(a,uint32(h)+3))
Z=int64(*_u8(a,uint32(h)+4))
aa=int64(*_u8(a,uint32(h)+2))
ab=int64(*_u8(a,uint32(h)+1))
ac=int64(*_u8(a,uint32(h)))
b=Y<<8|Z|aa<<16|ab<<24|ac<<32
goto a
s:f= *_i32(a,uint32(l3))
S=int64(*_u8(a,uint32(f)+4))
T=int64(*_u8(a,uint32(f)+5))
U=int64(*_u8(a,uint32(f)+3))
V=int64(*_u8(a,uint32(f)+2))
W=int64(*_u8(a,uint32(f)+1))
X=int64(*_u8(a,uint32(f)))
b=S<<8|T|U<<16|V<<24|W<<32|X<<40
goto a
t:e= *_i32(a,uint32(l3))
K=int64(*_u8(a,uint32(e)+5))
L=int64(*_u8(a,uint32(e)+6))
N=int64(*_u8(a,uint32(e)+4))
O=int64(*_u8(a,uint32(e)+3))
P=int64(*_u8(a,uint32(e)+2))
Q=int64(*_u8(a,uint32(e)+1))
R=int64(*_u8(a,uint32(e)))
b=K<<8|L|N<<16|O<<24|P<<32|Q<<40|R<<48
goto a
u:z= *_i32(a,uint32(l3))
if k!=16{J= *_i64(a,uint32(z))
b=J
goto a
}
c= *_i64(a,uint32(z))
r=56
s=65280
t=40
u=16711680
v=24
w=4278190080
x=8
b=c<<(uint(r)%64)|c&s<<(uint(t)%64)|(c&u<<(uint(v)%64)|c&w<<(uint(x)%64))|(int64(uint64(c)>>(uint(x)%64))&w|int64(uint64(c)>>(uint(v)%64))&u|(int64(uint64(c)>>(uint(t)%64))&s|int64(uint64(c)>>(uint(r)%64))))
goto a
B:ad=int64(*_u8(a,uint32(i)+3))
ae=int64(*_u8(a,uint32(i)+2))
af=int64(*_u8(a,uint32(i)+1))
ag=int64(*_u8(a,uint32(i)))
b=ad|ae<<8|af<<16|ag<<24
goto a
A:ai=int64(*_u8(a,uint32(j)+2))
aj=int64(*_u8(a,uint32(j)+1))
ak=int64(*_u8(a,uint32(j)))
b=ai|aj<<8|ak<<16
goto a
z:an=int64(*_u8(a,uint32(n)+1))
ao=int64(*_u8(a,uint32(n)))
b=an|ao<<8
goto a
v:ar= *_i64(a,uint32(l1)+48)
*_i64(a,uint32(g)+8)=b
*_u32(a,uint32(g))=uint32(ar)
A=Fn13852(m,0,8442088,g)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
*_i32(a,uint32(l0))=A
aA=int32(*_u8(a,uint32(A)+4))
if aA&64!=0{goto C
}
B=262
D:p=B
goto e
C:B=6
goto D
w: *_i64(a,uint32(l0))=b
goto m
x:D=6
goto y
h:aH= *_i32(a,uint32(l3))
av=int64(*_i8(a,uint32(aH)))
d=av
goto b
i:aG= *_i32(a,uint32(l3))
au=int64(*_i16(a,uint32(aG)))
d=au
goto b
j:o= *_i32(a,uint32(l3))
aF=int32(*_u8(a,uint32(o)+1))
E=aF<<8
F=int32(*_i8(a,uint32(o)+2))
G=F&255<<16
H=int32(*_u8(a,uint32(o)))
if F<0{goto E
}
d=base.I64_extend_i32_s(H|G|E)
goto b
k:aE= *_i32(a,uint32(l3))
at=int64(*_i32(a,uint32(aE)))
d=at
goto b
l:aD= *_i32(a,uint32(l3))
as= *_i64(a,uint32(aD))
d=as
goto b
E:d=base.I64_extend_i32_s(H|E|G| -16777216)
goto b
}
func Fn10773(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var u,aa,ab,ac,b,v,c,ad,ae,af,ag,ah,ai,aj,ak,al int32
var h,am,k,l,w,x,n,an,y,z,A,B,ao,ap,aq,ar int32
var as,at,C,au,av,aw,ax,o,D,E,ay,F,az,aA,G,aB int32
var H,I,J,p,f,i,q,g,K,r,aC,L,s,aD,N,O int32
var aE,aF,aG,P,aH,aI,Q,aJ,R,aK,aL,aM,aN,aO,aP,aQ int32
var aR,aS,aT,S,aU,aV,aW,T,aX,aY,aZ,a0,a1,a2,e,a3 int32
var U,a4,j int32
var d,t,V,W,X,Y,a5,a6,a7,a8,a9,ba,bb,Z int64
u=l4
aa=m.G0
ab=m.G4
if aa-ab<65536{goto g
}
ac=m.G0
b=ac-608
m.G0=b
v=1
if l3==0{j=v
goto c
}
c= *_i32(a,uint32(l1)+24)
if c==0{j=v
goto c
}
*_i32(a,uint32(l3))=0
ad= *_i32(a,uint32(l0)+8)
ae= *_i32(a,uint32(ad)+44)
m.T0[ae].(func(*base.Module,int32))(m,b+4)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+48)=1
*_u8(a,uint32(b)+40)=uint8(u)
ag= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(b)+16)=ag
ah= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+44)=ah
ai= *_i32(a,uint32(l1)+24)
aj= *_i32(a,uint32(ai)+44)
*_i32(a,uint32(b)+36)=aj
ak= *_i32(a,uint32(b)+12)
al= *_i32(a,uint32(ak))
h=m.T0[al].(func(*base.Module,int32,int32)int32)(m,l0,b+4)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
k=int32(*_u8(a,uint32(b)+20))
l=1
w=base.B2i32(h==l)
if h==l{p=k
f=h
i=w
q=l
goto f
}
x=1
if k&x!=0{p=k
f=h
i=w
q=x
goto f
}
n=0
d=0
h:if n!=0{goto i
}
if uint64(d)<=1023{goto j
}
t=d+1024
y=1024
k:V=t<<3
if 4294967295<uint64(V){goto l
}
z=y
W=V
X=t
m:A=base.I32_wrap_i64(W)
B= *_i32(a,uint32(l3))
if B!=0{goto n
}
ar= *(*int32)(unsafe.Add(a,_consts[44]))
as=m.T0[ar].(func(*base.Module,int32)int32)(m,A)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
o=as
o: *_i32(a,uint32(l3))=o
D=z
E=o
Y=X
p:ay= *_i32(a,uint32(c)+32)
a5= *_i64(a,uint32(b)+28)
*_i64(a,uint32(E+ay<<3))=a5
a6= *_i64(a,uint32(c)+32)
*_i64(a,uint32(c)+32)=a6+1
*_i32(a,uint32(b)+28)=0
F=D-1
az= *_i32(a,uint32(b)+12)
aA= *_i32(a,uint32(az))
G=m.T0[aA].(func(*base.Module,int32,int32)int32)(m,l0,b+4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
H=1
I=base.B2i32(G==H)
J=int32(*_u8(a,uint32(b)+20))
if I|J&H==0{n=F
d=Y
goto h
}
p=J
f=G
i=I
q=base.B2i32(F==0)
f:if u!=0{goto q
}
g=36
r:K=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if K!=1{goto d
}
r= *(*int32)(unsafe.Add(a,_consts[46]))
if r==0{goto d
}
aC= *_i32(a,uint32(r))
if g==aC{goto d
}
L=r+g<<3
a7= *_i64(a,uint32(L)+8)
a8= *_i64(a,uint32(c)+32)
*_i64(a,uint32(L)+8)=a7+a8
d:if K==0{goto e
}
s= *_i32(a,uint32(l0)+788)
if s==0{goto e
}
aD= *_i32(a,uint32(s))
if g==aD{goto e
}
N=s+g<<3
a9= *_i64(a,uint32(N)+8)
ba= *_i64(a,uint32(c)+32)
*_i64(a,uint32(N)+8)=a9+ba
e:if p&1!=0{goto s
}
t:if i!=0{goto u
}
v:if q==0{goto w
}
x:aS= *_i32(a,uint32(l0)+88)
aT= *_i32(a,uint32(aS)+4)
if aT&8!=0{goto y
}
S=1
z:aU= *_i32(a,uint32(l0)+704)
aV= *_i32(a,uint32(aU)+4)
m.T0[aV].(func(*base.Module,int32,int32))(m,l0+700,S)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if i==0{e=f
goto b
}
T= *_i32(a,uint32(b)+568)
if T!=0{goto A
}
a0= *_i32(a,uint32(c)+608)
a1= *_i32(a,uint32(a0))
m.T0[a1].(func(*base.Module,int32))(m,c+52)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
e=f
b:a3= *_i32(a,uint32(b)+12)
U= *_i32(a,uint32(a3)+8)
if U==0{j=e
goto c
}
m.T0[U].(func(*base.Module,int32))(m,b+4)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
j=e
c:m.G0=b+608
return j
g:base.Wasm_trap_unreachable()
for{}
a:return 0
i:an= *_i32(a,uint32(l3))
D=n
E=an
Y=d
goto p
l:C= *_i32(a,uint32(l0)+136)
au= *(*int32)(unsafe.Add(a,_consts[47]))
av= *_i32(a,uint32(C)+556)
aw= *_i32(a,uint32(av)+4)
m.T0[aw].(func(*base.Module,int32,int32,int32,int32))(m,C,2008,9431854,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=1
goto b
j:if d!=0{t=d<<1
y=base.I32_wrap_i64(d)
goto k
}
z=1
W=8
X=1
goto m
n:ao= *(*int32)(unsafe.Add(a,_consts[48]))
ap=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,B,A)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
o=ap
goto o
q:g=37
goto r
s:O= *_i32(a,uint32(l0)+88)
aE= *_i32(a,uint32(O)+24)
aF= *_i32(a,uint32(aE))
m.T0[aF].(func(*base.Module,int32))(m,O)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
P= *_i32(a,uint32(l0)+88)
aH=int32(*_u16(a,uint32(b)+22))
*_i32(a,uint32(P))=aH
aI=int32(*_u16(a,uint32(b)+24))
*_i32(a,uint32(P)+4)=aI
goto t
u:Q= *_i32(a,uint32(l0)+88)
aJ= *_i32(a,uint32(Q)+4)
*_i32(a,uint32(Q)+4)=aJ& -9
goto v
w:bb= *_i64(a,uint32(c)+32)
Z=bb<<3
if 4294967296<=uint64(Z){goto B
}
aO= *_i32(a,uint32(l3))
aP= *(*int32)(unsafe.Add(a,_consts[48]))
aQ=m.T0[aP].(func(*base.Module,int32,int32)int32)(m,aO,base.I32_wrap_i64(Z))
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(l3))=aQ
goto x
B:R= *_i32(a,uint32(l0)+136)
aK= *(*int32)(unsafe.Add(a,_consts[47]))
aL= *_i32(a,uint32(R)+556)
aM= *_i32(a,uint32(aL)+4)
m.T0[aM].(func(*base.Module,int32,int32,int32,int32))(m,R,2008,9431854,aK)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
e=1
goto b
y:S=5
goto z
A:aX= *_i32(a,uint32(c)+608)
aY= *_i32(a,uint32(aX)+4)
m.T0[aY].(func(*base.Module,int32,int32,int32,int32))(m,c+52,T,b+561,b+48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e=f
goto b
}
func Fn11428(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var L,N,O,P,r,d,s,t,u,c,h,i,e,v,w,x int32
var y,z,j,Q,R,k,S,A,T,U,V,f,B,W,C,g int32
var X,D,Y,E,Z,F,aa,ab,b,G,ac,ad,ae,H,af,l int32
var I,n,ag,o,ah,ai,p,aj,ak,al,am,an int32
var ao,ap,J,aq,K,ar,q int64
var as float64
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
m.G0=O-32
P= *_i32(a,uint32(l1)+16)
r=P+l3
*_i32(a,uint32(l1)+16)=r
d=l1+368
if l3==1{goto j
}
t=l2&63
u=6
c=int32(uint32(l2)>>(uint(u)%32))
h=l2+l3
i=h-1
e=int32(uint32(i)>>(uint(u)%32))
if c!=e{goto k
}
z=d+c<<3
ar= *_i64(a,uint32(z))
q= -1
*_i64(a,uint32(z))=ar&(q<<(uint(base.I64_extend_i32_u(t))%64)&int64(uint64(q)>>(uint(base.I64_extend_i32_u(i^-1))%64))^q)
j=h
e: *_i32(a,uint32(l1+l2<<2)+432)=0
Q= *_i32(a,uint32(l1)+20)
if j==Q{goto l
}
m:R= *_i32(a,uint32(l0)+180)
if l1==R{goto c
}
if r!=511{goto c
}
k= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(k)+8)
if l1==S{goto n
}
Fn11412(m,9034478)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:base.Wasm_trap_unreachable()
for{}
b:an=m.G0
m.G0=an+32
return
j:s=d+int32(uint32(l2)>>3)&536870904
ao= *_i64(a,uint32(s))
*_i64(a,uint32(s))=ao&base.I64_rotl(int64(-2),base.I64_extend_i32_u(l2))
j=l2+1
goto e
k:v=c<<3
w=d+v
ap= *_i64(a,uint32(w))
J= -1
*_i64(a,uint32(w))=ap&(J<<(uint(base.I64_extend_i32_u(t))%64)^J)
if c+1==e{goto f
}
x=(e+(c^ -1))<<3
if x==0{goto f
}
base.MemoryFill(m,l1+v+376,int32(0),x)
f:y=d+e<<3
aq= *_i64(a,uint32(y))
K= -1
*_i64(a,uint32(y))=aq&(int64(uint64(K)>>(uint(base.I64_extend_i32_u(i^-1))%64))^K)
j=h
goto e
l: *_i32(a,uint32(l1)+20)=l2
goto m
o:Fn11412(m,9034478)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
p:Fn11412(m,9034478)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:goto b
g: *_i32(a,uint32(G))=l1
goto c
q:Fn38023(m,b)
a=m.M
goto g
d:p= *_i32(a,uint32(l0)+4)
if p!=0{goto r
}
Fn38023(m,l1)
a=m.M
goto b
h:ac= *_i32(a,uint32(l1)+24)
ad= *_i32(a,uint32(b)+24)
if uint32(ad)<uint32(ac){goto d
}
ae= *_i32(a,uint32(b)+12)
H=ae^(b+12)
af= *_i32(a,uint32(l0)+16)
l=H^af
I=8
n=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(l,I)
if n&2097151!=0{goto p
}
ag= *_i32(a,uint32(b)+4)
if ag!=n{goto o
}
*_i32(a,uint32(l1)+4)=n
*_i32(a,uint32(l1)+12)=H^(l1+12)
o= *_i32(a,uint32(l0)+4)
if o==0{goto q
}
ah= *_i32(a,uint32(o)+4)
m.T0[ah].(func(*base.Module,int32,int32,int32))(m,o,b,2097152)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto g
s:Fn11412(m,9034478)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:A= *_i32(a,uint32(l1)+8)
T= *_i32(a,uint32(A)+4)
if T!=l1{goto s
}
*_i32(a,uint32(k)+8)=A
U= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(U)+4)=k
V= *_i32(a,uint32(l0)+188)
f=V-1
*_i32(a,uint32(l0)+188)=f
B= *_i32(a,uint32(l0)+196)
as= *_f64(a,uint32(l0)+200)
if base.F64_lt(base.F64_convert_i32_s(B+f),base.F64_add(as,float64(0.1)))==0{goto t
}
u: *_i32(a,uint32(l0)+196)=B+1
g= *_i32(a,uint32(l0)+184)
*_i32(a,uint32(l0)+184)=l1
*_i32(a,uint32(l1)+4)=g
X= *_i32(a,uint32(l0)+16)
D=8
*_i32(a,uint32(l1)+12)=X^(l1+12)^(int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(g,D))
goto b
v: *_i32(a,uint32(l0)+212)=C+1
goto d
w:Z= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+140)=Z-2097152
F= *_i32(a,uint32(l0)+184)
if F!=0{goto x
}
*_i32(a,uint32(l0)+212)=0
*_i32(a,uint32(l0)+208)=f
goto d
y:Y= *_i32(a,uint32(l0)+140)
*_i32(a,uint32(l0)+140)=Y-2097152
E= *_i32(a,uint32(l0)+184)
if E==0{goto v
}
b=E
G=l0+184
goto h
t:W= *_i32(a,uint32(l0)+208)
if f!=W{goto w
}
C= *_i32(a,uint32(l0)+212)
if C<4{goto y
}
goto u
x:b=F
G=l0+184
goto h
a:return
r:aj= *_i32(a,uint32(p)+4)
m.T0[aj].(func(*base.Module,int32,int32,int32))(m,p,l1,2097152)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
goto b
}
func Fn11879(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var H,b,d,e,I,h,J,K,i,L,j,k,N,v,l,n int32
var o,w,x,y,p,z,q,O,r,A,P,Q,R,s,S,T int32
var t,U,V,W,X,B,Y,Z,aa,ab,C,ac,ad,ae,af,ag int32
var ah,ai,aj,D,ak,al,c,am,f,an,ao,u,g,E,ap,aq int32
var ar,F,as,at,au,av,aw,G,ax,ay,az,aA,aB,aC,aD,aE int32
var aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO int64
_,_,_,_,_,_=Y,ac,ak,as,ax,aB
H=m.G0
b=H-80
m.G0=b
d= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l1)+8)
I=int32(*_u16(a,uint32(e)))
if I!=256{goto b
}
h= *_i32(a,uint32(e)+8)
J=int32(*_u16(a,uint32(h)))
if J!=64{goto b
}
K=int32(*_u8(a,uint32(h)+16))
if K!=6{goto b
}
i= *_i32(a,uint32(h)+8)
L= *(*int32)(unsafe.Add(a,_consts[49]))
j= *_i32(a,uint32(L)+88)
if i==j{goto g
}
k= *_i32(a,uint32(i)+16)
N= *_i32(a,uint32(j)+16)
if k!=N{goto b
}
v=20
l=0
if k==l{q=l
goto h
}
n=i+v
o=j+v
w=k
n:x=int32(*_u8(a,uint32(n)))
y=int32(*_u8(a,uint32(o)))
if x==y{goto o
}
q=x-y
h:if q==0{goto g
}
b:Fn11894(m,e)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r=d
p:A=int32(*_u16(a,uint32(r)))
switch A-512{case 0,1,3:goto i
case 2:goto j
default:}
switch A-768{case 0,2:goto i
case 1:goto j
default:}
R=int32(*_u16(a,uint32(d)))
if R!=256{goto c
}
s= *_i32(a,uint32(d)+8)
S=int32(*_u16(a,uint32(s)))
if S!=64{goto c
}
T=int32(*_u8(a,uint32(s)+16))
if T!=6{goto c
}
t= *_i32(a,uint32(s)+8)
U= *_i32(a,uint32(t)+16)
if U!=7{goto c
}
V= *_i32(a,uint32(t)+20)
W= *_i32(a,uint32(t+23))
if V^1112493127|(W^1397506370)==0{goto q
}
c:X= *(*int32)(unsafe.Add(a,_consts[50]))
B=1
Y=Fn11906(m,b+56,e,B,B)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[16]))
if uint32(b)<=uint32(aa){goto r
}
ab= *(*int32)(unsafe.Add(a,_consts[51]))
C=1
ac=Fn11900(m,b+32,d,C,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn11892(m,ab,b+32,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u16(a,uint32(e)))
if af==256{goto s
}
t:ai=int32(*_u16(a,uint32(d)))
if ai==67{goto d
}
aj=int32(*_u8(a,uint32(b)+32))
if aj==8{goto d
}
D=b+32
ak=Fn11847(m,D,140,D,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:c=Fn11897(m,X)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
f=int32(*_u16(a,uint32(d)))
an=int32(*_u8(a,uint32(b)+32))
if an!=4{goto u
}
u=1
if uint32(f-768)<3{g=u
goto e
}
if f==516{g=u
goto e
}
if f==550{g=u
goto e
}
v:g=0
e:if c==0{goto k
}
E=int32(*_u8(a,uint32(c)+24))
if E!=174{goto w
}
au=33
*_u8(a,uint32(c)+24)=uint8(au)
av= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=av&-2|g
if l0!=0{goto x
}
*_i32(a,uint32(c)+12)= -1
aw=0
*_u8(a,uint32(c)+27)=uint8(aw)
y:G=0
ax=Fn11847(m,G,137,b+32,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l:if l0==0{goto f
}
switch l2{case 0,3:goto z
default:}
f:m.G0=b+80
return
r:Fn11863(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:Fn13872(m,64,9214301,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn13872(m,64,8574013,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:p=1
z=w-p
if z!=0{n=n+p
o=o+p
w=z
goto n
}
q=l
goto h
a:return
A:Fn13872(m,64,8749734,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:goto A
i:P= *_i32(a,uint32(r)+8)
r=P
goto p
s:ag= *_i32(a,uint32(e)+8)
ah=int32(*_u16(a,uint32(ag)))
if ah==64{goto d
}
goto t
u:if uint32(f-768)<3{goto m
}
if f==550{goto m
}
if f!=516{goto v
}
m:Fn13872(m,64,8449537,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:az=Fn11847(m,l0,30,b+56,b+32)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(az)+16)=g
goto l
w:if E!=85{goto k
}
ap=32
*_u8(a,uint32(c)+24)=uint8(ap)
aq= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=aq&-2|g
if l0!=0{goto B
}
*_i32(a,uint32(c)+12)= -1
ar=0
*_u8(a,uint32(c)+27)=uint8(ar)
C:F=0
as=Fn11847(m,F,137,b+32,F)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto l
B:aG= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l0)+16)=aG
aH= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l0)+8)=aH
aI= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0))=aI
goto C
x:aJ= *_i64(a,uint32(b)+72)
*_i64(a,uint32(l0)+16)=aJ
aK= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l0)+8)=aK
aL= *_i64(a,uint32(b)+56)
*_i64(a,uint32(l0))=aL
goto y
z:aM= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+24)=aM
aN= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=aN
aO= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=aO
aB=Fn11887(m,l0,31,b+8,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto f
goto f
}
func Fn11944(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,d,aY,aZ,U,a0,V,W,X,Y,h,Z,aa,ab,p,q int32
var ac,a1,ad,a2,ae,r,af,s,a3,a4,e,t,ag,a5,ah,ai int32
var aj,u,v,ak,a6,al,a7,am,w,an,x,a8,a9,g,ao,ap int32
var ba,aq,ar,as,y,z,at,bb,au,bc,av,A,aw,B,ax,i int32
var C,bd,be,D,bf,bg,ay,az,E,F,bh,G,bi,H,bj,aA int32
var I,bk,aB,bl,f,bm,aC,bn,aD,aE,bo,bp,k,J,bq,aF int32
var K,aG,l,n,aH,br,bs,aI,L,aJ,N,o,aK,bt,b,aL int32
var O,P,aM,Q,aN,aO,R,bu,aP,aQ,aR,aS,bv,bw,aT,bx int32
var S,by,bz,bA,bB,bC,bD,bE,bF,aU,aV,bG,bH,bI,bJ,bK int32
var aW,c int32
var aX,bL,bM,T,bN int64
_=bL
j=m.G0
d=j+ -64
m.G0=d
aY=int32(*_u8(a,uint32(l0)+4))
if aY&32!=0{goto t
}
W= *_i32(a,uint32(l0)+16)
X= *(*int32)(unsafe.Add(a,_consts[49]))
Y= *_i32(a,uint32(X)+260)
h= *_i32(a,uint32(Y)+16)
if W==h{goto u
}
e=W
t=X
v:ag= *_i32(a,uint32(t)+264)
a5= *_i32(a,uint32(ag)+16)
if a5==e{goto w
}
g=e
ao=t
x:ap= *_i32(a,uint32(ao)+84)
ba= *_i32(a,uint32(ap)+16)
if ba!=g{goto d
}
aq=20
ar=l0+aq
as=ap+aq
if ar==as{goto y
}
if g==0{goto i
}
y=ar
z=as
at=g
z:bb=int32(*_u8(a,uint32(y)))
au=int32(*_u8(a,uint32(bb)+uint32(_consts[52])))
bc=int32(*_u8(a,uint32(z)))
av=int32(*_u8(a,uint32(bc)+uint32(_consts[52])))
if au==av{goto A
}
B=au-av
j:if B!=0{goto d
}
ax= *(*int32)(unsafe.Add(a,_consts[14]))
if ax==0{goto e
}
i=ax
B:C= *_i32(a,uint32(i)+16)
bd=int32(*_u8(a,uint32(i)+24))
if bd==8{goto C
}
if C!=0{az=C
goto D
}
D= *_i32(a,uint32(i)+12)
if D!=0{goto E
}
F:ay= *_i32(a,uint32(i)+32)
if ay!=0{i=ay
goto B
}
e:az=0
D:E=az
G:if E!=0{f=E
goto c
}
F=0
Fn13876(m,F,8876329,F)
a=m.M
bh=m.ExcPending
if bh!=0{goto b
}
c=F
a:m.G0=d- -64
return c
c:bm=int32(*_u8(a,uint32(f)+19))
if bm&1==0{goto k
}
aC= *_i32(a,uint32(f)+216)
if aC==0{goto k
}
bn= *(*int32)(unsafe.Add(a,_consts[53]))
aD= *_i32(a,uint32(bn+aC))
if aD!=0{goto H
}
I:bo=Fn11541(m,f)
a=m.M
bp=m.ExcPending
if bp!=0{goto b
}
k=bo
l:aX= *_i64(a,uint32(l1)+8)
if aX==0{goto J
}
T=aX
K:J= *_i32(a,uint32(k)+16)
bq= *_i32(a,uint32(k)+12)
aF= *_i32(a,uint32(J+(bq|base.I32_wrap_i64(T))<<2))
if aF== -1{goto L
}
K=aF+J
aG= *_i32(a,uint32(K)+24)
if aG==l1{N=K
goto m
}
l=K
n=aG
M:bN= *_i64(a,uint32(l)+16)
if bN!=T{goto f
}
if n==0{goto f
}
aH= *_i32(a,uint32(n)+16)
br= *_i32(a,uint32(l1)+16)
if aH!=br{goto f
}
bs=Fn37983(m,n+20,l1+20,aH)
a=m.M
if bs==0{N=l
goto m
}
f:aI= *_i32(a,uint32(l)+12)
if aI== -1{goto N
}
L=aI+J
aJ= *_i32(a,uint32(L)+24)
if aJ!=l1{l=L
n=aJ
goto M
}
N=L
m:o=N
n:if o==0{goto O
}
b= *_i32(a,uint32(o))
aL= *_i32(a,uint32(b)+12)
if aL&1!=0{goto g
}
if aL&4==0{goto P
}
bu= *_i32(a,uint32(b)+24)
if bu==l2{goto g
}
Q:if l3&256!=0{goto R
}
aP= *_i32(a,uint32(b)+12)
if aP&4!=0{goto S
}
aQ=9037322
T:if aP&1!=0{goto U
}
aR=aQ
V: *_i32(a,uint32(d)+56)=l1
*_i32(a,uint32(d)+52)=l0
*_i32(a,uint32(d)+48)=aR
aS=0
Fn13876(m,aS,9198782,j+-16)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
c=aS
goto a
d:aB=Fn12035(m,l0,l3)
a=m.M
bl=m.ExcPending
if bl!=0{goto b
}
if aB!=0{f=aB
goto c
}
c=0
goto a
t:aZ= *(*int32)(unsafe.Add(a,_consts[54]))
U= *_i32(a,uint32(l0))
if uint32(aZ)<=uint32(int32(uint32(U-1)>>2)){goto d
}
a0= *(*int32)(unsafe.Add(a,_consts[53]))
V= *_i32(a,uint32(a0+U))
if V!=0{f=V
goto c
}
goto d
W:if l2==0{goto X
}
aA= *_i32(a,uint32(l2)+8)
if aA!=0{f=aA
goto c
}
I=0
Fn13876(m,I,8485924,I)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
c=I
goto a
Y:if l2!=0{f=l2
goto c
}
G=0
Fn13876(m,G,8876177,G)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
c=G
goto a
u:Z=20
aa=l0+Z
ab=Y+Z
if aa==ab{goto Z
}
if h==0{goto o
}
p=aa
q=ab
ac=h
aa:a1=int32(*_u8(a,uint32(p)))
ad=int32(*_u8(a,uint32(a1)+uint32(_consts[52])))
a2=int32(*_u8(a,uint32(q)))
ae=int32(*_u8(a,uint32(a2)+uint32(_consts[52])))
if ad==ae{goto ab
}
s=ad-ae
p:if s==0{goto Y
}
a3= *_i32(a,uint32(l0)+16)
a4= *(*int32)(unsafe.Add(a,_consts[49]))
e=a3
t=a4
goto v
Z:s=0
goto p
o:s=base.B2i32(uint32(h)<uint32(h))-base.B2i32(uint32(h)<uint32(h))
goto p
ab:r=1
af=ac-r
if af!=0{p=p+r
q=q+r
ac=af
goto aa
}
goto o
w:ah=20
ai=l0+ah
aj=ag+ah
if ai==aj{goto ac
}
if e==0{goto q
}
u=ai
v=aj
ak=e
ad:a6=int32(*_u8(a,uint32(u)))
al=int32(*_u8(a,uint32(a6)+uint32(_consts[52])))
a7=int32(*_u8(a,uint32(v)))
am=int32(*_u8(a,uint32(a7)+uint32(_consts[52])))
if al==am{goto ae
}
x=al-am
r:if x==0{goto W
}
a8= *_i32(a,uint32(l0)+16)
a9= *(*int32)(unsafe.Add(a,_consts[49]))
g=a8
ao=a9
goto x
ac:x=0
goto r
q:x=base.B2i32(uint32(e)<uint32(e))-base.B2i32(uint32(e)<uint32(e))
goto r
ae:w=1
an=ak-w
if an!=0{u=u+w
v=v+w
ak=an
goto ad
}
goto q
y:B=0
goto j
i:B=base.B2i32(uint32(g)<uint32(g))-base.B2i32(uint32(g)<uint32(g))
goto j
A:A=1
aw=at-A
if aw!=0{y=y+A
z=z+A
at=aw
goto z
}
goto i
C:be= *_i32(a,uint32(C)+16)
E=be
goto G
E:bf=int32(*_u8(a,uint32(D)))
if bf!=1{goto e
}
bg= *_i32(a,uint32(D)+12)
if bg!=0{goto e
}
goto F
b:return 0
X:H=0
Fn13876(m,H,8875977,H)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
c=H
goto a
k:k=f+160
goto l
H:aE= *_i32(a,uint32(aD)+4)
if aE!=0{k=aE
goto l
}
goto I
J:bL=Fn13772(m,l1)
a=m.M
bM= *_i64(a,uint32(l1)+8)
T=bM
goto K
L:o=0
goto n
N:o=0
goto n
O:if l3&256!=0{goto af
}
*_i32(a,uint32(d)+4)=l1
*_i32(a,uint32(d))=l0
aK=0
Fn13876(m,aK,9198916,d)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
c=aK
goto a
af:c=0
goto a
g:bw=int32(*_u8(a,uint32(f)+16))
if bw&2!=0{goto ag
}
S= *_i32(a,uint32(b)+12)
if S&2048==0{goto h
}
if S&16|l3&256!=0{goto h
}
by= *_i32(a,uint32(b)+24)
bz=int32(*_u8(a,uint32(by)))
if bz==2{goto ah
}
ai:Fn12070(m,b,l1)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
bB= *_i32(a,uint32(b)+24)
bC=int32(*_u8(a,uint32(bB)))
if bC==2{goto aj
}
ak:bE= *(*int32)(unsafe.Add(a,_consts[35]))
if bE==0{goto h
}
c=0
goto a
P:O= *_i32(a,uint32(b)+24)
if O!=0{goto al
}
am:if l2==0{goto an
}
Q=l2
ao:aN=base.B2i32(O==Q)
if aN==0{goto ap
}
aq:R=aN
s:if R==0{goto Q
}
goto g
al:P=O
ar:if l2==P{goto as
}
aM= *_i32(a,uint32(P)+8)
if aM!=0{P=aM
goto ar
}
goto am
as:R=1
goto s
an:R=0
goto s
ap:aO= *_i32(a,uint32(Q)+8)
if aO!=0{Q=aO
goto ao
}
goto aq
R:c=0
goto a
S:aQ=8891405
goto T
U:aR=9114399
goto V
ag:if l3&256!=0{goto at
}
*_i32(a,uint32(d)+36)=l1
*_i32(a,uint32(d)+32)=l0
aT=0
Fn13876(m,aT,8406595,j+-32)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
c=aT
goto a
at:c=0
goto a
h:bF=int32(*_u8(a,uint32(b)+8))
if bF!=11{c=b
goto a
}
aU= *_i32(a,uint32(b)+12)
if aU&128!=0{goto au
}
*_i32(a,uint32(b)+12)=aU|128
bH= *_i32(a,uint32(b)+24)
bI=Fn11542(m,b,l1,bH)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
bK= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=bK& -129
if bI!=0{goto av
}
aW=b
aw:c=aW
goto a
ah: *_i32(a,uint32(b)+12)=S|16
goto ai
aj:bD= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=bD& -17
goto ak
au: *_i32(a,uint32(d)+20)=l1
*_i32(a,uint32(d)+16)=l0
aV=0
Fn13876(m,aV,9198866,j+-48)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
c=aV
goto a
av:aW=0
goto aw
}
func Fn12276(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var T,f,U,p,y,z,V,k,n,A,B,C,D,b,q,E int32
var W,X,Y,g,Z,F,G,aa,H,ab,ac,ad,I,ae,J,af int32
var ag,ah,ai,aj,h,ak,al,am,an,ao,K,ap,aq,c,i,ar int32
var L,as,at,au,av,r,aw,d,ax,o,ay,az,s,aA,aB,aC int32
var aD,aE,N,aF,t,aG,e,u,aH,O,aI,l,aJ,v,aK,aL int32
var w,P,aM,j,aN,Q,aO,aP,aQ,aR,aS,aT,x,aU,R,aV int32
var S,aW,aX,aY int32
T=m.G0
f=T-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
U= *_i32(a,uint32(l1)+4)
p=l0+U
y=int32(*_u8(a,uint32(p)+8))
if y==12{goto k
}
k=p
n=y
l:A=n&255
if A==7{goto m
}
if A==10{goto n
}
b=k
q=n
o:E=q&255
if E!=8{goto p
}
g= *_i32(a,uint32(b))
Z= *_i32(a,uint32(g))
F=1
*_i32(a,uint32(g))=Z+F
G= *_i32(a,uint32(l1)+8)
aa= *_i32(a,uint32(G)+12)
if aa==F{goto q
}
H=0
r:ab= *_i32(a,uint32(l1)+32)
Fn12278(m,g,G+H,ab,l1,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(g))
I=ad-1
*_i32(a,uint32(g))=I
if I!=0{goto b
}
Fn13596(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:aT= *_i32(a,uint32(l1)+4)
x=l0+aT
aU=int32(*_u8(a,uint32(x)+9))
if aU==0{goto f
}
R= *_i32(a,uint32(x))
aV= *_i32(a,uint32(R))
S=aV-1
*_i32(a,uint32(R))=S
if S!=0{goto f
}
aW= *_i32(a,uint32(x))
Fn13802(m,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
f:aY= *_i32(a,uint32(l0))
m.G0=f+16
return aY+56
k:z= *_i32(a,uint32(p))
V=int32(*_u8(a,uint32(z)+8))
k=z
n=V
goto l
d:aR=int32(*_u8(a,uint32(l1)+27))
if aR==0{goto b
}
aS= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aS)+8)=1
goto b
c:i= *_i32(a,uint32(c))
ar= *_i32(a,uint32(i))
if uint32(ar)<2{goto s
}
L=Fn13279(m,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=L
at=int32(*_u8(a,uint32(i)+4))
if at&64!=0{r=L
goto g
}
au= *_i32(a,uint32(i))
*_i32(a,uint32(i))=au-1
av= *_i32(a,uint32(c))
r=av
g:aw= *_i32(a,uint32(l1)+8)
d=Fn12280(m,r,aw,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if d==0{goto d
}
o= *_i32(a,uint32(l1)+32)
ay=int32(*_u8(a,uint32(d)+9))
if ay==0{e=d
goto h
}
az=int32(*_u8(a,uint32(d)+8))
if az==10{goto t
}
t=d
u:aG= *_i32(a,uint32(t))
*_i32(a,uint32(f)+12)=aG
e=t
h:u= *_i32(a,uint32(o))
aH= *_i32(a,uint32(o)+4)
O= *_i32(a,uint32(o)+8)
*_i32(a,uint32(e)+8)=O
*_i32(a,uint32(e)+4)=aH
*_i32(a,uint32(e))=u
if O&65280==0{l=e
goto i
}
aI= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aI+1
l=e
i:aJ=int32(*_u8(a,uint32(l1)+27))
if aJ==0{goto j
}
v= *_i32(a,uint32(l))
aK= *_i32(a,uint32(l)+4)
aL= *_i32(a,uint32(l1)+12)
w=l0+aL
P= *_i32(a,uint32(l)+8)
*_i32(a,uint32(w)+8)=P
*_i32(a,uint32(w)+4)=aK
*_i32(a,uint32(w))=v
if P&65280==0{goto j
}
aM= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aM+1
j:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aN= *_i32(a,uint32(j))
Q=aN-1
*_i32(a,uint32(j))=Q
if Q==0{goto v
}
aP= *_i32(a,uint32(j)+4)
if aP&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
m:c=k
goto c
n:B= *_i32(a,uint32(k))
C=B+8
D=int32(*_u8(a,uint32(B)+16))
if D==7{c=C
goto c
}
b=C
q=D
goto o
w:if uint32(q&255)<=2{goto x
}
Fn12279(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
p:if E!=6{goto w
}
W= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(l1)+32)
Fn12277(m,b,W,X,l1,l0)
a=m.M
Y=m.ExcPending
if Y==0{goto b
}
a:return 0
q:H=16
goto r
x:if n&255!=10{goto e
}
J= *_i32(a,uint32(k))
af= *_i32(a,uint32(J)+24)
if af==0{goto e
}
ag=Fn12087(m,J)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto e
}
ai=int32(*_u8(a,uint32(l1)+27))
if ai&6==0{goto b
}
aj= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aj)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b))=h
al=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if al!=2{c=b
goto c
}
am= *_i32(a,uint32(h))
*_i32(a,uint32(h))=am+1
Fn13870(m,8192,9041323,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(h))
K=ao-1
*_i32(a,uint32(h))=K
if K!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
s:r=i
goto g
t:s= *_i32(a,uint32(d))
aA= *_i32(a,uint32(s)+24)
if aA!=0{goto y
}
N=s+8
aF=int32(*_u8(a,uint32(s)+17))
if aF==0{e=N
goto h
}
t=N
goto u
y:aB= *_i32(a,uint32(l0)+12)
aC= *_i32(a,uint32(aB)+4)
aD=Fn12092(m,d,o,1,int32(uint32(aC)>>31),f+12)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
l=aD
goto i
v:Fn13802(m,j)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
goto b
}
func Fn12452(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,S,j,T,d,b,l,U,r,V,W,s,X,Y,t,Z int32
var u,aa,v,ab,ac,w,g,ad,ae,x,af,y,z,ag,A,ah int32
var B,h,ai,C,o,aj,D,ak,E,al,am,F,an,ao,k,ap int32
var aq,ar,as,c,e,G,at,au,av,H,aw,I,ax,ay,J,az int32
var K,i,aA,L,p,aB,N,aC,aD,aE,O,aF,aG,P,aH,aI int32
var q,aJ,Q,aK,R,aL,aM,aN,f int32
n= *_i32(a,uint32(l1)+8)
S= *_i32(a,uint32(l1)+4)
j=l0+S
T=int32(*_u8(a,uint32(j)+8))
if T==6{goto g
}
*_i32(a,uint32(l0))=l1
ao=int32(*_u8(a,uint32(j)+8))
if ao==6{goto h
}
ar=Fn13655(m,j)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
c=ar
d:e= *_i32(a,uint32(n))
G= *_i32(a,uint32(c)+16)
if G==0{goto i
}
az= *_i32(a,uint32(e)+16)
K=az+G
i=Fn11462(m,(K+28)&-8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(i)+16)=K
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i))=1
L=i+20
p= *_i32(a,uint32(c)+16)
if p!=0{goto j
}
k:aB= *_i32(a,uint32(e)+16)
N=aB+1
if N!=0{goto l
}
m:aC= *_i32(a,uint32(e)+4)
aD= *_i32(a,uint32(c)+4)
aE= *_i32(a,uint32(l1)+12)
O=l0+aE
*_i32(a,uint32(O))=i
*_i32(a,uint32(O)+8)=262
*_i32(a,uint32(i)+4)=aC&aD&512|22
aF=int32(*_u8(a,uint32(c)+4))
if aF&64!=0{goto c
}
aG= *_i32(a,uint32(c))
P=aG-1
*_i32(a,uint32(c))=P
if P!=0{goto c
}
n:Fn11415(m,c)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c:aI= *_i32(a,uint32(l1)+4)
q=l0+aI
aJ=int32(*_u8(a,uint32(q)+9))
if aJ==0{goto e
}
Q= *_i32(a,uint32(q))
aK= *_i32(a,uint32(Q))
R=aK-1
*_i32(a,uint32(Q))=R
if R!=0{goto e
}
aL= *_i32(a,uint32(q))
Fn13802(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
e:aN= *_i32(a,uint32(l0))
f=aN
b:return f+28
g:d= *_i32(a,uint32(n))
b= *_i32(a,uint32(j))
l= *_i32(a,uint32(b)+16)
if l==0{goto o
}
u= *_i32(a,uint32(b)+4)
aa= *_i32(a,uint32(d)+4)
v=u&aa&512
if u&64!=0{goto f
}
ab= *_i32(a,uint32(b))
if ab!=1{goto f
}
ac= *_i32(a,uint32(d)+16)
w=ac+l
g=Fn11467(m,b,1,w,24)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(g)+16)=w
ae= *_i32(a,uint32(g)+4)
x=ae& -513
*_i32(a,uint32(g)+4)=x
*_i64(a,uint32(g)+8)=0
af= *_i32(a,uint32(d)+16)
y=af+1
if y!=0{goto p
}
q: *_i32(a,uint32(g)+4)=x|v
ag= *_i32(a,uint32(l1)+12)
A=l0+ag
*_i32(a,uint32(A)+8)=262
*_i32(a,uint32(A))=g
f=l1
goto b
o:U= *_i32(a,uint32(l1)+12)
r=l0+U
*_i32(a,uint32(r))=d
V=int32(*_u8(a,uint32(d)+4))
if V&64!=0{goto r
}
W= *_i32(a,uint32(d))
*_i32(a,uint32(d))=W+1
s=262
s: *_i32(a,uint32(r)+8)=s
X=int32(*_u8(a,uint32(b)+4))
if X&64!=0{f=l1
goto b
}
Y= *_i32(a,uint32(b))
t=Y-1
*_i32(a,uint32(b))=t
if t!=0{f=l1
goto b
}
Fn11415(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=l1
goto b
r:s=6
goto s
a:return 0
f:ah= *_i32(a,uint32(d)+16)
B=ah+l
h=Fn11462(m,(B+28)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(h)+16)=B
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h))=1
C=h+20
o= *_i32(a,uint32(b)+16)
if o!=0{goto t
}
u:aj= *_i32(a,uint32(d)+16)
D=aj+1
if D!=0{goto v
}
w: *_i32(a,uint32(h)+4)=v|22
ak= *_i32(a,uint32(l1)+12)
E=l0+ak
*_i32(a,uint32(E))=h
*_i32(a,uint32(E)+8)=262
al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{f=l1
goto b
}
am= *_i32(a,uint32(b))
F=am-1
*_i32(a,uint32(b))=F
if F!=0{f=l1
goto b
}
Fn11415(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
f=l1
goto b
p:z=20
base.MemoryCopy(m,g+l+z,d+z,y)
goto q
t:base.MemoryCopy(m,C,b+20,o)
goto u
v:base.MemoryCopy(m,C+o,d+20,D)
goto w
h:k= *_i32(a,uint32(j))
ap=int32(*_u8(a,uint32(k)+4))
if ap&64!=0{c=k
goto d
}
aq= *_i32(a,uint32(k))
*_i32(a,uint32(k))=aq+1
c=k
goto d
i:at=int32(*_u8(a,uint32(n)+9))
if at!=0{goto x
}
y:av= *_i32(a,uint32(l1)+12)
H=l0+av
*_i32(a,uint32(H))=e
aw= *_i32(a,uint32(e)+4)
if aw&64!=0{goto z
}
I=262
A: *_i32(a,uint32(H)+8)=I
ax=int32(*_u8(a,uint32(c)+4))
if ax&64!=0{goto c
}
ay= *_i32(a,uint32(c))
J=ay-1
*_i32(a,uint32(c))=J
if J==0{goto n
}
goto c
x:au= *_i32(a,uint32(e))
*_i32(a,uint32(e))=au+1
goto y
z:I=6
goto A
j:base.MemoryCopy(m,L,c+20,p)
goto k
l:base.MemoryCopy(m,L+p,e+20,N)
goto m
}
func Fn12532(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aa,g,D,d,s,ab,E,ac,l,ad,ae,af,ag,t,F,ah int32
var n,ai,G,aj,b,ak,e,H,h,u,q,al,v,w,o,I int32
var x,J,K,L,y,am,N,O,P,an,j,ao,ap,p,z,aq int32
var ar,as,at,au,Q,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,k,aH,aI,aJ,aK,aL,aM,R,aN,S,aO,aP,aQ,aR,aS int32
var aT,aU,T int32
var aV,U,A,V,B,r,aW,aX,i,W,aY,f,X int64
var c,Y,C,Z float64
_,_=aJ,aS
aa=m.G0
g=aa-32
m.G0=g
*_i32(a,uint32(l0))=l1
D= *_i32(a,uint32(l1)+4)
d=l0+D
s=int32(*_u8(a,uint32(d)+8))
ab=int32(*_u8(a,uint32(l1)+16))
if ab&1!=0{goto i
}
if s!=0{goto j
}
Fn12090(m,D,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
t=28089048
F=ag
k:if F&255==10{goto l
}
n=t
m:ai=int32(*_u8(a,uint32(n)+9))
if ai==0{b=n
goto f
}
G= *_i32(a,uint32(n))
aj= *_i32(a,uint32(G))
*_i32(a,uint32(G))=aj+1
b=n
f:ak= *_i32(a,uint32(l1)+8)
e=l0+ak
n:H=int32(*_u8(a,uint32(e)+8))
if H!=6{goto o
}
h= *_i32(a,uint32(e))
u=int32(*_i8(a,uint32(h)+20))
if 57<u{k=h
goto c
}
q= *_i32(a,uint32(h)+16)
if u<=47{goto p
}
q:v=h+20
w=g+24
o=0
I=int32(*_u8(a,uint32(v)))
x=base.B2i32(I==45)
J=v+x
U=int64(*_i8(a,uint32(J)))
if base.B2i32(1<uint32(q))&base.B2i32(U==48)!=0{j=o
goto d
}
if 19<q-x{j=o
goto d
}
A=U-48
*_i64(a,uint32(w))=A
if I==45{goto r
}
K=1
s:if q!=K{goto t
}
r=A
u:an=int32(*_u8(a,uint32(v)))
if an==45{goto v
}
if r<0{j=o
goto d
}
w:j=1
d:if j==0{k=h
goto c
}
aW= *_i64(a,uint32(g)+24)
X=aW
x:aQ= *_i32(a,uint32(l1)+12)
aR= *_i32(a,uint32(l0+aQ))
aS=Fn13303(m,aR,X,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e:aU= *_i32(a,uint32(l0))
T=aU+28
y:m.G0=g+32
return T
i:switch s{case 0:goto z
default:case 10:goto A
}
B:l=Fn11437(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i64(a,uint32(l))=111669149698
*_i32(a,uint32(l)+24)=0
ae= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=778
aV= *_i64(a,uint32(d))
*_i32(a,uint32(d))=l
*_i32(a,uint32(l)+16)=ae
*_i64(a,uint32(l)+8)=aV
b=d
goto f
z: *_i32(a,uint32(d)+8)=1
goto B
A:E= *_i32(a,uint32(d))
ac= *_i32(a,uint32(E))
*_i32(a,uint32(E))=ac+1
b=d
goto f
a:return 0
j:t=d
F=s
goto k
l:ah= *_i32(a,uint32(t))
n=ah+8
goto m
b: *_i64(a,uint32(g)+24)=f
X=f
goto x
C:Fn12533(m,e)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(b)+9))
if aM==0{goto e
}
R= *_i32(a,uint32(b))
aN= *_i32(a,uint32(R))
S=aN-1
*_i32(a,uint32(R))=S
if S!=0{goto e
}
aO= *_i32(a,uint32(b))
Fn13802(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto e
c:aH= *_i32(a,uint32(l1)+12)
aI= *_i32(a,uint32(l0+aH))
aJ=Fn13286(m,aI,k,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto e
D:Fn12086(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *(*int32)(unsafe.Add(a,_consts[41]))
k=aG
goto c
E:aC= *_i32(a,uint32(e))
W= *_i64(a,uint32(aC)+8)
*_i64(a,uint32(g)+8)=W
*_i64(a,uint32(g))=W
Fn13870(m,2,9531794,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(e))
aY= *_i64(a,uint32(aE)+8)
f=aY
goto b
F:f=1
goto b
G:f=0
goto b
H:c= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto I
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto J
}
i=base.I64_trunc_sat_f64_s(c)
g:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{f=i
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
aB=m.ExcPending
if aB!=0{goto a
}
f=i
goto b
K:ap= *_i32(a,uint32(b)+4)
p= *_i32(a,uint32(b))
z= *_i32(a,uint32(b)+8)
if z&65280!=0{goto L
}
M:Fn13870(m,8192,9081252,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn13803(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+8)=z
*_i32(a,uint32(b)+4)=ap
*_i32(a,uint32(b))=p
at= *(*int32)(unsafe.Add(a,_consts[35]))
if at!=0{goto N
}
ay= *(*int32)(unsafe.Add(a,_consts[41]))
k=ay
goto c
O:ao= *_i32(a,uint32(e))
e=ao+8
goto n
P:aX= *_i64(a,uint32(e))
f=aX
goto b
o:switch H{case 0:goto D
case 1:goto K
case 2:goto G
case 3:goto F
case 4:goto P
case 5:goto H
default:goto C
case 9:goto E
case 10:goto O
}
p:if u!=45{k=h
goto c
}
al=int32(*_u8(a,uint32(h)+21))
if uint32((al-58)&255)<246{k=h
goto c
}
goto q
r:K=2
goto s
t:L=x^ -1+q
V=A
y=J+1
Q:am=int32(*_u8(a,uint32(y)))
N=am-48
if 9<uint32(N&255){j=o
goto d
}
B=V*10+base.I64_extend_i32_u(N)&255
*_i64(a,uint32(w))=B
O=1
P=L-O
if P!=0{L=P
V=B
y=y+O
goto Q
}
r=B
goto u
v:if r-1<0{j=o
goto d
}
*_i64(a,uint32(w))=0-r
goto w
L:aq= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aq+1
goto M
N:if z&65280==0{goto h
}
au= *_i32(a,uint32(p))
Q=au-1
*_i32(a,uint32(p))=Q
if Q!=0{goto h
}
av= *_i32(a,uint32(b))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
h:ax= *_i32(a,uint32(l0))
T=ax
goto y
I:Fn13653(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
i=0
goto g
J:Fn13653(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Y=float64(1.8446744073709552e+19)
C=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),Y)),c)
if base.F64_lt(C,float64(0))!=0{goto R
}
Z=C
S:i=base.I64_trunc_sat_f64_u(Z)
goto g
R:Z=base.F64_add(C,Y)
goto S
}
func Fn12546(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var al,am,an,d,ao,e,ap,r,E,F,aq,o,s,G,H,I int32
var J,i,g,ar,K,as,at,au,av,c,L,f,t,p,aw,u int32
var v,j,N,w,O,P,Q,x,ax,R,S,T,ay,h,az,aA int32
var aB,aC,aD,aE,aF,aG,aH,U,aI,aJ,aK,k,aL,aM,aN,aO int32
var aP,aQ,V,y,W,X,aR,Y,Z,aS,aT,aa,aU,aV,aW,aX int32
var aY,aZ,z,a0,ab,a1,ac,a2,a3,a4,A,a5,ad,a6,ae,a7 int32
var a8,a9 int32
var af,B,ag,C,q,ba,bb,l,ah,bc,n,ai int64
var b,aj,D,ak float64
_,_,_=az,aL,aX
al=m.G0
am=m.G4
if al-am<65536{goto n
}
an=m.G0
d=an-32
m.G0=d
*_i32(a,uint32(l0))=l1
ao= *_i32(a,uint32(l1)+8)
e=l0+ao
ap= *_i32(a,uint32(l1)+4)
r=l0+ap
E=int32(*_u8(a,uint32(r)+8))
if E==12{goto o
}
o=r
s=E
p:G=s&255
if G!=7{goto q
}
i=o
r:g= *_i32(a,uint32(i))
ar= *_i32(a,uint32(g))
if uint32(ar)<2{goto s
}
K=Fn13279(m,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=K
at=int32(*_u8(a,uint32(g)+4))
if at&64!=0{c=K
goto g
}
au= *_i32(a,uint32(g))
*_i32(a,uint32(g))=au-1
av= *_i32(a,uint32(i))
c=av
g:L=int32(*_u8(a,uint32(e)+8))
if L!=6{goto t
}
f= *_i32(a,uint32(e))
t=int32(*_i8(a,uint32(f)+20))
if 57<t{k=f
goto c
}
p= *_i32(a,uint32(f)+16)
if t<=47{goto u
}
v:u=f+20
v=d+24
j=0
N=int32(*_u8(a,uint32(u)))
w=base.B2i32(N==45)
O=u+w
af=int64(*_i8(a,uint32(O)))
if base.B2i32(1<uint32(p))&base.B2i32(af==48)!=0{h=j
goto d
}
if 19<p-w{h=j
goto d
}
B=af-48
*_i64(a,uint32(v))=B
if N==45{goto w
}
P=1
x:if p!=P{goto y
}
q=B
z:ay=int32(*_u8(a,uint32(u)))
if ay==45{goto A
}
if q<0{h=j
goto d
}
B:h=1
d:if h==0{k=f
goto c
}
ba= *_i64(a,uint32(d)+24)
az=Fn13312(m,c,ba)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:aZ= *_i32(a,uint32(l1)+8)
z=l0+aZ
a0=int32(*_u8(a,uint32(z)+9))
if a0==0{goto h
}
ab= *_i32(a,uint32(z))
a1= *_i32(a,uint32(ab))
ac=a1-1
*_i32(a,uint32(ab))=ac
if ac!=0{goto h
}
a2= *_i32(a,uint32(z))
Fn13802(m,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
h:a4= *_i32(a,uint32(l1)+4)
A=l0+a4
a5=int32(*_u8(a,uint32(A)+9))
if a5==0{goto i
}
ad= *_i32(a,uint32(A))
a6= *_i32(a,uint32(ad))
ae=a6-1
*_i32(a,uint32(ad))=ae
if ae!=0{goto i
}
a7= *_i32(a,uint32(A))
Fn13802(m,a7)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
i:a9= *_i32(a,uint32(l0))
m.G0=d+32
return a9+28
n:base.Wasm_trap_unreachable()
for{}
o:F= *_i32(a,uint32(r))
aq=int32(*_u8(a,uint32(F)+8))
o=F
s=aq
goto p
j:aX=Fn13312(m,c,ai)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
e: *_i64(a,uint32(d)+24)=n
ai=n
goto j
k:W=y&255
if W!=8{goto C
}
aa= *_i32(a,uint32(V))
aU= *_i32(a,uint32(aa)+20)
aV= *_i32(a,uint32(aU)+52)
m.T0[aV].(func(*base.Module,int32,int32))(m,aa,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
q:if G!=10{V=o
y=s
goto k
}
H= *_i32(a,uint32(o))
I=H+8
J=int32(*_u8(a,uint32(H)+16))
if J!=7{V=I
y=J
goto k
}
i=I
goto r
s:c=g
goto g
a:return 0
D:Fn12545(m,e)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
E:aN= *_i32(a,uint32(e))
ah= *_i64(a,uint32(aN)+8)
*_i64(a,uint32(d)+8)=ah
*_i64(a,uint32(d))=ah
Fn13870(m,2,9531794,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(e))
bc= *_i64(a,uint32(aP)+8)
n=bc
goto e
F:n=1
goto e
G:n=0
goto e
c:aL=Fn13309(m,c,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
H:aK= *(*int32)(unsafe.Add(a,_consts[41]))
k=aK
goto c
I:aB=int32(*_u8(a,uint32(c)+4))
if aB&64==0{goto J
}
K:b= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto L
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto M
}
l=base.I64_trunc_sat_f64_s(b)
l:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto f
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto f
}
if base.F64_eq(b,base.F64_convert_i64_s(l))!=0{goto f
}
Fn13652(m,b)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
f: *_i64(a,uint32(d)+24)=l
aG=int32(*_u8(a,uint32(c)+4))
if aG&64!=0{goto m
}
aH= *_i32(a,uint32(c))
U=aH-1
*_i32(a,uint32(c))=U
if U!=0{goto m
}
Fn13315(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
N:bb= *_i64(a,uint32(e))
n=bb
goto e
t:switch L-1{case 0:goto H
case 1:goto G
case 2:goto F
case 3:goto N
case 4:goto I
default:goto D
case 8:goto E
}
u:if t!=45{k=f
goto c
}
aw=int32(*_u8(a,uint32(f)+21))
if uint32((aw-58)&255)<246{k=f
goto c
}
goto v
w:P=2
goto x
y:Q=w^ -1+p
ag=B
x=O+1
O:ax=int32(*_u8(a,uint32(x)))
R=ax-48
if 9<uint32(R&255){h=j
goto d
}
C=ag*10+base.I64_extend_i32_u(R)&255
*_i64(a,uint32(v))=C
S=1
T=Q-S
if T!=0{Q=T
ag=C
x=x+S
goto O
}
q=C
goto z
A:if q-1<0{h=j
goto d
}
*_i64(a,uint32(v))=0-q
goto B
J:aC= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aC+1
goto K
L:Fn13653(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
l=0
goto l
M:Fn13653(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aj=float64(1.8446744073709552e+19)
D=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),aj)),b)
if base.F64_lt(D,float64(0))!=0{goto P
}
ak=D
Q:l=base.I64_trunc_sat_f64_u(ak)
goto l
P:ak=base.F64_add(D,aj)
goto Q
m:aJ= *(*int32)(unsafe.Add(a,_consts[35]))
if aJ==0{ai=l
goto j
}
goto b
C:if W==6{goto R
}
Y=y&255
if 3<=uint32(Y){goto S
}
if Y!=2{goto b
}
Fn13870(m,8192,9041323,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
R:X=0
Fn13876(m,X,8541829,X)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
S:Z=0
Fn13876(m,Z,8955043,Z)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
goto b
}
func Fn12547(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ah,ai,aj,d,ak,s,al,t,E,F,am,o,G,H,I,J int32
var an,i,g,ao,K,ap,aq,ar,as,b,e,L,f,u,p,at int32
var v,w,j,N,x,O,P,Q,y,au,R,S,T,av,h,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,U,aG,aH,aI,aJ,aK,aL int32
var aM,aN,aO,aP,k,aQ,aR,aS,z,aT,aU,V,q,W,aV,X int32
var aW,aX,Y,aY,aZ,a0,a1,a2,a3,A,a4,Z,a5,aa,a6,a7 int32
var a8 int32
var ab,B,ac,C,r,a9,ba,l,ad,bb,n,ae int64
var c,af,D,ag float64
_,_,_,_=aw,aJ,aQ,a1
ah=m.G0
ai=m.G4
if ah-ai<65536{goto m
}
aj=m.G0
d=aj-32
m.G0=d
*_i32(a,uint32(l0))=l1
ak= *_i32(a,uint32(l1)+8)
s=l0+ak
al= *_i32(a,uint32(l1)+4)
t=l0+al
E=int32(*_u8(a,uint32(t)+8))
if E==12{goto n
}
o=t
G=E
o:H=G&255
if H!=7{goto p
}
i=o
q:g= *_i32(a,uint32(i))
ao= *_i32(a,uint32(g))
if uint32(ao)<2{goto r
}
K=Fn13279(m,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=K
aq=int32(*_u8(a,uint32(g)+4))
if aq&64!=0{b=K
goto g
}
ar= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ar-1
as= *_i32(a,uint32(i))
b=as
g:e=s
s:L=int32(*_u8(a,uint32(e)+8))
if L!=6{goto t
}
f= *_i32(a,uint32(e))
u=int32(*_i8(a,uint32(f)+20))
if 57<u{k=f
goto c
}
p= *_i32(a,uint32(f)+16)
if u<=47{goto u
}
v:v=f+20
w=d+24
j=0
N=int32(*_u8(a,uint32(v)))
x=base.B2i32(N==45)
O=v+x
ab=int64(*_i8(a,uint32(O)))
if base.B2i32(1<uint32(p))&base.B2i32(ab==48)!=0{h=j
goto d
}
if 19<p-x{h=j
goto d
}
B=ab-48
*_i64(a,uint32(w))=B
if N==45{goto w
}
P=1
x:if p!=P{goto y
}
r=B
z:av=int32(*_u8(a,uint32(v)))
if av==45{goto A
}
if r<0{h=j
goto d
}
B:h=1
d:if h==0{k=f
goto c
}
a9= *_i64(a,uint32(d)+24)
aw=Fn13312(m,b,a9)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:a3= *_i32(a,uint32(l1)+4)
A=l0+a3
a4=int32(*_u8(a,uint32(A)+9))
if a4==0{goto h
}
Z= *_i32(a,uint32(A))
a5= *_i32(a,uint32(Z))
aa=a5-1
*_i32(a,uint32(Z))=aa
if aa!=0{goto h
}
a6= *_i32(a,uint32(A))
Fn13802(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
h:a8= *_i32(a,uint32(l0))
m.G0=d+32
return a8+28
m:base.Wasm_trap_unreachable()
for{}
i:a1=Fn13312(m,b,ae)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
e: *_i64(a,uint32(d)+24)=n
ae=n
goto i
j:aT=int32(*_u8(a,uint32(s)+8))
if aT==0{goto C
}
V=s
D:q=int32(*_u8(a,uint32(z)+8))
if q!=8{goto E
}
Y= *_i32(a,uint32(z))
aY= *_i32(a,uint32(Y)+20)
aZ= *_i32(a,uint32(aY)+52)
m.T0[aZ].(func(*base.Module,int32,int32))(m,Y,V)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
n:F= *_i32(a,uint32(t))
am=int32(*_u8(a,uint32(F)+8))
o=F
G=am
goto o
p:if H!=10{z=o
goto j
}
I= *_i32(a,uint32(o))
J=I+8
an=int32(*_u8(a,uint32(I)+16))
if an!=7{z=J
goto j
}
i=J
goto q
r:b=g
goto g
a:return 0
F:Fn12545(m,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
c:aQ=Fn13309(m,b,k)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
G:Fn12086(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[41]))
k=aP
goto c
H:aL= *_i32(a,uint32(e))
ad= *_i64(a,uint32(aL)+8)
*_i64(a,uint32(d)+8)=ad
*_i64(a,uint32(d))=ad
Fn13870(m,2,9531794,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(e))
bb= *_i64(a,uint32(aN)+8)
n=bb
goto e
I:n=1
goto e
J:n=0
goto e
K:aI= *(*int32)(unsafe.Add(a,_consts[41]))
aJ=Fn13309(m,b,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
L:az=int32(*_u8(a,uint32(b)+4))
if az&64==0{goto M
}
N:c= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto O
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto P
}
l=base.I64_trunc_sat_f64_s(c)
k:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{goto f
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto f
}
if base.F64_eq(c,base.F64_convert_i64_s(l))!=0{goto f
}
Fn13652(m,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f: *_i64(a,uint32(d)+24)=l
aE=int32(*_u8(a,uint32(b)+4))
if aE&64!=0{goto l
}
aF= *_i32(a,uint32(b))
U=aF-1
*_i32(a,uint32(b))=U
if U!=0{goto l
}
Fn13315(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
Q:ay= *_i32(a,uint32(e))
e=ay+8
goto s
R:ba= *_i64(a,uint32(e))
n=ba
goto e
t:switch L{case 0:goto G
case 1:goto K
case 2:goto J
case 3:goto I
case 4:goto R
case 5:goto L
default:goto F
case 9:goto H
case 10:goto Q
}
u:if u!=45{k=f
goto c
}
at=int32(*_u8(a,uint32(f)+21))
if uint32((at-58)&255)<246{k=f
goto c
}
goto v
w:P=2
goto x
y:Q=x^ -1+p
ac=B
y=O+1
S:au=int32(*_u8(a,uint32(y)))
R=au-48
if 9<uint32(R&255){h=j
goto d
}
C=ac*10+base.I64_extend_i32_u(R)&255
*_i64(a,uint32(w))=C
S=1
T=Q-S
if T!=0{Q=T
ac=C
y=y+S
goto S
}
r=C
goto z
A:if r-1<0{h=j
goto d
}
*_i64(a,uint32(w))=0-r
goto B
M:aA= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aA+1
goto N
O:Fn13653(m,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
l=0
goto k
P:Fn13653(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
af=float64(1.8446744073709552e+19)
D=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),af)),c)
if base.F64_lt(D,float64(0))!=0{goto T
}
ag=D
U:l=base.I64_trunc_sat_f64_u(ag)
goto k
T:ag=base.F64_add(D,af)
goto U
l:aH= *(*int32)(unsafe.Add(a,_consts[35]))
if aH==0{ae=l
goto i
}
goto b
C:Fn12086(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
V=28089048
goto D
E:if q==6{goto V
}
if 3<=uint32(q){goto W
}
if q!=2{goto b
}
Fn13870(m,8192,9041323,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
V:W=0
Fn13876(m,W,8541829,W)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto b
W:X=0
Fn13876(m,X,8955043,X)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
goto b
}
func Fn12568(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var at,e,au,l,av,aw,n,ax,ay,az,o,aA,O,aB,P,aC int32
var aD,aE,aF,b,d,aG,aH,aI,aJ,aK,g,p,aL,Q,q,R int32
var h,i,S,aM,aN,T,r,U,s,f,aO,t,u,aP,V,v int32
var w,x,W,X,Y,y,Z,z,A,aQ,aR,aS,aa,aT,aU,aV int32
var aW,aX,j,aY,aZ,B,C,a0,ab,D,E,F,ac,ad,ae,G int32
var af,H,I,a1,ag,a2,a3,c,a4,a5,J,a6,ah,a7,ai,a8 int32
var a9,ba,bb,aj,bc,ak,al,am,bd,K,an,be,k,bf,ao,bg int32
var bh,ap,aq,bi,bj,bk,bl,ar,bm,bn,L int32
var as,bo,bp,N,bq,br int64
_,_=aI,bo
at=m.G0
e=at-32
m.G0=e
*_i32(a,uint32(l0))=l1
au= *_i32(a,uint32(l1)+4)
l=l0+au
av=int32(*_u8(a,uint32(l)+8))
if av==6{goto q
}
n=Fn13649(m,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if n!=0{b=n
d=n
goto i
}
ay=int32(*_u8(a,uint32(l1)+16))
if ay&8!=0{goto d
}
az= *_i32(a,uint32(l1)+4)
o=l0+az
aA=int32(*_u8(a,uint32(o)+9))
if aA==0{goto d
}
O= *_i32(a,uint32(o))
aB= *_i32(a,uint32(O))
P=aB-1
*_i32(a,uint32(O))=P
if P!=0{goto d
}
aC= *_i32(a,uint32(o))
Fn13802(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d:aE= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aE)+8)=0
aF= *_i32(a,uint32(l0))
L=aF
j:m.G0=e+32
return L
i:aG=int32(*_u8(a,uint32(l1)+16))
if aG&10!=0{goto r
}
aH=int32(*_u8(a,uint32(l0)+26))
if aH&16==0{goto s
}
t:aK= *_i32(a,uint32(l0)+36)
g=aK
u:as= *_i64(a,uint32(b)+8)
if as==0{goto v
}
N=as
w:p= *_i32(a,uint32(g)+16)
aL= *_i32(a,uint32(g)+12)
Q= *_i32(a,uint32(p+(aL|base.I32_wrap_i64(N))<<2))
if Q== -1{goto x
}
q=Q+p
R= *_i32(a,uint32(q)+24)
if R==b{s=q
goto k
}
h=q
i=R
y:bq= *_i64(a,uint32(h)+16)
if bq!=N{goto e
}
if i==0{goto e
}
S= *_i32(a,uint32(i)+16)
aM= *_i32(a,uint32(b)+16)
if S!=aM{goto e
}
aN=Fn37983(m,i+20,b+20,S)
a=m.M
if aN==0{s=h
goto k
}
e:T= *_i32(a,uint32(h)+12)
if T== -1{goto z
}
r=T+p
U= *_i32(a,uint32(r)+24)
if U!=b{h=r
i=U
goto y
}
s=r
k:f=s
l:if f==0{goto A
}
aX=int32(*_u8(a,uint32(f)+8))
if aX!=12{c=f
goto b
}
j= *_i32(a,uint32(f))
aY=int32(*_u8(a,uint32(j)+8))
if aY!=0{goto m
}
aZ= *(*int32)(unsafe.Add(a,_consts[49]))
B= *_i32(a,uint32(aZ)+88)
if b==B{goto c
}
C= *_i32(a,uint32(b)+16)
a0= *_i32(a,uint32(B)+16)
if C==a0{goto B
}
C:I=28089048
switch l2-1{case 0:goto D
default:case 2,4:c=I
goto b
}
a1= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(e)+20)=b
if a1&2!=0{goto E
}
ag=9844351
F: *_i32(a,uint32(e)+16)=ag
Fn13870(m,2,9200675,e+16)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if l2!=2{c=I
goto b
}
a3= *(*int32)(unsafe.Add(a,_consts[35]))
if a3!=0{c=I
goto b
}
*_i32(a,uint32(j)+8)=1
m:c=j
b:a4=int32(*_u8(a,uint32(l1)+16))
if a4&8!=0{goto f
}
a5= *_i32(a,uint32(l1)+4)
J=l0+a5
a6=int32(*_u8(a,uint32(J)+9))
if a6==0{goto f
}
ah= *_i32(a,uint32(J))
a7= *_i32(a,uint32(ah))
ai=a7-1
*_i32(a,uint32(ah))=ai
if ai!=0{goto f
}
a8= *_i32(a,uint32(J))
Fn13802(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f:if d==0{goto g
}
ba=int32(*_u8(a,uint32(d)+4))
if ba&64!=0{goto g
}
bb= *_i32(a,uint32(d))
aj=bb-1
*_i32(a,uint32(d))=aj
if aj!=0{goto g
}
Fn11415(m,d)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
g:switch l2{case 0,3:goto G
default:}
bg= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bg))=c
bh= *_i32(a,uint32(l1)+12)
ap=bh
aq=12
H: *_i32(a,uint32(l0+ap)+8)=aq
bi= *_i32(a,uint32(l0))
L=bi+28
goto j
q:aw= *_i32(a,uint32(l))
b=aw
d=0
goto i
a:return 0
c:Fn13172(m,l2,l1,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if d==0{goto h
}
bk=int32(*_u8(a,uint32(d)+4))
if bk&64!=0{goto h
}
bl= *_i32(a,uint32(d))
ar=bl-1
*_i32(a,uint32(d))=ar
if ar!=0{goto h
}
Fn11415(m,d)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
h:bn= *_i32(a,uint32(l0))
L=bn+28
goto j
r:g=28089216
goto u
s:aI=Fn12041(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto t
v:bo=Fn13772(m,b)
a=m.M
bp= *_i64(a,uint32(b)+8)
N=bp
goto w
x:f=0
goto l
z:f=0
goto l
A:aO= *(*int32)(unsafe.Add(a,_consts[49]))
t= *_i32(a,uint32(aO)+88)
if b==t{goto c
}
u= *_i32(a,uint32(b)+16)
aP= *_i32(a,uint32(t)+16)
if u==aP{goto I
}
J:A=28089048
switch l2-1{case 0:goto K
default:case 2,4:c=A
goto b
}
aS= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(e)+4)=b
if aS&2!=0{goto L
}
aa=9844351
M: *_i32(a,uint32(e))=aa
Fn13870(m,2,9200675,e)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if l2!=2{c=A
goto b
}
aU= *(*int32)(unsafe.Add(a,_consts[35]))
if aU!=0{c=A
goto b
}
aV=Fn13286(m,g,b,28089048)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c=aV
goto b
I:V=20
v=0
if u==v{z=v
goto n
}
w=b+V
x=t+V
W=u
N:X=int32(*_u8(a,uint32(w)))
Y=int32(*_u8(a,uint32(x)))
if X==Y{goto O
}
z=X-Y
n:if z==0{goto c
}
goto J
O:y=1
Z=W-y
if Z!=0{w=w+y
x=x+y
W=Z
goto N
}
z=v
goto n
K:aQ=Fn13285(m,g,b,28089048)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
c=aQ
goto b
L:aa=9605829
goto M
B:ab=20
D=0
if C==D{H=D
goto o
}
E=b+ab
F=B+ab
ac=C
P:ad=int32(*_u8(a,uint32(E)))
ae=int32(*_u8(a,uint32(F)))
if ad==ae{goto Q
}
H=ad-ae
o:if H==0{goto c
}
goto C
Q:G=1
af=ac-G
if af!=0{E=E+G
F=F+G
ac=af
goto P
}
H=D
goto o
D: *_i32(a,uint32(j)+8)=1
goto m
E:ag=9605829
goto F
G:ak= *_i32(a,uint32(c)+8)
if ak&65280==0{k=c
goto p
}
if ak&255==10{goto R
}
K=c
S:an= *_i32(a,uint32(K))
be= *_i32(a,uint32(an))
*_i32(a,uint32(an))=be+1
k=K
p:bf= *_i32(a,uint32(k)+8)
ao= *_i32(a,uint32(l1)+12)
br= *_i64(a,uint32(k))
*_i64(a,uint32(l0+ao))=br
ap=ao
aq=bf
goto H
R:al= *_i32(a,uint32(c))
am=al+8
bd=int32(*_u8(a,uint32(al)+17))
if bd==0{k=am
goto p
}
K=am
goto S
}
func Fn12606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ag,ah,ai,aj,b,q,ak,r,al,s,I,J,am,k,K,L int32
var N,an,O,d,ao,e,ap,t,f,aq,c,P,Q,ar,u,as int32
var at,au,av,aw,v,ax,w,ay,R,az,aA,aB,aC,S,aD,g int32
var T,aE,U,aF,x,i,y,aG,V,z,W,l,n,X,aH,aI int32
var Y,A,Z,B,o,aa,aJ,aK,C,aL,aM,aN,h,aO,aP,p int32
var aQ,aR,aS,aT,aU,D,ab,E,aV,aW,aX,aY,ac,aZ,F,a0 int32
var ad,a1,j,a2,G,H,a3,ae,a4,a5,a6,a7 int32
var af,a8,a9 int64
ag=m.G0
ah=m.G4
if ag-ah<65536{goto m
}
ai=m.G0
m.G0=ai-32
*_i32(a,uint32(l0))=l1
aj= *_i32(a,uint32(l1)+12)
b=l0+aj
q= *_i32(a,uint32(l1)+16)
ak= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l1)+8)
al= *_i32(a,uint32(l1)+4)
s=l0+al
I=int32(*_u8(a,uint32(s)+8))
if I==12{goto n
}
k=s
K=I
o:L=K&255
if L!=8{goto p
}
O=k
q:d= *_i32(a,uint32(O))
ao= *_i32(a,uint32(d)+16)
e=ak+q&-4
ap= *_i32(a,uint32(e))
if ao==ap{goto r
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
c:aa= *_i32(a,uint32(r))
aJ= *_i32(a,uint32(d)+20)
aK= *_i32(a,uint32(aJ)+36)
C=m.T0[aK].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,aa,1,e)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if C==0{goto s
}
aU=int32(*_u8(a,uint32(C)+8))
if aU!=15{D=C
goto e
}
*_i32(a,uint32(b)+8)=15
a:aY= *_i32(a,uint32(l1)+4)
ac=l0+aY
aZ=int32(*_u8(a,uint32(ac)+9))
if aZ==0{goto f
}
F= *_i32(a,uint32(ac))
a0= *_i32(a,uint32(F))
ad=a0-1
*_i32(a,uint32(F))=ad
if ad!=0{goto f
}
a1= *_i32(a,uint32(l1)+12)
j=l0+a1
a2=int32(*_u8(a,uint32(j)+8))
if a2!=12{goto g
}
G= *_i32(a,uint32(j))
H= *_i32(a,uint32(G))
a3= *_i32(a,uint32(G)+4)
ae= *_i32(a,uint32(G)+8)
*_i32(a,uint32(j)+8)=ae
*_i32(a,uint32(j)+4)=a3
*_i32(a,uint32(j))=H
if ae&65280==0{goto g
}
a4= *_i32(a,uint32(H))
*_i32(a,uint32(H))=a4+1
g:Fn13802(m,F)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
f:a6= *_i32(a,uint32(l0))
a7=m.G0
m.G0=a7+32
return a6+28
m:base.Wasm_trap_unreachable()
for{}
h:Fn12307(m,k,r,l1,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
*_i32(a,uint32(b)+8)=15
goto a
n:J= *_i32(a,uint32(s))
am=int32(*_u8(a,uint32(J)+8))
k=J
K=am
goto o
p:if L!=10{goto h
}
N= *_i32(a,uint32(k))
an=int32(*_u8(a,uint32(N)+16))
if an!=8{goto h
}
O=N+8
goto q
r:t= *_i32(a,uint32(e)+4)
if 16<=t{goto t
}
if 0<t{goto c
}
g= *_i32(a,uint32(d)+24)
if g==0{goto c
}
T= *_i32(a,uint32(g))
if 2<=uint32(T){goto u
}
x=g
v:i= *_i32(a,uint32(r))
y= *_i32(a,uint32(x)+16)
aG= *_i32(a,uint32(x)+12)
af= *_i64(a,uint32(i)+8)
V= *_i32(a,uint32(y+(aG|base.I32_wrap_i64(af))<<2))
if V== -1{goto w
}
z=V+y
W= *_i32(a,uint32(z)+24)
if W==i{B=z
goto i
}
l=z
n=W
x:a8= *_i64(a,uint32(l)+16)
if a8!=af{goto d
}
if n==0{goto d
}
X= *_i32(a,uint32(n)+16)
aH= *_i32(a,uint32(i)+16)
if X!=aH{goto d
}
aI=Fn37983(m,n+20,i+20,X)
a=m.M
if aI==0{B=l
goto i
}
d:Y= *_i32(a,uint32(l)+12)
if Y== -1{goto y
}
A=Y+y
Z= *_i32(a,uint32(A)+24)
if Z!=i{l=A
n=Z
goto x
}
B=A
i:o=B
j:if o==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=o
goto a
t:f=t+d
aq=int32(*_u8(a,uint32(f)+8))
if aq==0{goto c
}
*_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=f
c= *_i32(a,uint32(e)+8)
if c==0{goto a
}
P= *_i32(a,uint32(c)+4)
if P&7296==0{goto k
}
if P&128==0{goto z
}
A:ax=int32(*_u8(a,uint32(f)+8))
if ax==8{goto B
}
aA=int32(*_u8(a,uint32(c)+4))
if aA&128!=0{goto C
}
Fn12056(m,c,8411317)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
D: *_i32(a,uint32(b)+8)=15
goto a
k:S=q&3
if S==0{goto a
}
Fn12089(m,b,f,c,S)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
goto a
z:Q= *(*int32)(unsafe.Add(a,_consts[56]))
if Q==0{goto E
}
u=Q
F:as= *_i32(a,uint32(c)+20)
if u==as{goto G
}
at=int32(*_u8(a,uint32(c)+5))
if at&8==0{goto H
}
au= *_i32(a,uint32(c)+32)
av= *_i32(a,uint32(au)+20)
aw=Fn13547(m,av,u)
a=m.M
v=aw
l:if v!=0{goto k
}
goto A
E:ar=Fn12017(m)
a=m.M
u=ar
goto F
G:v=1
goto l
H:v=0
goto l
B:w= *_i32(a,uint32(f))
ay= *_i32(a,uint32(f)+4)
R= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=R
*_i32(a,uint32(b)+4)=ay
*_i32(a,uint32(b))=w
if R&65280==0{goto a
}
az= *_i32(a,uint32(w))
*_i32(a,uint32(w))=az+1
goto a
C:Fn12054(m,c)
a=m.M
aB=m.ExcPending
if aB==0{goto D
}
b:return 0
u:aE=int32(*_u8(a,uint32(g)+4))
if aE&64==0{goto I
}
J:U=Fn13279(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto b
}
*_i32(a,uint32(d)+24)=U
x=U
goto v
I: *_i32(a,uint32(g))=T-1
goto J
w:o=0
goto j
y:o=0
goto j
e: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=D
ab=q&3
if ab==0{goto a
}
E= *_i32(a,uint32(e)+8)
if E==0{goto a
}
aV= *_i32(a,uint32(E)+28)
if aV&33554431==0{goto a
}
Fn12089(m,b,D,E,ab)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
goto a
s:aM= *_i32(a,uint32(d)+20)
aN= *_i32(a,uint32(aM)+20)
h=m.T0[aN].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,d,aa,1,e,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
if b==h{goto K
}
aT= *(*int32)(unsafe.Add(a,_consts[35]))
if aT==0{D=h
goto e
}
*_i32(a,uint32(b)+8)=15
goto a
K:aP=int32(*_u8(a,uint32(h)+8))
if aP!=10{goto a
}
p= *_i32(a,uint32(h))
aQ= *_i32(a,uint32(p))
if aQ!=1{goto a
}
a9= *_i64(a,uint32(p)+8)
aR= *_i32(a,uint32(p)+16)
*_i32(a,uint32(h)+8)=aR
*_i64(a,uint32(h))=a9
Fn11458(m,p)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
goto a
goto a
}
func Fn12758(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var W,X,Y,d,Z,g,aa,w,ab,ac,j,ad,x,ae,y,af int32
var ag,ah,k,ai,z,aj,A,ak,al,am,an,l,ao,b,B,ap int32
var aq,ar,c,as,at,au,av,aw,ax,n,ay,C,az,D,aA,aB int32
var aC,E,aD,aE,aF,aG,o,aH,F,aI,G,aJ,aK,aL,p,aM int32
var H,aN,I,aO,aP,aQ,q,aR,J,aS,K,aT,aU,r,aV,aW int32
var L,aX,aY,s,aZ,N,a0,O,a1,a2,h,a3,a4,P,a5,a6 int32
var a7,t,Q,i,a8,R,a9,ba,S,T,U,u,bb,v,bc,bd int32
var e,V,be,f int32
W=m.G0
X=m.G4
if W-X<65536{goto m
}
Y=m.G0
d=Y-16
m.G0=d
*_i32(a,uint32(l0))=l1
Z= *_i32(a,uint32(l1)+8)
g=l0+Z
aa=int32(*_u8(a,uint32(g)+8))
if aa!=6{goto n
}
an= *_i32(a,uint32(l1)+4)
l=l0+an
ao=int32(*_u8(a,uint32(l)+8))
if ao==8{goto o
}
Fn12754(m,l,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l1)+8)
o=l0+aG
aH=int32(*_u8(a,uint32(o)+9))
if aH==0{goto c
}
F= *_i32(a,uint32(o))
aI= *_i32(a,uint32(F))
G=aI-1
*_i32(a,uint32(F))=G
if G!=0{goto c
}
aJ= *_i32(a,uint32(o))
Fn13802(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c:aL= *_i32(a,uint32(l1)+4)
p=l0+aL
aM=int32(*_u8(a,uint32(p)+9))
if aM==0{goto d
}
H= *_i32(a,uint32(p))
aN= *_i32(a,uint32(H))
I=aN-1
*_i32(a,uint32(H))=I
if I!=0{goto d
}
aO= *_i32(a,uint32(p))
Fn13802(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
d:aQ= *_i32(a,uint32(l0))
f=aQ
b:m.G0=d+16
return f
m:base.Wasm_trap_unreachable()
for{}
n:w=0
Fn13876(m,w,8850268,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l1)+8)
j=l0+ac
ad=int32(*_u8(a,uint32(j)+9))
if ad==0{goto e
}
x= *_i32(a,uint32(j))
ae= *_i32(a,uint32(x))
y=ae-1
*_i32(a,uint32(x))=y
if y!=0{goto e
}
af= *_i32(a,uint32(j))
Fn13802(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e:ah= *_i32(a,uint32(l1)+4)
k=l0+ah
ai=int32(*_u8(a,uint32(k)+9))
if ai==0{goto f
}
z= *_i32(a,uint32(k))
aj= *_i32(a,uint32(z))
A=aj-1
*_i32(a,uint32(z))=A
if A!=0{goto f
}
ak= *_i32(a,uint32(k))
Fn13802(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
f:am= *_i32(a,uint32(l0))
f=am
goto b
a:return 0
p:q= *_i32(a,uint32(d)+12)
if q==b{goto g
}
aR= *_i32(a,uint32(q))
J=1
*_i32(a,uint32(q))=aR+J
aS= *_i32(a,uint32(b))
K=aS-J
*_i32(a,uint32(b))=K
if K!=0{goto g
}
Fn13596(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
g:aU=int32(*_u8(a,uint32(c)))
if aU!=2{goto h
}
r= *_i32(a,uint32(c)+36)
if r&1!=0{goto q
}
L=r
r:if L!=0{goto h
}
Fn12102(m,c)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
h:aY= *_i32(a,uint32(l1)+8)
s=l0+aY
aZ=int32(*_u8(a,uint32(s)+9))
if aZ==0{goto i
}
N= *_i32(a,uint32(s))
a0= *_i32(a,uint32(N))
O=a0-1
*_i32(a,uint32(N))=O
if O!=0{goto i
}
a1= *_i32(a,uint32(s))
Fn13802(m,a1)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
i:h= *_i32(a,uint32(d)+12)
a3=int32(*_u8(a,uint32(c)+4))
if a3&16==0{goto s
}
a4= *_i32(a,uint32(h))
P=a4-1
*_i32(a,uint32(h))=P
if P!=0{goto j
}
Fn13596(m,h)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *(*int32)(unsafe.Add(a,_consts[35]))
if a6==0{goto j
}
a7= *_i32(a,uint32(l0))
f=a7
goto b
o:b= *_i32(a,uint32(l))
*_i32(a,uint32(d)+12)=b
B= *_i32(a,uint32(b)+16)
ap= *_i32(a,uint32(g))
aq= *_i32(a,uint32(b)+20)
ar= *_i32(a,uint32(aq)+60)
c=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,d+12,ap,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if c!=0{goto p
}
at= *(*int32)(unsafe.Add(a,_consts[35]))
if at==0{goto t
}
u:ax= *_i32(a,uint32(l1)+8)
n=l0+ax
ay=int32(*_u8(a,uint32(n)+9))
if ay==0{goto k
}
C= *_i32(a,uint32(n))
az= *_i32(a,uint32(C))
D=az-1
*_i32(a,uint32(C))=D
if D!=0{goto k
}
aA= *_i32(a,uint32(n))
Fn13802(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
k:aC= *_i32(a,uint32(b))
E=aC-1
*_i32(a,uint32(b))=E
if E==0{goto v
}
w:aE= *_i32(a,uint32(l0))
f=aE
goto b
t:au= *_i32(a,uint32(b)+16)
av= *_i32(a,uint32(g))
Fn12076(m,au,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto u
v:Fn13596(m,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto w
q:aV= *(*int32)(unsafe.Add(a,_consts[53]))
aW= *_i32(a,uint32(aV+r))
L=aW
goto r
l:i= *_i32(a,uint32(l1)+16)
a8= *_i32(a,uint32(c)+44)
R=i+a8+3
a9=int32(*_u8(a,uint32(c)))
if a9!=1{goto x
}
U=R
y:u=U<<4
bb= *(*int32)(unsafe.Add(a,_consts[57]))
v= *(*int32)(unsafe.Add(a,_consts[58]))
if uint32(bb-v)<uint32(u){goto z
}
*(*int32)(unsafe.Add(a,_consts[58]))=v+u
e=v
V=t
A: *_i32(a,uint32(e)+28)=i
*_i32(a,uint32(e)+24)=V
*_i32(a,uint32(e)+16)=Q
*_i32(a,uint32(e)+12)=c
be= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(e)+32)=be
f=l1+28
goto b
s:t=2097928
Q=h
goto l
j: *_i32(a,uint32(d)+12)=B
t=0
Q=B
goto l
x:ba= *_i32(a,uint32(c)+60)
S= *_i32(a,uint32(c)+20)
if uint32(S)<uint32(i){goto B
}
T=i
C:U=ba+R-T
goto y
B:T=S
goto C
z:bc=Fn12045(m,u)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
e=bc
V=t|262144
goto A
}
func Fn12781(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,j,aj,c,B,C,ak,al,D,am,E,an,F,G,k,ao int32
var H,r,s,ap,aq,ar,as,I,J,at,au,av,aw,ax,i,t int32
var ay,K,u,L,l,n,N,az,aA,O,v,P,w,x,e,Q int32
var aB,y,R,aC,aD,g,S,aE,T,aF,aG,U,V,aH,aI,aJ int32
var W,X,aK,b,Y,aL,Z,aa,z,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU,d,aV,h,aW,aX,ab,aY,ac,aZ,a0,ad,ae,a1,a2 int32
var a3,af,ag,a4,o,p,a5,a6 int32
var q,a7,a8,ah,a9,ba,bb int64
var A,bc,ai float64
_,_,_,_=aF,aI,aZ,a2
*_i32(a,uint32(l0))=l1
f= *_i32(a,uint32(l1)+8)
j= *_i32(a,uint32(l1)+4)
aj=int32(*_u8(a,uint32(j)+8))
if aj==7{goto o
}
as= *_i32(a,uint32(f)+12)
if as==1{goto p
}
I=0
q:J=f+I
at=int32(*_u8(a,uint32(l1)+16))
if at&1==0{goto r
}
aw=Fn12784(m,j,J,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
h=aw
f:aW= *(*int32)(unsafe.Add(a,_consts[35]))
if aW==0{goto s
}
t:aX= *_i32(a,uint32(l0))
return aX
d:a5=Fn12112(m,l0,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
return a5
e:return o
s:ab=int32(*_u8(a,uint32(l1)+27))
if ab!=18{goto u
}
if h!=0{goto v
}
aZ=27830836
a0= *(*int32)(unsafe.Add(a,_consts[59]))
ad=a0-1
*(*int32)(unsafe.Add(a,_consts[59]))=ad
ae= *_i32(a,uint32(l1)+36)
if ad==0{goto w
}
x:a1=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if a1==1{p=ae
goto d
}
o=ae
goto e
g:Q=1
aB=int32(*_u8(a,uint32(l1)+16))
if aB&Q==0{goto y
}
if e==0{h=Q
goto f
}
b=e
z:Y=int32(*_u8(a,uint32(b)+8))
if Y!=10{goto A
}
aV= *_i32(a,uint32(b))
b=aV+8
goto z
B:i= *_i32(a,uint32(f))
t= *_i32(a,uint32(c)+16)
ay= *_i32(a,uint32(c)+12)
ah= *_i64(a,uint32(i)+8)
K= *_i32(a,uint32(t+(ay|base.I32_wrap_i64(ah))<<2))
if K== -1{goto C
}
u=K+t
L= *_i32(a,uint32(u)+24)
if L==i{w=u
goto k
}
l=u
n=L
D:a9= *_i64(a,uint32(l)+16)
if a9!=ah{goto h
}
if n==0{goto h
}
N= *_i32(a,uint32(n)+16)
az= *_i32(a,uint32(i)+16)
if N!=az{goto h
}
aA=Fn37983(m,n+20,i+20,N)
a=m.M
if aA==0{w=l
goto k
}
h:O= *_i32(a,uint32(l)+12)
if O== -1{goto E
}
v=O+t
P= *_i32(a,uint32(v)+24)
if P!=i{l=v
n=P
goto D
}
w=v
k:x=w
l:e=x
goto g
o:c= *_i32(a,uint32(j))
B=int32(*_u8(a,uint32(f)+8))
if B==6{goto B
}
if B==4{goto F
}
ap=Fn12782(m,c,f,l0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
ar= *(*int32)(unsafe.Add(a,_consts[35]))
if ar!=0{goto t
}
e=ap
goto g
F:q= *_i64(a,uint32(f))
C=0
ak=int32(*_u8(a,uint32(c)+8))
if ak&4!=0{goto G
}
E= *_i32(a,uint32(c)+16)
an= *_i32(a,uint32(c)+12)
F= *_i32(a,uint32(E+(an|base.I32_wrap_i64(q))<<2))
if F== -1{r=C
goto i
}
G=F
H:k=G+E
a8= *_i64(a,uint32(k)+16)
if a8!=q{goto m
}
ao= *_i32(a,uint32(k)+24)
if ao!=0{goto m
}
s=k
n:e=s
goto g
i:s=r
goto n
G:a7=int64(*_u32(a,uint32(c)+20))
if uint64(q)<uint64(a7){goto I
}
J:s=0
goto n
I:al= *_i32(a,uint32(c)+16)
D=al+base.I32_wrap_i64(q)<<4
am=int32(*_u8(a,uint32(D)+8))
if am!=0{r=D
goto i
}
goto J
K:r=C
goto i
m:H= *_i32(a,uint32(k)+12)
if H!= -1{G=H
goto H
}
goto K
b:return 0
p:I=16
goto q
r:au=Fn12783(m,j,J,l0)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
h=au
goto f
C:x=0
goto l
E:x=0
goto l
y:y=0
if e==y{g=y
goto j
}
R=int32(*_u8(a,uint32(e)+8))
if uint32(R)<2{g=y
goto j
}
if R!=10{g=1
goto j
}
aC= *_i32(a,uint32(e))
aD=int32(*_u8(a,uint32(aC)+16))
g=base.B2i32(aD!=1)
j:S=int32(*_u8(a,uint32(l1)+27))
if S!=18{goto L
}
if g!=0{goto M
}
aF=27830836
aG= *(*int32)(unsafe.Add(a,_consts[59]))
U=aG-1
*(*int32)(unsafe.Add(a,_consts[59]))=U
V= *_i32(a,uint32(l1)+36)
if U==0{goto N
}
O:aH=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if aH!=1{o=V
goto e
}
p=V
goto d
P:if g==0{goto Q
}
aI=27830836
aJ= *(*int32)(unsafe.Add(a,_consts[59]))
W=aJ-1
*(*int32)(unsafe.Add(a,_consts[59]))=W
X= *_i32(a,uint32(l1)+36)
if W==0{goto R
}
S:aK=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if aK==1{p=X
goto d
}
o=X
goto e
L:if S==34{goto P
}
aE= *_i32(a,uint32(l1)+12)
if g!=0{goto T
}
T=2
U: *_i32(a,uint32(l0+aE)+8)=T
return l1+28
T:T=3
goto U
M:return l1+56
N: *(*int32)(unsafe.Add(a,_consts[59]))=65536
m.Gophper.Yield(m)
a=m.M
goto O
Q:return l1+56
R: *(*int32)(unsafe.Add(a,_consts[59]))=65536
m.Gophper.Yield(m)
a=m.M
goto S
V:h=d^1
goto f
A:switch Y-3{case 0:goto c
case 1:goto W
case 2:goto X
case 3:goto Y
case 4:goto Z
case 5:goto aa
case 6:goto ab
default:}
ac:d=0
a:goto V
ab:aU= *_i32(a,uint32(b))
bb= *_i64(a,uint32(aU)+8)
d=base.B2i32(bb!=0)
goto a
ad:aS=Fn13669(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
d=aS
goto a
c:d=1
goto a
aa:aP= *_i32(a,uint32(b))
aQ= *_i32(a,uint32(aP)+20)
aR= *_i32(a,uint32(aQ)+72)
if aR!=3658{goto ad
}
goto c
Z:aN= *_i32(a,uint32(b))
aO= *_i32(a,uint32(aN)+24)
d=base.B2i32(aO!=0)
goto a
Y:Z= *_i32(a,uint32(b))
aa= *_i32(a,uint32(Z)+16)
if 1<uint32(aa){goto c
}
z=0
if aa==z{d=z
goto a
}
aM=int32(*_u8(a,uint32(Z)+20))
if aM!=48{goto c
}
d=z
goto a
X:A= *_f64(a,uint32(b))
if base.F64_ne(A,A)!=0{goto ae
}
ai=A
af:if base.F64_ne(ai,float64(0))!=0{goto c
}
goto ac
W:ba= *_i64(a,uint32(b))
d=base.B2i32(ba!=0)
goto a
ae:Fn13644(m,18)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
bc= *_f64(a,uint32(b))
ai=bc
goto af
ag:if h==0{goto ah
}
a2=27830836
a3= *(*int32)(unsafe.Add(a,_consts[59]))
af=a3-1
*(*int32)(unsafe.Add(a,_consts[59]))=af
ag= *_i32(a,uint32(l1)+36)
if af==0{goto ai
}
aj:a4=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if a4==1{p=ag
goto d
}
o=ag
goto e
u:if ab==34{goto ag
}
aY= *_i32(a,uint32(l1)+12)
if h!=0{goto ak
}
ac=2
al: *_i32(a,uint32(l0+aY)+8)=ac
return l1+28
ak:ac=3
goto al
v:return l1+56
w: *(*int32)(unsafe.Add(a,_consts[59]))=65536
m.Gophper.Yield(m)
a=m.M
goto x
ah:return l1+56
ai: *(*int32)(unsafe.Add(a,_consts[59]))=65536
m.Gophper.Yield(m)
a=m.M
goto aj
}
func Fn12822(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,Q,aH,b,R,aI,d,l,S,aJ,aK,aL,aM,T,h,aN int32
var U,aO,aP,z,aQ,V,A,aR,B,C,W,X,aS,Y,Z,c int32
var n,D,aT,aa,E,ab,ac,i,aU,aV,aW,aX,aY,aZ,o,a0 int32
var a1,ad,a2,ae,af,a3,ag,a4,e,a5,p,a6,ah,a7,F,G int32
var ai,aj,ak,q,al,r,am,an,s,a8,a9,ao,ba,ap,aq,bb int32
var ar,bc,f,bd,t,be,as,bf,H,I,at,au,av,u,aw,v int32
var ax,J,j,bg,bh,bi,ay,k,K,bj,bk,L,bl,bm,az,aA int32
var g,bn,w,bo,aB,bp,N,O,aC,aD,aE,x,aF,y,aG,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC int32
var bD int64
P= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(P)+28)
aH= *_i32(a,uint32(l1)+4)
b=l0+aH
R=int32(*_u8(a,uint32(b)+8))
if R==10{goto q
}
d=b
r:l=Q-12
S= *_i32(a,uint32(l))
if int32(uint32(S)>>(uint(R)%32))&1!=0{goto s
}
aJ=int32(*_u8(a,uint32(d)+8))
if aJ==0{goto t
}
if b==d{Y=d
Z=S
goto j
}
h= *_i32(a,uint32(b))
aN=int32(*_u8(a,uint32(P)+5))
if aN&16==0{goto u
}
C=d
W=h
v:X= *_i32(a,uint32(l))
aS=int32(*_u8(a,uint32(C)+8))
if int32(uint32(X)>>(uint(aS)%32))&1==0{c=C
n=X
D=W
goto k
}
return l1+28
q:aI= *_i32(a,uint32(b))
d=aI+8
goto r
s:return l1+28
k: *_i32(a,uint32(l0))=l1
if n&29360128==0{goto c
}
aT=int32(*_u8(a,uint32(c)+8))
if aT!=8{goto c
}
aa=Q-16
if n&4194304!=0{goto w
}
s= *_i32(a,uint32(aa))
a8=int32(*_u8(a,uint32(s)+4))
if a8&32!=0{goto x
}
ar=Fn12035(m,s,388)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if ar==0{goto c
}
f=ar
l:bd= *_i32(a,uint32(c))
t= *_i32(a,uint32(bd)+16)
if t==f{goto b
}
be=int32(*_u8(a,uint32(f)+16))
if be&1!=0{goto y
}
av=t
z:u= *_i32(a,uint32(av)+8)
aw=base.B2i32(u==f)
if u==f{v=aw
goto d
}
if u!=0{av=u
goto z
}
v=aw
d:ax=v
A:if ax!=0{goto b
}
c:J= *_i32(a,uint32(l))
if J&4096!=0{goto B
}
C:if J&32768==0{goto e
}
bi=int32(*_u8(a,uint32(c)+8))
if bi!=8{goto e
}
ay= *(*int32)(unsafe.Add(a,_consts[14]))
if ay==0{goto f
}
k=ay
D:K= *_i32(a,uint32(k)+16)
bj=int32(*_u8(a,uint32(k)+24))
if bj==8{goto E
}
if K!=0{aA=K
goto F
}
L= *_i32(a,uint32(k)+12)
if L!=0{goto G
}
H:az= *_i32(a,uint32(k)+32)
if az!=0{k=az
goto D
}
f:aA=0
F:g=aA
I:if g==0{goto e
}
bn= *_i32(a,uint32(c))
w= *_i32(a,uint32(bn)+16)
if w==g{goto b
}
bo=int32(*_u8(a,uint32(g)+16))
if bo&1!=0{goto J
}
aE=w
K:x= *_i32(a,uint32(aE)+8)
aF=base.B2i32(x==g)
if x==g{y=aF
goto g
}
if x!=0{aE=x
goto K
}
y=aF
g:aG=y
L:if aG!=0{goto b
}
e:if D!=0{goto M
}
m:br= *(*int32)(unsafe.Add(a,_consts[14]))
bs= *_i32(a,uint32(br)+12)
bt= *_i32(a,uint32(bs)+4)
bu=Fn12049(m,J,c,int32(uint32(bt)>>31),0)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu!=0{goto b
}
n:bA= *_i32(a,uint32(l0)+12)
Fn12063(m,bA,c)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *_i32(a,uint32(l0))
return bC
j:c=Y
n=Z
D=0
goto k
t: *_i32(a,uint32(l0))=l1
Fn12084(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *(*int32)(unsafe.Add(a,_consts[35]))
if aL!=0{goto N
}
T= *_i32(a,uint32(l))
if T&2==0{goto O
}
return l1+28
a:return 0
N:aM= *_i32(a,uint32(l0))
return aM
O:Y=28089048
Z=T
goto j
u:U= *_i32(a,uint32(h))
if U==1{goto P
}
*_i32(a,uint32(h))=U-1
z= *_i32(a,uint32(d))
aQ= *_i32(a,uint32(d)+4)
V= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+8)=V
*_i32(a,uint32(b)+4)=aQ
*_i32(a,uint32(b))=z
A=0
if V&65280==A{B=A
goto o
}
aR= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aR+1
B=A
o:C=b
W=B
goto v
P:bD= *_i64(a,uint32(h)+8)
aO= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+8)=aO
*_i64(a,uint32(b))=bD
Fn11458(m,h)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
B=0
goto o
b:return l1+28
Q:bw= *_i32(a,uint32(c))
bx= *_i32(a,uint32(bw)+16)
by=Fn12061(m,E,bx)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by==0{goto n
}
goto b
w:E= *_i32(a,uint32(aa))
if n&524288!=0{goto Q
}
ab= *_i32(a,uint32(E))
if ab==0{goto c
}
ac=E+4
i=ac
R:aU=int32(*_u8(a,uint32(i+6)))
if aU&8!=0{goto S
}
o= *_i32(a,uint32(i))
a0=int32(*_u8(a,uint32(o)+4))
if a0&32!=0{goto T
}
ag=Fn12035(m,o,388)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if ag==0{goto h
}
e=ag
p:a5= *_i32(a,uint32(c))
p= *_i32(a,uint32(a5)+16)
if p==e{goto b
}
a6=int32(*_u8(a,uint32(e)+16))
if a6&1!=0{goto U
}
ak=p
V:q= *_i32(a,uint32(ak)+8)
al=base.B2i32(q==e)
if q==e{r=al
goto i
}
if q!=0{ak=q
goto V
}
r=al
i:am=r
W:if am!=0{goto b
}
h:an=i+8
if uint32(an)<uint32(ac+ab<<3){i=an
goto R
}
goto c
S:aV= *_i32(a,uint32(i))
aW= *_i32(a,uint32(c))
aX= *_i32(a,uint32(aW)+16)
aY=Fn12061(m,aV,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{goto h
}
goto b
T:a1= *(*int32)(unsafe.Add(a,_consts[54]))
ad= *_i32(a,uint32(o))
if uint32(int32(uint32(ad-1)>>2))<uint32(a1){goto X
}
Y:af=Fn12027(m,o,0,128)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if af!=0{e=af
goto p
}
goto h
X:a2= *(*int32)(unsafe.Add(a,_consts[53]))
ae= *_i32(a,uint32(a2+ad))
if ae!=0{e=ae
goto p
}
goto Y
U:ah= *_i32(a,uint32(p)+312)
if ah==0{goto Z
}
a7= *_i32(a,uint32(p)+328)
F=a7
G=ah-1
aa:ai= *_i32(a,uint32(F))
aj=base.B2i32(ai==e)
if ai==e{r=aj
goto i
}
if G!=0{F=F+4
G=G-1
goto aa
}
r=aj
goto i
Z:am=0
goto W
x:a9= *(*int32)(unsafe.Add(a,_consts[54]))
ao= *_i32(a,uint32(s))
if uint32(int32(uint32(ao-1)>>2))<uint32(a9){goto ab
}
ac:aq=Fn12027(m,s,0,128)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if aq!=0{f=aq
goto l
}
goto c
ab:ba= *(*int32)(unsafe.Add(a,_consts[53]))
ap= *_i32(a,uint32(ba+ao))
if ap!=0{f=ap
goto l
}
goto ac
y:as= *_i32(a,uint32(t)+312)
if as==0{goto ad
}
bf= *_i32(a,uint32(t)+328)
H=bf
I=as-1
ae:at= *_i32(a,uint32(H))
au=base.B2i32(at==f)
if at==f{v=au
goto d
}
if I!=0{H=H+4
I=I-1
goto ae
}
v=au
goto d
ad:ax=0
goto A
B:j=0
bg=Fn11607(m,c,j,j,j,j,j)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto b
}
goto C
E:bk= *_i32(a,uint32(K)+16)
g=bk
goto I
G:bl=int32(*_u8(a,uint32(L)))
if bl!=1{goto f
}
bm= *_i32(a,uint32(L)+12)
if bm!=0{goto f
}
goto H
J:aB= *_i32(a,uint32(w)+312)
if aB==0{goto af
}
bp= *_i32(a,uint32(w)+328)
N=bp
O=aB-1
ag:aC= *_i32(a,uint32(N))
aD=base.B2i32(aC==g)
if aC==g{y=aD
goto g
}
if O!=0{N=N+4
O=O-1
goto ag
}
y=aD
goto g
af:aG=0
goto L
M:bq= *_i32(a,uint32(D)+24)
if bq!=0{goto n
}
goto m
goto m
}
func Fn13301(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,b,q,e,U,V,r,s int64
var t,u,W,X,Y,Z,g,aa,ab,ac,ad,ae,c,af,ag,ah int32
var ai,aj,ak,al,j,am,an,v,ao,ap,aq,d,ar,as,at,au int32
var w,x,y,k,z,av,A,aw,B,C,l,ax,D,ay,az,aA int32
var E,F,G,f,aB,H,aC,aD,aE,aF,aG,aH,I,h,J,n int32
var K,L,o,N,O,P,Q,R,aI,aJ,aK,aL,S,T,i int32
_,_,_,_=Y,ab,ad,az
p= *_i64(a,uint32(l0)+40)
if p!=int64(-9223372036854775807-1){goto g
}
b=0
h:t= *_i32(a,uint32(l0)+8)
if t&4!=0{goto i
}
if t&8!=0{goto j
}
av= *_i32(a,uint32(l0)+28)
A= *_i32(a,uint32(l0)+16)
aw= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(A+(aw|base.I32_wrap_i64(b))<<2))
if B!= -1{goto k
}
l:ay= *_i32(a,uint32(l0)+20)
if uint32(ay)<uint32(av){goto b
}
az=Fn13288(m,l0,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:E= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=E+1
F= *_i32(a,uint32(l0)+16)
G=E<<5
f=F+G
aB= *_i32(a,uint32(l0)+12)
H=(aB|base.I32_wrap_i64(b))<<2
aC= *_i32(a,uint32(F+H))
*_i32(a,uint32(f)+12)=aC
aD= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aD+H))=G
V= *_i64(a,uint32(l0)+40)
if V<=b{goto m
}
n: *_i32(a,uint32(f)+24)=0
*_i64(a,uint32(f)+16)=b
aE= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aE+1
aF= *_i32(a,uint32(l1)+4)
aG= *_i32(a,uint32(l1)+8)
aH= *_i32(a,uint32(l1))
*_i32(a,uint32(f))=aH
S=aF
T=aG
i=f
o: *_i32(a,uint32(i)+8)=T
*_i32(a,uint32(i)+4)=S
return i
g:b=p
goto h
c:I= *_i32(a,uint32(l0)+16)
h=base.I32_wrap_i64(b)
J=I+h<<4
n= *_i32(a,uint32(l0)+20)
if uint64(b)<=uint64(base.I64_extend_i32_u(n)){goto d
}
if n==h{goto d
}
K=4
L=n<<(uint(K)%32)
o=L+I+8
N=h<<(uint(K)%32)-L
p: *_i32(a,uint32(o))=0
O=16
P=N-O
if P!=0{o=o+O
N=P
goto p
}
d:Q=1
R=h+Q
*_i32(a,uint32(l0)+20)=R
*_i64(a,uint32(l0)+40)=base.I64_extend_i32_u(R)
aI= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aI+Q
aJ= *_i32(a,uint32(l1)+4)
aK= *_i32(a,uint32(l1)+8)
aL= *_i32(a,uint32(l1))
*_i32(a,uint32(J))=aL
S=aJ
T=aK
i=J
goto o
i:u= *_i32(a,uint32(l0)+20)
if uint64(b)<uint64(base.I64_extend_i32_u(u)){goto q
}
g= *_i32(a,uint32(l0)+28)
q=base.I64_extend_i32_u(g)
if uint64(b)<uint64(q){goto c
}
if uint64(q)<=uint64(int64(uint64(b)>>1)){goto e
}
aa= *_i32(a,uint32(l0)+24)
if uint32(aa)<=uint32(int32(uint32(g)>>1)){goto e
}
ab=Fn13260(m,l0,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
q:W= *_i32(a,uint32(l0)+16)
X=int32(*_u8(a,uint32(W+base.I32_wrap_i64(b)<<4)+8))
if X!=0{goto r
}
Y=Fn13267(m,l0,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
r:return 0
a:return 0
e:if uint32(g)<=uint32(u){goto s
}
t:ad=Fn13267(m,l0,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
s: *_i32(a,uint32(l0)+28)=g<<1
goto t
j:c= *_i32(a,uint32(l0)+28)
if uint64(b)<uint64(base.I64_extend_i32_u(c)){goto u
}
ao=int32(*_u8(a,uint32(l0)+4))
if ao&128!=0{goto v
}
if c==8{goto w
}
at=Fn11462(m,c*40)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
w=at
x:x=0
y=x-c<<1
*_i32(a,uint32(l0)+12)=y
*_i32(a,uint32(l0)+8)=16
k=c<<3
z=w+k
*_i32(a,uint32(l0)+16)=z
if k==x{goto b
}
base.MemoryFill(m,z+y<<2,int32(255),k)
goto b
u:af=int32(*_u8(a,uint32(l0)+4))
if af&128!=0{goto y
}
if c==8{goto z
}
ak=Fn11462(m,c<<4|8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
j=ak
f:am=20
*_u8(a,uint32(l0)+8)=uint8(am)
an= *_i32(a,uint32(l0)+12)
v=j-an<<2
*_i32(a,uint32(l0)+16)=v
*_i64(a,uint32(v-8))= -1
goto c
y:ag=Fn11413(m,c<<4|8)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=ag
goto f
z:ai=Fn11446(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j=ai
goto f
v:ap=Fn11413(m,c*40)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
w=ap
goto x
w:d=Fn11450(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l0)+12)= -16
as=16
*_u8(a,uint32(l0)+8)=uint8(as)
e= -1
*_i64(a,uint32(d))=e
*_i64(a,uint32(d)+8)=e
*_i64(a,uint32(d)+16)=e
*_i64(a,uint32(d)+24)=e
*_i64(a,uint32(d)+32)=e
*_i64(a,uint32(d)+40)=e
*_i64(a,uint32(d)+48)=e
*_i64(a,uint32(d)+56)=e
*_i32(a,uint32(l0)+16)=d- -64
goto b
k:C=B
A:l=C+A
U= *_i64(a,uint32(l)+16)
if U!=b{goto B
}
ax= *_i32(a,uint32(l)+24)
if ax==0{return 0
}
B:D= *_i32(a,uint32(l)+12)
if D!= -1{C=D
goto A
}
goto l
m:r=b+1
if r<b{goto C
}
s=r
D: *_i64(a,uint32(l0)+40)=s
goto n
C:s=9223372036854775807
goto D
}
func Fn13639(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var q,B,C,D,b,E,e,r,F,G,H,I,J,K,n,L int32
var N,o,O,P,Q,j,R,S,f,T,U,V,W,X,s,Y int32
var g,Z,t,aa,ab,ac,ad,ae,u,af,v,ag,ah,ai,aj,ak int32
var al,am,w,x,an int32
var h,k,y,l,ao,ap,aq,c int64
var d,z,p,A,i float64
q=0
h=0
B=m.G0
C=m.G4
if B-C<65536{goto k
}
D=m.G0
b=D-96
m.G0=b
E=0
*_u8(a,uint32(l1))=uint8(E)
e=l0
l:r=int32(*_u8(a,uint32(e)+8))
if r!=10{goto m
}
w= *_i32(a,uint32(e))
x=w+8
an=int32(*_u8(a,uint32(w)+16))
if an!=4{e=x
goto l
}
aq= *_i64(a,uint32(x))
c=aq
a:m.G0=b+96
return c
k:base.Wasm_trap_unreachable()
for{}
n:c=1
goto a
o:c=h
goto a
p:base.Wasm_trap_unreachable()
for{}
m:switch r-3{case 0:goto n
case 1:goto p
case 2:goto q
case 3:goto r
case 4,6:case 5:goto s
default:goto o
}
am=1
*_u8(a,uint32(l1))=uint8(am)
c=h
goto a
s:v= *_i32(a,uint32(e))
ag= *_i32(a,uint32(v)+20)
ah= *_i32(a,uint32(ag)+72)
ai=m.T0[ah].(func(*base.Module,int32,int32,int32)int32)(m,v,b- -64,4)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai!= -1{goto t
}
e:al=1
*_u8(a,uint32(l1))=uint8(al)
c=h
goto a
r:K=0
*_u8(a,uint32(b)+87)=uint8(K)
n= *_i32(a,uint32(e))
L=int32(*_i8(a,uint32(n)+20))
if L<=57{goto u
}
v:P=1
*_u8(a,uint32(l1))=uint8(P)
c=h
goto a
q:d= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(d)<<1){goto w
}
if base.F64_lt(d,float64(-9.223372036854776e+18))|base.F64_ge(d,float64(9.223372036854776e+18))!=0{goto x
}
k=base.I64_trunc_sat_f64_s(d)
f:if base.F64_lt(d,float64(-9.223372036854776e+18))!=0{goto d
}
if base.F64_ge(d,float64(9.223372036854776e+18))!=0{goto d
}
if base.F64_eq(d,base.F64_convert_i64_s(k))!=0{goto d
}
*_f64(a,uint32(b)+8)=d
*_i32(a,uint32(b))= -1
Fn13870(m,8192,8745268,b)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
d:I= *(*int32)(unsafe.Add(a,_consts[35]))
if I==0{c=k
goto a
}
J=1
*_u8(a,uint32(l1))=uint8(J)
c=k
goto a
w: *_f64(a,uint32(b)+24)=d
*_i32(a,uint32(b)+16)= -1
Fn13870(m,2,9049688,b+16)
a=m.M
F=m.ExcPending
if F==0{k=0
goto f
}
b:return 0
x: *_i32(a,uint32(b)+32)= -1
*_f64(a,uint32(b)+40)=d
Fn13870(m,2,9049688,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
z=float64(1.8446744073709552e+19)
p=base.F64_copysign(base.F64_sub(d,base.F64_mul(base.F64_trunc(base.F64_mul(d,float64(5.421010862427522e-20))),z)),d)
if base.F64_lt(p,float64(0))!=0{goto y
}
A=p
z:k=base.I64_trunc_sat_f64_u(A)
goto f
y:A=base.F64_add(p,z)
goto z
A:Q=int32(*_u8(a,uint32(b)+87))
if Q!=1{g=q
goto g
}
if o==4{f=q
goto h
}
j= *_i32(a,uint32(e))
R=int32(*_u8(a,uint32(j)+4))
if R&64!=0{f=j
goto h
}
S= *_i32(a,uint32(j))
*_i32(a,uint32(j))=S+1
f=j
h:Fn13870(m,2,9052556,0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U= *(*int32)(unsafe.Add(a,_consts[35]))
if U==0{g=f
goto g
}
V=1
*_u8(a,uint32(l1))=uint8(V)
if f==0{c=h
goto a
}
W=int32(*_u8(a,uint32(f)+4))
if W&64!=0{c=h
goto a
}
X= *_i32(a,uint32(f))
s=X-1
*_i32(a,uint32(f))=s
if s!=0{c=h
goto a
}
Fn11415(m,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
c=h
goto a
u:N= *_i32(a,uint32(n)+16)
o=Fn13637(m,n+20,N,b- -64,b+88,1,0,b+87)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if o!=0{goto A
}
goto v
g:if o==4{goto c
}
i= *_f64(a,uint32(b)+88)
if 18437736874454810623<uint64(base.I64_reinterpret_f64(i)<<1){l=0
goto i
}
if base.F64_gt(i,float64(0))!=0{goto B
}
y=int64(-9223372036854775807-1)
C:if base.F64_lt(i,float64(-9.223372036854776e+18))|base.F64_ge(i,float64(9.223372036854776e+18))!=0{l=y
goto i
}
l=base.I64_trunc_sat_f64_s(i)
i: *_i64(a,uint32(b)+64)=l
if base.F64_eq(i,base.F64_convert_i64_s(l))!=0{goto j
}
if g!=0{goto D
}
Z= *_i32(a,uint32(e))
t=Z
E: *_i32(a,uint32(b)+48)=t
Fn13870(m,8192,8745327,b+48)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[35]))
if ab==0{goto j
}
ac=1
*_u8(a,uint32(l1))=uint8(ac)
j:if g==0{goto c
}
ad=int32(*_u8(a,uint32(g)+4))
if ad&64!=0{goto c
}
ae= *_i32(a,uint32(g))
u=ae-1
*_i32(a,uint32(g))=u
if u!=0{goto c
}
Fn11415(m,g)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
c:ao= *_i64(a,uint32(b)+64)
c=ao
goto a
B:y=9223372036854775807
goto C
D:t=g
goto E
F:ap= *_i64(a,uint32(b)+64)
c=ap
goto a
t:ak= *(*int32)(unsafe.Add(a,_consts[35]))
if ak==0{goto F
}
goto e
goto e
}
func Fn13985(m*base.Module)int32{a:=m.M
var ar,bq,p,br,bs,bt,bu,bv,as,at,i,bw,bx,by,bz,bA int32
var au,av,x,y,aw,P,bB,Q,ax,R,S,bC,ay,bD,az,q int32
var aA,z,r,s,bE,A,bF,bG,aB,bH,aC,bI,aD,bJ,bK,bL int32
var T,aE,bM,U,d,bN,c,bO,aF,bP,aG,B,V,aH,aI,bQ int32
var W,aJ,bR,aK,bS,C,bT,aL,bU,aM,aN,bV,bW,j,bX,e int32
var bY,aO,D,X,aP,aQ,bZ,Y,aR,b0,aS,b1,E,b2,aT,b3 int32
var aU,aV,b4,b5,t,b,f,aW,b6,aX,aY,b7,Z,F,b8,b9 int32
var aZ,ca,a0,cb,aa,a1,cc,ab,a2,cd,ce,cf,cg,a3,a4,k int32
var ch,ci,cj,ck,cl,a5,a6,G,H,a7,ac,cm,ad,a8,ae,af int32
var cn,a9,co,ba,u,bb,l,ag,cp,g,cq,bc,cr,ah,cs,bd int32
var ct,cu,cv,cw,cx,h,cy,cz,cA,I,cB,cC,n,v,ai,cD int32
var aj,J,ak,be,bf,al,o,am,w,bg,an,bh,bi,K,L,bj int32
var bk,cE,bl,bm,bn,cF,ao,N,cG,cH,cI,cJ,ap,bo,cK,aq int32
var cL,cM,cN,cO,cP,cQ,cR,O int32
var cS float64
var bp,cT,cU int64
_=cD
ar=0
bq=m.G0
p=bq-16
m.G0=p
br= *(*int32)(unsafe.Add(a,_consts[61]))
if br==ar{goto p
}
bs=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if bs==0{goto k
}
bt=Fn13957(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{goto q
}
x=9300424
y=0
Fn37763(m)
a=m.M
aw=Fn37989(m,x,61)
a=m.M
if x==aw{goto r
}
P=aw-x
bB=int32(*_u8(a,uint32(P)+uint32(_consts[63])))
if bB!=0{q=y
goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[64]))
if Q==0{q=y
goto c
}
ax= *_i32(a,uint32(Q))
if ax==0{q=y
goto c
}
R=ax
S=Q+4
s:bC=Fn38000(m,x,R,P)
a=m.M
if bC==0{goto t
}
u:az= *_i32(a,uint32(S))
if az!=0{R=az
S=S+4
goto s
}
q=y
c:aA=q
v:z=aA
w:if z==0{goto k
}
r=Fn37997(m,z)
a=m.M
s=Fn11472(m,z,r)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if r!=0{goto x
}
y:if r==0{goto d
}
if s==0{goto d
}
bH=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if bH&1==0{goto d
}
aC=Fn13251(m,28086840,s,r)
a=m.M
if aC==0{goto d
}
bI= *_i32(a,uint32(aC))
aD=4
Fn11012(m,bI,aD,aD)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
d:Fn11415(m,s)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
k:bL=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if bL==0{goto z
}
A:U= *(*int32)(unsafe.Add(a,_consts[61]))
d=Fn37997(m,U)
a=m.M
bN=int32(*_u8(a,uint32(d+U)))
if bN!=47{goto B
}
e=Fn11472(m,U,d)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
aO=0
if d==aO{goto C
}
D=e+d
X=aO
D:aP=X+(D-1)
if uint32(aP)<uint32(e){goto E
}
aQ=X-1
bZ=int32(*_u8(a,uint32(aP)))
if bZ==47{X=aQ
goto D
}
Y=aQ
F:aR=Y+(D-1)
if uint32(aR)<uint32(e){goto G
}
aS=Y-1
b1=int32(*_u8(a,uint32(aR)))
if b1!=47{Y=aS
goto F
}
E=aS
H:b2=int32(*_u8(a,uint32(E+D)))
if b2!=47{goto I
}
aT=E-1
if uint32(e)<=uint32(D+aT){E=aT
goto H
}
b3=47
*_u16(a,uint32(e))=uint16(b3)
t=1
e:b=e
f=t
J:aW=0
*_u8(a,uint32(b+f))=uint8(aW)
if 4096<uint32(f){goto b
}
if f==0{goto b
}
if b==0{goto b
}
b6=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if b6&1==0{goto b
}
aX=47
aY=Fn37989(m,b+1,aX)
a=m.M
b7=int32(*_u8(a,uint32(aY)))
if b7==aX{goto K
}
Z=0
L:if Z==0{goto b
}
F=Z
M:b8=0
*_u8(a,uint32(F))=uint8(b8)
b9=Fn37997(m,b)
a=m.M
aZ=Fn13251(m,28086840,b,b9)
a=m.M
if aZ!=0{goto N
}
O:aa=47
*_u8(a,uint32(F))=uint8(aa)
a1=Fn37989(m,F+1,aa)
a=m.M
cc=int32(*_u8(a,uint32(a1)))
if cc==aa{goto P
}
ab=0
Q:if ab!=0{F=ab
goto M
}
b:a2= *(*int32)(unsafe.Add(a,_consts[66]))
if a2==0{goto f
}
cd=int32(*_u8(a,uint32(a2)))
if cd==0{goto f
}
ce=Fn13957(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if ce!=0{goto R
}
G=9186843
H=0
Fn37763(m)
a=m.M
a7=Fn37989(m,G,61)
a=m.M
if G==a7{goto S
}
ac=a7-G
cm=int32(*_u8(a,uint32(ac)+uint32(_consts[67])))
if cm!=0{u=H
goto g
}
ad= *(*int32)(unsafe.Add(a,_consts[64]))
if ad==0{u=H
goto g
}
a8= *_i32(a,uint32(ad))
if a8==0{u=H
goto g
}
ae=a8
af=ad+4
T:cn=Fn38000(m,G,ae,ac)
a=m.M
if cn==0{goto U
}
V:ba= *_i32(a,uint32(af))
if ba!=0{ae=ba
af=af+4
goto T
}
u=H
g:bb=u
W:l=bb
X:if l==0{goto f
}
ag=Fn37997(m,l)
a=m.M
if ag!=0{goto Y
}
g=0
Z:cS=Fn11081(m)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
bp=base.I64_trunc_sat_f64_s(cS)
bc=Fn13251(m,28117400,b,f)
a=m.M
if bc!=0{goto aa
}
ah=Fn11413(m,16)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
*_i64(a,uint32(ah))=0
bd=Fn11413(m,56)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
*_i32(a,uint32(ah)+8)=bd
Fn13253(m,bd,8,8503,1)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
*_i32(a,uint32(p)+8)=13
*_i32(a,uint32(p))=ah
cv=Fn13293(m,28117400,b,f,p)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx= *_i32(a,uint32(cv))
h=cx
ab:cT= *_i64(a,uint32(h))
if cT<bp{goto ac
}
ad:cP= *_i32(a,uint32(h)+8)
Fn11012(m,cP,2,32)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
f:Fn11415(m,b)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
O=aW
i:m.G0=p+16
return O
p:O= -1
goto i
a:return 0
q:bv= *(*int32)(unsafe.Add(a,_consts[68]))
as=11
at= *_i32(a,uint32(bv)+uint32(_consts[69]))
if at!=0{goto ae
}
af:av=0
ag:z=av
goto w
ae:i=at
ah:bw= *_i32(a,uint32(i))
if bw!=1863{goto l
}
bx= *_i32(a,uint32(i)+4)
if bx!=as{goto l
}
by= *_i32(a,uint32(i)+8)
bz=Fn37983(m,by,9300424,as)
a=m.M
if bz==0{bA= *_i32(a,uint32(i)+16)
av=bA
goto ag
}
l:au= *_i32(a,uint32(i)+20)
if au!=0{i=au
goto ah
}
goto af
r:aA=0
goto v
ai:q=ay+1
goto c
t:ay=R+P
bD=int32(*_u8(a,uint32(ay)))
if bD==61{goto ai
}
goto u
x:A=s
aj:bF=int32(*_u8(a,uint32(A)))
bG=int32(*_u8(a,uint32(bF)+uint32(_consts[52])))
*_u8(a,uint32(A))=uint8(bG)
aB=A+1
if uint32(aB)<uint32(s+r){A=aB
goto aj
}
goto y
z:T=0
aE= *(*int32)(unsafe.Add(a,_consts[66]))
if aE==T{O=T
goto i
}
bM=int32(*_u8(a,uint32(aE)))
if bM==0{O=T
goto i
}
goto A
B:c=Fn11462(m,d+2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
aF=d+1
if aF!=0{goto ak
}
al:aG=0
if d==aG{goto am
}
B=c+d
V=aG
an:aH=V+(B-1)
if uint32(aH)<uint32(c){goto ao
}
aI=V-1
bQ=int32(*_u8(a,uint32(aH)))
if bQ==47{V=aI
goto an
}
W=aI
ap:aJ=W+(B-1)
if uint32(aJ)<uint32(c){goto aq
}
aK=W-1
bS=int32(*_u8(a,uint32(aJ)))
if bS!=47{W=aK
goto ap
}
C=aK
ar:bT=int32(*_u8(a,uint32(C+B)))
if bT!=47{goto as
}
aL=C-1
if uint32(c)<=uint32(B+aL){C=aL
goto ar
}
bU=47
*_u16(a,uint32(c))=uint16(bU)
j=1
h:bX=47
*_u8(a,uint32(c+j))=uint8(bX)
b=c
f=j+1
goto J
ak:bP= *(*int32)(unsafe.Add(a,_consts[61]))
base.MemoryCopy(m,c,bP,aF)
goto al
am:j=0
goto h
ao:bW=47
*_u16(a,uint32(c))=uint16(bW)
j=1
goto h
aq:bR=46
*_u16(a,uint32(c))=uint16(bR)
j=1
goto h
as:aM=d+C
aN=1
bV=0
*_u8(a,uint32(aM+c+aN))=uint8(bV)
j=aM+aN
goto h
C:t=0
goto e
E:b5=47
*_u16(a,uint32(e))=uint16(b5)
t=1
goto e
G:b0=46
*_u16(a,uint32(e))=uint16(b0)
t=1
goto e
I:aU=d+E
aV=1
b4=0
*_u8(a,uint32(aU+e+aV))=uint8(b4)
t=aU+aV
goto e
K:Z=aY
goto L
N:ca= *_i32(a,uint32(aZ))
a0=4
Fn11012(m,ca,a0,a0)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
goto O
P:ab=a1
goto Q
R:cg= *(*int32)(unsafe.Add(a,_consts[68]))
a3=13
a4= *_i32(a,uint32(cg)+uint32(_consts[70]))
if a4!=0{goto at
}
au:a6=0
av:l=a6
goto X
at:k=a4
aw:ch= *_i32(a,uint32(k))
if ch!=1953{goto m
}
ci= *_i32(a,uint32(k)+4)
if ci!=a3{goto m
}
cj= *_i32(a,uint32(k)+8)
ck=Fn37983(m,cj,9186843,a3)
a=m.M
if ck==0{cl= *_i32(a,uint32(k)+16)
a6=cl
goto av
}
m:a5= *_i32(a,uint32(k)+20)
if a5!=0{k=a5
goto aw
}
goto au
S:bb=0
goto W
ax:u=a9+1
goto g
U:a9=ae+ac
co=int32(*_u8(a,uint32(a9)))
if co==61{goto ax
}
goto V
Y:cp=int32(*_u8(a,uint32(ag+l-1)))
g=ag-base.B2i32(cp==47)
goto Z
aa:cr= *_i32(a,uint32(bc))
h=cr
goto ab
ac:cy= *_i32(a,uint32(h)+8)
Fn13316(m,cy)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=int32(*_u8(a,uint32(b)))
if cA!=47{goto ay
}
n=f
v=b
ai=ar
az:cD=base.B2i32(uint32(g)<uint32(n))
if uint32(g)<uint32(n){goto aA
}
aj=v
aB:if uint32(g)<uint32(n){goto aC
}
J=l
aD:if uint32(n)<uint32(g){goto aE
}
ak=g
aF:if ak==0{goto aG
}
be=int32(*_u8(a,uint32(aj)))
if be==0{goto aH
}
bf=1
al=aj+bf
o=J
am=ak-bf
w=be
aI:bg=int32(*_u8(a,uint32(o)))
if w!=bg{K=o
L=w
goto j
}
if bg==0{K=o
L=w
goto j
}
if am==0{K=o
L=w
goto j
}
an=1
bh=o+an
bi=int32(*_u8(a,uint32(al)))
if bi!=0{al=al+an
o=bh
am=am-an
w=bi
goto aI
}
K=bh
L=0
j:bj=K
bk=L
aJ:cE=int32(*_u8(a,uint32(bj)))
bl=bk-cE
aK:if bl==0{goto aL
}
cL= *(*int32)(unsafe.Add(a,_consts[66]))
cM= *_i32(a,uint32(h)+8)
Fn11011(m,v,cL,cM)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
n:if ai!=0{goto aM
}
o:cU= *(*int64)(unsafe.Add(a,_consts[71]))
*_i64(a,uint32(h))=cU+bp
goto ad
ay:I=Fn13814(m,b,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if I==0{goto f
}
cC=Fn37997(m,I)
a=m.M
n=cC
v=I
ai=I
goto az
aA:aj=l
goto aB
aC:J=v
goto aD
aE:ak=n
goto aF
aG:bl=0
goto aK
aH:bj=J
bk=0
goto aJ
aL:bm=47
bn=Fn37989(m,J+g,bm)
a=m.M
cF=int32(*_u8(a,uint32(bn)))
if cF==bm{goto aN
}
ao=0
aO:if ao==0{goto n
}
N=ao
aP:cG=0
*_u8(a,uint32(N))=uint8(cG)
cH= *(*int32)(unsafe.Add(a,_consts[66]))
cI= *_i32(a,uint32(h)+8)
Fn11011(m,v,cH,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
ap=47
*_u8(a,uint32(N))=uint8(ap)
bo=Fn37989(m,N+1,ap)
a=m.M
cK=int32(*_u8(a,uint32(bo)))
if cK==ap{goto aQ
}
aq=0
aR:if aq!=0{N=aq
goto aP
}
goto n
aN:ao=bn
goto aO
aQ:aq=bo
goto aR
aM:Fn11415(m,ai)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
goto o
goto o
}
func Fn15724(m*base.Module,l0 int32)int32{a:=m.M
var o,p,q,c,U,r,s,V,W,X,Y,Z,t,aa,u,ab int32
var d,ac,ad,v,ae,w,af,e,ag,x,ah,y,ai,z,aj,f int32
var ak,A,al,B,am,C,an,g,ao,ap,D,aq,E,ar,h,as int32
var at,F,au,G,av,i,aw,ax,H,ay,I,az,j,aA,J,aB int32
var K,aC,L,aD,k,aE,N,aF,O,aG,P,aH,l,aI,Q,aJ int32
var R,aK,S,aL,n,aM,T,aN,aO,b int32
o=0
if l0==o{goto d
}
p= *_i32(a,uint32(l0)+64)
if p==0{goto e
}
q= *_i32(a,uint32(l0)+68)
if q!=0{goto f
}
c=p
g:U= *_i32(a,uint32(c)+4)
switch U-1{case 0,1:goto h
case 2:goto i
case 3:goto j
case 4,5:goto k
case 6:goto l
case 7:goto m
case 8,12:goto n
case 9,13:goto o
case 10:goto p
case 11:goto q
default:b=o
case 17:goto r
}
b:return b
d:return 0
e:return 0
r:Q= *_i32(a,uint32(c)+12)
if Q==0{goto s
}
aN=Fn15725(m,l0,8565601,Q)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
b=aN
goto b
o:N= *_i32(a,uint32(c)+8)
if N==0{goto t
}
aF= *_i32(a,uint32(l0)+88)
O=Fn15102(m,aF,N,-1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if O!=0{b=O
goto b
}
P= *_i32(a,uint32(l0)+20)
if P!=0{goto u
}
l=0
Fn15147(m,l,l,l,1,l)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
v: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
q:J= *_i32(a,uint32(c)+8)
if J==0{goto w
}
aB= *_i32(a,uint32(l0)+88)
K=Fn15102(m,aB,J,-1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if K!=0{b=K
goto b
}
L= *_i32(a,uint32(l0)+20)
if L!=0{goto x
}
k=0
Fn15147(m,k,k,k,1,k)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
y: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
p:ax= *_i32(a,uint32(l0)+88)
H=Fn15102(m,ax,8489912,-1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if H!=0{b=H
goto b
}
I= *_i32(a,uint32(l0)+20)
if I!=0{goto z
}
j=0
Fn15147(m,j,j,j,1,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
A: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
n:at= *_i32(a,uint32(l0)+88)
F=Fn15102(m,at,8487896,-1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if F!=0{b=F
goto b
}
G= *_i32(a,uint32(l0)+20)
if G!=0{goto B
}
i=0
Fn15147(m,i,i,i,1,i)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
C: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
m:ap= *_i32(a,uint32(l0)+88)
D=Fn15102(m,ap,8489266,-1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if D!=0{b=D
goto b
}
E= *_i32(a,uint32(l0)+20)
if E!=0{goto D
}
h=0
Fn15147(m,h,h,h,1,h)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
E: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
l:A= *_i32(a,uint32(c)+8)
if A==0{goto F
}
al= *_i32(a,uint32(l0)+88)
B=Fn15102(m,al,A,-1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if B!=0{b=B
goto b
}
C= *_i32(a,uint32(l0)+20)
if C!=0{goto G
}
g=0
Fn15147(m,g,g,g,1,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
H: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
k:x= *_i32(a,uint32(c)+8)
if x==0{goto I
}
ah= *_i32(a,uint32(l0)+88)
y=Fn15102(m,ah,x,-1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if y!=0{b=y
goto b
}
z= *_i32(a,uint32(l0)+20)
if z!=0{goto J
}
f=0
Fn15147(m,f,f,f,1,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
K: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
j:ad= *_i32(a,uint32(l0)+88)
v=Fn15102(m,ad,8722728,-1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if v!=0{b=v
goto b
}
w= *_i32(a,uint32(l0)+20)
if w!=0{goto L
}
e=0
Fn15147(m,e,e,e,1,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
M: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
i:Z= *_i32(a,uint32(l0)+88)
t=Fn15102(m,Z,8450980,-1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if t!=0{b=t
goto b
}
u= *_i32(a,uint32(l0)+20)
if u!=0{goto N
}
d=0
Fn15147(m,d,d,d,1,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
O: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
return 0
h:r= *_i32(a,uint32(c)+36)
if r!=0{goto P
}
Q:V= *_i32(a,uint32(c)+8)
return V
f:c=q
goto g
R:W= *_i32(a,uint32(c)+8)
X=Fn15725(m,l0,s,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
return X
P:s= *_i32(a,uint32(r)+12)
if s!=0{goto R
}
goto Q
a:return 0
N:Fn15273(m,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto O
L:Fn15273(m,w)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto M
I:return 0
J:Fn15273(m,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto K
F:return 0
G:Fn15273(m,C)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto H
D:Fn15273(m,E)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto E
B:Fn15273(m,G)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto C
z:Fn15273(m,I)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto A
w:return 0
x:Fn15273(m,L)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto y
t:return 0
u:Fn15273(m,P)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto v
s:aJ= *_i32(a,uint32(l0)+88)
R=Fn15102(m,aJ,8565601,-1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if R!=0{goto S
}
S= *_i32(a,uint32(l0)+20)
if S!=0{goto T
}
n=0
Fn15147(m,n,n,n,1,n)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
T=0
U:return T
S:T=R
goto U
T:Fn15273(m,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
goto c
}
func Fn17468(m*base.Module,l0 int32)int32{a:=m.M
var au,bL,g,b,bM,I,av,bN,bO,aw,ax,bP,ay,az,W,X int32
var aA,aB,aC,Y,J,Z,u,K,aa,ab,aD,aE,v,ac,aF,bQ int32
var bR,bS,p,ad,aG,aH,aI,A,aJ,bT,aK,aL,ae,aM,aN,bU int32
var L,aO,aP,aQ,aR,aS,aT,aU,h,c,af,N,d,e,f,o int32
var aV,aW,w,ag,aX,bV,bW,bX,q,ah,aY,aZ,a0,B,a1,bY int32
var a2,a3,ai,a4,a5,bZ,O,a6,P,b0,b1,b2,a7,a8,x,aj int32
var a9,b3,b4,b5,r,ak,ba,bb,bc,C,bd,b6,be,bf,al,bg int32
var bh,b7,Q,bi,b8,bj,bk,bl,y,am,bm,b9,ca,cb,s,an int32
var bn,bo,bp,D,bq,cc,br,bs,ao,bt,bu,cd,R,bv,S,ce int32
var cf,cg,E,ch,ci,cj,ck,T,cl,cm,cn,z,ap,bw,co,cp int32
var cq,t,aq,bx,by,bz,F,bA,cr,bB,bC,ar,bD,bE,cs,U int32
var bF,ct,as,i,j,k,l,n,bG,cu,cv,bH,G,V,cw,cx int32
var cy,H,bI,cz,bJ,cA,bK,at int32
au=0
bL=m.G0
g=bL-1024
m.G0=g
b=Fn19438(m,11074)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
if b!=0{goto y
}
z:if b!=0{goto A
}
B:if b==0{goto p
}
I=au
av=au
C:bN=Fn17214(m,l0,g,1024)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN<=0{goto c
}
aw=0
if I!=0{goto D
}
az=aw
E:W=int32(*_u8(a,uint32(g)))
if uint32(W)<=13{goto F
}
G:aA=W
aB=az
aC=0
H:Y=aC
J=aA
Z=aB
u=g
K=g
aa=aw
ab=av
q:if Y==0{goto I
}
if J!=61{aQ=3
goto r
}
aD=4
J:aE=0
*_u8(a,uint32(u))=uint8(aE)
v=K
K:ac=int32(*_u8(a,uint32(v)))
if ac==0{goto d
}
if ac==34{goto L
}
bR=Fn18775(m,base.I32_extend8_s(ac),8)
a=m.M
if bR!=0{goto M
}
bS=int32(*_u8(a,uint32(v)))
if bS==0{goto d
}
p=v
N:ad=Fn37997(m,p)
a=m.M
if ad<=0{L=aE
goto e
}
aG=p+ad
aH=aG-1
aI=int32(*_u8(a,uint32(aH)))
if aI!=34{goto O
}
aM=aG
aN=aH
P:if aM-2==p{L=0
goto e
}
bU=0
*_u8(a,uint32(aN))=uint8(bU)
Q:L=p
e:aO=L
R:aP=u+1
aR=aD
aS=aP
aT=aO
aU=aP
S:h=aU
c=Z
af=u
N=aR
d=aS
e=aT
f=ab
T:o=int32(*_u8(a,uint32(h)))
if int32(1)<<(uint(o)%32)&9217!=0{goto U
}
aV=0
V:if aV==0{goto W
}
switch N-2{case 0:goto X
default:as=c
case 2:goto Y
}
s:if h!=g{I=as
av=f
goto C
}
c:Fn19455(m,b)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if b==0{goto Z
}
cv= *_i32(a,uint32(b))
bH=cv
aa:if bH<=0{at=b
goto t
}
G=0
ab:V=0
if b==V{H=V
goto f
}
if G<0{H=V
goto f
}
cw= *_i32(a,uint32(b))
if cw<=G{H=V
goto f
}
cx= *_i32(a,uint32(b)+4)
cy= *_i32(a,uint32(cx+G<<2))
H=cy
f:if H==0{goto u
}
bI= *_i32(a,uint32(H)+8)
if bI==0{goto u
}
Fn19455(m,bI)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
u:bJ=G+1
if b==0{goto ac
}
cA= *_i32(a,uint32(b))
bK=cA
ad:if bJ<bK{G=bJ
goto ab
}
at=b
t:m.G0=g+1024
return at
a:return 0
y: *_i32(a,uint32(b)+20)=11075
goto z
p:at=0
goto t
A: *_i32(a,uint32(b)+24)=11070
goto B
v:aA=X
aB=I
aC=1
goto H
F:if int32(1)<<(uint(W)%32)&9217!=0{goto c
}
goto G
ae:X=int32(*_u8(a,uint32(g)))
if 13<uint32(X){goto v
}
if int32(1)<<(uint(X)%32)&9217==0{goto v
}
goto c
D:ax=int32(*_i8(a,uint32(g)))
if uint32(ax)<=127{goto af
}
ay=0
ag:if ay!=0{goto ae
}
az=I
goto E
af:bP=int32(*_u16(a,uint32(ax<<1)+uint32(_consts[72])))
ay=base.B2i32(8&bP!=0)
goto ag
r:aR=aQ
aS=K
aT=aa
aU=u+1
goto S
I:if J&255!=58{aQ=1
goto r
}
aD=2
goto J
d:aO=0
goto R
L:aF=v+1
bQ=int32(*_u8(a,uint32(aF)))
if bQ!=0{p=aF
goto N
}
goto d
M:v=v+1
goto K
O:A=p+ad-2
aJ=aI
ah:bT=Fn18775(m,base.I32_extend8_s(aJ),8)
a=m.M
if bT==0{goto Q
}
aK=0
*_u8(a,uint32(A+1))=uint8(aK)
if uint32(A)<uint32(p){L=aK
goto e
}
aL=int32(*_u8(a,uint32(A)))
ae=A-1
if aL!=34{A=ae
aJ=aL
goto ah
}
aM=ae+2
aN=ae+1
goto P
b:bG=1
h=h+bG
c=i
af=af+bG
N=j
d=k
e=l
f=n
goto T
ai:i=c
j=4
k=d
l=e
n=f
goto b
Y:z=d
aj:ap=int32(*_u8(a,uint32(z)))
if ap==0{goto g
}
if ap==34{goto ak
}
cp=Fn18775(m,base.I32_extend8_s(ap),8)
a=m.M
if cp!=0{goto al
}
cq=int32(*_u8(a,uint32(z)))
if cq==0{goto g
}
t=z
am:aq=Fn37997(m,t)
a=m.M
if aq<=0{U=0
goto h
}
bx=t+aq
by=bx-1
bz=int32(*_u8(a,uint32(by)))
if bz!=34{goto an
}
bD=bx
bE=by
ao:if bD-2==t{U=0
goto h
}
cs=0
*_u8(a,uint32(bE))=uint8(cs)
ap:U=t
h:bF=U
aq:Fn17474(m,c,e,bF)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
as=c
goto s
i:if b!=0{goto ar
}
as:Fn19451(m,b,11071)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
goto p
w:ch= *_i32(a,uint32(E))
Fn18829(m,ch,9131723,1000)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(E)+4)
Fn18829(m,cj,9131723,1001)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
T= *_i32(a,uint32(E)+8)
if T!=0{goto at
}
au:Fn18829(m,E,9131723,1004)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
goto i
U:aV=base.B2i32(uint32(o)<=13)
goto V
W:switch N-1{case 0:goto av
case 1:goto aw
case 2:goto ax
case 3:goto ay
case 4:case 5:goto az
default:i=c
j=N
k=d
l=e
n=f
goto b
}
if o==34{goto aA
}
bl=5
aB:i=c
j=bl
k=d
l=e
n=f
goto b
aC:i=c
j=6
k=d
l=e
n=4
goto b
x:i=bj
j=3
k=bk
l=0
n=f
goto b
ay:switch o-34{case 0:i=c
j=5
k=d
l=e
n=f
goto b
default:goto ai
case 6:goto aC
case 25:goto aD
}
ax:Y=1
J=o
Z=c
u=h
K=d
aa=e
ab=f
goto q
az:if o!=41{goto aE
}
a7=f
aF:i=c
j=a7
k=d
l=e
n=f
goto b
aw:switch o-40{case 0:goto aG
default:i=c
j=2
k=d
l=e
n=f
goto b
case 19:goto aH
}
av:Y=0
J=o
Z=c
u=h
K=d
aa=e
ab=f
goto q
aG:i=c
j=6
k=d
l=e
n=2
goto b
aH:aW=0
*_u8(a,uint32(h))=uint8(aW)
w=d
aI:ag=int32(*_u8(a,uint32(w)))
if ag==0{goto j
}
if ag==34{goto aJ
}
bW=Fn18775(m,base.I32_extend8_s(ag),8)
a=m.M
if bW!=0{goto aK
}
bX=int32(*_u8(a,uint32(w)))
if bX==0{goto j
}
q=w
aL:ah=Fn37997(m,q)
a=m.M
if ah<=0{O=aW
goto k
}
aY=q+ah
aZ=aY-1
a0=int32(*_u8(a,uint32(aZ)))
if a0!=34{goto aM
}
a4=aY
a5=aZ
aN:if a4-2==q{O=0
goto k
}
bZ=0
*_u8(a,uint32(a5))=uint8(bZ)
aO:O=q
k:a6=O
aP:P=Fn17473(m,e,a6)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if P==0{goto i
}
b1=Fn19448(m,b,P)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
if b1==0{E=P
goto w
}
bj=P
bk=h+1
goto x
j:a6=0
goto aP
aJ:aX=w+1
bV=int32(*_u8(a,uint32(aX)))
if bV!=0{q=aX
goto aL
}
goto j
aK:w=w+1
goto aI
aM:B=q+ah-2
a1=a0
aQ:bY=Fn18775(m,base.I32_extend8_s(a1),8)
a=m.M
if bY==0{goto aO
}
a2=0
*_u8(a,uint32(B+1))=uint8(a2)
if uint32(B)<uint32(q){O=a2
goto k
}
a3=int32(*_u8(a,uint32(B)))
ai=B-1
if a3!=34{B=ai
a1=a3
goto aQ
}
a4=ai+2
a5=ai+1
goto aN
aE:a7=6
goto aF
aD:a8=0
*_u8(a,uint32(h))=uint8(a8)
x=d
aR:aj=int32(*_u8(a,uint32(x)))
if aj==0{goto l
}
if aj==34{goto aS
}
b4=Fn18775(m,base.I32_extend8_s(aj),8)
a=m.M
if b4!=0{goto aT
}
b5=int32(*_u8(a,uint32(x)))
if b5==0{goto l
}
r=x
aU:ak=Fn37997(m,r)
a=m.M
if ak<=0{Q=a8
goto m
}
ba=r+ak
bb=ba-1
bc=int32(*_u8(a,uint32(bb)))
if bc!=34{goto aV
}
bg=ba
bh=bb
aW:if bg-2==r{Q=0
goto m
}
b7=0
*_u8(a,uint32(bh))=uint8(b7)
aX:Q=r
m:bi=Q
aY:Fn17474(m,c,e,bi)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
bj=c
bk=af+2
goto x
l:bi=0
goto aY
aS:a9=x+1
b3=int32(*_u8(a,uint32(a9)))
if b3!=0{r=a9
goto aU
}
goto l
aT:x=x+1
goto aR
aV:C=r+ak-2
bd=bc
aZ:b6=Fn18775(m,base.I32_extend8_s(bd),8)
a=m.M
if b6==0{goto aX
}
be=0
*_u8(a,uint32(C+1))=uint8(be)
if uint32(C)<uint32(r){Q=be
goto m
}
bf=int32(*_u8(a,uint32(C)))
al=C-1
if bf!=34{C=al
bd=bf
goto aZ
}
bg=al+2
bh=al+1
goto aW
aA:bl=4
goto aB
X:y=d
a0:am=int32(*_u8(a,uint32(y)))
if am==0{goto n
}
if am==34{goto a1
}
ca=Fn18775(m,base.I32_extend8_s(am),8)
a=m.M
if ca!=0{goto a2
}
cb=int32(*_u8(a,uint32(y)))
if cb==0{goto n
}
s=y
a3:an=Fn37997(m,s)
a=m.M
if an<=0{R=0
goto o
}
bn=s+an
bo=bn-1
bp=int32(*_u8(a,uint32(bo)))
if bp!=34{goto a4
}
bt=bn
bu=bo
a5:if bt-2==s{R=0
goto o
}
cd=0
*_u8(a,uint32(bu))=uint8(cd)
a6:R=s
o:bv=R
a7:S=Fn17473(m,e,bv)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if S==0{goto i
}
cf=Fn19448(m,b,S)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{as=S
goto s
}
E=S
goto w
n:bv=0
goto a7
a1:bm=y+1
b9=int32(*_u8(a,uint32(bm)))
if b9!=0{s=bm
goto a3
}
goto n
a2:y=y+1
goto a0
a4:D=s+an-2
bq=bp
a8:cc=Fn18775(m,base.I32_extend8_s(bq),8)
a=m.M
if cc==0{goto a6
}
br=0
*_u8(a,uint32(D+1))=uint8(br)
if uint32(D)<uint32(s){R=br
goto o
}
bs=int32(*_u8(a,uint32(D)))
ao=D-1
if bs!=34{D=ao
bq=bs
goto a8
}
bt=ao+2
bu=ao+1
goto a5
at:if T!=0{goto a9
}
ba:Fn19451(m,T,11077)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
goto au
a9: *_i32(a,uint32(T)+24)=11076
goto ba
ar: *_i32(a,uint32(b)+24)=11070
goto as
g:bF=0
goto aq
ak:bw=z+1
co=int32(*_u8(a,uint32(bw)))
if co!=0{t=bw
goto am
}
goto g
al:z=z+1
goto aj
an:F=t+aq-2
bA=bz
bb:cr=Fn18775(m,base.I32_extend8_s(bA),8)
a=m.M
if cr==0{goto ap
}
bB=0
*_u8(a,uint32(F+1))=uint8(bB)
if uint32(F)<uint32(t){U=bB
goto h
}
bC=int32(*_u8(a,uint32(F)))
ar=F-1
if bC!=34{F=ar
bA=bC
goto bb
}
bD=ar+2
bE=ar+1
goto ao
Z:bH= -1
goto aa
ac:bK= -1
goto ad
}
func Fn17918(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var A,b,ak,B,C,n,o,p,i,D,q,j,k,l,E,F int32
var c,G,al,H,I,am,J,an,r,K,s,L,ao,ap,N,aq int32
var ar,O,P,t,h,Q,d,R,as,S,T,at,U,au,u,V int32
var v,W,av,aw,X,ax,ay,az,aA,Y,aB,Z,aa,f,e,ab int32
var ac,ad,aC,ae,af,aD,w,ag,x,aE,ah,aF,y,ai,z,aj int32
var g int32
A=0
b=Fn17915(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if b==0{g=A
goto a
}
B= *_i32(a,uint32(b)+580)
C= *_i32(a,uint32(b)+576)
if B==C{g=A
goto a
}
n=b+512
o=b+384
p=b+448
i=b+128
D=b- -64
q=b+256
j=b+192
k=b+320
l=C
E=B
d:F=2
c=l<<(uint(F)%32)
G=b+c
al=int32(*_u8(a,uint32(G)))
if al&F!=0{goto e
}
h=base.I32_rem_s(E+1,int32(16))
Q=2
d=h<<(uint(Q)%32)
R=b+d
as=int32(*_u8(a,uint32(R)))
if as&Q!=0{goto f
}
if l0==2{goto g
}
Y=i+h<<2
aB= *_i32(a,uint32(Y))
Z=0
if l0==Z{goto h
}
aa=Z
i:f=h
e=aB
ab=aa
j:if l1!=0{goto k
}
l:if l2!=0{goto m
}
n:if l3!=0{goto o
}
p:if l5!=0{goto q
}
r:if l4==0{goto s
}
ai= *_i32(a,uint32(j+f<<2))
*_i32(a,uint32(l4))=ai
if ai!=0{g=e
goto a
}
*_i32(a,uint32(l4))=9844351
if l5==0{g=e
goto a
}
*_i32(a,uint32(l5))=0
g=e
a:return g
b:return 0
t:return 0
c:aj= *_i32(a,uint32(b)+580)
if aj!=z{l=z
E=aj
goto d
}
goto t
e:H=c+j
I=c+k
am=int32(*_u8(a,uint32(I)))
if am&1!=0{goto u
}
r=0
*_i32(a,uint32(H))=r
*_i32(a,uint32(c+q))=r
K=r
v: *_i32(a,uint32(I))=K
w:s=0
*_i32(a,uint32(G))=s
*_i32(a,uint32(c+D))=s
*_i32(a,uint32(c+i))=s
*_i32(a,uint32(c+p))= -1
L=c+o
ao= *_i32(a,uint32(L))
Fn18829(m,ao,8835466,109)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
*_i32(a,uint32(L))=0
N=c+n
aq= *_i32(a,uint32(N))
Fn18829(m,aq,8835466,111)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
O=0
*_i32(a,uint32(N))=O
P= *_i32(a,uint32(b)+576)
if P<=O{goto x
}
t=P-1
y: *_i32(a,uint32(b)+576)=t
z=t
goto c
u:J= *_i32(a,uint32(H))
if J==0{goto w
}
an=0
*_u8(a,uint32(J))=uint8(an)
K=1
goto v
x:t=15
goto y
f: *_i32(a,uint32(b)+580)=h
S=d+j
T=d+k
at=int32(*_u8(a,uint32(T)))
if at&1!=0{goto z
}
u=0
*_i32(a,uint32(S))=u
*_i32(a,uint32(d+q))=u
V=u
A: *_i32(a,uint32(T))=V
B:v=0
*_i32(a,uint32(R))=v
*_i32(a,uint32(d+D))=v
*_i32(a,uint32(d+i))=v
*_i32(a,uint32(d+p))= -1
W=d+o
av= *_i32(a,uint32(W))
Fn18829(m,av,8835466,109)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
*_i32(a,uint32(W))=0
X=d+n
ax= *_i32(a,uint32(X))
Fn18829(m,ax,8835466,111)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
*_i32(a,uint32(X))=0
az= *_i32(a,uint32(b)+576)
z=az
goto c
z:U= *_i32(a,uint32(S))
if U==0{goto B
}
au=0
*_u8(a,uint32(U))=uint8(au)
V=1
goto A
g:aA= *_i32(a,uint32(i+l<<2))
f=l
e=aA
ab=0
goto j
h: *_i32(a,uint32(Y))=0
*_i32(a,uint32(b)+580)=h
aa=1
goto i
k:ac= *_i32(a,uint32(o+f<<2))
if ac!=0{goto C
}
ad=9844351
D: *_i32(a,uint32(l1))=ad
goto l
C:ad=ac
goto D
m:aC= *_i32(a,uint32(p+f<<2))
*_i32(a,uint32(l2))=aC
goto n
o:ae= *_i32(a,uint32(n+f<<2))
if ae!=0{goto E
}
af=9844351
F: *_i32(a,uint32(l3))=af
goto p
E:af=ae
goto F
q:aD= *_i32(a,uint32(k+f<<2))
*_i32(a,uint32(l5))=aD
goto r
s:if ab==0{g=e
goto a
}
w=f<<2
ag=j+w
x=w+k
aE=int32(*_u8(a,uint32(x)))
if aE&1==0{y=0
*_i32(a,uint32(ag))=y
*_i32(a,uint32(w+q))=y
*_i32(a,uint32(x))=y
return e
}
ah= *_i32(a,uint32(ag))
if ah==0{g=e
goto a
}
aF=0
*_u8(a,uint32(ah))=uint8(aF)
*_i32(a,uint32(x))=1
return e
}
func Fn18807(m*base.Module){a:=m.M
var c,h,b,i,j,k,l,n,o,p,d,q,r,s,t,u int32
var v,w,x,y,z,A,B,C,D,E,F,G,H,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,bf,bg,e,f,bh,bi,g int32
_=bh
c=0
h=m.G0
b=h-16
m.G0=b
i= *(*int32)(unsafe.Add(a,_consts[15]))
j=Fn18804(m,262144)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
if j==0{d=c
goto b
}
l=Fn19019(m,3,1)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(b+12))=l
o=Fn19022(m,3,1,-1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if o==0{d=c
goto b
}
*(*int32)(unsafe.Add(a,_consts[15]))=i
d=1
b:if d!=0{goto d
}
g=c
e: *(*int32)(unsafe.Add(a,_consts[73]))=g
m.G0=b+16
return
a:return
d:q=Fn17910(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q!=0{goto f
}
e=0
g:f= *_i32(a,uint32(b)+12)
if f!= -1{goto h
}
c:g=e
goto e
f:s=Fn17923(m,25165924)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto i
}
j:v=Fn17923(m,33554532)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto k
}
l:y=Fn17923(m,41943167)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto m
}
n:B=Fn17923(m,50331791)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto o
}
p:E=Fn17923(m,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto q
}
r:H=Fn17923(m,67108966)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto s
}
t:K=Fn17923(m,75497572)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto u
}
v:O=Fn17923(m,83886194)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto w
}
x:R=Fn17923(m,92274798)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto y
}
z:U=Fn17923(m,109052075)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto A
}
B:X=Fn17923(m,117440622)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto C
}
D:aa=Fn17923(m,125829237)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto E
}
F:ad=Fn17923(m,343933030)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{goto G
}
H:ag=Fn17923(m,134217843)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{goto I
}
J:aj=Fn17923(m,268435556)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto K
}
L:am=Fn17923(m,276824181)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto M
}
N:ap=Fn17923(m,285212790)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap==0{goto O
}
P:as=Fn17923(m,293601395)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto Q
}
R:av=Fn17923(m,301989990)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{goto S
}
T:ay=Fn17923(m,310378596)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto U
}
V:aB=Fn17923(m,394264708)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto W
}
X:aE=Fn17923(m,511705196)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE==0{goto Y
}
Z:aH=Fn17923(m,327155813)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto aa
}
ab:aK=Fn17923(m,335544424)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{goto ac
}
ad:aN=Fn17923(m,385876067)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto ae
}
af:aQ=Fn17923(m,469762148)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ==0{goto ag
}
ah:aT=Fn17923(m,486539403)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{goto ai
}
aj:aW=Fn17923(m,419430508)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto ak
}
al:aZ=Fn17923(m,452984939)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{goto am
}
an:a2=Fn17923(m,427819109)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{goto ao
}
ap:a5=Fn17923(m,444596324)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5==0{goto aq
}
ar:a8=Fn17923(m,369098859)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto as
}
at:bb=Fn17923(m,461373540)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb==0{goto au
}
av:be=Fn17923(m,478150840)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be==0{goto aw
}
ax:e=1
goto g
i:Fn17913(m,24245344)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto j
k:Fn17913(m,24342880)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto l
m:Fn17913(m,24245536)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto n
o:Fn17913(m,24245792)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto p
q:Fn17913(m,24246800)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto r
s:Fn17913(m,24335328)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto t
u:Fn17913(m,24337840)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto v
w:Fn17913(m,24246816)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto x
y:Fn17913(m,24360784)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto z
A:Fn17913(m,24246960)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto B
C:Fn17913(m,24247904)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto D
E:Fn17913(m,24248128)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto F
G:Fn17913(m,24248384)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto H
I:Fn17913(m,24248480)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto J
K:Fn17913(m,24249104)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto L
M:Fn17913(m,24340864)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto N
O:Fn17913(m,24360016)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto P
Q:Fn17913(m,24339120)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto R
S:Fn17913(m,24341280)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto T
U:Fn17913(m,24249488)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto V
W:Fn17913(m,24347888)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto X
Y:Fn17913(m,24249632)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto Z
aa:Fn17913(m,24337632)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto ab
ac:Fn17913(m,24348208)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto ad
ae:Fn17913(m,24249904)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto af
ag:Fn17913(m,24250736)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto ah
ai:Fn17913(m,24250992)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto aj
ak:Fn17913(m,24251856)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto al
am:Fn17913(m,24252000)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto an
ao:Fn17913(m,24252080)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto ap
aq:Fn17913(m,24343808)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto ar
as:Fn17913(m,24347600)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto at
au:Fn17913(m,24341184)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto av
aw:Fn17913(m,24558704)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto ax
h:bh=Fn19022(m,3,1,f)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto c
goto c
}
func Fn19396(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var as,e,j,b,at,au,av,I,aw,J,v,K,L,ax,ay,w int32
var az,aA,aB,x,aC,i,y,k,aD,aE,N,O,P,Q,aF,aG int32
var c,d,aH,z,aI,aJ,R,S,T,l,n,U,V,aK,o,aL int32
var aM,W,X,aN,aO,aP,Y,Z,aQ,aR,aS,aa,ab,aT,aU,aV int32
var A,B,ac,p,C,aW,aX,aY,D,ad,aZ,a0,ae,af,q,r int32
var ag,ah,a1,s,a2,a3,ai,aj,a4,a5,a6,ak,al,a7,a8,a9 int32
var am,an,ba,bb,bc,E,F,ao,ap,t,G,bd,be,bf,H,aq int32
var ar,f,g,h,bg,bh,u int32
as=m.G0
e=as+ -64
m.G0=e
if l7!=0{goto g
}
j=24236220
h:b=Fn18082(m,j)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if b<=0{goto i
}
J=1
v=l2-J
K=b<<(uint(J)%32)
L=K^ -1
if v+L<l4{goto j
}
if l2<=K|1{goto k
}
i=0
*_u8(a,uint32(l1))=uint8(i)
y=l1+b
k=y+1
aD=Fn18001(m,l5,l6,k,i,j)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto d
}
N=v-l4
O=N+L
if O!=0{goto l
}
m:P=1
Q=l1+P
*_u8(a,uint32(N+k+(b^-1)))=uint8(P)
if l4!=0{goto n
}
o:aF=Fn19282(m,l0,Q,b,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF<=0{goto d
}
c=v-b
d=Fn18826(m,c,9124975,126)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if d==0{goto p
}
if l8!=0{goto q
}
z=j
r:aI=Fn19397(m,d,c,Q,b,z)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI<0{f=c
g=d
h=i
goto b
}
if c<=0{goto e
}
R=3
S=c&R
T=0
if uint32(R)<=uint32(l2-b-2){goto s
}
B=T
t:ac=S
p=B+b+l1+1
C=d+B
u:aW=int32(*_u8(a,uint32(p)))
aX=int32(*_u8(a,uint32(C)))
aY=aW^aX
*_u8(a,uint32(p))=uint8(aY)
D=1
ad=ac-D
if ad!=0{ac=ad
p=p+D
C=C+D
goto u
}
e:aZ=Fn19397(m,e,b,k,c,z)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ<0{f=c
g=d
h=0
goto b
}
ae=b&3
af=0
if uint32(b)<4{F=af
goto f
}
q=af
v:r=l1+q
ag=1
ah=r+ag
a1=int32(*_u8(a,uint32(ah)))
s=q+e
a2=int32(*_u8(a,uint32(s)))
a3=a1^a2
*_u8(a,uint32(ah))=uint8(a3)
ai=2
aj=r+ai
a4=int32(*_u8(a,uint32(aj)))
a5=int32(*_u8(a,uint32(s+ag)))
a6=a4^a5
*_u8(a,uint32(aj))=uint8(a6)
ak=3
al=r+ak
a7=int32(*_u8(a,uint32(al)))
a8=int32(*_u8(a,uint32(s+ai)))
a9=a7^a8
*_u8(a,uint32(al))=uint8(a9)
am=4
an=r+am
ba=int32(*_u8(a,uint32(an)))
bb=int32(*_u8(a,uint32(s+ak)))
bc=ba^bb
*_u8(a,uint32(an))=uint8(bc)
E=q+am
if b&2147483644!=E{q=E
goto v
}
if ae!=0{F=E
goto f
}
f=c
g=d
h=1
b:Fn18832(m,e,64)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn18831(m,g,f,9124975,147)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
u=h
c:m.G0=e- -64
return u
g:j=l7
goto h
a:return 0
i:Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn17929(m,9124975,93,8430727)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
I=0
Fn17930(m,4,181,I,I)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
u=0
goto c
j:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9124975,99,8430727)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
w=0
Fn17930(m,4,110,w,w)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
u=w
goto c
k:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9124975,104,8430727)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
x=0
Fn17930(m,4,120,x,x)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
u=x
goto c
d:ar=0
f=ar
g=ar
h=i
goto b
l:base.MemoryFill(m,b+k,int32(0),O)
goto m
n:base.MemoryCopy(m,l2+y-l4-b,l3,l4)
goto o
p:f=c
g=0
h=i
goto b
q:z=l8
goto r
s:l=T
w:n=l+y
U=1
V=n+U
aK=int32(*_u8(a,uint32(V)))
o=d+l
aL=int32(*_u8(a,uint32(o)))
aM=aK^aL
*_u8(a,uint32(V))=uint8(aM)
W=2
X=n+W
aN=int32(*_u8(a,uint32(X)))
aO=int32(*_u8(a,uint32(o+U)))
aP=aN^aO
*_u8(a,uint32(X))=uint8(aP)
Y=3
Z=n+Y
aQ=int32(*_u8(a,uint32(Z)))
aR=int32(*_u8(a,uint32(o+W)))
aS=aQ^aR
*_u8(a,uint32(Z))=uint8(aS)
aa=4
ab=n+aa
aT=int32(*_u8(a,uint32(ab)))
aU=int32(*_u8(a,uint32(o+Y)))
aV=aT^aU
*_u8(a,uint32(ab))=uint8(aV)
A=l+aa
if c&2147483644!=A{l=A
goto w
}
if S==0{goto e
}
B=A
goto t
f:ao=1
ap=ae
t=l1+F+ao
G=F+e
x:bd=int32(*_u8(a,uint32(t)))
be=int32(*_u8(a,uint32(G)))
bf=bd^be
*_u8(a,uint32(t))=uint8(bf)
H=1
aq=ap-H
if aq!=0{ap=aq
t=t+H
G=G+H
goto x
}
f=c
g=d
h=ao
goto b
}
func Fn19926(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,V,W,b,x,y,X,z,A,e,j,k,Y,Z,aa,d int32
var ab,ac,ad,B,ae,af,ag,C,s,l,ah,ai,aj,g,f,ak int32
var al,am,D,an,ao,ap,E,F,aq,ar,as,at,G,au,av,aw int32
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,H,h,i int32
var aK,I,t,n,aL,aM,aN,o,aO,J,u,p,aP,aQ,aR,q int32
var aS,aT,K,L,aU,aV,N,aW,aX,aY,aZ,a0,a1,a2,O,a3 int32
var a4,a5,a6,P,a7,a8,a9,ba,bb,bc,v,bd,be,bf,bg,bh int32
var Q,bi,r,bj,bk,bl,bm,bn,w,R,bo,bp,bq,br,S,bs int32
var bt,T,bu,bv,bw,c int32
_=aU
U=m.G0
V=m.G4
if U-V<65536{goto n
}
W=m.G0
b=W-160
m.G0=b
x= *_i32(a,uint32(l0)+96)
y= *_i32(a,uint32(l0)+84)
if y==0{goto o
}
X= *_i32(a,uint32(y))
z=X
p: *_i32(a,uint32(l0)+112)=l1
A= *_i32(a,uint32(l0)+108)
if A!=0{f=A
goto c
}
e= *_i32(a,uint32(l0)+84)
j=z-1
if j<=x{goto q
}
C=1
s=x+C
l=0
if e==l{g=l
goto d
}
if s<0{g=l
goto d
}
ah= *_i32(a,uint32(e))
if ah<=s{g=l
goto d
}
ai= *_i32(a,uint32(e)+4)
aj= *_i32(a,uint32(ai+s<<2))
g=aj
d:if g==0{c=C
goto b
}
f=g
c:ak= *_i32(a,uint32(l1)+96)
if ak!=0{goto h
}
al=int32(*_u8(a,uint32(f)+132))
if al&2==0{goto i
}
am=int32(*_u8(a,uint32(f)+136))
if am&2!=0{goto i
}
*_i32(a,uint32(l0)+100)=35
D=0
an= *_i32(a,uint32(l0)+32)
ao=m.T0[an].(func(*base.Module,int32,int32)int32)(m,D,l0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{c=D
goto b
}
i:E= *_i32(a,uint32(l0)+116)
if E&128!=0{goto r
}
*_i32(a,uint32(l0)+100)=44
F=0
aq= *_i32(a,uint32(l0)+32)
ar=m.T0[aq].(func(*base.Module,int32,int32)int32)(m,F,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{c=F
goto b
}
at= *_i32(a,uint32(l0)+116)
G=at
s:if G&8!=0{goto j
}
au= *_i32(a,uint32(l0)+108)
base.MemoryFill(m,b+4,int32(0),int32(156))
av= *_i32(a,uint32(l0)+124)
if av!=0{goto k
}
aw= *_i32(a,uint32(l0))
ax= *_i32(a,uint32(l0)+8)
ay=Fn19921(m,b+4,aw,au,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto k
}
aA= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+16)=aA
aB= *_i32(a,uint32(l0)+20)
aC= *_i32(a,uint32(b)+24)
Fn19936(m,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(b)+128)=l0
*_i32(a,uint32(b)+24)=aB
aE= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+36)=aE
aF= *_i32(a,uint32(b)+148)
if aF!=0{goto t
}
aI=Fn19901(m,b+4)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
H=aI
u:if 0<H{goto v
}
K=1
w:L= *_i32(a,uint32(b)+76)
if L!=0{goto x
}
y:N= *_i32(a,uint32(b)+24)
if N!=0{goto z
}
A:aY= *_i32(a,uint32(b)+92)
Fn19894(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(b)+92)=0
a0= *_i32(a,uint32(b)+88)
Fn19522(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(b)+88)=0
Fn18789(m,5,b+4,b+132)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if K==0{goto j
}
k: *_i32(a,uint32(l0)+100)=54
O=0
a3= *_i32(a,uint32(l0)+32)
a4=m.T0[a3].(func(*base.Module,int32,int32)int32)(m,O,l0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if a4==0{c=O
goto b
}
j:a6=int32(*_u8(a,uint32(l1)+84))
if a6&2==0{goto h
}
*_i32(a,uint32(l0)+100)=41
P=0
a7= *_i32(a,uint32(l0)+32)
a8=m.T0[a7].(func(*base.Module,int32,int32)int32)(m,P,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{c=P
goto b
}
h:ba=int32(*_u8(a,uint32(l0)+116))
if ba&64!=0{goto l
}
bb=Fn19910(m,l0,l1,1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if bb!=0{goto l
}
c=0
b:m.G0=b+160
return c
n:base.Wasm_trap_unreachable()
for{}
o:z= -1
goto p
q:k=0
if e==k{d=k
goto e
}
if j<0{d=k
goto e
}
Y= *_i32(a,uint32(e))
if Y<=j{d=k
goto e
}
Z= *_i32(a,uint32(e)+4)
aa= *_i32(a,uint32(Z+j<<2))
d=aa
e:if d==0{goto B
}
ab= *_i32(a,uint32(l0)+40)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32)int32)(m,l0,d,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{f=d
goto c
}
*_i32(a,uint32(l0)+100)=33
B=0
ae= *_i32(a,uint32(l0)+32)
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,B,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{f=d
goto c
}
c=B
goto b
B:c=0
goto b
a:return 0
r:G=E
goto s
t:aG=Fn19900(m,b+4)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
H=aG
goto u
v:h= *_i32(a,uint32(b)+88)
i= *_i32(a,uint32(l0)+84)
if i==0{goto C
}
aK= *_i32(a,uint32(i))
I=aK
D:t=I-1
n=0
if i==n{o=n
goto f
}
if t<0{o=n
goto f
}
aL= *_i32(a,uint32(i))
if aL<=t{o=n
goto f
}
aM= *_i32(a,uint32(i)+4)
aN= *_i32(a,uint32(aM+t<<2))
o=aN
f:if h==0{goto E
}
aO= *_i32(a,uint32(h))
J=aO
F:u=J-1
p=0
if h==p{q=p
goto g
}
if u<0{q=p
goto g
}
aP= *_i32(a,uint32(h))
if aP<=u{q=p
goto g
}
aQ= *_i32(a,uint32(h)+4)
aR= *_i32(a,uint32(aQ+u<<2))
q=aR
g:aS=Fn19822(m,o,q)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
K=base.B2i32(aS!=0)
goto w
C:I= -1
goto D
E:J= -1
goto F
x:aU=m.T0[L].(func(*base.Module,int32)int32)(m,b+4)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(b)+76)=0
goto y
z:aW= *_i32(a,uint32(b)+128)
if aW==0{goto G
}
H: *_i32(a,uint32(b)+24)=0
goto A
G:Fn19936(m,N)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto H
l:v=Fn19828(m,f)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if v==0{goto I
}
bh= *_i32(a,uint32(l0)+20)
Q= *_i32(a,uint32(bh)+20)
bi=m.G0
r=bi-16
m.G0=r
*_i32(a,uint32(r)+12)=Q
if Q&196608!=0{goto J
}
w=0
K:m.G0=r+16
if w!=0{goto L
}
M:br= *_i32(a,uint32(l1)+124)
S= *_i32(a,uint32(br)+16)
if S!=0{goto N
}
T=0
O:if T<=0{goto P
}
m:c=1
goto b
I: *_i32(a,uint32(l0)+100)=6
be= *_i32(a,uint32(l0)+32)
bf=m.T0[be].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c=base.B2i32(bf!=0)
goto b
J:bj= *_i32(a,uint32(l1)+4)
bk=Fn19065(m,bj)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn19832(m,v,bk,r+12)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
w=bm
goto K
L: *_i32(a,uint32(l0)+100)=w
R=0
bo= *_i32(a,uint32(l0)+32)
bp=m.T0[bo].(func(*base.Module,int32,int32)int32)(m,R,l0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if bp==0{c=R
goto b
}
goto M
N:bs=m.T0[S].(func(*base.Module,int32,int32)int32)(m,l1,v)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
T=bs
goto O
P: *_i32(a,uint32(l0)+100)=8
bu= *_i32(a,uint32(l0)+32)
bv=m.T0[bu].(func(*base.Module,int32,int32)int32)(m,0,l0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if bv==0{c=0
goto b
}
goto m
goto m
}
func Fn20084(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,X,J,L,c,d,u,l,n,o,p,q,r,s,v,w int32
var x,y,z,A,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var I,ak,al,am,e,B,C,D,E,F,G,H,f,g,h,i int32
var j,k,N,O,P,an,ao,ap,K,aq,ar,as,at,au,Q,av int32
var R,aw,ax,S,ay,az,T,U,V,aA,aB,W,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,t int32
b=0
X=m.G0
J=X-16
m.G0=J
if l0==b{t=b
goto b
}
if l1==0{goto f
}
L= *_i32(a,uint32(l1))
if L==0{goto f
}
c=l1
d=L
u=b
l=b
n=b
o=b
p=b
q=b
r=b
s=b
v=b
w=b
x=b
y=b
z=b
A=b
m:Y=int32(*_u8(a,uint32(d)))
switch Y-100{case 0:goto n
default:e=u
B=l
C=n
D=o
E=p
F=q
G=r
H=s
f=v
g=w
h=x
i=y
j=z
k=A
case 5:goto o
case 9:goto p
case 11:goto q
case 12:goto r
case 16:goto s
}
d:N=c+20
O= *_i32(a,uint32(N))
if O!=0{c=N
d=O
u=e
l=B
n=C
o=D
p=E
q=F
r=G
s=H
v=f
w=g
x=h
y=i
z=j
A=k
goto m
}
if e==0{goto g
}
P= *_i32(a,uint32(l0)+8)
an= *_i32(a,uint32(e)+4)
if an==4{goto t
}
ao=Fn18897(m,e,P)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto g
}
t=0
b:m.G0=J+16
return t
f:t=1
goto b
c:e=u
B=l
C=n
D=o
E=p
F=q
G=r
H=s
f=v
g=w
h=x
i=y
j=z
k=A
goto d
e:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9112321,I,8675265)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(J))=d
Fn17930(m,57,252,9040380,J)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
t=0
goto b
s:ae=int32(*_u8(a,uint32(d)+1))
if ae!=108{goto c
}
af=int32(*_u8(a,uint32(d)+2))
if af!=115{goto c
}
ag=int32(*_u8(a,uint32(d)+3))
if ag!=45{goto c
}
ah=int32(*_u8(a,uint32(d)+4))
switch ah-99{case 0:goto u
default:e=u
B=l
C=n
D=o
E=p
F=q
G=r
H=s
f=v
g=w
h=x
i=y
j=z
k=A
goto d
case 11:goto v
}
r:ad=Fn37990(m,8970432,d+1)
a=m.M
if ad!=0{goto c
}
if l==0{e=c
B=c
C=n
D=o
E=p
F=q
G=r
H=s
f=v
g=w
h=x
i=y
j=z
k=A
goto d
}
I=118
goto e
q:ac=Fn37990(m,8799926,d+1)
a=m.M
if ac!=0{goto c
}
if n==0{e=u
B=l
C=c
D=o
E=p
F=q
G=r
H=s
f=v
g=w
h=x
i=c
j=z
k=A
goto d
}
I=107
goto e
p:ab=Fn37990(m,8464514,d+1)
a=m.M
if ab!=0{goto c
}
if o==0{e=u
B=l
C=n
D=c
E=p
F=q
G=r
H=s
f=v
g=w
h=c
i=y
j=z
k=A
goto d
}
I=96
goto e
o:aa=Fn37990(m,8724734,d+1)
a=m.M
if aa!=0{goto c
}
if p==0{e=u
B=l
C=n
D=o
E=c
F=q
G=r
H=s
f=v
g=c
h=x
i=y
j=z
k=A
goto d
}
I=85
goto e
n:Z=Fn37990(m,8464904,d+1)
a=m.M
if Z!=0{goto c
}
if s==0{e=u
B=l
C=n
D=o
E=p
F=q
G=r
H=c
f=c
g=w
h=x
i=y
j=z
k=A
goto d
}
I=61
goto e
v:aj=Fn37990(m,8740872,d+5)
a=m.M
if aj!=0{goto c
}
if q==0{e=u
B=l
C=n
D=o
E=p
F=c
G=r
H=s
f=v
g=w
h=x
i=y
j=z
k=c
goto d
}
I=156
goto e
u:ai=Fn37990(m,8740792,d+5)
a=m.M
if ai!=0{goto c
}
if r==0{e=u
B=l
C=n
D=o
E=p
F=q
G=c
H=s
f=v
g=w
h=x
i=y
j=c
k=A
goto d
}
I=145
goto e
a:return 0
g:if f==0{goto i
}
R= *_i32(a,uint32(l0)+16)
if R!=0{goto w
}
S=9844351
x:ay=Fn18915(m,f,S)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto i
}
t=0
goto b
y:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9133150,409,8568968)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Q=0
Fn17930(m,57,786691,Q,Q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto g
h:aq= *_i32(a,uint32(K)+4)
ar=Fn18915(m,e,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto g
}
t=0
goto b
z:K=24390112
goto h
A:K=24390104
goto h
t:switch P-1{case 0:K=24390096
goto h
default:goto y
case 2:goto A
case 3:goto z
}
i:if h==0{goto j
}
T= *_i32(a,uint32(l0)+20)
if T!=0{V=T
goto k
}
U= *_i32(a,uint32(l0)+16)
if U!=0{V=U
goto k
}
W=9844351
B:aC=Fn18915(m,h,W)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC!=0{goto j
}
t=0
goto b
w:aw=Fn18080(m,R)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
S=aw
goto x
j:if i==0{goto l
}
aE= *_i32(a,uint32(l0)+24)
aF= *_i32(a,uint32(l0)+28)
aG=Fn18924(m,i,aE,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto l
}
t=0
goto b
k:aA=Fn18080(m,V)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
W=aA
goto B
l:if j==0{goto C
}
aI= *_i32(a,uint32(l0)+32)
aJ=Fn18902(m,j,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ==0{t=0
goto b
}
C:if k==0{goto D
}
aL= *_i32(a,uint32(l0)+36)
aM=Fn18902(m,k,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{t=0
goto b
}
D:if g==0{goto f
}
aO= *_i32(a,uint32(l0)+40)
aP=Fn18902(m,g,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto f
}
t=0
goto b
}
func Fn21782(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,dC,b,L,bv,x,dD,dE,c,l,dF,dG,dH,y,bw,n int32
var dI,d,dJ,dK,z,N,O,dL,bx,dM,P,A,by,bz,bA,Q int32
var bB,bC,R,S,bD,bE,T,U,bF,V,W,bG,X,Y,bH,bI int32
var bJ,bK,bL,bM,bN,bO,dN,Z,bP,bQ,aa,bR,ab,ac,bS,ad int32
var ae,bT,af,ag,bU,bV,ah,o,ai,aj,ak,dO,bW,dP,al,B int32
var bX,bY,bZ,am,b0,b1,an,ao,b2,b3,ap,aq,b4,ar,as,b5 int32
var at,au,b6,b7,b8,b9,ca,cb,cc,cd,dQ,av,ce,cf,aw,cg int32
var ax,ay,ch,az,aA,ci,aB,aC,cj,ck,aD,dR,dS,dT,p,aE int32
var aF,dU,cl,dV,aG,C,cm,cn,co,aH,cp,cq,aI,aJ,cr,cs int32
var aK,aL,ct,aM,aN,cu,aO,aP,cv,cw,cx,cy,cz,cA,cB,cC int32
var dW,aQ,cD,cE,aR,cF,aS,aT,cG,aU,aV,cH,aW,aX,cI,cJ int32
var aY,q,aZ,a0,a1,dX,cK,dY,a2,D,cL,cM,cN,a3,cO,cP int32
var a4,a5,cQ,cR,a6,a7,cS,a8,a9,cT,ba,bb,cU,cV,cW,cX int32
var cY,cZ,c0,c1,dZ,bc,c2,c3,bd,c4,be,bf,c5,bg,bh,c6 int32
var bi,bj,c7,c8,bk,d0,d1,d2,d3,E,d4,d5,d6,d7,d8,d9 int32
var ea,c9,da,eb,ec,db,ed,dc,ee,e,F,dd,de,r,df,ef int32
var dg,bl,eg,eh,ei,ej,ek,bm,s,dh,bn,di,el,G,t,em int32
var en,dj,dk,dl,eo,ep,dm,eq,bo,dn,do,H,dp,dq,h,er int32
var j,es,et,eu,ev,ew,ex,bp,ey,g,ez,bq,i,eA,eB,eC int32
var eD,eE,eF,eG,eH,dr,u,ds,dt,br,I,eI,v,du,dv,dw int32
var eJ,eK,bs,bt,dx,dy,dz,dA,dB,J,K,bu,eL,eM,eN,w int32
var k int32
var eO,eP int64
f=0
dC=m.G0
b=dC-16
m.G0=b
if l1&7==f{goto s
}
if l1&4!=0{goto t
}
if l1&2==0{goto u
}
v:r=0
*_i32(a,uint32(b)+12)=r
*_i32(a,uint32(b)+8)=r
df=b+8
if df!=0{goto w
}
x:dg= *_i32(a,uint32(b)+8)
if dg==0{s=r
goto f
}
bl=b+12
eg=Fn21767(m,l0,bl)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
if eg==0{bm=r
goto i
}
ei=Fn18665(m,l0+8,dg,bl)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
if ei==0{bm=r
goto i
}
ek= *_i32(a,uint32(bl))
bm=base.B2i32(ek==0)
i:s=bm
f:if l1&1==0{H=s
goto g
}
if s!=0{goto j
}
k=f
c:m.G0=b+16
return k
s:k=1
goto c
g:dp=3
if l1&dp!=dp{goto y
}
dq=0
if H==dq{k=dq
goto c
}
h=0
er=m.G0
j=er-16
m.G0=j
*_i32(a,uint32(j)+12)=h
es=Fn21767(m,l0,j+12)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
if es==0{w=h
goto d
}
eu= *_i32(a,uint32(l0)+16)
if eu==0{w=h
goto d
}
ev= *_i32(a,uint32(l0)+68)
if ev==0{w=h
goto d
}
ew= *_i32(a,uint32(l0)+64)
if ew==0{w=h
goto d
}
ex= *_i32(a,uint32(l0)+100)
bp=Fn17281(m,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
if bp==0{bu=h
goto k
}
g=Fn17308(m)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
if g==0{bu=h
goto k
}
bq= *_i32(a,uint32(l0)+68)
i=Fn17308(m)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if i==0{dr=0
goto z
}
eO= *_i64(a,uint32(bq))
*_i64(a,uint32(i))=eO
eP= *_i64(a,uint32(bq)+8)
*_i64(a,uint32(i)+8)=eP
eB= *_i32(a,uint32(bq)+16)
eC= *_i32(a,uint32(i)+16)
*_i32(a,uint32(i)+16)=eB&-4|(eC&1|4)|2
eD= *_i32(a,uint32(l0)+16)
eE= *_i32(a,uint32(l0)+8)
eF=Fn17298(m,g,eD,i,eE,bp)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
Fn17305(m,i)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
dr=eF
z:if dr!=0{goto A
}
B:bu=g
k:Fn17307(m,bu)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
Fn17285(m,bp)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
eN= *_i32(a,uint32(j)+12)
w=eN
d:m.G0=j+16
k=base.B2i32(w!=0)
goto c
j:bn=0
*_i32(a,uint32(b)+12)=bn
*_i32(a,uint32(b)+8)=bn
di=b+8
if di!=0{goto C
}
D:G= *_i32(a,uint32(b)+8)
if G==0{H=bn
goto g
}
t=b+12
*_i32(a,uint32(t))=0
em=Fn21767(m,l0,t)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
if em!=0{goto E
}
do=0
F:H=base.B2i32(do!=0)
goto g
u:dh=1
if l1&dh==0{k=dh
goto c
}
goto j
t:L=0
*_i32(a,uint32(b)+12)=L
bv=l1&2
x=b+12
dD=Fn21767(m,l0,x)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
if dD==0{F=L
goto l
}
c=l0+8
l= *_i32(a,uint32(l0)+100)
if l2==1{goto G
}
dH=m.G0
y=dH-16
m.G0=y
bw=0
*_i32(a,uint32(y)+12)=bw
if c==bw{e=f
goto b
}
if x!=0{goto H
}
n=y+12
I:dI= *_i32(a,uint32(c)+16)
if dI!=0{goto J
}
d2=Fn18688(m,l,c,0,n)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
if d2==0{e=f
goto b
}
E=Fn17281(m,l)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if E==0{e=f
goto b
}
d5= *_i32(a,uint32(c)+4)
d6=Fn18132(m,d5,E,0)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
if d6!=1{goto K
}
d8= *_i32(a,uint32(c))
d9=Fn18132(m,d8,E,0)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
if d9==1{dc=1
goto L
}
c9=178
da=115
M:Fn17928(m)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
Fn17929(m,9131210,c9,8896692)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
db=0
Fn17930(m,10,da,db,db)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
dc=0
L:Fn17285(m,E)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
e=dc
b:m.G0=y+16
F=e
l:dd=0
de=base.B2i32(bv==L)&base.B2i32(F!=dd)
if bv==dd{s=de
goto f
}
if F!=0{goto v
}
s=de
goto f
a:return 0
G:dF=Fn18688(m,l,c,0,x)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
F=dF
goto l
H:n=x
goto I
J:d= *_i32(a,uint32(c))
dJ=int32(*_u8(a,uint32(c)+40))
if dJ&4!=0{goto N
}
if d==0{e=f
goto b
}
dT= *_i32(a,uint32(c)+4)
if dT==0{e=f
goto b
}
p=0
aE= *_i32(a,uint32(d)+4)
aF=aE-1
dU=int32(*_u8(a,uint32(d)+16))
if dU&4!=0{goto O
}
if aE==0{goto P
}
dW= *_i32(a,uint32(d))
aQ= *_i32(a,uint32(dW+aF<<2))
cD=0
cE=16
aR=int32(uint32(aQ)>>(uint(cE)%32))
if aR!=0{goto Q
}
cF=cD
R:if aR!=0{goto S
}
aS=aQ
T:aT=int32(uint32(aS)>>8)
if aT!=0{goto U
}
cG=0
V:if aT!=0{goto W
}
aU=aS
X:aV=int32(uint32(aU)>>4)
if aV!=0{goto Y
}
cH=0
Z:if aV!=0{goto aa
}
aW=aU
ab:aX=int32(uint32(aW)>>2)
if aX!=0{goto ac
}
cI=0
ad:if aX!=0{goto ae
}
cJ=aW
af:aY=aF<<5|base.B2i32(aQ!=cD)|cF|cG|cH|cI+base.B2i32(1<uint32(cJ))
m:q= *_i32(a,uint32(c)+4)
aZ=0
a0= *_i32(a,uint32(q)+4)
a1=a0-1
dX=int32(*_u8(a,uint32(q)+16))
if dX&4!=0{goto ag
}
if a0==0{goto ah
}
dZ= *_i32(a,uint32(q))
bc= *_i32(a,uint32(dZ+a1<<2))
c2=0
c3=16
bd=int32(uint32(bc)>>(uint(c3)%32))
if bd!=0{goto ai
}
c4=c2
aj:if bd!=0{goto ak
}
be=bc
al:bf=int32(uint32(be)>>8)
if bf!=0{goto am
}
c5=0
an:if bf!=0{goto ao
}
bg=be
ap:bh=int32(uint32(bg)>>4)
if bh!=0{goto aq
}
c6=0
ar:if bh!=0{goto as
}
bi=bg
at:bj=int32(uint32(bi)>>2)
if bj!=0{goto au
}
c7=0
av:if bj!=0{goto aw
}
c8=bi
ax:bk=a1<<5|base.B2i32(bc!=c2)|c4|c5|c6|c7+base.B2i32(1<uint32(c8))
n:d0=Fn18681(m,l,c,p,p,aY,bk,n,0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
e=d0
goto b
N:if d!=0{goto ay
}
az: *_i32(a,uint32(n))=2048
e=f
goto b
aA:z=0
N= *_i32(a,uint32(d)+4)
O=N-1
dL=int32(*_u8(a,uint32(d)+16))
if dL&4!=0{goto aB
}
if N==0{goto aC
}
dN= *_i32(a,uint32(d))
Z= *_i32(a,uint32(dN+O<<2))
bP=0
bQ=16
aa=int32(uint32(Z)>>(uint(bQ)%32))
if aa!=0{goto aD
}
bR=bP
aE:if aa!=0{goto aF
}
ab=Z
aG:ac=int32(uint32(ab)>>8)
if ac!=0{goto aH
}
bS=0
aI:if ac!=0{goto aJ
}
ad=ab
aK:ae=int32(uint32(ad)>>4)
if ae!=0{goto aL
}
bT=0
aM:if ae!=0{goto aN
}
af=ad
aO:ag=int32(uint32(af)>>2)
if ag!=0{goto aP
}
bU=0
aQ:if ag!=0{goto aR
}
bV=af
aS:ah=O<<5|base.B2i32(Z!=bP)|bR|bS|bT|bU+base.B2i32(1<uint32(bV))
o:o= *_i32(a,uint32(c)+4)
ai=0
aj= *_i32(a,uint32(o)+4)
ak=aj-1
dO=int32(*_u8(a,uint32(o)+16))
if dO&4!=0{goto aT
}
if aj==0{goto aU
}
dQ= *_i32(a,uint32(o))
av= *_i32(a,uint32(dQ+ak<<2))
ce=0
cf=16
aw=int32(uint32(av)>>(uint(cf)%32))
if aw!=0{goto aV
}
cg=ce
aW:if aw!=0{goto aX
}
ax=av
aY:ay=int32(uint32(ax)>>8)
if ay!=0{goto aZ
}
ch=0
a0:if ay!=0{goto a1
}
az=ax
a2:aA=int32(uint32(az)>>4)
if aA!=0{goto a3
}
ci=0
a4:if aA!=0{goto a5
}
aB=az
a6:aC=int32(uint32(aB)>>2)
if aC!=0{goto a7
}
cj=0
a8:if aC!=0{goto a9
}
ck=aB
ba:aD=ak<<5|base.B2i32(av!=ce)|cg|ch|ci|cj+base.B2i32(1<uint32(ck))
p:dR=Fn18684(m,l,c,z,ah,aD,n,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
e=dR
goto b
ay:dK= *_i32(a,uint32(c)+4)
if dK!=0{goto aA
}
goto az
aB:bx= *_i32(a,uint32(d)+8)
if 0<bx{goto bb
}
bN=z
bc:if N!=0{goto bd
}
bO=0
be:ah=bO
goto o
bb:dM= *_i32(a,uint32(d))
P=dM
A=O
by=z
bz=bx
bA=z
bf:if A!=0{goto bg
}
Q= -1
bh:bB=0
bC=16
R= *_i32(a,uint32(P))
S=int32(uint32(R)>>(uint(bC)%32))
if S!=0{goto bi
}
bD=bB
bj:bE=0
if S!=0{goto bk
}
T=R
bl:U=int32(uint32(T)>>8)
if U!=0{goto bm
}
bF=bE
bn:if U!=0{goto bo
}
V=T
bp:W=int32(uint32(V)>>4)
if W!=0{goto bq
}
bG=0
br:if W!=0{goto bs
}
X=V
bt:Y=int32(uint32(X)>>2)
if Y!=0{goto bu
}
bH=0
bv:if Y!=0{goto bw
}
bI=X
bx:if A!=0{goto by
}
bJ=bD|base.B2i32(R!=bE)|bF|bG|bH+base.B2i32(1<uint32(bI))
bz:bK=(Q^-1)&32+by+bJ
bL=1
bM=bz-bL
if bM!=0{P=P+4
A=A-bL
by=bK
bz=bM
bA=Q
goto bf
}
bN=bK
goto bc
bg:Q=bA
goto bh
bi:bD=bC
goto bj
bk:T=S
goto bl
bm:bF=8
goto bn
bo:V=U
goto bp
bq:bG=4
goto br
bs:X=W
goto bt
bu:bH=2
goto bv
bw:bI=Y
goto bx
by:bJ=bB
goto bz
bd:bO=bN
goto be
aC:ah=0
goto o
aD:bR=bQ
goto aE
aF:ab=aa
goto aG
aH:bS=8
goto aI
aJ:ad=ac
goto aK
aL:bT=4
goto aM
aN:af=ae
goto aO
aP:bU=2
goto aQ
aR:bV=ag
goto aS
aT:bW= *_i32(a,uint32(o)+8)
if 0<bW{goto bA
}
cc=ai
bB:if aj!=0{goto bC
}
cd=0
bD:aD=cd
goto p
bA:dP= *_i32(a,uint32(o))
al=dP
B=ak
bX=ai
bY=bW
bZ=ai
bE:if B!=0{goto bF
}
am= -1
bG:b0=0
b1=16
an= *_i32(a,uint32(al))
ao=int32(uint32(an)>>(uint(b1)%32))
if ao!=0{goto bH
}
b2=b0
bI:b3=0
if ao!=0{goto bJ
}
ap=an
bK:aq=int32(uint32(ap)>>8)
if aq!=0{goto bL
}
b4=b3
bM:if aq!=0{goto bN
}
ar=ap
bO:as=int32(uint32(ar)>>4)
if as!=0{goto bP
}
b5=0
bQ:if as!=0{goto bR
}
at=ar
bS:au=int32(uint32(at)>>2)
if au!=0{goto bT
}
b6=0
bU:if au!=0{goto bV
}
b7=at
bW:if B!=0{goto bX
}
b8=b2|base.B2i32(an!=b3)|b4|b5|b6+base.B2i32(1<uint32(b7))
bY:b9=(am^-1)&32+bX+b8
ca=1
cb=bY-ca
if cb!=0{al=al+4
B=B-ca
bX=b9
bY=cb
bZ=am
goto bE
}
cc=b9
goto bB
bF:am=bZ
goto bG
bH:b2=b1
goto bI
bJ:ap=ao
goto bK
bL:b4=8
goto bM
bN:ar=aq
goto bO
bP:b5=4
goto bQ
bR:at=as
goto bS
bT:b6=2
goto bU
bV:b7=au
goto bW
bX:b8=b0
goto bY
bC:cd=cc
goto bD
aU:aD=0
goto p
aV:cg=cf
goto aW
aX:ax=aw
goto aY
aZ:ch=8
goto a0
a1:az=ay
goto a2
a3:ci=4
goto a4
a5:aB=aA
goto a6
a7:cj=2
goto a8
a9:ck=aC
goto ba
O:cl= *_i32(a,uint32(d)+8)
if 0<cl{goto bZ
}
cB=p
b0:if aE!=0{goto b1
}
cC=0
b2:aY=cC
goto m
bZ:dV= *_i32(a,uint32(d))
aG=dV
C=aF
cm=p
cn=cl
co=p
b3:if C!=0{goto b4
}
aH= -1
b5:cp=0
cq=16
aI= *_i32(a,uint32(aG))
aJ=int32(uint32(aI)>>(uint(cq)%32))
if aJ!=0{goto b6
}
cr=cp
b7:cs=0
if aJ!=0{goto b8
}
aK=aI
b9:aL=int32(uint32(aK)>>8)
if aL!=0{goto ca
}
ct=cs
cb:if aL!=0{goto cc
}
aM=aK
cd:aN=int32(uint32(aM)>>4)
if aN!=0{goto ce
}
cu=0
cf:if aN!=0{goto cg
}
aO=aM
ch:aP=int32(uint32(aO)>>2)
if aP!=0{goto ci
}
cv=0
cj:if aP!=0{goto ck
}
cw=aO
cl:if C!=0{goto cm
}
cx=cr|base.B2i32(aI!=cs)|ct|cu|cv+base.B2i32(1<uint32(cw))
cn:cy=(aH^-1)&32+cm+cx
cz=1
cA=cn-cz
if cA!=0{aG=aG+4
C=C-cz
cm=cy
cn=cA
co=aH
goto b3
}
cB=cy
goto b0
b4:aH=co
goto b5
b6:cr=cq
goto b7
b8:aK=aJ
goto b9
ca:ct=8
goto cb
cc:aM=aL
goto cd
ce:cu=4
goto cf
cg:aO=aN
goto ch
ci:cv=2
goto cj
ck:cw=aP
goto cl
cm:cx=cp
goto cn
b1:cC=cB
goto b2
P:aY=0
goto m
Q:cF=cE
goto R
S:aS=aR
goto T
U:cG=8
goto V
W:aU=aT
goto X
Y:cH=4
goto Z
aa:aW=aV
goto ab
ac:cI=2
goto ad
ae:cJ=aX
goto af
ag:cK= *_i32(a,uint32(q)+8)
if 0<cK{goto co
}
c0=aZ
cp:if a0!=0{goto cq
}
c1=0
cr:bk=c1
goto n
co:dY= *_i32(a,uint32(q))
a2=dY
D=a1
cL=aZ
cM=cK
cN=aZ
cs:if D!=0{goto ct
}
a3= -1
cu:cO=0
cP=16
a4= *_i32(a,uint32(a2))
a5=int32(uint32(a4)>>(uint(cP)%32))
if a5!=0{goto cv
}
cQ=cO
cw:cR=0
if a5!=0{goto cx
}
a6=a4
cy:a7=int32(uint32(a6)>>8)
if a7!=0{goto cz
}
cS=cR
cA:if a7!=0{goto cB
}
a8=a6
cC:a9=int32(uint32(a8)>>4)
if a9!=0{goto cD
}
cT=0
cE:if a9!=0{goto cF
}
ba=a8
cG:bb=int32(uint32(ba)>>2)
if bb!=0{goto cH
}
cU=0
cI:if bb!=0{goto cJ
}
cV=ba
cK:if D!=0{goto cL
}
cW=cQ|base.B2i32(a4!=cR)|cS|cT|cU+base.B2i32(1<uint32(cV))
cM:cX=(a3^-1)&32+cL+cW
cY=1
cZ=cM-cY
if cZ!=0{a2=a2+4
D=D-cY
cL=cX
cM=cZ
cN=a3
goto cs
}
c0=cX
goto cp
ct:a3=cN
goto cu
cv:cQ=cP
goto cw
cx:a6=a5
goto cy
cz:cS=8
goto cA
cB:a8=a7
goto cC
cD:cT=4
goto cE
cF:ba=a9
goto cG
cH:cU=2
goto cI
cJ:cV=bb
goto cK
cL:cW=cO
goto cM
cq:c1=c0
goto cr
ah:bk=0
goto n
ai:c4=c3
goto aj
ak:be=bd
goto al
am:c5=8
goto an
ao:bg=bf
goto ap
aq:c6=4
goto ar
as:bi=bh
goto at
au:c7=2
goto av
aw:c8=bj
goto ax
K:c9=172
da=113
goto M
w:ef= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(df))=ef
goto x
C:el= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(di))=el
goto D
E:dj= *_i32(a,uint32(l0)+12)
dk=0
*_i32(a,uint32(t))=dk
dl=64
if dj==dk{bo=dl
goto q
}
if G==0{bo=dl
goto q
}
eo=Fn17326(m,G,24142280)
a=m.M
if eo<0{goto cN
}
ep=Fn17326(m,G,dj)
a=m.M
if ep<0{goto cO
}
dm=32
cP:eq= *_i32(a,uint32(t))
bo=dm|eq
q: *_i32(a,uint32(t))=bo
dn=0
cQ:do=dn
goto F
cN:dm=16
goto cP
cO:dn=1
goto cQ
y:k=H
goto c
A:u= *_i32(a,uint32(l0)+64)
if u!=0{goto cR
}
ds=0
cS:if ds==0{goto cT
}
br= *_i32(a,uint32(g)+12)
if br!=0{goto cU
}
I=1
cV:eI= *_i32(a,uint32(u)+12)
if br!=eI{J=I
goto e
}
v= *_i32(a,uint32(g)+4)
du= *_i32(a,uint32(u)+4)
if du<v{J=I
goto e
}
if br!=0{goto cW
}
dv= -1
cX:if v<du{goto r
}
if v<=0{goto cY
}
dw=v<<2-4
eJ= *_i32(a,uint32(g))
eK= *_i32(a,uint32(u))
bs=dw+eJ
bt=eK+dw
dx=v+1
cZ:dy= *_i32(a,uint32(bs))
dz= *_i32(a,uint32(bt))
if uint32(dz)<uint32(dy){J=I
goto e
}
if uint32(dy)<uint32(dz){goto r
}
dA=4
dB=dx-1
if 2<=dB{bs=bs-dA
bt=bt-dA
dx=dB
goto cZ
}
K=0
h: *_i32(a,uint32(j)+12)=base.B2i32(K==0)
goto B
cR:ds=g
goto cS
cT:if g!=0{goto c0
}
dt=base.B2i32(u!=0)
c1:K=dt
goto h
c0:dt= -1
goto c1
cU:I= -1
goto cV
e:K=J
goto h
cW:dv=1
goto cX
r:J=dv
goto e
cY:K=0
goto h
}
func Fn23719(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,N,O,P,Q,R,S,T,b,t,U,u,v,V,c,l int32
var W,w,X,Y,Z,g,x,y,aa,z,A,ab,h,B,ac,ad int32
var i,C,ae,af,ag,ah,e,D,ai,aj,j,E,ak,al,am,an int32
var f,F,k,G,H,I,ao,ap,aq,ar,d,n,J,as,at,K int32
var o,au,av,p,aw,ax,ay,az,q,aA,aB,aC,aD,L,aE,aF int32
var r,aG int32
_,_,_,_,_,_=X,ac,af,al,ap,ax
s= *_i32(a,uint32(l0)+8)
if s==0{goto e
}
b=s
f:t=int32(*_u8(a,uint32(l0)+19))
if t==0{goto g
}
v=t-1
*_u8(a,uint32(l0)+19)=uint8(v)
V= *_i32(a,uint32(l0+v&255<<2)+136)
c=V
h:l= *_i32(a,uint32(b)+108)
W= *_i32(a,uint32(b)+112)
if W<=l{goto i
}
*_i32(a,uint32(b)+108)=l+1
Z= *_i32(a,uint32(b)+104)
g=Z+l*20
x=0
*_i32(a,uint32(g)+16)=x
*_i32(a,uint32(g)+12)=x
*_i32(a,uint32(g)+8)=c
*_i64(a,uint32(g))=73
j:if 3<=uint32(l2){goto k
}
j= *_i32(a,uint32(b)+108)
E=j+2
ak= *_i32(a,uint32(b)+112)
if ak<=j{goto l
}
*_i32(a,uint32(b)+108)=j+1
an= *_i32(a,uint32(b)+104)
f=an+j*20
F=0
*_i32(a,uint32(f)+16)=F
*_i32(a,uint32(f)+12)=F
*_i32(a,uint32(f)+8)=E
*_i32(a,uint32(f)+4)=l1
*_i32(a,uint32(f))=13
b:k= *_i32(a,uint32(b)+108)
G=2
H=k+G
I= *_i32(a,uint32(l2<<(uint(G)%32))+uint32(_consts[74]))
ao= *_i32(a,uint32(b)+112)
if ao<=k{goto m
}
*_i32(a,uint32(b)+108)=k+1
ar= *_i32(a,uint32(b)+104)
d=ar+k*20
n=0
*_i32(a,uint32(d)+16)=n
*_i32(a,uint32(d)+12)=l1
*_i32(a,uint32(d)+8)=H
*_i32(a,uint32(d)+4)=c
*_u16(a,uint32(d)+2)=uint16(n)
*_u8(a,uint32(d))=uint8(I)
*_u8(a,uint32(d)+1)=uint8(n)
n:J= *_i32(a,uint32(b)+108)
if 0<J{goto o
}
p:K= *_i32(a,uint32(l0)+120)
if K!=0{goto q
}
o=l0
r:au=int32(*_u16(a,uint32(o)+27))
av=au|2
*_u16(a,uint32(o)+27)=uint16(av)
p= *_i32(a,uint32(b)+108)
aw= *_i32(a,uint32(b)+112)
if aw<=p{goto s
}
*_i32(a,uint32(b)+108)=p+1
az= *_i32(a,uint32(b)+104)
q=az+p*20
*_i32(a,uint32(q)+16)=0
*_i64(a,uint32(q)+8)=2
*_i64(a,uint32(q))=4294967368
t:aA= *_i32(a,uint32(b))
aB=int32(*_u8(a,uint32(aA)+87))
if aB==0{goto u
}
v:if c==0{goto c
}
r=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(r){goto c
}
aG=r+1
*_u8(a,uint32(l0)+19)=uint8(aG)
*_i32(a,uint32(l0+r<<2)+136)=c
c:return
e:N= *_i32(a,uint32(l0)+120)
if N!=0{goto d
}
O= *_i32(a,uint32(l0))
P=int32(*_u8(a,uint32(O)+80))
if P&8!=0{goto d
}
Q=int32(*_u16(a,uint32(l0)+27))
R=Q|128
*_u16(a,uint32(l0)+27)=uint16(R)
d:S=Fn23043(m,l0)
a=m.M
T=m.ExcPending
if T==0{b=S
goto f
}
a:return
g:U= *_i32(a,uint32(l0)+48)
u=U+1
*_i32(a,uint32(l0)+48)=u
c=u
goto h
i:w=0
X=Fn23055(m,b,73,w,c,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto j
k:y=int32(*_u8(a,uint32(l0)+19))
if y==0{goto w
}
A=y-1
*_u8(a,uint32(l0)+19)=uint8(A)
ab= *_i32(a,uint32(l0+A&255<<2)+136)
h=ab
x:B=0
ac=Fn23478(m,b,118,B,h,B,9844351,-1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
i= *_i32(a,uint32(b)+108)
C=i+2
ae= *_i32(a,uint32(b)+112)
if ae<=i{goto y
}
*_i32(a,uint32(b)+108)=i+1
ah= *_i32(a,uint32(b)+104)
e=ah+i*20
*_i32(a,uint32(e)+16)=0
*_i32(a,uint32(e)+12)=l1
*_i32(a,uint32(e)+8)=C
*_i32(a,uint32(e)+4)=h
*_i32(a,uint32(e))=58
z:D= *_i32(a,uint32(b)+108)
if D<=0{goto b
}
ai= *_i32(a,uint32(b)+104)
aj=83
*_u16(a,uint32(ai+D*20-18))=uint16(aj)
goto b
w:aa= *_i32(a,uint32(l0)+48)
z=aa+1
*_i32(a,uint32(l0)+48)=z
h=z
goto x
y:af=Fn23055(m,b,58,h,C,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto z
l:al=Fn23055(m,b,13,l1,E,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
m:ap=Fn23055(m,b,I,c,H,l1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto n
o:as= *_i32(a,uint32(b)+104)
at=67
*_u16(a,uint32(as+J*20-18))=uint16(at)
goto p
q:o=K
goto r
s:ax=Fn23055(m,b,72,1,2,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto t
u:aC= *_i32(a,uint32(b)+104)
aD= *_i32(a,uint32(b)+108)
L=aC+aD*20
aE= *_i32(a,uint32(l2<<2)+uint32(_consts[75]))
*_i32(a,uint32(L-4))=aE
aF=255
*_u8(a,uint32(L-19))=uint8(aF)
goto v
}
func Fn24022(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var A,B,C,D,E,F,l,G,H,I,c,J,K,L,N,O int32
var e,P,Q,R,f,S,T,g,U,b,V,W,X,Y,Z,n int32
var aa,ab,ac,d,ad,ae,af,ag,ah,h,ai,aj,ak,i,al,am int32
var j,an,o,p,ao,ap,aq,ar,as,at,au,av,aw,ax,q,ay int32
var az,aA,aB,aC,aD,aE int32
var r,s,t,u,k,v,w,x,y,z int64
_,_,_,_=Q,aj,as,au
A= *_i32(a,uint32(l0)+12)
if A==0{goto i
}
j:z= *_i64(a,uint32(l0)+24)
if l2<z{goto g
}
if l2==z{goto k
}
l:az= *_i32(a,uint32(l0)+16)
aA= *_i32(a,uint32(l0))
aB= *_i32(a,uint32(aA)+136)
if az<=aB{goto m
}
g:Fn24014(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
m: *_i32(a,uint32(l0)+32)=l1
*_i64(a,uint32(l0)+24)=l2
if l1==0{goto n
}
o:aE= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l0)+44)=0
return aE
i:B= *_i32(a,uint32(l0))
C=Fn22857(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C!=0{goto b
}
E= *(*int32)(unsafe.Add(a,_consts[76]))
if E!=0{goto p
}
T= *(*int32)(unsafe.Add(a,_consts[77]))
g=m.T0[T].(func(*base.Module,int32)int32)(m,24)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(l0)+12)=g
if g==0{goto c
}
b=g
q:k=0
*_i64(a,uint32(b))=k
*_i64(a,uint32(b)+8)=k
*_i64(a,uint32(b)+16)=k
*_i32(a,uint32(b)+4)=l0+16
*_i32(a,uint32(b)+12)=1024
V= *_i32(a,uint32(B)+68)
*_i32(a,uint32(b))=V
W=Fn22857(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto d
}
Y= *(*int32)(unsafe.Add(a,_consts[76]))
if Y!=0{goto r
}
am= *(*int32)(unsafe.Add(a,_consts[77]))
j=m.T0[am].(func(*base.Module,int32)int32)(m,4096)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+20)=j
if j==0{goto h
}
o=j
s:p=0
base.MemoryFill(m,o,p,int32(4096))
q=p
t: *_i32(a,uint32(l0)+44)=q
goto j
c:q=7
goto t
b: *_i32(a,uint32(l0)+12)=0
goto c
a:return 0
p:F= *(*int32)(unsafe.Add(a,_consts[78]))
l=m.T0[F].(func(*base.Module,int32)int32)(m,24)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(H)<=23{goto u
}
v:r= *(*int64)(unsafe.Add(a,_consts[80]))
if r<=0{goto e
}
s=base.I64_extend_i32_s(l)
t=int64(*(*uint32)(unsafe.Add(a,_consts[81])))
if r-s<=t{goto w
}
*(*int32)(unsafe.Add(a,_consts[82]))=0
e:I= *(*int32)(unsafe.Add(a,_consts[77]))
c=m.T0[I].(func(*base.Module,int32)int32)(m,l)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if c==0{goto b
}
K= *(*int32)(unsafe.Add(a,_consts[83]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[81]))
e=L+O
*(*int32)(unsafe.Add(a,_consts[81]))=e
P= *(*int32)(unsafe.Add(a,_consts[84]))
if uint32(P)<uint32(e){goto x
}
y:Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[85]))
f=R+1
*(*int32)(unsafe.Add(a,_consts[85]))=f
S= *(*int32)(unsafe.Add(a,_consts[86]))
if uint32(S)<uint32(f){goto z
}
A: *_i32(a,uint32(l0)+12)=c
b=c
goto q
u: *(*int32)(unsafe.Add(a,_consts[79]))=24
goto v
w: *(*int32)(unsafe.Add(a,_consts[82]))=1
u= *(*int64)(unsafe.Add(a,_consts[87]))
if u==0{goto e
}
if t<u-s{goto e
}
goto b
x: *(*int32)(unsafe.Add(a,_consts[84]))=e
goto y
z: *(*int32)(unsafe.Add(a,_consts[86]))=f
goto A
h:ao= *(*int32)(unsafe.Add(a,_consts[76]))
if ao!=0{goto B
}
C:aw= *(*int32)(unsafe.Add(a,_consts[88]))
m.T0[aw].(func(*base.Module,int32))(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
goto c
d: *_i32(a,uint32(b)+20)=0
goto h
r:Z= *(*int32)(unsafe.Add(a,_consts[78]))
n=m.T0[Z].(func(*base.Module,int32)int32)(m,4096)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(ab)<=4095{goto D
}
E:v= *(*int64)(unsafe.Add(a,_consts[80]))
if v<=0{goto f
}
w=base.I64_extend_i32_s(n)
x=int64(*(*uint32)(unsafe.Add(a,_consts[81])))
if v-w<=x{goto F
}
*(*int32)(unsafe.Add(a,_consts[82]))=0
f:ac= *(*int32)(unsafe.Add(a,_consts[77]))
d=m.T0[ac].(func(*base.Module,int32)int32)(m,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if d==0{goto d
}
ae= *(*int32)(unsafe.Add(a,_consts[83]))
af=m.T0[ae].(func(*base.Module,int32)int32)(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *(*int32)(unsafe.Add(a,_consts[81]))
h=af+ah
*(*int32)(unsafe.Add(a,_consts[81]))=h
ai= *(*int32)(unsafe.Add(a,_consts[84]))
if uint32(ai)<uint32(h){goto G
}
H:aj=28166884
ak= *(*int32)(unsafe.Add(a,_consts[85]))
i=ak+1
*(*int32)(unsafe.Add(a,_consts[85]))=i
al= *(*int32)(unsafe.Add(a,_consts[86]))
if uint32(al)<uint32(i){goto I
}
J: *_i32(a,uint32(b)+20)=d
o=d
goto s
D: *(*int32)(unsafe.Add(a,_consts[79]))=4096
goto E
F: *(*int32)(unsafe.Add(a,_consts[82]))=1
y= *(*int64)(unsafe.Add(a,_consts[87]))
if y==0{goto f
}
if y-w<=x{goto d
}
goto f
G: *(*int32)(unsafe.Add(a,_consts[84]))=h
goto H
I: *(*int32)(unsafe.Add(a,_consts[86]))=i
goto J
B:ap= *(*int32)(unsafe.Add(a,_consts[83]))
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=28166848
at= *(*int32)(unsafe.Add(a,_consts[81]))
*(*int32)(unsafe.Add(a,_consts[81]))=at-aq
au=28166884
av= *(*int32)(unsafe.Add(a,_consts[85]))
*(*int32)(unsafe.Add(a,_consts[85]))=av-1
goto C
k:ay= *_i32(a,uint32(l0)+32)
if ay==0{goto g
}
goto l
n:aD= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=aD+1
goto o
}
func Fn24234(m*base.Module,l0 int32){a:=m.M
var ah,c,d,w,x,y,ai,aj,ak,al,z,am,an,A,ao,k int32
var B,o,l,ap,C,aq,t,D,ar,E,F,b,g,h,i,G int32
var H,j,I,as,at,e,au,av,aw,u,J,ax,K,ay,az,aA int32
var L,N,aB,O,aC,P,Q,p,f,aD,aE,aF,v,R,aG,S int32
var aH,aI,aJ,T,U,aK,V,aL,n,W,X,Y int32
var aM,aN,aO,Z,aP,aa,aQ,ab,aR,ac,aS,ad,aT,ae,aU int64
var aV,q,r,af,s,ag float64
_,_,_=aj,az,aI
ah=m.G0
c=ah-32
m.G0=c
d=l0- -64
w=int32(*_u8(a,uint32(l0)+5))
x=d+(1-w)<<2
y= *_i32(a,uint32(x))
if y!=0{goto f
}
z=w
g:if z&255!=0{goto h
}
k= *_i32(a,uint32(l0)+24)
if k==0{goto a
}
B=1
o=k-B
*_i32(a,uint32(l0)+24)=o
l= *_i32(a,uint32(l0)+32)
ap=int32(*_u8(a,uint32(l)+16))
C=l0+ap<<2
aq= *_i32(a,uint32(C)+84)
*_i32(a,uint32(C)+84)=aq-B
t=l+o*24
aM= *_i64(a,uint32(t)+8)
*_i64(a,uint32(l)+8)=aM
aN= *_i64(a,uint32(t))
*_i64(a,uint32(l))=aN
aO= *_i64(a,uint32(t)+16)
*_i64(a,uint32(l)+16)=aO
if k<=4{goto i
}
j:E=0
F=E
b=E
g=1
k:h= *_i32(a,uint32(l0)+32)
i=F+2
if o<=i{goto l
}
G=24
H=i*G
j=h+H
q= *_f64(a,uint32(j))
I=h+g*G
r= *_f64(a,uint32(I))
if base.F64_lt(q,r)==0{goto m
}
n:e=h+b*24
af= *_f64(a,uint32(e))
if base.F64_lt(q,af)==0{goto o
}
p:Z= *_i64(a,uint32(e))
aP= *_i64(a,uint32(j))
*_i64(a,uint32(e))=aP
aa= *_i64(a,uint32(e)+8)
aQ= *_i64(a,uint32(j)+8)
*_i64(a,uint32(e)+8)=aQ
ab= *_i64(a,uint32(e)+16)
aR= *_i64(a,uint32(j)+16)
*_i64(a,uint32(e)+16)=aR
aw= *_i32(a,uint32(l0)+32)
u=aw+H
*_i64(a,uint32(u))=Z
*_i64(a,uint32(u)+8)=aa
*_i64(a,uint32(u)+16)=ab
*_i64(a,uint32(c)+24)=ab
*_i64(a,uint32(c)+16)=aa
*_i64(a,uint32(c)+8)=Z
if 3<b{n=i
goto b
}
J=b+1
if 0<b{goto q
}
L=2
N=d+J<<(uint(L)%32)
aB= *_i32(a,uint32(N))
O=d+i<<(uint(L)%32)+4
aC= *_i32(a,uint32(O))
*_i32(a,uint32(N))=aC
*_i32(a,uint32(O))=aB
n=i
b:W=1
X=n<<(uint(W)%32)
Y=X|W
if Y<o{F=X
b=n
g=Y
goto k
}
a:m.G0=c+32
return
f:ai= *_i32(a,uint32(l0))
aj=Fn24232(m,ai,y)
a=m.M
ak=m.ExcPending
if ak==0{*_i32(a,uint32(x))=0
al=int32(*_u8(a,uint32(l0)+5))
z=al
goto g
}
d:return
h:am=0
*_u8(a,uint32(l0)+5)=uint8(am)
an=int32(*_u8(a,uint32(l0)+56))
A=l0+an<<2
ao= *_i32(a,uint32(A)+84)
*_i32(a,uint32(A)+84)=ao-1
goto a
i:D=d+k<<2
ar= *_i32(a,uint32(D))
*_i32(a,uint32(l0)+68)=ar
*_i32(a,uint32(D))=0
if k<3{goto a
}
goto j
c:P=24
Q=g*P
p=h+Q
f=h+b*P
ag= *_f64(a,uint32(f))
if base.F64_lt(s,ag)==0{goto r
}
s:ac= *_i64(a,uint32(f))
aS= *_i64(a,uint32(p))
*_i64(a,uint32(f))=aS
ad= *_i64(a,uint32(f)+8)
aT= *_i64(a,uint32(p)+8)
*_i64(a,uint32(f)+8)=aT
ae= *_i64(a,uint32(f)+16)
aU= *_i64(a,uint32(p)+16)
*_i64(a,uint32(f)+16)=aU
aF= *_i32(a,uint32(l0)+32)
v=aF+Q
*_i64(a,uint32(v))=ac
*_i64(a,uint32(v)+8)=ad
*_i64(a,uint32(v)+16)=ae
*_i64(a,uint32(c)+24)=ae
*_i64(a,uint32(c)+16)=ad
*_i64(a,uint32(c)+8)=ac
if 3<b{goto e
}
R=b+1
if 2<=b{goto t
}
T=2
U=d+R<<(uint(T)%32)
aK= *_i32(a,uint32(U))
V=d+g<<(uint(T)%32)+4
aL= *_i32(a,uint32(V))
*_i32(a,uint32(U))=aL
*_i32(a,uint32(V))=aK
e:n=g
goto b
l:aV= *_f64(a,uint32(h+g*24))
s=aV
goto c
m:if base.F64_lt(r,q)!=0{s=r
goto c
}
as=int32(*_u8(a,uint32(j)+16))
at=int32(*_u8(a,uint32(I)+16))
if uint32(at)<=uint32(as){s=r
goto c
}
goto n
o:if base.F64_lt(af,q)!=0{goto a
}
au=int32(*_u8(a,uint32(j)+16))
av=int32(*_u8(a,uint32(e)+16))
if uint32(av)<=uint32(au){goto a
}
goto p
q:ax= *_i32(a,uint32(l0))
K=d+J<<2
ay= *_i32(a,uint32(K))
az=Fn24232(m,ax,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto d
}
*_i32(a,uint32(K))=0
n=i
goto b
r:if base.F64_gt(s,ag)!=0{goto a
}
aD=int32(*_u8(a,uint32(p)+16))
aE=int32(*_u8(a,uint32(f)+16))
if uint32(aE)<=uint32(aD){goto a
}
goto s
t:aG= *_i32(a,uint32(l0))
S=d+R<<2
aH= *_i32(a,uint32(S))
aI=Fn24232(m,aG,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto d
}
*_i32(a,uint32(S))=0
goto e
}
func Fn25360(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var az,aA,aB,i,aC,b,aD,aE,aF,aG,j,aH,n,o,aI,aJ int32
var e,aK,c,aL,d,G,H,I,aM,J,K,L,aN,aO,p,N int32
var O,aP,q,r,P,aQ,Q,s,R,aR,S,T,U,aS,V,W int32
var X,aT,aU,t,Y,Z,aV,u,v,aa,aW,ab,w,ac,ad,aX int32
var g,aY,x,aZ,a0,a1,a2,a3,a4,y,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,z,bf,bg,bh,bi,bj,bk,bl,A,bm,bn,bo int32
var bp,bq,br,bs,bt,bu,ae,af,ag,bv,ah,ai,aj,bw,bx,B int32
var ak,al,by,C,D,am,bz,an,E,k,bA,bB,F,bC,ao,ap int32
var aq,ar,as,at,bD,au,bE,bF,bG,av,aw,ax,bH,bI,ay,bJ int32
var bK,l,bL,bM,bN,bO,bP,bQ,bR,bS,f,h,bT int32
az=m.G0
aA=m.G4
if az-aA<65536{goto m
}
aB=m.G0
m.G0=aB-32
i=27
aC= *(*int32)(unsafe.Add(a,_consts[89]))
b=m.T0[aC].(func(*base.Module,int32,int32)int32)(m,1,96)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if b==0{h=i
goto d
}
aE=Fn25190(m,l1,8746260,b,16533)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{h=i
goto d
}
aG= *(*int32)(unsafe.Add(a,_consts[89]))
j=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,1,2168)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if j==0{h=i
goto d
}
n=j+20
*_i32(a,uint32(n)+12)=2048
*_i32(a,uint32(n)+8)=0
*_i64(a,uint32(n))=0
o=j+4
*_i32(a,uint32(o)+12)=1024
*_i32(a,uint32(o)+8)=0
*_i64(a,uint32(o))=0
aI=Fn24522(m,l0,8398643,j,16534)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI!=0{h=i
goto d
}
e=0
aK=m.G0
c=aK-208
m.G0=c
aL=int32(*_u8(a,uint32(l0)+796))
if aL&1==e{f=e
goto b
}
*_i64(a,uint32(b)+8)=0
d=l0+804
G=54
H=0
I= *_i32(a,uint32(d))
aM=int32(*_u8(a,uint32(d)+62))
J=int32(*_u8(a,uint32(aM)+uint32(_consts[90])))
K=J&G
L= *_i32(a,uint32(I+K<<2))
if L==H{goto n
}
aN= *_i32(a,uint32(d)+4)
aO= *_i32(a,uint32(d)+8)
p=K
N=L
O=H
o:aP=int32(*_u8(a,uint32(p+aN)))
if aP==G{s=N
goto g
}
q=0
r=(p+1)&J
P= *_i32(a,uint32(I+r<<2))
if P==q{s=q
goto g
}
aQ=int32(*_u8(a,uint32(r+aO)))
Q=O+1
if uint32(Q&255)<=uint32(aQ){p=r
N=P
O=Q
goto o
}
s=q
g:R=s
p:if R!=0{goto q
}
g=Fn24786(m,9298737)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if g!=0{goto r
}
s:bd= *_i32(a,uint32(b)+12)
if bd!=0{goto c
}
be= *(*int32)(unsafe.Add(a,_consts[91]))
z=m.T0[be].(func(*base.Module,int32)int32)(m,9149186)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(b)+12)=z
if z==0{goto c
}
bg=Fn14104(m,z,c- -64)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg==0{goto c
}
bi= *_i32(a,uint32(b)+12)
bj= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bj].(func(*base.Module,int32))(m,bi)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
bl= *(*int32)(unsafe.Add(a,_consts[91]))
A=m.T0[bl].(func(*base.Module,int32)int32)(m,9149823)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
*_i32(a,uint32(b)+12)=A
if A==0{goto c
}
bn=Fn14104(m,A,c- -64)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
if bn==0{goto c
}
bp= *_i32(a,uint32(b)+12)
bq= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bq].(func(*base.Module,int32))(m,bp)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs= *(*int32)(unsafe.Add(a,_consts[91]))
bt=m.T0[bs].(func(*base.Module,int32)int32)(m,9844351)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*_i32(a,uint32(b)+12)=bt
c:ae=55
af=0
ag= *_i32(a,uint32(d))
bv=int32(*_u8(a,uint32(d)+62))
ah=int32(*_u8(a,uint32(bv)+uint32(_consts[90])))
ai=ah&ae
aj= *_i32(a,uint32(ag+ai<<2))
if aj==af{goto t
}
bw= *_i32(a,uint32(d)+4)
bx= *_i32(a,uint32(d)+8)
B=ai
ak=aj
al=af
u:by=int32(*_u8(a,uint32(B+bw)))
if by==ae{E=ak
goto h
}
C=0
D=(B+1)&ah
am= *_i32(a,uint32(ag+D<<2))
if am==C{E=C
goto h
}
bz=int32(*_u8(a,uint32(D+bx)))
an=al+1
if uint32(an&255)<=uint32(bz){B=D
ak=am
al=an
goto u
}
E=C
h:k=E
v:if k==0{goto i
}
bA=int32(*_u8(a,uint32(k)))
if bA==0{goto i
}
bB= *(*int32)(unsafe.Add(a,_consts[91]))
F=m.T0[bB].(func(*base.Module,int32)int32)(m,k)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+8)=F
if F==0{l=0
goto e
}
ao= *_i32(a,uint32(l0)+568)
if ao!=0{goto w
}
ap=9844351
x: *_i32(a,uint32(b)+4)=ap
at=F
y:bD=int32(*_u8(a,uint32(l0)+1075))
if bD&64==0{goto f
}
au= *_i32(a,uint32(l0)+2064)
if au!=0{goto z
}
A: *_i32(a,uint32(c)+16)=at
Fn24489(m,l0,9569324,c+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
f:bG= *_i32(a,uint32(l0)+1072)
av=bG&1073741824
aw= *_i32(a,uint32(b)+12)
if aw!=0{goto B
}
if av==0{f=e
goto b
}
ay= *_i32(a,uint32(l0)+2064)
if ay!=0{goto C
}
j:Fn24489(m,l0,9599801,0)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
f=e
b:m.G0=c+208
h=f
d:bT=m.G0
m.G0=bT+32
return h
m:base.Wasm_trap_unreachable()
for{}
a:return 0
e:bL= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bL].(func(*base.Module,int32))(m,l)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(b)+12)
bO= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bO].(func(*base.Module,int32))(m,bN)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
*_i32(a,uint32(b)+12)=0
bQ= *_i32(a,uint32(b)+8)
bR= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bR].(func(*base.Module,int32))(m,bQ)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(b)+8)=0
f=27
goto b
n:R=0
goto p
q:aR= *(*int32)(unsafe.Add(a,_consts[91]))
S=54
T=0
U= *_i32(a,uint32(d))
aS=int32(*_u8(a,uint32(d)+62))
V=int32(*_u8(a,uint32(aS)+uint32(_consts[90])))
W=V&S
X= *_i32(a,uint32(U+W<<2))
if X==T{goto D
}
aT= *_i32(a,uint32(d)+4)
aU= *_i32(a,uint32(d)+8)
t=W
Y=X
Z=T
E:aV=int32(*_u8(a,uint32(t+aT)))
if aV==S{w=Y
goto k
}
u=0
v=(t+1)&V
aa= *_i32(a,uint32(U+v<<2))
if aa==u{w=u
goto k
}
aW=int32(*_u8(a,uint32(v+aU)))
ab=Z+1
if uint32(ab&255)<=uint32(aW){t=v
Y=aa
Z=ab
goto E
}
w=u
k:ac=w
F:ad=m.T0[aR].(func(*base.Module,int32)int32)(m,ac)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(b)+12)=ad
if ad!=0{goto c
}
l=0
goto e
D:ac=0
goto F
r: *_i32(a,uint32(c)+48)=g
x=Fn24729(m,9149178,c+48)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(b)+12)=x
if x==0{l=g
goto e
}
a0=Fn14104(m,x,c- -64)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto l
}
a2= *_i32(a,uint32(b)+12)
a3= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[a3].(func(*base.Module,int32))(m,a2)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(c)+32)=g
y=Fn24729(m,9149815,c+32)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
*_i32(a,uint32(b)+12)=y
if y==0{l=g
goto e
}
a6=Fn14104(m,y,c- -64)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto l
}
a8= *_i32(a,uint32(b)+12)
a9= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[a9].(func(*base.Module,int32))(m,a8)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(b)+12)=0
l:bb= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[bb].(func(*base.Module,int32))(m,g)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
goto s
i:aq= *_i32(a,uint32(l0)+568)
if aq!=0{goto G
}
ar=9844351
H: *_i32(a,uint32(b)+4)=ar
as= *_i32(a,uint32(b)+8)
if as==0{goto f
}
at=as
goto y
t:k=0
goto v
w:ap=ao
goto x
G:ar=aq
goto H
z:bE= *_i32(a,uint32(au)+4)
if bE<=0{goto f
}
goto A
B:if av==0{f=e
goto b
}
ax= *_i32(a,uint32(l0)+2064)
if ax!=0{goto I
}
J: *_i32(a,uint32(c))=aw
Fn24489(m,l0,9569264,c)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
f=e
goto b
I:bH= *_i32(a,uint32(ax)+4)
if bH<=0{f=e
goto b
}
goto J
C:bJ= *_i32(a,uint32(ay)+4)
if bJ<=0{f=e
goto b
}
goto j
goto j
}
func Fn25843(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,C,b,o,p,D,j,e,E,F,G,q,au,H,I,av int32
var J,K,L,r,l,N,aw,O,P,g,f,Q,ax,s,t,ay int32
var R,az,aA,aB,aC,S,u,T,v,U,h,c,V,aD,w,W int32
var X,Y,Z,aE,aa,aF,ab,ac,aG,ad,ae,af,x,k,aH,ag int32
var ah,ai,aI,aj,ak,i,d,al,aJ,y,aK,am,z,aL,an,A int32
var aM,ao,aN,aO,aP,aQ,ap,aR,aq,ar,aS,aT,aU,as,B,at int32
n=int32(*_u8(a,uint32(l0)+9))
if uint32(n)<8{goto b
}
C=int32(*_u8(a,uint32(l0)+8))
if C&2!=0{goto b
}
b= *_i32(a,uint32(l0))
switch C{case 0:goto c
default:case 4:goto d
}
a:aR=int32(*_u8(a,uint32(l0)+10))
aq=2
ar=aR+aq
*_u8(a,uint32(l0)+10)=uint8(ar)
aS=int32(*_u8(a,uint32(l0)+8))
aT=aS|aq
*_u8(a,uint32(l0)+8)=uint8(aT)
aU=int32(*_u8(a,uint32(l0)+9))
as=aU*ar
*_u8(a,uint32(l0)+11)=uint8(as)
B=as&255
if 8<=uint32(B){goto e
}
at=int32(uint32(B*b+7)>>3)
f: *_i32(a,uint32(l0)+4)=at
b:return
d:if n==8{goto g
}
if b==0{goto a
}
aj=b<<2
ak=l1+aj-1
i=ak
d=ak+aj
al=b
h:aJ=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(d))=uint8(aJ)
y=1
aK=int32(*_u8(a,uint32(i-y)))
*_u8(a,uint32(d-y))=uint8(aK)
am=2
z=i-am
aL=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(d-am))=uint8(aL)
an=3
A=i-an
aM=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(d-an))=uint8(aM)
ao=4
aN=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(d-ao))=uint8(aN)
aO=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(d-5))=uint8(aO)
aP=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(d-6))=uint8(aP)
aQ=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(d-7))=uint8(aQ)
ap=al-y
if ap!=0{i=i-ao
d=d-8
al=ap
goto h
}
goto a
c:if n==8{goto i
}
if b==0{goto a
}
O=1
P=l1+b<<(uint(O)%32)-O
g=P
f=P+b<<2
Q=b
j:ax=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f))=uint8(ax)
s=1
t=g-s
ay=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(f-s))=uint8(ay)
R=2
az=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f-R))=uint8(az)
aA=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(f-3))=uint8(aA)
aB=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(f-4))=uint8(aB)
aC=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(f-5))=uint8(aC)
S=Q-s
if S!=0{g=g-R
f=f-6
Q=S
goto j
}
goto a
i:if b==0{goto a
}
o=1
p=l1+b-o
D=p+b<<(uint(o)%32)
if b!=o{goto k
}
r=p
l=D
l:N=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(l-1))=uint8(N)
*_u8(a,uint32(l))=uint8(N)
aw=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(l-2))=uint8(aw)
goto a
k:j=p
e=D
E=b& -2
m:F=1
G=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(e-F))=uint8(G)
*_u8(a,uint32(e))=uint8(G)
q=2
au=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(e-q))=uint8(au)
H=j-F
I=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(e-4))=uint8(I)
*_u8(a,uint32(e-3))=uint8(I)
av=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(e-5))=uint8(av)
J=e-6
K=j-q
L=E-q
if L!=0{j=K
e=J
E=L
goto m
}
if b&1==0{goto a
}
r=K
l=J
goto l
g:if b==0{goto a
}
u=1
T=b<<(uint(u)%32)
v=l1+T-u
U=v+T
if b!=u{goto n
}
x=v
k=U
o:aH=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(k))=uint8(aH)
ag=1
ah=x-ag
ai=int32(*_u8(a,uint32(ah)))
*_u8(a,uint32(k-2))=uint8(ai)
*_u8(a,uint32(k-ag))=uint8(ai)
aI=int32(*_u8(a,uint32(ah)))
*_u8(a,uint32(k-3))=uint8(aI)
goto a
n:h=v
c=U
V=b& -2
p:aD=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(c))=uint8(aD)
w=2
W=1
X=h-W
Y=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(c-w))=uint8(Y)
*_u8(a,uint32(c-W))=uint8(Y)
Z=3
aE=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(c-Z))=uint8(aE)
aa=4
aF=int32(*_u8(a,uint32(h-w)))
*_u8(a,uint32(c-aa))=uint8(aF)
ab=h-Z
ac=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(c-6))=uint8(ac)
*_u8(a,uint32(c-5))=uint8(ac)
aG=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(c-7))=uint8(aG)
ad=c-8
ae=h-aa
af=V-w
if af!=0{h=ae
c=ad
V=af
goto p
}
if b&1==0{goto a
}
x=ae
k=ad
goto o
e:at=int32(uint32(B)>>3)*b
goto f
}
func Fn26229(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32){a:=m.M
var c,p,e,f,g,aj,ak,al,am,q,r,s,t,u,v,w int32
var x,y,z,A,an,aA,aB,aC,ao,B,ap,aq,ar,as,h,C int32
var D,E,F,G,H,I,d,J,K,L,aD,aE,at,aF,aG,b int32
var au,aH,aI,aJ,av,N,aw,O,ax,i,P,Q,R,S,T,U int32
var V,j,W,X,aK,aL,k,ay,aM,aN,aO,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,l,ah,ai,aP,n,aQ,az,aR,aS,aT,o int32
c=0
p=1
e=l4<<(uint(p)%32)
f=l2<<(uint(p)%32)
g=l0<<(uint(p)%32)
if l10|l11==c{goto c
}
if l10!=1{goto b
}
if l11!=1{goto b
}
ap=0
if ap<l9{goto d
}
aq=ap
e:ar=0
if ar<l8{goto f
}
as=ar
g:h=1
C=g
D=l6
E=e
F=f
G=c
h:if G==aq{goto a
}
H=F
I=as
d=D
J=C
K=E
i:if I!=0{goto j
}
C=C+l1<<(uint(h)%32)
D=D+l7<<(uint(h)%32)
E=l5<<(uint(h)%32)+E
F=l3<<(uint(h)%32)+F
G=G+1
goto h
a:return
c:aj=0
if aj<l9{goto k
}
ak=aj
l:al=0
if al<l8{goto m
}
am=al
n:q=1
r=g
s=l6
t=e
u=f
v=c
o:if v==ak{goto a
}
w=s
x=r
y=am
z=t
A=u
p:if y!=0{goto q
}
r=r+l1<<(uint(q)%32)
s=s+l7
t=l5<<(uint(q)%32)+t
u=l3<<(uint(q)%32)+u
v=v+1
goto o
k:ak=l9
goto l
m:am=l8
goto n
q:an=int32(*_u8(a,uint32(w)))
aA=int32(*_u16(a,uint32(A)))
aB=int32(*_u16(a,uint32(z)))
aC=int32(uint32(an*aA+aB*(64-an)+32)>>6)
*_u16(a,uint32(x))=uint16(aC)
ao=1
B=2
w=w+ao
x=x+B
y=y-ao
z=z+B
A=A+B
goto p
b:av=0
if av<l9{goto r
}
N=av
s:aw=0
if aw<l8{goto t
}
O=aw
u:ax=0
if base.B2i32(l11==ax)&base.B2i32(l10==1)==ax{goto v
}
Z=1
aa=g
ab=l6
ac=e
ad=f
ae=c
w:if ae==N{goto a
}
af=ad
ag=O
l=ab
ah=aa
ai=ac
x:if ag!=0{goto y
}
aa=aa+l1<<(uint(Z)%32)
ab=ab+l7
ac=l5<<(uint(Z)%32)+ac
ad=l3<<(uint(Z)%32)+ad
ae=ae+1
goto w
d:aq=l9
goto e
f:as=l8
goto g
j:L=1
aD=int32(*_u8(a,uint32(d+L)))
aE=int32(*_u8(a,uint32(d)))
at=l7+d
aF=int32(*_u8(a,uint32(at)))
aG=int32(*_u8(a,uint32(at+L)))
b=2
au=int32(uint32(aD+(aE+aF)+aG+b)>>(uint(b)%32))
aH=int32(*_u16(a,uint32(H)))
aI=int32(*_u16(a,uint32(K)))
aJ=int32(uint32(au*aH+aI*(64-au)+32)>>6)
*_u16(a,uint32(J))=uint16(aJ)
H=H+b
I=I-L
d=d+b
J=J+b
K=K+b
goto i
r:N=l9
goto s
t:O=l8
goto u
v:i=1
P=g
Q=l6
R=e
S=f
T=c
z:if T==N{goto a
}
U=S
V=O
j=Q
W=P
X=R
A:if V==0{P=P+l1<<(uint(i)%32)
Q=Q+l7<<(uint(i)%32)
R=l5<<(uint(i)%32)+R
S=l3<<(uint(i)%32)+S
T=T+1
goto z
}
aK=int32(*_u8(a,uint32(j)))
aL=int32(*_u8(a,uint32(l7+j)))
k=1
ay=int32(uint32(aK+aL+k)>>(uint(k)%32))
aM=int32(*_u16(a,uint32(U)))
aN=int32(*_u16(a,uint32(X)))
aO=int32(uint32(ay*aM+aN*(64-ay)+32)>>6)
*_u16(a,uint32(W))=uint16(aO)
Y=2
U=U+Y
V=V-k
j=j+k
W=W+Y
X=X+Y
goto A
y:aP=int32(*_u8(a,uint32(l)))
n=1
aQ=int32(*_u8(a,uint32(l+n)))
az=int32(uint32(aP+aQ+n)>>(uint(n)%32))
aR=int32(*_u16(a,uint32(af)))
aS=int32(*_u16(a,uint32(ai)))
aT=int32(uint32(az*aR+aS*(64-az)+32)>>6)
*_u16(a,uint32(ah))=uint16(aT)
o=2
af=af+o
ag=ag-n
l=l+o
ah=ah+o
ai=ai+o
goto x
}
func Fn26984(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32)int32{a:=m.M
var e,bm,b,J,K,L,N,j,O,bn,P,bo,bp,Q,bq,br int32
var bs,k,bt,bu,R,l,bv,bw,n,bx,S,T,by,bz,s,U int32
var V,W,X,bA,t,bB,bC,Y,Z,bD,aa,c,ab,ac,o,bE int32
var ad,ae,af,ag,bF,ah,ai,aj,ak,al,am,bG,u,an,ao,ap int32
var v,bH,w,aq,ar,as,x,at,au,av,f,aw,ax,ay,bI,az int32
var aA,aB,bJ,aC,bK,bL,bM,bN,aD,bO,bP,y,aE,g,p,z int32
var bQ,bR,bS,aF,A,aG,aH,aI,bT,bU,bV,aJ,aK,aL,bW,B int32
var bX,bY,aM,aN,bZ,aO,d,b0,aP,aQ,aR,aS,b1,aT,aU,aV int32
var aW,aX,aY,b2,C,aZ,a0,a1,D,b3,E,a2,a3,a4,F,a5 int32
var a6,a7,h,a8,a9,ba,b4,bb,bc,bd,b5,b6,b7,b8,b9,ca int32
var cb,cc,cd,be,ce,cf,G,bf,bg,q,r,i,cg,ch,ci,cj int32
var bh,bi,H,bj,bk,bl,ck,cl,cm,I int32
e=0
bm=m.G0
b=bm-32
m.G0=b
J= -1
K=1
L=l6+(l3^J)&K
*_i32(a,uint32(b)+28)=L
N=l5+(l2^J)&K
*_i32(a,uint32(b)+24)=N
j=l1+4024
O=b+24
bn= *_i32(a,uint32(O))
P=bn+l2
bo= *_i32(a,uint32(j))
if P<bo{k=e
goto b
}
bp= *_i32(a,uint32(O)+4)
Q=bp+l3
bq= *_i32(a,uint32(j)+8)
if Q<bq{k=e
goto b
}
br= *_i32(a,uint32(j)+4)
if br<=P{k=e
goto b
}
bs= *_i32(a,uint32(j)+12)
k=base.B2i32(Q<bs)
b:if k==0{I=e
goto c
}
bt= *_i32(a,uint32(l0)+uint32(_consts[93]))
bu= *_i32(a,uint32(l0)+512)
R=1
l=bt+int32(uint32(bu)>>(uint(R)%32))*int32(uint32(l2+N)>>(uint(R)%32))<<3+(l3+L)<<2&-8
bv= *_i32(a,uint32(l))
if bv== -2147450880{I=e
goto c
}
bw= *_i32(a,uint32(l0)+uint32(_consts[94]))
n=bw+40
bx= *_i32(a,uint32(l0)+216)
S= *_i32(a,uint32(bx)+4)
if 8<=l4{goto m
}
s=255
U=l4
n:V=base.I32_extend8_s(U)
W=0
if 7<uint32((V-1)&255){t=W
goto g
}
X= *_i32(a,uint32(l0+V<<2+216))
if X== -1{t=W
goto g
}
bA= *_i32(a,uint32(l0+X<<2+396))
t=bA
g:bB= *_i32(a,uint32(t)+4)
bC= *_i32(a,uint32(n))
if bC==0{goto o
}
Y=S-bB
Z=1
bD= *_i32(a,uint32(n)+4)
aa=Z<<(uint(bD)%32)
c=Y&(aa-Z)-aa&Y
p:ab=int32(*_u8(a,uint32(l0)+442))
ac=int32(*_u8(a,uint32(l0)+441))
o=int32(*_u8(a,uint32(l)+4))
bE= *_i32(a,uint32(l))
*_i32(a,uint32(b)+12)=bE
ad=b+20
ae=b+12
af=31
if af<=o{goto q
}
ag=o
r:bF= *_i32(a,uint32(ag<<2)+uint32(_consts[95]))
ah=31
if uint32(ah)<=uint32(c){goto s
}
ai=c
t:aj= -31
if c<=aj{goto u
}
ak=c
v:if 0<c{goto w
}
al=ak
x:am=bF*al
bG=int32(*_i16(a,uint32(ae)))
u=am*bG
if u<0{goto y
}
v=int32(uint32(u- -8192)>>14)
z:bH=int32(*_i16(a,uint32(ae)+2))
w=am*bH
if w<0{goto A
}
x=int32(uint32(w- -8192)>>14)
B:if 16383<=x{goto C
}
at=x
D: *_u16(a,uint32(ad)+2)=uint16(at)
au=16383
if au<=v{goto E
}
av=v
F: *_u16(a,uint32(ad))=uint16(av)
f=b+20
if ab!=0{goto G
}
if ac!=0{goto d
}
aw=int32(*_u16(a,uint32(f)))
if aw&1!=0{goto H
}
I:az=int32(*_u16(a,uint32(f)+2))
if az&1==0{goto d
}
aA=base.I32_extend16_s(az)
if aA<=0{goto J
}
aB= -1
K:bJ=aB+aA
*_u16(a,uint32(f)+2)=uint16(bJ)
d:aC=255
if s&aC==aC{goto L
}
aJ=base.I32_extend8_s(s)
aK=0
if 7<uint32((aJ-1)&255){B=aK
goto h
}
aL= *_i32(a,uint32(l0+aJ<<2+216))
if aL== -1{B=aK
goto h
}
bW= *_i32(a,uint32(l0+aL<<2+396))
B=bW
h:bX= *_i32(a,uint32(B)+4)
bY= *_i32(a,uint32(n))
if bY==0{goto M
}
aM=S-bX
aN=1
bZ= *_i32(a,uint32(n)+4)
aO=aN<<(uint(bZ)%32)
d=aM&(aO-aN)-aO&aM
N:b0= *_i32(a,uint32(l))
*_i32(a,uint32(b)+8)=b0
aP=b+16
aQ=b+8
aR=31
if aR<=o{goto O
}
aS=o
P:b1= *_i32(a,uint32(aS<<2)+uint32(_consts[95]))
aT=31
if uint32(aT)<=uint32(d){goto Q
}
aU=d
R:aV= -31
if d<=aV{goto S
}
aW=d
T:if 0<d{goto U
}
aX=aW
V:aY=b1*aX
b2=int32(*_i16(a,uint32(aQ)))
C=aY*b2
if C<0{goto W
}
D=int32(uint32(C- -8192)>>14)
X:b3=int32(*_i16(a,uint32(aQ)+2))
E=aY*b3
if E<0{goto Y
}
F=int32(uint32(E- -8192)>>14)
Z:if 16383<=F{goto aa
}
a5=F
ab: *_u16(a,uint32(aP)+2)=uint16(a5)
a6=16383
if a6<=D{goto ac
}
a7=D
ad: *_u16(a,uint32(aP))=uint16(a7)
h=b+16
if ab!=0{goto ae
}
if ac!=0{goto e
}
a8=int32(*_u16(a,uint32(h)))
if a8&1!=0{goto af
}
ag:bb=int32(*_u16(a,uint32(h)+2))
if bb&1==0{goto e
}
bc=base.I32_extend16_s(bb)
if bc<=0{goto ah
}
bd= -1
ai:b5=bd+bc
*_u16(a,uint32(h)+2)=uint16(b5)
e:if l5|l6!=0{goto i
}
b6=int32(*_i16(a,uint32(b)+20))
b7=int32(*_i16(a,uint32(l7)))
if uint32(b6-b7-16)<4294967265{goto f
}
b8=int32(*_i16(a,uint32(b)+22))
b9=int32(*_i16(a,uint32(l7)+2))
if uint32(b8-b9-16)<4294967265{goto f
}
ca=int32(*_i16(a,uint32(b)+16))
cb=int32(*_i16(a,uint32(l7)+4))
if uint32(ca-cb-16)<4294967265{goto f
}
cc=int32(*_i16(a,uint32(b)+18))
cd=int32(*_i16(a,uint32(l7)+6))
if 4294967264<uint32(cc-cd-16){goto i
}
f:be=l11+l4<<1
ce=int32(*_u16(a,uint32(be)))
cf=ce|8
*_u16(a,uint32(be))=uint16(cf)
i:G=int32(*_u8(a,uint32(l8)))
bf= *_i32(a,uint32(b)+16)
bg= *_i32(a,uint32(b)+20)
q=l9
r=l10
i=0
aj:if i==G{goto ak
}
cg= *_i32(a,uint32(q))
if cg==bg{goto al
}
j:q=q+8
r=r+2
i=i+1
goto aj
c:m.G0=b+32
return I
m:T=l4<<1
by=int32(*_u8(a,uint32(T)+uint32(_consts[96])))
bz=int32(*_u8(a,uint32(T)+uint32(_consts[97])))
s=by
U=bz
goto n
o:c=0
goto p
q:ag=af
goto r
s:ai=ah
goto t
u:ak=aj
goto v
w:al=ai
goto x
y:an= -16383
ao=0-int32(uint32(8192-u)>>14)
if ao<=an{goto am
}
ap=ao
an:v=ap
goto z
am:ap=an
goto an
A:aq= -16383
ar=0-int32(uint32(8192-w)>>14)
if ar<=aq{goto ao
}
as=ar
ap:x=as
goto B
ao:as=aq
goto ap
C:at=16383
goto D
E:av=au
goto F
G:Fn26989(m,f)
a=m.M
goto d
H:ax=base.I32_extend16_s(aw)
if ax<=0{goto aq
}
ay= -1
ar:bI=ay+ax
*_u16(a,uint32(f))=uint16(bI)
goto I
aq:ay=1
goto ar
J:aB=1
goto K
a:I=1
goto c
L:if l5|l6!=0{goto k
}
bK=int32(*_i16(a,uint32(b)+20))
bL=int32(*_i16(a,uint32(l7)))
if 4294967265<=uint32(bK-bL-16){goto as
}
at:aD=l11+l4<<1
bO=int32(*_u16(a,uint32(aD)))
bP=bO|8
*_u16(a,uint32(aD))=uint16(bP)
k:y=int32(*_u8(a,uint32(l8)))
aE= *_i32(a,uint32(b)+20)
g=0
p=l10
z=l9
au:if g==y{goto av
}
bQ= *_i32(a,uint32(z))
if bQ!=aE{goto aw
}
bR=int32(*_u16(a,uint32(p)))
bS=bR+2
*_u16(a,uint32(p))=uint16(bS)
aF=int32(*_u8(a,uint32(l8)))
A=g
aG=aF
aH=base.B2i32(aF==g)
ax:if 7<uint32(aG){goto a
}
if aH==0{goto a
}
*_i32(a,uint32(l9+A<<3))=aE
aI=1
bT=2
*_u16(a,uint32(l10+A<<(uint(aI)%32)))=uint16(bT)
bU=int32(*_u8(a,uint32(l8)))
bV=bU+aI
*_u8(a,uint32(l8))=uint8(bV)
goto a
as:bM=int32(*_i16(a,uint32(b)+22))
bN=int32(*_i16(a,uint32(l7)+2))
if 4294967264<uint32(bM-bN-16){goto k
}
goto at
av:A=y
aG=y
aH=1
goto ax
aw:g=g+1
p=p+2
z=z+8
goto au
M:d=0
goto N
O:aS=aR
goto P
Q:aU=aT
goto R
S:aW=aV
goto T
U:aX=aU
goto V
W:aZ= -16383
a0=0-int32(uint32(8192-C)>>14)
if a0<=aZ{goto ay
}
a1=a0
az:D=a1
goto X
ay:a1=aZ
goto az
Y:a2= -16383
a3=0-int32(uint32(8192-E)>>14)
if a3<=a2{goto aA
}
a4=a3
aB:F=a4
goto Z
aA:a4=a2
goto aB
aa:a5=16383
goto ab
ac:a7=a6
goto ad
ae:Fn26989(m,h)
a=m.M
goto e
af:a9=base.I32_extend16_s(a8)
if a9<=0{goto aC
}
ba= -1
aD:b4=ba+a9
*_u16(a,uint32(h))=uint16(b4)
goto ag
aC:ba=1
goto aD
ah:bd=1
goto ai
l:if 7<uint32(bj){goto a
}
if bi==0{goto a
}
bk=l9+H<<3
*_i32(a,uint32(bk)+4)=bf
*_i32(a,uint32(bk))=bg
bl=1
ck=2
*_u16(a,uint32(l10+H<<(uint(bl)%32)))=uint16(ck)
cl=int32(*_u8(a,uint32(l8)))
cm=cl+bl
*_u8(a,uint32(l8))=uint8(cm)
goto a
aE:ci=int32(*_u16(a,uint32(r)))
cj=ci+2
*_u16(a,uint32(r))=uint16(cj)
bh=int32(*_u8(a,uint32(l8)))
bi=base.B2i32(bh==i)
H=i
bj=bh
goto l
ak:bi=1
H=G
bj=G
goto l
al:ch= *_i32(a,uint32(q+4))
if bf==ch{goto aE
}
goto j
goto j
}
func Fn27211(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32){a:=m.M
var d,aC,aD,aE,I,J,j,aF,aG,f,aH,aI,K,aJ,aK,aL int32
var L,N,O,P,Q,R,S,k,aM,T,l,e,b,U,V,W int32
var X,Y,Z,aa,g,n,o,p,q,h,ab,ac,r,s,c,t int32
var ad,aN,u,aO,aP,v,ae,aQ,af,w,ag,ah,ai,aR,aS,x int32
var aj,ak,al,aT,am,y,an,ao,ap,aU,aV,z,aq,ar,as,A int32
var B,at,au,av,aw,ax,C,D,E,F,G,i,aW,ay,aX,aY int32
var H,az,aA,aB int32
d=0
aC= *_i32(a,uint32(l0)+292)
aD= *_i32(a,uint32(l0)+204)
if aD<=d{aE= *_i32(a,uint32(l0)+636)
I=base.B2i32(aE!=0)
}else{I=1
}
J= *_i32(a,uint32(l0)+636)
j=0
aF= *_i32(a,uint32(l0)+288)
if J==j{aG= *_i32(a,uint32(l0)+616)
f=128
aH= *_i32(a,uint32(l0)+612)
aI= *_i32(a,uint32(l0)+608)
K=256
aJ= *_i32(a,uint32(l0)+604)
aK= *_i32(a,uint32(l0)+600)
aL= *_i32(a,uint32(l0)+620)
N=aG-f
O=aH-f
P=aI-K
Q=aJ-f
R=aK-f
S=aL-K
}else{L=64
N=L
O=d
P=d
Q=L
R=d
S=0
}
k=int32(1)<<(uint(aC-1)%32)
aM= *_i32(a,uint32(l0)+120)
if l17!=0{T=235
}else{T=240
}
l= *_i32(a,uint32(l0)+628)
if l!=0{e=T
}else{e=255
}
if l!=0{b=16
}else{b=0
}
U=l12<<(uint(l15^1)%32)
V=0
if V<U{W=U
}else{W=V
}
X=l13<<(uint(l16^1)%32)
Y=0
if Y<X{Z=X
}else{Z=Y
}
aa=l11<<2
g=int32(256)<<(uint(l14-8)%32)-1
n=l3
o=l4
p=l8
q=l9
h=d
for{if h!=W{ab=l2+h<<(uint(l15)%32)*l5
ac=0
r=q
s=ac
c=ac
t=p
for{if c==Z{break
}
if l16!=0{ad=s+ab
aN=int32(*_u8(a,uint32(ad)))
u=1
aO=int32(*_u8(a,uint32(ad+u)))
v=int32(uint32(aN+aO+u)>>(uint(u)%32))
}else{aP=int32(*_u8(a,uint32(c+ab)))
v=aP
}
if I!=0{ae=n+c
aQ= *_i32(a,uint32(t))
af=int32(*_u8(a,uint32(ae)))
w=(R*af+v*Q)>>6+P
if w<g{ag=w
}else{ag=g
}
ah=0
if ah<=w{ai=ag
}else{ai=ah
}
aR= *_i32(a,uint32(l1+1024+ai<<2))
aS= *_i32(a,uint32(l0)+292)
x=int32(int64(aQ*aR)+int64(k))>>(uint(aS)%32)+af
if x<e{aj=x
}else{aj=e
}
if x<b{ak=b
}else{ak=aj
}
*_u8(a,uint32(ae))=uint8(ak)
}else{}
if base.B2i32(j<aF)|base.B2i32(J!=j)!=0{al=o+c
aT= *_i32(a,uint32(r))
am=int32(*_u8(a,uint32(al)))
y=(O*am+v*N)>>6+S
if y<g{an=y
}else{an=g
}
ao=0
if ao<=y{ap=an
}else{ap=ao
}
aU= *_i32(a,uint32(l1+2048+ap<<2))
aV= *_i32(a,uint32(l0)+292)
z=int32(int64(aT*aU)+int64(k))>>(uint(aV)%32)+am
if z<e{aq=z
}else{aq=e
}
if z<b{ar=b
}else{ar=aq
}
*_u8(a,uint32(al))=uint8(ar)
}else{}
as=4
r=r+as
s=s+2
c=c+1
t=t+as
continue
break
}
n=n+l6
o=o+l6
p=p+aa
q=q+aa
h=h+1
continue
}
break
break
}
if aM<=0{}else{if l!=0{A=235
}else{A=255
}
B=0
at=l12<<1
if B<at{au=at
}else{au=B
}
av=l13<<1
aw=0
if aw<av{ax=av
}else{ax=aw
}
C=l2
D=l7
E=B
for{if au==E{break
}
F=D
G=ax
i=C
for{if G!=0{aW= *_i32(a,uint32(F))
ay=int32(*_u8(a,uint32(i)))
aX= *_i32(a,uint32(l1+ay<<2))
aY= *_i32(a,uint32(l0)+292)
H=int32(int64(aW*aX)+int64(k))>>(uint(aY)%32)+ay
if H<A{az=H
}else{az=A
}
if H<b{aA=b
}else{aA=az
}
*_u8(a,uint32(i))=uint8(aA)
aB=1
F=F+4
G=G-aB
i=i+aB
continue
}
break
break
}
C=C+l5
D=D+l10<<2
E=E+1
continue
break
}
}
return
}
func Fn29048(m*base.Module,l0 int32){a:=m.M
var K,aw,ax,ay,az,aA,aB,aC,L,c,aD,aE,s,aF,aG,N int32
var aH,t,O,P,aI,Q,R,u,S,T,aJ,U,d,aK,aL,aM int32
var g,aN,aO,aP,V,e,aQ,aR,aS,aT,W,X,Y,v,Z,h int32
var aU,aV,aW,aX,aa,aY,aZ,w,a0,a1,a2,ab,ac,ad,a3,a4 int32
var ae,af,ag,x,y,a5,f,i,j,k,z,A,ah,ai,a6,a7 int32
var a8,aj,B,l,a9,ba,bb,ak,bc,al,bd,be,bf,bg,bh,C int32
var bi,am,bj,an,D,b,n,o,ao,ap,E,F,G,bk,H,p int32
var I,J,aq,q,r,ar,bl,bm,bn,as,at,au,bo,bp,av,bq int32
var br,bs int32
K=0
aw= *_i32(a,uint32(l0)+uint32(_consts[98]))
ax= *_i32(a,uint32(l0)+uint32(_consts[99]))
ay=int32(*_u8(a,uint32(l0)+uint32(_consts[100])))
az= *_i32(a,uint32(l0)+uint32(_consts[101]))
m.T0[az].(func(*base.Module,int32,int32,int32,int32))(m,l0+244212,aw,ax,ay)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(l0)+uint32(_consts[102]))
if aB==1{goto b
}
aC=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
if aC==1{goto b
}
L=1
c= *_i32(a,uint32(l0)+uint32(_consts[106]))
aD=int32(*_u8(a,uint32(c)+28))
aE=int32(*_u8(a,uint32(aD)+uint32(_consts[107])))
s=L<<(uint(aE)%32)
aF= *_i32(a,uint32(c)+100)
aG= *_i32(a,uint32(c)+96)
N=s>>(uint(aF+aG)%32)
aH=int32(*_u8(a,uint32(c)+77))
if aH!=0{goto f
}
t=3
g:O=int32(int64(N*(t-1))+int64(s))
P= *_i32(a,uint32(l0)+uint32(_consts[108]))
aI= *_i32(a,uint32(l0)+uint32(_consts[109]))
if P!=0{goto h
}
Q=aI
i:R= -1
u= *_i32(a,uint32(c)+36)
S=int32(int64(R<<(uint(u)%32))^int64(R))
T= *_i32(a,uint32(l0)+uint32(_consts[110]))
aJ= *_i32(a,uint32(l0)+uint32(_consts[111]))
if T!=0{goto j
}
U=aJ
k:d=(Q+S)>>(uint(u)%32)*((U+S)>>(uint(u)%32))
if int64(uint64(base.I64_extend_i32_u(O)*base.I64_extend_i32_u(d))>>32)!=0{goto l
}
m:aM= *_i32(a,uint32(l0)+uint32(_consts[112]))
Fn26114(m,aM)
a=m.M
g=0
*_i32(a,uint32(l0)+uint32(_consts[112]))=g
aN= *_i32(a,uint32(l0)+uint32(_consts[113]))
Fn26114(m,aN)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[113]))=g
aO= *_i32(a,uint32(l0)+uint32(_consts[114]))
Fn26114(m,aO)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[114]))=g
aP= *_i32(a,uint32(l0)+uint32(_consts[115]))
Fn26114(m,aP)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[115]))=g
V=Fn26111(m,8,d*36)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[112]))=V
e=d*O
if V==0{goto n
}
o:if 1073741824<=uint32(e){goto p
}
q:W=e<<2
X=0
Y=35
if uint64(2147418112-base.I64_extend_i32_u(Y))<uint64(base.I64_extend_i32_u(W)){h=X
goto c
}
v=Fn38022(m,W+Y)
a=m.M
if v==0{h=X
goto c
}
Z=(v+35)& -32
*_i32(a,uint32(Z-4))=v
h=Z
c: *_i32(a,uint32(l0)+uint32(_consts[113]))=h
if h==0{goto r
}
s:if e<0{goto t
}
u:aa=Fn26111(m,8,int32(uint32(e)>>3)&268435455)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[114]))=aa
if aa==0{goto v
}
w:w=Fn26111(m,8,int32(uint32(e)>>4))
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[115]))=w
if w==0{goto x
}
ab=w
y:ac=0
if ac<d{goto z
}
ad=ac
A:a3= *_i32(a,uint32(l0)+uint32(_consts[114]))
a4= *_i32(a,uint32(l0)+uint32(_consts[113]))
ae=a3
af=ab
ag=a4
x=K
y=K
B:if y!=ad{goto C
}
b:ai= *_i32(a,uint32(l0)+uint32(_consts[103]))
if ai!=0{goto D
}
E: *_i32(a,uint32(l0)+uint32(_consts[103]))=0
a7= *_i32(a,uint32(l0)+uint32(_consts[104]))
if a7!=0{goto F
}
G:bc= *_i32(a,uint32(l0)+uint32(_consts[106]))
al=l0+239092
bd= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn27543(m,bc,al,bd)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(l0)+uint32(_consts[104]))
if bf!=0{goto H
}
I:au=0
J:if au!=0{goto K
}
L:av=Fn27545(m,l0,6,al)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[117]))=av
if av==0{goto M
}
d:return
a:return
f:t=L
goto g
h:Q=(P+7)>>2& -2
goto i
j:U=(T+7)>>2& -2
goto k
l:aK= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,aK,1,8527233,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto m
n:aQ= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,aQ,2,8907760,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto o
p:aS= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,aS,1,8527233,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto q
r:aU= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,aU,2,8867221,0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto s
t:aW= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,aW,1,8527233,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto u
v:aY= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,aY,2,8602241,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto w
x:a0= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,a0,2,8425330,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(l0)+uint32(_consts[115]))
ab=a2
goto y
z:ad=d
goto A
C:a5= *_i32(a,uint32(l0)+uint32(_consts[112]))
f=0
i=ae
j=af
k=ag
N:if f==t<<2{goto O
}
z=f+(a5+x)
*_i32(a,uint32(z))=k
*_i32(a,uint32(z+24))=j
*_i32(a,uint32(z+12))=i
if f!=0{goto P
}
A=s
Q:ah=base.I32_div_s(A,int32(16))
f=f+4
i=i+ah<<1
j=j+ah
k=k+A<<2
goto N
O:ae=i
af=j
ag=k
x=x+36
y=y+1
goto B
P:A=N
goto Q
D:a6= *_i32(a,uint32(ai-4))
Fn38023(m,a6)
a=m.M
goto E
F:a8=base.I32_div_u_s(int32(2147418101),int32(1))
if uint32(a8)<524308{goto e
}
aj=524308
B=Fn26112(m,aj)
a=m.M
if B==0{goto e
}
base.MemoryFill(m,B,int32(0),aj)
l=B
R: *_i32(a,uint32(l0)+uint32(_consts[103]))=l
if l!=0{goto S
}
a9= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,a9,2,9107909,0)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(l0)+uint32(_consts[103]))
ak=bb
T: *_i32(a,uint32(l0)+uint32(_consts[118]))=ak
goto G
e:l=0
goto R
S:ak=l
goto T
H:bg= *_i32(a,uint32(l0)+uint32(_consts[102]))
if bg!=1{goto U
}
C=0
V:bi= *_i32(a,uint32(l0)+uint32(_consts[106]))
am=int32(*_u8(a,uint32(bi)+28))
bj= *_i32(a,uint32(l0)+uint32(_consts[119]))
Fn26114(m,bj)
a=m.M
if am==15{goto W
}
an=341
X:if C!=0{goto Y
}
D=1
Z:b=Fn26113(m,D,100)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[119]))=b
if b==0{goto aa
}
if C!=0{goto ab
}
bn=6
*_u8(a,uint32(b))=uint8(bn)
as=b
ac:at=100
*_i32(a,uint32(l0)+uint32(_consts[120]))=as+D*at-at
goto I
U:bh=int32(*_u8(a,uint32(l0)+uint32(_consts[105])))
C=base.B2i32(bh!=1)
goto V
W:an=1365
goto X
Y:D=an
goto Z
aa:au= -1
goto J
ab:if am==15{goto ad
}
n=256
ae:o=0
af:if o==n*100{goto ag
}
bm=0
*_u8(a,uint32(o+b))=uint8(bm)
o=o+100
goto af
ad:n=1024
goto ae
ag:ao=b
ap=n
E=n
F=1
ah:G=int32(uint32(ap)>>2)
if G==0{bl= *_i32(a,uint32(l0)+uint32(_consts[119]))
as=bl
goto ac
}
bk=int32(*_u8(a,uint32(F)+uint32(_consts[121])))
H=ao
p=E
I=E*100+4
J=0
ai:if G==J{goto aj
}
aq= *_i32(a,uint32(l0)+uint32(_consts[119]))
*_u8(a,uint32(aq+p*100))=uint8(bk)
q=0
r=H
ak:if q==16{goto al
}
*_i32(a,uint32(q+(aq+I)))=r
q=q+4
r=r+100
goto ak
aj:ao=H
ap=G
E=p
F=F+1
goto ah
al:ar=1
H=r
p=p+ar
I=I+100
J=J+ar
goto ai
K:bo= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,bo,2,8967464,0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto L
M:br= *_i32(a,uint32(l0)+uint32(_consts[116]))
Fn26098(m,br,2,9180508,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto d
goto d
}
func Fn29745(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var d2,d,d3,e,d4,a4,d5,d6,P,a5,a6,a7,d7,a8,Q,a9 int32
var d8,d9,R,ea,ba,eb,bb,bc,ec,bd,ed,ee,ef,eg,eh,ei int32
var ej,u,n,ek,S,be,T,el,U,o,v,V,w,z,W,X int32
var A,Y,Z,aa,ab,ac,bf,bg,bh,bi,em,x,B,en,eo,ad int32
var bj,bk,ae,bl,ep,bm,eq,bn,y,C,p,er,bo,D,es,af int32
var et,ag,bp,ah,l,E,ai,aj,bq,F,br,bs,bt,bu,eu,ev int32
var G,ak,bv,bw,H,al,bx,am,an,ao,by,ap,aq,ar,bz,bA int32
var bB,bC,ew,ex,I,as,bD,bE,at,au,av,bF,bG,bH,ey,ez int32
var b,c,q,r,eA,bI,eB,eC,eD,eE,bJ,eF,bK,bL,bM,eG int32
var bN,bO,eH,eI,bP,eJ,bQ,bR,bS,eK,eL,bT,aw,bU,bV,bW int32
var bX,eM,eN,bY,bZ,eO,b0,eP,eQ,b1,b2,b3,eR,eS,b4,b5 int32
var eT,eU,b6,eV,b7,ax,eW,eX,b8,b9,ca,ay,eY,eZ,cb,cc int32
var e0,cd,e1,e2,e3,e4,ce,cf,cg,e5,e6,e7,e8,ch,ci,e9 int32
var fa,cj,fb,ck,az,fc,fd,cl,cm,cn,aA,fe,ff,co,cp,fg int32
var cq,aB,cr,fh,cs,ct,cu,aC,cv,fi,cw,cx,cy,cz,cA,cB int32
var cC,cD,fj,cE,cF,cG,cH,cI,aD,cJ,cK,cL,aE,fk,fl,cM int32
var cN,cO,aF,cP,aG,fm,fn,cQ,cR,fo,fp,aH,cS,cT,fq,cU int32
var cV,cW,cX,aI,cY,fr,cZ,c0,c1,c2,c3,c4,c5,c6,c7,fs int32
var c8,ft,c9,fu,fv,da,fw,fx,db,fy,fz,dc,fA,fB,fC,fD int32
var dd,fE,fF,de,fG,fH,fI,fJ,fK,f,g,fL,fM,fN,df,i int32
var fO,fP,fQ,fR,dg,fS,dh,di,dj,dk,fT,fU,fV,dl,h,dm int32
var dn,fW,fX,fY,fZ,f0,f1 int32
var aJ,aK,do,aL,f2,f3,f4,f5,f6,f7,dp,f8,f9,ga,dq,gb int64
var gc,gd,dr,ge,gf,gg,gh,gi,gj,gk,gl,gm,gn,gp,gq,gr int64
var aM,gs,ds,dt,du,aN,dv,dw,dx,gt,gu,dy,dz,gv,dA,gw int64
var aO,aP float64
var aQ,aR,aS,dB,dC,dD,aT,aU,dE,dF,dG,dH,dI,dJ,dK,j float32
var aV,J,dL,dM,dN,s,dO,dP,aW,dQ,aX,aY,dR,K,k,aZ float32
var L,dS,dT,dU,t,dV,dW,a0,dX,a1,a2,dY,N,gx,gy,a3 float32
var gz,gA,gB,O,gC,gD,dZ,d0,d1,gE,gF,gG float32
_=er
d2=m.G0
d=d2-112
m.G0=d
d3= *_i32(a,uint32(l6)+128)
if d3!=0{goto s
}
e= *_i32(a,uint32(l6)+4)
d4= *_i32(a,uint32(e)+uint32(_consts[122]))
a4= *_i32(a,uint32(d4))
d5=int32(*_u8(a,uint32(a4)+155))
if d5&128==0{goto t
}
P=0
u:a5=e+224
a6= *_i32(a,uint32(l6))
a7=0
*_i32(a,uint32(d))=a7
if P==a7{goto f
}
Fn26779(m,a6+243744,a5,l0,l3,l2,l5)
a=m.M
d7=m.ExcPending
if d7!=0{goto g
}
a8=0
Q=2
a9=l5<<(uint(Q)%32)
d8= *_i32(a,uint32(a9)+uint32(_consts[126]))
d9= *_i32(a,uint32(a9)+uint32(_consts[127]))
R=e+l0*72
ea= *_i32(a,uint32(R))
ba=int32(*_u8(a,uint32(l4)+uint32(_consts[128])))
eb= *_i32(a,uint32(R)+24)
bb= *_i32(a,uint32(R)+40)
bc=e+l0*1336
ec= *_i32(a,uint32(bc+252))
bd= *_i32(a,uint32(bc+268))
Fn27598(m,e,d8,d9,ea+(l2*ba+l3)<<3,ba,eb+(bb*l2+l3)<<(uint(Q)%32),bb,ec+(bd*l2+l3)<<(uint(Q)%32),bd,l0,l4,l3,l2,a8,a8)
a=m.M
ed=int32(*_u8(a,uint32(e)+uint32(_consts[129])))
if ed!=1{goto f
}
ee= *_i32(a,uint32(e)+uint32(_consts[122]))
ef= *_i32(a,uint32(ee))
eg=int32(*_u16(a,uint32(ef)+155))
eh= *_i32(a,uint32(e+eg&7<<2)+uint32(_consts[130]))
if eh!=0{goto c
}
ei=int32(*_u8(a,uint32(l5)+uint32(_consts[131])))
if ei!=l4{goto c
}
if l5!=1{goto c
}
ej= *_i32(a,uint32(e)+uint32(_consts[132]))
if ej!=8{goto c
}
u=0
n=d+48
base.MemoryFill(m,n,u,int32(56))
ek= *_i32(a,uint32(e))
S=int32(*_u8(a,uint32(l4)+uint32(_consts[133])))
be=3
T=8
el=m.G0
U=16
o=el-U
m.G0=o
v=4
V=ek+l2*S<<(uint(be)%32)+l3<<(uint(be)%32)
w=2
z=u
aJ=0
aO=float64(0)
aQ=float32(0)
W=u
X=u
v:if W<T{goto w
}
bg=64
aU=base.F32_div(base.F32_convert_i32_s(X),base.F32_convert_i32_s(bg))
*_f32(a,uint32(n))=aU
dE=base.F32_mul(base.F32_neg(aU),aU)
dF=base.F32_add(dE,base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(aJ),base.F64_convert_i32_s(bg))))
dG=float32(0)
if base.F32_gt(dF,dG)!=0{goto x
}
dH=dG
y: *_f32(a,uint32(n)+4)=dH
bh=n+w<<2
*_f32(a,uint32(bh+4))=base.F32_div(aQ,base.F32_convert_i32_s(z))
dI=base.F32_add(dE,base.F32_demote_f64(base.F64_div(aO,base.F64_convert_i32_s(z))))
dJ=float32(0)
if base.F32_gt(dI,dJ)!=0{goto z
}
dK=dJ
A: *_f32(a,uint32(bh))=dK
m.G0=o+16
bi=n+(w+2)<<2
em= *_i32(a,uint32(e)+uint32(_consts[134]))
j=base.F32_convert_i32_u(em)
aV=float32(0)
x=base.I32_reinterpret_f32(j)
if x<=1054086095{goto B
}
if uint32(x)<=2139095039{goto k
}
K=j
h: *_f32(a,uint32(bi))=K
en= *_i32(a,uint32(e)+uint32(_consts[135]))
eo= *_i32(a,uint32(e)+uint32(_consts[132]))
switch eo-8{case 0:ad=25073424
goto i
default:bm=65535
case 2:goto C
case 4:goto D
}
E:eq= *_i32(a,uint32(e)+uint32(_consts[132]))
bn=base.I32_extend16_s(bm)>>(uint(eq-8)%32)
k=base.F32_mul(base.F32_convert_i32_u(bn*bn),float32(0.00390625))
aZ=float32(0)
y=base.I32_reinterpret_f32(k)
if y<=1054086095{goto F
}
if uint32(y)<=2139095039{goto l
}
N=k
j: *_f32(a,uint32(bi+4))=N
p=u
G:if p==56{goto H
}
bH=d+48+p
gE= *_f32(a,uint32(bH))
gF= *_f32(a,uint32(p)+uint32(_consts[136]))
gG= *_f32(a,uint32(p)+uint32(_consts[137]))
*_f32(a,uint32(bH))=base.F32_div(base.F32_sub(gE,gF),gG)
p=p+4
goto G
e:m.G0=d+112
return
s: *_i32(a,uint32(l6)+132)=1
goto e
t:d6=int32(*_i8(a,uint32(a4)+16))
P=base.B2i32(d6<=0)
goto u
f:b=l3+l6+8
c=l2+l6+40
q=d+48
r=0
switch l5{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
default:}
cG=1
cH=l5<<2
cI= *_i32(a,uint32(cH)+uint32(_consts[138]))
if cI<=cG{goto M
}
aD=cI
N:cJ= *_i32(a,uint32(cH)+uint32(_consts[139]))
cK=0
cL=cK
aE=cK
O:fk=int32(*_u8(a,uint32(b+aE)))
fl=int32(*_i8(a,uint32(int32(uint32(fk)>>3))+uint32(_consts[123])))
cM=cL+fl
cN=aE+1
if aD!=cN{cL=cM
aE=cN
goto O
}
cO=1
if cJ<=cO{goto P
}
aF=cJ
Q:cP=cM
aG=0
R:fm=int32(*_u8(a,uint32(c+aG)))
fn=int32(*_i8(a,uint32(int32(uint32(fm)>>3))+uint32(_consts[123])))
cQ=cP+fn
cR=aG+1
if aF!=cR{cP=cQ
aG=cR
goto R
}
fo=int32(*_i8(a,uint32(cQ)+uint32(_consts[124])))
*_i32(a,uint32(q)+4)=fo
if l0==0{goto S
}
c8=0
switch l5-4{case 0:goto T
case 1:goto U
case 2:goto V
case 3:goto W
case 4:goto X
case 5:goto Y
case 6:goto Z
case 7:goto aa
case 8:goto ab
case 9:goto ac
case 10:goto ad
case 11:goto ae
case 12:goto af
case 13:goto ag
case 14:goto ah
default:f=c8
g=c8
}
a:fL=int32(*_u8(a,uint32(l4)+uint32(_consts[140])))
fM=int32(*_u8(a,uint32(l5)+uint32(_consts[131])))
fN=int32(*_u8(a,uint32(fM)+uint32(_consts[140])))
if uint32(fN)<uint32(fL){goto ai
}
df=7
aj:i=f+g+df
b: *_i32(a,uint32(q))=i
fO=int32(*_u8(a,uint32(l6)+136))
gm= *_i64(a,uint32(l6)+120)
gn= *_i64(a,uint32(l6)+112)
Fn29747(m,a6,e,l0,l1,l2,l3,l4,l5,d+48,fO,gm-gn,d)
a=m.M
fP=m.ExcPending
if fP!=0{goto g
}
if l0!=0{goto m
}
fQ= *_i32(a,uint32(e)+uint32(_consts[141]))
if fQ==0{goto m
}
Fn26367(m,a5,l2,l3,l5,l4)
a=m.M
fR=m.ExcPending
if fR!=0{goto g
}
m:dg=e+l0*72
fS= *_i32(a,uint32(dg)+20)
dh=int32(*_u8(a,uint32(fS+l1)))
di=l5<<2
dj= *_i32(a,uint32(di)+uint32(_consts[138]))
if dj!=0{goto ak
}
al:dk= *_i32(a,uint32(di)+uint32(_consts[139]))
if dk!=0{goto am
}
an:gp= *_i64(a,uint32(d)+8)
gq=int64(*_i32(a,uint32(e)+uint32(_consts[142])))
gr=int64(*_i32(a,uint32(d)))
aM=gp<<7+(gq*gr+256)>>9
if P!=0{goto ao
}
gs= *_i64(a,uint32(d)+24)
ds=gs<<7
if aM<ds{goto ap
}
dt=ds
aq:fT=int32(*_u8(a,uint32(d)+32))
fU= *_i32(a,uint32(dg)+16)
fV=int32(*_u16(a,uint32(fU+l1<<1)))
du=dt
dl=fT&base.B2i32(fV==0)
ar: *_u8(a,uint32(d)+32)=uint8(dl)
h=l6+72
dm= *_i32(a,uint32(h))
if dm!=2147483647{goto as
}
at:fW=0
*_u8(a,uint32(h)+32)=uint8(fW)
aN=9223372036854775807
*_i64(a,uint32(h)+24)=aN
*_i64(a,uint32(h)+16)=aN
*_i64(a,uint32(h)+8)=aN
*_i64(a,uint32(h))=2147483647
au:gv= *_i64(a,uint32(l6)+112)
dA=gv+du
*_i64(a,uint32(l6)+112)=dA
gw= *_i64(a,uint32(l6)+120)
if dA<=gw{goto e
}
*_i32(a,uint32(l6)+128)=1
goto e
g:return
c:ey=int32(*_u8(a,uint32(e)+uint32(_consts[143])))
if ey!=1{goto f
}
ez=0
*_u8(a,uint32(l6)+104)=uint8(ez)
aL=9223372036854775807
*_i64(a,uint32(l6)+96)=aL
*_i64(a,uint32(l6)+88)=aL
*_i64(a,uint32(l6)+80)=aL
*_i64(a,uint32(l6)+72)=2147483647
*_i32(a,uint32(l6)+128)=1
goto e
w:A=n+w<<2
Y=w
Z=z
aK=aJ
aP=aO
aR=aQ
aa=X
ab=0
ac=V
av:if T<=ab{goto aw
}
Fn29718(m,ac,S,v,v,o+12,o)
a=m.M
bf= *_i32(a,uint32(o)+12)
aS=base.F32_div(base.F32_convert_i32_s(bf),base.F32_convert_i32_s(U))
*_f32(a,uint32(A))=aS
do= *_i64(a,uint32(o))
dB=base.F32_mul(aS,aS)
dC=base.F32_sub(base.F32_demote_f64(base.F64_div(base.F64_convert_i64_s(do),base.F64_convert_i32_s(U))),dB)
dD=float32(0)
if base.F32_gt(dC,dD)!=0{goto ax
}
aT=dD
ay: *_f32(a,uint32(A+4))=aT
A=A+8
Y=Y+2
Z=Z+1
aK=aK+do
aP=base.F64_add(aP,base.F64_promote_f32(dB))
aR=base.F32_add(aR,aT)
aa=aa+bf
ab=v+ab
ac=ac+T
goto av
aw:V=V+S*v<<1
w=Y
z=Z
aJ=aK
aO=aP
aQ=aR
W=v+W
X=aa
goto v
ax:aT=base.F32_sqrt(dC)
goto ay
x:dH=base.F32_sqrt(dF)
goto y
z:dK=base.F32_sqrt(dI)
goto A
n:K=dR
goto h
o:aW=base.F32_div(s,base.F32_add(s,float32(2)))
dQ=base.F32_mul(s,base.F32_mul(s,float32(0.5)))
aX=base.F32_mul(aW,aW)
aY=base.F32_mul(aX,aX)
dR=base.F32_add(base.F32_mul(dO,float32(0.6931381)),base.F32_add(s,base.F32_sub(base.F32_add(base.F32_mul(aW,base.F32_add(dQ,base.F32_add(base.F32_mul(aX,base.F32_add(base.F32_mul(aY,float32(0.28498787)),float32(0.6666666))),base.F32_mul(aY,base.F32_add(base.F32_mul(aY,float32(0.24279079)),float32(0.40000972)))))),dP),dQ)))
goto n
k:J=base.F32_add(j,float32(1))
B=base.I32_reinterpret_f32(J)+4913933
if uint32(B)<=1275068415{goto az
}
dM=aV
aA:dN=base.F32_convert_i32_s(int32(uint32(B)>>23)-127)
s=base.F32_add(base.F32_reinterpret_i32(B&8388607+1060439283),float32(-1))
dO=dN
dP=base.F32_add(base.F32_mul(dN,float32(9.058001e-06)),dM)
goto o
B:if 3212836864<=uint32(x){goto aB
}
if uint32(x<<1)<1728053248{goto aC
}
if 3197498906<=uint32(x){goto k
}
s=j
dO=aV
dP=aV
goto o
aB:if base.F32_eq(j,float32(-1))!=0{dR=math.Float32frombits(uint32(0xff800000))
goto n
}
K=base.F32_div(base.F32_sub(j,j),float32(0))
goto h
aC:K=j
goto h
az:if 1082130431<uint32(B){goto aD
}
dL=base.F32_sub(j,base.F32_add(J,float32(-1)))
aE:dM=base.F32_div(dL,J)
goto aA
aD:dL=base.F32_add(base.F32_sub(j,J),float32(1))
goto aE
i:bj=en+0
bk=0
if bk<bj{goto aF
}
ae=bk
aG:if 255<=ae{goto aH
}
bl=ae
aI:ep=int32(*_u16(a,uint32(ad+bl<<1)))
bm=ep
goto E
D:ad=25074448
goto i
C:ad=25073936
goto i
aF:ae=bj
goto aG
aH:bl=255
goto aI
p:N=dY
goto j
q:a0=base.F32_div(t,base.F32_add(t,float32(2)))
dX=base.F32_mul(t,base.F32_mul(t,float32(0.5)))
a1=base.F32_mul(a0,a0)
a2=base.F32_mul(a1,a1)
dY=base.F32_add(base.F32_mul(dV,float32(0.6931381)),base.F32_add(t,base.F32_sub(base.F32_add(base.F32_mul(a0,base.F32_add(dX,base.F32_add(base.F32_mul(a1,base.F32_add(base.F32_mul(a2,float32(0.28498787)),float32(0.6666666))),base.F32_mul(a2,base.F32_add(base.F32_mul(a2,float32(0.24279079)),float32(0.40000972)))))),dW),dX)))
goto p
l:L=base.F32_add(k,float32(1))
C=base.I32_reinterpret_f32(L)+4913933
if uint32(C)<=1275068415{goto aJ
}
dT=aZ
aK:dU=base.F32_convert_i32_s(int32(uint32(C)>>23)-127)
t=base.F32_add(base.F32_reinterpret_i32(C&8388607+1060439283),float32(-1))
dV=dU
dW=base.F32_add(base.F32_mul(dU,float32(9.058001e-06)),dT)
goto q
F:if 3212836864<=uint32(y){goto aL
}
if uint32(y<<1)<1728053248{goto aM
}
if 3197498906<=uint32(y){goto l
}
t=k
dV=aZ
dW=aZ
goto q
aL:if base.F32_eq(k,float32(-1))!=0{dY=math.Float32frombits(uint32(0xff800000))
goto p
}
N=base.F32_div(base.F32_sub(k,k),float32(0))
goto j
aM:N=k
goto j
aJ:if 1082130431<uint32(C){goto aN
}
dS=base.F32_sub(k,base.F32_add(L,float32(-1)))
aO:dT=base.F32_div(dS,L)
goto aK
aN:dS=base.F32_add(base.F32_sub(k,L),float32(1))
goto aO
H:er=25618436
bo=d+44
D=0
es=m.G0
af=es-1024
m.G0=af
et= *(*int32)(unsafe.Add(a,_consts[144]))
ag= *(*int32)(unsafe.Add(a,_consts[145]))
if D<ag{goto aP
}
bp=D
aQ:ah=d+48
l=et
E=D
ai=D
aR:if E==bp{goto aS
}
ap=0
aq=E<<2
ar= *_i32(a,uint32(aq)+uint32(_consts[146]))
if ap<ar{goto aT
}
bz=ap
aU:bA=0
if bA<l{goto aV
}
bB=bA
aW:bC=af+ai<<9
ew= *_i32(a,uint32(aq)+uint32(_consts[147]))
ex= *_i32(a,uint32(aq)+uint32(_consts[148]))
I=ap
as=ex
aX:if I==bz{goto aY
}
bE=I<<2
gB= *_f32(a,uint32(ew+bE))
at=bB
au=ah
O=gB
av=as
aZ:if at!=0{goto a0
}
dZ=float32(0)
if base.F32_gt(O,dZ)!=0{goto a1
}
d0=dZ
a2: *_f32(a,uint32(bC+bE))=d0
I=I+1
as=as+l<<2
goto aX
a3:d1= *_f32(a,uint32(d)+44)
if base.F32_le(d1,float32(-0.405465))==0{goto a4
}
bG=2
a5: *_u8(a,uint32(e)+uint32(_consts[143]))=uint8(bG)
goto c
aP:bp=ag
goto aQ
aS:aj=0
if aj<l{goto a6
}
bq=aj
a7:F= *(*int32)(unsafe.Add(a,_consts[149]))
br=0
if br<F{goto a8
}
bs=br
a9:bt=2
bu=ag<<(uint(bt)%32)
eu= *_i32(a,uint32(bu)+uint32(_consts[147]))
ev= *_i32(a,uint32(bu)+uint32(_consts[148]))
G=aj
ak=ev
ba:if G==bs{goto bb
}
bx=G<<2
gy= *_f32(a,uint32(eu+bx))
am=bq
an=ah
a3=gy
ao=ak
bc:if am!=0{goto bd
}
*_f32(a,uint32(bo+bx))=a3
G=G+1
ak=ak+l<<(uint(bt)%32)
goto ba
a6:bq=l
goto a7
a8:bs=F
goto a9
bb:bv=0
if bv<F{goto be
}
bw=bv
bf:H=bo
al=bw
bg:if al!=0{goto bh
}
m.G0=af+1024
goto a3
be:bw=F
goto bf
bh:gx= *_f32(a,uint32(H))
*_f32(a,uint32(H))=base.F32_mul(base.F32_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_add(base.F64_promote_f32(base.F32_mul(gx,float32(512))),float64(0.5)))),float32(0.001953125))
H=H+4
al=al-1
goto bg
bd:gz= *_f32(a,uint32(ao))
gA= *_f32(a,uint32(an))
by=4
am=am-1
an=an+by
a3=base.F32_add(base.F32_mul(gz,gA),a3)
ao=ao+by
goto bc
aT:bz=ar
goto aU
aV:bB=l
goto aW
aY:bD=1
ah=bC
l=ar
E=E+bD
ai=ai^bD
goto aR
a0:gC= *_f32(a,uint32(av))
gD= *_f32(a,uint32(au))
bF=4
at=at-1
au=au+bF
O=base.F32_add(base.F32_mul(gC,gD),O)
av=av+bF
goto aZ
a1:d0=O
goto a2
a4:if base.F32_gt(d1,float32(0.405465))==0{goto c
}
bG=1
goto a5
d:i=0
goto b
L:ck=r
az=r
bi:fc=int32(*_u8(a,uint32(b+az)))
fd=int32(*_i8(a,uint32(int32(uint32(fc)>>3))+uint32(_consts[123])))
cl=ck+fd
cm=az+1
if cm!=8{ck=cl
az=cm
goto bi
}
cn=cl
aA=0
bj:fe=int32(*_u8(a,uint32(c+aA)))
ff=int32(*_i8(a,uint32(int32(uint32(fe)>>3))+uint32(_consts[123])))
co=cn+ff
cp=aA+1
if cp!=8{cn=co
aA=cp
goto bj
}
fg=int32(*_i8(a,uint32(co)+uint32(_consts[124])))
*_i32(a,uint32(q)+4)=fg
if l0==0{goto bk
}
f2= *_i64(a,uint32(b))
cE=10
if uint32((l4-cE)&255)<6{goto bl
}
cF=7
bm:f3= *_i64(a,uint32(c))
i=base.B2i32(f2!=0)+cF+base.B2i32(f3!=0)
goto b
K:b7=r
ax=r
bn:eW=int32(*_u8(a,uint32(b+ax)))
eX=int32(*_i8(a,uint32(int32(uint32(eW)>>3))+uint32(_consts[123])))
b8=b7+eX
b9=ax+1
if b9!=4{b7=b8
ax=b9
goto bn
}
ca=b8
ay=0
bo:eY=int32(*_u8(a,uint32(c+ay)))
eZ=int32(*_i8(a,uint32(int32(uint32(eY)>>3))+uint32(_consts[123])))
cb=ca+eZ
cc=ay+1
if cc!=4{ca=cb
ay=cc
goto bo
}
e0=int32(*_i8(a,uint32(cb)+uint32(_consts[124])))
*_i32(a,uint32(q)+4)=e0
if l0==0{goto bp
}
fa= *_i32(a,uint32(b))
if int32(1)<<(uint(l4)%32)&3211136!=0{goto bq
}
cj=7
br:fb= *_i32(a,uint32(c))
i=base.B2i32(fa!=0)+cj+base.B2i32(fb!=0)
goto b
J:bQ=r
bR=1
bS=r
bs:eK=int32(*_u8(a,uint32(b+bS)))
eL=int32(*_i8(a,uint32(int32(uint32(eK)>>3))+uint32(_consts[123])))
bT=bQ+eL
aw=1
bU=0
if bR&aw!=0{bQ=bT
bR=bU
bS=aw
goto bs
}
bV=bT
bW=bU
bX=aw
bt:eM=int32(*_u8(a,uint32(c+bW)))
eN=int32(*_i8(a,uint32(int32(uint32(eM)>>3))+uint32(_consts[123])))
bY=bV+eN
bZ=1
if bX&bZ!=0{bV=bY
bW=bZ
bX=0
goto bt
}
eO=int32(*_i8(a,uint32(bY)+uint32(_consts[124])))
*_i32(a,uint32(q)+4)=eO
if l0==0{goto bu
}
eU=int32(*_u16(a,uint32(b)))
if int32(1)<<(uint(l4)%32)&3997680!=0{goto bv
}
b6=7
bw:eV=int32(*_u16(a,uint32(c)))
i=base.B2i32(eU!=0)+b6+base.B2i32(eV!=0)
goto b
I:eA=int32(*_u8(a,uint32(b)))
bI=3
eB=int32(*_i8(a,uint32(int32(uint32(eA)>>(uint(bI)%32)))+uint32(_consts[123])))
eC=int32(*_u8(a,uint32(c)))
eD=int32(*_i8(a,uint32(int32(uint32(eC)>>(uint(bI)%32)))+uint32(_consts[123])))
eE=int32(*_i8(a,uint32(eB+eD)+uint32(_consts[124])))
*_i32(a,uint32(q)+4)=eE
if l0==0{goto bx
}
eI=int32(*_u8(a,uint32(b)))
if l4!=0{goto by
}
bP=7
bz:eJ=int32(*_u8(a,uint32(c)))
i=base.B2i32(eI!=0)+bP+base.B2i32(eJ!=0)
goto b
bx:if l4==0{goto d
}
bJ=4
eF=int32(*_u8(a,uint32(b)))
bK=eF&7
if uint32(bJ)<=uint32(bK){goto bA
}
bL=bK
bB:bM=4
eG=int32(*_u8(a,uint32(c)))
bN=eG&7
if uint32(bM)<=uint32(bN){goto bC
}
bO=bN
bD:eH=int32(*_u8(a,uint32(bL*5+bO)+uint32(_consts[125])))
i=eH
goto b
bA:bL=bJ
goto bB
bC:bO=bM
goto bD
by:bP=10
goto bz
bu:if l4==3{goto d
}
b0=4
eP=int32(*_u8(a,uint32(b)+1))
eQ=int32(*_u8(a,uint32(b)))
b1=(eP|eQ)&7
if uint32(b0)<=uint32(b1){goto bE
}
b2=b1
bF:b3=4
eR=int32(*_u8(a,uint32(c)+1))
eS=int32(*_u8(a,uint32(c)))
b4=(eR|eS)&7
if uint32(b3)<=uint32(b4){goto bG
}
b5=b4
bH:eT=int32(*_u8(a,uint32(b2*5+b5)+uint32(_consts[125])))
i=eT
goto b
bE:b2=b0
goto bF
bG:b5=b3
goto bH
bv:b6=10
goto bw
bp:if l4==6{goto d
}
cd=4
e1=int32(*_u8(a,uint32(b)+3))
e2=int32(*_u8(a,uint32(b)+2))
e3=int32(*_u8(a,uint32(b)+1))
e4=int32(*_u8(a,uint32(b)))
ce=(e1|(e2|(e3|e4)))&7
if uint32(cd)<=uint32(ce){goto bI
}
cf=ce
bJ:cg=4
e5=int32(*_u8(a,uint32(c)+3))
e6=int32(*_u8(a,uint32(c)+2))
e7=int32(*_u8(a,uint32(c)+1))
e8=int32(*_u8(a,uint32(c)))
ch=(e5|(e6|(e7|e8)))&7
if uint32(cg)<=uint32(ch){goto bK
}
ci=ch
bL:e9=int32(*_u8(a,uint32(cf*5+ci)+uint32(_consts[125])))
i=e9
goto b
bI:cf=cd
goto bJ
bK:ci=cg
goto bL
bq:cj=10
goto br
bk:if l4==9{goto d
}
cq=0
aB=cq
cr=cq
bM:fh=int32(*_u8(a,uint32(b+aB)))
cs=cr|fh
ct=aB+1
if ct!=8{aB=ct
cr=cs
goto bM
}
cu=0
aC=cu
cv=cu
bN:fi=int32(*_u8(a,uint32(aC+c)))
cw=cv|fi
cx=aC+1
if cx!=8{aC=cx
cv=cw
goto bN
}
cy=4
cz=cs&7
if uint32(cy)<=uint32(cz){goto bO
}
cA=cz
bP:cB=4
cC=cw&7
if uint32(cB)<=uint32(cC){goto bQ
}
cD=cC
bR:fj=int32(*_u8(a,uint32(cA*5+cD)+uint32(_consts[125])))
i=fj
goto b
bO:cA=cy
goto bP
bQ:cD=cB
goto bR
bl:cF=cE
goto bm
M:aD=cG
goto N
P:aF=cO
goto Q
S:fp=int32(*_u8(a,uint32(l5)+uint32(_consts[131])))
if l4==fp{goto d
}
aH=b
cS=0
cT=aD
bS:fq=int32(*_u8(a,uint32(aH)))
cU=cS|fq
cV=1
cW=cT-cV
if cW!=0{aH=aH+cV
cS=cU
cT=cW
goto bS
}
cX=0
aI=c
cY=aF
bT:fr=int32(*_u8(a,uint32(aI)))
cZ=cX|fr
c0=1
c1=cY-c0
if c1!=0{cX=cZ
aI=aI+c0
cY=c1
goto bT
}
c2=4
c3=cU&7
if uint32(c2)<=uint32(c3){goto bU
}
c4=c3
bV:c5=4
c6=cZ&7
if uint32(c5)<=uint32(c6){goto bW
}
c7=c6
bX:fs=int32(*_u8(a,uint32(c4*5+c7)+uint32(_consts[125])))
i=fs
goto b
bU:c4=c2
goto bV
bW:c7=c5
goto bX
ah:fK= *_i32(a,uint32(c))
gk= *_i64(a,uint32(b)+8)
gl= *_i64(a,uint32(b))
f=base.B2i32(gk|gl!=0)
g=base.B2i32(fK!=0)
goto a
ag:fJ= *_i32(a,uint32(b))
gi= *_i64(a,uint32(c)+8)
gj= *_i64(a,uint32(c))
f=base.B2i32(fJ!=0)
g=base.B2i32(gi|gj!=0)
goto a
af:fI=int32(*_u16(a,uint32(c)))
gh= *_i64(a,uint32(b))
f=base.B2i32(gh!=0)
g=base.B2i32(fI!=0)
goto a
ae:gg= *_i64(a,uint32(c))
fH=int32(*_u16(a,uint32(b)))
f=base.B2i32(fH!=0)
g=base.B2i32(gg!=0)
goto a
ad:fF=int32(*_u8(a,uint32(c)))
de=0
fG= *_i32(a,uint32(b))
f=base.B2i32(fG!=de)
g=base.B2i32(fF!=de)
goto a
ac:fD= *_i32(a,uint32(c))
dd=0
fE=int32(*_u8(a,uint32(b)))
f=base.B2i32(fE!=dd)
g=base.B2i32(fD!=dd)
goto a
ab:gd= *_i64(a,uint32(c))
dr=0
ge= *_i64(a,uint32(b)+8)
gf= *_i64(a,uint32(b))
f=base.B2i32(ge|gf!=dr)
g=base.B2i32(gd!=dr)
goto a
aa:ga= *_i64(a,uint32(b))
dq=0
gb= *_i64(a,uint32(c)+8)
gc= *_i64(a,uint32(c))
f=base.B2i32(ga!=dq)
g=base.B2i32(gb|gc!=dq)
goto a
T:f6= *_i64(a,uint32(c)+8)
f7= *_i64(a,uint32(c))
dp=0
f8= *_i64(a,uint32(b)+8)
f9= *_i64(a,uint32(b))
f=base.B2i32(f8|f9!=dp)
g=base.B2i32(f6|f7!=dp)
goto a
Z:fC= *_i32(a,uint32(c))
f5= *_i64(a,uint32(b))
f=base.B2i32(f5!=0)
g=base.B2i32(fC!=0)
goto a
Y:f4= *_i64(a,uint32(c))
fB= *_i32(a,uint32(b))
f=base.B2i32(fB!=0)
g=base.B2i32(f4!=0)
goto a
X:fz=int32(*_u16(a,uint32(c)))
dc=0
fA= *_i32(a,uint32(b))
f=base.B2i32(fA!=dc)
g=base.B2i32(fz!=dc)
goto a
W:fx= *_i32(a,uint32(c))
db=0
fy=int32(*_u16(a,uint32(b)))
f=base.B2i32(fy!=db)
g=base.B2i32(fx!=db)
goto a
V:fv=int32(*_u8(a,uint32(c)))
da=0
fw=int32(*_u16(a,uint32(b)))
f=base.B2i32(fw!=da)
g=base.B2i32(fv!=da)
goto a
U:ft=int32(*_u16(a,uint32(c)))
c9=0
fu=int32(*_u8(a,uint32(b)))
f=base.B2i32(fu!=c9)
g=base.B2i32(ft!=c9)
goto a
ai:df=10
goto aj
ak:base.MemoryFill(m,b,dh,dj)
goto al
am:base.MemoryFill(m,c,dh,dk)
goto an
ao:du=aM
dl=0
goto ar
ap:dt=aM
goto aq
bY:dv=2147483647
dw=base.I64_extend_i32_s(dn)+base.I64_extend_i32_s(dm)
if dv<=dw{goto bZ
}
dx=dw
b0: *_u32(a,uint32(h))=uint32(dx)
fX= *_i32(a,uint32(h)+4)
if fX==0{goto b1
}
b2:gt= *_i64(a,uint32(h)+8)
gu= *_i64(a,uint32(d)+8)
*_i64(a,uint32(h)+8)=gt+gu
dy= *_i64(a,uint32(h)+24)
if dy==9223372036854775807{goto r
}
dz= *_i64(a,uint32(d)+24)
if dz==9223372036854775807{goto r
}
*_i64(a,uint32(h)+24)=dy+dz
r:fZ=int32(*_u8(a,uint32(h)+32))
f0=int32(*_u8(a,uint32(d)+32))
f1=fZ&f0
*_u8(a,uint32(h)+32)=uint8(f1)
goto au
as:dn= *_i32(a,uint32(d))
if dn!=2147483647{goto bY
}
goto at
bZ:dx=dv
goto b0
b1:fY= *_i32(a,uint32(d)+4)
*_i32(a,uint32(h)+4)=fY
goto b2
}
func Fn29914(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,b,f,a0,d,a1,C,D,g,E,F,G,a2,a3,H,I int32
var h,J,K,L,a4,a5,N,O,i,P,Q,R,a6,a7,S,T int32
var j,U,k,V,a8,a9,W,X,l,Y,Z,aa,ba,bb,ab,ac int32
var n,ad,ae,af,bc,bd,ag,ah,o,ai,aj,ak,be,bf,al,am int32
var p,an,ao,bg,c,ap,q,bh,e,bi,aq,ar,r,as,at,au int32
var bj,bk,av,aw,s,ax,ay,az,bl,bm,aA,aB,t,aC,aD,aE int32
var bn,bo,aF,aG,u,aH,v,aI,bp,bq,aJ,aK,w,aL,aM,aN int32
var br,bs,aO,aP,x,aQ,aR,bt,aS,aT,y,aU,aV,aW,bu,bv int32
var aX,aY,z,A,aZ int32
B=0
if l2!=1{b=l1
f=B
for{a0=int32(*_u8(a,uint32(b)))
d=l0+f
a1=int32(*_u8(a,uint32(d)))
C=a0+(a1-120)>>4
D=0
if D<C{g=C
}else{g=D
}
if 255<=g{E=255
}else{E=g
}
*_u8(a,uint32(b))=uint8(E)
F=1
G=b+F
a2=int32(*_u8(a,uint32(G)))
a3=int32(*_u8(a,uint32(d+F)))
H=a2+(a3-120)>>4
I=0
if I<H{h=H
}else{h=I
}
if 255<=h{J=255
}else{J=h
}
*_u8(a,uint32(G))=uint8(J)
K=2
L=b+K
a4=int32(*_u8(a,uint32(L)))
a5=int32(*_u8(a,uint32(d+K)))
N=a4+(a5-120)>>4
O=0
if O<N{i=N
}else{i=O
}
if 255<=i{P=255
}else{P=i
}
*_u8(a,uint32(L))=uint8(P)
Q=3
R=b+Q
a6=int32(*_u8(a,uint32(R)))
a7=int32(*_u8(a,uint32(d+Q)))
S=a6+(a7-120)>>4
T=0
if T<S{j=S
}else{j=T
}
if 255<=j{U=255
}else{U=j
}
*_u8(a,uint32(R))=uint8(U)
k=4
V=b+k
a8=int32(*_u8(a,uint32(V)))
a9=int32(*_u8(a,uint32(d+k)))
W=a8+(a9-120)>>(uint(k)%32)
X=0
if X<W{l=W
}else{l=X
}
if 255<=l{Y=255
}else{Y=l
}
*_u8(a,uint32(V))=uint8(Y)
Z=5
aa=b+Z
ba=int32(*_u8(a,uint32(aa)))
bb=int32(*_u8(a,uint32(d+Z)))
ab=ba+(bb-120)>>4
ac=0
if ac<ab{n=ab
}else{n=ac
}
if 255<=n{ad=255
}else{ad=n
}
*_u8(a,uint32(aa))=uint8(ad)
ae=6
af=b+ae
bc=int32(*_u8(a,uint32(af)))
bd=int32(*_u8(a,uint32(d+ae)))
ag=bc+(bd-120)>>4
ah=0
if ah<ag{o=ag
}else{o=ah
}
if 255<=o{ai=255
}else{ai=o
}
*_u8(a,uint32(af))=uint8(ai)
aj=7
ak=b+aj
be=int32(*_u8(a,uint32(ak)))
bf=int32(*_u8(a,uint32(d+aj)))
al=be+(bf-120)>>4
am=0
if am<al{p=al
}else{p=am
}
if 255<=p{an=255
}else{an=p
}
*_u8(a,uint32(ak))=uint8(an)
ao=f+8
if ao!=64{b=b+l2
f=ao
continue
}
break
break
}
}else{bg=int32(*_u8(a,uint32(l1+6)))
c=l1
ap=bg
q=B
for{bh=int32(*_u8(a,uint32(c)))
e=l0+q
bi=int32(*_u8(a,uint32(e)))
aq=bh+(bi-120)>>4
ar=0
if ar<aq{r=aq
}else{r=ar
}
if 255<=r{as=255
}else{as=r
}
*_u8(a,uint32(c))=uint8(as)
at=1
au=c+at
bj=int32(*_u8(a,uint32(au)))
bk=int32(*_u8(a,uint32(e+at)))
av=bj+(bk-120)>>4
aw=0
if aw<av{s=av
}else{s=aw
}
if 255<=s{ax=255
}else{ax=s
}
*_u8(a,uint32(au))=uint8(ax)
ay=2
az=c+ay
bl=int32(*_u8(a,uint32(az)))
bm=int32(*_u8(a,uint32(e+ay)))
aA=bl+(bm-120)>>4
aB=0
if aB<aA{t=aA
}else{t=aB
}
if 255<=t{aC=255
}else{aC=t
}
*_u8(a,uint32(az))=uint8(aC)
aD=3
aE=c+aD
bn=int32(*_u8(a,uint32(aE)))
bo=int32(*_u8(a,uint32(e+aD)))
aF=bn+(bo-120)>>4
aG=0
if aG<aF{u=aF
}else{u=aG
}
if 255<=u{aH=255
}else{aH=u
}
*_u8(a,uint32(aE))=uint8(aH)
v=4
aI=c+v
bp=int32(*_u8(a,uint32(aI)))
bq=int32(*_u8(a,uint32(e+v)))
aJ=bp+(bq-120)>>(uint(v)%32)
aK=0
if aK<aJ{w=aJ
}else{w=aK
}
if 255<=w{aL=255
}else{aL=w
}
*_u8(a,uint32(aI))=uint8(aL)
aM=5
aN=c+aM
br=int32(*_u8(a,uint32(aN)))
bs=int32(*_u8(a,uint32(e+aM)))
aO=br+(bs-120)>>4
aP=0
if aP<aO{x=aO
}else{x=aP
}
if 255<=x{aQ=255
}else{aQ=x
}
*_u8(a,uint32(aN))=uint8(aQ)
aR=6
bt=int32(*_u8(a,uint32(e+aR)))
aS=(bt-120)>>4+ap
aT=0
if aT<aS{y=aS
}else{y=aT
}
if 255<=y{aU=255
}else{aU=y
}
*_u8(a,uint32(c+aR))=uint8(aU)
aV=7
aW=c+aV
bu=int32(*_u8(a,uint32(aW)))
bv=int32(*_u8(a,uint32(e+aV)))
aX=bu+(bv-120)>>4
aY=0
if aY<aX{z=aX
}else{z=aY
}
if 255<=z{A=255
}else{A=z
}
*_u8(a,uint32(aW))=uint8(A)
aZ=q+8
if aZ!=64{c=c+l2
ap=A
q=aZ
continue
}
break
break
}
}
return
}
func Fn30381(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,av,aw,ax,K,L,x,e,c,N,O,P,f,Q,R,n int32
var ay,S,az,aA,T,aB,aC,U,aD,aE,V,aF,y,W,z,X int32
var aG,Y,aH,Z,aI,aa,A,B,ab,C,D,d,ac,E,o,aJ int32
var p,aK,ad,aL,aM,ae,q,af,r,ag,aN,aO,aP,aQ,aR,aS int32
var ah,aT,ai,aj,ak,al,am,h,i,j,k,F,an,b,aU,aV int32
var aW,aX,aY,s,G,aZ,a0,a1,a2,a3,a4,a5,a6,H,a7,I int32
var a8,J,a9,ba,ao,ap,t,u,v,w,aq,bb,bc,bd,ar,be int32
var g,bf,bg,as,at,bh,bi,bj,bk,bl,au,bm int32
l=0
av= *_i32(a,uint32(l1)+28)
aw= *_i32(a,uint32(l0)+332)
ax= *_i32(a,uint32(aw)+20)
if ax!=0{goto b
}
K=3
c:L=av<<(uint(K)%32)
x= *_i32(a,uint32(l0)+236)
if x< -1{goto a
}
e= *_i32(a,uint32(l0)+28)
c=L<<1-e
if c<=0{goto a
}
N=x+2
O=3
P=N&O
if uint32(O)<=uint32(x+1){goto d
}
W=l
e:z=W<<2+l2-4
X=P
f:if c!=0{goto g
}
h:Z=X-1
if Z!=0{z=z+4
X=Z
goto f
}
a:aI= *_i32(a,uint32(l1)+12)
if 0<aI{goto i
}
j:return
b:K=l
goto c
d:f=l2-4
Q=l
k:R=0
n=base.B2i32(c==R)
if n==R{goto l
}
m:if n==0{goto n
}
o:if n==0{goto p
}
q:if n==0{goto r
}
s:y=Q+4
if N&-4!=y{f=f+16
Q=y
goto k
}
if P==0{goto a
}
W=y
goto e
l:ay= *_i32(a,uint32(f))
S=ay+e
az=int32(*_u8(a,uint32(S-1)))
base.MemoryFill(m,S,az,c)
goto m
n:aA= *_i32(a,uint32(f+4))
T=aA+e
aB=int32(*_u8(a,uint32(T-1)))
base.MemoryFill(m,T,aB,c)
goto o
p:aC= *_i32(a,uint32(f+8))
U=aC+e
aD=int32(*_u8(a,uint32(U-1)))
base.MemoryFill(m,U,aD,c)
goto q
r:aE= *_i32(a,uint32(f+12))
V=aE+e
aF=int32(*_u8(a,uint32(V-1)))
base.MemoryFill(m,V,aF,c)
goto s
g:aG= *_i32(a,uint32(z))
Y=aG+e
aH=int32(*_u8(a,uint32(Y-1)))
base.MemoryFill(m,Y,aH,c)
goto h
i:aa= *_i32(a,uint32(l0)+192)
A=aa<<4
B=aa*-80+16384
ab=L-2
C=0
D=l
t:d=2
ac= *_i32(a,uint32(l3+D<<(uint(d)%32)))
E=l2+C<<(uint(d)%32)
o= *_i32(a,uint32(E)+4)
aJ=int32(*_u8(a,uint32(o)))
p= *_i32(a,uint32(E))
aK=int32(*_u8(a,uint32(p)))
ad=aJ+aK
aL=int32(*_u8(a,uint32(p)+1))
aM=int32(*_u8(a,uint32(o)+1))
ae=C+d
q= *_i32(a,uint32(l2+ae<<(uint(d)%32)))
af=int32(*_u8(a,uint32(q)))
r= *_i32(a,uint32(E-4))
ag=int32(*_u8(a,uint32(r)))
aN=int32(*_u8(a,uint32(r)+2))
aO=int32(*_u8(a,uint32(q)+2))
aP=int32(*_u8(a,uint32(o)+2))
aQ=int32(*_u8(a,uint32(p)+2))
aR=int32(*_u8(a,uint32(q)+1))
aS=int32(*_u8(a,uint32(r)+1))
ah=1
aT=int32(uint32((ad+aL+aM)*B+(af+ag+aN+aO+(aP+(aQ+(aR+(aS+(ag+ad)+af))))<<(uint(ah)%32))*A+32768)>>16)
*_u8(a,uint32(ac))=uint8(aT)
ai=ac+ah
aj=o+d
ak=p+d
al=q+d
am=r+d
if ab!=0{goto u
}
t=ak
u=aj
v=al
w=am
aq=ai
v:bb=int32(*_u8(a,uint32(u)))
bc=int32(*_u8(a,uint32(u)+1))
bd=int32(*_u8(a,uint32(t)+1))
ar=bc+bd
be=int32(*_u8(a,uint32(t)))
g=1
bf=int32(*_u8(a,uint32(v-g)))
bg=int32(*_u8(a,uint32(w-g)))
as=int32(*_u8(a,uint32(v)+1))
at=int32(*_u8(a,uint32(w)+1))
bh=int32(*_u8(a,uint32(u-g)))
bi=int32(*_u8(a,uint32(t-g)))
bj=int32(*_u8(a,uint32(v)))
bk=int32(*_u8(a,uint32(w)))
bl=int32(uint32((bb+(ar+be))*B+(bf+(bg+(as+at))+(bh+(bi+(bj+(ar+bk+at)+as)))<<(uint(g)%32))*A+32768)>>16)
*_u8(a,uint32(aq))=uint8(bl)
au=D+g
bm= *_i32(a,uint32(l1)+12)
if au<bm{C=ae
D=au
goto t
}
goto j
u:h=ak
i=aj
j=al
k=am
F=ai
an=ab
w:b=1
aU=int32(*_u8(a,uint32(i+b)))
aV=int32(*_u8(a,uint32(i)))
aW=int32(*_u8(a,uint32(h+b)))
aX=int32(*_u8(a,uint32(h)))
aY=int32(*_u8(a,uint32(j-b)))
s=2
G=k+s
aZ=int32(*_u8(a,uint32(G)))
a0=int32(*_u8(a,uint32(k-b)))
a1=int32(*_u8(a,uint32(i-b)))
a2=int32(*_u8(a,uint32(h-b)))
a3=int32(*_u8(a,uint32(j+b)))
a4=int32(*_u8(a,uint32(j)))
a5=int32(*_u8(a,uint32(k+b)))
a6=int32(*_u8(a,uint32(k)))
H=h+s
a7=int32(*_u8(a,uint32(H)))
I=i+s
a8=int32(*_u8(a,uint32(I)))
J=j+s
a9=int32(*_u8(a,uint32(J)))
ba=int32(uint32((aU+(aV+(aW+aX)))*B+(aY+(aZ+a0+(a1+(a2+(a3+(a4+(a5+a6)))+a7)+a8)<<(uint(b)%32))+a9)*A+32768)>>16)
*_u8(a,uint32(F))=uint8(ba)
ao=F+b
ap=an-b
if ap!=0{h=H
i=I
j=J
k=G
F=ao
an=ap
goto w
}
t=H
u=I
v=J
w=G
aq=ao
goto v
}
func Fn30518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aM,aN,aO,T,f,U,V,W,aP,aQ,u,v,X,w,x,y int32
var j,z,A,B,C,c,Y,e,k,l,D,n,Z,aa,ab,aR int32
var aS,ac,ad,aT,aU,aV,aW,aX,aY,ae,aZ,a0,af,ag,o,g int32
var E,b,a1,a2,F,ah,p,a3,a4,a5,ai,a6,aj,ak,a7,G int32
var a8,al,am,h,H,an,I,a9,ba,ao,ap,J,q,aq,bb,bc int32
var bd,be,ar,bf,as,at,K,au,av,bg,bh,bi,aw,bj,L,N int32
var bk,ax,ay,bl,bm,i,r,az,aA,bn,s,aB,O,P,aC,aD int32
var aE,aF,aG,aH,aI,aJ,bo,d,Q,bp,aK,bq,R,t,br,aL int32
var bs,bt,bu,bv,bw,S,bx int32
aM=m.G0
aN=m.G4
if aM-aN<65536{goto f
}
aO=m.G0
m.G0=aO-32
T= *_i32(a,uint32(l0)+320)
f= *_i32(a,uint32(l0)+428)
U= *_i32(a,uint32(f)+44)
V= *_i32(a,uint32(f)+48)
if U<V{goto g
}
d=l0
Q=T
h:bp= *_i32(a,uint32(d)+156)
aK=1
*_i32(a,uint32(d)+156)=bp+aK
bq= *_i32(a,uint32(d)+148)
R=bq+aK
*_i32(a,uint32(d)+148)=R
if uint32(R)<uint32(Q){goto i
}
bu= *_i32(a,uint32(d)+436)
bv= *_i32(a,uint32(bu)+12)
m.T0[bv].(func(*base.Module,int32))(m,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
S=4
d:bx=m.G0
m.G0=bx+32
return S
f:base.Wasm_trap_unreachable()
for{}
g:W=1
aP= *_i32(a,uint32(l0)+348)
aQ= *_i32(a,uint32(f)+40)
u=l0
v=l1
X=V
w=aQ
x=f
y=U
j=aP-W
z=f+52
A=T-W
B=f+56
C=l0+332
j:if uint32(w)<=uint32(j){goto k
}
s=u
aB=v
O=X
P=x
aC=y
aD=j
aE=z
aF=A
aG=B
aH=C
l:aI=0
*_i32(a,uint32(P)+40)=aI
aJ=aC+1
if aJ<O{u=s
v=aB
X=O
w=aI
x=P
y=aJ
j=aD
z=aE
A=aF
B=aG
C=aH
goto j
}
bo= *_i32(a,uint32(s)+320)
d=s
Q=bo
goto h
k:c=u
Y=v
e=w
k=x
l=y
D=j
n=z
Z=A
aa=B
ab=C
m:aR= *_i32(a,uint32(n))
aS= *_i32(a,uint32(c)+356)
ac=aS<<7
if ac!=0{goto n
}
o:ad= *_i32(a,uint32(c)+444)
aT= *_i32(a,uint32(ad)+16)
if aT==0{goto p
}
q:aW= *_i32(a,uint32(ad)+4)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,c,n)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto r
}
ae= *_i32(a,uint32(c)+420)
aZ= *_i32(a,uint32(ae)+16)
if uint32(e)<uint32(aZ){goto b
}
a0= *_i32(a,uint32(ae)+20)
if uint32(a0)<uint32(e){goto b
}
af= *_i32(a,uint32(c)+328)
if af<=0{goto b
}
ag=0
o=af
g=ag
E=ag
s:b= *_i32(a,uint32(ab+E<<2))
a1= *_i32(a,uint32(b)+48)
if a1==0{goto t
}
F= *_i32(a,uint32(b)+56)
if F<=0{i=o
r=g
goto c
}
if uint32(e)<uint32(D){goto u
}
ah=68
v:p= *_i32(a,uint32(b+ah))
if 0<p{goto w
}
bm= *_i32(a,uint32(b)+52)
i=o
r=g+bm*F
c:az=E+1
if az<i{o=i
g=r
E=az
goto s
}
b:aA=e+1
if uint32(aA)<=uint32(D){e=aA
goto m
}
bn= *_i32(a,uint32(k)+48)
s=c
aB=Y
O=bn
P=k
aC=l
aD=D
aE=n
aF=Z
aG=aa
aH=ab
goto l
n:base.MemoryFill(m,aR,int32(0),ac)
goto o
p:aU= *_i32(a,uint32(c)+420)
aV= *_i32(a,uint32(c)+148)
*_i32(a,uint32(aU)+108)=aV
goto q
a:return 0
r: *_i32(a,uint32(k)+40)=e
*_i32(a,uint32(k)+44)=l
S=0
goto d
t:a2= *_i32(a,uint32(b)+60)
i=o
r=a2+g
goto c
u:ah=52
goto v
w:a3= *_i32(a,uint32(b)+64)
a4= *_i32(a,uint32(c)+420)
a5= *_i32(a,uint32(a4)+16)
ai=a3*(e-a5)
a6= *_i32(a,uint32(b)+4)
aj=2
ak=a6<<(uint(aj)%32)
a7= *_i32(a,uint32(c)+448)
G= *_i32(a,uint32(ak+a7+44))
a8= *_i32(a,uint32(Y+ak))
al= *_i32(a,uint32(b)+36)
am=F
h=a8+al*l<<(uint(aj)%32)
H=g
an=al
I=0
x:a9= *_i32(a,uint32(c)+148)
if uint32(Z)<=uint32(a9){goto y
}
z:ao=H<<2
ap=0
if p!=1{goto A
}
au=ai
av=ap
B:bg= *_i32(a,uint32(n+ao+av<<2))
m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,b,bg,h,au)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+36)
aw=bi
C:bj= *_i32(a,uint32(b)+56)
L=bj
N=aw
D:bk= *_i32(a,uint32(b)+52)
ax=bk+H
ay=I+1
if ay<L{am=L
h=h+N<<2
H=ax
an=N
I=ay
goto x
}
bl= *_i32(a,uint32(c)+328)
i=bl
r=ax
goto c
y:ba= *_i32(a,uint32(b)+72)
if ba<=l+I{L=am
N=an
goto D
}
goto z
A:J=ai
q=ao+aa
aq=ap
E:bb= *_i32(a,uint32(q-4))
m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,b,bb,h,J)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(q))
be= *_i32(a,uint32(b)+36)
ar=be+J
m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,b,bd,h,ar)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
as= *_i32(a,uint32(b)+36)
at=as+ar
K=aq+2
if p&2147483646!=K{J=at
q=q+8
aq=K
goto E
}
if p&1==0{aw=as
goto C
}
au=at
av=K
goto B
i:t= *_i32(a,uint32(d)+428)
br= *_i32(a,uint32(d)+328)
if 2<=br{goto F
}
aL= *_i32(a,uint32(d)+332)
if uint32(R)<uint32(Q-1){goto G
}
bt= *_i32(a,uint32(aL)+72)
*_i32(a,uint32(t)+48)=bt
e: *_i64(a,uint32(t)+40)=0
S=3
goto d
F: *_i32(a,uint32(t)+48)=1
goto e
G:bs= *_i32(a,uint32(aL)+12)
*_i32(a,uint32(t)+48)=bs
goto e
}
func Fn30522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aM,aN,aO,T,f,U,V,W,aP,aQ,u,v,X,w,x,y int32
var j,z,A,B,C,c,Y,e,k,l,D,n,Z,aa,ab,aR int32
var aS,ac,ad,aT,aU,aV,aW,aX,aY,ae,aZ,a0,af,ag,o,g int32
var E,b,a1,a2,F,ah,p,a3,a4,a5,ai,a6,aj,ak,a7,G int32
var a8,al,am,h,H,an,I,a9,ba,ao,ap,J,q,aq,bb,bc int32
var bd,be,ar,bf,as,at,K,au,av,bg,bh,bi,aw,bj,L,N int32
var bk,ax,ay,bl,bm,i,r,az,aA,bn,s,aB,O,P,aC,aD int32
var aE,aF,aG,aH,aI,aJ,bo,d,Q,bp,aK,bq,R,t,br,aL int32
var bs,bt,bu,bv,bw,S,bx int32
aM=m.G0
aN=m.G4
if aM-aN<65536{goto f
}
aO=m.G0
m.G0=aO-32
T= *_i32(a,uint32(l0)+320)
f= *_i32(a,uint32(l0)+428)
U= *_i32(a,uint32(f)+44)
V= *_i32(a,uint32(f)+48)
if U<V{goto g
}
d=l0
Q=T
h:bp= *_i32(a,uint32(d)+156)
aK=1
*_i32(a,uint32(d)+156)=bp+aK
bq= *_i32(a,uint32(d)+148)
R=bq+aK
*_i32(a,uint32(d)+148)=R
if uint32(R)<uint32(Q){goto i
}
bu= *_i32(a,uint32(d)+436)
bv= *_i32(a,uint32(bu)+12)
m.T0[bv].(func(*base.Module,int32))(m,d)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
S=4
d:bx=m.G0
m.G0=bx+32
return S
f:base.Wasm_trap_unreachable()
for{}
g:W=1
aP= *_i32(a,uint32(l0)+348)
aQ= *_i32(a,uint32(f)+40)
u=l0
v=l1
X=V
w=aQ
x=f
y=U
j=aP-W
z=f+52
A=T-W
B=f+56
C=l0+332
j:if uint32(w)<=uint32(j){goto k
}
s=u
aB=v
O=X
P=x
aC=y
aD=j
aE=z
aF=A
aG=B
aH=C
l:aI=0
*_i32(a,uint32(P)+40)=aI
aJ=aC+1
if aJ<O{u=s
v=aB
X=O
w=aI
x=P
y=aJ
j=aD
z=aE
A=aF
B=aG
C=aH
goto j
}
bo= *_i32(a,uint32(s)+320)
d=s
Q=bo
goto h
k:c=u
Y=v
e=w
k=x
l=y
D=j
n=z
Z=A
aa=B
ab=C
m:aR= *_i32(a,uint32(n))
aS= *_i32(a,uint32(c)+356)
ac=aS<<7
if ac!=0{goto n
}
o:ad= *_i32(a,uint32(c)+444)
aT= *_i32(a,uint32(ad)+16)
if aT==0{goto p
}
q:aW= *_i32(a,uint32(ad)+4)
aX=m.T0[aW].(func(*base.Module,int32,int32)int32)(m,c,n)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{goto r
}
ae= *_i32(a,uint32(c)+420)
aZ= *_i32(a,uint32(ae)+16)
if uint32(e)<uint32(aZ){goto b
}
a0= *_i32(a,uint32(ae)+20)
if uint32(a0)<uint32(e){goto b
}
af= *_i32(a,uint32(c)+328)
if af<=0{goto b
}
ag=0
o=af
g=ag
E=ag
s:b= *_i32(a,uint32(ab+E<<2))
a1= *_i32(a,uint32(b)+48)
if a1==0{goto t
}
F= *_i32(a,uint32(b)+56)
if F<=0{i=o
r=g
goto c
}
if uint32(e)<uint32(D){goto u
}
ah=68
v:p= *_i32(a,uint32(b+ah))
if 0<p{goto w
}
bm= *_i32(a,uint32(b)+52)
i=o
r=g+bm*F
c:az=E+1
if az<i{o=i
g=r
E=az
goto s
}
b:aA=e+1
if uint32(aA)<=uint32(D){e=aA
goto m
}
bn= *_i32(a,uint32(k)+48)
s=c
aB=Y
O=bn
P=k
aC=l
aD=D
aE=n
aF=Z
aG=aa
aH=ab
goto l
n:base.MemoryFill(m,aR,int32(0),ac)
goto o
p:aU= *_i32(a,uint32(c)+420)
aV= *_i32(a,uint32(c)+148)
*_i32(a,uint32(aU)+108)=aV
goto q
a:return 0
r: *_i32(a,uint32(k)+40)=e
*_i32(a,uint32(k)+44)=l
S=0
goto d
t:a2= *_i32(a,uint32(b)+60)
i=o
r=a2+g
goto c
u:ah=52
goto v
w:a3= *_i32(a,uint32(b)+64)
a4= *_i32(a,uint32(c)+420)
a5= *_i32(a,uint32(a4)+16)
ai=a3*(e-a5)
a6= *_i32(a,uint32(b)+4)
aj=2
ak=a6<<(uint(aj)%32)
a7= *_i32(a,uint32(c)+448)
G= *_i32(a,uint32(ak+a7+4))
a8= *_i32(a,uint32(Y+ak))
al= *_i32(a,uint32(b)+36)
am=F
h=a8+al*l<<(uint(aj)%32)
H=g
an=al
I=0
x:a9= *_i32(a,uint32(c)+148)
if uint32(Z)<=uint32(a9){goto y
}
z:ao=H<<2
ap=0
if p!=1{goto A
}
au=ai
av=ap
B:bg= *_i32(a,uint32(n+ao+av<<2))
m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,b,bg,h,au)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(b)+36)
aw=bi
C:bj= *_i32(a,uint32(b)+56)
L=bj
N=aw
D:bk= *_i32(a,uint32(b)+52)
ax=bk+H
ay=I+1
if ay<L{am=L
h=h+N<<2
H=ax
an=N
I=ay
goto x
}
bl= *_i32(a,uint32(c)+328)
i=bl
r=ax
goto c
y:ba= *_i32(a,uint32(b)+72)
if ba<=l+I{L=am
N=an
goto D
}
goto z
A:J=ai
q=ao+aa
aq=ap
E:bb= *_i32(a,uint32(q-4))
m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,b,bb,h,J)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd= *_i32(a,uint32(q))
be= *_i32(a,uint32(b)+36)
ar=be+J
m.T0[G].(func(*base.Module,int32,int32,int32,int32,int32))(m,c,b,bd,h,ar)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
as= *_i32(a,uint32(b)+36)
at=as+ar
K=aq+2
if p&2147483646!=K{J=at
q=q+8
aq=K
goto E
}
if p&1==0{aw=as
goto C
}
au=at
av=K
goto B
i:t= *_i32(a,uint32(d)+428)
br= *_i32(a,uint32(d)+328)
if 2<=br{goto F
}
aL= *_i32(a,uint32(d)+332)
if uint32(R)<uint32(Q-1){goto G
}
bt= *_i32(a,uint32(aL)+72)
*_i32(a,uint32(t)+48)=bt
e: *_i64(a,uint32(t)+40)=0
S=3
goto d
F: *_i32(a,uint32(t)+48)=1
goto e
G:bs= *_i32(a,uint32(aL)+12)
*_i32(a,uint32(t)+48)=bs
goto e
}
func Fn31079(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bq,n,F,u,x,am,y,an,ao,G,ap,aq,ar,as,X,Y int32
var br,Z,at,bs,H,o,bt,bu,bv,au,bw,av,S,bx,f,z int32
var aa,by,I,g,p,bz,aw,bA,bB,bC,ax,bD,ay,J,A,az int32
var aA,ab,aB,aC,bE,bF,h,b,q,bG,bH,bI,bJ,bK,bL,K int32
var B,aD,aE,ac,aF,aG,aH,bM,aI,bN,i,aJ,ad,aK,c,r int32
var bO,bP,bQ,aL,bR,bS,bT,T,bU,bV,aM,aN,aO,bW,L,C int32
var aP,aQ,ae,aR,aS,aT,bX,aU,bY,d,aV,bZ,b0,aW,b1,af int32
var aX,aY,N,O,b2,b3,aZ,U,P,a0,ag,a1,a2,j,s,b4 int32
var a3,b5,b6,b7,a4,b8,a5,Q,D,a6,a7,ah,a8,a9,b9,ca int32
var k,V,ba,cb,bb,W,ai,bc,aj,bd,e,t,cc,cd,ce,cf int32
var cg,ch,R,E,be,bf,ak,bg,bh,bi,ci,bj,cj,l,bk,al int32
var bl,bm,ck,bn,cl,bo,cm,cn,v,bp,w int32
_,_=bU,bZ
*_i32(a,uint32(l0)+12)=l1
*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0)+4)=l1
bq= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=bq
if uint32(l1)<uint32(l2){goto x
}
y:w=0
g:return w
x:n=l1
z:F= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(l0)+16)
x=(F-u)>>2
am= *_i32(a,uint32(l0)+24)
y=int32(*_u8(a,uint32(n)))
if y==31{goto l
}
if 227<uint32((y-27)&255){goto l
}
if uint32(am)<=uint32(x){goto A
}
*_i32(a,uint32(F))=n
*_i32(a,uint32(l0)+20)=F+4
switch y-28{case 0:goto B
case 1:goto C
case 2:goto D
default:}
v=n+base.B2i32(246<uint32(y))
h:bp=v+1
if uint32(bp)<uint32(l2){n=bp
goto z
}
goto y
l:X=6
if uint32(am)<=uint32(x){w=X
goto g
}
*_i32(a,uint32(F))=n
if y==12{goto E
}
Z=n
at=y
F:bs= *_i32(a,uint32(l0)+28)
H=at|bs
if H==4096{goto G
}
o=25729348
H:bt= *_i32(a,uint32(o-84))
if bt==H{goto I
}
bu= *_i32(a,uint32(o-56))
if bu==H{goto J
}
bv= *_i32(a,uint32(o-28))
if bv==H{goto K
}
au= *_i32(a,uint32(o-4))
if au==0{goto c
}
bw= *_i32(a,uint32(o))
av=o+112
if H!=bw{o=av
goto H
}
f=av-116
z=au
m:aa= *_i32(a,uint32(l0)+32)
by= *_i32(a,uint32(f)+8)
I=aa+by
if z==6{goto n
}
if base.B2i32(u==F)&base.B2i32(z!=7)!=0{w=X
goto g
}
switch z-1{case 0,3,4:goto L
case 1:goto M
case 2:goto N
case 5:goto n
case 6:goto O
default:}
cl= *_i32(a,uint32(f)+16)
bo=m.T0[cl].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cm=m.ExcPending
if cm!=0{goto P
}
if bo!=0{w=bo
goto g
}
Q:if z!=9{goto c
}
v=Z
goto h
A:return 6
C:v=n+4
goto h
B:v=n+2
goto h
D:an=0
ao=n+1
if uint32(l2)<=uint32(ao){w=an
goto g
}
G=ao
R:ap=int32(*_u8(a,uint32(G)))
aq=240
if ap&aq==aq{v=G
goto h
}
ar=15
if ap&ar==ar{v=G
goto h
}
as=G+1
if uint32(as)<uint32(l2){G=as
goto R
}
w=an
goto g
c:cn= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=cn
v=Z
goto h
E:Y=n+1
if uint32(l2)<=uint32(Y){w=X
goto g
}
br=int32(*_u8(a,uint32(Y)))
Z=Y
at=br|256
goto F
G:f=25729232
z=4
goto m
j:bx= *_i32(a,uint32(S))
f=S
z=bx
goto m
I:S=o-88
goto j
J:S=o-60
goto j
K:S=o-32
goto j
S: *_u8(a,uint32(I))=uint8(O)
goto c
O:cb= *_i32(a,uint32(f)+24)
bb= *_i32(a,uint32(f)+20)
if uint32(x)<uint32(bb){goto T
}
W=bb
U: *_u8(a,uint32(aa+cb))=uint8(W)
if W==0{goto c
}
ai=I
bc=W
aj=u
bd=0
V:e= *_i32(a,uint32(aj))
t=int32(*_u8(a,uint32(e)))
if t!=255{goto W
}
ce=int32(*_u8(a,uint32(e)+1))
cf=int32(*_u8(a,uint32(e)+4))
cg=int32(*_u8(a,uint32(e)+2))
ch=int32(*_u8(a,uint32(e)+3))
al=ce<<24|(cf|cg<<16|ch<<8)
o:bl=al
X:bm=bl+bd
*_i32(a,uint32(ai))=bm
ck=int32(*_u8(a,uint32(f)+12))
bn=bc-1
if bn!=0{ai=ai+ck
bc=bn
aj=aj+4
bd=bm
goto V
}
goto c
n:b3= *_i32(a,uint32(f)+24)
aZ= *_i32(a,uint32(f)+20)
if uint32(x)<uint32(aZ){goto Y
}
U=aZ
Z: *_u8(a,uint32(aa+b3))=uint8(U)
if U==0{goto c
}
P=I
a0=0
ag=u
a1=U
aa:a2=int32(*_u8(a,uint32(f)+12))
j= *_i32(a,uint32(ag))
s=int32(*_u8(a,uint32(j)))
if s!=255{goto ab
}
b6=int32(*_u8(a,uint32(j)+3))
b7=int32(*_u8(a,uint32(j)+2))
a4=8
b8=int32(*_u8(a,uint32(j)+1))
a5=16
k=((b6|(b7<<(uint(a4)%32)|b8<<(uint(a5)%32)))<<(uint(a4)%32)+32768)>>(uint(a5)%32)
a:V=k+a0
switch a2-1{case 0:goto ac
case 1:goto ad
default:}
*_i32(a,uint32(P))=V
p:ba=a1-1
if ba!=0{P=P+a2
a0=V
ag=ag+4
a1=ba
goto aa
}
goto Q
k:b2=int32(*_u8(a,uint32(f)+12))
switch b2-1{case 0:goto S
case 1:goto ae
default:}
*_i32(a,uint32(I))=O
goto c
N:c= *_i32(a,uint32(u))
r=int32(*_u8(a,uint32(c)))
if r!=255{goto af
}
bQ=int32(*_u8(a,uint32(c)+1))
aL=bQ<<24
bR=int32(*_u8(a,uint32(c)+4))
bS=int32(*_u8(a,uint32(c)+2))
bT=int32(*_u8(a,uint32(c)+3))
T=aL|(bR|bS<<16|bT<<8)
bU=12
bV= *(*int32)(unsafe.Add(a,_consts[150]))
aM=0
if aL<aM{goto ag
}
aN=T
ah:if bV<aN{goto ai
}
bW= *(*int32)(unsafe.Add(a,_consts[151]))
N=bW*T
i:O=N
goto k
M:b= *_i32(a,uint32(u))
q=int32(*_u8(a,uint32(b)))
if q!=255{goto aj
}
bI=int32(*_u8(a,uint32(b)+1))
bJ=int32(*_u8(a,uint32(b)+4))
bK=int32(*_u8(a,uint32(b)+2))
bL=int32(*_u8(a,uint32(b)+3))
ad=bI<<24|(bJ|bK<<16|bL<<8)
q:aK=ad
ak:O=aK
goto k
L:g= *_i32(a,uint32(u))
p=int32(*_u8(a,uint32(g)))
if p!=255{goto al
}
bB=int32(*_u8(a,uint32(g)+3))
bC=int32(*_u8(a,uint32(g)+2))
ax=8
bD=int32(*_u8(a,uint32(g)+1))
ay=16
h=((bB|(bC<<(uint(ax)%32)|bD<<(uint(ay)%32)))<<(uint(ax)%32)+32768)>>(uint(ay)%32)
b:O=h
goto k
am:J=g+1
A= *_i32(a,uint32(l0)+8)
switch p-28{case 0:goto an
case 1:goto ao
default:}
if uint32(p)<=246{goto ap
}
aC=base.B2i32(uint32(A)<uint32(J))|base.B2i32(uint32(g+2)<=uint32(A))
if uint32(p)<=250{goto aq
}
if aC==0{goto ar
}
bF=int32(*_u8(a,uint32(J)))
h=64148-(bF|p<<8)
goto b
al:if p!=30{goto am
}
bz= *_i32(a,uint32(l0)+8)
aw=0
bA=Fn31085(m,g,bz,aw,aw)
a=m.M
h=bA>>16
goto b
ao:if uint32(g+5)<=uint32(A){goto r
}
if uint32(A)<uint32(J){goto r
}
h=0
goto b
an:if uint32(g+3)<=uint32(A){goto as
}
if!(uint32(A)<uint32(J)){h=0
goto b
}
as:az=int32(*_u16(a,uint32(g)+1))
aA=8
h=base.I32_extend16_s(az<<(uint(aA)%32)|int32(uint32(az)>>(uint(aA)%32)))
goto b
r:ab= *_i32(a,uint32(g)+1)
aB=8
h=int32(uint32((ab^base.I32_rotr(ab,int32(16)))&-16711936)>>(uint(aB)%32))^base.I32_rotr(ab,aB)
goto b
ap:h=p-139
goto b
aq:if aC!=0{bE=int32(*_u8(a,uint32(J)))
h=bE|p<<8-63124
goto b
}
h=0
goto b
ar:h=0
goto b
at:K=b+1
B= *_i32(a,uint32(l0)+8)
switch q-28{case 0:goto au
case 1:goto av
default:}
if uint32(q)<=246{i=q-139
goto d
}
aG=base.B2i32(uint32(B)<uint32(K))|base.B2i32(uint32(b+2)<=uint32(B))
if uint32(q)<=250{goto aw
}
aI=0
if aG==aI{i=aI
goto d
}
bN=int32(*_u8(a,uint32(K)))
i=64148-(bN|q<<8)
d:if 32767<i{ad=2147483647
goto q
}
if i< -32767{goto ax
}
aJ=i<<16
ay:ad=aJ
goto q
aj:if q!=30{goto at
}
bG= *_i32(a,uint32(l0)+8)
bH=Fn31085(m,b,bG,0,0)
a=m.M
aK=bH
goto ak
av:if uint32(b+5)<=uint32(B){goto s
}
if uint32(B)<uint32(K){goto s
}
i=0
goto d
au:if uint32(b+3)<=uint32(B){goto az
}
if!(uint32(B)<uint32(K)){i=0
goto d
}
az:aD=int32(*_u16(a,uint32(b)+1))
aE=8
i=base.I32_extend16_s(aD<<(uint(aE)%32)|int32(uint32(aD)>>(uint(aE)%32)))
goto d
s:ac= *_i32(a,uint32(b)+1)
aF=8
i=int32(uint32((ac^base.I32_rotr(ac,int32(16)))&-16711936)>>(uint(aF)%32))^base.I32_rotr(ac,aF)
goto d
aw:aH=0
if aG==aH{i=aH
goto d
}
bM=int32(*_u8(a,uint32(K)))
i=bM|q<<8-63124
goto d
ax:aJ= -2147483647
goto ay
t:N=aY
goto i
aA:L=c+1
C= *_i32(a,uint32(l0)+8)
switch r-28{case 0:goto aB
case 1:goto aC
default:}
if uint32(r)<=246{d=r-139
goto e
}
aS=base.B2i32(uint32(C)<uint32(L))|base.B2i32(uint32(c+2)<=uint32(C))
if uint32(r)<=250{goto aD
}
aU=0
if aS==aU{d=aU
goto e
}
bY=int32(*_u8(a,uint32(L)))
d=64148-(bY|r<<8)
e:aV=d>>31
bZ=12
b0= *(*int32)(unsafe.Add(a,_consts[150]))
if b0<(d^aV-aV)<<16{goto aE
}
b1= *(*int32)(unsafe.Add(a,_consts[151]))
af=b1*d
if 32767<af{aY=2147483647
goto t
}
if af< -32767{goto aF
}
aX=af<<16
aG:aY=aX
goto t
af:if r!=30{goto aA
}
bO= *_i32(a,uint32(l0)+8)
bP=Fn31085(m,c,bO,3,0)
a=m.M
N=bP
goto i
ag:aN=aM-T
goto ah
ai:if 0<T{goto aH
}
aO= -2147483647
aI:N=aO
goto i
aH:aO=2147483647
goto aI
aC:if uint32(c+5)<=uint32(C){goto u
}
if uint32(C)<uint32(L){goto u
}
d=0
goto e
aB:if uint32(c+3)<=uint32(C){goto aJ
}
if!(uint32(C)<uint32(L)){d=0
goto e
}
aJ:aP=int32(*_u16(a,uint32(c)+1))
aQ=8
d=base.I32_extend16_s(aP<<(uint(aQ)%32)|int32(uint32(aP)>>(uint(aQ)%32)))
goto e
u:ae= *_i32(a,uint32(c)+1)
aR=8
d=int32(uint32((ae^base.I32_rotr(ae,int32(16)))&-16711936)>>(uint(aR)%32))^base.I32_rotr(ae,aR)
goto e
aD:aT=0
if aS==aT{d=aT
goto e
}
bX=int32(*_u8(a,uint32(L)))
d=bX|r<<8-63124
goto e
aE:if 0<d{goto aK
}
aW= -2147483647
aL:N=aW
goto i
aK:aW=2147483647
goto aL
aF:aX= -2147483647
goto aG
ae: *_u16(a,uint32(I))=uint16(O)
goto c
Y:U=x
goto Z
aM:Q=j+1
D= *_i32(a,uint32(l0)+8)
switch s-28{case 0:goto aN
case 1:goto aO
default:}
if uint32(s)<=246{goto aP
}
a9=base.B2i32(uint32(D)<uint32(Q))|base.B2i32(uint32(j+2)<=uint32(D))
if uint32(s)<=250{goto aQ
}
if a9==0{goto aR
}
ca=int32(*_u8(a,uint32(Q)))
k=64148-(ca|s<<8)
goto a
ab:if s!=30{goto aM
}
b4= *_i32(a,uint32(l0)+8)
a3=0
b5=Fn31085(m,j,b4,a3,a3)
a=m.M
k=b5>>16
goto a
aO:if uint32(j+5)<=uint32(D){goto v
}
if uint32(D)<uint32(Q){goto v
}
k=0
goto a
aN:if uint32(j+3)<=uint32(D){goto aS
}
if!(uint32(D)<uint32(Q)){k=0
goto a
}
aS:a6=int32(*_u16(a,uint32(j)+1))
a7=8
k=base.I32_extend16_s(a6<<(uint(a7)%32)|int32(uint32(a6)>>(uint(a7)%32)))
goto a
v:ah= *_i32(a,uint32(j)+1)
a8=8
k=int32(uint32((ah^base.I32_rotr(ah,int32(16)))&-16711936)>>(uint(a8)%32))^base.I32_rotr(ah,a8)
goto a
aP:k=s-139
goto a
aQ:if a9!=0{b9=int32(*_u8(a,uint32(Q)))
k=b9|s<<8-63124
goto a
}
k=0
goto a
aR:k=0
goto a
ad: *_u16(a,uint32(P))=uint16(V)
goto p
ac: *_u8(a,uint32(P))=uint8(V)
goto p
T:W=x
goto U
aT:R=e+1
E= *_i32(a,uint32(l0)+8)
switch t-28{case 0:goto aU
case 1:goto aV
default:}
if uint32(t)<=246{l=t-139
goto f
}
bh=base.B2i32(uint32(E)<uint32(R))|base.B2i32(uint32(e+2)<=uint32(E))
if uint32(t)<=250{goto aW
}
bj=0
if bh==bj{l=bj
goto f
}
cj=int32(*_u8(a,uint32(R)))
l=64148-(cj|t<<8)
f:if 32767<l{al=2147483647
goto o
}
if l< -32767{goto aX
}
bk=l<<16
aY:al=bk
goto o
W:if t!=30{goto aT
}
cc= *_i32(a,uint32(l0)+8)
cd=Fn31085(m,e,cc,0,0)
a=m.M
bl=cd
goto X
aV:if uint32(e+5)<=uint32(E){goto w
}
if uint32(E)<uint32(R){goto w
}
l=0
goto f
aU:if uint32(e+3)<=uint32(E){goto aZ
}
if!(uint32(E)<uint32(R)){l=0
goto f
}
aZ:be=int32(*_u16(a,uint32(e)+1))
bf=8
l=base.I32_extend16_s(be<<(uint(bf)%32)|int32(uint32(be)>>(uint(bf)%32)))
goto f
w:ak= *_i32(a,uint32(e)+1)
bg=8
l=int32(uint32((ak^base.I32_rotr(ak,int32(16)))&-16711936)>>(uint(bg)%32))^base.I32_rotr(ak,bg)
goto f
aW:bi=0
if bh==bi{l=bi
goto f
}
ci=int32(*_u8(a,uint32(R)))
l=ci|t<<8-63124
goto f
aX:bk= -2147483647
goto aY
P:return 0
}
func Fn31508(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,ck,b,U,aR,aS,bo,bp,F,bq,V,br,W,X,Y,bs int32
var aT,cl,Z,bt,aa,r,l,G,aU,aV,bu,ab,ac,bv,ad,ae int32
var af,bw,bx,aW,by,d,s,cm,bz,bA,H,ag,bB,aX,cn,ah int32
var bC,ai,t,n,I,aY,aZ,bD,aj,ak,bE,al,am,an,bF,bG int32
var a0,bH,J,bI,ao,u,co,bJ,v,ap,w,bK,cp,a1,a2,h int32
var x,i,o,a3,bL,cq,bM,K,L,N,bN,j,e,k,f,aq int32
var cr,bO,ar,as,at,bP,a4,cs,au,bQ,av,y,p,O,a5,a6 int32
var bR,aw,ax,bS,ay,az,aA,bT,bU,a7,bV,g,z,ct,bW,bX int32
var P,aB,bY,a8,cu,aC,bZ,aD,A,q,Q,a9,ba,b0,aE,aF int32
var b1,aG,aH,aI,b2,b3,bb,b4,R,b5,aJ,B,b6,b7,C,bc int32
var bd,be,aK,bf,b8,aL,bg,aM,cv,bh,bi,b9,ca,cb,cc,aN int32
var bj,bk,cd,cw,bl,aO,ce,S,aP,D,bm,cx,bn,cf,E,cg int32
var c int32
var ch,aQ,ci,cj,cy int64
T=0
ck=m.G0
b=ck-16
m.G0=b
U= *_i32(a,uint32(l0))
if uint32(l1)<=uint32(U){c=T
goto a
}
aR=int32(*_u8(a,uint32(U)))
switch aR-43{case 0,2:goto w
default:bp=aR
F=U
bq=1
}
x:V=0
if bp==46{goto y
}
*_i32(a,uint32(b)+8)=F
br=b+8
W=10
X=0
Y= *_i32(a,uint32(br))
if uint32(l1)<=uint32(Y){d=X
goto f
}
bs=int32(*_u8(a,uint32(Y)))
switch bs-43{case 0,2:goto z
default:Z=Y
bt=1
}
A:aa=base.I32_div_u_s(int32(2147483647),W)
if uint32(l1)<=uint32(Z){goto B
}
r=Z
l=X
G=0
C:aU=int32(*_u8(a,uint32(r)))
switch aU{case 0,9,10,12,13,32:ad=r
ae=l
af=G
goto g
default:}
if base.I32_extend8_s(aU)<0{ad=r
ae=l
af=G
goto g
}
aV=int32(*_i8(a,uint32(aU)+uint32(_consts[152])))
if uint32(W)<=uint32(aV){ad=r
ae=l
af=G
goto g
}
bu=1
if aa<l{ab=bu
ac=l
goto p
}
if l==aa{goto D
}
E:ab=G
ac=W*l+aV
p:bv=r+1
if bv!=l1{r=bv
l=ac
G=ab
goto C
}
ad=l1
ae=ac
af=ab
g:if af&255!=0{goto F
}
bw=ae
G:bx=ad
aW=bw
H: *_i32(a,uint32(br))=bx
if bt!=0{goto I
}
by=0-aW
J:d=by
f:s= *_i32(a,uint32(b)+8)
if F!=s{goto K
}
L:c=0
a:m.G0=b+16
return c
w:aS=U+1
if aS==l1{c=T
goto a
}
bo=int32(*_u8(a,uint32(aS)))
switch bo-43{case 0,2:c=T
goto a
default:bp=bo
F=aS
bq=base.B2i32(aR!=45)
goto x
}
q:bK=1
if uint32(l1)<=uint32(v){goto M
}
cp=int32(*_u8(a,uint32(v)))
if cp!=46{goto N
}
a1=1
a2=v+a1
if uint32(l1)<=uint32(a2){j=l2
e=a2
k=a1
f=V
goto b
}
h=l2
x=a2
i=a1
o=V
O:a3=int32(*_u8(a,uint32(x)))
switch a3{case 0,9,10,12,13,32:j=h
e=x
k=i
f=o
goto b
default:}
bL=base.I32_extend8_s(a3)
if bL<0{j=h
e=x
k=i
f=o
goto b
}
if uint32((bL-58)&255)<246{j=h
e=x
k=i
f=o
goto b
}
if 214748363<i{K=h
L=i
N=o
goto h
}
if 214748363<o{K=h
L=i
N=o
goto h
}
cq=int32(*_i8(a,uint32(a3)+uint32(_consts[152])))
bM=cq+o*10
if w!=0{goto r
}
if h<=0{goto r
}
K=h-1
L=i
N=bM
h:bN=x+1
if bN!=l1{h=K
x=bN
i=L
o=N
goto O
}
j=K
e=l1
k=L
f=N
b:aq=e+1
if uint32(l1)<=uint32(aq){C=j
bc=e
bd=ap
be=bK
goto i
}
cr=int32(*_u8(a,uint32(e)))
if cr|32!=101{C=j
bc=e
bd=ap
be=bK
goto i
}
*_i32(a,uint32(b)+12)=aq
bO=b+12
ar=10
as=0
at= *_i32(a,uint32(bO))
if uint32(l1)<=uint32(at){g=as
goto j
}
bP=int32(*_u8(a,uint32(at)))
switch bP-43{case 0,2:goto P
default:au=at
bQ=1
}
Q:av=base.I32_div_u_s(int32(2147483647),ar)
if uint32(l1)<=uint32(au){goto R
}
y=au
p=as
O=0
S:a5=int32(*_u8(a,uint32(y)))
switch a5{case 0,9,10,12,13,32:ay=y
az=p
aA=O
goto k
default:}
if base.I32_extend8_s(a5)<0{ay=y
az=p
aA=O
goto k
}
a6=int32(*_i8(a,uint32(a5)+uint32(_consts[152])))
if uint32(ar)<=uint32(a6){ay=y
az=p
aA=O
goto k
}
bR=1
if av<p{aw=bR
ax=p
goto s
}
if p==av{goto T
}
U:aw=O
ax=ar*p+a6
s:bS=y+1
if bS!=l1{y=bS
p=ax
O=aw
goto S
}
ay=l1
az=ax
aA=aw
k:if aA&255!=0{goto V
}
bT=az
W:bU=ay
a7=bT
X: *_i32(a,uint32(bO))=bU
if bQ!=0{goto Y
}
bV=0-a7
Z:g=bV
j:z= *_i32(a,uint32(b)+12)
if aq!=z{goto aa
}
ab:c=0
goto a
y:v=F
ap=T
w=0
goto q
z:aT=Y+1
if aT==l1{d=X
goto f
}
cl=int32(*_u8(a,uint32(aT)))
switch cl-43{case 0,2:d=X
goto f
default:Z=aT
bt=base.B2i32(bs!=45)
goto A
}
B:bx=Z
aW=0
goto H
D:if W*aa^2147483647<aV{ab=bu
ac=aa
goto p
}
goto E
F:bw=2147483647
goto G
I:by=aW
goto J
l:if ao==F{goto ac
}
co=base.B2i32(32767<u)
if 32767<u{goto ad
}
bJ=u<<16
ae:v=ao
ap=co
w=bJ
goto q
K:if uint32(l1)<=uint32(s){ao=s
u=d
goto l
}
cm=int32(*_u8(a,uint32(s)))
if cm!=35{ao=s
u=d
goto l
}
bz=s+1
*_i32(a,uint32(b)+8)=bz
bA=b+8
H=0
if uint32(d-37)<4294967261{J=H
goto c
}
ag= *_i32(a,uint32(bA))
if uint32(l1)<=uint32(ag){J=H
goto c
}
bB=int32(*_u8(a,uint32(ag)))
switch bB-43{case 0,2:goto af
default:ah=ag
bC=1
}
ag:ai=base.I32_div_u_s(int32(2147483647),d)
if uint32(l1)<=uint32(ah){goto ah
}
t=ah
n=H
I=0
ai:aY=int32(*_u8(a,uint32(t)))
switch aY{case 0,9,10,12,13,32:al=t
am=n
an=I
goto m
default:}
if base.I32_extend8_s(aY)<0{al=t
am=n
an=I
goto m
}
aZ=int32(*_i8(a,uint32(aY)+uint32(_consts[152])))
if uint32(d)<=uint32(aZ){al=t
am=n
an=I
goto m
}
bD=1
if ai<n{aj=bD
ak=n
goto t
}
if n==ai{goto aj
}
ak:aj=I
ak=d*n+aZ
t:bE=t+1
if bE!=l1{t=bE
n=ak
I=aj
goto ai
}
al=l1
am=ak
an=aj
m:if an&255!=0{goto al
}
bF=am
am:bG=al
a0=bF
an: *_i32(a,uint32(bA))=bG
if bC!=0{goto ao
}
bH=0-a0
ap:J=bH
c:bI= *_i32(a,uint32(b)+8)
if bz!=bI{ao=bI
u=J
goto l
}
goto L
af:aX=ag+1
if aX==l1{J=H
goto c
}
cn=int32(*_u8(a,uint32(aX)))
switch cn-43{case 0,2:J=H
goto c
default:ah=aX
bC=base.B2i32(bB!=45)
goto ag
}
ah:bG=ah
a0=0
goto an
aj:if d*ai^2147483647<aZ{aj=bD
ak=ai
goto t
}
goto ak
al:bF=2147483647
goto am
ao:bH=a0
goto ap
ac:c=0
goto a
ad:bJ=u
goto ae
M:j=l2
e=v
k=1
f=V
goto b
N:j=l2
e=v
k=1
f=V
goto b
r:K=h
L=i*10
N=bM
goto h
i: *_i32(a,uint32(l0))=bc
aK=0
if w|f==aK{c=aK
goto a
}
bf=2147483647
if bd!=0{E=bf
goto d
}
if be==0{c=aK
goto a
}
if 0<C{goto aq
}
if 0<=C{S=k
aP=w
D=f
goto u
}
cc=C
aN=k
bj=w
bk=f
ar:cd=base.I32_div_s(bj,int32(10))
if aN<=214748363{goto as
}
cw=base.I32_div_s(bk,int32(10))
bl=aN
aO=cw
at:if base.B2i32(aO==0)&base.B2i32(4294967277<=uint32(bj-10))!=0{c=aK
goto a
}
ce=cc+1
if ce!=0{cc=ce
aN=bl
bj=cd
bk=aO
goto ar
}
S=bl
aP=cd
D=aO
u:if D==0{goto au
}
bm=0
ch=base.I64_extend_i32_s(S)
cx=base.B2i32(S<bm)
if S<bm{goto av
}
aQ=ch
aw:if aQ==0{goto ax
}
ci=base.I64_extend_i32_s(D)
if D<0{goto ay
}
cj=ci
az:cy=base.I64_div_u_s(cj<<16+int64(uint64(aQ)>>1),aQ)
bn=base.I32_wrap_i64(cy)
aA:if base.B2i32(D<0)^cx!=0{goto aB
}
cf=bn
aC:E=cf+aP
d:if bq!=0{goto aD
}
cg=0-E
aE:c=cg
goto a
P:a4=at+1
if a4==l1{g=as
goto j
}
cs=int32(*_u8(a,uint32(a4)))
switch cs-43{case 0,2:g=as
goto j
default:au=a4
bQ=base.B2i32(bP!=45)
goto Q
}
R:bU=au
a7=0
goto X
T:if ar*av^2147483647<a6{aw=bR
ax=av
goto s
}
goto U
V:bT=2147483647
goto W
Y:bV=a7
goto Z
n:if aJ==aq{goto aF
}
if 1001<=B{goto aG
}
b6=ap
aH:if uint32(B+1000)<2001{goto aI
}
b7=0
aJ:C=b7+j
bc=aJ
bd=b6
be=base.B2i32(-1001<B)
goto i
aa:if uint32(l1)<=uint32(z){aJ=z
B=g
goto n
}
ct=int32(*_u8(a,uint32(z)))
if ct!=35{aJ=z
B=g
goto n
}
bW=z+1
*_i32(a,uint32(b)+12)=bW
bX=b+12
P=0
if uint32(g-37)<4294967261{R=P
goto e
}
aB= *_i32(a,uint32(bX))
if uint32(l1)<=uint32(aB){R=P
goto e
}
bY=int32(*_u8(a,uint32(aB)))
switch bY-43{case 0,2:goto aK
default:aC=aB
bZ=1
}
aL:aD=base.I32_div_u_s(int32(2147483647),g)
if uint32(l1)<=uint32(aC){goto aM
}
A=aC
q=P
Q=0
aN:a9=int32(*_u8(a,uint32(A)))
switch a9{case 0,9,10,12,13,32:aG=A
aH=q
aI=Q
goto o
default:}
if base.I32_extend8_s(a9)<0{aG=A
aH=q
aI=Q
goto o
}
ba=int32(*_i8(a,uint32(a9)+uint32(_consts[152])))
if uint32(g)<=uint32(ba){aG=A
aH=q
aI=Q
goto o
}
b0=1
if aD<q{aE=b0
aF=q
goto v
}
if q==aD{goto aO
}
aP:aE=Q
aF=g*q+ba
v:b1=A+1
if b1!=l1{A=b1
q=aF
Q=aE
goto aN
}
aG=l1
aH=aF
aI=aE
o:if aI&255!=0{goto aQ
}
b2=aH
aR:b3=aG
bb=b2
aS: *_i32(a,uint32(bX))=b3
if bZ!=0{goto aT
}
b4=0-bb
aU:R=b4
e:b5= *_i32(a,uint32(b)+12)
if bW!=b5{aJ=b5
B=R
goto n
}
goto ab
aK:a8=aB+1
if a8==l1{R=P
goto e
}
cu=int32(*_u8(a,uint32(a8)))
switch cu-43{case 0,2:R=P
goto e
default:aC=a8
bZ=base.B2i32(bY!=45)
goto aL
}
aM:b3=aC
bb=0
goto aS
aO:if g*aD^2147483647<ba{aE=b0
aF=aD
goto v
}
goto aP
aQ:b2=2147483647
goto aR
aT:b4=bb
goto aU
aF:c=0
goto a
aG:b6=1
goto aH
aI:b7=B
goto aJ
aq:b8=C+1
aL=k
bg=w
aM=f
aV:if 214748363<bg{E=bf
goto d
}
if 214748364<=aM{goto aW
}
bh=aL
bi=aM*10
aX:b9=bg*10
ca=1
cb=b8-ca
if ca<cb{b8=cb
aL=bh
bg=b9
aM=bi
goto aV
}
S=bh
aP=b9
D=bi
goto u
aW:if aL==1{E=bf
goto d
}
cv=base.I32_div_s(aL,int32(10))
bh=cv
bi=aM
goto aX
as:bl=aN*10
aO=bk
goto at
au:E=aP
goto d
av:aQ=0-ch
goto aw
ax:bn=2147483647
goto aA
ay:cj=0-ci
goto az
aB:cf=bm-bn
goto aC
aD:cg=E
goto aE
}
func Fn31569(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,h,i,b,j,k,l,n,o,p,c,q,d,r,e,f int32
var s,t,u,v,w,x int32
var y int64
g=m.G0
h=m.G4
if g-h<65536{goto c
}
i=m.G0
b=i-16
m.G0=b
j=int32(*_u8(a,uint32(l0)+uint32(_consts[153])))
if j!=0{goto d
}
e: *_i32(a,uint32(l0)+uint32(_consts[156]))=l2
*_i32(a,uint32(l0)+uint32(_consts[159]))=l1
*_i32(a,uint32(l0)+uint32(_consts[155]))=l1
*_i32(a,uint32(l0)+uint32(_consts[160]))=l2
r=1
*_u8(a,uint32(l0)+uint32(_consts[161]))=uint8(r)
e=l0+8
f= *_i32(a,uint32(l0)+uint32(_consts[162]))
s=int32(*_u8(a,uint32(l0)+20))
if s!=0{goto f
}
b:u= *_i32(a,uint32(l0)+uint32(_consts[163]))
v= *_i32(a,uint32(l0)+uint32(_consts[164]))
w= *_i32(a,uint32(l0)+uint32(_consts[165]))
Fn31578(m,e,u,v,f,w,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
g:base.MemoryCopy(m,l0+3876,e,int32(3868))
m.G0=b+16
return
c:base.Wasm_trap_unreachable()
for{}
d:k=1
*_u8(a,uint32(l0)+uint32(_consts[154]))=uint8(k)
l= *_i32(a,uint32(l0)+uint32(_consts[155]))
n= *_i32(a,uint32(l0)+uint32(_consts[156]))
Fn31570(m,l0,l,n)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if p!=0{goto h
}
i:d=0
*_u8(a,uint32(l0)+uint32(_consts[157]))=uint8(d)
*_u16(a,uint32(l0)+uint32(_consts[153]))=uint16(d)
goto e
a:return
h:y= *_i64(a,uint32(l0)+uint32(_consts[158]))
*_i64(a,uint32(b)+8)=y
c=8
Fn31572(m,l0,l0+c,l0+11700,b+c,1)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto i
f:t=int32(*_u8(a,uint32(f)+5))
if t==0{goto g
}
goto b
goto b
}
func Fn31570(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aG,b,aH,aI,aJ,s,t,u,c,E,F,aK,v,aL,G,e int32
var H,aM,o,w,g,I,aN,J,aO,K,L,aP,N,aQ,aR,O int32
var P,aS,Q,f,R,aT,x,S,aU,h,aV,d,aW,aX,aY,aZ int32
var T,a0,l,y,p,z,A,a1,U,n,q,B,a2,V,W,X int32
var a3,Y,C,a4,a5,D,a6,r,a7,Z,a8,a9,ba,bb,bc,aa int32
var bd,be,bf,bg,bh,bi,bj int32
var ab,ac,ad,ae,bk,bl,af,ag,ah,ai,aj,bm,bn,ak,al,am int64
var an,ao,bo,bp,ap,aq,ar,as,at,bq,br,au,bs,bt,bu,bv int64
var av,bw,aw,bx,ax,ay,by,az,i,j,k,aA,aB,aC,bz,aD int64
var bA,aE,bB,aF,bC,bD,bE,bF,bG int64
aG=m.G0
b=aG-80
m.G0=b
aH= *_i32(a,uint32(l0)+uint32(_consts[162]))
aI=int32(*_u8(a,uint32(aH)+5))
if aI!=0{goto i
}
s=0
j:t= *_i32(a,uint32(l0)+uint32(_consts[160]))
u= *_i32(a,uint32(l0)+uint32(_consts[159]))
if u!=l1{goto c
}
if l2!=t{goto c
}
if s==0{goto k
}
c:c=b+36
E=b+32
F=0
*_i32(a,uint32(E))=F
*_i32(a,uint32(c))=F
aK=int32(*_u8(a,uint32(l0)+uint32(_consts[166])))
if aK!=0{goto l
}
m:R= *_i32(a,uint32(b)+36)
aT= *_i32(a,uint32(l0)+uint32(_consts[159]))
x=R+aT
*_i32(a,uint32(b)+24)=x
S= *_i32(a,uint32(b)+32)
aU= *_i32(a,uint32(l0)+uint32(_consts[160]))
h=S+aU
*_i32(a,uint32(b)+28)=h
*_i32(a,uint32(b)+20)=l2+S
*_i32(a,uint32(b)+16)=l1+R
aV=int32(*_u8(a,uint32(l0)+uint32(_consts[161])))
if aV!=0{goto n
}
o:bc=int32(*_u8(a,uint32(l0)+uint32(_consts[157])))
if bc!=0{goto p
}
q: *_i32(a,uint32(l0)+uint32(_consts[167]))=2
be=1
*_u8(a,uint32(l0)+uint32(_consts[157]))=uint8(be)
bF= *_i64(a,uint32(b)+24)
*_i64(a,uint32(l0)+uint32(_consts[168]))=bF
bG= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+uint32(_consts[169]))=bG
if s!=0{goto r
}
d: *_i32(a,uint32(l0)+uint32(_consts[160]))=l2
*_i32(a,uint32(l0)+uint32(_consts[159]))=l1
k:m.G0=b+80
return
i:aJ=int32(*_u8(a,uint32(l0)+uint32(_consts[154])))
s=base.B2i32(aJ==0)
goto j
l:v=l2-t
aL= *_i32(a,uint32(l0))
G=int32(*_u8(a,uint32(aL)+236))
if G!=0{goto s
}
e=v
t:H= *_i32(a,uint32(l0)+4)
aM= *_i32(a,uint32(H)+16)
o=16
w=l1-u
*_i32(a,uint32(H)+16)=aM+(v>>(uint(o)%32)*(u>>(uint(o)%32))-w>>(uint(o)%32)*(t>>(uint(o)%32)))
if G!=0{goto u
}
g=w
v:if 0<=g{goto w
}
K=0
L=K-g
if K<=e{goto x
}
if 0-e<<1<L{goto y
}
O= *_i32(a,uint32(l0)+uint32(_consts[170]))
P=0
if P-g<<1<P-e{goto z
}
aq=base.I64_extend_i32_s(O)* -45874
ar=63
as=32768
at=16
bq=int64(uint64(aq+aq>>(uint(ar)%64)+as)>>(uint(at)%64))
*_u32(a,uint32(c))=uint32(bq)
br=int64(*_i32(a,uint32(l0)+uint32(_consts[171])))
au=br*111411
f=base.I32_wrap_i64(int64(uint64(au+au>>(uint(ar)%64)+as)>>(uint(at)%64)))
a: *_i32(a,uint32(E))=f
goto m
s:e=0-v
goto t
e:Q=0
*_i32(a,uint32(c))=Q
f=Q
goto a
u:g=0-w
goto v
w:if 0<=e{goto A
}
if 0-e<<1<g{goto e
}
J= *_i32(a,uint32(l0)+uint32(_consts[170]))
if g<<1<0-e{goto B
}
ag=base.I64_extend_i32_s(J)* -45874
ah=63
ai=32768
aj=16
bm=int64(uint64(ag+ag>>(uint(ah)%64)+ai)>>(uint(aj)%64))
*_u32(a,uint32(c))=uint32(bm)
bn=int64(*_i32(a,uint32(l0)+uint32(_consts[171])))
ak=bn*19661
f=base.I32_wrap_i64(int64(uint64(ak+ak>>(uint(ah)%64)+ai)>>(uint(aj)%64)))
goto a
A:if e<<1<g{goto e
}
I= *_i32(a,uint32(l0)+uint32(_consts[170]))
if!(g<<1<e){ab=base.I64_extend_i32_s(I)*45875
ac=63
ad=32768
ae=16
bk=int64(uint64(ab+ab>>(uint(ac)%64)+ad)>>(uint(ae)%64))
*_u32(a,uint32(c))=uint32(bk)
bl=int64(*_i32(a,uint32(l0)+uint32(_consts[171])))
af=bl*19661
f=base.I32_wrap_i64(int64(uint64(af+af>>(uint(ac)%64)+ad)>>(uint(ae)%64)))
goto a
}
*_i32(a,uint32(c))=I
aN= *_i32(a,uint32(l0)+uint32(_consts[171]))
f=aN
goto a
B: *_i32(a,uint32(c))=0-J
aO= *_i32(a,uint32(l0)+uint32(_consts[171]))
f=aO
goto a
x:if e<<1<L{goto C
}
N= *_i32(a,uint32(l0)+uint32(_consts[170]))
if 0-g<<1<e{goto D
}
al=base.I64_extend_i32_s(N)*45875
am=63
an=32768
ao=16
bo=int64(uint64(al+al>>(uint(am)%64)+an)>>(uint(ao)%64))
*_u32(a,uint32(c))=uint32(bo)
bp=int64(*_i32(a,uint32(l0)+uint32(_consts[171])))
ap=bp*111411
f=base.I32_wrap_i64(int64(uint64(ap+ap>>(uint(am)%64)+an)>>(uint(ao)%64)))
goto a
C: *_i32(a,uint32(c))=0
aP= *_i32(a,uint32(l0)+uint32(_consts[171]))
f=aP<<1
goto a
D: *_i32(a,uint32(c))=N
aQ= *_i32(a,uint32(l0)+uint32(_consts[171]))
f=aQ
goto a
y: *_i32(a,uint32(c))=0
aR= *_i32(a,uint32(l0)+uint32(_consts[171]))
f=aR<<1
goto a
z: *_i32(a,uint32(c))=0-O
aS= *_i32(a,uint32(l0)+uint32(_consts[171]))
f=aS
goto a
n: *_i32(a,uint32(b)+72)=1
bs= *_i64(a,uint32(l0)+uint32(_consts[172]))
*_i64(a,uint32(b)+40)=bs
d=l0+8
aW=int32(*_u8(a,uint32(l0)+20))
if aW==0{goto E
}
F:bt=int64(*_i32(a,uint32(l0)+uint32(_consts[173])))
bu=int64(*_i32(a,uint32(l0)+uint32(_consts[174])))
T= *_i32(a,uint32(d)+20)
if T!=0{goto G
}
H:bv=int64(*_i32(a,uint32(d)+16))
av=bv*base.I64_extend_i32_s(h)
D=base.I32_wrap_i64(int64(uint64(av+av>>63+32768)>>16))
f:a6= *_i32(a,uint32(l0)+uint32(_consts[175]))
ay=base.I64_extend_i32_s(D)
r= *_i32(a,uint32(l0))
by=int64(*_i32(a,uint32(r)+72))
az=ay*by
i=63
j=32768
k=16
aA=bu*base.I64_extend_i32_s(h)
aB=bt*base.I64_extend_i32_s(x)
aC=base.I64_extend32_s(int64(uint64(aA+aA>>(uint(i)%64)+j)>>(uint(k)%64))+int64(uint64(aB+aB>>(uint(i)%64)+j)>>(uint(k)%64)))
bz=int64(*_i32(a,uint32(r)+64))
aD=aC*bz
*_i32(a,uint32(b)+48)=a6+base.I32_wrap_i64(int64(uint64(az+az>>(uint(i)%64)+j)>>(uint(k)%64)))+base.I32_wrap_i64(int64(uint64(aD+aD>>(uint(i)%64)+j)>>(uint(k)%64)))
a7= *_i32(a,uint32(l0)+uint32(_consts[176]))
bA=int64(*_i32(a,uint32(r)+68))
aE=aC*bA
bB=int64(*_i32(a,uint32(r)+76))
aF=bB*ay
*_i32(a,uint32(b)+52)=a7+base.I32_wrap_i64(int64(uint64(aE+aE>>(uint(i)%64)+j)>>(uint(k)%64)))+base.I32_wrap_i64(int64(uint64(aF+aF>>(uint(i)%64)+j)>>(uint(k)%64)))
Z= *_i32(a,uint32(l0)+4)
a8= *_i32(a,uint32(Z))
m.T0[a8].(func(*base.Module,int32,int32))(m,Z,b+40)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
*_i64(a,uint32(l0)+uint32(_consts[177]))=base.I64_extend_i32_u(x)|base.I64_extend_i32_u(h)<<32
bC= *_i64(a,uint32(b)+48)
*_i64(a,uint32(l0)+uint32(_consts[172]))=bC
ba=1
*_u8(a,uint32(l0)+uint32(_consts[153]))=uint8(ba)
bb=0
*_u8(a,uint32(l0)+uint32(_consts[161]))=uint8(bb)
bD= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0)+uint32(_consts[158]))=bD
goto o
E:aX= *_i32(a,uint32(l0)+uint32(_consts[155]))
aY= *_i32(a,uint32(l0)+uint32(_consts[156]))
Fn31569(m,l0,aX,aY)
a=m.M
aZ=m.ExcPending
if aZ==0{goto F
}
b:return
I:l= *_i32(a,uint32(d)+24)
y=T-1
if uint32(y)<uint32(l){goto J
}
p=y
K:if uint32(y)<=uint32(l){n=p
goto g
}
z=l*20+d+56
A=l
L:a1= *_i32(a,uint32(z))
if a1<=h{goto M
}
n=A
g:if n!=0{goto N
}
O:W=0
*_i32(a,uint32(d)+24)=W
X= *_i32(a,uint32(d)+36)
if X<=h{Y=W
goto h
}
a3= *_i32(a,uint32(d)+40)
bw=int64(*_i32(a,uint32(d)+16))
aw=bw*base.I64_extend_i32_s(h-X)
D=a3+base.I32_wrap_i64(int64(uint64(aw+aw>>63+32768)>>16))
goto f
G:a0=int32(*_u8(a,uint32(d)+13))
if a0!=0{goto I
}
goto H
J:p=l
goto K
M:U=A+1
if U!=p{z=z+20
A=U
goto L
}
n=p
goto g
h:C=d+Y*20
a4= *_i32(a,uint32(C)+40)
bx=int64(*_i32(a,uint32(C)+44))
a5= *_i32(a,uint32(C)+36)
ax=bx*base.I64_extend_i32_s(h-a5)
D=a4+base.I32_wrap_i64(int64(uint64(ax+ax>>63+32768)>>16))
goto f
P: *_i32(a,uint32(d)+24)=q
Y=q
goto h
N:q=n
B=n*20+d+36
Q:a2= *_i32(a,uint32(B))
if a2<=h{goto P
}
V=q-1
if V!=0{q=V
B=B-20
goto Q
}
goto O
p:bE= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+8)=bE
aa=8
Fn31572(m,l0,l0+aa,b+24,b+aa,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
goto q
r:bf= *_i32(a,uint32(l0)+uint32(_consts[163]))
bg= *_i32(a,uint32(l0)+uint32(_consts[164]))
bh= *_i32(a,uint32(l0)+uint32(_consts[162]))
bi= *_i32(a,uint32(l0)+uint32(_consts[165]))
Fn31578(m,l0+8,bf,bg,bh,bi,0)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
goto d
goto d
}
func Fn31689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aF,aG,aH,h,aI,aJ,aK,aL,L,aM,N,e,b,l,O,n int32
var o,p,q,P,r,Q,s,R,S,T,U,i,V,W,X,Y int32
var aN,Z,t,aO,aa,ab,ac,aP,ad,f,c,u,ae,v,w,x int32
var y,af,z,ag,A,ah,ai,aj,ak,j,al,am,an,ao,aQ,ap int32
var aR,B,C,aq,aS,ar,g,d,D,as,E,F,G,H,at,I int32
var au,J,av,aw,ax,ay,k,az,aA,aB,aC,aT,aD,aU,aE,K int32
var aV,aW int32
aF=m.G0
aG=m.G4
if aF-aG<65536{goto a
}
aH=m.G0
h=aH-16
m.G0=h
aI=int32(*_u8(a,uint32(l0)+140))
if aI&8!=0{goto b
}
c: *_i32(a,uint32(l0)+8)=l1
L=int32(*_u8(a,uint32(l0)+124))
if L==127{goto d
}
t=L
e: *_u8(a,uint32(l0)+101)=uint8(t)
*_i32(a,uint32(l0)+12)=l2
aO=int32(*_u8(a,uint32(l0)+140))
aa=aO& -12
*_u8(a,uint32(l0)+140)=uint8(aa)
ab=l0+100
ac=t+1
if ac&255==127{goto f
}
B=aa
C=ac
g: *_u8(a,uint32(l0)+140)=uint8(B)
*_u8(a,uint32(l0)+102)=uint8(C)
*_i32(a,uint32(l0)+24)=l3
aq=C+1
if aq&255==127{goto h
}
aE=B
K=aq
i: *_u8(a,uint32(l0)+105)=uint8(K)
aV=aE&244
*_u8(a,uint32(l0)+140)=uint8(aV)
aW=K+1
*_u8(a,uint32(l0)+124)=uint8(aW)
m.G0=h+16
return
a:base.Wasm_trap_unreachable()
for{}
b: *_i32(a,uint32(h)+12)=0
aJ= *_i32(a,uint32(l0))
aK= *_i32(a,uint32(aJ)+128)
m.T0[aK].(func(*base.Module,int32,int32))(m,l0,h+12)
a=m.M
aL=m.ExcPending
if aL==0{goto c
}
return
d:aM=1
*_u8(a,uint32(l0)+124)=uint8(aM)
N=0
j:e=int32(*_i8(a,uint32(l0)+124))
b=0
l=127
O= -1
k:n=l0+b
o=int32(*_i8(a,uint32(n+102)))
p=int32(*_i8(a,uint32(n+101)))
q=int32(*_i8(a,uint32(n+100)))
P=base.B2i32(e<q)&base.B2i32(q<l)
if P!=0{goto l
}
r=l
m:Q=base.B2i32(e<p)&base.B2i32(p<r)
if Q!=0{goto n
}
s=r
o:R=base.B2i32(e<o)&base.B2i32(o<s)
if R!=0{goto p
}
S=s
q:if P!=0{goto r
}
T=O
s:if Q!=0{goto t
}
U=T
u:if R!=0{goto v
}
i=U
w:V=b+3
if V!=24{b=V
l=S
O=i
goto k
}
if i<0{Z=e
goto x
}
W=1
X=e+W
*_u8(a,uint32(l0)+124)=uint8(X)
*_u8(a,uint32(i+(l0+100)))=uint8(X)
Y=N+W
if Y!=24{N=Y
goto j
}
aN=int32(*_u8(a,uint32(l0)+124))
Z=aN
x:t=Z+1
goto e
l:r=q
goto m
n:s=p
goto o
p:S=o
goto q
r:T=b
goto s
t:U=b+1
goto u
v:i=b+2
goto w
f:aP=1
*_u8(a,uint32(l0)+124)=uint8(aP)
ad=0
y:f=int32(*_i8(a,uint32(l0)+124))
c=0
u=127
ae= -1
z:v=l0+c
w=int32(*_i8(a,uint32(v+102)))
x=int32(*_i8(a,uint32(v+101)))
y=int32(*_i8(a,uint32(v+100)))
af=base.B2i32(f<y)&base.B2i32(y<u)
if af!=0{goto A
}
z=u
B:ag=base.B2i32(f<x)&base.B2i32(x<z)
if ag!=0{goto C
}
A=z
D:ah=base.B2i32(f<w)&base.B2i32(w<A)
if ah!=0{goto E
}
ai=A
F:if af!=0{goto G
}
aj=ae
H:if ag!=0{goto I
}
ak=aj
J:if ah!=0{goto K
}
j=ak
L:al=c+3
if al!=24{c=al
u=ai
ae=j
goto z
}
if j<0{ap=f
goto M
}
am=1
an=f+am
*_u8(a,uint32(l0)+124)=uint8(an)
*_u8(a,uint32(j+ab))=uint8(an)
ao=ad+am
if ao!=24{ad=ao
goto y
}
aQ=int32(*_u8(a,uint32(l0)+124))
ap=aQ
M:aR=int32(*_u8(a,uint32(l0)+140))
B=aR& -12
C=ap+1
goto g
A:z=y
goto B
C:A=x
goto D
E:ai=w
goto F
G:aj=c
goto H
I:ak=c+1
goto J
K:j=c+2
goto L
h:aS=1
*_u8(a,uint32(l0)+124)=uint8(aS)
ar=0
N:g=int32(*_i8(a,uint32(l0)+124))
d=0
D=127
as= -1
O:E=l0+d
F=int32(*_i8(a,uint32(E+102)))
G=int32(*_i8(a,uint32(E+101)))
H=int32(*_i8(a,uint32(E+100)))
at=base.B2i32(g<H)&base.B2i32(H<D)
if at!=0{goto P
}
I=D
Q:au=base.B2i32(g<G)&base.B2i32(G<I)
if au!=0{goto R
}
J=I
S:av=base.B2i32(g<F)&base.B2i32(F<J)
if av!=0{goto T
}
aw=J
U:if at!=0{goto V
}
ax=as
W:if au!=0{goto X
}
ay=ax
Y:if av!=0{goto Z
}
k=ay
aa:az=d+3
if az!=24{d=az
D=aw
as=k
goto O
}
if k<0{aD=g
goto ab
}
aA=1
aB=g+aA
*_u8(a,uint32(l0)+124)=uint8(aB)
*_u8(a,uint32(k+ab))=uint8(aB)
aC=ar+aA
if aC!=24{ar=aC
goto N
}
aT=int32(*_u8(a,uint32(l0)+124))
aD=aT
ab:aU=int32(*_u8(a,uint32(l0)+140))
aE=aU
K=aD+1
goto i
P:I=H
goto Q
R:J=G
goto S
T:aw=F
goto U
V:ax=d
goto W
X:ay=d+1
goto Y
Z:k=d+2
goto aa
}
func Fn32005(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var N,b,O,P,s,t,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,u,ad,ae,af,ag,ah,i,e,v,ai,aj,ak,al int32
var am,j,an,k,f,l,ao,ap,aq,ar,as,at,au,av,aw,ax int32
var ay,az,aA,w,aB,aC,x,y,z,A,n,B,C,D,o,p int32
var aD,E,F,aE,aF,q,aG,aH,r,G,aI,H,I,aJ,aK,aL int32
var aM,aN,J,aO,aP,aQ,aR,aS,aT,c,g,K,aU,aV,aW,aX int32
var d,h,L,aY,aZ,a0,a1,a2,a3,a4,a5 int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=R,T,ab,ae,ag,aj,al,at,ax,az,aG,aJ,aM,aQ,aS,a2
_=a4
N=m.G0
b=N-288
m.G0=b
O= *_i32(a,uint32(l4))
if 0<O{goto f
}
s=2
*_u16(a,uint32(b)+228)=uint16(s)
t=26254004
*_i32(a,uint32(b)+224)=t
*_u16(a,uint32(b)+164)=uint16(s)
*_i32(a,uint32(b)+160)=t
if l2==0{goto c
}
Q=2
*_u16(a,uint32(b)+16)=uint16(Q)
*_i32(a,uint32(b)+12)=26254004
R=Fn35529(m,b+224,b+12)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn35521(m,b+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+156)=0
V= *_i32(a,uint32(l1)+44)
W= *_i32(a,uint32(l1)+48)
X=Fn32003(m,l1,V,l2,W,l4,b+156)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l4))
if 0<Z{goto g
}
ab=Fn35527(m,b+160,X)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
u= *_i32(a,uint32(b)+156)
Fn32004(m,b+12,l1,b+160,u,l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn35529(m,b+224,b+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn35521(m,b+12)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
i= *_i32(a,uint32(l1)+48)
e= *_i32(a,uint32(i)+4)
if e==0{goto h
}
v=24576
if l2&v!=v{f=e
l=i
goto e
}
if e&24576!=16384{f=e
l=i
goto e
}
Fn32004(m,b+12,l1,b+224,u,l3|1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn35529(m,b+224,b+12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn35521(m,b+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
j= *_i32(a,uint32(l1)+48)
an= *_i32(a,uint32(j)+4)
k=an& -16385
*_i32(a,uint32(j)+4)=k
if k==0{goto c
}
f=k
l=j
e:ao= *_i32(a,uint32(l1)+44)
ap=Fn32003(m,l1,ao,f,l,l4,b+156)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l4))
if 0<ar{goto i
}
at=Fn35527(m,b+160,ap)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+156)
Fn32004(m,b+12,l1,b+160,av,l3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35529(m,b+160,b+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35521(m,b+12)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
w=0
aB= *_i32(a,uint32(l1)+48)
aC= *_i32(a,uint32(aB)+4)
x=f&(aC^ -1)
if x!=0{goto j
}
o=w
k:p=l1+56+o<<6
aD= *_i32(a,uint32(p)+8)
E=int32(*_i16(a,uint32(p)+4))
if E<0{goto l
}
F=E>>5
m:if F==0{goto c
}
aE=2
*_u16(a,uint32(b)+96)=uint16(aE)
*_i32(a,uint32(b)+92)=26254004
aF=39
*_u16(a,uint32(b)+12)=uint16(aF)
q=0
aG=Fn35518(m,b+92,q,q,b+12,q,1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
r=l1+1080+o*192
G=0
aI= *_i32(a,uint32(r)+8)
H=int32(*_i16(a,uint32(r)+4))
if H<G{goto n
}
I=H>>5
o:aJ=Fn35560(m,b+92,r,G,I)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=39
*_u16(a,uint32(b)+12)=uint16(aL)
aM=Fn35502(m,b+92,b+12,0,1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+88)=b+92
*_i32(a,uint32(b)+84)=b+160
*_i32(a,uint32(b)+80)=b+224
J=2
*_u16(a,uint32(b)+20)=uint16(J)
*_i32(a,uint32(b)+16)=26254004
Fn34828(m,b+12,p,J,3,l4)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn34832(m,b+12,b+80,3,b+224,l4)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn34827(m,b+12)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn35521(m,b+92)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c:c=b+224
*_i32(a,uint32(l0))=26254004
g=int32(*_i16(a,uint32(c)+4))
*_u16(a,uint32(l0)+4)=uint16(g)
if g&2!=0{goto p
}
aU= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0)+16)=aU
aV= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+12)=aV
if g<0{goto q
}
r:aX=1
*_u16(a,uint32(c)+4)=uint16(aX)
*_i64(a,uint32(c)+12)=0
b:a2=Fn35521(m,b+160)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn35521(m,b+224)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
s:m.G0=b+288
return
f:P=2
*_u16(a,uint32(l0)+4)=uint16(P)
*_i32(a,uint32(l0))=26254004
goto s
h:d=b+224
*_i32(a,uint32(l0))=26254004
h=int32(*_i16(a,uint32(d)+4))
*_u16(a,uint32(l0)+4)=uint16(h)
if h&2!=0{goto t
}
aY= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l0)+16)=aY
aZ= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l0)+12)=aZ
if h<0{goto u
}
v:a1=1
*_u16(a,uint32(d)+4)=uint16(a1)
*_i64(a,uint32(d)+12)=0
d:goto b
a:return
g:aa=2
*_u16(a,uint32(l0)+4)=uint16(aa)
*_i32(a,uint32(l0))=26254004
goto b
i:as=2
*_u16(a,uint32(l0)+4)=uint16(as)
*_i32(a,uint32(l0))=26254004
goto b
j:y=w
z=x
w:A=1
n=y+A
B=z>>(uint(A)%32)
if B!=0{y=n
z=B
goto w
}
C=16
if uint32(C)<=uint32(n){goto x
}
D=n
y:o=D-1
goto k
x:D=C
goto y
l:F=aD
goto m
n:I=aI
goto o
p:if l0==c{goto b
}
K=g>>5<<1
if K==0{goto b
}
base.MemoryCopy(m,l0+6,b+230,K)
goto b
q:aW= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+8)=aW
goto r
t:if l0==d{goto d
}
L=h>>5<<1
if L==0{goto d
}
base.MemoryCopy(m,l0+6,b+230,L)
goto d
u:a0= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+8)=a0
goto v
}
func Fn32015(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var a3,a4,a5,d,aj,a6,b,A,ak,al,B,am,C,an,ao,D int32
var ap,E,aq,F,G,ar,H,as,at,f,g,i,o,a7,I,r int32
var s,J,au,K,av,aw,L,t,u,N,ax,ay,az,O,v,P int32
var aA,Q,aB,aC,R,h,j,S,aD,aE,a8,p,a9,ba,aF,bb int32
var bc,bd,be,aG,bf,aH,bg,bh,bi,aI,bj,bk,bl,bm,aJ,bn int32
var bo,bp,bq,br,bs,aK,c,bt,bu,bv,bw,l,aL,aM,aN,aO int32
var w,aP,T,U,aQ,V,bx,by,aR,W,aS,X,Y,aT,bz,Z int32
var aa,ab,x,ac,bA,bB,aU,aV,ad,ae,af,ag,aW,ah,aX,bC int32
var aY,bD,bE,aZ,q,bF,bG,bH,bI,e,k,bJ,y,bK,bL,bM int32
var bN,bO,n,z,a0,bP,bQ,bR,a1,ai,bS,bT,bU,bV,bW,bX int32
var bY,bZ,a2,b0,b1,b2,b3,b4,b5 int32
var b6,b7,b8,b9,ca,cb,cc,cd,ce,cf int64
_,_,_,_,_=bU,bX,b0,b2,b4
a3=m.G0
a4=m.G4
if a3-a4<65536{goto n
}
a5=m.G0
d=a5-176
m.G0=d
aj=d+168
a6=m.G0
b=a6-32
m.G0=b
A=24
if(b^l1)&3!=0{goto o
}
if l1&3==0{goto p
}
ak=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(b))=uint8(ak)
if ak==0{goto q
}
al=1
B=b+al
am=23
C=l1+al
if C&3==0{goto r
}
an=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(an)
if an==0{h=am
j=B
goto c
}
ao=2
D=b+ao
ap=22
E=l1+ao
if E&3==0{goto s
}
aq=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(D))=uint8(aq)
if aq==0{h=ap
j=D
goto c
}
F=3
G=b+F
ar=21
H=l1+F
if H&F==0{goto t
}
as=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(G))=uint8(as)
if as==0{h=ar
j=G
goto c
}
at=4
f=20
g=b+at
i=l1+at
o=1
d:if o==0{R=g
goto i
}
a7=int32(*_u8(a,uint32(i)))
if a7==0{goto u
}
if uint32(f)<4{t=f
u=g
N=i
goto j
}
I=f
r=g
s=i
v:J= *_i32(a,uint32(s))
au= -2139062144
if(16843008-J|J)&au!=au{ax=I
ay=r
az=s
goto w
}
*_i32(a,uint32(r))=J
K=4
av=r+K
aw=s+K
L=I-K
if 3<uint32(L){I=L
r=av
s=aw
goto v
}
t=L
u=av
N=aw
j:if t==0{R=u
goto i
}
ax=t
ay=u
az=N
w:O=ax
v=ay
P=az
x:aA=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(v))=uint8(aA)
if aA==0{goto y
}
Q=1
aB=v+Q
aC=O-Q
if aC!=0{O=aC
v=aB
P=P+Q
goto x
}
R=aB
i:h=0
j=R
c:if h!=0{goto z
}
A:S=0
*_i32(a,uint32(aj))=S
*_u8(a,uint32(b)+24)=uint8(S)
aD=45
aE=Fn37989(m,b,aD)
a=m.M
a8=int32(*_u8(a,uint32(aE)))
if a8==aD{goto B
}
p=S
C:if p!=0{goto D
}
E:bc= *_i32(a,uint32(b))
if bc==6386277{c=0
goto a
}
bd=int32(*_u8(a,uint32(b+4)))
be= *_i32(a,uint32(b))
if bd|(be^1918985593)==0{goto F
}
b6= *_i64(a,uint32(b))
if b6==32199698154616177{goto G
}
aG=4
bf= *_i32(a,uint32(b))
aH=b+aG
bg=int32(*_u16(a,uint32(aH)))
if bf^1953394541|(bg^104)==0{goto H
}
bh=int32(*_u8(a,uint32(aH)))
bi= *_i32(a,uint32(b))
if bh|(bi^1801807223)==0{c=aG
goto a
}
b7= *_i64(a,uint32(b))
b8=int64(*_u32(a,uint32(b+8)))
if b7^8020179002706978167|(b8^6845550)==0{goto I
}
b9= *_i64(a,uint32(b))
if b9==34165556108420471{goto J
}
aI=8
ca= *_i64(a,uint32(b))
cb=int64(*_u16(a,uint32(b+aI)))
if ca^7018113890281677156|(cb^114)==0{goto K
}
cc= *_i64(a,uint32(b))
cd= *_i64(a,uint32(b+7))
if cc^5726715485104727415|(cd^29401415240476239)==0{c=aI
goto a
}
bj= *_i32(a,uint32(b))
if bj==7954788{goto L
}
ce= *_i64(a,uint32(b))
cf=int64(*_u16(a,uint32(b+8)))
if ce^8028073590768886116|(cf^100)==0{goto M
}
bk=int32(*_u8(a,uint32(b+4)))
bl= *_i32(a,uint32(b))
if bk|(bl^1920298856)==0{goto N
}
bm= *_i32(a,uint32(b))
aJ=b+3
bn= *_i32(a,uint32(aJ))
if bm^1970170221|(bn^6648949)==0{goto O
}
bo= *_i32(a,uint32(b))
bp= *_i32(a,uint32(aJ))
if bo^1868785011|(bp^6581871)==0{goto P
}
bq=int32(*_u16(a,uint32(b)))
if bq==42{goto Q
}
br=int32(*_u8(a,uint32(b+4)))
bs= *_i32(a,uint32(b))
if br|(bs^1701736314)!=0{goto R
}
aK=15
S:c=aK
a:m.G0=b+32
if c==16{goto g
}
bt= *_i32(a,uint32(l2))
bu= *_i32(a,uint32(bt)+44)
m.T0[bu].(func(*base.Module,int32,int32,int32))(m,d+144,l2,l4)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
bw= *_i32(a,uint32(l4))
if 0<bw{goto g
}
l=d+144
aL=8765757
aM=0
aN= *_i32(a,uint32(l))
if aN!=0{goto T
}
aT= *_i32(a,uint32(l)+16)
if aT<=0{goto U
}
bz= *_i32(a,uint32(l)+4)
Z= *_i32(a,uint32(l2)+4)
aa=aT
ab=aM
V:x=int32(uint32(aa+ab)>>1)
ac= *_i32(a,uint32(bz+x<<2))
if 0<=ac{goto W
}
bB= *_i32(a,uint32(Z)+12)
aU=bB+ac&2147483647
X:aV=Fn37990(m,aL,aU)
a=m.M
if aV<0{goto Y
}
if aV==0{af=x
ag=Z
goto k
}
ad=aa
ae=x+1
Z:if ae<ad{aa=ad
ab=ae
goto V
}
q=0
e:if q==0{goto g
}
*_i32(a,uint32(d)+16)=0
bF= *_i32(a,uint32(l2))
bG= *_i32(a,uint32(bF)+16)
bH=m.T0[bG].(func(*base.Module,int32,int32,int32)int32)(m,l2,d+16,l4)
a=m.M
bI=m.ExcPending
if bI!=0{goto b
}
*_i32(a,uint32(d)+172)=bH
e=d+80
k= *_i32(a,uint32(d)+16)
bJ=8
*_u16(a,uint32(e)+4)=uint16(bJ)
*_i32(a,uint32(e))=26254004
y= *_i32(a,uint32(d+172))
if y==0{goto aa
}
if k< -1{goto h
}
if 0&base.B2i32(k== -1)!=0{goto h
}
if k== -1{goto ab
}
bL=int32(*_u16(a,uint32(y+k<<1)))
if bL!=0{goto h
}
n=k
z=8
l:if n<=1023{goto ac
}
*_i32(a,uint32(e)+8)=n
a0=z| -32
ad: *_i32(a,uint32(e)+16)=y
*_u16(a,uint32(e)+4)=uint16(a0)
*_i32(a,uint32(e)+12)=n+1
m:bP= *_i32(a,uint32(d)+172)
*_i32(a,uint32(d)+12)=bP
bQ= *_i32(a,uint32(l4))
if 0<bQ{goto f
}
bR= *_i32(a,uint32(l0)+4)
a1= *_i32(a,uint32(d)+168)
ai=Fn35514(m,d+16,bR+c*192+a1<<6+1080)
a=m.M
bS=m.ExcPending
if bS!=0{goto b
}
bT=int32(*_u16(a,uint32(ai)+4))
if 32<=uint32(bT){goto ae
}
bW=int32(*_u16(a,uint32(e)+4))
bX=Fn35521(m,ai)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
if uint32(bW)<32{goto f
}
bZ= *_i32(a,uint32(l0)+4)
a2=bZ+c*192+a1<<6+1080
b0=Fn35527(m,a2,e)
a=m.M
b1=m.ExcPending
if b1!=0{goto b
}
b2=Fn35554(m,a2)
a=m.M
b3=m.ExcPending
if b3!=0{goto b
}
f:b4=Fn35521(m,e)
a=m.M
b5=m.ExcPending
if b5!=0{goto b
}
g:m.G0=d+176
return
n:base.Wasm_trap_unreachable()
for{}
o:t=A
u=b
N=l1
goto j
p:f=A
g=b
i=l1
o=1
goto d
q:h=A
j=b
goto c
r:f=am
g=B
i=C
o=1
goto d
s:f=ap
g=D
i=E
o=1
goto d
t:f=ar
g=G
i=H
o=1
goto d
u:h=f
j=g
goto c
y:h=O
j=v
goto c
z:base.MemoryFill(m,j,int32(0),h)
goto A
B:p=aE
goto C
D:a9=Fn37990(m,8433772,p)
a=m.M
if a9!=0{goto af
}
aF=2
ag: *_i32(a,uint32(aj))=aF
ah:bb=0
*_u8(a,uint32(p))=uint8(bb)
goto E
af:ba=Fn37990(m,8468667,p)
a=m.M
if ba!=0{goto ah
}
aF=1
goto ag
F:c=1
goto a
G:c=2
goto a
H:c=3
goto a
I:c=5
goto a
J:c=6
goto a
K:c=7
goto a
L:c=9
goto a
M:c=10
goto a
N:c=11
goto a
O:c=12
goto a
P:c=13
goto a
Q:c=14
goto a
R:aK=16
goto S
b:return
k:aW= *_i32(a,uint32(l)+8)
if aW!=0{goto ai
}
bD= *_i32(a,uint32(l)+12)
bE= *_i32(a,uint32(bD+af<<2))
aZ=bE
aj: *_i32(a,uint32(l2)+12)=aZ
q=1
goto e
T:aO= *_i32(a,uint32(l)+16)
if aO<=0{goto ak
}
w= *_i32(a,uint32(l2)+4)
aP= *_i32(a,uint32(w)+20)
T=aO
U=aM
al:aQ=T+U
V=int32(*_u16(a,uint32(aN+aQ&-2)))
if V<aP{goto am
}
by= *_i32(a,uint32(w)+12)
aR=by+V+(0-aP)
an:W=int32(uint32(aQ)>>1)
aS=Fn37990(m,aL,aR)
a=m.M
if aS<0{goto ao
}
if aS==0{af=W
ag=w
goto k
}
X=T
Y=W+1
ap:if Y<X{T=X
U=Y
goto al
}
q=0
goto e
ak:q=0
goto e
am:bx= *_i32(a,uint32(w)+4)
aR=bx+V
goto an
ao:X=W
Y=U
goto ap
U:q=0
goto e
W:bA= *_i32(a,uint32(Z)+4)
aU=bA+ac
goto X
Y:ad=x
ae=ab
goto Z
ai:ah=int32(*_u16(a,uint32(aW+af<<1)))
aX= *_i32(a,uint32(ag)+32)
if aX<=ah{goto aq
}
aY=ah
ar:aZ=aY|1610612736
goto aj
aq:bC= *_i32(a,uint32(ag)+28)
aY=bC+(ah-aX)
goto ar
aa:bK=2
*_u16(a,uint32(e)+4)=uint16(bK)
goto m
ab:if k!= -1{n=k
z=8
goto l
}
bN=Fn35766(m,y)
a=m.M
bO=int32(*_u16(a,uint32(e)+4))
n=bN
z=bO
goto l
h:bM=1
*_u16(a,uint32(e)+4)=uint16(bM)
*_i64(a,uint32(e)+12)=0
goto m
ac:a0=z&31|n<<5
goto ad
ae:bU=Fn35521(m,ai)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
goto f
goto f
}
func Fn32385(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aa,mw,b,mx,h,c,cn,co,my,cp,cq,d,cr,cs,fl,ct int32
var aY,C,ab,aZ,ac,fm,fn,fo,cu,fp,fq,fr,fs,cv,ft,D int32
var g,a0,cw,fu,a1,ad,fv,fw,fx,cx,fy,fz,cy,fA,fB,cz int32
var fC,ae,v,fD,mz,mA,a2,fE,a3,cA,fF,a4,af,fG,fH,fI int32
var fJ,fK,fL,cB,cC,fM,fN,fO,fP,cD,mB,fQ,cE,fR,fS,cF int32
var p,E,ag,cG,cH,cI,fT,a5,fU,mC,fV,cJ,cK,w,fW,a6 int32
var fX,mD,fY,mE,a7,mF,mG,fZ,f0,f1,mH,f2,f3,f4,a8,r int32
var f5,cL,cM,f6,f7,a9,f8,f9,ba,cN,cO,ga,gb,mI,mJ,gc int32
var gd,ge,gf,gg,cP,cQ,gh,bb,cR,gi,mK,gj,gk,gl,gm,bc int32
var gn,gp,gq,gr,cS,f,mL,cT,gs,bd,gt,cU,be,F,ah,bf int32
var ai,gu,gv,gw,cV,gx,gy,gz,gA,cW,gB,G,aj,bg,gC,bh int32
var bi,gD,cX,bj,H,ak,bk,al,gE,gF,gG,cY,gH,gI,gJ,gK int32
var cZ,gL,I,am,bl,gM,c0,k,gN,bm,an,gO,gP,gQ,c1,gR int32
var gS,c2,gT,gU,c3,gV,ao,x,gW,mM,mN,bn,gX,bo,c4,gY int32
var bp,ap,gZ,g0,g1,g2,g3,g4,c5,c6,g5,g6,g7,g8,c7,mO int32
var g9,c8,ha,hb,c9,q,J,aq,da,db,dc,hc,bq,hd,mP,he int32
var dd,de,y,hf,br,hg,mQ,hh,mR,bs,mS,mT,hi,hj,hk,mU int32
var hl,hm,hn,bt,s,ho,df,dg,hp,hq,bu,hr,hs,bv,dh,di int32
var ht,hu,mV,mW,hv,hw,hx,hy,hz,dj,dk,hA,bw,dl,hB,mX int32
var hC,hD,hE,hF,bx,hG,by,hH,dm,bz,K,ar,bA,as,hI,hJ int32
var hK,dn,hL,hM,hN,hO,do,hP,L,at,bB,hQ,bC,bD,hR,dp int32
var bE,N,au,bF,av,hS,hT,hU,dq,hV,hW,hX,hY,dr,hZ,O int32
var aw,bG,h0,ds,l,h1,bH,ax,h2,h3,h4,dt,h5,h6,du,h7 int32
var h8,dv,h9,ay,z,ia,mY,mZ,bI,ib,bJ,dw,ic,bK,az,id int32
var ie,ig,ih,ii,ij,dx,dy,ik,il,im,in,dz,m0,dA,bL,m1 int32
var io,ip,m2,iq,ir,is,dB,it,i,bM,iu,dC,bN,P,aA,bO int32
var aB,iv,iw,ix,dD,iy,iz,iA,iB,dE,iC,Q,aC,bP,iD,bQ int32
var bR,iE,dF,bS,R,aD,bT,aE,iF,iG,iH,dG,iI,iJ,iK,iL int32
var dH,iM,S,aF,bU,iN,dI,n,iO,bV,aG,iP,iQ,iR,dJ,iS int32
var iT,dK,iU,iV,dL,iW,aH,A,iX,m3,m4,bW,iY,bX,dM,iZ int32
var bY,aI,i0,i1,i2,i3,i4,i5,dN,dO,i6,i7,i8,i9,dP,m5 int32
var j,ja,T,bZ,jb,dQ,b0,U,aJ,b1,aK,jc,jd,je,dR,jf int32
var jg,jh,ji,dS,jj,V,aL,b2,jk,b3,b4,jl,dT,b5,W,aM int32
var b6,aN,jm,jn,jo,dU,jp,jq,jr,js,dV,jt,X,aO,b7,ju int32
var dW,o,jv,b8,aP,jw,jx,jy,dX,jz,jA,dY,jB,jC,dZ,jD int32
var aQ,B,jE,m6,m7,b9,d0,ca,d1,jF,cb,aR,jG,jH,jI,jJ int32
var jK,jL,d2,d3,jM,jN,jO,jP,d4,m8,cc,cd,d5,t,jQ,m9 int32
var na,d6,ce,d7,jR,jS,aS,jT,jU,jV,jW,jX,jY,d8,d9,jZ int32
var j0,j1,j2,ea,nb,cf,cg,j3,u,j4,nc,nd,j5,ch,eb,j6 int32
var j7,aT,j8,j9,ka,kb,kc,kd,ec,ed,ke,kf,kg,kh,ee,ne int32
var ef,eg,ci,ki,Y,aU,nf,eh,ei,ej,Z,ek,el,kj,em,ng int32
var aV,nh,aW,kk,en,kl,km,aX int32
var kn,ni,nj,nk,nl,nm,nn,no,np,nq,nr,ns,nt,nu,nv,nw int64
var nx,ny,nz,nA,ko,nB,kp,kq,nC,kr,ks,eo,kt,nD,ku,ep int64
var eq,kv,er,kw,nE,kx,nF,ky,kz,es,kA,nG,kB,et,eu,kC int64
var e,kD,ev,kE,kF,nH,ew,ex,kG,kH,kI,kJ,kK,kL,cj,kM int64
var kN,ey,ez,kO,kP,kQ,eA,eB,kR,kS,nI,kT,kU,nJ,kV,kW int64
var eC,kX,nK,kY,eD,eE,kZ,eF,k0,nL,k1,nM,k2,k3,eG,k4 int64
var nN,k5,eH,eI,k6,eJ,k7,eK,k8,k9,la,lb,lc,ld,ck,le int64
var lf,eL,eM,lg,lh,li,eN,eO,lj,lk,nO,ll,lm,nP,ln,lo int64
var eP,lp,nQ,lq,eQ,eR,lr,eS,ls,nR,lt,nS,lu,lv,eT,lw int64
var nT,lx,eU,eV,ly,lz,eW,lA,eX,lB,lC,lD,lE,lF,lG,cl int64
var lH,lI,eY,eZ,lJ,lK,lL,e0,e1,lM,lN,nU,lO,lP,nV,lQ int64
var lR,e2,lS,nW,lT,e3,e4,lU,e5,lV,nX,lW,nY,lX,lY,e6 int64
var lZ,nZ,l3,e7,e8,l4,e9,l5,l6,l7,l8,l9,ma,cm,mb,mc int64
var fa,fb,md,me,mf,fc,fd,mg,mh,n0,mi,mj,n1,mk,ml,fe int64
var mm,n2,mn,ff,fg,mo,fh,mp,n3,mq,n4,mr,ms,fi,mt,n5 int64
var mu,fj,fk,mv int64
aa=0
mw=m.G0
b=mw-1056
m.G0=b
*_i32(a,uint32(b)+540)=aa
*_i32(a,uint32(b)+24)=aa
kn= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=kn
*_i64(a,uint32(b)+16)=kn
mx=m.G0
h=mx-528
m.G0=h
c=b+540
*_i32(a,uint32(c))=aa
cn=b+8
co= *_i32(a,uint32(cn)+4)
if 19<=co{goto ac
}
cS=aa
f=co
ad:if 0<f{goto ae
}
if f==0{goto a
}
by=int32(*_u16(a,uint32(c)))
if by==0{goto a
}
if f<27{goto af
}
hH=b+544
dm=f
bz=by
K=by
ag:ar=K&65535
if ar==0{goto ah
}
bA=base.I32_extend16_s(K)
if bA<=0{at=bz
bB=K
goto f
}
if ar==1{goto ai
}
as=b+548
eK=0
hI=0
aj:hJ=as-4
k8=int64(*_u32(a,uint32(hJ)))
k9=4195354525
la=268435455
lb=k8*k9+eK&la
hK=268435455
*_i32(a,uint32(hJ))=base.I32_wrap_i64(lb)&hK
lc=int64(*_u32(a,uint32(as)))
ld=27755575600
ck=28
le=k8*ld+int64(uint64(eK)>>(uint(ck)%64))+int64(uint64(lb)>>(uint(ck)%64))
lf=lc*k9+le&la
*_i32(a,uint32(as))=base.I32_wrap_i64(lf)&hK
eL=lc*ld+int64(uint64(le)>>(uint(ck)%64))+int64(uint64(lf)>>(uint(ck)%64))
dn=hI+2
if bA&32766!=dn{as=as+8
eK=eL
hI=dn
goto aj
}
if K&1==0{eN=eL
goto ak
}
eM=eL
hL=dn
al:hM=hH+hL<<2
lg=int64(*_u32(a,uint32(hM)))
lh=lg*4195354525+eM&268435455
*_i32(a,uint32(hM))=base.I32_wrap_i64(lh)&268435455
li=28
eN=lg*27755575600+int64(uint64(eM)>>(uint(li)%64))+int64(uint64(lh)>>(uint(li)%64))
ak:if eN==0{at=bz
bB=K
goto f
}
if 127<uint32(ar){goto g
}
hN=128
if uint32(ar)<=uint32(hN){goto am
}
hO=ar
an:do=hH+bA<<2
eO=eN
hP=bA
ao: *_i32(a,uint32(do))=base.I32_wrap_i64(eO)&268435455
L=hP+1
lj=int64(uint64(eO)>>28)
if lj==0{goto ap
}
if L!=hO{do=do+4
eO=lj
hP=L
goto ao
}
*_u16(a,uint32(c))=uint16(L)
base.Wasm_trap_unreachable()
for{}
ac:my= *_i32(a,uint32(cn))
cp=aa
cq=co
aq:d=cp+my
ni=int64(*_i8(a,uint32(d)+18))
nj=int64(*_i8(a,uint32(d)+17))
nk=int64(*_i8(a,uint32(d)+16))
nl=int64(*_i8(a,uint32(d)+15))
nm=int64(*_i8(a,uint32(d)+14))
nn=int64(*_i8(a,uint32(d)+13))
no=int64(*_i8(a,uint32(d)+12))
np=int64(*_i8(a,uint32(d)+11))
nq=int64(*_i8(a,uint32(d)+10))
nr=int64(*_i8(a,uint32(d)+9))
ns=int64(*_i8(a,uint32(d)+8))
nt=int64(*_i8(a,uint32(d)+7))
nu=int64(*_i8(a,uint32(d)+6))
nv=int64(*_i8(a,uint32(d)+5))
nw=int64(*_i8(a,uint32(d)+4))
nx=int64(*_i8(a,uint32(d)+3))
ny=int64(*_i8(a,uint32(d)+2))
nz=int64(*_i8(a,uint32(d)+1))
nA=int64(*_i8(a,uint32(d)))
cr=19
cs=int32(*_u16(a,uint32(c)))
if cs==0{goto e
}
fl=b+544
ct=cr
aY=cs
C=cs
ar:ab=C&65535
if ab==0{goto as
}
aZ=base.I32_extend16_s(C)
if aZ<=0{g=aY
a0=C
goto h
}
if ab==1{goto at
}
ac=b+548
ko=0
fm=0
au:fn=ac-4
nB=int64(*_u32(a,uint32(fn)))
kp=1220703125
kq=nB*kp+ko
fo=268435455
*_i32(a,uint32(fn))=base.I32_wrap_i64(kq)&fo
nC=int64(*_u32(a,uint32(ac)))
kr=28
ks=nC*kp+int64(uint64(kq)>>(uint(kr)%64))
*_i32(a,uint32(ac))=base.I32_wrap_i64(ks)&fo
eo=int64(uint64(ks)>>(uint(kr)%64))
cu=fm+2
if aZ&32766!=cu{ac=ac+8
ko=eo
fm=cu
goto au
}
if C&1==0{ep=eo
goto av
}
kt=eo
fp=cu
aw:fq=fl+fp<<2
nD=int64(*_u32(a,uint32(fq)))
ku=nD*1220703125+kt
*_i32(a,uint32(fq))=base.I32_wrap_i64(ku)&268435455
ep=int64(uint64(ku)>>28)
av:if ep==0{g=aY
a0=C
goto h
}
if 127<uint32(ab){goto z
}
fr=128
if uint32(ab)<=uint32(fr){goto ax
}
fs=ab
ay:cv=fl+aZ<<2
eq=ep
ft=aZ
az: *_i32(a,uint32(cv))=base.I32_wrap_i64(eq)&268435455
D=ft+1
kv=int64(uint64(eq)>>28)
if kv==0{goto aA
}
if D!=fs{cv=cv+4
eq=kv
ft=D
goto az
}
*_u16(a,uint32(c))=uint16(D)
base.Wasm_trap_unreachable()
for{}
aB:cS=gq
f=gr
goto ad
C:e=10
kD=ni+(nj+(nk+(nl+(nm+(nn+(no+(np+(nq+(nr+(ns+(nt+(nu+(nv+(nw+(nx+(ny+(nz+nA*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e)*e+2006898887795321520
if kD!=0{goto aC
}
aD:gp=19
gq=cp+gp
gr=cq-gp
if 37<uint32(cq){cp=gq
cq=gr
goto aq
}
goto aB
z:base.Wasm_trap_unreachable()
for{}
e:goto C
aE:if cw<=0{goto D
}
fu= *_i32(a,uint32(cw<<2)+uint32(_consts[178]))
switch fu{case 0:goto aF
case 1:goto D
default:}
if g&65535==0{goto e
}
a1=base.I32_extend16_s(g)
if a1<=0{v=g
goto i
}
er=base.I64_extend_i32_u(fu)
if g&65535==1{goto aG
}
ad=b+548
kw=0
fv=0
aH:fw=ad-4
nE=int64(*_u32(a,uint32(fw)))
kx=nE*er+kw
fx=268435455
*_i32(a,uint32(fw))=base.I32_wrap_i64(kx)&fx
nF=int64(*_u32(a,uint32(ad)))
ky=28
kz=nF*er+int64(uint64(kx)>>(uint(ky)%64))
*_i32(a,uint32(ad))=base.I32_wrap_i64(kz)&fx
es=int64(uint64(kz)>>(uint(ky)%64))
cx=fv+2
if a1&32766!=cx{ad=ad+8
kw=es
fv=cx
goto aH
}
if g&1==0{et=es
goto aI
}
kA=es
fy=cx
aJ:fz=b+544+fy<<2
nG=int64(*_u32(a,uint32(fz)))
kB=nG*er+kA
*_i32(a,uint32(fz))=base.I32_wrap_i64(kB)&268435455
et=int64(uint64(kB)>>28)
aI:if et==0{v=g
goto i
}
cy=g&65535
if 127<uint32(cy){goto z
}
fA=128
if uint32(cy)<=uint32(fA){goto aK
}
fB=cy
aL:cz=a1<<2+c+4
eu=et
fC=a1
aM: *_i32(a,uint32(cz))=base.I32_wrap_i64(eu)&268435455
ae=fC+1
kC=int64(uint64(eu)>>28)
if kC==0{goto aN
}
if ae!=fB{cz=cz+4
eu=kC
fC=ae
goto aM
}
*_u16(a,uint32(c))=uint16(ae)
base.Wasm_trap_unreachable()
for{}
aO:goto aE
h:cw=ct-13
if 25<ct{ct=cw
aY=g
C=a0
goto ar
}
goto aO
as:g=aY
a0=0
goto h
at:kt=0
fp=0
goto aw
ax:fs=fr
goto ay
aA: *_u16(a,uint32(c))=uint16(D)
g=D
a0=D
goto h
i:fD=base.I32_div_s(cr,int32(28))
mz=int32(*_u16(a,uint32(c)+2))
mA=fD+mz
*_u16(a,uint32(c)+2)=uint16(mA)
a2=base.I32_extend16_s(v)
if 128<=a2{goto z
}
if a2<=0{goto e
}
fE=28
a3=cr-fD*fE
cA=fE-a3
fF=b+544
a4=0
if v&65535!=1{goto aP
}
fM=a4
fN=a4
aQ:fO=fF+fN<<2
fP= *_i32(a,uint32(fO))
*_i32(a,uint32(fO))=int32(int64(fP<<(uint(a3)%32))+int64(fM))&268435455
cD=int32(uint32(fP)>>(uint(cA)%32))
aR:if cD==0{goto e
}
mB=v+1
*_u16(a,uint32(c))=uint16(mB)
*_i32(a,uint32(fF+a2<<2))=cD
goto e
D:if g&65535==0{goto e
}
v=g
goto i
aF: *_i32(a,uint32(c))=0
goto C
aG:kA=0
fy=0
goto aJ
aK:fB=fA
goto aL
aN: *_u16(a,uint32(c))=uint16(ae)
v=ae
goto i
aP:af=b+548
fG=a4
fH=a4
aS:fI=af-4
fJ= *_i32(a,uint32(fI))
fK=268435455
*_i32(a,uint32(fI))=int32(int64(fJ<<(uint(a3)%32))+int64(fG))&fK
fL= *_i32(a,uint32(af))
*_i32(a,uint32(af))=int32(int64(fL<<(uint(a3)%32))+int64(int32(uint32(fJ)>>(uint(cA)%32))))&fK
cB=int32(uint32(fL)>>(uint(cA)%32))
cC=fH+2
if a2&32766!=cC{af=af+8
fG=cB
fH=cC
goto aS
}
if v&1==0{cD=cB
goto aR
}
fM=cB
fN=cC
goto aQ
aC:fQ=0
*_i32(a,uint32(h)+12)=fQ
cE=h+16
ev=kD
fR=fQ
aT: *_i32(a,uint32(cE))=base.I32_wrap_i64(ev)&268435455
fS=fR+1
kE=int64(uint64(ev)>>28)
if kE!=0{cE=cE+4
ev=kE
fR=fS
goto aT
}
*_u16(a,uint32(h)+12)=uint16(fS)
cF=h+12
p=int32(*_i16(a,uint32(c)))
E=int32(*_i16(a,uint32(c)+2))
ag=int32(*_i16(a,uint32(cF)+2))
if E<=ag{goto aU
}
cG=E-ag
cH=cG+p
if 128<cH{goto E
}
if p<=0{goto F
}
if p&3==0{goto aV
}
cI=2
fT=p&3
a5=c+p<<(uint(cI)%32)
fU=fT
aW:mC= *_i32(a,uint32(a5))
*_i32(a,uint32(a5+(E<<(uint(cI)%32)-ag<<(uint(cI)%32))))=mC
fV=fU-1
if fV!=0{a5=a5-4
fU=fV
goto aW
}
cJ=p-fT
aX:if uint32(p)<4{goto F
}
cK=2
w=cJ<<(uint(cK)%32)+c-12
fW=cJ+4
aY:a6=w+(E<<(uint(cK)%32)-ag<<(uint(cK)%32))
fX=12
mD= *_i32(a,uint32(w+fX))
*_i32(a,uint32(a6+fX))=mD
fY=8
mE= *_i32(a,uint32(w+fY))
*_i32(a,uint32(a6+fY))=mE
a7=4
mF= *_i32(a,uint32(w+a7))
*_i32(a,uint32(a6+a7))=mF
mG= *_i32(a,uint32(w))
*_i32(a,uint32(a6))=mG
fZ=fW-a7
if a7<fZ{w=w-16
fW=fZ
goto aY
}
F:f0=cG<<2
if f0!=0{goto aZ
}
a0:f1=E-cG
*_u16(a,uint32(c)+2)=uint16(f1)
*_u16(a,uint32(c))=uint16(cH)
mH=int32(*_u16(a,uint32(cF)+2))
f2=cH
f3=f1
f4=mH
a1:a8=base.I32_extend16_s(f3)
r=base.I32_extend16_s(f2)
f5=a8+r
cL=base.I32_extend16_s(f4)
cM=int32(*_i16(a,uint32(cF)))
f6=cL+cM
if f6<f5{goto a2
}
f7=f6
a3:if 128<=f7-a8{goto E
}
a9=cL-a8
if a9<=r{goto G
}
f8=(a9-r)<<2
if f8==0{goto G
}
base.MemoryFill(m,c+r<<2+4,int32(0),f8)
G:if cM<=0{bc=a9
goto H
}
f9=2
ba=cL<<(uint(f9)%32)-a8<<(uint(f9)%32)+c+4
cN=h+16
cO=a9
ga=0
gb=cM
a4:mI= *_i32(a,uint32(cN))
if cO<r{goto a5
}
gc=0
a6:gd=mI+(gc+ga)
*_i32(a,uint32(ba))=gd&268435455
ge=4
gf=ba+ge
gg=1
cP=cO+gg
cQ=int32(uint32(gd)>>28)
gh=gb-gg
if gh!=0{ba=gf
cN=cN+ge
cO=cP
ga=cQ
gb=gh
goto a4
}
if cQ==0{bc=cP
goto H
}
bb=gf
cR=cP
gi=cQ
a7:if cR<r{goto a8
}
gj=0
a9:gk=gj+gi
*_i32(a,uint32(bb))=gk&268435455
gl=cR+1
gm=int32(uint32(gk)>>28)
if gm!=0{bb=bb+4
cR=gl
gi=gm
goto a7
}
bc=gl
H:if r<bc{goto ba
}
gn=r
bb: *_u16(a,uint32(c))=uint16(gn)
goto aD
E:base.Wasm_trap_unreachable()
for{}
aU:f2=p
f3=E
f4=ag
goto a1
aV:cJ=p
goto aX
aZ:base.MemoryFill(m,b+544,int32(0),f0)
goto a0
a2:f7=f5
goto a3
a5:mJ= *_i32(a,uint32(ba))
gc=mJ
goto a6
a8:mK= *_i32(a,uint32(bb))
gj=mK
goto a9
ba:gn=bc
goto bb
A:dA=int32(*_i16(a,uint32(c)))
if 0<dA{goto bc
}
if dA!=0{goto I
}
bd:m2=0
*_u16(a,uint32(c)+2)=uint16(m2)
I:m.G0=h+528
iq=b+24
lz= *_i64(a,uint32(l2))
ir=0
*_i32(a,uint32(iq))=ir
if lz!=0{goto be
}
bf:if 0<=l1{goto bg
}
j=b+24
ja=0
T=ja-l1
if T==ja{goto b
}
bZ=int32(*_u16(a,uint32(j)))
if bZ==0{goto b
}
if T<27{goto bh
}
jb=b+28
dQ=T
b0=bZ
U=bZ
bi:aJ=U&65535
if aJ==0{goto bj
}
b1=base.I32_extend16_s(U)
if b1<=0{aL=b0
b2=U
goto j
}
if aJ==1{goto bk
}
aK=b+32
e9=0
jc=0
bl:jd=aK-4
l5=int64(*_u32(a,uint32(jd)))
l6=4195354525
l7=268435455
l8=l5*l6+e9&l7
je=268435455
*_i32(a,uint32(jd))=base.I32_wrap_i64(l8)&je
l9=int64(*_u32(a,uint32(aK)))
ma=27755575600
cm=28
mb=l5*ma+int64(uint64(e9)>>(uint(cm)%64))+int64(uint64(l8)>>(uint(cm)%64))
mc=l9*l6+mb&l7
*_i32(a,uint32(aK))=base.I32_wrap_i64(mc)&je
fa=l9*ma+int64(uint64(mb)>>(uint(cm)%64))+int64(uint64(mc)>>(uint(cm)%64))
dR=jc+2
if b1&32766!=dR{aK=aK+8
e9=fa
jc=dR
goto bl
}
if U&1==0{fc=fa
goto bm
}
fb=fa
jf=dR
bn:jg=jb+jf<<2
md=int64(*_u32(a,uint32(jg)))
me=md*4195354525+fb&268435455
*_i32(a,uint32(jg))=base.I32_wrap_i64(me)&268435455
mf=28
fc=md*27755575600+int64(uint64(fb)>>(uint(mf)%64))+int64(uint64(me)>>(uint(mf)%64))
bm:if fc==0{aL=b0
b2=U
goto j
}
if 127<uint32(aJ){goto k
}
jh=128
if uint32(aJ)<=uint32(jh){goto bo
}
ji=aJ
bp:dS=jb+b1<<2
fd=fc
jj=b1
bq: *_i32(a,uint32(dS))=base.I32_wrap_i64(fd)&268435455
V=jj+1
mg=int64(uint64(fd)>>28)
if mg==0{goto br
}
if V!=ji{dS=dS+4
fd=mg
jj=V
goto bq
}
*_u16(a,uint32(j))=uint16(V)
base.Wasm_trap_unreachable()
for{}
ae:mL= *_i32(a,uint32(cn))
kF=0
cT=cS
bs:nH=int64(*_i8(a,uint32(mL+cT)))
ew=nH+kF*10-48
gs=cT+1
if gs<cS+f{kF=ew
cT=gs
goto bs
}
if f==0{goto c
}
bd=int32(*_u16(a,uint32(c)))
if bd==0{goto c
}
if f<27{goto bt
}
gt=b+544
cU=f
be=bd
F=bd
bu:ah=F&65535
if ah==0{goto bv
}
bf=base.I32_extend16_s(F)
if bf<=0{aj=be
bg=F
goto l
}
if ah==1{goto bw
}
ai=b+548
ex=0
gu=0
bx:gv=ai-4
kG=int64(*_u32(a,uint32(gv)))
kH=4195354525
kI=268435455
kJ=kG*kH+ex&kI
gw=268435455
*_i32(a,uint32(gv))=base.I32_wrap_i64(kJ)&gw
kK=int64(*_u32(a,uint32(ai)))
kL=27755575600
cj=28
kM=kG*kL+int64(uint64(ex)>>(uint(cj)%64))+int64(uint64(kJ)>>(uint(cj)%64))
kN=kK*kH+kM&kI
*_i32(a,uint32(ai))=base.I32_wrap_i64(kN)&gw
ey=kK*kL+int64(uint64(kM)>>(uint(cj)%64))+int64(uint64(kN)>>(uint(cj)%64))
cV=gu+2
if bf&32766!=cV{ai=ai+8
ex=ey
gu=cV
goto bx
}
if F&1==0{eA=ey
goto by
}
ez=ey
gx=cV
bz:gy=gt+gx<<2
kO=int64(*_u32(a,uint32(gy)))
kP=kO*4195354525+ez&268435455
*_i32(a,uint32(gy))=base.I32_wrap_i64(kP)&268435455
kQ=28
eA=kO*27755575600+int64(uint64(ez)>>(uint(kQ)%64))+int64(uint64(kP)>>(uint(kQ)%64))
by:if eA==0{aj=be
bg=F
goto l
}
if 127<uint32(ah){goto m
}
gz=128
if uint32(ah)<=uint32(gz){goto bA
}
gA=ah
bB:cW=gt+bf<<2
eB=eA
gB=bf
bC: *_i32(a,uint32(cW))=base.I32_wrap_i64(eB)&268435455
G=gB+1
kR=int64(uint64(eB)>>28)
if kR==0{goto bD
}
if G!=gA{cW=cW+4
eB=kR
gB=G
goto bC
}
*_u16(a,uint32(c))=uint16(G)
base.Wasm_trap_unreachable()
for{}
J:if ew==0{goto A
}
g9=0
*_i32(a,uint32(h)+12)=g9
c8=h+16
eJ=ew
ha=g9
bE: *_i32(a,uint32(c8))=base.I32_wrap_i64(eJ)&268435455
hb=ha+1
k7=int64(uint64(eJ)>>28)
if k7!=0{c8=c8+4
eJ=k7
ha=hb
goto bE
}
*_u16(a,uint32(h)+12)=uint16(hb)
c9=h+12
q=int32(*_i16(a,uint32(c)))
J=int32(*_i16(a,uint32(c)+2))
aq=int32(*_i16(a,uint32(c9)+2))
if J<=aq{goto bF
}
da=J-aq
db=da+q
if 128<db{goto K
}
if q<=0{goto L
}
if q&3==0{goto bG
}
dc=2
hc=q&3
bq=c+q<<(uint(dc)%32)
hd=hc
bH:mP= *_i32(a,uint32(bq))
*_i32(a,uint32(bq+(J<<(uint(dc)%32)-aq<<(uint(dc)%32))))=mP
he=hd-1
if he!=0{bq=bq-4
hd=he
goto bH
}
dd=q-hc
bI:if uint32(q)<4{goto L
}
de=2
y=dd<<(uint(de)%32)+c-12
hf=dd+4
bJ:br=y+(J<<(uint(de)%32)-aq<<(uint(de)%32))
hg=12
mQ= *_i32(a,uint32(y+hg))
*_i32(a,uint32(br+hg))=mQ
hh=8
mR= *_i32(a,uint32(y+hh))
*_i32(a,uint32(br+hh))=mR
bs=4
mS= *_i32(a,uint32(y+bs))
*_i32(a,uint32(br+bs))=mS
mT= *_i32(a,uint32(y))
*_i32(a,uint32(br))=mT
hi=hf-bs
if bs<hi{y=y-16
hf=hi
goto bJ
}
L:hj=da<<2
if hj!=0{goto bK
}
bL:hk=J-da
*_u16(a,uint32(c)+2)=uint16(hk)
*_u16(a,uint32(c))=uint16(db)
mU=int32(*_u16(a,uint32(c9)+2))
hl=db
hm=hk
hn=mU
bM:bt=base.I32_extend16_s(hm)
s=base.I32_extend16_s(hl)
ho=bt+s
df=base.I32_extend16_s(hn)
dg=int32(*_i16(a,uint32(c9)))
hp=df+dg
if hp<ho{goto bN
}
hq=hp
bO:if 128<=hq-bt{goto K
}
bu=df-bt
if bu<=s{goto M
}
hr=(bu-s)<<2
if hr==0{goto M
}
base.MemoryFill(m,c+s<<2+4,int32(0),hr)
M:if dg<=0{bx=bu
goto N
}
hs=2
bv=df<<(uint(hs)%32)-bt<<(uint(hs)%32)+c+4
dh=h+16
di=bu
ht=0
hu=dg
bP:mV= *_i32(a,uint32(dh))
if di<s{goto bQ
}
hv=0
bR:hw=mV+(hv+ht)
*_i32(a,uint32(bv))=hw&268435455
hx=4
hy=bv+hx
hz=1
dj=di+hz
dk=int32(uint32(hw)>>28)
hA=hu-hz
if hA!=0{bv=hy
dh=dh+hx
di=dj
ht=dk
hu=hA
goto bP
}
if dk==0{bx=dj
goto N
}
bw=hy
dl=dj
hB=dk
bS:if dl<s{goto bT
}
hC=0
bU:hD=hC+hB
*_i32(a,uint32(bw))=hD&268435455
hE=dl+1
hF=int32(uint32(hD)>>28)
if hF!=0{bw=bw+4
dl=hE
hB=hF
goto bS
}
bx=hE
N:if s<bx{goto bV
}
hG=s
bW: *_u16(a,uint32(c))=uint16(hG)
goto A
m:base.Wasm_trap_unreachable()
for{}
c:goto J
O:if 13<=bh{goto bX
}
c0=bh
k=bi
bY:if c0<=0{goto P
}
gN= *_i32(a,uint32(c0<<2)+uint32(_consts[178]))
switch gN{case 0:goto bZ
case 1:goto P
default:}
if k&65535==0{goto c
}
bm=base.I32_extend16_s(k)
if bm<=0{x=k
goto n
}
eF=base.I64_extend_i32_u(gN)
if k&65535==1{goto b0
}
an=b+548
k0=0
gO=0
b1:gP=an-4
nL=int64(*_u32(a,uint32(gP)))
k1=nL*eF+k0
gQ=268435455
*_i32(a,uint32(gP))=base.I32_wrap_i64(k1)&gQ
nM=int64(*_u32(a,uint32(an)))
k2=28
k3=nM*eF+int64(uint64(k1)>>(uint(k2)%64))
*_i32(a,uint32(an))=base.I32_wrap_i64(k3)&gQ
eG=int64(uint64(k3)>>(uint(k2)%64))
c1=gO+2
if bm&32766!=c1{an=an+8
k0=eG
gO=c1
goto b1
}
if k&1==0{eH=eG
goto b2
}
k4=eG
gR=c1
b3:gS=b+544+gR<<2
nN=int64(*_u32(a,uint32(gS)))
k5=nN*eF+k4
*_i32(a,uint32(gS))=base.I32_wrap_i64(k5)&268435455
eH=int64(uint64(k5)>>28)
b2:if eH==0{x=k
goto n
}
c2=k&65535
if 127<uint32(c2){goto m
}
gT=128
if uint32(c2)<=uint32(gT){goto b4
}
gU=c2
b5:c3=bm<<2+c+4
eI=eH
gV=bm
b6: *_i32(a,uint32(c3))=base.I32_wrap_i64(eI)&268435455
ao=gV+1
k6=int64(uint64(eI)>>28)
if k6==0{goto b7
}
if ao!=gU{c3=c3+4
eI=k6
gV=ao
goto b6
}
*_u16(a,uint32(c))=uint16(ao)
base.Wasm_trap_unreachable()
for{}
bt:bh=f
bi=bd
goto O
b8:bh=gC
bi=aj
goto O
l:gC=cU-27
if 53<cU{cU=gC
be=aj
F=bg
goto bu
}
goto b8
bv:aj=be
bg=0
goto l
bw:ez=0
gx=0
goto bz
bA:gA=gz
goto bB
bD: *_u16(a,uint32(c))=uint16(G)
aj=G
bg=G
goto l
bX:gD=b+544
cX=bh
bj=bi
H=bi
b9:ak=H&65535
if ak==0{goto ca
}
bk=base.I32_extend16_s(H)
if bk<=0{am=bj
bl=H
goto o
}
if ak==1{goto cb
}
al=b+548
kS=0
gE=0
cc:gF=al-4
nI=int64(*_u32(a,uint32(gF)))
kT=1220703125
kU=nI*kT+kS
gG=268435455
*_i32(a,uint32(gF))=base.I32_wrap_i64(kU)&gG
nJ=int64(*_u32(a,uint32(al)))
kV=28
kW=nJ*kT+int64(uint64(kU)>>(uint(kV)%64))
*_i32(a,uint32(al))=base.I32_wrap_i64(kW)&gG
eC=int64(uint64(kW)>>(uint(kV)%64))
cY=gE+2
if bk&32766!=cY{al=al+8
kS=eC
gE=cY
goto cc
}
if H&1==0{eD=eC
goto cd
}
kX=eC
gH=cY
ce:gI=gD+gH<<2
nK=int64(*_u32(a,uint32(gI)))
kY=nK*1220703125+kX
*_i32(a,uint32(gI))=base.I32_wrap_i64(kY)&268435455
eD=int64(uint64(kY)>>28)
cd:if eD==0{am=bj
bl=H
goto o
}
if 127<uint32(ak){goto m
}
gJ=128
if uint32(ak)<=uint32(gJ){goto cf
}
gK=ak
cg:cZ=gD+bk<<2
eE=eD
gL=bk
ch: *_i32(a,uint32(cZ))=base.I32_wrap_i64(eE)&268435455
I=gL+1
kZ=int64(uint64(eE)>>28)
if kZ==0{goto ci
}
if I!=gK{cZ=cZ+4
eE=kZ
gL=I
goto ch
}
*_u16(a,uint32(c))=uint16(I)
base.Wasm_trap_unreachable()
for{}
cj:c0=gM
k=am
goto bY
o:gM=cX-13
if 25<cX{cX=gM
bj=am
H=bl
goto b9
}
goto cj
ca:am=bj
bl=0
goto o
cb:kX=0
gH=0
goto ce
cf:gK=gJ
goto cg
ci: *_u16(a,uint32(c))=uint16(I)
am=I
bl=I
goto o
n:gW=base.I32_div_s(f,int32(28))
mM=int32(*_u16(a,uint32(c)+2))
mN=gW+mM
*_u16(a,uint32(c)+2)=uint16(mN)
bn=base.I32_extend16_s(x)
if 128<=bn{goto m
}
if bn<=0{goto c
}
gX=28
bo=f-gW*gX
c4=gX-bo
gY=b+544
bp=0
if x&65535!=1{goto ck
}
g5=bp
g6=bp
cl:g7=gY+g6<<2
g8= *_i32(a,uint32(g7))
*_i32(a,uint32(g7))=int32(int64(g8<<(uint(bo)%32))+int64(g5))&268435455
c7=int32(uint32(g8)>>(uint(c4)%32))
cm:if c7==0{goto c
}
mO=x+1
*_u16(a,uint32(c))=uint16(mO)
*_i32(a,uint32(gY+bn<<2))=c7
goto c
P:if k&65535==0{goto c
}
x=k
goto n
bZ: *_i32(a,uint32(c))=0
goto J
b0:k4=0
gR=0
goto b3
b4:gU=gT
goto b5
b7: *_u16(a,uint32(c))=uint16(ao)
x=ao
goto n
ck:ap=b+548
gZ=bp
g0=bp
cn:g1=ap-4
g2= *_i32(a,uint32(g1))
g3=268435455
*_i32(a,uint32(g1))=int32(int64(g2<<(uint(bo)%32))+int64(gZ))&g3
g4= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=int32(int64(g4<<(uint(bo)%32))+int64(int32(uint32(g2)>>(uint(c4)%32))))&g3
c5=int32(uint32(g4)>>(uint(c4)%32))
c6=g0+2
if bn&32766!=c6{ap=ap+8
gZ=c5
g0=c6
goto cn
}
if x&1==0{c7=c5
goto cm
}
g5=c5
g6=c6
goto cl
K:base.Wasm_trap_unreachable()
for{}
bF:hl=q
hm=J
hn=aq
goto bM
bG:dd=q
goto bI
bK:base.MemoryFill(m,b+544,int32(0),hj)
goto bL
bN:hq=ho
goto bO
bQ:mW= *_i32(a,uint32(bv))
hv=mW
goto bR
bT:mX= *_i32(a,uint32(bw))
hC=mX
goto bU
bV:hG=bx
goto bW
Q:goto A
g:base.Wasm_trap_unreachable()
for{}
a:goto Q
R:if 13<=bC{goto co
}
ds=bC
l=bD
cp:if ds<=0{goto S
}
h1= *_i32(a,uint32(ds<<2)+uint32(_consts[178]))
switch h1{case 0:goto cq
case 1:goto S
default:}
if l&65535==0{goto a
}
bH=base.I32_extend16_s(l)
if bH<=0{z=l
goto p
}
eS=base.I64_extend_i32_u(h1)
if l&65535==1{goto cr
}
ax=b+548
ls=0
h2=0
cs:h3=ax-4
nR=int64(*_u32(a,uint32(h3)))
lt=nR*eS+ls
h4=268435455
*_i32(a,uint32(h3))=base.I32_wrap_i64(lt)&h4
nS=int64(*_u32(a,uint32(ax)))
lu=28
lv=nS*eS+int64(uint64(lt)>>(uint(lu)%64))
*_i32(a,uint32(ax))=base.I32_wrap_i64(lv)&h4
eT=int64(uint64(lv)>>(uint(lu)%64))
dt=h2+2
if bH&32766!=dt{ax=ax+8
ls=eT
h2=dt
goto cs
}
if l&1==0{eU=eT
goto ct
}
lw=eT
h5=dt
cu:h6=b+544+h5<<2
nT=int64(*_u32(a,uint32(h6)))
lx=nT*eS+lw
*_i32(a,uint32(h6))=base.I32_wrap_i64(lx)&268435455
eU=int64(uint64(lx)>>28)
ct:if eU==0{z=l
goto p
}
du=l&65535
if 127<uint32(du){goto g
}
h7=128
if uint32(du)<=uint32(h7){goto cv
}
h8=du
cw:dv=bH<<2+c+4
eV=eU
h9=bH
cx: *_i32(a,uint32(dv))=base.I32_wrap_i64(eV)&268435455
ay=h9+1
ly=int64(uint64(eV)>>28)
if ly==0{goto cy
}
if ay!=h8{dv=dv+4
eV=ly
h9=ay
goto cx
}
*_u16(a,uint32(c))=uint16(ay)
base.Wasm_trap_unreachable()
for{}
af:bC=f
bD=by
goto R
cz:bC=hQ
bD=at
goto R
f:hQ=dm-27
if 53<dm{dm=hQ
bz=at
K=bB
goto ag
}
goto cz
ah:at=bz
bB=0
goto f
ai:eM=0
hL=0
goto al
am:hO=hN
goto an
ap: *_u16(a,uint32(c))=uint16(L)
at=L
bB=L
goto f
co:hR=b+544
dp=bC
bE=bD
N=bD
cA:au=N&65535
if au==0{goto cB
}
bF=base.I32_extend16_s(N)
if bF<=0{aw=bE
bG=N
goto q
}
if au==1{goto cC
}
av=b+548
lk=0
hS=0
cD:hT=av-4
nO=int64(*_u32(a,uint32(hT)))
ll=1220703125
lm=nO*ll+lk
hU=268435455
*_i32(a,uint32(hT))=base.I32_wrap_i64(lm)&hU
nP=int64(*_u32(a,uint32(av)))
ln=28
lo=nP*ll+int64(uint64(lm)>>(uint(ln)%64))
*_i32(a,uint32(av))=base.I32_wrap_i64(lo)&hU
eP=int64(uint64(lo)>>(uint(ln)%64))
dq=hS+2
if bF&32766!=dq{av=av+8
lk=eP
hS=dq
goto cD
}
if N&1==0{eQ=eP
goto cE
}
lp=eP
hV=dq
cF:hW=hR+hV<<2
nQ=int64(*_u32(a,uint32(hW)))
lq=nQ*1220703125+lp
*_i32(a,uint32(hW))=base.I32_wrap_i64(lq)&268435455
eQ=int64(uint64(lq)>>28)
cE:if eQ==0{aw=bE
bG=N
goto q
}
if 127<uint32(au){goto g
}
hX=128
if uint32(au)<=uint32(hX){goto cG
}
hY=au
cH:dr=hR+bF<<2
eR=eQ
hZ=bF
cI: *_i32(a,uint32(dr))=base.I32_wrap_i64(eR)&268435455
O=hZ+1
lr=int64(uint64(eR)>>28)
if lr==0{goto cJ
}
if O!=hY{dr=dr+4
eR=lr
hZ=O
goto cI
}
*_u16(a,uint32(c))=uint16(O)
base.Wasm_trap_unreachable()
for{}
cK:ds=h0
l=aw
goto cp
q:h0=dp-13
if 25<dp{dp=h0
bE=aw
N=bG
goto cA
}
goto cK
cB:aw=bE
bG=0
goto q
cC:lp=0
hV=0
goto cF
cG:hY=hX
goto cH
cJ: *_u16(a,uint32(c))=uint16(O)
aw=O
bG=O
goto q
p:ia=base.I32_div_s(f,int32(28))
mY=int32(*_u16(a,uint32(c)+2))
mZ=ia+mY
*_u16(a,uint32(c)+2)=uint16(mZ)
bI=base.I32_extend16_s(z)
if 128<=bI{goto g
}
if bI<=0{goto a
}
ib=28
bJ=f-ia*ib
dw=ib-bJ
ic=b+544
bK=0
if z&65535!=1{goto cL
}
ik=bK
il=bK
cM:im=ic+il<<2
in= *_i32(a,uint32(im))
*_i32(a,uint32(im))=int32(int64(in<<(uint(bJ)%32))+int64(ik))&268435455
dz=int32(uint32(in)>>(uint(dw)%32))
cN:if dz==0{goto a
}
m0=z+1
*_u16(a,uint32(c))=uint16(m0)
*_i32(a,uint32(ic+bI<<2))=dz
goto a
S:if l&65535==0{goto a
}
z=l
goto p
cq: *_i32(a,uint32(c))=0
goto Q
cr:lw=0
h5=0
goto cu
cv:h8=h7
goto cw
cy: *_u16(a,uint32(c))=uint16(ay)
z=ay
goto p
cL:az=b+548
id=bK
ie=bK
cO:ig=az-4
ih= *_i32(a,uint32(ig))
ii=268435455
*_i32(a,uint32(ig))=int32(int64(ih<<(uint(bJ)%32))+int64(id))&ii
ij= *_i32(a,uint32(az))
*_i32(a,uint32(az))=int32(int64(ij<<(uint(bJ)%32))+int64(int32(uint32(ih)>>(uint(dw)%32))))&ii
dx=int32(uint32(ij)>>(uint(dw)%32))
dy=ie+2
if bI&32766!=dy{az=az+8
id=dx
ie=dy
goto cO
}
if z&1==0{dz=dx
goto cN
}
ik=dx
il=dy
goto cM
bc:bL=dA
cP:m1= *_i32(a,uint32(c+bL&65535<<2))
if m1!=0{goto I
}
io=1
ip=bL-io
*_u16(a,uint32(c))=uint16(ip)
if io<base.I32_extend16_s(bL){bL=ip
goto cP
}
goto bd
be:eW=lz
is=ir
dB=b+28
cQ: *_i32(a,uint32(dB))=base.I32_wrap_i64(eW)&268435455
it=is+1
lA=int64(uint64(eW)>>28)
if lA!=0{eW=lA
is=it
dB=dB+4
goto cQ
}
*_u16(a,uint32(iq))=uint16(it)
goto bf
T:cc= *_i32(a,uint32(l2)+8)
if 0<cc{goto cR
}
cf=b+540
cg=0
j3=cg-cc
u=int32(*_i16(a,uint32(cf)))
if u==cg{goto r
}
j4=base.I32_div_s(j3,int32(28))
nc=int32(*_u16(a,uint32(cf)+2))
nd=j4+nc
*_u16(a,uint32(cf)+2)=uint16(nd)
if 128<=u{goto cS
}
if u<=0{goto r
}
j5=28
ch=j3-j4*j5
eb=j5-ch
j6=b+544
j7=0
if u!=1{goto cT
}
ke=j7
kf=cg
cU:kg=j6+kf<<2
kh= *_i32(a,uint32(kg))
*_i32(a,uint32(kg))=int32(int64(kh<<(uint(ch)%32))+int64(ke))&268435455
ee=int32(uint32(kh)>>(uint(eb)%32))
cV:if ee==0{goto r
}
ne=u+1
*_u16(a,uint32(cf))=uint16(ne)
*_i32(a,uint32(j6+u<<2))=ee
r:ef=b+540
eg=b+24
ci=int32(*_i16(a,uint32(ef)+2))
ki=int32(*_i16(a,uint32(ef)))
Y=ci+ki
aU=int32(*_i16(a,uint32(eg)+2))
nf=int32(*_i16(a,uint32(eg)))
eh=aU+nf
if Y<eh{goto cW
}
if eh<Y{goto cX
}
if aU<ci{goto cY
}
ei=ci
cZ:if Y<=ei{goto c0
}
ej=2
Z=Y
ek=eg+(Y<<(uint(ej)%32)-aU<<(uint(ej)%32))
el=ef+ki<<(uint(ej)%32)
kj=0
c1:em=0
if Z<=ci{aV=em
goto U
}
if Y<Z{aV=0
goto U
}
ng= *_i32(a,uint32(el))
aV=ng
U:if Z<=aU{aW=em
goto V
}
if eh<Z{aW=em
goto V
}
nh= *_i32(a,uint32(ek))
aW=nh
V:if uint32(aW)<uint32(aV){goto c2
}
kk=kj
c3:if uint32(aV)<uint32(aW){goto c4
}
en=kk
c5:if aV!=aW{goto c6
}
kl=4
km=Z-1
if ei<km{Z=km
ek=ek-kl
el=el-kl
kj=en
goto c1
}
aX=0
s:m.G0=b+1056
return aX
bg:i=b+540
if l1==0{goto d
}
bM=int32(*_u16(a,uint32(i)))
if bM==0{goto d
}
if l1<27{goto c7
}
iu=b+544
dC=l1
bN=bM
P=bM
c8:aA=P&65535
if aA==0{goto c9
}
bO=base.I32_extend16_s(P)
if bO<=0{aC=bN
bP=P
goto t
}
if aA==1{goto da
}
aB=b+548
eX=0
iv=0
db:iw=aB-4
lB=int64(*_u32(a,uint32(iw)))
lC=4195354525
lD=268435455
lE=lB*lC+eX&lD
ix=268435455
*_i32(a,uint32(iw))=base.I32_wrap_i64(lE)&ix
lF=int64(*_u32(a,uint32(aB)))
lG=27755575600
cl=28
lH=lB*lG+int64(uint64(eX)>>(uint(cl)%64))+int64(uint64(lE)>>(uint(cl)%64))
lI=lF*lC+lH&lD
*_i32(a,uint32(aB))=base.I32_wrap_i64(lI)&ix
eY=lF*lG+int64(uint64(lH)>>(uint(cl)%64))+int64(uint64(lI)>>(uint(cl)%64))
dD=iv+2
if bO&32766!=dD{aB=aB+8
eX=eY
iv=dD
goto db
}
if P&1==0{e0=eY
goto dc
}
eZ=eY
iy=dD
dd:iz=iu+iy<<2
lJ=int64(*_u32(a,uint32(iz)))
lK=lJ*4195354525+eZ&268435455
*_i32(a,uint32(iz))=base.I32_wrap_i64(lK)&268435455
lL=28
e0=lJ*27755575600+int64(uint64(eZ)>>(uint(lL)%64))+int64(uint64(lK)>>(uint(lL)%64))
dc:if e0==0{aC=bN
bP=P
goto t
}
if 127<uint32(aA){goto u
}
iA=128
if uint32(aA)<=uint32(iA){goto de
}
iB=aA
df:dE=iu+bO<<2
e1=e0
iC=bO
dg: *_i32(a,uint32(dE))=base.I32_wrap_i64(e1)&268435455
Q=iC+1
lM=int64(uint64(e1)>>28)
if lM==0{goto dh
}
if Q!=iB{dE=dE+4
e1=lM
iC=Q
goto dg
}
*_u16(a,uint32(i))=uint16(Q)
base.Wasm_trap_unreachable()
for{}
W:goto T
u:base.Wasm_trap_unreachable()
for{}
d:goto W
X:if 13<=bQ{goto di
}
dI=bQ
n=bR
dj:if dI<=0{goto Y
}
iO= *_i32(a,uint32(dI<<2)+uint32(_consts[178]))
switch iO{case 0:goto dk
case 1:goto Y
default:}
if n&65535==0{goto d
}
bV=base.I32_extend16_s(n)
if bV<=0{A=n
goto v
}
e5=base.I64_extend_i32_u(iO)
if n&65535==1{goto dl
}
aG=b+548
lV=0
iP=0
dm:iQ=aG-4
nX=int64(*_u32(a,uint32(iQ)))
lW=nX*e5+lV
iR=268435455
*_i32(a,uint32(iQ))=base.I32_wrap_i64(lW)&iR
nY=int64(*_u32(a,uint32(aG)))
lX=28
lY=nY*e5+int64(uint64(lW)>>(uint(lX)%64))
*_i32(a,uint32(aG))=base.I32_wrap_i64(lY)&iR
e6=int64(uint64(lY)>>(uint(lX)%64))
dJ=iP+2
if bV&32766!=dJ{aG=aG+8
lV=e6
iP=dJ
goto dm
}
if n&1==0{e7=e6
goto dn
}
lZ=e6
iS=dJ
do:iT=b+544+iS<<2
nZ=int64(*_u32(a,uint32(iT)))
l3=nZ*e5+lZ
*_i32(a,uint32(iT))=base.I32_wrap_i64(l3)&268435455
e7=int64(uint64(l3)>>28)
dn:if e7==0{A=n
goto v
}
dK=n&65535
if 127<uint32(dK){goto u
}
iU=128
if uint32(dK)<=uint32(iU){goto dp
}
iV=dK
dq:dL=bV<<2+i+4
e8=e7
iW=bV
dr: *_i32(a,uint32(dL))=base.I32_wrap_i64(e8)&268435455
aH=iW+1
l4=int64(uint64(e8)>>28)
if l4==0{goto ds
}
if aH!=iV{dL=dL+4
e8=l4
iW=aH
goto dr
}
*_u16(a,uint32(i))=uint16(aH)
base.Wasm_trap_unreachable()
for{}
c7:bQ=l1
bR=bM
goto X
dt:bQ=iD
bR=aC
goto X
t:iD=dC-27
if 53<dC{dC=iD
bN=aC
P=bP
goto c8
}
goto dt
c9:aC=bN
bP=0
goto t
da:eZ=0
iy=0
goto dd
de:iB=iA
goto df
dh: *_u16(a,uint32(i))=uint16(Q)
aC=Q
bP=Q
goto t
di:iE=b+544
dF=bQ
bS=bR
R=bR
du:aD=R&65535
if aD==0{goto dv
}
bT=base.I32_extend16_s(R)
if bT<=0{aF=bS
bU=R
goto w
}
if aD==1{goto dw
}
aE=b+548
lN=0
iF=0
dx:iG=aE-4
nU=int64(*_u32(a,uint32(iG)))
lO=1220703125
lP=nU*lO+lN
iH=268435455
*_i32(a,uint32(iG))=base.I32_wrap_i64(lP)&iH
nV=int64(*_u32(a,uint32(aE)))
lQ=28
lR=nV*lO+int64(uint64(lP)>>(uint(lQ)%64))
*_i32(a,uint32(aE))=base.I32_wrap_i64(lR)&iH
e2=int64(uint64(lR)>>(uint(lQ)%64))
dG=iF+2
if bT&32766!=dG{aE=aE+8
lN=e2
iF=dG
goto dx
}
if R&1==0{e3=e2
goto dy
}
lS=e2
iI=dG
dz:iJ=iE+iI<<2
nW=int64(*_u32(a,uint32(iJ)))
lT=nW*1220703125+lS
*_i32(a,uint32(iJ))=base.I32_wrap_i64(lT)&268435455
e3=int64(uint64(lT)>>28)
dy:if e3==0{aF=bS
bU=R
goto w
}
if 127<uint32(aD){goto u
}
iK=128
if uint32(aD)<=uint32(iK){goto dA
}
iL=aD
dB:dH=iE+bT<<2
e4=e3
iM=bT
dC: *_i32(a,uint32(dH))=base.I32_wrap_i64(e4)&268435455
S=iM+1
lU=int64(uint64(e4)>>28)
if lU==0{goto dD
}
if S!=iL{dH=dH+4
e4=lU
iM=S
goto dC
}
*_u16(a,uint32(i))=uint16(S)
base.Wasm_trap_unreachable()
for{}
dE:dI=iN
n=aF
goto dj
w:iN=dF-13
if 25<dF{dF=iN
bS=aF
R=bU
goto du
}
goto dE
dv:aF=bS
bU=0
goto w
dw:lS=0
iI=0
goto dz
dA:iL=iK
goto dB
dD: *_u16(a,uint32(i))=uint16(S)
aF=S
bU=S
goto w
v:iX=base.I32_div_s(l1,int32(28))
m3=int32(*_u16(a,uint32(i)+2))
m4=iX+m3
*_u16(a,uint32(i)+2)=uint16(m4)
bW=base.I32_extend16_s(A)
if 128<=bW{goto u
}
if bW<=0{goto d
}
iY=28
bX=l1-iX*iY
dM=iY-bX
iZ=b+544
bY=0
if A&65535!=1{goto dF
}
i6=bY
i7=bY
dG:i8=iZ+i7<<2
i9= *_i32(a,uint32(i8))
*_i32(a,uint32(i8))=int32(int64(i9<<(uint(bX)%32))+int64(i6))&268435455
dP=int32(uint32(i9)>>(uint(dM)%32))
dH:if dP==0{goto d
}
m5=A+1
*_u16(a,uint32(i))=uint16(m5)
*_i32(a,uint32(iZ+bW<<2))=dP
goto d
Y:if n&65535==0{goto d
}
A=n
goto v
dk: *_i32(a,uint32(i))=0
goto W
dl:lZ=0
iS=0
goto do
dp:iV=iU
goto dq
ds: *_u16(a,uint32(i))=uint16(aH)
A=aH
goto v
dF:aI=b+548
i0=bY
i1=bY
dI:i2=aI-4
i3= *_i32(a,uint32(i2))
i4=268435455
*_i32(a,uint32(i2))=int32(int64(i3<<(uint(bX)%32))+int64(i0))&i4
i5= *_i32(a,uint32(aI))
*_i32(a,uint32(aI))=int32(int64(i5<<(uint(bX)%32))+int64(int32(uint32(i3)>>(uint(dM)%32))))&i4
dN=int32(uint32(i5)>>(uint(dM)%32))
dO=i1+2
if bW&32766!=dO{aI=aI+8
i0=dN
i1=dO
goto dI
}
if A&1==0{dP=dN
goto dH
}
i6=dN
i7=dO
goto dG
Z:goto T
k:base.Wasm_trap_unreachable()
for{}
b:goto Z
aa:if 13<=b3{goto dJ
}
dW=b3
o=b4
dK:if dW<=0{goto ab
}
jv= *_i32(a,uint32(dW<<2)+uint32(_consts[178]))
switch jv{case 0:goto dL
case 1:goto ab
default:}
if o&65535==0{goto b
}
b8=base.I32_extend16_s(o)
if b8<=0{B=o
goto x
}
fh=base.I64_extend_i32_u(jv)
if o&65535==1{goto dM
}
aP=b+32
mp=0
jw=0
dN:jx=aP-4
n3=int64(*_u32(a,uint32(jx)))
mq=n3*fh+mp
jy=268435455
*_i32(a,uint32(jx))=base.I32_wrap_i64(mq)&jy
n4=int64(*_u32(a,uint32(aP)))
mr=28
ms=n4*fh+int64(uint64(mq)>>(uint(mr)%64))
*_i32(a,uint32(aP))=base.I32_wrap_i64(ms)&jy
fi=int64(uint64(ms)>>(uint(mr)%64))
dX=jw+2
if b8&32766!=dX{aP=aP+8
mp=fi
jw=dX
goto dN
}
if o&1==0{fj=fi
goto dO
}
mt=fi
jz=dX
dP:jA=b+28+jz<<2
n5=int64(*_u32(a,uint32(jA)))
mu=n5*fh+mt
*_i32(a,uint32(jA))=base.I32_wrap_i64(mu)&268435455
fj=int64(uint64(mu)>>28)
dO:if fj==0{B=o
goto x
}
dY=o&65535
if 127<uint32(dY){goto k
}
jB=128
if uint32(dY)<=uint32(jB){goto dQ
}
jC=dY
dR:dZ=b8<<2+j+4
fk=fj
jD=b8
dS: *_i32(a,uint32(dZ))=base.I32_wrap_i64(fk)&268435455
aQ=jD+1
mv=int64(uint64(fk)>>28)
if mv==0{goto dT
}
if aQ!=jC{dZ=dZ+4
fk=mv
jD=aQ
goto dS
}
*_u16(a,uint32(j))=uint16(aQ)
base.Wasm_trap_unreachable()
for{}
bh:b3=T
b4=bZ
goto aa
dU:b3=jk
b4=aL
goto aa
j:jk=dQ-27
if 53<dQ{dQ=jk
b0=aL
U=b2
goto bi
}
goto dU
bj:aL=b0
b2=0
goto j
bk:fb=0
jf=0
goto bn
bo:ji=jh
goto bp
br: *_u16(a,uint32(j))=uint16(V)
aL=V
b2=V
goto j
dJ:jl=b+28
dT=b3
b5=b4
W=b4
dV:aM=W&65535
if aM==0{goto dW
}
b6=base.I32_extend16_s(W)
if b6<=0{aO=b5
b7=W
goto y
}
if aM==1{goto dX
}
aN=b+32
mh=0
jm=0
dY:jn=aN-4
n0=int64(*_u32(a,uint32(jn)))
mi=1220703125
mj=n0*mi+mh
jo=268435455
*_i32(a,uint32(jn))=base.I32_wrap_i64(mj)&jo
n1=int64(*_u32(a,uint32(aN)))
mk=28
ml=n1*mi+int64(uint64(mj)>>(uint(mk)%64))
*_i32(a,uint32(aN))=base.I32_wrap_i64(ml)&jo
fe=int64(uint64(ml)>>(uint(mk)%64))
dU=jm+2
if b6&32766!=dU{aN=aN+8
mh=fe
jm=dU
goto dY
}
if W&1==0{ff=fe
goto dZ
}
mm=fe
jp=dU
d0:jq=jl+jp<<2
n2=int64(*_u32(a,uint32(jq)))
mn=n2*1220703125+mm
*_i32(a,uint32(jq))=base.I32_wrap_i64(mn)&268435455
ff=int64(uint64(mn)>>28)
dZ:if ff==0{aO=b5
b7=W
goto y
}
if 127<uint32(aM){goto k
}
jr=128
if uint32(aM)<=uint32(jr){goto d1
}
js=aM
d2:dV=jl+b6<<2
fg=ff
jt=b6
d3: *_i32(a,uint32(dV))=base.I32_wrap_i64(fg)&268435455
X=jt+1
mo=int64(uint64(fg)>>28)
if mo==0{goto d4
}
if X!=js{dV=dV+4
fg=mo
jt=X
goto d3
}
*_u16(a,uint32(j))=uint16(X)
base.Wasm_trap_unreachable()
for{}
d5:dW=ju
o=aO
goto dK
y:ju=dT-13
if 25<dT{dT=ju
b5=aO
W=b7
goto dV
}
goto d5
dW:aO=b5
b7=0
goto y
dX:mm=0
jp=0
goto d0
d1:js=jr
goto d2
d4: *_u16(a,uint32(j))=uint16(X)
aO=X
b7=X
goto y
x:jE=base.I32_div_s(T,int32(28))
m6=int32(*_u16(a,uint32(j)+2))
m7=jE+m6
*_u16(a,uint32(j)+2)=uint16(m7)
b9=base.I32_extend16_s(B)
if 128<=b9{goto k
}
if b9<=0{goto b
}
d0=28
ca=T-jE*d0
d1=d0-ca
jF=b+d0
cb=0
if B&65535!=1{goto d6
}
jM=cb
jN=cb
d7:jO=jF+jN<<2
jP= *_i32(a,uint32(jO))
*_i32(a,uint32(jO))=int32(int64(jP<<(uint(ca)%32))+int64(jM))&268435455
d4=int32(uint32(jP)>>(uint(d1)%32))
d8:if d4==0{goto b
}
m8=B+1
*_u16(a,uint32(j))=uint16(m8)
*_i32(a,uint32(jF+b9<<2))=d4
goto b
ab:if o&65535==0{goto b
}
B=o
goto x
dL: *_i32(a,uint32(j))=0
goto Z
dM:mt=0
jz=0
goto dP
dQ:jC=jB
goto dR
dT: *_u16(a,uint32(j))=uint16(aQ)
B=aQ
goto x
d6:aR=b+32
jG=cb
jH=cb
d9:jI=aR-4
jJ= *_i32(a,uint32(jI))
jK=268435455
*_i32(a,uint32(jI))=int32(int64(jJ<<(uint(ca)%32))+int64(jG))&jK
jL= *_i32(a,uint32(aR))
*_i32(a,uint32(aR))=int32(int64(jL<<(uint(ca)%32))+int64(int32(uint32(jJ)>>(uint(d1)%32))))&jK
d2=int32(uint32(jL)>>(uint(d1)%32))
d3=jH+2
if b9&32766!=d3{aR=aR+8
jG=d2
jH=d3
goto d9
}
if B&1==0{d4=d2
goto d8
}
jM=d2
jN=d3
goto d7
cR:cd=b+24
d5=0
t=int32(*_i16(a,uint32(cd)))
if t==d5{goto B
}
jQ=base.I32_div_s(cc,int32(28))
m9=int32(*_u16(a,uint32(cd)+2))
na=jQ+m9
*_u16(a,uint32(cd)+2)=uint16(na)
if 128<=t{goto ea
}
if t<=0{goto B
}
d6=28
ce=cc-jQ*d6
d7=d6-ce
jR=b+d6
jS=0
if t!=1{goto eb
}
jZ=jS
j0=d5
ec:j1=jR+j0<<2
j2= *_i32(a,uint32(j1))
*_i32(a,uint32(j1))=int32(int64(j2<<(uint(ce)%32))+int64(jZ))&268435455
ea=int32(uint32(j2)>>(uint(d7)%32))
ed:if ea==0{goto B
}
nb=t+1
*_u16(a,uint32(cd))=uint16(nb)
*_i32(a,uint32(jR+t<<2))=ea
B:goto r
ea:base.Wasm_trap_unreachable()
for{}
eb:aS=b+32
jT=jS
jU=d5
ee:jV=aS-4
jW= *_i32(a,uint32(jV))
jX=268435455
*_i32(a,uint32(jV))=int32(int64(jW<<(uint(ce)%32))+int64(jT))&jX
jY= *_i32(a,uint32(aS))
*_i32(a,uint32(aS))=int32(int64(jY<<(uint(ce)%32))+int64(int32(uint32(jW)>>(uint(d7)%32))))&jX
d8=int32(uint32(jY)>>(uint(d7)%32))
d9=jU+2
if t&32766!=d9{aS=aS+8
jT=d8
jU=d9
goto ee
}
if t&1==0{ea=d8
goto ed
}
jZ=d8
j0=d9
goto ec
cS:base.Wasm_trap_unreachable()
for{}
cT:aT=b+548
j8=j7
j9=cg
ef:ka=aT-4
kb= *_i32(a,uint32(ka))
kc=268435455
*_i32(a,uint32(ka))=int32(int64(kb<<(uint(ch)%32))+int64(j8))&kc
kd= *_i32(a,uint32(aT))
*_i32(a,uint32(aT))=int32(int64(kd<<(uint(ch)%32))+int64(int32(uint32(kb)>>(uint(eb)%32))))&kc
ec=int32(uint32(kd)>>(uint(eb)%32))
ed=j9+2
if u&32766!=ed{aT=aT+8
j8=ec
j9=ed
goto ef
}
if u&1==0{ee=ec
goto cV
}
ke=ec
kf=ed
goto cU
cW:aX= -1
goto s
cX:aX=1
goto s
cY:ei=aU
goto cZ
c0:aX=0
goto s
c6:aX=en
goto s
c2:kk=1
goto c3
c4:en= -1
goto c5
}
func Fn33500(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var k,S,T,U,b,V,W,l,c,X,e,p,n,Y,u,Z int32
var d,v,aa,ab,w,ac,x,y,ad,ae,z,af,A,ag,B,C int32
var ah,ai,aj,D,q,E,o,g,F,r,G,H,I,J,K,L int32
var N,O,s,P,ak,al,am,an,ao,ap,aq,Q,ar,R,h,i int32
var as,at,au,av,aw,ax,ay,az,aA,t,aB,aC,aD,aE,aF,aG int32
var aH,f,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var j,aW int64
_,_,_,_,_,_,_=X,ao,au,aw,az,aE,aR
k=0
S=m.G0
T=m.G4
if S-T<65536{goto g
}
U=m.G0
b=U-416
m.G0=b
V= *_i32(a,uint32(l0)+80)
if l1!=V{goto e
}
W= *_i32(a,uint32(l0)+348)
if W==0{goto e
}
l=0
*_i32(a,uint32(b)+412)=l
c=b+40
*_i32(a,uint32(c))=25842336
X=Fn32068(m,b+44)
a=m.M
*_i32(a,uint32(c)+280)=l
*_u8(a,uint32(c)+148)=uint8(l)
*_i32(a,uint32(c)+144)=8
*_i32(a,uint32(c)+140)=b+192
*_u8(a,uint32(c)+136)=uint8(l)
*_i32(a,uint32(c))=25858020
e=b+328
j=0
*_i64(a,uint32(e)+8)=j
p=0
*_u8(a,uint32(e)+4)=uint8(p)
*_u16(a,uint32(e)+16)=uint16(p)
*_i64(a,uint32(e)+24)=j
*_i64(a,uint32(e)+32)=j
*_i64(a,uint32(e)+40)=j
*_i64(a,uint32(e)+48)=j
*_u16(a,uint32(e)+56)=uint16(p)
*_i32(a,uint32(e))=25855028
n=b+392
Y=17
*_u8(a,uint32(n)+10)=uint8(Y)
u=0
*_u16(a,uint32(n)+8)=uint16(u)
*_i32(a,uint32(n)+4)=u
*_i32(a,uint32(n))=25849780
*_i32(a,uint32(c)+364)=9844351
Fn32409(m,e,base.I64_extend_i32_s(l3))
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d=b+32
*_i32(a,uint32(d)+4)=1
*_i32(a,uint32(d))=c
v=b+412
aa= *_i32(a,uint32(v))
if aa<=0{goto h
}
d:w=b+412
ac= *_i32(a,uint32(w))
if ac<=0{goto i
}
j:A=b+412
ag= *_i32(a,uint32(A))
if ag<=0{goto k
}
l:aW= *_i64(a,uint32(d))
D=0
*_i32(a,uint32(d))=D
*_i64(a,uint32(b)+12)=aW
q=b+20
E= *_i32(a,uint32(l0)+348)
o=b+12
g=b+412
F= *_i32(a,uint32(g))
if D<F{h=F
i=k
goto b
}
r= *_i32(a,uint32(o))
if r==0{goto m
}
H= *_i32(a,uint32(E)+12)
if H!=0{goto n
}
o:J=27
*_i32(a,uint32(g))=J
h=J
i=k
b: *_i32(a,uint32(q)+8)=h
*_i32(a,uint32(q)+4)=i
*_i32(a,uint32(q))=25857988
Fn33476(m,b+12)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+412)
if 0<at{goto p
}
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=26254056
au=Fn32257(m,b+20,b+4,b+412)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b)+24)=0
q:aw=Fn32621(m,b+20)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn33476(m,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn32623(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c:m.G0=b+416
return
g:base.Wasm_trap_unreachable()
for{}
e:if l1==0{goto c
}
t=Fn15043(m,l1,25862280,25880016,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if t!=0{goto r
}
*_i32(a,uint32(b)+52)=0
*_i64(a,uint32(b)+44)=4294967295
*_i32(a,uint32(b)+40)=25842244
aG= *_i32(a,uint32(l1))
aH= *_i32(a,uint32(aG)+16)
f=m.T0[aH].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(f))
aK= *_i32(a,uint32(aJ)+112)
m.T0[aK].(func(*base.Module,int32,int32))(m,f,l4)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(f))
aN= *_i32(a,uint32(aM)+108)
m.T0[aN].(func(*base.Module,int32,int32))(m,f,l5)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(f))
aQ= *_i32(a,uint32(aP)+44)
aR=m.T0[aQ].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l3,l2,b+40)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(f))
aU= *_i32(a,uint32(aT)+4)
m.T0[aU].(func(*base.Module,int32))(m,f)
a=m.M
aV=m.ExcPending
if aV==0{goto c
}
a:return
h:if c==0{goto s
}
ab=int32(*_u8(a,uint32(b+328)+16))
if ab&1!=0{goto t
}
*_i32(a,uint32(d)+4)=1
goto d
s: *_i32(a,uint32(v))=1
goto d
t: *_i32(a,uint32(d)+4)=2
goto d
i:x= *_i32(a,uint32(d))
if x==0{goto u
}
y=x+288
ad= *_i32(a,uint32(y)+36)
if l4<ad{goto v
}
w:ae= *_i32(a,uint32(d))
z=ae+288
af= *_i32(a,uint32(z)+36)
if af<l4{goto x
}
f:goto j
u: *_i32(a,uint32(w))=27
goto f
v: *_i32(a,uint32(y)+36)=l4
goto w
x: *_i32(a,uint32(z)+36)=l4
goto f
k:B= *_i32(a,uint32(d))
if B==0{goto y
}
C=B+288
ah= *_i32(a,uint32(C)+36)
if l5<ah{goto z
}
A:ai= *_i32(a,uint32(d))
Fn32401(m,ai+288,l5)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
B:goto l
y: *_i32(a,uint32(A))=27
goto B
z: *_i32(a,uint32(C)+36)=l5
goto A
m:G=1
*_i32(a,uint32(g))=G
h=G
i=k
goto b
C:K= *_i32(a,uint32(o)+4)
if K!=0{goto D
}
L=3
E:if K!=2{goto F
}
N=0
G:O= *_i32(a,uint32(H+N<<2)+4)
s=r+4
P=0
ak=Fn32494(m,I,r+288,s,P,g)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(O))
an= *_i32(a,uint32(am)+8)
ao=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,O,s,P,ak,g)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn32081(m,s,g)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Q= *_i32(a,uint32(g))
if 0<Q{h=Q
i=k
goto b
}
ar= *_i32(a,uint32(o))
R=0
*_i32(a,uint32(o))=R
h=R
i=ar
goto b
n:I= *_i32(a,uint32(E)+8)
if I!=0{goto C
}
goto o
D:L=2
goto E
F:N=L
goto G
p: *_i32(a,uint32(b)+24)=0
goto q
r: *_i32(a,uint32(b)+40)=25842244
*_i32(a,uint32(b)+52)=0
*_i64(a,uint32(b)+44)=4294967295
aC= *_i32(a,uint32(t))
aD= *_i32(a,uint32(aC)+44)
aE=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,t,l3,l2,b+40)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto c
goto c
}
func Fn33978(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aK,aL,aM,b,Q,aN,aO,aP,r,R,aQ,aR,aS,S,aT,aU int32
var T,aV,aW,s,aX,U,aY,V,W,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,X,d,Y,a7,a8,Z,a9,ba,f,bb,aa,t,ab,bc,u int32
var g,v,ac,h,bd,ad,ae,af,ag,be,w,x,bf,y,ah,bg int32
var bh,bi,bj,bk,ai,bl,bm,i,bn,aj,z,ak,bo,A,j,B int32
var al,k,bp,am,an,ao,ap,bq,C,D,c,br,E,bs,l,aq int32
var ar,bt,bu,bv,bw,bx,by,bz,bA,bB,e,bC,as,F,bD,at int32
var n,bE,au,G,bF,av,o,H,aw,bG,I,ax,ay,az,J,aA int32
var p,bH,aB,aC,q,aD,bI,K,bJ,bK,bL,bM,bN,bO,bP,L int32
var N,bQ,aE,bR,bS,bT,bU,aF,bV,aG,aH,bW,bX,bY,O,P int32
var bZ,aI,b0,b1,b2,b3,b4,b5,aJ,b6 int32
_,_,_,_,_,_,_,_,_,_,_,_=a2,a4,bh,bu,bw,by,bL,bN,bT,bW,b2,b4
aK=m.G0
aL=m.G4
if aK-aL<65536{goto l
}
aM=m.G0
b=aM-224
m.G0=b
Q=int32(*_u16(a,uint32(l1)+4))
if Q&1!=0{goto m
}
aP= *_i32(a,uint32(l1)+8)
r=base.I32_extend16_s(Q)
if r<0{goto n
}
R=r>>5
o:if R==0{goto c
}
aQ=r&30
*_u16(a,uint32(l1)+4)=uint16(aQ)
c:aR= *_i32(a,uint32(l0)+84)
if aR<=0{goto d
}
aS= *_i32(a,uint32(l0)+68)
if aS==0{goto d
}
S=2
*_u16(a,uint32(b)+164)=uint16(S)
*_i32(a,uint32(b)+160)=26254004
aT=Fn35502(m,l1,25890108,0,S)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
T= *_i32(a,uint32(l0)+68)
aV= *_i32(a,uint32(T)+4)
aW= *_i32(a,uint32(aV)+12)
s=m.T0[aW].(func(*base.Module,int32,int32,int32)int32)(m,T+4,b+160,l2)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
U=0
aY= *_i32(a,uint32(s)+8)
V=int32(*_i16(a,uint32(s)+4))
if V<U{goto p
}
W=V>>5
q:aZ=Fn35560(m,aT,s,U,W)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=59
*_u16(a,uint32(b)+96)=uint16(a1)
a2=Fn35502(m,aZ,b+96,0,1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(b)+24)=25890108
a4=Fn35521(m,b+160)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d:a6= *_i32(a,uint32(l0)+80)
if 0<a6{goto r
}
s:m.G0=b+224
return l1
l:base.Wasm_trap_unreachable()
for{}
m:aN=int32(*_u8(a,uint32(l1)+4))
if aN&1!=0{goto t
}
u:goto c
t:aO=2
*_u16(a,uint32(l1)+4)=uint16(aO)
goto u
n:R=aP
goto o
a:return 0
p:W=aY
goto q
r:X=l1+6
d=0
Y=0
v:a7=2
*_u16(a,uint32(b)+164)=uint16(a7)
*_i32(a,uint32(b)+160)=26254004
a8= *_i32(a,uint32(l0)+76)
Z= *_i32(a,uint32(a8+d))
a9= *_i32(a,uint32(Z))
ba= *_i32(a,uint32(a9)+52)
f=m.T0[ba].(func(*base.Module,int32)int32)(m,Z)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
aa=0
t=5
ab=int32(*_u16(a,uint32(f)+4))
if ab&1!=0{goto w
}
bc= *_i32(a,uint32(f)+8)
u=base.I32_extend16_s(ab)
if u<0{goto x
}
g=u>>5
y:if aa<g{goto z
}
v=g
A:ac=g-v
if t<ac{goto B
}
h=ac
C:bd= *_i32(a,uint32(f)+16)
ad=25890010
if t!=h{goto D
}
ae=1
if h==0{w=ae
goto e
}
if u&2!=0{goto E
}
af=bd
F:ag=v<<1+af
if ag==ad{w=ae
goto e
}
be=Fn35777(m,ag,ad,h)
a=m.M
w=base.B2i32(be==0)
e:x=w
f: *_i32(a,uint32(b)+20)=25890010
bf= *_i32(a,uint32(l0)+76)
y= *_i32(a,uint32(bf+d))
ah= *_i32(a,uint32(y))
if x!=0{goto G
}
bB= *_i32(a,uint32(ah)+52)
e=m.T0[bB].(func(*base.Module,int32)int32)(m,y)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
as=59
F=0
bD= *_i32(a,uint32(e)+8)
at=int32(*_i16(a,uint32(e)+4))
if at<F{goto H
}
n=at>>5
I:bE= *_i32(a,uint32(e)+16)
au=int32(*_u16(a,uint32(e)+4))
if au&2!=0{goto J
}
G=bE
K:bF= *_i32(a,uint32(e)+8)
av=base.I32_extend16_s(au)
if av<0{goto L
}
o=av>>5
M:if F<o{goto N
}
H=o
O:aw=0
bG=m.G0
I=bG-16
m.G0=I
*_u16(a,uint32(I)+14)=uint16(as)
ax=o-H
if n<ax{goto P
}
ay=ax
Q:az=0
if az<=n{goto R
}
J=az
S:if J<=0{q=aw
goto g
}
aA=J<<1
p=G+H<<1
T:bH=int32(*_u16(a,uint32(p)))
if as==bH{goto U
}
aB=2
aC=aA-aB
if aC!=0{aA=aC
p=p+aB
goto T
}
q=aw
g:m.G0=I+16
if q!=0{goto V
}
aD= -1
W:bI= *_i32(a,uint32(l0)+76)
K= *_i32(a,uint32(bI+d))
if 0<=aD{goto X
}
bN=Fn34184(m,K,b+160,l2)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
b:bP= *_i32(a,uint32(l1)+8)
L=int32(*_i16(a,uint32(l1)+4))
if L<0{goto Y
}
N=L>>5
Z:if N==0{goto h
}
bQ= *_i32(a,uint32(l1)+16)
if L&2!=0{goto aa
}
aE=bQ
ab:bR=int32(*_u16(a,uint32(N<<1+aE-2)))
if bR==10{goto h
}
bS=10
*_u16(a,uint32(b)+96)=uint16(bS)
bT=Fn35502(m,l1,b+96,0,1)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
h:aF=0
bV= *_i32(a,uint32(b)+168)
aG=int32(*_i16(a,uint32(b)+164))
if aG<aF{goto ac
}
aH=aG>>5
ad:bW=Fn35560(m,l1,b+160,aF,aH)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY= *_i32(a,uint32(l1)+8)
O=int32(*_i16(a,uint32(l1)+4))
if O<0{goto ae
}
P=O>>5
af:if P==0{goto i
}
bZ= *_i32(a,uint32(l1)+16)
if O&2!=0{goto ag
}
aI=bZ
ah:b0=int32(*_u16(a,uint32(P<<1+aI-2)))
if b0==59{goto i
}
b1=59
*_u16(a,uint32(b)+96)=uint16(b1)
b2=Fn35502(m,l1,b+96,0,1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
i:b4=Fn35521(m,b+160)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
aJ=Y+1
b6= *_i32(a,uint32(l0)+80)
if aJ<b6{d=d+4
Y=aJ
goto v
}
goto s
w:x=0
goto f
x:g=bc
goto y
z:v=aa
goto A
B:h=t
goto C
D:x=0
goto f
E:af=f+6
goto F
G:bg= *_i32(a,uint32(ah)+56)
bh=m.T0[bg].(func(*base.Module,int32,int32,int32)int32)(m,y,b+160,l2)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if d==0{goto b
}
bj= *_i32(a,uint32(l0)+84)
if bj<2{goto b
}
bk= *_i32(a,uint32(l0)+76)
ai= *_i32(a,uint32(bk+d-4))
bl= *_i32(a,uint32(ai))
bm= *_i32(a,uint32(bl)+52)
i=m.T0[bm].(func(*base.Module,int32)int32)(m,ai)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
aj=0
z=5
ak=int32(*_u16(a,uint32(i)+4))
if ak&1!=0{goto ai
}
bo= *_i32(a,uint32(i)+8)
A=base.I32_extend16_s(ak)
if A<0{goto aj
}
j=A>>5
ak:if aj<j{goto al
}
B=j
am:al=j-B
if z<al{goto an
}
k=al
ao:bp= *_i32(a,uint32(i)+16)
am=25890010
if z!=k{goto ap
}
an=1
if k==0{C=an
goto j
}
if A&2!=0{goto aq
}
ao=bp
ar:ap=B<<1+ao
if ap==am{C=an
goto j
}
bq=Fn35777(m,ap,am,k)
a=m.M
C=base.B2i32(bq==0)
j:D=C
k: *_i32(a,uint32(b)+16)=25890010
if D==0{goto b
}
*_i32(a,uint32(b)+28)=25890114
c=b+32
br=8
*_u16(a,uint32(c)+4)=uint16(br)
*_i32(a,uint32(c))=26254004
E= *_i32(a,uint32(b+28))
if E==0{goto as
}
l=Fn35766(m,E)
a=m.M
aq=int32(*_u16(a,uint32(c)+4))
if l<=1023{goto at
}
*_i32(a,uint32(c)+8)=l
ar=aq| -32
au: *_i32(a,uint32(c)+16)=E
*_u16(a,uint32(c)+4)=uint16(ar)
*_i32(a,uint32(c)+12)=l+1
av:Fn35501(m,b+96,c,b+160)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn35529(m,b+160,b+96)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn35521(m,b+96)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn35521(m,c)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+12)=bA
goto b
ai:D=0
goto k
aj:j=bo
goto ak
al:B=aj
goto am
an:k=z
goto ao
ap:D=0
goto k
aq:ao=i+6
goto ar
as:bs=2
*_u16(a,uint32(c)+4)=uint16(bs)
goto av
at:ar=aq&31|l<<5
goto au
H:n=bD
goto I
J:G=e+6
goto K
L:o=bF
goto M
N:H=F
goto O
P:ay=n
goto Q
R:J=ay
goto S
U:q=p
goto g
V:aD=(q-G)>>1
goto W
X:bJ= *_i32(a,uint32(K))
bK= *_i32(a,uint32(bJ)+56)
bL=m.T0[bK].(func(*base.Module,int32,int32,int32)int32)(m,K,b+160,l2)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto b
Y:N=bP
goto Z
aa:aE=X
goto ab
ac:aH=bV
goto ad
ae:P=bY
goto af
ag:aI=X
goto ah
}
func Fn34693(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,W,b,X,Y,Z,H,aa,d,ab,ac,i,I,e,ad,ae int32
var af,ag,ah,ai,J,aj,ak,al,j,am,an,ao,ap,f,r,k int32
var s,K,aq,ar,as,t,g,L,at,au,av,aw,ax,u,N,v int32
var l,w,ay,O,x,n,az,aA,aB,o,P,aC,y,z,aD,aE int32
var aF,A,aG,Q,aH,B,R,C,p,D,S,aI,q,T,aJ,aK int32
var aL,aM,aN,E,U,F,V,G,aO,h int32
var aP,aQ int64
c=0
W= *_i32(a,uint32(l2))
if c<W{h=c
goto b
}
b=l0+24
X= *_i32(a,uint32(l0)+8)
Y= *_i32(a,uint32(b+X<<2))
if Y-15<l1{goto g
}
h:if l1<16{f=c
r=c
goto e
}
aa= *_i32(a,uint32(l0)+4)
d=Fn34679(m,aa,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(b+ac<<2))
if base.B2i32(i<l1)&base.B2i32(d-15<=i)!=0{k=i
goto c
}
if 15<=d{goto i
}
ao= *_i32(a,uint32(l0)+8)
ap= *_i32(a,uint32(b+ao<<2))
if ap<=l1+15{k=i
goto c
}
f=c
r=0
e: *_u16(a,uint32(l0)+536)=uint16(r)
*_i32(a,uint32(l0)+24)=f
*_i32(a,uint32(l0)+20)=0
*_i32(a,uint32(l0)+16)=f
*_i64(a,uint32(l0)+8)=0
k=f
c:if k<l1{goto f
}
n=1
az= *_i32(a,uint32(l0)+8)
aA= *_i32(a,uint32(b+az<<2))
if aA<=l1{h=n
goto b
}
j:Fn34696(m,l0,l2)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
o= *_i32(a,uint32(l0)+8)
P=b+o<<2
aC= *_i32(a,uint32(P))
if l1<aC{goto j
}
*_i32(a,uint32(l0)+20)=o
y= *_i32(a,uint32(P))
*_i32(a,uint32(l0)+16)=y
if y<l1{goto k
}
q=o
T=y
l:if T<=l1{h=n
goto b
}
aJ= *_i32(a,uint32(l2))
if 0<aJ{h=n
goto b
}
aK= *_i32(a,uint32(l0)+8)
if aK==q{goto m
}
E=(q-1)&127
*_i32(a,uint32(l0)+20)=E
U= *_i32(a,uint32(b+E<<2))
*_i32(a,uint32(l0)+16)=U
F=E
V=U
n:G= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(G)+288)=uint8(base.B2i32(F==q))
*_i32(a,uint32(G)+232)=V
aO=int32(*_u16(a,uint32(l0+F<<1+536)))
*_i32(a,uint32(G)+236)=aO
h=n
b:return h
g:Z= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(b+Z<<2))
if l1<H+15{k=H
goto c
}
goto h
a:return 0
i:I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(I)+232)=d
e=Fn34678(m,I)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if e!= -1{goto o
}
p:ak= *_i32(a,uint32(l0)+4)
aQ=Fn35791(m,ak+112)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
j=base.I32_wrap_i64(aQ)
d:am= *_i32(a,uint32(l0)+4)
an= *_i32(a,uint32(am)+236)
f=j
r=an
goto e
o:if d+4<e{j=e
goto d
}
ae= *_i32(a,uint32(l0)+4)
Fn35793(m,ae+112,base.I64_extend_i32_s(e))
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+4)
aP=Fn35794(m,ag+112)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if aP!=base.I64_extend_i32_u(d){j=e
goto d
}
ai= *_i32(a,uint32(l0)+4)
J=Fn34678(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if J!= -1{j=J
goto d
}
goto p
f:s= *_i32(a,uint32(l0)+12)
K=b+s<<2
aq= *_i32(a,uint32(K))
if l1<=aq{goto q
}
ar=Fn34694(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto f
}
base.Wasm_trap_unreachable()
for{}
q: *_i32(a,uint32(l0)+20)=s
t= *_i32(a,uint32(K))
*_i32(a,uint32(l0)+16)=t
if t<=l1{goto r
}
g=s
L=t
s:at= *_i32(a,uint32(l2))
if at<=0{goto t
}
O=g
x=L
u:if l1<x{g=O
L=x
goto s
}
return 1
r:return 1
t:au= *_i32(a,uint32(l0)+8)
if au==g{goto v
}
u=(g-1)&127
*_i32(a,uint32(l0)+20)=u
N= *_i32(a,uint32(b+u<<2))
*_i32(a,uint32(l0)+16)=N
v=N
l=u
w:w= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(w)+288)=uint8(base.B2i32(g==l))
*_i32(a,uint32(w)+232)=v
ay=int32(*_u16(a,uint32(l0+536+l<<1)))
*_i32(a,uint32(w)+236)=ay
O=l
x=v
goto u
v:Fn34696(m,l0,l2)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l0)+20)
v=aw
l=ax
goto w
k:z=o
x:aD= *_i32(a,uint32(l0)+12)
if aD==z{goto y
}
B=(z+1)&127
*_i32(a,uint32(l0)+20)=B
R= *_i32(a,uint32(l0)+4)
C= *_i32(a,uint32(b+B<<2))
*_i32(a,uint32(R)+232)=C
*_i32(a,uint32(l0)+16)=C
p=B
D=C
S=R
z:aI=int32(*_u16(a,uint32(l0+536+p<<1)))
*_i32(a,uint32(S)+236)=aI
if D<l1{z=p
goto x
}
q=p
T=D
goto l
y:aE=Fn34694(m,l0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
A= *_i32(a,uint32(l0)+4)
aG=aE^1
*_u8(a,uint32(A)+288)=uint8(aG)
Q= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(A)+232)=Q
aH= *_i32(a,uint32(l0)+20)
p=aH
D=Q
S=A
goto z
m:Fn34696(m,l0,l2)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+16)
aN= *_i32(a,uint32(l0)+20)
F=aN
V=aM
goto n
}
func Fn35685(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ao,ap,aq,b,ar,as,at,au,d,I,av,J,e,K,s,aw int32
var ax,k,ay,L,t,az,aA,f,l,N,u,O,aB,P,aC,aD int32
var Q,R,S,aE,aF,aG,aH,aI,aJ,v,aK,g,aL,aM,aN,aO int32
var aP,aQ,aR,T,aS,aT,aU,aV,w,n,x,aW,aX,aY,aZ,a0 int32
var U,V,a1,a2,a3,W,a4,X,Y,a5,a6,o,Z,aa,a7,ab int32
var a8,a9,ac,ba,bb,y,bc,z,bd,A,be,p,B,bf,bg,bh int32
var bi,bj,bk,ad,bl,bm,ae,af,ag,bn,bo,bp,C,bq,br,bs int32
var bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,ah,bE,bF,bG,bH int32
var bI,bJ,h,c,D,bK,ai,i,aj,E,bL,bM,q,bN,F,bO int32
var bP,j,r,ak,G,al,bQ,am,bR,bS,an,H int32
_,_=aZ,bi
ao=m.G0
ap=m.G4
if ao-ap<65536{goto g
}
aq=m.G0
b=aq-304
m.G0=b
*_i32(a,uint32(b)+300)=l1
ar= *_i32(a,uint32(l2))
as= *_i32(a,uint32(ar)+44)
m.T0[as].(func(*base.Module,int32,int32,int32))(m,b+276,l2,l4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l4))
if 0<au{goto b
}
d=b+276
I=0
av= *_i32(a,uint32(d)+16)
if av<=I{R=I
goto h
}
J= *_i32(a,uint32(d))
if J!=0{goto i
}
k= *_i32(a,uint32(l2)+4)
ay= *_i32(a,uint32(d)+4)
L=0
t= *_i32(a,uint32(ay+L))
if L<=t{goto j
}
aA= *_i32(a,uint32(k)+12)
f=k
l=aA+t&2147483647
d: *_i32(a,uint32(b+300))=l
N= *_i32(a,uint32(d)+8)
if N!=0{goto k
}
aC= *_i32(a,uint32(d)+12)
aD= *_i32(a,uint32(aC+0))
Q=aD
l: *_i32(a,uint32(l2)+12)=Q
R=1
h:if R==0{goto b
}
S=0
m:aE= *_i32(a,uint32(l2))
aF= *_i32(a,uint32(aE)+12)
aG=m.T0[aF].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG==3{goto n
}
ah= *_i32(a,uint32(l0)+4)
bE= *_i32(a,uint32(b)+300)
bF= *_i32(a,uint32(ah))
bG= *_i32(a,uint32(bF)+12)
m.T0[bG].(func(*base.Module,int32,int32,int32,int32,int32))(m,ah,bE,l2,l3,l4)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
o:bJ= *_i32(a,uint32(l4))
if 0<bJ{goto b
}
h=b+276
c=S+1
D=0
if c<D{H=D
goto f
}
bK= *_i32(a,uint32(h)+16)
if bK<=c{H=D
goto f
}
ai= *_i32(a,uint32(h))
if ai!=0{goto p
}
q= *_i32(a,uint32(l2)+4)
bN= *_i32(a,uint32(h)+4)
F= *_i32(a,uint32(bN+c<<2))
if 0<=F{goto q
}
bP= *_i32(a,uint32(q)+12)
j=q
r=bP+F&2147483647
e: *_i32(a,uint32(b+300))=r
ak= *_i32(a,uint32(h)+8)
if ak!=0{goto r
}
bR= *_i32(a,uint32(h)+12)
bS= *_i32(a,uint32(bR+c<<2))
an=bS
s: *_i32(a,uint32(l2)+12)=an
H=1
f:if H!=0{S=c
goto m
}
b:m.G0=b+304
return
g:base.Wasm_trap_unreachable()
for{}
a:return
i:e= *_i32(a,uint32(l2)+4)
K= *_i32(a,uint32(e)+20)
s=int32(*_u16(a,uint32(J+0)))
if!(s<K){ax= *_i32(a,uint32(e)+12)
f=e
l=ax+s-K
goto d
}
aw= *_i32(a,uint32(e)+4)
f=e
l=aw+s
goto d
j:az= *_i32(a,uint32(k)+4)
f=k
l=az+t
goto d
k:u=int32(*_u16(a,uint32(N+0)))
O= *_i32(a,uint32(f)+32)
if O<=u{goto t
}
P=u
u:Q=P|1610612736
goto l
t:aB= *_i32(a,uint32(f)+28)
P=aB+(u-O)
goto u
c:Fn35641(m,b+164)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto o
n:base.MemoryFill(m,b+164,int32(0),int32(112))
aI= *_i32(a,uint32(l2)+4)
aJ= *_i32(a,uint32(l2)+12)
v=0
aK= *_i32(a,uint32(l2)+8)
g=Fn35684(m,aI,aJ,v,-1,aK,v,v,b+164,l4)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l4))
if 0<aM{goto c
}
*_i32(a,uint32(b)+144)=26272392
aN= *_i32(a,uint32(g)+12)
*_i32(a,uint32(b)+152)=aN
aO= *_i32(a,uint32(g)+88)
*_i32(a,uint32(b)+156)=aO
aP= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b)+148)=aP+20
aQ= *_i32(a,uint32(b+144)+12)
aR=int32(*_i8(a,uint32(int32(uint32(aQ)>>28))+uint32(_consts[179])))
if aR!=2{goto v
}
w=0
*_i32(a,uint32(b)+140)=w
*_i32(a,uint32(b)+92)=40
*_i32(a,uint32(b)+88)=b+97
*_u16(a,uint32(b)+96)=uint16(w)
n=b+80
x= *_i32(a,uint32(g)+16)
*_i32(a,uint32(n))=x
if x==w{goto w
}
aW=Fn37997(m,x)
a=m.M
*_i32(a,uint32(n)+4)=aW
x:aX= *_i32(a,uint32(n))
aY= *_i32(a,uint32(b)+84)
aZ=Fn34270(m,b+88,aX,aY,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
U= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(b)+300)
a1= *_i32(a,uint32(U))
a2= *_i32(a,uint32(a1)+12)
m.T0[a2].(func(*base.Module,int32,int32,int32,int32,int32))(m,U,V,b+144,l3,l4)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
W= *_i32(a,uint32(g)+4)
a4= *_i32(a,uint32(W)+8)
if a4!=0{goto y
}
z:bu=int32(*_u8(a,uint32(b)+96))
if bu==0{goto c
}
bv= *_i32(a,uint32(b)+88)
Fn34280(m,bv)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto c
v:T= *_i32(a,uint32(l0)+4)
aS= *_i32(a,uint32(b)+300)
aT= *_i32(a,uint32(T))
aU= *_i32(a,uint32(aT)+12)
m.T0[aU].(func(*base.Module,int32,int32,int32,int32,int32))(m,T,aS,b+144,l3,l4)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto c
w: *_i32(a,uint32(n)+4)=0
goto x
A: *_i32(a,uint32(l4))=5
bx=int32(*_u8(a,uint32(b)+32))
if bx!=0{goto B
}
C:bA=int32(*_u8(a,uint32(b)+96))
if bA!=0{goto D
}
E:Fn35641(m,b+164)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
goto b
y:X=W+8
F:Y=0
*_i32(a,uint32(b)+76)=Y
*_i32(a,uint32(b)+28)=40
*_i32(a,uint32(b)+24)=b+33
*_u16(a,uint32(b)+32)=uint16(Y)
Fn34268(m,b+24,b+88,l4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+20)=a6
o= *_i32(a,uint32(X))
Z=20
aa=o+Z
a7= *_i32(a,uint32(o)+36)
ab=Fn35717(m,aa,a7,b+Z,b+16)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if ab!= -1{goto G
}
C=o
H:bq=int32(*_u8(a,uint32(b)+32))
if bq!=0{goto I
}
J:bt= *_i32(a,uint32(C)+8)
if bt!=0{X=C+8
goto F
}
goto z
G: *_i32(a,uint32(b)+156)=ab
*_i32(a,uint32(b)+148)=aa
a9= *_i32(a,uint32(b+144)+12)
ac=int32(*_i8(a,uint32(int32(uint32(a9)>>28))+uint32(_consts[179])))
if ac==3{goto K
}
ae=o
af=ac
L:if af!=2{goto A
}
ag= *_i32(a,uint32(l0)+4)
bn= *_i32(a,uint32(ag))
bo= *_i32(a,uint32(bn)+12)
m.T0[bo].(func(*base.Module,int32,int32,int32,int32,int32))(m,ag,V,b+144,l3,l4)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
C=ae
goto H
K:ba= *_i32(a,uint32(b)+148)
bb= *_i32(a,uint32(b)+156)
y=0
bc= *_i32(a,uint32(b)+152)
z=Fn35684(m,ba,bb,y,-1,bc,y,y,b+164,l4)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
A=0
*_i32(a,uint32(b)+140)=A
be= *_i32(a,uint32(b)+88)
*_u8(a,uint32(be))=uint8(A)
p=b+8
B= *_i32(a,uint32(z)+16)
*_i32(a,uint32(p))=B
if B==A{goto M
}
bf=Fn37997(m,B)
a=m.M
*_i32(a,uint32(p)+4)=bf
N:bg= *_i32(a,uint32(p))
bh= *_i32(a,uint32(b)+12)
bi=Fn34270(m,b+88,bg,bh,l4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk= *_i32(a,uint32(z)+88)
*_i32(a,uint32(b)+156)=bk
ad= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b)+148)=ad+20
bl= *_i32(a,uint32(b+144)+12)
bm=int32(*_i8(a,uint32(int32(uint32(bl)>>28))+uint32(_consts[179])))
ae=ad
af=bm
goto L
M: *_i32(a,uint32(p)+4)=0
goto N
I:br= *_i32(a,uint32(b)+24)
Fn34280(m,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
goto J
B:by= *_i32(a,uint32(b)+24)
Fn34280(m,by)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
goto C
D:bB= *_i32(a,uint32(b)+88)
Fn34280(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
goto E
p:i= *_i32(a,uint32(l2)+4)
aj= *_i32(a,uint32(i)+20)
E=int32(*_u16(a,uint32(ai+c<<1)))
if!(E<aj){bM= *_i32(a,uint32(i)+12)
j=i
r=bM+E-aj
goto e
}
bL= *_i32(a,uint32(i)+4)
j=i
r=bL+E
goto e
q:bO= *_i32(a,uint32(q)+4)
j=q
r=bO+F
goto e
r:G=int32(*_u16(a,uint32(ak+c<<1)))
al= *_i32(a,uint32(j)+32)
if al<=G{goto O
}
am=G
P:an=am|1610612736
goto s
O:bQ= *_i32(a,uint32(j)+28)
am=bQ+(G-al)
goto P
}
func Fn35742(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var aG,n,O,D,P,v,E,F,k,c,g,d,Q,ab,ac,aH int32
var R,S,ad,G,ae,o,aI,T,af,ag,l,ah,U,ai,aJ,H int32
var p,w,x,I,J,K,L,i,e,q,r,y,aj,j,b,ak int32
var aK,aL,V,al,aM,am,aN,aO,aP,z,A,an,s,ao,f,ap int32
var aq,W,ar,as,at,au,aQ,av,aR,aS,X,aw,ax,ay,aT,az int32
var aU,aV,B,aA,h,Y,t,aW,Z,aB,aC,N,aX,aD,aY,u int32
var aZ,aa,aE,aF,C int32
aG=m.G0
n=aG-16
m.G0=n
O=26020272
if l0==1{D=O
goto i
}
if 0<=l0{goto t
}
if l1&7==0{D=O
goto i
}
u:D=26020656
i:P=l1&16384
v=l6
E=0
F=l6
m:if l7<=v{goto v
}
k=v
c=E
g=F
w:d=int32(*_u16(a,uint32(l4+k<<1)))
if uint32(d)<=382{goto x
}
if 55295<uint32(d){I=d
J=k
K=c
L=g
goto c
}
ac= *(*int32)(unsafe.Add(a,_consts[180]))
aH=int32(*_u16(a,uint32(ac+int32(uint32(d)>>4)&4094)))
R=int32(*_u16(a,uint32(ac+aH<<3+d&31<<1)))
if R&8!=0{I=d
J=k
K=c
L=g
goto c
}
S=k+1
if R&2==0{H=d
p=S
w=c
x=g
goto d
}
ad=base.I32_extend16_s(R)>>7
if ad==0{H=d
p=S
w=c
x=g
goto d
}
G=S
ae=ad
y:o=G+(g^ -1)
if o<=0{goto z
}
if l8!=0{goto A
}
B:if P!=0{goto C
}
if uint32(c^2147483647)<uint32(o){goto D
}
T=c+o
if l3<T{l=T
goto j
}
af=1
if o<=0{goto n
}
ag=o<<1
if ag==0{goto n
}
base.MemoryCopy(m,l2+c<<(uint(af)%32),l4+g<<(uint(af)%32),ag)
n:l=T
j:ah=d+ae
if l<l3{goto E
}
if l==2147483647{U= -1
goto F
}
G:U=l+1
F:if l8!=0{goto H
}
I:if 0<=U{H=ah
p=G
w=U
x=G
goto d
}
D: *_i32(a,uint32(l9))=8
o:C=0
e:m.G0=n+16
return C
t:if l0&2147483646==2{goto u
}
D=O
goto i
J:u=i-q
if u<=0{goto K
}
if l8!=0{goto L
}
M:if P!=0{goto N
}
if uint32(u)<=uint32(e^2147483647){goto O
}
*_i32(a,uint32(l9))=8
goto o
P: *_i32(a,uint32(l9))=8
goto o
p:if l7<=i{goto J
}
y=i+1
if r&64512!=55296{j=y
b=r
goto k
}
if l7<=y{j=y
b=r
goto k
}
aj=int32(*_u16(a,uint32(l4+y<<1)))
if aj&64512!=56320{j=y
b=r
goto k
}
j=i+2
b=r<<10+aj-56613888
k:ak=0
*_i32(a,uint32(n)+12)=ak
if ak<=l0{goto Q
}
V=n+12
al=0
*_i32(a,uint32(V))=al
if uint32(b)<=55295{goto R
}
if uint32(b)<=65535{goto S
}
if 1114111<uint32(b){z=3596
goto f
}
if 919551<uint32(b){z=13540
goto f
}
aO=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[181])))
aP=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+aO<<1)+uint32(_consts[182])))
z=b&31+aP<<2
f:A=int32(*_u16(a,uint32(z<<1)+uint32(_consts[182])))
if A&8==0{goto T
}
an=int32(uint32(A)>>3)&8190
s=an+26021906
ao=int32(*_i16(a,uint32(an)+uint32(_consts[183])))
f=ao&65535
if ao<0{goto U
}
if f&128==0{goto g
}
ap=int32(*_u8(a,uint32(f&127)+uint32(_consts[184])))
aq=2
if f&256!=0{goto V
}
W=s+ap<<1
W:ar=int32(*_u16(a,uint32(W)))
as=int32(uint32(ar)>>4)&15
if as==0{goto g
}
*_i32(a,uint32(V))=W+ar&15<<1+2
h=as
a:Y=h
X:if Y<0{v=j
E=e
F=q
goto m
}
t=i-q
if t<=0{goto Y
}
if l8!=0{goto Z
}
aa:if P!=0{goto ab
}
if uint32(e^2147483647)<uint32(t){goto ac
}
Z=e+t
if l3<Z{N=Z
goto l
}
aB=1
if t<=0{goto q
}
aC=t<<1
if aC==0{goto q
}
base.MemoryCopy(m,l2+e<<(uint(aB)%32),l4+q<<(uint(aB)%32),aC)
q:N=Z
l:aX= *_i32(a,uint32(n)+12)
aD=Fn35741(m,l2,N,l3,Y,aX,j-i,l1,l8)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if 0<=aD{v=j
E=aD
F=j
goto m
}
ac:goto P
v:i=v
e=E
q=F
r=0
goto p
ad:i=J
e=K
q=L
r=I&65535
goto p
c:goto ad
d:if p<l7{k=p
c=w
g=x
goto w
}
I=H
J=p
K=w
L=x
goto c
x:Q=int32(*_u8(a,uint32(d+D)))
if Q==128{I=d
J=k
K=c
L=g
goto c
}
ab=k+1
if Q==0{H=d
p=ab
w=c
x=g
goto d
}
G=ab
ae=base.I32_extend8_s(Q)
goto y
z:l=c
goto j
A:Fn34292(m,l8,o)
a=m.M
aI=m.ExcPending
if aI==0{goto B
}
b:return 0
C:l=c
goto j
E: *_u16(a,uint32(l2+l<<1))=uint16(ah)
goto G
H:ai=1
Fn34293(m,l8,ai,ai)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
goto I
Q: *_i32(a,uint32(l5)+20)=j
*_i32(a,uint32(l5)+16)=i
aK=Fn34908(m,b,23035,l5,n+12,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
Y=aK
goto X
ae:h=b^ -1
goto a
h:if B==b{goto af
}
aA=al
ag:h=aA^B
goto a
R:aM=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[182])))
z=b&31+aM<<2
goto f
S:if uint32(b)<56320{goto ah
}
am=0
ai:aN=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+am)+uint32(_consts[182])))
z=b&31+aN<<2
goto f
ah:am=640
goto ai
T:if A&2==0{B=b
goto h
}
B=b+base.I32_extend16_s(A)>>7
goto h
g:if f&512!=0{goto aj
}
if A&2==0{goto r
}
if f&16==0{goto r
}
at=int32(*_u8(a,uint32(f&15)+uint32(_consts[184])))
au=0
if f&256==au{goto ak
}
av=s+at<<2
aR=int32(*_u16(a,uint32(av)))
aS=int32(*_u16(a,uint32(av)+2))
X=aR<<16|aS
al:if f&1024!=0{goto am
}
aw=X
an:h=aw+b
goto a
U:if l1&7==0{goto ao
}
if b==73{goto ap
}
if b!=304{goto g
}
h=105
goto a
ao:if b==73{goto aq
}
if b!=304{goto g
}
*_i32(a,uint32(V))=26020256
h=2
goto a
aq:h=105
goto a
ap:h=305
goto a
V:W=s+ap<<(uint(aq)%32)+aq
goto W
aj:h=b^ -1
goto a
r:if f&2!=0{goto ar
}
if f&1==0{goto ae
}
ax=0
as:ay=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(ax)%32))^int64(int32(-1)))&f)+uint32(_consts[184])))
if f&256==0{goto at
}
az=s+ay<<2
aU=int32(*_u16(a,uint32(az)))
aV=int32(*_u16(a,uint32(az)+2))
B=aU<<16|aV
goto h
ak:aQ=int32(*_u16(a,uint32(s+at<<1)))
X=aQ
goto al
am:aw=au-X
goto an
ar:ax=1
goto as
at:aT=int32(*_u16(a,uint32(s+ay<<1)))
B=aT
goto h
af:aA= -1
goto ag
Y:N=e
goto l
Z:Fn34292(m,l8,t)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
goto aa
ab:N=e
goto l
K:C=e
goto e
L:Fn34292(m,l8,u)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
goto M
N:C=e
goto e
O:aa=u+e
if l3<aa{C=aa
goto e
}
aE=1
if u<=0{goto s
}
aF=u<<1
if aF==0{goto s
}
base.MemoryCopy(m,l2+e<<(uint(aE)%32),l4+q<<(uint(aE)%32),aF)
s:C=aa
goto e
}
func Fn36160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aA,q,r,ad,c,w,d,aB,aC,aD,aE,aF,aG,ae,i,aH int32
var aI,aJ,aK,aL,aM,E,s,af,aN,aO,aP,aQ,aR,aS,F,ag int32
var ah,t,ai,aT,aj,aU,aV,aW,aX,u,j,aY,aZ,a0,a1,a2 int32
var a3,k,ak,a4,G,a5,a6,a7,a8,a9,ba,H,g,I,J,K int32
var bb,bc,bd,be,bf,bg,al,am,an,ao,L,bh,e,N,O,x int32
var ap,P,Q,R,y,S,l,T,v,aq,ar,n,as,U,bi,V int32
var at,au,av,o,W,bj,X,z,bk,bl,aw,bm,A,B,h,C int32
var bn,Y,bo,bp,ax,p,Z,f,bq,ay,az,aa,b int32
var D,ab,ac int64
aA=m.G0
q=aA-16
m.G0=q
r= -227
ad= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(ad){b=r
goto a
}
c= *_i32(a,uint32(l3)+8)
w=1
d=ad
k:if uint32(l2)<=uint32(d){b=r
goto a
}
aB= *_i32(a,uint32(c)+20)
aC=m.T0[aB].(func(*base.Module,int32,int32)int32)(m,d,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC==123{goto l
}
i=d
m:aH= *_i32(a,uint32(c)+20)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,i,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
aK= *_i32(a,uint32(c))
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,i)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
E=aL+i
if aI!=125{aa=E
goto h
}
if base.B2i32(w==1)==0{goto n
}
t=E
o:ai= -118
if uint32(l2)<=uint32(t){b=ai
goto a
}
aT= *_i32(a,uint32(c)+20)
aj=m.T0[aT].(func(*base.Module,int32,int32)int32)(m,t,l2)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
aV= *_i32(a,uint32(c))
aW=m.T0[aV].(func(*base.Module,int32)int32)(m,t)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
u=aW+t
if aj!=91{goto p
}
if uint32(l2)<=uint32(u){b=ai
goto a
}
j=u
q:aY= *_i32(a,uint32(c)+20)
aZ=m.T0[aY].(func(*base.Module,int32,int32)int32)(m,j,l2)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1= *_i32(a,uint32(c))
a2=m.T0[a1].(func(*base.Module,int32)int32)(m,j)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
k=a2+j
if aZ==93{goto r
}
if uint32(k)<uint32(l2){j=k
goto q
}
r:ak=Fn36131(m,c,u,j)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
if ak!=0{goto s
}
G= -231
t:if ak==0{b=G
goto a
}
if uint32(l2)<=uint32(k){b=G
goto a
}
a5= *_i32(a,uint32(c)+20)
a6=m.T0[a5].(func(*base.Module,int32,int32)int32)(m,k,l2)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
a8= *_i32(a,uint32(c))
a9=m.T0[a8].(func(*base.Module,int32)int32)(m,k)
a=m.M
ba=m.ExcPending
if ba!=0{goto b
}
H=j
g=a9+k
I=a6
J=u
u:switch I-60{case 0:goto v
default:al=g
am=I
an=1
case 2:goto w
case 28:goto x
}
y:if am!=41{b= -227
goto a
}
ao=0
L= -5
bh= *_i32(a,uint32(l3)+44)
e=Fn36180(m,bh)
a=m.M
if e==ao{v=L
goto d
}
N= *_i32(a,uint32(e)+20)
if N==0{goto z
}
x= *_i32(a,uint32(e)+12)
ap=x+1
P= *_i32(a,uint32(e)+16)
if x<P{R=N
y=ap
S=x
goto i
}
Q=Fn38025(m,N,P*184)
a=m.M
if Q==0{v=L
goto d
}
*_i32(a,uint32(e)+20)=Q
*_i32(a,uint32(e)+16)=P<<1
R=Q
y=ap
S=x
i:l=R+S*92
D=0
*_i64(a,uint32(l)+16)=D
*_i64(a,uint32(l))=D
*_i64(a,uint32(l)+24)=D
*_i64(a,uint32(l)+32)=D
T=0
*_i32(a,uint32(l)+40)=T
*_i32(a,uint32(l)+8)=T
*_i32(a,uint32(e)+12)=y
*_i32(a,uint32(q+12))=y
v=T
d:if v!=0{b=v
goto a
}
aq= *_i32(a,uint32(l3)+44)
ar= *_i32(a,uint32(aq)+388)
if ar==0{goto A
}
as=ar
B:U=as
C:if U==0{goto D
}
bi= *_i32(a,uint32(U))
if bi==0{goto E
}
F:if H!=J{goto G
}
H:A= *_i32(a,uint32(c)+12)
B=i-d
h=Fn38022(m,A+B)
a=m.M
if h==0{goto e
}
if B!=0{goto I
}
J:if A<=0{goto e
}
if A==0{goto e
}
base.MemoryFill(m,h+B,int32(0),A)
e:if h==0{goto K
}
C= *_i32(a,uint32(q)+12)
if C<=0{goto c
}
bn= *_i32(a,uint32(l3)+44)
Y= *_i32(a,uint32(bn)+388)
if Y==0{goto c
}
bo= *_i32(a,uint32(Y)+12)
if bo<C{goto c
}
bp= *_i32(a,uint32(Y)+20)
ax=92
p=bp+C*ax
if p==ax{goto c
}
Z=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(56)))
f=Fn38022(m,Z)
a=m.M
if f==0{goto f
}
bq=int32(*_u8(a,uint32(f-4)))
if bq&3==0{goto f
}
if Z==0{goto f
}
base.MemoryFill(m,f,int32(0),Z)
f: *_i32(a,uint32(l0))=f
if f==0{goto c
}
ay= -1
*_i32(a,uint32(f)+24)=ay
*_i32(a,uint32(f))=10
*_i32(a,uint32(f)+20)=C
*_i64(a,uint32(f)+12)=3
*_i32(a,uint32(p-56))=h
*_i32(a,uint32(p-52))=h+(i-d)
*_i32(a,uint32(p-80))=ay
*_i32(a,uint32(p-84))=an
az=0
*_i32(a,uint32(p-88))=az
*_i32(a,uint32(l1))=al
b=az
a:m.G0=q+16
return b
b:return 0
l:aE= *_i32(a,uint32(c))
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
ae=aF+d
if uint32(ae)<uint32(l2){w=w+1
d=ae
goto k
}
b=r
goto a
L:b=r
goto a
h:if uint32(aa)<uint32(l2){i=aa
goto m
}
goto L
n:s=E
af=w
M:if uint32(l2)<=uint32(s){b=r
goto a
}
aN= *_i32(a,uint32(c)+20)
aO=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,s,l2)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
aQ= *_i32(a,uint32(c))
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,s)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
F=aR+s
if aO!=125{aa=F
goto h
}
ag=1
ah=af-ag
if ag<ah{s=F
af=ah
goto M
}
t=F
goto o
p:H=0
g=u
I=aj
J=0
goto u
s:G= -118
goto t
g:bb= *_i32(a,uint32(c)+20)
bc=m.T0[bb].(func(*base.Module,int32,int32)int32)(m,g,l2)
a=m.M
bd=m.ExcPending
if bd!=0{goto b
}
be= *_i32(a,uint32(c))
bf=m.T0[be].(func(*base.Module,int32)int32)(m,g)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
al=bf+g
am=bc
an=K
goto y
w:if uint32(l2)<=uint32(g){b= -118
goto a
}
K=1
goto g
v:if uint32(l2)<=uint32(g){b= -118
goto a
}
K=2
goto g
x:if uint32(l2)<=uint32(g){b= -118
goto a
}
K=3
goto g
z:O=Fn38022(m,276)
a=m.M
if O==0{v=L
goto d
}
*_i32(a,uint32(e)+16)=3
*_i32(a,uint32(e)+20)=O
R=O
y=1
S=ao
goto i
A:n=Fn38022(m,24)
a=m.M
if n!=0{ab=0
*_i64(a,uint32(n)+16)=ab
*_i64(a,uint32(n)+8)=ab
*_i64(a,uint32(n))=ab
*_i32(a,uint32(aq)+388)=n
as=n
goto B
}
U=0
goto C
D:b= -5
goto a
E:V= *_i32(a,uint32(l3)+44)
at= *_i32(a,uint32(l3)+28)
au= *_i32(a,uint32(l3)+32)
av= *_i32(a,uint32(V)+388)
if av==0{goto N
}
W=av
O:bj= *_i32(a,uint32(V)+68)
X=Fn36240(m,bj,at,au)
a=m.M
if X==0{goto P
}
*_i32(a,uint32(W))=X
*_i32(a,uint32(W)+4)=X+(au-at)
z=0
j:if z!=0{b=z
goto a
}
goto F
N:o=Fn38022(m,24)
a=m.M
if o!=0{ac=0
*_i64(a,uint32(o)+16)=ac
*_i64(a,uint32(o)+8)=ac
*_i64(a,uint32(o))=ac
*_i32(a,uint32(V)+388)=o
W=o
goto O
}
z= -5
goto j
P:z= -5
goto j
G:bk= *_i32(a,uint32(l3)+44)
bl= *_i32(a,uint32(q)+12)
aw=Fn36178(m,l3,bk,J,H,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if aw!=0{b=aw
goto a
}
goto H
I:base.MemoryCopy(m,h,d,B)
goto J
K:b= -5
goto a
c:Fn38023(m,h)
a=m.M
b= -5
goto a
}
func Fn36682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,aL,u,Z,b,aM,i,aa,ab,ac,K,aN,ad,k,e,d int32
var l,n,o,ae,af,aO,ag,aP,ah,aQ,aR,aS,aT,ai,aU,aj int32
var ak,v,w,x,p,q,al,am,L,y,N,z,O,an,A,aV int32
var aW,P,Q,ao,ap,B,aq,c,f,r,R,S,ar,aX,aY,C int32
var aZ,a0,as,T,U,V,at,au,W,X,Y,a1,av,aw,D,E int32
var ax,F,g,h,ay,a2,az,a3,aA,a4,aB,a5,aC,a6,aD,a7 int32
var aE,a8,aF,a9,G,aG,aH,H,s,I,aI,aJ,J,ba,aK,bb int32
var t int32
j=0
aL=m.G0
u=aL-16
m.G0=u
Z=Fn37982(m,l1,j,l2)
a=m.M
if Z!=0{goto l
}
b=l2
m:if l0!=0{goto n
}
o:t=0
b:m.G0=u+16
return t
l:b=Z-l1
goto m
f:aK=0
Fn36713(m,l0,8402340,aK)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
t=aK
goto b
g: *_u8(a,uint32(Q))=uint8(k)
ap=1
B=Q+ap
if l3|base.B2i32(y==0)!=0{goto p
}
aq=ap
q:if aq!=0{goto r
}
if b!=0{goto s
}
t:J=B+b
h:ba=0
*_u8(a,uint32(J)+1)=uint8(ba)
*_u8(a,uint32(J))=uint8(k)
t=ao
goto b
i:P=Fn38022(m,z)
a=m.M
if P==0{goto f
}
Q=P
ao=P
goto g
n:aM= *_i32(a,uint32(l0)+320)
if aM==0{goto u
}
v:if l3!=0{goto w
}
k=39
x:if b!=0{goto y
}
L=j
y=j
z:N=b+L
if uint32(N)<uint32(b){goto c
}
z=N+3
if uint32(z)<uint32(N){goto c
}
if l3!=0{goto i
}
if y==0{goto i
}
O=z+y
if uint32(O)<uint32(z){goto c
}
an=O+2
if uint32(an)<uint32(O){goto c
}
A=Fn38022(m,an)
a=m.M
if A==0{goto f
}
aV=17696
*_u16(a,uint32(A))=uint16(aV)
Q=A+2
ao=A
goto g
u:i=l0+884
if i!=0{goto A
}
j: *_i32(a,uint32(l0)+896)=0
goto v
A:aa= *_i32(a,uint32(i))
if aa!=26626304{goto B
}
ac=256
K=Fn38022(m,ac)
a=m.M
*_i32(a,uint32(i))=K
if K==0{goto C
}
aN=0
*_u8(a,uint32(K))=uint8(aN)
ad=ac
D: *_i32(a,uint32(i)+4)=0
*_i32(a,uint32(i)+8)=ad
goto j
B:ab=0
*_i32(a,uint32(i)+4)=ab
*_u8(a,uint32(aa))=uint8(ab)
goto j
C: *_i32(a,uint32(i))=26626304
ad=0
goto D
w:k=34
goto x
y:e=l1
d=b
l=j
n=j
o=j
E:ae=int32(*_u8(a,uint32(e)))
if k==ae{goto F
}
af=base.I32_extend8_s(ae)
if af==92{goto G
}
if 0<=af{v=e
w=d
x=l
p=n
q=o
goto d
}
aO= *_i32(a,uint32(l0)+744)
ag=Fn36842(m,aO,e,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if uint32(d)<uint32(ag){goto H
}
if l&1!=0{goto k
}
aR= *_i32(a,uint32(l0)+744)
aS=Fn36844(m,aR,e,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==d{goto k
}
ai=0
Fn36713(m,l0,8660761,ai)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
t=ai
goto b
I:L=p
y=q
goto z
d:al=1
am=w-al
if am!=0{e=v+al
d=am
l=x
n=p
o=q
goto E
}
goto I
F:v=e
w=d
x=l
p=n+1
q=o
goto d
G:v=e
w=d
x=l
p=n
q=o+1
goto d
a:return 0
H:ah=0
Fn36713(m,l0,8660730,ah)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
t=ah
goto b
k:aj=1
ak=ag-aj
v=e+ak
w=d-ak
x=aj
p=n
q=o
goto d
c: *_i32(a,uint32(u))= -1
Fn36713(m,l0,9513518,u)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto o
p:aq=L
goto q
r:if b==0{J=B
goto h
}
c=l1
f=B
r=b
J:R=int32(*_u8(a,uint32(c)))
S=base.I32_extend8_s(R)
if l3|base.B2i32(R!=92)!=0{goto K
}
ar=0
L:if ar==0{goto M
}
if 0<=S{goto N
}
aY= *_i32(a,uint32(l0)+744)
C=Fn36841(m,aY,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(f))=uint8(a0)
as=1
T=f+as
U=C-as
if U==0{H=c
s=T
I=r
goto e
}
V=U&7
if V!=0{goto O
}
D=c
E=T
ax=U
P:if 7<=uint32(C-2){goto Q
}
aG=D
aH=E
R:H=aG
s=aH
I=r-C+1
e:aI=1
aJ=I-aI
if aJ!=0{c=H+aI
f=s
r=aJ
goto J
}
J=s
goto h
K:ar=base.B2i32(R!=k)
goto L
M: *_u8(a,uint32(f))=uint8(S)
aX=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(f)+1)=uint8(aX)
H=c
s=f+2
I=r
goto e
N: *_u8(a,uint32(f))=uint8(S)
H=c
s=f+1
I=r
goto e
O:at=c
au=V
W=T
S:X=1
Y=at+X
a1=int32(*_u8(a,uint32(Y)))
*_u8(a,uint32(W))=uint8(a1)
av=W+X
aw=au-X
if aw!=0{at=Y
au=aw
W=av
goto S
}
D=Y
E=av
ax=V^ -1+C
goto P
Q:F=0
T:g=E+F
h=D+F
ay=1
a2=int32(*_u8(a,uint32(h+ay)))
*_u8(a,uint32(g))=uint8(a2)
az=2
a3=int32(*_u8(a,uint32(h+az)))
*_u8(a,uint32(g+ay))=uint8(a3)
aA=3
a4=int32(*_u8(a,uint32(h+aA)))
*_u8(a,uint32(g+az))=uint8(a4)
aB=4
a5=int32(*_u8(a,uint32(h+aB)))
*_u8(a,uint32(g+aA))=uint8(a5)
aC=5
a6=int32(*_u8(a,uint32(h+aC)))
*_u8(a,uint32(g+aB))=uint8(a6)
aD=6
a7=int32(*_u8(a,uint32(h+aD)))
*_u8(a,uint32(g+aC))=uint8(a7)
aE=7
a8=int32(*_u8(a,uint32(h+aE)))
*_u8(a,uint32(g+aD))=uint8(a8)
aF=8
a9=int32(*_u8(a,uint32(h+aF)))
*_u8(a,uint32(g+aE))=uint8(a9)
G=F+aF
if ax!=G{F=G
goto T
}
aG=D+G
aH=E+G
goto R
s:base.MemoryCopy(m,B,l1,b)
goto t
}
func Fn37079(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,ah,b,i,B,ai,j,C,D,E,k,F,G,H,I,o int32
var p,q,d,r,J,s,aj,K,t,ak,L,u,N,e,O,P int32
var al,am,f,Q,v,R,an,S,ao,ap,aq,ar,as,at,T,au int32
var av,U,V,w,W,aw,ax,x,X,c,l,ay,Y,y,z,az int32
var Z,aA,aa,ab,aB int32
var aC,aD,aE,aF,aG,aH,ac,ad,n,ae,g,h,af,ag,aI,aJ int64
_=as
A=0
ah=m.G0
b=ah-3072
m.G0=b
if l0==A{goto b
}
i= *_i32(a,uint32(l1))
B= *_i32(a,uint32(l0)+32)
if B==1{goto g
}
j=int32(*_u8(a,uint32(l1)+8))
if B!=2{goto c
}
if i!=0{goto c
}
if uint32(j&255)<2{k=j
goto d
}
c:C=0
if j&255!=0{goto h
}
D=2
i:if i!=0{goto j
}
E=D
k:q=j
d=E
r=A
e:J= *_i32(a,uint32(l0)+16)
if uint32(J)<=uint32(d){goto b
}
s= *_i32(a,uint32(l0)+20)
aj= *_i32(a,uint32(l1)+4)
K=s*aj+J*(q&255)
t=K+d
ak=base.I32_rem_u_s(t,s)
if ak!=0{goto l
}
L=s-1
m:u=t<<10
N=L+t
e=d
n:O=e+K
P=1
al= *_i32(a,uint32(l0)+20)
am=base.I32_rem_u_s(O,al)
if am==P{goto o
}
f=N
p:if r!=0{goto q
}
an= *_i32(a,uint32(l0))
S=an+f<<10
r: *_i32(a,uint32(l1)+12)=e
ac= *_i64(a,uint32(S))
ao= *_i32(a,uint32(l0)+24)
ap=base.I32_rem_u_s(base.I32_wrap_i64(int64(uint64(ac)>>32)),ao)
ad=base.I64_extend_i32_u(ap)
n=int64(*_u32(a,uint32(l1)+4))
aq=int32(*_u8(a,uint32(l1)+8))
if aq!=0{goto s
}
ae=n
t:ar= *_i32(a,uint32(l1))
if ar!=0{goto u
}
g=ae
v:as=base.B2i32(g==n)
at= *_i32(a,uint32(l1))
if at==0{goto w
}
w= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(l0)+20)
if g==n{goto x
}
ax= *_i32(a,uint32(l1)+12)
x=W-w-base.B2i32(ax==0)
y:X=int32(*_u8(a,uint32(l1)+8))
if X==3{c=x
h=0
goto a
}
c=x
h=base.I64_extend_i32_u(w*(X+1))
a:af=base.I64_extend_i32_u(base.I32_wrap_i64(ac))
ag=32
aI=int64(*_u32(a,uint32(l0)+20))
aJ=base.I64_rem_u_s(h+base.I64_extend_i32_u(c-1)-int64(uint64(base.I64_extend_i32_u(c)*int64(uint64(af*af)>>(uint(ag)%64)))>>(uint(ag)%64)),aI)
l= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(l0)+20)
Y=10
y=l+ay*base.I32_wrap_i64(g)<<(uint(Y)%32)+base.I32_wrap_i64(aJ)<<(uint(Y)%32)
z=l+u
az= *_i32(a,uint32(l0)+4)
if az==16{goto z
}
Z=l+f<<10
aA= *_i32(a,uint32(l1))
if aA==0{goto A
}
Fn37080(m,Z,y,z,1)
a=m.M
f:aa=1
ab=e+aa
aB= *_i32(a,uint32(l0)+16)
if uint32(ab)<uint32(aB){u=u+1024
N=f+aa
e=ab
goto n
}
b:m.G0=b+3072
return
d:base.MemoryFill(m,b,int32(0),int32(1024))
F=1024
base.MemoryFill(m,b+F,int32(0),F)
*_i64(a,uint32(b)+1024)=base.I64_extend_i32_u(i)
*_i64(a,uint32(b)+1040)=base.I64_extend_i32_u(k)&255
aC=int64(*_u32(a,uint32(l1)+4))
*_i64(a,uint32(b)+1032)=aC
aD=int64(*_u32(a,uint32(l0)+12))
*_i64(a,uint32(b)+1048)=aD
aE=int64(*_u32(a,uint32(l0)+8))
*_i64(a,uint32(b)+1056)=aE
aF=int64(*_u32(a,uint32(l0)+32))
*_i64(a,uint32(b)+1064)=aF
G=1
H=i|k&255
if H!=0{goto B
}
aG= *_i64(a,uint32(b)+1072)
*_i64(a,uint32(b)+1072)=aG+1
o=b+2048
p=0
Fn37080(m,b,b+1024,o,p)
a=m.M
Fn37080(m,b,o,o,p)
a=m.M
q=p
d=2
r=G
goto e
g:ai=int32(*_u8(a,uint32(l1)+8))
k=ai
goto d
h:D=C
goto i
j:E=C
goto k
B:if H!=0{goto C
}
I=2
D:q=k
d=I
r=G
goto e
C:I=0
goto D
l:L= -1
goto m
o:f=O-P
goto p
q:Q=e&127
if Q==0{goto E
}
F:S=b+2048+Q<<3
goto r
E:aH= *_i64(a,uint32(b)+1072)
*_i64(a,uint32(b)+1072)=aH+1
v=b+2048
R=0
Fn37080(m,b,b+1024,v,R)
a=m.M
Fn37080(m,b,v,v,R)
a=m.M
goto F
s:ae=ad
goto t
u:g=ad
goto v
w:T=int32(*_u8(a,uint32(l1)+8))
if T==0{goto G
}
av= *_i32(a,uint32(l0)+16)
U=av*T
V= *_i32(a,uint32(l1)+12)
if g==n{goto H
}
c=U-base.B2i32(V==0)
h=0
goto a
G:au= *_i32(a,uint32(l1)+12)
c=au-1
h=0
goto a
H:c=V+U-1
h=0
goto a
x:aw= *_i32(a,uint32(l1)+12)
x=aw+(W+(w^ -1))
goto y
z:Fn37080(m,l+f<<10,y,z,0)
a=m.M
goto f
A:Fn37080(m,Z,y,z,0)
a=m.M
goto f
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
