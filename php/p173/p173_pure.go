//go:build !arm64 && !amd64

package p173
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p172"
"math"
"unsafe"
)
func Fn837(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,b,O,P,Q,R,S,T,l,v,U,w,x,n,c,V int32
var o,W,p,q,X,Y,y,Z,z,A,d,r,B,s,aa,ab int32
var g,ac,ad,h,ae,af,C,D,ag,ah,f,ai,t,aj,E,F int32
var i,G,ak,al,H,j,u,am,an,I,ao,J,ap,aq,k,K int32
var ar,as,at,L int32
var N int64
_=as
e=m.G0
b=e+ -64
m.G0=b
*_i64(a,uint32(b)+40)=2
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(e+-32))=e+ -24
P= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+20)=P
*_i32(a,uint32(b)+28)=e+ -8
*_i32(a,uint32(b)+24)=e+ -4
*_i32(a,uint32(b)+16)=e+ -12
Q=Fn11538(m,O,8784305,e+-48)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
N= *_i64(a,uint32(b)+40)
if 6<=uint64(N){goto g
}
T= *_i32(a,uint32(b)+52)
l= *_i32(a,uint32(T))
v= *_i32(a,uint32(b)+56)
if N==4{goto c
}
if v!=0{goto c
}
*_i32(a,uint32(l1)+8)=6
U= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(l1))=U
b:m.G0=b- -64
return
a:return
g:Fn11511(m,3,9274554,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
c:w=64
x=base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v),float64(1.015)))+23
if uint32(x)<=uint32(w){goto h
}
n=x
i:c=Fn11474(m,(n+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c==0{goto b
}
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=0
o=l-88
W= *_i32(a,uint32(b)+60)
*_i32(a,uint32(o))=W
p=l-76
*_i32(a,uint32(p))=c+20
q=l-72
*_i32(a,uint32(q))=n
X= *_i32(a,uint32(b)+56)
*_i32(a,uint32(l-84))=X
Y= *_i32(a,uint32(b)+40)
y=Fn14998(m,o,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
switch y{case 0:goto j
case 1:k=c
goto d
default:j=c
u=y
}
k:am=int32(*_u8(a,uint32(j)+4))
if am&64!=0{goto e
}
an= *_i32(a,uint32(j))
I=an-1
*_i32(a,uint32(j))=I
if I!=0{goto e
}
Fn11415(m,j)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e:if uint32(u-3)<4294967287{goto l
}
J=2-u
m:ap= *_i32(a,uint32(J<<2)+uint32(_consts[2]))
*_i32(a,uint32(b))=ap
Fn10898(m,0,2,9520702,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
h:n=w
goto i
d:K= *_i32(a,uint32(p))
ar=0
*_u8(a,uint32(K))=uint8(ar)
*_i32(a,uint32(k)+16)=K-k-20
as=Fn14996(m,o)
a=m.M
*_i32(a,uint32(l1))=k
at= *_i32(a,uint32(k)+4)
if at&64!=0{goto n
}
L=262
o: *_i32(a,uint32(l1)+8)=L
goto b
j:z= *_i32(a,uint32(q))
if z==0{goto p
}
i=c
q:G= *_i32(a,uint32(p))
ak=0
*_u8(a,uint32(G))=uint8(ak)
*_i32(a,uint32(i)+16)=G-i-20
*_i32(a,uint32(l1))=i
al= *_i32(a,uint32(i)+4)
if al&64!=0{goto r
}
H=262
s: *_i32(a,uint32(l1)+8)=H
goto b
p:A= *_i32(a,uint32(c)+16)
d=c
r=A
B=A-z
t:s=r- -64
aa=int32(*_u8(a,uint32(d)+4))
if aa&64!=0{goto f
}
ab= *_i32(a,uint32(d))
if ab!=1{goto f
}
g=Fn11467(m,d,1,s,24)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=s
ad= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=ad& -513
f=g
u: *_i32(a,uint32(q))=64
*_i32(a,uint32(p))=f+B+20
ai= *_i32(a,uint32(b)+40)
t=Fn14998(m,o,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if t!=0{goto v
}
E= *_i32(a,uint32(f)+16)
F= *_i32(a,uint32(q))
if F==0{d=f
r=E
B=E-F
goto t
}
i=f
goto q
f:h=Fn11462(m,(r+92)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(h)+16)=s
*_i64(a,uint32(h))=94489280513
*_i64(a,uint32(h)+8)=0
af= *_i32(a,uint32(d)+16)
C=af+1
if C!=0{goto w
}
x:ag=int32(*_u8(a,uint32(d)+4))
if ag&64==0{goto y
}
z:f=h
goto u
w:D=20
base.MemoryCopy(m,h+D,d+D,C)
goto x
y:ah= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ah-1
goto z
v:if t!=1{j=f
u=t
goto k
}
k=f
goto d
r:H=6
goto s
l:J=9
goto m
n:L=6
goto o
}
func Fn1454(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ad,c,ae,B,af,ag,ah,h,o,C,ai,aj,ak,al,D,E int32
var am,an,ao,d,b,F,ap,G,H,aq,ar,I,as,J,K,L int32
var at,au,p,av,aw,ax,ay,N,az,aA,aB,aC,e,q,O,aD int32
var r,P,aE,k,aF,aG,aH,s,t,aI,aJ,aK,aL,g,u,Q int32
var aM,i,aN,aO,R,l,v,S,aP,j,aQ,aR,T,aS,aT,f int32
var U,V,aU,w,W,aV,X,Y,aW,x,Z,aX,aY,aZ,a0,y int32
var aa,z,A,ab,a1,ac,n,a2 int32
_,_=aq,aS
ad=m.G0
c=ad-48
m.G0=c
ae= *_i32(a,uint32(l0)+28)
if l3&1!=0{goto q
}
B=27973360
r:af= *_i32(a,uint32(B))
*_i32(a,uint32(c)+36)=af
*_i32(a,uint32(c)+32)=c+44
ag=Fn11538(m,ae,9242667,c+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag== -1{goto b
}
h= *_i32(a,uint32(l0)+16)
o=h-16
C= *_i32(a,uint32(o))
if C==0{goto s
}
al= *_i32(a,uint32(c)+44)
D= *_i32(a,uint32(al))
E= *_i32(a,uint32(D-16))
if E==0{goto t
}
d= *_i32(a,uint32(C))
b= *_i32(a,uint32(E))
if l3&1!=0{goto u
}
I= *_i32(a,uint32(b)+32)
if I==0{goto c
}
as= *_i32(a,uint32(d)+32)
if I==as{goto c
}
J= *_i32(a,uint32(h-12))
if J!=0{goto v
}
w:L=10401464
x:at=int32(*_u8(a,uint32(L)+9))
Fn1428(m,4,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=c+48
return
q:B=27973424
goto r
a:return
s:ai= *_i32(a,uint32(h)+16)
aj= *_i32(a,uint32(ai)+4)
*_i32(a,uint32(c))=aj
Fn13876(m,0,9202913,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
t:am= *_i32(a,uint32(D)+16)
an= *_i32(a,uint32(am)+4)
*_i32(a,uint32(c)+16)=an
Fn13876(m,0,9202913,c+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
c:p= *_i32(a,uint32(b)+36)
if l2==0{goto h
}
if p==0{goto h
}
av= *_i32(a,uint32(b)+8)
aw= *_i32(a,uint32(p)+8)
ax=Fn15437(m,d,av,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
e=ax
i:q=0
O=1
if e==q{s=O
t=q
goto f
}
aD= *_i32(a,uint32(e)+4)
if aD==16{s=O
t=q
goto f
}
r=0
if e==r{k=r
goto j
}
P= *_i32(a,uint32(e))
if P==0{k=r
goto j
}
aE= *_i32(a,uint32(P)+8)
k=aE
j:if k==0{goto k
}
aF= *_i32(a,uint32(k))
aG= *_i32(a,uint32(aF))
if aG!=b{goto k
}
*_i32(a,uint32(l1)+8)=1
goto b
u:F= *_i32(a,uint32(b)+20)
if F==0{goto l
}
if d==F{goto l
}
Fn1428(m,10,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
l:G= *_i32(a,uint32(b)+32)
if G==0{goto c
}
H= *_i32(a,uint32(d)+32)
if G==H{goto c
}
aq=Fn1374(m,b,o,H)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
v:K= *_i32(a,uint32(J)+4)
if K!=0{L=K
goto x
}
goto w
h:N= *_i32(a,uint32(b)+8)
if p==0{goto y
}
aB=Fn15436(m,d,N)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e=aB
goto i
y:az=Fn15437(m,d,N,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
e=az
goto i
f:aI= *_i32(a,uint32(b)+20)
if aI!=0{goto z
}
A:aK= *_i32(a,uint32(b)+32)
if aK!=0{goto e
}
aL= *_i32(a,uint32(d)+32)
if aL==0{goto e
}
g= *_i32(a,uint32(h-12))
if g==0{goto e
}
u=0
if b==u{i=u
goto m
}
Q= *_i32(a,uint32(b))
if Q==0{i=u
goto m
}
aM= *_i32(a,uint32(Q)+8)
i=aM
m:if i==0{goto n
}
aN= *_i32(a,uint32(i)+4)
if aN!=0{goto n
}
*_i32(a,uint32(i)+4)=g
aO= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=aO+1
n:R= *_i32(a,uint32(b)+12)
if R!=0{goto B
}
e:aS=Fn15399(m,d,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f= *_i32(a,uint32(h-12))
if l3&1==0{goto C
}
if f!=0{goto D
}
E:aX= *_i32(a,uint32(b)+40)
if aX==2{goto d
}
aY= *_i32(a,uint32(b)+32)
aZ= *_i32(a,uint32(aY)+4)
if aZ!=13{goto d
}
a0= *_i32(a,uint32(b)+36)
if a0!=0{goto d
}
y= *_i32(a,uint32(b)+8)
aa=9021539
if y==aa{goto F
}
if y==0{goto G
}
z=y
A=aa
H:ab=int32(*_u8(a,uint32(z)))
a1=int32(*_u8(a,uint32(A)))
if ab!=a1{goto I
}
ac=1
if ab!=0{z=z+ac
A=A+ac
goto H
}
n=1
g:if n==0{goto d
}
*_i32(a,uint32(b)+40)=2
d:if s==0{goto J
}
*_i32(a,uint32(l1)+8)=1
goto b
k:Fn15401(m,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
s=0
t=e
goto f
z:Fn15401(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto A
B:l=R
K:v=0
if l==v{j=v
goto o
}
S= *_i32(a,uint32(l))
if S==0{j=v
goto o
}
aP= *_i32(a,uint32(S)+8)
j=aP
o:if j==0{goto p
}
aQ= *_i32(a,uint32(j)+4)
if aQ!=0{goto p
}
*_i32(a,uint32(j)+4)=g
aR= *_i32(a,uint32(g)+20)
*_i32(a,uint32(g)+20)=aR+1
p:T= *_i32(a,uint32(l)+24)
if T!=0{l=T
goto K
}
goto e
C:if f!=0{goto L
}
M:Fn1582(m,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto d
L:U= *_i32(a,uint32(f)+8)
V=2
aU=int32(*_u8(a,uint32(f)+24))
if aU==V{goto N
}
w=3
O:if uint32(w)<uint32(U){goto P
}
W=w
Q: *_i32(a,uint32(f)+8)=W
goto M
N:w=V
goto O
P:W=U
goto Q
D:X= *_i32(a,uint32(f)+8)
Y=2
aW=int32(*_u8(a,uint32(f)+24))
if aW==Y{goto R
}
x=3
S:if uint32(x)<uint32(X){goto T
}
Z=x
U: *_i32(a,uint32(f)+8)=Z
goto E
R:x=Y
goto S
T:Z=X
goto U
F:n=1
goto g
G:n=0
goto g
I:n=0
goto g
J:Fn1735(m,t,l1,o)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
goto b
}
func Fn2395(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,k,V,e,W,f,c,X,Y,g,Z,w,aa,l,n int32
var x,y,z,h,A,i,B,ab,o,ac,ad,ae,p,af,ag,C int32
var ah,ai,q,D,aj,E,ak,r,al,am,an,ao,F,G,H,I int32
var ap,J,s,aq,ar,as,K,at,t,au,av,aw,L,ax,ay,d int32
var az,aA,aB,aC,N,O,aD,aE,aF,aG,P,aH,aI,Q,aJ,aK int32
var aL int32
var aM,aN,R,j,u,S,v,T,aO int64
_,_=aA,aE
U=m.G0
b=U-32
m.G0=b
*_i64(a,uint32(b)+24)=2
*_i64(a,uint32(b)+16)=0
k= *_i32(a,uint32(l0)+28)
if uint32(k-6)<=4294967292{goto l
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[3]))
X=int32(*_u8(a,uint32(l0)+56))
if X==8{goto m
}
o=c
n:if o==0{goto o
}
ad= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,ad+20,0,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=b+32
return
l:Fn11502(m,3,5)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
W=m.ExcPending
if W==0{goto b
}
a:return
e:p=l0- -64
af=int32(*_u8(a,uint32(l0)+72))
if af==6{goto p
}
C=Fn11520(m,p,2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if C!=0{q=C
goto g
}
Fn11503(m,9,2,0,4,p)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
m:if c==0{goto e
}
Y= *_i32(a,uint32(f))
g= *_i32(a,uint32(Y)+16)
if g==c{goto e
}
Z=int32(*_u8(a,uint32(c)+16))
if Z&1!=0{goto q
}
z=g
r:h= *_i32(a,uint32(z)+8)
A=base.B2i32(h==c)
if h==c{i=A
goto f
}
if h!=0{z=h
goto r
}
i=A
f:B=i
s:if B!=0{goto e
}
ab= *(*int32)(unsafe.Add(a,_consts[3]))
o=ab
goto n
q:w= *_i32(a,uint32(g)+312)
if w==0{goto t
}
aa= *_i32(a,uint32(g)+328)
l=aa
n=w-1
u:x= *_i32(a,uint32(l))
y=base.B2i32(x==c)
if x==c{i=y
goto f
}
if n!=0{l=l+4
n=n-1
goto u
}
i=y
goto f
t:B=0
goto s
o:Fn11503(m,9,1,0,18,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
g:D=l0+80
aj=int32(*_u8(a,uint32(l0)+88))
if aj==9{goto v
}
w:F= *(*int32)(unsafe.Add(a,_consts[4]))
if F!=0{goto x
}
G=9
y:H=0
if F!=0{goto z
}
I=14
A:Fn11503(m,G,3,H,I,D)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
p:ag= *_i32(a,uint32(p))
q=ag
goto g
h:J= *_i32(a,uint32(r)+20)
if k==3{goto c
}
s=l0+96
aq=int32(*_u8(a,uint32(l0)+104))
if aq==4{goto B
}
ar=Fn11526(m,s,b+24,4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto i
}
K=0
Fn11503(m,9,4,K,K,s)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
v:E= *_i32(a,uint32(q)+16)
ak= *(*int32)(unsafe.Add(a,_consts[5]))
r= *_i32(a,uint32(D))
al= *_i32(a,uint32(r)+16)
if ak==al{goto h
}
am= *(*int32)(unsafe.Add(a,_consts[6]))
an= *_i32(a,uint32(r)+16)
if am==an{goto h
}
Fn11510(m,3,8987137,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto w
x:G=1
goto y
z:I=H
goto A
c:ay= *_i32(a,uint32(f))
d= *_i32(a,uint32(ay-8))
if d==0{goto C
}
R= *_i64(a,uint32(b)+24)
if uint64(R-3)<=18446744073709551613{goto D
}
N=q+20
j= *_i64(a,uint32(b)+16)
O= *_i32(a,uint32(d)+uint32(_consts[7]))
if O!=0{goto j
}
if j!= -1{goto j
}
*_i64(a,uint32(b)+16)=0
d:aG=int32(*_u8(a,uint32(d)+uint32(_consts[8])))
if aG==1{goto E
}
aI=1
*_u16(a,uint32(d)+uint32(_consts[9]))=uint16(aI)
aO= *_i64(a,uint32(b)+16)
Q=Fn2429(m,d,N,E,J,base.I32_wrap_i64(R),aO)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if Q==0{goto F
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(Q)
goto b
i:if k!=5{goto c
}
t=l0+112
au=int32(*_u8(a,uint32(l0)+120))
if au==4{goto G
}
av=Fn11526(m,t,b+16,5)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto c
}
L=0
Fn11503(m,9,5,L,L,t)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
B:aM= *_i64(a,uint32(s))
*_i64(a,uint32(b)+24)=aM
goto i
G:aN= *_i64(a,uint32(t))
*_i64(a,uint32(b)+16)=aN
goto c
C:az= *(*int32)(unsafe.Add(a,_consts[10]))
aA=Fn11970(m,az,9048492,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
D:Fn11511(m,4,9168283,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
j:if O==0{goto d
}
if j==0{goto d
}
if j== -1{goto H
}
T=j
I:aE=Fn11225(m,J,T,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto d
H:u=Fn2426(m,d,N,E)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
S=0
if S<u{goto J
}
v=S
K: *_i64(a,uint32(b)+16)=v
if u<=0{goto d
}
T=v
goto I
J:v=u
goto K
E:P=0
Fn13876(m,P,8544709,P)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
F:aK=int32(*_u8(a,uint32(d)+148))
if aK!=0{goto L
}
k: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
L: *_i32(a,uint32(b))=d+148
Fn10898(m,0,2,8635152,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto k
goto k
}
func Fn2427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64)int32{a:=m.M
var c,B,b,C,g,D,E,F,G,H,h,i,j,k,I,J int32
var K,e,l,L,N,n,O,o,P,Q,R,S,T,p,q,r int32
var s,U,V,W,t,u,X,Y,Z,aa,v,w,x,y,ab,ac int32
var ad,f,z,A,ae,af,ag,ah,ai,aj,d int32
c=0
B=m.G0
b=B-48
m.G0=b
if l0==c{d=c
goto c
}
C=int32(*_u8(a,uint32(l0)+uint32(_consts[8])))
if C==1{goto h
}
E= *_i32(a,uint32(l0)+uint32(_consts[11]))
if E==0{goto d
}
Fn2411(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
G=Fn2408(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto b
}
h=l0+148
i:i=int32(*_u8(a,uint32(h)))
if 9<uint32((i-48)&255){goto e
}
j=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((j-48)&255){goto e
}
k=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((k-48)&255){goto e
}
I=int32(*_u8(a,uint32(l0)+151))
if I==32{goto j
}
e:J=Fn2408(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto i
}
b:Fn2411(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=c
c:m.G0=b+48
return d
h:g=0
Fn10898(m,g,2,8901525,g)
a=m.M
D=m.ExcPending
if D==0{d=c
goto c
}
a:return 0
d:L=Fn2419(m,l0,l4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto b
}
n=Fn2420(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if n==0{goto b
}
if 0<l5{goto k
}
l:X=Fn2415(m,l0,9223966,4,l2,l3)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto b
}
*_i32(a,uint32(l0)+144)=0
Z=Fn2408(m,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto b
}
v=l0+148
m:w=int32(*_u8(a,uint32(v)))
if 9<uint32((w-48)&255){goto f
}
x=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((x-48)&255){goto f
}
y=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((y-48)&255){goto f
}
ab=int32(*_u8(a,uint32(l0)+151))
if ab==32{goto n
}
f:ac=Fn2408(m,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto m
}
goto b
j:e=i*100+j*10+k-5328
*_i32(a,uint32(l0)+144)=e
base.MemoryCopy(m,h,l0+152,int32(4092))
l= *_i32(a,uint32(l0)+uint32(_consts[12]))
if l!=0{goto o
}
p:if e==250{goto d
}
if e!=226{goto b
}
goto d
o: *_i32(a,uint32(l0)+uint32(_consts[12]))=l-4
goto p
k: *_i64(a,uint32(b))=l5
o=Fn11088(m,b+16,20,9012999,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if o<0{goto b
}
Q=Fn2415(m,l0,9183509,4,b+16,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto b
}
*_i32(a,uint32(l0)+144)=0
S=Fn2408(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto b
}
p=l0+148
q:q=int32(*_u8(a,uint32(p)))
if 9<uint32((q-48)&255){goto g
}
r=int32(*_u8(a,uint32(l0)+149))
if 9<uint32((r-48)&255){goto g
}
s=int32(*_u8(a,uint32(l0)+150))
if 9<uint32((s-48)&255){goto g
}
U=int32(*_u8(a,uint32(l0)+151))
if U==32{goto r
}
g:V=Fn2408(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto q
}
goto b
r:t=q*100+r*10+s-5328
*_i32(a,uint32(l0)+144)=t
base.MemoryCopy(m,p,l0+152,int32(4092))
u= *_i32(a,uint32(l0)+uint32(_consts[12]))
if u!=0{goto s
}
t:if t!=350{goto b
}
goto l
s: *_i32(a,uint32(l0)+uint32(_consts[12]))=u-4
goto t
n:f=w*100+x*10+y-5328
*_i32(a,uint32(l0)+144)=f
base.MemoryCopy(m,v,l0+152,int32(4092))
z= *_i32(a,uint32(l0)+uint32(_consts[12]))
if z!=0{goto u
}
v:if base.B2i32(f!=150)&base.B2i32(f!=125)!=0{goto b
}
A=Fn2421(m,n,l0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if A==0{goto b
}
af=0
*_u8(a,uint32(l0)+uint32(_consts[13]))=uint8(af)
*_i32(a,uint32(l0)+uint32(_consts[14]))=l1
*_i32(a,uint32(l0)+uint32(_consts[11]))=A
ag=1
*_u8(a,uint32(l0)+uint32(_consts[15]))=uint8(ag)
ah=Fn2428(m,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=ah
goto c
u: *_i32(a,uint32(l0)+uint32(_consts[12]))=z-4
goto v
}
func Fn2515(m*base.Module,l0 int32,l1 int32){a:=m.M
var aD,b,aE,T,aF,j,aG,k,e,aH,aI,l,aJ,U,aK,x int32
var y,V,W,X,n,Y,o,Z,aL,z,aM,A,aN,aO,aP,aa int32
var aQ,aR,aS,B,aT,aU,aV,ab,aW,C,aX,aY,aZ,ac,a0,D int32
var a1,a2,a3,ad,a4,E,a5,a6,a7,ae,a8,a9,f,af,p,g int32
var ba,ag,c,bb,d,q,ah,bc,h,ai,r,aj,bd,i,ak,al int32
var am,F,G,H,I,J,an,ao,ap,aq,ar,K,s,t,L,u int32
var v int32
var be,bf,bg,bh,as,bi,at,au,av,N,O,aw,w,P,Q,R int64
var S,ax,ay,az,aA,aB,aC int64
aD=m.G0
b=aD-48
m.G0=b
aE= *_i32(a,uint32(l0)+28)
if aE!=6{goto l
}
k=l0+48
e= *(*int32)(unsafe.Add(a,_consts[16]))
aH=int32(*_u8(a,uint32(l0)+56))
if aH==8{goto m
}
z=e
n:if z!=0{goto o
}
Fn11503(m,9,1,0,18,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
b:m.G0=b+48
return
l:T=6
Fn11502(m,T,T)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
j=0
Fn11503(m,1,j,j,j,j)
a=m.M
aG=m.ExcPending
if aG==0{goto b
}
a:return
h:B=l0+80
aT=int32(*_u8(a,uint32(l0)+88))
if aT==4{goto p
}
aU=Fn11526(m,B,b+32,3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU!=0{goto i
}
ab=0
Fn11503(m,9,3,ab,ab,B)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
o:aR= *_i32(a,uint32(z)+4)
Fn11503(m,3,1,aR+20,0,k)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
e:A=l0- -64
aN=int32(*_u8(a,uint32(l0)+72))
if aN==4{goto q
}
aO=Fn11526(m,A,b+40,2)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto h
}
aa=0
Fn11503(m,9,2,aa,aa,A)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
m:if e==0{goto e
}
aI= *_i32(a,uint32(k))
l= *_i32(a,uint32(aI)+16)
if l==e{goto e
}
aJ=int32(*_u8(a,uint32(e)+16))
if aJ&1!=0{goto r
}
X=l
s:n= *_i32(a,uint32(X)+8)
Y=base.B2i32(n==e)
if n==e{o=Y
goto f
}
if n!=0{X=n
goto s
}
o=Y
f:Z=o
t:if Z!=0{goto e
}
aL= *(*int32)(unsafe.Add(a,_consts[16]))
z=aL
goto n
r:U= *_i32(a,uint32(l)+312)
if U==0{goto u
}
aK= *_i32(a,uint32(l)+328)
x=aK
y=U-1
v:V= *_i32(a,uint32(x))
W=base.B2i32(V==e)
if V==e{o=W
goto f
}
if y!=0{x=x+4
y=y-1
goto v
}
o=W
goto f
u:Z=0
goto t
q:be= *_i64(a,uint32(A))
*_i64(a,uint32(b)+40)=be
goto h
i:C=l0+96
aX=int32(*_u8(a,uint32(l0)+104))
if aX==4{goto w
}
aY=Fn11526(m,C,b+24,4)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY!=0{goto j
}
ac=0
Fn11503(m,9,4,ac,ac,C)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto b
p:bf= *_i64(a,uint32(B))
*_i64(a,uint32(b)+32)=bf
goto i
j:D=l0+112
a1=int32(*_u8(a,uint32(l0)+120))
if a1==4{goto x
}
a2=Fn11526(m,D,b+16,5)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto k
}
ad=0
Fn11503(m,9,5,ad,ad,D)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
w:bg= *_i64(a,uint32(C))
*_i64(a,uint32(b)+24)=bg
goto j
k:E=l0+128
a5=int32(*_u8(a,uint32(l0)+136))
if a5==4{goto y
}
a6=Fn11526(m,E,b+8,6)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if a6==0{goto z
}
bi= *_i64(a,uint32(b)+8)
at=bi
A:a9= *_i32(a,uint32(k))
f= *_i32(a,uint32(a9-8))
af= *_i32(a,uint32(b)+40)
p= *_i32(a,uint32(b)+32)
g=base.I32_wrap_i64(at)
ba= *_i32(a,uint32(b)+24)
ag=1
c=ba>>(uint(ag)%32)
bb= *_i32(a,uint32(b)+16)
d=bb>>(uint(ag)%32)
q=0
if c|d|d<q{goto B
}
if c==0{h=q
goto c
}
if d==0{h=q
goto c
}
if d==0{h=q
goto c
}
ah=base.I32_div_u_s(int32(2147483647),d)
if ah<c{h=1
goto c
}
bc=base.I32_div_u_s(ah,d)
h=base.B2i32(bc<c)
c:ai=h
C:if ai!=0{goto g
}
r=0
if d|c|c<r{goto D
}
if d==0{i=r
goto d
}
if c==0{i=r
goto d
}
if c==0{i=r
goto d
}
aj=base.I32_div_u_s(int32(2147483647),c)
if aj<d{i=1
goto d
}
bd=base.I32_div_u_s(aj,c)
i=base.B2i32(bd<d)
d:ak=i
E:if ak!=0{goto g
}
al=c+af
Fn2721(m,f,al,p,g)
a=m.M
am=af-c
Fn2721(m,f,am,p,g)
a=m.M
if c<=0{goto g
}
au=base.I64_extend_i32_s(d)
av=au*au
N=1
O=base.I64_extend_i32_s(c)
aw=O*av
F=p
G=p
H=c
w=aw
I=am
J=al
P=0
Q=aw<<(uint(N)%64)
F:if 0<w{goto G
}
aq=F
ar=G
ax=w
ay=P
H:K=1
az=Q-av<<(uint(N)%64)
s=aq
t=ar
L=H-K
aA=ax+az
u=I+K
v=J-K
aB=ay
aC=az
I:Fn2721(m,f,u,t,g)
a=m.M
Fn2721(m,f,u,s,g)
a=m.M
Fn2721(m,f,v,t,g)
a=m.M
Fn2721(m,f,v,s,g)
a=m.M
if 0<L{F=s
G=t
H=L
w=aA
I=u
J=v
P=aB
Q=aC
goto F
}
g: *_i32(a,uint32(l1)+8)=3
goto b
x:bh= *_i64(a,uint32(D))
*_i64(a,uint32(b)+16)=bh
goto k
y:as= *_i64(a,uint32(E))
*_i64(a,uint32(b)+8)=as
at=as
goto A
z:ae=0
Fn11503(m,9,6,ae,ae,E)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
B:ai=1
goto C
D:ak=1
goto E
G:an=1
ao=F-an
ap=G+an
R=P+O*O<<(uint(N)%64)
S=w-R
if 0<S{s=ao
t=ap
L=H
aA=S
u=I
v=J
aB=R
aC=Q
goto I
}
aq=ao
ar=ap
ax=S
ay=R
goto H
}
func Fn2606(m*base.Module,l0 float64,l1 float64)float64{c:=m.M
var q,f,a,y,i,j,z,A,B,C,d,D,k,l,E,F float64
var G,H,e,r,b,s,t,u,v,n,w float64
var x,I,g,o,J,K,h,p,L int32
q=float64(0)
if base.F64_ne(l0,q)!=0{f=base.F64_mul(l0,float64(3.141592653589793))
if base.F64_eq(f,float64(0))!=0{n=q
}else{x=base.F64_lt(f,float64(0))
if x!=0{a=base.F64_neg(f)
}else{a=f
}
if base.F64_lt(a,float64(8))!=0{n=base.F64_mul(f,base.F64_div(base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,float64(2701.1227108923235))),float64(-4.695753530642996e+06)))),float64(3.4132341823017006e+09)))),float64(-1.3229834803321265e+12)))),float64(2.9087952638347756e+14)))),float64(-3.588817569910106e+16)))),float64(2.3164335806340024e+18)))),float64(-6.672106568924916e+19)))),float64(5.811993540016061e+20)),base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_mul(a,base.F64_add(base.F64_mul(a,a),float64(1606.9315734814877)))),float64(1.5017935949985855e+06)))),float64(1.013863514358674e+09)))),float64(5.2437102621676495e+11)))),float64(2.0816612213076075e+14)))),float64(6.092061398917522e+16)))),float64(1.185770712190321e+19)))),float64(1.1623987080032122e+21))))
}else{I=m.G0
g=I-16
m.G0=g
o=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32))&2147483647
if uint32(o)<=1072243195{if uint32(o)<1045430272{d=a
}else{y=Fn37865(m,a,float64(0),0)
c=m.M
d=y
}
}else{if 2146435072<=uint32(o){d=base.F64_sub(a,a)
}else{J=Fn37864(m,a,g)
c=m.M
i= *(*float64)(unsafe.Add(c,uint32(g)+8))
j= *(*float64)(unsafe.Add(c,uint32(g)))
switch J&3-1{case 0:A=Fn37863(m,j,i)
c=m.M
d=A
case 1:B=Fn37865(m,j,i,1)
c=m.M
d=base.F64_neg(B)
case 2:C=Fn37863(m,j,i)
c=m.M
d=base.F64_neg(C)
default:z=Fn37865(m,j,i,1)
c=m.M
d=z
}
}
}
m.G0=g+16
K=m.G0
h=K-16
m.G0=h
p=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(a))>>32))&2147483647
if uint32(p)<=1072243195{if uint32(p)<1044816030{e=float64(1)
}else{D=Fn37863(m,a,float64(0))
c=m.M
e=D
}
}else{if 2146435072<=uint32(p){e=base.F64_sub(a,a)
}else{L=Fn37864(m,a,h)
c=m.M
k= *(*float64)(unsafe.Add(c,uint32(h)+8))
l= *(*float64)(unsafe.Add(c,uint32(h)))
switch L&3-1{case 0:F=Fn37865(m,l,k,1)
c=m.M
e=base.F64_neg(F)
case 1:G=Fn37863(m,l,k)
c=m.M
e=base.F64_neg(G)
case 2:H=Fn37865(m,l,k,1)
c=m.M
e=H
default:E=Fn37863(m,l,k)
c=m.M
e=E
}
}
}
m.G0=h+16
r=float64(0.7071067811865475)
b=base.F64_div(float64(8),a)
s=float64(35224.66491336798)
t=base.F64_mul(b,b)
u=base.F64_mul(base.F64_sqrt(base.F64_div(float64(2),base.F64_mul(a,float64(3.141592653589793)))),base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(d,e),r),base.F64_div(base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,float64(1.2571716929145342))),float64(211.15291828539623)))),float64(4985.4832060594335)))),float64(31353.963110915956)))),float64(62758.84524716128)))),s),base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(t,float64(203.07751891347593)))),float64(4930.396490181089)))),float64(31240.406381904104)))),float64(62694.34695935605)))),s))),base.F64_mul(base.F64_mul(base.F64_add(d,e),r),base.F64_mul(b,base.F64_div(base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,float64(0.03532840052740124))),float64(4.568171629551227)))),float64(83.18989576738508)))),float64(425.98730116544425)))),float64(721.0391804904475)))),float64(351.17519143035526)),base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_mul(b,base.F64_add(t,float64(103.81875854621337)))),float64(1811.1867005523513)))),float64(9152.231701516992)))),float64(15414.177339265098)))),float64(7491.737417180912)))))))
if x!=0{v=base.F64_neg(u)
}else{v=u
}
n=v
}
}
w=base.F64_div(n,base.F64_add(l0,l0))
}else{w=float64(0.7853981633974483)
}
return w
}
func Fn2803(m*base.Module,l0 int32,l1 int32){a:=m.M
var by,n,bz,aq,bA,o,bB,bC,ar,bD,as,at,bE,au,av,bF int32
var bG,bH,aw,c,bI,C,D,ax,bJ,j,bK,bL,h,bM,E,bN int32
var ay,w,F,bO,az,bP,bQ,aA,x,aB,bR,p,q,aC,bS,G int32
var aD,aE,bT,aF,bU,aG,aH,aI,y,aJ,z,aK,aL,aM,aN,aO int32
var aP,f,g,aQ,aR,aS,aT,aU,aV,aW,aX,bV,d,bW,b,bX int32
var aY,H,I,bY,aZ,a0,bZ,b0,J,a1,a2,b1,a3,K,L,b2 int32
var a4,a5,b3,b4,N,a6,O,a7,a8,a9,e,ba,r,k,P,Q int32
var bb,R,S,bc,A,T,bd,U,V,be,B,bf,W,bg,X,Y int32
var bh,l,Z,bi,bj,bk,bl,bm,b5,b6,bn,aa,ab,b7,bo,bp int32
var b8,b9,ac,bq,br,ca,cb,cc,cd,ce int32
var bs,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,bt,cp,bu,cq,ad int64
var s,i,ae,bv,af,cr,t,ag,ah,ai,bw,aj,cs,u,ak,al int64
var am,bx,an,ct,v,ao,ap int64
by=m.G0
n=by-16
m.G0=n
bz= *_i32(a,uint32(l0)+28)
if bz!=1{goto q
}
o=l0+48
bB=Fn2785(m,o,n+12,1,0)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
if bB!=0{goto r
}
ar=1
bD= *(*int32)(unsafe.Add(a,_consts[4]))
if bD!=0{C=o
D=ar
goto i
}
as=int32(*_u8(a,uint32(o)+8))
if as==10{goto s
}
au=o
av=as
t:switch av&255-2{case 0:goto u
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
default:aw=8793884
}
J:c=aw
b: *_i32(a,uint32(n))=c
Fn11510(m,1,8752155,n)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
C=o
D=ar
i:ax=0
Fn11503(m,1,D,ax,ax,C)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
K:m.G0=n+16
return
r:j= *(*int32)(unsafe.Add(a,_consts[17]))
bK= *_i32(a,uint32(j)+24)
bL= *_i32(a,uint32(j)+16)
h=Fn11462(m,(bK-int32(uint32(bL^-1)>>30)&1)<<4- -64)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bs=0
*_i64(a,uint32(h)+8)=bs
*_i64(a,uint32(h))=bs
E=h+16
Fn13598(m,E,j)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ay=0
*_i32(a,uint32(E)+24)=ay
w= *_i32(a,uint32(j)+24)
if w==ay{goto e
}
F=h+48
bO=int32(*_u8(a,uint32(j)+19))
if bO&2==0{goto j
}
az= *_i32(a,uint32(j)+216)
if az==0{goto j
}
bP= *(*int32)(unsafe.Add(a,_consts[18]))
bQ= *_i32(a,uint32(bP+az))
aA=bQ
L:x= *_i32(a,uint32(aA))
aB=x+w<<4
bR=int32(*_u8(a,uint32(j)))
if bR!=1{goto M
}
aI=w&3
if aI!=0{goto N
}
aO=F
aP=x
O:if uint32((w-1)&268435455)<3{goto e
}
f=aO
g=aP
P:ch= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=ch
ci= *_i64(a,uint32(g))
*_i64(a,uint32(f))=ci
aQ=24
cj= *_i64(a,uint32(g+aQ))
*_i64(a,uint32(f+aQ))=cj
aR=16
ck= *_i64(a,uint32(g+aR))
*_i64(a,uint32(f+aR))=ck
aS=40
cl= *_i64(a,uint32(g+aS))
*_i64(a,uint32(f+aS))=cl
aT=32
cm= *_i64(a,uint32(g+aT))
*_i64(a,uint32(f+aT))=cm
aU=48
cn= *_i64(a,uint32(g+aU))
*_i64(a,uint32(f+aU))=cn
aV=56
co= *_i64(a,uint32(g+aV))
*_i64(a,uint32(f+aV))=co
aW= -64
aX=g-aW
if aX!=aB{f=f-aW
g=aX
goto P
}
e:Fn14160(m,h)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=E
d= *_i32(a,uint32(n)+12)
bW=m.G0
b=bW-32
m.G0=b
bX= *_i32(a,uint32(d)+8)
if bX!=1{goto Q
}
R:a1=0
*_i32(a,uint32(b)+28)=a1
*_i64(a,uint32(b)+20)=2
*_i32(a,uint32(b)+12)=a1
*_i64(a,uint32(b)+4)=12884901889
*_i32(a,uint32(b)+16)=b+20
a2=Fn31601(m,b+4,h)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if a2==0{goto d
}
if a2== -2{goto S
}
k:Fn14151(m)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:aq=1
Fn11502(m,aq,aq)
a=m.M
bA=m.ExcPending
if bA==0{C=0
D=0
goto i
}
a:return
H:aw=8787396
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
A:bF= *_i32(a,uint32(au))
bG= *_i32(a,uint32(bF)+16)
bH= *_i32(a,uint32(bG)+4)
c=bH+20
goto b
s:at= *_i32(a,uint32(o))
bE=int32(*_u8(a,uint32(at)+16))
au=at+8
av=bE
goto t
j:aA=j+32
goto L
M:p=F
q=x
T:aC=4
bS= *_i32(a,uint32(q+aC))
G= *_i32(a,uint32(q))
aD=8
aE= *_i32(a,uint32(q+aD))
*_i32(a,uint32(p+aD))=aE
*_i32(a,uint32(p+aC))=bS
*_i32(a,uint32(p))=G
if aE&65280!=0{goto U
}
V:aF=12
bU= *_i32(a,uint32(q+aF))
*_i32(a,uint32(p+aF))=bU
aG=16
aH=q+aG
if aH!=aB{p=p+aG
q=aH
goto T
}
goto e
U:bT= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bT+1
goto V
N:y=F
aJ=aI
z=x
W:cf= *_i64(a,uint32(z)+8)
*_i64(a,uint32(y)+8)=cf
cg= *_i64(a,uint32(z))
*_i64(a,uint32(y))=cg
aK=16
aL=y+aK
aM=z+aK
aN=aJ-1
if aN!=0{y=aL
aJ=aN
z=aM
goto W
}
aO=aL
aP=aM
goto O
S:Fn14149(m,9722699)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:m.G0=b+32
goto K
X:a3=0
*_i32(a,uint32(b)+28)=a3
*_i64(a,uint32(b)+20)=64692944891
*_i32(a,uint32(b)+12)=a3
*_i64(a,uint32(b)+4)=12884901890
*_i32(a,uint32(b)+16)=b+20
K=b+4
L= *_i32(a,uint32(d)+8)
b2= *_i32(a,uint32(K)+8)
if L!=b2{goto Y
}
if L==1{goto Z
}
b4=Fn31599(m,d,K)
a=m.M
N=b4
l:if N<0{goto aa
}
bn=0
*_i32(a,uint32(b)+28)=bn
*_i64(a,uint32(b)+20)=68719476751
*_i32(a,uint32(b)+12)=bn
*_i64(a,uint32(b)+4)=12884901890
*_i32(a,uint32(b)+16)=b+20
aa=b+4
ab= *_i32(a,uint32(d)+8)
b7= *_i32(a,uint32(aa)+8)
if ab!=b7{goto ab
}
if ab==1{goto ac
}
b9=Fn31599(m,d,aa)
a=m.M
ac=b9
m:if ac<0{goto ad
}
Fn14205(m,h,d,1)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
goto d
Q:aY=0
*_i32(a,uint32(b)+28)=aY
*_i64(a,uint32(b)+20)=2
*_i32(a,uint32(b)+12)=aY
*_i64(a,uint32(b)+4)=12884901889
*_i32(a,uint32(b)+16)=b+20
H=b+4
I= *_i32(a,uint32(d)+8)
bY= *_i32(a,uint32(H)+8)
if I!=bY{goto ae
}
if I==1{goto af
}
b0=Fn31599(m,d,H)
a=m.M
J=b0
n:if 0<=J{goto X
}
goto R
ae:aZ=1
if I==aZ{goto ag
}
a0=aZ
ah:J=a0
goto n
ag:a0= -1
goto ah
af:bZ=Fn31599(m,H,d)
a=m.M
J=bZ
goto n
Y:a4=1
if L==a4{goto ai
}
a5=a4
aj:N=a5
goto l
ai:a5= -1
goto aj
Z:b3=Fn31599(m,K,d)
a=m.M
N=b3
goto l
aa:a6= *_i32(a,uint32(d))
if a6<=0{goto ak
}
O= *_i32(a,uint32(d)+12)
bt=int64(*_u32(a,uint32(O)))
a7=a6-1
if a7==0{ad=bt
goto o
}
cp=int64(*_u32(a,uint32(O)+4))
bu=cp<<28|bt
if a7==1{ad=bu
goto o
}
cq=int64(*_u32(a,uint32(O)+8))
ad=cq<<56|bu
o:a8=base.I32_wrap_i64(ad)
al:a9=a8
am:e=a9+1
if uint32(e)<2{goto f
}
ba=1
if base.B2i32(e&ba==0)&base.B2i32(e!=2)!=0{goto f
}
if e==2{l=ba
goto c
}
r=e-1
s=base.I64_extend_i32_u(r)
i=base.I64_extend_i32_u(e)
k=base.I32_ctz(r)
P=int32(uint32(r)>>(uint(k)%32))
ae=1
Q=P
bv=2
an:af=base.I64_rem_u_s(bv,i)
if Q&1!=0{goto ao
}
t=ae
ap:bb=int32(uint32(Q)>>1)
if bb!=0{ae=t
Q=bb
bv=af*af
goto an
}
R=base.B2i32(r==base.I32_wrap_i64(t))|base.B2i32(t==1)
if uint32(k)<2{A=R
goto g
}
if R!=0{A=R
goto g
}
ag=t
S=2
aq:ah=base.I64_rem_u_s(ag*ag,i)
bc=base.B2i32(ah==s)
if uint32(k)<=uint32(S){A=bc
goto g
}
if ah!=s{ag=ah
S=S+1
goto aq
}
A=bc
g:if A==0{goto f
}
if e==7{goto ar
}
ai=1
T=P
bw=7
as:aj=base.I64_rem_u_s(bw,i)
if T&1!=0{goto at
}
u=ai
au:bd=int32(uint32(T)>>1)
if bd!=0{ai=u
T=bd
bw=aj*aj
goto as
}
U=base.B2i32(r==base.I32_wrap_i64(u))|base.B2i32(u==1)
if uint32(k)<2{B=U
goto h
}
if U!=0{B=U
goto h
}
ak=u
V=2
av:al=base.I64_rem_u_s(ak*ak,i)
be=base.B2i32(al==s)
if uint32(k)<=uint32(V){B=be
goto h
}
if al!=s{ak=al
V=V+1
goto av
}
B=be
h:bf=0
if B==bf{l=bf
goto c
}
if e==61{goto aw
}
am=1
bx=61
W=P
ax:an=base.I64_rem_u_s(bx,i)
if W&1!=0{goto ay
}
v=am
az:bg=int32(uint32(W)>>1)
if bg!=0{am=v
bx=an*an
W=bg
goto ax
}
X=base.B2i32(r==base.I32_wrap_i64(v))|base.B2i32(v==1)
if uint32(k)<2{l=X
goto c
}
if X!=0{l=X
goto c
}
Y=2
ao=v
aA:ap=base.I64_rem_u_s(ao*ao,i)
bh=base.B2i32(ap==s)
if uint32(k)<=uint32(Y){l=bh
goto c
}
if ap!=s{Y=Y+1
ao=ap
goto aA
}
l=bh
c:Z=l
p:if Z==0{a9=e
goto am
}
*_i64(a,uint32(b)+8)=3
bi=e&268435455
*_i32(a,uint32(b)+20)=bi
bj=0
*_i32(a,uint32(b)+28)=bj
bk=int32(uint32(e)>>28)
*_i32(a,uint32(b)+24)=bk
if bk!=0{goto aB
}
bl=base.B2i32(bi!=bj)
aC: *_i32(a,uint32(b)+4)=bl
*_i32(a,uint32(b)+16)=b+20
bm=Fn31601(m,b+4,h)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
if bm==0{goto d
}
if bm!= -2{goto k
}
Fn14149(m,9722699)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ak:a8=0
goto al
f:l=0
goto c
ao:cr=base.I64_rem_u_s(ae*af,i)
t=cr
goto ap
ar:Z=1
goto p
at:cs=base.I64_rem_u_s(ai*aj,i)
u=cs
goto au
aw:Z=1
goto p
ay:ct=base.I64_rem_u_s(am*an,i)
v=ct
goto az
aB:bl=2
goto aC
ab:bo=1
if ab==bo{goto aD
}
bp=bo
aE:ac=bp
goto m
aD:bp= -1
goto aE
ac:b8=Fn31599(m,aa,d)
a=m.M
ac=b8
goto m
ad:bq=0
*_i32(a,uint32(b)+28)=bq
*_i64(a,uint32(b)+20)=68719476751
*_i32(a,uint32(b)+12)=bq
*_i64(a,uint32(b)+4)=12884901890
*_i32(a,uint32(b)+16)=b+20
br=Fn31601(m,b+4,h)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if br==0{goto d
}
if br!= -2{goto k
}
Fn14149(m,9722699)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2885(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,D,E,c,o,p,d,q,e,r,s,t,F,u,G,H int32
var I,f,v,J,K,g,L,N,w,x,j,y,h,z,k,O int32
var i,l,P,Q,n,A,B,R,S,b,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF int64
C=m.G0
D=m.G4
if C-D<65536{goto b
}
E=m.G0
c=E-16
m.G0=c
aF= *_i64(a,uint32(l1)+32)
o=118
p= *_i32(a,uint32(l1)+32)
d=int32(uint32(p)>>3)&127
if uint32(d)<uint32(o){goto c
}
q=246
d:e=q-d
r=3
s=e<<(uint(r)%32)
t=s+p
*_i32(a,uint32(l1)+32)=t
F= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=F+int32(uint32(e)>>29)+base.B2i32(uint32(t)<uint32(s))
*_i64(a,uint32(c)+8)=aF
u=int32(*_u16(a,uint32(l1)+170))
G=int32(uint32(u)>>2)
*_u8(a,uint32(c)+7)=uint8(G)
H=int32(*_u8(a,uint32(l1)+168))
I=H<<(uint(r)%32)&56|u<<6|1
*_u8(a,uint32(c)+6)=uint8(I)
f=128-d
if uint32(f)<=uint32(e){goto e
}
j=0
y=d
f:h=l1+40
z=e-j
if z!=0{goto g
}
h:k= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=k+80
O= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l1)+36)=O+base.B2i32(4294967215<uint32(k))
i=int32(uint32(k)>>3)&127
if 118<=uint32(i){goto i
}
n=0
A=i
j:B=10-n
if B!=0{goto k
}
l:R= *_i32(a,uint32(l1))
*_u8(a,uint32(l0))=uint8(R)
S= *_i32(a,uint32(l1))
b=8
T=int32(uint32(S)>>(uint(b)%32))
*_u8(a,uint32(l0)+1)=uint8(T)
U=int32(*_u16(a,uint32(l1)+2))
*_u8(a,uint32(l0)+2)=uint8(U)
V=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0)+3)=uint8(V)
W= *_i32(a,uint32(l1)+4)
*_u8(a,uint32(l0)+4)=uint8(W)
X= *_i32(a,uint32(l1)+4)
Y=int32(uint32(X)>>(uint(b)%32))
*_u8(a,uint32(l0)+5)=uint8(Y)
Z=int32(*_u16(a,uint32(l1)+6))
*_u8(a,uint32(l0)+6)=uint8(Z)
aa=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(l0)+7)=uint8(aa)
ab= *_i32(a,uint32(l1)+8)
*_u8(a,uint32(l0)+8)=uint8(ab)
ac= *_i32(a,uint32(l1)+8)
ad=int32(uint32(ac)>>(uint(b)%32))
*_u8(a,uint32(l0)+9)=uint8(ad)
ae=int32(*_u16(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(ae)
af=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(l0)+11)=uint8(af)
ag= *_i32(a,uint32(l1)+12)
*_u8(a,uint32(l0)+12)=uint8(ag)
ah= *_i32(a,uint32(l1)+12)
ai=int32(uint32(ah)>>(uint(b)%32))
*_u8(a,uint32(l0)+13)=uint8(ai)
aj=int32(*_u16(a,uint32(l1)+14))
*_u8(a,uint32(l0)+14)=uint8(aj)
ak=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(l0)+15)=uint8(ak)
al= *_i32(a,uint32(l1)+16)
*_u8(a,uint32(l0)+16)=uint8(al)
am= *_i32(a,uint32(l1)+16)
an=int32(uint32(am)>>(uint(b)%32))
*_u8(a,uint32(l0)+17)=uint8(an)
ao=int32(*_u16(a,uint32(l1)+18))
*_u8(a,uint32(l0)+18)=uint8(ao)
ap=int32(*_u8(a,uint32(l1)+19))
*_u8(a,uint32(l0)+19)=uint8(ap)
aq= *_i32(a,uint32(l1)+20)
*_u8(a,uint32(l0)+20)=uint8(aq)
ar= *_i32(a,uint32(l1)+20)
as=int32(uint32(ar)>>(uint(b)%32))
*_u8(a,uint32(l0)+21)=uint8(as)
at=int32(*_u16(a,uint32(l1)+22))
*_u8(a,uint32(l0)+22)=uint8(at)
au=int32(*_u8(a,uint32(l1)+23))
*_u8(a,uint32(l0)+23)=uint8(au)
av= *_i32(a,uint32(l1)+24)
*_u8(a,uint32(l0)+24)=uint8(av)
aw= *_i32(a,uint32(l1)+24)
ax=int32(uint32(aw)>>(uint(b)%32))
*_u8(a,uint32(l0)+25)=uint8(ax)
ay=int32(*_u16(a,uint32(l1)+26))
*_u8(a,uint32(l0)+26)=uint8(ay)
az=int32(*_u8(a,uint32(l1)+27))
*_u8(a,uint32(l0)+27)=uint8(az)
aA= *_i32(a,uint32(l1)+28)
*_u8(a,uint32(l0)+28)=uint8(aA)
aB= *_i32(a,uint32(l1)+28)
aC=int32(uint32(aB)>>(uint(b)%32))
*_u8(a,uint32(l0)+29)=uint8(aC)
aD=int32(*_u16(a,uint32(l1)+30))
*_u8(a,uint32(l0)+30)=uint8(aD)
aE=int32(*_u8(a,uint32(l1)+31))
*_u8(a,uint32(l0)+31)=uint8(aE)
base.MemoryFill(m,l1,int32(0),int32(176))
m.G0=c+16
return
b:base.Wasm_trap_unreachable()
for{}
c:q=o
goto d
e:v=l1+40
if f!=0{goto m
}
n:J= *_i32(a,uint32(l1)+172)
m.T0[J].(func(*base.Module,int32,int32))(m,l1,v)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if uint32(d^255)<uint32(e){goto o
}
x=f
p:j=x
y=0
goto f
m:base.MemoryCopy(m,v+d,int32(21275440),f)
goto n
a:return
o:g=f
q:L= *_i32(a,uint32(l1)+172)
m.T0[L].(func(*base.Module,int32,int32))(m,l1,g+21275440)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w=g+128
if uint32(g+255)<uint32(e){g=w
goto q
}
x=w
goto p
g:base.MemoryCopy(m,y+h,j+21275440,z)
goto h
i:l=128-i
if l!=0{goto r
}
s:P= *_i32(a,uint32(l1)+172)
m.T0[P].(func(*base.Module,int32,int32))(m,l1,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=l
A=0
goto j
r:base.MemoryCopy(m,i+h,c+6,l)
goto s
k:base.MemoryCopy(m,A+h,c+6+n,B)
goto l
}
func Fn2963(m*base.Module,l0 int32){a:=m.M
var aW,aX,aY,aZ,a0,a1,a2,a3,s,t,u,v,w,x,y,z int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,g,P int32
var Q,R,e,f,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,h,i,ag,b,c,ah,ai,aj,ak,al,d,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,j,aH,aI,k,aJ,aK,l,aL,aM,n,aN,aO,o,aP int32
var aQ,aR,p,q,aS,r,aT,aU,aV int32
aW= *_i32(a,uint32(l0)+60)
aX= *_i32(a,uint32(l0)+56)
aY= *_i32(a,uint32(l0)+52)
aZ= *_i32(a,uint32(l0)+48)
a0= *_i32(a,uint32(l0)+44)
a1= *_i32(a,uint32(l0)+40)
a2= *_i32(a,uint32(l0)+36)
a3= *_i32(a,uint32(l0)+32)
s= *_i32(a,uint32(l0)+28)
t= *_i32(a,uint32(l0)+24)
u= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+12)
x= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(l0)+4)
z= *_i32(a,uint32(l0))
A=aX
B=aY
C=aZ
D=a0
E=a1
F=a2
G=a3
H=s
I=t
J=u
K=v
L=w
N=x
O=aW
g=0
P=z
Q=y
for{R=g<<11
e=R+21280016
f=R+21278992
S=A
T=B
U=C
V=D
W=E
X=F
Y=G
Z=H
aa=I
ab=J
ac=K
ad=L
ae=N
af=O
h=P
i= -16
ag=Q
for{b=255
c=2
ah= *_i32(a,uint32(f+h&b<<(uint(c)%32)))
ai=ah^ag
aj= *_i32(a,uint32(f+ai&b<<(uint(c)%32)))
ak=aj^ae
al= *_i32(a,uint32(e+ak&b<<(uint(c)%32)))
d= *_i32(a,uint32(i)+uint32(_consts[19]))
am=base.I32_rotr(al^ai,d)
an=al^ad
ao= *_i32(a,uint32(e+an&b<<(uint(c)%32)))
ap=base.I32_rotr(ao^ak,d)
aq=ao^ac
ar= *_i32(a,uint32(f+aq&b<<(uint(c)%32)))
as=base.I32_rotr(ar^an,d)
at=ar^ab
au= *_i32(a,uint32(f+at&b<<(uint(c)%32)))
av=base.I32_rotr(au^aq,d)
aw=au^aa
ax= *_i32(a,uint32(e+aw&b<<(uint(c)%32)))
ay=base.I32_rotr(ax^at,d)
az=ax^Z
aA= *_i32(a,uint32(e+az&b<<(uint(c)%32)))
aB=base.I32_rotr(aA^aw,d)
aC=aA^Y
aD= *_i32(a,uint32(f+aC&b<<(uint(c)%32)))
aE=base.I32_rotr(aD^az,d)
aF=aD^X
aG= *_i32(a,uint32(f+aF&b<<(uint(c)%32)))
j=base.I32_rotr(aG^aC,d)
aH=aG^W
aI= *_i32(a,uint32(e+aH&b<<(uint(c)%32)))
k=base.I32_rotr(aI^aF,d)
aJ=aI^V
aK= *_i32(a,uint32(e+aJ&b<<(uint(c)%32)))
l=base.I32_rotr(aK^aH,d)
aL=aK^U
aM= *_i32(a,uint32(f+aL&b<<(uint(c)%32)))
n=base.I32_rotr(aM^aJ,d)
aN=aM^T
aO= *_i32(a,uint32(f+aN&b<<(uint(c)%32)))
o=base.I32_rotr(aO^aL,d)
aP=aO^S
aQ= *_i32(a,uint32(e+aP&b<<(uint(c)%32)))
aR=ah^af^aQ
p=base.I32_rotr(aR,d)
q=base.I32_rotr(aN^aQ,d)
aS= *_i32(a,uint32(e+aR&b<<(uint(c)%32)))
r=base.I32_rotr(aS^aP,d)
aT=base.I32_rotr(h^aj^aS,d)
aU=i+4
if aU!=0{S=r
T=q
U=o
V=n
W=l
X=k
Y=j
Z=aE
aa=aB
ab=ay
ac=av
ad=as
ae=ap
af=p
h=aT
i=aU
ag=am
continue
}
break
break
}
aV=g+1
if aV!=8{A=r
B=q
C=o
D=n
E=l
F=k
G=j
H=aE
I=aB
J=ay
K=av
L=as
N=ap
O=p
g=aV
P=aT
Q=am
continue
}
break
break
}
*_i32(a,uint32(l0)+28)=j^s
*_i32(a,uint32(l0)+24)=k^t
*_i32(a,uint32(l0)+20)=l^u
*_i32(a,uint32(l0)+16)=n^v
*_i32(a,uint32(l0)+12)=o^w
*_i32(a,uint32(l0)+8)=q^x
*_i32(a,uint32(l0)+4)=r^y
*_i32(a,uint32(l0))=p^z
return
}
func Fn2989(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,e,c int64
var f,d int32
if l0!=0{goto b
}
c:return
b:if l1==0{goto d
}
e= *_i64(a,uint32(l0)+544)
if e==l1{goto e
}
a: *_i64(a,uint32(l0)+248)=9097354517224871855-l1
*_i64(a,uint32(l0)+240)=l1+2883454493032893253
*_i64(a,uint32(l0)+232)= -3588858202114426737-l1
*_i64(a,uint32(l0)+224)=l1-242834301215959509
*_i64(a,uint32(l0)+216)= -7032137544937171245-l1
*_i64(a,uint32(l0)+208)=l1+5321830579834785047
*_i64(a,uint32(l0)+200)= -1485321483350670907-l1
*_i64(a,uint32(l0)+192)=l1-4329134394285701654
*_i64(a,uint32(l0)+184)=7238261902898274248-l1
*_i64(a,uint32(l0)+176)=l1+3556072174620004746
*_i64(a,uint32(l0)+168)=2111919702937427193-l1
*_i64(a,uint32(l0)+160)=l1+4554437623014685352
*_i64(a,uint32(l0)+152)= -2833645246901970632-l1
*_i64(a,uint32(l0)+144)=l1+5690594596133299313
*_i64(a,uint32(l0)+136)= -6688317018830679928-l1
*_i64(a,uint32(l0)+128)=l1-3818837453329782724
*_i64(a,uint32(l0)+120)=5487137525590930912-l1
*_i64(a,uint32(l0)+112)=l1-8204357891075471176
*_i64(a,uint32(l0)+104)=2410270004345854594-l1
*_i64(a,uint32(l0)+96)=l1+8711581037947681227
*_i64(a,uint32(l0)+88)=2262974939099578482-l1
*_i64(a,uint32(l0)+80)=l1-2623469361688619810
*_i64(a,uint32(l0)+72)=2066345149520216444-l1
*_i64(a,uint32(l0)+64)=l1-4734510112055689544
f:c=0
*_i64(a,uint32(l0)+512)=c
*_i64(a,uint32(l0)+528)=c
*_i64(a,uint32(l0)+520)=c
*_i64(a,uint32(l0)+544)=l1
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
*_i32(a,uint32(l0)+516)=1
d=0
g: *_i32(a,uint32(l0)+560)=d
*_i64(a,uint32(l0)+536)=549755813904
goto c
d:b=0
*_i64(a,uint32(l0)+528)=b
*_i64(a,uint32(l0)+520)=b
*_i64(a,uint32(l0)+512)=b
*_i64(a,uint32(l0)+544)=b
*_i64(a,uint32(l0)+56)=2654435761
*_i64(a,uint32(l0)+48)=2870177450012600261
*_i64(a,uint32(l0)+40)=2246822519
*_i64(a,uint32(l0)+32)= -8796714831421723037
*_i64(a,uint32(l0)+24)=1609587929392839161
*_i64(a,uint32(l0)+16)= -4417276706812531889
*_i64(a,uint32(l0)+8)= -7046029288634856825
*_i64(a,uint32(l0))=3266489917
d=21320640
goto g
e:f= *_i32(a,uint32(l0)+560)
if f==0{goto f
}
goto a
goto a
}
func Fn3421(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,ai,aj,ak,b,al,D,E,am,w,an,ao,F,G,ap,j int32
var f,o,x,aq,H,ar,as,I,J,K,L,N,O,P,at,Q int32
var au,R,k,p,g,S,av,T,U,aw,V,y,ax,W,X,Y int32
var z,q,Z,ay,aa,c,e,az,aA,r,A,aB,h,n,aC,d int32
var ab,aD,aE,aF,aG,aH,aI,ac,ad,aJ,s,i,aK,l,aL,B int32
var aM,t,aN,ae,af,aO,ag,aP,aQ,u,aR,aS int32
var ah,aT,C int64
_=aP
v=0
ai=m.G0
aj=m.G4
if ai-aj<65536{goto h
}
ak=m.G0
b=ak-96
m.G0=b
Fn3096(m,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+92)=0
*_i64(a,uint32(b)+8)=16
D= *_i32(a,uint32(l0)+28)
if uint32(D-3)<=4294967293{goto i
}
w=l0+48
an=int32(*_u8(a,uint32(l0)+56))
if an==6{goto j
}
F=1
G=Fn11520(m,w,F)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if G!=0{j=G
goto f
}
I=w
J=F
K=4
k:L=9
N=I
O=J
P=K
l:Fn11503(m,L,O,0,P,N)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c:m.G0=b+96
return
h:base.Wasm_trap_unreachable()
for{}
a:return
d:Q=Fn3419(m,C,b+92)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
R=j+20
k=int32(*_i8(a,uint32(R)))
p=k&255
g= -1
if 0<=k{goto m
}
if o==1{c=g
e=f
goto b
}
if 4294967264<=uint32(k){goto n
}
if uint32(k)<4294967234{c=g
e=f
goto b
}
q=f
Z=p&31
o:ay=int32(*_u8(a,uint32(q+R)))
aa=(ay^ -128)&255
if 63<uint32(aa){c=g
e=q
goto b
}
c=Z<<6|aa
e=q+1
b:if e!=o{goto p
}
if uint32(c)<1114112{goto q
}
r: *(*int32)(unsafe.Add(a,_consts[20]))=1
Fn3097(m,0,8960970)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
s:aT= *_i64(a,uint32(b)+8)
C=aT
goto d
i:E=1
Fn11502(m,E,2)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
L=E
N=v
O=v
P=v
goto l
f:f=1
o= *_i32(a,uint32(j)+16)
if D==f{goto t
}
x=l0- -64
aq=int32(*_u8(a,uint32(l0)+72))
if aq==4{goto u
}
H=2
ar=Fn11526(m,x,b+8,H)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto s
}
I=x
J=H
K=0
goto k
j:ao= *_i32(a,uint32(w))
j=ao
goto f
t:C=16
goto d
u:ah= *_i64(a,uint32(x))
*_i64(a,uint32(b)+8)=ah
C=ah
goto d
q:r=b+16
A=0
aB=m.G0
h=aB-80
m.G0=h
n=b+92
aC= *_i32(a,uint32(n))
if A<aC{u=A
goto g
}
if r==0{goto v
}
d=h+16
ab=0
*_u16(a,uint32(d)+4)=uint16(ab)
*_i32(a,uint32(d))=26254004
if r==ab{goto w
}
aE=0
*_i32(a,uint32(d)+16)=r
*_u16(a,uint32(d)+4)=uint16(aE)
*_i32(a,uint32(d)+12)=32
x:aF= *_i32(a,uint32(Q))
aG= *_i32(a,uint32(aF)+32)
aH=m.T0[aG].(func(*base.Module,int32,int32,int32)int32)(m,Q,c,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto y
}
*_i32(a,uint32(h)+12)=r
ac=h+12
ad=32
aJ= *_i32(a,uint32(d)+8)
s=int32(*_i16(a,uint32(d)+4))
if s<0{goto z
}
i=s>>5
A:aK= *_i32(a,uint32(n))
if aK<=0{goto B
}
ae=i
C:af=ae
D:aO= *_i32(a,uint32(h)+12)
*_i32(a,uint32(h)+8)=aO
ag=af
E:aP=Fn35521(m,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
u=ag
g:m.G0=h+80
if u== -1{goto F
}
aR=Fn3090(m,b+16,u,b+92)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=aR
goto c
m:c=p
e=f
goto b
n:if uint32(k)<=4294967279{goto G
}
if 4294967284<uint32(k){c=g
e=f
goto b
}
U=int32(*_u8(a,uint32(j)+21))
aw=int32(*_i8(a,uint32(int32(uint32(U)>>4))+uint32(_consts[21])))
V=p-240
if int32(uint32(aw)>>(uint(V)%32))&1==0{c=g
e=f
goto b
}
y=2
if o==y{c=g
e=y
goto b
}
ax=int32(*_u8(a,uint32(j)+22))
W=ax^ -128
if 63<uint32(W&255){c=g
e=y
goto b
}
X=W
Y=U&63|V<<6
z=3
H:if o==z{goto r
}
q=z
Z=X&255|Y<<6
goto o
G:S=p&15
av=int32(*_u8(a,uint32(S)+uint32(_consts[22])))
T=int32(*_u8(a,uint32(j)+21))
if int32(uint32(av)>>(uint(int32(uint32(T)>>5))%32))&1==0{c=g
e=f
goto b
}
X=T&63
Y=S
z=2
goto H
p: *(*int32)(unsafe.Add(a,_consts[20]))=1
Fn3097(m,0,9466834)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto c
v: *_i32(a,uint32(n))=1
u=A
goto g
w:aD=2
*_u16(a,uint32(d)+4)=uint16(aD)
goto x
y:ag= -1
goto E
z:i=aJ
goto A
B:if s&1!=0{goto I
}
l= *_i32(a,uint32(ac))
if l!=0{goto J
}
I: *_i32(a,uint32(n))=1
af=i
goto D
J:if i<=0{t=l
goto e
}
if ad<i{t=l
goto e
}
aL= *_i32(a,uint32(d)+16)
if s&2!=0{goto K
}
B=aL
L:if B==l{t=l
goto e
}
Fn35776(m,l,B,i)
a=m.M
aM= *_i32(a,uint32(ac))
t=aM
e:aN=Fn35780(m,t,ad,i,n)
a=m.M
ae=aN
goto C
K:B=h+22
goto L
F: *_i32(a,uint32(l1)+8)=1
goto c
}
func Fn4238(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,q,b,y,c,z,A,B,C,r,g,s,D,j,Z,E int32
var t,k,F,aa,ab,ac,ad,G,H,I,d,J,K,u,v,L int32
var l,ae,N,w,af,O,ag,ah,ai,P,Q,R,aj,ak,al,am int32
var e,h,an,n,ao,f,S,T,U,i,ap,V,aq,W,o,ar int32
var as,p,X,Y,at,au int32
x= *_i32(a,uint32(l0)+92)
if uint32(l2)<=uint32(l1){goto f
}
q=x
b=l1
g:if q!=21559440{goto h
}
i:C= *_i32(a,uint32(l0)+72)
r= *_i32(a,uint32(l0)+68)
g=b-l1
if uint32(C)<uint32(r+g){goto j
}
t=r
k:if g!=0{goto l
}
m:k=g+t
*_i32(a,uint32(l0)+68)=k
F= *_i32(a,uint32(l0)+96)
if F!=0{goto n
}
*_i32(a,uint32(l0))=3167
return b
o: *_i32(a,uint32(l0)+124)=2
return l2
n:af= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=af
O=int32(*_u8(a,uint32(F)))
ag=int32(*_u8(a,uint32(l0)+116))
if ag==1{goto p
}
if O&255==59{e=k
goto b
}
q:ak= *_i32(a,uint32(l0)+44)
Fn3912(m,ak,b,28)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+68)
e=am
b:h= *_i32(a,uint32(l0)+64)
an= *_i32(a,uint32(l0)+100)
n=h+an
ao= *_i32(a,uint32(l0)+104)
f=h+ao^ -1+e
if f==0{p=n
goto c
}
S= *_i32(a,uint32(l0)+72)
T=e-n
if uint32(S)<uint32(n+T+f){goto r
}
W=e
o=n
s:if f==0{p=o
goto c
}
ar= *_i32(a,uint32(l0)+96)
as=int32(*_u8(a,uint32(ar)+7))
base.MemoryCopy(m,o+as,W-f,f)
p=o
c:X= *_i32(a,uint32(l0)+96)
Y=int32(*_u8(a,uint32(X)+7))
if Y!=0{goto t
}
u:at= *_i32(a,uint32(l0)+96)
au=int32(*_u8(a,uint32(at)+7))
*_i32(a,uint32(l0)+68)=au+(p+f)
d:return b
e: *_i32(a,uint32(l0)+92)=I
K= *_i32(a,uint32(l0)+72)
u= *_i32(a,uint32(l0)+68)
if uint32(K)<uint32(u+d){goto v
}
w=u
w:if d!=0{goto x
}
y: *_i32(a,uint32(l0)+68)=w+d
return J
f:I=x
d=l2-l1
J=l1
goto e
z:I=G
d=l2-l1
J=l2
goto e
A:aa=int32(*_u8(a,uint32(c)+1))
if aa!=0{goto B
}
C:ad=int32(*_u16(a,uint32(c)+12))
G=ad*14+21559440
H=b+1
if H!=l2{q=G
b=H
goto g
}
goto z
h:y=int32(*_u8(a,uint32(b)))
c=q
D:z=int32(*_u8(a,uint32(c)))
if z==y{goto A
}
if uint32(z)<uint32(y){goto E
}
A=8
F:B=int32(*_u16(a,uint32(c+A)))
if B!=0{c=B*14+21559440
goto D
}
goto i
E:A=10
goto F
G: *_i32(a,uint32(l0)+124)=2
return l2
j:s= *_i32(a,uint32(l0)+64)
D=g+C-s+4096
j=Fn4328(m,s,D)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+64)=j
if j==0{goto G
}
*_i32(a,uint32(l0)+72)=j+D
E=j+(r-s)
*_i32(a,uint32(l0)+68)=E
t=E
goto k
a:return 0
l:base.MemoryCopy(m,t,l1,g)
goto m
B: *_i32(a,uint32(l0)+96)=c
ab= *_i32(a,uint32(l0)+68)
ac= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+104)=ab+(b-l1)-ac
goto C
v:v= *_i32(a,uint32(l0)+64)
L=K+d-v+4096
l=Fn4328(m,v,L)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l0)+64)=l
if l==0{goto o
}
*_i32(a,uint32(l0)+72)=l+L
N=l+(u-v)
*_i32(a,uint32(l0)+68)=N
w=N
goto w
x:base.MemoryCopy(m,w,l1,d)
goto y
p:if O&255==59{e=k
goto b
}
ah= *_i32(a,uint32(l0)+64)
ai= *_i32(a,uint32(l0)+104)
P=ah+ai+1
if uint32(P)<uint32(k){goto H
}
Q=b
I:R=int32(*_u8(a,uint32(Q)))
if R==61{goto d
}
aj= *_i32(a,uint32(R<<2)+uint32(_consts[23]))
if aj==255{goto q
}
goto d
H:Q=P
goto I
r:U=T-h+S+4096
i=Fn4328(m,h,U)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l0)+64)=i
if i!=0{*_i32(a,uint32(l0)+72)=i+U
V=i+(e-h)
*_i32(a,uint32(l0)+68)=V
aq= *_i32(a,uint32(l0)+100)
W=V
o=i+aq
goto s
}
*_i32(a,uint32(l0)+124)=2
return l2
t:base.MemoryCopy(m,p,X+1,Y)
goto u
}
func Fn5516(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var j,x,b,e,k,y,z,A,B,g,C,D,l,E,F,G int32
var H,n,I,J,K,c,L,N,o,O,P,Q,R,S,p,T int32
var U,q,r,V,W,h,X,Y,Z,aa,ab,d,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,f,ar,as,at,au int32
var s,av,t,u,aw,ax,ay,az,aA,aB,aC,v,aD,i int32
var aE,aF,aG,w int64
_,_=I,am
j=0
x=m.G0
b=x-32
m.G0=b
e= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+24)=j
k= -1
y= *_i32(a,uint32(e)+4)
if y==j{i=k
goto e
}
aE=int64(*_i32(a,uint32(l0)+32))
if aE<=l1{i=k
goto e
}
z=Fn13254(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l2)+8)=775
*_i32(a,uint32(l2))=z
B= *_i32(a,uint32(e)+8)
g=base.I32_wrap_i64(l1)
aF=int64(*_u32(a,uint32(B+g<<2)))
Fn11550(m,l2,9017310,9,aF)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(e)+4)
l=Fn36668(m,D,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn11550(m,l2,9017294,15,base.I64_extend_i32_u(l))
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(e))
H= *_i32(a,uint32(G))
*_i32(a,uint32(b)+16)=l
n=0
*_i32(a,uint32(b)+28)=n
I=Fn13850(m,b+28,n,9094464,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+28)
c=Fn36649(m,H,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if c!=0{goto g
}
h:P= *_i32(a,uint32(b)+28)
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c:ab= *_i32(a,uint32(e)+8)
d= *_i32(a,uint32(ab+g<<2))
if d<=699{goto i
}
if d<=1081{goto j
}
if d==1082{goto k
}
if d!=1114{goto d
}
Fn11555(m,l2,8916298,11,8691486)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:aB= *_i32(a,uint32(e)+8)
aC= *_i32(a,uint32(aB+g<<2))
v=aC-16
if uint32(v)<=10{goto l
}
w=2
m:Fn11550(m,l2,8915958,8,w)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
i=1
e:m.G0=b+32
return i
a:return 0
n:R= *_i32(a,uint32(b)+28)
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
p=0
T=Fn36675(m,c,p,p)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=1{goto o
}
p:Fn36628(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
g:if c==0{goto q
}
N= *_i32(a,uint32(c)+28)
o=N
r:if o==2{goto n
}
Fn36628(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
q:o=7
goto r
s:h=Fn11471(m,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn36628(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if h==0{goto c
}
Fn11555(m,l2,8952291,5,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn11415(m,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
o:q=0
r=Fn36673(m,c,q,q)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if r!=0{goto s
}
goto p
t:Fn11555(m,l2,8916298,11,8683592)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
d: *_i32(a,uint32(b))=d
am=Fn13850(m,b+24,0,8443988,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(e))
ap= *_i32(a,uint32(ao))
aq= *_i32(a,uint32(b)+24)
f=Fn36649(m,ap,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+24)
Fn11415(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if f==0{goto u
}
au= *_i32(a,uint32(f)+28)
s=au
v:if s!=2{goto f
}
if f==0{goto w
}
av= *_i32(a,uint32(f))
t=av
x:if t!=1{goto f
}
u=0
aw=Fn36673(m,f,u,u)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn11555(m,l2,8916298,11,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f:Fn36628(m,f)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
y:if d==1043{goto t
}
goto d
k:Fn11555(m,l2,8916298,11,8897176)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
z:Fn11555(m,l2,8916298,11,8451051)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
A:Fn11555(m,l2,8916298,11,9365889)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
B:Fn11555(m,l2,8916298,11,9389141)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
C:Fn11555(m,l2,8916298,11,9389092)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
D:Fn11555(m,l2,8916298,11,9403273)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
E:Fn11555(m,l2,8916298,11,9365853)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
F:Fn11555(m,l2,8916298,11,9153844)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
G:Fn11555(m,l2,8916298,11,8787396)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
i:switch d-16{case 0:goto G
case 1:goto F
default:goto d
case 4:goto E
case 5:goto D
case 7:goto C
case 9:goto z
}
j:switch d-700{case 0:goto B
case 1:goto A
default:goto y
}
u:s=7
goto v
w:t=0
goto x
l:aG=int64(*_u8(a,uint32(v)+uint32(_consts[24])))
w=aG
goto m
}
func Fn7309(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,b,aj,ak,al,e,A,am,an,B,ao,ap,aq,k,ar,as int32
var at,au,r,C,D,av,l,E,aw,s,ax,F,ay,az,G,H int32
var g,aA,aB,aC,aD,c,aE,n,aF,o,I,J,aG,aH,aI,p int32
var aJ,aK,aL,K,t,L,N,aM,O,P,aN,aO,aP,Q,d,R int32
var aQ,aR,S,u,aS,aT,f,aU,T,h,aV,i,aW,aX,aY,aZ int32
var U,a0,V,a1,W,a2,X,a3,j,Y,a4,a5,a6,a7,Z,aa int32
var a8,q,ab,a9,v,ba,bb,ac,w,x,ad,bc,ae,bd,af,ag int32
var y,ah,be,bf,z,bg,bh,bi,bj,bk int32
var bl int64
_=a5
ai=m.G0
b=ai-80
m.G0=b
aj= *_i32(a,uint32(l0)+28)
if aj!=0{goto m
}
al= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(al-16))
if e==0{goto n
}
ap= *_i32(a,uint32(e)+4)
aq= *_i32(a,uint32(ap))
k=Fn12028(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if k==0{goto o
}
r= *_i32(a,uint32(k)+344)
C=9
if r==0{goto i
}
D= *_i32(a,uint32(r)+20)
if D==0{goto i
}
av= *_i32(a,uint32(r)+16)
l=av
E=D<<4
p:aw=int32(*_u8(a,uint32(l+8)))
if aw==0{goto f
}
s= *_i32(a,uint32(l))
ax= *_i32(a,uint32(s)+20)
if ax!=0{goto f
}
F= *_i32(a,uint32(s)+4)
ay= *_i32(a,uint32(F)+16)
if ay!=C{goto f
}
az=Fn37983(m,F+20,8888280,C)
a=m.M
if az==0{g=s
goto q
}
f:G=16
H=E-G
if H!=0{l=l+G
E=H
goto p
}
i:g=0
q:if g==0{goto r
}
aD=m.G0
c=aD-32
m.G0=c
aE= *_i32(a,uint32(g)+24)
if aE==0{goto s
}
n= *_i32(a,uint32(g)+48)
*_i32(a,uint32(c)+24)=n
aF= *_i32(a,uint32(g)+44)
*_i32(a,uint32(c)+20)=aF
o= *_i32(a,uint32(g)+40)
*_i32(a,uint32(c)+16)=o
if n&65280==0{p=n
goto j
}
I= *_i32(a,uint32(o)+4)
if I&15!=8{goto t
}
J=0
u:if J==0{goto v
}
Fn13807(m,c+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=int32(*_u8(a,uint32(c)+24))
p=aI
j:if p&255==11{goto w
}
K=p
x:if K&255!=4{goto y
}
S= *_i32(a,uint32(c)+16)
if uint32(S)<256{f=S
goto d
}
u=0
Fn13876(m,u,9069389,u)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
f=u
d:m.G0=c+32
aU= *(*int32)(unsafe.Add(a,_consts[4]))
if aU!=0{goto b
}
T= *_i32(a,uint32(e)+16)
if T&f==0{goto z
}
j= *_i32(a,uint32(e)+4)
Y= *_i32(a,uint32(j)+8)
if Y!=0{goto A
}
a7=int32(*_u8(a,uint32(k)))
if a7!=2{z=j
goto g
}
if f&128!=0{z=j
goto g
}
Z= *_i32(a,uint32(e))
aa= *_i32(a,uint32(Z)+20)
if aa!=0{goto B
}
k:y=0
l:ah= *_i32(a,uint32(e)+4)
if y==0{z=ah
goto g
}
be= *_i32(a,uint32(ah))
*_i32(a,uint32(b)+48)=be
Fn13876(m,0,9040401,b+48)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b:m.G0=b+80
return
m:Fn11501(m)
a=m.M
ak=m.ExcPending
if ak==0{goto b
}
a:return
n:A= *(*int32)(unsafe.Add(a,_consts[4]))
if A!=0{goto C
}
D:B=0
Fn13876(m,B,8521472,B)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
C:am= *_i32(a,uint32(A)+16)
an= *(*int32)(unsafe.Add(a,_consts[25]))
if am==an{goto b
}
goto D
o:as= *_i32(a,uint32(e)+4)
at= *_i32(a,uint32(as))
*_i32(a,uint32(b))=at
Fn13876(m,0,9003086,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
r:aA= *_i32(a,uint32(e)+4)
aB= *_i32(a,uint32(aA))
*_i32(a,uint32(b)+16)=aB
Fn13876(m,0,8887200,b+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
s:f=127
goto d
t:J=I&128
goto u
v:aG= *_i32(a,uint32(o))
*_i32(a,uint32(o))=aG+1
p=n
goto j
E:Fn13803(m,c+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=0
goto d
w:aJ=Fn12019(m,c+16,k)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{goto E
}
aL=int32(*_u8(a,uint32(c)+24))
K=aL
goto x
y:t=c+16
L=int32(*_u8(a,uint32(t)+8))
if L==10{goto F
}
O=t
P=L
G:switch P&255-2{case 0:goto H
case 1:goto I
case 2:goto J
case 3:goto K
case 4:goto L
case 5:goto M
case 6:goto N
case 7:goto O
case 8,9,13,15:goto P
case 10:goto Q
case 11:goto R
case 12:goto S
case 14:goto T
case 16:goto U
case 17:goto V
default:Q=8793884
}
W:d=Q
c: *_i32(a,uint32(c))=d
R=0
Fn13876(m,R,8753122,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn13803(m,c+16)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f=R
goto d
U:Q=8787396
goto W
I:d=8879606
goto c
H:d=8905609
goto c
P:base.Wasm_trap_unreachable()
for{}
V:d=8524527
goto c
T:d=9023364
goto c
S:d=9017202
goto c
M:d=8423666
goto c
R:d=8952703
goto c
Q:d=8952984
goto c
O:d=8987399
goto c
L:d=8850815
goto c
K:d=8524692
goto c
J:d=8482294
goto c
N:aN= *_i32(a,uint32(O))
aO= *_i32(a,uint32(aN)+16)
aP= *_i32(a,uint32(aO)+4)
d=aP+20
goto c
F:N= *_i32(a,uint32(t))
aM=int32(*_u8(a,uint32(N)+16))
O=N+8
P=aM
goto G
z:h=Fn11706(m,T)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
i=Fn11706(m,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *_i32(a,uint32(e)+4)
aY= *_i32(a,uint32(aX))
*_i32(a,uint32(b)+40)=i
*_i32(a,uint32(b)+36)=h
*_i32(a,uint32(b)+32)=aY
Fn13876(m,0,9540247,b+32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
U= *_i32(a,uint32(h)+4)
if U&64!=0{goto h
}
a0= *_i32(a,uint32(h))
V=a0-1
*_i32(a,uint32(h))=V
if V!=0{goto h
}
if U&128!=0{goto X
}
Fn11415(m,h)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
h:W= *_i32(a,uint32(i)+4)
if W&64!=0{goto b
}
a2= *_i32(a,uint32(i))
X=a2-1
*_i32(a,uint32(i))=X
if X!=0{goto b
}
if W&128!=0{goto Y
}
Fn11415(m,i)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
X:Fn38023(m,h)
a=m.M
goto h
Y:Fn38023(m,i)
a=m.M
goto b
A:a4= *(*int32)(unsafe.Add(a,_consts[26]))
a5=Fn11970(m,a4,Y+20,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
g:bg= *_i32(a,uint32(e)+8)
bh= *_i32(a,uint32(e)+12)
bi=Fn11705(m,b- -64,k,z,bg,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if bi!=0{goto b
}
bk= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l1)+8)=bk
bl= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l1))=bl
goto b
B:a8= *_i32(a,uint32(Z)+16)
q=a8
ab=aa<<4
Z:a9=int32(*_u8(a,uint32(q+8)))
if a9==0{goto e
}
v= *_i32(a,uint32(q))
if v==j{goto e
}
ba= *_i32(a,uint32(v)+20)
bb= *_i32(a,uint32(j)+20)
if ba!=bb{goto e
}
ac=1
w= *_i32(a,uint32(v)+4)
x= *_i32(a,uint32(j)+4)
if w==x{y=ac
goto l
}
ad= *_i32(a,uint32(w)+16)
bc= *_i32(a,uint32(x)+16)
if ad!=bc{goto e
}
ae=20
bd=Fn37983(m,w+ae,x+ae,ad)
a=m.M
if bd==0{y=ac
goto l
}
e:af=16
ag=ab-af
if ag!=0{q=q+af
ab=ag
goto Z
}
goto k
goto k
}
func Fn7931(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,b,R,S,T,U,V,W,X,Y,Z,aa,ab,i,ac,ad int32
var ae,e,af,o,u,ag,y,z,ah,c,ai,aj,ak,j,f,al int32
var p,am,an,ao,A,ap,aq,ar,as,at,au,av,aw,k,g,ax int32
var q,ay,az,aA,B,C,aB,d,r,aC,aD,D,aE,aF,E,aG int32
var aH,aI,F,aJ,aK,aL,G,aM,aN,H,aO,aP,aQ,aR,aS,I int32
var aT,l,h,aU,s,aV,aW,aX,J,K,aY,v,w,L,aZ,a0 int32
var a1,a2,a3,N,a4 int32
var x,t,n,O,P int64
_,_=ad,a2
Q=m.G0
b=Q-80
m.G0=b
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
S=Fn11538(m,R,8543680,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto d
}
W= *_i32(a,uint32(b)+44)
if W!=12{goto e
}
Z= *_i32(a,uint32(b)+40)
if Z!=32{goto f
}
i= *_i32(a,uint32(b)+48)
if 4294967271<=uint32(i){goto g
}
if uint32(i)<=15{goto h
}
e=Fn11462(m,(i+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(e)+16)=i
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
o=e+20
u= *_i32(a,uint32(b)+72)
ag= *_i32(a,uint32(b)+76)
x=int64(*_u32(a,uint32(b)+52))
y= *_i32(a,uint32(b)+68)
z= *_i32(a,uint32(b)+64)
t=int64(*_u32(a,uint32(b)+48))
if 16<=uint64(t){goto i
}
w= -1
j:L=b+56
if L!=0{goto k
}
l:if w!=0{goto m
}
P= *_i64(a,uint32(b)+56)
if uint64(base.I64_extend_i32_u(i))<uint64(P){goto n
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
N=base.I32_wrap_i64(P)
*_i32(a,uint32(e)+16)=N
a4=0
*_u8(a,uint32(N+o))=uint8(a4)
b:m.G0=b+80
return
a:return
d:U= *(*int32)(unsafe.Add(a,_consts[4]))
Fn7880(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
e:X= *(*int32)(unsafe.Add(a,_consts[27]))
Fn11514(m,X,3,8840587,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
f:aa= *(*int32)(unsafe.Add(a,_consts[27]))
Fn11514(m,aa,4,8838151,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
g:ac= *(*int32)(unsafe.Add(a,_consts[27]))
ad=Fn11970(m,ac,8435638,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
i:n=t-16
ah=m.G0
c=ah-352
m.G0=c
Fn37004(m,c+32,y,z)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn36941(m,c+96,c+32)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=m.G0
j=ak-16
*_i32(a,uint32(j)+12)=c+32
f=0
o:al= *_i32(a,uint32(j)+12)
p=0
*_u8(a,uint32(al+f))=uint8(p)
am= *_i32(a,uint32(j)+12)
*_u8(a,uint32(am+f+1))=uint8(p)
an= *_i32(a,uint32(j)+12)
*_u8(a,uint32(an+f+2))=uint8(p)
ao= *_i32(a,uint32(j)+12)
*_u8(a,uint32(ao+f+3))=uint8(p)
A=f+4
if 64!=A{f=A
goto o
}
Fn36942(m,c+96,ag,x)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn36942(m,c+96,26713232,(0-x)&15)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn36942(m,c+96,u,n)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn36942(m,c+96,26713232,(0-n)&15)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i64(a,uint32(c)+24)=x
Fn36942(m,c+96,c+24,8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i64(a,uint32(c)+24)=n
Fn36942(m,c+96,c+24,8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn36943(m,c+96,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=m.G0
k=aw-16
*_i32(a,uint32(k)+12)=c+96
g=0
p:ax= *_i32(a,uint32(k)+12)
q=0
*_u8(a,uint32(ax+g))=uint8(q)
ay= *_i32(a,uint32(k)+12)
*_u8(a,uint32(ay+g+1))=uint8(q)
az= *_i32(a,uint32(k)+12)
*_u8(a,uint32(az+g+2))=uint8(q)
aA= *_i32(a,uint32(k)+12)
*_u8(a,uint32(aA+g+3))=uint8(q)
B=g+4
if 256!=B{g=B
goto p
}
C=0
aB=m.G0
d=aB-16
*_i32(a,uint32(d)+12)=c
*_i32(a,uint32(d)+8)=u+base.I32_wrap_i64(t)-16
*_u16(a,uint32(d)+6)=uint16(C)
r=C
q:aC=int32(*_u16(a,uint32(d)+6))
aD= *_i32(a,uint32(d)+12)
D=aD+r
aE=int32(*_u8(a,uint32(D)))
aF= *_i32(a,uint32(d)+8)
E=aF+r
aG=int32(*_u8(a,uint32(E)))
aH=aC|(aE^aG)
*_u16(a,uint32(d)+6)=uint16(aH)
aI=int32(*_u16(a,uint32(d)+6))
F=1
aJ=int32(*_u8(a,uint32(D+F)))
aK=int32(*_u8(a,uint32(E+F)))
aL=aI|(aJ^aK)
*_u16(a,uint32(d)+6)=uint16(aL)
G=r+2
if G!=16{r=G
goto q
}
aM=int32(*_u16(a,uint32(d)+6))
*_u16(a,uint32(d)+6)=uint16(aM)
aN=int32(*_u16(a,uint32(d)+6))
H=1
aO=aN-H
*_u16(a,uint32(d)+6)=uint16(aO)
aP=int32(*(*uint16)(unsafe.Add(a,_consts[28])))
aQ=int32(*_u16(a,uint32(d)+6))
aR=int32(uint32(aP)>>2)^int32(uint32(aQ)>>15)
*_u16(a,uint32(d)+6)=uint16(aR)
aS=int32(*_u16(a,uint32(d)+6))
I=aS-H
aT=m.G0
l=aT-16
*_i32(a,uint32(l)+12)=c
h=0
r:aU= *_i32(a,uint32(l)+12)
s=0
*_u8(a,uint32(aU+h))=uint8(s)
aV= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aV+h+1))=uint8(s)
aW= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aW+h+2))=uint8(s)
aX= *_i32(a,uint32(l)+12)
*_u8(a,uint32(aX+h+3))=uint8(s)
J=h+4
if 16!=J{h=J
goto r
}
if o==0{v=I
goto c
}
if I!=0{goto s
}
Fn37006(m,o,u,n,y,1,z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
v=0
c:m.G0=c+352
w=v
goto j
s:K=base.I32_wrap_i64(n)
if K!=0{goto t
}
u:v= -1
goto c
t:base.MemoryFill(m,o,int32(0),K)
goto u
k:if w!=0{goto v
}
O=t-16
w: *_i64(a,uint32(L))=O
goto l
v:O=0
goto w
m:Fn11415(m,e)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:Fn11415(m,e)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
a1= *(*int32)(unsafe.Add(a,_consts[27]))
a2=Fn11970(m,a1,8435638,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
goto b
}
func Fn8072(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,c,v,w,x,y,z,n,A,d,B,C,D,E,i int32
var F,G,H,I,J,j,o,K,f,p,L,N,O,q,e,P int32
var Q,R,S,T,r,U,V,W,X,g,Y,Z,aa,ab,ac,ad int32
var s,ae,t,h,af,ag,k,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax int32
var l,ay int64
_=aw
u=m.G0
b=u-48
m.G0=b
c= *_i32(a,uint32(l0)+16)
v= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+16)=b+44
w=Fn11538(m,v,8635180,b+16)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w== -1{goto c
}
y= *_i32(a,uint32(b)+40)
if y==0{goto c
}
z=int32(*_u8(a,uint32(c-28)))
if z!=0{goto g
}
d= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+36)=d
B=Fn9432(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+32)=B
D=int32(*_u8(a,uint32(d)))
if D!=120{goto b
}
*_i32(a,uint32(b)+36)=d+1
E=int32(*_u8(a,uint32(d)+1))
if E!=58{goto b
}
*_i32(a,uint32(b)+36)=d+2
i=Fn9439(m,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+40)
H=Fn9440(m,i,b+36,d+G,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto b
}
J=int32(*_u8(a,uint32(i)+8))
if J!=4{goto b
}
j= *_i32(a,uint32(b)+36)
o=j-1
*_i32(a,uint32(b)+36)=o
K=int32(*_u8(a,uint32(o)))
if K!=59{goto b
}
f=c-56
l= *_i64(a,uint32(i))
*_i32(a,uint32(b)+36)=j
if l&16777216!=0{goto h
}
q=int32(*_u8(a,uint32(j)))
switch q-67{case 0,12:goto e
case 1,2,3,4,5,6,7,8,9,10,11:goto b
default:}
switch q-97{case 0,17:goto e
default:}
b:aq= *_i32(a,uint32(b)+32)
Fn9433(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+8)=as
at= *_i32(a,uint32(b)+36)
au= *_i32(a,uint32(b)+44)
*_i64(a,uint32(b))=base.I64_extend_i32_s(at-au)
av= *(*int32)(unsafe.Add(a,_consts[29]))
aw=Fn11991(m,av,0,8582896,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
c:m.G0=b+48
return
a:return
g:n=0
Fn13876(m,n,9035621,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto c
f:af=int32(*_u8(a,uint32(h)))
if af!=109{goto b
}
*_i32(a,uint32(b)+36)=h+1
ag=int32(*_u8(a,uint32(h)+1))
if ag!=58{goto b
}
*_i32(a,uint32(b)+36)=h+2
k=Fn9439(m,b+32)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+40)
aj=Fn9440(m,k,b+36,d+ai,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto b
}
al=int32(*_u8(a,uint32(k)+8))
if al!=7{goto b
}
am= *_i32(a,uint32(k))
Fn11546(m,c,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(b)+32)
Fn9433(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
h:p=c-32
L= *_i32(a,uint32(p))
*_i32(a,uint32(p))=L&-16842752|base.I32_wrap_i64(l)&16842751
Fn13803(m,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(c-48))=0
O= *_i32(a,uint32(b)+36)
h=O
goto f
e:e=Fn9439(m,b+32)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+40)
R=Fn9440(m,e,b+36,d+Q,b+32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto b
}
T=int32(*_u8(a,uint32(e)+8))
if 1<uint32((T-7)&255){goto b
}
r=c-32
U= *_i32(a,uint32(r))
*_i32(a,uint32(r))=U&-16842752|base.I32_wrap_i64(l)&65535
V=int32(*_u8(a,uint32(e)+8))
if V==7{goto i
}
Fn8054(m,l0+16,f,e,0,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:s= *_i32(a,uint32(b)+36)
ae=int32(*_u8(a,uint32(s)))
if ae!=59{goto b
}
t=s+1
*_i32(a,uint32(b)+36)=t
h=t
goto f
i:Fn13803(m,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(e))
ay= *_i64(a,uint32(e)+4)
*_i64(a,uint32(c-52))=ay
*_i32(a,uint32(f))=X
*_i32(a,uint32(e)+8)=1
g= *_i32(a,uint32(f))
Y= *_i32(a,uint32(g))
if uint32(Y)<2{goto d
}
Z=Fn13279(m,g)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(c-48))=775
*_i32(a,uint32(f))=Z
ab=int32(*_u8(a,uint32(g)+4))
if ab&64!=0{goto d
}
ac= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ac-1
goto d
}
func Fn8928(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,S,b,T,U,r,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,s,ah,ai,aj,ak,al,am,an,ao,ap,aq,f,t,l int32
var g,u,v,w,x,d,y,ar,z,A,B,C,h,D,as,E int32
var F,G,H,i,I,at,n,J,K,j,o,L,au,av,aw,p int32
var ax,ay,az,k,q,N,O,P,aA,aB,Q,R,aC,c int32
_,_=T,af
e=0
S=m.G0
b=S-528
m.G0=b
T=Fn11217(m,l0,9835437,6)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
r=0
*_u8(a,uint32(b)+16)=uint8(r)
V=Fn11221(m,l0,b+16,511,r)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V==0{goto f
}
h:X=int32(*_u8(a,uint32(b)+16))
if 9<uint32((X-48)&255){goto c
}
Y=int32(*_u8(a,uint32(b)+17))
if 9<uint32((Y-48)&255){goto c
}
Z=int32(*_u8(a,uint32(b)+18))
if 9<uint32((Z-48)&255){goto c
}
aa=int32(*_u8(a,uint32(b)+19))
if aa==32{goto i
}
c:ab=Fn11221(m,l0,b+16,511,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if ab!=0{goto h
}
f:af=Fn11217(m,l0,9835444,6)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
s=0
*_u8(a,uint32(b)+16)=uint8(s)
ah=Fn11221(m,l0,b+16,511,s)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if ah==0{c=e
goto a
}
j:aj=int32(*_u8(a,uint32(b)+16))
if 9<uint32((aj-48)&255){goto d
}
ak=int32(*_u8(a,uint32(b)+17))
if 9<uint32((ak-48)&255){goto d
}
al=int32(*_u8(a,uint32(b)+18))
if 9<uint32((al-48)&255){goto d
}
am=int32(*_u8(a,uint32(b)+19))
if am==32{goto k
}
d:an=Fn11221(m,l0,b+16,511,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an!=0{goto j
}
c=e
a:m.G0=b+528
return c&65535
b:return 0
e:c=0
goto a
g:aC= *_i32(a,uint32(b)+12)
if aC==0{goto e
}
*_i32(a,uint32(l2))=Q
c=R
goto a
l:k=b+16|5
q=e
m:N=int32(*_u8(a,uint32(k-1)))
if N!=124{goto n
}
O=q+1
if O==3{goto o
}
P=O
p:k=k+1
q=P
goto m
i:ad=Fn37981(m,b+16,0,10)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if ad==229{goto l
}
goto f
k:ap=Fn37981(m,b+16,0,10)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
if ap!=227{c=e
goto a
}
f=b+16
q:t=f+1
l=int32(*_u8(a,uint32(f+4)))
if l==0{goto r
}
if uint32((l-58)&255)<246{f=t
goto q
}
r:if l==0{c=e
goto a
}
g=t
u=0
s:v=1
w=u+v
x=int32(*_u8(a,uint32(g+3)))
if uint32((x-48)&255)<10{g=g+v
u=w
goto s
}
d=0
if x!=44{c=d
goto a
}
y=g+3
ar=46
*_u8(a,uint32(y))=uint8(ar)
z=y
A=w
t:B=1
C=A+B
h=z+B
D=int32(*_u8(a,uint32(h)))
if uint32((D-48)&255)<10{z=h
A=C
goto t
}
if D!=44{c=d
goto a
}
as=46
*_u8(a,uint32(h))=uint8(as)
E=h
F=C
u:G=1
H=F+G
i=E+G
I=int32(*_u8(a,uint32(i)))
if uint32((I-48)&255)<10{E=i
F=H
goto u
}
if I!=44{c=d
goto a
}
at=46
*_u8(a,uint32(i))=uint8(at)
n=i
J=H
v:K=1
j=J+K
o=n+K
L=int32(*_u8(a,uint32(o)))
if uint32((L-48)&255)<10{n=o
J=j
goto v
}
if L!=44{c=d
goto a
}
au=0
*_u8(a,uint32(o))=uint8(au)
if 16<uint32(j){c=d
goto a
}
if j!=0{goto w
}
x:av=Fn37980(m,n+2,b+12,10)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
p= *_i32(a,uint32(b)+12)
if p==0{c=d
goto a
}
ax=int32(*_u8(a,uint32(p)))
if ax!=44{c=d
goto a
}
ay=Fn37980(m,p+1,b+12,10)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
Q=l1
R=ay+av<<8
goto g
w:base.MemoryCopy(m,l1,f+4,j)
goto x
o:aA=Fn37980(m,k,b+12,10)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
Q=0
R=aA
goto g
n:if N!=0{P=q
goto p
}
goto e
goto e
}
func Fn8932(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,A,b,c,B,C,D,q,E,F,G,H,I,J,K,L int32
var i,N,O,r,P,s,Q,R,t,S,d,T,U,V,h,g int32
var W,X,Y,u,v,w,Z,j,aa,ab,ac,ad,ae,af,ag,ah int32
var k,ai,aj,ak,al,am,an,ao,ap,l,aq,ar,f,x,as,at int32
var y,au,av,aw,o,ax,ay,az,n,aA,z,aB,p int32
_,_,_=C,aq,av
e=0
A=m.G0
b=A-592
m.G0=b
*_i32(a,uint32(b)+584)=e
*_i32(a,uint32(b)+576)=e
*_i32(a,uint32(b)+572)=e
*_u8(a,uint32(b)+48)=uint8(e)
c=Fn8927(m,l0,l1,l3,l5,b+588,b+584,b+580,b+576)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{f=e
goto b
}
C=Fn11217(m,c,9835923,8)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
q=0
*_u8(a,uint32(b)+48)=uint8(q)
E=Fn11221(m,c,b+48,511,q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{f=e
goto b
}
j:G=int32(*_u8(a,uint32(b)+48))
if 9<uint32((G-48)&255){goto c
}
H=int32(*_u8(a,uint32(b)+49))
if 9<uint32((H-48)&255){goto c
}
I=int32(*_u8(a,uint32(b)+50))
if 9<uint32((I-48)&255){goto c
}
J=int32(*_u8(a,uint32(b)+51))
if J==32{goto k
}
c:K=Fn11221(m,c,b+48,511,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto j
}
f=e
b:x= *_i32(a,uint32(b)+584)
if x!=0{goto l
}
m:if c!=0{goto n
}
f:o=0
ax=int32(*_u8(a,uint32(b)+48))
if ax==o{p=o
goto g
}
*_i32(a,uint32(b))=b+48
Fn11194(m,l0,l5,l3,60,8611636,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
p=o
g:m.G0=b+592
return p
h:Fn9589(m,u)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
n=Fn11435(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(n)+4)=c
*_i32(a,uint32(n))=g
z=Fn11205(m,23455084,n,0,l2)
a=m.M
aB=m.ExcPending
if aB==0{*_i32(a,uint32(n)+8)=z
p=z
goto g
}
a:return 0
k:i=Fn37981(m,b+48,0,10)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if uint32(i-300)<4294967196{f=i
goto b
}
O=0
*_u8(a,uint32(b)+48)=uint8(O)
r=Fn8928(m,c,b+32,b+572)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if r==0{f=i
goto b
}
s= *_i32(a,uint32(b)+572)
if s==0{goto o
}
t=s
p:S=m.G0
d=S-16
m.G0=d
*_i32(a,uint32(d))=t
*_i32(a,uint32(d)+4)=r
T=Fn13850(m,d+12,0,9094623,d)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(d)+12)
h=0
g=Fn11253(m,V,T,8,2,h,h,h,h,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(d)+12)
Fn11415(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
m.G0=d+16
if g==0{f=i
goto b
}
u= *_i32(a,uint32(b)+584)
v= *_i32(a,uint32(u)+24)
if v!=0{goto q
}
w=9440401
r: *_i32(a,uint32(b)+16)=w
Fn11224(m,c,9834730,b+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
j=0
*_u8(a,uint32(b)+48)=uint8(j)
aa=Fn11221(m,c,b+48,511,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{l=j
goto d
}
s:ac=int32(*_u8(a,uint32(b)+48))
if 9<uint32((ac-48)&255){goto e
}
ad=int32(*_u8(a,uint32(b)+49))
if 9<uint32((ad-48)&255){goto e
}
ae=int32(*_u8(a,uint32(b)+50))
if 9<uint32((ae-48)&255){goto e
}
af=int32(*_u8(a,uint32(b)+51))
if af==32{goto t
}
e:ag=Fn11221(m,c,b+48,511,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto s
}
l=j
d:aq=Fn11207(m,g,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f=l
goto b
o:Q= *_i32(a,uint32(b)+584)
R= *_i32(a,uint32(Q)+12)
t=R+20
goto p
q:w=v+20
goto r
t:k=Fn37981(m,b+48,0,10)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if base.B2i32(k!=150)&base.B2i32(k!=125)!=0{l=k
goto d
}
Fn11242(m,g,l5)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(b)+576)
if ak==0{goto h
}
al=Fn11254(m,g,57,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 0<=al{goto u
}
v:Fn11194(m,l0,l5,l3,56,8972281,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
l=k
goto d
u:an=Fn11255(m,g,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if 0<=an{goto h
}
goto v
l:Fn9589(m,x)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto m
n:if l5==0{goto i
}
at= *_i32(a,uint32(l5))
if at==0{goto i
}
y=0
Fn11210(m,l5,9,2,b+48,f,y,y)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
i:av=Fn11207(m,c,3)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto f
goto f
}
func Fn9069(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,D,E,i,F,h,j,k,G,H,I,l,J,s,n,t int32
var o,u,v,p,e,f,K,L,N,O,P,Q,R,S,q,w int32
var x,y,z,A,r,B,T,U,C,V,W,g,X,b,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,c int32
var ak,al,am int64
d=4
if uint32(l2)<8{c=d
goto b
}
D= *_i32(a,uint32(l1))
E= *_i32(a,uint32(l1)+4)
i=m.T0[E].(func(*base.Module,int32,int32)int32)(m,D,8)
a=m.M
F=m.ExcPending
if F!=0{goto d
}
if i==0{goto h
}
ak= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=ak+8
h=8
j= *_i32(a,uint32(i))
k=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(h)%32))^base.I32_rotr(j,h)
*_i32(a,uint32(l4))=k
G= *_i32(a,uint32(i)+4)
*_i32(a,uint32(l4)+4)=G
switch k{case 0:goto i
case 1:goto j
default:e=k
f=h
}
k:if uint32(e)<uint32(f){c=d
goto b
}
if uint32(l2)<uint32(e){c=d
goto b
}
K= *_i32(a,uint32(l4)+4)
if K==1635018093{goto c
}
L= *_i32(a,uint32(l4)+4)
if L==1836345712{goto c
}
N= *_i32(a,uint32(l4)+4)
if N==1634562153{goto c
}
O= *_i32(a,uint32(l4)+4)
if O==1701868393{goto c
}
P= *_i32(a,uint32(l4)+4)
if P==1769498992{goto c
}
Q= *_i32(a,uint32(l4)+4)
if Q==1717924457{goto c
}
R= *_i32(a,uint32(l4)+4)
if R==1131967841{goto c
}
S= *_i32(a,uint32(l4)+4)
if S!=1718511977{goto l
}
c:r=f|4
B=1
m:if uint32(e)<uint32(r){c=d
goto b
}
*_i32(a,uint32(l4)+16)=e-r
if l0==0{goto n
}
e:U= *_i32(a,uint32(l3))
C=U+1
*_i32(a,uint32(l3))=C
if uint32(C)<=4095{goto f
}
return 3
b:return c
d:return 0
h:return 2
g: *_i32(a,uint32(l4))=p
e=p
f=v
goto k
i:if l0!=0{c=d
goto b
}
v=h
p=l2
goto g
j:if uint32(l2)<16{c=d
goto b
}
H= *_i32(a,uint32(l1))
I= *_i32(a,uint32(l1)+4)
l=m.T0[I].(func(*base.Module,int32,int32)int32)(m,H,8)
a=m.M
J=m.ExcPending
if J!=0{goto d
}
if l==0{goto o
}
al= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=al+8
s=16
n= *_i32(a,uint32(l))
t=8
if int32(uint32((n^base.I32_rotr(n,s))&-16711936)>>(uint(t)%32))^base.I32_rotr(n,t)!=0{goto p
}
o= *_i32(a,uint32(l)+4)
u=8
v=s
p=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(o,u)
goto g
o:return 2
p:return 3
l:q= *_i32(a,uint32(l4)+4)
w=8
x=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(q,w)
y=1768842853
z=base.B2i32(uint32(y)<uint32(x))-base.B2i32(uint32(x)<uint32(y))
if z!=0{goto q
}
A=f|4
r:r=A
B=base.B2i32(z==0)
goto m
q:A=f
goto r
f: *_i64(a,uint32(l4)+8)=0
if B==0{goto a
}
V= *_i32(a,uint32(l1))
W= *_i32(a,uint32(l1)+4)
g=m.T0[W].(func(*base.Module,int32,int32)int32)(m,V,4)
a=m.M
X=m.ExcPending
if X!=0{goto d
}
if g==0{c=2
goto b
}
am= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l1)+16)=am+4
b=int32(*_u8(a,uint32(g)))
*_i32(a,uint32(l4)+8)=b
Y=int32(*_u8(a,uint32(g)+3))
Z=int32(*_u8(a,uint32(g)+1))
aa=int32(*_u8(a,uint32(g)+2))
*_i32(a,uint32(l4)+12)=Y|(Z<<16|aa<<8)
ab= *_i32(a,uint32(l4)+4)
if base.B2i32(b==0)&base.B2i32(ab==1635018093)!=0{goto a
}
ac= *_i32(a,uint32(l4)+4)
if base.B2i32(ac==1836345712)&base.B2i32(uint32(b)<2)!=0{goto a
}
ad= *_i32(a,uint32(l4)+4)
if base.B2i32(ad==1634562153)&base.B2i32(uint32(b)<2)!=0{goto a
}
ae= *_i32(a,uint32(l4)+4)
if base.B2i32(b==0)&base.B2i32(ae==1701868393)!=0{goto a
}
af= *_i32(a,uint32(l4)+4)
if base.B2i32(b==0)&base.B2i32(af==1769498992)!=0{goto a
}
ag= *_i32(a,uint32(l4)+4)
if base.B2i32(ag==1717924457)&base.B2i32(uint32(b)<2)!=0{goto a
}
ah= *_i32(a,uint32(l4)+4)
if base.B2i32(b==0)&base.B2i32(ah==1131967841)!=0{goto a
}
ai= *_i32(a,uint32(l4)+4)
if base.B2i32(ai==1718511977)&base.B2i32(uint32(b)<2)!=0{goto a
}
aj= *_i32(a,uint32(l4)+4)
if base.B2i32(aj==1701211753)&base.B2i32(b&254==2)!=0{goto a
}
*_i32(a,uint32(l4)+4)=1885956979
a:c=0
goto b
n:T= *_i32(a,uint32(l4)+4)
if T==1887007846{goto f
}
goto e
goto e
}
func Fn9125(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,aS,b,aT,T,aU,v,aV,aW,U,V,aX,W,w,aY,X int32
var aZ,a0,x,a1,Y,a2,a3,Z,aa,ab,ac,ad,ae,af,ag,ah int32
var a4,a5,a6,a7,i,a8,c,y,ai,a9,ba,aj,o,z,ak,A int32
var al,am,an,ao,B,p,ap,aq,ar,C,q,as,at,D,au,av int32
var r,bb,aw,j,ax,e,bc,bd,be,E,ay,az,F,bf,G,f int32
var bg,H,bh,g,bi,aA int32
var bj,bk,aB,bl,k,I,h,aC,aD,aE,aF,J,aG,aH,aI,K int64
var L,N,aJ,aK,O,P,s,Q,aL,R,aM,bm,S,t,aN int64
var bn,aO,l,d,aP,aQ,n,aR float64
u=0
aS=m.G0
b=aS-32
m.G0=b
aT= *_i32(a,uint32(l0)+28)
if aT!=3{goto k
}
v=l0+48
aV=int32(*_u8(a,uint32(l0)+56))
if aV==6{goto l
}
U=1
V=Fn11520(m,v,U)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if V!=0{W=V
goto e
}
ab=v
ac=U
ad=4
m:ae=ad
af=ab
ag=ac
ah=9
n:Fn11503(m,ah,ag,0,ae,af)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
b:m.G0=b+32
return
f:aB= *_i64(a,uint32(b)+8)
if uint64(aB-37)<=18446744073709551580{goto o
}
bl= *_i64(a,uint32(b))
if uint64(bl-37)<=18446744073709551580{goto p
}
Fn9117(m,W,base.I32_wrap_i64(aB),b+16)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
i= *_i32(a,uint32(b))
a8=m.G0
c=a8-1104
m.G0=c
y=b+16
ai=int32(*_u8(a,uint32(y)+8))
if ai!=4{goto q
}
if 4294967260<uint32(i-37){goto r
}
g:ba= *(*int32)(unsafe.Add(a,_consts[1]))
g=ba
d:m.G0=c+1104
if g==0{goto b
}
*_i32(a,uint32(l1))=g
bi= *_i32(a,uint32(g)+4)
if bi&64!=0{goto s
}
aA=262
t: *_i32(a,uint32(l1)+8)=aA
goto b
k:T=3
Fn11502(m,T,T)
a=m.M
aU=m.ExcPending
if aU==0{ae=0
af=u
ag=u
ah=1
goto n
}
a:return
e:w=l0- -64
aY=int32(*_u8(a,uint32(l0)+72))
if aY==4{goto u
}
X=2
aZ=Fn11526(m,w,b+8,X)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ==0{Z=w
aa=X
goto v
}
w:x=l0+80
a1=int32(*_u8(a,uint32(l0)+88))
if a1==4{goto x
}
Y=3
a2=Fn11526(m,x,b,Y)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto f
}
Z=x
aa=Y
v:ab=Z
ac=aa
ad=0
goto m
l:aW= *_i32(a,uint32(v))
W=aW
goto e
u:bj= *_i64(a,uint32(w))
*_i64(a,uint32(b)+8)=bj
goto w
x:bk= *_i64(a,uint32(x))
*_i64(a,uint32(b))=bk
goto f
o:Fn11511(m,2,9528045,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
p:Fn11511(m,3,9528045,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
r:bm= *_i64(a,uint32(y))
be=0
*_u8(a,uint32(c)+80)=uint8(be)
S=base.I64_extend_i32_u(i)
E=20
ay=c+80
t=bm
y:az=1
F=ay-az
aN=base.I64_div_u_s(t,S)
bf=int32(*_u8(a,uint32(base.I32_wrap_i64(t-aN*S))+uint32(_consts[30])))
*_u8(a,uint32(F))=uint8(bf)
G=E+az
if uint64(S)<=uint64(t){E=G
ay=F
t=aN
goto y
}
f=Fn11462(m,(E+9)&-8)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
H=G-20
*_i32(a,uint32(f)+16)=H
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
if H!=0{goto z
}
A:bh=0
*_u8(a,uint32(G+f))=uint8(bh)
g=f
goto d
B:aj=0
*_u8(a,uint32(c)+1092)=uint8(aj)
l=base.F64_convert_i32_u(i)
o=c+1091
z=aj
d=aO
C:k=base.I64_reinterpret_f64(l)
I=k<<1
if I==0{goto h
}
if base.F64_ne(l,l)!=0{goto h
}
h=base.I64_reinterpret_f64(d)
ak=2047
A=base.I32_wrap_i64(int64(uint64(h)>>52))&ak
if A!=ak{goto D
}
h:aP=base.F64_mul(d,l)
n=base.F64_div(aP,aP)
c:bb=int32(*_u8(a,uint32(base.I32_trunc_sat_f64_s(n))+uint32(_consts[30])))
*_u8(a,uint32(o))=uint8(bb)
aw=1
j=z+aw
ax=o-aw
if uint32(o)<=uint32(c+16){goto E
}
aR=base.F64_div(d,l)
if base.F64_ge(base.F64_abs(aR),float64(1))!=0{o=ax
z=j
d=aR
goto C
}
E:e=Fn11462(m,(z+29)&-8)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
*_i32(a,uint32(e)+16)=j
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
if j!=0{goto F
}
G:bd=0
*_u8(a,uint32(j+e+20))=uint8(bd)
g=e
goto d
q:if uint32(i-37)<4294967261{goto g
}
if ai!=5{goto g
}
bn= *_f64(a,uint32(y))
aO=base.F64_floor(bn)
if base.F64_ne(base.F64_abs(aO),math.Float64frombits(uint64(0x7ff0000000000000)))!=0{goto B
}
*_i32(a,uint32(c))=i
Fn13880(m,9100478,c)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
g=u
goto d
D:aC=h<<1
if uint64(aC)<=uint64(I){goto H
}
al=base.I32_wrap_i64(int64(uint64(k)>>52))&2047
if A==0{goto I
}
p=A
J=h&4503599627370495|4503599627370496
J:if al==0{goto K
}
q=al
K=k&4503599627370495|4503599627370496
L:if q<p{goto M
}
O=J
D=p
N:P=O-K
if P<0{s=O
goto i
}
if P!=0{s=P
goto i
}
n=base.F64_mul(d,float64(0))
goto c
H:if I==aC{goto O
}
aQ=d
P:n=aQ
goto c
O:aQ=base.F64_mul(d,float64(0))
goto P
I:am=0
aD=h<<12
if 0<=aD{goto Q
}
B=am
R:p=B
J=h<<(uint(base.I64_extend_i32_u(1-B))%64)
goto J
Q:aE=aD
an=am
S:ao=an-1
aF=aE<<1
if 0<=aF{aE=aF
an=ao
goto S
}
B=ao
goto R
K:ap=0
aG=k<<12
if 0<=aG{goto T
}
C=ap
U:q=C
K=k<<(uint(base.I64_extend_i32_u(1-C))%64)
goto L
T:aH=aG
aq=ap
V:ar=aq-1
aI=aH<<1
if 0<=aI{aH=aI
aq=ar
goto V
}
C=ar
goto U
M:L=J
as=p
W:N=L-K
if N<0{aJ=L
goto j
}
if N!=0{aJ=N
goto j
}
n=base.F64_mul(d,float64(0))
goto c
X:O=aK
D=q
goto N
j:aK=aJ<<1
at=as-1
if q<at{L=aK
as=at
goto W
}
goto X
i:if uint64(s)<=4503599627370495{goto Y
}
R=s
r=D
Z:if 0<r{goto aa
}
aM=int64(uint64(R)>>(uint(base.I64_extend_i32_u(1-r))%64))
ab:n=base.F64_reinterpret_i64(aM|h&int64(-9223372036854775807-1))
goto c
Y:Q=s
au=D
ac:av=au-1
aL=Q<<1
if uint64(Q)<2251799813685248{Q=aL
au=av
goto ac
}
R=aL
r=av
goto Z
aa:aM=R-4503599627370496|base.I64_extend_i32_u(r)<<52
goto ab
F:base.MemoryCopy(m,e+20,ax+1,j)
goto G
z:base.MemoryCopy(m,f+20,F,H)
goto A
s:aA=6
goto t
}
func Fn9188(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,W,C,X,o,Y,Z,D,E,aa,F,G,H,I,ab int32
var p,h,ac,J,ad,K,c,ae,n,q,b,i,L,r,N,e int32
var af,ag,ah,s,d,ai,aj,ak,f,al,am,an,ao,ap,t,O int32
var u,v,P,w,aq,j,ar,as,k,at,au,l,av,Q,aw,ax int32
var x,ay,R int32
var g,y,z,S,T,U,V int64
A=0
B=1
W= *_i32(a,uint32(l0)+28)
if W!=B{goto i
}
o=l0+48
Y=int32(*_u8(a,uint32(l0)+56))
if Y==6{goto j
}
D=1
E=Fn11520(m,o,D)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if E!=0{p=E
goto e
}
F=9
G=D
H=o
I=4
k:Fn11503(m,F,G,0,I,H)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
e:h= *_i32(a,uint32(p)+16)
if h==0{goto l
}
J=3
ad=base.I32_div_u_s(h*J,int32(66))
K=ad+h+1
c=Fn11465(m,J,K,24)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(c)+16)=K*3
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
n=c+20
if h!=0{goto m
}
w=n
n:aq=0
*_u8(a,uint32(w))=uint8(aq)
j=w-n
ar=int32(*_u8(a,uint32(c)+4))
if ar&64!=0{goto f
}
as= *_i32(a,uint32(c))
if as!=1{goto f
}
k=Fn11467(m,c,1,j,24)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i64(a,uint32(k)+8)=0
*_i32(a,uint32(k)+16)=j
au= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=au& -513
x=k
o: *_i32(a,uint32(l1))=x
ay= *_i32(a,uint32(x)+4)
if ay&64!=0{goto p
}
R=262
q: *_i32(a,uint32(l1)+8)=R
return
i:C=1
Fn11502(m,C,C)
a=m.M
X=m.ExcPending
if X==0{F=B
G=A
H=A
I=0
goto k
}
a:return
j:Z= *_i32(a,uint32(o))
p=Z
goto e
l: *_i32(a,uint32(l1)+8)=6
ac= *(*int32)(unsafe.Add(a,_consts[1]))
*_i32(a,uint32(l1))=ac
return
m:q=h
b=n
i=p+20
g=0
r:L=1
r=i+L
N=q-L
e=int32(*_u8(a,uint32(i)))
if e!=13{goto d
}
if N==0{goto d
}
af=int32(*_u8(a,uint32(r)))
if af!=10{goto d
}
ag=13
*_u8(a,uint32(b))=uint8(ag)
ah=int32(*_u8(a,uint32(i)+1))
*_u8(a,uint32(b)+1)=uint8(ah)
s=2
u=q-s
v=b+s
V=0
P=i+s
s:if u!=0{q=u
b=v
i=P
g=V
goto r
}
w=v
goto n
d:d=base.I32_extend8_s(e)
if d==127{goto b
}
if base.B2i32(e==127)|base.B2i32(uint32(e)<32)!=0{goto b
}
if d<0{goto b
}
if d==61{goto b
}
if d!=32{goto g
}
ai=int32(*_u8(a,uint32(r)))
if ai!=13{goto g
}
b:y=g+3
if base.B2i32(0<=d)&base.B2i32(76<=uint64(y))!=0{goto c
}
if base.B2i32(d< -32)&base.B2i32(uint64(g-70)<=18446744073709551539)!=0{goto c
}
if base.B2i32(d&240==224)&base.B2i32(uint64(g-67)<=18446744073709551539)!=0{goto c
}
if 18446744073709551539<uint64(g+-64){f=b
z=y
goto h
}
if uint32((d+16)&255)<=4{goto c
}
f=b
z=y
h:al=61
*_u8(a,uint32(f))=uint8(al)
am=int32(*_u8(a,uint32(e&15)+uint32(_consts[31])))
*_u8(a,uint32(f)+2)=uint8(am)
an=int32(*_u8(a,uint32(int32(uint32(e)>>4))+uint32(_consts[31])))
*_u8(a,uint32(f)+1)=uint8(an)
U=z
O=f+3
t:u=N
v=O
V=U
P=r
goto s
g:S=g+1
if 76<=uint64(S){goto u
}
t=b
T=S
v: *_u8(a,uint32(t))=uint8(d)
U=T
O=t+1
goto t
c:aj=10
*_u8(a,uint32(b)+2)=uint8(aj)
ak=3389
*_u16(a,uint32(b))=uint16(ak)
f=b+3
z=3
goto h
u:ao=10
*_u8(a,uint32(b)+2)=uint8(ao)
ap=3389
*_u16(a,uint32(b))=uint16(ap)
t=b+3
T=1
goto v
f:l=Fn11462(m,(j+28)&-8)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l)+16)=j
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=94489280513
Q=j+1
if Q!=0{goto w
}
x:aw=int32(*_u8(a,uint32(c)+4))
if aw&64==0{goto y
}
z:x=l
goto o
w:base.MemoryCopy(m,l+20,n,Q)
goto x
y:ax= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ax-1
goto z
p:R=6
goto q
}
func Fn9343(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,ad,b,u,v,ae,o,af,ag,w,x,ah,p,q,ai,y int32
var aj,ak,z,A,B,C,D,E,F,al,am,G,k,H,I,g int32
var J,l,an,h,K,ao,i,ap,L,aq,ar,N,as,at,O,au int32
var P,Q,R,S,r,T,av,U,aw,s,V,ax,ay,e,d,az int32
var W,aA,aB,aC,aD,aE,c,j,aF,X,aG int32
var Y,Z,aH,t,aa,f,ab,aI,ac,aJ int64
n=0
Y=0
ad=m.G0
b=ad-1296
m.G0=b
*_i64(a,uint32(b)+264)=Y
u= *_i32(a,uint32(l0)+28)
if uint32(u-3)<=4294967293{goto i
}
o=l0+48
af=int32(*_u8(a,uint32(l0)+56))
if af==6{goto j
}
w=1
x=Fn11520(m,o,w)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if x!=0{p=x
goto d
}
z=o
A=w
B=4
k:C=9
D=z
E=B
F=A
l:Fn11503(m,C,F,0,E,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:m.G0=b+1296
return
e:G=0
base.MemoryFill(m,b+272,G,int32(1024))
k= *_i32(a,uint32(p)+16)
if k==G{goto f
}
H=k&3
I=p+20
if 4<=uint32(k){goto m
}
S=I
n:r=S
T=H
o:av=int32(*_u8(a,uint32(r)))
U=b+272+av<<2
aw= *_i32(a,uint32(U))
s=1
*_i32(a,uint32(U))=aw+s
V=T-s
if V!=0{r=r+s
T=V
goto o
}
f:if uint64(aa)<=2{goto p
}
q:e=b+272
d=0
f=0
r:ab= *_i64(a,uint32(b)+264)
if 4<uint64(ab){c=d
goto b
}
switch base.I32_wrap_i64(ab)-1{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:}
aI=int64(*_i32(a,uint32(e)))
Fn11558(m,l1,f,aI)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=d
b:ac=f+1
if ac!=256{e=e+4
d=c
f=ac
goto r
}
aJ= *_i64(a,uint32(b)+264)
if 1<uint64(aJ-3){goto c
}
j=Fn11462(m,(c+28)&-8)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(j)+16)=c
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
X=j+20
if c!=0{goto w
}
x: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=j
aG=0
*_u8(a,uint32(c+X))=uint8(aG)
goto c
g:if uint64(t)<5{aa=t
goto e
}
Fn11511(m,2,9528082,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
y:aH= *_i64(a,uint32(b)+264)
t=aH
goto g
i:v=1
Fn11502(m,v,2)
a=m.M
ae=m.ExcPending
if ae==0{C=v
D=n
E=n
F=n
goto l
}
a:return
d:if u==1{goto z
}
q=l0- -64
ai=int32(*_u8(a,uint32(l0)+72))
if ai==4{goto A
}
y=2
aj=Fn11526(m,q,b+264,y)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto y
}
z=q
A=y
B=0
goto k
j:ag= *_i32(a,uint32(o))
p=ag
goto d
z:aa=Y
goto e
A:Z= *_i64(a,uint32(q))
*_i64(a,uint32(b)+264)=Z
t=Z
goto g
m:g=I
J=k& -4
B:l=b+272
an=int32(*_u8(a,uint32(g)))
h=2
K=l+an<<(uint(h)%32)
ao= *_i32(a,uint32(K))
i=1
*_i32(a,uint32(K))=ao+i
ap=int32(*_u8(a,uint32(g+i)))
L=l+ap<<(uint(h)%32)
aq= *_i32(a,uint32(L))
*_i32(a,uint32(L))=aq+i
ar=int32(*_u8(a,uint32(g+h)))
N=l+ar<<(uint(h)%32)
as= *_i32(a,uint32(N))
*_i32(a,uint32(N))=as+i
at=int32(*_u8(a,uint32(g+3)))
O=l+at<<(uint(h)%32)
au= *_i32(a,uint32(O))
*_i32(a,uint32(O))=au+i
P=4
Q=g+P
R=J-P
if R!=0{g=Q
J=R
goto B
}
if H==0{goto f
}
S=Q
goto n
p:ax=Fn13254(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ax
goto q
h:c=d+1
goto b
v:aE= *_i32(a,uint32(e))
if aE!=0{c=d
goto b
}
*_u8(a,uint32(d+b))=uint8(f)
goto h
u:aD= *_i32(a,uint32(e))
if aD==0{c=d
goto b
}
*_u8(a,uint32(d+b))=uint8(f)
goto h
t:aB= *_i32(a,uint32(e))
if aB!=0{c=d
goto b
}
Fn11558(m,l1,f,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
c=d
goto b
s:W= *_i32(a,uint32(e))
if W==0{c=d
goto b
}
Fn11558(m,l1,f,base.I64_extend_i32_s(W))
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=d
goto b
w:base.MemoryCopy(m,X,b,c)
goto x
}
func Fn9353(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,ac,b,p,C,ad,q,ae,af,D,E,ag,f,r,ah,F int32
var ai,aj,s,G,H,I,ak,J,t,al,d,o,K,am,an,ao int32
var L,N,ap,aq,O,k,u,ar,as,at,l,v,au,av,P,Q int32
var h,c,i,aw,w,R,x,ax,S,e,ay,az,n,j,T,U int32
var V,W,y,z,A,B,aA int32
var aB,X,Y,Z,aa,ab,aC int64
g=0
ac=m.G0
b=ac-272
m.G0=b
*_i64(a,uint32(b)+8)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-4)<=4294967292{goto o
}
q=l0+48
ae=int32(*_u8(a,uint32(l0)+56))
if ae==6{goto p
}
D=1
E=Fn11520(m,q,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if E!=0{f=E
goto h
}
y=9
z=q
A=D
B=4
i:Fn11503(m,y,A,0,B,z)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
b:m.G0=b+272
return
j:y=U
z=V
A=W
B=0
goto i
o:C=1
Fn11502(m,C,3)
a=m.M
ad=m.ExcPending
if ad==0{U=C
V=g
W=g
goto j
}
a:return
h:if p==1{goto k
}
r=l0- -64
ah=int32(*_u8(a,uint32(l0)+72))
if ah==4{goto q
}
F=2
ai=Fn11526(m,r,b+8,F)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto l
}
U=9
V=r
W=F
goto j
p:af= *_i32(a,uint32(q))
f=af
goto h
c:X= *_i64(a,uint32(b)+8)
if uint64(X)<=2{goto r
}
Fn11511(m,2,8881589,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
k:d=g
o=0
goto c
l:if p!=3{goto k
}
s=l0+80
G=int32(*_u8(a,uint32(l0)+88))
if G!=6{goto s
}
J= *_i32(a,uint32(s))
if J!=0{t=J
goto m
}
d=g
o=0
goto c
q:aB= *_i64(a,uint32(r))
*_i64(a,uint32(b)+8)=aB
goto l
m:al= *_i32(a,uint32(t)+16)
d=t+20
o=al
goto c
s:if G==1{d=g
o=0
goto c
}
H=3
I=Fn11520(m,s,H)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if I!=0{t=I
goto m
}
y=9
z=s
A=H
B=5
goto i
n:if d!=0{goto t
}
O=N
u:k=f+20
u=O+k
ar=int32(*_u8(a,uint32(f)+20))
switch ar-39{case 0:goto v
default:l=k
case 6:goto w
}
f:v=u-1
au=int32(*_u8(a,uint32(v)))
if au==45{goto x
}
h=u
y:if uint32(l)<uint32(h){goto z
}
ab=0
A:aC= *_i64(a,uint32(b)+8)
if aC!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=ab
goto b
B:an=Fn13254(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=an
L= *_i32(a,uint32(f)+16)
if L==0{goto b
}
N=L
goto n
r:switch base.I32_wrap_i64(X)-1{case 0,1:goto B
default:}
K= *_i32(a,uint32(f)+16)
if K!=0{N=K
goto n
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=0
goto b
t:Fn9251(m,d,o,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(f)+16)
O=aq
goto u
d:l=f+21
goto f
w:if d==0{goto d
}
at=int32(*_u8(a,uint32(b)+61))
if at!=0{l=k
goto f
}
goto d
v:if d==0{goto d
}
as=int32(*_u8(a,uint32(b)+55))
if as==0{goto d
}
l=k
goto f
x:av=int32(*_u8(a,uint32(b)+61))
if av!=0{goto C
}
P=v
D:if d!=0{goto E
}
Q=v
F:h=Q
goto y
C:P=u
goto D
E:Q=P
goto F
z:c=l
i=g
G:Y= *_i64(a,uint32(b)+8)
if Y!=0{goto H
}
I:if uint32(h)<=uint32(c){goto J
}
w=0
K:R=w+c
x=int32(*_u8(a,uint32(R)))
if uint32(x|32-97)<26{goto g
}
if d!=0{goto L
}
M:switch x-39{case 0,6:goto g
default:e=R
}
N:if uint32(e)<=uint32(c){n=e
j=i
goto e
}
Z=1
aa=Y-Z
if uint64(aa)<=uint64(Z){goto O
}
n=e
j=i+1
e:T=n+1
if uint32(T)<uint32(h){c=T
i=j
goto G
}
ab=base.I64_extend_i32_u(j)
goto A
H:aw= *(*int32)(unsafe.Add(a,_consts[32]))
if aw!=0{goto b
}
goto I
J:n=c
j=i
goto e
P:e=h
goto N
g:S=w+1
if h-c!=S{w=S
goto K
}
goto P
L:ax=int32(*_u8(a,uint32(b+16+x)))
if ax!=0{goto g
}
goto M
O:if base.I32_wrap_i64(aa)!=1{goto Q
}
Fn11564(m,l1,base.I64_extend_i32_s(c-k),c,e-c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
n=e
j=i
goto e
Q:Fn11572(m,l1,c,e-c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
n=e
j=i
goto e
}
func Fn9861(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,Z,b,c,A,f,l,n,d,o,aa,B,ab,ac,h,p int32
var C,D,E,F,G,H,I,ad,J,ae,q,r,i,af,K,s int32
var L,ag,ah,N,t,ai,aj,ak,al,am,an,ao,ap,O,aq,ar int32
var as,at,P,au,av,u,aw,ax,ay,az,aA,aB,aC,v,w,e int32
var j,Q,R,x,g,aD,aE,S,aF,aG,T,aH,aI,U,aJ,aK int32
var y,V,k,W,aL,aM,X,Y int32
z=0
Z=m.G0
b=Z-4176
m.G0=b
c=Fn38022(m,l1*3+1)
a=m.M
if l1!=0{goto m
}
E=z
n:F=0
*_u8(a,uint32(E+c))=uint8(F)
G=Fn38006(m,l0,9439340)
a=m.M
if G==F{goto f
}
H=47
I=Fn37989(m,l0,H)
a=m.M
ad=int32(*_u8(a,uint32(I)))
if ad==H{goto o
}
J=0
p:if uint32(J)<=uint32(G){goto f
}
ae=Fn37997(m,l0)
a=m.M
q=ae+1
r=Fn38022(m,q)
a=m.M
if r==0{goto g
}
if q==0{goto g
}
base.MemoryCopy(m,r,l0,q)
g:e=r
b:j=Fn37997(m,e)
a=m.M
if j<=0{goto h
}
Q=j&3
R=0
if 4<=uint32(j){goto q
}
V=R
r:k=e+V
W=Q
s:aL=int32(*_u8(a,uint32(k)))
if aL==92{goto t
}
u:X=1
Y=W-X
if Y!=0{k=k+X
W=Y
goto s
}
h:Fn38023(m,c)
a=m.M
m.G0=b+4176
return e
m:A=l1
f=z
l=l0
v:n=f+c
d=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(n))=uint8(d)
if 47<uint32(d){goto i
}
if uint32((d-45)&255)<2{goto i
}
if d&255!=47{goto c
}
h=f
d:p=1
C=h+p
D=A-p
if D!=0{A=D
f=C
l=l+p
goto v
}
E=C
goto n
c:aa=37
*_u8(a,uint32(n))=uint8(aa)
B=f+2
ab=int32(*_u8(a,uint32(d&15)+uint32(_consts[33])))
*_u8(a,uint32(c+B))=uint8(ab)
ac=int32(*_u8(a,uint32(int32(uint32(d&240)>>4))+uint32(_consts[33])))
*_u8(a,uint32(n+1))=uint8(ac)
h=B
goto d
i:if 249<uint32((d-65)&255){goto c
}
o=d&255
if o==95{goto j
}
if uint32((d-97)&255)<250{goto j
}
if o!=92{goto c
}
h=f
goto d
j:if uint32(o)<123{h=f
goto d
}
goto c
f:i=int32(*_u8(a,uint32(l0)))
if i==47{goto e
}
if i==92{goto e
}
af=int32(*_u8(a,uint32(l0)+1))
if af==58{goto e
}
K=b- -64
s= *(*int32)(unsafe.Add(a,_consts[34]))
if K==0{goto w
}
ag=Fn37997(m,s)
a=m.M
if 4096<uint32(ag+1){goto x
}
ah=Fn37991(m,K,s)
a=m.M
N=ah
y:t=N
k:if t==0{goto z
}
A:aj=Fn11471(m,b- -64)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[35]))=aj
al=Fn37997(m,b- -64)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[36]))=al
am=Fn13812(m,b+4168,l0,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto B
}
P=0
C:au= *_i32(a,uint32(b)+uint32(_consts[35]))
Fn11415(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=P
goto b
o:J=I
goto p
e:u=int32(*_u8(a,uint32(l0)+1))
if base.B2i32(u!=92)&base.B2i32(u!=47)==0{goto D
}
if base.B2i32(i!=92)&base.B2i32(i!=47)==0{goto E
}
if u==58{goto F
}
aC=Fn37997(m,c)
a=m.M
v=aC+1
w=Fn38022(m,v)
a=m.M
if w==0{goto l
}
if v==0{goto l
}
base.MemoryCopy(m,w,c,v)
l:e=w
goto b
w:L=Fn37993(m,s)
a=m.M
if L!=0{N=L
goto y
}
*(*int32)(unsafe.Add(a,_consts[37]))=48
t=0
goto k
x: *(*int32)(unsafe.Add(a,_consts[37]))=68
t=0
goto k
z:ai=0
*_u8(a,uint32(b)+64)=uint8(ai)
goto A
a:return 0
B:ao= *_i32(a,uint32(b)+uint32(_consts[35]))
ap= *_i32(a,uint32(b)+uint32(_consts[36]))
O=Fn11472(m,ao,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+48)=O
ar=Fn9949(m,8609728,b+48)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn11415(m,O)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
P=ar
goto C
D: *_i32(a,uint32(b)+32)=c
aw=Fn9949(m,8609022,b+32)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=aw
goto b
E: *_i32(a,uint32(b)+16)=c
ay=Fn9949(m,8609728,b+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e=ay
goto b
F: *_i32(a,uint32(b))=c
aA=Fn9949(m,8609767,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e=aA
goto b
q:x=R
G:g=e+x
aD=int32(*_u8(a,uint32(g)))
if aD==92{goto H
}
I:S=g+1
aF=int32(*_u8(a,uint32(S)))
if aF==92{goto J
}
K:T=g+2
aH=int32(*_u8(a,uint32(T)))
if aH==92{goto L
}
M:U=g+3
aJ=int32(*_u8(a,uint32(U)))
if aJ==92{goto N
}
O:y=x+4
if j&2147483644!=y{x=y
goto G
}
if Q==0{goto h
}
V=y
goto r
H:aE=47
*_u8(a,uint32(g))=uint8(aE)
goto I
J:aG=47
*_u8(a,uint32(S))=uint8(aG)
goto K
L:aI=47
*_u8(a,uint32(T))=uint8(aI)
goto M
N:aK=47
*_u8(a,uint32(U))=uint8(aK)
goto O
t:aM=47
*_u8(a,uint32(k))=uint8(aM)
goto u
}
func Fn10174(m*base.Module)int32{a:=m.M
var D,E,F,b,G,H,I,J,K,e,L,r,g,N,O,P int32
var Q,R,S,T,k,U,V,W,f,X,s,h,Y,Z,aa,ab int32
var ac,ad,ae,t,af,c,ag,ah,d,ai,aj,i,u,ak,al,am int32
var an,v,ao,ap,aq,ar,as,w,at,x,au,y,av,z,aw,ax int32
var A int32
var B,ay,az,aA,aB,aC,aD,aE,aF,aG,C,aH,aI,aJ,aK,aL int64
var aM,aN,aO,aP,l,n,o int64
var j,p,q float64
_,_,_,_,_,_=Q,ab,ak,am,ao,ar
D=m.G0
E=m.G4
if D-E<65536{goto g
}
F=m.G0
b=F-256
m.G0=b
G=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if G==0{goto h
}
K= *(*int32)(unsafe.Add(a,_consts[40]))
e=b+176
B=0
L=m.G0
r=16
g=L-r
m.G0=g
N=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
*_u8(a,uint32(e))=uint8(N)
O=int32(*(*uint16)(unsafe.Add(a,_consts[42])))
*_u16(a,uint32(e)+1)=uint16(O)
ay= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(e)+4)=ay
P= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(e)+12)=P
az= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(e)+16)=az
*_i64(a,uint32(g)+8)=B
*_i64(a,uint32(g))=B
Q=Fn37733(m,26781864,g)
a=m.M
aA=int64(*_i32(a,uint32(g)+8))
aB= *_i64(a,uint32(g))
aC= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(e)+32)=aC
aD= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(e)+40)=aD
aE= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(e)+48)=aE
aF= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(e)+24)=aA+aB*1000000000-aF
m.G0=g+r
R= *_i32(a,uint32(b)+184)
aG=Fn9959(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[50]))
k= *_i32(a,uint32(T+8))
U= *(*int32)(unsafe.Add(a,_consts[39]))
V=m.T0[U].(func(*base.Module)int32)(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
f=b+176
C=0
X=m.G0
s=16
h=X-s
m.G0=h
Y=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
*_u8(a,uint32(f))=uint8(Y)
Z=int32(*(*uint16)(unsafe.Add(a,_consts[42])))
*_u16(a,uint32(f)+1)=uint16(Z)
aH= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(f)+4)=aH
aa= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(f)+12)=aa
aI= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(f)+16)=aI
*_i64(a,uint32(h)+8)=C
*_i64(a,uint32(h))=C
ab=Fn37733(m,26781864,h)
a=m.M
aJ=int64(*_i32(a,uint32(h)+8))
aK= *_i64(a,uint32(h))
aL= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(f)+32)=aL
aM= *(*int64)(unsafe.Add(a,_consts[47]))
*_i64(a,uint32(f)+40)=aM
aN= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(f)+48)=aN
aO= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(f)+24)=aJ+aK*1000000000-aO
m.G0=h+s
ac= *_i32(a,uint32(b)+184)
aP=Fn9959(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *(*int32)(unsafe.Add(a,_consts[50]))
t= *_i32(a,uint32(ae+8))
Fn9835(m,b+232,K)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c= *_i32(a,uint32(b)+240)
if c==0{goto d
}
ag=int32(*_u8(a,uint32(c)+4))
if ag&64!=0{goto d
}
ah= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ah+1
d:d= *_i32(a,uint32(b)+232)
if d==0{goto e
}
ai=int32(*_u8(a,uint32(d)+4))
if ai&64!=0{goto e
}
aj= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aj+1
e:i= *(*int32)(unsafe.Add(a,_consts[51]))
if i!=0{goto i
}
j:if c==0{goto b
}
w= *_i32(a,uint32(c)+4)
if w&64!=0{goto b
}
at= *_i32(a,uint32(c))
x=at-1
*_i32(a,uint32(c))=x
if x!=0{goto b
}
if w&128!=0{goto k
}
Fn11415(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:if d==0{goto c
}
y= *_i32(a,uint32(d)+4)
if y&64!=0{goto c
}
av= *_i32(a,uint32(d))
z=av-1
*_i32(a,uint32(d))=z
if z!=0{goto c
}
if y&128!=0{goto l
}
Fn11415(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:Fn9833(m,b+232)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
A=V
m:m.G0=b+256
return A
g:base.Wasm_trap_unreachable()
for{}
h:H= *(*int32)(unsafe.Add(a,_consts[39]))
I=m.T0[H].(func(*base.Module)int32)(m)
a=m.M
J=m.ExcPending
if J==0{A=I
goto m
}
a:return 0
i:if k!=0{goto n
}
j=float64(0)
o:u=ac-R
l=base.I64_extend_i32_u(u)
n=base.I64_extend_i32_s(k)
o=base.I64_extend_i32_u(t)
p=base.F64_div(base.F64_convert_i64_s(aP-aG),float64(1e+06))
q=base.F64_mul(base.F64_div(base.F64_convert_i32_u(u),float64(10000)),float64(100))
if c==0{goto p
}
if d==0{goto q
}
v=20
*_i32(a,uint32(b+164))=c+v
*_i32(a,uint32(b+160))=d+v
*_f64(a,uint32(b+152))=j
*_i64(a,uint32(b+144))=o
*_i64(a,uint32(b+136))=n
*_f64(a,uint32(b+128))=p
*_f64(a,uint32(b)+120)=q
*_i64(a,uint32(b)+112)=l
ao=Fn37939(m,i,9733630,b+112)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f:aq= *(*int32)(unsafe.Add(a,_consts[51]))
ar=Fn37926(m,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto j
n:j=base.F64_mul(base.F64_promote_f32(base.F32_sub(float32(1),base.F32_div(base.F32_convert_i32_u(t),base.F32_convert_i32_s(k)))),float64(100))
goto o
p: *_f64(a,uint32(b+40))=j
*_i64(a,uint32(b+32))=o
*_i64(a,uint32(b+24))=n
*_f64(a,uint32(b+16))=p
*_f64(a,uint32(b)+8)=q
*_i64(a,uint32(b))=l
ak=Fn37939(m,i,9823026,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto f
q: *_i32(a,uint32(b+96))=c+20
*_f64(a,uint32(b+88))=j
*_i64(a,uint32(b+80))=o
*_i64(a,uint32(b+72))=n
*_f64(a,uint32(b- -64))=p
*_f64(a,uint32(b)+56)=q
*_i64(a,uint32(b)+48)=l
am=Fn37939(m,i,9733943,b+48)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto f
k:Fn38023(m,c)
a=m.M
goto b
l:Fn38023(m,d)
a=m.M
goto c
}
func Fn10630(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,Y,Z,b,w,aa,ab,c,ac,n,o,g,ad,ae,af,x int32
var ag,y,z,ah,A,B,p,q,ai,r,h,aj,ak,al,C,am int32
var D,E,an,F,G,s,t,ao,u,ap,aq,H,ar,i,I,J int32
var K,as,v,at,au,L,av,j,N,O,P,aw,k,ax,ay,l int32
var az,Q,R,S,aA,aB,d,aC,aD,T,aE,aF,aG,U,V,aH int32
var aI,aJ,aK,aL,e,aM,aN,aO,aP,aQ,aR,aS,W,aT,aU,aV int32
var f int32
var aW,aX,aY,aZ,a0 int64
_,_,_,_,_=aa,ae,ak,ap,at
X=m.G0
Y=m.G4
if X-Y<65536{goto j
}
Z=m.G0
b=Z-32
m.G0=b
*_i64(a,uint32(b)+24)=0
if l1&1!=0{goto k
}
if l1&2!=0{v=10
goto d
}
if l1&4!=0{u=9
goto e
}
l:l=Fn10631(m,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if l!=0{goto m
}
Q=9844351
n: *_i32(a,uint32(b))=Q
R= *_i32(a,uint32(b)+24)
if R!=0{goto o
}
S=9844351
p: *_i32(a,uint32(b)+4)=S
aA=Fn13850(m,b+20,0,8612327,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d= *_i32(a,uint32(b)+24)
if d!=0{goto q
}
r: *_i32(a,uint32(b)+28)=0
if l!=0{goto s
}
t:U= *_i32(a,uint32(b)+20)
if U==0{goto u
}
aK= *_i32(a,uint32(l0)+864)
aL= *_i32(a,uint32(aK)+12)
e=m.T0[aL].(func(*base.Module,int32,int32,int32)int32)(m,l0,U,aA)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN= *_i32(a,uint32(b)+20)
Fn11415(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if l1&6==0{f=e
goto b
}
if e==0{f=e
goto b
}
aP= *_i32(a,uint32(l0)+864)
aQ= *_i32(a,uint32(aP)+68)
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=1064{f=e
goto b
}
W= *_i32(a,uint32(l0)+136)
aT= *_i32(a,uint32(W)+556)
aU= *_i32(a,uint32(aT)+4)
m.T0[aU].(func(*base.Module,int32,int32,int32,int32))(m,W,2054,9431854,9050995)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
f=e
b:m.G0=b+32
return f
j:base.Wasm_trap_unreachable()
for{}
c:ax= *_i32(a,uint32(k)+16)
ay=0
*_u8(a,uint32(k+ax)+20)=uint8(ay)
goto l
f: *_i32(a,uint32(j)+16)=N
P=j+O
aw=int32(*(*uint16)(unsafe.Add(a,_consts[55])))
*_u16(a,uint32(P)+28)=uint16(aw)
a0= *(*int64)(unsafe.Add(a,_consts[56]))
*_i64(a,uint32(P)+20)=a0
k=j
goto c
d:at=Fn13743(m,b+24,v,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
L= *_i32(a,uint32(b)+24)
av= *_i32(a,uint32(L)+16)
j=L
N=v
O=av
goto f
g: *_i32(a,uint32(i)+16)=J
K=i+I
as=int32(*(*uint8)(unsafe.Add(a,_consts[57])))
*_u8(a,uint32(K)+28)=uint8(as)
aZ= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(K)+20)=aZ
k=i
goto c
e:ap=Fn13743(m,b+24,u,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
H= *_i32(a,uint32(b)+24)
ar= *_i32(a,uint32(H)+16)
i=H
I=ar
J=u
goto g
h:t=s+9
ao= *_i32(a,uint32(b)+28)
if uint32(t)<uint32(ao){i=G
I=s
J=t
goto g
}
u=t
goto e
v:h=r+2
aj= *_i32(a,uint32(b)+28)
if uint32(aj)<=uint32(h){goto w
}
D=c
E=r
x:an=8236
*_u16(a,uint32(E+D)+20)=uint16(an)
F= *_i32(a,uint32(b)+24)
*_i32(a,uint32(F)+16)=h
G=F
s=h
goto h
k:w=24
aa=Fn13743(m,b+w,w,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c= *_i32(a,uint32(b)+24)
ac= *_i32(a,uint32(c)+16)
*_i32(a,uint32(c)+16)=24
n=c+ac
aW= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(n)+20)=aW
aX= *(*int64)(unsafe.Add(a,_consts[53]))
*_i64(a,uint32(n)+28)=aX
aY= *(*int64)(unsafe.Add(a,_consts[54]))
*_i64(a,uint32(n)+36)=aY
if l1&2!=0{goto y
}
if l1&4==0{k=c
goto c
}
r= *_i32(a,uint32(c)+16)
if r!=0{goto v
}
G=c
s=0
goto h
a:return 0
y:o= *_i32(a,uint32(c)+16)
if o!=0{goto z
}
B=c
p=0
A:q=p+10
ai= *_i32(a,uint32(b)+28)
if uint32(q)<uint32(ai){j=B
N=q
O=p
goto f
}
v=q
goto d
z:g=o+2
ad= *_i32(a,uint32(b)+28)
if uint32(ad)<=uint32(g){goto B
}
y=c
z=o
C:ah=8236
*_u16(a,uint32(y+z)+20)=uint16(ah)
A= *_i32(a,uint32(b)+24)
*_i32(a,uint32(A)+16)=g
B=A
p=g
goto A
B:ae=Fn13743(m,b+24,g,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
x= *_i32(a,uint32(b)+24)
ag= *_i32(a,uint32(x)+16)
y=x
z=ag
goto C
w:ak=Fn13743(m,b+24,h,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
C= *_i32(a,uint32(b)+24)
am= *_i32(a,uint32(C)+16)
D=C
E=am
goto x
m:Q=l
goto n
o:S=R+20
goto p
q:aC=int32(*_u8(a,uint32(d)+4))
if aC&64!=0{goto i
}
aD= *_i32(a,uint32(d))
T=aD-1
*_i32(a,uint32(d))=T
if T!=0{goto i
}
Fn11415(m,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i: *_i32(a,uint32(b)+24)=0
goto r
s:aF= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[aF].(func(*base.Module,int32))(m,l)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto t
u:V= *_i32(a,uint32(l0)+136)
aH= *_i32(a,uint32(V)+556)
aI= *_i32(a,uint32(aH)+4)
m.T0[aI].(func(*base.Module,int32,int32,int32,int32))(m,V,2008,9431854,8402354)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
f=1
goto b
}
func Fn10723(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,T,U,V,b,c,f,u,j,v,W,X,Y,w,Z,aa int32
var ab,x,ac,ad,ae,af,ag,ah,k,ai,aj,y,ak,al,am,an int32
var g,l,z,A,B,e,C,ao,h,ap,aq,ar,n,o,D,E int32
var F,p,G,as,H,I,i,q,J,at,au,K,av,aw,ax,ay int32
var L,az,aA,aB,N,aC,aD,aE,aF,aG,aH,aI,O,aJ,aK,aL int32
var P,aM,aN,aO,aP,r,Q,s,R,aQ,aR,aS,aT,aU,S,aV int32
var aW,aX,d int32
var aY int64
_,_=ag,at
t=0
T=m.G0
U=m.G4
if T-U<65536{goto e
}
V=m.G0
b=V-48
m.G0=b
if l0!=0{goto f
}
g:d=1
b:m.G0=b+48
return d
e:base.Wasm_trap_unreachable()
for{}
h:f= *_i32(a,uint32(c))
u=0
*_i32(a,uint32(b)+44)=u
j=1
if f==u{d=j
goto b
}
v= *_i32(a,uint32(c)+52)
W= *_i32(a,uint32(v)+24)
X= *_i32(a,uint32(W)+4)
m.T0[X].(func(*base.Module,int32))(m,v)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
w= *_i32(a,uint32(f)+88)
Z= *_i32(a,uint32(w)+24)
aa= *_i32(a,uint32(Z)+4)
m.T0[aa].(func(*base.Module,int32))(m,w)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
x= *_i32(a,uint32(c)+24)
ac= *_i32(a,uint32(c)+28)
if ac!=0{goto i
}
if x!=0{goto c
}
j:y= *_i32(a,uint32(c)+88)
ak= *(*int32)(unsafe.Add(a,_consts[60]))
al= *_i32(a,uint32(y)+556)
am= *_i32(a,uint32(al)+4)
m.T0[am].(func(*base.Module,int32,int32,int32,int32))(m,y,2014,9431854,ak)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=j
goto b
f:c= *_i32(a,uint32(l0))
if c!=0{goto h
}
goto g
a:return 0
c:g= *_i32(a,uint32(c)+36)
if g==0{goto d
}
l= *_i32(a,uint32(c)+44)
if l==0{goto k
}
z=g&3
A=0
if 4<=uint32(g){goto l
}
D=A
E=t
m:F=D
p=E*24+l+8
G=z
n:as=int32(*_u8(a,uint32(p)))
H=F+base.B2i32(as==0)
I=G-1
if I!=0{F=H
p=p+24
G=I
goto n
}
i=H
o:if i==0{goto d
}
*_i32(a,uint32(b)+16)=i
q=1
if i==q{goto p
}
J=8635180
q: *_i32(a,uint32(b)+20)=J
at=Fn13850(m,b+28,0,8491202,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
K= *_i32(a,uint32(c)+88)
av= *_i32(a,uint32(b)+28)
aw= *_i32(a,uint32(K)+556)
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32,int32,int32,int32))(m,K,2031,9431854,av)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
L= *_i32(a,uint32(b)+28)
if L==0{d=q
goto b
}
Fn11415(m,L)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
d=q
goto b
i:if x==0{goto j
}
ad= *_i32(a,uint32(c)+32)
if ad==0{goto c
}
ae= *_i32(a,uint32(l0)+4)
af= *_i32(a,uint32(ae)+160)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
k= *_i32(a,uint32(c)+28)
if k!=0{goto r
}
s: *_i32(a,uint32(c)+24)=1
goto c
r:ai= *_i32(a,uint32(k)+104)
m.T0[ai].(func(*base.Module,int32))(m,k)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto s
k:S= *_i32(a,uint32(c)+88)
aV= *_i32(a,uint32(S)+556)
aW= *_i32(a,uint32(aV)+4)
m.T0[aW].(func(*base.Module,int32,int32,int32,int32))(m,S,2031,9431854,8491070)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
d=j
goto b
d:aA= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(aA)+148)
N=m.T0[aB].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+44,b+40,b+39)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if N==0{goto t
}
O= *_i32(a,uint32(c)+88)
aJ= *_i32(a,uint32(O)+556)
aK= *_i32(a,uint32(aJ)+4)
m.T0[aK].(func(*base.Module,int32,int32,int32,int32))(m,O,2000,9431854,9480775)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
P=N
u:aM=int32(*_u8(a,uint32(b)+39))
if aM==1{goto v
}
w:if P==1{goto x
}
aU= *_i32(a,uint32(c)+708)
*_i32(a,uint32(c)+708)=aU+1
d=0
goto b
l:B=A
e=l+80
C=t
y:ao=int32(*_u8(a,uint32(e)))
h=0
ap=int32(*_u8(a,uint32(e-24)))
aq=int32(*_u8(a,uint32(e-48)))
ar=int32(*_u8(a,uint32(e-72)))
n=base.B2i32(ao==h)+(base.B2i32(ap==h)+(base.B2i32(aq==h)+(B+base.B2i32(ar==h))))
o=C+4
if g&-4!=o{B=n
e=e+96
C=o
goto y
}
if z==0{i=n
goto o
}
D=n
E=o
goto m
p:J=9844351
goto q
t:aD= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+28)=aD
aE= *_i32(a,uint32(b)+40)
*_i32(a,uint32(b)+32)=aE
aF= *_i32(a,uint32(f)+860)
aG= *_i32(a,uint32(aF)+48)
aY= *_i64(a,uint32(b)+28)
*_i64(a,uint32(b)+8)=aY
aH=m.T0[aG].(func(*base.Module,int32,int32)int32)(m,f,b+8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
P=aH
goto u
v:aN= *_i32(a,uint32(b)+44)
aO= *(*int32)(unsafe.Add(a,_consts[59]))
m.T0[aO].(func(*base.Module,int32))(m,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto w
x:r= *_i32(a,uint32(c)+88)
Q= *_i32(a,uint32(r)+556)
s= *_i32(a,uint32(f)+136)
R= *_i32(a,uint32(s)+520)
if R!=0{goto z
}
aS= *_i32(a,uint32(Q))
m.T0[aS].(func(*base.Module,int32))(m,r)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
d=1
goto b
z:aQ= *_i32(a,uint32(Q)+4)
m.T0[aQ].(func(*base.Module,int32,int32,int32,int32))(m,r,R,s+513,s)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=1
goto b
}
func Fn11236(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ax,d,Q,l,b,p,q,R,g,ay,az,aA,aB,S,aC,n int32
var aD,r,aE,aF,T,U,V,s,W,X,aG,aH,aI,aJ,f,Y int32
var Z,aa,B,h,C,i,D,aK,aL,E,ab,ac,ad,t,u,aM int32
var aN,aO,ae,af,ag,F,j,G,k,H,aP,aQ,I,ah,ai,aj int32
var v,w,aR,aS,aT,ak,al,am,aU,an,x,aV,ao,e,aW,aX int32
var o,J,aY,ap,K,aq,y,z,ar,aZ,a0,as,L,at,N,A int32
var a1,au,a2,a3,a4,a5,a6,O,a7,P,a8,av,c int32
var aw,a9 int64
ax=m.G0
d=ax-96
m.G0=d
Q= *(*int32)(unsafe.Add(a,_consts[61]))
if l1!=0{goto l
}
m:if l2&2==0{goto n
}
if l2&64!=0{goto o
}
av=27830676
p:c=av
a:m.G0=d+96
return c
l: *_i32(a,uint32(l1))=l0
goto m
n:if Q!=0{goto q
}
l=28087856
r:b=0
s:p=l0+b
q=int32(*_u8(a,uint32(p)))
if base.B2i32(uint32(q-48)<10)|base.B2i32(uint32(q|32-97)<26)==0{goto t
}
u:b=b+1
goto s
q:l=Q
goto r
v:g=0
if q!=58{e=g
goto c
}
if uint32(b)<2{e=g
goto c
}
ay=int32(*_u8(a,uint32(p+1)))
if ay==47{goto w
}
x:if b!=4{e=g
goto c
}
aA= *_i32(a,uint32(l0))
aB=int32(*_u8(a,uint32(l0+4)))
if aA^1635017060|(aB^58)==0{goto h
}
e=g
c:if l2&64!=0{c=0
goto a
}
aW= *(*int32)(unsafe.Add(a,_consts[61]))
if aW==0{goto y
}
if e!=0{c=e
goto a
}
aX= *(*int32)(unsafe.Add(a,_consts[62]))
o= *_i32(a,uint32(aX))
J= *_i32(a,uint32(l)+16)
aY= *_i32(a,uint32(l)+12)
aw= *_i64(a,uint32(o)+8)
ap= *_i32(a,uint32(J+(aY|base.I32_wrap_i64(aw))<<2))
if ap== -1{goto z
}
K=ap+J
aq= *_i32(a,uint32(K)+24)
if aq==o{N=K
goto i
}
y=K
z=aq
A:a9= *_i64(a,uint32(y)+16)
if a9!=aw{goto d
}
if z==0{goto d
}
ar= *_i32(a,uint32(z)+16)
aZ= *_i32(a,uint32(o)+16)
if ar!=aZ{goto d
}
a0=Fn37983(m,z+20,o+20,ar)
a=m.M
if a0==0{N=y
goto i
}
d:as= *_i32(a,uint32(y)+12)
if as== -1{goto B
}
L=as+J
at= *_i32(a,uint32(L)+24)
if at!=o{y=L
z=at
goto A
}
N=L
i:A=N
j:if A!=0{goto C
}
au=0
Fn11192(m,27830676,au,l2,2,1,15,8729775,au)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
c=0
goto a
k:goto v
t:R=q-43
if 3<uint32(R){goto k
}
if R==1{goto k
}
goto u
D:if l2&8192!=0{c=f
goto a
}
a3= *_i32(a,uint32(f)+8)
if a3==0{c=f
goto a
}
a4=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
if a4==1{goto E
}
P=0
if l2&8==P{c=P
goto a
}
*_i32(a,uint32(d)+52)=l0
*_i32(a,uint32(d)+48)=b
Fn10898(m,0,2,9427822,d+48)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
c=P
goto a
h:S=Fn13251(m,l,l0,b)
a=m.M
if S!=0{goto F
}
n=Fn11472(m,l0,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if b!=0{goto G
}
H:U=Fn13251(m,l,n,b)
a=m.M
if U==0{goto I
}
aI= *_i32(a,uint32(U))
Fn11415(m,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
f=aI
J:Y=8947381
if b==0{goto K
}
Z=int32(*_u8(a,uint32(l0)))
if Z!=0{goto L
}
ad=Y
M:t=ad
u=0
e:aM=Fn37838(m,u)
a=m.M
aN=int32(*_u8(a,uint32(t)))
aO=Fn37838(m,aN)
a=m.M
ae=aM-aO
N:if ae!=0{goto D
}
af=9436976
ag=int32(*_u8(a,uint32(l0)))
if ag!=0{goto O
}
aj=af
P:v=aj
w=0
f:aR=Fn37838(m,w)
a=m.M
aS=int32(*_u8(a,uint32(v)))
aT=Fn37838(m,aS)
a=m.M
ak=aR-aT
if ak==0{goto g
}
al=int32(*_u8(a,uint32(p+3)))
if al==0{goto g
}
if al==47{goto g
}
*_i32(a,uint32(d)+16)=l0
am=0
Fn11192(m,27830676,am,l2,2,1,44,8634144,d+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
c=am
goto a
Q:if l0==0{e=g
goto c
}
goto h
w:az=int32(*_u8(a,uint32(p+2)))
if az==47{goto Q
}
goto x
F:aC= *_i32(a,uint32(S))
f=aC
goto J
b:return 0
G:r=n
R:aE=int32(*_u8(a,uint32(r)))
aF=int32(*_u8(a,uint32(aE)+uint32(_consts[64])))
*_u8(a,uint32(r))=uint8(aF)
T=r+1
if uint32(T)<uint32(n+b){r=T
goto R
}
goto H
I:V=31
if uint32(V)<=uint32(b){goto S
}
s=b
T:if s!=0{goto U
}
V:W=d- -64
X=0
*_u8(a,uint32(W+s))=uint8(X)
*_i32(a,uint32(d))=W
Fn10898(m,X,2,9335027,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
Fn11415(m,n)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
e=g
goto c
S:s=V
goto T
U:base.MemoryCopy(m,d- -64,l0,s)
goto V
K:ae=0
goto N
L:aa=1
B=l0+aa
h=Y
C=b-aa
i=Z
W:D=int32(*_u8(a,uint32(h)))
if D==0{t=h
u=i
goto e
}
if C==0{t=h
u=i
goto e
}
if i!=D{goto X
}
Y:E=1
ab=h+E
ac=int32(*_u8(a,uint32(B)))
if ac!=0{B=B+E
h=ab
C=C-E
i=ac
goto W
}
ad=ab
goto M
X:aK=Fn37838(m,i)
a=m.M
aL=Fn37838(m,D)
a=m.M
if aK!=aL{t=h
u=i
goto e
}
goto Y
g:if l1!=0{goto Z
}
aa:e=f
goto c
O:F=l0+1
j=af
G=16
k=ag
ab:H=int32(*_u8(a,uint32(j)))
if H==0{v=j
w=k
goto f
}
if G==0{v=j
w=k
goto f
}
if k!=H{goto ac
}
ad:I=1
ah=j+I
ai=int32(*_u8(a,uint32(F)))
if ai!=0{F=F+I
j=ah
G=G-I
k=ai
goto ab
}
aj=ah
goto P
ac:aP=Fn37838(m,k)
a=m.M
aQ=Fn37838(m,H)
a=m.M
if aP!=aQ{v=j
w=k
goto f
}
goto ad
Z:if ak!=0{goto ae
}
an=12
af:x=l0+an+b+1
ag: *_i32(a,uint32(l1))=x
aV=int32(*_u8(a,uint32(x)))
ao=x+1
if aV==47{x=ao
goto ag
}
*_i32(a,uint32(l1))=ao-2
goto aa
ae:an=1
goto af
y:c=27830676
goto a
z:A=0
goto j
B:A=0
goto j
C:a1= *_i32(a,uint32(A))
c=a1
goto a
E:a5=int32(*(*uint8)(unsafe.Add(a,_consts[65])))
if(a5|int32(uint32(l2)>>7))&1==0{c=f
goto a
}
a6=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if a6&1!=0{c=f
goto a
}
O=0
if l2&8==O{c=O
goto a
}
*_i32(a,uint32(d)+36)=l0
*_i32(a,uint32(d)+32)=b
Fn10898(m,0,2,9428034,d+32)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
c=O
goto a
o:av=0
goto p
}
func Fn11336(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,B,C,i,T,U,D,V,E,r,F,e,j,s int32
var k,G,H,t,W,d,I,l,J,X,u,n,h,Y,b,Z int32
var f,aa,K,v,o,L,N,g,O,ab,c,w,p,P,q,Q int32
var x,ac int32
var R,S int64
y=m.G0
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1))
B=(A<<2+4)& -8
C=int32(uint32(A+63)>>3)&536870904
i=B+C
if 32769<=uint32(i){goto g
}
E=y-(i+15)&-16
m.G0=E
r=C
F=B
e=E
j=z
h:s=F+e
if r!=0{goto i
}
j:k=base.I32_div_s(l2-j,int32(56))
G=s+int32(uint32(k)>>3)&536870904
R= *_i64(a,uint32(G))
if base.I32_wrap_i64(int64(uint64(R)>>(uint(base.I64_extend_i32_u(k))%64)))&1==0{goto k
}
l:if 32769<=uint32(i){goto m
}
c:m.G0=y
return
g:T=Fn11462(m,i)
a=m.M
U=m.ExcPending
if U==0{D= *_i32(a,uint32(l1))
V= *_i32(a,uint32(l1)+8)
r=int32(uint32(D+63)>>3)&536870904
F=(D<<2+4)& -8
e=T
j=V
goto h
}
n:return
i:base.MemoryFill(m,s,int32(0),r)
goto j
k: *_i32(a,uint32(e))=k
*_i64(a,uint32(G))=int64(1)<<(uint(base.I64_extend_i32_u(k&63))%64)|R
H=1
o:t=H-1
W= *_i32(a,uint32(e+t<<2))
d=j+W*56
I= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=I| -2147483648
l= *_i32(a,uint32(d)+16)
if l!=0{goto p
}
*_i32(a,uint32(d)+4)=I| -2147483640
x=t
q:if x!=0{H=x
goto o
}
goto l
p:J= *_i32(a,uint32(d)+12)
X= *_i32(a,uint32(d))
u=X
n=0
h=t
r:Y= *_i32(a,uint32(u))
b=z+Y*56
if J!=0{goto s
}
ab= *_i32(a,uint32(b)+4)
c=ab|2
a: *_i32(a,uint32(b)+4)=c
w=c
d:if w<0{q=h
goto e
}
p=base.I32_div_s(b-j,int32(56))
P=s+int32(uint32(p)>>3)&536870904
S= *_i64(a,uint32(P))
if base.I32_wrap_i64(int64(uint64(S)>>(uint(base.I64_extend_i32_u(p))%64)))&1!=0{q=h
goto e
}
*_i32(a,uint32(e+h<<2))=p
*_i64(a,uint32(P))=S|int64(1)<<(uint(base.I64_extend_i32_u(p&63))%64)
q=h+1
e:Q=n+1
if uint32(Q)<uint32(l){u=u+4
n=Q
h=q
goto r
}
x=q
goto q
s:Z= *_i32(a,uint32(d)+8)
f=int32(*_u8(a,uint32(l0+J*28+Z*28-4)))
if f==195{goto t
}
if uint32((f+69)&255)<=1{goto u
}
if l==1{goto v
}
O= *_i32(a,uint32(b)+4)
if n==0{c=O|4
goto a
}
c=O|2
goto a
t:aa= *_i32(a,uint32(b)+4)
c=aa|4
goto a
u:K= *_i32(a,uint32(b)+4)
if n==l-1{c=K|6
goto a
}
c=K|4
goto a
v:v= *_i32(a,uint32(b)+4)
if f==42{c=v|4
goto a
}
o=v|2
*_i32(a,uint32(b)+4)=o
L= *_i32(a,uint32(l1)+20)
if L&1073741824==0{g=o
goto b
}
switch f-130{case 0,1,9,30,36:goto f
case 2,3,4,5,6,7,8,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,31,32,33,34,35:g=o
goto b
default:}
switch f-60{case 0,13:goto f
default:g=o
}
b:if 1<uint32((f-63)&255){w=g
goto d
}
if L&16777216==0{w=g
goto d
}
c=g|4096
goto a
f:N=v|18
*_i32(a,uint32(b)+4)=N
g=N
goto b
m:Fn11415(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto n
}
goto c
goto c
}
func Fn11646(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,c,b,d,Y,Z,aa,ab,ac,z,A,j,ad,B,C,e int32
var ae,o,D,E,h,af,F,ag,p,k,ah,G,ai,l,H,aj int32
var q,r,i,I,s,J,K,L,t,ak,N,O,P,al,f,Q int32
var am,g,an,ao,u,ap,R,aq,S,ar,as,at,au,av,T,aw int32
var ax,ay,az,aA,v,U,aB,w int32
var V,x,W,y,n,aC int64
_,_=as,av
X=m.G0
c=X-112
m.G0=c
b= *_i32(a,uint32(l1)+12)
if b==0{w= -1
goto g
}
d= *_i32(a,uint32(b)+16)
switch d-4{case 0:goto j
case 1:goto k
default:}
if 1<uint32(d){goto e
}
ac=int32(*_u8(a,uint32(b)+20))
l=ac
h:H=base.I32_extend8_s(l)
if 57<H{goto c
}
if H<=47{goto l
}
m:q=b+20
r=c+8
i=0
I=int32(*_u8(a,uint32(q)))
s=base.B2i32(I==45)
J=q+s
V=int64(*_i8(a,uint32(J)))
if base.B2i32(1<uint32(d))&base.B2i32(V==48)!=0{f=i
goto d
}
if 19<d-s{f=i
goto d
}
x=V-48
*_i64(a,uint32(r))=x
if I==45{goto n
}
K=1
o:if d!=K{goto p
}
n=x
q:al=int32(*_u8(a,uint32(q)))
if al==45{goto r
}
if n<0{f=i
goto d
}
s:f=1
d:if f==0{goto c
}
*_i32(a,uint32(l0)+8)=4
aC= *_i64(a,uint32(c)+8)
*_i64(a,uint32(l0))=aC
b:w=0
g:m.G0=c+112
return w
c:Q=b+20
am=Fn37997(m,Q)
a=m.M
g=Fn13786(m,9605177,6,Q,am,9360477,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[1]))
u=Fn13479(m,g,c+108,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
R= *_i32(a,uint32(g)+4)
if R&64!=0{goto f
}
aq= *_i32(a,uint32(g))
S=aq-1
*_i32(a,uint32(g))=S
if S!=0{goto f
}
if R&128!=0{goto t
}
Fn11415(m,g)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f:if u==0{w= -1
goto g
}
as=28088896
at= *(*int32)(unsafe.Add(a,_consts[67]))
au= *_i32(a,uint32(c)+108)
*(*int32)(unsafe.Add(a,_consts[67]))=au
av=28088664
T= *(*int32)(unsafe.Add(a,_consts[68]))
*(*int32)(unsafe.Add(a,_consts[68]))=T|320
Fn11817(m,c+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn11852(m,l0,u+12,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[68]))=T
*(*int32)(unsafe.Add(a,_consts[67]))=at
Fn11818(m,c+16)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn11670(m,u)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(c)+108)
v=aA
u:U= *_i32(a,uint32(v)+8)
Fn11415(m,v)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if U!=0{v=U
goto u
}
goto b
e:z=b+20
A=int32(*_u8(a,uint32(b)+20))
j=base.I32_extend8_s(A)
switch A-34{case 0,5:goto v
default:}
w:if d!=2{l=j
goto h
}
ai=int32(*_u16(a,uint32(z)))
if ai!=23899{l=j
goto h
}
*_i32(a,uint32(l0)+8)=7
*_i32(a,uint32(l0))=23707240
goto b
k:aa= *_i32(a,uint32(b)+20)
ab=int32(*_u8(a,uint32(b+24)))
if aa^1936482662|(ab^101)!=0{goto e
}
*_i32(a,uint32(l0)+8)=2
goto b
j:Y= *_i32(a,uint32(b)+20)
if Y==1819047278{goto x
}
Z= *_i32(a,uint32(b)+20)
if Z!=1702195828{goto e
}
*_i32(a,uint32(l0)+8)=3
goto b
x: *_i32(a,uint32(l0)+8)=1
goto b
v:ad=int32(*_u8(a,uint32(d+z-1)))
if ad!=j&255{goto w
}
B=b+21
C=0
e=d-2
if e!=0{goto y
}
ae= *(*int32)(unsafe.Add(a,_consts[1]))
k=ae
z:if k==0{goto c
}
*_i32(a,uint32(l0))=k
ah= *_i32(a,uint32(k)+4)
if ah&64!=0{goto A
}
G=262
B: *_i32(a,uint32(l0)+8)=G
goto b
y:o=0
C:D=int32(*_u8(a,uint32(o+B)))
if D==92{p=C
goto i
}
if j&255==D{p=C
goto i
}
E=o+1
if e!=E{o=E
goto C
}
h=Fn11462(m,(e+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(h)+16)=e
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
F=h+20
if e!=0{goto D
}
E:ag=0
*_u8(a,uint32(e+F))=uint8(ag)
p=h
i:k=p
goto z
a:return 0
D:base.MemoryCopy(m,F,B,e)
goto E
A:G=6
goto B
l:if l&255!=45{goto c
}
aj=int32(*_u8(a,uint32(b)+21))
if uint32((aj-58)&255)<246{goto c
}
goto m
n:K=2
goto o
p:L=s^ -1+d
W=x
t=J+1
F:ak=int32(*_u8(a,uint32(t)))
N=ak-48
if 9<uint32(N&255){f=i
goto d
}
y=W*10+base.I64_extend_i32_u(N)&255
*_i64(a,uint32(r))=y
O=1
P=L-O
if P!=0{L=P
W=y
t=t+O
goto F
}
n=y
goto q
r:if n-1<0{f=i
goto d
}
*_i64(a,uint32(r))=0-n
goto s
t:Fn38023(m,g)
a=m.M
goto f
}
func Fn11669(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,U,V,W,c,b,d,X,Y,r,Z,x,aa,ab,y,ac int32
var ad,ae,h,af,ag,z,ah,A,ai,aj,i,ak,B,C,j,k int32
var D,E,F,G,al,am,an,ao,s,t,H,ap,aq,ar,e,as int32
var u,at,I,l,au,av,aw,ax,ay,f,az,aA,J,g,aB,aC int32
var K,L,aD,aE,aF,aG,N,O,P,Q,n,o,R,S,aH,aI int32
var aJ,v,T,p,q,aK int32
w=0
U=m.G0
V=m.G4
if U-V<65536{goto d
}
W=m.G0
m.G0=W-32
c=l0
b=l1
e:d=int32(*_u16(a,uint32(c)))
switch d+ -64{case 0:goto f
case 1:goto g
default:}
if d&128!=0{goto h
}
if d!=3{goto i
}
aw=3
*_u16(a,uint32(b))=uint16(aw)
ax=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(b)+2)=uint16(ax)
ay= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=ay
f= *_i32(a,uint32(c)+8)
if f!=0{goto j
}
J=w
k: *_i32(a,uint32(b)+8)=J
g= *_i32(a,uint32(c)+12)
if g!=0{goto l
}
K=0
m:L=b+24
*_i32(a,uint32(b)+16)=L
*_i32(a,uint32(b)+12)=K
aD= *_i32(a,uint32(c)+20)
*_i32(a,uint32(b)+20)=aD
aE= *_i32(a,uint32(c)+16)
c=aE
b=L
goto e
d:base.Wasm_trap_unreachable()
for{}
a:aK=m.G0
m.G0=aK+32
return q
b:q=p
goto a
n: *_u16(a,uint32(b))=uint16(d)
aF=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(b)+2)=uint16(aF)
aG= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=aG
N=8
O=int32(uint32(d)>>(uint(N)%32))
P=O<<2
Q=b+P+N
if O==0{p=Q
goto b
}
n=0
o=Q
o:R=n+b
S=n+(c+8)
aH= *_i32(a,uint32(S))
if aH!=0{goto p
}
*_i32(a,uint32(R+8))=0
v=o
q:T=n+4
if P!=T{n=T
o=v
goto o
}
p=v
goto b
g:ad=65
*_u16(a,uint32(b))=uint16(ad)
ae=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(b)+2)=uint16(ae)
h= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=h
af=int32(*_u8(a,uint32(h)+4))
if af&64!=0{goto r
}
ag= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ag+1
z=262
s: *_i32(a,uint32(b)+16)=z
ah=int32(*_u16(a,uint32(c)))
if ah&65534==64{goto t
}
A=4
u:ai= *_i32(a,uint32(c+A))
*_i32(a,uint32(b)+20)=ai
q=b+24
goto a
f:X=64
*_u16(a,uint32(b))=uint16(X)
Y=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(b)+2)=uint16(Y)
r= *_i32(a,uint32(c)+8)
Z= *_i32(a,uint32(c)+12)
x= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+16)=x
*_i32(a,uint32(b)+12)=Z
*_i32(a,uint32(b)+8)=r
if x&65280!=0{goto v
}
w:ab=int32(*_u16(a,uint32(c)))
if ab&65534==64{goto x
}
y=4
y:ac= *_i32(a,uint32(c+y))
*_i32(a,uint32(b)+20)=ac
q=b+24
goto a
v:aa= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aa+1
goto w
x:y=20
goto y
r:z=6
goto s
t:A=20
goto u
h: *_u16(a,uint32(b))=uint16(d)
aj=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(b)+2)=uint16(aj)
i= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=i
ak= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=ak
B=12
C=b+i<<2+B
if i==0{p=C
goto b
}
j=B
k=C
D=w
E=i
z:F=b+j
G=c+j
al= *_i32(a,uint32(G))
if al!=0{goto A
}
*_i32(a,uint32(F))=0
s=k
t=E
B:H=D+1
if uint32(H)<uint32(t){j=j+4
k=s
D=H
E=t
goto z
}
p=s
goto b
A: *_i32(a,uint32(F))=k
am= *_i32(a,uint32(G))
an=Fn11669(m,am,k)
a=m.M
ao= *_i32(a,uint32(c)+8)
s=an
t=ao
goto B
i:if d!=66{goto n
}
ap=66
*_u16(a,uint32(b))=uint16(ap)
aq=int32(*_u16(a,uint32(c)+2))
*_u16(a,uint32(b)+2)=uint16(aq)
ar= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+4)=ar
e= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+8)=e
as=int32(*_u8(a,uint32(e)))
if as==2{goto C
}
D:l= *_i32(a,uint32(e)+8)
if l==0{goto c
}
au=int32(*_u8(a,uint32(l)+4))
if au&64!=0{goto c
}
av= *_i32(a,uint32(l))
*_i32(a,uint32(l))=av+1
c:q=b+12
goto a
C:u= *_i32(a,uint32(e)+84)
if u!=0{goto E
}
F:I=0
*_i32(a,uint32(e)+72)=I
*_i32(a,uint32(e)+36)=I
goto D
E:at= *_i32(a,uint32(u))
*_i32(a,uint32(u))=at+1
goto F
j:az=int32(*_u8(a,uint32(f)+4))
if az&64==0{goto G
}
H:J=f
goto k
G:aA= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aA+1
goto H
l:aB=int32(*_u8(a,uint32(g)+4))
if aB&64==0{goto I
}
J:K=g
goto m
I:aC= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aC+1
goto J
p: *_i32(a,uint32(R+8))=o
aI= *_i32(a,uint32(S))
aJ=Fn11669(m,aI,o)
a=m.M
v=aJ
goto q
}
func Fn11781(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,ab,f,ac,ad,ae,g,af,ag,y,ah,ai,j,b,z,k int32
var A,aj,B,r,C,ak,D,al,am,an,ao,ap,s,E,aq,ar int32
var as,at,au,F,av,aw,G,c,H,l,h,ax,t,I,J,ay int32
var u,az,aA,aB,aC,aD,aE,n,K,L,aF,o,N,aG,O,P int32
var aH,aI,Q,R,v,aJ,aK,aL,S,aM,aN,i,d,T,p,U int32
var aO,V,w,W,aP,x,aQ,aR,aS,aT,aU,aV,q,X int32
var aW,Y,aX,Z,aY,aa int64
_,_,_=an,aC,aT
e=0
ab=m.G0
f=ab-16
m.G0=f
*_i32(a,uint32(f)+12)=e
ac= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(f))=f+12
ad=Fn11538(m,ac,9602890,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad== -1{goto b
}
g= *_i32(a,uint32(f)+12)
if g==0{goto h
}
aq= *_i32(a,uint32(g)+16)
if aq!=7{goto e
}
ar= *_i32(a,uint32(g)+20)
as= *_i32(a,uint32(g+23))
if ar^1852534357|(as^1853321070)!=0{goto e
}
at=Fn13254(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=at
F= *(*int32)(unsafe.Add(a,_consts[69]))
if F==0{goto b
}
av= *(*int32)(unsafe.Add(a,_consts[70]))
aw= *(*int32)(unsafe.Add(a,_consts[71]))
G=e
c=aw
H=F
l=e
h=av
i:if h&4!=0{goto j
}
ax= *_i32(a,uint32(c)+24)
aX= *_i64(a,uint32(c)+16)
t=ax
I=l
Z=aX
J=c+32
k:ay=int32(*_u8(a,uint32(c)+8))
if ay==0{n=h
goto c
}
if t!=0{n=h
goto c
}
u= *_i32(a,uint32(c))
az= *_i32(a,uint32(u)+16)
if 0<az{n=h
goto c
}
aA= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aA+1
aB= *_i32(a,uint32(l1))
aC=Fn13300(m,aB,Z,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *(*int32)(unsafe.Add(a,_consts[70]))
n=aE
c:K=H-1
if K!=0{G=t
c=J
H=K
l=I
h=n
goto i
}
b:m.G0=f+16
return
a:return
h:af=Fn13254(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=af
y= *(*int32)(unsafe.Add(a,_consts[69]))
if y==0{goto b
}
ah= *(*int32)(unsafe.Add(a,_consts[70]))
ai= *(*int32)(unsafe.Add(a,_consts[71]))
j=ah
b=ai
z=y
k=e
A=e
l:if j&4!=0{goto m
}
aj= *_i32(a,uint32(b)+24)
aW= *_i64(a,uint32(b)+16)
B=k
Y=aW
r=aj
C=b+32
n:ak=int32(*_u8(a,uint32(b)+8))
if ak==0{s=j
goto f
}
if r!=0{s=j
goto f
}
D= *_i32(a,uint32(b))
al= *_i32(a,uint32(D))
*_i32(a,uint32(D))=al+1
am= *_i32(a,uint32(l1))
an=Fn13300(m,am,Y,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *(*int32)(unsafe.Add(a,_consts[70]))
s=ap
f:E=z-1
if E!=0{j=s
b=C
z=E
k=B
A=r
goto l
}
goto b
m:B=k+1
Y=base.I64_extend_i32_u(k)
r=A
C=b+16
goto n
e:L= *(*int32)(unsafe.Add(a,_consts[72]))
if L!=0{goto o
}
p:v=0
q:if v<=0{goto r
}
aK=Fn13254(m)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aK
S= *(*int32)(unsafe.Add(a,_consts[69]))
if S==0{goto b
}
aM= *(*int32)(unsafe.Add(a,_consts[70]))
aN= *(*int32)(unsafe.Add(a,_consts[71]))
i=aM
d=aN
T=S
p=e
U=e
s:if i&4!=0{goto t
}
aO= *_i32(a,uint32(d)+24)
aY= *_i64(a,uint32(d)+16)
V=p
aa=aY
w=aO
W=d+32
u:aP=int32(*_u8(a,uint32(d)+8))
if aP==0{q=i
goto d
}
if w!=0{q=i
goto d
}
x= *_i32(a,uint32(d))
aQ= *_i32(a,uint32(x)+16)
if aQ!=v{q=i
goto d
}
aR= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aR+1
aS= *_i32(a,uint32(l1))
aT=Fn13300(m,aS,aa,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *(*int32)(unsafe.Add(a,_consts[70]))
q=aV
d:X=T-1
if X!=0{i=q
d=W
T=X
p=V
U=w
goto s
}
goto b
j:t=G
I=l+1
Z=base.I64_extend_i32_u(l)
J=c+16
goto k
o:aF= *(*int32)(unsafe.Add(a,_consts[73]))
o=aF
N=L<<4
v:aG=int32(*_u8(a,uint32(o+8)))
if aG==0{goto g
}
O= *_i32(a,uint32(o))
P= *_i32(a,uint32(O)+8)
if P==0{goto g
}
aH=Fn37990(m,g+20,P)
a=m.M
if aH==0{aI= *_i32(a,uint32(O)+16)
v=aI
goto q
}
g:Q=16
R=N-Q
if R!=0{o=o+Q
N=R
goto v
}
goto p
r:Fn11511(m,1,8922176,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
t:V=p+1
aa=base.I64_extend_i32_u(p)
w=U
W=d+16
goto u
}
func Fn12294(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,f,L,k,n,w,x,y,b,o,N,O,P,g,Q,z int32
var A,R,B,S,T,U,C,V,D,W,X,Y,Z,aa,h,ab int32
var ac,ad,ae,af,E,ag,ah,c,i,ai,F,aj,ak,al,am,q int32
var an,d,ao,p,ap,aq,r,ar,as,at,au,av,G,aw,s,ax int32
var e,t,ay,H,az,l,aA,u,aB,aC,v,I,aD,j,aE,J int32
var aF,aG,aH,aI,aJ,aK int32
K=m.G0
f=K-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
L= *_i32(a,uint32(l1)+4)
k=l0+L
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
Q= *_i32(a,uint32(g))
z=1
*_i32(a,uint32(g))=Q+z
A= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(A)+12)
if R==z{goto n
}
B=0
o:S= *_i32(a,uint32(l1)+32)
Fn12278(m,g,A+B,S,l1,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(g))
C=U-1
*_i32(a,uint32(g))=C
if C!=0{goto b
}
Fn13596(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:aK= *_i32(a,uint32(l0))
m.G0=f+16
return aK+56
d:aI=int32(*_u8(a,uint32(l1)+27))
if aI==0{goto b
}
aJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aJ)+8)=1
goto b
c:i= *_i32(a,uint32(c))
ai= *_i32(a,uint32(i))
if uint32(ai)<2{goto p
}
F=Fn13279(m,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=F
ak=int32(*_u8(a,uint32(i)+4))
if ak&64!=0{q=F
goto f
}
al= *_i32(a,uint32(i))
*_i32(a,uint32(i))=al-1
am= *_i32(a,uint32(c))
q=am
f:an= *_i32(a,uint32(l1)+8)
d=Fn12280(m,q,an,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if d==0{goto d
}
p= *_i32(a,uint32(l1)+32)
ap=int32(*_u8(a,uint32(d)+9))
if ap==0{e=d
goto g
}
aq=int32(*_u8(a,uint32(d)+8))
if aq==10{goto q
}
s=d
r:ax= *_i32(a,uint32(s))
*_i32(a,uint32(f)+12)=ax
e=s
g:t= *_i32(a,uint32(p))
ay= *_i32(a,uint32(p)+4)
H= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+8)=H
*_i32(a,uint32(e)+4)=ay
*_i32(a,uint32(e))=t
if H&65280==0{l=e
goto h
}
az= *_i32(a,uint32(t))
*_i32(a,uint32(t))=az+1
l=e
h:aA=int32(*_u8(a,uint32(l1)+27))
if aA==0{goto i
}
u= *_i32(a,uint32(l))
aB= *_i32(a,uint32(l)+4)
aC= *_i32(a,uint32(l1)+12)
v=l0+aC
I= *_i32(a,uint32(l)+8)
*_i32(a,uint32(v)+8)=I
*_i32(a,uint32(v)+4)=aB
*_i32(a,uint32(v))=u
if I&65280==0{goto i
}
aD= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aD+1
i:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aE= *_i32(a,uint32(j))
J=aE-1
*_i32(a,uint32(j))=J
if J==0{goto s
}
aG= *_i32(a,uint32(j)+4)
if aG&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
j:c=k
goto c
k:w= *_i32(a,uint32(k))
x=w+8
y=int32(*_u8(a,uint32(w)+16))
if y==7{c=x
goto c
}
b=x
o=y
goto l
t:if uint32(o)<=2{goto u
}
Fn12279(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
m:if o!=6{goto t
}
N= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(l1)+32)
Fn12277(m,b,N,O,l1,l0)
a=m.M
P=m.ExcPending
if P==0{goto b
}
a:return 0
n:B=16
goto o
u:if n!=10{goto e
}
D= *_i32(a,uint32(k))
W= *_i32(a,uint32(D)+24)
if W==0{goto e
}
X=Fn12087(m,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto e
}
Z=int32(*_u8(a,uint32(l1)+27))
if Z&6==0{goto b
}
aa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aa)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b))=h
ac=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if ac!=2{c=b
goto c
}
ad= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ad+1
Fn13870(m,8192,9041323,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(h))
E=af-1
*_i32(a,uint32(h))=E
if E!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
p:q=i
goto f
q:r= *_i32(a,uint32(d))
ar= *_i32(a,uint32(r)+24)
if ar!=0{goto v
}
G=r+8
aw=int32(*_u8(a,uint32(r)+17))
if aw==0{e=G
goto g
}
s=G
goto r
v:as= *_i32(a,uint32(l0)+12)
at= *_i32(a,uint32(as)+4)
au=Fn12092(m,d,p,1,int32(uint32(at)>>31),f+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
l=au
goto h
s:Fn13802(m,j)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
goto b
}
func Fn12354(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,O,h,n,v,w,x,f,d,P,y,Q,R,S int32
var T,c,o,U,V,W,X,Y,b,Z,aa,ab,ac,ad,z,ae int32
var af,ag,g,ah,i,ai,j,A,B,aj,ak,e,al,p,C,am int32
var an,k,ao,ap,aq,ar,l,as,q,at,au,r,D,av,aw,ax int32
var s,ay,E,az,F,aA,aB,aC,aD,t,aE,G,aF,H,aG,aH int32
var aI,aJ,aK,u,aL,I,aM,J,aN,aO,aP,aQ int32
_=aq
K=m.G0
L=m.G4
if K-L<65536{goto k
}
N=m.G0
m.G0=N-32
*_i32(a,uint32(l0))=l1
O= *_i32(a,uint32(l1)+4)
h=l0+O
n=int32(*_u8(a,uint32(h)+8))
if n!=7{goto l
}
f=h
m:d= *_i32(a,uint32(f))
P= *_i32(a,uint32(d))
if uint32(P)<2{goto n
}
y=Fn13279(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=y
R=int32(*_u8(a,uint32(d)+4))
if R&64!=0{g=y
goto c
}
S= *_i32(a,uint32(d))
*_i32(a,uint32(d))=S-1
T= *_i32(a,uint32(f))
g=T
c:ah= *_i32(a,uint32(l1)+8)
i=Fn12350(m,g,l0+ah,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if i==0{goto e
}
j= *_i32(a,uint32(l1)+32)
A=int32(*_u8(a,uint32(l1)+53))
if A&6!=0{goto o
}
switch A-1{case 0:goto p
default:e=0
case 7:goto q
}
d:al=int32(*_u8(a,uint32(i)+8))
if al!=10{k=i
goto g
}
p= *_i32(a,uint32(i))
C=p+8
am= *_i32(a,uint32(p)+24)
if am==0{k=C
goto g
}
Fn12339(m,p,e,l1,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
l=C
r:as=int32(*_u8(a,uint32(l1)+27))
if as==0{goto h
}
q= *_i32(a,uint32(l))
at= *_i32(a,uint32(l)+4)
au= *_i32(a,uint32(l1)+12)
r=l0+au
D= *_i32(a,uint32(l)+8)
*_i32(a,uint32(r)+8)=D
*_i32(a,uint32(r)+4)=at
*_i32(a,uint32(r))=q
if D&65280==0{goto h
}
av= *_i32(a,uint32(q))
*_i32(a,uint32(q))=av+1
h:aw=int32(*_u8(a,uint32(l1)+53))
if aw&6==0{goto b
}
ax= *_i32(a,uint32(l1)+32)
s=l0+ax
ay=int32(*_u8(a,uint32(s)+9))
if ay==0{goto b
}
E= *_i32(a,uint32(s))
az= *_i32(a,uint32(E))
F=az-1
*_i32(a,uint32(E))=F
if F!=0{goto b
}
aA= *_i32(a,uint32(s))
Fn13802(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:aK= *_i32(a,uint32(l1)+8)
u=l0+aK
aL=int32(*_u8(a,uint32(u)+9))
if aL==0{goto i
}
I= *_i32(a,uint32(u))
aM= *_i32(a,uint32(I))
J=aM-1
*_i32(a,uint32(I))=J
if J!=0{goto i
}
aN= *_i32(a,uint32(u))
Fn13802(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
i:aP= *_i32(a,uint32(l0))
aQ=m.G0
m.G0=aQ+32
return aP+56
k:base.Wasm_trap_unreachable()
for{}
e:aC=int32(*_u8(a,uint32(l1)+53))
if aC&6==0{goto f
}
aD= *_i32(a,uint32(l1)+32)
t=l0+aD
aE=int32(*_u8(a,uint32(t)+9))
if aE==0{goto f
}
G= *_i32(a,uint32(t))
aF= *_i32(a,uint32(G))
H=aF-1
*_i32(a,uint32(G))=H
if H!=0{goto f
}
aG= *_i32(a,uint32(t))
Fn13802(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f:aI=int32(*_u8(a,uint32(l1)+27))
if aI==0{goto b
}
aJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aJ)+8)=1
goto b
j:if o==8{goto s
}
if uint32(o)<=2{goto t
}
af= *_i32(a,uint32(l1)+8)
Fn12347(m,c,l0+af,l1,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto e
l:if n!=10{c=h
o=n
goto j
}
v= *_i32(a,uint32(h))
w=v+8
x=int32(*_u8(a,uint32(v)+16))
if x!=7{c=w
o=x
goto j
}
f=w
goto m
n:g=d
goto c
a:return 0
s:U= *_i32(a,uint32(c))
V= *_i32(a,uint32(l1)+8)
Fn12346(m,U,l0+V,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
t:X= *_i32(a,uint32(c)+8)
if X==0{goto u
}
v:b=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(c))=b
aa=int32(*_u8(a,uint32(c)+8))
*_i32(a,uint32(c)+8)=775
if aa!=2{g=b
goto c
}
ab= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ab+1
Fn13870(m,8192,9041323,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(b))
z=ad-1
*_i32(a,uint32(b))=z
if z!=0{g=b
goto c
}
Fn13315(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto e
u:Fn12084(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto v
o:e=l0+j
goto d
q:B=l0+j
aj=int32(*_u8(a,uint32(B)+8))
if aj!=0{e=B
goto d
}
Fn12090(m,j,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=28089048
goto d
p:e=j
goto d
g:ao= *_i32(a,uint32(l1)+16)
ap= *_i32(a,uint32(ao<<2)+uint32(_consts[74]))
aq=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,k,k,e)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l=k
goto r
}
func Fn12360(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,L,N,c,O,k,P,Q,f,R,h,w,x,S,T,b int32
var i,y,z,U,A,l,V,W,n,X,Y,Z,aa,o,d,ab int32
var ac,j,ad,ae,af,ag,p,B,ah,ai,e,q,aj,ak,al,am int32
var an,ao,g,ap,r,aq,ar,s,C,as,at,au,av,D,aw,ax int32
var ay,t,az,E,aA,F,aB,aC,aD,u,aE,G,aF,H,aG,aH int32
var aI,v,aJ,I,aK,J,aL,aM,aN int32
_=an
K=m.G0
L=m.G4
if K-L<65536{goto l
}
N=m.G0
c=N-16
m.G0=c
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
O= *_i32(a,uint32(l1)+4)
k=l0+O
P=int32(*_u8(a,uint32(k)+8))
if P==12{goto m
}
f=k
n:R= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(l1)+32)
w=int32(*_u8(a,uint32(l1)+53))
if w&6!=0{goto o
}
switch w-1{case 0:goto p
default:b=0
case 7:goto q
}
d:i=l0+R
y=int32(*_u8(a,uint32(f)+8))
if y!=8{goto r
}
A=f
s:l= *_i32(a,uint32(A))
V=int32(*_u8(a,uint32(i)+8))
if V==6{goto t
}
n=Fn13649(m,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if n!=0{o=n
d=n
goto f
}
Y=int32(*_u8(a,uint32(l1)+27))
if Y&6==0{goto b
}
Z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Z)+8)=0
b:ax=int32(*_u8(a,uint32(l1)+53))
if ax&6==0{goto e
}
ay= *_i32(a,uint32(l1)+32)
t=l0+ay
az=int32(*_u8(a,uint32(t)+9))
if az==0{goto e
}
E= *_i32(a,uint32(t))
aA= *_i32(a,uint32(E))
F=aA-1
*_i32(a,uint32(E))=F
if F!=0{goto e
}
aB= *_i32(a,uint32(t))
Fn13802(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
e:aD= *_i32(a,uint32(l1)+8)
u=l0+aD
aE=int32(*_u8(a,uint32(u)+9))
if aE==0{goto g
}
G= *_i32(a,uint32(u))
aF= *_i32(a,uint32(G))
H=aF-1
*_i32(a,uint32(G))=H
if H!=0{goto g
}
aG= *_i32(a,uint32(u))
Fn13802(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
g:aI= *_i32(a,uint32(l1)+4)
v=l0+aI
aJ=int32(*_u8(a,uint32(v)+9))
if aJ==0{goto h
}
I= *_i32(a,uint32(v))
aK= *_i32(a,uint32(I))
J=aK-1
*_i32(a,uint32(I))=J
if J!=0{goto h
}
aL= *_i32(a,uint32(v))
Fn13802(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
h:aN= *_i32(a,uint32(l0))
m.G0=c+16
return aN+56
l:base.Wasm_trap_unreachable()
for{}
m:Q= *_i32(a,uint32(k))
f=Q
goto n
o:b=l0+h
goto d
q:x=l0+h
S=int32(*_u8(a,uint32(x)+8))
if S!=0{b=x
goto d
}
Fn12090(m,h,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=28089048
goto d
p:b=h
goto d
a:return 0
f:ab= *_i32(a,uint32(l)+20)
ac= *_i32(a,uint32(ab)+36)
j=m.T0[ac].(func(*base.Module,int32,int32,int32,int32)int32)(m,l,o,2,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if j!=0{goto u
}
Fn12359(m,l,o,c,b,l1,l0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c:if d==0{goto b
}
au=int32(*_u8(a,uint32(d)+4))
if au&64!=0{goto b
}
av= *_i32(a,uint32(d))
D=av-1
*_i32(a,uint32(d))=D
if D!=0{goto b
}
Fn11415(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto b
i:Fn12307(m,f,i,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
r:if y!=10{goto i
}
z= *_i32(a,uint32(f))
U=int32(*_u8(a,uint32(z)+16))
if U!=8{goto i
}
A=z+8
goto s
t:W= *_i32(a,uint32(i))
o=W
d=0
goto f
u:ae=int32(*_u8(a,uint32(j)+8))
switch ae-10{case 0:goto v
default:e=j
case 5:goto w
}
x:q= *_i32(a,uint32(c)+8)
if q==0{goto j
}
aj= *_i32(a,uint32(q)+28)
if aj&33554431==0{goto j
}
Fn12358(m,q,e,b,l1,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
g=e
k:ap=int32(*_u8(a,uint32(l1)+27))
if ap==0{goto c
}
r= *_i32(a,uint32(g))
aq= *_i32(a,uint32(g)+4)
ar= *_i32(a,uint32(l1)+12)
s=l0+ar
C= *_i32(a,uint32(g)+8)
*_i32(a,uint32(s)+8)=C
*_i32(a,uint32(s)+4)=aq
*_i32(a,uint32(s))=r
if C&65280==0{goto c
}
as= *_i32(a,uint32(r))
*_i32(a,uint32(r))=as+1
goto c
v:p= *_i32(a,uint32(j))
B=p+8
ah= *_i32(a,uint32(p)+24)
if ah==0{e=B
goto x
}
Fn12339(m,p,b,l1,l0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g=B
goto k
w:af=int32(*_u8(a,uint32(l1)+27))
if af==0{goto c
}
ag= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ag)+8)=1
goto c
j:al= *_i32(a,uint32(l1)+16)
am= *_i32(a,uint32(al<<2)+uint32(_consts[74]))
an=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,e,e,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
g=e
goto k
}
func Fn12561(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,g,L,d,p,h,N,O,P,Q,R,S,T,U int32
var V,f,e,q,W,r,X,Y,Z,aa,ab,i,ac,j,ad,ae int32
var af,ag,ah,ai,s,t,aj,ak,al,am,an,ao,ap,k,aq,u int32
var ar,v,as,at,au,av,aw,ax,w,x,ay,y,z,az,A,B int32
var aA,aB,aC,C,b,aD,aE,D,aF,aG,l,aH,E,aI,F,aJ int32
var aK,aL,aM,aN,aO,G,H,aP,n,aQ,aR,aS,aT,o,c int32
var aU,aV int64
_,_,_=ah,aw,aN
I=m.G0
J=m.G4
if I-J<65536{goto i
}
K=m.G0
g=K-16
m.G0=g
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
d=l0+L
p=int32(*_u8(a,uint32(d)+8))
if p!=7{goto j
}
aV= *_i64(a,uint32(d))
aS= *_i32(a,uint32(d)+8)
aT= *_i32(a,uint32(l1)+12)
o=l0+aT
*_i32(a,uint32(o)+12)=0
*_i32(a,uint32(o)+8)=aS
*_i64(a,uint32(o))=aV
c=l1+28
b:m.G0=g+16
return c
i:base.Wasm_trap_unreachable()
for{}
j:if p==8{goto k
}
y=int32(*_u8(a,uint32(d)+8))
if y==10{goto l
}
A=d
B=y
m:switch B&255-2{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
case 7:goto u
case 8,9,13,15:goto v
case 10:goto w
case 11:goto x
case 12:goto y
case 14:goto z
case 16:goto A
case 17:goto B
default:C=8793884
}
C:b=C
a: *_i32(a,uint32(g))=b
Fn13870(m,2,8753679,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto c
}
aE= *_i32(a,uint32(l1)+12)
D=0
*_i32(a,uint32(l0+aE)+8)=D
aF= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aF)+12)= -1
aG= *_i32(a,uint32(l1)+4)
l=l0+aG
aH=int32(*_u8(a,uint32(l)+9))
if aH==D{goto d
}
E= *_i32(a,uint32(l))
aI= *_i32(a,uint32(E))
F=aI-1
*_i32(a,uint32(E))=F
if F!=0{goto d
}
aJ= *_i32(a,uint32(l))
Fn13802(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
d:aL= *(*int32)(unsafe.Add(a,_consts[4]))
if aL!=0{goto D
}
aN=27830836
aO= *(*int32)(unsafe.Add(a,_consts[75]))
G=aO-1
*(*int32)(unsafe.Add(a,_consts[75]))=G
H= *_i32(a,uint32(l1)+8)
if G==0{goto E
}
F:aP=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aP!=1{c=H
goto b
}
n=H
e:aQ=Fn12112(m,l0,n)
a=m.M
aR=m.ExcPending
if aR!=0{goto c
}
c=aQ
goto b
k:h= *_i32(a,uint32(d))
N= *_i32(a,uint32(h)+16)
O= *_i32(a,uint32(N)+296)
if O==0{goto G
}
an=Fn12562(m,d,0,l1,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
ap= *_i32(a,uint32(l1)+4)
k=l0+ap
aq=int32(*_u8(a,uint32(k)+9))
if aq==0{goto f
}
u= *_i32(a,uint32(k))
ar= *_i32(a,uint32(u))
v=ar-1
*_i32(a,uint32(u))=v
if v!=0{goto f
}
as= *_i32(a,uint32(k))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
f:au= *(*int32)(unsafe.Add(a,_consts[4]))
if au!=0{goto H
}
if an!=0{goto I
}
c=l1+28
goto b
G:P= *_i32(a,uint32(h)+12)
if uint32(P)<1073741824{f=h
goto g
}
Q=Fn13494(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[4]))
if S==0{f=Q
goto g
}
T=int32(*_u8(a,uint32(l1)+27))
if T&6!=0{goto J
}
K:V= *_i32(a,uint32(l0))
c=V
goto b
g:e= *_i32(a,uint32(f)+24)
if e!=0{goto L
}
Y= *_i32(a,uint32(f)+20)
Z= *_i32(a,uint32(Y)+56)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
i=aa
h:aU= *_i64(a,uint32(d))
ac= *_i32(a,uint32(l1)+12)
j=l0+ac
ad= *_i32(a,uint32(d)+8)
*_i32(a,uint32(j)+8)=ad
*_i64(a,uint32(j))=aU
ae= *_i32(a,uint32(i)+24)
if ae==0{goto M
}
ak=Fn13275(m,i,0)
a=m.M
al=m.ExcPending
if al==0{*_i32(a,uint32(j)+12)=ak
am= *_i32(a,uint32(l0))
c=am+28
goto b
}
c:return 0
J:U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+U)+8)=0
goto K
L:q= *_i32(a,uint32(e))
if uint32(q)<2{i=e
goto h
}
W=int32(*_u8(a,uint32(e)+4))
if W&64==0{goto N
}
O:r=Fn13279(m,e)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
*_i32(a,uint32(f)+24)=r
i=r
goto h
N: *_i32(a,uint32(e))=q-1
goto O
M: *_i32(a,uint32(j)+12)= -1
af= *(*int32)(unsafe.Add(a,_consts[4]))
if af!=0{goto P
}
ah=27830836
ai= *(*int32)(unsafe.Add(a,_consts[75]))
s=ai-1
*(*int32)(unsafe.Add(a,_consts[75]))=s
t= *_i32(a,uint32(l1)+8)
if s==0{goto Q
}
R:aj=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aj==1{n=t
goto e
}
c=t
goto b
P:ag= *_i32(a,uint32(l0))
c=ag
goto b
Q: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto R
H:av= *_i32(a,uint32(l0))
c=av
goto b
I:aw=27830836
ax= *(*int32)(unsafe.Add(a,_consts[75]))
w=ax-1
*(*int32)(unsafe.Add(a,_consts[75]))=w
x= *_i32(a,uint32(l1)+8)
if w==0{goto S
}
T:ay=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if ay==1{n=x
goto e
}
c=x
goto b
S: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto T
A:C=8787396
goto C
o:b=8879606
goto a
n:b=8905609
goto a
v:base.Wasm_trap_unreachable()
for{}
B:b=8524527
goto a
z:b=9023364
goto a
y:b=9017202
goto a
s:b=8423666
goto a
x:b=8952703
goto a
w:b=8952984
goto a
u:b=8987399
goto a
r:b=8850815
goto a
q:b=8524692
goto a
p:b=8482294
goto a
t:aA= *_i32(a,uint32(A))
aB= *_i32(a,uint32(aA)+16)
aC= *_i32(a,uint32(aB)+4)
b=aC+20
goto a
l:z= *_i32(a,uint32(d))
az=int32(*_u8(a,uint32(z)+16))
A=z+8
B=az
goto m
D:aM= *_i32(a,uint32(l0))
c=aM
goto b
E: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto F
}
func Fn12563(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,g,o,k,J,K,L,b,p,h,N,O,P,Q int32
var R,S,T,U,V,W,l,q,r,X,f,e,s,Y,t,Z int32
var aa,ab,ac,ad,i,ae,j,af,u,ag,ah,ai,aj,ak,al,v int32
var w,am,an,ao,ap,aq,ar,as,at,au,av,x,y,aw,z,A int32
var ax,B,C,ay,az,aA,D,c,aB,aC,aD,aE,aF,aG,aH,E int32
var F,aI,n,aJ,aK,d int32
var aL,aM int64
_,_,_=ak,au,aG
G=m.G0
H=m.G4
if G-H<65536{goto h
}
I=m.G0
g=I-16
m.G0=g
*_i32(a,uint32(l0))=l1
o= *_i32(a,uint32(l1)+4)
k=l0+o
J=int32(*_u8(a,uint32(k)+8))
switch J{case 0:goto i
default:b=k
case 10:goto j
}
e:p=int32(*_u8(a,uint32(b)+8))
if p!=7{goto k
}
aL= *_i64(a,uint32(b))
W= *_i32(a,uint32(l1)+12)
l=l0+W
q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l)+8)=q
*_i64(a,uint32(l))=aL
if q&65280!=0{goto l
}
m: *_i32(a,uint32(l)+12)=0
d=l1+28
b:m.G0=g+16
return d
h:base.Wasm_trap_unreachable()
for{}
j:L= *_i32(a,uint32(k))
b=L+8
goto e
i:Fn12090(m,o,l0)
a=m.M
K=m.ExcPending
if K==0{b=28089048
goto e
}
c:return 0
d:aJ=Fn12112(m,l0,n)
a=m.M
aK=m.ExcPending
if aK!=0{goto c
}
d=aJ
goto b
n:z=int32(*_u8(a,uint32(b)+8))
if z==10{goto o
}
B=b
C=z
p:switch C&255-2{case 0:goto q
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
default:D=8793884
}
F:c=D
a: *_i32(a,uint32(g))=c
Fn13870(m,2,8753679,g)
a=m.M
aB=m.ExcPending
if aB!=0{goto c
}
aC= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aC)+8)=0
aD= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aD)+12)= -1
aE= *(*int32)(unsafe.Add(a,_consts[4]))
if aE!=0{goto G
}
aG=27830836
aH= *(*int32)(unsafe.Add(a,_consts[75]))
E=aH-1
*(*int32)(unsafe.Add(a,_consts[75]))=E
F= *_i32(a,uint32(l1)+8)
if E==0{goto H
}
I:aI=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aI!=1{d=F
goto b
}
n=F
goto d
J:aq=Fn12562(m,b,0,l1,l0)
a=m.M
ar=m.ExcPending
if ar!=0{goto c
}
as= *(*int32)(unsafe.Add(a,_consts[4]))
if as!=0{goto K
}
if aq!=0{goto L
}
d=l1+28
goto b
f:e= *_i32(a,uint32(f)+24)
if e!=0{goto M
}
aa= *_i32(a,uint32(f)+20)
ab= *_i32(a,uint32(aa)+56)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
i=ac
g:aM= *_i64(a,uint32(b))
ae= *_i32(a,uint32(l1)+12)
j=l0+ae
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(j)+8)=af
*_i64(a,uint32(j))=aM
u= *_i32(a,uint32(b))
ag= *_i32(a,uint32(u))
*_i32(a,uint32(u))=ag+1
ah= *_i32(a,uint32(i)+24)
if ah==0{goto N
}
an=Fn13275(m,i,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
*_i32(a,uint32(j)+12)=an
ap= *_i32(a,uint32(l0))
d=ap+28
goto b
k:if p!=8{goto n
}
h= *_i32(a,uint32(b))
N= *_i32(a,uint32(h)+16)
O= *_i32(a,uint32(N)+296)
if O!=0{goto J
}
P= *_i32(a,uint32(h)+12)
if uint32(P)<1073741824{f=h
goto f
}
Q=Fn13494(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[4]))
if S==0{f=Q
goto f
}
T=int32(*_u8(a,uint32(l1)+27))
if T&6!=0{goto O
}
P:V= *_i32(a,uint32(l0))
d=V
goto b
O:U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+U)+8)=0
goto P
l:r= *_i32(a,uint32(b))
X= *_i32(a,uint32(r))
*_i32(a,uint32(r))=X+1
goto m
M:s= *_i32(a,uint32(e))
if uint32(s)<2{i=e
goto g
}
Y=int32(*_u8(a,uint32(e)+4))
if Y&64==0{goto Q
}
R:t=Fn13279(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
*_i32(a,uint32(f)+24)=t
i=t
goto g
Q: *_i32(a,uint32(e))=s-1
goto R
N: *_i32(a,uint32(j)+12)= -1
ai= *(*int32)(unsafe.Add(a,_consts[4]))
if ai!=0{goto S
}
ak=27830836
al= *(*int32)(unsafe.Add(a,_consts[75]))
v=al-1
*(*int32)(unsafe.Add(a,_consts[75]))=v
w= *_i32(a,uint32(l1)+8)
if v==0{goto T
}
U:am=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if am==1{n=w
goto d
}
d=w
goto b
S:aj= *_i32(a,uint32(l0))
d=aj
goto b
T: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto U
K:at= *_i32(a,uint32(l0))
d=at
goto b
L:au=27830836
av= *(*int32)(unsafe.Add(a,_consts[75]))
x=av-1
*(*int32)(unsafe.Add(a,_consts[75]))=x
y= *_i32(a,uint32(l1)+8)
if x==0{goto V
}
W:aw=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if aw==1{n=y
goto d
}
d=y
goto b
V: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto W
D:D=8787396
goto F
r:c=8879606
goto a
q:c=8905609
goto a
y:base.Wasm_trap_unreachable()
for{}
E:c=8524527
goto a
C:c=9023364
goto a
B:c=9017202
goto a
v:c=8423666
goto a
A:c=8952703
goto a
z:c=8952984
goto a
x:c=8987399
goto a
u:c=8850815
goto a
t:c=8524692
goto a
s:c=8482294
goto a
w:ay= *_i32(a,uint32(B))
az= *_i32(a,uint32(ay)+16)
aA= *_i32(a,uint32(az)+4)
c=aA+20
goto a
o:A= *_i32(a,uint32(b))
ax=int32(*_u8(a,uint32(A)+16))
B=A+8
C=ax
goto p
G:aF= *_i32(a,uint32(l0))
d=aF
goto b
H: *(*int32)(unsafe.Add(a,_consts[75]))=65536
m.Gophper.Yield(m)
a=m.M
goto I
}
func Fn12749(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,d,w,b,r,J,K,x,L,n,i,y,N,O,P,e int32
var s,Q,R,o,z,j,S,T,f,k,U,V,W,X,A,Y int32
var B,t,u,Z,aa,g,p,ab,ac,ad,l,ae,af,c,q,ag int32
var C,ah,ai,h,aj,ak,D,al,am,v,an,E,ao,F,ap,aq int32
var ar,as,at,G,au,H,av,aw,ax,ay,az int32
var aA,aB,aC,aD int64
I=m.G0
d=I-16
m.G0=d
*_i32(a,uint32(l0))=l1
w= *_i32(a,uint32(l0)+8)
if w!=0{goto j
}
b=d
k:r=int32(*_u8(a,uint32(l1)+25))
if r&3!=0{goto f
}
if r!=4{goto l
}
J= *_i32(a,uint32(l1)+16)
if J==2{goto f
}
K= *_i32(a,uint32(l1)+4)
B=K
t=l1+4
m:u=l0+B
Z=int32(*_u8(a,uint32(u)+8))
if Z!=12{g=u
p=t
goto g
}
aa= *_i32(a,uint32(u))
g=aa
p=t
g:ab= *_i32(a,uint32(l1)+16)
if ab!=1{c=g
q=p
goto c
}
ac=int32(*_u8(a,uint32(g)+8))
if ac==10{c=g
q=p
goto c
}
Fn13870(m,8,8990128,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=Fn11437(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i64(a,uint32(l))=111669149697
aC= *_i64(a,uint32(g))
af= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l)+24)=0
*_i32(a,uint32(l)+16)=af
*_i64(a,uint32(l)+8)=aC
*_i32(a,uint32(b))=l
*_i32(a,uint32(b)+8)=778
b:ar= *(*int32)(unsafe.Add(a,_consts[77]))
if ar==l0{goto n
}
h:if b!=d{goto e
}
at=int32(*_u8(a,uint32(d)+9))
if at==0{goto e
}
G= *_i32(a,uint32(d))
au= *_i32(a,uint32(G))
H=au-1
*_i32(a,uint32(G))=H
if H!=0{goto e
}
av= *_i32(a,uint32(d))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e:Fn12748(m,l0,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn12476(m,l0,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
m.G0=d+16
return ay
j:b=w
goto k
c:ag=int32(*_u8(a,uint32(c)+8))
if ag==10{goto o
}
h=Fn11437(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i64(a,uint32(h))=111669149698
aD= *_i64(a,uint32(c))
ak= *_i32(a,uint32(c)+8)
*_i32(a,uint32(h)+24)=0
*_i32(a,uint32(h)+16)=ak
*_i64(a,uint32(h)+8)=aD
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=h
D=h
p: *_i32(a,uint32(b))=D
*_i32(a,uint32(b)+8)=778
al=int32(*_u8(a,uint32(l1)+25))
if al&6==0{goto b
}
am= *_i32(a,uint32(q))
v=l0+am
an=int32(*_u8(a,uint32(v)+9))
if an==0{goto b
}
E= *_i32(a,uint32(v))
ao= *_i32(a,uint32(E))
F=ao-1
*_i32(a,uint32(E))=F
if F!=0{goto b
}
ap= *_i32(a,uint32(v))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
d:k=Fn11437(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i64(a,uint32(k))=111669149697
aB= *_i64(a,uint32(f))
V= *_i32(a,uint32(f)+8)
*_i32(a,uint32(k)+24)=0
*_i32(a,uint32(k)+16)=V
*_i64(a,uint32(k)+8)=aB
*_i32(a,uint32(b))=k
*_i32(a,uint32(b)+8)=778
W=int32(*_u8(a,uint32(l1)+25))
if W!=1{goto b
}
X=int32(*_u8(a,uint32(f)+9))
if X==0{goto b
}
A= *_i32(a,uint32(f))
Y= *_i32(a,uint32(A))
*_i32(a,uint32(A))=Y+1
goto b
l:o=l1+4
z= *_i32(a,uint32(l1)+4)
if r!=8{B=z
t=o
goto m
}
j=l0+z
S=int32(*_u8(a,uint32(j)+8))
if S!=0{c=j
q=o
goto c
}
*_i32(a,uint32(j)+8)=1
T=int32(*_u8(a,uint32(l1)+25))
if T!=4{c=j
q=o
goto c
}
g=j
p=o
goto g
f:x=0
Fn13870(m,8,8990128,x)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
n= *_i32(a,uint32(l1)+4)
i=int32(*_u8(a,uint32(l1)+25))
if i&6!=0{goto q
}
if i!=8{goto r
}
y=l0+n
N=int32(*_u8(a,uint32(y)+8))
if N!=0{f=y
goto d
}
Fn12090(m,n,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=int32(*_u8(a,uint32(l1)+25))
e=28089048
s=P
i:if s&255!=4{f=e
goto d
}
Q=int32(*_u8(a,uint32(e)+8))
if Q!=10{f=e
goto d
}
aA= *_i64(a,uint32(e)+4)
R= *_i32(a,uint32(e))
*_i32(a,uint32(b))=R
*_i64(a,uint32(b)+4)=aA
goto b
a:return 0
q:e=l0+n
s=i
goto i
r:if i!=1{e=x
s=i
goto i
}
f=n
goto d
o:C= *_i32(a,uint32(c))
ah= *_i32(a,uint32(C))
*_i32(a,uint32(C))=ah+1
ai= *_i32(a,uint32(c))
D=ai
goto p
n:Fn13609(m,l0,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto h
goto h
}
func Fn12764(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var X,Y,Z,d,aa,f,ab,v,ac,ad,j,ae,w,af,x,ag int32
var ah,ai,aj,g,k,y,z,A,B,C,D,ak,al,am,l,an int32
var E,ao,F,ap,aq,ar,G,as,at,n,au,H,av,I,aw,ax int32
var ay,J,h,K,az,aA,aB,b,aC,aD,aE,aF,aG,aH,o,aI int32
var L,aJ,N,aK,aL,aM,aN,p,aO,aP,O,aQ,aR,q,aS,P int32
var aT,Q,aU,aV,aW,r,aX,R,s,i,aY,S,aZ,a0,T,U int32
var V,t,a1,u,a2,a3,c,W,a4,e int32
X=m.G0
Y=m.G4
if X-Y<65536{goto k
}
Z=m.G0
d=Z-16
m.G0=d
*_i32(a,uint32(l0))=l1
aa= *_i32(a,uint32(l1)+8)
f=l0+aa
ab=int32(*_u8(a,uint32(f)+8))
if ab!=6{goto l
}
aj= *_i32(a,uint32(l1)+4)
g=l0+aj
k=int32(*_u8(a,uint32(g)+8))
if k==8{J=g
goto c
}
if k==10{goto m
}
C=k
D=g
n:if C!=0{G=D
goto d
}
Fn12084(m,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[4]))
if al==0{G=28089048
goto d
}
am= *_i32(a,uint32(l1)+8)
l=l0+am
an=int32(*_u8(a,uint32(l)+9))
if an==0{goto e
}
E= *_i32(a,uint32(l))
ao= *_i32(a,uint32(E))
F=ao-1
*_i32(a,uint32(E))=F
if F!=0{goto e
}
ap= *_i32(a,uint32(l))
Fn13802(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e:ar= *_i32(a,uint32(l0))
e=ar
b:m.G0=d+16
return e
k:base.Wasm_trap_unreachable()
for{}
l:v=0
Fn13876(m,v,8850268,v)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l1)+8)
j=l0+ad
ae=int32(*_u8(a,uint32(j)+9))
if ae==0{goto f
}
w= *_i32(a,uint32(j))
af= *_i32(a,uint32(w))
x=af-1
*_i32(a,uint32(w))=x
if x!=0{goto f
}
ag= *_i32(a,uint32(j))
Fn13802(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
f:ai= *_i32(a,uint32(l0))
e=ai
goto b
a:return 0
c:h= *_i32(a,uint32(J))
*_i32(a,uint32(d)+12)=h
K= *_i32(a,uint32(h)+16)
az= *_i32(a,uint32(f))
aA= *_i32(a,uint32(h)+20)
aB= *_i32(a,uint32(aA)+60)
b=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,d+12,az,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if b==0{goto o
}
aN=int32(*_u8(a,uint32(b)))
if aN!=2{goto g
}
p= *_i32(a,uint32(b)+36)
if p&1!=0{goto p
}
O=p
q:if O!=0{goto g
}
Fn12102(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
g:aR= *_i32(a,uint32(l1)+8)
q=l0+aR
aS=int32(*_u8(a,uint32(q)+9))
if aS==0{goto h
}
P= *_i32(a,uint32(q))
aT= *_i32(a,uint32(P))
Q=aT-1
*_i32(a,uint32(P))=Q
if Q!=0{goto h
}
aU= *_i32(a,uint32(q))
Fn13802(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
h:aW=int32(*_u8(a,uint32(b)+4))
if aW&16!=0{goto r
}
r= *_i32(a,uint32(d)+12)
aX= *_i32(a,uint32(r))
*_i32(a,uint32(r))=aX+1
R=r
s=2097928
s:i= *_i32(a,uint32(l1)+16)
aY= *_i32(a,uint32(b)+44)
S=i+aY+3
aZ=int32(*_u8(a,uint32(b)))
if aZ!=1{goto t
}
V=S
u:t=V<<4
a1= *(*int32)(unsafe.Add(a,_consts[78]))
u= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(a1-u)<uint32(t){goto v
}
*(*int32)(unsafe.Add(a,_consts[79]))=u+t
c=u
W=s
w: *_i32(a,uint32(c)+28)=i
*_i32(a,uint32(c)+24)=W
*_i32(a,uint32(c)+16)=R
*_i32(a,uint32(c)+12)=b
a4= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(c)+32)=a4
e=l1+28
goto b
m:y= *_i32(a,uint32(g))
z=8
A=y+z
B=int32(*_u8(a,uint32(y)+16))
if B==z{J=A
goto c
}
C=B
D=A
goto n
d:Fn12754(m,G,f)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l1)+8)
n=l0+at
au=int32(*_u8(a,uint32(n)+9))
if au==0{goto i
}
H= *_i32(a,uint32(n))
av= *_i32(a,uint32(H))
I=av-1
*_i32(a,uint32(H))=I
if I!=0{goto i
}
aw= *_i32(a,uint32(n))
Fn13802(m,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
i:ay= *_i32(a,uint32(l0))
e=ay
goto b
o:aD= *(*int32)(unsafe.Add(a,_consts[4]))
if aD==0{goto x
}
y:aH= *_i32(a,uint32(l1)+8)
o=l0+aH
aI=int32(*_u8(a,uint32(o)+9))
if aI==0{goto j
}
L= *_i32(a,uint32(o))
aJ= *_i32(a,uint32(L))
N=aJ-1
*_i32(a,uint32(L))=N
if N!=0{goto j
}
aK= *_i32(a,uint32(o))
Fn13802(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
j:aM= *_i32(a,uint32(l0))
e=aM
goto b
x:aE= *_i32(a,uint32(h)+16)
aF= *_i32(a,uint32(f))
Fn12076(m,aE,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto y
p:aO= *(*int32)(unsafe.Add(a,_consts[18]))
aP= *_i32(a,uint32(aO+p))
O=aP
goto q
r: *_i32(a,uint32(d)+12)=K
R=K
s=0
goto s
t:a0= *_i32(a,uint32(b)+60)
T= *_i32(a,uint32(b)+20)
if uint32(T)<uint32(i){goto z
}
U=i
A:V=a0+S-U
goto u
z:U=T
goto A
v:a2=Fn12045(m,t)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c=a2
W=s|262144
goto w
}
func Fn12830(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var F,ap,aq,ar,e,as,G,at,au,H,av,I,aw,J,K,n int32
var ax,L,s,g,t,ay,az,N,aA,O,aB,P,Q,o,aC,R int32
var u,h,S,T,aD,U,V,aE,v,w,W,x,aF,X,Y,aG int32
var k,Z,y,aH,i,aI,j,aJ,aa,ab,aK,aL,aM,aN,d,aO int32
var aP,aQ,aR,aS,aT,p,aU,aV,ac,aW,aX,ad,aY,aZ,a0,z int32
var a1,a2,a3,a4,a5,a6,A,a7,a8,ae,af,a9,c,B,C,ag int32
var D,ba,bb,ah,bc,bd,be,ai,bf,aj,ak,bg,al,am,an,E int32
var bh,f,l,bi,ao,bj,b int32
var q,bk,bl,r,bm,bn int64
F=0
ap=m.G0
aq=m.G4
if ap-aq<65536{goto k
}
ar=m.G0
e=ar-16
m.G0=e
as= *_i32(a,uint32(l0)+24)
if as==2{goto l
}
ao=0
Fn13876(m,ao,8538097,ao)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
b=F
b:m.G0=e+16
return b
k:base.Wasm_trap_unreachable()
for{}
l:q=0
G=0
at=int32(*_u8(a,uint32(l0)+8))
if at&4!=0{goto m
}
I= *_i32(a,uint32(l0)+16)
aw= *_i32(a,uint32(l0)+12)
J= *_i32(a,uint32(I+(aw|base.I32_wrap_i64(q))<<2))
if J== -1{s=G
goto c
}
K=J
n:n=K+I
bl= *_i64(a,uint32(n)+16)
if bl!=q{goto e
}
ax= *_i32(a,uint32(n)+24)
if ax!=0{goto e
}
g=n
f:t=0
r=1
ay=int32(*_u8(a,uint32(l0)+8))
if ay&4!=0{goto o
}
O= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(O+(aB|base.I32_wrap_i64(r))<<2))
if P== -1{u=t
goto d
}
Q=P
p:o=Q+O
bn= *_i64(a,uint32(o)+16)
if bn!=r{goto g
}
aC= *_i32(a,uint32(o)+24)
if aC!=0{goto g
}
h=o
h:if h!=0{goto q
}
S=t
r:if S==0{goto s
}
U=int32(*_u8(a,uint32(g)+8))
if U==10{goto t
}
v=U
w=g
u:W=v&255
if W==6{goto i
}
if W==8{goto i
}
x=0
Fn13876(m,x,8520710,x)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b=x
goto b
c:g=s
goto f
m:bk=int64(*_u32(a,uint32(l0)+20))
if uint64(q)<uint64(bk){goto v
}
w:g=0
goto f
v:au= *_i32(a,uint32(l0)+16)
H=au+base.I32_wrap_i64(q)<<4
av=int32(*_u8(a,uint32(H)+8))
if av!=0{s=H
goto c
}
goto w
x:s=G
goto c
e:L= *_i32(a,uint32(n)+12)
if L!= -1{K=L
goto n
}
goto x
d:h=u
goto h
o:bm=int64(*_u32(a,uint32(l0)+20))
if uint64(r)<uint64(bm){goto y
}
z:h=0
goto h
y:az= *_i32(a,uint32(l0)+16)
N=az+base.I32_wrap_i64(r)<<4
aA=int32(*_u8(a,uint32(N)+8))
if aA!=0{u=N
goto d
}
goto z
A:u=t
goto d
g:R= *_i32(a,uint32(o)+12)
if R!= -1{Q=R
goto p
}
goto A
q:S=g
goto r
s:T=0
Fn13876(m,T,9426354,T)
a=m.M
aD=m.ExcPending
if aD==0{b=F
goto b
}
a:return 0
t:V= *_i32(a,uint32(g))
aE=int32(*_u8(a,uint32(V)+16))
v=aE
w=V+8
goto u
i:X=int32(*_u8(a,uint32(h)+8))
if X==10{goto B
}
k=h
Z=X
C:if Z&255!=6{goto D
}
if v&255==6{goto E
}
ad= *_i32(a,uint32(w))
*_i32(a,uint32(e)+12)=ad
aY= *_i32(a,uint32(k))
aZ= *_i32(a,uint32(ad)+20)
a0= *_i32(a,uint32(aZ)+60)
z=m.T0[a0].(func(*base.Module,int32,int32,int32)int32)(m,e+12,aY,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if z==0{goto F
}
A= *_i32(a,uint32(e)+12)
a7=int32(*_u8(a,uint32(z)+4))
if a7&16!=0{goto G
}
a8= *_i32(a,uint32(A))
*_i32(a,uint32(A))=a8+1
ae=35652360
af=e+12
H:a9= *_i32(a,uint32(af))
c=z
B=a9
C=ae
I:ag=int32(*_u8(a,uint32(c)))
if ag==2{goto J
}
ai=ag
K:bf= *_i32(a,uint32(c)+44)
aj=l1+bf+3
if ai&255==1{an=aj
goto L
}
ak=aj
M:bg= *_i32(a,uint32(c)+60)
al= *_i32(a,uint32(c)+20)
if uint32(al)<uint32(l1){goto N
}
am=l1
O:an=bg+ak-am
L:E=an<<4
bh= *(*int32)(unsafe.Add(a,_consts[78]))
f= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(bh-f)<uint32(E){goto P
}
*(*int32)(unsafe.Add(a,_consts[79]))=f+E
*_i32(a,uint32(f)+12)=c
*_i32(a,uint32(f)+28)=l1
*_i32(a,uint32(f)+24)=C
*_i32(a,uint32(f)+16)=B
b=f
goto b
B:Y= *_i32(a,uint32(h))
aG=int32(*_u8(a,uint32(Y)+16))
k=Y+8
Z=aG
goto C
D:y=0
Fn13876(m,y,9001292,y)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
b=y
goto b
E:i=0
aI= *_i32(a,uint32(w))
j=Fn12039(m,aI,i,512)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if j==0{b=i
goto b
}
aa= *_i32(a,uint32(k))
ab= *_i32(a,uint32(j)+300)
if ab!=0{goto Q
}
aM=Fn13580(m,j,aa,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
d=aM
R:if d==0{goto S
}
aR=int32(*_u8(a,uint32(d)+4))
if aR&16!=0{c=d
B=j
C=33554432
goto I
}
Fn12077(m,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(d)+6))
if aT&4==0{b=i
goto b
}
p= *_i32(a,uint32(d)+8)
aU=int32(*_u8(a,uint32(p)+4))
if aU&64!=0{goto j
}
aV= *_i32(a,uint32(p))
ac=aV-1
*_i32(a,uint32(p))=ac
if ac!=0{goto j
}
Fn11415(m,p)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
j:Fn13573(m,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
b=i
goto b
Q:aK=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,j,aa)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
d=aK
goto R
S:aO= *(*int32)(unsafe.Add(a,_consts[4]))
if aO!=0{b=i
goto b
}
aP= *_i32(a,uint32(k))
Fn12076(m,j,aP)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b=i
goto b
F:a2= *(*int32)(unsafe.Add(a,_consts[4]))
if a2==0{goto T
}
U:b=0
goto b
T:a3= *_i32(a,uint32(e)+12)
a4= *_i32(a,uint32(a3)+16)
a5= *_i32(a,uint32(k))
Fn12076(m,a4,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto U
G:ae=33554432
af=A+16
goto H
J:D= *_i32(a,uint32(c)+36)
if D&1!=0{goto V
}
ah=D
W:if ah!=0{goto X
}
Fn12102(m,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=int32(*_u8(a,uint32(c)))
ai=be
goto K
V:ba= *(*int32)(unsafe.Add(a,_consts[18]))
bb= *_i32(a,uint32(ba+D))
ah=bb
goto W
X:bc= *_i32(a,uint32(c)+44)
ak=l1+bc+3
goto M
N:am=al
goto O
P:l=Fn12045(m,E)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l)+28)=l1
*_i32(a,uint32(l)+24)=C|262144
*_i32(a,uint32(l)+16)=B
*_i32(a,uint32(l)+12)=c
b=l
goto b
}
func Fn13310(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,ao,c,ap,q,aq,l,r,s,j,t,L,u,f,v,N int32
var w,x,ar,y,z,A,O,P,Q,B,R,C,n,D,E,e int32
var F,b,o,as,g,at,au,av,aw,ax,ay,az,aA,S,aB,T int32
var aC,U,aD,aE,aF,aG,V,W,k,aH,G,H,aI,p,d,X int32
var Y,aJ,Z,h,I,aa,ab,aK,aL,ac,ad,ae,i,aM,af,ag int32
var ah,aN,ai,aj,ak,al,aO,aP,aQ,aR,aS,aT int32
var am,an,J,aU int64
K=0
ao=m.G0
c=ao-16
m.G0=c
am= *_i64(a,uint32(l1)+8)
if am==0{goto i
}
J=am
j:q= *_i32(a,uint32(l0)+16)
aq= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(q+(aq|base.I32_wrap_i64(J))<<2))
if l== -1{goto a
}
r=l+q
s= *_i32(a,uint32(r)+24)
if l1==s{e=s
F=l
b=r
o=K
goto e
}
t=s
u=l
v=r
w=K
j=t
L=u
f=v
N=w
k:if j==0{goto b
}
aU= *_i64(a,uint32(f)+16)
if aU!=J{goto b
}
x= *_i32(a,uint32(j)+16)
ar= *_i32(a,uint32(l1)+16)
if x!=ar{goto b
}
y=0
if x==y{C=y
goto f
}
z=j+20
A=l1+20
O=x
l:P=int32(*_u8(a,uint32(z)))
Q=int32(*_u8(a,uint32(A)))
if P==Q{goto m
}
C=P-Q
f:if C!=0{goto b
}
e=j
F=L
b=f
o=N
e:as=int32(*_u8(a,uint32(b)+8))
if as==12{goto n
}
S= *_i32(a,uint32(e)+4)
if S&64!=0{goto d
}
aB= *_i32(a,uint32(e))
T=aB-1
*_i32(a,uint32(e))=T
if T!=0{goto d
}
if S&128!=0{goto o
}
Fn11415(m,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto g
}
d: *_i32(a,uint32(b)+24)=0
U= *_i32(a,uint32(b)+12)
if o!=0{goto p
}
aD= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(l0)+12)
aF= *_i32(a,uint32(b)+16)
*_i32(a,uint32(aD+(aE|aF)<<2))=U
q:aG= *_i32(a,uint32(l0)+24)
V=1
*_i32(a,uint32(l0)+24)=aG-V
W= *_i32(a,uint32(l0)+20)
k=W-V
if k!=int32(uint32(F)>>5){goto c
}
*_i32(a,uint32(l0)+20)=k
if k==0{d=k
goto h
}
aH= *_i32(a,uint32(l0)+16)
G=k
H=aH+W<<5-56
r:aI=int32(*_u8(a,uint32(H)))
if aI!=0{d=G
goto h
}
p=G-1
*_i32(a,uint32(l0)+20)=p
if p!=0{G=p
H=H-32
goto r
}
d=p
h:X= *_i32(a,uint32(l0)+32)
if uint32(X)<uint32(d){goto s
}
Y=d
t: *_i32(a,uint32(l0)+32)=Y
aJ=int32(*_u8(a,uint32(l0)+10))
if aJ==0{goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[80]))
if Z==0{goto c
}
h= *(*int32)(unsafe.Add(a,_consts[81]))
I=12
aa=Z*I
ab=aa-I
aK=base.I32_div_u_s(ab,I)
if aK&1==0{goto u
}
ae=h
v:if uint32(ab)<12{goto c
}
i=ae
w:aM= *_i32(a,uint32(i))
if l0==aM{goto x
}
y:aN= *_i32(a,uint32(i+12))
if l0==aN{goto z
}
A:al=i+24
if al!=h+aa{i=al
goto w
}
c:aO= *_i32(a,uint32(l0)+48)
if aO!=0{goto B
}
*_i32(a,uint32(b)+8)=0
a:m.G0=c+16
return
i:ap= *_i32(a,uint32(l1)+16)
an=Fn13773(m,l1+20,ap)
a=m.M
*_i64(a,uint32(l1)+8)=an
J=an
goto j
C:e=E
F=n
b=D
o=f
goto e
b:n= *_i32(a,uint32(f)+12)
if n== -1{goto a
}
D=n+q
E= *_i32(a,uint32(D)+24)
if E!=l1{t=E
u=n
v=D
w=f
j=t
L=u
f=v
N=w
goto k
}
goto C
m:B=1
R=O-B
if R!=0{z=z+B
A=A+B
O=R
goto l
}
C=y
goto f
n:g= *_i32(a,uint32(b))
at=int32(*_u8(a,uint32(g)+8))
if at==0{goto a
}
au= *_i32(a,uint32(l0)+48)
if au!=0{goto D
}
*_i32(a,uint32(g)+8)=0
E:aA= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aA|32
goto a
D:av= *_i32(a,uint32(g))
aw= *_i32(a,uint32(g)+4)
ax= *_i32(a,uint32(g)+8)
*_i32(a,uint32(c)+8)=ax
*_i32(a,uint32(g)+8)=0
*_i32(a,uint32(c)+4)=aw
*_i32(a,uint32(c))=av
ay= *_i32(a,uint32(l0)+48)
m.T0[ay].(func(*base.Module,int32))(m,c)
a=m.M
az=m.ExcPending
if az==0{goto E
}
g:return
o:Fn38023(m,e)
a=m.M
goto d
p: *_i32(a,uint32(o)+12)=U
goto q
s:Y=X
goto t
u:aL= *_i32(a,uint32(h))
if l0==aL{goto F
}
G:ae=h+12
goto v
F:ac= *_i32(a,uint32(h)+4)
if uint32(ac)<uint32(d){goto H
}
ad=d
I: *_i32(a,uint32(h)+4)=ad
goto G
H:ad=ac
goto I
x:af=i+4
ag= *_i32(a,uint32(af))
if uint32(ag)<uint32(d){goto J
}
ah=d
K: *_i32(a,uint32(af))=ah
goto y
J:ah=ag
goto K
z:ai=i+16
aj= *_i32(a,uint32(ai))
if uint32(aj)<uint32(d){goto L
}
ak=d
M: *_i32(a,uint32(ai))=ak
goto A
L:ak=aj
goto M
B:aP= *_i32(a,uint32(b))
aQ= *_i32(a,uint32(b)+4)
aR= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=aR
*_i32(a,uint32(b)+8)=0
*_i32(a,uint32(c)+4)=aQ
*_i32(a,uint32(c))=aP
aS= *_i32(a,uint32(l0)+48)
m.T0[aS].(func(*base.Module,int32))(m,c)
a=m.M
aT=m.ExcPending
if aT!=0{goto g
}
goto a
goto a
}
func Fn13930(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,d,K,p,L,c,N,q,r,k,O,P,s,t,u,v int32
var w,Q,R,S,x,T,U,V,y,W,X,Y,Z,l,z,A int32
var B,aa,ab,C,D,b,e,ac,ad,ae,h,af,E,ag,F,ah int32
var ai,i,aj,G,ak,H,al,n,am,an,ao,ap,aq,I,j,ar int32
var o,as,at,au,av,aw,J,f int32
var ax,ay,az int64
_,_,_,_=Y,ab,ao,av
g=m.G0
d=g+ -64
m.G0=d
K=int32(*_u8(a,uint32(l1)+384))
if K!=1{goto d
}
p= *_i32(a,uint32(l1)+396)
if p<0{goto e
}
L= *_i32(a,uint32(l1)+388)
if L!=0{goto e
}
c=Fn11413(m,131092)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
q=131072
*_i32(a,uint32(c)+16)=q
*_i64(a,uint32(c))=0
r=c+20
*_i32(a,uint32(c)+12)=r
*_i32(a,uint32(c)+8)=c
k=Fn14034(m,p,r,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if k<0{goto l
}
*_i32(a,uint32(c)+16)=k
l=c
m:z= *_i32(a,uint32(l))
if z!=0{l=z
goto m
}
A= *_i32(a,uint32(l1)+392)
if A!=0{goto n
}
B=l1+388
o: *_i32(a,uint32(B))=c
*_i32(a,uint32(l1)+392)=l
if k!=0{goto e
}
aa= *_i32(a,uint32(l1)+396)
ab=Fn14042(m,aa)
a=m.M
*_i32(a,uint32(l1)+396)= -1
e:C= *_i32(a,uint32(l1)+388)
if C!=0{goto p
}
o=0
q:as= *_i32(a,uint32(l1)+396)
if 0<=as{J=o
goto f
}
at= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d))=at+20
Fn13927(m,3,8846391,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
az=int64(*_i32(a,uint32(l1)+4))
av=Fn13312(m,l0+16448,az)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if o==0{goto d
}
f= -1
c:m.G0=d- -64
return f
d:f=0
goto c
a:return 0
l:P= *(*int32)(unsafe.Add(a,_consts[82]))
if 2<=P{goto r
}
s:V= *_i32(a,uint32(c)+4)
if V!=0{goto g
}
y= *_i32(a,uint32(c)+8)
if y==c{goto g
}
Fn38023(m,y)
a=m.M
g:Fn38023(m,c)
a=m.M
W= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+32)=W+20
Fn13927(m,3,8846391,g+-32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
ax=int64(*_i32(a,uint32(l1)+4))
Y=Fn13312(m,l0+16448,ax)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f= -1
goto c
r:s= *(*int32)(unsafe.Add(a,_consts[37]))
t= *(*int32)(unsafe.Add(a,_consts[83]))
if t==0{goto t
}
v=t
u:if uint32(s)<=76{goto v
}
w=0
w:Q=int32(*_u16(a,uint32(w<<1)+uint32(_consts[84])))
R= *_i32(a,uint32(v)+20)
S=Fn37851(m,Q+26781896,R)
a=m.M
x=Fn11493(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(d)+48)=x
Fn13927(m,2,8635152,g+-16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn38023(m,x)
a=m.M
goto s
t:u=28255024
*(*int32)(unsafe.Add(a,_consts[83]))=u
v=u
goto u
v:w=s
goto w
n:B=A
goto o
f:if J!=0{f= -1
goto c
}
goto d
p:D= *_i32(a,uint32(l1)+4)
b=C
h:e= *_i32(a,uint32(b))
ac= *_i32(a,uint32(b)+4)
switch ac{case 0:goto x
case 1:goto y
default:}
if e!=0{b=e
goto h
}
i:j=0
j:ar= *_i32(a,uint32(l1)+388)
if ar!=0{J=j
goto f
}
o=j
goto q
z:I=0
*_i32(a,uint32(l1)+392)=I
j=I
goto j
b:Fn38023(m,b)
a=m.M
*_i32(a,uint32(l1)+388)=e
if e!=0{b=e
goto h
}
goto z
A: *_i32(a,uint32(b)+16)=E-h
aq= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aq+h
goto i
k:n= *(*int32)(unsafe.Add(a,_consts[37]))
switch n{case 0,6:j=base.B2i32(n!=0)&base.B2i32(n!=6)
goto j
default:}
am= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(d)+16)=am+20
Fn13927(m,3,8846391,g+-48)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ay=int64(*_i32(a,uint32(l1)+4))
ao=Fn13312(m,l0+16448,ay)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f= -1
goto c
y:ah= *_i32(a,uint32(b)+8)
ai= *_i32(a,uint32(b)+12)
i=Fn14035(m,D,ah,ai,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if i<0{goto k
}
G= *_i32(a,uint32(b)+12)
if i==G{goto B
}
*_i32(a,uint32(b)+12)=G-i
al= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=al+i
goto i
x:ad= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(b)+16)
h=Fn14035(m,D,ad,ae,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if h<0{goto k
}
E= *_i32(a,uint32(b)+16)
if E!=h{goto A
}
ag= *_i32(a,uint32(b)+4)
if ag!=0{goto b
}
F= *_i32(a,uint32(b)+8)
if F==b{goto b
}
Fn38023(m,F)
a=m.M
goto b
B:ak= *_i32(a,uint32(b)+4)
if ak!=0{goto b
}
H= *_i32(a,uint32(b)+8)
if H==b{goto b
}
Fn38023(m,H)
a=m.M
goto b
}
func Fn14204(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var q,aB,b,aC,I,aD,aE,aF,r,J,g,f,K,aG,h,L int32
var s,N,aH,O,t,u,P,aI,Q,aJ,R,S,v,T,U,V int32
var W,aK,w,X,Y,i,Z,aa,aL,ab,x,ac,ad,ae,af,ag int32
var ah,ai,y,j,c,z,aj,ak,al,am,an,A,k,l,ao,ap int32
var aq,d,aM,B,ar,as,aN,at,aO,C,D,aP,au,av,aQ,aR int32
var aw int32
var e,ax,n,E,F,ay,G,az,H,o,aS,aA,p,aT,aU,aV int64
var aW int64
_=aK
q=0
aB=m.G0
b=aB-16
m.G0=b
if 2147483576<=uint64(l2){goto b
}
if 2147483548<=uint64(l2){goto b
}
aC=base.I32_div_u_s(base.I32_wrap_i64(l2),int32(28))
I=Fn31610(m,b,aC+2)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if I!=0{goto f
}
if l2==0{goto g
}
r= *_i32(a,uint32(b)+12)
J=l1+2492
e=l2
ax=0
g=q
f=q
h:K= *_i32(a,uint32(l1)+2496)
if K==624{goto i
}
v=K
j: *_i32(a,uint32(l1)+2496)=v+1
T= *_i32(a,uint32(l1+v<<2))
U=int32(uint32(T)>>11)^T
V=U<<7&-1658038656^U
W=V<<15&-272236544^V
n=32
aK=base.B2i32(uint64(e)<uint64(n))
if uint64(e)<uint64(n){goto k
}
E=n
l:w=base.I32_wrap_i64(E)
X= -1
if uint64(e)<uint64(n){goto m
}
Y=X
n:F=base.I64_extend_i32_u((int32(uint32(W)>>18)^W)&Y)<<(uint(base.I64_extend_i32_u(g))%64)|ax
ay=e-E
i=w+g
if i<28{goto o
}
Z=28
aa=w+g-Z
aL=base.I32_div_u_s(aa,Z)
ab=(aL+1)&3
if ab==0{goto p
}
x=r+f<<2
ac=ab
G=F
ad=i
ae=f
q: *_i32(a,uint32(x))=base.I32_wrap_i64(G)&268435455
af=ad-28
az=int64(uint64(G)>>28)
ag=1
ah=ae+ag
ai=ac-ag
if ai!=0{x=x+4
ac=ai
G=az
ad=af
ae=ah
goto q
}
H=az
y=af
j=ah
r:if uint32(aa)<84{p=H
A=y
k=j
goto c
}
c=r+j<<2
o=H
z=y
aj=j
s: *_i32(a,uint32(c+12))=0
aS=int64(uint64(o)>>56)
*_u32(a,uint32(c+8))=uint32(aS)
ak=268435455
*_i32(a,uint32(c))=base.I32_wrap_i64(o)&ak
al=4
*_i32(a,uint32(c+al))=base.I32_wrap_i64(int64(uint64(o)>>28))&ak
am=z-112
an=aj+al
aA=0
if 139<z{c=c+16
o=aA
z=am
aj=an
goto s
}
p=aA
A=am
k=an
c:if ay!=0{e=ay
ax=p
g=A
f=k
goto h
}
l=k
ao=r
ap=base.I32_wrap_i64(p)
t:aq=ao+l<<2
*_i32(a,uint32(aq))=ap
d=l+1
aM= *_i32(a,uint32(b))
if d<aM{goto u
}
v:at=0
*_i32(a,uint32(b)+8)=at
*_i32(a,uint32(b))=d
if at<d{goto w
}
if d!=0{goto d
}
e: *_i32(a,uint32(b)+8)=0
d:aT= *_i64(a,uint32(l0)+8)
aU= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+8)=aU
aV= *_i64(a,uint32(l0))
aW= *_i64(a,uint32(b))
*_i64(a,uint32(l0))=aW
*_i64(a,uint32(b))=aV
*_i64(a,uint32(b)+8)=aT
Fn31597(m,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
m.G0=b+16
return
b:Fn14151(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
f:if I!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:aF= *_i32(a,uint32(b)+12)
l=q
ao=aF
ap=0
goto t
i:aG= *_i32(a,uint32(l1))
h=l1
L=aG
s=0
x:if uint32(s)<227{goto y
}
N= -908
z:aH= *_i32(a,uint32(h+N))
O=h+4
t= *_i32(a,uint32(O))
u=1
*_i32(a,uint32(h))=aH^int32(uint32(L&-2147483648|t&2147483646)>>(uint(u)%32))^(0-t&u)&-1727483681
P=s+u
if P!=623{h=O
L=t
s=P
goto x
}
aI= *_i32(a,uint32(l1+1584))
Q= *_i32(a,uint32(l1))
aJ= *_i32(a,uint32(J))
R=1
S=0
*_i32(a,uint32(J))=aI^int32(uint32(Q&2147483646|aJ&-2147483648)>>(uint(R)%32))^(S-Q&R)&-1727483681
v=S
goto j
y:N=1588
goto z
k:E=e
goto l
m:Y=int32(int64(int32(-1)<<(uint(w)%32))^int64(X))
goto n
o:p=F
A=i
k=f
goto c
p:H=F
y=i
j=f
goto r
u:B=aq+4
ar=d
A: *_i32(a,uint32(B))=0
as=ar+1
aN= *_i32(a,uint32(b))
if as<aN{B=B+4
ar=as
goto A
}
goto v
w:aw=2
aO= *_i32(a,uint32(b)+12)
C=aO+d<<(uint(aw)%32)-4
D=l+aw
B:aP= *_i32(a,uint32(C))
if aP!=0{goto d
}
*_i32(a,uint32(b))=D-2
au=1
av=D-au
if au<av{C=C-4
D=av
goto B
}
goto e
goto e
}
func Fn16038(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,b,A,d,f,ad,B,g,h,ae,C,D,q,E,r,F int32
var G,i,s,af,ag,ah,t,ai,H,aj,ak,al,am,an,ao,e int32
var ap,k,aq,I,ar,as,at,au,u,av,aw,v,ax,J,ay,l int32
var az,aA,aB,aC,aD,aE,K,aF,aG,aH,w,L,N,aI,aJ,x int32
var O,aK,P,aL,aM,Q,n,R,S,aN,aO,aP,aQ,T,aR,aS int32
var aT,aU,U,aV,aW,y,V,z,W,aX,aY,X,aZ,Y,a0,j int32
var a1,Z,a2,a3,a4,a5,a6,aa,a7,a8,o,p,a9,ba,bb,bc int32
var c,bd,be,bf,ab int32
ac=m.G0
b=ac-16
m.G0=b
if l2==0{goto o
}
*_i32(a,uint32(l0)+108)=l1
A=0
*_i32(a,uint32(l2))=A
d= *_i32(a,uint32(l1)+20)
if d==A{goto p
}
f=d
q:ad=int32(*_u8(a,uint32(f)))
B=ad-9
if 23<uint32(B){goto d
}
if int32(1)<<(uint(B)%32)&8388627==0{goto d
}
f=f+1
goto q
e:m.G0=b+16
return ab
o:ab= -1
goto e
b:bd= *_i32(a,uint32(l0)+100)
be= *_i32(a,uint32(l0)+96)
bf= *_i32(a,uint32(bd+be<<2))
*_i32(a,uint32(l0)+108)=bf
ab=c
goto e
f:p=0
Fn15893(m,l0,1851,p,J,8719020,o,p,p,p)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if o!=0{goto r
}
g:bc= *_i32(a,uint32(l0)+52)
c=bc
goto b
h:a7=Fn15592(m,aa,9542285)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
o=a7
goto f
i:W=0
*_i32(a,uint32(b)+12)=W
Fn15903(m,b+12,l0,W)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+12)
X=Fn15592(m,aY,8731323)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(b)+12)=X
Y=Fn15592(m,X,9822789)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+12)=Y
j=0
Fn15894(m,l0,2,1852,j,j,Y,V,j,j,j)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Z= *_i32(a,uint32(b)+12)
if Z!=0{goto s
}
t:if z!=0{goto u
}
v: *_i32(a,uint32(l2))=0
a6= *_i32(a,uint32(l0)+52)
c=a6
goto b
j:V=y
z=y
goto i
k:aV=Fn15592(m,U,9542285)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
y=aV
goto j
l:if s!= -1{goto w
}
Fn15891(m,l0,8731642,9573436)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
c= -1
goto b
p:s= -1
goto l
d:g=1
h=Fn15204(m,f,-1,g)
a=m.M
if h==0{i=g
goto c
}
if f==h{i=g
goto c
}
ae=int32(*_u8(a,uint32(h)))
if ae==58{goto x
}
E=h
y:r=E
z:F=int32(*_u8(a,uint32(r)))
G=F-9
if 23<uint32(G){goto m
}
if int32(1)<<(uint(G)%32)&8388627==0{goto m
}
r=r+1
goto z
c:s=i
goto l
x:C=1
D=h+C
q=Fn15204(m,D,-1,C)
a=m.M
if q==0{i=g
goto c
}
if D==q{i=g
goto c
}
E=q
goto y
m:i=base.B2i32(F&255!=0)
goto c
w:if 0<s{goto A
}
t=Fn15347(m,d,b+8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
H= *_i32(a,uint32(l0)+156)
if t==0{goto B
}
al=Fn15102(m,H,t,-1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[85]))
m.T0[an].(func(*base.Module,int32))(m,t)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=al
C:ap= *_i32(a,uint32(b)+8)
k=Fn15896(m,l0,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
I= *_i32(a,uint32(b)+8)
if I==0{goto n
}
ar= *(*int32)(unsafe.Add(a,_consts[85]))
m.T0[ar].(func(*base.Module,int32))(m,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if k!=0{goto n
}
at=Fn16054(m,21)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
u=0
Fn15893(m,l0,1824,0,at,8924995,d,u,u,u)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c=2
goto b
A:af=Fn16054(m,21)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn15899(m,l0,1824,0,d,af)
a=m.M
ah=m.ExcPending
if ah==0{c=1
goto b
}
a:return 0
B:aj=Fn15102(m,H,d,-1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
e=aj
goto C
n:aw= *_i32(a,uint32(l0)+20)
v=Fn15938(m,aw,e,k)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l2))=v
if v==0{goto D
}
w=0
if l3==w{c=w
goto b
}
L= *_i32(a,uint32(l3)+48)
if L&2048==0{goto E
}
F:x=2
G:O= *_i32(a,uint32(l3)+28)
if L&4096==0{goto H
}
I:P=x|1
J:aL=Fn16027(m,l0,v,O,P)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{c=w
goto b
}
Q= *_i32(a,uint32(l2))
n= *_i32(a,uint32(Q)+8)
R= *_i32(a,uint32(Q)+112)
if R==0{goto K
}
aN=Fn15578(m,8391101)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn15592(m,aN,R)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
T=Fn15592(m,aP,8390771)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if n==0{U=T
goto k
}
aS=Fn15592(m,T,n)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
y=aS
goto j
D:J=Fn16054(m,21)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if k==0{goto L
}
aB=Fn15578(m,8391101)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn15592(m,aB,k)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
K=Fn15592(m,aD,8390771)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if e==0{aa=K
goto h
}
aG=Fn15592(m,K,e)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
o=aG
goto f
L:if e==0{goto M
}
l=0
Fn15893(m,l0,1851,l,J,8719020,e,l,l,l)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(l0)+52)
c=aA
goto b
M:aa=0
goto h
E:N=0
aI= *_i32(a,uint32(l3)+28)
aJ=int32(*_u8(a,uint32(aI)+50))
if aJ&4==N{x=N
goto G
}
goto F
H:aK=int32(*_u8(a,uint32(O)+50))
if aK&8==0{P=x
goto J
}
goto I
K:S=0
if n!=0{V=n
z=S
goto i
}
U=S
goto k
s:a2= *(*int32)(unsafe.Add(a,_consts[85]))
m.T0[a2].(func(*base.Module,int32))(m,Z)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto t
u:a4= *(*int32)(unsafe.Add(a,_consts[85]))
m.T0[a4].(func(*base.Module,int32))(m,z)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto v
r:ba= *(*int32)(unsafe.Add(a,_consts[85]))
m.T0[ba].(func(*base.Module,int32))(m,o)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto g
goto g
}
func Fn16563(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,aj,ak,O,al,am,an,ao,b,ap,d,e,o,x,P,aq int32
var ar,as,at,au,Q,y,av,aw,z,ax,ay,R,az,aA,S,aB int32
var aC,p,q,D,r,aD,aE,T,aF,aG,c,aH,f,g,U,aI int32
var V,aJ,W,aK,aL,X,aM,aN,aO,A,h,i,s,B,Y,aP int32
var E,t,F,G,Z,j,aa,u,ab,ac,aQ,aR,k,l,v,C int32
var ad,aS,H,w,I,J,ae,n,af,aT int32
var K,aU,ag,ah,L,aV,aW,aX,N,aY,aZ,a0 int64
ai=m.G0
aj=m.G4
if ai-aj<65536{goto r
}
ak=m.G0
m.G0=ak-32
O= *_i32(a,uint32(l1)+800)
*_i32(a,uint32(l1)+800)=O+1
if O<=0{goto b
}
al= *_i32(a,uint32(l0)+604)
am= *_i32(a,uint32(al))
if base.B2i32(am==1)==0{goto s
}
ao= *_i32(a,uint32(l0)+24)
b=Fn18714(m,ao,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if b==0{goto l
}
if l1==b{goto l
}
d= *_i32(a,uint32(b)+796)
if d==0{goto m
}
e= *_i32(a,uint32(b)+792)
if e==0{goto m
}
o=l0+32
x=l0+36
if x==d{goto t
}
if o==e{goto u
}
*_i32(a,uint32(d)+792)=e
aq= *_i32(a,uint32(b)+792)
*_i32(a,uint32(aq)+796)=d
c: *_i32(a,uint32(b)+796)=0
*_i64(a,uint32(b)+788)=0
m:Fn16556(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
y=0
n:av=int32(*_u8(a,uint32(l0)+41))
if av&4!=0{goto v
}
w:if y==0{goto x
}
Fn16556(m,y)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
d:aT=m.G0
m.G0=aT+32
return
r:base.Wasm_trap_unreachable()
for{}
y:k= *_i32(a,uint32(l1)+796)
if k==0{goto o
}
l= *_i32(a,uint32(l1)+792)
if l==0{goto o
}
v=l0+32
C=l0+36
if C==k{goto z
}
if l==v{goto A
}
*_i32(a,uint32(k)+792)=l
aS= *_i32(a,uint32(l1)+792)
*_i32(a,uint32(aS)+796)=k
e: *_i32(a,uint32(l1)+796)=0
*_i64(a,uint32(l1)+788)=0
o:H=l0+32
w= *_i32(a,uint32(l0)+32)
if w==0{goto B
}
N= *_i64(a,uint32(l1)+704)
aY= *_i64(a,uint32(w)+704)
if uint64(aY)<=uint64(N){goto C
}
I=l0+36
J= *_i32(a,uint32(l0)+36)
aZ= *_i64(a,uint32(J)+704)
if uint64(N)<uint64(aZ){goto D
}
ae=w
E:n= *_i32(a,uint32(ae)+796)
if n==I{goto F
}
a0= *_i64(a,uint32(n)+704)
if uint64(N)<uint64(a0){ae=n
goto E
}
*_i32(a,uint32(l1)+796)=n
af= *_i32(a,uint32(n)+792)
*_i32(a,uint32(l1)+792)=af
*_i32(a,uint32(af)+796)=l1
*_i32(a,uint32(n)+792)=l1
F: *_i32(a,uint32(l1)+788)=l0
f:goto d
b:goto d
s:Fn16556(m,l1)
a=m.M
an=m.ExcPending
if an==0{goto d
}
a:return
l:if b!=0{y=b
goto n
}
as= *_i32(a,uint32(l0)+24)
at=Fn18716(m,as,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto G
}
Q=l1
H:y=Q
goto n
t:if o!=e{*_i32(a,uint32(e)+796)=x
*_i32(a,uint32(x))=e
goto c
}
P=0
*_i32(a,uint32(x))=P
*_i32(a,uint32(o))=P
goto c
u: *_i32(a,uint32(d)+792)=o
*_i32(a,uint32(o))=d
goto c
G:Q=0
goto H
v:K=Fn19039(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i64(a,uint32(l1)+696)=K
aU= *_i64(a,uint32(l1)+688)
ag=K+aU
if uint64(ag)<uint64(K){goto I
}
ah=ag
J: *_i64(a,uint32(l1)+704)=ah
goto w
I:ah= -1
goto J
g:h= *_i32(a,uint32(l1)+796)
if h==0{goto p
}
i= *_i32(a,uint32(l1)+792)
if i==0{goto p
}
s=l0+32
B=l0+36
if B==h{goto K
}
if i==s{goto L
}
*_i32(a,uint32(h)+792)=i
aP= *_i32(a,uint32(l1)+792)
*_i32(a,uint32(aP)+796)=h
h: *_i32(a,uint32(l1)+796)=0
*_i64(a,uint32(l1)+788)=0
p:E=l0+32
t= *_i32(a,uint32(l0)+32)
if t==0{goto M
}
L= *_i64(a,uint32(l1)+704)
aV= *_i64(a,uint32(t)+704)
if uint64(aV)<=uint64(L){goto N
}
F=l0+36
G= *_i32(a,uint32(l0)+36)
aW= *_i64(a,uint32(G)+704)
if uint64(L)<uint64(aW){goto O
}
Z=t
P:j= *_i32(a,uint32(Z)+796)
if j==F{goto Q
}
aX= *_i64(a,uint32(j)+704)
if uint64(L)<uint64(aX){Z=j
goto P
}
*_i32(a,uint32(l1)+796)=j
aa= *_i32(a,uint32(j)+792)
*_i32(a,uint32(l1)+792)=aa
*_i32(a,uint32(aa)+796)=l1
*_i32(a,uint32(j)+792)=l1
Q: *_i32(a,uint32(l1)+788)=l0
i:if A==0{goto b
}
u=A
R:ab= *_i32(a,uint32(u)+796)
*_i32(a,uint32(u)+796)=0
ac= *_i32(a,uint32(l0)+60)
if ac!=0{goto S
}
T:Fn16556(m,u)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if ab!=0{u=ab
goto R
}
goto b
j:A=D
goto g
U: *_i32(a,uint32(r)+664)=1
goto j
x:z=0
ax=Fn16463(m,l0,43,z,z)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<=0{goto y
}
R=0
az=Fn16463(m,l0,20,R,R)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
S=0
aB=Fn16463(m,l0,43,S,S)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if az<aB{A=z
goto g
}
p=l0+32
q=l0+36
D=z
V:r= *_i32(a,uint32(q))
if r==0{goto j
}
aD= *_i32(a,uint32(r)+584)
if aD==0{goto j
}
aE= *_i32(a,uint32(l0)+24)
T=Fn18716(m,aE,r)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if T==0{goto U
}
aG= *_i32(a,uint32(l0)+24)
c=Fn18715(m,aG,T)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f= *_i32(a,uint32(c)+796)
if f==0{goto q
}
g= *_i32(a,uint32(c)+792)
if g==0{goto q
}
if f==q{goto W
}
if p==g{goto X
}
*_i32(a,uint32(f)+792)=g
aI= *_i32(a,uint32(c)+792)
*_i32(a,uint32(aI)+796)=f
k: *_i32(a,uint32(c)+796)=0
*_i64(a,uint32(c)+788)=0
q:V=1
*_i32(a,uint32(r)+664)=V
aJ= *_i32(a,uint32(l0)+100)
*_i32(a,uint32(l0)+100)=aJ+V
*_i32(a,uint32(c)+796)=D
W=0
aK=Fn16463(m,l0,20,W,W)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
X=0
aM=Fn16463(m,l0,43,X,X)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM<=aK{D=c
goto V
}
A=c
goto g
W:if p!=g{*_i32(a,uint32(g)+796)=q
*_i32(a,uint32(q))=g
goto k
}
U=0
*_i32(a,uint32(q))=U
*_i32(a,uint32(p))=U
goto k
X: *_i32(a,uint32(f)+792)=p
*_i32(a,uint32(p))=f
goto k
K:if i!=s{*_i32(a,uint32(i)+796)=B
*_i32(a,uint32(B))=i
goto h
}
Y=0
*_i32(a,uint32(B))=Y
*_i32(a,uint32(s))=Y
goto h
L: *_i32(a,uint32(h)+792)=s
*_i32(a,uint32(s))=h
goto h
M: *_i32(a,uint32(l0)+36)=l1
*_i32(a,uint32(l0)+32)=l1
*_i32(a,uint32(l1)+792)=E
*_i32(a,uint32(l1)+796)=l0+36
*_i32(a,uint32(l1)+788)=l0
goto i
N: *_i32(a,uint32(t)+792)=l1
*_i32(a,uint32(l1)+796)=t
*_i32(a,uint32(E))=l1
*_i32(a,uint32(l1)+792)=E
*_i32(a,uint32(l1)+788)=l0
goto i
O: *_i32(a,uint32(G)+796)=l1
*_i32(a,uint32(l1)+792)=G
*_i32(a,uint32(F))=l1
*_i32(a,uint32(l1)+796)=F
*_i32(a,uint32(l1)+788)=l0
goto i
S:m.T0[ac].(func(*base.Module,int32,int32))(m,l0,u)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto T
z:if l!=v{*_i32(a,uint32(l)+796)=C
*_i32(a,uint32(C))=l
goto e
}
ad=0
*_i32(a,uint32(C))=ad
*_i32(a,uint32(v))=ad
goto e
A: *_i32(a,uint32(k)+792)=v
*_i32(a,uint32(v))=k
goto e
B: *_i32(a,uint32(l0)+36)=l1
*_i32(a,uint32(l0)+32)=l1
*_i32(a,uint32(l1)+792)=H
*_i32(a,uint32(l1)+796)=l0+36
*_i32(a,uint32(l1)+788)=l0
goto f
C: *_i32(a,uint32(w)+792)=l1
*_i32(a,uint32(l1)+796)=w
*_i32(a,uint32(H))=l1
*_i32(a,uint32(l1)+792)=H
*_i32(a,uint32(l1)+788)=l0
goto f
D: *_i32(a,uint32(J)+796)=l1
*_i32(a,uint32(l1)+792)=J
*_i32(a,uint32(I))=l1
*_i32(a,uint32(l1)+796)=I
*_i32(a,uint32(l1)+788)=l0
goto f
}
func Fn16630(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,g,ap,H,e,n,I,J,K,L,aq,j,w,k,ar int32
var N,o,x,as,y,at,O,P,au,Q,p,z,av,A,aw,R int32
var S,ax,T,U,ay,V,q,W,az,X,aA,Y,r,B,aB,C int32
var aC,Z,aa,aD,ab,s,D,aE,E,aF,ac,ad,aG,ae,aH,aI int32
var af,aJ,ag,ah,aK,ai,aL,aM,aN,t,u,F,f,aO,aP,aQ int32
var aR,aj,aS,h,ak,aT,aU,aV,al,l,v,i,aW,am,aX,G int32
var an,aY,ao,b int32
d=0
c=m.G0
g=c+ -64
m.G0=g
*_i32(a,uint32(g)+12)=d
*_i32(a,uint32(g)+8)=d
if l0==d{b=d
goto a
}
ap= *_i32(a,uint32(l2))
if ap==62{b=d
goto a
}
H=int32(*_u8(a,uint32(l0)))
e=base.B2i32(H==63)
n=l1-e
if 39<n{b=d
goto a
}
if n!=0{goto g
}
h:I=c+ -48
J=0
*_u8(a,uint32(I+n))=uint8(J)
K=43
L=Fn37989(m,I,K)
a=m.M
aq=int32(*_u8(a,uint32(L)))
if aq==K{goto i
}
j=J
j:if j==0{goto k
}
ai=0
*_u8(a,uint32(j))=uint8(ai)
aL=int32(*_u8(a,uint32(j)+1))
if aL==ai{b=d
goto a
}
Fn16631(m,c+-52,c+-56,c+-48)
a=m.M
aM=m.ExcPending
if aM!=0{goto d
}
Fn16631(m,c+-52,c+-56,j+1)
a=m.M
aN=m.ExcPending
if aN!=0{goto d
}
t= *_i32(a,uint32(g)+12)
if t==0{goto l
}
u= *_i32(a,uint32(g)+8)
if u==0{goto m
}
F= *_i32(a,uint32(l2)+128)
if F!=0{goto n
}
f=d
o:aO= *_i32(a,uint32(f)+uint32(_consts[86]))
if u==aO{goto p
}
q:if f==1800{goto r
}
aQ= *_i32(a,uint32(f)+uint32(_consts[87]))
if u==aQ{goto s
}
t:f=f+120
goto o
a:m.G0=g- -64
return b
g:base.MemoryCopy(m,c+-48,l0+base.B2i32(H==63),n)
goto h
c:b=1
goto a
b:v=1
i= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=i+v
aW=int32(*_u16(a,uint32(l)+8))
*_u16(a,uint32(l2+i<<(uint(v)%32))+4)=uint16(aW)
if i==0{b=v
goto a
}
am=l2+4
aX=int32(*_u16(a,uint32(am+i<<1)))
G=am
an=i
u:aY=int32(*_u16(a,uint32(G)))
if aX!=aY{goto v
}
*_i32(a,uint32(l2))=i
goto c
n:aj= *_i32(a,uint32(F)+960)
if aj==0{goto w
}
aS= *_i32(a,uint32(F)+968)
h=aS
ak=aj
x:aT= *_i32(a,uint32(h+12))
if aT!=u{goto e
}
aU= *_i32(a,uint32(h+20))
if aU!=t{goto e
}
aV= *_i32(a,uint32(h+36))
if aV!=0{l=h
goto b
}
goto c
y:l=f+24120160
goto b
f:l=k+24120160
goto b
i:j=L
goto j
k:w= *_i32(a,uint32(l2)+128)
if w==0{goto z
}
ay= *_i32(a,uint32(w)+960)
if ay==0{goto A
}
V=w
q=d
W=0
B:az= *_i32(a,uint32(V)+968)
X=az+q
aA= *_i32(a,uint32(X))
Y= *_i32(a,uint32(X+4))
if Y!=0{goto C
}
D:s=c+ -48
D=aA
E:aE=int32(*_i8(a,uint32(s)))
E=Fn18778(m,aE)
a=m.M
aF=int32(*_i8(a,uint32(D)))
ac=Fn18778(m,aF)
a=m.M
if E!=ac{ae=ac
goto F
}
ad=1
aG=int32(*_u8(a,uint32(s)))
if aG!=0{s=s+ad
D=D+ad
goto E
}
ae=E
F:if E-ae!=0{goto G
}
H:aH= *_i32(a,uint32(l2)+128)
aI= *_i32(a,uint32(aH)+968)
af=aI+q
aJ= *_i32(a,uint32(af+36))
if aJ!=0{l=af
goto b
}
goto c
z:k=d
I:ar= *_i32(a,uint32(k)+uint32(_consts[88]))
N= *_i32(a,uint32(k)+uint32(_consts[89]))
if N!=0{goto J
}
K:p=c+ -48
z=ar
L:av=int32(*_i8(a,uint32(p)))
A=Fn18778(m,av)
a=m.M
aw=int32(*_i8(a,uint32(z)))
R=Fn18778(m,aw)
a=m.M
if A!=R{T=R
goto M
}
S=1
ax=int32(*_u8(a,uint32(p)))
if ax!=0{p=p+S
z=z+S
goto L
}
T=A
M:if A-T==0{goto f
}
U=k+60
if U!=1860{k=U
goto I
}
b=e
goto a
J:o=c+ -48
x=N
N:as=int32(*_i8(a,uint32(o)))
y=Fn18778(m,as)
a=m.M
at=int32(*_i8(a,uint32(x)))
O=Fn18778(m,at)
a=m.M
if y!=O{Q=O
goto O
}
P=1
au=int32(*_u8(a,uint32(o)))
if au!=0{o=o+P
x=x+P
goto N
}
Q=y
O:if y-Q==0{goto f
}
goto K
A:b=e
goto a
P:b=e
goto a
G:ag=W+1
ah= *_i32(a,uint32(l2)+128)
aK= *_i32(a,uint32(ah)+960)
if uint32(ag)<uint32(aK){V=ah
q=q+60
W=ag
goto B
}
goto P
C:r=c+ -48
B=Y
Q:aB=int32(*_i8(a,uint32(r)))
C=Fn18778(m,aB)
a=m.M
aC=int32(*_i8(a,uint32(B)))
Z=Fn18778(m,aC)
a=m.M
if C!=Z{ab=Z
goto R
}
aa=1
aD=int32(*_u8(a,uint32(r)))
if aD!=0{r=r+aa
B=B+aa
goto Q
}
ab=C
R:if C-ab==0{goto H
}
goto D
d:return 0
l:b=e
goto a
m:b=e
goto a
S:l=f+24120220
goto b
p:aP= *_i32(a,uint32(f)+uint32(_consts[90]))
if aP==t{goto y
}
goto q
r:b=e
goto a
s:aR= *_i32(a,uint32(f)+uint32(_consts[91]))
if aR==t{goto S
}
goto t
w:b=e
goto a
T:b=e
goto a
e:al=ak-1
if al!=0{h=h+60
ak=al
goto x
}
goto T
v:ao=an-1
if ao!=0{G=G+2
an=ao
goto u
}
b=v
goto a
}
func Fn16797(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,ae,b,af,ag,ah,C,ai,aj,ak,D,al,am,an,E,ao int32
var ap,aq,F,ar,s,G,as,at,au,H,av,j,k,aw,ax,I int32
var J,ay,az,aA,aB,aC,aD,aE,aF,aG,K,L,N,aH,t,u int32
var O,e,f,o,aI,v,aJ,P,p,Q,R,S,aK,q,T,aL int32
var U,l,w,aM,aN,aO,V,x,r,aP,y,W,aQ,X,g,aR int32
var aS,aT,d,aU,aV,aW,aX,aY,aZ,a0,a1,a2,a3,h,i,Y int32
var a4,Z,aa,ab,a5,a6,a7,a8,a9,ba,ac,bb,bc,z,bd,be int32
var bf,bg,ad,bh,bi,bj,A,bk,bl,bm,B,bn,c int32
n=0
ae=m.G0
b=ae-32
m.G0=b
*_i32(a,uint32(b)+28)=n
*_i32(a,uint32(b)+24)=n
af= *_i32(a,uint32(l0)+12)
ag= *_i32(a,uint32(af)+116)
ah= *_i32(a,uint32(ag)+40)
C=Fn16940(m,l0,b+20,b+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if C!=0{goto j
}
am= *_i32(a,uint32(b)+20)
an= *_i32(a,uint32(b)+16)
E=Fn16796(m,l0,1,am,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+20)
aq= *_i32(a,uint32(b)+16)
F=Fn16796(m,l0,0,ap,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if E|F!=0{goto h
}
s= *_i32(a,uint32(b)+16)
if ah&8!=0{goto k
}
if s<772{c=2
goto b
}
h:if l2!=128{goto d
}
as= *_i32(a,uint32(l0)+60)
if as!=0{goto d
}
at= *_i32(a,uint32(l0)+2284)
if at==0{goto d
}
au= *_i32(a,uint32(l0)+2436)
if au!=0{goto d
}
H=Fn16749(m,l0,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if uint32(H)<2{c=H
goto b
}
d:j=b+28
k=b+24
aw= *_i32(a,uint32(l0)+1784)
ax=int32(*_u16(a,uint32(aw)+18))
switch ax&3-1{case 0:goto l
case 1:goto m
case 2:goto n
default:}
I= *_i32(a,uint32(l0)+2160)
if I==0{goto o
}
*_i32(a,uint32(j))=I
aA= *_i32(a,uint32(l0)+2156)
*_i32(a,uint32(k))=aA
e:aB=Fn18870(m,l1,10,2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{goto f
}
aD=Fn18859(m,l1,2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto f
}
aF=Fn18859(m,l1,2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto f
}
K=1
L= *_i32(a,uint32(l1)+20)
if L==0{goto p
}
*_i32(a,uint32(L)+16)=K
N=1
q:if N==0{goto f
}
aH= *_i32(a,uint32(b)+24)
if aH!=0{goto r
}
aa=K
ab=1
s:a5=Fn18860(m,l1)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5!=0{goto t
}
u:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if aa!=0{goto v
}
Fn17929(m,9121362,365,8558510)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
z=0
Fn16899(m,l0,80,786691,z,z)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
c=z
b:m.G0=b+32
return c
a:return 0
j:Fn17928(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17929(m,9121362,308,8558510)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
D=0
Fn16899(m,l0,80,C,D,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=n
goto b
k:G=2
if s==256{c=G
goto b
}
if s<=65276{goto h
}
c=G
goto b
m: *_i32(a,uint32(j))=24119626
*_i32(a,uint32(k))=1
goto e
l: *_i32(a,uint32(j))=24119624
*_i32(a,uint32(k))=1
goto e
n: *_i32(a,uint32(j))=24119624
*_i32(a,uint32(k))=2
goto e
o:J= *_i32(a,uint32(l0)+4)
ay= *_i32(a,uint32(J)+400)
*_i32(a,uint32(j))=ay
az= *_i32(a,uint32(J)+396)
*_i32(a,uint32(k))=az
goto e
w:Fn17928(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn17929(m,9121362,353,8558510)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
B=0
Fn16899(m,l0,80,786691,B,B)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
c=B
goto b
f:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9121362,335,8558510)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
A=0
Fn16899(m,l0,80,786691,A,A)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
c=A
goto b
p:N=0
goto q
r:t=0
u=t
O=t
e=t
f=n
x:o=0
*_i32(a,uint32(b)+12)=o
aI= *_i32(a,uint32(b)+28)
v=int32(*_u16(a,uint32(aI+u)))
aJ= *_i32(a,uint32(b)+20)
P= *_i32(a,uint32(b)+16)
p=b+8
Q=b+12
R= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(R)+980)
if S==o{l=o
goto i
}
aK= *_i32(a,uint32(R)+976)
q=aK
T=S
y:aL=int32(*_u16(a,uint32(q+16)))
if v!=aL{goto z
}
l=q
i:if p!=0{goto A
}
B:if l==0{goto C
}
w=0
aM= *_i32(a,uint32(l0)+12)
aN= *_i32(a,uint32(aM)+116)
aO= *_i32(a,uint32(aN)+40)
V=l+aO&8
x= *_i32(a,uint32(V)+20)
if x<w{d=w
goto c
}
r= *_i32(a,uint32(V)+24)
if r<0{d=w
goto c
}
if r!=0{goto D
}
y=1
E:if x!=0{goto F
}
g=y
G:aR= *_i32(a,uint32(l0)+12)
aS= *_i32(a,uint32(aR)+116)
aT=int32(*_u8(a,uint32(aS)+40))
if aT&8!=0{d=g
goto c
}
if p==0{d=g
goto c
}
if P!=772{d=g
goto c
}
if g==0{d=g
goto c
}
*_i32(a,uint32(p))=base.B2i32(uint32(r-772)<4294966525)
d=1
c:if Q!=0{goto H
}
I:if d==0{h=e
i=f
goto g
}
if E==0{goto J
}
K:if F==0{goto L
}
M:aY=Fn16596(m,l0,v,131076)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if aY==0{h=e
i=f
goto g
}
a0=Fn18870(m,l1,base.I64_extend_i32_u(v),2)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0==0{goto w
}
a2= *_i32(a,uint32(b)+16)
a3= *_i32(a,uint32(b)+8)
h=e+base.B2i32(a2==772)&base.B2i32(a3!=0)
i=f+1
g:Y=O+1
a4= *_i32(a,uint32(b)+24)
if uint32(Y)<uint32(a4){u=u+2
O=Y
e=h
f=i
goto x
}
Z=0
aa=base.B2i32(i==Z)
ab=base.B2i32(h==Z)
goto s
z:U=T-1
if U!=0{q=q+40
T=U
goto y
}
l=o
goto i
A: *_i32(a,uint32(p))=0
goto B
C:d=0
goto c
D:aP=Fn16941(m,l0,aJ,r)
a=m.M
y=base.B2i32(aP<=0)
goto E
F:W=0
aQ=Fn16941(m,l0,P,x)
a=m.M
if W<=aQ{goto N
}
X=W
O:g=X
goto G
N:X=y
goto O
H: *_i32(a,uint32(Q))=l
goto I
J:aU= *_i32(a,uint32(b)+12)
aV=int32(*_u16(a,uint32(aU)+16))
if uint32(aV)<256{h=e
i=f
goto g
}
goto K
L:aW= *_i32(a,uint32(b)+12)
aX=int32(*_u8(a,uint32(aW)+17))
if aX<<8==256{h=e
i=f
goto g
}
goto M
P:be= *_i32(a,uint32(b)+16)
if ab&base.B2i32(be==772)==0{c=1
goto b
}
Fn17928(m)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn17929(m,9121362,370,8558510)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
ad=0
Fn16899(m,l0,80,295,8742361,ad)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
c=ad
goto b
t:a7=Fn18860(m,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if a7!=0{goto P
}
goto u
v:Fn17929(m,9121362,362,8558510)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
ac=0
Fn16899(m,l0,80,295,8742361,ac)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
c=ac
goto b
}
func Fn23115(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ab,ac,ad,u,ae,b,e,g,v,w,x,k,af,h,y,ag int32
var z,l,A,ah,ai,n,f,o,B,C,D,E,i,F,G,H int32
var I,J,aj,ak,K,al,am,an,j,ao,ap,aq,ar,as,p,at int32
var au,av,q,aw,ax,L,ay,d,N,O,P,Q,R,S,T,U int32
var az,aA,r,s,V,aB,aC,t,W,aD,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,c,aN int32
var X,Y,Z,aa int64
_,_,_=au,aH,aJ
ab=m.G0
ac=m.G4
if ab-ac<65536{goto g
}
ad=m.G0
m.G0=ad-32
if l0!=0{goto h
}
i:c=0
b:aN=m.G0
m.G0=aN+32
return c
g:base.Wasm_trap_unreachable()
for{}
e:aj= *(*int32)(unsafe.Add(a,_consts[92]))
if aj!=0{goto j
}
ax= *(*int32)(unsafe.Add(a,_consts[93]))
L=m.T0[ax].(func(*base.Module,int32)int32)(m,500)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if L!=0{d=L
goto c
}
c=7
goto b
h:u=l1-1
ae= *_i32(a,uint32(l0))
if 4001<=uint32(ae){goto k
}
z=l0
l=u
l:A=z+int32(uint32(l)>>3)
ah=int32(*_u8(a,uint32(A)+12))
ai=int32(int64(ah)|int64(int32(1)<<(uint(l&7)%32)))
*_u8(a,uint32(A)+12)=uint8(ai)
c=0
goto b
m:n=e+1
f=b+12
o=base.I32_rem_u_s(e,int32(125))
B= *_i32(a,uint32(f+o<<2))
if B!=0{goto n
}
H= *_i32(a,uint32(b)+4)
if 124<=uint32(H){goto e
}
I=o
J=H
o: *_i32(a,uint32(b)+4)=J+1
*_i32(a,uint32(f+I<<2))=n
goto i
k:b=l0
e=u
p:g= *_i32(a,uint32(b)+8)
if g==0{goto m
}
v=base.I32_div_u_s(e,g)
w=b+v<<2
x= *_i32(a,uint32(w)+12)
if x!=0{h=x
goto f
}
k=Fn23114(m,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(w+12))=k
if k!=0{h=k
goto f
}
c=7
goto b
q:z=h
l=y
goto l
f:y=e-g*v
ag= *_i32(a,uint32(h))
if 4000<uint32(ag){b=h
e=y
goto p
}
goto q
a:return 0
n:C=o
D=B
r:if D==n{goto s
}
E=C+1
if uint32(E)<=124{goto t
}
i=0
u:F= *_i32(a,uint32(f+i<<2))
if F!=0{C=i
D=F
goto r
}
G= *_i32(a,uint32(b)+4)
if uint32(G)<62{I=i
J=G
goto o
}
goto e
s:c=0
goto b
t:i=E
goto u
c:N=500
base.MemoryCopy(m,d,f,N)
O=0
base.MemoryFill(m,f,O,N)
P=4000
Q= *_i32(a,uint32(b))
R=125
S=base.I32_div_u_s(Q,R)
T=S+base.B2i32(Q!=S*R)
if uint32(T)<=uint32(P){goto v
}
U=T
w: *_i32(a,uint32(b)+8)=U
az=Fn23115(m,b,n)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
r=O
s=az
x:V= *_i32(a,uint32(r+d))
if V!=0{goto y
}
t=s
z:W=r+4
if W!=500{r=W
s=t
goto x
}
aD= *(*int32)(unsafe.Add(a,_consts[92]))
if aD!=0{goto A
}
B:aL= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aL].(func(*base.Module,int32))(m,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c=t
goto b
j:ak= *(*int32)(unsafe.Add(a,_consts[95]))
K=m.T0[ak].(func(*base.Module,int32)int32)(m,500)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *(*int32)(unsafe.Add(a,_consts[96]))
if uint32(am)<=499{goto C
}
D:X= *(*int64)(unsafe.Add(a,_consts[97]))
if X<=0{goto d
}
Y=base.I64_extend_i32_s(K)
Z=int64(*(*uint32)(unsafe.Add(a,_consts[98])))
if X-Y<=Z{goto E
}
*(*int32)(unsafe.Add(a,_consts[99]))=0
d:an= *(*int32)(unsafe.Add(a,_consts[93]))
j=m.T0[an].(func(*base.Module,int32)int32)(m,K)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if j==0{goto F
}
ap= *(*int32)(unsafe.Add(a,_consts[100]))
aq=m.T0[ap].(func(*base.Module,int32)int32)(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *(*int32)(unsafe.Add(a,_consts[98]))
p=aq+as
*(*int32)(unsafe.Add(a,_consts[98]))=p
at= *(*int32)(unsafe.Add(a,_consts[101]))
if uint32(at)<uint32(p){goto G
}
H:au=28166884
av= *(*int32)(unsafe.Add(a,_consts[102]))
q=av+1
*(*int32)(unsafe.Add(a,_consts[102]))=q
aw= *(*int32)(unsafe.Add(a,_consts[103]))
if uint32(q)<=uint32(aw){d=j
goto c
}
*(*int32)(unsafe.Add(a,_consts[103]))=q
d=j
goto c
C: *(*int32)(unsafe.Add(a,_consts[96]))=500
goto D
E: *(*int32)(unsafe.Add(a,_consts[99]))=1
aa= *(*int64)(unsafe.Add(a,_consts[104]))
if aa==0{goto d
}
if Z<aa-Y{goto d
}
c=7
goto b
F:c=7
goto b
G: *(*int32)(unsafe.Add(a,_consts[101]))=p
goto H
v:U=P
goto w
y:aB=Fn23115(m,b,V)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
t=aB|s
goto z
A:aE= *(*int32)(unsafe.Add(a,_consts[100]))
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=28166848
aI= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=aI-aF
aJ=28166884
aK= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aK-1
goto B
}
func Fn23176(m*base.Module,l0 int32)int32{a:=m.M
var q,N,c,O,d,P,r,Q,R,s,S,T,t,u,U,h int32
var v,i,e,V,j,b,W,w,x,X,Y,Z,aa,ab,ac,y int32
var ad,ae,z,af,A,ag,ah,ai,B,aj,C,ak,al,am,D,an int32
var E,ao,F,f,k,G,H,l,ap,aq,ar,as,at,au,av,aw int32
var ax,ay,az,aA,n,o,I,aB,J,K,aC,aD,aE,aF,p,L int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,g int32
var aT int64
_,_,_,_,_,_,_=Z,at,av,aE,aH,aN,aP
q=0
N=m.G0
c=N-16
m.G0=c
O=int32(*_u8(a,uint32(l0)+4))
if O==q{h=q
goto c
}
d=int32(*_u8(a,uint32(l0)+18))
if 4<=uint32(d){goto f
}
g:P=int32(*_u8(a,uint32(l0)+13))
if P==0{goto h
}
u=2
i:U=4
*_u8(a,uint32(l0)+18)=uint8(U)
h=u
c:aT= *_i64(a,uint32(l0)+176)
v= *_i32(a,uint32(l0)+236)
i= *_i32(a,uint32(l0)+64)
e= *_i32(a,uint32(l0))
*_i32(a,uint32(l0)+232)=0
V= *_i32(a,uint32(e)+4)
j=V+120
b=Fn22859(m,base.I64_extend_i32_u(j))
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b!=0{goto j
}
g=7
b:m.G0=c+16
return g
j:if j!=0{goto k
}
l:y=b+120
*_i32(a,uint32(b)+8)=y
*_i32(a,uint32(b))=e
ad=65535
*_u16(a,uint32(b)+40)=uint16(ad)
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b)+108)=v
*_i64(a,uint32(b)+16)=aT
ae=257
*_u16(a,uint32(b)+48)=uint16(ae)
*_u8(a,uint32(b)+43)=uint8(h)
z=524294
*_i32(a,uint32(c)+12)=z
af= *_i32(a,uint32(e)+24)
A=m.T0[af].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,e,v,y,z,c+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if A==0{goto m
}
D=int32(*_u8(a,uint32(b)+43))
if D!=2{goto n
}
o:E= *_i32(a,uint32(b)+24)
if 0<E{goto p
}
J=D
q:if J&255==2{goto r
}
s:K= *_i32(a,uint32(b)+4)
aC= *_i32(a,uint32(K))
aD= *_i32(a,uint32(aC)+64)
aE=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,K,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
r:p= *_i32(a,uint32(b)+8)
L= *_i32(a,uint32(p))
if L!=0{goto t
}
u:aJ= *(*int32)(unsafe.Add(a,_consts[92]))
if aJ!=0{goto v
}
w:aR= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[aR].(func(*base.Module,int32))(m,b)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g=A
goto b
x:w= *_i32(a,uint32(l0)+64)
x= *_i32(a,uint32(w))
if x==0{goto d
}
X=int32(*_u8(a,uint32(l0)+13))
if X==0{goto y
}
z:ab=int32(*_u8(a,uint32(l0)+18))
if ab==5{goto d
}
*_u8(a,uint32(l0)+18)=uint8(d)
d:ac=int32(*_u8(a,uint32(l0)+12))
*_u8(a,uint32(l0)+19)=uint8(ac)
g=s
goto b
f:if d!=5{h=2
goto c
}
goto g
h:r= *_i32(a,uint32(l0)+64)
Q= *_i32(a,uint32(r))
R= *_i32(a,uint32(Q)+28)
s=m.T0[R].(func(*base.Module,int32,int32)int32)(m,r,4)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if s!=0{goto x
}
T=int32(*_u8(a,uint32(l0)+4))
if T!=0{goto A
}
t=0
B:u=t
goto i
a:return 0
A:t=2
goto B
y:Y= *_i32(a,uint32(x)+32)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,w,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto z
k:base.MemoryFill(m,b,int32(0),j)
goto l
m:ah=int32(*_u8(a,uint32(c)+12))
if ah&1!=0{goto C
}
D:B= *_i32(a,uint32(i))
if B==0{goto e
}
aj= *_i32(a,uint32(B)+48)
C=m.T0[aj].(func(*base.Module,int32)int32)(m,i)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if C&1024!=0{goto E
}
F:if C&4096==0{goto e
}
am=0
*_u8(a,uint32(b)+49)=uint8(am)
e: *_i32(a,uint32(l0)+232)=b
g=0
goto b
C:ai=1
*_u8(a,uint32(b)+46)=uint8(ai)
goto D
E:al=0
*_u8(a,uint32(b)+48)=uint8(al)
goto F
n:an=int32(*_u8(a,uint32(b)+50))
if an==0{goto s
}
goto o
p:ao= *_i32(a,uint32(b)+32)
F=0
f=F
k=ao
G=F
H=E
G:l= *_i32(a,uint32(f+k))
if l!=0{goto H
}
n=k
o=H
I: *_i32(a,uint32(f+n))=0
I=G+1
if I<o{f=f+4
k=n
G=I
H=o
goto G
}
aB=int32(*_u8(a,uint32(b)+43))
J=aB
goto q
H:ap= *(*int32)(unsafe.Add(a,_consts[92]))
if ap!=0{goto J
}
K:ax= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[ax].(func(*base.Module,int32))(m,l)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+24)
aA= *_i32(a,uint32(b)+32)
n=aA
o=az
goto I
J:aq= *(*int32)(unsafe.Add(a,_consts[100]))
ar=m.T0[aq].(func(*base.Module,int32)int32)(m,l)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=28166848
au= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=au-ar
av=28166884
aw= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aw-1
goto K
t:aG= *_i32(a,uint32(L)+4)
aH=m.T0[aG].(func(*base.Module,int32)int32)(m,p)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(p))=0
goto u
v:aK= *(*int32)(unsafe.Add(a,_consts[100]))
aL=m.T0[aK].(func(*base.Module,int32)int32)(m,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=28166848
aO= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=aO-aL
aP=28166884
aQ= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aQ-1
goto w
}
func Fn24069(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var z,A,R,b,d,B,C,S,f,D,T,U,c,V,p,i int32
var E,j,q,r,k,F,W,G,s,H,I,t,X,J,Y,K int32
var Z,u,L,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,l,al int32
var am,an,ao,ap,aq,ar,as,at,au,N,n,av,aw,v,ax,ay int32
var az,O,aA,aB,P,g,w,aC,aD,aE,e,aF,x,Q,o,aG int32
var aH,aI,aJ,aK,y int32
var h int64
_,_=ap,ar
z=l3
A=0
R=m.G0
b=R-16
m.G0=b
d= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b)+12)=A
B= *_i32(a,uint32(l2))
C= *_i32(a,uint32(l2)+4)
if C<A{goto k
}
f=C
l:D=7
T=Fn22857(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{n=D
goto b
}
c=Fn22859(m,base.I64_extend_i32_s(f)+1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c==0{n=D
goto b
}
if f!=0{goto m
}
n:p=0
*_u8(a,uint32(f+c))=uint8(p)
i=int32(*_u8(a,uint32(c)))
switch i-34{case 0,5:goto d
case 1,2,3,4:goto e
default:}
switch i-91{case 0,5:goto d
default:}
e:J=Fn37997(m,c)
a=m.M
Y= *_i32(a,uint32(d)+76)
if Y==0{goto o
}
p:if z!=0{goto q
}
u=1
r:L= *_i32(a,uint32(d)+84)
if L!=0{goto s
}
ae= *_i32(a,uint32(d)+76)
af= *_i32(a,uint32(d)+100)
ag= *_i32(a,uint32(d)+104)
ah= *_i32(a,uint32(d)+80)
ai= *_i32(a,uint32(ah)+12)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,ae,b+4,u,c,J,af,ag,15704)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
l=aj
f:al= *(*int32)(unsafe.Add(a,_consts[92]))
if al!=0{goto t
}
u:at= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[at].(func(*base.Module,int32))(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if l!=0{n=l
goto b
}
N= *_i32(a,uint32(b)+12)
if N==0{goto v
}
n=N
b: *_i32(a,uint32(l0)+8)=n
av= *_i32(a,uint32(b)+4)
Fn24059(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
y=0
g:m.G0=b+16
return y
k:S=Fn37997(m,B)
a=m.M
f=S
goto l
v:if l1==0{goto w
}
x:g= *_i32(a,uint32(b)+4)
if g==0{goto y
}
Q= *_i32(a,uint32(g)+16)
if Q==0{o=g
goto c
}
*_u8(a,uint32(g+Q*24-4))=uint8(z)
o=g
c:aG= *_i32(a,uint32(l0)+16)
aH= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(aG+aH<<2-4))=o
aI= *_i32(a,uint32(b)+4)
y=aI
goto g
a:return 0
m:base.MemoryCopy(m,c,B,f)
goto n
d:E=int32(*_u8(a,uint32(c)+1))
if E==0{t=p
goto h
}
if i==91{goto z
}
j=i
A:q=E
r=1
k=p
B:F=r+1
if j!=q&255{goto C
}
W=int32(*_u8(a,uint32(c+F)))
if W!=j{t=k
goto h
}
G=j
s=r+2
D: *_u8(a,uint32(c+k))=uint8(G)
H=k+1
I=int32(*_u8(a,uint32(s+c)))
if I!=0{q=I
r=s
k=H
goto B
}
t=H
h:X=0
*_u8(a,uint32(c+t))=uint8(X)
goto e
z:j=93
goto A
C:G=q
s=F
goto D
o:K=Fn24023(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if K!=0{l=K
goto f
}
goto p
q:u=3
goto r
s:aa= *_i32(a,uint32(d)+76)
ab= *_i32(a,uint32(L)+8)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,aa,b+4,u,c,J,15704)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=ac
goto f
t:am= *(*int32)(unsafe.Add(a,_consts[100]))
an=m.T0[am].(func(*base.Module,int32)int32)(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=28166848
aq= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=aq-an
ar=28166884
as= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=as-1
goto u
i: *_i32(a,uint32(l0)+8)=7
aJ= *_i32(a,uint32(b)+4)
Fn24059(m,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
y=0
goto g
w:v= *_i32(a,uint32(l0)+12)
if v&7!=0{goto E
}
ax= *_i32(a,uint32(l0)+16)
ay=Fn22857(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay!=0{goto i
}
O=Fn22861(m,ax,base.I64_extend_i32_u(v<<2+32))
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if O==0{goto i
}
*_i32(a,uint32(l0)+16)=O
aB= *_i32(a,uint32(l0)+12)
P=aB
F: *_i32(a,uint32(l0)+12)=P+1
goto x
E:P=v
goto F
y:w=0
aC= *_i32(a,uint32(l0)+8)
if aC==w{goto G
}
x=w
H: *_i32(a,uint32(b)+4)=x
o=x
goto c
G:aD=Fn22857(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto I
}
j: *_i32(a,uint32(l0)+8)=7
*_i32(a,uint32(b)+4)=0
o=w
goto c
J: *_i32(a,uint32(e)+40)=0
h=0
*_i64(a,uint32(e)+32)=h
*_i64(a,uint32(e)+24)=h
*_i64(a,uint32(e)+16)=h
*_i64(a,uint32(e)+8)=h
*_i64(a,uint32(e))=h
x=e
goto H
I:e=Fn22859(m,44)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if e!=0{goto J
}
goto j
goto j
}
func Fn24109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var am,c0,c1,c2,f,c3,c4,a8,c5,c6,a9,c7,R,ba,c8,c9 int32
var h,i,an,bb,bc,bd,ao,be,E,bf,S,bg,ap,bh,bi,aq int32
var T,bj,bk,bl,bm,bn,bo,da,bp,j,U,db,bq,k,l,ar int32
var br,bs,bt,as,bu,F,bv,V,bw,at,bx,by,au,W,bz,bA int32
var bB,bC,bD,bE,dc,bF,n,bG,bH,o,X,B,G,b,bI,dd int32
var de,df,H,I,av,Y,dg,aw,ax,dh,di,bJ,bK,C,ay,Z int32
var bL,dj,bM,bN,dk,dl,dm,bO,aa,bP,bQ,az,aA,bR,dn,aB int32
var bS,aC,z,do,dp,dq,dr,ds,dt,du,dv,bT,aD,dw,dx,p int32
var q,aE,bU,bV,bW,aF,bX,J,bY,ab,bZ,aG,b0,b1,aH,ac int32
var b2,b3,b4,b5,b6,b7,dy,b8,r,c,b9,dz,dA,dB,K,L int32
var aI,ad,dC,aJ,aK,dD,dE,ca,cb,D,aL,ae,cc,dF,cd,ce int32
var dG,dH,dI,cf,af,cg,ch,aM,aN,ci,dJ,aO,cj,aP,A,dK int32
var dL,dM,dN,dO,dP,dQ,dR,ck,aQ,dS,dT,s,t,aR,cl,cm int32
var cn,aS,co,N,cp,ag,cq,aT,cr,cs,aU,ah,ct,cu,cv,cw int32
var cx,cy,dU,cz,u,aV,dV,dW,v,w,aW,cA,cB,cC,aX,cD int32
var O,cE,ai,cF,aY,cG,cH,aZ,aj,cI,cJ,cK,cL,cM,cN,dX int32
var cO,x,cP,cQ,P,ak,cR,a0,cS,cT,a1,dY,dZ,d0,d1,d2 int32
var d3,d4,d5,d6,d7 int32
var Q,d8,cU,d9,cV,y,g,al,d,a2,cW,ea,e,a3,cX,eb int64
var a4,ec,cY,cZ,a5,a6,a7 int64
_,_=d2,d4
am=0
c0=m.G0
c1=m.G4
if c0-c1<65536{goto n
}
c2=m.G0
f=c2-16
m.G0=f
c3= *_i32(a,uint32(l3)+4)
c4= *_i32(a,uint32(l1)+4)
a8=c3+c4
if a8==0{goto o
}
Q=64
p:if uint64(Q)<uint64(base.I64_extend_i32_u(a8)){Q=Q<<1
goto p
}
c5=Fn22857(m)
a=m.M
c6=m.ExcPending
if c6!=0{goto f
}
if c5!=0{goto h
}
a9=Fn22861(m,0,Q)
a=m.M
c7=m.ExcPending
if c7!=0{goto f
}
if a9==0{goto h
}
R=a9
ba=base.I32_wrap_i64(Q)
q:c8= *_i32(a,uint32(l0)+44)
if c8!=0{goto g
}
c9= *_i32(a,uint32(l1)+4)
if c9<=0{goto r
}
h= *_i32(a,uint32(l1))
i=f+8
an=int32(*_i8(a,uint32(h)))
if 0<=an{goto s
}
bb=255
bc=an&bb
bd=int32(*_i8(a,uint32(h)+1))
ao=bd&bb
if 0<=bd{goto t
}
be=int32(*_i8(a,uint32(h)+2))
E=(be&127|bc<<14)&2080895
if 0<=be{goto u
}
bf=int32(*_i8(a,uint32(h)+3))
S=(ao<<14|bf&127)&2080895
if 0<=bf{goto v
}
bg=int32(*_u8(a,uint32(h)+4))
ap=bg|E<<14
bh=base.I32_extend8_s(bg)
if 0<=bh{goto w
}
bi=int32(*_i8(a,uint32(h)+5))
aq=bi&255|S<<14
T=S|E<<7
if 0<=bi{goto x
}
bj=int32(*_i8(a,uint32(h)+6))
bk=bj&255|ap<<14
if 0<=bj{goto y
}
bm=int32(*_i8(a,uint32(h)+7))
bn=bm&255|aq<<14
bo=bk&2080895
if 0<=bm{goto z
}
da=int32(*_u8(a,uint32(h)+8))
bp=15
*_i64(a,uint32(i))=base.I64_extend_i32_u(bn<<8&532709120|(da|bo<<(uint(bp)%32)))|base.I64_extend_i32_u(int32(uint32(bh)>>3)&bp|T<<4)<<32
j=9
a:d8= *_i64(a,uint32(f)+8)
U=j
cU=d8
A:db= *_i32(a,uint32(l3)+4)
if 0<db{goto B
}
if U<0{cT=am
goto C
}
bG=1
bH= -1
cV=0
D:o=U
X=bG
y=cU
B=bH
G=am
g=cV
al=0
i:if X&1==0{goto j
}
if base.B2i32(0<=B)&base.B2i32(g<=y)!=0{goto j
}
b=G+R
d=y-al
if uint64(d)<=127{goto E
}
if uint64(d)<=16383{goto F
}
if uint64(d)<=72057594037927935{goto G
}
*_u8(a,uint32(b)+8)=uint8(d)
aC=base.I32_wrap_i64(d)
z=128
do=int32(uint32(aC)>>8)|z
*_u8(a,uint32(b)+7)=uint8(do)
dp=int32(uint32(aC)>>15)|z
*_u8(a,uint32(b)+6)=uint8(dp)
dq=int32(uint32(aC)>>22)|z
*_u8(a,uint32(b)+5)=uint8(dq)
dr=base.I32_wrap_i64(int64(uint64(d)>>29))|z
*_u8(a,uint32(b)+4)=uint8(dr)
ds=base.I32_wrap_i64(int64(uint64(d)>>36))|z
*_u8(a,uint32(b)+3)=uint8(ds)
dt=base.I32_wrap_i64(int64(uint64(d)>>43))|z
*_u8(a,uint32(b)+2)=uint8(dt)
du=base.I32_wrap_i64(int64(uint64(d)>>50))|z
*_u8(a,uint32(b)+1)=uint8(du)
dv=base.I32_wrap_i64(int64(uint64(d)>>57))|z
*_u8(a,uint32(b))=uint8(dv)
bT=9
H:aD=bT
k:dw= *_i32(a,uint32(l1)+4)
if dw<=o{goto I
}
dx= *_i32(a,uint32(l1))
p=dx+o
q=f+8
aE=int32(*_i8(a,uint32(p)))
if 0<=aE{goto J
}
bU=255
bV=aE&bU
bW=int32(*_i8(a,uint32(p)+1))
aF=bW&bU
if 0<=bW{goto K
}
bX=int32(*_i8(a,uint32(p)+2))
J=(bX&127|bV<<14)&2080895
if 0<=bX{goto L
}
bY=int32(*_i8(a,uint32(p)+3))
ab=(aF<<14|bY&127)&2080895
if 0<=bY{goto M
}
bZ=int32(*_u8(a,uint32(p)+4))
aG=bZ|J<<14
b0=base.I32_extend8_s(bZ)
if 0<=b0{goto N
}
b1=int32(*_i8(a,uint32(p)+5))
aH=b1&255|ab<<14
ac=ab|J<<7
if 0<=b1{goto O
}
b2=int32(*_i8(a,uint32(p)+6))
b3=b2&255|aG<<14
if 0<=b2{goto P
}
b5=int32(*_i8(a,uint32(p)+7))
b6=b5&255|aH<<14
b7=b3&2080895
if 0<=b5{goto Q
}
dy=int32(*_u8(a,uint32(p)+8))
b8=15
*_i64(a,uint32(q))=base.I64_extend_i32_u(b6<<8&532709120|(dy|b7<<(uint(b8)%32)))|base.I64_extend_i32_u(int32(uint32(b0)>>3)&b8|ac<<4)<<32
r=9
b:ea= *_i64(a,uint32(f)+8)
cQ=r+o
cZ=ea+y
R:P=cQ
a5=cZ
ak=B
cR=aD
a6=g
a7=y
S:a0=cR+G
cS=base.B2i32(0<=P)
if 0<=P{o=P
X=cS
y=a5
B=ak
G=a0
g=a6
al=a7
goto i
}
if 0<=ak{o=P
X=cS
y=a5
B=ak
G=a0
g=a6
al=a7
goto i
}
cT=a0
C: *_i32(a,uint32(l1)+8)=ba
*_i32(a,uint32(l1)+4)=cT
a1= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=R
if a1==0{goto g
}
dY= *(*int32)(unsafe.Add(a,_consts[92]))
if dY!=0{goto T
}
U:d6= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[d6].(func(*base.Module,int32))(m,a1)
a=m.M
d7=m.ExcPending
if d7!=0{goto f
}
g:m.G0=f+16
return
n:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(l0)+44)=7
goto g
o:R=am
ba=0
goto q
f:return
r:U= -1
cU=0
goto A
s: *_i64(a,uint32(i))=base.I64_extend_i32_u(an)&255
j=1
goto a
t: *_i64(a,uint32(i))=base.I64_extend_i32_u(bc<<7&16256|ao)
j=2
goto a
u: *_i64(a,uint32(i))=base.I64_extend_i32_u(E|ao<<7&16256)
j=3
goto a
v: *_i64(a,uint32(i))=base.I64_extend_i32_u(S|E<<7)
j=4
goto a
w: *_i64(a,uint32(i))=base.I64_extend_i32_u(ap|S<<7)|base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
j=5
goto a
x: *_i64(a,uint32(i))=base.I64_extend_i32_u(aq|ap<<7&266354560)|base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
j=6
goto a
y:bl=7
*_i64(a,uint32(i))=base.I64_extend_i32_u(bk&-266354561|aq<<(uint(bl)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
j=bl
goto a
z: *_i64(a,uint32(i))=base.I64_extend_i32_u(bn&-266354561|bo<<7)|base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
j=8
goto a
B:bq=0
k= *_i32(a,uint32(l3))
l=f+8
ar=int32(*_i8(a,uint32(k)))
if bq<=ar{goto V
}
br=255
bs=ar&br
bt=int32(*_i8(a,uint32(k)+1))
as=bt&br
if 0<=bt{goto W
}
bu=int32(*_i8(a,uint32(k)+2))
F=(bu&127|bs<<14)&2080895
if 0<=bu{goto X
}
bv=int32(*_i8(a,uint32(k)+3))
V=(as<<14|bv&127)&2080895
if 0<=bv{goto Y
}
bw=int32(*_u8(a,uint32(k)+4))
at=bw|F<<14
bx=base.I32_extend8_s(bw)
if 0<=bx{goto Z
}
by=int32(*_i8(a,uint32(k)+5))
au=by&255|V<<14
W=V|F<<7
if 0<=by{goto aa
}
bz=int32(*_i8(a,uint32(k)+6))
bA=bz&255|at<<14
if 0<=bz{goto ab
}
bC=int32(*_i8(a,uint32(k)+7))
bD=bC&255|au<<14
bE=bA&2080895
if 0<=bC{goto ac
}
dc=int32(*_u8(a,uint32(k)+8))
bF=15
*_i64(a,uint32(l))=base.I64_extend_i32_u(bD<<8&532709120|(dc|bE<<(uint(bF)%32)))|base.I64_extend_i32_u(int32(uint32(bx)>>3)&bF|W<<4)<<32
n=9
c:d9= *_i64(a,uint32(f)+8)
bG=base.B2i32(bq<=U)
bH=n
cV=d9
goto D
V: *_i64(a,uint32(l))=base.I64_extend_i32_u(ar)&255
n=1
goto c
W: *_i64(a,uint32(l))=base.I64_extend_i32_u(bs<<7&16256|as)
n=2
goto c
X: *_i64(a,uint32(l))=base.I64_extend_i32_u(F|as<<7&16256)
n=3
goto c
Y: *_i64(a,uint32(l))=base.I64_extend_i32_u(V|F<<7)
n=4
goto c
Z: *_i64(a,uint32(l))=base.I64_extend_i32_u(at|V<<7)|base.I64_extend_i32_u(int32(uint32(F)>>18))<<32
n=5
goto c
aa: *_i64(a,uint32(l))=base.I64_extend_i32_u(au|at<<7&266354560)|base.I64_extend_i32_u(int32(uint32(W)>>18))<<32
n=6
goto c
ab:bB=7
*_i64(a,uint32(l))=base.I64_extend_i32_u(bA&-266354561|au<<(uint(bB)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(W)>>11))<<32
n=bB
goto c
ac: *_i64(a,uint32(l))=base.I64_extend_i32_u(bD&-266354561|bE<<7)|base.I64_extend_i32_u(int32(uint32(W)>>4))<<32
n=8
goto c
j:c=G+R
e=g-al
if uint64(e)<=127{goto ad
}
if uint64(e)<=16383{goto ae
}
if uint64(e)<=72057594037927935{goto af
}
*_u8(a,uint32(c)+8)=uint8(e)
aP=base.I32_wrap_i64(e)
A=128
dK=int32(uint32(aP)>>8)|A
*_u8(a,uint32(c)+7)=uint8(dK)
dL=int32(uint32(aP)>>15)|A
*_u8(a,uint32(c)+6)=uint8(dL)
dM=int32(uint32(aP)>>22)|A
*_u8(a,uint32(c)+5)=uint8(dM)
dN=base.I32_wrap_i64(int64(uint64(e)>>29))|A
*_u8(a,uint32(c)+4)=uint8(dN)
dO=base.I32_wrap_i64(int64(uint64(e)>>36))|A
*_u8(a,uint32(c)+3)=uint8(dO)
dP=base.I32_wrap_i64(int64(uint64(e)>>43))|A
*_u8(a,uint32(c)+2)=uint8(dP)
dQ=base.I32_wrap_i64(int64(uint64(e)>>50))|A
*_u8(a,uint32(c)+1)=uint8(dQ)
dR=base.I32_wrap_i64(int64(uint64(e)>>57))|A
*_u8(a,uint32(c))=uint8(dR)
ck=9
ag:aQ=ck
l:if base.B2i32(g==y)&X==0{goto ah
}
dS= *_i32(a,uint32(l1)+4)
if dS<=o{aV= -1
a4=g
goto m
}
dT= *_i32(a,uint32(l1))
s=dT+o
t=f+8
aR=int32(*_i8(a,uint32(s)))
if 0<=aR{goto ai
}
cl=255
cm=aR&cl
cn=int32(*_i8(a,uint32(s)+1))
aS=cn&cl
if 0<=cn{goto aj
}
co=int32(*_i8(a,uint32(s)+2))
N=(co&127|cm<<14)&2080895
if 0<=co{goto ak
}
cp=int32(*_i8(a,uint32(s)+3))
ag=(aS<<14|cp&127)&2080895
if 0<=cp{goto al
}
cq=int32(*_u8(a,uint32(s)+4))
aT=cq|N<<14
cr=base.I32_extend8_s(cq)
if 0<=cr{goto am
}
cs=int32(*_i8(a,uint32(s)+5))
aU=cs&255|ag<<14
ah=ag|N<<7
if 0<=cs{goto an
}
ct=int32(*_i8(a,uint32(s)+6))
cu=ct&255|aT<<14
if 0<=ct{goto ao
}
cw=int32(*_i8(a,uint32(s)+7))
cx=cw&255|aU<<14
cy=cu&2080895
if 0<=cw{goto ap
}
dU=int32(*_u8(a,uint32(s)+8))
cz=15
*_i64(a,uint32(t))=base.I64_extend_i32_u(cx<<8&532709120|(dU|cy<<(uint(cz)%32)))|base.I64_extend_i32_u(int32(uint32(cr)>>3)&cz|ah<<4)<<32
u=9
d:eb= *_i64(a,uint32(f)+8)
aV=u+o
a4=eb+g
m:dV= *_i32(a,uint32(l3)+4)
if dV<=B{goto aq
}
dW= *_i32(a,uint32(l3))
v=dW+B
w=f+8
aW=int32(*_i8(a,uint32(v)))
if 0<=aW{goto ar
}
cA=255
cB=aW&cA
cC=int32(*_i8(a,uint32(v)+1))
aX=cC&cA
if 0<=cC{goto as
}
cD=int32(*_i8(a,uint32(v)+2))
O=(cD&127|cB<<14)&2080895
if 0<=cD{goto at
}
cE=int32(*_i8(a,uint32(v)+3))
ai=(aX<<14|cE&127)&2080895
if 0<=cE{goto au
}
cF=int32(*_u8(a,uint32(v)+4))
aY=cF|O<<14
cG=base.I32_extend8_s(cF)
if 0<=cG{goto av
}
cH=int32(*_i8(a,uint32(v)+5))
aZ=cH&255|ai<<14
aj=ai|O<<7
if 0<=cH{goto aw
}
cI=int32(*_i8(a,uint32(v)+6))
cJ=cI&255|aY<<14
if 0<=cI{goto ax
}
cL=int32(*_i8(a,uint32(v)+7))
cM=cL&255|aZ<<14
cN=cJ&2080895
if 0<=cL{goto ay
}
dX=int32(*_u8(a,uint32(v)+8))
cO=15
*_i64(a,uint32(w))=base.I64_extend_i32_u(cM<<8&532709120|(dX|cN<<(uint(cO)%32)))|base.I64_extend_i32_u(int32(uint32(cG)>>3)&cO|aj<<4)<<32
x=9
e:ec= *_i64(a,uint32(f)+8)
cP=x+B
cY=ec+g
az:P=aV
a5=a4
ak=cP
cR=aQ
a6=cY
a7=g
goto S
E: *_u8(a,uint32(b))=uint8(d)
aD=1
goto k
F:bI=base.I32_wrap_i64(d)
dd=bI&127
*_u8(a,uint32(b)+1)=uint8(dd)
de=int32(uint32(bI)>>7)|128
*_u8(a,uint32(b))=uint8(de)
aD=2
goto k
G:df=m.G0
H=df-16
a2=d
I=1
av=H+3
Y=0
aA:dg=base.I32_wrap_i64(a2)|128
*_u8(a,uint32(Y+(H+6)))=uint8(dg)
aw=1
ax=Y+aw
cW=int64(uint64(a2)>>7)
if cW!=0{a2=cW
I=I+aw
av=av+aw
Y=ax
goto aA
}
dh=int32(*_u8(a,uint32(H)+6))
di=dh&127
*_u8(a,uint32(H)+6)=uint8(di)
bJ=I&3
bK=0
if 4<=uint32(I){goto aB
}
bP=Y
bQ=bK
aC:az=b+bQ
aA=H+6+bP
bR=bJ
aD:dn=int32(*_u8(a,uint32(aA)))
*_u8(a,uint32(az))=uint8(dn)
aB=1
bS=bR-aB
if bS!=0{az=az+aB
aA=aA-aB
bR=bS
goto aD
}
aE:bT=ax
goto H
aB:C=av
ay=bK
aF:Z=b+ay
bL=3
dj=int32(*_u8(a,uint32(C+bL)))
*_u8(a,uint32(Z))=uint8(dj)
bM=1
bN=2
dk=int32(*_u8(a,uint32(C+bN)))
*_u8(a,uint32(Z+bM))=uint8(dk)
dl=int32(*_u8(a,uint32(C+bM)))
*_u8(a,uint32(Z+bN))=uint8(dl)
dm=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(Z+bL))=uint8(dm)
bO=4
aa=ay+bO
if I&-4!=aa{C=C-bO
ay=aa
goto aF
}
if bJ==0{goto aE
}
bP=aa^ -1+ax
bQ=aa
goto aC
I:cQ= -1
cZ=y
goto R
J: *_i64(a,uint32(q))=base.I64_extend_i32_u(aE)&255
r=1
goto b
K: *_i64(a,uint32(q))=base.I64_extend_i32_u(bV<<7&16256|aF)
r=2
goto b
L: *_i64(a,uint32(q))=base.I64_extend_i32_u(J|aF<<7&16256)
r=3
goto b
M: *_i64(a,uint32(q))=base.I64_extend_i32_u(ab|J<<7)
r=4
goto b
N: *_i64(a,uint32(q))=base.I64_extend_i32_u(aG|ab<<7)|base.I64_extend_i32_u(int32(uint32(J)>>18))<<32
r=5
goto b
O: *_i64(a,uint32(q))=base.I64_extend_i32_u(aH|aG<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ac)>>18))<<32
r=6
goto b
P:b4=7
*_i64(a,uint32(q))=base.I64_extend_i32_u(b3&-266354561|aH<<(uint(b4)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ac)>>11))<<32
r=b4
goto b
Q: *_i64(a,uint32(q))=base.I64_extend_i32_u(b6&-266354561|b7<<7)|base.I64_extend_i32_u(int32(uint32(ac)>>4))<<32
r=8
goto b
ad: *_u8(a,uint32(c))=uint8(e)
aQ=1
goto l
ae:b9=base.I32_wrap_i64(e)
dz=b9&127
*_u8(a,uint32(c)+1)=uint8(dz)
dA=int32(uint32(b9)>>7)|128
*_u8(a,uint32(c))=uint8(dA)
aQ=2
goto l
af:dB=m.G0
K=dB-16
a3=e
L=1
aI=K+3
ad=0
aG:dC=base.I32_wrap_i64(a3)|128
*_u8(a,uint32(ad+(K+6)))=uint8(dC)
aJ=1
aK=ad+aJ
cX=int64(uint64(a3)>>7)
if cX!=0{a3=cX
L=L+aJ
aI=aI+aJ
ad=aK
goto aG
}
dD=int32(*_u8(a,uint32(K)+6))
dE=dD&127
*_u8(a,uint32(K)+6)=uint8(dE)
ca=L&3
cb=0
if 4<=uint32(L){goto aH
}
cg=ad
ch=cb
aI:aM=c+ch
aN=K+6+cg
ci=ca
aJ:dJ=int32(*_u8(a,uint32(aN)))
*_u8(a,uint32(aM))=uint8(dJ)
aO=1
cj=ci-aO
if cj!=0{aM=aM+aO
aN=aN-aO
ci=cj
goto aJ
}
aK:ck=aK
goto ag
aH:D=aI
aL=cb
aL:ae=c+aL
cc=3
dF=int32(*_u8(a,uint32(D+cc)))
*_u8(a,uint32(ae))=uint8(dF)
cd=1
ce=2
dG=int32(*_u8(a,uint32(D+ce)))
*_u8(a,uint32(ae+cd))=uint8(dG)
dH=int32(*_u8(a,uint32(D+cd)))
*_u8(a,uint32(ae+ce))=uint8(dH)
dI=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(ae+cc))=uint8(dI)
cf=4
af=aL+cf
if L&-4!=af{D=D-cf
aL=af
goto aL
}
if ca==0{goto aK
}
cg=af^ -1+aK
ch=af
goto aI
ah:aV=o
a4=y
goto m
ai: *_i64(a,uint32(t))=base.I64_extend_i32_u(aR)&255
u=1
goto d
aj: *_i64(a,uint32(t))=base.I64_extend_i32_u(cm<<7&16256|aS)
u=2
goto d
ak: *_i64(a,uint32(t))=base.I64_extend_i32_u(N|aS<<7&16256)
u=3
goto d
al: *_i64(a,uint32(t))=base.I64_extend_i32_u(ag|N<<7)
u=4
goto d
am: *_i64(a,uint32(t))=base.I64_extend_i32_u(aT|ag<<7)|base.I64_extend_i32_u(int32(uint32(N)>>18))<<32
u=5
goto d
an: *_i64(a,uint32(t))=base.I64_extend_i32_u(aU|aT<<7&266354560)|base.I64_extend_i32_u(int32(uint32(ah)>>18))<<32
u=6
goto d
ao:cv=7
*_i64(a,uint32(t))=base.I64_extend_i32_u(cu&-266354561|aU<<(uint(cv)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(ah)>>11))<<32
u=cv
goto d
ap: *_i64(a,uint32(t))=base.I64_extend_i32_u(cx&-266354561|cy<<7)|base.I64_extend_i32_u(int32(uint32(ah)>>4))<<32
u=8
goto d
aq:cP= -1
cY=g
goto az
ar: *_i64(a,uint32(w))=base.I64_extend_i32_u(aW)&255
x=1
goto e
as: *_i64(a,uint32(w))=base.I64_extend_i32_u(cB<<7&16256|aX)
x=2
goto e
at: *_i64(a,uint32(w))=base.I64_extend_i32_u(O|aX<<7&16256)
x=3
goto e
au: *_i64(a,uint32(w))=base.I64_extend_i32_u(ai|O<<7)
x=4
goto e
av: *_i64(a,uint32(w))=base.I64_extend_i32_u(aY|ai<<7)|base.I64_extend_i32_u(int32(uint32(O)>>18))<<32
x=5
goto e
aw: *_i64(a,uint32(w))=base.I64_extend_i32_u(aZ|aY<<7&266354560)|base.I64_extend_i32_u(int32(uint32(aj)>>18))<<32
x=6
goto e
ax:cK=7
*_i64(a,uint32(w))=base.I64_extend_i32_u(cJ&-266354561|aZ<<(uint(cK)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(aj)>>11))<<32
x=cK
goto e
ay: *_i64(a,uint32(w))=base.I64_extend_i32_u(cM&-266354561|cN<<7)|base.I64_extend_i32_u(int32(uint32(aj)>>4))<<32
x=8
goto e
T:dZ= *(*int32)(unsafe.Add(a,_consts[100]))
d0=m.T0[dZ].(func(*base.Module,int32)int32)(m,a1)
a=m.M
d1=m.ExcPending
if d1!=0{goto f
}
d2=28166848
d3= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=d3-d0
d4=28166884
d5= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=d5-1
goto U
}
func Fn24190(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,L,N,O,w,k,P,Q,R,S,x,T,U,V,f,W int32
var X,Y,Z,aa,l,ab,ac,ad,n,ae,af,y,ag,b,o,z int32
var p,g,h,q,A,ah,ai,i,r,B,C,s,t,aj,D,ak int32
var al,E,u,v,am,F,G,an,ao,ap,aq,ar,as,at,au,av int32
var aw,d,e,j,ax int32
var H,I,J,K int64
_,_,_=ac,ar,at
c=0
L=m.G0
N=m.G4
if L-N<65536{goto i
}
O=m.G0
m.G0=O-32
w=1
if l2&w!=0{d=w
e=c
goto b
}
k=7
P=Fn22857(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{d=k
e=c
goto b
}
R= *(*int32)(unsafe.Add(a,_consts[92]))
if R!=0{goto j
}
af= *(*int32)(unsafe.Add(a,_consts[93]))
y=m.T0[af].(func(*base.Module,int32)int32)(m,128)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if y==0{d=k
e=c
goto b
}
b=y
f:base.MemoryCopy(m,b,int32(24593760),int32(128))
if l2<=0{goto k
}
o=c
l:z=l1+o<<2
p= *_i32(a,uint32(z))
if p==0{goto g
}
g= *_i32(a,uint32(z)+4)
h=0
m:q=int32(*_u8(a,uint32(h+p)))
A=int32(*_u8(a,uint32(h)+uint32(_consts[105])))
if q==A{goto n
}
ah=int32(*_u8(a,uint32(q)+uint32(_consts[106])))
ai=int32(*_u8(a,uint32(A)+uint32(_consts[106])))
if ah==ai{goto h
}
i=0
o:r=int32(*_u8(a,uint32(i+p)))
B=int32(*_u8(a,uint32(i)+uint32(_consts[107])))
if r==B{goto p
}
ak=int32(*_u8(a,uint32(r)+uint32(_consts[106])))
al=int32(*_u8(a,uint32(B)+uint32(_consts[106])))
if ak!=al{goto g
}
q:i=i+1
goto o
i:base.Wasm_trap_unreachable()
for{}
c:ax=m.G0
m.G0=ax+32
return j
b: *_i32(a,uint32(l3))=e
j=d
goto c
a:return 0
j:S= *(*int32)(unsafe.Add(a,_consts[95]))
x=m.T0[S].(func(*base.Module,int32)int32)(m,128)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[96]))
if uint32(U)<=127{goto r
}
s:H= *(*int64)(unsafe.Add(a,_consts[97]))
if H<=0{goto e
}
I=base.I64_extend_i32_s(x)
J=int64(*(*uint32)(unsafe.Add(a,_consts[98])))
if H-I<=J{goto t
}
*(*int32)(unsafe.Add(a,_consts[99]))=0
e:V= *(*int32)(unsafe.Add(a,_consts[93]))
f=m.T0[V].(func(*base.Module,int32)int32)(m,x)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if f==0{d=k
e=c
goto b
}
X= *(*int32)(unsafe.Add(a,_consts[100]))
Y=m.T0[X].(func(*base.Module,int32)int32)(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[98]))
l=Y+aa
*(*int32)(unsafe.Add(a,_consts[98]))=l
ab= *(*int32)(unsafe.Add(a,_consts[101]))
if uint32(ab)<uint32(l){goto u
}
v:ac=28166884
ad= *(*int32)(unsafe.Add(a,_consts[102]))
n=ad+1
*(*int32)(unsafe.Add(a,_consts[102]))=n
ae= *(*int32)(unsafe.Add(a,_consts[103]))
if uint32(n)<=uint32(ae){b=f
goto f
}
*(*int32)(unsafe.Add(a,_consts[103]))=n
b=f
goto f
r: *(*int32)(unsafe.Add(a,_consts[96]))=128
goto s
t: *(*int32)(unsafe.Add(a,_consts[99]))=1
K= *(*int64)(unsafe.Add(a,_consts[104]))
if K==0{goto e
}
if J<K-I{goto e
}
*_i32(a,uint32(l3))=0
j=7
goto c
u: *(*int32)(unsafe.Add(a,_consts[101]))=l
goto v
k: *_i32(a,uint32(l3))=b
j=0
goto c
w:an= *(*int32)(unsafe.Add(a,_consts[92]))
if an!=0{goto x
}
y:av= *(*int32)(unsafe.Add(a,_consts[94]))
m.T0[av].(func(*base.Module,int32))(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
d=1
e=0
goto b
g:goto w
h:h=h+1
goto m
d:G=o+2
if G<l2{o=G
goto l
}
*_i32(a,uint32(l3))=b
j=0
goto c
z:E=int32(*_u8(a,uint32(g)))
if E==0{goto d
}
u=E
v=g+1
A:if 0<=base.I32_extend8_s(u){goto B
}
C:F=int32(*_u8(a,uint32(v)))
if F!=0{u=F
v=v+1
goto A
}
goto d
n:if q==0{goto z
}
goto h
p:if r!=0{goto q
}
C=int32(*_u8(a,uint32(g)))
if C==0{goto d
}
s=C
t=g+1
D:if 0<=base.I32_extend8_s(s){goto E
}
F:D=int32(*_u8(a,uint32(t)))
if D!=0{s=D
t=t+1
goto D
}
goto d
E:aj=0
*_u8(a,uint32(b+s&255))=uint8(aj)
goto F
B:am=1
*_u8(a,uint32(b+u&255))=uint8(am)
goto C
x:ao= *(*int32)(unsafe.Add(a,_consts[100]))
ap=m.T0[ao].(func(*base.Module,int32)int32)(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=28166848
as= *(*int32)(unsafe.Add(a,_consts[98]))
*(*int32)(unsafe.Add(a,_consts[98]))=as-ap
at=28166884
au= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=au-1
goto y
}
func Fn25280(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var K,b,L,N,t,u,O,P,Q,v,w,R,S,d,T,U int32
var V,W,X,x,Y,g,Z,aa,ab,ac,y,z,h,ad,i,ae int32
var af,f,c,ag,ah,A,e,ai,aj,ak,al,am,j,k,an,ao int32
var l,ap,aq,ar,as,B,at,au,av,aw,C,ax,D,E,ay,az int32
var aA,aB,F,aC,n,o,aD,aE,p,aF,aG,aH,aI,aJ,aK,aL int32
var aM,q,r,aN,aO,s,aP,aQ,aR,aS,G,H,I,aT,aU,J int32
var aV,aW,aX int32
_,_=aq,aQ
K=m.G0
b=K-336
m.G0=b
L= *_i32(a,uint32(l1))
N= *_i32(a,uint32(L)+4)
t=10
if N&t==t{goto l
}
u=520
m:O= *_i32(a,uint32(l1)+12)
P= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(P)+4)
v=10
if Q&v==v{goto n
}
w=272
o:R= *_i32(a,uint32(l4))
*_i32(a,uint32(b)+332)=R
S= *_i32(a,uint32(l4)+4)
d=Fn16351(m,0,b+332,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if d!=0{goto p
}
if l2==0{goto c
}
aU=int32(*_u8(a,uint32(l2)+1075))
if aU&64==0{goto c
}
J= *_i32(a,uint32(l2)+2064)
if J!=0{goto q
}
e:Fn24489(m,l2,8452781,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:aX=int32(*_u8(a,uint32(l0)+20))
m.G0=b+336
return int32(uint32(aX&4)>>2)
l:u=616
goto m
n:w=352
goto o
a:return 0
p:U= *_i32(a,uint32(l0)+4)
V=Fn16566(m,U,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto r
}
am=int32(*_u8(a,uint32(O+w)+78))
if am&1==0{goto f
}
j= *_i32(a,uint32(l0)+4)
k=0
if j==k{l=k
goto g
}
an= *_i32(a,uint32(j))
if an!=0{l=k
goto g
}
ao= *_i32(a,uint32(j)+1992)
l=ao
g:if l==0{goto f
}
ap= *_i32(a,uint32(l0)+4)
aq=Fn16566(m,ap,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if l2==0{goto b
}
as=int32(*_u8(a,uint32(l2)+1075))
if as&64==0{goto b
}
B= *_i32(a,uint32(l2)+2064)
if B!=0{goto s
}
t:Fn24489(m,l2,8844822,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn16556(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
b:Fn16556(m,d)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
r:if l2==0{goto b
}
X=int32(*_u8(a,uint32(l2)+1075))
if X&64==0{goto b
}
x= *_i32(a,uint32(l2)+2064)
if x!=0{goto u
}
v:g=Fn17917(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=0
*_u8(a,uint32(b)+64)=uint8(aa)
ab=Fn18779(m,6)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+20)=ab
*_i32(a,uint32(b)+16)=9256246
y=256
z=b- -64
h=Fn24725(m,z,y,8609615,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if uint32(h)<=253{goto w
}
f=y
c=z
x:Fn17924(m,g,c,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(c)))
if ah==0{goto y
}
z: *_i32(a,uint32(b))=c
Fn24489(m,l2,8621385,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn16556(m,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto c
u:Y= *_i32(a,uint32(x)+4)
if Y<=0{goto b
}
goto v
w:i=b- -64+h
ae=0
*_u8(a,uint32(i)+2)=uint8(ae)
af=8250
*_u16(a,uint32(i))=uint16(af)
f=254-h
c=i+2
goto x
y:if g!=0{goto A
}
A=8645983
B:if g!=0{goto C
}
e=8
D:if uint32(e)<uint32(f){goto E
}
if f!=0{goto F
}
h:goto z
A:A=8646096
goto B
C:e=13
goto D
E:if e!=0{goto G
}
H:ai=0
*_u8(a,uint32(c+e))=uint8(ai)
goto h
G:base.MemoryCopy(m,c,A,e)
goto H
F:aj=0
*_u8(a,uint32(c))=uint8(aj)
goto h
f:if l2!=0{goto I
}
aG=int32(*_u8(a,uint32(l0)+20))
aH=aG|4
*_u8(a,uint32(l0)+20)=uint8(aH)
d:aI=int32(*_u8(a,uint32(l2+u)+92))
if aI&2==0{goto b
}
aJ= *_i32(a,uint32(l4)+20)
if aJ==0{goto b
}
aK= *_i32(a,uint32(d)+756)
if aK==0{goto b
}
aL= *_i32(a,uint32(l1)+12)
aM=int32(*_u8(a,uint32(aL)+440))
if aM&1!=0{goto b
}
q= *_i32(a,uint32(l0)+4)
r=0
if q==r{s=r
goto i
}
aN= *_i32(a,uint32(q))
if aN!=0{s=r
goto i
}
aO= *_i32(a,uint32(q)+36)
s=aO
i:if s!=772{goto b
}
aP=0
*_u8(a,uint32(b)+64)=uint8(aP)
aQ=Fn25291(m,l1,l2,l3,l4,b- -64)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=int32(*_u8(a,uint32(b)+64))
if aS!=1{goto b
}
G= *_i32(a,uint32(l4)+20)
H=Fn37997(m,G)
a=m.M
if uint32(H)<=9{goto J
}
K:goto b
s:at= *_i32(a,uint32(B)+4)
if at<=0{goto b
}
goto t
I:aw=int32(*_u8(a,uint32(l2)+1075))
if aw&64==0{goto j
}
C= *_i32(a,uint32(l2)+2064)
if C!=0{goto L
}
M:D= *_i32(a,uint32(l4)+20)
if D!=0{goto N
}
E=9510599
O: *_i32(a,uint32(b)+48)=E
Fn24489(m,l2,9570521,b+48)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
j:az=int32(*_u8(a,uint32(l0)+20))
aA=az|4
*_u8(a,uint32(l0)+20)=uint8(aA)
aB=int32(*_u8(a,uint32(l2)+1075))
if aB&64==0{goto d
}
F= *_i32(a,uint32(l2)+2064)
if F!=0{goto P
}
Q:n= *_i32(a,uint32(l0)+4)
o=0
if n==o{p=o
goto k
}
aD= *_i32(a,uint32(n))
if aD!=0{p=o
goto k
}
aE= *_i32(a,uint32(n)+1992)
p=aE
k: *_i32(a,uint32(b)+32)=p
Fn24489(m,l2,8426712,b+32)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto d
L:ax= *_i32(a,uint32(C)+4)
if ax<=0{goto j
}
goto M
N:E=D
goto O
P:aC= *_i32(a,uint32(F)+4)
if aC<=0{goto d
}
goto Q
J:I=H+1
if I!=0{goto R
}
S: *_i32(a,uint32(l3)+32)=1
goto K
R:base.MemoryCopy(m,l3,G,I)
goto S
q:aV= *_i32(a,uint32(J)+4)
if aV<=0{goto c
}
goto e
goto e
}
func Fn25540(m*base.Module,l0 int32)int32{var a int32
switch l0+905{case 0:goto a
case 1:goto b
case 2:goto c
case 3:goto d
case 4:goto e
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,58,59,60,61,62,63,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,90,91,92,93,94,95,96,97,98,99,100,101,102,103,104,105,106,107,108,109,110,111,112,113,114,115,116,117,118,119,120,121,122,123,124,125,126,127,128,129,130,131,132,133,134,135,136,137,138,139,140,141,142,143,144,145,146,147,148,149,150,151,152,153,154,155,156,157,158,159,160,161,162,163,164,165,166,167,168,169,170,171,172,173,174,175,176,177,178,179,180,181,182,183,184,185,186,187,188,189,190,191,192,193,194,195,196,197,198,199,200,201,202,203,204,205,206,207,208,209,210,211,212,213,214,215,216,217,218,219,220,221,222,223,224,225,226,227,228,229,230,231,232,233,234,235,236,237,238,239,240,241,242,243,244,245,246,247,248,249,250,251,252,253,254,255,256,257,258,259,260,261,262,263,264,265,266,267,268,269,270,271,272,273,274,275,276,277,278,279,280,281,282,283,284,285,286,287,288,289,290,291,292,293,294,295,296,297,298,299,300,301,302,303,304,305,306,307,308,309,310,311,312,313,314,315,316,317,318,319,320,321,322,323,324,325,326,327,328,329,330,331,332,333,334,335,336,337,338,339,340,341,342,343,344,345,346,347,348,349,350,351,352,353,354,355,356,357,358,359,360,361,362,363,364,365,366,367,385:goto f
case 368:goto g
case 369:goto h
case 370:goto i
case 371:goto j
case 372:goto k
case 373:goto l
case 374:goto m
case 375:goto n
case 376:goto o
case 377:goto p
case 378:goto q
case 379:goto r
case 380:goto s
case 381:goto t
case 382:goto u
case 383:goto v
case 384:goto w
case 386:goto x
case 387:goto y
case 388:goto z
case 389:goto A
case 390:goto B
case 391:goto C
case 392:goto D
case 393:goto E
case 394:goto F
case 395:goto G
case 396:goto H
case 397:goto I
case 398:goto J
case 399:goto K
case 400:goto L
case 401:goto M
case 402:goto N
case 403:goto O
case 404:goto P
default:}
if l0==0{a=8546698
goto Q
}
f:a=8984268
Q:return a
a:return 8933204
g:return 8595096
b:return 9049275
c:return 8849130
d:return 9060292
e:return 8402354
h:return 8932834
i:return 8799831
j:return 8647445
k:return 9045665
l:return 8941492
m:return 9026714
n:return 8846342
o:return 8782736
p:return 8671278
q:return 9215392
r:return 8735527
s:return 8720935
t:return 8646998
u:return 8646745
v:return 9018200
w:return 8647198
x:return 8892496
y:return 8809508
z:return 8484807
A:return 9024240
B:return 9049827
C:return 8892233
D:return 9018330
E:return 8782116
F:return 8846373
G:return 9018546
H:return 8954436
I:return 9049804
J:return 9285035
K:return 8541680
L:return 8647063
M:return 8809529
N:return 8742246
O:return 8994827
P:return 8487519
}
func Fn25552(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,aB,b,N,O,s,j,e,aC,aD,aE,aF,aG,aH,aI,aJ int32
var t,u,P,Q,R,v,S,aK,aL,T,U,V,W,c,aM,k int32
var l,w,X,x,Y,y,n,aN,Z,aa,ab,aO,ac,ad,ae,af int32
var ag,ah,aP,ai,z,aQ,aR,f,o,aj,A,aS,ak,al,aT,g int32
var am,aU,B,an,C,aV,ao,ap,aq,aW,D,E,aX,aY,F,ar int32
var as,at,h,au,av,aZ,G,H,aw,a0,p,a1,a2,q int32
var ax,I,a3,i,J,ay,K,r,L,az,aA int64
_=aM
d=0
ax=0
aB=m.G0
b=aB-16
m.G0=b
if l2==d{c=d
goto h
}
N=l2&3
if 4<=uint32(l2){goto i
}
P=d
Q=d
j:R=P
v=l1+Q
S=N
k:aK=int32(*_u8(a,uint32(v)))
aL= *_i32(a,uint32(aK<<3)+uint32(_consts[108]))
T=aL+R
U=1
V=S-U
if V!=0{R=T
v=v+U
S=V
goto k
}
W=T
l:c=int32(uint32(W+7)>>3)
h:aM=base.B2i32(uint32(c)<uint32(l2))
if uint32(c)<uint32(l2){goto m
}
k=l2
n:if 127<=uint32(k){goto o
}
if uint32(c)<uint32(l2){goto p
}
ab=0
q:aO=ab|k
*_u8(a,uint32(b))=uint8(aO)
ag=1
r:ah=Fn25440(m,l0,b,ag)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if ah!=0{q=ah
goto b
}
if uint32(c)<uint32(l2){goto s
}
a1=Fn25440(m,l0,l1,l2)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
q=a1
b:m.G0=b+16
return q
d: *_u8(a,uint32(ad))=uint8(ae)
ag=af
goto r
t:if uint32(c)<uint32(l2){goto u
}
ac=127
v: *_u8(a,uint32(b))=uint8(ac)
ad=b|1
ae=l
af=2
goto d
i:O=d
s=d
w:j=l1+s
e=3
aC=int32(*_u8(a,uint32(j+e)))
aD= *_i32(a,uint32(aC<<(uint(e)%32))+uint32(_consts[108]))
aE=int32(*_u8(a,uint32(j+2)))
aF= *_i32(a,uint32(aE<<(uint(e)%32))+uint32(_consts[108]))
aG=int32(*_u8(a,uint32(j+1)))
aH= *_i32(a,uint32(aG<<(uint(e)%32))+uint32(_consts[108]))
aI=int32(*_u8(a,uint32(j)))
aJ= *_i32(a,uint32(aI<<(uint(e)%32))+uint32(_consts[108]))
t=aD+(aF+(aH+(aJ+O)))
u=s+4
if l2&-4!=u{O=t
s=u
goto w
}
if N==0{W=t
goto l
}
P=t
Q=u
goto j
m:k=c
goto n
o:l=k-127
if uint32(l)<128{goto t
}
w=l
X=2
x:x=X+1
if 16383<uint32(w){w=int32(uint32(w)>>7)
X=x
goto x
}
if 14<uint32(x-2){q= -523
goto b
}
if uint32(c)<uint32(l2){goto y
}
Y=127
z: *_u8(a,uint32(b))=uint8(Y)
y=b|1
n=l
A:aN=n|128
*_u8(a,uint32(y))=uint8(aN)
Z=y+1
aa=int32(uint32(n)>>7)
if 16383<uint32(n){y=Z
n=aa
goto A
}
ad=Z
ae=aa
af=x
goto d
y:Y= -1
goto z
p:ab= -128
goto q
u:ac= -1
goto v
a:return 0
s:if l2==0{goto B
}
ai=l1+l2
z= *_i32(a,uint32(l0)+4)
aQ= *_i32(a,uint32(z)+8)
aR= *_i32(a,uint32(z)+16)
f=l1
o=0
aj=z
A=aQ-aR
I=ax
e:aS=int32(*_u8(a,uint32(f)))
ak=aS<<3
a3=int64(*_u32(a,uint32(ak)+uint32(_consts[109])))
al=32
i=a3<<(uint(base.I64_extend_i32_u(al-o))%64)|I
aT= *_i32(a,uint32(ak)+uint32(_consts[108]))
g=aT+o
if uint32(g)<uint32(al){goto C
}
if 3<uint32(A){goto D
}
ap=g
J=i
E:aq=Fn25442(m,l0,base.I32_wrap_i64(int64(uint64(J)>>56)))
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aq!=0{p=aq
goto c
}
ay=J<<8
D=ap-8
if 7<uint32(D){ap=D
J=ay
goto E
}
E= *_i32(a,uint32(l0)+4)
aX= *_i32(a,uint32(E)+8)
aY= *_i32(a,uint32(E)+16)
F=D
ar=E
K=ay
as=aX-aY
F:at=f+1
if at!=ai{f=at
o=F
aj=ar
A=as
I=K
goto e
}
h=F
r=K
f:if 8<=uint32(h){goto G
}
H=h
aA=r
H:if H!=0{goto I
}
g:p=0
c:q=p
goto b
B:h=0
r=ax
goto f
C:am=f+1
if am!=ai{f=am
o=g
I=i
goto e
}
h=g
r=i
goto f
D:aU= *_i32(a,uint32(aj)+16)
B=base.I32_wrap_i64(int64(uint64(i)>>32))
an=8
*_i32(a,uint32(aU))=int32(uint32((B^base.I32_rotr(B,int32(16)))&-16711936)>>(uint(an)%32))^base.I32_rotr(B,an)
C= *_i32(a,uint32(l0)+4)
aV= *_i32(a,uint32(C)+16)
ao=4
*_i32(a,uint32(C)+16)=aV+ao
F=g-32
ar=C
K=i<<32
as=A-ao
goto F
G:au=h
L=r
J:av=Fn25442(m,l0,base.I32_wrap_i64(int64(uint64(L)>>56)))
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
if av!=0{p=av
goto c
}
az=L<<8
G=au-8
if 7<uint32(G){au=G
L=az
goto J
}
H=G
aA=az
goto H
I:aw=Fn25442(m,l0,(base.I32_wrap_i64(int64(uint64(aA)>>56))|(int32(base.Ui32(int32(256))>>(uint(H)%32))-1))&255)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aw!=0{p=aw
goto c
}
goto g
goto g
}
func Fn25596(m*base.Module,l0 int32)int32{a:=m.M
var o,Q,R,S,d,T,b,U,V,W,h,X,c,Y,Z,p int32
var v,w,x,aa,y,ab,ac,ad,e,ae,af,ag,i,z,ah,q int32
var A,B,j,ai,C,aj,ak,al,am,an,r,D,k,ao,ap,s int32
var aq,ar,f,E,t,as,F,at,g,G,au,av,u,H,I,aw int32
var ax,J,ay,az,aA,aB,aC,K,aD,aE,l,n,aF,aG,L,aH int32
var aI,N,aJ,aK,O,aL,aM,aN,aO,P int32
_,_,_,_=ab,af,aj,al
o=0
Q=m.G0
R=m.G4
if Q-R<65536{goto i
}
S=m.G0
d=S-16
m.G0=d
T= *_i32(a,uint32(l0)+564)
if T==0{goto j
}
k:b= *_i32(a,uint32(l0)+76)
U=int32(*_u8(a,uint32(l0)+44))
if U!=0{goto e
}
V= *_i32(a,uint32(b)+356)
if V!=0{goto e
}
W=m.G0
h=W-16
m.G0=h
X=int32(*_u8(a,uint32(l0)+44))
if X!=0{goto l
}
c= *_i32(a,uint32(l0)+76)
Y=int32(*_u8(a,uint32(l0)+45))
if Y!=0{i=o
goto d
}
Z=96
*_u8(a,uint32(h)+11)=uint8(Z)
p= *_i32(a,uint32(l0)+48)
v=8
*_i32(a,uint32(h+12))=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(p,v)
w=0
x=Fn25764(m,c,h+11,5,w,w)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if x!=0{goto m
}
ad=1
*_u8(a,uint32(l0)+45)=uint8(ad)
i=o
d:z= *_i32(a,uint32(l0)+544)
switch z{case 0:goto n
default:r=i
D=z
case 2:goto f
}
o:if D!=3{f=r
goto c
}
k=r
p:ao=int32(*_u8(a,uint32(l0)+64))
if ao!=0{f=k
goto c
}
if k!=0{f=k
goto c
}
q:ap= *_i32(a,uint32(c)+356)
if ap== -1{goto r
}
s=Fn25763(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=int32(*_u8(a,uint32(l0)+64))
if ar!=0{f=s
goto c
}
if s==0{goto q
}
f=s
c:E= -37
if f==E{g=E
goto b
}
t=f
s:as=1
*_u8(a,uint32(l0)+44)=uint8(as)
F= *_i32(a,uint32(l0)+84)
if F!=0{goto t
}
u: *_i32(a,uint32(l0)+544)=0
g=t&(t>>31)
b:m.G0=h+16
if g== -37{P= -37
goto g
}
e: *_i32(a,uint32(l0)+564)=0
G= *_i32(a,uint32(l0)+24)
if G!=0{goto v
}
w:u= *_i32(a,uint32(l0)+28)
H=8
*_i32(a,uint32(d+12))=int32(uint32((u^base.I32_rotr(u,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(u,H)
x:I=4
aw=Fn25733(m,b,94,d+8,d+I,1,d+12,I)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw<0{goto y
}
z:aA= *_i32(a,uint32(d)+8)
aB= *_i32(a,uint32(b)+12)
m.T0[aB].(func(*base.Module,int32,int32))(m,aA,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto x
i:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(l0)+564)=2
goto k
g:m.G0=d+16
return P
l: *_i32(a,uint32(l0)+544)=0
g=o
goto b
A:e=Fn25714(m,c,-7,8798990)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if e== -37{goto B
}
if e==0{i=e
goto d
}
af=Fn25714(m,c,e,8421207)
a=m.M
ag=m.ExcPending
if ag==0{i=e
goto d
}
a:return 0
m:y= -37
if x!=y{goto A
}
ab=Fn25714(m,c,-37,9285002)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
g=y
goto b
B:g=e
goto b
f:B=0
j=Fn25764(m,c,l0+548,5,B,B)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if j!=0{goto C
}
*_i32(a,uint32(l0)+544)=3
k=0
goto p
n:ah=97
*_u8(a,uint32(l0)+548)=uint8(ah)
q= *_i32(a,uint32(l0)+48)
A=8
*_i32(a,uint32(l0+549))=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(A)%32))^base.I32_rotr(q,A)
*_i32(a,uint32(l0)+544)=2
goto f
D:al=Fn25714(m,c,j,8421354)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+544)
r=j
D=an
goto o
C:C= -37
if j!=C{goto D
}
aj=Fn25714(m,c,-37,8798826)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
g=C
goto b
r:t=0
goto s
t:m.T0[F].(func(*base.Module,int32,int32,int32,int32))(m,c,c,l0,l0+80)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto u
v:au= *_i32(a,uint32(b)+12)
m.T0[au].(func(*base.Module,int32,int32))(m,G,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto w
E:K= *_i32(a,uint32(l0)+12)
if K!=0{goto F
}
G:l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l0)+4)
if n!=0{goto H
}
aF= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aF)+4)=l
I:if l!=0{goto J
}
aG= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(aG))=n
K:L= *_i32(a,uint32(l0)+92)
if L!=0{goto L
}
M:N= *_i32(a,uint32(l0)+436)
if N!=0{goto N
}
O:O= *_i32(a,uint32(l0)+460)
if O!=0{goto P
}
h:aN= *_i32(a,uint32(b)+12)
m.T0[aN].(func(*base.Module,int32,int32))(m,l0,b)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
P=0
goto g
y:J=4
ay=Fn25733(m,b,95,d+8,d+J,1,d+12,J)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay<0{goto E
}
goto z
F:aD= *_i32(a,uint32(b)+12)
m.T0[aD].(func(*base.Module,int32,int32))(m,K,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto G
H: *_i32(a,uint32(n))=l
goto I
J: *_i32(a,uint32(l)+4)=n
goto K
L:aH= *_i32(a,uint32(b)+12)
m.T0[aH].(func(*base.Module,int32,int32))(m,L,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto M
N:aJ= *_i32(a,uint32(b)+12)
m.T0[aJ].(func(*base.Module,int32,int32))(m,N,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto O
P:aL= *_i32(a,uint32(b)+12)
m.T0[aL].(func(*base.Module,int32,int32))(m,O,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto h
goto h
}
func Fn25788(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var au,b,O,P,h,v,l,Q,R,S,w,c,av,d,x,aw int32
var T,y,ax,U,z,ay,V,W,X,az,Y,A,aA,Z,B,aB int32
var aC,aD,aE,i,C,aa,D,E,ab,n,ac,o,aF,f,ad,ae int32
var F,G,af,p,ag,j,aG,e,ah,ai,H,I,aj,q,ak,k int32
var aH,g,al,am,J,K,an,r,ao,s,aI,aJ,ap,t,aK,aL int32
var aq,ar,L,as,at,aM,N,aN,u int32
var aO int64
au=m.G0
b=au-1040
m.G0=b
O=0
P= -1
l:if P!=1{goto m
}
S=O
n:w=0
if S!=0{u=w
goto b
}
*_i32(a,uint32(b)+356)=0
*_i32(a,uint32(b)+348)=16655
*_i32(a,uint32(b)+352)=b+16
c=b+184
av=m.G0
d=av-128
m.G0=d
x=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if x!=49{goto o
}
p:if x==0{goto a
}
T=46
y=int32(*(*uint8)(unsafe.Add(a,_consts[111])))
if y!=T{goto q
}
r:U=base.B2i32(x==T)+base.B2i32(y==46)
if 1<uint32(U){goto a
}
if y==0{goto a
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[112])))
if z!=54{goto s
}
t:V=U+base.B2i32(z==46)
if 1<uint32(V){goto a
}
if z==0{goto a
}
W=int32(*(*uint8)(unsafe.Add(a,_consts[113])))
X=base.B2i32(W==46)
if X==0{goto u
}
v:Y=X+V
if 1<uint32(Y){goto a
}
if W==0{goto a
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[114])))
if A!=53{goto w
}
x:Z=Y+base.B2i32(A==46)
if 1<uint32(Z){goto a
}
if A==0{goto a
}
B=int32(*(*uint8)(unsafe.Add(a,_consts[115])))
if B!=56{goto y
}
z:if 1<uint32(Z+base.B2i32(B==46)){goto a
}
if B==0{goto a
}
aC=int32(*(*uint8)(unsafe.Add(a,_consts[116])))
if aC==0{goto a
}
aD= *_i32(a,uint32(c)+220)
*_i32(a,uint32(c)+220)=aD|131072
a:aE=int32(*_u8(a,uint32(c)+222))
if aE&2!=0{goto A
}
ap=1
B:m.G0=d+128
if ap==0{u=w
goto b
}
t=Fn25829(m,b+184,856)
a=m.M
aK=m.ExcPending
if aK!=0{goto f
}
if t==0{u=w
goto b
}
*_i32(a,uint32(b)+456)=t
*_i32(a,uint32(b)+452)=16656
*_i32(a,uint32(b)+448)=16657
*_i32(a,uint32(b)+356)=0
*_i64(a,uint32(b)+348)=0
base.MemoryCopy(m,t,b+184,int32(856))
u=t
b:m.G0=b+1040
return u
f:aL=int32(m.ExcTag)
aO=int64(m.ExcVals[0])
m.ExcPending=0
if aL==0{goto C
}
m.ExcPending=1
D:return 0
m:h=b+184
base.MemoryFill(m,h,int32(0),int32(856))
*_i64(a,uint32(b)+972)=34359738368001000
*_i64(a,uint32(b)+964)=4294967297000000
if h!=0{goto E
}
F:l=b+184
if l!=0{goto G
}
H:Q=b+16
R=b+12
if R==0{goto I
}
*_i32(a,uint32(Q)+4)=1
*_i32(a,uint32(Q))=R
S=0
goto n
E:v=0
*_i32(a,uint32(h)+760)=v
*_i32(a,uint32(h)+756)=v
*_i32(a,uint32(h)+752)=v
goto F
G: *_i32(a,uint32(l)+180)=l2
*_i32(a,uint32(l)+176)=l1
*_i32(a,uint32(l)+184)=l0
goto H
I:base.Wasm_trap_unreachable()
for{}
o:aw= *_i32(a,uint32(c)+220)
*_i32(a,uint32(c)+220)=aw|131072
goto p
q:ax= *_i32(a,uint32(c)+220)
*_i32(a,uint32(c)+220)=ax|131072
goto r
s:ay= *_i32(a,uint32(c)+220)
*_i32(a,uint32(c)+220)=ay|131072
goto t
u:az= *_i32(a,uint32(c)+220)
*_i32(a,uint32(c)+220)=az|131072
goto v
w:aA= *_i32(a,uint32(c)+220)
*_i32(a,uint32(c)+220)=aA|131072
goto x
y:aB= *_i32(a,uint32(c)+220)
*_i32(a,uint32(c)+220)=aB|131072
goto z
A:i=0
C=128
if d==i{f=i
goto J
}
aa=int32(*(*uint8)(unsafe.Add(a,_consts[117])))
if aa==0{o=i
goto g
}
D=9510162
E=i
ab=aa
K: *_u8(a,uint32(d+E))=uint8(ab)
n=E+1
ac=int32(*_u8(a,uint32(D)))
if ac==0{o=n
goto g
}
if uint32(n)<127{D=D+1
E=n
ab=ac
goto K
}
o=n
g:aF=0
*_u8(a,uint32(d+o))=uint8(aF)
f=o
J:if d==0{e=f
goto h
}
if uint32(C)<=uint32(f){e=f
goto h
}
ad=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if ad==0{j=f
goto c
}
ae=127
if uint32(ae)<=uint32(f){j=f
goto c
}
F=9368331
G=f
af=ad
L: *_u8(a,uint32(d+G))=uint8(af)
p=G+1
ag=int32(*_u8(a,uint32(F)))
if ag==0{j=p
goto c
}
if uint32(p)<uint32(ae){F=F+1
G=p
af=ag
goto L
}
j=p
c:aG=0
*_u8(a,uint32(d+j))=uint8(aG)
e=j
h:if d==0{g=e
goto i
}
if uint32(C)<=uint32(e){g=e
goto i
}
ah=int32(*(*uint8)(unsafe.Add(a,_consts[118])))
if ah==0{k=e
goto d
}
ai=127
if uint32(ai)<=uint32(e){k=e
goto d
}
H=9605911
I=e
aj=ah
M: *_u8(a,uint32(d+I))=uint8(aj)
q=I+1
ak=int32(*_u8(a,uint32(H)))
if ak==0{k=q
goto d
}
if uint32(q)<uint32(ai){H=H+1
I=q
aj=ak
goto M
}
k=q
d:aH=0
*_u8(a,uint32(d+k))=uint8(aH)
g=k
i:if d==0{goto j
}
if uint32(C)<=uint32(g){goto j
}
al=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if al==0{s=g
goto e
}
am=127
if uint32(am)<=uint32(g){s=g
goto e
}
J=9368331
K=g
an=al
N: *_u8(a,uint32(d+K))=uint8(an)
r=K+1
ao=int32(*_u8(a,uint32(J)))
if ao==0{s=r
goto e
}
if uint32(r)<uint32(am){J=J+1
K=r
an=ao
goto N
}
s=r
e:aI=0
*_u8(a,uint32(d+s))=uint8(aI)
j:Fn25808(m,c,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto f
}
ap=i
goto B
C:aq=int32(aO)
m.G0=b
ar= *_i32(a,uint32(aq+4))
L= *_i32(a,uint32(aq))
as=b+12
at= *_i32(a,uint32(L)+4)
if at==0{goto k
}
if as==0{goto k
}
aM= *_i32(a,uint32(L))
if aM==as{goto O
}
N=0
P:if N==0{goto Q
}
O=ar
P=N
goto l
k:base.Wasm_trap_unreachable()
for{}
O:N=at
goto P
Q:Fn14365(m,L,ar)
a=m.M
aN=m.ExcPending
if aN!=0{goto D
}
base.Wasm_trap_unreachable()
for{}
}
func Fn26807(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var cJ,g,z,cK,cL,k,d,h,cM,A,bY,bZ,cN,cO,c,b int32
var cP,cQ,B,l,cR,r,R,cS,S,s,C,D,E,b0,b1,b2 int32
var b3,T,U,V,W,X,Y,Z,aa,ab,ac,ad,b4,cT,cU,cV int32
var b5,ae,b6,b7,b8,b9,F,af,ag,ah,ai,aj,ak,al,t,am int32
var an,ao,cW,cX,ca,cY,cZ,n,cb,c0,c1,c2,cc,ap,cd,aq int32
var ce,G,ar,as,at,au,av,aw,ax,H,ay,az,c3,c4,I,cf int32
var c5,c6,c7,aA,aB,aC,aD,aE,aF,aG,aH,aI,J,aJ,aK,c8 int32
var K,c9,cg,da,db,dc,L,aL,dd,aM,aN,aO,de,aP,aQ,N int32
var aR,df,u,aS,o,ch,dg,aT,aU,aV,ci,cj,ck,cl,aW,aX int32
var aY,aZ,a0,a1,a2,a3,a4,a5,a6,cm,dh,di,dj,cn,a7,f int32
var e,dk,dl,O,p,dm,co,a8,dn,a9,v,cp,cq,cr,cs,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,ct,do,dp,dq,w,dr,cu int32
var cv,cw,cx,bk,bl,bm,bn,bo,bp,x,bq,br,bs,q,ds,dt int32
var cy,du,dv,bt,cz,dw,dx,dy,cA,bu,cB,bv,bw,bx,by,bz int32
var bA,bB,P,bC,bD,bE,dz,dA,i,cC,dB,dC,dD,bF,bG,bH int32
var bI,bJ,bK,Q,bL,bM,bN,dE,j,dF,cD,dG,dH,dI,dJ,cE int32
var cF,cG,cH,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,cI,dK,dL int32
var dM,y int32
cJ=m.G0
g=cJ-16384
m.G0=g
z=l0+l2*1336
cK= *_i32(a,uint32(z+20))
cL= *_i32(a,uint32(z+24))
k=int32(*_u8(a,uint32(l1<<2+24791040+cK<<1+cL)))
d= *_i32(a,uint32(z+44))
h= *_i32(a,uint32(z+28))
cM= *_i32(a,uint32(l0)+4048)
A= *_i32(a,uint32(cM))
bY=int32(*_i8(a,uint32(A)+65))
bZ=int32(*_u16(a,uint32(A)+155))
cN= *_i32(a,uint32(l0)+uint32(_consts[119]))
cO=int32(*_u8(a,uint32(cN)+140))
if cO&8!=0{goto g
}
f=int32(*_u8(a,uint32(k)+uint32(_consts[120])))
e=int32(*_u8(a,uint32(k)+uint32(_consts[121])))
if bZ&1024!=0{goto h
}
dJ=int32(*_u8(a,uint32(A)+64))
cE=0
if cE<f{goto i
}
cF=cE
j:cG=0
if cG<e{goto k
}
cH=cG
l:bO=h
bP=l5
bQ=l3
bR=dJ*22528+k<<10+24929568
bS=0
m:if bS==cF{goto a
}
bT=bO
bU=cH
bV=bP
bW=bQ
bX=bR
n:if bU!=0{goto o
}
bO=bO+d
bP=bP+l6
bQ=bQ+l4
bR=bR+e
bS=bS+1
goto m
a:m.G0=g+16384
return
g:c=int32(*_u8(a,uint32(k)+uint32(_consts[120])))
b=int32(*_u8(a,uint32(k)+uint32(_consts[121])))
if bZ&1024!=0{goto p
}
aL=int32(*_u8(a,uint32(k)+uint32(_consts[125])))
dd=int32(*_u8(a,uint32(A)+64))
switch dd-1{case 0:goto q
case 1:goto r
case 2:goto s
default:}
aT=c
aU=g
t:if aT==0{goto b
}
if b!=0{goto u
}
v:aT=aT-1
aU=aU+b
goto t
p:if int32(1)<<(uint(l1)%32)&787448==0{goto a
}
cP= *_i32(a,uint32(l1<<4)+uint32(_consts[122]))
cQ= *_i32(a,uint32(cP+bY<<2))
B=cQ+24798208
l=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
cR=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
r=1
R=base.B2i32(cR<<(uint(r)%32)==b)
cS=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
S=base.B2i32(cS<<(uint(r)%32)==c)
s=0
C=l3<<(uint(r)%32)
D=l5<<(uint(r)%32)
E=h<<(uint(r)%32)
if R|S==s{goto w
}
if R!=1{goto e
}
if S!=1{goto e
}
b6=0
if b6<c{goto x
}
b7=b6
y:b8=0
if b8<b{goto z
}
b9=b8
A:F=1
af=E
ag=B
ah=C
ai=D
aj=s
B:if aj==b7{goto c
}
ak=ai
al=b9
t=ag
am=af
an=ah
C:if al!=0{goto D
}
af=af+d<<(uint(F)%32)
ag=ag+l<<(uint(F)%32)
ah=l4<<(uint(F)%32)+ah
ai=l6<<(uint(F)%32)+ai
aj=aj+1
goto B
c:goto a
w:b0=0
if b0<c{goto E
}
b1=b0
F:b2=0
if b2<b{goto G
}
b3=b2
H:T=1
U=E
V=B
W=C
X=D
Y=s
I:if Y==b1{goto c
}
Z=V
aa=U
ab=b3
ac=W
ad=X
J:if ab!=0{goto K
}
U=U+d<<(uint(T)%32)
V=V+l
W=l4<<(uint(T)%32)+W
X=l6<<(uint(T)%32)+X
Y=Y+1
goto I
E:b1=c
goto F
G:b3=b
goto H
K:b4=int32(*_u8(a,uint32(Z)))
cT=int32(*_u16(a,uint32(ad)))
cU=int32(*_u16(a,uint32(ac)))
cV=int32(uint32(b4*cT+cU*(64-b4)+32)>>6)
*_u16(a,uint32(aa))=uint16(cV)
b5=1
ae=2
Z=Z+b5
aa=aa+ae
ab=ab-b5
ac=ac+ae
ad=ad+ae
goto J
e:cc=0
if cc<c{goto L
}
ap=cc
M:cd=0
if cd<b{goto N
}
aq=cd
O:ce=0
if base.B2i32(S==ce)&base.B2i32(R==1)==ce{goto P
}
aB=1
aC=E
aD=B
aE=C
aF=D
aG=s
Q:if aG==ap{goto c
}
aH=aF
aI=aq
J=aD
aJ=aC
aK=aE
R:if aI!=0{goto S
}
aC=aC+d<<(uint(aB)%32)
aD=aD+l
aE=l4<<(uint(aB)%32)+aE
aF=l6<<(uint(aB)%32)+aF
aG=aG+1
goto Q
x:b7=c
goto y
z:b9=b
goto A
D:ao=1
cW=int32(*_u8(a,uint32(t+ao)))
cX=int32(*_u8(a,uint32(t)))
ca=l+t
cY=int32(*_u8(a,uint32(ca)))
cZ=int32(*_u8(a,uint32(ca+ao)))
n=2
cb=int32(uint32(cW+(cX+cY)+cZ+n)>>(uint(n)%32))
c0=int32(*_u16(a,uint32(ak)))
c1=int32(*_u16(a,uint32(an)))
c2=int32(uint32(cb*c0+c1*(64-cb)+32)>>6)
*_u16(a,uint32(am))=uint16(c2)
ak=ak+n
al=al-ao
t=t+n
am=am+n
an=an+n
goto C
L:ap=c
goto M
N:aq=b
goto O
P:G=1
ar=E
as=B
at=C
au=D
av=s
T:if av==ap{goto c
}
aw=au
ax=aq
H=as
ay=ar
az=at
U:if ax==0{ar=ar+d<<(uint(G)%32)
as=as+l<<(uint(G)%32)
at=l4<<(uint(G)%32)+at
au=l6<<(uint(G)%32)+au
av=av+1
goto T
}
c3=int32(*_u8(a,uint32(H)))
c4=int32(*_u8(a,uint32(l+H)))
I=1
cf=int32(uint32(c3+c4+I)>>(uint(I)%32))
c5=int32(*_u16(a,uint32(aw)))
c6=int32(*_u16(a,uint32(az)))
c7=int32(uint32(cf*c5+c6*(64-cf)+32)>>6)
*_u16(a,uint32(ay))=uint16(c7)
aA=2
aw=aw+aA
ax=ax-I
H=H+I
ay=ay+aA
az=az+aA
goto U
S:c8=int32(*_u8(a,uint32(J)))
K=1
c9=int32(*_u8(a,uint32(J+K)))
cg=int32(uint32(c8+c9+K)>>(uint(K)%32))
da=int32(*_u16(a,uint32(aH)))
db=int32(*_u16(a,uint32(aK)))
dc=int32(uint32(cg*da+db*(64-cg)+32)>>6)
*_u16(a,uint32(aJ))=uint16(dc)
L=2
aH=aH+L
aI=aI-K
J=J+L
aJ=aJ+L
aK=aK+L
goto R
b:aV=1
ci=0
if ci<c{goto V
}
cj=ci
W:ck=0
if ck<b{goto X
}
cl=ck
Y:aW=1
aX=h<<(uint(aV)%32)
aY=g
aZ=l3<<(uint(aV)%32)
a0=l5<<(uint(aV)%32)
a1=0
Z:if a1==cj{goto a
}
a2=aY
a3=aX
a4=cl
a5=aZ
a6=a0
aa:if a4!=0{goto ab
}
aX=aX+d<<(uint(aW)%32)
aY=aY+b
aZ=l4<<(uint(aW)%32)+aZ
a0=l6<<(uint(aW)%32)+a0
a1=a1+1
goto Z
s:u=0
aS=g
ac:if u==c{goto b
}
o=0
ad:if base.B2i32(o==b)==0{goto ae
}
u=u+1
aS=aS+b
goto ac
r:aP=g
aQ=0
af:if c==aQ{goto b
}
N=0
aR=24929440
ag:if base.B2i32(N==b)==0{goto ah
}
aP=aP+b
aQ=aQ+1
goto af
q:aM=c
aN=g
aO=24929440
ai:if aM==0{goto b
}
if b!=0{goto aj
}
ak:aM=aM-1
aN=aN+b
aO=aL+aO
goto ai
aj:de=int32(*_u8(a,uint32(aO)))
base.MemoryFill(m,aN,de,b)
goto ak
ah:df=int32(*_u8(a,uint32(aR)))
*_u8(a,uint32(N+aP))=uint8(df)
N=N+1
aR=aL+aR
goto ag
ae:if uint32(u)<uint32(o){goto al
}
ch=o
am:dg=int32(*_u8(a,uint32(ch*aL)+uint32(_consts[126])))
*_u8(a,uint32(o+aS))=uint8(dg)
o=o+1
goto ad
al:ch=u
goto am
u:base.MemoryFill(m,aU,int32(32),b)
goto v
V:cj=c
goto W
X:cl=b
goto Y
ab:cm=int32(*_u8(a,uint32(a2)))
dh=int32(*_u16(a,uint32(a6)))
di=int32(*_u16(a,uint32(a5)))
dj=int32(uint32(cm*dh+di*(64-cm)+32)>>6)
*_u16(a,uint32(a3))=uint16(dj)
cn=1
a7=2
a2=a2+cn
a3=a3+a7
a4=a4-cn
a5=a5+a7
a6=a6+a7
goto aa
h:if int32(1)<<(uint(l1)%32)&787448==0{goto a
}
dk= *_i32(a,uint32(l1<<4)+uint32(_consts[122]))
dl= *_i32(a,uint32(dk+bY<<2))
O=dl+24798208
p=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
dm=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
co=1
a8=base.B2i32(dm<<(uint(co)%32)==e)
dn=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
a9=base.B2i32(dn<<(uint(co)%32)==f)
v=0
if a8|a9==v{goto an
}
dr=base.B2i32(a8!=1)
if a8!=1{goto f
}
if a9!=1{goto f
}
cu=0
if cu<f{goto ao
}
cv=cu
ap:cw=0
if cw<e{goto aq
}
cx=cw
ar:bk=h
bl=l5
bm=l3
bn=O
bo=v
as:if bo==cv{goto d
}
bp=cx
x=bn
bq=bm
br=bk
bs=bl
at:if bp!=0{goto au
}
bk=bk+d
bl=bl+l6
bm=bm+l4
bn=bn+p<<1
bo=bo+1
goto as
d:goto a
an:cp=0
if cp<f{goto av
}
cq=cp
aw:cr=0
if cr<e{goto ax
}
cs=cr
ay:ba=h
bb=l5
bc=l3
bd=O
be=v
az:if be==cq{goto d
}
bf=ba
bg=cs
bh=bb
bi=bc
bj=bd
aA:if bg!=0{goto aB
}
ba=ba+d
bb=bb+l6
bc=bc+l4
bd=bd+p
be=be+1
goto az
av:cq=f
goto aw
ax:cs=e
goto ay
aB:ct=int32(*_u8(a,uint32(bj)))
do=int32(*_u8(a,uint32(bh)))
dp=int32(*_u8(a,uint32(bi)))
dq=int32(uint32(ct*do+dp*(64-ct)+32)>>6)
*_u8(a,uint32(bf))=uint8(dq)
w=1
bf=bf+w
bg=bg-w
bh=bh+w
bi=bi+w
bj=bj+w
goto aA
f:cA=0
if cA<f{goto aC
}
bu=cA
aD:cB=0
if cB<e{goto aE
}
bv=cB
aF:if dr|a9!=0{goto aG
}
bF=h
bG=l5
bH=l3
bI=O
bJ=v
aH:if bJ==bu{goto d
}
bK=bv
Q=bI
bL=bH
bM=bF
bN=bG
aI:if bK!=0{goto aJ
}
bF=bF+d
bG=bG+l6
bH=bH+l4
bI=bI+p
bJ=bJ+1
goto aH
ao:cv=f
goto ap
aq:cx=e
goto ar
au:q=1
ds=int32(*_u8(a,uint32(x+q)))
dt=int32(*_u8(a,uint32(x)))
cy=p+x
du=int32(*_u8(a,uint32(cy)))
dv=int32(*_u8(a,uint32(cy+q)))
bt=2
cz=int32(uint32(ds+(dt+du)+dv+bt)>>(uint(bt)%32))
dw=int32(*_u8(a,uint32(bs)))
dx=int32(*_u8(a,uint32(bq)))
dy=int32(uint32(cz*dw+dx*(64-cz)+32)>>6)
*_u8(a,uint32(br))=uint8(dy)
bp=bp-q
x=x+bt
bq=bq+q
br=br+q
bs=bs+q
goto at
aC:bu=f
goto aD
aE:bv=e
goto aF
aG:bw=h
bx=l5
by=l3
bz=O
bA=v
aK:if bA==bu{goto d
}
bB=bv
P=bz
bC=by
bD=bw
bE=bx
aL:if bB==0{bw=bw+d
bx=bx+l6
by=by+l4
bz=bz+p<<1
bA=bA+1
goto aK
}
dz=int32(*_u8(a,uint32(P)))
dA=int32(*_u8(a,uint32(p+P)))
i=1
cC=int32(uint32(dz+dA+i)>>(uint(i)%32))
dB=int32(*_u8(a,uint32(bE)))
dC=int32(*_u8(a,uint32(bC)))
dD=int32(uint32(cC*dB+dC*(64-cC)+32)>>6)
*_u8(a,uint32(bD))=uint8(dD)
bB=bB-i
P=P+i
bC=bC+i
bD=bD+i
bE=bE+i
goto aL
aJ:dE=int32(*_u8(a,uint32(Q)))
j=1
dF=int32(*_u8(a,uint32(Q+j)))
cD=int32(uint32(dE+dF+j)>>(uint(j)%32))
dG=int32(*_u8(a,uint32(bN)))
dH=int32(*_u8(a,uint32(bL)))
dI=int32(uint32(cD*dG+dH*(64-cD)+32)>>6)
*_u8(a,uint32(bM))=uint8(dI)
bK=bK-j
Q=Q+2
bL=bL+j
bM=bM+j
bN=bN+j
goto aI
i:cF=f
goto j
k:cH=e
goto l
o:cI=int32(*_u8(a,uint32(bX)))
dK=int32(*_u8(a,uint32(bV)))
dL=int32(*_u8(a,uint32(bW)))
dM=int32(uint32(cI*dK+dL*(64-cI)+32)>>6)
*_u8(a,uint32(bT))=uint8(dM)
y=1
bT=bT+y
bU=bU-y
bV=bV+y
bW=bW+y
bX=bX+y
goto n
}
func Fn26863(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var n,aQ,aR,aS,f,o,t,aT,g,u,V,b,aU,aV,aW,W int32
var aX,v,w,x,X,aY,aZ,a0,h,a1,Y,a2,a3,a4,a5,a6 int32
var d,p,Z,aa,a7,y,a8,z,a9,ba,bb,ab,bc,A,bd,ac int32
var ad,B,q,be,bf,ae,af,bg,ag,ah,C,ai,i,bh,aj,bi int32
var ak,al,bj,bk,bl,D,am,E,an,bm,bn,bo,bp,F,G,ao int32
var bq,br,bs,r,c,bt,bu,bv,ap,bw,H,I,J,aq,bx,by int32
var bz,j,bA,ar,bB,as,bC,bD,bE,bF,k,bG,K,bH,bI,bJ int32
var at,bK,L,bL,au,av,N,s,bM,bN,aw,ax,bO,ay,az,O int32
var aA,l,bP,aB,bQ,aC,aD,bR,bS,bT,P,aE,Q,aF,bU,bV int32
var bW,bX,R,aG,bY,bZ,b0,aH,aI,b1,b2,aJ,b3,aK,S,aL int32
var aM,aN,T,aO,b4,U,aP,e int32
n=0
*_u8(a,uint32(l0))=uint8(n)
aQ= *_i32(a,uint32(l8)+20)
if uint32(aQ)<=uint32(l5){e=n
goto a
}
aR= *_i32(a,uint32(l8)+24)
if uint32(aR)<=uint32(l6){e=n
goto a
}
aS= *_i32(a,uint32(l2)+504)
f= *_i32(a,uint32(l8)+8)
o=2
t=int32(uint32(l6<<(uint(f)%32))>>(uint(o)%32))|f
aT= *_i32(a,uint32(l2)+512)
g= *_i32(a,uint32(l8)+4)
u=int32(uint32(l5<<(uint(g)%32))>>(uint(o)%32))|g
V=aS+t*aT<<(uint(o)%32)+u<<(uint(o)%32)
b= *_i32(a,uint32(V))
if b==0{goto d
}
if l3!=0{goto q
}
r:if l7!=0{goto s
}
X=int32(*_u8(a,uint32(b)+133))
aY=int32(*_u8(a,uint32(b)+155))
if aY&128==0{goto t
}
u:a0=int32(*_u8(a,uint32(b)+132))
if a0!=0{d=X
goto b
}
h=int32(*_u8(a,uint32(b)))
a1=int32(*_u8(a,uint32(h)+uint32(_consts[129])))
Y=1
a2=int32(*_u8(a,uint32(h)+uint32(_consts[130])))
a3=int32(*_u8(a,uint32(h)+uint32(_consts[131])))
a4=int32(*_u8(a,uint32(h)+uint32(_consts[132])))
a5=int32(*_u8(a,uint32(h)+uint32(_consts[133])))
a6=int32(*_u8(a,uint32(int32(int64((a1-Y)&t>>(uint(a3)%32)<<(uint(a4)%32))+int64((a2-Y)&u>>(uint(a5)%32)))+b+134)))
d=a6
b:if l4!=0{goto v
}
p=l5
w:Z=d&255
if l4!=0{goto x
}
aa=25020000
y:a7= *_i32(a,uint32(Z<<2+aa))
if p&(a7-1)!=0{e=d
goto a
}
y=l2+9968
a8=int32(*_u16(a,uint32(b)+155))
z=a8&7
a9= *_i32(a,uint32(l2)+uint32(_consts[134]))
if a9!=0{goto z
}
bm=int32(*_u8(a,uint32(b)+2))
bn= *_i32(a,uint32(bm<<2)+uint32(_consts[135]))
bo=int32(*_i8(a,uint32(b)+16))
bp=int32(*_u8(a,uint32(bn+(y+l7<<8+z<<5+l4<<4+bo<<1)+3072)))
F=bp
e:G=F&255
ao=0
bq=int32(*_u8(a,uint32(b)+132))
if bq==ao{r=ao
goto f
}
br=int32(*_u8(a,uint32(b)+155))
if br&128!=0{r=1
goto f
}
bs=int32(*_i8(a,uint32(b)+16))
r=base.B2i32(0<bs)
f:if p==0{e=d
goto a
}
c= *_i32(a,uint32(V-l1<<2))
if c==0{goto d
}
if l3==0{goto g
}
bt=int32(*_u16(a,uint32(c)+155))
bu= *_i32(a,uint32(l3+bt&7<<2)+uint32(_consts[127]))
if bu==0{goto g
}
k=0
c:bG=int32(*_u16(a,uint32(c)+155))
K=bG&7
bH= *_i32(a,uint32(l2)+uint32(_consts[134]))
if bH!=0{goto A
}
bU=int32(*_u8(a,uint32(c)+2))
bV= *_i32(a,uint32(bU<<2)+uint32(_consts[135]))
bW=int32(*_i8(a,uint32(c)+16))
bX=int32(*_u8(a,uint32(bV+(y+l7<<8+K<<5+l4<<4+bW<<1)+3072)))
R=bX
h:aG=R&255
bY=int32(*_u8(a,uint32(c)+132))
if bY!=0{goto B
}
aI=1
C:if(aG|G)&255==0{e=d
goto a
}
b1=int32(*_u8(a,uint32(b)))
b2=int32(*_u8(a,uint32(b1<<2+24791040+g<<1+f)))
if l4!=0{goto D
}
aJ=25020080
E:b3=int32(*_u8(a,uint32(b2+aJ)))
aK=1
if aI|base.B2i32((b3-aK)&p==0)!=aK{e=d
goto a
}
if l4!=0{goto F
}
S=25020112
G:aL=2
aM= *_i32(a,uint32(S+Z<<(uint(aL)%32)))
aN= *_i32(a,uint32(S+k&255<<(uint(aL)%32)))
if aM<aN{goto H
}
T=aN
I:if l7!=0{goto J
}
b4= *_i32(a,uint32(T<<2)+uint32(_consts[136]))
U=b4
K: *_u8(a,uint32(l0))=uint8(U)
if U&255==0{e=d
goto a
}
if G!=0{goto L
}
aP=aG
M: *_i32(a,uint32(l0)+4)=y+aP*48
e=d
a:return e&255
d:e=255
goto a
q:aU=int32(*_u16(a,uint32(b)+155))
aV= *_i32(a,uint32(l3+aU&7<<2)+uint32(_consts[127]))
if aV!=0{d=n
goto b
}
goto r
s:aW=int32(*_u8(a,uint32(b)))
W=3
aX=int32(*_u8(a,uint32(aW<<2+24791040+g<<1+f)))
v=int32(*_u8(a,uint32(aX)+uint32(_consts[128])))
switch v-11{case 0,1:w=W
goto i
case 2,3,4,5:goto N
case 6:goto O
case 7:goto P
default:}
if v==4{w=W
goto i
}
N:w=v
i:x=w
j:d=x
goto b
O:x=9
goto j
P:x=10
goto j
t:aZ=int32(*_i8(a,uint32(b)+16))
if aZ<=0{d=X
goto b
}
goto u
v:p=l6
goto w
x:aa=25019840
goto y
z:ba= *_i32(a,uint32(l2)+uint32(_consts[137]))
if ba!=0{goto Q
}
ab=b+150
R:bc=int32(*_i8(a,uint32(ab)))
switch l7{case 0:goto S
case 1:goto T
default:}
A=l2+13820
k:bd= *_i32(a,uint32(A))
ac=bc+bd
ad=0
if ad<ac{goto U
}
B=ad
V:if 63<=B{goto W
}
q=B
X:be=int32(*_u8(a,uint32(l2)+uint32(_consts[138])))
if be==0{i=q
goto l
}
bf= *_i32(a,uint32(l2+z<<2)+uint32(_consts[139]))
ae=1
af=int32(*_u8(a,uint32(l7<<(uint(ae)%32)+l4)+uint32(_consts[140])))
if int32(uint32(bf)>>(uint(af)%32))&ae==0{i=q
goto l
}
bg=int32(*_i16(a,uint32(l2+z<<4+af<<1)+uint32(_consts[141])))
ag=q+bg
ah=0
if ah<ag{goto Y
}
C=ah
Z:if 63<=C{goto aa
}
ai=C
ab:i=ai
l:bh=int32(*_u8(a,uint32(l2)+uint32(_consts[142])))
if bh==0{F=i
goto e
}
aj=int32(*_i8(a,uint32(b)+16))
bi=int32(*_i8(a,uint32(l2+aj)+uint32(_consts[143])))
ak=int32(uint32(i)>>5)
al=int32(int64(bi<<(uint(ak)%32))+int64(i))
if 0<aj{goto ac
}
D=al
ad:am=0
if am<D{goto ae
}
E=am
af:if 63<=E{goto ag
}
an=E
ah:F=an
goto e
Q:bb= *_i32(a,uint32(l7<<3+l4<<2)+uint32(_consts[144]))
ab=b+bb+151
goto R
T:A=l2+13816
goto k
S:A=l2+l4<<2+13808
goto k
U:B=ac
goto V
W:q=63
goto X
Y:C=ag
goto Z
aa:ai=63
goto ab
ac:bj=int32(*_u8(a,uint32(b)+2))
bk= *_i32(a,uint32(bj<<2)+uint32(_consts[135]))
bl=int32(*_i8(a,uint32(l2+bk)+uint32(_consts[145])))
D=int32(int64(bl<<(uint(ak)%32))+int64(al))
goto ad
ae:E=D
goto af
ag:an=63
goto ah
g:if l7!=0{goto ai
}
aq=int32(*_u8(a,uint32(c)+133))
bx=int32(*_u8(a,uint32(c)+155))
if bx&128==0{goto aj
}
ak:bz=int32(*_u8(a,uint32(c)+132))
if bz!=0{k=aq
goto c
}
j=int32(*_u8(a,uint32(c)))
bA=int32(*_u8(a,uint32(j)+uint32(_consts[129])))
if l4!=0{goto al
}
ar=0
am:bB=int32(*_u8(a,uint32(j)+uint32(_consts[130])))
if l4!=0{goto an
}
as=int32(-1)<<(uint(g)%32)
ao:bC=int32(*_u8(a,uint32(j)+uint32(_consts[131])))
bD=int32(*_u8(a,uint32(j)+uint32(_consts[132])))
bE=int32(*_u8(a,uint32(j)+uint32(_consts[133])))
bF=int32(*_u8(a,uint32(int32(int64((bA-1)&(t+ar)>>(uint(bC)%32)<<(uint(bD)%32))+int64((bB-1)&(u+as)>>(uint(bE)%32)))+c+134)))
k=bF
goto c
ai:bv=int32(*_u8(a,uint32(c)))
ap=3
bw=int32(*_u8(a,uint32(bv<<2+24791040+g<<1+f)))
H=int32(*_u8(a,uint32(bw)+uint32(_consts[128])))
switch H-11{case 0,1:I=ap
goto m
case 2,3,4,5:goto ap
case 6:goto aq
case 7:goto ar
default:}
if H==4{I=ap
goto m
}
ap:I=H
m:J=I
n:k=J
goto c
aq:J=9
goto n
ar:J=10
goto n
aj:by=int32(*_i8(a,uint32(c)+16))
if by<=0{k=aq
goto c
}
goto ak
al:ar=int32(-1)<<(uint(f)%32)
goto am
an:as=0
goto ao
A:bI= *_i32(a,uint32(l2)+uint32(_consts[137]))
if bI!=0{goto as
}
at=c+150
at:bK=int32(*_i8(a,uint32(at)))
switch l7{case 0:goto au
case 1:goto av
default:}
L=l2+13820
o:bL= *_i32(a,uint32(L))
au=bK+bL
av=0
if av<au{goto aw
}
N=av
ax:if 63<=N{goto ay
}
s=N
az:bM=int32(*_u8(a,uint32(l2)+uint32(_consts[138])))
if bM==0{l=s
goto p
}
bN= *_i32(a,uint32(l2+K<<2)+uint32(_consts[139]))
aw=1
ax=int32(*_u8(a,uint32(l7<<(uint(aw)%32)+l4)+uint32(_consts[140])))
if int32(uint32(bN)>>(uint(ax)%32))&aw==0{l=s
goto p
}
bO=int32(*_i16(a,uint32(l2+K<<4+ax<<1)+uint32(_consts[141])))
ay=s+bO
az=0
if az<ay{goto aA
}
O=az
aB:if 63<=O{goto aC
}
aA=O
aD:l=aA
p:bP=int32(*_u8(a,uint32(l2)+uint32(_consts[142])))
if bP==0{R=l
goto h
}
aB=int32(*_i8(a,uint32(c)+16))
bQ=int32(*_i8(a,uint32(l2+aB)+uint32(_consts[143])))
aC=int32(uint32(l)>>5)
aD=int32(int64(bQ<<(uint(aC)%32))+int64(l))
if 0<aB{goto aE
}
P=aD
aF:aE=0
if aE<P{goto aG
}
Q=aE
aH:if 63<=Q{goto aI
}
aF=Q
aJ:R=aF
goto h
as:bJ= *_i32(a,uint32(l7<<3+l4<<2)+uint32(_consts[144]))
at=c+bJ+151
goto at
av:L=l2+13816
goto o
au:L=l2+l4<<2+13808
goto o
aw:N=au
goto ax
ay:s=63
goto az
aA:O=ay
goto aB
aC:aA=63
goto aD
aE:bR=int32(*_u8(a,uint32(c)+2))
bS= *_i32(a,uint32(bR<<2)+uint32(_consts[135]))
bT=int32(*_i8(a,uint32(l2+bS)+uint32(_consts[145])))
P=int32(int64(bT<<(uint(aC)%32))+int64(aD))
goto aF
aG:Q=P
goto aH
aI:aF=63
goto aJ
B:bZ=int32(*_u8(a,uint32(c)+155))
if bZ&128!=0{goto aK
}
b0=int32(*_i8(a,uint32(c)+16))
aH=base.B2i32(0<b0)&r
aL:aI=base.B2i32(aH==0)
goto C
aK:aH=r
goto aL
D:aJ=25019808
goto E
F:S=25020192
goto G
H:T=aM
goto I
J:if T!=0{goto aM
}
aO=4
aN:U=aO
goto K
aM:aO=6
goto aN
L:aP=G
goto M
}
func Fn27447(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var p,ah,D,ai,aj,q,E,k,r,s,F,t,l,G,n,H int32
var g,u,h,ak,I,al,J,K,L,N,O,v,P,i,w,b int32
var c,j,x,Q,e,R,am,y,S,T,o,an,U,z,V,A int32
var ao,W,ap,X,B,C,Y,d,Z,aq,ar,aa,as,ab,at,ac int32
var ad,ae,af,f,au,av int32
var ag,aw,ax int64
p=0
ah=m.G0
D=ah-16
ai=int32(*_i16(a,uint32(l2)+2))
aj=int32(*_i16(a,uint32(l2)))
q=l1<<2
E=base.B2i32(q==p)
if E==p{goto d
}
e:if E==0{goto f
}
g:k=p
r=D+8
h:if k==4{goto i
}
av=int32(*_i16(a,uint32(k+l8)))
*_i32(a,uint32(r))=(av*325- -64)>>7
k=k+2
r=r+4
goto h
d:base.MemoryFill(m,l6,int32(0),q)
goto e
f:base.MemoryFill(m,l7,int32(0),q)
goto g
j:return
i:s=1
F=0
t=s<<(uint(l13)%32)>>(uint(s)%32)
l=(t+ai)>>(uint(l13)%32)
G=F-l
n=(aj+t)>>(uint(l13)%32)
H=F-n
g=l1
u=l1<<(uint(s)%32)+l10-2
k:if g<=0{goto l
}
h=int32(*_i16(a,uint32(u)))
if l11!=0{goto m
}
I=32
n:al= *_i32(a,uint32(l0+h<<2))
J=I*al
if h!=0{goto o
}
K=0
p:L= *_i32(a,uint32(D+8+K))
if h!=0{goto q
}
N=n
r:if L+N<<5<=J{v=g
goto b
}
if h!=0{goto s
}
O=H
t:if O<<5-L<J{g=g-1
u=u-2
goto k
}
v=g
b:P= -1
i=0
w=l10
b=P
c=P
u:if i!=v{goto v
}
if c<0{f=c
goto a
}
if b!=c{f=c
goto a
}
Y=1
d=int32(*_i16(a,uint32(l10+b<<(uint(Y)%32))))
Z=l6+d<<2
aq= *_i32(a,uint32(Z))
switch aq+Y{case 0,2:goto w
default:f=b
}
a:au=f+1
*_u16(a,uint32(l9))=uint16(au)
goto j
l:v=0
goto b
m:ak=int32(*_u8(a,uint32(h+l11)))
I=ak
goto n
o:K=4
goto p
q:N=l
goto r
s:O=G
goto t
v:j=int32(*_i16(a,uint32(w)))
x=j<<2
Q= *_i32(a,uint32(l0+x))
e=Q>>31
R=Q^e-e
if l11!=0{goto x
}
y=32
y:if j!=0{goto z
}
S=n
A:if R*(y&255)<S<<5{B=b
C=c
goto c
}
T= -32768
o=base.B2i32(j!=0)<<1
an=int32(*_i16(a,uint32(l3+o)))
U=(t+an)>>(uint(l13)%32)+R
if U<=T{goto B
}
z=U
C:if 32767<=z{goto D
}
V=z
E:ag=base.I64_extend_i32_s(V)*(base.I64_extend_i32_u(y)&255)
aw=int64(*_i16(a,uint32(l4+o)))
ax=int64(*_i16(a,uint32(l5+o)))
A=base.I32_wrap_i64((ag*aw>>16+ag)*ax>>(uint(base.I64_extend_i32_u(21-l13))%64))
*_i32(a,uint32(l6+x))=e^A-e
if l12!=0{goto F
}
W=32
G:ap=int32(*_i16(a,uint32(l8+o)))
*_i32(a,uint32(l7+x))=(W*ap+16)>>5*A>>(uint(l13)%32)^e-e
if A==0{B=b
C=c
goto c
}
if b== -1{goto H
}
X=b
I:B=X
C=i
c:i=i+1
w=w+2
b=B
c=C
goto u
x:am=int32(*_u8(a,uint32(j+l11)))
y=am
goto y
z:S=l
goto A
B:z=T
goto C
D:V=32767
goto E
F:ao=int32(*_u8(a,uint32(j+l12)))
W=ao
goto G
H:X=i
goto I
w:if l11!=0{goto J
}
aa=32
K:as= *_i32(a,uint32(l0+d<<2))
ab=aa*as
at=int32(*_i16(a,uint32(l8+base.B2i32(d!=0)<<1)))
ac=(at*525- -64)>>7
if d!=0{goto L
}
ad=n
M:if ac+ad<<5<=ab{f=b
goto a
}
if d!=0{goto N
}
ae=H
O:if ab<=ae<<5-ac{f=b
goto a
}
af=0
*_i32(a,uint32(Z))=af
*_i32(a,uint32(l7+d<<2))=af
f= -1
goto a
J:ar=int32(*_u8(a,uint32(d+l11)))
aa=ar
goto K
L:ad=l
goto M
N:ae=G
goto O
}
func Fn29068(m*base.Module,l0 int32){a:=m.M
var z,p,P,A,Q,R,S,B,d,T,U,V,W,X,C,h int32
var D,Y,i,E,F,G,j,k,q,Z,b,c,r,s,t,g int32
var e,H,I,f,l,u,n,v,w,J,x,K,y,o,L,N int32
var O,aa,ab int32
z=0
p= *_i32(a,uint32(l0)+uint32(_consts[146]))
P= *_i32(a,uint32(l0)+uint32(_consts[147]))
A= *_i32(a,uint32(l0)+uint32(_consts[148]))
if A==z{goto e
}
B=A
f:d=((p+7)&-8+P<<1+30)& -32
T= *_i32(a,uint32(l0)+uint32(_consts[149]))
if T!=p{h=d
goto b
}
U= *_i32(a,uint32(l0)+uint32(_consts[150]))
V= *_i32(a,uint32(l0)+uint32(_consts[151]))
if U!=V{h=d
goto b
}
W= *_i32(a,uint32(B)+32)
X= *_i32(a,uint32(l0)+uint32(_consts[152]))
if p==X{goto g
}
C=d
h:h=C
b:D= *_i32(a,uint32(l0)+uint32(_consts[153]))
if D!=0{goto i
}
i=d
j:E= *_i32(a,uint32(l0)+uint32(_consts[154]))
if E==0{goto a
}
F= *_i32(a,uint32(l0)+uint32(_consts[155]))
if F==0{goto a
}
G= *_i32(a,uint32(l0)+uint32(_consts[156]))
if G==0{goto a
}
if E!=d{goto a
}
if h!=F{goto a
}
if G==i{goto c
}
a:j=0
k=l0+385604
q=25386064
k:if j==6{goto l
}
N=base.B2i32(j&6==2)
O= *_i32(a,uint32(q))
m.T0[O].(func(*base.Module,int32,int32,int32))(m,k,d,N)
a=m.M
aa=m.ExcPending
if aa!=0{goto d
}
m.T0[O].(func(*base.Module,int32,int32,int32))(m,k+19056,h,N)
a=m.M
ab=m.ExcPending
if ab!=0{goto d
}
j=j+1
k=k+3176
q=q+4
goto k
e:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+236)
S= *_i32(a,uint32(R)+40)
B=S
goto f
g:C=W
goto h
i:Y= *_i32(a,uint32(D)+1260)
i=Y
goto j
c:return
l:Z=m.G0
b=Z+ -64
*_i32(a,uint32(l0)+uint32(_consts[156]))=i
*_i64(a,uint32(l0)+uint32(_consts[157]))=0
c=1024
r=l0+425080
s=z
t=10
m:if s!=11{goto n
}
*_i32(a,uint32(l0)+uint32(_consts[158]))=11
o=0
o:if o==15880{goto c
}
L=3176
base.MemoryCopy(m,o+(l0+426892),l0+423716,L)
o=o+L
goto o
n: *_u16(a,uint32(b)+46)=uint16(c)
*_u16(a,uint32(b)+40)=uint16(c)
*_u16(a,uint32(b)+30)=uint16(c)
*_u16(a,uint32(b)+24)=uint16(c)
*_u16(a,uint32(b)+18)=uint16(c)
g=0
*_u16(a,uint32(b)+16)=uint16(g)
*_i32(a,uint32(b)+10)=g
*_u16(a,uint32(b)+8)=uint16(c)
*_u16(a,uint32(b)+6)=uint16(g)
*_i32(a,uint32(b))=g
e=g-c
*_u16(a,uint32(b)+50)=uint16(e)
*_u16(a,uint32(b)+36)=uint16(e)
*_u16(a,uint32(b)+34)=uint16(e)
*_u16(a,uint32(b)+20)=uint16(e)
*_u16(a,uint32(b)+14)=uint16(e)
*_u16(a,uint32(b)+4)=uint16(e)
H=1
I=base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_u(c),float64(0.41)))
if I<=H{goto p
}
f=I
q: *_u16(a,uint32(b)+44)=uint16(f)
*_u16(a,uint32(b)+38)=uint16(f)
*_u16(a,uint32(b)+32)=uint16(f)
*_u16(a,uint32(b)+26)=uint16(f)
l=0-f
*_u16(a,uint32(b)+48)=uint16(l)
*_u16(a,uint32(b)+42)=uint16(l)
*_u16(a,uint32(b)+28)=uint16(l)
*_u16(a,uint32(b)+22)=uint16(l)
if c==1{goto r
}
u=12
s:n=r
v=b
w= -1
t:if w!=u{goto u
}
K=t<<2
*_i32(a,uint32(l0+426800+K))=c
*_i32(a,uint32(K+(l0+426712)))=u
y=1
c=int32(uint32(c)>>(uint(y)%32))
r=r-136
s=s+y
t=t-y
goto m
p:f=H
goto q
r:u=8
goto s
u:J=4
x= *_i32(a,uint32(v))
*_i32(a,uint32(n-J))=x
*_i32(a,uint32(n))=i*base.I32_extend16_s(x)+x>>16
n=n+8
v=v+J
w=w+1
goto t
d:return
}
func Fn29130(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,al,b,G,H,I,J,K,L,N,O,am,o,k,P,p int32
var c,f,h,Q,g,q,an,ao,ap,aq,R,ar,l,S,T,U int32
var r,as,n,s,d,at,au,av,V,W,aw,t,u,v,ax,X int32
var Y,ay,az,w,aA,aB,aC,aD,aE,aF,aG,i,j,Z,aH,x int32
var aI,aJ,aK,aa,y,z,A,aL,ab,B,aM,aN,aO,aP,C,aQ int32
var aR,D,ac,aS,aT,aU,aV,aW,ad,aX,ae,af,aY,ag,ah,ai int32
var E,aj,ak,aZ,F,a0 int32
var a1,a2,a3,a4 int64
e=0
al=m.G0
b=al-16
m.G0=b
G= -1
H=e
I=e
J=e
K=e
L=e
N=e
O=e
e:if G!=1{goto f
}
k=L
P=1
g:p=P
c=H
f=I
h=J
Q=K
g=N
q=O
a:if p==0{goto h
}
if Q!=0{goto i
}
j: *_i32(a,uint32(f)+208)=1
aB= *_i32(a,uint32(l0)+uint32(_consts[159]))
aC= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+uint32(_consts[160]))=aB+aC*28
aD= *_i32(a,uint32(l0)+uint32(_consts[161]))
aE= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+uint32(_consts[162]))=aD+aE*404
aF= *_i32(a,uint32(b)+8)
aG= *_i32(a,uint32(b)+12)
i=base.I32_div_s(k-aF,l2-aG)
*_i32(a,uint32(q))=i
j=0
k:if j==48{goto l
}
ae= *_i32(a,uint32(j+(l0+69624)))
if i<ae{goto m
}
af=ae
n: *_i32(a,uint32(j+c)+uint32(_consts[163]))=af
j=j+4
goto k
o: *_i32(a,uint32(l0)+uint32(_consts[164]))=l2
m.G0=b+16
return
f:am= *_i32(a,uint32(l0)+uint32(_consts[165]))
o=0
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+8)=o
k=am
P=o
goto g
b:aY=int32(m.ExcTag)
a4=int64(m.ExcVals[0])
m.ExcPending=0
if aY==0{goto p
}
m.ExcPending=1
q:return
h:an= *_i32(a,uint32(b)+8)
if k<=an{goto o
}
ao= *_i32(a,uint32(b)+12)
ap= *_i32(a,uint32(l0)+uint32(_consts[159]))
aq= *_i32(a,uint32(b)+8)
R=ap+aq*28
*_i32(a,uint32(l0+69684+ao<<2))=R
ar= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(l0+ar<<2))
S= *_i32(a,uint32(l)+uint32(_consts[166]))
T=S+212
U=b+4
if U!=0{*_i32(a,uint32(T)+4)=1
*_i32(a,uint32(T))=U
p=1
c=l
f=S
h=R
Q=0
g=l+243744
q=l+580904
goto a
}
base.Wasm_trap_unreachable()
for{}
i:r=0
*_i32(a,uint32(f)+208)=r
as= *_i32(a,uint32(b)+8)
n=r
s=r
r:if n<as{goto s
}
Fn26099(m,l0+51768,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
goto j
s:d= *_i32(a,uint32(l0+s<<2))
at= *_i32(a,uint32(l0)+uint32(_consts[167]))
if at==0{goto t
}
au= *_i32(a,uint32(d)+uint32(_consts[168]))
av=int32(*_u8(a,uint32(au)+77))
if av!=0{goto u
}
V=3
v:W= *_i32(a,uint32(d)+uint32(_consts[169]))
aw= *_i32(a,uint32(d)+uint32(_consts[170]))
*_i32(a,uint32(W)+20)=aw
t=V
u=W+8
v=d+589684
w:if t!=0{ax= *_i32(a,uint32(v))
*_i32(a,uint32(u))=ax
X=4
t=t-1
u=u+X
v=v+X
goto w
}
t:Y= *_i32(a,uint32(d)+uint32(_consts[171]))
ay=Fn29070(m,d+243744)
a=m.M
if ay!=0{goto x
}
y:n=Y+n
s=s+1
goto r
u:V=1
goto v
x:az= *_i32(a,uint32(d)+uint32(_consts[172]))
w=392
a1= *_i64(a,uint32(d)+uint32(_consts[173]))
*_i64(a,uint32(az+n*w+Y*w-w))=a1
goto y
z:p=0
goto a
l:Z= *_i32(a,uint32(l0)+uint32(_consts[167]))
if Z==0{goto A
}
aH= *_i32(a,uint32(b)+8)
x=Z+aH*420
*_i32(a,uint32(c)+uint32(_consts[169]))=x
aI= *_i32(a,uint32(x)+20)
*_i32(a,uint32(c)+uint32(_consts[170]))=aI
aJ= *_i32(a,uint32(c)+uint32(_consts[168]))
aK=int32(*_u8(a,uint32(aJ)+77))
if aK!=0{goto B
}
aa=3
C:y=aa
z=x+8
A=c+589684
D:if y!=0{aL= *_i32(a,uint32(z))
*_i32(a,uint32(A))=aL
ab=4
y=y-1
z=z+ab
A=A+ab
goto D
}
A:B=0
aM= *_i32(a,uint32(g)+uint32(_consts[174]))
aN=int32(*_u8(a,uint32(aM)+68))
if aN==B{C=B
goto c
}
aO=int32(*_u8(a,uint32(g)+448))
if aO!=0{C=B
goto c
}
aP= *_i32(a,uint32(g)+uint32(_consts[175]))
C=base.B2i32(aP==0)
c:if C!=0{goto E
}
F:aS= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=aS+i
aT= *_i32(a,uint32(l0)+uint32(_consts[165]))
Fn26212(m,g,l0+69680,c+589656,aT,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(h)+16)=c
*_i32(a,uint32(h)+12)=18713
aV= *_i32(a,uint32(b)+12)
if aV!=0{goto G
}
ad=l1
H: *_i32(a,uint32(h)+20)=ad
*_i32(a,uint32(f)+208)=0
aX= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aX+1
goto z
B:aa=1
goto C
E:aQ= *_i32(a,uint32(c)+uint32(_consts[172]))
aR= *_i32(a,uint32(b)+8)
D=392
ac=aQ+aR*D+i*D-D
a2= *_i64(a,uint32(ac))
a3= *_i64(a,uint32(c)+uint32(_consts[176]))
*_i64(a,uint32(ac))=a3
*_i64(a,uint32(c)+uint32(_consts[173]))=a2
goto F
G:aW= *_i32(a,uint32(b)+12)
ad=l0-32+aW*48
goto H
m:af=i
goto n
p:ag=int32(a4)
m.G0=b
ah=4
ai= *_i32(a,uint32(ag+ah))
E= *_i32(a,uint32(ag))
aj=b+ah
ak= *_i32(a,uint32(E)+4)
if ak==0{goto d
}
if aj==0{goto d
}
aZ= *_i32(a,uint32(E))
if aZ==aj{goto I
}
F=0
J:if F!=0{G=F
H=c
I=f
J=h
K=ai
L=k
N=g
O=q
goto e
}
Fn14365(m,E,ai)
a=m.M
a0=m.ExcPending
if a0!=0{goto q
}
base.Wasm_trap_unreachable()
for{}
d:base.Wasm_trap_unreachable()
for{}
I:F=ak
goto J
}
func Fn29223(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,I,i,b,J,K,L,N,O,P,Q,R,S,T,h,U int32
var V,W,X,Y,Z,aa,j,k,l,n,e,f,ab,o,p,q int32
var r,s,ac,t,u,v,w,x,y,z,A,B,C,D,E,F int32
var ad,ae,af,ag,ah,ai,aj,ak int32
var d,G,c,al,am,H,an,ao,ap,aq,ar,as,at,au,av,aw int64
g=0
I=m.G0
i=32
b=I-i
m.G0=b
J= *_i32(a,uint32(l0)+28)
K= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=J+K
L= *_i32(a,uint32(l0)+24)
N= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=L+N
O= *_i32(a,uint32(l0)+20)
P= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+8)=O+P
Q= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l1)+12)=Q+R
S= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(l0)+16)
h=S-T
*_i32(a,uint32(l1)+16)=h
U= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=U-V
W= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+24)=W-X
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l1)+28)=Y-Z
*_i32(a,uint32(b)+16)=h
aa= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b)+28)=aa
j= *_i32(a,uint32(l1)+12)
k= *_i32(a,uint32(l1))
*_i32(a,uint32(b))=j+k
*_i32(a,uint32(b)+12)=k-j
l= *_i32(a,uint32(l1)+4)
n= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+8)=l-n
*_i32(a,uint32(b)+4)=l+n
d=int64(1)<<(uint(base.I64_extend_i32_u(l2-1))%64)
e=l2<<8+25277216
f= *_i32(a,uint32(e-2432))
ab= *_i32(a,uint32(l1)+24)
G=d+base.I64_extend_i32_s(f*ab)
o= *_i32(a,uint32(l1)+20)
c=base.I64_extend_i32_u(l2)
al=(G+base.I64_extend_i32_s(o*f))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(al)
p=g-f
am=(G+base.I64_extend_i32_s(o*p))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(am)
q= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+20)=h-q
*_i32(a,uint32(l1)+16)=h+q
r= *_i32(a,uint32(b)+28)
s= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+28)=r+s
*_i32(a,uint32(l1)+24)=r-s
ac= *_i32(a,uint32(b))
H=d+base.I64_extend_i32_s(f*ac)
t= *_i32(a,uint32(b)+4)
an=(H+base.I64_extend_i32_s(t*p))>>(uint(c)%64)
*_u32(a,uint32(l1)+4)=uint32(an)
ao=(H+base.I64_extend_i32_s(f*t))>>(uint(c)%64)
*_u32(a,uint32(l1))=uint32(ao)
u= *_i32(a,uint32(b)+12)
v= *_i32(a,uint32(e-2496))
w= *_i32(a,uint32(b)+8)
x= *_i32(a,uint32(e-2368))
ap=(base.I64_extend_i32_s(u*v)+(d+base.I64_extend_i32_s(w*x)))>>(uint(c)%64)
*_u32(a,uint32(l1)+8)=uint32(ap)
aq=(base.I64_extend_i32_s(x*u)+(d+base.I64_extend_i32_s(g-w*v)))>>(uint(c)%64)
*_u32(a,uint32(l1)+12)=uint32(aq)
ar= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ar
as= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=as
y= *_i32(a,uint32(l1)+28)
z= *_i32(a,uint32(e-2528))
A= *_i32(a,uint32(l1)+16)
B= *_i32(a,uint32(e-2336))
at=(base.I64_extend_i32_s(y*z)+(d+base.I64_extend_i32_s(A*B)))>>(uint(c)%64)
*_u32(a,uint32(b)+16)=uint32(at)
C= *_i32(a,uint32(l1)+20)
D= *_i32(a,uint32(e-2464))
E= *_i32(a,uint32(l1)+24)
F= *_i32(a,uint32(e-2400))
au=(d+base.I64_extend_i32_s(C*D)+base.I64_extend_i32_s(E*F))>>(uint(c)%64)
*_u32(a,uint32(b)+20)=uint32(au)
av=(base.I64_extend_i32_s(B*y)+(d+base.I64_extend_i32_s(g-A*z)))>>(uint(c)%64)
*_u32(a,uint32(b)+28)=uint32(av)
aw=(base.I64_extend_i32_s(D*E)+(d+base.I64_extend_i32_s(g-F*C)))>>(uint(c)%64)
*_u32(a,uint32(b)+24)=uint32(aw)
ad= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=ad
ae= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l1)+4)=ae
af= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1)+8)=af
ag= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l1)+12)=ag
ah= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+16)=ah
ai= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l1)+20)=ai
aj= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l1)+24)=aj
ak= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l1)+28)=ak
m.G0=b+i
return
}
func Fn29714(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var aG,g,w,I,aH,aI,q,J,b,K,L,N,x,r,aJ,O int32
var P,Q,R,S,s,aK,T,aL,aM,U,aN,V,aO,W,X,Y int32
var y,Z,t,aa,f,ab,ac,ad,aP,u,h,ae,aQ,i,af,aR int32
var aS,j,d,aT,ag,e,aU,aV,ah,v,ai,aj,z,ak,al,A int32
var am,an int32
var ao,B,C,k,D,aW,E,ap,aq,aX,ar,aY,as,aZ,a0,a1 int64
var at,au,l,a2,n,a3,a4,av,aw,o,F,a5,a6,a7,a8,a9 float64
var ba,G,ax,ay,H,az,p,aA,aB,aC,aD,aE,c,aF,bb float64
_=aN
aG=m.G0
g=aG-16
m.G0=g
w= *_i32(a,uint32(l0)+uint32(_consts[177]))
I=w+l4*80
aH= *_i32(a,uint32(I)+4)
aI= *_i32(a,uint32(w)+48)
q=int32(*_u8(a,uint32(l0)+4))
J=200
b=aH+aI*(l1>>(uint(q)%32))*J+l2>>(uint(q)%32)*J
K=int32(*_i8(a,uint32(b+l5)+192))
if K<0{goto c
}
L=K<<2
N= *_i32(a,uint32(I+L)+16)
if N<0{goto c
}
x=int32(*_i8(a,uint32(b)+193))
r=w+N*80
aJ= *_i32(a,uint32(r)+4)
O=g+12
P=b+L+164
Q=int32(*_i16(a,uint32(P)))
R= -1
S=31
s=3
aK=int32(uint32(Q+int32(uint32(Q^R)>>(uint(S)%32))+s)>>(uint(s)%32))
*_u16(a,uint32(O))=uint16(aK)
T=int32(*_i16(a,uint32(P)+2))
aL=int32(uint32(T+int32(uint32(T^R)>>(uint(S)%32))+s)>>(uint(s)%32))
*_u16(a,uint32(O)+2)=uint16(aL)
aM= *_i32(a,uint32(b)+148)
U=l5^1
aN=base.B2i32(0<=x)
if 0<=x{goto e
}
V=b+144
f:aO= *_i32(a,uint32(V))
ao= *_i64(a,uint32(b)+64)
B= *_i64(a,uint32(b)+24)
if 0<=x{goto g
}
W=b+8
h:C= *_i64(a,uint32(W))
X=4
Y=int32(*_u8(a,uint32(l3)+uint32(_consts[178])))
y=X<<(uint(Y)%32)
Z=int32(*_u8(a,uint32(l3)+uint32(_consts[179])))
t=X<<(uint(Z)%32)
aa=y*t
if 129<=C{goto i
}
ap=ao
j:aq=B-C
aX= *_i64(a,uint32(b)+72)
aP=int32(*_i16(a,uint32(g)+12))
u=2
h=aP+l1<<(uint(u)%32)
ae=Y+u
aQ=int32(*_i16(a,uint32(g)+14))
i=aQ+l2<<(uint(u)%32)
af=Z+u
ar=base.I64_extend_i32_s(aa)
aR=int32(*_u8(a,uint32(l3)+uint32(_consts[188])))
aS=int32(*_u8(a,uint32(l3)+uint32(_consts[189])))
j=0
k:if j==4{goto c
}
d=(int32(uint32(j)>>1)+h>>(uint(ae)%32))*y
if d<0{goto b
}
aT= *_i32(a,uint32(r)+60)
if aT<<2<=d{goto b
}
if j&1!=0{goto l
}
ag=0
m:e=ag+i>>(uint(af)%32)*t
if e<0{goto b
}
aU= *_i32(a,uint32(r)+64)
if aU<<2<=e{goto b
}
aV= *_i32(a,uint32(r)+48)
ah=200
v=aJ+aV*int32(uint32(int32(uint32(d)>>(uint(ae)%32))*aS)>>(uint(q)%32))*ah+int32(uint32(int32(uint32(e)>>(uint(af)%32))*aR)>>(uint(q)%32))*ah
aY= *_i64(a,uint32(v)+72)
if d<h{goto n
}
ai=h
o:aj=int32(int64(y)+int64(ai))
if h<d{goto p
}
z=h
q:if e<i{goto r
}
ak=i
s:al=int32(int64(ak)+int64(t))
if i<e{goto t
}
A=i
u:if A<al{goto v
}
am=0
w:if z<aj{goto x
}
an=0
y:as=base.I64_extend_i32_s(an)
aZ=base.I64_div_s((aq+base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i64_s(aq),base.F64_convert_i64_s(B)),base.F64_convert_i64_s(aX))))*as,ar)
*_i64(a,uint32(v)+72)=aY+aZ
a0= *_i64(a,uint32(v)+64)
a1=base.I64_div_s(as*(base.I64_extend_i32_s(aM<<4)-base.I64_extend_i32_s(aO<<4)+ap),ar)
*_i64(a,uint32(v)+64)=a0+a1
b:j=j+1
goto k
c:m.G0=g+16
return
e:V=b+U<<2+156
goto f
g:W=b+U<<3+48
goto h
i:at=base.F64_convert_i32_s(aa)
au=base.F64_div(base.F64_convert_i64_s(ao>>13),at)
l=base.F64_div(base.F64_convert_i64_s(C),base.F64_convert_i64_s(B))
a2=Fn37880(m,l)
a=m.M
n=base.F64_add(base.F64_add(au,au),base.F64_div(a2,float64(0.6931471805599453)))
if base.F64_gt(n,float64(3.3219280948873626))!=0{goto z
}
k=base.I64_reinterpret_f64(n)
f=base.I32_wrap_i64(int64(uint64(k)>>52))&2047
if 63<=uint32(f-969){goto A
}
ac=f
B:av= *(*float64)(unsafe.Add(a,_consts[180]))
aw=base.F64_add(n,av)
o=base.F64_sub(n,base.F64_sub(aw,av))
F=base.F64_mul(o,o)
a5= *(*float64)(unsafe.Add(a,_consts[181]))
a6= *(*float64)(unsafe.Add(a,_consts[182]))
a7= *(*float64)(unsafe.Add(a,_consts[183]))
a8= *(*float64)(unsafe.Add(a,_consts[184]))
a9= *(*float64)(unsafe.Add(a,_consts[185]))
D=base.I64_reinterpret_f64(aw)
ad=base.I32_wrap_i64(D)<<4&2032
ba= *_f64(a,uint32(ad)+uint32(_consts[186]))
G=base.F64_add(base.F64_mul(base.F64_mul(F,F),base.F64_add(base.F64_mul(o,a5),a6)),base.F64_add(base.F64_mul(F,base.F64_add(base.F64_mul(o,a7),a8)),base.F64_add(base.F64_mul(o,a9),ba)))
aW= *_i64(a,uint32(ad)+uint32(_consts[187]))
E=aW+D<<45
if ac==0{goto C
}
aE=base.F64_reinterpret_i64(E)
c=base.F64_add(base.F64_mul(aE,G),aE)
a:aF=base.F64_div(c,base.F64_add(base.F64_mul(c,l),base.F64_mul(l,base.F64_sub(float64(1),l))))
D:bb=Fn37880(m,aF)
a=m.M
ap=base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_mul(bb,at),float64(0.6931471805599453)),float64(0.5)))<<13
goto j
z:aF=base.F64_div(float64(1),l)
goto D
A:if uint32(f)<969{goto E
}
if uint32(f)<1033{goto d
}
if k== -4503599627370496{goto F
}
if f==2047{goto G
}
if 0<=k{goto H
}
if uint64(k)<13875814752300564480{goto d
}
a4=Fn37870(m,0)
a=m.M
c=a4
goto a
E:c=float64(1)
goto a
d:if uint64(k<<1)<=9302747980287180800{goto I
}
ab=0
J:ac=ab
goto B
F:c=float64(0)
goto a
G:c=base.F64_add(n,float64(1))
goto a
H:a3=Fn37871(m,0)
a=m.M
c=a3
goto a
I:ab=f
goto J
C:if D&2147483648==0{goto K
}
H=base.F64_reinterpret_i64(E+4602678819172646912)
az=base.F64_mul(H,G)
p=base.F64_add(az,H)
if base.F64_lt(p,float64(1))!=0{goto L
}
aC=p
M:aD=base.F64_mul(aC,float64(2.2250738585072014e-308))
N:c=aD
goto a
K:ax=base.F64_reinterpret_i64(E-4503599627370496)
ay=base.F64_add(base.F64_mul(ax,G),ax)
aD=base.F64_add(ay,ay)
goto N
L:aA=float64(1)
aB=base.F64_add(p,aA)
aC=base.F64_add(base.F64_add(aB,base.F64_add(base.F64_add(az,base.F64_sub(H,p)),base.F64_add(p,base.F64_sub(aA,aB)))),float64(-1))
goto M
l:ag=t
goto m
n:ai=d
goto o
p:z=d
goto q
r:ak=e
goto s
t:A=e
goto u
v:am=(aj-z)*(al-A)
goto w
x:an=am
goto y
}
func Fn30004(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var v,w,g,j,f,b,x,Y,c,Z,aa,ab,ac,ad,ae,af int32
var y,k,z,e,l,A,ag,ah,n,o,ai,aj,ak,al,am,an int32
var ao,ap,aq,B,C,D,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,E,F,G,aC,aD,aE,H,I,J,K,h,i,L,aF,d int32
var aG,aH,aI,N,p,O,q,r,P,aJ,aK,s,t,u,aL,Q int32
var aM,aN,aO,aP,R,S,T,aQ,aR,aS,U,aT,aU,aV,aW,V int32
var W,X,aX,aY,aZ int32
v=0
w=l5>>1
if w<=v{h=l4
i=v
}else{g=4
j=l3+g
f=l4
b=0
x=w
for{Y=int32(*_u8(a,uint32(b+(l0+j))))
c=1
Z=int32(*_u16(a,uint32(Y<<(uint(c)%32))+uint32(_consts[190])))
aa=int32(*_u8(a,uint32(b+(l0+l3))))
ab=int32(*_u16(a,uint32(aa<<(uint(c)%32))+uint32(_consts[190])))
ac=int32(*_u8(a,uint32(b+(l0+g))))
ad=int32(*_u16(a,uint32(ac<<(uint(c)%32))+uint32(_consts[190])))
ae=int32(*_u8(a,uint32(l0+b)))
af=int32(*_u16(a,uint32(ae<<(uint(c)%32))+uint32(_consts[190])))
y=Z+(ab+(ad+af))
k=511
z=y&k
e=7
l=4092
A=int32(uint32(y)>>(uint(e)%32))&l
ag= *_i32(a,uint32(A)+uint32(_consts[191]))
ah= *_i32(a,uint32(A)+uint32(_consts[192]))
n=512
o= -64
ai=int32(uint32(z*ag+ah*(n-z)-o)>>(uint(e)%32))
*_u16(a,uint32(f))=uint16(ai)
aj=int32(*_u8(a,uint32(b+(l1+j))))
ak=int32(*_u16(a,uint32(aj<<(uint(c)%32))+uint32(_consts[190])))
al=int32(*_u8(a,uint32(b+(l1+l3))))
am=int32(*_u16(a,uint32(al<<(uint(c)%32))+uint32(_consts[190])))
an=int32(*_u8(a,uint32(b+(l1+g))))
ao=int32(*_u16(a,uint32(an<<(uint(c)%32))+uint32(_consts[190])))
ap=int32(*_u8(a,uint32(l1+b)))
aq=int32(*_u16(a,uint32(ap<<(uint(c)%32))+uint32(_consts[190])))
B=ak+(am+(ao+aq))
C=B&k
D=int32(uint32(B)>>(uint(e)%32))&l
ar= *_i32(a,uint32(D)+uint32(_consts[191]))
as= *_i32(a,uint32(D)+uint32(_consts[192]))
at=int32(uint32(C*ar+as*(n-C)-o)>>(uint(e)%32))
*_u16(a,uint32(f+2))=uint16(at)
au=int32(*_u8(a,uint32(b+(l2+j))))
av=int32(*_u16(a,uint32(au<<(uint(c)%32))+uint32(_consts[190])))
aw=int32(*_u8(a,uint32(b+(l2+l3))))
ax=int32(*_u16(a,uint32(aw<<(uint(c)%32))+uint32(_consts[190])))
ay=int32(*_u8(a,uint32(b+(l2+g))))
az=int32(*_u16(a,uint32(ay<<(uint(c)%32))+uint32(_consts[190])))
aA=int32(*_u8(a,uint32(l2+b)))
aB=int32(*_u16(a,uint32(aA<<(uint(c)%32))+uint32(_consts[190])))
E=av+(ax+(az+aB))
F=E&k
G=int32(uint32(E)>>(uint(e)%32))&l
aC= *_i32(a,uint32(G)+uint32(_consts[191]))
aD= *_i32(a,uint32(G)+uint32(_consts[192]))
aE=int32(uint32(F*aC+aD*(n-F)-o)>>(uint(e)%32))
*_u16(a,uint32(f+4))=uint16(aE)
H=8
I=f+H
J=b+H
K=x-c
if K!=0{f=I
b=J
x=K
continue
}
break
break
}
h=I
i=J
}
if l5&1!=0{L=l0+i
aF=int32(*_u8(a,uint32(L+l3)))
d=1
aG=int32(*_u16(a,uint32(aF<<(uint(d)%32))+uint32(_consts[190])))
aH=int32(*_u8(a,uint32(L)))
aI=int32(*_u16(a,uint32(aH<<(uint(d)%32))+uint32(_consts[190])))
N=aG+aI
p=510
O=N<<(uint(d)%32)&p
q=6
r=2044
P=int32(uint32(N)>>(uint(q)%32))&r
aJ= *_i32(a,uint32(P)+uint32(_consts[191]))
aK= *_i32(a,uint32(P)+uint32(_consts[192]))
s=512
t= -64
u=7
aL=int32(uint32(O*aJ+aK*(s-O)-t)>>(uint(u)%32))
*_u16(a,uint32(h))=uint16(aL)
Q=l1+i
aM=int32(*_u8(a,uint32(Q+l3)))
aN=int32(*_u16(a,uint32(aM<<(uint(d)%32))+uint32(_consts[190])))
aO=int32(*_u8(a,uint32(Q)))
aP=int32(*_u16(a,uint32(aO<<(uint(d)%32))+uint32(_consts[190])))
R=aN+aP
S=R<<(uint(d)%32)&p
T=int32(uint32(R)>>(uint(q)%32))&r
aQ= *_i32(a,uint32(T)+uint32(_consts[191]))
aR= *_i32(a,uint32(T)+uint32(_consts[192]))
aS=int32(uint32(S*aQ+aR*(s-S)-t)>>(uint(u)%32))
*_u16(a,uint32(h)+2)=uint16(aS)
U=l2+i
aT=int32(*_u8(a,uint32(U+l3)))
aU=int32(*_u16(a,uint32(aT<<(uint(d)%32))+uint32(_consts[190])))
aV=int32(*_u8(a,uint32(U)))
aW=int32(*_u16(a,uint32(aV<<(uint(d)%32))+uint32(_consts[190])))
V=aU+aW
W=V<<(uint(d)%32)&p
X=int32(uint32(V)>>(uint(q)%32))&r
aX= *_i32(a,uint32(X)+uint32(_consts[191]))
aY= *_i32(a,uint32(X)+uint32(_consts[192]))
aZ=int32(uint32(W*aX+aY*(s-W)-t)>>(uint(u)%32))
*_u16(a,uint32(h)+4)=uint16(aZ)
}else{}
return
}
func Fn30038(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var av,b,A,B,C,j,d,c,k,e,D,E,F,G,H,I int32
var l,n,J,K,L,N,O,P,o,p,Q,R,S,T,U,V int32
var q,r,W,X,Y,f,g,h,i,aw,s,t,u,Z,ax,aa int32
var ab,ac,ad,ae,v,af,ag,ay,ah,ai,aj,ak,al,w,am,an int32
var az,ao,ap,x,aq,y,aA,ar,as,z,at,au int32
av=m.G0
b=av+ -64
A=int32(*_i16(a,uint32(l1)+16))
B=int32(*_i16(a,uint32(l1)))
C=A+B
j=int32(*_i16(a,uint32(l1)+8))
d=20091
c=16
k=int32(*_i16(a,uint32(l1)+24))
e=35468
D=j*d>>(uint(c)%32)+j+k*e>>(uint(c)%32)
*_i32(a,uint32(b)+12)=C-D
E=B-A
F=j*e>>(uint(c)%32)-(k+k*d>>(uint(c)%32))
*_i32(a,uint32(b)+8)=E-F
*_i32(a,uint32(b)+4)=F+E
*_i32(a,uint32(b))=D+C
G=int32(*_i16(a,uint32(l1)+18))
H=int32(*_i16(a,uint32(l1)+2))
I=G+H
l=int32(*_i16(a,uint32(l1)+10))
n=int32(*_i16(a,uint32(l1)+26))
J=l*d>>(uint(c)%32)+l+n*e>>(uint(c)%32)
*_i32(a,uint32(b)+28)=I-J
K=H-G
L=l*e>>(uint(c)%32)-(n+n*d>>(uint(c)%32))
*_i32(a,uint32(b)+24)=K-L
*_i32(a,uint32(b)+20)=L+K
*_i32(a,uint32(b)+16)=J+I
N=int32(*_i16(a,uint32(l1)+20))
O=int32(*_i16(a,uint32(l1)+4))
P=N+O
o=int32(*_i16(a,uint32(l1)+12))
p=int32(*_i16(a,uint32(l1)+28))
Q=o*d>>(uint(c)%32)+o+p*e>>(uint(c)%32)
*_i32(a,uint32(b)+44)=P-Q
R=O-N
S=o*e>>(uint(c)%32)-(p+p*d>>(uint(c)%32))
*_i32(a,uint32(b)+40)=R-S
*_i32(a,uint32(b)+36)=S+R
*_i32(a,uint32(b)+32)=Q+P
T=int32(*_i16(a,uint32(l1)+6))
U=int32(*_i16(a,uint32(l1)+22))
V=T-U
q=int32(*_i16(a,uint32(l1)+14))
r=int32(*_i16(a,uint32(l1)+30))
W=q*e>>(uint(c)%32)-(r*d>>(uint(c)%32)+r)
*_i32(a,uint32(b)+56)=V-W
*_i32(a,uint32(b)+52)=V+W
X=U+T
Y=q+q*d>>(uint(c)%32)+r*e>>(uint(c)%32)
*_i32(a,uint32(b)+60)=X-Y
*_i32(a,uint32(b)+48)=Y+X
f=b
g=0
for{h=l2+g
i=l0+g
aw=int32(*_u8(a,uint32(i)))
s=16
t= *_i32(a,uint32(f+s))
u= *_i32(a,uint32(f+48))
Z=t*20091>>(uint(s)%32)+t+u*35468>>(uint(s)%32)
ax= *_i32(a,uint32(f))
aa=ax+4
ab= *_i32(a,uint32(f+32))
ac=aa+ab
ad=aw+(Z+ac)>>3
ae=0
if ae<ad{v=ad
}else{v=ae
}
if 255<=v{af=255
}else{af=v
}
*_u8(a,uint32(h))=uint8(af)
ag=1
ay=int32(*_u8(a,uint32(i+ag)))
ah=16
ai=t*35468>>(uint(ah)%32)-(u+u*20091>>(uint(ah)%32))
aj=aa-ab
ak=ay+(ai+aj)>>3
al=0
if al<ak{w=ak
}else{w=al
}
if 255<=w{am=255
}else{am=w
}
*_u8(a,uint32(h+ag))=uint8(am)
an=2
az=int32(*_u8(a,uint32(i+an)))
ao=az+(aj-ai)>>3
ap=0
if ap<ao{x=ao
}else{x=ap
}
if 255<=x{aq=255
}else{aq=x
}
*_u8(a,uint32(h+an))=uint8(aq)
y=3
aA=int32(*_u8(a,uint32(i+y)))
ar=aA+(ac-Z)>>(uint(y)%32)
as=0
if as<ar{z=ar
}else{z=as
}
if 255<=z{at=255
}else{at=z
}
*_u8(a,uint32(h+y))=uint8(at)
au=g+32
if au!=128{f=f+4
g=au
continue
}
break
break
}
return
}
func Fn30133(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var af,e4,c,e5,aK,ag,b0,e6,b1,b2,b3,aL,aM,b4,b5,ah int32
var b6,d,O,aN,aO,b7,b8,b9,e7,b,ca,cb,e,e8,e9,cc int32
var ai,fa,P,aP,f,cd,ce,cf,cg,ch,ci,fb,fc,aQ,g,h int32
var aR,i,aS,aj,aT,cj,ck,cl,Q,fd,aU,fe,ff,cm,ak,aV int32
var cn,co,cp,cq,cr,cs,aW,ct,fg,cu,al,fh,R,aX,j,cv int32
var cw,cx,cy,cz,cA,fi,fj,aY,k,l,aZ,n,a0,am,a1,cB int32
var cC,cD,S,fk,a2,fl,fm,cE,an,a3,cF,cG,cH,cI,cJ,cK int32
var a4,cL,fn,cM,ao,fo,T,a5,o,cN,cO,cP,cQ,cR,cS,fp int32
var fq,a6,p,q,a7,r,a8,ap,a9,cT,cU,cV,U,fr,ba,fs int32
var ft,cW,aq,bb,cX,cY,cZ,c0,c1,c2,bc,c3,fu,fv,c4,ar int32
var fw,V,bd,s,c5,c6,c7,c8,c9,da,fx,fy,be,t,u,bf int32
var v,bg,as,bh,db,dc,dd,W,fz,bi,fA,fB,de,at,bj,df int32
var dg,dh,di,dj,dk,bk,dl,fC,dm,au,fD,X,bl,w,dn,do int32
var dp,dq,dr,ds,fE,fF,bm,x,y,bn,z,bo,av,bp,dt,du int32
var dv,Y,fG,bq,fH,fI,dw,aw,br,dx,dy,dz,dA,dB,dC,bs int32
var dD,ax,dE,fJ,fK,fL,ay,bt,dF,bu,dG,dH,dI,dJ,dK,fM int32
var dL,fN,fO,az,Z,bv,A,dM,dN,dO,dP,dQ,dR,fP,fQ,bw int32
var B,C,bx,D,by,aA,bz,dS,dT,dU,aa,fR,bA,fS,fT,dV int32
var aB,bB,dW,dX,dY,dZ,d0,d1,bC,d2,fU,d3,fV,fW,aC,bD int32
var d4,bE,d5,bF,E,ab,fX,aD,fY,ac,bG,F,d6,d7,d8,d9 int32
var ea,eb,fZ,f0,bH,G,H,bI,I,bJ,aE,bK,ec,ed,ee,ad int32
var f1,bL,f2,f3,ef,aF,bM,eg,eh,ei,ej,ek,el,bN,em,bO int32
var J,en,eo,ep,eq,er,es,f4,f5,bP,K,L,bQ,N,bR,aG int32
var bS,et,eu,ev,ae,f6,bT,f7,f8,ew,aH,bU,ex,ey,ez,eA int32
var eB,eC,bV,eD,f9,bW,eE,eF,eG,bX,eH,eI,ga,bY,gb,aI int32
var eJ,gc,aJ,eK,gd,eL,eM,ge,bZ,gf,gg,eN int32
var eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2,e3 int64
af=0
e4=m.G0
c=e4-16
m.G0=c
e5= *_i32(a,uint32(l4))
aK=c+4
ag= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(aK)+4)=ag
if ag==af{goto O
}
b0= *_i32(a,uint32(ag)+4)
e6= *_i32(a,uint32(ag)+8)
b1=b0
b2=b0+e6<<3
P: *_i32(a,uint32(aK)+8)=b2
*_i32(a,uint32(aK))=b1
b3= *_i32(a,uint32(c)+4)
if b3!=0{goto Q
}
R:gf= *_i32(a,uint32(l0)+20)
if gf!=0{goto S
}
eN=1
T:m.G0=c+16
return eN
O:b1=af
b2=0
goto P
Q:if l2!=0{goto U
}
aL=0
V:aM=1
if l2!=0{goto W
}
b4=aM
X:b5=0
ah=b5
b6=l5+int32(uint32(e5)>>8)&65535*60
d=b3
O=b5
aN=af
aO=af
Y:b7=ah&aL
b8=O&aL
if base.B2i32(b7==aN)&base.B2i32(b8==aO)==0{goto Z
}
b=b6
ca=aN
cb=aO
aa:e= *_i32(a,uint32(d)+4)
e8=int32(*_u8(a,uint32(d)))
switch e8{case 0:goto ab
case 1:goto ac
default:}
ax=int32(*_u16(a,uint32(d)+2))
if uint32(ax)<=511{goto ad
}
ay=1
bt=ax-ay
dF=base.I32_clz(bt)^31
bu=dF-ay
dG= -1
dH=bu
dI=int32(uint32(bt)>>(uint(bu)%32))&ay|dF<<(uint(ay)%32)
dJ=bt&int32(int64(dG<<(uint(bu)%32))^int64(dG))
ae:dK=dI+256
fM= *_i32(a,uint32(b)+4)
dL=int32(*_u8(a,uint32(dK+fM)))
fN= *_i32(a,uint32(b)+8)
fO=int32(*_u16(a,uint32(fN+dK<<1)))
az=int32(int64(dJ<<(uint(dL)%32))|int64(fO))
Z=dL+dH
if 0<Z{goto af
}
j:if e<=511{goto ag
}
aC=1
bD=e-aC
d4=base.I32_clz(bD)^31
bE=d4-aC
d5= -1
bF=int32(uint32(bD)>>(uint(bE)%32))&aC|d4<<(uint(aC)%32)
E=bE
ab=bD&int32(int64(d5<<(uint(bE)%32))^int64(d5))
ah:fX= *_i32(a,uint32(b)+56)
aD=int32(*_u16(a,uint32(fX+bF<<1)))
fY= *_i32(a,uint32(b)+52)
ac=int32(*_u8(a,uint32(fY+bF)))
if 0<ac{goto ai
}
k:if 0<E{goto aj
}
a:f9=int32(*_u16(a,uint32(d)+2))
bW=ah+f9
if l1<=bW{goto ak
}
eH=bW
eI=O
al:ga= *_i32(a,uint32(c)+4)
bY=ga+8
*_i32(a,uint32(c)+4)=bY
gb= *_i32(a,uint32(c)+12)
if gb==bY{goto am
}
bZ=bY
an:if bZ!=0{ah=eH
b6=b
d=bZ
O=eI
aN=ca
aO=cb
goto Y
}
goto R
U:aL=int32(-1)<<(uint(l2)%32)
goto V
W:b4=int32(uint32(int32(int64(l1)+int64(aM<<(uint(l2)%32)))-aM)>>(uint(l2)%32))
goto X
Z:b9=2
e7=int32(*_u16(a,uint32(l4+O>>(uint(l2)%32)*b4<<(uint(b9)%32)+ah>>(uint(l2)%32)<<(uint(b9)%32))+1))
b=l5+e7*60
ca=b7
cb=b8
goto aa
ac:fC= *_i32(a,uint32(b)+8)
dm=e+280
au=int32(*_u16(a,uint32(fC+dm<<1)))
fD= *_i32(a,uint32(b)+4)
X=int32(*_u8(a,uint32(fD+dm)))
if 0<X{goto ao
}
l:goto a
ab:e9= *_i32(a,uint32(b)+8)
cc=int32(uint32(e)>>8)&255
ai=int32(*_u16(a,uint32(e9+cc<<1)))
fa= *_i32(a,uint32(b)+4)
P=int32(*_u8(a,uint32(fa+cc)))
if 0<P{goto ap
}
m:fg= *_i32(a,uint32(b)+20)
cu=int32(*_u8(a,uint32(d)+6))
al=int32(*_u16(a,uint32(fg+cu<<1)))
fh= *_i32(a,uint32(b)+16)
R=int32(*_u8(a,uint32(fh+cu)))
if 0<R{goto aq
}
n:fn= *_i32(a,uint32(b)+32)
cM=int32(*_u8(a,uint32(d)+4))
ao=int32(*_u16(a,uint32(fn+cM<<1)))
fo= *_i32(a,uint32(b)+28)
T=int32(*_u8(a,uint32(fo+cM)))
if 0<T{goto ar
}
o:fu= *_i32(a,uint32(b)+44)
fv= *_i32(a,uint32(d)+4)
c4=int32(uint32(fv)>>24)
ar=int32(*_u16(a,uint32(fu+c4<<1)))
fw= *_i32(a,uint32(b)+40)
V=int32(*_u8(a,uint32(fw+c4)))
if 0<V{goto as
}
p:goto a
ap:aP= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
if 32<=f+P{goto at
}
if f<16{cr=ai
cs=P
aW=f
ct=aP
goto q
}
cf=ai
cg=P
ch=f
ci=aP
au:fb= *_i32(a,uint32(l0)+16)
fc= *_i32(a,uint32(l0)+12)
aQ=ch
g=fc
h=fb
aR=ci
av:if uint32(g+2)<=uint32(h){ak=g
aV=h
goto b
}
i= *_i32(a,uint32(l0)+8)
aS=h-i
eO=base.I64_extend_i32_s(aS)+32768
if 4294967295<uint64(eO){aU=i
goto r
}
aj=g-i
eP=eO+base.I64_extend_i32_u(aj)
if 4294967295<uint64(eP){aU=i
goto r
}
aT=base.I32_wrap_i64(eP)
if base.B2i32(i!=h)&base.B2i32(uint32(aT)<=uint32(aS))!=0{ak=g
aV=h
goto b
}
cj=int32(uint32(aS*3)>>1)
if uint32(aT)<uint32(cj){goto aw
}
ck=aT
ax:cl=ck&-1024+1024
Q=Fn30193(m,1,cl)
a=m.M
if Q!=0{goto ay
}
fd= *_i32(a,uint32(l0)+8)
aU=fd
r: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=aU
goto m
q: *_i32(a,uint32(l0)+4)=cs+aW
*_i32(a,uint32(l0))=int32(int64(cr<<(uint(aW)%32))|int64(ct))
goto m
at:cd=32
ce=cd-f
cf=int32(uint32(ai)>>(uint(ce)%32))
cg=P-ce
ch=cd
ci=int32(int64(ai<<(uint(f)%32))|int64(aP))
goto au
az:cr=cf
cs=cg
aW=cp
ct=cq
goto q
b: *_u16(a,uint32(ak))=uint16(aR)
cn=ak+2
*_i32(a,uint32(l0)+12)=cn
co=16
cp=aQ-co
cq=int32(uint32(aR)>>(uint(co)%32))
if 31<aQ{aQ=cp
g=cn
h=aV
aR=cq
goto av
}
goto az
ay:if i==g{goto s
}
if aj==0{goto s
}
fe= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,Q,fe,aj)
s:ff= *_i32(a,uint32(l0)+8)
Fn38023(m,ff)
a=m.M
cm=cl+Q
*_i32(a,uint32(l0)+16)=cm
*_i32(a,uint32(l0)+8)=Q
ak=Q+aj
aV=cm
goto b
aw:ck=cj
goto ax
aq:aX= *_i32(a,uint32(l0))
j= *_i32(a,uint32(l0)+4)
if 32<=j+R{goto aA
}
if j<16{cJ=al
cK=R
a4=j
cL=aX
goto t
}
cx=al
cy=R
cz=j
cA=aX
aB:fi= *_i32(a,uint32(l0)+16)
fj= *_i32(a,uint32(l0)+12)
aY=cz
k=fj
l=fi
aZ=cA
aC:if uint32(k+2)<=uint32(l){an=k
a3=l
goto c
}
n= *_i32(a,uint32(l0)+8)
a0=l-n
eQ=base.I64_extend_i32_s(a0)+32768
if 4294967295<uint64(eQ){a2=n
goto u
}
am=k-n
eR=eQ+base.I64_extend_i32_u(am)
if 4294967295<uint64(eR){a2=n
goto u
}
a1=base.I32_wrap_i64(eR)
if base.B2i32(n!=l)&base.B2i32(uint32(a1)<=uint32(a0))!=0{an=k
a3=l
goto c
}
cB=int32(uint32(a0*3)>>1)
if uint32(a1)<uint32(cB){goto aD
}
cC=a1
aE:cD=cC&-1024+1024
S=Fn30193(m,1,cD)
a=m.M
if S!=0{goto aF
}
fk= *_i32(a,uint32(l0)+8)
a2=fk
u: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=a2
goto n
t: *_i32(a,uint32(l0)+4)=cK+a4
*_i32(a,uint32(l0))=int32(int64(cJ<<(uint(a4)%32))|int64(cL))
goto n
aA:cv=32
cw=cv-j
cx=int32(uint32(al)>>(uint(cw)%32))
cy=R-cw
cz=cv
cA=int32(int64(al<<(uint(j)%32))|int64(aX))
goto aB
aG:cJ=cx
cK=cy
a4=cH
cL=cI
goto t
c: *_u16(a,uint32(an))=uint16(aZ)
cF=an+2
*_i32(a,uint32(l0)+12)=cF
cG=16
cH=aY-cG
cI=int32(uint32(aZ)>>(uint(cG)%32))
if 31<aY{aY=cH
k=cF
l=a3
aZ=cI
goto aC
}
goto aG
aF:if n==k{goto v
}
if am==0{goto v
}
fl= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,S,fl,am)
v:fm= *_i32(a,uint32(l0)+8)
Fn38023(m,fm)
a=m.M
cE=cD+S
*_i32(a,uint32(l0)+16)=cE
*_i32(a,uint32(l0)+8)=S
an=S+am
a3=cE
goto c
aD:cC=cB
goto aE
ar:a5= *_i32(a,uint32(l0))
o= *_i32(a,uint32(l0)+4)
if 32<=o+T{goto aH
}
if o<16{c1=ao
c2=T
bc=o
c3=a5
goto w
}
cP=ao
cQ=T
cR=o
cS=a5
aI:fp= *_i32(a,uint32(l0)+16)
fq= *_i32(a,uint32(l0)+12)
a6=cR
p=fq
q=fp
a7=cS
aJ:if uint32(p+2)<=uint32(q){aq=p
bb=q
goto d
}
r= *_i32(a,uint32(l0)+8)
a8=q-r
eS=base.I64_extend_i32_s(a8)+32768
if 4294967295<uint64(eS){ba=r
goto x
}
ap=p-r
eT=eS+base.I64_extend_i32_u(ap)
if 4294967295<uint64(eT){ba=r
goto x
}
a9=base.I32_wrap_i64(eT)
if base.B2i32(r!=q)&base.B2i32(uint32(a9)<=uint32(a8))!=0{aq=p
bb=q
goto d
}
cT=int32(uint32(a8*3)>>1)
if uint32(a9)<uint32(cT){goto aK
}
cU=a9
aL:cV=cU&-1024+1024
U=Fn30193(m,1,cV)
a=m.M
if U!=0{goto aM
}
fr= *_i32(a,uint32(l0)+8)
ba=fr
x: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=ba
goto o
w: *_i32(a,uint32(l0)+4)=c2+bc
*_i32(a,uint32(l0))=int32(int64(c1<<(uint(bc)%32))|int64(c3))
goto o
aH:cN=32
cO=cN-o
cP=int32(uint32(ao)>>(uint(cO)%32))
cQ=T-cO
cR=cN
cS=int32(int64(ao<<(uint(o)%32))|int64(a5))
goto aI
aN:c1=cP
c2=cQ
bc=cZ
c3=c0
goto w
d: *_u16(a,uint32(aq))=uint16(a7)
cX=aq+2
*_i32(a,uint32(l0)+12)=cX
cY=16
cZ=a6-cY
c0=int32(uint32(a7)>>(uint(cY)%32))
if 31<a6{a6=cZ
p=cX
q=bb
a7=c0
goto aJ
}
goto aN
aM:if r==p{goto y
}
if ap==0{goto y
}
fs= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,U,fs,ap)
y:ft= *_i32(a,uint32(l0)+8)
Fn38023(m,ft)
a=m.M
cW=cV+U
*_i32(a,uint32(l0)+16)=cW
*_i32(a,uint32(l0)+8)=U
aq=U+ap
bb=cW
goto d
aK:cU=cT
goto aL
as:bd= *_i32(a,uint32(l0))
s= *_i32(a,uint32(l0)+4)
if 32<=s+V{goto aO
}
if s<16{dj=ar
dk=V
bk=s
dl=bd
goto z
}
c7=ar
c8=V
c9=s
da=bd
aP:fx= *_i32(a,uint32(l0)+16)
fy= *_i32(a,uint32(l0)+12)
be=c9
t=fy
u=fx
bf=da
aQ:if uint32(t+2)<=uint32(u){at=t
bj=u
goto e
}
v= *_i32(a,uint32(l0)+8)
bg=u-v
eU=base.I64_extend_i32_s(bg)+32768
if 4294967295<uint64(eU){bi=v
goto A
}
as=t-v
eV=eU+base.I64_extend_i32_u(as)
if 4294967295<uint64(eV){bi=v
goto A
}
bh=base.I32_wrap_i64(eV)
if base.B2i32(v!=u)&base.B2i32(uint32(bh)<=uint32(bg))!=0{at=t
bj=u
goto e
}
db=int32(uint32(bg*3)>>1)
if uint32(bh)<uint32(db){goto aR
}
dc=bh
aS:dd=dc&-1024+1024
W=Fn30193(m,1,dd)
a=m.M
if W!=0{goto aT
}
fz= *_i32(a,uint32(l0)+8)
bi=fz
A: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=bi
goto p
z: *_i32(a,uint32(l0)+4)=dk+bk
*_i32(a,uint32(l0))=int32(int64(dj<<(uint(bk)%32))|int64(dl))
goto p
aO:c5=32
c6=c5-s
c7=int32(uint32(ar)>>(uint(c6)%32))
c8=V-c6
c9=c5
da=int32(int64(ar<<(uint(s)%32))|int64(bd))
goto aP
aU:dj=c7
dk=c8
bk=dh
dl=di
goto z
e: *_u16(a,uint32(at))=uint16(bf)
df=at+2
*_i32(a,uint32(l0)+12)=df
dg=16
dh=be-dg
di=int32(uint32(bf)>>(uint(dg)%32))
if 31<be{be=dh
t=df
u=bj
bf=di
goto aQ
}
goto aU
aT:if v==t{goto B
}
if as==0{goto B
}
fA= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,W,fA,as)
B:fB= *_i32(a,uint32(l0)+8)
Fn38023(m,fB)
a=m.M
de=dd+W
*_i32(a,uint32(l0)+16)=de
*_i32(a,uint32(l0)+8)=W
at=W+as
bj=de
goto e
aR:dc=db
goto aS
ao:bl= *_i32(a,uint32(l0))
w= *_i32(a,uint32(l0)+4)
if 32<=w+X{goto aV
}
if w<16{dB=au
dC=X
bs=w
dD=bl
goto C
}
dp=au
dq=X
dr=w
ds=bl
aW:fE= *_i32(a,uint32(l0)+16)
fF= *_i32(a,uint32(l0)+12)
bm=dr
x=fF
y=fE
bn=ds
aX:if uint32(x+2)<=uint32(y){aw=x
br=y
goto f
}
z= *_i32(a,uint32(l0)+8)
bo=y-z
eW=base.I64_extend_i32_s(bo)+32768
if 4294967295<uint64(eW){bq=z
goto D
}
av=x-z
eX=eW+base.I64_extend_i32_u(av)
if 4294967295<uint64(eX){bq=z
goto D
}
bp=base.I32_wrap_i64(eX)
if base.B2i32(z!=y)&base.B2i32(uint32(bp)<=uint32(bo))!=0{aw=x
br=y
goto f
}
dt=int32(uint32(bo*3)>>1)
if uint32(bp)<uint32(dt){goto aY
}
du=bp
aZ:dv=du&-1024+1024
Y=Fn30193(m,1,dv)
a=m.M
if Y!=0{goto a0
}
fG= *_i32(a,uint32(l0)+8)
bq=fG
D: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=bq
goto l
C: *_i32(a,uint32(l0)+4)=dC+bs
*_i32(a,uint32(l0))=int32(int64(dB<<(uint(bs)%32))|int64(dD))
goto l
aV:dn=32
do=dn-w
dp=int32(uint32(au)>>(uint(do)%32))
dq=X-do
dr=dn
ds=int32(int64(au<<(uint(w)%32))|int64(bl))
goto aW
a1:dB=dp
dC=dq
bs=dz
dD=dA
goto C
f: *_u16(a,uint32(aw))=uint16(bn)
dx=aw+2
*_i32(a,uint32(l0)+12)=dx
dy=16
dz=bm-dy
dA=int32(uint32(bn)>>(uint(dy)%32))
if 31<bm{bm=dz
x=dx
y=br
bn=dA
goto aX
}
goto a1
a0:if z==x{goto E
}
if av==0{goto E
}
fH= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,Y,fH,av)
E:fI= *_i32(a,uint32(l0)+8)
Fn38023(m,fI)
a=m.M
dw=dv+Y
*_i32(a,uint32(l0)+16)=dw
*_i32(a,uint32(l0)+8)=Y
aw=Y+av
br=dw
goto f
aY:du=dt
goto aZ
ad:dE=ax<<1
fJ=int32(*_i8(a,uint32(dE)+uint32(_consts[193])))
fK=int32(*_i8(a,uint32(dE)+uint32(_consts[194])))
fL=int32(*_u8(a,uint32(ax)+uint32(_consts[195])))
dH=fK
dI=fJ
dJ=fL
goto ae
af:bv= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+4)
if 32<=A+Z{goto a2
}
if A<16{d0=az
d1=Z
bC=A
d2=bv
goto F
}
dO=az
dP=Z
dQ=A
dR=bv
a3:fP= *_i32(a,uint32(l0)+16)
fQ= *_i32(a,uint32(l0)+12)
bw=dQ
B=fQ
C=fP
bx=dR
a4:if uint32(B+2)<=uint32(C){aB=B
bB=C
goto g
}
D= *_i32(a,uint32(l0)+8)
by=C-D
eY=base.I64_extend_i32_s(by)+32768
if 4294967295<uint64(eY){bA=D
goto G
}
aA=B-D
eZ=eY+base.I64_extend_i32_u(aA)
if 4294967295<uint64(eZ){bA=D
goto G
}
bz=base.I32_wrap_i64(eZ)
if base.B2i32(D!=C)&base.B2i32(uint32(bz)<=uint32(by))!=0{aB=B
bB=C
goto g
}
dS=int32(uint32(by*3)>>1)
if uint32(bz)<uint32(dS){goto a5
}
dT=bz
a6:dU=dT&-1024+1024
aa=Fn30193(m,1,dU)
a=m.M
if aa!=0{goto a7
}
fR= *_i32(a,uint32(l0)+8)
bA=fR
G: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=bA
goto j
F: *_i32(a,uint32(l0)+4)=d1+bC
*_i32(a,uint32(l0))=int32(int64(d0<<(uint(bC)%32))|int64(d2))
goto j
a2:dM=32
dN=dM-A
dO=int32(uint32(az)>>(uint(dN)%32))
dP=Z-dN
dQ=dM
dR=int32(int64(az<<(uint(A)%32))|int64(bv))
goto a3
a8:d0=dO
d1=dP
bC=dY
d2=dZ
goto F
g: *_u16(a,uint32(aB))=uint16(bx)
dW=aB+2
*_i32(a,uint32(l0)+12)=dW
dX=16
dY=bw-dX
dZ=int32(uint32(bx)>>(uint(dX)%32))
if 31<bw{bw=dY
B=dW
C=bB
bx=dZ
goto a4
}
goto a8
a7:if D==B{goto H
}
if aA==0{goto H
}
fS= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,aa,fS,aA)
H:fT= *_i32(a,uint32(l0)+8)
Fn38023(m,fT)
a=m.M
dV=dU+aa
*_i32(a,uint32(l0)+16)=dV
*_i32(a,uint32(l0)+8)=aa
aB=aa+aA
bB=dV
goto g
a5:dT=dS
goto a6
ag:fU=int32(*_u8(a,uint32(e)+uint32(_consts[195])))
d3=e<<1
fV=int32(*_i8(a,uint32(d3)+uint32(_consts[194])))
fW=int32(*_i8(a,uint32(d3)+uint32(_consts[193])))
bF=fW
E=fV
ab=fU
goto ah
ai:bG= *_i32(a,uint32(l0))
F= *_i32(a,uint32(l0)+4)
if 32<=F+ac{goto a9
}
if F<16{ek=aD
el=ac
bN=F
em=bG
goto I
}
d8=aD
d9=ac
ea=F
eb=bG
ba:fZ= *_i32(a,uint32(l0)+16)
f0= *_i32(a,uint32(l0)+12)
bH=ea
G=f0
H=fZ
bI=eb
bb:if uint32(G+2)<=uint32(H){aF=G
bM=H
goto h
}
I= *_i32(a,uint32(l0)+8)
bJ=H-I
e0=base.I64_extend_i32_s(bJ)+32768
if 4294967295<uint64(e0){bL=I
goto J
}
aE=G-I
e1=e0+base.I64_extend_i32_u(aE)
if 4294967295<uint64(e1){bL=I
goto J
}
bK=base.I32_wrap_i64(e1)
if base.B2i32(I!=H)&base.B2i32(uint32(bK)<=uint32(bJ))!=0{aF=G
bM=H
goto h
}
ec=int32(uint32(bJ*3)>>1)
if uint32(bK)<uint32(ec){goto bc
}
ed=bK
bd:ee=ed&-1024+1024
ad=Fn30193(m,1,ee)
a=m.M
if ad!=0{goto be
}
f1= *_i32(a,uint32(l0)+8)
bL=f1
J: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=bL
goto k
I: *_i32(a,uint32(l0)+4)=el+bN
*_i32(a,uint32(l0))=int32(int64(ek<<(uint(bN)%32))|int64(em))
goto k
a9:d6=32
d7=d6-F
d8=int32(uint32(aD)>>(uint(d7)%32))
d9=ac-d7
ea=d6
eb=int32(int64(aD<<(uint(F)%32))|int64(bG))
goto ba
bf:ek=d8
el=d9
bN=ei
em=ej
goto I
h: *_u16(a,uint32(aF))=uint16(bI)
eg=aF+2
*_i32(a,uint32(l0)+12)=eg
eh=16
ei=bH-eh
ej=int32(uint32(bI)>>(uint(eh)%32))
if 31<bH{bH=ei
G=eg
H=bM
bI=ej
goto bb
}
goto bf
be:if I==G{goto K
}
if aE==0{goto K
}
f2= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,ad,f2,aE)
K:f3= *_i32(a,uint32(l0)+8)
Fn38023(m,f3)
a=m.M
ef=ee+ad
*_i32(a,uint32(l0)+16)=ef
*_i32(a,uint32(l0)+8)=ad
aF=ad+aE
bM=ef
goto h
bc:ed=ec
goto bd
aj:bO= *_i32(a,uint32(l0))
J= *_i32(a,uint32(l0)+4)
if 32<=J+E{goto bg
}
if J<16{eB=ab
eC=E
bV=J
eD=bO
goto L
}
ep=ab
eq=E
er=J
es=bO
bh:f4= *_i32(a,uint32(l0)+16)
f5= *_i32(a,uint32(l0)+12)
bP=er
K=f5
L=f4
bQ=es
bi:if uint32(K+2)<=uint32(L){aH=K
bU=L
goto i
}
N= *_i32(a,uint32(l0)+8)
bR=L-N
e2=base.I64_extend_i32_s(bR)+32768
if 4294967295<uint64(e2){bT=N
goto M
}
aG=K-N
e3=e2+base.I64_extend_i32_u(aG)
if 4294967295<uint64(e3){bT=N
goto M
}
bS=base.I32_wrap_i64(e3)
if base.B2i32(N!=L)&base.B2i32(uint32(bS)<=uint32(bR))!=0{aH=K
bU=L
goto i
}
et=int32(uint32(bR*3)>>1)
if uint32(bS)<uint32(et){goto bj
}
eu=bS
bk:ev=eu&-1024+1024
ae=Fn30193(m,1,ev)
a=m.M
if ae!=0{goto bl
}
f6= *_i32(a,uint32(l0)+8)
bT=f6
M: *_i32(a,uint32(l0)+20)=1
*_i32(a,uint32(l0)+12)=bT
goto a
L: *_i32(a,uint32(l0)+4)=eC+bV
*_i32(a,uint32(l0))=int32(int64(eB<<(uint(bV)%32))|int64(eD))
goto a
bg:en=32
eo=en-J
ep=int32(uint32(ab)>>(uint(eo)%32))
eq=E-eo
er=en
es=int32(int64(ab<<(uint(J)%32))|int64(bO))
goto bh
bm:eB=ep
eC=eq
bV=ez
eD=eA
goto L
i: *_u16(a,uint32(aH))=uint16(bQ)
ex=aH+2
*_i32(a,uint32(l0)+12)=ex
ey=16
ez=bP-ey
eA=int32(uint32(bQ)>>(uint(ey)%32))
if 31<bP{bP=ez
K=ex
L=bU
bQ=eA
goto bi
}
goto bm
bl:if N==K{goto N
}
if aG==0{goto N
}
f7= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,ae,f7,aG)
N:f8= *_i32(a,uint32(l0)+8)
Fn38023(m,f8)
a=m.M
ew=ev+ae
*_i32(a,uint32(l0)+16)=ew
*_i32(a,uint32(l0)+8)=ae
aH=ae+aG
bU=ew
goto i
bj:eu=et
goto bk
ak:eE=bW
eF=O
bn:eG=eF+1
bX=eE-l1
if l1<=bX{eE=bX
eF=eG
goto bn
}
eH=bX
eI=eG
goto al
am:aI=c+4
eJ=0
gc= *_i32(a,uint32(aI)+4)
aJ= *_i32(a,uint32(gc))
if aJ==eJ{goto bo
}
eK= *_i32(a,uint32(aJ)+4)
gd= *_i32(a,uint32(aJ)+8)
eL=eK
eM=eK+gd<<3
bp: *_i32(a,uint32(aI)+8)=eM
*_i32(a,uint32(aI))=eL
*_i32(a,uint32(aI)+4)=aJ
ge= *_i32(a,uint32(c)+4)
bZ=ge
goto an
bo:eL=eJ
eM=0
goto bp
S:gg= *_i32(a,uint32(l6)+92)
if gg==0{goto bq
}
br:eN=0
goto T
bq: *_i32(a,uint32(l6)+92)=1
goto br
}
func Fn30504(m*base.Module,l0 int32){a:=m.M
var G,ab,ac,ad,c,ae,w,H,af,j,ag,I,ah,ai,aj,ak int32
var J,al,x,K,e,f,q,L,am,g,k,h,d,r,s,y int32
var t,N,z,u,O,an,ao,A,P,ap,Q,B,C,R,S,T int32
var aq,D,U,b,i,v,V,W,E,l,F,X,Y,Z,n,o int32
var p,aa,ar int32
G=0
ab=m.G0
ac=m.G4
if ab-ac<65536{goto c
}
ad=m.G0
m.G0=ad-32
c= *_i32(a,uint32(l0)+444)
ae= *_i32(a,uint32(l0)+328)
if 0<ae{goto d
}
e:x=0
K= *_i32(a,uint32(l0)+356)
if x<K{goto f
}
aa=x
g: *_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+124)=aa
*_i64(a,uint32(c)+16)=0
ar=m.G0
m.G0=ar+32
return
c:base.Wasm_trap_unreachable()
for{}
d:w=l0+332
H=G
h:af= *_i32(a,uint32(w))
j= *_i32(a,uint32(af)+20)
if uint32(j)<=3{goto i
}
j:I= *_i32(a,uint32(l0))
*_i32(a,uint32(I)+24)=j
*_i32(a,uint32(I)+20)=50
ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah))
m.T0[ai].(func(*base.Module,int32))(m,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
k:Fn30497(m,l0,1,j,c+28+j<<2)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
J=H+1
al= *_i32(a,uint32(l0)+328)
if J<al{w=w+4
H=J
goto h
}
goto e
i:ag= *_i32(a,uint32(l0+180+j<<2))
if ag!=0{goto k
}
goto j
b:return
f:e=x
f=G
q=K
l:L=2
am= *_i32(a,uint32(l0+360+f<<(uint(L)%32)))
g= *_i32(a,uint32(l0+332+am<<(uint(L)%32)))
k= *_i32(a,uint32(g)+56)
if k<=0{n=e
o=f
p=q
goto a
}
h= *_i32(a,uint32(g)+4)
d= *_i32(a,uint32(g)+52)
if 0<d{goto m
}
D=k&3
U=0
if 4<=uint32(k){goto n
}
W=U
E=e
o:l=c+136+E*12
F=W
X=D
p: *_i32(a,uint32(l))=d
*_i32(a,uint32(l-4))=F
*_i32(a,uint32(l-8))=h
Y=1
Z=X-Y
if Z!=0{l=l+12
F=F+Y
X=Z
goto p
}
n=E+D
o=f
p=q
a:if o<p{e=n
f=o
q=p
goto l
}
aa=n
goto g
m:r=e
s=d
y=0
t=f
N=k
q:z=c+128+r*12
*_i32(a,uint32(z)+8)=s
*_i32(a,uint32(z)+4)=y
*_i32(a,uint32(z))=h
if 0<s{goto r
}
Q=s
B=t
C=N
s:R=1
S=r+R
T=y+R
if T<C{r=S
s=Q
y=T
t=B
N=C
goto q
}
aq= *_i32(a,uint32(l0)+356)
n=S
o=B
p=aq
goto a
r:u=c+248+t<<2
O=0
t: *_i32(a,uint32(u))=r
an= *_i32(a,uint32(g)+20)
ao= *_i32(a,uint32(c+28+an<<2))
*_i32(a,uint32(u-204))=ao
A=O+1
P= *_i32(a,uint32(g)+52)
if A<P{u=u+4
O=A
goto t
}
ap= *_i32(a,uint32(g)+56)
Q=P
B=A+t
C=ap
goto s
n:b=c+e*12
i=U
u: *_i32(a,uint32(b+172))=d
*_i32(a,uint32(b+168))=i+3
*_i32(a,uint32(b+164))=h
*_i32(a,uint32(b+160))=d
*_i32(a,uint32(b+156))=i+2
*_i32(a,uint32(b+152))=h
*_i32(a,uint32(b+148))=d
*_i32(a,uint32(b+144))=i+1
*_i32(a,uint32(b+140))=h
*_i32(a,uint32(b+136))=d
*_i32(a,uint32(b+132))=i
*_i32(a,uint32(b+128))=h
v=i+4
if v!=k&2147483644{b=b+48
i=v
goto u
}
V=v+e
if D==0{n=V
o=f
p=q
goto a
}
W=v
E=V
goto o
}
func Fn30619(m*base.Module,l0 int32){a:=m.M
var g,b,t,u,d,v,w,x,y,z,A,B,C,D,E,F int32
var G,H,I,J,K,L,N,O,P,h,i,j,Q,k,R,l int32
var S,T,U,V,W,X,Y,Z,aa,n,c,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av int32
var aw,f,o,p,q,ax,r,ay,s,az,aA,aB,e,aC,aD,aE int32
var aF,aG,aH int32
g=0
for{b=l0+g
t=b+16
u= *_i32(a,uint32(t))
d=12
v=b+d
w= *_i32(a,uint32(v))
x=u+w
y=b+28
z= *_i32(a,uint32(y))
A= *_i32(a,uint32(b))
B=z+A
C=x+B
D=b+20
E= *_i32(a,uint32(D))
F=b+8
G= *_i32(a,uint32(F))
H=E+G
I=b+24
J= *_i32(a,uint32(I))
K=b+4
L= *_i32(a,uint32(K))
N=J+L
O=H+N
P=1
*_i32(a,uint32(t))=(C-O)<<(uint(P)%32)
*_i32(a,uint32(b))=(C+O)<<(uint(P)%32)
h=w-u
i=A-z
j=2048
Q=(h+i)*-7373+j
k=L-J
R=h+k
l=G-E
S=l+i
T=(R+S)*9633
U=T+R*-16069
*_i32(a,uint32(y))=(Q+h*2446+U)>>(uint(d)%32)
V=B-x
W=N-H
X=(V+W)*4433+j
*_i32(a,uint32(I))=(X+W*-15137)>>(uint(d)%32)
*_i32(a,uint32(F))=(X+V*6270)>>(uint(d)%32)
Y=(l+k)*-20995+j
Z=T+S*-3196
*_i32(a,uint32(D))=(Y+l*16819+Z)>>(uint(d)%32)
*_i32(a,uint32(v))=(Y+k*25172+U)>>(uint(d)%32)
*_i32(a,uint32(K))=(Q+i*12299+Z)>>(uint(d)%32)
aa=g+32
if aa!=256{g=aa
continue
}
break
break
}
n=0
for{c=l0+n
ab=c+128
ac= *_i32(a,uint32(ab))
ad=c+96
ae= *_i32(a,uint32(ad))
af=ac+ae
ag=c+224
ah= *_i32(a,uint32(ag))
ai= *_i32(a,uint32(c))
aj=ah+ai
ak=af+aj
al=c+160
am= *_i32(a,uint32(al))
an=c- -64
ao= *_i32(a,uint32(an))
ap=am+ao
aq=c+192
ar= *_i32(a,uint32(aq))
as=32
at=c+as
au= *_i32(a,uint32(at))
av=ar+au
aw=ap+av
f=1
*_i32(a,uint32(ab))=(ak-aw+f)>>(uint(f)%32)
*_i32(a,uint32(c))=(ak+aw+f)>>(uint(f)%32)
o=ae-ac
p=ai-ah
q= -8192
ax=(o+p)*-7373-q
r=au-ar
ay=o+r
s=ao-am
az=s+p
aA=(ay+az)*9633
aB=aA+ay*-16069
e=14
*_i32(a,uint32(ag))=(ax+o*2446+aB)>>(uint(e)%32)
aC=aj-af
aD=av-ap
aE=(aC+aD)*4433-q
*_i32(a,uint32(aq))=(aE+aD*-15137)>>(uint(e)%32)
*_i32(a,uint32(an))=(aE+aC*6270)>>(uint(e)%32)
aF=(s+r)*-20995-q
aG=aA+az*-3196
*_i32(a,uint32(al))=(aF+s*16819+aG)>>(uint(e)%32)
*_i32(a,uint32(ad))=(aF+r*25172+aB)>>(uint(e)%32)
*_i32(a,uint32(at))=(ax+p*12299+aG)>>(uint(e)%32)
aH=n+4
if aH!=as{n=aH
continue
}
break
break
}
return
}
func Fn30687(m*base.Module,l0 int32){a:=m.M
var B,C,D,b,E,h,i,j,k,l,n,o,p,q,r,s int32
var t,u,v,w,x,e,f,c,d,y,g,z int32
var A int64
B= *_i32(a,uint32(l0)+460)
C= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(C))
b=m.T0[D].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,2044)
a=m.M
E=m.ExcPending
if E!=0{return
}
*_i64(a,uint32(b)+1020)=4294967296
*_i64(a,uint32(b)+1028)=12884901890
*_i64(a,uint32(b)+1012)= -2
*_i64(a,uint32(b)+1036)=21474836484
*_i64(a,uint32(b)+1004)= -8589934596
*_i64(a,uint32(b)+1044)=30064771078
*_i64(a,uint32(b)+996)= -17179869190
*_i64(a,uint32(b)+1052)=38654705672
*_i64(a,uint32(b)+988)= -25769803784
*_i64(a,uint32(b)+1060)=47244640266
*_i32(a,uint32(b)+984)= -9
*_i64(a,uint32(b)+976)= -38654705675
*_i64(a,uint32(b)+1068)=55834574860
*_i64(a,uint32(b)+968)= -47244640269
*_i64(a,uint32(b)+1076)=64424509454
*_i64(a,uint32(b)+960)= -55834574863
*_i32(a,uint32(b)+1084)=16
*_i32(a,uint32(B)+44)=b+1020
*_i64(a,uint32(b)+1088)=73014444048
*_i64(a,uint32(b)+952)= -64424509456
*_i32(a,uint32(b)+1096)=17
*_i64(a,uint32(b)+944)= -68719476753
*_i64(a,uint32(b)+1100)=77309411346
*_i64(a,uint32(b)+936)= -73014444050
*_i64(a,uint32(b)+928)= -77309411347
*_i64(a,uint32(b)+1108)=81604378643
*_i64(a,uint32(b)+1116)=85899345940
*_i64(a,uint32(b)+920)= -81604378644
*_i64(a,uint32(b)+1124)=90194313237
*_i64(a,uint32(b)+912)= -85899345941
*_i64(a,uint32(b)+1132)=94489280534
*_i64(a,uint32(b)+904)= -90194313238
*_i64(a,uint32(b)+1140)=98784247831
*_i64(a,uint32(b)+896)= -94489280535
h=24
*_i32(a,uint32(b)+1148)=h
*_i32(a,uint32(b)+1152)=h
i= -24
*_i32(a,uint32(b)+892)=i
j=25
*_i32(a,uint32(b)+1156)=j
*_i32(a,uint32(b)+888)=i
*_i32(a,uint32(b)+1160)=j
k= -25
*_i32(a,uint32(b)+884)=k
l=26
*_i32(a,uint32(b)+1164)=l
*_i32(a,uint32(b)+880)=k
*_i32(a,uint32(b)+1168)=l
n= -26
*_i32(a,uint32(b)+876)=n
o=27
*_i32(a,uint32(b)+1172)=o
*_i32(a,uint32(b)+872)=n
*_i32(a,uint32(b)+1176)=o
p= -27
*_i32(a,uint32(b)+868)=p
q=28
*_i32(a,uint32(b)+1180)=q
*_i32(a,uint32(b)+864)=p
*_i32(a,uint32(b)+1184)=q
r= -28
*_i32(a,uint32(b)+860)=r
s=29
*_i32(a,uint32(b)+1188)=s
*_i32(a,uint32(b)+856)=r
*_i32(a,uint32(b)+1192)=s
t= -29
*_i32(a,uint32(b)+852)=t
u=30
*_i32(a,uint32(b)+1196)=u
*_i32(a,uint32(b)+848)=t
*_i32(a,uint32(b)+1200)=u
v= -30
*_i32(a,uint32(b)+844)=v
w=31
*_i32(a,uint32(b)+1204)=w
*_i32(a,uint32(b)+840)=v
*_i32(a,uint32(b)+1208)=w
x= -31
*_i32(a,uint32(b)+836)=x
*_i32(a,uint32(b)+832)=x
e=0
f=832
for{c=b+f
d= -32
*_i32(a,uint32(c-8))=d
y=b+e
A=137438953504
*_i64(a,uint32(y+1212))=A
*_i64(a,uint32(y+1220))=A
*_i32(a,uint32(c-4))=d
g=16
*_i32(a,uint32(c-g))=d
*_i32(a,uint32(c-12))=d
z=f-g
if z!=0{e=e+g
f=z
continue
}
break
break
}
return
}
func Fn32436(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,s,b,t,u,v,f,w,x,k,y,z,g,e,c,l int32
var h,A,n,o,B,C,p,D,i,q,E,F,G int32
var H,d,j,I int64
r=int32(*_u8(a,uint32(l0)+56))
if r!=0{goto b
}
s= *_i32(a,uint32(l0)+12)
if s+l1<16{goto c
}
H= *_i64(a,uint32(l0)+48)
b=Fn34278(m,40)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
*_i32(a,uint32(l0)+52)=40
*_i32(a,uint32(l0)+48)=b
d=0
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+32)=d
u=1
*_u8(a,uint32(l0)+56)=uint8(u)
v= *_i32(a,uint32(l0)+12)
if v<=0{goto b
}
f=0
j=H
e:w= *_i32(a,uint32(l0)+48)
x=base.I32_wrap_i64(j)&15
*_u8(a,uint32(w+f))=uint8(x)
k=f+1
y= *_i32(a,uint32(l0)+12)
if k<y{f=k
j=int64(uint64(j)>>4)
goto e
}
z=int32(*_u8(a,uint32(l0)+56))
if z!=1{goto c
}
b:g= *_i32(a,uint32(l0)+12)
e=g+l1
if e!=0{goto f
}
i=g
g:if i!=0{goto h
}
i:if l1==0{goto d
}
E= *_i32(a,uint32(l0)+48)
base.MemoryFill(m,E,int32(0),l1)
d:F= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=F-l1
G= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=G+l1
return
c:I= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+48)=I<<(uint(base.I64_extend_i32_u(l1<<2))%64)
goto d
a:return
f:c= *_i32(a,uint32(l0)+52)
if c<e{goto j
}
p=g
k:D=1
*_u8(a,uint32(l0)+56)=uint8(D)
i=p
goto g
j:l=e<<1
h=Fn34278(m,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
n= *_i32(a,uint32(l0)+48)
if c!=0{goto l
}
m:o=e-c
if o!=0{goto n
}
o:Fn34280(m,n)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(l0)+52)=l
*_i32(a,uint32(l0)+48)=h
C= *_i32(a,uint32(l0)+12)
p=C
goto k
l:base.MemoryCopy(m,h,n,c)
goto m
n:base.MemoryFill(m,h+c,int32(0),o)
goto o
h:q= *_i32(a,uint32(l0)+48)
base.MemoryCopy(m,q+l1,q,i)
goto i
}
func Fn33704(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,W,b,X,Y,A,B,C,D,Z,j,g,aa,e,ab,p int32
var ac,k,ad,ae,af,ag,E,F,ah,ai,G,aj,H,c,ak,al int32
var am,I,an,ao,ap,aq,J,h,ar,q,r,K,as,l,at,s int32
var n,t,L,N,O,o,au,P,av,Q,aw,R,ax,S,T,ay int32
var u,az,aA,aB,aC,aD,aE,v,aF,aG,aH,d,aI,U,aJ,w int32
var aK,aL,x,V,f int32
var y,z,aM,aN,aO,aP,aQ,aR,aS int64
_=ad
i=0
W=m.G0
b=W-464
m.G0=b
X= *_i32(a,uint32(l2))
if i<X{f=i
goto a
}
Y= *_i32(a,uint32(l1)+8)
A=int32(*_i16(a,uint32(l1)+4))
if A<0{goto h
}
B=A>>5
i:if 124<=B{goto j
}
*_i32(a,uint32(b)+44)=b+48
C=b+44
D=128
Z= *_i32(a,uint32(l1)+8)
j=int32(*_i16(a,uint32(l1)+4))
if j<0{goto k
}
g=j>>5
l:aa= *_i32(a,uint32(l2))
if aa<=0{goto m
}
d:ae= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+8)=ae
af= *_i32(a,uint32(l2))
if 0<af{f=i
goto a
}
ag= *_i32(a,uint32(l1)+8)
E=int32(*_i16(a,uint32(l1)+4))
if E<0{goto n
}
F=E>>5
o:ah=0
*_u16(a,uint32(b+48+F<<1))=uint16(ah)
ai= *_i32(a,uint32(l0)+48)
G=Fn35250(m,ai,b+48)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if G==0{goto p
}
x=G
q:if x!=25886724{goto r
}
V=0
s:f=V
a:m.G0=b+464
return f
h:B=Y
goto i
j: *_i32(a,uint32(l2))=5
f=i
goto a
k:g=Z
goto l
m:if j&1!=0{goto t
}
e= *_i32(a,uint32(C))
if e!=0{goto u
}
t: *_i32(a,uint32(l2))=1
goto d
u:if g<=0{k=e
goto c
}
if D<g{k=e
goto c
}
ab= *_i32(a,uint32(l1)+16)
if j&2!=0{goto v
}
p=ab
w:if p==e{k=e
goto c
}
Fn35776(m,e,p,g)
a=m.M
ac= *_i32(a,uint32(C))
k=ac
c:ad=Fn35780(m,k,D,g,l2)
a=m.M
goto d
v:p=l1+6
goto w
n:F=ag
goto o
e:f=v
goto a
x: *_i32(a,uint32(l2))=7
goto e
b:return 0
p:y=0
*_i64(a,uint32(b)+16)=y
*_i32(a,uint32(b)+12)=25887008
*_i64(a,uint32(b)+24)=y
*_i64(a,uint32(b)+32)=y
H=0
*_i32(a,uint32(b)+40)=H
c=b+16
ak= *_i32(a,uint32(l2))
if H<ak{goto y
}
am= *_i32(a,uint32(l0)+40)
I=int32(*_u16(a,uint32(l1)+4))
if uint32(I)<=31{goto z
}
ao=int32(*(*uint8)(unsafe.Add(a,_consts[196])))
*_u8(a,uint32(b)+324)=uint8(ao)
ap= *(*int32)(unsafe.Add(a,_consts[197]))
*_i32(a,uint32(b)+320)=ap
aq= *_i32(a,uint32(l1)+8)
J=base.I32_extend16_s(I)
if J<0{goto A
}
h=J>>5
B:if uint32(h-124)<=4294967165{goto C
}
q=0
r=b+320|5
K=124
as=m.G0
l=as-16
m.G0=l
if r==0{Q=q
goto D
}
at= *_i32(a,uint32(l1)+8)
s=int32(*_i16(a,uint32(l1)+4))
if s<0{goto E
}
n=s>>5
F:if q<n{goto G
}
t=n
H:L=n-t
if h<L{goto I
}
N=L
J:O=0
if O<=h{goto K
}
o=O
L:if o<=K{goto M
}
N: *_i32(a,uint32(l)+12)=0
av=Fn35781(m,r,K,o,l+12)
a=m.M
Q=av
D:m.G0=l+16
aw=0
*_u8(a,uint32(Q+b+325))=uint8(aw)
f:z=0
*_i64(a,uint32(c))=z
*_i64(a,uint32(c)+8)=z
*_i64(a,uint32(c)+16)=z
R=0
*_i32(a,uint32(c)+24)=R
*_i32(a,uint32(b)+460)=R
Fn35664(m,am,b+320,b+12,b+460)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
S= *_i32(a,uint32(b)+460)
if S<=0{goto O
}
P:T= *_i32(a,uint32(l0)+48)
ay= *_i32(a,uint32(b)+16)
if ay!=25887386{u=T
goto g
}
*_i32(a,uint32(b)+16)=0
u=T
g:az= *_i32(a,uint32(b)+20)
if az==25887386{goto Q
}
R:aA= *_i32(a,uint32(b)+24)
if aA==25887386{goto S
}
T:aB= *_i32(a,uint32(b)+28)
if aB==25887386{goto U
}
V:aC= *_i32(a,uint32(b)+32)
if aC==25887386{goto W
}
X:aD= *_i32(a,uint32(b)+36)
if aD==25887386{goto Y
}
Z:aE= *_i32(a,uint32(b)+40)
if aE==25887386{goto aa
}
ab:v=0
aF= *_i32(a,uint32(l2))
if v<aF{goto e
}
aG=Fn34203(m,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
aM= *_i64(a,uint32(b)+16)
aN= *_i64(a,uint32(b+24))
aO= *_i64(a,uint32(b+32))
aP=int64(*_u32(a,uint32(b+40)))
if aM|aN|(aO|aP)==0{goto ac
}
d=Fn34278(m,32)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
if d==0{goto x
}
U=0
*_u8(a,uint32(d)+28)=uint8(U)
aQ= *_i64(a,uint32(c))
*_i64(a,uint32(d))=aQ
aR= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d)+8)=aR
aS= *_i64(a,uint32(c)+16)
*_i64(a,uint32(d)+16)=aS
aJ= *_i32(a,uint32(c)+24)
*_i32(a,uint32(d)+24)=aJ
*_u8(a,uint32(d)+29)=uint8(U)
w=d
ad:Fn35252(m,u,aG,w,l2)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
aL= *_i32(a,uint32(l2))
if 0<aL{f=v
goto a
}
x=w
goto q
y:al= *_i32(a,uint32(l0)+48)
u=al
goto g
z:an=0
*_u8(a,uint32(b)+320)=uint8(an)
goto f
A:h=aq
goto B
C: *_i32(a,uint32(l2))=5
ar=0
*_u8(a,uint32(b)+320)=uint8(ar)
goto f
E:n=at
goto F
G:t=q
goto H
I:N=h
goto J
K:o=N
goto L
M:au= *_i32(a,uint32(l1)+16)
if s&2!=0{goto ae
}
P=au
af:Fn35272(m,t<<1+P,r,o)
a=m.M
goto N
ae:P=l1+6
goto af
O: *_i32(a,uint32(l2))=S
goto P
Q: *_i32(a,uint32(b)+20)=0
goto R
S: *_i32(a,uint32(b)+24)=0
goto T
U: *_i32(a,uint32(b)+28)=0
goto V
W: *_i32(a,uint32(b)+32)=0
goto X
Y: *_i32(a,uint32(b)+36)=0
goto Z
aa: *_i32(a,uint32(b)+40)=0
goto ab
ac:w=25886724
goto ad
r:V=x
goto s
}
func Fn33913(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aT,e,d,aU,Q,R,i,aV,u,v,aW,w,S,f,T,U int32
var V,h,c,aX,b,aY,p,W,q,aZ,a0,X,a1,a2,a3,r int32
var a4,Y,Z,aa,ab,ac,a5,ad,x,y,k,z,A,l,ae,g int32
var af,n,a6,a7,a8,a9,ba,B,bb,bc,ag,bd,be,bf,s,bg int32
var ah,ai,aj,ak,al,bh,am,C,D,o,E,F,j,an,G,H int32
var bi,bj,ao,I,J,ap,bk,aq,ar,t,bl,bm,bn,bo,as,bp int32
var bq,at,br,au,bs,bt,av,bu,bv,aw,bw,ax,bx,by,ay,bz int32
var az,bA,aA,bB,bC,aB,bD,aC,bE,aD,bF,bG,aE,bH,aF,bI int32
var aG,bJ,bK,aH,bL,aI,bM,K,bN,bO,aJ,aK,bP,bQ,aL,bR int32
var aM,bS,bT,aN,aO,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4 int32
var b5,b6,b7,aP,aQ,b8,aR,aS int32
var L,N,O,P int64
aT=m.G0
e=aT-32
m.G0=e
*_i32(a,uint32(l2)+24)= -1
L= -1
*_i64(a,uint32(l2)+16)=L
*_i64(a,uint32(l2)+8)=L
*_i64(a,uint32(l2))=L
d=e+4
*_i32(a,uint32(d)+24)=0
N=0
*_i64(a,uint32(d)+16)=N
*_i64(a,uint32(d)+8)=N
*_i64(a,uint32(d))=N
aU= *_i32(a,uint32(l0)+8)
Q=int32(*_i16(a,uint32(l0)+4))
if Q<0{goto q
}
R=Q>>5
r:if R<=0{goto k
}
i=0
s:aV= *_i32(a,uint32(l0)+8)
u=int32(*_i16(a,uint32(l0)+4))
if u<0{goto t
}
v=u>>5
u:if uint32(v)<=uint32(i){h=65535
goto a
}
aW= *_i32(a,uint32(l0)+16)
if u&2!=0{goto v
}
w=aW
w:S=w+i<<1
f=int32(*_u16(a,uint32(S)))
if f&63488!=55296{h=f
goto a
}
if f&1024==0{goto x
}
if i<=0{h=f
goto a
}
V=int32(*_u16(a,uint32(S-2)))
if V&64512!=55296{h=f
goto a
}
h=f+V<<10-56613888
a:c=h
y: *_i32(a,uint32(d)+24)=0
O=0
*_i64(a,uint32(d)+16)=O
*_i64(a,uint32(d)+8)=O
*_i64(a,uint32(d))=O
aX=m.G0
b=aX-96
m.G0=b
aY= *_i32(a,uint32(l3))
if 0<aY{goto l
}
p=0
*_u8(a,uint32(b)+12)=uint8(p)
W=20
*_i32(a,uint32(b)+8)=W
q=b+16
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(b))=p
if b==p{goto z
}
aZ= *_i32(a,uint32(b))
if 0<aZ{A=p
goto c
}
if q!=0{goto A
}
*_i32(a,uint32(b))=1
l=0
d:ae= *_i32(a,uint32(b))
if ae==15{goto B
}
G=l
H=ae
C:if 0<H{t=H
goto e
}
if G<=0{goto f
}
bi= *_i32(a,uint32(b)+4)
bj= *_i32(a,uint32(l3))
ao=G
I=bi
D:if 0<bj{goto f
}
J= *_i32(a,uint32(I))
if uint32(J)<224{goto E
}
t=1
e: *_i32(a,uint32(l3))=t
f:bl=int32(*_u8(a,uint32(b)+12))
if bl==0{goto l
}
bm= *_i32(a,uint32(b)+4)
Fn34280(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto g
}
l:m.G0=b+96
bo= *_i32(a,uint32(l3))
if 0<bo{goto m
}
as=0
bp= *_i32(a,uint32(l3))
if bp<=as{goto F
}
at=as
G:if at!=0{goto H
}
I:ax=0
bx= *_i32(a,uint32(l3))
if bx<=ax{goto J
}
ay=ax
K:if ay!=0{goto L
}
M:aA=0
bB= *_i32(a,uint32(l3))
if bB<=aA{goto N
}
aB=aA
O:if aB!=0{goto P
}
Q:aD=0
bF= *_i32(a,uint32(l3))
if bF<=aD{goto R
}
aE=aD
S:if aE!=0{goto T
}
U:aG=0
bJ= *_i32(a,uint32(l3))
if bJ<=aG{goto V
}
aH=aG
W:if aH!=0{goto X
}
Y:K=0
bN= *_i32(a,uint32(l3))
if bN<=K{goto Z
}
aJ=K
aa:if aJ==0{goto ab
}
ac: *_i32(a,uint32(d)+24)= -1
P= -1
*_i64(a,uint32(d)+16)=P
*_i64(a,uint32(d)+8)=P
*_i64(a,uint32(d))=P
m:bR= *_i32(a,uint32(l3))
if 0<bR{goto k
}
if base.B2i32(l1==213)==0{goto ad
}
ae:bU= *_i32(a,uint32(l2))
bV= *_i32(a,uint32(d))
*_i32(a,uint32(l2))=bU&bV
bW= *_i32(a,uint32(l2)+4)
bX= *_i32(a,uint32(d)+4)
*_i32(a,uint32(l2)+4)=bW&bX
bY= *_i32(a,uint32(l2)+8)
bZ= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l2)+8)=bY&bZ
b0= *_i32(a,uint32(l2)+12)
b1= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l2)+12)=b0&b1
b2= *_i32(a,uint32(l2)+16)
b3= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l2)+16)=b2&b3
b4= *_i32(a,uint32(l2)+20)
b5= *_i32(a,uint32(d)+20)
*_i32(a,uint32(l2)+20)=b4&b5
b6= *_i32(a,uint32(l2)+24)
b7= *_i32(a,uint32(d)+24)
*_i32(a,uint32(l2)+24)=b6&b7
af:if uint32(c)<65536{goto ag
}
aP=2
ah:aQ=aP+i
b8= *_i32(a,uint32(l0)+8)
aR=int32(*_i16(a,uint32(l0)+4))
if aR<0{goto ai
}
aS=aR>>5
aj:if aQ<aS{i=aQ
goto s
}
k:m.G0=e+32
return
q:R=aU
goto r
t:v=aV
goto u
v:w=l0+6
goto w
x:T=i+1
if T==v{h=f
goto a
}
U=int32(*_u16(a,uint32(w+T<<1)))
if U&64512!=56320{h=f
goto a
}
c=f<<10+U-56613888
goto y
z:l=0
goto d
c:l=A
goto d
A:if uint32(c)<=55295{goto ak
}
if uint32(c)<=65535{goto al
}
if 1114111<uint32(c){r=6052
goto h
}
a2=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[198])))
a3=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+a2<<1)+uint32(_consts[199])))
r=c&31+a3<<2
h:a4=int32(*_u16(a,uint32(r<<1)+uint32(_consts[199])))
Y= *_i32(a,uint32(a4<<2)+uint32(_consts[200]))
Z=1023
aa=Y&Z
ab=Y&4095
if uint32(ab)<=uint32(Z){goto am
}
ac=aa<<1
if 3072<=uint32(ab){goto an
}
ad=ac+26080496
ao:x=ad
y=q
k=1
ap:z=int32(*_i16(a,uint32(x)))
if k-1<W{goto aq
}
if 0<=z{goto n
}
*_i32(a,uint32(b))=15
A=k
goto c
ak:a0=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[199])))
r=c&31+a0<<2
goto h
al:if uint32(c)<56320{goto ar
}
X=0
as:a1=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+X)+uint32(_consts[199])))
r=c&31+a1<<2
goto h
ar:X=640
goto as
am: *_i32(a,uint32(q))=aa
l=1
goto d
an:a5=int32(*_u16(a,uint32(ac)+uint32(_consts[201])))
ad=a5<<1+26080496
goto ao
n:x=x+2
y=y+4
k=k+1
goto ap
aq: *_i32(a,uint32(y))=z&32767
if z<0{A=k
goto c
}
goto n
B:g=l
at:af=7
if g<=0{t=af
goto e
}
n=Fn34278(m,g<<2)
a=m.M
a6=m.ExcPending
if a6!=0{goto g
}
if n==0{t=af
goto e
}
a7=int32(*_u8(a,uint32(b)+12))
if a7!=0{goto au
}
av:ba=1
*_u8(a,uint32(b)+12)=uint8(ba)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=n
B=0
*_i32(a,uint32(b))=B
if b==B{goto aw
}
bb= *_i32(a,uint32(b))
if 0<bb{F=B
goto i
}
if 0<=g{goto ax
}
ay: *_i32(a,uint32(b))=1
j=0
b:an= *_i32(a,uint32(b))
if an==15{g=j
goto at
}
G=j
H=an
goto C
g:return
au:a8= *_i32(a,uint32(b)+4)
Fn34280(m,a8)
a=m.M
a9=m.ExcPending
if a9!=0{goto g
}
goto av
aw:j=0
goto b
i:j=F
goto b
o:if uint32(c)<=55295{goto az
}
if uint32(c)<=65535{goto aA
}
if 1114111<uint32(c){s=6052
goto j
}
be=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[198])))
bf=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+be<<1)+uint32(_consts[199])))
s=c&31+bf<<2
j:bg=int32(*_u16(a,uint32(s<<1)+uint32(_consts[199])))
ah= *_i32(a,uint32(bg<<2)+uint32(_consts[200]))
ai=1023
aj=ah&ai
ak=ah&4095
if uint32(ak)<=uint32(ai){goto aB
}
al=aj<<1
if 3072<=uint32(ak){goto aC
}
am=al+26080496
aD:C=am
D=n
o=1
aE:E=int32(*_i16(a,uint32(C)))
if o-1<g{goto aF
}
if 0<=E{goto p
}
*_i32(a,uint32(b))=15
F=o
goto i
ax:if n!=0{goto o
}
if g==0{goto o
}
goto ay
az:bc=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[199])))
s=c&31+bc<<2
goto j
aA:if uint32(c)<56320{goto aG
}
ag=0
aH:bd=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+ag)+uint32(_consts[199])))
s=c&31+bd<<2
goto j
aG:ag=640
goto aH
aB:if g!=0{*_i32(a,uint32(n))=aj
j=1
goto b
}
*_i32(a,uint32(b))=15
j=1
goto b
aC:bh=int32(*_u16(a,uint32(al)+uint32(_consts[201])))
am=bh<<1+26080496
goto aD
p:C=C+2
D=D+4
o=o+1
goto aE
aF: *_i32(a,uint32(D))=E&32767
if E<0{F=o
goto i
}
goto p
E:ap=d+int32(uint32(J)>>3)&536870908
bk= *_i32(a,uint32(ap))
aq=1
*_i32(a,uint32(ap))=int32(int64(bk)|int64(aq<<(uint(J)%32)))
ar=ao-aq
if ar==0{goto f
}
ao=ar
I=I+4
goto D
F:bq= *_i32(a,uint32(e+4))
at=int32(uint32(bq)>>17)&1
goto G
H:br= *_i32(a,uint32(l3))
if br<=0{goto aI
}
aJ:bt= *_i32(a,uint32(l3))
if bt<=0{goto aK
}
aL:bv= *_i32(a,uint32(l3))
if bv<=0{goto aM
}
aN:goto I
aI:au=e+24
bs= *_i32(a,uint32(au))
*_i32(a,uint32(au))=bs|4096
goto aJ
aK:av=e+16
bu= *_i32(a,uint32(av))
*_i32(a,uint32(av))=bu|512
goto aL
aM:aw=e+16
bw= *_i32(a,uint32(aw))
*_i32(a,uint32(aw))=bw|8388608
goto aN
J:by= *_i32(a,uint32(e+4))
ay=int32(uint32(by)>>20)&1
goto K
L:bz= *_i32(a,uint32(l3))
if bz<=0{goto aO
}
aP:goto M
aO:az=e+16
bA= *_i32(a,uint32(az))
*_i32(a,uint32(az))=bA|512
goto aP
N:bC= *_i32(a,uint32(e+4))
aB=int32(uint32(bC)>>22)&1
goto O
P:bD= *_i32(a,uint32(l3))
if bD<=0{goto aQ
}
aR:goto Q
aQ:aC=e+16
bE= *_i32(a,uint32(aC))
*_i32(a,uint32(aC))=bE|512
goto aR
R:bG= *_i32(a,uint32(e+4))
aE=int32(uint32(bG)>>18)&1
goto S
T:bH= *_i32(a,uint32(l3))
if bH<=0{goto aS
}
aT:goto U
aS:aF=e+16
bI= *_i32(a,uint32(aF))
*_i32(a,uint32(aF))=bI|8388608
goto aT
V:bK= *_i32(a,uint32(e+4))
aH=int32(uint32(bK)>>5)&1
goto W
X:bL= *_i32(a,uint32(l3))
if bL<=0{goto aU
}
aV:goto Y
aU:aI=e+24
bM= *_i32(a,uint32(aI))
*_i32(a,uint32(aI))=bM|4096
goto aV
Z:bO= *_i32(a,uint32(e+4))
aJ=int32(uint32(bO)>>(uint(K)%32))&1
goto aa
ab:aK=0
bP= *_i32(a,uint32(l3))
if bP<=aK{goto aW
}
aL=aK
aX:if aL==0{goto m
}
goto ac
aW:bQ= *_i32(a,uint32(e+4))
aL=int32(uint32(bQ)>>1)&1
goto aX
ad:aM=0
bS= *_i32(a,uint32(l3))
if bS<=aM{goto aY
}
aN=aM
aZ:aO=aN
a0:if aO!=0{goto af
}
goto ae
aY:if!(224<=uint32(l1)){bT= *_i32(a,uint32(d+int32(uint32(l1)>>3)&536870908))
aN=int32(uint32(bT)>>(uint(l1)%32))&1
goto aZ
}
*_i32(a,uint32(l3))=1
aO=0
goto a0
ag:aP=1
goto ah
ai:aS=b8
goto aj
}
func Fn34969(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var O,h,b,i,w,x,s,P,d,j,Q,R,S,T,y,U int32
var z,V,A,W,t,e,k,X,Y,Z,aa,B,ab,C,ac,l int32
var ad,ae,af,u,v,D,c,E,F,n,ag,ah,ai,o,p,aj int32
var ak,f,q,al,am,an,ao,G,ap,H,aq,I,ar,g,r,as int32
var at,au,av,J,aw,K,ax,L,ay,az,N int32
_=ay
O=m.G0
h=O-16
m.G0=h
if 6<=l2{goto e
}
c=l1
E=l2
f:F=int32(*_u16(a,uint32(c)+2))
n=F&32767
if uint32(n)<16384{o=n
p=c+4
goto b
}
if n!=32767{goto g
}
ah=int32(*_u16(a,uint32(c)+6))
ai=int32(*_u16(a,uint32(c)+4))
o=ah|ai<<16
p=c+8
b:aj=int32(*_u16(a,uint32(c)))
ak= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+96)
q= *_i32(a,uint32(f)+4)
if-1<=q{goto h
}
i:am=Fn35902(m,f,q+1,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{goto j
}
ao= *_i32(a,uint32(f)+4)
G=ao
k:ap= *_i32(a,uint32(f)+16)
H=1
*_i32(a,uint32(ap+G<<2))=(p-ak)>>(uint(H)%32)
aq= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=aq+H
j:I=int32(*_i16(a,uint32(l0)+28))
ar= *_i32(a,uint32(l0)+32)
g= *_i32(a,uint32(l0)+96)
r= *_i32(a,uint32(g)+4)
if-1<=r{goto l
}
m:at=Fn35902(m,g,r+1,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto n
}
av= *_i32(a,uint32(g)+4)
J=av
o:aw= *_i32(a,uint32(g)+16)
if I<0{goto p
}
K=I>>5
q: *_i32(a,uint32(aw+J<<2))=E<<16-65536|K
ax= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=ax+1
n: *_u16(a,uint32(h)+14)=uint16(aj)
L=0
ay=Fn35502(m,l0+24,h+14,L,1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if base.I32_extend16_s(F)<0{goto r
}
N=p+o<<1
s:m.G0=h+16
return N
e:b=l1
i=l2
t:w=b+4
x=int32(*_u16(a,uint32(b)+2))
if uint32(x)<64512{s=w
goto c
}
if x==65535{s=b+8
goto c
}
s=b+6
c:P= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+96)
j= *_i32(a,uint32(d)+4)
if-1<=j{goto u
}
v:R=Fn35902(m,d,j+1,l3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto w
}
T= *_i32(a,uint32(d)+4)
y=T
x:U= *_i32(a,uint32(d)+16)
z=1
*_i32(a,uint32(U+y<<2))=(s-P)>>(uint(z)%32)
V= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=V+z
w:A=int32(*_i16(a,uint32(l0)+28))
W= *_i32(a,uint32(l0)+32)
t=int32(uint32(i)>>1)
e= *_i32(a,uint32(l0)+96)
k= *_i32(a,uint32(e)+4)
if-1<=k{goto y
}
z:Y=Fn35902(m,e,k+1,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto A
}
aa= *_i32(a,uint32(e)+4)
B=aa
B:ab= *_i32(a,uint32(e)+16)
if A<0{goto C
}
C=A>>5
D: *_i32(a,uint32(ab+B<<2))=(i-t)<<16|C
ac= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=ac+1
A:l=int32(*_u16(a,uint32(b)+2))
if uint32(l)<64512{u=l
v=w
goto d
}
if l==65535{goto E
}
af=int32(*_u16(a,uint32(b)+4))
u=af|l<<16+67108864
v=b+6
d:D=v+u<<1
if 11<uint32(i){b=D
i=t
goto t
}
c=D
E=t
goto f
u:Q= *_i32(a,uint32(d)+8)
if j<Q{y=j
goto x
}
goto v
a:return 0
y:X= *_i32(a,uint32(e)+8)
if k<X{B=k
goto B
}
goto z
C:C=W
goto D
E:ad=int32(*_u16(a,uint32(b)+6))
ae=int32(*_u16(a,uint32(b)+4))
u=ad|ae<<16
v=b+8
goto d
g:ag=int32(*_u16(a,uint32(c)+4))
o=ag|n<<16-1073741824
p=c+6
goto b
h:al= *_i32(a,uint32(f)+8)
if q<al{G=q
goto k
}
goto i
l:as= *_i32(a,uint32(g)+8)
if r<as{J=r
goto o
}
goto m
p:K=ar
goto q
r: *_i32(a,uint32(l0)+92)=o
*_i32(a,uint32(l0)+4)=0
N=L
goto s
}
func Fn35969(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,c,V,W,X,Y,z,Z,aa,d,ab,j,ac,ad,e,ae int32
var r,f,s,A,af,ag,B,C,k,D,E,F,ah,ai,aj,G int32
var ak,al,H,I,am,an,g,ao,l,ap,aq,h,ar,t,i,u int32
var J,as,at,K,L,n,N,O,P,au,av,Q,aw,ax,o,ay int32
var v,az,aA,p,R,w,b,S,aB,T,aC,aD,aE,aF,aG,x int32
var U,y,aH,aI,aJ int32
var aK int64
_,_,_=ac,ap,az
q=0
c= *_i32(a,uint32(l1)+48)
V= *_i32(a,uint32(c))
W= *_i32(a,uint32(l1)+44)
X=Fn36071(m,V,W,q)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto e
}
al= *_i32(a,uint32(l1)+60)
if al==0{goto f
}
g:I=1
*_i32(a,uint32(l1)+4)=I
am= *_i32(a,uint32(c))
an=m.G0
g=an-16
m.G0=g
ao= *_i32(a,uint32(l0))
l= *_i32(a,uint32(ao)+40)
ap=Fn36101(m,am,I,g+12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h= *_i32(a,uint32(l))
if 0<h{goto h
}
i: *_i32(a,uint32(l))=h+1
O=h
j:P=l+O<<3
au=12801
*_u16(a,uint32(P+8))=uint16(au)
av= *_i32(a,uint32(g)+12)
*_i32(a,uint32(P+4))=av
c:Q=16
m.G0=g+Q
aw= *_i32(a,uint32(c))
ax=m.G0
o=ax-Q
m.G0=o
ay= *_i32(a,uint32(l0))
v= *_i32(a,uint32(ay)+40)
az=Fn36101(m,aw,1,o+12)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
p= *_i32(a,uint32(v))
if p<=0{goto b
}
R=0
w= *_i32(a,uint32(o)+12)
if p!=1{goto k
}
U=R
l:y=v+4+U<<3
aH= *_i32(a,uint32(y))
if aH!=w{goto b
}
aI=int32(*_u16(a,uint32(y)+4))
aJ=aI&53245
*_u16(a,uint32(y)+4)=uint16(aJ)
b:m.G0=o+16
return 0
a:return 0
e:z= *(*int32)(unsafe.Add(a,_consts[37]))
if base.B2i32(z!=53)&base.B2i32(z!=6)==0{goto m
}
*_i32(a,uint32(l0)+4)= -1
Fn35971(m,l0,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
G=0
Fn35970(m,l0,c,G,G)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return-1
m: *_i32(a,uint32(l1)+4)=4
Z= *_i32(a,uint32(c))
aa=m.G0
d=aa-16
m.G0=d
ab= *_i32(a,uint32(l0))
j= *_i32(a,uint32(ab)+40)
ac=Fn36101(m,Z,1,d+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
e= *_i32(a,uint32(j))
if 0<e{goto n
}
o: *_i32(a,uint32(j))=e+1
E=e
p:F=j+E<<3
ah=12290
*_u16(a,uint32(F+8))=uint16(ah)
ai= *_i32(a,uint32(d)+12)
*_i32(a,uint32(F+4))=ai
d:m.G0=d+16
*_i32(a,uint32(l0)+4)=51
return-2
n:ae= *_i32(a,uint32(d)+12)
r= -1
f=j+8
s=q
q:A= *_i32(a,uint32(f-4))
if ae==A{goto r
}
B= -1
if A!=B{goto s
}
C=s
t:if r== -1{goto u
}
k=r
v:D=s+1
if e!=D{r=k
f=f+8
s=D
goto q
}
if k!= -1{E=k
goto p
}
if 1023<e{goto d
}
goto o
r:af=int32(*_u16(a,uint32(f)))
ag=af|12290
*_u16(a,uint32(f))=uint16(ag)
goto d
s:C=B
goto t
u:k=C
goto v
f:H= *_i32(a,uint32(l1)+44)
aK= *_i64(a,uint32(H)+20)
*_i64(a,uint32(H)+24)=aK
goto g
h:ar= *_i32(a,uint32(g)+12)
t= -1
i=l+8
u=q
w:J= *_i32(a,uint32(i-4))
if ar==J{goto x
}
K= -1
if J!=K{goto y
}
L=u
z:if t== -1{goto A
}
n=t
B:N=u+1
if h!=N{t=n
i=i+8
u=N
goto w
}
if n!= -1{O=n
goto j
}
if 1023<h{goto c
}
goto i
x:as=int32(*_u16(a,uint32(i)))
at=as|12801
*_u16(a,uint32(i))=uint16(at)
goto c
y:L=K
goto z
A:n=L
goto B
k:b=v+16
S=R
C:aB= *_i32(a,uint32(b-12))
if w==aB{goto D
}
E:aE= *_i32(a,uint32(b-4))
if w==aE{goto F
}
G:x=S+2
if p&2147483646!=x{b=b+16
S=x
goto C
}
if p&1==0{goto b
}
U=x
goto l
D:T=b-8
aC=int32(*_u16(a,uint32(T)))
aD=aC&53245
*_u16(a,uint32(T))=uint16(aD)
goto E
F:aF=int32(*_u16(a,uint32(b)))
aG=aF&53245
*_u16(a,uint32(b))=uint16(aG)
goto G
}
func Fn36064(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,T,b,s,U,V,e,E,W,F,t,p,u,v,X,Y int32
var Z,aa,ab,ac,i,G,ad,H,I,J,j,f,w,x,ae,g int32
var af,K,L,ag,c,ah,ai,aj,N,O,d,k,l,q,h,y int32
var ak,P,al,am,an,ao,z,ap,aq,ar,as,Q,n,R,r,A int32
var S,B,at,au,av,aw,C,ax,ay,az,aA,aB,aC,aD,D int32
var aE,aF,aG int64
_=ae
o=0
T=m.G0
b=T-16
m.G0=b
s= *_i32(a,uint32(l1)+8)
U=Fn36056(m,l0,b+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U== -1{goto i
}
e= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+24)=e
E= *_i32(a,uint32(l0)+28)
if uint32(e)<uint32(E){goto j
}
F= -1
k: *_i32(a,uint32(l0)+8)=F
t= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=t
p=e+t
if t==0{j=e
f=o
w=o
x=E
goto h
}
u=o
v=o
l:X=Fn36056(m,l0,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto m
}
ab= *_i32(a,uint32(b)+4)
ac= *_i32(a,uint32(b))
i=ab+ac
*_i32(a,uint32(l0)+24)=i
G= *_i32(a,uint32(l0)+28)
if uint32(i)<uint32(G){goto n
}
H= -1
o: *_i32(a,uint32(l0)+8)=H
I=u+s
J=v+1
if uint32(i)<uint32(p){u=I
v=J
goto l
}
j=i
f=I
w=J
x=G
h: *_i32(a,uint32(l0)+24)=e
ae=base.B2i32(j!=p)
if j!=p{goto p
}
g=w
q:if uint32(e)<uint32(x){goto r
}
K= -1
s: *_i32(a,uint32(l1)+8)=g
*_i32(a,uint32(l0)+8)=K
if g==0{goto t
}
ag= *_i32(a,uint32(l0)+40)
c=Fn36085(m,f+s,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l1)+16)=c
if c==0{goto d
}
ai= *_i32(a,uint32(l1))
switch ai{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
default:d=c
k=f
}
c:l=d-4
q=0
h=k
y=d
y:ak= *_i32(a,uint32(l1)+4)
P=Fn36060(m,l0,b,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if P!= -1{goto z
}
A:Q= *_i32(a,uint32(l1))
if Q==3{goto e
}
if q==0{goto e
}
r=l
A=q
S=Q
B:B=A-1
switch S{case 0:goto C
case 1:goto D
case 2:goto E
default:}
F:if A<=1{goto e
}
aA= *_i32(a,uint32(l1))
r=r-4
A=B
S=aA
goto B
f:m.G0=b+16
return D
d:D= -1
goto f
a:return 0
i: *_i32(a,uint32(l1)+8)=0
goto d
j:W=int32(*_u8(a,uint32(e)))
F=W
goto k
m:Z= *_i32(a,uint32(l0)+28)
aa= *_i32(a,uint32(l0)+24)
j=aa
f=u
w=v
x=Z
goto h
n:ad=int32(*_u8(a,uint32(i)))
H=ad
goto o
p:g=0
goto q
r:af=int32(*_u8(a,uint32(e)))
K=af
goto s
t:if j!=p{goto G
}
L=0
H:D=L
goto f
G:L= -1
goto H
x:aj= *_i32(a,uint32(l1)+12)
N=c+aj
O=0
*_i32(a,uint32(N+f)+4)=O
d=N
k=O
goto c
w: *_i32(a,uint32(c+g<<2))=0
d=c
k=f
goto c
v: *_i32(a,uint32(c+g<<3)+4)=0
d=c
k=f
goto c
u: *_i32(a,uint32(c+g<<2))=0
d=c
k=f
goto c
e:aB= *_i32(a,uint32(l1)+16)
aC= *_i32(a,uint32(l0)+40)
Fn36083(m,aB,aC)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(l1)+16)=0
goto d
b:R=q+1
if g!=R{l=l+4
q=R
h=n
y=y+8
goto y
}
D=P
goto f
I:aG= *_i64(a,uint32(b))
*_i64(a,uint32(d+h))=aG
n=h+s
goto b
J: *_i32(a,uint32(l+4))=z
aF= *_i64(a,uint32(b))
*_i64(a,uint32(z))=aF
n=h
goto b
z:am= *_i32(a,uint32(l1))
switch am{case 0:goto K
case 1:goto L
case 2:case 3:goto I
default:n=h
goto b
}
ao= *_i32(a,uint32(l0)+40)
z=Fn36085(m,8,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if z!=0{goto J
}
aq= *_i32(a,uint32(b)+4)
ar= *_i32(a,uint32(l0)+40)
Fn36083(m,aq,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto A
L:aE= *_i64(a,uint32(b))
*_i64(a,uint32(y))=aE
n=h
goto b
K:an= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l+4))=an
n=h
goto b
g:ax= *_i32(a,uint32(C))
ay= *_i32(a,uint32(l0)+40)
Fn36083(m,ax,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto F
E:at= *_i32(a,uint32(r))
au= *_i32(a,uint32(at)+4)
av= *_i32(a,uint32(l0)+40)
Fn36083(m,au,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
C=d+B<<2
goto g
D:C=d+B<<3+4
goto g
C:C=r
goto g
}
func Fn36975(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,V,d,e,W,f,g,X,h,i,Y,j,k,Z,l int32
var n,aa,o,p,ab,q,r,ac,s,t,ad,u,v,ae,w,x int32
var af,y,z,ag,A,B,ah,C,D,ai,E,F,aj,G,H,ak int32
var I,J,al,am,K,L,an,N,O,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,P,Q int32
var R,S,T,U int32
var aJ,aK,aL,aM,aN int64
b=40
c=l1+b
V= *_i32(a,uint32(c))
d=4
e=l1+d
W= *_i32(a,uint32(e))
f=44
g=l1+f
X= *_i32(a,uint32(g))
h=8
i=l1+h
Y= *_i32(a,uint32(i))
j=48
k=l1+j
Z= *_i32(a,uint32(k))
l=12
n=l1+l
aa= *_i32(a,uint32(n))
o=52
p=l1+o
ab= *_i32(a,uint32(p))
q=16
r=l1+q
ac= *_i32(a,uint32(r))
s=56
t=l1+s
ad= *_i32(a,uint32(t))
u=20
v=l1+u
ae= *_i32(a,uint32(v))
w=60
x=l1+w
af= *_i32(a,uint32(x))
y=24
z=l1+y
ag= *_i32(a,uint32(z))
A= -64
B=l1-A
ah= *_i32(a,uint32(B))
C=28
D=l1+C
ai= *_i32(a,uint32(D))
E=68
F=l1+E
aj= *_i32(a,uint32(F))
G=32
H=l1+G
ak= *_i32(a,uint32(H))
I=72
J=l1+I
al= *_i32(a,uint32(J))
am= *_i32(a,uint32(l1))
K=36
L=l1+K
an= *_i32(a,uint32(L))
N=76
O=l1+N
ao= *_i32(a,uint32(O))
*_i32(a,uint32(l0+K))=an+ao
*_i32(a,uint32(l0+G))=ak+al
*_i32(a,uint32(l0+C))=ai+aj
*_i32(a,uint32(l0+y))=ag+ah
*_i32(a,uint32(l0+u))=ae+af
*_i32(a,uint32(l0+q))=ac+ad
*_i32(a,uint32(l0+l))=aa+ab
*_i32(a,uint32(l0+h))=Y+Z
*_i32(a,uint32(l0+d))=W+X
*_i32(a,uint32(l0))=V+am
ap= *_i32(a,uint32(c))
aq= *_i32(a,uint32(e))
ar= *_i32(a,uint32(g))
as= *_i32(a,uint32(i))
at= *_i32(a,uint32(k))
au= *_i32(a,uint32(n))
av= *_i32(a,uint32(p))
aw= *_i32(a,uint32(r))
ax= *_i32(a,uint32(t))
ay= *_i32(a,uint32(v))
az= *_i32(a,uint32(x))
aA= *_i32(a,uint32(z))
aB= *_i32(a,uint32(B))
aC= *_i32(a,uint32(D))
aD= *_i32(a,uint32(F))
aE= *_i32(a,uint32(H))
aF= *_i32(a,uint32(J))
aG= *_i32(a,uint32(l1))
aH= *_i32(a,uint32(O))
aI= *_i32(a,uint32(L))
*_i32(a,uint32(l0+N))=aH-aI
*_i32(a,uint32(l0+I))=aF-aE
*_i32(a,uint32(l0+E))=aD-aC
*_i32(a,uint32(l0-A))=aB-aA
*_i32(a,uint32(l0+w))=az-ay
*_i32(a,uint32(l0+s))=ax-aw
*_i32(a,uint32(l0+o))=av-au
*_i32(a,uint32(l0+j))=at-as
*_i32(a,uint32(l0+f))=ar-aq
*_i32(a,uint32(l0+b))=ap-aG
P=80
aJ= *_i64(a,uint32(l1+P))
*_i64(a,uint32(l0+P))=aJ
Q=88
aK= *_i64(a,uint32(l1+Q))
*_i64(a,uint32(l0+Q))=aK
R=96
aL= *_i64(a,uint32(l1+R))
*_i64(a,uint32(l0+R))=aL
S=104
aM= *_i64(a,uint32(l1+S))
*_i64(a,uint32(l0+S))=aM
T=112
aN= *_i64(a,uint32(l1+T))
*_i64(a,uint32(l0+T))=aN
U=120
Fn36970(m,l0+U,l1+U,26719104)
a=m.M
return
}
func Fn37470(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32)int64{a:=m.M
var y,r,as,bV,at,bW,bX,au,av,aw,I,ax,ay,J,bY,az int64
var bZ,aA,b0,aB,b1,aC,aD,T,aE,U,aF,b2,aG,b3,b4,V int64
var e int64
var b5,g,b6,z,aH,b7,b8,aI,b9,ca,cb,A,aJ,cc,cd,aK int32
var ce,cf,W,X,cg,ch,aL,h,s,k,K,ci,cj,Y,aM,aN int32
var aO,ck,Z,cl,aa,aP,aQ,cm,cn,ab,aR,aS,aT,co,cp,aU int32
var t,w,x,ac,aV,aW,u,aX,aY,aZ,a0,a1,cq,L,B,f int32
var cr,C,cs,D,ct,E,F,cu,a2,cv,N,cw,cx,cy,cz,a3 int32
var cA,O,cB,cC,cD,cE,a4,cF,P,cG,cH,cI,cJ,a5,cK,Q int32
var cL,cM,cN,cO,a6,a7,a8,v,a9,ba,bb,bc,bd,cP,cQ,cR int32
var cS,cT,be,b,c,d,cU,bf,cV,bg,cW,bh,cX,bi,cY,bj int32
var cZ,bk,c0,bl,c1,bm,c2,bn,c3,bo,c4,bp,c5,bq,c6,br int32
var c7,bs,c8,bt,c9,bu,da,bv,db,bw,dc,bx,dd,ad,R,ae int32
var i,by,af,de,n,l,df,j,bz,dg,dh,bA,di,dj,bB,dk int32
var dl,bC,dm,dn,bD,do,dp,bE,dq,dr,bF,bG,ds,dt,bH,bI int32
var ag,o,p,S,du,dv,ah,dw,bJ,dx,ai,dy,dz,aj,dA,dB int32
var ak,dC,dD,al,dE,dF,am,dG,dH,q,an,dI,ao,bK,dJ,dK int32
var G,bL,dL,dM,bM,bN,bO,dN,bP,ap,bQ,dO,bR,aq,bS,ar int32
var dP,dQ,dR,dS,H,bT,dT,dU,bU,dV,dW int32
y=0
b5=m.G0
g=b5-112
m.G0=g
switch l4{case 0:goto p
case 1:goto q
case 2:e=y
goto a
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
default:case 14:goto w
}
b4=Fn37489(m,l0,l2,l3,l4)
a=m.M
dV=m.ExcPending
if dV!=0{goto d
}
e=b4
a:m.G0=g+112
return e
f:e= -1
goto a
g: *_i64(a,uint32(l2)+24)=V
*_i32(a,uint32(l2)+52)=0
*_i64(a,uint32(l2)+32)=V
dW= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l2)+48)=dW
*_i64(a,uint32(l2))=aA|236
e=0
goto a
v:b3= *_i64(a,uint32(l1)+32)
e=b3
goto a
u:if uint64(l3)<=15{goto x
}
if l2==0{goto f
}
b2= *_i64(a,uint32(l2))
dP= *_i32(a,uint32(l2)+8)
dQ=Fn37499(m,l0,b2,dP)
a=m.M
dR=m.ExcPending
if dR!=0{goto d
}
if 0<=dQ{goto y
}
z:H=l1+8
if l0==0{goto A
}
bT=Fn37471(m,l0)
a=m.M
if H==0{goto h
}
dT= *_i32(a,uint32(bT))
*_i32(a,uint32(H))=dT
dU= *_i32(a,uint32(bT)+4)
bU=dU
B: *_i32(a,uint32(H)+4)=bU
h:e= -1
goto a
w:aD= *_i64(a,uint32(l0)+24)
if aD<0{goto C
}
*_i32(a,uint32(g+40))= -1
*_i64(a,uint32(g+32))=81604378639
*_i64(a,uint32(g)+24)=55834574860
*_i64(a,uint32(g)+16)=42949672969
bN=16
bO=g+bN
dN=m.G0
bP=dN-bN
*_i32(a,uint32(bP)+12)=bO
ap=bO
T=int64(1)<<(uint(base.I64_extend_i32_u(int32(8)))%64)
D:bQ=ap+4
*_i32(a,uint32(bP)+12)=bQ
aE=int64(*_i32(a,uint32(ap)))
if 0<=aE{ap=bQ
T=T|int64(1)<<(uint(aE)%64)
goto D
}
*_i32(a,uint32(g))= -1
dO=m.G0
bR=dO-16
*_i32(a,uint32(bR)+12)=g
aq=g
U=int64(1)<<(uint(base.I64_extend_i32_u(int32(5)))%64)
E:bS=aq+4
*_i32(a,uint32(bR)+12)=bS
aF=int64(*_i32(a,uint32(aq)))
if 0<=aF{aq=bS
U=U|int64(1)<<(uint(aF)%64)
goto E
}
e=U|aD&(T^-1)
goto a
t:Fn38023(m,l1)
a=m.M
e=y
goto a
s:bK=l1+8
if 8<=uint64(l3){goto F
}
aC= -1
G:e=aC
goto a
r:dI= *_i32(a,uint32(l1)+4)
if dI==0{e=y
goto a
}
aA= *_i64(a,uint32(l2))
if aA&4==0{goto H
}
aB= *_i64(a,uint32(l2)+24)
b1= *_i64(a,uint32(l1)+24)
if aB==b1{V=aB
goto g
}
ao=l1+8
if ao!=0{goto I
}
J:e= -1
goto a
q:r=Fn37497(m,l0,l2,l3)
a=m.M
b6=m.ExcPending
if b6!=0{goto d
}
if r<0{goto K
}
if r==0{goto L
}
cg= *_i32(a,uint32(l1)+4)
if cg!=0{goto b
}
au= *_i64(a,uint32(l1)+40)
av= *_i64(a,uint32(l1)+32)
if uint64(au)<uint64(av){goto b
}
aw=au-av
if uint64(r)<=uint64(aw){goto b
}
ch= *_i32(a,uint32(l1)+48)
I=aw
aL=ch
M:h=l2+base.I32_wrap_i64(I)
ax=4294967295
ay=r-I
if uint64(ax)<=uint64(ay){goto N
}
J=ay
O:s=base.I32_wrap_i64(J)
k=0
if h==k{goto P
}
K=aL^ -1
if 23<=uint32(s){goto Q
}
ad=h
R=s
ae=K
R:if 8<=uint32(R){goto S
}
o=ad
p=R
S=ae
T:if p==0{q=S
goto c
}
du=int32(*_u8(a,uint32(o)))
dv= *_i32(a,uint32((du^S)&255<<2)+uint32(_consts[202]))
ah=dv^int32(uint32(S)>>8)
if p==1{q=ah
goto c
}
dw=int32(*_u8(a,uint32(o)+1))
bJ=2
dx= *_i32(a,uint32((dw^ah)&255<<(uint(bJ)%32))+uint32(_consts[202]))
ai=dx^int32(uint32(ah)>>8)
if p==bJ{q=ai
goto c
}
dy=int32(*_u8(a,uint32(o)+2))
dz= *_i32(a,uint32((dy^ai)&255<<2)+uint32(_consts[202]))
aj=dz^int32(uint32(ai)>>8)
if p==3{q=aj
goto c
}
dA=int32(*_u8(a,uint32(o)+3))
dB= *_i32(a,uint32((dA^aj)&255<<2)+uint32(_consts[202]))
ak=dB^int32(uint32(aj)>>8)
if p==4{q=ak
goto c
}
dC=int32(*_u8(a,uint32(o)+4))
dD= *_i32(a,uint32((dC^ak)&255<<2)+uint32(_consts[202]))
al=dD^int32(uint32(ak)>>8)
if p==5{q=al
goto c
}
dE=int32(*_u8(a,uint32(o)+5))
dF= *_i32(a,uint32((dE^al)&255<<2)+uint32(_consts[202]))
am=dF^int32(uint32(al)>>8)
if p==6{q=am
goto c
}
dG=int32(*_u8(a,uint32(o)+6))
dH= *_i32(a,uint32((dG^am)&255<<2)+uint32(_consts[202]))
q=dH^int32(uint32(am)>>8)
c:an=q^ -1
U: *_i32(a,uint32(l1)+48)=an
bY= *_i64(a,uint32(l1)+40)
*_i64(a,uint32(l1)+40)=bY+J
az=I+J
if uint64(az)<uint64(r){I=az
aL=an
goto M
}
b:bZ= *_i64(a,uint32(l1)+32)
*_i64(a,uint32(l1)+32)=bZ+r
e=r
goto a
p: *_i64(a,uint32(l1)+32)=0
e=y
goto a
d:return 0
K:z=l1+8
if l0==0{goto V
}
aH=Fn37471(m,l0)
a=m.M
if z==0{goto i
}
b7= *_i32(a,uint32(aH))
*_i32(a,uint32(z))=b7
b8= *_i32(a,uint32(aH)+4)
aI=b8
W: *_i32(a,uint32(z)+4)=aI
i:e= -1
goto a
V:if z==0{goto i
}
*_i32(a,uint32(z))=18
aI=0
goto W
L:as= *_i64(a,uint32(l1)+40)
bV= *_i64(a,uint32(l1)+32)
if as!=bV{goto b
}
*_i64(a,uint32(l1)+24)=as
*_i32(a,uint32(l1)+4)=1
b9= *_i32(a,uint32(l1))
if b9==0{goto b
}
ca=Fn37502(m,l0,g+48)
a=m.M
cb=m.ExcPending
if cb!=0{goto d
}
if ca<0{goto X
}
at= *_i64(a,uint32(g)+48)
if at&32==0{goto j
}
ce= *_i32(a,uint32(g)+96)
cf= *_i32(a,uint32(l1)+48)
if ce==cf{goto j
}
W=l1+8
if W!=0{goto Y
}
Z:goto f
X:A=l1+8
if l0==0{goto aa
}
aJ=Fn37471(m,l0)
a=m.M
if A==0{goto k
}
cc= *_i32(a,uint32(aJ))
*_i32(a,uint32(A))=cc
cd= *_i32(a,uint32(aJ)+4)
aK=cd
ab: *_i32(a,uint32(A)+4)=aK
k:e= -1
goto a
aa:if A==0{goto k
}
*_i32(a,uint32(A))=18
aK=0
goto ab
j:if at&4==0{goto b
}
bW= *_i64(a,uint32(g)+72)
bX= *_i64(a,uint32(l1)+24)
if bW==bX{goto b
}
X=l1+8
if X!=0{goto ac
}
ad:e= -1
goto a
Y: *_i32(a,uint32(W)+4)=0
*_i32(a,uint32(W))=7
goto Z
ac: *_i32(a,uint32(X)+4)=2147483411
*_i32(a,uint32(X))=21
goto ad
N:J=ax
goto O
P:an=0
goto U
Q:if h&3==0{t=h
w=s
x=K
goto e
}
ci=int32(*_u8(a,uint32(h)))
cj= *_i32(a,uint32((ci^K)&255<<2)+uint32(_consts[202]))
Y=cj^int32(uint32(K)>>8)
aM=1
aN=h+aM
aO=s-aM
if aO==0{goto l
}
if aN&3==0{goto l
}
ck=int32(*_u8(a,uint32(h)+1))
Z=2
cl= *_i32(a,uint32((ck^Y)&255<<(uint(Z)%32))+uint32(_consts[202]))
aa=cl^int32(uint32(Y)>>8)
aP=h+Z
aQ=s-Z
if aQ==0{goto m
}
if aP&3==0{goto m
}
cm=int32(*_u8(a,uint32(h)+2))
cn= *_i32(a,uint32((cm^aa)&255<<2)+uint32(_consts[202]))
ab=cn^int32(uint32(aa)>>8)
aR=3
aS=h+aR
aT=s-aR
if aT==0{goto n
}
if aS&3==0{goto n
}
co=int32(*_u8(a,uint32(h)+3))
cp= *_i32(a,uint32((co^ab)&255<<2)+uint32(_consts[202]))
aU=4
t=h+aU
w=s-aU
x=cp^int32(uint32(ab)>>8)
e:ac=base.I32_div_u_s(w,int32(20))
aV=ac-1
if aV==0{goto ae
}
aW=x
u=t
aX=k
aY=k
aZ=k
a0=k
a1=aV
af:cq= *_i32(a,uint32(u))
L=cq^aW
B=22
f=1020
cr= *_i32(a,uint32(int32(uint32(L)>>(uint(B)%32))&f)+uint32(_consts[203]))
C=14
cs= *_i32(a,uint32(int32(uint32(L)>>(uint(C)%32))&f)+uint32(_consts[204]))
D=6
ct= *_i32(a,uint32(int32(uint32(L)>>(uint(D)%32))&f)+uint32(_consts[205]))
E=255
F=2
cu= *_i32(a,uint32(L&E<<(uint(F)%32))+uint32(_consts[206]))
a2=cr^(cs^(ct^cu))
cv= *_i32(a,uint32(u+16))
N=cv^a0
cw= *_i32(a,uint32(int32(uint32(N)>>(uint(B)%32))&f)+uint32(_consts[203]))
cx= *_i32(a,uint32(int32(uint32(N)>>(uint(C)%32))&f)+uint32(_consts[204]))
cy= *_i32(a,uint32(int32(uint32(N)>>(uint(D)%32))&f)+uint32(_consts[205]))
cz= *_i32(a,uint32(N&E<<(uint(F)%32))+uint32(_consts[206]))
a3=cw^(cx^(cy^cz))
cA= *_i32(a,uint32(u+12))
O=cA^aZ
cB= *_i32(a,uint32(int32(uint32(O)>>(uint(B)%32))&f)+uint32(_consts[203]))
cC= *_i32(a,uint32(int32(uint32(O)>>(uint(C)%32))&f)+uint32(_consts[204]))
cD= *_i32(a,uint32(int32(uint32(O)>>(uint(D)%32))&f)+uint32(_consts[205]))
cE= *_i32(a,uint32(O&E<<(uint(F)%32))+uint32(_consts[206]))
a4=cB^(cC^(cD^cE))
cF= *_i32(a,uint32(u+8))
P=cF^aX
cG= *_i32(a,uint32(int32(uint32(P)>>(uint(B)%32))&f)+uint32(_consts[203]))
cH= *_i32(a,uint32(int32(uint32(P)>>(uint(C)%32))&f)+uint32(_consts[204]))
cI= *_i32(a,uint32(int32(uint32(P)>>(uint(D)%32))&f)+uint32(_consts[205]))
cJ= *_i32(a,uint32(P&E<<(uint(F)%32))+uint32(_consts[206]))
a5=cG^(cH^(cI^cJ))
cK= *_i32(a,uint32(u+4))
Q=cK^aY
cL= *_i32(a,uint32(int32(uint32(Q)>>(uint(B)%32))&f)+uint32(_consts[203]))
cM= *_i32(a,uint32(int32(uint32(Q)>>(uint(C)%32))&f)+uint32(_consts[204]))
cN= *_i32(a,uint32(int32(uint32(Q)>>(uint(D)%32))&f)+uint32(_consts[205]))
cO= *_i32(a,uint32(Q&E<<(uint(F)%32))+uint32(_consts[206]))
a6=cL^(cM^(cN^cO))
a7=a1-1
if a7!=0{aW=a2
u=u+20
aX=a5
aY=a6
aZ=a4
a0=a3
a1=a7
goto af
}
a8=20
v=t+ac*a8-a8
a9=a2
ba=a5
bb=a6
bc=a4
bd=a3
ag:cP= *_i32(a,uint32(v)+16)
cQ= *_i32(a,uint32(v)+12)
cR= *_i32(a,uint32(v)+8)
cS= *_i32(a,uint32(v)+4)
cT= *_i32(a,uint32(v))
be=cT^a9
b=8
c=255
d=2
cU= *_i32(a,uint32(be&c<<(uint(d)%32))+uint32(_consts[202]))
bf=int32(uint32(be)>>(uint(b)%32))^cU
cV= *_i32(a,uint32(bf&c<<(uint(d)%32))+uint32(_consts[202]))
bg=int32(uint32(bf)>>(uint(b)%32))^cV
cW= *_i32(a,uint32(bg&c<<(uint(d)%32))+uint32(_consts[202]))
bh=int32(uint32(bg)>>(uint(b)%32))^cW
cX= *_i32(a,uint32(bh&c<<(uint(d)%32))+uint32(_consts[202]))
bi=cS^(cX^bb)^int32(uint32(bh)>>(uint(b)%32))
cY= *_i32(a,uint32(bi&c<<(uint(d)%32))+uint32(_consts[202]))
bj=int32(uint32(bi)>>(uint(b)%32))^cY
cZ= *_i32(a,uint32(bj&c<<(uint(d)%32))+uint32(_consts[202]))
bk=int32(uint32(bj)>>(uint(b)%32))^cZ
c0= *_i32(a,uint32(bk&c<<(uint(d)%32))+uint32(_consts[202]))
bl=int32(uint32(bk)>>(uint(b)%32))^c0
c1= *_i32(a,uint32(bl&c<<(uint(d)%32))+uint32(_consts[202]))
bm=cR^(c1^ba)^int32(uint32(bl)>>(uint(b)%32))
c2= *_i32(a,uint32(bm&c<<(uint(d)%32))+uint32(_consts[202]))
bn=int32(uint32(bm)>>(uint(b)%32))^c2
c3= *_i32(a,uint32(bn&c<<(uint(d)%32))+uint32(_consts[202]))
bo=int32(uint32(bn)>>(uint(b)%32))^c3
c4= *_i32(a,uint32(bo&c<<(uint(d)%32))+uint32(_consts[202]))
bp=int32(uint32(bo)>>(uint(b)%32))^c4
c5= *_i32(a,uint32(bp&c<<(uint(d)%32))+uint32(_consts[202]))
bq=cQ^(c5^bc)^int32(uint32(bp)>>(uint(b)%32))
c6= *_i32(a,uint32(bq&c<<(uint(d)%32))+uint32(_consts[202]))
br=int32(uint32(bq)>>(uint(b)%32))^c6
c7= *_i32(a,uint32(br&c<<(uint(d)%32))+uint32(_consts[202]))
bs=int32(uint32(br)>>(uint(b)%32))^c7
c8= *_i32(a,uint32(bs&c<<(uint(d)%32))+uint32(_consts[202]))
bt=int32(uint32(bs)>>(uint(b)%32))^c8
c9= *_i32(a,uint32(bt&c<<(uint(d)%32))+uint32(_consts[202]))
bu=cP^(c9^bd)^int32(uint32(bt)>>(uint(b)%32))
da= *_i32(a,uint32(bu&c<<(uint(d)%32))+uint32(_consts[202]))
bv=int32(uint32(bu)>>(uint(b)%32))^da
db= *_i32(a,uint32(bv&c<<(uint(d)%32))+uint32(_consts[202]))
bw=int32(uint32(bv)>>(uint(b)%32))^db
dc= *_i32(a,uint32(bw&c<<(uint(d)%32))+uint32(_consts[202]))
bx=int32(uint32(bw)>>(uint(b)%32))^dc
dd= *_i32(a,uint32(bx&c<<(uint(d)%32))+uint32(_consts[202]))
ad=v+20
R=w+ac*-20
ae=int32(uint32(bx)>>(uint(b)%32))^dd
goto R
l:t=aN
w=aO
x=Y
goto e
m:t=aP
w=aQ
x=aa
goto e
n:t=aS
w=aT
x=ab
goto e
ae:v=t
a9=x
ba=k
bb=k
bc=k
bd=k
goto ag
S:i=ad
by=R
af=ae
ah:de=int32(*_u8(a,uint32(i)))
n=255
l=2
df= *_i32(a,uint32((de^af)&n<<(uint(l)%32))+uint32(_consts[202]))
j=8
bz=df^int32(uint32(af)>>(uint(j)%32))
dg=int32(*_u8(a,uint32(i+1)))
dh= *_i32(a,uint32((dg^bz)&n<<(uint(l)%32))+uint32(_consts[202]))
bA=int32(uint32(bz)>>(uint(j)%32))^dh
di=int32(*_u8(a,uint32(i+l)))
dj= *_i32(a,uint32((di^bA)&n<<(uint(l)%32))+uint32(_consts[202]))
bB=int32(uint32(bA)>>(uint(j)%32))^dj
dk=int32(*_u8(a,uint32(i+3)))
dl= *_i32(a,uint32((dk^bB)&n<<(uint(l)%32))+uint32(_consts[202]))
bC=int32(uint32(bB)>>(uint(j)%32))^dl
dm=int32(*_u8(a,uint32(i+4)))
dn= *_i32(a,uint32((dm^bC)&n<<(uint(l)%32))+uint32(_consts[202]))
bD=int32(uint32(bC)>>(uint(j)%32))^dn
do=int32(*_u8(a,uint32(i+5)))
dp= *_i32(a,uint32((do^bD)&n<<(uint(l)%32))+uint32(_consts[202]))
bE=int32(uint32(bD)>>(uint(j)%32))^dp
dq=int32(*_u8(a,uint32(i+6)))
dr= *_i32(a,uint32((dq^bE)&n<<(uint(l)%32))+uint32(_consts[202]))
bF=int32(uint32(bE)>>(uint(j)%32))^dr
bG=7
ds=int32(*_u8(a,uint32(i+bG)))
dt= *_i32(a,uint32((ds^bF)&n<<(uint(l)%32))+uint32(_consts[202]))
bH=int32(uint32(bF)>>(uint(j)%32))^dt
bI=i+j
ag=by-j
if uint32(bG)<uint32(ag){i=bI
by=ag
af=bH
goto ah
}
o=bI
p=ag
S=bH
goto T
H:b0= *_i64(a,uint32(l1)+24)
V=b0
goto g
I: *_i32(a,uint32(ao)+4)=0
*_i32(a,uint32(ao))=33
goto J
F:dJ= *_i32(a,uint32(bK))
*_i32(a,uint32(l2))=dJ
dK= *_i32(a,uint32(bK)+4)
*_i32(a,uint32(l2)+4)=dK
aC=8
goto G
C:G=l1+8
if l0==0{goto ai
}
bL=Fn37471(m,l0)
a=m.M
if G==0{goto o
}
dL= *_i32(a,uint32(bL))
*_i32(a,uint32(G))=dL
dM= *_i32(a,uint32(bL)+4)
bM=dM
aj: *_i32(a,uint32(G)+4)=bM
o:e= -1
goto a
ai:if G==0{goto o
}
*_i32(a,uint32(G))=18
bM=0
goto aj
x:ar=l1+8
if ar!=0{goto ak
}
al:e= -1
goto a
ak: *_i32(a,uint32(ar)+4)=0
*_i32(a,uint32(ar))=18
goto al
am: *_i64(a,uint32(l1)+32)=aG
e=y
goto a
y:aG=Fn37504(m,l0)
a=m.M
dS=m.ExcPending
if dS!=0{goto d
}
if 0<=aG{goto am
}
goto z
A:if H==0{goto h
}
*_i32(a,uint32(H))=18
bU=0
goto B
}
func Fn37609(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var Z,aa,ab,i,C,D,q,E,r,F,d,G,ac,ad,b,s int32
var j,k,c,ae,e,H,t,I,u,J,f,af,ag,K,ah,L int32
var ai,aj,N,l,ak,al,am,an,v,ao,n,ap,aq,ar,O,as int32
var o,P,Q,w,R,x,S,g,at,au,av,T,aw,ax,ay,az int32
var aA,aB,aC,y,aD,aE,aF,U,V,z,W,A,X,h,Y,aG int32
var aH,aI,p,B,aJ int32
Z=m.G0
aa=m.G4
if Z-aa<65536{goto q
}
ab=m.G0
m.G0=ab-32
if l8==1{goto r
}
i=l0+68
C= *_i32(a,uint32(l0)+68)
D= *_i32(a,uint32(l0)+72)
if uint32(D)<=uint32(C){b=C
goto h
}
q= *_i32(a,uint32(i))
E=D-q
r= *_i32(a,uint32(l6))
F=l7-r
if uint32(E)<uint32(F){goto s
}
d=F
t:if d==0{goto i
}
if d==0{goto i
}
base.MemoryCopy(m,r+l5,l0+80+q,d)
i: *_i32(a,uint32(l6))=r+d
*_i32(a,uint32(i))=d+q
G= *_i32(a,uint32(l0)+68)
ac= *_i32(a,uint32(l0)+72)
if uint32(G)<uint32(ac){goto f
}
ad=int32(*_u8(a,uint32(l0)+48))
if ad==0{b=G
goto h
}
B=1
j:aJ=m.G0
m.G0=aJ+32
return B
q:base.Wasm_trap_unreachable()
for{}
r:B=8
goto j
d:B=p
goto j
f:p=0
goto d
h:s=0
*_i32(a,uint32(l0)+72)=s
j=l0+76
k= *_i32(a,uint32(l0)+76)
c=k-b
ae=base.B2i32(b==k)
e= *_i32(a,uint32(l6))
if base.B2i32(ae==s)&base.B2i32(uint32(l7-e)<=uint32(c))==s{goto u
}
if b!=0{goto v
}
if k==0{goto a
}
g:o=l0+80
P= *_i32(a,uint32(l0)+64)
Q= *_i32(a,uint32(l0)+20)
if Q==0{goto w
}
av= *_i32(a,uint32(l0))
T=m.T0[Q].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,av,l1,l2,l3,l4,o,j,P,l8)
a=m.M
aw=m.ExcPending
if aw!=0{goto e
}
switch T{case 0:goto b
case 1:goto k
default:p=T
goto d
}
s:d=E
goto t
a:Y=1
aG=int32(*_u8(a,uint32(l0)+48))
if aG!=Y{goto f
}
aH= *_i32(a,uint32(i))
aI= *_i32(a,uint32(j))
if aH==aI{p=Y
goto d
}
goto f
c:N= *_i32(a,uint32(l6))
l=N-e
if e!=N{goto x
}
*_i32(a,uint32(l0)+76)=l
*_i32(a,uint32(l0)+68)=0
as=int32(*_u8(a,uint32(l0)+48))
if as!=1{goto a
}
y: *_i32(a,uint32(j))=0
goto a
l:aj=1
*_u8(a,uint32(l0)+48)=uint8(aj)
goto c
z:ah= *_i32(a,uint32(l0))
L=m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,ah,l1,l2,l3,l4,l5,l6,l7,l8)
a=m.M
ai=m.ExcPending
if ai!=0{goto e
}
switch L{case 0:goto c
case 1:goto l
default:p=L
goto d
}
u:if b==k{goto m
}
if c==0{goto m
}
base.MemoryCopy(m,l5+e,l0+b+80,c)
m: *_i32(a,uint32(l6))=e+c
H= *_i32(a,uint32(l0)+20)
if H!=0{goto z
}
t= *_i32(a,uint32(l3))
I=l4-t
u= *_i32(a,uint32(l6))
J=l7-u
if uint32(I)<uint32(J){goto A
}
f=J
B:if f==0{goto n
}
if f==0{goto n
}
base.MemoryCopy(m,u+l5,l2+t,f)
n: *_i32(a,uint32(l6))=u+f
*_i32(a,uint32(l3))=f+t
if l8!=3{goto c
}
af=int32(*_u8(a,uint32(l0)+49))
if af&1==0{goto c
}
ag= *_i32(a,uint32(l3))
if ag!=l4{goto c
}
goto l
A:f=I
goto B
v:if c!=0{goto C
}
D: *_i32(a,uint32(l0)+68)=0
*_i32(a,uint32(l0)+76)=c
goto g
C:K=l0+80
base.MemoryCopy(m,K,b+K,c)
goto D
e:return 0
x:ak= *_i32(a,uint32(l0)+56)
al= *_i32(a,uint32(l0)+60)
am=int32(*_u8(a,uint32(l0)+49))
an= *_i32(a,uint32(l0)+52)
v=m.T0[an].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ak,al,am,l5+e,l)
a=m.M
ao=m.ExcPending
if ao!=0{goto e
}
*_i32(a,uint32(l0)+68)=0
n=l-v
*_i32(a,uint32(l0)+76)=n
ap= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=v+ap
aq=int32(*_u8(a,uint32(l0)+48))
if aq!=0{goto y
}
if l==v{goto a
}
ar= *_i32(a,uint32(l6))
O=ar-n
*_i32(a,uint32(l6))=O
if n==0{goto g
}
base.MemoryCopy(m,l0+80,l5+O,n)
goto g
b:ay= *_i32(a,uint32(l0)+56)
az= *_i32(a,uint32(l0)+60)
aA=int32(*_u8(a,uint32(l0)+49))
aB= *_i32(a,uint32(l0)+76)
aC= *_i32(a,uint32(l0)+52)
y=m.T0[aC].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ay,az,aA,o,aB)
a=m.M
aD=m.ExcPending
if aD!=0{goto e
}
*_i32(a,uint32(l0)+72)=y
aE= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=y+aE
aF=int32(*_u8(a,uint32(l0)+48))
if aF==1{goto E
}
V=y
F:z= *_i32(a,uint32(i))
W=V-z
A= *_i32(a,uint32(l6))
X=l7-A
if uint32(W)<uint32(X){goto G
}
h=X
H:if h==0{goto o
}
if h==0{goto o
}
base.MemoryCopy(m,A+l5,o+z,h)
o: *_i32(a,uint32(l6))=A+h
*_i32(a,uint32(i))=h+z
goto a
k:ax=1
*_u8(a,uint32(l0)+48)=uint8(ax)
goto b
w:w= *_i32(a,uint32(l3))
R=l4-w
x= *_i32(a,uint32(j))
S=P-x
if uint32(R)<uint32(S){goto I
}
g=S
J:if g==0{goto p
}
if g==0{goto p
}
base.MemoryCopy(m,x+o,l2+w,g)
p: *_i32(a,uint32(j))=x+g
*_i32(a,uint32(l3))=g+w
if l8!=3{goto b
}
at=int32(*_u8(a,uint32(l0)+49))
if at&1==0{goto b
}
au= *_i32(a,uint32(l3))
if au!=l4{goto b
}
goto k
I:g=R
goto J
E:U= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+72)=U
V=U
goto F
G:h=W
goto H
}
func Fn37682(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var K,L,N,f,q,r,b,s,c,i,O,P,Q,R,t,S int32
var T,u,U,V,W,X,v,Y,Z,aa,w,j,x,y,k,z int32
var A,ab,ac,ad,h,B,ae,af,l,C,n,D,d,ag,ah,E int32
var ai,aj,ak,al,am,an,F,ao,G,ap,H,I,aq,J,ar,o int32
var as,p,g,e,at int32
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
m.G0=N-32
f=l0+40
q=l1+4
a:r= *_i32(a,uint32(l0))
b= *_i32(a,uint32(l3))
if uint32(l4)<=uint32(b){goto k
}
switch r{case 0:goto l
case 1:goto m
case 2:goto n
case 3:goto o
case 4:goto p
case 5:goto q
case 6:goto e
case 7:goto r
default:g=11
}
c:e=g
b:at=m.G0
m.G0=at+32
return e
j:base.Wasm_trap_unreachable()
for{}
e:ao= *_i32(a,uint32(l0)+8)
G=l4-b
ap= *_i32(a,uint32(l0)+32)
H=ap+1
if uint32(G)<uint32(H){goto s
}
I=H
t:aq= *_i32(a,uint32(l0)+12)
J=m.T0[aq].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ao,l1,l2,l3,I+b)
a=m.M
ar=m.ExcPending
if ar!=0{goto d
}
o= *_i32(a,uint32(l0)+32)
as= *_i32(a,uint32(l3))
p=as-b
if uint32(o)<uint32(p){goto u
}
*_i32(a,uint32(l0)+32)=o-p
if J!=1{g=J
goto c
}
if p!=o{g=9
goto c
}
*_i32(a,uint32(l0))=0
goto a
f:if base.I32_extend8_s(c)<0{goto v
}
if 2<uint32(c){goto w
}
*_i64(a,uint32(l0))=30064771075
x:if i==0{goto a
}
g:an=1
*_u8(a,uint32(l1)+21)=uint8(an)
F=0
*_u8(a,uint32(l0)+37)=uint8(F)
e=F
goto b
y: *_i32(a,uint32(l0))=0
goto a
h:g=0
goto c
k:if r!=6{goto h
}
goto e
r:h= *_i32(a,uint32(l0)+32)
if uint32(h)<uint32(l4-b){goto z
}
B=l4
A:ae= *_i32(a,uint32(l1))
af= *_i32(a,uint32(l1)+12)
l= *_i32(a,uint32(l3))
C=B-l
n= *_i32(a,uint32(q))
D=af-n
if uint32(C)<uint32(D){goto B
}
d=D
C:if d==0{goto i
}
if d==0{goto i
}
base.MemoryCopy(m,n+ae,l2+l,d)
i: *_i32(a,uint32(q))=n+d
*_i32(a,uint32(l3))=d+l
*_i32(a,uint32(l0)+32)=h-d
ag=int32(*_u8(a,uint32(l1)+20))
if ag==0{goto D
}
E:if d==h{goto y
}
goto h
q:w=1
*_i32(a,uint32(l3))=b+w
j=int32(*_u8(a,uint32(l2+b)))
if uint32(j)<=224{goto F
}
A=w
G:if A!=0{goto H
}
ab= *_i32(a,uint32(l0)+8)
ac= *_i32(a,uint32(l0)+16)
m.T0[ac].(func(*base.Module,int32,int32))(m,ab,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto d
}
*_i32(a,uint32(l0))=6
goto a
p:v=1
*_i32(a,uint32(l3))=b+v
Y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=Y
Z=int32(*_u8(a,uint32(l2+b)))
aa= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=Z+aa+v
goto a
o: *_i32(a,uint32(l0))=4
*_i32(a,uint32(l3))=b+1
X=int32(*_u8(a,uint32(l2+b)))
*_i32(a,uint32(l0)+32)=X<<8
goto a
n: *_i32(a,uint32(l0))=3
t=1
*_i32(a,uint32(l3))=b+t
S=int32(*_u8(a,uint32(l2+b)))
T= *_i32(a,uint32(l0)+28)
u=S+T+t
*_i32(a,uint32(l0)+28)=u
U= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(l0)+20)
m.T0[V].(func(*base.Module,int32,int64,int32))(m,U,base.I64_extend_i32_u(u),0)
a=m.M
W=m.ExcPending
if W!=0{goto d
}
goto a
m: *_i32(a,uint32(l0))=2
*_i32(a,uint32(l3))=b+1
Q= *_i32(a,uint32(l0)+28)
R=int32(*_u8(a,uint32(l2+b)))
*_i32(a,uint32(l0)+28)=Q+R<<8
goto a
l:s=1
*_i32(a,uint32(l3))=b+s
c=int32(*_u8(a,uint32(l2+b)))
if c==0{g=s
goto c
}
i=base.B2i32(c==1)|base.B2i32(223<uint32(c))
if i!=0{goto I
}
P=int32(*_u8(a,uint32(l0)+37))
if P==0{goto f
}
e=9
goto b
I:O=257
*_u16(a,uint32(l0)+36)=uint16(O)
goto f
d:return 0
F:x=base.I32_div_u_s(j,int32(45))
*_i32(a,uint32(f)+20)=x
y=(x*-45+j)&255
k=base.I32_div_u_s(y,int32(9))
*_i32(a,uint32(f)+16)=k
z=k*-9+y
*_i32(a,uint32(f)+12)=z
A=base.B2i32(4<uint32(k+z))
goto G
H:e=9
goto b
z:B=b+h
goto A
B:d=C
goto C
D:ah= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+8)=ah-576
goto E
v: *_i32(a,uint32(l0))=1
*_i32(a,uint32(l0)+28)=c<<16&2031616
if 192<=uint32(c){goto J
}
ai=int32(*_u8(a,uint32(l0)+36))
if ai!=0{goto K
}
*_i32(a,uint32(l0)+4)=6
if uint32(c)<160{goto x
}
aj= *_i32(a,uint32(l0)+8)
ak= *_i32(a,uint32(l0)+16)
m.T0[ak].(func(*base.Module,int32,int32))(m,aj,f)
a=m.M
al=m.ExcPending
if al!=0{goto d
}
am=int32(*_u8(a,uint32(l0)+37))
if am==0{goto a
}
goto g
J: *_i32(a,uint32(l0)+4)=5
E=0
*_u8(a,uint32(l0)+36)=uint8(E)
if i==E{goto a
}
goto g
K:e=9
goto b
w:e=9
goto b
s:I=G
goto t
u:e=9
goto b
}
func Fn37972(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var S,ap,a,z,q,aq,T,ar,U,A,V,as,at,W,j,c int32
var X,Y,r,g,B,Z,au,C,aa,h,av,aw,ax,ab,ac,ay int32
var ad,s,D,ae,E,k,t,u,F,G,v,H,I,az,af,f int32
var d,e,i,w,ag,ah,ai,aj,J,K,x,ak,al,L,aA,aB int32
var N,am,aC,O,l,P,Q,y,an,ao,n,o,p,R int32
_=ay
S=0
ap=m.G0
a=ap-208
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=1
z=l1*l2
if z==S{goto d
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=l2
*(*int32)(unsafe.Add(b,uint32(a)+20))=l2
q=a+16
h:aq= *(*int32)(unsafe.Add(b,uint32(q)))
T=q+4
ar= *(*int32)(unsafe.Add(b,uint32(T)))
U=aq+l2+ar
*(*int32)(unsafe.Add(b,uint32(q+8)))=U
if uint32(U)<uint32(z){q=T
goto h
}
A=z-l2
if A<=0{goto i
}
as= *(*int32)(unsafe.Add(b,uint32(a)+12))
at= *(*int32)(unsafe.Add(b,uint32(a)+8))
W=1
j=l0
c=W
X=at
Y=as
r=S
g=W
B=A
j:Z=3
if g&Z==Z{goto k
}
h=c-1
av= *(*int32)(unsafe.Add(b,uint32(a+16+h<<2)))
if uint32(B)<=uint32(av){goto l
}
Fn37973(m,j,l2,l3,c,a+16)
b=m.M
ax=m.ExcPending
if ax!=0{goto a
}
m:if c==1{goto n
}
ay=base.B2i32(31<uint32(h))
if 31<uint32(h){goto o
}
ad=Y
p:if 31<uint32(h){goto q
}
s=h
r:if 31<uint32(h){goto s
}
D=g
t:ae=int32(int64(ad<<(uint(s)%32))|int64(int32(uint32(D)>>(uint(32-s)%32))))
*(*int32)(unsafe.Add(b,uint32(a)+12))=ae
E=D<<(uint(s)%32)
k=ae
t=1
e:u=E|1
*(*int32)(unsafe.Add(b,uint32(a)+8))=u
F=j+l2
if uint32(F)<uint32(l0+A){j=F
c=t
X=u
Y=k
r=k
g=u
B=B-l2
goto j
}
G=F
v=t
H=u
I=k
u:Fn37974(m,G,l2,l3,a+8,v,0,a+16)
b=m.M
az=m.ExcPending
if az!=0{goto a
}
if v!=1{goto f
}
if H!=1{goto f
}
if I==0{goto d
}
f:af=0-l2
f=v
d=H
e=I
i=G+af
b:if f<=1{goto v
}
aj=int32(uint32(d)>>30)
J=2
K=aj|e<<(uint(J)%32)
x=1
*(*int32)(unsafe.Add(b,uint32(a)+12))=int32(uint32(K)>>(uint(x)%32))
ak=d<<(uint(x)%32)&2147483646|aj<<31^3
*(*int32)(unsafe.Add(b,uint32(a)+8))=ak
al=a+16
L=f-J
aA= *(*int32)(unsafe.Add(b,uint32(al+L<<(uint(J)%32))))
Fn37974(m,i-aA,l2,l3,a+8,f-x,x,al)
b=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+12))=K
N=1
am=ak<<(uint(N)%32)|N
*(*int32)(unsafe.Add(b,uint32(a)+8))=am
Fn37974(m,i,l2,l3,a+8,L,N,a+16)
b=m.M
aC=m.ExcPending
if aC!=0{goto a
}
n=L
o=am
p=K
w:R=i+af
if n!=1{f=n
d=o
e=p
i=R
goto b
}
if o!=1{f=n
d=o
e=p
i=R
goto b
}
if p!=0{f=n
d=o
e=p
i=R
goto b
}
d:m.G0=a+208
return
i:V=1
G=l0
v=V
H=V
I=0
goto u
k:Fn37973(m,j,l2,l3,c,a+16)
b=m.M
au=m.ExcPending
if au==0{C=2
aa=int32(uint32(r)>>(uint(C)%32))
*(*int32)(unsafe.Add(b,uint32(a)+12))=aa
E=r<<30|int32(uint32(g)>>(uint(C)%32))
k=aa
t=c+C
goto e
}
a:return
l:Fn37974(m,j,l2,l3,a+8,c,0,a+16)
b=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto m
n:ab=1
ac=r<<(uint(ab)%32)|int32(uint32(g)>>31)
*(*int32)(unsafe.Add(b,uint32(a)+12))=ac
E=g<<(uint(ab)%32)
k=ac
t=0
goto e
o:ad=X
goto p
q:s=c-33
goto r
s:D=0
goto t
c:an=int32(uint32(y)>>(uint(l)%32))
*(*int32)(unsafe.Add(b,uint32(a)+12))=an
ao=int32(int64(y<<(uint(32-l)%32))|int64(int32(uint32(P)>>(uint(l)%32))))
*(*int32)(unsafe.Add(b,uint32(a)+8))=ao
n=f+Q
o=ao
p=an
goto w
g:l=O-32
P=e
Q=O
y=0
goto c
v:w=base.I32_ctz(d-1)
if w==0{goto x
}
ai=32
if uint32(ai)<=uint32(w){O=ai
goto g
}
l=w
P=d
Q=w
y=e
goto c
x:ag=base.I32_ctz(e)
if ag==0{ah=0
l=ah
P=d
Q=ah
y=e
goto c
}
O=ag+32
goto g
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
