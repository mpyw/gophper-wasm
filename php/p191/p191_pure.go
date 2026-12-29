//go:build !arm64 && !amd64

package p191
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p190"
"unsafe"
)
func Fn270(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,x,b,y,k,z,A,B,C,l,D,n,E,o,F,G int32
var H,I,J,K,L,p,d,N,h,O,P,Q,q,R,r,S int32
var T,e,U,i,V,W,X,s,Y,t,Z,aa,f,ab,j,ac int32
var ad,ae,u,af,v,ag,ah,w,ai,c int32
var aj,ak int64
_,_,_,_=B,P,W,ad
g=0
x=m.G0
b=x-80
m.G0=b
*_i32(a,uint32(b)+76)=g
*_i32(a,uint32(b)+72)=g
*_i32(a,uint32(b)+68)=g
*_i32(a,uint32(b)+64)=g
Fn394(m,l2,l3,b+76,b+72,b+68,b- -64,b+60)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
k= *_i32(a,uint32(b)+60)
z= *_i32(a,uint32(k)+8)
if 0<z{goto e
}
I= *_i32(a,uint32(b)+76)
*_i32(a,uint32(l0))=I
J= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l0)+12)=J
K= *_i32(a,uint32(b)+68)
*_i32(a,uint32(l0)+16)=K
aj=int64(*_i32(a,uint32(b)+64))
*_i64(a,uint32(l4))=aj
Fn378(m,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p= *_i32(a,uint32(l0))
if p==0{goto f
}
T= *_i32(a,uint32(l0)+16)
if T==0{goto g
}
aa= *_i32(a,uint32(l0)+12)
if aa!=0{goto c
}
ak= *_i64(a,uint32(l4))
if ak!=0{goto c
}
f=Fn12010(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+32)=f
*_i32(a,uint32(b)+36)=l2
j=0
ac= *(*int32)(unsafe.Add(a,_consts[0]))
ad=Fn11991(m,ac,0,8759803,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
u= *_i32(a,uint32(f)+4)
if u&64!=0{c=j
goto b
}
af= *_i32(a,uint32(f))
v=af-1
*_i32(a,uint32(f))=v
if v!=0{c=j
goto b
}
if u&128!=0{goto h
}
Fn11415(m,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=j
b:m.G0=b+80
return c
a:return 0
e: *_i32(a,uint32(b)+48)=l2
A= *(*int32)(unsafe.Add(a,_consts[0]))
B=Fn11991(m,A,0,9520352,b+48)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l= *_i32(a,uint32(b)+76)
if l!=0{goto i
}
j:n= *_i32(a,uint32(b)+72)
if n!=0{goto k
}
l:o= *_i32(a,uint32(b)+68)
if o!=0{goto m
}
n:G= *_i32(a,uint32(b)+60)
Fn378(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
c=0
goto b
i:Fn369(m,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto j
k:Fn369(m,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto l
m:Fn373(m,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto n
f:d=Fn12010(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b))=d
*_i32(a,uint32(b)+4)=l2
h=0
O= *(*int32)(unsafe.Add(a,_consts[0]))
P=Fn11991(m,O,0,8760095,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
q= *_i32(a,uint32(d)+4)
if q&64!=0{c=h
goto b
}
R= *_i32(a,uint32(d))
r=R-1
*_i32(a,uint32(d))=r
if r!=0{c=h
goto b
}
if q&128!=0{goto o
}
Fn11415(m,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
o:Fn38023(m,d)
a=m.M
c=h
goto b
g:e=Fn12010(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+16)=e
*_i32(a,uint32(b)+20)=l2
i=0
V= *(*int32)(unsafe.Add(a,_consts[0]))
W=Fn11991(m,V,0,8759983,b+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
s= *_i32(a,uint32(e)+4)
if s&64!=0{c=i
goto b
}
Y= *_i32(a,uint32(e))
t=Y-1
*_i32(a,uint32(e))=t
if t!=0{c=i
goto b
}
if s&128!=0{goto p
}
Fn11415(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=i
goto b
p:Fn38023(m,e)
a=m.M
c=i
goto b
c:Fn387(m,p,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
w= *_i32(a,uint32(l0)+12)
if w!=0{goto q
}
d: *_i32(a,uint32(l0)+4)=l1
c=1
goto b
h:Fn38023(m,f)
a=m.M
c=j
goto b
q:Fn387(m,w,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto d
goto d
}
func Fn757(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,u,b,h,v,w,x,c,y,n,z,i,o,j,A,B int32
var C,D,E,p,q,F,G,H,I,J,e,K,r,L,N,O int32
var P,Q,R,S,T,f,U,V,k,W,X,d,Y,Z,g,aa int32
var ab,ac,s,ad,ae,af,t,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar int32
_=aq
l=0
u=m.G0
b=u-96
m.G0=b
*_i32(a,uint32(b)+88)=l
*_u8(a,uint32(b)+87)=uint8(l)
h= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+52)=b+87
*_i32(a,uint32(b)+48)=b+92
w=Fn11538(m,v,9136260,b+48)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto b
}
c=h-72
y=int32(*_u8(a,uint32(c)))
if y==0{goto g
}
i= *_i32(a,uint32(b)+92)
o= *_i32(a,uint32(i)+16)
if o==0{goto h
}
j= *_i32(a,uint32(l0)+32)
if j==0{goto d
}
A= *_i32(a,uint32(j)+12)
B=int32(*_u8(a,uint32(A)))
if B==1{goto d
}
C= *_i32(a,uint32(j))
D=int32(*_u8(a,uint32(C)+27))
if D!=0{goto d
}
E= *_i32(a,uint32(h-68))
p=0
q=Fn22904(m,E,i+20,p,p,b+88)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if q!=0{goto i
}
j: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
a:return
g:n=0
Fn13876(m,n,9048417,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
d:e=h-68
K= *_i32(a,uint32(e))
r=Fn22908(m,K,i+20,o,b+80,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if r!=0{goto k
}
R= *_i32(a,uint32(b)+80)
S=Fn22901(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
switch S-100{case 0:goto l
case 1:goto m
default:}
ah= *(*int32)(unsafe.Add(a,_consts[1]))
if ah==0{goto n
}
e: *_i32(a,uint32(l1)+8)=2
c:ap= *_i32(a,uint32(b)+80)
aq=Fn22907(m,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
i:G= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+32)=G
Fn743(m,c,q,8635152,b+32)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(b)+88)
Fn22860(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto j
k:N= *_i32(a,uint32(e))
O=Fn22924(m,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+16)=O
Fn743(m,c,r,8621706,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:ag=int32(*_u8(a,uint32(b)+87))
if ag==0{goto o
}
*_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto c
l:f= *_i32(a,uint32(b)+80)
U=int32(*_u8(a,uint32(b)+87))
if U==0{goto p
}
k=0
if f==k{d=k
goto f
}
W= *_i32(a,uint32(f)+120)
if W==0{d=k
goto f
}
X=int32(*_u16(a,uint32(f)+144))
d=X
f:Y=Fn13257(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=Y
if d<=0{goto c
}
g=0
q:aa= *_i32(a,uint32(b)+80)
Fn758(m,c,aa,g,b- -64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+80)
s=Fn22922(m,ac,g)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn37997(m,s)
a=m.M
Fn11557(m,l1,s,ae,b- -64)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=g+1
if d!=t{g=t
goto q
}
goto c
p:Fn758(m,c,f,0,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto c
o: *_i32(a,uint32(l1)+8)=1
goto c
n:ai= *_i32(a,uint32(e))
aj=Fn23098(m,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(e))
am=Fn22924(m,al)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b))=am
Fn743(m,c,aj,8621674,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto e
goto e
}
func Fn1031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aw,ax,ay,az,aA,aB,aC,aD,aE,aF,F,aG,aH,G,H,I int32
var aI,o,p,J,K,L,g,N,aJ,aK,O,P,Q,aL,q,r int32
var R,S,T,h,aM,U,s,V,aN,W,X,Y,Z,b,t,c int32
var aa,u,ab,v,w,i,j,x,ac,ad,y,aO,ae,af,k,ag int32
var d,e,f,ah,ai,z,A,aj,ak,al,am,B,C,aP,an,l int32
var n,D,ao,aQ,aR,ap,aq,ar,as,E,aS,aT,at,au,av int32
if l3==0{goto e
}
aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(l1)+16)
if aw==ax{goto e
}
ay= *_i32(a,uint32(l0)+4)
if uint32(ay)<=uint32(l2){goto i
}
j:aA= *_i32(a,uint32(l0))
if aA!=1{goto a
}
aB= *_i32(a,uint32(l1))
if aB!=1{goto a
}
aC= *_i32(a,uint32(l0)+8)
aD=int32(*_u8(a,uint32(aC)))
if aD!=0{goto a
}
aE= *_i32(a,uint32(l1)+8)
aF=int32(*_u8(a,uint32(aE)))
if aF!=0{goto a
}
F=1
aG= *(*int32)(unsafe.Add(a,_consts[2]))
if l0==aG{g=F
goto c
}
aH= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l0)+4)
if uint32(l2)<uint32(G){goto k
}
H=G
l:I=aH+H
if I==0{g=F
goto c
}
aI= *_i32(a,uint32(l0)+8)
o=aI
p=I-1
m:J=int32(*_u8(a,uint32(o)))
K=base.B2i32(J==0)
if J!=0{g=K
goto c
}
L=1
if p!=0{o=o+L
p=p-L
goto m
}
g=K
c:if g==0{goto a
}
N=1
aJ= *(*int32)(unsafe.Add(a,_consts[2]))
if l1==aJ{h=N
goto d
}
aK= *_i32(a,uint32(l1))
O= *_i32(a,uint32(l1)+4)
if uint32(l2)<uint32(O){goto n
}
P=O
o:Q=aK+P
if Q==0{h=N
goto d
}
aL= *_i32(a,uint32(l1)+8)
q=aL
r=Q-1
p:R=int32(*_u8(a,uint32(q)))
S=base.B2i32(R==0)
if R!=0{h=S
goto d
}
T=1
if r!=0{q=q+T
r=r-T
goto p
}
h=S
d:if h==0{goto a
}
return 0
e:s= *_i32(a,uint32(l0))
V= *_i32(a,uint32(l1))
if s!=V{goto q
}
X= *_i32(a,uint32(l1)+8)
Y= *_i32(a,uint32(l0)+8)
Z= *_i32(a,uint32(l0)+4)
if uint32(Z)<uint32(l2){goto r
}
b=l2
s:t= *_i32(a,uint32(l1)+4)
if uint32(t)<uint32(l2){goto t
}
c=l2
u:if uint32(b)<uint32(c){goto v
}
aa=c
w:u=aa+s
if uint32(u)<4{d=u
e=X
f=Y
goto f
}
ab=u
v=X
w=Y
x:i= *_i32(a,uint32(w))
j= *_i32(a,uint32(v))
if i==j{goto y
}
aO= *_i32(a,uint32(l0)+16)
ae=16
af= -16711936
k=8
if l3&base.B2i32(aO!=0)^base.B2i32(uint32(int32(uint32((j^base.I32_rotr(j,ae))&af)>>(uint(k)%32))^base.I32_rotr(j,k))<uint32(int32(uint32((i^base.I32_rotr(i,ae))&af)>>(uint(k)%32))^base.I32_rotr(i,k)))!=0{goto z
}
ag= -1
A:return ag
a:aM= *_i32(a,uint32(l0)+16)
if aM!=0{goto B
}
U=1
C:return U
i:az= *_i32(a,uint32(l1)+4)
if uint32(az)<=uint32(l2){goto a
}
goto j
k:H=l2
goto l
n:P=l2
goto o
B:U= -1
goto C
q:aN= *_i32(a,uint32(l0)+16)
if l3&base.B2i32(aN!=0)^base.B2i32(uint32(V)<uint32(s))!=0{goto D
}
W= -1
E:return W
D:W=1
goto E
f:if d==0{goto F
}
ah=int32(*_u8(a,uint32(f)))
ai=int32(*_u8(a,uint32(e)))
if ah!=ai{B=ah
C=ai
goto g
}
z=d+e
A=d+f
if d==1{l=A
n=z
goto b
}
aj=int32(*_u8(a,uint32(f)+1))
ak=int32(*_u8(a,uint32(e)+1))
if aj!=ak{B=aj
C=ak
goto g
}
if d==2{l=A
n=z
goto b
}
al=int32(*_u8(a,uint32(f)+2))
am=int32(*_u8(a,uint32(e)+2))
if al==am{l=A
n=z
goto b
}
B=al
C=am
g:aP= *_i32(a,uint32(l0)+16)
if l3&base.B2i32(aP!=0)^base.B2i32(base.I32_extend8_s(C)<base.I32_extend8_s(B))!=0{goto G
}
an= -1
H:return an
r:b=Z
goto s
t:c=t
goto u
v:aa=b
goto w
y:x=4
ac=v+x
ad=w+x
y=ab-x
if 3<uint32(y){ab=y
v=ac
w=ad
goto x
}
d=y
e=ac
f=ad
goto f
z:ag=1
goto A
b:if b==c{goto h
}
if uint32(t)<uint32(b){goto I
}
as=b-c
E=n
J:aS=int32(*_u8(a,uint32(E)))
if aS!=0{goto K
}
au=1
av=as+au
if av!=0{as=av
E=E+au
goto J
}
h:return 0
F:l=f
n=e
goto b
G:an=1
goto H
I:D=l
ao=c-b
L:aQ=int32(*_u8(a,uint32(D)))
if aQ!=0{goto M
}
aq=1
ar=ao+aq
if ar!=0{D=D+aq
ao=ar
goto L
}
goto h
M:if l3==0{goto N
}
aR= *_i32(a,uint32(l0)+16)
if aR!=0{goto O
}
ap=1
P:return ap
N:return 1
O:ap= -1
goto P
K:if l3==0{goto Q
}
aT= *_i32(a,uint32(l0)+16)
if aT!=0{goto R
}
at= -1
S:return at
Q:return-1
R:at=1
goto S
}
func Fn1640(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,b,ac,F,ad,ae,G,H,af,ag,ah,ai,e,p,I,aj int32
var J,n,ak,K,L,q,r,c,f,s,al,t,u,v,N,am int32
var O,g,an,P,d,Q,ao,w,R,x,y,S,ap,T,o,aq int32
var z,A,B,U,ar,V,h,W,C,as,X,D,i,j,at,Y int32
var au,av,Z,aw,E,k,l,ax,aa,ay int32
ab=m.G0
b=ab-32
m.G0=b
*_i32(a,uint32(b)+28)=0
ac= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+28
*_i32(a,uint32(b)+16)=b+24
if l2!=0{goto i
}
F=8635180
j:ad=Fn11538(m,ac,F,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad== -1{goto a
}
G= *_i32(a,uint32(l0)+16)
H= *_i32(a,uint32(G-16))
if H==0{goto k
}
ai= *_i32(a,uint32(b)+28)
if ai==0{goto a
}
e= *_i32(a,uint32(H))
p= *_i32(a,uint32(e)+4)
if uint32(p)<=14{goto l
}
m:aj= *_i32(a,uint32(e)+20)
q=aj
n:if q==0{goto a
}
r=q
o:if l2!=0{goto p
}
av= *_i32(a,uint32(b)+24)
Z=Fn15434(m,r,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if Z==0{goto a
}
E= *_i32(a,uint32(Z)+12)
if E==0{goto a
}
k=Fn37997(m,E)
a=m.M
l=Fn11462(m,(k+28)&-8)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(l)+16)=k
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
aa=l+20
if k!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=l
ay=0
*_u8(a,uint32(k+aa))=uint8(ay)
a:m.G0=b+32
return
i:F=9600421
goto j
b:return
k:af= *_i32(a,uint32(G)+16)
ag= *_i32(a,uint32(af)+4)
*_i32(a,uint32(b))=ag
Fn13876(m,0,9202913,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
goto a
s:if e==0{goto h
}
J= *_i32(a,uint32(e)+12)
if J==0{goto h
}
n=J
t:ak= *_i32(a,uint32(n)+4)
if ak==1{goto u
}
K= *_i32(a,uint32(n)+24)
if K!=0{n=K
goto t
}
h:L=0
v:q=L
goto n
l:I=int32(1)<<(uint(p)%32)
if I&23616!=0{goto a
}
if I&8704!=0{goto s
}
if p==1{r=e
goto o
}
goto m
u:L=n
goto v
p:c= *_i32(a,uint32(b)+24)
f=r
w:s= *_i32(a,uint32(f)+36)
if s==0{goto e
}
al= *_i32(a,uint32(s)+12)
if al==0{goto e
}
t= *_i32(a,uint32(s)+8)
if t==c{goto x
}
if t==0{goto y
}
if c==0{goto z
}
u=t
v=c
A:N=int32(*_u8(a,uint32(u)))
am=int32(*_u8(a,uint32(v)))
if N!=am{goto B
}
O=1
if N!=0{u=u+O
v=v+O
goto A
}
g=1
c:if g==0{goto e
}
an= *_i32(a,uint32(f)+36)
X=an+12
C:D= *_i32(a,uint32(X))
if D==0{goto a
}
i=Fn37997(m,D)
a=m.M
j=Fn11462(m,(i+28)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
Y=j+20
if i!=0{goto D
}
E: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
au=0
*_u8(a,uint32(i+Y))=uint8(au)
goto a
F:X=d+8
goto C
e:P= *_i32(a,uint32(f)+44)
if P!=0{goto G
}
H:C= *_i32(a,uint32(f)+20)
if C==0{goto a
}
as= *_i32(a,uint32(C)+4)
if as==1{f=C
goto w
}
goto a
x:g=1
goto c
y:g=0
goto c
z:g=0
goto c
B:g=0
goto c
G:d=P
I:Q= *_i32(a,uint32(d)+36)
if Q==0{goto f
}
ao= *_i32(a,uint32(d)+12)
if ao==0{goto f
}
w= *_i32(a,uint32(Q)+12)
R=8565601
if w==R{goto J
}
if w==0{goto K
}
x=w
y=R
L:S=int32(*_u8(a,uint32(x)))
ap=int32(*_u8(a,uint32(y)))
if S!=ap{goto M
}
T=1
if S!=0{x=x+T
y=y+T
goto L
}
o=1
g:if o==0{goto f
}
aq= *_i32(a,uint32(d)+12)
z= *_i32(a,uint32(aq)+40)
if z==c{goto N
}
if z==0{goto O
}
if c==0{goto P
}
A=z
B=c
Q:U=int32(*_u8(a,uint32(A)))
ar=int32(*_u8(a,uint32(B)))
if U!=ar{goto R
}
V=1
if U!=0{A=A+V
B=B+V
goto Q
}
h=1
d:if h!=0{goto F
}
f:W= *_i32(a,uint32(d)+24)
if W!=0{d=W
goto I
}
goto H
J:o=1
goto g
K:o=0
goto g
M:o=0
goto g
N:h=1
goto d
O:h=0
goto d
P:h=0
goto d
R:h=0
goto d
D:base.MemoryCopy(m,Y,D,i)
goto E
q:base.MemoryCopy(m,aa,E,k)
goto r
}
func Fn2318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int64{c:=m.M
var v,h,i,a,w,b,n,o,p,q,x,y,j,g,z,k int32
var A,B,C,D,E,l,F,G,H,I,J,e,d,K,L,r int32
var s,t,N,u,O int32
var P,T,Q,R,U,V,S,f int64
if l4==0{goto h
}
if l2!=0{goto i
}
L=l1
j:R=0
if l4&16384==0{f=R
goto a
}
r=int32(*(*uint8)(unsafe.Add(c,uint32(L))))
if r==0{f=R
goto a
}
return base.I64_extend_i32_u(base.B2i32(r!=32)&base.B2i32(uint32((r-14)&255)<251))
a:return f
k:s=l0
t=l1
N=l2
l:U=int64(*(*uint8)(unsafe.Add(c,uint32(t))))
V=int64(*(*uint8)(unsafe.Add(c,uint32(s))))
S=U-V
if S!=0{f=S
goto a
}
u=1
O=N-u
if O!=0{s=s+u
t=t+u
N=O
goto l
}
return 0
h:if l2!=0{goto k
}
return 0
i:if l4&3!=0{goto m
}
v=l2
n:h=l1+v
i=l0
a=l1
w=l2
o:P=1
if uint32(h)<=uint32(a){f=P
goto a
}
b=int32(*(*uint8)(unsafe.Add(c,uint32(i))))
if l4&4==0{goto c
}
if 25<uint32((b-97)&255){goto c
}
n=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if uint32(n-65)<26{goto p
}
o=n
q:if o!=b{goto r
}
d:J=1
e=i+J
d=a+J
b:K=w-1
if K!=0{i=e
a=d
w=K
goto o
}
L=d
goto j
m:v=l3
goto n
r:f=base.I64_extend_i32_s(o-b)
goto a
c:if l4&8==0{goto e
}
if 25<uint32((b-65)&255){goto e
}
p=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if uint32(p-97)<26{goto s
}
q=p
t:if q==b{goto d
}
return base.I64_extend_i32_s(q-b)
p:o=n|32
goto q
e:if l4&1==0{goto f
}
if base.B2i32(b!=32)&base.B2i32(5<=uint32(b-9))!=0{goto f
}
x=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
if base.B2i32(5<=uint32(x-9))&base.B2i32(x!=32)!=0{f=P
goto a
}
y=1
j=a+y
g=i+y
z=int32(*(*uint8)(unsafe.Add(c,uint32(g))))
if uint32(z-9)<5{goto u
}
if z==32{goto v
}
if uint32(h)<=uint32(j){goto w
}
k=1
x:A=a+k
B=int32(*(*uint8)(unsafe.Add(c,uint32(A))))
if base.B2i32(5<=uint32(B-9))&base.B2i32(B!=32)!=0{goto y
}
C=k+1
D=C+a
if uint32(k)<=2047{goto z
}
A:e=g
d=D
goto b
s:q=p&95
goto t
y:e=g
d=A
goto b
f:if l4&2==0{goto g
}
if base.B2i32(b!=32)&base.B2i32(5<=uint32(b-9))!=0{goto g
}
E=i+1
l=a
F=h-a
B:G=int32(*(*uint8)(unsafe.Add(c,uint32(l))))
if base.B2i32(5<=uint32(G-9))&base.B2i32(G!=32)!=0{e=E
d=l
goto b
}
H=1
I=F-H
if I!=0{l=l+H
F=I
goto B
}
e=E
d=h
goto b
u:e=g
d=j
goto b
v:e=g
d=j
goto b
w:e=g
d=j
goto b
z:if uint32(D)<uint32(h){k=C
goto x
}
goto A
g:T=int64(*(*uint8)(unsafe.Add(c,uint32(a))))
Q=T-base.I64_extend_i32_u(b)
if Q==0{goto d
}
f=Q
goto a
}
func Fn2566(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,al,b,am,G,an,p,H,I,ao,q,ap,r,s,t,u int32
var aq,ar,as,at,au,av,J,k,l,i,K,aw,ax,L,ay,N int32
var az,O,P,n,aA,Q,v,d,R,S,aB,w,x,aC,j,T int32
var aD,aE,U,aF,V,aG,W,X,o,aH,Y,y,e,Z,aa,aI int32
var z,A,aJ,f,g,h,ab,aK,aL,aM,aN,aO,aP,aQ,aR,aS int32
var aT,aU int32
var c,aV,aW,aX,aY,ac int64
var aZ,a0,ad,a1,a2,ae,a3,a4,af,ag,ah,ai,B,C,D,aj float64
var E,ak,a5,a6,a7,a8,a9,ba float64
F=0
al=m.G0
b=al-176
m.G0=b
am= *_i32(a,uint32(l0)+28)
if am!=2{goto j
}
p=l0+48
H=9
I=6
ao=int32(*_u8(a,uint32(l0)+56))
if ao!=7{r=H
s=I
t=p
u=1
goto e
}
q=l0- -64
ap=int32(*_u8(a,uint32(l0)+72))
if ap==7{goto k
}
r=H
s=I
t=q
u=2
e:Fn11503(m,r,u,0,s,t)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:m.G0=b+176
return
k:ar= *_i32(a,uint32(p))
as= *_i32(a,uint32(ar)+24)
if as!=6{goto l
}
au= *_i32(a,uint32(q))
av= *_i32(a,uint32(au)+24)
if av==6{goto m
}
Fn11511(m,2,8538560,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
j:G=2
Fn11502(m,G,G)
a=m.M
an=m.ExcPending
if an==0{r=1
s=F
t=F
u=0
goto e
}
a:return
l:Fn11511(m,1,8538560,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
n: *_i32(a,uint32(b))=l
Fn11510(m,2,8821579,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
o: *_i32(a,uint32(b)+16)=l
Fn11510(m,1,8821579,b+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
m:J=0
k=J
l=J
c=0
p:i= *_i32(a,uint32(p))
K=0
aw=int32(*_u8(a,uint32(i)+8))
if aw&4!=0{goto q
}
N= *_i32(a,uint32(i)+16)
az= *_i32(a,uint32(i)+12)
O= *_i32(a,uint32(N+(az|base.I32_wrap_i64(c))<<2))
if O== -1{v=K
goto c
}
P=O
r:n=P+N
aW= *_i64(a,uint32(n)+16)
if aW!=c{goto f
}
aA= *_i32(a,uint32(n)+24)
if aA!=0{goto f
}
d=n
g:if d!=0{goto s
}
t:j= *_i32(a,uint32(q))
T=0
aD=int32(*_u8(a,uint32(j)+8))
if aD&4!=0{goto u
}
V= *_i32(a,uint32(j)+16)
aG= *_i32(a,uint32(j)+12)
W= *_i32(a,uint32(V+(aG|base.I32_wrap_i64(c))<<2))
if W== -1{y=T
goto d
}
X=W
v:o=X+V
aY= *_i64(a,uint32(o)+16)
if aY!=c{goto h
}
aH= *_i32(a,uint32(o)+24)
if aH!=0{goto h
}
e=o
i:if e!=0{goto w
}
x:ac=c+1
if ac!=6{k=k+8
l=l+1
c=ac
goto p
}
f=b+32
g=b+128
h=b+80
a3= *_f64(a,uint32(h)+32)
a4= *_f64(a,uint32(h)+40)
af= *_f64(a,uint32(g)+32)
ag= *_f64(a,uint32(g)+40)
ah= *_f64(a,uint32(g))
ai= *_f64(a,uint32(g)+8)
B= *_f64(a,uint32(h))
C= *_f64(a,uint32(h)+16)
D= *_f64(a,uint32(h)+8)
aj= *_f64(a,uint32(g)+16)
E= *_f64(a,uint32(h)+24)
ak= *_f64(a,uint32(g)+24)
*_f64(a,uint32(f)+24)=base.F64_add(base.F64_mul(D,aj),base.F64_mul(E,ak))
*_f64(a,uint32(f)+16)=base.F64_add(base.F64_mul(B,aj),base.F64_mul(C,ak))
*_f64(a,uint32(f)+8)=base.F64_add(base.F64_mul(ah,D),base.F64_mul(ai,E))
*_f64(a,uint32(f))=base.F64_add(base.F64_mul(ah,B),base.F64_mul(ai,C))
*_f64(a,uint32(f)+40)=base.F64_add(a4,base.F64_add(base.F64_mul(D,af),base.F64_mul(E,ag)))
*_f64(a,uint32(f)+32)=base.F64_add(a3,base.F64_add(base.F64_mul(B,af),base.F64_mul(C,ag)))
ab=Fn13254(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ab
Fn13263(m,ab)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
a5= *_f64(a,uint32(b)+32)
Fn11561(m,l1,0,a5)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
a6= *_f64(a,uint32(b)+40)
Fn11561(m,l1,1,a6)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
a7= *_f64(a,uint32(b)+48)
Fn11561(m,l1,2,a7)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
a8= *_f64(a,uint32(b)+56)
Fn11561(m,l1,3,a8)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
a9= *_f64(a,uint32(b)+64)
Fn11561(m,l1,4,a9)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
ba= *_f64(a,uint32(b)+72)
Fn11561(m,l1,5,ba)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
c:d=v
goto g
q:aV=int64(*_u32(a,uint32(i)+20))
if uint64(c)<uint64(aV){goto y
}
z:d=0
goto g
y:ax= *_i32(a,uint32(i)+16)
L=ax+base.I32_wrap_i64(c)<<4
ay=int32(*_u8(a,uint32(L)+8))
if ay!=0{v=L
goto c
}
goto z
A:v=K
goto c
f:Q= *_i32(a,uint32(n)+12)
if Q!= -1{P=Q
goto r
}
goto A
s:R=int32(*_u8(a,uint32(d)+8))
if R==10{goto B
}
w=d
x=R
C:if 2<uint32((x-4)&255){goto o
}
if x&255==5{goto D
}
a0=Fn13654(m,w)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
ad=a0
E: *_f64(a,uint32(b+128+k))=ad
goto t
B:S= *_i32(a,uint32(d))
aB=int32(*_u8(a,uint32(S)+16))
w=S+8
x=aB
goto C
D:aZ= *_f64(a,uint32(w))
ad=aZ
goto E
d:e=y
goto i
u:aX=int64(*_u32(a,uint32(j)+20))
if uint64(c)<uint64(aX){goto F
}
G:e=0
goto i
F:aE= *_i32(a,uint32(j)+16)
U=aE+base.I32_wrap_i64(c)<<4
aF=int32(*_u8(a,uint32(U)+8))
if aF!=0{y=U
goto d
}
goto G
H:y=T
goto d
h:Y= *_i32(a,uint32(o)+12)
if Y!= -1{X=Y
goto v
}
goto H
w:Z=int32(*_u8(a,uint32(e)+8))
if Z==10{goto I
}
z=e
A=Z
J:if 2<uint32((A-4)&255){goto n
}
if A&255==5{goto K
}
a2=Fn13654(m,z)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
ae=a2
L: *_f64(a,uint32(b+80+k))=ae
goto x
I:aa= *_i32(a,uint32(e))
aI=int32(*_u8(a,uint32(aa)+16))
z=aa+8
A=aI
goto J
K:a1= *_f64(a,uint32(z))
ae=a1
goto L
}
func Fn3250(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,ay,f,u,az,v,aA,aB,L,N,aC,w,x,d,aD,aE int32
var O,P,aF,y,b,Q,z,aG,R,aH,aI,A,aJ,S,T,aK int32
var U,j,aL,aM,V,W,X,B,aN,Y,k,c,e,C,Z,aa int32
var ab,aO,ac,ad,g,h,l,n,ae,af,D,E,aP,ag,ah,ai int32
var aj,aQ,F,G,aR,ak,al,H,am,an,ao,aS,ap,aq,ar,aT int32
var as,at,o,p,q,r,aU int32
var aV,i,au,I,av,aw,s,t,ax,J int64
K=0
ay=m.G0
f=ay-16
m.G0=f
*_i64(a,uint32(f)+8)=0
u= *_i32(a,uint32(l0)+28)
if uint32(u-5)<=4294967292{goto p
}
v=l0+48
aA=int32(*_u8(a,uint32(l0)+56))
if aA==6{goto q
}
L=1
N=Fn11520(m,v,L)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if N==0{as=v
at=L
goto f
}
w=N
r:x=l0- -64
d= *_i32(a,uint32(w)+16)
aD=int32(*_u8(a,uint32(l0)+72))
if aD==6{goto s
}
O=2
P=Fn11520(m,x,O)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if P==0{as=x
at=O
goto f
}
y=P
t:b= *_i32(a,uint32(y)+16)
Q=9844351
if u==2{B=Q
goto c
}
z=l0+80
aG=int32(*_u8(a,uint32(l0)+88))
if aG==4{goto u
}
R=3
aH=Fn11526(m,z,f+8,R)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto g
}
o=9
p=z
q=R
r=0
d:Fn11503(m,o,q,0,r,p)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:m.G0=f+16
return
p:Fn11502(m,2,4)
a=m.M
az=m.ExcPending
if az==0{o=1
p=K
q=K
r=0
goto d
}
a:return
f:o=9
p=as
q=at
r=4
goto d
q:aB= *_i32(a,uint32(v))
w=aB
goto r
s:aE= *_i32(a,uint32(x))
y=aE
goto t
c:i= *_i64(a,uint32(f)+8)
if uint64(i-2147483648)<18446744069414584321{goto h
}
if 0<=i{goto v
}
if uint64(0-i)<=uint64(base.I64_extend_i32_u(d)){goto i
}
h:Fn11511(m,3,9526658,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
g:if u!=4{B=Q
goto c
}
A=l0+96
aJ=int32(*_u8(a,uint32(l0)+104))
if aJ!=6{goto w
}
U= *_i32(a,uint32(A))
if U!=0{j=U
goto j
}
X=0
x:B=X+20
goto c
u:aV= *_i64(a,uint32(z))
*_i64(a,uint32(f)+8)=aV
goto g
k:o=W
p=A
q=V
r=16
goto d
j:aL= *_i32(a,uint32(j)+16)
aM=Fn37997(m,j+20)
a=m.M
if aL==aM{X=j
goto x
}
V=4
W=9
goto k
w:S=4
T=Fn11520(m,A,S)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if T!=0{j=T
goto j
}
V=S
W=9
goto k
i:Y=20
k=y+Y
c=base.I32_wrap_i64(i)
e=w+Y
if d!=0{goto y
}
z:I=base.I64_extend_i32_s(d)
l:if I<0{goto m
}
if 0<=c{goto A
}
ad=e+d
if uint32(0-c)<uint32(b){goto B
}
g=e
h=ad+c
C:if b==1{goto D
}
l=g
n=h
E:av= -1
if uint32(n)<uint32(l){s=av
goto e
}
ae=0
if ae<c{goto F
}
af=ae
G:D=n
E=n+af-l
H:aP=Fn37983(m,D,k,b)
a=m.M
if aP==0{goto I
}
ag=1
ah=D-ag
if uint32(l)<=uint32(ah){D=ah
E=E-ag
goto H
}
s=av
e:t=s
n:if 0<=t{goto J
}
if b!=0{goto K
}
L:J=base.I64_extend_i32_s(b)
o:if J<0{goto m
}
*_i32(a,uint32(l1)+8)=2
goto b
v:if uint64(base.I64_extend_i32_u(d))<uint64(i){goto h
}
goto i
m:aq=0
ar=Fn3263(m,e,d,k,b,c,aq,aq,1,B)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if 0<=ar{goto M
}
*_i32(a,uint32(l1)+8)=2
goto b
y:C=e
Z=d
N:au= -1
aa=int32(*_i8(a,uint32(C)))
if aa<0{I=au
goto l
}
ab=C+1
if aa==13{goto O
}
P:ac=Z-1
if ac!=0{C=ab
Z=ac
goto N
}
goto z
O:aO=int32(*_u8(a,uint32(ab)))
if aO==10{I=au
goto l
}
goto P
D:aw= -1
if uint32(h)<uint32(g){s=aw
goto e
}
ai=0
if ai<c{goto Q
}
aj=ai
R:aQ=int32(*_u8(a,uint32(k)))
F=h
G=h+aj-g
S:aR=int32(*_u8(a,uint32(F)))
if aQ==aR{goto T
}
ak=1
al=F-ak
if uint32(g)<=uint32(al){F=al
G=G-ak
goto S
}
s=aw
goto e
A:g=e+c
h=e+d-b
goto C
B:l=e
n=ad-b
goto E
F:af=c
goto G
I:t=base.I64_extend_i32_s(E)
goto n
Q:aj=c
goto R
T:t=base.I64_extend_i32_s(G)
goto n
J: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=t
goto b
K:H=k
am=b
U:ax= -1
an=int32(*_i8(a,uint32(H)))
if an<0{J=ax
goto o
}
ao=H+1
if an==13{goto V
}
W:ap=am-1
if ap!=0{H=ao
am=ap
goto U
}
goto L
V:aS=int32(*_u8(a,uint32(ao)))
if aS==10{J=ax
goto o
}
goto W
M: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(ar)
goto b
}
func Fn3369(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,u,b,v,w,x,y,k,z,A,B,g,c,C,l,n int32
var o,D,h,E,F,G,H,I,d,J,e,K,p,L,N,O int32
var f,P,Q,R,S,T,q,U,V,W,X,r,Y,Z,aa,ab int32
var i,ac,ad,ae,af,s,ag,ah,ai int32
var aj,t float64
_,_=S,ac
j=0
u=m.G0
b=u-112
m.G0=b
*_i32(a,uint32(b)+92)=j
Fn3096(m,j)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+28)
x=int32(*_u8(a,uint32(l0)+24))
y= *(*int32)(unsafe.Add(a,_consts[3]))
*_i32(a,uint32(b)+20)=y
*_i32(a,uint32(b)+16)=b+92
if x==8{goto d
}
k=0
e:z=Fn11539(m,w,k,9242667,b+16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z== -1{goto b
}
B= *_i32(a,uint32(b)+92)
g= *_i32(a,uint32(B))
c=g-16
Fn3096(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
l=g-8
n= *_i32(a,uint32(l))
if n==0{goto f
}
h=g-12
aj=Fn31681(m,n,h)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[4]))=F
G= *_i32(a,uint32(h))
if 0<G{goto g
}
t=base.F64_div(aj,float64(1000))
if base.F64_gt(base.F64_abs(t),float64(9.223372036854776e+18))!=0{goto h
}
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b))=base.I64_trunc_sat_f64_s(t)
d=Fn11086(m,b- -64,22,8816855,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=Fn11462(m,(d+28)&-8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
p=e+20
if d!=0{goto i
}
j:L=0
*_u8(a,uint32(d+p))=uint8(L)
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=e
N= *_i32(a,uint32(l))
O= *_i32(a,uint32(N)+136)
f=Fn3283(m,O,c,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if f==0{goto k
}
R= *(*int32)(unsafe.Add(a,_consts[5]))
S=Fn11547(m,l1,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
q= *_i32(a,uint32(l1))
U= *_i32(a,uint32(q)+16)
V= *_i32(a,uint32(U)+228)
Fn12024(m,V,q,b+48,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *(*int32)(unsafe.Add(a,_consts[1]))
if X!=0{goto l
}
Fn13803(m,b+48)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l1))
i=0
ac=Fn13433(m,ab,i,i,8925949,11,b+96,1,f,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(b)+104))
switch ae{case 0,2:goto m
default:}
n:Fn13803(m,f)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn13803(m,b+96)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:m.G0=b+112
return
a:return
d:k=l0+16
goto e
f:o=0
Fn13876(m,o,8684739,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
g:Fn3104(m,c,9059163)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:Fn3102(m,c,1,8668096)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
i:base.MemoryCopy(m,p,b- -64,d)
goto j
k:Fn13803(m,b+48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
c:Fn13803(m,s)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto n
l:r= *_i32(a,uint32(l1))
Y= *_i32(a,uint32(r)+4)
*_i32(a,uint32(r)+4)=Y|256
Fn13803(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s=b+48
goto c
m:Fn3102(m,c,1,9059122)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
s=l1
goto c
}
func Fn3376(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,w,x,y,b,n,z,A,o,B,d,C,p,D,E,e int32
var F,q,G,H,f,I,r,J,K,g,h,s,t,u,v,L int32
var N,O,P,i,c,Q,R,S,T,U,V,j,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,al,am,k int64
_=ab
l=0
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
b=y-80
m.G0=b
n=0
*_i32(a,uint32(b)+52)=n
Fn3096(m,n)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+28)
if A!=3{goto f
}
d=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C==4{goto g
}
p=1
D=Fn11526(m,d,b+72,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{g=d
h=p
goto c
}
h:e=l0- -64
F=int32(*_u8(a,uint32(l0)+72))
if F==4{goto i
}
q=2
G=Fn11526(m,e,b- -64,q)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{g=e
h=q
goto c
}
j:f=l0+80
I=int32(*_u8(a,uint32(l0)+88))
if I==4{goto k
}
r=3
J=Fn11526(m,f,b+56,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto d
}
g=f
h=r
c:s=g
t=h
u=9
l:v=0
Fn11503(m,u,t,v,v,s)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=b+80
return
e:base.Wasm_trap_unreachable()
for{}
a:return
d:ak= *_i64(a,uint32(b)+72)
if uint64(ak-2147483648)<=18446744069414584319{goto m
}
al= *_i64(a,uint32(b)+64)
if uint64(al-2147483648)<=18446744069414584319{goto n
}
am= *_i64(a,uint32(b)+56)
if uint64(am-2147483648)<=18446744069414584319{goto o
}
k= *(*int64)(unsafe.Add(a,_consts[6]))
i=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
c=Fn34278(m,256)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if c==0{goto p
}
T= *_i32(a,uint32(b)+72)
U= *_i32(a,uint32(b)+64)
V= *_i32(a,uint32(b)+56)
j=Fn32113(m,c,T,U,V,b+52)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+52)
Y=Fn3374(m,j,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto q
}
r:aa= *(*int32)(unsafe.Add(a,_consts[8]))
ab=Fn11547(m,l1,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1))
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(i)
*(*int64)(unsafe.Add(a,_consts[6]))=k
*_i32(a,uint32(ad-8))=c
goto b
f:o=3
Fn11502(m,o,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
s=l
t=l
u=1
goto l
g:ah= *_i64(a,uint32(d))
*_i64(a,uint32(b)+72)=ah
goto h
i:ai= *_i64(a,uint32(e))
*_i64(a,uint32(b)+64)=ai
goto j
k:aj= *_i64(a,uint32(f))
*_i64(a,uint32(b)+56)=aj
goto d
m: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,1,9101494,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
n: *_i64(a,uint32(b)+16)=9223372034707292160
Fn11511(m,2,9101494,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
o: *_i64(a,uint32(b)+32)=9223372034707292160
Fn11511(m,3,9101494,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
q: *(*int64)(unsafe.Add(a,_consts[6]))=k
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(i)
ae= *_i32(a,uint32(j))
af= *_i32(a,uint32(ae)+4)
m.T0[af].(func(*base.Module,int32))(m,j)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
p:R=Fn3374(m,c,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto r
}
*(*int64)(unsafe.Add(a,_consts[6]))=k
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(i)
goto b
}
func Fn4580(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{d:=m.M
var s,y,g,t,e,i,u,k,c,n,E,h,f,j,o,v int32
var z,A,B,l,C,p,w,D,a,b,q,x,r int32
s= *(*int32)(unsafe.Add(d,uint32(l0)))
y= *(*int32)(unsafe.Add(d,uint32(l1)))
g=s+y
if y==0{goto c
}
if l3==0{goto c
}
t=l2
e=s
i:i=e+1
u=int32(*(*uint8)(unsafe.Add(d,uint32(e))))
k=base.I32_extend8_s(u)
if 0<=k{goto j
}
if 6<=uint32((k+95)&255){goto k
}
if uint32(g)<=uint32(i){a=i
b= -1
goto a
}
l:o=e+2
v= -1
z=int32(*(*uint8)(unsafe.Add(d,uint32(e)+1)))
if 93<uint32((z+95)&255){a=o
b=v
goto a
}
A=u*94+z
if 23985<uint32(A){a=o
b=v
goto a
}
B=int32(*(*uint16)(unsafe.Add(d,uint32(A<<1)+uint32(_consts[9]))))
if B==0{a=o
b=v
goto a
}
a=o
b=B
a: *(*int32)(unsafe.Add(d,uint32(t)))=b
q=t+4
if uint32(g)<=uint32(a){x=q
r=a
goto d
}
if uint32(q)<uint32(l2+l3<<2){t=q
e=a
goto i
}
x=q
r=a
d: *(*int32)(unsafe.Add(d,uint32(l0)))=r
*(*int32)(unsafe.Add(d,uint32(l1)))=g-r
return(x-l2)>>2
c:x=l2
r=s
goto d
j:a=i
b=u
goto a
b:l=e+4
C=int32(*(*uint8)(unsafe.Add(d,uint32(e)+3)))
if uint32((C+1)&255)<162{a=l
b=c
goto a
}
p=j*94+C-15134
if h!=0{goto e
}
if 8852<=uint32(p){goto e
}
w=23008048
f:D=int32(*(*uint16)(unsafe.Add(d,uint32(p<<1+w-322))))
if D==0{a=l
b=c
goto a
}
a=l
b=D
goto a
g:if uint32(g)<=uint32(f){a=f
b=c
goto a
}
goto b
m:if base.B2i32(h==1)&base.B2i32(uint32(j)<243)!=0{goto g
}
if h!=13{a=f
b=c
goto a
}
if 231<uint32(j){a=f
b=c
goto a
}
if uint32(f)<uint32(g){goto b
}
a=f
b=c
goto a
k:if k== -61{goto h
}
if 59<uint32((k+62)&255){goto h
}
if uint32(i)<uint32(g){goto l
}
h:c= -1
if k!= -114{a=i
b=c
goto a
}
if uint32(g)<=uint32(i){a=i
b=c
goto a
}
n=e+2
E=int32(*(*uint8)(unsafe.Add(d,uint32(e)+1)))
h=E-161
if 13<uint32(h){a=n
b=c
goto a
}
if int32(1)<<(uint(h)%32)&8195==0{a=n
b=c
goto a
}
if uint32(g)<=uint32(n){a=n
b=c
goto a
}
f=e+3
j=int32(*(*uint8)(unsafe.Add(d,uint32(e)+2)))
if uint32(j)<161{a=f
b=c
goto a
}
if h!=0{goto m
}
if uint32(j)<167{goto g
}
if j==195{a=f
b=c
goto a
}
if 59<uint32((j+62)&255){a=f
b=c
goto a
}
if uint32(f)<uint32(g){goto b
}
a=f
b=c
goto a
e:if h!=1{goto n
}
if!(7811<=uint32(p)){w=23025440
goto f
}
n:if h!=13{a=l
b=c
goto a
}
if 6750<uint32(p){a=l
b=c
goto a
}
w=23040752
goto f
}
func Fn5343(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,i,N,O,P,j,k,Q,R int64
var S,T,U,b,V,d,w,W,X,q,l,Y,Z,aa,ab,ac int32
var ad,ae,af,f,x,ag,ah,y,ai,z,aj,A,B,n,ak,C int32
var r,g,al,h,D,am,an,E,ao,F,ap,G,H,o,aq,I int32
var s,p,J,ar,e,as,at,au,av,aw,ax,ay,c,t,u,az int32
var aA,aB,K,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO int32
var aP,aQ,aR,L,aS,aT int32
_=aC
v=0
S=m.G0
T=m.G4
if S-T<65536{goto p
}
U=m.G0
b=U-112
m.G0=b
V=int32(*_u8(a,uint32(l0)+18))
if V==0{goto e
}
if l1!=0{goto q
}
d=l0+32
r:w=Fn13251(m,27991664,d,5)
a=m.M
if w==0{goto s
}
W= *_i32(a,uint32(w))
X= *_i32(a,uint32(W)+8)
q=X
t: *_i32(a,uint32(b)+104)=0
if q!=0{goto u
}
l=9357752
v:Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y)+36)
if Z==0{goto b
}
aa=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+104)=775
*_i32(a,uint32(b)+96)=aa
Fn11571(m,b+96,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+36)
m.T0[ae].(func(*base.Module,int32,int32,int32))(m,l0,l1,b+96)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f= *_i32(a,uint32(b)+96)
i=1
x=0
ag=int32(*_u8(a,uint32(f)+8))
if ag&4!=0{goto w
}
z= *_i32(a,uint32(f)+16)
aj= *_i32(a,uint32(f)+12)
A= *_i32(a,uint32(z+(aj|base.I32_wrap_i64(i))<<2))
if A== -1{r=x
goto c
}
B=A
x:n=B+z
O= *_i64(a,uint32(n)+16)
if O!=i{goto f
}
ak= *_i32(a,uint32(n)+24)
if ak!=0{goto f
}
g=n
g:if g==0{j=v
goto h
}
al=int32(*_u8(a,uint32(g)+8))
if al!=4{j=v
goto h
}
P= *_i64(a,uint32(g))
j=P
h:h= *_i32(a,uint32(b)+96)
k=2
D=0
am=int32(*_u8(a,uint32(h)+8))
if am&4!=0{goto y
}
F= *_i32(a,uint32(h)+16)
ap= *_i32(a,uint32(h)+12)
G= *_i32(a,uint32(F+(ap|base.I32_wrap_i64(k))<<2))
if G== -1{s=D
goto d
}
H=G
z:o=H+F
R= *_i64(a,uint32(o)+16)
if R!=k{goto i
}
aq= *_i32(a,uint32(o)+24)
if aq!=0{goto i
}
p=o
j:if p==0{goto b
}
J= *_i32(a,uint32(p))
ar= *_i32(a,uint32(J)+16)
e=Fn11472(m,J+20,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if j==0{goto k
}
if e==0{goto k
}
*_i32(a,uint32(b+48))=e
*_i64(a,uint32(b)+40)=j
*_i32(a,uint32(b)+36)=l
*_i32(a,uint32(b)+32)=d
at=Fn13852(m,0,8618943,b+32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=at
t=e
u=1
l:az=int32(*_u8(a,uint32(l0)+18))
if az==1{goto A
}
aB= *(*int32)(unsafe.Add(a,_consts[1]))
if aB!=0{goto m
}
K= *(*int32)(unsafe.Add(a,_consts[10]))
aC=Fn11547(m,b+80,K)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[11]))
aF= *_i32(a,uint32(b)+80)
Fn11636(m,aE,aF,8965495,7,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *(*int32)(unsafe.Add(a,_consts[11]))
aI= *_i32(a,uint32(b)+80)
Fn11637(m,aH,aI,8984818,4,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=int32(*_u8(a,uint32(b)+104))
if aK!=0{goto B
}
C:Fn11994(m,b+80)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
m:aO=int32(*_u8(a,uint32(b)+104))
if aO!=0{goto D
}
n:aQ=int32(*_u8(a,uint32(c)+4))
if aQ&64!=0{goto o
}
aR= *_i32(a,uint32(c))
L=aR-1
*_i32(a,uint32(c))=L
if L!=0{goto o
}
Fn11415(m,c)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
o:if u==0{goto e
}
Fn11415(m,t)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e:m.G0=b+112
return
p:base.Wasm_trap_unreachable()
for{}
q:d=l1+8
goto r
s:q=0
goto t
u:l=q
goto v
b: *_i32(a,uint32(b)+20)=l
*_i32(a,uint32(b)+16)=d
ax=Fn13852(m,0,8631513,b+16)
a=m.M
ay=m.ExcPending
if ay==0{c=ax
t=0
u=0
goto l
}
a:return
c:g=r
goto g
w:N=int64(*_u32(a,uint32(f)+20))
if uint64(i)<uint64(N){goto E
}
F:g=0
goto g
E:ah= *_i32(a,uint32(f)+16)
y=ah+base.I32_wrap_i64(i)<<4
ai=int32(*_u8(a,uint32(y)+8))
if ai!=0{r=y
goto c
}
goto F
G:r=x
goto c
f:C= *_i32(a,uint32(n)+12)
if C!= -1{B=C
goto x
}
goto G
d:p=s
goto j
y:Q=int64(*_u32(a,uint32(h)+20))
if uint64(k)<uint64(Q){goto H
}
I:p=0
goto j
H:an= *_i32(a,uint32(h)+16)
E=an+base.I32_wrap_i64(k)<<4
ao=int32(*_u8(a,uint32(E)+8))
if ao!=0{s=E
goto d
}
goto I
J:s=D
goto d
i:I= *_i32(a,uint32(o)+12)
if I!= -1{H=I
goto z
}
goto J
k:if e==0{goto b
}
*_i32(a,uint32(b)+72)=e
*_i32(a,uint32(b)+68)=l
*_i32(a,uint32(b)+64)=d
av=Fn13852(m,0,8623243,b- -64)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=av
t=e
u=1
goto l
A: *_i32(a,uint32(b))=c+20
Fn10898(m,0,2,8635152,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto m
B:aL= *_i32(a,uint32(b)+80)
Fn11631(m,K,aL,8705545,9,b+96)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto C
D:Fn13803(m,b+96)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto n
goto n
}
func Fn5644(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,y,Y,h,Z,i,c,aa,q,j,ab,z,ac,r,s,A int32
var B,C,k,D,l,E,ad,n,F,o,G,ae,af,t,ag,ah int32
var ai,u,aj,ak,v,H,f,al,b,am,an,ao,I,ap,J,w int32
var aq,ar,K,as,at,au,d,av,aw,ax,ay,x,az,aA,L,aB int32
var aC,N,O int32
var p,e,P,Q,R,S,T,U,V,g,W int64
X= *_i32(a,uint32(l0)+28)
if X!=1{goto f
}
i=l0+48
c= *(*int32)(unsafe.Add(a,_consts[12]))
aa=int32(*_u8(a,uint32(l0)+56))
if aa==8{goto g
}
t=c
h:if t==0{goto i
}
ah= *_i32(a,uint32(t)+4)
Fn11503(m,3,1,ah+20,0,i)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
return
f:y=1
Fn11502(m,y,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
Z=m.ExcPending
if Z==0{return
}
a:return
j:u=0
if o==u{v=u
goto d
}
aj= *_i32(a,uint32(o)+256)
if aj==1{v=u
goto d
}
ak= *_i32(a,uint32(o)+628)
v=ak
d:H= *_i32(a,uint32(n-4))
f= *_i32(a,uint32(F))
if 90300<=v{goto k
}
au=m.G0
d=au-32
m.G0=d
av=Fn36688(m,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av<0{goto l
}
*_i32(a,uint32(d)+24)=H
*_i64(a,uint32(d)+16)=4294967300
ax= *_i32(a,uint32(f)+768)
ay= *_i32(a,uint32(ax)+28)
x=Fn36661(m,f,ay,d+28,d+12,d+16,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if x==0{goto m
}
aA= *_i32(a,uint32(x)+28)
L=aA
n:Fn36628(m,x)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(d)+28)
if L!=1{goto o
}
N=aC
p:O=N
q:m.G0=d+32
W=base.I64_extend_i32_s(O)
r: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=W
return
g:q= *_i32(a,uint32(i))
if c==0{n=q
goto e
}
j= *_i32(a,uint32(q)+16)
if j==c{n=q
goto e
}
ab=int32(*_u8(a,uint32(c)+16))
if ab&1!=0{goto s
}
C=j
t:k= *_i32(a,uint32(C)+8)
D=base.B2i32(k==c)
if k==c{l=D
goto c
}
if k!=0{C=k
goto t
}
l=D
c:E=l
u:if E==0{goto v
}
ad= *_i32(a,uint32(i))
n=ad
e:F=n-8
o= *_i32(a,uint32(F))
if o!=0{goto j
}
G=0
Fn13876(m,G,9048890,G)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return
v:af= *(*int32)(unsafe.Add(a,_consts[12]))
t=af
goto h
s:z= *_i32(a,uint32(j)+312)
if z==0{goto w
}
ac= *_i32(a,uint32(j)+328)
r=ac
s=z-1
x:A= *_i32(a,uint32(r))
B=base.B2i32(A==c)
if A==c{l=B
goto c
}
if s!=0{r=r+4
s=s-1
goto x
}
l=B
goto c
w:E=0
goto u
i:Fn11503(m,9,1,0,18,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return
k:al=m.G0
b=al-32
m.G0=b
p= -1
am=Fn36688(m,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am<0{g=p
goto b
}
ao= *_i32(a,uint32(f)+768)
I= *_i32(a,uint32(ao)+32)
if I==0{goto y
}
*_i32(a,uint32(b)+20)=H
*_i64(a,uint32(b)+12)=4294967300
J=8
w=Fn36662(m,f,I,b+24,J,b+J,0,b+12,1)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if w==0{goto z
}
ar= *_i32(a,uint32(w)+28)
K=ar
A:as= *_i32(a,uint32(b)+8)
Fn36628(m,w)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if K!=1{g=p
goto b
}
if as!=8{g=p
goto b
}
e= *_i64(a,uint32(b)+24)
P=56
Q=65280
R=40
S=16711680
T=24
U=4278190080
V=8
g=e<<(uint(P)%64)|e&Q<<(uint(R)%64)|(e&S<<(uint(T)%64)|e&U<<(uint(V)%64))|(int64(uint64(e)>>(uint(V)%64))&U|int64(uint64(e)>>(uint(T)%64))&S|(int64(uint64(e)>>(uint(R)%64))&Q|int64(uint64(e)>>(uint(P)%64))))
b:m.G0=b+32
W=g
goto r
y: *_i32(a,uint32(b))=9393044
Fn36713(m,f,8615297,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
g=p
goto b
z:K=7
goto A
l:O= -1
goto q
m:L=7
goto n
o:N= -1
goto p
}
func Fn5698(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,Q,b,t,R,u,S,T,f,U,V,W,X,v,w,x int32
var y,g,Y,Z,z,aa,ab,h,ac,A,ad,ae,i,B,af,ag int32
var ah,j,k,l,n,o,p,ai,aj,ak,al,am,C,D,an,c int32
var E,F,G,H,q,ao,d,ap,aq,e,ar,as,I int32
var at,au,av,r,J,K,L,N,O,aw,ax,P,ay int64
_=ap
s=0
Q=m.G0
b=Q-32
m.G0=b
*_i64(a,uint32(b))= -1
t= *_i32(a,uint32(l0)+28)
if uint32(t-5)<=4294967293{goto h
}
u=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S==9{goto i
}
j:v=1
w= *(*int32)(unsafe.Add(a,_consts[1]))
if w!=0{goto k
}
x=9
l:if w!=0{goto m
}
y=14
n:l=x
n=u
o=v
p=y
d:Fn11503(m,l,o,0,p,n)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e:m.G0=b+32
return
b:aj=Fn11115(m,Y,2,b+28,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto o
}
am= *_i32(a,uint32(b)+28)
C= *_i32(a,uint32(b)+16)
D= *_i32(a,uint32(b)+8)
r=int64(*_i32(a,uint32(b)))
an=m.G0
c=an-32
m.G0=c
E=C|D
if E!=0{goto p
}
I=0
q:m.G0=c+32
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(I)
goto e
h:Fn11502(m,3,4)
a=m.M
R=m.ExcPending
if R==0{l=1
n=s
o=s
p=0
goto d
}
a:return
f:g=l0- -64
Y= *_i32(a,uint32(f)+20)
Z=int32(*_u8(a,uint32(l0)+72))
if Z==4{goto r
}
z=2
aa=Fn11526(m,g,b+16,z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{j=g
k=z
goto g
}
s:h=l0+80
ac=int32(*_u8(a,uint32(l0)+88))
if ac==4{goto t
}
A=3
ad=Fn11526(m,h,b+8,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{j=h
k=A
goto g
}
u:if t==3{goto b
}
i=l0+96
B=4
af=int32(*_u8(a,uint32(l0)+104))
if af==B{goto v
}
ag=Fn11526(m,i,b,4)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto b
}
j=i
k=B
g:l=9
n=j
o=k
p=0
goto d
i:T= *(*int32)(unsafe.Add(a,_consts[13]))
f= *_i32(a,uint32(u))
U= *_i32(a,uint32(f)+16)
if T==U{goto f
}
V= *(*int32)(unsafe.Add(a,_consts[14]))
W= *_i32(a,uint32(f)+16)
if V==W{goto f
}
Fn11510(m,1,8987137,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto j
k:x=v
goto l
m:y=0
goto n
r:at= *_i64(a,uint32(g))
*_i64(a,uint32(b)+16)=at
goto s
t:au= *_i64(a,uint32(h))
*_i64(a,uint32(b)+8)=au
goto u
v:av= *_i64(a,uint32(i))
*_i64(a,uint32(b))=av
goto b
o:Fn11510(m,1,8512278,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto e
p: *_i32(a,uint32(c)+12)=4096
*_i32(a,uint32(c)+8)=am
if E!=0{goto w
}
x:J=1
K=r+J
if uint64(K)<=uint64(J){goto y
}
H=16
q=c+H
ao=m.G0
d=ao-H
m.G0=d
if q!=0{goto z
}
A:m.G0=d+16
aw= *_i64(a,uint32(c)+24)
ax= *_i64(a,uint32(c)+16)
P=aw+ax*1000000
if r<=P{e=0
goto c
}
ay=base.I64_div_s(r-P,int64(1000))
e=base.I32_wrap_i64(ay)
c:ar=Fn14047(m,c+8,1,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
I=ar
goto q
w:if C!=0{goto B
}
F=4098
C:if D!=0{goto D
}
G=4097
E: *_u16(a,uint32(c)+12)=uint16(G)
goto x
B:F=4099
goto C
D:G=F
goto E
y:if base.I32_wrap_i64(K)-1!=0{e= -1
goto c
}
e=0
goto c
z: *_i64(a,uint32(d)+8)=0
ap=Fn37745(m,0,1000,d+8)
a=m.M
L= *_i64(a,uint32(d)+8)
N=1000000000
O=base.I64_div_u_s(L,N)
*_i64(a,uint32(q))=O
aq=base.I32_div_u_s(base.I32_wrap_i64(L-O*N),int32(1000))
*_i64(a,uint32(q)+8)=base.I64_extend_i32_u(aq)
goto A
}
func Fn5959(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,aI,c,aJ,b,t,aK,u,T,U,aL,aM,j,v,aN,V int32
var aO,aP,w,x,y,z,aQ,aR,aS,W,X,Y,aT,aU,aV,aW int32
var aX,Z,f,A,B,C,g,D,E,F,G,H,I,J,K,aa int32
var ab,ac,ad,aY,k,ae,h,aZ,af,l,ag,d,ah,ai,a0,aj int32
var L,ak,al,n,am,an,a1,o,ao,ap,a2,aq,ar,a3,N,as int32
var p,O,i,a4,at,au,av,q,a5,aw,ax,e,ay,P,a6,az int32
var r,aA,aB,Q,aC,aD,a7,s,aE,aF,a8,aG,a9 int32
var ba,aH,bb,R int64
_=aW
S=0
aI=m.G0
c=aI-16
m.G0=c
aJ= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(aJ-4))
*_i64(a,uint32(c))=0
t= *_i32(a,uint32(l0)+28)
if 3<=uint32(t){goto i
}
if t==0{goto j
}
u=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T!=4{goto k
}
ba= *_i64(a,uint32(u))
*_i64(a,uint32(c)+8)=ba
j=0
e:if t!=2{goto l
}
v=l0- -64
aN=int32(*_u8(a,uint32(l0)+72))
if aN==4{goto m
}
V=2
aO=Fn11526(m,v,c,V)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto n
}
w=0
x=v
y=V
z=9
f:Fn11503(m,z,y,0,w,x)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
d:m.G0=c+16
return
b:Z= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=Z
A=4
C=Z
D=b+24
F=1
f=A
B=C
g=D
E=F
o:G=30
H=1812433253
I=f+(int32(uint32(B)>>(uint(G)%32))^B)*H-3
*_i32(a,uint32(g-12))=I
J=f+(int32(uint32(I)>>(uint(G)%32))^I)*H-2
*_i32(a,uint32(g-8))=J
K=f+(int32(uint32(J)>>(uint(G)%32))^J)*H-1
*_i32(a,uint32(g-4))=K
if base.B2i32(f==624)==0{goto p
}
*_i32(a,uint32(b))=624
ac=0
ad= *_i32(a,uint32(b)+8)
aY= *_i32(a,uint32(b)+4)
if aY!=0{goto q
}
k=ac
ae=ad
r:h=b+k
aZ= *_i32(a,uint32(h+1596))
af=h+12
l= *_i32(a,uint32(af))
ag=1
*_i32(a,uint32(h+8))=aZ^int32(uint32(l&2147483646|ae&-2147483648)>>(uint(ag)%32))^(0-l&ag)&-1727483681
if k==904{goto s
}
a3= *_i32(a,uint32(h+1600))
N= *_i32(a,uint32(h+16))
as=1
*_i32(a,uint32(af))=a3^int32(uint32(N&2147483646|l&-2147483648)>>(uint(as)%32))^(0-N&as)&-1727483681
k=k+8
ae=N
goto r
c:Y=8
aT=Fn5951(m,c+Y,Y,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT!= -1{goto b
}
aV= *(*int32)(unsafe.Add(a,_consts[15]))
aW=Fn11970(m,aV,9072402,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto d
l:X=0
*_i32(a,uint32(b)+4)=X
if j==X{goto b
}
goto c
g:if R!=0{goto t
}
W=0
*_i32(a,uint32(b)+4)=W
if j==W{goto b
}
goto c
n:bb= *_i64(a,uint32(c))
R=bb
goto g
i:Fn11502(m,0,2)
a=m.M
aK=m.ExcPending
if aK==0{w=0
x=S
y=S
z=1
goto f
}
a:return
j: *_i32(a,uint32(b)+4)=0
goto c
u:aL=Fn11526(m,u,c+8,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto v
}
j=0
goto e
k:U=1
if T!=U{goto u
}
*_i64(a,uint32(c)+8)=0
j=1
goto e
v:w=1
x=u
y=U
z=9
goto f
m:aH= *_i64(a,uint32(v))
*_i64(a,uint32(c))=aH
R=aH
goto g
t:if R==1{goto w
}
Fn11511(m,2,9239375,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto d
w:Fn13870(m,8192,9045075,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(b)+4)=1
if j!=0{goto c
}
goto b
p:aa=(int32(uint32(K)>>30)^K)*1812433253
*_i32(a,uint32(g))=f+aa
ab=4
A=f+ab
C=aa+(E+3)
D=g+16
F=E+ab
f=A
B=C
g=D
E=F
goto o
h: *_i32(a,uint32(b))=0
goto d
q:p=ac
O=ad
x:i=b+p
a4= *_i32(a,uint32(i+1596))
at=0
au=1
av=i+12
q= *_i32(a,uint32(av))
*_i32(a,uint32(i+8))=a4^(at-O&au)&-1727483681^int32(uint32(q&2147483646|O&-2147483648)>>(uint(au)%32))
if base.B2i32(p==904)==at{goto y
}
e=i-896
ay= -396
P=q
z:a6= *_i32(a,uint32(e))
az=0
r=1
aA= -1727483681
aB=e+912
Q= *_i32(a,uint32(aB))
aC=2147483646
aD= -2147483648
*_i32(a,uint32(e+908))=a6^(az-P&r)&aA^int32(uint32(Q&aC|P&aD)>>(uint(r)%32))
a7= *_i32(a,uint32(e+4))
s= *_i32(a,uint32(e+916))
*_i32(a,uint32(aB))=a7^(az-Q&r)&aA^int32(uint32(s&aC|Q&aD)>>(uint(r)%32))
aE=e+8
aF=ay+2
if aF!=0{e=aE
ay=aF
P=s
goto z
}
a8= *_i32(a,uint32(aE))
aG=1
a9= *_i32(a,uint32(b)+8)
*_i32(a,uint32(e+916))=a8^(0-s&aG)&-1727483681^int32(uint32(a9&2147483646|s&-2147483648)>>(uint(aG)%32))
goto h
s:d=h-896
ah= -396
ai=l
A:a0= *_i32(a,uint32(d))
aj=d+912
L= *_i32(a,uint32(aj))
ak=2147483646
al= -2147483648
n=1
am=0
an= -1727483681
*_i32(a,uint32(d+908))=a0^int32(uint32(L&ak|ai&al)>>(uint(n)%32))^(am-L&n)&an
a1= *_i32(a,uint32(d+4))
o= *_i32(a,uint32(d+916))
*_i32(a,uint32(aj))=a1^int32(uint32(o&ak|L&al)>>(uint(n)%32))^(am-o&n)&an
ao=d+8
ap=ah+2
if ap!=0{d=ao
ah=ap
ai=o
goto A
}
a2= *_i32(a,uint32(ao))
aq= *_i32(a,uint32(b)+8)
ar=1
*_i32(a,uint32(d+916))=a2^int32(uint32(aq&2147483646|o&-2147483648)>>(uint(ar)%32))^(0-aq&ar)&-1727483681
goto h
y:a5= *_i32(a,uint32(i+1600))
aw=1
ax= *_i32(a,uint32(i+16))
*_i32(a,uint32(av))=a5^(0-q&aw)&-1727483681^int32(uint32(ax&2147483646|q&-2147483648)>>(uint(aw)%32))
p=p+8
O=ax
goto x
}
func Fn6439(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,H,b,q,I,l,J,K,r,s,L,t,n,N,u,O int32
var P,v,w,Q,f,o,x,y,z,R,g,h,i,j,S,T int32
var c,A,B,U,V,W,X,Y,Z,aa,ab,C,ac,ad,k,D int32
var E,d,ae,af,ag,ah,F,ai,aj,ak,G,al,am,p int32
var an,ao,ap int64
e=0
H=m.G0
b=H-32
m.G0=b
*_i32(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=0
q= *_i32(a,uint32(l0)+28)
if uint32(q-5)<=4294967293{goto h
}
l=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==6{goto i
}
r=1
s=Fn11520(m,l,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if s!=0{t=s
goto e
}
g=l
h=9
i=r
j=4
c:Fn11503(m,h,i,0,j,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
p= -1
f:m.G0=b+32
return p
d:A= *_i32(a,uint32(f)+24)
if A==0{goto j
}
V=Fn37997(m,l2)
a=m.M
Fn6483(m,b+16,A+base.B2i32(c!=0)+4,l2,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn6526(m,b+16,t,l1,l5)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
ao= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,ao)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if c!=0{goto k
}
l:Fn6484(m,b+16,9221794,6)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ap=int64(*_u32(a,uint32(f)+24))
Fn6521(m,b+16,ap)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
C= *_i32(a,uint32(f)+20)
if C!=0{goto m
}
n:al= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l3))=al
am= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l4))=am
p=0
goto f
o:T= *_i32(a,uint32(o))
c=T
goto d
h:Fn11502(m,3,4)
a=m.M
I=m.ExcPending
if I==0{g=e
h=1
i=e
j=0
goto c
}
a:return 0
e:n=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==4{goto p
}
u=2
O=Fn11526(m,n,b+8,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto g
}
g=n
h=9
i=u
j=0
goto c
i:K= *_i32(a,uint32(l))
t=K
goto e
g:v=l0+80
w=9
Q=int32(*_u8(a,uint32(l0)+88))
if Q!=7{goto q
}
f= *_i32(a,uint32(v))
if q==3{c=e
goto d
}
o=l0+96
x=int32(*_u8(a,uint32(l0)+104))
if x==6{goto o
}
if x==1{c=e
goto d
}
y=4
z=Fn11520(m,o,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if z!=0{c=z
goto d
}
g=o
h=w
i=y
j=5
goto c
p:an= *_i64(a,uint32(n))
*_i64(a,uint32(b)+8)=an
goto g
q:g=v
h=w
i=3
j=6
goto c
j:B=0
Fn10898(m,B,2,9014891,B)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
p= -1
goto f
k:Fn6524(m,b+16,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto l
m:ac= *_i32(a,uint32(f)+8)
ad= *_i32(a,uint32(f)+16)
k=ad
D=C
r:E=int32(*_u8(a,uint32(k+8)))
if E!=6{goto s
}
aj= *_i32(a,uint32(k))
Fn6524(m,b+16,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:G=D-1
if G!=0{k=k+(32-ac<<2&16)
D=G
goto r
}
goto n
s:if E==0{goto b
}
d=Fn13655(m,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn6524(m,b+16,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if d==0{goto b
}
ag=int32(*_u8(a,uint32(d)+4))
if ag&64!=0{goto b
}
ah= *_i32(a,uint32(d))
F=ah-1
*_i32(a,uint32(d))=F
if F!=0{goto b
}
Fn11415(m,d)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
goto b
}
func Fn6456(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,Z,b,f,r,aa,h,ab,ac,s,t,ad,u,v,i,w int32
var x,y,ae,af,d,j,z,A,B,ag,ah,e,k,ai,C,aj int32
var ak,D,E,F,G,al,H,I,J,K,L,l,n,o,N,O int32
var P,Q,am,g,R,S,T,p,U,V,W,X,an,ao,ap,aq int32
var ar,as,at,au,av,q int32
var aw,Y,ax,ay int64
c=0
Z=m.G0
b=Z-32
m.G0=b
*_i32(a,uint32(b)+24)=c
*_i64(a,uint32(b)+16)=0
*_i64(a,uint32(b)+8)= -1
f= *_i32(a,uint32(l0)+28)
if uint32(f-5)<=4294967291{goto m
}
h=l0+48
ab=int32(*_u8(a,uint32(l0)+56))
if ab==6{goto n
}
s=1
t=Fn11520(m,h,s)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if t!=0{u=t
goto c
}
l=h
n=s
o=4
d:N=9
O=l
P=o
Q=n
o:Fn11503(m,N,Q,0,P,O)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
q= -1
e:m.G0=b+32
return q
f:Fn6483(m,b+16,X+U,9241969,5)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn6524(m,b+16,u)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if T==0{goto p
}
q:if V==0{goto r
}
s:ax= *_i64(a,uint32(b)+8)
if 0<=ax{goto t
}
g:au= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l2))=au
av= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=av
q=0
goto e
h:R=0
if g!=0{goto u
}
S=1
v:T=base.B2i32(g==R)
p=g
U=R
V=v
W=c
X=S
goto f
m:r=1
Fn11502(m,r,4)
a=m.M
aa=m.ExcPending
if aa==0{N=r
O=c
P=c
Q=c
goto o
}
a:return 0
c:v=1
if f==v{g=c
goto h
}
i=l0- -64
w=int32(*_u8(a,uint32(l0)+72))
if w!=6{goto w
}
af= *_i32(a,uint32(i))
d=af
i:if uint32(f)<3{g=d
goto h
}
j=l0+80
z=int32(*_u8(a,uint32(l0)+88))
if z!=6{goto x
}
ah= *_i32(a,uint32(j))
e=ah
j:if f!=4{goto b
}
k=l0+96
ai=int32(*_u8(a,uint32(l0)+104))
if ai==4{goto y
}
C=4
aj=Fn11526(m,k,b+8,C)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto b
}
l=k
n=C
o=0
goto d
n:ac= *_i32(a,uint32(h))
u=ac
goto c
k:l=K
n=L
o=5
goto d
w:if w==1{d=c
goto i
}
x=2
y=Fn11520(m,i,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if y!=0{d=y
goto i
}
K=i
L=x
goto k
x:if z==1{e=c
goto j
}
A=3
B=Fn11520(m,j,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if B==0{K=j
L=A
goto k
}
e=B
goto j
b:if d!=0{goto z
}
D=e
A:if D==0{goto B
}
C:G=0
Fn10898(m,G,2,9473101,G)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
q= -1
goto e
y:aw= *_i64(a,uint32(k))
*_i64(a,uint32(b)+8)=aw
goto b
l:H=0
if 0<=Y{goto D
}
I=H
E:if d!=0{goto F
}
J=1
G:T=base.B2i32(d==H)
p=d
U=I
V=E
W=e
X=base.B2i32(e!=0)+J
goto f
z:D=0
goto A
B:E=base.B2i32(e==0)
Y= *_i64(a,uint32(b)+8)
if Y== -1{goto l
}
F=0
if base.B2i32(d==F)|E==F{goto l
}
goto C
D:I=2
goto E
F:J=2
goto G
u:S=2
goto v
p:ap= *_i32(a,uint32(p)+16)
Fn6525(m,b+16,p+20,ap,l1,l4)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto q
r:Fn6524(m,b+16,W)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto s
t:Fn6484(m,b+16,9187542,5)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
ay= *_i64(a,uint32(b)+8)
Fn6521(m,b+16,ay)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto g
goto g
}
func Fn7270(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,b,C,D,E,e,q,F,G,r,H,s,I,J,K,L int32
var t,c,N,O,P,Q,j,k,f,u,R,S,T,l,v,U int32
var g,V,W,w,X,Y,Z,aa,ab,ac,ad,x,d,ae,af,ag int32
var ah,n,o,h,y,ai,aj,ak,p,z,al,i,am,an,A,ao int32
var ap,aq,ar,as int32
_,_,_,_=P,aa,ag,ar
B=m.G0
b=B-16
m.G0=b
C= *_i32(a,uint32(l0)+28)
if C!=0{goto c
}
E= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(E-16))
if e==0{goto d
}
s= *_i32(a,uint32(e))
if s!=0{goto e
}
f: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
b:m.G0=b+16
return
c:Fn11501(m)
a=m.M
D=m.ExcPending
if D==0{goto b
}
a:return
d:q= *(*int32)(unsafe.Add(a,_consts[1]))
if q!=0{goto g
}
h:r=0
Fn13876(m,r,8521472,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
g:F= *_i32(a,uint32(q)+16)
G= *(*int32)(unsafe.Add(a,_consts[16]))
if F==G{goto b
}
goto h
i:J=Fn13254(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=J
L= *_i32(a,uint32(e))
t= *_i32(a,uint32(L)+36)
c= *_i32(a,uint32(t))
if c!=0{goto j
}
x=t
k:d= *_i32(a,uint32(x)+4)
if d==0{goto b
}
ae= *_i32(a,uint32(d)+12)
af= *(*int32)(unsafe.Add(a,_consts[17]))
ag=Fn11547(m,b,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
n= *_i32(a,uint32(b))
*_i32(a,uint32(n-8))=1
*_i32(a,uint32(n-16))=d
*_i32(a,uint32(n-12))=ae
o= *_i32(a,uint32(b))
h= *_i32(a,uint32(d)+8)
*_i32(a,uint32(o)+32)=h
y=6
ai=int32(*_u8(a,uint32(h)+4))
if ai&64==0{goto l
}
p=o
z=y
m: *_i32(a,uint32(o)+40)=z
al= *_i32(a,uint32(d)+12)
i= *_i32(a,uint32(al)+4)
*_i32(a,uint32(p)+48)=i
am=int32(*_u8(a,uint32(i)+4))
if am&64!=0{goto n
}
an= *_i32(a,uint32(i))
*_i32(a,uint32(i))=an+1
A=262
o: *_i32(a,uint32(p)+56)=A
ao= *_i32(a,uint32(l1))
ap= *(*int32)(unsafe.Add(a,_consts[18]))
aq= *_i32(a,uint32(ap)+352)
ar=Fn13286(m,ao,aq,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
e:I= *_i32(a,uint32(s)+36)
if I!=0{goto i
}
goto f
j:N= *_i32(a,uint32(c)+12)
O= *(*int32)(unsafe.Add(a,_consts[17]))
P=Fn11547(m,b,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j= *_i32(a,uint32(b))
*_i32(a,uint32(j-8))=1
*_i32(a,uint32(j-16))=c
*_i32(a,uint32(j-12))=N
k= *_i32(a,uint32(b))
f= *_i32(a,uint32(c)+8)
*_i32(a,uint32(k)+32)=f
u=6
R=int32(*_u8(a,uint32(f)+4))
if R&64==0{goto p
}
l=k
v=u
q: *_i32(a,uint32(k)+40)=v
U= *_i32(a,uint32(c)+12)
g= *_i32(a,uint32(U)+4)
*_i32(a,uint32(l)+48)=g
V=int32(*_u8(a,uint32(g)+4))
if V&64!=0{goto r
}
W= *_i32(a,uint32(g))
*_i32(a,uint32(g))=W+1
w=262
s: *_i32(a,uint32(l)+56)=w
X= *_i32(a,uint32(l1))
Y= *(*int32)(unsafe.Add(a,_consts[18]))
Z= *_i32(a,uint32(Y)+348)
aa=Fn13286(m,X,Z,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(e))
ad= *_i32(a,uint32(ac)+36)
x=ad
goto k
p:S= *_i32(a,uint32(f))
*_i32(a,uint32(f))=S+1
T= *_i32(a,uint32(b))
l=T
v=262
goto q
r:w=u
goto s
l:aj= *_i32(a,uint32(h))
*_i32(a,uint32(h))=aj+1
ak= *_i32(a,uint32(b))
p=ak
z=262
goto m
n:A=y
goto o
}
func Fn7291(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,G,H,e,o,I,J,p,K,L,N,q,O,r int32
var P,s,Q,t,R,h,u,i,S,j,T,U,v,V,k,w int32
var x,W,y,X,c,d,Y,Z,aa,g,ab,ac,f,ad,z,A int32
var B,C,ae,af,l,n,ag,D int32
_=T
E=m.G0
b=E-80
m.G0=b
*_i64(a,uint32(b)+72)=0
F= *_i32(a,uint32(l0)+28)
if F!=0{goto e
}
H= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(H-16))
if e==0{goto f
}
L= *_i32(a,uint32(e))
*_i32(a,uint32(b)+64)=L
Fn13747(m,b+72,9604739,b- -64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q= *_i32(a,uint32(e)+4)
if q!=0{goto g
}
h:r= *_i32(a,uint32(e)+16)
if r!=0{goto i
}
j:s= *_i32(a,uint32(e)+8)
if s!=0{goto k
}
l:t= *_i32(a,uint32(e)+12)
if t!=0{goto m
}
n:h= *_i32(a,uint32(b)+72)
if h==0{goto o
}
u= *_i32(a,uint32(h)+16)
i=u+2
S= *_i32(a,uint32(b)+76)
if uint32(i)<uint32(S){k=i
w=h
x=u
goto p
}
j=i
q:T=Fn13743(m,b+72,j,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
v= *_i32(a,uint32(b)+72)
V= *_i32(a,uint32(v)+16)
k=j
w=v
x=V
p:W=2653
*_u16(a,uint32(w+x)+20)=uint16(W)
y= *_i32(a,uint32(b)+72)
X=0
*_u8(a,uint32(y+k)+20)=uint8(X)
*_i32(a,uint32(y)+16)=k
c= *_i32(a,uint32(b)+72)
d= *_i32(a,uint32(c)+16)
Y= *_i32(a,uint32(b)+76)
if uint32(Y)<=uint32(d){goto r
}
Z=int32(*_u8(a,uint32(c)+4))
if Z&64!=0{goto c
}
aa= *_i32(a,uint32(c))
if aa!=1{goto c
}
g=Fn11467(m,c,1,d,24)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=d
ac= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=ac& -513
l=g
d: *_i32(a,uint32(b)+76)=d
n=l
s: *_i32(a,uint32(l1))=n
ag= *_i32(a,uint32(n)+4)
if ag&64!=0{goto t
}
D=262
u: *_i32(a,uint32(l1)+8)=D
b:m.G0=b+80
return
e:Fn11501(m)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
f:o= *(*int32)(unsafe.Add(a,_consts[1]))
if o!=0{goto v
}
w:p=0
Fn13876(m,p,8521472,p)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
v:I= *_i32(a,uint32(o)+16)
J= *(*int32)(unsafe.Add(a,_consts[16]))
if I==J{goto b
}
goto w
g: *_i32(a,uint32(b)+48)=q
Fn13747(m,b+72,9604756,b+48)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
i: *_i32(a,uint32(b)+32)=r
Fn13747(m,b+72,9604756,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto j
k: *_i32(a,uint32(b)+16)=s
Fn13747(m,b+72,9604723,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto l
m: *_i32(a,uint32(b))=t
Fn13747(m,b+72,9609482,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto n
o:j=2
goto q
r:n=c
goto s
c:f=Fn11462(m,(d+28)&-8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(f)+16)=d
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
z= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(z){goto x
}
A=z
y:B=A+1
if B!=0{goto z
}
A:ae=int32(*_u8(a,uint32(c)+4))
if ae&64!=0{l=f
goto d
}
af= *_i32(a,uint32(c))
*_i32(a,uint32(c))=af-1
l=f
goto d
x:A=d
goto y
z:C=20
base.MemoryCopy(m,f+C,c+C,B)
goto A
t:D=6
goto u
}
func Fn8297(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var E,F,G,p,q,r,H,d,I,J,K,L,N,s,O,P int32
var b,h,j,k,t,u,i,Q,v,R,S,T,w,U,V,e int32
var x,y,W,X,Y,z,l,f,g,n,Z,A,aa,B,ab,C int32
var c,o,D,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as int64
var at,au int64
E=m.G0
F=m.G4
if E-F<65536{goto e
}
G=m.G0
m.G0=G-32
p= *_i32(a,uint32(l0)+16)
if p==0{o= -1
goto b
}
q=1
r=int32(uint32(p-q)>>(uint(q)%32))
H= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=H|2
if l1!=0{goto f
}
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(l0)+8)
m.T0[K].(func(*base.Module,int32))(m,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c:N= *_i32(a,uint32(l0)+16)
s=N-1
*_i32(a,uint32(l0)+16)=s
O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(l0)+28)
b=O+P*s
if r==0{goto g
}
h=0
h:j= *_i32(a,uint32(l0)+28)
k= *_i32(a,uint32(l0))
t=1
u=h<<(uint(t)%32)
i=u|t
Q= *_i32(a,uint32(l0)+16)
if i!=Q{goto i
}
e=i
x=j
y=k
j:W= *_i32(a,uint32(l0)+12)
X=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,b,y+e*x,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if 0<=X{goto k
}
z= *_i32(a,uint32(l0))
l= *_i32(a,uint32(l0)+28)
f=z+l*e
g=z+l*h
if l==32{goto l
}
an= *_i64(a,uint32(f)+8)
*_i64(a,uint32(g)+8)=an
ao= *_i64(a,uint32(f))
*_i64(a,uint32(g))=ao
m:if uint32(e)<uint32(r){h=e
goto h
}
n=e
d:Z= *_i32(a,uint32(l0)+20)
A=Z& -3
*_i32(a,uint32(l0)+20)=A
aa= *(*int32)(unsafe.Add(a,_consts[1]))
if aa!=0{goto n
}
o:B=0
ab= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l0)+28)
c=ab+C*n
if c==b{o=B
goto b
}
if C==32{goto p
}
at= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=at
au= *_i64(a,uint32(b))
*_i64(a,uint32(c))=au
o=B
b:D=o
q:ac=m.G0
m.G0=ac+32
return D
e:base.Wasm_trap_unreachable()
for{}
f:d= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l0)+28)
if I!=32{ah= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l1)+8)=ah
ai= *_i64(a,uint32(d))
*_i64(a,uint32(l1))=ai
goto c
}
ad= *_i64(a,uint32(d)+24)
*_i64(a,uint32(l1)+24)=ad
ae= *_i64(a,uint32(d)+16)
*_i64(a,uint32(l1)+16)=ae
af= *_i64(a,uint32(d)+8)
*_i64(a,uint32(l1)+8)=af
ag= *_i64(a,uint32(d))
*_i64(a,uint32(l1))=ag
goto c
a:return 0
g:n=0
goto d
i:v=u+2
R= *_i32(a,uint32(l0)+12)
S=m.T0[R].(func(*base.Module,int32,int32,int32)int32)(m,k+j*v,k+i*j,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<S{goto r
}
w=i
s:U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(l0)+28)
e=w
x=V
y=U
goto j
r:w=v
goto s
k:n=h
goto d
l:aj= *_i64(a,uint32(f)+24)
*_i64(a,uint32(g)+24)=aj
ak= *_i64(a,uint32(f)+16)
*_i64(a,uint32(g)+16)=ak
al= *_i64(a,uint32(f)+8)
*_i64(a,uint32(g)+8)=al
am= *_i64(a,uint32(f))
*_i64(a,uint32(g))=am
goto m
n: *_i32(a,uint32(l0)+20)=A|1
goto o
p:ap= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+24)=ap
aq= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+16)=aq
ar= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c)+8)=ar
as= *_i64(a,uint32(b))
*_i64(a,uint32(c))=as
D=0
goto q
}
func Fn8434(m*base.Module,l0 int32,l1 int32){a:=m.M
var D,E,F,G,H,b,I,p,J,e,K,c,q,L,N,O int32
var d,i,P,Q,R,S,T,r,U,V,f,W,j,X,s,Y int32
var k,t,Z,u,aa,ab,ac,v,ad,g,ae,w,af,x,l,ag int32
var ah,ai,aj,ak,y,al,am,h,an,n,ao,z,ap,o,A,aq int32
var B,ar,as,at,C,au int32
var av,aw,ax int64
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+28)
if G!=0{goto h
}
b= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(b-56))
if I== -1{goto i
}
e=b-128
Fn8376(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=b-104
q= *_i32(a,uint32(c))
L= *_i32(a,uint32(q)+64)
N= *_i32(a,uint32(L)+16)
m.T0[N].(func(*base.Module,int32))(m,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=b+ -64
av= *_i64(a,uint32(d))
*_i64(a,uint32(d))=av+1
i= *_i32(a,uint32(c))
if i==0{goto d
}
P= *_i32(a,uint32(i)+64)
Q= *_i32(a,uint32(P)+4)
R=m.T0[Q].(func(*base.Module,int32)int32)(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto d
}
Fn8376(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
r= *_i32(a,uint32(c))
U= *_i32(a,uint32(r)+64)
V= *_i32(a,uint32(U)+8)
f=m.T0[V].(func(*base.Module,int32)int32)(m,r)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if f==0{goto e
}
j= *_i32(a,uint32(f))
X= *_i32(a,uint32(f)+4)
s= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b-88))=s
*_i32(a,uint32(b-92))=X
*_i32(a,uint32(b-96))=j
if s&65280==0{goto e
}
Y= *_i32(a,uint32(j))
*_i32(a,uint32(j))=Y+1
e:k=b-80
t= *_i32(a,uint32(c))
Z= *_i32(a,uint32(t)+64)
u= *_i32(a,uint32(Z)+12)
if u!=0{goto j
}
aw= *_i64(a,uint32(d))
*_i64(a,uint32(k))=aw
v=4
k: *_i32(a,uint32(b-72))=v
c:au=m.G0
m.G0=au+32
return
g:base.Wasm_trap_unreachable()
for{}
h:Fn11501(m)
a=m.M
H=m.ExcPending
if H==0{goto c
}
a:return
i:p=0
Fn13876(m,p,9057933,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
b:goto c
d:Fn8376(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i64(a,uint32(d))=0
g= *_i32(a,uint32(c))
if g==0{goto b
}
ae= *_i32(a,uint32(g)+64)
w= *_i32(a,uint32(ae)+20)
if w!=0{goto l
}
l=g
m:ag= *_i32(a,uint32(l)+64)
ah= *_i32(a,uint32(ag)+4)
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto b
}
Fn8376(m,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
y= *_i32(a,uint32(c))
al= *_i32(a,uint32(y)+64)
am= *_i32(a,uint32(al)+8)
h=m.T0[am].(func(*base.Module,int32)int32)(m,y)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if h==0{goto f
}
n= *_i32(a,uint32(h))
ao= *_i32(a,uint32(h)+4)
z= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b-88))=z
*_i32(a,uint32(b-92))=ao
*_i32(a,uint32(b-96))=n
if z&65280==0{goto f
}
ap= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ap+1
f:o=b-80
A= *_i32(a,uint32(c))
aq= *_i32(a,uint32(A)+64)
B= *_i32(a,uint32(aq)+12)
if B!=0{goto n
}
ax= *_i64(a,uint32(d))
*_i64(a,uint32(o))=ax
C=4
o: *_i32(a,uint32(b-72))=C
goto b
j:m.T0[u].(func(*base.Module,int32,int32))(m,t,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[1]))
if ab==0{goto b
}
Fn13803(m,k)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
v=0
goto k
l:m.T0[w].(func(*base.Module,int32))(m,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
x= *_i32(a,uint32(c))
if x==0{goto b
}
l=x
goto m
n:m.T0[B].(func(*base.Module,int32,int32))(m,A,o)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[1]))
if as==0{goto b
}
Fn13803(m,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
C=0
goto o
}
func Fn8615(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,aY,b,Z,aZ,aa,a0,ab,a1,ac,ad,ae,af,a2,a3,a4 int32
var z,ag,a5,a6,g,ah,ai,aj,a7,ak,h,i,al,a8,a9,am int32
var ba,an,bb,ao,ap,o,bc,aq,A,j,bd,be,bf,d,c,B int32
var p,bg,C,D,k,ar,E,as,at,au,F,bh,av,aw,ax,bi int32
var e,ay,bj,bk,az,bl,aA,bm,aB,aC,q,bn,aD,G,H,I int32
var bo,aE,J,aF,r,s,aG,bp,bq,aH,K,aI,L,N,t,aJ int32
var l,O,u,br,P,Q,n,aK,R,aL,aM,aN,S,bs,aO,aP int32
var aQ,bt,f,bu,bv,bw,bx,aR,by,aS int32
var v,bz,bA,bB,bC,aT,T,aU,U,w,x,bD,bE,aV,bF,bG int64
var V,bH,aW,W,aX,X,y,bI,bJ int64
_,_,_,_=be,bu,bw,bF
Y=0
aY=m.G0
b=aY-32
m.G0=b
Z=1
aZ= *_i32(a,uint32(l0)+28)
if aZ!=Z{goto q
}
ab=l0+48
a1=int32(*_u8(a,uint32(l0)+56))
if a1==7{goto r
}
ac=1
ad=ab
ae=9
af=6
s:Fn11503(m,ae,ac,0,af,ad)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
j:m.G0=b+32
return
r:a3=Fn13254(m)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=a3
z= *_i32(a,uint32(ab))
ag= *_i32(a,uint32(z)+20)
if ag==0{goto j
}
a5= *_i32(a,uint32(z)+8)
a6= *_i32(a,uint32(z)+16)
g=a6
ah=ag
t:ai=int32(*_u8(a,uint32(g+8)))
switch ai{case 0:goto b
default:ak=ai
h=g
case 10:goto u
}
v:switch ak&255-4{case 0:goto w
default:case 2:goto x
}
aR=0
Fn10898(m,aR,2,9053480,aR)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
b:aS=ah-1
if aS!=0{g=g+(32-a5<<2&16)
ah=aS
goto t
}
goto j
q:aa=1
Fn11502(m,aa,aa)
a=m.M
a0=m.ExcPending
if a0==0{ac=Y
ad=Y
ae=Z
af=0
goto s
}
a:return
u:aj= *_i32(a,uint32(g))
a7=int32(*_u8(a,uint32(aj)+16))
ak=a7
h=aj+8
goto v
x:d= *_i32(a,uint32(l1))
c= *_i32(a,uint32(h))
B=int32(*_i8(a,uint32(c)+20))
if 57<B{goto e
}
p= *_i32(a,uint32(c)+16)
if B<=47{goto y
}
z:C=c+20
D=b+8
k=0
ar=int32(*_u8(a,uint32(C)))
E=base.B2i32(ar==45)
as=C+E
aT=int64(*_i8(a,uint32(as)))
if base.B2i32(1<uint32(p))&base.B2i32(aT==48)!=0{e=k
goto c
}
if 19<p-E{e=k
goto c
}
T=aT-48
*_i64(a,uint32(D))=T
if ar==45{goto A
}
at=1
B:if p!=at{goto C
}
w=T
D:bi=int32(*_u8(a,uint32(C)))
if bi==45{goto E
}
if w<0{e=k
goto c
}
F:e=1
c:if e==0{goto e
}
x= *_i64(a,uint32(b)+8)
ay=0
bj=int32(*_u8(a,uint32(d)+8))
if bj&4!=0{goto G
}
aA= *_i32(a,uint32(d)+16)
bm= *_i32(a,uint32(d)+12)
aB= *_i32(a,uint32(aA+(bm|base.I32_wrap_i64(x))<<2))
if aB== -1{G=ay
goto g
}
aC=aB
H:q=aC+aA
bE= *_i64(a,uint32(q)+16)
if bE!=x{goto k
}
bn= *_i32(a,uint32(q)+24)
if bn!=0{goto k
}
H=q
l:t=H
I:if t==0{goto J
}
bJ= *_i64(a,uint32(t))
*_i64(a,uint32(t))=bJ+1
goto b
w:i= *_i32(a,uint32(l1))
v= *_i64(a,uint32(h))
al=0
a8=int32(*_u8(a,uint32(i)+8))
if a8&4!=0{goto K
}
an= *_i32(a,uint32(i)+16)
bb= *_i32(a,uint32(i)+12)
ao= *_i32(a,uint32(an+(bb|base.I32_wrap_i64(v))<<2))
if ao== -1{A=al
goto h
}
ap=ao
L:o=ap+an
bA= *_i64(a,uint32(o)+16)
if bA!=v{goto m
}
bc= *_i32(a,uint32(o)+24)
if bc!=0{goto m
}
j=o
n:if j==0{goto M
}
bC= *_i64(a,uint32(j))
*_i64(a,uint32(j))=bC+1
goto b
h:j=A
goto n
K:bz=int64(*_u32(a,uint32(i)+20))
if uint64(v)<uint64(bz){goto N
}
O:j=0
goto n
N:a9= *_i32(a,uint32(i)+16)
am=a9+base.I32_wrap_i64(v)<<4
ba=int32(*_u8(a,uint32(am)+8))
if ba!=0{A=am
goto h
}
goto O
P:A=al
goto h
m:aq= *_i32(a,uint32(o)+12)
if aq!= -1{ap=aq
goto L
}
goto P
M: *_i32(a,uint32(b)+16)=4
*_i64(a,uint32(b)+8)=1
bd= *_i32(a,uint32(l1))
bB= *_i64(a,uint32(h))
be=Fn13300(m,bd,bB,b+8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto b
e:aV= *_i64(a,uint32(c)+8)
if aV==0{goto Q
}
V=aV
R:I= *_i32(a,uint32(d)+16)
bo= *_i32(a,uint32(d)+12)
aE= *_i32(a,uint32(I+(bo|base.I32_wrap_i64(V))<<2))
if aE== -1{goto S
}
J=aE+I
aF= *_i32(a,uint32(J)+24)
if aF==c{L=J
goto o
}
r=J
s=aF
T:bH= *_i64(a,uint32(r)+16)
if bH!=V{goto i
}
if s==0{goto i
}
aG= *_i32(a,uint32(s)+16)
bp= *_i32(a,uint32(c)+16)
if aG!=bp{goto i
}
bq=Fn37983(m,s+20,c+20,aG)
a=m.M
if bq==0{L=r
goto o
}
i:aH= *_i32(a,uint32(r)+12)
if aH== -1{goto U
}
K=aH+I
aI= *_i32(a,uint32(K)+24)
if aI!=c{r=K
s=aI
goto T
}
L=K
o:N=L
p:t=N
goto I
y:if B!=45{goto e
}
bg=int32(*_u8(a,uint32(c)+21))
if uint32((bg-58)&255)<246{goto e
}
goto z
A:at=2
goto B
C:au=E^ -1+p
aU=T
F=as+1
V:bh=int32(*_u8(a,uint32(F)))
av=bh-48
if 9<uint32(av&255){e=k
goto c
}
U=aU*10+base.I64_extend_i32_u(av)&255
*_i64(a,uint32(D))=U
aw=1
ax=au-aw
if ax!=0{au=ax
aU=U
F=F+aw
goto V
}
w=U
goto D
E:if w-1<0{e=k
goto c
}
*_i64(a,uint32(D))=0-w
goto F
g:H=G
goto l
G:bD=int64(*_u32(a,uint32(d)+20))
if uint64(x)<uint64(bD){goto W
}
X:H=0
goto l
W:bk= *_i32(a,uint32(d)+16)
az=bk+base.I32_wrap_i64(x)<<4
bl=int32(*_u8(a,uint32(az)+8))
if bl!=0{G=az
goto g
}
goto X
Y:G=ay
goto g
k:aD= *_i32(a,uint32(q)+12)
if aD!= -1{aC=aD
goto H
}
goto Y
Q:bF=Fn13772(m,c)
a=m.M
bG= *_i64(a,uint32(c)+8)
V=bG
goto R
S:N=0
goto p
U:N=0
goto p
J: *_i32(a,uint32(b)+16)=4
*_i64(a,uint32(b)+8)=1
aJ= *_i32(a,uint32(l1))
l= *_i32(a,uint32(h))
O=int32(*_i8(a,uint32(l)+20))
if 57<O{goto f
}
u= *_i32(a,uint32(l)+16)
if O<=47{goto Z
}
aa:P=l+20
Q=b+24
n=0
aK=int32(*_u8(a,uint32(P)))
R=base.B2i32(aK==45)
aL=P+R
aW=int64(*_i8(a,uint32(aL)))
if base.B2i32(1<uint32(u))&base.B2i32(aW==48)!=0{f=n
goto d
}
if 19<u-R{f=n
goto d
}
W=aW-48
*_i64(a,uint32(Q))=W
if aK==45{goto ab
}
aM=1
ac:if u!=aM{goto ad
}
y=W
ae:bt=int32(*_u8(a,uint32(P)))
if bt==45{goto af
}
if y<0{f=n
goto d
}
ag:f=1
d:if f==0{goto f
}
bI= *_i64(a,uint32(b)+24)
bu=Fn13300(m,aJ,bI,b+8)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
goto b
f:bw=Fn13285(m,aJ,l,b+8)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto b
Z:if O!=45{goto f
}
br=int32(*_u8(a,uint32(l)+21))
if uint32((br-58)&255)<246{goto f
}
goto aa
ab:aM=2
goto ac
ad:aN=R^ -1+u
aX=W
S=aL+1
ah:bs=int32(*_u8(a,uint32(S)))
aO=bs-48
if 9<uint32(aO&255){f=n
goto d
}
X=aX*10+base.I64_extend_i32_u(aO)&255
*_i64(a,uint32(Q))=X
aP=1
aQ=aN-aP
if aQ!=0{aN=aQ
aX=X
S=S+aP
goto ah
}
y=X
goto ae
af:if y-1<0{f=n
goto d
}
*_i64(a,uint32(Q))=0-y
goto ag
}
func Fn8711(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,S,T,U,f,n,v,V,q,W,X,w,x,Y,d,r int32
var Z,y,aa,ab,o,z,A,B,ac,C,p,ad,ae,g,D,s int32
var E,F,G,af,i,j,k,H,I,J,K,ag,ah,e,b,l int32
var ai,t,L,aj,ak,al,N,O,u,am,an,ao,ap,aq,ar,as int32
var P,at,au,h,Q,R int32
var av int64
_=aq
c=0
S=m.G0
T=m.G4
if S-T<65536{goto i
}
U=m.G0
f=U-16
m.G0=f
*_i64(a,uint32(f)+8)=0
n= *_i32(a,uint32(l0)+28)
if uint32(n-5)<=4294967291{goto j
}
q=l0+48
W=int32(*_u8(a,uint32(l0)+56))
if W==6{goto k
}
w=1
x=Fn11520(m,q,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if x!=0{d=x
goto g
}
i=q
j=w
k=4
d:H=9
I=i
J=k
K=j
l:Fn11503(m,H,K,0,J,I)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
m:m.G0=f+16
return
i:base.Wasm_trap_unreachable()
for{}
b:l= -1
ai= *_i32(a,uint32(f)+8)
switch ai-1{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
default:}
Fn10894(m,d+20,5)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
e:h=0
c:Q=h
r:if Q!=0{goto s
}
R=3
t: *_i32(a,uint32(l1)+8)=R
goto m
u:ah= *_i32(a,uint32(s))
e=ah
b=g
goto b
j:v=1
Fn11502(m,v,4)
a=m.M
V=m.ExcPending
if V==0{H=v
I=c
J=0
K=c
goto l
}
a:return
g:if n==1{e=c
b=c
goto b
}
r=l0- -64
Z=int32(*_u8(a,uint32(l0)+72))
if Z==4{goto v
}
y=2
aa=Fn11526(m,r,f+8,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto h
}
i=r
j=y
k=0
goto d
k:X= *_i32(a,uint32(q))
d=X
goto g
h:if uint32(n)<3{e=c
b=c
goto b
}
o=l0+80
z=int32(*_u8(a,uint32(l0)+88))
if z!=6{goto w
}
C= *_i32(a,uint32(o))
if C==0{g=c
goto f
}
p=C
x:ad= *_i32(a,uint32(p)+16)
ae=Fn37997(m,p+20)
a=m.M
if ad==ae{g=p
goto f
}
i=o
j=3
k=17
goto d
v:av= *_i64(a,uint32(r))
*_i64(a,uint32(f)+8)=av
goto h
f:D=0
if n!=4{e=D
b=g
goto b
}
s=l0+96
E=int32(*_u8(a,uint32(l0)+104))
if E==6{goto u
}
if E==1{e=D
b=g
goto b
}
F=4
G=Fn11520(m,s,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if G!=0{e=G
b=g
goto b
}
i=s
j=F
k=5
goto d
w:if z==1{g=c
goto f
}
A=3
B=Fn11520(m,o,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if B!=0{p=B
goto x
}
i=o
j=A
k=17
goto d
q:P= *(*int32)(unsafe.Add(a,_consts[19]))
if P==0{h=l
goto c
}
m.T0[P].(func(*base.Module,int32,int32))(m,d+20,-1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto e
p:if b!=0{goto y
}
N=0
z:O=0
u=Fn11241(m,N,9154951,8,O,O)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if u==0{h=l
goto c
}
an= *_i32(a,uint32(d)+16)
ao=Fn11217(m,u,d+20,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn11207(m,u,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(d)+16)
if ao==as{goto e
}
h=l
goto c
o:Fn13880(m,8855363,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Q= -1
goto r
n:if b==0{h=l
goto c
}
t=20
if e!=0{goto A
}
L=0
B:aj=Fn9081(m,b+t,8965186,d+t,L,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto e
}
h=l
goto c
A:L=e+t
goto B
y:N=b+20
goto z
s:R=2
goto t
}
func Fn9258(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,ae,o,C,D,af,u,ag,ah,E,F,ai,b,v,aj,G int32
var H,ak,I,J,K,L,N,O,al,P,w,f,Q,R,i,j int32
var g,S,am,p,T,an,U,V,ao,q,W,ap,aq,X,Y,r int32
var x,y,s,k,Z,z,aa,ab,t,A,c,d,e,h,ar,as int32
var at,au,l,av,ac,aw,n,ax,ad int32
B=0
ae=m.G0
o=ae-256
m.G0=o
C= *_i32(a,uint32(l0)+28)
if uint32(C-3)<=4294967293{goto h
}
u=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto i
}
E=1
F=Fn11520(m,u,E)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if F==0{I=u
J=E
goto j
}
b=F
k:if C==1{goto e
}
v=l0- -64
aj=int32(*_u8(a,uint32(l0)+72))
if aj==6{goto l
}
G=2
H=Fn11520(m,v,G)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if H!=0{w=H
goto f
}
I=v
J=G
j:K=9
L=I
N=J
O=4
m:Fn11503(m,K,N,0,O,L)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
n:m.G0=o+256
return
a:h=d-c
ar= *_i32(a,uint32(e))
if h==ar{goto o
}
if c==d{goto p
}
l=Fn11462(m,(h+28)&-8)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
*_i32(a,uint32(l)+16)=h
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
ac=l+20
if h!=0{goto q
}
r:aw=0
*_u8(a,uint32(h+ac))=uint8(aw)
n=l
c: *_i32(a,uint32(l1))=n
ax= *_i32(a,uint32(n)+4)
if ax&64!=0{goto s
}
ad=262
t: *_i32(a,uint32(l1)+8)=ad
goto n
d:c=t
d=t
e=A
goto a
e:r=b+16
x=b+20
y= *_i32(a,uint32(b)+16)
s=x+y
if y==0{c=x
d=s
e=r
goto a
}
k=x
Z=y
u:z=int32(*_u8(a,uint32(k)))
if 32<uint32(z){c=k
d=s
e=r
goto a
}
if z&59==9{goto g
}
switch z{case 0,10,11,12,32:goto g
default:c=k
d=s
e=r
goto a
}
f:f=b+16
Q=20
R=w+Q
i=b+Q
j= *_i32(a,uint32(b)+16)
g=i+j
S= *_i32(a,uint32(w)+16)
if S==1{goto v
}
Fn9251(m,R,S,o)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if j==0{c=i
d=g
e=f
goto a
}
q=i
W=j
w:ap=int32(*_u8(a,uint32(q)))
aq=int32(*_u8(a,uint32(o+ap)))
if aq==0{c=q
d=g
e=f
goto a
}
X=1
Y=W-X
if Y!=0{q=q+X
W=Y
goto w
}
t=g
A=f
goto d
l:P= *_i32(a,uint32(v))
if P==0{goto e
}
w=P
goto f
h:D=1
Fn11502(m,D,2)
a=m.M
af=m.ExcPending
if af==0{K=D
L=B
N=B
O=0
goto m
}
b:return
i:ah= *_i32(a,uint32(u))
b=ah
goto k
v:if j==0{c=i
d=g
e=f
goto a
}
am=int32(*_u8(a,uint32(R)))
p=i
T=j
x:an=int32(*_u8(a,uint32(p)))
if an!=am{c=p
d=g
e=f
goto a
}
U=1
V=T-U
if V!=0{p=p+U
T=V
goto x
}
t=g
A=f
goto d
y:t=s
A=r
goto d
g:aa=1
ab=Z-aa
if ab!=0{k=k+aa
Z=ab
goto u
}
goto y
o:as=int32(*_u8(a,uint32(b)+4))
if as&64!=0{n=b
goto c
}
at= *_i32(a,uint32(b))
*_i32(a,uint32(b))=at+1
n=b
goto c
p:au= *(*int32)(unsafe.Add(a,_consts[20]))
n=au
goto c
q:base.MemoryCopy(m,ac,c,h)
goto r
s:ad=6
goto t
}
func Fn9291(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,aO,g,U,aP,w,aQ,aR,V,W,aS,r,x,aT,aU,X int32
var Y,aV,l,y,aW,Z,aX,aY,aa,ab,n,aZ,ac,o,z,s int32
var h,b,a0,a1,ad,A,ae,af,ag,a2,ah,a3,B,p,a4,C int32
var D,E,ai,aj,ak,F,al,G,am,H,a5,c,an,d,I,e int32
var ao,ap,aq,i,J,t,a6,j,ar,a7,a8,as,a9,at,K,L int32
var N,O,au,ba,P,av,Q,f,q,bb,bc,aw,ax,bd,be,ay int32
var k,R,S,az,aA,aB,aC,aD,aE,aF,aG,aH,bf int32
var aI,aJ,bg,u,aK,aL,aM,T,aN int64
v=0
aI=0
aO=m.G0
g=aO-16
m.G0=g
*_i64(a,uint32(g)+8)=aI
U= *_i32(a,uint32(l0)+28)
if U&-2!=2{goto j
}
w=l0+48
aQ=int32(*_u8(a,uint32(l0)+56))
if aQ==6{goto k
}
V=1
W=Fn11520(m,w,V)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if W==0{az=w
aA=V
goto f
}
r=W
l:x=l0- -64
aT=int32(*_u8(a,uint32(l0)+72))
if aT==6{goto m
}
X=2
Y=Fn11520(m,x,X)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if Y==0{az=x
aA=X
goto f
}
l=Y
n:if U==2{goto o
}
y=l0+80
aW=int32(*_u8(a,uint32(l0)+88))
if aW==4{goto p
}
Z=3
aX=Fn11526(m,y,g+8,Z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if aX==0{aB=y
aC=Z
aD=0
goto g
}
bg= *_i64(a,uint32(g)+8)
u=bg
q:if u<0{goto r
}
aK=u
s:aa= *_i32(a,uint32(r)+16)
n=aa
T=aK
aN=base.I64_extend_i32_u(aa)
t:if uint64(T)<=uint64(aN){goto u
}
v:Fn11511(m,3,9526658,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
d:m.G0=g+16
return
h:Fn11503(m,aH,aF,0,aG,aE)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
goto d
j:Fn11502(m,2,3)
a=m.M
aP=m.ExcPending
if aP==0{aE=v
aF=v
aG=v
aH=1
goto h
}
a:return
g:aE=aB
aF=aC
aG=aD
aH=9
goto h
f:aB=az
aC=aA
aD=4
goto g
k:aR= *_i32(a,uint32(w))
r=aR
goto l
m:aU= *_i32(a,uint32(x))
l=aU
goto n
u:ac=20
o=l+ac
z=r+ac
s=base.I32_wrap_i64(T)
h=z+s
b= *_i32(a,uint32(l)+16)
switch b{case 0:S=h
goto e
case 1:goto w
default:}
ad=n-s
if uint32(ad)<uint32(b){goto c
}
A=n+z
if base.B2i32(8<uint32(b))&base.B2i32(1024<=uint32(ad))==0{goto x
}
H=0
a5=m.G0
c=a5-1024
m.G0=c
an=b-1
if uint32(A-h)<=uint32(an){goto y
}
d=b+1
I= -1024
z:e=c+I
*_i32(a,uint32(e+1052))=d
*_i32(a,uint32(e+1048))=d
*_i32(a,uint32(e+1044))=d
*_i32(a,uint32(e+1040))=d
*_i32(a,uint32(e+1036))=d
*_i32(a,uint32(e+1032))=d
*_i32(a,uint32(e+1028))=d
*_i32(a,uint32(e+1024))=d
ao=I+32
if ao!=0{I=ao
goto z
}
ap=3
aq=b&ap
if uint32(ap)<=uint32(an){goto A
}
L=H
B:N=b-L
O=o+L
au=aq
C:ba=int32(*_u8(a,uint32(O)))
*_i32(a,uint32(c+ba<<2))=N
P=1
av=au-P
if av!=0{N=N-P
O=O+P
au=av
goto C
}
D:Q=A-b
if uint32(Q)<uint32(h){goto E
}
f=h
F:q=0
G:bb=int32(*_u8(a,uint32(o+q)))
bc=int32(*_u8(a,uint32(f+q)))
if bb!=bc{goto H
}
aw=q+1
if b!=aw{q=aw
goto G
}
k=f
b:m.G0=c+1024
R=k
I:if R!=0{S=R
goto e
}
c: *_i32(a,uint32(l1)+8)=2
goto d
r:ab= *_i32(a,uint32(r)+16)
aL=base.I64_extend_i32_u(ab)
aM=u+aL
if aM<0{goto v
}
n=ab
T=aM
aN=aL
goto t
o:aK=aI
goto s
p:aJ= *_i64(a,uint32(y))
*_i64(a,uint32(g)+8)=aJ
u=aJ
goto q
e: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(S-z)
goto d
w:a0=int32(*_i8(a,uint32(o)))
a1=Fn37982(m,h,a0,n-s)
a=m.M
R=a1
goto I
x:if n-b<s{goto c
}
ae=b-2
af=A-b
ag=1
a2=int32(*_i8(a,uint32(l)+20))
ah=b-ag
a3=int32(*_u8(a,uint32(o+ah)))
B=h
J:p=Fn37982(m,B,a2,af+ag-B)
a=m.M
if p==0{goto c
}
a4=int32(*_u8(a,uint32(p+ah)))
if a4==a3{goto K
}
L:am=p+1
if uint32(am)<=uint32(af){B=am
goto J
}
goto c
K:C=0
if ae==C{G=C
goto i
}
D=l+21
E=p+1
ai=ae
M:aj=int32(*_u8(a,uint32(D)))
ak=int32(*_u8(a,uint32(E)))
if aj==ak{goto N
}
G=aj-ak
i:if G==0{S=p
goto e
}
goto L
N:F=1
al=ai-F
if al!=0{D=D+F
E=E+F
ai=al
goto M
}
G=C
goto i
y:k=H
goto b
A:i=b
J=H
O:t=o+J
a6=int32(*_u8(a,uint32(t)))
j=2
*_i32(a,uint32(c+a6<<(uint(j)%32)))=i
ar=1
a7=int32(*_u8(a,uint32(t+ar)))
*_i32(a,uint32(c+a7<<(uint(j)%32)))=i-ar
a8=int32(*_u8(a,uint32(t+j)))
*_i32(a,uint32(c+a8<<(uint(j)%32)))=i-j
as=3
a9=int32(*_u8(a,uint32(t+as)))
*_i32(a,uint32(c+a9<<(uint(j)%32)))=i-as
at=4
K=J+at
if b&-4!=K{i=i-at
J=K
goto O
}
if aq==0{goto D
}
L=K
goto B
E:k=0
goto b
P:k=ax
goto b
H:if b==q{goto Q
}
ax=0
if f==Q{k=ax
goto b
}
bd=int32(*_u8(a,uint32(f+b)))
be= *_i32(a,uint32(c+bd<<2))
ay=f+be
if uint32(ay)<=uint32(Q){f=ay
goto F
}
goto P
Q:k=f
goto b
}
func Fn9292(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ax,b,r,ay,y,az,aA,aB,U,aC,V,W,aD,aE,s,t int32
var u,aF,z,aG,aH,aI,X,aJ,Y,aK,aL,v,i,Z,n,o int32
var e,c,aM,aN,A,aa,ab,ac,aO,ad,aP,B,p,aQ,C,D int32
var E,ae,af,ag,F,ah,G,ai,H,aR,d,aj,f,I,g,ak int32
var al,am,j,J,w,aS,k,an,aT,aU,ao,aV,ap,K,L,N int32
var O,aq,aW,P,ar,Q,h,q,aX,aY,as,at,aZ,a0,au,l int32
var R,S,x,av,aw,a1,T,a2 int32
ax=m.G0
b=ax-32
m.G0=b
r= *_i32(a,uint32(l1))
ay=int32(*_u8(a,uint32(l1)+8))
if ay==6{s=l1
t=r
goto d
}
*_i32(a,uint32(b)+16)=r
y= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=y
az= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+20)=az
if y&65280!=0{goto j
}
U=y
k:if U&255==6{goto l
}
V=b+16
W=Fn11532(m,V,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if W!=0{s=V
t=W
goto d
}
Fn11508(m,1,4,b+16)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
av=b+16
aw=l2
m:Fn13803(m,av)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
T=aw
n:if T==b{goto o
}
g:m.G0=b+32
return
d:u= *_i32(a,uint32(l2))
aF=int32(*_u8(a,uint32(l2)+8))
if aF==6{v=l2
i=u
goto e
}
*_i32(a,uint32(b))=u
z= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+8)=z
aG= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+4)=aG
if z&65280!=0{goto p
}
X=z
q:if X&255==6{goto r
}
Y=Fn11532(m,b,2)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if Y!=0{v=b
i=Y
goto e
}
Fn11508(m,2,4,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
x=b
h:if s!=b+16{T=x
goto n
}
av=s
aw=x
goto m
j:aA= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aA+1
aB=int32(*_u8(a,uint32(b)+24))
U=aB
goto k
l:aC= *_i32(a,uint32(b)+16)
s=b+16
t=aC
goto d
a:return
e:Z=20
n=i+Z
o= *_i32(a,uint32(t)+16)
e=t+Z
c= *_i32(a,uint32(i)+16)
switch c{case 0:S=e
goto f
case 1:goto s
default:}
if uint32(o)<uint32(c){goto c
}
A=e+o
if base.B2i32(8<uint32(c))&base.B2i32(1024<=uint32(o))==0{goto t
}
H=0
aR=m.G0
d=aR-1024
m.G0=d
aj=c-1
if uint32(A-e)<=uint32(aj){goto u
}
f=c+1
I= -1024
v:g=d+I
*_i32(a,uint32(g+1052))=f
*_i32(a,uint32(g+1048))=f
*_i32(a,uint32(g+1044))=f
*_i32(a,uint32(g+1040))=f
*_i32(a,uint32(g+1036))=f
*_i32(a,uint32(g+1032))=f
*_i32(a,uint32(g+1028))=f
*_i32(a,uint32(g+1024))=f
ak=I+32
if ak!=0{I=ak
goto v
}
al=3
am=c&al
if uint32(al)<=uint32(aj){goto w
}
L=H
x:N=c-L
O=n+L
aq=am
y:aW=int32(*_u8(a,uint32(O)))
*_i32(a,uint32(d+aW<<2))=N
P=1
ar=aq-P
if ar!=0{N=N-P
O=O+P
aq=ar
goto y
}
z:Q=A-c
if uint32(Q)<uint32(e){goto A
}
h=e
B:q=0
C:aX=int32(*_u8(a,uint32(n+q)))
aY=int32(*_u8(a,uint32(h+q)))
if aX!=aY{goto D
}
as=q+1
if c!=as{q=as
goto C
}
l=h
b:m.G0=d+1024
R=l
E:if R!=0{S=R
goto f
}
c: *_i32(a,uint32(l0)+8)=2
x=v
goto h
p:aH= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aH+1
aI=int32(*_u8(a,uint32(b)+8))
X=aI
goto q
r:aJ= *_i32(a,uint32(b))
v=b
i=aJ
goto e
f: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_s(S-e)
x=v
goto h
s:aM=int32(*_i8(a,uint32(n)))
aN=Fn37982(m,e,aM,o)
a=m.M
R=aN
goto E
t:if o-c<0{goto c
}
aa=c-2
ab=A-c
ac=1
aO=int32(*_i8(a,uint32(i)+20))
ad=c-ac
aP=int32(*_u8(a,uint32(n+ad)))
B=e
F:p=Fn37982(m,B,aO,ab+ac-B)
a=m.M
if p==0{goto c
}
aQ=int32(*_u8(a,uint32(p+ad)))
if aQ==aP{goto G
}
H:ai=p+1
if uint32(ai)<=uint32(ab){B=ai
goto F
}
goto c
G:C=0
if aa==C{G=C
goto i
}
D=i+21
E=p+1
ae=aa
I:af=int32(*_u8(a,uint32(D)))
ag=int32(*_u8(a,uint32(E)))
if af==ag{goto J
}
G=af-ag
i:if G==0{S=p
goto f
}
goto H
J:F=1
ah=ae-F
if ah!=0{D=D+F
E=E+F
ae=ah
goto I
}
G=C
goto i
u:l=H
goto b
w:j=c
J=H
K:w=n+J
aS=int32(*_u8(a,uint32(w)))
k=2
*_i32(a,uint32(d+aS<<(uint(k)%32)))=j
an=1
aT=int32(*_u8(a,uint32(w+an)))
*_i32(a,uint32(d+aT<<(uint(k)%32)))=j-an
aU=int32(*_u8(a,uint32(w+k)))
*_i32(a,uint32(d+aU<<(uint(k)%32)))=j-k
ao=3
aV=int32(*_u8(a,uint32(w+ao)))
*_i32(a,uint32(d+aV<<(uint(k)%32)))=j-ao
ap=4
K=J+ap
if c&-4!=K{j=j-ap
J=K
goto K
}
if am==0{goto z
}
L=K
goto x
A:l=0
goto b
L:l=at
goto b
D:if c==q{goto M
}
at=0
if h==Q{l=at
goto b
}
aZ=int32(*_u8(a,uint32(h+c)))
a0= *_i32(a,uint32(d+aZ<<2))
au=h+a0
if uint32(au)<=uint32(Q){h=au
goto B
}
goto L
M:l=h
goto b
o:Fn13803(m,T)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto g
goto g
}
func Fn9537(m*base.Module,l0 int32,l1 int32){a:=m.M
var ap,H,f,aq,ar,as,I,at,au,J,av,K,L,aw,b,ax int32
var g,N,O,ay,az,P,p,aA,Q,w,q,aB,aC,aD,h,x int32
var R,S,T,U,V,W,y,i,e,r,j,X,aE,s,aF,Y int32
var Z,k,l,aa,aG,ab,t,z,A,B,aH,aI,n,aJ,aK,ac int32
var ad,aL,d,ae,aM,af,o,aN,aO,aP,aQ,ag,u,aR,ah,ai int32
var v,aj,aS,ak,al,c,C,aT,am,aU,aV,aW,an,D,aX,aY int32
var ao,aZ,a0,a1,a2,a3,E,F,a4,G int32
_=aF
ap=m.G0
H=16
f=ap-H
m.G0=f
aq= *_i32(a,uint32(l0)+28)
ar=int32(*_u8(a,uint32(l0)+24))
as= *(*int32)(unsafe.Add(a,_consts[21]))
*_i32(a,uint32(f)+4)=as
*_i32(a,uint32(f))=f+12
if ar==8{goto m
}
I=0
n:at=Fn11539(m,aq,I,9242667,f)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if at==0{goto o
}
p:m.G0=f+16
return
m:I=l0+H
goto n
b:return
o:J=2
av= *_i32(a,uint32(f)+12)
K= *_i32(a,uint32(av))
L= *_i32(a,uint32(K-4))
aw=int32(*_u8(a,uint32(L)+16))
if aw!=1{G=J
goto f
}
b= *_i32(a,uint32(L))
if b==0{F= -28
goto g
}
ax=m.G0
g=ax-32
m.G0=g
N= *_i32(a,uint32(b)+uint32(_consts[22]))
if N!=0{goto q
}
r:az= *_i32(a,uint32(b)+484)
if az!=0{goto h
}
P= *_i32(a,uint32(b)+68)
p= *_i32(a,uint32(P)+36)
if base.B2i32(p!=4096)&base.B2i32(p!=2048)==0{goto s
}
t:Q= *_i32(a,uint32(b)+128)
w= *_i32(a,uint32(b)+68)
q= *_i32(a,uint32(w)+36)
aB= *_i32(a,uint32(b)+472)
if aB!=0{goto i
}
aC= *_i32(a,uint32(w)+28)
if aC!=0{goto i
}
h=0
u:x=0
R=base.B2i32(q&8188!=x)|base.B2i32(uint32(Q-3)<2)
if R!=0{goto v
}
S=base.B2i32(Q&-3==x)
w:if q==0{goto x
}
if base.B2i32(q!=393216)|h!=0{goto y
}
ab=131072
z:t=ab
c:z=t
A:A=0
if base.I32_popcnt(z)!=1{n=A
goto d
}
B=base.I32_ctz(z)
if 18<uint32(B){n=A
goto d
}
if int32(base.Ui32(int32(401407))>>(uint(B)%32))&1==0{n=A
goto d
}
aH= *_i32(a,uint32(B<<2)+uint32(_consts[23]))
aI= *_i32(a,uint32(aH)+16)
n=aI
d:if n!=0{goto B
}
aJ=Fn14774(m,507)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
ac=aJ
C: *_i32(a,uint32(g))=ac
ad=0
Fn14607(m,b,ad,ad,630,g)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
d=0
ae= *_i32(a,uint32(b)+68)
aM= *_i32(a,uint32(ae)+28)
if aM!=0{c=d
goto a
}
af= *_i32(a,uint32(ae)+40)
if base.I32_popcnt(af)!=1{c=d
goto a
}
o=base.I32_ctz(af)
if 18<uint32(o){c=d
goto a
}
if int32(base.Ui32(int32(401407))>>(uint(o)%32))&1==0{c=d
goto a
}
aN= *_i32(a,uint32(o<<2)+uint32(_consts[23]))
aO= *_i32(a,uint32(aN)+16)
if aO==0{c=d
goto a
}
if int32(base.Ui32(int32(401407))>>(uint(o)%32))&1==0{c=d
goto a
}
aP= *_i32(a,uint32(o<<2)+uint32(_consts[23]))
aQ= *_i32(a,uint32(aP)+24)
if aQ==0{c=d
goto a
}
ag= *_i32(a,uint32(b)+12)
if ag==0{c=d
goto a
}
u=ag
D:aR= *_i32(a,uint32(u)+44)
if aR!=1{goto E
}
ai= *_i32(a,uint32(u)+20)
if ai!=0{goto F
}
G:al=0
H:if al!=0{c=d
goto a
}
c=1
a:if c==0{goto h
}
C=0
Fn14607(m,b,C,C,635,C)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
h:m.G0=g+32
am= *_i32(a,uint32(b)+uint32(_consts[24]))
aU= *_i32(a,uint32(b)+uint32(_consts[25]))
if am|aU==0{D=541
goto j
}
aV= *_i32(a,uint32(b)+364)
if uint32(aV)<uint32(am){D=542
goto j
}
aW= *_i32(a,uint32(b)+384)
if aW!=0{goto I
}
an=542
J:D=an
j:Fn14617(m,b,D)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
aY= *_i32(a,uint32(b)+uint32(_consts[24]))
if aY!=0{goto K
}
k:a2= *_i32(a,uint32(b)+uint32(_consts[25]))
if a2!=0{F=1
goto g
}
a3= *_i32(a,uint32(b)+uint32(_consts[26]))
E=base.B2i32(a3!=0)
l:F=E
g:if F<0{G=J
goto f
}
Fn9529(m,K-16)
a=m.M
a4=m.ExcPending
if a4!=0{goto b
}
G=3
f: *_i32(a,uint32(l1)+8)=G
goto p
q: *_i32(a,uint32(g)+16)=N
O=0
Fn14607(m,b,O,O,632,g+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
goto r
s:aA= *_i32(a,uint32(P)+32)
if aA&p!=0{z=p
goto A
}
goto t
i:aD= *_i32(a,uint32(b)+204)
h=base.B2i32(aD==0)
goto u
v:S=x
goto w
x:T=131072
if h!=0{goto L
}
U=T
M:if q!=0{goto N
}
V=U
O:t=V
goto c
L:U=262144
goto M
N:V=T
goto O
y:W= *_i32(a,uint32(w)+32)
if S&h==0{goto P
}
if W&393216==262144{t=262144
goto c
}
P:y=0
i=y
e=y
r=24027152
j=y
Q:if int32(1)<<(uint(i)%32)&659455!=0{goto R
}
X=0
S:if X!=0{k=e
l=j
goto e
}
if R&base.B2i32(uint32(i-17)<4294967285)!=0{k=e
l=j
goto e
}
aE= *_i32(a,uint32(r+4))
if aE&W==0{k=e
l=j
goto e
}
s= *_i32(a,uint32(r))
aF=base.B2i32(uint32(e-1)<uint32(s))
if uint32(e-1)<uint32(s){goto T
}
Y=i
U:if uint32(e-1)<uint32(s){goto V
}
Z=s
W:k=Z
l=Y
e:aa=i+1
if aa!=19{i=aa
e=k
r=r+28
j=l
goto Q
}
if k==0{goto X
}
aG= *_i32(a,uint32(l*28)+uint32(_consts[27]))
ab=aG
goto z
R:X=h
goto S
T:Y=j
goto U
V:Z=e
goto W
X:t=0
goto c
B:ac=n
goto C
E:ah= *_i32(a,uint32(u)+8)
if ah!=0{u=ah
goto D
}
c=d
goto a
F:v=ai
Y:aj= *_i32(a,uint32(v)+20)
if aj==0{goto Z
}
aS=Fn14443(m,aj,9254358)
a=m.M
if aS==0{al=v
goto H
}
Z:ak= *_i32(a,uint32(v))
if ak!=0{v=ak
goto Y
}
goto G
I:an=539
goto J
K:ao=2
aZ= *_i32(a,uint32(b)+192)
if aZ!=0{E=ao
goto l
}
Fn14617(m,b,540)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
a1= *_i32(a,uint32(b)+uint32(_consts[24]))
if a1!=0{E=ao
goto l
}
goto k
goto k
}
func Fn9632(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,N,O,P,b,p,Q,q,R,S,r,s,t,u,T,c int32
var v,U,V,W,X,Y,Z,aa,ab,d,ac,ad,ae,af,ag,w int32
var ah,ai,x,aj,y,ak,z,A,g,al,B,k,e,am,an,ao int32
var ap,aq,C,ar,as,at,au,av,l,aw,ax,ay,az,aA,D,aB int32
var E,aC,aD,F,aE,aF,aG,aH,aI,aJ,G,aK,aL,H,aM,I int32
var aN,J,K,h,aO,L,n,f,aP,aQ,aR,aS,aT,aU,aV,aW int32
var aX,aY,aZ int32
var i,a0,a1,j,a2,a3 int64
_,_,_,_,_,_,_,_=aa,af,ap,au,az,aI,aS,aY
o=0
N=m.G0
O=m.G4
if N-O<65536{goto j
}
P=m.G0
b=P-144
m.G0=b
p=1
Q= *_i32(a,uint32(l0)+28)
if Q!=p{goto k
}
S=int32(*_u8(a,uint32(l0)+56))
if S==7{goto l
}
r=9
s=l0+48
t=6
u=1
m:Fn11503(m,r,u,0,t,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+144
return
j:base.Wasm_trap_unreachable()
for{}
l:c= *_i32(a,uint32(l0)+16)
v=c-4
U= *_i32(a,uint32(v))
if U!=0{goto n
}
d= *_i32(a,uint32(l0)+48)
ac= *_i32(a,uint32(d)+24)
if ac!=2{goto o
}
i=0
w=0
ah=int32(*_u8(a,uint32(d)+8))
if ah&4!=0{goto p
}
y= *_i32(a,uint32(d)+16)
ak= *_i32(a,uint32(d)+12)
z= *_i32(a,uint32(y+(ak|base.I32_wrap_i64(i))<<2))
if z== -1{k=w
goto c
}
A=z
q:g=A+y
a1= *_i64(a,uint32(g)+16)
if a1!=i{goto e
}
al= *_i32(a,uint32(g)+24)
if al!=0{goto e
}
e=g
f:if e!=0{goto r
}
s:an= *_i32(a,uint32(c)+16)
ao= *_i32(a,uint32(an)+4)
*_i32(a,uint32(b))=ao
ap=Fn11991(m,0,0,8522588,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
k:q=1
Fn11502(m,q,q)
a=m.M
R=m.ExcPending
if R==0{r=p
s=o
t=o
u=0
goto m
}
a:return
n:V= *_i32(a,uint32(c)+16)
W= *_i32(a,uint32(V)+4)
*_i32(a,uint32(b)+128)=W
Fn13876(m,0,9201419,b+128)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(c)+16)
Z= *_i32(a,uint32(Y)+4)
*_i32(a,uint32(b)+112)=Z
aa=Fn11991(m,0,0,8522588,b+112)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
o:ad= *_i32(a,uint32(c)+16)
ae= *_i32(a,uint32(ad)+4)
*_i32(a,uint32(b)+96)=ae
af=Fn11991(m,0,0,8522588,b+96)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
t:C= *_i32(a,uint32(e))
ar= *_i32(a,uint32(C)+24)
if ar!=1{goto u
}
l=Fn13251(m,C,8814545,3)
a=m.M
if l!=0{goto v
}
w:ax= *_i32(a,uint32(c)+16)
ay= *_i32(a,uint32(ax)+4)
*_i32(a,uint32(b)+16)=ay
az=Fn11991(m,0,0,8522588,b+16)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
c:e=k
goto f
p:a0=int64(*_u32(a,uint32(d)+20))
if uint64(i)<uint64(a0){goto x
}
y:e=0
goto f
x:ai= *_i32(a,uint32(d)+16)
x=ai+base.I32_wrap_i64(i)<<4
aj=int32(*_u8(a,uint32(x)+8))
if aj!=0{k=x
goto c
}
goto y
z:k=w
goto c
e:B= *_i32(a,uint32(g)+12)
if B!= -1{A=B
goto q
}
goto z
r:am=int32(*_u8(a,uint32(e)+8))
if am==7{goto t
}
goto s
u:as= *_i32(a,uint32(c)+16)
at= *_i32(a,uint32(as)+4)
*_i32(a,uint32(b)+80)=at
au=Fn11991(m,0,0,8522588,b+80)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
A:D= *_i32(a,uint32(l))
aB= *_i32(a,uint32(D)+16)
E=0
aC= *_i32(a,uint32(c-8))
aD= *_i32(a,uint32(aC)+4)
F=m.T0[aD].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,D+20,aB,E,E,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(v))=F
if F==0{goto B
}
j=1
G=0
aK=int32(*_u8(a,uint32(d)+8))
if aK&4!=0{goto C
}
I= *_i32(a,uint32(d)+16)
aN= *_i32(a,uint32(d)+12)
J= *_i32(a,uint32(I+(aN|base.I32_wrap_i64(j))<<2))
if J== -1{n=G
goto d
}
K=J
D:h=K+I
a3= *_i64(a,uint32(h)+16)
if a3!=j{goto g
}
aO= *_i32(a,uint32(h)+24)
if aO!=0{goto g
}
f=h
h:if f!=0{goto E
}
i:aQ= *_i32(a,uint32(c)+16)
aR= *_i32(a,uint32(aQ)+4)
*_i32(a,uint32(b)+48)=aR
aS=Fn11991(m,0,0,8522588,b+48)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
v:aw=int32(*_u8(a,uint32(l)+8))
if aw==6{goto A
}
goto w
B:aF= *(*int32)(unsafe.Add(a,_consts[28]))
if aF!=0{goto b
}
aG= *_i32(a,uint32(c)+16)
aH= *_i32(a,uint32(aG)+4)
*_i32(a,uint32(b)+32)=aH
aI=Fn11991(m,0,0,8522588,b+32)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
F:aU= *_i32(a,uint32(f))
aV= *_i32(a,uint32(aU)+24)
if aV==0{goto b
}
aW= *_i32(a,uint32(c)+16)
aX= *_i32(a,uint32(aW)+4)
*_i32(a,uint32(b)+64)=aX
aY=Fn11991(m,0,0,8522588,b- -64)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto b
d:f=n
goto h
C:a2=int64(*_u32(a,uint32(d)+20))
if uint64(j)<uint64(a2){goto G
}
H:f=0
goto h
G:aL= *_i32(a,uint32(d)+16)
H=aL+base.I32_wrap_i64(j)<<4
aM=int32(*_u8(a,uint32(H)+8))
if aM!=0{n=H
goto d
}
goto H
I:n=G
goto d
g:L= *_i32(a,uint32(h)+12)
if L!= -1{K=L
goto D
}
goto I
E:aP=int32(*_u8(a,uint32(f)+8))
if aP==7{goto F
}
goto i
goto i
}
func Fn10052(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,O,b,v,c,w,x,y,z,A,f,g,P,Q,R,S int32
var T,j,U,V,B,C,k,l,n,o,W,X,Y,D,E,F int32
var p,Z,G,aa,q,ab,ac,ad,h,ae,af,e,ag,ah,H,ai int32
var r,s,i,aj,ak,al,I,J,t,K,L,am,u,an,ao,N int32
var ap,aq int32
var ar,as,at int64
_,_,_=P,R,S
d=0
O=m.G0
b=O-208
m.G0=b
v=d
c=d
w= -1
x=d
y=d
z=d
A=d
e:if w!=1{goto f
}
C=v
k=x
l=y
n=z
o=A
g:if C==0{goto h
}
*_i32(a,uint32(b)+200)=0
i:D=0
*(*int32)(unsafe.Add(a,_consts[29]))=D
E= *(*int32)(unsafe.Add(a,_consts[1]))
if E==D{goto j
}
if l2==0{i=c
goto b
}
*_i32(a,uint32(l2))=0
*_i32(a,uint32(b)+204)=c
F= *_i32(a,uint32(E)+16)
p= *(*int32)(unsafe.Add(a,_consts[11]))
if F!=p{goto k
}
q=p
l:if q==0{i=c
goto b
}
*_i32(a,uint32(b)+204)=c
ab= *(*int32)(unsafe.Add(a,_consts[1]))
ac= *(*int32)(unsafe.Add(a,_consts[18]))
ad= *_i32(a,uint32(ac)+112)
h=Fn11639(m,q,ab,ad,1,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if h==0{i=c
goto b
}
af=int32(*_u8(a,uint32(h)+8))
if af==6{goto m
}
*_i32(a,uint32(b)+204)=c
H=Fn13655(m,h)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
r=H
s=H
c: *_i32(a,uint32(l2))=r
i=s
b:aj= *_i32(a,uint32(b)+200)
if aj!=0{goto n
}
*_i32(a,uint32(b)+204)=i
Fn11968(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
n: *_i32(a,uint32(b)+200)=0
j:N=0
*(*int32)(unsafe.Add(a,_consts[30]))=N
ap=1
*(*uint16)(unsafe.Add(a,_consts[31]))=uint16(ap)
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(N)
*(*int32)(unsafe.Add(a,_consts[1]))=k
*(*uint8)(unsafe.Add(a,_consts[33]))=uint8(o)
*(*int32)(unsafe.Add(a,_consts[34]))=n
*(*int32)(unsafe.Add(a,_consts[29]))=l
at= *(*int64)(unsafe.Add(a,_consts[35]))
*(*uint32)(unsafe.Add(a,_consts[36]))=uint32(at)
aq= *_i32(a,uint32(b)+200)
m.G0=b+208
return aq
f:f=1
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(f)
*(*int32)(unsafe.Add(a,_consts[30]))=f
g=0
*(*uint8)(unsafe.Add(a,_consts[31]))=uint8(g)
P=28089824
Q= *(*int32)(unsafe.Add(a,_consts[1]))
*(*int32)(unsafe.Add(a,_consts[1]))=g
R=28089332
ar=int64(*(*int32)(unsafe.Add(a,_consts[36])))
*(*int32)(unsafe.Add(a,_consts[36]))=g
*(*int64)(unsafe.Add(a,_consts[35]))=ar
*_i32(a,uint32(b)+200)=f
S=28089328
T= *(*int32)(unsafe.Add(a,_consts[29]))
j=b+32
*(*int32)(unsafe.Add(a,_consts[29]))=j
U= *(*int32)(unsafe.Add(a,_consts[34]))
V=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
B=b+12
if B!=0{*_i32(a,uint32(j)+4)=f
*_i32(a,uint32(j))=B
C=g
k=Q
l=T
n=U
o=V
goto g
}
base.Wasm_trap_unreachable()
for{}
a:al=int32(m.ExcTag)
as=int64(m.ExcVals[0])
m.ExcPending=0
if al==0{goto o
}
m.ExcPending=1
p:return 0
h: *_i32(a,uint32(b)+204)=c
W=Fn37997(m,l0)
a=m.M
X=Fn12031(m,l0,W,l1,8800854)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+200)=base.B2i32(X==0)
goto i
k:Z=Fn13700(m,F,p)
a=m.M
if Z&1!=0{goto q
}
G=28091152
r:aa= *_i32(a,uint32(G))
q=aa
goto l
q:G=28091028
goto r
m:e= *_i32(a,uint32(h))
ag=int32(*_u8(a,uint32(e)+4))
if ag&64!=0{r=e
s=c
goto c
}
ah= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ah+1
r=e
s=c
goto c
o:I=int32(as)
m.G0=b
J= *_i32(a,uint32(I+4))
t= *_i32(a,uint32(I))
K=b+12
L= *_i32(a,uint32(t)+4)
if L==0{goto d
}
if K==0{goto d
}
am= *_i32(a,uint32(t))
if am==K{goto s
}
u=0
t:if u!=0{goto u
}
Fn14365(m,t,J)
a=m.M
ao=m.ExcPending
if ao!=0{goto p
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
s:u=L
goto t
u:an= *_i32(a,uint32(b)+204)
v=J
c=an
w=u
x=k
y=l
z=n
A=o
goto e
}
func Fn10412(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,O,b,P,Q,R,l,n,S,T,o,U,p,f,V,W int32
var X,Y,Z,e,aa,ab,ac,c,q,r,s,ad,g,t,ae,u int32
var v,w,x,y,z,A,B,h,C,D,E,F,G,i,af,ag int32
var H,ah,I,ai,aj,j,k,ak,J,al,am int32
var K,L,N,an,ao int64
_,_=Y,af
d=0
K=0
O=m.G0
b=O-416
m.G0=b
*_i32(a,uint32(b)+412)=d
*_i32(a,uint32(b)+408)=d
*_i64(a,uint32(b)+400)=K
*_i32(a,uint32(b)+396)=d
*_i32(a,uint32(b)+392)=d
*_i32(a,uint32(b)+388)=d
*_i64(a,uint32(b)+24)=K
base.MemoryFill(m,b+48,d,int32(336))
*(*int32)(unsafe.Add(a,_consts[37]))=d
P= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+392
*_i32(a,uint32(b))=b+412
*_i32(a,uint32(b)+4)=b+408
*_i32(a,uint32(b)+8)=b+400
*_i32(a,uint32(b)+12)=b+396
Q=Fn11538(m,P,9437659,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q== -1{goto b
}
l= *_i32(a,uint32(b)+392)
if l!=0{goto c
}
o=8012
d: *_i32(a,uint32(b)+376)=o
U= *_i32(a,uint32(b)+412)
p=0
f=Fn11241(m,U,9137603,42,p,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if f==0{goto e
}
W=Fn11115(m,f,0,b+388,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto f
}
e=b+48
Fn14372(m,e)
a=m.M
aa= *_i32(a,uint32(b)+388)
*_i32(a,uint32(e)+52)=aa
*_i32(a,uint32(e)+44)=10121
*_i32(a,uint32(e)+48)=e
L= *_i64(a,uint32(b)+400)
if L<0{goto g
}
Fn10419(m,b+48,L,b+24,b+32)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h:c=b+48
q= *_i32(a,uint32(c)+88)
if q!=0{goto i
}
j: *_i32(a,uint32(c)+96)=0
*_i64(a,uint32(c)+88)=0
r= *_i32(a,uint32(c)+68)
if r!=0{goto k
}
l: *_i32(a,uint32(c)+76)=0
*_i64(a,uint32(c)+68)=0
s= *_i32(a,uint32(c)+144)
ad= *_i32(a,uint32(c)+148)
if s!=ad{goto m
}
n:u=b+184
v= *_i32(a,uint32(c)+136)
if v!=0{goto o
}
p:N=0
*_i64(a,uint32(u)+8)=N
*_i64(a,uint32(u))=N
w= *_i32(a,uint32(c)+160)
if w!=0{goto q
}
r: *_i32(a,uint32(c)+168)=0
*_i64(a,uint32(c)+160)=0
x= *_i32(a,uint32(c)+180)
if x!=0{goto s
}
t: *_i32(a,uint32(c)+188)=0
*_i64(a,uint32(c)+180)=0
y= *_i32(a,uint32(c)+192)
if y!=0{goto u
}
v: *_i32(a,uint32(c)+200)=0
*_i64(a,uint32(c)+192)=0
z= *_i32(a,uint32(c)+208)
if z!=0{goto w
}
x: *_i32(a,uint32(c)+216)=0
*_i64(a,uint32(c)+208)=0
A= *_i32(a,uint32(c)+220)
B= *_i32(a,uint32(c)+228)
if A!=B{goto y
}
i=A
z:if i!=0{goto A
}
B:base.MemoryFill(m,c,int32(0),int32(248))
af=Fn11207(m,f,3)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
H= *_i32(a,uint32(b)+396)
if H!=0{goto C
}
D:ai=int32(*_u8(a,uint32(b)+40))
switch ai{case 0:goto E
default:case 10:goto F
}
aj= *_i32(a,uint32(b)+40)
*_i32(a,uint32(l1)+8)=aj
ao= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1))=ao
b:m.G0=b+416
return
a:return
G: *_i32(a,uint32(l1)+8)=2
goto b
c:n= *_i32(a,uint32(l))
*_i32(a,uint32(b)+380)=n
S=Fn10411(m,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto G
}
o=8013
goto d
e: *_i32(a,uint32(l1)+8)=2
goto b
f:Y=Fn11207(m,f,3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:Fn10416(m,b+48,b+24,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto h
i:Fn38023(m,q)
a=m.M
goto j
k:Fn38023(m,r)
a=m.M
goto l
m:g=s
H: *_i32(a,uint32(c)+144)=g+40
Fn14374(m,g)
a=m.M
t= *_i32(a,uint32(c)+144)
ae= *_i32(a,uint32(c)+148)
if t!=ae{g=t
goto H
}
goto n
o:Fn38023(m,v)
a=m.M
goto p
q:Fn38023(m,w)
a=m.M
goto r
s:Fn38023(m,x)
a=m.M
goto t
u:Fn38023(m,y)
a=m.M
goto v
w:Fn38023(m,z)
a=m.M
goto x
y:h=B
I:C=h-8
*_i32(a,uint32(c)+228)=C
D= *_i32(a,uint32(h-4))
E= *_i32(a,uint32(C))
if E!=0{goto J
}
K:if D!=0{goto L
}
M:F= *_i32(a,uint32(c)+220)
G= *_i32(a,uint32(c)+228)
if F!=G{h=G
goto I
}
i=F
goto z
J:Fn38023(m,E)
a=m.M
goto K
L:Fn38023(m,D)
a=m.M
goto M
A:Fn38023(m,i)
a=m.M
goto B
C:Fn13803(m,H)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
I= *_i32(a,uint32(b)+396)
*_i32(a,uint32(I)+8)=4
an= *_i64(a,uint32(b)+24)
*_i64(a,uint32(I))=an
goto D
F:j= *_i32(a,uint32(b)+32)
k= *_i32(a,uint32(j)+8)
ak= *_i32(a,uint32(j)+12)
J= *_i32(a,uint32(j)+16)
*_i32(a,uint32(l1)+8)=J
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=k
if J&65280!=0{goto N
}
O:Fn13803(m,b+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
E: *_i32(a,uint32(l1)+8)=2
goto b
N:al= *_i32(a,uint32(k))
*_i32(a,uint32(k))=al+1
goto O
}
func Fn10420(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,I,b,J,K,L,t,e,g,c,N,u,O,n,P,v int32
var o,w,j,k,x,Q,R,y,p,z,q,l,h,i,S,A int32
var B,T,U,V,W,C,X,D,Y,E,Z,aa,ab,ac,r,ad int32
var ae,af,ag,F,ah,G,ai,d int32
var H,aj,ak,s,al,am,an,ao,ap int64
_=aj
f=0
I=m.G0
b=I-80
m.G0=b
J= *_i32(a,uint32(l1))
switch J-7{case 0:goto i
default:d=f
case 2:goto j
}
b:m.G0=b+80
return d
c:g=Fn37997(m,e)
a=m.M
c=Fn11462(m,(g+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+16)=g
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
u=c+20
if g!=0{goto k
}
l:O=0
*_u8(a,uint32(g+u))=uint8(O)
H= *_i64(a,uint32(c)+8)
if H==0{goto m
}
s=H
n:n= *_i32(a,uint32(l2)+16)
P= *_i32(a,uint32(l2)+12)
v= *_i32(a,uint32(n+(P|base.I32_wrap_i64(s))<<2))
if v== -1{goto o
}
o=v+n
w= *_i32(a,uint32(o)+24)
if w==c{q=o
goto f
}
j=o
k=w
p:al= *_i64(a,uint32(j)+16)
if al!=s{goto d
}
if k==0{goto d
}
x= *_i32(a,uint32(k)+16)
Q= *_i32(a,uint32(c)+16)
if x!=Q{goto d
}
R=Fn37983(m,k+20,c+20,x)
a=m.M
if R==0{q=j
goto f
}
d:y= *_i32(a,uint32(j)+12)
if y== -1{goto q
}
p=y+n
z= *_i32(a,uint32(p)+24)
if z!=c{j=p
k=z
goto p
}
q=p
f:l=q
g:if l!=0{goto r
}
F= *_i32(a,uint32(c)+4)
if F&64!=0{d=f
goto b
}
ah= *_i32(a,uint32(c))
G=ah-1
*_i32(a,uint32(c))=G
if G!=0{d=f
goto b
}
if F&128!=0{goto s
}
Fn11415(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=f
goto b
h:t= *_i32(a,uint32(l1)+8)
if t==0{d=f
goto b
}
e=t
goto c
j:L= *_i32(a,uint32(l1)+12)
if L==0{goto h
}
e=8695231
goto c
i:K= *_i32(a,uint32(l1)+12)
if K==0{goto h
}
e=8685853
goto c
a:return 0
k:base.MemoryCopy(m,u,e,g)
goto l
m:aj=Fn13772(m,c)
a=m.M
ak= *_i64(a,uint32(c)+8)
s=ak
goto n
o:l=0
goto g
q:l=0
goto g
r:am= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+32)=am
an= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+40)=an
h=Fn37997(m,e)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
A=i+20
if h!=0{goto t
}
u:B=0
*_u8(a,uint32(A+h))=uint8(B)
*_i32(a,uint32(b)+72)=4
*_i64(a,uint32(b)+64)=0
*_i32(a,uint32(b)+56)=262
*_i32(a,uint32(b)+48)=i
T=Fn12020(m,B,l,b+16,3,b+32)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn13803(m,b+48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn13803(m,b- -64)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
C= *_i32(a,uint32(c)+4)
if C&64!=0{goto e
}
X= *_i32(a,uint32(c))
D=X-1
*_i32(a,uint32(c))=D
if D!=0{goto e
}
if C&128!=0{goto v
}
Fn11415(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
e:E= -1
if T!=E{goto w
}
x: *_i32(a,uint32(b))=e
Fn10898(m,0,2,8721585,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=E
goto b
t:base.MemoryCopy(m,A,e,h)
goto u
v:Fn38023(m,c)
a=m.M
goto e
y:if l0==b+16{goto z
}
ac=int32(*_u8(a,uint32(l0)+8))
if ac==10{goto A
}
Fn13803(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l0)+8)=ag
ap= *_i64(a,uint32(b)+16)
*_i64(a,uint32(l0))=ap
d=1
goto b
w:Z=int32(*_u8(a,uint32(b)+24))
if Z!=0{goto y
}
goto x
z:Fn13803(m,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d=1
goto b
A:r= *_i32(a,uint32(l0))
Fn13803(m,r+8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ao= *_i64(a,uint32(b)+20)
*_i64(a,uint32(r)+12)=ao
ae= *_i32(a,uint32(b)+16)
*_i32(a,uint32(r)+8)=ae
d=1
goto b
s:Fn38023(m,c)
a=m.M
d=f
goto b
}
func Fn10422(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var G,b,o,H,I,J,K,L,j,d,e,c,N,u,O,p int32
var P,v,q,w,k,l,x,Q,R,y,r,z,s,n,S,f int32
var g,T,A,U,h,i,V,B,C,W,X,Y,Z,aa,ab,ac int32
var ad,D,ae,E,af int32
var F,ag,ah,t,ai,aj,ak,al,am,an,ao,ap,aq int64
_=ag
G=m.G0
b=G-128
m.G0=b
o= *_i32(a,uint32(l0)+8)
H= *_i32(a,uint32(l0)+28)
if H!=1{j=o
goto d
}
if o!=0{j=o
goto d
}
I= *_i32(a,uint32(l0)+12)
J= *_i32(a,uint32(l0)+16)
K=Fn10428(m,I,J,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
j=K
d:if j!=0{goto g
}
d=8636214
h:e=Fn37997(m,d)
a=m.M
c=Fn11462(m,(e+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
u=c+20
if e!=0{goto i
}
j:O=0
*_u8(a,uint32(e+u))=uint8(O)
F= *_i64(a,uint32(c)+8)
if F==0{goto k
}
t=F
l:p= *_i32(a,uint32(l1)+16)
P= *_i32(a,uint32(l1)+12)
v= *_i32(a,uint32(p+(P|base.I32_wrap_i64(t))<<2))
if v== -1{goto m
}
q=v+p
w= *_i32(a,uint32(q)+24)
if w==c{s=q
goto e
}
k=q
l=w
n:ai= *_i64(a,uint32(k)+16)
if ai!=t{goto b
}
if l==0{goto b
}
x= *_i32(a,uint32(l)+16)
Q= *_i32(a,uint32(c)+16)
if x!=Q{goto b
}
R=Fn37983(m,l+20,c+20,x)
a=m.M
if R==0{s=k
goto e
}
b:y= *_i32(a,uint32(k)+12)
if y== -1{goto o
}
r=y+p
z= *_i32(a,uint32(r)+24)
if z!=c{k=r
l=z
goto n
}
s=r
e:n=s
f:if n!=0{goto p
}
ak= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+56)=ak
al= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+48)=al
am= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+40)=am
an= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+32)=an
ao= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+24)=ao
ap= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=ap
aq= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=aq
Fn10421(m,b+8,b,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
q:D= *_i32(a,uint32(c)+4)
if D&64!=0{goto c
}
ae= *_i32(a,uint32(c))
E=ae-1
*_i32(a,uint32(c))=E
if E!=0{goto c
}
if D&128!=0{goto r
}
Fn11415(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:m.G0=b+128
return
a:return
g:d=j
goto h
i:base.MemoryCopy(m,u,d,e)
goto j
k:ag=Fn13772(m,c)
a=m.M
ah= *_i64(a,uint32(c)+8)
t=ah
goto l
m:n=0
goto f
o:n=0
goto f
p:S= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+16)
g=Fn11462(m,(f+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
A=g+20
if f!=0{goto s
}
t:U=0
*_u8(a,uint32(f+A))=uint8(U)
*_i32(a,uint32(b)+88)=262
*_i32(a,uint32(b)+80)=g
h=Fn37997(m,d)
a=m.M
i=Fn11462(m,(h+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
B=i+20
if h!=0{goto u
}
v:C=0
*_u8(a,uint32(h+B))=uint8(C)
*_i32(a,uint32(b)+104)=262
*_i32(a,uint32(b)+96)=i
*_i32(a,uint32(b)+120)=4
aj=int64(*_u32(a,uint32(l0)+28))
*_i64(a,uint32(b)+112)=aj
W=Fn12020(m,C,n,l2,3,b+80)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!= -1{goto w
}
x: *_i32(a,uint32(b)+64)=d
Fn10898(m,0,2,8721648,b- -64)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
y:Fn13803(m,b+80)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn13803(m,b+96)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn13803(m,b+112)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto q
s:base.MemoryCopy(m,A,S,f)
goto t
u:base.MemoryCopy(m,B,d,h)
goto v
w:Y=int32(*_u8(a,uint32(l2)+8))
if Y!=0{goto y
}
goto x
r:Fn38023(m,c)
a=m.M
goto c
}
func Fn11430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var p,c,d,h,q,i,r,s,J,j,t,u,e,k,K,v int32
var L,l,w,N,O,P,Q,R,S,f,x,n,y,T,o,U int32
var z,g,V,A,B,C,b,D,W,E,X,F,Y,G,H,I int32
var Z,aa,ab,ac,ad int32
p=8
if uint32(l2)<=uint32(p){goto d
}
c=l2
e:d= *_i32(a,uint32(l0)+12)
if uint32(l2)<=3072{goto f
}
if uint32(l2)<=2093056{goto g
}
R=Fn11426(m,l0,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=R
c:x=0
if f==x{I=x
goto h
}
n=f
i:if l3!=0{goto j
}
k:y=l1&2097151
if y==0{goto l
}
o=l1& -2097152
U= *_i32(a,uint32(o))
if U!=l0{goto m
}
z=int32(uint32(y)>>12)
g= *_i32(a,uint32(o|z<<2)+432)
if g<0{goto n
}
if uint32(g)<=1073741823{goto o
}
if l1&4095!=0{goto p
}
X= *_i32(a,uint32(l0)+8)
F=g&1023
*_i32(a,uint32(l0)+8)=X-F<<12
Fn11428(m,l0,o,z,F)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b:G= *_i32(a,uint32(l0)+8)
if uint32(G)<uint32(d){goto q
}
H=G
r: *_i32(a,uint32(l0)+12)=H
I=n
h:return I
d:c=p
goto e
p:Fn11412(m,9034478)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:Fn11412(m,9034478)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:Fn11412(m,9530259)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
m:Fn11412(m,9034478)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
t:Fn11412(m,9034478)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:h=c-1
if uint32(l2)<=64{goto u
}
q=base.I32_clz(h)
i=int32(uint32(h)>>(uint(29-q)%32))-q<<2+104
v:r=i<<2
s= *_i32(a,uint32(r)+uint32(_consts[38]))
J= *_i32(a,uint32(l0)+8)
j=s+J
*_i32(a,uint32(l0)+8)=j
if uint32(j)<uint32(d){goto w
}
t=j
x: *_i32(a,uint32(l0)+12)=t
u=l0+r+20
e= *_i32(a,uint32(u))
if e!=0{goto y
}
N=Fn11424(m,l0,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f=N
goto c
u:i=int32(uint32(h)>>3)
goto v
w:t=d
goto x
y:k= *_i32(a,uint32(e))
if k!=0{goto z
}
A: *_i32(a,uint32(u))=k
n=e
goto i
z:K= *_i32(a,uint32(l0)+16)
v=e+s-4
L= *_i32(a,uint32(v))
l=K^(L^v)
w=8
if k!=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(l,w){goto t
}
goto A
a:return 0
g:P=Fn11425(m,l0,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=P
goto c
j:base.MemoryCopy(m,n,l1,l3)
goto k
l:if l1==0{goto b
}
Fn11427(m,l0,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
n:V= *_i32(a,uint32(l0)+8)
A=g<<2&124
B= *_i32(a,uint32(A)+uint32(_consts[38]))
*_i32(a,uint32(l0)+8)=V-B
C=l0+A
b= *_i32(a,uint32(C)+20)
if l1==b{goto s
}
*_i32(a,uint32(l1))=b
D=l1+B-4
W= *_i32(a,uint32(l0)+16)
E=8
*_i32(a,uint32(D))=W^(D^(int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(b,E)))
*_i32(a,uint32(C+20))=l1
goto b
q:H=d
goto r
}
func Fn11860(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,aW,i,W,X,Y,v,Z,aX,aY,aZ,g,w,aa,a0,ab int32
var a1,a2,a3,j,ac,ad,a4,ae,a5,af,h,k,ag,a6,a7,ah int32
var f,a8,ai,aj,ak,x,y,al,a9,am,ba,an,z,ao,A,bb int32
var ap,aq,B,bc,ar,C,as,l,n,at,bd,be,au,D,av,E int32
var o,bf,bg,aw,bh,ax,F,bi,ay,G,az,p,q,aA,bj,bk int32
var aB,H,aC,I,r,aD,bl,d,J,s,bm,K,aE,L,N,bn int32
var bo,aF,bp,O,aG,t,bq,aH,P,aI,aJ,br,e,Q,R,bs int32
var bt,bu,aK,aL,aM,bv,bw,S,aN,aO,bx,aP,u,by,bz,aQ int32
var T,aR,aS,bA,aT,bB,b int32
var aU,bC,bD,U,bE,aV,bF,bG,V,bH int64
_,_=bC,bF
c=0
aW=m.G0
i=aW-16
m.G0=i
W= *_i32(a,uint32(l1)+16)
X= *(*int32)(unsafe.Add(a,_consts[18]))
Y= *_i32(a,uint32(X)+260)
v= *_i32(a,uint32(Y)+16)
if W==v{goto r
}
g=W
w=X
s:aa= *_i32(a,uint32(w)+264)
a0= *_i32(a,uint32(aa)+16)
if a0==g{goto t
}
j=g
ac=w
u:ad= *_i32(a,uint32(ac)+84)
a4= *_i32(a,uint32(ad)+16)
if a4!=j{goto v
}
ae=20
a5=Fn13678(m,l1+ae,j,ad+ae,j)
a=m.M
if a5!=0{goto w
}
af=3
x:h=af
b:k= *(*int32)(unsafe.Add(a,_consts[39]))
if k!=0{goto y
}
if h!=0{b=c
goto a
}
h:bf=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if bf&64!=0{b=c
goto a
}
bg= *(*int32)(unsafe.Add(a,_consts[41]))
aw=Fn13252(m,bg,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto c
}
if aw==0{b=c
goto a
}
ax=aw+160
aV= *_i64(a,uint32(l2)+8)
if aV==0{goto z
}
V=aV
A:F= *_i32(a,uint32(ax)+16)
bi= *_i32(a,uint32(ax)+12)
ay= *_i32(a,uint32(F+(bi|base.I32_wrap_i64(V))<<2))
if ay== -1{goto B
}
G=ay+F
az= *_i32(a,uint32(G)+24)
if az==l2{I=G
goto i
}
p=G
q=az
C:bH= *_i64(a,uint32(p)+16)
if bH!=V{goto d
}
if q==0{goto d
}
aA= *_i32(a,uint32(q)+16)
bj= *_i32(a,uint32(l2)+16)
if aA!=bj{goto d
}
bk=Fn37983(m,q+20,l2+20,aA)
a=m.M
if bk==0{I=p
goto i
}
d:aB= *_i32(a,uint32(p)+12)
if aB== -1{goto D
}
H=aB+F
aC= *_i32(a,uint32(H)+24)
if aC!=l2{p=H
q=aC
goto C
}
I=H
i:r=I
j:if r==0{b=c
goto a
}
aD=r
E:bl=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if bl&1!=0{b=c
goto a
}
d= *_i32(a,uint32(aD))
J= *_i32(a,uint32(d)+12)
if J&2048!=0{b=c
goto a
}
s= *_i32(a,uint32(d)+24)
bm=int32(*_u8(a,uint32(s)+16))
if bm&2!=0{b=c
goto a
}
if J&1!=0{goto e
}
K= *(*int32)(unsafe.Add(a,_consts[39]))
aE=J&4
if aE!=0{goto k
}
if s==K{goto k
}
L=s
F:N= *_i32(a,uint32(L)+8)
if N==0{b=c
goto a
}
bn=int32(*_u8(a,uint32(L)+18))
if bn&2!=0{goto G
}
bo= *(*int32)(unsafe.Add(a,_consts[41]))
aF=Fn13252(m,bo,N)
a=m.M
bp=m.ExcPending
if bp!=0{goto c
}
if aF==0{b=c
goto a
}
O=aF
H:if O!=K{L=O
goto F
}
e:aG=int32(*_u8(a,uint32(d)+8))
if uint32(aG)<=6{goto I
}
if aG!=7{b=c
goto a
}
e= *_i32(a,uint32(d))
*_i32(a,uint32(i)+12)=50
Q=i+12
R=0
bs=m.G0
bt=m.G4
if bs-bt<65536{goto J
}
bu=m.G0
m.G0=bu-32
aK= *_i32(a,uint32(Q))
aL= *_i32(a,uint32(e)+24)
if uint32(aK)<uint32(aL){u=R
goto f
}
*_i32(a,uint32(Q))=aK-aL
aM= *_i32(a,uint32(e)+20)
if aM!=0{goto K
}
L:u=1
f:by=m.G0
m.G0=by+32
if u==0{b=c
goto a
}
bz= *_i32(a,uint32(d)+4)
aQ= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+8)=aQ
*_i32(a,uint32(l0)+4)=bz
*_i32(a,uint32(l0))=e
T=1
if aQ&65280==0{b=T
goto a
}
aR= *_i32(a,uint32(e)+4)
if aR&15!=8{goto M
}
aS=0
N:if aS!=0{aT=T
goto l
}
bA= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bA+1
b=T
a:m.G0=i+16
return b
r:Z=20
aX=Fn13678(m,l1+Z,v,Y+Z,v)
a=m.M
if aX!=0{aY= *(*int32)(unsafe.Add(a,_consts[18]))
aZ= *_i32(a,uint32(l1)+16)
g=aZ
w=aY
goto s
}
h=1
goto b
t:ab=20
a1=Fn13678(m,l1+ab,g,aa+ab,g)
a=m.M
if a1!=0{a2= *(*int32)(unsafe.Add(a,_consts[18]))
a3= *_i32(a,uint32(l1)+16)
j=a3
ac=a2
goto u
}
h=2
goto b
v:h=0
goto b
w:af=0
goto x
y:switch h{case 0:goto O
case 1:goto P
default:b=c
goto a
}
m:aq=ap+160
aU= *_i64(a,uint32(l2)+8)
if aU==0{goto Q
}
U=aU
R:B= *_i32(a,uint32(aq)+16)
bc= *_i32(a,uint32(aq)+12)
ar= *_i32(a,uint32(B+(bc|base.I32_wrap_i64(U))<<2))
if ar== -1{goto S
}
C=ar+B
as= *_i32(a,uint32(C)+24)
if as==l2{E=C
goto n
}
l=C
n=as
T:bE= *_i64(a,uint32(l)+16)
if bE!=U{goto g
}
if n==0{goto g
}
at= *_i32(a,uint32(n)+16)
bd= *_i32(a,uint32(l2)+16)
if at!=bd{goto g
}
be=Fn37983(m,n+20,l2+20,at)
a=m.M
if be==0{E=l
goto n
}
g:au= *_i32(a,uint32(l)+12)
if au== -1{goto U
}
D=au+B
av= *_i32(a,uint32(D)+24)
if av!=l2{l=D
n=av
goto T
}
E=D
n:o=E
o:if o!=0{aD=o
goto E
}
b=c
goto a
O:ah= *_i32(a,uint32(k)+4)
f= *_i32(a,uint32(ah)+16)
a8= *_i32(a,uint32(l1)+16)
if f!=a8{goto h
}
ai=20
aj=l1+ai
ak=ah+ai
if aj==ak{goto V
}
if f==0{goto p
}
x=aj
y=ak
al=f
W:a9=int32(*_u8(a,uint32(x)))
am=int32(*_u8(a,uint32(a9)+uint32(_consts[43])))
ba=int32(*_u8(a,uint32(y)))
an=int32(*_u8(a,uint32(ba)+uint32(_consts[43])))
if am==an{goto X
}
A=am-an
q:if A!=0{goto h
}
bb= *(*int32)(unsafe.Add(a,_consts[39]))
ap=bb
goto m
P:ag= *(*int32)(unsafe.Add(a,_consts[44]))
if ag==0{b=c
goto a
}
a6=int32(*_u8(a,uint32(ag)+6))
if a6&64!=0{b=c
goto a
}
a7=int32(*_u8(a,uint32(k)+16))
if a7&2==0{ap=k
goto m
}
b=c
goto a
V:A=0
goto q
p:A=base.B2i32(uint32(f)<uint32(f))-base.B2i32(uint32(f)<uint32(f))
goto q
X:z=1
ao=al-z
if ao!=0{x=x+z
y=y+z
al=ao
goto W
}
goto p
Q:bC=Fn13772(m,l2)
a=m.M
bD= *_i64(a,uint32(l2)+8)
U=bD
goto R
S:o=0
goto o
U:o=0
goto o
c:return 0
z:bF=Fn13772(m,l2)
a=m.M
bG= *_i64(a,uint32(l2)+8)
V=bG
goto A
B:r=0
goto j
D:r=0
goto j
k:if s==K{goto e
}
if aE!=0{b=c
goto a
}
goto e
G:O=N
goto H
l:Fn13807(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto c
}
b=aT
goto a
I:t= *_i32(a,uint32(d))
bq= *_i32(a,uint32(d)+4)
aH= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l0)+8)=aH
*_i32(a,uint32(l0)+4)=bq
*_i32(a,uint32(l0))=t
P=1
if aH&65280==0{b=P
goto a
}
aI= *_i32(a,uint32(t)+4)
if aI&15!=8{goto Y
}
aJ=0
Z:if aJ!=0{aT=P
goto l
}
br= *_i32(a,uint32(t))
*_i32(a,uint32(t))=br+1
b=P
goto a
Y:aJ=aI&128
goto Z
J:base.Wasm_trap_unreachable()
for{}
K:bv= *_i32(a,uint32(e)+8)
bw= *_i32(a,uint32(e)+16)
S=bw+8
aN=aM
aa:aO=int32(*_u8(a,uint32(S)))
if 7<=uint32(aO){goto ab
}
ac:aP=aN-1
if aP!=0{S=S+(32-bv<<2&16)
aN=aP
goto aa
}
goto L
ab:if aO!=7{u=R
goto f
}
bx=Fn11880(m,e,Q)
a=m.M
if bx==0{u=R
goto f
}
goto ac
M:aS=aR&128
goto N
}
func Fn12587(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,I,J,K,f,L,n,o,N,O,p,P,Q,q,r,s int32
var t,R,S,g,u,T,h,U,V,c,v,w,W,X,Y,b int32
var Z,aa,ab,x,ac,ad,y,z,A,ae,i,B,af,e,ag,C int32
var ah,ai,d,D,aj,ak,j,k,al,E,am,an,l,ao,F,ap int32
var G,aq,ar,as,at int32
var au,av int64
H=m.G0
I=m.G4
if H-I<65536{goto g
}
J=m.G0
m.G0=J-32
*_i32(a,uint32(l0))=l1
K= *_i32(a,uint32(l1)+4)
f=l0+K
L=int32(*_u8(a,uint32(f)+8))
if L!=8{goto h
}
q= *_i32(a,uint32(f))
r= *_i32(a,uint32(l1)+8)
s=l0+r
t=int32(*_u8(a,uint32(s)+8))
if t==0{goto i
}
g=s
u=t
j:if u&255==6{goto k
}
h=Fn13649(m,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if h!=0{c=h
v=h
goto d
}
V= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+V)+8)=0
b:an= *_i32(a,uint32(l1)+4)
l=l0+an
ao=int32(*_u8(a,uint32(l)+9))
if ao==0{goto e
}
F= *_i32(a,uint32(l))
ap= *_i32(a,uint32(F))
G=ap-1
*_i32(a,uint32(F))=G
if G!=0{goto e
}
aq= *_i32(a,uint32(l))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e:as= *_i32(a,uint32(l0))
at=m.G0
m.G0=at+32
return as+28
g:base.Wasm_trap_unreachable()
for{}
h:n= *_i32(a,uint32(l1)+8)
o=l0+n
N=int32(*_u8(a,uint32(o)+8))
if N!=0{goto l
}
Fn12090(m,n,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
p=28089048
m:Fn11496(m,f,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Q)+8)=1
goto b
l:p=o
goto m
a:return 0
i:Fn12090(m,r,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
g=28089048
u=S
goto j
d:w=0
W= *_i32(a,uint32(l1)+12)
X= *_i32(a,uint32(q)+20)
Y= *_i32(a,uint32(X)+20)
b=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,q,v,w,w,l0+W)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if c==0{goto c
}
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{goto c
}
ab= *_i32(a,uint32(c))
x=ab-1
*_i32(a,uint32(c))=x
if x!=0{goto c
}
Fn11415(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:ad= *_i32(a,uint32(l1)+12)
if l0+ad!=b{goto n
}
ai=int32(*_u8(a,uint32(b)+8))
if ai!=10{goto b
}
d= *_i32(a,uint32(b))
D= *_i32(a,uint32(d))
if D==1{goto o
}
*_i32(a,uint32(d))=D-1
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
al= *_i32(a,uint32(j)+12)
E= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+8)=E
*_i32(a,uint32(b)+4)=al
*_i32(a,uint32(b))=k
if E&65280==0{goto b
}
am= *_i32(a,uint32(k))
*_i32(a,uint32(k))=am+1
goto b
k:T= *_i32(a,uint32(g))
c=0
v=T
goto d
n:y= *_i32(a,uint32(b)+8)
if y&65280==0{e=b
goto f
}
if y&255==10{goto p
}
i=b
q:B= *_i32(a,uint32(i))
af= *_i32(a,uint32(B))
*_i32(a,uint32(B))=af+1
e=i
f:au= *_i64(a,uint32(e))
ag= *_i32(a,uint32(l1)+12)
C=l0+ag
ah= *_i32(a,uint32(e)+8)
*_i32(a,uint32(C)+8)=ah
*_i64(a,uint32(C))=au
goto b
p:z= *_i32(a,uint32(b))
A=z+8
ae=int32(*_u8(a,uint32(z)+17))
if ae==0{e=A
goto f
}
i=A
goto q
o:av= *_i64(a,uint32(d)+8)
aj= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=aj
*_i64(a,uint32(b))=av
Fn11458(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
goto b
}
func Fn12593(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,Q,e,g,n,o,p,q,r,s,R,t,u,S int32
var T,v,U,V,w,x,y,z,A,W,X,h,B,Y,i,Z int32
var aa,c,C,D,ab,ac,ad,b,ae,af,ag,E,ah,ai,F,G int32
var H,aj,j,I,ak,f,al,J,am,an,d,K,ao,ap,k,l int32
var aq,L,ar,as,at int32
var au,av int64
N=m.G0
O=m.G4
if N-O<65536{goto g
}
P=m.G0
m.G0=P-32
*_i32(a,uint32(l0))=l1
Q= *_i32(a,uint32(l1)+4)
e=l0+Q
g=int32(*_u8(a,uint32(e)+8))
if g==8{w=e
goto d
}
if g==10{goto h
}
r=g
s=e
i:if r==0{goto j
}
k:t= *_i32(a,uint32(l1)+8)
u=l0+t
S=int32(*_u8(a,uint32(u)+8))
if S!=0{goto l
}
Fn12090(m,t,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
v=28089048
m:Fn11496(m,s,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+V)+8)=1
b:as= *_i32(a,uint32(l0))
at=m.G0
m.G0=at+32
return as+28
g:base.Wasm_trap_unreachable()
for{}
d:x= *_i32(a,uint32(w))
y= *_i32(a,uint32(l1)+8)
z=l0+y
A=int32(*_u8(a,uint32(z)+8))
if A==0{goto n
}
h=z
B=A
o:if B&255==6{goto p
}
i=Fn13649(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if i!=0{c=i
C=i
goto e
}
aa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aa)+8)=0
goto b
h:n= *_i32(a,uint32(e))
o=8
p=n+o
q=int32(*_u8(a,uint32(n)+16))
if q==o{w=p
goto d
}
r=q
s=p
goto i
j:Fn12084(m,l0)
a=m.M
R=m.ExcPending
if R==0{goto k
}
a:return 0
l:v=u
goto m
n:Fn12090(m,y,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
h=28089048
B=X
goto o
e:D=0
ab= *_i32(a,uint32(l1)+12)
ac= *_i32(a,uint32(x)+20)
ad= *_i32(a,uint32(ac)+20)
b=m.T0[ad].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,x,C,D,D,l0+ab)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if c==0{goto c
}
af=int32(*_u8(a,uint32(c)+4))
if af&64!=0{goto c
}
ag= *_i32(a,uint32(c))
E=ag-1
*_i32(a,uint32(c))=E
if E!=0{goto c
}
Fn11415(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:ai= *_i32(a,uint32(l1)+12)
if l0+ai!=b{goto q
}
an=int32(*_u8(a,uint32(b)+8))
if an!=10{goto b
}
d= *_i32(a,uint32(b))
K= *_i32(a,uint32(d))
if K==1{goto r
}
*_i32(a,uint32(d))=K-1
k= *_i32(a,uint32(b))
l= *_i32(a,uint32(k)+8)
aq= *_i32(a,uint32(k)+12)
L= *_i32(a,uint32(k)+16)
*_i32(a,uint32(b)+8)=L
*_i32(a,uint32(b)+4)=aq
*_i32(a,uint32(b))=l
if L&65280==0{goto b
}
ar= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ar+1
goto b
p:Y= *_i32(a,uint32(h))
c=0
C=Y
goto e
q:F= *_i32(a,uint32(b)+8)
if F&65280==0{f=b
goto f
}
if F&255==10{goto s
}
j=b
t:I= *_i32(a,uint32(j))
ak= *_i32(a,uint32(I))
*_i32(a,uint32(I))=ak+1
f=j
f:au= *_i64(a,uint32(f))
al= *_i32(a,uint32(l1)+12)
J=l0+al
am= *_i32(a,uint32(f)+8)
*_i32(a,uint32(J)+8)=am
*_i64(a,uint32(J))=au
goto b
s:G= *_i32(a,uint32(b))
H=G+8
aj=int32(*_u8(a,uint32(G)+17))
if aj==0{f=H
goto f
}
j=H
goto t
r:av= *_i64(a,uint32(d)+8)
ao= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=ao
*_i64(a,uint32(b))=av
Fn11458(m,d)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
goto b
}
func Fn12708(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,c,F,k,G,H,g,r,s,I,J,h,K,b int32
var t,u,L,v,i,N,O,w,P,d,l,Q,R,n,S,T int32
var U,e,V,W,j,X,Y,Z,aa,ab,x,ac,ad,y,ae,af int32
var z,ag,o,ah,A,ai,f,aj,p,q,ak,B,al,am,an int32
var ao int64
C=m.G0
D=m.G4
if C-D<65536{goto g
}
E=m.G0
c=E-16
m.G0=c
*_i32(a,uint32(l0))=l1
F= *_i32(a,uint32(l1)+4)
k=l0+F
G=int32(*_u8(a,uint32(k)+8))
if G==12{goto h
}
g=k
i:r= *_i32(a,uint32(l1)+8)
s=l0+r
I=int32(*_u8(a,uint32(s)+8))
if I==0{goto j
}
h=s
k:K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+K
t=int32(*_u8(a,uint32(g)+8))
if t!=8{goto l
}
v=g
m:i= *_i32(a,uint32(v))
N=int32(*_u8(a,uint32(h)+8))
if N==6{goto n
}
w=Fn13655(m,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d=w
l=w
o:Q= *_i32(a,uint32(i)+20)
R= *_i32(a,uint32(Q)+36)
n=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,i,l,5,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if n==0{goto p
}
ab=int32(*_u8(a,uint32(n)+8))
switch ab{case 0:goto q
default:x=n
case 15:goto r
}
s: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=x
b:if d==0{goto c
}
ac=int32(*_u8(a,uint32(d)+4))
if ac&64!=0{goto c
}
ad= *_i32(a,uint32(d))
y=ad-1
*_i32(a,uint32(d))=y
if y!=0{goto c
}
Fn11415(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c:af= *_i32(a,uint32(l1)+4)
z=l0+af
ag=int32(*_u8(a,uint32(z)+9))
if ag==0{goto d
}
o= *_i32(a,uint32(z))
ah= *_i32(a,uint32(o))
A=ah-1
*_i32(a,uint32(o))=A
if A!=0{goto d
}
ai= *_i32(a,uint32(l1)+12)
f=l0+ai
aj=int32(*_u8(a,uint32(f)+8))
if aj!=12{goto e
}
p= *_i32(a,uint32(f))
q= *_i32(a,uint32(p))
ak= *_i32(a,uint32(p)+4)
B= *_i32(a,uint32(p)+8)
*_i32(a,uint32(f)+8)=B
*_i32(a,uint32(f)+4)=ak
*_i32(a,uint32(f))=q
if B&65280==0{goto e
}
al= *_i32(a,uint32(q))
*_i32(a,uint32(q))=al+1
e:Fn13802(m,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d:an= *_i32(a,uint32(l0))
m.G0=c+16
return an+28
g:base.Wasm_trap_unreachable()
for{}
h:H= *_i32(a,uint32(k))
g=H
goto i
j:Fn12090(m,r,l0)
a=m.M
J=m.ExcPending
if J==0{h=28089048
goto k
}
a:return 0
f: *_i32(a,uint32(b)+8)=1
goto c
l:if t!=10{goto f
}
u= *_i32(a,uint32(g))
L=int32(*_u8(a,uint32(u)+16))
if L!=8{goto f
}
v=u+8
goto m
n:O= *_i32(a,uint32(h))
d=0
l=O
goto o
p:T= *_i32(a,uint32(i)+20)
U= *_i32(a,uint32(T)+20)
e=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,i,l,5,c,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if b==e{goto t
}
aa= *(*int32)(unsafe.Add(a,_consts[1]))
if aa==0{x=e
goto s
}
*_i32(a,uint32(b)+8)=15
goto b
t:W=int32(*_u8(a,uint32(e)+8))
if W!=10{goto b
}
j= *_i32(a,uint32(e))
X= *_i32(a,uint32(j))
if X!=1{goto b
}
ao= *_i64(a,uint32(j)+8)
Y= *_i32(a,uint32(j)+16)
*_i32(a,uint32(e)+8)=Y
*_i64(a,uint32(e))=ao
Fn11458(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
q: *_i32(a,uint32(b)+8)=1
goto b
r: *_i32(a,uint32(b)+8)=15
goto b
}
func Fn12769(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,R,S,T,U,u,v,V,W,k,X,Y,Z,aa,b,ab int32
var l,w,x,ac,n,y,z,ad,ae,af,ag,ah,A,ai,aj,ak int32
var al,c,am,an,ao,ap,aq,o,ar,as,B,at,au,av,C,D int32
var f,aw,E,ax,p,q,F,G,H,g,I,h,J,ay,r,i int32
var j,az,K,aA,aB,L,N,O,s,aC,t,aD,aE,d,P,aF int32
var aG,aH,e,aI int32
Q=m.G0
R=m.G4
if Q-R<65536{goto h
}
S=m.G0
m.G0=S-32
*_i32(a,uint32(l0))=l1
T= *_i32(a,uint32(l0)+40)
U= *_i32(a,uint32(l1)+12)
u= *_i32(a,uint32(T+U))
if u==0{goto i
}
b=u
j:ab= *_i32(a,uint32(l1)+8)
l=l0+ab
w=int32(*_u8(a,uint32(l)+8))
if w!=6{goto k
}
n=l
l:y= *_i32(a,uint32(n))
z= *_i32(a,uint32(b)+300)
if z==0{goto m
}
ad=m.T0[z].(func(*base.Module,int32,int32)int32)(m,b,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=ad
n:if c==0{goto o
}
aq=int32(*_u8(a,uint32(c)))
if aq!=2{goto e
}
o= *_i32(a,uint32(c)+36)
if o&1!=0{goto p
}
B=o
q:if B!=0{goto e
}
Fn12102(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e:au=int32(*_u8(a,uint32(c)+4))
if au&16!=0{r=b
i=0
goto f
}
av=int32(*_u8(a,uint32(l0)+24))
if av!=8{goto g
}
C=776
D= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(D)+16)
if b==f{goto r
}
aw=int32(*_u8(a,uint32(b)+16))
if aw&1!=0{goto s
}
H=f
t:g= *_i32(a,uint32(H)+8)
I=base.B2i32(g==b)
if g==b{h=I
goto c
}
if g!=0{H=g
goto t
}
h=I
c:J=h
u:if J==0{goto g
}
ay= *_i32(a,uint32(l0)+16)
r=ay
i=C
f:j= *_i32(a,uint32(l1)+16)
az= *_i32(a,uint32(c)+44)
K=j+az+3
aA=int32(*_u8(a,uint32(c)))
if aA!=1{goto v
}
O=K
w:s=O<<4
aC= *(*int32)(unsafe.Add(a,_consts[46]))
t= *(*int32)(unsafe.Add(a,_consts[47]))
if uint32(aC-t)<uint32(s){goto x
}
*(*int32)(unsafe.Add(a,_consts[47]))=t+s
d=t
P=i
y: *_i32(a,uint32(d)+28)=j
*_i32(a,uint32(d)+24)=P
*_i32(a,uint32(d)+16)=r
*_i32(a,uint32(d)+12)=c
aF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=aF
e=l1+28
b:aI=m.G0
m.G0=aI+32
return e
h:base.Wasm_trap_unreachable()
for{}
i:v= *_i32(a,uint32(l1)+4)
V= *_i32(a,uint32(v))
W= *_i32(a,uint32(v)+16)
k=Fn12039(m,V,W,512)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if k==0{goto z
}
Z= *_i32(a,uint32(l0)+40)
aa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(Z+aa))=k
b=k
goto j
a:return 0
z:Y= *_i32(a,uint32(l0))
e=Y
goto b
m:ak=Fn13580(m,b,y,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=ak
goto n
d:A=0
Fn13876(m,A,8850268,A)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0))
e=aj
goto b
A:Fn12086(m,l0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[1]))
if ag==0{goto d
}
ah= *_i32(a,uint32(l0))
e=ah
goto b
k:switch w{case 0:goto A
default:goto d
case 10:}
x= *_i32(a,uint32(l))
ac=int32(*_u8(a,uint32(x)+16))
if ac!=6{goto d
}
n=x+8
goto l
o:am= *(*int32)(unsafe.Add(a,_consts[1]))
if am==0{goto B
}
C:ap= *_i32(a,uint32(l0))
e=ap
goto b
B:an= *_i32(a,uint32(n))
Fn12076(m,b,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto C
p:ar= *(*int32)(unsafe.Add(a,_consts[48]))
as= *_i32(a,uint32(ar+o))
B=as
goto q
g:Fn12077(m,c)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(l0))
e=aH
goto b
r:r=D
i=C
goto f
s:E= *_i32(a,uint32(f)+312)
if E==0{goto D
}
ax= *_i32(a,uint32(f)+328)
p=ax
q=E-1
E:F= *_i32(a,uint32(p))
G=base.B2i32(F==b)
if F==b{h=G
goto c
}
if q!=0{p=p+4
q=q-1
goto E
}
h=G
goto c
D:J=0
goto u
v:aB= *_i32(a,uint32(c)+60)
L= *_i32(a,uint32(c)+20)
if uint32(L)<uint32(j){goto F
}
N=j
G:O=aB+K-N
goto w
F:N=L
goto G
x:aD=Fn12045(m,s)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
d=aD
P=i|262144
goto y
}
func Fn12777(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,Q,R,S,T,b,U,V,W,n,u,v,X,o,w,x int32
var Y,Z,aa,ab,ac,y,ad,ae,af,ag,c,ah,ai,aj,ak,al int32
var p,am,an,z,ao,ap,aq,A,B,h,ar,C,as,q,r,D int32
var E,F,i,G,j,H,at,au,av,aw,I,J,ax,ay,g,e int32
var k,az,K,aA,aB,L,N,O,s,aC,t,aD,aE,d,P,aF int32
var f,aG int32
l=0
Q=m.G0
R=m.G4
if Q-R<65536{goto g
}
S=m.G0
m.G0=S-32
*_i32(a,uint32(l0))=l1
T= *_i32(a,uint32(l1)+4)
b=Fn12035(m,0,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if b==0{goto h
}
W= *_i32(a,uint32(l1)+8)
n=l0+W
u=int32(*_u8(a,uint32(n)+8))
if u!=6{goto i
}
o=n
j:w= *_i32(a,uint32(o))
x= *_i32(a,uint32(b)+300)
if x==0{goto k
}
Y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,b,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
l:if c==0{goto m
}
al=int32(*_u8(a,uint32(c)))
if al!=2{goto f
}
p= *_i32(a,uint32(c)+36)
if p&1!=0{goto n
}
z=p
o:if z!=0{goto f
}
Fn12102(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
f:ap=int32(*_u8(a,uint32(c)+4))
if ap&16==0{goto p
}
aw= *_i32(a,uint32(l1)+4)
I=1
if uint32(I)<uint32(aw&15-I){g=b
e=l
goto c
}
J= *_i32(a,uint32(l0)+16)
ax=int32(*_u8(a,uint32(l0)+24))
if ax!=8{g=J
e=l
goto c
}
ay= *_i32(a,uint32(J)+16)
g=ay
e=l
c:k= *_i32(a,uint32(l1)+16)
az= *_i32(a,uint32(c)+44)
K=k+az+3
aA=int32(*_u8(a,uint32(c)))
if aA!=1{goto q
}
O=K
r:s=O<<4
aC= *(*int32)(unsafe.Add(a,_consts[46]))
t= *(*int32)(unsafe.Add(a,_consts[47]))
if uint32(aC-t)<uint32(s){goto s
}
*(*int32)(unsafe.Add(a,_consts[47]))=t+s
d=t
P=e
t: *_i32(a,uint32(d)+28)=k
*_i32(a,uint32(d)+24)=P
*_i32(a,uint32(d)+16)=g
*_i32(a,uint32(d)+12)=c
aF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=aF
f=l1+28
b:aG=m.G0
m.G0=aG+32
return f
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:V= *_i32(a,uint32(l0))
f=V
goto b
k:af=Fn13580(m,b,w,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=af
goto l
d:y=0
Fn13876(m,y,8850268,y)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0))
f=ae
goto b
u:Fn12086(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[1]))
if ab==0{goto d
}
ac= *_i32(a,uint32(l0))
f=ac
goto b
i:switch u{case 0:goto u
default:goto d
case 10:}
v= *_i32(a,uint32(n))
X=int32(*_u8(a,uint32(v)+16))
if X!=6{goto d
}
o=v+8
goto j
m:ah= *(*int32)(unsafe.Add(a,_consts[1]))
if ah==0{goto v
}
w:ak= *_i32(a,uint32(l0))
f=ak
goto b
v:ai= *_i32(a,uint32(o))
Fn12076(m,b,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto w
n:am= *(*int32)(unsafe.Add(a,_consts[48]))
an= *_i32(a,uint32(am+p))
z=an
goto o
p:aq=int32(*_u8(a,uint32(l0)+24))
if aq!=8{goto x
}
A=776
B= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(B)+16)
if b==h{goto y
}
ar=int32(*_u8(a,uint32(b)+16))
if ar&1!=0{goto z
}
F=h
A:i= *_i32(a,uint32(F)+8)
G=base.B2i32(i==b)
if i==b{j=G
goto e
}
if i!=0{F=i
goto A
}
j=G
e:H=j
B:if H!=0{at= *_i32(a,uint32(l0)+16)
g=at
e=A
goto c
}
x:Fn12077(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(l0))
f=av
goto b
y:g=B
e=A
goto c
z:C= *_i32(a,uint32(h)+312)
if C==0{goto C
}
as= *_i32(a,uint32(h)+328)
q=as
r=C-1
D:D= *_i32(a,uint32(q))
E=base.B2i32(D==b)
if D==b{j=E
goto e
}
if r!=0{q=q+4
r=r-1
goto D
}
j=E
goto e
C:H=0
goto B
q:aB= *_i32(a,uint32(c)+60)
L= *_i32(a,uint32(c)+20)
if uint32(L)<uint32(k){goto E
}
N=k
F:O=aB+K-N
goto r
E:N=L
goto F
s:aD=Fn12045(m,s)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
d=aD
P=e|262144
goto t
}
func Fn12895(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,r,f,J,K,L,c,s,N,t,u,O,P,Q,v,R int32
var S,T,U,w,x,V,W,i,X,g,y,Y,Z,z,aa,ab int32
var d,h,A,ac,j,e,k,ad,ae,af,l,B,n,ag,ah,o int32
var C,D,E,F,G,p,ai,q,aj,H,ak,I,al,am,an,ao int32
var ap int64
_,_,_=L,O,S
b= *(*int32)(unsafe.Add(a,_consts[49]))
if b==0{goto j
}
i= *_i32(a,uint32(l0)+12)
X= *_i32(a,uint32(i)+68)
g=base.I32_div_s(b-X,int32(28))
y=int32(*_u8(a,uint32(b)+24))
if y==127{goto d
}
if y==70{goto d
}
d=g
h=i
e:A= *_i32(a,uint32(h)+92)
if A==0{goto k
}
ac= *_i32(a,uint32(h)+100)
j=0
e=ac
k= -1
l:ad= *_i32(a,uint32(e))
if uint32(d)<uint32(ad){n=k
goto f
}
ae= *_i32(a,uint32(e+4))
if uint32(ae)<=uint32(d){goto m
}
n:l=j
o:B=j+1
if A!=B{j=B
e=e+16
k=l
goto l
}
n=l
f:Fn12105(m,l0,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(b)+27))
if ah&6==0{goto b
}
o=int32(*_u8(a,uint32(b)+24))
C=o-54
if int32(1)<<(uint(C)%32)&262147!=0{goto p
}
D=0
q:if D!=0{goto b
}
if uint32(o-146)<2{goto b
}
if o==109{goto b
}
E=1
F=int32(*_u8(a,uint32(b)+24))
switch F-16{case 0,1,2,3,4,5,32,98,99,106,107,122,132,138:p=E
goto g
case 6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,100,101,102,103,104,105,108,109,110,111,112,113,114,115,116,117,118,119,120,121,123,124,125,126,127,128,129,130,131,133,134,135,136,137:goto h
default:}
G=F-180
if 16<uint32(G){goto h
}
if int32(1)<<(uint(G)%32)&82433!=0{p=E
goto g
}
h:p=0
g:if p!=0{goto b
}
ai= *_i32(a,uint32(b)+12)
q=l0+ai
aj=int32(*_u8(a,uint32(q)+9))
if aj==0{goto b
}
H= *_i32(a,uint32(q))
ak= *_i32(a,uint32(H))
I=ak-1
*_i32(a,uint32(H))=I
if I!=0{goto b
}
al= *_i32(a,uint32(q))
Fn13802(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:an=Fn12896(m,l0,l1,n,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return an
j:r= *_i32(a,uint32(l0)+4)
if r!=0{goto r
}
s:x= -1
V=Fn12896(m,l0,l1,x,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return V
r:f=r
t:J= *_i32(a,uint32(f)+32)
*_i32(a,uint32(l0)+4)=J
K=int32(*_u8(a,uint32(f)+26))
if K&4!=0{goto u
}
*(*int32)(unsafe.Add(a,_consts[47]))=f
c:w= *_i32(a,uint32(l0)+4)
if w!=0{f=w
goto t
}
goto s
u:L=28089384
c= *(*int32)(unsafe.Add(a,_consts[50]))
s= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[50]))=s
ap= *_i64(a,uint32(s))
*(*int64)(unsafe.Add(a,_consts[47]))=ap
N= *_i32(a,uint32(c)+4)
t=N-c
if t==16384{goto v
}
v= *(*int32)(unsafe.Add(a,_consts[51]))
if 31<uint32(v){goto i
}
R= *(*int32)(unsafe.Add(a,_consts[52]))
if t!=R{goto i
}
S=28090640
T= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(c)+8)=T
*(*int32)(unsafe.Add(a,_consts[51]))=v+1
*(*int32)(unsafe.Add(a,_consts[53]))=c
goto c
v:u= *(*int32)(unsafe.Add(a,_consts[54]))
if uint32(u)<=31{goto w
}
Fn11415(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
w:O=28090648
P= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(c)+8)=P
*(*int32)(unsafe.Add(a,_consts[54]))=u+1
*(*int32)(unsafe.Add(a,_consts[55]))=c
goto c
a:return 0
i:Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
d:Y=int32(*_u8(a,uint32(b)+16))
if Y&1==0{goto x
}
Z= *_i32(a,uint32(b)+8)
z=Z+g
Fn12106(m,l0,g,z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+12)
d=z
h=ab
goto e
x:d=g
h=i
goto e
k:n= -1
goto f
m:af= *_i32(a,uint32(e+12))
if uint32(af)<uint32(d){l=k
goto o
}
goto n
p:D=base.B2i32(uint32(C)<=18)
goto q
}
func Fn13042(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,w,g,h,x,y,z,A,i,B,j,C,D,E,F,k int32
var G,H,I,J,e,K,L,l,N,n,O,P,o,d,Q,p int32
var R,S,T,q,f,U,r,V,W,X,Y,Z,aa,c,s,ab int32
var t,u,ac,ad,ae,v,af,ag,ah,ai,aj int32
var ak int64
_,_,_=aa,ac,ag
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l0)+40)
g= *_i32(a,uint32(l1)+16)
h= *_i32(a,uint32(l1)+8)
x= *_i32(a,uint32(h)+12)
y= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(y))
A= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(i)+12)
j=b+16
C= *_i32(a,uint32(b)+12)
D= *_i32(a,uint32(b)+28)
E=int32(*_u8(a,uint32(b)+27))
if E&8!=0{goto f
}
k=0
g:G= *_i32(a,uint32(h))
H= *_i32(a,uint32(i)+104)
Fn13722(m,l0+A,B,j,C,D,b+48,k,G,H,l1+20,w+g&-4,z,g&3,x)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(b)+27))
if J&8==0{goto d
}
e= *_i32(a,uint32(b)+44)
K=int32(*_u8(a,uint32(e)+4))
if K&64!=0{goto d
}
L= *_i32(a,uint32(e))
l=L-1
*_i32(a,uint32(e))=l
if l!=0{goto d
}
Fn13315(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
d:n= *_i32(a,uint32(b)+12)
O=int32(*_u8(a,uint32(n)+6))
if O&4!=0{goto h
}
i:o= *_i32(a,uint32(b)+24)
if o&2097152!=0{goto j
}
if o&4194304==0{goto b
}
q= *_i32(a,uint32(b)+12)
f=q-48
U= *_i32(a,uint32(f))
r=U-1
*_i32(a,uint32(f))=r
if r==0{goto k
}
W= *_i32(a,uint32(q-44))
if W&-1008!=0{goto b
}
Fn13207(m,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:Y= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l0)+4)=Y
Z=int32(*_u8(a,uint32(b)+26))
if Z&4!=0{goto l
}
*(*int32)(unsafe.Add(a,_consts[47]))=b
c:aj= *_i32(a,uint32(l0))
return aj+28
f:F= *_i32(a,uint32(b)+44)
k=F
goto g
a:return 0
h:Fn13573(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto i
j:d= *_i32(a,uint32(j))
Q= *_i32(a,uint32(d))
p=Q-1
*_i32(a,uint32(d))=p
if p==0{goto m
}
S= *_i32(a,uint32(d)+4)
if S&-1008!=0{goto b
}
Fn13207(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
m:Fn13596(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
k:Fn13596(m,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
l:aa=28089384
c= *(*int32)(unsafe.Add(a,_consts[50]))
s= *_i32(a,uint32(c)+8)
*(*int32)(unsafe.Add(a,_consts[50]))=s
ak= *_i64(a,uint32(s))
*(*int64)(unsafe.Add(a,_consts[47]))=ak
ab= *_i32(a,uint32(c)+4)
t=ab-c
if t==16384{goto n
}
v= *(*int32)(unsafe.Add(a,_consts[51]))
if 31<uint32(v){goto e
}
af= *(*int32)(unsafe.Add(a,_consts[52]))
if t!=af{goto e
}
ag=28090640
ah= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(c)+8)=ah
*(*int32)(unsafe.Add(a,_consts[51]))=v+1
*(*int32)(unsafe.Add(a,_consts[53]))=c
goto c
n:u= *(*int32)(unsafe.Add(a,_consts[54]))
if uint32(u)<=31{goto o
}
Fn11415(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
o:ac=28090648
ad= *(*int32)(unsafe.Add(a,_consts[55]))
*_i32(a,uint32(c)+8)=ad
*(*int32)(unsafe.Add(a,_consts[54]))=u+1
*(*int32)(unsafe.Add(a,_consts[55]))=c
goto c
e:Fn11415(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto c
goto c
}
func Fn13219(m*base.Module,l0 int32,l1 int32){a:=m.M
var B,C,D,b,E,g,l,F,h,i,e,n,o,p,c,G int32
var H,I,J,K,L,N,O,P,j,q,k,Q,d,R,S,T int32
var U,V,r,W,X,Y,Z,aa,ab,ac,s,t,ad,u,ae,v int32
var w,af,x,ag,y,z,A,ah,ai int32
var f int64
B=m.G0
C=m.G4
if B-C<65536{goto f
}
D=m.G0
m.G0=D-32
b= *(*int32)(unsafe.Add(a,_consts[56]))
g:E=1
*(*uint8)(unsafe.Add(a,_consts[57]))=uint8(E)
g= *(*int32)(unsafe.Add(a,_consts[58]))
l= *(*int32)(unsafe.Add(a,_consts[59]))
if g!=l{goto h
}
i:k=0
*(*uint8)(unsafe.Add(a,_consts[57]))=uint8(k)
Q=m.G0
d=Q-32
m.G0=d
R= *_i32(a,uint32(b)+192)
*_i32(a,uint32(R)+32)=k
S= *(*int32)(unsafe.Add(a,_consts[60]))
*_i32(a,uint32(b)+112)=S
T= *(*int32)(unsafe.Add(a,_consts[34]))
*_i32(a,uint32(b)+188)=T
U= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+108)=k
f=0
*_i64(a,uint32(d))=f
*_i64(a,uint32(d)+8)=f
*_i64(a,uint32(d)+16)=f
*_i64(a,uint32(d)+24)=f
*_i32(a,uint32(d))=U
*_i32(a,uint32(d)+16)=1
Fn13187(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
r=int32(*_u8(a,uint32(d)+24))
if r&2==0{goto j
}
*(*int32)(unsafe.Add(a,_consts[61]))=0
Fn13860(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
k:ai=m.G0
m.G0=ai+32
return
b:goto k
c:Fn13207(m,A)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
d:if z&-1008!=0{goto b
}
A=y
goto c
l:af=int32(*_u8(a,uint32(b)+17))
if af&2==0{goto b
}
x= *_i32(a,uint32(b)+8)
ag= *_i32(a,uint32(x)+4)
y=x
z=ag
goto d
m:t= *_i32(a,uint32(c)+4)
if t==26{goto n
}
v=c
w=t
o:if w&-1008==0{A=v
goto c
}
goto b
p:ab= *(*int32)(unsafe.Add(a,_consts[56]))
if b==ab{goto q
}
r:ac= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ac-1
s= *_i32(a,uint32(b)+4)
if s==26{goto l
}
y=b
z=s
goto d
h:F= *(*int32)(unsafe.Add(a,_consts[62]))
h=g<<2
i=g
e=F
s:n=h+e
o= *_i32(a,uint32(n))
p=3
if o&p!=p{j=e
goto e
}
c=o& -4
*_i32(a,uint32(n))=c
G=int32(*_u8(a,uint32(c)+5))
if G&1!=0{j=e
goto e
}
*(*int32)(unsafe.Add(a,_consts[58]))=i
H= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=H|256
I= *_i32(a,uint32(c))
*_i32(a,uint32(c))=I+1
J= *_i32(a,uint32(c)+20)
K= *_i32(a,uint32(J)+8)
m.T0[K].(func(*base.Module,int32))(m,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(c))
*_i32(a,uint32(c))=N-1
O= *(*int32)(unsafe.Add(a,_consts[56]))
if O!=b{goto m
}
P= *(*int32)(unsafe.Add(a,_consts[62]))
j=P
e:q=i+1
if l!=q{h=h+4
i=q
e=j
goto s
}
goto i
a:return
t:aa=int32(*_u8(a,uint32(b)+48))
if aa&4==0{goto g
}
goto p
j:if r&1!=0{goto u
}
Fn13803(m,d+8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v:m.G0=d+32
goto t
u:W= *_i32(a,uint32(d)+8)
Fn11965(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto v
q: *(*int32)(unsafe.Add(a,_consts[56]))=0
goto r
n:ad=int32(*_u8(a,uint32(c)+17))
if ad&2==0{goto b
}
u= *_i32(a,uint32(c)+8)
ae= *_i32(a,uint32(u)+4)
v=u
w=ae
goto o
}
func Fn13291(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var x,y,ac,ad,ae,af,ag,ah,ai,aj,e,z,c,ak,A,al int64
var B,am,C,an,D,ao,E,ap,F,aq,G,h,ar,as int64
var b,H,I,J,K,i,d,L,j,k,l,n,o,N,O,at int32
var au,av,P,aw,Q,R,p,q,ax,r,s,t,S,T,U,u int32
var V,v,W,ay,az,aA,aB,w,X,aC,Y,aD,aE,Z,aF,aG int32
var aH,aI,f,g,aa,aJ,aK,aL,aM,ab,aN,aO,aP int32
_,_=au,aA
x=5381
if 8<=uint32(l2){goto l
}
d=l1
L=l2
c=x
m:switch L-1{case 0:N=d
F=c
goto e
case 1:o=d
E=c
goto f
case 2:n=d
D=c
goto g
case 3:l=d
C=c
goto h
case 4:k=d
B=c
goto i
case 5:j=d
A=c
goto j
case 6:goto n
default:G=c
}
o:h=G|int64(-9223372036854775807-1)
O= *_i32(a,uint32(l0)+8)
if O&12!=0{goto p
}
P= *_i32(a,uint32(l0)+16)
aw= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(P+(aw|base.I32_wrap_i64(h))<<2))
if Q== -1{goto c
}
R=Q
q:p=R+P
ar= *_i64(a,uint32(p)+16)
if ar!=h{goto a
}
q= *_i32(a,uint32(p)+24)
if q==0{goto a
}
ax= *_i32(a,uint32(q)+16)
if ax!=l2{goto a
}
r=0
if l2==r{v=r
goto k
}
s=q+20
t=l1
S=l2
r:T=int32(*_u8(a,uint32(s)))
U=int32(*_u8(a,uint32(t)))
if T==U{goto s
}
v=T-U
k:if v!=0{goto a
}
return 0
l:b=l1
H=l2
y=x
t:I=7
ac=int64(*_i8(a,uint32(b+I)))
ad=int64(*_i8(a,uint32(b+6)))
ae=int64(*_i8(a,uint32(b+5)))
af=int64(*_i8(a,uint32(b+4)))
ag=int64(*_i8(a,uint32(b+3)))
ah=int64(*_i8(a,uint32(b+2)))
ai=int64(*_i8(a,uint32(b+1)))
aj=int64(*_i8(a,uint32(b)))
e=33
z=ac+(ad+(ae+(af+(ag+(ah+(ai+(aj+y*e)*e)*e)*e)*e)*e)*e)*e
J=8
K=b+J
i=H-J
if uint32(I)<uint32(i){b=K
H=i
y=z
goto t
}
d=K
L=i
c=z
goto m
e:aq=int64(*_i8(a,uint32(N)))
G=aq+F*33
goto o
f:ap=int64(*_i8(a,uint32(o)))
N=o+1
F=ap+E*33
goto e
g:ao=int64(*_i8(a,uint32(n)))
o=n+1
E=ao+D*33
goto f
h:an=int64(*_i8(a,uint32(l)))
n=l+1
D=an+C*33
goto g
i:am=int64(*_i8(a,uint32(k)))
l=k+1
C=am+B*33
goto h
j:al=int64(*_i8(a,uint32(j)))
k=j+1
B=al+A*33
goto i
n:ak=int64(*_i8(a,uint32(d)))
j=d+1
A=ak+c*33
goto j
d:w= *_i32(a,uint32(l0)+20)
X=1
*_i32(a,uint32(l0)+20)=w+X
aC= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=aC+X
Y=(l2+28)& -8
aD= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(l0)+4)
Z=aE&128
if Z!=0{goto u
}
aH=Fn11462(m,Y)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
f=aH
v:g=w<<5+aD
*_i32(a,uint32(f)+16)=l2
*_i32(a,uint32(f))=1
*_i32(a,uint32(f)+4)=Z|22
aa=f+20
if l2!=0{goto w
}
x:aJ=0
*_u8(a,uint32(l2+aa))=uint8(aJ)
*_i32(a,uint32(g)+24)=f
*_i64(a,uint32(g)+16)=h
aK= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aK& -17
*_i64(a,uint32(f)+8)=h
as= *_i64(a,uint32(l3))
aL= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(g)+8)=aL
*_i64(a,uint32(g))=as
aM= *_i32(a,uint32(l0)+12)
ab=(aM|base.I32_wrap_i64(h))<<2
aN= *_i32(a,uint32(l0)+16)
aO= *_i32(a,uint32(ab+aN))
*_i32(a,uint32(g)+12)=aO
aP= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aP+ab))=w<<5
return g
c:ay= *_i32(a,uint32(l0)+20)
az= *_i32(a,uint32(l0)+28)
if uint32(ay)<uint32(az){goto d
}
aA=Fn13288(m,l0,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
goto d
p:if O&8!=0{goto y
}
au=Fn13267(m,l0,0)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
goto c
y:Fn13265(m,l0)
a=m.M
at=m.ExcPending
if at==0{goto d
}
b:return 0
a:W= *_i32(a,uint32(p)+12)
if W!= -1{R=W
goto q
}
goto c
s:u=1
V=S-u
if V!=0{s=s+u
t=t+u
S=V
goto r
}
v=r
goto k
u:aF=Fn11413(m,Y)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
f=aF
goto v
w:base.MemoryCopy(m,aa,l1,l2)
goto x
}
func Fn13580(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aE,g,x,e,y,aF,Q,z,R,l,n,S,aG,aH,T,A int32
var U,B,o,aI,V,aJ,c,aK,W,C,D,E,aL,X,f,aM int32
var aN,Y,Z,F,G,aa,H,ab,aO,ac,h,aP,aQ,I,aR,aS int32
var ad,p,i,aT,ae,aU,J,K,af,ag,ah,q,ai,r,aj,aV int32
var ak,aW,al,am,an,aX,aY,aZ,ao,j,a0,a1,L,a2,a3,ap int32
var s,k,a4,aq,a5,N,O,ar,as,at,t,au,u,av,a6,aw int32
var a7,ax,ay,az,a8,b,a9,ba,aA,bb,bc,bd,be,bf,v,bg int32
var w,bh,bi,aB,bj,aC,bk,d int32
var aD,bl,bm,P,bn int64
_=bl
aE=m.G0
g=aE-16
m.G0=g
x=l0+48
if l2!=0{goto s
}
V=Fn13252(m,x,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if V==0{goto l
}
c=V
t:aK=int32(*_u8(a,uint32(c)+4))
if aK&1!=0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[34]))
if W!=0{goto u
}
v:f=0
m:aM= *_i32(a,uint32(c)+12)
if f==aM{goto c
}
aN= *_i32(a,uint32(c)+4)
if aN&4!=0{goto n
}
Y= *_i32(a,uint32(c)+16)
if Y!=0{goto w
}
Z=c
x:F= *_i32(a,uint32(Z)+12)
if F!=0{goto y
}
z:if f==0{goto n
}
H=f
A:if H==F{goto c
}
ab= *_i32(a,uint32(H)+8)
if ab!=0{H=ab
goto A
}
n:aO= *_i32(a,uint32(l0)+256)
if aO==0{goto d
}
ac= *(*int32)(unsafe.Add(a,_consts[34]))
if ac==0{goto e
}
h=ac
B:aP=int32(*_u8(a,uint32(h)+24))
if aP==8{goto C
}
I= *_i32(a,uint32(h)+12)
if I!=0{goto D
}
E:ad= *_i32(a,uint32(h)+32)
if ad!=0{h=ad
goto B
}
e:p=0
F:if p==0{goto d
}
i= *_i32(a,uint32(p)+16)
if l0!=i{goto G
}
ak=i
H:aW= *_i32(a,uint32(ak)+256)
am=aW
I:an=Fn13572(m,am,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if an!=0{b=an
goto f
}
J:Fn13577(m,c,l1,f)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d=0
b:m.G0=g+16
return d
f:a9=int32(*_u8(a,uint32(b)+4))
if a9&64!=0{goto K
}
aA= *_i32(a,uint32(b)+12)
bb=int32(*_u8(a,uint32(aA)+16))
if bb&2==0{goto L
}
bc= *_i32(a,uint32(aA)+4)
bd= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g)+4)=bd
*_i32(a,uint32(g))=bc
Fn13870(m,8192,8502276,g)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *(*int32)(unsafe.Add(a,_consts[1]))
if bf!=0{goto o
}
d=b
goto b
c:b=c
goto f
l:aZ= *_i32(a,uint32(l0)+256)
if aZ==0{goto g
}
ao= *(*int32)(unsafe.Add(a,_consts[34]))
if ao==0{goto h
}
j=ao
M:a0=int32(*_u8(a,uint32(j)+24))
if a0==8{goto N
}
L= *_i32(a,uint32(j)+12)
if L!=0{goto O
}
P:ap= *_i32(a,uint32(j)+32)
if ap!=0{j=ap
goto M
}
h:s=0
Q:if s==0{goto g
}
k= *_i32(a,uint32(s)+16)
if l0!=k{goto R
}
aw=k
S:a7= *_i32(a,uint32(aw)+256)
ay=a7
T:az=Fn13572(m,ay,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if az!=0{b=az
goto f
}
d=0
goto b
s:e= *_i32(a,uint32(l2))
aD= *_i64(a,uint32(e)+8)
if aD==0{goto U
}
P=aD
V:y= *_i32(a,uint32(x)+16)
aF= *_i32(a,uint32(x)+12)
Q= *_i32(a,uint32(y+(aF|base.I32_wrap_i64(P))<<2))
if Q== -1{goto W
}
z=Q+y
R= *_i32(a,uint32(z)+24)
if R==e{B=z
goto p
}
l=z
n=R
X:bn= *_i64(a,uint32(l)+16)
if bn!=P{goto i
}
if n==0{goto i
}
S= *_i32(a,uint32(n)+16)
aG= *_i32(a,uint32(e)+16)
if S!=aG{goto i
}
aH=Fn37983(m,n+20,e+20,S)
a=m.M
if aH==0{B=l
goto p
}
i:T= *_i32(a,uint32(l)+12)
if T== -1{goto Y
}
A=T+y
U= *_i32(a,uint32(A)+24)
if U!=e{l=A
n=U
goto X
}
B=A
p:o=B
q:if o==0{goto l
}
aI= *_i32(a,uint32(o))
c=aI
goto t
U:bl=Fn13772(m,e)
a=m.M
bm= *_i64(a,uint32(e)+8)
P=bm
goto V
W:o=0
goto q
Y:o=0
goto q
a:return 0
u:C=W
Z:D= *_i32(a,uint32(C)+12)
if D!=0{goto aa
}
ab:X= *_i32(a,uint32(C)+32)
if X!=0{C=X
goto Z
}
goto v
aa:E= *_i32(a,uint32(D)+12)
aL=int32(*_u8(a,uint32(D)))
if aL!=1{f=E
goto m
}
if E!=0{f=E
goto m
}
goto ab
w:Z=Y
goto x
y:G=F
ac:if G==f{goto c
}
aa= *_i32(a,uint32(G)+8)
if aa!=0{G=aa
goto ac
}
goto z
d:al= *_i32(a,uint32(l0)+260)
if al==0{goto J
}
am=al
goto I
C:aQ= *_i32(a,uint32(h)+16)
p=aQ
goto F
D:aR=int32(*_u8(a,uint32(I)))
if aR!=1{goto e
}
aS= *_i32(a,uint32(I)+12)
if aS!=0{goto e
}
goto E
G:aT=int32(*_u8(a,uint32(l0)+16))
if aT&1!=0{goto ad
}
ah=i
ae:q= *_i32(a,uint32(ah)+8)
ai=base.B2i32(q==l0)
if q==l0{r=ai
goto j
}
if q!=0{ah=q
goto ae
}
r=ai
j:aj=r
af:if aj==0{goto d
}
aV= *_i32(a,uint32(p)+16)
ak=aV
goto H
ad:ae= *_i32(a,uint32(i)+312)
if ae==0{goto ag
}
aU= *_i32(a,uint32(i)+328)
J=aU
K=ae-1
ah:af= *_i32(a,uint32(J))
ag=base.B2i32(af==l0)
if af==l0{r=ag
goto j
}
if K!=0{J=J+4
K=K-1
goto ah
}
r=ag
goto j
ag:aj=0
goto af
g:ax= *_i32(a,uint32(l0)+260)
if ax!=0{ay=ax
goto T
}
d=0
goto b
N:a1= *_i32(a,uint32(j)+16)
s=a1
goto Q
O:a2=int32(*_u8(a,uint32(L)))
if a2!=1{goto h
}
a3= *_i32(a,uint32(L)+12)
if a3!=0{goto h
}
goto P
R:a4=int32(*_u8(a,uint32(l0)+16))
if a4&1!=0{goto ai
}
at=k
aj:t= *_i32(a,uint32(at)+8)
au=base.B2i32(t==l0)
if t==l0{u=au
goto k
}
if t!=0{at=t
goto aj
}
u=au
k:av=u
ak:if av==0{goto g
}
a6= *_i32(a,uint32(s)+16)
aw=a6
goto S
ai:aq= *_i32(a,uint32(k)+312)
if aq==0{goto al
}
a5= *_i32(a,uint32(k)+328)
N=a5
O=aq-1
am:ar= *_i32(a,uint32(N))
as=base.B2i32(ar==l0)
if ar==l0{u=as
goto k
}
if O!=0{N=N+4
O=O-1
goto am
}
u=as
goto k
al:av=0
goto ak
o:v=0
bg=int32(*_u8(a,uint32(b)+6))
if bg&4==v{d=v
goto b
}
w= *_i32(a,uint32(b)+8)
bh=int32(*_u8(a,uint32(w)+4))
if bh&64!=0{goto r
}
bi= *_i32(a,uint32(w))
aB=bi-1
*_i32(a,uint32(w))=aB
if aB!=0{goto r
}
Fn11415(m,w)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
r:if b==28090144{goto an
}
Fn11415(m,b)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
d=v
goto b
K:Fn13578(m,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto o
L:d=b
goto b
an:aC=0
*(*int32)(unsafe.Add(a,_consts[63]))=aC
*(*int32)(unsafe.Add(a,_consts[64]))=aC
d=v
goto b
}
func Fn13939(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,C,b,n,D,E,o,g,c,F,p,h,G,q,r,s int32
var H,i,I,j,t,u,v,J,w,e,f,K,L,N,O,x int32
var P,Q,R,S,T,U,V,W,y,X,Y,Z,z,aa,ab,k int32
var A,B,ac,ad,ae,af,ag,ah,l,ai,aj int32
_,_,_=P,S,Y
d=0
C=m.G0
b=C-96
m.G0=b
n=9844351
*_i32(a,uint32(b)+88)=n
*_i32(a,uint32(b)+84)=n
D= *(*int32)(unsafe.Add(a,_consts[65]))
if D==d{g=d
c=l1
goto e
}
E=int32(*(*uint16)(unsafe.Add(a,_consts[66])))
if E&4437==0{g=d
c=l1
goto e
}
if l1==200{goto j
}
o=l1
k:g=1
c=o
e:F=int32(*(*uint16)(unsafe.Add(a,_consts[67])))
if F==0{goto l
}
p= *(*int32)(unsafe.Add(a,_consts[68]))
if p== -1{goto m
}
t=p
n:u=1
if t!=u{e=d
f=u
goto b
}
v=0
if 499<c{goto o
}
if 399<c{goto p
}
J=base.B2i32(c<200)
if c<200{goto q
}
w=2
r:e=w
f=J
b:K= *_i32(a,uint32(l0)+16)
L= *_i32(a,uint32(l0)+64)
N= *_i32(a,uint32(L<<2)+uint32(_consts[71]))
O= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(b)+72)=N
*_i32(a,uint32(b)+68)=l1
x=20
*_i32(a,uint32(b)+64)=K+x
*_i32(a,uint32(b)+76)=O+x
P=Fn13850(m,b+92,0,8612929,b- -64)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+92)
if R==0{goto d
}
if l2==0{goto f
}
*_i32(a,uint32(b)+48)=l2
S=Fn13850(m,b+88,0,8633716,b+48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+88)
if U!=0{goto f
}
l=b+92
g:ai= *_i32(a,uint32(l))
Fn11415(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:m.G0=b+96
return
j:o=500
goto k
l:e=d
f=1
goto b
m:h=1
G= *(*int32)(unsafe.Add(a,_consts[69]))
if G<=h{goto s
}
q= *(*int32)(unsafe.Add(a,_consts[70]))
if q==0{goto t
}
r=q+20
s= *_i32(a,uint32(r))
if 0<=s{i=s
goto c
}
H=int32(*_u8(a,uint32(r)+8))
if H!=1{i=h
goto c
}
*(*int32)(unsafe.Add(a,_consts[72]))=8
j=0
u: *(*int32)(unsafe.Add(a,_consts[68]))=j
t=j
goto n
v:j=I
goto u
c:I=Fn37767(m,i)
a=m.M
goto v
s:i=h
goto c
t:i=h
goto c
o:e=1
f=v
goto b
p:e=3
f=v
goto b
q:w=0
goto r
a:return
f:if g==0{k=9844351
goto h
}
V= *(*int32)(unsafe.Add(a,_consts[73]))
*_i32(a,uint32(b)+40)=V
W= *(*int32)(unsafe.Add(a,_consts[65]))
y=20
*_i32(a,uint32(b)+32)=W+y
X= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(b)+36)=X+y
Y=Fn13850(m,b+84,0,8446446,b+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
z= *_i32(a,uint32(b)+84)
if z!=0{k=z
goto h
}
aa= *_i32(a,uint32(b)+92)
Fn11415(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if l2==0{goto d
}
l=b+88
goto g
h:A= *_i32(a,uint32(b)+88)
B= *_i32(a,uint32(b)+92)
if f==0{goto w
}
*_i32(a,uint32(b)+8)=k
*_i32(a,uint32(b)+4)=A
*_i32(a,uint32(b))=B
Fn13927(m,3,8606163,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
x:ae= *_i32(a,uint32(b)+92)
Fn11415(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if l2!=0{goto y
}
i:if g==0{goto d
}
l=b+84
goto g
w: *_i32(a,uint32(b)+28)=k
*_i32(a,uint32(b)+24)=A
*_i32(a,uint32(b)+20)=B
*_i32(a,uint32(b)+16)=e
Fn13927(m,3,8783845,b+16)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto x
y:ag= *_i32(a,uint32(b)+88)
Fn11415(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto i
goto i
}
func Fn14333(m*base.Module,l0 int32)int64{a:=m.M
var Y,b,Z,x,aa,ab,ac,y,z,ad,A,ae,af,c,ag,B int32
var ah,ai,C,aj,D,ak,E,F,g,al,G,o,d,e,H,am int32
var an,I,ao,J,ap,K,L,h,aq,N,p,i,O,ar,P,as int32
var j,at,q,Q,au,av,r,R,f,aw,S,ax,s,ay,T,az int32
var aA,t,aB,aC,aD,aE,aF,aG,aH,aI,U,k,aJ,u,V,aK int32
var aL,v,W int32
var l,aM,aN,n,aO,aP,aQ,aR,w,aS,aT,X int64
_,_,_=az,aC,aH
Y=m.G0
b=Y-16
m.G0=b
Z= *(*int32)(unsafe.Add(a,_consts[75]))
if Z==0{goto i
}
j:ac=int32(*_u8(a,uint32(l0)+8))
if ac!=8{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[76]))
if y!=0{goto k
}
z=Fn11440(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[76]))=z
A=0
Fn13253(m,z,8,A,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *(*int32)(unsafe.Add(a,_consts[76]))
c=af
l:ag= *_i32(a,uint32(l0))
l=int64(*_u32(a,uint32(ag)+8))
B=0
ah=int32(*_u8(a,uint32(c)+8))
if ah&4!=0{goto m
}
D= *_i32(a,uint32(c)+16)
ak= *_i32(a,uint32(c)+12)
E= *_i32(a,uint32(D+(ak|base.I32_wrap_i64(l))<<2))
if E== -1{o=B
goto c
}
F=E
n:g=F+D
aN= *_i64(a,uint32(g)+16)
if aN!=l{goto e
}
al= *_i32(a,uint32(g)+24)
if al!=0{goto e
}
d=g
f:if d==0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[75]))
n= *_i64(a,uint32(d))
H=0
am=int32(*_u8(a,uint32(e)+8))
if am&4!=0{goto o
}
J= *_i32(a,uint32(e)+16)
ap= *_i32(a,uint32(e)+12)
K= *_i32(a,uint32(J+(ap|base.I32_wrap_i64(n))<<2))
if K== -1{p=H
goto d
}
L=K
p:h=L+J
aP= *_i64(a,uint32(h)+16)
if aP!=n{goto g
}
aq= *_i32(a,uint32(h)+24)
if aq!=0{goto g
}
i=h
h:if i==0{goto b
}
O= *_i32(a,uint32(i))
ar= *_i32(a,uint32(O)+16)
*_i32(a,uint32(O)+16)=ar+1
P= *(*int32)(unsafe.Add(a,_consts[77]))
as= *_i32(a,uint32(d))
j= *(*int32)(unsafe.Add(a,_consts[78]))
at= *(*int32)(unsafe.Add(a,_consts[79]))
if j==at{goto q
}
r=j
R=P
r: *(*int32)(unsafe.Add(a,_consts[78]))=r+1
*_i32(a,uint32(R+r<<2))=as
aQ=int64(*_u32(a,uint32(d)))
aR=int64(*(*uint32)(unsafe.Add(a,_consts[80])))
X=aQ|aR<<32
s:m.G0=b+16
return X
i:x=Fn11440(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[75]))=x
Fn13253(m,x,8,10105,0)
a=m.M
ab=m.ExcPending
if ab==0{goto j
}
a:return 0
b:f=Fn11436(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
S= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(f)+8)=S
ax= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(f)+4)=ax
s= *_i32(a,uint32(l0))
*_i32(a,uint32(f))=s
if S&65280!=0{goto t
}
u:T=1
*_i32(a,uint32(f)+16)=T
az=28159204
aA= *(*int32)(unsafe.Add(a,_consts[81]))
t=aA+T
*(*int32)(unsafe.Add(a,_consts[81]))=t
aB= *(*int32)(unsafe.Add(a,_consts[75]))
*_i32(a,uint32(b)+8)=13
*_i32(a,uint32(b))=f
w=base.I64_extend_i32_u(t)
aC=Fn13300(m,aB,w,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=int32(*_u8(a,uint32(l0)+8))
if aE==8{goto v
}
w:U= *(*int32)(unsafe.Add(a,_consts[77]))
k= *(*int32)(unsafe.Add(a,_consts[78]))
aJ= *(*int32)(unsafe.Add(a,_consts[79]))
if k==aJ{goto x
}
v=k
W=U
y: *(*int32)(unsafe.Add(a,_consts[78]))=v+1
*_i32(a,uint32(W+v<<2))=t
aT=int64(*(*uint32)(unsafe.Add(a,_consts[80])))
X=aT<<32|w
goto s
k:c=y
goto l
c:d=o
goto f
m:aM=int64(*_u32(a,uint32(c)+20))
if uint64(l)<uint64(aM){goto z
}
A:d=0
goto f
z:ai= *_i32(a,uint32(c)+16)
C=ai+base.I32_wrap_i64(l)<<4
aj=int32(*_u8(a,uint32(C)+8))
if aj!=0{o=C
goto c
}
goto A
B:o=B
goto c
e:G= *_i32(a,uint32(g)+12)
if G!= -1{F=G
goto n
}
goto B
d:i=p
goto h
o:aO=int64(*_u32(a,uint32(e)+20))
if uint64(n)<uint64(aO){goto C
}
D:i=0
goto h
C:an= *_i32(a,uint32(e)+16)
I=an+base.I32_wrap_i64(n)<<4
ao=int32(*_u8(a,uint32(I)+8))
if ao!=0{p=I
goto d
}
goto D
E:p=H
goto d
g:N= *_i32(a,uint32(h)+12)
if N!= -1{L=N
goto p
}
goto E
q:if j!=0{goto F
}
q=16
G: *(*int32)(unsafe.Add(a,_consts[79]))=q
Q=Fn11467(m,P,q,4,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[77]))=Q
av= *(*int32)(unsafe.Add(a,_consts[78]))
r=av
R=Q
goto r
F:q=j<<1
goto G
t:ay= *_i32(a,uint32(s))
*_i32(a,uint32(s))=ay+1
goto u
v: *_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=w
aF= *(*int32)(unsafe.Add(a,_consts[76]))
aG= *_i32(a,uint32(l0))
aS=int64(*_u32(a,uint32(aG)+8))
aH=Fn13303(m,aF,aS,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto w
x:if k!=0{goto H
}
u=16
I: *(*int32)(unsafe.Add(a,_consts[79]))=u
V=Fn11467(m,U,u,4,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[77]))=V
aL= *(*int32)(unsafe.Add(a,_consts[78]))
v=aL
W=V
goto y
H:u=k<<1
goto I
}
func Fn14757(m*base.Module,l0 int32,l1 int32){a:=m.M
var ae,af,ag,ah,ai,e,aj,ak,al,am,q,an,r,ao,ap,aq int32
var ar,s,as,at,au,av,aw,ax,ay,az,b,aA,t,u,aB,aC int32
var aD,o,aE,aF,aG,aH,aI,aJ,v,aK,w,aL,x,aM,y,f int32
var z,aN,A,B,c,C,D,E,F,g,G,aO,H,I,h,J int32
var aP,K,i,aQ,L,j,N,aR,O,P,d,Q,R,S,T,k int32
var U,aS,V,W,l,X,aT,Y,n,Z,p,aa,aU,ab,ac,aV int32
var aW,aX,aY,ad,aZ,a0,a1,a2 int32
ae=m.G0
af=m.G4
if ae-af<65536{goto o
}
ag=m.G0
m.G0=ag-32
if l1==0{goto p
}
ah= *_i32(a,uint32(l0)+312)
ai= *_i32(a,uint32(l0)+300)
e=Fn14470(m,l0,l1,ah,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0)+uint32(_consts[82]))
*_i32(a,uint32(l0)+uint32(_consts[82]))=0
al= *_i32(a,uint32(l0)+392)
am= *_i32(a,uint32(l0)+172)
q= *_i32(a,uint32(l0)+260)
an= *_i32(a,uint32(l0)+88)
r= *_i32(a,uint32(l0)+264)
ao= *_i32(a,uint32(l0)+200)
ap= *_i32(a,uint32(l0)+96)
aq= *_i32(a,uint32(l0)+464)
ar= *_i32(a,uint32(l0)+472)
s= *_i32(a,uint32(l0)+320)
as= *_i32(a,uint32(l0)+192)
at= *_i32(a,uint32(l0)+376)
au= *_i32(a,uint32(l0)+324)
if au!=0{goto q
}
aw=0
*(*uint8)(unsafe.Add(a,_consts[83]))=uint8(aw)
r:if am!=0{goto s
}
t:if ao!=0{goto u
}
v:if r!=0{goto w
}
x:o=0
if base.B2i32(r!=o)&base.B2i32(an!=o)|q==o{goto f
}
Fn14695(m,l0,l0)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if q==0{goto f
}
aF= *_i32(a,uint32(l0)+68)
Fn14688(m,aF,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
y:Fn14642(m,l0,l0,al)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if at==0{goto g
}
aJ= *_i32(a,uint32(l0)+uint32(_consts[24]))
if as!=0{goto z
}
v=aJ
A:if v!=0{goto g
}
if s!=1{goto B
}
C:w= *_i32(a,uint32(e))
if 11<uint32(w){goto d
}
if int32(1)<<(uint(w)%32)&3600==0{goto d
}
Fn14471(m,65279,e)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d: *_i32(a,uint32(l0)+uint32(_consts[84]))=e
if ar==0{goto h
}
if aq!=0{goto h
}
x=0
Fn14503(m,l0,x,x,l0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
i:Fn14481(m,l0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+uint32(_consts[84]))=0
g: *_i32(a,uint32(l0)+uint32(_consts[82]))=ak
aX= *_i32(a,uint32(l0)+uint32(_consts[24]))
if aX!=0{goto D
}
aY= *_i32(a,uint32(l0)+uint32(_consts[25]))
if aY==0{}
D:ad= *_i32(a,uint32(l0)+uint32(_consts[85]))
aZ= *_i32(a,uint32(ad))
a0= *_i32(a,uint32(aZ)+8)
m.T0[a0].(func(*base.Module,int32,int32))(m,ad,e)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
E:a2=m.G0
m.G0=a2+32
return
o:base.Wasm_trap_unreachable()
for{}
p:goto E
a:return
q:av=1
*(*uint8)(unsafe.Add(a,_consts[83]))=uint8(av)
goto r
s:ax=m.G0
ay=m.G4
if ax-ay<65536{goto F
}
az=m.G0
m.G0=az-32
if l0!=0{goto G
}
H:aB=m.G0
m.G0=aB+32
goto t
F:base.Wasm_trap_unreachable()
for{}
G:b=l0
I:aA= *_i32(a,uint32(b)+44)
if aA==8{goto J
}
K:t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(b)+12)
if u!=0{goto L
}
M:if t!=0{b=t
goto I
}
goto H
J: *_i32(a,uint32(b)+44)=4
goto K
L:Fn14697(m,l0,u)
a=m.M
goto M
u:Fn14693(m,l0,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto v
w:Fn14694(m,l0,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto x
f:Fn14696(m,l0,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto y
z:v=0
goto A
B:aK= *_i32(a,uint32(l0)+uint32(_consts[86]))
if aK==0{goto d
}
if s!=2{goto d
}
goto C
h:switch ap{case 0:goto e
case 1:goto N
default:}
if l0==0{goto c
}
y= *_i32(a,uint32(l0)+12)
if y==0{goto c
}
f=y
O:z= *_i32(a,uint32(f)+28)
if z!=0{goto P
}
Q:A= *_i32(a,uint32(f)+8)
if A!=0{f=A
goto O
}
c:i=0
j:if i==0{goto e
}
aQ= *_i32(a,uint32(i)+60)
if aQ==0{goto e
}
N:if l0==0{goto b
}
L= *_i32(a,uint32(l0)+12)
if L==0{goto b
}
j=L
R:N= *_i32(a,uint32(j)+28)
if N!=0{goto S
}
T:O= *_i32(a,uint32(j)+8)
if O!=0{j=O
goto R
}
b:n=0
k:if n==0{goto l
}
Z= *_i32(a,uint32(n)+12)
if Z==0{goto l
}
p=Z
U:aa=0
Fn14484(m,l0,aa,aa,p)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
ab= *_i32(a,uint32(p)+8)
if ab!=0{p=ab
goto U
}
l:goto i
e:ac=0
Fn14484(m,l0,ac,ac,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto i
V:B= *_i32(a,uint32(f)+12)
if B==0{goto c
}
c=B
W:C= *_i32(a,uint32(c)+28)
if C!=0{goto X
}
Y:E= *_i32(a,uint32(c)+8)
if E!=0{c=E
goto W
}
goto c
P:aN= *_i32(a,uint32(z))
if aN==48{goto V
}
goto Q
Z:F= *_i32(a,uint32(c)+12)
if F==0{goto c
}
g=F
aa:G= *_i32(a,uint32(g)+28)
if G!=0{goto ab
}
ac:H= *_i32(a,uint32(g)+8)
if H!=0{g=H
goto aa
}
goto c
X:D= *_i32(a,uint32(C))
if D==16{goto ad
}
if D==39{goto Z
}
goto Y
ad:i=c
goto j
ae:I= *_i32(a,uint32(g)+12)
if I==0{goto c
}
h=I
af:J= *_i32(a,uint32(h)+28)
if J==0{goto m
}
aP= *_i32(a,uint32(J))
if aP!=16{goto m
}
i=h
goto j
ab:aO= *_i32(a,uint32(G))
if aO==72{goto ae
}
goto ac
m:K= *_i32(a,uint32(h)+8)
if K!=0{h=K
goto af
}
goto c
ag:P= *_i32(a,uint32(j)+12)
if P==0{goto b
}
d=P
ah:Q= *_i32(a,uint32(d)+28)
if Q!=0{goto ai
}
aj:S= *_i32(a,uint32(d)+8)
if S!=0{d=S
goto ah
}
goto b
S:aR= *_i32(a,uint32(N))
if aR==48{goto ag
}
goto T
ak:T= *_i32(a,uint32(d)+12)
if T==0{goto b
}
k=T
al:U= *_i32(a,uint32(k)+28)
if U!=0{goto am
}
an:V= *_i32(a,uint32(k)+8)
if V!=0{k=V
goto al
}
goto b
ai:R= *_i32(a,uint32(Q))
if R==16{goto ao
}
if R==39{goto ak
}
goto aj
ao:n=d
goto k
ap:W= *_i32(a,uint32(k)+12)
if W==0{goto b
}
l=W
aq:X= *_i32(a,uint32(l)+28)
if X==0{goto n
}
aT= *_i32(a,uint32(X))
if aT!=16{goto n
}
n=l
goto k
am:aS= *_i32(a,uint32(U))
if aS==72{goto ap
}
goto an
n:Y= *_i32(a,uint32(l)+8)
if Y!=0{l=Y
goto aq
}
goto b
goto b
}
func Fn14987(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var o,i,P,Q,e,f,c,y,z,A,aG,R,S,j,p,T int32
var U,V,W,X,k,q,Y,Z,aa,ab,B,ac,C,D,aH,ad int32
var ae,af,u,ag,ah,ai,b,g,r,v,E,F,aI,aj,ak,al int32
var aJ,aK,aL,aM,am,aN,an,aO,aP,w,G,ao,h,d,ap,H int32
var I,aq,ar,s,l,as,at,au,av,aw,J,K,ax,ay,n,t int32
var az,aA,aB,aC,L,aD,N,O,aQ,aE,aF,x int32
var aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int64
var a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh int64
o= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(l2))
P=o+i
if uint32(l1-l0)<uint32(P){x= -70
goto c
}
Q= -20
e= *_i32(a,uint32(l3))
if uint32(l4-e)<uint32(i){x=Q
goto c
}
f=l1-32
c=l0+i
y= *_i32(a,uint32(l2)+8)
if uint32(i)<=7{goto e
}
if uint32(c)<=uint32(f){goto f
}
if uint32(l0)<=uint32(f){goto g
}
B=l0
ac=e
h:if uint32(c)<=uint32(B){goto b
}
C=B
D=ac
i:aH=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(C))=uint8(aH)
ad=1
ae=C+ad
if uint32(ae)<uint32(c){C=ae
D=D+ad
goto i
}
b:af=c-y
*_i32(a,uint32(l3))=e+i
if uint32(y)<=uint32(c-l5){goto j
}
if uint32(c-l6)<uint32(y){x=Q
goto c
}
u=af-l5
ag=l7+u
ah=u+o
if ah<=0{goto k
}
ai=0-u
if ai!=0{goto l
}
m:b=c-u
g=l5
r=ah
n:v=b+r
if uint32(r)<=7{goto o
}
al=b-g
if uint32(al)<=7{goto p
}
a3= *_i64(a,uint32(g))
*_i64(a,uint32(b))=a3
w=g
q:G=8
ao=r-G
h=w+G
d=b+G
if uint32(v)<=uint32(f){goto r
}
if uint32(f)<uint32(d){goto s
}
aw=f-d
if d-h<=15{goto t
}
bc= *_i64(a,uint32(h))
bd= *_i64(a,uint32(h)+8)
*_i64(a,uint32(d)+8)=bd
*_i64(a,uint32(d))=bc
if uint32(aw)<17{goto d
}
n=b+24
t=w+40
u:az=16
aA=t-az
be= *_i64(a,uint32(aA))
bf= *_i64(a,uint32(aA)+8)
*_i64(a,uint32(n)+8)=bf
*_i64(a,uint32(n))=be
bg= *_i64(a,uint32(t))
bh= *_i64(a,uint32(t)+8)
*_i64(a,uint32(n+24))=bh
*_i64(a,uint32(n+az))=bg
aB=32
aC=n+aB
if uint32(aC)<uint32(f){n=aC
t=t+aB
goto u
}
d:L=f
aD=h+aw
v:if uint32(v)<=uint32(L){goto a
}
N=L
O=aD
w:aQ=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(N))=uint8(aQ)
aE=1
aF=N+aE
if uint32(aF)<uint32(v){N=aF
O=O+aE
goto w
}
a:x=P
c:return x
e:if i==0{goto b
}
z=l0
A=e
x:aG=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(z))=uint8(aG)
R=1
S=z+R
if uint32(S)<uint32(c){z=S
A=A+R
goto x
}
goto b
f:aR= *_i64(a,uint32(e))
aS= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l0)+8)=aS
*_i64(a,uint32(l0))=aR
if uint32(i)<17{goto b
}
j=l0+16
p=e+32
y:T=16
U=p-T
aT= *_i64(a,uint32(U))
aU= *_i64(a,uint32(U)+8)
*_i64(a,uint32(j)+8)=aU
*_i64(a,uint32(j))=aT
aV= *_i64(a,uint32(p))
aW= *_i64(a,uint32(p)+8)
*_i64(a,uint32(j+24))=aW
*_i64(a,uint32(j+T))=aV
V=32
W=j+V
if uint32(W)<uint32(c){j=W
p=p+V
goto y
}
goto b
g:aX= *_i64(a,uint32(e))
aY= *_i64(a,uint32(e)+8)
*_i64(a,uint32(l0)+8)=aY
*_i64(a,uint32(l0))=aX
X=f-l0
if 17<=uint32(X){goto z
}
A:B=f
ac=e+X
goto h
z:k=l0+16
q=e+32
B:Y=16
Z=q-Y
aZ= *_i64(a,uint32(Z))
a0= *_i64(a,uint32(Z)+8)
*_i64(a,uint32(k)+8)=a0
*_i64(a,uint32(k))=aZ
a1= *_i64(a,uint32(q))
a2= *_i64(a,uint32(q)+8)
*_i64(a,uint32(k+24))=a2
*_i64(a,uint32(k+Y))=a1
aa=32
ab=k+aa
if uint32(ab)<uint32(f){k=ab
q=q+aa
goto B
}
goto A
j:b=c
g=af
r=o
goto n
k:if o==0{goto a
}
base.MemoryCopy(m,c,ag,o)
goto a
l:base.MemoryCopy(m,c,ag,ai)
goto m
o:if r==0{goto a
}
E=b
F=g
C:aI=int32(*_u8(a,uint32(F)))
*_u8(a,uint32(E))=uint8(aI)
aj=1
ak=E+aj
if uint32(ak)<uint32(v){E=ak
F=F+aj
goto C
}
goto a
p:aJ=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(b))=uint8(aJ)
aK=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(b)+1)=uint8(aK)
aL=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(b)+2)=uint8(aL)
aM=int32(*_u8(a,uint32(g)+3))
*_u8(a,uint32(b)+3)=uint8(aM)
am=al<<2
aN= *_i32(a,uint32(am)+uint32(_consts[87]))
an=g+aN
aO= *_i32(a,uint32(an))
*_i32(a,uint32(b)+4)=aO
aP= *_i32(a,uint32(am)+uint32(_consts[88]))
w=an-aP
goto q
r:ap=d+ao
if d-h<=15{goto D
}
a5= *_i64(a,uint32(h))
a6= *_i64(a,uint32(h)+8)
*_i64(a,uint32(d)+8)=a6
*_i64(a,uint32(d))=a5
if uint32(ao)<17{goto a
}
s=w+40
l=b+24
E:as=16
at=s-as
a7= *_i64(a,uint32(at))
a8= *_i64(a,uint32(at)+8)
*_i64(a,uint32(l)+8)=a8
*_i64(a,uint32(l))=a7
a9= *_i64(a,uint32(s))
ba= *_i64(a,uint32(s)+8)
*_i64(a,uint32(l+24))=ba
*_i64(a,uint32(l+as))=a9
au=32
av=l+au
if uint32(av)<uint32(ap){s=s+au
l=av
goto E
}
goto a
D:H=d
I=h
F:a4= *_i64(a,uint32(I))
*_i64(a,uint32(H))=a4
aq=8
ar=H+aq
if uint32(ar)<uint32(ap){H=ar
I=I+aq
goto F
}
goto a
s:L=d
aD=h
goto v
t:J=d
K=h
G:bb= *_i64(a,uint32(K))
*_i64(a,uint32(J))=bb
ax=8
ay=J+ax
if uint32(ay)<uint32(f){J=ay
K=K+ax
goto G
}
goto d
goto d
}
func Fn15050(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var O,P,Q,g,R,S,T,U,V,W,X,Y,j,k,Z,l int32
var n,aa,ab,ac,ad,ae,af,o,h,p,q,r,ag,ah,s,t int32
var u,ai,aj,ak,v,w,x,y,f,z,A,b,c,al,am,an int32
var ao,ap,i,B,C,aq,ar,D,E,F,as,at,au,G,H,I int32
var J,K,L,d,e,N,av,aw,ax int32
O=m.G0
P=m.G4
if O-P<65536{goto h
}
Q=m.G0
m.G0=Q-32
g= *_i32(a,uint32(l1)+8)
if l5==0{goto i
}
if l0==g{goto c
}
T= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(g)+4)
V=Fn37990(m,T,U)
a=m.M
if V!=0{goto d
}
c:W=1
*_u8(a,uint32(l1)+53)=uint8(W)
X= *_i32(a,uint32(l1)+4)
if l3!=X{goto a
}
Y=1
*_u8(a,uint32(l1)+52)=uint8(Y)
j= *_i32(a,uint32(l1)+16)
if j==0{goto j
}
if l2==j{goto k
}
ab= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=ab+1
e:ac=1
*_u8(a,uint32(l1)+54)=uint8(ac)
l:ax=m.G0
m.G0=ax+32
return
h:base.Wasm_trap_unreachable()
for{}
a:goto l
d:ad=int32(*_u8(a,uint32(l1)+53))
ae=int32(*_u8(a,uint32(l1)+52))
af=0
*_u16(a,uint32(l1)+52)=uint16(af)
o= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(l0)+20)
p=h>>8
q=l0+16
r= *_i32(a,uint32(q))
if h&1!=0{goto m
}
s=p
n:t=2
if h&t!=0{goto o
}
u=t
p:ai= *_i32(a,uint32(r))
aj= *_i32(a,uint32(ai)+20)
m.T0[aj].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,r,l1,l2,s+l3,u,l5)
a=m.M
ak=m.ExcPending
if ak!=0{goto f
}
v=int32(*_u8(a,uint32(l1)+52))
w=v|ae
x=int32(*_u8(a,uint32(l1)+53))
y=x|ad
if uint32(o)<2{d=y
e=w
goto b
}
f=l0+24
z=v
A=x
b=y
c=w
q:al=int32(*_u8(a,uint32(l1)+54))
if al!=0{d=b
e=c
goto b
}
if z&1!=0{goto r
}
if A&1==0{goto g
}
ao=int32(*_u8(a,uint32(l0)+8))
if ao&1==0{d=b
e=c
goto b
}
g:ap=0
*_u16(a,uint32(l1)+52)=uint16(ap)
i= *_i32(a,uint32(f+4))
B=i>>8
C= *_i32(a,uint32(f))
if i&1!=0{goto s
}
D=B
t:E=2
if i&E!=0{goto u
}
F=E
v:as= *_i32(a,uint32(C))
at= *_i32(a,uint32(as)+20)
m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,C,l1,l2,D+l3,F,l5)
a=m.M
au=m.ExcPending
if au!=0{goto f
}
G=int32(*_u8(a,uint32(l1)+53))
H=1
I=(G|b)&H
J=int32(*_u8(a,uint32(l1)+52))
K=(J|c)&H
L=f+8
if uint32(L)<uint32(q+o<<3){f=L
z=J
A=G
b=I
c=K
goto q
}
d=I
e=K
b:N=1
av=d&N
*_u8(a,uint32(l1)+53)=uint8(av)
aw=e&N
*_u8(a,uint32(l1)+52)=uint8(aw)
goto a
i:R= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(g)+4)
if R==S{goto c
}
goto d
j:k=1
*_i32(a,uint32(l1)+36)=k
*_i32(a,uint32(l1)+24)=l4
*_i32(a,uint32(l1)+16)=l2
if l4!=k{goto a
}
Z= *_i32(a,uint32(l1)+48)
if Z==1{goto e
}
goto a
k:l= *_i32(a,uint32(l1)+24)
if l==2{goto w
}
n=l
x:if n!=1{goto a
}
aa= *_i32(a,uint32(l1)+48)
if aa==1{goto e
}
goto a
w: *_i32(a,uint32(l1)+24)=l4
n=l4
goto x
m:ag= *_i32(a,uint32(l3))
ah= *_i32(a,uint32(ag+p))
s=ah
goto n
o:u=l4
goto p
f:return
r:am= *_i32(a,uint32(l1)+24)
if am==1{d=b
e=c
goto b
}
an=int32(*_u8(a,uint32(l0)+8))
if an&2!=0{goto g
}
d=b
e=c
goto b
s:aq= *_i32(a,uint32(l3))
ar= *_i32(a,uint32(aq+B))
D=ar
goto t
u:F=l4
goto v
}
func Fn15880(m*base.Module,l0 int32){a:=m.M
var t,u,v,f,w,g,x,h,y,i,z,j,A,k,B,l int32
var C,n,D,b,E,c,o,F,G,H,p,I,q,J,K,L int32
var N,d,r,O,P,e,s,Q,R,S,T,U,V,W int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
if l0!=0{goto e
}
f:W=m.G0
m.G0=W+32
return
d:base.Wasm_trap_unreachable()
for{}
e:f= *_i32(a,uint32(l0)+44)
if f!=0{goto g
}
h:g= *_i32(a,uint32(l0)+32)
if g!=0{goto i
}
j:h= *_i32(a,uint32(l0)+36)
if h!=0{goto k
}
l:i= *_i32(a,uint32(l0)+40)
if i!=0{goto m
}
n:j= *_i32(a,uint32(l0)+28)
if j!=0{goto o
}
p:k= *_i32(a,uint32(l0)+56)
if k!=0{goto q
}
r:l= *_i32(a,uint32(l0)+76)
if l!=0{goto s
}
t:n= *_i32(a,uint32(l0)+48)
if n!=0{goto u
}
v:b= *_i32(a,uint32(l0)+64)
if b!=0{goto w
}
x:d= *_i32(a,uint32(l0)+20)
if d==0{goto b
}
r= *_i32(a,uint32(d))
O= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[O].(func(*base.Module,int32))(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if r==0{goto b
}
e=r
y:s= *_i32(a,uint32(e))
Q= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[Q].(func(*base.Module,int32))(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if s!=0{e=s
goto y
}
b:S= *_i32(a,uint32(l0)+60)
Fn15097(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[U].(func(*base.Module,int32))(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto f
g:Fn15165(m,f,0)
a=m.M
w=m.ExcPending
if w==0{goto h
}
a:return
i:Fn15165(m,g,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto j
k:Fn15165(m,h,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto l
m:Fn15165(m,i,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto n
o:Fn15165(m,j,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto p
q:Fn15165(m,k,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto r
s:Fn15165(m,l,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto t
u:Fn15165(m,n,10419)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto v
w:E= *_i32(a,uint32(b)+4)
if 0<E{goto z
}
A:q= *_i32(a,uint32(b))
if q!=0{goto B
}
c:L= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[L].(func(*base.Module,int32))(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto x
z:c=0
o=0
C:F= *_i32(a,uint32(b))
G= *_i32(a,uint32(F+c))
Fn15882(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
p=o+1
I= *_i32(a,uint32(b)+4)
if p<I{c=c+4
o=p
goto C
}
goto A
B:J= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[J].(func(*base.Module,int32))(m,q)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto c
goto c
}
func Fn15882(m*base.Module,l0 int32){a:=m.M
var e,n,b,f,o,p,q,r,g,s,c,h,t,u,v,w int32
var i,d,j,x,y,z,k,A,B,l,C,D,E int32
if l0!=0{goto g
}
h:return
g:e= *_i32(a,uint32(l0)+44)
if e==0{goto b
}
Fn15883(m,e)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto b
}
f= *_i32(a,uint32(b))
if f!=0{goto i
}
j:q= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[q].(func(*base.Module,int32))(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
b:g= *_i32(a,uint32(l0)+48)
if g==0{goto c
}
Fn15883(m,g)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
c= *_i32(a,uint32(l0)+48)
if c==0{goto c
}
h= *_i32(a,uint32(c))
if h!=0{goto k
}
l:v= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[v].(func(*base.Module,int32))(m,c)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
c:i= *_i32(a,uint32(l0)+24)
if i!=0{goto m
}
d:z= *_i32(a,uint32(l0)+40)
if z!=0{goto e
}
k= *_i32(a,uint32(l0)+20)
if k==0{goto e
}
Fn15366(m,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e:B= *_i32(a,uint32(l0))
if B!=1{goto f
}
l= *_i32(a,uint32(l0)+52)
if l==0{goto f
}
Fn15880(m,l)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f:D= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[D].(func(*base.Module,int32))(m,l0)
a=m.M
E=m.ExcPending
if E==0{goto h
}
a:return
i:o= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[o].(func(*base.Module,int32))(m,f)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
goto j
k:t= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[t].(func(*base.Module,int32))(m,h)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto l
m:d=i
n:j= *_i32(a,uint32(d))
x= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[x].(func(*base.Module,int32))(m,d)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if j!=0{d=j
goto n
}
goto d
goto d
}
func Fn16101(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,K,f,L,q,N,O,j,P,k,e,Q,r,R,S,l int32
var T,n,U,s,V,t,W,u,v,X,Y,w,Z,aa,ab,ac int32
var ad,i,ae,g,af,ag,c,ah,ai,x,aj,ak,d,al,am,an int32
var ao,ap,aq,ar,as,y,z,A,B,C,D,o,E,F,at,au int32
var av,aw,G,p,H,ax,I,ay,az,aA,J,aB,b int32
_,_,_,_=ac,ah,al,aq
h=0
K=m.G0
f=K-32
m.G0=f
if l0==h{goto f
}
if l1==0{goto g
}
L=int32(*_u8(a,uint32(l1)))
if L==0{goto h
}
q= *_i32(a,uint32(l0)+4)
if q==0{goto i
}
N= *_i32(a,uint32(q))
O= *_i32(a,uint32(N))
j=O
j:if j==0{i=h
goto c
}
if j==0{goto k
}
P= *_i32(a,uint32(j)+8)
k=P
l:if k==0{i=h
goto c
}
e= -1
Q= *_i32(a,uint32(k)+4)
switch Q-1{case 0:u=h
goto e
case 1:goto m
default:i=h
case 3,4:b=e
goto a
}
c:ae= *(*int32)(unsafe.Add(a,_consts[90]))
g=m.T0[ae].(func(*base.Module,int32)int32)(m,8)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if g==0{goto n
}
x=Fn15578(m,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(g))=x
if x==0{goto o
}
*_i32(a,uint32(g)+4)=1
ap= *_i32(a,uint32(l0)+4)
aq=Fn15480(m,ap,g)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
as= *_i32(a,uint32(l0)+16)
if as!=0{goto p
}
H=i
q:ax= *_i32(a,uint32(l0))
I=Fn15573(m,ax,9359045)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if I<0{goto r
}
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(g))
J=Fn15573(m,az,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if J<0{b= -1
goto a
}
b=I+H+J
a:m.G0=f+32
return b
f:b= -1
goto a
g:b= -1
goto a
h:b= -1
goto a
i:j=0
goto j
k:k=0
goto l
e:v=Fn16093(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if v<0{b=e
goto a
}
Y= *_i32(a,uint32(l0))
w=Fn15573(m,Y,9358281)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if w<0{b=e
goto a
}
aa= *_i32(a,uint32(l0)+16)
if aa!=0{goto s
}
t: *_i32(a,uint32(k)+4)=3
i=v+u+w
goto c
m:r= *_i32(a,uint32(l0)+4)
if r==0{goto u
}
R= *_i32(a,uint32(r))
S= *_i32(a,uint32(R))
l=S
v:if l==0{b=e
goto a
}
if l==0{goto w
}
T= *_i32(a,uint32(l)+8)
n=T
x:if n==0{b=e
goto a
}
U= *_i32(a,uint32(n)+4)
if U!=2{b=e
goto a
}
s=1
*_i32(a,uint32(n)+4)=s
V= *_i32(a,uint32(l0))
t=Fn15539(m,V,s,l0+28)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if t<0{b=e
goto a
}
u=t
goto e
u:l=0
goto v
w:n=0
goto x
b:return 0
s:ab= *_i32(a,uint32(l0))
ac=Fn15573(m,ab,9843598)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto t
n:ag= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(f))=9830400
c=0
ah=Fn15158(m,c,c,c,ag,c,25,2,3,c,c,c,c,c,8635152,f)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
b= -1
goto a
o:ak= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(f)+16)=9830400
d=0
al=Fn15158(m,d,d,d,ak,d,25,2,3,d,d,d,d,d,8635152,f+16)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
an= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[an].(func(*base.Module,int32))(m,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
b= -1
goto a
p:y= *_i32(a,uint32(l0)+4)
if y==0{goto y
}
z= *_i32(a,uint32(y))
A=z
B= -1
z:C=B+1
D= *_i32(a,uint32(A))
if D!=z{A=D
B=C
goto z
}
o=C
A:if o<=0{goto B
}
if o==1{goto C
}
E=o-1
F=E
D:at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(l0)+24)
av=Fn15573(m,at,au)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av== -1{p= -1
goto d
}
G=F-1
if G!=0{F=G
goto D
}
p=E
d:H=p+i
goto q
y:o= -1
goto A
B:p= -1
goto d
C:p=0
goto d
r:b= -1
goto a
}
func Fn16504(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,S,d,u,b,T,U,V,v,W,X,w,e,j,f,k int32
var x,y,Y,z,g,Z,A,aa,ab,B,C,D,h,l,E,ac int32
var ad,F,G,ae,n,H,c,o,I,J,K,L,af,p,ag,N int32
var ah,O,ai,q,r,i,P,Q,aj,ak,s,al,R,am,an,ao int32
t= *_i32(a,uint32(l1)+4)
S= *_i32(a,uint32(t)+608)
if S!=0{goto d
}
e:return 1
d:d=Fn37997(m,l0)
a=m.M
u=d+(l3+l5)<<1+3
b=Fn18826(m,u,9133944,7278)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if b==0{goto f
}
if d!=0{goto g
}
h:X=32
*_u8(a,uint32(d+b))=uint8(X)
w=l3&62
e=l2
j=d
i:f=j+b
k=2
x=int32(*_u8(a,uint32(e)))
y=15
Y=int32(*_u8(a,uint32(x&y)+uint32(_consts[91])))
*_u8(a,uint32(f+k))=uint8(Y)
z=1
g=4
Z=int32(*_u8(a,uint32(int32(uint32(x)>>(uint(g)%32)))+uint32(_consts[91])))
*_u8(a,uint32(f+z))=uint8(Z)
A=int32(*_u8(a,uint32(e+z)))
aa=int32(*_u8(a,uint32(A&y)+uint32(_consts[91])))
*_u8(a,uint32(f+g))=uint8(aa)
ab=int32(*_u8(a,uint32(int32(uint32(A)>>(uint(g)%32)))+uint32(_consts[91])))
*_u8(a,uint32(f+3))=uint8(ab)
B=j+g
C=e+k
D=w-k
if D!=0{w=D
e=C
j=B
goto i
}
h=B+b
l=h+1
if l3&1==0{goto j
}
E=int32(*_u8(a,uint32(C)))
ac=int32(*_u8(a,uint32(int32(uint32(E)>>4))+uint32(_consts[91])))
*_u8(a,uint32(l))=uint8(ac)
ad=int32(*_u8(a,uint32(E&15)+uint32(_consts[91])))
*_u8(a,uint32(h+2))=uint8(ad)
F=l
G=h+3
k:ae=32
*_u8(a,uint32(G))=uint8(ae)
n=F+3
if l5==0{s=n
goto b
}
H=0
if l5!=1{goto l
}
i=n
P=H
m:Q=int32(*_u8(a,uint32(P+l4)))
aj=int32(*_u8(a,uint32(Q&15)+uint32(_consts[91])))
*_u8(a,uint32(i)+1)=uint8(aj)
ak=int32(*_u8(a,uint32(int32(uint32(Q)>>4))+uint32(_consts[91])))
*_u8(a,uint32(i))=uint8(ak)
s=i+2
b:al=0
*_u8(a,uint32(s))=uint8(al)
R= *_i32(a,uint32(t)+608)
if R!=0{goto n
}
c:Fn18831(m,b,u,9133944,7301)
a=m.M
ao=m.ExcPending
if ao==0{goto e
}
a:return 0
f:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9133944,7279,8481468)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
v=0
Fn16899(m,l1,80,524303,v,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
return 0
g:base.MemoryCopy(m,b,l0,d)
goto h
j:F=h-1
G=l
goto k
l:c=n
o=H
o:I=1
J=o+l4
K=int32(*_u8(a,uint32(J)))
L=15
af=int32(*_u8(a,uint32(K&L)+uint32(_consts[91])))
*_u8(a,uint32(c+I))=uint8(af)
p=4
ag=int32(*_u8(a,uint32(int32(uint32(K)>>(uint(p)%32)))+uint32(_consts[91])))
*_u8(a,uint32(c))=uint8(ag)
N=int32(*_u8(a,uint32(J+I)))
ah=int32(*_u8(a,uint32(N&L)+uint32(_consts[91])))
*_u8(a,uint32(c+3))=uint8(ah)
O=2
ai=int32(*_u8(a,uint32(int32(uint32(N)>>(uint(p)%32)))+uint32(_consts[91])))
*_u8(a,uint32(c+O))=uint8(ai)
q=c+p
r=o+O
if l5&-2!=r{c=q
o=r
goto o
}
if l5&1==0{s=q
goto b
}
i=q
P=r
goto m
n:am= *_i32(a,uint32(l1)+32)
m.T0[R].(func(*base.Module,int32,int32))(m,am,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
goto c
}
func Fn16557(m*base.Module,l0 int32)int32{a:=m.M
var b,D,i,j,k,E,F,g,l,G,n,o,H,h,p,I int32
var q,r,J,s,t,K,L,N,u,v,O,w,P,x,Q,y int32
var z,R,A,S,B,T,e,f,U,V,C,W,X,d int32
var c int64
b=Fn18826(m,808,9122809,139)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b!=0{goto f
}
g:d=0
d:if d!=0{goto h
}
i:return d
a:return 0
f:base.MemoryCopy(m,b,l0,int32(792))
i=0
*_i32(a,uint32(b)+760)=i
c=0
*_i64(a,uint32(b)+656)=c
*_i32(a,uint32(b)+676)=i
*_i64(a,uint32(b)+772)=c
*_i64(a,uint32(b)+668)=c
*_i64(a,uint32(b)+788)=c
*_i64(a,uint32(b)+728)=c
*_i64(a,uint32(b)+736)=c
*_i64(a,uint32(b)+796)=4294967296
j=524303
k=b+728
E=Fn18786(m,2,b,k)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto j
}
g= *_i32(a,uint32(l0)+672)
if g!=0{goto k
}
l:n= *_i32(a,uint32(l0)+676)
if n==0{goto e
}
o=Fn19833(m,n)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+676)=o
if o!=0{goto e
}
e=195
f=524299
c:Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9122809,e,8709855)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
C=0
Fn17930(m,20,f,C,C)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
b:Fn16556(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto g
j:e=180
f=j
goto c
k:l= *_i32(a,uint32(g)+112)
*_i32(a,uint32(g)+112)=l+1
if base.B2i32(0<l)!=0{G= *_i32(a,uint32(l0)+672)
*_i32(a,uint32(b)+672)=G
goto l
}
e=186
f=524299
goto c
e:h= *_i32(a,uint32(l0)+668)
if h!=0{goto m
}
n:q= *_i32(a,uint32(l0)+656)
if q!=0{goto o
}
p:s= *_i32(a,uint32(l0)+660)
if s!=0{goto q
}
r:L=Fn18787(m,2,k,l0+728)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto s
}
u= *_i32(a,uint32(l0)+736)
if u!=0{goto t
}
u: *_i64(a,uint32(b)+744)=0
w= *_i32(a,uint32(l0)+760)
if w!=0{goto v
}
w:y= *_i32(a,uint32(l0)+772)
if y!=0{goto x
}
y:A= *_i32(a,uint32(l0)+776)
if A==0{d=b
goto d
}
S= *_i32(a,uint32(l0)+780)
B=Fn18843(m,A,S,9122809,256)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+776)=B
if B!=0{d=b
goto d
}
goto b
m:p= *_i32(a,uint32(h)+20)
*_i32(a,uint32(h)+20)=p+1
if base.B2i32(0<p)==0{goto b
}
I= *_i32(a,uint32(l0)+668)
*_i32(a,uint32(b)+668)=I
goto n
o:r=Fn18840(m,q,9122809,208)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+656)=r
if r==0{goto b
}
goto p
q:t=Fn18840(m,s,9122809,213)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+660)=t
if t==0{goto b
}
goto r
s:e=221
f=j
goto c
t:v=Fn18840(m,u,9122809,226)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+736)=v
if v==0{goto b
}
goto u
v:P= *_i32(a,uint32(l0)+764)
x=Fn18843(m,w,P,9122809,242)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+760)=x
if x==0{goto b
}
goto w
x:z=Fn18840(m,y,9122809,249)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+772)=z
if z==0{goto b
}
goto y
h: *_i32(a,uint32(d)+664)=0
goto i
}
func Fn16954(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,z,c,d,n,A,B,e,C,o,D,E,F,G,H,f int32
var I,p,J,K,L,N,q,O,P,Q,g,r,R,S,s,T int32
var t,U,V,u,W,X,Y,Z,h,aa,ab,ac,ad,ae,af,i int32
var ag,j,v,ah,ai,w,x,aj,ak,al,am,an,ao,k,ap,b int32
var aq,ar,y int32
l=0
z=m.G0
c=z-16
m.G0=c
*_i32(a,uint32(c)+12)=l
if l2==l{goto d
}
d= *_i32(a,uint32(l2))
if d!=0{goto e
}
o= *_i32(a,uint32(l2)+4)
if o==0{goto d
}
D=Fn20005(m,o,c+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
g=D
f:r=0
if g<=r{goto g
}
t= *_i32(a,uint32(l0)+12)
U= *_i32(a,uint32(t)+116)
V=int32(*_u8(a,uint32(U)+40))
if V&8!=0{goto c
}
u= *_i32(a,uint32(t))
if u<772{goto c
}
if u==65536{goto c
}
W=Fn18859(m,l1,3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto c
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9133899,1357,8806559)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=0
Fn16899(m,l0,80,786691,h,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b=h
b:aq= *_i32(a,uint32(c)+12)
Fn18829(m,aq,9133899,1386)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
y=b
h:m.G0=c+16
return y
i:P=Fn19997(m,n,c+12)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g=P
goto f
d:F= *_i32(a,uint32(l0)+60)
if F!=0{goto j
}
p=0
J=Fn18873(m,l1,p,p,3)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{y=1
goto h
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133899,1340,8806559)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q=0
Fn16899(m,l0,80,786691,q,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=0
goto b
e:n= *_i32(a,uint32(d)+44)
if n!=0{goto i
}
Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133899,1325,8806559)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=0
Fn16899(m,l0,80,786691,e,e)
a=m.M
C=m.ExcPending
if C==0{b=e
goto b
}
a:return 0
j:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9133899,1335,8806559)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=0
Fn16899(m,l0,80,786691,f,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=f
goto b
g:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9133899,1347,8806559)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
s=0
Fn16899(m,l0,80,786691,s,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=r
goto b
c:ab= *_i32(a,uint32(c)+12)
ac=Fn18873(m,l1,ab,g,3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto k
}
j=1
v= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(v)+116)
ai=int32(*_u8(a,uint32(ah)+40))
if ai&8!=0{b=j
goto b
}
w= *_i32(a,uint32(v))
if w<772{b=j
goto b
}
if w==65536{b=j
goto b
}
x=0
aj=Fn16753(m,l0,l1,65536,d,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{b=x
goto b
}
al=Fn18860(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al!=0{b=1
goto b
}
Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9133899,1379,8806559)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b=k
goto b
k:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9133899,1363,8806559)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
i=0
Fn16899(m,l0,80,786691,i,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b=i
goto b
}
func Fn16955(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var F,G,H,I,p,J,g,q,h,n,K,L,r,s,b,t int32
var N,u,O,P,c,Q,R,S,v,T,U,V,W,X,Y,w int32
var Z,aa,ab,ac,d,x,ad,ae,af,ag,y,ah,ai,o,e,i int32
var aj,ak,al,j,am,an,z,ao,ap,aq,A,ar,B,as,at,f int32
var au,C,k,av,aw,ax,l,D,ay,az,aA,aB,aC,aD,aE,E int32
var aF int32
_=aa
F=Fn18859(m,l1,3)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto i
}
if l2==0{goto b
}
g= *_i32(a,uint32(l2))
if g==0{goto b
}
q= *_i32(a,uint32(l2)+8)
if q!=0{b=q
goto c
}
h= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(h)+168)
K=int32(*_u8(a,uint32(l0)+2016))
if K&8!=0{b=n
goto c
}
if n!=0{b=n
goto c
}
L= *_i32(a,uint32(l0)+1784)
r= *_i32(a,uint32(L)+60)
if r!=0{u=r
goto f
}
s= *_i32(a,uint32(h)+20)
if s!=0{u=s
goto f
}
b=0
c:t=Fn16639(m,l0,b,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if t==1{goto j
}
Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9133899,1087,8749448)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
A=0
Fn16899(m,l0,80,t,A,A)
a=m.M
ar=m.ExcPending
if ar==0{return 0
}
a:return 0
i:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9133899,1395,8749380)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
p=0
Fn16899(m,l0,80,786691,p,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
g:return 0
b:aB=Fn18860(m,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto k
}
Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9133899,1404,8749380)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
E=0
Fn16899(m,l0,80,786691,E,E)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto g
h:Fn19920(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
j:B=0
as=Fn16956(m,l0,l1,g,B)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto g
}
f=B
l:if b==0{goto m
}
au= *_i32(a,uint32(b))
C=au
n:if C<=f{goto b
}
k=0
if b==k{l=k
goto d
}
if f<0{l=k
goto d
}
av= *_i32(a,uint32(b))
if av<=f{l=k
goto d
}
aw= *_i32(a,uint32(b)+4)
ax= *_i32(a,uint32(aw+f<<2))
l=ax
d:D=f+1
ay=Fn16956(m,l0,l1,l,D)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{f=D
goto l
}
return 0
f:O= *_i32(a,uint32(h))
P= *_i32(a,uint32(h)+672)
c=Fn19918(m,O,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if c==0{goto o
}
U=Fn19921(m,c,u,g,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto p
}
aa=Fn19905(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17914(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d= *_i32(a,uint32(c)+84)
x=Fn16639(m,l0,d,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if x!=1{goto q
}
if d==0{goto r
}
ai= *_i32(a,uint32(d))
o=ai
s:if o<=0{goto h
}
e=0
t:i=0
if d==i{j=i
goto e
}
if e<0{j=i
goto e
}
aj= *_i32(a,uint32(d))
if aj<=e{j=i
goto e
}
ak= *_i32(a,uint32(d)+4)
al= *_i32(a,uint32(ak+e<<2))
j=al
e:am=Fn16956(m,l0,l1,j,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto u
}
Fn19920(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return 0
o:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9133899,1040,8749448)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
v=0
Fn16899(m,l0,80,524299,v,v)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return 0
p:Fn19920(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9133899,1046,8749448)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
w=0
Fn16899(m,l0,80,524299,w,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return 0
q:Fn19920(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9133899,1069,8749448)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
y=0
Fn16899(m,l0,80,x,y,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return 0
r:o= -1
goto s
u:z=e+1
if z!=o{e=z
goto t
}
goto h
m:C= -1
goto n
k:return 1
}
func Fn17194(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,T,b,g,q,y,z,r,c,A,B,C,D,U,k,E int32
var s,t,u,F,v,V,f,h,W,G,X,Y,w,H,i,I int32
var Z,aa,l,j,n,J,K,L,ab,N,O,o,P,d,ac,Q int32
var x,ad,R,S,p int32
_=X
e=0
T=m.G0
b=T-336
m.G0=b
if e<l3{goto d
}
g=e
e:if 64<=g{goto f
}
q=g
g:y=6
if y<=g{goto h
}
z=g
i:r=q-z+3
c=16-int32(uint32(r)>>2)
A=base.I32_div_s(l2,c)
B=A+base.B2i32(A*c<l2)
if B<=0{p=e
goto a
}
C=1
if c<=C{goto j
}
D=c
k:U=base.B2i32(63<uint32(r))
k=l1
E=e
s=1
t=e
u=e
l: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=q
F=c*t
*_i32(a,uint32(b)+24)=F
v=Fn17239(m,b+32,289,9716363,b+16)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if v<0{goto m
}
if U==0{goto n
}
i=v
o:if uint32(i-290)<=4294967292{goto p
}
l=i
q:if 63<uint32(r){d=l
goto c
}
if l2<=F{d=l
goto c
}
j=l
n=0
r:if j&-2!=288{goto s
}
o=j
t:P=n+1
if c<=P{d=o
goto c
}
if n+s<l2{j=o
n=P
goto r
}
d=o
c:if d&-2!=288{goto u
}
Q=d
v:x=Fn17195(m,b+32,Q,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if x<0{goto w
}
R=x+E
S=t+1
if S!=B{k=k+c
E=R
s=c+s
t=S
u=c+u
goto l
}
p=R
a:m.G0=b+336
return p
d:g=l3
goto e
f:q=64
goto g
h:z=y
goto i
j:D=C
goto k
b:return 0
m:p= -1
goto a
n:f=v
h=0
x:if uint32(f-290)<=4294967291{goto y
}
w=f
z:H=h+1
if D!=H{f=w
h=H
goto x
}
i=w
goto o
y:if l2<=h+u{goto A
}
W=int32(*_u8(a,uint32(k+h)))
if h==7{goto B
}
G=32
C: *_i32(a,uint32(b)+4)=G
*_i32(a,uint32(b))=W
X=Fn17239(m,b+32+f,4,9135801,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
D:w=f+3
goto z
A: *_i32(a,uint32(b+32+f))=2105376
goto D
B:G=45
goto C
p:I=b+32+i
Z=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
*_u8(a,uint32(I)+2)=uint8(Z)
aa=int32(*(*uint16)(unsafe.Add(a,_consts[93])))
*_u16(a,uint32(I))=uint16(aa)
l=i+2
goto q
s:J=j+1
K=32
L=b+K
ab=0
*_u8(a,uint32(J+L))=uint8(ab)
N=int32(*_u8(a,uint32(k+n)))
if 95<=uint32((N-K)&255){goto E
}
O=N
F: *_u8(a,uint32(L+j))=uint8(O)
o=J
goto t
E:O=46
goto F
u:ac=10
*_u16(a,uint32(b+32+d))=uint16(ac)
Q=d+1
goto v
w:p=x
goto a
}
func Fn17614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,e,t,b,L,N,u,O,P,v,Q,R,l,S,d,T int32
var U,V,W,h,X,Y,Z,f,aa,n,ab,ac,ad,g,ae,c int32
var af,ag,w,ah,ai,x,aj,o,ak,y,al,am,i,z,an,j int32
var q,p,ao,ap,aq,k,ar,A,B,C,D,E,as,r,F,at int32
var au,av,G,aw,ax,H,I,J,ay,az,s int32
var aA int64
K=m.G0
e=K-32
m.G0=e
t= *_i32(a,uint32(l0)+12)
b=Fn17591(m,l1,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b==0{goto g
}
N= *_i32(a,uint32(b))
u=N
h:if u<=0{goto i
}
if b==0{goto j
}
R= *_i32(a,uint32(b))
l=R
k:Fn17615(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=Fn18827(m,8,9127379,73)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if d==0{goto b
}
*_i32(a,uint32(l0)+20)=d
U=Fn18721(m,l,12,9127379,78)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(d))=U
W= *_i32(a,uint32(l1)+24)
h=Fn18732(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if h==0{goto b
}
Y= *_i32(a,uint32(d))
if Y==0{goto b
}
if h==0{goto c
}
if l0==0{goto c
}
Z= *_i32(a,uint32(h)+80)
if Z!=0{goto c
}
*_i32(a,uint32(l0)+4)=h
*_i32(a,uint32(h)+80)=l0
c: *_i32(a,uint32(d)+4)=l
if l==0{goto l
}
f=0
m:aa= *_i32(a,uint32(d))
n=0
if b==n{g=n
goto d
}
if f<0{g=n
goto d
}
ab= *_i32(a,uint32(b))
if ab<=f{g=n
goto d
}
ac= *_i32(a,uint32(b)+4)
ad= *_i32(a,uint32(ac+f<<2))
g=ad
d:ae= *_i32(a,uint32(g)+8)
c=Fn17591(m,l1,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if c==0{goto n
}
ag= *_i32(a,uint32(c))
w=ag
o:if w<=0{goto p
}
o=aa+f*12
ak= *_i32(a,uint32(g)+4)
y=Fn18840(m,ak,9127379,99)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(o))=y
if y==0{goto b
}
if c==0{goto q
}
am= *_i32(a,uint32(c))
i=am
r:z=Fn18721(m,i,8,9127379,103)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(o)+4)=z
if z==0{goto b
}
*_i32(a,uint32(o)+8)=i
if i!=0{goto s
}
t:I=1
J=f+I
ay= *_i32(a,uint32(d)+4)
if uint32(J)<uint32(ay){f=J
goto m
}
s=I
f:m.G0=e+32
return s
b:Fn17615(m,l0)
a=m.M
az=m.ExcPending
if az==0{s=0
goto f
}
a:return 0
g:u= -1
goto h
i:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9127379,67,8499631)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(e))=t
if b!=0{goto u
}
v=120
v:Fn17930(m,14,v,8607626,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
u:v=119
goto v
j:l= -1
goto k
l:s=1
goto f
n:w= -1
goto o
p:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9127379,95,8499631)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aA= *_i64(a,uint32(g)+4)
*_i64(a,uint32(e)+16)=aA
if c!=0{goto w
}
x=118
x:Fn17930(m,14,x,8607746,e+16)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
w:x=117
goto x
q:i= -1
goto r
s:j=0
q=4
y:p=0
if c==p{k=p
goto e
}
if j<0{k=p
goto e
}
ao= *_i32(a,uint32(c))
if ao<=j{k=p
goto e
}
ap= *_i32(a,uint32(c)+4)
aq= *_i32(a,uint32(ap+j<<2))
k=aq
e:ar= *_i32(a,uint32(o)+4)
A=ar+q
B=A-4
C= *_i32(a,uint32(k)+4)
D=46
E=Fn37989(m,C,D)
a=m.M
as=int32(*_u8(a,uint32(E)))
if as==D{goto z
}
r=0
A:if r!=0{goto B
}
F=C
C:at=Fn18840(m,F,9127379,118)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(B))=at
av= *_i32(a,uint32(k)+8)
G=Fn18840(m,av,9127379,119)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(A))=G
ax= *_i32(a,uint32(B))
if ax==0{goto b
}
if G==0{goto b
}
H=j+1
if i!=H{j=H
q=q+8
goto y
}
goto t
z:r=E
goto A
B:F=r+1
goto C
}
func Fn18026(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,d,D,b,E,F,r,e,h,G,H,I,c,s,J,K int32
var L,N,j,f,k,O,P,t,l,Q,R,S,u,T,U,V int32
var W,n,X,Y,Z,v,aa,ab,o,ac,ad,ae,af,w,ag,ah int32
var ai,aj,p,i,ak,al,x,am,an,ao,ap,aq,ar,as,at,q int32
var au,y,z,av,A,aw,ax,ay,az,aA,B,aB,g int32
var aC int64
C=m.G0
d=C-16
m.G0=d
D= *_i32(a,uint32(l0)+12)
b=Fn17591(m,l1,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if b!=0{goto h
}
Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9130511,33,8499664)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
B=0
Fn17930(m,6,165,B,B)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g=0
b:m.G0=d+16
return g
a:return 0
h:if b==0{goto i
}
F= *_i32(a,uint32(b))
r=F
j:if r<=0{g=1
goto b
}
e=0
k:h=0
if b==h{c=h
goto c
}
if e<0{c=h
goto c
}
G= *_i32(a,uint32(b))
if G<=e{c=h
goto c
}
H= *_i32(a,uint32(b)+4)
I= *_i32(a,uint32(H+e<<2))
c=I
c:s= *_i32(a,uint32(c)+4)
J=Fn37990(m,s,8969198)
a=m.M
if J==0{goto l
}
an=Fn37990(m,s,8593549)
a=m.M
if an!=0{goto m
}
ao= *_i32(a,uint32(l1)+24)
ap= *_i32(a,uint32(c)+8)
aq=Fn18054(m,ao,ap,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto f
}
Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9130511,57,8499664)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
q=0
Fn17930(m,6,209,q,q)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
g=q
goto b
i:r= -1
goto j
d:g=0
goto b
m:Fn17928(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn17929(m,9130511,61,8499664)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
aC= *_i64(a,uint32(c)+4)
*_i64(a,uint32(d))=aC
Fn17930(m,6,169,8607746,d)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto d
f:y=1
z=e+y
if b==0{goto n
}
av= *_i32(a,uint32(b))
A=av
o:if z<A{e=z
goto k
}
g=y
goto b
l:K=Fn19788(m,c,d+12)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K==0{goto d
}
N= *_i32(a,uint32(d)+12)
if 0<N{goto p
}
j=8559614
q:f= *_i32(a,uint32(l1)+24)
k=Fn19213(m,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if k!=0{goto r
}
s:t=1
l=Fn19243(m,f,j,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if l==0{goto t
}
U=Fn18055(m,f,l,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{p=t
goto g
}
Fn19245(m,l)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
u:p=0
g:i=p
e:if i!=0{goto f
}
Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9130511,51,8499664)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
x=0
Fn17930(m,6,209,x,x)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto d
p:j=8578811
goto q
v:n=Fn19243(m,f,j,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if n==0{goto w
}
ab= *_i32(a,uint32(k))
o=Fn19246(m,n,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn19245(m,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if o==0{goto x
}
ah=Fn18055(m,f,o,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{p=1
goto g
}
Fn19245(m,o)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto u
r:P= *_i32(a,uint32(k))
if P!=0{goto v
}
goto s
t:Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9129559,517,8481274)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u=0
Fn17930(m,6,210,u,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=0
goto e
w:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9129559,543,8958882)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=0
Fn17930(m,6,210,v,v)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i=0
goto e
x:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9129559,549,8958882)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
w=0
Fn17930(m,6,524303,w,w)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
i=0
goto e
n:A= -1
goto o
}
func Fn18321(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,d,e,A,B,f,C,D,g,E,F,h,G,H,k int64
var I,J,i,K,L,j,N,O,b,c,l,n,o,p,q,r int64
var s,t,u,v,w,x int64
y= *_i64(a,uint32(l1))
z= *_i64(a,uint32(l2))
d=144115188075855870
e=y-z+d
*_i64(a,uint32(l0))=e
A= *_i64(a,uint32(l1)+8)
B= *_i64(a,uint32(l2)+8)
f=A-B+d
*_i64(a,uint32(l0)+8)=f
C= *_i64(a,uint32(l1)+16)
D= *_i64(a,uint32(l2)+16)
g=C-D+d
*_i64(a,uint32(l0)+16)=g
E= *_i64(a,uint32(l1)+24)
F= *_i64(a,uint32(l2)+24)
h=E-F+d
*_i64(a,uint32(l0)+24)=h
G= *_i64(a,uint32(l1)+32)
H= *_i64(a,uint32(l2)+32)
k=G-H+144115188075855868
*_i64(a,uint32(l0)+32)=k
I= *_i64(a,uint32(l1)+40)
J= *_i64(a,uint32(l2)+40)
i=I-J+d
*_i64(a,uint32(l0)+40)=i
K= *_i64(a,uint32(l1)+48)
L= *_i64(a,uint32(l2)+48)
j=K-L+d
*_i64(a,uint32(l0)+48)=j
N= *_i64(a,uint32(l2)+56)
O= *_i64(a,uint32(l1)+56)
b=72057594037927935
c=56
l=g&b+int64(uint64(f)>>(uint(c)%64))
n=h&b+int64(uint64(g)>>(uint(c)%64))
*_i64(a,uint32(l0)+24)=int64(uint64(l)>>(uint(c)%64))+n&b
o=f&b+int64(uint64(e)>>(uint(c)%64))
*_i64(a,uint32(l0)+16)=l&b+int64(uint64(o)>>(uint(c)%64))
p=j&b+int64(uint64(i)>>(uint(c)%64))
q=O-N+d
r=int64(uint64(j)>>(uint(c)%64))+q&b
*_i64(a,uint32(l0)+56)=int64(uint64(p)>>(uint(c)%64))+r&b
s=int64(uint64(q)>>(uint(c)%64))
t=e&b+s
*_i64(a,uint32(l0)+8)=o&b+int64(uint64(t)>>(uint(c)%64))
u=int64(uint64(r)>>(uint(c)%64))
*_i64(a,uint32(l0))=u+t&b
v=s+k
w=i&b+int64(uint64(v)>>(uint(c)%64))
*_i64(a,uint32(l0)+48)=p&b+int64(uint64(w)>>(uint(c)%64))
x=v&b+int64(uint64(h)>>(uint(c)%64))+u
*_i64(a,uint32(l0)+40)=w&b+int64(uint64(x)>>(uint(c)%64))
*_i64(a,uint32(l0)+32)=x&b+int64(uint64(n)>>(uint(c)%64))
return
}
func Fn18333(m*base.Module,l0 int32,l1 int32){a:=m.M
var cf,b,aJ,y,z,A,r,s,c,C,t,D,E,B,u,d int32
var F,aK,aL,aM,U,cg,N,O,V,x,P,ch,v,K,L,W int32
var X,Y,aN,G,ci,aO,w,cj,ck,cl,cm,cn,co,cp int32
var cq,cr,Z,cs,ct,aa,cu,cv,ab,cw,cx,ac,cy,cz,aP,cA int64
var cB,ad,cC,cD,ae,cE,cF,e,f,aQ,aR,aS,aT,aU,aV,aW int64
var aX,aY,aZ,a0,a1,cG,cH,af,cI,cJ,ag,cK,cL,ah,cM,cN int64
var ai,cO,cP,a2,cQ,cR,aj,cS,cT,ak,cU,cV,g,h,a3,a4 int64
var a5,a6,a7,a8,a9,ba,bb,bc,bd,be,cW,cX,H,al,cY,cZ int64
var am,c0,c1,an,c2,c3,ao,c4,c5,bf,c6,c7,ap,c8,c9,aq int64
var da,db,i,j,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int64
var dc,dd,I,ar,de,df,as,dg,dh,at,di,dj,au,dk,dl,bs int64
var dm,dn,av,do,dp,aw,dq,dr,k,l,bt,bu,bv,bw,bx,by int64
var bz,bA,bB,bC,bD,bE,bF,ax,bG,ay,bH,az,bI,aA,bJ,bK int64
var bL,aB,bM,aC,bN,n,o,bO,bP,bQ,bR,bS,bT,bU,bV,bW int64
var bX,bY,bZ,ds,dt,J,aD,du,dv,aE,dw,dx,aF,dy,dz,aG int64
var dA,dB,b0,dC,dD,aH,dE,dF,aI,dG,dH,p,q,b1,b2,b3 int64
var b4,b5,b6,b7,b8,b9,ca,cb,cc,dI,dJ,dK,dL,dM,dN,dO int64
var dP,dQ,cd,dR,dS,dT,dU,dV,dW,dX,dY,Q,R,dZ,d0,d1 int64
var S,T,ce,d2,d3,d4,d5,d6,d7,d8,d9,ea int64
_=dI
cf=m.G0
b=cf-640
m.G0=b
aJ=256
base.MemoryCopy(m,b,l1,aJ)
y=b+448
Fn18315(m,y,b)
a=m.M
z=b+aJ
A=b- -64
Fn18315(m,z,A)
a=m.M
r=b+576
cq= *_i64(a,uint32(z))
cr= *_i64(a,uint32(y))
Z=cq+cr
*_i64(a,uint32(r))=Z
cs= *_i64(a,uint32(z)+8)
ct= *_i64(a,uint32(y)+8)
aa=cs+ct
*_i64(a,uint32(r)+8)=aa
cu= *_i64(a,uint32(z)+16)
cv= *_i64(a,uint32(y)+16)
ab=cu+cv
*_i64(a,uint32(r)+16)=ab
cw= *_i64(a,uint32(z)+24)
cx= *_i64(a,uint32(y)+24)
ac=cw+cx
*_i64(a,uint32(r)+24)=ac
cy= *_i64(a,uint32(z)+32)
cz= *_i64(a,uint32(y)+32)
aP=cy+cz
*_i64(a,uint32(r)+32)=aP
cA= *_i64(a,uint32(z)+40)
cB= *_i64(a,uint32(y)+40)
ad=cA+cB
*_i64(a,uint32(r)+40)=ad
cC= *_i64(a,uint32(z)+48)
cD= *_i64(a,uint32(y)+48)
ae=cC+cD
*_i64(a,uint32(r)+48)=ae
cE= *_i64(a,uint32(z)+56)
cF= *_i64(a,uint32(y)+56)
e=72057594037927935
f=56
aQ=ab&e+int64(uint64(aa)>>(uint(f)%64))
aR=ac&e+int64(uint64(ab)>>(uint(f)%64))
*_i64(a,uint32(r)+24)=int64(uint64(aQ)>>(uint(f)%64))+aR&e
aS=aa&e+int64(uint64(Z)>>(uint(f)%64))
*_i64(a,uint32(r)+16)=aQ&e+int64(uint64(aS)>>(uint(f)%64))
aT=ae&e+int64(uint64(ad)>>(uint(f)%64))
aU=cE+cF
aV=int64(uint64(ae)>>(uint(f)%64))+aU&e
*_i64(a,uint32(r)+56)=int64(uint64(aT)>>(uint(f)%64))+aV&e
aW=int64(uint64(aU)>>(uint(f)%64))
aX=Z&e+aW
*_i64(a,uint32(r)+8)=aS&e+int64(uint64(aX)>>(uint(f)%64))
aY=int64(uint64(aV)>>(uint(f)%64))
*_i64(a,uint32(r))=aY+aX&e
aZ=aW+aP
a0=ad&e+int64(uint64(aZ)>>(uint(f)%64))
*_i64(a,uint32(r)+48)=aT&e+int64(uint64(a0)>>(uint(f)%64))
a1=aZ&e+int64(uint64(ac)>>(uint(f)%64))+aY
*_i64(a,uint32(r)+40)=a0&e+int64(uint64(a1)>>(uint(f)%64))
*_i64(a,uint32(r)+32)=a1&e+int64(uint64(aR)>>(uint(f)%64))
s=b+320
cG= *_i64(a,uint32(b))
cH= *_i64(a,uint32(A))
af=cG+cH
*_i64(a,uint32(s))=af
cI= *_i64(a,uint32(b)+8)
cJ= *_i64(a,uint32(A)+8)
ag=cI+cJ
*_i64(a,uint32(s)+8)=ag
cK= *_i64(a,uint32(b)+16)
cL= *_i64(a,uint32(A)+16)
ah=cK+cL
*_i64(a,uint32(s)+16)=ah
cM= *_i64(a,uint32(b)+24)
cN= *_i64(a,uint32(A)+24)
ai=cM+cN
*_i64(a,uint32(s)+24)=ai
cO= *_i64(a,uint32(b)+32)
cP= *_i64(a,uint32(A)+32)
a2=cO+cP
*_i64(a,uint32(s)+32)=a2
cQ= *_i64(a,uint32(b)+40)
cR= *_i64(a,uint32(A)+40)
aj=cQ+cR
*_i64(a,uint32(s)+40)=aj
cS= *_i64(a,uint32(b)+48)
cT= *_i64(a,uint32(A)+48)
ak=cS+cT
*_i64(a,uint32(s)+48)=ak
cU= *_i64(a,uint32(b)+56)
cV= *_i64(a,uint32(A)+56)
g=72057594037927935
h=56
a3=ah&g+int64(uint64(ag)>>(uint(h)%64))
a4=ai&g+int64(uint64(ah)>>(uint(h)%64))
*_i64(a,uint32(s)+24)=int64(uint64(a3)>>(uint(h)%64))+a4&g
a5=ag&g+int64(uint64(af)>>(uint(h)%64))
*_i64(a,uint32(s)+16)=a3&g+int64(uint64(a5)>>(uint(h)%64))
a6=ak&g+int64(uint64(aj)>>(uint(h)%64))
a7=cU+cV
a8=int64(uint64(ak)>>(uint(h)%64))+a7&g
*_i64(a,uint32(s)+56)=int64(uint64(a6)>>(uint(h)%64))+a8&g
a9=int64(uint64(a7)>>(uint(h)%64))
ba=af&g+a9
*_i64(a,uint32(s)+8)=a5&g+int64(uint64(ba)>>(uint(h)%64))
bb=int64(uint64(a8)>>(uint(h)%64))
*_i64(a,uint32(s))=bb+ba&g
bc=a9+a2
bd=aj&g+int64(uint64(bc)>>(uint(h)%64))
*_i64(a,uint32(s)+48)=a6&g+int64(uint64(bd)>>(uint(h)%64))
be=bc&g+int64(uint64(ai)>>(uint(h)%64))+bb
*_i64(a,uint32(s)+40)=bd&g+int64(uint64(be)>>(uint(h)%64))
*_i64(a,uint32(s)+32)=be&g+int64(uint64(a4)>>(uint(h)%64))
c=b+384
Fn18315(m,c,b+320)
a=m.M
C=b+576
cW= *_i64(a,uint32(c))
cX= *_i64(a,uint32(C))
H=144115188075855870
al=cW-cX+H
*_i64(a,uint32(c))=al
cY= *_i64(a,uint32(c)+8)
cZ= *_i64(a,uint32(C)+8)
am=cY-cZ+H
*_i64(a,uint32(c)+8)=am
c0= *_i64(a,uint32(c)+16)
c1= *_i64(a,uint32(C)+16)
an=c0-c1+H
*_i64(a,uint32(c)+16)=an
c2= *_i64(a,uint32(c)+24)
c3= *_i64(a,uint32(C)+24)
ao=c2-c3+H
*_i64(a,uint32(c)+24)=ao
c4= *_i64(a,uint32(c)+32)
c5= *_i64(a,uint32(C)+32)
bf=c4-c5+144115188075855868
*_i64(a,uint32(c)+32)=bf
c6= *_i64(a,uint32(c)+40)
c7= *_i64(a,uint32(C)+40)
ap=c6-c7+H
*_i64(a,uint32(c)+40)=ap
c8= *_i64(a,uint32(c)+48)
c9= *_i64(a,uint32(C)+48)
aq=c8-c9+H
*_i64(a,uint32(c)+48)=aq
da= *_i64(a,uint32(C)+56)
db= *_i64(a,uint32(c)+56)
i=72057594037927935
j=56
bg=an&i+int64(uint64(am)>>(uint(j)%64))
bh=ao&i+int64(uint64(an)>>(uint(j)%64))
*_i64(a,uint32(c)+24)=int64(uint64(bg)>>(uint(j)%64))+bh&i
bi=am&i+int64(uint64(al)>>(uint(j)%64))
*_i64(a,uint32(c)+16)=bg&i+int64(uint64(bi)>>(uint(j)%64))
bj=aq&i+int64(uint64(ap)>>(uint(j)%64))
bk=db-da+H
bl=int64(uint64(aq)>>(uint(j)%64))+bk&i
*_i64(a,uint32(c)+56)=int64(uint64(bj)>>(uint(j)%64))+bl&i
bm=int64(uint64(bk)>>(uint(j)%64))
bn=al&i+bm
*_i64(a,uint32(c)+8)=bi&i+int64(uint64(bn)>>(uint(j)%64))
bo=int64(uint64(bl)>>(uint(j)%64))
*_i64(a,uint32(c))=bo+bn&i
bp=bm+bf
bq=ap&i+int64(uint64(bp)>>(uint(j)%64))
*_i64(a,uint32(c)+48)=bj&i+int64(uint64(bq)>>(uint(j)%64))
br=bp&i+int64(uint64(ao)>>(uint(j)%64))+bo
*_i64(a,uint32(c)+40)=bq&i+int64(uint64(br)>>(uint(j)%64))
*_i64(a,uint32(c)+32)=br&i+int64(uint64(bh)>>(uint(j)%64))
t=b+320
D=b+256
E=b+448
dc= *_i64(a,uint32(D))
dd= *_i64(a,uint32(E))
I=144115188075855870
ar=dc-dd+I
*_i64(a,uint32(t))=ar
de= *_i64(a,uint32(D)+8)
df= *_i64(a,uint32(E)+8)
as=de-df+I
*_i64(a,uint32(t)+8)=as
dg= *_i64(a,uint32(D)+16)
dh= *_i64(a,uint32(E)+16)
at=dg-dh+I
*_i64(a,uint32(t)+16)=at
di= *_i64(a,uint32(D)+24)
dj= *_i64(a,uint32(E)+24)
au=di-dj+I
*_i64(a,uint32(t)+24)=au
dk= *_i64(a,uint32(D)+32)
dl= *_i64(a,uint32(E)+32)
bs=dk-dl+144115188075855868
*_i64(a,uint32(t)+32)=bs
dm= *_i64(a,uint32(D)+40)
dn= *_i64(a,uint32(E)+40)
av=dm-dn+I
*_i64(a,uint32(t)+40)=av
do= *_i64(a,uint32(D)+48)
dp= *_i64(a,uint32(E)+48)
aw=do-dp+I
*_i64(a,uint32(t)+48)=aw
dq= *_i64(a,uint32(E)+56)
dr= *_i64(a,uint32(D)+56)
k=72057594037927935
l=56
bt=at&k+int64(uint64(as)>>(uint(l)%64))
bu=au&k+int64(uint64(at)>>(uint(l)%64))
*_i64(a,uint32(t)+24)=int64(uint64(bt)>>(uint(l)%64))+bu&k
bv=as&k+int64(uint64(ar)>>(uint(l)%64))
*_i64(a,uint32(t)+16)=bt&k+int64(uint64(bv)>>(uint(l)%64))
bw=aw&k+int64(uint64(av)>>(uint(l)%64))
bx=dr-dq+I
by=int64(uint64(aw)>>(uint(l)%64))+bx&k
*_i64(a,uint32(t)+56)=int64(uint64(bw)>>(uint(l)%64))+by&k
bz=int64(uint64(bx)>>(uint(l)%64))
bA=ar&k+bz
*_i64(a,uint32(t)+8)=bv&k+int64(uint64(bA)>>(uint(l)%64))
bB=int64(uint64(by)>>(uint(l)%64))
*_i64(a,uint32(t))=bB+bA&k
bC=bz+bs
bD=av&k+int64(uint64(bC)>>(uint(l)%64))
*_i64(a,uint32(t)+48)=bw&k+int64(uint64(bD)>>(uint(l)%64))
bE=bC&k+int64(uint64(au)>>(uint(l)%64))+bB
*_i64(a,uint32(t)+40)=bD&k+int64(uint64(bE)>>(uint(l)%64))
*_i64(a,uint32(t)+32)=bE&k+int64(uint64(bu)>>(uint(l)%64))
B=b+448
Fn18315(m,B,b+128)
a=m.M
u=b+256
bF= *_i64(a,uint32(B))
ax=bF+bF
*_i64(a,uint32(u))=ax
bG= *_i64(a,uint32(B)+8)
ay=bG+bG
*_i64(a,uint32(u)+8)=ay
bH= *_i64(a,uint32(B)+16)
az=bH+bH
*_i64(a,uint32(u)+16)=az
bI= *_i64(a,uint32(B)+24)
aA=bI+bI
*_i64(a,uint32(u)+24)=aA
bJ= *_i64(a,uint32(B)+32)
bK=bJ+bJ
*_i64(a,uint32(u)+32)=bK
bL= *_i64(a,uint32(B)+40)
aB=bL+bL
*_i64(a,uint32(u)+40)=aB
bM= *_i64(a,uint32(B)+48)
aC=bM+bM
*_i64(a,uint32(u)+48)=aC
bN= *_i64(a,uint32(B)+56)
n=72057594037927935
o=56
bO=az&n+int64(uint64(ay)>>(uint(o)%64))
bP=aA&n+int64(uint64(az)>>(uint(o)%64))
*_i64(a,uint32(u)+24)=int64(uint64(bO)>>(uint(o)%64))+bP&n
bQ=ay&n+int64(uint64(ax)>>(uint(o)%64))
*_i64(a,uint32(u)+16)=bO&n+int64(uint64(bQ)>>(uint(o)%64))
bR=aC&n+int64(uint64(aB)>>(uint(o)%64))
bS=bN+bN
bT=int64(uint64(aC)>>(uint(o)%64))+bS&n
*_i64(a,uint32(u)+56)=int64(uint64(bR)>>(uint(o)%64))+bT&n
bU=int64(uint64(bS)>>(uint(o)%64))
bV=ax&n+bU
*_i64(a,uint32(u)+8)=bQ&n+int64(uint64(bV)>>(uint(o)%64))
bW=int64(uint64(bT)>>(uint(o)%64))
*_i64(a,uint32(u))=bW+bV&n
bX=bU+bK
bY=aB&n+int64(uint64(bX)>>(uint(o)%64))
*_i64(a,uint32(u)+48)=bR&n+int64(uint64(bY)>>(uint(o)%64))
bZ=bX&n+int64(uint64(aA)>>(uint(o)%64))+bW
*_i64(a,uint32(u)+40)=bY&n+int64(uint64(bZ)>>(uint(o)%64))
*_i64(a,uint32(u)+32)=bZ&n+int64(uint64(bP)>>(uint(o)%64))
d=b+256
F=b+320
ds= *_i64(a,uint32(d))
dt= *_i64(a,uint32(F))
J=144115188075855870
aD=ds-dt+J
*_i64(a,uint32(d))=aD
du= *_i64(a,uint32(d)+8)
dv= *_i64(a,uint32(F)+8)
aE=du-dv+J
*_i64(a,uint32(d)+8)=aE
dw= *_i64(a,uint32(d)+16)
dx= *_i64(a,uint32(F)+16)
aF=dw-dx+J
*_i64(a,uint32(d)+16)=aF
dy= *_i64(a,uint32(d)+24)
dz= *_i64(a,uint32(F)+24)
aG=dy-dz+J
*_i64(a,uint32(d)+24)=aG
dA= *_i64(a,uint32(d)+32)
dB= *_i64(a,uint32(F)+32)
b0=dA-dB+144115188075855868
*_i64(a,uint32(d)+32)=b0
dC= *_i64(a,uint32(d)+40)
dD= *_i64(a,uint32(F)+40)
aH=dC-dD+J
*_i64(a,uint32(d)+40)=aH
dE= *_i64(a,uint32(d)+48)
dF= *_i64(a,uint32(F)+48)
aI=dE-dF+J
*_i64(a,uint32(d)+48)=aI
dG= *_i64(a,uint32(F)+56)
dH= *_i64(a,uint32(d)+56)
p=72057594037927935
q=56
b1=aF&p+int64(uint64(aE)>>(uint(q)%64))
b2=aG&p+int64(uint64(aF)>>(uint(q)%64))
*_i64(a,uint32(d)+24)=int64(uint64(b1)>>(uint(q)%64))+b2&p
b3=aE&p+int64(uint64(aD)>>(uint(q)%64))
*_i64(a,uint32(d)+16)=b1&p+int64(uint64(b3)>>(uint(q)%64))
b4=aI&p+int64(uint64(aH)>>(uint(q)%64))
b5=dH-dG+J
b6=int64(uint64(aI)>>(uint(q)%64))+b5&p
*_i64(a,uint32(d)+56)=int64(uint64(b4)>>(uint(q)%64))+b6&p
b7=int64(uint64(b5)>>(uint(q)%64))
b8=aD&p+b7
*_i64(a,uint32(d)+8)=b3&p+int64(uint64(b8)>>(uint(q)%64))
b9=int64(uint64(b6)>>(uint(q)%64))
*_i64(a,uint32(d))=b9+b8&p
ca=b7+b0
cb=aH&p+int64(uint64(ca)>>(uint(q)%64))
*_i64(a,uint32(d)+48)=b4&p+int64(uint64(cb)>>(uint(q)%64))
cc=ca&p+int64(uint64(aG)>>(uint(q)%64))+b9
*_i64(a,uint32(d)+40)=cb&p+int64(uint64(cc)>>(uint(q)%64))
*_i64(a,uint32(d)+32)=cc&p+int64(uint64(b2)>>(uint(q)%64))
aK=b+256
aL=b+384
Fn18313(m,b+448,aK,aL)
a=m.M
aM=b+320
U=b+576
Fn18313(m,aL,aM,U)
a=m.M
Fn18313(m,aM,U,aK)
a=m.M
Fn18832(m,U,64)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
N=b+576
O=b+320
Fn18315(m,N,O)
a=m.M
V=b+512
dI=Fn18323(m,V,N)
a=m.M
Fn18315(m,N,V)
a=m.M
Fn18313(m,V,N,O)
a=m.M
dJ= *_i64(a,uint32(b)+568)
*_i64(a,uint32(b)+376)=dJ
dK= *_i64(a,uint32(b)+560)
*_i64(a,uint32(b)+368)=dK
dL= *_i64(a,uint32(b)+552)
*_i64(a,uint32(b)+360)=dL
dM= *_i64(a,uint32(b)+544)
*_i64(a,uint32(b)+352)=dM
dN= *_i64(a,uint32(b)+536)
*_i64(a,uint32(b)+344)=dN
dO= *_i64(a,uint32(b)+528)
*_i64(a,uint32(b)+336)=dO
dP= *_i64(a,uint32(b)+520)
*_i64(a,uint32(b)+328)=dP
dQ= *_i64(a,uint32(b)+512)
*_i64(a,uint32(b)+320)=dQ
x=b+448
Fn18313(m,b+256,x,O)
a=m.M
Fn18313(m,x,b+384,O)
a=m.M
P=0
*_u8(a,uint32(l0)+56)=uint8(P)
cd=0
ch=m.G0
v=ch-80
m.G0=v
dR= *_i64(a,uint32(x)+56)
*_i64(a,uint32(v)+72)=dR
dS= *_i64(a,uint32(x)+48)
*_i64(a,uint32(v)+64)=dS
dT= *_i64(a,uint32(x)+40)
*_i64(a,uint32(v)+56)=dT
dU= *_i64(a,uint32(x)+32)
*_i64(a,uint32(v)+48)=dU
dV= *_i64(a,uint32(x)+24)
*_i64(a,uint32(v)+40)=dV
dW= *_i64(a,uint32(x)+16)
*_i64(a,uint32(v)+32)=dW
dX= *_i64(a,uint32(x)+8)
*_i64(a,uint32(v)+24)=dX
dY= *_i64(a,uint32(x))
*_i64(a,uint32(v)+16)=dY
Fn18317(m,v+16)
a=m.M
K=P
Q=cd
R=cd
L=P
W=P
c:if 7<uint32(K){X=K
S=Q
T=R
Y=L
goto b
}
if 7<uint32(L){X=K
S=Q
T=R
Y=L
goto b
}
dZ= *_i64(a,uint32(v+16+L<<3))
Fn38031(m,v,dZ,0,K)
a=m.M
d0= *_i64(a,uint32(v)+8)
d1= *_i64(a,uint32(v))
X=K|56
S=d0|Q
T=d1|R
Y=L+1
b: *_u8(a,uint32(l0+W))=uint8(T)
ce=8
aN=W+1
if aN!=56{K=X-8
Q=int64(uint64(S)>>(uint(ce)%64))
R=S<<56|int64(uint64(T)>>(uint(ce)%64))
L=Y
W=aN
goto c
}
m.G0=v+80
G=b+256
ci=m.G0
aO= -64
w=ci+aO
m.G0=w
d2= *_i64(a,uint32(G)+56)
*_i64(a,uint32(w)+56)=d2
d3= *_i64(a,uint32(G)+48)
*_i64(a,uint32(w)+48)=d3
d4= *_i64(a,uint32(G)+40)
*_i64(a,uint32(w)+40)=d4
d5= *_i64(a,uint32(G)+32)
*_i64(a,uint32(w)+32)=d5
d6= *_i64(a,uint32(G)+24)
*_i64(a,uint32(w)+24)=d6
d7= *_i64(a,uint32(G)+16)
*_i64(a,uint32(w)+16)=d7
d8= *_i64(a,uint32(G)+8)
*_i64(a,uint32(w)+8)=d8
d9= *_i64(a,uint32(G))
*_i64(a,uint32(w))=d9
Fn18317(m,w)
a=m.M
ea= *_i64(a,uint32(w))
m.G0=w-aO
cj=int32(*_u8(a,uint32(l0)+56))
ck=base.I32_wrap_i64(0-ea&1)&128|cj
*_u8(a,uint32(l0)+56)=uint8(ck)
Fn18832(m,b+448,64)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Fn18832(m,b+384,64)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
Fn18832(m,b+320,64)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
Fn18832(m,b+256,64)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
Fn18832(m,b,256)
a=m.M
cp=m.ExcPending
if cp==0{m.G0=b+640
return
}
a:return
}
func Fn18421(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,A,c,k,l,B,C,D,E,F,G,H,I,u,J,n int32
var f,o,h,K,L,N,d,O,p,P,Q,R,S,v,w,T int32
var i,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,x,af,q,g int32
var r,j,ag,ah,ai,e,aj,s,ak,al,am,an,y,z,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,aA,b int32
t=0
A=m.G0
c=A-16
m.G0=c
if l1==t{b=t
goto a
}
k= *_i32(a,uint32(l0)+52)
if k==0{goto k
}
l= *_i32(a,uint32(l0)+48)
if l==l1{b=k
goto a
}
B= *_i32(a,uint32(l)+4)
C= *_i32(a,uint32(l1)+4)
if B==C{goto l
}
m:F= *_i32(a,uint32(l0)+24)
G= *_i32(a,uint32(F))
if base.B2i32(G==1)==0{goto n
}
H= *_i32(a,uint32(l0)+56)
I= *_i32(a,uint32(l0)+64)
if H!=I{goto e
}
u= *_i32(a,uint32(l0)+60)
if u==0{goto o
}
J= *_i32(a,uint32(u))
n=J
p:if n<=0{goto e
}
f=0
q:o= *_i32(a,uint32(l0)+60)
h=0
if o==h{d=h
goto c
}
if f<0{d=h
goto c
}
K= *_i32(a,uint32(o))
if K<=f{d=h
goto c
}
L= *_i32(a,uint32(o)+4)
N= *_i32(a,uint32(L+f<<2))
d=N
c:O= *_i32(a,uint32(d)+8)
if O&l2!=l2{goto f
}
p= *_i32(a,uint32(d))
if l1==p{goto g
}
P= *_i32(a,uint32(l1)+4)
Q= *_i32(a,uint32(p)+4)
if P!=Q{goto f
}
R= *_i32(a,uint32(l1)+20)
S= *_i32(a,uint32(p)+20)
if R==S{goto g
}
f:v=f+1
if n!=v{f=v
goto q
}
e:w= *_i32(a,uint32(l0)+48)
T= *_i32(a,uint32(w)+120)
if T==0{goto r
}
i=0
U= *_i32(a,uint32(l1)+12)
V=Fn18436(m,w,U)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V==0{b=i
goto a
}
*_i32(a,uint32(c)+12)=l2
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c)+8)=0
X= *_i32(a,uint32(l0)+48)
Y= *_i32(a,uint32(l0)+52)
Z=Fn18445(m,X,Y,l2,11284,c+4)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z==0{b=i
goto a
}
ab= *_i32(a,uint32(l0)+24)
ac= *_i32(a,uint32(ab))
if base.B2i32(ac==1)==0{goto s
}
x= *_i32(a,uint32(l0)+60)
if x==0{goto t
}
af= *_i32(a,uint32(x))
q=af
u:if q<=0{goto h
}
g=0
v:r= *_i32(a,uint32(l0)+60)
j=0
if r==j{e=j
goto d
}
if g<0{e=j
goto d
}
ag= *_i32(a,uint32(r))
if ag<=g{e=j
goto d
}
ah= *_i32(a,uint32(r)+4)
ai= *_i32(a,uint32(ah+g<<2))
e=ai
d:aj= *_i32(a,uint32(e)+8)
if aj&l2!=l2{goto i
}
s= *_i32(a,uint32(e))
if l1==s{goto j
}
ak= *_i32(a,uint32(l1)+4)
al= *_i32(a,uint32(s)+4)
if ak!=al{goto i
}
am= *_i32(a,uint32(l1)+20)
an= *_i32(a,uint32(s)+20)
if am==an{goto j
}
i:y=g+1
if q!=y{g=y
goto v
}
h:ar= *_i32(a,uint32(l0)+56)
as= *_i32(a,uint32(l0)+64)
if ar!=as{goto w
}
x:au= *_i32(a,uint32(c)+8)
av=Fn18423(m,l0,l1,au,l2)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if av==0{goto y
}
az= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+64)=az
aA= *_i32(a,uint32(c)+8)
b=aA
a:m.G0=c+16
return b
k:b=0
goto a
l:D= *_i32(a,uint32(l)+20)
E= *_i32(a,uint32(l1)+20)
if D==E{b=k
goto a
}
goto m
n:b=0
goto a
g:aq= *_i32(a,uint32(d)+4)
b=aq
goto a
o:n= -1
goto p
r:b=0
goto a
b:return 0
s:ad= *_i32(a,uint32(c)+8)
Fn18439(m,l1,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
b=i
goto a
t:q= -1
goto u
z:z= *_i32(a,uint32(e)+4)
if z==0{goto h
}
ao= *_i32(a,uint32(c)+8)
Fn18439(m,l1,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
b=z
goto a
j:goto z
w:Fn18422(m,l0)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
goto x
y:ax= *_i32(a,uint32(c)+8)
Fn18439(m,l1,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
b=i
goto a
}
func Fn18689(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,J,b,K,q,e,L,r,s,t,N,O,P,Q,R,S int32
var T,U,V,W,X,g,u,h,i,v,j,Y,k,Z,w,aa int32
var ab,x,ac,ad,y,ae,af,z,A,ag,ah,ai,aj,ak,al,am int32
var an,l,n,B,o,ao,p,ap,C,aq,ar,D,as,at,E,au int32
var av,F,G,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,H int32
var I,f,aI,aJ,c int32
d=0
J=m.G0
b=J-304
m.G0=b
if l3!=0{goto g
}
q= *_i32(a,uint32(l0))
if q!=0{e=q
goto d
}
c=d
b:m.G0=b+304
return c
d:if e==0{goto h
}
L= *_i32(a,uint32(e)+12)
r=1
s=int32(uint32(L)>>(uint(r)%32))&r
i:if s!=0{c=d
goto b
}
if l1!=0{goto j
}
k:aE= *_i32(a,uint32(l0)+4)
aF= *_i32(a,uint32(l0)+8)
aG=Fn17999(m,aE,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
H=0
I=base.B2i32(aG!=H)
if l1==H{c=I
goto b
}
f=I
c:Fn18832(m,b,144)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn18832(m,b+160,144)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=f
goto b
e: *_i32(a,uint32(l0))=l3
e=l3
goto d
g:K= *_i32(a,uint32(l0))
if l3==K{goto e
}
if l1==0{c=d
goto b
}
if l2<0{c=d
goto b
}
goto e
h:s=0
goto i
j:t=Fn18081(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 144<uint32(t){c=d
goto b
}
if t<l2{goto l
}
if l2<0{c=d
goto b
}
if l2!=0{goto m
}
n: *_i32(a,uint32(b)+156)=l2
g=l2
o:if g==144{goto f
}
u=144-g
if u==0{goto f
}
base.MemoryFill(m,g+b,int32(0),u)
f:h= -144
p:i=b+160+h
v=144
j=b+h
Y=int32(*_u8(a,uint32(j+v)))
k=54
Z=Y^k
*_u8(a,uint32(i+v))=uint8(Z)
w=145
aa=int32(*_u8(a,uint32(j+w)))
ab=aa^k
*_u8(a,uint32(i+w))=uint8(ab)
x=146
ac=int32(*_u8(a,uint32(j+x)))
ad=ac^k
*_u8(a,uint32(i+x))=uint8(ad)
y=147
ae=int32(*_u8(a,uint32(j+y)))
af=ae^k
*_u8(a,uint32(i+y))=uint8(af)
z=h+4
if z!=0{h=z
goto p
}
A=0
ag= *_i32(a,uint32(l0)+8)
ah=Fn17991(m,ag,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{f=A
goto c
}
aj= *_i32(a,uint32(l0)+8)
ak=Fn18081(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn17992(m,aj,b+160,ak)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{f=A
goto c
}
l= -144
q:n=b+160+l
B=144
o=b+l
ao=int32(*_u8(a,uint32(o+B)))
p=92
ap=ao^p
*_u8(a,uint32(n+B))=uint8(ap)
C=145
aq=int32(*_u8(a,uint32(o+C)))
ar=aq^p
*_u8(a,uint32(n+C))=uint8(ar)
D=146
as=int32(*_u8(a,uint32(o+D)))
at=as^p
*_u8(a,uint32(n+D))=uint8(at)
E=147
au=int32(*_u8(a,uint32(o+E)))
av=au^p
*_u8(a,uint32(n+E))=uint8(av)
F=l+4
if F!=0{l=F
goto q
}
G=0
aw= *_i32(a,uint32(l0)+12)
ax=Fn17991(m,aw,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax==0{f=G
goto c
}
az= *_i32(a,uint32(l0)+12)
aA=Fn18081(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn17992(m,az,b+160,aA)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{f=G
goto c
}
goto k
a:return 0
l:O= *_i32(a,uint32(l0)+4)
P=Fn17991(m,O,e)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{c=d
goto b
}
R= *_i32(a,uint32(l0)+4)
S=Fn17992(m,R,l1,l2)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{c=d
goto b
}
U= *_i32(a,uint32(l0)+4)
V=Fn17994(m,U,b,b+156)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{c=d
goto b
}
X= *_i32(a,uint32(b)+156)
g=X
goto o
m:base.MemoryCopy(m,b,l1,l2)
goto n
}
func Fn19002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var G,H,I,j,d,J,K,L,w,N,b,O,P,Q,R,x int32
var q,S,T,U,V,y,r,W,X,Y,z,Z,k,aa,ab,ac int32
var ad,ae,af,A,ag,ah,e,ai,aj,ak,B,al,f,c,s,l int32
var am,an,ao,g,ap,aq,ar,as,at,C,i,n,au,D,av,t int32
var h,u,o,aw,ax,ay,p,az,aA,aB,E,F,v,aC int32
_,_=ai,az
G=m.G0
H=m.G4
if G-H<65536{goto i
}
I=m.G0
m.G0=I-32
j= *_i32(a,uint32(l0)+40)
d=Fn18739(m,j,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if d==0{goto j
}
b=Fn18826(m,20,9131519,2148)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b!=0{goto k
}
F=0
l:v=F
f:aC=m.G0
m.G0=aC+32
return v
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:Fn17928(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
w=0
Fn17930(m,15,786691,w,w)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
v=0
goto f
k: *_i32(a,uint32(b)+16)=l4
*_i32(a,uint32(b)+12)=l3
*_i32(a,uint32(b)+8)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
P= *_i32(a,uint32(d)+16)
Q= *_i32(a,uint32(P))
if base.B2i32(Q==1)==0{goto m
}
x=0
q=Fn19213(m,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if q==0{goto n
}
V= *_i32(a,uint32(q))
y=0
r=Fn19247(m,j,V,y,y)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if r==0{goto o
}
k=Fn18826(m,r,9129559,600)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if k!=0{goto p
}
q:e=0
b:if e!=0{goto r
}
s:B= *_i32(a,uint32(d)+4)
if B==0{goto t
}
al= *_i32(a,uint32(B))
f=al
u:if f<=0{i=x
goto c
}
c=x
v:s= *_i32(a,uint32(d)+4)
l=0
if s==l{g=l
goto d
}
if c<0{g=l
goto d
}
am= *_i32(a,uint32(s))
if am<=c{g=l
goto d
}
an= *_i32(a,uint32(s)+4)
ao= *_i32(a,uint32(an+c<<2))
g=ao
d:ap= *_i32(a,uint32(g)+4)
aq= *_i32(a,uint32(ap))
if base.B2i32(aq==1)==0{i=c
goto c
}
ar=int32(*_u8(a,uint32(g)))
if ar&2!=0{goto w
}
g:C=c+1
if f!=C{c=C
goto v
}
n=f
x:au= *_i32(a,uint32(d)+8)
D=Fn19448(m,au,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if n!=f{t=n
goto h
}
if 0<D{E=D
goto y
}
t=n
h:h=t
z:u= *_i32(a,uint32(d)+4)
o=0
if u==o{p=o
goto e
}
if h<0{p=o
goto e
}
aw= *_i32(a,uint32(u))
if aw<=h{p=o
goto e
}
ax= *_i32(a,uint32(u)+4)
ay= *_i32(a,uint32(ax+h<<2))
p=ay
e:az=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,p,l4)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<h{h=h-1
goto z
}
Fn18829(m,b,9131519,2199)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
E=0
y:F=E
goto l
m:Fn18829(m,b,9131519,2158)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v=0
goto f
n:T=Fn18840(m,9844351,9129559,592)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
e=T
goto b
o:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9129559,596,8635999)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z=0
Fn17930(m,6,786691,z,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e=0
goto b
p:ab= *_i32(a,uint32(q))
ac=Fn19247(m,j,ab,k,r)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{e=k
goto b
}
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9129559,604,8635999)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
A=0
Fn17930(m,6,786691,A,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn18829(m,k,9129559,605)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto q
r:ai=m.T0[l3].(func(*base.Module,int32,int32)int32)(m,e,l4)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn18829(m,e,9131519,2165)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto s
c:if i!=f{t=i
goto h
}
n=i
goto x
t:f= -1
goto u
w:as=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,g,l4)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{i=c
goto c
}
goto g
goto g
}
func Fn19275(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,B,C,D,E,F,o,G,H,I,J,p,f,K,g,L int32
var N,O,q,h,P,Q,R,c,S,T,U,V,i,j,k,W int32
var X,r,Y,Z,aa,s,t,u,ab,l,ac,ad,ae,n,af,ag int32
var b,ah,ai,v,aj,ak,al,am,an,w,ao,x,ap,aq,y,ar int32
var as,at,au,av,z,aw,A,ax,ay,d,az int32
_,_,_,_,_=G,N,Q,af,ax
e=0
B=m.G0
C=m.G4
if B-C<65536{goto g
}
D=m.G0
m.G0=D-32
E= *_i32(a,uint32(l1))
F= *_i32(a,uint32(E))
if base.B2i32(F==1)==0{goto h
}
o= *_i32(a,uint32(l1)+8)
if o==0{goto i
}
A=o
j:d=A
b:az=m.G0
m.G0=az+32
return d
g:base.Wasm_trap_unreachable()
for{}
h:d=0
goto b
k:ax=Fn17935(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d=0
goto b
i:G=Fn17932(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l1))
J= *_i32(a,uint32(I))
if base.B2i32(J==1)==0{goto c
}
p= *_i32(a,uint32(l1)+4)
if p!=0{n=p
goto d
}
f=Fn18739(m,l0,5)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if f==0{goto c
}
g= *_i32(a,uint32(f)+36)
L= *_i32(a,uint32(f)+40)
N=Fn17932(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if g!=0{goto l
}
q=9320936
m:h=Fn19259(m,l0,q,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn17933(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if h==0{goto n
}
c=Fn19263(m,h,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn19262(m,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if c==0{goto o
}
U=Fn19265(m,c,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto p
}
i=c
j=563
k=108
e:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9134113,j,9072136)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
r=0
Fn17930(m,36,k,r,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
l=i
f:Fn19264(m,l)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:ad=Fn17934(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<ad{goto k
}
n=0
d:af=Fn17933(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
b=Fn19281(m,l0,n,256,3600)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if b==0{goto q
}
ai= *_i32(a,uint32(b))
v= *_i32(a,uint32(ai)+52)
if v!=0{goto r
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9132492,98,8854573)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
w=0
Fn17930(m,6,213,w,w)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
x=0
s:if x==0{goto t
}
at= *_i32(a,uint32(l1))
au= *_i32(a,uint32(at))
if base.B2i32(au==1)==0{goto u
}
z= *_i32(a,uint32(l1)+8)
if z!=0{goto v
}
*_i32(a,uint32(l1)+8)=b
A=b
goto j
a:return 0
l:q=g
goto m
p:Z= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(Z))
if base.B2i32(aa==1)==0{goto w
}
s= *_i32(a,uint32(l1)+4)
if s!=0{goto x
}
*_i32(a,uint32(l1)+4)=c
t=c
u=0
y:Fn19264(m,u)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
n=t
goto d
n:if g==0{l=e
goto f
}
i=e
j=553
k=144
goto e
o:i=e
j=559
k=143
goto e
w:l=c
goto f
x:t=s
u=c
goto y
q:d=0
goto b
r:aj= *_i32(a,uint32(b)+4)
ak=m.T0[v].(func(*base.Module,int32)int32)(m,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
x=ak
goto s
t:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9134113,757,8405566)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
y=0
Fn17930(m,6,212,y,y)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn19264(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=0
goto b
u:Fn19264(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=0
goto b
v:Fn19264(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=z
goto b
}
func Fn20779(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var x,e,f,y,an,z,b,A,c,g,l,B,C,h,D,E int32
var i,F,G,j,H,n,I,J,o,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,p,ab,ac,q,k,r,ad int32
var s,ae,af,ag,ah,ai,t,aj,u int32
var v,ak,d,ao,ap,aq,al,am,w int64
if l2==0{goto a
}
x=int32(uint32(l3)>>3)
e=l1
f=l2
y=base.B2i32(l4==0)
c:if y&1==0{goto d
}
e:if x!=0{goto f
}
aj=e
u=f
g:if u!=0{e=aj
f=u
y=0
goto c
}
a:return
d:an=m.G0
z=208
b=an-z
m.G0=b
Fn20778(m,b,l0,0)
a=m.M
Fn20778(m,l0,b,1)
a=m.M
Fn20778(m,b,l0,2)
a=m.M
Fn20778(m,l0,b,3)
a=m.M
Fn20778(m,b,l0,4)
a=m.M
Fn20778(m,l0,b,5)
a=m.M
Fn20778(m,b,l0,6)
a=m.M
Fn20778(m,l0,b,7)
a=m.M
Fn20778(m,b,l0,8)
a=m.M
Fn20778(m,l0,b,9)
a=m.M
Fn20778(m,b,l0,10)
a=m.M
Fn20778(m,l0,b,11)
a=m.M
Fn20778(m,b,l0,12)
a=m.M
Fn20778(m,l0,b,13)
a=m.M
Fn20778(m,b,l0,14)
a=m.M
Fn20778(m,l0,b,15)
a=m.M
Fn20778(m,b,l0,16)
a=m.M
Fn20778(m,l0,b,17)
a=m.M
Fn20778(m,b,l0,18)
a=m.M
Fn20778(m,l0,b,19)
a=m.M
Fn20778(m,b,l0,20)
a=m.M
Fn20778(m,l0,b,21)
a=m.M
Fn20778(m,b,l0,22)
a=m.M
Fn20778(m,l0,b,23)
a=m.M
m.G0=b+z
goto e
f:A=0
c=A
g=f
l=1
h:v= *_i64(a,uint32(l0+c))
B=base.I32_wrap_i64(int64(uint64(v)>>32))
C=base.I32_wrap_i64(int64(uint64(v)>>40))&65280|B&-16777216
h=4
D= -252645136
E=(int32(uint32(C)>>(uint(h)%32))|C)&D
i=2
F= -858993460
G=(int32(uint32(E)>>(uint(i)%32))|E)&F
j=1
H= -1431655766
n=base.I32_wrap_i64(v)
I=16
J=int32(uint32(n)>>(uint(I)%32))
o=8
K=16711935
L=(J<<(uint(o)%32)|J)&K
N=252645135
O=(L<<(uint(h)%32)|L)&N
P=858993459
Q=(O<<(uint(i)%32)|O)&P
R=1431655765
S=(int32(uint32(G)>>(uint(j)%32))|G)&H|(Q<<(uint(j)%32)|Q)&R
T=B<<(uint(I)%32)
U=(int32(uint32(T)>>(uint(o)%32))|T)& -16711936
V=(int32(uint32(U)>>(uint(h)%32))|U)&D
W=(int32(uint32(V)>>(uint(i)%32))|V)&F
X=(n&255|n<<(uint(o)%32))&K
Y=(X<<(uint(h)%32)|X)&N
Z=(Y<<(uint(i)%32)|Y)&P
aa=(int32(uint32(W)>>(uint(j)%32))|W)&H|(Z<<(uint(j)%32)|Z)&R
p=e+c
if uint32(g)<=7{goto i
}
*_i32(a,uint32(p))=aa
*_i32(a,uint32(p+4))=S
ah=8
ai=g-ah
t=c+ah
if uint32(l)<uint32(x){goto j
}
b:aj=e+t
u=ai
goto g
i:ab=g&3
ak=base.I64_extend_i32_u(aa)|base.I64_extend_i32_u(S)<<32
if uint32(c-f)<=4294967292{goto k
}
ad=p
am=ak
l:s=ad
w=am
ae=ab
m: *_u8(a,uint32(s))=uint8(w)
af=1
ag=ae-af
if ag!=0{s=s+af
w=int64(uint64(w)>>8)
ae=ag
goto m
}
goto a
k:ac=e+c
q=0
d=ak
n:k=q+ac
*_u8(a,uint32(k))=uint8(d)
ao=int64(uint64(d)>>8)
*_u8(a,uint32(k+1))=uint8(ao)
ap=int64(uint64(d)>>16)
*_u8(a,uint32(k+2))=uint8(ap)
aq=int64(uint64(d)>>24)
*_u8(a,uint32(k+3))=uint8(aq)
al=int64(uint64(d)>>32)
r=q+4
if g&4!=r{q=r
d=al
goto n
}
if ab==0{goto a
}
ad=r+ac
am=al
goto l
j:if t+(A-f)!=0{c=t
g=ai
l=l+1
goto h
}
goto b
goto b
}
func Fn21056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,y,b,k,z,q,o,c,A,h,j,B,C,r,s,p int32
var i,D,E,F,G,t,H,I,J,u,K,v,L,N,l,O int32
var n,P,Q,R,S,T,U,V,W,X,Y,d,e,g,Z,aa int32
var ab,ac,ad,ae,af,ag,w,ah,x int32
_,_=F,X
f=0
y=m.G0
b=y-1088
m.G0=b
k=Fn21049(m,f,l1,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if k<0{goto c
}
if l2!=0{goto f
}
q=24
g:o=k+q
c=Fn18826(m,o,9122138,1052)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+1084)=c
if c==0{goto c
}
h= -1
j=Fn18029(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if j==0{d=h
e=f
g=f
goto b
}
*_i64(a,uint32(c))=2964713758
C= *_i32(a,uint32(l1))
*_i32(a,uint32(c)+20)=k
if l2!=0{goto h
}
r=0
i: *_i32(a,uint32(c)+16)=r
*_i32(a,uint32(c)+12)=base.B2i32(l2!=0)
if C==6{goto j
}
s=2
k: *_i32(a,uint32(c)+8)=s
p=c+24
*_i32(a,uint32(b)+1084)=p
if l2!=0{goto l
}
X=Fn21049(m,b+1084,l1,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=o
e=c
g=f
b:Fn18030(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn18028(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if e==0{goto m
}
d:if d<0{goto c
}
ac=Fn17210(m,l0,e,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn18829(m,e,9122138,1140)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ac==d{x=d
goto n
}
Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9122138,1144,8429852)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
w=0
Fn17930(m,9,118,w,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:x= -1
n:m.G0=b+1088
return x
a:return 0
f:q=40
goto g
h:r=16
goto i
j:s=1
goto k
l:i=0
D=Fn19282(m,l4,p,16,i)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<=0{d=h
e=i
g=f
goto b
}
*_i32(a,uint32(b)+1084)=c+40
F=Fn21049(m,b+1084,l1,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
t=Fn18944(m,b+48,1024,1,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if t<=0{goto o
}
v=16
L=Fn21054(m,b+v,p,v,b+48,t,l4,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{d=h
e=i
g=f
goto b
}
l=Fn18049(m,l4,9389800,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if l==0{d=h
e=i
g=f
goto b
}
if l2==1{goto p
}
q:n=c+48
*_i32(a,uint32(b)+1084)=n
P=Fn18041(m,j,l,b+16,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P==0{goto e
}
Fn18832(m,b+16,20)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn18036(m,j,n,b+12,n,k-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto e
}
U= *_i32(a,uint32(b)+12)
V=Fn18039(m,j,n+U,b+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto r
}
e:d=h
e=i
g=l
goto b
o:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9122138,1091,9266101)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
u=0
Fn17930(m,9,104,u,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=h
e=i
g=f
goto b
p: *_i32(a,uint32(b)+28)=0
*_i64(a,uint32(b)+21)=0
goto q
r:d=o
e=c
g=l
goto b
m:Fn18829(m,c,9122138,1124)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto d
goto d
}
func Fn22003(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,K,k,B,e,g,d,h,l,n,L,N,C,D,O,v int32
var E,P,F,G,Q,R,S,o,p,i,j,H,I,q,r,s int32
var T,c,U,w,x,y,V,W,J,z,X,Y,Z,aa,A,ab int32
var ac,ad,ae,af,t,ag,ah,f,u int32
b=0
K=m.G0
k=K-16
m.G0=k
if l0==b{u=b
goto d
}
if l2==0{q=b
r=b
goto g
}
B= *_i32(a,uint32(l2))
if B==0{q=b
r=b
goto g
}
e=l2
g=b
d=B
h=b
l=b
n=b
k:L=int32(*_u8(a,uint32(d)))
if L!=112{goto e
}
N=int32(*_u8(a,uint32(d)+1))
switch N-114{case 0:goto l
default:o=g
p=h
i=l
j=n
case 3:goto m
}
f:H=e+20
I= *_i32(a,uint32(H))
if I!=0{e=H
g=o
d=I
h=p
l=i
n=j
goto k
}
q=i
r=j
g:if l1&3==0{u=b
goto d
}
s=0
T=m.G0
c=T-16
m.G0=c
*_i32(a,uint32(c)+12)=s
if l0==s{f=s
goto b
}
U= *_i32(a,uint32(l0)+144)
w= *_i32(a,uint32(U)+12)
x=w<<2
y=int32(uint32(x)>>1)
if q==0{A=w
goto h
}
if l1&1==0{A=w
goto h
}
*_i32(a,uint32(c)+8)=l0
V=Fn18914(m,q,c+8,x,c+12)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{f=s
goto b
}
J= *_i32(a,uint32(c)+12)
if x==J{goto n
}
if J!=y{goto c
}
*_i32(a,uint32(l0)+140)=1
Z= *_i32(a,uint32(l0)+144)
aa= *_i32(a,uint32(Z)+12)
A=aa
h: *_i32(a,uint32(c)+8)=l0+A<<1
if r==0{goto c
}
ab=Fn18914(m,r,c+8,y,c+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto c
}
ad= *_i32(a,uint32(c)+12)
if ad!=y{goto c
}
ae= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l0)+128)=ae
f=1
b:m.G0=c+16
u=f
d:m.G0=k+16
return u
e:o=g
p=h
i=l
j=n
goto f
i:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9109928,G,8672170)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(k))=d
Fn17930(m,57,252,9040380,k)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u=b
goto d
m:E=int32(*_u8(a,uint32(d)+2))
if E!=98{goto o
}
P=int32(*_u8(a,uint32(d)+3))
F=P
p:if F!=0{goto e
}
if h==0{o=g
p=e
i=l
j=e
goto f
}
G=59
goto i
l:C=int32(*_u8(a,uint32(d)+2))
if C!=105{goto q
}
D=int32(*_u8(a,uint32(d)+3))
if D!=118{goto r
}
O=int32(*_u8(a,uint32(d)+4))
v=O
j:if v!=0{goto e
}
if g==0{o=e
p=h
i=e
j=n
goto f
}
G=48
goto i
q:v=105-C
goto j
r:v=118-D
goto j
o:F=98-E
goto p
a:return 0
c:Fn18832(m,l0,128)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
t=0
*_i32(a,uint32(l0)+128)=t
ag= *_i32(a,uint32(l0)+140)
if ag==t{f=t
goto b
}
*_i32(a,uint32(l0)+140)=0
Fn18832(m,l0,128)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
f=t
goto b
n:z=1
*_i32(a,uint32(l0)+140)=z
X= *_i32(a,uint32(l0)+144)
Y= *_i32(a,uint32(X)+12)
*_i32(a,uint32(l0)+128)=l0+Y<<(uint(z)%32)
f=z
goto b
}
func Fn22701(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,b,l,K,L,N,u,n,v,O,w,x,o,P,Q,R int32
var S,p,T,y,q,z,U,A,B,f,c,V,W,X,Y,e int32
var Z,C,D,aa,ab,g,ac,ad,E,i,ae,r,j,af,ag,F int32
var ah,G,s,ai,aj,ak,al,t,am,an,H,ao,h,k,ap,aq int32
var I,ar,as,at,au,d int32
J=m.G0
b=J-32
m.G0=b
l=1
if l1==0{d=l
goto b
}
K= *_i32(a,uint32(l1))
if K==0{d=l
goto b
}
L=Fn20531(m,l0,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto k
}
if l1==0{goto f
}
u= *_i32(a,uint32(l1))
if u==0{goto f
}
n=l1
v=u
l:O=Fn37990(m,8541222,v)
a=m.M
if O==0{goto m
}
w=n+20
x= *_i32(a,uint32(w))
if x!=0{n=w
v=x
goto l
}
f:o=0
n:if o==0{goto g
}
P=Fn18900(m,o,l0+384)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto g
}
Fn17928(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17929(m,9135405,187,8568545)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
p=0
Fn17930(m,57,103,p,p)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=p
b:m.G0=b+32
return d
a:return 0
k:d=0
goto b
g:if l1==0{goto h
}
y= *_i32(a,uint32(l1))
if y==0{goto h
}
q=l1
z=y
o:U=Fn37990(m,8569919,z)
a=m.M
if U==0{goto p
}
A=q+20
B= *_i32(a,uint32(A))
if B!=0{q=A
z=B
goto o
}
h:f=0
q:if f==0{d=l
goto b
}
c=0
*_i32(a,uint32(b)+28)=c
V= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+24)=V
W= *_i32(a,uint32(f)+4)
if W!=5{k=c
goto c
}
X= *_i32(a,uint32(l0)+64)
if 16<uint32(X){k=c
goto c
}
Y= *_i32(a,uint32(f)+12)
e=Fn17122(m,0,b+24,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if e==0{k=c
goto c
}
C=b+28
D= *_i32(a,uint32(l0)+64)
aa= *_i32(a,uint32(e))
if aa!=16{j=c
goto d
}
ab= *_i32(a,uint32(e)+4)
if ab==0{j=c
goto d
}
g=Fn17040(m,24173660,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if g==0{j=c
goto d
}
ad= *_i32(a,uint32(g))
E= *_i32(a,uint32(g)+4)
i= *_i32(a,uint32(E))
if C!=0{goto r
}
s:if b==0{goto i
}
ae= *_i32(a,uint32(E)+8)
if D<i{goto t
}
r=i
u:if r==0{goto i
}
base.MemoryCopy(m,b,ae,r)
i:if i!= -1{G=g
s=i
goto v
}
j=g
d:Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9135474,141,8846569)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
F=0
Fn17930(m,13,109,F,F)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
G=j
s= -1
v:Fn17094(m,G,24173660)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+64)
if s!=aj{goto j
}
ak=Fn20546(m,l0,b,s)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak==0{goto j
}
t= *_i32(a,uint32(b)+28)
if t==58{h=128
goto e
}
if t!=160{goto w
}
h=40
e: *_i32(a,uint32(l0)+384)=h
if h!=0{goto x
}
j:k=e
c:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9135405,207,8568545)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
I=0
Fn17930(m,57,104,I,I)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17124(m,k)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=c
goto b
m:o=n
goto n
p:f=q
goto q
x:Fn17124(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0)+384)
*_i32(a,uint32(l0)+60)=int32(uint32(au)>>3)
d=1
goto b
r: *_i32(a,uint32(C))=ad
goto s
t:r=D
goto u
y:Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9135405,84,8541197)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
H=0
Fn17930(m,57,153,H,H)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
h=0
goto e
w:if t!=120{goto y
}
h=64
goto e
}
func Fn23544(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,c,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah int32
_,_,_,_,_,_=s,u,J,L,ab,ad
d=m.G0
e=m.G4
if d-e<65536{goto k
}
f=m.G0
m.G0=f-32
b= *_i32(a,uint32(l1)+24)
if b==0{goto b
}
if l0==0{goto e
}
g= *_i32(a,uint32(l0)+356)
if uint32(g)<=uint32(b){goto f
}
h= *_i32(a,uint32(l0)+348)
if uint32(h)<=uint32(b){goto l
}
j= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(j){goto f
}
k= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=k
*_i32(a,uint32(l0)+336)=b
b:c= *_i32(a,uint32(l1)+36)
if c!=0{goto m
}
n:if l0==0{goto g
}
c:Q= *_i32(a,uint32(l0)+356)
if uint32(Q)<=uint32(l1){goto h
}
R= *_i32(a,uint32(l0)+348)
if uint32(R)<=uint32(l1){goto o
}
T= *_i32(a,uint32(l0)+352)
if uint32(l1)<uint32(T){goto h
}
U= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l1))=U
*_i32(a,uint32(l0)+336)=l1
d:ah=m.G0
m.G0=ah+32
return
k:base.Wasm_trap_unreachable()
for{}
e:o= *(*int32)(unsafe.Add(a,_consts[94]))
if o!=0{goto p
}
q:w= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[w].(func(*base.Module,int32))(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
f:l= *_i32(a,uint32(l0)+528)
if l==0{goto e
}
Fn22852(m,l0,b)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
goto b
l:i= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=i
*_i32(a,uint32(l0)+344)=b
goto b
a:return
p:p= *(*int32)(unsafe.Add(a,_consts[95]))
q=m.T0[p].(func(*base.Module,int32)int32)(m,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=28166848
t= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=t-q
u=28166884
v= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=v-1
goto q
g:X= *(*int32)(unsafe.Add(a,_consts[94]))
if X!=0{goto r
}
s:af= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[af].(func(*base.Module,int32))(m,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
m:if l0==0{goto i
}
y= *_i32(a,uint32(l0)+356)
if uint32(y)<=uint32(c){goto j
}
z= *_i32(a,uint32(l0)+348)
if uint32(z)<=uint32(c){goto t
}
B= *_i32(a,uint32(l0)+352)
if uint32(c)<uint32(B){goto j
}
C= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(c))=C
*_i32(a,uint32(l0)+336)=c
goto c
i:F= *(*int32)(unsafe.Add(a,_consts[94]))
if F!=0{goto u
}
v:O= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[O].(func(*base.Module,int32))(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto n
j:D= *_i32(a,uint32(l0)+528)
if D==0{goto i
}
Fn22852(m,l0,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto c
t:A= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(c))=A
*_i32(a,uint32(l0)+344)=c
goto c
u:G= *(*int32)(unsafe.Add(a,_consts[95]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=28166848
K= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=K-H
L=28166884
N= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=N-1
goto v
h:V= *_i32(a,uint32(l0)+528)
if V==0{goto g
}
Fn22852(m,l0,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto d
o:S= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(l1))=S
*_i32(a,uint32(l0)+344)=l1
goto d
r:Y= *(*int32)(unsafe.Add(a,_consts[95]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=28166848
ac= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=ac-Z
ad=28166884
ae= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=ae-1
goto s
}
func Fn23647(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,r,d,s,H,I,J,K,t,j,L,e,N,O,c,P int32
var g,k,Q,R,S,h,T,u,U,v,w,V,W,x,l,X int32
var Y,Z,y,z,A,aa,ab,ac,ad,ae,af,B,ag,f,ah,ai int32
var aj,n,ak,al,am,an,o,p,i,ao,C,D,ap,E,aq,ar int32
var F,q int32
var G int64
b= *_i32(a,uint32(l0)+76)
if 0<=l2{goto b
}
if b==0{goto b
}
r= *_i32(a,uint32(b))
if r<=0{goto b
}
d=b+20
s=r+1
e:H=int32(*_u8(a,uint32(d-3)))
if H&8!=0{goto f
}
g:t=s-1
if 2<=t{d=d+16
s=t
goto e
}
b:if l1==0{goto h
}
j=0
L= *_i32(a,uint32(l0))
e=Fn23499(m,L,l1,j,j)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if e==0{f=j
goto c
}
O=int32(*_u8(a,uint32(e)+4))
if O&8==0{goto i
}
c= *_i32(a,uint32(l0)+8)
P= *_i32(a,uint32(c)+112)
g= *_i32(a,uint32(c)+108)
if P<=g{goto j
}
*_i32(a,uint32(c)+108)=g+1
S= *_i32(a,uint32(c)+104)
h=S+g*20
G=0
*_i64(a,uint32(h)+1)=G
T=15
*_u8(a,uint32(h))=uint8(T)
*_i64(a,uint32(h)+9)=G
*_i32(a,uint32(h)+16)=0
u=g
k:U=int32(*_u16(a,uint32(l0)+27))
v=U& -129
*_u16(a,uint32(l0)+27)=uint16(v)
w= *_i32(a,uint32(l0))
V=int32(*_u8(a,uint32(w)+87))
if V!=0{goto l
}
if l2<0{goto m
}
l=l2
n:Fn23480(m,l0,e,l)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0))
Z=int32(*_u16(a,uint32(l0)+27))
y=l
z=Y
A=Z
o:aa=A|128
*_u16(a,uint32(l0)+27)=uint16(aa)
Fn22853(m,z,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(c)+108)
ad= *_i32(a,uint32(c))
ae=int32(*_u8(a,uint32(ad)+87))
if ae!=0{goto p
}
af= *_i32(a,uint32(c)+104)
B=af+u*20
q: *_i32(a,uint32(B)+8)=ac
return y
c:if b==0{goto r
}
n= *_i32(a,uint32(b))
ak= *_i32(a,uint32(b)+4)
if n<ak{goto s
}
al= *_i32(a,uint32(l0))
am=Fn23509(m,al,b,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
o=am
t:if o!=0{i=o
goto d
}
*_i32(a,uint32(l0)+76)=0
return l2
u:ag= *_i32(a,uint32(d))
return ag
f:I= *_i32(a,uint32(d-12))
J=Fn23652(m,0,I,l1,-1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{goto u
}
goto g
a:return 0
h:f=0
goto c
i:f=e
goto c
j:k=0
Q=Fn23055(m,c,15,k,k,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u=Q
goto k
l:y=l2
z=w
A=v
goto o
m:W= *_i32(a,uint32(l0)+48)
x=W+1
*_i32(a,uint32(l0)+48)=x
l=x
goto n
p:B=28167352
goto q
d:ao= *_i32(a,uint32(i))
C=i+ao<<4
D=C+1
ap=int32(*_u16(a,uint32(D)))
E=8
aq=ap&65527|int32(uint32(l2)>>28)&E
*_u16(a,uint32(D))=uint16(aq)
if l2<0{goto v
}
q=l2
w: *_i32(a,uint32(C-E)+12)=q
*_i32(a,uint32(l0)+76)=i
return q
s: *_i32(a,uint32(b))=n+1
p=b+n<<4
*_i32(a,uint32(p+20))=0
*_i64(a,uint32(p+12))=0
*_i32(a,uint32(p+8))=f
i=b
goto d
r:ah= *_i32(a,uint32(l0))
ai=Fn23443(m,ah,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
o=ai
goto t
v:ar= *_i32(a,uint32(l0)+48)
F=ar+1
*_i32(a,uint32(l0)+48)=F
q=F
goto w
}
func Fn23901(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var f,a,I,J,K,L,N,n,O,o,p,P,q,r,Q,s int32
var i,t,j,u,v,w,x,R,y,S,T,k,l,g,z,A int32
var c,B,U,d,V,C,W,X,Y,Z,D,h,E,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,aj,ak,F,al int32
var G,e,H int64
f=m.G0
a=f+ -64
m.G0=a
I=Fn23898(m,l0,l1,l2,f+-48)
b=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto b
}
K=int32(*(*uint8)(unsafe.Add(b,uint32(a)+57)))
if K!=0{goto c
}
N=int32(*(*uint8)(unsafe.Add(b,uint32(a)+56)))
if N==0{goto d
}
G= *(*int64)(unsafe.Add(b,uint32(a)+16))
if 464269060800000<=uint64(G){goto e
}
H=base.I64_div_u_s(G+43200000,int64(86400000))
p=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(H),float64(32044.75)),float64(36524.25)))
P=base.I32_div_s(p+48,int32(-4))
q=base.I32_wrap_i64(H)+p+P+1498
r=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(q),float64(-122.1)),float64(365.25)))
Q=base.I32_div_u_s(r&32767*36525,int32(100))
s=q-Q
i=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(s),float64(30.6001)))
if i<14{goto f
}
t= -13
g:j=t+i
*(*int32)(unsafe.Add(b,uint32(a)+28))=j
*(*int32)(unsafe.Add(b,uint32(a)+32))=s-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(i),float64(30.6001)))
if 2<j{goto h
}
u= -4715
i:v=j
w=u+r
x=f+ -40
j: *(*int32)(unsafe.Add(b,uint32(x)))=w
R=1
*(*uint8)(unsafe.Add(b,uint32(a)+57))=uint8(R)
y=v
k:S= *(*int32)(unsafe.Add(b,uint32(a)+32))
T= *(*int32)(unsafe.Add(b,uint32(a)+24))
k=y
l=S
g=T
l:z=0
*(*uint8)(unsafe.Add(b,uint32(a)+11))=uint8(z)
A=45
*(*uint8)(unsafe.Add(b,uint32(a)+8))=uint8(A)
*(*uint8)(unsafe.Add(b,uint32(a)+5))=uint8(A)
c=10
B=base.I32_div_s(l,c)
U=base.I32_rem_s(B,c)
d=48
V=U+d
*(*uint8)(unsafe.Add(b,uint32(a)+9))=uint8(V)
C=base.I32_div_s(k,c)
W=base.I32_rem_s(C,c)
X=W+d
*(*uint8)(unsafe.Add(b,uint32(a)+6))=uint8(X)
Y=l-B*c+d
*(*uint8)(unsafe.Add(b,uint32(a)+10))=uint8(Y)
Z=k-C*c+d
*(*uint8)(unsafe.Add(b,uint32(a)+7))=uint8(Z)
D=g>>31
h=g^D-D
E=base.I32_div_u_s(h,c)
aa=base.I32_rem_u_s(E,c)
ab=aa|d
*(*uint8)(unsafe.Add(b,uint32(a)+3))=uint8(ab)
ac=base.I32_div_u_s(h,int32(100))
ad=base.I32_rem_u_s(ac,c)
ae=ad|d
*(*uint8)(unsafe.Add(b,uint32(a)+2))=uint8(ae)
af=base.I32_div_u_s(h,int32(1000))
ag=base.I32_rem_u_s(af,c)
ah=ag|d
*(*uint8)(unsafe.Add(b,uint32(a)+1))=uint8(ah)
ai=h-E*c|d
*(*uint8)(unsafe.Add(b,uint32(a)+4))=uint8(ai)
if g<z{goto m
}
F=1
Fn22991(m,l0,a|F,10,F,-1)
b=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=a- -64
return
a:return
c:L= *(*int32)(unsafe.Add(b,uint32(a)+28))
y=L
goto k
d: *(*int64)(unsafe.Add(b,uint32(a)+24))=4294969296
n=1
v=n
w=n
x=f+ -32
goto j
e:e=0
*(*int64)(unsafe.Add(b,uint32(a)+56))=e
*(*int64)(unsafe.Add(b,uint32(a)+48))=e
*(*int64)(unsafe.Add(b,uint32(a)+40))=e
*(*int64)(unsafe.Add(b,uint32(a)+32))=e
*(*int64)(unsafe.Add(b,uint32(a)+24))=e
*(*int64)(unsafe.Add(b,uint32(a)+16))=e
O=2
*(*uint8)(unsafe.Add(b,uint32(a)+60))=uint8(O)
o=0
k=o
l=0
g=o
goto l
f:t= -1
goto g
h:u= -4716
goto i
m:aj=45
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(aj)
Fn22991(m,l0,a,11,1,-1)
b=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
goto b
}
func Fn23993(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,G,b,c,H,I,J,K,L,N,s,O,t,P,Q,u int32
var e,R,S,v,T,f,w,x,g,y,h,i,U,k,V,z int32
var W,A,X,l,B,C,n,o,D,Y,E,F,j,p,Z,aa int32
var ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq int32
var ar,as,q int32
var r int64
_,_,_,_=ad,af,an,ap
d=0
G=m.G0
b=G-32
m.G0=b
*_i32(a,uint32(b)+24)=d
r=0
*_i64(a,uint32(b)+16)=r
*_i64(a,uint32(b)+8)=r
*_i64(a,uint32(b))=r
if l1==d{goto c
}
c= *_i32(a,uint32(l0))
if c==0{goto c
}
H= *_i32(a,uint32(l1)+16)
I= *_i32(a,uint32(c)+16)
J= *_i32(a,uint32(c)+8)
K= *_i32(a,uint32(l1)+8)
L=Fn24066(m,b,2,J,K,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c)+8)=L
*_i32(a,uint32(l1)+8)=0
s= *_i32(a,uint32(b)+8)
if s!=0{j=s
goto b
}
O= *_i32(a,uint32(c)+20)
t=7
P=Fn22857(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{j=t
goto b
}
u=H+I
e=Fn22861(m,O,base.I64_extend_i32_u(u<<2))
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if e==0{j=t
goto b
}
S= *_i32(a,uint32(c)+16)
v=S<<2
if v!=0{goto f
}
g:f= *_i32(a,uint32(l1)+16)
if f<=0{goto d
}
w=f&3
x= *_i32(a,uint32(l1)+20)
if 4<=uint32(f){goto h
}
B=d
i:C=B<<2
n=C+e
o=x+C
D=w
j:Y= *_i32(a,uint32(o))
*_i32(a,uint32(n))=Y
E=4
F=D-1
if F!=0{n=n+E
o=o+E
D=F
goto j
}
d: *_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+16)=u
j=0
b:p= *_i32(a,uint32(l1)+20)
if p!=0{goto k
}
l:aj= *(*int32)(unsafe.Add(a,_consts[94]))
if aj!=0{goto m
}
n:ar= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[ar].(func(*base.Module,int32))(m,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
q=j
e:m.G0=b+32
return q
c:if l1==0{q=d
goto e
}
*_i32(a,uint32(l0))=l1
q=d
goto e
a:return 0
f:T= *_i32(a,uint32(l1)+16)
base.MemoryCopy(m,e+T<<2,e,v)
goto g
h:g=0
y=d
o:h=g+e
i=g+x
U= *_i32(a,uint32(i))
*_i32(a,uint32(h))=U
k=4
V= *_i32(a,uint32(i+k))
*_i32(a,uint32(h+k))=V
z=8
W= *_i32(a,uint32(i+z))
*_i32(a,uint32(h+z))=W
A=12
X= *_i32(a,uint32(i+A))
*_i32(a,uint32(h+A))=X
l=y+k
if f&2147483644!=l{g=g+16
y=l
goto o
}
if w==0{goto d
}
B=l
goto i
k:Z= *(*int32)(unsafe.Add(a,_consts[94]))
if Z!=0{goto p
}
q:ah= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[ah].(func(*base.Module,int32))(m,p)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto l
p:aa= *(*int32)(unsafe.Add(a,_consts[95]))
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=28166848
ae= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=ae-ab
af=28166884
ag= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=ag-1
goto q
m:ak= *(*int32)(unsafe.Add(a,_consts[95]))
al=m.T0[ak].(func(*base.Module,int32)int32)(m,l1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=28166848
ao= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=ao-al
ap=28166884
aq= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=aq-1
goto n
}
func Fn24197(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,Y,s,t,e,i,Z,u,v,w,o,f,p,x,y,z int32
var A,B,j,aa,C,D,g,E,F,h,G,ab,H,I,k,l int32
var ac,J,K,L,N,d,n,O,P,Q,R,S,T,U,q,V int32
var ad,W,r,X,a int32
c=0
if l1<=c{goto h
}
Y=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
s=Y-97
if int32(1)<<(uint(s)%32)&1065233!=0{goto i
}
t=0
j:if t!=0{o=c
goto b
}
e=1
if l1==e{f=e
p=e
goto d
}
i=e
k:Z=int32(*(*uint8)(unsafe.Add(b,uint32(l0+i))))
u=Z-97
if int32(1)<<(uint(u)%32)&17842449!=0{goto l
}
v=0
m:if v!=0{o=i
goto b
}
w=i+1
if l1!=w{i=w
goto k
}
f=l1
p=e
d:x=f+1
if l1<=x{a=c
goto a
}
y=int32(*(*uint8)(unsafe.Add(b,uint32(l0+x))))
z=y-97
if int32(1)<<(uint(z)%32)&1065233!=0{goto n
}
A=0
o:if A==0{goto p
}
q:B=f+2
if B==l1{a=c
goto a
}
j=B
r:aa=int32(*(*uint8)(unsafe.Add(b,uint32(l0+j))))
C=aa-97
if 20<uint32(C){goto e
}
if int32(1)<<(uint(C)%32)&1065233==0{goto e
}
D=j+1
if l1!=D{j=D
goto r
}
a=c
a:return a
b:f=o
p=0
goto d
h:o=c
goto b
i:t=base.B2i32(uint32(s)<=20)
goto j
l:v=base.B2i32(uint32(u)<=24)
goto m
f:E=g+2
F=l0+E
h=l1-E
if h<=0{goto s
}
G=0
ab=int32(*(*uint8)(unsafe.Add(b,uint32(F))))
H=ab-97
if int32(1)<<(uint(H)%32)&17842449!=0{goto t
}
I=G
u:if I==0{goto v
}
N=G
w:d=N
n=0
c:O=d+1
if h<=O{a=1
goto a
}
P=int32(*(*uint8)(unsafe.Add(b,uint32(F+O))))
Q=P-97
if int32(1)<<(uint(Q)%32)&1065233!=0{goto x
}
R=0
y:if R==0{goto z
}
g:if d+2==h{a=1
goto a
}
T=d+g+4
U=T-l1
q=l0+T
A:V=0
ad=int32(*(*uint8)(unsafe.Add(b,uint32(q))))
W=ad-97
if 20<uint32(W){a=V
goto a
}
if int32(1)<<(uint(W)%32)&1065233==0{a=V
goto a
}
r=1
X=U+r
if X!=0{U=X
q=q+r
goto A
}
a=r
goto a
n:A=base.B2i32(uint32(z)<=20)
goto o
p:if p^1|base.B2i32(y!=121)!=0{g=f
goto f
}
goto q
B:g=j-1
goto f
e:goto B
s:d=0
n=1
goto c
t:I=base.B2i32(uint32(H)<=24)
goto u
v:k=1
if h==k{d=k
n=k
goto c
}
l=3
C:ac=int32(*(*uint8)(unsafe.Add(b,uint32(l+(l0+g)))))
J=ac-97
if int32(1)<<(uint(J)%32)&17842449!=0{goto D
}
K=0
E:if K!=0{goto F
}
L=l+1
if l1-g!=L{l=L
goto C
}
d=h
n=k
goto c
F:N=l-2
goto w
D:K=base.B2i32(uint32(J)<=24)
goto E
x:R=base.B2i32(uint32(Q)<=20)
goto y
z:S=0
if base.B2i32(n==S)|base.B2i32(P!=121)!=0{a=S
goto a
}
goto g
goto g
}
func Fn24226(m*base.Module,l0 int32){a:=m.M
var v,w,x,c,k,l,e,n,o,y,d,p,z,A,B,C int32
var D,E,F,G,H,I,J,K,L,f,q,r,g,N,O,P int32
var Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,h,am,an,ao,ap,aq,ar,as,at,au int32
var av,b,s,i,aw,t,ax,j,ay,az,aA,aB,aC,aD int32
var aE,u int64
_,_,_,_,_,_,_,_,_,_,_,_=F,H,R,T,Y,ab,ae,ah,ak,aq,as,aB
v=m.G0
w=m.G4
if v-w<65536{goto d
}
x=m.G0
m.G0=x-32
c= *_i32(a,uint32(l0))
k= *_i32(a,uint32(l0)+16)
if k!=0{goto e
}
f:X= *_i32(a,uint32(l0)+64)
Y=Fn24232(m,c,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(l0)+68)
ab=Fn24232(m,c,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+72)
ae=Fn24232(m,c,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+76)
ah=Fn24232(m,c,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+80)
ak=Fn24232(m,c,aj)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
h= *_i32(a,uint32(l0)+32)
if h!=0{goto g
}
h:b= *_i32(a,uint32(l0)+36)
s=0
base.MemoryFill(m,l0,s,int32(256))
*_i32(a,uint32(l0)+36)=b
*_i32(a,uint32(l0))=c
if b==s{goto b
}
i= *_i32(a,uint32(b))
aE= *_i64(a,uint32(b)+136)
if 0<aE{goto i
}
j:t=Fn22911(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
j=0
*_i32(a,uint32(b)+36)=j
ay=1
*_u8(a,uint32(b)+151)=uint8(ay)
u=0
*_i64(a,uint32(b)+40)=u
az=65282
*_u16(a,uint32(b)+148)=uint16(az)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=u
*_i32(a,uint32(b)+48)=j
if t==j{goto k
}
c:aB=Fn22912(m,i,t)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:aD=m.G0
m.G0=aD+32
return
d:base.Wasm_trap_unreachable()
for{}
e:l= *_i32(a,uint32(l0)+12)
if 0<l{goto l
}
g=k
m:N= *(*int32)(unsafe.Add(a,_consts[94]))
if N!=0{goto n
}
o:V= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[V].(func(*base.Module,int32))(m,g)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
p: *_i32(a,uint32(l0)+16)=0
goto f
l:e=16
n=l
o=0
q:y= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(y+e))
if d!=0{goto r
}
f=n
s:q=o+1
if q<f{e=e+24
n=f
o=q
goto q
}
r= *_i32(a,uint32(l0)+16)
if r==0{goto p
}
g=r
goto m
r:p= *_i32(a,uint32(d)+16)
if p!=0{goto t
}
u:B= *(*int32)(unsafe.Add(a,_consts[94]))
if B!=0{goto v
}
w:J= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[J].(func(*base.Module,int32))(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+12)
f=L
goto s
t:z= *_i32(a,uint32(d)+12)
m.T0[p].(func(*base.Module,int32))(m,z)
a=m.M
A=m.ExcPending
if A==0{goto u
}
a:return
v:C= *(*int32)(unsafe.Add(a,_consts[95]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=I-1
goto w
n:O= *(*int32)(unsafe.Add(a,_consts[95]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=28166848
S= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=S-P
T=28166884
U= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=U-1
goto o
g:am= *(*int32)(unsafe.Add(a,_consts[94]))
if am!=0{goto x
}
y:au= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[au].(func(*base.Module,int32))(m,h)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto h
x:an= *(*int32)(unsafe.Add(a,_consts[95]))
ao=m.T0[an].(func(*base.Module,int32)int32)(m,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=28166848
ar= *(*int32)(unsafe.Add(a,_consts[96]))
*(*int32)(unsafe.Add(a,_consts[96]))=ar-ao
as=28166884
at= *(*int32)(unsafe.Add(a,_consts[97]))
*(*int32)(unsafe.Add(a,_consts[97]))=at-1
goto y
i:Fn22910(m,i,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto j
k:aA=int32(*_u8(a,uint32(i)+87))
if aA==0{goto b
}
goto c
goto c
}
func Fn24773(m*base.Module,l0 int32,l1 int32){a:=m.M
var ao,ap,aq,ar,as,at,q,au,g,av,aw,ax,ay,az,O,P int32
var Q,aA,aB,aC,R,S,T,aD,aE,U,aF,V,W,X,aG,aH int32
var Y,aI,x,y,Z,aJ,z,A,aa,B,c,aK,aL,aM,aN,aO int32
var aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,r,ab,ac,ad,ae,af int32
var aZ,ag,ah,h,a0,i,a1,C,d,D,j,a2,a3,s,a4,k int32
var a5,a6,t,a7,b,a8,a9,ba,bb,E,F,bc,G,H,bd,be int32
var p,e,I,J,l,bf,bg,u,bh,n,bi,bj,v,bk,o,bl int32
var bm,bn,bo,K,bp,w,bq,br,bs,bt,bu,bv,ai,bw,bx,by int32
var bz,bA int32
var bB,bC,aj,bD,bE,L,bF,bG,N,bH,bI,ak,al,f,am,bJ int64
var bK,bL,bM,an,bN,bO,bP int64
_=ay
ao=m.G0
ap=m.G4
if ao-ap<65536{goto o
}
aq=m.G0
m.G0=aq-32
if uint32(l1)<=9{goto p
}
q:q=l0+1096
au=m.G0
g=au-32
m.G0=g
av=Fn37733(m,26781864,g+16)
a=m.M
if av==0{goto r
}
ay=Fn37732(m,g)
a=m.M
bC= *_i64(a,uint32(g))
az= *_i32(a,uint32(g)+8)
aj=bC
O=az
s: *_i32(a,uint32(q)+8)=O
*_i64(a,uint32(q))=aj
m.G0=g+32
P=l0+1112
bD= *_i64(a,uint32(q))
bE= *_i64(a,uint32(P))
L=bD-bE
if 9223372036853<L{goto t
}
if L< -9223372036853{goto u
}
bF=int64(*_i32(a,uint32(q)+8))
bG=int64(*_i32(a,uint32(P)+8))
N=bF+L*1000000-bG
k: *_i64(a,uint32(l0)+1400)=N
if l0==0{goto d
}
if 12<uint32(l1){goto d
}
Q= *_i32(a,uint32(l0)+20)
if Q==0{goto d
}
aA= *_i32(a,uint32(Q)+280)
if aA==0{goto d
}
Fn24785(m,l0,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
d:aC= *_i32(a,uint32(l0)+20)
R=aC+36
S= *_i32(a,uint32(l0)+4)
T=int32(uint32(S)>>6)
aD= *_i32(a,uint32(R)+4)
if uint32(T)<uint32(aD){goto v
}
w:aF= *_i32(a,uint32(l0)+20)
V=aF+60
W= *_i32(a,uint32(l0)+4)
X=int32(uint32(W)>>6)
aG= *_i32(a,uint32(V)+4)
if uint32(X)<uint32(aG){goto x
}
y:aI= *_i32(a,uint32(l0)+20)
x=aI+36
y= *_i32(a,uint32(x)+8)
Z= *_i32(a,uint32(x)+4)
if uint32(Z)<=uint32(y){B=1
goto l
}
aJ= *_i32(a,uint32(x))
z=aJ+y<<3
A=y^ -1+Z
z:ak= *_i64(a,uint32(z))
al=0
aa=base.B2i32(ak==al)
if ak!=al{B=aa
goto l
}
if A!=0{z=z+8
A=A-1
goto z
}
B=aa
l:if B!=0{goto A
}
B:r= *_i32(a,uint32(l0)+16)
if r==0{goto e
}
ab= *_i32(a,uint32(r)+444)
if ab==0{goto e
}
ac=ab-1
*_i32(a,uint32(r)+444)=ac
if ac!=0{goto e
}
*_i32(a,uint32(r)+8)=0
e:ad=0
*_i32(a,uint32(l0)+16)=ad
ae= *_i32(a,uint32(l0)+20)
if ae==ad{goto a
}
af=ae+208
aZ=int32(*_u8(a,uint32(l0)+1796))
ag=aZ&1
if ag!=0{goto C
}
D:if ag==0{goto a
}
bs=12
*_u8(a,uint32(l0)+1908)=uint8(bs)
bt=int32(*_u8(a,uint32(l0)+1796))
bu=bt&254
*_u8(a,uint32(l0)+1796)=uint8(bu)
bP= *_i64(a,uint32(l0)+80)
if bP<0{goto a
}
bv=int32(*_u8(a,uint32(l0)+1075))
if bv&64==0{goto a
}
ai= *_i32(a,uint32(l0)+2064)
if ai!=0{goto E
}
by= *(*int32)(unsafe.Add(a,_consts[99]))
if by<=0{goto a
}
F:Fn24494(m,l0,9053228,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
a:bA=m.G0
m.G0=bA+32
return
o:base.Wasm_trap_unreachable()
for{}
p:Fn24812(m,l0,7)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
Fn24812(m,l0,9)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
Fn24812(m,l0,8)
a=m.M
at=m.ExcPending
if at==0{goto q
}
b:return
r:bB= *_i64(a,uint32(g)+16)
aw= *_i32(a,uint32(g)+24)
ax=base.I32_div_s(aw,int32(1000))
aj=bB
O=ax
goto s
t:N=9223372036854775807
goto k
u:N=int64(-9223372036854775807-1)
goto k
v:aE= *_i32(a,uint32(R))
U=aE+T<<3
bH= *_i64(a,uint32(U))
*_i64(a,uint32(U))=bH&base.I64_rotl(int64(-2),base.I64_extend_i32_u(S))
goto w
x:aH= *_i32(a,uint32(V))
Y=aH+X<<3
bI= *_i64(a,uint32(Y))
*_i64(a,uint32(Y))=bI&base.I64_rotl(int64(-2),base.I64_extend_i32_u(W))
goto y
A:c= *_i32(a,uint32(l0)+20)
aK= *_i32(a,uint32(c)+232)
aL= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aL].(func(*base.Module,int32))(m,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto b
}
*_i64(a,uint32(c)+232)=0
aN=int32(*_u16(a,uint32(c)+488))
aO=aN&65503
*_u16(a,uint32(c)+488)=uint16(aO)
aP= *_i32(a,uint32(c)+240)
aQ= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aQ].(func(*base.Module,int32))(m,aP)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
*_i64(a,uint32(c)+240)=0
aS=int32(*_u16(a,uint32(c)+488))
aT=aS&65471
*_u16(a,uint32(c)+488)=uint16(aT)
aU= *_i32(a,uint32(c)+248)
aV= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[aV].(func(*base.Module,int32))(m,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
*_i64(a,uint32(c)+248)=0
aX=int32(*_u16(a,uint32(c)+488))
aY=aX&65407
*_u16(a,uint32(c)+488)=uint16(aY)
goto B
C:ah= *_i32(a,uint32(af))
h=l0+1768
a0=m.G0
i=a0-32
m.G0=i
if ah==0{goto c
}
a1=int32(*_u8(a,uint32(h)+28))
if a1&1==0{goto c
}
f= *_i64(a,uint32(h)+16)
*_i64(a,uint32(i))=0
C=i
d=ah
D=i
m:am= *_i64(a,uint32(d)+16)
if f<am{goto G
}
if f<=am{goto f
}
k= *_i32(a,uint32(d)+4)
if k==0{goto f
}
bK= *_i64(a,uint32(k)+16)
if f<=bK{goto H
}
a5= *_i32(a,uint32(k))
*_i32(a,uint32(d)+4)=a5
*_i32(a,uint32(k))=d
a6= *_i32(a,uint32(k)+4)
if a6==0{b=k
goto g
}
t=k
I: *_i32(a,uint32(C)+4)=t
a7= *_i32(a,uint32(t+4))
C=t
d=a7
goto m
c:m.G0=i+32
goto D
g:a8= *_i32(a,uint32(b))
*_i32(a,uint32(C)+4)=a8
a9= *_i32(a,uint32(b)+4)
*_i32(a,uint32(D))=a9
ba= *_i32(a,uint32(i)+4)
*_i32(a,uint32(b))=ba
bb= *_i32(a,uint32(i))
*_i32(a,uint32(b)+4)=bb
bL= *_i64(a,uint32(b)+16)
if bL!=f{goto c
}
if b!=h{goto J
}
G= *_i32(a,uint32(b)+8)
if G!=0{goto K
}
H= *_i32(a,uint32(b))
if H==0{goto L
}
if H!=0{goto M
}
K=0
N:bp= *_i32(a,uint32(b)+4)
*_i32(a,uint32(K)+4)=bp
w=K
h:bq=int32(*_u8(a,uint32(h)+28))
br=bq&254
*_u8(a,uint32(h)+28)=uint8(br)
*_i32(a,uint32(af))=w
goto c
O:b=d
goto g
f:goto O
G:j= *_i32(a,uint32(d))
if j==0{goto f
}
bJ= *_i64(a,uint32(j)+16)
if bJ<=f{goto P
}
a2= *_i32(a,uint32(j)+4)
*_i32(a,uint32(d))=a2
*_i32(a,uint32(j)+4)=d
a3= *_i32(a,uint32(j))
if a3==0{b=j
goto g
}
s=j
Q: *_i32(a,uint32(D))=s
a4= *_i32(a,uint32(s))
d=a4
D=s
goto m
P:s=d
goto Q
H:t=d
goto I
J:E=b
R:F= *_i32(a,uint32(E)+8)
if F==0{goto c
}
if F!=h{E=F
goto R
}
bc= *_i32(a,uint32(h)+8)
*_i32(a,uint32(E)+8)=bc
*_i32(a,uint32(h)+8)=0
w=b
goto h
K: *_i32(a,uint32(b)+8)=0
bM= *_i64(a,uint32(b))
*_i64(a,uint32(G))=bM
w=G
goto h
L:bd= *_i32(a,uint32(b)+4)
w=bd
goto h
M:be=m.G0
p=be-32
*_i64(a,uint32(p))=0
e=H
I=p
J=p
n:an= *_i64(a,uint32(e)+16)
if f<an{goto S
}
if f<=an{goto i
}
n= *_i32(a,uint32(e)+4)
if n==0{goto i
}
bO= *_i64(a,uint32(n)+16)
if f<=bO{goto T
}
bi= *_i32(a,uint32(n))
*_i32(a,uint32(e)+4)=bi
*_i32(a,uint32(n))=e
bj= *_i32(a,uint32(n)+4)
if bj==0{o=n
goto j
}
v=n
U: *_i32(a,uint32(I)+4)=v
bk= *_i32(a,uint32(v+4))
e=bk
I=v
goto n
j:bl= *_i32(a,uint32(o))
*_i32(a,uint32(I)+4)=bl
bm= *_i32(a,uint32(o)+4)
*_i32(a,uint32(J))=bm
bn= *_i32(a,uint32(p)+4)
*_i32(a,uint32(o))=bn
bo= *_i32(a,uint32(p))
*_i32(a,uint32(o)+4)=bo
K=o
goto N
V:o=e
goto j
i:goto V
S:l= *_i32(a,uint32(e))
if l==0{goto i
}
bN= *_i64(a,uint32(l)+16)
if bN<=f{goto W
}
bf= *_i32(a,uint32(l)+4)
*_i32(a,uint32(e))=bf
*_i32(a,uint32(l)+4)=e
bg= *_i32(a,uint32(l))
if bg==0{o=l
goto j
}
u=l
X: *_i32(a,uint32(J))=u
bh= *_i32(a,uint32(u))
e=bh
J=u
goto n
W:u=e
goto X
T:v=e
goto U
E:bw= *_i32(a,uint32(ai)+4)
if bw<=0{goto a
}
bx= *(*int32)(unsafe.Add(a,_consts[99]))
if 0<bx{goto F
}
goto a
goto a
}
func Fn24849(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,b,p,q,c,N,O,r,P,Q,R,S,h,s,f,i int32
var t,T,U,V,W,X,Y,u,Z,aa,ab,v,w,ac,ad,ae int32
var af,ag,ah,x,ai,y,aj,z,A,ak,B,al,C,D,am,j int32
var E,an,d,ao,ap,aq,F,ar,as,at,au,av,aw,e int32
var G,H,ax,ay,k,l,n,o,I,g,J,K int64
L=m.G0
b=L-32
m.G0=b
p= *_i32(a,uint32(l0)+16)
q= *_i32(a,uint32(p)+216)
c=Fn25192(m,p,8746198)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=int32(*_u8(a,uint32(l0)+1075))
if O&64==0{goto c
}
r= *_i32(a,uint32(l0)+2064)
if r!=0{goto g
}
R= *(*int32)(unsafe.Add(a,_consts[101]))
if R<=0{goto c
}
h:Fn24498(m,l0,8471642,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:h=0
*_i32(a,uint32(l2))=h
*_i32(a,uint32(l1))=h
if c==h{goto i
}
s=c+48
f=0
j:G= *_i64(a,uint32(l0)+976)
if G==0{goto k
}
H=G
l:i=l0+1096
Fn25425(m,i)
a=m.M
t=c+16
ax= *_i64(a,uint32(i))
ay= *_i64(a,uint32(t))
k=ax-ay
if 9223372036854774<k{goto m
}
if k< -9223372036854774{goto n
}
T= *_i32(a,uint32(i)+8)
U= *_i32(a,uint32(t)+8)
V=base.I32_div_s(T-U,int32(1000))
l=base.I64_extend_i32_s(V)+k*1000
e:n=H-l
W=Fn24802(m,l0)
a=m.M
o=Fn24396(m,l0,W)
a=m.M
if n<o{goto o
}
I=o
p:if o==0{goto q
}
g=I
r:if g<=0{goto s
}
Y= *_i32(a,uint32(s)+4)
if f<2{goto t
}
u=0
u:if u!=0{goto d
}
Z=Fn24329(m,l0,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto d
}
ab= *_i32(a,uint32(c)+8)
if ab!=0{goto v
}
v= -1
w:J=1000
if uint64(J)<=uint64(g){goto x
}
K=g
y:w=Fn24986(m,q,v,K)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if w<0{goto z
}
if w!=0{goto d
}
af=Fn24805(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
j=af
E=f
A:an= *_i32(a,uint32(l2))
if an|j==0{f=E
goto j
}
d=j
f:ao=int32(*_u8(a,uint32(c)+80))
ap=ao&253
*_u8(a,uint32(c)+80)=uint8(ap)
aq=int32(*_u8(a,uint32(l0)+1075))
if aq&64==0{e=d
goto b
}
F= *_i32(a,uint32(l0)+2064)
if F!=0{goto B
}
at= *(*int32)(unsafe.Add(a,_consts[101]))
if at<=0{e=d
goto b
}
C:au= *_i32(a,uint32(l1))
av= *_i32(a,uint32(l2))
*_i32(a,uint32(b)+8)=av
*_i32(a,uint32(b)+4)=au
*_i32(a,uint32(b))=d
Fn24498(m,l0,9093621,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e=d
b:m.G0=b+32
return e
a:return 0
g:P= *_i32(a,uint32(r)+4)
if P<=0{goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[101]))
if 0<Q{goto h
}
goto c
i:e=2
goto b
k:H=60000
goto l
m:l=9223372036854775807
goto e
n:l=int64(-9223372036854775807-1)
goto e
o:I=n
goto p
q:g=n
goto r
s:Fn24486(m,l0,8453413,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=28
goto b
d:ah= *_i32(a,uint32(c)+8)
if ah!=0{goto D
}
E:y=Fn24874(m,l0,c,c,l2,b+28)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if y!=0{d=y
goto f
}
z=0
A= *_i32(a,uint32(b)+28)
if A!=0{goto F
}
ak= *_i32(a,uint32(s)+4)
if ak!=0{goto G
}
B=0
H:al= *_i32(a,uint32(b)+28)
C=B
D=al
I:am= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=D+am
j=z
E=C
goto A
t:u=Y
goto u
v:v=q
goto w
x:K=J
goto y
z:ad= *(*int32)(unsafe.Add(a,_consts[72]))
*_i32(a,uint32(b)+16)=ad
Fn24486(m,l0,9104794,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=56
goto b
D:x=Fn24837(m,l0,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if x!=0{d=x
goto f
}
goto E
F:C=z
D=A
goto I
G:B=f+1
goto H
B:ar= *_i32(a,uint32(F)+4)
if ar<=0{e=d
goto b
}
as= *(*int32)(unsafe.Add(a,_consts[101]))
if 0<as{goto C
}
e=d
goto b
}
func Fn29101(m*base.Module,l0 int32){a:=m.M
var o,z,b,A,B,C,p,D,E,q,r,F,c,G,H,j int32
var I,J,K,s,L,N,t,u,O,P,Q,R,S,T,U,V int32
var v,w,d,W,e,X,Y,Z,x,aa,ab,ac,ad,k,f,l int32
var y,ae,g,n,af,h,i,ag int32
o=0
z=m.G0
b=z-16
m.G0=b
A= *_i32(a,uint32(l0)+uint32(_consts[102]))
B=int32(*_u8(a,uint32(A)+58))
if B!=0{goto c
}
C= *_i32(a,uint32(l0)+uint32(_consts[103]))
if C==0{goto d
}
p=1
D=int32(*_u8(a,uint32(l0)+uint32(_consts[104])))
if D==p{goto e
}
q=p
f:r=q
g:if r==0{goto c
}
F= *_i32(a,uint32(l0)+uint32(_consts[105]))
c= *_i32(a,uint32(l0+F<<2)+uint32(_consts[106]))
if c==0{goto h
}
i:j= *_i32(a,uint32(l0)+uint32(_consts[107]))
if j!=0{goto j
}
k: *_i32(a,uint32(l0)+uint32(_consts[107]))=c
J= *_i32(a,uint32(c))
*_i32(a,uint32(c))=J+1
c:K= *_i32(a,uint32(l0)+uint32(_consts[103]))
if K==0{goto l
}
s=1
L=int32(*_u8(a,uint32(l0)+uint32(_consts[104])))
if L==s{goto m
}
t=s
n:u=t
o:if u!=0{goto b
}
O= *_i32(a,uint32(l0)+uint32(_consts[102]))
P=int32(*_u8(a,uint32(O)+109))
if P==0{goto b
}
Q= *_i32(a,uint32(l0)+uint32(_consts[108]))
if Q==0{goto p
}
q:S= *_i32(a,uint32(l0)+uint32(_consts[107]))
base.MemoryCopy(m,S+568,l0+258092,int32(648))
T=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if T!=1{goto r
}
s:V=int32(*_u16(a,uint32(l0)+uint32(_consts[110])))
v=V+3381
if v&65535!=0{goto t
}
w=7391
u: *_u16(a,uint32(l0)+uint32(_consts[110]))=uint16(w)
b:d=0
v:W= *_i32(a,uint32(l0)+uint32(_consts[111]))
if d<W{goto w
}
ab=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
if ab&253==0{goto a
}
ac=int32(*_u8(a,uint32(l0)+uint32(_consts[112])))
if ac!=4{goto a
}
ad= *_i32(a,uint32(l0)+uint32(_consts[113]))
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
k=ad
f=o
l=o
x:if f!=3{goto y
}
if l!=1{goto a
}
g=0
n=b
z:if g==3{goto a
}
af= *_i32(a,uint32(n))
if af!=0{goto A
}
g=g+1
n=n+4
goto z
d:r=0
goto g
e:E=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
q=base.B2i32(E==0)
goto f
h:G= *_i32(a,uint32(l0)+uint32(_consts[114]))
Fn26098(m,G,5,8933009,0)
a=m.M
H=m.ExcPending
if H==0{goto i
}
return
j:I= *_i32(a,uint32(j))
*_i32(a,uint32(j))=I-1
goto k
l:u=0
goto o
m:N=int32(*_u8(a,uint32(l0)+uint32(_consts[109])))
t=base.B2i32(N==0)
goto n
p:R= *_i32(a,uint32(l0)+uint32(_consts[115]))
if R==0{goto b
}
goto q
r:U= *_i32(a,uint32(l0)+uint32(_consts[107]))
*_i32(a,uint32(U)+572)=1
goto s
t:w=v
goto u
w:e=0
B:X= *_i32(a,uint32(l0)+uint32(_consts[116]))
if!(X<=e){Y= *_i32(a,uint32(l0)+uint32(_consts[117]))
Z= *_i32(a,uint32(l0)+uint32(_consts[111]))
x=23792
aa= *_i32(a,uint32(l0)+uint32(_consts[118]))
base.MemoryCopy(m,Y+Z*e*x+d*x+32,aa,int32(21244))
e=e+1
goto B
}
d=d+1
goto v
a:m.G0=b+16
return
C:h=0
i=ae
D:if base.B2i32(h==192)==0{goto E
}
*_i32(a,uint32(y))=i
k=k+4
f=f+1
l=l+base.B2i32(0<i)
goto x
y:y=b+f<<2
ae= *_i32(a,uint32(y))
goto C
A: *_u8(a,uint32(l0)+uint32(_consts[112]))=uint8(g)
goto a
E:ag= *_i32(a,uint32(h+k))
h=h+12
i=ag+i
goto D
}
func Fn29873(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,b,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,aq int32
var H,I,ar,as,at,J,K,L,N,O,P,Q,R,S,T,U int32
var V,W,X,au,Y,Z,av,aw,ax,aa,ab,ac,ad,ae,af,ay int32
var ag,ah,az,aA,aB,ai,aj,ak,al,am,an,aC,ao,ap,aD,aE int32
var aF int32
c=int32(*_i16(a,uint32(l0)))
d=int32(*_i16(a,uint32(l0)+24))
e=c-d
f=int32(*_i16(a,uint32(l0)+8))
g=int32(*_i16(a,uint32(l0)+16))
h=f-g
b=3
i=e-h+b
j=int32(*_i16(a,uint32(l0)+6))
k=int32(*_i16(a,uint32(l0)+30))
l=j-k
n=int32(*_i16(a,uint32(l0)+14))
o=int32(*_i16(a,uint32(l0)+22))
p=n-o
q=l-p
r=i-q
s=int32(*_i16(a,uint32(l0)+2))
t=int32(*_i16(a,uint32(l0)+26))
u=s-t
v=int32(*_i16(a,uint32(l0)+10))
w=int32(*_i16(a,uint32(l0)+18))
x=v-w
y=u-x
z=int32(*_i16(a,uint32(l0)+4))
A=int32(*_i16(a,uint32(l0)+28))
B=z-A
C=int32(*_i16(a,uint32(l0)+12))
D=int32(*_i16(a,uint32(l0)+20))
E=C-D
F=B-E
G=y-F
aq=int32(uint32(r-G)>>(uint(b)%32))
*_u16(a,uint32(l1)+480)=uint16(aq)
H=i+q
I=y+F
ar=int32(uint32(H-I)>>(uint(b)%32))
*_u16(a,uint32(l1)+448)=uint16(ar)
as=int32(uint32(r+G)>>(uint(b)%32))
*_u16(a,uint32(l1)+416)=uint16(as)
at=int32(uint32(H+I)>>(uint(b)%32))
*_u16(a,uint32(l1)+384)=uint16(at)
J=c+d
K=f+g
L=J-K+b
N=j+k
O=n+o
P=N-O
Q=L-P
R=s+t
S=v+w
T=R-S
U=z+A
V=D+C
W=U-V
X=T-W
au=int32(uint32(Q-X)>>(uint(b)%32))
*_u16(a,uint32(l1)+352)=uint16(au)
Y=L+P
Z=T+W
av=int32(uint32(Y-Z)>>(uint(b)%32))
*_u16(a,uint32(l1)+320)=uint16(av)
aw=int32(uint32(Q+X)>>(uint(b)%32))
*_u16(a,uint32(l1)+288)=uint16(aw)
ax=int32(uint32(Y+Z)>>(uint(b)%32))
*_u16(a,uint32(l1)+256)=uint16(ax)
aa=e+h+b
ab=l+p
ac=aa-ab
ad=u+x
ae=B+E
af=ad-ae
ay=int32(uint32(ac-af)>>(uint(b)%32))
*_u16(a,uint32(l1)+224)=uint16(ay)
ag=ab+aa
ah=ad+ae
az=int32(uint32(ag-ah)>>(uint(b)%32))
*_u16(a,uint32(l1)+192)=uint16(az)
aA=int32(uint32(ac+af)>>(uint(b)%32))
*_u16(a,uint32(l1)+160)=uint16(aA)
aB=int32(uint32(ah+ag)>>(uint(b)%32))
*_u16(a,uint32(l1)+128)=uint16(aB)
ai=J+K+b
aj=N+O
ak=ai-aj
al=R+S
am=V+U
an=al-am
aC=int32(uint32(ak-an)>>(uint(b)%32))
*_u16(a,uint32(l1)+96)=uint16(aC)
ao=ai+aj
ap=am+al
aD=int32(uint32(ao-ap)>>(uint(b)%32))
*_u16(a,uint32(l1)+64)=uint16(aD)
aE=int32(uint32(ak+an)>>(uint(b)%32))
*_u16(a,uint32(l1)+32)=uint16(aE)
aF=int32(uint32(ap+ao)>>(uint(b)%32))
*_u16(a,uint32(l1))=uint16(aF)
return
}
func Fn29916(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var j,g,r,s,c,t,d,b,u,v,h,w,i,x,L,k int32
var e,f,N,O,y,l,P,Q,z,R,A,n,S,T,B,C int32
var D,E,o,U,V,W,X,p,F,q,G,Y,H,Z,I,aa int32
var ab,ac,ad,J,K int32
j=0
g=1
r=l1<<(uint(g)%32)
s= *(*int32)(unsafe.Add(a,_consts[119]))
c= *(*int32)(unsafe.Add(a,_consts[120]))
t= *(*int32)(unsafe.Add(a,_consts[121]))
d= *(*int32)(unsafe.Add(a,_consts[122]))
b=l0
u=l3+g
for{v=b+(j-r)
h=int32(*_u8(a,uint32(v)))
w=b+l1
i=int32(*_u8(a,uint32(w)))
x=h-i
L=int32(*_u8(a,uint32(d+x)))
k=b+(j-l1)
e=int32(*_u8(a,uint32(k)))
f=int32(*_u8(a,uint32(b)))
N=int32(*_u8(a,uint32(d+(e-f))))
if l4<<(uint(g)%32)|g<L+N<<2{}else{O=int32(*_u8(a,uint32(b+(j-l1<<2))))
y=b+l1*-3
l=int32(*_u8(a,uint32(y)))
P=int32(*_u8(a,uint32(d+(O-l))))
if l5<P{}else{Q=int32(*_u8(a,uint32(d+(l-h))))
if uint32(l5)<uint32(Q){}else{z=int32(*_u8(a,uint32(d+(h-e))))
if uint32(l5)<uint32(z){}else{R=int32(*_u8(a,uint32(b+l1*3)))
A=b+r
n=int32(*_u8(a,uint32(A)))
S=int32(*_u8(a,uint32(d+(R-n))))
if uint32(l5)<uint32(S){}else{T=int32(*_u8(a,uint32(d+(n-i))))
if uint32(l5)<uint32(T){}else{B=int32(*_u8(a,uint32(d+(i-f))))
if uint32(l5)<uint32(B){}else{C=(f-e)*3
D=int32(*_i8(a,uint32(x+t)))
if base.B2i32(z<=l6)&base.B2i32(uint32(B)<=uint32(l6))==0{E=D+C
o=3
U=int32(*_i8(a,uint32(s+(E+4)>>(uint(o)%32))))
V=int32(*_i8(a,uint32(s+(E+o)>>(uint(o)%32))))
W=int32(*_u8(a,uint32(V+(c+e))))
*_u8(a,uint32(k))=uint8(W)
X=int32(*_u8(a,uint32(c+(f-U))))
*_u8(a,uint32(b))=uint8(X)
}else{p=int32(*_i8(a,uint32(t+C+D)))
F=63
q=7
G=(p*9+F)>>(uint(q)%32)
Y=int32(*_u8(a,uint32(c+G+l)))
*_u8(a,uint32(y))=uint8(Y)
H=(p*18+62)>>(uint(q)%32)
Z=int32(*_u8(a,uint32(c+H+h)))
*_u8(a,uint32(v))=uint8(Z)
I=(p*27+F)>>(uint(q)%32)
aa=int32(*_u8(a,uint32(c+I+e)))
*_u8(a,uint32(k))=uint8(aa)
ab=int32(*_u8(a,uint32(c+(f-I))))
*_u8(a,uint32(b))=uint8(ab)
ac=int32(*_u8(a,uint32(c+(i-H))))
*_u8(a,uint32(w))=uint8(ac)
ad=int32(*_u8(a,uint32(c+(n-G))))
*_u8(a,uint32(A))=uint8(ad)
}
}
}
}
}
}
}
}
J=1
K=u-J
if uint32(J)<uint32(K){b=b+l2
u=K
continue
}
break
break
}
return
}
func Fn30301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var L,N,O,f,o,P,Q,b,d,p,q,r,s,t,u,g int32
var h,i,j,v,w,x,y,z,A,B,c,k,e,C,D,l int32
var E,F,G,R,H,n,S,I,T,U,V,J,K,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af int32
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
m.G0=O-32
f=int32(*_u8(a,uint32(l2)))
o= -1
P= *_i32(a,uint32(l0)+56)
Q= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(l4))=int32(int64(f)+int64(o<<(uint(P+(Q^o))%32)))
b= *_i32(a,uint32(l0)+360)
d=l5-1
if d==0{goto b
}
p=d&3
if p!=0{goto e
}
x=l2
y=f
z=l4
A=d
f:if uint32(l5-2)<3{goto b
}
B=y
c=z+16
k=0
g:e=x+k
C=int32(*_u8(a,uint32(e+1)))
*_i32(a,uint32(c-12))=C-B
D=int32(*_u8(a,uint32(e+2)))
*_i32(a,uint32(c-8))=D-C
l=4
E=int32(*_u8(a,uint32(e+3)))
*_i32(a,uint32(c-l))=E-D
F=int32(*_u8(a,uint32(e+l)))
*_i32(a,uint32(c))=F-E
G=k+l
if A!=G{B=F
c=c+16
k=G
goto g
}
b:R= *_i32(a,uint32(l0)+200)
if R==0{goto c
}
H=b+l1<<2
n=H+52
S= *_i32(a,uint32(n))
I=S-1
*_i32(a,uint32(n))=I
if I!=0{goto c
}
T= *_i32(a,uint32(l0)+200)
U= *_i32(a,uint32(l0)+264)
V=base.I32_div_u_s(T,U)
*_i32(a,uint32(n))=V
*_i32(a,uint32(H+12))=19163
a:af=m.G0
m.G0=af+32
return
d:base.Wasm_trap_unreachable()
for{}
e:q=l2
r=f
s=l4
t=p
u=d
h:g=s+4
h=1
i=q+h
j=int32(*_u8(a,uint32(i)))
*_i32(a,uint32(g))=j-r
v=u-h
w=t-h
if w!=0{q=i
r=j
s=g
t=w
u=v
goto h
}
x=i
y=j
z=g
A=v
goto f
c:J= *_i32(a,uint32(l0)+316)
switch J-1{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5:goto n
case 6:goto o
default:}
K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+24)=J
*_i32(a,uint32(K)+20)=16
W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(W)+28)=X
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l0)+324)
*_i32(a,uint32(Y)+32)=Z
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(aa)+36)=ab
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(ac))
m.T0[ad].(func(*base.Module,int32))(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto p
}
goto a
o: *_i32(a,uint32(b+l1<<2+12))=19170
goto a
n: *_i32(a,uint32(b+l1<<2+12))=19169
goto a
m: *_i32(a,uint32(b+l1<<2+12))=19168
goto a
l: *_i32(a,uint32(b+l1<<2+12))=19167
goto a
k: *_i32(a,uint32(b+l1<<2+12))=19166
goto a
j: *_i32(a,uint32(b+l1<<2+12))=19165
goto a
i: *_i32(a,uint32(b+l1<<2+12))=19164
goto a
p:return
}
func Fn30371(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var al,am,t,b,d,e,u,an,v,w,c,ao,ap,aq,ar,as int32
var x,y,z,f,g,h,A,B,C,i,D,j,at,au,E,F int32
var G,H,I,av,k,J,K,aw,ax,L,ay,az,aA,N,l,O int32
var P,n,o,Q,R,S,p,T,q,U,r,aB,aC,V,W,X int32
var aD,s,Y,aE,Z,aF,aa,ab,ac,ad,aG,aH,aI,aJ,aK,ae int32
var aL,af,ag,ah,ai,aj,aM,ak int32
al= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(al){goto b
}
am= *_i32(a,uint32(l0)+236)
t=am*3
b= *_i32(a,uint32(l0)+340)
d=b+16
e:e= *_i32(a,uint32(l2))
if uint32(e)<uint32(l3){goto f
}
aA= *_i32(a,uint32(b)+56)
if aA!=0{goto b
}
N= *_i32(a,uint32(b)+60)
l= *_i32(a,uint32(b)+68)
if l<=N{aa=N
ab=l
goto c
}
O= *_i32(a,uint32(l0)+60)
if 0<O{goto g
}
Z=l
h: *_i32(a,uint32(b)+60)=Z
aF= *_i32(a,uint32(l5))
ad=aF
i:aG= *_i32(a,uint32(b)+64)
aH= *_i32(a,uint32(l0)+356)
aI= *_i32(a,uint32(aH)+4)
m.T0[aI].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,d,aG,l4,ad)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto d
}
aK= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aK+1
ae= *_i32(a,uint32(l0)+236)
aL= *_i32(a,uint32(b)+64)
af=ae+aL
if af<t{goto j
}
ag=0
k: *_i32(a,uint32(b)+64)=ag
ah= *_i32(a,uint32(b)+60)
if t<=ah{goto l
}
aj=ah
m: *_i32(a,uint32(b)+68)=aj+ae
aM= *_i32(a,uint32(l5))
ak=aM
n:if uint32(ak)<uint32(l6){goto e
}
b:return
c:ac= *_i32(a,uint32(l5))
if aa!=ab{ak=ac
goto n
}
ad=ac
goto i
f:u= *_i32(a,uint32(b)+60)
an= *_i32(a,uint32(b)+68)
v=an-u
w=l3-e
if uint32(v)<uint32(w){goto o
}
c=w
p:ao= *_i32(a,uint32(l0)+352)
ap= *_i32(a,uint32(ao)+4)
m.T0[ap].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+e<<2,d,u,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto d
}
ar= *_i32(a,uint32(b)+56)
as= *_i32(a,uint32(l0)+32)
if ar!=as{goto a
}
x= *_i32(a,uint32(l0)+60)
if x<=0{goto a
}
y= *_i32(a,uint32(l0)+236)
if y<=0{goto a
}
z=x
f=y
g=0
q:if 0<f{goto r
}
k=z
J=f
s:K=g+1
if K<k{z=k
f=J
g=K
goto q
}
a:aw= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=aw+c
ax= *_i32(a,uint32(b)+60)
L=ax+c
*_i32(a,uint32(b)+60)=L
ay= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=ay-c
az= *_i32(a,uint32(b)+68)
aa=L
ab=az
goto c
o:c=v
goto p
d:return
r:h= -1
A=0
t:B= *_i32(a,uint32(d+g<<2))
C= *_i32(a,uint32(l0)+28)
i=B+0
D=1
j=B+h<<2
u:if C!=0{goto v
}
w:E=4
F=D-1
if F!=0{i=i+E
D=F
j=j+E
goto u
}
G=1
H=A+G
I= *_i32(a,uint32(l0)+236)
if H<I{h=h-G
A=H
goto t
}
av= *_i32(a,uint32(l0)+60)
k=av
J=I
goto s
v:at= *_i32(a,uint32(j))
au= *_i32(a,uint32(i))
base.MemoryCopy(m,at,au,C)
goto w
g:P=O
n=0
x:o= *_i32(a,uint32(b)+60)
Q= *_i32(a,uint32(b)+68)
if o<Q{goto y
}
s=P
z:Y=n+1
if Y<s{P=s
n=Y
goto x
}
aE= *_i32(a,uint32(b)+68)
Z=aE
goto h
y:R= *_i32(a,uint32(d+n<<2))
S= *_i32(a,uint32(l0)+28)
p=o
A:T=2
q=R+(o-1)<<(uint(T)%32)
U=1
r=R+p<<(uint(T)%32)
B:if S!=0{goto C
}
D:V=4
W=U-1
if W!=0{q=q+V
U=W
r=r+V
goto B
}
X=p+1
if Q!=X{p=X
goto A
}
aD= *_i32(a,uint32(l0)+60)
s=aD
goto z
C:aB= *_i32(a,uint32(r))
aC= *_i32(a,uint32(q))
base.MemoryCopy(m,aB,aC,S)
goto D
j:ag=af
goto k
l:ai=0
*_i32(a,uint32(b)+60)=ai
aj=ai
goto m
}
func Fn30373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var an,ao,t,b,d,e,u,ap,v,w,c,aq,ar,as,at,au int32
var x,y,z,f,g,h,A,B,av,C,D,E,i,j,aw,ax int32
var F,G,H,I,J,ay,k,K,L,az,aA,N,aB,aC,aD,O int32
var l,P,Q,n,o,R,S,aE,p,T,U,V,W,q,r,aF int32
var aG,X,Y,Z,aH,s,aa,aI,ab,aJ,ac,ad,ae,af,aK,aL int32
var aM,aN,aO,ag,aP,ah,ai,aj,ak,al,aQ,am int32
an= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(an){goto b
}
ao= *_i32(a,uint32(l0)+236)
t=ao*3
b= *_i32(a,uint32(l0)+340)
d=b+16
e:e= *_i32(a,uint32(l2))
if uint32(e)<uint32(l3){goto f
}
aD= *_i32(a,uint32(b)+56)
if aD!=0{goto b
}
O= *_i32(a,uint32(b)+60)
l= *_i32(a,uint32(b)+68)
if l<=O{ac=O
ad=l
goto c
}
P= *_i32(a,uint32(l0)+60)
if 0<P{goto g
}
ab=l
h: *_i32(a,uint32(b)+60)=ab
aJ= *_i32(a,uint32(l5))
af=aJ
i:aK= *_i32(a,uint32(b)+64)
aL= *_i32(a,uint32(l0)+356)
aM= *_i32(a,uint32(aL)+8)
m.T0[aM].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,d,aK,l4,af)
a=m.M
aN=m.ExcPending
if aN!=0{goto d
}
aO= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aO+1
ag= *_i32(a,uint32(l0)+236)
aP= *_i32(a,uint32(b)+64)
ah=ag+aP
if ah<t{goto j
}
ai=0
k: *_i32(a,uint32(b)+64)=ai
aj= *_i32(a,uint32(b)+60)
if t<=aj{goto l
}
al=aj
m: *_i32(a,uint32(b)+68)=al+ag
aQ= *_i32(a,uint32(l5))
am=aQ
n:if uint32(am)<uint32(l6){goto e
}
b:return
c:ae= *_i32(a,uint32(l5))
if ac!=ad{am=ae
goto n
}
af=ae
goto i
f:u= *_i32(a,uint32(b)+60)
ap= *_i32(a,uint32(b)+68)
v=ap-u
w=l3-e
if uint32(v)<uint32(w){goto o
}
c=w
p:aq= *_i32(a,uint32(l0)+352)
ar= *_i32(a,uint32(aq)+8)
m.T0[ar].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+e<<2,d,u,c)
a=m.M
as=m.ExcPending
if as!=0{goto d
}
at= *_i32(a,uint32(b)+56)
au= *_i32(a,uint32(l0)+32)
if at!=au{goto a
}
x= *_i32(a,uint32(l0)+60)
if x<=0{goto a
}
y= *_i32(a,uint32(l0)+236)
if y<=0{goto a
}
z=x
f=y
g=0
q:if 0<f{goto r
}
k=z
K=f
s:L=g+1
if L<k{z=k
f=K
g=L
goto q
}
a:az= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=az+c
aA= *_i32(a,uint32(b)+60)
N=aA+c
*_i32(a,uint32(b)+60)=N
aB= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=aB-c
aC= *_i32(a,uint32(b)+68)
ac=N
ad=aC
goto c
o:c=v
goto p
d:return
r:h= -1
A=0
t:B= *_i32(a,uint32(d+g<<2))
av= *_i32(a,uint32(l0)+28)
C=1
D=av<<(uint(C)%32)
E=C
i=B+h<<2
j=B+0
u:if D!=0{goto v
}
w:F=4
G=E-1
if G!=0{E=G
i=i+F
j=j+F
goto u
}
H=1
I=A+H
J= *_i32(a,uint32(l0)+236)
if I<J{h=h-H
A=I
goto t
}
ay= *_i32(a,uint32(l0)+60)
k=ay
K=J
goto s
v:aw= *_i32(a,uint32(i))
ax= *_i32(a,uint32(j))
base.MemoryCopy(m,aw,ax,D)
goto w
g:Q=P
n=0
x:o= *_i32(a,uint32(b)+60)
R= *_i32(a,uint32(b)+68)
if o<R{goto y
}
s=Q
z:aa=n+1
if aa<s{Q=s
n=aa
goto x
}
aI= *_i32(a,uint32(b)+68)
ab=aI
goto h
y:S= *_i32(a,uint32(d+n<<2))
aE= *_i32(a,uint32(l0)+28)
p=o
A:T=1
U=aE<<(uint(T)%32)
V=2
W=T
q=S+p<<(uint(V)%32)
r=S+(o-1)<<(uint(V)%32)
B:if U!=0{goto C
}
D:X=4
Y=W-1
if Y!=0{W=Y
q=q+X
r=r+X
goto B
}
Z=p+1
if R!=Z{p=Z
goto A
}
aH= *_i32(a,uint32(l0)+60)
s=aH
goto z
C:aF= *_i32(a,uint32(q))
aG= *_i32(a,uint32(r))
base.MemoryCopy(m,aF,aG,U)
goto D
j:ai=ah
goto k
l:ak=0
*_i32(a,uint32(b)+60)=ak
al=ak
goto m
}
func Fn30375(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var an,ao,t,b,d,e,u,ap,v,w,c,aq,ar,as,at,au int32
var x,y,z,f,g,h,A,B,av,C,D,E,i,j,aw,ax int32
var F,G,H,I,J,ay,k,K,L,az,aA,N,aB,aC,aD,O int32
var l,P,Q,n,o,R,S,aE,p,T,U,V,W,q,r,aF int32
var aG,X,Y,Z,aH,s,aa,aI,ab,aJ,ac,ad,ae,af,aK,aL int32
var aM,aN,aO,ag,aP,ah,ai,aj,ak,al,aQ,am int32
an= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(an){goto b
}
ao= *_i32(a,uint32(l0)+236)
t=ao*3
b= *_i32(a,uint32(l0)+340)
d=b+16
e:e= *_i32(a,uint32(l2))
if uint32(e)<uint32(l3){goto f
}
aD= *_i32(a,uint32(b)+56)
if aD!=0{goto b
}
O= *_i32(a,uint32(b)+60)
l= *_i32(a,uint32(b)+68)
if l<=O{ac=O
ad=l
goto c
}
P= *_i32(a,uint32(l0)+60)
if 0<P{goto g
}
ab=l
h: *_i32(a,uint32(b)+60)=ab
aJ= *_i32(a,uint32(l5))
af=aJ
i:aK= *_i32(a,uint32(b)+64)
aL= *_i32(a,uint32(l0)+356)
aM= *_i32(a,uint32(aL)+12)
m.T0[aM].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,d,aK,l4,af)
a=m.M
aN=m.ExcPending
if aN!=0{goto d
}
aO= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=aO+1
ag= *_i32(a,uint32(l0)+236)
aP= *_i32(a,uint32(b)+64)
ah=ag+aP
if ah<t{goto j
}
ai=0
k: *_i32(a,uint32(b)+64)=ai
aj= *_i32(a,uint32(b)+60)
if t<=aj{goto l
}
al=aj
m: *_i32(a,uint32(b)+68)=al+ag
aQ= *_i32(a,uint32(l5))
am=aQ
n:if uint32(am)<uint32(l6){goto e
}
b:return
c:ae= *_i32(a,uint32(l5))
if ac!=ad{am=ae
goto n
}
af=ae
goto i
f:u= *_i32(a,uint32(b)+60)
ap= *_i32(a,uint32(b)+68)
v=ap-u
w=l3-e
if uint32(v)<uint32(w){goto o
}
c=w
p:aq= *_i32(a,uint32(l0)+352)
ar= *_i32(a,uint32(aq)+12)
m.T0[ar].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+e<<2,d,u,c)
a=m.M
as=m.ExcPending
if as!=0{goto d
}
at= *_i32(a,uint32(b)+56)
au= *_i32(a,uint32(l0)+32)
if at!=au{goto a
}
x= *_i32(a,uint32(l0)+60)
if x<=0{goto a
}
y= *_i32(a,uint32(l0)+236)
if y<=0{goto a
}
z=x
f=y
g=0
q:if 0<f{goto r
}
k=z
K=f
s:L=g+1
if L<k{z=k
f=K
g=L
goto q
}
a:az= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=az+c
aA= *_i32(a,uint32(b)+60)
N=aA+c
*_i32(a,uint32(b)+60)=N
aB= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=aB-c
aC= *_i32(a,uint32(b)+68)
ac=N
ad=aC
goto c
o:c=v
goto p
d:return
r:h= -1
A=0
t:B= *_i32(a,uint32(d+g<<2))
av= *_i32(a,uint32(l0)+28)
C=1
D=av<<(uint(C)%32)
E=C
i=B+h<<2
j=B+0
u:if D!=0{goto v
}
w:F=4
G=E-1
if G!=0{E=G
i=i+F
j=j+F
goto u
}
H=1
I=A+H
J= *_i32(a,uint32(l0)+236)
if I<J{h=h-H
A=I
goto t
}
ay= *_i32(a,uint32(l0)+60)
k=ay
K=J
goto s
v:aw= *_i32(a,uint32(i))
ax= *_i32(a,uint32(j))
base.MemoryCopy(m,aw,ax,D)
goto w
g:Q=P
n=0
x:o= *_i32(a,uint32(b)+60)
R= *_i32(a,uint32(b)+68)
if o<R{goto y
}
s=Q
z:aa=n+1
if aa<s{Q=s
n=aa
goto x
}
aI= *_i32(a,uint32(b)+68)
ab=aI
goto h
y:S= *_i32(a,uint32(d+n<<2))
aE= *_i32(a,uint32(l0)+28)
p=o
A:T=1
U=aE<<(uint(T)%32)
V=2
W=T
q=S+p<<(uint(V)%32)
r=S+(o-1)<<(uint(V)%32)
B:if U!=0{goto C
}
D:X=4
Y=W-1
if Y!=0{W=Y
q=q+X
r=r+X
goto B
}
Z=p+1
if R!=Z{p=Z
goto A
}
aH= *_i32(a,uint32(l0)+60)
s=aH
goto z
C:aF= *_i32(a,uint32(q))
aG= *_i32(a,uint32(r))
base.MemoryCopy(m,aF,aG,U)
goto D
j:ai=ah
goto k
l:ak=0
*_i32(a,uint32(b)+60)=ak
al=ak
goto m
}
func Fn30563(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,n,aj,v,ak,w,al,x,am,y,z,c,g,A,B,C int32
var D,E,F,d,h,i,o,p,G,H,I,an,e,J,ao,b int32
var K,ap,q,aq,ar,L,as,at,j,N,k,O,au,av,P,aw int32
var ax,r,ay,l,Q,R,az,S,aA,T,aB,aC,U,V,W,X int32
var Y,Z,s,aa,ab,ac,ad,aD,f,t,aE,ae,af,aF,aG,ag int32
var aH,aI,ah,ai,aJ,aK,aL,aM,aN int32
u=2
n=l2<<(uint(u)%32)
aj= *_i32(a,uint32(l1)+8)
v= *_i32(a,uint32(n+aj))
ak= *_i32(a,uint32(l1)+4)
w= *_i32(a,uint32(ak+n))
al= *_i32(a,uint32(l1))
x= *_i32(a,uint32(al+n))
am= *_i32(a,uint32(l0)+140)
y= *_i32(a,uint32(am&3<<(uint(u)%32))+uint32(_consts[123]))
z= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
g= *_i32(a,uint32(l0)+452)
A= *_i32(a,uint32(g)+52)
B= *_i32(a,uint32(g)+48)
C= *_i32(a,uint32(g)+44)
D= *_i32(a,uint32(g)+40)
E= *_i32(a,uint32(l0)+112)
F=int32(uint32(E)>>1)
if F!=0{d=y
h=x
i=z
o=v
p=w
G=F
for{H=510
I=int32(uint32(d)>>7)&H
an=int32(*_i16(a,uint32(p)))
e=2
J=an<<(uint(e)%32)
ao= *_i32(a,uint32(C+J))
b=1
K=c+ao<<(uint(b)%32)
ap=int32(*_i16(a,uint32(h+e)))
q=ap<<(uint(b)%32)
aq=int32(*_i16(a,uint32(I+(K+q))))
ar=int32(*_i16(a,uint32(o)))
L=ar<<(uint(e)%32)
as= *_i32(a,uint32(B+L))
at= *_i32(a,uint32(J+A))
j=16
N=c+(as+at)>>(uint(j)%32)<<(uint(b)%32)
k=8
O=254
au=int32(*_u16(a,uint32(N+q+int32(uint32(d)>>(uint(k)%32))&O)))
av= *_i32(a,uint32(L+D))
P=c+av<<(uint(b)%32)
aw=int32(*_u16(a,uint32(P+q+I)))
ax=int32(*_i16(a,uint32(h)))
r=ax<<(uint(b)%32)
ay=int32(*_u16(a,uint32(N+r+d&O)))
l=3
Q=2016
R=d<<(uint(b)%32)&H
az=int32(*_u16(a,uint32(R+(r+P))))
S=63488
aA=int32(*_i16(a,uint32(r+K+R)))
T=int32(uint32(aA)>>(uint(l)%32))
aB=ay<<(uint(l)%32)&Q|az<<(uint(k)%32)&S|T
*_u16(a,uint32(i))=uint16(aB)
aC=int32(uint32((au<<(uint(l)%32)&Q|aw<<(uint(k)%32)&S|int32(uint32(aq)>>(uint(l)%32)))<<(uint(j)%32)|T)>>(uint(j)%32))
*_u16(a,uint32(i+e))=uint16(aC)
U=h+4
V=i+k
W=base.I32_rotl(d,j)
X=o+e
Y=p+e
Z=G-b
if Z!=0{d=W
h=U
i=V
o=X
p=Y
G=Z
continue
}
break
break
}
s=W
aa=U
ab=V
ac=X
ad=Y
}else{s=y
aa=x
ab=z
ac=v
ad=w
}
if E&1!=0{aD=int32(*_i16(a,uint32(aa)))
f=1
t=aD<<(uint(f)%32)
aE=int32(*_i16(a,uint32(ac)))
ae=2
af=aE<<(uint(ae)%32)
aF= *_i32(a,uint32(B+af))
aG=int32(*_i16(a,uint32(ad)))
ag=aG<<(uint(ae)%32)
aH= *_i32(a,uint32(A+ag))
aI=int32(*_u16(a,uint32(t+(c+(aF+aH)>>16<<(uint(f)%32))+s&254)))
ah=3
ai=s<<(uint(f)%32)&510
aJ= *_i32(a,uint32(af+D))
aK=int32(*_u16(a,uint32(ai+(c+aJ<<(uint(f)%32)+t))))
aL= *_i32(a,uint32(ag+C))
aM=int32(*_i16(a,uint32(c+aL<<(uint(f)%32)+t+ai)))
aN=aI<<(uint(ah)%32)&2016|aK<<8&63488|int32(uint32(aM)>>(uint(ah)%32))
*_u16(a,uint32(ab))=uint16(aN)
}else{}
return
}
func Fn30628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var S,i,T,b,U,c,V,f,s,W,X,j,k,t,Y,Z int32
var u,g,v,l,n,o,w,aa,ab,x,ac,ad,y,ae,af,z int32
var A,h,B,C,ag,ah,D,ai,aj,E,ak,al,F,G,H,d int32
var e,am,an,p,ao,ap,q,I,J,K,L,N,aq,ar,as,at int32
var r,O,P,Q,R,au,av,aw int32
S= *_i32(a,uint32(l3))
i=S+l4
T= *_i32(a,uint32(l0)+324)
b=T+128
U=int32(*_i16(a,uint32(l2)+16))
c= *_i32(a,uint32(l1)+80)
V= *_i32(a,uint32(c)+32)
f=10033
s=U*V*f
W=int32(*_i16(a,uint32(l2)))
X= *_i32(a,uint32(c))
j=13
k=1024
t=W*X<<(uint(j)%32)|k
Y= *_i32(a,uint32(c)+64)
Z=int32(*_i16(a,uint32(l2)+32))
u=Y*Z
g=5793
v=t+u*g
l=2
n= -8192
o=131072
w=(s+v)<<(uint(l)%32)&n+o
aa=int32(*_i16(a,uint32(l2)+20))
ab= *_i32(a,uint32(c)+40)
x=aa*ab*f
ac=int32(*_i16(a,uint32(l2)+4))
ad= *_i32(a,uint32(c)+8)
y=ac*ad<<(uint(j)%32)|k
ae= *_i32(a,uint32(c)+72)
af=int32(*_i16(a,uint32(l2)+36))
z=ae*af
A=y+z*g
h=11
B=(x+A)>>(uint(h)%32)
C=w+B*g
ag=int32(*_i16(a,uint32(l2)+18))
ah= *_i32(a,uint32(c)+36)
D=ag*ah*f
ai= *_i32(a,uint32(c)+68)
aj=int32(*_i16(a,uint32(l2)+34))
E=ai*aj
ak=int32(*_i16(a,uint32(l2)+2))
al= *_i32(a,uint32(c)+4)
F=ak*al<<(uint(j)%32)|k
G=E*g+F
H=(D+G)>>(uint(h)%32)*f
d=18
e=1023
am=int32(*_u8(a,uint32(b+int32(uint32(C+H)>>(uint(d)%32))&e)))
*_u8(a,uint32(i))=uint8(am)
an=int32(*_u8(a,uint32(b+int32(uint32(C-H)>>(uint(d)%32))&e)))
*_u8(a,uint32(i)+2)=uint8(an)
p=268423870
ao=int32(*_u8(a,uint32(b+int32(uint32(B*p+w)>>(uint(d)%32))&e)))
*_u8(a,uint32(i)+1)=uint8(ao)
ap= *_i32(a,uint32(l3)+4)
q=ap+l4
I=(u*1073730238+t)<<(uint(l)%32)&n+o
J= -11586
K=(z*J+y)>>(uint(h)%32)
L=I+K*g
N=(E*J+F)>>(uint(h)%32)*f
aq=int32(*_u8(a,uint32(b+int32(uint32(L+N)>>(uint(d)%32))&e)))
*_u8(a,uint32(q))=uint8(aq)
ar=int32(*_u8(a,uint32(b+int32(uint32(L-N)>>(uint(d)%32))&e)))
*_u8(a,uint32(q)+2)=uint8(ar)
as=int32(*_u8(a,uint32(b+int32(uint32(K*p+I)>>(uint(d)%32))&e)))
*_u8(a,uint32(q)+1)=uint8(as)
at= *_i32(a,uint32(l3)+8)
r=at+l4
O=(v-s)<<(uint(l)%32)&n+o
P=(A-x)>>(uint(h)%32)
Q=O+P*g
R=(G-D)>>(uint(h)%32)*f
au=int32(*_u8(a,uint32(b+int32(uint32(Q+R)>>(uint(d)%32))&e)))
*_u8(a,uint32(r))=uint8(au)
av=int32(*_u8(a,uint32(b+int32(uint32(Q-R)>>(uint(d)%32))&e)))
*_u8(a,uint32(r)+2)=uint8(av)
aw=int32(*_u8(a,uint32(b+int32(uint32(P*p+O)>>(uint(d)%32))&e)))
*_u8(a,uint32(r)+1)=uint8(aw)
return
}
func Fn30743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var J,K,L,u,d,N,b,v,O,n,P,Q,R,S,T,o int32
var w,p,x,U,V,W,y,X,g,z,h,A,B,Y,i,Z int32
var aa,ab,ac,j,e,ad,C,q,r,ae,k,af,s,l,D,E int32
var ag,t,ah,ai,aj,ak,al,f,F,am,an,ao,G,ap,aq,H int32
var ar,as,at,c,I int32
J=m.G0
K=m.G4
if J-K<65536{goto h
}
L=m.G0
u=16
d=L-u
m.G0=d
*_i32(a,uint32(d)+8)=l0
*_i32(a,uint32(d)+12)=l0
N=m.G0
b=N-u
m.G0=b
v=d+8
O= *_i32(a,uint32(v))
*_i32(a,uint32(b))=O
n= *_i32(a,uint32(l2)+20)
P= *_i32(a,uint32(l2)+12)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l2)+4)
T=base.I32_rem_u_s(Q,S)
o=n+T<<2
w= *_i32(a,uint32(o))
if w==0{h=o
goto c
}
p=o
x=w
i:U= *_i32(a,uint32(l2)+16)
V=m.T0[U].(func(*base.Module,int32,int32)int32)(m,x,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{h=p
goto c
}
y=p-4
if uint32(y)<uint32(n){goto j
}
g=y
k:z= *_i32(a,uint32(g))
if z!=0{p=g
x=z
goto i
}
h=g
c:A= *_i32(a,uint32(h))
if A==0{goto l
}
*_i32(a,uint32(A)+4)=l1
c=0
b:I=16
m.G0=b+I
m.G0=d+I
return c
h:base.Wasm_trap_unreachable()
for{}
a:return 0
j:X= *_i32(a,uint32(l2)+4)
g=n+X<<2-4
goto k
m: *_i32(a,uint32(l2)+20)=0
c=B
goto b
l:B=64
Y= *_i32(a,uint32(l3)+4)
i=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,l3,8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if i==0{c=B
goto b
}
*_i32(a,uint32(h))=i
aa= *_i32(a,uint32(v))
*_i32(a,uint32(i))=aa
*_i32(a,uint32(i)+4)=l1
ab= *_i32(a,uint32(l2)+8)
ac= *_i32(a,uint32(l2))
if uint32(ab)<uint32(ac){goto d
}
j= *_i32(a,uint32(l2)+4)
e=j<<1
*_i32(a,uint32(l2)+4)=e
ad=base.I32_div_u_s(e,int32(3))
*_i32(a,uint32(l2))=ad
C=0
if e<C{goto n
}
q= *_i32(a,uint32(l2)+20)
if e==0{s=C
goto e
}
if 536870911<uint32(e){goto o
}
r=j<<3
ae= *_i32(a,uint32(l3)+4)
k=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,l3,r)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if k==0{goto m
}
if r==0{s=k
goto e
}
base.MemoryFill(m,k,int32(0),r)
s=k
e: *_i32(a,uint32(l2)+20)=s
if j!=0{goto p
}
q:if q==0{goto d
}
ar= *_i32(a,uint32(l3)+8)
m.T0[ar].(func(*base.Module,int32,int32))(m,l3,q)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d:at= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=at+1
c=0
goto b
n: *_i32(a,uint32(l2)+20)=0
c=6
goto b
o: *_i32(a,uint32(l2)+20)=0
c=10
goto b
p:l=q
D=0
r:E= *_i32(a,uint32(l))
if E!=0{goto s
}
t:H=D+1
if H!=j{l=l+4
D=H
goto r
}
goto q
s:ag= *_i32(a,uint32(E))
*_i32(a,uint32(b)+8)=ag
t= *_i32(a,uint32(l2)+20)
ah= *_i32(a,uint32(l2)+12)
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,b+8)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l2)+4)
al=base.I32_rem_u_s(ai,ak)
f=t+al<<2
f:F= *_i32(a,uint32(f))
if F==0{goto g
}
am= *_i32(a,uint32(l2)+16)
an=m.T0[am].(func(*base.Module,int32,int32)int32)(m,F,b+8)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto g
}
G=f-4
if uint32(t)<=uint32(G){f=G
goto f
}
ap= *_i32(a,uint32(l2)+4)
f=t+ap<<2-4
goto f
u:aq= *_i32(a,uint32(l))
*_i32(a,uint32(f))=aq
goto t
g:goto u
}
func Fn31130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,w,x,y,z,A,B,X,Y,c,i,b,Z,aa,C,ab int32
var D,ac,ad,ae,E,af,F,j,k,o,p,G,H,g,I,J int32
var ag,ah,q,r,K,l,L,s,N,t,d,O,P,ai,aj,Q int32
var u,v,e,R,S,ak,al,T,U,n,V,am,W,an,ao,f int32
h=0
*_i64(a,uint32(l3))=0
w=l1-1
x= *_i32(a,uint32(l0)+408)
if uint32(x)<=uint32(w){f=h
goto a
}
y=l2-1
if uint32(x)<=uint32(y){f=h
goto a
}
z= *_i32(a,uint32(l0)+424)
if z==0{f=h
goto a
}
A= *_i32(a,uint32(l0)+416)
B=4
X=int32(*_u16(a,uint32(A+y<<(uint(B)%32))))
Y= *_i32(a,uint32(A+w<<(uint(B)%32)))
c=X|Y<<16
i= *_i32(a,uint32(l0)+104)
b=z
e:Z= *_i32(a,uint32(b)+16)
if uint32(Z)<=uint32(c){goto f
}
g:C= *_i32(a,uint32(b))
if C!=0{b=C
goto e
}
f=h
a:return f
h:ab= *_i32(a,uint32(b)+12)
D=Fn30803(m,i,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if D!=0{f=D
goto a
}
ad= *_i32(a,uint32(b)+8)
ae=int32(*_u8(a,uint32(b)+4))
E=Fn30819(m,i,ad*ae)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if E!=0{f=E
goto a
}
F=int32(*_u8(a,uint32(b)+5))
j=F&1
k= *_i32(a,uint32(b)+8)
o= *_i32(a,uint32(i)+32)
p=int32(*_u8(a,uint32(b)+4))
G=base.I32_clz(p)
H=int32(base.Ui32(int32(-2147483648))>>(uint(G)%32))
if p==H{l=o
goto c
}
g=o+(p-H)*k
I=int32(*_u8(a,uint32(g)+1))
J=int32(*_u8(a,uint32(g)))
if j!=0{goto i
}
q=g+2
r=J<<16|I
j:if r==c{n=q
goto d
}
if uint32(c)<=uint32(r){l=o
goto c
}
if j!=0{goto k
}
K= -2
l:l=q+K
c:L=k<<(uint(G^31)%32)
if uint32(k)<uint32(L){goto m
}
e=l
n:R=int32(*_u8(a,uint32(e)+1))
S=int32(*_u8(a,uint32(e)))
if j!=0{goto o
}
T=e+2
U=S<<16|R
p:if U!=c{goto q
}
n=T
d:V=int32(*_u8(a,uint32(n)))
if F&2!=0{goto r
}
W=V
s:an=int32(*_i16(a,uint32(b)+6))
*_i32(a,uint32(l3))=W+an
q:Fn30821(m,i)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
f=0
goto a
f:aa= *_i32(a,uint32(b)+20)
if uint32(c)<=uint32(aa){goto h
}
goto g
b:return 0
i:ag=int32(*_u8(a,uint32(g)+3))
ah=int32(*_u8(a,uint32(g)+2))
q=g+4
r=ag|(I<<16|J<<24|ah<<8)
goto j
k:K= -4
goto l
m:s=l
N=L
t:t=int32(uint32(N)>>1)
d=s+t
O=int32(*_u8(a,uint32(d)+1))
P=int32(*_u8(a,uint32(d)))
if j!=0{goto u
}
Q=d+2
u=P<<16|O
v:if u==c{n=Q
goto d
}
if uint32(u)<uint32(c){goto w
}
v=s
x:if uint32(k)<uint32(t){s=v
N=t
goto t
}
e=v
goto n
u:ai=int32(*_u8(a,uint32(d)+3))
aj=int32(*_u8(a,uint32(d)+2))
Q=d+4
u=ai|(O<<16|P<<24|aj<<8)
goto v
w:v=d
goto x
o:ak=int32(*_u8(a,uint32(e)+3))
al=int32(*_u8(a,uint32(e)+2))
T=e+4
U=ak|(R<<16|S<<24|al<<8)
goto p
r:am=int32(*_u8(a,uint32(n)+1))
W=base.I32_extend16_s(am|V<<8)
goto s
}
func Fn31133(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var S,d,T,l,f,p,g,q,U,r,V,W,X,s,n,t int32
var u,v,w,x,o,y,z,A,Y,b,h,B,C,Z,D,i int32
var E,aa,F,c,ab,G,H,ac,I,e,J,K,ad,j,L,N int32
var ae,O,P,Q,af,R,k int32
S=m.G0
d=S-16
m.G0=d
T= *_i32(a,uint32(l2))
*_i32(a,uint32(d)+12)=0
l=l0+5
if uint32(l1)<uint32(l){k=8
goto a
}
f=int32(*_u8(a,uint32(l0)+3))
p= *_i32(a,uint32(l2)+92)
g=int32(*_u8(a,uint32(l0)+4))
q=p+g
U= *_i32(a,uint32(l2)+96)
if uint32(U)<uint32(q){goto b
}
c:n=8
t=f&n
u=4
v=f&u
w=2
x=f&16
o=f&1
y=f&w
if y!=0{goto d
}
z=o|n
e:if uint32(l1)<uint32(l+(int32(uint32(t)>>3)+int32(uint32(v)>>(uint(w)%32))+int32(uint32(x)>>(uint(u)%32))+z)*g){k=n
goto a
}
A= *_i32(a,uint32(l2)+92)
if g!=0{goto f
}
R=0
g: *_i32(a,uint32(l2)+92)=g+A
k=R
a:m.G0=d+16
return k
b:r=(q+3)& -4
V= *_i32(a,uint32(l2)+100)
W=Fn30732(m,T,36,p,r,V,d+12)
a=m.M
X=m.ExcPending
if X!=0{goto h
}
*_i32(a,uint32(l2)+100)=W
s= *_i32(a,uint32(d)+12)
if s!=0{k=s
goto a
}
*_i32(a,uint32(l2)+96)=r
goto c
h:return 0
d:z=o+9
goto e
f:Y= *_i32(a,uint32(l2)+100)
b=Y+A*36
h=l
B=g
i:C=int32(*_u8(a,uint32(h)))
if o!=0{goto j
}
D=C
i=h+1
k: *_i32(a,uint32(b))=D
E=int32(*_u8(a,uint32(i)))
if y!=0{goto l
}
F=E
c=i+1
m: *_i32(a,uint32(b+4))=F
ab=int32(*_u8(a,uint32(c)))
*_i32(a,uint32(b+8))=ab
G=int32(*_u8(a,uint32(c)+2))
H=int32(*_u8(a,uint32(c)+1))
if v!=0{goto n
}
I=H<<8|G
e=c+3
o: *_i32(a,uint32(b+20))=I
J=int32(*_u8(a,uint32(e)+1))
K=int32(*_u8(a,uint32(e)))
if t!=0{goto p
}
j=e+2
L=K<<8|J
q: *_i32(a,uint32(b+24))=L
N=int32(*_u8(a,uint32(j)))
if x!=0{goto r
}
O=N
P=j+1
s: *_i32(a,uint32(b+28))=O
Q=B-1
if Q!=0{b=b+36
h=P
B=Q
goto i
}
af= *_i32(a,uint32(d)+12)
R=af
goto g
j:Z=int32(*_u8(a,uint32(h)+1))
D=Z|C<<8
i=h+2
goto k
l:aa=int32(*_u8(a,uint32(i)+1))
F=aa|E<<8
c=i+2
goto m
n:ac=int32(*_u8(a,uint32(c)+3))
I=ac|(G<<8|H<<16)
e=c+4
goto o
p:ad=int32(*_u8(a,uint32(e)+2))
j=e+3
L=ad|(J<<8|K<<16)
goto q
r:ae=int32(*_u8(a,uint32(j)+1))
O=ae|N<<8
P=j+2
goto s
}
func Fn31279(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,R,S,T,o,v,A,B,s,t,j,q,e,k,l,f int32
var n,U,V,W,X,Y,C,Z,D,aa,b,c,d,g,h,E int32
var r,F,G,H,I,w,x,J,i,ab,K,y,ac,L,ad,ae int32
var af,N,ag,O,ah,P,ai,aj,z,ak,Q,al,am,p,an int32
u=0
R=m.G0
S=m.G4
if R-S<65536{goto g
}
T=m.G0
o=T-16
m.G0=o
v= *_i32(a,uint32(l0)+100)
A=0
*_i32(a,uint32(o)+12)=A
B=int32(*_u16(a,uint32(l0)+358))
if B==A{p=u
goto b
}
s= -1
t= *_i32(a,uint32(l0)+372)
j=t
q=u
e=s
k=s
l=s
f=s
n=u
h:U=int32(*_u16(a,uint32(j+6)))
if U!=l1{b=e
c=k
d=l
g=f
h=n
goto a
}
V=int32(*_u16(a,uint32(j+8)))
if V==0{b=e
c=k
d=l
g=f
h=n
goto a
}
W=int32(*_u16(a,uint32(j)))
switch W{case 0,2:goto i
case 1:goto j
case 3:goto k
default:b=e
c=k
d=l
g=f
h=n
}
a:E=q+1
if B!=E{j=j+20
q=E
e=b
k=c
l=d
f=g
n=h
goto h
}
if d<0{goto l
}
r=d
m:if 0<=b{goto n
}
if 0<=r{w=r
x=19968
goto d
}
I=0
if c<I{p=I
goto b
}
w=c
x=19969
d:if t==0{goto o
}
J=x
i=t+w*20
p:ab= *_i32(a,uint32(i)+16)
if ab!=0{goto e
}
K= *_i32(a,uint32(l0)+384)
y=0
ac=int32(*_u16(a,uint32(i)+8))
L=Fn30786(m,v,1,y,ac,y,o+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
*_i32(a,uint32(i)+16)=L
ae= *_i32(a,uint32(o)+12)
if ae!=0{z=L
goto f
}
af= *_i32(a,uint32(i)+12)
N=Fn30803(m,K,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
*_i32(a,uint32(o)+12)=N
O= *_i32(a,uint32(i)+16)
if N!=0{z=O
goto f
}
ah=int32(*_u16(a,uint32(i)+8))
P=Fn30801(m,K,O,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
*_i32(a,uint32(o)+12)=P
if P==0{goto e
}
aj= *_i32(a,uint32(i)+16)
z=aj
f:Fn30730(m,v,z)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
Q=0
*_u16(a,uint32(i)+8)=uint16(Q)
*_i32(a,uint32(i)+16)=Q
p=y
b: *_i32(a,uint32(l2))=p
an= *_i32(a,uint32(o)+12)
m.G0=o+16
return an
g:base.Wasm_trap_unreachable()
for{}
k:if e!= -1{goto q
}
r:D=int32(*_u16(a,uint32(j+2)))
if 10<uint32(D){b=e
c=k
d=l
g=f
h=n
goto a
}
if int32(1)<<(uint(D)%32)&1027==0{b=e
c=k
d=l
g=f
h=n
goto a
}
aa=int32(*_u16(a,uint32(j+4)))
b=q
c=k
d=l
g=f
h=base.B2i32(aa&1023==9)
goto a
j:X=int32(*_u16(a,uint32(j+4)))
if X==0{goto s
}
Y=int32(*_u16(a,uint32(j+2)))
if Y!=0{goto t
}
C=q
u:b=e
c=k
d=l
g=C
h=n
goto a
i:b=e
c=q
d=l
g=f
h=n
goto a
s:b=e
c=k
d=q
g=f
h=n
goto a
t:C=f
goto u
q:Z=int32(*_u16(a,uint32(j+4)))
if Z&1023!=9{b=e
c=k
d=l
g=f
h=n
goto a
}
goto r
l:r=g
goto m
o:p=0
goto b
n:if r<0{goto v
}
if h==0{w=r
x=19968
goto d
}
v:F=0
G=t+b*20
H=int32(*_u16(a,uint32(G)+2))
if 10<uint32(H){p=F
goto b
}
if int32(1)<<(uint(H)%32)&1027!=0{J=19969
i=G
goto p
}
p=F
goto b
e:al=m.T0[J].(func(*base.Module,int32,int32)int32)(m,i,v)
a=m.M
am=m.ExcPending
if am==0{p=al
goto b
}
c:return 0
}
func Fn31425(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,b,q,f,d,r,s,t,H,u,I,e,J,v,K,w int32
var x,y,L,h,i,z,j,k,A,g,l,n,o,p,B,C int32
var D,N,E,O,P,Q,R,S,T,c int32
var U,V,F int64
G=m.G0
b=G-16480
m.G0=b
if l0==0{goto c
}
q= *_i32(a,uint32(l1)+8)
if q&1==0{c=19
goto a
}
f=20
d= *_i32(a,uint32(l1)+4)
if d==0{c=f
goto a
}
r=int32(*_u16(a,uint32(d)+2))
if r==0{goto d
}
s=int32(*_u16(a,uint32(d)))
if s==0{goto e
}
t= *_i32(a,uint32(d)+12)
if t==0{c=f
goto a
}
H= *_i32(a,uint32(d)+4)
if H==0{c=f
goto a
}
u=1
I=int32(*_u16(a,uint32(t+s<<(uint(u)%32)-2)))
if I+u!=r{c=f
goto a
}
e= *_i32(a,uint32(l1))
J= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+uint32(_consts[124]))=J
U= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+uint32(_consts[125]))=U
V= *_i64(a,uint32(d))
*_i64(a,uint32(b)+uint32(_consts[126]))=V
if q&2!=0{goto f
}
if e==0{goto g
}
h= *_i32(a,uint32(e)+4)
if h==0{goto h
}
i= *_i32(a,uint32(e))
if i==0{goto i
}
z= *_i32(a,uint32(e)+12)
if z==0{c=6
goto a
}
F=0
*_i64(a,uint32(b)+uint32(_consts[127]))=F
*_i32(a,uint32(b)+uint32(_consts[128]))=h
*_i64(a,uint32(b)+uint32(_consts[129]))=F
j= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+uint32(_consts[130]))=j
k=0
if k<=j{goto j
}
A=k
k: *_i32(a,uint32(b)+uint32(_consts[131]))=z+A
g=i
l=h
n=k
o=0
l: *_i32(a,uint32(b)+uint32(_consts[132]))=g
if l<=o{goto m
}
if g<=n{c=0
goto a
}
p=(l-(n+o)+g)*10
if 1025<=uint32(p){goto n
}
*_i32(a,uint32(b)+uint32(_consts[133]))=b+16368
*_i32(a,uint32(b)+uint32(_consts[134]))=b
S=Fn31426(m,b+16384)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
c=S
a:m.G0=b+16480
return c
c:c=6
goto a
d:c=0
goto a
e:c=0
goto a
f:v= *_i32(a,uint32(l1)+12)
if v!=0{*_i32(a,uint32(b)+uint32(_consts[127]))=v
K= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+uint32(_consts[135]))=K
w= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(b)+uint32(_consts[129]))=w
x= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+uint32(_consts[136]))=x
y= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(b)+uint32(_consts[128]))=y
L= *_i32(a,uint32(l1)+44)
g=L
l=y
n=x
o=w
goto l
}
c=0
goto a
g:c=6
goto a
h:c=0
goto a
i:c=0
goto a
j:A=j*(i-1)
goto k
m:c=0
goto a
n:B= *_i32(a,uint32(l0))
C=0
D=Fn30786(m,B,16,C,p,C,b)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(b)+uint32(_consts[134]))=D
E= *_i32(a,uint32(b))
if E!=0{c=E
goto a
}
*_i32(a,uint32(b)+uint32(_consts[133]))=D+p<<4-16
O=Fn31426(m,b+16384)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q= *_i32(a,uint32(b)+uint32(_consts[134]))
Fn30730(m,B,Q)
a=m.M
R=m.ExcPending
if R==0{c=O
goto a
}
b:return 0
}
func Fn31469(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aw,ax,p,b,q,ay,az,aA,aB,aC,aD,x,aE,aF,aG,y int32
var z,aH,aI,aJ,r,A,B,aK,s,C,aL,aM,D,aN,E,aO int32
var F,G,aP,aQ,H,I,J,aR,aS,e,f,g,K,l,L,N int32
var c,O,aT,P,Q,aU,R,aV,S,aW,T,aX,U,aY,V,aZ int32
var W,a0,X,Y,Z,h,aa,a1,ab,a2,ac,a3,a4,a5,a6,a7 int32
var ad,a8,t,i,j,n,ae,af,d,ag,a9,ah,ai,ba,aj,bb int32
var ak,bc,al,bd,am,be,an,bf,ao,bg,ap,aq,ar,k,as,bh int32
var at,bi,au,bj,u,o,v,bk,bl,bm,bn,av,bo,bp,w int32
aw=m.G0
ax=m.G4
if aw-ax<65536{goto h
}
p=m.G0
b=p+ -64
m.G0=b
*_i32(a,uint32(b)+60)=0
q= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(l1)+72)
az= *_i32(a,uint32(l0)+16)
if ay!=az{goto i
}
if l2!=5{goto j
}
aA= *_i32(a,uint32(l1)+156)
aB=int32(*_u8(a,uint32(aA)+4))
if aB&1!=0{goto k
}
l:aF=Fn30751(m,l1,0,l3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto m
}
y=l1+76
z= *_i32(a,uint32(y))
if z==0{goto f
}
aH= *_i32(a,uint32(l1)+84)
if aH==0{goto f
}
aI=2
*_u8(a,uint32(l1)+94)=uint8(aI)
aJ=255
*_u16(a,uint32(l1)+92)=uint16(aJ)
r= *_i32(a,uint32(l0)+64)
A=r<<1
B=A+z
*_i32(a,uint32(l1)+76)=B
aK= *_i32(a,uint32(l1)+80)
s=aK+A
*_i32(a,uint32(l1)+80)=s
*_i32(a,uint32(l1)+84)=s
C=0
aL=Fn30732(m,q,s,C,B,C,p+-4)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l1)+88)=aL
D= *_i32(a,uint32(b)+60)
if D!=0{v=D
goto b
}
aN= *_i32(a,uint32(l1)+104)
E=aN+r
*_i32(a,uint32(l1)+104)=E
aO= *_i32(a,uint32(l1)+100)
F=aO-r
*_i32(a,uint32(l1)+100)=F
G= *_i32(a,uint32(l1)+156)
aP= *_i32(a,uint32(G)+4)
*_i32(a,uint32(G)+4)=aP|1
aQ= *_i32(a,uint32(l1)+76)
H=6
I=(aQ-E)<<(uint(H)%32)
J=0-F<<(uint(H)%32)
if l3!=0{goto n
}
e=I
f=J
o:g=l1+108
K=e|f
if K!=0{goto p
}
q: *_i32(a,uint32(b)+12)=8
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=y
a3= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(b)+52)=a3
a4=int32(*_u8(a,uint32(l0)+68))
*_u8(a,uint32(b)+56)=uint8(a4)
a5=int32(*_u16(a,uint32(l0)+69))
*_u16(a,uint32(b)+57)=uint16(a5)
a6= *_i32(a,uint32(l0)+52)
a7= *_i32(a,uint32(l0)+56)
ad=m.T0[a7].(func(*base.Module,int32,int32)int32)(m,a6,p+-60)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(b)+60)=ad
if K!=0{goto r
}
u=ad
s:if u!=0{v=u
goto b
}
f: *_i32(a,uint32(l1)+72)=1651078259
w=0
g:m.G0=b- -64
return w
h:base.Wasm_trap_unreachable()
for{}
b:bk= *_i32(a,uint32(l1)+156)
bl=int32(*_u8(a,uint32(bk)+4))
if bl&1==0{w=v
goto g
}
bm= *_i32(a,uint32(l1)+88)
Fn30730(m,q,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l1)+88)=0
av= *_i32(a,uint32(l1)+156)
bo= *_i32(a,uint32(av)+4)
*_i32(a,uint32(av)+4)=bo& -2
bp= *_i32(a,uint32(b)+60)
w=bp
goto g
c: *_i32(a,uint32(b)+60)=o
v=o
goto b
i:o=18
goto c
j:o=19
goto c
k:aC= *_i32(a,uint32(l1)+88)
Fn30730(m,q,aC)
a=m.M
aD=m.ExcPending
if aD==0{*_i32(a,uint32(l1)+88)=0
x= *_i32(a,uint32(l1)+156)
aE= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=aE& -2
goto l
}
a:return 0
m:o=98
goto c
n:aR= *_i32(a,uint32(l3))
aS= *_i32(a,uint32(l3)+4)
e=aS+I
f=aR+J
goto o
p:if g==0{goto d
}
l=int32(*_u16(a,uint32(g)+2))
if l==0{goto d
}
L=l&3
N= *_i32(a,uint32(g)+4)
if 4<=uint32(l){goto t
}
Z=N
u:h=Z
aa=0
v:a1= *_i32(a,uint32(h))
*_i32(a,uint32(h))=a1+f
ab=h+4
a2= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=a2+e
ac=aa+1
if ac&65535!=L{h=h+8
aa=ac
goto v
}
d:goto q
t:c=N
O=0
w:aT= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aT+f
P=4
Q=c+P
aU= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=aU+e
R=c+8
aV= *_i32(a,uint32(R))
*_i32(a,uint32(R))=aV+f
S=c+12
aW= *_i32(a,uint32(S))
*_i32(a,uint32(S))=aW+e
T=c+16
aX= *_i32(a,uint32(T))
*_i32(a,uint32(T))=aX+f
U=c+20
aY= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aY+e
V=c+24
aZ= *_i32(a,uint32(V))
*_i32(a,uint32(V))=aZ+f
W=c+28
a0= *_i32(a,uint32(W))
*_i32(a,uint32(W))=a0+e
X=c+32
Y=O+P
if Y&65535!=l&65532{c=X
O=Y
goto w
}
if L==0{goto d
}
Z=X
goto u
r:t=0
i=t-f
j=t-e
if g==t{goto e
}
n=int32(*_u16(a,uint32(g)+2))
if n==0{goto e
}
ae=n&3
af= *_i32(a,uint32(g)+4)
if 4<=uint32(n){goto x
}
ar=af
y:k=ar
as=0
z:bh= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bh+i
at=k+4
bi= *_i32(a,uint32(at))
*_i32(a,uint32(at))=bi+j
au=as+1
if au&65535!=ae{k=k+8
as=au
goto z
}
e:bj= *_i32(a,uint32(b)+60)
u=bj
goto s
x:d=af
ag=0
A:a9= *_i32(a,uint32(d))
*_i32(a,uint32(d))=a9+i
ah=4
ai=d+ah
ba= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=ba+j
aj=d+8
bb= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=bb+i
ak=d+12
bc= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=bc+j
al=d+16
bd= *_i32(a,uint32(al))
*_i32(a,uint32(al))=bd+i
am=d+20
be= *_i32(a,uint32(am))
*_i32(a,uint32(am))=be+j
an=d+24
bf= *_i32(a,uint32(an))
*_i32(a,uint32(an))=bf+i
ao=d+28
bg= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=bg+j
ap=d+32
aq=ag+ah
if aq&65535!=n&65532{d=ap
ag=aq
goto A
}
if ae==0{goto e
}
ar=ap
goto y
}
func Fn31639(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,aC,G,aD,aE,q,r,H,I,J,h,K,i,j,L int32
var aF,aG,N,O,s,aH,aI,P,Q,t,u,v,R,w,S,x int32
var T,y,U,aJ,aK,V,W,k,l,g,c,X,z,Y,A,Z int32
var aa,aL,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,B,al,e,am int32
var f,an,aM,ao,n,C,aN,o,ap,aq,aO,ar,as,aP,at,au int32
var av,aw,D,aQ,ax,ay,p,aR,E,F,aS,az,aA,aB int32
d= *_i32(a,uint32(l1))
b= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(l2)+4)
if aC<b{goto f
}
g:aE= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=b
q= *_i32(a,uint32(l2)+12)
r= *_i32(a,uint32(l0)+12)
if d<=0{goto h
}
I= *_i32(a,uint32(l1)+12)
J=0
if d!=1{goto i
}
x=r
T=J
y=q
U=I
j:aJ= *_i32(a,uint32(x))
aK= *_i32(a,uint32(U))
V=aJ-(T+aK)
*_i32(a,uint32(y))=V&268435455
W=4
k=x+W
l=int32(uint32(V)>>31)
g=y+W
c=d
a:if b<=c{D=g
goto b
}
X=(b-c)&3
if X==0{goto k
}
z=k
Y=l
A=g
Z=c
aa=X
l:aL= *_i32(a,uint32(z))
ab=aL-Y
*_i32(a,uint32(A))=ab&268435455
ac=1
ad=Z+ac
ae=4
af=A+ae
ag=z+ae
ah=int32(uint32(ab)>>31)
ai=aa-ac
if ai!=0{z=ag
Y=ah
A=af
Z=ad
aa=ai
goto l
}
aj=ag
ak=ah
B=af
al=ad
m:if 4294967292<uint32(c-b){D=B
goto b
}
e=aj
am=ak
f=B
an=b-al
n:aM= *_i32(a,uint32(e))
ao=aM-am
n=268435455
*_i32(a,uint32(f))=ao&n
C=4
aN= *_i32(a,uint32(e+C))
o=31
ap=aN+ao>>(uint(o)%32)
*_i32(a,uint32(f+C))=ap&n
aq=8
aO= *_i32(a,uint32(e+aq))
ar=aO+ap>>(uint(o)%32)
*_i32(a,uint32(f+aq))=ar&n
as=12
aP= *_i32(a,uint32(e+as))
at=aP+ar>>(uint(o)%32)
*_i32(a,uint32(f+as))=at&n
au=16
av=f+au
aw=an-C
if aw!=0{e=e+au
am=int32(uint32(at)>>(uint(o)%32))
f=av
an=aw
goto n
}
D=av
b:aQ= *_i32(a,uint32(l2))
ax=aE-aQ
if ax<=0{goto c
}
ay=ax<<2
if ay==0{goto c
}
base.MemoryFill(m,D,int32(0),ay)
c:p= *_i32(a,uint32(l2))
if 0<p{goto o
}
if p!=0{goto d
}
e: *_i32(a,uint32(l2)+8)=0
d:aB=0
p:return aB
f:G=Fn31607(m,l2,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto q
}
if G!=0{aB=G
goto p
}
goto g
q:return 0
h:H=0
k=r
l=H
g=q
c=H
goto a
i:h=r
K=J
i=q
j=I
L=d&2147483646
r:aF= *_i32(a,uint32(h))
aG= *_i32(a,uint32(j))
N=aF-(K+aG)
O=268435455
*_i32(a,uint32(i))=N&O
s=4
aH= *_i32(a,uint32(h+s))
aI= *_i32(a,uint32(j+s))
P=31
Q=aH-(aI+int32(uint32(N)>>(uint(P)%32)))
*_i32(a,uint32(i+s))=Q&O
t=int32(uint32(Q)>>(uint(P)%32))
u=8
v=i+u
R=j+u
w=h+u
S=L-2
if S!=0{h=w
K=t
i=v
j=R
L=S
goto r
}
if d&1==0{k=w
l=t
g=v
c=d
goto a
}
x=w
T=t
y=v
U=R
goto j
k:aj=k
ak=l
B=g
al=c
goto m
o:aR= *_i32(a,uint32(l2)+12)
E=aR+p<<2-4
F=p+1
s:aS= *_i32(a,uint32(E))
if aS!=0{goto d
}
*_i32(a,uint32(l2))=F-2
az=1
aA=F-az
if az<aA{E=E-4
F=aA
goto s
}
goto e
goto e
}
func Fn31919(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,k,h,A,s,B,c,C,t,D,E,F,p,l int32
var G,n,H,u,i,I,J,K,L,f,d,e,g,b,N,v int32
var o,O,P,Q,R,S,T,U,q,V,W,X,w,Y,Z,aa int32
var ab int32
var j,r int64
_,_,_=E,K,T
x=m.G0
y=m.G4
if x-y<65536{goto d
}
z=m.G0
k=z-16
m.G0=k
h=Fn32759(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
s=0
*_i32(a,uint32(h)+112)=s
*_i32(a,uint32(h))=25838692
B= *_i32(a,uint32(l1)+112)
if B==s{goto b
}
c=Fn34278(m,4144)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if c==0{goto e
}
t=8
D= *_i32(a,uint32(l1)+112)
E=Fn31920(m,c+t,D+t)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i64(a,uint32(c)+760)=0
*_i32(a,uint32(c)+756)=2
p=0
*_i32(a,uint32(c)+744)=p
l=c+768
G=17
*_u8(a,uint32(l)+10)=uint8(G)
*_u16(a,uint32(l)+8)=uint16(p)
*_i32(a,uint32(l)+4)=p
*_i32(a,uint32(l))=25849780
n=c+780
H=17
*_u8(a,uint32(n)+10)=uint8(H)
u=0
*_u16(a,uint32(n)+8)=uint16(u)
*_i32(a,uint32(n)+4)=u
*_i32(a,uint32(n))=25849780
i=0
*_u8(a,uint32(c)+860)=uint8(i)
*_i32(a,uint32(c)+840)= -2
I=65533
*_u16(a,uint32(c)+828)=uint16(I)
*_i32(a,uint32(c)+824)=4
*_i32(a,uint32(c)+816)=i
*_i32(a,uint32(c)+792)=i
j=0
*_i64(a,uint32(c)+920)=j
*_u16(a,uint32(c)+916)=uint16(i)
*_i64(a,uint32(c)+908)=j
*_i32(a,uint32(c)+884)=2
*_u8(a,uint32(c)+880)=uint8(i)
*_i64(a,uint32(c)+872)=38654705671
*_i64(a,uint32(c)+864)=j
J=65535
*_u16(a,uint32(c)+852)=uint16(J)
*_i64(a,uint32(c)+888)=j
*_i64(a,uint32(c)+896)=j
*_u16(a,uint32(c)+904)=uint16(i)
*_i64(a,uint32(c)+928)=12884901888
K=Fn34399(m,c+936)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r=0
*_i64(a,uint32(c)+992)=r
*_i64(a,uint32(c)+984)=r
*_i64(a,uint32(c)+976)=r
f=1
*_u8(a,uint32(c)+1266)=uint8(f)
d=2
*_u16(a,uint32(c)+1204)=uint16(d)
e=26254004
*_i32(a,uint32(c)+1200)=e
*_u16(a,uint32(c)+1140)=uint16(d)
*_i32(a,uint32(c)+1136)=e
*_u16(a,uint32(c)+1076)=uint16(d)
*_i32(a,uint32(c)+1072)=e
*_u16(a,uint32(c)+1012)=uint16(d)
*_i32(a,uint32(c)+1008)=e
g=25857024
*_i32(a,uint32(c)+1004)=g
b=c+1268
*_u8(a,uint32(b)+2116)=uint8(f)
*_u8(a,uint32(b)+2114)=uint8(f)
*_u16(a,uint32(b)+2052)=uint16(d)
*_u16(a,uint32(b)+1988)=uint16(d)
*_u16(a,uint32(b)+1924)=uint16(d)
*_u16(a,uint32(b)+1860)=uint16(d)
*_u8(a,uint32(b)+1850)=uint8(f)
*_u16(a,uint32(b)+1788)=uint16(d)
*_u16(a,uint32(b)+1724)=uint16(d)
*_u16(a,uint32(b)+1660)=uint16(d)
*_u16(a,uint32(b)+1596)=uint16(d)
*_u8(a,uint32(b)+1586)=uint8(f)
*_u16(a,uint32(b)+1524)=uint16(d)
*_u16(a,uint32(b)+1460)=uint16(d)
*_u16(a,uint32(b)+1396)=uint16(d)
*_u16(a,uint32(b)+1332)=uint16(d)
*_u8(a,uint32(b)+1322)=uint8(f)
*_u16(a,uint32(b)+1260)=uint16(d)
*_u16(a,uint32(b)+1196)=uint16(d)
*_u16(a,uint32(b)+1132)=uint16(d)
*_u16(a,uint32(b)+1068)=uint16(d)
*_u8(a,uint32(b)+1058)=uint8(f)
*_u16(a,uint32(b)+996)=uint16(d)
*_u16(a,uint32(b)+932)=uint16(d)
*_u16(a,uint32(b)+868)=uint16(d)
*_u16(a,uint32(b)+804)=uint16(d)
*_u8(a,uint32(b)+794)=uint8(f)
*_u16(a,uint32(b)+732)=uint16(d)
*_u16(a,uint32(b)+668)=uint16(d)
*_u16(a,uint32(b)+604)=uint16(d)
*_u16(a,uint32(b)+540)=uint16(d)
*_u8(a,uint32(b)+530)=uint8(f)
*_u16(a,uint32(b)+468)=uint16(d)
*_u16(a,uint32(b)+404)=uint16(d)
*_u16(a,uint32(b)+340)=uint16(d)
*_u16(a,uint32(b)+276)=uint16(d)
*_u8(a,uint32(b)+266)=uint8(f)
*_u16(a,uint32(b)+204)=uint16(d)
*_u16(a,uint32(b)+140)=uint16(d)
*_u16(a,uint32(b)+76)=uint16(d)
*_u16(a,uint32(b)+12)=uint16(d)
*_i32(a,uint32(b)+2048)=e
*_i32(a,uint32(b)+1984)=e
*_i32(a,uint32(b)+1920)=e
*_i32(a,uint32(b)+1856)=e
*_i32(a,uint32(b)+1852)=g
*_i32(a,uint32(b)+1784)=e
*_i32(a,uint32(b)+1720)=e
*_i32(a,uint32(b)+1656)=e
*_i32(a,uint32(b)+1592)=e
*_i32(a,uint32(b)+1588)=g
*_i32(a,uint32(b)+1520)=e
*_i32(a,uint32(b)+1456)=e
*_i32(a,uint32(b)+1392)=e
*_i32(a,uint32(b)+1328)=e
*_i32(a,uint32(b)+1324)=g
*_i32(a,uint32(b)+1256)=e
*_i32(a,uint32(b)+1192)=e
*_i32(a,uint32(b)+1128)=e
*_i32(a,uint32(b)+1064)=e
*_i32(a,uint32(b)+1060)=g
*_i32(a,uint32(b)+992)=e
*_i32(a,uint32(b)+928)=e
*_i32(a,uint32(b)+864)=e
*_i32(a,uint32(b)+800)=e
*_i32(a,uint32(b)+796)=g
*_i32(a,uint32(b)+728)=e
*_i32(a,uint32(b)+664)=e
*_i32(a,uint32(b)+600)=e
*_i32(a,uint32(b)+536)=e
*_i32(a,uint32(b)+532)=g
*_i32(a,uint32(b)+464)=e
*_i32(a,uint32(b)+400)=e
*_i32(a,uint32(b)+336)=e
*_i32(a,uint32(b)+272)=e
*_i32(a,uint32(b)+268)=g
*_i32(a,uint32(b)+200)=e
*_i32(a,uint32(b)+136)=e
*_i32(a,uint32(b)+72)=e
*_i32(a,uint32(b)+8)=e
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=25857168
*_i32(a,uint32(c)+3388)=0
Fn32438(m,c+3392)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
v=0
*_u8(a,uint32(c)+uint32(_consts[137]))=uint8(v)
*_i32(a,uint32(h)+112)=c
*_i32(a,uint32(k)+12)=v
o=Fn34278(m,2436)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if o!=0{goto f
}
g:q= *_i32(a,uint32(c)+744)
if q!=0{goto h
}
i: *_i32(a,uint32(c)+744)=o
if o==0{goto j
}
Fn31908(m,h,k+12)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=k+16
return h
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e: *_i32(a,uint32(h)+112)=0
goto b
f:P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(P)+156)
R=m.T0[Q].(func(*base.Module,int32)int32)(m,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn31892(m,o,R)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto g
h:V= *_i32(a,uint32(q))
W= *_i32(a,uint32(V)+4)
m.T0[W].(func(*base.Module,int32))(m,q)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto i
j:w= *_i32(a,uint32(h)+112)
if w!=0{goto k
}
c: *_i32(a,uint32(h)+112)=0
goto b
k:Y=Fn31909(m,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn33742(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
goto c
}
func Fn32592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ao,b,ap,aq,ar,as,at,D,au,av,aw,ax,ay,az,aA,E int32
var aB,aC,aD,aE,aF,aG,aH,F,aI,G,aJ,aK,aL,aM,aN,aO int32
var H,aP,I,aQ,J,K,aR,c,o,aS,L,h,N,aT,p,i int32
var q,O,P,Q,d,aU,R,j,aV,r,s,S,T,t,U,u int32
var V,W,X,Y,Z,e,aW,aX,aY,aZ,v,a0,aa,k,ab,a1 int32
var w,l,x,ac,ad,ae,f,a2,af,n,a3,y,z,ag,ah,A int32
var ai,B,aj,ak,al,am,an,g,a4,a5,a6,a7,a8 int32
var a9,ba,C int64
_,_,_,_,_,_,_=az,aG,aJ,aM,aX,a5,a7
ao=m.G0
b=ao-96
m.G0=b
ap= *_i32(a,uint32(l4))
if 0<ap{goto e
}
aq= *(*int32)(unsafe.Add(a,_consts[138]))
if aq==2{goto f
}
ar=Fn35370(m,28248060)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto f
}
Fn33793(m,2,21007)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
D=Fn34278(m,152)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if D!=0{goto i
}
*(*int32)(unsafe.Add(a,_consts[139]))=0
j:E=Fn34278(m,152)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if E==0{goto k
}
*_i32(a,uint32(b)+92)=15
*_i32(a,uint32(b)+88)=25857624
aC=2
*_u16(a,uint32(b)+28)=uint16(aC)
*_i32(a,uint32(b)+24)=26254004
ba= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=ba
Fn35561(m,b+24,b+8)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn35481(m,E,b+24,l4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[140]))=aE
aG=Fn35521(m,b+24)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
F= *(*int32)(unsafe.Add(a,_consts[139]))
if F==0{goto g
}
aI= *(*int32)(unsafe.Add(a,_consts[140]))
if aI!=0{goto l
}
g:G=7
*_i32(a,uint32(l4))=G
H=G
m: *(*int32)(unsafe.Add(a,_consts[141]))=H
Fn35371(m,28248060)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
n:aQ= *_i32(a,uint32(l4))
if 0<aQ{goto e
}
J=0
K=base.B2i32(l2!=J)
aR= *_i32(a,uint32(l4))
if J<aR{goto o
}
if l3==1{goto p
}
c=l1+K<<6+2232
h:o=0
aS= *_i32(a,uint32(c)+8)
L=int32(*_i16(a,uint32(c)+4))
if L<o{goto q
}
h=L>>5
r:N=int32(*_u16(a,uint32(c)+4))
if N&1!=0{e=255
goto b
}
aT= *_i32(a,uint32(c)+8)
p=base.I32_extend16_s(N)
if p<0{goto s
}
i=p>>5
t:if o<i{goto u
}
q=i
v:O=i-q
if h<O{goto w
}
P=O
x:Q=0
if Q<=h{goto y
}
d=Q
z:aU= *_i32(a,uint32(c)+16)
R=25857604
j=Fn35766(m,25857604)
a=m.M
aV=base.B2i32(d<j)
r=base.B2i32(j<d)-aV
if d<j{goto A
}
s=j
B:if s<=0{e=r
goto b
}
if p&2!=0{goto C
}
S=aU
D:T=q<<1+S
if T==R{e=r
goto b
}
t=T
U=s+1
u=R
E:V=int32(*_u16(a,uint32(t)))
W=int32(*_u16(a,uint32(u)))
if V==W{goto F
}
e=int32(uint32(V-W)>>15)|1
b: *_i32(a,uint32(b)+4)=25857604
if base.I32_extend8_s(e)!=0{goto G
}
aW= *(*int32)(unsafe.Add(a,_consts[139]))
aX=Fn35408(m,l0,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
c:m.G0=b+96
return
G:v=0
a0= *_i32(a,uint32(c)+8)
aa=int32(*_i16(a,uint32(c)+4))
if aa<v{goto H
}
k=aa>>5
I:ab=int32(*_u16(a,uint32(c)+4))
if ab&1!=0{g=255
goto d
}
a1= *_i32(a,uint32(c)+8)
w=base.I32_extend16_s(ab)
if w<0{goto J
}
l=w>>5
K:if v<l{goto L
}
x=l
M:ac=l-x
if k<ac{goto N
}
ad=ac
O:ae=0
if ae<=k{goto P
}
f=ae
Q:a2= *_i32(a,uint32(c)+16)
af=25857624
n=Fn35766(m,25857624)
a=m.M
a3=base.B2i32(f<n)
y=base.B2i32(n<f)-a3
if f<n{goto R
}
z=n
S:if z<=0{g=y
goto d
}
if w&2!=0{goto T
}
ag=a2
U:ah=x<<1+ag
if ah==af{g=y
goto d
}
A=ah
ai=z+1
B=af
V:aj=int32(*_u16(a,uint32(A)))
ak=int32(*_u16(a,uint32(B)))
if aj==ak{goto W
}
g=int32(uint32(aj-ak)>>15)|1
d: *_i32(a,uint32(b))=25857624
if base.I32_extend8_s(g)==0{goto X
}
a7=Fn35481(m,l0,c,l4)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto c
e:C=0
*_i64(a,uint32(l0)+24)=C
aZ=0
*_u8(a,uint32(l0)+20)=uint8(aZ)
*_i64(a,uint32(l0)+12)=4294967321
*_i64(a,uint32(l0)+32)=C
*_i64(a,uint32(l0)+40)=C
*_i64(a,uint32(l0)+48)=4785074604081152
*_i32(a,uint32(l0)+8)=l0+52
*_i32(a,uint32(l0)+4)=26253776
*_i32(a,uint32(l0))=26253720
goto c
f:I= *(*int32)(unsafe.Add(a,_consts[141]))
if I<=0{goto n
}
*_i32(a,uint32(l4))=I
goto e
a:return
i: *_i32(a,uint32(b)+92)=9
*_i32(a,uint32(b)+88)=25857604
av=2
*_u16(a,uint32(b)+28)=uint16(av)
*_i32(a,uint32(b)+24)=26254004
a9= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+16)=a9
Fn35561(m,b+24,b+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35481(m,D,b+24,l4)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[139]))=ax
az=Fn35521(m,b+24)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto j
l:aJ=Fn35455(m,F)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *(*int32)(unsafe.Add(a,_consts[140]))
aM=Fn35455(m,aL)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(l4))
H=aO
goto m
k: *(*int32)(unsafe.Add(a,_consts[140]))=0
goto g
o:c=l1+1860
goto h
p:c=l1+K<<6+2040
goto h
q:h=aS
goto r
s:i=aT
goto t
u:q=o
goto v
w:P=h
goto x
y:d=P
goto z
A:s=d
goto B
C:S=c+6
goto D
F:X=2
Y=1
Z=U-Y
if Y<Z{t=t+X
U=Z
u=u+X
goto E
}
e=r
goto b
H:k=a0
goto I
J:l=a1
goto K
L:x=v
goto M
N:ad=k
goto O
P:f=ad
goto Q
R:z=f
goto S
T:ag=c+6
goto U
W:al=2
am=1
an=ai-am
if am<an{A=A+al
ai=an
B=B+al
goto V
}
g=y
goto d
X:a4= *(*int32)(unsafe.Add(a,_consts[140]))
a5=Fn35408(m,l0,a4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto c
goto c
}
func Fn32683(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var r,Q,R,S,b,T,U,V,W,d,X,Y,Z,aa,ab,ac int32
var ad,ae,s,t,g,h,u,v,i,af,ag,ah,ai,w,x,aj int32
var j,k,y,z,A,c,ak,al,B,am,l,C,an,D,ao,ap int32
var aq,e,E,n,F,ar,as,G,o,H,at,au,I,av,p,J int32
var aw,K,ax,ay,az,f,L,q,N,aA,aB,O,P int32
_,_,_,_=ao,ar,ax,aA
r=0
Q=m.G0
R=m.G4
if Q-R<65536{goto g
}
S=m.G0
b=S-16
m.G0=b
if l2==1{goto h
}
d=r
i:X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(X)+28)
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{g=r
h=l1
goto b
}
if l2==2{goto j
}
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(ab)+32)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
s=ad&(l3|d)
if s!=0{goto k
}
t=0
l:g=t
h=l1&(s^1)
b:if l1!=0{goto m
}
u=g
n:if l4!=8{goto o
}
v=0
p:i=u|v
af= *_i32(a,uint32(l0))
ag= *_i32(a,uint32(af)+12)
ah=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,l0,i)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
w=int32(*_u16(a,uint32(l7)+4))
if w&1!=0{goto q
}
x=w&30
r: *_u16(a,uint32(l7)+4)=uint16(x)
aj=base.B2i32(l2==2)
j=(aj|(l3|d))&h
k=ah+j
if k<=0{goto c
}
if l2==2{goto s
}
y=25858940
t:if d!=0{goto u
}
z=y
v:if d!=0{goto w
}
A=25858900
x:if l3!=0{goto y
}
c=A
z:if j==0{goto A
}
B:l=0
C:C=l+2
an=int32(*_u16(a,uint32(c+l)))
if an!=0{l=C
goto C
}
D=int32(*_u16(a,uint32(c)))
if(C-2)>>1==1{e=D
goto d
}
*_u16(a,uint32(b)+12)=uint16(D)
ao=Fn35502(m,l7,b+12,0,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u16(a,uint32(c)+2))
e=aq
d:if e&65535==37{goto D
}
E=e
E:if l5!=0{goto F
}
n=e
G:if n&65535==164{goto H
}
F=0
I:if F==0{goto J
}
K:if k==1{goto c
}
G=1
o=j^G
H=k-G
L:at= *_i32(a,uint32(l0))
au= *_i32(a,uint32(at)+8)
I=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,o)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if I!=45{f=I
goto e
}
p=0
M:J=p+2
aw=int32(*_u16(a,uint32(c+p)))
if aw!=0{p=J
goto M
}
K=int32(*_u16(a,uint32(c)))
if(J-2)>>1==1{f=K
goto e
}
*_u16(a,uint32(b)+12)=uint16(K)
ax=Fn35502(m,l7,b+12,0,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u16(a,uint32(c)+2))
f=az
e:if f&65535==37{goto N
}
L=f
O:if l5!=0{goto P
}
q=f
Q:if q&65535==164{goto R
}
N=0
S:if N==0{goto T
}
f:O=1
P=H-O
if P!=0{o=o+O
H=P
goto L
}
c:m.G0=b+16
return
g:base.Wasm_trap_unreachable()
for{}
h:T= *_i32(a,uint32(l0))
U= *_i32(a,uint32(T)+24)
V=m.T0[U].(func(*base.Module,int32)int32)(m,l0)
a=m.M
W=m.ExcPending
if W==0{d=V^1
goto i
}
a:return
j:g=512
h=0
goto b
k:t=512
goto l
m:u=g|256
goto n
o:v=l4
goto p
q:x=2
goto r
s:y=25858934
goto t
u:z=25858928
goto v
w:A=25858904
goto x
y:c=z
goto z
A:ak= *_i32(a,uint32(l0))
al= *_i32(a,uint32(ak)+8)
B=m.T0[al].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if B!=45{e=B
goto d
}
goto B
D:E=8240
goto E
F:n=E
goto G
H:F=l6
goto I
J: *_u16(a,uint32(b)+14)=uint16(n)
ar=Fn35502(m,l7,b+14,0,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto K
N:L=8240
goto O
P:q=L
goto Q
R:N=l6
goto S
T: *_u16(a,uint32(b)+14)=uint16(q)
aA=Fn35502(m,l7,b+14,0,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto f
goto f
}
func Fn33836(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var B,ap,c,aq,J,ar,as,at,au,K,av,b,aw,C,d,ax int32
var ay,L,i,az,aA,aB,aC,aD,aE,aF,w,s,aG,D,aH,j int32
var aI,aJ,N,k,aK,aL,l,aM,aN,aO,aP,aQ,aR,x,aS,g int32
var O,P,aT,aU,aV,aW,Q,R,S,T,U,aX,t,n,V,y int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,W,a7,e,f,a8,a9,X int32
var o,ba,bb,bc,bd,be,bf,bg,z,u,bh,E,bi,p,bj,bk int32
var Y,q,bl,bm,r,bn,bo,bp,bq,br,bs,A,bt,h,Z,aa int32
var bu,bv,bw,bx,ab,ac,ad,ae,af,by,v,F,bz,bA,bB,bC int32
var bD,bE,ag,bF,bG,bH,bI,ah,ai,bJ,aj,ak,G,bK,al,H int32
var bL,am,an,bM,bN,bO,I,bP,bQ,ao int32
_,_,_,_,_,_,_=aZ,a2,a4,bA,bC,bN,bP
B=0
ap=m.G0
c=ap+ -64
m.G0=c
aq= *_i32(a,uint32(l1))
if aq<=B{goto s
}
ao=B
t:m.G0=c- -64
return ao
s:J= *_i32(a,uint32(l0)+376)
ar= *_i32(a,uint32(J)+24)
as=m.T0[ar].(func(*base.Module,int32,int32)int32)(m,J,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l0)+388)=as
au=2
*_u16(a,uint32(c)+4)=uint16(au)
*_i32(a,uint32(c))=26254004
K=B
u:av= *_i32(a,uint32(l0)+376)
b=Fn35276(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if b<0{goto l
}
C=0
d= *_i32(a,uint32(l0)+396)
ax=int32(*_u16(a,uint32(d)+4))
if uint32(b)<uint32(ax){y=C
goto f
}
if uint32(b)<=65535{goto v
}
w:if b&-1024!=55296{goto x
}
D=1
aH=int32(*_u16(a,uint32(d)+22))
if uint32(D)<uint32(aH){g=D
goto d
}
j=D
y:aI=int32(*_u16(a,uint32(d)+30))
if uint32(aI)<=uint32(j){t=0
goto b
}
aJ=int32(*_u16(a,uint32(d)+26))
if uint32(aJ)<=uint32(j){g=j
goto d
}
N=j&6
if 3<=uint32(N){goto z
}
n=int32(uint32(N)>>1)
m:V=int32(uint32(n)>>8)
if V!=0{goto A
}
y=n
f:aY=int32(*_u16(a,uint32(c)+4))
if uint32(aY)<=31{goto B
}
a1= *_i32(a,uint32(l0)+376)
a2=Fn35277(m,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
l:bK= *_i32(a,uint32(c)+8)
al=int32(*_i16(a,uint32(c)+4))
if al<0{goto C
}
H=al>>5
D:bL= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+392)=H+bL
am=1
an= *_i32(a,uint32(l0)+376)
bM= *_i32(a,uint32(an)+28)
bN=m.T0[bM].(func(*base.Module,int32,int32,int32)int32)(m,an,0-H,am)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(l0)+380)=2
I=am
n:bP=Fn35521(m,c)
a=m.M
bQ=m.ExcPending
if bQ==0{ao=I
goto t
}
a:return 0
o:if G&255!=0{K=G
goto u
}
goto l
A:a4=Fn35532(m,c,b)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if uint32(V)<uint32(K&255){goto p
}
switch n-33154{case 0,2:goto p
default:G=n
goto o
}
v:ay= *_i32(a,uint32(d)+40)
L=int32(*_u8(a,uint32(ay+int32(uint32(b)>>8))))
if L==0{y=C
goto f
}
if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&L==0{y=C
goto f
}
goto w
b:n=t
goto m
d:O=0
P=g&65535
aT=int32(*_u16(a,uint32(d)+10))
if uint32(P)<=uint32(aT){t=O
goto b
}
aU=int32(*_u16(a,uint32(d)+12))
if P==aU|1{t=O
goto b
}
aV= *_i32(a,uint32(d)+36)
aW=int32(*_u16(a,uint32(d)+22))
Q=int32(*_u16(a,uint32(d)+26))
if uint32(g&65535)<uint32(Q){goto E
}
R=aW+(g-Q)
F:S=aV+R&65534
T=int32(*_u16(a,uint32(S)))
U=int32(uint32(T)>>8)
if T&128==0{t=U
goto b
}
aX=int32(*_u8(a,uint32(S-1)))
t=aX<<8|U
goto b
x:i= *_i32(a,uint32(d)+32)
az= *_i32(a,uint32(i)+4)
if uint32(b)<=65535{goto G
}
if uint32(b)<=1114111{goto H
}
aF= *_i32(a,uint32(i)+12)
w=aF-1
g:s=int32(*_u16(a,uint32(az+w<<1)))
aG=int32(*_u16(a,uint32(d)+22))
if uint32(s)<uint32(aG){g=s
goto d
}
if uint32(s)<64512{j=s
goto y
}
n=int32(uint32(s)>>1)&255*257
goto m
G:aA= *_i32(a,uint32(i))
aB=int32(*_u16(a,uint32(aA+int32(uint32(b)>>5)&134217726)))
w=aB+b&63
goto g
H:aC= *_i32(a,uint32(i)+16)
if!(aC<=b){aE=Fn35190(m,i,b)
a=m.M
w=aE
goto g
}
aD= *_i32(a,uint32(i)+12)
w=aD-2
goto g
z:k= *_i32(a,uint32(d)+32)
aK= *_i32(a,uint32(k)+4)
aL=int32(*_u16(a,uint32(d)+24))
l=b+int32(uint32(j)>>3)-aL
if uint32(l)<=65535{goto I
}
if uint32(l)<=1114111{goto J
}
aR= *_i32(a,uint32(k)+12)
x=aR-1
h:aS=int32(*_u16(a,uint32(aK+x<<1)))
g=aS
goto d
I:aM= *_i32(a,uint32(k))
aN=int32(*_u16(a,uint32(aM+int32(uint32(l)>>5)&134217726)))
x=aN+l&63
goto h
J:aO= *_i32(a,uint32(k)+16)
if!(aO<=l){aQ=Fn35190(m,k,l)
a=m.M
x=aQ
goto h
}
aP= *_i32(a,uint32(k)+12)
x=aP-2
goto h
E:R=g
goto F
B:aZ=Fn35532(m,c,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
G=y
goto o
p:a6= *_i32(a,uint32(l0)+376)
W=Fn35276(m,a6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if W<0{goto q
}
e=W
K:f= *_i32(a,uint32(l0)+396)
a8=int32(*_u16(a,uint32(f)+4))
if uint32(e)<uint32(a8){goto i
}
if uint32(e)<=65535{goto L
}
M:if e&-1024!=55296{goto N
}
E=1
bi=int32(*_u16(a,uint32(f)+22))
if uint32(E)<uint32(bi){h=E
goto e
}
p=E
O:bj=int32(*_u16(a,uint32(f)+30))
if uint32(bj)<=uint32(p){v=0
goto c
}
bk=int32(*_u16(a,uint32(f)+26))
if uint32(bk)<=uint32(p){h=p
goto e
}
Y=p&6
if 3<=uint32(Y){goto P
}
F=int32(uint32(Y)>>1)
r:if 255<uint32(F){goto Q
}
i:bz= *_i32(a,uint32(l0)+376)
bA=Fn35277(m,bz)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
q:bG= *_i32(a,uint32(l0)+396)
Fn34559(m,bG,c,l0+400,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(l1))
if 0<bI{I=0
goto n
}
*_i32(a,uint32(l0)+380)=3
ah= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+384)=ah
ai=0
*_i32(a,uint32(l0)+388)=ai
bJ= *_i32(a,uint32(c)+8)
aj=int32(*_i16(a,uint32(c)+4))
if aj<ai{goto R
}
ak=aj>>5
S: *_i32(a,uint32(l0)+392)=ah+ak
I=1
goto n
Q:bC=Fn35532(m,c,e)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE= *_i32(a,uint32(l0)+376)
ag=Fn35276(m,bE)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if 0<=ag{e=ag
goto K
}
goto q
L:a9= *_i32(a,uint32(f)+40)
X=int32(*_u8(a,uint32(a9+int32(uint32(e)>>8))))
if X==0{goto i
}
if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&X==0{goto i
}
goto M
c:F=v
goto r
e:Z=0
aa=h&65535
bu=int32(*_u16(a,uint32(f)+10))
if uint32(aa)<=uint32(bu){v=Z
goto c
}
bv=int32(*_u16(a,uint32(f)+12))
if aa==bv|1{v=Z
goto c
}
bw= *_i32(a,uint32(f)+36)
bx=int32(*_u16(a,uint32(f)+22))
ab=int32(*_u16(a,uint32(f)+26))
if uint32(h&65535)<uint32(ab){goto T
}
ac=bx+(h-ab)
U:ad=bw+ac&65534
ae=int32(*_u16(a,uint32(ad)))
af=int32(uint32(ae)>>8)
if ae&128==0{v=af
goto c
}
by=int32(*_u8(a,uint32(ad-1)))
v=by<<8|af
goto c
N:o= *_i32(a,uint32(f)+32)
ba= *_i32(a,uint32(o)+4)
if uint32(e)<=65535{goto V
}
if uint32(e)<=1114111{goto W
}
bg= *_i32(a,uint32(o)+12)
z=bg-1
j:u=int32(*_u16(a,uint32(ba+z<<1)))
bh=int32(*_u16(a,uint32(f)+22))
if uint32(u)<uint32(bh){h=u
goto e
}
if uint32(u)<64512{p=u
goto O
}
F=int32(uint32(u)>>1)&255*257
goto r
V:bb= *_i32(a,uint32(o))
bc=int32(*_u16(a,uint32(bb+int32(uint32(e)>>5)&134217726)))
z=bc+e&63
goto j
W:bd= *_i32(a,uint32(o)+16)
if!(bd<=e){bf=Fn35190(m,o,e)
a=m.M
z=bf
goto j
}
be= *_i32(a,uint32(o)+12)
z=be-2
goto j
P:q= *_i32(a,uint32(f)+32)
bl= *_i32(a,uint32(q)+4)
bm=int32(*_u16(a,uint32(f)+24))
r=e+int32(uint32(p)>>3)-bm
if uint32(r)<=65535{goto X
}
if uint32(r)<=1114111{goto Y
}
bs= *_i32(a,uint32(q)+12)
A=bs-1
k:bt=int32(*_u16(a,uint32(bl+A<<1)))
h=bt
goto e
X:bn= *_i32(a,uint32(q))
bo=int32(*_u16(a,uint32(bn+int32(uint32(r)>>5)&134217726)))
A=bo+r&63
goto k
Y:bp= *_i32(a,uint32(q)+16)
if!(bp<=r){br=Fn35190(m,q,r)
a=m.M
A=br
goto k
}
bq= *_i32(a,uint32(q)+12)
A=bq-2
goto k
T:ac=h
goto U
R:ak=bJ
goto S
C:H=bK
goto D
}
func Fn33838(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,h,r,P,b,Q,s,R,t,S,i,T,u,U int32
var v,V,W,X,Y,Z,w,aa,j,ab,x,ac,ad,ae,af,ag int32
var ah,y,ai,z,aj,e,ak,A,B,k,al,l,n,am,o,C int32
var c,D,E,F,d,p,G,an,H,ao,q,ap,aq,I,J,ar int32
var as,at,au,av,aw,K,g,f,ax int32
_,_,_=W,ad,au
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
m.G0=O-32
f:h= *_i32(a,uint32(l0)+380)
switch h{case 0:goto j
default:case 2:goto k
}
if h<3{goto g
}
e= *_i32(a,uint32(l0)+388)
ak= *_i32(a,uint32(l0)+408)
A=int32(*_i16(a,uint32(l0)+404))
if A<0{goto l
}
B=A>>5
m:if e==B{goto g
}
k=l0+400
al= *_i32(a,uint32(k)+8)
l=int32(*_i16(a,uint32(k)+4))
if l<0{goto n
}
n=l>>5
o:if uint32(n)<=uint32(e){d=65535
goto b
}
am= *_i32(a,uint32(k)+16)
if l&2!=0{goto p
}
o=am
q:C=o+e<<1
c=int32(*_u16(a,uint32(C)))
if c&63488!=55296{d=c
goto b
}
if c&1024==0{goto r
}
if e<=0{d=c
goto b
}
F=int32(*_u16(a,uint32(C-2)))
if F&64512!=55296{d=c
goto b
}
d=c+F<<10-56613888
b:p=d
s:if uint32(p)<65536{goto t
}
G=2
u:an= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+388)=G+an
f=p
d:ax=m.G0
m.G0=ax+32
return f
i:base.Wasm_trap_unreachable()
for{}
e:f=g
goto d
v:g=b<<10+j-56613888
goto e
h: *_i32(a,uint32(l0)+380)=K
goto f
k:af= *_i32(a,uint32(l0)+388)
ag= *_i32(a,uint32(l0)+392)
if af==ag{K=0
goto h
}
ah= *_i32(a,uint32(l0)+376)
y=Fn35276(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if uint32(y)<65536{goto w
}
z=2
x:aj= *_i32(a,uint32(l0)+388)
*_i32(a,uint32(l0)+388)=z+aj
f=y
goto d
j:r= *_i32(a,uint32(l0)+376)
P= *_i32(a,uint32(r)+44)
b=m.T0[P].(func(*base.Module,int32)int32)(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b<0{g=b
goto e
}
if uint32(b)<192{goto c
}
s=int32(*_u8(a,uint32(int32(uint32(b)>>5))+uint32(_consts[142])))
if s==0{goto c
}
R= *_i32(a,uint32(s<<2)+uint32(_consts[143]))
if int32(uint32(R)>>(uint(b)%32))&1==0{goto c
}
if b&2096897!=3841{goto y
}
z:v= *_i32(a,uint32(l0)+376)
V= *_i32(a,uint32(v)+48)
W=m.T0[V].(func(*base.Module,int32)int32)(m,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn33836(m,l0,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto f
}
f= -1
goto d
a:return 0
c:if b&2147482624!=55296{g=b
goto e
}
w= *_i32(a,uint32(l0)+376)
aa= *_i32(a,uint32(w)+44)
j=m.T0[aa].(func(*base.Module,int32)int32)(m,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if j&-1024==56320{goto v
}
if j<0{g=b
goto e
}
x= *_i32(a,uint32(l0)+376)
ac= *_i32(a,uint32(x)+48)
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
f=b
goto d
y:t= *_i32(a,uint32(l0)+376)
S= *_i32(a,uint32(t)+40)
i=m.T0[S].(func(*base.Module,int32)int32)(m,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if i<768{goto c
}
u=int32(*_u8(a,uint32(int32(uint32(i)>>5))+uint32(_consts[144])))
if u==0{goto c
}
U= *_i32(a,uint32(u<<2)+uint32(_consts[145]))
if int32(uint32(U)>>(uint(i)%32))&1==0{goto c
}
goto z
w:z=1
goto x
g:switch h-1{case 0:goto A
default:case 3:goto B
}
C:aw= *_i32(a,uint32(l0)+392)
*_i32(a,uint32(l0)+384)=aw
K=0
goto h
l:B=ak
goto m
n:n=al
goto o
p:o=l0+406
goto q
r:D=e+1
if D==n{d=c
goto b
}
E=int32(*_u16(a,uint32(o+D<<1)))
if E&64512!=56320{d=c
goto b
}
p=c<<10+E-56613888
goto s
t:G=1
goto u
B:J= *_i32(a,uint32(l0)+376)
ar= *_i32(a,uint32(l0)+392)
as= *_i32(a,uint32(l0)+384)
at= *_i32(a,uint32(J)+28)
au=m.T0[at].(func(*base.Module,int32,int32,int32)int32)(m,J,ar-as,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto C
A:H= *_i32(a,uint32(l0)+376)
ao= *_i32(a,uint32(H)+24)
q=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,H,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+384)=q
*_i32(a,uint32(l0)+388)=q
aq= *_i32(a,uint32(l0)+392)
if q!=aq{goto D
}
I=0
E: *_i32(a,uint32(l0)+380)=I
goto f
D:I=2
goto E
}
func Fn34292(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,s,O,i,j,t,P,b,u,k,v,w,c,x,e,f int32
var Q,l,y,z,R,S,A,B,n,C,T,D,o,E,F,d int32
var G,H,g,h,U,p,I,J,V,W,K,q,L,r,X,Y int32
if l1==0{goto b
}
N= *_i32(a,uint32(l0)+20)
if 0<N{goto b
}
if l1<0{goto e
}
s= *_i32(a,uint32(l0)+8)
if s<=0{b=l1
goto d
}
O= *_i32(a,uint32(l0))
i=O+s<<1-2
j=int32(*_u16(a,uint32(i)))
if 4094<uint32(j){b=l1
goto d
}
t=j^4095
if uint32(l1)<=uint32(t){goto f
}
P=4095
*_u16(a,uint32(i))=uint16(P)
b=l1-t
d:if 4096<=uint32(b){goto g
}
o=b
h:if o<=0{goto b
}
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+4)
if d<=F{goto i
}
q=F
L=E
j:r=1
*_i32(a,uint32(l0)+8)=q+r
X=o-r
*_u16(a,uint32(L+q<<(uint(r)%32)))=uint16(X)
b:return
f:Y=l1+j
*_u16(a,uint32(i))=uint16(Y)
return
e: *_i32(a,uint32(l0)+20)=1
return
g:u=l0+24
k=b
k:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+4)
if c<=w{goto l
}
B=v
n=w
m:C=1
*_i32(a,uint32(l0)+8)=n+C
T=4095
*_u16(a,uint32(B+n<<(uint(C)%32)))=uint16(T)
c:D=k-4096
if 8191<k{k=D
goto k
}
o=D
goto h
l:if v==u{goto n
}
if c==2147483647{goto o
}
if 1073741822<c{goto p
}
x=c<<1
q:e=x
r:if e-c<=4{goto s
}
f=Fn34278(m,e<<1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if f==0{goto t
}
l= *_i32(a,uint32(l0))
y= *_i32(a,uint32(l0)+8)
z=y<<1
if z!=0{goto u
}
v:if l!=u{goto w
}
A=y
x: *_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(l0))=f
B=f
n=A
goto m
n:e=2000
goto r
o: *_i32(a,uint32(l0)+20)=8
goto c
p:x=2147483647
goto q
s: *_i32(a,uint32(l0)+20)=8
goto c
a:return
t: *_i32(a,uint32(l0)+20)=7
goto c
u:base.MemoryCopy(m,f,l,z)
goto v
w:Fn34280(m,l)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+8)
A=S
goto x
i:G=l0+24
if G==E{goto y
}
if d==2147483647{goto z
}
if 1073741822<d{goto A
}
H=d<<1
B:g=H
C:if g-d<=4{goto D
}
h=Fn34278(m,g<<1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if h==0{goto E
}
p= *_i32(a,uint32(l0))
I= *_i32(a,uint32(l0)+8)
J=I<<1
if J!=0{goto F
}
G:if p!=G{goto H
}
K=I
I: *_i32(a,uint32(l0)+4)=g
*_i32(a,uint32(l0))=h
q=K
L=h
goto j
y:g=2000
goto C
z: *_i32(a,uint32(l0)+20)=8
return
A:H=2147483647
goto B
D: *_i32(a,uint32(l0)+20)=8
return
E: *_i32(a,uint32(l0)+20)=7
return
F:base.MemoryCopy(m,h,p,J)
goto G
H:Fn34280(m,p)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0)+8)
K=W
goto I
}
func Fn34675(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,P,Q,e,l,R,S,T,U,V,W,X,x,b,c,f int32
var Y,Z,g,d,y,z,h,A,B,i,j,C,D,E,F,G int32
var n,aa,k,o,H,I,ab,ac,ad,p,J,q,ae,r,af,ag int32
var ah,ai,s,K,t,L,u,aj,v,ak,al,am,an,ao,w int32
var ap,N,aq int64
_=aa
O=m.G0
P=m.G4
if O-P<65536{goto f
}
Q=m.G0
e=Q-16
m.G0=e
l=l0+112
ap=Fn35791(m,l)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
N=base.I64_extend_i32_s(l1)
if ap<N{goto g
}
Fn35793(m,l,N)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
aq=Fn35792(m,l)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
x=0
*_i32(a,uint32(e)+12)=x
b= *_i32(a,uint32(l0)+240)
c=base.I32_wrap_i64(aq)
f=e+12
Y= *_i32(a,uint32(f))
if x<Y{goto b
}
Z= *_i32(a,uint32(b)+16)
if Z!=c{goto h
}
i:ae= *_i32(a,uint32(f))
if 0<ae{goto b
}
r= *_i32(a,uint32(b)+20)
af= *_i32(a,uint32(b)+8)
if r==af{goto j
}
s=(r-1)&127
*_i32(a,uint32(b)+20)=s
K= *_i32(a,uint32(b+s<<2+24))
*_i32(a,uint32(b)+16)=K
t=s
L=K
k:u= *_i32(a,uint32(b)+4)
*_u8(a,uint32(u)+288)=uint8(base.B2i32(r==t))
*_i32(a,uint32(u)+232)=L
aj=int32(*_u16(a,uint32(b+t<<1+536)))
*_i32(a,uint32(u)+236)=aj
b:an=int32(*_u8(a,uint32(l0)+288))
if an!=0{w= -1
goto c
}
ao= *_i32(a,uint32(l0)+232)
w=ao
c:m.G0=e+16
return w
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+44)
U=m.T0[T].(func(*base.Module,int32)int32)(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
w=U
goto c
l:v= *_i32(a,uint32(b)+4)
*_i32(a,uint32(v)+232)=q
ak=0
*_u8(a,uint32(v)+288)=uint8(ak)
al= *_i32(a,uint32(b)+20)
am=int32(*_u16(a,uint32(b+al<<1+536)))
*_i32(a,uint32(v)+236)=am
goto b
h:g=b+24
d= *_i32(a,uint32(b)+8)
y=g+d<<2
z= *_i32(a,uint32(y))
if c<z{goto d
}
h= *_i32(a,uint32(b)+12)
A=g+h<<2
B= *_i32(a,uint32(A))
if B<c{goto d
}
if c==z{goto m
}
if c==B{goto n
}
if d!=h{goto o
}
H=d
p:I=(H-1)&127
*_i32(a,uint32(b)+20)=I
p=g+I<<2
e:J= *_i32(a,uint32(p))
*_i32(a,uint32(b)+16)=J
q=J
q:if q!=c{goto l
}
goto i
n: *_i32(a,uint32(b)+20)=h
p=A
goto e
d:ab=Fn34693(m,b,c,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto b
}
ad= *_i32(a,uint32(b)+16)
q=ad
goto q
m: *_i32(a,uint32(b)+20)=d
p=y
goto e
o:i=d
j=h
r:if j<i{goto s
}
C=0
t:D=2
E=base.I32_div_s(i+j+C,D)
F=127
G=E&F
n= *_i32(a,uint32(g+G<<(uint(D)%32)))
aa=base.B2i32(c<n)
if c<n{goto u
}
k=(E+1)&F
v:if c<n{goto w
}
o=j
x:if k!=o{i=k
j=o
goto r
}
H=k
goto p
s:C=128
goto t
u:k=i
goto v
w:o=G
goto x
j:Fn34696(m,b,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+16)
ai= *_i32(a,uint32(b)+20)
t=ai
L=ah
goto k
}
func Fn35018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var t,u,v,w,b,x,y,z,A,B,C,D,E,F,c,G int32
var H,d,I,J,K,L,N,O,e,P,Q,R,S,f,T,g int32
var U,h,V,i,j,W,k,X,l,Y,n,Z,o,aa,p,ab int32
var q,ac,r,ad,s,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar int32
t=m.G0
u=m.G4
if t-u<65536{goto f
}
v=m.G0
m.G0=v-32
w= *_i32(a,uint32(l3))
if w<=0{goto g
}
h:ar=m.G0
m.G0=ar+32
return
f:base.Wasm_trap_unreachable()
for{}
g:b= *_i32(a,uint32(l0)+8)
x=int32(*_u8(a,uint32(b)+99))
switch x-99{case 0,23:goto i
default:case 7:goto j
case 8:goto k
}
b:f= *_i32(a,uint32(b))
if f!=0{goto l
}
m:g= *_i32(a,uint32(b)+4)
if g!=0{goto n
}
o:h= *_i32(a,uint32(b)+8)
if h!=0{goto p
}
q:i= *_i32(a,uint32(b)+12)
if i!=0{goto r
}
s:l= *_i32(a,uint32(b)+16)
if l!=0{goto t
}
u:o= *_i32(a,uint32(b)+20)
if o!=0{goto v
}
w:p= *_i32(a,uint32(b)+24)
if p!=0{goto x
}
y:q= *_i32(a,uint32(b)+28)
if q!=0{goto z
}
A:r= *_i32(a,uint32(b)+32)
if r!=0{goto B
}
C:s= *_i32(a,uint32(b)+36)
if s!=0{goto D
}
c:af= *_i32(a,uint32(l1))
ag= *_i32(a,uint32(l1)+16)
m.T0[ag].(func(*base.Module,int32,int32))(m,af,14)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(l1))
aj= *_i32(a,uint32(l1)+16)
m.T0[aj].(func(*base.Module,int32,int32))(m,ai,15)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1))
am= *_i32(a,uint32(l1)+16)
m.T0[am].(func(*base.Module,int32,int32))(m,al,27)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l1))
ap= *_i32(a,uint32(l1)+20)
m.T0[ap].(func(*base.Module,int32,int32,int32))(m,ao,128,159)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto h
k:e= *_i32(a,uint32(b)+40)
P= *_i32(a,uint32(e)+24)
Q= *_i32(a,uint32(P)+20)
R= *_i32(a,uint32(Q)+60)
m.T0[R].(func(*base.Module,int32,int32,int32,int32))(m,e,l1,l2,l3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
i:L= *_i32(a,uint32(l1))
N= *_i32(a,uint32(l1)+8)
m.T0[N].(func(*base.Module,int32,int32,int32))(m,L,0,127)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
j:y= *_i32(a,uint32(l1))
z= *_i32(a,uint32(l1)+4)
m.T0[z].(func(*base.Module,int32,int32))(m,y,165)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l1))
C= *_i32(a,uint32(l1)+4)
m.T0[C].(func(*base.Module,int32,int32))(m,B,8254)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l1))
F= *_i32(a,uint32(b)+64)
if uint32(F)<2{goto E
}
c=255
F:G= *_i32(a,uint32(l1)+8)
m.T0[G].(func(*base.Module,int32,int32,int32))(m,E,0,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d= *_i32(a,uint32(b)+64)
if d==3{goto d
}
if l2==1{goto d
}
if d!=4{goto b
}
d:I= *_i32(a,uint32(l1))
J= *_i32(a,uint32(l1)+8)
m.T0[J].(func(*base.Module,int32,int32,int32))(m,I,65377,65439)
a=m.M
K=m.ExcPending
if K==0{goto b
}
a:return
E:c=127
goto F
l:Fn35158(m,f,l1,l2,0,l3)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto m
n:Fn35158(m,g,l1,l2,0,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto o
p:Fn35158(m,h,l1,l2,0,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto q
r:j=int32(*_u8(a,uint32(b)+99))
if base.B2i32(j!=122)&base.B2i32(j!=99)!=0{goto e
}
W= *_i32(a,uint32(b)+64)
if W!=0{goto e
}
k=2
G:Fn35158(m,i,l1,l2,k,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto s
e:k=0
goto G
t:Y=int32(*_u8(a,uint32(b)+99))
if Y==106{goto H
}
n=0
I:Fn35158(m,l,l1,l2,n,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto u
H:n=3
goto I
v:Fn35158(m,o,l1,l2,0,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto w
x:Fn35158(m,p,l1,l2,0,l3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto y
z:Fn35158(m,q,l1,l2,4,l3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto A
B:Fn35158(m,r,l1,l2,0,l3)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto C
D:Fn35158(m,s,l1,l2,0,l3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto c
goto c
}
func Fn35890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var T,U,V,y,f,l,W,c,X,n,h,o,z,A,B,i int32
var Y,C,Z,j,D,aa,ab,ac,p,ad,q,r,ae,E,s,F int32
var af,t,ag,ah,u,b,d,v,w,G,ai,H,I,aj,J,x int32
var K,e,ak,L,N,g,al,am,O,an,ao,P,ap,aq,Q,ar int32
var R,k,as,at,au,S int32
_=ah
T=m.G0
U=m.G4
if T-U<65536{goto f
}
V=m.G0
y=16
f=V-y
m.G0=f
*_i32(a,uint32(f)+8)=l1
*_i32(a,uint32(f)+12)=l1
l=f+8
W=m.G0
c=W-y
m.G0=c
X= *_i32(a,uint32(l3))
if X<=0{goto g
}
h:D= *_i32(a,uint32(l0)+16)
if D==0{goto d
}
aa= *_i32(a,uint32(l))
m.T0[D].(func(*base.Module,int32))(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
d:S=16
m.G0=c+S
m.G0=f+S
return
f:base.Wasm_trap_unreachable()
for{}
e:if p==0{goto i
}
ad= *_i32(a,uint32(l))
*_i32(a,uint32(c)+8)=ad
q=0
r=p
j:ae= *_i32(a,uint32(l0)+12)
E=2
s=base.I32_div_s(q+r,E)
F= *_i32(a,uint32(ae+s<<(uint(E)%32)))
*_i32(a,uint32(c)+12)=F
*_i32(a,uint32(c)+4)=F
af= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c))=af
t=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,c+4,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=base.B2i32(0<t)
if 0<t{goto k
}
u=s+1
l:if 0<t{goto m
}
b=r
n:if u!=b{q=u
r=b
goto j
}
d= *_i32(a,uint32(l0)+4)
if d<=b{k=b
goto b
}
v=(d-b)&3
if v!=0{goto o
}
x=d
p:if 4294967292<uint32(b-d){k=b
goto b
}
K=x
e=x<<2-8
q:ak= *_i32(a,uint32(l0)+12)
L=ak+e
N=8
g=4
al= *_i32(a,uint32(L+g))
*_i32(a,uint32(L+N))=al
am= *_i32(a,uint32(l0)+12)
O=am+e
an= *_i32(a,uint32(O))
*_i32(a,uint32(O+g))=an
ao= *_i32(a,uint32(l0)+12)
P=ao+e
ap= *_i32(a,uint32(P-g))
*_i32(a,uint32(P))=ap
aq= *_i32(a,uint32(l0)+12)
Q=aq+e
ar= *_i32(a,uint32(Q-N))
*_i32(a,uint32(Q-g))=ar
R=K-g
if b<R{K=R
e=e-16
goto q
}
k=b
b:as= *_i32(a,uint32(l0)+12)
at= *_i32(a,uint32(l))
*_i32(a,uint32(as+k<<2))=at
au= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=au+1
goto d
r: *_i32(a,uint32(l0)+8)=i
*_i32(a,uint32(l0)+12)=C
ac= *_i32(a,uint32(l0)+4)
p=ac
goto e
g:n=1
h= *_i32(a,uint32(l0)+4)
if h< -1{j=n
goto c
}
o= *_i32(a,uint32(l0)+8)
if h<o{p=h
goto e
}
if 1073741823<o{j=n
goto c
}
z=1
A=o<<(uint(z)%32)
B=h+z
if B<A{goto s
}
i=B
t:if 536870911<uint32(i){j=n
goto c
}
Y= *_i32(a,uint32(l0)+12)
C=Fn34279(m,Y,i<<2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if C!=0{goto r
}
j=7
c: *_i32(a,uint32(l3))=j
goto h
s:i=A
goto t
a:return
i:k=0
goto b
k:u=q
goto l
m:b=s
goto n
o:w=d<<2
G=v
u:ai= *_i32(a,uint32(l0)+12)
H=ai+w
I=4
aj= *_i32(a,uint32(H-I))
*_i32(a,uint32(H))=aj
J=G-1
if J!=0{w=w-I
G=J
goto u
}
x=d-v
goto p
}
func Fn36896(m*base.Module,l0 int32)int32{var h,f,c,i,a,j,k,b,l,n,o,d,p,q,r,s int32
var t,u,v,w,x,y,e,z,A,B,C,D,E,g,F,G int32
var H,I,J,K,L,M,N,O,P,Q,R,S,T,U int32
h=24
f=int32(uint32(l0)>>(uint(h)%32))
c=1
i=f<<(uint(c)%32)
a=27
j=i^l0>>31&a
k=j^f
b=7
l=k<<(uint(c)%32)
n=int32(uint32(base.I32_extend8_s(k))>>(uint(b)%32))&a^l
o=16
d=int32(uint32(l0)>>(uint(o)%32))
p=d<<(uint(c)%32)
q=int32(uint32(base.I32_extend8_s(d))>>(uint(b)%32))&a^p
r=q<<(uint(c)%32)
s=r^int32(uint32(base.I32_extend8_s(p))>>(uint(b)%32))&a
t=s^d
u=l0<<(uint(c)%32)
v=u^int32(uint32(base.I32_extend8_s(l0))>>(uint(b)%32))&a
w=v<<(uint(c)%32)
x=w^int32(uint32(base.I32_extend8_s(u))>>(uint(b)%32))&a
y=8
e=int32(uint32(l0)>>(uint(y)%32))
z=e<<(uint(c)%32)
A=int32(uint32(base.I32_extend8_s(e))>>(uint(b)%32))&a^z
B=A^e
C=B<<(uint(c)%32)
D=int32(uint32(base.I32_extend8_s(B))>>(uint(b)%32))&a^C
E=D^e
g=255
F=l0^v
G=F<<(uint(c)%32)
H=int32(uint32(base.I32_extend8_s(F))>>(uint(b)%32))&a^G
I=H^l0
J=A<<(uint(c)%32)
K=J^int32(uint32(base.I32_extend8_s(z))>>(uint(b)%32))&a
L=K^e
M=d^q
N=M<<(uint(c)%32)
O=int32(uint32(base.I32_extend8_s(M))>>(uint(b)%32))&a^N
P=j<<(uint(c)%32)
Q=P^int32(uint32(base.I32_extend8_s(i))>>(uint(b)%32))&a
R=f^Q
S=d^O
T=l0^x
U=f^n
return((n^t)<<(uint(c)%32)^(int32(uint32(base.I32_extend8_s(l))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(w))>>(uint(b)%32))&a^x<<(uint(c)%32)))^int32(uint32(base.I32_extend8_s(t))>>(uint(b)%32))&a^E<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(E))>>(uint(b)%32))&a^l0^f^d)&g<<(uint(y)%32)|((I^(L^O))<<(uint(c)%32)^(int32(uint32(base.I32_extend8_s(N))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(P))>>(uint(b)%32))&a^Q<<(uint(c)%32)))^int32(uint32(base.I32_extend8_s(L))>>(uint(b)%32))&a^int32(uint32(base.I32_extend8_s(I))>>(uint(b)%32))&a^f^d^e)&g|(int32(uint32(base.I32_extend8_s(J))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(G))>>(uint(b)%32))&a^R<<(uint(c)%32))^K<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(R))>>(uint(b)%32))&a^(H^S)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(S))>>(uint(b)%32))&a^l0^f^e)&g<<(uint(o)%32)|(int32(uint32(base.I32_extend8_s(C))>>(uint(b)%32))&a^(int32(uint32(base.I32_extend8_s(r))>>(uint(b)%32))&a^(s^T)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(T))>>(uint(b)%32))&a)^(U^D)<<(uint(c)%32)^int32(uint32(base.I32_extend8_s(U))>>(uint(b)%32))&a^l0^d^e)<<(uint(h)%32)
}
func Fn36952(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var N,b,O,aT,aU,P,y,e,aV,Q,R,o,z,S,f,A int32
var T,aW,aX,U,aY,V,W,X,B,g,aZ,Y,Z,p,C,aa int32
var h,D,ab,a0,a1,ac,a2,ad,ae,a3,a4,af,a5,a6,ag,E int32
var i,a7,ah,ai,q,F,aj,j,G,ak,a8,a9,al,ba,am,an int32
var ao,H,k,bb,ap,aq,r,I,ar,l,J,as,bc,bd,at,be int32
var au,av,bf,bg,aw,ax,K,c,ay,az,bh,bi,aA,aB,L,aC int32
var s,aD,bj,bk,bl,n,d,bm,t,bn,bo,bp,aE int32
var u,aF,aG,bq,aH,aI,v,aJ,aK,br,aL,w,aM,aN,bs,aO int64
var aP,x,aQ,aR,bt,aS,bu,bv,bw,bx,by,bz,bA,bB,bC,bD int64
var bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR int64
_=a3
N=m.G0
b=(N-576)& -64
m.G0=b
*_i32(a,uint32(b)+188)=l1
if uint32(l1)<=64{goto c
}
af=0
a5=Fn36905(m,b+192,af,af,64)
a=m.M
a6=m.ExcPending
if a6!=0{goto b
}
if a5<0{goto a
}
ag=b+192
E=b+288
i=b+544
a7= *_i32(a,uint32(i))
ah=ag- -64
ai=b+264
q=b+188
w=4
F=a7
d:aj=E+F
j=256-F
aM=base.I64_extend_i32_u(j)
if uint64(w)<=uint64(aM){goto e
}
if j!=0{goto f
}
g:a9= *_i32(a,uint32(i))
*_i32(a,uint32(i))=a9+j
aN= *_i64(a,uint32(ah))
*_i64(a,uint32(ah))=aN+128
bs= *_i64(a,uint32(ai))
*_i64(a,uint32(ai))=bs+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(aN)))
Fn36902(m,ag,E)
a=m.M
al=128
base.MemoryCopy(m,E,b+416,al)
ba= *_i32(a,uint32(i))
am=ba-al
*_i32(a,uint32(i))=am
aO=w-aM
if aO!=0{q=q+j
w=aO
F=am
goto d
}
an=0
h:if an<0{goto a
}
ao=b+192
aP=base.I64_extend_i32_u(l3)
if aP!=0{goto i
}
j:av=0
k:if av<0{goto a
}
bf=Fn36907(m,b+192,b+112,64)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if bf<0{goto a
}
bu= *_i64(a,uint32(b)+136)
*_i64(a,uint32(l0)+24)=bu
bv= *_i64(a,uint32(b)+128)
*_i64(a,uint32(l0)+16)=bv
bw= *_i64(a,uint32(b)+120)
*_i64(a,uint32(l0)+8)=bw
bx= *_i64(a,uint32(b)+112)
*_i64(a,uint32(l0))=bx
aw=32
ax=l0+aw
K=l1-aw
if 65<=uint32(K){goto l
}
aC=ax
s=K
m:bK= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+104)=bK
bL= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+96)=bL
bM= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+88)=bM
bN= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+80)=bN
bO= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+72)=bO
bP= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+64)=bP
bQ= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+56)=bQ
bR= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+48)=bR
aD=0
bj=Fn36904(m,b+112,s,b+48,64,aD,aD)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
if bj<0{goto a
}
if s==0{goto a
}
base.MemoryCopy(m,aC,b+112,s)
a:bl=m.G0
n=bl-16
*_i32(a,uint32(n)+12)=b+192
d=0
n:bm= *_i32(a,uint32(n)+12)
t=0
*_u8(a,uint32(bm+d))=uint8(t)
bn= *_i32(a,uint32(n)+12)
*_u8(a,uint32(bn+d+1))=uint8(t)
bo= *_i32(a,uint32(n)+12)
*_u8(a,uint32(bo+d+2))=uint8(t)
bp= *_i32(a,uint32(n)+12)
*_u8(a,uint32(bp+d+3))=uint8(t)
aE=d+4
if 384!=aE{d=aE
goto n
}
m.G0=N
return
c:O=0
aT=Fn36905(m,b+192,O,O,l1)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if aT<0{goto a
}
P=b+192
y=b+288
e=b+544
aV= *_i32(a,uint32(e))
Q=P- -64
R=b+264
o=b+188
u=4
z=aV
o:S=y+z
f=256-z
aF=base.I64_extend_i32_u(f)
if uint64(u)<=uint64(aF){goto p
}
if f!=0{goto q
}
r:aX= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aX+f
aG= *_i64(a,uint32(Q))
*_i64(a,uint32(Q))=aG+128
bq= *_i64(a,uint32(R))
*_i64(a,uint32(R))=bq+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(aG)))
Fn36902(m,P,y)
a=m.M
U=128
base.MemoryCopy(m,y,b+416,U)
aY= *_i32(a,uint32(e))
V=aY-U
*_i32(a,uint32(e))=V
aH=u-aF
if aH!=0{o=o+f
u=aH
z=V
goto o
}
W=0
s:if W<0{goto a
}
X=b+192
aI=base.I64_extend_i32_u(l3)
if aI!=0{goto t
}
u:ae=0
v:if ae<0{goto a
}
a3=Fn36907(m,b+192,l0,l1)
a=m.M
a4=m.ExcPending
if a4==0{goto a
}
b:return
p:A=base.I32_wrap_i64(u)
if A!=0{goto w
}
x:T=b+544
aW= *_i32(a,uint32(T))
*_i32(a,uint32(T))=aW+A
W=0
goto s
w:base.MemoryCopy(m,S,o,A)
goto x
q:base.MemoryCopy(m,S,o,f)
goto r
t:B=b+288
g=b+544
aZ= *_i32(a,uint32(g))
Y=X- -64
Z=b+264
p=l2
v=aI
C=aZ
y:aa=B+C
h=256-C
aJ=base.I64_extend_i32_u(h)
if uint64(v)<=uint64(aJ){goto z
}
if h!=0{goto A
}
B:a1= *_i32(a,uint32(g))
*_i32(a,uint32(g))=a1+h
aK= *_i64(a,uint32(Y))
*_i64(a,uint32(Y))=aK+128
br= *_i64(a,uint32(Z))
*_i64(a,uint32(Z))=br+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(aK)))
Fn36902(m,X,B)
a=m.M
ac=128
base.MemoryCopy(m,B,b+416,ac)
a2= *_i32(a,uint32(g))
ad=a2-ac
*_i32(a,uint32(g))=ad
aL=v-aJ
if aL!=0{p=p+h
v=aL
C=ad
goto y
}
goto u
z:D=base.I32_wrap_i64(v)
if D!=0{goto C
}
D:ab=b+544
a0= *_i32(a,uint32(ab))
*_i32(a,uint32(ab))=a0+D
ae=0
goto v
C:base.MemoryCopy(m,aa,p,D)
goto D
A:base.MemoryCopy(m,aa,p,h)
goto B
e:G=base.I32_wrap_i64(w)
if G!=0{goto E
}
F:ak=b+544
a8= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=a8+G
an=0
goto h
E:base.MemoryCopy(m,aj,q,G)
goto F
f:base.MemoryCopy(m,aj,q,j)
goto g
i:H=b+288
k=b+544
bb= *_i32(a,uint32(k))
ap=ao- -64
aq=b+264
r=l2
x=aP
I=bb
G:ar=H+I
l=256-I
aQ=base.I64_extend_i32_u(l)
if uint64(x)<=uint64(aQ){goto H
}
if l!=0{goto I
}
J:bd= *_i32(a,uint32(k))
*_i32(a,uint32(k))=bd+l
aR= *_i64(a,uint32(ap))
*_i64(a,uint32(ap))=aR+128
bt= *_i64(a,uint32(aq))
*_i64(a,uint32(aq))=bt+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(aR)))
Fn36902(m,ao,H)
a=m.M
at=128
base.MemoryCopy(m,H,b+416,at)
be= *_i32(a,uint32(k))
au=be-at
*_i32(a,uint32(k))=au
aS=x-aQ
if aS!=0{r=r+l
x=aS
I=au
goto G
}
goto j
H:J=base.I32_wrap_i64(x)
if J!=0{goto K
}
L:as=b+544
bc= *_i32(a,uint32(as))
*_i32(a,uint32(as))=bc+J
av=0
goto k
K:base.MemoryCopy(m,ar,r,J)
goto L
I:base.MemoryCopy(m,ar,r,l)
goto J
l:c=ax
ay=K
M:by= *_i64(a,uint32(b)+168)
*_i64(a,uint32(b)+104)=by
bz= *_i64(a,uint32(b)+160)
*_i64(a,uint32(b)+96)=bz
bA= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+88)=bA
bB= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+80)=bB
bC= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+72)=bC
bD= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+64)=bD
bE= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+56)=bE
bF= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+48)=bF
az=0
bh=Fn36904(m,b+112,64,b+48,64,az,az)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
if bh<0{goto a
}
bG= *_i64(a,uint32(b)+136)
*_i64(a,uint32(c)+24)=bG
bH= *_i64(a,uint32(b)+128)
*_i64(a,uint32(c)+16)=bH
bI= *_i64(a,uint32(b)+120)
*_i64(a,uint32(c)+8)=bI
bJ= *_i64(a,uint32(b)+112)
*_i64(a,uint32(c))=bJ
aA=32
aB=c+aA
L=ay-aA
if 64<uint32(L){c=aB
ay=L
goto M
}
aC=aB
s=L
goto m
}
func Fn37090(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,X,j,Y,C,k,Z,D,l,d,b,E,aa,F,f,G int32
var ab,c,ac,H,p,q,I,ad,J,n,K,L,ae,af,ag,ah int32
var ai,e,aj,N,O,r,P,ak,s,t,u,Q,al,R,g,S int32
var T,v,w,am,an,x,ao,y,ap,aq,ar,as,at,U,o,h int32
var au,av,z,V,W,A,aw,ax,B int32
i=0
X=m.G0
j=X-16
m.G0=j
Y= *_i32(a,uint32(l1)+4)
if Y!=1{B=i
goto d
}
if l2!=0{goto h
}
C=8772801
i:k=Fn15440(m,l1,8578914,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if k==0{B=i
goto d
}
D=int32(*_u8(a,uint32(k)))
if D==0{A=i
goto e
}
l=D
d=k
b=i
g:switch l&255{case 0:A=b
goto e
default:case 9,10,13,32:goto j
}
F=l
f=0
k:switch F&255{case 0,9,10,13,32:goto l
default:}
G=1
ab=int32(*_u8(a,uint32(d+f+G)))
F=ab
f=f+G
goto k
d:m.G0=j+16
return B
h:C=0
goto i
a:return 0
e:aw= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[aw].(func(*base.Module,int32))(m,k)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
B=A
goto d
m:A=z
goto e
j:E=d+1
aa=int32(*_u8(a,uint32(E)))
l=aa
d=E
goto g
l:c=Fn15577(m,d,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if c!=0{goto n
}
z=b
o:V=d+f
W=int32(*_u8(a,uint32(V)))
if W!=0{l=W
d=V
b=z
goto g
}
goto m
n:H=8497076
if c==H{goto p
}
if c==0{goto q
}
p=c
q=H
r:I=int32(*_u8(a,uint32(p)))
ad=int32(*_u8(a,uint32(q)))
if I!=ad{goto s
}
J=1
if I!=0{p=p+J
q=q+J
goto r
}
n=1
f:if n!=0{goto t
}
K=c
u:L=Fn15433(m,l1,K)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if L==0{goto v
}
ah= *_i32(a,uint32(l0)+184)
ai= *_i32(a,uint32(L)+8)
e=Fn15102(m,ah,ai,-1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if e==0{h=b
goto b
}
N= *_i32(a,uint32(l0)+160)
if 0<N{goto w
}
v=N
x:w= *_i32(a,uint32(l0)+164)
if v<w{goto y
}
an= *_i32(a,uint32(l0)+156)
if w!=0{goto z
}
x=4
A:ao= *(*int32)(unsafe.Add(a,_consts[146]))
y=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,an,x<<2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if y==0{goto B
}
*_i32(a,uint32(l0)+164)=x
*_i32(a,uint32(l0)+156)=y
at= *_i32(a,uint32(l0)+160)
U=y
o=at
C: *_i32(a,uint32(U+o<<2))=e
*_i32(a,uint32(l0)+160)=o+1
*_i32(a,uint32(l0)+152)=e
h=b+int32(uint32(o^-1)>>31)
b:au= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[au].(func(*base.Module,int32))(m,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
z=h
goto o
p:n=1
goto f
q:n=0
goto f
s:n=0
goto f
t:K=0
goto u
v: *_i32(a,uint32(j))=c
Fn37099(m,0,l0,l1,9738824,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=ag+1
h=b
goto b
w:O=0
r=O
P=O
D:ak= *_i32(a,uint32(l0)+156)
s= *_i32(a,uint32(ak+r))
if s==e{goto E
}
if s==0{goto F
}
if e==0{goto G
}
t=s
u=e
H:Q=int32(*_u8(a,uint32(t)))
al=int32(*_u8(a,uint32(u)))
if Q!=al{goto I
}
R=1
if Q!=0{t=t+R
u=u+R
goto H
}
g=1
c:if g!=0{h=b
goto b
}
S=P+1
T= *_i32(a,uint32(l0)+160)
if S<T{r=r+4
P=S
goto D
}
v=T
goto x
E:g=1
goto c
F:g=0
goto c
G:g=0
goto c
I:g=0
goto c
y:am= *_i32(a,uint32(l0)+156)
U=am
o=v
goto C
z:x=w<<1
goto A
B:aq= *(*int32)(unsafe.Add(a,_consts[147]))
ar= *(*int32)(unsafe.Add(a,_consts[148]))
m.T0[ar].(func(*base.Module,int32,int32,int32))(m,aq,9833828,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
h=b
goto b
}
func Fn37236(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var A,B,C,D,l,n,E,b,F,c,G,H,e,I,h,J int32
var d,K,o,L,i,N,O,p,P,Q,R,S,T,U,q,V int32
var r,s,j,t,W,u,f,k,v,X,w,x,y,g,Y,z int32
var Z,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak int64
_,_,_,_=N,Q,T,ac
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
m.G0=C-32
if l0==0{goto c
}
if l1==0{goto c
}
if l2==0{goto c
}
if l3==0{goto e
}
D= *_i32(a,uint32(l3)+100)
if D==0{goto e
}
l= *_i32(a,uint32(l3)+168)
if l!=0{goto i
}
e:n=0
Fn37099(m,l0,n,l2,9767809,n)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
f:ah=m.G0
m.G0=ah+32
return
h:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(l0)+92)=2
goto f
c:goto f
i:b= *_i32(a,uint32(l0)+88)
F= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=l1
ai= *_i64(a,uint32(b)+56)
aj= *_i64(a,uint32(l3)+172)
*_i64(a,uint32(b)+56)=aj
ak= *_i64(a,uint32(b)+68)
c=Fn16244(m,l,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+4)=F
*_i64(a,uint32(b)+68)=ak
*_i64(a,uint32(b)+56)=ai
if c==0{goto j
}
H= *_i32(a,uint32(c))
switch H-1{case 0:goto k
default:case 8:goto l
}
g=Fn16151(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if g==0{goto m
}
aa=int32(*_u8(a,uint32(g)))
if aa!=0{goto n
}
g:ae= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[ae].(func(*base.Module,int32))(m,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b:Fn16142(m,c)
a=m.M
ag=m.ExcPending
if ag==0{goto c
}
a:return
l:r= *_i32(a,uint32(c)+4)
if r==0{goto b
}
s= *_i32(a,uint32(r)+8)
if s==0{goto b
}
j= *_i32(a,uint32(s))
if j==0{goto b
}
t= *_i32(a,uint32(j)+4)
if 13<uint32(t){goto b
}
if int32(1)<<(uint(t)%32)&9118==0{goto b
}
W= *_i32(a,uint32(l0)+84)
u= *_i32(a,uint32(j)+12)
if u!=0{goto o
}
p:goto b
k:e= *_i32(a,uint32(c)+4)
if e==0{goto b
}
I= *_i32(a,uint32(e))
if I<=0{goto b
}
h=0
q:J= *_i32(a,uint32(e)+8)
d= *_i32(a,uint32(J+h<<2))
if d==0{goto d
}
K= *_i32(a,uint32(d)+4)
switch K-2{case 0:goto r
default:case 7,11:goto s
}
S= *_i32(a,uint32(l0)+84)
T=Fn37252(m,l0,l2,d,S,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
d:q=h+1
V= *_i32(a,uint32(e))
if q<V{h=q
goto q
}
goto b
r:P= *_i32(a,uint32(l0)+84)
Q=Fn37249(m,l0,l2,P,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
s:o= *_i32(a,uint32(d)+12)
if o==0{goto d
}
L= *_i32(a,uint32(l0)+84)
i=o
t:N=Fn37252(m,l0,l2,i,L,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
p= *_i32(a,uint32(i)+24)
if p!=0{i=p
goto t
}
goto d
o:f=0
k=u
u:v=Fn37252(m,l0,l2,k,W,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if f!=0{goto v
}
w=v
w:if v!=0{goto x
}
x=f
y:y= *_i32(a,uint32(k)+24)
if y!=0{f=x
k=y
goto u
}
goto p
v:w=f
goto w
x:x=w
goto y
m:z=0
Fn37099(m,l0,z,l2,9808551,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+92)=2
goto b
n:ab= *_i32(a,uint32(l0)+84)
ac=Fn37238(m,l0,ab,g,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto g
goto g
}
func Fn37298(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,aj,ak,al,am,an,d,ao,G,H,f,i,I,J,o,ap int32
var K,L,aq,N,ar,j,v,O,P,Q,k,l,R,S,T,U int32
var as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,p,b,V int32
var W,aF,aG,aH,aI,aJ,e,aK,c,aL,X,Y,Z,aM,q,aN int32
var aO,aP,aQ,aa,w,g,aR,aS,aT,ab,aU,aV,r,x,y,z int32
var s,t,A,B,u,aW,ac,ad,n,ae,af,ag,ah,ai,C,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,D,E,h float64
_,_=aU,aX
F=0
aj=m.G0
ak=m.G4
if aj-ak<65536{goto m
}
al=m.G0
m.G0=al-32
if uint32(l1-3)<=4294967293{goto n
}
if l1!=2{goto o
}
d=Fn16150(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
G=0
if d==G{goto p
}
H=int32(*_u8(a,uint32(d)))
if H==0{goto q
}
f=d
i=H
I=G
r:J=f+1
if 0<=base.I32_extend8_s(i){j=J
goto d
}
o= -1
ap=int32(*_i8(a,uint32(J)))
if-65<ap{k=o
goto b
}
K=f+2
L=224
if i&L!=L{j=K
goto d
}
aq=int32(*_i8(a,uint32(K)))
if-65<aq{k=o
goto b
}
N=240
if i&N==N{goto s
}
j=f+3
d:v=I+1
O=int32(*_u8(a,uint32(j)))
if O!=0{f=j
i=O
I=v
goto r
}
P=0
if P<v{goto t
}
Q=P
u:k=Q
b:l=k
g:if d==0{goto v
}
R=Fn37997(m,d)
a=m.M
S=0
if S<R{goto w
}
T=S
x:U=T
y:D=Fn16147(m,l0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if 0<l{p=l
b=d
h=D
V=U
goto z
}
if l<0{goto A
}
if d==0{E=D
goto h
}
aB= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[aB].(func(*base.Module,int32))(m,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
E=D
h:aD=Fn15578(m,9718121)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
p=1
b=aD
h=E
V=1
z:if base.F64_lt(h,float64(0))!=0{goto i
}
if base.F64_ne(h,h)!=0{goto i
}
if base.F64_ge(h,float64(100000))!=0{e=100000
goto j
}
W=base.I32_trunc_sat_f64_s(h)
if 0<W{e=W
goto j
}
i:aF=Fn16175(m,9844351)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn16145(m,l0,aF)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[aI].(func(*base.Module,int32))(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c:a7=m.G0
m.G0=a7+32
return
m:base.Wasm_trap_unreachable()
for{}
e:goto c
n:Fn16139(m,l0,12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if l0==0{goto e
}
*_i32(a,uint32(l0)+8)=12
goto c
a:return
o:a8=Fn16147(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
E=a8
goto h
p:l= -1
goto g
q:l=0
goto g
s:if i&248!=240{k=o
goto b
}
ar=int32(*_i8(a,uint32(f)+3))
if-65<ar{k=o
goto b
}
j=f+4
goto d
t:Q=v
goto u
v:U=0
goto y
w:T=R
goto x
A:at= *(*int32)(unsafe.Add(a,_consts[149]))
au= *(*int32)(unsafe.Add(a,_consts[150]))
m.T0[au].(func(*base.Module,int32,int32,int32))(m,at,9793177,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn16175(m,9844351)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn16145(m,l0,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[az].(func(*base.Module,int32))(m,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
j:if 2147483646<uint32(e){w=F
goto k
}
aK= *(*int32)(unsafe.Add(a,_consts[90]))
c=m.T0[aK].(func(*base.Module,int32)int32)(m,20)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if c==0{w=F
goto k
}
*_i32(a,uint32(c)+12)=3
X=0
*_i32(a,uint32(c)+4)=X
Y=e+1
if e!=0{goto B
}
Z=X
C: *_i32(a,uint32(c)+8)=Z
if e!=0{goto D
}
aa=0
*_i32(a,uint32(c))=aa
*_i32(a,uint32(c)+16)=aa
E:w=c
k:g=w
F:if g==0{goto G
}
if uint32(p)<=uint32(e){goto H
}
x=e
I:y=0
if b==y{C=y
goto l
}
if x<=0{C=y
goto l
}
z=x
s=b
J:t=int32(*_u8(a,uint32(s)))
if t==0{af=s
goto K
}
A=s+1
if 0<=base.I32_extend8_s(t){n=A
goto f
}
if t&64==0{n=A
goto f
}
B=t
u=A
L:aW=int32(*_u8(a,uint32(u)))
if aW==0{n=u
goto f
}
ac=1
ad=u+ac
if B&32!=0{B=B<<(uint(ac)%32)
u=ad
goto L
}
n=ad
f:ae=1
if ae<z{z=z-ae
s=n
goto J
}
af=n
K:ag=af-b
ah=0
if ah<ag{goto M
}
ai=ah
N:C=ai
l:aX=Fn15091(m,g,b,C)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
O:aZ=Fn15088(m,g)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1=Fn16176(m,aZ)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn16145(m,l0,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn15092(m,g)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if b==0{goto e
}
a5= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[a5].(func(*base.Module,int32))(m,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto e
B:Z=Y
goto C
D:aM= *(*int32)(unsafe.Add(a,_consts[90]))
q=m.T0[aM].(func(*base.Module,int32)int32)(m,Y)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(c)+16)=q
if q!=0{*_i32(a,uint32(c))=q
aQ=0
*_u8(a,uint32(q))=uint8(aQ)
goto E
}
aO= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[aO].(func(*base.Module,int32))(m,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
g=0
goto F
G:Fn16139(m,l0,15)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if l0!=0{goto P
}
Q:aS= *(*int32)(unsafe.Add(a,_consts[89]))
m.T0[aS].(func(*base.Module,int32))(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
P: *_i32(a,uint32(l0)+8)=15
goto Q
H:ab=e
R:aU=Fn15091(m,g,b,V)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
r=ab-p
if p<=r{ab=r
goto R
}
if r<=0{goto O
}
x=r
goto I
M:ai=ag
goto N
}
func Fn37450(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var B,O,bk,P,bl,bm,s,Q,am,an,ao,ap,aq,ar,e,as int32
var C,at,bn,bo,bp,d,D,au,R,bq,t,E,h,F,i,av int32
var u,S,br,T,U,G,bs,bt,aw,bu,v,n,o,ax,ay,az int32
var k,l,p,aA,aB,aC,aD,aE,aF,aG,q,aH,aI,b,aJ,bv int32
var bw,bx,V,by,f,aK,H,aL,aM,aN,bz,bA,bB,bC,aO,aP int32
var bD,aQ,c,w,bE,bF,W,bG,bH,X,Y,Z,aa,aR,aS,aT int32
var aU,aV,ab,aW,r,bI,aX,bJ,g,I,aY,aZ,a0,ac,a1,a2 int32
var a3,ad,bK,bL,bM,a4,a5,j,ae,af,ag,bN,bO,bP,a6,ah int32
var J,ai,aj,a7,a8,ak,a9,A,ba,bQ,bR,bb,bS,bc,bd,be int32
var x,bT,K,bU,bV,y,bW,bf,bX,bY,bZ,b0,b1,b2,bg,L int32
var b3,b4,bh,b5,al,bi,b6,b7,b8,b9 int32
var ca,N,z,cb,cc,cd,bj,ce int64
_=br
B=0
ca= *_i64(a,uint32(l0)+48)
if uint64(ca)<=uint64(l1){goto s
}
bk=int32(*_u8(a,uint32(l0)+24))
if bk&2!=0{goto t
}
if l2==0{b=B
goto f
}
bl=int32(*_u8(a,uint32(l2)))
if bl==0{b=B
goto f
}
bm=Fn37997(m,l2)
a=m.M
s=bm&65535
Q=l0+8
if s!=0{goto u
}
v:d=0
a:if d==0{goto w
}
if l3&6144!=0{b=d
goto f
}
D=0
if d==D{goto x
}
au= *_i32(a,uint32(d)+8)
if au==0{goto y
}
aH=au
z:aI=aH
A:if aI!=3{b=d
goto f
}
*_i32(a,uint32(d)+8)=2
b=d
f:aJ=0
N=Fn37440(m,l0,l2,aJ,aJ)
a=m.M
bv=m.ExcPending
if bv!=0{goto B
}
if N==l1{goto k
}
if N<0{goto k
}
if b!=0{goto C
}
D:V=l0+8
if V!=0{goto E
}
F:return-1
s:O=l0+8
if O!=0{goto G
}
H:return-1
G: *_i32(a,uint32(O)+4)=0
*_i32(a,uint32(O))=18
goto H
t:P=l0+8
if P!=0{goto I
}
J:return-1
I: *_i32(a,uint32(P)+4)=0
*_i32(a,uint32(P))=25
goto J
u:am=1
an=int32(uint32(l3)>>11)&3
switch an-am{case 0:goto K
case 1:goto L
case 2:goto M
default:aq=am
ar=an
}
N:e=Fn38022(m,20)
a=m.M
if e==0{goto O
}
C=Fn38022(m,s+1)
a=m.M
*_i32(a,uint32(e))=C
if C==0{goto P
}
if s!=0{goto Q
}
R:at=0
*_i32(a,uint32(e)+16)=at
*_i64(a,uint32(e)+8)=0
*_u16(a,uint32(e)+4)=uint16(s)
*_u8(a,uint32(s+C))=uint8(at)
if aq!=0{goto S
}
bn=Fn37525(m,e,ar)
a=m.M
if bn!=5{goto T
}
bo= *_i32(a,uint32(e))
Fn38023(m,bo)
a=m.M
bp= *_i32(a,uint32(e)+12)
Fn38023(m,bp)
a=m.M
Fn38023(m,e)
a=m.M
Fn37398(m,Q,18,0)
a=m.M
goto v
l:aq=0
ar=ap
goto N
K:ap=2
goto l
M:ao=0
Fn37398(m,Q,18,ao)
a=m.M
d=ao
goto a
L:ap=4
goto l
O:as=0
Fn37398(m,Q,14,as)
a=m.M
d=as
goto a
P:Fn38023(m,e)
a=m.M
d=0
goto a
Q:base.MemoryCopy(m,C,l2,s)
goto R
S:d=e
goto a
T:d=e
goto a
w:return-1
x:aI=1
goto A
y:R=int32(*_u16(a,uint32(d)+4))
if R==0{goto U
}
bq= *_i32(a,uint32(d))
t=0
E=1
h=D
V:F=t+bq
i=int32(*_u8(a,uint32(F)))
if 0<=base.I32_extend8_s(i){goto W
}
u=1
S=0
br=base.B2i32(i&224==192)
if i&224==192{T=S
U=u
goto m
}
if i&240==224{goto X
}
if i&248!=240{goto Y
}
T=S
U=3
m:G=U+t
if uint32(R)<=uint32(G){goto Z
}
bs=int32(*_i8(a,uint32(F)+1))
if-64<=bs{goto aa
}
if i&224==192{goto ab
}
bt=int32(*_i8(a,uint32(F)+2))
if-65<bt{goto ac
}
if T!=0{goto ad
}
aw=0
bu=int32(*_i8(a,uint32(F)+3))
if-64<=bu{k=aw
l=h
p=u
goto b
}
v=G
n=aw
o=h
c:ax=v+1
if uint32(ax)<uint32(R){t=ax
E=n
h=o
goto V
}
ay=n
az=o
ae:k=ay
l=az
p=0
b:switch D{case 0:goto af
case 1:goto ag
case 2,3:goto ah
default:q=4
case 5:goto ai
}
d: *_i32(a,uint32(d)+8)=q
aH=q
goto z
U:ay=1
az=D
goto ae
W:if 31<uint32(i){v=t
n=E
o=h
goto c
}
if int32(1)<<(uint(i)%32)&9728!=0{goto aj
}
av=0
ak:if av!=0{v=t
n=E
o=h
goto c
}
v=t
n=E
o=1
goto c
aj:av=base.B2i32(uint32(i)<=13)
goto ak
X:T=1
U=2
goto m
Y:k=S
l=h
p=u
goto b
Z:k=0
l=h
p=u
goto b
aa:k=0
l=h
p=u
goto b
ab:v=G
n=0
o=h
goto c
ac:k=0
l=h
p=u
goto b
ad:v=G
n=0
o=h
goto c
ai:q=5
goto d
af:aD=1
if(k^-1|l)&aD==0{q=aD
goto d
}
aE=4
if k&l!=0{goto al
}
aF=3
am:if p!=0{goto an
}
aG=aF
ao:q=aG
goto d
ag:if l!=0{goto ap
}
aB=1
aq:if k!=0{goto ar
}
aC=5
as:q=aC
goto d
ah:if p!=0{goto at
}
aA=2
au:q=aA
goto d
at:aA=5
goto au
ap:aB=5
goto aq
ar:aC=aB
goto as
al:aF=aE
goto am
an:aG=aE
goto ao
k:if base.B2i32(l1==N)&base.B2i32(0<=N)!=0{goto h
}
by= *_i32(a,uint32(l0)+64)
f=by+base.I32_wrap_i64(l1)<<4
aK= *_i32(a,uint32(f))
if aK!=0{goto av
}
aw:bD= *_i32(a,uint32(f)+4)
if bD!=0{X=B
Y=b
goto i
}
aQ= *_i32(a,uint32(f))
c=Fn38022(m,104)
a=m.M
if c!=0{goto ax
}
ay: *_i32(a,uint32(f)+4)=c
if c!=0{X=B
Y=b
goto i
}
W=l0+8
if W!=0{goto az
}
g:if b!=0{goto aA
}
aB:return-1
B:return 0
C:bw= *_i32(a,uint32(b))
Fn38023(m,bw)
a=m.M
bx= *_i32(a,uint32(b)+12)
Fn38023(m,bx)
a=m.M
Fn38023(m,b)
a=m.M
goto D
E: *_i32(a,uint32(V)+4)=0
*_i32(a,uint32(V))=10
goto F
h:if b!=0{goto aC
}
aD:return 0
i:Z=0
aa=l0+8
aR=Fn37517(m,Y,Z,Z,aa)
a=m.M
if aR==Z{goto g
}
aS= *_i32(a,uint32(f)+4)
if aS!=0{aU=aS
goto n
}
aT= *_i32(a,uint32(f))
if aT!=0{aU=aT
goto n
}
r=0
o:bI= *_i32(a,uint32(l0)+92)
aX=0
bJ=Fn37432(m,bI,aR,l1,aX,aa)
a=m.M
if bJ==aX{goto g
}
if r!=0{goto aE
}
aF:x= *_i32(a,uint32(f)+4)
if X!=0{goto aG
}
bg= *_i32(a,uint32(x))
if bg&2!=0{goto aH
}
al=x
bi=bg
aI: *_i32(a,uint32(al)+48)=b
*_i32(a,uint32(al))=bi|2
return 0
aJ:bG= *_i32(a,uint32(f))
bH= *_i32(a,uint32(bG)+48)
X=1
Y=bH
goto i
av:H= *_i32(a,uint32(aK)+48)
aL=0
if b!=0{goto aK
}
aM=aL
aL:if aM==0{goto aM
}
aN=int32(*_u16(a,uint32(H)+4))
bz=int32(*_u16(a,uint32(b)+4))
if aN==bz{goto aN
}
aO=aL
aO:aP=aO
aP:if aP!=0{goto aJ
}
goto aw
aK:aM=H
goto aL
aM:aP=base.B2i32(H==b)
goto aP
aN:bA= *_i32(a,uint32(H))
bB= *_i32(a,uint32(b))
bC=Fn37983(m,bA,bB,aN)
a=m.M
aO=base.B2i32(bC==0)
goto aO
ax:if aQ!=0{goto aQ
}
z=0
*_i64(a,uint32(c)+32)=z
*_i64(a,uint32(c)+20)=z
*_i32(a,uint32(c)+16)= -1
w=0
*_u16(a,uint32(c)+12)=uint16(w)
*_i32(a,uint32(c)+8)=656191
bE=1
*_u16(a,uint32(c)+6)=uint16(bE)
*_u8(a,uint32(c)+4)=uint8(w)
*_i64(a,uint32(c)+40)=z
*_i64(a,uint32(c)+48)=z
*_i64(a,uint32(c)+56)=z
*_u16(a,uint32(c)+64)=uint16(w)
*_i32(a,uint32(c)+88)=w
*_u16(a,uint32(c)+84)=uint16(w)
*_i32(a,uint32(c)+80)=w
*_i64(a,uint32(c)+72)=z
*_i32(a,uint32(c)+68)= -2118778880
aR:bF=1
*_u8(a,uint32(c)+5)=uint8(bF)
*_i32(a,uint32(c))=0
goto ay
aQ:base.MemoryCopy(m,c,aQ,int32(104))
goto aR
az: *_i32(a,uint32(W)+4)=0
*_i32(a,uint32(W))=14
goto g
n:aV= *_i32(a,uint32(aU)+48)
if aV==0{goto aS
}
ab=0
aW=Fn37517(m,aV,ab,ab,aa)
a=m.M
if aW==ab{goto g
}
r=aW
goto o
aS:r=0
goto o
aE:g= *_i32(a,uint32(l0)+92)
I=0
if r!=0{goto aT
}
aY=I
aU:if aY==0{goto aV
}
cb= *_i64(a,uint32(g)+8)
if cb==0{goto j
}
aZ=int32(*_u8(a,uint32(r)))
if aZ==0{goto aW
}
a0=aZ
ac=r+1
a1=5381
aX:a2=a1*33+a0&255
a3=int32(*_u8(a,uint32(ac)))
if a3!=0{a0=a3
ac=ac+1
a1=a2
goto aX
}
ad=a2
aY:bK= *_i32(a,uint32(g)+16)
bL= *_i32(a,uint32(g))
bM=base.I32_rem_u_s(ad,bL)
a4=bK+bM<<2
a5= *_i32(a,uint32(a4))
if a5==0{goto j
}
ae=a5
ag=0
j=ae
af=ag
aZ:bN= *_i32(a,uint32(j)+28)
if bN!=ad{goto p
}
bO= *_i32(a,uint32(j))
bP=Fn37990(m,r,bO)
a=m.M
if bP!=0{goto p
}
cc= *_i64(a,uint32(j)+8)
if cc== -1{goto a0
}
*_i64(a,uint32(j)+16)= -1
e:goto aF
aT:aY=g
goto aU
aV:Fn37398(m,I,18,0)
a=m.M
goto e
q:goto e
j:Fn37398(m,I,9,0)
a=m.M
goto q
aW:ad=5381
goto aY
p:be= *_i32(a,uint32(j)+24)
if be!=0{ae=be
ag=j
j=ae
af=ag
goto aZ
}
goto j
a0:a6= *_i32(a,uint32(j)+24)
if af!=0{goto a1
}
*_i32(a,uint32(a4))=a6
a2:Fn38023(m,j)
a=m.M
cd= *_i64(a,uint32(g)+8)
bj=cd-1
*_i64(a,uint32(g)+8)=bj
ah= *_i32(a,uint32(g))
if uint32(ah)<257{goto e
}
if base.F64_ge(base.F64_convert_i64_u(bj),base.F64_mul(base.F64_convert_i32_u(ah),float64(0.01)))!=0{goto e
}
J=int32(uint32(ah)>>1)
ai= *_i32(a,uint32(g))
if J!=ai{goto a3
}
a4:bd=1
a5:if bd!=0{goto e
}
goto q
a1: *_i32(a,uint32(af)+24)=a6
goto a2
a3:aj=Fn38024(m,J,4)
a=m.M
if aj==0{goto a6
}
a8= *_i32(a,uint32(g)+16)
ce= *_i64(a,uint32(g)+8)
if ce==0{goto r
}
if ai==0{goto r
}
ak=0
a7:a9= *_i32(a,uint32(a8+ak<<2))
if a9!=0{goto a8
}
a9:bc=ak+1
if bc!=ai{ak=bc
goto a7
}
r:Fn38023(m,a8)
a=m.M
*_i32(a,uint32(g))=J
*_i32(a,uint32(g)+16)=aj
goto a4
a6:a7=0
Fn37398(m,I,14,a7)
a=m.M
bd=a7
goto a5
a8:A=a9
ba:ba= *_i32(a,uint32(A)+24)
bQ= *_i32(a,uint32(A)+28)
bR=base.I32_rem_u_s(bQ,J)
bb=aj+bR<<2
bS= *_i32(a,uint32(bb))
*_i32(a,uint32(A)+24)=bS
*_i32(a,uint32(bb))=A
if ba!=0{A=ba
goto ba
}
goto a9
aG:if x==0{goto h
}
bT=int32(*_u8(a,uint32(x)))
if bT&2==0{goto h
}
K= *_i32(a,uint32(x)+48)
if K!=0{goto bb
}
bc:y= *_i32(a,uint32(f)+4)
bW= *_i32(a,uint32(y))
bf=bW& -3
*_i32(a,uint32(y))=bf
if bf==0{goto bd
}
bZ= *_i32(a,uint32(f))
b0= *_i32(a,uint32(bZ)+48)
*_i32(a,uint32(y)+48)=b0
if b!=0{goto be
}
bf:return 0
bb:bU= *_i32(a,uint32(K))
Fn38023(m,bU)
a=m.M
bV= *_i32(a,uint32(K)+12)
Fn38023(m,bV)
a=m.M
Fn38023(m,K)
a=m.M
goto bc
bd:if y!=0{goto bg
}
bh: *_i32(a,uint32(f)+4)=0
if b!=0{goto bi
}
bj:return 0
bg:Fn37382(m,y)
a=m.M
Fn38023(m,y)
a=m.M
goto bh
bi:bX= *_i32(a,uint32(b))
Fn38023(m,bX)
a=m.M
bY= *_i32(a,uint32(b)+12)
Fn38023(m,bY)
a=m.M
Fn38023(m,b)
a=m.M
goto bj
be:b1= *_i32(a,uint32(b))
Fn38023(m,b1)
a=m.M
b2= *_i32(a,uint32(b)+12)
Fn38023(m,b2)
a=m.M
Fn38023(m,b)
a=m.M
goto bf
aH:L= *_i32(a,uint32(x)+48)
if L!=0{goto bk
}
bl:bh= *_i32(a,uint32(f)+4)
b5= *_i32(a,uint32(bh))
al=bh
bi=b5
goto aI
bk:b3= *_i32(a,uint32(L))
Fn38023(m,b3)
a=m.M
b4= *_i32(a,uint32(L)+12)
Fn38023(m,b4)
a=m.M
Fn38023(m,L)
a=m.M
goto bl
aA:b6= *_i32(a,uint32(b))
Fn38023(m,b6)
a=m.M
b7= *_i32(a,uint32(b)+12)
Fn38023(m,b7)
a=m.M
Fn38023(m,b)
a=m.M
goto aB
aC:b8= *_i32(a,uint32(b))
Fn38023(m,b8)
a=m.M
b9= *_i32(a,uint32(b)+12)
Fn38023(m,b9)
a=m.M
Fn38023(m,b)
a=m.M
goto aD
}
func Fn37912(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,ak,o,al,D,E,p,F,am,G,H,an,I,J,K,L int32
var k,ao,q,f,u,g,v,N,r,ap,O,s,l,P,Q,aq int32
var R,j,ar,d,h,S,T,U,V,i,t,w,W,b,x,y int32
var X,Y,Z,as,aa,z,ab,ac,ad,A,at,ae,af,ag,au,ah int32
var n,c,av,ai,aw,aj,B,e int32
_=av
C=0
ak=m.G0
o=ak-16
m.G0=o
if l1!=0{goto k
}
l:D=0
*_i32(a,uint32(l2))=D
e=D
a:m.G0=o+16
return e
m:E=1
*_i32(a,uint32(l2))=E
p=int32(*_u8(a,uint32(l0)))
switch p-63{case 0:goto n
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27:i=l0
t=p
w=C
goto i
case 28:goto o
case 29:goto p
default:}
if p==42{e= -5
goto a
}
i=l0
t=p
w=C
i:if 0<=base.I32_extend8_s(t){B=t
goto g
}
W=0
b=o+12
if i==W{goto q
}
if l1==0{goto b
}
x=int32(*_u8(a,uint32(i)))
y=base.I32_extend8_s(x)
if 0<=y{goto r
}
X= *(*int32)(unsafe.Add(a,_consts[151]))
if X!=0{goto s
}
Y=28255024
*(*int32)(unsafe.Add(a,_consts[151]))=Y
Z=Y
t:as= *_i32(a,uint32(Z))
if as==0{goto u
}
aa=x-194
if 50<uint32(aa){goto b
}
z= *_i32(a,uint32(aa<<2)+uint32(_consts[152]))
if uint32(l1)<=3{goto v
}
w:ac=int32(*_u8(a,uint32(i)+1))
ad=int32(uint32(ac)>>3)
if 7<uint32(ad-16|(ad+z>>26)){goto b
}
A=ac-128|z<<6
if 0<=A{goto x
}
at=int32(*_u8(a,uint32(i)+2))
ae=at-128
if 63<uint32(ae){goto b
}
af=A<<6
ag=ae|af
if 0<=af{goto y
}
au=int32(*_u8(a,uint32(i)+3))
ah=au-128
if 63<uint32(ah){goto b
}
if b==0{n=4
goto e
}
*_i32(a,uint32(b))=ah|ag<<6
c=4
c:av=base.B2i32(c<0)
if c<0{goto z
}
ai=c+w
A: *_i32(a,uint32(l2))=ai
aw= *_i32(a,uint32(o)+12)
if c<0{goto B
}
aj=aw
C:e=aj
goto a
k:al=int32(*_u8(a,uint32(l0)))
if al!=0{goto m
}
goto l
j: *_i32(a,uint32(l2))=1
e=91
goto a
g:e=B&255
goto a
n:e= -4
goto a
o:if l1!=1{goto D
}
k=E
E:if uint32(k)<uint32(l1){goto F
}
q=k
G:if uint32(l1)<=uint32(q){h=q
goto f
}
f=q
H:u=int32(*_u8(a,uint32(l0+f)))
if u==0{h=f
goto f
}
if u==93{h=f
goto f
}
g=f+1
if uint32(l1)<=uint32(g){d=g
goto d
}
if u!=91{d=g
goto d
}
v=int32(*_u8(a,uint32(l0+g)))
if v==0{d=g
goto d
}
N=v-46
if 15<uint32(N){d=g
goto d
}
if int32(1)<<(uint(N)%32)&36865==0{d=g
goto d
}
r=f+2
if uint32(r)<uint32(l1){goto I
}
s=r
J:if uint32(l1)<=uint32(s){j=s
goto h
}
l=s
K:P=l0+l
Q=int32(*_u8(a,uint32(P)))
if Q==0{j=l
goto h
}
if Q==93{goto L
}
M:R=l+1
if l1!=R{l=R
goto K
}
*_i32(a,uint32(l2))=1
e=91
goto a
p:F=92
if l3&2!=0{B=F
goto g
}
am=int32(*_u8(a,uint32(l0)+1))
if am==0{B=F
goto g
}
*_i32(a,uint32(l2))=2
G=1
H=l0+G
an=int32(*_u8(a,uint32(H)))
i=H
t=an
w=G
goto i
D:I=2
J=int32(*_u8(a,uint32(l0)+1))
if J==33{goto N
}
K=1
O:if J==94{goto P
}
L=K
Q:k=L
goto E
N:K=I
goto O
P:L=I
goto Q
F:ao=int32(*_u8(a,uint32(l0+k)))
q=k+base.B2i32(ao==93)
goto G
f:if l1==h{goto j
}
S=int32(*_u8(a,uint32(l0+h)))
if S!=0{goto R
}
T=91
S:U=1
if S!=0{goto T
}
V=U
U: *_i32(a,uint32(l2))=V
e=T
goto a
V:h=d
goto f
d:if uint32(d)<uint32(l1){f=d
goto H
}
goto V
I:ap=int32(*_u8(a,uint32(l0+r)))
if ap!=0{goto W
}
O=r
X:s=O
goto J
W:O=f+3
goto X
h:if l1==j{goto j
}
ar=int32(*_u8(a,uint32(l0+j)))
if ar==0{h=j
goto f
}
d=j+1
goto d
L:aq=int32(*_u8(a,uint32(P-1)))
if aq==v{j=l
goto h
}
goto M
R:T= -3
goto S
T:V=h+U
goto U
q:c=0
goto c
e:c=n
goto c
b: *(*int32)(unsafe.Add(a,_consts[72]))=25
n= -1
goto e
r:if b!=0{goto Y
}
Z:c=base.B2i32(y!=0)
goto c
Y: *_i32(a,uint32(b))=x
goto Z
s:Z=X
goto t
u:if b==0{n=1
goto e
}
*_i32(a,uint32(b))=y&57343
c=1
goto c
v:ab=6
if z<<(uint(l1*ab-ab)%32)<0{goto b
}
goto w
x:if b==0{n=2
goto e
}
*_i32(a,uint32(b))=A
c=2
goto c
y:if b==0{n=3
goto e
}
*_i32(a,uint32(b))=ag
c=3
goto c
z:ai=W
goto A
B:aj= -2
goto C
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
