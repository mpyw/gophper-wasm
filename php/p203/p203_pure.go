//go:build !arm64 && !amd64

package p203
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p202"
"math"
"unsafe"
)
func Fn1102(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,c,q,E,F,j,r,f,g,s,t,u,n,h,k,v int32
var w,x,G,d,e,H,I,y,z,A,J,o,l,K,b,L int32
var B,C,N,O,i,P,Q,R,p int32
D=m.G0
c=D-32
m.G0=c
if 4294957297<=uint32(l0-10000){goto c
}
p=0
d: *_i32(a,uint32(l2))=p
m.G0=c+32
return p
c:if 1000<=uint32(l0){goto e
}
f=l0
g=c
f:if uint32(f)<400{goto g
}
s=f-799
if uint32(s)<=uint32(f){goto h
}
t=0
i:u=base.I32_div_u_s((t+399)&65535,int32(400))
n=u+1
if n!=0{goto j
}
k:h=f+u*-400-400
k=g+n
l:if 100<=uint32(h){goto m
}
d=h
e=k
n:if uint32(d-15)<=1{goto o
}
if 10<=uint32(d){goto p
}
o=d
l=e
q:if o==0{b=l
goto b
}
K=int32(*_u8(a,uint32(o)+uint32(_consts[0])))
*_u8(a,uint32(l))=uint8(K)
b=l+1
b:if l1&8==0{i=b
goto a
}
switch b-g{case 0:i=b
goto a
case 1:goto r
default:}
B=1
C=b-B
N=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(b))=uint8(N)
O=34
*_u8(a,uint32(C))=uint8(O)
i=b+B
a:P=0
*_u8(a,uint32(i))=uint8(P)
Q=Fn11472(m,c,i-c+1)
a=m.M
R=m.ExcPending
if R!=0{goto s
}
p=Q
goto d
e:q=base.I32_div_u_s(l0&65535,int32(1000))
E=int32(*_u8(a,uint32(q)+uint32(_consts[0])))
*_u8(a,uint32(c))=uint8(E)
if l1&2!=0{goto t
}
j=c|1
u:if l1&4!=0{goto v
}
r=j
w:f=(l0-q*1000)&65535
g=r
goto f
t:F=39
*_u8(a,uint32(c)+1)=uint8(F)
j=c|2
goto u
v: *_i64(a,uint32(j))=9268788347068448
r=j+7
goto w
g:h=f
k=g
goto l
h:t=s
goto i
j:base.MemoryFill(m,g,int32(250),n)
goto k
m:v=65535
w=100
x=base.I32_div_u_s(h&v,w)
G=int32(*_u8(a,uint32(x)+uint32(_consts[1])))
*_u8(a,uint32(k))=uint8(G)
d=(h-x*w)&v
e=k+1
goto n
o:H=232
*_u8(a,uint32(e))=uint8(H)
I=int32(*_u8(a,uint32(d)+uint32(_consts[2])))
*_u8(a,uint32(e)+1)=uint8(I)
b=e+2
goto b
p:y=255
z=10
A=base.I32_div_u_s(d&y,z)
J=int32(*_u8(a,uint32(A)+uint32(_consts[3])))
*_u8(a,uint32(e))=uint8(J)
o=(d-A*z)&y
l=e+1
goto q
r:L=39
*_u8(a,uint32(b))=uint8(L)
i=b+1
goto a
s:return 0
}
func Fn1382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var F,c,G,H,j,p,g,I,J,K,L,N,O,q,P,r int32
var Q,R,S,T,U,b,V,k,s,W,X,t,l,u,Y,Z int32
var aa,v,ab,ac,ad,ae,n,o,w,x,y,d,af,e,z,A int32
var B,ag,C,D,ah,ai,f,aj,ak,E,al,am,an,h,ao,i int32
_,_=ag,ah
F=m.G0
c=F-4112
m.G0=c
if l0!=0{goto g
}
j=0
h:if j!=0{goto i
}
j:g=10401464
k:I=int32(*_u8(a,uint32(g)+10))
J=int32(*_u8(a,uint32(g)+8))
K=int32(*_u8(a,uint32(g)+7))
L=int32(*_u8(a,uint32(g)+6))
N=int32(*_u8(a,uint32(g)+5))
if l1==1{goto l
}
T=Fn15265(m,l2,l3)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b=T
m:if b==0{goto n
}
if l5!=0{goto o
}
p:if l1==1{goto d
}
k= *(*int32)(unsafe.Add(a,_consts[4]))
if c==0{goto q
}
W=Fn37997(m,k)
a=m.M
if 4096<uint32(W+1){goto r
}
X=Fn37991(m,c,k)
a=m.M
t=X
s:l=t
e:if l==0{goto d
}
u= *_i32(a,uint32(b)+180)
if u!=0{goto t
}
u:aa=Fn37997(m,c)
a=m.M
v=aa+c
ab=int32(*_u8(a,uint32(v-1)))
if ab!=47{goto v
}
w:ad=Fn15470(m,c)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+180)=ad
d:n=l4|I
*_i32(a,uint32(b)+116)=825
*_i32(a,uint32(b)+112)=826
o= *_i32(a,uint32(b))
if o!=0{goto x
}
y:w=l4|(L<<3|N<<4|J<<1)&254
if K!=0{goto z
}
x=w|256
A:y=n&1
d=x|y
if b==0{goto f
}
af= *_i32(a,uint32(b)+32)
if af!=0{goto B
}
e=1
*_i32(a,uint32(b)+288)=d&e
*_i32(a,uint32(b)+360)=d&133921791
z=int32(uint32(d)>>(uint(e)%32))
*_i32(a,uint32(b)+16)=z&e
*_i32(a,uint32(b)+268)=int32(uint32(d)>>7)&e
*_i32(a,uint32(b)+104)=int32(uint32(d)>>4)&e
A=8
*_i32(a,uint32(b)+276)=z&6|int32(uint32(d)>>24)&A
B=d^ -1
*_i32(a,uint32(b)+364)=int32(uint32(B)>>12)&e
*_i32(a,uint32(b)+208)=int32(uint32(B)>>(uint(A)%32))&e
f:if y!=0{goto C
}
D=0
D:ah=Fn15249(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f= *_i32(a,uint32(b)+8)
aj= *_i32(a,uint32(b)+12)
if(base.B2i32(aj!=0)|n)&1!=0{goto E
}
Fn15366(m,f)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+8)=0
h= -1
b:Fn15304(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
i=h
c:m.G0=c+4112
return i
g:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G-12))
j=H
goto h
i:p= *_i32(a,uint32(j)+4)
if p!=0{g=p
goto k
}
goto j
l:O=Fn37997(m,l2)
a=m.M
if O!=l3{goto F
}
r=Fn1381(m,l2,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if r==0{goto G
}
R=Fn15263(m,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=R
goto m
F:q=0
Fn11511(m,1,8582139,q)
a=m.M
P=m.ExcPending
if P==0{i=q
goto c
}
a:return 0
G:i=0
goto c
n:i=0
goto c
o:Fn15288(m,b,l5)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto p
q:s=Fn37993(m,k)
a=m.M
if s!=0{t=s
goto s
}
*(*int32)(unsafe.Add(a,_consts[5]))=48
l=0
goto e
r: *(*int32)(unsafe.Add(a,_consts[5]))=68
l=0
goto e
t:Y= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[Y].(func(*base.Module,int32))(m,u)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto u
v:ac=47
*_u16(a,uint32(v))=uint16(ac)
goto w
x: *_i32(a,uint32(o)+84)=825
*_i32(a,uint32(o)+88)=826
goto y
z:x=w
goto A
B:Fn15648(m,b,d)
a=m.M
goto f
C:ag=28089332
C= *(*int32)(unsafe.Add(a,_consts[7]))
*(*int32)(unsafe.Add(a,_consts[7]))=C|2
D=C
goto D
E:if n&1!=0{goto H
}
I:if f==0{goto J
}
ak= *_i32(a,uint32(f)+72)
if ak!=0{h=f
goto b
}
E= *_i32(a,uint32(b)+180)
if E==0{h=f
goto b
}
al=Fn15578(m,E)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(f)+72)=al
h=f
goto b
H: *(*int32)(unsafe.Add(a,_consts[7]))=D
goto I
J:h=0
goto b
}
func Fn1392(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var E,i,F,b,ai,aj,j,G,k,l,H,ak,I,d,al,n int32
var J,o,p,K,am,L,e,an,q,N,r,s,O,ao,P,f int32
var ap,Q,g,aq,R,t,ar,S,T,U,c,as,at,V,h,au int32
var W,u,av,X,Y,aw,Z,v,aa,w,ab,ax,ay,ac,x,ad int32
var y,ae,az,z,A,aA,aB,B,aC,aD,aE,aF,aG,aH,aI,af int32
var aJ,aK,C,aL,ag int32
var ah,D int64
_,_,_,_,_=aA,aC,aE,aG,aI
E= *_i32(a,uint32(l0)+12)
if E==0{z=l0
A=l1
D=l2
goto f
}
i=l0
F=l1
ah=l2
b=E
g:ai= *_i32(a,uint32(b)+4)
if ai!=1{goto h
}
aj= *_i32(a,uint32(b)+36)
if aj==0{goto b
}
j= *_i32(a,uint32(b)+8)
G=8968106
if j==G{goto l
}
if j==0{goto m
}
k=j
l=G
n:H=int32(*_u8(a,uint32(k)))
ak=int32(*_u8(a,uint32(l)))
if H!=ak{goto o
}
I=1
if H!=0{k=k+I
l=l+I
goto n
}
d=1
c:if d==0{goto b
}
al= *_i32(a,uint32(b)+36)
n= *_i32(a,uint32(al)+8)
J=8968125
if n==J{goto p
}
if n==0{goto q
}
o=n
p=J
r:K=int32(*_u8(a,uint32(o)))
am=int32(*_u8(a,uint32(p)))
if K!=am{goto s
}
L=1
if K!=0{o=o+L
p=p+L
goto r
}
e=1
d:if e==0{goto t
}
u:Fn447(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Q= *_i32(a,uint32(b)+44)
if Q!=0{goto v
}
w:U= *_i32(a,uint32(b)+12)
if U==0{goto b
}
c=U
i:Fn447(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(c)+4)
if at!=1{goto j
}
V= *_i32(a,uint32(c)+44)
if V!=0{goto x
}
y:Z= *_i32(a,uint32(c)+12)
if Z!=0{c=Z
goto i
}
j:v=c
z:aa= *_i32(a,uint32(v)+24)
if aa!=0{c=aa
goto i
}
w= *_i32(a,uint32(v)+20)
if w==b{goto b
}
if w!=0{v=w
goto z
}
ab=0
Fn13876(m,ab,9479599,ab)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:ay= *_i32(a,uint32(b)+4)
if ay!=1{goto h
}
ac= *_i32(a,uint32(b)+12)
if ac!=0{b=ac
goto g
}
h:x=b
A:ad= *_i32(a,uint32(x)+24)
if ad!=0{b=ad
goto g
}
y= *_i32(a,uint32(x)+20)
if y==i{z=i
A=F
D=ah
goto f
}
if y!=0{x=y
goto A
}
ae=0
Fn13876(m,ae,9479599,ae)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
z=i
A=F
D=ah
f:aA=28160004
aB= *(*int32)(unsafe.Add(a,_consts[8]))
B=0
*(*int32)(unsafe.Add(a,_consts[8]))=B
aC=28159992
aD= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[9]))=B
aE=28160008
aF= *(*int32)(unsafe.Add(a,_consts[10]))
*(*int32)(unsafe.Add(a,_consts[10]))=B
aG=28160012
aH= *(*int32)(unsafe.Add(a,_consts[11]))
*(*int32)(unsafe.Add(a,_consts[11]))=0
aI=28160000
af= *(*int32)(unsafe.Add(a,_consts[12]))
*(*int32)(unsafe.Add(a,_consts[12]))=1
aJ=Fn16113(m,z,base.I32_wrap_i64(D)|32768)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[8]))=aB
*(*int32)(unsafe.Add(a,_consts[9]))=aD
*(*int32)(unsafe.Add(a,_consts[10]))=aF
*(*int32)(unsafe.Add(a,_consts[11]))=aH
*(*int32)(unsafe.Add(a,_consts[12]))=af
if af==0{goto B
}
C:C= *_i32(a,uint32(A)+4)
if C==0{goto k
}
aL= *_i32(a,uint32(C)+8)
ag=aL+1
if ag==0{goto k
}
*_i32(a,uint32(C)+8)=ag
k:return aJ
l:d=1
goto c
m:d=0
goto c
o:d=0
goto c
p:e=1
goto d
q:e=0
goto d
s:e=0
goto d
t:an= *_i32(a,uint32(b)+36)
q= *_i32(a,uint32(an)+8)
N=8968157
if q==N{goto D
}
if q==0{goto E
}
r=q
s=N
F:O=int32(*_u8(a,uint32(r)))
ao=int32(*_u8(a,uint32(s)))
if O!=ao{goto G
}
P=1
if O!=0{r=r+P
s=s+P
goto F
}
f=1
e:if f==0{goto b
}
goto u
D:f=1
goto e
E:f=0
goto e
G:f=0
goto e
a:return 0
v:g=Q
H:Fn447(m,g)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
R= *_i32(a,uint32(g)+12)
if R!=0{goto I
}
J:T= *_i32(a,uint32(g)+24)
if T!=0{g=T
goto H
}
goto w
I:t=R
K:Fn447(m,t)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
S= *_i32(a,uint32(t)+24)
if S!=0{t=S
goto K
}
goto J
x:h=V
L:Fn447(m,h)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
W= *_i32(a,uint32(h)+12)
if W!=0{goto M
}
N:Y= *_i32(a,uint32(h)+24)
if Y!=0{h=Y
goto L
}
aw= *_i32(a,uint32(c)+4)
if aw!=1{goto j
}
goto y
M:u=W
O:Fn447(m,u)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
X= *_i32(a,uint32(u)+24)
if X!=0{u=X
goto O
}
goto N
B: *(*int32)(unsafe.Add(a,_consts[13]))=1
goto C
}
func Fn1407(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,F,b,u,G,H,I,J,c,K,L,d,N,v,O,j int32
var k,w,x,y,g,z,h,A,B,l,P,Q,e,n,R,S int32
var T,U,o,C,V,f,p,i,W,X,q,r,D,Y,s,Z int32
var aa,E,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am int64
_,_=ac,af
t=0
F=m.G0
b=F-48
m.G0=b
if l2&1!=0{goto f
}
u=27972584
g:G= *_i32(a,uint32(u))
*_i32(a,uint32(b)+44)=G
*_i32(a,uint32(b)+40)=0
H= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
*_i32(a,uint32(b)+36)=b+40
I=Fn11538(m,H,9603051,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto b
}
c= *_i32(a,uint32(b)+44)
K=int32(*_u8(a,uint32(c)+16))
if K&64!=0{goto h
}
d= *_i32(a,uint32(b)+40)
if d==0{e=t
goto c
}
if d!=c{goto i
}
l=d
j:P=int32(*_u8(a,uint32(l)+16))
if P&64==0{e=l
goto c
}
Fn11511(m,2,8548347,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+48
return
f:u=27972648
goto g
a:return
h:Fn11511(m,1,8548347,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
k:ah= *_i32(a,uint32(b)+40)
ai= *_i32(a,uint32(ah)+4)
aj= *_i32(a,uint32(b)+44)
ak= *_i32(a,uint32(aj)+4)
*_i32(a,uint32(b)+16)=ak
*_i32(a,uint32(b)+20)=ai
Fn11514(m,0,2,8759695,b+16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
c:n= *_i32(a,uint32(l0)+16)
R= *_i32(a,uint32(n-16))
if R==0{goto l
}
o= *_i32(a,uint32(n-12))
C= *_i32(a,uint32(b)+44)
V=m.G0
f=V-16
m.G0=f
if o==0{goto d
}
p= *_i32(a,uint32(o)+4)
if p==0{goto m
}
q= *_i32(a,uint32(p))
if q!=0{goto n
}
r=p
o:if e==0{goto d
}
D=Fn11440(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(r))=D
s=0
Fn13253(m,D,s,s,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(r))
E=aa
p:ab= *_i32(a,uint32(C)+4)
*_i32(a,uint32(f)+8)=13
*_i32(a,uint32(f))=e
ac=Fn13286(m,E,ab,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:m.G0=f+16
if l2&1!=0{goto b
}
*_i32(a,uint32(l1)+8)=3
goto b
i:N=int32(*_u8(a,uint32(c)+16))
if N&1!=0{goto q
}
y=d
r:g= *_i32(a,uint32(y)+8)
z=base.B2i32(g==c)
if g==c{h=z
goto e
}
if g!=0{y=g
goto r
}
h=z
e:A=h
s:if A==0{goto k
}
B= *_i32(a,uint32(b)+40)
if B==0{e=t
goto c
}
l=B
goto j
q:v= *_i32(a,uint32(d)+312)
if v==0{goto t
}
O= *_i32(a,uint32(d)+328)
j=O
k=v-1
u:w= *_i32(a,uint32(j))
x=base.B2i32(w==c)
if w==c{h=x
goto e
}
if k!=0{j=j+4
k=k-1
goto u
}
h=x
goto e
t:A=0
goto s
l:S= *_i32(a,uint32(n)+16)
T= *_i32(a,uint32(S)+4)
*_i32(a,uint32(b))=T
Fn13876(m,0,9202913,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
v:ae= *_i32(a,uint32(C)+4)
af=Fn13309(m,q,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
n:if e==0{goto v
}
E=q
goto p
m:i=Fn11435(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(o)+4)=i
X= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(i)+8)=X
am= *(*int64)(unsafe.Add(a,_consts[15]))
*_i64(a,uint32(i))=am
r=i
goto o
}
func Fn1433(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,B,C,d,b,l,D,E,F,G,H,n,o,p,I,J int32
var K,L,e,q,f,N,r,c,O,P,Q,s,R,S,t,T int32
var g,u,v,w,x,U,V,W,X,y,Y,Z,aa,ab,ac,ad int32
var ae,z,h,af,i,ag,A,ah,ai,aj,ak,al,am,an,ao,j int32
var ap,aq,ar,as,at,au,av,aw,ax int32
_,_,_=aj,al,an
k=0
B=m.G0
C=m.G4
if B-C<65536{goto d
}
d=m.G0
b=d+ -64
m.G0=b
l=0
*_i32(a,uint32(b)+60)=l
*_i32(a,uint32(b)+56)=l
D= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(b)+52)=D
E= *_i32(a,uint32(l0)+28)
F= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+28)=F
*_i32(a,uint32(b)+24)=d+ -4
*_i32(a,uint32(b)+20)=d+ -12
*_i32(a,uint32(b)+16)=d+ -8
G=Fn11538(m,E,9602944,d+-48)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto b
}
n= *_i32(a,uint32(b)+60)
if n!=0{goto e
}
e=k
f:q=0
*_i32(a,uint32(b)+48)=q
*_i32(a,uint32(b)+44)=q
f=Fn1795(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if f!=0{goto g
}
r=0
h:c=Fn15365(m,9433393)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if c==0{j=11
goto c
}
P=Fn15578(m,9370927)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(c)+60)=P
s= *_i32(a,uint32(b)+52)
R= *_i32(a,uint32(s)+16)
if R!=0{goto i
}
h=k
j:af= *(*int32)(unsafe.Add(a,_consts[18]))
i=Fn1769(m,l1,af,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
A= *_i32(a,uint32(i)+4)
*_i32(a,uint32(A)+16)=10420576
ah=2
*_u8(a,uint32(A)+24)=uint8(ah)
ai= *_i32(a,uint32(i)+4)
*_i32(a,uint32(ai)+12)=f
if e!=0{goto k
}
l:if h==0{goto b
}
an=Fn15399(m,c,h)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
b:m.G0=b- -64
return
d:base.Wasm_trap_unreachable()
for{}
a:return
e:o= *_i32(a,uint32(n))
p= *_i32(a,uint32(o-16))
if p!=0{L= *_i32(a,uint32(p))
e=L
goto f
}
I= *_i32(a,uint32(o)+16)
J= *_i32(a,uint32(I)+4)
*_i32(a,uint32(b))=J
Fn13876(m,0,9202913,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
g:r=f+8
goto h
c:Fn1428(m,j,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(b)+48)
ar= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[ar].(func(*base.Module,int32))(m,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+44)
au= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[au].(func(*base.Module,int32))(m,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn15366(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn1798(m,f)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
i:S= *_i32(a,uint32(b)+56)
t=Fn1778(m,S,s,d+-16,d+-20)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if t!=0{j=t
goto c
}
g= *_i32(a,uint32(b)+44)
if g==0{goto m
}
u=Fn37997(m,g)
a=m.M
v=0
if v<u{goto n
}
w=v
o:x=w
p:U= *_i32(a,uint32(b)+56)
V=Fn1573(m,r,g,x,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+48)
y=Fn15378(m,c,V,X,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if y==0{j=11
goto c
}
Z= *_i32(a,uint32(b)+48)
aa= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[aa].(func(*base.Module,int32))(m,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+44)
ad= *(*int32)(unsafe.Add(a,_consts[6]))
m.T0[ad].(func(*base.Module,int32))(m,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
z=0
*_i32(a,uint32(b)+44)=z
*_i32(a,uint32(b)+48)=z
h=y
goto j
m:x=0
goto p
n:w=u
goto o
k:aj=Fn1374(m,e,i,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn15399(m,c,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(c)+44)=e
*_i32(a,uint32(e)+32)=c
goto l
}
func Fn2133(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,i,j,k,l,n,o,f,p,q,r,s,t,u int64
var g int64
var v,b,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,h,O,P,Q,R,S int32
_,_,_,_,_,_,_=x,y,A,B,C,E,F
c=0
v=m.G0
b=v+ -64
m.G0=b
w=27975224
d= *(*int64)(unsafe.Add(a,_consts[19]))
*(*int64)(unsafe.Add(a,_consts[19]))=c
x=27975232
e= *(*int64)(unsafe.Add(a,_consts[20]))
*(*int64)(unsafe.Add(a,_consts[20]))=c
y=27975240
z= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=0
A=27975200
i= *(*int64)(unsafe.Add(a,_consts[22]))
*(*int64)(unsafe.Add(a,_consts[22]))=c
B=27975208
j= *(*int64)(unsafe.Add(a,_consts[23]))
*(*int64)(unsafe.Add(a,_consts[23]))=c
C=27975216
k= *(*int64)(unsafe.Add(a,_consts[24]))
*(*int64)(unsafe.Add(a,_consts[24]))=c
D=27975176
l= *(*int64)(unsafe.Add(a,_consts[25]))
*(*int64)(unsafe.Add(a,_consts[25]))=c
E=27975184
n= *(*int64)(unsafe.Add(a,_consts[26]))
*(*int64)(unsafe.Add(a,_consts[26]))=c
F=27975192
o= *(*int64)(unsafe.Add(a,_consts[27]))
*(*int64)(unsafe.Add(a,_consts[27]))=c
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=o
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=l
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=D
*_i32(a,uint32(b)+4)=w
H=Fn11538(m,G,9600970,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto c
}
d:m.G0=b- -64
return
a:return
c:f=32
J= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(J-8))
Fn1973(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(N-8))
O= *(*int32)(unsafe.Add(a,_consts[25]))
if O!=0{goto e
}
R= *_i32(a,uint32(h))
Fn1947(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:p= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[24]))=p
q= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[23]))=q
r= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[22]))=r
s= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[27]))=s
t= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[26]))=t
u= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[25]))=u
*(*int32)(unsafe.Add(a,_consts[21]))=z
g=32
*(*int64)(unsafe.Add(a,_consts[19]))=base.I64_extend_i32_u(base.I32_wrap_i64(d))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(d)>>(uint(f)%64))))<<(uint(g)%64)
*(*int64)(unsafe.Add(a,_consts[20]))=base.I64_extend_i32_u(base.I32_wrap_i64(e))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(e)>>(uint(f)%64))))<<(uint(g)%64)
goto d
e:P= *_i32(a,uint32(h))
Fn1950(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
goto b
}
func Fn2154(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,i,j,k,l,n,o,f,p,q,r,s,t,u int64
var g int64
var v,b,w,x,y,z,A,B,C,D,E,F,G,H,I,J int32
var K,L,N,h,O,P,Q,R,S int32
_,_,_,_,_,_,_=x,y,A,B,C,E,F
c=0
v=m.G0
b=v+ -64
m.G0=b
w=27975224
d= *(*int64)(unsafe.Add(a,_consts[19]))
*(*int64)(unsafe.Add(a,_consts[19]))=c
x=27975232
e= *(*int64)(unsafe.Add(a,_consts[20]))
*(*int64)(unsafe.Add(a,_consts[20]))=c
y=27975240
z= *(*int32)(unsafe.Add(a,_consts[21]))
*(*int32)(unsafe.Add(a,_consts[21]))=0
A=27975200
i= *(*int64)(unsafe.Add(a,_consts[22]))
*(*int64)(unsafe.Add(a,_consts[22]))=c
B=27975208
j= *(*int64)(unsafe.Add(a,_consts[23]))
*(*int64)(unsafe.Add(a,_consts[23]))=c
C=27975216
k= *(*int64)(unsafe.Add(a,_consts[24]))
*(*int64)(unsafe.Add(a,_consts[24]))=c
D=27975176
l= *(*int64)(unsafe.Add(a,_consts[25]))
*(*int64)(unsafe.Add(a,_consts[25]))=c
E=27975184
n= *(*int64)(unsafe.Add(a,_consts[26]))
*(*int64)(unsafe.Add(a,_consts[26]))=c
F=27975192
o= *(*int64)(unsafe.Add(a,_consts[27]))
*(*int64)(unsafe.Add(a,_consts[27]))=c
*_i64(a,uint32(b)+56)=k
*_i64(a,uint32(b)+48)=j
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=o
*_i64(a,uint32(b)+24)=n
*_i64(a,uint32(b)+16)=l
G= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=D
*_i32(a,uint32(b)+4)=w
H=Fn11538(m,G,9600970,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!= -1{goto c
}
d:m.G0=b- -64
return
a:return
c:f=32
J= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(J-8))
Fn1973(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(N-8))
O= *(*int32)(unsafe.Add(a,_consts[25]))
if O!=0{goto e
}
R= *_i32(a,uint32(h))
Fn1948(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:p= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[24]))=p
q= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[23]))=q
r= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[22]))=r
s= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[27]))=s
t= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[26]))=t
u= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[25]))=u
*(*int32)(unsafe.Add(a,_consts[21]))=z
g=32
*(*int64)(unsafe.Add(a,_consts[19]))=base.I64_extend_i32_u(base.I32_wrap_i64(d))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(d)>>(uint(f)%64))))<<(uint(g)%64)
*(*int64)(unsafe.Add(a,_consts[20]))=base.I64_extend_i32_u(base.I32_wrap_i64(e))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(e)>>(uint(f)%64))))<<(uint(g)%64)
goto d
e:P= *_i32(a,uint32(h))
Fn1952(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
goto b
}
func Fn2235(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,Y,b,o,Z,aa,ab,v,ac,ad,ae,af,ag,p,ah,ai int32
var aj,ak,q,al,am,w,an,h,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,e,aA,aB,i,aC,r,aD,x,j,s,aE,y int32
var aF,aG,z,k,A,aH,f,g,B,aI,t,C,D,aJ,E,aK int32
var F,G,H,l,I,n,J,K,L,N,O,P,c,d,Q,R int32
var S,T,U,V,W,X int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int64
_=ax
u=0
Y=m.G0
b=Y-4176
m.G0=b
*_i64(a,uint32(b)+uint32(_consts[28]))=0
*_i32(a,uint32(b)+uint32(_consts[29]))=u
*_i32(a,uint32(b)+uint32(_consts[30]))=u
o=int32(*_u8(a,uint32(l0)+24))
Z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+40)=b+4160
*_i32(a,uint32(b)+36)=b+4164
*_i32(a,uint32(b)+32)=b+4168
aa=Fn11538(m,Z,9600538,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa== -1{goto b
}
if o&255==8{goto h
}
i:ag= *_i32(a,uint32(b)+uint32(_consts[30]))
if ag!=0{goto j
}
w=0
k: *_i32(a,uint32(b)+uint32(_consts[29]))=w
e:an= *_i32(a,uint32(b)+uint32(_consts[28]))
h=Fn2244(m,an)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if h==0{goto l
}
aq= *_i32(a,uint32(b)+uint32(_consts[29]))
ar=Fn2288(m,h,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!= -1{goto m
}
at= *_i32(a,uint32(b)+uint32(_consts[29]))
*_i32(a,uint32(b)+16)=at
Fn10898(m,0,2,9585402,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn2287(m,h)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c:if o&255!=8{goto f
}
aN= *_i64(a,uint32(b+56))
*(*int64)(unsafe.Add(a,_consts[31]))=base.I64_rotl(aN,int64(32))
aw= *(*int32)(unsafe.Add(a,_consts[33]))
if aw!=0{goto f
}
ax=Fn11970(m,0,9059657,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+4176
return
a:return
h:v=b+56
if v!=0{goto n
}
o: *(*int32)(unsafe.Add(a,_consts[31]))=0
*(*int32)(unsafe.Add(a,_consts[32]))=1
ac= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(ac-8))
Fn2287(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(af-8))=0
goto i
n:aL= *(*int64)(unsafe.Add(a,_consts[31]))
*_i64(a,uint32(v))=base.I64_rotl(aL,int64(32))
goto o
m:if o&255==8{goto p
}
e= *(*int32)(unsafe.Add(a,_consts[34]))
aA= *_i32(a,uint32(e)+24)
aB= *_i32(a,uint32(e)+16)
i=Fn11462(m,(aA-int32(uint32(aB^-1)>>30)&1)<<4+56)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i64(a,uint32(i))=0
r=i+8
Fn13598(m,r,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
x=0
*_i32(a,uint32(r)+24)=x
j= *_i32(a,uint32(e)+24)
if j==x{goto d
}
s=i+40
aE=int32(*_u8(a,uint32(e)+19))
if aE&2==0{goto g
}
y= *_i32(a,uint32(e)+216)
if y==0{goto g
}
aF= *(*int32)(unsafe.Add(a,_consts[35]))
aG= *_i32(a,uint32(aF+y))
z=aG
q:k= *_i32(a,uint32(z))
A=k+j<<4
aH=int32(*_u8(a,uint32(e)))
if aH!=1{goto r
}
H=j&3
if H!=0{goto s
}
O=s
P=k
t:if uint32((j-1)&268435455)<3{goto d
}
c=O
d=P
u:aR= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aR
aS= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aS
Q=24
aT= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=aT
R=16
aU= *_i64(a,uint32(d+R))
*_i64(a,uint32(c+R))=aU
S=40
aV= *_i64(a,uint32(d+S))
*_i64(a,uint32(c+S))=aV
T=32
aW= *_i64(a,uint32(d+T))
*_i64(a,uint32(c+T))=aW
U=48
aX= *_i64(a,uint32(d+U))
*_i64(a,uint32(c+U))=aX
V=56
aY= *_i64(a,uint32(d+V))
*_i64(a,uint32(c+V))=aY
W= -64
X=d-W
if X!=A{c=c-W
d=X
goto u
}
d: *_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=r
*_i32(a,uint32(i))=h
goto b
j:p= *_i32(a,uint32(b)+uint32(_consts[29]))
if p==0{goto e
}
ah=int32(*_u8(a,uint32(p)))
if ah==0{goto e
}
ai=Fn10881(m,p)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto c
}
ak= *_i32(a,uint32(b)+uint32(_consts[29]))
q=0
al=Fn10877(m,ak,b- -64,q,q,q)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto c
}
w=b- -64
goto k
l:aM= *_i64(a,uint32(b)+uint32(_consts[28]))
*_i64(a,uint32(b))=aM
Fn10898(m,0,2,9509390,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto c
p:aO= *_i64(a,uint32(b+56))
*(*int64)(unsafe.Add(a,_consts[31]))=base.I64_rotl(aO,int64(32))
az= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(az-8))=h
goto b
g:z=e+32
goto q
r:f=s
g=k
v:B=4
aI= *_i32(a,uint32(g+B))
t= *_i32(a,uint32(g))
C=8
D= *_i32(a,uint32(g+C))
*_i32(a,uint32(f+C))=D
*_i32(a,uint32(f+B))=aI
*_i32(a,uint32(f))=t
if D&65280!=0{goto w
}
x:E=12
aK= *_i32(a,uint32(g+E))
*_i32(a,uint32(f+E))=aK
F=16
G=g+F
if G!=A{f=f+F
g=G
goto v
}
goto d
w:aJ= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aJ+1
goto x
s:l=s
I=H
n=k
y:aP= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=aP
aQ= *_i64(a,uint32(n))
*_i64(a,uint32(l))=aQ
J=16
K=l+J
L=n+J
N=I-1
if N!=0{l=K
I=N
n=L
goto y
}
O=K
P=L
goto t
}
func Fn2504(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,D,q,E,e,F,f,c,G,H,g,I,r,J,j int32
var k,s,t,u,h,v,i,w,K,l,L,N,O,n,P,Q int32
var R,x,S,o,T,U,V,y,W,p,X,Y,Z,z,aa,ab int32
var ac,ad,ae,af,ag int32
var ah,ai,aj,A,B,C int64
d=m.G0
b=d+ -64
m.G0=b
D= *_i32(a,uint32(l0)+28)
if D!=4{goto h
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[36]))
G=int32(*_u8(a,uint32(l0)+56))
if G==8{goto i
}
l=c
j:if l==0{goto k
}
N= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,N+20,0,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:m.G0=b- -64
return
h:q=4
Fn11502(m,q,q)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
F=m.ExcPending
if F==0{goto b
}
a:return
c:n=l0- -64
P=int32(*_u8(a,uint32(l0)+72))
if P==4{goto l
}
Q=Fn11526(m,n,d+-8,2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto e
}
x=0
Fn11503(m,9,2,x,x,n)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
i:if c==0{goto c
}
H= *_i32(a,uint32(f))
g= *_i32(a,uint32(H)+16)
if g==c{goto c
}
I=int32(*_u8(a,uint32(c)+16))
if I&1!=0{goto m
}
u=g
n:h= *_i32(a,uint32(u)+8)
v=base.B2i32(h==c)
if h==c{i=v
goto d
}
if h!=0{u=h
goto n
}
i=v
d:w=i
o:if w!=0{goto c
}
K= *(*int32)(unsafe.Add(a,_consts[36]))
l=K
goto j
m:r= *_i32(a,uint32(g)+312)
if r==0{goto p
}
J= *_i32(a,uint32(g)+328)
j=J
k=r-1
q:s= *_i32(a,uint32(j))
t=base.B2i32(s==c)
if s==c{i=t
goto d
}
if k!=0{j=j+4
k=k-1
goto q
}
i=t
goto d
p:w=0
goto o
k:Fn11503(m,9,1,0,18,f)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
e:o=l0+80
T=int32(*_u8(a,uint32(l0)+88))
if T==4{goto r
}
U=Fn11526(m,o,d+-16,3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto f
}
y=0
Fn11503(m,9,3,y,y,o)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
l:ah= *_i64(a,uint32(n))
*_i64(a,uint32(b)+56)=ah
goto e
f:p=l0+96
X=int32(*_u8(a,uint32(l0)+104))
if X==4{goto s
}
Y=Fn11526(m,p,d+-24,4)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto g
}
z=0
Fn11503(m,9,4,z,z,p)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
r:ai= *_i64(a,uint32(o))
*_i64(a,uint32(b)+48)=ai
goto f
g:A= *_i64(a,uint32(b)+56)
if 256<=uint64(A){goto t
}
B= *_i64(a,uint32(b)+48)
if 256<=uint64(B){goto u
}
C= *_i64(a,uint32(b)+40)
if 256<=uint64(C){goto v
}
ae= *_i32(a,uint32(f))
af= *_i32(a,uint32(ae-8))
ag=Fn2718(m,af,base.I32_wrap_i64(A),base.I32_wrap_i64(B),base.I32_wrap_i64(C),0)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(ag)
goto b
s:aj= *_i64(a,uint32(p))
*_i64(a,uint32(b)+40)=aj
goto g
t: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
u: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,d+-48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
v: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,d+-32)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
goto b
}
func Fn3363(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,v,w,g float64
var x,y,z,b,j,A,B,C,k,l,D,E,F,h,n,G int32
var d,o,H,I,J,e,K,p,L,c,N,O,P,Q,R,S int32
var q,r,T,U,V,W,X,Y,Z,s,t,aa,ab,f,ac,ad int32
var ae,u int32
i=float64(0)
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
b=z-32
m.G0=b
j=0
*_i32(a,uint32(b)+24)=j
Fn3096(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+28)
C=int32(*_u8(a,uint32(l0)+24))
k= *(*int32)(unsafe.Add(a,_consts[37]))
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b)+12)=k
*_i32(a,uint32(b))=b+24
*_i32(a,uint32(b)+8)=b+28
if C==8{goto g
}
l=0
h:D=Fn11539(m,B,l,9241041,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
F= *_i32(a,uint32(b)+24)
h= *_i32(a,uint32(F))
n=h-16
Fn3096(m,n)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d= *_i32(a,uint32(h-8))
if d==0{goto i
}
I= *_i32(a,uint32(b)+28)
J= *_i32(a,uint32(I))
e= *_i32(a,uint32(J-8))
if e==0{goto j
}
c=h-12
if d==e{f=1
goto c
}
N= *_i32(a,uint32(c))
if 0<N{f=1
goto c
}
O=int32(*_u8(a,uint32(d)+140))
if O&1!=0{goto d
}
P= *_i32(a,uint32(d))
Q= *_i32(a,uint32(P)+124)
m.T0[Q].(func(*base.Module,int32,int32))(m,d,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(c))
if 0<S{f=1
goto c
}
q=int32(*_u8(a,uint32(d)+140))
if q&20==4{goto k
}
r= -12
l:T=r&q|1
*_u8(a,uint32(d)+140)=uint8(T)
U= *_i32(a,uint32(c))
if U<=0{goto d
}
f=1
c:ac= *_i32(a,uint32(c))
*(*int32)(unsafe.Add(a,_consts[38]))=ac
ad= *_i32(a,uint32(c))
if 0<ad{goto m
}
if f!=0{goto n
}
u=2
o: *_i32(a,uint32(l1)+8)=u
b:m.G0=b+32
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:l=l0+16
goto h
i:o=0
Fn13876(m,o,8684739,o)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:K=int32(*_u8(a,uint32(l0)+24))
if K==8{goto p
}
p=2
q:Fn11514(m,0,p,9022213,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
p:p=1
goto q
d:v= *_f64(a,uint32(d)+128)
V=int32(*_u8(a,uint32(e)+140))
if V&1==0{goto r
}
s:w= *_f64(a,uint32(e)+128)
g=w
e:f=base.F64_eq(g,v)
goto c
k:r= -10
goto l
r:W= *_i32(a,uint32(e))
X= *_i32(a,uint32(W)+124)
m.T0[X].(func(*base.Module,int32,int32))(m,e,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(c))
if 0<Z{g=i
goto e
}
s=int32(*_u8(a,uint32(e)+140))
if s&20==4{goto t
}
t= -12
u:aa=t&s|1
*_u8(a,uint32(e)+140)=uint8(aa)
ab= *_i32(a,uint32(c))
if 0<ab{g=i
goto e
}
goto s
t:t= -10
goto u
m:Fn3104(m,n,8571482)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:u=3
goto o
}
func Fn3505(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,A,i,B,j,g,C,k,l,D,E,f,n,F,o,p int32
var q,r,s,t,G,u,H,e,d,I,v,J,b,K,L,N int32
var O,P,Q,R,w,S,T,U,x,c,V,W,X,Y,Z,aa int32
var ab,y,z,ac int32
var ad,ae,af,ag int64
_,_=O,Y
h=1
A= *_i32(a,uint32(l0)+28)
if A!=h{goto d
}
g=l0+48
C=int32(*_u8(a,uint32(l0)+56))
if C!=6{goto e
}
E= *_i32(a,uint32(g))
f=E
f:n= *_i32(a,uint32(f)+16)
F=Fn37997(m,f+20)
a=m.M
if n==F{goto g
}
o=1
p=9
h:q=o
r=p
s=g
t=16
i:Fn11503(m,r,q,0,t,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return
g:if n==0{goto j
}
c=Fn11438(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+16)=19
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
W=0
*_u8(a,uint32(c)+39)=uint8(W)
af= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(c)+20)=af
ag= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(c)+28)=ag
X= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(c)+35)=X
Y=Fn13409(m,c,f,1,16)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*_u8(a,uint32(c)+4))
if aa&64!=0{goto b
}
ab= *_i32(a,uint32(c))
y=ab-1
*_i32(a,uint32(c))=y
if y!=0{goto b
}
z=c
k:Fn11415(m,z)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b: *_i32(a,uint32(l1)+8)=3
return
d:i=1
Fn11502(m,i,i)
a=m.M
B=m.ExcPending
if B==0{j=0
q=j
r=h
s=0
t=j
goto i
}
a:return
e:k=1
l=Fn11520(m,g,k)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if l!=0{f=l
goto f
}
o=k
p=9
goto h
j:u=Fn34392(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=Fn37997(m,u)
a=m.M
d=Fn11462(m,(e+28)&-8)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(d)+16)=e
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
v=d+20
if e!=0{goto l
}
m:J=0
*_u8(a,uint32(e+v))=uint8(J)
b=Fn11438(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+16)=19
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
L=0
*_u8(a,uint32(b)+39)=uint8(L)
ad= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+20)=ad
ae= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+28)=ae
N= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(b)+35)=N
O=Fn13409(m,b,d,1,16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(b)+4))
if Q&64!=0{goto c
}
R= *_i32(a,uint32(b))
w=R-1
*_i32(a,uint32(b))=w
if w!=0{goto c
}
Fn11415(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c:T=int32(*_u8(a,uint32(d)+4))
if T&64!=0{goto b
}
U= *_i32(a,uint32(d))
x=U-1
*_i32(a,uint32(d))=x
if x==0{z=d
goto k
}
goto b
l:base.MemoryCopy(m,v,u,e)
goto m
}
func Fn3723(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,x,d,h,i,y,j,z,A,c int32
var e,f,B,C,k,D,E,l,F,G,H,n,I,o,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z,p,aa int32
var ab,q,ac,g,ad,ae,af,ag int32
_,_,_,_,_,_,_,_,_=B,D,F,J,N,Q,S,V,Y
r=m.G0
b=r-48
m.G0=b
*_i32(a,uint32(b)+32)=3
s= *_i32(a,uint32(l0)+28)
t= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b)+20)=t
*_i32(a,uint32(b)+16)=b+36
u=Fn11538(m,s,9242667,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto b
}
w= *_i32(a,uint32(b)+36)
x= *_i32(a,uint32(w))
d=x-24
h= *_i32(a,uint32(d))
if h==0{goto f
}
j=Fn35999(m,h,17,b+32)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if j!=0{g=j
goto c
}
A=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if A==1{goto g
}
h:ab= *_i32(a,uint32(d))
q=Fn36013(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if q==0{goto i
}
g=q
c:ad=Fn35913(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b))=ad
Fn10898(m,0,2,8631912,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
a:return
f:i=0
Fn13876(m,i,9048938,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
i:ag=0
*(*uint8)(unsafe.Add(a,_consts[43]))=uint8(ag)
*_i32(a,uint32(l1)+8)=3
goto b
g:c= *_i32(a,uint32(d))
*_i32(a,uint32(b)+44)=0
e= -36
j: *_i32(a,uint32(b)+40)=0
f= *_i32(a,uint32(e)+uint32(_consts[44]))
B=Fn35998(m,c,f,b+40)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k= *_i32(a,uint32(b)+40)
if k!=0{goto k
}
D=Fn35998(m,0,f,b+40)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l= *_i32(a,uint32(b)+40)
if l==0{goto l
}
F=Fn35999(m,c,f,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+40)
n=H
m:Fn35945(m,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
l:o=e+4
if o!=0{e=o
goto j
}
*_i32(a,uint32(b)+40)=0
J=Fn35998(m,c,24583,b+40)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+40)
if 0<L{goto d
}
N=Fn35998(m,0,24583,b+40)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+40)
if P<=0{goto d
}
Q=Fn35999(m,c,24583,b+40)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d: *_i32(a,uint32(b)+40)=0
S=Fn35998(m,c,24603,b+40)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+40)
if 0<U{goto e
}
V=Fn35998(m,0,24603,b+40)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+40)
if X<=0{goto e
}
Y=Fn35999(m,c,24603,b+40)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e:p=Fn35999(m,c,24591,b+44)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if p!=0{g=p
goto c
}
goto h
k:n=k
goto m
}
func Fn3929(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,u,c,v,b,w,x,y,z,A,h,B,C,D,E,F int32
var f,i,e,G,j,H,I,J,K,k,L,l,n,N,O,o int32
var P,Q,R,p,q,S,T,U,V,r,W,X,Y,s,Z,aa int32
var ab,ac,t,ad,ae,af,d int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap int64
g=0
u=m.G0
c=u-16
m.G0=c
v= *_i32(a,uint32(l0)+84)
b=Fn3780(m,v,72)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if b==0{goto d
}
*_i32(a,uint32(b)+52)=16
*_i32(a,uint32(b)+44)=10
x= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=x
y=Fn3940(m,b,l1,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto e
}
E= *_i32(a,uint32(l1)+16)
if E==l0{goto f
}
f= *_i32(a,uint32(l1)+52)
if f!=37{goto g
}
i=0
h:if 36<uint32(f){goto i
}
e=f*40+21376448
j:if e==0{goto k
}
K= *_i32(a,uint32(l0)+96)
k= *_i32(a,uint32(e)+20)
if 17<=uint32(k){goto l
}
l=e
m:n=Fn3919(m,K,l,k)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if n!=0{p=n
goto c
}
ak= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+8)=ak
al= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c))=al
O= *_i32(a,uint32(b)+16)
o= *_i32(a,uint32(O)+88)
Fn3941(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn3790(m,c+8,o)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn3790(m,c,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=0
b:m.G0=c+16
return d
a:return 0
d:d=g
goto b
e:ag= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+8)=ag
ah= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c))=ah
A= *_i32(a,uint32(b)+16)
h= *_i32(a,uint32(A)+88)
Fn3941(m,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn3790(m,c+8,h)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn3790(m,c,h)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
d=g
goto b
c: *_i32(a,uint32(b)+52)=p
q=56
S= *_i32(a,uint32(l0)+88)
T=Fn3795(m,b+q,l1+q,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto n
}
s= -64
Z= *_i32(a,uint32(l0)+88)
aa=Fn3795(m,b-s,l1-s,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto o
}
ao= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+8)=ao
ap= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c))=ap
ac= *_i32(a,uint32(b)+16)
t= *_i32(a,uint32(ac)+88)
Fn3941(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn3790(m,c+8,t)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn3790(m,c,t)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=0
goto b
f:F= *_i32(a,uint32(l1)+52)
p=F
goto c
g:i=f
goto h
i:e=i
goto j
k:ai= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+8)=ai
aj= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c))=aj
G= *_i32(a,uint32(b)+16)
j= *_i32(a,uint32(G)+88)
Fn3941(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn3790(m,c+8,j)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn3790(m,c,j)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d=0
goto b
l:L= *_i32(a,uint32(e))
l=L
goto m
n:am= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+8)=am
an= *_i64(a,uint32(b)+64)
*_i64(a,uint32(c))=an
V= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(V)+88)
Fn3941(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn3790(m,c+8,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn3790(m,c,r)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d=0
goto b
o:d=b
goto b
}
func Fn4390(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,i,y,z,A,e,f,t,j,B,u,C,ac,D,k,l int32
var E,n,o,F,G,H,I,J,g,K,p,ad,L,N,c,q int32
var O,d,r,ae,af,P,ag,ah,ai,v,aj,w,Q,R,S,T int32
var U,h,V,W,s,X,ak,Y,Z,al,x,aa,ab int32
b= *_i32(a,uint32(l1))
i=int32(*_u8(a,uint32(b)))
y=base.B2i32(i==0)
if i==0{goto h
}
z=l2&255
if i==z{d=b
r=y
goto a
}
A=i
e=b
i:f=A&255
switch f-34{case 0,5:goto j
default:}
if l0!=0{goto k
}
l:g=1
b:K=g
p=e
m:ad=int32(*_u8(a,uint32(p)))
if ad==0{c=p
goto c
}
L=1
N=K-L
if N!=0{K=N
p=p+L
goto m
}
c=g+e
c:q=int32(*_u8(a,uint32(c)))
O=base.B2i32(q==0)
if q==0{d=c
r=O
goto a
}
if q!=z{A=q
e=c
goto i
}
d=c
r=O
a:if r!=0{goto n
}
ah=Fn11472(m,b,d-b)
a=m.M
ai=m.ExcPending
if ai!=0{goto o
}
v=l2&255
aj=int32(*_u8(a,uint32(d)))
if v==aj{goto p
}
ab=d
q: *_i32(a,uint32(l1))=ab
return ah
h:d=b
r=y
goto a
j:t=e+1
j=int32(*_u8(a,uint32(e)+1))
B=base.B2i32(j==0)
if j==0{n=t
o=B
goto d
}
if j==f{n=t
o=B
goto d
}
u=t
C=j
r:if C&255==92{goto s
}
t:D=1
u:k=D+u
l=int32(*_u8(a,uint32(k)))
E=base.B2i32(l==0)
if l==0{n=k
o=E
goto d
}
if l!=f{u=k
C=l
goto r
}
n=k
o=E
d:c=n+(o^1)
goto c
s:ac=int32(*_u8(a,uint32(u)+1))
if ac==f{D=2
goto u
}
goto t
v:J=int32(*_u8(a,uint32(F+f)))
if J==0{c=e
goto c
}
g=J
goto b
k:F= *_i32(a,uint32(l0)+16)
if F!=0{goto v
}
G=2
H= *_i32(a,uint32(l0)+20)
if H&G!=0{g=G
goto b
}
I=4
if H&I!=0{g=I
goto b
}
goto l
n:ae=Fn11471(m,b)
a=m.M
af=m.ExcPending
if af==0{P= *_i32(a,uint32(l1))
ag=Fn37997(m,P)
a=m.M
*_i32(a,uint32(l1))=ag+P
return ae
}
o:return 0
p:w=d
f:if l0!=0{goto w
}
g:h=1
e:V=h+w
W=h
s=w
x:X=0
ak=int32(*_u8(a,uint32(s)))
if ak==X{x=s
aa=X
goto y
}
Y=1
Z=W-Y
if Z!=0{W=Z
s=s+Y
goto x
}
al=int32(*_u8(a,uint32(V)))
x=V
aa=al
y:if aa&255==v{w=x
goto f
}
ab=x
goto q
z:U=int32(*_u8(a,uint32(Q+v)))
if U==0{goto f
}
h=U
goto e
w:Q= *_i32(a,uint32(l0)+16)
if Q!=0{goto z
}
R=2
S= *_i32(a,uint32(l0)+20)
if S&R!=0{h=R
goto e
}
T=4
if S&T!=0{h=T
goto e
}
goto g
goto g
}
func Fn4589(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var o,t,p,q,h,i,f,g,r,e,d,u,v,w,j,k int32
var x,y,z,A,b,a,l,s,n int32
o= *(*int32)(unsafe.Add(c,uint32(l0)))
t= *(*int32)(unsafe.Add(c,uint32(l1)))
p=o+t
if t==0{goto d
}
if l3==0{goto d
}
q=l2
h=o
f:i=h+1
f=int32(*(*int8)(unsafe.Add(c,uint32(h))))
g=f&255
if 0<=f{goto g
}
if g==128{goto h
}
if g!=255{goto i
}
b=63733
a=i
a: *(*int32)(unsafe.Add(c,uint32(q)))=b
l=q+4
if uint32(p)<=uint32(a){s=l
n=a
goto e
}
if uint32(l)<uint32(l2+l3<<2){q=l
h=a
goto f
}
s=l
n=a
e: *(*int32)(unsafe.Add(c,uint32(l0)))=n
*(*int32)(unsafe.Add(c,uint32(l1)))=p-n
return(s-l2)>>2
d:s=l2
n=o
goto e
g:b=g
a=i
goto a
h:b=8364
a=i
goto a
i:r= -1
if uint32(p)<=uint32(i){b=r
a=i
goto a
}
e=h+2
d=int32(*(*uint8)(unsafe.Add(c,uint32(h)+1)))
if d==127{b=r
a=e
goto a
}
if uint32((d+1)&255)<65{b=r
a=e
goto a
}
if 6<=uint32((f+86)&255){goto j
}
if uint32(d)<161{goto b
}
k:if 4294967287<uint32(f){goto l
}
v= -170
m:b=(v+g)*94+d+57183
a=e
goto a
b:w=g*192+d
j=w-24832
if uint32(j)<6443{goto c
}
k=w-24768
if uint32(j)<=7870{goto n
}
if uint32(j)<16698{goto c
}
if uint32(j)<=16702{goto o
}
if 80<uint32(k-24080){goto c
}
z=int32(*(*uint16)(unsafe.Add(c,uint32(k<<1)+uint32(_consts[45]))))
b=z
a=e
goto a
j:if base.B2i32(160<uint32(d))&base.B2i32(4294967288<=uint32(f))!=0{goto k
}
if 6<uint32((f+95)&255){goto b
}
if 160<uint32(d){goto b
}
if base.I32_extend8_s(d)<0{goto p
}
u= -64
q:b=g*96+d+u+43110
a=e
goto a
p:u= -65
goto q
l:v= -242
goto m
c:A=int32(*(*uint16)(unsafe.Add(c,uint32(j<<1)+uint32(_consts[46]))))
b=A
a=e
goto a
n:x=int32(*(*uint16)(unsafe.Add(c,uint32(k<<1)+uint32(_consts[47]))))
b=x
a=e
goto a
o:y=int32(*(*uint16)(unsafe.Add(c,uint32(k<<1)+uint32(_consts[48]))))
b=y
a=e
goto a
}
func Fn4704(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,l,n,x,y,z,A,B,C,q,ab,ac,D,E,r,s int32
var t,F,b,c,e,d,G,H,I,J,K,L,u,ad,ae,N int32
var O,f,P,Q,R,af,ag,ah,v,o,p,S,T,U,V,W int32
var X,w,ai,aj,Y,Z,g,h,aa,i,j int32
k=l1<<1
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(l-n)<uint32(k){goto d
}
r=n
s=l
e:if l1==0{i=r
j=s
goto a
}
t=l0
F=l1
b=r
c=s
e=k+2
f:d= *_i32(a,uint32(t))
if uint32(d)<=65535{goto g
}
if uint32(d)<=1114111{goto h
}
*_i32(a,uint32(l2)+4)=c
*_i32(a,uint32(l2))=b
Fn4757(m,d,3500,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
v=e-4
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(v)<=uint32(o-p){g=p
h=o
goto c
}
S= *_i32(a,uint32(l2)+24)
T=1
U=o-S-20
V=int32(uint32(U)>>(uint(T)%32))
if uint32(v)<uint32(V){goto i
}
W=v
j:X=W+U
w=Fn11479(m,S,T,X,21)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if w==0{i=p
j=o
goto a
}
aj= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=w
Y=20
Z=w+Y
g=Z+(p-aj)-Y
h=Z+X
c:aa=F-1
if aa!=0{t=t+4
F=aa
b=g
c=h
e=e-2
goto f
}
i=g
j=h
a: *_i32(a,uint32(l2)+4)=j
*_i32(a,uint32(l2))=i
return
d:x= *_i32(a,uint32(l2)+24)
y=1
z=l-x-20
A=int32(uint32(z)>>(uint(y)%32))
if uint32(k)<uint32(A){goto k
}
B=k
l:C=B+z
q=Fn11479(m,x,y,C,21)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if q==0{i=n
j=l
goto a
}
ac= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
D=20
E=q+D
r=E+(n-ac)-D
s=C+E
goto e
k:B=A
goto l
b:return
g: *_u16(a,uint32(b))=uint16(d)
g=b+2
h=c
goto c
h:if uint32(c-b)<uint32(e){goto m
}
f=b
P=c
n: *_u8(a,uint32(f)+2)=uint8(d)
Q=int32(uint32(d)>>10)+16320
*_u8(a,uint32(f))=uint8(Q)
R=8
af=int32(uint32(d)>>(uint(R)%32))&3|220
*_u8(a,uint32(f)+3)=uint8(af)
ag=int32(uint32(Q)>>(uint(R)%32))|216
*_u8(a,uint32(f)+1)=uint8(ag)
g=f+4
h=P
goto c
m:G= *_i32(a,uint32(l2)+24)
H=1
I=c-G-20
J=int32(uint32(I)>>(uint(H)%32))
if uint32(e)<uint32(J){goto o
}
K=e
p:L=K+I
u=Fn11479(m,G,H,L,21)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if u==0{i=b
j=c
goto a
}
ae= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
N=20
O=u+N
f=b-ae+O-N
P=O+L
goto n
o:K=J
goto p
i:W=V
goto j
}
func Fn4943(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,N,O,P,Q,u,R,S,T,U,V,c,h,W,v,i int32
var w,e,f,x,X,Y,y,j,z,k,g,Z,A,aa,b,ab int32
var B,ac,ad,ae,af,ag,C,l,ah,ai,aj,ak,D,al,am,an int32
var ao,ap,n,o,aq,p,E,F,q,G,ar,as,at,au,av,r int32
var H,I,s,aw,ax,ay,d,az,aA,J,aB,aC int32
var aD,K,aE,aF,t,aG,aH,aI int64
_,_,_,_,_,_,_=P,T,V,an,aw,ax,aE
L=m.G0
N=m.G4
if L-N<65536{goto h
}
O=m.G0
m.G0=O-32
if 2<=l2{goto i
}
j:Q=int32(*_u8(a,uint32(l0)+12))
if Q==0{goto k
}
V=28089568
c= *_i32(a,uint32(l0)+4)
K= *_i64(a,uint32(c)+8)
if K==0{goto l
}
t=K
m:h= *(*int32)(unsafe.Add(a,_consts[49]))
W= *(*int32)(unsafe.Add(a,_consts[50]))
v= *_i32(a,uint32(h+(W|base.I32_wrap_i64(t))<<2))
if v== -1{goto n
}
i=v+h
w= *_i32(a,uint32(i)+24)
if w==c{k=i
goto c
}
e=i
f=w
o:aG= *_i64(a,uint32(e)+16)
if aG!=t{goto b
}
if f==0{goto b
}
x= *_i32(a,uint32(f)+16)
X= *_i32(a,uint32(c)+16)
if x!=X{goto b
}
Y=Fn37983(m,f+20,c+20,x)
a=m.M
if Y==0{k=e
goto c
}
b:y= *_i32(a,uint32(e)+12)
if y== -1{goto p
}
j=y+h
z= *_i32(a,uint32(j)+24)
if z!=c{e=j
f=z
goto o
}
k=j
c:g=k
d:if g==0{goto e
}
Z= *(*int32)(unsafe.Add(a,_consts[51]))
A= *_i32(a,uint32(g))
aa= *_i32(a,uint32(A)+16)
if Z!=aa{goto e
}
b= *_i32(a,uint32(A)+20)
ab= *_i32(a,uint32(l0))
B= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(B)+864)
ad= *_i32(a,uint32(ac)+176)
m.T0[ad].(func(*base.Module,int32))(m,B)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*(*uint8)(unsafe.Add(a,_consts[52])))
if af!=1{goto f
}
ag= *_i32(a,uint32(l0))
C= *_i32(a,uint32(ag))
l=0
ah= *_i32(a,uint32(C)+864)
ai= *_i32(a,uint32(ah)+208)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32)int32)(m,C,l,l,l)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=1{goto f
}
D= *_i32(a,uint32(l0))
al= *_i32(a,uint32(D)+8)
am= *_i32(a,uint32(al)+12)
an=m.T0[am].(func(*base.Module,int32,int32)int32)(m,D,l1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
q:ax=27985440
aI= *(*int64)(unsafe.Add(a,_consts[53]))
*(*int64)(unsafe.Add(a,_consts[53]))=aI-1
e:ay=0
*_u8(a,uint32(l0)+12)=uint8(ay)
r: *_i32(a,uint32(l0))=0
d= *_i32(a,uint32(l0)+4)
if d!=0{goto s
}
t:aC=m.G0
m.G0=aC+32
return
h:base.Wasm_trap_unreachable()
for{}
i:P=27985424
aD= *(*int64)(unsafe.Add(a,_consts[54]))
*(*int64)(unsafe.Add(a,_consts[54]))=aD-1
goto j
k:u= *_i32(a,uint32(l0))
R= *_i32(a,uint32(u)+8)
S= *_i32(a,uint32(R)+12)
T=m.T0[S].(func(*base.Module,int32,int32)int32)(m,u,l1)
a=m.M
U=m.ExcPending
if U==0{goto r
}
a:return
l:aE=Fn13772(m,c)
a=m.M
aF= *_i64(a,uint32(c)+8)
t=aF
goto m
n:g=0
goto d
p:g=0
goto d
f:ap= *_i32(a,uint32(l0))
n= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+4)
if n<o{goto u
}
p=o- -64
E=n+1
if E<p{goto v
}
F=E
w:q=p+(o^-1+F)&-64
*_i32(a,uint32(b)+4)=q
G= *_i32(a,uint32(b)+8)
ar=int32(*_u8(a,uint32(b)+16))
if ar==1{goto x
}
au=Fn11467(m,G,4,q,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
r=au
y: *_i32(a,uint32(b)+8)=r
H= *_i32(a,uint32(b))
I=H
s=r+H<<2
z: *_i32(a,uint32(b)+12)=s+4
*_i32(a,uint32(b))=I+1
*_i32(a,uint32(s))=ap
aw=27985448
aH= *(*int64)(unsafe.Add(a,_consts[55]))
*(*int64)(unsafe.Add(a,_consts[55]))=aH+1
goto q
u:aq= *_i32(a,uint32(b)+12)
I=n
s=aq
goto z
v:F=p
goto w
x:as=Fn11468(m,G,4,q,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
r=as
goto y
s:az=int32(*_u8(a,uint32(d)+4))
if az&64!=0{goto g
}
aA= *_i32(a,uint32(d))
J=aA-1
*_i32(a,uint32(d))=J
if J!=0{goto g
}
Fn11415(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g: *_i32(a,uint32(l0)+4)=0
goto t
}
func Fn4987(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,r,b,s,t,u,k,v,w,x,g,h,y,z,A,B int32
var C,D,E,l,F,G,H,I,n,c,J,K,o,p,L,N int32
var O,P,Q,d,R,S,f,T,U,e,V,q,W,X,i int32
var Y int64
j=0
r=m.G0
b=r-80
m.G0=b
*_i32(a,uint32(b)+76)=j
s= *_i32(a,uint32(l0)+28)
t=int32(*_u8(a,uint32(l0)+24))
u= *(*int32)(unsafe.Add(a,_consts[56]))
*_i32(a,uint32(b)+52)=u
*_i32(a,uint32(b)+48)=b+76
*_i32(a,uint32(b)+56)=b+72
*_i32(a,uint32(b)+60)=b+68
if t==8{goto e
}
k=j
f:v=Fn11539(m,s,k,8603560,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x= *_i32(a,uint32(b)+76)
g= *_i32(a,uint32(x))
h= *_i32(a,uint32(g-8))
if h==0{goto g
}
B= *_i32(a,uint32(h)+8)
if uint32(B)<=1{goto h
}
l= *_i32(a,uint32(h))
F= *_i32(a,uint32(l))
if F==0{goto i
}
n= *_i32(a,uint32(b)+68)
c=Fn11465(m,2,n,24)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i64(a,uint32(c))=94489280513
*_i32(a,uint32(c)+16)=n<<1
*_i64(a,uint32(c)+8)=0
K= *_i32(a,uint32(l))
o= *_i32(a,uint32(K))
p=c+20
L= *_i32(a,uint32(b)+72)
N= *_i32(a,uint32(b)+68)
O= *_i32(a,uint32(o)+864)
P= *_i32(a,uint32(O)+4)
Y=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int64)(m,o,p,L,N)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d=base.I32_wrap_i64(Y)
*_i32(a,uint32(c)+16)=d
R=int32(*_u8(a,uint32(c)+4))
if R&64!=0{goto c
}
S= *_i32(a,uint32(c))
if S!=1{goto c
}
f=Fn11467(m,c,1,d,24)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f)+16)=d
U= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=U& -513
i=f
d: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=i
b:m.G0=b+80
return
e:k=l0+16
goto f
a:return
g:y= *_i32(a,uint32(g)+16)
z= *_i32(a,uint32(y)+4)
*_i32(a,uint32(b))=z
Fn13876(m,0,9048228,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
h:C= *_i32(a,uint32(g)+16)
D= *_i32(a,uint32(C)+4)
*_i32(a,uint32(b)+16)=D
Fn13876(m,0,9022407,b+16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
i:G= *_i32(a,uint32(g)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(b)+32)=H
Fn13876(m,0,9022407,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
c:e=Fn11462(m,(d+28)&-8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
q=d+1
if q!=0{goto j
}
k:W=int32(*_u8(a,uint32(c)+4))
if W&64!=0{i=e
goto d
}
X= *_i32(a,uint32(c))
*_i32(a,uint32(c))=X-1
i=e
goto d
j:base.MemoryCopy(m,e+20,p,q)
goto k
}
func Fn5211(m*base.Module,l0 int32){a:=m.M
var I,J,K,h,d,i,l,L,j,n,o,p,N,q,r,O int32
var P,Q,R,s,S,T,U,V,t,u,v,w,x,W,y,z int32
var e,A,X,b,B,Y,Z,C,aa,g,ab,ac,D,ad,ae,c int32
var af,ag,ah,E,ai,aj,ak,F,al,G,am,k,f,an,ao,ap int32
var H,aq int32
var ar,as int64
I=m.G0
J=m.G4
if I-J<65536{goto j
}
K=m.G0
m.G0=K-32
h= *_i32(a,uint32(l0)+4)
if h&4194304!=0{goto k
}
v=h
l:if v&4194304!=0{goto m
}
y=l0
z=l0+8
n:e=y
o:A= *_i32(a,uint32(e+4))
if A&4194304!=0{goto p
}
if A&16777216==0{goto c
}
b= *_i32(a,uint32(e))
B= *(*int32)(unsafe.Add(a,_consts[57]))
Y= *_i32(a,uint32(B)+152)
if uint32(b)<uint32(Y){goto e
}
Z= *_i32(a,uint32(B)+156)
if uint32(Z)<=uint32(b){goto e
}
f=b
b: *_i32(a,uint32(e))=f
an= *(*int32)(unsafe.Add(a,_consts[58]))
ao=int32(*_u8(a,uint32(an)+296))
if ao!=0{goto c
}
Fn5205(m,f)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c:H=e+8
if uint32(H)<uint32(z){e=H
goto o
}
aq=m.G0
m.G0=aq+32
return
j:base.Wasm_trap_unreachable()
for{}
k:d= *_i32(a,uint32(l0))
if h&1048576==0{goto q
}
r:O= *_i32(a,uint32(d))
P=Fn5221(m,d,O<<3|4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l0)+4)
s=R& -1048577
*_i32(a,uint32(l0)+4)=s
t=s
u=P
s: *_i32(a,uint32(l0))=u
v=t
goto l
t:S= *_i32(a,uint32(d))
T=Fn5219(m,d,S<<3|4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+4)
t=V
u=T
goto s
q:i= *(*int32)(unsafe.Add(a,_consts[59]))
if i==0{goto d
}
l= *_i32(a,uint32(i)+4)
if l<=0{goto d
}
L= *_i32(a,uint32(i))
j=L
n=l
u:o= *_i32(a,uint32(j))
p= *_i32(a,uint32(o)+12)
if uint32(d)<uint32(p){goto f
}
N= *_i32(a,uint32(o)+4)
if uint32(p+N)<=uint32(d){goto f
}
r=1
v:if r==0{goto t
}
goto r
d:r=0
goto v
f:q=n-1
if q!=0{j=j+4
n=q
goto u
}
goto d
a:return
m:w= *_i32(a,uint32(l0))
x=w+4
W= *_i32(a,uint32(w))
y=x
z=x+W<<3
goto n
p:Fn5211(m,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto c
e:C=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(b),int64(61)))
a=m.M
if C==0{goto w
}
aa= *_i32(a,uint32(C))
g=aa
x:if g!=0{goto y
}
ae= *_i32(a,uint32(b)+16)
c=Fn5221(m,b,ae+21)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(b)+4))
if ag&64!=0{goto g
}
ah= *_i32(a,uint32(b))
E=ah-1
*_i32(a,uint32(b))=E
if E!=0{goto g
}
Fn11415(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g:ar= *_i64(a,uint32(c)+8)
if ar==0{goto z
}
A: *_i32(a,uint32(c))=2
ak= *_i32(a,uint32(c)+4)
F=86
al=int32(*(*uint8)(unsafe.Add(a,_consts[60])))
if al!=0{k=F
goto h
}
G= *(*int32)(unsafe.Add(a,_consts[58]))
if G!=0{goto B
}
i:k=342
h: *_i32(a,uint32(c)+4)=k|ak&512
f=c
goto b
w:g=0
goto x
y:ab=int32(*_u8(a,uint32(b)+4))
if ab&64!=0{f=g
goto b
}
ac= *_i32(a,uint32(b))
D=ac-1
*_i32(a,uint32(b))=D
if D!=0{f=g
goto b
}
Fn11415(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
f=g
goto b
z:aj= *_i32(a,uint32(c)+16)
as=Fn13773(m,c+20,aj)
a=m.M
*_i64(a,uint32(c)+8)=as
goto A
B:am=int32(*_u8(a,uint32(G)+296))
if am!=0{k=F
goto h
}
goto i
goto i
}
func Fn5641(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,d,b,z,A,B,C,D,E,F,G,H,g,I,h,J int32
var i,j,K,k,L,N,O,l,e,P,n,o,Q,R,S,T int32
var U,V,p,q,W,r,s,X,Y,Z,t,c,aa,u,ab,v int32
var ac,ad,w,ae,x,af int32
var y int64
f=0
d=m.G0
b=d+ -64
m.G0=b
*_i32(a,uint32(b)+56)=f
*_i32(a,uint32(b)+52)=f
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+36)=d+ -12
*_i32(a,uint32(b)+32)=d+ -16
A=Fn11534(m,z,8391136,d+-32)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
if A== -1{goto e
}
i= *(*int32)(unsafe.Add(a,_consts[62]))
j=0
Fn10898(m,j,8192,9042920,j)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if i==0{goto f
}
k=i-16
g:L= *_i32(a,uint32(b)+48)
N=Fn10881(m,L+20)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!=0{goto h
}
l= *_i32(a,uint32(k))
e= *_i32(a,uint32(b)+52)
if e!=0{goto i
}
ad= *_i32(a,uint32(b)+48)
w=Fn36696(m,l,ad+20,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if w==0{goto j
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(w)
c:m.G0=b- -64
return
f:x=0
Fn13876(m,x,8505735,x)
a=m.M
af=m.ExcPending
if af==0{goto c
}
b:return
e:C= *_i32(a,uint32(l0)+28)
D= *(*int32)(unsafe.Add(a,_consts[61]))
*_i32(a,uint32(b)+20)=D
*_i32(a,uint32(b)+16)=d+ -8
*_i32(a,uint32(b)+24)=d+ -16
*_i32(a,uint32(b)+28)=d+ -12
E=Fn11538(m,C,8391135,d+-48)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if E== -1{goto c
}
G= *_i32(a,uint32(b)+56)
H= *_i32(a,uint32(G))
g=H-16
I= *_i32(a,uint32(g))
if I!=0{k=g
goto g
}
h=0
Fn13876(m,h,9048978,h)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto c
h: *_i32(a,uint32(l1)+8)=2
goto c
i:P=int32(*_u8(a,uint32(e)+8))
switch P-4{case 0:goto k
default:case 2:goto l
}
p=int32(*_u8(a,uint32(e)+8))
if p==10{goto m
}
r=e
s=p
n:switch s&255-2{case 0:goto o
case 1:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8,9,13,15:goto w
case 10:goto x
case 11:goto y
case 12:goto z
case 14:goto A
case 16:goto B
case 17:goto C
default:t=8793884
}
D:c=t
a: *_i32(a,uint32(b))=c
Fn13878(m,8752249,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
goto c
d:ab= *_i32(a,uint32(b)+48)
v=Fn36696(m,l,ab+20,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if v==0{goto E
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(v)
goto c
F:u=base.I32_wrap_i64(y)
goto d
k:y= *_i64(a,uint32(e))
if 0<=y{goto F
}
Fn13880(m,9047217,0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto c
l:n= *_i32(a,uint32(e))
o=n+20
Q=Fn37980(m,o,d+-4,10)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S= *_i32(a,uint32(b)+60)
T= *_i32(a,uint32(n)+16)
if S==o+T{u=Q
goto d
}
Fn13880(m,9047217,0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
goto c
B:t=8787396
goto D
p:c=8879606
goto a
o:c=8905609
goto a
w:base.Wasm_trap_unreachable()
for{}
C:c=8524527
goto a
A:c=9023364
goto a
z:c=9017202
goto a
t:c=8423666
goto a
y:c=8952703
goto a
x:c=8952984
goto a
v:c=8987399
goto a
s:c=8850815
goto a
r:c=8524692
goto a
q:c=8482294
goto a
u:X= *_i32(a,uint32(r))
Y= *_i32(a,uint32(X)+16)
Z= *_i32(a,uint32(Y)+4)
c=Z+20
goto a
m:q= *_i32(a,uint32(e))
W=int32(*_u8(a,uint32(q)+16))
r=q+8
s=W
goto n
E: *_i32(a,uint32(l1)+8)=2
goto c
j: *_i32(a,uint32(l1)+8)=2
goto c
}
func Fn5649(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,k,O,P,u,Q,R,f,b,S,T,g,U,v,V,l int32
var n,w,x,y,h,z,i,A,W,o,X,Y,Z,p,aa,ab int32
var B,ac,ad,ae,C,af,D,E,ag,F,G,H,ah,ai,I,j int32
var q,aj,c,e,ak,al,J,am,an,K,r,ao,ap,aq,s,ar int32
var as,at,L,d,N,au int32
_=ap
t= *_i32(a,uint32(l0)+28)
if t!=2{goto h
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[61]))
S=int32(*_u8(a,uint32(l0)+56))
if S==8{goto i
}
o=b
j:if o==0{goto k
}
Y= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,Y+20,0,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
l:N=0
Fn13876(m,N,8505735,N)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return
e:q=I+20
aj=m.G0
c=aj-144
m.G0=c
e= -1
if j==0{d=e
goto b
}
if q==0{d=e
goto b
}
ak= *_i32(a,uint32(j)+256)
if ak!=0{d=e
goto b
}
al=Fn37990(m,q,8696961)
a=m.M
if al==0{goto m
}
r=q
n:ao=Fn37997(m,r)
a=m.M
if uint32(ao-101)<4294967167{d=e
goto b
}
*_i32(a,uint32(c))=r
ap=Fn36869(m,c+16,26626064,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
s=Fn36649(m,j,c+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if s==0{d=e
goto b
}
as= *_i32(a,uint32(s)+28)
Fn36628(m,s)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=1{goto o
}
L=0
p:d=L
b:m.G0=c+144
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(d)
return
f:G= *(*int32)(unsafe.Add(a,_consts[62]))
H=0
Fn10898(m,H,8192,9042920,H)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if G==0{goto l
}
ai= *_i32(a,uint32(G-16))
I=F
j=ai
goto e
g:af= *_i32(a,uint32(f))
D= *_i32(a,uint32(af-16))
if D!=0{I=C
j=D
goto e
}
E=0
Fn13876(m,E,9048978,E)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return
q:Fn11502(m,1,2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return
h:if t!=1{goto q
}
k=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto r
}
u=Fn11520(m,k,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if u!=0{F=u
goto f
}
Fn11503(m,9,1,0,4,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
r:P= *_i32(a,uint32(k))
F=P
goto f
a:return
c:p=l0- -64
aa=int32(*_u8(a,uint32(l0)+72))
if aa==6{goto s
}
B=Fn11520(m,p,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if B!=0{C=B
goto g
}
Fn11503(m,9,2,0,4,p)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return
i:if b==0{goto c
}
T= *_i32(a,uint32(f))
g= *_i32(a,uint32(T)+16)
if g==b{goto c
}
U=int32(*_u8(a,uint32(b)+16))
if U&1!=0{goto t
}
y=g
u:h= *_i32(a,uint32(y)+8)
z=base.B2i32(h==b)
if h==b{i=z
goto d
}
if h!=0{y=h
goto u
}
i=z
d:A=i
v:if A!=0{goto c
}
W= *(*int32)(unsafe.Add(a,_consts[61]))
o=W
goto j
t:v= *_i32(a,uint32(g)+312)
if v==0{goto w
}
V= *_i32(a,uint32(g)+328)
l=V
n=v-1
x:w= *_i32(a,uint32(l))
x=base.B2i32(w==b)
if w==b{i=x
goto d
}
if n!=0{l=l+4
n=n-1
goto x
}
i=x
goto d
w:A=0
goto v
k:Fn11503(m,9,1,0,18,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return
s:ab= *_i32(a,uint32(p))
C=ab
goto g
m:J=Fn36857(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if 41<uint32(J){goto y
}
an= *_i32(a,uint32(J<<3)+uint32(_consts[63]))
K=an
z:r=K
goto n
y:K=9844351
goto z
o:L= -1
goto p
}
func Fn5652(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,e,q,j,L,N,r,O,P,f,b,Q,R,g,S,s int32
var T,k,l,t,u,v,h,w,i,x,U,n,V,W,X,o int32
var Y,Z,y,aa,ab,ac,z,ad,A,B,ae,C,D,E,af,ag int32
var d,F,G,ah,ai,aj,ak,al,p,c,am,an,H,ao,I,J int32
var ap,aq int32
K=m.G0
e=K-16
m.G0=e
q= *_i32(a,uint32(l0)+28)
if q!=2{goto j
}
f=l0+48
b= *(*int32)(unsafe.Add(a,_consts[61]))
Q=int32(*_u8(a,uint32(l0)+56))
if Q==8{goto k
}
n=b
l:if n==0{goto m
}
W= *_i32(a,uint32(n)+4)
Fn11503(m,3,1,W+20,0,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=e+16
return
n: *_i32(a,uint32(l1)+8)=3
goto b
c: *_i32(a,uint32(l1)+8)=2
goto b
o:Fn11415(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
p:J=0
Fn13876(m,J,8505735,J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
f:G=F+20
ah=Fn37997(m,G)
a=m.M
ai=Fn36659(m,d,G,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if 0<ai{goto n
}
if d==0{goto q
}
ak= *_i32(a,uint32(d)+892)
if ak==0{goto r
}
al= *_i32(a,uint32(d)+884)
p=al
g:c=Fn5583(m,p)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(e))=c+20
Fn10898(m,0,2,8628983,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
H= *_i32(a,uint32(c)+4)
if H&64!=0{goto c
}
ao= *_i32(a,uint32(c))
I=ao-1
*_i32(a,uint32(c))=I
if I!=0{goto c
}
if H&128==0{goto o
}
Fn38023(m,c)
a=m.M
*_i32(a,uint32(l1)+8)=2
goto b
h:D= *(*int32)(unsafe.Add(a,_consts[62]))
E=0
Fn10898(m,E,8192,9042920,E)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if D==0{goto p
}
ag= *_i32(a,uint32(D-16))
d=ag
F=C
goto f
i:ad= *_i32(a,uint32(f))
A= *_i32(a,uint32(ad-16))
if A!=0{d=A
F=z
goto f
}
B=0
Fn13876(m,B,9048978,B)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
s:Fn11502(m,1,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
j:if q!=1{goto s
}
j=l0+48
L=int32(*_u8(a,uint32(l0)+56))
if L==6{goto t
}
r=Fn11520(m,j,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if r!=0{C=r
goto h
}
Fn11503(m,9,1,0,4,j)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
t:N= *_i32(a,uint32(j))
C=N
goto h
a:return
d:o=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y==6{goto u
}
y=Fn11520(m,o,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if y!=0{z=y
goto i
}
Fn11503(m,9,2,0,4,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
k:if b==0{goto d
}
R= *_i32(a,uint32(f))
g= *_i32(a,uint32(R)+16)
if g==b{goto d
}
S=int32(*_u8(a,uint32(b)+16))
if S&1!=0{goto v
}
v=g
w:h= *_i32(a,uint32(v)+8)
w=base.B2i32(h==b)
if h==b{i=w
goto e
}
if h!=0{v=h
goto w
}
i=w
e:x=i
x:if x!=0{goto d
}
U= *(*int32)(unsafe.Add(a,_consts[61]))
n=U
goto l
v:s= *_i32(a,uint32(g)+312)
if s==0{goto y
}
T= *_i32(a,uint32(g)+328)
k=T
l=s-1
z:t= *_i32(a,uint32(k))
u=base.B2i32(t==b)
if t==b{i=u
goto e
}
if l!=0{k=k+4
l=l-1
goto z
}
i=u
goto e
y:x=0
goto x
m:Fn11503(m,9,1,0,18,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
u:Z= *_i32(a,uint32(o))
z=Z
goto i
q:p=9775526
goto g
r:p=9722635
goto g
}
func Fn5885(m*base.Module,l0 int32)int32{a:=m.M
var c,ah,F,g,ai,j,G,aj,ak,k,al,H,e,f,am,t int32
var an,I,ao,J,ap,h,K,aq,L,ar,as,at,b,au,N,d int32
var u,av,O,v,P,l,n,Q,aw,ax,R,w,S,x,o,ay int32
var T,y,az,U,z,V,p,q,W,aA,aB,X,A,Y,B,r int32
var Z,s,aa,aC,ab,C,ac,aD,ad,ae,aE,i int32
var af,aF,aG,D,aH,ag,aI,aJ,E,aK int64
_,_=aF,aI
c= *_i32(a,uint32(l0)+108)
ah=int32(*_u8(a,uint32(c)+20))
if ah==47{goto l
}
ak= *_i32(a,uint32(l0)+48)
k=ak+20
al=Fn37997(m,k)
a=m.M
H=Fn37984(m,k,47,al+1)
a=m.M
if H!=0{goto m
}
as=int32(*_u8(a,uint32(c)+4))
if as&64==0{goto n
}
o:b=c
c:au= *_i32(a,uint32(l0)+104)
N=au+40
d= *_i32(a,uint32(l0)+108)
af= *_i64(a,uint32(d)+8)
if af==0{goto p
}
D=af
q:u= *_i32(a,uint32(N)+16)
av= *_i32(a,uint32(N)+12)
O= *_i32(a,uint32(u+(av|base.I32_wrap_i64(D))<<2))
if O== -1{goto r
}
v=O+u
P= *_i32(a,uint32(v)+24)
if P==d{x=v
goto f
}
l=v
n=P
s:aH= *_i64(a,uint32(l)+16)
if aH!=D{goto d
}
if n==0{goto d
}
Q= *_i32(a,uint32(n)+16)
aw= *_i32(a,uint32(d)+16)
if Q!=aw{goto d
}
ax=Fn37983(m,n+20,d+20,Q)
a=m.M
if ax==0{x=l
goto f
}
d:R= *_i32(a,uint32(l)+12)
if R== -1{goto t
}
w=R+u
S= *_i32(a,uint32(w)+24)
if S!=d{l=w
n=S
goto s
}
x=w
f:o=x
g:if o==0{goto u
}
Z=o
v:s= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(b)+4)
if aa&64!=0{i=s
goto a
}
aC= *_i32(a,uint32(b))
ab=aC-1
*_i32(a,uint32(b))=ab
if ab!=0{i=s
goto a
}
if aa&128==0{ae=s
goto h
}
Fn38023(m,b)
a=m.M
return s
l:F= *_i32(a,uint32(c)+16)
g=Fn11462(m,(F+27)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
j=F-1
*_i32(a,uint32(g)+16)=j
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
G=g+20
if j!=0{goto w
}
x:aj=0
*_u8(a,uint32(j+G))=uint8(aj)
b=g
goto c
b:return 0
w:base.MemoryCopy(m,G,c+21,j)
goto x
m:e=H-k
f=Fn11462(m,(e+28)&-8)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
t=f+20
if e!=0{goto y
}
z:an=0
*_u8(a,uint32(e+t))=uint8(an)
I= *_i32(a,uint32(l0)+108)
ao= *_i32(a,uint32(I)+16)
J=Fn13786(m,t,e,9440401,1,I+20,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
h= *_i32(a,uint32(l0)+48)
K= *_i32(a,uint32(h)+4)
if K&64!=0{goto i
}
aq= *_i32(a,uint32(h))
L=aq-1
*_i32(a,uint32(h))=L
if L!=0{goto i
}
if K&128!=0{goto A
}
Fn11415(m,h)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
i: *_i32(a,uint32(l0)+48)=f
b=J
goto c
y:base.MemoryCopy(m,t,k,e)
goto z
A:Fn38023(m,h)
a=m.M
*_i32(a,uint32(l0)+48)=f
b=J
goto c
n:at= *_i32(a,uint32(c))
*_i32(a,uint32(c))=at+1
goto o
a:return i
h:Fn11415(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
i=ae
goto a
B:C=0
ac= *_i32(a,uint32(b)+4)
if ac&64!=0{i=C
goto a
}
aD= *_i32(a,uint32(b))
ad=aD-1
*_i32(a,uint32(b))=ad
if ad!=0{i=C
goto a
}
if ac&128==0{ae=C
goto h
}
Fn38023(m,b)
a=m.M
return 0
p:aF=Fn13772(m,d)
a=m.M
aG= *_i64(a,uint32(d)+8)
D=aG
goto q
r:o=0
goto g
t:o=0
goto g
u:ay= *_i32(a,uint32(l0)+104)
T=ay+40
ag= *_i64(a,uint32(b)+8)
if ag==0{goto C
}
E=ag
D:y= *_i32(a,uint32(T)+16)
az= *_i32(a,uint32(T)+12)
U= *_i32(a,uint32(y+(az|base.I32_wrap_i64(E))<<2))
if U== -1{goto E
}
z=U+y
V= *_i32(a,uint32(z)+24)
if V==b{B=z
goto j
}
p=z
q=V
F:aK= *_i64(a,uint32(p)+16)
if aK!=E{goto e
}
if q==0{goto e
}
W= *_i32(a,uint32(q)+16)
aA= *_i32(a,uint32(b)+16)
if W!=aA{goto e
}
aB=Fn37983(m,q+20,b+20,W)
a=m.M
if aB==0{B=p
goto j
}
e:X= *_i32(a,uint32(p)+12)
if X== -1{goto G
}
A=X+y
Y= *_i32(a,uint32(A)+24)
if Y!=b{p=A
q=Y
goto F
}
B=A
j:r=B
k:if r==0{goto B
}
Z=r
goto v
C:aI=Fn13772(m,b)
a=m.M
aJ= *_i64(a,uint32(b)+8)
E=aJ
goto D
E:r=0
goto k
G:r=0
goto k
}
func Fn7378(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,b,o,p,q,i,r,s,t,u,v,w,x,y,z,c int32
var j,f,A,g,B,k,C,D,E,F,G,d,h,H,I,l int32
var J,K,e,L,N int32
_,_=s,x
n=m.G0
b=n-304
m.G0=b
*_i32(a,uint32(b)+44)=0
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
p=Fn11538(m,o,9602890,b+32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p== -1{goto b
}
i= *_i32(a,uint32(b)+44)
if i==0{goto c
}
r= *(*int32)(unsafe.Add(a,_consts[65]))
if r==2{goto f
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if v!=1{goto c
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
if w&1==0{goto c
}
*_i32(a,uint32(b)+16)=9314381
x=Fn11088(m,b+48,256,8485267,b+16)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn7365(m,b+48)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+304
return
a:return
c:c= *(*int32)(unsafe.Add(a,_consts[64]))
if c!=0{goto h
}
*_i32(a,uint32(l1)+8)=6
G= *(*int32)(unsafe.Add(a,_consts[16]))
*_i32(a,uint32(l1))=G
d=i
d:if d==0{goto b
}
h= *(*int32)(unsafe.Add(a,_consts[64]))
if h==0{e=d
goto e
}
H=int32(*_u8(a,uint32(h)+4))
if H&64!=0{e=d
goto e
}
I= *_i32(a,uint32(h))
l=I-1
*_i32(a,uint32(h))=l
if l!=0{e=d
goto e
}
Fn11415(m,h)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+44)
e=K
e:L=int32(*_u8(a,uint32(e)+4))
if L&64==0{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[64]))=e
goto b
f: *_i32(a,uint32(b))=9314381
s=Fn11088(m,b+48,256,8875609,b)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn7367(m,2,b+48)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
goto g
h:j=c+20
f=Fn37997(m,j)
a=m.M
A= *_i32(a,uint32(c)+16)
if f!=A{goto k
}
*_i32(a,uint32(l1))=c
E=int32(*_u8(a,uint32(c)+4))
if E&64!=0{goto l
}
F= *_i32(a,uint32(c))
*_i32(a,uint32(c))=F+1
*_i32(a,uint32(l1)+8)=262
d=i
goto d
k:g=Fn11462(m,(f+28)&-8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
k=g+20
if f!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
C=0
*_u8(a,uint32(k+f))=uint8(C)
D= *_i32(a,uint32(b)+44)
d=D
goto d
m:base.MemoryCopy(m,k,j,f)
goto n
l: *_i32(a,uint32(l1)+8)=6
d=i
goto d
i:N= *_i32(a,uint32(e))
*_i32(a,uint32(e))=N+1
goto j
}
func Fn7863(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aF,cB,c,j,aG,aH,cC,B,d,f,cD,i,aI,ab,aJ,cE int32
var aK,C,r,aL,cF,ac,aM,aN,aO,D,cG,aP,aQ,ad,aR,cH int32
var aS,E,s,aT,cI,ae,aU,aV,aW,F,cJ,aX,aY,af,aZ,cK int32
var a0,G,t,a1,cL,ag,a2,a3,a4,H,cM,a5,a6,ah,a7,cN int32
var a8,I,u,a9,cO,ai,ba,bb,bc,cP,bd,cQ,be,h,k,aj int32
var l,bf,bg,bh,bi,ak,bj,bk,bl,al,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,bw,bx,by,bz,bA,J,K,am,L,an,bB,bC int32
var cR,ao,bD,bE,v,N,O,ap,bF,aq,bG,bH,bI,bJ,bK,n int32
var P,bL,e,cS,bM,cT,bN,cU,bO,cV,bP,cW,bQ,cX,bR,cY int32
var bS,cZ,c0,bT,bU,bV,g,bW,ar,bX,c1,bY,Q,w,bZ,c2 int32
var as,b0,b1,b2,R,c3,b3,b4,at,b5,c4,b6,S,x,b7,c5 int32
var au,b8,b9,ca,T,c6,cb,cc,av,cd,c7,ce,U,y,cf,c8 int32
var aw,cg,ch,ci,V,c9,cj,ck,ax,cl,da,cm,W,z,cn,db int32
var ay,co,cp,cq,dc,b,o,dd,de,p,az,aA,q,df,dg,aB int32
var cr,dh,di,dj,aC,dk,cs,X,ct,dl,cu,Y,cv,dm,Z,dn int32
var do,aD,dp,dq,cw,dr,aa,cx,ds,dt,du,cy,A int32
var dv,dw,aE,dx,dy,cz,cA int64
_,_,_,_,_,_,_,_,_=cF,cI,cL,cO,c2,c5,c8,db,dd
aF=0
cB=m.G0
c=cB-96
m.G0=c
*_i32(a,uint32(c)+44)=aF
j=l1+20
aG=37
aH=Fn37989(m,j,aG)
a=m.M
cC=int32(*_u8(a,uint32(aH)))
if cC==aG{goto n
}
B=aF
o:d=c+80
f=0
cD=m.G0
i=cD-16
switch int32(1){case 0:goto p
case 1:goto q
default:}
*(*int32)(unsafe.Add(a,_consts[5]))=5
o= -1
b:if o!=0{goto r
}
aE=0
*_i64(a,uint32(c)+72)=aE
*_i64(a,uint32(c)+64)=aE
*_i64(a,uint32(c)+56)=aE
*_i64(a,uint32(c)+48)=8589934632
dd=Fn14053(m,j,0,c+48,c+44)
a=m.M
de=m.ExcPending
if de!=0{goto c
}
p= *_i32(a,uint32(c)+44)
if p==0{goto s
}
di= *_i32(a,uint32(p)+4)
if di==2{goto t
}
u:aC=0
Fn10898(m,aC,2,8512538,aC)
a=m.M
dk=m.ExcPending
if dk!=0{goto c
}
cs= *_i32(a,uint32(c)+44)
if cs!=0{goto v
}
w:A=aC
d:m.G0=c+96
return A
n:B=aH
goto o
g:if B!=0{goto x
}
y:A=1
goto d
a:o=b
goto b
q:bd=int32(*_u8(a,uint32(j)))
if bd==58{goto z
}
be=j
A:h=0
k=be
aj=bd
l= -1
B:bf=0
if base.B2i32(aj&255==58)&base.B2i32(l<bf)==bf{goto C
}
al=1
bm=0
*_u16(a,uint32(i|h&7<<(uint(al)%32)))=uint16(bm)
bn=k+al
bo=int32(*_u8(a,uint32(k)+1))
if bo==bm{goto D
}
if h!=7{bT=bo
bU=bn
bV=h
goto h
}
E:o=0
goto b
p:aI=int32(*_i8(a,uint32(j)))
ab=aI-48
if 9<uint32(ab){b=f
goto a
}
aJ=int32(*_i8(a,uint32(j)+1))
if 9<uint32(aJ-48){goto F
}
if aI==48{b=f
goto a
}
cE=int32(*_i8(a,uint32(j)+2))
aK=48
C=cE-aK
r=10
aL=ab*r+aJ-aK
cF=base.B2i32(uint32(C)<uint32(r))
if uint32(C)<uint32(r){goto G
}
ac=aL
H:if 255<uint32(ac){b=f
goto a
}
if uint32(C)<uint32(r){goto I
}
aM=2
J:aN=ac
aO=aM
K: *_u8(a,uint32(d))=uint8(aN)
D=j+aO
cG=int32(*_u8(a,uint32(D)))
if cG!=46{b=f
goto a
}
aP=D+1
aQ=int32(*_i8(a,uint32(aP)))
ad=aQ-48
if 9<uint32(ad){b=f
goto a
}
aR=int32(*_i8(a,uint32(D)+2))
if 9<uint32(aR-48){goto L
}
if aQ==48{b=f
goto a
}
cH=int32(*_i8(a,uint32(D)+3))
aS=48
E=cH-aS
s=10
aT=ad*s+aR-aS
cI=base.B2i32(uint32(E)<uint32(s))
if uint32(E)<uint32(s){goto M
}
ae=aT
N:if 255<uint32(ae){b=f
goto a
}
if uint32(E)<uint32(s){goto O
}
aU=2
P:aV=ae
aW=aU
Q: *_u8(a,uint32(d)+1)=uint8(aV)
F=aW+aP
cJ=int32(*_u8(a,uint32(F)))
if cJ!=46{b=f
goto a
}
aX=F+1
aY=int32(*_i8(a,uint32(aX)))
af=aY-48
if 9<uint32(af){b=f
goto a
}
aZ=int32(*_i8(a,uint32(F)+2))
if 9<uint32(aZ-48){goto R
}
if aY==48{b=f
goto a
}
cK=int32(*_i8(a,uint32(F)+3))
a0=48
G=cK-a0
t=10
a1=af*t+aZ-a0
cL=base.B2i32(uint32(G)<uint32(t))
if uint32(G)<uint32(t){goto S
}
ag=a1
T:if 255<uint32(ag){b=f
goto a
}
if uint32(G)<uint32(t){goto U
}
a2=2
V:a3=ag
a4=a2
W: *_u8(a,uint32(d)+2)=uint8(a3)
H=a4+aX
cM=int32(*_u8(a,uint32(H)))
if cM!=46{b=f
goto a
}
a5=H+1
a6=int32(*_i8(a,uint32(a5)))
ah=a6-48
if 9<uint32(ah){b=f
goto a
}
a7=int32(*_i8(a,uint32(H)+2))
if uint32(a7-48)<=9{goto X
}
bb=ah
bc=1
Y: *_u8(a,uint32(d)+3)=uint8(bb)
cP=int32(*_u8(a,uint32(a5+bc)))
o=base.B2i32(cP==0)
goto b
F:aN=ab
aO=1
goto K
G:ac=C+aL*r
goto H
I:aM=3
goto J
L:aV=ad
aW=1
goto Q
M:ae=E+aT*s
goto N
O:aU=3
goto P
R:a3=af
a4=1
goto W
S:ag=G+a1*t
goto T
U:a2=3
goto V
X:if a6==48{b=f
goto a
}
cN=int32(*_i8(a,uint32(H)+3))
a8=48
I=cN-a8
u=10
a9=ah*u+a7-a8
cO=base.B2i32(uint32(I)<uint32(u))
if uint32(I)<uint32(u){goto Z
}
ai=a9
aa:if 255<uint32(ai){b=f
goto a
}
if uint32(I)<uint32(u){goto ab
}
ba=2
ac:bb=ai
bc=ba
goto Y
Z:ai=I+a9*u
goto aa
ab:ba=3
goto ac
z:cQ=int32(*_u8(a,uint32(j)+1))
if cQ==58{be=l1+21
goto A
}
o=0
goto b
ad:g=0
bW=int32(*_i8(a,uint32(n)))
ar=bW-48
if 9<uint32(ar){b=g
goto a
}
bX=int32(*_i8(a,uint32(n)+1))
if 9<uint32(bX-48){goto ae
}
if bW==48{b=g
goto a
}
c1=int32(*_i8(a,uint32(n)+2))
bY=48
Q=c1-bY
w=10
bZ=ar*w+bX-bY
c2=base.B2i32(uint32(Q)<uint32(w))
if uint32(Q)<uint32(w){goto af
}
as=bZ
ag:if 255<uint32(as){b=g
goto a
}
if uint32(Q)<uint32(w){goto ah
}
b0=2
ai:b1=as
b2=b0
aj: *_u8(a,uint32(d)+12)=uint8(b1)
R=n+b2
c3=int32(*_u8(a,uint32(R)))
if c3!=46{b=g
goto a
}
b3=R+1
b4=int32(*_i8(a,uint32(b3)))
at=b4-48
if 9<uint32(at){b=g
goto a
}
b5=int32(*_i8(a,uint32(R)+2))
if 9<uint32(b5-48){goto ak
}
if b4==48{b=g
goto a
}
c4=int32(*_i8(a,uint32(R)+3))
b6=48
S=c4-b6
x=10
b7=at*x+b5-b6
c5=base.B2i32(uint32(S)<uint32(x))
if uint32(S)<uint32(x){goto al
}
au=b7
am:if 255<uint32(au){b=g
goto a
}
if uint32(S)<uint32(x){goto an
}
b8=2
ao:b9=au
ca=b8
ap: *_u8(a,uint32(d)+13)=uint8(b9)
T=ca+b3
c6=int32(*_u8(a,uint32(T)))
if c6!=46{b=g
goto a
}
cb=T+1
cc=int32(*_i8(a,uint32(cb)))
av=cc-48
if 9<uint32(av){b=g
goto a
}
cd=int32(*_i8(a,uint32(T)+2))
if 9<uint32(cd-48){goto aq
}
if cc==48{b=g
goto a
}
c7=int32(*_i8(a,uint32(T)+3))
ce=48
U=c7-ce
y=10
cf=av*y+cd-ce
c8=base.B2i32(uint32(U)<uint32(y))
if uint32(U)<uint32(y){goto ar
}
aw=cf
as:if 255<uint32(aw){b=g
goto a
}
if uint32(U)<uint32(y){goto at
}
cg=2
au:ch=aw
ci=cg
av: *_u8(a,uint32(d)+14)=uint8(ch)
V=ci+cb
c9=int32(*_u8(a,uint32(V)))
if c9!=46{b=g
goto a
}
cj=V+1
ck=int32(*_i8(a,uint32(cj)))
ax=ck-48
if 9<uint32(ax){b=g
goto a
}
cl=int32(*_i8(a,uint32(V)+2))
if uint32(cl-48)<=9{goto aw
}
cp=ax
cq=1
ax: *_u8(a,uint32(d)+15)=uint8(cp)
dc=int32(*_u8(a,uint32(cj+cq)))
b=base.B2i32(dc==0)
goto a
h:h=h+1
k=bU
aj=bT
l=bV
goto B
ay:c0=int32(*_u8(a,uint32(am)+1))
bT=c0
bU=am+1
bV=l
goto h
e:bL=int32(*_u16(a,uint32(i)))
e=8
cS=bL<<(uint(e)%32)|int32(uint32(bL)>>(uint(e)%32))
*_u16(a,uint32(d))=uint16(cS)
bM=int32(*_u16(a,uint32(i)+2))
cT=bM<<(uint(e)%32)|int32(uint32(bM)>>(uint(e)%32))
*_u16(a,uint32(d)+2)=uint16(cT)
bN=int32(*_u16(a,uint32(i)+4))
cU=bN<<(uint(e)%32)|int32(uint32(bN)>>(uint(e)%32))
*_u16(a,uint32(d)+4)=uint16(cU)
bO=int32(*_u16(a,uint32(i)+6))
cV=bO<<(uint(e)%32)|int32(uint32(bO)>>(uint(e)%32))
*_u16(a,uint32(d)+6)=uint16(cV)
bP=int32(*_u16(a,uint32(i)+8))
cW=bP<<(uint(e)%32)|int32(uint32(bP)>>(uint(e)%32))
*_u16(a,uint32(d)+8)=uint16(cW)
bQ=int32(*_u16(a,uint32(i)+10))
cX=bQ<<(uint(e)%32)|int32(uint32(bQ)>>(uint(e)%32))
*_u16(a,uint32(d)+10)=uint16(cX)
bR=int32(*_u16(a,uint32(i)+12))
cY=bR<<(uint(e)%32)|int32(uint32(bR)>>(uint(e)%32))
*_u16(a,uint32(d)+12)=uint16(cY)
bS=int32(*_u16(a,uint32(i)+14))
cZ=bS<<(uint(e)%32)|int32(uint32(bS)>>(uint(e)%32))
*_u16(a,uint32(d)+14)=uint16(cZ)
if P==0{goto ad
}
o=1
goto b
i:bF=1
aq=i+ap<<(uint(bF)%32)
bG=(v-ap)<<(uint(bF)%32)+2
if bG!=0{goto az
}
aA:if 6<v{n=N
P=O
goto e
}
bH=1
bI=7-v
if bI<=bH{goto aB
}
bJ=bI
aC:bK=bJ<<1
if bK==0{n=N
P=O
goto e
}
base.MemoryFill(m,aq,int32(0),bK)
n=N
P=O
goto e
f: *_u16(a,uint32(i|h&7<<1))=uint16(J)
am=k+K
L=int32(*_u8(a,uint32(am)))
if L==0{goto aD
}
an=0
if h==7{b=an
goto a
}
if L==58{goto ay
}
if L!=46{b=an
goto a
}
if base.B2i32(l<0)&base.B2i32(uint32(h)<=5)!=0{b=an
goto a
}
bB=1
bC=h+bB
cR=0
*_u16(a,uint32(i|bC&7<<(uint(bB)%32)))=uint16(cR)
ao=bC
j:bD=0
bE=base.B2i32(L==bD)
if l<bD{n=k
P=bE
goto e
}
v=ao
N=k
O=bE
ap=l
goto i
k:bq=4
br=bp+ak<<(uint(bq)%32)
bs=int32(*_i8(a,uint32(k)+2))
bt=bs-48
if 10<=uint32(bt){goto aE
}
bv=bt
aF:bw=br<<(uint(bq)%32)+bv
bx=int32(*_i8(a,uint32(k)+3))
by=bx-48
if 10<=uint32(by){goto aG
}
bA=by
aH:J=bw<<4+bA
K=4
goto f
aI:bp=bl-87
goto k
C:bg=base.I32_extend8_s(aj)
bh=bg-48
if 10<=uint32(bh){goto aJ
}
ak=bh
aK:bj=int32(*_i8(a,uint32(k)+1))
bk=bj-48
if uint32(bk)<10{bp=bk
goto k
}
bl=bj|32
if uint32(bl-97)<=5{goto aI
}
J=ak
K=1
goto f
aJ:bi=bg|32
if 5<uint32(bi-97){goto E
}
ak=bi-87
goto aK
D:v=h
N=bn
O=al
ap=h
goto i
aL:J=bw
K=3
goto f
aM:J=br
K=2
goto f
aE:bu=bs|32
if 5<uint32(bu-97){goto aM
}
bv=bu-87
goto aF
aG:bz=bx|32
if 5<uint32(bz-97){goto aL
}
bA=bz-87
goto aH
aD:if 0<=l{ao=h
goto j
}
if h==7{ao=h
goto j
}
o=0
goto b
az:base.MemoryCopy(m,aq-v<<1+14,aq,bG)
goto aA
aB:bJ=bH
goto aC
ae:b1=ar
b2=1
goto aj
af:as=Q+bZ*w
goto ag
ah:b0=3
goto ai
ak:b9=at
ca=1
goto ap
al:au=S+b7*x
goto am
an:b8=3
goto ao
aq:ch=av
ci=1
goto av
ar:aw=U+cf*y
goto as
at:cg=3
goto au
aw:if ck==48{b=g
goto a
}
da=int32(*_i8(a,uint32(V)+3))
cm=48
W=da-cm
z=10
cn=ax*z+cl-cm
db=base.B2i32(uint32(W)<uint32(z))
if uint32(W)<uint32(z){goto aN
}
ay=cn
aO:if 255<uint32(ay){b=g
goto a
}
if uint32(W)<uint32(z){goto aP
}
co=2
aQ:cp=ay
cq=co
goto ax
aN:ay=W+cn*z
goto aO
aP:co=3
goto aQ
r:dv= *_i64(a,uint32(c)+88)
*_i64(a,uint32(l0)+16)=dv
dw= *_i64(a,uint32(c)+80)
*_i64(a,uint32(l0)+8)=dw
goto g
c:return 0
s:az=0
aA= *(*int32)(unsafe.Add(a,_consts[68]))
q= -10000-aA
*_i32(a,uint32(l2)+8)=q
*(*int32)(unsafe.Add(a,_consts[69]))=q
if aA== -10026{A=az
goto d
}
if aA== -10006{A=az
goto d
}
if q<= -10001{goto aR
}
dg=Fn37789(m,q)
a=m.M
aB=dg
aS:if aB!=0{goto aT
}
cr=9844351
aU: *_i32(a,uint32(c)+8)=cr
*_i32(a,uint32(c)+4)=q
*_i32(a,uint32(c))=9060030
Fn10898(m,0,2,8631619,c)
a=m.M
dh=m.ExcPending
if dh!=0{goto c
}
A=az
goto d
aR:df=Fn14059(m,-10000-q)
a=m.M
aB=df
goto aS
aT:cr=aB
goto aU
aV:cu= *_i32(a,uint32(p)+20)
dx= *_i64(a,uint32(cu)+16)
*_i64(a,uint32(l0)+16)=dx
dy= *_i64(a,uint32(cu)+8)
*_i64(a,uint32(l0)+8)=dy
if p!=0{goto aW
}
aX:goto g
t:dj= *_i32(a,uint32(p)+16)
if dj==32{goto aV
}
goto u
v:X=cs
aY:ct= *_i32(a,uint32(X)+28)
dl= *_i32(a,uint32(X)+24)
Fn38023(m,dl)
a=m.M
Fn38023(m,X)
a=m.M
if ct!=0{X=ct
goto aY
}
goto w
aW:Y=p
aZ:cv= *_i32(a,uint32(Y)+28)
dm= *_i32(a,uint32(Y)+24)
Fn38023(m,dm)
a=m.M
Fn38023(m,Y)
a=m.M
if cv!=0{Y=cv
goto aZ
}
goto aX
x:cz=0
*_i64(a,uint32(c)+32)=cz
*_i64(a,uint32(c)+24)=cz
*_i32(a,uint32(c)+20)=0
Z=B+1
dn=int32(*_i8(a,uint32(B)+1))
if 57<dn{goto l
}
do=Fn37997(m,Z)
a=m.M
aD=0
dp=Fn13637(m,Z,do,c+32,c+24,aD,aD,aD)
a=m.M
dq=m.ExcPending
if dq!=0{goto c
}
if dp!=4{goto l
}
cA= *_i64(a,uint32(c)+32)
if uint64(cA-1)<4294967295{goto a0
}
cw=0
a1:cy=cw
a2: *_i32(a,uint32(l0)+24)=cy
goto y
l:dr=m.G0
aa=dr-16
m.G0=aa
cx=Fn14050(m,Z)
a=m.M
ds=m.ExcPending
if ds!=0{goto c
}
if cx==0{goto a3
}
*_i32(a,uint32(c+20))=cx
m:m.G0=aa+16
du= *_i32(a,uint32(c)+20)
cy=du
goto a2
a0:cw=base.I32_wrap_i64(cA)
goto a1
a3: *_i32(a,uint32(aa))=Z
Fn10898(m,0,2,9005285,aa)
a=m.M
dt=m.ExcPending
if dt!=0{goto c
}
goto m
goto m
}
func Fn8132(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,q,B,r,C,d,s,D,n,e,E,t,u,b,o,g int32
var F,v,G,H,I,j,w,k,J,p,x,l,f,y,K,z int32
var L,h,i,N,A,O int32
c= *_i32(a,uint32(l0)+16)
if c==0{goto a
}
q= *_i32(a,uint32(c)+4)
if q&64!=0{goto a
}
B= *_i32(a,uint32(c))
r=B-1
*_i32(a,uint32(c))=r
if r!=0{goto a
}
if q&128!=0{goto g
}
Fn11415(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
a:d= *_i32(a,uint32(l1)+16)
if uint32(d)<2{goto d
}
s=l1+20
D=int32(*_u8(a,uint32(s+d-1)))
if D!=47{goto d
}
n=1
if uint32(d-n)<2{b=n
o=d
goto e
}
e=d
h:E=int32(*_u8(a,uint32(e+(l1+18))))
if E!=47{goto i
}
t=2
u=e-1
if uint32(t)<=uint32(e-t){e=u
goto h
}
b=n
o=u
e:g=Fn11462(m,(o+27)&-8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(g)+16)=b
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
v=g+20
if b!=0{goto j
}
k:G=0
*_u8(a,uint32(b+v))=uint8(G)
j=b
w=g
l: *_i32(a,uint32(l0)+16)=w
if uint32(j)<2{goto m
}
k=j
n:J=int32(*_u8(a,uint32(k+(l1+19))))
if J==47{goto o
}
p=1
x=k-p
if uint32(p)<uint32(x){k=x
goto n
}
l=p
f:f= *_i32(a,uint32(l0)+8)
if f==0{goto c
}
y= *_i32(a,uint32(f)+4)
if y&64!=0{goto c
}
K= *_i32(a,uint32(f))
z=K-1
*_i32(a,uint32(f))=z
if z!=0{goto c
}
if y&128!=0{goto p
}
Fn11415(m,f)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
c:h=l-base.B2i32(l!=0)
i=Fn11462(m,(h+28)&-8)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
A=i+20
if h!=0{goto q
}
r: *_i32(a,uint32(l0)+8)=i
O=0
*_u8(a,uint32(h+A))=uint8(O)
return
g:Fn38023(m,c)
a=m.M
goto a
b:return
d:H=int32(*_u8(a,uint32(l1)+4))
if H&64==0{goto s
}
t:j=d
w=l1
goto l
i:b=e-1
o=e
goto e
j:base.MemoryCopy(m,v,s,b)
goto k
s:I= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=I+1
goto t
m:l=j
goto f
o:l=k
goto f
p:Fn38023(m,f)
a=m.M
goto c
q:base.MemoryCopy(m,A,l1+20,h)
goto r
}
func Fn8919(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,L,x,N,p,O,P,y,z,Q,q,A,R,r,s,t int32
var u,S,T,d,e,U,b,V,f,B,W,C,D,g,c,E int32
var F,X,G,Y,h,v,H,Z,aa,ab,w,ac,i,I,J,j int32
var k,ad,K,ae,l,n,af,ag,ah,ai,aj,ak int32
var al,am int64
o=0
L= *_i32(a,uint32(l0)+28)
if L!=2{goto e
}
p=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto f
}
y=1
z=Fn11520(m,p,y)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if z!=0{q=z
goto c
}
r=4
s=p
t=y
u=9
d:Fn11503(m,u,t,0,r,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
g:T= *_i32(a,uint32(q)+16)
d=0
e= *_i32(a,uint32(A))
U= *_i32(a,uint32(e)+24)
b=Fn11465(m,U,16,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f= *_i32(a,uint32(e)+20)
if f==0{l=d
goto b
}
B= *_i32(a,uint32(e)+16)
if f!=1{goto h
}
j=d
k=B
i:ad=int32(*_u8(a,uint32(k)+8))
if ad==0{l=j
goto b
}
am= *_i64(a,uint32(k))
K=b+j<<4
ae= *_i32(a,uint32(k)+8)
*_i32(a,uint32(K)+8)=ae
*_i64(a,uint32(K))=am
l=j+1
b:n=Fn8915(m,q+20,T,b,l,-1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn11415(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if n!=0{goto j
}
k:return
e:x=2
Fn11502(m,x,x)
a=m.M
N=m.ExcPending
if N==0{r=o
s=o
t=o
u=1
goto d
}
a:return
c:A=l0- -64
R=int32(*_u8(a,uint32(l0)+72))
if R==7{goto g
}
r=6
s=A
t=2
u=9
goto d
f:P= *_i32(a,uint32(p))
q=P
goto c
h:W= *_i32(a,uint32(e)+8)
C=W<<2&16
D=32-C
g=d
c=B
E=f& -2
l:F=c+8
X=int32(*_u8(a,uint32(F)))
if X!=0{goto m
}
h=g
n:v=c+(0-C)
H=v+40
Z=int32(*_u8(a,uint32(H)))
if Z!=0{goto o
}
i=h
p:I=c+D+D
J=E-2
if J!=0{g=i
c=I
E=J
goto l
}
if f&1==0{l=i
goto b
}
j=i
k=I
goto i
m:al= *_i64(a,uint32(c))
G=b+g<<4
Y= *_i32(a,uint32(F))
*_i32(a,uint32(G)+8)=Y
*_i64(a,uint32(G))=al
h=g+1
goto n
o:aa= *_i32(a,uint32(v+32))
ab= *_i32(a,uint32(v+36))
w=b+h<<4
ac= *_i32(a,uint32(H))
*_i32(a,uint32(w)+8)=ac
*_i32(a,uint32(w)+4)=ab
*_i32(a,uint32(w))=aa
i=h+1
goto p
j:ah= *_i32(a,uint32(n)+16)
ai=Fn10962(m,n+20,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn11415(m,n)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(ai)
goto k
}
func Fn8968(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var o,E,h,b,F,G,p,d,q,e,H,r,I,J,i,j int32
var K,L,ag,N,O,k,s,P,Q,ah,R,ai,t,u,v,w int32
var S,T,U,aj,V,l,x,W,X,ak,Y,al,Z,aa,ab,am int32
var f,y,z,A,ac,ad,ae,an,B,C,ao,c,ap,n,D,aq int32
var g,af int32
o=Fn37997(m,l2)
a=m.M
E=int32(*_u8(a,uint32(l1)))
if E!=0{goto e
}
f:return
e:h=E
b=l1
g:if o==0{goto h
}
F=int32(*_u8(a,uint32(b)))
if F==0{goto i
}
G=1
p=b+G
d=l2
q=o-G
e=F
j:H=int32(*_u8(a,uint32(d)))
if e!=H{i=d
j=e
goto c
}
if H==0{i=d
j=e
goto c
}
if q==0{i=d
j=e
goto c
}
r=1
I=d+r
J=int32(*_u8(a,uint32(p)))
if J!=0{p=p+r
d=I
q=q-r
e=J
goto j
}
i=I
j=0
c:K=i
L=j
k:ag=int32(*_u8(a,uint32(K)))
N=L-ag
l:if N!=0{goto m
}
t=b+o
n:u=int32(*_u8(a,uint32(t)))
if u==9{goto d
}
if u==32{goto d
}
if u!=58{goto o
}
v=h
w=b
p:S=v&255
if int32(1)<<(uint(S)%32)&9217!=0{goto q
}
T=0
r:if T!=0{goto s
}
U=w+1
aj=int32(*_u8(a,uint32(U)))
v=aj
w=U
goto p
b:af=int32(*_u8(a,uint32(g)))
if af!=0{h=af
b=g
goto g
}
goto f
h:N=0
goto l
i:K=l2
L=0
goto k
m:O=h
k=b
t:s=O&255
if int32(1)<<(uint(s)%32)&9217!=0{goto u
}
P=0
v:if P==0{goto w
}
R=base.B2i32(s==13)
ai=int32(*_u8(a,uint32(R+k)))
g=k+(R+base.B2i32(ai==10))
goto b
u:P=base.B2i32(uint32(s)<=13)
goto v
w:Q=k+1
ah=int32(*_u8(a,uint32(Q)))
O=ah
k=Q
goto t
s:Z=v
aa=w
x:ab=aa+base.B2i32(Z&255==13)
am=int32(*_u8(a,uint32(ab)))
f=ab+base.B2i32(am==10)
y=int32(*_u8(a,uint32(f)))
switch y{case 0:goto y
case 1,2,3,4,5,6,7,8:c=b
goto a
case 9:goto z
default:}
if y!=32{c=b
goto a
}
z:z=y
A=f
A:ac=z&255
if int32(1)<<(uint(ac)%32)&9217!=0{goto B
}
ad=0
C:if ad!=0{Z=z
aa=A
goto x
}
ae=A+1
an=int32(*_u8(a,uint32(ae)))
z=an
A=ae
goto A
o:V=h
l=b
D:x=V&255
if int32(1)<<(uint(x)%32)&9217!=0{goto E
}
W=0
F:if W==0{goto G
}
Y=base.B2i32(x==13)
al=int32(*_u8(a,uint32(Y+l)))
g=l+(Y+base.B2i32(al==10))
goto b
d:t=t+1
goto n
q:T=base.B2i32(uint32(S)<=13)
goto r
E:W=base.B2i32(uint32(x)<=13)
goto F
G:X=l+1
ak=int32(*_u8(a,uint32(X)))
V=ak
l=X
goto D
a:ap=Fn37997(m,f)
a=m.M
n=ap+1
D=0
aq=base.B2i32(n==D)
if aq==D{goto H
}
I:if n==D{g=c
goto b
}
base.MemoryCopy(m,c,f,n)
g=c
goto b
J:if uint32(b)<=uint32(l1){c=b
goto a
}
B=b
K:C=B-1
ao=int32(*_u8(a,uint32(C)))
switch ao-10{case 0,3:goto L
default:c=B
goto a
}
y:goto J
B:ad=base.B2i32(uint32(ac)<=13)
goto C
M:c=l1
goto a
L:if uint32(l1)<uint32(C){B=C
goto K
}
goto M
H:base.MemoryCopy(m,l0+(c-l1),l0+(f-l1),n)
goto I
}
func Fn9114(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,R,u,S,k,T,v,U,l,V,w,W,x,y,z,A int32
var B,C,X,Y int32
var Z,n,D,aa,o,E,e,f,g,b,F,G,c,d,p,H float64
var I,J,K,h,q,L,i,r,j,N float64
var s,O,P,Q int64
_=Y
t=0
R= *_i32(a,uint32(l0)+28)
if R!=2{goto e
}
k=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T==5{goto f
}
v=1
n=Fn11529(m,k,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if base.F64_ne(n,n)!=0{x=k
y=v
goto g
}
D=n
h:l=l0- -64
V=int32(*_u8(a,uint32(l0)+72))
if V==5{goto i
}
w=2
o=Fn11529(m,l,w)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if base.F64_eq(o,o)!=0{E=o
goto c
}
x=l
y=w
g:z=20
A=x
B=y
C=9
j:Fn11503(m,C,B,0,z,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return
c: *_i32(a,uint32(l1)+8)=5
e=base.F64_abs(D)
f=base.F64_abs(E)
Y=base.B2i32(uint64(base.I64_reinterpret_f64(e))<uint64(base.I64_reinterpret_f64(f)))
if uint64(base.I64_reinterpret_f64(e))<uint64(base.I64_reinterpret_f64(f)){goto k
}
g=f
l:s=base.I64_reinterpret_f64(g)
O=int64(uint64(s)>>52)
if O!=2047{goto m
}
N=g
n: *_f64(a,uint32(l1))=N
return
e:u=2
Fn11502(m,u,u)
a=m.M
S=m.ExcPending
if S==0{z=0
A=t
B=t
C=1
goto j
}
a:return
f:Z= *_f64(a,uint32(k))
D=Z
goto h
i:aa= *_f64(a,uint32(l))
E=aa
goto c
k:g=e
goto l
m:if uint64(base.I64_reinterpret_f64(e))<uint64(base.I64_reinterpret_f64(f)){goto o
}
b=e
p:if s==0{j=b
goto b
}
P=base.I64_reinterpret_f64(b)
Q=int64(uint64(P)>>52)
if Q==2047{j=b
goto b
}
if 65<=base.I32_wrap_i64(Q)-base.I32_wrap_i64(O){j=base.F64_add(e,f)
goto b
}
if 6908521828386340864<=uint64(P){goto q
}
if 2580562586483294207<uint64(s){c=b
d=g
p=float64(1)
goto d
}
G=float64(5.260135901548374e+210)
c=base.F64_mul(b,G)
d=base.F64_mul(g,G)
p=float64(1.90109156629516e-211)
d:H=base.F64_mul(c,c)
I=base.F64_mul(d,d)
J=float64(1.34217729e+08)
K=base.F64_mul(d,J)
h=base.F64_add(K,base.F64_sub(d,K))
q=base.F64_sub(d,h)
L=base.F64_mul(c,J)
i=base.F64_add(L,base.F64_sub(c,L))
r=base.F64_sub(c,i)
j=base.F64_mul(p,base.F64_sqrt(base.F64_add(H,base.F64_add(I,base.F64_add(base.F64_add(base.F64_mul(q,q),base.F64_add(base.F64_mul(base.F64_add(h,h),q),base.F64_sub(base.F64_mul(h,h),I))),base.F64_add(base.F64_mul(r,r),base.F64_add(base.F64_mul(base.F64_add(i,i),r),base.F64_sub(base.F64_mul(i,i),H))))))))
b:N=j
goto n
o:b=f
goto p
q:F=float64(1.90109156629516e-211)
c=base.F64_mul(b,F)
d=base.F64_mul(g,F)
p=float64(5.260135901548374e+210)
goto d
}
func Fn9468(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var W,X,Y,H,I,J,Z,aa,ab,ac,l,ad,ae,af,ag,ah int32
var q,K,ai,b,c,L,N,aj,d,ak,O,P,al,e,am,an int32
var Q,R,ao,ap,aq,S,ar,as,at,au,av,aw,ax,ay,az,aA int32
var f,aB,A,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,g,aM,B int32
var r,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,h,aX,C,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,i,a8,D,s,a9,ba,bb,bc int32
var bd,be,bf,bg,bh,bi,j,bj,E,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,k,bu,F,y,n,o,z,bv,u,t,v,w,x int32
var T,bw,bx,by,bz,bA,p,bB,bC,G,bD int32
var U,V int64
W=m.G0
X=m.G4
if W-X<65536{goto m
}
Y=m.G0
m.G0=Y-32
H=int32(*_u8(a,uint32(l1)))
I=int32(*_u8(a,uint32(l0)))
if I!=0{goto n
}
if H&255!=0{goto o
}
J=0
p:G=J
j:bD=m.G0
m.G0=bD+32
return G
m:base.Wasm_trap_unreachable()
for{}
q:if I==35{goto r
}
ab=Fn9467(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
l=ab
s:ad=int32(*_u8(a,uint32(l1)))
if ad==35{goto t
}
ag=Fn9467(m,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
q=ag
u:K=int32(*_u8(a,uint32(l)))
if K==0{T=l
goto k
}
ai=int32(*_u8(a,uint32(q)))
if ai==0{u=l
t=q
v=K
w=l
x=q
goto i
}
b=l
c=q
v:L=46
N=Fn37989(m,b,L)
a=m.M
aj=int32(*_u8(a,uint32(N)))
if aj==L{goto w
}
d=0
x:if d!=0{goto y
}
z:O=46
P=Fn37989(m,c,O)
a=m.M
al=int32(*_u8(a,uint32(P)))
if al==O{goto A
}
e=0
B:if e!=0{goto C
}
D:an=int32(*_u8(a,uint32(c)))
Q=48
R=an-Q
ao=int32(*_u8(a,uint32(b)))
if uint32((ao-Q)&255)<=9{goto E
}
if uint32(R&255)<10{goto F
}
ar=Fn38000(m,b,8438497,3)
a=m.M
if ar==0{f=23616208
goto b
}
as=Fn38000(m,b,9153394,5)
a=m.M
if as==0{f=23616220
goto b
}
at=int32(*_u8(a,uint32(b)))
if at==97{f=23616232
goto b
}
au=Fn38000(m,b,9141399,4)
a=m.M
if au==0{f=23616244
goto b
}
av=int32(*_u8(a,uint32(b)))
if av==98{f=23616256
goto b
}
aw=Fn38000(m,b,9321026,2)
a=m.M
if aw==0{f=23616268
goto b
}
ax=Fn38000(m,b,9107391,2)
a=m.M
if ax==0{f=23616280
goto b
}
ay=int32(*_u8(a,uint32(b)))
if ay==35{f=23616292
goto b
}
az=Fn38000(m,b,8786687,2)
a=m.M
if az==0{f=23616304
goto b
}
aA=int32(*_u8(a,uint32(b)))
if aA!=112{A= -1
goto G
}
f=23616316
b:aB= *_i32(a,uint32(f)+8)
A=aB
G:aC=Fn38000(m,c,8438497,3)
a=m.M
if aC==0{g=23616208
goto c
}
aD=Fn38000(m,c,9153394,5)
a=m.M
if aD==0{g=23616220
goto c
}
aE=int32(*_u8(a,uint32(c)))
if aE==97{g=23616232
goto c
}
aF=Fn38000(m,c,9141399,4)
a=m.M
if aF==0{g=23616244
goto c
}
aG=int32(*_u8(a,uint32(c)))
if aG==98{g=23616256
goto c
}
aH=Fn38000(m,c,9321026,2)
a=m.M
if aH==0{g=23616268
goto c
}
aI=Fn38000(m,c,9107391,2)
a=m.M
if aI==0{g=23616280
goto c
}
aJ=int32(*_u8(a,uint32(c)))
if aJ==35{g=23616292
goto c
}
aK=Fn38000(m,c,8786687,2)
a=m.M
if aK==0{g=23616304
goto c
}
aL=int32(*_u8(a,uint32(c)))
if aL!=112{B= -1
goto H
}
g=23616316
c:aM= *_i32(a,uint32(g)+8)
B=aM
H:y=base.B2i32(B<A)-base.B2i32(A<B)
l:if y!=0{p=y
goto h
}
I:if e!=0{goto J
}
n=c
K:if d!=0{goto L
}
o=b
M:z=int32(*_u8(a,uint32(o)))
if z!=0{goto N
}
u=o
t=n
v=0
w=d
x=e
i:if w==0{goto O
}
if 10<=uint32((v-48)&255){T=u
goto k
}
p=1
h:Fn11415(m,l)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
Fn11415(m,q)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
G=p
goto j
n:if H&255!=0{goto q
}
G=1
goto j
o:J= -1
goto p
r:Z=Fn11471(m,l0)
a=m.M
aa=m.ExcPending
if aa==0{l=Z
goto s
}
a:return 0
t:ae=Fn11471(m,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
q=ae
goto u
O:if x==0{goto P
}
by=int32(*_u8(a,uint32(t)))
if uint32((by-48)&255)<10{goto Q
}
bz=Fn9468(m,9582930,t)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
p=bz
goto h
k:bw=Fn9468(m,T,9582930)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
p=bw
goto h
w:d=N
goto x
y:ak=0
*_u8(a,uint32(d))=uint8(ak)
goto z
A:e=P
goto B
C:am=0
*_u8(a,uint32(e))=uint8(am)
goto D
F:s=9582930
a9=Fn38000(m,b,8438497,3)
a=m.M
if a9==0{j=23616208
goto d
}
ba=Fn38000(m,b,9153394,5)
a=m.M
if ba==0{j=23616220
goto d
}
bb=int32(*_u8(a,uint32(b)))
if bb==97{j=23616232
goto d
}
bc=Fn38000(m,b,9141399,4)
a=m.M
if bc==0{j=23616244
goto d
}
bd=int32(*_u8(a,uint32(b)))
if bd==98{j=23616256
goto d
}
be=Fn38000(m,b,9321026,2)
a=m.M
if be==0{j=23616268
goto d
}
bf=Fn38000(m,b,9107391,2)
a=m.M
if bf==0{j=23616280
goto d
}
bg=int32(*_u8(a,uint32(b)))
if bg==35{j=23616292
goto d
}
bh=Fn38000(m,b,8786687,2)
a=m.M
if bh==0{j=23616304
goto d
}
bi=int32(*_u8(a,uint32(b)))
if bi!=112{E= -1
goto R
}
j=23616316
d:bj= *_i32(a,uint32(j)+8)
E=bj
R:bk=Fn38000(m,s,8438497,3)
a=m.M
if bk==0{k=23616208
goto e
}
bl=Fn38000(m,s,9153394,5)
a=m.M
if bl==0{k=23616220
goto e
}
bm=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if bm==97{k=23616232
goto e
}
bn=Fn38000(m,s,9141399,4)
a=m.M
if bn==0{k=23616244
goto e
}
bo=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if bo==98{k=23616256
goto e
}
bp=Fn38000(m,s,9321026,2)
a=m.M
if bp==0{k=23616268
goto e
}
bq=Fn38000(m,s,9107391,2)
a=m.M
if bq==0{k=23616280
goto e
}
br=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if br==35{k=23616292
goto e
}
bs=Fn38000(m,s,8786687,2)
a=m.M
if bs==0{k=23616304
goto e
}
bt=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if bt!=112{F= -1
goto S
}
k=23616316
e:bu= *_i32(a,uint32(k)+8)
F=bu
S:y=base.B2i32(F<E)-base.B2i32(E<F)
goto l
T:r=9582930
aN=Fn38000(m,r,8438497,3)
a=m.M
if aN==0{h=23616208
goto f
}
aO=Fn38000(m,r,9153394,5)
a=m.M
if aO==0{h=23616220
goto f
}
aP=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if aP==97{h=23616232
goto f
}
aQ=Fn38000(m,r,9141399,4)
a=m.M
if aQ==0{h=23616244
goto f
}
aR=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if aR==98{h=23616256
goto f
}
aS=Fn38000(m,r,9321026,2)
a=m.M
if aS==0{h=23616268
goto f
}
aT=Fn38000(m,r,9107391,2)
a=m.M
if aT==0{h=23616280
goto f
}
aU=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if aU==35{h=23616292
goto f
}
aV=Fn38000(m,r,8786687,2)
a=m.M
if aV==0{h=23616304
goto f
}
aW=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if aW!=112{C= -1
goto U
}
h=23616316
f:aX= *_i32(a,uint32(h)+8)
C=aX
U:aY=Fn38000(m,c,8438497,3)
a=m.M
if aY==0{i=23616208
goto g
}
aZ=Fn38000(m,c,9153394,5)
a=m.M
if aZ==0{i=23616220
goto g
}
a0=int32(*_u8(a,uint32(c)))
if a0==97{i=23616232
goto g
}
a1=Fn38000(m,c,9141399,4)
a=m.M
if a1==0{i=23616244
goto g
}
a2=int32(*_u8(a,uint32(c)))
if a2==98{i=23616256
goto g
}
a3=Fn38000(m,c,9321026,2)
a=m.M
if a3==0{i=23616268
goto g
}
a4=Fn38000(m,c,9107391,2)
a=m.M
if a4==0{i=23616280
goto g
}
a5=int32(*_u8(a,uint32(c)))
if a5==35{i=23616292
goto g
}
a6=Fn38000(m,c,8786687,2)
a=m.M
if a6==0{i=23616304
goto g
}
a7=int32(*_u8(a,uint32(c)))
if a7!=112{D= -1
goto V
}
i=23616316
g:a8= *_i32(a,uint32(i)+8)
D=a8
V:y=base.B2i32(D<C)-base.B2i32(C<D)
goto l
E:if 9<uint32(R&255){goto T
}
U=Fn37979(m,b,0,10)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
V=Fn37979(m,c,0,10)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if U==V{goto I
}
if U<V{goto W
}
S=1
X:p=S
goto h
W:S= -1
goto X
J:n=e+1
goto K
L:o=d+1
goto M
N:bv=int32(*_u8(a,uint32(n)))
if bv==0{u=o
t=n
v=z
w=d
x=e
goto i
}
if d==0{u=o
t=n
v=z
w=d
x=e
goto i
}
if e==0{u=o
t=n
v=z
w=d
x=e
goto i
}
b=o
c=n
goto v
P:p=0
goto h
Q:p= -1
goto h
}
func Fn9588(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,i,j,b,g,k,e,l,c,n,d,o,p,q,r,s int32
var t,u,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap int32
var aq,ar,as,at,au,av,aw,ax,ay,az,f int32
var aA int64
h=m.G0
i=m.G4
if h-i<65536{goto d
}
j=m.G0
b=j-16
m.G0=b
g=0
k= *_i32(a,uint32(l0)+4)
e=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,l2,g,g,1)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
if e==0{f=0
goto c
}
c=Fn11434(m)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
*_i32(a,uint32(c)+4)=e
*_i32(a,uint32(c))=l0
d=Fn11470(m,1,40)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(l0)+20)
q=m.T0[p].(func(*base.Module,int32,int32,int32)int32)(m,e,0,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q== -1{goto b
}
s=int32(*_u8(a,uint32(b)+8))
if s==6{goto e
}
f:u= *_i32(a,uint32(l0)+28)
v=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,e,0,b)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto b
}
x=int32(*_u8(a,uint32(b)+8))
if x==6{goto g
}
h:z= *_i32(a,uint32(c)+4)
A= *_i32(a,uint32(c))
B= *_i32(a,uint32(A)+36)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,z,0,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
E=int32(*_u8(a,uint32(b)+8))
if E==6{goto i
}
j:G= *_i32(a,uint32(c)+4)
H= *_i32(a,uint32(c))
I= *_i32(a,uint32(H)+44)
J=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,G,0,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J== -1{goto b
}
L=int32(*_u8(a,uint32(b)+8))
if L==6{goto k
}
l:O= *_i32(a,uint32(c)+4)
P= *_i32(a,uint32(c))
Q= *_i32(a,uint32(P)+52)
R=m.T0[Q].(func(*base.Module,int32,int32,int32)int32)(m,O,0,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R== -1{goto b
}
T=int32(*_u8(a,uint32(b)+8))
if T==4{goto m
}
n:U= *_i32(a,uint32(c)+4)
V= *_i32(a,uint32(c))
W= *_i32(a,uint32(V)+60)
X=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,U,0,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto b
}
Z=int32(*_u8(a,uint32(b)+8))
if Z==6{goto o
}
p:ab= *_i32(a,uint32(c)+4)
ac= *_i32(a,uint32(c))
ad= *_i32(a,uint32(ac)+68)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,ab,0,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae== -1{goto b
}
ag=int32(*_u8(a,uint32(b)+8))
if ag==6{goto q
}
r:ai= *_i32(a,uint32(c)+4)
aj= *_i32(a,uint32(c))
ak= *_i32(a,uint32(aj)+76)
al=m.T0[ak].(func(*base.Module,int32,int32,int32)int32)(m,ai,0,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al== -1{goto b
}
an=int32(*_u8(a,uint32(b)+8))
if an==6{goto s
}
t:ap= *_i32(a,uint32(c)+4)
aq= *_i32(a,uint32(c))
ar= *_i32(a,uint32(aq)+16)
m.T0[ar].(func(*base.Module,int32))(m,ap)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i64(a,uint32(c))=0
Fn11415(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
f=d
c:m.G0=b+16
return f
d:base.Wasm_trap_unreachable()
for{}
a:return 0
b:au= *_i32(a,uint32(c)+4)
av= *_i32(a,uint32(c))
aw= *_i32(a,uint32(av)+16)
m.T0[aw].(func(*base.Module,int32))(m,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i64(a,uint32(c))=0
Fn11415(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
Fn9589(m,d)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f=0
goto c
e:t= *_i32(a,uint32(b))
*_i32(a,uint32(d))=t
goto f
g:y= *_i32(a,uint32(b))
*_i32(a,uint32(d)+4)=y
goto h
i:F= *_i32(a,uint32(b))
*_i32(a,uint32(d)+8)=F
goto j
k:N= *_i32(a,uint32(b))
*_i32(a,uint32(d)+12)=N
goto l
m:aA= *_i64(a,uint32(b))
*_i64(a,uint32(d)+16)=aA
goto n
o:aa= *_i32(a,uint32(b))
*_i32(a,uint32(d)+24)=aa
goto p
q:ah= *_i32(a,uint32(b))
*_i32(a,uint32(d)+28)=ah
goto r
s:ao= *_i32(a,uint32(b))
*_i32(a,uint32(d)+32)=ao
goto t
}
func Fn9846(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,w,x,d,f,y,g,l,z,n,A,o,B,C,p,h int32
var D,i,e,E,q,F,G,b,H,I,J,K,r,j,L,N int32
var s,O,P,t,Q,R,S,T,u,U,V,W,k,X,c,Y int32
var Z,aa,ab,ac,ad,ae int32
v=m.G0
w=m.G4
if v-w<65536{goto i
}
x=m.G0
m.G0=x-32
d= *(*int32)(unsafe.Add(a,_consts[71]))
if d==0{goto c
}
f= *_i32(a,uint32(l0)+12)
y=int32(*_u8(a,uint32(f)))
if y!=1{goto j
}
i=f
e=d
k:if i==0{goto c
}
E=int32(*_u8(a,uint32(i)))
if E!=1{goto c
}
q= *_i32(a,uint32(e)+4)
if q!=0{goto l
}
b=0
m:H=int32(*(*uint8)(unsafe.Add(a,_consts[72])))
if H&16!=0{goto n
}
o:r= *_i32(a,uint32(b)+152)
if r!=0{goto p
}
q:j= *(*int32)(unsafe.Add(a,_consts[72]))
if j&32==0{k=j
goto e
}
L=int32(*_u8(a,uint32(b)+96))
if L!=1{k=j
goto e
}
N=int32(*_u8(a,uint32(b)+58))
if N!=0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[73]))
if s==0{goto b
}
O= *_i32(a,uint32(b)+16)
if O==32{goto f
}
P= *(*int32)(unsafe.Add(a,_consts[74]))
t= *_i32(a,uint32(P)+24)
if t==0{goto f
}
m.T0[t].(func(*base.Module,int32,int32))(m,s,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f:R=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if R!=1{goto b
}
if l1==0{goto b
}
S= *_i32(a,uint32(b)+16)
if S==32{goto b
}
T= *(*int32)(unsafe.Add(a,_consts[74]))
u= *_i32(a,uint32(T)+28)
if u==0{goto b
}
U= *(*int32)(unsafe.Add(a,_consts[73]))
m.T0[u].(func(*base.Module,int32,int32,int32))(m,U,b,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:W= *(*int32)(unsafe.Add(a,_consts[72]))
k=W
e:if k&4!=0{goto r
}
g:c= *(*int32)(unsafe.Add(a,_consts[71]))
if c==0{goto c
}
Y= *_i32(a,uint32(c)+12)
Z= *_i32(a,uint32(c)+8)
aa= *_i32(a,uint32(c)+4)
ab= *_i32(a,uint32(c)+16)
m.T0[ab].(func(*base.Module,int32))(m,Y+Z*(aa-1))
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=ad-1
c:ae=m.G0
m.G0=ae+32
return
i:base.Wasm_trap_unreachable()
for{}
j:g= *_i32(a,uint32(l0)+32)
l= *_i32(a,uint32(f)+104)
if l!=0{goto s
}
t:if g==0{goto d
}
n= *_i32(a,uint32(g)+12)
if n==0{goto d
}
A=int32(*_u8(a,uint32(n)))
if A==1{goto d
}
o= *_i32(a,uint32(g))
if o==0{goto d
}
B=int32(*_u8(a,uint32(o)+24))
if B==101{h=d
goto h
}
d:Fn9849(m,l0,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
p= *(*int32)(unsafe.Add(a,_consts[71]))
if p==0{goto c
}
h=p
h:D= *_i32(a,uint32(l0)+12)
i=D
e=h
goto k
s:z=Fn37990(m,8800854,l+20)
a=m.M
if z==0{h=d
goto h
}
goto t
a:return
l:F= *_i32(a,uint32(e)+12)
G= *_i32(a,uint32(e)+8)
b=F+G*(q-1)
goto m
n:I=int32(*(*uint8)(unsafe.Add(a,_consts[76])))
if I==1{goto u
}
v:goto o
u:Fn10178(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn10177(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto v
p: *(*int32)(unsafe.Add(a,_consts[77]))=r
goto q
r:Fn10057(m,b,8,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto g
goto g
}
func Fn9873(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,t,h,u,f,v,i,w,e,d,x,y,z,b,A,g int32
var B,C,D,E,j,F,k,G,l,H,n,I,o,J,p,K int32
var q,L,r,N int32
var s int64
_=D
c=Fn11462(m,40)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=14
*_i32(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
base.MemoryCopy(m,c+20,int32(9247112),h)
u=0
*_u8(a,uint32(c+34))=uint8(u)
if l0!=0{goto f
}
e=0
g:d=Fn11462(m,24)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(d)+16)=1
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
y=int32(*(*uint8)(unsafe.Add(a,_consts[78])))
*_u8(a,uint32(d+20))=uint8(y)
z=0
*_u8(a,uint32(d+21))=uint8(z)
b=Fn11436(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+16)=3
s=0
*_i64(a,uint32(b)+8)=s
*_i64(a,uint32(b))=94489280513
g=0
*_u8(a,uint32(b)+23)=uint8(g)
B=int32(*(*uint16)(unsafe.Add(a,_consts[79])))
*_u16(a,uint32(b)+20)=uint16(B)
C=int32(*(*uint8)(unsafe.Add(a,_consts[80])))
*_u8(a,uint32(b)+22)=uint8(C)
D=Fn8941(m,c,e,s,d,g,g,g,b,g,1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto c
}
F= *_i32(a,uint32(b))
k=F-1
*_i32(a,uint32(b))=k
if k!=0{goto c
}
if j&128!=0{goto h
}
Fn11415(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c:l= *_i32(a,uint32(c)+4)
if l&64!=0{goto d
}
H= *_i32(a,uint32(c))
n=H-1
*_i32(a,uint32(c))=n
if n!=0{goto d
}
if l&128!=0{goto i
}
Fn11415(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
d:if l0==0{goto b
}
o= *_i32(a,uint32(e)+4)
if o&64!=0{goto b
}
J= *_i32(a,uint32(e))
p=J-1
*_i32(a,uint32(e))=p
if p!=0{goto b
}
if o&128!=0{goto j
}
Fn11415(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:q= *_i32(a,uint32(d)+4)
if q&64!=0{goto e
}
L= *_i32(a,uint32(d))
r=L-1
*_i32(a,uint32(d))=r
if r!=0{goto e
}
if q&128!=0{goto k
}
Fn11415(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e:return
a:return
f:f=Fn11462(m,(l1+28)&-8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
*_i32(a,uint32(f)+16)=l1
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
i=f+20
if l1!=0{goto l
}
m:w=0
*_u8(a,uint32(l1+i))=uint8(w)
e=f
goto g
l:base.MemoryCopy(m,i,l0,l1)
goto m
h:Fn38023(m,b)
a=m.M
goto c
i:Fn38023(m,c)
a=m.M
goto d
j:Fn38023(m,e)
a=m.M
goto b
k:Fn38023(m,d)
a=m.M
goto e
}
func Fn11145(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,d,B,b,C,p,c,o,D,h,E,F,e,G,q,r int32
var H,I,k,J,K,i,L,N,f,O,s,t,u,v,P,Q int32
var l,w,R,n,S,x,g int32
var y,z,A int64
if l1!=10{goto h
}
switch l2{case 0:g=l2
goto a
case 1:goto i
default:}
h:g= -2
a:return g
i:j= -1
d= *_i32(a,uint32(l0)+4)
B=int32(*_u8(a,uint32(d)+8))
if B&1!=0{g=j
goto a
}
b= *_i32(a,uint32(d))
C= *_i32(a,uint32(b)+4)
p=C&64
y=4026531840
z= *_i64(a,uint32(l3))
if y<=z{goto j
}
A=z
k:c=base.I32_wrap_i64(A)
o= *_i32(a,uint32(b)+16)
if uint32(c)<=uint32(o){goto l
}
if p!=0{goto c
}
K= *_i32(a,uint32(b))
if K!=1{goto c
}
i=Fn11479(m,b,1,c,24)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if i==0{g=j
goto a
}
*_i64(a,uint32(i)+8)=0
*_i32(a,uint32(i)+16)=c
N= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=N& -513
l=i
d: *_i32(a,uint32(d))=l
w=c-o
if w!=0{goto m
}
n:R= *_i32(a,uint32(d))
n=R
e:S= *_i32(a,uint32(n)+16)
x=0
*_u8(a,uint32(n+S)+20)=uint8(x)
return x
j:A=y
goto k
l:if p!=0{goto f
}
D= *_i32(a,uint32(b))
if D!=1{goto f
}
h=Fn11479(m,b,1,c,24)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if h==0{g=j
goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=c
F= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=F& -513
k=h
g: *_i32(a,uint32(d))=k
J= *_i32(a,uint32(d)+4)
if uint32(J)<=uint32(c){n=k
goto e
}
*_i32(a,uint32(d)+4)=c
n=k
goto e
f:e=Fn11474(m,(c+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
if e==0{g=j
goto a
}
*_i32(a,uint32(e)+16)=c
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
q=c+1
if q!=0{goto o
}
p:H=int32(*_u8(a,uint32(b)+4))
if H&64!=0{k=e
goto g
}
I= *_i32(a,uint32(b))
*_i32(a,uint32(b))=I-1
k=e
goto g
b:return 0
o:r=20
base.MemoryCopy(m,e+r,b+r,q)
goto p
c:f=Fn11474(m,(c+28)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if f==0{g=j
goto a
}
*_i32(a,uint32(f)+16)=c
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
s= *_i32(a,uint32(b)+16)
if uint32(s)<uint32(c){goto q
}
t=c
r:u=t+1
if u!=0{goto s
}
t:P=int32(*_u8(a,uint32(b)+4))
if P&64!=0{l=f
goto d
}
Q= *_i32(a,uint32(b))
*_i32(a,uint32(b))=Q-1
l=f
goto d
q:t=s
goto r
s:v=20
base.MemoryCopy(m,f+v,b+v,u)
goto t
m:base.MemoryFill(m,l+o+20,int32(0),w)
goto n
}
func Fn11176(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,T,b,B,C,p,e,q,f,r,U,V,s,D,E,F int32
var k,l,W,X,Y,G,H,t,g,u,h,v,Z,aa,w,I int32
var J,K,n,o,ab,ac,ad,L,i,ae,af,N,j,ag,ah,ai int32
var O,x,P,aj,ak,al,am,an,ao,ap,aq,y,ar,as,at,au int32
var av,aw,ax,z,ay,az,aA,aB,aC,A,Q,aD,aE,aF,aG,aH int32
var aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,R,S,aT,c int32
_,_,_,_=aE,aF,aK,aP
d=0
T=m.G0
b=T-480
m.G0=b
if l1==d{c=d
goto b
}
if l2==0{c=d
goto b
}
B=9439286
C=int32(*_u8(a,uint32(l1)))
if C!=0{goto f
}
F=B
g:k=F
l=0
c:W=Fn37838(m,l)
a=m.M
X=int32(*_u8(a,uint32(k)))
Y=Fn37838(m,X)
a=m.M
G=9439286
H=int32(*_u8(a,uint32(l2)))
if H!=0{goto h
}
K=G
i:n=K
o=0
d:ab=Fn37838(m,o)
a=m.M
ac=int32(*_u8(a,uint32(n)))
ad=Fn37838(m,ac)
a=m.M
if W-Y!=0{goto j
}
L=7
k:i=l1+L
ae=Fn10881(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{c=d
goto b
}
if ab-ad!=0{goto l
}
N=7
m:j=l2+N
ag=Fn10881(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{c=d
goto b
}
ai=Fn37778(m,i,j)
a=m.M
if ai== -1{goto n
}
R=1
S=0
Fn8856(m,R,S,S)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c=R
b:m.G0=b+480
return c
f:p=l1+1
e=B
q=6
f=C
o:r=int32(*_u8(a,uint32(e)))
if r==0{k=e
l=f
goto c
}
if q==0{k=e
l=f
goto c
}
if f!=r{goto p
}
q:s=1
D=e+s
E=int32(*_u8(a,uint32(p)))
if E!=0{p=p+s
e=D
q=q-s
f=E
goto o
}
F=D
goto g
p:U=Fn37838(m,f)
a=m.M
V=Fn37838(m,r)
a=m.M
if U!=V{k=e
l=f
goto c
}
goto q
h:t=l2+1
g=G
u=6
h=H
r:v=int32(*_u8(a,uint32(g)))
if v==0{n=g
o=h
goto d
}
if u==0{n=g
o=h
goto d
}
if h!=v{goto s
}
t:w=1
I=g+w
J=int32(*_u8(a,uint32(t)))
if J!=0{t=t+w
g=I
u=u-w
h=J
goto r
}
K=I
goto i
s:Z=Fn37838(m,h)
a=m.M
aa=Fn37838(m,v)
a=m.M
if Z!=aa{n=g
o=h
goto d
}
goto t
j:L=0
goto k
a:return 0
l:N=0
goto m
n:O= *(*int32)(unsafe.Add(a,_consts[5]))
if O==75{goto u
}
aQ=Fn10949(m,O,b+224,256)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
*_i32(a,uint32(b)+64)=aQ
Fn11192(m,l0,l4,l3,2,1,25,8635152,b- -64)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
c=d
goto b
u:x=Fn13998(m,63)
a=m.M
P=0
aj=Fn8840(m,i,j,P,P)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto v
}
aL= *(*int32)(unsafe.Add(a,_consts[5]))
aM=Fn10949(m,aL,b+224,256)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(b)+48)=aM
Fn11192(m,l0,l4,l3,2,0,32,8635152,b+48)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e:aP=Fn13998(m,x)
a=m.M
c=d
goto b
v:al=Fn14104(m,i,b+80)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto w
}
aG= *(*int32)(unsafe.Add(a,_consts[5]))
aH=Fn10949(m,aG,b+224,256)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+32)=aH
Fn11192(m,l0,l4,l3,2,0,28,8635152,b+32)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn13998(m,x)
a=m.M
c=d
goto b
w:an= *_i32(a,uint32(b)+108)
ao= *_i32(a,uint32(b)+112)
ap=Fn14109(m,j,an,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto x
}
y:av= *_i32(a,uint32(b)+104)
aw=Fn14107(m,j,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto z
}
A:aC=m.G0
A=aC-16
m.G0=A
Q=Fn14097(m,i,A+12,28254700,28254704,1)
a=m.M
if Q== -1{goto B
}
aD= *(*int32)(unsafe.Add(a,_consts[81]))
aE=Fn37760(m,Q,aD)
a=m.M
C:m.G0=A+16
aF=Fn13998(m,x)
a=m.M
c=1
goto b
x:y= *(*int32)(unsafe.Add(a,_consts[5]))
ar=Fn10949(m,y,b+224,256)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+16)=ar
at=base.B2i32(y!=63)
Fn11192(m,l0,l4,l3,2,at,31,8635152,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if y!=63{goto e
}
goto y
z:z= *(*int32)(unsafe.Add(a,_consts[5]))
ay=Fn10949(m,z,b+224,256)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b))=ay
aA=base.B2i32(z!=63)
Fn11192(m,l0,l4,l3,2,aA,31,8635152,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if z!=63{goto e
}
goto A
B: *(*int32)(unsafe.Add(a,_consts[5]))=44
goto C
}
func Fn11752(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,W,X,Y,d,Z,u,aa,h,ab,ac,v,w,ad,x,y int32
var z,A,ae,b,af,ag,B,ah,ai,aj,ak,e,i,al,C,D int32
var am,an,E,j,F,ao,ap,c,aq,ar,G,as,at,au,H,I int32
var k,l,J,av,K,aw,L,n,N,o,O,p,f,ax,ay,P int32
var az,aA,aB,aC,Q,R,q,r,S,aD,T,aE,U,s,V,t int32
g=0
W=m.G0
X=m.G4
if W-X<65536{goto l
}
Y=m.G0
d=Y-16
m.G0=d
Z= *_i32(a,uint32(l0)+28)
if Z!=2{goto m
}
h=l0- -64
ab=int32(*_u8(a,uint32(l0)+72))
if ab==6{goto n
}
v=2
w=Fn11520(m,h,v)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if w!=0{b=w
goto d
}
x=h
y=4
z=v
A=9
o:Fn11503(m,A,z,0,y,x)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=d+16
return
l:base.Wasm_trap_unreachable()
for{}
d:af=int32(*_u8(a,uint32(l0)+56))
switch af-6{case 0:goto p
default:case 2:goto q
}
Fn11508(m,1,34,l0+48)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
m:u=2
Fn11502(m,u,u)
a=m.M
aa=m.ExcPending
if aa==0{x=g
y=g
z=g
A=1
goto o
}
a:return
n:ac= *_i32(a,uint32(h))
b=ac
goto d
e:i=Fn13252(m,e+48,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
C=int32(*_u8(a,uint32(l0)+56))
if i!=0{goto r
}
if C==8{goto s
}
aB= *(*int32)(unsafe.Add(a,_consts[82]))
if e!=aB{goto c
}
aC= *_i32(a,uint32(b)+16)
if aC!=8{goto c
}
Q=b+20
R=8956833
if Q==R{goto t
}
q=Q
r=R
S=8
u:aD=int32(*_u8(a,uint32(q)))
T=int32(*_u8(a,uint32(aD)+uint32(_consts[83])))
aE=int32(*_u8(a,uint32(r)))
U=int32(*_u8(a,uint32(aE)+uint32(_consts[83])))
if T==U{goto v
}
t=T-U
f:if t!=0{goto c
}
*_i32(a,uint32(l1)+8)=3
goto b
q:aj= *_i32(a,uint32(l0)+48)
ak= *_i32(a,uint32(aj)+16)
e=ak
goto e
p:ag= *_i32(a,uint32(l0)+48)
B=Fn12028(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if B!=0{e=B
goto e
}
*_i32(a,uint32(l1)+8)=2
goto b
r:D=3
if C==8{j=D
goto g
}
am=int32(*_u8(a,uint32(i)+4))
if am&4==0{j=D
goto g
}
an= *_i32(a,uint32(i)+12)
if an==e{goto w
}
E=2
x:j=E
g: *_i32(a,uint32(l1)+8)=j
goto b
w:E=3
goto x
c: *_i32(a,uint32(l1)+8)=2
goto b
s:F= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(d)+12)=F
ao= *_i32(a,uint32(F)+20)
ap= *_i32(a,uint32(ao)+60)
c=m.T0[ap].(func(*base.Module,int32,int32,int32)int32)(m,d+12,b,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if c==0{goto c
}
ar=int32(*_u8(a,uint32(c)+6))
if ar&4==0{*_i32(a,uint32(l1)+8)=3
goto b
}
G=2
as= *_i32(a,uint32(c)+12)
at= *(*int32)(unsafe.Add(a,_consts[82]))
if as!=at{p=G
goto h
}
au= *_i32(a,uint32(b)+16)
if au!=8{p=G
goto h
}
H=b+20
I=8956833
if H==I{goto y
}
k=H
l=I
J=8
z:av=int32(*_u8(a,uint32(k)))
K=int32(*_u8(a,uint32(av)+uint32(_consts[83])))
aw=int32(*_u8(a,uint32(l)))
L=int32(*_u8(a,uint32(aw)+uint32(_consts[83])))
if K==L{goto A
}
o=K-L
i:if o!=0{goto B
}
O=3
C:p=O
h: *_i32(a,uint32(l1)+8)=p
f= *_i32(a,uint32(c)+8)
ax=int32(*_u8(a,uint32(f)+4))
if ax&64!=0{goto j
}
ay= *_i32(a,uint32(f))
P=ay-1
*_i32(a,uint32(f))=P
if P!=0{goto j
}
Fn11415(m,f)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
j:Fn13573(m,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
y:o=0
goto i
D:o=0
goto i
A:n=1
N=J-n
if N!=0{k=k+n
l=l+n
J=N
goto z
}
goto D
B:O=2
goto C
t:t=0
goto f
k:t=0
goto f
v:s=1
V=S-s
if V!=0{q=q+s
r=r+s
S=V
goto u
}
goto k
goto k
}
func Fn11827(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c,d,e int32
_=d
if l1&64!=0{a=8548377
goto a
}
if l1&32!=0{a=8548432
goto a
}
if l0&l1&65536==0{goto b
}
a=9024578
a:c= *(*int32)(unsafe.Add(b,_consts[84]))
d=Fn11970(m,c,a,0)
b=m.M
e=m.ExcPending
if e!=0{goto c
}
return 0
b:return l0|l1
c:return 0
}
func Fn12331(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var E,F,G,H,d,k,l,I,J,e,n,o,K,p,q,L int32
var g,N,O,h,P,Q,R,S,T,U,b,r,V,W,s,X int32
var Y,t,Z,aa,ab,u,ac,ad,c,v,w,x,ae,i,y,af int32
var f,ag,z,A,B,ah,j,ai,C,aj,D,ak,al,am,an int32
var ao int64
E=m.G0
F=m.G4
if E-F<65536{goto i
}
G=m.G0
m.G0=G-32
*_i32(a,uint32(l0))=l1
H= *_i32(a,uint32(l1)+4)
d=l0+H
k= *_i32(a,uint32(l1)+32)
l=l0+k
I=int32(*_u8(a,uint32(l)+8))
if I==0{goto j
}
e=l
k:n=int32(*_u8(a,uint32(d)+8))
if n!=8{goto l
}
p=d
m:q= *_i32(a,uint32(p))
L= *_i32(a,uint32(l1)+8)
g=l0+L
N=int32(*_u8(a,uint32(g)+8))
if N==6{goto n
}
h=Fn13649(m,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if h!=0{b=h
r=h
goto d
}
Q=int32(*_u8(a,uint32(l1)+27))
if Q&6==0{goto b
}
R= *_i32(a,uint32(l1)+12)
A=0
B=R
o: *_i32(a,uint32(l0+B)+8)=A
b:ah= *_i32(a,uint32(l1)+8)
j=l0+ah
ai=int32(*_u8(a,uint32(j)+9))
if ai==0{goto e
}
C= *_i32(a,uint32(j))
aj= *_i32(a,uint32(C))
D=aj-1
*_i32(a,uint32(C))=D
if D!=0{goto e
}
ak= *_i32(a,uint32(j))
Fn13802(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e:am= *_i32(a,uint32(l0))
an=m.G0
m.G0=an+32
return am+56
i:base.Wasm_trap_unreachable()
for{}
j:Fn12090(m,k,l0)
a=m.M
J=m.ExcPending
if J==0{e=28089048
goto k
}
a:return 0
f:v= *_i32(a,uint32(c)+8)
if v&65280==0{f=c
goto g
}
if v&255==10{goto p
}
i=c
q:y= *_i32(a,uint32(i))
af= *_i32(a,uint32(y))
*_i32(a,uint32(y))=af+1
f=i
g:ag= *_i32(a,uint32(f)+8)
z= *_i32(a,uint32(l1)+12)
ao= *_i64(a,uint32(f))
*_i64(a,uint32(l0+z))=ao
A=ag
B=z
goto o
d:V=int32(*_u8(a,uint32(e)+8))
if V==10{goto r
}
s=e
s:X= *_i32(a,uint32(q)+20)
Y= *_i32(a,uint32(X)+24)
t=m.T0[Y].(func(*base.Module,int32,int32,int32,int32)int32)(m,q,r,s,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if b==0{goto c
}
aa=int32(*_u8(a,uint32(b)+4))
if aa&64!=0{goto c
}
ab= *_i32(a,uint32(b))
u=ab-1
*_i32(a,uint32(b))=u
if u!=0{goto c
}
Fn11415(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:ad=int32(*_u8(a,uint32(l1)+27))
if ad==0{goto b
}
if t==0{goto b
}
c=t
goto f
h:S= *_i32(a,uint32(l1)+8)
Fn12307(m,d,l0+S,l1,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=int32(*_u8(a,uint32(l1)+27))
if U==0{goto b
}
c=28089048
goto f
l:if n!=10{goto h
}
o= *_i32(a,uint32(d))
K=int32(*_u8(a,uint32(o)+16))
if K!=8{goto h
}
p=o+8
goto m
n:O= *_i32(a,uint32(g))
b=0
r=O
goto d
r:W= *_i32(a,uint32(e))
s=W+8
goto s
p:w= *_i32(a,uint32(c))
x=w+8
ae=int32(*_u8(a,uint32(w)+17))
if ae==0{f=x
goto g
}
i=x
goto q
}
func Fn12435(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,D,c,p,q,r,E,d,e,F,G,f,H,s,g,h int32
var i,t,u,v,j,w,k,I,J,K,L,x,N,O,y,z int32
var P,Q,R,S,A,T,U,B,C,V,W,X,Y,l int32
var Z,aa,ab,ac int64
var ad,ae,af,ag,n,o float64
_,_=N,T
b= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(l1)+4)
c=l0+D
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto h
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto i
}
aa= *_i64(a,uint32(c))
ab= *_i64(a,uint32(b))
if aa!=ab{goto a
}
b:A=int32(*_u8(a,uint32(l1)+27))
if A!=34{goto j
}
T=27830836
U= *(*int32)(unsafe.Add(a,_consts[85]))
B=U-1
*(*int32)(unsafe.Add(a,_consts[85]))=B
C= *_i32(a,uint32(l1)+36)
if B==0{goto k
}
l:V=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if V!=1{l=C
goto e
}
W=Fn12112(m,l0,C)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
return W
e:return l
a:x=int32(*_u8(a,uint32(l1)+27))
if x!=34{goto m
}
return l1+56
n:K=Fn13716(m,d,e)
a=m.M
L=m.ExcPending
if L!=0{goto c
}
if K!=0{goto b
}
goto a
d:I=Fn12436(m,l0,l1,c,b)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
l=I
goto e
o:E=int32(*_u8(a,uint32(b)+8))
if E!=6{goto d
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
F=int32(*_i8(a,uint32(d)+20))
if F<=57{goto p
}
q:f= *_i32(a,uint32(d)+16)
H= *_i32(a,uint32(e)+16)
if f!=H{goto a
}
s=20
g=0
if f==g{k=g
goto g
}
h=d+s
i=e+s
t=f
r:u=int32(*_u8(a,uint32(h)))
v=int32(*_u8(a,uint32(i)))
if u==v{goto s
}
k=u-v
g:if k==0{goto b
}
goto a
f:if base.F64_eq(o,n)!=0{goto b
}
goto a
t:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto u
}
af= *_f64(a,uint32(c))
ag= *_f64(a,uint32(b))
n=af
o=ag
goto f
h:switch p-5{case 0:goto t
case 1:goto o
default:goto d
}
i:if q!=5{goto d
}
Z= *_i64(a,uint32(c))
ad= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(Z)
o=ad
goto f
u:if r!=4{goto d
}
ae= *_f64(a,uint32(c))
ac= *_i64(a,uint32(b))
n=ae
o=base.F64_convert_i64_s(ac)
goto f
p:G=int32(*_i8(a,uint32(e)+20))
if G<58{goto n
}
goto q
s:j=1
w=t-j
if w!=0{h=h+j
i=i+j
t=w
goto r
}
k=g
goto g
c:return 0
m:if x!=18{S= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+S)+8)=2
return l1+28
}
N=27830836
O= *(*int32)(unsafe.Add(a,_consts[85]))
y=O-1
*(*int32)(unsafe.Add(a,_consts[85]))=y
z= *_i32(a,uint32(l1)+36)
if y==0{goto v
}
w:P=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if P!=1{l=z
goto e
}
Q=Fn12112(m,l0,z)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
return Q
v: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto w
x:Y= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Y)+8)=3
return l1+28
j:if A!=18{goto x
}
return l1+56
k: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
}
func Fn12438(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,b,E,c,p,q,r,F,d,e,G,H,f,I,s,g int32
var h,i,t,u,v,j,w,k,J,K,L,N,x,O,P,y int32
var z,Q,R,S,T,A,U,V,B,C,W,X,Y,Z,l int32
var aa,ab,ac,ad int64
var ae,af,ag,ah,n,o float64
_,_=O,U
D= *_i32(a,uint32(l1)+8)
b=l0+D
E= *_i32(a,uint32(l1)+4)
c=l0+E
p=int32(*_u8(a,uint32(c)+8))
if p!=4{goto h
}
q=int32(*_u8(a,uint32(b)+8))
if q!=4{goto i
}
ab= *_i64(a,uint32(c))
ac= *_i64(a,uint32(b))
if ab!=ac{goto a
}
b:A=int32(*_u8(a,uint32(l1)+27))
if A!=34{goto j
}
U=27830836
V= *(*int32)(unsafe.Add(a,_consts[85]))
B=V-1
*(*int32)(unsafe.Add(a,_consts[85]))=B
C= *_i32(a,uint32(l1)+36)
if B==0{goto k
}
l:W=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if W!=1{l=C
goto e
}
X=Fn12112(m,l0,C)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
return X
e:return l
a:x=int32(*_u8(a,uint32(l1)+27))
if x!=34{goto m
}
return l1+56
n:L=Fn13716(m,d,e)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if L!=0{goto b
}
goto a
d:J=Fn12436(m,l0,l1,c,b)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
l=J
goto e
o:F=int32(*_u8(a,uint32(b)+8))
if F!=6{goto d
}
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(b))
if d==e{goto b
}
G=int32(*_i8(a,uint32(d)+20))
if G<=57{goto p
}
q:f= *_i32(a,uint32(d)+16)
I= *_i32(a,uint32(e)+16)
if f!=I{goto a
}
s=20
g=0
if f==g{k=g
goto g
}
h=d+s
i=e+s
t=f
r:u=int32(*_u8(a,uint32(h)))
v=int32(*_u8(a,uint32(i)))
if u==v{goto s
}
k=u-v
g:if k==0{goto b
}
goto a
f:if base.F64_eq(o,n)!=0{goto b
}
goto a
t:r=int32(*_u8(a,uint32(b)+8))
if r!=5{goto u
}
ag= *_f64(a,uint32(c))
ah= *_f64(a,uint32(b))
n=ag
o=ah
goto f
h:switch p-5{case 0:goto t
case 1:goto o
default:goto d
}
i:if q!=5{goto d
}
aa= *_i64(a,uint32(c))
ae= *_f64(a,uint32(b))
n=base.F64_convert_i64_s(aa)
o=ae
goto f
u:if r!=4{goto d
}
af= *_f64(a,uint32(c))
ad= *_i64(a,uint32(b))
n=af
o=base.F64_convert_i64_s(ad)
goto f
p:H=int32(*_i8(a,uint32(e)+20))
if H<58{goto n
}
goto q
s:j=1
w=t-j
if w!=0{h=h+j
i=i+j
t=w
goto r
}
k=g
goto g
c:return 0
m:if x!=18{T= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+T)+8)=2
return l1+28
}
O=27830836
P= *(*int32)(unsafe.Add(a,_consts[85]))
y=P-1
*(*int32)(unsafe.Add(a,_consts[85]))=y
z= *_i32(a,uint32(l1)+36)
if y==0{goto v
}
w:Q=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if Q!=1{l=z
goto e
}
R=Fn12112(m,l0,z)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
return R
v: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto w
x:Z= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+Z)+8)=3
return l1+28
j:if A!=18{goto x
}
return l1+56
k: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto l
}
func Fn12713(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var v,w,x,c,y,z,A,b,h,n,o,B,p,f,i,C int32
var D,E,q,F,d,j,G,H,k,I,J,K,e,L,N,g int32
var O,P,Q,R,S,r,T,U,s,V,W,l,X,t,Y,u int32
var Z,aa,ab int32
var ac int64
v=m.G0
w=m.G4
if v-w<65536{goto f
}
x=m.G0
c=x-16
m.G0=c
*_i32(a,uint32(l0))=l1
y= *_i32(a,uint32(l1)+4)
z= *_i32(a,uint32(l1)+8)
A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+A
h=l0+y
n=int32(*_u8(a,uint32(h)+8))
if n!=8{goto g
}
p=h
h:f= *_i32(a,uint32(p))
i=l0+z
C=int32(*_u8(a,uint32(i)+8))
if C!=6{goto i
}
D= *_i32(a,uint32(i))
d=0
j=D
j:G= *_i32(a,uint32(f)+20)
H= *_i32(a,uint32(G)+36)
k=m.T0[H].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,j,5,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k==0{goto k
}
S=int32(*_u8(a,uint32(k)+8))
switch S{case 0:goto l
default:r=k
case 15:goto m
}
n: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=r
b:if d==0{goto c
}
T=int32(*_u8(a,uint32(d)+4))
if T&64!=0{goto c
}
U= *_i32(a,uint32(d))
s=U-1
*_i32(a,uint32(d))=s
if s!=0{goto c
}
Fn11415(m,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
c:W= *_i32(a,uint32(l1)+8)
l=l0+W
X=int32(*_u8(a,uint32(l)+9))
if X==0{goto e
}
t= *_i32(a,uint32(l))
Y= *_i32(a,uint32(t))
u=Y-1
*_i32(a,uint32(t))=u
if u!=0{goto e
}
Z= *_i32(a,uint32(l))
Fn13802(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
e:ab= *_i32(a,uint32(l0))
m.G0=c+16
return ab+28
f:base.Wasm_trap_unreachable()
for{}
i:q=Fn13655(m,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=q
j=q
goto j
d: *_i32(a,uint32(b)+8)=1
goto c
o:Fn12084(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto d
g:switch n{case 0:goto o
default:goto d
case 10:}
o= *_i32(a,uint32(h))
B=int32(*_u8(a,uint32(o)+16))
if B!=8{goto d
}
p=o+8
goto h
a:return 0
k:J= *_i32(a,uint32(f)+20)
K= *_i32(a,uint32(J)+20)
e=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,j,5,c,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b==e{goto p
}
R= *(*int32)(unsafe.Add(a,_consts[33]))
if R==0{r=e
goto n
}
*_i32(a,uint32(b)+8)=15
goto b
p:N=int32(*_u8(a,uint32(e)+8))
if N!=10{goto b
}
g= *_i32(a,uint32(e))
O= *_i32(a,uint32(g))
if O!=1{goto b
}
ac= *_i64(a,uint32(g)+8)
P= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=P
*_i64(a,uint32(e))=ac
Fn11458(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l: *_i32(a,uint32(b)+8)=1
goto b
m: *_i32(a,uint32(b)+8)=15
goto b
}
func Fn12768(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,L,f,N,O,u,v,P,Q,l,R,S,T,U,c,b int32
var w,V,W,X,Y,Z,aa,ab,ac,ad,ae,af,n,ag,ah,x int32
var ai,aj,ak,y,z,g,al,A,am,o,p,B,C,D,h,E int32
var i,F,an,q,j,k,ao,G,ap,aq,H,I,J,r,ar,s int32
var as,at,d,K,au,av,aw,e int32
t=0
L=m.G0
f=L-16
m.G0=f
*_i32(a,uint32(l0))=l1
N= *_i32(a,uint32(l0)+40)
O= *_i32(a,uint32(l1)+12)
u= *_i32(a,uint32(N+O))
if u==t{goto h
}
c=u
i:b= *_i32(a,uint32(c)+228)
if b==0{goto j
}
X=int32(*_u8(a,uint32(l0)+24))
if X!=8{goto c
}
Y= *_i32(a,uint32(l0)+16)
Z= *_i32(a,uint32(Y)+16)
aa= *_i32(a,uint32(b)+12)
if Z==aa{goto c
}
ab=int32(*_u8(a,uint32(b)+4))
if ab&4==0{goto c
}
ac= *_i32(a,uint32(c)+4)
*_i32(a,uint32(f))=ac
Fn13876(m,0,9552361,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0))
e=ae
b:m.G0=f+16
return e
h:v= *_i32(a,uint32(l1)+4)
P= *_i32(a,uint32(v))
Q= *_i32(a,uint32(v)+16)
l=Fn12039(m,P,Q,512)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if l==0{goto k
}
T= *_i32(a,uint32(l0)+40)
U= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(T+U))=l
c=l
goto i
a:return 0
k:S= *_i32(a,uint32(l0))
e=S
goto b
j:w=0
Fn13876(m,w,8639096,w)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(l0))
e=W
goto b
c:af=int32(*_u8(a,uint32(b)))
if af!=2{goto e
}
n= *_i32(a,uint32(b)+36)
if n&1!=0{goto l
}
x=n
m:if x!=0{goto e
}
Fn12102(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e:aj=int32(*_u8(a,uint32(b)+4))
if aj&16!=0{q=c
j=t
goto f
}
ak=int32(*_u8(a,uint32(l0)+24))
if ak!=8{goto g
}
y=776
z= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(z)+16)
if c==g{goto n
}
al=int32(*_u8(a,uint32(c)+16))
if al&1!=0{goto o
}
D=g
p:h= *_i32(a,uint32(D)+8)
E=base.B2i32(h==c)
if h==c{i=E
goto d
}
if h!=0{D=h
goto p
}
i=E
d:F=i
q:if F==0{goto g
}
an= *_i32(a,uint32(l0)+16)
q=an
j=y
f:k= *_i32(a,uint32(l1)+16)
ao= *_i32(a,uint32(b)+44)
G=k+ao+3
ap=int32(*_u8(a,uint32(b)))
if ap!=1{goto r
}
J=G
s:r=J<<4
ar= *(*int32)(unsafe.Add(a,_consts[87]))
s= *(*int32)(unsafe.Add(a,_consts[88]))
if uint32(ar-s)<uint32(r){goto t
}
*(*int32)(unsafe.Add(a,_consts[88]))=s+r
d=s
K=j
u: *_i32(a,uint32(d)+28)=k
*_i32(a,uint32(d)+24)=K
*_i32(a,uint32(d)+16)=q
*_i32(a,uint32(d)+12)=b
au= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=au
e=l1+28
goto b
l:ag= *(*int32)(unsafe.Add(a,_consts[35]))
ah= *_i32(a,uint32(ag+n))
x=ah
goto m
g:Fn12077(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0))
e=aw
goto b
n:q=z
j=y
goto f
o:A= *_i32(a,uint32(g)+312)
if A==0{goto v
}
am= *_i32(a,uint32(g)+328)
o=am
p=A-1
w:B= *_i32(a,uint32(o))
C=base.B2i32(B==c)
if B==c{i=C
goto d
}
if p!=0{o=o+4
p=p-1
goto w
}
i=C
goto d
v:F=0
goto q
r:aq= *_i32(a,uint32(b)+60)
H= *_i32(a,uint32(b)+20)
if uint32(H)<uint32(k){goto x
}
I=k
y:J=aq+G-I
goto s
x:I=H
goto y
t:as=Fn12045(m,r)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=as
K=j|262144
goto u
}
func Fn12776(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,K,i,L,c,N,O,b,t,P,Q,R,S,T,U,V int32
var W,X,Y,Z,o,aa,ab,u,ac,ad,ae,v,w,j,af,x int32
var ag,p,q,y,z,A,k,B,l,C,ah,ai,aj,ak,D,E int32
var al,am,f,e,n,an,F,ao,ap,G,H,I,r,aq,s,ar int32
var as,d,J,at,g int32
h=0
K=m.G0
i=K-16
m.G0=i
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
c=Fn12035(m,h,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if c==0{goto g
}
b= *_i32(a,uint32(c)+228)
if b==0{goto h
}
R=int32(*_u8(a,uint32(l0)+24))
if R!=8{goto d
}
S= *_i32(a,uint32(l0)+16)
T= *_i32(a,uint32(S)+16)
U= *_i32(a,uint32(b)+12)
if T==U{goto d
}
V=int32(*_u8(a,uint32(b)+4))
if V&4==0{goto d
}
W= *_i32(a,uint32(c)+4)
*_i32(a,uint32(i))=W
Fn13876(m,0,9552361,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0))
g=Y
b:m.G0=i+16
return g
a:return 0
g:O= *_i32(a,uint32(l0))
g=O
goto b
h:t=0
Fn13876(m,t,8639096,t)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l0))
g=Q
goto b
d:Z=int32(*_u8(a,uint32(b)))
if Z!=2{goto f
}
o= *_i32(a,uint32(b)+36)
if o&1!=0{goto i
}
u=o
j:if u!=0{goto f
}
Fn12102(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f:ad=int32(*_u8(a,uint32(b)+4))
if ad&16==0{goto k
}
ak= *_i32(a,uint32(l1)+4)
D=1
if uint32(D)<uint32(ak&15-D){f=c
e=h
goto c
}
E= *_i32(a,uint32(l0)+16)
al=int32(*_u8(a,uint32(l0)+24))
if al!=8{f=E
e=h
goto c
}
am= *_i32(a,uint32(E)+16)
f=am
e=h
c:n= *_i32(a,uint32(l1)+16)
an= *_i32(a,uint32(b)+44)
F=n+an+3
ao=int32(*_u8(a,uint32(b)))
if ao!=1{goto l
}
I=F
m:r=I<<4
aq= *(*int32)(unsafe.Add(a,_consts[87]))
s= *(*int32)(unsafe.Add(a,_consts[88]))
if uint32(aq-s)<uint32(r){goto n
}
*(*int32)(unsafe.Add(a,_consts[88]))=s+r
d=s
J=e
o: *_i32(a,uint32(d)+28)=n
*_i32(a,uint32(d)+24)=J
*_i32(a,uint32(d)+16)=f
*_i32(a,uint32(d)+12)=b
at= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=at
g=l1+28
goto b
i:aa= *(*int32)(unsafe.Add(a,_consts[35]))
ab= *_i32(a,uint32(aa+o))
u=ab
goto j
k:ae=int32(*_u8(a,uint32(l0)+24))
if ae!=8{goto p
}
v=776
w= *_i32(a,uint32(l0)+16)
j= *_i32(a,uint32(w)+16)
if c==j{goto q
}
af=int32(*_u8(a,uint32(c)+16))
if af&1!=0{goto r
}
A=j
s:k= *_i32(a,uint32(A)+8)
B=base.B2i32(k==c)
if k==c{l=B
goto e
}
if k!=0{A=k
goto s
}
l=B
e:C=l
t:if C!=0{ah= *_i32(a,uint32(l0)+16)
f=ah
e=v
goto c
}
p:Fn12077(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0))
g=aj
goto b
q:f=w
e=v
goto c
r:x= *_i32(a,uint32(j)+312)
if x==0{goto u
}
ag= *_i32(a,uint32(j)+328)
p=ag
q=x-1
v:y= *_i32(a,uint32(p))
z=base.B2i32(y==c)
if y==c{l=z
goto e
}
if q!=0{p=p+4
q=q-1
goto v
}
l=z
goto e
u:C=0
goto t
l:ap= *_i32(a,uint32(b)+60)
G= *_i32(a,uint32(b)+20)
if uint32(G)<uint32(n){goto w
}
H=n
x:I=ap+F-H
goto m
w:H=G
goto x
n:ar=Fn12045(m,r)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=ar
J=e|262144
goto o
}
func Fn12846(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,b,D,d,E,g,o,p,F,e,q,r,s,G int32
var t,h,H,I,i,J,K,L,N,c,j,O,P,f,Q,R int32
var S,T,k,U,V,u,W,X,Y,Z,v,aa,ab,l,ac,w int32
var ad,x,ae,af,ag,n,ah,y,ai,z,aj,ak,al int32
A=m.G0
B=m.G4
if A-B<65536{goto h
}
C=m.G0
b=C-16
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
D= *_i32(a,uint32(l1)+8)
d=l0+D
E= *_i32(a,uint32(l1)+4)
g=l0+E
o=int32(*_u8(a,uint32(g)+8))
if o==12{goto i
}
e=g
q=o
j:r=q&255
if r!=8{goto k
}
t=e
l:h= *_i32(a,uint32(t))
H=int32(*_u8(a,uint32(d)+8))
if H==6{goto m
}
i=Fn13649(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if i!=0{c=i
j=i
goto d
}
K=int32(*_u8(a,uint32(l1)+27))
if K&6==0{goto b
}
L= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+L)+8)=0
b:ab= *_i32(a,uint32(l1)+8)
l=l0+ab
ac=int32(*_u8(a,uint32(l)+9))
if ac==0{goto e
}
w= *_i32(a,uint32(l))
ad= *_i32(a,uint32(w))
x=ad-1
*_i32(a,uint32(w))=x
if x!=0{goto e
}
ae= *_i32(a,uint32(l))
Fn13802(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e:ag= *_i32(a,uint32(l1)+4)
n=l0+ag
ah=int32(*_u8(a,uint32(n)+9))
if ah==0{goto f
}
y= *_i32(a,uint32(n))
ai= *_i32(a,uint32(y))
z=ai-1
*_i32(a,uint32(y))=z
if z!=0{goto f
}
aj= *_i32(a,uint32(n))
Fn13802(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f:al= *_i32(a,uint32(l0))
m.G0=b+16
return al+28
h:base.Wasm_trap_unreachable()
for{}
d:O= *_i32(a,uint32(h)+20)
P= *_i32(a,uint32(O)+36)
f=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,j,2,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if f!=0{goto n
}
Fn12845(m,h,j,b,l1,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:if c==0{goto b
}
Y=int32(*_u8(a,uint32(c)+4))
if Y&64!=0{goto b
}
Z= *_i32(a,uint32(c))
v=Z-1
*_i32(a,uint32(c))=v
if v!=0{goto b
}
Fn11415(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
g:Fn12307(m,e,d,l1,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
i:p= *_i32(a,uint32(g))
F=int32(*_u8(a,uint32(p)+8))
e=p
q=F
goto j
k:if r!=10{goto g
}
s= *_i32(a,uint32(e))
G=int32(*_u8(a,uint32(s)+16))
if G!=8{goto g
}
t=s+8
goto l
m:I= *_i32(a,uint32(d))
c=0
j=I
goto d
a:return 0
n:R=int32(*_u8(a,uint32(f)+8))
if R==15{goto o
}
k= *_i32(a,uint32(b)+8)
if k==0{goto p
}
V= *_i32(a,uint32(k)+28)
if V&33554431!=0{goto q
}
u=0
r:Fn12419(m,f,u,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
o:S=int32(*_u8(a,uint32(l1)+27))
if S==0{goto c
}
T= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+T)+8)=1
goto c
p:Fn12419(m,f,0,l1,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto c
q:u=k
goto r
}
func Fn12888(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,D,j,k,l,E,F,e,G,H,I,J,g,K int32
var c,n,o,L,p,N,O,P,Q,f,R,S,q,T,b,U int32
var h,V,r,W,s,X,Y,Z,aa,t,ab,u,ac,ad,v,w int32
var ae,af,ag,x,y,ah,z,ai,aj,i,d,ak int32
_,_=ac,af
A=m.G0
B=m.G4
if A-B<65536{goto g
}
C=m.G0
m.G0=C-32
*_i32(a,uint32(l0))=l1
D= *_i32(a,uint32(l1)+4)
j=l0+D
k= *_i32(a,uint32(l1)+8)
l=l0+k
E=int32(*_u8(a,uint32(l)+8))
if E==0{goto h
}
e=l
i:G=int32(*_u8(a,uint32(j)+8))
if G!=8{goto j
}
I=int32(*_u8(a,uint32(e)+8))
if I==6{goto k
}
g=Fn13649(m,e)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if g==0{b=0
goto b
}
c=g
n=g
l:o= *_i32(a,uint32(j))
L= *_i32(a,uint32(l1)+16)
p=L&1
N= *_i32(a,uint32(o)+20)
O= *_i32(a,uint32(N)+40)
P=m.T0[O].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,n,p,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=P^p
if c==0{b=f
goto b
}
R=int32(*_u8(a,uint32(c)+4))
if R&64!=0{b=f
goto b
}
S= *_i32(a,uint32(c))
q=S-1
*_i32(a,uint32(c))=q
if q!=0{b=f
goto b
}
Fn11415(m,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b=f
b:U= *_i32(a,uint32(l1)+4)
h=l0+U
V=int32(*_u8(a,uint32(h)+9))
if V==0{goto d
}
r= *_i32(a,uint32(h))
W= *_i32(a,uint32(r))
s=W-1
*_i32(a,uint32(r))=s
if s!=0{goto d
}
X= *_i32(a,uint32(h))
Fn13802(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
d:Z= *(*int32)(unsafe.Add(a,_consts[33]))
if Z!=0{goto m
}
t=int32(*_u8(a,uint32(l1)+27))
if t!=18{goto n
}
if b!=0{goto o
}
ac=27830836
ad= *(*int32)(unsafe.Add(a,_consts[85]))
v=ad-1
*(*int32)(unsafe.Add(a,_consts[85]))=v
w= *_i32(a,uint32(l1)+36)
if v==0{goto p
}
q:ae=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if ae==1{z=w
goto e
}
i=w
f:d=i
c:ak=m.G0
m.G0=ak+32
return d
g:base.Wasm_trap_unreachable()
for{}
h:Fn12090(m,k,l0)
a=m.M
F=m.ExcPending
if F==0{e=28089048
goto i
}
a:return 0
j:H= *_i32(a,uint32(l1)+16)
b=H&1
goto b
k:J= *_i32(a,uint32(e))
c=0
n=J
goto l
m:aa= *_i32(a,uint32(l0))
d=aa
goto c
e:ai=Fn12112(m,l0,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
i=ai
goto f
r:if b==0{goto s
}
af=27830836
ag= *(*int32)(unsafe.Add(a,_consts[85]))
x=ag-1
*(*int32)(unsafe.Add(a,_consts[85]))=x
y= *_i32(a,uint32(l1)+36)
if x==0{goto t
}
u:ah=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if ah!=1{i=y
goto f
}
z=y
goto e
n:if t==34{goto r
}
ab= *_i32(a,uint32(l1)+12)
if b!=0{goto v
}
u=2
w: *_i32(a,uint32(l0+ab)+8)=u
d=l1+28
goto c
v:u=3
goto w
o:d=l1+56
goto c
p: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
s:d=l1+56
goto c
t: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto u
}
func Fn12894(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,B,C,D,g,j,k,E,F,e,l,n,G,o,H,I int32
var J,K,h,L,c,p,q,N,r,O,P,Q,R,f,S,T int32
var s,U,b,V,W,t,X,u,Y,Z,v,w,aa,ab,ac,x int32
var y,ad,z,ae,af,i,d,ag int32
_,_=Y,ab
A=m.G0
B=m.G4
if A-B<65536{goto f
}
C=m.G0
m.G0=C-32
*_i32(a,uint32(l0))=l1
D= *_i32(a,uint32(l1)+4)
g=l0+D
j= *_i32(a,uint32(l1)+8)
k=l0+j
E=int32(*_u8(a,uint32(k)+8))
if E==0{goto g
}
e=k
h:l=int32(*_u8(a,uint32(g)+8))
if l!=8{goto i
}
o=g
j:H=int32(*_u8(a,uint32(e)+8))
if H!=6{goto k
}
I= *_i32(a,uint32(e))
c=0
p=I
l:q= *_i32(a,uint32(o))
N= *_i32(a,uint32(l1)+16)
r=N&1
O= *_i32(a,uint32(q)+20)
P= *_i32(a,uint32(O)+40)
Q=m.T0[P].(func(*base.Module,int32,int32,int32,int32)int32)(m,q,p,r,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
f=Q^r
if c==0{b=f
goto a
}
S=int32(*_u8(a,uint32(c)+4))
if S&64!=0{b=f
goto a
}
T= *_i32(a,uint32(c))
s=T-1
*_i32(a,uint32(c))=s
if s!=0{b=f
goto a
}
Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
b=f
a:V= *(*int32)(unsafe.Add(a,_consts[33]))
if V!=0{goto m
}
t=int32(*_u8(a,uint32(l1)+27))
if t!=18{goto n
}
if b!=0{goto o
}
Y=27830836
Z= *(*int32)(unsafe.Add(a,_consts[85]))
v=Z-1
*(*int32)(unsafe.Add(a,_consts[85]))=v
w= *_i32(a,uint32(l1)+36)
if v==0{goto p
}
q:aa=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if aa==1{z=w
goto d
}
i=w
e:d=i
c:ag=m.G0
m.G0=ag+32
return d
f:base.Wasm_trap_unreachable()
for{}
g:Fn12090(m,j,l0)
a=m.M
F=m.ExcPending
if F==0{e=28089048
goto h
}
b:return 0
k:h=Fn13649(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if h==0{b=0
goto a
}
c=h
p=h
goto l
r:K= *_i32(a,uint32(l1)+16)
b=K&1
goto a
s:J= *_i32(a,uint32(l1)+16)
b=J&1
goto a
i:if l!=10{goto r
}
n= *_i32(a,uint32(g))
G=int32(*_u8(a,uint32(n)+16))
if G!=8{goto s
}
o=n+8
goto j
m:W= *_i32(a,uint32(l0))
d=W
goto c
d:ae=Fn12112(m,l0,z)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
i=ae
goto e
t:if b==0{goto u
}
ab=27830836
ac= *(*int32)(unsafe.Add(a,_consts[85]))
x=ac-1
*(*int32)(unsafe.Add(a,_consts[85]))=x
y= *_i32(a,uint32(l1)+36)
if x==0{goto v
}
w:ad=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if ad!=1{i=y
goto e
}
z=y
goto d
n:if t==34{goto t
}
X= *_i32(a,uint32(l1)+12)
if b!=0{goto x
}
u=2
y: *_i32(a,uint32(l0+X)+8)=u
d=l1+28
goto c
x:u=3
goto y
o:d=l1+56
goto c
p: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto q
u:d=l1+56
goto c
v: *(*int32)(unsafe.Add(a,_consts[85]))=65536
m.Gophper.Yield(m)
a=m.M
goto w
}
func Fn12972(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var C,D,E,k,l,F,G,n,H,I,J,e,K,o,L,p int32
var N,O,P,q,Q,R,S,f,T,r,U,s,V,W,X,Y int32
var c,t,u,d,v,Z,w,aa,g,b,ab,ac,ad,h,ae,x int32
var af,y,ag,ah,i,ai,aj,ak,al,am,z,an,ao,ap,j,aq int32
var A,ar,B,as,at,au,av int32
*_i32(a,uint32(l0))=l1
C=int32(*_u8(a,uint32(l1)+26))
switch C{case 0:goto h
case 1:goto i
default:}
X= *_i32(a,uint32(l1)+8)
Y= *_i32(a,uint32(l0+X))
c=Y
d:t= *_i32(a,uint32(l1)+4)
u=int32(*_u8(a,uint32(l1)+25))
if u==1{i=t
goto e
}
d=l0+t
v=int32(*_u8(a,uint32(d)+8))
if v==6{i=d
goto e
}
if u!=8{g=d
goto g
}
if v!=0{g=d
goto g
}
Fn12084(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
w=28089048
aa=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if aa==6{i=w
goto e
}
g=w
g:b=Fn13649(m,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if b!=0{goto j
}
ac=int32(*_u8(a,uint32(l1)+25))
if ac&6==0{goto a
}
ad= *_i32(a,uint32(l1)+4)
h=l0+ad
ae=int32(*_u8(a,uint32(h)+9))
if ae==0{goto a
}
x= *_i32(a,uint32(h))
af= *_i32(a,uint32(x))
y=af-1
*_i32(a,uint32(x))=y
if y!=0{goto a
}
ag= *_i32(a,uint32(h))
Fn13802(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
a:av= *_i32(a,uint32(l0))
return av
h:P= *_i32(a,uint32(l1)+8)
q=Fn12035(m,0,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if q!=0{c=q
goto d
}
R=int32(*_u8(a,uint32(l1)+25))
if R&6==0{goto a
}
S= *_i32(a,uint32(l1)+4)
f=l0+S
T=int32(*_u8(a,uint32(f)+9))
if T==0{goto a
}
r= *_i32(a,uint32(f))
U= *_i32(a,uint32(r))
s=U-1
*_i32(a,uint32(r))=s
if s!=0{goto a
}
V= *_i32(a,uint32(f))
Fn13802(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
i:D= *_i32(a,uint32(l0)+40)
E= *_i32(a,uint32(l1)+16)
k= *_i32(a,uint32(D+E))
if k!=0{c=k
goto d
}
l= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(l))
G= *_i32(a,uint32(l)+16)
n=Fn12039(m,F,G,512)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if n!=0{c=n
goto d
}
I=int32(*_u8(a,uint32(l1)+25))
if I&6==0{goto a
}
J= *_i32(a,uint32(l1)+4)
e=l0+J
K=int32(*_u8(a,uint32(e)+9))
if K==0{goto a
}
o= *_i32(a,uint32(e))
L= *_i32(a,uint32(o))
p=L-1
*_i32(a,uint32(o))=p
if p!=0{goto a
}
N= *_i32(a,uint32(e))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O==0{goto a
}
b:return 0
c:ao=int32(*_u8(a,uint32(l1)+25))
if ao&6==0{goto f
}
ap= *_i32(a,uint32(l1)+4)
j=l0+ap
aq=int32(*_u8(a,uint32(j)+9))
if aq==0{goto f
}
A= *_i32(a,uint32(j))
ar= *_i32(a,uint32(A))
B=ar-1
*_i32(a,uint32(A))=B
if B!=0{goto f
}
as= *_i32(a,uint32(j))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
f:au= *_i32(a,uint32(l0))
return au+28
j:Fn13584(m,c,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{goto c
}
am= *_i32(a,uint32(b))
z=am-1
*_i32(a,uint32(b))=z
if z!=0{goto c
}
Fn11415(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto c
e:ai= *_i32(a,uint32(i))
Fn13584(m,c,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
goto c
goto c
}
func Fn13293(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ae,af,ag,b,x,y,z,A,j,c,B,k,l,n,o,p int32
var C,D,ah,E,ai,F,G,f,q,aj,r,s,t,H,I,J int32
var u,K,v,L,N,ak,al,am,an,ao,ap,aq,ar,w,O,as int32
var P,at,au,Q,av,aw,ax,ay,g,h,R,az,aA,aB,aC,S int32
var aD,aE,aF,T,aG int32
var U,V,aH,aI,aJ,aK,aL,aM,aN,aO,e,W,d,aP,X,aQ int64
var Y,aR,Z,aS,aa,aT,ab,aU,ac,aV,ad,i,aW,aX,aY int64
_,_=am,aq
ae=m.G0
af=m.G4
if ae-af<65536{goto l
}
ag=m.G0
m.G0=ag-32
U=5381
if 8<=uint32(l2){goto m
}
c=l1
B=l2
d=U
n:switch B-1{case 0:C=c
ac=d
goto c
case 1:p=c
ab=d
goto d
case 2:o=c
aa=d
goto e
case 3:n=c
Z=d
goto f
case 4:l=c
Y=d
goto g
case 5:k=c
X=d
goto h
case 6:goto o
default:ad=d
}
p:i=ad|int64(-9223372036854775807-1)
D= *_i32(a,uint32(l0)+8)
if D&12!=0{goto q
}
E= *_i32(a,uint32(l0)+16)
ai= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(E+(ai|base.I32_wrap_i64(i))<<2))
if F== -1{goto i
}
G=F
r:f=G+E
aW= *_i64(a,uint32(f)+16)
if aW!=i{goto b
}
q= *_i32(a,uint32(f)+24)
if q==0{goto b
}
aj= *_i32(a,uint32(q)+16)
if aj!=l2{goto b
}
r=0
if l2==r{v=r
goto j
}
s=q+20
t=l1
H=l2
s:I=int32(*_u8(a,uint32(s)))
J=int32(*_u8(a,uint32(t)))
if I==J{goto t
}
v=I-J
j:if v==0{goto u
}
b:L= *_i32(a,uint32(f)+12)
if L!= -1{G=L
goto r
}
i:ao= *_i32(a,uint32(l0)+20)
ap= *_i32(a,uint32(l0)+28)
if uint32(ao)<uint32(ap){goto k
}
aq=Fn13288(m,l0,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
k:w= *_i32(a,uint32(l0)+20)
O=1
*_i32(a,uint32(l0)+20)=w+O
as= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=as+O
P=(l2+28)& -8
at= *_i32(a,uint32(l0)+16)
au= *_i32(a,uint32(l0)+4)
Q=au&128
if Q!=0{goto v
}
ax=Fn11462(m,P)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g=ax
w:h=w<<5+at
*_i32(a,uint32(g)+16)=l2
*_i32(a,uint32(g))=1
*_i32(a,uint32(g)+4)=Q|22
R=g+20
if l2!=0{goto x
}
y:az=0
*_u8(a,uint32(l2+R))=uint8(az)
*_i32(a,uint32(h)+24)=g
*_i64(a,uint32(h)+16)=i
aA= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=aA& -17
*_i64(a,uint32(g)+8)=i
aY= *_i64(a,uint32(l3))
aB= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(h)+8)=aB
*_i64(a,uint32(h))=aY
aC= *_i32(a,uint32(l0)+12)
S=(aC|base.I32_wrap_i64(i))<<2
aD= *_i32(a,uint32(l0)+16)
aE= *_i32(a,uint32(S+aD))
*_i32(a,uint32(h)+12)=aE
aF= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(aF+S))=w<<5
T=h
z:aG=m.G0
m.G0=aG+32
return T
l:base.Wasm_trap_unreachable()
for{}
m:b=l1
x=l2
V=U
A:y=7
aH=int64(*_i8(a,uint32(b+y)))
aI=int64(*_i8(a,uint32(b+6)))
aJ=int64(*_i8(a,uint32(b+5)))
aK=int64(*_i8(a,uint32(b+4)))
aL=int64(*_i8(a,uint32(b+3)))
aM=int64(*_i8(a,uint32(b+2)))
aN=int64(*_i8(a,uint32(b+1)))
aO=int64(*_i8(a,uint32(b)))
e=33
W=aH+(aI+(aJ+(aK+(aL+(aM+(aN+(aO+V*e)*e)*e)*e)*e)*e)*e)*e
z=8
A=b+z
j=x-z
if uint32(y)<uint32(j){b=A
x=j
V=W
goto A
}
c=A
B=j
d=W
goto n
c:aV=int64(*_i8(a,uint32(C)))
ad=aV+ac*33
goto p
d:aU=int64(*_i8(a,uint32(p)))
C=p+1
ac=aU+ab*33
goto c
e:aT=int64(*_i8(a,uint32(o)))
p=o+1
ab=aT+aa*33
goto d
f:aS=int64(*_i8(a,uint32(n)))
o=n+1
aa=aS+Z*33
goto e
g:aR=int64(*_i8(a,uint32(l)))
n=l+1
Z=aR+Y*33
goto f
h:aQ=int64(*_i8(a,uint32(k)))
l=k+1
Y=aQ+X*33
goto g
o:aP=int64(*_i8(a,uint32(c)))
k=c+1
X=aP+d*33
goto h
B:am=Fn13267(m,l0,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto i
q:if D&8==0{goto B
}
Fn13265(m,l0)
a=m.M
ah=m.ExcPending
if ah==0{goto k
}
a:return 0
u:N= *_i32(a,uint32(l0)+48)
if N!=0{goto C
}
D:aX= *_i64(a,uint32(l3))
al= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(f)+8)=al
*_i64(a,uint32(f))=aX
T=f
goto z
t:u=1
K=H-u
if K!=0{s=s+u
t=t+u
H=K
goto s
}
v=r
goto j
C:m.T0[N].(func(*base.Module,int32))(m,f)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto D
v:av=Fn11413(m,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
g=av
goto w
x:base.MemoryCopy(m,R,l1,l2)
goto y
}
func Fn14403(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,e,f,i,q,r,A,B,C,D,g,E,F,G,H,s int32
var c,t,u,j,d,v,k,w,I,J,K,L,l,h,x,n int32
var y,N,O,P,Q,b,o,R,S,p int32
z=m.G0
e=z-16
m.G0=e
f= *_i32(a,uint32(l1)+8)
i=int32(*_u8(a,uint32(f)))
q=i-10
if int32(1)<<(uint(q)%32)&4194313!=0{goto i
}
r=0
j:if r!=0{goto e
}
if i!=226{goto k
}
B=int32(*_u8(a,uint32(f)+1))
if B!=128{goto c
}
C=int32(*_u8(a,uint32(f)+2))
if C==168{goto e
}
D=int32(*_u8(a,uint32(f)+2))
if D!=169{goto c
}
e:g=0
*_u8(a,uint32(e)+15)=uint8(g)
E=int32(*_u8(a,uint32(l0)+68))
F=E+48
*_u8(a,uint32(e)+14)=uint8(F)
G=Fn14393(m,l0,e+14,g,g,g)
a=m.M
H=m.ExcPending
if H!=0{goto g
}
if G==0{p=g
goto h
}
c:s=0
*_i32(a,uint32(l0)+180)=s
c=9510599
t= *_i32(a,uint32(l1))
u= *_i32(a,uint32(l1)+4)
if t==u{b=c
goto a
}
j=u+2
l:d=j-1
v=int32(*_i8(a,uint32(j-3)))
if v< -64{j=d
goto l
}
k=v&255
switch k-10{case 0,3:goto f
case 1,2:b=c
goto a
default:}
w=d-1
if k!=226{goto m
}
J=int32(*_u8(a,uint32(w)))
if J!=128{b=c
goto a
}
K=int32(*_u8(a,uint32(d)))
if K==168{goto f
}
L=int32(*_u8(a,uint32(d)))
if L!=169{b=c
goto a
}
f:if d-2==t{goto d
}
l=d
n:h=l-1
x=int32(*_i8(a,uint32(l-3)))
if x< -64{l=h
goto n
}
n=x&255
switch n-10{case 0,3:goto d
case 1,2:goto b
default:}
y=h-1
if n!=226{goto o
}
O=int32(*_u8(a,uint32(y)))
if O!=128{goto b
}
P=int32(*_u8(a,uint32(h)))
if P==168{goto d
}
Q=int32(*_u8(a,uint32(h)))
if Q!=169{goto b
}
d: *_i32(a,uint32(l0)+180)=2
b=9510954
a:o=0
R=Fn14393(m,l0,b,o,o,o)
a=m.M
S=m.ExcPending
if S!=0{goto g
}
if R==0{p=s
goto h
}
b:p=1
h:m.G0=e+16
return p
i:r=base.B2i32(uint32(q)<=22)
goto j
k:if i!=194{goto c
}
A=int32(*_u8(a,uint32(f)+1))
if A==133{goto e
}
goto c
g:return 0
m:if k!=194{b=c
goto a
}
I=int32(*_u8(a,uint32(w)))
if I==133{goto f
}
b=c
goto a
o:if n!=194{goto b
}
N=int32(*_u8(a,uint32(y)))
if N==133{goto d
}
goto b
goto b
}
func Fn14416(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,g,p,q,R,S,x,T,U,y,z,V,j,A,W,B int32
var C,r,D,k,X,c,E,Y,d,h,l,s,n,i,Z,t int32
var F,u,aa,ab,e,ac,ad,ae,af,ag,ah,ai,aj,f,o,v int32
var w,G,ak,al,am,H,I,J,an,K,ao,b,ap,L int32
var aq,ar,N,O,as,P int64
Q=m.G0
g=Q-16
m.G0=g
p= *_i32(a,uint32(l0)+188)
q=p-24
R= *_i32(a,uint32(q))
if R==0{goto b
}
S= *_i32(a,uint32(p-20))
if S==0{goto b
}
x=p-12
aq= *_i64(a,uint32(x))
T= *_i32(a,uint32(x)+8)
*_i32(a,uint32(l0)+40)=T
*_i64(a,uint32(l0)+32)=aq
*_i32(a,uint32(l0)+28)=8415992
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9577262
ar= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+16)=ar
U= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+24)=U
d:L=0
e:m.G0=g+16
return L
b: *_i32(a,uint32(q))=0
y= *_i32(a,uint32(l0)+132)
if y!=0{goto f
}
g:z=0
*_i32(a,uint32(l0)+176)=z
N= *_i64(a,uint32(l0)+112)
V= *_i32(a,uint32(l0)+112)
j=1
*_i32(a,uint32(l0)+112)=V+j
A= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=A+j
W= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=W-j
B= *_i32(a,uint32(l0)+76)
C=int32(*_i8(a,uint32(B)))
if z<=C{k=j
goto a
}
r=C&255
if r&224==192{k=2
goto a
}
if r&240==224{k=3
goto a
}
if r&248==240{goto h
}
D=0
i:k=D
a: *_i32(a,uint32(l0)+76)=k+B
*_i64(a,uint32(g))=0
*_i32(a,uint32(g)+8)=0
O= *_i64(a,uint32(l0)+112)
X= *_i32(a,uint32(l0)+120)
c=l0+148
E= *_i32(a,uint32(l0)+148)
Y= *_i32(a,uint32(l0)+140)
if E==Y{goto j
}
b=E
k: *_i32(a,uint32(c))=b+40
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+36)=X
*_i32(a,uint32(b)+24)=A
as= *_i64(a,uint32(g))
*_i64(a,uint32(b)+4)=as
ap= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+12)=ap
P= -4294967296
*_i64(a,uint32(b)+28)=base.I64_extend_i32_u(base.I32_wrap_i64(O))|O&P
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(base.I32_wrap_i64(N))|N&P
L=1
goto e
f: *_i32(a,uint32(l0)+188)=q
*_i32(a,uint32(l0)+132)=y-1
goto g
h:D=4
goto i
l: *_i32(a,uint32(l0))=1
goto d
j:d=l0+136
h=l0+144
l=l0+140
s= *_i32(a,uint32(l))
n= *_i32(a,uint32(c))
i= *_i32(a,uint32(d))
Z= *_i32(a,uint32(h))
if i!=Z{f=s
o=i
v=n
goto c
}
if s!=n{f=s
o=i
v=n
goto c
}
t=1
F=(n-i)<<(uint(t)%32)
if uint32(F)<=uint32(t){goto m
}
u=F
n:if i!=0{goto o
}
ab=Fn38022(m,u)
a=m.M
e=ab
p:if e==0{goto q
}
ac= *_i32(a,uint32(h))
ad= *_i32(a,uint32(d))
*_i32(a,uint32(h))=e+(ac-ad)
ae= *_i32(a,uint32(c))
af= *_i32(a,uint32(d))
*_i32(a,uint32(c))=e+(ae-af)
ag= *_i32(a,uint32(l))
ah= *_i32(a,uint32(d))
*_i32(a,uint32(l))=e+(ag-ah)<<1
*_i32(a,uint32(d))=e
ai= *_i32(a,uint32(l))
aj= *_i32(a,uint32(c))
f=ai
o=e
v=aj
c:if f==v{goto r
}
s:K=1
t:if K==0{goto l
}
ao= *_i32(a,uint32(c))
b=ao
goto k
m:u=t
goto n
o:aa=Fn38025(m,i,u)
a=m.M
e=aa
goto p
q:K=0
goto t
r:w= *_i32(a,uint32(h))
if f==w{goto u
}
G=f-w
if G!=0{goto v
}
w:ak= *_i32(a,uint32(d))
al= *_i32(a,uint32(h))
am= *_i32(a,uint32(c))
H=al
I=ak
J=am
x: *_i32(a,uint32(c))=J-H+I
an= *_i32(a,uint32(d))
*_i32(a,uint32(h))=an
goto s
u:H=f
I=o
J=f
goto x
v:base.MemoryCopy(m,o,w,G)
goto w
}
func Fn14513(m*base.Module,l0 int32,l1 int32){a:=m.M
var L,b,N,O,o,d,e,p,P,q,h,i,Q,r,R,S int32
var c,s,t,u,v,w,T,f,x,j,g,y,k,l,U,z int32
var A,V,W,B,C,D,X,E,n,F,G,H,I,J,Y,K int32
var Z int64
L=m.G0
b=L-32
m.G0=b
N= *(*int32)(unsafe.Add(a,_consts[90]))
*_i32(a,uint32(b)+24)=N
Z= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(b)+16)=Z
O= *_i32(a,uint32(l0)+uint32(_consts[92]))
if O!=3{goto b
}
o= *_i32(a,uint32(l1)+20)
if o==0{goto b
}
d=o
e=1
e:p= *_i32(a,uint32(d)+4)
if p==0{c=e
goto c
}
P= *_i32(a,uint32(p))
if P!=14{c=e
goto c
}
q= *_i32(a,uint32(d)+24)
if q==0{c=e
goto c
}
h=q
f:i=int32(*_i8(a,uint32(h)))
if i==0{c=e
goto c
}
if uint32(i)<=127{goto g
}
r=0
h:if r!=0{h=h+1
goto f
}
R= *_i32(a,uint32(d)+24)
S=Fn14522(m,R,b+16)
a=m.M
c=S
c:s= *_i32(a,uint32(d))
if s!=0{d=s
e=c
goto e
}
if c==0{goto b
}
t= *_i32(a,uint32(l1)+20)
if t==0{goto b
}
u= *_i32(a,uint32(b)+20)
v= *_i32(a,uint32(b)+16)
w= *_i32(a,uint32(b)+24)
T=base.I32_div_s(u*587+v*299+w*114,int32(1000))
f=t
i:x= *_i32(a,uint32(f)+4)
if x==0{goto a
}
j= *_i32(a,uint32(x))
switch j-149{case 0:g=690
goto d
case 1,2,3,4,5,6,7,8,9:goto a
case 10:goto j
default:}
if j!=8{goto k
}
g=692
d:y= *_i32(a,uint32(f)+24)
if y==0{goto a
}
k=y
l:l=int32(*_i8(a,uint32(k)))
if l==0{goto a
}
if uint32(l)<=127{goto m
}
z=0
n:if z!=0{k=k+1
goto l
}
A=0
*_i32(a,uint32(b)+8)=A
*_i64(a,uint32(b))=0
V= *_i32(a,uint32(f)+24)
W=Fn14522(m,V,b)
a=m.M
if W==A{goto a
}
B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(b))
D= *_i32(a,uint32(b)+8)
X=base.I32_div_s(B*587+C*299+D*114,int32(-1000))
if uint32(T-181+X)<=4294966934{goto o
}
p:Fn14610(m,l0,l1,g)
a=m.M
Y=m.ExcPending
if Y!=0{goto q
}
a:K= *_i32(a,uint32(f))
if K!=0{f=K
goto i
}
b:m.G0=b+32
return
g:Q= *_i32(a,uint32(i<<2)+uint32(_consts[93]))
r=int32(uint32(Q)>>3)&1
goto h
j:g=693
goto d
k:if j!=78{goto a
}
g=691
goto d
m:U= *_i32(a,uint32(l<<2)+uint32(_consts[93]))
z=int32(uint32(U)>>3)&1
goto n
o:E=u-B
n=31
F=E>>(uint(n)%32)
G=v-C
H=G>>(uint(n)%32)
I=w-D
J=I>>(uint(n)%32)
if 500<uint32(E^F-F+(G^H-H)+(I^J-J)){goto a
}
goto p
q:return
}
func Fn14678(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aj,k,ak,D,e,l,n,E,o,F,G,b,p,H,f,I int32
var q,J,K,j,L,c,N,r,al,s,O,d,t,u,v,P int32
var w,Q,R,x,y,S,T,z,U,V,W,X,A,Y,am,an int32
var g,ao,ap,aq,ar,as,at,au,Z,B,aa,av,aw,h,ax,ay int32
var az,aA,aB,aC,aD,ab,ac,ad,i,aE,aF,ae,af,ag,aG,ah int32
var C,ai,aH,aI,aJ int32
aj= *_i32(a,uint32(l0)+uint32(_consts[94]))
k=Fn14437(m,aj,l2)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
D=int32(*_u8(a,uint32(k)))
if D==0{ah=l1
goto c
}
e=l1
l=D
n=k
f:if l&255==32{goto g
}
G=l
b=n
h:p=b+2
H=G
f=b
i:I=H&255
if I==0{ah=e
goto c
}
if I==58{goto j
}
af=1
ag=f+af
aG=int32(*_u8(a,uint32(ag)))
p=p+af
H=aG
f=ag
goto i
b:ai= *_i32(a,uint32(l0)+uint32(_consts[94]))
aH= *_i32(a,uint32(ai))
aI= *_i32(a,uint32(aH)+8)
m.T0[aI].(func(*base.Module,int32,int32))(m,ai,k)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
return C
c:C=ah
goto b
a:return 0
g:E=n
k:o=E+1
F=int32(*_u8(a,uint32(o)))
if F==32{E=o
goto k
}
G=F
b=o
goto h
j:q=p
J=f
l:K=1
j=J+K
L=int32(*_u8(a,uint32(j)))
if L==32{q=q+K
J=j
goto l
}
c=q
N=L
m:r=N&255
if r==0{goto d
}
if r==59{goto d
}
al=int32(*_u8(a,uint32(c)))
c=c+1
N=al
goto m
n:s=0
*_u8(a,uint32(f))=uint8(s)
O=c-1
*_u8(a,uint32(O))=uint8(s)
if e!=0{goto o
}
B=s
p:aa= *_i32(a,uint32(l0)+uint32(_consts[94]))
av= *_i32(a,uint32(aa))
aw= *_i32(a,uint32(av))
h=m.T0[aw].(func(*base.Module,int32,int32)int32)(m,aa,12)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0)+uint32(_consts[94]))
az=Fn14437(m,ay,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i32(a,uint32(h))=az
aB= *_i32(a,uint32(l0)+uint32(_consts[94]))
aC=Fn14437(m,aB,j)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
ab=0
*_i32(a,uint32(h)+8)=ab
*_i32(a,uint32(h)+4)=aC
if B==ab{i=h
goto e
}
ac=h
ad=B
q: *_i32(a,uint32(ad)+8)=ac
r:i=e
e:aE=58
*_u8(a,uint32(f))=uint8(aE)
if r==0{C=i
goto b
}
aF=59
*_u8(a,uint32(O))=uint8(aF)
ae=int32(*_u8(a,uint32(c)))
if ae!=0{e=i
l=ae
n=c
goto f
}
C=i
goto b
d:goto n
o:t=e
v=0
d=t
u=v
s:P= *_i32(a,uint32(d))
w=int32(*_u8(a,uint32(P)))
Q=int32(*_u8(a,uint32(b)))
if w==Q{goto t
}
V=w
W=Q
u:if base.I32_extend8_s(W)<base.I32_extend8_s(V){goto v
}
X= -1
w:A=X
x:if A==0{goto r
}
if 0<A{goto y
}
Z= *_i32(a,uint32(d)+8)
if Z!=0{t=Z
v=d
d=t
u=v
goto s
}
B=d
goto p
t:R=1
x=P+R
y=b+R
S=w
z:if S==0{goto A
}
T=int32(*_u8(a,uint32(y)))
z=int32(*_u8(a,uint32(x)))
U=1
if z==T{x=x+U
y=y+U
S=z
goto z
}
V=z
W=T
goto u
A:A=0
goto x
v:X=1
goto w
y:Y= *_i32(a,uint32(l0)+uint32(_consts[94]))
am= *_i32(a,uint32(Y))
an= *_i32(a,uint32(am))
g=m.T0[an].(func(*base.Module,int32,int32)int32)(m,Y,12)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(l0)+uint32(_consts[94]))
aq=Fn14437(m,ap,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(g))=aq
as= *_i32(a,uint32(l0)+uint32(_consts[94]))
at=Fn14437(m,as,j)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(g)+8)=d
*_i32(a,uint32(g)+4)=at
if u!=0{ac=g
ad=u
goto q
}
i=g
goto e
}
func Fn14772(m*base.Module,l0 int32,l1 int32){a:=m.M
var Y,Z,aa,A,b,ab,B,j,C,D,ac,ad,E,ae,d,af int32
var ag,ah,e,k,l,n,F,ai,o,p,G,aj,ak,al,am,H int32
var f,I,an,J,q,K,g,L,ao,N,r,O,ap,aq,ar,as int32
var at,au,P,c,s,t,u,h,v,w,Q,x,y,R,S,z int32
var T,U,V,W,X,av,aw,ax,i,ay int32
_,_,_=ac,ag,as
Y=m.G0
Z=m.G4
if Y-Z<65536{goto h
}
aa=m.G0
m.G0=aa-32
A= *_i32(a,uint32(l1)+12)
if A!=0{goto i
}
j:ay=m.G0
m.G0=ay+32
return
h:base.Wasm_trap_unreachable()
for{}
i:b=A
k:ab= *_i32(a,uint32(b)+8)
if b==0{goto l
}
B= *_i32(a,uint32(b)+44)
if B==5{goto m
}
j=base.B2i32(B==7)
e:if j==0{goto d
}
C= *_i32(a,uint32(b)+28)
if C==0{goto b
}
D= *_i32(a,uint32(C))
if D==103{goto n
}
d=D
o:if d!=1{goto p
}
am= *_i32(a,uint32(b)+12)
if am!=0{goto b
}
H= *_i32(a,uint32(b)+20)
if H!=0{goto q
}
r:q=0
s:if q==0{goto t
}
O=q
u:ap= *_i32(a,uint32(b))
aq= *_i32(a,uint32(O)+24)
Fn14631(m,l0,ap,9021539,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
v:as=Fn14530(m,l0,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:i=ab
f:if i!=0{b=i
goto k
}
goto j
l:j=0
goto e
m:j=1
goto e
b:au= *_i32(a,uint32(b)+20)
if au!=0{goto w
}
x:Fn14772(m,l0,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto d
n:ac=Fn14530(m,l0,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
E= *_i32(a,uint32(b)+28)
if E==0{goto b
}
ae= *_i32(a,uint32(E))
d=ae
goto o
a:return
p:if d!=100{goto y
}
e= *_i32(a,uint32(b)+12)
if e!=0{goto z
}
ak=Fn14530(m,l0,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
i=ak
goto f
y:if d!=80{goto b
}
af= *_i32(a,uint32(b)+12)
if af!=0{goto b
}
ag=Fn14530(m,l0,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
z:k= *_i32(a,uint32(b)+16)
l= *_i32(a,uint32(b)+8)
*_i32(a,uint32(k)+8)=l
n= *_i32(a,uint32(b))
if l!=0{goto A
}
*_i32(a,uint32(n)+16)=k
B:F= *_i32(a,uint32(b)+4)
if F!=0{goto C
}
*_i32(a,uint32(n)+12)=e
D:o= *_i32(a,uint32(b)+12)
if o!=0{goto E
}
F: *_i64(a,uint32(b)+8)=0
Fn14716(m,l0,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
i=o
goto f
A: *_i32(a,uint32(l)+4)=k
goto B
C: *_i32(a,uint32(e)+4)=F
ai= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ai)+8)=e
goto D
E:p=o
G: *_i32(a,uint32(p))=n
G= *_i32(a,uint32(p)+8)
if G!=0{p=G
goto G
}
goto F
q:f=H
H:I= *_i32(a,uint32(f)+20)
if I==0{goto I
}
an=Fn14443(m,I,8939413)
a=m.M
if an==0{q=f
goto s
}
I:J= *_i32(a,uint32(f))
if J!=0{f=J
goto H
}
goto r
t:K= *_i32(a,uint32(b)+20)
if K!=0{goto J
}
K:r=0
L:if r==0{goto v
}
O=r
goto u
J:g=K
M:L= *_i32(a,uint32(g)+20)
if L==0{goto N
}
ao=Fn14443(m,L,9021539)
a=m.M
if ao==0{r=g
goto L
}
N:N= *_i32(a,uint32(g))
if N!=0{g=N
goto M
}
goto K
w:P= *_i32(a,uint32(b)+20)
if P!=0{goto O
}
c:goto x
O:s=P
u=0
c=s
t=u
P:h= *_i32(a,uint32(c))
v= *_i32(a,uint32(c)+20)
if v==0{goto g
}
w=int32(*_u8(a,uint32(v)))
Q=int32(*(*uint8)(unsafe.Add(a,_consts[95])))
if w==Q{goto Q
}
U=w
V=Q
R:if base.I32_extend8_s(V)<base.I32_extend8_s(U){goto S
}
W= -1
T:X=W
U:if X!=0{goto g
}
if t!=0{goto V
}
*_i32(a,uint32(b)+20)=h
Fn14721(m,l0,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
g:if h!=0{s=h
u=c
c=s
t=u
goto P
}
goto c
Q:x=v+1
y=8549003
R=w
W:if R==0{goto X
}
S=int32(*_u8(a,uint32(y)))
z=int32(*_u8(a,uint32(x)))
T=1
if z==S{x=x+T
y=y+T
R=z
goto W
}
U=z
V=S
goto R
X:X=0
goto U
S:W=1
goto T
V: *_i32(a,uint32(t))=h
Fn14721(m,l0,c)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
goto c
}
func Fn15057(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,v,f,h,i,j,w,x,b,y,z,k,A,B,C int32
var D,E,F,G,H,I,l,J,d,n,o,K,L,N,p,O int32
var P,Q,q,R,S,T,U,V,W,r,e,c,s,X int32
var g int64
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
m.G0=v-32
f= -2
if l0==0{c=f
goto b
}
if uint32(l1-10)<4294967287{c=f
goto b
}
if 250<uint32(l2){c=f
goto b
}
h= *_i32(a,uint32(l0)+36)
if h==0{goto d
}
j=h
e:w= *_i32(a,uint32(l0)+40)
if w==0{goto f
}
g:x= *_i32(a,uint32(l0)+44)
b=m.T0[j].(func(*base.Module,int32,int32,int32)int32)(m,x,55728,1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if b==0{c= -3
goto b
}
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
*_i32(a,uint32(b))=l0
z= *_i32(a,uint32(l0)+44)
k=l1*400000
A= *_i32(a,uint32(l0)+36)
B=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,z,k,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+16)=B
D= *_i32(a,uint32(l0)+44)
E= *_i32(a,uint32(l0)+36)
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,D,k+136,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+20)=F
H= *_i32(a,uint32(l0)+44)
I= *_i32(a,uint32(l0)+36)
l=m.T0[I].(func(*base.Module,int32,int32,int32)int32)(m,H,262148,1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(b)+24)=l
d= *_i32(a,uint32(b)+16)
if d!=0{goto h
}
i:p= *_i32(a,uint32(b)+20)
if p!=0{goto j
}
k:q= *_i32(a,uint32(b)+24)
if q!=0{goto l
}
m:U= *_i32(a,uint32(l0)+44)
V= *_i32(a,uint32(l0)+40)
m.T0[V].(func(*base.Module,int32,int32))(m,U,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
s= -3
n:X=m.G0
m.G0=X+32
return s
c:base.Wasm_trap_unreachable()
for{}
b:s=c
goto n
d:i=10293
*_i32(a,uint32(l0)+36)=i
j=i
goto e
f: *_i32(a,uint32(l0)+40)=10294
goto g
a:return 0
o: *_i32(a,uint32(b)+624)=l1
*_i64(a,uint32(b)+4)=8589934594
*_i32(a,uint32(b)+616)=0
if l2!=0{goto p
}
r=30
q: *_i32(a,uint32(b)+48)=r
e=0
*_i32(a,uint32(b)+44)=e
*_i32(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=n
*_i32(a,uint32(b)+32)=d
*_i32(a,uint32(l0)+32)=b
g=0
*_i64(a,uint32(l0)+24)=g
*_i64(a,uint32(l0)+8)=g
*_i64(a,uint32(b)+608)=4294967295
*_i64(a,uint32(b)+76)=g
*_i32(a,uint32(b)+68)=e
*_i64(a,uint32(b)+52)=256
*_i32(a,uint32(b)+72)=l1*100000-19
base.MemoryFill(m,b+88,e,int32(256))
*_i32(a,uint32(b)+620)=1
c=e
goto b
h:n= *_i32(a,uint32(b)+20)
if l!=0{goto r
}
o=0
s:if o!=0{goto o
}
K= *_i32(a,uint32(l0)+44)
L= *_i32(a,uint32(l0)+40)
m.T0[L].(func(*base.Module,int32,int32))(m,K,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto i
r:o=n
goto s
j:O= *_i32(a,uint32(l0)+44)
P= *_i32(a,uint32(l0)+40)
m.T0[P].(func(*base.Module,int32,int32))(m,O,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto k
l:R= *_i32(a,uint32(l0)+44)
S= *_i32(a,uint32(l0)+40)
m.T0[S].(func(*base.Module,int32,int32))(m,R,q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto m
p:r=l2
goto q
}
func Fn16349(m*base.Module,l0 int32)int32{a:=m.M
var w,x,y,b,z,A,B,k,l,e,C,D,f,E,g,F int32
var G,h,i,H,I,j,J,n,K,L,o,N,O,P,Q,R int32
var S,T,p,q,U,V,W,X,Y,d,Z,aa,ab,ac,ad,r int32
var ae,af,s,ag,ah,ai,t,aj,u,v,ak,al,am,c int32
_=ae
w=m.G0
x=m.G4
if w-x<65536{goto g
}
y=m.G0
b=y-16
m.G0=b
if l0!=0{goto h
}
i:c= -1
a:m.G0=b+16
return c
g:base.Wasm_trap_unreachable()
for{}
j:A= *_i32(a,uint32(l0)+2724)
if A==0{goto k
}
B=21
*_u8(a,uint32(b))=uint8(B)
k= *_i32(a,uint32(l0)+36)
if k==772{goto l
}
l=k
m: *_i32(a,uint32(b)+4)=l
e=0
if l0==e{f=e
goto d
}
C= *_i32(a,uint32(l0))
if C!=0{f=e
goto d
}
D= *_i32(a,uint32(l0)+116)
f=D
d:if f!=13{goto c
}
E= *_i32(a,uint32(l0)+2608)
if E!=0{goto c
}
g=0
if l0==g{h=g
goto e
}
F= *_i32(a,uint32(l0))
if F!=0{h=g
goto e
}
G= *_i32(a,uint32(l0)+36)
h=G
e:if h&-256!=768{goto c
}
i=0
if l0==i{j=i
goto f
}
H= *_i32(a,uint32(l0))
if H!=0{j=i
goto f
}
I= *_i32(a,uint32(l0)+36)
j=I
f:if j<770{goto c
}
J= *_i32(a,uint32(l0)+1856)
if J!=0{goto c
}
*_i32(a,uint32(b)+4)=769
c: *_i32(a,uint32(b)+12)=2
n=l0+316
*_i32(a,uint32(b)+8)=n
K= *_i32(a,uint32(l0+2708)+52)
if K!=0{goto n
}
q=1
U= *_i32(a,uint32(l0)+2732)
V= *_i32(a,uint32(l0)+2724)
W= *_i32(a,uint32(V)+24)
X=m.T0[W].(func(*base.Module,int32,int32,int32)int32)(m,U,b,q)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
d=Fn16666(m,l0,q,X,9129720,127)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if d<=0{goto o
}
ad= *_i32(a,uint32(l0)+44)
r=0
ae=Fn17205(m,ad,11,r,r)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
*_i32(a,uint32(l0)+312)=0
s= *_i32(a,uint32(l0)+944)
if s!=0{goto p
}
q:t= *_i32(a,uint32(l0)+1960)
if t==0{goto r
}
v=t
s:ak=int32(*_u8(a,uint32(l0)+317))
al=int32(*_u8(a,uint32(l0)+316))
m.T0[v].(func(*base.Module,int32,int32,int32))(m,l0,16392,ak|al<<8)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
c=d
goto a
h:z= *_i32(a,uint32(l0))
if z==0{goto j
}
goto i
k: *_i32(a,uint32(l0)+312)=0
c=1
goto a
l:l=771
goto m
n:L= *_i32(a,uint32(l0)+312)
if L!=2{goto t
}
o=1
N= *_i32(a,uint32(l0)+2732)
O= *_i32(a,uint32(l0)+2724)
P= *_i32(a,uint32(O)+28)
Q=m.T0[P].(func(*base.Module,int32)int32)(m,N)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S=Fn16666(m,l0,o,Q,9129720,116)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S<=0{goto u
}
p=0
*_i32(a,uint32(l0)+312)=p
*_i32(a,uint32(l0)+2760)=p
c=o
goto a
t: *_i32(a,uint32(l0)+312)=0
c= -1
goto a
b:return 0
u:c= -1
goto a
o: *_i32(a,uint32(l0)+312)=2
aa= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+2760)=aa
ab=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(l0)+2764)=uint8(ab)
ac= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+2768)=ac
c=d
goto a
p:ag= *_i32(a,uint32(l0)+36)
ah= *_i32(a,uint32(l0)+948)
m.T0[s].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32))(m,1,ag,21,n,2,l0,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
goto q
r:aj= *_i32(a,uint32(l0)+4)
u= *_i32(a,uint32(aj)+176)
if u==0{c=d
goto a
}
v=u
goto s
}
func Fn16540(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var x,b,c,y,z,A,f,B,C,D,E,F,g,G,l,n int32
var H,d,I,J,h,o,p,K,i,q,L,r,N,O,P,s int32
var Q,R,j,S,t,T,u,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,v,aj,ak,al,am,an,ao,w,ap,aq int32
var k,ar,e int32
_=U
x=m.G0
b=x-16
m.G0=b
c=Fn19828(m,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if c==0{goto h
}
C=Fn16385(m,c,b+12,l2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C==0{goto i
}
l= *_i32(a,uint32(b)+12)
if l==3{goto j
}
t=l
k:T= *_i32(a,uint32(l0)+20)
u= *_i32(a,uint32(T+t*20)+4)
if u==0{goto e
}
U=Fn18559(m,c,u)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17914(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+20)
Y= *_i32(a,uint32(b)+12)
Z= *_i32(a,uint32(X+Y*20)+4)
aa=Fn19830(m,l1,Z)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto e
}
ac= *_i32(a,uint32(l0)+20)
ad= *_i32(a,uint32(b)+12)
ae= *_i32(a,uint32(ac+ad*20)+4)
Fn18570(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(l0)+20)
ah= *_i32(a,uint32(b)+12)
*_i32(a,uint32(ag+ah*20)+4)=0
Fn17914(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e:v= *_i32(a,uint32(l1)+112)
*_i32(a,uint32(l1)+112)=v+1
if base.B2i32(0<v)==0{goto l
}
aj= *_i32(a,uint32(l0)+20)
ak= *_i32(a,uint32(b)+12)
al= *_i32(a,uint32(aj+ak*20))
Fn20024(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+20)
ao= *_i32(a,uint32(b)+12)
w=an+ao*20
*_i32(a,uint32(w))=l1
*_i32(a,uint32(l0))=w
e=1
b:m.G0=b+16
return e
a:return 0
h:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9134436,265,8470426)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
Fn17930(m,20,268,f,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
e=f
goto b
i:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9134436,270,8470426)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
g=0
Fn17930(m,20,247,g,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
e=g
goto b
m:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9134436,275,8470426)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
k=0
Fn17930(m,20,318,k,k)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e=k
goto b
j:n= *_i32(a,uint32(c)+48)
if n==0{goto n
}
q= *_i32(a,uint32(n)+20)
if q==0{goto o
}
L= *_i32(a,uint32(q)+40)
r=L
p:N= *_i32(a,uint32(c)+48)
O=Fn18429(m,N,12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
s=Fn18645(m,r,O,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if s==0{goto d
}
Fn18644(m,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:j=1
f:if j==0{goto m
}
S= *_i32(a,uint32(b)+12)
t=S
goto k
d:j=0
goto f
n:H= *_i32(a,uint32(c))
d=Fn18392(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if d<=911{goto q
}
if uint32(d-1087)<2{goto c
}
if d==912{goto c
}
goto d
q:if d==6{goto c
}
if d==116{goto c
}
if d!=408{goto d
}
J= *_i32(a,uint32(c)+12)
h=0
o= *_i32(a,uint32(J)+8)
if o==h{i=h
goto g
}
p= *_i32(a,uint32(o))
if p==0{i=h
goto g
}
K= *_i32(a,uint32(p))
i=int32(uint32(K^-1)>>2)&1
g:j=i
goto f
o:r=0
goto p
l:e=0
goto b
}
func Fn16998(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,g,h,E,i,j,F,k,l,G,n,o,H,p,q,I int64
var r,s,J,t,u,K,c,b,v,w int64
var L,N,x,O,y,P,Q,z,R,d,S,T,A,U,e,B int32
var V,W,C,X,Y,Z,D,aa int32
f=0
if l1==0{goto d
}
y= *_i32(a,uint32(l1)+4)
if l2!=y&-257{goto e
}
d= *_i32(a,uint32(l1))
if 9<=uint32(d){goto f
}
e= *_i32(a,uint32(l1)+8)
if e==0{goto g
}
B=y&256
if d!=0{goto h
}
if B!=0{w=f
goto c
}
v=f
i: *_i64(a,uint32(l0))=v
return 1
d:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9121468,344,9392928)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
x=0
Fn17930(m,13,786690,x,x)
a=m.M
O=m.ExcPending
if O==0{return 0
}
a:return 0
e:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9121468,348,9392928)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
z=0
Fn17930(m,13,225,z,z)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return 0
f:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9121468,228,9392891)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
A=0
Fn17930(m,13,223,A,A)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
g:return 0
c: *_i64(a,uint32(l0))=0-w
return 1
h:g=int64(*_u8(a,uint32(e)))
if d==1{c=f
b=g
goto b
}
h=g<<8
E=int64(*_u8(a,uint32(e)+1))
i=h|E
if d==2{c=h
b=i
goto b
}
j=i<<8
F=int64(*_u8(a,uint32(e)+2))
k=j|F
if d==3{c=j
b=k
goto b
}
l=k<<8
G=int64(*_u8(a,uint32(e)+3))
n=l|G
if d==4{c=l
b=n
goto b
}
o=n<<8
H=int64(*_u8(a,uint32(e)+4))
p=o|H
if d==5{c=o
b=p
goto b
}
q=p<<8
I=int64(*_u8(a,uint32(e)+5))
r=q|I
if d==6{c=q
b=r
goto b
}
s=r<<8
J=int64(*_u8(a,uint32(e)+6))
t=s|J
if d==7{c=s
b=t
goto b
}
u=t<<8
K=int64(*_u8(a,uint32(e)+7))
c=u
b=u|K
b:if B!=0{goto j
}
if 0<=c{v=b
goto i
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9121468,291,9392971)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
D=0
Fn17930(m,13,223,D,D)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return 0
j:if 0<=c{w=b
goto c
}
if b==int64(-9223372036854775807-1){goto k
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9121468,284,9392971)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
C=0
Fn17930(m,13,224,C,C)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
return 0
k: *_i64(a,uint32(l0))=int64(-9223372036854775807-1)
return 1
}
func Fn17208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var G,H,I,s,t,u,v,J,g,w,h,K,L,N,O,i int32
var P,Q,R,d,S,T,j,U,V,x,b,k,y,z,W,X int32
var e,Y,A,B,C,f,Z,D,E,l,n,o,p,q,aa,ab int32
var F,ac,c,r,ad int32
var ae,af int64
G=m.G0
H=m.G4
if G-H<65536{goto g
}
I=m.G0
m.G0=I-32
if l0==0{goto h
}
s= -2
t=121
u=280
v= *_i32(a,uint32(l0)+4)
if v==0{o=s
p=t
q=u
goto d
}
J= *_i32(a,uint32(v)+16)
if J==0{o=s
p=t
q=u
goto d
}
g= *_i32(a,uint32(l0)+12)
w= *_i32(a,uint32(l0)+8)
if w==0{goto i
}
if g==0{goto j
}
k:h=0
K=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,2,l1,l2,h,h,1,h)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=K
l:if i<=0{c=i
goto b
}
m:P= *_i32(a,uint32(l0)+20)
if P==0{goto n
}
Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(Q)+16)
d=m.T0[R].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if 0<d{goto o
}
if l2==0{b=d
goto c
}
if d!=0{b=d
goto c
}
T=int32(*_u8(a,uint32(l0)+28))
if T&128!=0{b=0
goto c
}
j=0
U=Fn17205(m,l0,2,j,j)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto p
}
x= -1
q:b=x
c:k= *_i32(a,uint32(l0)+12)
y= *_i32(a,uint32(l0)+8)
if y==0{goto r
}
if k==0{goto s
}
t:z=0
W=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,130,l1,l2,z,z,b,l3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=W
u:if e<=0{c=e
goto b
}
Y= *_i32(a,uint32(l3))
D=Y
E=e
v:if uint32(D)<=uint32(l2){c=E
goto b
}
l=310
n=786691
e:o= -1
p=n
q=l
d:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9133859,q,8709919)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
F=0
Fn17930(m,32,p,F,F)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c=o
b:r=c
f:ad=m.G0
m.G0=ad+32
return r
g:base.Wasm_trap_unreachable()
for{}
h:l=276
n=786690
goto e
j:if l2<0{goto w
}
N=m.T0[w].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,2,l1,l2,0,1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
i=N
goto l
i:if g!=0{goto k
}
goto m
a:return 0
w:r= -1
goto f
n:l=288
n=120
goto e
o:ae= *_i64(a,uint32(l0)+56)
af=int64(*_u32(a,uint32(l3)))
*_i64(a,uint32(l0)+56)=ae+af
b=d
goto c
p:x=j
goto q
s:A= -1
if l2<0{c=A
goto b
}
if 0<b{goto x
}
C=b
y:f=m.T0[y].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,130,l1,l2,0,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if f<=0{goto z
}
*_i32(a,uint32(l3))=f
D=f
E=1
goto v
r:if k!=0{goto t
}
e=b
goto u
x:B= *_i32(a,uint32(l3))
if B<0{c=A
goto b
}
C=B
goto y
z:r=f
goto f
}
func Fn17348(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,ch,T,U,ci,V,d,W,n,cj,ck,X,aK,Y,Z,aL int32
var aM,f,g,h,aN,o,aa,ab,ac,aO,aP,aQ,v,ad,ae,af int32
var ag,p,aR,w,ah,aS,aT,q,x,y,z,A,ai,aj,aU,B int32
var C,aV,aW,ak,al,am,aX,aY,cl,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,an,a7,ao,a8,i,j,ap,a9,cm,ba,bb,bc,bd,cn,be int32
var aq,co,bf,ar,cp,bg,as,bh,bi,bj,at,D,cq,au,cr,b int32
var bk,bl,E,F,cs,ct,k,l,c,av,bm,aw,bn,r,s,bo int32
var bp,ax,bq,br,ay,bs,bt,bu,bv,bw,G,cu,bx,az,by,aA int32
var bz,aB,bA,bB,bC,bD,bE,H,bF,cv,I,bG,bH,aC,aD,J int32
var bI,bJ,cw,K,bK,bL,cx,L,bM,bN,bO,bP,t,bQ,cy,N int32
var bR,aE,aF,O,bS,bT,cz,P,bU,bV,cA,Q,bW,bX,bY,e int32
var aG,cB,cC,cD,cE,cF,cG,bZ,b0,b1 int32
var b2,b3,cH,cI,b4,cJ,cK,R,b5,cL,cM,b6,cN,cO,b7,aH int64
var b8,b9,cP,cQ,ca,aI,cb,cR,cS,cc,cT,cU,S,cd,cV,cW int64
var ce,cX,cY,cf,cg,aJ int64
_=ci
u= *_i32(a,uint32(l1)+12)
ch= *_i32(a,uint32(l2)+12)
if u==ch{goto f
}
au=0
cr=m.G0
b=cr-16
if l2!=0{goto g
}
bk=au
h:if bk==0{goto i
}
E= *_i32(a,uint32(l2))
F= *_i32(a,uint32(l1))
cs=int32(*_u8(a,uint32(l1)+16))
if cs&4==0{goto j
}
k:k= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l2)+4)
if k<l{goto l
}
c=l
m:if c<=0{H=au
goto n
}
av=F
bm=au
aw=E
bn=c
o:r= *_i32(a,uint32(av))
s= *_i32(a,uint32(aw))
bo=r^s
bp=31
ax=(r-s^s|bo^r)>>(uint(bp)%32)
*_i32(a,uint32(b)+12)=ax
bq= -1
br=ax^bq
*_i32(a,uint32(b)+12)=br
ay=(s^(r^(s-r)|bo))>>(uint(bp)%32)
*_i32(a,uint32(b)+12)=ay
bs=ay^bq
*_i32(a,uint32(b)+12)=bs
bt=1
bu=bs&(ax|bm&br)|ay&bt
bv=4
bw=bn-bt
if bw!=0{av=av+bv
bm=bu
aw=aw+bv
bn=bw
goto o
}
H=bu
n:if k<=l{t=H
goto c
}
bF=k-c
if bF&1!=0{goto p
}
aC=H
aD=c
q:if bF==1{t=aC
goto c
}
J=F+aD<<2
bI=k-aD
bJ=aC
r:cw= *_i32(a,uint32(J))
if cw!=0{goto s
}
K= -1
t: *_i32(a,uint32(b)+12)=K
bK= -1
bL=K^bK
*_i32(a,uint32(b)+12)=bL
cx= *_i32(a,uint32(J+4))
if cx!=0{goto u
}
L=bK
v: *_i32(a,uint32(b)+12)=L
bM=L^ -1
*_i32(a,uint32(b)+12)=bM
bN=1
bO=bM&bN|L&(bL&bN|bJ&K)
bP=bI-2
if bP!=0{J=J+8
bI=bP
bJ=bO
goto r
}
t=bO
c:if l<=k{e=t
goto a
}
bQ=l-c
if bQ&1!=0{goto w
}
aE=t
aF=c
x:if bQ==1{e=aE
goto a
}
O=E+aF<<2
bS=l-aF
bT=aE
y:cz= *_i32(a,uint32(O))
if cz!=0{goto z
}
P= -1
A: *_i32(a,uint32(b)+12)=P
bU= -1
bV=P^bU
*_i32(a,uint32(b)+12)=bV
cA= *_i32(a,uint32(O+4))
if cA!=0{goto B
}
Q=bU
C: *_i32(a,uint32(b)+12)=Q
bW=Q^ -1
*_i32(a,uint32(b)+12)=bW
bX=bW|Q&(bV|bT&P)
bY=bS-2
if bY!=0{O=O+8
bS=bY
bT=bX
goto y
}
e=bX
a:aG=e
D:if 0<aG{goto E
}
if aG<0{goto F
}
bZ=0
*_i32(a,uint32(l0)+4)=bZ
*_i32(a,uint32(l0)+12)=bZ
b0=1
b1=0
G: *_i32(a,uint32(l0)+12)=b1
return b0
f:T= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(l2)+4)
ci=base.B2i32(T<U)
if T<U{goto H
}
V=l2
I:d= *_i32(a,uint32(V)+4)
if T<U{goto J
}
W=l1
K:n= *_i32(a,uint32(W)+4)
cj=Fn17313(m,l0,n+1)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
if cj==0{goto L
}
*_i32(a,uint32(l0)+4)=n
if n==0{b0=1
b1=u
goto G
}
X= *_i32(a,uint32(l0))
aK=d<<2
Y=X+aK
Z= *_i32(a,uint32(W))
aL= *_i32(a,uint32(V))
b2=0
aM=0
if d<=aM{goto M
}
if 4<=uint32(d){goto N
}
ad=X
ae=Z
af=aL
ag=d
b8=b2
O:b9=b8
p=aM
aR=ag
P:cP=int64(*_u32(a,uint32(af+p)))
cQ=int64(*_u32(a,uint32(ae+p)))
ca=cP+(b9+cQ)
*_u32(a,uint32(ad+p))=uint32(ca)
aI=int64(uint64(ca)>>32)
w=p+4
ah=aR-1
if ah!=0{b9=aI
p=w
aR=ah
goto P
}
if uint32(ag)<4{aJ=aI
goto d
}
aS=0
aT=aS
cb=aI
q=aS
Q:x=q+(ad+w)
y=q+(af+w)
cR=int64(*_u32(a,uint32(y)))
z=q+(ae+w)
cS=int64(*_u32(a,uint32(z)))
cc=cR+(cb+cS)
*_u32(a,uint32(x))=uint32(cc)
A=4
cT=int64(*_u32(a,uint32(y+A)))
cU=int64(*_u32(a,uint32(z+A)))
S=32
cd=cT+(cU+int64(uint64(cc)>>(uint(S)%64)))
*_u32(a,uint32(x+A))=uint32(cd)
ai=8
cV=int64(*_u32(a,uint32(y+ai)))
cW=int64(*_u32(a,uint32(z+ai)))
ce=cV+(cW+int64(uint64(cd)>>(uint(S)%64)))
*_u32(a,uint32(x+ai))=uint32(ce)
aj=12
cX=int64(*_u32(a,uint32(y+aj)))
cY=int64(*_u32(a,uint32(z+aj)))
cf=cX+(cY+int64(uint64(ce)>>(uint(S)%64)))
*_u32(a,uint32(x+aj))=uint32(cf)
cg=int64(uint64(cf)>>(uint(S)%64))
aU=aT+A
if ah!=aU{aT=aU
cb=cg
q=q+16
goto Q
}
aJ=cg
d:B=base.I32_wrap_i64(aJ)
R:C=n-d
if C==0{at=Y
D=B
goto e
}
aV=Z+aK
aW=C&3
if aW!=0{goto S
}
an=Y
a7=aV
ao=B
a8=C
T:if 4294967292<uint32(d-n){at=an
D=ao
goto e
}
i=an
j=a7
ap=ao
a9=a8
U:cm= *_i32(a,uint32(j))
ba=cm+ap
*_i32(a,uint32(i))=ba
bb=4
bc=0
bd=base.B2i32(ba==bc)&ap
cn= *_i32(a,uint32(j+bb))
be=bd+cn
*_i32(a,uint32(i+bb))=be
if be!=0{goto V
}
aq=bd
W:co= *_i32(a,uint32(j+8))
bf=aq+co
*_i32(a,uint32(i+8))=bf
if bf!=0{goto X
}
ar=aq
Y:cp= *_i32(a,uint32(j+12))
bg=ar+cp
*_i32(a,uint32(i+12))=bg
if bg!=0{goto Z
}
as=ar
aa:bh=16
bi=i+bh
bj=a9-4
if bj!=0{i=bi
j=j+bh
ap=as
a9=bj
goto U
}
at=bi
D=as
e: *_i32(a,uint32(at))=D
cq= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=cq+D
*_i32(a,uint32(l0)+12)=u
return 1
H:V=l1
goto I
J:W=l2
goto K
b:return 0
L: *_i32(a,uint32(l0)+12)=u
return 0
M:B=0
goto R
N:f=X
g=Z
h=aL
aN=d
b3=b2
ab:cH=int64(*_u32(a,uint32(h)))
cI=int64(*_u32(a,uint32(g)))
b4=cH+(b3+cI)
*_u32(a,uint32(f))=uint32(b4)
o=4
cJ=int64(*_u32(a,uint32(h+o)))
cK=int64(*_u32(a,uint32(g+o)))
R=32
b5=cJ+cK+int64(uint64(b4)>>(uint(R)%64))
*_u32(a,uint32(f+o))=uint32(b5)
aa=8
cL=int64(*_u32(a,uint32(h+aa)))
cM=int64(*_u32(a,uint32(g+aa)))
b6=cL+cM+int64(uint64(b5)>>(uint(R)%64))
*_u32(a,uint32(f+aa))=uint32(b6)
ab=12
cN=int64(*_u32(a,uint32(h+ab)))
cO=int64(*_u32(a,uint32(g+ab)))
b7=cN+cO+int64(uint64(b6)>>(uint(R)%64))
*_u32(a,uint32(f+ab))=uint32(b7)
aH=int64(uint64(b7)>>(uint(R)%64))
ac=16
aO=f+ac
aP=h+ac
aQ=g+ac
v=aN-o
if uint32(o)<=uint32(v){f=aO
g=aQ
h=aP
aN=v
b3=aH
goto ab
}
if v==0{aJ=aH
goto d
}
ad=aO
ae=aQ
af=aP
ag=v
b8=aH
goto O
S:ak=Y
al=aV
am=B
aX=aW
aY=C
ac:cl= *_i32(a,uint32(al))
aZ=cl+am
*_i32(a,uint32(ak))=aZ
a0=4
a1=ak+a0
a2=al+a0
a3=1
a4=aY-a3
a5=base.B2i32(aZ==0)&am
a6=aX-a3
if a6!=0{ak=a1
al=a2
am=a5
aX=a6
aY=a4
goto ac
}
an=a1
a7=a2
ao=a5
a8=a4
goto T
V:aq=bc
goto W
X:ar=0
goto Y
Z:as=0
goto aa
g:bk=l1
goto h
i:bl=0
aG=base.B2i32(l2==bl)-base.B2i32(l1==bl)
goto D
ad:G= *_i32(a,uint32(l1)+4)
cu= *_i32(a,uint32(l2)+4)
bx=G-cu
if bx!=0{e=bx
goto a
}
az=0
if G<=az{e=az
goto a
}
by=G<<2-4
aA=by+E
bz=G+1
aB=F+by
ae:bA= *_i32(a,uint32(aB))
bB= *_i32(a,uint32(aA))
if bA==bB{goto af
}
if uint32(bB)<uint32(bA){goto ag
}
bE= -1
ah:e=bE
goto a
j:ct=int32(*_u8(a,uint32(l2)+16))
if ct&4==0{goto ad
}
goto k
l:c=k
goto m
af:bC=4
bD=bz-1
if 2<=bD{aA=aA-bC
bz=bD
aB=aB-bC
goto ae
}
e=az
goto a
ag:bE=1
goto ah
p:cv= *_i32(a,uint32(F+c<<2))
if cv!=0{goto ai
}
I= -1
aj: *_i32(a,uint32(b)+12)=I
bG=I^ -1
*_i32(a,uint32(b)+12)=bG
bH=1
aC=bG&bH|I&H
aD=c+bH
goto q
ai:I=0
goto aj
s:K=0
goto t
u:L=0
goto v
w:cy= *_i32(a,uint32(E+c<<2))
if cy!=0{goto ak
}
N= -1
al: *_i32(a,uint32(b)+12)=N
bR=N^ -1
*_i32(a,uint32(b)+12)=bR
aE=bR|N&t
aF=c+1
goto x
ak:N=0
goto al
z:P=0
goto A
B:Q=0
goto C
E:cB= *_i32(a,uint32(l1)+12)
cC=Fn17349(m,l0,l1,l2)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
*_i32(a,uint32(l0)+12)=cB
return cC
F:cE= *_i32(a,uint32(l2)+12)
cF=Fn17349(m,l0,l2,l1)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
*_i32(a,uint32(l0)+12)=cE
return cF
}
func Fn17351(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,ch,T,U,ci,V,d,W,n,cj,ck,X,aK,Y,Z,aL int32
var aM,f,g,h,aN,o,aa,ab,ac,aO,aP,aQ,v,ad,ae,af int32
var ag,p,aR,w,ah,aS,aT,q,x,y,z,A,ai,aj,aU,B int32
var C,aV,aW,ak,al,am,aX,aY,cl,aZ,a0,a1,a2,a3,a4,a5 int32
var a6,an,a7,ao,a8,i,j,ap,a9,cm,ba,bb,bc,bd,cn,be int32
var aq,co,bf,ar,cp,bg,as,bh,bi,bj,at,D,cq,au,cr,b int32
var bk,bl,E,F,cs,ct,k,l,c,av,bm,aw,bn,r,s,bo int32
var bp,ax,bq,br,ay,bs,bt,bu,bv,bw,G,cu,bx,az,by,aA int32
var bz,aB,bA,bB,bC,bD,bE,H,bF,cv,I,bG,bH,aC,aD,J int32
var bI,bJ,cw,K,bK,bL,cx,L,bM,bN,bO,bP,t,bQ,cy,N int32
var bR,aE,aF,O,bS,bT,cz,P,bU,bV,cA,Q,bW,bX,bY,e int32
var aG,cB,cC,cD,cE,cF,cG,bZ,b0,b1 int32
var b2,b3,cH,cI,b4,cJ,cK,R,b5,cL,cM,b6,cN,cO,b7,aH int64
var b8,b9,cP,cQ,ca,aI,cb,cR,cS,cc,cT,cU,S,cd,cV,cW int64
var ce,cX,cY,cf,cg,aJ int64
_=ci
u= *_i32(a,uint32(l1)+12)
ch= *_i32(a,uint32(l2)+12)
if u!=ch{goto f
}
au=0
cr=m.G0
b=cr-16
if l2!=0{goto g
}
bk=au
h:if bk==0{goto i
}
E= *_i32(a,uint32(l2))
F= *_i32(a,uint32(l1))
cs=int32(*_u8(a,uint32(l1)+16))
if cs&4==0{goto j
}
k:k= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l2)+4)
if k<l{goto l
}
c=l
m:if c<=0{H=au
goto n
}
av=F
bm=au
aw=E
bn=c
o:r= *_i32(a,uint32(av))
s= *_i32(a,uint32(aw))
bo=r^s
bp=31
ax=(r-s^s|bo^r)>>(uint(bp)%32)
*_i32(a,uint32(b)+12)=ax
bq= -1
br=ax^bq
*_i32(a,uint32(b)+12)=br
ay=(s^(r^(s-r)|bo))>>(uint(bp)%32)
*_i32(a,uint32(b)+12)=ay
bs=ay^bq
*_i32(a,uint32(b)+12)=bs
bt=1
bu=bs&(ax|bm&br)|ay&bt
bv=4
bw=bn-bt
if bw!=0{av=av+bv
bm=bu
aw=aw+bv
bn=bw
goto o
}
H=bu
n:if k<=l{t=H
goto c
}
bF=k-c
if bF&1!=0{goto p
}
aC=H
aD=c
q:if bF==1{t=aC
goto c
}
J=F+aD<<2
bI=k-aD
bJ=aC
r:cw= *_i32(a,uint32(J))
if cw!=0{goto s
}
K= -1
t: *_i32(a,uint32(b)+12)=K
bK= -1
bL=K^bK
*_i32(a,uint32(b)+12)=bL
cx= *_i32(a,uint32(J+4))
if cx!=0{goto u
}
L=bK
v: *_i32(a,uint32(b)+12)=L
bM=L^ -1
*_i32(a,uint32(b)+12)=bM
bN=1
bO=bM&bN|L&(bL&bN|bJ&K)
bP=bI-2
if bP!=0{J=J+8
bI=bP
bJ=bO
goto r
}
t=bO
c:if l<=k{e=t
goto a
}
bQ=l-c
if bQ&1!=0{goto w
}
aE=t
aF=c
x:if bQ==1{e=aE
goto a
}
O=E+aF<<2
bS=l-aF
bT=aE
y:cz= *_i32(a,uint32(O))
if cz!=0{goto z
}
P= -1
A: *_i32(a,uint32(b)+12)=P
bU= -1
bV=P^bU
*_i32(a,uint32(b)+12)=bV
cA= *_i32(a,uint32(O+4))
if cA!=0{goto B
}
Q=bU
C: *_i32(a,uint32(b)+12)=Q
bW=Q^ -1
*_i32(a,uint32(b)+12)=bW
bX=bW|Q&(bV|bT&P)
bY=bS-2
if bY!=0{O=O+8
bS=bY
bT=bX
goto y
}
e=bX
a:aG=e
D:if 0<aG{goto E
}
if aG<0{goto F
}
bZ=0
*_i32(a,uint32(l0)+4)=bZ
*_i32(a,uint32(l0)+12)=bZ
b0=1
b1=0
G: *_i32(a,uint32(l0)+12)=b1
return b0
f:T= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(l2)+4)
ci=base.B2i32(T<U)
if T<U{goto H
}
V=l2
I:d= *_i32(a,uint32(V)+4)
if T<U{goto J
}
W=l1
K:n= *_i32(a,uint32(W)+4)
cj=Fn17313(m,l0,n+1)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
if cj==0{goto L
}
*_i32(a,uint32(l0)+4)=n
if n==0{b0=1
b1=u
goto G
}
X= *_i32(a,uint32(l0))
aK=d<<2
Y=X+aK
Z= *_i32(a,uint32(W))
aL= *_i32(a,uint32(V))
b2=0
aM=0
if d<=aM{goto M
}
if 4<=uint32(d){goto N
}
ad=X
ae=Z
af=aL
ag=d
b8=b2
O:b9=b8
p=aM
aR=ag
P:cP=int64(*_u32(a,uint32(af+p)))
cQ=int64(*_u32(a,uint32(ae+p)))
ca=cP+(b9+cQ)
*_u32(a,uint32(ad+p))=uint32(ca)
aI=int64(uint64(ca)>>32)
w=p+4
ah=aR-1
if ah!=0{b9=aI
p=w
aR=ah
goto P
}
if uint32(ag)<4{aJ=aI
goto d
}
aS=0
aT=aS
cb=aI
q=aS
Q:x=q+(ad+w)
y=q+(af+w)
cR=int64(*_u32(a,uint32(y)))
z=q+(ae+w)
cS=int64(*_u32(a,uint32(z)))
cc=cR+(cb+cS)
*_u32(a,uint32(x))=uint32(cc)
A=4
cT=int64(*_u32(a,uint32(y+A)))
cU=int64(*_u32(a,uint32(z+A)))
S=32
cd=cT+(cU+int64(uint64(cc)>>(uint(S)%64)))
*_u32(a,uint32(x+A))=uint32(cd)
ai=8
cV=int64(*_u32(a,uint32(y+ai)))
cW=int64(*_u32(a,uint32(z+ai)))
ce=cV+(cW+int64(uint64(cd)>>(uint(S)%64)))
*_u32(a,uint32(x+ai))=uint32(ce)
aj=12
cX=int64(*_u32(a,uint32(y+aj)))
cY=int64(*_u32(a,uint32(z+aj)))
cf=cX+(cY+int64(uint64(ce)>>(uint(S)%64)))
*_u32(a,uint32(x+aj))=uint32(cf)
cg=int64(uint64(cf)>>(uint(S)%64))
aU=aT+A
if ah!=aU{aT=aU
cb=cg
q=q+16
goto Q
}
aJ=cg
d:B=base.I32_wrap_i64(aJ)
R:C=n-d
if C==0{at=Y
D=B
goto e
}
aV=Z+aK
aW=C&3
if aW!=0{goto S
}
an=Y
a7=aV
ao=B
a8=C
T:if 4294967292<uint32(d-n){at=an
D=ao
goto e
}
i=an
j=a7
ap=ao
a9=a8
U:cm= *_i32(a,uint32(j))
ba=cm+ap
*_i32(a,uint32(i))=ba
bb=4
bc=0
bd=base.B2i32(ba==bc)&ap
cn= *_i32(a,uint32(j+bb))
be=bd+cn
*_i32(a,uint32(i+bb))=be
if be!=0{goto V
}
aq=bd
W:co= *_i32(a,uint32(j+8))
bf=aq+co
*_i32(a,uint32(i+8))=bf
if bf!=0{goto X
}
ar=aq
Y:cp= *_i32(a,uint32(j+12))
bg=ar+cp
*_i32(a,uint32(i+12))=bg
if bg!=0{goto Z
}
as=ar
aa:bh=16
bi=i+bh
bj=a9-4
if bj!=0{i=bi
j=j+bh
ap=as
a9=bj
goto U
}
at=bi
D=as
e: *_i32(a,uint32(at))=D
cq= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=cq+D
*_i32(a,uint32(l0)+12)=u
return 1
H:V=l1
goto I
J:W=l2
goto K
b:return 0
L: *_i32(a,uint32(l0)+12)=u
return 0
M:B=0
goto R
N:f=X
g=Z
h=aL
aN=d
b3=b2
ab:cH=int64(*_u32(a,uint32(h)))
cI=int64(*_u32(a,uint32(g)))
b4=cH+(b3+cI)
*_u32(a,uint32(f))=uint32(b4)
o=4
cJ=int64(*_u32(a,uint32(h+o)))
cK=int64(*_u32(a,uint32(g+o)))
R=32
b5=cJ+cK+int64(uint64(b4)>>(uint(R)%64))
*_u32(a,uint32(f+o))=uint32(b5)
aa=8
cL=int64(*_u32(a,uint32(h+aa)))
cM=int64(*_u32(a,uint32(g+aa)))
b6=cL+cM+int64(uint64(b5)>>(uint(R)%64))
*_u32(a,uint32(f+aa))=uint32(b6)
ab=12
cN=int64(*_u32(a,uint32(h+ab)))
cO=int64(*_u32(a,uint32(g+ab)))
b7=cN+cO+int64(uint64(b6)>>(uint(R)%64))
*_u32(a,uint32(f+ab))=uint32(b7)
aH=int64(uint64(b7)>>(uint(R)%64))
ac=16
aO=f+ac
aP=h+ac
aQ=g+ac
v=aN-o
if uint32(o)<=uint32(v){f=aO
g=aQ
h=aP
aN=v
b3=aH
goto ab
}
if v==0{aJ=aH
goto d
}
ad=aO
ae=aQ
af=aP
ag=v
b8=aH
goto O
S:ak=Y
al=aV
am=B
aX=aW
aY=C
ac:cl= *_i32(a,uint32(al))
aZ=cl+am
*_i32(a,uint32(ak))=aZ
a0=4
a1=ak+a0
a2=al+a0
a3=1
a4=aY-a3
a5=base.B2i32(aZ==0)&am
a6=aX-a3
if a6!=0{ak=a1
al=a2
am=a5
aX=a6
aY=a4
goto ac
}
an=a1
a7=a2
ao=a5
a8=a4
goto T
V:aq=bc
goto W
X:ar=0
goto Y
Z:as=0
goto aa
g:bk=l1
goto h
i:bl=0
aG=base.B2i32(l2==bl)-base.B2i32(l1==bl)
goto D
ad:G= *_i32(a,uint32(l1)+4)
cu= *_i32(a,uint32(l2)+4)
bx=G-cu
if bx!=0{e=bx
goto a
}
az=0
if G<=az{e=az
goto a
}
by=G<<2-4
aA=by+E
bz=G+1
aB=F+by
ae:bA= *_i32(a,uint32(aB))
bB= *_i32(a,uint32(aA))
if bA==bB{goto af
}
if uint32(bB)<uint32(bA){goto ag
}
bE= -1
ah:e=bE
goto a
j:ct=int32(*_u8(a,uint32(l2)+16))
if ct&4==0{goto ad
}
goto k
l:c=k
goto m
af:bC=4
bD=bz-1
if 2<=bD{aA=aA-bC
bz=bD
aB=aB-bC
goto ae
}
e=az
goto a
ag:bE=1
goto ah
p:cv= *_i32(a,uint32(F+c<<2))
if cv!=0{goto ai
}
I= -1
aj: *_i32(a,uint32(b)+12)=I
bG=I^ -1
*_i32(a,uint32(b)+12)=bG
bH=1
aC=bG&bH|I&H
aD=c+bH
goto q
ai:I=0
goto aj
s:K=0
goto t
u:L=0
goto v
w:cy= *_i32(a,uint32(E+c<<2))
if cy!=0{goto ak
}
N= -1
al: *_i32(a,uint32(b)+12)=N
bR=N^ -1
*_i32(a,uint32(b)+12)=bR
aE=bR|N&t
aF=c+1
goto x
ak:N=0
goto al
z:P=0
goto A
B:Q=0
goto C
E:cB= *_i32(a,uint32(l1)+12)
cC=Fn17349(m,l0,l1,l2)
a=m.M
cD=m.ExcPending
if cD!=0{goto b
}
*_i32(a,uint32(l0)+12)=cB
return cC
F:cE= *_i32(a,uint32(l2)+12)
cF=Fn17349(m,l0,l2,l1)
a=m.M
cG=m.ExcPending
if cG!=0{goto b
}
*_i32(a,uint32(l0)+12)=base.B2i32(cE==0)
return cF
}
func Fn17687(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var be,bf,bg,bh,bi,d,i,j,k,bj,ac,bk,l,g,ad,ae int32
var af,n,ag,ah,o,p,ai,aj,q,r,ak,s,t,al,u,v int32
var am,an,ao,ap,aq,ar,as,at,bl,w,au,av,x,aw,y,z int32
var ax,A,B,ay,C,D,az,aA,E,bm,bn,bo,bp,aB,bq,br int32
var bs,aC,aD,aE,bt,bu,bv,aF,bw,bx,by,bz,bA,bB,bC,e int32
var F,G,H,bD,aG,bE,I,h,aH,aI,aJ,J,aK,aL,K,L int32
var aM,aN,N,O,aO,P,Q,aP,R,S,aQ,aR,aS,aT,aU,aV int32
var aW,aX,bF,T,aY,aZ,U,a0,V,W,a1,X,Y,a2,Z,aa int32
var a3,a4,ab,bG,bH,bI,bJ,a5,bK,bL,bM,a6,a7,a8,bN,bO int32
var bP,a9,f,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,ba,b1 int32
var b2,b3,bb,b4,b5,b6,b7,b8,bc,b9,ca,cb,cc,cd,bd,c int32
var b,ce int32
be=m.G0
bf=m.G4
if be-bf<65536{goto f
}
bg=m.G0
m.G0=bg-32
bh= *_i32(a,uint32(l3)+20)
if bh==0{goto g
}
h:bi= *_i32(a,uint32(l2)+16)
d= *_i32(a,uint32(l0)+40)
i=0
j= *_i32(a,uint32(d)+4)
k=j-1
bj=int32(*_u8(a,uint32(d)+16))
if bj&4!=0{goto i
}
if j==0{goto j
}
bl= *_i32(a,uint32(d))
w= *_i32(a,uint32(bl+k<<2))
au=0
av=16
x=int32(uint32(w)>>(uint(av)%32))
if x!=0{goto k
}
aw=au
l:if x!=0{goto m
}
y=w
n:z=int32(uint32(y)>>8)
if z!=0{goto o
}
ax=0
p:if z!=0{goto q
}
A=y
r:B=int32(uint32(A)>>4)
if B!=0{goto s
}
ay=0
t:if B!=0{goto u
}
C=A
v:D=int32(uint32(C)>>2)
if D!=0{goto w
}
az=0
x:if D!=0{goto y
}
aA=C
z:E=k<<5|base.B2i32(w!=au)|aw|ax|ay|az+base.B2i32(1<uint32(aA))
d:bm=Fn17648(m,bi,E-1,-1,0,l4)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto A
}
br= *_i32(a,uint32(l2)+16)
bs= *_i32(a,uint32(br)+4)
if bs==0{goto h
}
aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+144)
if aD!=0{goto B
}
aF=aC
C:bw= *_i32(a,uint32(l2)+8)
bx= *_i32(a,uint32(l3)+8)
by= *_i32(a,uint32(l2)+16)
bz= *_i32(a,uint32(aF)+128)
bA=m.T0[bz].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,bw,bx,by,l4)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{goto D
}
E:bC= *_i32(a,uint32(l1)+12)
e= *_i32(a,uint32(l0)+40)
F=0
G= *_i32(a,uint32(e)+4)
H=G-1
bD=int32(*_u8(a,uint32(e)+16))
if bD&4!=0{goto F
}
if G==0{goto G
}
bF= *_i32(a,uint32(e))
T= *_i32(a,uint32(bF+H<<2))
aY=0
aZ=16
U=int32(uint32(T)>>(uint(aZ)%32))
if U!=0{goto H
}
a0=aY
I:if U!=0{goto J
}
V=T
K:W=int32(uint32(V)>>8)
if W!=0{goto L
}
a1=0
M:if W!=0{goto N
}
X=V
O:Y=int32(uint32(X)>>4)
if Y!=0{goto P
}
a2=0
Q:if Y!=0{goto R
}
Z=X
S:aa=int32(uint32(Z)>>2)
if aa!=0{goto T
}
a3=0
U:if aa!=0{goto V
}
a4=Z
W:ab=H<<5|base.B2i32(T!=aY)|a0|a1|a2|a3+base.B2i32(1<uint32(a4))
e:bG=Fn17648(m,bC,ab-1,-1,0,l4)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
if bG==0{goto X
}
bL= *_i32(a,uint32(l1)+12)
bM= *_i32(a,uint32(bL)+4)
if bM==0{goto E
}
a6= *_i32(a,uint32(l0))
a7= *_i32(a,uint32(a6)+144)
if a7!=0{goto Y
}
a9=a6
Z:f=0
bQ= *_i32(a,uint32(l1)+16)
bR= *_i32(a,uint32(l3)+8)
bS= *_i32(a,uint32(a9)+132)
bT=m.T0[bS].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,bQ,bR,l4)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT==0{c=f
goto c
}
bV= *_i32(a,uint32(l1)+8)
bW= *_i32(a,uint32(l1)+16)
bX= *_i32(a,uint32(l0))
bY= *_i32(a,uint32(bX)+132)
bZ=m.T0[bY].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,bV,bW,l4)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{c=f
goto c
}
ba= *_i32(a,uint32(l1)+8)
b1= *_i32(a,uint32(l0)+72)
b2=Fn17652(m,ba,ba,b1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{c=f
goto c
}
bb= *_i32(a,uint32(l1)+16)
b4= *_i32(a,uint32(l1)+12)
b5= *_i32(a,uint32(l0))
b6= *_i32(a,uint32(b5)+128)
b7=m.T0[b6].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,bb,bb,b4,l4)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{c=f
goto c
}
bc= *_i32(a,uint32(l1)+8)
b9= *_i32(a,uint32(l1)+12)
ca= *_i32(a,uint32(l0))
cb= *_i32(a,uint32(ca)+128)
cc=m.T0[cb].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,bc,bc,b9,l4)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
if cc==0{c=f
goto c
}
bd=0
*_i32(a,uint32(l2)+20)=bd
*_i32(a,uint32(l1)+20)=bd
c=1
c:b=c
b:ce=m.G0
m.G0=ce+32
return b
f:base.Wasm_trap_unreachable()
for{}
g:b=0
goto b
i:ac= *_i32(a,uint32(d)+8)
if 0<ac{goto aa
}
as=i
ab:if j!=0{goto ac
}
at=0
ad:E=at
goto d
aa:bk= *_i32(a,uint32(d))
l=bk
g=k
ad=i
ae=ac
af=i
ae:if g!=0{goto af
}
n= -1
ag:ag=0
ah=16
o= *_i32(a,uint32(l))
p=int32(uint32(o)>>(uint(ah)%32))
if p!=0{goto ah
}
ai=ag
ai:aj=0
if p!=0{goto aj
}
q=o
ak:r=int32(uint32(q)>>8)
if r!=0{goto al
}
ak=aj
am:if r!=0{goto an
}
s=q
ao:t=int32(uint32(s)>>4)
if t!=0{goto ap
}
al=0
aq:if t!=0{goto ar
}
u=s
as:v=int32(uint32(u)>>2)
if v!=0{goto at
}
am=0
au:if v!=0{goto av
}
an=u
aw:if g!=0{goto ax
}
ao=ai|base.B2i32(o!=aj)|ak|al|am+base.B2i32(1<uint32(an))
ay:ap=(n^-1)&32+ad+ao
aq=1
ar=ae-aq
if ar!=0{l=l+4
g=g-aq
ad=ap
ae=ar
af=n
goto ae
}
as=ap
goto ab
af:n=af
goto ag
ah:ai=ah
goto ai
aj:q=p
goto ak
al:ak=8
goto am
an:s=r
goto ao
ap:al=4
goto aq
ar:u=t
goto as
at:am=2
goto au
av:an=v
goto aw
ax:ao=ag
goto ay
ac:at=as
goto ad
j:E=0
goto d
k:aw=av
goto l
m:y=x
goto n
o:ax=8
goto p
q:A=z
goto r
s:ay=4
goto t
u:C=B
goto v
w:az=2
goto x
y:aA=D
goto z
a:return 0
A:Fn17928(m)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn17929(m,9127586,731,8912153)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aB=0
Fn17930(m,16,524291,aB,aB)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
b=0
goto b
B:aE= *_i32(a,uint32(l2)+16)
bt=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,aE,aE,l4)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if bt!=0{bv= *_i32(a,uint32(l0))
aF=bv
goto C
}
b=0
goto b
D:b=0
goto b
F:aG= *_i32(a,uint32(e)+8)
if 0<aG{goto az
}
aW=F
aA:if G!=0{goto aB
}
aX=0
aC:ab=aX
goto e
az:bE= *_i32(a,uint32(e))
I=bE
h=H
aH=F
aI=aG
aJ=F
aD:if h!=0{goto aE
}
J= -1
aF:aK=0
aL=16
K= *_i32(a,uint32(I))
L=int32(uint32(K)>>(uint(aL)%32))
if L!=0{goto aG
}
aM=aK
aH:aN=0
if L!=0{goto aI
}
N=K
aJ:O=int32(uint32(N)>>8)
if O!=0{goto aK
}
aO=aN
aL:if O!=0{goto aM
}
P=N
aN:Q=int32(uint32(P)>>4)
if Q!=0{goto aO
}
aP=0
aP:if Q!=0{goto aQ
}
R=P
aR:S=int32(uint32(R)>>2)
if S!=0{goto aS
}
aQ=0
aT:if S!=0{goto aU
}
aR=R
aV:if h!=0{goto aW
}
aS=aM|base.B2i32(K!=aN)|aO|aP|aQ+base.B2i32(1<uint32(aR))
aX:aT=(J^-1)&32+aH+aS
aU=1
aV=aI-aU
if aV!=0{I=I+4
h=h-aU
aH=aT
aI=aV
aJ=J
goto aD
}
aW=aT
goto aA
aE:J=aJ
goto aF
aG:aM=aL
goto aH
aI:N=L
goto aJ
aK:aO=8
goto aL
aM:P=O
goto aN
aO:aP=4
goto aP
aQ:R=Q
goto aR
aS:aQ=2
goto aT
aU:aR=S
goto aV
aW:aS=aK
goto aX
aB:aX=aW
goto aC
G:ab=0
goto e
H:a0=aZ
goto I
J:V=U
goto K
L:a1=8
goto M
N:X=W
goto O
P:a2=4
goto Q
R:Z=Y
goto S
T:a3=2
goto U
V:a4=aa
goto W
X:Fn17928(m)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Fn17929(m,9127586,746,8912153)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
a5=0
Fn17930(m,16,524291,a5,a5)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
b=0
goto b
Y:a8= *_i32(a,uint32(l1)+12)
bN=m.T0[a7].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,a8,a8,l4)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN!=0{bP= *_i32(a,uint32(l0))
a9=bP
goto Z
}
b=0
goto b
}
func Fn18318(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,y,d,z,A,e,B,C,f,D,E,g,F,G,j,H int64
var I,h,J,K,i,L,N,b,c,k,l,n,o,p,q,r int64
var s,t,u,v,w int64
x= *_i64(a,uint32(l2))
y= *_i64(a,uint32(l1))
d=x+y
*_i64(a,uint32(l0))=d
z= *_i64(a,uint32(l2)+8)
A= *_i64(a,uint32(l1)+8)
e=z+A
*_i64(a,uint32(l0)+8)=e
B= *_i64(a,uint32(l2)+16)
C= *_i64(a,uint32(l1)+16)
f=B+C
*_i64(a,uint32(l0)+16)=f
D= *_i64(a,uint32(l2)+24)
E= *_i64(a,uint32(l1)+24)
g=D+E
*_i64(a,uint32(l0)+24)=g
F= *_i64(a,uint32(l2)+32)
G= *_i64(a,uint32(l1)+32)
j=F+G
*_i64(a,uint32(l0)+32)=j
H= *_i64(a,uint32(l2)+40)
I= *_i64(a,uint32(l1)+40)
h=H+I
*_i64(a,uint32(l0)+40)=h
J= *_i64(a,uint32(l2)+48)
K= *_i64(a,uint32(l1)+48)
i=J+K
*_i64(a,uint32(l0)+48)=i
L= *_i64(a,uint32(l2)+56)
N= *_i64(a,uint32(l1)+56)
b=72057594037927935
c=56
k=f&b+int64(uint64(e)>>(uint(c)%64))
l=g&b+int64(uint64(f)>>(uint(c)%64))
*_i64(a,uint32(l0)+24)=int64(uint64(k)>>(uint(c)%64))+l&b
n=e&b+int64(uint64(d)>>(uint(c)%64))
*_i64(a,uint32(l0)+16)=k&b+int64(uint64(n)>>(uint(c)%64))
o=i&b+int64(uint64(h)>>(uint(c)%64))
p=L+N
q=int64(uint64(i)>>(uint(c)%64))+p&b
*_i64(a,uint32(l0)+56)=int64(uint64(o)>>(uint(c)%64))+q&b
r=int64(uint64(p)>>(uint(c)%64))
s=d&b+r
*_i64(a,uint32(l0)+8)=n&b+int64(uint64(s)>>(uint(c)%64))
t=int64(uint64(q)>>(uint(c)%64))
*_i64(a,uint32(l0))=t+s&b
u=r+j
v=h&b+int64(uint64(u)>>(uint(c)%64))
*_i64(a,uint32(l0)+48)=o&b+int64(uint64(v)>>(uint(c)%64))
w=u&b+int64(uint64(g)>>(uint(c)%64))+t
*_i64(a,uint32(l0)+40)=v&b+int64(uint64(w)>>(uint(c)%64))
*_i64(a,uint32(l0)+32)=w&b+int64(uint64(l)>>(uint(c)%64))
return
}
func Fn18596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,A,B,b,C,d,k,h,D,l,E,F,G,H,I,J int32
var n,K,L,N,o,O,p,f,i,g,P,e,j,Q,q,R int32
var S,T,U,V,W,r,X,Y,Z,s,aa,t,ab,u,v,w int32
var ac,c int32
var x,ad,ae,y,af,ag int64
z=m.G0
A=m.G4
if z-A<65536{goto e
}
B=m.G0
b=B-80
m.G0=b
if l0==0{c=0
goto c
}
C= *_i32(a,uint32(l0)+48)
if C!=0{goto f
}
u= *_i32(a,uint32(l0)+8)
if u==0{goto b
}
v= *_i32(a,uint32(u)+92)
if v==0{goto b
}
w=m.T0[v].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,10,0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if 0<w{c=w
goto c
}
b:c=0
c:m.G0=b+80
return c
e:base.Wasm_trap_unreachable()
for{}
f:d=b+32
k=0
*_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=k
*_i32(a,uint32(d)+8)=k
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=8414207
h=b+12
*_i32(a,uint32(h)+16)=0
x=0
*_i64(a,uint32(h)+8)=x
*_i64(a,uint32(h))=x
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=D
ad= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=ad
ae= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=ae
l= *_i32(a,uint32(l0)+48)
if l!=0{goto g
}
H= *_i32(a,uint32(l0))
if H==0{goto h
}
L=Fn18498(m,l0,b+32)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{goto b
}
i:o=b+32
if o==0{goto j
}
O= *_i32(a,uint32(o)+16)
p=base.B2i32(O!= -1)
k:if p==0{goto b
}
f= *_i32(a,uint32(b)+48)
if f== -1{goto b
}
i=0
*_i32(a,uint32(l1))=i
g=Fn18826(m,f,9133819,1409)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if g==0{c=i
goto c
}
e=b+32
*_i32(a,uint32(e)+16)= -1
*_i32(a,uint32(e)+12)=f
*_i32(a,uint32(e)+8)=g
*_i32(a,uint32(e)+4)=5
*_i32(a,uint32(e))=8414207
j=b+12
*_i32(a,uint32(j)+16)=0
y=0
*_i64(a,uint32(j)+8)=y
*_i64(a,uint32(j))=y
Q= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=Q
af= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=af
ag= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=ag
q= *_i32(a,uint32(l0)+48)
if q!=0{goto l
}
U= *_i32(a,uint32(l0))
if U==0{goto m
}
Y=Fn18498(m,l0,b+32)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y<=0{goto d
}
n:s=b+32
if s==0{goto o
}
aa= *_i32(a,uint32(s)+16)
t=base.B2i32(aa!= -1)
p:if t!=0{goto q
}
d:Fn18829(m,g,9133819,1416)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
c=i
goto c
g:E= *_i32(a,uint32(l0)+52)
F=Fn18442(m,l,E,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if 0<F{goto i
}
goto b
a:return 0
h:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9133819,2389,8569588)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=0
Fn17930(m,6,163,n,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
j:p=0
goto k
q: *_i32(a,uint32(l1))=g
c=f
goto c
l:R= *_i32(a,uint32(l0)+52)
S=Fn18442(m,q,R,b+32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if 0<S{goto n
}
goto d
m:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9133819,2389,8569588)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
r=0
Fn17930(m,6,163,r,r)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto d
o:t=0
goto p
}
func Fn18606(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int64,l5 int64,l6 int64,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var l,u,b,v,w,n,x,o,y,i,z,A,c,p,q,d int32
var r,s,B,e,C,f,D,g,E,h,F,j,G,H,I,J int32
var k int32
var K,L,N,O,P,Q,R,S,T,U,t,V,W int64
l=0
u=m.G0
b=u-208
m.G0=b
*_i64(a,uint32(b)+200)=l4
*_i64(a,uint32(b)+176)=0
*_i64(a,uint32(b)+184)=l6
*_i64(a,uint32(b)+192)=l5
if 4294967296<=uint64(l5|l6){goto c
}
*_i64(a,uint32(b)+176)=33554432
o=Fn18405(m,l9,9186290,l10)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=Fn18401(m,o)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn18407(m,o)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i==0{k=l
goto b
}
c=b+32
if l0!=0{goto d
}
p=9844351
e:if l0!=0{goto f
}
q=0
g: *_i32(a,uint32(c)+16)= -1
*_i32(a,uint32(c)+12)=q
*_i32(a,uint32(c)+8)=p
*_i32(a,uint32(c)+4)=5
*_i32(a,uint32(c))=8547355
d=b+12
if l2!=0{goto h
}
r=9844351
i:if l2!=0{goto j
}
s=0
k: *_i32(a,uint32(d)+16)= -1
*_i32(a,uint32(d)+12)=s
*_i32(a,uint32(d)+8)=r
*_i32(a,uint32(d)+4)=5
*_i32(a,uint32(d))=8498039
B= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=B
K= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=K
L= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=L
e=b+12
*_i64(a,uint32(e)+12)= -4294967288
*_i32(a,uint32(e)+8)=b+200
*_i32(a,uint32(e)+4)=2
*_i32(a,uint32(e))=8768921
C= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+88)=C
N= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+80)=N
O= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+72)=O
f=b+12
*_i64(a,uint32(f)+12)= -4294967288
*_i32(a,uint32(f)+8)=b+192
*_i32(a,uint32(f)+4)=2
*_i32(a,uint32(f))=8685424
D= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+108)=D
P= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+100)=P
Q= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+92)=Q
g=b+12
*_i64(a,uint32(g)+12)= -4294967288
*_i32(a,uint32(g)+8)=b+184
*_i32(a,uint32(g)+4)=2
*_i32(a,uint32(g))=8696614
E= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+128)=E
R= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+120)=R
S= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+112)=S
h=b+12
*_i64(a,uint32(h)+12)= -4294967288
*_i32(a,uint32(h)+8)=b+176
*_i32(a,uint32(h)+4)=2
*_i32(a,uint32(h))=8581029
F= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+148)=F
T= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+140)=T
U= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+132)=U
j=b+12
*_i32(a,uint32(j)+16)=0
t=0
*_i64(a,uint32(j)+8)=t
*_i64(a,uint32(j))=t
G= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+168)=G
V= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+160)=V
W= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+152)=W
H=Fn18403(m,i,l7,l8,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn18402(m,i)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=base.B2i32(H==1)
b:m.G0=b+208
return k
c:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9121142,50,8429404)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
n=0
Fn17930(m,6,187,n,n)
a=m.M
x=m.ExcPending
if x==0{k=l
goto b
}
a:return 0
d:p=l0
goto e
f:q=l1
goto g
h:r=l2
goto i
j:s=l3
goto k
}
func Fn19113(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var h,N,b,s,O,t,c,P,u,i,j,k,v,Q,R,S int32
var T,U,V,W,X,Y,Z,aa,C,ab,e,l,w,n,ac,ad int32
var D,x,E,F,y,o,p,G,f,q,z,A,H,ae,af,I int32
var B,J,K,g,r,ag,d,ah,ai,L,aj,ak int32
h=0
N=m.G0
b=N-80
m.G0=b
*_i32(a,uint32(b)+12)=h
s= *_i32(a,uint32(l0)+8)
if l0==h{goto f
}
O= *_i32(a,uint32(l0)+12)
t=O
g:if s<65{goto h
}
Fn18774(m,9273437,9118783,92)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:t=0
goto g
h:if uint32(t)<17{goto i
}
Fn18774(m,9273546,9118783,93)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:if l3!=0{goto j
}
L=s
k:m.G0=b+80
return L
j:c=Fn17984(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if c==0{d=0
goto b
}
u=l5
i=s
j=t
k=h
v=h
l:Q=Fn17991(m,c,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{d=0
goto b
}
if v==0{goto d
}
S= *_i32(a,uint32(b)+12)
T=Fn17992(m,c,b+16,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto d
}
d=0
b:Fn17985(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn18832(m,b+16,64)
a=m.M
ai=m.ExcPending
if ai==0{L=d
goto k
}
a:return 0
m:ag= *_i32(a,uint32(l0)+8)
d=ag
goto b
d:V=Fn17992(m,c,l3,l4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{d=0
goto b
}
if l2==0{goto n
}
X=Fn17992(m,c,l2,8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{d=0
goto b
}
n:Z=Fn17994(m,c,b+16,b+12)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{d=0
goto b
}
if i==0{goto o
}
ab= *_i32(a,uint32(b)+12)
e=u
l=0
w=i
n=ab
p:if l==n{y=e
o=w
p=n
goto e
}
if e!=0{goto q
}
D=n
x=0
r:E=1
F=w-E
if F!=0{e=x
l=l+E
w=F
n=D
goto p
}
y=x
o=0
p=i
e:if j==0{goto s
}
G= *_i32(a,uint32(b)+12)
if p==G{g=j
r=k
goto c
}
f=k
q=p
z=j
A=G
t:if q==A{goto u
}
H=0
if f!=0{goto v
}
I=A
B=H
w:J=1
K=z-J
if K!=0{f=B
q=q+J
z=K
A=I
goto t
}
g=H
r=B
c:if o|g!=0{u=y
i=o
j=g
k=r
v=v+1
goto l
}
goto m
o:C=0
y=u
o=C
p=C
goto e
q:ac=int32(*_u8(a,uint32(b+16+l)))
*_u8(a,uint32(e))=uint8(ac)
ad= *_i32(a,uint32(b)+12)
D=ad
x=e+1
goto r
s:g=0
r=k
goto c
u:g=z
r=f
goto c
v:ae=int32(*_u8(a,uint32(b+16+q)))
*_u8(a,uint32(f))=uint8(ae)
af= *_i32(a,uint32(b)+12)
I=af
B=f+1
goto w
}
func Fn19622(m*base.Module,l0 int32)int32{a:=m.M
var r,H,ax,I,ay,J,l,d,c,K,az,L,o,s,aA,aB int32
var aC,i,b,w,t,aD,aE,aF,j,aG,N,O,aH,aI,p,u int32
var aJ,P,Q,aK,aL,k,x,aM,R,y,aN,S,T,U,V,aO int32
var W,z,aP,X,Y,Z,aa,aQ,ab,A,aR,ac,ad,ae,af,ag int32
var aS,h,aT,aU,aV,aW,B,aX,aY,ah,aZ,q,a0,a1,a2,ai int32
var a3,a4,aj,C,a5,ak,al,am,an,a6,ao,D,E,v,a7,a8 int32
var a9,n,ba,ap,aq,ar,bb,as,F,bc,at,au,av,aw,e,f int32
var g,bd,be,G int32
r=0
H=1
if l0==r{G=H
goto c
}
ax= *_i32(a,uint32(l0))
switch ax{case 0:G=H
goto c
case 1:goto l
default:}
m:return 0
c:return G
l:I= *_i32(a,uint32(l0)+4)
if I==0{goto n
}
ay= *_i32(a,uint32(I))
J=ay
o:if J==0{goto m
}
l=r
d=r
c=r
p:K= *_i32(a,uint32(l0)+4)
if K==0{goto q
}
az= *_i32(a,uint32(K))
L=az
r:o= *_i32(a,uint32(l0)+4)
if L-1<=l{goto s
}
s=0
if o==s{i=s
goto d
}
if l<0{i=s
goto d
}
aA= *_i32(a,uint32(o))
if aA<=l{i=s
goto d
}
aB= *_i32(a,uint32(o)+4)
aC= *_i32(a,uint32(aB+l<<2))
i=aC
d:b=0
w= *_i32(a,uint32(l0)+4)
t=l+1
if w==b{j=b
goto e
}
if t<0{j=b
goto e
}
aD= *_i32(a,uint32(w))
if aD<=t{j=b
goto e
}
aE= *_i32(a,uint32(w)+4)
aF= *_i32(a,uint32(aE+t<<2))
j=aF
e:if i==0{e=b
f=d
g=c
goto b
}
aG= *_i32(a,uint32(i))
switch aG{case 0:goto t
case 1:goto u
default:e=b
f=d
g=c
}
b:Fn17052(m,g)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
Fn17307(m,f)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
G=e
goto c
n:J= -1
goto o
s:if o==0{goto v
}
a6= *_i32(a,uint32(o))
ao=a6
w:D= *_i32(a,uint32(l0)+4)
E=ao-1
v=0
if D==v{n=v
goto f
}
if E<0{n=v
goto f
}
a7= *_i32(a,uint32(D))
if a7<=E{n=v
goto f
}
a8= *_i32(a,uint32(D)+4)
a9= *_i32(a,uint32(a8+E<<2))
n=a9
f:if n==0{goto g
}
ba= *_i32(a,uint32(n))
if ba!=1{goto g
}
ap= *_i32(a,uint32(n)+4)
aq= *_i32(a,uint32(ap))
ar= *_i32(a,uint32(ap)+4)
bb= *_i32(a,uint32(aq)+4)
as=256
F=bb&as
bc= *_i32(a,uint32(ar)+4)
if F!=bc&as{goto x
}
au=Fn17056(m,aq,ar)
a=m.M
if F!=0{goto y
}
av=au
z:aw=av
A:if 0<aw{e=0
f=d
g=c
goto b
}
g:e=1
f=d
g=c
goto b
q:L= -1
goto r
h:if j==0{e=b
f=d
g=c
goto b
}
aJ= *_i32(a,uint32(j))
switch aJ{case 0:goto B
case 1:goto C
default:e=b
f=d
g=c
goto b
}
u:O= *_i32(a,uint32(i)+4)
aH= *_i32(a,uint32(O)+4)
aI= *_i32(a,uint32(O))
p=aI
u=aH
goto h
t:N= *_i32(a,uint32(i)+4)
p=N
u=N
goto h
i:aM= *_i32(a,uint32(p)+4)
R=256
y=aM&R
aN= *_i32(a,uint32(k)+4)
if y!=aN&R{goto D
}
T=Fn17056(m,p,k)
a=m.M
if y!=0{goto E
}
U=T
F:V=U
G:if 0<=V{e=b
f=d
g=c
goto b
}
aO= *_i32(a,uint32(p)+4)
W=256
z=aO&W
aP= *_i32(a,uint32(u)+4)
if z!=aP&W{goto H
}
Y=Fn17056(m,p,u)
a=m.M
if z!=0{goto I
}
Z=Y
J:aa=Z
K:if 0<aa{e=b
f=d
g=c
goto b
}
aQ= *_i32(a,uint32(k)+4)
ab=256
A=aQ&ab
aR= *_i32(a,uint32(x)+4)
if A!=aR&ab{goto L
}
ad=Fn17056(m,k,x)
a=m.M
if A!=0{goto M
}
ae=ad
N:af=ae
O:if 0<af{e=b
f=d
g=c
goto b
}
if d!=0{h=d
goto j
}
ag=Fn17308(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if ag!=0{h=ag
goto j
}
B=0
k:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9132601,301,8804922)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
ah=0
Fn17930(m,34,524291,ah,ah)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
e=b
f=B
g=c
goto b
C:Q= *_i32(a,uint32(j)+4)
aK= *_i32(a,uint32(Q)+4)
aL= *_i32(a,uint32(Q))
k=aL
x=aK
goto i
B:P= *_i32(a,uint32(j)+4)
k=P
x=P
goto i
D:if y!=0{goto P
}
S=1
Q:V=S
goto G
P:S= -1
goto Q
E:U=0-T
goto F
H:if z!=0{goto R
}
X=1
S:aa=X
goto K
R:X= -1
goto S
I:Z=0-Y
goto J
L:if A!=0{goto T
}
ac=1
U:af=ac
goto O
T:ac= -1
goto U
M:ae=0-ad
goto N
V:q=Fn17002(m,h,c)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if q==0{goto W
}
a4= *_i32(a,uint32(q)+4)
aj=256
C=a4&aj
a5= *_i32(a,uint32(k)+4)
if C!=a5&aj{goto X
}
al=Fn17056(m,q,k)
a=m.M
if C!=0{goto Y
}
am=al
Z:an=am
aa:if an<0{l=t
d=h
c=q
goto p
}
e=b
f=h
g=q
goto b
j:aT=Fn17003(m,u,h)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aT==0{B=h
goto k
}
aV=Fn17397(m,h,1)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto V
}
B=h
goto k
a:return 0
W:Fn17928(m)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn17929(m,9132601,307,8804922)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
ai=0
Fn17930(m,34,524301,ai,ai)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
e=b
f=h
g=c
goto b
X:if C!=0{goto ab
}
ak=1
ac:an=ak
goto aa
ab:ak= -1
goto ac
Y:am=0-al
goto Z
v:ao= -1
goto w
x:if F!=0{goto ad
}
at=1
ae:aw=at
goto A
ad:at= -1
goto ae
y:av=0-au
goto z
}
func Fn19811(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,b,D,E,F,p,G,H,I,q,J,K,L,r,N,s int32
var O,P,t,Q,u,R,S,T,l,U,V,W,v,X,w,x int32
var d,Y,Z,aa,y,n,ab,ac,z,e,A,c,ad,ae,af,ag int32
var B,ah,ai,aj,f,g,h,i,ak,al,o,am,an,ao,C,j int32
var ap int32
k=0
b=Fn17099(m,24362176)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto i
}
if l0==0{goto j
}
K= *_i32(a,uint32(b))
Fn17014(m,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r=Fn19072(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b))=r
if r==0{goto c
}
s=0
if b==s{goto k
}
u=l1&4096
if u!=0{goto l
}
if l3!= -1{goto m
}
y=s
n=k
n:if l1!=0{z=y
e=n
goto e
}
Fn17052(m,n)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
j=1
d:if j==0{goto c
}
return b
a:return 0
i:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9120913,297,9269728)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
p=0
Fn17930(m,11,524301,p,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return 0
c:Fn19961(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return 0
j:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9120913,339,8520286)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
q=0
Fn17930(m,11,786690,q,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
k:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn17929(m,9120913,355,9143881)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
t=0
Fn17930(m,11,786690,t,t)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
j=0
goto d
f:j=C
goto d
b:Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9120913,h,9143881)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
o=0
Fn17930(m,11,i,o,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17124(m,g)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17052(m,f)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
C=o
goto f
e:A=524301
c=Fn17099(m,24126376)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if c==0{goto o
}
if u!=0{goto g
}
if l3!= -1{goto g
}
ae=Fn17037(m,c,l1,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{B=e
goto h
}
f=e
g=c
h=389
i=A
goto b
p:ac= *_i32(a,uint32(l)+4)
z=ac
e=l
goto e
l:R= *_i32(a,uint32(b))
S=Fn19065(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
l=Fn17031(m,0,l2,l3,l1,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l!=0{goto p
}
Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9120913,362,9143881)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
v=0
Fn17930(m,11,524301,v,v)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j=0
goto d
m:w=524301
x=369
d=Fn17054(m,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if d==0{f=d
g=k
h=x
i=w
goto b
}
Z=Fn17049(m,d,l2,l3)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{f=d
g=k
h=x
i=w
goto b
}
y=l1
n=d
goto n
o:f=e
g=0
h=384
i=A
goto b
h:ah= *_i32(a,uint32(b)+4)
ai=Fn19448(m,ah,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{C=1
goto f
}
f=B
g=c
h=397
i=524303
goto b
g:Fn17036(m,c,z,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
B=0
goto h
}
func Fn21614(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,v,c,w,x,g,y,z,l,A,n,B,C,o,D,i int32
var E,F,p,G,h,H,q,e,I,J,K,r,L,j,N,O int32
var P,s,Q,R,k,t,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,u,d,ag,ah,f int32
b=0
v=m.G0
c=v-80
m.G0=c
w=Fn21615(m,l0,l3)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if w==0{f=b
goto c
}
g= *_i32(a,uint32(l0+4))
if g==0{goto d
}
n= *_i32(a,uint32(l0)+12)
if n==0{goto e
}
i= *_i32(a,uint32(l0)+20)
if i==0{goto f
}
h= *_i32(a,uint32(l0)+24)
H= *_i32(a,uint32(l0)+16)
q=0
*_i32(a,uint32(c)+12)=q
if l1==q{f=b
goto c
}
if l2==0{f=b
goto c
}
e=Fn17984(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e==0{goto g
}
j=Fn18082(m,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if uint32(l2)<=uint32(j-1){d=b
goto b
}
O=Fn17991(m,e,g)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{d=b
goto b
}
if h!=1048576{goto h
}
t=1048576
i:S=Fn17992(m,e,i,t)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{d=b
goto b
}
U=Fn17994(m,e,c+16,c+12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{d=b
goto b
}
W=Fn17991(m,e,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{d=b
goto b
}
Y=Fn17992(m,e,c+16,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{d=b
goto b
}
aa=Fn17992(m,e,n,H)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{d=b
goto b
}
ac=Fn17992(m,e,c+16,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{d=b
goto b
}
ae=Fn17994(m,e,c+16,c+12)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{d=b
goto b
}
u= *_i32(a,uint32(c)+12)
if u!=0{goto j
}
k:d=1
b:Fn17985(m,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn18832(m,c+16,64)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
f=d
c:m.G0=c+80
return f
a:return 0
d:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9130730,139,8877579)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
l=0
Fn17930(m,57,129,l,l)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=b
goto c
e:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9130730,143,8877579)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
o=0
Fn17930(m,57,255,o,o)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=b
goto c
f:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9130730,147,8877579)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
p=0
Fn17930(m,57,130,p,p)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=b
goto c
g:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9130730,303,9286552)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
r=0
Fn17930(m,57,129,r,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=b
goto b
h:s=0
l:Q=Fn17992(m,e,i,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{d=b
goto b
}
k=s+h
if uint32(k)<uint32(1048576-h){s=k
goto l
}
t=1048576-k
goto i
j:base.MemoryCopy(m,l1,c+16,u)
goto k
}
func Fn21933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,y,z,A,b,B,q,g,C,r,s,D,E,h,F,t int32
var G,H,e,I,J,K,c,L,N,O,u,v,P,w,Q,R int32
var S,T,i,U,V,j,W,X,k,Y,Z,l,aa,ab,f,n int32
var o,ac,ad,ae,x int32
var p int64
d=0
if l0==d{f=d
goto b
}
y= *_i32(a,uint32(l0)+124)
if y!=0{f=d
goto b
}
z= *_i32(a,uint32(l0)+40)
if z==0{goto f
}
g:b=Fn18843(m,l0,128,9126479,1720)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if b==0{f=d
goto b
}
q=0
*_i32(a,uint32(b)+48)=q
p=0
*_i64(a,uint32(b)+40)=p
*_i64(a,uint32(b)+32)=p
*_i64(a,uint32(b)+24)=p
g= *_i32(a,uint32(l0)+32)
if g==q{goto c
}
C= *_i32(a,uint32(l0)+40)
if C!=0{goto h
}
s=l1& -2
i:switch s&3-1{case 0:goto j
case 1:goto k
case 2:goto e
default:}
c:i= *_i32(a,uint32(b)+8)
U= *_i32(a,uint32(i)+16)
if U==0{goto l
}
m:j= *_i32(a,uint32(b)+12)
W= *_i32(a,uint32(j)+16)
if W==0{goto n
}
o:k= *_i32(a,uint32(b)+16)
Y= *_i32(a,uint32(k)+16)
if Y==0{goto p
}
q:l= *_i32(a,uint32(b)+20)
aa= *_i32(a,uint32(l)+16)
if aa==0{goto r
}
s:f=b
b:x=f
t:return x
e:Fn18829(m,b,9126479,1756)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
x=0
goto t
d:Fn18829(m,o,9126479,1587)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn18829(m,n,9126479,1588)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto e
f:A= *_i32(a,uint32(l0)+48)
if A!=0{f=d
goto b
}
goto g
a:return 0
u: *_i64(a,uint32(b)+44)=0
*_i32(a,uint32(b)+32)=h
*_i32(a,uint32(b)+28)=b+88
*_i32(a,uint32(b)+24)=b+56
S= *_i32(a,uint32(b))
T= *_i32(a,uint32(S)+40)
*_i32(a,uint32(b)+36)=h+T<<9
goto c
j:G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+16)
e=Fn18843(m,g,H,9126479,1743)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+8)
c=Fn18826(m,K,9126479,1744)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if e==0{n=c
o=e
goto d
}
if c==0{n=c
o=e
goto d
}
*_i32(a,uint32(b)+40)=c
*_i32(a,uint32(b)+48)=0
*_i32(a,uint32(b)+32)=e
*_i32(a,uint32(b)+28)=b+88
*_i32(a,uint32(b)+24)=b+56
N= *_i32(a,uint32(b))
O= *_i32(a,uint32(N)+40)
u=O<<9
*_i32(a,uint32(b)+36)=e+u
v=c+u
*_i32(a,uint32(b)+44)=v
P= *_i32(a,uint32(l0))
w= *_i32(a,uint32(P)+8)
if w!=0{goto v
}
w:R= *_i32(a,uint32(l0)+48)
if R==0{goto c
}
*_i32(a,uint32(b)+48)=v+32
goto c
k:D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+16)
h=Fn18843(m,g,E,9126479,1739)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if h!=0{goto u
}
t=0
n=t
o=t
goto d
h:if l1&1!=0{goto x
}
r=l1
y:s=r
goto i
x:r=l1& -3
goto y
v:Q= *_i32(a,uint32(l0)+40)
base.MemoryCopy(m,c,Q,w)
goto w
l:V= *_i32(a,uint32(i)+40)
*_i32(a,uint32(i)+40)=V+1
goto m
n:X= *_i32(a,uint32(j)+40)
*_i32(a,uint32(j)+40)=X+1
goto o
p:Z= *_i32(a,uint32(k)+40)
*_i32(a,uint32(k)+40)=Z+1
goto q
r:ab= *_i32(a,uint32(l)+40)
*_i32(a,uint32(l)+40)=ab+1
goto s
}
func Fn22229(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,u,b,q,l,i,f,g,h,v,w,x,y,z,A,B int32
var C,D,p,E,F,G,c,d,e,r,s,H,I,n,t,J int32
var K,L,N,O,P,j int32
var k int64
o=0
u=m.G0
b=u-352
m.G0=b
if l0==o{goto h
}
if l1==0{goto d
}
q= *_i32(a,uint32(l1))
if q==0{goto d
}
l=l1
i=q
f=o
g=o
h=o
i:v=int32(*_u8(a,uint32(i)))
switch v-100{case 0:goto j
default:c=f
d=g
e=h
case 10:goto k
case 12:goto l
}
a:r=l+20
s= *_i32(a,uint32(r))
if s!=0{l=r
i=s
f=c
g=d
h=e
goto i
}
if c==0{goto f
}
H=Fn18900(m,c,l0+20)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if H!=0{goto f
}
j=0
c:m.G0=b+352
return j
h:j=0
goto c
d:j=1
goto c
e:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
Fn17929(m,9111571,p,8673916)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
*_i32(a,uint32(b))=i
Fn17930(m,57,252,9040380,b)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
j=0
goto c
l:D=Fn37990(m,8594314,i+1)
a=m.M
if D!=0{c=f
d=g
e=h
goto a
}
if g==0{c=f
d=l
e=h
goto a
}
p=226
goto e
k:C=Fn37990(m,8916750,i+1)
a=m.M
if C!=0{c=f
d=g
e=h
goto a
}
if f==0{c=l
d=g
e=h
goto a
}
p=215
goto e
j:w=int32(*_u8(a,uint32(i)+1))
if w!=105{c=f
d=g
e=h
goto a
}
x=int32(*_u8(a,uint32(i)+2))
if x!=103{c=f
d=g
e=h
goto a
}
y=int32(*_u8(a,uint32(i)+3))
if y!=101{c=f
d=g
e=h
goto a
}
z=int32(*_u8(a,uint32(i)+4))
if z!=115{c=f
d=g
e=h
goto a
}
A=int32(*_u8(a,uint32(i)+5))
if A!=116{c=f
d=g
e=h
goto a
}
B=int32(*_u8(a,uint32(i)+6))
if B!=0{c=f
d=g
e=h
goto a
}
if h==0{c=f
d=g
e=l
goto a
}
p=186
goto e
b:return 0
f:if e==0{goto d
}
n=0
*_u16(a,uint32(b)+336)=uint16(n)
k=0
*_i64(a,uint32(b)+328)=k
*_i64(a,uint32(b)+320)=k
*_i64(a,uint32(b)+312)=k
*_i64(a,uint32(b)+304)=k
*_i64(a,uint32(b)+296)=k
*_i64(a,uint32(b)+288)=k
*_i32(a,uint32(b)+284)=b+288
t=b+16
base.MemoryFill(m,t,n,int32(256))
*_i32(a,uint32(b)+12)=t
J=Fn18912(m,e,b+284,50)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J==0{j=n
goto c
}
if d!=0{goto m
}
g:O=Fn22247(m,l0,b+288,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O!=0{goto d
}
j=n
goto c
m:L=Fn18912(m,d,b+12,256)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L==0{j=n
goto c
}
goto g
goto g
}
func Fn22429(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{c:=m.M
var e,i,j,f,k,a,b,g,d,l,n,o,h,p int32
e=18
if l2<=1093{goto d
}
switch l2-1094{case 0:goto e
case 1:goto f
case 2:goto g
case 3:goto h
case 4:goto i
case 5:goto j
default:case 49:goto k
}
c:Fn17928(m)
c=m.M
n=m.ExcPending
if n!=0{goto b
}
Fn17929(m,9125875,271,9417310)
c=m.M
o=m.ExcPending
if o!=0{goto b
}
h=0
Fn17930(m,4,116,h,h)
c=m.M
p=m.ExcPending
if p!=0{goto b
}
return 0
a:g=l4+a
d=Fn18826(m,g,9125875,275)
c=m.M
l=m.ExcPending
if l!=0{goto b
}
if d==0{goto l
}
if a!=0{goto m
}
n:if l4!=0{goto o
}
p: *(*int32)(unsafe.Add(c,uint32(l1)))=g
*(*int32)(unsafe.Add(c,uint32(l0)))=d
return 1
q:a=e
b=24511840
goto a
j:a=19
b=24512224
goto a
i:a=19
b=24512192
goto a
h:a=19
b=24512160
goto a
g:a=19
b=24512128
goto a
f:a=19
b=24512096
goto a
e:a=19
b=24512064
goto a
r:a=19
b=24512032
goto a
s:a=19
b=24512000
goto a
t:a=19
b=24511968
goto a
u:a=19
b=24511936
goto a
v:a=15
b=24511906
goto a
k:a=e
b=24511888
goto a
w:a=15
b=24511858
goto a
x:Fn17928(m)
c=m.M
i=m.ExcPending
if i!=0{goto b
}
Fn17929(m,9125875,265,9417310)
c=m.M
j=m.ExcPending
if j!=0{goto b
}
f=0
Fn17930(m,4,117,f,f)
c=m.M
k=m.ExcPending
if k!=0{goto b
}
return 0
d:if l2<=116{goto y
}
switch l2-672{case 0:goto t
case 1:goto s
case 2:goto r
case 3:goto u
default:}
if l2==117{goto w
}
if l2==257{a=e
b=24511808
goto a
}
goto c
y:switch l2{case 0:goto x
case 1,2,3:goto c
case 4:goto q
default:}
if l2==64{goto v
}
if l2!=95{goto c
}
a=14
b=24511784
goto a
b:return 0
l:return 0
m:base.MemoryCopy(m,d,b,a)
goto n
o:base.MemoryCopy(m,d+a,l3,l4)
goto p
}
func Fn23026(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,z,j,k,A,B,e,C,D,E,l,n,F,G,d,H int32
var I,J,K,o,p,q,L,N,b,O,P,Q,R,S,r,s int32
var t,u,v,T,w,U,x,f,V,i,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,c int32
var y,ah,ai,aj int64
var ak,g float64
h=int32(*_u16(a,uint32(l2)+16))
z=int32(*_u8(a,uint32(h&63)+uint32(_consts[96])))
switch z-1{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
default:}
af=Fn23021(m,l0,l1-1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=af
b:return c
e:ab= *_i32(a,uint32(l2)+8)
aj=int64(*_i32(a,uint32(l2)+12))
ac=int32(*_u8(a,uint32(l2)+18))
ad=Fn23022(m,l0,l1,ab,aj,-1,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
return ad
f:if h&1024!=0{goto g
}
ai=int64(*_i32(a,uint32(l2)+12))
t= *_i32(a,uint32(l2)+8)
u=l1-1
v=Fn23021(m,l0,u)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if v!=0{c=v
goto b
}
if t==0{goto h
}
w=0
U= *_i32(a,uint32(l0)+100)
x=U+u*40
f=Fn22917(m,x,t,ai,w,-1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
i= *_i32(a,uint32(l0))
W=int32(*_u8(a,uint32(i)+84))
*_u8(a,uint32(x)+18)=uint8(W)
if f==0{c=w
goto b
}
*_i32(a,uint32(i)+64)=f
Fn22921(m,i,f)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0))
Z=Fn22912(m,Y,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
return Z
d:if h&8!=0{goto i
}
ah= *_i64(a,uint32(l2))
g=base.F64_convert_i64_s(ah)
j:l=l1-1
n=Fn23021(m,l0,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if n!=0{c=n
goto b
}
G= *_i32(a,uint32(l0)+100)
d=G+l*40
H=int32(*_u8(a,uint32(d)+17))
if H&144!=0{goto k
}
J=1
*_u16(a,uint32(d)+16)=uint16(J)
l:if base.F64_ne(g,g)!=0{c=0
goto b
}
K=8
*_u16(a,uint32(d)+16)=uint16(K)
*_f64(a,uint32(d))=g
return 0
c:y= *_i64(a,uint32(l2))
j=l1-1
k=Fn23021(m,l0,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if k!=0{c=k
goto b
}
B= *_i32(a,uint32(l0)+100)
e=B+j*40
C=int32(*_u8(a,uint32(e)+17))
if C&144!=0{goto m
}
E=4
*_u16(a,uint32(e)+16)=uint16(E)
*_i64(a,uint32(e))=y
return 0
a:return 0
m:Fn22916(m,e,y)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
i:ak= *_f64(a,uint32(l2))
g=ak
goto j
k:Fn22918(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto l
g:o= *_i32(a,uint32(l2))
p=l1-1
q=Fn23021(m,l0,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if q!=0{c=q
goto b
}
N= *_i32(a,uint32(l0)+100)
b=N+p*40
O=int32(*_u8(a,uint32(b)+17))
if O&144==0{goto n
}
o:Fn22978(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p:R=1040
*_u16(a,uint32(b)+16)=uint16(R)
S=1
*_u8(a,uint32(b)+18)=uint8(S)
*_i64(a,uint32(b)+8)=0
r=0
if r<o{goto q
}
s=r
r: *_i32(a,uint32(b))=s
return 0
n:P= *_i32(a,uint32(b)+24)
if P==0{goto p
}
goto o
q:s=o
goto r
h:return 0
}
func Fn23060(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,f,j,t,u,v,w,c,g,d,h,k,x,y,z,A int32
var B,C,D,l,n,o,p,i,q,r,E,b,e,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
_,_=R,T
s= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(f)+72)
t=int32(*_u16(a,uint32(l0)+152))
u=t&65343|64
*_u16(a,uint32(l0)+152)=uint16(u)
v= *_i32(a,uint32(l0)+104)
w= *_i32(a,uint32(l0)+108)
c=s
g=v+w*20
b:d=g-36
c:h=d+16
k=int32(*_u8(a,uint32(h)))
if uint32(k)<=66{goto h
}
i:d=d-20
goto c
j:if j!=0{goto k
}
l: *_i32(a,uint32(f)+64)=0
*_i32(a,uint32(l1))=c
return
d:q=d+24
r= *_i32(a,uint32(q))
if 0<=r{c=i
g=h
goto b
}
E= *_i32(a,uint32(j+(r^-1)<<2))
*_i32(a,uint32(q))=E
c=i
g=h
goto b
m:o= *_i32(a,uint32(d))
if c<o{goto n
}
p=c
o:i=p
goto d
p:l= *_i32(a,uint32(d+24))
if c<l{goto q
}
n=c
r:c=n
g=h
goto b
s:C=int32(*_u16(a,uint32(l0)+152))
D=C&65343|128
*_u16(a,uint32(l0)+152)=uint16(D)
d=d-20
goto c
h:switch k{case 0,1:case 2:goto t
case 3,4,5:goto s
case 6:goto m
case 7:goto p
case 8:goto j
default:i=c
goto d
}
e:A=int32(*_u16(a,uint32(l0)+152))
B=A|128
*_u16(a,uint32(l0)+152)=uint16(B)
goto i
t:x= *_i32(a,uint32(d+24))
if x==0{goto e
}
y=int32(*_u16(a,uint32(l0)+152))
z=y&65471
*_u16(a,uint32(l0)+152)=uint16(z)
goto e
q:n=l
goto r
n:p=o
goto o
k:b= *_i32(a,uint32(f)+72)
e= *_i32(a,uint32(l0))
F= *_i32(a,uint32(e)+356)
if uint32(F)<=uint32(b){goto f
}
G= *_i32(a,uint32(e)+348)
if uint32(G)<=uint32(b){goto u
}
I= *_i32(a,uint32(e)+352)
if uint32(b)<uint32(I){goto f
}
J= *_i32(a,uint32(e)+336)
*_i32(a,uint32(b))=J
*_i32(a,uint32(e)+336)=b
a: *_i32(a,uint32(f)+72)=0
goto l
f:K= *_i32(a,uint32(e)+528)
if K!=0{goto v
}
if b==0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[97]))
if N!=0{goto w
}
x:V= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[V].(func(*base.Module,int32))(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto g
}
goto a
u:H= *_i32(a,uint32(e)+344)
*_i32(a,uint32(b))=H
*_i32(a,uint32(e)+344)=b
goto a
v:Fn22852(m,e,b)
a=m.M
L=m.ExcPending
if L==0{goto a
}
g:return
w:O= *(*int32)(unsafe.Add(a,_consts[99]))
P=m.T0[O].(func(*base.Module,int32)int32)(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto g
}
R=28166848
S= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=S-P
T=28166884
U= *(*int32)(unsafe.Add(a,_consts[101]))
*(*int32)(unsafe.Add(a,_consts[101]))=U-1
goto x
}
func Fn23220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var j,e,v,b,w,x,k,l,y,z,n,A,o,B,C,D int32
var p,g,q,E,r,F,h,G,H,I,s,J,K,c,L,i int32
var t,u,N,O,P,Q,d,R,f,S,T,U int32
j=l2
e=l3
v=m.G0
b=v-48
m.G0=b
w= *_i32(a,uint32(l4))
if w!=0{goto a
}
switch l1{case 0:goto d
case 1:g=0
goto e
default:}
k=2
l=l1-k
y= *_i32(a,uint32(l0)+40)
z=base.I32_div_u_s(y,int32(5))
n=1
A=base.I32_rem_u_s(l,z+n)
o=l-A
B= *(*int32)(unsafe.Add(a,_consts[102]))
C= *_i32(a,uint32(l0)+36)
D=base.I32_div_u_s(B,C)
if o+n==D{goto f
}
p=k
g:g=p+o
e:q= *_i32(a,uint32(l0))
E= *_i32(a,uint32(q)+220)
r=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,q,g,b+44,0)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if r!=0{goto h
}
h= *_i32(a,uint32(b)+44)
G= *_i32(a,uint32(h)+8)
H=int32(*_u8(a,uint32(G)))
if H!=0{goto i
}
s=(l1+(g^ -1))*5
if s<0{goto j
}
K= *_i32(a,uint32(h)+4)
c=K+s
L=int32(*_u8(a,uint32(c)))
if L==j{goto k
}
l:u=Fn22952(m,h)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(l4))=u
if u!=0{goto c
}
*_u8(a,uint32(c)+4)=uint8(e)
*_u8(a,uint32(c))=uint8(j)
O=int32(uint32(e)>>8)
*_u8(a,uint32(c)+3)=uint8(O)
P=int32(uint32(e)>>16)
*_u8(a,uint32(c)+2)=uint8(P)
Q=int32(uint32(e)>>24)
*_u8(a,uint32(c)+1)=uint8(Q)
c:d= *_i32(a,uint32(b)+44)
if d==0{goto a
}
R=int32(*_u8(a,uint32(d)+28))
if R&32!=0{goto m
}
Fn22906(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
a:m.G0=b+48
return
d: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=74300
*_i32(a,uint32(b)+32)=8713303
Fn22847(m,11,9158234,b+32)
a=m.M
x=m.ExcPending
if x==0{*_i32(a,uint32(l4))=11
goto a
}
b:return
f:p=3
goto g
h: *_i32(a,uint32(l4))=r
goto a
i: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=74313
*_i32(a,uint32(b)+16)=8713303
Fn22847(m,11,9158234,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
*_i32(a,uint32(l4))=11
goto c
j: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=74318
*_i32(a,uint32(b))=8713303
Fn22847(m,11,9158234,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(l4))=11
goto c
k:i= *_i32(a,uint32(c)+1)
t=8
if int32(uint32((i^base.I32_rotr(i,int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(i,t)==e{goto c
}
goto l
m:f= *_i32(a,uint32(d)+20)
S= *_i32(a,uint32(f)+144)
*_i32(a,uint32(f)+144)=d
*_i32(a,uint32(d)+16)=S
T= *_i32(a,uint32(f)+128)
*_i32(a,uint32(f)+128)=T-1
goto a
}
func Fn23278(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,e,s,t,j,Q,u,c,b,R,S,T,v,U int32
var w,x,y,V,W,z,A,X,B,d,C,D,f,k,l,n int32
var Y,E,F,G,Z,H,aa,ab,g,h,I,o,ac,p,ad,J int32
var ae,af,ag,ah,ai,aj,ak,K,q,al,L,am,an,i int32
var ao,ap,r int64
N=m.G0
O=m.G4
if N-O<65536{goto e
}
P=m.G0
e=P-16
m.G0=e
*_i32(a,uint32(l1)+4)=l0
s= *_i32(a,uint32(l1))
if s<=0{goto c
}
t=s
j=0
f:Q= *_i32(a,uint32(l1)+12)
u=Q+j
c= *_i32(a,uint32(u+48))
if c!=0{goto g
}
h:B=t-1
if B!=0{t=B
j=j+56
goto f
}
d= *_i32(a,uint32(l1))
if d<2{goto c
}
C=2
D=4
f=d
k=d<<1-C
l=d<<(uint(C)%32)-D
n=d<<3-D
i:Y= *_i32(a,uint32(l1))
E=base.I32_div_s(Y,int32(2))
if E<f{goto j
}
Z= *_i32(a,uint32(l1)+8)
H=Z+n
aa= *_i32(a,uint32(H))
ab= *_i32(a,uint32(H-4))
g=aa
h=ab
k:I= *_i32(a,uint32(l1)+12)
o=I+h*56
ac= *_i32(a,uint32(o)+24)
if ac==0{q=g
goto d
}
p=I+g*56
ad= *_i32(a,uint32(p)+24)
if ad==0{goto l
}
J= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(e)+12)=0
ae= *_i32(a,uint32(o)+32)
af= *_i32(a,uint32(o)+20)
ag= *_i32(a,uint32(p)+32)
ah= *_i32(a,uint32(p)+20)
ai= *_i32(a,uint32(J)+40)
aj=m.T0[ai].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,J,e+12,ae,af,ag,ah)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj<=0{goto m
}
K=g
n:q=K
d:al= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(al+l))=q
L=2
if uint32(L)<uint32(f){f=f-1
k=k-L
l=l-4
n=n-8
goto i
}
c:am= *_i32(a,uint32(l0)+16)
an=int32(*_u8(a,uint32(am)+23))
i=an
b:m.G0=e+16
return i
e:base.Wasm_trap_unreachable()
for{}
g:b= *_i32(a,uint32(c))
R= *_i32(a,uint32(b)+12)
S= *_i32(a,uint32(R)+24)
T= *_i32(a,uint32(c)+4)
v=Fn23278(m,b,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if v!=0{i=v
goto b
}
ao=int64(*_i32(a,uint32(c)+16))
w= *_i32(a,uint32(b)+64)
if w!=0{goto o
}
x=b- -64
y=Fn23336(m,S,x)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i64(a,uint32(b)+72)=0
if y!=0{i=y
goto b
}
W= *_i32(a,uint32(x))
z=W
r=0
p: *_i64(a,uint32(c)+8)=r
*_i32(a,uint32(c)+48)=z
*_i64(a,uint32(b)+72)=ao+r
A=Fn23337(m,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if A!=0{i=A
goto b
}
goto h
a:return 0
o:ap= *_i64(a,uint32(b)+72)
z=w
r=ap
goto p
j:F=1
G=k-E<<(uint(F)%32)
g=G+F
h=G
goto k
l:q=h
goto d
m:K=h
goto n
}
func Fn23311(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,r,R,b,s,t,c,S,f,g,h,u,T,U,v,d int32
var i,w,V,W,x,y,j,z,A,B,k,C,X,Y,D,E int32
var F,G,H,I,J,e,Z,aa,l,n,o,K,ab,ac,L,N int32
var p,O,P,Q int32
q=0
r= *_i32(a,uint32(l0)+20)
if q<r{goto e
}
f:Q=0
g:return Q
e:R= *_i32(a,uint32(l0)+16)
b=q
h:s=base.B2i32(uint32(b)<2)
t=R+(b^s)<<4
c= *_i32(a,uint32(t)+12)
if l2==0{goto a
}
S= *_i32(a,uint32(t))
f=S
g=l2
i:h=int32(*_u8(a,uint32(f)))
u=int32(*_u8(a,uint32(g)))
if h==u{goto j
}
T=int32(*_u8(a,uint32(h)+uint32(_consts[103])))
U=int32(*_u8(a,uint32(u)+uint32(_consts[103])))
if T!=U{goto k
}
l:v=1
f=f+v
g=g+v
goto i
b:P=b+1
if P!=r{b=P
goto h
}
goto f
a:x=int32(*_u8(a,uint32(l1)))
if x==0{goto m
}
y=x
j=l1+1
z=0
n:A=(z+y&223)* -1640531535
B=int32(*_u8(a,uint32(j)))
if B!=0{y=B
j=j+1
z=A
goto n
}
k=A
o:C= *_i32(a,uint32(c)+36)
if C!=0{goto p
}
E=c+28
F=c+32
q:G=28167332
H= *_i32(a,uint32(E))
if H==0{p=G
goto c
}
I=F
J=H
r:e= *_i32(a,uint32(I))
Z= *_i32(a,uint32(e)+16)
if k!=Z{goto d
}
aa= *_i32(a,uint32(e)+12)
l=aa
n=l1
s:o=int32(*_u8(a,uint32(l)))
K=int32(*_u8(a,uint32(n)))
if o==K{goto t
}
ab=int32(*_u8(a,uint32(o)+uint32(_consts[103])))
ac=int32(*_u8(a,uint32(K)+uint32(_consts[103])))
if ab!=ac{goto d
}
u:L=1
l=l+L
n=n+L
goto s
k:if s!=b{goto b
}
d=0
v:i=int32(*_u8(a,uint32(d)+uint32(_consts[104])))
w=int32(*_u8(a,uint32(d+l2)))
if i==w{goto w
}
V=int32(*_u8(a,uint32(i)+uint32(_consts[103])))
W=int32(*_u8(a,uint32(w)+uint32(_consts[103])))
if V!=W{goto b
}
x:d=d+1
goto v
j:if h!=0{goto l
}
goto a
w:if i!=0{goto x
}
goto a
m:k=0
goto o
p:X= *_i32(a,uint32(c)+24)
Y=base.I32_rem_u_s(k,X)
D=C+Y<<3
E=D
F=D+4
goto q
c:O= *_i32(a,uint32(p)+8)
if O!=0{Q=O
goto g
}
goto b
y:p=G
goto c
d:N=J-1
if N!=0{I=e
J=N
goto r
}
goto y
t:if o!=0{goto u
}
p=e
goto c
}
func Fn23476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var d,e,i,s,t,u,v,j,w,x,y,c,z,A,B,C int32
var D,f,E,F,G,g,H,I,J,K,h,b,k,l,L,N int32
var n,O,P,Q,R,S,T,U,V,W int32
var o,p,q,r int64
_=F
d=l2
e=l4
if base.B2i32(d==86)&base.B2i32(e==89)!=0{goto d
}
if d!=87{goto g
}
switch e-86{case 0,3:goto d
default:}
g:i= *_i32(a,uint32(l0))
if i!=0{goto h
}
u= *(*int32)(unsafe.Add(a,_consts[97]))
if u!=0{goto i
}
I= *(*int32)(unsafe.Add(a,_consts[105]))
J=m.T0[I].(func(*base.Module,int32)int32)(m,100)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=J
j:if h==0{goto b
}
b=h
e:k=0
base.MemoryFill(m,b,k,int32(100))
*_u8(a,uint32(b)+18)=uint8(e)
*_u8(a,uint32(b)+17)=uint8(d)
if l1!=0{goto k
}
l=90
l: *_u8(a,uint32(b)+16)=uint8(l)
if l6==0{goto m
}
n=l6
n: *_u8(a,uint32(b)+19)=uint8(base.B2i32(l1==k))
*_u8(a,uint32(b)+20)=uint8(n)
O=Fn23637(m,l0,l5)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+28)=O
Q=Fn23637(m,l0,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+24)=Q
return b
b:if l5!=0{goto o
}
p:if l3!=0{goto q
}
f:return 0
d:Fn22913(m,l0,8736314,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
h:s=Fn22872(m,i,100)
a=m.M
t=m.ExcPending
if t==0{h=s
goto j
}
a:return 0
i:v= *(*int32)(unsafe.Add(a,_consts[106]))
j=m.T0[v].(func(*base.Module,int32)int32)(m,100)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[107]))
if uint32(x)<=99{goto r
}
s:o= *(*int64)(unsafe.Add(a,_consts[108]))
if o<=0{goto c
}
p=base.I64_extend_i32_s(j)
q=int64(*(*uint32)(unsafe.Add(a,_consts[100])))
if o-p<=q{goto t
}
*(*int32)(unsafe.Add(a,_consts[109]))=0
c:y= *(*int32)(unsafe.Add(a,_consts[105]))
c=m.T0[y].(func(*base.Module,int32)int32)(m,j)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if c==0{goto b
}
A= *(*int32)(unsafe.Add(a,_consts[99]))
B=m.T0[A].(func(*base.Module,int32)int32)(m,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[100]))
f=B+D
*(*int32)(unsafe.Add(a,_consts[100]))=f
E= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(E)<uint32(f){goto u
}
v:F=28166884
G= *(*int32)(unsafe.Add(a,_consts[101]))
g=G+1
*(*int32)(unsafe.Add(a,_consts[101]))=g
H= *(*int32)(unsafe.Add(a,_consts[111]))
if uint32(g)<=uint32(H){b=c
goto e
}
*(*int32)(unsafe.Add(a,_consts[111]))=g
b=c
goto e
r: *(*int32)(unsafe.Add(a,_consts[107]))=100
goto s
t: *(*int32)(unsafe.Add(a,_consts[109]))=1
r= *(*int64)(unsafe.Add(a,_consts[112]))
if r==0{goto c
}
if q<r-p{goto c
}
goto b
u: *(*int32)(unsafe.Add(a,_consts[110]))=f
goto v
k:l=l1
goto l
m:L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+80)
n=N<<30>>31&67
goto n
o:T= *_i32(a,uint32(l0))
Fn22853(m,T,l5)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto p
q:V= *_i32(a,uint32(l0))
Fn22853(m,V,l3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
goto f
}
func Fn23613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var y,c,b,n,o,p,i,q,h,z,r,A,B,C,d,e int32
var j,D,E,F,G,s,H,t,u,v,k,I,J,K,L,f int32
var w,l,N,O,P,Q,g,x int32
_,_=J,O
y=m.G0
c=y-16
m.G0=c
*_i32(a,uint32(c)+12)=l3
b=0
b:n=int32(*_u8(a,uint32(l2+b)))
switch n-105{case 0:goto e
case 1,2,3,4,5,6,7,8,9:goto a
case 10:goto f
default:}
if n!=0{goto a
}
l= *_i32(a,uint32(l0)+108)
N= *_i32(a,uint32(l0)+112)
if N<=l{goto g
}
*_i32(a,uint32(l0)+108)=l+1
Q= *_i32(a,uint32(l0)+104)
g=Q+l*20
x=0
*_i32(a,uint32(g)+16)=x
*_i32(a,uint32(g)+12)=x
*_i32(a,uint32(g)+8)=b
*_i32(a,uint32(g)+4)=l1
*_i32(a,uint32(g))=86
a:m.G0=c+16
return
d:b=b+1
goto b
e:t= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=t+4
u=l1+b
v= *_i32(a,uint32(t))
k= *_i32(a,uint32(l0)+108)
I= *_i32(a,uint32(l0)+112)
if I<=k{goto h
}
*_i32(a,uint32(l0)+108)=k+1
L= *_i32(a,uint32(l0)+104)
f=L+k*20
w=0
*_i32(a,uint32(f)+16)=w
*_i32(a,uint32(f)+12)=w
*_i32(a,uint32(f)+8)=u
*_i32(a,uint32(f)+4)=v
*_i32(a,uint32(f))=73
goto d
f:o= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=o+4
p= *_i32(a,uint32(o))
if p!=0{goto i
}
i=77
j:q=l1+b
h= *_i32(a,uint32(l0)+108)
z= *_i32(a,uint32(l0)+112)
if z<=h{goto k
}
*_i32(a,uint32(l0)+108)=h+1
C= *_i32(a,uint32(l0)+104)
d=C+h*20
e=0
*_i32(a,uint32(d)+16)=e
*_i32(a,uint32(d)+12)=e
*_i32(a,uint32(d)+8)=q
*_i32(a,uint32(d)+4)=e
*_u16(a,uint32(d)+2)=uint16(e)
*_u8(a,uint32(d))=uint8(i)
*_u8(a,uint32(d)+1)=uint8(e)
j=h
l:D= *_i32(a,uint32(l0))
E=int32(*_u8(a,uint32(D)+87))
if E!=0{goto d
}
F= *_i32(a,uint32(l0)+104)
if j<0{goto m
}
s=j
n:Fn23046(m,l0,F+s*20,p,0)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
b=b+1
goto b
i:i=118
goto j
k:r=0
A=Fn23055(m,l0,i,r,q,r)
a=m.M
B=m.ExcPending
if B==0{j=A
goto l
}
c:return
m:G= *_i32(a,uint32(l0)+108)
s=G-1
goto n
h:J=Fn23055(m,l0,73,v,u,0)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
b=b+1
goto b
g:O=Fn23055(m,l0,86,l1,b,0)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
goto a
goto a
}
func Fn23629(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,u,k,b,l,n,o,p,q,r,s,f,g,v,c,d int32
var w,x,t,h,j,y,z,A,B,C,D,i int32
e=0
u=m.G0
k=u-16
m.G0=k
b= *_i32(a,uint32(l1))
if b!=0{goto e
}
f:t= *_i32(a,uint32(l1)+28)
if t&32768!=0{goto d
}
h=0
if t&4096==h{i=h
goto c
}
j= *_i32(a,uint32(l0))
y=int32(*_u8(a,uint32(j)+35))
if y&16==0{i=h
goto c
}
z= *_i32(a,uint32(j)+404)
if z!=0{i=h
goto c
}
A= *_i32(a,uint32(j)+200)
if A!=0{i=h
goto c
}
B= *_i32(a,uint32(j)+384)
if B<=0{goto d
}
C= *_i32(a,uint32(j)+408)
if C==0{i=h
goto c
}
d: *_i32(a,uint32(k))=b
Fn22913(m,l0,9052722,k)
a=m.M
D=m.ExcPending
if D!=0{goto g
}
i=1
c:m.G0=k+16
return i
e:l=int32(*_u8(a,uint32(b)))
if l==0{goto h
}
if l&223!=83{goto i
}
n=int32(*_u8(a,uint32(b)+1))
if n==0{goto j
}
if n&223!=81{goto k
}
o=int32(*_u8(a,uint32(b)+2))
if o==0{goto l
}
if o&223!=76{goto m
}
p=int32(*_u8(a,uint32(b)+3))
if p==0{goto n
}
if p&223!=73{goto o
}
q=int32(*_u8(a,uint32(b)+4))
if q==0{goto p
}
if q&223!=84{goto q
}
r=int32(*_u8(a,uint32(b)+5))
if r==0{goto r
}
if r&223!=69{goto s
}
s=int32(*_u8(a,uint32(b)+6))
if s==0{goto t
}
if s==95{goto d
}
f=s+24560192
g=9155380
b:v=int32(*_u8(a,uint32(f)))
c=g
d=v
a:w=int32(*_u8(a,uint32(c)))
x=int32(*_u8(a,uint32(w)+uint32(_consts[103])))
if d==x{goto d
}
goto f
h:c=9155374
d=e
goto a
i:f=l+24560192
g=9155374
goto b
j:c=9155375
d=e
goto a
k:f=n+24560192
g=9155375
goto b
l:c=9155376
d=e
goto a
m:f=o+24560192
g=9155376
goto b
n:c=9155377
d=e
goto a
o:f=p+24560192
g=9155377
goto b
p:c=9155378
d=e
goto a
q:f=q+24560192
g=9155378
goto b
r:c=9155379
d=e
goto a
s:f=r+24560192
g=9155379
goto b
t:c=9155380
d=e
goto a
g:return 0
}
func Fn23935(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,q,r,s,e,f,t,u,v,w,b,x,y,z,A,g int32
var B,C,D,E,c,F,G,H,I,J,K,L,N,O,P,Q int32
var h,i,R,j,S,T,U,V,k,W,X,d,Y,Z,aa,ab int32
var ac,l,ad,ae,n,o,af,ag int64
_,_=J,L
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(s)+8)
f= *_i32(a,uint32(l0)+8)
t=int32(*_i16(a,uint32(f)+16))
if 0<=t{goto e
}
w= *_i32(a,uint32(f)+8)
b=w
f:if b!=0{goto g
}
if e&16!=0{goto h
}
Fn22991(m,l0,9161161,2,1,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c:d= *_i32(a,uint32(l0))
Y=74
*_u8(a,uint32(d)+19)=uint8(Y)
Z=int32(*_u16(a,uint32(d)+16))
aa=Z|2048
*_u16(a,uint32(d)+16)=uint16(aa)
b:ab=m.G0
m.G0=ab+32
return
d:base.Wasm_trap_unreachable()
for{}
e:u=Fn23012(m,l0,0)
a=m.M
v=m.ExcPending
if v==0{b=u
goto f
}
a:return
g: *_i32(a,uint32(b))=l0
ac= *_i64(a,uint32(b)+8)
l= *_i64(a,uint32(b)+16)
if uint64(ac)<=uint64(l+2){goto i
}
y= *_i32(a,uint32(b)+4)
z=93
*_u16(a,uint32(y+base.I32_wrap_i64(l)))=uint16(z)
ad= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=ad+2
j:A=int32(*_u8(a,uint32(b)+25))
if A!=0{goto k
}
ae= *_i64(a,uint32(b)+16)
n=ae-1
*_i64(a,uint32(b)+16)=n
if e&16!=0{goto l
}
h=base.I32_wrap_i64(n)
i= *_i32(a,uint32(b)+4)
if l1!=0{goto m
}
Fn22991(m,l0,i,h,1,-1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(b)+25))
if V!=0{goto c
}
ag= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=ag-1
goto c
i:Fn23379(m,b,9165802,2)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto j
k:g=0
Fn23403(m,b,g,g)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
l:Fn23408(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if l1!=0{goto n
}
Q=int32(*_u8(a,uint32(b)+25))
if Q!=0{goto b
}
af= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=af-1
goto b
n:D=int32(*_u8(a,uint32(b)+24))
if D!=0{goto b
}
E= *_i32(a,uint32(b)+4)
c=E-8
o= *_i64(a,uint32(c))
if 2<=uint64(o){goto o
}
F= *(*int32)(unsafe.Add(a,_consts[97]))
if F!=0{goto p
}
q:O= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[O].(func(*base.Module,int32))(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
o: *_i64(a,uint32(c))=o-1
goto b
p:G= *(*int32)(unsafe.Add(a,_consts[99]))
H=m.T0[G].(func(*base.Module,int32)int32)(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=28166848
K= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=K-H
L=28166884
N= *(*int32)(unsafe.Add(a,_consts[101]))
*(*int32)(unsafe.Add(a,_consts[101]))=N-1
goto q
m:R=int32(*_u8(a,uint32(b)+24))
if R!=0{goto r
}
j=15566
s:Fn22991(m,l0,i,h,1,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=1
*_u8(a,uint32(b)+24)=uint8(T)
goto c
r:j= -1
goto s
h:k=0
Fn22991(m,l0,24584287,1,k,k)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto c
goto c
}
func Fn24137(m*base.Module,l0 int32,l1 int64,l2 int64){a:=m.M
var t,e,u,c,l,v,d,w,x,y,z,n,o,A,p,B int32
var C,D,E,F,G,H,I,J,K,L,N,i,O,P,f,Q int32
var R,S,q,T,U,g,V,W,X,Y,Z,aa,b,j,ab,r int32
var ac,k,ad,ae,af,ag,ah,h int32
var ai,aj,s int64
_,_,_=F,H,Z
t=m.G0
e=t-16
m.G0=e
u= *_i32(a,uint32(l0)+44)
if u!=0{goto b
}
c=l0+60
l= *_i32(a,uint32(l0)+60)
if l==0{goto g
}
i=l
h:O=Fn23021(m,i,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto d
}
f= *_i32(a,uint32(i)+100)
Q=int32(*_u8(a,uint32(f)+17))
if Q&144!=0{goto i
}
S=4
*_u16(a,uint32(f)+16)=uint16(S)
*_i64(a,uint32(f))=l1
d:q= *_i32(a,uint32(c))
T=Fn23021(m,q,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto e
}
g= *_i32(a,uint32(q)+100)
V=int32(*_u8(a,uint32(g)+57))
if V&144!=0{goto j
}
X=4
*_u16(a,uint32(g)+56)=uint16(X)
*_i64(a,uint32(g)+40)=l2
e:Y= *_i32(a,uint32(c))
Z=Fn22901(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
b= *_i32(a,uint32(c))
if b==0{goto k
}
j= *_i32(a,uint32(b))
aj= *_i64(a,uint32(b)+136)
if 0<aj{goto l
}
m:r=Fn22911(m,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
k=0
*_i32(a,uint32(b)+36)=k
ad=1
*_u8(a,uint32(b)+151)=uint8(ad)
s=0
*_i64(a,uint32(b)+40)=s
ae=65282
*_u16(a,uint32(b)+148)=uint16(ae)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=s
*_i32(a,uint32(b)+48)=k
if r==k{goto n
}
f:ag=Fn22912(m,j,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
h=ag
c: *_i32(a,uint32(l0)+44)=h
b:m.G0=e+16
return
g:v= *_i32(a,uint32(l0))
ai= *_i64(a,uint32(v)+8)
*_i64(a,uint32(e))=ai
d=Fn22877(m,9335406,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(l0)+44)
if x==0{goto o
}
if d==0{goto b
}
p:B= *(*int32)(unsafe.Add(a,_consts[97]))
if B!=0{goto q
}
r:J= *(*int32)(unsafe.Add(a,_consts[98]))
m.T0[J].(func(*base.Module,int32))(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+44)
if L!=0{goto b
}
N= *_i32(a,uint32(c))
i=N
goto h
a:return
o:if d==0{goto s
}
y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y))
n=0
o=Fn22900(m,z,d,-1,133,n,c,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if o==1{goto t
}
p=o
u: *_i32(a,uint32(l0)+44)=p
goto p
s:h=7
goto c
t:p=11
goto u
q:C= *(*int32)(unsafe.Add(a,_consts[99]))
D=m.T0[C].(func(*base.Module,int32)int32)(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=28166848
G= *(*int32)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=G-D
H=28166884
I= *(*int32)(unsafe.Add(a,_consts[101]))
*(*int32)(unsafe.Add(a,_consts[101]))=I-1
goto r
i:Fn22916(m,f,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
j:Fn22916(m,g+40,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto e
k:h=0
goto c
l:Fn22910(m,j,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto m
n:af=int32(*_u8(a,uint32(j)+87))
if af==0{h=0
goto c
}
goto f
goto f
}
func Fn24380(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Y,Z,aa,b,ab,ac,e,w,ad,ae,x,af,ag,ah,y,f int32
var ai,z,A,B,C,D,aj,g,ak,al,am,an,E,ao,j,F int32
var G,H,ap,I,J,K,aq,ar,o,L,N,as,p,q,O,at int32
var P,r,h,au,Q,s,av,R,aw,S,T,U,ax,ay,V,az int32
var aA,t,c,u,aB,aC,v,aD,aE,W,d,k,aF,aG,X,aH int32
var aI,aJ,aK,aL,l,i,aM,aN,n int32
Y=m.G0
Z=m.G4
if Y-Z<65536{goto h
}
aa=m.G0
b=aa-128
m.G0=b
ab=int32(*_u8(a,uint32(l0)+17))
if ab&1!=0{goto i
}
e= *_i32(a,uint32(l0)+8)
w= *_i32(a,uint32(l0)+4)
ad= *_i32(a,uint32(w))
ae= *_i32(a,uint32(ad)+16)
x=m.T0[ae].(func(*base.Module,int32,int32,int32)int32)(m,w,l1,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if x!=0{n=x
goto c
}
ag=int32(*_u8(a,uint32(l2)))
if ag!=1{n=0
goto c
}
ah= *_i32(a,uint32(e))
switch ah{case 0:goto j
case 1:goto f
default:}
k:Fn25153(m,e+4)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
l:aL= *_i32(a,uint32(e))
l=0
i=base.B2i32(aL==2)
d: *_u8(a,uint32(l2))=uint8(i)
aM=int32(*_u8(a,uint32(l0)+17))
aN=aM&254|i
*_u8(a,uint32(l0)+17)=uint8(aN)
n=l
c:m.G0=b+128
return n
h:base.Wasm_trap_unreachable()
for{}
i:ac=1
*_u8(a,uint32(l2))=uint8(ac)
n=0
goto c
a:return 0
m:l=v
i=0
goto d
f:c=e+4
u= *_i32(a,uint32(c)+4)
if u!=0{goto n
}
o: *_i32(a,uint32(e))=2
goto k
j:y= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+12)
ai=int32(*_i8(a,uint32(l0)+16))
z= *_i32(a,uint32(f)+168)
if z!=0{g=z
goto b
}
A= *_i32(a,uint32(f)+180)
if A!=0{g=A
goto b
}
if ai==1{goto p
}
C= *_i32(a,uint32(f)+16)
if C!=0{g=C
goto b
}
D=12
q:aj= *_i32(a,uint32(D+f))
g=aj
b:ak=int32(*_u8(a,uint32(g)+22))
if ak&1!=0{goto r
}
an= *_i32(a,uint32(l0)+4)
E=Fn24322(m,an,l1,b+27,b+28)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if E!=0{l=E
i=0
goto d
}
j=l1+804
F=70
G=0
H= *_i32(a,uint32(j))
ap=int32(*_u8(a,uint32(j)+62))
I=int32(*_u8(a,uint32(ap)+uint32(_consts[113])))
J=I&F
K= *_i32(a,uint32(H+J<<2))
if K==G{goto s
}
aq= *_i32(a,uint32(j)+4)
ar= *_i32(a,uint32(j)+8)
o=J
L=K
N=G
t:as=int32(*_u8(a,uint32(o+aq)))
if as==F{r=L
goto g
}
p=0
q=(o+1)&I
O= *_i32(a,uint32(H+q<<2))
if O==p{r=p
goto g
}
at=int32(*_u8(a,uint32(q+ar)))
P=N+1
if uint32(P&255)<=uint32(at){o=q
L=O
N=P
goto t
}
r=p
g:h=r
u:if h!=0{goto v
}
aw=int32(*_u8(a,uint32(b)+27))
S=b+74
T=aw
U=b+28
w:ax=int32(*_u16(a,uint32(b)+120))
*_i32(a,uint32(b+16))=ax
*_i32(a,uint32(b)+4)=S
*_i32(a,uint32(b)+8)=U
ay=int32(*_u16(a,uint32(b)+122))
*_i32(a,uint32(b)+12)=ay
if T&1!=0{goto x
}
V=9389653
y: *_i32(a,uint32(b))=V
az=Fn25396(m,y+4,9835395,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
t=az
z:if t!=0{l=t
i=0
goto d
}
*_i32(a,uint32(e))=1
goto f
p:B= *_i32(a,uint32(f)+24)
if B!=0{g=B
goto b
}
D=20
goto q
r:al=Fn25394(m,y+4,9835803,15)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
t=al
goto z
s:h=0
goto u
v:au=m.G0
Q=16
s=au-Q
m.G0=s
av=Fn25401(m,1,h,s+12)
a=m.M
m.G0=s+Q
R=base.B2i32(0<av)^1
*_u8(a,uint32(b)+27)=uint8(R)
S=h
T=R
U=h
goto w
x:V=9374847
goto y
n:aB= *_i32(a,uint32(l0)+4)
aC= *_i32(a,uint32(c))
v=Fn24312(m,aB,l1,aC,u,b+28)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if v!=81{goto A
}
*_i32(a,uint32(b)+28)=0
W=0
B:d=u-W
k= *_i32(a,uint32(c)+4)
if uint32(k)<uint32(d){goto e
}
if d==k{goto e
}
if d==0{goto C
}
if d!=0{goto D
}
E: *_i32(a,uint32(c)+4)=d
aH= *_i32(a,uint32(c))
aI=0
*_u8(a,uint32(aH+d))=uint8(aI)
e:aJ= *_i32(a,uint32(c)+4)
if aJ!=0{goto l
}
goto o
A:if v!=0{goto m
}
aE= *_i32(a,uint32(b)+28)
W=aE
goto B
C:if k!=0{goto F
}
G: *_i32(a,uint32(c)+4)=0
goto e
F:aF= *_i32(a,uint32(c))
aG=0
*_u8(a,uint32(aF))=uint8(aG)
goto G
D:X= *_i32(a,uint32(c))
base.MemoryCopy(m,X,X+(k-d),d)
goto E
}
func Fn24742(m*base.Module,l0 int32)int32{a:=m.M
var g,B,d,C,D,E,r,c,e,i,F,s,G,H,I,J int32
var j,K,t,L,N,O,P,k,Q,u,R,S,T,U,b,l int32
var o,v,h,p,V,w,x,y,z,W,X,Y,Z,A,q,n int32
var aa,ab,ac,ad,ae,f int32
var af,ag,ah int64
g=0
B=m.G0
d=B-48
m.G0=d
*_i64(a,uint32(d)+40)=0
C= *_i32(a,uint32(l0)+456)
if C==g{f=g
goto b
}
D=int32(*_u8(a,uint32(l0)+488))
if D&16!=0{f=g
goto b
}
Fn24746(m,l0,d+40,d+36)
a=m.M
E=m.ExcPending
if E!=0{goto c
}
r= *_i32(a,uint32(l0)+464)
c= *_i32(a,uint32(d)+36)
if c<0{goto f
}
if r<0{goto g
}
af= *_i64(a,uint32(l0)+440)
ag= *_i64(a,uint32(d)+40)
if af==ag{f=g
goto b
}
k= *_i32(a,uint32(l0)+144)
if k==0{b=c
goto a
}
Q=int32(*_u8(a,uint32(k)+1075))
if Q&64==0{b=c
goto a
}
u= *_i32(a,uint32(k)+2064)
if u!=0{goto h
}
T= *(*int32)(unsafe.Add(a,_consts[114]))
if T<=0{b=c
goto a
}
i: *_i32(a,uint32(d)+16)=c
Fn24494(m,k,8530632,d+16)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
b=c
a: *_i32(a,uint32(l0)+464)=b
ah= *_i64(a,uint32(d)+40)
*_i64(a,uint32(l0)+440)=ah
l=0
o=d+28
v=16409
*_u16(a,uint32(o)+4)=uint16(l)
if l0==l{goto d
}
if l0==0{goto d
}
h=int32(*_u16(a,uint32(l0)+84))
if h==0{goto j
}
p=h<<1
k:V=int32(*_u16(a,uint32(p+(l0+84))))
if v==V{goto d
}
w=p-2
if w!=0{p=w
goto k
}
if 14<uint32(h){goto d
}
x=h
l:y=1
*_u16(a,uint32(l0+x<<(uint(y)%32))+86)=uint16(v)
*_i32(a,uint32(o))=l0
z=h+y
*_u16(a,uint32(l0)+84)=uint16(z)
*_u16(a,uint32(o)+4)=uint16(z)
d:W= *_i32(a,uint32(l0)+460)
X= *_i32(a,uint32(l0)+456)
Y=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,l0,b,W)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
A=d+28
q=int32(*_u16(a,uint32(A)+4))
if q==0{goto e
}
n= *_i32(a,uint32(A))
if n==0{goto e
}
aa= *_i32(a,uint32(n))
if aa!=764702{goto e
}
ab=int32(*_u16(a,uint32(n)+84))
if uint32(ab)<uint32(q){goto e
}
ac=q-1
*_u16(a,uint32(n)+84)=uint16(ac)
e:if Y!= -1{f=l
goto b
}
ad=int32(*_u16(a,uint32(l0)+488))
ae=ad|16
*_u16(a,uint32(l0)+488)=uint16(ae)
f=11
b:m.G0=d+48
return f
c:return 0
f:if r<0{f=g
goto b
}
e= -1
i= *_i32(a,uint32(l0)+144)
if i==0{b=e
goto a
}
F=int32(*_u8(a,uint32(i)+1075))
if F&64==0{b=e
goto a
}
s= *_i32(a,uint32(i)+2064)
if s!=0{goto m
}
I= *(*int32)(unsafe.Add(a,_consts[114]))
if I<=0{b=e
goto a
}
n:Fn24494(m,i,8684077,0)
a=m.M
J=m.ExcPending
if J!=0{goto c
}
b=e
goto a
m:G= *_i32(a,uint32(s)+4)
if G<=0{b=e
goto a
}
H= *(*int32)(unsafe.Add(a,_consts[114]))
if 0<H{goto n
}
b=e
goto a
g:j= *_i32(a,uint32(l0)+144)
if j==0{b=c
goto a
}
K=int32(*_u8(a,uint32(j)+1075))
if K&64==0{b=c
goto a
}
t= *_i32(a,uint32(j)+2064)
if t!=0{goto o
}
O= *(*int32)(unsafe.Add(a,_consts[114]))
if O<=0{b=c
goto a
}
p: *_i32(a,uint32(d))=c
Fn24494(m,j,8913033,d)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
b=c
goto a
o:L= *_i32(a,uint32(t)+4)
if L<=0{b=c
goto a
}
N= *(*int32)(unsafe.Add(a,_consts[114]))
if 0<N{goto p
}
b=c
goto a
h:R= *_i32(a,uint32(u)+4)
if R<=0{b=c
goto a
}
S= *(*int32)(unsafe.Add(a,_consts[114]))
if 0<S{goto i
}
b=c
goto a
j:x=l
goto l
}
func Fn24764(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32){a:=m.M
var i,aJ,h,K,aj,L,N,ak,A,al,am,an,O,ao,aK,aL int32
var P,ap,aM,aN,aO,aP,Q,aQ,v,aq,R,w,B,x,ar,aR int32
var aS,as,aT,aU,aV,at,S,aW,aX,au,aY,av,aZ,aw,k,a0 int32
var l,a1,T,e,U,n,a2,a3,C,a4,o,a5,a6,D,a7,b int32
var a8,a9,ba,bb,V,W,bc,X,Y,bd,be,y,f,Z,aa,p int32
var bf,bg,E,bh,q,bi,bj,F,bk,r,bl,bm,bn,bo,ab,bp int32
var G,bq,br,ax,bs,ay,bt,z,d,bu,bv,bw,ac,g,ad,s int32
var bx,by,H,bz,t,bA,bB,I,bC,c,bD,bE,bF,bG,ae,az int32
var bH,bI,J int32
var aA,aB,af,aC,aD,bJ,aE,bK,ag,bL,bM,bN,bO,ah,bP,bQ int64
var ai,j,aF,bR,bS,bT,bU,aG,bV,bW,u,aH,bX,bY,aI int64
_=aM
i=l1
aJ=m.G0
h=aJ-32
m.G0=h
K= *_i32(a,uint32(l0)+20)
if K==0{goto m
}
aj=int32(*_u8(a,uint32(l0)+1908))
aA= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(h)+24)=aA
aB=2147483647
if aB<=l2{goto s
}
af=l2
t:aC=1000
aD=base.I64_div_s(af,aC)
bJ= *_i64(a,uint32(l3))
aE=aD+bJ
*_i64(a,uint32(h)+16)=aE
L=base.I32_wrap_i64(aA)+base.I32_wrap_i64(af-aD*aC)*1000
*_i32(a,uint32(h)+24)=L
if 1000000<=L{goto u
}
v:N=l0+1908
if 11<uint32(i){goto a
}
if 11<uint32(i){goto b
}
ak=l0+1908
A=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(A){goto n
}
al=l0+1896
if i!=A{goto w
}
ao=ak
x:aK=int32(*_u8(a,uint32(i+al)))
*_u8(a,uint32(ao))=uint8(aK)
n:aL=Fn25100(m,l0)
a=m.M
if aL==0{goto b
}
P= *_i32(a,uint32(l0)+20)
if P==0{goto b
}
ap=int32(*_u8(a,uint32(ak)))
if base.B2i32(uint32(ap)<=11)&base.B2i32(ap==A)==0{goto y
}
z:aO=Fn25100(m,l0)
a=m.M
if aO!=0{goto b
}
aP=int32(*_u8(a,uint32(l0)+1908))
bK= *_i64(a,uint32(l0+aP<<3)+1800)
Fn25103(m,P+208,l0,bK)
a=m.M
b:Q=l0+1800
aQ= *_i32(a,uint32(l0)+20)
ag=Fn25427(m,h+16,aQ+216)
a=m.M
*_i64(a,uint32(Q+i<<3))=ag
v=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(v){goto A
}
bL= *_i64(a,uint32(Q+v<<3))
if ag<bL{goto B
}
aq=v
C:R=aq+(l0+1896)
w=int32(*_u8(a,uint32(R)))
if 12<=uint32(w){B=w
x=R
goto d
}
bM= *_i64(a,uint32(Q+w<<3))
if bM<=ag{aq=w
goto C
}
B=w
x=R
d:ar=l0+i
*_u8(a,uint32(ar)+1896)=uint8(B)
aR=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(ar)+1896)=uint8(aR)
*_u8(a,uint32(x))=uint8(i)
aS=int32(*_u8(a,uint32(l0)+1075))
if aS&64==0{goto a
}
as= *_i32(a,uint32(l0)+2064)
if as!=0{goto D
}
aV= *(*int32)(unsafe.Add(a,_consts[115]))
if aV<=0{goto a
}
E:at=h+16
S=l0+1096
Fn25425(m,S)
a=m.M
bN= *_i64(a,uint32(at))
bO= *_i64(a,uint32(S))
ah=bN-bO
if 9223372036853<ah{goto F
}
if ah< -9223372036853{goto G
}
bP=int64(*_i32(a,uint32(at)+8))
bQ=int64(*_i32(a,uint32(S)+8))
ai=bP+ah*1000000-bQ
o: *_i64(a,uint32(h))=ai
Fn24492(m,l0,i,8531164,h)
a=m.M
aW=m.ExcPending
if aW!=0{goto H
}
a:if l0!=0{goto I
}
au=0
J:if au&1!=0{goto K
}
L:ax=K+208
bs=int32(*_u8(a,uint32(l0)+1908))
u= *_i64(a,uint32(l0+bs<<3)+1800)
ay= *_i32(a,uint32(ax))
bt=m.G0
z=bt-32
d=l0+1768
bu= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d)+24)=bu
*_i64(a,uint32(d)+16)=u
*_i32(a,uint32(d)+8)=0
bv=int32(*_u8(a,uint32(d)+28))
bw=bv|1
*_u8(a,uint32(d)+28)=uint8(bw)
if ay!=0{goto M
}
*_i64(a,uint32(d))=0
J=d
e: *_i32(a,uint32(ax))=J
m:m.G0=h+32
return
s:af=aB
goto t
u: *_i32(a,uint32(h)+24)=L-1000000
*_i64(a,uint32(h)+16)=aE+1
goto v
w:am=A
N:an=am+al
O=int32(*_u8(a,uint32(an)))
if 12<=uint32(O){goto n
}
if i!=O{am=O
goto N
}
ao=an
goto x
y:aM=Fn25104(m,P+208,l0)
a=m.M
aN=int32(*_u8(a,uint32(l0)+1908))
if 11<uint32(aN){goto b
}
goto z
A:B=v
x=N
goto d
B:B=v
x=N
goto d
D:aT= *_i32(a,uint32(as)+4)
if aT<=0{goto a
}
aU= *(*int32)(unsafe.Add(a,_consts[115]))
if 0<aU{goto E
}
goto a
F:ai=9223372036854775807
goto o
G:ai=int64(-9223372036854775807-1)
goto o
H:return
I:aX=int32(*_u8(a,uint32(l0)+1796))
au=aX
goto J
K:if i!=aj{goto O
}
P:av=K+208
aZ=int32(*_u8(a,uint32(l0)+1796))
if aZ&1!=0{goto Q
}
R:goto L
O:aY=int32(*_u8(a,uint32(N)))
if aj==aY{goto m
}
goto P
Q:aw= *_i32(a,uint32(av))
k=l0+1768
a0=m.G0
l=a0-32
m.G0=l
if aw==0{goto c
}
a1=int32(*_u8(a,uint32(k)+28))
if a1&1==0{goto c
}
j= *_i64(a,uint32(k)+16)
*_i64(a,uint32(l))=0
T=l
e=aw
U=l
p:aF= *_i64(a,uint32(e)+16)
if j<aF{goto S
}
if j<=aF{goto f
}
o= *_i32(a,uint32(e)+4)
if o==0{goto f
}
bS= *_i64(a,uint32(o)+16)
if j<=bS{goto T
}
a5= *_i32(a,uint32(o))
*_i32(a,uint32(e)+4)=a5
*_i32(a,uint32(o))=e
a6= *_i32(a,uint32(o)+4)
if a6==0{b=o
goto g
}
D=o
U: *_i32(a,uint32(T)+4)=D
a7= *_i32(a,uint32(D+4))
T=D
e=a7
goto p
c:m.G0=l+32
goto R
g:a8= *_i32(a,uint32(b))
*_i32(a,uint32(T)+4)=a8
a9= *_i32(a,uint32(b)+4)
*_i32(a,uint32(U))=a9
ba= *_i32(a,uint32(l)+4)
*_i32(a,uint32(b))=ba
bb= *_i32(a,uint32(l))
*_i32(a,uint32(b)+4)=bb
bT= *_i64(a,uint32(b)+16)
if bT!=j{goto c
}
if b!=k{goto V
}
X= *_i32(a,uint32(b)+8)
if X!=0{goto W
}
Y= *_i32(a,uint32(b))
if Y==0{goto X
}
if Y!=0{goto Y
}
ab=0
Z:bp= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ab)+4)=bp
G=ab
h:bq=int32(*_u8(a,uint32(k)+28))
br=bq&254
*_u8(a,uint32(k)+28)=uint8(br)
*_i32(a,uint32(av))=G
goto c
aa:b=e
goto g
f:goto aa
S:n= *_i32(a,uint32(e))
if n==0{goto f
}
bR= *_i64(a,uint32(n)+16)
if bR<=j{goto ab
}
a2= *_i32(a,uint32(n)+4)
*_i32(a,uint32(e))=a2
*_i32(a,uint32(n)+4)=e
a3= *_i32(a,uint32(n))
if a3==0{b=n
goto g
}
C=n
ac: *_i32(a,uint32(U))=C
a4= *_i32(a,uint32(C))
e=a4
U=C
goto p
ab:C=e
goto ac
T:D=e
goto U
V:V=b
ad:W= *_i32(a,uint32(V)+8)
if W==0{goto c
}
if W!=k{V=W
goto ad
}
bc= *_i32(a,uint32(k)+8)
*_i32(a,uint32(V)+8)=bc
*_i32(a,uint32(k)+8)=0
G=b
goto h
W: *_i32(a,uint32(b)+8)=0
bU= *_i64(a,uint32(b))
*_i64(a,uint32(X))=bU
G=X
goto h
X:bd= *_i32(a,uint32(b)+4)
G=bd
goto h
Y:be=m.G0
y=be-32
*_i64(a,uint32(y))=0
f=Y
Z=y
aa=y
q:aG= *_i64(a,uint32(f)+16)
if j<aG{goto ae
}
if j<=aG{goto i
}
q= *_i32(a,uint32(f)+4)
if q==0{goto i
}
bW= *_i64(a,uint32(q)+16)
if j<=bW{goto af
}
bi= *_i32(a,uint32(q))
*_i32(a,uint32(f)+4)=bi
*_i32(a,uint32(q))=f
bj= *_i32(a,uint32(q)+4)
if bj==0{r=q
goto j
}
F=q
ag: *_i32(a,uint32(Z)+4)=F
bk= *_i32(a,uint32(F+4))
f=bk
Z=F
goto q
j:bl= *_i32(a,uint32(r))
*_i32(a,uint32(Z)+4)=bl
bm= *_i32(a,uint32(r)+4)
*_i32(a,uint32(aa))=bm
bn= *_i32(a,uint32(y)+4)
*_i32(a,uint32(r))=bn
bo= *_i32(a,uint32(y))
*_i32(a,uint32(r)+4)=bo
ab=r
goto Z
ah:r=f
goto j
i:goto ah
ae:p= *_i32(a,uint32(f))
if p==0{goto i
}
bV= *_i64(a,uint32(p)+16)
if bV<=j{goto ai
}
bf= *_i32(a,uint32(p)+4)
*_i32(a,uint32(f))=bf
*_i32(a,uint32(p)+4)=f
bg= *_i32(a,uint32(p))
if bg==0{r=p
goto j
}
E=p
aj: *_i32(a,uint32(aa))=E
bh= *_i32(a,uint32(E))
f=bh
aa=E
goto q
ai:E=f
goto aj
af:F=f
goto ag
k:bD= *_i32(a,uint32(c))
*_i32(a,uint32(ac)+4)=bD
bE= *_i32(a,uint32(c)+4)
*_i32(a,uint32(ad))=bE
bF= *_i32(a,uint32(z)+4)
*_i32(a,uint32(c))=bF
bG= *_i32(a,uint32(z))
*_i32(a,uint32(c)+4)=bG
aI= *_i64(a,uint32(c)+16)
if aI==u{goto ak
}
if u<aI{goto al
}
bI= *_i32(a,uint32(c)+4)
*_i32(a,uint32(d)+4)=bI
*_i32(a,uint32(d))=c
*_i32(a,uint32(c)+4)=0
J=d
goto e
l:c=g
goto k
M: *_i64(a,uint32(z))=0
ac=z
g=ay
ad=z
r:aH= *_i64(a,uint32(g)+16)
if u<aH{goto am
}
if u<=aH{goto l
}
t= *_i32(a,uint32(g)+4)
if t==0{goto l
}
bY= *_i64(a,uint32(t)+16)
if u<=bY{goto an
}
bA= *_i32(a,uint32(t))
*_i32(a,uint32(g)+4)=bA
*_i32(a,uint32(t))=g
bB= *_i32(a,uint32(t)+4)
if bB==0{c=t
goto k
}
I=t
ao: *_i32(a,uint32(ac)+4)=I
bC= *_i32(a,uint32(I+4))
ac=I
g=bC
goto r
am:s= *_i32(a,uint32(g))
if s==0{goto l
}
bX= *_i64(a,uint32(s)+16)
if bX<=u{goto ap
}
bx= *_i32(a,uint32(s)+4)
*_i32(a,uint32(g))=bx
*_i32(a,uint32(s)+4)=g
by= *_i32(a,uint32(s))
if by==0{c=s
goto k
}
H=s
aq: *_i32(a,uint32(ad))=H
bz= *_i32(a,uint32(H))
g=bz
ad=H
goto r
ap:H=g
goto aq
an:I=g
goto ao
ak:ae=c
ar:az= *_i32(a,uint32(ae)+8)
if az!=0{ae=az
goto ar
}
*_i32(a,uint32(ae)+8)=d
J=c
goto e
al:bH= *_i32(a,uint32(c))
*_i32(a,uint32(d))=bH
*_i32(a,uint32(d)+4)=c
*_i32(a,uint32(c))=0
J=d
goto e
}
func Fn24834(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var l,z,c,A,b,B,i,C,e,D,E,n,F,G,H,k int32
var I,o,J,K,p,L,q,N,O,r,P,s,t,g,d,Q int32
var R,S,u,T,U,V,W,X,Y,v,Z,aa,j,f,ab,ac int32
var w,ad,ae,af,ag,ah,x,ai,y,aj,ak,al,h int32
l=0
z=m.G0
c=z-928
m.G0=c
A= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l3))=l
*_i32(a,uint32(l2))=l
b=l1+48
e: *_i32(a,uint32(c)+924)=0
B= *_i32(a,uint32(l1)+68)
if B!=0{goto f
}
g:H= *_i32(a,uint32(l1)+64)
if H==0{goto h
}
i:r= *_i32(a,uint32(b))
P= *_i32(a,uint32(b)+4)
s=Fn37982(m,r,10,P)
a=m.M
if s!=0{goto j
}
k: *_i32(a,uint32(l1)+64)=0
aj= *_i32(a,uint32(c)+924)
if aj==900{goto e
}
l:ak=int32(*_u8(a,uint32(l1)+80))
al=ak&253
*_u8(a,uint32(l1)+80)=uint8(al)
m:h=0
b:m.G0=c+928
return h
f:i= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(l1)+68)
e=i-C
if uint32(i)<uint32(e){goto c
}
if e==i{goto c
}
if e==0{goto n
}
if e!=0{goto o
}
p: *_i32(a,uint32(b)+4)=e
F= *_i32(a,uint32(b))
G=0
*_u8(a,uint32(F+e))=uint8(G)
c: *_i32(a,uint32(l1)+68)=0
goto g
n:if i!=0{goto q
}
r: *_i32(a,uint32(b)+4)=0
goto c
q:D= *_i32(a,uint32(b))
E=0
*_u8(a,uint32(D))=uint8(E)
goto r
o:n= *_i32(a,uint32(b))
base.MemoryCopy(m,n,n+(i-e),e)
goto p
h:k=Fn24340(m,l0,0,c+16,900,c+924)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if k!=0{goto s
}
o= *_i32(a,uint32(c)+924)
if o==0{goto t
}
p=Fn25394(m,b,c+16,o)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if p!=0{h=p
goto b
}
q= *_i32(a,uint32(c)+924)
N= *_i32(a,uint32(l0)+176)
*_i32(a,uint32(l0)+176)=q+N
O= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=q+O
goto i
a:return 0
s:if k==81{goto m
}
h=k
goto b
t:J= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(c))=J
Fn24486(m,l0,9538434,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h=56
goto b
j:t=s
g=r
u:d=t-g+1
Q=Fn37982(m,g,0,d)
a=m.M
if Q!=0{goto v
}
Fn24485(m,l0,1,g,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
u=Fn25019(m,l0,2,g,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if u!=0{h=u
goto b
}
U= *_i32(a,uint32(l1)+76)
V=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,A,g,d,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto w
}
aa= *_i32(a,uint32(b)+4)
if uint32(d)<uint32(aa){goto x
}
af= *_i32(a,uint32(b)+4)
if af!=0{goto y
}
z: *_i32(a,uint32(b)+4)=0
A:x= *_i32(a,uint32(b))
ai= *_i32(a,uint32(b)+4)
y=Fn37982(m,x,10,ai)
a=m.M
if y!=0{t=y
g=x
goto u
}
goto k
v:Fn24486(m,l0,8928396,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=8
goto b
w: *_i32(a,uint32(l1)+68)=d
X= *_i32(a,uint32(b)+4)
if uint32(d)<uint32(X){goto B
}
v=0
C: *_i32(a,uint32(l1)+64)=v
Z= *_i32(a,uint32(l1))
*_i32(a,uint32(l3))=Z
*_i32(a,uint32(l1))=0
goto l
B:Y= *_i32(a,uint32(b)+4)
v=Y-d
goto C
x:j= *_i32(a,uint32(b)+4)
f=j-d
if uint32(j)<uint32(f){goto d
}
if f==j{goto d
}
if f==0{goto D
}
if f!=0{goto E
}
F: *_i32(a,uint32(b)+4)=f
ad= *_i32(a,uint32(b))
ae=0
*_u8(a,uint32(ad+f))=uint8(ae)
d:goto A
D:if j!=0{goto G
}
H: *_i32(a,uint32(b)+4)=0
goto d
G:ab= *_i32(a,uint32(b))
ac=0
*_u8(a,uint32(ab))=uint8(ac)
goto H
E:w= *_i32(a,uint32(b))
base.MemoryCopy(m,w,w+(j-f),f)
goto F
y:ag= *_i32(a,uint32(b))
ah=0
*_u8(a,uint32(ag))=uint8(ah)
goto z
}
func Fn25319(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,x,c,b,y,h,g,i,z,A,j,B,C,D,E,F int32
var k,l,f,n,G,H,o,p,q,r,I,e,J,K,L,N int32
var O,P,Q,R,S,s,T,t,U,V,W,X,Y,u,Z,v int32
var aa,ab,d int32
var ac,ad,ae,af int64
w=0
x=m.G0
c=x-48
m.G0=c
*_u8(a,uint32(l4))=uint8(w)
b= *_i32(a,uint32(l0)+8)
y= *_i32(a,uint32(b)+116)
if y==1{goto g
}
h:r=Fn25314(m,l0,l1,l4)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if r!=0{d=r
goto a
}
e=0
J=int32(*_u8(a,uint32(l4)))
if J!=1{d=e
goto a
}
K=int32(*_u8(a,uint32(b)+124))
if K&8!=0{goto e
}
L= *_i32(a,uint32(l0))
if L!=27921692{goto e
}
ac= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c)+24)=ac
ad= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c)+16)=ad
Fn24811(m,l1,6,c+16)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
O=int32(*_u8(a,uint32(b)+124))
P=O|8
*_u8(a,uint32(b)+124)=uint8(P)
e:Q= *_i32(a,uint32(b)+116)
switch Q-4{case 0:goto i
case 1:goto j
default:d=e
}
a:m.G0=c+48
return d
g: *_i32(a,uint32(c)+44)=0
if l3!=0{goto k
}
l: *_i32(a,uint32(b)+116)=2
k=0
l= *_i32(a,uint32(b+68))
if l==k{goto m
}
f=l
n=k
n:G= *_i32(a,uint32(f)+12)
H= *_i32(a,uint32(f)+8)
o=G+n-H
p= *_i32(a,uint32(f))
if p!=0{f=p
n=o
goto n
}
q=o
o: *_i32(a,uint32(b)+104)=q
goto h
k:h= *_i32(a,uint32(b)+100)
if uint32(l3)<uint32(h){goto p
}
g=h
q:i=Fn24281(m,b+68,l2,g,c+44)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if l1==0{goto c
}
A=int32(*_u8(a,uint32(l1)+1075))
if A&64==0{goto c
}
j= *_i32(a,uint32(l1)+2064)
if j!=0{goto r
}
s:C= *_i32(a,uint32(l0))
D= *_i32(a,uint32(C)+8)
if D<=0{goto c
}
*_i32(a,uint32(c)+32)=g
E= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c)+36)=E
Fn24491(m,l1,l0,8440729,c+32)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c:if i!=0{d=i
goto a
}
goto l
p:g=l3
goto q
b:return 0
r:B= *_i32(a,uint32(j)+4)
if B<=0{goto c
}
goto s
m:q=0
goto o
j:X= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(X)+4)
u=10
if Y&u!=u{goto t
}
u:if l1==0{goto d
}
Z=int32(*_u8(a,uint32(l1)+1075))
if Z&64==0{goto d
}
v= *_i32(a,uint32(l1)+2064)
if v!=0{goto v
}
f:Fn24489(m,l1,9479820,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
d: *_i32(a,uint32(b)+104)=0
d=e
goto a
i:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+4)
s=10
if S&s!=s{goto w
}
x:if l1==0{d=e
goto a
}
T=int32(*_u8(a,uint32(l1)+1075))
if T&64==0{d=e
goto a
}
t= *_i32(a,uint32(l1)+2064)
if t!=0{goto y
}
z:V= *_i32(a,uint32(b)+104)
*_i32(a,uint32(c))=V
Fn24489(m,l1,9479775,c)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
d=e
goto a
w:ae=int64(*_u32(a,uint32(b)+104))
*_i64(a,uint32(l1)+1352)=ae
goto x
y:U= *_i32(a,uint32(t)+4)
if U<=0{d=e
goto a
}
goto z
t:af=int64(*_u32(a,uint32(b)+104))
*_i64(a,uint32(l1)+1352)=0-af
goto u
v:aa= *_i32(a,uint32(v)+4)
if aa<=0{goto d
}
goto f
goto f
}
func Fn25385(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,v,j,w,e,f,x,y,g,z,A,k,B,C,D int32
var E,F,d,l,n,G,h,H,I,J,K,L,N,O,o,P int32
var p,Q,q,R,r,i,S,T,U,V,W,X,Y,Z,aa,ab int32
var ac,ad,ae,af,ag,ah,ai,aj,s,c int32
var t int64
u=m.G0
b=u-32
m.G0=b
v= *_i32(a,uint32(l0)+1952)
j=Fn24527(m,v,0,b+28,b+24,4)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if j!=0{c=j
goto c
}
e=b+8
*_i32(a,uint32(e)+12)=100000
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e))=0
f= *_i32(a,uint32(b)+24)
x= *_i32(a,uint32(l0)+16)
y= *_i32(a,uint32(x)+36)
t= *_i64(a,uint32(y)+8)
if t&16==0{goto d
}
if uint32(f)<4{goto d
}
g= *_i32(a,uint32(b)+28)
z=int32(*_u16(a,uint32(g)))
A=int32(*_u8(a,uint32(g+2)))
if z^32303|(A^47)!=0{goto d
}
k=3
B=Fn25394(m,b+8,g+k,f-k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto b
}
D= *_i32(a,uint32(b)+28)
E= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[E].(func(*base.Module,int32))(m,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=27
c:m.G0=b+32
return c
a:return 0
b:ae= *_i32(a,uint32(b+8)+4)
if ae!=0{goto f
}
aj= *_i32(a,uint32(b)+28)
s=aj
g: *_i32(a,uint32(l2))=s
c=0
goto c
d:if t&32==0{goto b
}
d= *_i32(a,uint32(b)+28)
l=int32(*_u8(a,uint32(d)))
if l!=47{goto h
}
n=int32(*_u8(a,uint32(d)+1))
if n!=126{goto i
}
G=int32(*_u8(a,uint32(d)+2))
h=G
e:if h!=0{goto j
}
k:J=Fn25395(m,b+8,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J!=0{goto l
}
o=3
P= *_i32(a,uint32(b)+24)
if uint32(o)<=uint32(P){goto m
}
Z=Fn25395(m,b+8,9440401)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto b
}
ab= *_i32(a,uint32(b)+28)
ac= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[ac].(func(*base.Module,int32))(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=27
goto c
h:h=47-l
goto e
i:h=126-n
goto e
j:if uint32(f)<3{goto b
}
H=int32(*_u16(a,uint32(d)))
I=int32(*_u8(a,uint32(d+2)))
if H^32303|(I^47)!=0{goto b
}
goto k
l:L= *_i32(a,uint32(b)+28)
N= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[N].(func(*base.Module,int32))(m,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=27
goto c
m:p=b+8
Q= *_i32(a,uint32(p))
q= *_i32(a,uint32(p)+4)
if q!=0{goto n
}
i=o
o:S= *_i32(a,uint32(b)+28)
T= *_i32(a,uint32(b)+24)
U=Fn25394(m,b+8,S+i,T-i)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto b
}
W= *_i32(a,uint32(b)+28)
X= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[X].(func(*base.Module,int32))(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c=27
goto c
n:R=int32(*_u8(a,uint32(Q+q-1)))
if R==47{goto p
}
r=2
q:i=r
goto o
p:r=3
goto q
f:af= *_i32(a,uint32(b)+28)
ag= *(*int32)(unsafe.Add(a,_consts[116]))
m.T0[ag].(func(*base.Module,int32))(m,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b+8))
s=ai
goto g
}
func Fn25386(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,V,b,r,s,W,i,t,X,j,u,v,d,w,x,y int32
var z,g,A,B,k,C,l,D,Y,n,E,F,G,Z,aa,ab int32
var H,ac,I,J,ad,ae,h,o,p,af,f,K,ag,L,N,O int32
var ah,P,Q,ai,aj,R,ak,al,S,am,q,T,U,an,ao,ap int32
var c int32
e=0
V=m.G0
b=V-32
m.G0=b
r= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+28)=r
*_i32(a,uint32(l1))=e
*_i32(a,uint32(l0))=e
s=21
if l2==e{c=s
goto a
}
W=int32(*_u8(a,uint32(r)))
if W==0{c=s
goto a
}
i=b+12
*_i32(a,uint32(i)+12)=65535
*_i32(a,uint32(i)+8)=0
*_i64(a,uint32(i))=0
t=b+28
X= *_i32(a,uint32(t))
j=X
g:u=int32(*_u8(a,uint32(j)))
if base.B2i32(u!=32)&base.B2i32(u!=9)==0{goto h
}
d= *_i32(a,uint32(b)+28)
w=int32(*_u8(a,uint32(d)))
switch w-34{case 0,5:goto i
default:}
if w!=47{h=e
goto d
}
aa=int32(*_u8(a,uint32(d)+1))
if aa!=126{h=e
goto d
}
ab=int32(*_u8(a,uint32(d)+2))
if ab!=47{h=e
goto d
}
H=Fn25395(m,b+12,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if H!=0{c=H
goto a
}
I=1
J=Fn25394(m,b+12,9440401,I)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
if J!=0{c=J
goto a
}
ae= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=ae+3
h=I
d:o=b+28
p=b+4
af= *_i32(a,uint32(o))
*_i64(a,uint32(p))=0
f=0
j:K=f+af
ag=int32(*_u8(a,uint32(K)))
L=32
if ag|L!=L{goto k
}
if f==0{goto l
}
ah= *_i32(a,uint32(o))
*_i32(a,uint32(p))=ah
*_i32(a,uint32(p)+4)=f
*_i32(a,uint32(o))=K
P=0
m:Q=P
n:switch Q{case 0:goto o
case 1:goto p
default:}
if h==0{goto c
}
e:S=b+28
am= *_i32(a,uint32(S))
q=am
q:T=int32(*_u8(a,uint32(q)))
if base.B2i32(T!=32)&base.B2i32(T!=9)==0{goto r
}
an= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l0))=an
ao= *_i32(a,uint32(b+12))
*_i32(a,uint32(l1))=ao
c=0
a:m.G0=b+32
return c
h:v=j+1
*_i32(a,uint32(t))=v
j=v
goto g
c:Fn25153(m,b+12)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
c=21
goto a
i:x=d+1
*_i32(a,uint32(b)+28)=x
y=int32(*_u8(a,uint32(d)+1))
z=int32(*_u8(a,uint32(d)))
if y!=z{goto s
}
G=d
t: *_i32(a,uint32(b)+28)=G+2
Z= *_i32(a,uint32(b+12)+4)
if Z==0{goto c
}
goto e
s:g=x
A=y
u:B=A&255
if B!=92{goto v
}
k=g+1
*_i32(a,uint32(b)+28)=k
C=int32(*_u8(a,uint32(g)+1))
switch C-34{case 0,5:l=k
goto f
case 1,2,3,4:goto c
default:}
if C!=92{goto c
}
l=k
f:D=Fn25394(m,b+12,l,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if D!=0{c=D
goto a
}
n= *_i32(a,uint32(b)+28)
E=n+1
*_i32(a,uint32(b)+28)=E
F=int32(*_u8(a,uint32(n)+1))
if F!=z{g=E
A=F
goto u
}
G=n
goto t
v:if B!=0{l=g
goto f
}
goto c
b:return 0
p:Fn25153(m,b+12)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
c=100
goto a
o:ai= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(b)+8)
R=Fn25394(m,b+12,ai,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if R==0{goto e
}
c=R
goto a
k:N=1
O=f+N
if uint32(O)<=65535{f=O
goto j
}
P=N
goto m
l:Q=2
goto n
r:U=q+1
*_i32(a,uint32(S))=U
q=U
goto q
}
func Fn25482(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,J,o,l,p,q,K int64
var L,r,s,t,N,u,O,v,j,P,Q,w,x,y,R,k int32
var S,z,b,T,U,V,W,X,Y,A,Z,aa,ab,ac,ad,c int32
var B,ae,af,d,C,ag,ah,e,D,ai,aj,ak,al,E,am,an int32
var f,F,ao,ap,aq,ar,as,at,g,G,au,av,aw,ax,ay,h int32
var H,az,aA,i,I,aB,aC int32
n=int64(*_i32(a,uint32(l1)+4))
L= *_i32(a,uint32(l0)+24)
if L==0{goto c
}
r= *_i32(a,uint32(l0)+4)
J= *_i64(a,uint32(l0)+16)
o=J^n
l=33
p=(int64(uint64(o)>>(uint(l)%64))^o)* -49064778989728563
q=(int64(uint64(p)>>(uint(l)%64))^p)* -4265267296055464877
s= *_i32(a,uint32(l0)+28)
t=base.I32_wrap_i64(int64(uint64(int64(uint64(q)>>(uint(l)%64))^q)>>(uint(base.I64_extend_i32_u(64-s))%64)))
N= *_i32(a,uint32(r+t<<2))
if N==0{goto c
}
u= -1
O= *_i32(a,uint32(l0))
v=1
j=t
f:K= *_i64(a,uint32(O+j<<3))
if n==K{goto g
}
w=1
x=v+w
y=(j+w)&int32(int64(u<<(uint(s)%32))^int64(u))
R= *_i32(a,uint32(r+y<<2))
if uint32(x)<=uint32(R){v=x
j=y
goto f
}
c:k=0
h:if k!=0{goto i
}
b=0
j:T=int32(*_u8(a,uint32(l1)+8))
switch T{case 0:goto k
case 1:goto l
default:case 3:goto m
case 4,6:goto n
case 5:goto o
case 8:goto p
}
i=l0+44
I= *_i32(a,uint32(i)+4)
if I!=0{goto q
}
*_i32(a,uint32(i))=l1
r: *_i32(a,uint32(i)+4)=l1
aB= *_i32(a,uint32(i)+8)
*_i32(a,uint32(i)+8)=aB+1
aC=1
*_u8(a,uint32(l1)+92)=uint8(aC)
s:return 0
g:P= *_i32(a,uint32(l0)+8)
Q= *_i32(a,uint32(P+j<<2))
k=Q
goto h
i:S=int32(*_u8(a,uint32(k)+92))
if S&2!=0{goto t
}
z=k
u:b=z
goto j
t:z=0
goto u
p:if b!=0{goto v
}
ax= *_i32(a,uint32(l1)+4)
if ax!=0{goto d
}
ay=1
*_u8(a,uint32(l0)+1625)=uint8(ay)
d:h=l0+44
H= *_i32(a,uint32(h)+4)
if H!=0{goto w
}
*_i32(a,uint32(h))=l1
x: *_i32(a,uint32(h)+4)=l1
az= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+8)=az+1
aA=1
*_u8(a,uint32(l1)+92)=uint8(aA)
return 0
o:if b==0{goto y
}
aq= *_i32(a,uint32(l1)+24)
ar= *_i32(a,uint32(l1)+68)
as=Fn25484(m,l0,aq,4,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto z
}
g=l0+44
G= *_i32(a,uint32(g)+4)
if G!=0{goto A
}
*_i32(a,uint32(g))=l1
B: *_i32(a,uint32(g)+4)=l1
au= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+8)=au+1
av=1
*_u8(a,uint32(l1)+92)=uint8(av)
return 0
m:if b!=0{goto C
}
D:f=l0+44
F= *_i32(a,uint32(f)+4)
if F!=0{goto E
}
*_i32(a,uint32(f))=l1
F: *_i32(a,uint32(f)+4)=l1
ao= *_i32(a,uint32(f)+8)
*_i32(a,uint32(f)+8)=ao+1
ap=1
*_u8(a,uint32(l1)+92)=uint8(ap)
return 0
n:e=l0+32
D= *_i32(a,uint32(e)+4)
if D!=0{goto G
}
*_i32(a,uint32(e))=l1
H: *_i32(a,uint32(e)+4)=l1
ai= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=ai+1
aj=1
*_u8(a,uint32(l1)+92)=uint8(aj)
return 0
l:ac= *_i32(a,uint32(l1)+36)
if ac!=0{goto I
}
J:c=l0+56
B= *_i32(a,uint32(c)+4)
if B!=0{goto K
}
*_i32(a,uint32(c))=l1
L: *_i32(a,uint32(c)+4)=l1
ae= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+8)=ae+1
af=1
*_u8(a,uint32(l1)+92)=uint8(af)
return 0
k:if b==0{goto M
}
U= *_i32(a,uint32(b)+48)
if U!=0{goto N
}
V=int32(*_u8(a,uint32(b)+92))
if V&12==0{goto O
}
Fn37790(m,9436482,9127041,63,8778521)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
M:return-510
N:return-529
P:A=Fn25483(m,l0,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if A==0{goto s
}
*_i32(a,uint32(b)+48)=0
aa=int32(*_u8(a,uint32(b)+92))
ab=aa&243
*_u8(a,uint32(b)+92)=uint8(ab)
return A
Q:Fn37790(m,9260214,9127041,64,8778521)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
O:W= *_i32(a,uint32(b)+48)
if W!=0{goto Q
}
*_i32(a,uint32(b)+48)=l1
goto P
a:return 0
e:d=l0+44
C= *_i32(a,uint32(d)+4)
if C!=0{goto R
}
*_i32(a,uint32(d))=l1
S: *_i32(a,uint32(d)+4)=l1
ag= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=ag+1
ah=1
*_u8(a,uint32(l1)+92)=uint8(ah)
return 0
I:if b==0{goto e
}
ad= *_i32(a,uint32(b))
if ad!=4{goto e
}
goto J
K: *_i32(a,uint32(B)+88)=l1
goto L
R: *_i32(a,uint32(C)+88)=l1
goto S
G: *_i32(a,uint32(D)+88)=l1
goto H
C:ak= *_i32(a,uint32(b))
if ak==3{goto b
}
al=int32(*_u8(a,uint32(b)+92))
if al&1!=0{goto b
}
E= *_i32(a,uint32(b)+56)
if E!=0{goto T
}
U:an= *_i32(a,uint32(l0)+1440)
*_i32(a,uint32(l0)+1440)=an+1
b: *_i32(a,uint32(b))=3
goto D
T:am=int32(*_u8(a,uint32(l0)+1623))
if base.B2i32(am==0)==E&1{goto b
}
goto U
E: *_i32(a,uint32(F)+88)=l1
goto F
y:return-510
z:return-901
A: *_i32(a,uint32(G)+88)=l1
goto B
v:aw=1
*_u8(a,uint32(b)+95)=uint8(aw)
goto d
w: *_i32(a,uint32(H)+88)=l1
goto x
q: *_i32(a,uint32(I)+88)=l1
goto r
}
func Fn25588(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,O,P,n,A,d,b,e,g,o,p,q,B,C,D,c int32
var E,F,h,r,i,s,G,H,t,j,I,J,f,Q int32
var u,v,w,K,k,x,y,L,z,R,N int64
l= *_i32(a,uint32(l0))
O=int32(*_u8(a,uint32(l)))
if O!=45{goto f
}
n=l+1
*_i32(a,uint32(l0))=n
A= *_i32(a,uint32(l0)+4)
if n!=A{d=n
b=A
u= -1
goto b
}
return-1
b:if d!=b{goto g
}
Fn37790(m,9524257,9131271,245,8679175)
a=m.M
Q=m.ExcPending
if Q!=0{goto h
}
base.Wasm_trap_unreachable()
for{}
f:P= *_i32(a,uint32(l0)+4)
d=l
b=P
u=1
goto b
g:e=0
v=0
i:g=e+d
o=int32(*_u8(a,uint32(g)))
if uint32((o-58)&255)<246{c=e
E=g
k=v
F=o
goto j
}
p=g+1
*_i32(a,uint32(l0))=p
w=v*10+base.I64_extend_i32_u(o)&15
if b==p{x=w
goto c
}
q=int32(*_u8(a,uint32(p)))
if 246<=uint32((q-58)&255){goto k
}
D=e+1
c=D
E=D+d
k=w
F=q
j:h= -1
if c==0{f=h
goto a
}
if F&255==46{goto l
}
x=k
c:if l1==0{goto d
}
*_i64(a,uint32(l1))=1
N=x*u
J=8
m: *_i64(a,uint32(J+l1))=N
d:f=0
a:return f
l:if 12<uint32(c){f=h
goto a
}
r=E+1
*_i32(a,uint32(l0))=r
if r==b{goto n
}
i=c
y=k
s=r
o:G=int32(*_u8(a,uint32(s)))
if uint32((G-58)&255)<246{j=i
z=y
goto e
}
if i==15{goto p
}
H=1
t=s+H
*_i32(a,uint32(l0))=t
L=y*10+base.I64_extend_i32_u(G)&15
if t!=b{i=i+H
y=L
s=t
goto o
}
j=d^ -1+b
z=L
e:if c==j{f=h
goto a
}
I=j-c
if 3<uint32(I){f=h
goto a
}
if l1==0{goto d
}
*_i64(a,uint32(l1))=2
*_i64(a,uint32(l1)+8)=z*u
R=int64(*_u16(a,uint32(I<<1)+uint32(_consts[117])))
N=R
J=16
goto m
k:if e==14{goto q
}
B=2
*_i32(a,uint32(l0))=g+B
K=w*10+base.I64_extend_i32_u(q)&15
C=e+B
if d+C!=b{e=C
v=K
goto i
}
x=K
goto c
q:return-1
n:j=c
z=k
goto e
p:return-1
h:return 0
}
func Fn25631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aB,bT,bU,bV,b,bW,g,bX,aC,bY,bZ,b0,b1,d,b2,u int32
var v,w,b3,aD,b4,x,o,aE,aF,aG,y,aH,aI,z,A,aJ int32
var aK,B,C,aL,D,E,aM,F,G,aN,aO,aP,aQ,aR,aS,aT int32
var aU,b5,H,aV,aW,I,aX,J,K,aY,L,N,aZ,O,P,a0 int32
var a1,Q,e,h,R,S,T,b6,a2,b7,U,p,a3,a4,a5,V int32
var a6,a7,W,X,a8,a9,Y,Z,ba,aa,ab,bb,ac,ad,bc,bd int32
var be,bf,bg,bh,bi,bj,b8,ae,bk,bl,af,bm,ag,ah,bn,ai int32
var aj,bo,ak,al,bp,bq,am,q,br,b9,c,ca,an,bs,ao,cb int32
var cc,r,ap,aq,ar,bt,bu,bv,cd,bw,as,i,at,bx,by,ce int32
var cf,bz,bA,bB,bC,bD,bE,cg,f,bF,s,j,au,av,aw,ax int32
var bG,bH,bI,ch,bJ,ay,k,az,bK,bL,ci,cj,bM,bN,bO,bP int32
var bQ,ck,l,bR,t,n,cl,cm,cn,co,bS,cp,cq,cr,cs,ct int32
var cu,aA int32
_,_=bY,b0
aB=0
bT=m.G0
bU=m.G4
if bT-bU<65536{goto i
}
bV=m.G0
b=bV-16
m.G0=b
bW= *_i32(a,uint32(l0)+4)
g=m.T0[bW].(func(*base.Module,int32,int32)int32)(m,7,l0)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
if g!=0{goto j
}
k:ct=Fn25714(m,l0,-6,9145038)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
aA=ct
e:m.G0=b+16
return aA
i:base.Wasm_trap_unreachable()
for{}
a:return 0
j:aC=0
*_i32(a,uint32(b)+12)=aC
*_i32(a,uint32(b)+8)=aC
bY=Fn18601(m,l5,8996497,b+12)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=Fn18601(m,l5,8768921,b+8)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
d= *_i32(a,uint32(b)+12)
if d==0{t=d
n=aB
goto d
}
b2= *_i32(a,uint32(b)+8)
if b2==0{t=d
n=aB
goto d
}
u=0
v= *_i32(a,uint32(d)+4)
w=v-1
b3=int32(*_u8(a,uint32(d)+16))
if b3&4!=0{goto l
}
if v==0{goto m
}
b5= *_i32(a,uint32(d))
H= *_i32(a,uint32(b5+w<<2))
aV=0
aW=16
I=int32(uint32(H)>>(uint(aW)%32))
if I!=0{goto n
}
aX=aV
o:if I!=0{goto p
}
J=H
q:K=int32(uint32(J)>>8)
if K!=0{goto r
}
aY=0
s:if K!=0{goto t
}
L=J
u:N=int32(uint32(L)>>4)
if N!=0{goto v
}
aZ=0
w:if N!=0{goto x
}
O=L
y:P=int32(uint32(O)>>2)
if P!=0{goto z
}
a0=0
A:if P!=0{goto B
}
a1=O
C:Q=w<<5|base.B2i32(H!=aV)|aX|aY|aZ|a0+base.B2i32(1<uint32(a1))
f:e=base.I32_div_s(Q+7,int32(8))
h= *_i32(a,uint32(b)+8)
R=0
S= *_i32(a,uint32(h)+4)
T=S-1
b6=int32(*_u8(a,uint32(h)+16))
if b6&4!=0{goto D
}
if S==0{goto E
}
b8= *_i32(a,uint32(h))
ae= *_i32(a,uint32(b8+T<<2))
bk=0
bl=16
af=int32(uint32(ae)>>(uint(bl)%32))
if af!=0{goto F
}
bm=bk
G:if af!=0{goto H
}
ag=ae
I:ah=int32(uint32(ag)>>8)
if ah!=0{goto J
}
bn=0
K:if ah!=0{goto L
}
ai=ag
M:aj=int32(uint32(ai)>>4)
if aj!=0{goto N
}
bo=0
O:if aj!=0{goto P
}
ak=ai
Q:al=int32(uint32(ak)>>2)
if al!=0{goto R
}
bp=0
S:if al!=0{goto T
}
bq=ak
U:am=T<<5|base.B2i32(ae!=bk)|bm|bn|bo|bp+base.B2i32(1<uint32(bq))
g:q=base.I32_div_s(am+7,int32(8))
br=q+1
b9= *_i32(a,uint32(l0)+4)
c=m.T0[b9].(func(*base.Module,int32,int32)int32)(m,e+br+20,l0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if c==0{goto V
}
an=7
bs=8
*_i32(a,uint32(c))=int32(uint32((an^base.I32_rotr(an,int32(16)))&-16711936)>>(uint(bs)%32))^base.I32_rotr(an,bs)
ao=0
*_u8(a,uint32(c)+15)=uint8(ao)
cb= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(c)+7)=cb
cc= *(*int32)(unsafe.Add(a,_consts[119]))
*_i32(a,uint32(c)+4)=cc
r= *_i32(a,uint32(b)+12)
ap=c+16
aq=Fn17304(m,r)
a=m.M
ar=base.I32_div_s(aq+7,int32(8))
bt= *_i32(a,uint32(r)+8)
if bt==ao{goto W
}
if uint32(aq+14)<15{goto b
}
bu=1
bv=0
cd= *_i32(a,uint32(r)+4)
bw=2
as=bv-cd<<(uint(bw)%32)
i=bv
at=ar
bx=ao
X:by=31
ce= *_i32(a,uint32(r))
cf= *_i32(a,uint32(ce+i&-4))
bz=255
bA=as>>(uint(by)%32)&int32(uint32(cf)>>(uint(i<<3)%32))&bz
bB=bA+bx
*_u8(a,uint32(at+(ap-bu)))=uint8(bB)
bC=1
bD=at-bC
if bD!=0{as=as+bC
i=int32(uint32(i+(bu-bt<<(uint(bw)%32)))>>(uint(by)%32))+i
at=bD
bx=base.B2i32(uint32(bB&bz)<uint32(bA))
goto X
}
b:bE=c+15
cg=int32(*_i8(a,uint32(c)+16))
if cg<0{goto Y
}
if e==0{f=e
goto h
}
base.MemoryCopy(m,bE,ap,e)
f=e
h:bF=8
*_i32(a,uint32(c+11))=int32(uint32((f^base.I32_rotr(f,int32(16)))&-16711936)>>(uint(bF)%32))^base.I32_rotr(f,bF)
s= *_i32(a,uint32(b)+8)
j=f+bE
au=0
*_u8(a,uint32(j)+4)=uint8(au)
av=j+5
aw=Fn17304(m,s)
a=m.M
ax=base.I32_div_s(aw+7,int32(8))
bG= *_i32(a,uint32(s)+8)
if bG==au{goto Z
}
if uint32(aw+14)<15{goto c
}
bH=1
bI=0
ch= *_i32(a,uint32(s)+4)
bJ=2
ay=bI-ch<<(uint(bJ)%32)
k=bI
az=ax
bK=au
aa:bL=31
ci= *_i32(a,uint32(s))
cj= *_i32(a,uint32(ci+k&-4))
bM=255
bN=ay>>(uint(bL)%32)&int32(uint32(cj)>>(uint(k<<3)%32))&bM
bO=bN+bK
*_u8(a,uint32(az+(av-bH)))=uint8(bO)
bP=1
bQ=az-bP
if bQ!=0{ay=ay+bP
k=int32(uint32(k+(bH-bG<<(uint(bJ)%32)))>>(uint(bL)%32))+k
az=bQ
bK=base.B2i32(uint32(bO&bM)<uint32(bN))
goto aa
}
c:ck=int32(*_i8(a,uint32(j)+5))
if 0<=ck{goto ab
}
l=br
ac:bR=8
*_i32(a,uint32(j))=int32(uint32((l^base.I32_rotr(l,int32(16)))&-16711936)>>(uint(bR)%32))^base.I32_rotr(l,bR)
t=f+l+19
n=c
d:cl= *_i32(a,uint32(b)+12)
Fn17305(m,cl)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(b)+8)
Fn17305(m,cn)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
if n!=0{goto ad
}
cr= *_i32(a,uint32(l0)+12)
m.T0[cr].(func(*base.Module,int32,int32))(m,g,l0)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
goto k
l:aD= *_i32(a,uint32(d)+8)
if 0<aD{goto ae
}
aT=u
af:if v!=0{goto ag
}
aU=0
ah:Q=aU
goto f
ae:b4= *_i32(a,uint32(d))
x=b4
o=w
aE=u
aF=aD
aG=u
ai:if o!=0{goto aj
}
y= -1
ak:aH=0
aI=16
z= *_i32(a,uint32(x))
A=int32(uint32(z)>>(uint(aI)%32))
if A!=0{goto al
}
aJ=aH
am:aK=0
if A!=0{goto an
}
B=z
ao:C=int32(uint32(B)>>8)
if C!=0{goto ap
}
aL=aK
aq:if C!=0{goto ar
}
D=B
as:E=int32(uint32(D)>>4)
if E!=0{goto at
}
aM=0
au:if E!=0{goto av
}
F=D
aw:G=int32(uint32(F)>>2)
if G!=0{goto ax
}
aN=0
ay:if G!=0{goto az
}
aO=F
aA:if o!=0{goto aB
}
aP=aJ|base.B2i32(z!=aK)|aL|aM|aN+base.B2i32(1<uint32(aO))
aC:aQ=(y^-1)&32+aE+aP
aR=1
aS=aF-aR
if aS!=0{x=x+4
o=o-aR
aE=aQ
aF=aS
aG=y
goto ai
}
aT=aQ
goto af
aj:y=aG
goto ak
al:aJ=aI
goto am
an:B=A
goto ao
ap:aL=8
goto aq
ar:D=C
goto as
at:aM=4
goto au
av:F=E
goto aw
ax:aN=2
goto ay
az:aO=G
goto aA
aB:aP=aH
goto aC
ag:aU=aT
goto ah
m:Q=0
goto f
n:aX=aW
goto o
p:J=I
goto q
r:aY=8
goto s
t:L=K
goto u
v:aZ=4
goto w
x:O=N
goto y
z:a0=2
goto A
B:a1=P
goto C
D:a2= *_i32(a,uint32(h)+8)
if 0<a2{goto aD
}
bi=R
aE:if S!=0{goto aF
}
bj=0
aG:am=bj
goto g
aD:b7= *_i32(a,uint32(h))
U=b7
p=T
a3=R
a4=a2
a5=R
aH:if p!=0{goto aI
}
V= -1
aJ:a6=0
a7=16
W= *_i32(a,uint32(U))
X=int32(uint32(W)>>(uint(a7)%32))
if X!=0{goto aK
}
a8=a6
aL:a9=0
if X!=0{goto aM
}
Y=W
aN:Z=int32(uint32(Y)>>8)
if Z!=0{goto aO
}
ba=a9
aP:if Z!=0{goto aQ
}
aa=Y
aR:ab=int32(uint32(aa)>>4)
if ab!=0{goto aS
}
bb=0
aT:if ab!=0{goto aU
}
ac=aa
aV:ad=int32(uint32(ac)>>2)
if ad!=0{goto aW
}
bc=0
aX:if ad!=0{goto aY
}
bd=ac
aZ:if p!=0{goto a0
}
be=a8|base.B2i32(W!=a9)|ba|bb|bc+base.B2i32(1<uint32(bd))
a1:bf=(V^-1)&32+a3+be
bg=1
bh=a4-bg
if bh!=0{U=U+4
p=p-bg
a3=bf
a4=bh
a5=V
goto aH
}
bi=bf
goto aE
aI:V=a5
goto aJ
aK:a8=a7
goto aL
aM:Y=X
goto aN
aO:ba=8
goto aP
aQ:aa=Z
goto aR
aS:bb=4
goto aT
aU:ac=ab
goto aV
aW:bc=2
goto aX
aY:bd=ad
goto aZ
a0:be=a6
goto a1
aF:bj=bi
goto aG
E:am=0
goto g
F:bm=bl
goto G
H:ag=af
goto I
J:bn=8
goto K
L:ai=ah
goto M
N:bo=4
goto O
P:ak=aj
goto Q
R:bp=2
goto S
T:bq=al
goto U
V:t=e
n=0
goto d
W:if uint32(aq+14)<15{goto b
}
if ar==0{goto b
}
base.MemoryFill(m,ap,int32(0),ar)
goto b
Y:f=e+1
goto h
Z:if uint32(aw+14)<15{goto c
}
if ax==0{goto c
}
base.MemoryFill(m,av,int32(0),ax)
goto c
ab:if q!=0{goto a2
}
a3:l=q
goto ac
a2:base.MemoryCopy(m,j+4,av,q)
goto a3
ad:bS=0
cp= *(*int32)(unsafe.Add(a,_consts[118]))
*_i32(a,uint32(g)+3)=cp
cq= *(*int32)(unsafe.Add(a,_consts[119]))
*_i32(a,uint32(g))=cq
*_i32(a,uint32(l1))=g
if l2!=0{goto a4
}
a5: *_i32(a,uint32(l3))=n
if l4==0{aA=bS
goto e
}
*_i32(a,uint32(l4))=t
aA=bS
goto e
a4: *_i32(a,uint32(l2))=7
goto a5
}
func Fn25834(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,z,h,i,j,k,l,n,d,A,B,C,o,D,p,E int32
var q,r,F,G,s,H,I,J,K,L,N,O,b,P,c,Q int32
var R,S,T,U,t,u,v,w,x,y,e,V,W,X,f,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
_,_,_=I,ab,ad
if l0!=0{goto i
}
j:return
i:g=1229209940
z=m.G0
h=16
i=z-h
j=8
*_i32(a,uint32(i)+11)=int32(uint32((g^base.I32_rotr(g,h))&-16711936)>>(uint(j)%32))^base.I32_rotr(g,j)
if l0==0{goto d
}
k= *_i32(a,uint32(l0)+724)
if k==0{goto d
}
l= *_i32(a,uint32(l0)+728)
n=5
d=l+k*n-n
k:A= *_i32(a,uint32(i)+11)
B= *_i32(a,uint32(d))
if A==B{goto l
}
if uint32(l)<uint32(d){d=d-5
goto k
}
d:o=0
m:if o==0{goto n
}
o:K=int32(*_u8(a,uint32(l0)+439))
if K!=3{goto c
}
L= *_i32(a,uint32(l0)+428)
N=int32(*_u16(a,uint32(l0)+424))
if L<N{goto c
}
Fn25810(m,l0,8888737)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:b=Fn25844(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c= *_i32(a,uint32(l0)+388)
if c==1229209940{goto e
}
Q= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=Q|8200
if c!=1229472850{goto p
}
Fn25849(m,l0,l1,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:al=int32(*_u8(a,uint32(l0)+216))
if al&16==0{goto c
}
goto j
l:C=int32(*_u8(a,uint32(d+4)))
o=C
goto m
n:D=int32(*_u8(a,uint32(l0)+220))
if D&8!=0{goto f
}
p=0
Fn25856(m,l0,p,p)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+244)=0
q= *_i32(a,uint32(l0)+220)
if q&8!=0{goto f
}
r=8
*_i32(a,uint32(l0)+220)=q|r
F= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=F|r
f:G= *_i32(a,uint32(l0)+228)
if G==1229209940{goto q
}
r:goto o
a:return
q:s=0
*_i32(a,uint32(l0)+236)=s
*_i64(a,uint32(l0)+228)=0
H= *_i32(a,uint32(l0)+412)
I=Fn25846(m,l0,H,s)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto r
e:if l1==0{goto s
}
U=m.G0
t=16
u=U-t
v=8
*_i32(a,uint32(u)+11)=int32(uint32((c^base.I32_rotr(c,t))&-16711936)>>(uint(v)%32))^base.I32_rotr(c,v)
if l0==0{goto g
}
w= *_i32(a,uint32(l0)+724)
if w==0{goto g
}
x= *_i32(a,uint32(l0)+728)
y=5
e=x+w*y-y
t:V= *_i32(a,uint32(u)+11)
W= *_i32(a,uint32(e))
if V==W{goto u
}
if uint32(x)<uint32(e){e=e-5
goto t
}
g:f=0
v:if f!=0{goto w
}
if c==1229209940{goto x
}
Fn25849(m,l0,l1,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
p:if c!=1229278788{goto e
}
Fn25849(m,l0,l1,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
s:Fn25845(m,l0,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
u:X=int32(*_u8(a,uint32(e+4)))
f=X
goto v
w:if c==1229209940{goto y
}
ad=Fn25847(m,l0,l1,b,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if c!=1347179589{goto b
}
af= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=af|2
goto b
y:if b!=0{goto z
}
A:Z=int32(*_u8(a,uint32(l0)+217))
if Z&32==0{goto B
}
C:Fn25810(m,l0,9003336)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
B:ab=Fn25847(m,l0,l1,b,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
z:Y=int32(*_u8(a,uint32(l0)+220))
if Y&8==0{goto C
}
goto A
x:if b!=0{goto D
}
h:ah=int32(*_u8(a,uint32(l0)+217))
if ah&32==0{goto E
}
F:Fn25810(m,l0,9003335)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
E:Fn25845(m,l0,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
D:ag=int32(*_u8(a,uint32(l0)+220))
if ag&8==0{goto F
}
goto h
goto h
}
func Fn25917(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,b,g,D,o,c,E,p,F,G,H,e,q,I,J,K int32
var L,h,N,r,s,O,t,P,Q,R,u,v,S,w,T,U int32
var V,i,f,x,j,d,k,W,y,z,X,A,Y,Z,l,aa int32
var n,B,ab,ac,ad,ae,af int32
C=m.G0
b=C-1136
m.G0=b
g=Fn25893(m,l0,l1,b+1040)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if g!=0{goto f
}
Fn25806(m,l0,8998129)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:Fn25806(m,l0,9147047)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:ad= *_i32(a,uint32(l0)+256)
Fn25806(m,l0,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a:return
f:o=0
*_u8(a,uint32(b+g+1041))=uint8(o)
c=g+2
if l2!=0{goto i
}
p=o
j: *_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=p
*_i32(a,uint32(b)+4)=l2
F=Fn25914(m,l0,2052348020,b+4,c)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto h
}
if l0==0{goto b
}
H= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+832)=34
*_i32(a,uint32(b)+1132)=1951945850
e=H+c
*_u8(a,uint32(b)+1131)=uint8(e)
q=8
I=int32(uint32(e)>>(uint(q)%32))
*_u8(a,uint32(b)+1130)=uint8(I)
J=int32(uint32(e)>>16)
*_u8(a,uint32(b)+1129)=uint8(J)
K=int32(uint32(e)>>24)
*_u8(a,uint32(b)+1128)=uint8(K)
Fn25902(m,l0,b+1128,q)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(l0)+388)=2052348020
h=0
N=Fn14991(m,h,h,h)
a=m.M
*_i32(a,uint32(l0)+416)=N
r= *_i32(a,uint32(l0)+220)
s=768
O=int32(*_u8(a,uint32(l0)+391))
if O&32!=0{goto k
}
t=base.B2i32(r&2048==0)
l:if t==0{goto m
}
P= *_i32(a,uint32(l0)+416)
Q=Fn14991(m,P,b+1132,4)
a=m.M
*_i32(a,uint32(l0)+416)=Q
m: *_i32(a,uint32(l0)+832)=66
if c==0{goto b
}
Fn25902(m,l0,b+1040,c)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c==0{goto b
}
u= *_i32(a,uint32(l0)+220)
v=768
S=int32(*_u8(a,uint32(l0)+391))
if S&32!=0{goto n
}
w=base.B2i32(u&2048==0)
o:if w==0{goto b
}
T= *_i32(a,uint32(l0)+416)
U=Fn14991(m,T,b+1040,c)
a=m.M
*_i32(a,uint32(l0)+416)=U
b:V= *_i32(a,uint32(b)+12)
i=1024
f=V
x=l0+288
j=b+16
p:if uint32(i)<uint32(f){goto q
}
d=f
r:k= *_i32(a,uint32(x))
if l0==0{goto c
}
if d==0{goto c
}
Fn25902(m,l0,j,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if d==0{goto c
}
y= *_i32(a,uint32(l0)+220)
z=768
X=int32(*_u8(a,uint32(l0)+391))
if X&32!=0{goto s
}
A=base.B2i32(y&2048==0)
t:if A==0{goto c
}
Y= *_i32(a,uint32(l0)+416)
Z=Fn14991(m,Y,j,d)
a=m.M
*_i32(a,uint32(l0)+416)=Z
c:l=f-d
if l==0{goto d
}
if k==0{goto d
}
aa= *_i32(a,uint32(l0)+292)
i=aa
f=l
x=k
j=k+4
goto p
i:E=Fn37997(m,l2)
a=m.M
p=E
goto j
k:t=base.B2i32(r&s!=s)
goto l
n:w=base.B2i32(u&v!=v)
goto o
u:if l!=0{goto g
}
if l0!=0{goto v
}
e:m.G0=b+1136
return
q:d=i
goto r
s:A=base.B2i32(y&z!=z)
goto t
d:goto u
v: *_i32(a,uint32(l0)+832)=130
n= *_i32(a,uint32(l0)+416)
B=8
*_i32(a,uint32(b)+1128)=int32(uint32((n^base.I32_rotr(n,int32(16)))&-16711936)>>(uint(B)%32))^base.I32_rotr(n,B)
Fn25902(m,l0,b+1128,4)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
goto e
}
func Fn26370(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,x,d,y,z,g,h,A,B,C,D,i,j,k,E,l int32
var n,o,F,p,b,q,G,r,s,H,t,e,u,v,w,c int32
var I,J,K,L,N,O,P int32
f=0
x=m.G0
d=x-16
m.G0=d
*_i32(a,uint32(d)+12)=f
*_i32(a,uint32(d)+8)=f
if int32(1)<<(uint(l1)%32)&196615!=0{goto e
}
f:i=int32(*_u8(a,uint32(l1)+uint32(_consts[122])))
j=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
k= *_i32(a,uint32(l0)+4084)
if k<0{goto g
}
l=i
h:n= -1
o=l2<<2
F= *_i32(a,uint32(o)+uint32(_consts[124]))
p=n<<(uint(F)%32)
b=(l&-4+int32(int64(p)^int64(n)))&p
q= *_i32(a,uint32(l0)+4092)
if q<0{goto i
}
r=j
j:s= -1
H= *_i32(a,uint32(o)+uint32(_consts[125]))
t=s<<(uint(H)%32)
e=(r&-4+int32(int64(t)^int64(s)))&t
if b==e{goto k
}
if b<e{goto l
}
if b==e<<1{goto m
}
switch e-4{case 0:c=14
goto b
case 1,2,3:goto a
case 4:goto n
default:}
if e!=16{goto a
}
c=18
b:I= *_i32(a,uint32(l0)+28)
J= *_i32(a,uint32(l0)+44)
K= *_i32(a,uint32(d)+12)
L= *_i32(a,uint32(d)+8)
N= *_i32(a,uint32(l0)+uint32(_consts[126]))
O= *_i32(a,uint32(N)+140)
Fn26369(m,l0+6876,I,J,K,L,c&255,int32(uint32(O)>>3)&1)
a=m.M
P=m.ExcPending
if P!=0{goto o
}
m.G0=d+16
return
e:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(l0)+4)
g=d+12
h=d+8
if y&1==0{goto c
}
A= *_i32(a,uint32(l0)+uint32(_consts[120]))
if A==0{goto c
}
B= *_i32(a,uint32(g))
*_i32(a,uint32(g))=B+1
c:if z&1==0{goto d
}
C= *_i32(a,uint32(l0)+uint32(_consts[121]))
if C==0{goto d
}
D= *_i32(a,uint32(h))
*_i32(a,uint32(h))=D+1
d:goto f
a:c=0
goto b
p:c=base.I32_wrap_i64(int64(base.Ui64(int64(289359583200149504))>>(uint(base.I64_extend_i32_u(u<<3))%64)))
goto b
g:E= *_i32(a,uint32(l0)+20)
l=k>>(uint(E+3)%32)+i
goto h
i:G= *_i32(a,uint32(l0)+24)
r=q>>(uint(G+3)%32)+j
goto j
k:if base.I32_popcnt(b)!=1{goto a
}
u=base.I32_ctz(b)
if uint32(u)<8{goto p
}
goto a
l:if e==b<<1{goto q
}
switch b-4{case 0:c=13
goto b
case 1,2,3:goto a
case 4:goto r
default:}
if b!=16{goto a
}
c=17
goto b
q:if base.I32_popcnt(b)!=1{goto a
}
v=base.I32_ctz(b)
if 6<=uint32(v){goto a
}
c=base.I32_wrap_i64(int64(base.Ui64(int64(12133400379392))>>(uint(base.I64_extend_i32_u(v<<3))%64)))
goto b
r:c=15
goto b
m:if base.I32_popcnt(e)!=1{goto a
}
w=base.I32_ctz(e)
if 6<=uint32(w){goto a
}
c=base.I32_wrap_i64(int64(base.Ui64(int64(13237223817216))>>(uint(base.I64_extend_i32_u(w<<3))%64)))
goto b
n:c=16
goto b
o:return
}
func Fn27093(m*base.Module,l0 int32){a:=m.M
var I,c,t,J,K,u,L,i,j,k,N,O,v,w,f,l int32
var n,P,Q,o,R,S,d,T,U,V,W,X,x,p,y,e int32
var Y,Z,aa,z,ab,A,ac,B,C,q,r,ad,ae,D,b,af int32
var g,E,F,ag,G,ah,s,ai,h,H,aj,ak,al int32
I= *_i32(a,uint32(l0)+uint32(_consts[127]))
if I!=0{goto b
}
c= *_i32(a,uint32(l0)+uint32(_consts[128]))
t=Fn26111(m,8,c*28)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[129]))=t
if t==0{goto e
}
f:u=384
if c!=0{goto g
}
h:i=c*u
j=Fn26112(m,i)
a=m.M
if j==0{goto c
}
if i!=0{goto i
}
j:k=j
k: *_i32(a,uint32(l0)+uint32(_consts[130]))=k
if k==0{goto l
}
m:v=0
if v<c{goto n
}
w=v
o:f=0
l=w
n=0
p:if l==0{goto b
}
P= *_i32(a,uint32(l0)+uint32(_consts[130]))
Q= *_i32(a,uint32(l0)+uint32(_consts[129]))
o=Q+f
R= *(*int32)(unsafe.Add(a,_consts[131]))
m.T0[R].(func(*base.Module,int32))(m,o)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(o+8))=8664351
d=P+n
if f!=0{goto q
}
*_i32(a,uint32(d))=l0+27584
ab= *_i32(a,uint32(l0)+uint32(_consts[127]))
*_i32(a,uint32(l0)+uint32(_consts[127]))=ab+1
r:A=0
*_i32(a,uint32(d+216))=A
*_i32(a,uint32(d+8))=A
f=f+28
l=l-1
n=n+384
goto p
b:ac= *_i32(a,uint32(l0)+uint32(_consts[132]))
B=int32(*_u8(a,uint32(ac)+76))
C=int32(69696)<<(uint(B)%32)
q=1
r=384
s:ad= *_i32(a,uint32(l0)+uint32(_consts[128]))
if q<ad{goto t
}
return
e:J= *_i32(a,uint32(l0)+uint32(_consts[133]))
Fn26098(m,J,2,8554925,0)
a=m.M
K=m.ExcPending
if K==0{goto f
}
a:return
c:k=0
goto k
g:L=base.I32_div_u_s(int32(2147418101),c)
if uint32(L)<uint32(u){goto c
}
goto h
i:base.MemoryFill(m,j,int32(0),i)
goto j
l:N= *_i32(a,uint32(l0)+uint32(_consts[133]))
Fn26098(m,N,2,9143777,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto m
n:w=c
goto o
q:T= *(*int32)(unsafe.Add(a,_consts[134]))
U=m.T0[T].(func(*base.Module,int32)int32)(m,o)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto u
}
v:X= *_i32(a,uint32(l0)+uint32(_consts[127]))
*_i32(a,uint32(l0)+uint32(_consts[127]))=X+1
x=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(252960))){e=x
goto d
}
p=Fn38022(m,252995)
a=m.M
if p==0{e=x
goto d
}
y=(p+35)& -32
*_i32(a,uint32(y-4))=p
e=y
d: *_i32(a,uint32(d))=e
if e!=0{goto w
}
Y= *_i32(a,uint32(l0)+uint32(_consts[133]))
Fn26098(m,Y,2,8997703,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(d))
z=aa
x:base.MemoryFill(m,z,int32(0),int32(252960))
goto r
u:Fn26098(m,l0+334644,1,9061088,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto v
w:z=e
goto x
t:ae= *_i32(a,uint32(l0)+uint32(_consts[130]))
D=ae+r
b= *_i32(a,uint32(D))
af= *_i32(a,uint32(b)+uint32(_consts[135]))
if C!=af{goto y
}
z:q=q+1
r=r+384
goto s
y:g=0
A:if g!=8{goto B
}
*_i64(a,uint32(b)+uint32(_consts[135]))=0
ah= *_i32(a,uint32(b)+uint32(_consts[136]))
Fn26114(m,ah)
a=m.M
s=0
*_i32(a,uint32(b)+uint32(_consts[136]))=s
ai= *_i32(a,uint32(b)+uint32(_consts[137]))
Fn26114(m,ai)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[137]))=s
h=s
C:if h!=8{H=h+(b+252924)
aj= *_i32(a,uint32(H))
Fn26114(m,aj)
a=m.M
*_i32(a,uint32(H))=0
h=h+4
goto C
}
D:ak= *_i32(a,uint32(D))
Fn27092(m,l0+11232,ak,C,B)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto z
B:E=g+(b+252900)
F= *_i32(a,uint32(E))
ag= *_i32(a,uint32(b)+uint32(_consts[138]))
if ag!=0{goto E
}
G=F
F:Fn26114(m,G)
a=m.M
*_i32(a,uint32(E))=0
g=g+4
goto A
E:G=F<<1
goto F
goto D
}
func Fn27450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32){a:=m.M
var h,L,d,N,O,i,s,t,u,v,w,e,j,b,x,y int32
var k,l,n,z,f,o,p,A,c,P,B,g,Q,q,R,C int32
var S,r,T,D,U,E,F,G,H,I int32
var V,J,K,W,X int64
h=0
L=m.G0
d=L-16384
m.G0=d
N=int32(*_u16(a,uint32(l2)+2))
O=int32(*_u16(a,uint32(l2)))
i=l1<<2
s=base.B2i32(i==h)
if s==h{base.MemoryFill(m,l6,int32(0),i)
}else{}
if s==0{base.MemoryFill(m,l7,int32(0),i)
}else{}
t=0
if t<l1{u=l1
}else{u=t
}
v=1
w=v<<(uint(l13)%32)>>(uint(v)%32)
e=0
j=l10
b=h
for{if e==u{break
}
r=int32(*_i16(a,uint32(j)))
if l11!=0{T=int32(*_u8(a,uint32(r+l11)))
D=T
}else{D=32
}
U= *_i32(a,uint32(l0+r<<2))
E=D*U
if r!=0{F=N
}else{F=O
}
G=(w+base.I32_extend16_s(F))>>(uint(l13)%32)<<5
H=0
if base.B2i32(E<G)&base.B2i32(H-G<E)==H{*_i32(a,uint32(d+b<<2))=e
I=b+1
}else{I=b
}
e=e+1
j=j+2
b=I
continue
break
}
x=0
if x<b{y=b
}else{y=x
}
k=d
l= -1
n=y
for{if n!=0{z= *_i32(a,uint32(k))
f=int32(*_i16(a,uint32(l10+z<<1)))
o=f<<2
p= *_i32(a,uint32(l0+o))
if l11!=0{V=int64(*_u8(a,uint32(l11+f)))
J=V
}else{J=32
}
A=31
c=p>>(uint(A)%32)
if l12!=0{P=int32(*_u8(a,uint32(l12+f)))
B=P
}else{B=32
}
g=base.B2i32(f!=0)<<1
Q=int32(*_i16(a,uint32(l3+g)))
K=J*base.I64_extend_i32_s(c^p+int32(uint32(p)>>(uint(A)%32))+(w+Q)>>(uint(l13)%32))
W=int64(*_i16(a,uint32(g+l4)))
X=int64(*_i16(a,uint32(g+l5)))
q=base.I32_wrap_i64((K*W>>16+K)*X>>(uint(base.I64_extend_i32_u(21-l13))%64))
*_i32(a,uint32(l6+o))=c^q-c
R=int32(*_i16(a,uint32(g+l8)))
*_i32(a,uint32(l7+o))=(B*R+16)>>5*q>>(uint(l13)%32)^c-c
if q!=0{C=z
}else{C=l
}
k=k+4
l=C
n=n-1
continue
}
break
break
}
S=l+1
*_u16(a,uint32(l9))=uint16(S)
m.G0=d+16384
return
}
func Fn29106(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var G,c,p,q,f,H,I,r,J,s,K,t,u,v,w,x int32
var y,z,h,i,j,d,A,b,L,N,B,O,P,k,Q,R int32
var S,T,U,V,W,X,Y,Z,aa,ab,l,n,o,C,ac,ad int32
var D,E,g,ae,af,ag,ah,e,F int32
G=Fn27033(m,l3)
a=m.M
c= *_i32(a,uint32(G<<2)+uint32(_consts[139]))
p=1
q=2
f=l2-p
H=Fn27033(m,l3)
a=m.M
I= *_i32(a,uint32(H<<(uint(q)%32))+uint32(_consts[140]))
r=I<<(uint(c)%32)
J=base.I32_div_s(r,int32(4))
if J<f{s=3
}else{s=q
}
K=base.I32_div_s(r,int32(8))
if f<=K{t=p
}else{t=s
}
if f!=0{u=t
}else{u=0
}
v=0
if v<l2{w=l2
}else{w=v
}
x=2
y=x<<(uint(c)%32)
z= -1
h=l1
i=f
j=w
for{if j!=0{d=int32(*_i16(a,uint32(h)))
if i==0{e=u
}else{A=d>>(uint(c)%32)<<2
b=l0+A+d
L=int32(*_u8(a,uint32(b)+1))
N=int32(*_u8(a,uint32(L)+uint32(_consts[141])))
B=int32(int64(b)+int64(int32(1)<<(uint(c)%32)))
O=int32(*_u8(a,uint32(B+4)))
P=int32(*_u8(a,uint32(O)+uint32(_consts[141])))
k=N+P
switch l4{case 0:Q=int32(*_u8(a,uint32(int32(int64(b)+int64(y))+8)))
R=int32(*_u8(a,uint32(Q)+uint32(_consts[141])))
S=int32(*_u8(a,uint32(B+5)))
T=int32(*_u8(a,uint32(S)+uint32(_consts[141])))
l=R+(k+T)
n=b+2
default:Y=int32(*_u8(a,uint32(int32(int64(b)+int64(int32(3)<<(uint(c)%32)))+12)))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[141])))
aa=int32(*_u8(a,uint32(int32(int64(b)+int64(y))+8)))
ab=int32(*_u8(a,uint32(aa)+uint32(_consts[141])))
l=Z+(k+ab)
n=int32(int64(b)+int64(int32(4)<<(uint(c)%32)))+16
case 2:U=int32(*_u8(a,uint32(b)+3))
V=int32(*_u8(a,uint32(U)+uint32(_consts[141])))
W=int32(*_u8(a,uint32(b)+2))
X=int32(*_u8(a,uint32(W)+uint32(_consts[141])))
l=V+(k+X)
n=b+4
}
o=0
if d|l4==o{e=o
}else{C=4
ac=int32(*_u8(a,uint32(n)))
ad=int32(*_u8(a,uint32(ac)+uint32(_consts[141])))
D=1
E=int32(uint32(l+ad+D)>>(uint(D)%32))
if uint32(C)<=uint32(E){g=C
}else{g=E
}
switch l4{case 0:ae= *_i32(a,uint32(l3<<(uint(x)%32))+uint32(_consts[142]))
af=int32(*_u8(a,uint32(ae+d)))
e=g+af
case 1:ag= *_i32(a,uint32(A)+uint32(_consts[143]))
e=ag+g
case 2:ah= *_i32(a,uint32(d&int32(int64(z<<(uint(c)%32))^int64(z))<<2)+uint32(_consts[143]))
e=ah+g
default:e=o
}
}
}
*_u8(a,uint32(d+l5))=uint8(e)
F=1
h=h+2
i=i-F
j=j-F
continue
}
break
break
}
return
}
func Fn29903(m*base.Module,l0 int32){a:=m.M
var t,b,c,u,d,v,e,w,f,x,g,y,h,z,i,A int64
var j,B,k,C,l,D,n,E,o,F,p,G,q,H,r,I int64
var s int64
t=int64(*_u8(a,uint32(l0)+31))
b=72340172838076673
c=t*b
*_i64(a,uint32(l0)+32)=c
*_i64(a,uint32(l0)+40)=c
u=int64(*_u8(a,uint32(l0)+63))
d=u*b
*_i64(a,uint32(l0)+64)=d
*_i64(a,uint32(l0)+72)=d
v=int64(*_u8(a,uint32(l0)+95))
e=v*b
*_i64(a,uint32(l0)+96)=e
*_i64(a,uint32(l0)+104)=e
w=int64(*_u8(a,uint32(l0)+127))
f=w*b
*_i64(a,uint32(l0)+128)=f
*_i64(a,uint32(l0)+136)=f
x=int64(*_u8(a,uint32(l0)+159))
g=x*b
*_i64(a,uint32(l0)+168)=g
*_i64(a,uint32(l0)+160)=g
y=int64(*_u8(a,uint32(l0-1)))
h=y*b
*_i64(a,uint32(l0))=h
*_i64(a,uint32(l0)+8)=h
z=int64(*_u8(a,uint32(l0)+191))
i=z*b
*_i64(a,uint32(l0)+200)=i
*_i64(a,uint32(l0)+192)=i
A=int64(*_u8(a,uint32(l0)+223))
j=A*b
*_i64(a,uint32(l0)+232)=j
*_i64(a,uint32(l0)+224)=j
B=int64(*_u8(a,uint32(l0)+255))
k=B*b
*_i64(a,uint32(l0)+264)=k
*_i64(a,uint32(l0)+256)=k
C=int64(*_u8(a,uint32(l0)+287))
l=C*b
*_i64(a,uint32(l0)+296)=l
*_i64(a,uint32(l0)+288)=l
D=int64(*_u8(a,uint32(l0)+319))
n=D*b
*_i64(a,uint32(l0)+328)=n
*_i64(a,uint32(l0)+320)=n
E=int64(*_u8(a,uint32(l0)+351))
o=E*b
*_i64(a,uint32(l0)+360)=o
*_i64(a,uint32(l0)+352)=o
F=int64(*_u8(a,uint32(l0)+383))
p=F*b
*_i64(a,uint32(l0)+392)=p
*_i64(a,uint32(l0)+384)=p
G=int64(*_u8(a,uint32(l0)+415))
q=G*b
*_i64(a,uint32(l0)+424)=q
*_i64(a,uint32(l0)+416)=q
H=int64(*_u8(a,uint32(l0)+447))
r=H*b
*_i64(a,uint32(l0)+456)=r
*_i64(a,uint32(l0)+448)=r
I=int64(*_u8(a,uint32(l0)+479))
s=I*b
*_i64(a,uint32(l0)+488)=s
*_i64(a,uint32(l0)+480)=s
return
}
func Fn30013(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)float64{j:=m.M
var b,c,H,I,J,d,k,K,L,N,O,P,Q,R,S,T int64
var a,U,V,W,e,X,Y,l,Z,f,aa,ab,ac,ad,ae,n int32
var g,o,p,q,r,s,t,u,v,ax,af,h,w,ag,ah,ai int32
var aj,ak,al,ay,x,y,am,an,ao,z,ap,aq,ar,as,at,au int32
var av,A,B,C,D,E,F,i,G int32
var aw float64
b=0
a=0
U=3
if l5<=U{V=U
}else{V=l5
}
W=3
e=V-W
X=l5+W
Y=l7-1
if X<Y{l=X
}else{l=Y
}
if l<e{c=b
i=a
H=b
I=b
J=b
d=0
}else{Z=3
if l4<=Z{f=Z
}else{f=l4
}
aa=3
ab=f-aa
ac=2
ad=l4+aa
ae=l6-1
if ad<ae{n=ad
}else{n=ae
}
g=e
o=a
p=l0+l1*e
q=l2+l3*e
r=a
s=a
t=a
u=a
v=a
for{if ab<=n{ax= *(*int32)(unsafe.Add(j,uint32((g-l5)<<2)+uint32(_consts[144])))
af=n-f+4
h=ab
w=f<<(uint(ac)%32)-l4<<(uint(ac)%32)+25634288
ag=o
ah=r
ai=s
aj=t
ak=u
al=v
for{ay= *(*int32)(unsafe.Add(j,uint32(w)))
x=ax*ay
y=int32(*(*uint8)(unsafe.Add(j,uint32(h+q))))
am=x*y
an=am+ak
ao=int32(*(*uint8)(unsafe.Add(j,uint32(h+p))))
z=x*ao
ap=z+al
aq=y*am+ah
ar=z*y+ai
as=z*ao+aj
at=1
au=x+ag
av=af-at
if av!=0{af=av
h=h+at
w=w+4
ag=au
ah=aq
ai=ar
aj=as
ak=an
al=ap
continue
}
break
break
}
A=au
B=aq
C=ar
D=as
E=an
F=ap
}else{A=o
B=r
C=s
D=t
E=u
F=v
}
if g<l{g=g+1
o=A
p=l1+p
q=l3+q
r=B
s=C
t=D
u=E
v=F
continue
}
break
break
}
c=base.I64_extend_i32_u(E)
i=A
H=base.I64_extend_i32_u(D)
I=base.I64_extend_i32_u(C)
J=base.I64_extend_i32_u(B)
d=base.I64_extend_i32_u(F)
}
k=c*c+d*d
G=i*i
if uint64(base.I64_extend_i32_u(G<<6))<=uint64(k){K=base.I64_extend_i32_u(i)
L=c*d
N=I*K-L
O=0
if O<N{P=N
}else{P=O
}
Q=1
R=base.I64_extend_i32_u(G*60)
S=8
T=base.I64_extend_i32_u(G*20)
aw=base.F64_div(base.F64_convert_i64_u(int64(uint64(P<<(uint(Q)%64)+R)>>(uint(S)%64))*(L<<(uint(Q)%64)+T)),base.F64_convert_i64_u((T+k)*int64(uint64(R-k+(H+J)*K)>>(uint(S)%64))))
}else{aw=float64(1)
}
return aw
}
func Fn30511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,G,H,h,i,I,J,K,L,N,O,P,Q,b int32
var e,j,R,k,S,T,U,l,V,W,X,Y,n,o,p,c int32
var f,q,d,r,s,Z,t,aa,u,ab,ac,ad,v,ae,af,ag int32
var g,w,ah,x,y,ai,aj,ak,z,al,am,A,an,B,C,ao int32
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
m.G0=F-32
G= *_i32(a,uint32(l0)+320)
H= *_i32(a,uint32(l0)+428)
e:h= *_i32(a,uint32(l0)+144)
i= *_i32(a,uint32(l0)+152)
if i<=h{goto f
}
g:K= *_i32(a,uint32(l0)+436)
L= *_i32(a,uint32(K))
N=m.T0[L].(func(*base.Module,int32)int32)(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if N!=0{goto e
}
C=0
h:ao=m.G0
m.G0=ao+32
return C
d:base.Wasm_trap_unreachable()
for{}
c:P= *_i32(a,uint32(l0)+36)
if 0<P{goto i
}
j:am= *_i32(a,uint32(l0)+156)
A=am+1
*_i32(a,uint32(l0)+156)=A
an= *_i32(a,uint32(l0)+320)
if uint32(A)<uint32(an){goto k
}
B=4
l:C=B
goto h
f:if h!=i{goto c
}
I= *_i32(a,uint32(l0)+148)
J= *_i32(a,uint32(l0)+156)
if uint32(J)<uint32(I){goto c
}
goto g
b:return 0
i:Q= *_i32(a,uint32(l0)+216)
b=Q
e=0
m:j=e<<2
R= *_i32(a,uint32(H+136+j))
k= *_i32(a,uint32(b)+12)
S= *_i32(a,uint32(l0)+156)
T= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(T)+28)
l=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,R,k*S,k,0)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
W= *_i32(a,uint32(l0)+156)
if uint32(W)<uint32(G-1){goto n
}
Y= *_i32(a,uint32(b)+32)
n= *_i32(a,uint32(b)+12)
o=base.I32_rem_u_s(Y,n)
if o!=0{goto o
}
p=n
p:c=p
q:if c<=0{goto a
}
f=l1+j
q=0
if c!=1{goto r
}
w=q
s:ah= *_i32(a,uint32(b)+28)
x=ah<<1
if x==0{goto a
}
y=w<<2
ai= *_i32(a,uint32(f))
aj= *_i32(a,uint32(y+ai))
ak= *_i32(a,uint32(y+l))
base.MemoryCopy(m,aj,ak,x)
a:z=e+1
al= *_i32(a,uint32(l0)+36)
if z<al{b=b+84
e=z
goto m
}
goto j
n:X= *_i32(a,uint32(b)+12)
c=X
goto q
o:p=o
goto p
r:d=4
r=q
t:s=d+l
Z= *_i32(a,uint32(b)+28)
t=Z<<1
if t!=0{goto u
}
v:ad= *_i32(a,uint32(b)+28)
v=ad<<1
if v!=0{goto w
}
x:g=r+2
if c&2147483646!=g{d=d+8
r=g
goto t
}
if c&1==0{goto a
}
w=g
goto s
u:aa= *_i32(a,uint32(f))
u=4
ab= *_i32(a,uint32(aa+d-u))
ac= *_i32(a,uint32(s-u))
base.MemoryCopy(m,ab,ac,t)
goto v
w:ae= *_i32(a,uint32(f))
af= *_i32(a,uint32(ae+d))
ag= *_i32(a,uint32(s))
base.MemoryCopy(m,af,ag,v)
goto x
k:B=3
goto l
}
func Fn30553(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,T,p,U,q,V,r,s,c,f,t,u,v,w,x,y int32
var b,g,j,k,z,W,h,A,X,Y,B,Z,aa,ab,C,l int32
var ac,d,D,ad,E,ae,F,n,af,ag,ah,G,H,I,J,K int32
var ai,e,L,N,O,P,aj,Q,R,ak,al,S,am,an,o,ao int32
var ap,aq,ar,as int32
i=l2<<2
T= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(i+T))
U= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(U+i))
V= *_i32(a,uint32(l1))
r= *_i32(a,uint32(V+i))
s= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
f= *_i32(a,uint32(l0)+452)
t= *_i32(a,uint32(f)+52)
u= *_i32(a,uint32(f)+48)
v= *_i32(a,uint32(f)+44)
w= *_i32(a,uint32(f)+40)
x= *_i32(a,uint32(l0)+112)
y=int32(uint32(x)>>1)
if y!=0{b=s
g=r
j=q
k=p
z=y
for{W=int32(*_u8(a,uint32(j)))
h=2
A=W<<(uint(h)%32)
X= *_i32(a,uint32(v+A))
Y=int32(*_u8(a,uint32(k)))
B=Y<<(uint(h)%32)
Z= *_i32(a,uint32(u+B))
aa= *_i32(a,uint32(A+t))
ab= *_i32(a,uint32(B+w))
C=c+ab
l=int32(*_u8(a,uint32(g)))
ac=int32(*_u8(a,uint32(C+l)))
*_u8(a,uint32(b))=uint8(ac)
d=1
D=c+(Z+aa)>>16
ad=int32(*_u8(a,uint32(l+D)))
*_u8(a,uint32(b+d))=uint8(ad)
E=c+X
ae=int32(*_u8(a,uint32(l+E)))
F=255
*_u8(a,uint32(b+3))=uint8(F)
*_u8(a,uint32(b+h))=uint8(ae)
n=int32(*_u8(a,uint32(g+d)))
af=int32(*_u8(a,uint32(C+n)))
*_u8(a,uint32(b+4))=uint8(af)
ag=int32(*_u8(a,uint32(n+D)))
*_u8(a,uint32(b+5))=uint8(ag)
ah=int32(*_u8(a,uint32(n+E)))
*_u8(a,uint32(b+7))=uint8(F)
*_u8(a,uint32(b+6))=uint8(ah)
G=g+h
H=b+8
I=k+d
J=j+d
K=z-d
if K!=0{b=H
g=G
j=J
k=I
z=K
continue
}
break
break
}
ai= *_i32(a,uint32(l0)+112)
e=H
L=G
N=J
O=I
P=ai
}else{e=s
L=r
N=q
O=p
P=x
}
if P&1!=0{aj=int32(*_u8(a,uint32(N)))
Q=2
R=aj<<(uint(Q)%32)
ak= *_i32(a,uint32(v+R))
al=int32(*_u8(a,uint32(O)))
S=al<<(uint(Q)%32)
am= *_i32(a,uint32(u+S))
an= *_i32(a,uint32(R+t))
o=int32(*_u8(a,uint32(L)))
ao= *_i32(a,uint32(S+w))
ap=int32(*_u8(a,uint32(o+(c+ao))))
*_u8(a,uint32(e))=uint8(ap)
aq=int32(*_u8(a,uint32(o+(c+(an+am)>>16))))
*_u8(a,uint32(e)+1)=uint8(aq)
ar=int32(*_u8(a,uint32(o+(c+ak))))
as=255
*_u8(a,uint32(e)+3)=uint8(as)
*_u8(a,uint32(e)+2)=uint8(ar)
}else{}
return
}
func Fn30555(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,T,p,U,q,V,r,s,c,f,t,u,v,w,x,y int32
var b,g,j,k,z,W,h,A,X,Y,B,Z,aa,ab,C,l int32
var ac,d,D,ad,E,ae,F,n,af,ag,ah,G,H,I,J,K int32
var ai,e,L,N,O,P,aj,Q,R,ak,al,S,am,an,o,ao int32
var ap,aq,ar,as int32
i=l2<<2
T= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(i+T))
U= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(U+i))
V= *_i32(a,uint32(l1))
r= *_i32(a,uint32(V+i))
s= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
f= *_i32(a,uint32(l0)+452)
t= *_i32(a,uint32(f)+52)
u= *_i32(a,uint32(f)+48)
v= *_i32(a,uint32(f)+44)
w= *_i32(a,uint32(f)+40)
x= *_i32(a,uint32(l0)+112)
y=int32(uint32(x)>>1)
if y!=0{b=s
g=r
j=q
k=p
z=y
for{W=int32(*_u8(a,uint32(j)))
h=2
A=W<<(uint(h)%32)
X= *_i32(a,uint32(v+A))
Y=int32(*_u8(a,uint32(k)))
B=Y<<(uint(h)%32)
Z= *_i32(a,uint32(u+B))
aa= *_i32(a,uint32(A+t))
ab= *_i32(a,uint32(B+w))
C=c+ab
l=int32(*_u8(a,uint32(g)))
ac=int32(*_u8(a,uint32(C+l)))
*_u8(a,uint32(b+h))=uint8(ac)
d=1
D=c+(Z+aa)>>16
ad=int32(*_u8(a,uint32(l+D)))
*_u8(a,uint32(b+d))=uint8(ad)
E=c+X
ae=int32(*_u8(a,uint32(l+E)))
F=255
*_u8(a,uint32(b+3))=uint8(F)
*_u8(a,uint32(b))=uint8(ae)
n=int32(*_u8(a,uint32(g+d)))
af=int32(*_u8(a,uint32(C+n)))
*_u8(a,uint32(b+6))=uint8(af)
ag=int32(*_u8(a,uint32(n+D)))
*_u8(a,uint32(b+5))=uint8(ag)
ah=int32(*_u8(a,uint32(n+E)))
*_u8(a,uint32(b+7))=uint8(F)
*_u8(a,uint32(b+4))=uint8(ah)
G=g+h
H=b+8
I=k+d
J=j+d
K=z-d
if K!=0{b=H
g=G
j=J
k=I
z=K
continue
}
break
break
}
ai= *_i32(a,uint32(l0)+112)
e=H
L=G
N=J
O=I
P=ai
}else{e=s
L=r
N=q
O=p
P=x
}
if P&1!=0{aj=int32(*_u8(a,uint32(N)))
Q=2
R=aj<<(uint(Q)%32)
ak= *_i32(a,uint32(v+R))
al=int32(*_u8(a,uint32(O)))
S=al<<(uint(Q)%32)
am= *_i32(a,uint32(u+S))
an= *_i32(a,uint32(R+t))
o=int32(*_u8(a,uint32(L)))
ao= *_i32(a,uint32(S+w))
ap=int32(*_u8(a,uint32(o+(c+ao))))
*_u8(a,uint32(e)+2)=uint8(ap)
aq=int32(*_u8(a,uint32(o+(c+(an+am)>>16))))
*_u8(a,uint32(e)+1)=uint8(aq)
ar=int32(*_u8(a,uint32(o+(c+ak))))
as=255
*_u8(a,uint32(e)+3)=uint8(as)
*_u8(a,uint32(e))=uint8(ar)
}else{}
return
}
func Fn30556(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,T,p,U,q,V,r,s,c,f,t,u,v,w,x,y int32
var b,g,j,k,z,W,h,A,X,Y,B,Z,aa,ab,C,l int32
var ac,D,ad,E,ae,F,d,n,af,ag,ah,G,H,I,J,K int32
var ai,e,L,N,O,P,aj,Q,R,ak,al,S,am,an,o,ao int32
var ap,aq,ar,as int32
i=l2<<2
T= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(i+T))
U= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(U+i))
V= *_i32(a,uint32(l1))
r= *_i32(a,uint32(V+i))
s= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
f= *_i32(a,uint32(l0)+452)
t= *_i32(a,uint32(f)+52)
u= *_i32(a,uint32(f)+48)
v= *_i32(a,uint32(f)+44)
w= *_i32(a,uint32(f)+40)
x= *_i32(a,uint32(l0)+112)
y=int32(uint32(x)>>1)
if y!=0{b=s
g=r
j=q
k=p
z=y
for{W=int32(*_u8(a,uint32(j)))
h=2
A=W<<(uint(h)%32)
X= *_i32(a,uint32(v+A))
Y=int32(*_u8(a,uint32(k)))
B=Y<<(uint(h)%32)
Z= *_i32(a,uint32(u+B))
aa= *_i32(a,uint32(A+t))
ab= *_i32(a,uint32(B+w))
C=c+ab
l=int32(*_u8(a,uint32(g)))
ac=int32(*_u8(a,uint32(C+l)))
*_u8(a,uint32(b+3))=uint8(ac)
D=c+(Z+aa)>>16
ad=int32(*_u8(a,uint32(l+D)))
*_u8(a,uint32(b+h))=uint8(ad)
E=c+X
ae=int32(*_u8(a,uint32(l+E)))
F=255
*_u8(a,uint32(b))=uint8(F)
d=1
*_u8(a,uint32(b+d))=uint8(ae)
n=int32(*_u8(a,uint32(g+d)))
af=int32(*_u8(a,uint32(C+n)))
*_u8(a,uint32(b+7))=uint8(af)
ag=int32(*_u8(a,uint32(n+D)))
*_u8(a,uint32(b+6))=uint8(ag)
ah=int32(*_u8(a,uint32(n+E)))
*_u8(a,uint32(b+4))=uint8(F)
*_u8(a,uint32(b+5))=uint8(ah)
G=g+h
H=b+8
I=k+d
J=j+d
K=z-d
if K!=0{b=H
g=G
j=J
k=I
z=K
continue
}
break
break
}
ai= *_i32(a,uint32(l0)+112)
e=H
L=G
N=J
O=I
P=ai
}else{e=s
L=r
N=q
O=p
P=x
}
if P&1!=0{aj=int32(*_u8(a,uint32(N)))
Q=2
R=aj<<(uint(Q)%32)
ak= *_i32(a,uint32(v+R))
al=int32(*_u8(a,uint32(O)))
S=al<<(uint(Q)%32)
am= *_i32(a,uint32(u+S))
an= *_i32(a,uint32(R+t))
o=int32(*_u8(a,uint32(L)))
ao= *_i32(a,uint32(S+w))
ap=int32(*_u8(a,uint32(o+(c+ao))))
*_u8(a,uint32(e)+3)=uint8(ap)
aq=int32(*_u8(a,uint32(o+(c+(an+am)>>16))))
*_u8(a,uint32(e)+2)=uint8(aq)
ar=int32(*_u8(a,uint32(o+(c+ak))))
as=255
*_u8(a,uint32(e))=uint8(as)
*_u8(a,uint32(e)+1)=uint8(ar)
}else{}
return
}
func Fn30557(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var i,T,p,U,q,V,r,s,c,f,t,u,v,w,x,y int32
var b,g,j,k,z,W,h,A,X,Y,B,Z,aa,d,ab,C int32
var l,ac,D,ad,E,ae,F,n,af,ag,ah,G,H,I,J,K int32
var ai,e,L,N,O,P,aj,Q,R,ak,al,S,am,an,o,ao int32
var ap,aq,ar,as int32
i=l2<<2
T= *_i32(a,uint32(l1)+8)
p= *_i32(a,uint32(i+T))
U= *_i32(a,uint32(l1)+4)
q= *_i32(a,uint32(U+i))
V= *_i32(a,uint32(l1))
r= *_i32(a,uint32(V+i))
s= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
f= *_i32(a,uint32(l0)+452)
t= *_i32(a,uint32(f)+52)
u= *_i32(a,uint32(f)+48)
v= *_i32(a,uint32(f)+44)
w= *_i32(a,uint32(f)+40)
x= *_i32(a,uint32(l0)+112)
y=int32(uint32(x)>>1)
if y!=0{b=s
g=r
j=q
k=p
z=y
for{W=int32(*_u8(a,uint32(j)))
h=2
A=W<<(uint(h)%32)
X= *_i32(a,uint32(v+A))
Y=int32(*_u8(a,uint32(k)))
B=Y<<(uint(h)%32)
Z= *_i32(a,uint32(u+B))
aa= *_i32(a,uint32(A+t))
d=1
ab= *_i32(a,uint32(B+w))
C=c+ab
l=int32(*_u8(a,uint32(g)))
ac=int32(*_u8(a,uint32(C+l)))
*_u8(a,uint32(b+d))=uint8(ac)
D=c+(Z+aa)>>16
ad=int32(*_u8(a,uint32(l+D)))
*_u8(a,uint32(b+h))=uint8(ad)
E=c+X
ae=int32(*_u8(a,uint32(l+E)))
F=255
*_u8(a,uint32(b))=uint8(F)
*_u8(a,uint32(b+3))=uint8(ae)
n=int32(*_u8(a,uint32(g+d)))
af=int32(*_u8(a,uint32(C+n)))
*_u8(a,uint32(b+5))=uint8(af)
ag=int32(*_u8(a,uint32(n+D)))
*_u8(a,uint32(b+6))=uint8(ag)
ah=int32(*_u8(a,uint32(n+E)))
*_u8(a,uint32(b+4))=uint8(F)
*_u8(a,uint32(b+7))=uint8(ah)
G=g+h
H=b+8
I=k+d
J=j+d
K=z-d
if K!=0{b=H
g=G
j=J
k=I
z=K
continue
}
break
break
}
ai= *_i32(a,uint32(l0)+112)
e=H
L=G
N=J
O=I
P=ai
}else{e=s
L=r
N=q
O=p
P=x
}
if P&1!=0{aj=int32(*_u8(a,uint32(N)))
Q=2
R=aj<<(uint(Q)%32)
ak= *_i32(a,uint32(v+R))
al=int32(*_u8(a,uint32(O)))
S=al<<(uint(Q)%32)
am= *_i32(a,uint32(u+S))
an= *_i32(a,uint32(R+t))
o=int32(*_u8(a,uint32(L)))
ao= *_i32(a,uint32(S+w))
ap=int32(*_u8(a,uint32(o+(c+ao))))
*_u8(a,uint32(e)+1)=uint8(ap)
aq=int32(*_u8(a,uint32(o+(c+(an+am)>>16))))
*_u8(a,uint32(e)+2)=uint8(aq)
ar=int32(*_u8(a,uint32(o+(c+ak))))
as=255
*_u8(a,uint32(e))=uint8(as)
*_u8(a,uint32(e)+3)=uint8(ar)
}else{}
return
}
func Fn30564(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,Z,s,aa,t,ab,u,v,b,e,w,x,y,z,A,B int32
var f,g,k,l,C,ac,c,D,ad,d,E,ae,n,af,ag,F int32
var ah,ai,o,G,aj,ak,H,al,am,p,an,h,I,ao,q,J int32
var ap,K,aq,ar,L,N,O,P,Q,R,S,T,U,as,i,r int32
var at,V,W,au,av,X,aw,ax,Y,ay,az,aA,aB,aC int32
j=l2<<2
Z= *_i32(a,uint32(l1)+8)
s= *_i32(a,uint32(j+Z))
aa= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(aa+j))
ab= *_i32(a,uint32(l1))
u= *_i32(a,uint32(ab+j))
v= *_i32(a,uint32(l3))
b= *_i32(a,uint32(l0)+324)
e= *_i32(a,uint32(l0)+452)
w= *_i32(a,uint32(e)+52)
x= *_i32(a,uint32(e)+48)
y= *_i32(a,uint32(e)+44)
z= *_i32(a,uint32(e)+40)
A= *_i32(a,uint32(l0)+112)
B=int32(uint32(A)>>1)
if B!=0{f=u
g=v
k=s
l=t
C=B
for{ac=int32(*_i16(a,uint32(l)))
c=2
D=ac<<(uint(c)%32)
ad= *_i32(a,uint32(y+D))
d=1
E=b+ad<<(uint(d)%32)
ae=int32(*_i16(a,uint32(f+c)))
n=ae<<(uint(d)%32)
af=int32(*_i16(a,uint32(E+n)))
ag=int32(*_i16(a,uint32(k)))
F=ag<<(uint(c)%32)
ah= *_i32(a,uint32(x+F))
ai= *_i32(a,uint32(D+w))
o=16
G=b+(ah+ai)>>(uint(o)%32)<<(uint(d)%32)
aj=int32(*_u16(a,uint32(G+n)))
ak= *_i32(a,uint32(F+z))
H=b+ak<<(uint(d)%32)
al=int32(*_u16(a,uint32(H+n)))
am=int32(*_i16(a,uint32(f)))
p=am<<(uint(d)%32)
an=int32(*_u16(a,uint32(G+p)))
h=3
I=2016
ao=int32(*_u16(a,uint32(p+H)))
q=8
J=63488
ap=int32(*_i16(a,uint32(p+E)))
K=int32(uint32(ap)>>(uint(h)%32))
aq=an<<(uint(h)%32)&I|ao<<(uint(q)%32)&J|K
*_u16(a,uint32(g))=uint16(aq)
ar=int32(uint32((aj<<(uint(h)%32)&I|al<<(uint(q)%32)&J|int32(uint32(af)>>(uint(h)%32)))<<(uint(o)%32)|K)>>(uint(o)%32))
*_u16(a,uint32(g+c))=uint16(ar)
L=f+4
N=g+q
O=k+c
P=l+c
Q=C-d
if Q!=0{f=L
g=N
k=O
l=P
C=Q
continue
}
break
break
}
R=L
S=N
T=O
U=P
}else{R=u
S=v
T=s
U=t
}
if A&1!=0{as=int32(*_i16(a,uint32(R)))
i=1
r=as<<(uint(i)%32)
at=int32(*_i16(a,uint32(T)))
V=2
W=at<<(uint(V)%32)
au= *_i32(a,uint32(x+W))
av=int32(*_i16(a,uint32(U)))
X=av<<(uint(V)%32)
aw= *_i32(a,uint32(w+X))
ax=int32(*_u16(a,uint32(r+(b+(au+aw)>>16<<(uint(i)%32)))))
Y=3
ay= *_i32(a,uint32(W+z))
az=int32(*_u16(a,uint32(b+ay<<(uint(i)%32)+r)))
aA= *_i32(a,uint32(X+y))
aB=int32(*_i16(a,uint32(b+aA<<(uint(i)%32)+r)))
aC=ax<<(uint(Y)%32)&2016|az<<8&63488|int32(uint32(aB)>>(uint(Y)%32))
*_u16(a,uint32(S))=uint16(aC)
}else{}
return
}
func Fn30791(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,q,r,e,G,l,n,o,H,s,t,c,b,I,J,u int32
var v,d,K,w,x,L,N,O,P,g,h,Q,R,y,p,z int32
var S,A,B,T,f,U,i,C,j,D,V,W,X,Y,E,Z int32
var aa,ab,F int32
if l0==0{goto f
}
if l1==0{goto c
}
k= *_i32(a,uint32(l0)+16)
if k==0{goto c
}
q=l0+20
r=q+k<<2
e=q
g:G= *_i32(a,uint32(e))
if l1==G{goto h
}
F=e+4
if uint32(F)<uint32(r){e=F
goto g
}
c:return
f:return
h: *_i32(a,uint32(l0)+16)=k-1
l=r-4
if uint32(e)<uint32(l){goto i
}
j:s=0
*_i32(a,uint32(l))=s
t= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l1))
b= *_i32(a,uint32(l1)+4)
if b==s{f=c
goto b
}
I= *_i32(a,uint32(b)+160)
if l1==I{goto k
}
l:J=int32(*_u8(a,uint32(c)))
if J&2==0{f=c
goto b
}
u= *_i32(a,uint32(b)+148)
if u==0{f=c
goto b
}
v= *_i32(a,uint32(b))
d=u
m:K= *_i32(a,uint32(d)+8)
if K==l1{goto n
}
w= *_i32(a,uint32(d)+4)
if w!=0{d=w
goto m
}
f=c
b:U=int32(*_u8(a,uint32(f)))
if U&1==0{goto d
}
i= *_i32(a,uint32(l1)+8)
if i==0{goto d
}
C= *_i32(a,uint32(l1)+16)
if C!=0{goto o
}
p: *_i64(a,uint32(l1)+16)=0
d:E= *_i32(a,uint32(c)+28)
if E!=0{goto q
}
e:aa= *_i32(a,uint32(t)+8)
m.T0[aa].(func(*base.Module,int32,int32))(m,t,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
i:n=e
r:o=n+4
H= *_i32(a,uint32(o))
*_i32(a,uint32(n))=H
if uint32(o)<uint32(l){n=o
goto r
}
goto j
k: *_i32(a,uint32(b)+160)=0
goto l
n:x= *_i32(a,uint32(l1)+52)
if x!=0{goto s
}
t:g= *_i32(a,uint32(d)+4)
h= *_i32(a,uint32(d))
if h!=0{goto u
}
*_i32(a,uint32(b)+148)=g
v:if g!=0{goto w
}
*_i32(a,uint32(b)+152)=h
x:Q= *_i32(a,uint32(v)+8)
m.T0[Q].(func(*base.Module,int32,int32))(m,v,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
y= *_i32(a,uint32(b)+148)
if y!=0{goto y
}
z:B=0
A: *_i32(a,uint32(b)+156)=B
T= *_i32(a,uint32(l1))
f=T
goto b
s:L= *_i32(a,uint32(l1)+12)
N= *_i32(a,uint32(L)+56)
O= *_i32(a,uint32(N)+20)
m.T0[O].(func(*base.Module,int32))(m,x)
a=m.M
P=m.ExcPending
if P==0{goto t
}
a:return
u: *_i32(a,uint32(h)+4)=g
goto v
w: *_i32(a,uint32(g))=h
goto x
y:p=y
B:z= *_i32(a,uint32(p)+8)
S= *_i32(a,uint32(z)+16)
if S==1869968492{B=z
goto A
}
A= *_i32(a,uint32(p)+4)
if A!=0{p=A
goto B
}
goto z
o:j=C
C:D= *_i32(a,uint32(j)+4)
V= *_i32(a,uint32(j)+8)
Fn30773(m,i,V,l1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(i)+8)
m.T0[X].(func(*base.Module,int32,int32))(m,i,j)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if D!=0{j=D
goto C
}
goto p
q:m.T0[E].(func(*base.Module,int32))(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto e
goto e
}
func Fn30915(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,t,u,U,V,c,W,v,w,X,j,x,Y,b,Z,y int32
var z,A,f,B,g,h,aa,k,ab,C,ac,D,ad,l,E,F int32
var n,o,G,ae,H,I,J,af,K,d,e,L,N,ag,O,ah int32
var ai,aj,P,p,Q,R,q,r,S,ak,T,s int32
i=0
t= *_i32(a,uint32(l0)+784)
if t==i{goto d
}
c=t
e:W= *_i32(a,uint32(c)+4)
if W==0{goto f
}
g:j= *_i32(a,uint32(c))
if uint32(j)<uint32(l1){goto h
}
b=l1
i:Z=int32(*_u8(a,uint32(l0)+781))
if Z!=0{goto j
}
if b==0{goto a
}
J=b&3
af= *_i32(a,uint32(c)+12)
K= *_i32(a,uint32(af)+12)
if 4<=uint32(b){goto k
}
Q=K
R=i
l:q=Q+8
r=l2+R<<2
S=J
m:ak= *_i32(a,uint32(q))
*_i32(a,uint32(r))=ak
T=S-1
if T!=0{q=q+24
r=r+4
S=T
goto m
}
a:s=0
b:return s
d:u=Fn30911(m,l0,0)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
if u!=0{s=u
goto b
}
V= *_i32(a,uint32(l0)+784)
c=V
goto e
c:return 0
f:v=0
w=Fn30909(m,l0,v,v,1)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
if w!=0{s=w
goto b
}
goto g
h:x=(l1-j)<<2
if x!=0{goto n
}
o:Y= *_i32(a,uint32(c))
b=Y
goto i
n:base.MemoryFill(m,l2+j<<2,int32(0),x)
goto o
j:if b==0{goto a
}
y=b&3
z= *_i32(a,uint32(c)+4)
A=0
if 4<=uint32(b){goto p
}
E=A
q:F=E<<2
n=z+F
o=F+l2
G=y
r:ae= *_i32(a,uint32(n))
*_i32(a,uint32(o))=ae
H=4
I=G-1
if I!=0{n=n+H
o=o+H
G=I
goto r
}
goto a
p:f=0
B=A
s:g=f+l2
h=f+z
aa= *_i32(a,uint32(h))
*_i32(a,uint32(g))=aa
k=4
ab= *_i32(a,uint32(h+k))
*_i32(a,uint32(g+k))=ab
C=8
ac= *_i32(a,uint32(h+C))
*_i32(a,uint32(g+C))=ac
D=12
ad= *_i32(a,uint32(h+D))
*_i32(a,uint32(g+D))=ad
l=B+k
if b&-4!=l{f=f+16
B=l
goto s
}
if y==0{goto a
}
E=l
goto q
k:d=K
e=l2
L=i
t:N=8
ag= *_i32(a,uint32(d+N))
*_i32(a,uint32(e))=ag
O=4
ah= *_i32(a,uint32(d+32))
*_i32(a,uint32(e+O))=ah
ai= *_i32(a,uint32(d+56))
*_i32(a,uint32(e+N))=ai
aj= *_i32(a,uint32(d+80))
*_i32(a,uint32(e+12))=aj
P=d+96
p=L+O
if b&-4!=p{d=P
e=e+16
L=p
goto t
}
if J==0{goto a
}
Q=P
R=p
goto l
}
func Fn31002(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,x,b,e,y,z,A,f,B,g,h,V,o,W,C,X int32
var D,Y,p,E,F,q,r,G,Z,H,I,i,c,J,K,j int32
var L,k,l,aa,s,ab,N,ac,O,ad,t,P,Q,u,v,R int32
var ae,S,T,w,U,af,n int32
d=0
x=6
b= *_i32(a,uint32(l0)+532)
if b==d{n=x
goto a
}
if l1!=0{goto c
}
if l2!=0{goto c
}
e= *_i32(a,uint32(b))
if e==0{goto b
}
y=e&3
z= *_i32(a,uint32(b)+136)
A= *_i32(a,uint32(b)+140)
if 4<=uint32(e){goto e
}
E=d
f:F=E<<2
q=A+F
r=z+F
G=y
g:Z= *_i32(a,uint32(q))
*_i32(a,uint32(r))=Z
H=4
I=G-1
if I!=0{q=q+H
r=r+H
G=I
goto g
}
b:return 0
a:return n
c:if l2==0{n=x
goto a
}
i= *_i32(a,uint32(b))
if uint32(l1)<uint32(i){goto h
}
c=i
i:if c==0{goto d
}
J=c&3
K= *_i32(a,uint32(b)+136)
if 4<=uint32(c){goto j
}
P=d
k:Q=P<<2
u=l2+Q
v=Q+K
R=J
l:ae= *_i32(a,uint32(u))
*_i32(a,uint32(v))=ae
S=4
T=R-1
if T!=0{u=u+S
v=v+S
R=T
goto l
}
d:if uint32(i)<=uint32(l1){goto b
}
w=0
U=(i-c)<<2
if U==w{n=w
goto a
}
af= *_i32(a,uint32(b)+136)
base.MemoryFill(m,af+c<<2,int32(0),U)
n=w
goto a
e:f=0
B=d
m:g=f+z
h=f+A
V= *_i32(a,uint32(h))
*_i32(a,uint32(g))=V
o=4
W= *_i32(a,uint32(h+o))
*_i32(a,uint32(g+o))=W
C=8
X= *_i32(a,uint32(h+C))
*_i32(a,uint32(g+C))=X
D=12
Y= *_i32(a,uint32(h+D))
*_i32(a,uint32(g+D))=Y
p=B+o
if e&-4!=p{f=f+16
B=p
goto m
}
if y==0{goto b
}
E=p
goto f
h:c=l1
goto i
j:j=0
L=d
n:k=j+K
l=j+l2
aa= *_i32(a,uint32(l))
*_i32(a,uint32(k))=aa
s=4
ab= *_i32(a,uint32(l+s))
*_i32(a,uint32(k+s))=ab
N=8
ac= *_i32(a,uint32(l+N))
*_i32(a,uint32(k+N))=ac
O=12
ad= *_i32(a,uint32(l+O))
*_i32(a,uint32(k+O))=ad
t=L+s
if c&-4!=t{j=j+16
L=t
goto n
}
if J==0{goto d
}
P=t
goto k
}
func Fn31078(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,v,b,w,x,d,j,k,y,z,f,l,A,n,B,o int32
var p,C,D,E,F,q,G,H,r,I,J,K,s,L,N,O int32
var P,g,t,Q,u,R,c,S,T,U,V,W,h int32
var i int64
e=0
v=m.G0
b=v-48
m.G0=b
*_i32(a,uint32(l1)+556)=l0
*_u8(a,uint32(l1)+553)=uint8(e)
w= *_i32(a,uint32(l1)+112)
if w==e{h=e
goto c
}
x= *_i32(a,uint32(l1)+116)
if x==0{h=e
goto c
}
d= *_i32(a,uint32(l0)+4)
j=l1+184
k=0
base.MemoryFill(m,j,k,int32(364))
*_i32(a,uint32(l1)+524)=3932
*_i32(a,uint32(l1)+516)= -1
*_i32(a,uint32(l1)+388)=1
*_i64(a,uint32(l1)+380)=30067367936
*_i32(a,uint32(l1)+584)=l3
*_i32(a,uint32(l1)+580)=l2
*_i32(a,uint32(l1)+548)=l1
y=int32(*_u8(a,uint32(l0)+32))
if y==k{goto d
}
z= *_i32(a,uint32(l0)+1552)
f=z+1
l=20480
e: *_i32(a,uint32(b)+36)=j
*_i32(a,uint32(b)+32)=l
A= *_i32(a,uint32(l1)+172)
*_i32(a,uint32(b)+40)=A
n= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+4)=n
B= *_i32(a,uint32(n))
i=0
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+24)=i
o=0
p=Fn30786(m,B,4,o,f,o,b+44)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+20)=p
D= *_i32(a,uint32(b)+44)
if D!=0{goto f
}
*_i32(a,uint32(b)+24)=p
*_i32(a,uint32(b)+28)=f
E= *_i32(a,uint32(l1)+112)
F= *_i32(a,uint32(l0)+12)
q=Fn30803(m,d,E+F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if q!=0{c=q
goto b
}
H= *_i32(a,uint32(l1)+116)
r=Fn30819(m,d,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if r!=0{c=r
goto b
}
J= *_i32(a,uint32(d)+32)
K= *_i32(a,uint32(d)+36)
s=Fn31079(m,b+4,J,K)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn30821(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if s!=0{c=s
goto b
}
O=int32(*_u8(a,uint32(l1)+184))
P=O&254
*_u8(a,uint32(l1)+184)=uint8(P)
g= *_i32(a,uint32(l1)+528)
if g<0{goto g
}
if g!=0{goto h
}
t=987654321
i: *_i32(a,uint32(l1)+528)=t
h:Q= *_i32(a,uint32(l1)+384)
if 1001<=uint32(Q){goto j
}
k:u=0
R= *_i32(a,uint32(l1)+388)
if uint32(R)<1001{c=u
goto b
}
*_i32(a,uint32(l1)+388)=1
c=u
b: *_i32(a,uint32(l1)+596)=0
S= *_i32(a,uint32(l1)+588)
*_i32(a,uint32(l1)+592)=S
T= *_i32(a,uint32(b)+4)
U= *_i32(a,uint32(T))
V= *_i32(a,uint32(b)+20)
Fn30730(m,U,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
h=c
c:m.G0=b+48
return h
d:f=97
l=8192
goto e
a:return 0
f:c=0
goto b
g:t=0-g
goto i
j: *_i32(a,uint32(l1)+384)=7
goto k
}
func Fn31236(m*base.Module,l0 int32){a:=m.M
var q,r,O,P,Q,e,g,b,s,h,t,i,u,j,f,v int32
var c,R,S,T,w,x,y,k,z,A,B,C,D,E,F,d int32
var l,G,n,H,U,I,J,K,L,o,p,N,V int32
q= *_i32(a,uint32(l0)+44)
r= *_i32(a,uint32(l0)+48)
if uint32(r)<=uint32(q){goto a
}
O= *_i32(a,uint32(l0)+36)
P= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0))
e=O+1
g=q
d:b=P+g*12
s=int32(*_u8(a,uint32(b)+17))
h=s<<16
t=int32(*_u8(a,uint32(b)+16))
i=t<<24
u=int32(*_u8(a,uint32(b)+18))
j=u<<8
f=int32(*_u8(a,uint32(b)+19))
v=h|i|j|f
if uint32(v)<uint32(e){goto e
}
c=v
f:R=int32(*_u8(a,uint32(b)+21))
S=int32(*_u8(a,uint32(b)+20))
T=int32(*_u8(a,uint32(b)+22))
w=R<<16|S<<24|T<<8
x=int32(*_u8(a,uint32(b)+23))
y=w|x
if uint32(y)<uint32(c){goto g
}
k=int32(*_u8(a,uint32(b)+27))
z=int32(*_u8(a,uint32(b)+26))
A=z<<8
B=int32(*_u8(a,uint32(b)+25))
C=B<<16
D=int32(*_u8(a,uint32(b)+24))
E=D<<24
F=c^ -1
d=0
l=F+(h+i+j+f)
h:if uint32(l)<uint32(k|(A|(C|E))){goto b
}
G=d+(E+c+C+A+k-f-j-h-i)
if G!=0{goto i
}
if d==F{goto a
}
n=1
H=d+n
if uint32(c+H-n)<uint32(y){d=H
l=l-n
goto h
}
p=w+x+1
c:N=g+1
if N!=r{e=p
g=N
goto d
}
a:V=0
*_u8(a,uint32(l0)+32)=uint8(V)
return
e:c=e
goto f
g:p=c
goto c
b:p=d+c
goto c
i:U= *_i32(a,uint32(Q)+16)
if uint32(U)<=uint32(G){goto b
}
*_i32(a,uint32(l0)+44)=g
I=u<<8
J=t<<24
K=s<<16
L=I|(J|K)|f
if uint32(L)<uint32(e){goto j
}
o=L
k: *_i32(a,uint32(l0)+36)=o+d
*_i32(a,uint32(l0)+40)=o+D<<24+B<<16+z<<8+k-f-I-K-J+d
return
j:o=e
goto k
}
func Fn31655(m*base.Module,l0 int32)int32{a:=m.M
var n,w,b,x,y,z,A,B,o,C,d,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,p,c,W int32
var X,Y,g,Z,aa,ab,ac,q,ad,ae,r,af,ag,h,j,ah int32
var ai,s,aj,ak,al,am,e,an,ao,ap,aq,ar,as,at,au,av int32
var aw,ax,ay,az,aA,aB,aC,aD,aE,t,f,i,aF,aG,u,v int32
var aH,aI,aJ,k,aK,aL,aM,l,aN,aO,aP int32
var aQ,aR int64
_=aa
n=0
w=m.G0
b=w-208
m.G0=b
*_i32(a,uint32(b)+204)=n
*_i32(a,uint32(b)+140)=l0
x=Fn37997(m,l0)
a=m.M
*_i32(a,uint32(b)+144)=x
aQ= *_i64(a,uint32(b)+140)
*_i64(a,uint32(b)+8)=aQ
Fn35319(m,b+148,b+8,b+204)
a=m.M
y=m.ExcPending
if y!=0{goto c
}
z= *_i32(a,uint32(b)+204)
if 0<z{l=n
goto d
}
*_i32(a,uint32(b)+80)=8
*_i32(a,uint32(b)+76)=25829667
aR= *_i64(a,uint32(b)+76)
*_i64(a,uint32(b))=aR
A= *_i32(a,uint32(b)+148)
Fn35300(m,b+84,A,b,b+204)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
o=0
C= *_i32(a,uint32(b)+204)
if C<=o{goto h
}
i: *_i32(a,uint32(b)+204)=0
W= *_i32(a,uint32(b)+148)
Fn34446(m,b+20,W,1,b+204)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
Y= *_i32(a,uint32(b)+204)
if Y<=0{goto j
}
v=o
k:aH=int32(*_u8(a,uint32(b)+28))
if aH!=0{goto l
}
m:k=v
n:aK=int32(*_u8(a,uint32(b)+92))
if aK==0{l=k
goto d
}
aL= *_i32(a,uint32(b)+84)
Fn34280(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
l=k
d:aN=int32(*_u8(a,uint32(b)+156))
if aN!=0{goto o
}
e:m.G0=b+208
return l
c:return 0
h:d= *_i32(a,uint32(b)+84)
D=Fn34287(m,d,25833292)
a=m.M
if D==0{goto p
}
E=Fn34287(m,d,8905990)
a=m.M
if E==0{goto q
}
F=Fn34287(m,d,8460865)
a=m.M
if F==0{goto r
}
G=Fn34287(m,d,9107744)
a=m.M
if G==0{goto s
}
H=Fn34287(m,d,8766385)
a=m.M
if H==0{goto t
}
I=Fn34287(m,d,8796923)
a=m.M
if I==0{goto u
}
J=Fn34287(m,d,9114130)
a=m.M
if J==0{goto v
}
K=Fn34287(m,d,8436115)
a=m.M
if K==0{goto w
}
L=Fn34287(m,d,8905932)
a=m.M
if L==0{goto x
}
N=Fn34287(m,d,8766600)
a=m.M
if N==0{goto y
}
O=Fn34287(m,d,9113292)
a=m.M
if O==0{goto z
}
P=Fn34287(m,d,9113940)
a=m.M
if P==0{goto A
}
Q=Fn34287(m,d,8779679)
a=m.M
if Q==0{goto B
}
R=Fn34287(m,d,9423714)
a=m.M
if R==0{goto C
}
S=Fn34287(m,d,8817723)
a=m.M
if S==0{goto D
}
T=Fn34287(m,d,9150156)
a=m.M
if T==0{goto E
}
U=Fn34287(m,d,9152365)
a=m.M
if U==0{goto F
}
V=Fn34287(m,d,9149731)
a=m.M
if V!=0{goto G
}
p=17
H:c=p
a:if c!= -1{k=c
goto n
}
goto i
p:c=0
goto a
q:c=1
goto a
r:c=2
goto a
s:c=3
goto a
t:c=4
goto a
u:c=5
goto a
v:c=6
goto a
w:c=7
goto a
x:c=8
goto a
y:c=9
goto a
z:c=10
goto a
A:c=11
goto a
B:c=12
goto a
C:c=13
goto a
D:c=14
goto a
E:c=15
goto a
F:c=16
goto a
G:p= -1
goto H
j:g=Fn35679(m,0,9148276,b+204)
a=m.M
Z=m.ExcPending
if Z!=0{goto c
}
aa=Fn35666(m,g,9148502,g,b+204)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
ac= *_i32(a,uint32(b)+20)
q=Fn35666(m,g,ac,0,b+204)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
if g==0{h=q
goto f
}
ae= *_i32(a,uint32(b)+204)
if ae!=2{h=q
goto f
}
r=0
*_i32(a,uint32(b)+204)=r
af=Fn35666(m,g,9424170,r,b+204)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
h=af
f:j=0
*_i32(a,uint32(b)+136)=j
ah= *_i32(a,uint32(b)+84)
*_u8(a,uint32(ah))=uint8(j)
ai= *_i32(a,uint32(b)+204)
if j<ai{i= -1
goto g
}
if h==0{i= -1
goto g
}
s=0
*_i32(a,uint32(b)+16)=s
aj=Fn35656(m,h,s,b+16,b+204)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
al= *_i32(a,uint32(b)+16)
Fn34277(m,b+84,aj,al,b+204)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
e= *_i32(a,uint32(b)+84)
an=Fn34287(m,e,25833292)
a=m.M
if an==0{goto I
}
ao=Fn34287(m,e,8905990)
a=m.M
if ao==0{goto J
}
ap=Fn34287(m,e,8460865)
a=m.M
if ap==0{goto K
}
aq=Fn34287(m,e,9107744)
a=m.M
if aq==0{goto L
}
ar=Fn34287(m,e,8766385)
a=m.M
if ar==0{goto M
}
as=Fn34287(m,e,8796923)
a=m.M
if as==0{goto N
}
at=Fn34287(m,e,9114130)
a=m.M
if at==0{goto O
}
au=Fn34287(m,e,8436115)
a=m.M
if au==0{goto P
}
av=Fn34287(m,e,8905932)
a=m.M
if av==0{goto Q
}
aw=Fn34287(m,e,8766600)
a=m.M
if aw==0{goto R
}
ax=Fn34287(m,e,9113292)
a=m.M
if ax==0{goto S
}
ay=Fn34287(m,e,9113940)
a=m.M
if ay==0{goto T
}
az=Fn34287(m,e,8779679)
a=m.M
if az==0{goto U
}
aA=Fn34287(m,e,9423714)
a=m.M
if aA==0{goto V
}
aB=Fn34287(m,e,8817723)
a=m.M
if aB==0{goto W
}
aC=Fn34287(m,e,9150156)
a=m.M
if aC==0{goto X
}
aD=Fn34287(m,e,9152365)
a=m.M
if aD==0{goto Y
}
aE=Fn34287(m,e,9149731)
a=m.M
if aE!=0{goto Z
}
t=17
aa:f=t
b:i=f
g:Fn35641(m,h)
a=m.M
aF=m.ExcPending
if aF!=0{goto c
}
Fn35641(m,g)
a=m.M
aG=m.ExcPending
if aG!=0{goto c
}
if i!= -1{goto ab
}
u=0
ac:v=u
goto k
I:f=0
goto b
J:f=1
goto b
K:f=2
goto b
L:f=3
goto b
M:f=4
goto b
N:f=5
goto b
O:f=6
goto b
P:f=7
goto b
Q:f=8
goto b
R:f=9
goto b
S:f=10
goto b
T:f=11
goto b
U:f=12
goto b
V:f=13
goto b
W:f=14
goto b
X:f=15
goto b
Y:f=16
goto b
Z:t= -1
goto aa
ab:u=i
goto ac
l:aI= *_i32(a,uint32(b)+20)
Fn34280(m,aI)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto c
}
goto m
o:aO= *_i32(a,uint32(b)+148)
Fn34280(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto c
}
goto e
goto e
}
func Fn32079(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var J,o,b,K,L,e,N,O,P,Q,p,R,q,S,T,r int32
var U,f,s,d,g,V,W,t,u,X,h,v,Y,Z,w,x int32
var aa,y,c,ab,z,i,j,k,l,ac,n,A,ad,B,ae,C int32
var af,D,E,ag,F,G,H,I int32
J=l6
o=l5-l4
b=o+(l1-l2)
K= *_i32(a,uint32(l7))
if 0<K{goto a
}
if 0<b{goto c
}
r=0-b
U= *_i32(a,uint32(l0)+124)
f=U+l1
s= *_i32(a,uint32(l0)+128)
d=l1-b
g=(s-d)<<1
if g!=0{goto d
}
h=s
e:if d!=h{goto f
}
y=d
g: *_i32(a,uint32(l0)+128)=y+b
c=f
b:ab= *_i32(a,uint32(l7))
if 0<ab{goto a
}
if o<=0{goto a
}
z=1
i=c<<(uint(z)%32)
j=c
k=l4
l=l4<<(uint(z)%32)
h:ac= *_i32(a,uint32(l3)+8)
n=int32(*_i16(a,uint32(l3)+4))
if n<0{goto i
}
A=n>>5
j:if uint32(k)<uint32(A){goto k
}
C=65535
l:af= *_i32(a,uint32(l0)+4)
D=int32(*_u8(a,uint32(l0)))
if D!=0{goto m
}
E=l0+4
n: *_u16(a,uint32(E+i))=uint16(C)
ag= *_i32(a,uint32(l0)+84)
if D!=0{goto o
}
F=l0+84
p: *_u8(a,uint32(F+j))=uint8(J)
G=2
H=1
I=k+H
if l5!=I{i=i+G
j=j+H
k=I
l=l+G
goto h
}
a:return b
c:if l1!=0{goto q
}
L= *_i32(a,uint32(l0)+124)
e=L-b
if!(e<0){*_i32(a,uint32(l0)+124)=e
N= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=N+b
c=e
goto b
}
q:O= *_i32(a,uint32(l0)+128)
if l1!=O{goto r
}
P= *_i32(a,uint32(l0)+8)
Q=int32(*_u8(a,uint32(l0)))
if Q!=0{goto s
}
p=40
t:R= *_i32(a,uint32(l0)+124)
q=R+l1
if!(p-q<b){*_i32(a,uint32(l0)+128)=l1+b
c=q
goto b
}
r:S=Fn32076(m,l0,l1,b,l7)
a=m.M
T=m.ExcPending
if T!=0{goto u
}
c=S
goto b
s:p=P
goto t
u:return 0
d:if g!=0{goto v
}
w:X= *_i32(a,uint32(l0)+128)
h=X
goto e
v:V= *_i32(a,uint32(l0)+4)
W=int32(*_u8(a,uint32(l0)))
if W!=0{goto x
}
t=l0+4
y:u=f<<1+t
base.MemoryCopy(m,u,u+r<<1,g)
goto w
x:t=V
goto y
f:v=h-d
if v!=0{goto z
}
A:aa= *_i32(a,uint32(l0)+128)
y=aa
goto g
z:Y= *_i32(a,uint32(l0)+84)
Z=int32(*_u8(a,uint32(l0)))
if Z!=0{goto B
}
w=l0+84
C:x=w+f
base.MemoryCopy(m,x,x+r,v)
goto A
B:w=Y
goto C
i:A=ac
goto j
k:ad= *_i32(a,uint32(l3)+16)
if n&2!=0{goto D
}
B=ad
E:ae=int32(*_u16(a,uint32(B+l)))
C=ae
goto l
D:B=l3+6
goto E
m:E=af
goto n
o:F=ag
goto p
}
func Fn32197(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,C,b,D,E,F,G,H,c,n,o,i,I,J,p int32
var K,j,L,N,d,O,P,Q,e,q,k,g,R,S,T,U int32
var V,W,X,Y,f,r int32
var s,Z,h,aa,ab,t,u,ac,l,v float64
var w,ad,x,y,ae,z int64
A=m.G0
B=m.G4
if A-B<65536{goto c
}
C=m.G0
b=C+ -64
m.G0=b
D= *_i32(a,uint32(l2))
if 0<D{goto a
}
s= *(*float64)(unsafe.Add(a,_consts[145]))
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+236)
G=m.T0[F].(func(*base.Module,int32)int32)(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c=l1-G
n=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(c),s)))
Z= *_f64(a,uint32(l0)+128)
w=0
*_i64(a,uint32(b)+40)=w
*_f64(a,uint32(b))=Z
*_i64(a,uint32(b)+48)=w
o=0
*_u8(a,uint32(b)+56)=uint8(o)
*_u8(a,uint32(b)+56)=uint8(o)
h=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(b)+32)=h
*_f64(a,uint32(b)+24)=h
*_f64(a,uint32(b)+16)=h
*_f64(a,uint32(b)+8)=h
Fn31754(m,b)
a=m.M
aa= *_f64(a,uint32(b)+32)
ab= *_f64(a,uint32(b)+16)
t=base.F64_sub(aa,ab)
u=float64(180)
ac= *(*float64)(unsafe.Add(a,_consts[146]))
l=base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(t,float64(6.283185307179586))),float64(-6.283185307179586)),t),u),ac)
if base.F64_gt(l,u)!=0{goto d
}
v=l
e:i=base.B2i32(24<c-base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(s,base.F64_convert_i32_s(n)))))&base.F64_gt(v,float64(0))+n
I=Fn32190(m,i,l2)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if c<I{goto f
}
d=i
g:O= *_i32(a,uint32(l2))
if 0<O{goto a
}
if 0<=d{goto h
}
Q=base.I32_div_u_s(d^-1,int32(12))
e=0-Q
i:q=12
k=base.I32_rem_s(d,q)
if k<0{goto j
}
g=k
k:R= *_i32(a,uint32(l0))
S= *_i32(a,uint32(R)+232)
ad=m.T0[S].(func(*base.Module,int32,int32,int32,int32)int64)(m,l0,e,g,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U= *_i32(a,uint32(l2))
if 0<U{goto a
}
x=base.I64_extend_i32_s(c)
y=x-ad
if uint64(y-2147483647)<=18446744069414584319{goto l
}
V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(V)+232)
ae=m.T0[W].(func(*base.Module,int32,int32,int32,int32)int64)(m,l0,e,0,l2)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y= *_i32(a,uint32(l2))
if 0<Y{goto a
}
z=x-ae
if uint64(z-2147483647)<=18446744069414584319{goto m
}
f=1
*_u8(a,uint32(l0)+100)=uint8(f)
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0)+8)=e
*_u8(a,uint32(l0)+119)=uint8(f)
*_i32(a,uint32(l0)+80)=e
r=257
*_u16(a,uint32(l0)+101)=uint16(r)
*_i32(a,uint32(l0)+12)=g
*_u8(a,uint32(l0)+123)=uint8(f)
*_i32(a,uint32(l0)+96)=g
*_u16(a,uint32(l0)+105)=uint16(r)
*_i32(a,uint32(l0)+24)=base.I32_wrap_i64(y)+f
*_i32(a,uint32(l0)+28)=base.I32_wrap_i64(z)+f
a:m.G0=b- -64
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:v=base.F64_add(l,float64(-360))
goto e
f:p=i
n:K= *_i32(a,uint32(l2))
if 0<K{goto a
}
j=p-1
L=Fn32190(m,j,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if c<L{p=j
goto n
}
d=j
goto g
h:P=base.I32_div_u_s(d,int32(12))
e=P+1
goto i
j:g=k+q
goto k
l: *_i32(a,uint32(l2))=1
goto a
m: *_i32(a,uint32(l2))=1
goto a
}
func Fn32475(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,y,l,b,z,n,A,c,B,d,g,C,o,h,p,q int32
var D,E,F,G,H,e,I,J,K,r,L,i,N,s,O,P int32
var Q,R,S,T,t,u,U,j,V,v,W,X,Y,Z,w,x int32
var aa,k,ab int32
f=0
y=m.G0
l=16
b=y-l
m.G0=b
*_u8(a,uint32(l0)+12)=uint8(f)
*_i32(a,uint32(l0)+8)=8
*_i32(a,uint32(l0))=f
*_i32(a,uint32(l0)+4)=l0+l
z= *_i32(a,uint32(l1))
if z!=2{goto f
}
s=0
*_i32(a,uint32(b)+8)=s
O= *_i32(a,uint32(l1)+4)
if O<=s{goto a
}
P= *_i32(a,uint32(l2))
if 0<P{goto a
}
Q= *_i32(a,uint32(l1)+8)
R= *_i32(a,uint32(Q))
S=Fn32476(m,l0,b+8,R,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
t=0
u= *_i32(a,uint32(l2))
if base.B2i32(S==t)&base.B2i32(u<=t)!=0{goto c
}
if 0<u{goto a
}
U= *_i32(a,uint32(b)+8)
j=U+1
*_i32(a,uint32(b)+8)=j
V= *_i32(a,uint32(l1)+4)
if V<=j{goto a
}
v=j
g:W= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(W+v<<2))
Y=Fn32476(m,l0,b+8,X,l2)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
w=0
x= *_i32(a,uint32(l2))
if base.B2i32(Y==w)&base.B2i32(x<=w)!=0{goto c
}
if 0<x{goto a
}
aa= *_i32(a,uint32(b)+8)
k=aa+1
*_i32(a,uint32(b)+8)=k
ab= *_i32(a,uint32(l1)+4)
if k<ab{v=k
goto g
}
a:m.G0=b+16
return
f:n=0
*_i32(a,uint32(b)+12)=n
A= *_i32(a,uint32(l2))
if n<A{goto a
}
c= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(l0))
if c==B{goto h
}
i:e=Fn34278(m,72)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if e!=0{goto j
}
k:r= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=r+1
L= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(L+r<<2))=e
i=e
d:if i!=0{goto a
}
N= *_i32(a,uint32(l2))
if 0<N{goto a
}
*_i32(a,uint32(l2))=7
goto a
h:if c==8{goto l
}
d=c<<1
m:if d<=0{i=f
goto d
}
g=Fn34278(m,d<<2)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if g==0{i=f
goto d
}
if c<=0{goto e
}
o= *_i32(a,uint32(l0)+8)
if c<o{goto n
}
h=o
o:if h<d{goto p
}
p=d
q:q=p<<2
if q==0{goto e
}
D= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,g,D,q)
e:E=int32(*_u8(a,uint32(l0)+12))
if E!=0{goto r
}
s:H=1
*_u8(a,uint32(l0)+12)=uint8(H)
*_i32(a,uint32(l0)+8)=d
*_i32(a,uint32(l0)+4)=g
goto i
l:d=32
goto m
b:return
n:h=c
goto o
p:p=h
goto q
r:F= *_i32(a,uint32(l0)+4)
Fn34280(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto s
j:J= *_i32(a,uint32(b+12))
*_i32(a,uint32(e))=J
Fn32291(m,e+8,l1,l2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
goto k
c: *_i32(a,uint32(l2))=7
goto a
}
func Fn33116(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var at,au,av,d,aw,ax,ay,az,aA,aB,aC,aD,i,aE,s,L int32
var b,aF,e,aG,aH,aI,aJ,N,aK,aL,O,t,P,Q,R,S int32
var u,j,T,U,V,v,k,W,X,w,Y,Z,l,x,y,aM int32
var n,z,aN,aO,aa,ab,A,aP,o,ac,ad,ae,aQ,B,aR,aS int32
var aT,aU,aV,aW,aX int32
var c,p,af,ag,g,q,ah float64
var h,C,f,ai,aj,ak,al,D,am,an,ao,E,F,G,ap,aq int64
var H,I,r,J,ar,K,as int64
_=aW
at=m.G0
au=m.G4
if at-au<65536{goto o
}
av=m.G0
d=av-16
m.G0=d
aw= *_i32(a,uint32(l2))
ax= *_i32(a,uint32(aw)+12)
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,l2)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
if ay!=0{goto d
}
aA= *_i32(a,uint32(l2))
aB= *_i32(a,uint32(aA)+16)
aC=m.T0[aB].(func(*base.Module,int32)int32)(m,l2)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aC!=0{goto d
}
i=l1
p:aE= *_i32(a,uint32(i)+72)
s=aE
q:L= *_i32(a,uint32(s)+4)
if L==0{goto f
}
b=L
r:aF= *_i32(a,uint32(b)+24)
switch aF{case 0:o=1
goto g
default:case 21:e=0
goto a
case 22:goto s
case 23:goto t
case 24:goto u
case 25:goto v
case 26,27:goto w
}
base.Wasm_trap_unreachable()
for{}
o:base.Wasm_trap_unreachable()
for{}
h:m.G0=d+16
return
f:aW=Fn35514(m,l0,i+4)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
goto h
d: *_i32(a,uint32(d)+12)=25874306
aQ=8
*_u16(a,uint32(l0)+4)=uint16(aQ)
*_i32(a,uint32(l0))=26254004
B= *_i32(a,uint32(d+12))
if B==0{goto x
}
aS=int32(*_u16(a,uint32(B+10)))
if aS!=0{goto y
}
aU=168
*_i32(a,uint32(l0)+16)=B
*_u16(a,uint32(l0)+4)=uint16(aU)
*_i32(a,uint32(l0)+12)=6
i:aV= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=aV
goto h
b:return
z:if o!=0{goto f
}
ae= *_i32(a,uint32(i)+68)
if ae!=0{i=ae
goto p
}
goto d
A:if o==0{goto B
}
C:goto z
g:if o!=0{goto D
}
E:goto A
a:aG= *_i32(a,uint32(l2))
aH= *_i32(a,uint32(aG)+8)
c=m.T0[aH].(func(*base.Module,int32,int32)float64)(m,l2,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
aJ=int32(*_u8(a,uint32(b)+21))
if base.F64_ne(c,base.F64_floor(c))!=0{goto F
}
N=0
G:if N!=0{goto e
}
aK= *_i32(a,uint32(b)+4)
if aK==1{goto H
}
q=c
I:x= *_i32(a,uint32(b)+16)
if x==0{goto J
}
y= *_i32(a,uint32(x)+4)
if y<=0{goto e
}
aM= *_i32(a,uint32(x)+16)
n=aM
z=0
K:aN= *_i32(a,uint32(n))
if base.F64_ge(q,base.F64_convert_i32_s(aN))==0{goto j
}
if z+1<y{goto L
}
ah=float64(0)
M:if base.F64_ge(ah,q)==0{goto j
}
A=1
k:aP=int32(*_u8(a,uint32(b)+20))
o=A^base.B2i32(aP!=0)
goto g
s:e=1
goto a
w:e=6
goto a
v:e=3
goto a
u:e=4
goto a
t:e=2
goto a
J:ab= *_i32(a,uint32(b)+12)
A=base.B2i32(ab== -1)|base.F64_eq(q,base.F64_convert_i32_s(ab))
goto k
e:A=0
goto k
F:N=aJ
goto G
H:aL= *_i32(a,uint32(b)+8)
p=base.F64_convert_i32_s(aL)
h=base.I64_reinterpret_f64(p)
C=h<<1
if C==0{goto l
}
if base.F64_ne(p,p)!=0{goto l
}
f=base.I64_reinterpret_f64(c)
O=2047
t=base.I32_wrap_i64(int64(uint64(f)>>52))&O
if t!=O{goto N
}
l:af=base.F64_mul(c,p)
g=base.F64_div(af,af)
c:q=g
goto I
N:ai=f<<1
if uint64(ai)<=uint64(C){goto O
}
P=base.I32_wrap_i64(int64(uint64(h)>>52))&2047
if t==0{goto P
}
j=t
D=f&4503599627370495|4503599627370496
Q:if P==0{goto R
}
k=P
E=h&4503599627370495|4503599627370496
S:if k<j{goto T
}
H=D
w=j
U:I=H-E
if I<0{r=H
goto m
}
if I!=0{r=I
goto m
}
g=base.F64_mul(c,float64(0))
goto c
O:if C==ai{goto V
}
ag=c
W:g=ag
goto c
V:ag=base.F64_mul(c,float64(0))
goto W
P:Q=0
aj=f<<12
if 0<=aj{goto X
}
u=Q
Y:j=u
D=f<<(uint(base.I64_extend_i32_u(1-u))%64)
goto Q
X:ak=aj
R=Q
Z:S=R-1
al=ak<<1
if 0<=al{ak=al
R=S
goto Z
}
u=S
goto Y
R:T=0
am=h<<12
if 0<=am{goto aa
}
v=T
ab:k=v
E=h<<(uint(base.I64_extend_i32_u(1-v))%64)
goto S
aa:an=am
U=T
ac:V=U-1
ao=an<<1
if 0<=ao{an=ao
U=V
goto ac
}
v=V
goto ab
T:F=D
W=j
ad:G=F-E
if G<0{ap=F
goto n
}
if G!=0{ap=G
goto n
}
g=base.F64_mul(c,float64(0))
goto c
ae:H=aq
w=k
goto U
n:aq=ap<<1
X=W-1
if k<X{F=aq
W=X
goto ad
}
goto ae
m:if uint64(r)<=4503599627370495{goto af
}
K=r
l=w
ag:if 0<l{goto ah
}
as=int64(uint64(K)>>(uint(base.I64_extend_i32_u(1-l))%64))
ai:g=base.F64_reinterpret_i64(as|f&int64(-9223372036854775807-1))
goto c
af:J=r
Y=w
aj:Z=Y-1
ar=J<<1
if uint64(J)<2251799813685248{J=ar
Y=Z
goto aj
}
K=ar
l=Z
goto ag
ah:as=K-4503599627370496|base.I64_extend_i32_u(l)<<52
goto ai
j:aa=z+2
if aa<y{n=n+8
z=aa
goto K
}
goto e
L:aO= *_i32(a,uint32(n+4))
ah=base.F64_convert_i32_s(aO)
goto M
D:ac= *_i32(a,uint32(b)+28)
if ac!=0{b=ac
goto r
}
goto E
B:ad= *_i32(a,uint32(s)+8)
if ad!=0{s=ad
goto q
}
goto C
x:aR=2
*_u16(a,uint32(l0)+4)=uint16(aR)
goto i
y:aT=1
*_u16(a,uint32(l0)+4)=uint16(aT)
*_i64(a,uint32(l0)+12)=0
goto i
}
func Fn33210(m*base.Module,l0 int32,l1 int64,l2 int64)int32{a:=m.M
var h,d,n,b,i,A,o,p,q,e,r,B,j,C,k,s int32
var c,l,D,t,u,v,f,w,g,E,F,G,x int32
var y,H,I,J,z,K,L,N int64
if l1==0{goto e
}
if l1==4311744768{goto f
}
h= *_i32(a,uint32(l0)+uint32(_consts[147]))
d= *_i32(a,uint32(l0)+uint32(_consts[148]))
if d==0{goto g
}
y=l1& -49153
n=base.I32_div_s(d,int32(2))
H= *_i64(a,uint32(h+n<<3))
if y==H{e=n
goto a
}
b=n
i=0
A=d
I=H
h:if uint64(y)<uint64(I){goto i
}
if b==i{goto j
}
o=b
p=A
k:q=base.I32_div_s(o+p,int32(2))
J= *_i64(a,uint32(h+q<<3))
if y!=J{b=q
i=o
A=p
I=J
goto h
}
e=q
a:r=1
B= *_i32(a,uint32(l0)+uint32(_consts[149]))
j=int32(*_u16(a,uint32(B+e<<(uint(r)%32))))
if j==r{x=r
goto d
}
if 4095<uint32(j){goto l
}
C=0
m:k=C|j
if l2==0{goto n
}
if d==0{goto o
}
z=l2& -49153
s=base.I32_div_s(d,int32(2))
K= *_i64(a,uint32(h+s<<3))
if z==K{f=s
goto b
}
c=s
l=0
D=d
L=K
p:if uint64(z)<uint64(L){goto q
}
if c==l{goto r
}
t=c
u=D
s:v=base.I32_div_s(t+u,int32(2))
N= *_i64(a,uint32(h+v<<3))
if z!=N{c=v
l=t
D=u
L=N
goto p
}
f=v
b:w=1
g=int32(*_u16(a,uint32(B+f<<(uint(w)%32))))
if g==w{x=w
goto d
}
E=base.I32_wrap_i64(l2)&49152
if uint32(j)<4096{goto c
}
if k&992!=160{goto c
}
F=g&992
if uint32(F)<384{goto c
}
if g&7|E!=0{goto c
}
return F|k&64543
e:return 0
f:return 1
g:e= -1
goto a
j:e= -2-b
goto a
i:if b==i{e=b^ -1
goto a
}
o=i
p=b
goto k
d:return x
l:C=int32(uint32(base.I32_wrap_i64(l1))>>11)&24+8
goto m
n:return k
o:f= -1
goto b
r:f= -2-c
goto b
q:if c==l{f=c^ -1
goto b
}
t=l
u=c
goto s
c:if uint32((g-4096)&65535)<62433{goto t
}
G=0
u:x=k<<16|G|g
goto d
t:G=int32(uint32(E)>>11)+8
goto u
}
func Fn33937(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,w,x,y,f,p,i,z,A,B,q,k,C,g,j,d int32
var b,r,D,l,s,E,F,G,t,u,n,H,c,e,I,v int32
var h int32
o=int32(*_i8(a,uint32(l0)+472))
if 0<o{goto d
}
y= *_i32(a,uint32(l0)+384)
f= *_i32(a,uint32(l0)+380)
p= *_i32(a,uint32(l0)+400)
i= *_i32(a,uint32(l0)+396)
if o==0{goto e
}
*_i32(a,uint32(l0)+376)=f
*_i32(a,uint32(l0)+392)=f
if f==i{k=f
goto c
}
B=0
*_u8(a,uint32(l0)+472)=uint8(B)
q=1
f:if f!=y{u=f
n=f+2
goto g
}
if q!=0{k=f
goto c
}
*_i32(a,uint32(l0)+380)=i
*_i32(a,uint32(l0)+376)=i
*_i32(a,uint32(l0)+392)=i
k=i
c:C=1
*_u8(a,uint32(l0)+472)=uint8(C)
*_i32(a,uint32(l0)+384)=p
g=k
j=p
h:if g==j{h= -1
goto a
}
d=g+2
*_i32(a,uint32(l0)+380)=d
b=int32(*_u16(a,uint32(g)))
if uint32(b)<192{goto i
}
r=int32(*_u8(a,uint32(int32(uint32(b)>>5))+uint32(_consts[150])))
if r==0{c=b
e=d
goto b
}
D= *_i32(a,uint32(r<<2)+uint32(_consts[151]))
if int32(uint32(D)>>(uint(b)%32))&1==0{c=b
e=d
goto b
}
if b&65281!=3841{goto j
}
k: *_i32(a,uint32(l0)+380)=g
F=Fn33935(m,l0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto l
}
if F==0{h= -1
goto a
}
t= *_i32(a,uint32(l0)+380)
u=t
n=t+2
g: *_i32(a,uint32(l0)+380)=n
H=int32(*_u16(a,uint32(u)))
c=H
e=n
b:if c&64512!=55296{h=c
goto a
}
I= *_i32(a,uint32(l0)+384)
if e==I{h=c
goto a
}
v=int32(*_u16(a,uint32(e)))
if v&64512!=56320{h=c
goto a
}
*_i32(a,uint32(l0)+380)=e+2
return c<<10+v-56613888
a:return h
i:if b!=0{c=b
e=d
goto b
}
if j!=0{h=0
goto a
}
*_i32(a,uint32(l0)+400)=g
*_i32(a,uint32(l0)+380)=g
*_i32(a,uint32(l0)+384)=g
h= -1
goto a
d:w= *_i32(a,uint32(l0)+384)
x= *_i32(a,uint32(l0)+380)
g=x
j=w
goto h
e:z= *_i32(a,uint32(l0)+376)
A= *_i32(a,uint32(l0)+392)
q=base.B2i32(z==A)
goto f
j:if d==j{c=b
e=d
goto b
}
l=int32(*_u16(a,uint32(d)))
if uint32(l)<768{c=b
e=d
goto b
}
s=int32(*_u8(a,uint32(int32(uint32(l)>>5))+uint32(_consts[152])))
if s==0{c=b
e=d
goto b
}
E= *_i32(a,uint32(s<<2)+uint32(_consts[153]))
if int32(uint32(E)>>(uint(l)%32))&1==0{c=b
e=d
goto b
}
goto k
l:return 0
}
func Fn34351(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,e,x,o,p,y,z,q,A,B,C,D,E,F,G,r int32
var h,H,I,d,J,K,L,f,c,b,N,g,j,O,s,k int32
var t,u,P,Q,R,S,T,U,v,V,W,X,l,Y,Z,n int32
var aa,i,ab,ac,ad int32
w=m.G0
e=w-16
m.G0=e
x= *_i32(a,uint32(l3))
if 0<x{goto a
}
o= *_i32(a,uint32(l0)+16)
if o==0{goto h
}
q=o
i:A=0
*_u8(a,uint32(e)+15)=uint8(A)
B=Fn35251(m,q,l1,e+15)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D=int32(*_u8(a,uint32(e)+15))
if D==0{goto j
}
E= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=E+1
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F))
r=G+B*12
h= *_i32(a,uint32(r))
*_i64(a,uint32(r))=0
if l2<=0{goto k
}
if h!=0{f=h
goto c
}
l:d=Fn34406(m,l1)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if d!=0{goto m
}
n: *_i32(a,uint32(l3))=7
if d!=0{i=d
goto d
}
a:m.G0=e+16
return
h:if l2<=0{goto a
}
p=Fn35240(m,22318,22319,20424,l3)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
*_i32(a,uint32(l0)+16)=p
z= *_i32(a,uint32(l3))
if 0<z{goto a
}
q=p
goto i
b:return
d:ab= *_i32(a,uint32(i))
ac= *_i32(a,uint32(ab)+4)
m.T0[ac].(func(*base.Module,int32))(m,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
goto a
c:c= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(l0))
N= *_i32(a,uint32(b)+4)
if c==N{goto o
}
v=c
p:V= *_i32(a,uint32(l0)+16)
Fn35258(m,V,f,v,l3)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(l3))
if 0<X{goto e
}
l= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=l+1
Y= *_i32(a,uint32(l0))
Z= *_i32(a,uint32(Y))
n=Z+l*12
*_i32(a,uint32(n)+4)=l2
*_i32(a,uint32(n))=f
*_i32(a,uint32(n)+8)=l
if 999<uint32(l2){goto a
}
aa=1
*_u8(a,uint32(l0)+12)=uint8(aa)
goto a
j:if 0<l2{goto l
}
goto a
k:H= *_i32(a,uint32(l0)+16)
Fn35259(m,H,l1)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if h!=0{i=h
goto d
}
goto a
m:K=int32(*_u8(a,uint32(d)+4))
if K!=0{f=d
goto c
}
L=int32(*_u8(a,uint32(l1)+4))
if L==0{f=d
goto c
}
goto n
e:i=f
goto d
q: *_i32(a,uint32(l3))=7
goto e
o:if c<50{goto r
}
g=c<<2
s:j=Fn34278(m,g*12)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if j==0{goto q
}
if c<=0{goto f
}
s= *_i32(a,uint32(b)+4)
if c<s{goto t
}
k=s
u:if k<g{goto v
}
t=g
w:u=t*12
if u==0{goto f
}
P= *_i32(a,uint32(b))
base.MemoryCopy(m,j,P,u)
f:Q=int32(*_u8(a,uint32(b)+8))
if Q!=0{goto x
}
g:T=1
*_u8(a,uint32(b)+8)=uint8(T)
*_i32(a,uint32(b)+4)=g
*_i32(a,uint32(b))=j
U= *_i32(a,uint32(l0)+4)
v=U
goto p
r:g=100
goto s
t:k=c
goto u
v:t=k
goto w
x:R= *_i32(a,uint32(b))
Fn34280(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto g
goto g
}
func Fn35443(m*base.Module,l0 int32,l1 int32){a:=m.M
var G,H,I,J,K,L,N,O,P,b,Q,d,R,S,T,c int32
var g,e,h,f,n,U,o,i,V,p,j,q,W,r,X,Y int32
var Z,aa,s,ab,ac,k,t,ad,u,v,ae,w,x,l,y,af int32
var z,A,ag,B,C,ah,D,E,F,ai,aj int32
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
m.G0=I-32
J= *_i32(a,uint32(l0)+24)
K= *_i32(a,uint32(l0)+48)
if J|K!=0{goto a
}
L=int32(*_u8(a,uint32(l0)+20))
if L&1!=0{goto a
}
N= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(l1)+16)
Fn35442(m,l0,N,O,0)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
b= *_i32(a,uint32(l0)+44)
if b==0{goto a
}
Q= *_i32(a,uint32(b)+4)
if Q==0{goto a
}
d= *_i32(a,uint32(l1)+44)
if d!=0{goto f
}
g:Fn35875(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
h:aj=m.G0
m.G0=aj+32
return
e:base.Wasm_trap_unreachable()
for{}
a:goto h
c:return
i:T=m.G0
c=T-16
m.G0=c
g= *_i32(a,uint32(b)+4)
if 0<g{goto j
}
k:m.G0=c+16
goto a
f:R= *_i32(a,uint32(d)+4)
if R!=0{goto i
}
goto g
j:e=g
h=g<<2
l:f=e-1
n=f<<2
U= *_i32(a,uint32(b)+12)
o= *_i32(a,uint32(n+U))
i= *_i32(a,uint32(d)+4)
V= *_i32(a,uint32(d)+20)
if V!=0{goto m
}
if i<=0{goto d
}
ac= *_i32(a,uint32(d)+12)
k=ac
t=i
n:ad= *_i32(a,uint32(k))
if ad==o{goto b
}
u=t-1
if u!=0{k=k+4
t=u
goto n
}
d:v= *_i32(a,uint32(b)+4)
if v<e{goto b
}
ae= *_i32(a,uint32(b)+12)
w= *_i32(a,uint32(ae+n))
x=v-1
if uint32(f)<uint32(x){goto o
}
E=x
p: *_i32(a,uint32(b)+4)=E
if w==0{goto b
}
F= *_i32(a,uint32(b)+16)
if F==0{goto b
}
m.T0[F].(func(*base.Module,int32))(m,w)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
b:if 1<e{e=f
h=h-4
goto l
}
goto k
m:if i<=0{goto d
}
*_i32(a,uint32(c)+12)=o
p=0
j=p
q=p
q:W= *_i32(a,uint32(d)+12)
r= *_i32(a,uint32(W+j))
*_i32(a,uint32(c)+8)=r
X= *_i32(a,uint32(d)+20)
Y= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+4)=Y
*_i32(a,uint32(c))=r
Z=m.T0[X].(func(*base.Module,int32,int32)int32)(m,c+4,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
if Z!=0{goto b
}
s=q+1
ab= *_i32(a,uint32(d)+4)
if s<ab{j=j+4
q=s
goto q
}
goto d
o:l=h
y=f
r:af= *_i32(a,uint32(b)+12)
z=af+l
A=4
ag= *_i32(a,uint32(z))
*_i32(a,uint32(z-A))=ag
B=1
C=y+B
ah= *_i32(a,uint32(b)+4)
D=ah-B
if C<D{l=l+A
y=C
goto r
}
E=D
goto p
}
func Fn36173(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var o,aI,H,aJ,I,J,aK,K,aL,d,L,b,N,p,O,q int32
var P,Q,R,aM,S,g,r,T,U,aN,V,s,t,W,X,Y int32
var Z,aa,ab,u,ac,h,aO,ad,aP,v,ae,w,x,c,af,y int32
var ag,z,ah,ai,aj,A,ak,al,am,an,ao,aQ,ap,i,B,aq int32
var ar,aR,as,C,D,at,au,av,aw,ax,ay,E,az,j,aS,aA int32
var aT,k,aB,aC,F,aU,l,e,n,aD,aV,aW,aE,aF,f,aG int32
var aH,G,aX int32
o=0
*_i32(a,uint32(l5))=o
if l1|l3==o{goto m
}
if l1!=0{goto n
}
I=0
o:if I==0{goto p
}
if l2==0{goto q
}
ah= *_i32(a,uint32(l3))
ai=ah+4
aj= *_i32(a,uint32(ah))
if l4!=0{l=ai
e=aj
goto d
}
A=l1
ak=ai
al=aj
r:am=0
*_i32(a,uint32(l5))=am
if A==am{goto e
}
an= *_i32(a,uint32(A))
ao= *_i32(a,uint32(an))
if ao<=0{goto e
}
aQ= *_i32(a,uint32(l0)+12)
if aQ<=1{goto s
}
ap=0
t:i=an+4
B=ap
aq=ao
u:ar= *_i32(a,uint32(i+4))
aR= *_i32(a,uint32(i))
as=aR-1
if uint32(as)<uint32(B){goto f
}
C=Fn36144(m,l5,B,as)
a=m.M
if C==0{goto f
}
D= *_i32(a,uint32(l5))
if D==0{j=C
goto b
}
at= *_i32(a,uint32(D))
if at!=0{goto v
}
w:Fn38023(m,D)
a=m.M
k=C
g:if k!=0{f=k
goto a
}
l=ak
e=al
d:if e==0{goto x
}
n=l
aD=e
y:aV= *_i32(a,uint32(n))
aW= *_i32(a,uint32(n+4))
aE=Fn36144(m,l5,aV,aW)
a=m.M
if aE!=0{f=aE
goto a
}
aF=aD-1
if aF!=0{n=n+8
aD=aF
goto y
}
return 0
h: *_i32(a,uint32(b)+8)=aG
G= *_i32(a,uint32(d)+4)
*_i32(a,uint32(b)+4)=G
if G!=0{goto z
}
A:return 0
a:return f
m:if l2|l4==0{f=o
goto a
}
aI= *_i32(a,uint32(l0)+12)
if aI<=1{goto B
}
H=0
C:aJ=Fn36144(m,l5,H,-1)
a=m.M
return aJ
B:H=128
goto C
n:I=l3
goto o
p:if l3!=0{goto D
}
J=l4
E:if J!=0{goto F
}
if l3!=0{goto G
}
d=l1
H:if l3!=0{goto I
}
L=l2
J:if L==0{goto K
}
P=0
*_i32(a,uint32(l5))=P
if d==P{goto i
}
Q= *_i32(a,uint32(d))
R= *_i32(a,uint32(Q))
if R<=0{goto i
}
aM= *_i32(a,uint32(l0)+12)
if aM<=1{goto L
}
S=0
M:g=Q+4
r=S
T=R
N:U= *_i32(a,uint32(g+4))
aN= *_i32(a,uint32(g))
V=aN-1
if uint32(V)<uint32(r){goto j
}
s=Fn36144(m,l5,r,V)
a=m.M
if s==0{goto j
}
t= *_i32(a,uint32(l5))
if t==0{h=s
goto c
}
W= *_i32(a,uint32(t))
if W!=0{goto O
}
P:Fn38023(m,t)
a=m.M
v=s
k:return v
D:J=l2
goto E
F:aK= *_i32(a,uint32(l0)+12)
if aK<=1{goto Q
}
K=0
R:aL=Fn36144(m,l5,K,-1)
a=m.M
return aL
Q:K=128
goto R
G:d=l3
goto H
I:L=l4
goto J
K:b=Fn38022(m,12)
a=m.M
*_i32(a,uint32(l5))=b
if b==0{f= -5
goto a
}
N=0
p= *_i32(a,uint32(d)+8)
if p<=N{goto S
}
q=Fn38022(m,p)
a=m.M
*_i32(a,uint32(b))=q
if q!=0{aG=p
aH=q
goto h
}
Fn38023(m,b)
a=m.M
*_i32(a,uint32(l5))=0
return-5
S:O=0
*_i32(a,uint32(b))=O
aG=O
aH=N
goto h
i:aO= *_i32(a,uint32(l0)+12)
if aO<=1{goto T
}
ad=0
U:aP=Fn36144(m,l5,ad,-1)
a=m.M
v=aP
goto k
L:S=128
goto M
c:v=h
goto k
V:ab=Fn36144(m,l5,Z,-1)
a=m.M
if ab==0{h=X
goto c
}
u= *_i32(a,uint32(l5))
if u!=0{goto W
}
X:h=ab
goto c
j:X=0
if U== -1{h=X
goto c
}
Y=1
Z=U+Y
aa=T-Y
if aa!=0{g=g+8
r=Z
T=aa
goto N
}
goto V
O:Fn38023(m,W)
a=m.M
goto P
W:ac= *_i32(a,uint32(u))
if ac!=0{goto Y
}
Z:Fn38023(m,u)
a=m.M
goto X
Y:Fn38023(m,ac)
a=m.M
goto Z
T:ad=128
goto U
l: *_i32(a,uint32(c)+8)=aC
F= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(c)+4)=F
if F==0{l=w
e=x
goto d
}
aU= *_i32(a,uint32(l3))
base.MemoryCopy(m,aB,aU,F)
l=w
e=x
goto d
q:ae= *_i32(a,uint32(l1))
w=ae+4
x= *_i32(a,uint32(ae))
if l4!=0{goto aa
}
c=Fn38022(m,12)
a=m.M
*_i32(a,uint32(l5))=c
if c==0{f= -5
goto a
}
af=0
y= *_i32(a,uint32(l3)+8)
if y<=af{goto ab
}
z=Fn38022(m,y)
a=m.M
*_i32(a,uint32(c))=z
if z!=0{aB=z
aC=y
goto l
}
Fn38023(m,c)
a=m.M
*_i32(a,uint32(l5))=0
return-5
aa:A=l3
ak=w
al=x
goto r
ab:ag=0
*_i32(a,uint32(c))=ag
aB=af
aC=ag
goto l
e:aS= *_i32(a,uint32(l0)+12)
if aS<=1{goto ac
}
aA=0
ad:aT=Fn36144(m,l5,aA,-1)
a=m.M
k=aT
goto g
s:ap=128
goto t
b:k=j
goto g
ae:ay=Fn36144(m,l5,aw,-1)
a=m.M
if ay==0{j=au
goto b
}
E= *_i32(a,uint32(l5))
if E!=0{goto af
}
ag:j=ay
goto b
f:au=0
if ar== -1{j=au
goto b
}
av=1
aw=ar+av
ax=aq-av
if ax!=0{i=i+8
B=aw
aq=ax
goto u
}
goto ae
v:Fn38023(m,at)
a=m.M
goto w
af:az= *_i32(a,uint32(E))
if az!=0{goto ah
}
ai:Fn38023(m,E)
a=m.M
goto ag
ah:Fn38023(m,az)
a=m.M
goto ai
ac:aA=128
goto ad
x:return 0
z:aX= *_i32(a,uint32(d))
base.MemoryCopy(m,aH,aX,G)
goto A
}
func Fn36208(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,I,J,K,b,L,f,k,r,N,l,O,P,s,t,u int32
var n,v,w,Q,g,x,y,z,R,S,h,T,A,U,V,o int32
var B,W,X,Y,Z,i,C,aa,ab,ac,D,E,p,q,F,j int32
var G,H,c,ad,d,ae int32
e=0
I=m.G0
J=m.G4
if I-J<65536{goto d
}
K=m.G0
m.G0=K-32
b=l0
e:L= *_i32(a,uint32(b))
switch L-4{case 0:goto f
case 1:goto g
case 2:goto h
case 3:goto i
case 4:goto j
case 5:goto c
default:c=e
}
a:d=c
b:ae=m.G0
m.G0=ae+32
return d
d:base.Wasm_trap_unreachable()
for{}
c:ad= *_i32(a,uint32(b)+12)
b=ad
goto e
g:V= *_i32(a,uint32(b)+16)
switch V{case 0:goto k
default:goto c
case 3:goto l
}
h:U= *_i32(a,uint32(b)+16)
if 15<U{c=e
goto a
}
goto c
f:R= *_i32(a,uint32(b)+20)
if R==0{c=e
goto a
}
S= *_i32(a,uint32(b)+12)
h=Fn36208(m,S,l1,l2)
a=m.M
if h&2==0{c=h
goto a
}
T= *_i32(a,uint32(b)+16)
if T!=0{goto m
}
A=h&5
n:d=A
goto b
j:n=b
v=2
w=e
o:Q= *_i32(a,uint32(n)+12)
g=Fn36208(m,Q,l1,l2)
a=m.M
if 3<uint32(g){c=g
goto a
}
x=g&v
y=g&1|w
z= *_i32(a,uint32(n)+16)
if z!=0{n=z
v=x
w=y
goto o
}
d=x|y
goto b
i:f=b
k=l2
r=e
p:N= *_i32(a,uint32(f)+12)
l=Fn36208(m,N,l1,k)
a=m.M
if 3<uint32(l){goto q
}
if k!=0{goto r
}
s=0
s:t=r|l
u= *_i32(a,uint32(f)+16)
if u!=0{f=u
k=s
r=t
goto p
}
c=t
goto a
q:d=l
goto b
r:O= *_i32(a,uint32(f)+12)
P=Fn36214(m,O,l1)
a=m.M
s=base.B2i32(P==0)
goto s
m:A=h
goto n
l:Z= *_i32(a,uint32(b)+12)
i=Fn36208(m,Z,l1,l2)
a=m.M
if 3<uint32(i){c=i
goto a
}
C= *_i32(a,uint32(b)+20)
if C!=0{goto t
}
q=i
u:F= *_i32(a,uint32(b)+24)
if F!=0{goto v
}
d=q&5
goto b
k:o= *_i32(a,uint32(b)+4)
if o&16!=0{c=e
goto a
}
if o&8==0{*_i32(a,uint32(b)+4)=o|16
W= *_i32(a,uint32(b)+12)
X=Fn36208(m,W,l1,l2)
a=m.M
Y= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=Y& -17
d=X
goto b
}
if l2!=0{goto w
}
B=3
x:c=B
goto a
w:B=7
goto x
t:if l2==0{goto y
}
aa= *_i32(a,uint32(b)+12)
ab=Fn36214(m,aa,l1)
a=m.M
ac= *_i32(a,uint32(b)+20)
D=ac
E=base.B2i32(ab==0)
z:p=Fn36208(m,D,l1,E)
a=m.M
if 3<uint32(p){goto A
}
q=i|p
goto u
y:D=C
E=e
goto z
A:d=p
goto b
v:j=Fn36208(m,F,l1,l2)
a=m.M
if 3<uint32(j){c=j
goto a
}
G=j&1|q
if uint32(j)<2{goto B
}
H=G
C:d=H
goto b
B:H=G&5
goto C
}
func Fn36272(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,N,O,P,Q,i,R,S,T,t,e,U,u,V,W,X int32
var Y,v,j,w,Z,x,aa,ab,ac,ad,n,o,y,ae,f,af int32
var b,c,ag,d,z,A,B,C,k,g,ah,D,p,E,l,F int32
var ai,aj,G,ak,H,q,al,I,h,am,J,an,ao,r,s,ap int32
var K int64
L=m.G0
N=m.G4
if L-N<65536{goto j
}
O=m.G0
m.G0=O-32
P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+4)
i=m.T0[Q].(func(*base.Module,int32)int32)(m,l1)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
S= *_i32(a,uint32(l0)+12)
T= *_i32(a,uint32(l0)+4)
t=base.I32_rem_u_s(i,T)
e= *_i32(a,uint32(S+t<<2))
if e==0{goto c
}
U= *_i32(a,uint32(e))
if i==U{goto k
}
l:v= *_i32(a,uint32(e)+12)
if v==0{goto c
}
j=v
w=e+12
m:Z= *_i32(a,uint32(j))
if i==Z{goto n
}
o=j
o:y= *_i32(a,uint32(o)+12)
if y!=0{j=y
w=o+12
goto m
}
c:ae= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0)+4)
af=base.I32_div_s(ae,f)
if 6<=af{goto p
}
I=t
q:h=Fn38022(m,16)
a=m.M
if h==0{goto r
}
am= *_i32(a,uint32(l0)+12)
J=am+I<<2
an= *_i32(a,uint32(J))
*_i32(a,uint32(h)+12)=an
*_i32(a,uint32(h)+8)=l2
*_i32(a,uint32(h)+4)=l1
*_i32(a,uint32(h))=i
ao= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ao+1
*_i32(a,uint32(J))=h
s=0
f:ap=m.G0
m.G0=ap+32
return s
j:base.Wasm_trap_unreachable()
for{}
b:return 0
d: *_i32(a,uint32(r)+8)=l2
s=1
goto f
g:r=e
goto d
k:u= *_i32(a,uint32(e)+4)
if l1==u{goto g
}
V= *_i32(a,uint32(l0))
W= *_i32(a,uint32(V))
X=m.T0[W].(func(*base.Module,int32,int32)int32)(m,l1,u)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if X==0{goto g
}
goto l
s:if n!=0{r=n
goto d
}
goto c
n:x= *_i32(a,uint32(j)+4)
if l1==x{r=j
goto d
}
aa= *_i32(a,uint32(l0))
ab= *_i32(a,uint32(aa))
ac=m.T0[ab].(func(*base.Module,int32,int32)int32)(m,l1,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
n= *_i32(a,uint32(w))
if ac==0{goto s
}
o=n
goto o
p:b=f+1
if b<=7{c=0
goto a
}
if uint32(b)<16{c=1
goto a
}
if uint32(b)<32{c=2
goto a
}
if uint32(b)<64{c=3
goto a
}
if uint32(b)<128{c=4
goto a
}
if uint32(b)<256{c=5
goto a
}
if uint32(b)<512{c=6
goto a
}
if uint32(b)<1024{c=7
goto a
}
if uint32(b)<2048{c=8
goto a
}
if uint32(b)<4096{c=9
goto a
}
if uint32(b)<8192{c=10
goto a
}
if uint32(b)<16384{c=11
goto a
}
if uint32(b)<32768{c=12
goto a
}
if uint32(b)<65536{c=13
goto a
}
if uint32(b)<131072{c=14
goto a
}
if uint32(b)<262144{c=15
goto a
}
if uint32(b)<524288{c=16
goto a
}
if uint32(b)<1048576{c=17
goto a
}
if uint32(b)<2097152{c=18
goto a
}
if uint32(b)<4194304{c=19
goto a
}
if uint32(b)<8388608{c=20
goto a
}
if uint32(b)<16777216{c=21
goto a
}
if uint32(b)<33554432{c=22
goto a
}
if uint32(b)<67108864{c=23
goto a
}
if uint32(b)<134217728{c=24
goto a
}
if uint32(b)<268435456{c=25
goto a
}
if uint32(b)<536870912{c=26
goto a
}
if 1073741824<=uint32(b){d= -1
goto t
}
c=27
a:ag= *_i32(a,uint32(c<<2)+uint32(_consts[154]))
d=ag
t:if d<=0{goto u
}
z=4
A=0
if d==A{k=A
goto h
}
K=base.I64_extend_i32_u(d)*base.I64_extend_i32_u(z)
B=base.I32_wrap_i64(K)
if uint32(d|z)<65536{k=B
goto h
}
if base.I32_wrap_i64(int64(uint64(K)>>32))!=0{goto v
}
C=B
w:k=C
h:g=Fn38022(m,k)
a=m.M
if g==0{goto e
}
ah=int32(*_u8(a,uint32(g-4)))
if ah&3==0{goto e
}
if k==0{goto e
}
base.MemoryFill(m,g,int32(0),k)
e:if g==0{goto x
}
D= *_i32(a,uint32(l0)+12)
if 0<f{goto y
}
z:Fn38023(m,D)
a=m.M
*_i32(a,uint32(l0)+12)=g
*_i32(a,uint32(l0)+4)=d
q=d
i:al=base.I32_rem_u_s(i,q)
I=al
goto q
u:q=f
goto i
v:C= -1
goto w
x:q=f
goto i
y:p=0
A:E= *_i32(a,uint32(D+p<<2))
if E!=0{goto B
}
C:H=p+1
if H!=f{p=H
goto A
}
goto z
B:l=E
D:F= *_i32(a,uint32(l)+12)
ai= *_i32(a,uint32(l))
aj=base.I32_rem_u_s(ai,d)
G=g+aj<<2
ak= *_i32(a,uint32(G))
*_i32(a,uint32(l)+12)=ak
*_i32(a,uint32(G))=l
if F!=0{l=F
goto D
}
goto C
r:s= -5
goto f
}
func Fn36546(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var o,F,e,h,p,G,k,q,d,r,s,H,i,t,l,f int32
var I,u,v,J,K,j,L,w,N,x,y,b,g,O,P,z int32
var A,Q,B,C,R,S,T,D,E,n int32
var c int64
_=J
o=0
F=m.G0
e=F-16
m.G0=e
if l1!=0{goto b
}
h=8454998
c:p=int32(*_u8(a,uint32(h)))
if l0!=0{goto d
}
k=1
e:q=k*384
d=Fn38025(m,l0,q)
a=m.M
if d==0{n=o
goto a
}
if l2!=0{goto f
}
r=11211
g:if p!=47{goto h
}
s=0
i: *_i32(a,uint32(e)+8)=h
H=Fn37997(m,h)
a=m.M
*_i32(a,uint32(e)+12)=H
i=d+q-384
if p==47{goto j
}
t=0
k:l=0
f=e+8
I= *_i32(a,uint32(f))
u= *_i32(a,uint32(f)+4)
if uint32(u)<255{goto l
}
v=l
m:if v==0{goto n
}
if i==0{goto o
}
N=int32(*_u8(a,uint32(i)))
x=N& -2
*_u8(a,uint32(i))=uint8(x)
y=x
b=i
p:c=0
*_i64(a,uint32(b)+68)=c
*_i64(a,uint32(b)+48)=c
g=0
*_i32(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=c
*_i32(a,uint32(b)+24)=g
*_i64(a,uint32(b)+16)=c
*_u16(a,uint32(b)+12)=uint16(s)
*_i64(a,uint32(b)+4)=c
*_i64(a,uint32(b)+76)=c
*_i32(a,uint32(b)+120)=g
*_i32(a,uint32(b)+88)=t
O=255
*_u8(a,uint32(b)+86)=uint8(O)
P=65535
*_u16(a,uint32(b)+84)=uint16(P)
*_i32(a,uint32(b)+64)=g
*_i64(a,uint32(b)+96)=c
*_i32(a,uint32(b)+104)=g
z=1
if uint32(l3)<=uint32(z){goto q
}
A=l3
r: *_i32(a,uint32(b)+56)=A
Q=y&241|2
*_u8(a,uint32(b))=uint8(Q)
*_i64(a,uint32(b)+112)=0
*_i32(a,uint32(b)+60)= -1
B=b+124
C= *_i32(a,uint32(f)+4)
if C!=0{goto s
}
t:S= *_i32(a,uint32(f)+4)
T=0
*_u8(a,uint32(B+S))=uint8(T)
D=b
u:E=D
v:if E==0{goto w
}
if d!=0{goto x
}
y:if l4!=0{goto z
}
A:n=d
a:m.G0=e+16
return n
b:h=l1
goto c
d:G= *_i32(a,uint32(l0)+4)
k=G+1
goto e
f:r=l2
goto g
h:s=r
goto i
j:t=2
goto k
l:v=I|base.B2i32(u==l)
goto m
n:J=Fn36456(m,0,38,9363078,9074054,25)
a=m.M
K=m.ExcPending
if K==0{E=0
goto v
}
return 0
o:j=Fn38022(m,384)
a=m.M
if j==0{D=l
goto u
}
L=int32(*_u8(a,uint32(j)))
w=L|1
*_u8(a,uint32(j))=uint8(w)
y=w
b=j
goto p
q:A=z
goto r
s:R= *_i32(a,uint32(f))
base.MemoryCopy(m,B,R,C)
goto t
w:Fn38023(m,d)
a=m.M
n=o
goto a
x: *_i32(a,uint32(d)+4)=k
goto y
z: *_i32(a,uint32(l4))=0
goto A
}
func Fn36865(m*base.Module,l0 int64,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var b,Q,c,f,w,x,y,z,A,g,j,k,e,B,C,l int32
var R,D,n,S,E,o,T,F,d,h,p,q,r,G,H,s int32
var I,U,J,V,W,K,X int32
var L,i,t,N,u,O,v,P int64
b=0
Q=m.G0
c=Q-80
m.G0=c
f=8867862
switch l1-88{case 0:goto j
default:case 12,17:goto k
case 23:g=f
j=b
k=b
e=b
goto c
case 29:goto l
case 32:goto m
}
d:m.G0=c+80
return
a:p=0
q=l6-d
if p<q{goto n
}
r=p
o:G=l4-(d+r)
H=0
if H<G{goto p
}
s=H
q:if l3!=0{goto r
}
I=s
s: *_i32(a,uint32(c)+12)=I
Fn36867(m,l5,h,c+12,l8)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
J=0
if J<q{goto t
}
e:Fn36864(m,J-d+c+80,d,l8)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
K= *_i32(a,uint32(c)+12)
if 0<=K{goto d
}
Fn36866(m,32,0-K,l8)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
goto d
u:if k==0{goto v
}
v=l0
o=b
w:T=int32(*_u8(a,uint32(g+base.I32_wrap_i64(v)&15)))
*_u8(a,uint32(o+(c+79)))=uint8(T)
F=o-1
P=int64(uint64(v)>>4)
if P!=0{v=P
o=F
goto w
}
d=0-F
h=e
goto a
f:i=L
l=b
x:t=10
N=base.I64_div_u_s(i,t)
R=int32(*_u8(a,uint32(B+base.I32_wrap_i64(i-N*t))))
*_u8(a,uint32(c+79+l))=uint8(R)
D=l-1
if base.B2i32(uint64(i)<uint64(t))==0{i=N
l=D
goto x
}
d=0-D
h=C
goto a
c:if l6!=0{goto g
}
if l0!=0{goto g
}
if l7!=0{d=b
h=e
goto a
}
g:if j==0{goto u
}
L=l0
B=g
C=e
goto f
h:g=y
j=A
k=z
e=b
goto c
i:y=x
z=1
A=0
goto h
l:y=f
z=b
A=1
goto h
k:if 0<=l0{goto y
}
L=0-l0
B=f
C=45
goto f
j:x=9286507
goto i
m:x=f
goto i
y:if l2!=0{goto z
}
w=0
A:g=f
j=1
k=b
e=w
goto c
z:w=43
goto A
v:u=l0
n=b
B:S=int32(*_u8(a,uint32(g+base.I32_wrap_i64(u)&7)))
*_u8(a,uint32(n+(c+79)))=uint8(S)
E=n-1
O=int64(uint64(u)>>3)
if O!=0{u=O
n=E
goto B
}
d=0-E
h=e
goto a
n:r=q
goto o
p:s=G
goto q
r:I=p-s
goto s
b:return
t:Fn36866(m,48,r,l8)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
goto e
goto e
}
func Fn37343(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,q,f,y,z,A,b,B,C,D,c,E,F,d,G,r int32
var H,I,J,e,K,L,N,g,O,k,l,h,P,Q,R,i int32
var S,T,n,U,s,o,j,t,p,V,W,u int32
var v,w float64
x= *_i32(a,uint32(l2)+8)
q=int32(uint32(x)>>9)&31
f= *_i32(a,uint32(l0))
if uint32(f)<uint32(l1){*_i32(a,uint32(l0))=f+1
y=base.I32_div_u_s(q,int32(10))
z=y|48
*_u8(a,uint32(f))=uint8(z)
A= *_i32(a,uint32(l0))
b=A
}else{b=f
}
if uint32(b)<uint32(l1){*_i32(a,uint32(l0))=b+1
B=base.I32_rem_u_s(q,int32(10))
C=B|48
*_u8(a,uint32(b))=uint8(C)
D= *_i32(a,uint32(l0))
c=D
}else{c=b
}
if uint32(c)<uint32(l1){*_i32(a,uint32(l0))=c+1
E=58
*_u8(a,uint32(c))=uint8(E)
F= *_i32(a,uint32(l0))
d=F
}else{d=c
}
G= *_i32(a,uint32(l2)+8)
r=int32(uint32(G)>>14)&63
if uint32(d)<uint32(l1){*_i32(a,uint32(l0))=d+1
H=base.I32_div_u_s(r,int32(10))
I=H|48
*_u8(a,uint32(d))=uint8(I)
J= *_i32(a,uint32(l0))
e=J
}else{e=d
}
if uint32(e)<uint32(l1){*_i32(a,uint32(l0))=e+1
K=base.I32_rem_u_s(r,int32(10))
L=K|48
*_u8(a,uint32(e))=uint8(L)
N= *_i32(a,uint32(l0))
g=N
}else{g=e
}
if uint32(g)<uint32(l1){*_i32(a,uint32(l0))=g+1
O=58
*_u8(a,uint32(g))=uint8(O)
}else{}
v= *_f64(a,uint32(l2)+16)
w=base.F64_floor(v)
k=base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_mul(base.F64_sub(v,w),float64(1e+09)),float64(0.5))))
l=base.I32_trunc_sat_f64_s(w)
if 99<uint32(l){}else{h= *_i32(a,uint32(l0))
if uint32(h)<uint32(l1){*_i32(a,uint32(l0))=h+1
P=base.I32_div_u_s(l&255,int32(10))
Q=P|48
*_u8(a,uint32(h))=uint8(Q)
R= *_i32(a,uint32(l0))
i=R
}else{i=h
}
if uint32(l1)<=uint32(i){}else{*_i32(a,uint32(l0))=i+1
S=base.I32_rem_u_s(l&255,int32(10))
T=S|48
*_u8(a,uint32(i))=uint8(T)
}
}
if 0<k{n= *_i32(a,uint32(l0))
if uint32(n)<uint32(l1){*_i32(a,uint32(l0))=n+1
U=46
*_u8(a,uint32(n))=uint8(U)
}else{}
if k<999999999{s=k
}else{s=999999999
}
o=s
j=100000000
for{t=base.I32_div_s(o,j)
p= *_i32(a,uint32(l0))
if uint32(p)<uint32(l1){*_i32(a,uint32(l0))=p+1
V=t+48
*_u8(a,uint32(p))=uint8(V)
}else{}
W=base.I32_div_s(j,int32(10))
u=o-j*t
if 0<u{o=u
j=W
continue
}
break
break
}
}else{}
return
}
func Fn37806(m*base.Module,l0 int32)int32{a:=m.M
var Y,a7,D,Z,aa,a8,s,ab,E,ac,a9,F,ba,G,ad,e int32
var bb,bc,t,b,ae,bd,af,u,ag,be,bf,ah,ai,H,bg,aj int32
var ak,bh,al,bi,am,an,ao,I,ap,J,i,p,K,f,aq,bj int32
var bk,ar,bl,bm,as,bn,L,at,g,bo,bp,v,c,au,bq,av int32
var w,aw,br,bs,ax,ay,N,bt,az,aA,bu,aB,bv,aC,aD,aE int32
var O,aF,P,j,q,Q,x,aG,aH,bw,bx,R,S,by,bz,k int32
var aI,aJ,aK,aL,bA,y,bB,aM,bC,bD,bE,aN,bF,aO,bG,z int32
var aP,aQ,A,aR,bH,bI,l,aS,bJ,T,aT,h,bK,bL,B,d int32
var aU,bM,aV,C,aW,bN,bO,aX,aY,U,bP,aZ,a0,bQ,a1,bR int32
var a2,a3,a4,V,a5,W,n,r,X,o,a6 int32
Y=0
a7=int32(*_u8(a,uint32(l0)))
if a7&15==Y{goto u
}
v:a8=m.G0
s=a8-16
m.G0=s
ab= *_i32(a,uint32(l0))
if ab&15==0{goto w
}
F=ab
x:ba=int32(*_u8(a,uint32(l0)))
if ba&15==0{goto y
}
e= *_i32(a,uint32(l0))
bb=28255056
bc= *(*int32)(unsafe.Add(a,_consts[155]))
if bc!=bb{goto z
}
A:t= *(*int32)(unsafe.Add(a,_consts[156]))
b= *_i32(a,uint32(l0)+4)
ae=b&1073741823
if t!=ae{goto k
}
if e&8==0{goto l
}
bd= *_i32(a,uint32(l0)+20)
if 0<=bd{goto l
}
*_i32(a,uint32(l0)+20)=0
al=b&1073741824
B:bi= *_i32(a,uint32(l0)+8)
if bi==0{an=al
goto m
}
*(*int32)(unsafe.Add(a,_consts[157]))=0
if e&4!=0{goto C
}
am=10
D:p=am
e:K=p
E:if K!=10{o=K
goto d
}
f=l0+4
aq= -100
F:bj= *_i32(a,uint32(f))
if bj==0{goto f
}
bk= *_i32(a,uint32(l0)+8)
if bk!=0{goto f
}
ar=0
*_i32(a,uint32(s)+12)=ar
bl= *_i32(a,uint32(f))
if bl==ar{goto f
}
bm= *_i32(a,uint32(l0)+8)
if bm!=0{goto f
}
*_i32(a,uint32(s)+12)=0
as=aq+2
if as!=0{aq=as
goto F
}
f:bn=int32(*_u8(a,uint32(l0)))
if bn&15==0{goto G
}
g= *_i32(a,uint32(l0))
bo=28255056
bp= *(*int32)(unsafe.Add(a,_consts[155]))
if bp!=bo{goto H
}
I:v= *(*int32)(unsafe.Add(a,_consts[156]))
c= *_i32(a,uint32(l0)+4)
au=c&1073741823
if v!=au{goto n
}
if g&8==0{goto o
}
bq= *_i32(a,uint32(l0)+20)
if 0<=bq{goto o
}
*_i32(a,uint32(l0)+20)=0
aB=c&1073741824
J:bv= *_i32(a,uint32(l0)+8)
if bv==0{aD=aB
goto p
}
*(*int32)(unsafe.Add(a,_consts[157]))=0
if g&4!=0{goto K
}
aC=10
L:q=aC
g:Q=q
M:if Q!=10{o=Q
goto d
}
N:x= *_i32(a,uint32(f))
aG=x&1073741823
aH=0
if aG|base.B2i32(x!=aH)&base.B2i32(F&4==0)==aH{goto i
}
if F&3!=2{goto j
}
bw=28255056
bx= *(*int32)(unsafe.Add(a,_consts[155]))
if bx!=bw{goto O
}
P:bz= *(*int32)(unsafe.Add(a,_consts[156]))
if aG!=bz{goto j
}
o=16
d:m.G0=s+16
a6=o
Q:return a6
u:D= *_i32(a,uint32(l0)+4)
if D!=0{goto R
}
Z=10
S: *_i32(a,uint32(l0)+4)=Z
aa=0
if D==aa{a6=aa
goto Q
}
goto v
R:Z=D
goto S
w:E= *_i32(a,uint32(l0)+4)
if E!=0{goto T
}
ac=10
U: *_i32(a,uint32(l0)+4)=ac
if E==0{o=Y
goto d
}
a9= *_i32(a,uint32(l0))
F=a9
goto x
T:ac=E
goto U
y:G= *_i32(a,uint32(l0)+4)
if G!=0{goto V
}
ad=10
W: *_i32(a,uint32(l0)+4)=ad
K=G&10
goto E
V:ad=G
goto W
z:Fn37797(m)
a=m.M
goto A
a:p=i
goto e
m:ao=28255128
I= *(*int32)(unsafe.Add(a,_consts[158]))
*_i32(a,uint32(l0)+16)=I
*_i32(a,uint32(l0)+12)=ao
ap=l0+16
if I!=ao{goto X
}
Y: *(*int32)(unsafe.Add(a,_consts[158]))=ap
J=0
*(*int32)(unsafe.Add(a,_consts[157]))=J
if an==J{i=J
goto a
}
*_i32(a,uint32(l0)+20)=0
i=62
goto a
k:u=10
if ae!=0{i=u
goto a
}
if e&4!=0{goto Z
}
ag=b
aa:if ag!=0{i=u
goto a
}
if e&128!=0{goto ab
}
ai=t
ac:H= *_i32(a,uint32(l0)+4)
bg=base.B2i32(H==b)
if H==b{goto ad
}
aj=H
ae: *_i32(a,uint32(l0)+4)=aj
if bg==0{goto af
}
if e&8==0{an=b
goto m
}
al=b
goto B
l:if e&3!=1{goto k
}
af= *_i32(a,uint32(l0)+20)
if 2147483646<uint32(af){p=6
goto e
}
*_i32(a,uint32(l0)+20)=af+1
p=0
goto e
Z:ag=0
goto aa
ab:be= *(*int32)(unsafe.Add(a,_consts[159]))
if be==0{goto ag
}
ah:bf= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[157]))=l0+16
if bf!=0{goto ai
}
ah=t
aj:ai=ah
goto ac
ag: *(*int32)(unsafe.Add(a,_consts[159]))= -12
goto ah
ai:ah=t| -2147483648
goto aj
ad:aj=ai|b&1073741824
goto ae
af: *(*int32)(unsafe.Add(a,_consts[157]))=0
ak=12
if e&ak!=ak{i=u
goto a
}
bh= *_i32(a,uint32(l0)+8)
if bh==0{i=u
goto a
}
p=56
goto e
C:am=56
goto D
X: *_i32(a,uint32(I-4))=ap
goto Y
G:L= *_i32(a,uint32(l0)+4)
if L!=0{goto ak
}
at=10
al: *_i32(a,uint32(l0)+4)=at
Q=L&10
goto M
ak:at=L
goto al
H:Fn37797(m)
a=m.M
goto I
b:q=j
goto g
p:aE=28255128
O= *(*int32)(unsafe.Add(a,_consts[158]))
*_i32(a,uint32(l0)+16)=O
*_i32(a,uint32(l0)+12)=aE
aF=l0+16
if O!=aE{goto am
}
an: *(*int32)(unsafe.Add(a,_consts[158]))=aF
P=0
*(*int32)(unsafe.Add(a,_consts[157]))=P
if aD==P{j=P
goto b
}
*_i32(a,uint32(l0)+20)=0
j=62
goto b
n:w=10
if au!=0{j=w
goto b
}
if g&4!=0{goto ao
}
aw=c
ap:if aw!=0{j=w
goto b
}
if g&128!=0{goto aq
}
ay=v
ar:N= *_i32(a,uint32(l0)+4)
bt=base.B2i32(N==c)
if N==c{goto as
}
az=N
at: *_i32(a,uint32(l0)+4)=az
if bt==0{goto au
}
if g&8==0{aD=c
goto p
}
aB=c
goto J
o:if g&3!=1{goto n
}
av= *_i32(a,uint32(l0)+20)
if 2147483646<uint32(av){q=6
goto g
}
*_i32(a,uint32(l0)+20)=av+1
q=0
goto g
ao:aw=0
goto ap
aq:br= *(*int32)(unsafe.Add(a,_consts[159]))
if br==0{goto av
}
aw:bs= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[157]))=l0+16
if bs!=0{goto ax
}
ax=v
ay:ay=ax
goto ar
av: *(*int32)(unsafe.Add(a,_consts[159]))= -12
goto aw
ax:ax=v| -2147483648
goto ay
as:az=ay|c&1073741824
goto at
au: *(*int32)(unsafe.Add(a,_consts[157]))=0
aA=12
if g&aA!=aA{j=w
goto b
}
bu= *_i32(a,uint32(l0)+8)
if bu==0{j=w
goto b
}
q=56
goto g
K:aC=56
goto L
am: *_i32(a,uint32(O-4))=aF
goto an
az:o=X
goto d
i:bJ=int32(*_u8(a,uint32(l0)))
if bJ&15==0{goto aA
}
h= *_i32(a,uint32(l0))
bK=28255056
bL= *(*int32)(unsafe.Add(a,_consts[155]))
if bL!=bK{goto aB
}
aC:B= *(*int32)(unsafe.Add(a,_consts[156]))
d= *_i32(a,uint32(l0)+4)
aU=d&1073741823
if B!=aU{goto q
}
if h&8==0{goto r
}
bM= *_i32(a,uint32(l0)+20)
if 0<=bM{goto r
}
*_i32(a,uint32(l0)+20)=0
a1=d&1073741824
aD:bR= *_i32(a,uint32(l0)+8)
if bR==0{a3=a1
goto s
}
*(*int32)(unsafe.Add(a,_consts[157]))=0
if h&4!=0{goto aE
}
a2=10
aF:r=a2
h:X=r
aG:if X==10{goto N
}
goto az
j:k= *_i32(a,uint32(l0)+8)
if k==k{goto aH
}
aI=k
aI: *_i32(a,uint32(l0)+8)=aI
if k!=k{goto j
}
aJ=x| -2147483648
aK= *_i32(a,uint32(f))
if aK==x{goto aJ
}
aL=aK
aK: *_i32(a,uint32(f))=aL
bA=m.G0
y=bA-16
m.G0=y
bB=1
aM=y+12
bC=28255056
bD= *(*int32)(unsafe.Add(a,_consts[155]))
if bD!=bC{goto aL
}
aM:if aM!=0{goto aN
}
aO: *(*uint8)(unsafe.Add(a,_consts[160]))=uint8(bB)
aN=0
bF=m.G0
aO=bF-16
m.G0=aO
if aN|f&3!=0{z= -28
goto t
}
bG= *_i32(a,uint32(f))
if aJ!=bG{goto aP
}
base.Wasm_trap_unreachable()
for{}
O:R=28255056
*(*int32)(unsafe.Add(a,_consts[155]))=R
*(*int32)(unsafe.Add(a,_consts[161]))=0
S=8388608
*(*int32)(unsafe.Add(a,_consts[162]))=S
*(*int32)(unsafe.Add(a,_consts[163]))=S
by= *(*int32)(unsafe.Add(a,_consts[164]))
*(*int32)(unsafe.Add(a,_consts[165]))=by
*(*int32)(unsafe.Add(a,_consts[166]))=S
*(*int32)(unsafe.Add(a,_consts[167]))=R
*(*int32)(unsafe.Add(a,_consts[168]))=R
goto P
aH:aI=k+1
goto aI
aJ:aL=aJ
goto aK
aL:Fn37797(m)
a=m.M
goto aM
aN:bE=int32(*(*uint8)(unsafe.Add(a,_consts[160])))
*_i32(a,uint32(aM))=bE
goto aO
aQ:aP=aN-z
if z&-17== -27{goto aR
}
aQ=0
aS:if z!= -73{goto aT
}
A=aP
aU:aR= *_i32(a,uint32(y)+12)
if uint32(aR)<=2{goto aV
}
aW:m.G0=y+16
aX:l= *_i32(a,uint32(l0)+8)
if l==l{goto aY
}
aS=l
aZ: *_i32(a,uint32(l0)+8)=aS
if l!=l{goto aX
}
if A==27{goto i
}
if A!=0{o=A
goto d
}
goto i
t:m.G0=aO+16
goto aQ
aP:z= -6
goto t
aR:aQ=aP
goto aS
aT:A=aQ
goto aU
aV:bH=28255056
bI= *(*int32)(unsafe.Add(a,_consts[155]))
if bI!=bH{goto a0
}
a1: *(*uint8)(unsafe.Add(a,_consts[160]))=uint8(aR)
goto aW
a0:Fn37797(m)
a=m.M
goto a1
aY:aS=l-1
goto aZ
aA:T= *_i32(a,uint32(l0)+4)
if T!=0{goto a2
}
aT=10
a3: *_i32(a,uint32(l0)+4)=aT
X=T&10
goto aG
a2:aT=T
goto a3
aB:Fn37797(m)
a=m.M
goto aC
c:r=n
goto h
s:a4=28255128
V= *(*int32)(unsafe.Add(a,_consts[158]))
*_i32(a,uint32(l0)+16)=V
*_i32(a,uint32(l0)+12)=a4
a5=l0+16
if V!=a4{goto a4
}
a5: *(*int32)(unsafe.Add(a,_consts[158]))=a5
W=0
*(*int32)(unsafe.Add(a,_consts[157]))=W
if a3==W{n=W
goto c
}
*_i32(a,uint32(l0)+20)=0
n=62
goto c
q:C=10
if aU!=0{n=C
goto c
}
if h&4!=0{goto a6
}
aW=d
a7:if aW!=0{n=C
goto c
}
if h&128!=0{goto a8
}
aY=B
a9:U= *_i32(a,uint32(l0)+4)
bP=base.B2i32(U==d)
if U==d{goto ba
}
aZ=U
bb: *_i32(a,uint32(l0)+4)=aZ
if bP==0{goto bc
}
if h&8==0{a3=d
goto s
}
a1=d
goto aD
r:if h&3!=1{goto q
}
aV= *_i32(a,uint32(l0)+20)
if 2147483646<uint32(aV){r=6
goto h
}
*_i32(a,uint32(l0)+20)=aV+1
r=0
goto h
a6:aW=0
goto a7
a8:bN= *(*int32)(unsafe.Add(a,_consts[159]))
if bN==0{goto bd
}
be:bO= *_i32(a,uint32(l0)+8)
*(*int32)(unsafe.Add(a,_consts[157]))=l0+16
if bO!=0{goto bf
}
aX=B
bg:aY=aX
goto a9
bd: *(*int32)(unsafe.Add(a,_consts[159]))= -12
goto be
bf:aX=B| -2147483648
goto bg
ba:aZ=aY|d&1073741824
goto bb
bc: *(*int32)(unsafe.Add(a,_consts[157]))=0
a0=12
if h&a0!=a0{n=C
goto c
}
bQ= *_i32(a,uint32(l0)+8)
if bQ==0{n=C
goto c
}
r=56
goto h
aE:a2=56
goto aF
a4: *_i32(a,uint32(V-4))=a5
goto a5
}
func Fn37818(m*base.Module,l0 int32)int64{b:=m.M
var j,T,f,z,c,g,k,A,h,B,l,n,o,C,D,E int32
var p,F,a,U,G,d,e,q,r,H,I,J,s,K,L,t int32
var u,v,w,V,N,O,W int32
var P,i,x,Q,R,y,S,X,Y,Z int64
j=0
T=m.G0
f=T-16
m.G0=f
P=int64(*(*int32)(unsafe.Add(b,uint32(l0)+20)))
z=12
c=f+z
g= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if uint32(z)<=uint32(g){goto e
}
i=P
l=g
f:if uint64(i-2)<=136{goto g
}
x=i-100
Q=400
R=base.I64_div_s(x,Q)
y=x-R*Q
F=base.I32_wrap_i64(y)
if y<0{goto h
}
a=F
i:if a!=0{goto j
}
q=j
r=1
k:if c!=0{s=r
K=q
L=j
goto a
}
t=r
u=q
v=j
b:S=x*31536000+base.I64_extend_i32_s(v+(u*24+(base.I32_wrap_i64(y>>63)+base.I32_wrap_i64(R))*97)-t)*86400+946771200
l:w= *(*int32)(unsafe.Add(b,uint32(l<<2)+uint32(_consts[169])))
V= *(*int32)(unsafe.Add(b,uint32(f)+12))
if V!=0{goto m
}
N=w
n:if 1<l{goto o
}
O=w
p:W= *(*int32)(unsafe.Add(b,uint32(l0)+12))
X=int64(*(*int32)(unsafe.Add(b,uint32(l0)+8)))
Y=int64(*(*int32)(unsafe.Add(b,uint32(l0)+4)))
Z=int64(*(*int32)(unsafe.Add(b,uint32(l0))))
m.G0=f+16
return Z+(S+base.I64_extend_i32_s(O)+base.I64_extend_i32_s(W-1)*86400+X*3600+Y*60)
e:k=12
A=base.I32_div_s(g,k)
h=g-A*k
if h<0{goto q
}
B=h
r:i=base.I64_extend_i32_s(A+h>>31)+P
l=B
goto f
q:B=h+k
goto r
g:n=base.I32_wrap_i64(i)
o=(n-68)>>2
if n&3==0{goto s
}
if c==0{p=o
goto c
}
D=o
E=0
t: *(*int32)(unsafe.Add(b,uint32(c)))=E
p=D
c:S=base.I64_extend_i32_s(n*31536000+p*86400+2087447296)
goto l
s:C=o-1
if c==0{p=C
goto c
}
D=C
E=1
goto t
a: *(*int32)(unsafe.Add(b,uint32(c)))=s
t=s
u=K
v=L
goto b
u:H=int32(uint32(e)>>2)
I=0
J=base.B2i32(e&3==I)
if c==I{t=J
u=d
v=H
goto b
}
s=J
K=d
L=H
goto a
h:a=F+400
goto i
j:if 200<=a{goto v
}
U=base.B2i32(99<a)
if 99<a{goto w
}
G=a
x:d=U
e=G
d:if e!=0{goto u
}
q=d
r=0
goto k
v:if!(300<=uint32(a)){d=2
e=a-200
goto d
}
d=3
e=a-300
goto d
w:G=a-100
goto x
m:N=w+86400
goto n
o:O=N
goto p
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
